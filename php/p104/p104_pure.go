//go:build !arm64 && !amd64

package p104
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p103"
"unsafe"
)
func Fn257(m*base.Module,l0 int32,l1 int32){a:=m.M
var dW,b,dX,dY,dZ,aS,d0,d1,d2,l,d3,d4,d5,d6,d7,d8 int32
var d9,ea,eb,c,ec,O,aT,aU,ed,ee,ef,eg,eh,ei,ej,P int32
var ek,el,em,en,eo,ep,eq,aV,er,d,E,es,Q,r,et,eu int32
var ev,e,ew,R,aW,aX,ex,ey,ez,eA,eB,eC,eD,aY,eE,eF int32
var eG,eH,aZ,eI,eJ,eK,eL,eM,S,eN,eO,eP,a0,eQ,F,eR int32
var eS,eT,eU,f,eV,T,a1,a2,eW,eX,eY,eZ,e0,e1,e2,e3 int32
var e4,e5,e6,e7,e8,e9,fa,fb,fc,fd,fe,g,ff,U,a3,a4 int32
var fg,fh,fi,fj,fk,fl,fm,V,fn,fo,fp,fq,fr,W,fs,ft int32
var fu,fv,fw,fx,G,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI int32
var fJ,fK,h,fL,X,a5,a6,fM,fN,fO,fP,fQ,fR,fS,fT,fU int32
var fV,fW,fX,fY,fZ,a7,f0,f1,f2,f3,f4,f5,f6,f7,f8,f9 int32
var ga,gb,gc,gd,ge,gf,gg,a8,gh,a9,ba,bb,bc,gi,gj,gk int32
var gl,gm,gn,n,bd,be,s,t,bf,gp,gq,gr,gs,gt,gu,gv int32
var gw,i,gx,Y,bg,bh,gy,gz,gA,gB,gC,gD,gE,bi,gF,gG int32
var gH,gI,bj,gJ,gK,gL,gM,gN,Z,gO,gP,gQ,gR,gS,gT,gU int32
var gV,gW,bk,u,aa,bl,gX,gY,gZ,ab,ac,H,g0,bm,p,bn int32
var bo,k,bp,bq,br,q,bs,ad,ae,g1,g2,g3,j,g4,af,bt int32
var bu,g5,g6,g7,g8,g9,ha,hb,hc,hd,he,hf,hg,hh,hi,hj int32
var hk,bv,hl,hm,hn,ho,hp,hq,hr,hs,ht,I,bw int32
var ag,hu,ah,ai,bx,by,bz,bA,bB,aj,bC,bD,bE,v,hv,hw int64
var bF,hx,ak,hy,hz,bG,bH,bI,bJ,bK,bL,bM,hA,hB,bN,J int64
var hC,hD,K,al,bO,bP,bQ,bR,bS,am,bT,bU,bV,w,hE,hF int64
var bW,hG,an,hH,hI,bX,bY,bZ,b0,b1,b2,b3,hJ,hK,b4,hL int64
var ao,ap,b5,b6,b7,b8,b9,aq,ca,cb,cc,x,hM,hN,cd,hO int64
var ar,hP,hQ,ce,cf,cg,ch,ci,cj,ck,hR,hS,hT,as,at,cl int64
var cm,cn,co,cp,au,cq,cr,cs,y,hU,hV,ct,hW,av,hX,hY int64
var cu,cv,cw,cx,cy,cz,cA,hZ,h0,h1,aw,ax,cB,cC,cD,cE int64
var cF,ay,cG,cH,cI,z,h2,h3,cJ,h4,az,h5,h6,cK,cL,cM int64
var cN,cO,cP,cQ,h7,h8,h9,L,ia,cR,ib,ic,id,aA,aB,cS int64
var cT,cU,cV,cW,aC,cX,cY,cZ,A,ie,ig,c0,ih,aD,ii,ij int64
var c1,c2,c3,c4,c5,c6,c7,ik,il,c8,im,aE,c9,da,aF,db int64
var dc,dd,B,in,de,io,ip,aG,df,iq,ir,dg,dh,di,dj,dk int64
var dl,is,dm,dn,it,do,dp,dq,aH,dr,ds,dt,C,iu,du,iv int64
var iw,aI,dv,ix,iy,dw,dx,dy,dz,dA,dB,iz,dC,dD,iA,dE int64
var iB,o,iC,aJ,iD,iE,iF,dF,iG,iH,aK,iI,iJ,iK,aL,iL int64
var iM,iN,iO,iP,N,aM,iQ,iR,aN,aO,dG,dH,dI,dJ,dK,aP int64
var dL,dM,dN,D,iS,iT,dO,iU,aQ,iV,iW,dP,dQ,dR,dS,dT int64
var dU,dV,iX,iY,iZ,aR,i0 int64
_,_,_,_,_,_=e9,fG,f5,gm,gV,hr
dW=m.G0
b=dW-192
m.G0=b
*_i64(a,uint32(b)+160)=int64(-9223372036854775807-1)
*_i64(a,uint32(b)+152)=2147483647
dX= *_i32(a,uint32(l0)+28)
dY=int32(*_u8(a,uint32(l0)+24))
dZ= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=dZ
*_i32(a,uint32(b))=b+188
*_i32(a,uint32(b)+8)=b+160
*_i32(a,uint32(b)+12)=b+152
if dY==8{goto h
}
aS=0
i:d0=Fn11539(m,dX,aS,8792726,b)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0== -1{goto b
}
d2= *_i32(a,uint32(b)+188)
l= *_i32(a,uint32(d2))
d3=int32(*_u8(a,uint32(l-24)))
if d3==0{goto j
}
d6= *_i32(a,uint32(l-20))
if d6!=3{goto k
}
d7=Fn13254(m)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d7
ag= *_i64(a,uint32(b)+160)
if ag==int64(-9223372036854775807-1){goto l
}
d=l-16
E= *_i32(a,uint32(d))
bN= *_i64(a,uint32(E)+56)
if bN!=0{goto m
}
fI=Fn13254(m)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
*_i32(a,uint32(b)+176)=775
*_i32(a,uint32(b)+168)=fI
h1= *_i64(a,uint32(b)+160)
Fn11550(m,b+168,8543613,2,h1)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
aw= *_i64(a,uint32(b)+160)
h=Fn368(m)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
X=0
*_i32(a,uint32(h)+212)=X
*_i64(a,uint32(h)+204)=4294967297
*_i64(a,uint32(h)+176)=aw
*_i32(a,uint32(h)+68)=X
*_i32(a,uint32(h)+56)=X
ax=86400
cB=base.I64_div_s(aw,ax)
cC=aw-cB*ax
cD=cC>>63
cE=cD&ax+cC
a5=base.I32_wrap_i64(cE)
a6=60
fM=base.I32_rem_u_s(a5,a6)
*_i64(a,uint32(h)+40)=base.I64_extend_i32_u(fM)
fN=base.I32_div_u_s(a5,int32(3600))
cF=base.I64_extend_i32_u(fN)
*_i64(a,uint32(h)+24)=cF
fO=base.I32_div_s(base.I32_wrap_i64(cF*4294963696+cE),a6)
*_i64(a,uint32(h)+32)=base.I64_extend_i32_s(fO)
ay=cB+cD
cG=ay+719468
if ay< -719468{goto n
}
cH=cG
o:cI=base.I64_div_s(cH,int64(146097))
z=cI*-146097+cG
h2=base.I64_div_u_s(z,int64(36524))
h3=base.I64_div_u_s(z,int64(146096))
cJ=1460
h4=base.I64_div_u_s(z,cJ)
az=z+h2-(h3+h4)
h5=base.I64_div_u_s(az,cJ)
h6=base.I64_div_u_s(az,int64(36500))
cK=base.I64_div_u_s(az,int64(365))
cL=z-h5+h6+cK*-365
cM=cL*5+2
if uint64(cM)<1530{goto p
}
cN= -9
q:cO=153
cP=base.I64_div_u_s(cM,cO)
cQ=cN+cP
*_i64(a,uint32(h)+8)=cQ
h7=base.I64_div_u_s(cP*cO+2,int64(5))
*_i64(a,uint32(h)+16)=cL-h7+1
*_i64(a,uint32(h))=base.I64_extend_i32_u(base.B2i32(cQ<3))+(cK+cI*400)
fP=Fn169(m,9236548,13,h,0)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
Fn369(m,h)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
Fn11554(m,b+168,8930911,4,fP)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
fT= *_i32(a,uint32(d))
fU= *_i32(a,uint32(fT)+88)
h8=int64(*_i32(a,uint32(fU)))
Fn11550(m,b+168,8507242,6,h8)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW= *_i32(a,uint32(d))
fX= *_i32(a,uint32(fW)+88)
fY= *_i32(a,uint32(fX)+4)
Fn11552(m,b+168,8465212,5,base.B2i32(fY!=0))
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
a7= *_i32(a,uint32(d))
f0= *_i32(a,uint32(a7)+92)
f1= *_i32(a,uint32(a7)+88)
f2= *_i32(a,uint32(f1)+8)
Fn11555(m,b+168,8682107,4,f0+f2)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
f4= *_i32(a,uint32(l1))
f5=Fn13301(m,f4,b+168)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
c:u=l-16
aa= *_i32(a,uint32(u))
bl= *_i32(a,uint32(aa)+140)
if bl==0{goto b
}
gX= *_i32(a,uint32(bl)+36)
if gX==0{goto b
}
gY= *_i32(a,uint32(aa)+80)
gZ= *_i32(a,uint32(aa)+56)
aE= *_i64(a,uint32(gY+gZ<<3-8))
ab=b+144
c9=86400
da=base.I64_div_s(aE,c9)
aF=(aE-da*c9)>>63+da
db=aF+719468
if aF< -719468{goto r
}
dc=db
s:dd=base.I64_div_s(dc,int64(146097))
B=dd*-146097+db
in=base.I64_div_u_s(B,int64(36524))
de=1460
io=base.I64_div_u_s(B,de)
ip=base.I64_div_u_s(B,int64(146096))
aG=in+B-(io+ip)
df=base.I64_div_u_s(aG,int64(365))
*_i64(a,uint32(ab))=df+dd*400
iq=base.I64_div_u_s(aG,de)
ir=base.I64_div_u_s(aG,int64(36500))
dg=B-iq+ir+df*-365
dh=5
di=2
dj=dg*dh+di
dk=153
dl=base.I64_div_u_s(dj,dk)
is=base.I64_div_u_s(dl*dk+di,dh)
*_i64(a,uint32(b+120))=dg-is+1
if uint64(dj)<1530{goto t
}
dm= -9
u:dn=dm+dl
*_i64(a,uint32(b+128))=dn
it= *_i64(a,uint32(ab))
*_i64(a,uint32(ab))=it+base.I64_extend_i32_u(base.B2i32(dn<3))
do= *_i64(a,uint32(b)+152)
ac=b+136
dp=86400
dq=base.I64_div_s(do,dp)
aH=(do-dq*dp)>>63+dq
dr=aH+719468
if aH< -719468{goto v
}
ds=dr
w:dt=base.I64_div_s(ds,int64(146097))
C=dt*-146097+dr
iu=base.I64_div_u_s(C,int64(36524))
du=1460
iv=base.I64_div_u_s(C,du)
iw=base.I64_div_u_s(C,int64(146096))
aI=iu+C-(iv+iw)
dv=base.I64_div_u_s(aI,int64(365))
*_i64(a,uint32(ac))=dv+dt*400
ix=base.I64_div_u_s(aI,du)
iy=base.I64_div_u_s(aI,int64(36500))
dw=C-ix+iy+dv*-365
dx=5
dy=2
dz=dw*dx+dy
dA=153
dB=base.I64_div_u_s(dz,dA)
iz=base.I64_div_u_s(dB*dA+dy,dx)
*_i64(a,uint32(b+120))=dw-iz+1
if uint64(dz)<1530{goto x
}
dC= -9
y:dD=dC+dB
*_i64(a,uint32(b+128))=dD
iA= *_i64(a,uint32(ac))
*_i64(a,uint32(ac))=iA+base.I64_extend_i32_u(base.B2i32(dD<3))
dE= *_i64(a,uint32(b)+144)
iB= *_i64(a,uint32(b)+136)
if iB<dE{goto b
}
o=dE
z:H=b+16
base.MemoryFill(m,H,int32(0),int32(104))
g0= *_i32(a,uint32(u))
bm= *_i32(a,uint32(H))
p=H+bm<<3
bn=p+56
bo=p+8
k= *_i32(a,uint32(g0)+140)
bp= *_i32(a,uint32(k)+32)
iC=Fn365(m,bp,o)
a=m.M
aJ=o-1
iD=base.I64_div_s(aJ,int64(4))
iE=base.I64_div_s(aJ,int64(-100))
iF=base.I64_div_s(aJ,int64(400))
dF=(o*365+iD+iE+iF)*86400-62167132800
iG=int64(*_i32(a,uint32(bp)+16))
iH= *_i64(a,uint32(k)+8)
aK=iC+dF+iG-iH
bq= *_i32(a,uint32(k)+36)
iI=Fn365(m,bq,o)
a=m.M
iJ=int64(*_i32(a,uint32(bq)+16))
iK= *_i64(a,uint32(k)+24)
aL=iI+dF+iJ-iK
if aK<aL{goto A
}
*_i64(a,uint32(bo))=aL
*_i64(a,uint32(p+16))=aK
iN=int64(*_i32(a,uint32(k)+44))
*_i64(a,uint32(p+64))=iN
iO=int64(*_i32(a,uint32(k)+40))
*_i64(a,uint32(bn))=iO
B: *_i32(a,uint32(H))=bm+2
br= *_i32(a,uint32(b)+16)
if br!=0{goto C
}
D:i0= *_i64(a,uint32(b)+136)
if o<i0{o=o+1
goto z
}
b:m.G0=b+192
return
h:aS=l0+16
goto i
a:return
j:d4= *_i32(a,uint32(l)+16)
Fn195(m,d4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
goto b
k: *_i32(a,uint32(l1)+8)=2
goto b
d:gi= *_i32(a,uint32(bb))
gj= *_i32(a,uint32(bc)+8)
Fn11555(m,b+168,8682107,4,gi+gj)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
gl= *_i32(a,uint32(l1))
gm=Fn13301(m,gl,b+168)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
n=l-16
bd= *_i32(a,uint32(n))
ia= *_i64(a,uint32(bd)+56)
if uint64(ia)<=uint64(L){goto c
}
be=base.I32_wrap_i64(L)
s=be<<3
t=be
bf=bd
cR=L
E:gp= *_i32(a,uint32(bf)+80)
ib= *_i64(a,uint32(gp+s))
ic= *_i64(a,uint32(b)+152)
if ic<=ib{goto b
}
gq=Fn13254(m)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
*_i32(a,uint32(b)+176)=775
*_i32(a,uint32(b)+168)=gq
gs= *_i32(a,uint32(n))
gt= *_i32(a,uint32(gs)+80)
id= *_i64(a,uint32(gt+s))
Fn11550(m,b+168,8543613,2,id)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
gv= *_i32(a,uint32(n))
gw= *_i32(a,uint32(gv)+80)
aA= *_i64(a,uint32(gw+s))
i=Fn368(m)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Y=0
*_i32(a,uint32(i)+212)=Y
*_i64(a,uint32(i)+204)=4294967297
*_i64(a,uint32(i)+176)=aA
*_i32(a,uint32(i)+68)=Y
*_i32(a,uint32(i)+56)=Y
aB=86400
cS=base.I64_div_s(aA,aB)
cT=aA-cS*aB
cU=cT>>63
cV=cU&aB+cT
bg=base.I32_wrap_i64(cV)
bh=60
gy=base.I32_rem_u_s(bg,bh)
*_i64(a,uint32(i)+40)=base.I64_extend_i32_u(gy)
gz=base.I32_div_u_s(bg,int32(3600))
cW=base.I64_extend_i32_u(gz)
*_i64(a,uint32(i)+24)=cW
gA=base.I32_div_s(base.I32_wrap_i64(cW*4294963696+cV),bh)
*_i64(a,uint32(i)+32)=base.I64_extend_i32_s(gA)
aC=cS+cU
cX=aC+719468
if aC< -719468{goto F
}
cY=cX
G:cZ=base.I64_div_s(cY,int64(146097))
A=cZ*-146097+cX
ie=base.I64_div_u_s(A,int64(36524))
ig=base.I64_div_u_s(A,int64(146096))
c0=1460
ih=base.I64_div_u_s(A,c0)
aD=A+ie-(ig+ih)
ii=base.I64_div_u_s(aD,c0)
ij=base.I64_div_u_s(aD,int64(36500))
c1=base.I64_div_u_s(aD,int64(365))
c2=A-ii+ij+c1*-365
c3=c2*5+2
if uint64(c3)<1530{goto H
}
c4= -9
I:c5=153
c6=base.I64_div_u_s(c3,c5)
c7=c4+c6
*_i64(a,uint32(i)+8)=c7
ik=base.I64_div_u_s(c6*c5+2,int64(5))
*_i64(a,uint32(i)+16)=c2-ik+1
*_i64(a,uint32(i))=base.I64_extend_i32_u(base.B2i32(c7<3))+(c1+cZ*400)
gB=Fn169(m,9236548,13,i,0)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
Fn369(m,i)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
Fn11554(m,b+168,8930911,4,gB)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
bi= *_i32(a,uint32(n))
gF= *_i32(a,uint32(bi)+88)
gG= *_i32(a,uint32(bi)+84)
gH=int32(*_u8(a,uint32(gG+t)))
il=int64(*_i32(a,uint32(gF+gH*20)))
Fn11550(m,b+168,8507242,6,il)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
bj= *_i32(a,uint32(n))
gJ= *_i32(a,uint32(bj)+88)
gK= *_i32(a,uint32(bj)+84)
gL=int32(*_u8(a,uint32(gK+t)))
gM= *_i32(a,uint32(gJ+gL*20)+4)
Fn11552(m,b+168,8465212,5,base.B2i32(gM!=0))
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
Z= *_i32(a,uint32(n))
gO= *_i32(a,uint32(Z)+92)
gP= *_i32(a,uint32(Z)+88)
gQ= *_i32(a,uint32(Z)+84)
gR=int32(*_u8(a,uint32(gQ+t)))
gS= *_i32(a,uint32(gP+gR*20)+8)
Fn11555(m,b+168,8682107,4,gO+gS)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU= *_i32(a,uint32(l1))
gV=Fn13301(m,gU,b+168)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
c8=cR+1
bk= *_i32(a,uint32(n))
im= *_i64(a,uint32(bk)+56)
if uint64(c8)<uint64(im){s=s+8
t=t+1
bf=bk
cR=c8
goto E
}
goto c
e:bb=a9
bc=ba
L=0
goto d
l:d9=Fn13254(m)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
*_i32(a,uint32(b)+176)=775
*_i32(a,uint32(b)+168)=d9
hu= *_i64(a,uint32(b)+160)
Fn11550(m,b+168,8543613,2,hu)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ah= *_i64(a,uint32(b)+160)
c=Fn368(m)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
O=0
*_i32(a,uint32(c)+212)=O
*_i64(a,uint32(c)+204)=4294967297
*_i64(a,uint32(c)+176)=ah
*_i32(a,uint32(c)+68)=O
*_i32(a,uint32(c)+56)=O
ai=86400
bx=base.I64_div_s(ah,ai)
by=ah-bx*ai
bz=by>>63
bA=bz&ai+by
aT=base.I32_wrap_i64(bA)
aU=60
ed=base.I32_rem_u_s(aT,aU)
*_i64(a,uint32(c)+40)=base.I64_extend_i32_u(ed)
ee=base.I32_div_u_s(aT,int32(3600))
bB=base.I64_extend_i32_u(ee)
*_i64(a,uint32(c)+24)=bB
ef=base.I32_div_s(base.I32_wrap_i64(bB*4294963696+bA),aU)
*_i64(a,uint32(c)+32)=base.I64_extend_i32_s(ef)
aj=bx+bz
bC=aj+719468
if aj< -719468{goto J
}
bD=bC
K:bE=base.I64_div_s(bD,int64(146097))
v=bE*-146097+bC
hv=base.I64_div_u_s(v,int64(36524))
hw=base.I64_div_u_s(v,int64(146096))
bF=1460
hx=base.I64_div_u_s(v,bF)
ak=v+hv-(hw+hx)
hy=base.I64_div_u_s(ak,bF)
hz=base.I64_div_u_s(ak,int64(36500))
bG=base.I64_div_u_s(ak,int64(365))
bH=v-hy+hz+bG*-365
bI=bH*5+2
if uint64(bI)<1530{goto L
}
bJ= -9
M:bK=153
bL=base.I64_div_u_s(bI,bK)
bM=bJ+bL
*_i64(a,uint32(c)+8)=bM
hA=base.I64_div_u_s(bL*bK+2,int64(5))
*_i64(a,uint32(c)+16)=bH-hA+1
*_i64(a,uint32(c))=base.I64_extend_i32_u(base.B2i32(bM<3))+(bG+bE*400)
eg=Fn169(m,9236548,13,c,0)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
Fn369(m,c)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
Fn11554(m,b+168,8930911,4,eg)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
P=l-16
ek= *_i32(a,uint32(P))
el= *_i32(a,uint32(ek)+88)
hB=int64(*_i32(a,uint32(el)))
Fn11550(m,b+168,8507242,6,hB)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en= *_i32(a,uint32(P))
eo= *_i32(a,uint32(en)+88)
ep= *_i32(a,uint32(eo)+4)
Fn11552(m,b+168,8465212,5,base.B2i32(ep!=0))
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
aV= *_i32(a,uint32(P))
er= *_i32(a,uint32(aV)+88)
a9=aV+92
ba=er
goto e
J:bD=aj+573372
goto K
L:bJ=3
goto M
N:f7=Fn170(m,9236548,13,K,0)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
Fn11554(m,b+168,8930911,4,f7)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ga= *_i32(a,uint32(d))
gb= *_i32(a,uint32(ga)+88)
h9=int64(*_i32(a,uint32(gb)))
Fn11550(m,b+168,8507242,6,h9)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
gd= *_i32(a,uint32(d))
ge= *_i32(a,uint32(gd)+88)
gf= *_i32(a,uint32(ge)+4)
Fn11552(m,b+168,8465212,5,base.B2i32(gf!=0))
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
a8= *_i32(a,uint32(d))
gh= *_i32(a,uint32(a8)+88)
a9=a8+92
ba=gh
goto e
m:es= *_i32(a,uint32(E)+80)
Q=es
r= -1
J=0
O:hC= *_i64(a,uint32(Q))
if ag<hC{goto P
}
b4=J+1
if bN!=b4{Q=Q+8
r=r+1
J=b4
goto O
}
a0= *_i32(a,uint32(E)+140)
if a0==0{goto f
}
eQ= *_i32(a,uint32(a0)+36)
if eQ==0{goto f
}
F=Fn359(m,ag,E)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS=Fn13254(m)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
*_i32(a,uint32(b)+176)=775
*_i32(a,uint32(b)+168)=eS
hL= *_i64(a,uint32(b)+160)
Fn11550(m,b+168,8543613,2,hL)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
ao= *_i64(a,uint32(b)+160)
f=Fn368(m)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
T=0
*_i32(a,uint32(f)+212)=T
*_i64(a,uint32(f)+204)=4294967297
*_i64(a,uint32(f)+176)=ao
*_i32(a,uint32(f)+68)=T
*_i32(a,uint32(f)+56)=T
ap=86400
b5=base.I64_div_s(ao,ap)
b6=ao-b5*ap
b7=b6>>63
b8=b7&ap+b6
a1=base.I32_wrap_i64(b8)
a2=60
eW=base.I32_rem_u_s(a1,a2)
*_i64(a,uint32(f)+40)=base.I64_extend_i32_u(eW)
eX=base.I32_div_u_s(a1,int32(3600))
b9=base.I64_extend_i32_u(eX)
*_i64(a,uint32(f)+24)=b9
eY=base.I32_div_s(base.I32_wrap_i64(b9*4294963696+b8),a2)
*_i64(a,uint32(f)+32)=base.I64_extend_i32_s(eY)
aq=b5+b7
ca=aq+719468
if aq< -719468{goto Q
}
cb=ca
R:cc=base.I64_div_s(cb,int64(146097))
x=cc*-146097+ca
hM=base.I64_div_u_s(x,int64(36524))
hN=base.I64_div_u_s(x,int64(146096))
cd=1460
hO=base.I64_div_u_s(x,cd)
ar=x+hM-(hN+hO)
hP=base.I64_div_u_s(ar,cd)
hQ=base.I64_div_u_s(ar,int64(36500))
ce=base.I64_div_u_s(ar,int64(365))
cf=x-hP+hQ+ce*-365
cg=cf*5+2
if uint64(cg)<1530{goto S
}
ch= -9
T:ci=153
cj=base.I64_div_u_s(cg,ci)
ck=ch+cj
*_i64(a,uint32(f)+8)=ck
hR=base.I64_div_u_s(cj*ci+2,int64(5))
*_i64(a,uint32(f)+16)=cf-hR+1
*_i64(a,uint32(f))=base.I64_extend_i32_u(base.B2i32(ck<3))+(ce+cc*400)
eZ=Fn169(m,9236548,13,f,0)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
Fn369(m,f)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
Fn11554(m,b+168,8930911,4,eZ)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
hS=int64(*_i32(a,uint32(F)))
Fn11550(m,b+168,8507242,6,hS)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4= *_i32(a,uint32(F)+8)
Fn11552(m,b+168,8465212,5,base.B2i32(e4!=0))
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6= *_i32(a,uint32(F)+12)
Fn11555(m,b+168,8682107,4,e6)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8= *_i32(a,uint32(l1))
e9=Fn13301(m,e8,b+168)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
Fn377(m,F)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto c
P:et=Fn13254(m)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
*_i32(a,uint32(b)+176)=775
*_i32(a,uint32(b)+168)=et
hD= *_i64(a,uint32(b)+160)
Fn11550(m,b+168,8543613,2,hD)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
K= *_i64(a,uint32(b)+160)
if J==0{goto N
}
e=Fn368(m)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
R=0
*_i32(a,uint32(e)+212)=R
*_i64(a,uint32(e)+204)=4294967297
*_i64(a,uint32(e)+176)=K
*_i32(a,uint32(e)+68)=R
*_i32(a,uint32(e)+56)=R
al=86400
bO=base.I64_div_s(K,al)
bP=K-bO*al
bQ=bP>>63
bR=bQ&al+bP
aW=base.I32_wrap_i64(bR)
aX=60
ex=base.I32_rem_u_s(aW,aX)
*_i64(a,uint32(e)+40)=base.I64_extend_i32_u(ex)
ey=base.I32_div_u_s(aW,int32(3600))
bS=base.I64_extend_i32_u(ey)
*_i64(a,uint32(e)+24)=bS
ez=base.I32_div_s(base.I32_wrap_i64(bS*4294963696+bR),aX)
*_i64(a,uint32(e)+32)=base.I64_extend_i32_s(ez)
am=bO+bQ
bT=am+719468
if am< -719468{goto U
}
bU=bT
V:bV=base.I64_div_s(bU,int64(146097))
w=bV*-146097+bT
hE=base.I64_div_u_s(w,int64(36524))
hF=base.I64_div_u_s(w,int64(146096))
bW=1460
hG=base.I64_div_u_s(w,bW)
an=w+hE-(hF+hG)
hH=base.I64_div_u_s(an,bW)
hI=base.I64_div_u_s(an,int64(36500))
bX=base.I64_div_u_s(an,int64(365))
bY=w-hH+hI+bX*-365
bZ=bY*5+2
if uint64(bZ)<1530{goto W
}
b0= -9
X:b1=153
b2=base.I64_div_u_s(bZ,b1)
b3=b0+b2
*_i64(a,uint32(e)+8)=b3
hJ=base.I64_div_u_s(b2*b1+2,int64(5))
*_i64(a,uint32(e)+16)=bY-hJ+1
*_i64(a,uint32(e))=base.I64_extend_i32_u(base.B2i32(b3<3))+(bX+bV*400)
eA=Fn169(m,9236548,13,e,0)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
Fn369(m,e)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
Fn11554(m,b+168,8930911,4,eA)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
aY= *_i32(a,uint32(d))
eE= *_i32(a,uint32(aY)+88)
eF= *_i32(a,uint32(aY)+84)
eG=int32(*_u8(a,uint32(eF+r)))
hK=int64(*_i32(a,uint32(eE+eG*20)))
Fn11550(m,b+168,8507242,6,hK)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
aZ= *_i32(a,uint32(d))
eI= *_i32(a,uint32(aZ)+88)
eJ= *_i32(a,uint32(aZ)+84)
eK=int32(*_u8(a,uint32(eJ+r)))
eL= *_i32(a,uint32(eI+eK*20)+4)
Fn11552(m,b+168,8465212,5,base.B2i32(eL!=0))
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
S= *_i32(a,uint32(d))
eN= *_i32(a,uint32(S)+88)
eO= *_i32(a,uint32(S)+84)
eP=int32(*_u8(a,uint32(eO+r)))
bb=S+92
bc=eN+eP*20
L=J
goto d
U:bU=am+573372
goto V
W:b0=3
goto X
f:fc=Fn13254(m)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
*_i32(a,uint32(b)+176)=775
*_i32(a,uint32(b)+168)=fc
hT= *_i64(a,uint32(b)+160)
Fn11550(m,b+168,8543613,2,hT)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
as= *_i64(a,uint32(b)+160)
g=Fn368(m)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
U=0
*_i32(a,uint32(g)+212)=U
*_i64(a,uint32(g)+204)=4294967297
*_i64(a,uint32(g)+176)=as
*_i32(a,uint32(g)+68)=U
*_i32(a,uint32(g)+56)=U
at=86400
cl=base.I64_div_s(as,at)
cm=as-cl*at
cn=cm>>63
co=cn&at+cm
a3=base.I32_wrap_i64(co)
a4=60
fg=base.I32_rem_u_s(a3,a4)
*_i64(a,uint32(g)+40)=base.I64_extend_i32_u(fg)
fh=base.I32_div_u_s(a3,int32(3600))
cp=base.I64_extend_i32_u(fh)
*_i64(a,uint32(g)+24)=cp
fi=base.I32_div_s(base.I32_wrap_i64(cp*4294963696+co),a4)
*_i64(a,uint32(g)+32)=base.I64_extend_i32_s(fi)
au=cl+cn
cq=au+719468
if au< -719468{goto Y
}
cr=cq
Z:cs=base.I64_div_s(cr,int64(146097))
y=cs*-146097+cq
hU=base.I64_div_u_s(y,int64(36524))
hV=base.I64_div_u_s(y,int64(146096))
ct=1460
hW=base.I64_div_u_s(y,ct)
av=y+hU-(hV+hW)
hX=base.I64_div_u_s(av,ct)
hY=base.I64_div_u_s(av,int64(36500))
cu=base.I64_div_u_s(av,int64(365))
cv=y-hX+hY+cu*-365
cw=cv*5+2
if uint64(cw)<1530{goto aa
}
cx= -9
ab:cy=153
cz=base.I64_div_u_s(cw,cy)
cA=cx+cz
*_i64(a,uint32(g)+8)=cA
hZ=base.I64_div_u_s(cz*cy+2,int64(5))
*_i64(a,uint32(g)+16)=cv-hZ+1
*_i64(a,uint32(g))=base.I64_extend_i32_u(base.B2i32(cA<3))+(cu+cs*400)
fj=Fn169(m,9236548,13,g,0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
Fn369(m,g)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
Fn11554(m,b+168,8930911,4,fj)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
V= *_i32(a,uint32(d))
fn= *_i32(a,uint32(V)+88)
fo= *_i32(a,uint32(V)+84)
fp= *_i32(a,uint32(V)+56)
fq=int32(*_u8(a,uint32(fo+fp-1)))
h0=int64(*_i32(a,uint32(fn+fq*20)))
Fn11550(m,b+168,8507242,6,h0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
W= *_i32(a,uint32(d))
fs= *_i32(a,uint32(W)+88)
ft= *_i32(a,uint32(W)+84)
fu= *_i32(a,uint32(W)+56)
fv=int32(*_u8(a,uint32(ft+fu-1)))
fw= *_i32(a,uint32(fs+fv*20)+4)
Fn11552(m,b+168,8465212,5,base.B2i32(fw!=0))
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
G= *_i32(a,uint32(d))
fy= *_i32(a,uint32(G)+92)
fz= *_i32(a,uint32(G)+88)
fA= *_i32(a,uint32(G)+84)
fB= *_i32(a,uint32(G)+56)
fC=int32(*_u8(a,uint32(fA+fB-1)))
fD= *_i32(a,uint32(fz+fC*20)+8)
Fn11555(m,b+168,8682107,4,fy+fD)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF= *_i32(a,uint32(l1))
fG=Fn13301(m,fF,b+168)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
goto c
Q:cb=aq+573372
goto R
S:ch=3
goto T
Y:cr=au+573372
goto Z
aa:cx=3
goto ab
n:cH=ay+573372
goto o
p:cN=3
goto q
F:cY=aC+573372
goto G
H:c4=3
goto I
r:dc=aF+573372
goto s
t:dm=3
goto u
v:ds=aH+573372
goto w
x:dC=3
goto y
A: *_i64(a,uint32(bo))=aK
*_i64(a,uint32(p+16))=aL
iL=int64(*_i32(a,uint32(k)+44))
*_i64(a,uint32(bn))=iL
iM=int64(*_i32(a,uint32(k)+40))
*_i64(a,uint32(p+64))=iM
goto B
C:iP= *_i64(a,uint32(b)+160)
q=b+72
bs=0
N=iP
ad=br
ac:ae=q-48
aM= *_i64(a,uint32(ae))
if aM<=aE{aR=N
I=ad
goto g
}
if aM<N{aR=N
I=ad
goto g
}
iQ= *_i64(a,uint32(b)+152)
if iQ<aM{goto b
}
g1=Fn13254(m)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
*_i32(a,uint32(b)+176)=775
*_i32(a,uint32(b)+168)=g1
iR= *_i64(a,uint32(ae))
Fn11550(m,b+168,8543613,2,iR)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
aN= *_i64(a,uint32(ae))
j=Fn368(m)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
af=0
*_i32(a,uint32(j)+212)=af
*_i64(a,uint32(j)+204)=4294967297
*_i64(a,uint32(j)+176)=aN
*_i32(a,uint32(j)+68)=af
*_i32(a,uint32(j)+56)=af
aO=86400
dG=base.I64_div_s(aN,aO)
dH=aN-dG*aO
dI=dH>>63
dJ=dI&aO+dH
bt=base.I32_wrap_i64(dJ)
bu=60
g5=base.I32_rem_u_s(bt,bu)
*_i64(a,uint32(j)+40)=base.I64_extend_i32_u(g5)
g6=base.I32_div_u_s(bt,int32(3600))
dK=base.I64_extend_i32_u(g6)
*_i64(a,uint32(j)+24)=dK
g7=base.I32_div_s(base.I32_wrap_i64(dK*4294963696+dJ),bu)
*_i64(a,uint32(j)+32)=base.I64_extend_i32_s(g7)
aP=dG+dI
dL=aP+719468
if aP< -719468{goto ad
}
dM=dL
ae:dN=base.I64_div_s(dM,int64(146097))
D=dN*-146097+dL
iS=base.I64_div_u_s(D,int64(36524))
iT=base.I64_div_u_s(D,int64(146096))
dO=1460
iU=base.I64_div_u_s(D,dO)
aQ=D+iS-(iT+iU)
iV=base.I64_div_u_s(aQ,dO)
iW=base.I64_div_u_s(aQ,int64(36500))
dP=base.I64_div_u_s(aQ,int64(365))
dQ=D-iV+iW+dP*-365
dR=dQ*5+2
if uint64(dR)<1530{goto af
}
dS= -9
ag:dT=153
dU=base.I64_div_u_s(dR,dT)
dV=dS+dU
*_i64(a,uint32(j)+8)=dV
iX=base.I64_div_u_s(dU*dT+2,int64(5))
*_i64(a,uint32(j)+16)=dQ-iX+1
*_i64(a,uint32(j))=base.I64_extend_i32_u(base.B2i32(dV<3))+(dP+dN*400)
g8=Fn169(m,9236548,13,j,0)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
Fn369(m,j)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
Fn11554(m,b+168,8930911,4,g8)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
hc= *_i32(a,uint32(u))
hd= *_i32(a,uint32(hc)+88)
he= *_i32(a,uint32(q))
iY=int64(*_i32(a,uint32(hd+he*20)))
Fn11550(m,b+168,8507242,6,iY)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
hg= *_i32(a,uint32(u))
hh= *_i32(a,uint32(hg)+88)
hi= *_i32(a,uint32(q))
hj= *_i32(a,uint32(hh+hi*20)+4)
Fn11552(m,b+168,8465212,5,base.B2i32(hj!=0))
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
bv= *_i32(a,uint32(u))
hl= *_i32(a,uint32(bv)+92)
hm= *_i32(a,uint32(bv)+88)
hn= *_i32(a,uint32(q))
ho= *_i32(a,uint32(hm+hn*20)+8)
Fn11555(m,b+168,8682107,4,hl+ho)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
hq= *_i32(a,uint32(l1))
hr=Fn13301(m,hq,b+168)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
ht= *_i32(a,uint32(b)+16)
iZ= *_i64(a,uint32(b)+160)
aR=iZ
I=ht
g:bw=bs+1
if uint32(bw)<uint32(I){q=q+8
bs=bw
N=aR
ad=I
goto ac
}
goto D
ad:dM=aP+573372
goto ae
af:dS=3
goto ag
}
func Fn505(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,bA,bB,bC,b,ah,bD,w,bE,j,ai,O,h,x,bF,aj int32
var bG,P,Q,ak,al,am,y,an,z,ao,bH,bI,ap,bJ,aq,bK int32
var ar,bL,bM,bN,as,A,k,at,au,av,aw,bO,ax,bP,l,c int32
var bQ,bR,bS,ay,az,R,bT,aA,bU,aB,aC,bV,n,aD,bW,B int32
var bX,bY,aE,bZ,b0,b1,b2,C,b3,D,S,T,b4,b5,b6,b7 int32
var b8,b9,ca,cb,aF,U,cc,aG,cd,ce,cf,cg,ch,ci,cj,ck int32
var aH,V,cl,aI,cm,aJ,aK,cn,o,aL,co,E,cp,cq,aM,cr int32
var F,cs,ct,aN,cu,aO,aP,cv,p,aQ,cw,G,cx,cy,aR,cz int32
var W,cA,cB,aS,cC,aT,aU,cD,q,aV,cE,H,cF,cG,aW,cH int32
var cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,X,aX int32
var aY,cW,I,cX,Y,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,aZ int32
var c8,a0,r,c9,da,a1,db,dc,a2,J,Z,dd,de,df,dg,dh int32
var di,dj,dk,a3,dl,dm,dn,do,a4,a5,dp,a6,dq,dr,ds,dt int32
var du,a7,a8,a9,ba,bb,aa,ab,dv,e,dw,bc,ac,dx,dy,dz int32
var dA,bd,dB,dC,i,dD,be,dE,ad,d,dF,bf,dG,bg,bh,dH int32
var s,bi,dI,K,dJ,dK,bj,dL,dM,u,bk,ae,dN,af,dO,bl int32
var bm,dP,dQ,dR,dS,dT,dU,dV,f,dW,dX,L,t,N,dY,dZ int32
var d0,g,d1,d2,d3,bn,d4,d5,d6,d7,d8,d9,bo,ea,eb,ec int32
var ed,ee,ef,bp,eg,eh,ei,ej,ek,el,em,en,bq,eo,ag,ep int32
var eq,er,br,es,et,eu,ev,ew,ex,ey,ez,bs,eA,eB,eC,bt int32
var eD,eE,eF,bu,bv,bw,bx,by,bz,eG,eH,eI,eJ,eK,eL,eM int32
var eN,eO,eP,eQ,eR int32
var eS,eT int64
_,_,_,_,_,_,_,_,_,_,_,_,_=cd,dn,dB,d2,d6,d8,ec,ee,ei,ek,em,eE,eL
v=0
bA=m.G0
bB=m.G4
if bA-bB<65536{goto q
}
bC=m.G0
b=bC-320
m.G0=b
ah= *_i32(a,uint32(l0)+28)
if uint32(ah-3)<=4294967293{goto r
}
j=l0+48
ai=int32(*_u8(a,uint32(l0)+56))
if ai==8{goto s
}
ap=ai
t:if ap&255==6{goto u
}
aq=Fn11520(m,j,1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if aq!=0{as=aq
goto k
}
ar= *(*int32)(unsafe.Add(a,_consts[1]))
if ar==0{goto v
}
bM= *_i32(a,uint32(ar)+4)
Fn11503(m,5,1,bM+20,0,j)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
c:m.G0=b+320
return
q:base.Wasm_trap_unreachable()
for{}
r:Fn11502(m,1,2)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
w=0
Fn11503(m,1,w,w,w,w)
a=m.M
bE=m.ExcPending
if bE==0{goto c
}
a:return
d:at=1
if ah==at{l=at
goto e
}
au=int32(*_u8(a,uint32(l0)+72))
if au==3{l=1
goto e
}
if au!=2{goto w
}
l=0
e:c=Fn567(m,A,k,1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if c==0{goto x
}
bR=Fn13254(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bR
ay= *_i32(a,uint32(c)+40)
az=0
R=Fn19864(m,ay,az,az)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if R==0{goto y
}
Fn11555(m,l1,8939413,4,R)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn18829(m,R,9127275,1424)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn560(m,l1,8519893,ay,l)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
C=0
b3=m.G0
D=b3-32
m.G0=D
S= *_i32(a,uint32(c)+40)
T=Fn18003(m,C,9420218,C)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn19981(m,S,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5<0{U=C
goto l
}
if T==0{U=C
goto l
}
b7= *_i32(a,uint32(S)+12)
b8= *_i32(a,uint32(S)+16)
b9=Fn18001(m,b7,b8,D,0,T)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(D))
if b9!=0{goto z
}
aF=0
A:U=aF
l:Fn17981(m,T)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
aG=32
m.G0=D+aG
*_i32(a,uint32(b))=U
cd=Fn11088(m,b+16,aG,8426651,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn11555(m,l1,8830266,4,b+16)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(c)+28)
Fn560(m,l1,8655574,cg,l)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=Fn19871(m,c)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn11550(m,l1,8742621,7,base.I64_extend_i32_s(ci))
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
aH=c+4
V=Fn17003(m,aH,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if V==0{goto B
}
F=Fn17277(m,V)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
Fn17307(m,V)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if F==0{goto C
}
W=Fn19785(m,0,aH)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if W==0{goto D
}
Fn11555(m,l1,8680286,12,W)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn18829(m,W,9127275,1463)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn11555(m,l1,8430828,15,F)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn18829(m,F,9127275,1467)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(c)+32)
Fn561(m,l1,8773489,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(c)+36)
Fn561(m,l1,8707283,cO)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(c)+32)
eS=Fn562(m,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn11550(m,l1,8527320,16,eS)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(c)+36)
eT=Fn562(m,cT)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn11550(m,l1,8527305,14,eT)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
X=0
aX= *_i32(a,uint32(c)+200)
if aX==X{I=X
goto m
}
aY= *_i32(a,uint32(aX)+8)
if aY==0{I=X
goto m
}
cW= *_i32(a,uint32(aY)+8)
I=cW
m:if I!=0{goto E
}
F:Y=Fn20030(m,c)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ=Fn19057(m,Y)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn11555(m,l1,9243211,15,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn19058(m,Y)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn11555(m,l1,9248787,15,c2)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn11550(m,l1,9313381,16,base.I64_extend_i32_s(Y))
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=Fn13254(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
*_i32(a,uint32(b)+312)=775
*_i32(a,uint32(b)+304)=c6
aZ= *(*int32)(unsafe.Add(a,_consts[2]))
if aZ==0{goto G
}
c8=Fn19452(m,aZ)
a=m.M
a0=c8+10
H:if 0<a0{goto I
}
J:Fn11557(m,l1,8587351,8,b+304)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr=Fn13254(m)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(b)+312)=775
*_i32(a,uint32(b)+304)=dr
dt=Fn13254(m)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(b)+296)=775
*_i32(a,uint32(b)+288)=dt
a7= *_i32(a,uint32(c)+56)
if a7!=0{goto K
}
bb=0
L:if 0<bb{goto M
}
Fn11557(m,l1,8564838,10,b+304)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
N:Fn13803(m,b+288)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
O:if k==0{goto c
}
Fn20024(m,c)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
goto c
k:A=0
k=as
goto d
s:O= *_i32(a,uint32(j))
h= *(*int32)(unsafe.Add(a,_consts[1]))
if h==0{A=O
k=v
goto d
}
x= *_i32(a,uint32(O)+16)
if x==h{A=O
k=v
goto d
}
bF=int32(*_u8(a,uint32(h)+16))
if bF&1!=0{goto P
}
am=x
Q:y= *_i32(a,uint32(am)+8)
an=base.B2i32(y==h)
if y==h{z=an
goto f
}
if y!=0{am=y
goto Q
}
z=an
f:ao=z
R:if ao!=0{goto S
}
bI=int32(*_u8(a,uint32(l0)+56))
ap=bI
goto t
P:aj= *_i32(a,uint32(x)+312)
if aj==0{goto T
}
bG= *_i32(a,uint32(x)+328)
P=bG
Q=aj-1
U:ak= *_i32(a,uint32(P))
al=base.B2i32(ak==h)
if ak==h{z=al
goto f
}
if Q!=0{P=P+4
Q=Q-1
goto U
}
z=al
goto f
T:ao=0
goto R
S:bH= *_i32(a,uint32(j))
A=bH
k=v
goto d
u:bJ= *_i32(a,uint32(j))
as=bJ
goto k
v:Fn11503(m,9,1,0,34,j)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto c
w:av=l0- -64
aw=Fn11523(m,av,2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if aw!=2{l=base.B2i32(aw!=0)
goto e
}
ax=2
Fn11503(m,9,ax,0,ax,av)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto c
x: *_i32(a,uint32(l1)+8)=2
goto c
b:eP= *_i32(a,uint32(l1))
Fn13315(m,eP)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if k!=0{goto V
}
n: *_i32(a,uint32(l1)+8)=2
goto c
y:aA=Fn17917(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if aA==0{goto b
}
aB= *(*int32)(unsafe.Add(a,_consts[3]))
if aB==0{goto W
}
n=aB
X:aD=aA
Y:bW= *_i32(a,uint32(n)+64)
B=base.I32_rem_s(bW+1,int32(16))
*_i32(a,uint32(n)+64)=B
bX= *_i32(a,uint32(n)+68)
if bX==B{goto Z
}
aa: *_i32(a,uint32(n+B<<2))=aD
aE=Fn17917(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if aE!=0{aD=aE
goto Y
}
goto b
W:aC=Fn11492(m,1,72)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=aC
n=aC
goto X
Z:bY=base.I32_rem_s(base.I32_extend8_s(B+1),int32(16))
*_i32(a,uint32(n)+68)=bY
goto aa
z:aF=cb
goto A
B:aI=Fn17917(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aI==0{goto b
}
aJ= *(*int32)(unsafe.Add(a,_consts[3]))
if aJ==0{goto ab
}
o=aJ
ac:aL=aI
ad:co= *_i32(a,uint32(o)+64)
E=base.I32_rem_s(co+1,int32(16))
*_i32(a,uint32(o)+64)=E
cp= *_i32(a,uint32(o)+68)
if cp==E{goto ae
}
af: *_i32(a,uint32(o+E<<2))=aL
aM=Fn17917(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if aM!=0{aL=aM
goto ad
}
goto b
ab:aK=Fn11492(m,1,72)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=aK
o=aK
goto ac
ae:cq=base.I32_rem_s(base.I32_extend8_s(E+1),int32(16))
*_i32(a,uint32(o)+68)=cq
goto af
C:aN=Fn17917(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if aN==0{goto b
}
aO= *(*int32)(unsafe.Add(a,_consts[3]))
if aO==0{goto ag
}
p=aO
ah:aQ=aN
ai:cw= *_i32(a,uint32(p)+64)
G=base.I32_rem_s(cw+1,int32(16))
*_i32(a,uint32(p)+64)=G
cx= *_i32(a,uint32(p)+68)
if cx==G{goto aj
}
ak: *_i32(a,uint32(p+G<<2))=aQ
aR=Fn17917(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if aR!=0{aQ=aR
goto ai
}
goto b
ag:aP=Fn11492(m,1,72)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=aP
p=aP
goto ah
aj:cy=base.I32_rem_s(base.I32_extend8_s(G+1),int32(16))
*_i32(a,uint32(p)+68)=cy
goto ak
D:Fn18829(m,F,9127275,1457)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aS=Fn17917(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if aS==0{goto b
}
aT= *(*int32)(unsafe.Add(a,_consts[3]))
if aT==0{goto al
}
q=aT
am:aV=aS
an:cE= *_i32(a,uint32(q)+64)
H=base.I32_rem_s(cE+1,int32(16))
*_i32(a,uint32(q)+64)=H
cF= *_i32(a,uint32(q)+68)
if cF==H{goto ao
}
ap: *_i32(a,uint32(q+H<<2))=aV
aW=Fn17917(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if aW!=0{aV=aW
goto an
}
goto b
al:aU=Fn11492(m,1,72)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=aU
q=aU
goto am
ao:cG=base.I32_rem_s(base.I32_extend8_s(H+1),int32(16))
*_i32(a,uint32(q)+68)=cG
goto ap
E:Fn11555(m,l1,8602985,5,I)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto F
G:a0=10
goto H
I:r=0
aq:c9=Fn13254(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=c9
a1=0
if a1<=r{goto ar
}
a2=a1
as:J=a2
at:Z= *_i32(a,uint32(J))
dd=Fn19714(m,c,Z,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn11560(m,b+16,0,base.B2i32(dd!=0))
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg=Fn19714(m,c,Z,1)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn11560(m,b+16,1,base.B2i32(dg!=0))
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if l!=0{goto au
}
dk= *_i32(a,uint32(J)+16)
a3=dk
av:Fn11563(m,b+16,2,a3)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(b)+304)
dn=Fn13303(m,dm,base.I64_extend_i32_s(Z),b+16)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
a4=r+1
a5= *(*int32)(unsafe.Add(a,_consts[2]))
if a5==0{goto aw
}
dp=Fn19452(m,a5)
a=m.M
a6=dp+10
ax:if a4<a6{r=a4
goto aq
}
goto J
ar:if!(uint32(r)<=9){db= *(*int32)(unsafe.Add(a,_consts[2]))
dc=Fn19453(m,db,r-10)
a=m.M
a2=dc
goto as
}
J=r*28+27911664
goto at
au:dj= *_i32(a,uint32(J)+20)
a3=dj
goto av
aw:a6=10
goto ax
g:Fn13803(m,b+304)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
Fn13803(m,b+288)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
goto b
h:eL=Fn17198(m,d)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
goto g
K:a8=Fn19452(m,a7)
a=m.M
a9=0
if a9<a8{goto ay
}
ba=a9
az:bb=ba
goto L
ay:ba=a8
goto az
M:aa=0
ab=v
aA:dv= *_i32(a,uint32(c)+56)
e=Fn19877(m,dv,aa)
a=m.M
if e==0{goto aB
}
dw= *_i32(a,uint32(e))
bc=dw
aC:ac=Fn19065(m,bc)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if ac!=0{goto aD
}
if e==0{goto aE
}
dA= *_i32(a,uint32(e))
bd=dA
aF:dB=Fn19064(m,b+16,255,bd,1)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
i=b+16
aG:if e==0{goto aH
}
dD= *_i32(a,uint32(e)+4)
be=base.B2i32(0<dD)
aI:if be!=0{goto aJ
}
ad=ab
aK:d=Fn17197(m,24127388)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if d==0{goto aL
}
if ac==85{goto aM
}
ev=Fn19713(m,d,e,0)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if 0<ev{goto aN
}
if e!=0{goto aO
}
bt=0
aP:Fn561(m,b+304,i,bt)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
o:eE=Fn17198(m,d)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
bu=aa+1
bv= *_i32(a,uint32(c)+56)
if bv!=0{goto aQ
}
bz=0
aR:if bu<bz{aa=bu
ab=ad
goto aA
}
Fn11557(m,l1,8564838,10,b+304)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if ad<=0{goto N
}
Fn11557(m,l1,8564891,18,b+288)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto O
aB:bc=0
goto aC
aD:dy=Fn19057(m,ac)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
i=dy
goto aG
aE:bd=0
goto aF
aH:be=0
goto aI
aJ:Fn11571(m,b+288,i)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
ad=ab+1
goto aK
aL:bf=Fn17917(m)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if bf==0{goto g
}
bg= *(*int32)(unsafe.Add(a,_consts[3]))
if bg==0{goto aS
}
s=bg
aT:bi=bf
aU:dI= *_i32(a,uint32(s)+64)
K=base.I32_rem_s(dI+1,int32(16))
*_i32(a,uint32(s)+64)=K
dJ= *_i32(a,uint32(s)+68)
if dJ==K{goto aV
}
aW: *_i32(a,uint32(s+K<<2))=bi
bj=Fn17917(m)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if bj!=0{bi=bj
goto aU
}
goto g
aS:bh=Fn11492(m,1,72)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=bh
s=bh
goto aT
aV:dK=base.I32_rem_s(base.I32_extend8_s(K+1),int32(16))
*_i32(a,uint32(s)+68)=dK
goto aW
aM:dM=m.G0
u=dM-16
m.G0=u
bk= -1
ae=Fn19680(m,e)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if ae==0{ag=bk
goto p
}
if e!=0{goto aX
}
af=0
aY:dO= *_i32(a,uint32(af)+8)
*_i32(a,uint32(u)+12)=dO
bl= *_i32(a,uint32(af))
bm= *_i32(a,uint32(ae)+8)
if bm!=0{goto aZ
}
dT= *_i32(a,uint32(ae)+20)
dU=m.T0[dT].(func(*base.Module,int32,int32,int32)int32)(m,0,u+12,bl)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
f=dU
a0:if f==0{goto a1
}
if f==0{goto a2
}
dX= *_i32(a,uint32(f))
L=dX
a3:if 0<L{goto a4
}
a5:Fn19451(m,f,301)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ag=0
p:m.G0=u+16
if ag!=0{goto h
}
ep=Fn17205(m,d,115,0,b+284)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep<=0{goto h
}
er=Fn37997(m,i)
a=m.M
br= *_i32(a,uint32(b)+284)
es= *_i32(a,uint32(br)+4)
et= *_i32(a,uint32(br))
Fn11556(m,b+304,i,er,es,et)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto o
aX:af=e+8
goto aY
aZ:dP=m.T0[bm].(func(*base.Module)int32)(m)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
dR=Fn17080(m,0,u+12,bl,dP)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
f=dR
goto a0
a1:Fn492(m)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
ag=bk
goto p
a2:L= -1
goto a3
a4:t=0
a6:N=0
if f==N{g=N
goto i
}
if t<0{g=N
goto i
}
dY= *_i32(a,uint32(f))
if dY<=t{g=N
goto i
}
dZ= *_i32(a,uint32(f)+4)
d0= *_i32(a,uint32(dZ+t<<2))
g=d0
i:d1= *_i32(a,uint32(g))
switch d1-1{case 0:goto a7
case 1:goto a8
default:case 5:goto a9
}
ek=Fn19745(m,d,g)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
j:if t<L-1{goto ba
}
bb:bq=t+1
if L!=bq{t=bq
goto a6
}
goto a5
a9:ee=Fn17213(m,d,9362230)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
bp= *_i32(a,uint32(g)+4)
eg= *_i32(a,uint32(bp)+8)
eh= *_i32(a,uint32(bp))
ei=Fn17210(m,d,eg,eh)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
goto j
a8:d8=Fn17213(m,d,9362143)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
bo= *_i32(a,uint32(g)+4)
ea= *_i32(a,uint32(bo)+8)
eb= *_i32(a,uint32(bo))
ec=Fn17210(m,d,ea,eb)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto j
a7:d2=Fn17213(m,d,9361419)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
bn= *_i32(a,uint32(g)+4)
d4= *_i32(a,uint32(bn)+8)
d5= *_i32(a,uint32(bn))
d6=Fn17210(m,d,d4,d5)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto j
ba:em=Fn17213(m,d,9716809)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto bb
aN:ex=Fn17205(m,d,115,0,b+284)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if ex<=0{goto h
}
ez=Fn37997(m,i)
a=m.M
bs= *_i32(a,uint32(b)+284)
eA= *_i32(a,uint32(bs)+4)
eB= *_i32(a,uint32(bs))
Fn11556(m,b+304,i,ez,eA,eB)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
goto o
aO:bt=e+8
goto aP
aQ:bw=Fn19452(m,bv)
a=m.M
bx=0
if bx<bw{goto bc
}
by=bx
bd:bz=by
goto aR
bc:by=bw
goto bd
V:Fn20024(m,c)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
goto n
goto n
}
func Fn2695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var V,bT,f,aT,aU,W,aV,k,aW,aX,l,aY,n,bU,t,aZ int32
var u,X,v,w,x,Y,Z,a0,o,a1,a2,a3,y,aa,a4,p int32
var a5,a6,a7,z,ab,a8,q,a9,ba,bb,ac,ad,bc,bd,A,be int32
var bf,G,H,I,J,bV,K,bW,bg,bX,L,ae,af,N,bY,B int32
var ag,O,bh,ah,e,ai,bZ,aj,ak,P,Q,R,b0,bi,al,bj int32
var bk,bl,bm,bn,bo,g,am,C,an,ao,ap,aq,ar,S,b1,as int32
var bp,b2,at,bq,b3,br,bs,b4,bt,au,bu,bv,h,av,D,aw int32
var ax,ay,az,aA,T,b5,aB,bw,b6,aC,bx,b7,by,bz,b8,bA int32
var aD,bB,bC,i,aE,r,aF,E,aG,aH,aI,b9,aJ,bD,ca,aK int32
var bE,cb,bF,bG,cc,bH,bI,bJ,j,aL,s,aM,F,aN,aO,aP int32
var cd,aQ,bK,ce,aR,bL,cf,bM,bN,cg,bO,bP,b,aS,ch,d int32
var ci,c,cj,ck,cl,cm,cn,co,cp,bQ,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL int32
var cM,cN,bR,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0 int32
var c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg int32
var dh,di,dj,bS int32
var U int64
V=0
bT=m.G0
f=bT-1408
m.G0=f
aT=3
aU=l4<<(uint(aT)%32)
W= -32
aV=4
k=aU&W|aV
aW=2
aX=l3<<(uint(aW)%32)
l=aX&W|aW
aY=l2<<(uint(aT)%32)
n=aY&W|aV
bU= *_i32(a,uint32(l1))
t= *_i32(a,uint32(l0)+12)
if t<=V{B=V
goto a
}
aZ=28
u=aU|aZ
X=1
v=aX|30
w=aY|aZ
x=l0+2064
Y=2147483647
Z=f+384
a0=t
e:o= *_i32(a,uint32(x-2048))
if o<n{goto f
}
if w<o{goto g
}
if(n+w)>>(uint(X)%32)<o{goto h
}
a3=w
i:y=0
aa=a3
b:a4=(o-aa)<<1
p= *_i32(a,uint32(x-1024))
if p<l{goto j
}
if v<p{goto k
}
if(l+v)>>(uint(X)%32)<p{goto l
}
a7=v
m:z=y
ab=a7
c:a8=(p-ab)*3
q= *_i32(a,uint32(x))
if q<k{goto n
}
if u<q{goto o
}
if(k+u)>>(uint(X)%32)<q{goto p
}
bb=u
q:ac=z
ad=bb
d: *_i32(a,uint32(Z))=ac
bc=q-ad
bd=a8*a8+a4*a4+bc*bc
if bd<Y{goto r
}
A=Y
s:be=4
bf=a0-1
if bf!=0{x=x+be
Y=A
Z=Z+be
a0=bf
goto e
}
G=0
if t!=1{goto t
}
af=G
N=G
u:bY= *_i32(a,uint32(f+384+af<<2))
if A<bY{B=N
goto a
}
*_u8(a,uint32(f+128+N))=uint8(af)
B=N+1
a:ag=V
v:O=f+384+ag
U=9223372034707292159
*_i64(a,uint32(O))=U
*_i64(a,uint32(O+24))=U
*_i64(a,uint32(O+16))=U
*_i64(a,uint32(O+8))=U
bh=ag+32
if bh!=512{ag=bh
goto v
}
if 0<B{goto w
}
x:b=f
aS=0
y:ch= *_i32(a,uint32(aS+(bU+l2&1073741820<<2)))
d=ch+l3&-8<<6+l4&-4<<1
ci=int32(*_u8(a,uint32(b)))
c=1
cj=ci+c
*_u16(a,uint32(d))=uint16(cj)
ck=int32(*_u8(a,uint32(b+c)))
cl=ck+c
*_u16(a,uint32(d)+2)=uint16(cl)
cm=int32(*_u8(a,uint32(b+2)))
cn=cm+c
*_u16(a,uint32(d)+4)=uint16(cn)
co=int32(*_u8(a,uint32(b+3)))
cp=co+c
*_u16(a,uint32(d)+6)=uint16(cp)
bQ=4
cq=int32(*_u8(a,uint32(b+bQ)))
cr=cq+c
*_u16(a,uint32(d- -64))=uint16(cr)
cs=int32(*_u8(a,uint32(b+5)))
ct=cs+c
*_u16(a,uint32(d+66))=uint16(ct)
cu=int32(*_u8(a,uint32(b+6)))
cv=cu+c
*_u16(a,uint32(d+68))=uint16(cv)
cw=int32(*_u8(a,uint32(b+7)))
cx=cw+c
*_u16(a,uint32(d+70))=uint16(cx)
cy=int32(*_u8(a,uint32(b+8)))
cz=cy+c
*_u16(a,uint32(d+128))=uint16(cz)
cA=int32(*_u8(a,uint32(b+9)))
cB=cA+c
*_u16(a,uint32(d+130))=uint16(cB)
cC=int32(*_u8(a,uint32(b+10)))
cD=cC+c
*_u16(a,uint32(d+132))=uint16(cD)
cE=int32(*_u8(a,uint32(b+11)))
cF=cE+c
*_u16(a,uint32(d+134))=uint16(cF)
cG=int32(*_u8(a,uint32(b+12)))
cH=cG+c
*_u16(a,uint32(d+192))=uint16(cH)
cI=int32(*_u8(a,uint32(b+13)))
cJ=cI+c
*_u16(a,uint32(d+194))=uint16(cJ)
cK=int32(*_u8(a,uint32(b+14)))
cL=cK+c
*_u16(a,uint32(d+196))=uint16(cL)
cM=int32(*_u8(a,uint32(b+15)))
cN=cM+c
*_u16(a,uint32(d+198))=uint16(cN)
bR=16
cO=int32(*_u8(a,uint32(b+bR)))
cP=cO+c
*_u16(a,uint32(d+256))=uint16(cP)
cQ=int32(*_u8(a,uint32(b+17)))
cR=cQ+c
*_u16(a,uint32(d+258))=uint16(cR)
cS=int32(*_u8(a,uint32(b+18)))
cT=cS+c
*_u16(a,uint32(d+260))=uint16(cT)
cU=int32(*_u8(a,uint32(b+19)))
cV=cU+c
*_u16(a,uint32(d+262))=uint16(cV)
cW=int32(*_u8(a,uint32(b+20)))
cX=cW+c
*_u16(a,uint32(d+320))=uint16(cX)
cY=int32(*_u8(a,uint32(b+21)))
cZ=cY+c
*_u16(a,uint32(d+322))=uint16(cZ)
c0=int32(*_u8(a,uint32(b+22)))
c1=c0+c
*_u16(a,uint32(d+324))=uint16(c1)
c2=int32(*_u8(a,uint32(b+23)))
c3=c2+c
*_u16(a,uint32(d+326))=uint16(c3)
c4=int32(*_u8(a,uint32(b+24)))
c5=c4+c
*_u16(a,uint32(d+384))=uint16(c5)
c6=int32(*_u8(a,uint32(b+25)))
c7=c6+c
*_u16(a,uint32(d+386))=uint16(c7)
c8=int32(*_u8(a,uint32(b+26)))
c9=c8+c
*_u16(a,uint32(d+388))=uint16(c9)
da=int32(*_u8(a,uint32(b+27)))
db=da+c
*_u16(a,uint32(d+390))=uint16(db)
dc=int32(*_u8(a,uint32(b+28)))
dd=dc+c
*_u16(a,uint32(d+448))=uint16(dd)
de=int32(*_u8(a,uint32(b+29)))
df=de+c
*_u16(a,uint32(d+450))=uint16(df)
dg=int32(*_u8(a,uint32(b+30)))
dh=dg+c
*_u16(a,uint32(d+452))=uint16(dh)
di=int32(*_u8(a,uint32(b+31)))
dj=di+c
*_u16(a,uint32(d+454))=uint16(dj)
bS=aS+bQ
if bS!=bR{b=b+32
aS=bS
goto y
}
m.G0=f+1408
return
f:a1=(o-n)<<1
y=a1*a1
aa=w
goto b
g:a2=(o-w)<<1
y=a2*a2
aa=n
goto b
h:a3=n
goto i
j:a5=(p-l)*3
z=a5*a5+y
ab=v
goto c
k:a6=(p-v)*3
z=a6*a6+y
ab=l
goto c
l:a7=l
goto m
n:a9=q-k
ac=a9*a9+z
ad=u
goto d
o:ba=q-u
ac=ba*ba+z
ad=k
goto d
p:bb=k
goto q
r:A=bd
goto s
t:H=f+384
I=G
J=G
z:bV= *_i32(a,uint32(H))
if bV<=A{goto A
}
K=J
B:bW= *_i32(a,uint32(H+4))
if bW<=A{goto C
}
L=K
D:ae=I+2
if t&2147483646!=ae{H=H+8
I=ae
J=L
goto z
}
if t&1==0{B=L
goto a
}
af=ae
N=L
goto u
A: *_u8(a,uint32(f+128+J))=uint8(I)
K=J+1
goto B
C:bg=1
bX=I+bg
*_u8(a,uint32(f+128+K))=uint8(bX)
L=K+bg
goto D
w:ah=0
E:e=int32(*_u8(a,uint32(f+128+ah)))
ai=e<<2
bZ= *_i32(a,uint32(l0+2064+ai))
aj=k-bZ
ak=aj<<4
P=ak+320
Q=ak+192
R=ak- -64
b0= *_i32(a,uint32(ai+(l0+16)))
bi=n-b0
al=bi<<6
bj= *_i32(a,uint32(ai+(l0+1040)))
bk=l-bj
bl=bk*72+144
bm=bk*3
bn=bi<<1
bo=bm*bm+bn*bn+aj*aj
am=f+384
an=bo
ap=bl
ar=0
g=am
C=an
ao=ap
aq=ar
F:S=aq+f
b1= *_i32(a,uint32(g))
if C<b1{goto G
}
H:as=C+R
bp=g+4
b2= *_i32(a,uint32(bp))
if as<b2{goto I
}
J:at=as+Q
bq=g+8
b3= *_i32(a,uint32(bq))
if at<b3{goto K
}
L:br=P+at
bs=g+12
b4= *_i32(a,uint32(bs))
if br<b4{goto M
}
N:bt=g+16
au=aq+4
if au!=32{am=bt
an=C+ao
ap=ao+288
ar=au
g=am
C=an
ao=ap
aq=ar
goto F
}
bu=au+f
bv=al+256+bo
av=bt
aw=bv
ay=0
aA=bl
h=av
D=aw
ax=ay
az=aA
O:T=ax+bu
b5= *_i32(a,uint32(h))
if D<b5{goto P
}
Q:aB=D+R
bw=h+4
b6= *_i32(a,uint32(bw))
if aB<b6{goto R
}
S:aC=aB+Q
bx=h+8
b7= *_i32(a,uint32(bx))
if aC<b7{goto T
}
U:by=P+aC
bz=h+12
b8= *_i32(a,uint32(bz))
if by<b8{goto V
}
W:bA=h+16
aD=ax+4
if aD!=32{av=bA
aw=D+az
ay=aD
aA=az+288
h=av
D=aw
ax=ay
az=aA
goto O
}
bB=int32(uint32(l3)>>3)*2304-bj*72
bC=bv+al+768
aE=bA
aF=aD+bu
aG=bC
aI=288
i=aE
r=aF
E=aG
aH=aI
X:b9= *_i32(a,uint32(i))
if E<b9{goto Y
}
Z:aJ=E+R
bD=i+4
ca= *_i32(a,uint32(bD))
if aJ<ca{goto aa
}
ab:aK=aJ+Q
bE=i+8
cb= *_i32(a,uint32(bE))
if aK<cb{goto ac
}
ad:bF=aK+P
bG=i+12
cc= *_i32(a,uint32(bG))
if bF<cc{goto ae
}
af:bH=r+4
bI=i+16
bJ=aH+288
if bJ!=2592{aE=bI
aF=bH
aG=E+(bB+aH)
aI=bJ
i=aE
r=aF
E=aG
aH=aI
goto X
}
aL=bI
aM=bH
aN=bC+al+1280
aP=288
j=aL
s=aM
F=aN
aO=aP
ag:cd= *_i32(a,uint32(j))
if F<cd{goto ah
}
ai:aQ=F+R
bK=j+4
ce= *_i32(a,uint32(bK))
if aQ<ce{goto aj
}
ak:aR=aQ+Q
bL=j+8
cf= *_i32(a,uint32(bL))
if aR<cf{goto al
}
am:bM=aR+P
bN=j+12
cg= *_i32(a,uint32(bN))
if bM<cg{goto an
}
ao:bO=aO+288
if bO!=2592{aL=j+16
aM=s+4
aN=F+(bB+aO)
aP=bO
j=aL
s=aM
F=aN
aO=aP
goto ag
}
bP=ah+1
if bP!=B{ah=bP
goto E
}
goto x
G: *_u8(a,uint32(S))=uint8(e)
*_i32(a,uint32(g))=C
goto H
I: *_i32(a,uint32(bp))=as
*_u8(a,uint32(S+1))=uint8(e)
goto J
K: *_i32(a,uint32(bq))=at
*_u8(a,uint32(S+2))=uint8(e)
goto L
M: *_i32(a,uint32(bs))=br
*_u8(a,uint32(S+3))=uint8(e)
goto N
P: *_u8(a,uint32(T))=uint8(e)
*_i32(a,uint32(h))=D
goto Q
R: *_i32(a,uint32(bw))=aB
*_u8(a,uint32(T+1))=uint8(e)
goto S
T: *_i32(a,uint32(bx))=aC
*_u8(a,uint32(T+2))=uint8(e)
goto U
V: *_i32(a,uint32(bz))=by
*_u8(a,uint32(T+3))=uint8(e)
goto W
Y: *_u8(a,uint32(r))=uint8(e)
*_i32(a,uint32(i))=E
goto Z
aa: *_u8(a,uint32(r+1))=uint8(e)
*_i32(a,uint32(bD))=aJ
goto ab
ac: *_u8(a,uint32(r+2))=uint8(e)
*_i32(a,uint32(bE))=aK
goto ad
ae: *_u8(a,uint32(r+3))=uint8(e)
*_i32(a,uint32(bG))=bF
goto af
ah: *_u8(a,uint32(s))=uint8(e)
*_i32(a,uint32(j))=F
goto ai
aj: *_u8(a,uint32(s+1))=uint8(e)
*_i32(a,uint32(bK))=aQ
goto ak
al: *_u8(a,uint32(s+2))=uint8(e)
*_i32(a,uint32(bL))=aR
goto am
an: *_u8(a,uint32(s+3))=uint8(e)
*_i32(a,uint32(bN))=bM
goto ao
}
func Fn3662(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,y,z,A,b,B,C,D,E,g,c,F,h,i,G,H int32
var I,j,d,J,k,l,n,K,L,N,o,e,O,p,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck int32
var cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA int32
var cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ int32
var cR,cS,cT,cU,cV,cW,cX,cY,q,cZ,c0,r,c1,c2,c3,c4 int32
var c5,s,c6,c7,t,c8,c9,da,db,dc,u,dd,de,v,df,dg int32
var dh,di,dj,w,dk,dl,x,dm,dn,do int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=P,R,T,V,X,Z,ab,ad,af,ah,aj,al,an,ap,ar,at
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=av,ax,az,aB,aD,aF,aH,aJ,aL,aN,aP,aR,aT,aV,aX,aZ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a1,a3,a5,a7,a9,bb,bd,bf,bh,bj,bl,bn,bp,br,bt,bv
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bx,bz,bB,bD,bF,bH,bJ,bL,bN,bP,bR,bT,bV,bX,bZ,b1
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=b3,b5,b7,b9,cb,cd,cf,ch,cj,cl,cn,cp,cr,ct,cv,cx
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cz,cB,cD,cF,cH,cJ,cL,cN,cP,cR,cT,cV,c2,c9,dg,dn
f=l0
y=m.G0
z=m.G4
if y-z<65536{goto b
}
A=m.G0
b=A-384
m.G0=b
Fn13406(m,21362416,l1,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.MemoryFill(m,b+8,int32(0),int32(376))
C= *(*int32)(unsafe.Add(a,_consts[4]))
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,8724315,15,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=0
*_i32(a,uint32(b)+368)=g
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=D
c=Fn11597(m,b+8,g,536879136)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=c
*_i32(a,uint32(c)+292)=2602
h=27982996
*_i32(a,uint32(c)+280)=h
base.MemoryCopy(m,h,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[6]))=2603
*(*int32)(unsafe.Add(a,_consts[7]))=2604
*(*int32)(unsafe.Add(a,_consts[8]))=24
*(*int32)(unsafe.Add(a,_consts[9]))=207
i=0
*(*int32)(unsafe.Add(a,_consts[10]))=i
base.MemoryFill(m,b+8,i,int32(376))
G= *(*int32)(unsafe.Add(a,_consts[4]))
H=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,8496586,11,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
j=0
*_i32(a,uint32(b)+368)=j
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=H
d=Fn11597(m,b+8,j,536879136)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[11]))=d
*_i32(a,uint32(d)+292)=2605
k=27983104
*_i32(a,uint32(d)+280)=k
base.MemoryCopy(m,k,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[12]))=2606
*(*int32)(unsafe.Add(a,_consts[13]))=2607
l=8
*(*int32)(unsafe.Add(a,_consts[14]))=l
*(*int32)(unsafe.Add(a,_consts[15]))=207
n=0
*(*int32)(unsafe.Add(a,_consts[16]))=n
base.MemoryFill(m,b+l,n,int32(376))
K= *(*int32)(unsafe.Add(a,_consts[4]))
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,8399667,16,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=0
*_i32(a,uint32(b)+368)=o
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=L
e=Fn11597(m,b+8,o,536879136)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=e
*_i32(a,uint32(e)+292)=2608
p=27983212
*_i32(a,uint32(e)+280)=p
base.MemoryCopy(m,p,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[18]))=2609
*(*int32)(unsafe.Add(a,_consts[19]))=2610
*(*int32)(unsafe.Add(a,_consts[20]))=24
*(*int32)(unsafe.Add(a,_consts[21]))=207
*(*int32)(unsafe.Add(a,_consts[22]))=0
P=Fn11936(m,9230599,16,0,1,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11936(m,9281836,20,1,1,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn11936(m,9282316,18,2,1,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11936(m,9205205,17,3,1,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11936(m,9319132,21,1,1,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11936(m,9288269,24,2,1,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11936(m,9261931,28,18,1,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11936(m,9308803,25,3,1,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn11939(m,9325789,24,9138449,1,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11939(m,9296926,25,8914861,1,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn11939(m,9215960,24,8580746,1,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn11936(m,9286391,14,2,1,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn11936(m,9193353,18,3,1,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11936(m,9193372,18,4,1,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn11936(m,9181359,24,20485,1,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn11936(m,9181105,16,20482,1,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn11936(m,9247725,25,17,1,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11936(m,9234133,21,49,1,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn11936(m,9214131,18,8,1,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn11936(m,9186245,16,9,1,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11936(m,9299628,18,48,1,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn11936(m,9279471,21,50,1,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn11936(m,9251463,19,51,1,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn11936(m,9213234,24,18,1,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn11936(m,9213172,24,19,1,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn11936(m,9263111,20,20481,1,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn11936(m,9305750,27,50,1,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn11936(m,9244024,23,24843,1,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn11936(m,9301048,24,24844,1,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn11936(m,9185491,27,24582,1,l1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn11936(m,9230578,20,0,1,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn11936(m,9310788,19,1,1,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn11936(m,9312294,21,2,1,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn11936(m,9177309,20,3,1,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn11936(m,9167286,18,4,1,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn11936(m,9229278,24,24579,1,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn11936(m,9302653,25,24578,1,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn11936(m,9302629,23,24580,1,l1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn11936(m,9291378,27,24584,1,l1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf=Fn11936(m,9302538,22,24581,1,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn11936(m,9302227,26,24585,1,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn11936(m,9268840,23,24587,1,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn11936(m,9298006,23,0,1,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn11936(m,9233154,23,1,1,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn11936(m,9261547,22,2,1,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn11936(m,9302923,21,24590,1,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=Fn11936(m,9302892,22,24592,1,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn11936(m,9249369,27,24583,1,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn11936(m,9405210,28,512,1,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn11936(m,9399561,28,768,1,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn11936(m,9427104,30,769,1,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn11936(m,9419495,30,770,1,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn11936(m,9404853,30,771,1,l1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn11936(m,9399339,30,772,1,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn11936(m,9175934,27,24603,1,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn11936(m,9305864,22,24593,1,l1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn11936(m,9303205,25,25344,1,l1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn11936(m,9221595,27,25345,1,l1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=Fn11936(m,9263660,29,25346,1,l1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn11936(m,9231258,18,1,1,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn11936(m,9251448,14,2,1,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn11939(m,9213018,19,9372991,1,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn11939(m,9309892,23,9425289,1,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn11939(m,9274707,17,9424207,1,l1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3=Fn11939(m,9269970,18,9402265,1,l1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn11939(m,9243282,14,9364437,1,l1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn11939(m,9193607,24,9411644,1,l1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn11939(m,9166321,24,9369569,1,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=Fn11939(m,9220848,23,9425573,1,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn11939(m,9231305,31,9402225,1,l1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn11939(m,9185080,19,9411052,1,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn11939(m,9319673,21,9424855,1,l1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn11939(m,9319547,22,9411971,1,l1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn11939(m,9183367,24,9400172,1,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn=Fn11939(m,9293880,25,9392667,1,l1)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=Fn11939(m,9206817,25,9364195,1,l1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn11939(m,9183279,28,9382376,1,l1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn11939(m,9293770,29,9387605,1,l1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn11939(m,9321358,17,9425397,1,l1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn11939(m,9291968,23,9412308,1,l1)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=Fn11939(m,9298285,22,9402289,1,l1)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=Fn11939(m,9168631,24,9408439,1,l1)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn11939(m,9183308,34,9424508,1,l1)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=Fn11939(m,9293819,35,9424508,1,l1)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn11939(m,9215926,33,9411255,1,l1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=Fn11939(m,9297142,27,9363557,1,l1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL=Fn11939(m,9170090,32,9401397,1,l1)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn11939(m,9211571,29,9429644,1,l1)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=Fn11939(m,9291781,26,9388058,1,l1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn11939(m,9251483,26,9363621,1,l1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT=Fn11939(m,9183343,23,9364805,1,l1)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn11939(m,9293855,24,9431004,1,l1)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *(*int32)(unsafe.Add(a,_consts[23]))
cY=Fn13251(m,cX,9006140,9)
a=m.M
q= *_i32(a,uint32(cY))
cZ= *(*int32)(unsafe.Add(a,_consts[24]))
c0= *_i32(a,uint32(cZ)+328)
r=0
c1=int32(*_u8(a,uint32(q)))
c2=Fn11708(m,q+32,c0,r,base.B2i32(c1!=2),3,r)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *(*int32)(unsafe.Add(a,_consts[23]))
c5=Fn13251(m,c4,8451428,13)
a=m.M
s= *_i32(a,uint32(c5))
c6= *(*int32)(unsafe.Add(a,_consts[24]))
c7= *_i32(a,uint32(c6)+328)
t=0
c8=int32(*_u8(a,uint32(s)))
c9=Fn11708(m,s+32,c7,t,base.B2i32(c8!=2),3,t)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *(*int32)(unsafe.Add(a,_consts[23]))
dc=Fn13251(m,db,8996723,16)
a=m.M
u= *_i32(a,uint32(dc))
dd= *(*int32)(unsafe.Add(a,_consts[24]))
de= *_i32(a,uint32(dd)+328)
v=0
df=int32(*_u8(a,uint32(u)))
dg=Fn11708(m,u+32,de,v,base.B2i32(df!=2),3,v)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *(*int32)(unsafe.Add(a,_consts[23]))
dj=Fn13251(m,di,8996723,16)
a=m.M
w= *_i32(a,uint32(dj))
dk= *(*int32)(unsafe.Add(a,_consts[24]))
dl= *_i32(a,uint32(dk)+328)
x=0
dm=int32(*_u8(a,uint32(w)))
dn=Fn11708(m,w+32,dl,x,base.B2i32(dm!=2),4,x)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[25]))=uint8(f)
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn4540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var I,J,aH,aI,aJ,aK,aL,aM,Z,ct,cu,aN,aO,aP,aQ,H int32
var K,e,f,d,c,b,aR,cv,L,aS,aT,g,cw,aU,n,s int32
var aV,aW,aX,aY,aZ,cx,a0,aa,a1,a2,a3,a4,t,i,j,a5 int32
var ab,ac,ad,ae,a6,af,a7,ag,ah,a8,a9,ba,o,k,l,bb int32
var ai,aj,bc,ak,bd,al,am,be,bf,bg,bh,an,ao,bi,ap,bj int32
var aq,ar,bk,bl,bm,B,C,D,as,w,h,N,O,cy,cz,bn int32
var bo,bp,P,cA,Q,R,bq,br,bs,bt,bu,bv,at,cB,cC,bw int32
var bx,x,cD,au,by,bz,bA,bB,bC,bD,av,cE,cF,bE,bF,S int32
var bG,cG,cH,aw,bH,cI,ax,bI,bJ,bK,bL,bM,bN,ay,cJ,cK int32
var bO,bP,T,bQ,cL,cM,az,bR,cN,cO,U,V,bS,bT,bU,bV int32
var bW,bX,aA,cP,cQ,bY,bZ,u,p,v,b0,cR,aB,b1,b2,b3 int32
var b4,b5,b6,aC,cS,cT,b7,b8,W,b9,cU,cV,aD,ca,cb,cc int32
var cd,ce,cf,aE,cW,cX,cg,ch,X,aF,ci,cY,E,y,z,A int32
var F,G,cZ,cj,ck,cl,cm,cn,co,cp,aG,c0,c1,cq,cr,Y int32
var cs,c2,c3,q,r int32
I= *_i32(a,uint32(l2)+4)
J= *_i32(a,uint32(l2))
if uint32(I-J)<uint32(l1){goto s
}
if l1==0{F=J
G=I
goto t
}
aP=J
aQ=I
u:H=l0
K=l1
e=aP
f=aQ
v:d=H+4
c=K-1
b= *_i32(a,uint32(H))
if uint32(b)<=1119{goto w
}
if uint32(b+-8192)<=4351{L=b<<1+22589024
goto i
}
if uint32(b-19968)<=20991{L=b<<1+22574176
goto i
}
aR= *(*int32)(unsafe.Add(a,_consts[26]))
if uint32(b)<uint32(aR){goto l
}
cv= *(*int32)(unsafe.Add(a,_consts[27]))
if uint32(cv)<=uint32(b){goto l
}
L=(b-aR)<<1+22656096
i:aS=int32(*_u16(a,uint32(L)))
if aS!=0{g=aS
goto j
}
l:aT=0
if b<=65339{goto x
}
switch b-65504{case 0:goto y
case 1:goto z
case 2:goto A
default:}
if b!=65340{g=aT
goto j
}
u=8512
p=c
v=d
e:b0=f-e
cR= *_i32(a,uint32(l2)+8)
if cR!=128{goto B
}
aD=p+2
if uint32(aD)<=uint32(b0){X=e
aF=f
goto m
}
ca= *_i32(a,uint32(l2)+24)
cb=1
cc=f-ca-20
cd=int32(uint32(cc)>>(uint(cb)%32))
if uint32(aD)<uint32(cd){goto C
}
ce=aD
D:cf=ce+cc
aE=Fn11479(m,ca,cb,cf,21)
a=m.M
cW=m.ExcPending
if cW!=0{goto b
}
if aE==0{q=e
r=f
goto c
}
cX= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aE
cg=20
ch=aE+cg
X=ch+(e-cX)-cg
aF=cf+ch
m:ci=8
cY=u<<(uint(ci)%32)|int32(uint32(u&65280)>>(uint(ci)%32))
*_u16(a,uint32(X))=uint16(cY)
E=v
y=p
z=X+2
A=aF
h:if y!=0{H=E
K=y
e=z
f=A
goto v
}
F=z
G=A
t:if l3==0{q=F
r=G
goto c
}
cZ= *_i32(a,uint32(l2)+8)
if cZ==0{q=F
r=G
goto c
}
if uint32(G-F)<=2{goto E
}
Y=F
cs=G
F:c2=66
*_u8(a,uint32(Y)+2)=uint8(c2)
c3=10267
*_u16(a,uint32(Y))=uint16(c3)
q=Y+3
r=cs
c: *_i32(a,uint32(l2)+4)=r
*_i32(a,uint32(l2))=q
return
s:aH= *_i32(a,uint32(l2)+24)
aI=1
aJ=I-aH-20
aK=int32(uint32(aJ)>>(uint(aI)%32))
if uint32(l1)<uint32(aK){goto G
}
aL=l1
H:aM=aL+aJ
Z=Fn11479(m,aH,aI,aM,21)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
if Z==0{q=J
r=I
goto c
}
cu= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Z
aN=20
aO=Z+aN
aP=aO+(J-cu)-aN
aQ=aO+aM
goto u
G:aL=aK
goto H
b:return
I:u=8541
p=c
v=d
goto e
n:if 4294925919<uint32(as-41377){x=as
goto k
}
N=22656560
O=1
J:cy=int32(*_u16(a,uint32(N)))
if cy==b{goto K
}
cz=int32(*_u16(a,uint32(N+2)))
if b==cz{bo=O
goto o
}
bn=O+2
if bn!=95{N=N+4
O=bn
goto J
}
bp=0
L:if b!=0{goto M
}
P=0
N:if b==0{x=P
goto k
}
if P!=0{x=P
goto k
}
*_i32(a,uint32(l2)+4)=f
*_i32(a,uint32(l2))=e
Fn4757(m,b,3336,l2)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
Q= *_i32(a,uint32(l2)+4)
R= *_i32(a,uint32(l2))
if uint32(h)<=uint32(Q-R){E=w
y=h
z=R
A=Q
goto h
}
bq= *_i32(a,uint32(l2)+24)
br=1
bs=Q-bq-20
bt=int32(uint32(bs)>>(uint(br)%32))
if uint32(h)<uint32(bt){goto O
}
bu=h
P:bv=bu+bs
at=Fn11479(m,bq,br,bv,21)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
if at==0{q=R
r=Q
goto c
}
cC= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=at
bw=20
bx=at+bw
E=w
y=h
z=bx+(R-cC)-bw
A=bx+bv
goto h
f:as=B
w=D
h=C
goto n
Q:if 1565<uint32(b-1042477){B=t
C=i
D=j
goto f
}
bh=b-983040
an=0
ao=13
R:bi=an+ao
ap=int32(uint32(bi)>>1)
bj=int32(*_u16(a,uint32(bi&-2)+uint32(_consts[28])))
if bh<bj{goto S
}
if uint32(bh)<=uint32(bj){goto T
}
aq=ap+1
ar=ao
U:if aq<=ar{an=aq
ao=ar
goto R
}
B=t
C=i
D=j
goto f
a:bb=b-65536
ai=0
aj=507
V:bc=ai+aj
ak=int32(uint32(bc)>>1)
bd=int32(*_u16(a,uint32(bc&-2)+uint32(_consts[29])))
if bb<bd{goto W
}
if uint32(bb)<=uint32(bd){goto X
}
al=ak+1
am=aj
Y:if al<=am{ai=al
aj=am
goto V
}
B=o
C=k
D=l
goto f
Z:if 1724<uint32(b-126980){goto Q
}
o=t
k=i
l=j
goto a
p:ad=0
ae=111
aa:a6=ad+ae
af=int32(uint32(a6)>>1)
a7=int32(*_u16(a,uint32(a6&-2)+uint32(_consts[30])))
if b<a7{goto ab
}
if uint32(b)<=uint32(a7){goto ac
}
ag=af+1
ah=ae
ad:if ag<=ah{ad=ag
ae=ah
goto aa
}
B=a5
C=ab
D=ac
goto f
j:cw=base.B2i32(b==35)
if cw==0{goto ae
}
if c!=0{goto q
}
as=g
w=d
h=0
goto n
w:L=b<<1+22603168
goto i
af:if b==65293{goto I
}
g=aT
goto j
x:if b==165{goto ag
}
if b!=8741{goto af
}
a5=8514
ab=c
ac=d
goto p
ag:u=8559
p=c
v=d
goto e
A:u=8780
p=c
v=d
goto e
z:u=8562
p=c
v=d
goto e
y:u=8561
p=c
v=d
goto e
g:switch b-169{case 0:u=30549
p=i
v=j
goto e
default:case 5:goto ah
}
if 4759<uint32(b-8194){goto Z
}
a5=t
ab=i
ac=j
goto p
q:cx= *_i32(a,uint32(d))
if cx!=8419{t=g
i=c
j=d
goto g
}
if b==48{goto ai
}
a0=b+10101
aj:if b==35{goto ak
}
aa=a0
al:a1=65535
a2=94
a3=base.I32_div_u_s(aa&a1,a2)
a4=8
t=a3<<(uint(a4)%32)+(aa-a3*a2+2849)&a1
i=K-2
j=H+a4
goto g
r:if c==0{t=g
i=c
j=d
goto g
}
aU=b-127464
if 18<uint32(aU){t=g
i=c
j=d
goto g
}
n= *_i32(a,uint32(H)+4)
if 19<uint32(n-127463){t=g
i=c
j=d
goto g
}
switch aU{case 0:goto am
case 1:goto an
case 2:goto ao
case 3:goto ap
case 4:goto aq
default:t=g
i=c
j=d
goto g
case 6:goto ar
case 7:goto as
case 8:goto at
case 15:goto au
case 18:goto av
}
ae:if c==0{goto r
}
if 10<=uint32(b-48){goto r
}
goto q
d:aV=2
aW=8
aX= *_i32(a,uint32(s<<(uint(aV)%32))+uint32(_consts[31]))
aY=94
aZ=base.I32_div_u_s(aX,aY)
t=aX-aZ*aY+aZ<<(uint(aW)%32)+2849
i=K-aV
j=H+aW
goto g
av:if n!=127480{o=g
k=c
l=d
goto a
}
s=9
goto d
au:if n!=127482{o=g
k=c
l=d
goto a
}
s=8
goto d
at:if n!=127479{o=g
k=c
l=d
goto a
}
s=7
goto d
as:if n!=127477{o=g
k=c
l=d
goto a
}
s=6
goto d
ar:if n!=127481{o=g
k=c
l=d
goto a
}
s=5
goto d
aq:if n!=127463{o=g
k=c
l=d
goto a
}
s=4
goto d
ap:if n!=127479{o=g
k=c
l=d
goto a
}
s=3
goto d
ao:if n!=127480{o=g
k=c
l=d
goto a
}
s=2
goto d
an:if n!=127466{o=g
k=c
l=d
goto a
}
s=1
goto d
am:if n!=127475{o=g
k=c
l=d
goto a
}
s=0
goto d
ai:a0=10288
goto aj
ak:aa=9660
goto al
ah:u=30550
p=i
v=j
goto e
ac:a8=int32(*_u16(a,uint32(af<<1)+uint32(_consts[32])))
a9=94
ba=base.I32_div_u_s(a8,a9)
B=ba<<8+(a8-ba*a9+2849)&65535
C=ab
D=ac
goto f
ab:ag=ad
ah=af-1
goto ad
X:be=int32(*_u16(a,uint32(ak<<1)+uint32(_consts[33])))
bf=94
bg=base.I32_div_u_s(be,bf)
B=bg<<8+(be-bg*bf+2849)&65535
C=k
D=l
goto f
W:al=ai
am=ak-1
goto Y
T:bk=int32(*_u16(a,uint32(ap<<1)+uint32(_consts[34])))
bl=94
bm=base.I32_div_u_s(bk,bl)
B=bm<<8+(bk-bm*bl+2849)&65535
C=i
D=j
goto f
S:aq=an
ar=ap-1
goto U
k:if uint32(x)<=127{goto aw
}
if uint32(x-161)<=62{goto ax
}
if uint32(x)<=32382{goto ay
}
*_i32(a,uint32(l2)+4)=f
*_i32(a,uint32(l2))=e
Fn4757(m,b,3336,l2)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
U= *_i32(a,uint32(l2)+4)
V= *_i32(a,uint32(l2))
if uint32(h)<=uint32(U-V){E=w
y=h
z=V
A=U
goto h
}
bS= *_i32(a,uint32(l2)+24)
bT=1
bU=U-bS-20
bV=int32(uint32(bU)>>(uint(bT)%32))
if uint32(h)<uint32(bV){goto az
}
bW=h
aA:bX=bW+bU
aA=Fn11479(m,bS,bT,bX,21)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
if aA==0{q=V
r=U
goto c
}
cQ= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aA
bY=20
bZ=aA+bY
E=w
y=h
z=bZ+(V-cQ)-bY
A=bZ+bX
goto h
o:bp=bo+11553
goto L
K:bo=O-1
goto o
M:P=bp
goto N
O:bu=bt
goto P
aw:cD= *_i32(a,uint32(l2)+8)
if cD!=0{goto aB
}
aw=e
bH=f
aC: *_u8(a,uint32(aw))=uint8(x)
E=w
y=h
z=aw+1
A=bH
goto h
aB:au=h+4
if uint32(f-e)<uint32(au){goto aD
}
S=e
bG=f
aE:cG=66
*_u8(a,uint32(S)+2)=uint8(cG)
cH=10267
*_u16(a,uint32(S))=uint16(cH)
*_i32(a,uint32(l2)+8)=0
aw=S+3
bH=bG
goto aC
aD:by= *_i32(a,uint32(l2)+24)
bz=1
bA=f-by-20
bB=int32(uint32(bA)>>(uint(bz)%32))
if uint32(au)<uint32(bB){goto aF
}
bC=au
aG:bD=bC+bA
av=Fn11479(m,by,bz,bD,21)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
if av==0{q=e
r=f
goto c
}
cF= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=av
bE=20
bF=av+bE
S=bF+(e-cF)-bE
bG=bF+bD
goto aE
aF:bC=bB
goto aG
ax:cI= *_i32(a,uint32(l2)+8)
if cI!=32{goto aH
}
az=e
bR=f
aI:cN=x&127
*_u8(a,uint32(az))=uint8(cN)
E=w
y=h
z=az+1
A=bR
goto h
aH:ax=h+4
if uint32(f-e)<uint32(ax){goto aJ
}
T=e
bQ=f
aK:cL=73
*_u8(a,uint32(T)+2)=uint8(cL)
cM=10267
*_u16(a,uint32(T))=uint16(cM)
*_i32(a,uint32(l2)+8)=32
az=T+3
bR=bQ
goto aI
aJ:bI= *_i32(a,uint32(l2)+24)
bJ=1
bK=f-bI-20
bL=int32(uint32(bK)>>(uint(bJ)%32))
if uint32(ax)<uint32(bL){goto aL
}
bM=ax
aM:bN=bM+bK
ay=Fn11479(m,bI,bJ,bN,21)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
if ay==0{q=e
r=f
goto c
}
cK= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ay
bO=20
bP=ay+bO
T=bP+(e-cK)-bO
bQ=bP+bN
goto aK
aL:bM=bL
goto aM
ay:u=x
p=h
v=w
goto e
az:bW=bV
goto aA
B:aB=p+5
if uint32(b0)<uint32(aB){goto aN
}
W=e
b9=f
aO:cU=66
*_u8(a,uint32(W)+2)=uint8(cU)
cV=9243
*_u16(a,uint32(W))=uint16(cV)
*_i32(a,uint32(l2)+8)=128
X=W+3
aF=b9
goto m
aN:b1= *_i32(a,uint32(l2)+24)
b2=1
b3=f-b1-20
b4=int32(uint32(b3)>>(uint(b2)%32))
if uint32(aB)<uint32(b4){goto aP
}
b5=aB
aQ:b6=b5+b3
aC=Fn11479(m,b1,b2,b6,21)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
if aC==0{q=e
r=f
goto c
}
cT= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aC
b7=20
b8=aC+b7
W=b8+(e-cT)-b7
b9=b6+b8
goto aO
aP:b5=b4
goto aQ
C:ce=cd
goto D
E:cj= *_i32(a,uint32(l2)+24)
ck=1
cl=3
cm=G-cj-20
cn=int32(uint32(cm)>>(uint(ck)%32))
if uint32(cn)<=uint32(cl){goto aR
}
co=cn
aS:cp=co+cm
aG=Fn11479(m,cj,ck,cp,21)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
if aG==0{q=F
r=G
goto c
}
c1= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aG
cq=20
cr=aG+cq
Y=cr+(F-c1)-cq
cs=cr+cp
goto F
aR:co=cl
goto aS
}
func Fn10378(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,b,C,h,D,E,F,i,g,G,c,H,j,I int32
var J,K,L,N,k,d,O,l,P,Q,R,S,n,e,T,o int32
var p,U,V,W,X,q,f,Y,r,Z,aa,ab,ac,s,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,t,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf int32
var bg,bh,bi,bj,u,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK int32
var bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV int32
var bW,v,bX,bY,w,bZ,b0,x,b1,b2,y int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=J,P,U,Z,aK,bu,bw,by,bA,bC,bE,bG,bI,bK,bM,bO
_,_,_=bQ,bS,bU
z=m.G0
A=m.G4
if z-A<65536{goto g
}
B=m.G0
b=B-512
m.G0=b
C=28085564
base.MemoryCopy(m,C,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[35]))=56
*(*int32)(unsafe.Add(a,_consts[36]))=7982
*(*int32)(unsafe.Add(a,_consts[37]))=7983
*(*int32)(unsafe.Add(a,_consts[38]))=7984
*(*int32)(unsafe.Add(a,_consts[39]))=7985
*(*int32)(unsafe.Add(a,_consts[40]))=7986
*(*int32)(unsafe.Add(a,_consts[41]))=7987
h=0
*(*int32)(unsafe.Add(a,_consts[42]))=h
base.MemoryFill(m,b+136,h,int32(376))
D= *(*int32)(unsafe.Add(a,_consts[4]))
E=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,8643830,13,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+496)=23650208
*_i32(a,uint32(b)+416)=23768808
*_i32(a,uint32(b)+140)=E
i=0
g=Fn11597(m,b+136,i,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+128)=2
c=Fn11413(m,32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+16)=10
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
j=0
*_u8(a,uint32(c)+30)=uint8(j)
I=int32(*(*uint16)(unsafe.Add(a,_consts[43])))
*_u16(a,uint32(c)+28)=uint16(I)
bW= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(c)+20)=bW
v=51539607552
*_i64(a,uint32(b)+112)=v
*_i64(a,uint32(b)+32)=v
J=Fn11611(m,g,c,b+120,1,j,b+32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(c)+4))
if L&64!=0{goto b
}
N= *_i32(a,uint32(c))
k=N-1
*_i32(a,uint32(c))=k
if k!=0{goto b
}
Fn38023(m,c)
a=m.M
b: *_i32(a,uint32(b)+104)=2
d=Fn11413(m,40)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(d)+16)=13
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=644245094401
l=0
*_u8(a,uint32(d)+33)=uint8(l)
bX= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(d)+25)=bX
bY= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(d)+20)=bY
w=51539607552
*_i64(a,uint32(b)+88)=w
*_i64(a,uint32(b)+24)=w
P=Fn11611(m,g,d,b+96,1,l,b+24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(d)+4))
if R&64!=0{goto c
}
S= *_i32(a,uint32(d))
n=S-1
*_i32(a,uint32(d))=n
if n!=0{goto c
}
Fn38023(m,d)
a=m.M
c: *_i32(a,uint32(b)+80)=0
e=Fn11413(m,40)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
o=16
*_i32(a,uint32(e)+16)=o
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
p=0
*_u8(a,uint32(e)+36)=uint8(p)
bZ= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(e)+28)=bZ
b0= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(e)+20)=b0
x=68719476736
*_i64(a,uint32(b)+64)=x
*_i64(a,uint32(b)+16)=x
U=Fn11611(m,g,e,b+72,1,p,b+o)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*_u8(a,uint32(e)+4))
if W&64!=0{goto d
}
X= *_i32(a,uint32(e))
q=X-1
*_i32(a,uint32(e))=q
if q!=0{goto d
}
Fn38023(m,e)
a=m.M
d: *_i32(a,uint32(b)+56)=0
f=Fn11413(m,40)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(f)+16)=15
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=644245094401
r=0
*_u8(a,uint32(f)+35)=uint8(r)
b1= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(f)+27)=b1
b2= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(f)+20)=b2
y=68719476736
*_i64(a,uint32(b)+40)=y
*_i64(a,uint32(b)+8)=y
Z=Fn11611(m,g,f,b+48,1,r,b+8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=int32(*_u8(a,uint32(f)+4))
if ab&64!=0{goto e
}
ac= *_i32(a,uint32(f))
s=ac-1
*_i32(a,uint32(f))=s
if s!=0{goto e
}
Fn38023(m,f)
a=m.M
e: *(*int32)(unsafe.Add(a,_consts[51]))=g
*_i32(a,uint32(g)+292)=7988
*_i32(a,uint32(g)+280)=28085564
ad= *(*int32)(unsafe.Add(a,_consts[52]))
if ad==0{goto h
}
i:Fn37175(m,8508502,8711854,23538)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn37175(m,8916641,8711854,23539)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn37178(m,8488463,8711854,23501,23502)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn37175(m,8747130,8827931,23540)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn37175(m,8431825,8827931,23541)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn37175(m,8464218,8827931,23542)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn37175(m,8461331,8827931,23543)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn37175(m,8494788,8827931,23544)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn37175(m,8773743,8827931,23545)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn37175(m,8602411,8827931,23546)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn37175(m,8465753,8827931,23547)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn37175(m,8653675,8827931,23548)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn37175(m,8836899,8827931,23549)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn37175(m,8746954,8827931,23550)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn37175(m,8560677,8827931,23551)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn37175(m,8765944,8827931,23552)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn37175(m,8746953,8827931,23553)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn37175(m,8560676,8827931,23554)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn37175(m,8765943,8827931,23555)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn37175(m,9404019,8827931,23556)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn37175(m,8686788,8827931,23557)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn37175(m,8989094,8542122,23558)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn37175(m,8722541,8542122,23559)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn37175(m,8517913,8542122,23560)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn37175(m,8968363,8542122,23561)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn37175(m,8859513,8542122,23562)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn37175(m,8853749,8542122,23563)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn37173(m,8562254,23564,23565,23566,23567)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[53]))
if aH==0{goto j
}
f:aJ= *(*int32)(unsafe.Add(a,_consts[53]))
aK=Fn15176(m,aJ,8721985,8562254,23568,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
k:Fn37178(m,8496566,8562254,23569,23570)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn37175(m,8872378,8575877,23576)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn37175(m,8501281,8575877,23577)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn37175(m,8814439,8575877,23578)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn37175(m,8814450,8575877,23579)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn37175(m,8859218,8575877,23580)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn37175(m,8750708,8575877,23581)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn37175(m,8527047,8575877,23582)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn37175(m,8995438,8575877,23583)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn37175(m,9076797,8589961,23584)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn37175(m,8730039,8589961,23585)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn37175(m,8897176,8589961,23586)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn37175(m,8930460,8589961,23587)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn37175(m,8733394,8589961,23588)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn37175(m,8822927,8589961,23589)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn37175(m,8808793,8589961,23590)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn37175(m,8683913,8589961,23591)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn37175(m,8936326,8589961,23592)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn37175(m,8822940,8589961,23593)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn37175(m,8989094,8589961,23594)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn37175(m,8730043,8589961,23595)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn37175(m,8424511,8589961,23596)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn37175(m,8683903,8589961,23597)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn37175(m,8635356,8589961,23598)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn37175(m,8733411,8589961,23599)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn37175(m,8683938,8589961,23600)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn37175(m,8936425,8589961,23601)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn37175(m,8886243,8589961,23602)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn37175(m,8599886,8589961,23603)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn37175(m,8769122,8589961,23604)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn37175(m,8930911,8589961,23605)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn37175(m,8822947,8589961,23606)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn37175(m,8683925,8589961,23607)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn37175(m,8683995,8589961,23608)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
u=0
Fn37173(m,8710266,23609,23610,u,u)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn37175(m,8738655,8710266,23611)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn37175(m,8800869,8710266,23612)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn37175(m,8891468,8710266,23613)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn37175(m,8679293,8710266,23614)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn37175(m,9090799,8710266,23615)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn37175(m,8891468,9114085,23617)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn37175(m,8695529,9114085,23618)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn37175(m,8851011,8785027,7989)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn37175(m,8721985,8785027,7990)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[54]))=0
*(*int32)(unsafe.Add(a,_consts[55]))=7991
bu=Fn11936(m,9240762,14,0,1,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn11936(m,9230637,15,-1,1,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn11936(m,9205223,16,1,1,l1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn11936(m,9298079,16,0,1,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn11936(m,9302430,21,2,1,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn11936(m,9302319,22,4,1,l1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=Fn11936(m,9167631,28,8,1,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=Fn11936(m,9266410,24,16,1,l1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn11936(m,9266384,25,32,1,l1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=Fn11936(m,9191419,19,44,1,l1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn11936(m,9247376,15,10145,1,l1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=Fn11939(m,9247883,22,9386923,1,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn11936(m,9247359,16,825,1,l1)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=Fn11939(m,9247859,23,9387296,1,l1)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
m.G0=b+512
return 0
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:ae=Fn38022(m,4)
a=m.M
*(*int32)(unsafe.Add(a,_consts[52]))=ae
goto i
j:t=Fn15163(m,10)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[53]))=t
if t==0{goto k
}
goto f
goto f
}
func Fn13380(m*base.Module,l0 int32)int32{a:=m.M
var v,aj,K,ak,al,L,n,bQ,b,bR,am,bS,bT,bU,an,bV int32
var bW,N,bX,O,ao,ap,aq,ar,as,D,E,at,P,au,av,aw int32
var ax,ay,f,g,az,aA,aB,aC,aD,aE,aF,aG,bY,bZ,b0,aH int32
var b1,aI,aJ,b2,Q,aK,b3,aL,F,aM,e,w,aN,R,aO,aP int32
var S,o,b4,c,aQ,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ci,aR,aS,cj,ck,T,cl,U,aT,aU,aV,aW,aX,G int32
var H,aY,aZ,cm,V,a0,a1,a2,a3,a4,h,i,a5,cn,a6,a7 int32
var co,a8,a9,cp,ba,bb,cq,bc,bd,cr,cs,ct,be,cu,bf,bg int32
var cv,W,bh,cw,bi,I,bj,u,x,bk,X,bl,bm,Y,p,cx int32
var d,cy,cz,y,bn,Z,bo,bp,aa,q,cA,ab,cB,bq,br,z int32
var bs,ac,bt,bu,ad,r,cC,j,bv,bw,cD,bx,by,A,bz,ae int32
var bA,bB,af,s,cE,k,bC,cF,cG,bD,bE,cH,cI,cJ,bF,cK int32
var bG,bH,cL,ag,bI,cM,bJ,J,bK,B,C,bL,ah,bM,bN,ai int32
var t,cN,l,bO,bP int32
var cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3 int64
var c4,c5,c6,c7,c8,c9,da,db,dc,dd int64
v= *(*int32)(unsafe.Add(a,_consts[56]))
aj= *_i32(a,uint32(v)+4)
K= *_i32(a,uint32(v))
if 376<=uint32(aj-K){goto h
}
ak=392
al=aj-v
if uint32(al)<=uint32(ak){goto i
}
L=al
j:n=Fn11462(m,L)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(n)+8)=v
*(*int32)(unsafe.Add(a,_consts[56]))=n
*_i32(a,uint32(n)+4)=n+L
*_i32(a,uint32(n))=n+392
b=n+16
k:base.MemoryCopy(m,b,l0,int32(376))
*_i32(a,uint32(b)+12)=1
bR= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bR& -129
am=0
*_i32(a,uint32(b)+220)=am
bS=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if bS&128!=0{goto l
}
an=am
m: *_i32(a,uint32(b)+216)=an
bV= *_i32(a,uint32(b)+32)
if bV==0{goto b
}
bW= *_i32(a,uint32(b)+24)
N=Fn11462(m,bW<<4)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
O= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=N
ao= *_i32(a,uint32(b)+24)
if ao==0{goto b
}
ap=4
aq=ao<<(uint(ap)%32)
ar=aq-16
as=(int32(uint32(ar)>>(uint(ap)%32))+1)&3
if as==0{goto n
}
D=O
E=N
at=as<<4
o:cO= *_i64(a,uint32(D)+8)
*_i64(a,uint32(E)+8)=cO
cP= *_i64(a,uint32(D))
*_i64(a,uint32(E))=cP
P=16
au=E+P
av=D+P
aw=at-P
if aw!=0{D=av
E=au
at=aw
goto o
}
ax=av
ay=au
p:if uint32(ar)<48{goto b
}
f=ax
g=ay
q:cQ= *_i64(a,uint32(f)+8)
*_i64(a,uint32(g)+8)=cQ
cR= *_i64(a,uint32(f))
*_i64(a,uint32(g))=cR
az=24
cS= *_i64(a,uint32(f+az))
*_i64(a,uint32(g+az))=cS
aA=16
cT= *_i64(a,uint32(f+aA))
*_i64(a,uint32(g+aA))=cT
aB=40
cU= *_i64(a,uint32(f+aB))
*_i64(a,uint32(g+aB))=cU
aC=32
cV= *_i64(a,uint32(f+aC))
*_i64(a,uint32(g+aC))=cV
aD=48
cW= *_i64(a,uint32(f+aD))
*_i64(a,uint32(g+aD))=cW
aE=56
cX= *_i64(a,uint32(f+aE))
*_i64(a,uint32(g+aE))=cX
aF= -64
aG=f-aF
if aG!=O+aq{f=aG
g=g-aF
goto q
}
b: *_i32(a,uint32(b)+96)=3882
bY=int32(*_u8(a,uint32(b)+56))
if bY&8!=0{goto d
}
bZ= *_i32(a,uint32(b)+76)
b0= *_i32(a,uint32(b)+60)
aH=Fn11462(m,bZ<<5-b0<<2)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aI= *_i32(a,uint32(b)+68)
aJ=aI<<5
b2= *_i32(a,uint32(b)+60)
Q=b2<<2
aK=aJ-Q
if aK!=0{goto r
}
s:aL=aH-Q
*_i32(a,uint32(b)+64)=aL
if aI==0{goto d
}
F=aL
aM=aJ
t:e= *_i32(a,uint32(F))
w= *(*int32)(unsafe.Add(a,_consts[56]))
aN= *_i32(a,uint32(w)+4)
R= *_i32(a,uint32(w))
if 160<=uint32(aN-R){goto u
}
aO=176
aP=aN-w
if uint32(aP)<=uint32(aO){goto v
}
S=aP
w:o=Fn11462(m,S)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(o)+8)=w
*(*int32)(unsafe.Add(a,_consts[56]))=o
*_i32(a,uint32(o)+4)=o+S
*_i32(a,uint32(o))=o+176
c=o+16
x:base.MemoryCopy(m,c,e,int32(156))
aQ=0
*_i32(a,uint32(c)+72)=aQ
*_i32(a,uint32(c)+36)=aQ
*_i32(a,uint32(c)+12)=b
b5= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=b5& -129
*_i32(a,uint32(F))=c
b6= *_i32(a,uint32(b)+228)
if e==b6{goto y
}
z:b7= *_i32(a,uint32(b)+232)
if e==b7{goto A
}
B:b8= *_i32(a,uint32(b)+236)
if e==b8{goto C
}
D:b9= *_i32(a,uint32(b)+240)
if e==b9{goto E
}
F:ca= *_i32(a,uint32(b)+244)
if e==ca{goto G
}
H:cb= *_i32(a,uint32(b)+256)
if e==cb{goto I
}
J:cc= *_i32(a,uint32(b)+252)
if e==cc{goto K
}
L:cd= *_i32(a,uint32(b)+248)
if e==cd{goto M
}
N:ce= *_i32(a,uint32(b)+264)
if e==ce{goto O
}
P:cf= *_i32(a,uint32(b)+260)
if e==cf{goto Q
}
R:cg= *_i32(a,uint32(b)+268)
if e==cg{goto S
}
T:ch= *_i32(a,uint32(b)+272)
if e==ch{goto U
}
V:ci= *_i32(a,uint32(b)+276)
if e==ci{goto W
}
X:aR=32
aS=aM-aR
if aS!=0{F=F+aR
aM=aS
goto t
}
d:cj= *_i32(a,uint32(b)+36)
if cj==0{goto c
}
ck= *_i32(a,uint32(b)+28)
T=Fn11462(m,ck<<4)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
U= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=T
aT= *_i32(a,uint32(b)+28)
if aT==0{goto c
}
aU=4
aV=aT<<(uint(aU)%32)
aW=aV-16
aX=(int32(uint32(aW)>>(uint(aU)%32))+1)&3
if aX==0{goto Y
}
G=U
H=T
aY=aX<<4
Z:cY= *_i64(a,uint32(G))
aZ=8
cm= *_i32(a,uint32(G+aZ))
*_i32(a,uint32(H+aZ))=cm
*_i64(a,uint32(H))=cY
V=16
a0=H+V
a1=G+V
a2=aY-V
if a2!=0{G=a1
H=a0
aY=a2
goto Z
}
a3=a1
a4=a0
aa:if uint32(aW)<48{goto c
}
h=a3
i=a4
ab:cZ= *_i64(a,uint32(h))
a5=8
cn= *_i32(a,uint32(h+a5))
*_i32(a,uint32(i+a5))=cn
*_i64(a,uint32(i))=cZ
a6=16
c0= *_i64(a,uint32(h+a6))
a7=24
co= *_i32(a,uint32(h+a7))
*_i32(a,uint32(i+a7))=co
*_i64(a,uint32(i+a6))=c0
a8=32
c1= *_i64(a,uint32(h+a8))
a9=40
cp= *_i32(a,uint32(h+a9))
*_i32(a,uint32(i+a9))=cp
*_i64(a,uint32(i+a8))=c1
ba=48
c2= *_i64(a,uint32(h+ba))
bb=56
cq= *_i32(a,uint32(h+bb))
*_i32(a,uint32(i+bb))=cq
*_i64(a,uint32(i+ba))=c2
bc= -64
bd=h-bc
if bd!=U+aV{h=bd
i=i-bc
goto ab
}
c: *_i32(a,uint32(b)+40)=0
cr=int32(*_u8(a,uint32(b)+112))
if cr&8!=0{goto e
}
cs= *_i32(a,uint32(b)+132)
ct= *_i32(a,uint32(b)+116)
be=Fn11462(m,cs<<5-ct<<2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
bf= *_i32(a,uint32(b)+124)
bg=bf<<5
cv= *_i32(a,uint32(b)+116)
W=cv<<2
bh=bg-W
if bh!=0{goto ac
}
ad:bi=be-W
*_i32(a,uint32(b)+120)=bi
if bf==0{goto e
}
I=bi
bj=bg
ae:u= *_i32(a,uint32(I))
x= *(*int32)(unsafe.Add(a,_consts[56]))
bk= *_i32(a,uint32(x)+4)
X= *_i32(a,uint32(x))
if 40<=uint32(bk-X){goto af
}
bl=56
bm=bk-x
if uint32(bm)<=uint32(bl){goto ag
}
Y=bm
ah:p=Fn11462(m,Y)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(p)+8)=x
*(*int32)(unsafe.Add(a,_consts[56]))=p
*_i32(a,uint32(p)+4)=p+Y
*_i32(a,uint32(p))=p+56
d=p+16
ai: *_i32(a,uint32(I))=d
c3= *_i64(a,uint32(u)+16)
*_i64(a,uint32(d)+16)=c3
c4= *_i64(a,uint32(u)+32)
*_i64(a,uint32(d)+32)=c4
c5= *_i64(a,uint32(u)+24)
*_i64(a,uint32(d)+24)=c5
c6= *_i64(a,uint32(u)+8)
*_i64(a,uint32(d)+8)=c6
c7= *_i64(a,uint32(u))
*_i64(a,uint32(d))=c7
*_i32(a,uint32(d)+20)=b
*_i32(a,uint32(d)+32)=d
Fn13377(m,d+24)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(d)+36)
if cz==0{goto f
}
y= *(*int32)(unsafe.Add(a,_consts[56]))
bn= *_i32(a,uint32(y)+4)
Z= *_i32(a,uint32(y))
if 8<=uint32(bn-Z){goto aj
}
bo=24
bp=bn-y
if uint32(bp)<=uint32(bo){goto ak
}
aa=bp
al:q=Fn11462(m,aa)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(q)+8)=y
*(*int32)(unsafe.Add(a,_consts[56]))=q
*_i32(a,uint32(q)+4)=q+aa
*_i32(a,uint32(q))=q+24
ab=q+16
am: *_i32(a,uint32(d)+36)=ab
cB= *_i32(a,uint32(u)+36)
c8= *_i64(a,uint32(cB))
*_i64(a,uint32(ab))=c8
bq= *_i32(a,uint32(d)+36)
br= *_i32(a,uint32(bq))
if br!=0{goto an
}
bx=bq
ao:by= *_i32(a,uint32(bx)+4)
if by==0{goto f
}
A= *(*int32)(unsafe.Add(a,_consts[56]))
bz= *_i32(a,uint32(A)+4)
ae= *_i32(a,uint32(A))
if 160<=uint32(bz-ae){goto ap
}
bA=176
bB=bz-A
if uint32(bB)<=uint32(bA){goto aq
}
af=bB
ar:s=Fn11462(m,af)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(s)+8)=A
*(*int32)(unsafe.Add(a,_consts[56]))=s
*_i32(a,uint32(s)+4)=s+af
*_i32(a,uint32(s))=s+176
k=s+16
as:base.MemoryCopy(m,k,by,int32(156))
bC=0
*_i32(a,uint32(k)+72)=bC
*_i32(a,uint32(k)+36)=bC
*_i32(a,uint32(k)+12)=b
*_i32(a,uint32(k)+52)=d
*_i32(a,uint32(d)+20)=b
cF= *_i32(a,uint32(d)+36)
*_i32(a,uint32(cF)+4)=k
cG= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=cG& -129
f:bD=32
bE=bj-bD
if bE!=0{I=I+bD
bj=bE
goto ae
}
e:cH=int32(*_u8(a,uint32(b)+168))
if cH&8!=0{goto g
}
cI= *_i32(a,uint32(b)+188)
cJ= *_i32(a,uint32(b)+172)
bF=Fn11462(m,cI<<5-cJ<<2)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
bG= *_i32(a,uint32(b)+180)
bH=bG<<5
cL= *_i32(a,uint32(b)+172)
ag=cL<<2
bI=bH-ag
if bI!=0{goto at
}
au:bJ=bF-ag
*_i32(a,uint32(b)+176)=bJ
if bG==0{goto g
}
J=bJ
bK=bH
av:B= *_i32(a,uint32(J))
C= *(*int32)(unsafe.Add(a,_consts[56]))
bL= *_i32(a,uint32(C)+4)
ah= *_i32(a,uint32(C))
if 40<=uint32(bL-ah){goto aw
}
bM=56
bN=bL-C
if uint32(bN)<=uint32(bM){goto ax
}
ai=bN
ay:t=Fn11462(m,ai)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(t)+8)=C
*(*int32)(unsafe.Add(a,_consts[56]))=t
*_i32(a,uint32(t)+4)=t+ai
*_i32(a,uint32(t))=t+56
l=t+16
az: *_i32(a,uint32(J))=l
c9= *_i64(a,uint32(B)+24)
*_i64(a,uint32(l)+24)=c9
da= *_i64(a,uint32(B)+32)
*_i64(a,uint32(l)+32)=da
db= *_i64(a,uint32(B)+16)
*_i64(a,uint32(l)+16)=db
dc= *_i64(a,uint32(B)+8)
*_i64(a,uint32(l)+8)=dc
dd= *_i64(a,uint32(B))
*_i64(a,uint32(l))=dd
*_i32(a,uint32(l)+24)=b
bO=32
bP=bK-bO
if bP!=0{J=J+bO
bK=bP
goto av
}
g:return b
h: *_i32(a,uint32(v))=K+376
b=K
goto k
i:L=ak
goto j
a:return 0
l:bT=Fn13884(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
an=bT
goto m
n:ax=O
ay=N
goto p
r:b3= *_i32(a,uint32(b)+64)
base.MemoryCopy(m,aH,b3+Q,aK)
goto s
u: *_i32(a,uint32(w))=R+160
c=R
goto x
v:S=aO
goto w
y: *_i32(a,uint32(b)+228)=c
goto z
A: *_i32(a,uint32(b)+232)=c
goto B
C: *_i32(a,uint32(b)+236)=c
goto D
E: *_i32(a,uint32(b)+240)=c
goto F
G: *_i32(a,uint32(b)+244)=c
goto H
I: *_i32(a,uint32(b)+256)=c
goto J
K: *_i32(a,uint32(b)+252)=c
goto L
M: *_i32(a,uint32(b)+248)=c
goto N
O: *_i32(a,uint32(b)+264)=c
goto P
Q: *_i32(a,uint32(b)+260)=c
goto R
S: *_i32(a,uint32(b)+268)=c
goto T
U: *_i32(a,uint32(b)+272)=c
goto V
W: *_i32(a,uint32(b)+276)=c
goto X
Y:a3=U
a4=T
goto aa
ac:cw= *_i32(a,uint32(b)+120)
base.MemoryCopy(m,be,cw+W,bh)
goto ad
af: *_i32(a,uint32(x))=X+40
d=X
goto ai
ag:Y=bl
goto ah
aj: *_i32(a,uint32(y))=Z+8
ab=Z
goto am
ak:aa=bo
goto al
an:z= *(*int32)(unsafe.Add(a,_consts[56]))
bs= *_i32(a,uint32(z)+4)
ac= *_i32(a,uint32(z))
if 160<=uint32(bs-ac){goto aA
}
bt=176
bu=bs-z
if uint32(bu)<=uint32(bt){goto aB
}
ad=bu
aC:r=Fn11462(m,ad)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(r)+8)=z
*(*int32)(unsafe.Add(a,_consts[56]))=r
*_i32(a,uint32(r)+4)=r+ad
*_i32(a,uint32(r))=r+176
j=r+16
aD:base.MemoryCopy(m,j,br,int32(156))
bv=0
*_i32(a,uint32(j)+72)=bv
*_i32(a,uint32(j)+36)=bv
*_i32(a,uint32(j)+12)=b
*_i32(a,uint32(j)+52)=d
*_i32(a,uint32(d)+20)=b
bw= *_i32(a,uint32(d)+36)
*_i32(a,uint32(bw))=j
cD= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=cD& -129
bx=bw
goto ao
aA: *_i32(a,uint32(z))=ac+160
j=ac
goto aD
aB:ad=bt
goto aC
ap: *_i32(a,uint32(A))=ae+160
k=ae
goto as
aq:af=bA
goto ar
at:cM= *_i32(a,uint32(b)+176)
base.MemoryCopy(m,bF,cM+ag,bI)
goto au
aw: *_i32(a,uint32(C))=ah+40
l=ah
goto az
ax:ai=bM
goto ay
}
func Fn13686(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,j,b,k,c,l,d,n,o,e,p,f,q,r int32
if l0==l1{goto d
}
g=int32(*_u8(a,uint32(l0)+4))
if g&64==0{goto e
}
f:i=int32(*_u8(a,uint32(l1)+4))
if i&64==0{goto g
}
h:b=Fn13342(m,l0,l1,9926,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c= *_i32(a,uint32(l0)+4)
if c&64!=0{goto b
}
l= *_i32(a,uint32(l0))
d=l-1
*_i32(a,uint32(l0))=d
if d==0{goto i
}
if c&-1008!=0{goto b
}
Fn13207(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b:e= *_i32(a,uint32(l1)+4)
if e&64!=0{goto c
}
p= *_i32(a,uint32(l1))
f=p-1
*_i32(a,uint32(l1))=f
if f==0{goto j
}
if e&-1008!=0{goto c
}
Fn13207(m,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c:return b
d:return 0
e:h= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=h+1
goto f
g:j= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=j+1
goto h
a:return 0
i:Fn13802(m,l0)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
j:Fn13802(m,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return b
}
func Fn13936(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,cl,b,aB,aC,cm,cn,e,x,U,V,aD,aE,y,aF,aG int32
var co,W,X,z,aH,aI,aJ,aK,aL,cp,cq,cr,i,cs,ct,j int32
var cu,aM,cv,A,Y,cw,aN,c,cx,aO,aP,cy,cz,cA,cB,Z int32
var aQ,aR,aS,n,cC,aT,aU,o,cD,aV,aW,aX,cE,aY,f,cF int32
var aZ,a0,cG,cH,cI,cJ,a1,g,cK,a2,a3,a4,cL,cM,p,cN int32
var cO,aa,a5,a6,a7,q,cP,a8,a9,d,cQ,cR,cS,cT,ab,ba int32
var ac,bb,ad,cU,bc,cV,cW,r,bd,ae,B,C,cX,D,cY,cZ int32
var be,c0,bf,bg,E,s,af,c1,bh,c2,bi,k,bj,bk,F,bl int32
var c3,bm,c4,bn,bo,bp,bq,ag,c5,G,br,ah,bs,ai,c6,aj int32
var c7,bt,c8,t,bu,bv,bw,u,c9,da,bx,db,by,bz,dc,ak int32
var al,dd,de,bA,df,bB,bC,bD,dg,dh,di,bE,H,am,bF,an int32
var dj,ao,dk,bG,dl,I,bH,bI,bJ,ap,dm,dn,bK,do,bL,bM int32
var dp,dq,bN,J,aq,bO,ar,dr,as,ds,bP,dt,K,bQ,bR,bS int32
var at,du,dv,bT,dw,bU,bV,dx,dy,bW,L,au,bX,av,dz,aw int32
var dA,bY,dB,N,bZ,b0,b1,O,dC,dD,b2,dE,b3,b4,dF,b5 int32
var ax,b6,P,dG,dH,b7,dI,b8,b9,dJ,ay,l,dK,Q,ca,dL int32
var dM,cb,dN,v,cc,az,cd,aA,dO,ce,dP,w,cf,R,cg,ch int32
var dQ,h int32
var dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,ci,S,cj,ck int64
_,_,_=cy,cG,cL
T=0
cl=m.G0
b=cl-80
m.G0=b
*_i32(a,uint32(b)+52)=T
*_i32(a,uint32(b)+48)=l2
aB=48
aC=Fn37970(m,b+aB,23776160,aB,8,10022)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aC!=0{goto g
}
e=8986021
h:x=6
U=T
i:V=1
aD=int32(uint32(x+U+V)>>(uint(V)%32))
aE=x-V
if uint32(aD)<uint32(aE){goto j
}
y=aE
k:aF=y<<3
aG= *_i32(a,uint32(aF)+uint32(_consts[58]))
if l2<aG{goto l
}
if aG<l2{W=x
X=y
goto c
}
co= *_i32(a,uint32(aF)+uint32(_consts[59]))
z=co
m:aH= *(*int32)(unsafe.Add(a,_consts[60]))
aI= *(*int32)(unsafe.Add(a,_consts[61]))
if aI==0{goto n
}
aK=aI
o:if uint32(aH)<=76{goto p
}
aL=0
q:cp=int32(*_u16(a,uint32(aL<<1)+uint32(_consts[62])))
cq= *_i32(a,uint32(aK)+20)
cr=Fn37851(m,cp+26781896,cq)
a=m.M
i=Fn11493(m,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=1
*_u8(a,uint32(l1)+384)=uint8(ct)
*_i64(a,uint32(l1)+388)=0
j=l1+388
cu= *_i32(a,uint32(l1)+64)
if cu!=2{goto r
}
d=T
s: *_i64(a,uint32(b)+40)=0
cQ= *_i32(a,uint32(l1)+68)
Fn13919(m,b+40,cQ,l2,1)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(b)+40)
if cS!=0{goto t
}
if i!=0{goto u
}
v:R= -1
if d==0{h=R
goto b
}
cg= *_i32(a,uint32(d)+4)
if cg&64!=0{h=R
goto b
}
if cg&128==0{ch=R
goto d
}
Fn38023(m,d)
a=m.M
h=R
b:m.G0=b+80
return h
a:return 0
g:cn= *_i32(a,uint32(aC)+4)
e=cn
goto h
w:z=0
goto m
c:if W!=X{x=W
U=X
goto i
}
goto w
j:y=aD
goto k
l:W=y
X=U
goto c
n:aJ=28255024
*(*int32)(unsafe.Add(a,_consts[61]))=aJ
aK=aJ
goto o
p:aL=aH
goto q
r:aM= *_i32(a,uint32(l1)+72)
cv= *_i32(a,uint32(aM)+16)
A=0
Y=Fn8957(m,aM+20,cv,A,3,A,A,A)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aN=Fn37997(m,e)
a=m.M
c=Fn11413(m,aN+139)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aO=aN+119
*_i32(a,uint32(c)+16)=aO
*_i64(a,uint32(c))=0
aP=c+20
*_i32(a,uint32(c)+12)=aP
*_i32(a,uint32(c)+8)=c
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=l2
cy=Fn11088(m,aP,aO,23786144,b+32)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(c)+12)
cB=Fn37997(m,cA)
a=m.M
*_i32(a,uint32(c)+16)=cB
Z=c
x:aQ= *_i32(a,uint32(Z))
if aQ!=0{Z=aQ
goto x
}
aR= *_i32(a,uint32(l1)+392)
if aR!=0{goto y
}
aS=j
z: *_i32(a,uint32(aS))=c
*_i32(a,uint32(l1)+392)=Z
n=Fn11413(m,20)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(n)+12)=347
*_i32(a,uint32(n)+8)=23786272
*_i64(a,uint32(n))=4294967296
aT= *_i32(a,uint32(l1)+392)
if aT!=0{goto A
}
aU=j
B: *_i32(a,uint32(aU))=n
*_i32(a,uint32(l1)+392)=n
o=Fn11413(m,20)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(o)+12)=13
*_i32(a,uint32(o)+8)=23786620
*_i64(a,uint32(o))=4294967296
aV= *_i32(a,uint32(l1)+392)
if aV!=0{goto C
}
aW=j
D: *_i32(a,uint32(aW))=o
*_i32(a,uint32(l1)+392)=o
aX=Fn37997(m,z)
a=m.M
if l2==413{goto E
}
cI= *_i32(a,uint32(Y)+16)
cJ=Fn37997(m,e)
a=m.M
a1=aX+cI+cJ
g=Fn11413(m,a1+24)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a2=a1+4
*_i32(a,uint32(g)+16)=a2
*_i64(a,uint32(g))=0
a3=20
a4=g+a3
*_i32(a,uint32(g)+12)=a4
*_i32(a,uint32(g)+8)=g
*_i32(a,uint32(b)+20)=Y+a3
*_i32(a,uint32(b)+16)=e
cL=Fn11088(m,a4,a2,z,b+16)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
p=g
F:cN= *_i32(a,uint32(p)+12)
cO=Fn37997(m,cN)
a=m.M
*_i32(a,uint32(p)+16)=cO
aa=p
G:a5= *_i32(a,uint32(aa))
if a5!=0{aa=a5
goto G
}
a6= *_i32(a,uint32(l1)+392)
if a6!=0{goto H
}
a7=j
I: *_i32(a,uint32(a7))=p
*_i32(a,uint32(l1)+392)=aa
q=Fn11413(m,20)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(q)+12)=14
*_i32(a,uint32(q)+8)=23786634
*_i64(a,uint32(q))=4294967296
a8= *_i32(a,uint32(l1)+392)
if a8!=0{goto J
}
a9=j
K: *_i32(a,uint32(a9))=q
*_i32(a,uint32(l1)+392)=q
d=Y
goto s
y:aS=aR
goto z
A:aU=aT
goto B
C:aW=aV
goto D
E:cE=Fn37997(m,e)
a=m.M
aY=cE+aX
f=Fn11413(m,aY+41)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
aZ=aY+21
*_i32(a,uint32(f)+16)=aZ
*_i64(a,uint32(f))=0
a0=f+20
*_i32(a,uint32(f)+12)=a0
*_i32(a,uint32(f)+8)=f
*_i32(a,uint32(b))=e
dR= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(b)+8)=dR
cG=Fn11088(m,a0,aZ,z,b)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
p=f
goto F
H:a7=a6
goto I
J:a9=a8
goto K
d:Fn11415(m,d)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
h=ch
goto b
t:Fn13920(m,b+40,1,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
ab= *_i32(a,uint32(b)+40)
if ab==0{goto L
}
ba= *_i32(a,uint32(ab)+16)
ac=ba+25
bb= *_i32(a,uint32(b)+44)
if uint32(ac)<uint32(bb){r=ac
bd=ba
ae=bb
B=ab
goto M
}
ad=ac
N:Fn13744(m,b+40,ad)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
bc= *_i32(a,uint32(b)+40)
cV= *_i32(a,uint32(bc)+16)
cW= *_i32(a,uint32(b)+44)
r=ad
bd=cV
ae=cW
B=bc
M: *_i32(a,uint32(B)+16)=r
C=bd+B
cX=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
*_u8(a,uint32(C)+44)=uint8(cX)
dS= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(C)+36)=dS
dT= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(C)+28)=dT
dU= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(C)+20)=dU
D=r+40
if uint32(ae)<=uint32(D){goto O
}
bf=r
bg=ae
E=B
P: *_i32(a,uint32(E)+16)=D
s=bf+E
dV= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(s)+52)=dV
dW= *(*int64)(unsafe.Add(a,_consts[69]))
*_i64(a,uint32(s)+44)=dW
dX= *(*int64)(unsafe.Add(a,_consts[70]))
*_i64(a,uint32(s)+36)=dX
dY= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(s)+28)=dY
dZ= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(s)+20)=dZ
af=r+56
if uint32(bg)<=uint32(af){goto Q
}
bi=D
k=E
R:bj=bi+k
d0= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(bj)+28)=d0
d1= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(bj)+20)=d1
*_i32(a,uint32(k)+16)=af
bk= *_i32(a,uint32(j))
if bk!=0{goto S
}
ci=0
T:bq=0
*_u8(a,uint32(b)+79)=uint8(bq)
ag=bq
S=ci
U:cj=10
ck=base.I64_div_u_s(S,cj)
c5=base.I32_wrap_i64(S-ck*cj)|48
*_u8(a,uint32(ag+b+78))=uint8(c5)
G=ag-1
if 9<uint64(S){ag=G
S=ck
goto U
}
br=0
ah=br-G
if k==br{goto V
}
bs= *_i32(a,uint32(k)+16)
ai=bs-G
c6= *_i32(a,uint32(b)+44)
if uint32(ai)<uint32(c6){t=ai
bu=bs
bv=k
goto W
}
aj=ai
X:Fn13744(m,b+40,aj)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
bt= *_i32(a,uint32(b)+40)
c8= *_i32(a,uint32(bt)+16)
t=aj
bu=c8
bv=bt
W:if ah!=0{goto Y
}
Z:bw= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bw)+16)=t
u=t+2
c9= *_i32(a,uint32(b)+44)
if uint32(c9)<=uint32(u){goto aa
}
by=bw
bz=t
ab:dc=2573
*_u16(a,uint32(by+bz)+20)=uint16(dc)
ak= *_i32(a,uint32(b)+40)
*_i32(a,uint32(ak)+16)=u
if l2==405{goto ac
}
ax=u
b6=ak
ad:P=ax+2
dG= *_i32(a,uint32(b)+44)
if uint32(dG)<=uint32(P){goto ae
}
b8=b6
b9=ax
af:dJ=2573
*_u16(a,uint32(b9+b8)+20)=uint16(dJ)
ay= *_i32(a,uint32(b)+40)
*_i32(a,uint32(ay)+16)=P
l=Fn11413(m,20)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
*_i32(a,uint32(l)+16)=P
*_i32(a,uint32(l)+12)=ay+20
*_i32(a,uint32(l)+8)=ay
*_i64(a,uint32(l))=0
Q=l
ag:ca= *_i32(a,uint32(Q))
if ca!=0{Q=ca
goto ag
}
dL= *_i32(a,uint32(l1)+388)
*_i32(a,uint32(Q))=dL
dM= *_i32(a,uint32(l1)+392)
if dM==0{goto ah
}
ai: *_i32(a,uint32(l1)+388)=l
if i!=0{goto aj
}
cb=9335841
ak:Fn13939(m,l1,l2,cb)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
v= *_i32(a,uint32(l1)+4)
if 1023<v{goto e
}
cc=l0+4108
az= *_i32(a,uint32(l0)+uint32(_consts[75]))
cd=cc+az<<2
if az!=0{goto al
}
am: *_i32(a,uint32(cd))=v
*_i32(a,uint32(l0)+uint32(_consts[75]))=az+1
e:dP= *_i32(a,uint32(l0)+uint32(_consts[76]))
if dP<v{goto an
}
ao:if i!=0{goto ap
}
aq:w=0
if d==w{h=w
goto b
}
cf= *_i32(a,uint32(d)+4)
if cf&64!=0{h=w
goto b
}
if cf&128==0{ch=w
goto d
}
Fn38023(m,d)
a=m.M
h=w
goto b
L:ad=25
goto N
O:Fn13744(m,b+40,D)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(b)+44)
be= *_i32(a,uint32(b)+40)
c0= *_i32(a,uint32(be)+16)
bf=c0
bg=cZ
E=be
goto P
Q:Fn13744(m,b+40,af)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
bh= *_i32(a,uint32(b)+40)
c2= *_i32(a,uint32(bh)+16)
bi=c2
k=bh
goto R
S:F=bk
bl=0
ar:c3= *_i32(a,uint32(F)+4)
switch c3{case 0:bm=16
goto f
case 1:goto as
default:bn=0
}
at:bo=bn+bl
bp= *_i32(a,uint32(F))
if bp!=0{F=bp
bl=bo
goto ar
}
ci=base.I64_extend_i32_u(bo)
goto T
f:c4= *_i32(a,uint32(F+bm))
bn=c4
goto at
as:bm=12
goto f
V:aj=ah
goto X
Y:base.MemoryCopy(m,bu+bv+20,G+b+79,ah)
goto Z
aa:Fn13744(m,b+40,u)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bx= *_i32(a,uint32(b)+40)
db= *_i32(a,uint32(bx)+16)
by=bx
bz=db
goto ab
ac:al=t+9
dd= *_i32(a,uint32(b)+44)
if uint32(dd)<=uint32(al){goto au
}
bB=ak
bC=u
av:bD=bC+bB
dg= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(bD)+23)=dg
dh= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(bD)+20)=dh
di= *_i32(a,uint32(b)+40)
*_i32(a,uint32(di)+16)=al
bE= *(*int32)(unsafe.Add(a,_consts[79]))
H=Fn37997(m,bE)
a=m.M
am= *_i32(a,uint32(b)+40)
if am!=0{goto aw
}
ao=H
ax:Fn13744(m,b+40,ao)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
bG= *_i32(a,uint32(b)+40)
dl= *_i32(a,uint32(bG)+16)
I=ao
bH=bG
bI=dl
ay:if H!=0{goto az
}
aA:bJ= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bJ)+16)=I
ap=I+2
dm= *_i32(a,uint32(b)+44)
if uint32(dm)<=uint32(ap){goto aB
}
bL=bJ
bM=I
aC:dp=8236
*_u16(a,uint32(bM+bL)+20)=uint16(dp)
dq= *_i32(a,uint32(b)+40)
*_i32(a,uint32(dq)+16)=ap
bN= *(*int32)(unsafe.Add(a,_consts[80]))
J=Fn37997(m,bN)
a=m.M
aq= *_i32(a,uint32(b)+40)
if aq!=0{goto aD
}
as=J
aE:Fn13744(m,b+40,as)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
bP= *_i32(a,uint32(b)+40)
dt= *_i32(a,uint32(bP)+16)
K=as
bQ=bP
bR=dt
aF:if J!=0{goto aG
}
aH:bS= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bS)+16)=K
at=K+2
du= *_i32(a,uint32(b)+44)
if uint32(du)<=uint32(at){goto aI
}
bU=bS
bV=K
aJ:dx=8236
*_u16(a,uint32(bV+bU)+20)=uint16(dx)
dy= *_i32(a,uint32(b)+40)
*_i32(a,uint32(dy)+16)=at
bW= *(*int32)(unsafe.Add(a,_consts[81]))
L=Fn37997(m,bW)
a=m.M
au= *_i32(a,uint32(b)+40)
if au!=0{goto aK
}
aw=L
aL:Fn13744(m,b+40,aw)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
bY= *_i32(a,uint32(b)+40)
dB= *_i32(a,uint32(bY)+16)
N=aw
bZ=bY
b0=dB
aM:if L!=0{goto aN
}
aO:b1= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b1)+16)=N
O=N+2
dC= *_i32(a,uint32(b)+44)
if uint32(dC)<=uint32(O){goto aP
}
b3=b1
b4=N
aQ:dF=2573
*_u16(a,uint32(b4+b3)+20)=uint16(dF)
b5= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b5)+16)=O
ax=O
b6=b5
goto ad
au:Fn13744(m,b+40,al)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
bA= *_i32(a,uint32(b)+40)
df= *_i32(a,uint32(bA)+16)
bB=bA
bC=df
goto av
aw:bF= *_i32(a,uint32(am)+16)
an=bF+H
dj= *_i32(a,uint32(b)+44)
if uint32(an)<uint32(dj){I=an
bH=am
bI=bF
goto ay
}
ao=an
goto ax
az:base.MemoryCopy(m,bH+bI+20,bE,H)
goto aA
aB:Fn13744(m,b+40,ap)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bK= *_i32(a,uint32(b)+40)
do= *_i32(a,uint32(bK)+16)
bL=bK
bM=do
goto aC
aD:bO= *_i32(a,uint32(aq)+16)
ar=bO+J
dr= *_i32(a,uint32(b)+44)
if uint32(ar)<uint32(dr){K=ar
bQ=aq
bR=bO
goto aF
}
as=ar
goto aE
aG:base.MemoryCopy(m,bQ+bR+20,bN,J)
goto aH
aI:Fn13744(m,b+40,at)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
bT= *_i32(a,uint32(b)+40)
dw= *_i32(a,uint32(bT)+16)
bU=bT
bV=dw
goto aJ
aK:bX= *_i32(a,uint32(au)+16)
av=bX+L
dz= *_i32(a,uint32(b)+44)
if uint32(av)<uint32(dz){N=av
bZ=au
b0=bX
goto aM
}
aw=av
goto aL
aN:base.MemoryCopy(m,bZ+b0+20,bW,L)
goto aO
aP:Fn13744(m,b+40,O)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
b2= *_i32(a,uint32(b)+40)
dE= *_i32(a,uint32(b2)+16)
b3=b2
b4=dE
goto aQ
ae:Fn13744(m,b+40,P)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
b7= *_i32(a,uint32(b)+40)
dI= *_i32(a,uint32(b7)+16)
b8=b7
b9=dI
goto af
ah: *_i32(a,uint32(l1)+392)=Q
goto ai
aj:cb=i
goto ak
al:aA=cc
aR:dO= *_i32(a,uint32(aA))
if dO==v{goto e
}
ce=aA+4
if uint32(ce)<uint32(cd){aA=ce
goto aR
}
goto am
an: *_i32(a,uint32(l0)+uint32(_consts[76]))=v
goto ao
ap:Fn38023(m,i)
a=m.M
goto aq
u:Fn38023(m,i)
a=m.M
goto v
}
func Fn14321(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bV,bW,bX,aQ,bY,aR,aS,bZ,b,aT,z,b0,A,b1,B,b2 int32
var b3,b4,C,aU,b5,b6,D,b7,E,b8,F,b9,ca,cb,G,aV int32
var cc,cd,H,ce,I,cf,J,cg,ch,ci,K,aW,cj,ck,L,cl int32
var N,cm,O,cn,co,cp,k,aX,cq,aY,P,cr,cs,ct,aZ,cu int32
var a0,a1,cv,Q,cw,R,cx,S,cy,cz,cA,l,a2,cB,a3,T int32
var cC,cD,cE,a4,cF,a5,a6,cG,U,cH,V,cI,W,cJ,cK,cL int32
var X,a7,cM,cN,a8,cO,cP,cQ,Y,cR,Z,cS,aa,cT,cU,cV int32
var n,a9,cW,ba,cX,cY,ab,cZ,c0,c1,bb,c2,bc,bd,c3,ac int32
var be,c4,e,bf,bg,r,c5,c6,o,bh,bi,c7,g,c8,ad,c9 int32
var ae,da,db,dc,bj,af,dd,de,df,dg,dh,di,ag,dj,ah,dk int32
var dl,dm,bk,p,dn,bl,ai,do,dp,dq,bm,dr,bn,bo,ds,dt int32
var du,dv,dw,bp,bq,dx,h,q,d,dy,dz,dA,i,br,dB,dC int32
var bs,dD,bt,dE,bu,bv,s,dF,bw,aj,t,dG,dH,ak,dI,al int32
var dJ,am,dK,dL,dM,an,bx,dN,dO,dP,dQ,dR,dS,dT,by,bz int32
var dU,u,bA,dV,bB,v,bC,ao,dW,ap,dX,aq,dY,dZ,d0,ar int32
var bD,d1,d2,d3,d4,d5,d6,d7,d8,j,d9,bE,ea,as,at,bF int32
var bG,bH,w,bI,x,bJ,bK,eb,ec,bL,ed,ee,au,ef,av,eg int32
var aw,eh,ei,ej,ax,bM,ek,el,em,en,ay,eo,az,ep,aA,eq int32
var er,es,aB,bN,et,eu,ev,f,ew,ex,ey,ez,eA,bO,eB,eC int32
var eD,eE,eF,eG,eH,bP,eI,eJ,aC,eK,eL,eM,eN,eO,eP,eQ int32
var aD,eR,aE,eS,aF,eT,eU,eV,aG,bQ,eW,eX,eY,eZ,aH,e0 int32
var aI,e1,aJ,e2,e3,e4,aK,bR,e5,e6,e7,e8,aL,e9,aM,fa int32
var aN,fb,fc,fd,aO,bS,fe,ff,bT,aP,c,fg int32
var fh,fi,fj,bU,y,fk,fl,fm,fn,fo,fp,fq int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=b2,b9,cg,cn,cs,cy,cD,cJ,cT,c0,da,dg,dk,dp,dK,dY
_,_,_,_,_,_,_,_,_=d7,eh,eq,eC,eE,eT,e2,e7,fb
bV=m.G0
bW=m.G4
if bV-bW<65536{goto o
}
bX=m.G0
m.G0=bX-32
if 513<=l2{goto p
}
aR=int32(*_u8(a,uint32(l1)+8))
if aR==10{goto q
}
b=l1
aT=aR
r:switch aT&255-2{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
case 7:goto z
default:}
z= *_i32(a,uint32(l0))
if z==0{goto A
}
b0= *_i32(a,uint32(z)+16)
A=b0+1
b1= *_i32(a,uint32(l0)+4)
if uint32(A)<uint32(b1){C=A
aU=z
goto B
}
B=A
C:b2=Fn13743(m,l0,B,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(l0))
C=B
aU=b4
B:b5=78
*_u8(a,uint32(C+aU+19))=uint8(b5)
b6= *_i32(a,uint32(l0))
*_i32(a,uint32(b6)+16)=C
c=1
b:fg=m.G0
m.G0=fg+32
return c
o:base.Wasm_trap_unreachable()
for{}
p:aQ=0
Fn13876(m,aQ,8721013,aQ)
a=m.M
bY=m.ExcPending
if bY==0{c=0
goto b
}
a:return 0
d:c=aP
goto b
z:eK= *(*int32)(unsafe.Add(a,_consts[82]))
eL= *_i32(a,uint32(b))
eM= *_i32(a,uint32(eL)+16)
if eK==eM{goto g
}
eN= *(*int32)(unsafe.Add(a,_consts[83]))
eO= *_i32(a,uint32(b))
eP= *_i32(a,uint32(eO)+16)
if eN==eP{goto g
}
Fn13878(m,8782440,0)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
bT=0
D:aP=bT
goto d
y:dx=m.G0
h=dx-32
m.G0=h
q= *_i32(a,uint32(b))
d= *_i32(a,uint32(q)+16)
dy= *_i32(a,uint32(q)+20)
dz= *_i32(a,uint32(dy)+4)
if dz!=10102{goto h
}
dA= *(*int32)(unsafe.Add(a,_consts[84]))
if d==dA{goto h
}
i= *(*int32)(unsafe.Add(a,_consts[85]))
if i!=0{goto E
}
F:dG= *_i32(a,uint32(d)+4)
*_i32(a,uint32(h)+16)=dG+20
Fn13876(m,0,9058045,h+16)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
aC=0
i:m.G0=h+32
c=aC
goto b
x:Y= *_i32(a,uint32(l0))
if Y==0{goto G
}
cR= *_i32(a,uint32(Y)+16)
Z=cR+1
cS= *_i32(a,uint32(l0)+4)
if uint32(Z)<uint32(cS){n=Z
a9=Y
goto H
}
aa=Z
I:cT=Fn13743(m,l0,aa,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *_i32(a,uint32(l0))
n=aa
a9=cV
H:cW=97
*_u8(a,uint32(n+a9+19))=uint8(cW)
ba= *_i32(a,uint32(l0))
*_i32(a,uint32(ba)+16)=n
cX= *_i32(a,uint32(b))
cY= *_i32(a,uint32(cX)+24)
ab=n+4
cZ= *_i32(a,uint32(l0)+4)
if uint32(cZ)<=uint32(ab){goto J
}
bc=ba
bd=n
K: *_i32(a,uint32(bd+bc)+20)=cY
c3= *_i32(a,uint32(l0))
*_i32(a,uint32(c3)+16)=ab
ac= *_i32(a,uint32(b))
be= *_i32(a,uint32(ac)+20)
if be==0{goto L
}
c4= *_i32(a,uint32(ac)+16)
e=c4
bf=0
bg=be
r=0
M:c5=int32(*_u8(a,uint32(ac)+8))
if c5&4!=0{goto N
}
c6= *_i32(a,uint32(e)+24)
fj= *_i64(a,uint32(e)+16)
o=c6
bU=fj
bh=r
bi=e+32
O:c7=int32(*_u8(a,uint32(e)+8))
if c7==0{goto j
}
g= *_i32(a,uint32(l0))
if o!=0{goto P
}
if g==0{goto Q
}
di= *_i32(a,uint32(g)+16)
ag=di+1
dj= *_i32(a,uint32(l0)+4)
if uint32(ag)<uint32(dj){bk=g
p=ag
goto R
}
ah=ag
S:dk=Fn13743(m,l0,ah,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(l0))
bk=dm
p=ah
R:dn=105
*_u8(a,uint32(bk+p+19))=uint8(dn)
bl= *_i32(a,uint32(l0))
*_i32(a,uint32(bl)+16)=p
ai=p+8
do= *_i32(a,uint32(l0)+4)
if uint32(do)<=uint32(ai){goto T
}
bn=bl
bo=p
U: *_i64(a,uint32(bo+bn)+20)=bU
ds= *_i32(a,uint32(l0))
*_i32(a,uint32(ds)+16)=ai
V:dt=Fn14321(m,l0,e,l2+1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt==0{aP=0
goto d
}
dv= *(*int32)(unsafe.Add(a,_consts[86]))
if dv!=1{goto j
}
Fn14318(m)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
c=0
goto b
w:U= *_i32(a,uint32(l0))
if U==0{goto W
}
cH= *_i32(a,uint32(U)+16)
V=cH+1
cI= *_i32(a,uint32(l0)+4)
if uint32(V)<uint32(cI){X=V
a7=U
goto X
}
W=V
Y:cJ=Fn13743(m,l0,W,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(l0))
X=W
a7=cL
X:cM=115
*_u8(a,uint32(X+a7+19))=uint8(cM)
cN= *_i32(a,uint32(l0))
*_i32(a,uint32(cN)+16)=X
a8= *_i32(a,uint32(b))
cO= *_i32(a,uint32(a8)+16)
cP=Fn14319(m,l0,a8+20,cO)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
c=cP
goto b
v:fi= *_i64(a,uint32(b))
Q= *_i32(a,uint32(l0))
if Q==0{goto Z
}
cw= *_i32(a,uint32(Q)+16)
R=cw+1
cx= *_i32(a,uint32(l0)+4)
if uint32(R)<uint32(cx){l=R
a2=Q
goto aa
}
S=R
ab:cy=Fn13743(m,l0,S,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(l0))
l=S
a2=cA
aa:cB=100
*_u8(a,uint32(l+a2+19))=uint8(cB)
a3= *_i32(a,uint32(l0))
*_i32(a,uint32(a3)+16)=l
T=l+8
cC= *_i32(a,uint32(l0)+4)
if uint32(cC)<=uint32(T){goto ac
}
a5=a3
a6=l
ad: *_i64(a,uint32(a6+a5)+20)=fi
cG= *_i32(a,uint32(l0))
*_i32(a,uint32(cG)+16)=T
c=1
goto b
u:L= *_i32(a,uint32(l0))
if L==0{goto ae
}
cl= *_i32(a,uint32(L)+16)
N=cl+1
cm= *_i32(a,uint32(l0)+4)
if uint32(N)<uint32(cm){k=N
aX=L
goto af
}
O=N
ag:cn=Fn13743(m,l0,O,0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(l0))
k=O
aX=cp
af:cq=105
*_u8(a,uint32(k+aX+19))=uint8(cq)
aY= *_i32(a,uint32(l0))
*_i32(a,uint32(aY)+16)=k
fh= *_i64(a,uint32(b))
P=k+8
cr= *_i32(a,uint32(l0)+4)
if uint32(cr)<=uint32(P){goto ah
}
a0=aY
a1=k
ai: *_i64(a,uint32(a1+a0)+20)=fh
cv= *_i32(a,uint32(l0))
*_i32(a,uint32(cv)+16)=P
c=1
goto b
t:H= *_i32(a,uint32(l0))
if H==0{goto aj
}
ce= *_i32(a,uint32(H)+16)
I=ce+1
cf= *_i32(a,uint32(l0)+4)
if uint32(I)<uint32(cf){K=I
aW=H
goto ak
}
J=I
al:cg=Fn13743(m,l0,J,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(l0))
K=J
aW=ci
ak:cj=84
*_u8(a,uint32(K+aW+19))=uint8(cj)
ck= *_i32(a,uint32(l0))
*_i32(a,uint32(ck)+16)=K
c=1
goto b
s:D= *_i32(a,uint32(l0))
if D==0{goto am
}
b7= *_i32(a,uint32(D)+16)
E=b7+1
b8= *_i32(a,uint32(l0)+4)
if uint32(E)<uint32(b8){G=E
aV=D
goto an
}
F=E
ao:b9=Fn13743(m,l0,F,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(l0))
G=F
aV=cb
an:cc=70
*_u8(a,uint32(G+aV+19))=uint8(cc)
cd= *_i32(a,uint32(l0))
*_i32(a,uint32(cd)+16)=G
c=1
goto b
q:aS= *_i32(a,uint32(l1))
bZ=int32(*_u8(a,uint32(aS)+16))
b=aS+8
aT=bZ
goto r
A:B=1
goto C
am:F=1
goto ao
aj:J=1
goto al
ae:O=1
goto ag
ah:cs=Fn13743(m,l0,P,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
aZ= *_i32(a,uint32(l0))
cu= *_i32(a,uint32(aZ)+16)
a0=aZ
a1=cu
goto ai
Z:S=1
goto ab
ac:cD=Fn13743(m,l0,T,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
a4= *_i32(a,uint32(l0))
cF= *_i32(a,uint32(a4)+16)
a5=a4
a6=cF
goto ad
W:W=1
goto Y
G:aa=1
goto I
J:c0=Fn13743(m,l0,ab,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
bb= *_i32(a,uint32(l0))
c2= *_i32(a,uint32(bb)+16)
bc=bb
bd=c2
goto K
L:c=1
goto b
ap:aP=bp
goto d
N:o=bf
bU=base.I64_extend_i32_u(r)
bh=r+1
bi=e+16
goto O
j:bp=1
bq=bg-bp
if bq!=0{e=bi
bf=o
bg=bq
r=bh
goto M
}
goto ap
P:if g==0{goto aq
}
c8= *_i32(a,uint32(g)+16)
ad=c8+1
c9= *_i32(a,uint32(l0)+4)
if uint32(ad)<uint32(c9){bj=g
af=ad
goto ar
}
ae=ad
as:da=Fn13743(m,l0,ae,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *_i32(a,uint32(l0))
bj=dc
af=ae
ar:dd=115
*_u8(a,uint32(bj+af+19))=uint8(dd)
de= *_i32(a,uint32(l0))
*_i32(a,uint32(de)+16)=af
df= *_i32(a,uint32(o)+16)
dg=Fn14319(m,l0,o+20,df)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto V
aq:ae=1
goto as
Q:ah=1
goto S
T:dp=Fn13743(m,l0,ai,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
bm= *_i32(a,uint32(l0))
dr= *_i32(a,uint32(bm)+16)
bn=bm
bo=dr
goto U
c:aC=1
goto i
h:dT=int32(*_u8(a,uint32(d)+19))
if dT&16==0{goto k
}
by=0
bz= *(*int32)(unsafe.Add(a,_consts[87]))
if bz==by{v=by
goto l
}
dU= *(*int32)(unsafe.Add(a,_consts[88]))
u=dU
bA=bz
at:dV= *_i32(a,uint32(u+68))
if dV==d{v=u
goto l
}
bB=bA-1
if bB!=0{u=u+176
bA=bB
goto at
}
v=0
l:if v==0{goto k
}
bC= *_i32(a,uint32(q)+32)
ao= *_i32(a,uint32(l0))
if ao==0{goto au
}
dW= *_i32(a,uint32(ao)+16)
ap=dW+1
dX= *_i32(a,uint32(l0)+4)
if uint32(ap)<uint32(dX){ar=ap
bD=ao
goto av
}
aq=ap
aw:dY=Fn13743(m,l0,aq,0)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0= *_i32(a,uint32(l0))
ar=aq
bD=d0
av:d1=101
*_u8(a,uint32(ar+bD+19))=uint8(d1)
d2= *_i32(a,uint32(l0))
*_i32(a,uint32(d2)+16)=ar
d3= *(*int32)(unsafe.Add(a,_consts[88]))
d4=base.I32_div_s(v-d3,int32(176))
Fn14316(m,l0,d4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6= *_i32(a,uint32(bC)+16)
d7=Fn14319(m,l0,bC+20,d6)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto c
ax:fm= *_i64(a,uint32(t))
ak= *_i32(a,uint32(l0))
if ak==0{goto ay
}
dI= *_i32(a,uint32(ak)+16)
al=dI+1
dJ= *_i32(a,uint32(l0)+4)
if uint32(al)<uint32(dJ){an=al
bx=ak
goto az
}
am=al
aA:dK=Fn13743(m,l0,am,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM= *_i32(a,uint32(l0))
an=am
bx=dM
az:dN=103
*_u8(a,uint32(an+bx+19))=uint8(dN)
dO= *_i32(a,uint32(l0))
*_i32(a,uint32(dO)+16)=an
Fn14317(m,l0,fm)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
fn=Fn14333(m,b)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
Fn14317(m,l0,fn)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Fn14334(m,l0,b)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto c
E:y=int64(*_u32(a,uint32(q)+8))
br=0
dB=int32(*_u8(a,uint32(i)+8))
if dB&4!=0{goto aB
}
bt= *_i32(a,uint32(i)+16)
dE= *_i32(a,uint32(i)+12)
bu= *_i32(a,uint32(bt+(dE|base.I32_wrap_i64(y))<<2))
if bu== -1{aj=br
goto e
}
bv=bu
aC:s=bv+bt
fl= *_i64(a,uint32(s)+16)
if fl!=y{goto m
}
dF= *_i32(a,uint32(s)+24)
if dF!=0{goto m
}
t=s
n:if t!=0{goto ax
}
goto F
e:t=aj
goto n
aB:fk=int64(*_u32(a,uint32(i)+20))
if uint64(y)<uint64(fk){goto aD
}
aE:t=0
goto n
aD:dC= *_i32(a,uint32(i)+16)
bs=dC+base.I32_wrap_i64(y)<<4
dD=int32(*_u8(a,uint32(bs)+8))
if dD!=0{aj=bs
goto e
}
goto aE
aF:aj=br
goto e
m:bw= *_i32(a,uint32(s)+12)
if bw!= -1{bv=bw
goto aC
}
goto aF
ay:am=1
goto aA
k:j= *(*int32)(unsafe.Add(a,_consts[89]))
if j!=d{goto aG
}
aH:bK=q-8
eb= *_i32(a,uint32(bK))
if eb!=0{goto aI
}
ec= *_i32(a,uint32(d)+4)
*_i32(a,uint32(h))=ec+20
bL=0
Fn13876(m,bL,8638435,h)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
aC=bL
goto i
au:aq=1
goto aw
aI:au= *_i32(a,uint32(l0))
if au==0{goto aJ
}
ef= *_i32(a,uint32(au)+16)
av=ef+1
eg= *_i32(a,uint32(l0)+4)
if uint32(av)<uint32(eg){ax=av
bM=au
goto aK
}
aw=av
aL:eh=Fn13743(m,l0,aw,0)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej= *_i32(a,uint32(l0))
ax=aw
bM=ej
aK:ek=112
*_u8(a,uint32(ax+bM+19))=uint8(ek)
el= *_i32(a,uint32(l0))
*_i32(a,uint32(el)+16)=ax
fo=Fn14333(m,b)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn14317(m,l0,fo)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
ay= *_i32(a,uint32(l0))
if ay==0{goto aM
}
eo= *_i32(a,uint32(ay)+16)
az=eo+1
ep= *_i32(a,uint32(l0)+4)
if uint32(az)<uint32(ep){aB=az
bN=ay
goto aN
}
aA=az
aO:eq=Fn13743(m,l0,aA,0)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es= *_i32(a,uint32(l0))
aB=aA
bN=es
aN:et=100
*_u8(a,uint32(aB+bN+19))=uint8(et)
eu= *_i32(a,uint32(l0))
*_i32(a,uint32(eu)+16)=aB
Fn14334(m,l0,b)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
f= *_i32(a,uint32(bK))
fp= *_i64(a,uint32(f)+176)
Fn14317(m,l0,fp)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex= *_i32(a,uint32(f)+48)
Fn14316(m,l0,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
ez= *_i32(a,uint32(f)+216)
if ez==3{goto aP
}
eE=Fn14319(m,l0,9844351,0)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(f)+216)
if eG==2{goto aQ
}
bP=0
aR:eI= *_i32(a,uint32(f)+56)
Fn14316(m,l0,bP+eI)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
goto c
aS:Fn14332(m,l0,b)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto c
aG:d9=int32(*_u8(a,uint32(j)+16))
if d9&1!=0{goto aT
}
bH=d
aU:w= *_i32(a,uint32(bH)+8)
bI=base.B2i32(w==j)
if w==j{x=bI
goto f
}
if w!=0{bH=w
goto aU
}
x=bI
f:bJ=x
aV:if bJ==0{goto aS
}
goto aH
aT:bE= *_i32(a,uint32(d)+312)
if bE==0{goto aW
}
ea= *_i32(a,uint32(d)+328)
as=ea
at=bE-1
aX:bF= *_i32(a,uint32(as))
bG=base.B2i32(bF==j)
if bF==j{x=bG
goto f
}
if at!=0{as=as+4
at=at-1
goto aX
}
x=bG
goto f
aW:bJ=0
goto aV
aJ:aw=1
goto aL
aM:aA=1
goto aO
aP:eA= *_i32(a,uint32(f)+64)
bO= *_i32(a,uint32(eA))
eB=Fn37997(m,bO)
a=m.M
eC=Fn14319(m,l0,bO,eB)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto c
aQ:eH= *_i32(a,uint32(f)+68)
bP=eH*3600
goto aR
g:aD= *_i32(a,uint32(l0))
if aD==0{goto aY
}
eR= *_i32(a,uint32(aD)+16)
aE=eR+1
eS= *_i32(a,uint32(l0)+4)
if uint32(aE)<uint32(eS){aG=aE
bQ=aD
goto aZ
}
aF=aE
a0:eT=Fn13743(m,l0,aF,0)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV= *_i32(a,uint32(l0))
aG=aF
bQ=eV
aZ:eW=112
*_u8(a,uint32(aG+bQ+19))=uint8(eW)
eX= *_i32(a,uint32(l0))
*_i32(a,uint32(eX)+16)=aG
fq=Fn14333(m,b)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
Fn14317(m,l0,fq)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
aH= *_i32(a,uint32(l0))
if aH==0{goto a1
}
e0= *_i32(a,uint32(aH)+16)
aI=e0+1
e1= *_i32(a,uint32(l0)+4)
if uint32(aI)<uint32(e1){aK=aI
bR=aH
goto a2
}
aJ=aI
a3:e2=Fn13743(m,l0,aJ,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4= *_i32(a,uint32(l0))
aK=aJ
bR=e4
a2:e5=114
*_u8(a,uint32(aK+bR+19))=uint8(e5)
e6= *_i32(a,uint32(l0))
*_i32(a,uint32(e6)+16)=aK
e7=Fn14319(m,l0,9844351,0)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
aL= *_i32(a,uint32(l0))
if aL==0{goto a4
}
e9= *_i32(a,uint32(aL)+16)
aM=e9+1
fa= *_i32(a,uint32(l0)+4)
if uint32(aM)<uint32(fa){aO=aM
bS=aL
goto a5
}
aN=aM
a6:fb=Fn13743(m,l0,aN,0)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
fd= *_i32(a,uint32(l0))
aO=aN
bS=fd
a5:fe=0
*_u8(a,uint32(aO+bS+19))=uint8(fe)
ff= *_i32(a,uint32(l0))
*_i32(a,uint32(ff)+16)=aO
bT=1
goto D
aY:aF=1
goto a0
a1:aJ=1
goto a3
a4:aN=1
goto a6
}
func Fn14323(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var av,bP,aw,bQ,ax,bR,ay,az,F,aA,G,w,bS,bT,H,x int64
var bU,bV,bW,h,bX,bY,bZ,aB,b0,aC,b1,aD,b2,aE int64
var b3,b4,b5,c,aF,b6,I,b7,aG,b8,aH,aI,b9,aJ,ca,J int32
var cb,cc,K,cd,aK,L,e,o,ce,aL,cf,aM,aN,cg,aO,i int32
var ch,ci,cj,aP,ck,aQ,N,y,O,cl,cm,z,cn,co,cp,cq int32
var cr,aR,aS,cs,aT,p,ct,aU,cu,cv,cw,cx,aV,cy,cz,P int32
var aW,aX,cA,aY,Q,aZ,a0,f,cB,cC,cD,a1,q,R,cE,S int32
var r,a2,T,a3,a4,a5,U,cF,a6,a7,a8,cG,j,cH,cI,cJ int32
var cK,cL,cM,cN,a9,cO,b,cP,cQ,V,cR,cS,cT,k,ba,cU int32
var cV,bb,cW,bc,cX,bd,be,A,cY,bf,W,B,X,Y,cZ,bg int32
var c0,bh,c1,c2,c3,Z,c4,c5,c6,aa,c7,c8,ab,c9,da,l int32
var bi,db,dc,bj,dd,bk,de,bl,bm,C,df,bn,ac,D,ad,dg int32
var dh,di,dj,dk,dl,dm,dn,do,dp,ae,dq,dr,af,bo,ds,dt int32
var ag,bp,bq,du,br,ah,bs,bt,bu,dv,dw,s,d,dx,bv,dy int32
var dz,dA,ai,dB,dC,bw,dD,bx,dE,dF,dG,aj,dH,dI,dJ,ak int32
var dK,dL,by,bz,dM,dN,al,bA,bB,dO,bC,am,bD,bE,bF,dP int32
var dQ,dR,dS,dT,dU,dV,an,dW,dX,dY,dZ,d0,d1,d2,d3,d4 int32
var t,u,d5,bG,E,bH,bI,d6,d7,d8,d9,bJ,ea,bK,eb,ec int32
var ed,ee,ef,eg,ao,eh,ei,ej,ap,ek,el,aq,em,en,eo,ep int32
var eq,er,es,et,eu,bL,ev,ew,ex,ey,ez,ar,eA,eB,eC,eD int32
var eE,eF,eG,eH,as,eI,eJ,eK,at,eL,eM,v,eN,g,eO,bM int32
var bN,bO,n,eP,eQ,au,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0 int32
var e1 int32
_,_,_,_,_,_,_,_,_,_=cH,cJ,cM,dm,dR,d3,eb,ep,es,eD
av=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto v
}
b5=m.G0
c=b5-32
m.G0=c
aF=0
*_i32(a,uint32(l1)+8)=aF
b6=int32(*_u8(a,uint32(l0)+8))
if b6==aF{goto w
}
x:aG=1
*_u8(a,uint32(l0)+8)=uint8(aG)
aH=0
aI=aG
y:if 513<=l2{goto z
}
if aI!=0{goto c
}
aJ=aH&255
switch aJ-70{case 0:goto A
default:case 8:goto B
case 14:goto C
case 27:goto D
case 30:goto E
case 35:goto F
case 45:goto G
}
cO=m.G0
b=cO-112
m.G0=b
switch aJ-73{case 0:goto H
default:case 10:goto I
case 26:goto J
case 28:goto K
case 30:goto L
case 39:goto M
case 43:goto N
}
d:eU=1
*_u8(a,uint32(l0)+8)=uint8(eU)
b:m.G0=b+112
c:m.G0=c+32
return
v:base.Wasm_trap_unreachable()
for{}
O:b8=int32(*_u8(a,uint32(I)))
*_i32(a,uint32(l0))=I+1
aH=b8
aI=0
goto y
w:I= *_i32(a,uint32(l0))
b7= *_i32(a,uint32(l0)+4)
if I!=b7{goto O
}
goto x
z:b9=1
*_u8(a,uint32(l0)+8)=uint8(b9)
goto c
i:Fn14318(m)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
Fn13803(m,l1)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
e1=1
*_u8(a,uint32(l0)+8)=uint8(e1)
goto c
P:Fn14318(m)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
goto i
e:eW=1
*_u8(a,uint32(l0)+8)=uint8(eW)
Fn13803(m,l1)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
goto c
m:Fn14318(m)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
goto e
D:aQ= *_i32(a,uint32(l0)+4)
N= *_i32(a,uint32(l0))
if 4<=uint32(aQ-N){goto Q
}
R:cl=1
*_u8(a,uint32(l0)+8)=uint8(cl)
goto c
G:aK= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(l0))
if 4<=uint32(aK-L){goto S
}
T:ce=1
*_u8(a,uint32(l0)+8)=uint8(ce)
goto c
E:cc= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(l0))
if uint32(cc-K)<=7{goto U
}
bQ= *_i64(a,uint32(K))
*_i32(a,uint32(l0))=K+8
ax=bQ
V: *_i32(a,uint32(l1)+8)=5
*_i64(a,uint32(l1))=ax
goto c
F:ca= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(l0))
if uint32(ca-J)<=7{goto W
}
bP= *_i64(a,uint32(J))
*_i32(a,uint32(l0))=J+8
aw=bP
X: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aw
goto c
C: *_i32(a,uint32(l1)+8)=3
goto c
A: *_i32(a,uint32(l1)+8)=2
goto c
B: *_i32(a,uint32(l1)+8)=1
goto c
W:cb=1
*_u8(a,uint32(l0)+8)=uint8(cb)
aw=av
goto X
U:cd=1
*_u8(a,uint32(l0)+8)=uint8(cd)
ax=av
goto V
Y:aL=1
*_i32(a,uint32(l0))=e+o+aL
if uint32(e)<=uint32(aL){goto Z
}
i=Fn11474(m,(e+28)&-8)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if i==0{goto aa
}
*_i32(a,uint32(i)+16)=e
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
aP=i+20
if e!=0{goto ab
}
ac: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
ck=0
*_u8(a,uint32(aP+e))=uint8(ck)
goto c
S:e= *_i32(a,uint32(L))
o=L+4
*_i32(a,uint32(l0))=o
if uint32(e)<uint32(aK-o){goto Y
}
goto T
Z:if e!=0{goto ad
}
aM=28094516
ae:aN= *_i32(a,uint32(aM))
*_i32(a,uint32(l1))=aN
cg= *_i32(a,uint32(aN)+4)
if cg&64!=0{goto af
}
aO=262
ag: *_i32(a,uint32(l1)+8)=aO
goto c
ad:cf=int32(*_u8(a,uint32(o)))
aM=cf<<2+28094608
goto ae
af:aO=6
goto ag
a:return
aa:Fn14318(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=1
*_u8(a,uint32(l0)+8)=uint8(cj)
goto c
ab:base.MemoryCopy(m,aP,o,e)
goto ac
ah:if y==0{goto ai
}
cm=int32(*_u8(a,uint32(O)))
z=Fn13258(m,y)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if z==0{goto aj
}
co=Fn13262(m,z,base.B2i32(cm&255==105),1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co== -1{goto ak
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=z
cr= *(*int32)(unsafe.Add(a,_consts[86]))
if cr==1{goto P
}
aR=l2+1
aS=y
al:cs=int32(*_u8(a,uint32(l0)+8))
if cs!=0{goto e
}
aT= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0))
if aT==p{goto e
}
ct=int32(*_u8(a,uint32(p)))
aU=p+1
*_i32(a,uint32(l0))=aU
switch ct-105{case 0:goto am
default:goto e
case 10:goto an
}
Q:y= *_i32(a,uint32(N))
O=N+4
*_i32(a,uint32(l0))=O
if uint32(y)<=uint32(int32(uint32(aQ-O)>>1)){goto ah
}
goto R
ai: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto c
aj: *_i32(a,uint32(l1)+8)=1
goto i
ak:Fn11415(m,z)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto i
j:a9=aS-1
if a9!=0{aS=a9
goto al
}
goto c
ao:cL= *_i32(a,uint32(l1))
cM=Fn13303(m,cL,ay,c+8)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto j
an:aV=c+4
cy=int32(*_u8(a,uint32(l0)+8))
if cy!=0{goto n
}
cz= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(l0))
if uint32(cz-P)<4{goto n
}
aW= *_i32(a,uint32(P))
aX=P+4
*_i32(a,uint32(l0))=aX
cA= *_i32(a,uint32(l0)+4)
if uint32(aW)<uint32(cA-aX){Q=aW
aZ=0
goto ap
}
n:aY=1
*_u8(a,uint32(l0)+8)=uint8(aY)
Q=0
aZ=aY
ap:if aV!=0{goto aq
}
ar:if aZ==0{goto as
}
f=9844351
at:Fn14323(m,l0,c+8,aR)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=int32(*_u8(a,uint32(l0)+8))
if cC!=0{goto e
}
cD= *(*int32)(unsafe.Add(a,_consts[86]))
if cD==1{goto m
}
a1= *_i32(a,uint32(l1))
q= *_i32(a,uint32(c)+4)
R=int32(*_i8(a,uint32(f)))
if 57<R{goto g
}
if R<=47{goto au
}
av:S=c+24
r=0
a2=int32(*_u8(a,uint32(f)))
T=base.B2i32(a2==45)
a3=f+T
az=int64(*_i8(a,uint32(a3)))
if base.B2i32(1<uint32(q))&base.B2i32(az==48)!=0{j=r
goto f
}
if 19<q-T{j=r
goto f
}
F=az-48
*_i64(a,uint32(S))=F
if a2==45{goto aw
}
a4=1
ax:if q!=a4{goto ay
}
w=F
az:cG=int32(*_u8(a,uint32(f)))
if cG==45{goto aA
}
if w<0{j=r
goto f
}
aB:j=1
f:if j==0{goto g
}
bS= *_i64(a,uint32(c)+24)
cH=Fn13303(m,a1,bS,c+8)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto j
am:if uint32(aT-aU)<=7{goto aC
}
bR= *_i64(a,uint32(p)+1)
*_i32(a,uint32(l0))=p+9
ay=bR
aD:Fn14323(m,l0,c+8,aR)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=int32(*_u8(a,uint32(l0)+8))
if cw!=0{goto e
}
cx= *(*int32)(unsafe.Add(a,_consts[86]))
if cx!=1{goto ao
}
goto m
aC:cu=1
*_u8(a,uint32(l0)+8)=uint8(cu)
ay=0
goto aD
aq: *_i32(a,uint32(aV))=Q
goto ar
as:a0= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=a0+Q+1
f=a0
goto at
g:cJ=Fn13293(m,a1,f,q,c+8)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto j
au:if R!=45{goto g
}
cE=int32(*_u8(a,uint32(f)+1))
if uint32((cE-58)&255)<246{goto g
}
goto av
aw:a4=2
goto ax
ay:a5=T^ -1+q
aA=F
U=a3+1
aE:cF=int32(*_u8(a,uint32(U)))
a6=cF-48
if 9<uint32(a6&255){j=r
goto f
}
G=aA*10+base.I64_extend_i32_u(a6)&255
*_i64(a,uint32(S))=G
a7=1
a8=a5-a7
if a8!=0{a5=a8
aA=G
U=U+a7
goto aE
}
w=G
goto az
aA:if w-1<0{j=r
goto f
}
*_i64(a,uint32(S))=0-w
goto aB
I:eG=int32(*_u8(a,uint32(l0)+8))
if eG==0{goto aF
}
aG:eI=1
*_u8(a,uint32(l0)+8)=uint8(eI)
aE=0
aH:eJ=int32(*_u8(a,uint32(l0)+8))
if eJ==0{goto aI
}
aJ:eL=1
*_u8(a,uint32(l0)+8)=uint8(eL)
v=0
aK:eN=int32(*_u8(a,uint32(l0)+8))
if eN!=0{goto b
}
g=Fn11470(m,1,32)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
*_i32(a,uint32(g)+8)=v
*_i64(a,uint32(g))=aE
if v&2!=0{goto aL
}
bM=9137603
aM:bN=3
if v&bN==bN{goto aN
}
bO=bM
aO:n=Fn11205(m,23790544,g,0,bO)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if v&4==0{goto aP
}
aQ: *_i32(a,uint32(g)+16)=n
au= *(*int32)(unsafe.Add(a,_consts[90]))
*_i32(a,uint32(g)+24)=au
if au!=0{goto aR
}
aS: *(*int32)(unsafe.Add(a,_consts[90]))=g
eR= *_i32(a,uint32(n)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=eR
eS=int32(*_u16(a,uint32(n)+80))
eT=eS|16
*_u16(a,uint32(n)+80)=uint16(eT)
goto b
H:ey=int32(*_u8(a,uint32(l0)+8))
if ey==0{goto aT
}
aU:eA=1
*_u8(a,uint32(l0)+8)=uint8(eA)
aD=0
aV:eB=int32(*_u8(a,uint32(l0)+8))
if eB!=0{goto b
}
eC= *(*int32)(unsafe.Add(a,_consts[91]))
eD=Fn11547(m,l1,eC)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
eF= *_i32(a,uint32(l1))
*_i64(a,uint32(eF-48))=aD
goto b
J:ef=int32(*_u8(a,uint32(l0)+8))
if ef==0{goto aW
}
aX:eh=1
*_u8(a,uint32(l0)+8)=uint8(eh)
aC=0
aY:ei=int32(*_u8(a,uint32(l0)+8))
if ei==0{goto aZ
}
a0:ek=1
*_u8(a,uint32(l0)+8)=uint8(ek)
aq=0
a1:em=int32(*_u8(a,uint32(l0)+8))
if em!=0{goto d
}
en= *(*int32)(unsafe.Add(a,_consts[92]))
if uint32(en)<=uint32(aq){goto d
}
eo= *(*int32)(unsafe.Add(a,_consts[84]))
ep=Fn11547(m,b+16,eo)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er= *_i32(a,uint32(b)+16)
es=Fn14324(m,er,aC)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu= *(*int32)(unsafe.Add(a,_consts[93]))
bL= *(*int32)(unsafe.Add(a,_consts[84]))
ev= *_i32(a,uint32(b)+16)
Fn11813(m,l1,eu+aq*92,bL,bL,ev)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
Fn13803(m,b+16)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
goto b
N:dF=int32(*_u8(a,uint32(l0)+8))
if dF==0{goto a2
}
a3:dH=1
*_u8(a,uint32(l0)+8)=uint8(dH)
aB=0
a4:dI=int32(*_u8(a,uint32(l0)+8))
if dI==0{goto a5
}
a6:dK=1
*_u8(a,uint32(l0)+8)=uint8(dK)
by=0
a7:bz=b+108
dM=int32(*_u8(a,uint32(l0)+8))
if dM!=0{goto o
}
dN= *_i32(a,uint32(l0)+4)
al= *_i32(a,uint32(l0))
if uint32(dN-al)<4{goto o
}
bA= *_i32(a,uint32(al))
bB=al+4
*_i32(a,uint32(l0))=bB
dO= *_i32(a,uint32(l0)+4)
if uint32(bA)<uint32(dO-bB){am=bA
bD=0
goto a8
}
o:bC=1
*_u8(a,uint32(l0)+8)=uint8(bC)
am=0
bD=bC
a8:if bz!=0{goto a9
}
ba:if bD==0{goto bb
}
bF=9844351
bc:dP=int32(*_u8(a,uint32(l0)+8))
if dP!=0{goto b
}
dQ= *(*int32)(unsafe.Add(a,_consts[94]))
dR=Fn11547(m,b+88,dQ)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
*_i64(a,uint32(b))=aB
dT=Fn11088(m,b+16,32,9010629,b)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
dV= *_i32(a,uint32(b)+88)
an=0
dW=Fn187(m,dV-8,b+16,dT,an,an,an)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW==0{goto bd
}
d0= *_i32(a,uint32(b)+88)
d1= *_i32(a,uint32(d0-8))
*_i64(a,uint32(d1)+48)=base.I64_extend_i32_s(by)
d2= *(*int32)(unsafe.Add(a,_consts[0]))
d3=Fn11547(m,b+72,d2)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
t= *_i32(a,uint32(b)+108)
u=Fn11462(m,(t+28)&-8)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
bG=u+20
if t!=0{goto be
}
bf:E=0
*_u8(a,uint32(t+bG))=uint8(E)
*_i32(a,uint32(b)+64)=262
*_i32(a,uint32(b)+56)=u
bH= *_i32(a,uint32(b)+72)
bI= *_i32(a,uint32(bH)+16)
d6= *_i32(a,uint32(bI)+228)
Fn12023(m,d6,bH,bI,E,1,b+56,E,E)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
Fn13803(m,b+56)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9= *(*int32)(unsafe.Add(a,_consts[95]))
if d9==0{goto bg
}
bh:Fn13803(m,b+72)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
Fn13803(m,b+88)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto b
K:do=int32(*_u8(a,uint32(l0)+8))
if do==0{goto bi
}
bj:dq=1
*_u8(a,uint32(l0)+8)=uint8(dq)
af=0
bk:bo=b+16
ds=int32(*_u8(a,uint32(l0)+8))
if ds!=0{goto p
}
dt= *_i32(a,uint32(l0)+4)
ag= *_i32(a,uint32(l0))
if uint32(dt-ag)<4{goto p
}
bp= *_i32(a,uint32(ag))
bq=ag+4
*_i32(a,uint32(l0))=bq
du= *_i32(a,uint32(l0)+4)
if uint32(bp)<uint32(du-bq){ah=bp
bs=0
goto bl
}
p:br=1
*_u8(a,uint32(l0)+8)=uint8(br)
ah=0
bs=br
bl:if bo!=0{goto bm
}
bn:if bs==0{goto bo
}
bu=9844351
bp:dv=int32(*_u8(a,uint32(l0)+8))
if dv!=0{goto d
}
dw= *(*int32)(unsafe.Add(a,_consts[87]))
if uint32(dw)<=uint32(af){goto d
}
s= *_i32(a,uint32(b)+16)
d=Fn11462(m,(s+28)&-8)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(d)+16)=s
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
bv=d+20
if s!=0{goto bq
}
br:dy=0
*_u8(a,uint32(s+bv))=uint8(dy)
dz= *(*int32)(unsafe.Add(a,_consts[88]))
dA= *_i32(a,uint32(dz+af*176)+68)
ai=Fn11958(m,dA,d)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=dC+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ai
bw= *_i32(a,uint32(d)+4)
if bw&64!=0{goto b
}
dD= *_i32(a,uint32(d))
bx=dD-1
*_i32(a,uint32(d))=bx
if bx!=0{goto b
}
if bw&128!=0{goto bs
}
Fn11415(m,d)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto b
L:c2=int32(*_u8(a,uint32(l0)+8))
if c2==0{goto bt
}
bu:c4=1
*_u8(a,uint32(l0)+8)=uint8(c4)
h=0
bv:c5=int32(*_u8(a,uint32(l0)+8))
if c5==0{goto bw
}
bx:c7=1
*_u8(a,uint32(l0)+8)=uint8(c7)
ab=0
by:c9=int32(*_u8(a,uint32(l0)+8))
if c9!=0{goto d
}
da= *(*int32)(unsafe.Add(a,_consts[87]))
if uint32(da)<=uint32(ab){goto d
}
l= *(*int32)(unsafe.Add(a,_consts[96]))
if l==0{goto q
}
bi=0
db=int32(*_u8(a,uint32(l)+8))
if db&4!=0{goto bz
}
bk= *_i32(a,uint32(l)+16)
de= *_i32(a,uint32(l)+12)
bl= *_i32(a,uint32(bk+(de|base.I32_wrap_i64(h))<<2))
if bl== -1{ac=bi
goto k
}
bm=bl
bA:C=bm+bk
bY= *_i64(a,uint32(C)+16)
if bY!=h{goto r
}
df= *_i32(a,uint32(C)+24)
if df!=0{goto r
}
D=C
s:if D==0{goto q
}
ad= *_i32(a,uint32(D))
dg= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=dg+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ad
goto b
M:cP=int32(*_u8(a,uint32(l0)+8))
if cP==0{goto bB
}
bC:cR=1
*_u8(a,uint32(l0)+8)=uint8(cR)
H=0
bD:cS=int32(*_u8(a,uint32(l0)+8))
if cS!=0{goto h
}
cT= *(*int32)(unsafe.Add(a,_consts[97]))
if cT!=base.I32_wrap_i64(int64(uint64(H)>>32)){goto h
}
k= *(*int32)(unsafe.Add(a,_consts[98]))
if k==0{goto h
}
x=H&4294967295
ba=0
cU=int32(*_u8(a,uint32(k)+8))
if cU&4!=0{goto bE
}
bc= *_i32(a,uint32(k)+16)
cX= *_i32(a,uint32(k)+12)
bd= *_i32(a,uint32(bc+(cX|base.I32_wrap_i64(x))<<2))
if bd== -1{W=ba
goto l
}
be=bd
bF:A=be+bc
bV= *_i64(a,uint32(A)+16)
if bV!=x{goto t
}
cY= *_i32(a,uint32(A)+24)
if cY!=0{goto t
}
B=A
u:if B==0{goto h
}
X= *_i32(a,uint32(B))
Y= *_i32(a,uint32(X))
cZ= *_i32(a,uint32(X)+4)
bg= *_i32(a,uint32(X)+8)
*_i32(a,uint32(l1)+8)=bg
*_i32(a,uint32(l1)+4)=cZ
*_i32(a,uint32(l1))=Y
if bg&65280==0{goto b
}
c0= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=c0+1
goto b
bG:bT= *_i64(a,uint32(V))
*_i32(a,uint32(l0))=V+8
H=bT
goto bD
bB:cQ= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(l0))
if 7<uint32(cQ-V){goto bG
}
goto bC
h:bh=0
Fn13876(m,bh,8462240,bh)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto b
l:B=W
goto u
bE:bU=int64(*_u32(a,uint32(k)+20))
if uint64(x)<uint64(bU){goto bH
}
bI:B=0
goto u
bH:cV= *_i32(a,uint32(k)+16)
bb=cV+base.I32_wrap_i64(x)<<4
cW=int32(*_u8(a,uint32(bb)+8))
if cW!=0{W=bb
goto l
}
goto bI
bJ:W=ba
goto l
t:bf= *_i32(a,uint32(A)+12)
if bf!= -1{be=bf
goto bF
}
goto bJ
bK:bW= *_i64(a,uint32(Z))
*_i32(a,uint32(l0))=Z+8
h=bW
goto bv
bt:c3= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(l0))
if 7<uint32(c3-Z){goto bK
}
goto bu
bL:c8= *_i32(a,uint32(aa))
*_i32(a,uint32(l0))=aa+4
ab=c8
goto by
bw:c6= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(l0))
if 3<uint32(c6-aa){goto bL
}
goto bx
q:dh= *(*int32)(unsafe.Add(a,_consts[88]))
di= *_i32(a,uint32(dh+ab*176)+68)
dj=Fn11547(m,l1,di)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj!=0{goto b
}
dl= *_i32(a,uint32(l1))
dm=Fn14324(m,dl,h)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto b
k:D=ac
goto s
bz:bX=int64(*_u32(a,uint32(l)+20))
if uint64(h)<uint64(bX){goto bM
}
bN:D=0
goto s
bM:dc= *_i32(a,uint32(l)+16)
bj=dc+base.I32_wrap_i64(h)<<4
dd=int32(*_u8(a,uint32(bj)+8))
if dd!=0{ac=bj
goto k
}
goto bN
bO:ac=bi
goto k
r:bn= *_i32(a,uint32(C)+12)
if bn!= -1{bm=bn
goto bA
}
goto bO
bP:dr= *_i32(a,uint32(ae))
*_i32(a,uint32(l0))=ae+4
af=dr
goto bk
bi:dp= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(l0))
if 3<uint32(dp-ae){goto bP
}
goto bj
bm: *_i32(a,uint32(bo))=ah
goto bn
bo:bt= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bt+ah+1
bu=bt
goto bp
bq:base.MemoryCopy(m,bv,bu,s)
goto br
bs:Fn38023(m,d)
a=m.M
goto b
bQ:bZ= *_i64(a,uint32(aj))
*_i32(a,uint32(l0))=aj+8
aB=bZ
goto a4
a2:dG= *_i32(a,uint32(l0)+4)
aj= *_i32(a,uint32(l0))
if 7<uint32(dG-aj){goto bQ
}
goto a3
bR:dL= *_i32(a,uint32(ak))
*_i32(a,uint32(l0))=ak+4
by=dL
goto a7
a5:dJ= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(l0))
if 3<uint32(dJ-ak){goto bR
}
goto a6
a9: *_i32(a,uint32(bz))=am
goto ba
bb:bE= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bE+am+1
bF=bE
goto bc
bd:Fn13803(m,b+88)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ=1
*_u8(a,uint32(l0)+8)=uint8(dZ)
goto b
be:base.MemoryCopy(m,bG,bF,t)
goto bf
bg:bJ= *_i32(a,uint32(b)+88)
ea= *_i32(a,uint32(bJ)+16)
bK=0
eb=Fn13433(m,bJ,ea,bK,8925949,11,l1,1,b+72,bK)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto bh
bS:b0= *_i64(a,uint32(ao))
*_i32(a,uint32(l0))=ao+8
aC=b0
goto aY
aW:eg= *_i32(a,uint32(l0)+4)
ao= *_i32(a,uint32(l0))
if 7<uint32(eg-ao){goto bS
}
goto aX
bT:el= *_i32(a,uint32(ap))
*_i32(a,uint32(l0))=ap+4
aq=el
goto a1
aZ:ej= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(l0))
if 3<uint32(ej-ap){goto bT
}
goto a0
bU:b1= *_i64(a,uint32(ar))
*_i32(a,uint32(l0))=ar+8
aD=b1
goto aV
aT:ez= *_i32(a,uint32(l0)+4)
ar= *_i32(a,uint32(l0))
if 7<uint32(ez-ar){goto bU
}
goto aU
bV:b2= *_i64(a,uint32(as))
*_i32(a,uint32(l0))=as+8
aE=b2
goto aH
aF:eH= *_i32(a,uint32(l0)+4)
as= *_i32(a,uint32(l0))
if 7<uint32(eH-as){goto bV
}
goto aG
bW:eM= *_i32(a,uint32(at))
*_i32(a,uint32(l0))=at+4
v=eM
goto aK
aI:eK= *_i32(a,uint32(l0)+4)
at= *_i32(a,uint32(l0))
if 3<uint32(eK-at){goto bW
}
goto aJ
aL:bM=9136329
goto aM
aN:bO=9140525
goto aO
aP:eQ= *_i32(a,uint32(n)+100)
*_i32(a,uint32(n)+100)=eQ|1
goto aQ
aR: *_i32(a,uint32(au)+20)=g
goto aS
}
func Fn14536(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cc,cd,ce,aU,G,d,cf,aV,N,aW,cg,aX,aY,ch,ci,cj int32
var t,ck,cl,O,aZ,y,cm,a0,cn,co,cp,a1,a2,a3,P,a4 int32
var cq,b,j,k,z,a5,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA int32
var A,a6,Q,a7,R,a8,cB,a9,cC,S,ba,cD,T,bb,cE,cF int32
var cG,bc,cH,cI,bd,B,cJ,be,bf,cK,U,H,V,bg,bh,bi int32
var W,s,bj,I,cL,X,u,cM,cN,cO,Y,cP,cQ,Z,v,bk int32
var bl,aa,bm,cR,ab,bn,ac,ad,bo,cS,bp,ae,af,ag,bq,cT int32
var ah,br,ai,bs,cU,cV,bt,bu,bv,bw,aj,bx,cW,ak,cX,al int32
var by,cY,am,cZ,c0,an,bz,c1,ao,ap,bA,c2,aq,c3,ar,bB int32
var c4,as,c5,bC,c6,c7,at,bD,c8,au,c9,da,db,bE,J,av int32
var bF,dc,aw,dd,bG,de,df,bH,dg,ax,bI,dh,di,dj,dk,dl int32
var bJ,ay,dm,dn,do,dp,dq,dr,ds,q,f,dt,du,dv,dw,dx int32
var dy,dz,dA,bK,r,az,bL,dB,aA,dC,dD,dE,aB,bM,dF,aC int32
var dG,dH,aD,bN,dI,aE,bO,bP,dJ,bQ,dK,dL,aF,bR,dM,aG int32
var bS,bT,dN,dO,dP,aH,bU,dQ,aI,aJ,bV,dR,aK,dS,dT,dU int32
var aL,bW,dV,aM,dW,dX,dY,dZ,d0,d1,C,i,w,bX,d2,d3 int32
var K,d4,bY,aN,bZ,d5,b0,d6,d7,d8,d9,ea,eb,ec,ed,ee int32
var ef,c,x,b1,aO,eg,eh,aP,ei,ej,ek,aQ,D,el,b2,b3 int32
var em,o,p,b4,en,eo,aR,ep,eq,L,aS,b5,er,b6,es,et int32
var eu,ev,b7,ew,h,ex,b8,ey,e,g,b9,ez,aT,eA,ca,eB int32
var eC,eD,cb,eE,eF,eG,eH,eI,E,F,l,n,eJ,eK int32
cc=m.G0
cd=m.G4
if cc-cd<65536{goto ah
}
ce=m.G0
m.G0=ce-32
aU= *_i32(a,uint32(l1)+28)
G= *_i32(a,uint32(aU)+16)
if G&1!=0{goto o
}
d= *_i32(a,uint32(l0)+68)
cf= *_i32(a,uint32(aU))
if cf!=37{t=G
goto p
}
aV= *_i32(a,uint32(l1))
if aV==0{t=G
goto p
}
N=aV
ai:aW= *_i32(a,uint32(N)+28)
if aW!=0{goto aj
}
ak:aX= *_i32(a,uint32(N))
if aX!=0{N=aX
goto ai
}
t=G
p:if t&2048!=0{goto al
}
O=0
am:if t&131072==0{goto an
}
a1=t
ao:a2=1
if uint32(l2)<=uint32(a2){goto ap
}
a3=l2
aq:if a1&1040==16{goto ar
}
P=0
as:a4=Fn14735(m,l0,P)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if a4==0{aT=0
goto t
}
b=a4
j=P
k=1
at:z= *_i32(a,uint32(b)+28)
a5= *_i32(a,uint32(b)+44)
if a5==6{goto au
}
if z==0{goto e
}
av:A= *_i32(a,uint32(z))
switch A-46{case 0,2:goto aw
case 1:goto u
default:}
if A!=16{goto u
}
aw:if b==0{goto ax
}
a6= *_i32(a,uint32(b)+44)
if a6==5{goto ay
}
Q=base.B2i32(a6==7)
v:if Q==0{b8=b
goto az
}
h=b
c:Fn14607(m,l0,l1,h,565,0)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
b8=h
az:Fn14716(m,l0,b8)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
e=j
g=k
b:b9=Fn14735(m,l0,e)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if b9!=0{b=b9
j=e
k=g
goto at
}
aT=0
t:eA= *_i32(a,uint32(l1)+28)
ca= *_i32(a,uint32(eA)+16)
if ca&32768!=0{goto aA
}
Fn14607(m,l0,l1,aT,602,0)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC= *_i32(a,uint32(l1)+28)
eD= *_i32(a,uint32(eC)+16)
cb=eD
aB:if cb&2048==0{l=l0
n=l1
goto d
}
eE= *_i32(a,uint32(d)+112)
eF= *_i32(a,uint32(d)+116)
if uint32(eE)<=uint32(eF){E=l0
F=l1
goto j
}
aC:Fn14476(m,l0,0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH= *_i32(a,uint32(d)+112)
eI= *_i32(a,uint32(d)+116)
if uint32(eI)<uint32(eH){goto aC
}
E=l0
F=l1
j: *_i32(a,uint32(d)+116)=O
l=E
n=F
d:Fn14541(m,l,n)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
o:eK=m.G0
m.G0=eK+32
return
ah:base.Wasm_trap_unreachable()
for{}
aD:aY=0
Fn14607(m,l0,l1,aY,579,aY)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(l1)+28)
cj= *_i32(a,uint32(ci)+16)
t=cj
goto p
aj:cg= *_i32(a,uint32(aW))
if cg==37{goto aD
}
goto ak
a:return
al:ck= *_i32(a,uint32(d)+116)
cl= *_i32(a,uint32(d)+112)
*_i32(a,uint32(d)+116)=cl
O=ck
goto am
an:aZ=0
y= *_i32(a,uint32(l0)+68)
cm= *_i32(a,uint32(y)+112)
a0= *_i32(a,uint32(y)+116)
if aZ<cm-a0{goto aE
}
aF:co= *_i32(a,uint32(l1)+28)
cp= *_i32(a,uint32(co)+16)
a1=cp
goto ao
aE: *_i32(a,uint32(y)+96)=aZ
cn= *_i32(a,uint32(y)+104)
*_i32(a,uint32(y)+100)=cn+a0<<4
goto aF
ap:a3=a2
goto aq
ar:P=a3
goto as
w:b7= *_i32(a,uint32(l0)+68)
ew= *_i32(a,uint32(b7)+32)
*_i32(a,uint32(b7)+32)=ew& -293
e=V
g=H
goto b
x:switch bh+ -64{case 0,11:goto w
default:e=V
g=H
goto b
}
g:if c==0{goto aG
}
b1= *_i32(a,uint32(c)+44)
if b1==5{goto aH
}
aO=base.B2i32(b1==7)
y:if aO!=0{goto aI
}
eu= *_i32(a,uint32(c)+44)
if eu!=6{h=c
goto c
}
Fn14476(m,l0,c)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
h=c
goto c
q:w=0
bX= *_i32(a,uint32(i)+28)
if bX==w{c=i
x=w
goto g
}
d2= *_i32(a,uint32(bX))
if d2!=1{c=i
x=w
goto g
}
d3= *_i32(a,uint32(i)+60)
if d3!=0{c=i
x=w
goto g
}
K= *_i32(a,uint32(l1)+28)
if K!=0{goto aJ
}
aK:bY= *_i32(a,uint32(l1))
if bY==0{c=i
x=w
goto g
}
aN=bY
aL:bZ= *_i32(a,uint32(aN)+28)
if bZ!=0{goto aM
}
aN:b0= *_i32(a,uint32(aN))
if b0!=0{aN=b0
goto aL
}
c=i
x=w
goto g
k:if C!=0{i=C
goto q
}
c=0
x=1
goto g
aO:d1= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(d1)+12)=1
aT=b
goto t
e:if b==0{goto aP
}
cG= *_i32(a,uint32(b)+44)
bc=base.B2i32(cG==4)
aQ:if bc!=0{goto aR
}
W= *_i32(a,uint32(b)+44)
if 13<uint32(W){goto l
}
if int32(1)<<(uint(W)%32)&7948==0{goto aS
}
*_i32(a,uint32(b))=l1
X= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=X
if X==0{goto z
}
*_i32(a,uint32(X)+8)=b
A: *_i32(a,uint32(l1)+16)=b
aT:v=1
i:if v!=0{e=j
g=k
goto b
}
bk= *_i32(a,uint32(b)+28)
if bk==0{h=b
goto c
}
bl= *_i32(a,uint32(bk))
if bl!=7{goto aU
}
bo= *_i32(a,uint32(l1)+28)
if bo==0{h=b
goto c
}
cS= *_i32(a,uint32(bo))
if cS!=64{h=b
goto c
}
if b==0{goto aV
}
bp= *_i32(a,uint32(b)+44)
if bp==5{goto aW
}
ae=base.B2i32(bp==7)
B:if ae==0{h=b
goto c
}
*_i32(a,uint32(b))=l1
af= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=af
if af==0{goto C
}
*_i32(a,uint32(af)+8)=b
*_i32(a,uint32(l1)+16)=b
e=j
g=k
goto b
au:if z==0{h=b
goto c
}
cr= *_i32(a,uint32(l1)+28)
if cr!=z{goto aX
}
aY:Fn14716(m,l0,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(l1)+28)
cv=int32(*_u8(a,uint32(cu)+17))
if cv&8!=0{goto aZ
}
a0: *_i32(a,uint32(l1)+56)=1
l=l0
n=l1
goto d
aX:cs= *_i32(a,uint32(l1)+24)
if cs!=z{goto av
}
goto aY
aZ:cw= *_i32(a,uint32(d)+112)
cx= *_i32(a,uint32(d)+116)
if uint32(cx)<uint32(cw){goto D
}
a1: *_i32(a,uint32(d)+116)=O
goto a0
D:Fn14476(m,l0,0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(d)+112)
cA= *_i32(a,uint32(d)+116)
if uint32(cA)<uint32(cz){goto D
}
goto a1
u:if a5!=6{goto e
}
if A!=80{goto a2
}
*_i32(a,uint32(b)+60)=1
*_i32(a,uint32(b)+44)=7
goto e
ax:Q=0
goto v
ay:Q=1
goto v
a3:a7= *_i32(a,uint32(l1))
if a7!=0{goto a4
}
a5:cC= *_i32(a,uint32(d)+24)
if cC==0{goto e
}
S=0
if b==S{T=S
goto E
}
ba= *_i32(a,uint32(b)+28)
if ba==0{T=S
goto E
}
cD= *_i32(a,uint32(ba)+16)
T=base.B2i32(cD&128!=0)
E:if T==0{goto a6
}
a7:cF= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(cF)+12)=1
l=l0
n=l1
goto d
a2:if A!=17{goto a3
}
*_i32(a,uint32(b)+44)=5
goto e
a4:R=a7
a8:a8= *_i32(a,uint32(R)+28)
if a8!=0{goto a9
}
ba:a9= *_i32(a,uint32(R))
if a9!=0{R=a9
goto a8
}
goto a5
a9:cB= *_i32(a,uint32(a8))
if cB==A{goto aO
}
goto ba
a6:bb= *_i32(a,uint32(b)+28)
if bb==0{goto e
}
cE= *_i32(a,uint32(bb))
if cE!=107{goto e
}
goto a7
aP:bc=0
goto aQ
aR:if k==0{goto F
}
cH= *_i32(a,uint32(l1)+28)
cI=int32(*_u8(a,uint32(cH)+18))
if cI&2!=0{goto F
}
bd=0
B= *_i32(a,uint32(l0)+68)
cJ= *_i32(a,uint32(B)+112)
be= *_i32(a,uint32(B)+116)
bf=cJ-be
if bd<bf{goto bb
}
bc:if 0<bf{e=j
g=bd
goto b
}
F: *_i32(a,uint32(b))=l1
U= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=U
if U!=0{goto bd
}
*_i32(a,uint32(l1)+12)=b
be: *_i32(a,uint32(l1)+16)=b
H=0
V=1
bg= *_i32(a,uint32(l1)+28)
if bg==H{e=V
g=H
goto b
}
bh= *_i32(a,uint32(bg))
bi=bh-15
if 22<uint32(bi){goto x
}
if int32(1)<<(uint(bi)%32)&4194307==0{goto x
}
goto w
bb: *_i32(a,uint32(B)+96)=b
cK= *_i32(a,uint32(B)+104)
*_i32(a,uint32(B)+100)=cK+be<<4
goto bc
bd: *_i32(a,uint32(U)+8)=b
goto be
G: *_i32(a,uint32(b))=s
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=I
*_i32(a,uint32(s)+12)=b
goto aT
bf: *_i32(a,uint32(s)+16)=b
goto G
z: *_i32(a,uint32(l1)+12)=b
goto A
l:u=0
cM= *_i32(a,uint32(b)+28)
if cM==u{v=u
goto i
}
cN=Fn14580(m,b)
a=m.M
if cN==0{v=u
goto i
}
cO=Fn14583(m,b)
a=m.M
if cO==0{v=u
goto i
}
Y= *_i32(a,uint32(b)+28)
if Y!=0{goto bg
}
bh:cQ=int32(*_u8(a,uint32(Y)+9))
if cQ&224==0{v=u
goto i
}
*_i32(a,uint32(b))=l1
Z= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=Z
if Z==0{goto z
}
*_i32(a,uint32(Z)+8)=b
goto A
aS:if W!=13{goto l
}
s=l1
bi:if s==0{goto l
}
bj= *_i32(a,uint32(s))
if bj!=0{s=bj
goto bi
}
I= *_i32(a,uint32(s)+12)
if I==0{goto bf
}
cL= *_i32(a,uint32(I)+44)
if cL==13{goto l
}
*_i32(a,uint32(I)+4)=b
goto G
bg:cP= *_i32(a,uint32(Y))
if cP!=0{v=u
goto i
}
goto bh
bj:ag=0
if b==ag{ah=ag
goto H
}
bq= *_i32(a,uint32(b)+28)
if bq==0{ah=ag
goto H
}
cT= *_i32(a,uint32(bq)+16)
ah=base.B2i32(cT&16!=0)
H:if ah!=0{i=b
goto q
}
if b==0{goto bk
}
br= *_i32(a,uint32(b)+44)
if br==5{goto bl
}
ai=base.B2i32(br==7)
I:if ai==0{goto bm
}
bt= *_i32(a,uint32(l1)+28)
if bt==0{goto m
}
bu= *_i32(a,uint32(bt))
switch bu-109{case 0,3:goto bn
case 1,2:goto m
default:}
if bu!=61{goto m
}
bv= *_i32(a,uint32(b)+28)
if bv==0{goto m
}
bw= *_i32(a,uint32(bv))
if uint32(bw-78)<2{h=b
goto c
}
if uint32(bw-38)<=1{h=b
goto c
}
m:aj=0
if b==aj{ak=aj
goto J
}
bx= *_i32(a,uint32(b)+28)
if bx==0{ak=aj
goto J
}
cW= *_i32(a,uint32(bx)+16)
ak=base.B2i32(cW&8!=0)
J:if ak==0{goto bo
}
cX= *_i32(a,uint32(d)+20)
if cX==0{i=b
goto q
}
al=0
if l1==al{am=al
goto K
}
by= *_i32(a,uint32(l1)+28)
if by==0{am=al
goto K
}
cY= *_i32(a,uint32(by)+16)
am=base.B2i32(cY&32768!=0)
K:if am==0{goto bp
}
bq:c0= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(c0)+12)=1
an=0
if l1==an{ao=an
goto L
}
bz= *_i32(a,uint32(l1)+28)
if bz==0{ao=an
goto L
}
c1= *_i32(a,uint32(bz)+16)
ao=base.B2i32(c1&2048!=0)
L:if ao!=0{E=l0
F=l1
goto j
}
l=l0
n=l1
goto d
C: *_i32(a,uint32(l1)+12)=b
*_i32(a,uint32(l1)+16)=b
e=j
g=k
goto b
aU:if bl!=81{goto bj
}
aa=0
if l1==aa{ab=aa
goto M
}
bm= *_i32(a,uint32(l1)+28)
if bm==0{ab=aa
goto M
}
cR= *_i32(a,uint32(bm)+16)
ab=base.B2i32(cR&4096!=0)
M:if ab==0{h=b
goto c
}
if b==0{goto br
}
bn= *_i32(a,uint32(b)+44)
if bn==5{goto bs
}
ac=base.B2i32(bn==7)
N:if ac==0{h=b
goto c
}
*_i32(a,uint32(b))=l1
ad= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=ad
if ad==0{goto C
}
*_i32(a,uint32(ad)+8)=b
*_i32(a,uint32(l1)+16)=b
e=j
g=k
goto b
br:ac=0
goto N
bs:ac=1
goto N
aV:ae=0
goto B
aW:ae=1
goto B
bk:ai=0
goto I
bl:ai=1
goto I
bm:bs= *_i32(a,uint32(b)+28)
if bs==0{h=b
goto c
}
cU= *_i32(a,uint32(bs))
if cU!=37{h=b
goto c
}
cV= *_i32(a,uint32(l0)+uint32(_consts[99]))
*_i32(a,uint32(l0)+uint32(_consts[99]))=cV|1
h=b
goto c
bo:bG= *_i32(a,uint32(b)+28)
de=int32(*_u8(a,uint32(bG)+16))
if de&4!=0{goto bt
}
bH= *_i32(a,uint32(l1)+28)
if bH==0{goto h
}
dg= *_i32(a,uint32(bH))
if dg!=37{goto h
}
ax= *_i32(a,uint32(l1))
if ax==0{goto h
}
bI= *_i32(a,uint32(ax)+28)
if bI==0{goto h
}
dh= *_i32(a,uint32(bI))
if dh!=109{goto h
}
di= *_i32(a,uint32(ax)+60)
if di==0{goto h
}
dj= *_i32(a,uint32(bG))
switch dj-109{case 0:h=b
goto c
default:case 3:goto bu
}
h:az=0
if l1==az{aA=az
goto O
}
bL= *_i32(a,uint32(l1)+28)
if bL==0{aA=az
goto O
}
dB= *_i32(a,uint32(bL)+16)
aA=base.B2i32(dB&32768!=0)
O:if aA!=0{goto P
}
dC= *_i32(a,uint32(l1)+60)
if dC!=0{goto P
}
Fn14607(m,l0,l1,b,601,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
P:dE= *_i32(a,uint32(l0)+308)
if dE!=0{goto Q
}
aB=0
if l1==aB{aC=aB
goto R
}
bM= *_i32(a,uint32(l1)+28)
if bM==0{aC=aB
goto R
}
dF= *_i32(a,uint32(bM)+16)
aC=base.B2i32(dF&32768!=0)
R:if aC==0{goto Q
}
Fn14607(m,l0,l1,b,603,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Q:dH= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(dH)+12)=1
aD=0
if b==aD{aE=aD
goto S
}
bN= *_i32(a,uint32(b)+28)
if bN==0{aE=aD
goto S
}
dI= *_i32(a,uint32(bN)+16)
aE=base.B2i32(dI&32!=0)
S:if aE!=0{goto bv
}
aF=0
if b==aF{aG=aF
goto T
}
bR= *_i32(a,uint32(b)+28)
if bR==0{aG=aF
goto T
}
dM= *_i32(a,uint32(bR)+16)
aG=base.B2i32(dM&64!=0)
T:if aG!=0{goto bw
}
aH=0
if b==aH{aI=aH
goto U
}
bU= *_i32(a,uint32(b)+28)
if bU==0{aI=aH
goto U
}
dQ= *_i32(a,uint32(bU)+16)
aI=base.B2i32(dQ&128!=0)
U:if aI==0{goto bx
}
by:dS= *_i32(a,uint32(d)+24)
if dS!=0{goto o
}
dT=Fn14731(m,l0,107)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
C=dT
goto k
bn:ap=0
if b==ap{aq=ap
goto V
}
bA= *_i32(a,uint32(b)+28)
if bA==0{aq=ap
goto V
}
c2= *_i32(a,uint32(bA)+16)
aq=base.B2i32(c2&4!=0)
V:if aq!=0{goto bz
}
ar=0
if b==ar{as=ar
goto W
}
bB= *_i32(a,uint32(b)+28)
if bB==0{as=ar
goto W
}
c4= *_i32(a,uint32(bB)+16)
as=base.B2i32(c4&32!=0)
W:if as!=0{goto bA
}
at=0
if b==at{au=at
goto X
}
bD= *_i32(a,uint32(b)+28)
if bD==0{au=at
goto X
}
c8= *_i32(a,uint32(bD)+16)
au=base.B2i32(c8&64!=0)
X:if au==0{J=b
goto bB
}
c9= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(c9)+12)=1
da=Fn14731(m,l0,31)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
bE=da
bC: *_i32(a,uint32(d)+20)=1
J=bE
bB:av=0
if J==av{aw=av
goto Y
}
bF= *_i32(a,uint32(J)+28)
if bF==0{aw=av
goto Y
}
dc= *_i32(a,uint32(bF)+16)
aw=base.B2i32(dc&8!=0)
Y:if aw!=0{C=J
goto k
}
dd= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(dd)+12)=1
l=l0
n=l1
goto d
bp:Fn14607(m,l0,l1,b,601,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto bq
bz:Fn14538(m,l0,l1,b)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
e=j
g=k
goto b
bA:c5= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(c5)+12)=1
bC=Fn14731(m,l0,118)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn14539(m,l0,bC)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
bE=bC
goto bC
bt:Fn14538(m,l0,l1,b)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
e=j
g=k
goto b
bu:Fn14607(m,l0,l1,b,565,0)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
bJ= *_i32(a,uint32(l0)+uint32(_consts[100]))
ay= *_i32(a,uint32(l1))
dm= *_i32(a,uint32(ay)+32)
dn= *_i32(a,uint32(bJ))
do= *_i32(a,uint32(dn)+8)
m.T0[do].(func(*base.Module,int32,int32))(m,bJ,dm)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(l0)+uint32(_consts[100]))
dr=Fn14437(m,dq,8828291)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(ay)+32)=dr
q=112
f=27832384
bD:dt= *_i32(a,uint32(f-96))
if dt==q{goto bE
}
du= *_i32(a,uint32(f+-64))
if du==q{goto bF
}
dv= *_i32(a,uint32(f-32))
if dv==q{goto bG
}
dw= *_i32(a,uint32(f))
if dw==q{bK=f
goto Z
}
dx= *_i32(a,uint32(f+32))
if dx==q{goto bH
}
dy= *_i32(a,uint32(f- -64))
if dy==q{goto bI
}
dz= *_i32(a,uint32(f+96))
if dz==q{goto bJ
}
dA= *_i32(a,uint32(f+128))
if dA==q{goto bK
}
if uint32(f+160)<27837152{f=f+256
goto bD
}
r=0
f: *_i32(a,uint32(ay)+28)=r
e=j
g=k
goto b
Z:r=bK
goto f
bE:bK=f-96
goto Z
bF:r=f+ -64
goto f
bG:r=f-32
goto f
bH:r=f+32
goto f
bI:r=f- -64
goto f
bJ:r=f+96
goto f
bK:r=f+128
goto f
bv:bO= *_i32(a,uint32(l1))
if bO==0{goto aa
}
bP= *_i32(a,uint32(bO)+28)
if bP==0{goto aa
}
dJ= *_i32(a,uint32(bP)+20)
if dJ==10136{l=l0
n=l1
goto d
}
aa:bQ=Fn14731(m,l0,118)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn14539(m,l0,bQ)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
C=bQ
goto k
bw:bS= *_i32(a,uint32(l1))
if bS==0{goto ab
}
bT= *_i32(a,uint32(bS)+28)
if bT==0{goto ab
}
dN= *_i32(a,uint32(bT))
if dN==31{l=l0
n=l1
goto d
}
ab:dO=Fn14731(m,l0,31)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
C=dO
goto k
bL:aL=0
if l1==aL{aM=aL
goto ac
}
bW= *_i32(a,uint32(l1)+28)
if bW==0{aM=aL
goto ac
}
dV= *_i32(a,uint32(bW)+16)
aM=base.B2i32(dV&2048!=0)
ac:if aM==0{l=l0
n=l1
goto d
}
dW= *_i32(a,uint32(d)+112)
dX= *_i32(a,uint32(d)+116)
if uint32(dW)<=uint32(dX){E=l0
F=l1
goto j
}
bM:Fn14476(m,l0,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(d)+112)
d0= *_i32(a,uint32(d)+116)
if uint32(d0)<uint32(dZ){goto bM
}
E=l0
F=l1
goto j
bx:aJ=0
if b==aJ{aK=aJ
goto ad
}
bV= *_i32(a,uint32(b)+28)
if bV==0{aK=aJ
goto ad
}
dR= *_i32(a,uint32(bV)+16)
aK=base.B2i32(dR&512!=0)
ad:if aK==0{goto bL
}
goto by
ae:d6= *_i32(a,uint32(i)+44)
if d6==6{goto r
}
d7= *_i32(a,uint32(i)+20)
if d7!=0{goto r
}
d8= *_i32(a,uint32(l0)+108)
if d8==0{goto r
}
*_i32(a,uint32(i)+44)=6
Fn14607(m,l0,l1,i,562,0)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ea)+12)=1
e=j
g=k
goto b
aJ:d4= *_i32(a,uint32(K))
if d4==1{goto ae
}
goto aK
aM:d5= *_i32(a,uint32(bZ))
if d5==1{goto ae
}
goto aN
r:if K==0{goto af
}
eb= *_i32(a,uint32(K))
if eb!=1{goto af
}
Fn14607(m,l0,l1,i,601,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ed)+12)=1
bN:if j&2==0{l=l0
n=l1
goto d
}
goto o
af:Fn14607(m,l0,l1,i,565,0)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
Fn14716(m,l0,i)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto bN
aG:aO=0
goto y
aH:aO=1
goto y
aI:eg= *_i32(a,uint32(c)+28)
eh=int32(*_u8(a,uint32(eg)+16))
if eh&16==0{goto bO
}
if k==0{goto bP
}
aP=1
ei= *_i32(a,uint32(c)+60)
if ei!=0{goto bQ
}
ej= *_i32(a,uint32(l1)+28)
ek=int32(*_u8(a,uint32(ej)+18))
if ek&2!=0{goto bR
}
aQ=0
D= *_i32(a,uint32(l0)+68)
el= *_i32(a,uint32(D)+112)
b2= *_i32(a,uint32(D)+116)
b3=el-b2
if aQ<b3{goto bS
}
bT:if 0<b3{e=j
g=aQ
goto b
}
o=aP
p=aQ
n:if x!=0{goto s
}
b4= *_i32(a,uint32(c)+28)
if b4==0{goto s
}
en= *_i32(a,uint32(b4))
if en!=17{goto s
}
Fn14541(m,l0,l1)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
s: *_i32(a,uint32(c))=l1
aR= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(c)+4)=aR
if aR!=0{goto bU
}
*_i32(a,uint32(l1)+12)=c
bV: *_i32(a,uint32(l1)+16)=c
ep= *_i32(a,uint32(c)+60)
if ep!=0{goto bW
}
bX:L= *_i32(a,uint32(c)+28)
if L==0{goto bY
}
aS= *_i32(a,uint32(l0)+68)
b5= *_i32(a,uint32(L)+16)
if b5&1!=0{goto bZ
}
if b5&16!=0{goto ag
}
*_i32(a,uint32(aS)+16)=0
ag:b6= *_i32(a,uint32(L)+20)
if b6==0{goto b0
}
es= *_i32(a,uint32(c)+44)
if es==7{goto b1
}
*_i32(a,uint32(aS)+72)=c
m.T0[b6].(func(*base.Module,int32,int32,int32))(m,l0,c,0)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
e=o
g=p
goto b
bO:o=0
p=1
goto n
bP:o=1
p=0
goto n
bQ:o=aP
p=1
goto n
bR:o=aP
p=0
goto n
bS: *_i32(a,uint32(D)+96)=c
em= *_i32(a,uint32(D)+104)
*_i32(a,uint32(D)+100)=em+b2<<4
goto bT
bU: *_i32(a,uint32(aR)+8)=c
goto bV
bW:Fn14607(m,l0,l1,c,583,0)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
goto bX
bY:e=o
g=p
goto b
bZ: *_i32(a,uint32(aS)+8)=0
er= *_i32(a,uint32(L)+20)
if er!=0{goto ag
}
e=o
g=p
goto b
b0:e=o
g=p
goto b
b1:e=o
g=p
goto b
aA:cb=ca
goto aB
}
func Fn14878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cM,q,i,d,cN,as,cO,r,cP,aV,cQ,cR,aW,aX,aY,aZ int32
var at,S,T,cS,U,E,V,a0,a1,a2,a3,au,a4,cT,a5,a6 int32
var av,a7,a8,cU,cV,aw,ax,s,a9,ba,bb,bc,bd,be,ay,cW int32
var W,bf,bg,bh,X,az,aA,cX,cY,F,bi,bj,bk,aB,bl,cZ int32
var bm,bn,aC,bo,bp,bq,c0,G,br,bs,bt,c1,aD,bu,e,aE int32
var bv,f,j,c2,bw,b,k,Y,Z,c3,bx,aa,aF,c4,by,c5 int32
var bz,c6,bA,c7,bB,c8,bC,c9,bD,bE,bF,bG,bH,H,ab,bI int32
var bJ,bK,ac,I,J,K,g,bL,bM,bN,aG,bO,bP,bQ,bR,aH int32
var t,aI,aJ,bS,da,db,bT,bU,ad,bV,aK,bW,bX,bY,u,L int32
var dc,dd,bZ,v,aL,de,df,b0,w,ae,b1,x,h,l,dg,b2 int32
var c,n,af,ag,dh,b3,ah,aM,di,b4,dj,b5,dk,b6,dl,b7 int32
var dm,b8,dn,b9,ca,ai,aN,cb,do,cc,N,aO,cd,ce,cf,aj int32
var aP,ak,o,dp,aQ,cg,al,ch,aR,dq,O,ci,am,cj,ck,cl int32
var y,cm,cn,co,cp,cq,P,z,dr,ds,cr,aS,A,dt,du,cs int32
var p,an,ct,cu,cv,cw,cx,B,cy,cz,cA,cB,cC,Q,C,dv int32
var dw,cD,aT,D,dx,dy,cE,aU,cF,ao,ap,cG,R,cH int32
var dz,cI,cJ,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,aq,cK int64
var ar,cL int64
cM=m.G0
q=cM-256
m.G0=q
i= *_i32(a,uint32(l0)+4)
d=l1-i
cN= *_i32(a,uint32(l0)+184)
as= *_i32(a,uint32(l0)+16)
cO= *_i32(a,uint32(l0)+24)
dz= *_i64(a,uint32(l1))
cI=dz* -3523014627271114752
r= *_i32(a,uint32(l0)+180)
cP= *_i32(a,uint32(r)+36)
aV=base.I32_wrap_i64(int64(uint64(cI)>>(uint(base.I64_extend_i32_u(56-cP))%64)))
cQ= *_i32(a,uint32(r)+40)
cR= *_i32(a,uint32(r)+92)
aW= *_i32(a,uint32(l0)+12)
aX=5
aY= *_i32(a,uint32(l0)+196)
if uint32(aX)<=uint32(aY){goto p
}
aZ=aY
q:cJ= *_i64(a,uint32(l0)+80)
at= *_i32(a,uint32(l0)+36)
S= *_i32(a,uint32(l0)+40)
T= *_i32(a,uint32(l0)+92)
cS= *_i32(a,uint32(l0)+220)
if cS==0{goto r
}
*_i32(a,uint32(l0)+28)=d
G=base.I32_wrap_i64(int64(uint64(cI^cJ)>>(uint(base.I64_extend_i32_u(56-at))%64)))
s:br=536870880
bs=int32(uint32(aV)>>3)&br
bt=int32(1)<<(uint(aZ)%32)
c1= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=c1+G
aD=3
bu=int32(uint32(G)>>(uint(aD)%32))&br
e=S+bu
aE=int32(*_u8(a,uint32(e)))
bv=T+bu<<2
f=16843009
j=G&255*f
c2= *_i32(a,uint32(e)+28)
bw=j^c2
b= -2139062144
k=2113665
Y=24
Z=240
c3= *_i32(a,uint32(e)+24)
bx=c3^j
aa=28
aF=8
c4= *_i32(a,uint32(e)+20)
by=c4^j
c5= *_i32(a,uint32(e)+16)
bz=c5^j
c6= *_i32(a,uint32(e)+12)
bA=c6^j
c7= *_i32(a,uint32(e)+8)
bB=c7^j
c8= *_i32(a,uint32(e)+4)
bC=c8^j
c9= *_i32(a,uint32(e))
bD=c9^j
bE=(((int32(uint32((bw|b-f|bw)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bx|b-f|bx)&b*k)>>(uint(aa)%32)))<<(uint(aF)%32)|int32(uint32((by|b-f|by)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bz|b-f|bz)&b*k)>>(uint(aa)%32)))<<(uint(aF)%32)|int32(uint32((bA|b-f|bA)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bB|b-f|bB)&b*k)>>(uint(aa)%32)))<<(uint(aF)%32)|int32(uint32((bC|b-f|bC)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bD|b-f|bD)&b*k)>>(uint(aa)%32))
if bE== -1{goto t
}
bF=int32(1)<<(uint(cN)%32)
if uint32(bF)<uint32(d-as){goto u
}
bG=as
v:if cO!=0{goto w
}
bH=bG
x:H=0
ab=bt
aq=base.I64_extend_i32_u(base.I32_rotr(bE^-1,aE))
y:bI=(base.I32_wrap_i64(base.I64_ctz(aq))+aE)&31
if bI!=0{goto z
}
ac=H
I=ab
A:cK=(aq-1)&aq
if cK==0{J=ac
K=I
goto b
}
if I!=0{H=ac
ab=I
aq=cK
goto y
}
J=ac
K=I
b:g=bs+cQ
bL=31
bM=(aE-1)&bL
if bM!=0{goto B
}
bN=bL
C:aG=bN+bM
*_u8(a,uint32(e))=uint8(aG)
*_u8(a,uint32(aG+e))=uint8(G)
bO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bO+1
*_i32(a,uint32(bv+aG<<2))=bO
if J==0{x=aD
goto d
}
bP=4
bQ=3
bR=l2-bQ
aH=0
t=aD
D:aI= *_i32(a,uint32(q+aH<<2))
aJ=i+aI
bS=3
da= *_i32(a,uint32(aJ+t-bS))
db= *_i32(a,uint32(l1+t-bS))
if da!=db{ae=t
goto e
}
if uint32(bR)<=uint32(l1){goto E
}
bT= *_i32(a,uint32(aJ))
bU= *_i32(a,uint32(l1))
if bT==bU{goto F
}
w=int32(uint32(base.I32_ctz(bU^bT))>>3)
f:if uint32(w)<=uint32(t){ae=t
goto e
}
*_i32(a,uint32(l3))=d+bQ-aI
if l1+w==l2{x=w
goto d
}
ae=w
e:b1=aH+1
if b1!=J{aH=b1
t=ae
goto D
}
x=ae
d:h=16843009
l=aV&255*h
dg= *_i32(a,uint32(g)+28)
b2=l^dg
c= -2139062144
n=2113665
af=24
ag=240
dh= *_i32(a,uint32(g)+24)
b3=dh^l
ah=28
aM=8
di= *_i32(a,uint32(g)+20)
b4=di^l
dj= *_i32(a,uint32(g)+16)
b5=dj^l
dk= *_i32(a,uint32(g)+12)
b6=dk^l
dl= *_i32(a,uint32(g)+8)
b7=dl^l
dm= *_i32(a,uint32(g)+4)
b8=dm^l
dn= *_i32(a,uint32(g))
b9=dn^l
ca=(((int32(uint32((b2|c-h|b2)&c*n)>>(uint(af)%32))&ag|int32(uint32((b3|c-h|b3)&c*n)>>(uint(ah)%32)))<<(uint(aM)%32)|int32(uint32((b4|c-h|b4)&c*n)>>(uint(af)%32))&ag|int32(uint32((b5|c-h|b5)&c*n)>>(uint(ah)%32)))<<(uint(aM)%32)|int32(uint32((b6|c-h|b6)&c*n)>>(uint(af)%32))&ag|int32(uint32((b7|c-h|b7)&c*n)>>(uint(ah)%32)))<<(uint(aM)%32)|int32(uint32((b8|c-h|b8)&c*n)>>(uint(af)%32))&ag|int32(uint32((b9|c-h|b9)&c*n)>>(uint(ah)%32))
if ca== -1{R=x
goto a
}
if K==0{R=x
goto a
}
ai=i+aW
aN= *_i32(a,uint32(r))
cb= *_i32(a,uint32(r)+4)
do= *_i32(a,uint32(r)+12)
cc=int32(*_u8(a,uint32(g)))
N=0
aO=K
ar=base.I64_extend_i32_u(base.I32_rotr(ca^-1,cc))
G:cd=(base.I32_wrap_i64(base.I64_ctz(ar))+cc)&31
if cd!=0{goto H
}
aj=N
aP=aO
I:cL=(ar-1)&ar
if cL==0{ak=aj
goto g
}
if aP!=0{N=aj
aO=aP
ar=cL
goto G
}
ak=aj
g:if ak==0{R=x
goto a
}
o=l1+4
dp= *_i32(a,uint32(l1))
aQ=q
cg=ak
al=x
J:ch= *_i32(a,uint32(aQ))
aR=cb+ch
dq= *_i32(a,uint32(aR))
if dq!=dp{ap=al
goto h
}
O=aR+4
ci=o+(aN-O)
if uint32(ci)<uint32(l2){goto K
}
am=l2
L:cj=am-3
if uint32(o)<uint32(cj){goto M
}
P=O
z=o
N:if uint32(am-1)<=uint32(z){aS=P
A=z
goto i
}
dr=int32(*_u16(a,uint32(P)))
ds=int32(*_u16(a,uint32(z)))
if dr!=ds{aS=P
A=z
goto i
}
cr=2
aS=P+cr
A=z+cr
i:if uint32(A)<uint32(am){goto O
}
cs=A
P:p=cs-o
j:if aN==p+O{goto Q
}
cF=p
R:ao=cF+4
if uint32(ao)<=uint32(al){ap=al
goto h
}
*_i32(a,uint32(l3))=aN+d+3-(ch+(cb+aW))
if l1+ao==l2{R=ao
goto a
}
ap=ao
h:cG=cg-1
if cG!=0{aQ=aQ+4
cg=cG
al=ap
goto J
}
R=ap
a:m.G0=q+256
return R
p:aZ=aX
goto q
r:U=l0+44
E= *_i32(a,uint32(l0)+28)
if uint32(d-E)<385{goto S
}
if uint32(E)<=4294967199{goto T
}
aw=S
ax=T
U:s=d-32
a9=8
ba=1
bb=l1+ba
bc=s+i
bd=bb-bc+ba
if uint32(a9)<=uint32(bd){goto V
}
be=bd
W:if uint32(bc)<=uint32(bb){goto X
}
ay=0
Y:if uint32(s+ay)<=uint32(s){X=s
az=aw
aA=ax
goto k
}
cW= *_i32(a,uint32(l0)+36)
dD= *_i64(a,uint32(l0)+80)
W=s
bf=ay
Z:dE= *_i64(a,uint32(W+i))
dF=int64(uint64(dE*-3523014627271114752^dD)>>(uint(base.I64_extend_i32_u(56-cW))%64))
*_u32(a,uint32(U+W&7<<2))=uint32(dF)
bg=1
bh=bf-bg
if bh!=0{W=W+bg
bf=bh
goto Z
}
X=s
az=aw
aA=ax
k:if uint32(X)<uint32(d){goto aa
}
ab: *_i32(a,uint32(l0)+28)=d
bq=U+d&7<<2
c0= *_i32(a,uint32(bq))
dJ= *_i64(a,uint32(d+i)+8)
dK=int64(uint64(dJ*-3523014627271114752^cJ)>>(uint(base.I64_extend_i32_u(56-at))%64))
*_u32(a,uint32(bq))=uint32(dK)
G=c0
goto s
S:X=E
az=S
aA=T
goto k
T:V=0
ac:a0=E+V
a1=U+a0&7<<2
a2= *_i32(a,uint32(a1))
dA= *_i64(a,uint32(l0)+80)
dB= *_i64(a,uint32(V+(E+i+8)))
dC=int64(uint64(dA^dB*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-at))%64))
*_u32(a,uint32(a1))=uint32(dC)
a3=int32(uint32(a2)>>3)&536870880
au=S+a3
a4=31
cT=int32(*_u8(a,uint32(au)))
a5=(cT-1)&a4
if a5!=0{goto ad
}
a6=a4
ae:av=a6+a5
*_u8(a,uint32(au))=uint8(av)
*_u8(a,uint32(av+au))=uint8(a2)
a7=2
*_i32(a,uint32(T+a3<<(uint(a7)%32)+av<<(uint(a7)%32)))=a0
a8=V+1
if a8!=96{V=a8
goto ac
}
cU= *_i32(a,uint32(l0)+40)
cV= *_i32(a,uint32(l0)+92)
aw=cU
ax=cV
goto U
ad:a6=0
goto ae
V:be=a9
goto W
X:ay=be
goto Y
aa:cX= *_i32(a,uint32(l0)+4)
cY= *_i32(a,uint32(l0)+36)
F=X
af:bi=U+F&7<<2
bj= *_i32(a,uint32(bi))
dG= *_i64(a,uint32(l0)+80)
dH= *_i64(a,uint32(F+(cX+8)))
dI=int64(uint64(dG^dH*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-cY))%64))
*_u32(a,uint32(bi))=uint32(dI)
bk=int32(uint32(bj)>>3)&536870880
aB=az+bk
bl=31
cZ=int32(*_u8(a,uint32(aB)))
bm=(cZ-1)&bl
if bm!=0{goto ag
}
bn=bl
ah:aC=bn+bm
*_u8(a,uint32(aB))=uint8(aC)
*_u8(a,uint32(aC+aB))=uint8(bj)
bo=2
*_i32(a,uint32(aA+bk<<(uint(bo)%32)+aC<<(uint(bo)%32)))=F
bp=F+1
if uint32(bp)<uint32(d){F=bp
goto af
}
goto ab
ag:bn=0
goto ah
t:J=0
K=bt
goto b
u:bG=d-bF
goto v
w:bH=as
goto x
z:bJ= *_i32(a,uint32(bv+bI<<2))
if uint32(bJ)<uint32(bH){J=H
K=ab
goto b
}
*_i32(a,uint32(q+H<<2))=bJ
bK=1
ac=H+bK
I=ab-bK
goto A
B:bN=0
goto C
l:if uint32(l2-1)<=uint32(u){v=u
aL=L
goto m
}
dc=int32(*_u16(a,uint32(L)))
dd=int32(*_u16(a,uint32(u)))
if dc!=dd{v=u
aL=L
goto m
}
bZ=2
v=u+bZ
aL=L+bZ
m:if uint32(v)<uint32(l2){goto ai
}
b0=v
aj:w=b0-l1
goto f
E:u=l1
L=aJ
goto l
F:ad=0
ak:bV=ad+(aI+(i+bP))
aK=ad+(l1+bP)
if uint32(bR)<=uint32(aK){u=aK
L=bV
goto l
}
bW=ad+4
bX= *_i32(a,uint32(bV))
bY= *_i32(a,uint32(aK))
if bX==bY{ad=bW
goto ak
}
w=int32(uint32(base.I32_ctz(bY^bX))>>3)+bW
goto f
ai:de=int32(*_u8(a,uint32(aL)))
df=int32(*_u8(a,uint32(v)))
b0=v+base.B2i32(de==df)
goto aj
H:ce= *_i32(a,uint32(cR+bs<<2+cd<<2))
if uint32(ce)<uint32(do){ak=N
goto g
}
*_i32(a,uint32(q+N<<2))=ce
cf=1
aj=N+cf
aP=aO-cf
goto I
al:p=int32(uint32(base.I32_ctz(ck^cl))>>3)
goto j
K:am=ci
goto L
M:ck= *_i32(a,uint32(O))
cl= *_i32(a,uint32(o))
if ck!=cl{goto al
}
cH=8
y=0
am:cm=y+(l1+cH)
if uint32(cj)<=uint32(cm){goto an
}
cn=y+4
co= *_i32(a,uint32(y+(aR+cH)))
cp= *_i32(a,uint32(cm))
if co==cp{y=cn
goto am
}
p=int32(uint32(base.I32_ctz(cp^co))>>3)+cn
goto j
an:cq=4
P=O+y+cq
z=o+y+cq
goto N
O:dt=int32(*_u8(a,uint32(aS)))
du=int32(*_u8(a,uint32(A)))
cs=A+base.B2i32(dt==du)
goto P
Q:an=o+p
ct=l2-3
if uint32(ct)<=uint32(an){goto ao
}
cu= *_i32(a,uint32(ai))
cv= *_i32(a,uint32(an))
if cu!=cv{goto ap
}
cw=4
cx=o+p
B=0
aq:cy=cx+cw+B
if uint32(ct)<=uint32(cy){goto ar
}
cz=B+4
cA= *_i32(a,uint32(B+(ai+cw)))
cB= *_i32(a,uint32(cy))
if cA==cB{B=cz
goto aq
}
aU=int32(uint32(base.I32_ctz(cA^cB))>>3)+cz
n:cF=aU+p
goto R
ap:aU=int32(uint32(base.I32_ctz(cu^cv))>>3)
goto n
c:if uint32(D)<uint32(l2){goto as
}
cE=D
at:aU=cE-an
goto n
o:if uint32(l2-1)<=uint32(C){aT=Q
D=C
goto c
}
dv=int32(*_u16(a,uint32(Q)))
dw=int32(*_u16(a,uint32(C)))
if dv!=dw{aT=Q
D=C
goto c
}
cD=2
aT=Q+cD
D=C+cD
goto c
ao:Q=ai
C=an
goto o
ar:cC=4
Q=ai+B+cC
C=cx+B+cC
goto o
as:dx=int32(*_u8(a,uint32(aT)))
dy=int32(*_u8(a,uint32(D)))
cE=D+base.B2i32(dx==dy)
goto at
}
func Fn14881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cM,q,i,d,cN,as,cO,r,cP,aV,cQ,cR,aW,aX,aY,aZ int32
var at,S,T,cS,U,E,V,a0,a1,a2,a3,au,a4,cT,a5,a6 int32
var av,a7,a8,cU,cV,aw,ax,s,a9,ba,bb,bc,bd,be,ay,cW int32
var W,bf,bg,bh,X,az,aA,cX,cY,F,bi,bj,bk,aB,bl,cZ int32
var bm,bn,aC,bo,bp,bq,c0,G,br,bs,bt,c1,aD,bu,e,aE int32
var bv,f,j,c2,bw,b,k,Y,Z,c3,bx,aa,aF,c4,by,c5 int32
var bz,c6,bA,c7,bB,c8,bC,c9,bD,bE,bF,bG,bH,H,ab,bI int32
var bJ,bK,ac,I,J,K,g,bL,bM,bN,aG,bO,bP,bQ,bR,aH int32
var t,aI,aJ,bS,da,db,bT,bU,ad,bV,aK,bW,bX,bY,u,L int32
var dc,dd,bZ,v,aL,de,df,b0,w,ae,b1,x,h,l,dg,b2 int32
var c,n,af,ag,dh,b3,ah,aM,di,b4,dj,b5,dk,b6,dl,b7 int32
var dm,b8,dn,b9,ca,ai,aN,cb,do,cc,N,aO,cd,ce,cf,aj int32
var aP,ak,o,dp,aQ,cg,al,ch,aR,dq,O,ci,am,cj,ck,cl int32
var y,cm,cn,co,cp,cq,P,z,dr,ds,cr,aS,A,dt,du,cs int32
var p,an,ct,cu,cv,cw,cx,B,cy,cz,cA,cB,cC,Q,C,dv int32
var dw,cD,aT,D,dx,dy,cE,aU,cF,ao,ap,cG,R,cH int32
var dz,cI,cJ,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,aq,cK int64
var ar,cL int64
cM=m.G0
q=cM-256
m.G0=q
i= *_i32(a,uint32(l0)+4)
d=l1-i
cN= *_i32(a,uint32(l0)+184)
as= *_i32(a,uint32(l0)+16)
cO= *_i32(a,uint32(l0)+24)
dz= *_i64(a,uint32(l1))
cI=dz* -3523014627193847808
r= *_i32(a,uint32(l0)+180)
cP= *_i32(a,uint32(r)+36)
aV=base.I32_wrap_i64(int64(uint64(cI)>>(uint(base.I64_extend_i32_u(56-cP))%64)))
cQ= *_i32(a,uint32(r)+40)
cR= *_i32(a,uint32(r)+92)
aW= *_i32(a,uint32(l0)+12)
aX=5
aY= *_i32(a,uint32(l0)+196)
if uint32(aX)<=uint32(aY){goto p
}
aZ=aY
q:cJ= *_i64(a,uint32(l0)+80)
at= *_i32(a,uint32(l0)+36)
S= *_i32(a,uint32(l0)+40)
T= *_i32(a,uint32(l0)+92)
cS= *_i32(a,uint32(l0)+220)
if cS==0{goto r
}
*_i32(a,uint32(l0)+28)=d
G=base.I32_wrap_i64(int64(uint64(cI^cJ)>>(uint(base.I64_extend_i32_u(56-at))%64)))
s:br=536870880
bs=int32(uint32(aV)>>3)&br
bt=int32(1)<<(uint(aZ)%32)
c1= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=c1+G
aD=3
bu=int32(uint32(G)>>(uint(aD)%32))&br
e=S+bu
aE=int32(*_u8(a,uint32(e)))
bv=T+bu<<2
f=16843009
j=G&255*f
c2= *_i32(a,uint32(e)+28)
bw=j^c2
b= -2139062144
k=2113665
Y=24
Z=240
c3= *_i32(a,uint32(e)+24)
bx=c3^j
aa=28
aF=8
c4= *_i32(a,uint32(e)+20)
by=c4^j
c5= *_i32(a,uint32(e)+16)
bz=c5^j
c6= *_i32(a,uint32(e)+12)
bA=c6^j
c7= *_i32(a,uint32(e)+8)
bB=c7^j
c8= *_i32(a,uint32(e)+4)
bC=c8^j
c9= *_i32(a,uint32(e))
bD=c9^j
bE=(((int32(uint32((bw|b-f|bw)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bx|b-f|bx)&b*k)>>(uint(aa)%32)))<<(uint(aF)%32)|int32(uint32((by|b-f|by)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bz|b-f|bz)&b*k)>>(uint(aa)%32)))<<(uint(aF)%32)|int32(uint32((bA|b-f|bA)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bB|b-f|bB)&b*k)>>(uint(aa)%32)))<<(uint(aF)%32)|int32(uint32((bC|b-f|bC)&b*k)>>(uint(Y)%32))&Z|int32(uint32((bD|b-f|bD)&b*k)>>(uint(aa)%32))
if bE== -1{goto t
}
bF=int32(1)<<(uint(cN)%32)
if uint32(bF)<uint32(d-as){goto u
}
bG=as
v:if cO!=0{goto w
}
bH=bG
x:H=0
ab=bt
aq=base.I64_extend_i32_u(base.I32_rotr(bE^-1,aE))
y:bI=(base.I32_wrap_i64(base.I64_ctz(aq))+aE)&31
if bI!=0{goto z
}
ac=H
I=ab
A:cK=(aq-1)&aq
if cK==0{J=ac
K=I
goto b
}
if I!=0{H=ac
ab=I
aq=cK
goto y
}
J=ac
K=I
b:g=bs+cQ
bL=31
bM=(aE-1)&bL
if bM!=0{goto B
}
bN=bL
C:aG=bN+bM
*_u8(a,uint32(e))=uint8(aG)
*_u8(a,uint32(aG+e))=uint8(G)
bO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bO+1
*_i32(a,uint32(bv+aG<<2))=bO
if J==0{x=aD
goto d
}
bP=4
bQ=3
bR=l2-bQ
aH=0
t=aD
D:aI= *_i32(a,uint32(q+aH<<2))
aJ=i+aI
bS=3
da= *_i32(a,uint32(aJ+t-bS))
db= *_i32(a,uint32(l1+t-bS))
if da!=db{ae=t
goto e
}
if uint32(bR)<=uint32(l1){goto E
}
bT= *_i32(a,uint32(aJ))
bU= *_i32(a,uint32(l1))
if bT==bU{goto F
}
w=int32(uint32(base.I32_ctz(bU^bT))>>3)
f:if uint32(w)<=uint32(t){ae=t
goto e
}
*_i32(a,uint32(l3))=d+bQ-aI
if l1+w==l2{x=w
goto d
}
ae=w
e:b1=aH+1
if b1!=J{aH=b1
t=ae
goto D
}
x=ae
d:h=16843009
l=aV&255*h
dg= *_i32(a,uint32(g)+28)
b2=l^dg
c= -2139062144
n=2113665
af=24
ag=240
dh= *_i32(a,uint32(g)+24)
b3=dh^l
ah=28
aM=8
di= *_i32(a,uint32(g)+20)
b4=di^l
dj= *_i32(a,uint32(g)+16)
b5=dj^l
dk= *_i32(a,uint32(g)+12)
b6=dk^l
dl= *_i32(a,uint32(g)+8)
b7=dl^l
dm= *_i32(a,uint32(g)+4)
b8=dm^l
dn= *_i32(a,uint32(g))
b9=dn^l
ca=(((int32(uint32((b2|c-h|b2)&c*n)>>(uint(af)%32))&ag|int32(uint32((b3|c-h|b3)&c*n)>>(uint(ah)%32)))<<(uint(aM)%32)|int32(uint32((b4|c-h|b4)&c*n)>>(uint(af)%32))&ag|int32(uint32((b5|c-h|b5)&c*n)>>(uint(ah)%32)))<<(uint(aM)%32)|int32(uint32((b6|c-h|b6)&c*n)>>(uint(af)%32))&ag|int32(uint32((b7|c-h|b7)&c*n)>>(uint(ah)%32)))<<(uint(aM)%32)|int32(uint32((b8|c-h|b8)&c*n)>>(uint(af)%32))&ag|int32(uint32((b9|c-h|b9)&c*n)>>(uint(ah)%32))
if ca== -1{R=x
goto a
}
if K==0{R=x
goto a
}
ai=i+aW
aN= *_i32(a,uint32(r))
cb= *_i32(a,uint32(r)+4)
do= *_i32(a,uint32(r)+12)
cc=int32(*_u8(a,uint32(g)))
N=0
aO=K
ar=base.I64_extend_i32_u(base.I32_rotr(ca^-1,cc))
G:cd=(base.I32_wrap_i64(base.I64_ctz(ar))+cc)&31
if cd!=0{goto H
}
aj=N
aP=aO
I:cL=(ar-1)&ar
if cL==0{ak=aj
goto g
}
if aP!=0{N=aj
aO=aP
ar=cL
goto G
}
ak=aj
g:if ak==0{R=x
goto a
}
o=l1+4
dp= *_i32(a,uint32(l1))
aQ=q
cg=ak
al=x
J:ch= *_i32(a,uint32(aQ))
aR=cb+ch
dq= *_i32(a,uint32(aR))
if dq!=dp{ap=al
goto h
}
O=aR+4
ci=o+(aN-O)
if uint32(ci)<uint32(l2){goto K
}
am=l2
L:cj=am-3
if uint32(o)<uint32(cj){goto M
}
P=O
z=o
N:if uint32(am-1)<=uint32(z){aS=P
A=z
goto i
}
dr=int32(*_u16(a,uint32(P)))
ds=int32(*_u16(a,uint32(z)))
if dr!=ds{aS=P
A=z
goto i
}
cr=2
aS=P+cr
A=z+cr
i:if uint32(A)<uint32(am){goto O
}
cs=A
P:p=cs-o
j:if aN==p+O{goto Q
}
cF=p
R:ao=cF+4
if uint32(ao)<=uint32(al){ap=al
goto h
}
*_i32(a,uint32(l3))=aN+d+3-(ch+(cb+aW))
if l1+ao==l2{R=ao
goto a
}
ap=ao
h:cG=cg-1
if cG!=0{aQ=aQ+4
cg=cG
al=ap
goto J
}
R=ap
a:m.G0=q+256
return R
p:aZ=aX
goto q
r:U=l0+44
E= *_i32(a,uint32(l0)+28)
if uint32(d-E)<385{goto S
}
if uint32(E)<=4294967199{goto T
}
aw=S
ax=T
U:s=d-32
a9=8
ba=1
bb=l1+ba
bc=s+i
bd=bb-bc+ba
if uint32(a9)<=uint32(bd){goto V
}
be=bd
W:if uint32(bc)<=uint32(bb){goto X
}
ay=0
Y:if uint32(s+ay)<=uint32(s){X=s
az=aw
aA=ax
goto k
}
cW= *_i32(a,uint32(l0)+36)
dD= *_i64(a,uint32(l0)+80)
W=s
bf=ay
Z:dE= *_i64(a,uint32(W+i))
dF=int64(uint64(dE*-3523014627193847808^dD)>>(uint(base.I64_extend_i32_u(56-cW))%64))
*_u32(a,uint32(U+W&7<<2))=uint32(dF)
bg=1
bh=bf-bg
if bh!=0{W=W+bg
bf=bh
goto Z
}
X=s
az=aw
aA=ax
k:if uint32(X)<uint32(d){goto aa
}
ab: *_i32(a,uint32(l0)+28)=d
bq=U+d&7<<2
c0= *_i32(a,uint32(bq))
dJ= *_i64(a,uint32(d+i)+8)
dK=int64(uint64(dJ*-3523014627193847808^cJ)>>(uint(base.I64_extend_i32_u(56-at))%64))
*_u32(a,uint32(bq))=uint32(dK)
G=c0
goto s
S:X=E
az=S
aA=T
goto k
T:V=0
ac:a0=E+V
a1=U+a0&7<<2
a2= *_i32(a,uint32(a1))
dA= *_i64(a,uint32(l0)+80)
dB= *_i64(a,uint32(V+(E+i+8)))
dC=int64(uint64(dA^dB*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-at))%64))
*_u32(a,uint32(a1))=uint32(dC)
a3=int32(uint32(a2)>>3)&536870880
au=S+a3
a4=31
cT=int32(*_u8(a,uint32(au)))
a5=(cT-1)&a4
if a5!=0{goto ad
}
a6=a4
ae:av=a6+a5
*_u8(a,uint32(au))=uint8(av)
*_u8(a,uint32(av+au))=uint8(a2)
a7=2
*_i32(a,uint32(T+a3<<(uint(a7)%32)+av<<(uint(a7)%32)))=a0
a8=V+1
if a8!=96{V=a8
goto ac
}
cU= *_i32(a,uint32(l0)+40)
cV= *_i32(a,uint32(l0)+92)
aw=cU
ax=cV
goto U
ad:a6=0
goto ae
V:be=a9
goto W
X:ay=be
goto Y
aa:cX= *_i32(a,uint32(l0)+4)
cY= *_i32(a,uint32(l0)+36)
F=X
af:bi=U+F&7<<2
bj= *_i32(a,uint32(bi))
dG= *_i64(a,uint32(l0)+80)
dH= *_i64(a,uint32(F+(cX+8)))
dI=int64(uint64(dG^dH*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-cY))%64))
*_u32(a,uint32(bi))=uint32(dI)
bk=int32(uint32(bj)>>3)&536870880
aB=az+bk
bl=31
cZ=int32(*_u8(a,uint32(aB)))
bm=(cZ-1)&bl
if bm!=0{goto ag
}
bn=bl
ah:aC=bn+bm
*_u8(a,uint32(aB))=uint8(aC)
*_u8(a,uint32(aC+aB))=uint8(bj)
bo=2
*_i32(a,uint32(aA+bk<<(uint(bo)%32)+aC<<(uint(bo)%32)))=F
bp=F+1
if uint32(bp)<uint32(d){F=bp
goto af
}
goto ab
ag:bn=0
goto ah
t:J=0
K=bt
goto b
u:bG=d-bF
goto v
w:bH=as
goto x
z:bJ= *_i32(a,uint32(bv+bI<<2))
if uint32(bJ)<uint32(bH){J=H
K=ab
goto b
}
*_i32(a,uint32(q+H<<2))=bJ
bK=1
ac=H+bK
I=ab-bK
goto A
B:bN=0
goto C
l:if uint32(l2-1)<=uint32(u){v=u
aL=L
goto m
}
dc=int32(*_u16(a,uint32(L)))
dd=int32(*_u16(a,uint32(u)))
if dc!=dd{v=u
aL=L
goto m
}
bZ=2
v=u+bZ
aL=L+bZ
m:if uint32(v)<uint32(l2){goto ai
}
b0=v
aj:w=b0-l1
goto f
E:u=l1
L=aJ
goto l
F:ad=0
ak:bV=ad+(aI+(i+bP))
aK=ad+(l1+bP)
if uint32(bR)<=uint32(aK){u=aK
L=bV
goto l
}
bW=ad+4
bX= *_i32(a,uint32(bV))
bY= *_i32(a,uint32(aK))
if bX==bY{ad=bW
goto ak
}
w=int32(uint32(base.I32_ctz(bY^bX))>>3)+bW
goto f
ai:de=int32(*_u8(a,uint32(aL)))
df=int32(*_u8(a,uint32(v)))
b0=v+base.B2i32(de==df)
goto aj
H:ce= *_i32(a,uint32(cR+bs<<2+cd<<2))
if uint32(ce)<uint32(do){ak=N
goto g
}
*_i32(a,uint32(q+N<<2))=ce
cf=1
aj=N+cf
aP=aO-cf
goto I
al:p=int32(uint32(base.I32_ctz(ck^cl))>>3)
goto j
K:am=ci
goto L
M:ck= *_i32(a,uint32(O))
cl= *_i32(a,uint32(o))
if ck!=cl{goto al
}
cH=8
y=0
am:cm=y+(l1+cH)
if uint32(cj)<=uint32(cm){goto an
}
cn=y+4
co= *_i32(a,uint32(y+(aR+cH)))
cp= *_i32(a,uint32(cm))
if co==cp{y=cn
goto am
}
p=int32(uint32(base.I32_ctz(cp^co))>>3)+cn
goto j
an:cq=4
P=O+y+cq
z=o+y+cq
goto N
O:dt=int32(*_u8(a,uint32(aS)))
du=int32(*_u8(a,uint32(A)))
cs=A+base.B2i32(dt==du)
goto P
Q:an=o+p
ct=l2-3
if uint32(ct)<=uint32(an){goto ao
}
cu= *_i32(a,uint32(ai))
cv= *_i32(a,uint32(an))
if cu!=cv{goto ap
}
cw=4
cx=o+p
B=0
aq:cy=cx+cw+B
if uint32(ct)<=uint32(cy){goto ar
}
cz=B+4
cA= *_i32(a,uint32(B+(ai+cw)))
cB= *_i32(a,uint32(cy))
if cA==cB{B=cz
goto aq
}
aU=int32(uint32(base.I32_ctz(cA^cB))>>3)+cz
n:cF=aU+p
goto R
ap:aU=int32(uint32(base.I32_ctz(cu^cv))>>3)
goto n
c:if uint32(D)<uint32(l2){goto as
}
cE=D
at:aU=cE-an
goto n
o:if uint32(l2-1)<=uint32(C){aT=Q
D=C
goto c
}
dv=int32(*_u16(a,uint32(Q)))
dw=int32(*_u16(a,uint32(C)))
if dv!=dw{aT=Q
D=C
goto c
}
cD=2
aT=Q+cD
D=C+cD
goto c
ao:Q=ai
C=an
goto o
ar:cC=4
Q=ai+B+cC
C=cx+B+cC
goto o
as:dx=int32(*_u8(a,uint32(aT)))
dy=int32(*_u8(a,uint32(D)))
cE=D+base.B2i32(dx==dy)
goto at
}
func Fn17082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var a5,a6,b,a7,E,a8,a9,ah,ba,F,bb,bc,ai,bd,be,l int32
var bf,bg,bh,bi,aj,bj,bk,bl,ak,G,H,e,n,bm,al,bn int32
var am,an,ao,bo,bp,bq,br,bs,I,bt,bu,bv,bw,J,bx,by int32
var ap,bz,bA,bB,bC,K,bD,bE,bF,bG,L,bH,bI,aq,bJ,ar int32
var as,bK,bL,at,bM,u,au,av,aw,ax,ay,o,p,q,bN,bO int32
var N,az,h,bP,bQ,bR,bS,bT,bU,aA,O,aB,P,Q,R,v int32
var w,bV,bW,S,bX,T,aC,aD,U,V,i,d,aE,aF,aG,bY int32
var aH,W,bZ,b0,r,b1,b2,x,X,c,b3,b4,aI,b5,b6,b7 int32
var aJ,b8,b9,s,ca,y,z,cb,Y,cc,aK,Z,cd,g,ce,cf int32
var cg,ch,aL,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,aM,A,aN int32
var cs,ct,cu,aO,cv,cw,cx,aP,cy,cz,cA,aQ,cB,cC,cD,aR int32
var cE,aa,ab,cF,cG,cH,aS,cI,B,cJ,cK,cL,cM,cN,cO,aT int32
var cP,cQ,aU,ac,aV,aW,cR,f,ad,t,aX,cS,aY,C,D,cT int32
var aZ,cU,cV,a0,a1,cW,ae,af,cX,cY,a2,cZ,ag,c0,c1,a3 int32
var c2,c3,c4,c5,c6,c7,j,c8,c9,da,k int32
var a4 int64
_,_=bn,cn
a5=0
a6=m.G0
b=a6-48
m.G0=b
*_u8(a,uint32(b)+25)=uint8(a5)
a4=0
*_i64(a,uint32(b)+8)=a4
*_i64(a,uint32(b))=a4
a7=int32(*_u8(a,uint32(l3)))
if a7!=5{goto w
}
*_i32(a,uint32(b)+32)=l4
if l4!= -4{e=l4
n= -1
goto x
}
F= -1
y:if l6!=0{goto z
}
be= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+20)=be
l=0
bf=Fn17083(m,l,b+32,b+44,l,l,b+20,l2,-1,l,l,l7)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{goto A
}
bk=int32(*_u8(a,uint32(b)+44))
if bk==0{goto B
}
ak= -3
*_i32(a,uint32(b)+32)=ak
G=F
H=ak
o:e=H
n=G
x:bm= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+20)=bm
al=0
bn=base.B2i32(n== -1)
if n== -1{goto C
}
am=n
D:if n== -1{goto E
}
an=l5
F:ao=Fn17083(m,b+28,al,al,b+26,b+27,b+20,l2,am,an,l6,l7)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
switch ao+1{case 0:k=ao
goto d
case 1:goto G
default:}
switch e+3{case 0:goto H
default:case 19,20:goto I
}
bu=int32(*_u8(a,uint32(b)+27))
if bu!=0{goto J
}
ar= *_i32(a,uint32(b)+20)
as= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+20)=ar+as
U=ar
V=as
p:i=U
d=V
aE=1
K: *_i32(a,uint32(b)+44)=i
aF= *_i32(a,uint32(l3)+16)
if aF!=0{goto L
}
M:bY= *_i32(a,uint32(l3)+4)
if bY!= -4{goto N
}
aH= *_i32(a,uint32(l0))
if aH==0{goto O
}
r=aH
P:b1= *_i32(a,uint32(r))
if b1!=e{goto Q
}
R:x=r
X=l0
c=r+4
S:switch e-1{case 0:goto T
case 1,9:goto U
case 2:goto V
default:case 4:goto W
case 5:goto X
case 27:goto Y
case 29:goto Z
}
if e!=24{goto q
}
if 14<d{goto q
}
Fn17928(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn17929(m,9133343,962,8821478)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aQ=0
Fn17930(m,13,232,aQ,aQ)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
b:Fn17124(m,x)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if X==0{goto h
}
*_i32(a,uint32(X))=0
h:j=0
e:c8=int32(*_u8(a,uint32(b)+25))
if c8==0{k=j
goto d
}
c9= *_i32(a,uint32(b)+4)
Fn18829(m,c9,9133343,852)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
k=j
d:m.G0=b+48
return k
i:u= *_i32(a,uint32(l1))
au=int32(*_u8(a,uint32(b)+26))
if au!=0{goto aa
}
aC= *_i32(a,uint32(b)+20)
aD= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+20)=aC+aD
U=u
V=aD+(aC-u)
goto p
f:k=0
goto d
w:E= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(b)+32)=E
if E!= -4{G=l4
H=E
goto o
}
if l4<0{F=l4
goto y
}
Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9133343,753,8874550)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ah=0
Fn17930(m,13,127,ah,ah)
a=m.M
ba=m.ExcPending
if ba==0{goto f
}
a:return 0
z:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9133343,757,8874550)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ai=0
Fn17930(m,13,126,ai,ai)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto f
A:Fn17928(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17929(m,9133343,764,8874550)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aj=0
Fn17930(m,13,524554,aj,aj)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto f
B:bl= *_i32(a,uint32(b)+32)
G=F
H=bl
goto o
G:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9133343,779,8874550)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
at=0
Fn17930(m,13,524554,at,at)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto f
C:am=e
goto D
E:an=0
goto F
I:bq=int32(*_u8(a,uint32(b)+27))
if bq!=0{goto i
}
Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9133343,796,8874550)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
I=0
Fn17930(m,13,156,I,I)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
k=I
goto d
H:if l7==0{goto i
}
bp=0
*_u8(a,uint32(l7))=uint8(bp)
goto i
J:if 10<uint32(e){goto r
}
if int32(1)<<(uint(e)%32)&1126==0{goto r
}
Fn17928(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn17929(m,9133343,814,8874550)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
J=0
Fn17930(m,13,195,J,J)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
k=J
goto d
r:by=1
*_u8(a,uint32(b)+25)=uint8(by)
ap=0
bz= *_i32(a,uint32(b)+28)
bA=int32(*_i8(a,uint32(b)+26))
bB=Fn17085(m,b,b+20,bz,bA,ap)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{j=ap
goto e
}
K= *_i32(a,uint32(b))
bD=Fn17403(m,b,K+1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{bI= *_i32(a,uint32(b)+4)
aq=0
*_u8(a,uint32(bI+K))=uint8(aq)
bJ= *_i32(a,uint32(b)+4)
i=bJ
d=K
aE=aq
goto K
}
Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9133343,832,8874550)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
L=0
Fn17930(m,13,524295,L,L)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
j=L
goto e
aa:av= *_i32(a,uint32(b)+28)
*_u8(a,uint32(b)+43)=uint8(au)
aw= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+36)=aw
ax=137
ay=1060
if av<=0{v=ax
w=ay
goto j
}
o=av
p=1
q=aw
ab:if o==1{goto k
}
bN=int32(*_u8(a,uint32(q)))
if bN!=0{goto k
}
bO=int32(*_u8(a,uint32(q)+1))
if bO!=0{goto k
}
N=q+2
*_i32(a,uint32(b)+36)=N
az=p-1
if az==0{T=N
goto s
}
P=o-2
Q=az
R=N
ac:if 0<P{o=P
p=Q
q=R
goto ab
}
if Q==0{T=R
goto s
}
v=ax
w=ay
j:Fn17928(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn17929(m,9133343,w,9007061)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
S=0
Fn17930(m,13,v,S,S)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
j=S
goto e
s: *_i32(a,uint32(b)+20)=T
U=u
V=T-u
goto p
k:h=0
bP=Fn17083(m,b+44,h,h,b+43,h,b+36,o,-1,h,h,h)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{goto ad
}
bR=int32(*_u8(a,uint32(b)+43))
if bR!=0{goto ae
}
bT= *_i32(a,uint32(b)+36)
bU= *_i32(a,uint32(b)+44)
aA=bT+bU
*_i32(a,uint32(b)+36)=aA
O=aA
aB=p
af:P=o+q-O
Q=aB
R=O
goto ac
ad:v=524554
w=1045
goto j
ae:if p!= -1{bS= *_i32(a,uint32(b)+36)
O=bS
aB=p+1
goto af
}
v=524554
w=1050
goto j
c:c7= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1))=c7
j=1
goto e
ag:c4=m.T0[aG].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,i,d,e,b+25,l3)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if c4!=0{goto c
}
goto h
L:aG= *_i32(a,uint32(aF)+20)
if aG!=0{goto ag
}
goto M
N:x=0
X=0
c=l0
goto S
O:W=Fn17099(m,24126376)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if W!=0{*_i32(a,uint32(l0))=W
r=W
goto P
}
Fn17124(m,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto h
Q:Fn17036(m,r,e,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto R
X:c2=Fn17013(m,c,b+44,d)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2!=0{goto c
}
goto b
V:aU=b+44
ac=0
if d<=ac{goto ah
}
if c!=0{goto ai
}
aj:aW=Fn17054(m,3)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if aW==0{goto l
}
f=aW
ak:ad= *_i32(a,uint32(aU))
t=int32(*_u8(a,uint32(ad)))
if 7<uint32(t){goto al
}
aX=ad+1
cS= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=t&7|cS&-16|8
aY=1
C=d-aY
if d!=aY{goto am
}
a0=aX
a1=ac
an:Fn17053(m,f,a1,C)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(f)+4)=3
if c!=0{goto ao
}
ap: *_i32(a,uint32(aU))=a0
a3=f
aq:if a3!=0{goto c
}
goto b
t:if e!=5{goto c
}
if x==0{goto c
}
*_i32(a,uint32(x)+4)=0
goto c
ar: *_i32(a,uint32(c))=1
goto t
g:aa= *_i32(a,uint32(c))
if aa==0{goto as
}
*_i32(a,uint32(aa)+4)=e
B=aa
at:if aE==0{goto au
}
cL=Fn17049(m,B,i,d)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto c
}
Fn17928(m)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn17929(m,9133343,987,8821478)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aT=0
Fn17930(m,13,524301,aT,aT)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn17052(m,B)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*_i32(a,uint32(c))=0
goto b
Y:if d&3==0{goto g
}
Fn17928(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn17929(m,9133343,958,8821478)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aP=0
Fn17930(m,13,215,aP,aP)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
Z:if d&1==0{goto g
}
Fn17928(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn17929(m,9133343,954,8821478)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aO=0
Fn17930(m,13,214,aO,aO)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
U:s=0
ca=m.G0
y=ca-16
m.G0=y
z=b+44
cb= *_i32(a,uint32(z))
Y=Fn16996(m,s,s,cb,d)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if Y==0{A=s
goto m
}
if c!=0{goto av
}
aw:Z=Fn17054(m,2)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if Z==0{A=s
goto m
}
*_i32(a,uint32(Z)+4)=2
g=Z
ax:if 0<=Y{goto ay
}
az:Fn17928(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn17929(m,9121468,320,9232761)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aL=0
Fn17930(m,13,524301,aL,aL)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if c!=0{goto aA
}
aB:Fn17052(m,g)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
aC:A=s
m:m.G0=y+16
if A==0{goto b
}
aN= *_i32(a,uint32(c))
cs= *_i32(a,uint32(aN)+4)
*_i32(a,uint32(aN)+4)=cs&256|e
goto t
T:if d!=1{goto aD
}
b9=int32(*_u8(a,uint32(i)))
*_i32(a,uint32(c))=b9
goto c
W:if d==0{goto ar
}
Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9133343,900,8821478)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aI=0
Fn17930(m,13,144,aI,aI)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
aD:Fn17928(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn17929(m,9133343,908,8821478)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aJ=0
Fn17930(m,13,106,aJ,aJ)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
av:aK= *_i32(a,uint32(c))
if aK!=0{g=aK
goto ax
}
goto aw
aE:cl= *_i32(a,uint32(g)+8)
cm= *_i32(a,uint32(z))
cn=Fn16996(m,cl,y+12,cm,d)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(z))
*_i32(a,uint32(z))=cp+d
cq= *_i32(a,uint32(g)+4)
cr= *_i32(a,uint32(y)+12)
if cr!=0{goto aF
}
aM=0
aG: *_i32(a,uint32(g)+4)=cq&-257|aM
if c!=0{goto aH
}
aI:A=g
goto m
ay:ce=Fn17049(m,g,0,Y)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto aE
}
goto az
aA:cj= *_i32(a,uint32(c))
if cj==g{goto aC
}
goto aB
aF:aM=256
goto aG
aH: *_i32(a,uint32(c))=g
goto aI
q:if e!=23{goto g
}
if 12<d{goto g
}
Fn17928(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn17929(m,9133343,966,8821478)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aR=0
Fn17930(m,13,233,aR,aR)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto b
as:ab=Fn17054(m,e)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if ab!=0{*_i32(a,uint32(c))=ab
B=ab
goto at
}
Fn17928(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
Fn17929(m,9133343,973,8821478)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aS=0
Fn17930(m,13,524301,aS,aS)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
au:Fn17053(m,B,i,d)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=0
*_u8(a,uint32(b)+25)=uint8(cK)
goto c
l:a3=0
goto aq
u:if c!=0{goto aJ
}
v:Fn17052(m,ag)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto l
n:Fn17928(m)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn17929(m,9123840,134,9279258)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
a2=0
Fn17930(m,13,af,a2,a2)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
ag=ae
goto u
ah:ae=ac
af=152
goto n
ai:aV= *_i32(a,uint32(c))
if aV!=0{f=aV
goto ak
}
goto aj
al:ae=f
af=220
goto n
aK:if t==0{ag=f
goto u
}
ae=f
af=t
goto n
am:D=Fn18826(m,C,9123840,116)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if D==0{goto aK
}
if C!=0{goto aL
}
aM:aZ=d+D-2
cU=int32(*_u8(a,uint32(aZ)))
cV=cU&(int32(255)<<(uint(t)%32))
*_u8(a,uint32(aZ))=uint8(cV)
a0=d+ad
a1=D
goto an
aL:base.MemoryCopy(m,D,aX,C)
goto aM
ao: *_i32(a,uint32(c))=f
goto ap
aJ:c0= *_i32(a,uint32(c))
if c0==ag{goto l
}
goto v
goto v
}
func Fn20923(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,eu,b,k,ev,c,J,s,bj,ew,ex,K,bk,bl,g,L int32
var bm,N,bn,bo,bp,bq,br,bs,bt,bu,O,bv,bw,ey,ez,bx int32
var by,P,bz,bA,bB,bC,Q,bD,bE,eA,R,S,T,U,h,V int32
var bF,bG,eB,bH,bI,bJ,bK,bL,bM,bN,bO,bP,W,bQ,bR,eC int32
var bS,eD,eE,bT,bU,X,bV,bW,bX,bY,Y,bZ,b0,eF,l,b1 int32
var b2,n,Z,aa,b3,eG,t,b4,b5,b6,b7,b8,b9,ca,ab,cb int32
var cc,eH,cd,ac,ce,cf,eI,ad,cg,u,ch,eJ,ci,cj,ae,ck int32
var cl,eK,eL,af,ag,d,ah,i,ai,cm,aj,cn,co,cp,cq,cr int32
var cs,ct,cu,ak,cv,cw,eM,eN,cx,cy,al,cz,cA,cB,cC,am int32
var cD,cE,eO,cF,an,ao,ap,j,aq,ar,cG,cH,eP,cI,cJ,cK int32
var cL,cM,cN,cO,cP,as,cQ,cR,eQ,eR,eS,cS,cT,at,cU,cV int32
var cW,cX,au,cY,cZ,eT,c0,c1,c2,c3,o,av,aw,c4,eU,v int32
var c5,c6,c7,c8,c9,da,db,ax,dc,dd,eV,de,ay,df,dg,eW int32
var az,dh,w,di,eX,dj,dk,aA,dl,dm,eY,eZ,aB,dn,aC,e0 int32
var e1,e2,aD,do,dp,e3,aE,x,y,aF,dq,e4,e5,dr,aG,ds int32
var dt,e6,du,dv,e7,e8,dw,aH,dx,dy,e9,dz,dA,dB,aI,aJ int32
var aK,dC,fa,dD,dE,z,dF,fb,dG,dH,aL,aM,aN,dI,p,A int32
var B,C,dJ,aO,aP,dK,fc,fd,D,aQ,dL,fe,ff,dM,aR,dN int32
var dO,fg,dP,dQ,fh,fi,dR,aS,dS,dT,fj,dU,aT,aU,e,dV int32
var fk,f,dW,aV,dX,dY,fl,dZ,fm,aW,d0,aX,d1,fn,d2,fo int32
var aY,d3,d4,aZ,d5,fp,d6,fq,a0,d7,a1,d8,fr,d9,fs,a2 int32
var ea,a3,eb,ft,ec,fu,a4,ed,a5,ee,fv,ef,fw,a6,eg,a7 int32
var eh,fx,ei,fy,a8,ej,a9,ek,fz,el,em,ba,en,fA,eo,ep int32
var E,eq,fB,er,fC,es,q,F,G,H,et,bb,bc,I,fD,fE int32
var fF,fG,fH,fI,bd,be,bf,fJ,fK,fL,fM,bg,bh,bi int64
r=0
eu=m.G0
b=eu-576
m.G0=b
k= *_i32(a,uint32(l5))
ev= *_i32(a,uint32(k)+32)
c= *_i32(a,uint32(k)+40)
*_u8(a,uint32(b)+15)=uint8(r)
J= *_i32(a,uint32(k)+48)
s= *_i32(a,uint32(k)+44)
if ev==1454{goto e
}
bj=13117
f:ew=Fn20920(m,l3,bj,b+15,l2,c,l4,l5)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew==0{I=r
goto b
}
K=l3+c<<9
bk=b+16
bl= *_i32(a,uint32(l5)+32)
g=0
L=24445840
g:bm=bk+g
N=2
bn=l3+g
bo=int32(*_u16(a,uint32(bn+N)))
bp=bl+g
bq=int32(*_u16(a,uint32(bp)))
br=int32(*_u16(a,uint32(bp+N)))
bs=int32(*_u16(a,uint32(bn)))
bt=bo*bq+br*bs
bu=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bt)*5039)>>24))*62207+bt
O=base.I32_extend16_s(bu-3329)
bv=0
if bv<O{goto h
}
bw=bv
i:ey=int32(uint32(O)>>15)&bu|bw
*_u16(a,uint32(bm+N))=uint16(ey)
ez=int32(*_u16(a,uint32(L)))
bx=bo*br
by=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bx)*5039)>>24))*62207+bx
P=base.I32_extend16_s(by-3329)
bz=0
if bz<P{goto j
}
bA=bz
k:bB=ez*((int32(uint32(P)>>15)&by|bA)&65535)+bq*bs
bC=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bB)*5039)>>24))*62207+bB
Q=base.I32_extend16_s(bC-3329)
bD=0
if bD<Q{goto l
}
bE=bD
m:eA=int32(uint32(Q)>>15)&bC|bE
*_u16(a,uint32(bm))=uint16(eA)
if uint32(g)<508{g=g+4
L=L+2
goto g
}
if 2<=c{goto n
}
o:l=b+16
b1=24446096
b2=2
p:n=b2<<1
Z=b1
aa=0
q:b3=Z+2
eG=int32(*_u16(a,uint32(Z)+2))
t=aa
r:b4=t+(l+n)
b5=l+t
b6=int32(*_u16(a,uint32(b5)))
b7=int32(*_u16(a,uint32(b4)))
b8=3329
b9=(b6-b7+b8)*eG
ca=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b9)*5039)>>24))*62207+b9
ab=base.I32_extend16_s(ca-b8)
cb=0
if cb<ab{goto s
}
cc=cb
t:eH=int32(uint32(ab)>>15)&ca|cc
*_u16(a,uint32(b4))=uint16(eH)
cd=b6+b7
ac=base.I32_extend16_s(cd-3329)
ce=0
if ce<ac{goto u
}
cf=ce
v:eI=int32(uint32(ac)>>15)&cd|cf
*_u16(a,uint32(b5))=uint16(eI)
ad=t+2
if uint32(l+ad)<uint32(l+(aa+n)){t=ad
goto r
}
cg=ad+n
if cg-2<510{Z=b3
aa=cg
goto q
}
if n<256{b1=b3
b2=n
goto p
}
u=0
w:ch=l+u
eJ=int32(*_u16(a,uint32(ch)))
ci=eJ*3303
cj=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ci)*5039)>>24))*62207+ci
ae=base.I32_extend16_s(cj-3329)
ck=0
if ck<ae{goto x
}
cl=ck
y:eK=int32(uint32(ae)>>15)&cj|cl
*_u16(a,uint32(ch))=uint16(eK)
if uint32(u)<510{u=u+2
goto w
}
if 0<c{goto z
}
A:fF= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+552)=fF
fG= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+544)=fG
fH= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+536)=fH
fI= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+528)=fI
eZ=int32(*_u8(a,uint32(b)+15))
aB=l3
dn=c+1
aC=eZ
B: *_u8(a,uint32(b)+560)=uint8(aC)
e0=Fn20919(m,aB,b+528,l4,l5)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if e0==0{goto C
}
aD=1
do=aC+aD
dp=dn-aD
if aD<dp{aB=aB+512
dn=dp
aC=do
goto B
}
Fn18832(m,b+528,33)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
aE=c
x=0
D:y=0
E:aF=y+(x+(l3+c<<9))
dq=y+(l3+x)
e4=int32(*_u16(a,uint32(dq)))
e5=int32(*_u16(a,uint32(aF)))
dr=e4+e5
aG=base.I32_extend16_s(dr-3329)
ds=0
if ds<aG{goto F
}
dt=ds
G:e6=int32(uint32(aG)>>15)&dr|dt
*_u16(a,uint32(aF))=uint16(e6)
du=2
dv=aF+du
e7=int32(*_u16(a,uint32(dq+du)))
e8=int32(*_u16(a,uint32(dv)))
dw=e7+e8
aH=base.I32_extend16_s(dw-3329)
dx=0
if dx<aH{goto H
}
dy=dx
I:e9=int32(uint32(aH)>>15)&dw|dy
*_u16(a,uint32(dv))=uint16(e9)
dz=y+4
if dz!=512{y=dz
goto E
}
dA=1
if dA<aE{aE=aE-dA
x=x+512
goto D
}
dB= -1
aI=K
aJ=c
J:aK=0
K:dC=aI+aK
fa=int32(*_u16(a,uint32(dC)))
dD=fa<<(uint(s)%32)
dE=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dD)*5039)>>24))
z=int32(int64(dE*-3329)+int64(dD))
dF=31
fb=(int32(uint32(1664-z|z)>>(uint(dF)%32))+dE+int32(uint32(4993-z|z)>>(uint(dF)%32)))&int32(int64(dB<<(uint(s)%32))^int64(dB))
*_u16(a,uint32(dC))=uint16(fb)
dG=aK+2
if dG!=512{aK=dG
goto K
}
dH=1
if dH<aJ{aI=aI+512
aJ=aJ-dH
goto J
}
if 0<c{goto L
}
M: *_u8(a,uint32(b)+560)=uint8(do)
fJ= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+552)=fJ
fK= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+544)=fK
fL= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+536)=fL
fM= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+528)=fM
fc=Fn20919(m,l3,b+528,l4,l5)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc==0{goto N
}
D=0
O:aQ=b+16+D
dL=l3+D
fe=int32(*_u16(a,uint32(dL)))
ff=int32(*_u16(a,uint32(aQ)))
dM=fe+ff
aR=base.I32_extend16_s(dM-3329)
dN=0
if dN<aR{goto P
}
dO=dN
Q:fg=int32(uint32(aR)>>15)&dM|dO
*_u16(a,uint32(aQ))=uint16(fg)
dP=2
dQ=aQ+dP
fh=int32(*_u16(a,uint32(dL+dP)))
fi=int32(*_u16(a,uint32(dQ)))
dR=fh+fi
aS=base.I32_extend16_s(dR-3329)
dS=0
if dS<aS{goto R
}
dT=dS
S:fj=int32(uint32(aS)>>15)&dR|dT
*_u16(a,uint32(dQ))=uint16(fj)
dU=D+4
if dU!=512{D=dU
goto O
}
aT=l1
aU= -16
T:e=b+16+aU
dV=e+30
fk=int32(*_u16(a,uint32(dV)))
f=int32(*_i8(a,uint32(aT)))
dW=fk+f>>31&1665
aV=base.I32_extend16_s(dW-3329)
dX=0
if dX<aV{goto U
}
dY=dX
V:fl=int32(uint32(aV)>>15)&dW|dY
*_u16(a,uint32(dV))=uint16(fl)
dZ=e+16
fm=int32(*_u16(a,uint32(dZ)))
aW=0
d0=fm+(aW-f&1)&1665
aX=base.I32_extend16_s(d0-3329)
if aW<aX{goto W
}
d1=aW
X:fn=int32(uint32(aX)>>15)&d0|d1
*_u16(a,uint32(dZ))=uint16(fn)
d2=e+18
fo=int32(*_u16(a,uint32(d2)))
aY=0
d3=1
d4=fo+(aY-int32(uint32(f)>>(uint(d3)%32))&d3)&1665
aZ=base.I32_extend16_s(d4-3329)
if aY<aZ{goto Y
}
d5=aY
Z:fp=int32(uint32(aZ)>>15)&d4|d5
*_u16(a,uint32(d2))=uint16(fp)
d6=e+20
fq=int32(*_u16(a,uint32(d6)))
a0=0
d7=fq+(a0-int32(uint32(f)>>2)&1)&1665
a1=base.I32_extend16_s(d7-3329)
if a0<a1{goto aa
}
d8=a0
ab:fr=int32(uint32(a1)>>15)&d7|d8
*_u16(a,uint32(d6))=uint16(fr)
d9=e+22
fs=int32(*_u16(a,uint32(d9)))
a2=0
ea=fs+(a2-int32(uint32(f)>>3)&1)&1665
a3=base.I32_extend16_s(ea-3329)
if a2<a3{goto ac
}
eb=a2
ad:ft=int32(uint32(a3)>>15)&ea|eb
*_u16(a,uint32(d9))=uint16(ft)
ec=e+24
fu=int32(*_u16(a,uint32(ec)))
a4=0
ed=fu+(a4-int32(uint32(f)>>4)&1)&1665
a5=base.I32_extend16_s(ed-3329)
if a4<a5{goto ae
}
ee=a4
af:fv=int32(uint32(a5)>>15)&ed|ee
*_u16(a,uint32(ec))=uint16(fv)
ef=e+26
fw=int32(*_u16(a,uint32(ef)))
a6=0
eg=fw+(a6-int32(uint32(f)>>5)&1)&1665
a7=base.I32_extend16_s(eg-3329)
if a6<a7{goto ag
}
eh=a6
ah:fx=int32(uint32(a7)>>15)&eg|eh
*_u16(a,uint32(ef))=uint16(fx)
ei=e+28
fy=int32(*_u16(a,uint32(ei)))
a8=0
ej=fy+(a8-int32(uint32(f)>>6)&1)&1665
a9=base.I32_extend16_s(ej-3329)
if a8<a9{goto ai
}
ek=a8
aj:fz=int32(uint32(a9)>>15)&ej|ek
*_u16(a,uint32(ei))=uint16(fz)
el=aU+16
if uint32(el)<496{aT=aT+1
aU=el
goto T
}
em= -1
ba=0
ak:en=b+16+ba
fA=int32(*_u16(a,uint32(en)))
eo=fA<<(uint(J)%32)
ep=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(eo)*5039)>>24))
E=int32(int64(ep*-3329)+int64(eo))
eq=31
fB=(int32(uint32(1664-E|E)>>(uint(eq)%32))+ep+int32(uint32(4993-E|E)>>(uint(eq)%32)))&int32(int64(em<<(uint(J)%32))^int64(em))
*_u16(a,uint32(en))=uint16(fB)
er=ba+2
if er!=512{ba=er
goto ak
}
fC= *_i32(a,uint32(k)+28)
es=0
q=es
F=l0+fC
G=es
bg=0
al:bh=int64(*_u16(a,uint32(G+(b+16))))
H=q+J
if H<=63{goto am
}
*_i64(a,uint32(F))=bh<<(uint(base.I64_extend_i32_u(q))%64)|bg
et=F+8
if H==64{goto an
}
bb=et
bi=int64(uint64(bh)>>(uint(base.I64_extend_i32_u(64-q))%64))
bc=H+ -64
c:if uint32(G)<510{q=bc
F=bb
G=G+2
bg=bi
goto al
}
I=1
b:Fn18832(m,b+528,33)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
Fn18832(m,b+16,512)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
m.G0=b+576
return I
e:bj=13116
goto f
a:return 0
h:bw=O
goto i
j:bA=P
goto k
l:bE=Q
goto m
n:R=bl
S=l3
T=c
ao:U=512
h=U
V=24445840
ap:bF=bk+h
bG=bF-510
eB=int32(*_u16(a,uint32(bG)))
bH=S+h
bI=2
bJ=int32(*_u16(a,uint32(bH+bI)))
bK=R+h
bL=int32(*_u16(a,uint32(bK)))
bM=int32(*_u16(a,uint32(bK+bI)))
bN=int32(*_u16(a,uint32(bH)))
bO=eB+(bJ*bL+bM*bN)
bP=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bO)*5039)>>24))*62207+bO
W=base.I32_extend16_s(bP-3329)
bQ=0
if bQ<W{goto aq
}
bR=bQ
ar:eC=int32(uint32(W)>>15)&bP|bR
*_u16(a,uint32(bG))=uint16(eC)
bS=bF-512
eD=int32(*_u16(a,uint32(bS)))
eE=int32(*_u16(a,uint32(V)))
bT=bJ*bM
bU=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bT)*5039)>>24))*62207+bT
X=base.I32_extend16_s(bU-3329)
bV=0
if bV<X{goto as
}
bW=bV
at:bX=eD+bN*bL+eE*((int32(uint32(X)>>15)&bU|bW)&65535)
bY=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bX)*5039)>>24))*62207+bX
Y=base.I32_extend16_s(bY-3329)
bZ=0
if bZ<Y{goto au
}
b0=bZ
av:eF=int32(uint32(Y)>>15)&bY|b0
*_u16(a,uint32(bS))=uint16(eF)
if uint32(h-512)<508{h=h+4
V=V+2
goto ap
}
if 2<T{R=R+U
S=S+U
T=T-1
goto ao
}
goto o
aq:bR=W
goto ar
as:bW=X
goto at
au:b0=Y
goto av
s:cc=ab
goto t
u:cf=ac
goto v
x:cl=ae
goto y
z:eL= *_i32(a,uint32(l5)+36)
af=c
ag=eL
d=K
ah=c<<9
aw:i=0
ai=24445840
ax:cm=i+(l3+ah)
aj=2
cn=l3+i
co=int32(*_u16(a,uint32(cn+aj)))
cp=i+ag
cq=int32(*_u16(a,uint32(cp)))
cr=int32(*_u16(a,uint32(cp+aj)))
cs=int32(*_u16(a,uint32(cn)))
ct=co*cq+cr*cs
cu=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ct)*5039)>>24))*62207+ct
ak=base.I32_extend16_s(cu-3329)
cv=0
if cv<ak{goto ay
}
cw=cv
az:eM=int32(uint32(ak)>>15)&cu|cw
*_u16(a,uint32(cm+aj))=uint16(eM)
eN=int32(*_u16(a,uint32(ai)))
cx=co*cr
cy=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cx)*5039)>>24))*62207+cx
al=base.I32_extend16_s(cy-3329)
cz=0
if cz<al{goto aA
}
cA=cz
aB:cB=eN*((int32(uint32(al)>>15)&cy|cA)&65535)+cs*cq
cC=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cB)*5039)>>24))*62207+cB
am=base.I32_extend16_s(cC-3329)
cD=0
if cD<am{goto aC
}
cE=cD
aD:eO=int32(uint32(am)>>15)&cC|cE
*_u16(a,uint32(cm))=uint16(eO)
if uint32(i)<508{i=i+4
ai=ai+2
goto ax
}
cF=ag+512
if base.B2i32(c==1)==0{goto aE
}
c1=cF
aF:c2=24446096
c3=2
aG:o=c3<<1
av=c2
aw=0
aH:c4=av+2
eU=int32(*_u16(a,uint32(av)+2))
v=aw
aI:c5=v+(d+o)
c6=d+v
c7=int32(*_u16(a,uint32(c6)))
c8=int32(*_u16(a,uint32(c5)))
c9=3329
da=(c7-c8+c9)*eU
db=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(da)*5039)>>24))*62207+da
ax=base.I32_extend16_s(db-c9)
dc=0
if dc<ax{goto aJ
}
dd=dc
aK:eV=int32(uint32(ax)>>15)&db|dd
*_u16(a,uint32(c5))=uint16(eV)
de=c7+c8
ay=base.I32_extend16_s(de-3329)
df=0
if df<ay{goto aL
}
dg=df
aM:eW=int32(uint32(ay)>>15)&de|dg
*_u16(a,uint32(c6))=uint16(eW)
az=v+2
if uint32(d+az)<uint32(d+(aw+o)){v=az
goto aI
}
dh=az+o
if dh-2<510{av=c4
aw=dh
goto aH
}
if o<256{c2=c4
c3=o
goto aG
}
w=0
aN:di=d+w
eX=int32(*_u16(a,uint32(di)))
dj=eX*3303
dk=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dj)*5039)>>24))*62207+dj
aA=base.I32_extend16_s(dk-3329)
dl=0
if dl<aA{goto aO
}
dm=dl
aP:eY=int32(uint32(aA)>>15)&dk|dm
*_u16(a,uint32(di))=uint16(eY)
if uint32(w)<510{w=w+2
goto aN
}
if 1<af{af=af-1
ag=c1
d=d+512
ah=ah+512
goto aw
}
goto A
ay:cw=ak
goto az
aA:cA=al
goto aB
aC:cE=am
goto aD
aE:an=cF
ao=l3
ap=c
aQ:j=0
aq=24445840
aR:ar=j+d
cG=2
cH=ar+cG
eP=int32(*_u16(a,uint32(cH)))
cI=j+ao
cJ=int32(*_u16(a,uint32(cI+514)))
cK=j+an
cL=int32(*_u16(a,uint32(cK)))
cM=int32(*_u16(a,uint32(cK+cG)))
cN=int32(*_u16(a,uint32(cI+512)))
cO=eP+(cJ*cL+cM*cN)
cP=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cO)*5039)>>24))*62207+cO
as=base.I32_extend16_s(cP-3329)
cQ=0
if cQ<as{goto aS
}
cR=cQ
aT:eQ=int32(uint32(as)>>15)&cP|cR
*_u16(a,uint32(cH))=uint16(eQ)
eR=int32(*_u16(a,uint32(ar)))
eS=int32(*_u16(a,uint32(aq)))
cS=cJ*cM
cT=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cS)*5039)>>24))*62207+cS
at=base.I32_extend16_s(cT-3329)
cU=0
if cU<at{goto aU
}
cV=cU
aV:cW=eR+cN*cL+eS*((int32(uint32(at)>>15)&cT|cV)&65535)
cX=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cW)*5039)>>24))*62207+cW
au=base.I32_extend16_s(cX-3329)
cY=0
if cY<au{goto aW
}
cZ=cY
aX:eT=int32(uint32(au)>>15)&cX|cZ
*_u16(a,uint32(ar))=uint16(eT)
if uint32(j)<508{j=j+4
aq=aq+2
goto aR
}
c0=an+512
if 2<ap{an=c0
ao=ao+512
ap=ap-1
goto aQ
}
c1=c0
goto aF
aS:cR=as
goto aT
aU:cV=at
goto aV
aW:cZ=au
goto aX
aJ:dd=ax
goto aK
aL:dg=ay
goto aM
aO:dm=aA
goto aP
C:Fn18832(m,b+528,33)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
I=r
goto b
F:dt=aG
goto G
H:dy=aH
goto I
L:aL=l0
aM=c
aN=K
aY:dI=0
p=dI
A=aL
B=dI
bd=0
aZ:be=int64(*_u16(a,uint32(aN+B)))
C=p+s
if C<=63{goto a0
}
*_i64(a,uint32(A))=be<<(uint(base.I64_extend_i32_u(p))%64)|bd
dJ=A+8
if C==64{goto a1
}
aO=dJ
bf=int64(uint64(be)>>(uint(base.I64_extend_i32_u(64-p))%64))
aP=C+ -64
d:if uint32(B)<510{p=aP
A=aO
B=B+2
bd=bf
goto aZ
}
dK=1
if dK<aM{aL=aL+s<<5
aM=aM-dK
aN=aN+512
goto aY
}
goto M
a0:aO=A
bf=be<<(uint(base.I64_extend_i32_u(p))%64)|bd
aP=C
goto d
a1:aO=dJ
bf=0
aP=0
goto d
N:I=r
goto b
P:dO=aR
goto Q
R:dT=aS
goto S
U:dY=aV
goto V
W:d1=aX
goto X
Y:d5=aZ
goto Z
aa:d8=a1
goto ab
ac:eb=a3
goto ad
ae:ee=a5
goto af
ag:eh=a7
goto ah
ai:ek=a9
goto aj
am:bb=F
bi=bh<<(uint(base.I64_extend_i32_u(q))%64)|bg
bc=H
goto c
an:bb=et
bi=0
bc=0
goto c
}
func Fn21522(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,aT,b,ao,c,e,t,u,v,w,x,y,z,A,B,C int32
var D,E,F,G,H,I,J,K,L,N,O,P,Q,R,aU,ap int32
var aV,aq,aW,aX,aY,aZ,a0,ar,as,a1,ah,a2,a3,at,au,a4 int32
var ai,a5,av,aw,a6,aj,a7,a8,ae,a9,ba,bb,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,g,h,i,j,k,l,n,o int32
var p,q,r,s,ax,ay,bc,az,bd,be,bf,bg,bh,bi,aA,bj int32
var bk,bl,bm,aB,bn,bo,bp,bq,br,bs,aC,bt,bu,bv,bw,bx int32
var by,aD,bz,bA,bB,bC,bD,aE,bE,bF,aF,bG,bH,bI,aG,bJ int32
var bK,aH,bL,bM,bN,ak,bO,bP,al,bQ,bR,bS,bT,bU,bV,aI int32
var bW,bX,am,bY,af,bZ,b0,b1,b2,b3,b4,an,aJ,b5,b6,aK int32
var b7,ag,b8,b9,ca,aL,cb,cc,cd,aM,ce,cf,aN,cg,ch,ci int32
var aO,aP,cj,aQ,ck,cl,aR,cm,cn,co,cp,cq,aS,f int32
d=0
aT=m.G0
b=aT-96
m.G0=b
if l0==d{goto n
}
if l1==0{goto f
}
ao= *_i32(a,uint32(l1))
if ao==0{goto f
}
c=l1
e=ao
t=d
u=d
v=d
w=d
x=d
y=d
z=d
A=d
B=d
C=d
D=d
E=d
F=d
G=d
H=d
I=d
J=d
K=d
L=d
N=d
O=d
P=d
Q=d
R=d
o:aU=int32(*_u8(a,uint32(e)))
switch aU-97{case 0:goto p
default:S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
case 4:goto q
case 8:goto r
case 11:goto s
case 12:goto t
case 15:goto u
case 18:goto v
case 19:goto w
case 21:goto x
}
c:ax=c+20
ay= *_i32(a,uint32(ax))
if ay!=0{c=ax
e=ay
t=S
u=T
v=U
w=V
x=W
y=X
z=Y
A=Z
B=aa
C=ab
D=ac
E=ad
F=g
G=h
H=i
I=j
J=k
K=l
L=n
N=o
O=p
P=q
Q=r
R=s
goto o
}
if h!=0{goto y
}
z:if j!=0{goto A
}
B:if k!=0{goto C
}
D:if g!=0{goto E
}
F: *_i32(a,uint32(l2))=l
if l!=0{goto G
}
H:if o!=0{goto I
}
J:if r!=0{goto K
}
L:if p!=0{goto M
}
N:if q!=0{goto O
}
P:if n!=0{goto Q
}
R:if s!=0{goto S
}
T:if i==0{goto g
}
aP=0
cj= *_i32(a,uint32(i)+4)
if cj!=4{f=aP
goto b
}
aQ= *_i32(a,uint32(i)+8)
ck= *_i32(a,uint32(l0)+100)
Fn18829(m,ck,9135325,1380)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(l0)+100)=0
if aQ!=0{goto U
}
h:cn= *_i32(a,uint32(l0)+92)
Fn17981(m,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(l0)+92)=0
cp= *_i32(a,uint32(l0)+96)
Fn18470(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l0)+96)=0
aS=1
V:if aS==0{f=aP
goto b
}
g:f=1
b:m.G0=b+96
return f
n:f=0
goto b
f: *_i32(a,uint32(l2))=0
goto g
d:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9112688,ae,8674054)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+80)=e
Fn17930(m,57,252,9040380,b+80)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
f=0
goto b
W:if u==0{S=t
T=c
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=c
goto c
}
ae=195
goto d
e:S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
x:a8=Fn37990(m,8743811,e+1)
a=m.M
if a8==0{goto W
}
goto e
w:a7=Fn37990(m,8600509,e+1)
a=m.M
if a7!=0{goto e
}
if v==0{S=t
T=u
U=c
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=c
s=R
goto c
}
ae=184
goto d
v:a3=int32(*_u8(a,uint32(e)+1))
switch a3-97{case 0:goto X
default:S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
case 4:goto Y
case 8:goto Z
}
u:a0=int32(*_u8(a,uint32(e)+1))
switch a0-97{case 0:goto aa
default:S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
case 17:goto ab
}
t:aZ=Fn37990(m,8455628,e+1)
a=m.M
if aZ!=0{goto e
}
if y==0{S=t
T=u
U=v
V=w
W=x
X=c
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=c
r=Q
s=R
goto c
}
ae=108
goto d
s:aY=Fn37990(m,8589816,e+1)
a=m.M
if aY!=0{goto e
}
if z==0{S=t
T=u
U=v
V=w
W=x
X=y
Y=c
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=c
q=P
r=Q
s=R
goto c
}
ae=97
goto d
r:aX=Fn37990(m,8661332,e+1)
a=m.M
if aX!=0{goto e
}
if A==0{S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=c
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=L
o=c
p=O
q=P
r=Q
s=R
goto c
}
ae=86
goto d
q:aW=Fn37990(m,8767426,e+1)
a=m.M
if aW!=0{goto e
}
if B==0{S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=c
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=K
n=c
o=N
p=O
q=P
r=Q
s=R
goto c
}
ae=75
goto d
p:ap=int32(*_u8(a,uint32(e)+1))
if ap!=100{goto ac
}
aV=int32(*_u8(a,uint32(e)+2))
aq=aV
ad:if aq!=0{goto e
}
if t==0{S=c
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=c
h=G
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
}
ae=64
goto d
ac:aq=100-ap
goto ad
ab:a2=Fn37990(m,8594315,e+2)
a=m.M
if a2!=0{goto e
}
if x==0{S=t
T=u
U=v
V=w
W=c
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=c
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
}
ae=134
goto d
aa:ar=int32(*_u8(a,uint32(e)+2))
if ar!=115{goto ae
}
as=int32(*_u8(a,uint32(e)+3))
if as!=115{goto af
}
a1=int32(*_u8(a,uint32(e)+4))
ah=a1
i:if ah!=0{goto e
}
if E==0{S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=c
g=F
h=c
i=H
j=I
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
}
ae=123
goto d
ae:ah=115-ar
goto i
af:ah=115-as
goto i
Z:av=int32(*_u8(a,uint32(e)+2))
if av!=122{goto ag
}
aw=int32(*_u8(a,uint32(e)+3))
if aw!=101{goto ah
}
a6=int32(*_u8(a,uint32(e)+4))
aj=a6
j:if aj!=0{goto e
}
if C==0{S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=c
ac=D
ad=E
g=F
h=G
i=H
j=I
k=J
l=c
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
}
ae=172
goto d
Y:a5=Fn37990(m,8510783,e+2)
a=m.M
if a5!=0{goto e
}
if w==0{S=t
T=u
U=v
V=c
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=D
ad=E
g=F
h=G
i=H
j=I
k=c
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
}
ae=161
goto d
X:at=int32(*_u8(a,uint32(e)+2))
if at!=108{goto ai
}
au=int32(*_u8(a,uint32(e)+3))
if au!=116{goto aj
}
a4=int32(*_u8(a,uint32(e)+4))
ai=a4
k:if ai!=0{goto e
}
if D==0{S=t
T=u
U=v
V=w
W=x
X=y
Y=z
Z=A
aa=B
ab=C
ac=c
ad=E
g=F
h=G
i=H
j=c
k=J
l=K
n=L
o=N
p=O
q=P
r=Q
s=R
goto c
}
ae=150
goto d
ai:ai=108-at
goto k
aj:ai=116-au
goto k
ag:aj=122-av
goto j
ah:aj=101-aw
goto j
a:return 0
y:bc= *_i32(a,uint32(h)+8)
if bc!=0{goto ak
}
al:f=0
goto b
am:bh= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0)+12)=bh
goto z
ak:az= *_i32(a,uint32(l0)+8)
if az!=0{goto an
}
ao:bf=Fn18914(m,h,l0+8,0,b+92)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto am
}
goto al
an:bd= *_i32(a,uint32(l0)+12)
Fn18831(m,az,bd,9135325,1270)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i64(a,uint32(l0)+8)=0
goto ao
A:bi= *_i32(a,uint32(j)+8)
if bi==0{goto l
}
aA= *_i32(a,uint32(l0)+16)
if aA!=0{goto ap
}
aq:bl=Fn18914(m,j,l0+16,0,b+92)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto l
}
aB= *_i32(a,uint32(b)+92)
if 7<uint32(aB){goto ar
}
Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9135325,1311,8497853)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+64)=8
Fn17930(m,57,112,8447390,b- -64)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(l0)+16)
Fn18829(m,bq,9135325,1326)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
l:f=0
goto b
ar: *_i32(a,uint32(l0)+20)=aB
goto B
ap:bj= *_i32(a,uint32(l0)+20)
Fn18831(m,aA,bj,9135325,1302)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
goto aq
C:bs= *_i32(a,uint32(k)+8)
if bs!=0{goto as
}
at:f=0
goto b
au:bx= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0)+28)=bx
goto D
as:aC= *_i32(a,uint32(l0)+24)
if aC!=0{goto av
}
aw:bv=Fn18914(m,k,l0+24,0,b+92)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{goto au
}
goto at
av:bt= *_i32(a,uint32(l0)+28)
Fn18831(m,aC,bt,9135325,1243)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i64(a,uint32(l0)+24)=0
goto aw
E:by= *_i32(a,uint32(g)+8)
if by!=0{goto ax
}
ay:f=0
goto b
az:bD= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0)+36)=bD
goto F
ax:aD= *_i32(a,uint32(l0)+32)
if aD!=0{goto aA
}
aB:bB=Fn18914(m,g,l0+32,0,b+92)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto az
}
goto ay
aA:bz= *_i32(a,uint32(l0)+36)
Fn18831(m,aD,bz,9135325,1340)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i64(a,uint32(l0)+32)=0
goto aB
G:aE=0
bE=Fn18900(m,l,b+92)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{f=aE
goto b
}
aF= *_i32(a,uint32(b)+92)
if!(uint32(aF)<=3){*_i32(a,uint32(l0)+4)=aF
goto H
}
Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9135325,1226,8823739)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(b)+48)=4
Fn17930(m,57,217,8447390,b+48)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
f=aE
goto b
I:aG=0
bJ=Fn18900(m,o,b+92)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{f=aG
goto b
}
aH= *_i32(a,uint32(b)+92)
if aH!=0{*_i32(a,uint32(l0)+40)=aH
goto J
}
Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9135325,1194,8455664)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+32)=1
Fn17930(m,57,123,8447390,b+32)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
f=aG
goto b
K:ak=0
bO=Fn18900(m,r,b+92)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{f=ak
goto b
}
al= *_i32(a,uint32(b)+92)
if al==0{goto aC
}
if 16777216<=uint32(al){goto aD
}
*_i32(a,uint32(l0)+52)=al
goto L
aC:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9135325,1156,8600401)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(b))=1
Fn17930(m,57,234,8447365,b)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
f=ak
goto b
aD:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9135325,1162,8600401)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(b)+16)=16777215
Fn17930(m,57,234,8447349,b+16)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
f=ak
goto b
M:aI=0
bW=Fn18900(m,p,b+92)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{f=aI
goto b
}
am= *_i32(a,uint32(b)+92)
bY=m.G0
af=bY-32
m.G0=af
if 16777216<=uint32(am){goto aE
}
if am==0{goto aF
}
*_i32(a,uint32(l0)+48)=am
an=1
m:m.G0=af+32
if an==0{f=aI
goto b
}
goto N
aE:Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9135325,1174,8589686)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(af))=16777215
Fn17930(m,57,104,8447321,af)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
an=0
goto m
aF:Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9135325,1180,8589686)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(af)+16)=1
Fn17930(m,57,104,8447335,af+16)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
an=0
goto m
O:aJ=0
b5=Fn18900(m,q,b+92)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5==0{f=aJ
goto b
}
aK= *_i32(a,uint32(b)+92)
b7=m.G0
ag=b7-16
m.G0=ag
if uint32(aK)<=7{goto aG
}
*_i32(a,uint32(l0)+44)=aK
aL=1
aH:m.G0=ag+16
if aL==0{f=aJ
goto b
}
goto P
aG:Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9135325,1208,8455719)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(ag))=8
Fn17930(m,57,235,8447390,ag)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aL=0
goto aH
Q:cb=Fn18900(m,n,b+92)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb!=0{cd= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0)+60)=base.B2i32(cd!=0)
goto R
}
f=0
goto b
S:aM=0
ce=Fn18900(m,s,b+92)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{f=aM
goto b
}
aN= *_i32(a,uint32(b)+92)
switch aN-16{case 0,3:goto aI
default:}
Fn17928(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn17929(m,9135325,1372,8740361)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17930(m,57,125,8742570,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aO=0
aJ:if aO==0{f=aM
goto b
}
goto T
aI: *_i32(a,uint32(l0)+56)=aN
aO=1
goto aJ
U:aR=Fn18840(m,aQ,9135325,1383)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(l0)+100)=aR
if aR==0{aS=0
goto V
}
goto h
goto h
}
func Fn22438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,b3,b4,r,e,b5,b6,b7,R,aH,aI,b8,aJ,aK,S,b9 int32
var ca,cb,cc,cd,aL,ce,cf,cg,ch,ci,cj,ck,cl,aM,cm,l int32
var T,aN,cn,co,cp,aO,cq,cr,aP,cs,aQ,A,ct,cu,cv,aR int32
var cw,aS,cx,U,cy,cz,aT,cA,cB,cC,aU,cD,cE,cF,cG,cH int32
var cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,aV,cS,cT,aW,aX,B int32
var cU,cV,cW,cX,cY,cZ,V,aY,C,W,c0,o,c1,aZ,c2,c3 int32
var a0,c4,c5,X,c6,c7,c8,a1,Y,D,a2,t,c9,da,db,dc int32
var dd,Z,de,a3,a4,df,E,F,G,dg,aa,dh,di,dj,a5,dk int32
var a6,a7,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,ab,dw,dx int32
var dy,dz,dA,dB,dC,ac,ad,a8,a9,u,ae,n,dD,dE,dF,ba int32
var dG,v,p,y,af,ag,ah,dH,bb,dI,ai,H,bc,bd,be,aj int32
var bf,bg,ak,al,bh,bi,am,an,bj,ao,ap,bk,aq,ar,bl,bm int32
var bn,bo,bp,bq,br,bs,dJ,as,bt,bu,at,bv,au,av,bw,aw int32
var ax,bx,ay,az,by,bz,aA,dK,dL,bA,aB,dM,bB,s,w,dN int32
var dO,aC,dP,I,bC,bD,b,bE,J,dQ,bF,dR,dS,dT,g,f int32
var dU,bG,q,dV,dW,dX,dY,dZ,d0,d1,d2,bH,bI,d3,d4,bJ int32
var d5,d6,bK,bL,d7,d8,bM,aD,K,z,d9,L,ea,eb,bN,bO int32
var ec,ed,ee,bP,bQ,ef,eg,eh,bR,bS,ei,ej,ek,N,bT,bU int32
var O,aE,bV,el,em,en,aF,bW,eo,ep,bX,eq,er,es,aG,et int32
var bY,P,Q,bZ,h,i,j,k,eu,ev,ew,ex,b0,ey,ez,eA int32
var eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,x,b1 int32
var eP,eQ,b2,eR,c int32
var eS int64
_=cu
d=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto p
}
r=m.G0
e=r+ -64
m.G0=e
b5= *_i32(a,uint32(l0)+8)
b6= *_i32(a,uint32(b5)+16)
b7=Fn17304(m,b6)
a=m.M
R=base.I32_div_s(b7+7,int32(8))
aH= *_i32(a,uint32(l0)+20)
if aH!=0{goto q
}
S=d
r:if l1==0{goto s
}
if uint32(l3)<uint32(R){goto t
}
if S!=0{goto u
}
eL= *_i32(a,uint32(l0)+8)
eM= *_i32(a,uint32(l0)+84)
eN=Fn19363(m,l5,l4,l1,eL,eM)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
x=eN
d:b1=0
if x<=b1{goto v
}
*_i32(a,uint32(l2))=x
w:c=1
b:m.G0=e- -64
return c
p:base.Wasm_trap_unreachable()
for{}
q:aI=Fn18082(m,aH)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aJ=0
if aJ<aI{goto x
}
aK=aJ
y:S=aK
goto r
a:return 0
x:aK=aI
goto y
s: *_i32(a,uint32(l2))=R
goto w
t:Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9129927,704,8406555)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(e)+4)=R
*_i32(a,uint32(e))=l3
Fn17930(m,57,179,8439409,e)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
c=d
goto b
u:if l5!=S{goto z
}
cf= *_i32(a,uint32(l0)+20)
cg=Fn18072(m,cf,9405447)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg!=0{goto A
}
cC= *_i32(a,uint32(l0)+84)
switch cC-1{case 0:goto B
default:case 4:goto C
case 5:goto D
}
Fn17928(m)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
Fn17929(m,9129927,816,8406555)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
Fn17930(m,57,168,9025251,0)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
c=d
goto b
z:Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9129927,711,8406555)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aL=0
Fn17930(m,57,166,aL,aL)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
c=d
goto b
A:ci= *_i32(a,uint32(l0)+84)
if ci!=1{goto E
}
aM= *_i32(a,uint32(l0)+8)
cm=m.G0
l=cm-32
m.G0=l
*_i32(a,uint32(l)+20)=4
*_i32(a,uint32(l)+24)=l4
*_i32(a,uint32(l)+16)=l5
T=0
aN=Fn17107(m,l+16,T)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(aM)+16)
cp=Fn17304(m,co)
a=m.M
aO=base.I32_div_s(cp+7,int32(8))
if aO-11<aN{goto F
}
aQ=aO+1
A=Fn18826(m,aQ,9122967,43)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if A==0{U=T
goto j
}
*_i32(a,uint32(l)+12)=A
cu=Fn17107(m,l+16,l+12)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aR=Fn19363(m,aN,A,l1,aM,1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if aR<=0{goto G
}
*_i32(a,uint32(r+-4))=aR
aS=1
H:Fn18831(m,A,aQ,9122967,54)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
U=aS
j:m.G0=l+32
if U<=0{goto I
}
cB= *_i32(a,uint32(e)+60)
x=cB
goto d
E:Fn17928(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn17929(m,9129927,720,8406555)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn17930(m,57,168,9405412,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
c=d
goto b
F:Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9122967,40,9279283)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aP=0
Fn17930(m,4,112,aP,aP)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
U=T
goto j
G:aS=0
goto H
I:Fn17928(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn17929(m,9129927,728,8406555)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aT=0
Fn17930(m,57,524292,aT,aT)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
c=d
goto b
D:a6= *_i32(a,uint32(l0)+152)
if a6== -1{goto f
}
a7= *_i32(a,uint32(l0)+148)
if a7== -1{goto J
}
ab=a7
K:if ab<0{goto f
}
dw= *_i32(a,uint32(l0)+152)
if dw<=ab{goto f
}
Fn17928(m)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
Fn17929(m,9129927,785,8406555)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
eS= *_i64(a,uint32(l0)+148)
*_i64(a,uint32(e)+48)=base.I64_rotl(eS,int64(32))
Fn17930(m,57,172,9098170,r+-16)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
c=d
goto b
B:V= *_i32(a,uint32(l0)+28)
aY=r+ -4
C= *_i32(a,uint32(l0)+8)
W=0
c0=m.G0
o=c0-16
m.G0=o
*_i32(a,uint32(o)+12)=W
*_i32(a,uint32(o)+8)=W
c1= *_i32(a,uint32(C)+12)
aZ= *_i32(a,uint32(c1)+44)
if aZ!=0{goto L
}
if V==114{goto M
}
c7=Fn22429(m,o+8,o+12,V,l4,l5)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
a1= *_i32(a,uint32(o)+12)
Y= *_i32(a,uint32(o)+8)
if c7==0{goto N
}
D=Y
a2=Y
t=a1
O:c9= *_i32(a,uint32(C)+16)
da=Fn17304(m,c9)
a=m.M
db=base.I32_div_s(da+7,int32(8))
if uint32(db)<uint32(t+11){goto P
}
a3=1
a4=Fn19363(m,t,a2,l1,C,a3)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if a4<=0{goto Q
}
*_i32(a,uint32(aY))=a4
E=D
F=a3
G=t
g:Fn18831(m,E,G,9125875,331)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
aa=F
k:m.G0=o+16
if 0<aa{goto R
}
Fn17928(m)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn17929(m,9129927,759,8406555)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
a5=0
Fn17930(m,57,524292,a5,a5)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
c=d
goto b
C:aU=l5+1
cD= *_i32(a,uint32(l0)+8)
cE= *_i32(a,uint32(cD)+16)
cF=Fn17304(m,cE)
a=m.M
cG=base.I32_div_s(cF+7,int32(8))
if uint32(cG)<=uint32(l5){goto S
}
cO=Fn22533(m,l0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO==0{goto T
}
if l5!=0{goto U
}
V:aW= *_i32(a,uint32(l0)+28)
switch aW-672{case 0:goto W
case 1:goto X
case 2:goto Y
default:}
if aW!=64{goto Z
}
aX=51
aa:B=aX
h:cU= *_i32(a,uint32(l0)+164)
*_u8(a,uint32(cU+l5))=uint8(B)
cV= *_i32(a,uint32(l0)+164)
cW= *_i32(a,uint32(l0)+8)
cX=Fn19363(m,aU,cV,l1,cW,5)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
Fn22534(m,l0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
x=cX
goto d
S:Fn17928(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
Fn17929(m,9129927,738,8406555)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(l0)+8)
cK= *_i32(a,uint32(cJ)+16)
cL=Fn17304(m,cK)
a=m.M
cM=base.I32_div_s(cL+7,int32(8))
*_i32(a,uint32(e)+20)=aU
*_i32(a,uint32(e)+16)=cM
Fn17930(m,57,171,9104387,r+-48)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
c=d
goto b
T:Fn17928(m)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn17929(m,9129927,744,8406555)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aV=0
Fn17930(m,57,524345,aV,aV)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
c=d
goto b
U:cT= *_i32(a,uint32(l0)+164)
base.MemoryCopy(m,cT,l4,l5)
goto V
Y:B=53
goto h
X:B=54
goto h
W:B=52
goto h
Z:aX= -1
goto aa
L:c2=m.T0[aZ].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,V,l4,l5,l1,aY,C)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
aa=base.B2i32(0<c2)
goto k
N:E=Y
F=0
G=a1
goto g
M:a0=36
if l5==a0{D=W
a2=l4
t=a0
goto O
}
Fn17928(m)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn17929(m,9125875,307,8750580)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
X=0
Fn17930(m,4,131,X,X)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
aa=X
goto k
P:Fn17928(m)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn17929(m,9125875,319,8750580)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Z=0
Fn17930(m,4,112,Z,Z)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
E=D
F=Z
G=t
goto g
Q:E=D
F=0
G=t
goto g
R:dh= *_i32(a,uint32(e)+60)
x=dh
goto d
f:dA=Fn22533(m,l0)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA==0{c=d
goto b
}
dC= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(e)+60)=dC
ac= *_i32(a,uint32(l0)+8)
ad= *_i32(a,uint32(l0)+164)
a8= *_i32(a,uint32(l0)+88)
a9=r+ -4
u= *_i32(a,uint32(a9))
ae= *_i32(a,uint32(l0)+20)
n=Fn18082(m,ae)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if n<=0{bY=u
goto l
}
switch u+4{case 0:goto ab
default:case 2:goto ac
case 3:v=u
p=n
goto e
}
if-5<u{goto ad
}
Fn17928(m)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn17929(m,9122738,216,9418239)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
ba=0
Fn17930(m,4,136,ba,ba)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
P=u
Q=0
i:bZ=0
h=P
i=bZ
j=Q
k=bZ
c:Fn17985(m,k)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
Fn18831(m,i,h,9122738,287)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if j==0{goto ae
}
ez= *_i32(a,uint32(l0)+8)
eA= *_i32(a,uint32(ez)+16)
eB=Fn17304(m,eA)
a=m.M
eC=base.I32_div_s(eB+7,int32(8))
eD= *_i32(a,uint32(l0)+164)
eE= *_i32(a,uint32(l0)+8)
eF=Fn19363(m,eC,eD,l1,eE,3)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
Fn22534(m,l0)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
x=eF
goto d
J:dl= *_i32(a,uint32(l0)+20)
dm=Fn18082(m,dl)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if!(dm<a6){dv= *_i32(a,uint32(l0)+148)
ab=dv
goto K
}
Fn17928(m)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn17929(m,9129927,773,8406555)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(l0)+152)
dr= *_i32(a,uint32(l0)+20)
ds=Fn18082(m,dr)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
*_i32(a,uint32(e)+36)=ds
*_i32(a,uint32(e)+32)=dq
Fn17930(m,57,172,9097233,r+-32)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
c=d
goto b
l:P=bY
Q=0
goto i
e:y= *_i32(a,uint32(ac)+16)
af=0
ag= *_i32(a,uint32(y)+4)
ah=ag-1
dH=int32(*_u8(a,uint32(y)+16))
if dH&4!=0{goto af
}
if ag==0{goto ag
}
dJ= *_i32(a,uint32(y))
as= *_i32(a,uint32(dJ+ah<<2))
bt=0
bu=16
at=int32(uint32(as)>>(uint(bu)%32))
if at!=0{goto ah
}
bv=bt
ai:if at!=0{goto aj
}
au=as
ak:av=int32(uint32(au)>>8)
if av!=0{goto al
}
bw=0
am:if av!=0{goto an
}
aw=au
ao:ax=int32(uint32(aw)>>4)
if ax!=0{goto ap
}
bx=0
aq:if ax!=0{goto ar
}
ay=aw
as:az=int32(uint32(ay)>>2)
if az!=0{goto at
}
by=0
au:if az!=0{goto av
}
bz=ay
aw:aA=ah<<5|base.B2i32(as!=bt)|bv|bw|bx|by+base.B2i32(1<uint32(bz))
m:dK= *_i32(a,uint32(ac)+16)
dL=Fn17304(m,dK)
a=m.M
bA=base.I32_div_s(dL+7,int32(8))
aB=(aA-1)&7
if aB==0{goto ax
}
s=ad
w=bA
ay:if w<n+2{goto az
}
I=w-n-2
if p== -3{goto aA
}
if I<p{goto aB
}
b=p
aC:bE=0
if b<=bE{g=bE
goto n
}
J=Fn18826(m,b,9122738,239)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if J==0{bY=b
goto l
}
bF=0
dR= *_i32(a,uint32(ac)+4)
dS=Fn19282(m,dR,J,b,bF)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if 0<dS{g=J
goto n
}
h=b
i=J
j=bF
k=0
goto c
ac:v= -1
p= -3
goto e
ab:v=n
p= -3
goto e
ad:v= -1
p=u
goto e
af:bb= *_i32(a,uint32(y)+8)
if 0<bb{goto aD
}
br=af
aE:if ag!=0{goto aF
}
bs=0
aG:aA=bs
goto m
aD:dI= *_i32(a,uint32(y))
ai=dI
H=ah
bc=af
bd=bb
be=af
aH:if H!=0{goto aI
}
aj= -1
aJ:bf=0
bg=16
ak= *_i32(a,uint32(ai))
al=int32(uint32(ak)>>(uint(bg)%32))
if al!=0{goto aK
}
bh=bf
aL:bi=0
if al!=0{goto aM
}
am=ak
aN:an=int32(uint32(am)>>8)
if an!=0{goto aO
}
bj=bi
aP:if an!=0{goto aQ
}
ao=am
aR:ap=int32(uint32(ao)>>4)
if ap!=0{goto aS
}
bk=0
aT:if ap!=0{goto aU
}
aq=ao
aV:ar=int32(uint32(aq)>>2)
if ar!=0{goto aW
}
bl=0
aX:if ar!=0{goto aY
}
bm=aq
aZ:if H!=0{goto a0
}
bn=bh|base.B2i32(ak!=bi)|bj|bk|bl+base.B2i32(1<uint32(bm))
a1:bo=(aj^-1)&32+bc+bn
bp=1
bq=bd-bp
if bq!=0{ai=ai+4
H=H-bp
bc=bo
bd=bq
be=aj
goto aH
}
br=bo
goto aE
aI:aj=be
goto aJ
aK:bh=bg
goto aL
aM:am=al
goto aN
aO:bj=8
goto aP
aQ:ao=an
goto aR
aS:bk=4
goto aT
aU:aq=ap
goto aV
aW:bl=2
goto aX
aY:bm=ar
goto aZ
a0:bn=bf
goto a1
aF:bs=br
goto aG
ag:aA=0
goto m
ah:bv=bu
goto ai
aj:au=at
goto ak
al:bw=8
goto am
an:aw=av
goto ao
ap:bx=4
goto aq
ar:ay=ax
goto as
at:by=2
goto au
av:bz=az
goto aw
ax:dM=0
*_u8(a,uint32(ad))=uint8(dM)
bB=1
s=ad+bB
w=bA-bB
goto ay
az:Fn17928(m)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
Fn17929(m,9122738,227,9418239)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
aC=0
Fn17930(m,4,110,aC,aC)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
P=p
Q=aC
goto i
aB:Fn17928(m)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn17929(m,9122738,235,9418239)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
aG=0
Fn17930(m,4,110,aG,aG)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
P=p
Q=aG
goto i
aA:if I<v{goto a2
}
bC=v
a3:if v<0{goto a4
}
bD=bC
a5:b=bD
goto aC
a2:bC=I
goto a3
a4:bD=I
goto a5
n:f=Fn17984(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if f==0{goto a6
}
q=0
dV=Fn17991(m,f,ae)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV==0{h=b
i=g
j=q
k=f
goto c
}
dX=Fn17992(m,f,24343652,8)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX==0{h=b
i=g
j=q
k=f
goto c
}
dZ=Fn17992(m,f,l4,n)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{h=b
i=g
j=q
k=f
goto c
}
if b!=0{goto a7
}
a8:bH=w+(n^ -1)
bI=s+bH
d3=Fn17994(m,f,bI,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3==0{h=b
i=g
j=q
k=f
goto c
}
if a8!=0{goto a9
}
bJ=ae
ba:d5=Fn19397(m,s,bH,bI,n,bJ)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if d5!=0{h=b
i=g
j=q
k=f
goto c
}
bK=s+(w-(b+n))
bL=bK-2
d7=int32(*_u8(a,uint32(bL)))
d8=d7^1
*_u8(a,uint32(bL))=uint8(d8)
if b<=0{goto o
}
bM=b&3
aD=bK-1
if 4<=uint32(b){goto bb
}
bT=aD
bU=q
bc:O=bT
aE=g+bU
bV=bM
bd:el=int32(*_u8(a,uint32(O)))
em=int32(*_u8(a,uint32(aE)))
en=el^em
*_u8(a,uint32(O))=uint8(en)
aF=1
bW=bV-aF
if bW!=0{O=O+aF
aE=aE+aF
bV=bW
goto bd
}
o:if aB!=0{goto be
}
bf:bX=1
eq=188
*_u8(a,uint32(s+w-bX))=uint8(eq)
*_i32(a,uint32(a9))=b
h=b
i=g
j=bX
k=f
goto c
a6:bG=0
h=b
i=g
j=bG
k=bG
goto c
a7:d1=Fn17992(m,f,g,b)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if d1==0{h=b
i=g
j=q
k=f
goto c
}
goto a8
a9:bJ=a8
goto ba
bb:K=q
bg:z=aD+K
d9=int32(*_u8(a,uint32(z)))
L=g+K
ea=int32(*_u8(a,uint32(L)))
eb=d9^ea
*_u8(a,uint32(z))=uint8(eb)
bN=1
bO=z+bN
ec=int32(*_u8(a,uint32(bO)))
ed=int32(*_u8(a,uint32(L+bN)))
ee=ec^ed
*_u8(a,uint32(bO))=uint8(ee)
bP=2
bQ=z+bP
ef=int32(*_u8(a,uint32(bQ)))
eg=int32(*_u8(a,uint32(L+bP)))
eh=ef^eg
*_u8(a,uint32(bQ))=uint8(eh)
bR=3
bS=z+bR
ei=int32(*_u8(a,uint32(bS)))
ej=int32(*_u8(a,uint32(L+bR)))
ek=ei^ej
*_u8(a,uint32(bS))=uint8(ek)
N=K+4
if b&2147483644!=N{K=N
goto bg
}
if bM==0{goto o
}
bT=aD+N
bU=N
goto bc
be:eo=int32(*_u8(a,uint32(s)))
ep=eo&int32(base.Ui32(int32(255))>>(uint(8-aB)%32))
*_u8(a,uint32(s))=uint8(ep)
goto bf
ae:Fn17928(m)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
Fn17929(m,9129927,803,8406555)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
b0=0
Fn17930(m,57,524292,b0,b0)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
c=d
goto b
v:Fn17928(m)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn17929(m,9129927,829,8406555)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
b2=0
Fn17930(m,57,524292,b2,b2)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
c=b1
goto b
}
func Fn22690(m*base.Module,l0 int32,l1 int32){a:=m.M
var ar,as,at,au,av,j,aw,ax,k,c8,ay,c9,az,aA,l,aB int32
var aC,n,aD,aE,aF,o,aG,aH,p,aI,aJ,q,aK,aL,b,aM int32
var aN,aO,r,aP,aQ,s,da,aR,db,aS,aT,t,aU,aV,u,aW int32
var aX,aY,v,aZ,a0,w,a1,a2,x,a3,a4,c,a5,a6,a7,y int32
var a8,a9,z,dc,ba,dd,bb,bc,A,bd,be,B,bf,bg,bh,C int32
var bi,bj,D,bk,bl,E,bm,bn,d,bo,bp,bq,F,br,bs,G int32
var de,bt,df,bu,bv,H,bw,bx,I,by,bz,bA,J,bB,bC,K int32
var bD,bE,L,bF,bG,e,bH,bI,bJ,N,bK,bL,O,dg,bM,dh int32
var bN,bO,P,bP,bQ,Q,bR,bS,bT,R,bU,bV,S,bW,bX,T int32
var bY,bZ,f,b0,b1,b2,U,b3,b4,V,di,b5,dj,b6,b7,W int32
var b8,b9,X,ca,cb,cc,Y,cd,ce,Z,cf,cg,aa,ch,ci,g int32
var cj,ck,cl,ab,cm,cn,ac,dk,co,dl,cp,cq,ad,cr,cs,ae int32
var ct,cu,cv,af,cw,cx,ag,cy,cz,ah,cA,cB,h,cC,cD,cE int32
var ai,cF,cG,aj,dm,cH,dn,cI,cJ,ak,cK,cL,al,cM,cN,cO int32
var am,cP,cQ,an,cR,cS,ao,cT,cU,i,cV,cW,cX,ap,cY,cZ int32
var c0,do,dp,c1,c2,aq,c3,c4,c5,c6,c7 int32
ar= *_i32(a,uint32(l0)+4)
as=16
at= *_i32(a,uint32(l1))
au= *_i32(a,uint32(l0))
av=int32(uint32(au)>>(uint(as)%32))
j=at*av
if j!=0{aw=16
ax=j&65535-int32(uint32(j)>>(uint(aw)%32))
k=ax-int32(uint32(ax)>>(uint(aw)%32))
}else{k=1-(av+at)
}
c8= *_i32(a,uint32(l1)+8)
ay=c8+int32(uint32(ar)>>(uint(as)%32))
c9= *_i32(a,uint32(l1)+4)
az= *_i32(a,uint32(l1)+12)
aA=ar&65535
l=az*aA
if l!=0{aB=16
aC=l&65535-int32(uint32(l)>>(uint(aB)%32))
n=aC-int32(uint32(aC)>>(uint(aB)%32))
}else{n=1-(az+aA)
}
aD=c9+au
aE= *_i32(a,uint32(l1)+16)
aF=(k^ay)&65535
o=aE*aF
if o!=0{aG=16
aH=o&65535-int32(uint32(o)>>(uint(aG)%32))
p=aH-int32(uint32(aH)>>(uint(aG)%32))
}else{p=1-(aE+aF)
}
aI=(n^aD+p)&65535
aJ= *_i32(a,uint32(l1)+20)
q=aI*aJ
if q!=0{aK=16
aL=q&65535-int32(uint32(q)>>(uint(aK)%32))
b=aL-int32(uint32(aL)>>(uint(aK)%32))
}else{b=1-(aI+aJ)
}
aM=b+p
aN=(b^k)&65535
aO= *_i32(a,uint32(l1)+24)
r=aN*aO
if r!=0{aP=16
aQ=r&65535-int32(uint32(r)>>(uint(aP)%32))
s=aQ-int32(uint32(aQ)>>(uint(aP)%32))
}else{s=1-(aN+aO)
}
da= *_i32(a,uint32(l1)+32)
aR=da+(aM^aD)
db= *_i32(a,uint32(l1)+28)
aS= *_i32(a,uint32(l1)+36)
aT=(aM^n)&65535
t=aS*aT
if t!=0{aU=16
aV=t&65535-int32(uint32(t)>>(uint(aU)%32))
u=aV-int32(uint32(aV)>>(uint(aU)%32))
}else{u=1-(aS+aT)
}
aW=b^ay+db
aX= *_i32(a,uint32(l1)+40)
aY=(s^aR)&65535
v=aX*aY
if v!=0{aZ=16
a0=v&65535-int32(uint32(v)>>(uint(aZ)%32))
w=a0-int32(uint32(a0)>>(uint(aZ)%32))
}else{w=1-(aX+aY)
}
a1=(u^aW+w)&65535
a2= *_i32(a,uint32(l1)+44)
x=a1*a2
if x!=0{a3=16
a4=x&65535-int32(uint32(x)>>(uint(a3)%32))
c=a4-int32(uint32(a4)>>(uint(a3)%32))
}else{c=1-(a1+a2)
}
a5=c+w
a6=(c^s)&65535
a7= *_i32(a,uint32(l1)+48)
y=a6*a7
if y!=0{a8=16
a9=y&65535-int32(uint32(y)>>(uint(a8)%32))
z=a9-int32(uint32(a9)>>(uint(a8)%32))
}else{z=1-(a6+a7)
}
dc= *_i32(a,uint32(l1)+56)
ba=dc+(a5^aW)
dd= *_i32(a,uint32(l1)+52)
bb= *_i32(a,uint32(l1)+60)
bc=(a5^u)&65535
A=bb*bc
if A!=0{bd=16
be=A&65535-int32(uint32(A)>>(uint(bd)%32))
B=be-int32(uint32(be)>>(uint(bd)%32))
}else{B=1-(bb+bc)
}
bf=c^aR+dd
bg= *_i32(a,uint32(l1)+64)
bh=(z^ba)&65535
C=bg*bh
if C!=0{bi=16
bj=C&65535-int32(uint32(C)>>(uint(bi)%32))
D=bj-int32(uint32(bj)>>(uint(bi)%32))
}else{D=1-(bg+bh)
}
bk=(B^bf+D)&65535
bl= *_i32(a,uint32(l1)+68)
E=bk*bl
if E!=0{bm=16
bn=E&65535-int32(uint32(E)>>(uint(bm)%32))
d=bn-int32(uint32(bn)>>(uint(bm)%32))
}else{d=1-(bk+bl)
}
bo=d+D
bp=(d^z)&65535
bq= *_i32(a,uint32(l1)+72)
F=bp*bq
if F!=0{br=16
bs=F&65535-int32(uint32(F)>>(uint(br)%32))
G=bs-int32(uint32(bs)>>(uint(br)%32))
}else{G=1-(bp+bq)
}
de= *_i32(a,uint32(l1)+80)
bt=de+(bo^bf)
df= *_i32(a,uint32(l1)+76)
bu= *_i32(a,uint32(l1)+84)
bv=(bo^B)&65535
H=bu*bv
if H!=0{bw=16
bx=H&65535-int32(uint32(H)>>(uint(bw)%32))
I=bx-int32(uint32(bx)>>(uint(bw)%32))
}else{I=1-(bu+bv)
}
by=d^ba+df
bz= *_i32(a,uint32(l1)+88)
bA=(G^bt)&65535
J=bz*bA
if J!=0{bB=16
bC=J&65535-int32(uint32(J)>>(uint(bB)%32))
K=bC-int32(uint32(bC)>>(uint(bB)%32))
}else{K=1-(bz+bA)
}
bD=(I^by+K)&65535
bE= *_i32(a,uint32(l1)+92)
L=bD*bE
if L!=0{bF=16
bG=L&65535-int32(uint32(L)>>(uint(bF)%32))
e=bG-int32(uint32(bG)>>(uint(bF)%32))
}else{e=1-(bD+bE)
}
bH=e+K
bI=(e^G)&65535
bJ= *_i32(a,uint32(l1)+96)
N=bI*bJ
if N!=0{bK=16
bL=N&65535-int32(uint32(N)>>(uint(bK)%32))
O=bL-int32(uint32(bL)>>(uint(bK)%32))
}else{O=1-(bI+bJ)
}
dg= *_i32(a,uint32(l1)+104)
bM=dg+(bH^by)
dh= *_i32(a,uint32(l1)+100)
bN= *_i32(a,uint32(l1)+108)
bO=(bH^I)&65535
P=bN*bO
if P!=0{bP=16
bQ=P&65535-int32(uint32(P)>>(uint(bP)%32))
Q=bQ-int32(uint32(bQ)>>(uint(bP)%32))
}else{Q=1-(bN+bO)
}
bR=e^bt+dh
bS= *_i32(a,uint32(l1)+112)
bT=(O^bM)&65535
R=bS*bT
if R!=0{bU=16
bV=R&65535-int32(uint32(R)>>(uint(bU)%32))
S=bV-int32(uint32(bV)>>(uint(bU)%32))
}else{S=1-(bS+bT)
}
bW=(Q^bR+S)&65535
bX= *_i32(a,uint32(l1)+116)
T=bW*bX
if T!=0{bY=16
bZ=T&65535-int32(uint32(T)>>(uint(bY)%32))
f=bZ-int32(uint32(bZ)>>(uint(bY)%32))
}else{f=1-(bW+bX)
}
b0=f+S
b1=(f^O)&65535
b2= *_i32(a,uint32(l1)+120)
U=b1*b2
if U!=0{b3=16
b4=U&65535-int32(uint32(U)>>(uint(b3)%32))
V=b4-int32(uint32(b4)>>(uint(b3)%32))
}else{V=1-(b1+b2)
}
di= *_i32(a,uint32(l1)+128)
b5=di+(b0^bR)
dj= *_i32(a,uint32(l1)+124)
b6= *_i32(a,uint32(l1)+132)
b7=(b0^Q)&65535
W=b6*b7
if W!=0{b8=16
b9=W&65535-int32(uint32(W)>>(uint(b8)%32))
X=b9-int32(uint32(b9)>>(uint(b8)%32))
}else{X=1-(b6+b7)
}
ca=f^bM+dj
cb= *_i32(a,uint32(l1)+136)
cc=(V^b5)&65535
Y=cb*cc
if Y!=0{cd=16
ce=Y&65535-int32(uint32(Y)>>(uint(cd)%32))
Z=ce-int32(uint32(ce)>>(uint(cd)%32))
}else{Z=1-(cb+cc)
}
cf=(X^ca+Z)&65535
cg= *_i32(a,uint32(l1)+140)
aa=cf*cg
if aa!=0{ch=16
ci=aa&65535-int32(uint32(aa)>>(uint(ch)%32))
g=ci-int32(uint32(ci)>>(uint(ch)%32))
}else{g=1-(cf+cg)
}
cj=g+Z
ck=(g^V)&65535
cl= *_i32(a,uint32(l1)+144)
ab=ck*cl
if ab!=0{cm=16
cn=ab&65535-int32(uint32(ab)>>(uint(cm)%32))
ac=cn-int32(uint32(cn)>>(uint(cm)%32))
}else{ac=1-(ck+cl)
}
dk= *_i32(a,uint32(l1)+152)
co=dk+(cj^ca)
dl= *_i32(a,uint32(l1)+148)
cp= *_i32(a,uint32(l1)+156)
cq=(cj^X)&65535
ad=cp*cq
if ad!=0{cr=16
cs=ad&65535-int32(uint32(ad)>>(uint(cr)%32))
ae=cs-int32(uint32(cs)>>(uint(cr)%32))
}else{ae=1-(cp+cq)
}
ct=g^b5+dl
cu= *_i32(a,uint32(l1)+160)
cv=(ac^co)&65535
af=cu*cv
if af!=0{cw=16
cx=af&65535-int32(uint32(af)>>(uint(cw)%32))
ag=cx-int32(uint32(cx)>>(uint(cw)%32))
}else{ag=1-(cu+cv)
}
cy=(ae^ct+ag)&65535
cz= *_i32(a,uint32(l1)+164)
ah=cy*cz
if ah!=0{cA=16
cB=ah&65535-int32(uint32(ah)>>(uint(cA)%32))
h=cB-int32(uint32(cB)>>(uint(cA)%32))
}else{h=1-(cy+cz)
}
cC=h+ag
cD=(h^ac)&65535
cE= *_i32(a,uint32(l1)+168)
ai=cD*cE
if ai!=0{cF=16
cG=ai&65535-int32(uint32(ai)>>(uint(cF)%32))
aj=cG-int32(uint32(cG)>>(uint(cF)%32))
}else{aj=1-(cD+cE)
}
dm= *_i32(a,uint32(l1)+176)
cH=dm+(cC^ct)
dn= *_i32(a,uint32(l1)+172)
cI= *_i32(a,uint32(l1)+180)
cJ=(cC^ae)&65535
ak=cI*cJ
if ak!=0{cK=16
cL=ak&65535-int32(uint32(ak)>>(uint(cK)%32))
al=cL-int32(uint32(cL)>>(uint(cK)%32))
}else{al=1-(cI+cJ)
}
cM=h^co+dn
cN= *_i32(a,uint32(l1)+184)
cO=(aj^cH)&65535
am=cN*cO
if am!=0{cP=16
cQ=am&65535-int32(uint32(am)>>(uint(cP)%32))
an=cQ-int32(uint32(cQ)>>(uint(cP)%32))
}else{an=1-(cN+cO)
}
cR=(al^cM+an)&65535
cS= *_i32(a,uint32(l1)+188)
ao=cR*cS
if ao!=0{cT=16
cU=ao&65535-int32(uint32(ao)>>(uint(cT)%32))
i=cU-int32(uint32(cU)>>(uint(cT)%32))
}else{i=1-(cR+cS)
}
cV=i+an
cW=(i^aj)&65535
cX= *_i32(a,uint32(l1)+192)
ap=cW*cX
if ap!=0{cY=16
cZ=ap&65535-int32(uint32(ap)>>(uint(cY)%32))
c0=cZ-int32(uint32(cZ)>>(uint(cY)%32))
}else{c0=1-(cW+cX)
}
do= *_i32(a,uint32(l1)+200)
dp= *_i32(a,uint32(l1)+196)
c1= *_i32(a,uint32(l1)+204)
c2=(cV^al)&65535
aq=c1*c2
if aq!=0{c3=16
c4=aq&65535-int32(uint32(aq)>>(uint(c3)%32))
c5=c4-int32(uint32(c4)>>(uint(c3)%32))
}else{c5=1-(c2+c1)
}
c6=65535
c7=16
*_i32(a,uint32(l0)+4)=c5&c6|(do+(i^cH))<<(uint(c7)%32)
*_i32(a,uint32(l0))=(dp+(cV^cM))&c6|c0<<(uint(c7)%32)
return
}
func Fn24184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var X,aL,aM,aN,Y,p,g,aO,aP,aQ,aR,aS,Z,aT,aU,aV int32
var q,aW,aX,aY,aZ,a0,a1,E,a2,a3,a4,F,a5,a6,aa,a7 int32
var a8,b,a9,ba,bb,bc,ab,bd,be,bf,r,bg,bh,bi,bj,bk int32
var G,bl,bm,bn,H,bo,bp,bq,br,j,I,J,K,ac,ad,s int32
var L,ae,bs,bt,bu,t,af,u,ag,N,O,v,f,ah,bv,e int32
var bw,ai,bx,by,bz,bA,bB,bC,aj,ak,bD,bE,bF,bG,bH,bI int32
var al,bJ,bK,bL,bM,bN,am,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX,bY,bZ,b0,an,ao,b1,b2,b3,b4,ap,b5,b6,b7,b8,b9 int32
var k,w,h,P,aq,ar,as,x,at,ca,Q,R,S,y,au,l int32
var z,A,T,av,cb,cc,B,U,aw,cd,ce,C,V,ax,cf,cg int32
var D,W,ay,ch,ci,cj,ck,cl,cm,cn,az,co,i,aA,aB,c int32
var d,cp,n,o,aC,cq int32
var aD,aE,aF,aG,aH,aI,aJ,aK int64
_,_=a3,bm
X=0
aL=m.G0
aM=m.G4
if aL-aM<65536{goto u
}
aN=m.G0
m.G0=aN-32
Y=1
if l2&Y==0{goto v
}
aC=Y
w:cq=m.G0
m.G0=cq+32
return aC
u:base.Wasm_trap_unreachable()
for{}
v:p=0
g=7
aO=Fn22857(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
if aO!=0{goto x
}
aR= *(*int32)(unsafe.Add(a,_consts[101]))
if aR!=0{goto y
}
a6= *(*int32)(unsafe.Add(a,_consts[102]))
aa=m.T0[a6].(func(*base.Module,int32)int32)(m,180)
a=m.M
a7=m.ExcPending
if a7!=0{goto c
}
if aa!=0{b=aa
goto f
}
Fn24185(m,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto c
}
n=p
o=g
d: *_i32(a,uint32(l3))=n
aC=o
goto w
c:return 0
x:Fn24185(m,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
n=p
o=g
goto d
b:Fn24185(m,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto c
}
n=p
o=d
goto d
f:base.MemoryFill(m,b,int32(0),int32(180))
*_i64(a,uint32(b)+132)=4294967360
a9=Fn22857(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto c
}
if a9!=0{goto g
}
bb= *(*int32)(unsafe.Add(a,_consts[101]))
if bb!=0{goto z
}
bp= *(*int32)(unsafe.Add(a,_consts[102]))
bq=m.T0[bp].(func(*base.Module,int32)int32)(m,64)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
j=bq
m: *_i32(a,uint32(b)+128)=j
I=8707406
if j==0{u=I
goto h
}
if l2<=0{u=I
goto h
}
J=I
K=X
A:ac=l1+K<<2
ad= *_i32(a,uint32(ac))
if ad==0{t=J
goto i
}
s=0
B:L=int32(*_u8(a,uint32(s+ad)))
ae=int32(*_u8(a,uint32(s)+uint32(_consts[103])))
if L==ae{goto C
}
bt=int32(*_u8(a,uint32(L)+uint32(_consts[104])))
bu=int32(*_u8(a,uint32(ae)+uint32(_consts[104])))
if bt!=bu{t=J
goto i
}
D:s=s+1
goto B
y:aS= *(*int32)(unsafe.Add(a,_consts[105]))
Z=m.T0[aS].(func(*base.Module,int32)int32)(m,180)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
aU= *(*int32)(unsafe.Add(a,_consts[106]))
if uint32(aU)<=179{goto E
}
F:aD= *(*int64)(unsafe.Add(a,_consts[107]))
if aD<=0{goto j
}
aE=base.I64_extend_i32_s(Z)
aF=int64(*(*uint32)(unsafe.Add(a,_consts[108])))
if aD-aE<=aF{goto G
}
*(*int32)(unsafe.Add(a,_consts[109]))=0
j:aV= *(*int32)(unsafe.Add(a,_consts[102]))
q=m.T0[aV].(func(*base.Module,int32)int32)(m,Z)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
if q==0{goto H
}
aY= *(*int32)(unsafe.Add(a,_consts[110]))
aZ=m.T0[aY].(func(*base.Module,int32)int32)(m,q)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
a1= *(*int32)(unsafe.Add(a,_consts[108]))
E=aZ+a1
*(*int32)(unsafe.Add(a,_consts[108]))=E
a2= *(*int32)(unsafe.Add(a,_consts[111]))
if uint32(a2)<uint32(E){goto I
}
J:a3=28166884
a4= *(*int32)(unsafe.Add(a,_consts[112]))
F=a4+1
*(*int32)(unsafe.Add(a,_consts[112]))=F
a5= *(*int32)(unsafe.Add(a,_consts[113]))
if uint32(F)<=uint32(a5){b=q
goto f
}
*(*int32)(unsafe.Add(a,_consts[113]))=F
b=q
goto f
E: *(*int32)(unsafe.Add(a,_consts[106]))=180
goto F
G: *(*int32)(unsafe.Add(a,_consts[109]))=1
aG= *(*int64)(unsafe.Add(a,_consts[114]))
if aG==0{goto j
}
if aF<aG-aE{goto j
}
c=X
d=g
goto b
H:Fn24185(m,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
n=p
o=g
goto d
I: *(*int32)(unsafe.Add(a,_consts[111]))=E
goto J
g: *_i32(a,uint32(b)+128)=0
c=b
d=g
goto b
z:bc= *(*int32)(unsafe.Add(a,_consts[105]))
ab=m.T0[bc].(func(*base.Module,int32)int32)(m,64)
a=m.M
bd=m.ExcPending
if bd!=0{goto c
}
be= *(*int32)(unsafe.Add(a,_consts[106]))
if uint32(be)<=63{goto K
}
L:aH= *(*int64)(unsafe.Add(a,_consts[107]))
if aH<=0{goto k
}
aI=base.I64_extend_i32_s(ab)
aJ=int64(*(*uint32)(unsafe.Add(a,_consts[108])))
if aH-aI<=aJ{goto M
}
*(*int32)(unsafe.Add(a,_consts[109]))=0
k:bf= *(*int32)(unsafe.Add(a,_consts[102]))
r=m.T0[bf].(func(*base.Module,int32)int32)(m,ab)
a=m.M
bg=m.ExcPending
if bg!=0{goto c
}
if r==0{goto g
}
bh= *(*int32)(unsafe.Add(a,_consts[110]))
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,r)
a=m.M
bj=m.ExcPending
if bj!=0{goto c
}
bk= *(*int32)(unsafe.Add(a,_consts[108]))
G=bi+bk
*(*int32)(unsafe.Add(a,_consts[108]))=G
bl= *(*int32)(unsafe.Add(a,_consts[111]))
if uint32(bl)<uint32(G){goto N
}
O:bm=28166884
bn= *(*int32)(unsafe.Add(a,_consts[112]))
H=bn+1
*(*int32)(unsafe.Add(a,_consts[112]))=H
bo= *(*int32)(unsafe.Add(a,_consts[113]))
if uint32(H)<=uint32(bo){j=r
goto m
}
*(*int32)(unsafe.Add(a,_consts[113]))=H
j=r
goto m
K: *(*int32)(unsafe.Add(a,_consts[106]))=64
goto L
M: *(*int32)(unsafe.Add(a,_consts[109]))=1
aK= *(*int64)(unsafe.Add(a,_consts[114]))
if aK==0{goto k
}
if aK-aI<=aJ{goto g
}
goto k
N: *(*int32)(unsafe.Add(a,_consts[111]))=G
goto O
h:if j==0{c=b
d=g
goto b
}
ag=int32(*_u8(a,uint32(u)))
if ag==0{goto n
}
N=b+153
O=b+164
v=ag
f=u
l:ah=v&255
switch ah{case 0:goto a
case 1,2,3,4,5,6,7,8:goto o
case 9:goto P
default:}
if ah!=32{goto o
}
P:bv=int32(*_u8(a,uint32(f)+1))
v=bv
f=f+1
goto l
Q:u=t
goto h
i:af=K+2
if af<l2{J=t
K=af
goto A
}
goto Q
C:if L!=0{goto D
}
bs= *_i32(a,uint32(ac)+4)
t=bs
goto i
n:h=0
P=24585440
R:aq=128
ar=int32(*_u16(a,uint32(P)))
as=int32(uint32(ar)>>5)+h
if aq<=as{goto S
}
x=as
T:if h<x{goto U
}
Q=h
V:if Q<128{h=Q
P=P+2
goto R
}
R=0
*_u8(a,uint32(b))=uint8(R)
if l2<=R{aB=R
goto p
}
S=0
W:y=1
au=l1+S<<2
l= *_i32(a,uint32(au))
if l==0{c=b
d=y
goto b
}
z= *_i32(a,uint32(au)+4)
A=0
X:T=int32(*_u8(a,uint32(A+l)))
av=int32(*_u8(a,uint32(A)+uint32(_consts[115])))
if T==av{goto Y
}
cb=int32(*_u8(a,uint32(T)+uint32(_consts[104])))
cc=int32(*_u8(a,uint32(av)+uint32(_consts[104])))
if cb==cc{goto q
}
B=0
Z:U=int32(*_u8(a,uint32(B+l)))
aw=int32(*_u8(a,uint32(B)+uint32(_consts[116])))
if U==aw{goto aa
}
cd=int32(*_u8(a,uint32(U)+uint32(_consts[104])))
ce=int32(*_u8(a,uint32(aw)+uint32(_consts[104])))
if cd==ce{goto r
}
C=0
ab:V=int32(*_u8(a,uint32(C+l)))
ax=int32(*_u8(a,uint32(C)+uint32(_consts[117])))
if V==ax{goto ac
}
cf=int32(*_u8(a,uint32(V)+uint32(_consts[104])))
cg=int32(*_u8(a,uint32(ax)+uint32(_consts[104])))
if cf==cg{goto s
}
D=0
ad:W=int32(*_u8(a,uint32(D+l)))
ay=int32(*_u8(a,uint32(D)+uint32(_consts[103])))
if W==ay{goto ae
}
ch=int32(*_u8(a,uint32(W)+uint32(_consts[104])))
ci=int32(*_u8(a,uint32(ay)+uint32(_consts[104])))
if ch!=ci{c=b
d=y
goto b
}
af:D=D+1
goto ad
a:k=f
ag:w=int32(*_u8(a,uint32(k)))
switch w{case 0:goto n
case 1,2,3,4,5,6,7,8:goto ah
case 9:v=w
f=k
goto l
default:}
if w==32{v=w
f=k
goto l
}
ah:k=k+1
goto ag
o:e=1
*_u8(a,uint32(b)+148)=uint8(e)
bw=int32(*_u8(a,uint32(f)))
switch bw-67{case 0:goto ai
default:c=b
d=e
goto b
case 9:goto aj
case 10:goto ak
case 11:goto al
case 13:goto am
case 16:goto an
case 23:}
ap=int32(*_u8(a,uint32(f)+1))
switch ap-108{case 0:goto ao
case 1,2,3,5,6:c=b
d=e
goto b
case 4:goto ap
case 7:goto aq
default:}
if ap!=42{c=b
d=e
goto b
}
b5=1
*_u8(a,uint32(b)+177)=uint8(b5)
b6=257
*_u16(a,uint32(b)+175)=uint16(b6)
goto a
an:ao=int32(*_u8(a,uint32(f)+1))
switch ao-99{case 0:goto ar
case 1,2,3,4,5,6,7,9,11:c=b
d=e
goto b
case 8:goto as
case 10:goto at
case 12:goto au
default:}
if ao!=42{c=b
d=e
goto b
}
*_i32(a,uint32(b)+171)=16843009
goto a
am:bT=int32(*_u8(a,uint32(f)+1))
switch bT-42{case 0:goto av
default:c=b
d=e
goto b
case 57:goto aw
case 58:goto ax
case 59:goto ay
case 60:goto az
case 63:goto aA
case 69:goto aB
case 73:goto aC
}
al:am=int32(*_u8(a,uint32(f)+1))
switch am-100{case 0:goto aD
case 1,2,3,4,5,6,7,9,10:c=b
d=e
goto b
case 8:goto aE
case 11:goto aF
default:}
if am!=42{c=b
d=e
goto b
}
bO=1
*_u8(a,uint32(b)+163)=uint8(bO)
bP=257
*_u16(a,uint32(b)+161)=uint16(bP)
goto a
ak:al=int32(*_u8(a,uint32(f)+1))
switch al-99{case 0:goto aG
case 1,3,4,5,6,7,8,9,10:c=b
d=e
goto b
case 2:goto aH
case 11:goto aI
default:}
if al!=42{c=b
d=e
goto b
}
bJ=1
*_u8(a,uint32(b)+160)=uint8(bJ)
bK=257
*_u16(a,uint32(b)+158)=uint16(bK)
goto a
aj:aj=int32(*_u8(a,uint32(f)+1))
switch aj-67{case 0:goto aJ
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,43,45,46,47,48:c=b
d=e
goto b
case 41:goto aK
case 42:goto aL
case 44:goto aM
case 49:goto aN
case 50:goto aO
default:}
if aj!=42{c=b
d=e
goto b
}
*_i32(a,uint32(N))=16843009
ak=1
*_u8(a,uint32(b)+178)=uint8(ak)
*_u8(a,uint32(N)+4)=uint8(ak)
goto a
ai:ai=int32(*_u8(a,uint32(f)+1))
switch ai-99{case 0:goto aP
case 1,2,4,5,6,7,8,9,10,13,14,15:c=b
d=e
goto b
case 3:goto aQ
case 11:goto aR
case 12:goto aS
case 16:goto aT
default:}
if ai!=42{c=b
d=e
goto b
}
*_i32(a,uint32(b)+149)=16843009
bx=1
*_u8(a,uint32(b)+179)=uint8(bx)
goto a
aS:bC=1
*_u8(a,uint32(b)+179)=uint8(bC)
goto a
aT:bB=1
*_u8(a,uint32(b)+152)=uint8(bB)
goto a
aR:bA=1
*_u8(a,uint32(b)+151)=uint8(bA)
goto a
aQ:bz=1
*_u8(a,uint32(b)+150)=uint8(bz)
goto a
aP:by=1
*_u8(a,uint32(b)+149)=uint8(by)
goto a
aJ:bI=1
*_u8(a,uint32(b)+178)=uint8(bI)
goto a
aO:bH=1
*_u8(a,uint32(b)+157)=uint8(bH)
goto a
aN:bG=1
*_u8(a,uint32(b)+156)=uint8(bG)
goto a
aM:bF=1
*_u8(a,uint32(b)+155)=uint8(bF)
goto a
aL:bE=1
*_u8(a,uint32(b)+154)=uint8(bE)
goto a
aK:bD=1
*_u8(a,uint32(N))=uint8(bD)
goto a
aI:bN=1
*_u8(a,uint32(b)+160)=uint8(bN)
goto a
aH:bM=1
*_u8(a,uint32(b)+159)=uint8(bM)
goto a
aG:bL=1
*_u8(a,uint32(b)+158)=uint8(bL)
goto a
aF:bS=1
*_u8(a,uint32(b)+163)=uint8(bS)
goto a
aE:bR=1
*_u8(a,uint32(b)+162)=uint8(bR)
goto a
aD:bQ=1
*_u8(a,uint32(b)+161)=uint8(bQ)
goto a
av:an=16843009
*_i32(a,uint32(O)+3)=an
*_i32(a,uint32(O))=an
goto a
aC:b0=1
*_u8(a,uint32(b)+170)=uint8(b0)
goto a
aB:bZ=1
*_u8(a,uint32(b)+169)=uint8(bZ)
goto a
aA:bY=1
*_u8(a,uint32(b)+168)=uint8(bY)
goto a
az:bX=1
*_u8(a,uint32(b)+167)=uint8(bX)
goto a
ay:bW=1
*_u8(a,uint32(b)+166)=uint8(bW)
goto a
ax:bV=1
*_u8(a,uint32(b)+165)=uint8(bV)
goto a
aw:bU=1
*_u8(a,uint32(O))=uint8(bU)
goto a
au:b4=1
*_u8(a,uint32(b)+174)=uint8(b4)
goto a
at:b3=1
*_u8(a,uint32(b)+173)=uint8(b3)
goto a
as:b2=1
*_u8(a,uint32(b)+172)=uint8(b2)
goto a
ar:b1=1
*_u8(a,uint32(b)+171)=uint8(b1)
goto a
aq:b9=1
*_u8(a,uint32(b)+177)=uint8(b9)
goto a
ap:b8=1
*_u8(a,uint32(b)+176)=uint8(b8)
goto a
ao:b7=1
*_u8(a,uint32(b)+175)=uint8(b7)
goto a
S:x=aq
goto T
U:at=x-h
if at!=0{goto aU
}
aV:Q=x
goto V
aU:ca=int32(*_u8(a,uint32(b+148+ar&31)))
base.MemoryFill(m,h+b,ca,at)
goto aV
p:n=b
o=aB
goto d
q:A=A+1
goto X
e:if i==0{goto aW
}
t:if i!=0{c=b
d=i
goto b
}
aB=0
goto p
aX:cn=int32(*_u8(a,uint32(z)))
az=cn-48
if 2<uint32(az&255){c=b
d=y
goto b
}
co=int32(*_u8(a,uint32(z)+1))
if co!=0{c=b
d=y
goto b
}
*_i32(a,uint32(b)+136)=az
i=0
goto e
Y:if T==0{goto aX
}
goto q
r:B=B+1
goto Z
aY:cl=Fn24186(m,b,z,1)
a=m.M
cm=m.ExcPending
if cm!=0{goto c
}
i=cl
goto e
aa:if U==0{goto aY
}
goto r
s:C=C+1
goto ab
aZ:cj=Fn24186(m,b,z,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto c
}
i=cj
goto e
ac:if V==0{goto aZ
}
goto s
ae:if W!=0{goto af
}
i=0
goto e
aW:aA=S+2
if aA<l2{S=aA
goto W
}
goto t
goto t
}
func Fn25367(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var do,dp,dq,c,q,h,dr,ds,dt,bd,du,dv,be,dw,bf,dx int32
var bg,dy,bh,dz,dA,L,d,dB,bi,ax,dC,dD,dE,dF,dG,bj int32
var bk,dH,dI,bl,dJ,dK,k,l,n,o,dL,dM,dN,dO,bm,bn int32
var dP,dQ,i,bo,bp,bq,dR,br,bs,bt,dS,dT,ay,bu,bv,dU int32
var az,aA,bw,dV,bx,aB,by,ac,dW,e,dX,dY,dZ,bz,bA,bB int32
var d0,bC,bD,bE,d1,d2,aC,bF,bG,d3,aD,aE,bH,d4,bI,aF int32
var bJ,bK,d5,t,x,d6,d7,d8,d9,ea,bL,bM,y,aG,aH,f int32
var bN,aI,bO,z,A,aJ,bP,eb,aK,N,b,aL,bQ,ec,ed,ee int32
var ad,aM,bR,ef,eg,bS,bT,eh,j,ae,ei,ej,ek,bU,bV,O int32
var af,bW,bX,bY,el,aN,ag,bZ,g,b0,b1,aO,B,aP,P,b2 int32
var aQ,b3,b4,ah,ai,b5,b6,em,b7,b8,b9,ca,aR,C,aS,Q int32
var cb,aT,cc,cd,aj,ak,ce,cf,en,cg,ch,ci,cj,aU,D,aV int32
var R,ck,aW,cl,cm,al,am,cn,co,eo,cp,cq,cr,cs,aX,E int32
var aY,S,ct,aZ,cu,cv,an,ao,cw,cx,ep,cy,cz,cA,cB,a0 int32
var F,a1,T,cC,a2,cD,cE,ap,aq,cF,cG,eq,cH,cI,u,G int32
var r,a3,cJ,cK,s,cL,cM,er,cN,cO,cP,ar,a4,cQ,cR,cS int32
var U,V,W,X,Y,Z,aa,cT,es,et,cU,as,cV,H,v,eu int32
var ev,ew,ex,cW,cX,ey,ez,cY,cZ,c0,a5,c1,at,au,I,c2 int32
var a6,a7,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,w,av,c3,eK int32
var eL,eM,eN,eO,c4,eP,eQ,eR,eS,eT,eU,eV,aw,eW,c5,eX int32
var c6,c7,c8,eY,c9,da,db,eZ,e0,a8,dc,dd,e1,a9,ba,de int32
var e2,df,bb,dg,e3,p,e4,e5,ab,e6,dh,e7,di,dj,e8,dk int32
var dl,e9,fa,dm,fb,fc,fd,J,K int32
var dn,fe,bc int64
_,_,_,_,_,_,_,_=dE,dO,dY,d9,ez,eN,eR,fc
do=m.G0
dp=m.G4
if do-dp<65536{goto G
}
dq=m.G0
c=dq-48
m.G0=c
q= *_i32(a,uint32(l0)+16)
h=Fn25192(m,q,8746260)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds=int32(*_u8(a,uint32(l0)+1075))
if ds&64==0{goto q
}
dt= *(*int32)(unsafe.Add(a,_consts[118]))
bd= *_i32(a,uint32(l0)+2064)
if bd!=0{goto H
}
I: *_i32(a,uint32(c)+32)=dt
Fn24489(m,l0,8628235,c+32)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
q:be=2
if h==0{J=be
K=c
goto e
}
dw=int32(*_u8(a,uint32(l0)+1075))
if dw&64==0{goto r
}
bf= *_i32(a,uint32(l0)+2064)
if bf!=0{goto J
}
K:bg= *_i32(a,uint32(q)+28)
if bg!=0{goto L
}
bh=9844351
M: *_i32(a,uint32(c)+16)=bh
Fn24489(m,l0,9565212,c+16)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
r:dA=m.G0
L=dA-16
m.G0=L
*_i32(a,uint32(L)+12)=l0
d=Fn24639(m,80736,L+12)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if d!=0{goto N
}
O:m.G0=L+16
*_i32(a,uint32(h)+52)=d
if d==0{goto P
}
dn= *_i64(a,uint32(l0)+976)
if 0<dn{goto Q
}
R:dH=int32(*_u8(a,uint32(q)+188))
if dH==2{goto S
}
T:dN= *_i32(a,uint32(q)+36)
bc= *_i64(a,uint32(dN)+8)
dO=base.B2i32(bc&16==0)
if bc&16==0{goto U
}
bm=16543
V: *_i32(a,uint32(q)+208)=bm
if bc&16==0{goto W
}
bn=16545
X: *_i32(a,uint32(q)+200)=bn
dP=int32(*_u8(a,uint32(l0)+1073))
if dP&2!=0{goto Y
}
Z:i=l0+804
bo=58
bp=0
bq= *_i32(a,uint32(i))
dR=int32(*_u8(a,uint32(i)+62))
br=int32(*_u8(a,uint32(dR)+uint32(_consts[119])))
bs=br&bo
bt= *_i32(a,uint32(bq+bs<<2))
if bt==bp{goto aa
}
dS= *_i32(a,uint32(i)+4)
dT= *_i32(a,uint32(i)+8)
ay=bs
bu=bt
bv=bp
ab:dU=int32(*_u8(a,uint32(ay+dS)))
if dU==bo{aB=bu
goto s
}
az=0
aA=(ay+1)&br
bw= *_i32(a,uint32(bq+aA<<2))
if bw==az{aB=az
goto s
}
dV=int32(*_u8(a,uint32(aA+dT)))
bx=bv+1
if uint32(bx&255)<=uint32(dV){ay=aA
bu=bw
bv=bx
goto ab
}
aB=az
s:by=aB
ac:if by==0{p=c
goto f
}
ac= *_i32(a,uint32(h)+52)
dW= *_i32(a,uint32(ac)+4)
e=m.T0[dW].(func(*base.Module,int32,int32)int32)(m,12,ac)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if e==0{goto ad
}
*_i32(a,uint32(e))=ac
*_i64(a,uint32(e+4))=0
ae: *_i32(a,uint32(h)+88)=e
if e==0{goto af
}
bz=58
bA=0
bB= *_i32(a,uint32(i))
d0=int32(*_u8(a,uint32(i)+62))
bC=int32(*_u8(a,uint32(d0)+uint32(_consts[119])))
bD=bC&bz
bE= *_i32(a,uint32(bB+bD<<2))
if bE==bA{goto ag
}
d1= *_i32(a,uint32(i)+4)
d2= *_i32(a,uint32(i)+8)
aC=bD
bF=bE
bG=bA
ah:d3=int32(*_u8(a,uint32(aC+d1)))
if d3==bz{aF=bF
goto t
}
aD=0
aE=(aC+1)&bC
bH= *_i32(a,uint32(bB+aE<<2))
if bH==aD{aF=aD
goto t
}
d4=int32(*_u8(a,uint32(aE+d2)))
bI=bG+1
if uint32(bI&255)<=uint32(d4){aC=aE
bF=bH
bG=bI
goto ah
}
aF=aD
t:bJ=aF
ai:bK=0
d5=m.G0
t=d5-4096
m.G0=t
x=Fn37934(m,bJ,8685424)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if x!=0{goto aj
}
eT= *_i32(a,uint32(e))
eU=Fn25714(m,eT,-16,8945536)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
aw=eU
j:m.G0=t+4096
if 0<=aw{p=c
goto f
}
eW=int32(*_u8(a,uint32(l0)+1075))
if eW&64==0{p=c
goto f
}
c5= *_i32(a,uint32(l0)+2064)
if c5!=0{goto ak
}
al:c6=58
c7=0
c8= *_i32(a,uint32(i))
eY=int32(*_u8(a,uint32(i)+62))
c9=int32(*_u8(a,uint32(eY)+uint32(_consts[119])))
da=c9&c6
db= *_i32(a,uint32(c8+da<<2))
if db==c7{goto am
}
eZ= *_i32(a,uint32(i)+4)
e0= *_i32(a,uint32(i)+8)
a8=da
dc=db
dd=c7
an:e1=int32(*_u8(a,uint32(a8+eZ)))
if e1==c6{bb=dc
goto u
}
a9=0
ba=(a8+1)&c9
de= *_i32(a,uint32(c8+ba<<2))
if de==a9{bb=a9
goto u
}
e2=int32(*_u8(a,uint32(ba+e0)))
df=dd+1
if uint32(df&255)<=uint32(e2){a8=ba
dc=de
dd=df
goto an
}
bb=a9
u:dg=bb
ao: *_i32(a,uint32(c))=dg
Fn24489(m,l0,8616213,c)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
p=c
f:Fn25384(m,l0,h,1)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5= *_i32(a,uint32(l0)+16)
ab=Fn25192(m,e5,8746260)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
dh=Fn24524(m,l0,8398643)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
di=2
if ab==0{J=di
K=p
goto e
}
if dh==0{J=di
K=p
goto e
}
ap:dj=Fn25364(m,l0,ab,dh,p+47)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
dk= *_i32(a,uint32(ab)+16)
*_u8(a,uint32(l1))=uint8(base.B2i32(dk==0))
dl=int32(*_u8(a,uint32(p)+47))
if dj!=0{goto v
}
if dk==0{goto v
}
if dl&1==0{goto ap
}
v:if dl&1!=0{goto aq
}
dm=0
ar: *_i32(a,uint32(ab)+44)=dm
J=dj
K=p
e:m.G0=K+48
return J
G:base.Wasm_trap_unreachable()
for{}
a:return 0
H:du= *_i32(a,uint32(bd)+4)
if du<=0{goto q
}
goto I
J:dx= *_i32(a,uint32(bf)+4)
if dx<=0{goto r
}
goto K
L:dy= *_i32(a,uint32(bg))
bh=dy
goto M
N:bi=0
base.MemoryFill(m,d+16,bi,int32(80720))
*_i32(a,uint32(d)+12)=16538
*_i32(a,uint32(d)+4)=16537
*_i32(a,uint32(d)+52)=16648
*_i32(a,uint32(d)+48)=16649
*_i32(a,uint32(d)+8)=16539
ax=1
*_i32(a,uint32(d)+96)=ax
*_i32(a,uint32(d)+uint32(_consts[120]))=60
*_i32(a,uint32(d)+64)=ax
*_i32(a,uint32(d)+76)=ax
dC= *_i32(a,uint32(L)+12)
*_i32(a,uint32(d))=dC
dD= *(*int32)(unsafe.Add(a,_consts[121]))
if dD==bi{goto as
}
at:goto O
as:dE=28167996
dF= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[121]))=dF+1
goto at
P:Fn24486(m,l0,8736957,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
J=be
K=c
goto e
Q:fe=base.I64_div_u_s(dn,int64(1000))
bj=base.I32_wrap_i64(fe)
if bj<=0{goto au
}
bk=bj
av: *_i32(a,uint32(d)+uint32(_consts[120]))=bk
goto R
au:bk=60
goto av
S:dI=int32(*_u8(a,uint32(l0)+1075))
if dI&64==0{goto w
}
bl= *_i32(a,uint32(l0)+2064)
if bl!=0{goto aw
}
ax:Fn24489(m,l0,8392241,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
w:k= *_i32(a,uint32(h)+52)
l=16540
switch int32(6){case 0:goto ay
case 1:goto az
case 2:goto aA
case 3:goto aB
case 4:goto aC
case 5:goto aD
case 6:goto aE
case 7:goto aF
case 8:goto aG
case 9:goto aH
default:}
b:n= *_i32(a,uint32(h)+52)
o=16541
switch int32(5){case 0:goto aI
case 1:goto aJ
case 2:goto aK
case 3:goto aL
case 4:goto aM
case 5:goto aN
case 6:goto aO
case 7:goto aP
case 8:goto aQ
case 9:goto aR
default:}
c:dL= *_i32(a,uint32(q)+200)
*_i32(a,uint32(h)+68)=dL
dM= *_i32(a,uint32(q)+208)
*_i32(a,uint32(h)+72)=dM
goto T
aw:dJ= *_i32(a,uint32(bl)+4)
if dJ<=0{goto w
}
goto ax
aH: *_i32(a,uint32(k)+44)=l
goto b
aG: *_i32(a,uint32(k)+40)=l
goto b
aF: *_i32(a,uint32(k)+36)=l
goto b
aE: *_i32(a,uint32(k)+52)=l
goto b
aD: *_i32(a,uint32(k)+48)=l
goto b
aC: *_i32(a,uint32(k)+32)=l
goto b
aB: *_i32(a,uint32(k)+28)=l
goto b
aA: *_i32(a,uint32(k)+24)=l
goto b
az: *_i32(a,uint32(k)+20)=l
goto b
ay: *_i32(a,uint32(k)+16)=l
goto b
aR: *_i32(a,uint32(n)+44)=o
goto c
aQ: *_i32(a,uint32(n)+40)=o
goto c
aP: *_i32(a,uint32(n)+36)=o
goto c
aO: *_i32(a,uint32(n)+52)=o
goto c
aN: *_i32(a,uint32(n)+48)=o
goto c
aM: *_i32(a,uint32(n)+32)=o
goto c
aL: *_i32(a,uint32(n)+28)=o
goto c
aK: *_i32(a,uint32(n)+24)=o
goto c
aJ: *_i32(a,uint32(n)+20)=o
goto c
aI: *_i32(a,uint32(n)+16)=o
goto c
U:bm=16542
goto V
W:bn=16544
goto X
Y:dQ= *_i32(a,uint32(h)+52)
*_i32(a,uint32(dQ+4)+68)=1
goto Z
af:fb= *_i32(a,uint32(h)+52)
fc=Fn25745(m,fb)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
*_i32(a,uint32(h)+52)=0
J=2
K=c
goto e
aa:by=0
goto ac
ad:dY=Fn25714(m,ac,-6,8724442)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto ae
ag:bJ=0
goto ai
aj:d7=Fn37931(m,t,4092,x)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if d7==0{goto aS
}
bL=bK
aT:bM=Fn37997(m,t)
a=m.M
y=0
if bM==y{av=y
goto g
}
aG=t
aH=bM
f=t
aU:bN=int32(*_u8(a,uint32(f)))
switch bN{case 0,10,35:av=y
goto g
default:case 9,32:goto aV
}
z=aH
A=f
aJ=bN
aW:switch aJ{case 0,9:goto x
case 1,2,3,4,5,6,7,8:goto aX
default:}
if aJ==32{goto x
}
aX:bP=z-1
if bP==0{goto k
}
eb=int32(*_u8(a,uint32(A)+1))
z=bP
A=A+1
aJ=eb
goto aW
aS:d9=Fn37923(m,x)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
aw=bK
goto j
aY:eR=Fn37923(m,x)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
aw=c4
goto j
y:if c3!=0{goto aZ
}
c4=bL+1
eP=Fn37931(m,t,4092,x)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if eP!=0{bL=c4
goto aT
}
goto aY
g:c3=av
goto y
aV:aI=1
bO=aH-aI
if bO!=0{aG=aG+aI
aH=bO
f=f+aI
goto aU
}
av=y
goto g
z:ad=0
aM=aL
a0:switch aM{case 0,10:bS=aM
goto a1
default:}
if ad!=N^-1+z{goto a2
}
eg=int32(*_u8(a,uint32(z+A)))
bS=eg
a1:bT=0
eh=m.G0
j=eh-288
m.G0=j
ae=z-base.B2i32(bS==10)-N
if uint32(ae)<=19{goto a3
}
bU=int32(*_u8(a,uint32(b)))
if uint32((bU-48)&255)<10{goto a4
}
bV=bU
O=ae
af=b
a5:bW=bV&255
switch bW{case 0,9:aN=O
ag=af
goto A
case 1,2,3,4,5,6,7,8:goto a6
default:}
if bW==32{aN=O
ag=af
goto A
}
a6:if O!=1{goto a7
}
aN=0
ag=ae+b
A:bZ=9364121
g=ag-b
if g==0{goto a8
}
b0=int32(*_u8(a,uint32(b)))
if b0==0{goto a9
}
b1=1
aO=b+b1
B=bZ
aP=g-b1
P=b0
ba:b2=int32(*_u8(a,uint32(B)))
if P!=b2{ah=B
ai=P
goto l
}
if b2==0{ah=B
ai=P
goto l
}
if aP==0{ah=B
ai=P
goto l
}
aQ=1
b3=B+aQ
b4=int32(*_u8(a,uint32(aO)))
if b4!=0{aO=aO+aQ
B=b3
aP=aP-aQ
P=b4
goto ba
}
ah=b3
ai=0
l:b5=ah
b6=ai
bb:em=int32(*_u8(a,uint32(b5)))
b7=b6-em
bc:if b7==0{u=1835008
goto h
}
b8=9375740
if g==0{goto bd
}
b9=int32(*_u8(a,uint32(b)))
if b9==0{goto be
}
ca=1
aR=b+ca
C=b8
aS=g-ca
Q=b9
bf:cb=int32(*_u8(a,uint32(C)))
if Q!=cb{aj=C
ak=Q
goto m
}
if cb==0{aj=C
ak=Q
goto m
}
if aS==0{aj=C
ak=Q
goto m
}
aT=1
cc=C+aT
cd=int32(*_u8(a,uint32(aR)))
if cd!=0{aR=aR+aT
C=cc
aS=aS-aT
Q=cd
goto bf
}
aj=cc
ak=0
m:ce=aj
cf=ak
bg:en=int32(*_u8(a,uint32(ce)))
cg=cf-en
bh:if cg==0{u=1048576
goto h
}
ch=9390208
if g==0{goto bi
}
ci=int32(*_u8(a,uint32(b)))
if ci==0{goto bj
}
cj=1
aU=b+cj
D=ch
aV=g-cj
R=ci
bk:ck=int32(*_u8(a,uint32(D)))
if R!=ck{al=D
am=R
goto n
}
if ck==0{al=D
am=R
goto n
}
if aV==0{al=D
am=R
goto n
}
aW=1
cl=D+aW
cm=int32(*_u8(a,uint32(aU)))
if cm!=0{aU=aU+aW
D=cl
aV=aV-aW
R=cm
goto bk
}
al=cl
am=0
n:cn=al
co=am
bl:eo=int32(*_u8(a,uint32(cn)))
cp=co-eo
bm:if cp==0{u=1310720
goto h
}
cq=9422859
if g==0{goto bn
}
cr=int32(*_u8(a,uint32(b)))
if cr==0{goto bo
}
cs=1
aX=b+cs
E=cq
aY=g-cs
S=cr
bp:ct=int32(*_u8(a,uint32(E)))
if S!=ct{an=E
ao=S
goto o
}
if ct==0{an=E
ao=S
goto o
}
if aY==0{an=E
ao=S
goto o
}
aZ=1
cu=E+aZ
cv=int32(*_u8(a,uint32(aX)))
if cv!=0{aX=aX+aZ
E=cu
aY=aY-aZ
S=cv
goto bp
}
an=cu
ao=0
o:cw=an
cx=ao
bq:ep=int32(*_u8(a,uint32(cw)))
cy=cx-ep
br:if cy==0{u=1572864
goto h
}
cz=9149530
if g==0{goto bs
}
cA=int32(*_u8(a,uint32(b)))
if cA==0{goto bt
}
cB=1
a0=b+cB
F=cz
a1=g-cB
T=cA
bu:cC=int32(*_u8(a,uint32(F)))
if T!=cC{ap=F
aq=T
goto p
}
if cC==0{ap=F
aq=T
goto p
}
if a1==0{ap=F
aq=T
goto p
}
a2=1
cD=F+a2
cE=int32(*_u8(a,uint32(a0)))
if cE!=0{a0=a0+a2
F=cD
a1=a1-a2
T=cE
goto bu
}
ap=cD
aq=0
p:cF=ap
cG=aq
bv:eq=int32(*_u8(a,uint32(cF)))
cH=cG-eq
bw:if cH!=0{goto bx
}
cI=524288
by:u=cI
h:G=aN
r=ag
bz:a3=int32(*_u8(a,uint32(r)))
if a3==9{goto B
}
if a3==32{goto B
}
if G==0{goto bA
}
cK=a3
s=0
bB:cL=cK&255
switch cL{case 0,9:goto C
case 1,2,3,4,5,6,7,8:goto bC
default:}
if cL==32{goto C
}
bC:if s==G-1{cN=G
goto D
}
cM=1
er=int32(*_u8(a,uint32(s+r+cM)))
cK=er
s=s+cM
goto bB
k:ec= *_i32(a,uint32(e))
ed=Fn25714(m,ec,-33,8928363)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
c3=ed
goto y
bD:aK=A-aG
N=0
bE:b=N+A
aL=int32(*_u8(a,uint32(b)))
switch aL{case 0:goto k
case 1,2,3,4,5,6,7,8:goto z
case 9:goto bF
default:}
if aL!=32{goto z
}
bF:bQ=N+1
if z!=bQ{N=bQ
goto bE
}
goto k
x:goto bD
a2:bR=1
ef=int32(*_u8(a,uint32(ad+b+bR)))
ad=ad+bR
aM=ef
goto a0
d:m.G0=j+288
av=w
goto g
a3:ei= *_i32(a,uint32(e))
ej=Fn25714(m,ei,-33,9515527)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
w=ej
goto d
i:cT=3
if uint32(aK)<uint32(cT){goto E
}
es=int32(*_u16(a,uint32(f)))
et=int32(*_u8(a,uint32(f+2)))
if es^12668|(et^124)==0{goto E
}
cU=0
as=aK+f
bG:cV=1
H=cU+cV
v=as-cV
if v==f{goto F
}
eu=int32(*_u8(a,uint32(as-2)))
if eu==44{goto F
}
c0=H
a5=v
bH:if uint32(f)<uint32(a5){cU=c0
as=a5
goto bG
}
bI:w=0
goto d
a4:U=ae
V=b
W=bT
X=0
Y=262144
Z=y
aa=y
goto i
a7:bX=1
bY=af+bX
el=int32(*_u8(a,uint32(bY)))
bV=el
O=O-bX
af=bY
goto a5
a8:b7=0
goto bc
a9:b5=bZ
b6=0
goto bb
bd:cg=0
goto bh
be:ce=b8
cf=0
goto bg
bi:cp=0
goto bm
bj:cn=ch
co=0
goto bl
bn:cy=0
goto br
bo:cw=cq
cx=0
goto bq
bs:cH=0
goto bw
bt:cF=cz
cG=0
goto bv
bx:cI=3932160
goto by
C:cO=s+r
cP=G-s
ar=cO
a4=cP
bJ:cQ=int32(*_u8(a,uint32(ar)))
if base.B2i32(cQ!=32)&base.B2i32(cQ!=9)!=0{goto bK
}
cR=1
cS=a4-cR
if cS!=0{ar=ar+cR
a4=cS
goto bJ
}
U=s
V=r
W=cO+cP
X=b
Y=u
Z=0
aa=g
goto i
D:U=cN
V=r
W=bT
X=b
Y=u
Z=0
aa=g
goto i
B:cJ=1
G=G-cJ
r=r+cJ
goto bz
bA:cN=0
goto D
bK:U=s
V=r
W=ar
X=b
Y=u
Z=a4
aa=g
goto i
E:c1=4
at=f+c1
au=cT
I=aK-c1
bL:c2=int32(*_u8(a,uint32(at-1)))
if c2==0{goto bI
}
if c2!=124{goto bM
}
a7=au-3
if 31<=uint32(a7){goto bN
}
if a7!=0{goto bO
}
bP:eD=0
*_u8(a,uint32(au+j+253))=uint8(eD)
if 255<=uint32(I){goto bQ
}
if I!=0{goto bR
}
bS:eH=0
*_u8(a,uint32(I+j))=uint8(eH)
eI=Fn25702(m,e,j,j+256,X,aa,V,U,W,Z,Y|131074)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
w=eI
goto d
F:if 255<=uint32(H){goto bT
}
if H!=0{goto bU
}
bV:cW=0
*_u8(a,uint32(H+j))=uint8(cW)
cX=Fn25702(m,e,j,cW,X,aa,V,U,W,Z,Y|131073)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if cX!=0{w=cX
goto d
}
ez=base.B2i32(uint32(f)<uint32(v))
if uint32(f)<uint32(v){goto bW
}
cY=v
bX:if uint32(f)<uint32(v){goto bY
}
cZ=H
bZ:c0=cZ
a5=cY
goto bH
bT:ev= *_i32(a,uint32(e))
ew=Fn25714(m,ev,-33,9526973)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
w=ew
goto d
bU:base.MemoryCopy(m,j,v,H)
goto bV
bW:cY=as-2
goto bX
bY:cZ=0
goto bZ
bM:a6=1
at=at+a6
au=au+a6
I=I-a6
goto bL
bN:eA= *_i32(a,uint32(e))
eB=Fn25714(m,eA,-33,9515836)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
w=eB
goto d
bO:base.MemoryCopy(m,j+256,f+3,a7)
goto bP
bQ:eE= *_i32(a,uint32(e))
eF=Fn25714(m,eE,-33,9526973)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
w=eF
goto d
bR:base.MemoryCopy(m,j,at,I)
goto bS
aZ:eK= *_i32(a,uint32(e))
eL=Fn25714(m,eK,-46,8944920)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=Fn37923(m,x)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
aw=eL
goto j
ak:eX= *_i32(a,uint32(c5)+4)
if eX<=0{p=c
goto f
}
goto al
am:dg=0
goto ao
aq:e9= *_i32(a,uint32(ab)+52)
fa= *_i32(a,uint32(e9)+360)
dm=fa&3
goto ar
}
func Fn29273(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var cy,b,aH,l,cz,z,aI,c,aJ,ai,aK,aL,aM,aN,aj,aO int32
var aP,aQ,aR,aS,ak,j,k,cA,aT,d,O,cB,cC,cD,cE,aU int32
var cF,cG,A,cH,cI,cJ,cK,cL,aV,P,cM,cN,Q,cO,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,B,cP,cQ int32
var C,bb,R,i,D,bc,al,S,cR,cS,cT,cU,am,bd,be,T int32
var cV,cW,cX,cY,cZ,c0,c1,bf,c2,U,c3,bg,bh,an,c4,c5 int32
var c6,bi,bj,bk,bl,V,E,f,e,h,g,bm,ao,F,c7,c8 int32
var c9,da,ap,bn,bo,W,db,dc,dd,de,df,dg,dh,bp,di,aq int32
var ar,dj,dk,dl,bq,br,bs,bt,G,n,q,H,r,bu,bv,as int32
var bw,dm,dn,do,dp,dq,dr,ds,dt,bx,by,at,du,dv,dw,bz int32
var bA,bB,bC,dx,X,dy,dz,dA,dB,dC,bD,dD,dE,bE,dF,I int32
var au,dG,dH,dI,av,aw,ax,ay,az,o,s,aA,Y,t,bF,bG int32
var bH,dJ,dK,dL,bI,aB,bJ,Z,dM,dN,dO,dP,dQ,dR,dS,dT int32
var aa,bK,aC,dU,dV,dW,bL,bM,bN,bO,bP,p,aD,u,dX,dY int32
var aE,v,dZ,ab,aF,d0,d1,d2,ac,d3,d4,d5,d6,w,d7,d8 int32
var d9,ea,eb,ec,ed,ee,ef,x,eg,bQ,eh,bR,ei,bS,aG,bT int32
var ej,ek,bU,el,em,ad,en,eo,ep,eq,er,es,et,bV,eu,bW int32
var ev,J,ew,ex,ey,ez,eA,bX,ae,eB,eC,af,eD,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,K,y,cd,ce int32
var eE,eF,eG,eH,cf,eI,L,eJ,eK,eL,eM,eN,cg,ag,eO,eP int32
var ah,eQ,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu int32
var cv,N,eR,eS int32
var cw,cx int64
_=c3
cy=m.G0
b=cy-96
m.G0=b
aH= *_i32(a,uint32(l1)+12)
l= *_i32(a,uint32(l1)+44)
cz= *_i32(a,uint32(l)+2996)
z= *_i32(a,uint32(l1)+8)
aI= *_i32(a,uint32(z)+16)
c=l1+48
aJ= *_i32(a,uint32(c))
ai=int32(*_i16(a,uint32(l0)+2))
aK= *_i32(a,uint32(c)+4)
if ai<aK{goto n
}
aL=aK
o:if ai<aJ{goto p
}
aM=aL
q: *_u16(a,uint32(l0)+2)=uint16(aM)
aN= *_i32(a,uint32(c)+8)
aj=int32(*_i16(a,uint32(l0)))
aO= *_i32(a,uint32(c)+12)
if aj<aO{goto r
}
aP=aO
s:if aj<aN{goto t
}
aQ=aP
u: *_u16(a,uint32(l0))=uint16(aQ)
aR=10
if aR<=l2{goto v
}
aS=l2
w:ak= *_i32(a,uint32(aS<<2)+uint32(_consts[122]))
j=int32(*_i16(a,uint32(l0)+2))
k=int32(*_i16(a,uint32(l0)))
if l4!=0{goto x
}
aT=aI
y:d=l1+100
O=l+2996
cB= *_i32(a,uint32(aH))
cC= *_i32(a,uint32(aH)+16)
cD= *_i32(a,uint32(z))
cE= *_i32(a,uint32(l1)+132)
aU=m.T0[cE].(func(*base.Module,int32,int32,int32,int32)int32)(m,cB,cC,cD+k*aT+j,aI)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(b)+80)=aU
cG=m.G0
A=cG-16
m.G0=A
cH= *_i32(a,uint32(d)+28)
cI= *_i32(a,uint32(d)+12)
cJ=int32(*_u8(a,uint32(d)+8))
cK=int32(*_u16(a,uint32(l0)))
cL=int32(*_u16(a,uint32(d)+4))
aV=3
P=(cK-cL)<<(uint(aV)%32)
*_u16(a,uint32(A)+12)=uint16(P)
cM=int32(*_u16(a,uint32(l0)+2))
cN=int32(*_u16(a,uint32(d)+6))
Q=(cM-cN)<<(uint(aV)%32)
*_u16(a,uint32(A)+14)=uint16(Q)
switch cJ{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
default:B=0
}
b:m.G0=A+16
*_i32(a,uint32(b)+84)=B+aU
cP= *_i32(a,uint32(z))
cQ= *_i32(a,uint32(z)+16)
C=cP+cQ*k+j
if l3==0{goto D
}
bb= -1
R=bb
i=0
D=bb
E:if i!=ak|ak>>31+1{goto F
}
if D== -1{bN=j
bO=k
bP=1
goto g
}
an=l+D*136+R<<3
c4= *_i32(a,uint32(an)+4)
c5=int32(*_i16(a,uint32(an)+2))
c6=int32(*_i16(a,uint32(an)))
bi=R
bj=c5+j
bk=C+c4
bl=c6+k
V=D
G: *_i32(a,uint32(b)+88)= -1
E=bi
f=bj
e=V
h=bk
g=bl
H:if base.B2i32(cz==4)&base.B2i32(l4!=0)<=e{goto I
}
if e!=0{bL=f
bM=g
goto h
}
dx= *_i32(a,uint32(b)+80)
*_i32(a,uint32(l4))=dx
if l3!=0{goto J
}
K: *_u16(a,uint32(b)+70)=uint16(f)
*_u16(a,uint32(b)+68)=uint16(g)
X=1
dy= *_i32(a,uint32(c)+8)
dz= *_i32(a,uint32(c))
dA= *_i32(a,uint32(c)+12)
dB= *_i32(a,uint32(c)+4)
if base.B2i32(dy<=g-X)&base.B2i32(dz<=f-X)&base.B2i32(g+X<=dA)&base.B2i32(f+X<=dB)!=0{goto L
}
dE= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+24)=dE
bE=0
Fn29303(m,l1,d,l5,b+24,h,b+84,b+80,bE,b+88,4,bE,l4)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
M:I= *_i32(a,uint32(b)+88)
if I== -1{av=E
aw=f
ax=I
ay=h
az=g
goto i
}
au=l+I<<3
dG= *_i32(a,uint32(au)+4)
dH=int32(*_i16(a,uint32(au)+2))
dI=int32(*_i16(a,uint32(au)))
av=I
aw=f+dH
ax=I
ay=h+dG
az=g+dI
i:o=av
s=aw
aA=ax
Y=ay
t=az
j:if aA== -1{bL=s
bM=t
goto h
}
bF= *_i32(a,uint32(O))
cx=9223372034707292159
*_i64(a,uint32(l4)+4)=cx
*_i64(a,uint32(l4)+12)=cx
*_i32(a,uint32(b)+72)=o
bG=2
bH=4
dJ=base.I32_rem_s(o+bG,bH)
dK= *_i32(a,uint32(l4))
*_i32(a,uint32(l4+dJ<<(uint(bG)%32)+bH))=dK
dL= *_i32(a,uint32(b)+80)
*_i32(a,uint32(l4))=dL
*_i32(a,uint32(b)+88)= -1
if o!=0{goto N
}
bI=bF
O:aB=1
*_i32(a,uint32(b)+68)=bI-aB
if o!=bF-aB{goto P
}
bJ=0
Q: *_i32(a,uint32(b)+76)=bJ
*_u16(a,uint32(b)+66)=uint16(s)
*_u16(a,uint32(b)+64)=uint16(t)
Z=1
dM= *_i32(a,uint32(c)+8)
dN= *_i32(a,uint32(c))
dO= *_i32(a,uint32(c)+12)
dP= *_i32(a,uint32(c)+4)
if base.B2i32(dM<=t-Z)&base.B2i32(dN<=s-Z)&base.B2i32(t+Z<=dO)&base.B2i32(s+Z<=dP)!=0{goto R
}
dS= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+16)=dS
Fn29305(m,l1,d,l5,b+16,Y,b+84,b+80,0,b+88,b+68,l4)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
S:aa= *_i32(a,uint32(b)+88)
if aa== -1{aA=aa
goto j
}
bK= *_i32(a,uint32(b+68+aa<<2))
aC=l+bK<<3
dU= *_i32(a,uint32(aC)+4)
dV=int32(*_i16(a,uint32(aC)+2))
dW=int32(*_i16(a,uint32(aC)))
o=bK
s=s+dV
aA=aa
Y=Y+dU
t=t+dW
goto j
n:aL=ai
goto o
p:aM=aJ
goto q
r:aP=aj
goto s
t:aQ=aN
goto u
v:aS=aR
goto w
x: *_i32(a,uint32(l4)+16)=2147483647
cw=9223372034707292159
*_i64(a,uint32(l4)+8)=cw
*_i64(a,uint32(l4))=cw
cA= *_i32(a,uint32(z)+16)
aT=cA
goto y
a:return 0
C:a6=base.I32_extend16_s(Q)
a7=31
a8=a6>>(uint(a7)%32)
a9=base.I32_extend16_s(P)
ba=a9>>(uint(a7)%32)
B=a6^a8-a8+(a9^ba-ba)
goto b
B:a1=base.I32_extend16_s(Q)
a2=31
a3=a1>>(uint(a2)%32)
a4=base.I32_extend16_s(P)
a5=a4>>(uint(a2)%32)
B=int32(uint32((a1^a3-a3+(a4^a5-a5))*15)>>3)
goto b
A:aW=base.I32_extend16_s(Q)
aX=31
aY=aW>>(uint(aX)%32)
aZ=base.I32_extend16_s(P)
a0=aZ>>(uint(aX)%32)
B=(aW^aY-aY+(aZ^a0-a0))<<2
goto b
z:cO=Fn29264(m,A+12,cI,l1+116)
a=m.M
B=int32(uint32(cO*cH+256)>>9)
goto b
g: *_u16(a,uint32(l5)+2)=uint16(bN)
*_u16(a,uint32(l5))=uint16(bO)
if l4==0{goto k
}
p= *_i32(a,uint32(l5))
*_i32(a,uint32(b)+88)=p
aD=int32(uint32(p)>>16)
if bP==0{goto e
}
u= *_i32(a,uint32(l1)+12)
dX= *_i32(a,uint32(u))
dY= *_i32(a,uint32(u)+16)
aE=p>>16
v= *_i32(a,uint32(l1)+8)
dZ= *_i32(a,uint32(v))
ab= *_i32(a,uint32(v)+16)
aF=base.I32_extend16_s(p)
d0= *_i32(a,uint32(l1)+132)
d1=m.T0[d0].(func(*base.Module,int32,int32,int32,int32)int32)(m,dX,dY,aE+(dZ+ab*aF),ab)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
*_i32(a,uint32(l4))=d1
ac=1
d3= *_i32(a,uint32(c)+8)
d4= *_i32(a,uint32(c))
d5= *_i32(a,uint32(c)+12)
d6= *_i32(a,uint32(c)+4)
if base.B2i32(d3<=aF-ac)&base.B2i32(d4<=aE-ac)&base.B2i32(aF+ac<=d5)&base.B2i32(aE+ac<=d6)!=0{goto T
}
x=0
U:if x==16{goto e
}
eg=int32(*_u16(a,uint32(x)+uint32(_consts[123])))
bQ=eg+aD
*_u16(a,uint32(b)+70)=uint16(bQ)
eh=int32(*_u16(a,uint32(x)+uint32(_consts[124])))
bR=eh+p
*_u16(a,uint32(b)+68)=uint16(bR)
ei= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+12)=ei
bS=b+12
aG=0
bT=int32(*_i16(a,uint32(bS)+2))
ej= *_i32(a,uint32(c))
if bT<ej{ad=aG
goto f
}
ek= *_i32(a,uint32(c)+4)
if ek<bT{ad=aG
goto f
}
bU=int32(*_i16(a,uint32(bS)))
el= *_i32(a,uint32(c)+8)
if bU<el{ad=aG
goto f
}
em= *_i32(a,uint32(c)+12)
ad=base.B2i32(bU<=em)
f:if ad!=0{goto V
}
bV=2147483647
W: *_i32(a,uint32(x+(l4+4)))=bV
x=x+4
goto U
D:bi= -1
bj=j
bk=C
bl=k
V=ak
goto G
F: *_i32(a,uint32(b)+68)= -1
*_u16(a,uint32(b)+90)=uint16(j)
*_u16(a,uint32(b)+88)=uint16(k)
bc=O+i<<2
al= *_i32(a,uint32(bc))
S=int32(1)<<(uint(i)%32)
cR= *_i32(a,uint32(c)+8)
cS= *_i32(a,uint32(c))
cT= *_i32(a,uint32(c)+12)
cU= *_i32(a,uint32(c)+4)
if base.B2i32(cR<=k-S)&base.B2i32(cS<=j-S)&base.B2i32(int32(int64(k)+int64(S))<=cT)&base.B2i32(int32(int64(j)+int64(S))<=cU)!=0{goto X
}
c1= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+52)=c1
bf=0
Fn29303(m,l1,d,l5,b+52,C,b+84,b+80,i,b+68,al,bf,bf)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Y:U= *_i32(a,uint32(b)+68)
c3=base.B2i32(U== -1)
if U== -1{goto Z
}
bg=U
aa:if U== -1{goto ab
}
bh=i
ac:R=bg
i=i+1
D=bh
goto E
X:am=0
bd=al>>2
if am<bd{goto ad
}
be=am
ae:T=am
af:if T!=be<<2{goto ag
}
cX= *_i32(a,uint32(bc))
cY= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+56)=cY
cZ=base.I32_rem_s(cX,int32(4))
Fn29303(m,l1,d,l5,b+56,C,b+84,b+80,i,b+68,cZ,al&-4,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto Y
ad:be=bd
goto ae
ag:cV= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+60)=cV
Fn29302(m,l1,d,l5,b+60,C,b+84,b+80,i,b+68,T,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
T=T+4
goto af
Z:bg=R
goto aa
ab:bh=D
goto ac
I:if l3==0{goto l
}
if e!=V{goto l
}
bq=E
br=f
bs=h
bt=g
G=int32(1)<<(uint(e)%32)
ah:n=bq
q=br
H=bs
r=bt
ai: *_i32(a,uint32(b)+72)=n
bu= *_i32(a,uint32(O+e<<2))
*_i32(a,uint32(b)+88)= -1
if n!=0{goto aj
}
bv=bu
ak:as=1
*_i32(a,uint32(b)+68)=bv-as
if n!=bu-as{goto al
}
bw=0
am: *_i32(a,uint32(b)+76)=bw
*_u16(a,uint32(b)+66)=uint16(q)
*_u16(a,uint32(b)+64)=uint16(r)
dm= *_i32(a,uint32(c)+8)
dn= *_i32(a,uint32(c))
do= *_i32(a,uint32(c)+12)
dp= *_i32(a,uint32(c)+4)
if base.B2i32(dm<=r-G)&base.B2i32(dn<=q-G)&base.B2i32(r+G<=do)&base.B2i32(q+G<=dp)!=0{goto an
}
ds= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+32)=ds
Fn29305(m,l1,d,l5,b+32,H,b+84,b+80,e,b+88,b+68,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
ao:bx= *_i32(a,uint32(b)+88)
if bx== -1{bz=n
bA=q
bB=H
bC=r
goto m
}
by= *_i32(a,uint32(b+68+bx<<2))
at=l+e*136+by<<3
du= *_i32(a,uint32(at)+4)
dv=int32(*_i16(a,uint32(at)+2))
dw=int32(*_i16(a,uint32(at)))
n=by
q=q+dv
H=H+du
r=r+dw
goto ai
m:E=bz
f=bA
e=e-1
h=bB
g=bC
goto H
l: *_u16(a,uint32(b)+70)=uint16(f)
*_u16(a,uint32(b)+68)=uint16(g)
bm=O+e<<2
ao= *_i32(a,uint32(bm))
F=int32(1)<<(uint(e)%32)
c7= *_i32(a,uint32(c)+8)
c8= *_i32(a,uint32(c))
c9= *_i32(a,uint32(c)+12)
da= *_i32(a,uint32(c)+4)
if base.B2i32(c7<=g-F)&base.B2i32(c8<=f-F)&base.B2i32(int32(int64(g)+int64(F))<=c9)&base.B2i32(int32(int64(f)+int64(F))<=da)!=0{goto ap
}
dh= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+40)=dh
bp=0
Fn29303(m,l1,d,l5,b+40,h,b+84,b+80,e,b+88,ao,bp,bp)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
aq:aq= *_i32(a,uint32(b)+88)
if aq== -1{bz=E
bA=f
bB=h
bC=g
goto m
}
ar=l+e*136+aq<<3
dj= *_i32(a,uint32(ar)+4)
dk=int32(*_i16(a,uint32(ar)+2))
dl=int32(*_i16(a,uint32(ar)))
bq=aq
br=f+dk
bs=h+dj
bt=g+dl
G=F
goto ah
ap:ap=0
bn=ao>>2
if ap<bn{goto ar
}
bo=ap
as:W=ap
at:if W!=bo<<2{goto au
}
dd= *_i32(a,uint32(bm))
de= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+44)=de
df=base.I32_rem_s(dd,int32(4))
Fn29303(m,l1,d,l5,b+44,h,b+84,b+80,e,b+88,df,ao&-4,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto aq
ar:bo=bn
goto as
au:db= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+48)=db
Fn29302(m,l1,d,l5,b+48,h,b+84,b+80,e,b+88,W,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
W=W+4
goto at
aj:bv=n
goto ak
al:bw=n+as
goto am
an:dq= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+36)=dq
Fn29304(m,l1,d,l5,b+36,H,b+84,b+80,e,b+88,b+68,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto ao
h:bN=bL
bO=bM
bP=base.B2i32(e!=0)
goto g
J:if V==0{av=E
aw=f
ax= -1
ay=h
az=g
goto i
}
goto K
L:dC= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+28)=dC
bD=0
Fn29302(m,l1,d,l5,b+28,h,b+84,b+80,bD,b+88,bD,l4)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto M
N:bI=o
goto O
P:bJ=o+aB
goto Q
R:dQ= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+20)=dQ
Fn29304(m,l1,d,l5,b+20,Y,b+84,b+80,0,b+88,b+68,l4)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto S
k:eR=Fn29278(m,l1,l5,l6)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
m.G0=b+96
return eR
e:eu= *_i32(a,uint32(l4))
bW=b+88
ev=m.G0
J=ev-16
m.G0=J
ew= *_i32(a,uint32(d)+28)
ex= *_i32(a,uint32(d)+12)
ey=int32(*_u8(a,uint32(d)+8))
ez=int32(*_u16(a,uint32(bW)))
eA=int32(*_u16(a,uint32(d)+4))
bX=3
ae=(ez-eA)<<(uint(bX)%32)
*_u16(a,uint32(J)+12)=uint16(ae)
eB=int32(*_u16(a,uint32(bW)+2))
eC=int32(*_u16(a,uint32(d)+6))
af=(eB-eC)<<(uint(bX)%32)
*_u16(a,uint32(J)+14)=uint16(af)
switch ey{case 0:goto av
case 1:goto aw
case 2:goto ax
case 3:goto ay
default:K=0
}
c:m.G0=J+16
*_i32(a,uint32(l4))=eu+K
y=0
az:if y==16{goto k
}
cd=y+(l4+4)
ce= *_i32(a,uint32(cd))
if ce!=2147483647{goto aA
}
aB:y=y+4
goto az
T:w=0
aC:if w==16{goto e
}
d7= *_i32(a,uint32(u))
d8= *_i32(a,uint32(u)+16)
d9=int32(*_u16(a,uint32(w)+uint32(_consts[123])))
ea= *_i32(a,uint32(v))
eb= *_i32(a,uint32(v)+16)
ec=int32(*_u16(a,uint32(w)+uint32(_consts[124])))
ed= *_i32(a,uint32(l1)+132)
ee=m.T0[ed].(func(*base.Module,int32,int32,int32,int32)int32)(m,d7,d8,base.I32_extend16_s(d9+aD)+(ea+eb*base.I32_extend16_s(ec+p)),ab)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(w+(l4+4)))=ee
w=w+4
goto aC
V:en= *_i32(a,uint32(u))
eo= *_i32(a,uint32(u)+16)
ep= *_i32(a,uint32(v))
eq= *_i32(a,uint32(v)+16)
er= *_i32(a,uint32(l1)+132)
es=m.T0[er].(func(*base.Module,int32,int32,int32,int32)int32)(m,en,eo,base.I32_extend16_s(bQ)+(ep+eq*base.I32_extend16_s(bR)),ab)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
bV=es
goto W
ay:b8=base.I32_extend16_s(af)
b9=31
ca=b8>>(uint(b9)%32)
cb=base.I32_extend16_s(ae)
cc=cb>>(uint(b9)%32)
K=b8^ca-ca+(cb^cc-cc)
goto c
ax:b3=base.I32_extend16_s(af)
b4=31
b5=b3>>(uint(b4)%32)
b6=base.I32_extend16_s(ae)
b7=b6>>(uint(b4)%32)
K=int32(uint32((b3^b5-b5+(b6^b7-b7))*15)>>3)
goto c
aw:bY=base.I32_extend16_s(af)
bZ=31
b0=bY>>(uint(bZ)%32)
b1=base.I32_extend16_s(ae)
b2=b1>>(uint(bZ)%32)
K=(bY^b0-b0+(b1^b2-b2))<<2
goto c
av:eD=Fn29264(m,J+12,ex,l1+116)
a=m.M
K=int32(uint32(eD*ew+256)>>9)
goto c
aA:eE=int32(*_u16(a,uint32(y)+uint32(_consts[123])))
eF=eE+aD
*_u16(a,uint32(b)+70)=uint16(eF)
eG=int32(*_u16(a,uint32(y)+uint32(_consts[124])))
eH=eG+p
*_u16(a,uint32(b)+68)=uint16(eH)
cf=b+68
eI=m.G0
L=eI-16
m.G0=L
eJ= *_i32(a,uint32(d)+28)
eK= *_i32(a,uint32(d)+12)
eL=int32(*_u8(a,uint32(d)+8))
eM=int32(*_u16(a,uint32(cf)))
eN=int32(*_u16(a,uint32(d)+4))
cg=3
ag=(eM-eN)<<(uint(cg)%32)
*_u16(a,uint32(L)+12)=uint16(ag)
eO=int32(*_u16(a,uint32(cf)+2))
eP=int32(*_u16(a,uint32(d)+6))
ah=(eO-eP)<<(uint(cg)%32)
*_u16(a,uint32(L)+14)=uint16(ah)
switch eL{case 0:goto aD
case 1:goto aE
case 2:goto aF
case 3:goto aG
default:N=0
}
d:m.G0=L+16
*_i32(a,uint32(cd))=N+ce
goto aB
aG:cr=base.I32_extend16_s(ah)
cs=31
ct=cr>>(uint(cs)%32)
cu=base.I32_extend16_s(ag)
cv=cu>>(uint(cs)%32)
N=cr^ct-ct+(cu^cv-cv)
goto d
aF:cm=base.I32_extend16_s(ah)
cn=31
co=cm>>(uint(cn)%32)
cp=base.I32_extend16_s(ag)
cq=cp>>(uint(cn)%32)
N=int32(uint32((cm^co-co+(cp^cq-cq))*15)>>3)
goto d
aE:ch=base.I32_extend16_s(ah)
ci=31
cj=ch>>(uint(ci)%32)
ck=base.I32_extend16_s(ag)
cl=ck>>(uint(ci)%32)
N=(ch^cj-cj+(ck^cl-cl))<<2
goto d
aD:eQ=Fn29264(m,L+12,eK,l1+116)
a=m.M
N=int32(uint32(eQ*eJ+256)>>9)
goto d
}
func Fn29433(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ck,b,c,aT,D,cl,cm,cn,co,cp,cq,aj,E,aU,aV,F int32
var aW,cr,cs,G,aX,aY,aZ,a0,ak,d,al,H,a1,am,i,j int32
var p,a2,ct,v,cu,an,cv,cw,k,a3,a4,I,ao,w,cx,cy int32
var cz,cA,ap,a5,cB,cC,a6,cD,J,x,cE,y,a7,a8,z,cF int32
var cG,cH,aq,cI,cJ,cK,a9,K,cL,cM,l,e,g,L,ar,ba int32
var N,O,cN,cO,bb,q,as,at,bc,P,Q,cP,cQ,r,bd,be int32
var R,S,cR,cS,bf,au,av,bg,aw,cT,bh,cU,bi,bj,cV,bk int32
var A,bl,cW,bm,B,T,cX,cY,bn,bo,bp,ax,n,f,ay,az int32
var U,bq,br,bs,bt,aA,bu,V,W,cZ,c0,aB,c1,bv,bw,bx int32
var X,C,by,bz,bA,aC,s,c2,bB,bC,aD,aE,aF,bD,t,aG int32
var bE,Y,Z,c3,c4,aa,ab,c5,c6,bF,bG,o,aH,bH,bI,h int32
var bJ,bK,aI,bL,ac,ad,c7,c8,aJ,c9,bM,bN,bO,bP,bQ,bR int32
var bS,ae,aK,bT,aL,aM,aN,bU,bV,da,db int32
var af,ag int64
var bW,dc,dd,de,df,dg,dh,di,dj,dk,bX,dl,dm,bY,dn,bZ float64
var b0,b1,do,dp,dq,dr,ds,dt,b2,du,dv,dw,ah,dx,b3,aO float64
var b4,u,dy,aP,aQ,b5,dz,b6,dA,b7,b8,b9,ca,cb,ai,cc float64
var dB,cd,dC,ce,cf,cg,ch,ci,cj,aR,aS float64
ck=m.G0
b=ck-448
m.G0=b
c= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(l0)+uint32(_consts[125]))
D= *_i32(a,uint32(l0)+uint32(_consts[126]))
cl= *_i32(a,uint32(l0)+uint32(_consts[127]))
cm= *_i32(a,uint32(l0)+uint32(_consts[128]))
cn= *_i32(a,uint32(l0)+uint32(_consts[129]))
if cn!=0{goto z
}
co= *_i32(a,uint32(l0))
cp= *_i32(a,uint32(co)+uint32(_consts[130]))
if cp==0{goto A
}
cq=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
aj=base.B2i32(cq==1)
i:if aj!=0{goto B
}
F= *_i32(a,uint32(l0)+uint32(_consts[132]))
aW= *_i32(a,uint32(l0)+uint32(_consts[133]))
cr= *_i32(a,uint32(c)+uint32(_consts[130]))
cs= *_i32(a,uint32(c)+uint32(_consts[134]))
G=0
base.MemoryFill(m,b+144,G,int32(64))
aX= -1
*_i32(a,uint32(b)+144)=aX
base.MemoryFill(m,b,G,int32(40))
af=4607182418800017408
*_i64(a,uint32(b)+64)=af
*_i64(a,uint32(b)+56)=af
*_i64(a,uint32(b)+48)=af
*_i64(a,uint32(b)+40)=af
aY=b+72
base.MemoryFill(m,aY,G,int32(68))
if cs!=0{goto C
}
aZ=G
D:if cr!=0{goto E
}
a0=l2+1
F:if aW<l1{goto G
}
ak=l1
H:d=c+36632
if aT!=0{goto I
}
al= -1
J:H=D+al*240
a1=6
if F<=a1{goto K
}
am=F
L:i=aZ
j=base.B2i32(aT==0)
p=1
M:if a0<=p{ae=p
goto j
}
a2=1
ct= *_i32(a,uint32(l0)+uint32(_consts[135]))
if ct<=j{K=a2
goto d
}
v=j-i
cu= *_i32(a,uint32(l0)+uint32(_consts[136]))
if cu<=v{goto b
}
an= *_i32(a,uint32(l0)+uint32(_consts[126]))
cv= *_i32(a,uint32(c)+uint32(_consts[137]))
cw= *_i32(a,uint32(cv)+4)
if uint32(cw)<=uint32(an){K=a2
goto d
}
k=b+208
a3=240
base.MemoryCopy(m,k,an,a3)
a4=an+a3
*_i32(a,uint32(l0)+uint32(_consts[126]))=a4
I=0
ao=Fn29420(m,c+24208,l0+590544,I)
a=m.M
if ao==I{w=I
goto k
}
bW= *_f64(a,uint32(ao)+72)
dc= *_f64(a,uint32(ao)+56)
if base.F64_gt(bW,dc)==0{w=I
goto k
}
w=base.F64_ge(bW,float64(0.5))
k:cx= *_i32(a,uint32(l0)+uint32(_consts[125]))
Fn29421(m,k,b,base.F64_convert_i32_s(cm),base.F64_convert_i32_s(cl))
a=m.M
dd= *_f64(a,uint32(k)+40)
de= *_f64(a,uint32(b)+96)
*_f64(a,uint32(b)+96)=base.F64_add(dd,de)
df= *_f64(a,uint32(k)+72)
dg= *_f64(a,uint32(b)+104)
*_f64(a,uint32(b)+104)=base.F64_add(df,dg)
dh= *_f64(a,uint32(k)+168)
di= *_f64(a,uint32(b)+112)
*_f64(a,uint32(b)+112)=base.F64_add(dh,di)
dj= *_f64(a,uint32(k)+24)
dk= *_f64(a,uint32(b)+120)
*_f64(a,uint32(b)+120)=base.F64_add(dj,dk)
bX= *_f64(a,uint32(k)+192)
if base.F64_gt(base.F64_abs(bX),float64(1e-06))!=0{goto N
}
O:if w!=0{goto l
}
dm= *_f64(a,uint32(b)+56)
*_f64(a,uint32(b)+64)=dm
bY=Fn29423(m,k)
a=m.M
*_f64(a,uint32(b)+56)=bY
dn= *_f64(a,uint32(b)+40)
*_f64(a,uint32(b)+40)=base.F64_mul(bY,dn)
if cx+j<3{goto l
}
bZ= *_f64(a,uint32(b)+48)
b0=Fn29457(m,k)
a=m.M
if base.F64_lt(bZ,b0)!=0{goto P
}
b1=b0
Q: *_f64(a,uint32(b)+48)=b1
l:cz= *_i32(a,uint32(l0)+uint32(_consts[127]))
cA= *_i32(a,uint32(l0)+uint32(_consts[128]))
ap= *_i32(a,uint32(l0))
if w==0{goto R
}
S:if v<F{goto e
}
cF= *_i32(a,uint32(l0)+uint32(_consts[132]))
cG= *_i32(a,uint32(l0)+uint32(_consts[135]))
if cG-j<cF{goto e
}
if v&1==0{goto e
}
if w!=0{goto e
}
ds= *_f64(a,uint32(b)+32)
if base.F64_gt(ds,base.F64_mul(base.F64_convert_i32_s(cA+cz),float64(0.25)))!=0{goto b
}
dt= *_f64(a,uint32(b)+88)
if base.F64_gt(dt,float64(4.4))!=0{goto b
}
e:if ak<v{goto T
}
U:bQ=j
bR=i
bS=p
V:i=bR
j=bQ+1
p=bS
goto M
m:m.G0=b+448
return
W: *_i32(a,uint32(l0)+uint32(_consts[138]))=15
*_i32(a,uint32(c)+uint32(_consts[139]))=0
goto m
z:aj=0
goto i
A:aj=1
goto i
B:E=0
X:if E==60{goto W
}
aU= *_i32(a,uint32(l0)+uint32(_consts[133]))
if aU<l1{goto Y
}
aV=l1
Z: *_i32(a,uint32(c+36564+E))=aV
E=E+4
goto X
Y:aV=aU
goto Z
C:aZ=aX
goto D
E:a0=2
goto F
G:ak=aW
goto H
I:al=0
goto J
K:am=a1
goto L
aa:aK=1
*_i32(a,uint32(l0)+uint32(_consts[138]))=ae-aK
if ae<=aK{goto ab
}
bT=ae
ac:aL=c+36564
aM=bT-1
aN=b+144
ad:if aM!=0{goto ae
}
*_i32(a,uint32(l0)+uint32(_consts[126]))=D
*_i32(a,uint32(c)+uint32(_consts[139]))=0
goto m
j:goto aa
d:cL= *_i32(a,uint32(l0)+uint32(_consts[125]))
cM= *_i32(a,uint32(c)+uint32(_consts[140]))
l=cL-cM
e= *_i32(a,uint32(c)+uint32(_consts[141]))
g=j-1
if g<=i{h=g
goto c
}
if ak<g-i{h=g
goto c
}
L=i+l
ar=0
if ar<e{goto af
}
ba=ar
ag:N=d
O=ar
ah:if ba==O{goto ai
}
cN= *_i32(a,uint32(N))
if cN<=L{goto aj
}
ak:N=N+56
O=O+1
goto ah
b:K=0
goto d
N:cy= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+136)=cy+1
dl= *_f64(a,uint32(b)+128)
*_f64(a,uint32(b)+128)=base.F64_add(bX,dl)
goto O
P:b1=bZ
goto Q
R:a5=ap+24416
cB= *_i32(a,uint32(ap)+uint32(_consts[137]))
cC= *_i32(a,uint32(cB))
a6=base.I32_div_s(a4-cC,int32(240))
cD= *_i32(a,uint32(l0)+uint32(_consts[132]))
J=5
do= *_f64(a,uint32(b)+56)
dp= *_f64(a,uint32(b)+64)
x=0
if v<=cD{z=x
goto f
}
if base.F64_ge(do,float64(0.999))==0{z=x
goto f
}
if base.F64_lt(dp,float64(0.9))==0{z=x
goto f
}
cE=Fn29183(m,a5,a6)
a=m.M
if cE<J{z=x
goto f
}
y=x
al:if J!=y{goto am
}
a8=J
an:z=base.B2i32(a8==J)
f:if z!=0{goto b
}
goto S
ao:y=y+1
goto al
am:a7=Fn29182(m,a5,a6+y)
a=m.M
dq= *_f64(a,uint32(a7)+56)
dr= *_f64(a,uint32(a7)+64)
if base.F64_lt(base.F64_sub(dq,dr),float64(0.999))==0{goto ao
}
a8=y
goto an
T:cH=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
if cH!=1{goto b
}
aq=0
b2= *_f64(a,uint32(b)+48)
cI= *_i32(a,uint32(ap)+uint32(_consts[142]))
cJ= *_i32(a,uint32(l0))
cK= *_i32(a,uint32(cJ)+uint32(_consts[130]))
if cK!=0{goto ap
}
a9=base.B2i32(base.F64_ge(b2,float64(0.995))==aq)|base.B2i32(cI<99)
aq:if a9==1{K=aq
goto d
}
goto U
ap:a9=base.B2i32(base.F64_ge(b2,float64(0.999))==aq)
goto aq
c: *_i32(a,uint32(l0)+uint32(_consts[126]))=D+h*240
*_i32(a,uint32(b+144+p<<2))=h
bJ=h+1
bK=bJ+l
aI=0
if aI<e{goto ar
}
bL=aI
as:ac=d
ad=aI
at:if bL==ad{goto au
}
c7= *_i32(a,uint32(ac))
if c7<=bK{goto av
}
aw:ac=ac+56
ad=ad+1
goto at
ax:if L!=0{goto ay
}
q=0
az:as=g+l
at=0
if at<e{goto aA
}
bc=at
aB:P=d
Q=at
aC:if bc==Q{goto aD
}
cP= *_i32(a,uint32(P))
if cP<=as{goto aE
}
aF:P=P+56
Q=Q+1
goto aC
af:ba=e
goto ag
n:goto ax
ai:bb= -1
goto n
aj:cO= *_i32(a,uint32(N+4))
if L<=cO{bb=O
goto n
}
goto ak
ay:q=bb
goto az
aG:if r<q{goto aH
}
bd=r
aI:be=q*56
R=q
S=c+36692+be
aJ:if R==bd{goto aK
}
cS= *_i32(a,uint32(S+44))
if cS!=2{goto o
}
bf= *_i32(a,uint32(S))
if bf-L<=F{goto o
}
au=bf
av=R+1
aL:bg= *_i32(a,uint32(e*56+d-52))
if av== -1{goto p
}
if bg-au<4{goto p
}
aw=d+av*56
du= *_f64(a,uint32(aw)+16)
cT= *_i32(a,uint32(aw))
dv= *_f64(a,uint32(H+(cT-l)*240)+208)
dw= *_f64(a,uint32(aw)+32)
h=au-l-base.B2i32(base.F64_gt(base.F64_mul(du,base.F64_sub(float64(1),base.F64_div(dv,dw))),float64(0.6))==0)
goto c
aA:bc=e
goto aB
q:goto aG
aD:r= -1
goto q
aE:cQ= *_i32(a,uint32(P+4))
if as<=cQ{r=Q
goto q
}
goto aF
aH:bd=q
goto aI
o:R=R+1
S=S+56
goto aJ
aK:cR= *_i32(a,uint32(c)+uint32(_consts[143]))
au=cR
av= -1
goto aL
p:bh=e-1
if bh==r{goto aM
}
bi=0
aN:if bi!=0{goto aO
}
aP:A=i+am
bl=bg-l
cW= *_i32(a,uint32(c)+uint32(_consts[144]))
bm=cW-l
B=0
T=H+456+i*240
ah=float64(0)
aQ:if A<=B+(i+1){goto r
}
cX= *_i32(a,uint32(c)+uint32(_consts[137]))
cY= *_i32(a,uint32(cX)+4)
if uint32(cY)<=uint32(T-216){goto r
}
dx= *_f64(a,uint32(T))
B=B+1
T=T+240
ah=base.F64_mul(base.F64_add(ah,float64(1)),dx)
goto aQ
aM:cU= *_i32(a,uint32(d+r*56)+4)
bi=base.B2i32(as==cU)
goto aN
aO:bj=2
cV= *_i32(a,uint32(d+be)+48)
if cV==bj{goto aR
}
bk=1
aS:if r-q<=bk{h=g
goto c
}
goto aP
aR:bk=bj
goto aS
aT:b3=float64(0)
if B==0{aO=b3
goto s
}
if base.F64_gt(base.F64_div(ah,base.F64_convert_i32_u(B)),float64(0.992))==0{aO=float64(0)
goto s
}
aO=float64(0.5)
s:if A<j{goto aU
}
bn=A
aV:bo=240
bp=0
ax=bp
n=A
f= -1
ay=H+A*bo
az=D+(i+(am+al))*bo
b4=ah
U=bp
u=b3
aW:if n==bn{goto g
}
bq=H+n*240
br= *_i32(a,uint32(c)+uint32(_consts[137]))
bs= *_i32(a,uint32(br)+4)
if uint32(bs)<=uint32(bq){goto g
}
dy= *_f64(a,uint32(bq)+216)
aP=base.F64_mul(base.F64_add(b4,float64(1)),dy)
bt=n+l
aA=0
if aA<e{goto aX
}
bu=aA
aY:V=d
W=aA
aZ:if bu==W{goto a0
}
cZ= *_i32(a,uint32(V))
if cZ<=bt{goto a1
}
a2:V=V+56
W=W+1
goto aZ
r:goto aT
aU:bn=j
goto aV
a3:t=l+f
aG=0
if aG<e{goto a4
}
bE=aG
a5:Y=d
Z=aG
a6:if bE==Z{goto a7
}
c3= *_i32(a,uint32(Y))
if c3<=t{goto a8
}
a9:Y=Y+56
Z=Z+1
goto a6
g:goto a3
h:bD=240
ax=aD
n=n+1
f=aE
ay=ay+bD
az=az+bD
b4=aR
U=aF
u=aS
goto aW
ba:if aB<0{aD=ax
aE=f
aR=aP
aF=U
aS=u
goto h
}
c1= *_i32(a,uint32(d+aB*56)+48)
if c1==3{goto bb
}
if ax!=0{goto bc
}
bv=U
bd:bw=n+3
if bw<bl{goto be
}
bx=bl
bf:X=n
C=az
aQ=base.F64_mul(aP,float64(0.1))
b5=float64(1)
bg:if bx<=X{goto t
}
by=C+240
if uint32(bs)<=uint32(by){goto t
}
dz= *_f64(a,uint32(C+456))
b6=base.F64_mul(b5,dz)
dA= *_f64(a,uint32(C+448))
b7= *_f64(a,uint32(C+256))
b8=float64(0.001)
if base.F64_gt(b7,b8)!=0{goto bh
}
b9=b8
bi:ca=base.F64_sub(float64(1),base.F64_div(dA,b9))
if base.F64_lt(ca,float64(0.5))!=0{goto bj
}
cb=base.F64_sqrt(ca)
bk:X=X+1
C=by
aQ=base.F64_add(base.F64_mul(b6,cb),aQ)
b5=b6
goto bg
aX:bu=e
goto aY
u:goto ba
a0:aB= -1
goto u
a1:c0= *_i32(a,uint32(V+4))
if bt<=c0{aB=W
goto u
}
goto a2
bb:if U!=0{goto g
}
aD=1
aE=f
aR=float64(0)
aF=0
aS=u
goto h
bc:bv=1
goto bd
be:bx=bw
goto bf
bl:bz=X-6
if bm<bz{goto bm
}
bA=bm
bn:aC=n
s=ay
ai=aQ
cc=float64(1)
bo:if aC<=bA{goto v
}
c2= *_i32(a,uint32(br))
if uint32(s)<uint32(c2){goto v
}
dB= *_f64(a,uint32(s+216))
cd=base.F64_mul(cc,dB)
dC= *_f64(a,uint32(s+208))
ce= *_f64(a,uint32(s+16))
cf=float64(0.001)
if base.F64_gt(ce,cf)!=0{goto bp
}
cg=cf
bq:ch=base.F64_sub(float64(1),base.F64_div(dC,cg))
if base.F64_lt(ch,float64(0.5))!=0{goto br
}
ci=base.F64_sqrt(ch)
bs:aC=aC-1
s=s-240
ai=base.F64_add(base.F64_mul(cd,ci),ai)
cc=cd
goto bo
t:goto bl
bh:b9=b7
goto bi
bj:cb=float64(0.7071067811865476)
goto bk
bm:bA=bz
goto bn
bt:bB=base.F64_gt(base.F64_add(aO,ai),u)
if bB!=0{goto bu
}
bC=f
bv:if bB!=0{goto bw
}
cj=u
bx:aD=0
aE=bC
aR=aP
aF=bv
aS=cj
goto h
v:goto bt
bp:cg=ce
goto bq
br:ci=float64(0.7071067811865476)
goto bs
bu:bC=n
goto bv
bw:cj=ai
goto bx
a:if g-o<2{goto by
}
aH=o
bz:if base.F64_gt(u,float64(0.1))!=0{goto bA
}
bH=g
bB:if 0<aH{goto bC
}
bI=g
bD:h=bI
goto c
bE:if bh<=aa{o=f
goto a
}
if aa<=0{o=f
goto a
}
ab=d+aa*56
c5= *_i32(a,uint32(ab-8))
if c5!=3{o=f
goto a
}
c6= *_i32(a,uint32(ab)+104)
if c6!=3{o=f
goto a
}
bF= *_i32(a,uint32(ab)+4)
bG= *_i32(a,uint32(ab))
if t!=bG{goto w
}
if bF<=t{goto w
}
o=f+1
goto a
a4:bE=e
goto a5
x:goto bE
a7:aa= -1
goto x
a8:c4= *_i32(a,uint32(Y+4))
if t<=c4{aa=Z
goto x
}
goto a9
w:if t!=bF{o=f
goto a
}
o=f-base.B2i32(bG<t)
goto a
by:aH=g
goto bz
bA:bH=aH
goto bB
bC:bI=bH
goto bD
bF:if 0<=aJ{goto bG
}
bN=h
bH:bO=p+1
if K&base.B2i32(h==g)!=0{ae=bO
goto j
}
bP=0
base.MemoryFill(m,b,bP,int32(40))
ag=4607182418800017408
*_i64(a,uint32(b)+64)=ag
*_i64(a,uint32(b)+56)=ag
*_i64(a,uint32(b)+48)=ag
*_i64(a,uint32(b)+40)=ag
base.MemoryFill(m,aY,bP,int32(68))
bQ=h
bR=bN
bS=bO
goto V
ar:bL=e
goto as
y:goto bF
au:aJ= -1
goto y
av:c8= *_i32(a,uint32(ac+4))
if bK<=c8{aJ=ad
goto y
}
goto aw
bG:c9= *_i32(a,uint32(d+aJ*56)+48)
if c9==2{goto bI
}
bM=h
bJ:bN=bM
goto bH
bI:bM=bJ
goto bJ
ab:bT=aK
goto ac
ae:bU=4
bV=aN+bU
da= *_i32(a,uint32(bV))
db= *_i32(a,uint32(aN))
*_i32(a,uint32(aL))=da-db
aL=aL+bU
aM=aM-1
aN=bV
goto ad
}
func Fn29434(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,cE,b,aD,aE,i,e,cF,aF,aG,aH,d,cG,cH,cI,cJ int32
var V,aI,cK,cL,W,cM,cN,cO,aJ,cP,cQ,cR,cS,cT,aK,X int32
var aL,aM,aN,y,z,aO,cU,aP,aQ,aR,cV,cW,cX,A,Y,cY int32
var aS,cZ,aT,c0,c1,Z,aU,aV,aW,aX,aa,aY,aZ,c2,q,c3 int32
var c4,c5,r,B,a0,a1,a2,c6,a3,a4,a5,a6,c7,c8,c9,a7 int32
var da,a8,a9,ba,ab,bb,bc,bd,C,db,dc,ac,be,dd,bf,bg int32
var bh,bi,bj,D,de,df,dg,dh,bk,di,dj,dk,dl,dm,bl,ad int32
var bm,bn,E,bo,bp,dn,bq,F,ae,br,do,dp,bs,dq,dr,ds int32
var bt,af,bu,bv,dt,du,bw,ag,ah,s,g,k,dv,dw,dx,dy int32
var dz,dA,bx,l,by,ai,dB,bz,dC,h,t,dD,bA,dE,G,dF int32
var dG,H,c,I,J,bB,dH,dI,bC,n,aj,K,L,u,bD,bE int32
var ak,bF,bG,bH,al,bI,dJ,bJ,dK,bK,bL,dL,dM,dN,bM,bN int32
var dO,dP,bO,N,j,bP,bQ,bR,dQ,dR,dS,dT,dU,dV,bS,dW int32
var am,bT,bU,bV,dX,dY,dZ,d0,d1,bW,O,d2,d3,d4,an,d5 int32
var bX,d6,bY,bZ,b0,b1,d7,d8,d9,v,ao,b2,ea,eb,ec,b3 int32
var ap,ed,b4,ee,w,ef,P,aq,eg,Q,b5,b6,o,eh,ei,ej int64
var ar,p,b7,b8,b9,ca,ek,el,cb,cc,cd,em,x,ce,cf,as int64
var cg,ch,en,at,ci,cj,au,ck,cl,av,cm,R,cn,co,cp,eo int64
var ep,eq,er,es,et,eu,ev,ew,ex,cq,cr,cs,ct,cu,S,cv int64
var cw,T,cx,aw,ey,cy,ax,ez,eA int64
var ay,eB,cz,az,eC,eD,eE,aA,cA,eF,aB,eG,cB,eH,cC,U float64
var aC,eI,eJ,cD float64
f=0
ap=0
cE=m.G0
b=cE-432
m.G0=b
aD= *_i32(a,uint32(l0)+uint32(_consts[127]))
aE= *_i32(a,uint32(l0)+uint32(_consts[128]))
i= *_i32(a,uint32(l0)+uint32(_consts[126]))
e= *_i32(a,uint32(l0))
cF= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(e)+248)=base.B2i32(1<cF)
aF=e+256
aG= *_i32(a,uint32(l0)+uint32(_consts[125]))
if aG!=0{goto w
}
x:d= *_i32(a,uint32(l0))
cG= *_i32(a,uint32(l0)+uint32(_consts[129]))
if cG!=0{goto y
}
cH= *_i32(a,uint32(l0))
cI= *_i32(a,uint32(cH)+uint32(_consts[130]))
if cI==0{goto z
}
cJ=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
V=base.B2i32(cJ==1)
k:if V!=0{goto A
}
de= *_i32(a,uint32(d)+uint32(_consts[130]))
if de!=0{goto B
}
C:E=base.B2i32(aG==0)
Fn29456(m,l0,E,aE,aD,b+160,i,b+8,b+156)
a=m.M
bo= *_i32(a,uint32(l0)+uint32(_consts[132]))
az= *_f64(a,uint32(b)+56)
bp= *_i32(a,uint32(l0)+uint32(_consts[151]))
if 1<bp{goto a
}
if base.F64_gt(az,float64(0.95))==0{goto a
}
eC= *_f64(a,uint32(b)+104)
if base.F64_lt(eC,float64(40))==0{goto a
}
eD= *_f64(a,uint32(b)+136)
if base.F64_lt(eD,float64(2000))==0{goto a
}
dn= *_i32(a,uint32(l0))
*_i32(a,uint32(dn)+248)=0
a:bq= *_i32(a,uint32(e)+uint32(_consts[152]))
if bp==0{goto D
}
af=1
if bq==0{bw=af
goto l
}
bu=0
bv= *_i32(a,uint32(b)+156)
dt= *_i32(a,uint32(l0)+uint32(_consts[153]))
if dt<=bv{ag=af
ah=bu
goto e
}
if bv<3{s=bu
g=f
k=af
goto b
}
m:du= *_i32(a,uint32(l0)+uint32(_consts[145]))
s=du
g=1
k=0
b: *_i32(a,uint32(e)+3012)=s
dv= *_i32(a,uint32(l0)+uint32(_consts[154]))
if dv==3{goto E
}
F:dx= *_i32(a,uint32(l0))
dy= *_i32(a,uint32(dx)+248)
if dy!=0{goto n
}
G:dz= *_i32(a,uint32(l0)+uint32(_consts[155]))
if dz==0{goto H
}
if g==0{goto n
}
I:bx= *_i32(a,uint32(l0)+uint32(_consts[135]))
l= *_i32(a,uint32(b)+156)
if l<10{ai=0
goto o
}
by=bx-l
if 7<by{ai=0
goto o
}
ai=base.B2i32(bo<=by+1)
o:if(ai|base.B2i32(bx==l)&base.B2i32(4<l))&1==0{h=f
goto c
}
if l<=bo+1{h=f
goto c
}
*_i32(a,uint32(b)+156)=l-1
if l2!=0{goto J
}
K: *_i32(a,uint32(l0)+uint32(_consts[126]))=i
dB= *_i32(a,uint32(e)+uint32(_consts[139]))
bz=e+dB<<2
dC= *_i32(a,uint32(bz)+uint32(_consts[147]))
*_i32(a,uint32(bz)+uint32(_consts[147]))=dC-1
Fn29456(m,l0,E,aE,aD,b+160,i,b+8,b+156)
a=m.M
h= -1
c:t= *_i32(a,uint32(b)+156)
if l2!=0{goto L
}
M:G=l0+590544
*_i32(a,uint32(e)+uint32(_consts[148]))=t
*_i32(a,uint32(l0)+uint32(_consts[156]))=t
dF= *_i32(a,uint32(l0)+uint32(_consts[135]))
*_i32(a,uint32(e)+uint32(_consts[157]))=base.B2i32(dF<=t)
Fn29208(m,l0,l2)
a=m.M
dG=m.ExcPending
if dG!=0{goto p
}
H=l0+442808
c= *_i32(a,uint32(l0))
I=c+24208
J=c+36544
bB=1
dH=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
if dH!=bB{goto N
}
N=0
O:j=t-E
if k!=0{goto P
}
dW= *_i32(a,uint32(l0)+uint32(_consts[135]))
am=dW-t
bT=0
if bT<am{goto Q
}
bU=bT
R:if am<j{goto S
}
bV=j
T:dX= *_i32(a,uint32(l0))
dY= *_i32(a,uint32(dX)+uint32(_consts[130]))
dZ=Fn29419(m,I,G,J,H,h,bV,j,c+45096,c+45100,dY,N)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[158]))=1065353216
*_i32(a,uint32(c)+uint32(_consts[159]))=dZ
d0= *_i32(a,uint32(l0)+uint32(_consts[155]))
if d0==0{goto U
}
V:bW= *_i32(a,uint32(l0)+uint32(_consts[135]))
if base.B2i32(j!=bW)&base.B2i32(bW-j!=1)!=0{goto f
}
*_i32(a,uint32(c)+uint32(_consts[158]))=1045220557
f: *_i32(a,uint32(l0)+uint32(_consts[126]))=i
O= *_i32(a,uint32(l0))
d2= *_i32(a,uint32(O)+uint32(_consts[130]))
if d2==0{goto W
}
d3= *_i32(a,uint32(c)+uint32(_consts[148]))
aA=base.F64_convert_i32_s(d3)
X:ew=int64(*_i32(a,uint32(l0)+uint32(_consts[160])))
ex=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
cq=ew*ex
if-99<=cq{goto Y
}
cu=ap
Z:S= *_i64(a,uint32(O)+uint32(_consts[162]))
if S<=0{T=ap
goto q
}
cA= *_f64(a,uint32(O)+uint32(_consts[163]))
if base.F64_gt(cA,float64(0))==0{T=ap
goto q
}
cv=0
cw=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_div(aA,cA),base.F64_convert_i64_u(S)))
if cw<cv{aw=cv
goto aa
}
T=cw
q:if T<S{goto ab
}
cx=S
ac:aw=cx
aa:ey=int64(*_i32(a,uint32(O)+uint32(_consts[148])))
cy=cu*ey
if aw<cy{goto ad
}
ax=cy
ae: *_i64(a,uint32(c)+uint32(_consts[164]))=ax
d4= *_i32(a,uint32(l0)+uint32(_consts[154]))
if d4==3{goto g
}
if l2==0{goto g
}
an= *_i32(a,uint32(c)+uint32(_consts[148]))
if an<2{goto g
}
eF= *_f64(a,uint32(b)+16)
aB=base.F64_convert_i32_u(an)
eG= *_f64(a,uint32(b)+24)
cB= *_f64(a,uint32(b)+32)
d5= *_i32(a,uint32(l0)+uint32(_consts[165]))
ez=base.I64_div_s(ax,base.I64_extend_i32_u(an))
bX=Fn29448(m,l0,base.F64_div(eF,aB),base.F64_add(base.F64_div(eG,aB),base.F64_div(base.F64_add(cB,cB),base.F64_mul(aB,base.F64_convert_i32_s(d5)))),base.I32_wrap_i64(ez))
a=m.M
d6= *_i32(a,uint32(l0)+uint32(_consts[166]))
bY=d6>>1
if bY<bX{goto af
}
bZ=bY
ag: *_i32(a,uint32(l0)+uint32(_consts[166]))=bZ
ah:eH= *_f64(a,uint32(c)+uint32(_consts[163]))
*_f64(a,uint32(c)+uint32(_consts[163]))=base.F64_sub(eH,aA)
b0=0
ai: *_i32(a,uint32(l0)+uint32(_consts[126]))=i
b1= *_i32(a,uint32(l0)+uint32(_consts[125]))
if b1!=0{goto aj
}
ak:b2=0
eA= *_i64(a,uint32(c)+uint32(_consts[164]))
Fn29427(m,l0,l0+383424,c+256,base.B2i32(b1==b2),g,eA)
a=m.M
if b0==b2{goto al
}
am:eb= *_i32(a,uint32(l0)+uint32(_consts[125]))
*_u8(a,uint32(l1)+4)=uint8(base.B2i32(eb!=0))
ec=int32(*_u8(a,uint32(l0)+uint32(_consts[146])))
b3=int32(*_u8(a,uint32(aF+ec)))
*_i32(a,uint32(l1)+16)=base.B2i32(b3!=3)&base.B2i32(b3!=6)
an:m.G0=b+432
return
w:aH=0
base.MemoryFill(m,aF,aH,int32(23772))
*_u8(a,uint32(l0)+uint32(_consts[146]))=uint8(aH)
goto x
y:V=0
goto k
z:V=1
goto k
A:aI= *_i32(a,uint32(d)+uint32(_consts[139]))
cK= *_i32(a,uint32(d+aI<<2)+uint32(_consts[147]))
*_i32(a,uint32(d)+uint32(_consts[148]))=cK
cL= *_i32(a,uint32(l0)+uint32(_consts[138]))
W=1
*_i32(a,uint32(l0)+uint32(_consts[138]))=cL-W
*_i32(a,uint32(d)+uint32(_consts[139]))=aI+W
cM= *_i32(a,uint32(l0))
cN= *_i32(a,uint32(cM)+236)
cO=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
aJ=Fn29254(m,cN,cO)
a=m.M
cP= *_i32(a,uint32(l0))
cQ= *_i32(a,uint32(cP)+236)
cR=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
cS=Fn29255(m,cQ,cR)
a=m.M
if cS<=aJ{goto ao
}
X=aJ
ap:aL= *_i32(a,uint32(l0)+uint32(_consts[135]))
if aL<X{goto aq
}
aM=X
ar: *_i32(a,uint32(l0)+uint32(_consts[135]))=aM
as:aN= *_i32(a,uint32(d)+uint32(_consts[148]))
y= *_i32(a,uint32(l0)+uint32(_consts[135]))
if y<aN{goto at
}
z=aN
au: *_i32(a,uint32(d)+uint32(_consts[159]))=2000
*_i32(a,uint32(d)+uint32(_consts[157]))=base.B2i32(y<=z)
aO= *_i32(a,uint32(l0)+uint32(_consts[145]))
if aO!=0{goto av
}
aQ=W
aw: *_i32(a,uint32(d)+3012)=aQ
aR= *_i32(a,uint32(l0)+uint32(_consts[153]))
if aR<z{goto d
}
if aR<3{goto d
}
cV=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
if cV&1==0{goto d
}
cW= *_i32(a,uint32(l0)+uint32(_consts[132]))
if z<cW{goto d
}
ed= *_i64(a,uint32(l0)+uint32(_consts[168]))
if uint64(ed)<32769{goto ax
}
d: *_i32(a,uint32(d)+3012)=0
ax:Fn29208(m,l0,l2)
a=m.M
cX=m.ExcPending
if cX!=0{goto p
}
A=0
Y=d+5016
ay:cY= *_i32(a,uint32(d)+uint32(_consts[169]))
if cY<=A{goto an
}
aS=int32(*_u8(a,uint32(A+(d+256))))
cZ= *_i32(a,uint32(l0)+uint32(_consts[154]))
if cZ==1{goto az
}
C=aS&255
if C==0{goto aA
}
dc=Fn28608(m,l0)
a=m.M
if dc!=0{goto aB
}
ac=10
aC:be= *_i32(a,uint32(l0)+uint32(_consts[161]))
at=base.I64_extend_i32_s(be)
dd= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(dd)+uint32(_consts[148]))
ci=base.I64_extend_i32_s(bf)
if 3<uint32(C){goto r
}
if C==1{goto r
}
cj=at*base.I64_extend_i32_u(ac)*ci
aD:bg= *_i32(a,uint32(l0)+uint32(_consts[170]))
bh=be>>5
if bh<bg{goto aE
}
bi=bh
aF:au=base.I64_extend_i32_s(bi)
ck=base.I64_div_s(cj,base.I64_extend_i32_s(ac+bf-1))
if au<ck{goto aG
}
cl=au
aH:if C&254==4{goto aI
}
av=cl
aJ:cm=int64(*_i32(a,uint32(l0)+uint32(_consts[171])))
if av<cm{goto aK
}
R=cm
aL:bj= *_i32(a,uint32(l0)+uint32(_consts[172]))
if bj!=0{goto aM
}
cp=R
aN:D=base.I32_wrap_i64(cp)
h: *_i32(a,uint32(Y))=D
A=A+1
Y=Y+4
goto ay
ao:cT= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(cT)+uint32(_consts[150]))
if aK<=0{goto as
}
X=aK
goto ap
aq:aM=aL
goto ar
at: *_i32(a,uint32(d)+uint32(_consts[148]))=y
z=y
goto au
av:cU= *_i32(a,uint32(l0)+uint32(_consts[151]))
if cU!=0{goto aO
}
aP=1
aP:aQ=aP
goto aw
aO:aP=aO
goto aP
p:return
az:aT=aS&255
if aT==0{goto aQ
}
q= *_i32(a,uint32(l0))
aq= *_i64(a,uint32(q)+uint32(_consts[173]))
eg= *_i64(a,uint32(q)+uint32(_consts[174]))
Q=aq-eg
c3=Fn28608(m,l0)
a=m.M
if c3==0{o=Q
goto s
}
c4=int32(*_u8(a,uint32(l0)+uint32(_consts[175])))
if c4==0{goto aR
}
aS:b5=0-aq
if Q<b5{goto aT
}
b6=b5
aU:o=b6
s:r= *_i32(a,uint32(l0)+uint32(_consts[161]))
eh=base.I64_div_s(aq,int64(100))
B= *_i32(a,uint32(l0)+uint32(_consts[176]))
if B!=0{goto aV
}
ar=base.I64_extend_i32_s(r)
t:c6= *_i32(a,uint32(q)+uint32(_consts[177]))
if c6==0{goto aW
}
a6=200
c7= *_i32(a,uint32(l0)+uint32(_consts[178]))
c8= *_i32(a,uint32(l0)+uint32(_consts[179]))
c9= *_i32(a,uint32(l0)+uint32(_consts[180]))
a7=13568
da= *_i32(a,uint32(l0)+uint32(_consts[181]))
a8= *_i32(a,uint32(c7+c8*c9*a7+da*a7)+uint32(_consts[182]))
a9=a8>>4
if a9<=a6{goto aX
}
ba=a9
aY:p=base.I64_extend_i32_s(a8)
ab=ba
aZ:b7=eh+1
if 0<o{goto a0
}
if 0<=o{x=p
goto u
}
el=base.I64_div_s(o,b7)
cb=0-el
cc=int64(*_i32(a,uint32(l0)+uint32(_consts[183])))
if cb<cc{goto a1
}
cd=cc
a2:em=base.I64_div_s(base.I64_extend32_s(cd)*p,int64(200))
x=em+p
u:bb= *_i32(a,uint32(l0)+uint32(_consts[172]))
if bb!=0{goto a3
}
as=x
a4:cg=2147483647
if cg<=as{goto a5
}
ch=as
a6:bc=base.I32_wrap_i64(ch)
if bc<ab{goto a7
}
bd=bc
a8:D=bd
goto h
aQ:c0= *_i32(a,uint32(l0)+uint32(_consts[184]))
if c0==0{goto a9
}
aW=32
ay= *_f64(a,uint32(l0)+uint32(_consts[185]))
eB=Fn37889(m,base.F64_add(base.F64_add(ay,ay),float64(-16)))
a=m.M
aX=base.I32_trunc_sat_f64_s(eB)
if aX<=aW{goto ba
}
aa=aX
bb:ef=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
cz=base.F64_mul(ay,float64(0.5))
aY= *_i32(a,uint32(l0)+uint32(_consts[125]))
if base.F64_gt(cz,base.F64_convert_i32_s(aY))!=0{goto bc
}
aZ=aa
bd:P=ef*base.I64_extend_i32_s(aZ+16)>>4
i:c2=Fn29512(m,l0,P)
a=m.M
D=c2
goto h
a9:c1= *_i32(a,uint32(l0))
b4= *_i64(a,uint32(c1)+uint32(_consts[186]))
if b4<=4294967295{goto be
}
w=2147483647
bf:Z= *_i32(a,uint32(l0)+uint32(_consts[179]))
if Z<2{P=w
goto i
}
if 536870910<w{P=w
goto i
}
aU=3
if uint32(aU)<=uint32(Z){goto bg
}
aV=Z
bh:P=w<<(uint(base.I64_extend_i32_u(aV-1))%64)
goto i
be:ee=base.I64_div_s(b4,int64(2))
w=base.I64_extend32_s(ee)
goto bf
bg:aV=aU
goto bh
ba:aa=aW
goto bb
bc:aZ=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aa*aY),cz))
goto bd
aR:c5=int32(*_u8(a,uint32(l0)+uint32(_consts[187])))
if c5!=1{o=Q
goto s
}
goto aS
aT:b6=Q
goto aU
aV:switch aT-2{case 0,2:goto bi
default:}
a2= *_i32(a,uint32(q)+uint32(_consts[148]))
ej=base.I64_div_s(base.I64_extend_i32_s(r)*base.I64_extend_i32_s(a2)*100,base.I64_extend_i32_s(a2*100+B))
ar=ej
goto t
bi:a0= *_i32(a,uint32(q)+uint32(_consts[148]))
a1=100
ei=base.I64_div_s(base.I64_extend_i32_s(a0)*(base.I64_extend_i32_s(B+a1)*base.I64_extend_i32_s(r)),base.I64_extend_i32_s(a0*a1+B))
ar=ei
goto t
aW:a3=200
a4=r>>4
if a4<=a3{goto bj
}
a5=a4
bk:p=ar
ab=a5
goto aZ
bj:a5=a3
goto bk
aX:ba=a6
goto aY
a0:b8=base.I64_div_s(o,b7)
b9=int64(*_i32(a,uint32(l0)+uint32(_consts[188])))
if b8<b9{goto bl
}
ca=b9
bm:ek=base.I64_div_s(base.I64_extend32_s(ca)*p,int64(-200))
x=ek+p
goto u
bl:ca=b8
goto bm
a1:cd=cb
goto a2
a3:ce=base.I64_div_s(base.I64_extend_i32_s(r)*base.I64_extend_i32_u(bb),int64(100))
if x<ce{goto bn
}
cf=ce
bo:as=cf
goto a4
bn:cf=x
goto bo
a5:ch=cg
goto a6
a7:bd=ab
goto a8
aA:en=int64(*_i32(a,uint32(l0)+uint32(_consts[161])))
db=Fn29512(m,l0,en*25)
a=m.M
D=db
goto h
aB:ac=6
goto aC
r:cj=ci*at
goto aD
aE:bi=bg
goto aF
aG:cl=ck
goto aH
aI:av=au
goto aJ
aK:R=av
goto aL
aM:cn=base.I64_div_s(base.I64_extend_i32_u(bj)*at,int64(100))
if R<cn{goto bp
}
co=cn
bq:cp=co
goto aN
bp:co=R
goto bq
B:df= *_i32(a,uint32(l0))
dg= *_i32(a,uint32(df)+236)
dh=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
bk=Fn29254(m,dg,dh)
a=m.M
di= *_i32(a,uint32(l0))
dj= *_i32(a,uint32(di)+236)
dk=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
dl=Fn29255(m,dj,dk)
a=m.M
if dl<=bk{goto br
}
ad=bk
bs:bm= *_i32(a,uint32(l0)+uint32(_consts[135]))
if bm<ad{goto bt
}
bn=ad
bu: *_i32(a,uint32(l0)+uint32(_consts[135]))=bn
bv:goto C
br:dm= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(dm)+uint32(_consts[150]))
if bl<=0{goto bv
}
ad=bl
goto bs
bt:bn=bm
goto bu
e:s=ah
g=f
k=ag
goto b
l:ag=bw
ah=0
goto e
D:F=1
if bq==0{bw=F
goto l
}
ae=0
br= *_i32(a,uint32(b)+156)
if br<4{ag=F
ah=ae
goto e
}
do= *_i32(a,uint32(l0)+uint32(_consts[153]))
if do<=br{s=ae
g=f
k=F
goto b
}
dp=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
if dp!=1{goto m
}
bs=0
dq= *_i32(a,uint32(e)+uint32(_consts[142]))
dr= *_i32(a,uint32(l0))
ds= *_i32(a,uint32(dr)+uint32(_consts[130]))
if ds!=0{goto bw
}
bt=base.B2i32(base.F64_ge(az,float64(0.995))==bs)|base.B2i32(dq<99)
bx:if bt!=0{goto m
}
s=ae
g=f
k=F
goto b
bw:bt=base.B2i32(base.F64_ge(az,float64(0.999))==bs)
goto bx
n:h=f
goto c
E:dw= *_i32(a,uint32(l0)+uint32(_consts[189]))
if dw<129{goto G
}
goto F
H:dA= *_i32(a,uint32(l0)+uint32(_consts[190]))
if g&base.B2i32(dA!=0)!=0{goto I
}
h=f
goto c
J: *_i32(a,uint32(l0)+uint32(_consts[138]))=0
goto K
L:dD= *_i32(a,uint32(l0)+uint32(_consts[138]))
bA=1
*_i32(a,uint32(l0)+uint32(_consts[138]))=dD-bA
dE= *_i32(a,uint32(e)+uint32(_consts[139]))
*_i32(a,uint32(e)+uint32(_consts[139]))=dE+bA
goto M
N:eo= *_i64(a,uint32(l0)+uint32(_consts[191]))
*_i64(a,uint32(b)+424)=eo
ep= *_i64(a,uint32(l0)+uint32(_consts[192]))
*_i64(a,uint32(b)+416)=ep
eq= *_i64(a,uint32(l0)+uint32(_consts[193]))
*_i64(a,uint32(b)+408)=eq
er= *_i64(a,uint32(l0)+uint32(_consts[126]))
*_i64(a,uint32(b)+400)=er
dI= *_i32(a,uint32(l0)+uint32(_consts[125]))
if dI==0{goto by
}
bO=bB
bz:es= *_i64(a,uint32(b)+424)
*_i64(a,uint32(l0)+uint32(_consts[191]))=es
et= *_i64(a,uint32(b)+416)
*_i64(a,uint32(l0)+uint32(_consts[192]))=et
eu= *_i64(a,uint32(b)+408)
*_i64(a,uint32(l0)+uint32(_consts[193]))=eu
ev= *_i64(a,uint32(b)+400)
*_i64(a,uint32(l0)+uint32(_consts[126]))=ev
N=bO
goto O
by:bC=0
n=bC
aj=c+36564
K=bC
L=f
bA:if n==15{goto j
}
u= *_i32(a,uint32(aj))
if u==0{goto j
}
if k!=0{goto bB
}
bD= *_i32(a,uint32(l0)+uint32(_consts[135]))
if bD<=K{goto j
}
bE=u+K
ak=bD-bE
bF=0
if bF<ak{goto bC
}
bG=bF
bD:if n!=0{goto bE
}
bH=E
bF:al=u-bH
if ak<al{goto bG
}
bI=al
bH:if n!=0{goto bI
}
bJ:dL= *_i32(a,uint32(l0))
dM= *_i32(a,uint32(dL)+uint32(_consts[130]))
dN=Fn29419(m,I,G,J,H,h,bI,al,c+45096,c+45100,dM,0)
a=m.M
bM=bE
bN=dN+L
bK:n=n+1
aj=aj+4
K=bM
L=bN
goto bA
bL:dO=base.I32_div_s(L,n)
*_i32(a,uint32(c)+uint32(_consts[194]))=dO
dP=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
bO=base.B2i32(dP!=1)
goto bz
j:goto bL
bB:bM=u+K
bN=L
goto bK
bC:bG=ak
goto bD
bE:bH=0
goto bF
bG:bI=bG
goto bH
bI:dJ= *_i32(a,uint32(l0)+uint32(_consts[126]))
bJ=dJ+u*240
dK= *_i32(a,uint32(c)+uint32(_consts[137]))
bK= *_i32(a,uint32(dK)+4)
if uint32(bJ)<uint32(bK){goto bM
}
bL=bK
bN: *_i32(a,uint32(l0)+uint32(_consts[126]))=bL
goto bJ
bM:bL=bJ
goto bN
P: *_i32(a,uint32(l0)+uint32(_consts[126]))=i
bP=5400
bQ=c+45096
bR=c+45100
dQ= *_i32(a,uint32(l0))
dR= *_i32(a,uint32(dQ)+uint32(_consts[130]))
dS=Fn29419(m,I,G,J,H,h,j,0,bQ,bR,dR,N)
a=m.M
if dS<=bP{goto bO
}
bS=bP
bP: *_i32(a,uint32(c)+uint32(_consts[158]))=1065353216
*_i32(a,uint32(c)+uint32(_consts[159]))=bS
goto f
bO:dT= *_i32(a,uint32(l0))
dU= *_i32(a,uint32(dT)+uint32(_consts[130]))
dV=Fn29419(m,I,G,J,H,h,j,0,bQ,bR,dU,N)
a=m.M
bS=dV
goto bP
Q:bU=am
goto R
S:bV=bU
goto T
U:d1= *_i32(a,uint32(l0)+uint32(_consts[190]))
if d1==0{goto f
}
goto V
W:eE= *_f64(a,uint32(b)+8)
aA=eE
goto X
Y:cr=base.I64_div_s(cq,int64(100))
cs=int64(*_i32(a,uint32(l0)+uint32(_consts[171])))
if cr<cs{goto bQ
}
ct=cs
bR:cu=ct
goto Z
bQ:ct=cr
goto bR
ab:cx=T
goto ac
ad:ax=aw
goto ae
g:if l2!=0{goto ah
}
b0=1
goto ai
af:bZ=bX
goto ag
aj:d7= *_i32(a,uint32(c)+uint32(_consts[137]))
d8= *_i32(a,uint32(d7)+4)
d9= *_i32(a,uint32(c)+uint32(_consts[148]))
cC=float64(0)
v=i
U=cC
ao=0
aC=cC
bS:if uint32(d8)<=uint32(v){goto v
}
if d9<=ao{goto v
}
eI= *_f64(a,uint32(v+32))
eJ= *_f64(a,uint32(v+16))
v=v+240
U=base.F64_add(U,eI)
ao=ao+1
aC=base.F64_add(aC,eJ)
goto bS
bT: *_i32(a,uint32(c)+uint32(_consts[195]))=base.I32_trunc_sat_f64_s(base.F64_div(aC,base.F64_add(U,cD)))
goto ak
bU:if base.F64_lt(U,float64(0))!=0{goto bV
}
cD=float64(1e-06)
bW:goto bT
v:goto bU
bV:cD=float64(-1e-06)
goto bW
al: *_i64(a,uint32(c)+uint32(_consts[196]))=4294967297
ea= *_i32(a,uint32(l0))
*_i32(a,uint32(ea)+uint32(_consts[134]))=g
goto am
}
func Fn35145(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,e,I,w,x,aK,d,b4,b5,aL,aM,q,u,r,v,s int32
var f,y,b6,J,b7,b8,z,aN,aO,ak,aP,b9,aQ,aR,ca,aS int32
var cb,al,aT,cc,aU,aV,cd,g,h,j,K,ce,aW,cf,aX,aY int32
var aZ,cg,am,ch,a0,ci,a1,an,a2,L,cj,ck,a3,cl,a4,a5 int32
var ao,n,a6,p,a7,a8,cm,cn,a9,co,ba,bb,bc,A,N,cp int32
var cq,B,bd,be,ap,bf,bg,cr,bh,cs,aq,bi,ct,ar,bj,cu int32
var O,P,cv,bk,as,bl,cw,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,cx,Q,R,S,T,U,o,b,i,c,V,cy,cz,cA,C int32
var W,cB,bw,bx,by,cC,X,bz,t,Y,Z,cD,bA,bB,at,bC int32
var bD,cE,bE,cF,au,bF,cG,aa,bG,cH,cI,cJ,ab,bH,bI,cK int32
var bJ,cL,av,bK,cM,cN,bL,aw,cO,ax,cP,cQ,bM,bN,bO,ay int32
var bP,cR,az,bQ,cS,cT,aA,bR,cU,D,ac,cV,aB,cW,aC,E int32
var aD,F,aE,bS,cX,bT,bU,cY,ad,aF,aG,bV,aH,bW,bX,aI int32
var bY,bZ,b0,ae,aJ,G,H,cZ,b1,b2,b3,af,ag,ah,ai,c0 int32
var k,l int32
_=cZ
aj= *_i32(a,uint32(l0)+4)
if aj==0{goto j
}
e= *_i32(a,uint32(l0)+20)
I= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(I){goto j
}
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
if uint32(x)<=uint32(w){goto A
}
j: *_i32(a,uint32(l1))=1
return
A:aK= *_i32(a,uint32(aj)+56)
if aK!=0{goto B
}
if uint32(w)<=uint32(x){goto C
}
d= *_i32(a,uint32(aj)+8)
b4=int32(*_u16(a,uint32(d)+6))
b5= *_i32(a,uint32(l0)+24)
aL=I
aM=b5
q=x
u=int32(uint32(b4)>>7)
D:r=aL
v=aM
s=0
E:f=q+s
y= *_i32(a,uint32(l0)+4)
b6= *_i32(a,uint32(y)+52)
if b6==10{goto F
}
g=r
h=v
G:j=int32(*_u16(a,uint32(f)))
if uint32(j)<=160{goto H
}
am=int32(*_u16(a,uint32(d)+2))
if j!=8204{goto I
}
if am&65535==0{aI=g
bY=h
goto k
}
ci=0
*_u16(a,uint32(d)+2)=uint16(ci)
Q=g
R=8204
S=h
T=232
U=u
d:o=R
b=Q
i=S
c=T
V=U
l:cy=int32(*_u16(a,uint32(d)+6))
if cy!=256{goto b
}
if am&65535!=2673{goto b
}
if uint32(o-2384)<4294967216{goto b
}
cz=int32(*_u8(a,uint32(o)+uint32(_consts[197])))
if cz&1==0{goto b
}
cA=0
*_u16(a,uint32(d)+2)=uint16(cA)
C=c<<16|c
W=C|59392
if uint32(b)<uint32(e){goto J
}
aa= *_i32(a,uint32(l0)+4)
if C&16711680!=0{goto K
}
ab=aa
L:bH=int32(*_i8(a,uint32(ab)+63))
bI=1
cK=bH+bI
*_u8(a,uint32(ab)+63)=uint8(cK)
bJ=76
cL=int32(uint32(W)>>8)
*_u8(a,uint32(bH+ab+bJ))=uint8(cL)
av= *_i32(a,uint32(l0)+4)
bK=int32(*_i8(a,uint32(av)+63))
cM=bK+bI
*_u8(a,uint32(av)+63)=uint8(cM)
*_u8(a,uint32(av+bK+bJ))=uint8(c)
*_i32(a,uint32(l1))=15
k=b
l=f+2
a: *_i32(a,uint32(l0)+16)=k
*_i32(a,uint32(l0)+8)=l
return
c: *_i32(a,uint32(l1))=ai
c0= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c0)+56)=af
k=ag
l=ah
goto a
m:if uint32(w)<=uint32(G){af=ae
ag=aJ
ah=G
ai=0
goto c
}
H=int32(*_u16(a,uint32(G)))
cZ=base.B2i32(H&64512==56320)
if H&64512==56320{goto M
}
b1=ae
N:if H&64512==56320{goto O
}
b2=0
P:if H&64512==56320{goto Q
}
b3=12
R:af=b1
ag=aJ
ah=G+b2
ai=b3
goto c
B:ae=aK
aJ=I
G=x
goto m
C:k=I
l=x
goto a
S:k=b0
l=f+2
goto a
n:goto S
k:bZ=s+2
if uint32(q+bZ)<uint32(w){r=aI
v=bY
s=bZ
goto E
}
b0=aI
goto n
o:k=bW
l=bX
goto a
F: *_i32(a,uint32(y)+52)=0
J= *_i32(a,uint32(u*12)+uint32(_consts[198]))
if uint32(r)<uint32(e){goto T
}
aQ=int32(*_i8(a,uint32(y)+63))
aR=1
ca=aQ+aR
*_u8(a,uint32(y)+63)=uint8(ca)
aS=76
cb=239
*_u8(a,uint32(y+aQ+aS))=uint8(cb)
al= *_i32(a,uint32(l0)+4)
aT=int32(*_i8(a,uint32(al)+63))
cc=aT+aR
*_u8(a,uint32(al)+63)=uint8(cc)
*_u8(a,uint32(al+aT+aS))=uint8(J)
*_i32(a,uint32(l1))=15
k=r
l=f
goto a
p:aV=r+2
cd= *_i32(a,uint32(l1))
if 0<cd{bW=aV
bX=f
goto o
}
g=aV
h=aU
goto G
T:b7= *_i32(a,uint32(l0)+8)
b8=239
*_u8(a,uint32(r))=uint8(b8)
z=r+1
if v!=0{goto U
}
if!(uint32(e)<=uint32(z)){*_u8(a,uint32(z))=uint8(J)
aU=0
goto p
}
V:ak= *_i32(a,uint32(l0)+4)
aP=int32(*_i8(a,uint32(ak)+63))
b9=aP+1
*_u8(a,uint32(ak)+63)=uint8(b9)
*_u8(a,uint32(ak+aP+76))=uint8(J)
*_i32(a,uint32(l1))=15
k=z
l=f
goto a
U:aN=1
aO=(f-b7)>>(uint(aN)%32)-aN
*_i32(a,uint32(v))=aO
if uint32(e)<=uint32(z){goto V
}
*_u8(a,uint32(z))=uint8(J)
*_i32(a,uint32(v)+4)=aO
aU=v+8
goto p
H:K= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(K)+52)=j
if uint32(g)<uint32(e){goto W
}
aW=int32(*_i8(a,uint32(K)+63))
cf=aW+1
*_u8(a,uint32(K)+63)=uint8(cf)
*_u8(a,uint32(K+aW+76))=uint8(j)
*_i32(a,uint32(l1))=15
k=g
l=f+2
goto a
q:aZ=g+1
cg= *_i32(a,uint32(l1))
if 0<cg{b0=aZ
goto n
}
aI=aZ
bY=aY
goto k
X:aX=1
*_i32(a,uint32(h))=(f-ce+2)>>(uint(aX)%32)-aX
aY=h+4
goto q
W:ce= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(g))=uint8(j)
if h!=0{goto X
}
aY=0
goto q
e:bW=aH
bX=f+2
goto o
f:bV=f+2
if uint32(bV)<uint32(w){aL=ad
aM=aF
q=bV
u=aG
goto D
}
aH=ad
goto e
Y:a1=65535
an=j-2304
if 1151<uint32(an&a1){bm=g
bn=j
bo=h
bp=a1
bq=u
goto r
}
if uint32((j-2406)&65535)<=65533{goto Z
}
n=j
a6=1
p=u
aa:a7=n&255
a8=int32(*_u16(a,uint32(a7<<1)+uint32(_consts[199])))
cm= *_i32(a,uint32(d)+12)
cn=int32(*_u8(a,uint32(a7)+uint32(_consts[200])))
if cm&cn!=0{goto ab
}
a9= -1
co=int32(*_u16(a,uint32(d)+6))
if co!=768{goto ac
}
ba=a8
ad:if n!=2353{goto ae
}
bb=ba
af:bc=bb
ag:A=bc&65535
if a6==0{goto ah
}
O=g
P=h
ai:if n!=2417{bm=O
bn=n
bo=P
bp=A
bq=p
goto r
}
cv=int32(*_u16(a,uint32(d)+6))
if cv!=256{br=n
bs=P
bt=A
bu=p
bv=O
goto s
}
ad=O
aF=P
aG=p
goto f
I:if j!=8205{goto Y
}
ch=0
*_u16(a,uint32(d)+2)=uint16(ch)
if am&65535!=0{goto aj
}
a0=217
ak:Q=g
R=8205
S=h
T=a0
U=u
goto d
aj:a0=233
goto ak
s:cx=0
*_u16(a,uint32(d)+2)=uint16(cx)
o=br
b=bv
i=bs
c=bt
V=bu
goto l
r:br=bn
bs=bo
bt=bp
bu=bq
bv=bm
goto s
Z:a2=int32(uint32(an&65408)>>7)
L=an&1920
cj=int32(*_u16(a,uint32(d)+6))
if L!=cj{goto t
}
ck=int32(*_u8(a,uint32(d)+24))
if ck!=0{goto t
}
a4=1
al:if L!=256{goto am
}
switch j-2672{case 0:ao=2562
goto u
case 1:goto an
default:}
am:ao=j
u:n=ao-L
a6=a4
p=a2
goto aa
t:a3=0
*_u8(a,uint32(d)+24)=uint8(a3)
*_u16(a,uint32(d)+6)=uint16(L)
cl= *_i32(a,uint32(a2*12)+uint32(_consts[201]))
*_i32(a,uint32(d)+12)=cl
a4=a3
goto al
an:a5=2673
*_u16(a,uint32(d)+2)=uint16(a5)
ao=a5
goto u
ab:bc=a8
goto ag
ac:ba=a9
goto ad
ae:bb=a9
goto af
v:as= *_i32(a,uint32(l0)+4)
bl=int32(*_i8(a,uint32(as)+63))
cw=bl+1
*_u8(a,uint32(as)+63)=uint8(cw)
*_u8(a,uint32(as+bl+76))=uint8(N)
*_i32(a,uint32(l1))=15
o=n
b=B
i=bk
c=A
V=p
goto l
ah:N= *_i32(a,uint32(p*12)+uint32(_consts[198]))
if uint32(g)<uint32(e){goto ao
}
ap= *_i32(a,uint32(l0)+4)
bf=int32(*_i8(a,uint32(ap)+63))
bg=1
cr=bf+bg
*_u8(a,uint32(ap)+63)=uint8(cr)
bh=76
cs=239
*_u8(a,uint32(ap+bf+bh))=uint8(cs)
aq= *_i32(a,uint32(l0)+4)
bi=int32(*_i8(a,uint32(aq)+63))
ct=bi+bg
*_u8(a,uint32(aq)+63)=uint8(ct)
*_u8(a,uint32(aq+bi+bh))=uint8(N)
*_i32(a,uint32(l1))=15
Q=g
R=n
S=h
T=A
U=p
goto d
w:bj=g+2
cu= *_i32(a,uint32(l1))
if 0<cu{Q=bj
R=n
S=ar
T=A
U=p
goto d
}
O=bj
P=ar
goto ai
ap: *_u8(a,uint32(B))=uint8(N)
*_i32(a,uint32(h)+4)=be
ar=h+8
goto w
ao:cp= *_i32(a,uint32(l0)+8)
cq=239
*_u8(a,uint32(g))=uint8(cq)
B=g+1
if h!=0{goto aq
}
if uint32(e)<=uint32(B){bk=0
goto v
}
*_u8(a,uint32(B))=uint8(N)
ar=0
goto w
aq:bd=1
be=(q-cp+s+2)>>(uint(bd)%32)-bd
*_i32(a,uint32(h))=be
if uint32(B)<uint32(e){goto ap
}
bk=h+4
goto v
g:if uint32(E)<uint32(e){goto ar
}
aE= *_i32(a,uint32(l0)+4)
bS=int32(*_i8(a,uint32(aE)+63))
cX=bS+1
*_u8(a,uint32(aE)+63)=uint8(cX)
*_u8(a,uint32(aE+bS+76))=uint8(c)
*_i32(a,uint32(l1))=15
k=E
l=f+2
goto a
as:cW=int32(uint32(W)>>8)
*_u8(a,uint32(b)+1)=uint8(cW)
aC=X
E=b+2
aD=by
F=0
goto g
b:if c!=232{goto at
}
cP=232
*_u16(a,uint32(d)+2)=uint16(cP)
if uint32(e)<=uint32(b){goto h
}
cQ= *_i32(a,uint32(l0)+8)
bM=1
bN=(q-cQ+s+2)>>(uint(bM)%32)-bM
au: *_u8(a,uint32(b))=uint8(c)
bO=b+1
if i!=0{goto av
}
D=bO
ac=0
i:cV= *_i32(a,uint32(l1))
if cV<=0{ad=D
aF=ac
aG=V
goto f
}
aH=D
goto e
J:cB= *_i32(a,uint32(l0)+8)
bw=1
bx=(q-cB+s+2)>>(uint(bw)%32)
by=bx-bw
if uint32(C)<65536{goto aw
}
cC=int32(uint32(C)>>16)
*_u8(a,uint32(b))=uint8(cC)
X=b+1
if i==0{goto ax
}
bz=bx-2
*_i32(a,uint32(i))=bz
t=X
Y=i+4
Z=bz
ay:if uint32(e)<=uint32(t){bB=t
goto x
}
cD=int32(uint32(W)>>8)
*_u8(a,uint32(t))=uint8(cD)
bA=t+1
if Y==0{aC=t
E=bA
aD=Z
F=0
goto g
}
*_i32(a,uint32(Y))=Z
aC=t
E=bA
aD=Z
F=Y+4
goto g
x:at= *_i32(a,uint32(l0)+4)
bC=int32(*_i8(a,uint32(at)+63))
bD=1
cE=bC+bD
*_u8(a,uint32(at)+63)=uint8(cE)
bE=76
cF=int32(uint32(W)>>8)
*_u8(a,uint32(at+bC+bE))=uint8(cF)
au= *_i32(a,uint32(l0)+4)
bF=int32(*_i8(a,uint32(au)+63))
cG=bF+bD
*_u8(a,uint32(au)+63)=uint8(cG)
*_u8(a,uint32(au+bF+bE))=uint8(c)
*_i32(a,uint32(l1))=15
k=bB
l=f+2
goto a
ax:if uint32(X)<uint32(e){goto as
}
bB=X
goto x
aw:t=b
Y=i
Z=by
goto ay
K:bG=int32(*_i8(a,uint32(aa)+63))
cH=bG+1
*_u8(a,uint32(aa)+63)=uint8(cH)
cI=int32(uint32(C)>>16)
*_u8(a,uint32(aa+bG+76))=uint8(cI)
cJ= *_i32(a,uint32(l0)+4)
ab=cJ
goto L
az:aB=f+2
if o&63488!=55296{af=o
ag=b
ah=aB
ai=10
goto c
}
if o&1024==0{ae=o
aJ=b
G=aB
goto m
}
af=o
ag=b
ah=aB
ai=12
goto c
av: *_i32(a,uint32(i))=bN
D=bO
ac=i+4
goto i
h:aA= *_i32(a,uint32(l0)+4)
bR=int32(*_i8(a,uint32(aA)+63))
cU=bR+1
*_u8(a,uint32(aA)+63)=uint8(cU)
*_u8(a,uint32(aA+bR+76))=uint8(c)
*_i32(a,uint32(l1))=15
k=b
l=f+2
goto a
aA:if c&65280==0{goto h
}
az= *_i32(a,uint32(l0)+4)
bQ=int32(*_i8(a,uint32(az)+63))
cS=bQ+1
*_u8(a,uint32(az)+63)=uint8(cS)
cT=int32(uint32(c)>>8)
*_u8(a,uint32(az+bQ+76))=uint8(cT)
goto h
y:ay= *_i32(a,uint32(l0)+4)
bP=int32(*_i8(a,uint32(ay)+63))
cR=bP+1
*_u8(a,uint32(ay)+63)=uint8(cR)
*_u8(a,uint32(ay+bP+76))=uint8(c)
*_i32(a,uint32(l1))=15
k=ax
l=f+2
goto a
aB:if uint32(e)<=uint32(ax){goto y
}
*_u8(a,uint32(b)+1)=uint8(c)
D=b+2
ac=0
goto i
at:if c==65535{goto az
}
if uint32(e)<=uint32(b){goto aA
}
cN= *_i32(a,uint32(l0)+8)
bL=1
aw=(q-cN+s+2)>>(uint(bL)%32)-bL
if uint32(c)<=255{bN=aw
goto au
}
cO=int32(uint32(c)>>8)
*_u8(a,uint32(b))=uint8(cO)
ax=b+1
if i==0{goto aB
}
*_i32(a,uint32(i))=aw
if uint32(e)<=uint32(ax){goto y
}
*_u8(a,uint32(b)+1)=uint8(c)
*_i32(a,uint32(i)+4)=aw
D=b+2
ac=i+8
goto i
z:bU=aC+2
cY= *_i32(a,uint32(l1))
if 0<cY{aH=bU
goto e
}
ad=bU
aF=bT
aG=V
goto f
aC: *_i32(a,uint32(F))=aD
bT=F+4
goto z
ar: *_u8(a,uint32(E))=uint8(c)
if F!=0{goto aC
}
bT=0
goto z
M:b1=H+ae<<10-56613888
goto N
O:b2=2
goto P
Q:b3=10
goto R
}
func Fn35786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,ab,bq,aC,aD,h,aE,ac,d,n,i,K,aF,br,bs,aG int32
var aH,aI,bt,bu,bv,aJ,ad,F,aK,g,r,G,bw,bx,aL,aM int32
var by,bz,bA,ae,af,bB,bC,bD,bE,p,q,aN,aO,o,aP,ag int32
var aQ,bF,aR,bG,ah,ai,aj,bH,aS,bI,s,e,L,ak,k,bJ int32
var bK,aT,aU,bL,bM,bN,al,am,an,ao,bO,ap,bP,bQ,bR,aV int32
var N,aq,O,P,Q,aW,R,S,aX,aY,ar,T,as,U,c,j int32
var l,bS,bT,aZ,a0,bU,bV,bW,a1,at,H,a2,f,t,u,bX int32
var bY,a3,a4,bZ,b0,b1,au,av,b2,b3,b4,b5,V,v,I,a5 int32
var a6,w,x,y,a7,a8,a9,ba,bb,W,z,aw,X,b6,bc,Y int32
var ax,ay,A,B,bd,be,bf,bg,bh,bi,bj,az,C,bk,Z,b7 int32
var bl,aa,aA,aB,bm,D,E,J,b8,bn,b9,bo,bp int32
b=l5
ab=0
bq= *_i32(a,uint32(l6))
if ab<bq{goto v
}
if l1<0{goto b
}
if l4< -1{goto b
}
aC=0
if base.B2i32(l3==aC)&base.B2i32(l4!=aC)!=0{goto b
}
aD=0
if base.B2i32(l0==aD)&base.B2i32(l1!=aD)!=0{goto b
}
if 1114111<b{goto b
}
if b&-2048!=55296{goto w
}
b: *_i32(a,uint32(l6))=1
return
v:return
w:if l0!=0{goto x
}
h=0
y:if l4== -1{goto z
}
aO=base.I32_div_s(h-l0,int32(3))
if l3!=0{goto A
}
o=0
B:aP=(o-l3)>>1
if aO<aP{goto C
}
ag=aP
D:if ag<3{goto E
}
aQ=int32(uint32(b)>>6)
bF=aQ| -64
aR=int32(uint32(b)>>12)
bG=aR| -32
ah=63
ai= -128
aj=b&ah|ai
bH=int32(uint32(b)>>18)| -16
aS=aQ&ah|ai
bI=aR&ah|ai
s=l3
e=l0
L=ag
q:ak=s+2
k=int32(*_u16(a,uint32(s)))
if uint32(k)<=127{goto F
}
if uint32(k)<=2047{goto G
}
if uint32((k- -8192)&65535)<=63487{goto H
}
al=L-1
if al==0{R=s
S=e
goto I
}
if k&1024!=0{goto r
}
am=int32(*_u16(a,uint32(ak)))
if am&64512!=56320{goto r
}
an=63
ao=128
bO=am&an|ao
*_u8(a,uint32(e)+3)=uint8(bO)
ap=k<<10+am-56613888
bP=int32(uint32(ap)>>18)|240
*_u8(a,uint32(e))=uint8(bP)
bQ=int32(uint32(ap)>>6)&an|ao
*_u8(a,uint32(e)+2)=uint8(bQ)
bR=int32(uint32(ap)>>12)&an|ao
*_u8(a,uint32(e)+1)=uint8(bR)
aV=4
O=e+aV
P=al
Q=s+aV
s:aW=1
if aW<P{s=Q
e=O
L=P-aW
goto q
}
R=Q
S=O
I:aX=base.I32_div_s(h-S,int32(3))
aY=(o-R)>>1
if aX<aY{goto J
}
ar=aY
K:if 3<=ar{s=R
e=S
L=ar
goto q
}
T=R
as=S
L:if uint32(T)<uint32(o){goto M
}
a5=T
a6=as
N:w=a6
x=a5
y=ab
e:if uint32(o)<=uint32(x){D=w
E=y
goto c
}
if uint32(b)<128{goto O
}
a7=2
P:if 2048<=uint32(b){goto Q
}
a8=a7
R:if uint32(b)<65536{goto S
}
a9=4
T:if 57344<=uint32(b){goto U
}
ba=0
V:if uint32(b)<55296{goto W
}
bb=ba
X:W=x
z=y
Y:aw=W+2
X=int32(*_u16(a,uint32(W)))
if uint32(X)<=127{Y=z+1
goto f
}
if uint32(X)<=2047{Y=z+2
goto f
}
if X&63488!=55296{Y=z+3
goto f
}
if X&1024!=0{goto k
}
if uint32(o)<=uint32(aw){goto k
}
b6=int32(*_u16(a,uint32(aw)))
if b6&64512!=56320{goto k
}
bc=4
ax=z+bc
ay=W+bc
Z:if uint32(ay)<uint32(o){W=ay
z=ax
goto Y
}
D=w
E=ax
c:J=E+(D-l0)
if l2!=0{goto aa
}
ab:if l6==0{goto g
}
if J<0{goto g
}
b8= *_i32(a,uint32(l6))
if 0<b8{goto g
}
if J<l1{goto ac
}
if l1==J{goto ad
}
bo=15
ae:bp=bo
af: *_i32(a,uint32(l6))=bp
g:return
x:h=l0+l1
goto y
ag: *_i32(a,uint32(l6))=10
return
d:bd=int32(*_u16(a,uint32(A)))
if bd==0{D=d
E=B
goto c
}
if uint32(b)<128{goto ah
}
be=2
ai:if 2048<=uint32(b){goto aj
}
bf=be
ak:if uint32(b)<65536{goto al
}
bg=4
am:if 57344<=uint32(b){goto an
}
bh=0
ao:if uint32(b)<55296{goto ap
}
bi=bh
aq:bj=bd
az=A
C=B
ar:bk=az+2
Z=bj&65535
if uint32(Z)<=127{aa=C+1
goto h
}
if uint32(Z)<=2047{aa=C+2
goto h
}
if Z&63488!=55296{aa=C+3
goto h
}
if Z&1024!=0{goto t
}
b7=int32(*_u16(a,uint32(bk)))
if b7&64512!=56320{goto t
}
bl=4
aA=C+bl
aB=az+bl
as:bm=int32(*_u16(a,uint32(aB)))
if bm!=0{bj=bm
az=aB
C=aA
goto ar
}
D=d
E=aA
goto c
z:aE=int32(*_u16(a,uint32(l3)))
if aE==0{goto at
}
ac=l3
d=l0
n=aE
au:i=ac+2
K=n&65535
if uint32(K)<=127{goto av
}
if uint32(K)<=2047{goto aw
}
if uint32((n- -8192)&65535)<=63487{goto ax
}
if K&1024!=0{goto u
}
aJ=int32(*_u16(a,uint32(i)))
if aJ&64512!=56320{goto u
}
ad=ac+4
F=K<<10+aJ-56613888
ay:if uint32(F-1114112)<4293910528{g=F
r=ad
G=0
goto l
}
if uint32(F)<65536{goto az
}
aK=4
aA:g=F
r=ad
G=aK
l:if h-d<G{A=r
B=G
goto d
}
if uint32(g)<=2047{goto aB
}
if uint32(g)<=65535{goto aC
}
ae=63
af=128
bB=g&ae|af
*_u8(a,uint32(d)+3)=uint8(bB)
bC=int32(uint32(g)>>18)|240
*_u8(a,uint32(d))=uint8(bC)
bD=int32(uint32(g)>>6)&ae|af
*_u8(a,uint32(d)+2)=uint8(bD)
bE=int32(uint32(g)>>12)&ae|af
*_u8(a,uint32(d)+1)=uint8(bE)
p=r
q=d+4
a:aN=int32(*_u16(a,uint32(p)))
if aN!=0{ac=p
d=q
n=aN
goto au
}
D=q
E=0
goto c
at:D=l0
E=ab
goto c
av:if!(uint32(h)<=uint32(d)){*_u8(a,uint32(d))=uint8(n)
p=i
q=d+1
goto a
}
A=i
B=1
goto d
aw:aF=2
if h-d<aF{A=i
B=aF
goto d
}
br=n&63|128
*_u8(a,uint32(d)+1)=uint8(br)
bs=int32(uint32(n)>>6)|192
*_u8(a,uint32(d))=uint8(bs)
p=i
q=d+2
goto a
ax:aG=3
if h-d<aG{A=i
B=aG
goto d
}
aH=63
aI=128
bt=n&aH|aI
*_u8(a,uint32(d)+2)=uint8(bt)
bu=int32(uint32(n)>>6)&aH|aI
*_u8(a,uint32(d)+1)=uint8(bu)
bv=int32(uint32(n&61440)>>12)|224
*_u8(a,uint32(d))=uint8(bv)
p=i
q=d+3
goto a
aD:g=b
r=i
G=3
goto l
aE:if h-d<=0{A=i
B=1
goto d
}
*_u8(a,uint32(d))=uint8(b)
p=i
q=d+1
goto a
u:if base.B2i32(0<=b)==0{goto aF
}
if uint32(b)<128{goto aE
}
if uint32(b)<2048{goto aG
}
if uint32(b)<55296{goto aD
}
ad=i
F=b
goto ay
aF: *_i32(a,uint32(l6))=10
return
aG:g=b
r=i
G=2
goto l
az:aK=3
goto aA
aB:bw=g&63|128
*_u8(a,uint32(d)+1)=uint8(bw)
bx=int32(uint32(g)>>6)|192
*_u8(a,uint32(d))=uint8(bx)
p=r
q=d+2
goto a
aC:aL=63
aM=128
by=g&aL|aM
*_u8(a,uint32(d)+2)=uint8(by)
bz=int32(uint32(g)>>12)|224
*_u8(a,uint32(d))=uint8(bz)
bA=int32(uint32(g)>>6)&aL|aM
*_u8(a,uint32(d)+1)=uint8(bA)
p=r
q=d+3
goto a
A:o=l3+l4<<1
goto B
C:ag=aO
goto D
E:T=l3
as=l0
goto L
m:O=aq
P=L
Q=ak
goto s
F: *_u8(a,uint32(e))=uint8(k)
aq=e+1
goto m
G:bJ=k&63|128
*_u8(a,uint32(e)+1)=uint8(bJ)
bK=int32(uint32(k)>>6)|192
*_u8(a,uint32(e))=uint8(bK)
aq=e+2
goto m
H:aT=63
aU=128
bL=k&aT|aU
*_u8(a,uint32(e)+2)=uint8(bL)
bM=int32(uint32(k)>>12)|224
*_u8(a,uint32(e))=uint8(bM)
bN=int32(uint32(k)>>6)&aT|aU
*_u8(a,uint32(e)+1)=uint8(bN)
aq=e+3
goto m
r:if 0<=b{goto aH
}
*_i32(a,uint32(l6))=10
return
i:O=N
P=al
Q=ak
goto s
aI: *_u8(a,uint32(e)+3)=uint8(aj)
*_u8(a,uint32(e)+2)=uint8(aS)
*_u8(a,uint32(e)+1)=uint8(bI)
*_u8(a,uint32(e))=uint8(bH)
N=e+4
goto i
aH:if uint32(b)<=127{goto aJ
}
if uint32(b)<=2047{goto aK
}
if 65535<uint32(b){goto aI
}
*_u8(a,uint32(e)+2)=uint8(aj)
*_u8(a,uint32(e)+1)=uint8(aS)
*_u8(a,uint32(e))=uint8(bG)
N=e+3
goto i
aJ: *_u8(a,uint32(e))=uint8(b)
N=e+1
goto i
aK: *_u8(a,uint32(e)+1)=uint8(aj)
*_u8(a,uint32(e))=uint8(bF)
N=e+2
goto i
J:ar=aX
goto K
M:U=T
c=as
aL:j=U+2
l=int32(*_u16(a,uint32(U)))
if uint32(l)<=127{goto aM
}
if uint32(l)<=2047{goto aN
}
if uint32((l- -8192)&65535)<=63487{goto aO
}
if l&1024!=0{goto n
}
if uint32(o)<=uint32(j){goto n
}
a1=int32(*_u16(a,uint32(j)))
if a1&64512!=56320{goto n
}
at=U+4
H=l<<10+a1-56613888
aP:if uint32(H-1114112)<4293910528{goto aQ
}
if uint32(H)<65536{goto aR
}
a2=4
aS:f=H
t=a2
u=at
j:if h-c<t{goto aT
}
if uint32(f)<=127{goto aU
}
if uint32(f)<=2047{goto aV
}
if uint32(f)<=65535{goto aW
}
au=63
av=128
b2=f&au|av
*_u8(a,uint32(c)+3)=uint8(b2)
b3=int32(uint32(f)>>18)|240
*_u8(a,uint32(c))=uint8(b3)
b4=int32(uint32(f)>>6)&au|av
*_u8(a,uint32(c)+2)=uint8(b4)
b5=int32(uint32(f)>>12)&au|av
*_u8(a,uint32(c)+1)=uint8(b5)
V=c+4
o:v=u
I=V
p:if uint32(v)<uint32(o){U=v
c=I
goto aL
}
a5=v
a6=I
goto N
aM:if!(uint32(h)<=uint32(c)){*_u8(a,uint32(c))=uint8(l)
v=j
I=c+1
goto p
}
w=c
x=j
y=1
goto e
aN:if!(h-c<2){bS=l&63|128
*_u8(a,uint32(c)+1)=uint8(bS)
bT=int32(uint32(l)>>6)|192
*_u8(a,uint32(c))=uint8(bT)
v=j
I=c+2
goto p
}
w=c
x=j
y=2
goto e
aO:if!(h-c<3){aZ=63
a0=128
bU=l&aZ|a0
*_u8(a,uint32(c)+2)=uint8(bU)
bV=int32(uint32(l)>>12)|224
*_u8(a,uint32(c))=uint8(bV)
bW=int32(uint32(l)>>6)&aZ|a0
*_u8(a,uint32(c)+1)=uint8(bW)
v=j
I=c+3
goto p
}
w=c
x=j
y=3
goto e
aX:f=b
t=3
u=j
goto j
n:if base.B2i32(0<=b)==0{goto aY
}
if uint32(b)<128{goto aZ
}
if uint32(b)<2048{goto a0
}
if uint32(b)<55296{goto aX
}
at=j
H=b
goto aP
aY: *_i32(a,uint32(l6))=10
return
aZ:f=b
t=1
u=j
goto j
a0:f=b
t=2
u=j
goto j
aQ:f=H
t=0
u=at
goto j
aR:a2=3
goto aS
aT:w=c
x=u
y=t
goto e
aU: *_u8(a,uint32(c))=uint8(f)
V=c+1
goto o
aV:bX=f&63|128
*_u8(a,uint32(c)+1)=uint8(bX)
bY=int32(uint32(f)>>6)|192
*_u8(a,uint32(c))=uint8(bY)
V=c+2
goto o
aW:a3=63
a4=128
bZ=f&a3|a4
*_u8(a,uint32(c)+2)=uint8(bZ)
b0=int32(uint32(f)>>12)|224
*_u8(a,uint32(c))=uint8(b0)
b1=int32(uint32(f)>>6)&a3|a4
*_u8(a,uint32(c)+1)=uint8(b1)
V=c+3
goto o
O:a7=1
goto P
Q:a8=3
goto R
S:a9=3
goto T
U:ba=a9
goto V
W:bb=a8
goto X
a1: *_i32(a,uint32(l6))=10
return
f:ax=Y
ay=aw
goto Z
k:if b<0{goto a1
}
Y=z+bb
goto f
ah:be=1
goto ai
aj:bf=3
goto ak
al:bg=3
goto am
an:bh=bg
goto ao
ap:bi=bf
goto aq
h:aA=aa
aB=bk
goto as
t:if b<0{goto ag
}
aa=C+bi
goto h
aa: *_i32(a,uint32(l2))=J
goto ab
ac:bn=0
*_u8(a,uint32(l0+J))=uint8(bn)
b9= *_i32(a,uint32(l6))
if b9== -124{bp=bn
goto af
}
goto g
ad:bo= -124
goto ae
}
func Fn36991(m*base.Module,l0 int32,l1 int32){a:=m.M
var eJ,b,au,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV int32
var bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb int32
var cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,t,cp,cq int32
var aL,cr,aM,cs,ct,cu,cv,aN,aO,aP,cw,aQ,aR,eK,aS,cx int32
var av,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM int32
var cN,aT,aU,h,i,C,aV,eL,eM,aW,D,eN,aX,eO,aw,eP int32
var E,cO,eQ,eR,eS,F,eT,cP,eU,cQ,eV,G,cR,eW,eX,eY int32
var H,eZ,e0,e1,I,e2,e3,e4,J,e5,e6,e7,K,e8,e9,fa int32
var ax,fb,fc,fd,fe,ff,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int32
var fg,c2,fh,c3,fi,c4,fj,c5,fk,c6,fl,fm,fn,fo,aY,c int32
var c7,fp,c8,c9,da,db,fq,fr,fs,ft,fu,fv,fw,fx,fy,fz int32
var dc,fA,dd,fB,de,fC,df,fD,dg,fE,dh,fF,di,fG,dj,fH int32
var dk,fI,dl,fJ,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx int32
var dy,dz,aZ,a0,j,k,L,a1,fK,fL,a2,N,fM,a3,fN,ay int32
var fO,O,dA,fP,fQ,fR,P,fS,dB,fT,dC,fU,Q,dD,fV,fW int32
var fX,R,fY,fZ,f0,S,f1,f2,f3,T,f4,f5,f6,U,f7,f8 int32
var f9,az,ga,gb,gc,gd,ge,a4,d,gf,a5,l,gg,a6,gh,a7 int32
var gi,a8,gj,a9,gk,ba,gl,bb,gm,bc,gn,bd,gp,be,bf,dE int32
var dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,bg,bh,n,o int32
var V,bi,gq,gr,bj,W,gs,bk,gt,aA,gu,X,dR,gv,gw,gx int32
var Y,gy,dS,gz,dT,gA,Z,dU,gB,gC,gD,aa,gE,gF,gG,ab int32
var gH,gI,gJ,ac,gK,gL,gM,ad,gN,gO,gP,aB,gQ,gR,gS,gT int32
var e,gU,aC,p,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,dV,dW int32
var bv,dX,dY,dZ,bw,d0,d1,d2,bx,d3,by,d4,d5,bz,aD,f int32
var g,ae,aE,gV,gW,aF,af,d6,gX,aG,gY,ag,gZ,ah,bA,g0 int32
var d7,g1,d8,g2,d9,ai,g3,bB,g4,bC,g5,ea,aj,bD,g6,g7 int32
var g8,ak,g9,ha,hb,al,hc,hd,he,am,hf,eb,hg,hh,an,hi int32
var hj,hk,aH,hl,hm,hn,ho int32
var u,bE,v,A,B,q,w,r,x,aI,s,bF,aJ,ao,ap,bG int64
var ec,y,ed,z,ee,aq,ef,ar,eg,eh,as,hp,ei,bH,bI,ej int64
var ek,el,em,en,eo,ep,hq,eq,er,at,hr,es,et,hs,eu,ev int64
var ew,ht,ex,ey,ez,hu,hv,eA,eB,hw,eC,eD,hx,hy,aK,eE int64
var eF,eG,eH,eI int64
_=eK
eJ=m.G0
b=eJ-800
m.G0=b
au=l1+40
bJ= *_i32(a,uint32(au))
bK=l1+80
bL= *_i32(a,uint32(bK))
bM=l1+44
bN= *_i32(a,uint32(bM))
bO=l1+84
bP= *_i32(a,uint32(bO))
bQ=l1+48
bR= *_i32(a,uint32(bQ))
bS=l1+88
bT= *_i32(a,uint32(bS))
bU=l1+52
bV= *_i32(a,uint32(bU))
bW=l1+92
bX= *_i32(a,uint32(bW))
bY=l1+56
bZ= *_i32(a,uint32(bY))
b0=l1+96
b1= *_i32(a,uint32(b0))
b2=l1+60
b3= *_i32(a,uint32(b2))
b4=l1+100
b5= *_i32(a,uint32(b4))
b6=l1- -64
b7= *_i32(a,uint32(b6))
b8=l1+104
b9= *_i32(a,uint32(b8))
ca=l1+68
cb= *_i32(a,uint32(ca))
cc=l1+108
cd= *_i32(a,uint32(cc))
ce=l1+72
cf= *_i32(a,uint32(ce))
cg=l1+112
ch= *_i32(a,uint32(cg))
ci=l1+76
cj= *_i32(a,uint32(ci))
ck=l1+116
cl= *_i32(a,uint32(ck))
*_i32(a,uint32(b)+324)=cj+cl
*_i32(a,uint32(b)+320)=cf+ch
*_i32(a,uint32(b)+316)=cb+cd
*_i32(a,uint32(b)+312)=b7+b9
*_i32(a,uint32(b)+308)=b3+b5
*_i32(a,uint32(b)+304)=b1+bZ
*_i32(a,uint32(b)+300)=bV+bX
*_i32(a,uint32(b)+296)=bR+bT
*_i32(a,uint32(b)+292)=bN+bP
*_i32(a,uint32(b)+288)=bL+bJ
*_i32(a,uint32(b)+36)=cl-cj
*_i32(a,uint32(b)+32)=ch-cf
*_i32(a,uint32(b)+28)=cd-cb
*_i32(a,uint32(b)+24)=b9-b7
*_i32(a,uint32(b)+20)=b5-b3
*_i32(a,uint32(b)+16)=b1-bZ
*_i32(a,uint32(b)+12)=bX-bV
*_i32(a,uint32(b)+8)=bT-bR
*_i32(a,uint32(b)+4)=bP-bN
*_i32(a,uint32(b))=bL-bJ
cm=b+288
Fn36970(m,cm,cm,b)
a=m.M
cn=b+240
Fn36970(m,cn,l1,au)
a=m.M
co= *_i32(a,uint32(b+252))
t=1
u=base.I64_extend_i32_s(co<<(uint(t)%32))
bE=base.I64_extend_i32_s(co)
cp= *_i32(a,uint32(b+256))
v=base.I64_extend_i32_s(cp)
cq= *_i32(a,uint32(b+248))
A=base.I64_extend_i32_s(cq<<(uint(t)%32))
aL= *_i32(a,uint32(b+260))
B=base.I64_extend_i32_s(aL<<(uint(t)%32))
cr= *_i32(a,uint32(b+244))
q=base.I64_extend_i32_s(cr<<(uint(t)%32))
aM= *_i32(a,uint32(b+264))
w=base.I64_extend_i32_s(aM)
cs= *_i32(a,uint32(cn))
r=base.I64_extend_i32_s(cs<<(uint(t)%32))
ct= *_i32(a,uint32(b+272))
cu=19
x=base.I64_extend_i32_s(ct*cu)
aI=base.I64_extend_i32_s(ct)
cv= *_i32(a,uint32(b+276))
aN=38
s=base.I64_extend_i32_s(cv*aN)
aO= *_i32(a,uint32(b+268))
bF=base.I64_extend_i32_s(aO<<(uint(t)%32))
aJ=base.I64_extend_i32_s(aL)
ao=base.I64_extend_i32_s(cq)
ap=base.I64_extend_i32_s(aO*aN)
bG=base.I64_extend_i32_s(aO)
ec=q*u+ao*ao+r*v+ap*bG+x*base.I64_extend_i32_s(aM<<(uint(t)%32))+s*B
y=33554432
ed=ec+y
z=26
ee=q*v+A*bE+aJ*r+x*bF+s*w+ed>>(uint(z)%64)
aq=16777216
ef=ee+aq
ar=25
eg=u*bE+v*A+B*q+w*r+x*aI+s*bF+ef>>(uint(ar)%64)
eh=eg+y
as=4227858432
hp=eg-eh&as
*_u32(a,uint32(b+216))=uint32(hp)
ei=base.I64_extend_i32_s(cr)
bH=base.I64_extend_i32_s(aM*cu)
bI=base.I64_extend_i32_s(cp<<(uint(t)%32))
ej=base.I64_extend_i32_s(cs)
ek=base.I64_extend_i32_s(aL*aN)*aJ+ej*ej+bH*bI+u*ap+x*A+q*s
el=ek+y
em=B*bH+r*ei+v*ap+x*u+s*ao+el>>(uint(z)%64)
en=em+aq
eo=r*ao+q*ei+bH*w+B*ap+x*bI+s*u+en>>(uint(ar)%64)
ep=eo+y
hq=eo-ep&as
*_u32(a,uint32(b+200))=uint32(hq)
eq=A*aJ+v*u+q*w+r*bG+s*aI+eh>>(uint(z)%64)
er=eq+aq
at=4261412864
hr=eq-er&at
*_u32(a,uint32(b+220))=uint32(hr)
es=r*bE+q*ao+w*ap+x*B+s*v+ep>>(uint(z)%64)
et=es+aq
hs=es-et&at
*_u32(a,uint32(b+204))=uint32(hs)
eu=base.I64_extend_i32_s(cv)
ev=w*A+v*v+u*B+q*bF+r*aI+s*eu+er>>(uint(ar)%64)
ew=ev+y
ht=ev-ew&as
*_u32(a,uint32(b+224))=uint32(ht)
ex= -67108864
ey=ec-ed&ex+et>>(uint(ar)%64)
ez=ey+y
hu=ee-ef&at+int64(uint64(ez)>>(uint(z)%64))
*_u32(a,uint32(b+212))=uint32(hu)
hv=ey-ez&as
*_u32(a,uint32(b+208))=uint32(hv)
eA=u*w+aJ*bI+A*bG+q*aI+r*eu+ew>>(uint(z)%64)
eB=eA+aq
hw=eA-eB&at
*_u32(a,uint32(b+228))=uint32(hw)
eC=ek-el&ex+eB>>(uint(ar)%64)*19
eD=eC+y
hx=em-en&at+int64(uint64(eD)>>(uint(z)%64))
*_u32(a,uint32(b+196))=uint32(hx)
hy=eC-eD&as
*_u32(a,uint32(b+192))=uint32(hy)
aP=b+192
cw=b+288
Fn36970(m,aP,cw,aP)
a=m.M
aK=0
*_i64(a,uint32(b)+436)=aK
*_i64(a,uint32(b)+444)=aK
*_i64(a,uint32(b)+452)=aK
*_i64(a,uint32(b)+460)=aK
*_i32(a,uint32(b)+468)=0
aQ=1
*_i32(a,uint32(b)+432)=aQ
aR=b+576
eK=Fn36990(m,aR,b+432,aP)
a=m.M
aS=b+720
Fn36970(m,aS,aR,cw)
a=m.M
cx=b+672
Fn36970(m,cx,aR,b+240)
a=m.M
av=b+48
Fn36970(m,av,aS,cx)
a=m.M
cy=l1+120
Fn36970(m,av,av,cy)
a=m.M
cz=26719056
Fn36970(m,b+528,l1,cz)
a=m.M
Fn36970(m,b+480,au,cz)
a=m.M
Fn36970(m,b+624,aS,26720368)
a=m.M
cA=b+336
Fn36970(m,cA,cy,av)
a=m.M
cB= *_i32(a,uint32(b+368))
cC= *_i32(a,uint32(b+364))
cD=24
cE= *_i32(a,uint32(b+360))
cF= *_i32(a,uint32(b+356))
cG=16
cH= *_i32(a,uint32(b+352))
cI= *_i32(a,uint32(b+348))
cJ=8
cK= *_i32(a,uint32(b+344))
cL=4
cM= *_i32(a,uint32(b+340))
cN= *_i32(a,uint32(cA))
aT= *_i32(a,uint32(b+372))
aU=19
h=25
i=26
C=((cB+(cC+(cE+(cF+(cH+(cI+(cK+(cM+(cN+int32(uint32(aT*aU+16777216)>>(uint(h)%32)))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32)+aT)>>(uint(h)%32)*aU+cN
*_u8(a,uint32(b+384))=uint8(C)
aV=2
eL=int32(uint32(C)>>(uint(cG)%32))
*_u8(a,uint32(b+386))=uint8(eL)
eM=int32(uint32(C)>>(uint(cJ)%32))
*_u8(a,uint32(b+385))=uint8(eM)
aW=5
D=cM+C>>(uint(i)%32)
eN=int32(uint32(D)>>14)
*_u8(a,uint32(b+389))=uint8(eN)
aX=6
eO=int32(uint32(D)>>(uint(aX)%32))
*_u8(a,uint32(b+388))=uint8(eO)
aw=3
eP=int32(uint32(C)>>(uint(cD)%32))&aw|D<<(uint(aV)%32)
*_u8(a,uint32(b+387))=uint8(eP)
E=cK+D>>(uint(h)%32)
cO=13
eQ=int32(uint32(E)>>(uint(cO)%32))
*_u8(a,uint32(b+392))=uint8(eQ)
eR=int32(uint32(E)>>(uint(aW)%32))
*_u8(a,uint32(b+391))=uint8(eR)
eS=E<<(uint(aw)%32)|int32(uint32(D&29360128)>>22)
*_u8(a,uint32(b+390))=uint8(eS)
F=cI+E>>(uint(i)%32)
eT=int32(uint32(F)>>11)
*_u8(a,uint32(b+395))=uint8(eT)
cP=10
eU=int32(uint32(F)>>(uint(aw)%32))
*_u8(a,uint32(b+394))=uint8(eU)
cQ=21
eV=F<<(uint(aW)%32)|int32(uint32(E&65011712)>>(uint(cQ)%32))
*_u8(a,uint32(b+393))=uint8(eV)
G=cH+F>>(uint(h)%32)
cR=18
eW=int32(uint32(G)>>(uint(cR)%32))
*_u8(a,uint32(b+399))=uint8(eW)
eX=int32(uint32(G)>>(uint(cP)%32))
*_u8(a,uint32(b+398))=uint8(eX)
eY=int32(uint32(G)>>(uint(aV)%32))
*_u8(a,uint32(b+397))=uint8(eY)
H=cF+G>>(uint(i)%32)
*_u8(a,uint32(b+400))=uint8(H)
eZ=G<<(uint(aX)%32)|int32(uint32(F&33030144)>>(uint(aU)%32))
*_u8(a,uint32(b+396))=uint8(eZ)
e0=int32(uint32(H)>>(uint(cG)%32))
*_u8(a,uint32(b+402))=uint8(e0)
e1=int32(uint32(H)>>(uint(cJ)%32))
*_u8(a,uint32(b+401))=uint8(e1)
I=cE+H>>(uint(h)%32)
e2=int32(uint32(I)>>15)
*_u8(a,uint32(b+405))=uint8(e2)
e3=int32(uint32(I)>>7)
*_u8(a,uint32(b+404))=uint8(e3)
e4=int32(uint32(H)>>(uint(cD)%32))&aQ|I<<(uint(aQ)%32)
*_u8(a,uint32(b+403))=uint8(e4)
J=cC+I>>(uint(i)%32)
e5=int32(uint32(J)>>(uint(cO)%32))
*_u8(a,uint32(b+408))=uint8(e5)
e6=int32(uint32(J)>>(uint(aW)%32))
*_u8(a,uint32(b+407))=uint8(e6)
e7=J<<(uint(aw)%32)|int32(uint32(I&58720256)>>23)
*_u8(a,uint32(b+406))=uint8(e7)
K=cB+J>>(uint(h)%32)
e8=int32(uint32(K)>>12)
*_u8(a,uint32(b+411))=uint8(e8)
e9=int32(uint32(K)>>(uint(cL)%32))
*_u8(a,uint32(b+410))=uint8(e9)
fa=K<<(uint(cL)%32)|int32(uint32(J&31457280)>>(uint(cQ)%32))
*_u8(a,uint32(b+409))=uint8(fa)
ax=aT+K>>(uint(i)%32)
fb=int32(uint32(ax)>>(uint(cP)%32))
*_u8(a,uint32(b+414))=uint8(fb)
fc=int32(uint32(ax)>>(uint(aV)%32))
*_u8(a,uint32(b+413))=uint8(fc)
fd=int32(uint32(ax&33292288)>>(uint(cR)%32))
*_u8(a,uint32(b+415))=uint8(fd)
fe=ax<<(uint(aX)%32)|int32(uint32(K&66060288)>>20)
*_u8(a,uint32(b+412))=uint8(fe)
ff=int32(*_u8(a,uint32(b)+384))
eE= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+144)=eE
eF= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+152)=eF
eG= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+160)=eG
eH= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+168)=eH
eI= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+176)=eI
cS= *_i32(a,uint32(au))
cT= *_i32(a,uint32(bM))
cU= *_i32(a,uint32(bQ))
cV= *_i32(a,uint32(bU))
cW= *_i32(a,uint32(bY))
cX= *_i32(a,uint32(b2))
cY= *_i32(a,uint32(b6))
cZ= *_i32(a,uint32(ca))
c0= *_i32(a,uint32(ce))
c1= *_i32(a,uint32(ci))
fg= *_i32(a,uint32(b)+484)
c2= *_i32(a,uint32(b)+148)
fh= *_i32(a,uint32(b)+492)
c3= *_i32(a,uint32(b)+156)
fi= *_i32(a,uint32(b)+500)
c4= *_i32(a,uint32(b)+164)
fj= *_i32(a,uint32(b)+508)
c5= *_i32(a,uint32(b)+172)
fk= *_i32(a,uint32(b)+516)
c6= *_i32(a,uint32(b)+180)
fl= *_i32(a,uint32(b)+480)
fm= *_i32(a,uint32(b)+488)
fn= *_i32(a,uint32(b)+496)
fo= *_i32(a,uint32(b)+504)
aY=1
c=0-ff&aY
c7=base.I32_wrap_i64(eI)
fp= *_i32(a,uint32(b)+512)
*_i32(a,uint32(b)+176)=c&(c7^fp)^c7
c8=base.I32_wrap_i64(eH)
*_i32(a,uint32(b)+168)=(fo^c8)&c^c8
c9=base.I32_wrap_i64(eG)
*_i32(a,uint32(b)+160)=(fn^c9)&c^c9
da=base.I32_wrap_i64(eF)
*_i32(a,uint32(b)+152)=(fm^da)&c^da
db=base.I32_wrap_i64(eE)
*_i32(a,uint32(b)+144)=(fl^db)&c^db
*_i32(a,uint32(b)+180)=c6^(c6^fk)&c
*_i32(a,uint32(b)+172)=c5^(c5^fj)&c
*_i32(a,uint32(b)+164)=c4^(c4^fi)&c
*_i32(a,uint32(b)+156)=c3^(c3^fh)&c
*_i32(a,uint32(b)+148)=c2^(c2^fg)&c
fq= *_i32(a,uint32(b)+528)
fr= *_i32(a,uint32(b)+532)
fs= *_i32(a,uint32(b)+536)
ft= *_i32(a,uint32(b)+540)
fu= *_i32(a,uint32(b)+544)
fv= *_i32(a,uint32(b)+548)
fw= *_i32(a,uint32(b)+552)
fx= *_i32(a,uint32(b)+556)
fy= *_i32(a,uint32(b)+560)
fz= *_i32(a,uint32(b)+564)
dc= *_i32(a,uint32(b)+672)
fA= *_i32(a,uint32(b)+624)
dd= *_i32(a,uint32(b)+676)
fB= *_i32(a,uint32(b)+628)
de= *_i32(a,uint32(b)+680)
fC= *_i32(a,uint32(b)+632)
df= *_i32(a,uint32(b)+684)
fD= *_i32(a,uint32(b)+636)
dg= *_i32(a,uint32(b)+688)
fE= *_i32(a,uint32(b)+640)
dh= *_i32(a,uint32(b)+692)
fF= *_i32(a,uint32(b)+644)
di= *_i32(a,uint32(b)+696)
fG= *_i32(a,uint32(b)+648)
dj= *_i32(a,uint32(b)+700)
fH= *_i32(a,uint32(b)+652)
dk= *_i32(a,uint32(b)+704)
fI= *_i32(a,uint32(b)+656)
dl= *_i32(a,uint32(b)+708)
fJ= *_i32(a,uint32(b)+660)
*_i32(a,uint32(b)+708)=(dl^fJ)&c^dl
*_i32(a,uint32(b)+704)=dk^(dk^fI)&c
*_i32(a,uint32(b)+700)=dj^(dj^fH)&c
*_i32(a,uint32(b)+696)=di^(di^fG)&c
*_i32(a,uint32(b)+692)=dh^(dh^fF)&c
*_i32(a,uint32(b)+688)=dg^(dg^fE)&c
*_i32(a,uint32(b)+684)=df^(df^fD)&c
*_i32(a,uint32(b)+680)=de^(de^fC)&c
*_i32(a,uint32(b)+676)=dd^(dd^fB)&c
*_i32(a,uint32(b)+672)=dc^(dc^fA)&c
dm=b+96
Fn36970(m,dm,b+144,b+48)
a=m.M
dn= *_i32(a,uint32(b+128))
do= *_i32(a,uint32(b+124))
dp=24
dq= *_i32(a,uint32(b+120))
dr= *_i32(a,uint32(b+116))
ds=16
dt= *_i32(a,uint32(b+112))
du= *_i32(a,uint32(b+108))
dv=8
dw= *_i32(a,uint32(b+104))
dx=4
dy= *_i32(a,uint32(b+100))
dz= *_i32(a,uint32(dm))
aZ= *_i32(a,uint32(b+132))
a0=19
j=25
k=26
L=((dn+(do+(dq+(dr+(dt+(du+(dw+(dy+(dz+int32(uint32(aZ*a0+16777216)>>(uint(j)%32)))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32)+aZ)>>(uint(j)%32)*a0+dz
*_u8(a,uint32(b+384))=uint8(L)
a1=2
fK=int32(uint32(L)>>(uint(ds)%32))
*_u8(a,uint32(b+386))=uint8(fK)
fL=int32(uint32(L)>>(uint(dv)%32))
*_u8(a,uint32(b+385))=uint8(fL)
a2=5
N=dy+L>>(uint(k)%32)
fM=int32(uint32(N)>>14)
*_u8(a,uint32(b+389))=uint8(fM)
a3=6
fN=int32(uint32(N)>>(uint(a3)%32))
*_u8(a,uint32(b+388))=uint8(fN)
ay=3
fO=int32(uint32(L)>>(uint(dp)%32))&ay|N<<(uint(a1)%32)
*_u8(a,uint32(b+387))=uint8(fO)
O=dw+N>>(uint(j)%32)
dA=13
fP=int32(uint32(O)>>(uint(dA)%32))
*_u8(a,uint32(b+392))=uint8(fP)
fQ=int32(uint32(O)>>(uint(a2)%32))
*_u8(a,uint32(b+391))=uint8(fQ)
fR=O<<(uint(ay)%32)|int32(uint32(N&29360128)>>22)
*_u8(a,uint32(b+390))=uint8(fR)
P=du+O>>(uint(k)%32)
fS=int32(uint32(P)>>11)
*_u8(a,uint32(b+395))=uint8(fS)
dB=10
fT=int32(uint32(P)>>(uint(ay)%32))
*_u8(a,uint32(b+394))=uint8(fT)
dC=21
fU=P<<(uint(a2)%32)|int32(uint32(O&65011712)>>(uint(dC)%32))
*_u8(a,uint32(b+393))=uint8(fU)
Q=dt+P>>(uint(j)%32)
dD=18
fV=int32(uint32(Q)>>(uint(dD)%32))
*_u8(a,uint32(b+399))=uint8(fV)
fW=int32(uint32(Q)>>(uint(dB)%32))
*_u8(a,uint32(b+398))=uint8(fW)
fX=int32(uint32(Q)>>(uint(a1)%32))
*_u8(a,uint32(b+397))=uint8(fX)
R=dr+Q>>(uint(k)%32)
*_u8(a,uint32(b+400))=uint8(R)
fY=Q<<(uint(a3)%32)|int32(uint32(P&33030144)>>(uint(a0)%32))
*_u8(a,uint32(b+396))=uint8(fY)
fZ=int32(uint32(R)>>(uint(ds)%32))
*_u8(a,uint32(b+402))=uint8(fZ)
f0=int32(uint32(R)>>(uint(dv)%32))
*_u8(a,uint32(b+401))=uint8(f0)
S=dq+R>>(uint(j)%32)
f1=int32(uint32(S)>>15)
*_u8(a,uint32(b+405))=uint8(f1)
f2=int32(uint32(S)>>7)
*_u8(a,uint32(b+404))=uint8(f2)
f3=int32(uint32(R)>>(uint(dp)%32))&aY|S<<(uint(aY)%32)
*_u8(a,uint32(b+403))=uint8(f3)
T=do+S>>(uint(k)%32)
f4=int32(uint32(T)>>(uint(dA)%32))
*_u8(a,uint32(b+408))=uint8(f4)
f5=int32(uint32(T)>>(uint(a2)%32))
*_u8(a,uint32(b+407))=uint8(f5)
f6=T<<(uint(ay)%32)|int32(uint32(S&58720256)>>23)
*_u8(a,uint32(b+406))=uint8(f6)
U=dn+T>>(uint(j)%32)
f7=int32(uint32(U)>>12)
*_u8(a,uint32(b+411))=uint8(f7)
f8=int32(uint32(U)>>(uint(dx)%32))
*_u8(a,uint32(b+410))=uint8(f8)
f9=U<<(uint(dx)%32)|int32(uint32(T&31457280)>>(uint(dC)%32))
*_u8(a,uint32(b+409))=uint8(f9)
az=aZ+U>>(uint(k)%32)
ga=int32(uint32(az)>>(uint(dB)%32))
*_u8(a,uint32(b+414))=uint8(ga)
gb=int32(uint32(az)>>(uint(a1)%32))
*_u8(a,uint32(b+413))=uint8(gb)
gc=int32(uint32(az&33292288)>>(uint(dD)%32))
*_u8(a,uint32(b+415))=uint8(gc)
gd=az<<(uint(a3)%32)|int32(uint32(U&66060288)>>20)
*_u8(a,uint32(b+412))=uint8(gd)
ge= *_i32(a,uint32(ck))
a4=c1^(c1^fz)&c
d=0
gf=int32(*_u8(a,uint32(b)+384))
a5=1
l=d-gf&a5
*_i32(a,uint32(b)+420)=ge-((a4^(d-a4))&l^a4)
gg= *_i32(a,uint32(cg))
a6=c0^(c0^fy)&c
*_i32(a,uint32(b)+416)=gg-((a6^(d-a6))&l^a6)
gh= *_i32(a,uint32(cc))
a7=cZ^(cZ^fx)&c
*_i32(a,uint32(b)+412)=gh-((a7^(d-a7))&l^a7)
gi= *_i32(a,uint32(b8))
a8=cY^(cY^fw)&c
*_i32(a,uint32(b)+408)=gi-((a8^(d-a8))&l^a8)
gj= *_i32(a,uint32(b4))
a9=cX^(cX^fv)&c
*_i32(a,uint32(b)+404)=gj-((a9^(d-a9))&l^a9)
gk= *_i32(a,uint32(b0))
ba=cW^(cW^fu)&c
*_i32(a,uint32(b)+400)=gk-((ba^(d-ba))&l^ba)
gl= *_i32(a,uint32(bW))
bb=cV^(cV^ft)&c
*_i32(a,uint32(b)+396)=gl-((bb^(d-bb))&l^bb)
gm= *_i32(a,uint32(bS))
bc=cU^(cU^fs)&c
*_i32(a,uint32(b)+392)=gm-((bc^(d-bc))&l^bc)
gn= *_i32(a,uint32(bO))
bd=cT^(cT^fr)&c
*_i32(a,uint32(b)+388)=gn-((bd^(d-bd))&l^bd)
gp= *_i32(a,uint32(bK))
be=cS^(cS^fq)&c
*_i32(a,uint32(b)+384)=gp-((be^(d-be))&l^be)
bf=b+384
Fn36970(m,bf,b+672,bf)
a=m.M
dE= *_i32(a,uint32(b+416))
dF= *_i32(a,uint32(b+412))
dG=24
dH= *_i32(a,uint32(b+408))
dI= *_i32(a,uint32(b+404))
dJ=16
dK= *_i32(a,uint32(b+400))
dL= *_i32(a,uint32(b+396))
dM=8
dN= *_i32(a,uint32(b+392))
dO=4
dP= *_i32(a,uint32(b+388))
dQ= *_i32(a,uint32(bf))
bg= *_i32(a,uint32(b+420))
bh=19
n=25
o=26
V=((dE+(dF+(dH+(dI+(dK+(dL+(dN+(dP+(dQ+int32(uint32(bg*bh+16777216)>>(uint(n)%32)))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32)+bg)>>(uint(n)%32)*bh+dQ
*_u8(a,uint32(b+768))=uint8(V)
bi=2
gq=int32(uint32(V)>>(uint(dJ)%32))
*_u8(a,uint32(b+770))=uint8(gq)
gr=int32(uint32(V)>>(uint(dM)%32))
*_u8(a,uint32(b+769))=uint8(gr)
bj=5
W=dP+V>>(uint(o)%32)
gs=int32(uint32(W)>>14)
*_u8(a,uint32(b+773))=uint8(gs)
bk=6
gt=int32(uint32(W)>>(uint(bk)%32))
*_u8(a,uint32(b+772))=uint8(gt)
aA=3
gu=int32(uint32(V)>>(uint(dG)%32))&aA|W<<(uint(bi)%32)
*_u8(a,uint32(b+771))=uint8(gu)
X=dN+W>>(uint(n)%32)
dR=13
gv=int32(uint32(X)>>(uint(dR)%32))
*_u8(a,uint32(b+776))=uint8(gv)
gw=int32(uint32(X)>>(uint(bj)%32))
*_u8(a,uint32(b+775))=uint8(gw)
gx=X<<(uint(aA)%32)|int32(uint32(W&29360128)>>22)
*_u8(a,uint32(b+774))=uint8(gx)
Y=dL+X>>(uint(o)%32)
gy=int32(uint32(Y)>>11)
*_u8(a,uint32(b+779))=uint8(gy)
dS=10
gz=int32(uint32(Y)>>(uint(aA)%32))
*_u8(a,uint32(b+778))=uint8(gz)
dT=21
gA=Y<<(uint(bj)%32)|int32(uint32(X&65011712)>>(uint(dT)%32))
*_u8(a,uint32(b+777))=uint8(gA)
Z=dK+Y>>(uint(n)%32)
dU=18
gB=int32(uint32(Z)>>(uint(dU)%32))
*_u8(a,uint32(b+783))=uint8(gB)
gC=int32(uint32(Z)>>(uint(dS)%32))
*_u8(a,uint32(b+782))=uint8(gC)
gD=int32(uint32(Z)>>(uint(bi)%32))
*_u8(a,uint32(b+781))=uint8(gD)
aa=dI+Z>>(uint(o)%32)
*_u8(a,uint32(b+784))=uint8(aa)
gE=Z<<(uint(bk)%32)|int32(uint32(Y&33030144)>>(uint(bh)%32))
*_u8(a,uint32(b+780))=uint8(gE)
gF=int32(uint32(aa)>>(uint(dJ)%32))
*_u8(a,uint32(b+786))=uint8(gF)
gG=int32(uint32(aa)>>(uint(dM)%32))
*_u8(a,uint32(b+785))=uint8(gG)
ab=dH+aa>>(uint(n)%32)
gH=int32(uint32(ab)>>15)
*_u8(a,uint32(b+789))=uint8(gH)
gI=int32(uint32(ab)>>7)
*_u8(a,uint32(b+788))=uint8(gI)
gJ=int32(uint32(aa)>>(uint(dG)%32))&a5|ab<<(uint(a5)%32)
*_u8(a,uint32(b+787))=uint8(gJ)
ac=dF+ab>>(uint(o)%32)
gK=int32(uint32(ac)>>(uint(dR)%32))
*_u8(a,uint32(b+792))=uint8(gK)
gL=int32(uint32(ac)>>(uint(bj)%32))
*_u8(a,uint32(b+791))=uint8(gL)
gM=ac<<(uint(aA)%32)|int32(uint32(ab&58720256)>>23)
*_u8(a,uint32(b+790))=uint8(gM)
ad=dE+ac>>(uint(n)%32)
gN=int32(uint32(ad)>>12)
*_u8(a,uint32(b+795))=uint8(gN)
gO=int32(uint32(ad)>>(uint(dO)%32))
*_u8(a,uint32(b+794))=uint8(gO)
gP=ad<<(uint(dO)%32)|int32(uint32(ac&31457280)>>(uint(dT)%32))
*_u8(a,uint32(b+793))=uint8(gP)
aB=bg+ad>>(uint(o)%32)
gQ=int32(uint32(aB)>>(uint(dS)%32))
*_u8(a,uint32(b+798))=uint8(gQ)
gR=int32(uint32(aB)>>(uint(bi)%32))
*_u8(a,uint32(b+797))=uint8(gR)
gS=int32(uint32(aB&33292288)>>(uint(dU)%32))
*_u8(a,uint32(b+799))=uint8(gS)
gT=aB<<(uint(bk)%32)|int32(uint32(ad&66060288)>>20)
*_u8(a,uint32(b+796))=uint8(gT)
e=0
gU=int32(*_u8(a,uint32(b)+768))
aC=1
p=e-gU&aC
bl= *_i32(a,uint32(b)+384)
*_i32(a,uint32(b)+384)=p&(bl^(e-bl))^bl
bm= *_i32(a,uint32(b)+388)
*_i32(a,uint32(b)+388)=(bm^(e-bm))&p^bm
bn= *_i32(a,uint32(b)+392)
*_i32(a,uint32(b)+392)=(bn^(e-bn))&p^bn
bo= *_i32(a,uint32(b)+396)
*_i32(a,uint32(b)+396)=(bo^(e-bo))&p^bo
bp= *_i32(a,uint32(b)+400)
*_i32(a,uint32(b)+400)=(bp^(e-bp))&p^bp
bq= *_i32(a,uint32(b)+404)
*_i32(a,uint32(b)+404)=(bq^(e-bq))&p^bq
br= *_i32(a,uint32(b)+408)
*_i32(a,uint32(b)+408)=(br^(e-br))&p^br
bs= *_i32(a,uint32(b)+412)
*_i32(a,uint32(b)+412)=(bs^(e-bs))&p^bs
bt= *_i32(a,uint32(b)+416)
*_i32(a,uint32(b)+416)=(bt^(e-bt))&p^bt
bu= *_i32(a,uint32(b)+420)
*_i32(a,uint32(b)+420)=(bu^(e-bu))&p^bu
dV= *_i32(a,uint32(b+416))
dW= *_i32(a,uint32(b+412))
bv=24
dX= *_i32(a,uint32(b+408))
dY=20
dZ= *_i32(a,uint32(b+404))
bw=16
d0= *_i32(a,uint32(b+400))
d1=12
d2= *_i32(a,uint32(b+396))
bx=8
d3= *_i32(a,uint32(b+392))
by=4
d4= *_i32(a,uint32(b+388))
d5= *_i32(a,uint32(b+384))
bz= *_i32(a,uint32(b+420))
aD=19
f=25
g=26
ae=((dV+(dW+(dX+(dZ+(d0+(d2+(d3+(d4+(d5+int32(uint32(bz*aD+16777216)>>(uint(f)%32)))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32)+bz)>>(uint(f)%32)*aD+d5
*_u8(a,uint32(l0))=uint8(ae)
aE=2
gV=int32(uint32(ae)>>(uint(bw)%32))
*_u8(a,uint32(l0+aE))=uint8(gV)
gW=int32(uint32(ae)>>(uint(bx)%32))
*_u8(a,uint32(l0+aC))=uint8(gW)
aF=5
af=d4+ae>>(uint(g)%32)
d6=14
gX=int32(uint32(af)>>(uint(d6)%32))
*_u8(a,uint32(l0+aF))=uint8(gX)
aG=6
gY=int32(uint32(af)>>(uint(aG)%32))
*_u8(a,uint32(l0+by))=uint8(gY)
ag=3
gZ=int32(uint32(ae)>>(uint(bv)%32))&ag|af<<(uint(aE)%32)
*_u8(a,uint32(l0+ag))=uint8(gZ)
ah=d3+af>>(uint(f)%32)
bA=13
g0=int32(uint32(ah)>>(uint(bA)%32))
*_u8(a,uint32(l0+bx))=uint8(g0)
d7=7
g1=int32(uint32(ah)>>(uint(aF)%32))
*_u8(a,uint32(l0+d7))=uint8(g1)
d8=22
g2=ah<<(uint(ag)%32)|int32(uint32(af&29360128)>>(uint(d8)%32))
*_u8(a,uint32(l0+aG))=uint8(g2)
d9=11
ai=d2+ah>>(uint(g)%32)
g3=int32(uint32(ai)>>(uint(d9)%32))
*_u8(a,uint32(l0+d9))=uint8(g3)
bB=10
g4=int32(uint32(ai)>>(uint(ag)%32))
*_u8(a,uint32(l0+bB))=uint8(g4)
bC=21
g5=ai<<(uint(aF)%32)|int32(uint32(ah&65011712)>>(uint(bC)%32))
*_u8(a,uint32(l0+9))=uint8(g5)
ea=15
aj=d0+ai>>(uint(f)%32)
bD=18
g6=int32(uint32(aj)>>(uint(bD)%32))
*_u8(a,uint32(l0+ea))=uint8(g6)
g7=int32(uint32(aj)>>(uint(bB)%32))
*_u8(a,uint32(l0+d6))=uint8(g7)
g8=int32(uint32(aj)>>(uint(aE)%32))
*_u8(a,uint32(l0+bA))=uint8(g8)
ak=dZ+aj>>(uint(g)%32)
*_u8(a,uint32(l0+bw))=uint8(ak)
g9=aj<<(uint(aG)%32)|int32(uint32(ai&33030144)>>(uint(aD)%32))
*_u8(a,uint32(l0+d1))=uint8(g9)
ha=int32(uint32(ak)>>(uint(bw)%32))
*_u8(a,uint32(l0+bD))=uint8(ha)
hb=int32(uint32(ak)>>(uint(bx)%32))
*_u8(a,uint32(l0+17))=uint8(hb)
al=dX+ak>>(uint(f)%32)
hc=int32(uint32(al)>>(uint(ea)%32))
*_u8(a,uint32(l0+bC))=uint8(hc)
hd=int32(uint32(al)>>(uint(d7)%32))
*_u8(a,uint32(l0+dY))=uint8(hd)
he=int32(uint32(ak)>>(uint(bv)%32))&aC|al<<(uint(aC)%32)
*_u8(a,uint32(l0+aD))=uint8(he)
am=dW+al>>(uint(g)%32)
hf=int32(uint32(am)>>(uint(bA)%32))
*_u8(a,uint32(l0+bv))=uint8(hf)
eb=23
hg=int32(uint32(am)>>(uint(aF)%32))
*_u8(a,uint32(l0+eb))=uint8(hg)
hh=am<<(uint(ag)%32)|int32(uint32(al&58720256)>>(uint(eb)%32))
*_u8(a,uint32(l0+d8))=uint8(hh)
an=dV+am>>(uint(f)%32)
hi=int32(uint32(an)>>(uint(d1)%32))
*_u8(a,uint32(l0+27))=uint8(hi)
hj=int32(uint32(an)>>(uint(by)%32))
*_u8(a,uint32(l0+g))=uint8(hj)
hk=an<<(uint(by)%32)|int32(uint32(am&31457280)>>(uint(bC)%32))
*_u8(a,uint32(l0+f))=uint8(hk)
aH=bz+an>>(uint(g)%32)
hl=int32(uint32(aH)>>(uint(bB)%32))
*_u8(a,uint32(l0+30))=uint8(hl)
hm=int32(uint32(aH)>>(uint(aE)%32))
*_u8(a,uint32(l0+29))=uint8(hm)
hn=int32(uint32(aH&33292288)>>(uint(bD)%32))
*_u8(a,uint32(l0+31))=uint8(hn)
ho=aH<<(uint(aG)%32)|int32(uint32(an&66060288)>>(uint(dY)%32))
*_u8(a,uint32(l0+28))=uint8(ho)
m.G0=b+800
return
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
