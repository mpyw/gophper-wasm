//go:build !arm64 && !amd64

package p73
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p72"
"unsafe"
)
func Fn1847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var T,fz,fA,fB,b,fC,cn,fD,e,fE,a6,a7,a8,fF,a9,co int32
var cp,ba,fG,cq,cr,cs,L,fH,fI,fJ,bb,fK,ct,cu,fL,cv int32
var F,G,bc,ay,U,bd,cw,fM,fN,cx,fO,V,cy,fP,fQ,cz int32
var cA,cB,N,cC,cD,cE,H,fR,fS,cF,cG,cH,cI,fT,az,cJ int32
var fU,be,fV,fW,cK,cL,cM,cN,cO,fX,fY,cP,fZ,f0,t,cQ int32
var i,aA,f1,g,f2,bf,aB,W,bg,cR,f3,f4,cS,f5,X,cT int32
var cU,f6,cV,cW,bh,f7,f8,f9,ga,cX,cY,gb,gc,O,gd,Y int32
var ge,bi,cZ,c0,bj,gf,c1,Z,aa,gg,I,gh,c2,c3,gi,gj int32
var c4,bk,aC,bl,gk,gl,c5,bm,gm,gn,c6,gp,gq,gr,c7,gs int32
var gt,gu,gv,gw,gx,c8,bn,gy,gz,c9,gA,bo,gB,j,z,ab int32
var aD,aE,gC,gD,gE,da,gF,bp,gG,db,gH,gI,dc,gJ,dd,gK int32
var bq,o,gL,de,gM,gN,gO,gP,br,P,gQ,k,A,ac,aF,aG int32
var gR,gS,gT,df,gU,bs,gV,dg,gW,gX,dh,gY,di,gZ,bt,p int32
var g0,dj,g1,g2,dk,g3,g4,g5,dl,g6,g7,g8,g9,ad,bu,dm int32
var dn,ha,do,dp,bv,dq,bw,ae,af,bx,hb,hc,dr,ds,dt,aH int32
var aI,hd,he,hf,aJ,hg,l,B,ag,aK,aL,hh,hi,hj,du,hk int32
var by,hl,dv,hm,hn,dw,ho,dx,hp,bz,q,hq,dy,hr,hs,dz int32
var ht,hu,hv,hw,hx,hy,hz,hA,dA,hB,hC,hD,hE,bA,hF,hG int32
var dB,hH,hI,hJ,hK,bB,dC,dD,hL,hM,hN,hO,hP,hQ,hR,hS int32
var hT,dE,n,aM,hU,hV,dF,hW,hX,dG,dH,dI,hY,bC,dJ,hZ int32
var h0,h1,h2,h3,h4,J,h5,h6,dK,h7,h8,h9,ia,dL,ib,ic int32
var id,ie,aN,dM,ig,ih,ii,ij,ik,il,im,aO,in,bD,dN,dO int32
var bE,io,dP,ah,ai,ip,u,iq,dQ,dR,ir,is,it,dS,bF,aP int32
var aQ,aj,dT,iu,bG,iv,aR,dU,dV,bH,iw,dW,ak,al,ix,v int32
var iy,dX,dY,iz,iA,iB,dZ,bI,aS,am,C,d0,d1,d2,bJ,iC int32
var bK,d3,iD,iE,iF,iG,iH,iI,bL,iJ,iK,iL,iM,iN,iO,iP int32
var iQ,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0,i1,d4,i2,d5,bM int32
var i3,i4,i5,i6,i7,i8,i9,ja,jb,d6,jc,jd,je,jf,jg,jh int32
var d7,ji,jj,jk,d8,bN,jl,jm,jn,jo,jp,jq,jr,Q,R,w int32
var d9,js,ea,h,eb,bO,ec,an,ao,jt,ed,ju,ee,jv,jw,jx int32
var jy,S,jz,jA,jB,jC,ef,jD,bP,bQ,s,bR,jE,bS,jF,aT int32
var eg,eh,bT,jG,ei,ap,aq,jH,x,jI,ej,ek,jJ,jK,jL,el int32
var bU,aU,K,bV,aV,ar,bW,em,jM,jN,en,jO,as,eo,ep,eq int32
var er,D,jP,jQ,es,et,bX,jR,jS,eu,jT,ev,jU,jV,bY,jW int32
var jX,ew,ex,ey,jY,aW,ez,jZ,bZ,j0,j1,eA,eB,j2,eC,eD int32
var j3,eE,at,eF,eG,eH,b0,j4,j5,j6,b1,j7,j8,j9,ka,kb int32
var kc,aX,kd,ke,kf,kg,kh,b2,ki,kj,kk,kl,km,kn,ko,kp int32
var kq,kr,E,ks,kt,ku,kv,kw,kx,b3,b4,b5,ky,b6,eI,kz int32
var kA,eJ,kB,kC,kD,eK,kE,kF,y,kG,b7,aY,au,b8,eL,kH int32
var kI,eM,kJ,av,eN,f,kK,eO,kL,kM,kN,kO,eP,kP,kQ,kR int32
var kS,kT,eQ,kU,kV,kW,kX,eR,kY,kZ,k0,k1,k2,eS,k3,k4 int32
var k5,k6,k7,k8,k9,eT,la,eU,lb,lc,ld,le,lf,lg,lh,li int32
var lj,r,lk,ll,lm,ln,lo,lp,b9,aZ,aw,ca,eV,lq,lr,eW int32
var ls,ax,eX,cb,eY,cc,cd,eZ,lt,e0,a0,e1,ce,e2,e3,lu int32
var cf,lv,cg,ch,ci,e4,lw,lx,e5,ly,lz,e6,lA,lB,e7,e8 int32
var e9,lC,lD,fa,lE,lF,fb,cj,lG,lH,lI,ck,fc,lJ,lK,lL int32
var lM,lN,lO,lP,lQ,lR,lS,fd,lT,fe,cl,lU,ff,fg,lV,fh int32
var fi,lW,cm,a1,lX,c,d int32
var fj,a2,fk,fl,fm,fn,a3,fo,fp,fq,fr,a4,fs,ft,fu,fv int64
var a5,fw,fx,fy,lY,lZ,l7,l8,l9 int64
_,_,_,_=fZ,h5,iH,kg
T=0
fz=m.G0
fA=m.G4
if fz-fA<65536{goto aQ
}
fB=m.G0
b=fB-192
m.G0=b
fC= *(*int32)(unsafe.Add(a,_consts[0]))
if uint32(b)<=uint32(fC){goto aR
}
e= -1
fE= *_i32(a,uint32(l2)+4)
switch fE-1{case 0:goto aS
case 1:goto aT
case 2:goto aU
case 3:goto aV
default:case 6:goto aW
case 7:goto aX
case 8,12:goto aY
case 10:goto aZ
}
hR= *_i32(a,uint32(l0)+4)
hS=Fn15551(m,hR)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
if hS<0{c=e
d=b
goto b
}
dE= -1
n= *_i32(a,uint32(l0))
if n==0{aN=dE
goto D
}
if l2==0{aN=dE
goto D
}
aM= *_i32(a,uint32(n)+12)
if aM&16!=0{goto a0
}
hV= *_i32(a,uint32(l2)+4)
if hV==18{goto W
}
dF= *_i32(a,uint32(l2)+32)
if dF==0{goto W
}
if aM&64!=0{goto E
}
hW= *_i32(a,uint32(dF)+4)
if int32(uint32(aM&32)>>5)|base.B2i32(hW!=13)==0{goto E
}
a1:Fn15671(m,n,l2)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
X:aN=0
D:dM=aN
a2:if dM<0{c=e
d=b
goto b
}
ig= *_i32(a,uint32(l0))
ih=Fn15680(m,ig)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
if ih<0{c=e
d=b
goto b
}
ij= *_i32(a,uint32(l2)+4)
if ij!=14{c=0
d=b
goto b
}
ik= *_i32(a,uint32(l0)+4)
il=Fn15539(m,ik,1,9843598)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
c=il
d=b
b:m.G0=d+192
return c
aQ:base.Wasm_trap_unreachable()
for{}
aR:cn=0
Fn13876(m,cn,9333652,cn)
a=m.M
fD=m.ExcPending
if fD==0{c= -1
d=b
goto b
}
a:return 0
F:Fn13313(m,a1+8)
a=m.M
lX=m.ExcPending
if lX!=0{goto a
}
c=cm
d=a1
goto b
Y:Fn1848(m,b+68)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
cm=fi
a1=b
goto F
c:ff= -1
fg= *_i32(a,uint32(b)+68)
lV= *_i32(a,uint32(fg))
fh=lV-1
*_i32(a,uint32(fg))=fh
if fh!=0{cm=ff
a1=b
goto F
}
fi=ff
goto Y
l:w= *_i32(a,uint32(l0)+4)
d9=0
Fn13253(m,b+80,8,d9,d9)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
ea= *_i32(a,uint32(l2)+44)
if ea!=0{goto a3
}
a4:Fn13313(m,b+80)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
kF= *_i32(a,uint32(l2)+12)
if kF==0{goto a5
}
ln= *_i32(a,uint32(l0)+4)
lo=Fn15539(m,ln,1,9358281)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
if lo<0{goto c
}
a6:b9= *(*int32)(unsafe.Add(a,_consts[1]))
aZ=0
aw= *_i32(a,uint32(l2)+36)
if aw==aZ{ax=aZ
goto p
}
ca= *_i32(a,uint32(aw)+16)
if b9==ca{goto a7
}
if ca&1!=0{goto a8
}
eV=ca
a9:if eV!=0{ax=aZ
goto p
}
lq= *_i32(a,uint32(aw)+8)
lr=Fn15581(m,lq,b9)
a=m.M
if lr==0{ax=aZ
goto p
}
eW=1
ls= *_i32(a,uint32(aw)+16)
if ls!=0{ax=eW
goto p
}
*_i32(a,uint32(aw)+16)=b9
ax=eW
p:eX=ax
ba:if eX==0{goto Z
}
cb= *_i32(a,uint32(l2)+8)
eY=8894421
if cb==eY{goto bb
}
if cb==0{goto bc
}
cc=cb
cd=eY
bd:eZ=int32(*_u8(a,uint32(cc)))
lt=int32(*_u8(a,uint32(cd)))
if eZ!=lt{goto be
}
e0=1
if eZ!=0{cc=cc+e0
cd=cd+e0
goto bd
}
a0=1
G:if a0==0{goto Z
}
e1= *_i32(a,uint32(l0)+8)
if e1==0{goto aa
}
ce=0
e2= *_i32(a,uint32(e1)+72)
if e2==ce{cf=ce
goto ab
}
e3=Fn13327(m,e2,base.I64_rotl(base.I64_extend_i32_u(l2),int64(60)))
a=m.M
if e3==0{cf=ce
goto ab
}
lu= *_i32(a,uint32(e3))
cf=lu
ab:cg=cf
bf:if cg==0{goto aa
}
if L!=0{goto bg
}
ch= -1
bh:ci=cg
bi:if L==0{goto ac
}
e4= *_i32(a,uint32(l0)+4)
lw=Fn15539(m,e4,1,9843598)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
if lw<0{goto c
}
if l5<0{goto ac
}
e5=ch
bj:ly=Fn15539(m,e4,2,9718109)
a=m.M
lz=m.ExcPending
if lz!=0{goto a
}
if ly<0{goto c
}
e6=e5-1
if e6!=0{e5=e6
goto bj
}
ac:lA=Fn1847(m,l0,b+68,ci,Q,l4,ch,l6)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
if lA<0{goto c
}
e7= *_i32(a,uint32(ci)+24)
if e7!=0{ci=e7
goto bi
}
aa:if L!=0{goto bk
}
bl:lG= *_i32(a,uint32(l0)+4)
lH=Fn15539(m,lG,2,9437774)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
if lH<0{goto c
}
ck= *_i32(a,uint32(l0)+4)
fc= *_i32(a,uint32(b)+72)
if fc!=0{goto bm
}
ad:lN= *_i32(a,uint32(b)+76)
lO=Fn15573(m,ck,lN)
a=m.M
lP=m.ExcPending
if lP!=0{goto a
}
if lO<0{goto c
}
lQ= *_i32(a,uint32(l0)+4)
lR=Fn15539(m,lQ,1,9358281)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
if lR<0{goto c
}
bn:fd= *_i32(a,uint32(b)+68)
lT= *_i32(a,uint32(fd))
fe=lT-1
*_i32(a,uint32(fd))=fe
cl=0
if fe==cl{fi=cl
goto Y
}
cm=cl
a1=b
goto F
q:jo= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+76)=jo
jp= *_i32(a,uint32(l0)+4)
jq=Fn1853(m,jp,b+72)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
if jq<0{goto c
}
Q=g
R=0
goto l
ae: *_i32(a,uint32(b)+72)=d7
ji= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+76)=ji
if i==0{goto bo
}
jj=Fn37990(m,i,8994066)
a=m.M
if jj==0{bN=l3
goto af
}
jk=int32(*_u8(a,uint32(i)))
if jk!=0{goto bp
}
d8=0
bq:bN=d8
af:jl= *_i32(a,uint32(l0)+4)
jm=Fn1853(m,jl,b+72)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
if 0<=jm{Q=bN
R=0
goto l
}
goto c
o:i5= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+76)=i5
i6= *_i32(a,uint32(l0)+4)
i7=Fn1853(m,i6,b+72)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
if i7<0{goto c
}
i9= *_i32(a,uint32(l0)+4)
ja=Fn15539(m,i9,8,9596529)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
if ja<0{goto c
}
d6=1
jc= *_i32(a,uint32(l0)+4)
jd=Fn1850(m,jc,g,d6)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
if jd<0{goto c
}
jf= *_i32(a,uint32(l0)+4)
jg=Fn15539(m,jf,1,9599225)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
if 0<=jg{Q=g
R=d6
goto l
}
goto c
ag:i4=Fn37990(m,i,g)
a=m.M
if i4==0{goto q
}
goto o
ah:if i==0{goto o
}
if g==i{goto q
}
if g!=0{goto ag
}
i3=int32(*_u8(a,uint32(i)))
if i3!=0{goto o
}
goto q
ai:if bM!=0{d7=bM
goto ae
}
goto ah
aj:d1=Fn37990(m,C,8565601)
a=m.M
if d1!=0{goto br
}
d2=l6
bs:if d2!=0{goto c
}
if d1!=0{goto bt
}
bJ=C
bu:if bJ!=0{d7=bJ
goto ae
}
if g!=0{goto bv
}
bK=0
bw:d3=Fn37997(m,C)
a=m.M
iD=Fn13251(m,b+8,C,d3)
a=m.M
if iD!=0{goto bx
}
Fn1846(m,b+68,C,0,g,bK)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
*_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=g
iH=Fn13291(m,b+8,C,d3,b+80)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
bL=C
by: *_i32(a,uint32(b)+72)=bL
iJ= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+76)=iJ
iK= *_i32(a,uint32(l0)+4)
iL=Fn1853(m,iK,b+72)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
if iL<0{goto c
}
iN= *_i32(a,uint32(l0)+4)
iO=Fn15539(m,iN,7,9361075)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
if iO<0{goto c
}
iQ= *_i32(a,uint32(l0)+4)
iR=Fn15573(m,iQ,bL)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
if iR<0{goto c
}
iT= *_i32(a,uint32(l0)+4)
iU=Fn15539(m,iT,2,9597001)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
if iU<0{goto c
}
iW= *_i32(a,uint32(l0)+4)
iX=Fn1850(m,iW,g,1)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
if iX<0{goto c
}
iZ= *_i32(a,uint32(l0)+4)
i0=Fn15539(m,iZ,1,9599225)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
if i0<0{goto c
}
if i==0{goto bz
}
d4=0
i2=int32(*_u8(a,uint32(i)))
if i2!=0{goto bA
}
d5=d4
bB:Q=d5
R=d4
goto l
ak:iu=Fn37997(m,g)
a=m.M
bG=0
iv= *_i32(a,uint32(b+68))
if g!=0{goto bC
}
aR=9844351
bD:dU=Fn13251(m,iv,aR,iu)
a=m.M
if dU==0{aS=bG
goto r
}
dV= *_i32(a,uint32(dU))
bH= *_i32(a,uint32(dV)+20)
if bH==0{aS=bG
goto r
}
iw= *_i32(a,uint32(dV)+16)
dW=iw+bH<<4
ak=bG
fr=base.I64_extend_i32_u(bH)
bE:al=dW-16
a4=1-fr
bF:ix=int32(*_u8(a,uint32(al+8)))
if ix==0{goto bG
}
v= *_i32(a,uint32(al))
iy=Fn37997(m,v)
a=m.M
dX=Fn13251(m,b+8,v,iy)
a=m.M
if dX==0{goto al
}
dY= *_i32(a,uint32(dX))
if dY==aR{goto al
}
iz=Fn37990(m,dY,aR)
a=m.M
if iz!=0{bI=ak
goto am
}
al:if aj==v{goto bH
}
if aj!=0{goto bI
}
iB=int32(*_u8(a,uint32(v)))
if iB!=0{goto an
}
am=v
H:if dT!=0{bM=am
goto ai
}
C=aj
d0=am
goto aj
ao:aj=0
dT=1
goto ak
s:c= -1
d=b
goto b
bJ:aO=0
in= *_i32(a,uint32(b+68))
bD=9844351
dN=Fn13251(m,in,bD,aO)
a=m.M
if dN==0{aP=aO
goto t
}
dO= *_i32(a,uint32(dN))
bE= *_i32(a,uint32(dO)+20)
if bE==0{aP=aO
goto t
}
io= *_i32(a,uint32(dO)+16)
dP=io+bE<<4
ah=aO
fn=base.I64_extend_i32_u(bE)
bK:ai=dP-16
a3=1-fn
bL:ip=int32(*_u8(a,uint32(ai+8)))
if ip==0{goto bM
}
u= *_i32(a,uint32(ai))
iq=Fn37997(m,u)
a=m.M
dQ=Fn13251(m,b+8,u,iq)
a=m.M
if dQ==0{goto ap
}
dR= *_i32(a,uint32(dQ))
if dR==bD{goto ap
}
ir=Fn37990(m,dR,bD)
a=m.M
if ir!=0{bF=ah
goto aq
}
ap:if O==u{goto bN
}
if O!=0{goto bO
}
it=int32(*_u8(a,uint32(u)))
if it!=0{goto ar
}
aQ=u
I:C=O
d0=aQ
goto aj
aT:bB= *_i32(a,uint32(l0)+4)
dC= *_i32(a,uint32(l2)+36)
if dC==0{goto as
}
dD= *_i32(a,uint32(dC)+12)
if dD==0{goto as
}
hL=Fn15573(m,bB,dD)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if hL<0{c=e
d=b
goto b
}
hN=Fn15539(m,bB,1,9362624)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
if hN<0{c=e
d=b
goto b
}
as:hP=Fn1851(m,bB,l2)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
c=hP
d=b
goto b
aV:bA= *_i32(a,uint32(l0)+4)
hF=Fn15539(m,bA,9,9165883)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
if hF<0{c=e
d=b
goto b
}
dB= *_i32(a,uint32(l2)+40)
if dB!=0{goto bP
}
bQ:hJ=Fn15539(m,bA,3,9357596)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
c=hJ
d=b
goto b
aW:ad= *_i32(a,uint32(l0)+4)
if l6==0{goto J
}
bu= *_i32(a,uint32(l2)+8)
dm=58
dn=Fn37989(m,bu,dm)
a=m.M
ha=int32(*_u8(a,uint32(dn)))
if ha==dm{goto bR
}
do=0
bS:if do!=0{c=e
d=b
goto b
}
dp=8792038
bv=0
dq=int32(*_u8(a,uint32(bu)))
if dq==bv{aH=dp
aI=bv
goto K
}
bw=bu+1
ae=dp
af=dq
bT:bx=int32(*_u8(a,uint32(ae)))
if bx==0{goto bU
}
if af==bx{goto at
}
hb=Fn37838(m,af)
a=m.M
hc=Fn37838(m,bx)
a=m.M
if hb==hc{goto at
}
aH=ae
aI=af
K:hd=Fn37838(m,aI)
a=m.M
he=int32(*_u8(a,uint32(aH)))
hf=Fn37838(m,he)
a=m.M
if hd-hf==0{c=e
d=b
goto b
}
aJ= *_i32(a,uint32(l2)+40)
if aJ==0{goto J
}
hg=int32(*_u8(a,uint32(aJ)))
if hg!=0{goto bV
}
dz=aJ
bW:ht=Fn38006(m,dz,9357749)
a=m.M
if ht==0{goto J
}
c=e
d=b
goto b
aX:br= *_i32(a,uint32(l0)+4)
if l6==0{goto L
}
P= *_i32(a,uint32(l2)+40)
if P==0{goto L
}
gQ=int32(*_u8(a,uint32(P)))
if gQ!=0{goto bX
}
bY:g2=Fn38006(m,P,9510588)
a=m.M
if g2!=0{c=e
d=b
goto b
}
dk=Fn37997(m,P)
a=m.M
if dk==0{goto L
}
g3=int32(*_u8(a,uint32(P+dk-1)))
if g3==45{c=e
d=b
goto b
}
L:g4=Fn15539(m,br,4,9510581)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if g4<0{c=e
d=b
goto b
}
dl= *_i32(a,uint32(l2)+40)
if dl!=0{goto bZ
}
b0:g8=Fn15539(m,br,3,9357934)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
c=g8
d=b
goto b
aU:gA= *_i32(a,uint32(l0)+4)
if l6==0{goto M
}
bo= *_i32(a,uint32(l2)+40)
if bo==0{goto M
}
gB=int32(*_u8(a,uint32(bo)))
if gB==0{goto M
}
j=bo
b1: *_i32(a,uint32(b)+80)=4
z=b+80
if j==0{goto au
}
if z==0{goto au
}
ab=int32(*_i8(a,uint32(j)))
aD=ab&255
aE= *_i32(a,uint32(z))
if 0<=ab{goto b2
}
if aE<2{goto f
}
gC=int32(*_i8(a,uint32(j)+1))
if-65<gC{goto f
}
if uint32(ab)<=4294967263{goto b3
}
if aE==2{goto f
}
gE=int32(*_i8(a,uint32(j)+2))
if-65<gE{goto f
}
if uint32(ab)<=4294967279{goto b4
}
if uint32(aE)<4{goto f
}
gH=int32(*_i8(a,uint32(j)+3))
if-65<gH{goto f
}
*_i32(a,uint32(z))=4
gI=int32(*_u8(a,uint32(j)+1))
dc=aD<<18&1835008|gI&63<<12
if uint32(dc-1114112)<4293918720{goto f
}
gJ=int32(*_u8(a,uint32(j)+3))
dd=63
gK=int32(*_u8(a,uint32(j)+2))
o=gJ&dd|gK&dd<<6|dc
N:if o<0{goto s
}
if uint32(o)<=255{goto b5
}
if uint32(o)<55296{goto u
}
if uint32(o-57344)<8190{goto u
}
if 1048575<uint32(o-65536){goto s
}
u:gL= *_i32(a,uint32(b)+80)
de=j+gL
gM=int32(*_u8(a,uint32(de)))
if gM!=0{j=de
goto b1
}
M:gN= *_i32(a,uint32(l2)+40)
gO=Fn1850(m,gA,gN,0)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
c=gO
d=b
goto b
aY:gp= *_i32(a,uint32(l0)+4)
gq=Fn15551(m,gp)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if gq<0{c=e
d=b
goto b
}
c7=b+80
base.MemoryCopy(m,c7,l2,int32(96))
*_i64(a,uint32(b)+92)=0
gs= *_i32(a,uint32(l0))
gt=Fn15667(m,gs,c7)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if gt<0{c=e
d=b
goto b
}
gv= *_i32(a,uint32(l0))
gw=Fn15680(m,gv)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
if gw<0{c=e
d=b
goto b
}
c8= *_i32(a,uint32(l2)+12)
if c8==0{goto b6
}
bn=c8
b7:gy=Fn1847(m,l0,l1,bn,l3,l4,l5,l6)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
if gy<0{c=e
d=b
goto b
}
c9= *_i32(a,uint32(bn)+24)
if c9!=0{bn=c9
goto b7
}
c=0
d=b
goto b
aZ:c5= *_i32(a,uint32(l2)+12)
if c5==0{goto b8
}
bm=c5
b9:gm=Fn1847(m,l0,l1,bm,l3,l4,l5,l6)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
if gm<0{goto ca
}
c6= *_i32(a,uint32(bm)+24)
if c6!=0{bm=c6
goto b9
}
c=0
d=b
goto b
aS:if l6!=0{goto cb
}
cc:if l5<0{L=T
goto O
}
cp= *_i32(a,uint32(l2)+12)
if cp==0{L=T
goto O
}
ba=cp
cd:fG= *_i32(a,uint32(ba)+4)
cq=fG-6
cr=base.B2i32(uint32(cq)<4294967293)
if 4294967292<uint32(cq){L=cr
goto O
}
cs= *_i32(a,uint32(ba)+24)
if cs!=0{ba=cs
goto cd
}
L=cr
O:fH= *_i32(a,uint32(l0)+4)
fI=Fn15539(m,fH,1,9359045)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if fI<0{c= -1
d=b
goto b
}
*_i64(a,uint32(b)+72)=0
bb= *_i32(a,uint32(l1))
fK= *_i32(a,uint32(bb))
*_i32(a,uint32(bb))=fK+1
*_i32(a,uint32(b)+68)=bb
ct=8
cu=0
Fn13253(m,b+ct,ct,cu,cu)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
cv= *_i32(a,uint32(l2)+44)
if cv!=0{goto ce
}
i=T
cf:aA= *_i32(a,uint32(l2)+36)
if aA!=0{goto cg
}
g=T
ch:if l3!=g{goto ci
}
cj:bf= *(*int32)(unsafe.Add(a,_consts[2]))
aB=0
W= *_i32(a,uint32(l2)+36)
if W==aB{X=aB
goto v
}
bg= *_i32(a,uint32(W)+16)
if bf==bg{goto ck
}
if bg&1!=0{goto cl
}
cR=bg
cm:if cR!=0{X=aB
goto v
}
f3= *_i32(a,uint32(W)+8)
f4=Fn15581(m,f3,bf)
a=m.M
if f4==0{X=aB
goto v
}
cS=1
f5= *_i32(a,uint32(W)+16)
if f5!=0{X=cS
goto v
}
*_i32(a,uint32(W)+16)=bf
X=cS
v:cT=X
cn:if cT==0{goto co
}
cV=8792038
*_i32(a,uint32(b)+72)=cV
cW= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+76)=cW
bh= *_i32(a,uint32(l0)+4)
f7=Fn15573(m,bh,cV)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7<0{goto c
}
f9=Fn15539(m,bh,1,9362624)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if f9<0{goto c
}
cX=bh
cY=cW
cp:gb=Fn15573(m,cX,cY)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
if gb<0{goto c
}
Q=l3
R=base.B2i32(i!=0)
goto l
cb:a6= *_i32(a,uint32(l2)+8)
if a6==0{goto cq
}
a7=1
a8=Fn15204(m,a6,-1,a7)
a=m.M
if a8==0{a9=a7
goto av
}
if a6==a8{a9=a7
goto av
}
fF=int32(*_u8(a,uint32(a8)))
a9=base.B2i32(fF&255!=0)
av:co=a9
cr:if co!=0{c=e
d=b
goto b
}
goto cc
cq:co= -1
goto cr
ce:F=cv
G=T
cs:bc= *(*int32)(unsafe.Add(a,_consts[3]))
ay=0
U= *_i32(a,uint32(F)+36)
if U==ay{V=ay
goto w
}
bd= *_i32(a,uint32(U)+16)
if bc==bd{goto ct
}
if bd&1!=0{goto cu
}
cw=bd
cv:if cw!=0{V=ay
goto w
}
fM= *_i32(a,uint32(U)+8)
fN=Fn15581(m,fM,bc)
a=m.M
if fN==0{V=ay
goto w
}
cx=1
fO= *_i32(a,uint32(U)+16)
if fO!=0{V=cx
goto w
}
*_i32(a,uint32(U)+16)=bc
V=cx
w:cy=V
cw:if cy==0{t=G
goto j
}
fP= *_i32(a,uint32(F)+36)
fQ= *_i32(a,uint32(fP)+12)
if fQ==0{goto cx
}
N= *_i32(a,uint32(F)+8)
cC= *_i32(a,uint32(F)+12)
if cC!=0{goto cy
}
H=9844351
cz:fR=Fn37990(m,H,8994066)
a=m.M
if fR==0{t=G
goto j
}
fS= *_i32(a,uint32(b)+68)
cF=Fn37997(m,H)
a=m.M
cG=Fn13251(m,fS,H,cF)
a=m.M
if cG==0{goto aw
}
cH= *_i32(a,uint32(cG))
cI= *_i32(a,uint32(cH)+20)
if cI==0{goto aw
}
fT= *_i32(a,uint32(cH)+16)
az=fT
cJ=cI<<4
cA:fU=int32(*_u8(a,uint32(az+8)))
if fU==0{goto ax
}
be= *_i32(a,uint32(az))
if be==N{t=G
goto j
}
if be!=0{goto cB
}
fW=int32(*_u8(a,uint32(N)))
if fW==0{t=G
goto j
}
ax:cK=16
cL=cJ-cK
if cL!=0{az=az+cK
cJ=cL
goto cA
}
aw:cM=0
cN=int32(*_u8(a,uint32(H)))
if cN!=0{goto cC
}
cO=cM
cD:Fn1846(m,b+68,N,cM,cO,cF)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
fY=Fn37997(m,N)
a=m.M
*_i32(a,uint32(b)+88)=13
if cN!=0{goto cE
}
cP=9844351
cF: *_i32(a,uint32(b)+80)=cP
fZ=Fn13291(m,b+8,N,fY,b+80)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
t=G
j:cQ= *_i32(a,uint32(F)+24)
if cQ!=0{F=cQ
G=t
goto cs
}
i=t
goto cf
ct:cy=1
goto cw
cu:cw=0
goto cv
cx:cz= *_i32(a,uint32(F)+12)
if cz==0{goto cG
}
cA= *_i32(a,uint32(cz)+40)
if cA!=0{goto cH
}
cB=9844351
cI:t=cB
goto j
cG:t=9844351
goto j
cH:cB=cA
goto cI
cy:cD= *_i32(a,uint32(cC)+40)
if cD!=0{goto cJ
}
cE=9844351
cK:H=cE
goto cz
cJ:cE=cD
goto cK
cB:fV=Fn37990(m,be,N)
a=m.M
if fV!=0{goto ax
}
t=G
goto j
cC:cO=H
goto cD
cE:cP=H
goto cF
cg:f1= *_i32(a,uint32(aA)+8)
g=f1
goto ch
P:if aA!=0{goto cL
}
cM:if g==i{goto ah
}
if g==0{goto cN
}
if i==0{goto cO
}
gl=Fn37990(m,g,i)
a=m.M
if gl!=0{goto ao
}
goto ag
ci:if l3==0{goto P
}
if g==0{goto P
}
f2=Fn37990(m,l3,g)
a=m.M
if f2!=0{goto P
}
goto cj
ck:cT=1
goto cn
cl:cR=0
goto cm
co:cU= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+76)=cU
f6= *_i32(a,uint32(l0)+4)
cX=f6
cY=cU
goto cp
cP:if g==0{goto bJ
}
aj=O
dT=0
goto ak
cL:O= *_i32(a,uint32(aA)+12)
if O!=0{goto cP
}
goto cM
cN:if i==0{goto o
}
gd=int32(*_u8(a,uint32(i)))
if gd==0{goto q
}
Y=0
ge= *_i32(a,uint32(b+68))
bi=9844351
cZ=Fn13251(m,ge,bi,Y)
a=m.M
if cZ==0{aC=Y
goto x
}
c0= *_i32(a,uint32(cZ))
bj= *_i32(a,uint32(c0)+20)
if bj==0{aC=Y
goto x
}
gf= *_i32(a,uint32(c0)+16)
c1=gf+bj<<4
Z=Y
fj=base.I64_extend_i32_u(bj)
cQ:aa=c1-16
a2=1-fj
cR:gg=int32(*_u8(a,uint32(aa+8)))
if gg==0{goto cS
}
I= *_i32(a,uint32(aa))
gh=Fn37997(m,I)
a=m.M
c2=Fn13251(m,b+8,I,gh)
a=m.M
if c2==0{goto ay
}
c3= *_i32(a,uint32(c2))
if c3==bi{goto ay
}
gi=Fn37990(m,c3,bi)
a=m.M
if gi!=0{bk=Z
goto az
}
ay:if Y==I{goto cT
}
gj=int32(*_u8(a,uint32(I)))
if gj!=0{goto cU
}
bl=I
aA:bM=bl
goto ai
x:bl=aC
goto aA
cV:aC=bk
goto x
cS:fk=1
fl=a2+fk
if fl!=fk{aa=aa-16
a2=fl
goto cR
}
aC=Z
goto x
az:fm=0
if a2!=fm{c1=aa
Z=bk
fj=fm-a2
goto cQ
}
goto cV
cT:bl=I
goto aA
cU:if Z!=0{goto cW
}
c4=I
cX:bk=c4
goto az
cW:c4=Z
goto cX
cO:gk=int32(*_u8(a,uint32(g)))
if gk==0{goto o
}
goto ao
b8:c=0
d=b
goto b
ca:c=e
d=b
goto b
b6:c=0
d=b
goto b
Q:o=bq
goto N
aB:bq= -1
goto Q
f: *_i32(a,uint32(z))=0
goto aB
au:if z==0{goto aB
}
goto f
b2:if aE<=0{goto f
}
*_i32(a,uint32(z))=1
o=aD
goto N
b3:if uint32(ab)<4294967234{goto f
}
*_i32(a,uint32(z))=2
gD=int32(*_u8(a,uint32(j)+1))
o=aD<<6&1984|gD&63
goto N
b4: *_i32(a,uint32(z))=3
da=aD<<12&61440
gF=int32(*_u8(a,uint32(j)+1))
bp=da|gF&63<<6
if uint32(bp)<2048{goto f
}
gG=int32(*_u8(a,uint32(j)+2))
db=bp|gG&63
if uint32(bp)<55296{bq=db
goto Q
}
if uint32(da)<57344{goto f
}
bq=db
goto Q
b5:if 31<uint32(o){goto u
}
if 13<uint32(o){goto s
}
if int32(1)<<(uint(o)%32)&9728!=0{goto u
}
goto s
bX:k=P
cY: *_i32(a,uint32(b)+80)=4
A=b+80
if k==0{goto aC
}
if A==0{goto aC
}
ac=int32(*_i8(a,uint32(k)))
aF=ac&255
aG= *_i32(a,uint32(A))
if 0<=ac{goto cZ
}
if aG<2{goto g
}
gR=int32(*_i8(a,uint32(k)+1))
if-65<gR{goto g
}
if uint32(ac)<=4294967263{goto c0
}
if aG==2{goto g
}
gT=int32(*_i8(a,uint32(k)+2))
if-65<gT{goto g
}
if uint32(ac)<=4294967279{goto c1
}
if uint32(aG)<4{goto g
}
gW=int32(*_i8(a,uint32(k)+3))
if-65<gW{goto g
}
*_i32(a,uint32(A))=4
gX=int32(*_u8(a,uint32(k)+1))
dh=aF<<18&1835008|gX&63<<12
if uint32(dh-1114112)<4293918720{goto g
}
gY=int32(*_u8(a,uint32(k)+3))
di=63
gZ=int32(*_u8(a,uint32(k)+2))
p=gY&di|gZ&di<<6|dh
R:if p<0{c=e
d=b
goto b
}
if uint32(p)<=255{goto c2
}
if uint32(p)<55296{goto y
}
if uint32(p-57344)<8190{goto y
}
if 1048575<uint32(p-65536){c=e
d=b
goto b
}
y:g0= *_i32(a,uint32(b)+80)
dj=k+g0
g1=int32(*_u8(a,uint32(dj)))
if g1!=0{k=dj
goto cY
}
goto bY
S:p=bt
goto R
aD:bt= -1
goto S
g: *_i32(a,uint32(A))=0
goto aD
aC:if A==0{goto aD
}
goto g
cZ:if aG<=0{goto g
}
*_i32(a,uint32(A))=1
p=aF
goto R
c0:if uint32(ac)<4294967234{goto g
}
*_i32(a,uint32(A))=2
gS=int32(*_u8(a,uint32(k)+1))
p=aF<<6&1984|gS&63
goto R
c1: *_i32(a,uint32(A))=3
df=aF<<12&61440
gU=int32(*_u8(a,uint32(k)+1))
bs=df|gU&63<<6
if uint32(bs)<2048{goto g
}
gV=int32(*_u8(a,uint32(k)+2))
dg=bs|gV&63
if uint32(bs)<55296{bt=dg
goto S
}
if uint32(df)<57344{goto g
}
bt=dg
goto S
c2:if 31<uint32(p){goto y
}
if 13<uint32(p){c=e
d=b
goto b
}
if int32(1)<<(uint(p)%32)&9728!=0{goto y
}
c=e
d=b
goto b
bZ:g6=Fn15573(m,br,dl)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if g6<0{c=e
d=b
goto b
}
goto b0
J:hu=Fn15539(m,ad,2,9335456)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if hu<0{c=e
d=b
goto b
}
hw= *_i32(a,uint32(l2)+8)
hx=Fn15573(m,ad,hw)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
if hx<0{c=e
d=b
goto b
}
hz=Fn15539(m,ad,1,9718121)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if hz<0{c=e
d=b
goto b
}
dA= *_i32(a,uint32(l2)+40)
if dA!=0{goto c3
}
c4:hD=Fn15539(m,ad,2,9357749)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
c=hD
d=b
goto b
bR:do=dn
goto bS
c5:aH=ds
aI=bv
goto K
bU:aH=ae
aI=af
goto K
at:dr=1
ds=ae+dr
dt=int32(*_u8(a,uint32(bw)))
if dt!=0{bw=bw+dr
ae=ds
af=dt
goto bT
}
goto c5
bV:l=aJ
c6: *_i32(a,uint32(b)+80)=4
B=b+80
if l==0{goto aE
}
if B==0{goto aE
}
ag=int32(*_i8(a,uint32(l)))
aK=ag&255
aL= *_i32(a,uint32(B))
if 0<=ag{goto c7
}
if aL<2{goto h
}
hh=int32(*_i8(a,uint32(l)+1))
if-65<hh{goto h
}
if uint32(ag)<=4294967263{goto c8
}
if aL==2{goto h
}
hj=int32(*_i8(a,uint32(l)+2))
if-65<hj{goto h
}
if uint32(ag)<=4294967279{goto c9
}
if uint32(aL)<4{goto h
}
hm=int32(*_i8(a,uint32(l)+3))
if-65<hm{goto h
}
*_i32(a,uint32(B))=4
hn=int32(*_u8(a,uint32(l)+1))
dw=aK<<18&1835008|hn&63<<12
if uint32(dw-1114112)<4293918720{goto h
}
ho=int32(*_u8(a,uint32(l)+3))
dx=63
hp=int32(*_u8(a,uint32(l)+2))
q=ho&dx|hp&dx<<6|dw
T:if q<0{c=e
d=b
goto b
}
if uint32(q)<=255{goto da
}
if uint32(q)<55296{goto z
}
if uint32(q-57344)<8190{goto z
}
if 1048575<uint32(q-65536){c=e
d=b
goto b
}
z:hq= *_i32(a,uint32(b)+80)
dy=l+hq
hr=int32(*_u8(a,uint32(dy)))
if hr!=0{l=dy
goto c6
}
hs= *_i32(a,uint32(l2)+40)
dz=hs
goto bW
U:q=bz
goto T
aF:bz= -1
goto U
h: *_i32(a,uint32(B))=0
goto aF
aE:if B==0{goto aF
}
goto h
c7:if aL<=0{goto h
}
*_i32(a,uint32(B))=1
q=aK
goto T
c8:if uint32(ag)<4294967234{goto h
}
*_i32(a,uint32(B))=2
hi=int32(*_u8(a,uint32(l)+1))
q=aK<<6&1984|hi&63
goto T
c9: *_i32(a,uint32(B))=3
du=aK<<12&61440
hk=int32(*_u8(a,uint32(l)+1))
by=du|hk&63<<6
if uint32(by)<2048{goto h
}
hl=int32(*_u8(a,uint32(l)+2))
dv=by|hl&63
if uint32(by)<55296{bz=dv
goto U
}
if uint32(du)<57344{goto h
}
bz=dv
goto U
da:if 31<uint32(q){goto z
}
if 13<uint32(q){c=e
d=b
goto b
}
if int32(1)<<(uint(q)%32)&9728!=0{goto z
}
c=e
d=b
goto b
c3:hB=Fn15573(m,ad,dA)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
if hB<0{c=e
d=b
goto b
}
goto c4
bP:hH=Fn15573(m,bA,dB)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
if hH<0{c=e
d=b
goto b
}
goto bQ
a0:Fn15670(m,n,l2)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
goto X
E:Fn15344(m)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
dG= *_i32(a,uint32(n))
if dG==0{goto db
}
ib= *_i32(a,uint32(n)+8)
ic= *_i32(a,uint32(n)+12)
Fn15660(m,ib,l2,dG,ic&1)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
goto X
W:if aM&64==0{goto a1
}
goto E
db:dH=0
dI= *_i32(a,uint32(l2)+32)
if dI!=0{goto dc
}
bC=dH
dd:if bC!=0{goto de
}
dJ=9259183
df:hZ=Fn15669(m,n,dJ)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
if hZ<0{aN=dH
goto D
}
h1= *_i32(a,uint32(n)+8)
h2= *_i32(a,uint32(n))
h3= *_i32(a,uint32(n)+12)
Fn15660(m,h1,l2,h2,h3&1)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
J= *_i32(a,uint32(n)+8)
h5=Fn15551(m,J)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
dK= *_i32(a,uint32(J)+12)
if dK!=0{goto dg
}
dh:dL=0
*_i32(a,uint32(n))=dL
dM=dL
goto a2
dc:hY= *_i32(a,uint32(dI)+60)
bC=hY
goto dd
de:dJ=bC
goto df
dg:Fn15129(m,dK)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
*_i32(a,uint32(J)+12)=0
h8= *_i32(a,uint32(J)+16)
Fn15073(m,h8)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
ia= *_i32(a,uint32(J)+20)
*_i32(a,uint32(J)+20)=0
*_i32(a,uint32(J)+16)=ia
goto dh
t:aQ=aP
goto I
di:aP=bF
goto t
bM:fo=1
fp=a3+fo
if fp!=fo{ai=ai-16
a3=fp
goto bL
}
aP=ah
goto t
aq:fq=0
if a3!=fq{dP=ai
ah=bF
fn=fq-a3
goto bK
}
goto di
bN:aQ=u
goto I
ar:if ah!=0{goto dj
}
dS=u
dk:bF=dS
goto aq
bO:is=Fn37990(m,O,u)
a=m.M
if is!=0{goto ar
}
aQ=u
goto I
dj:dS=ah
goto dk
r:am=aS
goto H
bC:aR=g
goto bD
dl:aS=bI
goto r
bG:fs=1
ft=a4+fs
if ft!=fs{al=al-16
a4=ft
goto bF
}
aS=ak
goto r
am:fu=0
if a4!=fu{dW=al
ak=bI
fr=fu-a4
goto bE
}
goto dl
bH:am=v
goto H
an:if ak!=0{goto dm
}
dZ=v
dn:bI=dZ
goto am
bI:iA=Fn37990(m,aj,v)
a=m.M
if iA!=0{goto an
}
am=v
goto H
dm:dZ=ak
goto dn
br:d2=0
goto bs
bt:bJ=d0
goto bu
bv:iC=Fn37997(m,g)
a=m.M
bK=iC
goto bw
bx:iE=Fn1852(m,b+68,b+8,g,bK,l4)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
bL=iE
goto by
bz:Q=l3
R=0
goto l
bA:d5=i
goto bB
bo:bN=l3
goto af
bp:d8=i
goto bq
e:Fn13313(m,b+80)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
goto c
a3:h=ea
do:if l6!=0{goto dp
}
dq:bP=0
bQ= *_i32(a,uint32(h)+36)
if bQ==bP{E=bP
goto m
}
s= *_i32(a,uint32(bQ)+8)
if s==0{E=bP
goto m
}
bR= *_i32(a,uint32(bQ)+12)
jE=Fn37997(m,s)
a=m.M
bS=0
jF= *_i32(a,uint32(b+68))
if s!=0{goto dr
}
aT=9844351
ds:eg=Fn13251(m,jF,aT,jE)
a=m.M
if eg==0{aU=bS
goto A
}
eh= *_i32(a,uint32(eg))
bT= *_i32(a,uint32(eh)+20)
if bT==0{aU=bS
goto A
}
jG= *_i32(a,uint32(eh)+16)
ei=jG+bT<<4
ap=bS
fv=base.I64_extend_i32_u(bT)
dt:aq=ei-16
a5=1-fv
du:jH=int32(*_u8(a,uint32(aq+8)))
if jH==0{goto dv
}
x= *_i32(a,uint32(aq))
jI=Fn37997(m,x)
a=m.M
ej=Fn13251(m,b+8,x,jI)
a=m.M
if ej==0{goto aG
}
ek= *_i32(a,uint32(ej))
if ek==aT{goto aG
}
jJ=Fn37990(m,ek,aT)
a=m.M
if jJ!=0{bU=ap
goto aH
}
aG:if bR==x{goto dw
}
if bR!=0{goto dx
}
jL=int32(*_u8(a,uint32(x)))
if jL!=0{goto aI
}
K=x
V:bV= *(*int32)(unsafe.Add(a,_consts[3]))
aV=0
ar= *_i32(a,uint32(h)+36)
if ar==aV{as=aV
goto B
}
bW= *_i32(a,uint32(ar)+16)
if bV==bW{goto dy
}
if bW&1!=0{goto dz
}
em=bW
dA:if em!=0{as=aV
goto B
}
jM= *_i32(a,uint32(ar)+8)
jN=Fn15581(m,jM,bV)
a=m.M
if jN==0{as=aV
goto B
}
en=1
jO= *_i32(a,uint32(ar)+16)
if jO!=0{as=en
goto B
}
*_i32(a,uint32(ar)+16)=bV
as=en
B:eo=as
dB:if eo!=0{goto dC
}
if K!=0{E=K
goto m
}
j6= *_i32(a,uint32(h)+36)
b1= *_i32(a,uint32(j6)+12)
if b1!=0{goto dD
}
dE:j9=Fn37997(m,s)
a=m.M
ka=Fn1852(m,b+68,b+8,s,j9,l4)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
b2=ka
dF:ki=Fn15539(m,w,7,9361075)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
if ki<0{goto e
}
kk=Fn15573(m,w,b2)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
if kk<0{goto e
}
km=Fn15539(m,w,2,9597001)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
if km<0{goto e
}
ko=Fn1850(m,w,s,1)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
if ko<0{goto e
}
kq=Fn15539(m,w,1,9599225)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
if kq<0{goto e
}
E=b2
m:ks=Fn15539(m,w,1,9718121)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
if ks<0{goto e
}
if E!=0{goto dG
}
dH:if l6==0{goto aJ
}
b3= *_i32(a,uint32(h)+8)
if b3==0{goto dI
}
b4=1
b5=Fn15204(m,b3,-1,b4)
a=m.M
if b5==0{b6=b4
goto aK
}
if b3==b5{b6=b4
goto aK
}
ky=int32(*_u8(a,uint32(b5)))
b6=base.B2i32(ky&255!=0)
aK:eI=b6
dJ:if eI!=0{goto e
}
kz= *_i32(a,uint32(h)+8)
kA=Fn37990(m,kz,8565601)
a=m.M
if kA!=0{goto aJ
}
eJ= *_i32(a,uint32(h)+36)
if eJ==0{goto e
}
kB= *_i32(a,uint32(eJ)+8)
if kB==0{goto e
}
aJ:kC=Fn1851(m,w,h)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
if kC<0{goto e
}
n:eK= *_i32(a,uint32(h)+24)
if eK!=0{h=eK
goto do
}
goto a4
dp:eb= *_i32(a,uint32(h)+36)
if eb!=0{goto dK
}
dL:ec= *_i32(a,uint32(h)+8)
an=Fn37997(m,ec)
a=m.M
ao=Fn11462(m,(an+28)&-8)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
*_i32(a,uint32(ao)+16)=an
*_i64(a,uint32(ao)+8)=0
*_i64(a,uint32(ao))=94489280513
ed=ao+20
if an!=0{goto dM
}
dN:ju=0
*_u8(a,uint32(an+ed))=uint8(ju)
S=ao
dO:jz=Fn13298(m,b+80,S)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
jB=int32(*_u8(a,uint32(S)+4))
if jB&64!=0{goto aL
}
jC= *_i32(a,uint32(S))
ef=jC-1
*_i32(a,uint32(S))=ef
if ef!=0{goto aL
}
Fn11415(m,S)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
aL:if jz==0{goto e
}
goto dq
dP:ee= *_i32(a,uint32(h)+8)
jv=Fn37997(m,bO)
a=m.M
jw=Fn37997(m,ee)
a=m.M
jx=Fn13786(m,bO,jv,9844351,1,ee,jw)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
S=jx
goto dO
dK:bO= *_i32(a,uint32(eb)+8)
if bO!=0{goto dP
}
goto dL
dM:base.MemoryCopy(m,ed,ec,an)
goto dN
A:K=aU
goto V
dr:aT=s
goto ds
dQ:aU=bU
goto A
dv:fw=1
fx=a5+fw
if fx!=fw{aq=aq-16
a5=fx
goto du
}
aU=ap
goto A
aH:fy=0
if a5!=fy{ei=aq
ap=bU
fv=fy-a5
goto dt
}
goto dQ
dw:K=x
goto V
aI:if ap!=0{goto dR
}
el=x
dS:bU=el
goto aH
dx:jK=Fn37990(m,bR,x)
a=m.M
if jK!=0{goto aI
}
K=x
goto V
dR:el=ap
goto dS
dy:eo=1
goto dB
dz:em=0
goto dA
dC:ep= *_i32(a,uint32(h)+12)
if ep!=0{goto dT
}
D=9844351
dU:jP=Fn37990(m,D,8994066)
a=m.M
if jP==0{goto n
}
jQ= *_i32(a,uint32(h)+36)
es= *_i32(a,uint32(jQ)+12)
if R!=0{goto dV
}
if es==0{goto k
}
dW:eu= *_i32(a,uint32(h)+8)
jT=Fn37997(m,eu)
a=m.M
ev=Fn13251(m,b+8,eu,jT)
a=m.M
if ev!=0{goto dX
}
dY:bY= *_i32(a,uint32(h)+8)
jW= *_i32(a,uint32(b)+68)
jX=Fn37997(m,D)
a=m.M
ew=Fn13251(m,jW,D,jX)
a=m.M
if ew==0{goto k
}
ex= *_i32(a,uint32(ew))
ey= *_i32(a,uint32(ex)+20)
if ey==0{goto k
}
jY= *_i32(a,uint32(ex)+16)
aW=jY
ez=ey<<4
dZ:jZ=int32(*_u8(a,uint32(aW+8)))
if jZ==0{goto aM
}
bZ= *_i32(a,uint32(aW))
if bZ==bY{goto n
}
if bZ!=0{goto d0
}
j1=int32(*_u8(a,uint32(bY)))
if j1==0{goto n
}
aM:eA=16
eB=ez-eA
if eB!=0{aW=aW+eA
ez=eB
goto dZ
}
k:j2= *_i32(a,uint32(h)+36)
eC= *_i32(a,uint32(j2)+12)
if eC!=0{goto d1
}
at=K
d2:if l6==0{E=at
goto m
}
eF= *_i32(a,uint32(h)+12)
if eF!=0{goto d3
}
b0=9844351
d4:j4=Fn37990(m,b0,9437078)
a=m.M
if j4==0{goto e
}
if at==0{E=at
goto m
}
j5=int32(*_u8(a,uint32(b0)))
if j5!=0{E=at
goto m
}
goto e
dT:eq= *_i32(a,uint32(ep)+40)
if eq!=0{goto d5
}
er=9844351
d6:D=er
goto dU
d5:er=eq
goto d6
dV:if es!=0{goto dW
}
et= *_i32(a,uint32(l2)+36)
if et==0{goto aN
}
bX= *_i32(a,uint32(et)+8)
if bX==D{goto k
}
if bX==0{goto aN
}
jR=Fn37990(m,bX,D)
a=m.M
if jR==0{goto k
}
goto n
aN:jS=int32(*_u8(a,uint32(D)))
if jS==0{goto k
}
goto n
dX:jU= *_i32(a,uint32(ev))
jV=Fn37990(m,jU,D)
a=m.M
if jV==0{goto k
}
goto dY
d0:j0=Fn37990(m,bZ,bY)
a=m.M
if j0!=0{goto aM
}
goto n
d1:eD=8565601
j3=Fn37990(m,eC,eD)
a=m.M
if j3!=0{goto d7
}
eE=eD
d8:at=eE
goto d2
d7:eE=K
goto d8
d3:eG= *_i32(a,uint32(eF)+40)
if eG!=0{goto d9
}
eH=9844351
ea:b0=eH
goto d4
d9:eH=eG
goto ea
eb:kc= *_i32(a,uint32(h)+36)
aX= *_i32(a,uint32(kc)+12)
kd=Fn37997(m,s)
a=m.M
Fn1846(m,b+68,aX,0,s,kd)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
kf=Fn37997(m,aX)
a=m.M
*_i32(a,uint32(b)+184)=13
*_i32(a,uint32(b)+176)=s
kg=Fn13291(m,b+8,aX,kf,b+176)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
b2=aX
goto dF
dD:j7=Fn37997(m,b1)
a=m.M
j8=Fn13251(m,b+8,b1,j7)
a=m.M
if j8==0{goto eb
}
goto dE
dG:ku=Fn15573(m,w,E)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
if ku<0{goto e
}
kw=Fn15539(m,w,1,9362624)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
if kw<0{goto e
}
goto dH
dI:eI= -1
goto dJ
a5:y=0
kG= *(*int32)(unsafe.Add(a,_consts[4]))
if kG!=0{r=y
goto i
}
b7= *(*int32)(unsafe.Add(a,_consts[1]))
aY=0
au= *_i32(a,uint32(l2)+36)
if au==aY{av=aY
goto C
}
b8= *_i32(a,uint32(au)+16)
if b7==b8{goto ec
}
if b8&1!=0{goto ed
}
eL=b8
ee:if eL!=0{av=aY
goto C
}
kH= *_i32(a,uint32(au)+8)
kI=Fn15581(m,kH,b7)
a=m.M
if kI==0{av=aY
goto C
}
eM=1
kJ= *_i32(a,uint32(au)+16)
if kJ!=0{av=eM
goto C
}
*_i32(a,uint32(au)+16)=b7
av=eM
C:eN=av
ef:if eN!=0{goto eg
}
lh= *_i32(a,uint32(l0)+4)
li=Fn15539(m,lh,1,9440401)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
if li<0{goto c
}
r=1
i:lk= *_i32(a,uint32(l0)+4)
ll=Fn15539(m,lk,1,9358281)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
if ll<0{goto c
}
if r!=0{goto bn
}
goto a6
ec:eN=1
goto ef
ed:eL=0
goto ee
eg:f= *_i32(a,uint32(l2)+8)
kK=Fn37997(m,f)
a=m.M
switch kK-2{case 0:goto eh
case 1:goto ei
case 2:goto ej
case 3:goto ek
case 4:goto el
case 5:goto em
case 6:goto en
default:r=y
goto i
}
d:le= *_i32(a,uint32(l0)+4)
lf=Fn15539(m,le,2,9440400)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
if 0<=lf{r=1
goto i
}
goto c
el:la= *_i32(a,uint32(f))
eU=f+3
lb= *_i32(a,uint32(eU))
if la^1736009067|(lb^7234919)==0{goto d
}
lc= *_i32(a,uint32(f))
ld= *_i32(a,uint32(eU))
if lc^1920298867|(ld^6644594)!=0{r=y
goto i
}
goto d
en:eT=f+8
lZ=int64(*_u8(a,uint32(eT)))
l7= *_i64(a,uint32(f))
if lZ|(l7^8389765641417220450)==0{goto d
}
l8=int64(*_u8(a,uint32(eT)))
l9= *_i64(a,uint32(f))
if l8|(l9^7882834719072478573)==0{goto d
}
r=y
goto i
ei:k7= *_i32(a,uint32(f))
if k7==7106403{goto d
}
k8= *_i32(a,uint32(f))
if k8==6778217{goto d
}
k9= *_i32(a,uint32(f))
if k9==7496311{goto d
}
r=y
goto i
eh:eS=f+2
k3=int32(*_u8(a,uint32(eS)))
k4=int32(*_u16(a,uint32(f)))
if k3|(k4^29282)==0{goto d
}
k5=int32(*_u8(a,uint32(eS)))
k6=int32(*_u16(a,uint32(f)))
if k5|(k6^29288)==0{goto d
}
r=y
goto i
ek:kT= *_i32(a,uint32(f))
eQ=f+4
kU=int32(*_u16(a,uint32(eQ)))
if kT^1700949349|(kU^100)==0{goto d
}
kV= *_i32(a,uint32(f))
kW=int32(*_u16(a,uint32(eQ)))
if kV^1835102822|(kW^101)==0{goto d
}
kX= *_i32(a,uint32(f))
eR=f+4
kY=int32(*_u16(a,uint32(eR)))
if kX^1970302569|(kY^116)==0{goto d
}
kZ= *_i32(a,uint32(f))
k0=int32(*_u16(a,uint32(eR)))
if kZ^1634886000|(k0^109)==0{goto d
}
k1= *_i32(a,uint32(f))
k2=int32(*_u16(a,uint32(f+4)))
if k1^1667330676|(k2^107)==0{goto d
}
r=y
goto i
em:lY= *_i64(a,uint32(f))
if lY==28268948331128674{goto d
}
r=y
goto i
ej:eO=f+4
kL=int32(*_u8(a,uint32(eO)))
kM= *_i32(a,uint32(f))
if kL|(kM^1634038369)==0{goto d
}
kN=int32(*_u8(a,uint32(eO)))
kO= *_i32(a,uint32(f))
if kN|(kO^1702060386)==0{goto d
}
eP=f+4
kP=int32(*_u8(a,uint32(eP)))
kQ= *_i32(a,uint32(f))
if kP|(kQ^1802398060)==0{goto d
}
kR=int32(*_u8(a,uint32(eP)))
kS= *_i32(a,uint32(f))
if kR|(kS^1635018093)==0{goto d
}
r=y
goto i
Z:lv= *_i32(a,uint32(l2)+12)
cg=lv
goto bf
a7:eX=1
goto ba
a8:eV=0
goto a9
bb:a0=1
goto G
bc:a0=0
goto G
be:a0=0
goto G
bg:ch=l5+1
goto bh
bk:e8=0
e9= *_i32(a,uint32(l0)+4)
lC=Fn15539(m,e9,1,9843598)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
if lC<0{goto aO
}
if l5<=0{cj=e8
goto aP
}
fa=l5
eo:lE=Fn15539(m,e9,2,9718109)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
if lE<0{goto aO
}
fb=fa-1
if fb!=0{fa=fb
goto eo
}
cj=e8
aP:if cj<0{goto c
}
goto bl
aO:cj= -1
goto aP
bm:lJ=Fn15573(m,ck,fc)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
if lJ<0{goto c
}
lL=Fn15539(m,ck,1,9362624)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
if lL<0{goto c
}
goto ad
goto ad
}
func Fn4915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var fh,fi,fj,b,fk,fl,fm,v,fn,w,fo,fp,fq,fr,fs,ax int32
var ft,cx,K,fu,cy,fv,ay,fw,cz,fx,cA,cB,fy,az,fz,fA int32
var fB,cC,fC,fD,fE,fF,fG,aA,aB,aC,fH,aD,aE,aF,cD,fI int32
var cE,cF,cG,cH,cI,fJ,fK,fL,fM,aG,aH,aI,fN,aJ,aK,aL int32
var cJ,fO,cK,cL,cM,cN,fP,L,fQ,fR,fS,fT,aM,aN,aO,fU int32
var aP,aQ,aR,cO,fV,cP,cQ,cR,cS,cT,fW,fX,fY,fZ,f0,f1 int32
var aS,aT,aU,f2,aV,aW,aX,cU,f3,cV,cW,cX,cY,f4,cZ,f5 int32
var f6,f7,f8,f9,ga,aY,aZ,a0,gb,a1,a2,a3,c0,gc,c1,c2 int32
var c3,c4,gd,ge,gf,gg,a4,a5,a6,gh,a7,a8,a9,c5,gi,c6 int32
var c7,c8,c9,gj,x,gk,gl,gm,gn,gp,gq,gr,gs,ba,bb,bc int32
var gt,bd,be,bf,da,gu,db,dc,dd,de,gv,gw,gx,gy,gz,gA int32
var gB,bg,bh,bi,gC,bj,bk,bl,df,gD,dg,dh,di,dj,gE,bm int32
var gF,gG,dk,gH,gI,gJ,bn,bo,bp,gK,bq,br,bs,dl,gL,dm int32
var dn,do,dp,y,dq,N,z,dr,i,A,bt,gM,gN,bu,gO,O int32
var gP,gQ,bv,gR,bw,ds,gS,B,gT,C,gU,gV,gW,gX,gY,bx int32
var by,bz,gZ,bA,bB,bC,dt,g0,du,dv,dw,dx,bD,g1,g2,e int32
var g3,g4,g5,g6,g7,dy,g8,g9,ha,hb,dz,hc,hd,dA,he,hf int32
var hg,bE,dB,hh,hi,bF,hj,j,hk,hl,hm,hn,bG,P,ho,bH int32
var bI,D,dC,bJ,dD,dE,dF,bK,hp,dG,dH,dI,hq,k,hr,hs int32
var ht,hu,bL,hv,hw,hx,hy,hz,hA,hB,dJ,hC,hD,hE,hF,hG int32
var hH,hI,dK,hJ,hK,hL,hM,dL,hN,hO,E,hP,hQ,bM,hR,l int32
var hS,dM,hT,hU,hV,f,dN,hW,hX,dO,hY,bN,Q,hZ,bO,bP int32
var F,dP,bQ,dQ,dR,dS,bR,h0,dT,dU,dV,h1,n,bS,h2,bT int32
var h3,dW,h4,o,dX,h5,dY,h6,dZ,d0,d1,d2,h7,h8,h9,ia int32
var d3,ib,ic,d4,id,ie,d5,G,bU,R,ig,bV,bW,H,d6,bX int32
var d7,d8,d9,bY,ih,ea,eb,ec,ii,p,ij,ik,il,im,bZ,in int32
var io,ip,iq,ir,is,it,iu,iv,iw,ix,iy,ed,iz,iA,I,iB int32
var iC,b0,iD,q,iE,ee,iF,iG,iH,g,ef,b1,S,iI,b2,b3 int32
var J,eg,b4,eh,ei,ej,b5,iJ,ek,el,em,iK,r,b6,iL,b7 int32
var iM,en,iN,s,eo,iO,ep,iP,iQ,d,eq,b8,b9,ca,er,iR int32
var cb,cc,cd,ce,iS,es,t,iT,iU,iV,et,iW,iX,u,iY,cf int32
var iZ,i0,i1,i2,i3,i4,i5,i6,i7,cg,ch,ci,i8,cj,ck,cl int32
var eu,i9,ev,ew,ex,ey,c int32
var cm,ja,jb,T,ez,jc,U,eA,jd,eB,je,jf,V,eC,jg,W int64
var eD,jh,eE,ji,jj,X,eF,jk,Y,eG,jl,eH,jm,jn,Z,eI int64
var jo,aa,eJ,jp,eK,jq,jr,ab,eL,js,ac,eM,jt,eN,ju,jv int64
var ad,eO,jw,ae,eP,jx,eQ,jy,jz,af,eR,jA,ag,eS,jB,eT int64
var jC,jD,ah,eU,jE,ai,eV,jF,eW,jG,jH,aj,eX,jI,ak,eY int64
var jJ,eZ,jK,cn,al,am,jL,co,h,jM,jN,jO,an,e0,jP,ao int64
var e1,jQ,e2,jR,jS,e3,cp,e4,cq,ap,jT,e5,cr,e6,cs,aq int64
var jU,jV,e7,ct,e8,cu,ar,jW,e9,cv,fa,cw,as,jX,jY,at int64
var fb,jZ,au,fc,j0,fd,j1,j2,av,fe,j3,aw,ff,j4,fg,j5 int64
_,_,_=fr,f6,iZ
fh=m.G0
fi=m.G4
if fh-fi<65536{goto ac
}
fj=m.G0
b=fj-192
m.G0=b
fk=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
if fk!=1{goto ad
}
fl=int32(*_u8(a,uint32(l2)+8))
if fl==1{goto ae
}
cI= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=0
switch cI-2{case 0,2,3:goto af
case 1:goto ag
case 4:goto ah
default:}
ad:bD= *_i32(a,uint32(l1))
g1=int32(*_u8(a,uint32(bD)+8))
if g1==10{goto ai
}
e=bD
aj:g3=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
if g3!=0{goto O
}
g4=int32(*_u8(a,uint32(e)+8))
if uint32((g4-7)&255)<2{goto O
}
Fn11549(m,e)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
O:g6=int32(*_u8(a,uint32(e)+8))
switch g6-7{case 0:goto ak
case 1:goto al
default:}
dZ=65536
d0= *_i32(a,uint32(l0)+12)
if uint32(dZ)<=uint32(d0){goto am
}
d1=d0
an:d2=Fn13257(m,d1)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=d2
Fn13265(m,d2)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
ak:h9=int32(*_u8(a,uint32(l2)+8))
switch h9-4{case 0:goto ao
default:case 2:goto ap
}
ir=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if ir==1{goto aq
}
ar:it=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if it==1{goto as
}
iA=int32(*_u8(a,uint32(l2)+8))
if iA==6{goto at
}
b0=Fn13649(m,l2)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
if b0!=0{goto P
}
q= *(*int32)(unsafe.Add(a,_consts[9]))
if q==0{goto P
}
iE= *_i32(a,uint32(q))
ee=iE-1
*_i32(a,uint32(q))=ee
if ee==0{goto au
}
iG= *_i32(a,uint32(q)+4)
if iG&-1008!=0{goto Q
}
Fn13207(m,q)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
Q: *(*int32)(unsafe.Add(a,_consts[9]))=0
f:Fn13803(m,l3)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
d=0
c:eq=int32(*_u8(a,uint32(l3)+8))
if uint32(eq)<=6{goto av
}
if eq==10{goto s
}
*_i32(a,uint32(l3))=d
er=12
aw: *_i32(a,uint32(l3)+8)=er
s:iR=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(iR){goto t
}
cb= *_i32(a,uint32(l0)+uint32(_consts[10]))
if cb==0{goto t
}
jZ= *_i64(a,uint32(cb))
cc=cb
au=jZ
ax:if au!=1024{goto ay
}
cd= *_i32(a,uint32(cc)+8)
if cd==0{goto t
}
fc= *_i64(a,uint32(cd))
if fc!=0{cc=cd
au=fc
goto ax
}
az: *_i64(a,uint32(cc))=au-1
*_i32(a,uint32(l2)+8)=0
t:ce=l0+16
iS= *_i32(a,uint32(l0)+16)
es=ce+iS<<3
j0= *_i64(a,uint32(es))
fd=j0-1
*_i64(a,uint32(es))=fd
t=0
if fd!=0{c=t
goto b
}
j1= *_i64(a,uint32(ce))
*_i64(a,uint32(ce))=j1-1
iT=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
if iT!=1{c=t
goto b
}
iU=int32(*_u8(a,uint32(e)+8))
if iU!=8{c=t
goto b
}
iV= *_i32(a,uint32(e))
et= *_i32(a,uint32(iV)+16)
iW= *(*int32)(unsafe.Add(a,_consts[11]))
if et==iW{c=t
goto b
}
iX=Fn13251(m,et+48,8688165,8)
a=m.M
if iX==0{c=t
goto b
}
u=Fn11437(m)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
cf=0
*_u8(a,uint32(u)+28)=uint8(cf)
*_i64(a,uint32(u)+20)=8103494616394194783
*_i32(a,uint32(u)+16)=8
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
*_i32(a,uint32(b)+184)=262
*_i32(a,uint32(b)+176)=u
iZ=Fn12020(m,e,b+176,b+160,cf,cf)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
Fn13803(m,b+160)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
Fn13803(m,b+176)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
c=t
b:m.G0=b+192
return c
ac:base.Wasm_trap_unreachable()
for{}
aA:i3=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if i3==1{goto aB
}
aC:Fn13803(m,l2)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
Fn13803(m,l3)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
i7=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(i7){goto u
}
cg= *_i32(a,uint32(l0)+uint32(_consts[10]))
if cg==0{goto u
}
j2= *_i64(a,uint32(cg))
ch=cg
av=j2
aD:if av!=1024{goto aE
}
ci= *_i32(a,uint32(ch)+8)
if ci==0{goto u
}
fe= *_i64(a,uint32(ci))
if fe!=0{ch=ci
av=fe
goto aD
}
aF: *_i64(a,uint32(ch))=av-1
*_i32(a,uint32(l3)+8)=0
u:if l2==0{goto e
}
i8=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(i8){goto e
}
cj= *_i32(a,uint32(l0)+uint32(_consts[10]))
if cj==0{goto e
}
j3= *_i64(a,uint32(cj))
ck=cj
aw=j3
aG:if aw!=1024{goto aH
}
cl= *_i32(a,uint32(ck)+8)
if cl==0{goto e
}
ff= *_i64(a,uint32(cl))
if ff!=0{ck=cl
aw=ff
goto aG
}
aI: *_i64(a,uint32(ck))=aw-1
*_i32(a,uint32(l2)+8)=0
e:eu=l0+24
i9= *_i32(a,uint32(l0)+16)
ev=3
ew=8
ex=eu+i9<<(uint(ev)%32)-ew
j4= *_i64(a,uint32(ex))
*_i64(a,uint32(ex))=j4-1
ey=0
fg= *_i64(a,uint32(l0)+16)
j5= *_i64(a,uint32(eu+base.I32_wrap_i64(fg)<<(uint(ev)%32)-ew))
if 0<j5{c=ey
goto b
}
*_i64(a,uint32(l0)+16)=fg-1
c=ey
goto b
ae: *_i32(a,uint32(l0)+8)=0
fm=int32(*_u8(a,uint32(l3)+8))
switch fm-4{case 0:goto aJ
default:case 2:goto aK
case 3:goto aL
}
d:Fn13803(m,l2)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
Fn13803(m,l3)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
fG=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(fG){goto R
}
aA= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aA==0{goto R
}
jb= *_i64(a,uint32(aA))
aB=aA
T=jb
aM:if T!=1024{goto aN
}
aC= *_i32(a,uint32(aB)+8)
if aC==0{goto S
}
ez= *_i64(a,uint32(aC))
if ez!=0{aB=aC
T=ez
goto aM
}
aO: *_i64(a,uint32(aB))=T-1
*_i32(a,uint32(l3)+8)=0
S:if l2==0{goto g
}
R:fH=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(fH){goto g
}
aD= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aD==0{goto g
}
jc= *_i64(a,uint32(aD))
aE=aD
U=jc
aP:if U!=1024{goto aQ
}
aF= *_i32(a,uint32(aE)+8)
if aF==0{goto g
}
eA= *_i64(a,uint32(aF))
if eA!=0{aE=aF
U=eA
goto aP
}
aR: *_i64(a,uint32(aE))=U-1
*_i32(a,uint32(l2)+8)=0
g:cD=l0+24
fI= *_i32(a,uint32(l0)+16)
cE=3
cF=8
cG=cD+fI<<(uint(cE)%32)-cF
jd= *_i64(a,uint32(cG))
*_i64(a,uint32(cG))=jd-1
cH=0
eB= *_i64(a,uint32(l0)+16)
je= *_i64(a,uint32(cD+base.I32_wrap_i64(eB)<<(uint(cE)%32)-cF))
if 0<je{c=cH
goto b
}
*_i64(a,uint32(l0)+16)=eB-1
c=cH
goto b
aL:ax= *_i32(a,uint32(l1))
ft=int32(*_u8(a,uint32(ax)+8))
if ft!=8{goto d
}
cx= *_i32(a,uint32(ax))
K= *_i32(a,uint32(cx)+16)
if K==0{goto d
}
fu= *_i32(a,uint32(K)+272)
if fu==0{goto d
}
cy= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+184)=cy
fv= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(b)+180)=fv
ay= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+176)=ay
if cy&65280!=0{goto aS
}
cA=cx
cB=K
aT:fy= *_i32(a,uint32(K)+276)
az=0
Fn12023(m,fy,cA,cB,az,1,b+176,az,az)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
fA= *(*int32)(unsafe.Add(a,_consts[9]))
if fA!=0{goto aU
}
aV:Fn13803(m,b+176)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
goto d
aK:fq= *_i32(a,uint32(l3))
fr=Fn4916(m,l1,fq,1)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto d
aJ:cm= *_i64(a,uint32(l3))
if!(5<=uint64(cm-2)){*_u32(a,uint32(l0)+8)=uint32(cm)
goto d
}
if cm!=1{goto d
}
v= *_i32(a,uint32(l1))
fn=int32(*_u8(a,uint32(v)+8))
if fn==10{goto d
}
w=Fn11437(m)
a=m.M
fo=m.ExcPending
if fo==0{*_i64(a,uint32(w))=111669149697
ja= *_i64(a,uint32(v))
fp= *_i32(a,uint32(v)+8)
*_i32(a,uint32(w)+24)=0
*_i32(a,uint32(w)+16)=fp
*_i64(a,uint32(w)+8)=ja
*_i32(a,uint32(v)+8)=778
*_i32(a,uint32(v))=w
goto d
}
a:return 0
aS:fw= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=fw+1
cz= *_i32(a,uint32(ax))
fx= *_i32(a,uint32(cz)+16)
cA=cz
cB=fx
goto aT
aU:fB= *_i32(a,uint32(l1))
cC= *_i32(a,uint32(fB))
fC= *_i32(a,uint32(cC)+4)
*_i32(a,uint32(cC)+4)=fC|256
goto aV
aN:if T!=0{goto aO
}
goto S
aQ:if U!=0{goto aR
}
goto g
af:y= *_i32(a,uint32(l0)+uint32(_consts[12]))
dq=base.B2i32(y!=0)
cn= *_i64(a,uint32(l3))
al=cn-1
if cn<1026{goto aW
}
if y==0{goto aX
}
N=y
am=al
aY:jL= *_i64(a,uint32(N))
if jL!=1024{goto aZ
}
co=am-1024
z= *_i32(a,uint32(N)+8)
dr=base.B2i32(z!=0)
if am<2049{i=z
A=dr
h=co
goto v
}
if z!=0{N=z
am=co
goto aY
}
i=z
A=dr
h=co
v:if h<=0{goto B
}
if A==0{goto B
}
jM= *_i64(a,uint32(i))
if jM<h{goto B
}
bt=i+base.I32_wrap_i64(h)<<4
gM=int32(*_u8(a,uint32(bt)+8))
if gM==12{goto a0
}
bu=bt
a1:if bu!=0{O=bu
goto a2
}
B:if cn!=1{goto aA
}
gO= *_i32(a,uint32(l0))
O=gO
a2:if l1!=0{goto a3
}
a4:bv= *_i32(a,uint32(O))
gR= *_i32(a,uint32(O)+4)
bw= *_i32(a,uint32(l1))
ds= *_i32(a,uint32(O)+8)
*_i32(a,uint32(bw)+8)=ds
*_i32(a,uint32(bw)+4)=gR
*_i32(a,uint32(bw))=bv
if ds&65280!=0{goto a5
}
a6:if cI!=5{goto T
}
B= *_i32(a,uint32(l1))
gT=int32(*_u8(a,uint32(B)+8))
if gT==10{goto T
}
C=Fn11437(m)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
*_i64(a,uint32(C))=111669149697
jN= *_i64(a,uint32(B))
gV= *_i32(a,uint32(B)+8)
*_i32(a,uint32(C)+24)=0
*_i32(a,uint32(C)+16)=gV
*_i64(a,uint32(C)+8)=jN
*_i32(a,uint32(B)+8)=778
*_i32(a,uint32(B))=C
T:Fn13803(m,l2)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
Fn13803(m,l3)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
gY=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(gY){goto w
}
bx= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bx==0{goto w
}
jO= *_i64(a,uint32(bx))
by=bx
an=jO
a7:if an!=1024{goto a8
}
bz= *_i32(a,uint32(by)+8)
if bz==0{goto w
}
e0= *_i64(a,uint32(bz))
if e0!=0{by=bz
an=e0
goto a7
}
a9: *_i64(a,uint32(by))=an-1
*_i32(a,uint32(l3)+8)=0
w:if l2==0{goto h
}
gZ=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(gZ){goto h
}
bA= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bA==0{goto h
}
jP= *_i64(a,uint32(bA))
bB=bA
ao=jP
ba:if ao!=1024{goto bb
}
bC= *_i32(a,uint32(bB)+8)
if bC==0{goto h
}
e1= *_i64(a,uint32(bC))
if e1!=0{bB=bC
ao=e1
goto ba
}
bc: *_i64(a,uint32(bB))=ao-1
*_i32(a,uint32(l2)+8)=0
h:dt=l0+24
g0= *_i32(a,uint32(l0)+16)
du=3
dv=8
dw=dt+g0<<(uint(du)%32)-dv
jQ= *_i64(a,uint32(dw))
*_i64(a,uint32(dw))=jQ-1
dx=0
e2= *_i64(a,uint32(l0)+16)
jR= *_i64(a,uint32(dt+base.I32_wrap_i64(e2)<<(uint(du)%32)-dv))
if 0<jR{c=dx
goto b
}
*_i64(a,uint32(l0)+16)=e2-1
c=dx
goto b
ah:gd=int32(*_u8(a,uint32(l2)+8))
if gd!=6{goto bd
}
gj= *_i32(a,uint32(l2))
x=Fn4916(m,l1,gj,0)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if x!=0{goto be
}
bf:gm=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if gm==1{goto bg
}
bh:Fn13803(m,l2)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
Fn13803(m,l3)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if l3==0{goto i
}
gs=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(gs){goto i
}
ba= *_i32(a,uint32(l0)+uint32(_consts[10]))
if ba==0{goto i
}
jz= *_i64(a,uint32(ba))
bb=ba
af=jz
bi:if af!=1024{goto bj
}
bc= *_i32(a,uint32(bb)+8)
if bc==0{goto i
}
eR= *_i64(a,uint32(bc))
if eR!=0{bb=bc
af=eR
goto bi
}
bk: *_i64(a,uint32(bb))=af-1
*_i32(a,uint32(l3)+8)=0
i:gt=int32(*_u8(a,uint32(l2)+8))
if uint32(gt)<=6{goto bl
}
bm:da=l0+24
gu= *_i32(a,uint32(l0)+16)
db=3
dc=8
dd=da+gu<<(uint(db)%32)-dc
jB= *_i64(a,uint32(dd))
*_i64(a,uint32(dd))=jB-1
de=0
eT= *_i64(a,uint32(l0)+16)
jC= *_i64(a,uint32(da+base.I32_wrap_i64(eT)<<(uint(db)%32)-dc))
if 0<jC{c=de
goto b
}
*_i64(a,uint32(l0)+16)=eT-1
c=de
goto b
ag:fJ=int32(*_u8(a,uint32(l2)+8))
if fJ!=6{goto bn
}
fP= *_i32(a,uint32(l2))
L=Fn4916(m,l1,fP,0)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if L==0{goto bo
}
cT= *_i32(a,uint32(L)+308)
if cT==0{goto bp
}
f4= *_i32(a,uint32(l1))
cZ= *_i32(a,uint32(l3))
f5= *_i32(a,uint32(cZ)+16)
f6=m.T0[cT].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f4,L,cZ+20,f5+1,0)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
Fn13803(m,l2)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
Fn13803(m,l3)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ga=int32(*_u8(a,uint32(l3)+8))
if uint32(ga)<=6{goto bq
}
br:gb=int32(*_u8(a,uint32(l2)+8))
if uint32(gb)<=6{goto bs
}
bt:c0=l0+24
gc= *_i32(a,uint32(l0)+16)
c1=3
c2=8
c3=c0+gc<<(uint(c1)%32)-c2
jt= *_i64(a,uint32(c3))
*_i64(a,uint32(c3))=jt-1
c4=0
eN= *_i64(a,uint32(l0)+16)
ju= *_i64(a,uint32(c0+base.I32_wrap_i64(eN)<<(uint(c1)%32)-c2))
if 0<ju{c=c4
goto b
}
*_i64(a,uint32(l0)+16)=eN-1
c=c4
goto b
bn:Fn13803(m,l2)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
Fn13803(m,l3)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
if l3==0{goto j
}
fM=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(fM){goto j
}
aG= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aG==0{goto j
}
jf= *_i64(a,uint32(aG))
aH=aG
V=jf
bu:if V!=1024{goto bv
}
aI= *_i32(a,uint32(aH)+8)
if aI==0{goto j
}
eC= *_i64(a,uint32(aI))
if eC!=0{aH=aI
V=eC
goto bu
}
bw: *_i64(a,uint32(aH))=V-1
*_i32(a,uint32(l3)+8)=0
j:fN=int32(*_u8(a,uint32(l2)+8))
if uint32(fN)<=6{goto bx
}
by:cJ=l0+24
fO= *_i32(a,uint32(l0)+16)
cK=3
cL=8
cM=cJ+fO<<(uint(cK)%32)-cL
jh= *_i64(a,uint32(cM))
*_i64(a,uint32(cM))=jh-1
cN= -1
eE= *_i64(a,uint32(l0)+16)
ji= *_i64(a,uint32(cJ+base.I32_wrap_i64(eE)<<(uint(cK)%32)-cL))
if 0<ji{c=cN
goto b
}
*_i64(a,uint32(l0)+16)=eE-1
c=cN
goto b
bv:if V!=0{goto bw
}
goto j
bx:aJ= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aJ==0{goto C
}
jg= *_i64(a,uint32(aJ))
aK=aJ
W=jg
bz:if W!=1024{goto bA
}
aL= *_i32(a,uint32(aK)+8)
if aL==0{goto C
}
eD= *_i64(a,uint32(aL))
if eD!=0{aK=aL
W=eD
goto bz
}
bB: *_i64(a,uint32(aK))=W-1
*_i32(a,uint32(l2)+8)=0
C:goto by
bA:if W!=0{goto bB
}
goto C
bo:Fn13803(m,l2)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
Fn13803(m,l3)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if l3==0{goto k
}
fT=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(fT){goto k
}
aM= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aM==0{goto k
}
jj= *_i64(a,uint32(aM))
aN=aM
X=jj
bC:if X!=1024{goto bD
}
aO= *_i32(a,uint32(aN)+8)
if aO==0{goto k
}
eF= *_i64(a,uint32(aO))
if eF!=0{aN=aO
X=eF
goto bC
}
bE: *_i64(a,uint32(aN))=X-1
*_i32(a,uint32(l3)+8)=0
k:fU=int32(*_u8(a,uint32(l2)+8))
if uint32(fU)<=6{goto bF
}
bG:cO=l0+24
fV= *_i32(a,uint32(l0)+16)
cP=3
cQ=8
cR=cO+fV<<(uint(cP)%32)-cQ
jl= *_i64(a,uint32(cR))
*_i64(a,uint32(cR))=jl-1
cS=0
eH= *_i64(a,uint32(l0)+16)
jm= *_i64(a,uint32(cO+base.I32_wrap_i64(eH)<<(uint(cP)%32)-cQ))
if 0<jm{c=cS
goto b
}
*_i64(a,uint32(l0)+16)=eH-1
c=cS
goto b
bD:if X!=0{goto bE
}
goto k
bF:aP= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aP==0{goto D
}
jk= *_i64(a,uint32(aP))
aQ=aP
Y=jk
bH:if Y!=1024{goto bI
}
aR= *_i32(a,uint32(aQ)+8)
if aR==0{goto D
}
eG= *_i64(a,uint32(aR))
if eG!=0{aQ=aR
Y=eG
goto bH
}
bJ: *_i64(a,uint32(aQ))=Y-1
*_i32(a,uint32(l2)+8)=0
D:goto bG
bI:if Y!=0{goto bJ
}
goto D
bp:fW=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if fW==1{goto bK
}
bL:Fn13803(m,l2)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
Fn13803(m,l3)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if l3==0{goto l
}
f1=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(f1){goto l
}
aS= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aS==0{goto l
}
jn= *_i64(a,uint32(aS))
aT=aS
Z=jn
bM:if Z!=1024{goto bN
}
aU= *_i32(a,uint32(aT)+8)
if aU==0{goto l
}
eI= *_i64(a,uint32(aU))
if eI!=0{aT=aU
Z=eI
goto bM
}
bO: *_i64(a,uint32(aT))=Z-1
*_i32(a,uint32(l3)+8)=0
l:f2=int32(*_u8(a,uint32(l2)+8))
if uint32(f2)<=6{goto bP
}
bQ:cU=l0+24
f3= *_i32(a,uint32(l0)+16)
cV=3
cW=8
cX=cU+f3<<(uint(cV)%32)-cW
jp= *_i64(a,uint32(cX))
*_i64(a,uint32(cX))=jp-1
cY=0
eK= *_i64(a,uint32(l0)+16)
jq= *_i64(a,uint32(cU+base.I32_wrap_i64(eK)<<(uint(cV)%32)-cW))
if 0<jq{c=cY
goto b
}
*_i64(a,uint32(l0)+16)=eK-1
c=cY
goto b
bK:fX= *_i32(a,uint32(L)+4)
*_i32(a,uint32(b)+96)=8778492
*_i32(a,uint32(b)+100)=fX+20
Fn13870(m,2,8653164,b+96)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
goto bL
bN:if Z!=0{goto bO
}
goto l
bP:aV= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aV==0{goto E
}
jo= *_i64(a,uint32(aV))
aW=aV
aa=jo
bR:if aa!=1024{goto bS
}
aX= *_i32(a,uint32(aW)+8)
if aX==0{goto E
}
eJ= *_i64(a,uint32(aX))
if eJ!=0{aW=aX
aa=eJ
goto bR
}
bT: *_i64(a,uint32(aW))=aa-1
*_i32(a,uint32(l2)+8)=0
E:goto bQ
bS:if aa!=0{goto bT
}
goto E
bq:aY= *_i32(a,uint32(l0)+uint32(_consts[10]))
if aY==0{goto F
}
jr= *_i64(a,uint32(aY))
aZ=aY
ab=jr
bU:if ab!=1024{goto bV
}
a0= *_i32(a,uint32(aZ)+8)
if a0==0{goto F
}
eL= *_i64(a,uint32(a0))
if eL!=0{aZ=a0
ab=eL
goto bU
}
bW: *_i64(a,uint32(aZ))=ab-1
*_i32(a,uint32(l3)+8)=0
F:goto br
bV:if ab!=0{goto bW
}
goto F
bs:a1= *_i32(a,uint32(l0)+uint32(_consts[10]))
if a1==0{goto G
}
js= *_i64(a,uint32(a1))
a2=a1
ac=js
bX:if ac!=1024{goto bY
}
a3= *_i32(a,uint32(a2)+8)
if a3==0{goto G
}
eM= *_i64(a,uint32(a3))
if eM!=0{a2=a3
ac=eM
goto bX
}
bZ: *_i64(a,uint32(a2))=ac-1
*_i32(a,uint32(l2)+8)=0
G:goto bt
bY:if ac!=0{goto bZ
}
goto G
bd:Fn13803(m,l2)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
Fn13803(m,l3)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if l3==0{goto m
}
gg=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(gg){goto m
}
a4= *_i32(a,uint32(l0)+uint32(_consts[10]))
if a4==0{goto m
}
jv= *_i64(a,uint32(a4))
a5=a4
ad=jv
b0:if ad!=1024{goto b1
}
a6= *_i32(a,uint32(a5)+8)
if a6==0{goto m
}
eO= *_i64(a,uint32(a6))
if eO!=0{a5=a6
ad=eO
goto b0
}
b2: *_i64(a,uint32(a5))=ad-1
*_i32(a,uint32(l3)+8)=0
m:gh=int32(*_u8(a,uint32(l2)+8))
if uint32(gh)<=6{goto b3
}
b4:c5=l0+24
gi= *_i32(a,uint32(l0)+16)
c6=3
c7=8
c8=c5+gi<<(uint(c6)%32)-c7
jx= *_i64(a,uint32(c8))
*_i64(a,uint32(c8))=jx-1
c9= -1
eQ= *_i64(a,uint32(l0)+16)
jy= *_i64(a,uint32(c5+base.I32_wrap_i64(eQ)<<(uint(c6)%32)-c7))
if 0<jy{c=c9
goto b
}
*_i64(a,uint32(l0)+16)=eQ-1
c=c9
goto b
b1:if ad!=0{goto b2
}
goto m
b3:a7= *_i32(a,uint32(l0)+uint32(_consts[10]))
if a7==0{goto H
}
jw= *_i64(a,uint32(a7))
a8=a7
ae=jw
b5:if ae!=1024{goto b6
}
a9= *_i32(a,uint32(a8)+8)
if a9==0{goto H
}
eP= *_i64(a,uint32(a9))
if eP!=0{a8=a9
ae=eP
goto b5
}
b7: *_i64(a,uint32(a8))=ae-1
*_i32(a,uint32(l2)+8)=0
H:goto b4
b6:if ae!=0{goto b7
}
goto H
b8:gv=int32(*_u8(a,uint32(x)+19))
if gv&16==0{goto b9
}
gE= *_i32(a,uint32(l3))
bm=Fn11958(m,x,gE)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
gG= *_i32(a,uint32(bm))
*_i32(a,uint32(bm))=gG+1
dk= *_i32(a,uint32(l1))
*_i32(a,uint32(dk)+8)=776
*_i32(a,uint32(dk))=bm
Fn13803(m,l2)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
Fn13803(m,l3)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
gJ=int32(*_u8(a,uint32(l3)+8))
if uint32(gJ)<=6{goto ca
}
cb:gK=int32(*_u8(a,uint32(l2)+8))
if uint32(gK)<=6{goto cc
}
cd:dl=l0+24
gL= *_i32(a,uint32(l0)+16)
dm=3
dn=8
do=dl+gL<<(uint(dm)%32)-dn
jJ= *_i64(a,uint32(do))
*_i64(a,uint32(do))=jJ-1
dp=0
eZ= *_i64(a,uint32(l0)+16)
jK= *_i64(a,uint32(dl+base.I32_wrap_i64(eZ)<<(uint(dm)%32)-dn))
if 0<jK{c=dp
goto b
}
*_i64(a,uint32(l0)+16)=eZ-1
c=dp
goto b
be:gl= *(*int32)(unsafe.Add(a,_consts[11]))
if x!=gl{goto b8
}
goto bf
bg:gn= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+112)=8778492
*_i32(a,uint32(b)+116)=gn+20
Fn13870(m,2,9075883,b+112)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
goto bh
bj:if af!=0{goto bk
}
goto i
bl:bd= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bd==0{goto I
}
jA= *_i64(a,uint32(bd))
be=bd
ag=jA
ce:if ag!=1024{goto cf
}
bf= *_i32(a,uint32(be)+8)
if bf==0{goto I
}
eS= *_i64(a,uint32(bf))
if eS!=0{be=bf
ag=eS
goto ce
}
cg: *_i64(a,uint32(be))=ag-1
*_i32(a,uint32(l2)+8)=0
I:goto bm
cf:if ag!=0{goto cg
}
goto I
b9:gw=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if gw==1{goto ch
}
ci:Fn13803(m,l2)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
Fn13803(m,l3)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
if l3==0{goto n
}
gB=int32(*_u8(a,uint32(l3)+8))
if 6<uint32(gB){goto n
}
bg= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bg==0{goto n
}
jD= *_i64(a,uint32(bg))
bh=bg
ah=jD
cj:if ah!=1024{goto ck
}
bi= *_i32(a,uint32(bh)+8)
if bi==0{goto n
}
eU= *_i64(a,uint32(bi))
if eU!=0{bh=bi
ah=eU
goto cj
}
cl: *_i64(a,uint32(bh))=ah-1
*_i32(a,uint32(l3)+8)=0
n:gC=int32(*_u8(a,uint32(l2)+8))
if uint32(gC)<=6{goto cm
}
cn:df=l0+24
gD= *_i32(a,uint32(l0)+16)
dg=3
dh=8
di=df+gD<<(uint(dg)%32)-dh
jF= *_i64(a,uint32(di))
*_i64(a,uint32(di))=jF-1
dj=0
eW= *_i64(a,uint32(l0)+16)
jG= *_i64(a,uint32(df+base.I32_wrap_i64(eW)<<(uint(dg)%32)-dh))
if 0<jG{c=dj
goto b
}
*_i64(a,uint32(l0)+16)=eW-1
c=dj
goto b
ch:gx= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b)+128)=8778492
*_i32(a,uint32(b)+132)=gx+20
Fn13870(m,2,8771479,b+128)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
goto ci
ck:if ah!=0{goto cl
}
goto n
cm:bj= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bj==0{goto J
}
jE= *_i64(a,uint32(bj))
bk=bj
ai=jE
co:if ai!=1024{goto cp
}
bl= *_i32(a,uint32(bk)+8)
if bl==0{goto J
}
eV= *_i64(a,uint32(bl))
if eV!=0{bk=bl
ai=eV
goto co
}
cq: *_i64(a,uint32(bk))=ai-1
*_i32(a,uint32(l2)+8)=0
J:goto cn
cp:if ai!=0{goto cq
}
goto J
ca:bn= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bn==0{goto K
}
jH= *_i64(a,uint32(bn))
bo=bn
aj=jH
cr:if aj!=1024{goto cs
}
bp= *_i32(a,uint32(bo)+8)
if bp==0{goto K
}
eX= *_i64(a,uint32(bp))
if eX!=0{bo=bp
aj=eX
goto cr
}
ct: *_i64(a,uint32(bo))=aj-1
*_i32(a,uint32(l3)+8)=0
K:goto cb
cs:if aj!=0{goto ct
}
goto K
cc:bq= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bq==0{goto L
}
jI= *_i64(a,uint32(bq))
br=bq
ak=jI
cu:if ak!=1024{goto cv
}
bs= *_i32(a,uint32(br)+8)
if bs==0{goto L
}
eY= *_i64(a,uint32(bs))
if eY!=0{br=bs
ak=eY
goto cu
}
cw: *_i64(a,uint32(br))=ak-1
*_i32(a,uint32(l2)+8)=0
L:goto cd
cv:if ak!=0{goto cw
}
goto L
aW:i=y
A=dq
h=al
goto v
aX:i=y
A=dq
h=al
goto v
aZ:i=N
A=1
h=am
goto v
a0:gN= *_i32(a,uint32(bt))
bu=gN
goto a1
a3:gP= *_i32(a,uint32(l1))
Fn13803(m,gP)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
goto a4
a5:gS= *_i32(a,uint32(bv))
*_i32(a,uint32(bv))=gS+1
goto a6
a8:if an!=0{goto a9
}
goto w
bb:if ao!=0{goto bc
}
goto h
ai:g2= *_i32(a,uint32(bD))
e=g2+8
goto aj
al:g7=int32(*_u8(a,uint32(l2)+8))
switch g7-4{case 0:goto cx
default:case 2:goto cy
}
hz=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if hz==1{goto cz
}
cA:hB=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if hB==1{goto cB
}
hO=int32(*_u8(a,uint32(l2)+8))
if hO==6{goto cC
}
bM=Fn13649(m,l2)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
if bM!=0{goto U
}
l= *(*int32)(unsafe.Add(a,_consts[9]))
if l==0{goto U
}
hS= *_i32(a,uint32(l))
dM=hS-1
*_i32(a,uint32(l))=dM
if dM==0{goto cD
}
hU= *_i32(a,uint32(l)+4)
if hU&-1008!=0{goto V
}
Fn13207(m,l)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
V: *(*int32)(unsafe.Add(a,_consts[9]))=0
goto f
cy:hg= *(*int32)(unsafe.Add(a,_consts[11]))
bE= *_i32(a,uint32(e))
dB= *_i32(a,uint32(bE)+16)
hh= *_i32(a,uint32(bE)+20)
hi= *_i32(a,uint32(hh)+56)
bF=m.T0[hi].(func(*base.Module,int32)int32)(m,bE)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
j= *_i32(a,uint32(l2))
if dB!=hg{goto cE
}
bG=int32(*_i8(a,uint32(j)+20))
if 57<bG{goto x
}
P= *_i32(a,uint32(j)+16)
if bG<=47{goto cF
}
cG:bH=j+20
bI=b+176
D=0
dC=int32(*_u8(a,uint32(bH)))
bJ=base.B2i32(dC==45)
dD=bH+bJ
e3=int64(*_i8(a,uint32(dD)))
if base.B2i32(1<uint32(P))&base.B2i32(e3==48)!=0{k=D
goto o
}
if 19<P-bJ{k=D
goto o
}
cp=e3-48
*_i64(a,uint32(bI))=cp
if dC==45{goto cH
}
dE=1
cI:if P!=dE{goto cJ
}
ap=cp
cK:hq=int32(*_u8(a,uint32(bH)))
if hq==45{goto cL
}
if ap<0{k=D
goto o
}
cM:k=1
o:if k==0{goto x
}
jT= *_i64(a,uint32(b)+176)
hr=Fn13303(m,bF,jT,l3)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
bL=hr
cN:if bL!=0{goto W
}
Fn13803(m,l3)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
hw=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if hw!=1{goto W
}
*_i32(a,uint32(b)+80)=8778492
Fn13870(m,2,8857912,b+80)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
W:Fn13803(m,l2)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
d=bL
goto c
cx:dy= *_i32(a,uint32(e))
g8= *_i32(a,uint32(dy)+20)
g9= *_i32(a,uint32(g8)+56)
ha=m.T0[g9].(func(*base.Module,int32)int32)(m,dy)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
jS= *_i64(a,uint32(l2))
dz=Fn13303(m,ha,jS,l3)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if dz!=0{d=dz
goto c
}
Fn13803(m,l3)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
dA=0
he=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if he!=1{d=dA
goto c
}
*_i32(a,uint32(b)+64)=8778492
Fn13870(m,2,8857912,b- -64)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
d=dA
goto c
cE:hk=Fn4917(m,dB,bF,j,l3)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
Fn13803(m,l2)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
Fn13803(m,l3)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
d=hk
goto c
x:ht=Fn13286(m,bF,j,l3)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
bL=ht
goto cN
cF:if bG!=45{goto x
}
ho=int32(*_u8(a,uint32(j)+21))
if uint32((ho-58)&255)<246{goto x
}
goto cG
cH:dE=2
goto cI
cJ:dF=bJ^ -1+P
e4=cp
bK=dD+1
cO:hp=int32(*_u8(a,uint32(bK)))
dG=hp-48
if 9<uint32(dG&255){k=D
goto o
}
cq=e4*10+base.I64_extend_i32_u(dG)&255
*_i64(a,uint32(bI))=cq
dH=1
dI=dF-dH
if dI!=0{dF=dI
e4=cq
bK=bK+dH
goto cO
}
ap=cq
goto cK
cL:if ap-1<0{k=D
goto o
}
*_i64(a,uint32(bI))=0-ap
goto cM
cz: *_i32(a,uint32(b)+48)=8778492
Fn13870(m,2,8917094,b+48)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
goto cA
cB:dJ= *_i32(a,uint32(e))
hC= *_i32(a,uint32(dJ)+20)
hD= *_i32(a,uint32(hC)+56)
hE=m.T0[hD].(func(*base.Module,int32)int32)(m,dJ)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
hG=Fn13301(m,hE,l2)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
if hG==0{goto cP
}
cQ:dK= *_i32(a,uint32(e))
hJ= *_i32(a,uint32(dK)+20)
hK= *_i32(a,uint32(hJ)+56)
hL=m.T0[hK].(func(*base.Module,int32)int32)(m,dK)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
dL=Fn13301(m,hL,l3)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
if dL!=0{d=dL
goto c
}
goto f
cP:Fn13803(m,l2)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
goto cQ
M:dN= *_i32(a,uint32(e))
hW= *_i32(a,uint32(dN)+20)
hX= *_i32(a,uint32(hW)+56)
dO=m.T0[hX].(func(*base.Module,int32)int32)(m,dN)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
bN=int32(*_i8(a,uint32(f)+20))
if 57<bN{goto y
}
Q= *_i32(a,uint32(f)+16)
if bN<=47{goto cR
}
cS:bO=f+20
bP=b+176
F=0
dP=int32(*_u8(a,uint32(bO)))
bQ=base.B2i32(dP==45)
dQ=bO+bQ
e5=int64(*_i8(a,uint32(dQ)))
if base.B2i32(1<uint32(Q))&base.B2i32(e5==48)!=0{n=F
goto p
}
if 19<Q-bQ{n=F
goto p
}
cr=e5-48
*_i64(a,uint32(bP))=cr
if dP==45{goto cT
}
dR=1
cU:if Q!=dR{goto cV
}
aq=cr
cW:h1=int32(*_u8(a,uint32(bO)))
if h1==45{goto cX
}
if aq<0{n=F
goto p
}
cY:n=1
p:if n==0{goto y
}
jU= *_i64(a,uint32(b)+176)
bS=Fn13303(m,dO,jU,l3)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
if bS==0{dW=bS
goto X
}
o=bS
Y:dX= *_i32(a,uint32(f)+4)
if dX&64!=0{d=o
goto c
}
h5= *_i32(a,uint32(f))
dY=h5-1
*_i32(a,uint32(f))=dY
if dY!=0{d=o
goto c
}
if dX&128!=0{goto cZ
}
Fn11415(m,f)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
d=o
goto c
cC:E= *_i32(a,uint32(l2))
hP=int32(*_u8(a,uint32(E)+4))
if hP&64!=0{f=E
goto M
}
hQ= *_i32(a,uint32(E))
*_i32(a,uint32(E))=hQ+1
f=E
goto M
U:if bM==0{goto f
}
f=bM
goto M
cD:Fn13596(m,l)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
goto V
X:Fn13803(m,l3)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
o=dW
goto Y
y:bT=Fn13286(m,dO,f,l3)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
if bT!=0{o=bT
goto Y
}
dW=bT
goto X
cR:if bN!=45{goto y
}
hZ=int32(*_u8(a,uint32(f)+21))
if uint32((hZ-58)&255)<246{goto y
}
goto cS
cT:dR=2
goto cU
cV:dS=bQ^ -1+Q
e6=cr
bR=dQ+1
c0:h0=int32(*_u8(a,uint32(bR)))
dT=h0-48
if 9<uint32(dT&255){n=F
goto p
}
cs=e6*10+base.I64_extend_i32_u(dT)&255
*_i64(a,uint32(bP))=cs
dU=1
dV=dS-dU
if dV!=0{dS=dV
e6=cs
bR=bR+dU
goto c0
}
aq=cs
goto cW
cX:if aq-1<0{n=F
goto p
}
*_i64(a,uint32(bP))=0-aq
goto cY
cZ:Fn38023(m,f)
a=m.M
d=o
goto c
am:d1=dZ
goto an
ap:d5= *_i32(a,uint32(e))
G= *_i32(a,uint32(l2))
bU=int32(*_i8(a,uint32(G)+20))
if 57<bU{goto z
}
R= *_i32(a,uint32(G)+16)
if bU<=47{goto c1
}
c2:bV=G+20
bW=b+176
H=0
d6=int32(*_u8(a,uint32(bV)))
bX=base.B2i32(d6==45)
d7=bV+bX
e7=int64(*_i8(a,uint32(d7)))
if base.B2i32(1<uint32(R))&base.B2i32(e7==48)!=0{p=H
goto q
}
if 19<R-bX{p=H
goto q
}
ct=e7-48
*_i64(a,uint32(bW))=ct
if d6==45{goto c3
}
d8=1
c4:if R!=d8{goto c5
}
ar=ct
c6:ii=int32(*_u8(a,uint32(bV)))
if ii==45{goto c7
}
if ar<0{p=H
goto q
}
c8:p=1
q:if p==0{goto z
}
jW= *_i64(a,uint32(b)+176)
ij=Fn13303(m,d5,jW,l3)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
bZ=ij
c9:if bZ!=0{goto Z
}
Fn13803(m,l3)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
io=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if io!=1{goto Z
}
*_i32(a,uint32(b)+32)=8778492
Fn13870(m,2,8857912,b+32)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
Z:Fn13803(m,l2)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
d=bZ
goto c
ao:ia= *_i32(a,uint32(e))
jV= *_i64(a,uint32(l2))
d3=Fn13303(m,ia,jV,l3)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
if d3!=0{d=d3
goto c
}
Fn13803(m,l3)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
d4=0
id=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if id!=1{d=d4
goto c
}
*_i32(a,uint32(b)+16)=8778492
Fn13870(m,2,8857912,b+16)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
d=d4
goto c
z:il=Fn13286(m,d5,G,l3)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
bZ=il
goto c9
c1:if bU!=45{goto z
}
ig=int32(*_u8(a,uint32(G)+21))
if uint32((ig-58)&255)<246{goto z
}
goto c2
c3:d8=2
goto c4
c5:d9=bX^ -1+R
e8=ct
bY=d7+1
da:ih=int32(*_u8(a,uint32(bY)))
ea=ih-48
if 9<uint32(ea&255){p=H
goto q
}
cu=e8*10+base.I64_extend_i32_u(ea)&255
*_i64(a,uint32(bW))=cu
eb=1
ec=d9-eb
if ec!=0{d9=ec
e8=cu
bY=bY+eb
goto da
}
ar=cu
goto c6
c7:if ar-1<0{p=H
goto q
}
*_i64(a,uint32(bW))=0-ar
goto c8
aq: *_i32(a,uint32(b))=8778492
Fn13870(m,2,8917094,b)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
goto ar
as:iu= *_i32(a,uint32(e))
iv=Fn13301(m,iu,l2)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
if iv==0{goto db
}
dc:iy= *_i32(a,uint32(e))
ed=Fn13301(m,iy,l3)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
if ed==0{goto f
}
d=ed
goto c
db:Fn13803(m,l2)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
goto dc
N:ef= *_i32(a,uint32(e))
b1=int32(*_i8(a,uint32(g)+20))
if 57<b1{goto A
}
S= *_i32(a,uint32(g)+16)
if b1<=47{goto dd
}
de:b2=g+20
b3=b+176
J=0
eg=int32(*_u8(a,uint32(b2)))
b4=base.B2i32(eg==45)
eh=b2+b4
e9=int64(*_i8(a,uint32(eh)))
if base.B2i32(1<uint32(S))&base.B2i32(e9==48)!=0{r=J
goto r
}
if 19<S-b4{r=J
goto r
}
cv=e9-48
*_i64(a,uint32(b3))=cv
if eg==45{goto df
}
ei=1
dg:if S!=ei{goto dh
}
as=cv
di:iK=int32(*_u8(a,uint32(b2)))
if iK==45{goto dj
}
if as<0{r=J
goto r
}
dk:r=1
r:if r==0{goto A
}
jX= *_i64(a,uint32(b)+176)
b6=Fn13303(m,ef,jX,l3)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
if b6==0{en=b6
goto aa
}
s=b6
ab:eo= *_i32(a,uint32(g)+4)
if eo&64!=0{d=s
goto c
}
iO= *_i32(a,uint32(g))
ep=iO-1
*_i32(a,uint32(g))=ep
if ep!=0{d=s
goto c
}
if eo&128!=0{goto dl
}
Fn11415(m,g)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
d=s
goto c
at:I= *_i32(a,uint32(l2))
iB=int32(*_u8(a,uint32(I)+4))
if iB&64!=0{g=I
goto N
}
iC= *_i32(a,uint32(I))
*_i32(a,uint32(I))=iC+1
g=I
goto N
P:if b0==0{goto f
}
g=b0
goto N
au:Fn13596(m,q)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
goto Q
aa:Fn13803(m,l3)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
s=en
goto ab
A:b7=Fn13286(m,ef,g,l3)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
if b7!=0{s=b7
goto ab
}
en=b7
goto aa
dd:if b1!=45{goto A
}
iI=int32(*_u8(a,uint32(g)+21))
if uint32((iI-58)&255)<246{goto A
}
goto de
df:ei=2
goto dg
dh:ej=b4^ -1+S
fa=cv
b5=eh+1
dm:iJ=int32(*_u8(a,uint32(b5)))
ek=iJ-48
if 9<uint32(ek&255){r=J
goto r
}
cw=fa*10+base.I64_extend_i32_u(ek)&255
*_i64(a,uint32(b3))=cw
el=1
em=ej-el
if em!=0{ej=em
fa=cw
b5=b5+el
goto dm
}
as=cw
goto di
dj:if as-1<0{r=J
goto r
}
*_i64(a,uint32(b3))=0-as
goto dk
dl:Fn38023(m,g)
a=m.M
d=s
goto c
av:b8= *_i32(a,uint32(l0)+uint32(_consts[10]))
if b8==0{goto s
}
jY= *_i64(a,uint32(b8))
b9=b8
at=jY
dn:if at!=1024{goto do
}
ca= *_i32(a,uint32(b9)+8)
if ca==0{goto s
}
fb= *_i64(a,uint32(ca))
if fb!=0{b9=ca
at=fb
goto dn
}
dp: *_i64(a,uint32(b9))=at-1
er=0
goto aw
do:if at!=0{goto dp
}
goto s
ay:if au!=0{goto az
}
goto t
aB: *_i64(a,uint32(b)+152)=al
*_i32(a,uint32(b)+144)=8778492
Fn13870(m,2,9016309,b+144)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
goto aC
aE:if av!=0{goto aF
}
goto u
aH:if aw!=0{goto aI
}
goto e
goto e
}
func Fn5194(m*base.Module,l0 int32){a:=m.M
var dF,a6,dG,a7,dH,aa,dI,dJ,x,dK,dL,dM,dN,a8,dO,a9 int32
var dP,dQ,ba,dR,ab,dS,dT,dU,bb,dV,l,dW,dX,dY,dZ,d0 int32
var d1,bc,d2,bd,d3,d4,be,d5,ac,d6,d7,d8,bf,d9,b,bg int32
var bh,ea,bi,eb,bj,bk,T,bl,ec,bm,ed,n,ee,y,bn,ef int32
var ad,z,eg,eh,ei,ej,ek,bo,el,bp,em,en,bq,eo,ae,ep int32
var eq,er,br,es,et,eu,bs,bt,ev,bu,ew,bv,bw,af,bx,ex int32
var ey,by,ez,eA,bz,eB,ag,bA,ah,bB,bC,eC,bD,eD,eE,eF int32
var ai,bE,c,bF,bG,eG,bH,eH,bI,bJ,U,bK,eI,bL,eJ,o int32
var eK,p,bM,eL,aj,A,eM,eN,eO,eP,eQ,bN,eR,bO,eS,eT int32
var bP,eU,ak,eV,eW,eX,bQ,eY,f,bR,eZ,bS,bT,e0,e1,e2 int32
var e3,e4,bU,al,bV,e5,am,bW,bX,bY,e6,bZ,b0,e7,b1,e8 int32
var e9,fa,an,fb,fc,fd,b2,fe,b3,ff,fg,b4,b5,d,b6,b7 int32
var fh,b8,fi,b9,ca,V,cb,fj,cc,fk,q,fl,B,cd,fm,ao int32
var C,g,fn,fo,fp,fq,fr,ce,fs,cf,ft,fu,cg,fv,ap,fw int32
var fx,fy,ch,fz,fA,aq,fB,D,fC,fD,fE,fF,ci,fG,cj,fH int32
var fI,ck,fJ,ar,fK,fL,fM,cl,fN,fO,fP,as,fQ,fR,fS,cm int32
var fT,cn,fU,at,co,fV,cp,fW,fX,cq,cr,fY,cs,ct,fZ,cu int32
var f0,f1,cv,f2,cw,f3,f4,cx,f5,f6,cy,f7,f8,au,f9,ga int32
var gb,cz,gc,gd,av,ge,gf,gg,cA,gh,cB,gi,gj,gk,gl,cC int32
var aw,r,cD,gm,E,gn,gp,gq,gr,ax,gs,cE,gt,gu,cF,gv int32
var gw,cG,ay,gx,gy,gz,gA,az,gB,F,gC,G,gD,gE,gF,gG int32
var aA,gH,cH,gI,gJ,cI,gK,gL,cJ,aB,gM,gN,gO,gP,aC,gQ int32
var s,cK,cL,gR,gS,gT,cM,aD,t,cN,gU,H,gV,gW,gX,gY int32
var aE,gZ,cO,g0,g1,cP,g2,g3,cQ,aF,g4,g5,g6,g7,aG,g8 int32
var I,g9,J,ha,hb,hc,hd,aH,he,cR,hf,hg,cS,hh,hi,cT int32
var aI,hj,hk,hl,hm,aJ,hn,e,cU,cV,ho,cW,cX,W,h,cY int32
var u,hp,hq,hr,hs,aK,ht,cZ,hu,hv,c0,hw,hx,c1,aL,hy int32
var hz,hA,hB,aM,hC,j,hD,hE,v,hF,hG,hH,hI,aN,hJ,c2 int32
var hK,hL,c3,hM,hN,c4,aO,hO,hP,hQ,hR,aP,hS,k,hT,hU int32
var w,hV,hW,hX,hY,aQ,hZ,c5,h0,h1,c6,h2,h3,c7,aR,h4 int32
var h5,h6,h7,aS,h8,i,h9,c8,c9,da,ia,db,ib,aT,dc,dd int32
var X,de,df,aU,dg,Y,K,ic,id,ie,ig,aV,ih,dh,ii,ij int32
var di,ik,il,dj,aW,im,in,io,ip,aX,iq,L,N,ir,is,O int32
var it,iu,iv,iw,aY,ix,dk,iy,iz,dl,iA,iB,dm,aZ,iC,iD int32
var iE,iF,a0,iG,P,dn,do,iH,a1,dp,Z,dq,Q,iI,iJ,iK int32
var iL,a2,iM,dr,iN,iO,ds,iP,iQ,iR,dt,a3,iS,iT,iU,iV int32
var a4,iW,R,du,dv,dw,dx,S,dy,dz,iX,dA,a5,dB,iY,dC int32
var dD,dE int32
dF=int32(*_u8(a,uint32(l0)))
if dF!=2{goto c
}
a6=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if a6==0{goto J
}
dG= *_i32(a,uint32(a6))
a7=dG
K:if a7!=0{goto c
}
Fn5226(m,l0,l0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[13]))
dI= *_i32(a,uint32(aa)+320)
*_i32(a,uint32(aa)+320)=dI+376
dJ=int32(*_u8(a,uint32(l0)+18))
if dJ&64!=0{goto b
}
x= *_i32(a,uint32(l0)+4)
dK=int32(*_u8(a,uint32(aa)+296))
if dK==1{goto L
}
a9= *(*int32)(unsafe.Add(a,_consts[14]))
dP= *_i32(a,uint32(a9)+152)
if uint32(dP)<=uint32(x){goto M
}
N:ba=Fn5233(m,x)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
ab= *_i32(a,uint32(l0)+4)
if ba!=ab{goto O
}
dS= *_i32(a,uint32(ab)+16)
dT=Fn5218(m,ab,dS+21)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bb= *(*int32)(unsafe.Add(a,_consts[13]))
dV= *_i32(a,uint32(bb)+320)
*_i32(a,uint32(bb)+320)=dT+dV
l:l= *_i32(a,uint32(l0)+8)
if l==0{goto b
}
dW=int32(*_u8(a,uint32(l0)+16))
if dW&8!=0{goto b
}
dX= *(*int32)(unsafe.Add(a,_consts[13]))
dY=int32(*_u8(a,uint32(dX)+296))
if dY==1{goto P
}
bd= *(*int32)(unsafe.Add(a,_consts[14]))
d3= *_i32(a,uint32(bd)+152)
if uint32(d3)<=uint32(l){goto Q
}
R:be=Fn5233(m,l)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
ac= *_i32(a,uint32(l0)+8)
if be!=ac{goto S
}
d6= *_i32(a,uint32(ac)+16)
d7=Fn5218(m,ac,d6+21)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[13]))
d9= *_i32(a,uint32(bf)+320)
*_i32(a,uint32(bf)+320)=d7+d9
b:b= *_i32(a,uint32(l0)+68)
bg= *_i32(a,uint32(l0)+56)
if bg&8!=0{n=b
goto e
}
if b==0{goto T
}
if bg&4!=0{goto U
}
bj= *_i32(a,uint32(l0)+60)
if uint32(b)<9{goto y
}
bk=0-bj
if uint32(int32(uint32(bk)>>2))<=uint32(b){goto y
}
T=bk
V:if uint32(b)<uint32(int32(uint32(T)>>2)){T=int32(uint32(T)>>1)
goto V
}
bl= *(*int32)(unsafe.Add(a,_consts[13]))
ec= *_i32(a,uint32(bl)+320)
*_i32(a,uint32(bl)+320)=ec+(T<<2+b<<5+4)&-8
n=b
e:if n!=0{goto W
}
X:ev= *_i32(a,uint32(l0)+32)
if ev==0{goto z
}
bu= *(*int32)(unsafe.Add(a,_consts[13]))
ew= *_i32(a,uint32(bu)+320)
bv= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(bu)+320)=ew+bv<<4
if bv<=0{goto z
}
bw=0
af=bw
bx=bw
Y:ex= *_i32(a,uint32(l0)+32)
Fn5196(m,ex+af)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
by=bx+1
ez= *_i32(a,uint32(l0)+24)
if by<ez{af=af+16
bx=by
goto Y
}
z:eA= *_i32(a,uint32(l0)+36)
if eA==0{goto A
}
bz= *(*int32)(unsafe.Add(a,_consts[13]))
eB= *_i32(a,uint32(bz)+320)
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(bz)+320)=eB+ag<<4
if ag==0{goto A
}
bA=0
ah=bA
bB=ag
bC=bA
Z:eC= *_i32(a,uint32(l0)+36)
bD=eC+ah
eD=int32(*_u8(a,uint32(bD+8)))
if eD!=12{goto aa
}
ai=bB
ab:bE=bC+1
if uint32(bE)<uint32(ai){ah=ah+16
bB=ai
bC=bE
goto Z
}
A:c= *_i32(a,uint32(l0)+180)
bF= *_i32(a,uint32(l0)+168)
if bF&8!=0{o=c
goto f
}
if c==0{goto ac
}
if bF&4!=0{goto ad
}
bI= *_i32(a,uint32(l0)+172)
if uint32(c)<9{goto B
}
bJ=0-bI
if uint32(int32(uint32(bJ)>>2))<=uint32(c){goto B
}
U=bJ
ae:if uint32(c)<uint32(int32(uint32(U)>>2)){U=int32(uint32(U)>>1)
goto ae
}
bK= *(*int32)(unsafe.Add(a,_consts[13]))
eI= *_i32(a,uint32(bK)+320)
*_i32(a,uint32(bK)+320)=eI+(U<<2+c<<5+4)&-8
o=c
f:if o!=0{goto af
}
ag:d= *_i32(a,uint32(l0)+124)
b6= *_i32(a,uint32(l0)+112)
if b6&8!=0{q=d
goto g
}
if d==0{goto ah
}
if b6&4!=0{goto ai
}
b9= *_i32(a,uint32(l0)+116)
if uint32(d)<9{goto C
}
ca=0-b9
if uint32(int32(uint32(ca)>>2))<=uint32(d){goto C
}
V=ca
aj:if uint32(d)<uint32(int32(uint32(V)>>2)){V=int32(uint32(V)>>1)
goto aj
}
cb= *(*int32)(unsafe.Add(a,_consts[13]))
fj= *_i32(a,uint32(cb)+320)
*_i32(a,uint32(cb)+320)=fj+(V<<2+d<<5+4)&-8
q=d
g:if q!=0{goto ak
}
al:fZ= *_i32(a,uint32(l0)+224)
if fZ!=0{goto am
}
an:cv= *_i32(a,uint32(l0)+312)
if cv==0{goto D
}
f2=int32(*_u8(a,uint32(l0)+16))
if f2&8==0{goto D
}
cw= *(*int32)(unsafe.Add(a,_consts[13]))
f3= *_i32(a,uint32(cw)+320)
*_i32(a,uint32(cw)+320)=f3+(cv<<2+4)&-8
D:f4= *_i32(a,uint32(l0)+284)
if f4!=0{goto ao
}
ap:f6= *_i32(a,uint32(l0)+288)
if f6!=0{goto aq
}
ar:f8=int32(*_u8(a,uint32(l0)+18))
if f8&64!=0{goto c
}
au= *_i32(a,uint32(l0)+360)
if au!=0{goto as
}
at:gd=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if gd!=1{goto E
}
av= *_i32(a,uint32(l0)+356)
if av==0{goto E
}
ge= *_i32(a,uint32(av)+16)
gf=Fn5218(m,av,ge+21)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
cA= *(*int32)(unsafe.Add(a,_consts[13]))
gh= *_i32(a,uint32(cA)+320)
*_i32(a,uint32(cA)+320)=gf+gh
E:cB= *_i32(a,uint32(l0)+344)
if cB!=0{goto au
}
av:gj= *_i32(a,uint32(l0)+312)
if gj==0{goto F
}
gk=int32(*_u8(a,uint32(l0)+16))
if gk&8!=0{goto F
}
gl= *(*int32)(unsafe.Add(a,_consts[13]))
cC=0
aw=gl
r=cC
cD=cC
aw:gm= *_i32(a,uint32(l0)+328)
E= *_i32(a,uint32(gm+r))
gn=int32(*_u8(a,uint32(aw)+296))
if gn==1{goto ax
}
cE= *(*int32)(unsafe.Add(a,_consts[14]))
gt= *_i32(a,uint32(cE)+152)
if uint32(gt)<=uint32(E){goto ay
}
az:cF=Fn5233(m,E)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
gw= *_i32(a,uint32(l0)+328)
cG=gw+r
ay= *_i32(a,uint32(cG))
if cF!=ay{goto aA
}
gy= *_i32(a,uint32(ay)+16)
gz=Fn5218(m,ay,gy+21)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[13]))
gB= *_i32(a,uint32(az)+320)
*_i32(a,uint32(az)+320)=gz+gB
F=az
m:gC= *_i32(a,uint32(l0)+328)
G= *_i32(a,uint32(gC+r+4))
gD=int32(*_u8(a,uint32(F)+296))
if gD==1{goto aB
}
cH= *(*int32)(unsafe.Add(a,_consts[14]))
gI= *_i32(a,uint32(cH)+152)
if uint32(gI)<=uint32(G){goto aC
}
aD:cI=Fn5233(m,G)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
gL= *_i32(a,uint32(l0)+328)
cJ=gL+r+4
aB= *_i32(a,uint32(cJ))
if cI!=aB{goto aE
}
gN= *_i32(a,uint32(aB)+16)
gO=Fn5218(m,aB,gN+21)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[13]))
gQ= *_i32(a,uint32(aC)+320)
*_i32(a,uint32(aC)+320)=gO+gQ
s=aC
n:cK=cD+1
cL= *_i32(a,uint32(l0)+312)
if uint32(cK)<uint32(cL){aw=s
r=r+8
cD=cK
goto aw
}
gR= *_i32(a,uint32(s)+320)
*_i32(a,uint32(s)+320)=gR+cL<<3
F:gS= *_i32(a,uint32(l0)+316)
if gS==0{goto c
}
gT= *(*int32)(unsafe.Add(a,_consts[13]))
cM=0
aD=gT
t=cM
cN=cM
aF:gU= *_i32(a,uint32(l0)+332)
H= *_i32(a,uint32(gU+t))
gV=int32(*_u8(a,uint32(aD)+296))
if gV==1{goto aG
}
cO= *(*int32)(unsafe.Add(a,_consts[14]))
g0= *_i32(a,uint32(cO)+152)
if uint32(g0)<=uint32(H){goto aH
}
aI:cP=Fn5233(m,H)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
g3= *_i32(a,uint32(l0)+332)
cQ=g3+t
aF= *_i32(a,uint32(cQ))
if cP!=aF{goto aJ
}
g5= *_i32(a,uint32(aF)+16)
g6=Fn5218(m,aF,g5+21)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[13]))
g8= *_i32(a,uint32(aG)+320)
*_i32(a,uint32(aG)+320)=g6+g8
I=aG
o:g9= *_i32(a,uint32(l0)+332)
J= *_i32(a,uint32(g9+t+4))
ha=int32(*_u8(a,uint32(I)+296))
if ha==1{goto aK
}
cR= *(*int32)(unsafe.Add(a,_consts[14]))
hf= *_i32(a,uint32(cR)+152)
if uint32(hf)<=uint32(J){goto aL
}
aM:cS=Fn5233(m,J)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
hi= *_i32(a,uint32(l0)+332)
cT=hi+t+4
aI= *_i32(a,uint32(cT))
if cS!=aI{goto aN
}
hk= *_i32(a,uint32(aI)+16)
hl=Fn5218(m,aI,hk+21)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
aJ= *(*int32)(unsafe.Add(a,_consts[13]))
hn= *_i32(a,uint32(aJ)+320)
*_i32(a,uint32(aJ)+320)=hl+hn
e=aJ
p:cU=cN+1
cV= *_i32(a,uint32(l0)+316)
if uint32(cU)<uint32(cV){aD=e
t=t+8
cN=cU
goto aF
}
ho= *_i32(a,uint32(e)+320)
*_i32(a,uint32(e)+320)=ho+cV<<3
cW= *_i32(a,uint32(l0)+336)
if cW!=0{goto aO
}
X=e
aP:de= *_i32(a,uint32(l0)+340)
if de==0{goto c
}
df= *_i32(a,uint32(de))
if df!=0{goto aQ
}
iY= *_i32(a,uint32(X)+320)
dC=X
dD=iY
dE=8
aR: *_i32(a,uint32(dC)+320)=dE+dD
c:return
J:a7=0
goto K
a:return
L:dL= *_i32(a,uint32(x)+16)
dM=Fn5218(m,x,dL+21)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
a8= *(*int32)(unsafe.Add(a,_consts[13]))
dO= *_i32(a,uint32(a8)+320)
*_i32(a,uint32(a8)+320)=dM+dO
goto l
M:dQ= *_i32(a,uint32(a9)+156)
if uint32(x)<uint32(dQ){goto l
}
goto N
O: *_i32(a,uint32(l0)+4)=ba
goto l
P:dZ= *_i32(a,uint32(l)+16)
d0=Fn5218(m,l,dZ+21)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[13]))
d2= *_i32(a,uint32(bc)+320)
*_i32(a,uint32(bc)+320)=d0+d2
goto b
Q:d4= *_i32(a,uint32(bd)+156)
if uint32(l)<uint32(d4){goto b
}
goto R
S: *_i32(a,uint32(l0)+8)=be
goto b
T:n=0
goto e
U:bh= *(*int32)(unsafe.Add(a,_consts[13]))
ea= *_i32(a,uint32(bh)+320)
bi=4
eb= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(bh)+320)=ea+(b<<(uint(bi)%32)|bi-eb<<2)&-8
n=b
goto e
y:bm= *(*int32)(unsafe.Add(a,_consts[13]))
ed= *_i32(a,uint32(bm)+320)
*_i32(a,uint32(bm)+320)=ed+(b<<5|4-bj<<2)&-8
n=b
goto e
W:ee= *_i32(a,uint32(l0)+64)
y=ee
bn=n<<5
aS:ef=int32(*_u8(a,uint32(y+8)))
if ef!=0{goto aT
}
aU:bs=32
bt=bn-bs
if bt!=0{y=y+bs
bn=bt
goto aS
}
goto X
aT:ad=y+24
z= *_i32(a,uint32(ad))
eg= *(*int32)(unsafe.Add(a,_consts[13]))
eh=int32(*_u8(a,uint32(eg)+296))
if eh==1{goto aV
}
bp= *(*int32)(unsafe.Add(a,_consts[14]))
em= *_i32(a,uint32(bp)+152)
if uint32(em)<=uint32(z){goto aW
}
aX:bq=Fn5233(m,z)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ae= *_i32(a,uint32(ad))
if bq!=ae{goto aY
}
ep= *_i32(a,uint32(ae)+16)
eq=Fn5218(m,ae,ep+21)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
br= *(*int32)(unsafe.Add(a,_consts[13]))
es= *_i32(a,uint32(br)+320)
*_i32(a,uint32(br)+320)=eq+es
q:et= *_i32(a,uint32(y))
Fn5195(m,et)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto aU
aV:ei= *_i32(a,uint32(z)+16)
ej=Fn5218(m,z,ei+21)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
bo= *(*int32)(unsafe.Add(a,_consts[13]))
el= *_i32(a,uint32(bo)+320)
*_i32(a,uint32(bo)+320)=ej+el
goto q
aW:en= *_i32(a,uint32(bp)+156)
if uint32(z)<uint32(en){goto q
}
goto aX
aY: *_i32(a,uint32(ad))=bq
goto q
aa:Fn5196(m,bD)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
eF= *_i32(a,uint32(l0)+28)
ai=eF
goto ab
ac:o=0
goto f
ad:bG= *(*int32)(unsafe.Add(a,_consts[13]))
eG= *_i32(a,uint32(bG)+320)
bH=4
eH= *_i32(a,uint32(l0)+172)
*_i32(a,uint32(bG)+320)=eG+(c<<(uint(bH)%32)|bH-eH<<2)&-8
o=c
goto f
B:bL= *(*int32)(unsafe.Add(a,_consts[13]))
eJ= *_i32(a,uint32(bL)+320)
*_i32(a,uint32(bL)+320)=eJ+(c<<5|4-bI<<2)&-8
o=c
goto f
af:eK= *_i32(a,uint32(l0)+176)
p=eK
bM=o<<5
aZ:eL=int32(*_u8(a,uint32(p+8)))
if eL==0{goto d
}
aj=p+24
A= *_i32(a,uint32(aj))
eM= *(*int32)(unsafe.Add(a,_consts[13]))
eN=int32(*_u8(a,uint32(eM)+296))
if eN==1{goto a0
}
bO= *(*int32)(unsafe.Add(a,_consts[14]))
eS= *_i32(a,uint32(bO)+152)
if uint32(eS)<=uint32(A){goto a1
}
a2:bP=Fn5233(m,A)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
ak= *_i32(a,uint32(aj))
if bP!=ak{goto a3
}
eV= *_i32(a,uint32(ak)+16)
eW=Fn5218(m,ak,eV+21)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[13]))
eY= *_i32(a,uint32(bQ)+320)
*_i32(a,uint32(bQ)+320)=eW+eY
r:f= *_i32(a,uint32(p))
bR=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(f),int64(61)))
a=m.M
if bR==0{goto a4
}
eZ= *_i32(a,uint32(bR))
bS=eZ
a5:if bS!=0{goto d
}
bT= *_i32(a,uint32(f)+24)
e0=int32(*_u8(a,uint32(bT)+16))
if e0&128!=0{goto a6
}
a7:e2=int32(*_u8(a,uint32(bT)))
if e2==1{goto d
}
e3= *(*int32)(unsafe.Add(a,_consts[13]))
e4=int32(*_u8(a,uint32(e3)+296))
if e4==0{goto a8
}
a9:Fn5226(m,f,f)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
b1= *(*int32)(unsafe.Add(a,_consts[13]))
e8= *_i32(a,uint32(b1)+320)
*_i32(a,uint32(b1)+320)=e8+40
Fn5196(m,f)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
fa=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if fa!=1{goto G
}
an= *_i32(a,uint32(f)+16)
if an==0{goto G
}
fb= *_i32(a,uint32(an)+16)
fc=Fn5218(m,an,fb+21)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
b2= *(*int32)(unsafe.Add(a,_consts[13]))
fe= *_i32(a,uint32(b2)+320)
*_i32(a,uint32(b2)+320)=fc+fe
G:b3= *_i32(a,uint32(f)+20)
if b3!=0{goto ba
}
bb:Fn5198(m,f+28)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
d:b4=32
b5=bM-b4
if b5!=0{p=p+b4
bM=b5
goto aZ
}
goto ag
a0:eO= *_i32(a,uint32(A)+16)
eP=Fn5218(m,A,eO+21)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
bN= *(*int32)(unsafe.Add(a,_consts[13]))
eR= *_i32(a,uint32(bN)+320)
*_i32(a,uint32(bN)+320)=eP+eR
goto r
a1:eT= *_i32(a,uint32(bO)+156)
if uint32(A)<uint32(eT){goto r
}
goto a2
a3: *_i32(a,uint32(aj))=bP
goto r
a4:bS=0
goto a5
a6:e1=int32(*_u8(a,uint32(f)+12))
if e1&8==0{goto d
}
goto a7
a8:bU= *_i32(a,uint32(p))
al= *(*int32)(unsafe.Add(a,_consts[16]))
if al==0{goto s
}
bV= *_i32(a,uint32(al)+4)
if bV<=0{goto s
}
e5= *_i32(a,uint32(al))
am=e5
bW=bV
bc:bX= *_i32(a,uint32(am))
bY= *_i32(a,uint32(bX)+12)
if uint32(bU)<uint32(bY){goto H
}
e6= *_i32(a,uint32(bX)+4)
if uint32(bY+e6)<=uint32(bU){goto H
}
b0=1
bd:if b0!=0{goto d
}
goto a9
s:b0=0
goto bd
H:bZ=bW-1
if bZ!=0{am=am+4
bW=bZ
goto bc
}
goto s
ba:Fn5197(m,b3)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
goto bb
ah:q=0
goto g
ai:b7= *(*int32)(unsafe.Add(a,_consts[13]))
fh= *_i32(a,uint32(b7)+320)
b8=4
fi= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(b7)+320)=fh+(d<<(uint(b8)%32)|b8-fi<<2)&-8
q=d
goto g
C:cc= *(*int32)(unsafe.Add(a,_consts[13]))
fk= *_i32(a,uint32(cc)+320)
*_i32(a,uint32(cc)+320)=fk+(d<<5|4-b9<<2)&-8
q=d
goto g
ak:fl= *_i32(a,uint32(l0)+120)
B=fl
cd=q<<5
be:fm=int32(*_u8(a,uint32(B+8)))
if fm==0{goto h
}
ao=B+24
C= *_i32(a,uint32(ao))
g= *_i32(a,uint32(B))
fn= *(*int32)(unsafe.Add(a,_consts[13]))
fo=int32(*_u8(a,uint32(fn)+296))
if fo==1{goto bf
}
cf= *(*int32)(unsafe.Add(a,_consts[14]))
ft= *_i32(a,uint32(cf)+152)
if uint32(ft)<=uint32(C){goto bg
}
bh:cg=Fn5233(m,C)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
ap= *_i32(a,uint32(ao))
if cg!=ap{goto bi
}
fw= *_i32(a,uint32(ap)+16)
fx=Fn5218(m,ap,fw+21)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
ch= *(*int32)(unsafe.Add(a,_consts[13]))
fz= *_i32(a,uint32(ch)+320)
*_i32(a,uint32(ch)+320)=fx+fz
t:fA= *_i32(a,uint32(g)+20)
if fA!=l0{goto h
}
aq= *(*int32)(unsafe.Add(a,_consts[13]))
fB= *_i32(a,uint32(aq)+320)
*_i32(a,uint32(aq)+320)=fB+40
D= *_i32(a,uint32(g)+8)
fC=int32(*_u8(a,uint32(aq)+296))
if fC==1{goto bj
}
cj= *(*int32)(unsafe.Add(a,_consts[14]))
fH= *_i32(a,uint32(cj)+152)
if uint32(fH)<=uint32(D){goto bk
}
bl:ck=Fn5233(m,D)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
ar= *_i32(a,uint32(g)+8)
if ck!=ar{goto bm
}
fK= *_i32(a,uint32(ar)+16)
fL=Fn5218(m,ar,fK+21)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
cl= *(*int32)(unsafe.Add(a,_consts[13]))
fN= *_i32(a,uint32(cl)+320)
*_i32(a,uint32(cl)+320)=fL+fN
u:Fn5198(m,g+24)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if fP!=1{goto I
}
as= *_i32(a,uint32(g)+12)
if as==0{goto I
}
fQ= *_i32(a,uint32(as)+16)
fR=Fn5218(m,as,fQ+21)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
cm= *(*int32)(unsafe.Add(a,_consts[13]))
fT= *_i32(a,uint32(cm)+320)
*_i32(a,uint32(cm)+320)=fR+fT
I:cn= *_i32(a,uint32(g)+16)
if cn!=0{goto bn
}
bo:at= *_i32(a,uint32(g)+36)
if at==0{goto h
}
co= *(*int32)(unsafe.Add(a,_consts[13]))
fV= *_i32(a,uint32(co)+320)
*_i32(a,uint32(co)+320)=fV+8
cp= *_i32(a,uint32(at))
if cp!=0{goto bp
}
cq=at
bq:cr= *_i32(a,uint32(cq)+4)
if cr==0{goto h
}
Fn5195(m,cr)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
h:cs=32
ct=cd-cs
if ct!=0{B=B+cs
cd=ct
goto be
}
goto al
bf:fp= *_i32(a,uint32(C)+16)
fq=Fn5218(m,C,fp+21)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[13]))
fs= *_i32(a,uint32(ce)+320)
*_i32(a,uint32(ce)+320)=fq+fs
goto t
bg:fu= *_i32(a,uint32(cf)+156)
if uint32(C)<uint32(fu){goto t
}
goto bh
bi: *_i32(a,uint32(ao))=cg
goto t
bj:fD= *_i32(a,uint32(D)+16)
fE=Fn5218(m,D,fD+21)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
ci= *(*int32)(unsafe.Add(a,_consts[13]))
fG= *_i32(a,uint32(ci)+320)
*_i32(a,uint32(ci)+320)=fE+fG
goto u
bk:fI= *_i32(a,uint32(cj)+156)
if uint32(D)<uint32(fI){goto u
}
goto bl
bm: *_i32(a,uint32(g)+8)=ck
goto u
bn:Fn5197(m,cn)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto bo
bp:Fn5195(m,cp)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fX= *_i32(a,uint32(g)+36)
cq=fX
goto bq
am:cu= *(*int32)(unsafe.Add(a,_consts[13]))
f0= *_i32(a,uint32(cu)+320)
f1= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(cu)+320)=f0+(f1<<2+4)&-8
goto an
ao:cx= *(*int32)(unsafe.Add(a,_consts[13]))
f5= *_i32(a,uint32(cx)+320)
*_i32(a,uint32(cx)+320)=f5+24
goto ap
aq:cy= *(*int32)(unsafe.Add(a,_consts[13]))
f7= *_i32(a,uint32(cy)+320)
*_i32(a,uint32(cy)+320)=f7+16
goto ar
as:f9= *_i32(a,uint32(au)+16)
ga=Fn5218(m,au,f9+21)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
cz= *(*int32)(unsafe.Add(a,_consts[13]))
gc= *_i32(a,uint32(cz)+320)
*_i32(a,uint32(cz)+320)=ga+gc
goto at
au:Fn5197(m,cB)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
goto av
ax:gp= *_i32(a,uint32(E)+16)
gq=Fn5218(m,E,gp+21)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
ax= *(*int32)(unsafe.Add(a,_consts[13]))
gs= *_i32(a,uint32(ax)+320)
*_i32(a,uint32(ax)+320)=gq+gs
F=ax
goto m
ay:gu= *_i32(a,uint32(cE)+156)
if uint32(E)<uint32(gu){F=aw
goto m
}
goto az
aA: *_i32(a,uint32(cG))=cF
gx= *(*int32)(unsafe.Add(a,_consts[13]))
F=gx
goto m
aB:gE= *_i32(a,uint32(G)+16)
gF=Fn5218(m,G,gE+21)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[13]))
gH= *_i32(a,uint32(aA)+320)
*_i32(a,uint32(aA)+320)=gF+gH
s=aA
goto n
aC:gJ= *_i32(a,uint32(cH)+156)
if uint32(G)<uint32(gJ){s=F
goto n
}
goto aD
aE: *_i32(a,uint32(cJ))=cI
gM= *(*int32)(unsafe.Add(a,_consts[13]))
s=gM
goto n
aG:gW= *_i32(a,uint32(H)+16)
gX=Fn5218(m,H,gW+21)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[13]))
gZ= *_i32(a,uint32(aE)+320)
*_i32(a,uint32(aE)+320)=gX+gZ
I=aE
goto o
aH:g1= *_i32(a,uint32(cO)+156)
if uint32(H)<uint32(g1){I=aD
goto o
}
goto aI
aJ: *_i32(a,uint32(cQ))=cP
g4= *(*int32)(unsafe.Add(a,_consts[13]))
I=g4
goto o
aK:hb= *_i32(a,uint32(J)+16)
hc=Fn5218(m,J,hb+21)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[13]))
he= *_i32(a,uint32(aH)+320)
*_i32(a,uint32(aH)+320)=hc+he
e=aH
goto p
aL:hg= *_i32(a,uint32(cR)+156)
if uint32(J)<uint32(hg){e=I
goto p
}
goto aM
aN: *_i32(a,uint32(cT))=cS
hj= *(*int32)(unsafe.Add(a,_consts[13]))
e=hj
goto p
aO:cX= *_i32(a,uint32(cW))
if cX!=0{goto br
}
ib= *_i32(a,uint32(e)+320)
aT=e
dc=ib
dd=8
bs: *_i32(a,uint32(aT)+320)=dd+dc
X=aT
goto aP
br:W=e
h=0
cY=cX
bt:u= *_i32(a,uint32(cY))
if u==0{j=W
goto i
}
hp=int32(*_u8(a,uint32(W)+296))
if hp==1{goto bu
}
cZ= *(*int32)(unsafe.Add(a,_consts[14]))
hu= *_i32(a,uint32(cZ)+152)
if uint32(hu)<=uint32(u){goto bv
}
bw:c0=Fn5233(m,u)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
hx= *_i32(a,uint32(l0)+336)
c1= *_i32(a,uint32(hx+h))
aL= *_i32(a,uint32(c1))
if c0!=aL{goto bx
}
hz= *_i32(a,uint32(aL)+16)
hA=Fn5218(m,aL,hz+21)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
hC= *_i32(a,uint32(aM)+320)
*_i32(a,uint32(aM)+320)=hA+hC
j=aM
i:hD= *_i32(a,uint32(l0)+336)
hE= *_i32(a,uint32(hD+h))
v= *_i32(a,uint32(hE)+4)
if v==0{k=j
goto j
}
hF=int32(*_u8(a,uint32(j)+296))
if hF==1{goto by
}
c2= *(*int32)(unsafe.Add(a,_consts[14]))
hK= *_i32(a,uint32(c2)+152)
if uint32(hK)<=uint32(v){goto bz
}
bA:c3=Fn5233(m,v)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
hN= *_i32(a,uint32(l0)+336)
c4= *_i32(a,uint32(hN+h))
aO= *_i32(a,uint32(c4)+4)
if c3!=aO{goto bB
}
hP= *_i32(a,uint32(aO)+16)
hQ=Fn5218(m,aO,hP+21)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[13]))
hS= *_i32(a,uint32(aP)+320)
*_i32(a,uint32(aP)+320)=hQ+hS
k=aP
j:hT= *_i32(a,uint32(l0)+336)
hU= *_i32(a,uint32(hT+h))
w= *_i32(a,uint32(hU)+8)
if w==0{i=k
goto k
}
hV=int32(*_u8(a,uint32(k)+296))
if hV==1{goto bC
}
c5= *(*int32)(unsafe.Add(a,_consts[14]))
h0= *_i32(a,uint32(c5)+152)
if uint32(h0)<=uint32(w){goto bD
}
bE:c6=Fn5233(m,w)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
h3= *_i32(a,uint32(l0)+336)
c7= *_i32(a,uint32(h3+h))
aR= *_i32(a,uint32(c7)+8)
if c6!=aR{goto bF
}
h5= *_i32(a,uint32(aR)+16)
h6=Fn5218(m,aR,h5+21)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[13]))
h8= *_i32(a,uint32(aS)+320)
*_i32(a,uint32(aS)+320)=h6+h8
i=aS
k:h9= *_i32(a,uint32(i)+320)
c8=h9+16
*_i32(a,uint32(i)+320)=c8
c9=4
da=h+c9
ia= *_i32(a,uint32(l0)+336)
db= *_i32(a,uint32(ia+h+c9))
if db!=0{W=i
h=da
cY=db
goto bt
}
aT=i
dc=c8
dd=da&-8+8
goto bs
bu:hq= *_i32(a,uint32(u)+16)
hr=Fn5218(m,u,hq+21)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[13]))
ht= *_i32(a,uint32(aK)+320)
*_i32(a,uint32(aK)+320)=hr+ht
j=aK
goto i
bv:hv= *_i32(a,uint32(cZ)+156)
if uint32(u)<uint32(hv){j=W
goto i
}
goto bw
bx: *_i32(a,uint32(c1))=c0
hy= *(*int32)(unsafe.Add(a,_consts[13]))
j=hy
goto i
by:hG= *_i32(a,uint32(v)+16)
hH=Fn5218(m,v,hG+21)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
aN= *(*int32)(unsafe.Add(a,_consts[13]))
hJ= *_i32(a,uint32(aN)+320)
*_i32(a,uint32(aN)+320)=hH+hJ
k=aN
goto j
bz:hL= *_i32(a,uint32(c2)+156)
if uint32(v)<uint32(hL){k=j
goto j
}
goto bA
bB: *_i32(a,uint32(c4)+4)=c3
hO= *(*int32)(unsafe.Add(a,_consts[13]))
k=hO
goto j
bC:hW= *_i32(a,uint32(w)+16)
hX=Fn5218(m,w,hW+21)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[13]))
hZ= *_i32(a,uint32(aQ)+320)
*_i32(a,uint32(aQ)+320)=hX+hZ
i=aQ
goto k
bD:h1= *_i32(a,uint32(c5)+156)
if uint32(w)<uint32(h1){i=k
goto k
}
goto bE
bF: *_i32(a,uint32(c7)+8)=c6
h4= *(*int32)(unsafe.Add(a,_consts[13]))
i=h4
goto k
aQ:aU=X
dg=df
Y=0
bG:K= *_i32(a,uint32(dg))
ic=int32(*_u8(a,uint32(aU)+296))
if ic==1{goto bH
}
dh= *(*int32)(unsafe.Add(a,_consts[14]))
ii= *_i32(a,uint32(dh)+152)
if uint32(ii)<=uint32(K){goto bI
}
bJ:di=Fn5233(m,K)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
il= *_i32(a,uint32(l0)+340)
dj= *_i32(a,uint32(il+Y<<2))
aW= *_i32(a,uint32(dj))
if di!=aW{goto bK
}
in= *_i32(a,uint32(aW)+16)
io=Fn5218(m,aW,in+21)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
aX= *(*int32)(unsafe.Add(a,_consts[13]))
iq= *_i32(a,uint32(aX)+320)
*_i32(a,uint32(aX)+320)=io+iq
L=aX
v:N=Y<<2
ir= *_i32(a,uint32(l0)+340)
is= *_i32(a,uint32(N+ir))
O= *_i32(a,uint32(is)+4)
it=int32(*_u8(a,uint32(L)+296))
if it==1{goto bL
}
dk= *(*int32)(unsafe.Add(a,_consts[14]))
iy= *_i32(a,uint32(dk)+152)
if uint32(iy)<=uint32(O){goto bM
}
bN:dl=Fn5233(m,O)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
iB= *_i32(a,uint32(l0)+340)
dm= *_i32(a,uint32(iB+N))
aZ= *_i32(a,uint32(dm)+4)
if dl!=aZ{goto bO
}
iD= *_i32(a,uint32(aZ)+16)
iE=Fn5218(m,aZ,iD+21)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[13]))
iG= *_i32(a,uint32(a0)+320)
*_i32(a,uint32(a0)+320)=iE+iG
P=a0
w:dn= *_i32(a,uint32(l0)+340)
do= *_i32(a,uint32(dn+N))
iH= *_i32(a,uint32(do)+8)
if iH!=0{goto bP
}
S=P
dy=dn
dz=16
bQ:iX= *_i32(a,uint32(S)+320)
dA=dz+iX
*_i32(a,uint32(S)+320)=dA
a5=Y+1
dB= *_i32(a,uint32(dy+a5<<2))
if dB!=0{aU=S
dg=dB
Y=a5
goto bG
}
dC=S
dD=dA
dE=a5<<2&-8+8
goto aR
bH:id= *_i32(a,uint32(K)+16)
ie=Fn5218(m,K,id+21)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[13]))
ih= *_i32(a,uint32(aV)+320)
*_i32(a,uint32(aV)+320)=ie+ih
L=aV
goto v
bI:ij= *_i32(a,uint32(dh)+156)
if uint32(K)<uint32(ij){L=aU
goto v
}
goto bJ
bK: *_i32(a,uint32(dj))=di
im= *(*int32)(unsafe.Add(a,_consts[13]))
L=im
goto v
bL:iu= *_i32(a,uint32(O)+16)
iv=Fn5218(m,O,iu+21)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[13]))
ix= *_i32(a,uint32(aY)+320)
*_i32(a,uint32(aY)+320)=iv+ix
P=aY
goto w
bM:iz= *_i32(a,uint32(dk)+156)
if uint32(O)<uint32(iz){P=L
goto w
}
goto bN
bO: *_i32(a,uint32(dm)+4)=dl
iC= *(*int32)(unsafe.Add(a,_consts[13]))
P=iC
goto w
bP:a1=P
dp=do
Z=12
dq=0
bR:Q= *_i32(a,uint32(dp+Z))
iI=int32(*_u8(a,uint32(a1)+296))
if iI==1{goto bS
}
dr= *(*int32)(unsafe.Add(a,_consts[14]))
iN= *_i32(a,uint32(dr)+152)
if uint32(iN)<=uint32(Q){goto bT
}
bU:ds=Fn5233(m,Q)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
iQ= *_i32(a,uint32(l0)+340)
iR= *_i32(a,uint32(iQ+N))
dt=iR+Z
a3= *_i32(a,uint32(dt))
if ds!=a3{goto bV
}
iT= *_i32(a,uint32(a3)+16)
iU=Fn5218(m,a3,iT+21)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[13]))
iW= *_i32(a,uint32(a4)+320)
*_i32(a,uint32(a4)+320)=iU+iW
R=a4
x:du=dq+1
dv= *_i32(a,uint32(l0)+340)
dw= *_i32(a,uint32(dv+N))
dx= *_i32(a,uint32(dw)+8)
if uint32(du)<uint32(dx){a1=R
dp=dw
Z=Z+4
dq=du
goto bR
}
S=R
dy=dv
dz=dx<<2&-8+16
goto bQ
bS:iJ= *_i32(a,uint32(Q)+16)
iK=Fn5218(m,Q,iJ+21)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
a2= *(*int32)(unsafe.Add(a,_consts[13]))
iM= *_i32(a,uint32(a2)+320)
*_i32(a,uint32(a2)+320)=iK+iM
R=a2
goto x
bT:iO= *_i32(a,uint32(dr)+156)
if uint32(Q)<uint32(iO){R=a1
goto x
}
goto bU
bV: *_i32(a,uint32(dt))=ds
iS= *(*int32)(unsafe.Add(a,_consts[13]))
R=iS
goto x
}
func Fn11366(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var cd,ce,cf,v,w,A,cg,c,af,B,C,d,ch,ci,ag,cj int32
var p,ah,ck,ai,aj,cl,cm,cn,ak,co,D,cp,al,am,an,cq int32
var cr,ao,cs,ct,cu,E,cv,ap,aq,ar,cw,as,q,at,cx,au int32
var av,cy,cz,cA,aw,cB,F,cC,ax,ay,az,cD,cE,aA,cF,cG int32
var cH,G,cI,aB,aC,aD,cJ,aE,h,cK,cL,aF,aG,cM,cN,cO int32
var aH,cP,H,cQ,aI,aJ,aK,cR,cS,cT,cU,cV,cW,aL,cX,aM int32
var aN,cY,r,e,cZ,aO,c0,aP,aQ,c1,c2,c3,aR,c4,I,c5 int32
var aS,aT,aU,c6,c7,aV,c8,c9,da,J,db,aW,aX,aY,dc,aZ int32
var dd,de,a0,a1,df,dg,dh,a2,di,K,dj,a3,a4,a5,dk,dl int32
var L,a6,a7,dm,a8,dn,a9,ba,bb,do,bc,dp,bd,dq,g,dr int32
var be,ds,dt,du,s,dv,dw,dx,dy,dz,dA,bf,f,dB,dC,bg int32
var N,dD,bh,O,bi,x,y,bj,dE,dF,bk,P,bl,Q,z,R int32
var dG,dH,dI,dJ,dK,bm,bn,S,dL,dM,dN,bo,dO,bp,bq,dP int32
var br,dQ,bs,dR,dS,bt,dT,dU,dV,dW,t,T,dX,i,k,dY int32
var dZ,U,bu,V,bv,bw,bx,by,W,bz,bA,bB,bC,bD,bE,bF int32
var bG,bH,X,l,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT int32
var u,bU,bV,bW,bX,d0,bY,bZ,Y,b0,n,Z,b1,d1,b2,aa int32
var b3,d2,b4,ab,b5,o,b6,b7,d3,b8,b9,ca,cb,d4,j,b int32
var d5 int32
var d6,d7,d8,d9,ea,eb,ec,ed,ac,ee,ef,eg,eh,ei,ad,cc int64
var ej,ek,ae,el int64
_=ej
cd=m.G0
ce=m.G4
if cd-ce<65536{goto r
}
cf=m.G0
m.G0=cf-32
v=int32(*_u8(a,uint32(l0)+25))
if v==8{goto s
}
if l4&918272==0{goto d
}
if l4&1073741824==0{goto d
}
if v&6==0{goto d
}
cg=int32(*_u8(a,uint32(l0)+24))
switch cg-31{case 0,17,19,27,34,35,36,47,67,75,85,86,95,109,125,154,165:goto d
default:b=1
}
a:d5=m.G0
m.G0=d5+32
return b&1
r:base.Wasm_trap_unreachable()
for{}
d:c=int32(*_u8(a,uint32(l0)+26))
if c==8{goto t
}
if l5&918272==0{goto c
}
if l5&1073741824==0{goto c
}
if c&6==0{goto c
}
C=int32(*_u8(a,uint32(l0)+24))
if C==22{goto c
}
if C==126{goto c
}
if C!=78{goto b
}
c:d=0
ch=int32(*_u8(a,uint32(l0)+24))
switch ch{case 0,31,42,49,57,58,61,70,114,122,123,127,140,156,167,169,171,172,186,187,188,195,198,208:b=d
goto a
case 1:goto u
case 2,3,12:goto g
case 4:goto v
case 5:goto w
case 6,7:goto h
case 8,53:goto x
case 9,10,11:goto y
case 13:goto z
case 14,52:goto A
case 15:goto B
case 16,17,196:goto C
case 18,19,20,21,48,170:goto D
case 22:goto E
case 23:goto F
case 24:goto G
default:case 26:goto H
case 34,36:goto I
case 35,37:goto J
case 43,44,46,47,152:goto K
case 51:goto L
case 54,55,56:goto M
case 64:goto N
case 65,66,67,100,117,185:goto O
case 71:goto P
case 72:goto Q
case 74:goto k
case 77,125:goto R
case 78:goto S
case 84,155:goto T
case 89:goto U
case 90:goto V
case 115:goto W
case 121:goto X
case 154:goto Y
case 166:goto Z
case 168:goto aa
case 183,203:goto ab
case 190:goto ac
case 194:goto ad
}
b:b=1
goto a
ae:if A!=115{b=w
goto a
}
goto d
s:w=1
if l4&w==0{goto d
}
A=int32(*_u8(a,uint32(l0)+24))
switch A-22{case 0,1,8,45,62,68,69:goto d
case 2,3,4,5,6,7,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,63,64,65,66,67:b=w
goto a
default:}
switch A-140{case 0,8,13,14,28,43,63:goto d
case 1,2,3,4,5,6,7,9,10,11,12,15,16,17,18,19,20,21,22,23,24,25,26,27,29,30,31,32,33,34,35,36,37,38,39,40,41,42,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62:b=w
goto a
default:goto ae
}
t:af=1
if l5&af==0{goto c
}
B=int32(*_u8(a,uint32(l0)+24))
if B==30{goto c
}
if B==78{goto c
}
if B==126{goto c
}
b=af
goto a
Z:if v==1{goto af
}
b9= -486539265
ca= *_i32(a,uint32(l3)+44)
if ca==0{j=b9
goto e
}
cb= *_i32(a,uint32(l1))
if cb<0{j=b9
goto e
}
d4= *_i32(a,uint32(ca+cb*40))
j=d4
e:b=base.B2i32(j&551551999!=536871040)
goto a
T:if c!=0{goto ag
}
bt=1
ah:b=bt
goto a
S:if l4&2046!=128{goto b
}
b=int32(uint32(l5)>>30)&base.B2i32(l5&918272!=0)&base.B2i32(c==8)
goto a
R:b=base.B2i32(l4&2046!=128)
goto a
ad:if l5&1022!=128{goto b
}
b=base.B2i32(l4&896!=0)
goto a
L:dS= *_i32(a,uint32(l0)+16)
switch dS-5{case 0:goto ai
case 1:goto aj
case 2:goto ak
case 3:b=d
goto a
default:}
b=base.B2i32(l4&352!=0)
goto a
V:b=base.B2i32(l5&928|l4&256!=0)
goto a
W:b=base.B2i32(l5&416|l4&256!=0)
goto a
U:b=base.B2i32(l5&384!=0)
goto a
N:S= *_i32(a,uint32(l2)+4)
if S&33554432!=0{goto al
}
dM= *_i32(a,uint32(l2)+124)
dN= *_i32(a,uint32(l0)+8)
bo=dM+dN<<4
am:dO=int32(*_u8(a,uint32(bo)+8))
if dO==11{goto b
}
if S&256==0{goto an
}
bp= *_i32(a,uint32(l0)+4)
bq= *_i32(a,uint32(l2)+20)
if uint32(bp)<=uint32(bq){goto ao
}
if S&16384==0{b=d
goto a
}
dQ= *_i32(a,uint32(l2)+28)
bs=dQ+bq*20
ap:dR= *_i32(a,uint32(bs)+8)
b=base.B2i32(dR&33554431!=0)
goto a
ac:b=base.B2i32(l4&1022!=128)
goto a
X:b=base.B2i32(l4&1022!=64)
goto a
Q:bn=0
b=base.B2i32(c==bn)|base.B2i32(l5&898!=bn)
goto a
P:bm=0
b=base.B2i32(l5&896!=bm)&base.B2i32(c!=bm)
goto a
M:b=base.B2i32(l5&384!=0)
goto a
G:if l4&766!=0{goto b
}
dn=int32(*_u8(a,uint32(l0)+53))
if dn==8{goto aq
}
ar:bc= *_i32(a,uint32(l1))
if bc==0{goto b
}
dp= *_i32(a,uint32(l3)+44)
bd=dp+bc*40
dq=int32(*_u8(a,uint32(bd)+4))
if dq&2!=0{goto b
}
g= *_i32(a,uint32(bd)+32)
if g==0{goto b
}
dr= *_i32(a,uint32(g)+292)
if dr!=0{goto b
}
be= *_i32(a,uint32(g)+280)
ds= *_i32(a,uint32(be)+24)
if ds!=5307{goto b
}
dt= *_i32(a,uint32(be)+36)
if dt!=8631{goto b
}
du= *_i32(a,uint32(g)+240)
if du!=0{goto b
}
s=1
dv= *_i32(a,uint32(g)+244)
if dv!=0{b=s
goto a
}
if c!=1{b=s
goto a
}
dw= *_i32(a,uint32(g)+8)
if dw!=0{b=s
goto a
}
dx=int32(*_u8(a,uint32(l2)+7))
if dx&2!=0{goto as
}
dz= *_i32(a,uint32(l2)+124)
dA= *_i32(a,uint32(l0)+8)
bf=dz+dA<<4
at:f= *_i32(a,uint32(bf))
dB= *_i32(a,uint32(f)+16)
if dB!=0{goto au
}
av:bg=g+104
cc= *_i64(a,uint32(f)+8)
if cc==0{goto aw
}
ae=cc
ax:N= *_i32(a,uint32(bg)+16)
dD= *_i32(a,uint32(bg)+12)
bh= *_i32(a,uint32(N+(dD|base.I32_wrap_i64(ae))<<2))
if bh== -1{goto ay
}
O=bh+N
bi= *_i32(a,uint32(O)+24)
if bi==f{Q=O
goto l
}
x=O
y=bi
az:el= *_i64(a,uint32(x)+16)
if el!=ae{goto j
}
if y==0{goto j
}
bj= *_i32(a,uint32(y)+16)
dE= *_i32(a,uint32(f)+16)
if bj!=dE{goto j
}
dF=Fn37983(m,y+20,f+20,bj)
a=m.M
if dF==0{Q=x
goto l
}
j:bk= *_i32(a,uint32(x)+12)
if bk== -1{goto aA
}
P=bk+N
bl= *_i32(a,uint32(P)+24)
if bl!=f{x=P
y=bl
goto az
}
Q=P
l:z=Q
m:if z!=0{goto aB
}
dK=int32(*_u8(a,uint32(g)+17))
b=base.B2i32(dK&128==0)
goto a
F:dl=int32(*_u8(a,uint32(l0)+53))
if dl==8{goto aC
}
if l4&1966080!=0{goto b
}
aD:a8=1
if l4&892!=0{b=a8
goto a
}
if c==0{b=a8
goto a
}
b=base.B2i32(l5&897!=0)
goto a
ab:b=base.B2i32(l4&918272!=0)
goto a
k:b=base.B2i32(l4&918272!=0)
goto a
E:if l4&1024!=0{goto b
}
goto k
H:e=1
cZ= *_i32(a,uint32(l0)+16)
switch cZ-e{case 0:goto aE
case 1,2,11:goto aF
case 3,4:goto aG
case 5,6:goto aH
case 7:goto aI
case 8,9,10:goto aJ
default:b=e
goto a
}
D:if l4&1022==2{goto aK
}
if l5&1022==2{b=d
goto a
}
b=base.B2i32((l4|l5)&393472!=0)
goto a
B:b=int32(uint32((l4|l5)&256)>>8)
goto a
A:if l4&256!=0{goto b
}
if l4&32==0{b=d
goto a
}
switch v{case 0:r=d
goto i
case 1:goto aL
default:}
aM= *_i32(a,uint32(l3)+44)
if aM==0{r=d
goto i
}
aN= *_i32(a,uint32(l1))
if aN<0{r=d
goto i
}
cY=int32(*_u8(a,uint32(aM+aN*40)+4))
r=cY
i:b=r^1
goto a
Y:cS=int32(*_u8(a,uint32(l0)+16))
if cS&1==0{b=d
goto a
}
b=base.B2i32(l4&288!=0)
goto a
K:b=base.B2i32(l4&288!=0)
goto a
J:b=base.B2i32(l4&974!=0)
goto a
I:b=base.B2i32(l4&972!=0)
goto a
z:b=base.B2i32(l4&942!=0)
goto a
y:if l4&1022==64{goto aM
}
aN:b=base.B2i32((l4|l5)&992!=0)
goto a
x:b=base.B2i32((l4|l5)&384!=0)
goto a
h:h=1
if(l4|l5)&992!=0{b=h
goto a
}
switch c{case 0:b=h
goto a
case 1:goto aO
default:}
aI= *_i32(a,uint32(l3)+44)
if aI==0{b=h
goto a
}
aJ= *_i32(a,uint32(l1)+4)
if aJ<0{b=h
goto a
}
aK=aI+aJ*40
cR=int32(*_u8(a,uint32(aK)+4))
if cR&1==0{b=h
goto a
}
ed= *_i64(a,uint32(aK)+8)
ac=ed
n:b=base.I32_wrap_i64(int64(uint64(ac)>>63))
goto a
w:q=1
switch c{case 0:b=q
goto a
case 1:goto aP
default:}
ax= *_i32(a,uint32(l3)+44)
if ax==0{goto b
}
ay= *_i32(a,uint32(l1)+4)
if ay<0{goto b
}
az=ax+ay*40
cD=int32(*_u8(a,uint32(az)+4))
if cD&1==0{b=q
goto a
}
ea= *_i64(a,uint32(az)+8)
if 0<ea{goto h
}
if c!=1{goto aQ
}
aR:cE= *_i32(a,uint32(l2)+4)
aA=cE
aS:if aA&33554432!=0{goto aT
}
cG= *_i32(a,uint32(l2)+124)
cH= *_i32(a,uint32(l0)+8)
G=cG+cH<<4
aU:cI=int32(*_u8(a,uint32(G)+8))
if cI!=4{goto b
}
aE=G
aV:eb= *_i64(a,uint32(aE))
if 0<=eb{b=1
goto a
}
goto h
g:b=base.B2i32((l4|l5)&960!=0)
goto a
v:p=1
switch c{case 0:b=p
goto a
case 1:goto aW
default:}
al= *_i32(a,uint32(l3)+44)
if al==0{goto b
}
am= *_i32(a,uint32(l1)+4)
if am<0{goto b
}
an=al+am*40
cq=int32(*_u8(a,uint32(an)+4))
if cq&1==0{b=p
goto a
}
d7= *_i64(a,uint32(an)+8)
if 0<d7{goto g
}
if c!=1{goto aX
}
aY:cr= *_i32(a,uint32(l2)+4)
ao=cr
aZ:if ao&33554432!=0{goto a0
}
ct= *_i32(a,uint32(l2)+124)
cu= *_i32(a,uint32(l0)+8)
E=ct+cu<<4
a1:cv=int32(*_u8(a,uint32(E)+8))
if cv==4{as=E
goto o
}
goto b
u:if l4&1022==128{goto a2
}
a3:b=base.B2i32((l4|l5)&960!=0)
goto a
aa:ci=int32(*_u8(a,uint32(l0)+52))
if ci!=168{b=d
goto a
}
if l1!=0{goto a4
}
ag=0
a5:cj=Fn11367(m,l0+28,ag,l2,l3)
a=m.M
b=cj
goto a
O:b=base.B2i32(c==1)
goto a
C:b=int32(uint32(l4&l5&131072)>>17)
goto a
a4:ag=l1+36
goto a5
a2:if l5&1022==128{b=d
goto a
}
goto a3
o:d8= *_i64(a,uint32(as))
if 0<=d8{b=1
goto a
}
goto g
aX:ap= *_i32(a,uint32(l3)+44)
if ap==0{b=p
goto a
}
aq= *_i32(a,uint32(l1)+4)
if aq<0{b=p
goto a
}
ar=ap+aq*40
cw=int32(*_u8(a,uint32(ar)+4))
if cw&1==0{b=p
goto a
}
as=ar+16
goto o
aW:ah= *_i32(a,uint32(l2)+4)
if ah&33554432==0{goto a6
}
ak= *_i32(a,uint32(l0)+8)
co=int32(*_u8(a,uint32(ak)+8))
if co!=4{goto b
}
D=ak
a7:cp=int32(*_u8(a,uint32(D)+8))
if cp!=4{ao=ah
goto aZ
}
d6= *_i64(a,uint32(D))
if d6<=0{goto aY
}
goto g
a6:ck= *_i32(a,uint32(l0)+8)
ai=4
aj=ck<<(uint(ai)%32)
cl= *_i32(a,uint32(l2)+124)
cm=int32(*_u8(a,uint32(aj+cl)+8))
if cm!=ai{goto b
}
cn= *_i32(a,uint32(l2)+124)
D=cn+aj
goto a7
a0:cs= *_i32(a,uint32(l0)+8)
E=cs
goto a1
aQ:aB= *_i32(a,uint32(l3)+44)
if aB==0{b=q
goto a
}
aC= *_i32(a,uint32(l1)+4)
if aC<0{b=q
goto a
}
aD=aB+aC*40
cJ=int32(*_u8(a,uint32(aD)+4))
if cJ&1==0{b=q
goto a
}
aE=aD+16
goto aV
aP:at= *_i32(a,uint32(l2)+4)
if at&33554432==0{goto a8
}
aw= *_i32(a,uint32(l0)+8)
cB=int32(*_u8(a,uint32(aw)+8))
if cB!=4{goto b
}
F=aw
a9:cC=int32(*_u8(a,uint32(F)+8))
if cC!=4{aA=at
goto aS
}
d9= *_i64(a,uint32(F))
if d9<=0{goto aR
}
goto h
a8:cx= *_i32(a,uint32(l0)+8)
au=4
av=cx<<(uint(au)%32)
cy= *_i32(a,uint32(l2)+124)
cz=int32(*_u8(a,uint32(av+cy)+8))
if cz!=au{goto b
}
cA= *_i32(a,uint32(l2)+124)
F=cA+av
goto a9
aT:cF= *_i32(a,uint32(l0)+8)
G=cF
goto aU
aO:cK=int32(*_u8(a,uint32(l2)+7))
if cK&2==0{goto ba
}
aH= *_i32(a,uint32(l0)+8)
cP=int32(*_u8(a,uint32(aH)+8))
if cP!=4{b=h
goto a
}
H=aH
bb:cQ=int32(*_u8(a,uint32(H)+8))
if cQ!=4{ac=int64(-9223372036854775807-1)
goto n
}
ec= *_i64(a,uint32(H))
ac=ec
goto n
ba:cL= *_i32(a,uint32(l0)+8)
aF=4
aG=cL<<(uint(aF)%32)
cM= *_i32(a,uint32(l2)+124)
cN=int32(*_u8(a,uint32(aG+cM)+8))
if cN!=aF{b=h
goto a
}
cO= *_i32(a,uint32(l2)+124)
H=cO+aG
goto bb
aM:if l5&1022==64{b=d
goto a
}
goto aN
aL:cT=int32(*_u8(a,uint32(l2)+7))
if cT&2!=0{goto bc
}
cV= *_i32(a,uint32(l2)+124)
cW= *_i32(a,uint32(l0)+4)
aL=cV+cW<<4
bd:cX=int32(*_u8(a,uint32(aL)+8))
r=base.B2i32(cX==4)
goto i
bc:cU= *_i32(a,uint32(l0)+4)
aL=cU
goto bd
aK:b=d
goto a
aJ:if l4&1022==64{goto be
}
bf:b=base.B2i32((l4|l5)&960!=0)
goto a
aI:b=base.B2i32((l4|l5)&384!=0)
goto a
aH:if(l4|l5)&960!=0{goto b
}
switch c{case 0:b=e
goto a
case 1:goto bg
default:}
a3= *_i32(a,uint32(l3)+44)
if a3==0{goto b
}
a4= *_i32(a,uint32(l1)+4)
if a4<0{b=e
goto a
}
a5=a3+a4*40
dk=int32(*_u8(a,uint32(a5)+4))
if dk&1==0{b=e
goto a
}
ei= *_i64(a,uint32(a5)+8)
ad=ei
p:b=base.I32_wrap_i64(int64(uint64(ad)>>63))
goto a
aF:b=base.B2i32((l4|l5)&960!=0)
goto a
aG:switch c{case 0:b=e
goto a
case 1:goto bh
default:}
aS= *_i32(a,uint32(l3)+44)
if aS==0{goto b
}
aT= *_i32(a,uint32(l1)+4)
if aT<0{goto b
}
aU=aS+aT*40
c6=int32(*_u8(a,uint32(aU)+4))
if c6&1==0{b=e
goto a
}
ef= *_i64(a,uint32(aU)+8)
if 0<ef{goto q
}
if c!=1{goto bi
}
bj:c7= *_i32(a,uint32(l2)+4)
aV=c7
bk:if aV&33554432!=0{goto bl
}
c9= *_i32(a,uint32(l2)+124)
da= *_i32(a,uint32(l0)+8)
J=c9+da<<4
bm:db=int32(*_u8(a,uint32(J)+8))
if db!=4{goto b
}
aZ=J
bn:eg= *_i64(a,uint32(aZ))
if 0<=eg{b=1
goto a
}
q:b=base.B2i32((l4|l5)&960!=0)
goto a
aE:if l4&1022==128{goto bo
}
bp:b=base.B2i32((l4|l5)&960!=0)
goto a
bo:if l5&1022==128{b=0
goto a
}
goto bp
bi:aW= *_i32(a,uint32(l3)+44)
if aW==0{b=e
goto a
}
aX= *_i32(a,uint32(l1)+4)
if aX<0{b=e
goto a
}
aY=aW+aX*40
dc=int32(*_u8(a,uint32(aY)+4))
if dc&1==0{b=e
goto a
}
aZ=aY+16
goto bn
bh:aO= *_i32(a,uint32(l2)+4)
if aO&33554432==0{goto bq
}
aR= *_i32(a,uint32(l0)+8)
c4=int32(*_u8(a,uint32(aR)+8))
if c4!=4{goto b
}
I=aR
br:c5=int32(*_u8(a,uint32(I)+8))
if c5!=4{aV=aO
goto bk
}
ee= *_i64(a,uint32(I))
if ee<=0{goto bj
}
goto q
bq:c0= *_i32(a,uint32(l0)+8)
aP=4
aQ=c0<<(uint(aP)%32)
c1= *_i32(a,uint32(l2)+124)
c2=int32(*_u8(a,uint32(aQ+c1)+8))
if c2!=aP{goto b
}
c3= *_i32(a,uint32(l2)+124)
I=c3+aQ
goto br
bl:c8= *_i32(a,uint32(l0)+8)
J=c8
goto bm
bg:dd=int32(*_u8(a,uint32(l2)+7))
if dd&2==0{goto bs
}
a2= *_i32(a,uint32(l0)+8)
di=int32(*_u8(a,uint32(a2)+8))
if di!=4{b=e
goto a
}
K=a2
bt:dj=int32(*_u8(a,uint32(K)+8))
if dj!=4{ad=int64(-9223372036854775807-1)
goto p
}
eh= *_i64(a,uint32(K))
ad=eh
goto p
bs:de= *_i32(a,uint32(l0)+8)
a0=4
a1=de<<(uint(a0)%32)
df= *_i32(a,uint32(l2)+124)
dg=int32(*_u8(a,uint32(a1+df)+8))
if dg!=a0{b=e
goto a
}
dh= *_i32(a,uint32(l2)+124)
K=dh+a1
goto bt
be:if l5&1022==64{b=0
goto a
}
goto bf
aC:L=1
a6= *_i32(a,uint32(l3)+44)
if a6==0{b=L
goto a
}
a7= *_i32(a,uint32(l1)+36)
if a7<0{b=L
goto a
}
dm= *_i32(a,uint32(a6+a7*40))
if dm&1|l4&1966080==0{goto aD
}
b=L
goto a
aq:a9= *_i32(a,uint32(l3)+44)
if a9==0{goto b
}
ba= *_i32(a,uint32(l1)+36)
if ba<0{goto b
}
bb=1
do=int32(*_u8(a,uint32(a9+ba*40)))
if do&bb!=0{b=bb
goto a
}
goto ar
as:dy= *_i32(a,uint32(l0)+8)
bf=dy
goto at
au:dC=int32(*_u8(a,uint32(f)+20))
if dC==0{b=s
goto a
}
goto av
aw:ej=Fn13772(m,f)
a=m.M
ek= *_i64(a,uint32(f)+8)
ae=ek
goto ax
ay:z=0
goto m
aA:z=0
goto m
aB:R= *_i32(a,uint32(z))
dG= *_i32(a,uint32(R)+28)
if dG&33554431!=0{b=s
goto a
}
dH=int32(*_u8(a,uint32(R)+4))
if dH&1!=0{b=0
goto a
}
dI= *_i32(a,uint32(R)+20)
dJ= *_i32(a,uint32(l2)+12)
b=base.B2i32(dI!=dJ)
goto a
al:dL= *_i32(a,uint32(l0)+8)
bo=dL
goto am
an:b=d
goto a
ao:dP= *_i32(a,uint32(l2)+28)
br=20
bs=dP+bp*br-br
goto ap
ak:b=int32(uint32(l4&256)>>8)
goto a
aj:b=base.B2i32(l4&384!=0)
goto a
ai:b=int32(uint32(l4&256)>>8)
goto a
ag:bt=base.B2i32(l5&896|l4&1916!=0)
goto ah
af:dT=int32(*_u8(a,uint32(l2)+7))
if dT&2!=0{goto bu
}
dV= *_i32(a,uint32(l2)+124)
dW= *_i32(a,uint32(l0)+4)
t=dV+dW<<4
bv:T=int32(*_u8(a,uint32(t)+8))
switch T-7{case 0:goto bw
default:case 4:j= -521143298
goto e
}
b7=int32(1)<<(uint(T)%32)
d3=int32(*_u8(a,uint32(t)+9))
if d3!=0{j=b7
goto e
}
if T==6{goto bx
}
b8=b7
by:j=b8
goto e
bu:dU= *_i32(a,uint32(l0)+4)
t=dU
goto bv
bw:dX=int32(*_u8(a,uint32(t)+9))
if dX!=0{goto bz
}
i= -2147483520
bA:k= *_i32(a,uint32(t))
dY= *_i32(a,uint32(k)+24)
if dY==0{goto bB
}
dZ=int32(*_u8(a,uint32(k)+8))
if dZ&4!=0{goto bC
}
bT= *_i32(a,uint32(k)+20)
if bT==0{o=i
goto f
}
u= *_i32(a,uint32(k)+16)
bU=bT<<5
bV=32
bW=bU-bV
if bW&bV!=0{goto bD
}
bX=int32(*_u8(a,uint32(u)+8))
if bX!=0{goto bE
}
bZ=i
bF:Y=bZ
b0=u+32
bG:if bW==0{o=Y
goto f
}
n=b0
Z=Y
bH:b1=int32(*_u8(a,uint32(n+8)))
if b1!=0{goto bI
}
aa=Z
bJ:b3=int32(*_u8(a,uint32(n+40)))
if b3!=0{goto bK
}
ab=aa
bL:b5=n- -64
if b5!=u+bU{n=b5
Z=ab
goto bH
}
o=ab
f:b6=o
bM:j=b6
goto e
bz:i= -1073741696
goto bA
bB:b6=i|536870912
goto bM
bC:U=i|2097152
bu= *_i32(a,uint32(k)+20)
if bu==0{o=U
goto f
}
V= *_i32(a,uint32(k)+16)
bv=4
bw=bu<<(uint(bv)%32)
bx=bw-16
by=(int32(uint32(bx)>>(uint(bv)%32))+1)&3
if by==0{goto bN
}
W=V
bz=by<<4
bA=U
bO:bB=int32(*_u8(a,uint32(W+8)))
if bB!=0{goto bP
}
bC=0
bQ:bD=bC|bA
bE=16
bF=W+bE
bG=bz-bE
if bG!=0{W=bF
bz=bG
bA=bD
goto bO
}
bH=bF
X=bD
bR:if uint32(bx)<48{o=X
goto f
}
l=bH
bI=X
bS:bJ=int32(*_u8(a,uint32(l+56)))
if bJ!=0{goto bT
}
bK=0
bU:bL=int32(*_u8(a,uint32(l+40)))
if bL!=0{goto bV
}
bM=0
bW:bN=int32(*_u8(a,uint32(l+24)))
if bN!=0{goto bX
}
bO=0
bY:bP=int32(*_u8(a,uint32(l+8)))
if bP!=0{goto bZ
}
bQ=0
b0:bR=bK|(bM|(bO|(bQ|bI)))
bS=l- -64
if bS!=V+bw{l=bS
bI=bR
goto bS
}
o=bR
goto f
bN:bH=V
X=U
goto bR
bP:bC=int32(1024)<<(uint(bB)%32)
goto bQ
bT:bK=int32(1024)<<(uint(bJ)%32)
goto bU
bV:bM=int32(1024)<<(uint(bL)%32)
goto bW
bX:bO=int32(1024)<<(uint(bN)%32)
goto bY
bZ:bQ=int32(1024)<<(uint(bP)%32)
goto b0
bD:Y=i
b0=u
goto bG
bE:d0= *_i32(a,uint32(u)+24)
if d0!=0{goto b1
}
bY=4194304
b2:bZ=int32(int64(int32(1024)<<(uint(bX)%32))|int64(bY))|i
goto bF
b1:bY=8388608
goto b2
bI:d1= *_i32(a,uint32(n+24))
if d1!=0{goto b3
}
b2=4194304
b4:aa=int32(int64(int32(1024)<<(uint(b1)%32))|int64(b2))|Z
goto bJ
b3:b2=8388608
goto b4
bK:d2= *_i32(a,uint32(n+56))
if d2!=0{goto b5
}
b4=4194304
b6:ab=int32(int64(int32(1024)<<(uint(b3)%32))|int64(b4))|aa
goto bL
b5:b4=8388608
goto b6
bx:b8= -2147483584
goto by
}
func Fn11367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bh,bi,bj,bk,bl,l,q,bm,d,f,bn,bo,r,I,s,J int32
var K,L,N,O,t,P,Q,R,S,T,U,V,W,u,g,X int32
var Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,n,aj,ak,al,am int32
var bp,an,ao,v,ap,h,w,aq,bq,ar,x,as,br,at,y,au int32
var av,bs,aw,ax,ay,az,bt,b,bu,bv,bw,bx,by,o,z,bz int32
var e,i,bA,bB,bC,A,aA,B,aB,aC,aD,aE,C,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,D,j,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,p,a0,a1,a2,a3,bD,a4,a5,E,a6,k,F int32
var a7,bE,a8,G,a9,bF,ba,H,bb,bc,bG,bH,bd,bI,be,bf int32
var bg,bJ,c,bK int32
bh=int32(*_u8(a,uint32(l0)+25))
if bh==1{goto c
}
ax= -486539265
ay= *_i32(a,uint32(l3)+44)
if ay==0{b=ax
goto a
}
az= *_i32(a,uint32(l1))
if az<0{b=ax
goto a
}
bt= *_i32(a,uint32(ay+az*40))
b=bt
a:bu=int32(*_u8(a,uint32(l0)+26))
if bu==1{goto d
}
be= -486539265
bf= *_i32(a,uint32(l3)+44)
if bf==0{c=be
goto b
}
bg= *_i32(a,uint32(l1)+4)
if bg<0{c=be
goto b
}
bJ= *_i32(a,uint32(bf+bg*40))
c=bJ
b:bK=Fn11366(m,l0,l1,l2,l3,b,c)
a=m.M
return bK
c:bi=int32(*_u8(a,uint32(l2)+7))
if bi&2!=0{goto e
}
bk= *_i32(a,uint32(l2)+124)
bl= *_i32(a,uint32(l0)+4)
l=bk+bl<<4
f:q=int32(*_u8(a,uint32(l)+8))
switch q-7{case 0:goto g
default:case 4:b= -521143298
goto a
}
av=int32(1)<<(uint(q)%32)
bs=int32(*_u8(a,uint32(l)+9))
if bs!=0{goto h
}
if q==6{goto i
}
aw=av
j:b=aw
goto a
g:bm=int32(*_u8(a,uint32(l)+9))
if bm!=0{goto k
}
d= -2147483520
l:f= *_i32(a,uint32(l))
bn= *_i32(a,uint32(f)+24)
if bn==0{goto m
}
bo=int32(*_u8(a,uint32(f)+8))
if bo&4!=0{goto n
}
ai= *_i32(a,uint32(f)+20)
if ai==0{b=d
goto a
}
n= *_i32(a,uint32(f)+16)
aj=ai<<5
ak=32
al=aj-ak
if al&ak!=0{goto o
}
am=int32(*_u8(a,uint32(n)+8))
if am!=0{goto p
}
ao=d
q:v=ao
ap=n+32
r:if al==0{b=v
goto a
}
h=ap
w=v
s:aq=int32(*_u8(a,uint32(h+8)))
if aq!=0{goto t
}
x=w
u:as=int32(*_u8(a,uint32(h+40)))
if as!=0{goto v
}
y=x
w:au=h- -64
if au!=n+aj{h=au
w=y
goto s
}
b=y
goto a
e:bj= *_i32(a,uint32(l0)+4)
l=bj
goto f
k:d= -1073741696
goto l
m:b=d|536870912
goto a
n:r=d|2097152
I= *_i32(a,uint32(f)+20)
if I==0{b=r
goto a
}
s= *_i32(a,uint32(f)+16)
J=4
K=I<<(uint(J)%32)
L=K-16
N=(int32(uint32(L)>>(uint(J)%32))+1)&3
if N==0{goto x
}
O=N<<4
t=s
P=r
y:Q=int32(*_u8(a,uint32(t+8)))
if Q!=0{goto z
}
R=0
A:S=R|P
T=16
U=t+T
V=O-T
if V!=0{O=V
t=U
P=S
goto y
}
W=U
u=S
B:if uint32(L)<48{b=u
goto a
}
g=W
X=u
C:Y=int32(*_u8(a,uint32(g+56)))
if Y!=0{goto D
}
Z=0
E:aa=int32(*_u8(a,uint32(g+40)))
if aa!=0{goto F
}
ab=0
G:ac=int32(*_u8(a,uint32(g+24)))
if ac!=0{goto H
}
ad=0
I:ae=int32(*_u8(a,uint32(g+8)))
if ae!=0{goto J
}
af=0
K:ag=Z|(ab|(ad|(af|X)))
ah=g- -64
if ah!=s+K{g=ah
X=ag
goto C
}
b=ag
goto a
x:W=s
u=r
goto B
z:R=int32(1024)<<(uint(Q)%32)
goto A
D:Z=int32(1024)<<(uint(Y)%32)
goto E
F:ab=int32(1024)<<(uint(aa)%32)
goto G
H:ad=int32(1024)<<(uint(ac)%32)
goto I
J:af=int32(1024)<<(uint(ae)%32)
goto K
o:v=d
ap=n
goto r
p:bp= *_i32(a,uint32(n)+24)
if bp!=0{goto L
}
an=4194304
M:ao=int32(int64(int32(1024)<<(uint(am)%32))|int64(an))|d
goto q
L:an=8388608
goto M
t:bq= *_i32(a,uint32(h+24))
if bq!=0{goto N
}
ar=4194304
O:x=int32(int64(int32(1024)<<(uint(aq)%32))|int64(ar))|w
goto u
N:ar=8388608
goto O
v:br= *_i32(a,uint32(h+56))
if br!=0{goto P
}
at=4194304
Q:y=int32(int64(int32(1024)<<(uint(as)%32))|int64(at))|x
goto w
P:at=8388608
goto Q
h:b=int32(int64(av)|int64(int32(-1073741824)))
goto a
i:aw= -2147483584
goto j
d:bv=int32(*_u8(a,uint32(l2)+7))
if bv&2!=0{goto R
}
bx= *_i32(a,uint32(l2)+124)
by= *_i32(a,uint32(l0)+8)
o=bx+by<<4
S:z=int32(*_u8(a,uint32(o)+8))
switch z-7{case 0:goto T
default:case 4:c= -521143298
goto b
}
bc=int32(1)<<(uint(z)%32)
bG=int32(*_u8(a,uint32(o)+9))
if bG!=0{goto U
}
if z==6{goto V
}
bd=bc
W:bI=Fn11366(m,l0,l1,l2,l3,b,bd)
a=m.M
return bI
T:bz=int32(*_u8(a,uint32(o)+9))
if bz!=0{goto X
}
e= -2147483520
Y:i= *_i32(a,uint32(o))
bA= *_i32(a,uint32(i)+24)
if bA==0{goto Z
}
bC=int32(*_u8(a,uint32(i)+8))
if bC&4!=0{goto aa
}
aZ= *_i32(a,uint32(i)+20)
if aZ==0{c=e
goto b
}
p= *_i32(a,uint32(i)+16)
a0=aZ<<5
a1=32
a2=a0-a1
if a2&a1!=0{goto ab
}
a3=int32(*_u8(a,uint32(p)+8))
if a3!=0{goto ac
}
a5=e
ad:E=a5
a6=p+32
ae:if a2==0{c=E
goto b
}
k=a6
F=E
af:a7=int32(*_u8(a,uint32(k+8)))
if a7!=0{goto ag
}
G=F
ah:a9=int32(*_u8(a,uint32(k+40)))
if a9!=0{goto ai
}
H=G
aj:bb=k- -64
if bb!=p+a0{k=bb
F=H
goto af
}
c=H
goto b
R:bw= *_i32(a,uint32(l0)+8)
o=bw
goto S
X:e= -1073741696
goto Y
Z:bB=Fn11366(m,l0,l1,l2,l3,b,e|536870912)
a=m.M
return bB
aa:A=e|2097152
aA= *_i32(a,uint32(i)+20)
if aA==0{c=A
goto b
}
B= *_i32(a,uint32(i)+16)
aB=4
aC=aA<<(uint(aB)%32)
aD=aC-16
aE=(int32(uint32(aD)>>(uint(aB)%32))+1)&3
if aE==0{goto ak
}
C=B
aF=A
aG=aE<<4
al:aH=int32(*_u8(a,uint32(C+8)))
if aH!=0{goto am
}
aI=0
an:aJ=aI|aF
aK=16
aL=C+aK
aM=aG-aK
if aM!=0{C=aL
aF=aJ
aG=aM
goto al
}
aN=aL
D=aJ
ao:if uint32(aD)<48{c=D
goto b
}
j=aN
aO=D
ap:aP=int32(*_u8(a,uint32(j+56)))
if aP!=0{goto aq
}
aQ=0
ar:aR=int32(*_u8(a,uint32(j+40)))
if aR!=0{goto as
}
aS=0
at:aT=int32(*_u8(a,uint32(j+24)))
if aT!=0{goto au
}
aU=0
av:aV=int32(*_u8(a,uint32(j+8)))
if aV!=0{goto aw
}
aW=0
ax:aX=aQ|(aS|(aU|(aW|aO)))
aY=j- -64
if aY!=B+aC{j=aY
aO=aX
goto ap
}
c=aX
goto b
ak:aN=B
D=A
goto ao
am:aI=int32(1024)<<(uint(aH)%32)
goto an
aq:aQ=int32(1024)<<(uint(aP)%32)
goto ar
as:aS=int32(1024)<<(uint(aR)%32)
goto at
au:aU=int32(1024)<<(uint(aT)%32)
goto av
aw:aW=int32(1024)<<(uint(aV)%32)
goto ax
ab:E=e
a6=p
goto ae
ac:bD= *_i32(a,uint32(p)+24)
if bD!=0{goto ay
}
a4=4194304
az:a5=int32(int64(int32(1024)<<(uint(a3)%32))|int64(a4))|e
goto ad
ay:a4=8388608
goto az
ag:bE= *_i32(a,uint32(k+24))
if bE!=0{goto aA
}
a8=4194304
aB:G=int32(int64(int32(1024)<<(uint(a7)%32))|int64(a8))|F
goto ah
aA:a8=8388608
goto aB
ai:bF= *_i32(a,uint32(k+56))
if bF!=0{goto aC
}
ba=4194304
aD:H=int32(int64(int32(1024)<<(uint(a9)%32))|int64(ba))|G
goto aj
aC:ba=8388608
goto aD
U:bH=Fn11366(m,l0,l1,l2,l3,b,int32(int64(bc)|int64(int32(-1073741824))))
a=m.M
return bH
V:bd= -2147483584
goto W
}
func Fn15605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var gs,gt,gu,b,c,cF,gv,gw,gx,gy,e,q,cG,cH,ak,cI int32
var cJ,cK,cL,cM,gz,gA,gB,cN,cO,al,gC,gD,cP,cQ,cR,cS int32
var cT,cU,cV,gE,gF,gG,gH,cW,am,T,gI,cX,gJ,gK,gL,cY int32
var cZ,c0,c1,gM,gN,gO,c2,c3,c4,c5,c6,c7,gP,gQ,gR,gS int32
var gT,gU,gV,gW,gX,gY,gZ,g0,a5,c8,g1,a6,g2,D,g3,an int32
var ao,g4,c9,r,U,g5,g6,g7,a7,da,a8,a9,db,g8,dc,ap int32
var ba,dd,bb,bc,de,g9,df,aq,dg,ha,hb,hc,hd,he,hf,l int32
var bd,be,dh,V,di,dj,bf,dk,hg,dl,hh,hi,hj,bg,hk,hl int32
var hm,dm,dn,bh,do,hn,dp,dq,dr,ds,dt,du,W,dv,bi,dw int32
var dx,ho,hp,hq,hr,hs,ht,bj,hu,g,hv,ar,hw,dy,dz,dA int32
var dB,v,bk,X,dC,dD,bl,bm,dE,hx,dF,as,dG,bn,bo,dH int32
var hy,dI,at,dJ,bp,w,hz,bq,dK,br,bs,dL,hA,dM,au,bt int32
var dN,bu,bv,dO,hB,dP,av,dQ,hC,hD,hE,hF,hG,hH,n,bw int32
var bx,dR,Y,dS,dT,by,dU,hI,dV,hJ,hK,hL,bz,hM,hN,hO int32
var dW,dX,bA,dY,hP,dZ,d0,d1,d2,d3,d4,Z,hQ,d5,d6,aa int32
var hR,hS,hT,hU,hV,hW,d7,aw,hX,d8,hY,hZ,d9,h0,h1,h2 int32
var h3,h4,h5,ea,h6,h7,h8,h9,ia,bB,ib,ax,ic,id,ie,ig int32
var ih,ii,eb,ij,ik,il,im,in,io,ip,iq,ec,ir,is,ed,bC int32
var it,ay,iu,iv,iw,ix,iy,iz,ee,iA,iB,iC,iD,iE,ef,iF int32
var iG,eg,iH,eh,iI,ei,iJ,ej,iK,ek,iL,az,iM,el,aA,bD int32
var em,en,eo,iN,x,bE,bF,ep,bG,bH,eq,iO,er,aB,bI,es int32
var bJ,bK,et,iP,eu,aC,ev,iQ,iR,iS,iT,iU,iV,iW,o,bL int32
var bM,ew,ab,ex,ey,bN,ez,iX,eA,iY,iZ,i0,bO,i1,i2,i3 int32
var eB,eC,bP,eD,eE,eF,eG,eH,eI,eJ,aD,aE,eK,s,H,I int32
var bQ,bR,eL,bS,bT,eM,i4,eN,aF,bU,eO,bV,bW,eP,i5,eQ int32
var aG,eR,i6,i7,i8,i9,ja,jb,jc,aH,p,bX,bY,eS,ac,eT int32
var eU,bZ,eV,jd,eW,je,jf,jg,b0,jh,ji,jj,eX,eY,b1,eZ int32
var jk,J,jl,jm,b2,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa int32
var fb,jn,fc,fd,fe,ff,fg,fh,K,L,fi,b3,fj,aI,jo,jp int32
var jq,jr,js,jt,b4,ju,jv,jw,jx,jy,jz,u,aJ,jA,jB,aK int32
var jC,aL,jD,ad,aM,jE,jF,jG,jH,b5,jI,j,jJ,aN,jK,i int32
var jL,fk,aO,fl,jM,jN,jO,jP,fm,b6,fn,jQ,jR,jS,jT,fo int32
var aP,jU,fp,ae,b7,b8,fq,b9,ca,fr,jV,fs,aQ,cb,ft,cc int32
var cd,fu,jW,fv,aR,jX,jY,jZ,fw,fx,fy,aS,fz,j0,j1,j2 int32
var j3,fA,fB,ce,k,y,E,t,cf,cg,fC,ch,ci,fD,j4,fE int32
var aT,cj,fF,ck,cl,fG,j5,fH,aU,fI,j6,j7,j8,cm,fJ,cn int32
var co,fK,j9,fL,aV,cp,fM,cq,cr,fN,ka,fO,N,fP,cs,ct int32
var fQ,cu,cv,fR,kb,fS,aW,af,ag,fT,kc,kd,ke,aX,aY,kf int32
var z,A,B,fU,fV,kg,kh,ki,O,P,fW,ah,fX,kj,kk,kl int32
var km,fY,kn,fZ,f0,f1,f2,ko,Q,R,kp,f3,kq,f4,kr,ks int32
var f5,kt,ai,ku,cw,kv,kw,kx,cx,ky,kz,f6,S,C,f7,kA int32
var kB,kC,kD,f8,kE,kF,kG,F,kH,kI,kJ,f9,ga,gb,cy,kK int32
var gc,kL,kM,kN,aZ,gd,kO,kP,kQ,kR,kS,kT,kU,cz,ge,a0 int32
var G,gf,cA,cB,gg,kV,gh,a1,gi,kW,kX,kY,a2,kZ,k0,k1 int32
var k2,a3,k3,h,k4,k5,k6,k7,k8,k9,gj,la,lb,lc,ld,le int32
var gk,gl,gm,gn,gp,gq,lf,lg,lh,li,lj,lk,ll,lm,ln,lo int32
var lp,lq,lr,ls,lt,a4,aj,lu,f,gr,d int32
var cC,cD,cE int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gN,gS,gV,gZ,hr,hT,h0,h4,h8,ie,ik,im,ir,iw,iB,iD
_,_,_,_,_,_,_,_=jr,jx,k8,ld,li,ll,lp,ls
gs=m.G0
gt=m.G4
if gs-gt<65536{goto al
}
gu=m.G0
b=gu-256
m.G0=b
if l1==0{goto am
}
c=l1
an:cF= *_i32(a,uint32(l0)+4)
if cF!=0{goto ao
}
e=1
ap:q=0
cG= *_i32(a,uint32(c)+4)
switch cG-1{case 0:goto aq
case 1:goto ar
case 2,3:goto as
case 4:goto at
case 5:goto au
case 6:goto av
case 7:goto aw
case 8,10,12:goto ax
case 9,11,13,14,15,16,18,19:f=q
goto c
case 17:goto ay
default:}
ek=8968528
*_i32(a,uint32(b)+4)=ek
*_i32(a,uint32(b))=cG
Fn15604(m,l0,0,1954,ek,9741763,b)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
d= -1
b:m.G0=b+256
return d
al:base.Wasm_trap_unreachable()
for{}
am:d=0
goto b
az:d=f
goto b
ao:gv= *_i32(a,uint32(l0)+8)
gw= *_i32(a,uint32(c)+20)
gx=m.T0[cF].(func(*base.Module,int32,int32,int32)int32)(m,gv,c,gw)
a=m.M
gy=m.ExcPending
if gy==0{e=gx
goto ap
}
a:return 0
c:gr= *_i32(a,uint32(c)+24)
if gr==0{d=f
goto b
}
if 0<=f{c=gr
goto an
}
goto az
p:jH= *_i32(a,uint32(c)+4)
if jH!=1{goto aA
}
j=Fn15472(m,0,10387)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
if j==0{goto aB
}
i=0
jL= *_i32(a,uint32(l0)+32)
switch jL{case 0:goto aC
case 1:goto aD
case 2:goto aE
default:h=i
}
d:Fn15481(m,j,10388,l0)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
Fn15376(m,h)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
Fn15476(m,j)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
if e==0{goto R
}
k7= *_i32(a,uint32(l0)+16)
k8=Fn15573(m,k7,9358281)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
R:gj= *_i32(a,uint32(c)+12)
if gj==0{goto S
}
la=Fn15605(m,l0,gj)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
if 0<=la{goto S
}
d= -1
goto b
T:ad= *_i32(a,uint32(l0)+28)
if ad==0{goto aF
}
jF= *_i32(a,uint32(ad)+8)
*_i32(a,uint32(ad)+4)=jF
jG= *_i32(a,uint32(ad))
*_i32(a,uint32(ad)+8)=jG
goto p
i:Fn15476(m,aL)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
if e==0{goto p
}
goto T
q: *_i32(a,uint32(l0)+40)=2
aK=0
Fn15147(m,aK,aK,aK,21,aK)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
aL=g
goto i
e: *_i32(a,uint32(l0)+40)=2
aJ=0
Fn15147(m,aJ,aJ,aJ,21,aJ)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
Fn15476(m,u)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
goto T
U:em= *_i32(a,uint32(c)+36)
if em==0{goto aG
}
x=em
bE=dy
aH:bF= *_i32(a,uint32(x)+12)
ep=8792038
if bF==ep{goto aI
}
if bF==0{goto aJ
}
bG=bF
bH=ep
aK:eq=int32(*_u8(a,uint32(bG)))
iO=int32(*_u8(a,uint32(bH)))
if eq!=iO{goto aL
}
er=1
if eq!=0{bG=bG+er
bH=bH+er
goto aK
}
aB=1
r:if aB!=0{goto aM
}
aN:if e==0{goto j
}
ev= *_i32(a,uint32(l0)+4)
if ev!=0{goto aO
}
aP:iT= *_i32(a,uint32(l0)+28)
iU=Fn15612(m,iT,x,l0)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
if iU!=0{goto V
}
Fn15475(m,g,x)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
V:o= *_i32(a,uint32(l0)+28)
if o==0{goto j
}
bL= *_i32(a,uint32(o)+20)
bM= *_i32(a,uint32(o)+16)
if bM==0{goto aQ
}
if bL==0{goto j
}
ew=bL
aR:ab= *_i32(a,uint32(o)+12)
ex= *_i32(a,uint32(o))
if ab<=ex{goto aS
}
eB=ew
eC=bM
bP=ex
aT: *_i32(a,uint32(o))=bP+1
eD=bP<<2
*_i32(a,uint32(eB+eD))=c
*_i32(a,uint32(eD+eC))=x
j:eE= *_i32(a,uint32(x)+12)
if eE==0{goto aU
}
eF=Fn37997(m,eE)
a=m.M
eG=0
if eG<eF{goto aV
}
eH=eG
aW:eI=eH
aX:if eI!=0{goto aY
}
eJ=1
aZ:aD=eJ
aE=bE
W:eK= *_i32(a,uint32(c)+44)
if eK!=0{goto a0
}
b3=aD
fj=aE
a1:aI=0
if(base.B2i32(e==aI)|base.B2i32(fj==aI)|base.B2i32(b3!=aI)|bD)&1==aI{goto a2
}
b4=0
if base.B2i32(b3==b4)&base.B2i32(e!=b4)&bD==b4{goto s
}
cE=0
*_i64(a,uint32(b)+248)=cE
*_i64(a,uint32(b)+240)=cE
*_i64(a,uint32(b)+232)=cE
ju= *_i32(a,uint32(l0)+28)
jv=Fn15608(m,ju,b+232)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
if jv!=0{goto s
}
jx=Fn15609(m,b+232,l0)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
s:Fn15481(m,g,10386,l0)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
aL=g
goto i
X:el=0
aA=el
bD=el
goto U
a3: *_i32(a,uint32(l0)+40)=2
az=0
Fn15147(m,az,az,az,21,az)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
d= -1
goto b
au:ej=8968528
*_i32(a,uint32(b)+228)=ej
*_i32(a,uint32(b)+224)=9306370
Fn15604(m,l0,0,1953,ej,9741645,b+224)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
d= -1
goto b
at:ei=8968528
*_i32(a,uint32(b)+212)=ei
*_i32(a,uint32(b)+208)=9306642
Fn15604(m,l0,0,1953,ei,9741645,b+208)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
d= -1
goto b
ay:eh=8968528
*_i32(a,uint32(b)+196)=eh
*_i32(a,uint32(b)+192)=9263520
Fn15604(m,l0,0,1953,eh,9741645,b+192)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
d= -1
goto b
ar:eg=8968528
*_i32(a,uint32(b)+180)=eg
*_i32(a,uint32(b)+176)=9306662
Fn15604(m,l0,0,1953,eg,9741645,b+176)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
d= -1
goto b
ax:ef= *_i32(a,uint32(c)+12)
if ef==0{f=q
goto c
}
*_i64(a,uint32(l0)+20)=4294967296
iF=Fn15605(m,l0,ef)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
f=iF
goto c
aw:if e==0{f=q
goto c
}
io= *_i32(a,uint32(l0)+12)
if io==0{f=q
goto c
}
ip= *_i32(a,uint32(l0)+16)
iq= *_i32(a,uint32(l0)+20)
if iq==2{goto a4
}
ec=9510581
a5:ir=Fn15573(m,ip,ec)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
ed= *_i32(a,uint32(c)+40)
if ed!=0{goto a6
}
a7:ee= *_i32(a,uint32(l0)+16)
iA= *_i32(a,uint32(l0)+20)
if iA==0{goto a8
}
iD=Fn15573(m,ee,9357934)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
f=q
goto c
av:if e==0{f=q
goto c
}
hY= *_i32(a,uint32(l0)+16)
hZ= *_i32(a,uint32(l0)+20)
if hZ==2{goto a9
}
d9=9335456
ba:h0=Fn15573(m,hY,d9)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
h2= *_i32(a,uint32(l0)+16)
h3= *_i32(a,uint32(c)+8)
h4=Fn15573(m,h2,h3)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
ea= *_i32(a,uint32(c)+40)
if ea==0{goto Y
}
h6=int32(*_u8(a,uint32(ea)))
if h6==0{goto Y
}
h7= *_i32(a,uint32(l0)+16)
h8=Fn15573(m,h7,9718121)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
ia= *_i32(a,uint32(c)+40)
bB=Fn15611(m,ia,2)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
if bB==0{goto bb
}
id= *_i32(a,uint32(l0)+16)
ie=Fn15573(m,id,bB)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
ih= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[ih].(func(*base.Module,int32))(m,bB)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
Y:eb= *_i32(a,uint32(l0)+16)
ij= *_i32(a,uint32(l0)+20)
if ij==0{goto bc
}
im=Fn15573(m,eb,9357749)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
f=q
goto c
as:if e==0{f=q
goto c
}
d6= *_i32(a,uint32(c)+40)
if d6==0{f=q
goto c
}
aa=Fn15611(m,d6,3)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
if aa!=0{goto bd
}
*_i32(a,uint32(l0)+40)=2
aw=0
Fn15147(m,aw,aw,aw,21,aw)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
if aa!=0{goto be
}
d8= -1
bf:f=d8
goto c
aq:cH= *_i32(a,uint32(c)+48)
if cH!=0{goto bg
}
bh:am= *_i32(a,uint32(l0)+28)
if am==0{goto bi
}
gJ= *_i32(a,uint32(am)+8)
gK= *_i32(a,uint32(am))
gL= *_i32(a,uint32(am)+4)
cY=gK
cZ=gJ
c0=gL
bj:if e==0{goto bk
}
c1= *_i32(a,uint32(l0)+24)
if c1!=0{goto bl
}
bm:gM= *_i32(a,uint32(l0)+16)
gN=Fn15573(m,gM,9359045)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
c2= *_i32(a,uint32(c)+36)
if c2==0{goto Z
}
c3= *_i32(a,uint32(c2)+12)
if c3==0{goto bn
}
c4=Fn37997(m,c3)
a=m.M
c5=0
if c5<c4{goto bo
}
c6=c5
bp:c7=c6
bq:if c7<=0{goto Z
}
gP= *_i32(a,uint32(l0)+16)
gQ= *_i32(a,uint32(c)+36)
gR= *_i32(a,uint32(gQ)+12)
gS=Fn15573(m,gP,gR)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU= *_i32(a,uint32(l0)+16)
gV=Fn15573(m,gU,9362624)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
Z:gX= *_i32(a,uint32(l0)+16)
gY= *_i32(a,uint32(c)+8)
gZ=Fn15573(m,gX,gY)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
a5=c1
br:c8= *_i32(a,uint32(c)+4)
g1= *_i32(a,uint32(l0)+32)
if g1!=1{goto bs
}
if c8!=1{goto bt
}
g=Fn15472(m,0,10385)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if g==0{goto bu
}
dy=0
dz= *_i32(a,uint32(l0)+36)
if dz==dy{goto X
}
dA= *_i32(a,uint32(dz))
if dA==0{goto X
}
dB=0
v=dA
bk=4
X=dB
dC=dB
bv:dD=8497076
if v==dD{goto bw
}
if v==0{goto bx
}
bl=v
bm=dD
by:dE=int32(*_u8(a,uint32(bl)))
hx=int32(*_u8(a,uint32(bm)))
if dE!=hx{goto bz
}
dF=1
if dE!=0{bl=bl+dF
bm=bm+dF
goto by
}
as=1
t:if as==0{goto bA
}
bB:dJ=0
bp=1
bC:w=Fn15433(m,c,dJ)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
if w==0{Z=X
goto u
}
bq= *_i32(a,uint32(w)+12)
dK=8792038
if bq==dK{goto bD
}
if bq==0{goto bE
}
br=bq
bs=dK
bF:dL=int32(*_u8(a,uint32(br)))
hA=int32(*_u8(a,uint32(bs)))
if dL!=hA{goto bG
}
dM=1
if dL!=0{br=br+dM
bs=bs+dM
goto bF
}
au=1
v:if au!=0{goto bH
}
bI:dQ= *_i32(a,uint32(l0)+4)
if dQ!=0{goto bJ
}
bK:hF= *_i32(a,uint32(l0)+28)
hG=Fn15608(m,hF,w)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
if e==0{goto k
}
n= *_i32(a,uint32(l0)+28)
if n==0{goto k
}
bw= *_i32(a,uint32(n)+20)
bx= *_i32(a,uint32(n)+16)
if bx==0{goto bL
}
if bw==0{goto k
}
dR=bw
bM:Y= *_i32(a,uint32(n)+12)
dS= *_i32(a,uint32(n))
if Y<=dS{goto bN
}
dW=dR
dX=bx
bA=dS
bO: *_i32(a,uint32(n))=bA+1
dY=bA<<2
*_i32(a,uint32(dW+dY))=c
*_i32(a,uint32(dY+dX))=w
k:if hG==0{goto bP
}
bQ:dZ= *_i32(a,uint32(w)+12)
if dZ==0{goto bR
}
d0=Fn37997(m,dZ)
a=m.M
d1=0
if d1<d0{goto bS
}
d2=d1
bT:d3=d2
bU:if d3!=0{goto bV
}
d4=1
bW:Z=d4
u:hQ= *_i32(a,uint32(l0)+36)
d5= *_i32(a,uint32(hQ+bk))
if d5!=0{v=d5
bk=bk+4
X=Z
dC=bp
goto bv
}
aA=Z
bD=base.B2i32(bp!=0)
goto U
bg:ak=cH
bX:cI= *_i32(a,uint32(ak)+8)
if cI==0{goto bY
}
cJ=Fn37997(m,cI)
a=m.M
cK=0
if cK<cJ{goto bZ
}
cL=cK
b0:cM=cL
b1:if 0<cM{goto b2
}
b3:cW= *_i32(a,uint32(ak))
if cW!=0{ak=cW
goto bX
}
goto bh
bY:cM=0
goto b1
bZ:cL=cJ
goto b0
b2:gz= *_i32(a,uint32(ak)+8)
gA=Fn15448(m,gz,b+232)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
cN= *_i32(a,uint32(b)+232)
if cN==0{goto b4
}
cP= *_i32(a,uint32(cN))
if cP==0{goto b5
}
cQ=Fn37997(m,cP)
a=m.M
cR=0
if cR<cQ{goto b6
}
cS=cR
b7:cT=cS
b8:cU= *_i32(a,uint32(b)+232)
if cT==0{goto b9
}
Fn15450(m,cU)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto b3
b4:cO= -1
if gA<0{goto ca
}
*_i32(a,uint32(b)+144)=8814527
Fn15604(m,l0,c,91,0,8635152,b+144)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
d=cO
goto b
ca: *_i32(a,uint32(l0)+40)=2
al=0
Fn15147(m,al,al,al,21,al)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
d=cO
goto b
b5:cT=0
goto b8
b6:cS=cQ
goto b7
b9:cV= *_i32(a,uint32(cU))
*_i32(a,uint32(b)+160)=cV
Fn15604(m,l0,0,1955,cV,9741675,b+160)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
gF= *_i32(a,uint32(b)+232)
Fn15450(m,gF)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
d= -1
goto b
bi:T=0
*_i32(a,uint32(b)+128)=T
Fn15604(m,T,T,115,T,9726295,b+128)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
cX=0
cY=T
cZ=cX
c0=cX
goto bj
bk:a5=0
goto br
bl: *_i64(a,uint32(l0)+20)=1
goto bm
bn:c7=0
goto bq
bo:c6=c4
goto bp
bs:if c8!=1{goto cb
}
D=Fn15472(m,0,10385)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
if D==0{goto a3
}
an=0
ao=c
cc:g4= *_i32(a,uint32(ao)+4)
if g4==1{goto cd
}
dx=an
ce:if e==0{goto w
}
if dx!=0{goto w
}
cC=0
*_i64(a,uint32(b)+248)=cC
*_i64(a,uint32(b)+240)=cC
*_i64(a,uint32(b)+232)=cC
ho= *_i32(a,uint32(l0)+28)
hp=Fn15608(m,ho,b+232)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if hp!=0{goto w
}
hr=Fn15609(m,b+232,l0)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
w:Fn15481(m,D,10386,l0)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
aL=D
goto i
cb:a6=0
*_i32(a,uint32(b)+112)=a6
Fn15604(m,l0,a6,115,a6,9726295,b+112)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
d= -1
goto b
cd:c9= *_i32(a,uint32(ao)+48)
if c9!=0{goto cf
}
bi=an
cg:dw= *_i32(a,uint32(ao)+20)
if dw!=0{an=bi
ao=dw
goto cc
}
dx=bi
goto ce
cf:r=c9
U=an
ch:g5= *_i32(a,uint32(r)+12)
g6=Fn15433(m,c,g5)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if g6!=r{W=U
goto x
}
a7= *_i32(a,uint32(r)+12)
da=8792038
if a7==da{goto ci
}
if a7==0{goto cj
}
a8=a7
a9=da
ck:db=int32(*_u8(a,uint32(a8)))
g8=int32(*_u8(a,uint32(a9)))
if db!=g8{goto cl
}
dc=1
if db!=0{a8=a8+dc
a9=a9+dc
goto ck
}
ap=1
y:if ap!=0{goto cm
}
cn:dg= *_i32(a,uint32(l0)+4)
if dg!=0{goto co
}
cp:hd= *_i32(a,uint32(l0)+28)
he=Fn15608(m,hd,r)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if e==0{goto l
}
l= *_i32(a,uint32(l0)+28)
if l==0{goto l
}
bd= *_i32(a,uint32(l)+20)
be= *_i32(a,uint32(l)+16)
if be==0{goto cq
}
if bd==0{goto l
}
dh=bd
cr:V= *_i32(a,uint32(l)+12)
di= *_i32(a,uint32(l))
if V<=di{goto cs
}
dm=be
dn=dh
bh=di
ct: *_i32(a,uint32(l))=bh+1
do=bh<<2
*_i32(a,uint32(dn+do))=c
*_i32(a,uint32(do+dm))=r
l:if he==0{goto cu
}
cv:dp= *_i32(a,uint32(r)+12)
if dp==0{goto cw
}
dq=Fn37997(m,dp)
a=m.M
dr=0
if dr<dq{goto cx
}
ds=dr
cy:dt=ds
cz:if dt!=0{goto cA
}
du=1
cB:W=du
x:dv= *_i32(a,uint32(r))
if dv!=0{r=dv
U=W
goto ch
}
bi=W
goto cg
ci:ap=1
goto y
cj:ap=0
goto y
cl:ap=0
goto y
cm:ba= *_i32(a,uint32(r)+8)
dd=8994066
if ba==dd{goto cC
}
if ba==0{goto cD
}
bb=ba
bc=dd
cE:de=int32(*_u8(a,uint32(bb)))
g9=int32(*_u8(a,uint32(bc)))
if de!=g9{goto cF
}
df=1
if de!=0{bb=bb+df
bc=bc+df
goto cE
}
aq=1
z:if aq!=0{W=U
goto x
}
goto cn
cC:aq=1
goto z
cD:aq=0
goto z
cF:aq=0
goto z
co:ha= *_i32(a,uint32(l0)+8)
hb=m.T0[dg].(func(*base.Module,int32,int32,int32)int32)(m,ha,r,c)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if hb==0{W=U
goto x
}
goto cp
cq:if bd!=0{goto l
}
dh=0
goto cr
cs:if V<=0{goto cG
}
if 268435455<uint32(V){u=D
goto e
}
dj=1
bf=int32(uint32(V+dj)>>(uint(dj)%32))+V
cH:dk=bf<<2
hg= *(*int32)(unsafe.Add(a,_consts[18]))
dl=m.T0[hg].(func(*base.Module,int32,int32)int32)(m,be,dk)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
if dl==0{u=D
goto e
}
*_i32(a,uint32(l)+16)=dl
hi= *_i32(a,uint32(l)+20)
hj= *(*int32)(unsafe.Add(a,_consts[18]))
bg=m.T0[hj].(func(*base.Module,int32,int32)int32)(m,hi,dk)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
if bg==0{u=D
goto e
}
*_i32(a,uint32(l)+12)=bf
*_i32(a,uint32(l)+20)=bg
hl= *_i32(a,uint32(l))
hm= *_i32(a,uint32(l)+16)
dm=hm
dn=bg
bh=hl
goto ct
cG:bf=16
goto cH
cu:Fn15475(m,D,r)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
goto cv
cw:dt=0
goto cz
cx:ds=dq
goto cy
cA:du=U
goto cB
bt:bj=0
*_i32(a,uint32(b)+96)=bj
Fn15604(m,l0,bj,115,bj,9726295,b+96)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
d= -1
goto b
bu: *_i32(a,uint32(l0)+40)=2
ar=0
Fn15147(m,ar,ar,ar,21,ar)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
d= -1
goto b
bw:as=1
goto t
bx:as=0
goto t
bz:as=0
goto t
bA:dG=9844351
if v==dG{goto cI
}
if v==0{goto cJ
}
bn=v
bo=dG
cK:dH=int32(*_u8(a,uint32(bn)))
hy=int32(*_u8(a,uint32(bo)))
if dH!=hy{goto cL
}
dI=1
if dH!=0{bn=bn+dI
bo=bo+dI
goto cK
}
at=1
A:if at==0{dJ=v
bp=dC
goto bC
}
goto bB
cI:at=1
goto A
cJ:at=0
goto A
cL:at=0
goto A
bD:au=1
goto v
bE:au=0
goto v
bG:au=0
goto v
bH:bt= *_i32(a,uint32(w)+8)
dN=8994066
if bt==dN{goto cM
}
if bt==0{goto cN
}
bu=bt
bv=dN
cO:dO=int32(*_u8(a,uint32(bu)))
hB=int32(*_u8(a,uint32(bv)))
if dO!=hB{goto cP
}
dP=1
if dO!=0{bu=bu+dP
bv=bv+dP
goto cO
}
av=1
B:if av!=0{Z=X
goto u
}
goto bI
cM:av=1
goto B
cN:av=0
goto B
cP:av=0
goto B
bJ:hC= *_i32(a,uint32(l0)+8)
hD=m.T0[dQ].(func(*base.Module,int32,int32,int32)int32)(m,hC,w,c)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
if hD==0{Z=X
goto u
}
goto bK
bL:if bw!=0{goto k
}
dR=0
goto bM
bN:if Y<=0{goto cQ
}
if 268435455<uint32(Y){u=g
goto e
}
dT=1
by=int32(uint32(Y+dT)>>(uint(dT)%32))+Y
cR:dU=by<<2
hI= *(*int32)(unsafe.Add(a,_consts[18]))
dV=m.T0[hI].(func(*base.Module,int32,int32)int32)(m,bx,dU)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
if dV==0{u=g
goto e
}
*_i32(a,uint32(n)+16)=dV
hK= *_i32(a,uint32(n)+20)
hL= *(*int32)(unsafe.Add(a,_consts[18]))
bz=m.T0[hL].(func(*base.Module,int32,int32)int32)(m,hK,dU)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if bz==0{u=g
goto e
}
*_i32(a,uint32(n)+12)=by
*_i32(a,uint32(n)+20)=bz
hN= *_i32(a,uint32(n))
hO= *_i32(a,uint32(n)+16)
dW=bz
dX=hO
bA=hN
goto bO
cQ:by=16
goto cR
bP:Fn15475(m,g,w)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
goto bQ
bR:d3=0
goto bU
bS:d2=d0
goto bT
bV:d4=X
goto bW
bd:hS= *_i32(a,uint32(l0)+16)
hT=Fn15573(m,hS,aa)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
hV= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[hV].(func(*base.Module,int32))(m,aa)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
if aa!=0{goto cS
}
d7= -1
cT:f=d7
goto c
cS:d7=0
goto cT
be:d8=0
goto bf
a9:d9=9335455
goto ba
bb: *_i32(a,uint32(l0)+40)=2
ax=0
Fn15147(m,ax,ax,ax,21,ax)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
d= -1
goto b
bc:ik=Fn15573(m,eb,9790113)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
f=q
goto c
a4:ec=9510580
goto a5
a6:bC=Fn15611(m,ed,1)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
if bC==0{goto cU
}
iv= *_i32(a,uint32(l0)+16)
iw=Fn15573(m,iv,bC)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
iy= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[iy].(func(*base.Module,int32))(m,bC)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
goto a7
cU: *_i32(a,uint32(l0)+40)=2
ay=0
Fn15147(m,ay,ay,ay,21,ay)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
d= -1
goto b
a8:iB=Fn15573(m,ee,9790408)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
f=q
goto c
aG:en=1
eo=Fn15433(m,c,0)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
if eo==0{aD=aA
aE=en
goto W
}
x=eo
bE=en
goto aH
aI:aB=1
goto r
aJ:aB=0
goto r
aL:aB=0
goto r
aM:bI= *_i32(a,uint32(x)+8)
es=8994066
if bI==es{goto cV
}
if bI==0{goto cW
}
bJ=bI
bK=es
cX:et=int32(*_u8(a,uint32(bJ)))
iP=int32(*_u8(a,uint32(bK)))
if et!=iP{goto cY
}
eu=1
if et!=0{bJ=bJ+eu
bK=bK+eu
goto cX
}
aC=1
C:if aC!=0{aD=aA
aE=bE
goto W
}
goto aN
cV:aC=1
goto C
cW:aC=0
goto C
cY:aC=0
goto C
aO:iQ= *_i32(a,uint32(l0)+8)
iR=m.T0[ev].(func(*base.Module,int32,int32,int32)int32)(m,iQ,x,c)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
if iR==0{goto V
}
goto aP
aQ:if bL!=0{goto j
}
ew=0
goto aR
aS:if ab<=0{goto cZ
}
if 268435455<uint32(ab){u=g
goto e
}
ey=1
bN=int32(uint32(ab+ey)>>(uint(ey)%32))+ab
c0:ez=bN<<2
iX= *(*int32)(unsafe.Add(a,_consts[18]))
eA=m.T0[iX].(func(*base.Module,int32,int32)int32)(m,bM,ez)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
if eA==0{u=g
goto e
}
*_i32(a,uint32(o)+16)=eA
iZ= *_i32(a,uint32(o)+20)
i0= *(*int32)(unsafe.Add(a,_consts[18]))
bO=m.T0[i0].(func(*base.Module,int32,int32)int32)(m,iZ,ez)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
if bO==0{u=g
goto e
}
*_i32(a,uint32(o)+12)=bN
*_i32(a,uint32(o)+20)=bO
i2= *_i32(a,uint32(o)+16)
i3= *_i32(a,uint32(o))
eB=bO
eC=i2
bP=i3
goto aT
cZ:bN=16
goto c0
aU:eI=0
goto aX
aV:eH=eF
goto aW
aY:eJ=aA
goto aZ
a0:s=eK
H=aD
I=aE
c1:bQ= *_i32(a,uint32(s)+36)
if bQ==0{K=H
L=I
goto m
}
bR= *_i32(a,uint32(bQ)+12)
eL=8792038
if bR==eL{goto c2
}
if bR==0{goto c3
}
bS=bR
bT=eL
c4:eM=int32(*_u8(a,uint32(bS)))
i4=int32(*_u8(a,uint32(bT)))
if eM!=i4{goto c5
}
eN=1
if eM!=0{bS=bS+eN
bT=bT+eN
goto c4
}
aF=1
D:if aF!=0{goto c6
}
c7:eR= *_i32(a,uint32(l0)+4)
if eR!=0{goto c8
}
c9:i9= *_i32(a,uint32(l0)+28)
ja= *_i32(a,uint32(s)+36)
jb=Fn15612(m,i9,ja,l0)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
aH= *_i32(a,uint32(s)+36)
p= *_i32(a,uint32(l0)+28)
if p==0{J=aH
goto E
}
bX= *_i32(a,uint32(p)+20)
bY= *_i32(a,uint32(p)+16)
if bY==0{goto da
}
if bX==0{J=aH
goto E
}
eS=bX
db:ac= *_i32(a,uint32(p)+12)
eT= *_i32(a,uint32(p))
if ac<=eT{goto dc
}
eX=bY
eY=eS
b1=eT
dd:eZ=b1<<2
*_i32(a,uint32(eX+eZ))=aH
*_i32(a,uint32(p))=b1+1
*_i32(a,uint32(eY+eZ))=c
jk= *_i32(a,uint32(s)+36)
J=jk
E:if e==0{b2=J
goto aa
}
if jb!=0{b2=J
goto aa
}
Fn15475(m,g,J)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
jm= *_i32(a,uint32(s)+36)
b2=jm
aa:e0= *_i32(a,uint32(b2)+12)
if e0==0{goto de
}
e1=Fn37997(m,e0)
a=m.M
e2=0
if e2<e1{goto df
}
e3=e2
dg:e4=e3
dh:if e4!=0{goto di
}
e5=1
dj:K=e5
L=I
m:fi= *_i32(a,uint32(s)+24)
if fi!=0{s=fi
H=K
I=L
goto c1
}
b3=K
fj=L
goto a1
ab:e6= *_i32(a,uint32(s)+36)
if e6==0{K=H
L=I
goto m
}
e7= *_i32(a,uint32(e6)+12)
if e7==0{goto dk
}
e8=Fn37997(m,e7)
a=m.M
e9=0
if e9<e8{goto dl
}
fa=e9
dm:fb=fa
dn:if fb!=0{K=H
L=I
goto m
}
jn= *_i32(a,uint32(s)+36)
fc= *_i32(a,uint32(jn)+8)
if fc==0{goto do
}
fd=Fn37997(m,fc)
a=m.M
fe=0
if fe<fd{goto dp
}
ff=fe
dq:fg=ff
dr:if fg!=0{goto ds
}
fh=1
dt:K=H
L=fh
goto m
c2:aF=1
goto D
c3:aF=0
goto D
c5:aF=0
goto D
c6:bU= *_i32(a,uint32(bQ)+8)
eO=8994066
if bU==eO{goto du
}
if bU==0{goto dv
}
bV=bU
bW=eO
dw:eP=int32(*_u8(a,uint32(bV)))
i5=int32(*_u8(a,uint32(bW)))
if eP!=i5{goto dx
}
eQ=1
if eP!=0{bV=bV+eQ
bW=bW+eQ
goto dw
}
aG=1
F:if aG!=0{goto ab
}
goto c7
du:aG=1
goto F
dv:aG=0
goto F
dx:aG=0
goto F
c8:i6= *_i32(a,uint32(l0)+8)
i7=m.T0[eR].(func(*base.Module,int32,int32,int32)int32)(m,i6,s,c)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
if i7==0{goto ab
}
goto c9
da:if bX!=0{J=aH
goto E
}
eS=0
goto db
dc:if ac<=0{goto dy
}
if 268435455<uint32(ac){goto q
}
eU=1
bZ=int32(uint32(ac+eU)>>(uint(eU)%32))+ac
dz:eV=bZ<<2
jd= *(*int32)(unsafe.Add(a,_consts[18]))
eW=m.T0[jd].(func(*base.Module,int32,int32)int32)(m,bY,eV)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
if eW==0{goto q
}
*_i32(a,uint32(p)+16)=eW
jf= *_i32(a,uint32(p)+20)
jg= *(*int32)(unsafe.Add(a,_consts[18]))
b0=m.T0[jg].(func(*base.Module,int32,int32)int32)(m,jf,eV)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
if b0==0{goto q
}
*_i32(a,uint32(p)+12)=bZ
*_i32(a,uint32(p)+20)=b0
ji= *_i32(a,uint32(p))
jj= *_i32(a,uint32(p)+16)
eX=jj
eY=b0
b1=ji
goto dd
dy:bZ=16
goto dz
de:e4=0
goto dh
df:e3=e1
goto dg
di:e5=H
goto dj
dk:fb=0
goto dn
dl:fa=e8
goto dm
do:fg=0
goto dr
dp:ff=fd
goto dq
ds:fh=I
goto dt
a2:cD=0
*_i64(a,uint32(b)+248)=cD
*_i64(a,uint32(b)+240)=cD
*_i64(a,uint32(b)+232)=cD
jo= *_i32(a,uint32(l0)+28)
jp=Fn15612(m,jo,b+232,l0)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
if jp!=0{goto s
}
jr=Fn15609(m,b+232,l0)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
Fn15481(m,g,10386,l0)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
aL=g
goto i
aF:aM=0
*_i32(a,uint32(b)+80)=aM
Fn15604(m,aM,aM,115,aM,9726295,b+80)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
goto p
aA:b5=0
*_i32(a,uint32(b)+64)=b5
Fn15604(m,l0,b5,115,b5,9726295,b- -64)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
d= -1
goto b
aB: *_i32(a,uint32(l0)+40)=2
aN=0
Fn15147(m,aN,aN,aN,21,aN)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
d= -1
goto b
f:if Q==0{goto dA
}
f4=Q
dB:Fn15475(m,j,f4)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
dC:if R==0{goto dD
}
ai=R
dE:ku= *_i32(a,uint32(ai)+20)
if ku==0{goto dF
}
kw= *_i32(a,uint32(l0))
kx= *_i32(a,uint32(ai)+12)
cx=Fn15371(m,kw,kx,1)
a=m.M
ky=m.ExcPending
if ky!=0{goto a
}
if cx==0{goto g
}
kz= *_i32(a,uint32(ai)+20)
f6= *_i32(a,uint32(kz)+20)
if f6==0{G=cx
goto ac
}
S=f6
C=cx
dG:f7= *_i32(a,uint32(l0)+4)
if f7==0{a0=C
goto ad
}
kA= *_i32(a,uint32(l0)+8)
kB= *_i32(a,uint32(S)+20)
kC=m.T0[f7].(func(*base.Module,int32,int32,int32)int32)(m,kA,S,kB)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
if kC!=0{a0=C
goto ad
}
f8=Fn15437(m,S,8908005,8994066)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
if f8!=0{goto dH
}
cz=C
dI:ge= *_i32(a,uint32(S)+20)
if ge!=0{S=ge
C=cz
goto dG
}
a0=cz
ad:if a0!=0{G=a0
goto ac
}
gi=0
dJ:kW= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[kW].(func(*base.Module,int32))(m,gi)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
h=i
goto d
ae:Fn15475(m,j,f1)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
Q=f0
R=f2
goto f
af:fW= *_i32(a,uint32(c)+20)
if fW==0{Q=O
R=P
goto f
}
ah=fW
dK:fX= *_i32(a,uint32(l0)+4)
if fX==0{Q=O
R=P
goto f
}
kj= *_i32(a,uint32(l0)+8)
kk= *_i32(a,uint32(ah)+20)
kl=m.T0[fX].(func(*base.Module,int32,int32,int32)int32)(m,kj,ah,kk)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
if kl!=0{Q=O
R=P
goto f
}
fY=Fn15437(m,ah,8859716,8994066)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
if fY!=0{f0=O
f1=fY
f2=P
goto ae
}
fZ= *_i32(a,uint32(ah)+20)
if fZ!=0{ah=fZ
goto dK
}
Q=O
R=P
goto f
G:Fn15481(m,j,10388,l0)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
Fn15376(m,0)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
Fn15476(m,j)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
goto R
aE:fB= *_i32(a,uint32(c)+44)
if fB!=0{goto dL
}
fV=0
if e!=0{O=fV
P=fV
goto af
}
goto G
aD:fy= *_i32(a,uint32(c)+44)
if fy==0{h=i
goto d
}
aS=fy
dM:fz= *_i32(a,uint32(l0)+4)
if fz!=0{goto dN
}
dO:Fn15475(m,j,aS)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
dP:fA= *_i32(a,uint32(aS)+24)
if fA!=0{aS=fA
goto dM
}
h=i
goto d
aC:fk= *_i32(a,uint32(c)+44)
if fk!=0{goto dQ
}
dR:if e==0{goto G
}
b6= *_i32(a,uint32(c)+20)
if b6==0{h=i
goto d
}
fn= *_i32(a,uint32(l0)+4)
if fn==0{h=i
goto d
}
jQ= *_i32(a,uint32(l0)+8)
jR= *_i32(a,uint32(b6)+20)
jS=m.T0[fn].(func(*base.Module,int32,int32,int32)int32)(m,jQ,b6,jR)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
if jS!=0{h=i
goto d
}
fo= *_i32(a,uint32(c)+20)
if fo==0{h=i
goto d
}
aP=fo
dS:jU= *_i32(a,uint32(aP)+4)
if jU!=1{h=i
goto d
}
fp= *_i32(a,uint32(aP)+44)
if fp!=0{goto dT
}
dU:fx= *_i32(a,uint32(aP)+20)
if fx!=0{aP=fx
goto dS
}
h=i
goto d
dQ:aO=fk
dV:fl= *_i32(a,uint32(l0)+4)
if fl!=0{goto dW
}
dX:Fn15475(m,j,aO)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
dY:fm= *_i32(a,uint32(aO)+24)
if fm!=0{aO=fm
goto dV
}
goto dR
dW:jM= *_i32(a,uint32(l0)+8)
jN=m.T0[fl].(func(*base.Module,int32,int32,int32)int32)(m,jM,aO,c)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
if jN==0{goto dY
}
goto dX
dT:ae=fp
dZ:b7= *_i32(a,uint32(ae)+36)
if b7==0{goto n
}
b8= *_i32(a,uint32(b7)+12)
fq=8792038
if b8==fq{goto d0
}
if b8==0{goto d1
}
b9=b8
ca=fq
d2:fr=int32(*_u8(a,uint32(b9)))
jV=int32(*_u8(a,uint32(ca)))
if fr!=jV{goto d3
}
fs=1
if fr!=0{b9=b9+fs
ca=ca+fs
goto d2
}
aQ=1
H:if aQ==0{goto n
}
cb= *_i32(a,uint32(b7)+8)
ft=8994066
if cb==ft{goto d4
}
if cb==0{goto d5
}
cc=cb
cd=ft
d6:fu=int32(*_u8(a,uint32(cc)))
jW=int32(*_u8(a,uint32(cd)))
if fu!=jW{goto d7
}
fv=1
if fu!=0{cc=cc+fv
cd=cd+fv
goto d6
}
aR=1
I:if aR==0{goto n
}
jX=Fn15474(m,j,ae)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
if jX!=0{goto n
}
Fn15475(m,j,ae)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
n:fw= *_i32(a,uint32(ae)+24)
if fw!=0{ae=fw
goto dZ
}
goto dU
d0:aQ=1
goto H
d1:aQ=0
goto H
d3:aQ=0
goto H
d4:aR=1
goto I
d5:aR=0
goto I
d7:aR=0
goto I
dN:j0= *_i32(a,uint32(l0)+8)
j1=m.T0[fz].(func(*base.Module,int32,int32,int32)int32)(m,j0,aS,c)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
if j1==0{goto dP
}
goto dO
dL:ce=0
k=fB
y=ce
E=ce
t=ce
d8:if e==0{goto J
}
cf= *_i32(a,uint32(k)+36)
if cf==0{goto J
}
cg= *_i32(a,uint32(cf)+12)
fC=8792038
if cg==fC{goto d9
}
if cg==0{goto ea
}
ch=cg
ci=fC
eb:fD=int32(*_u8(a,uint32(ch)))
j4=int32(*_u8(a,uint32(ci)))
if fD!=j4{goto ec
}
fE=1
if fD!=0{ch=ch+fE
ci=ci+fE
goto eb
}
aT=1
K:if aT==0{goto J
}
cj= *_i32(a,uint32(cf)+8)
fF=8994066
if cj==fF{goto ed
}
if cj==0{goto ee
}
ck=cj
cl=fF
ef:fG=int32(*_u8(a,uint32(ck)))
j5=int32(*_u8(a,uint32(cl)))
if fG!=j5{goto eg
}
fH=1
if fG!=0{ck=ck+fH
cl=cl+fH
goto ef
}
aU=1
L:if aU!=0{goto eh
}
J:fI= *_i32(a,uint32(l0)+4)
if fI==0{aX=y
aY=t
goto o
}
j6= *_i32(a,uint32(l0)+8)
j7=m.T0[fI].(func(*base.Module,int32,int32,int32)int32)(m,j6,k,c)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
if j7!=0{aX=y
aY=t
goto o
}
z=y
A=E
B=t
h:fU= *_i32(a,uint32(k)+24)
if fU!=0{k=fU
y=z
E=A
t=B
goto d8
}
if e==0{goto G
}
if A!=0{f0=z
f1=A
f2=B
goto ae
}
O=z
P=B
goto af
o:Fn15475(m,j,k)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
z=aX
A=E
B=aY
goto h
eh:if E!=0{goto ag
}
cm= *_i32(a,uint32(k)+8)
fJ=8859716
if cm==fJ{goto ei
}
if cm==0{goto ej
}
cn=cm
co=fJ
ek:fK=int32(*_u8(a,uint32(cn)))
j9=int32(*_u8(a,uint32(co)))
if fK!=j9{goto el
}
fL=1
if fK!=0{cn=cn+fL
co=co+fL
goto ek
}
aV=1
M:if aV==0{goto ag
}
z=y
A=k
B=t
goto h
d9:aT=1
goto K
ea:aT=0
goto K
ec:aT=0
goto K
ed:aU=1
goto L
ee:aU=0
goto L
eg:aU=0
goto L
ag:if y==0{goto em
}
if t!=0{af=y
ag=t
goto ah
}
cs=y
en:ct= *_i32(a,uint32(k)+8)
fQ=8908005
if ct==fQ{goto eo
}
if ct==0{goto ep
}
cu=ct
cv=fQ
eq:fR=int32(*_u8(a,uint32(cu)))
kb=int32(*_u8(a,uint32(cv)))
if fR!=kb{goto er
}
fS=1
if fR!=0{cu=cu+fS
cv=cv+fS
goto eq
}
aW=1
N:if aW!=0{goto es
}
af=cs
ag=0
ah:fT= *_i32(a,uint32(l0)+4)
if fT==0{aX=af
aY=ag
goto o
}
kc= *_i32(a,uint32(l0)+8)
kd=m.T0[fT].(func(*base.Module,int32,int32,int32)int32)(m,kc,k,c)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
if kd==0{z=af
A=E
B=ag
goto h
}
aX=af
aY=ag
goto o
ei:aV=1
goto M
ej:aV=0
goto M
el:aV=0
goto M
ai:if N!=0{goto et
}
af=0
ag=t
goto ah
em:cp= *_i32(a,uint32(k)+8)
fM=8995086
if cp==fM{goto eu
}
if cp==0{goto ev
}
cq=cp
cr=fM
ew:fN=int32(*_u8(a,uint32(cq)))
ka=int32(*_u8(a,uint32(cr)))
if fN!=ka{goto ex
}
fO=1
if fN!=0{cq=cq+fO
cr=cr+fO
goto ew
}
N=1
O:if N!=0{goto ai
}
if t!=0{goto ai
}
if N!=0{goto ey
}
fP=0
ez:cs=fP
goto en
eu:N=1
goto O
ev:N=0
goto O
ex:N=0
goto O
ey:fP=k
goto ez
eo:aW=1
goto N
ep:aW=0
goto N
er:aW=0
goto N
es:z=cs
A=E
B=k
goto h
et:z=k
A=E
B=t
goto h
dA:kp= *_i32(a,uint32(c)+20)
f3=Fn15615(m,l0,kp,8995086)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
if f3==0{goto dC
}
f4=f3
goto dB
dD:ks= *_i32(a,uint32(c)+20)
f5=Fn15615(m,l0,ks,8908005)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
if f5==0{h=i
goto d
}
ai=f5
goto dE
dF:cw=0
*_i32(a,uint32(b)+32)=cw
Fn15604(m,l0,cw,115,cw,9726295,b+32)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
h=i
goto d
g: *_i32(a,uint32(l0)+40)=2
a3=0
Fn15147(m,a3,a3,a3,21,a3)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
h=i
goto d
eA:kY= *_i32(a,uint32(ai)+36)
a2=Fn15374(m,0,kY,8908005,G)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
k0= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[k0].(func(*base.Module,int32))(m,G)
a=m.M
k1=m.ExcPending
if k1!=0{goto a
}
if a2==0{goto g
}
Fn15475(m,j,a2)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
*_i32(a,uint32(a2)+24)=0
h=a2
goto d
ac:gf=9844351
if G==gf{goto eB
}
if G==0{goto eC
}
cA=G
cB=gf
eD:gg=int32(*_u8(a,uint32(cA)))
kV=int32(*_u8(a,uint32(cB)))
if gg!=kV{goto eE
}
gh=1
if gg!=0{cA=cA+gh
cB=cB+gh
goto eD
}
a1=1
P:if a1==0{goto eA
}
gi=G
goto dJ
dH:kF= *_i32(a,uint32(l0))
kG= *_i32(a,uint32(f8)+12)
F=Fn15371(m,kF,kG,1)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
if F==0{goto eF
}
if F==0{goto eG
}
f9=Fn37997(m,F)
a=m.M
ga=0
if ga<f9{goto eH
}
gb=ga
eI:cy=gb
eJ:if cy<2{aZ=F
goto Q
}
kK=int32(*_u8(a,uint32(F+cy-2)))
if kK!=46{aZ=F
goto Q
}
gc=Fn15592(m,F,9440401)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if gc!=0{aZ=gc
goto Q
}
kM= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[kM].(func(*base.Module,int32))(m,C)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
goto g
eF:kI= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[kI].(func(*base.Module,int32))(m,C)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
goto g
Q:gd=Fn15467(m,C,aZ,b+232)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
kP= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[kP].(func(*base.Module,int32))(m,aZ)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
kR= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[kR].(func(*base.Module,int32))(m,C)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
if gd!=0{goto eK
}
kU= *_i32(a,uint32(b)+232)
cz=kU
goto dI
eG:cy=0
goto eJ
eH:gb=f9
goto eI
eK:if gd<0{goto g
}
*_i32(a,uint32(b)+48)=8814475
Fn15604(m,l0,S,91,0,8635152,b+48)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
h=i
goto d
eB:a1=1
goto P
eC:a1=0
goto P
eE:a1=0
goto P
S:if e==0{goto aj
}
lc= *_i32(a,uint32(l0)+16)
ld=Fn15573(m,lc,9437774)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
gk= *_i32(a,uint32(c)+36)
if gk==0{goto ak
}
gl= *_i32(a,uint32(gk)+12)
if gl==0{goto eL
}
gm=Fn37997(m,gl)
a=m.M
gn=0
if gn<gm{goto eM
}
gp=gn
eN:gq=gp
eO:if gq<=0{goto ak
}
lf= *_i32(a,uint32(l0)+16)
lg= *_i32(a,uint32(c)+36)
lh= *_i32(a,uint32(lg)+12)
li=Fn15573(m,lf,lh)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
lk= *_i32(a,uint32(l0)+16)
ll=Fn15573(m,lk,9362624)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
ak:ln= *_i32(a,uint32(l0)+16)
lo= *_i32(a,uint32(c)+8)
lp=Fn15573(m,ln,lo)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
lr= *_i32(a,uint32(l0)+16)
ls=Fn15573(m,lr,9358281)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
if a5==0{goto aj
}
*_i32(a,uint32(l0)+20)=2
*_i32(a,uint32(l0)+24)=a5
aj:a4= *_i32(a,uint32(l0)+28)
if a4==0{goto eP
}
*_i32(a,uint32(a4)+8)=cZ
*_i32(a,uint32(a4)+4)=c0
*_i32(a,uint32(a4))=cY
f=0
goto c
eL:gq=0
goto eO
eM:gp=gm
goto eN
eP:aj=0
*_i32(a,uint32(b)+16)=aj
Fn15604(m,aj,aj,115,aj,9726295,b+16)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
f=aj
goto c
}
func Fn20599(m*base.Module,l0 int32,l1 int32,l2 int32){e:=m.M
var kn,ko,J,x,kp,kq,kr,ks,kt,ku,kv,kw,kx,ky,D,y int32
var z,A,B,C,E,F,G,K,f,g,h,i,j,k,l,n int32
var a,o,p,q,r,s,b,t,c,u,v,w,H,I,L,N int32
var O,P,Q,R,S,d,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK int32
var bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg int32
var ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw int32
var cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM int32
var cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2 int32
var c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di int32
var dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy int32
var dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO int32
var dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4 int32
var d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek int32
var el,em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA int32
var eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ int32
var eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6 int32
var e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,fm int32
var fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC int32
var fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS int32
var fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8 int32
var f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp int32
var gq,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF int32
var gG,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV int32
var gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb int32
var hc,hd,he,hf,hg,hh,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr int32
var hs,ht,hu,hv,hw,hx,hy,hz,hA,hB,hC,hD,hE,hF,hG,hH int32
var hI,hJ,hK,hL,hM,hN,hO,hP,hQ,hR,hS,hT,hU,hV,hW,hX int32
var hY,hZ,h0,h1,h2,h3,h4,h5,h6,h7,h8,h9,ia,ib,ic,id int32
var ie,ig,ih,ii,ij,ik,il,im,in,io,ip,iq,ir,is,it,iu int32
var iv,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG,iH,iI,iJ,iK int32
var iL,iM,iN,iO,iP,iQ,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0 int32
var i1,i2,i3,i4,i5,i6,i7,i8,i9,ja,jb,jc,jd,je,jf,jg int32
var jh,ji,jj,jk,jl,jm,jn,jo,jp,jq,jr,js,jt,ju,jv,jw int32
var jx,jy,jz,jA,jB,jC,jD,jE,jF,jG,jH,jI,jJ,jK,jL,jM int32
var jN,jO,jP,jQ,jR,jS,jT,jU,jV,jW,jX,jY,jZ,j0,j1,j2 int32
var j3,j4,j5,j6,j7,j8,j9,ka,kb,kc,kd,ke,kf,kg,kh,ki int32
var kj,kk,kl,km int32
kn= *(*int32)(unsafe.Add(e,uint32(l0)+44))
ko= *(*int32)(unsafe.Add(e,uint32(l0)+40))
J=64
if uint32(J)<=uint32(l2){x=J
}else{x=l2
}
kp= *(*int32)(unsafe.Add(e,uint32(l0)+32))
kq= *(*int32)(unsafe.Add(e,uint32(l0)+28))
kr= *(*int32)(unsafe.Add(e,uint32(l0)+24))
ks= *(*int32)(unsafe.Add(e,uint32(l0)+20))
kt= *(*int32)(unsafe.Add(e,uint32(l0)+16))
ku= *(*int32)(unsafe.Add(e,uint32(l0)+12))
kv= *(*int32)(unsafe.Add(e,uint32(l0)+8))
kw= *(*int32)(unsafe.Add(e,uint32(l0)+4))
kx= *(*int32)(unsafe.Add(e,uint32(l0)))
ky= *(*int32)(unsafe.Add(e,uint32(l0)+36))
D=kw
y=kq
z=kr
A=ks
B=kt
C=0
E=ku
F=kv
G=kx
K=ky
for{f=l1+C
g= *(*int32)(unsafe.Add(e,uint32(f+60)))
h= *(*int32)(unsafe.Add(e,uint32(f+56)))
i= *(*int32)(unsafe.Add(e,uint32(f+52)))
j= *(*int32)(unsafe.Add(e,uint32(f+48)))
k= *(*int32)(unsafe.Add(e,uint32(f+36)))
l= *(*int32)(unsafe.Add(e,uint32(f+32)))
n= *(*int32)(unsafe.Add(e,uint32(f+28)))
a=24
o= *(*int32)(unsafe.Add(e,uint32(f+a)))
p= *(*int32)(unsafe.Add(e,uint32(f+4)))
q= *(*int32)(unsafe.Add(e,uint32(f)))
r= *(*int32)(unsafe.Add(e,uint32(f+44)))
s= *(*int32)(unsafe.Add(e,uint32(f+40)))
b=20
t= *(*int32)(unsafe.Add(e,uint32(f+b)))
c=16
u= *(*int32)(unsafe.Add(e,uint32(f+c)))
v= *(*int32)(unsafe.Add(e,uint32(f+12)))
w= *(*int32)(unsafe.Add(e,uint32(f+8)))
H=C+(x+kp)
I=K+base.B2i32(uint32(H)<uint32(x))
*(*int32)(unsafe.Add(e,uint32(l0)+36))=I
*(*int32)(unsafe.Add(e,uint32(l0)+32))=H
L=u+(z+F)
N=base.I32_rotl(L^(ko^528734635),c)
O=N+1013904242
P=base.I32_rotl(O^z,b)
Q=t+L+P
R=base.I32_rotl(Q^N,a)
S=R+O
d=25
T=base.I32_rotl(S^P,d)
U=w+(D+A)
V=base.I32_rotl(U^I^-1694144372,c)
W=V-1150833019
X=base.I32_rotl(W^A,b)
Y=v+U+X
Z=s+(T+Y)
aa=q+(B+G)
ab=base.I32_rotl(H^aa^1359893119,c)
ac=ab+1779033703
ad=base.I32_rotl(ac^B,b)
ae=p+aa+ad
af=base.I32_rotl(ae^ab,a)
ag=base.I32_rotl(Z^af,c)
ah=o+(y+E)
ai=base.I32_rotl(ah^(kn^1541459225),c)
aj=ai-1521486534
ak=base.I32_rotl(aj^y,b)
al=n+ah+ak
am=base.I32_rotl(al^ai,a)
an=am+aj
ao=ag+an
ap=base.I32_rotl(ao^T,b)
aq=r+Z+ap
ar=base.I32_rotl(aq^ag,a)
as=ar+ao
at=base.I32_rotl(as^ap,d)
au=base.I32_rotl(an^ak,d)
av=j+(au+Q)
aw=base.I32_rotl(V^Y,a)
ax=base.I32_rotl(av^aw,c)
ay=af+ac
az=ax+ay
aA=base.I32_rotl(az^au,b)
aB=i+av+aA
aC=k+at+aB
aD=base.I32_rotl(ay^ad,d)
aE=h+(al+aD)
aF=base.I32_rotl(R^aE,c)
aG=aw+W
aH=aF+aG
aI=base.I32_rotl(aH^aD,b)
aJ=g+aE+aI
aK=base.I32_rotl(aJ^aF,a)
aL=base.I32_rotl(aK^aC,c)
aM=base.I32_rotl(aG^X,d)
aN=l+(aM+ae)
aO=base.I32_rotl(aN^am,c)
aP=aO+S
aQ=base.I32_rotl(aP^aM,b)
aR=k+aN+aQ
aS=base.I32_rotl(aR^aO,a)
aT=aS+aP
aU=aL+aT
aV=base.I32_rotl(aU^at,b)
aW=g+aC+aV
aX=base.I32_rotl(ax^aB,a)
aY=aX+az
aZ=base.I32_rotl(aY^aA,d)
a0=i+aZ+aJ
a1=base.I32_rotl(aS^a0,c)
a2=a1+as
a3=base.I32_rotl(a2^aZ,b)
a4=o+a0+a3
a5=base.I32_rotl(a4^a1,a)
a6=a5+a2
a7=base.I32_rotl(a6^a3,d)
a8=r+aW+a7
a9=base.I32_rotl(aQ^aT,d)
ba=u+a9+aq
bb=aH+aK
bc=base.I32_rotl(ba^aX,c)
bd=bb+bc
be=base.I32_rotl(bd^a9,b)
bf=l+ba+be
bg=base.I32_rotl(bf^bc,a)
bh=base.I32_rotl(a8^bg,c)
bi=base.I32_rotl(bb^aI,d)
bj=bi+(aR+h)
bk=base.I32_rotl(bj^ar,c)
bl=bk+aY
bm=base.I32_rotl(bl^bi,b)
bn=s+bj+bm
bo=base.I32_rotl(bn^bk,a)
bp=bo+bl
bq=bh+bp
br=base.I32_rotl(bq^a7,b)
bs=n+a8+br
bt=base.I32_rotl(bs^bh,a)
bu=bt+bq
bv=base.I32_rotl(bu^br,d)
bw=base.I32_rotl(bm^bp,d)
bx=t+(bw+a4)
by=base.I32_rotl(aL^aW,a)
bz=base.I32_rotl(bx^by,c)
bA=bd+bg
bB=bz+bA
bC=base.I32_rotl(bB^bw,b)
bD=v+bx+bC
bE=g+bv+bD
bF=base.I32_rotl(bA^be,d)
bG=p+bF+bn
bH=base.I32_rotl(bG^a5,c)
bI=aU+by
bJ=bH+bI
bK=base.I32_rotl(bJ^bF,b)
bL=j+bG+bK
bM=base.I32_rotl(bL^bH,a)
bN=base.I32_rotl(bE^bM,c)
bO=base.I32_rotl(bI^aV,d)
bP=q+(bO+bf)
bQ=base.I32_rotl(bP^bo,c)
bR=bQ+a6
bS=base.I32_rotl(bR^bO,b)
bT=w+bP+bS
bU=base.I32_rotl(bT^bQ,a)
bV=bU+bR
bW=bN+bV
bX=base.I32_rotl(bW^bv,b)
bY=i+(bX+bE)
bZ=base.I32_rotl(bz^bD,a)
b0=bZ+bB
b1=base.I32_rotl(b0^bC,d)
b2=b1+(bL+r)
b3=base.I32_rotl(bU^b2,c)
b4=b3+bu
b5=base.I32_rotl(b4^b1,b)
b6=l+b2+b5
b7=base.I32_rotl(b6^b3,a)
b8=b7+b4
b9=base.I32_rotl(b8^b5,d)
ca=k+(bY+b9)
cb=base.I32_rotl(bV^bS,d)
cc=t+(cb+bs)
cd=base.I32_rotl(cc^bZ,c)
ce=bM+bJ
cf=cd+ce
cg=base.I32_rotl(cf^cb,b)
ch=w+cc+cg
ci=base.I32_rotl(ch^cd,a)
cj=base.I32_rotl(ca^ci,c)
ck=base.I32_rotl(ce^bK,d)
cl=j+ck+bT
cm=base.I32_rotl(cl^bt,c)
cn=b0+cm
co=base.I32_rotl(cn^ck,b)
cp=q+cl+co
cq=base.I32_rotl(cp^cm,a)
cr=cq+cn
cs=cj+cr
ct=base.I32_rotl(cs^b9,b)
cu=u+ca+ct
cv=base.I32_rotl(bN^bY,a)
cw=cv+bW
cx=base.I32_rotl(cw^bX,d)
cy=n+(cx+ch)
cz=base.I32_rotl(cq^cy,c)
cA=cz+b8
cB=base.I32_rotl(cA^cx,b)
cC=p+cy+cB
cD=base.I32_rotl(cC^cz,a)
cE=cD+cA
cF=base.I32_rotl(cE^cB,d)
cG=r+(cu+cF)
cH=base.I32_rotl(cr^co,d)
cI=s+(b6+cH)
cJ=base.I32_rotl(cI^cv,c)
cK=ci+cf
cL=cJ+cK
cM=base.I32_rotl(cL^cH,b)
cN=h+cI+cM
cO=base.I32_rotl(cN^cJ,a)
cP=base.I32_rotl(cG^cO,c)
cQ=base.I32_rotl(cK^cg,d)
cR=cQ+(cp+v)
cS=base.I32_rotl(b7^cR,c)
cT=cw+cS
cU=base.I32_rotl(cT^cQ,b)
cV=o+(cU+cR)
cW=base.I32_rotl(cV^cS,a)
cX=cW+cT
cY=cP+cX
cZ=base.I32_rotl(cY^cF,b)
c0=h+cG+cZ
c1=base.I32_rotl(cj^cu,a)
c2=c1+cs
c3=base.I32_rotl(c2^ct,d)
c4=cN+n+c3
c5=base.I32_rotl(cW^c4,c)
c6=c5+cE
c7=base.I32_rotl(c6^c3,b)
c8=k+c4+c7
c9=base.I32_rotl(c8^c5,a)
da=c9+c6
db=base.I32_rotl(da^c7,d)
dc=g+(c0+db)
dd=base.I32_rotl(cX^cU,d)
de=i+dd+cC
df=base.I32_rotl(c1^de,c)
dg=cO+cL
dh=df+dg
di=base.I32_rotl(dh^dd,b)
dj=j+(di+de)
dk=base.I32_rotl(dj^df,a)
dl=base.I32_rotl(dc^dk,c)
dm=base.I32_rotl(dg^cM,d)
dn=v+dm+cV
do=base.I32_rotl(dn^cD,c)
dp=c2+do
dq=base.I32_rotl(dp^dm,b)
dr=p+dn+dq
ds=base.I32_rotl(dr^do,a)
dt=ds+dp
du=dl+dt
dv=base.I32_rotl(du^db,b)
dw=l+dc+dv
dx=base.I32_rotl(cP^c0,a)
dy=dx+cY
dz=base.I32_rotl(dy^cZ,d)
dA=dj+u+dz
dB=base.I32_rotl(dA^ds,c)
dC=dB+da
dD=base.I32_rotl(dC^dz,b)
dE=q+(dD+dA)
dF=base.I32_rotl(dE^dB,a)
dG=dF+dC
dH=base.I32_rotl(dG^dD,d)
dI=s+(dw+dH)
dJ=base.I32_rotl(dt^dq,d)
dK=w+(c8+dJ)
dL=base.I32_rotl(dK^dx,c)
dM=dh+dk
dN=dL+dM
dO=base.I32_rotl(dN^dJ,b)
dP=o+dK+dO
dQ=base.I32_rotl(dP^dL,a)
dR=base.I32_rotl(dI^dQ,c)
dS=base.I32_rotl(dM^di,d)
dT=t+(dS+dr)
dU=base.I32_rotl(dT^c9,c)
dV=dU+dy
dW=base.I32_rotl(dV^dS,b)
dX=s+dT+dW
dY=base.I32_rotl(dX^dU,a)
dZ=dY+dV
d0=dR+dZ
d1=base.I32_rotl(d0^dH,b)
d2=g+dI+d1
d3=base.I32_rotl(dl^dw,a)
d4=d3+du
d5=base.I32_rotl(d4^dv,d)
d6=dP+k+d5
d7=base.I32_rotl(dY^d6,c)
d8=d7+dG
d9=base.I32_rotl(d8^d5,b)
ea=q+d6+d9
eb=base.I32_rotl(ea^d7,a)
ec=eb+d8
ed=base.I32_rotl(ec^d9,d)
ee=v+(d2+ed)
ef=base.I32_rotl(dZ^dW,d)
eg=w+ef+dE
eh=base.I32_rotl(eg^d3,c)
ei=dQ+dN
ej=eh+ei
ek=base.I32_rotl(ej^ef,b)
el=u+eg+ek
em=base.I32_rotl(el^eh,a)
en=base.I32_rotl(ee^em,c)
eo=base.I32_rotl(ei^dO,d)
ep=t+eo+dX
eq=base.I32_rotl(ep^dF,c)
er=d4+eq
es=base.I32_rotl(er^eo,b)
et=n+ep+es
eu=base.I32_rotl(et^eq,a)
ev=eu+er
ew=en+ev
ex=base.I32_rotl(ew^ed,b)
ey=i+ee+ex
ez=base.I32_rotl(ey^en,a)
eA=em+ej
eB=base.I32_rotl(eA^ek,d)
eC=eB+(et+r)
eD=base.I32_rotl(dR^d2,a)
eE=eD+d0
eF=base.I32_rotl(eb^eC,c)
eG=eE+eF
eH=base.I32_rotl(eG^eB,b)
eI=j+eC+eH
eJ=base.I32_rotl(eI^eF,a)
eK=eJ+eG
eL=base.I32_rotl(eK^eH,d)
eM=base.I32_rotl(d1^eE,d)
eN=o+(eM+el)
eO=base.I32_rotl(eu^eN,c)
eP=eO+ec
eQ=base.I32_rotl(eP^eM,b)
eR=l+eN+eQ
eS=q+eL+eR
eT=base.I32_rotl(ez^eS,c)
eU=base.I32_rotl(ev^es,d)
eV=h+(ea+eU)
eW=base.I32_rotl(eV^eD,c)
eX=eW+eA
eY=base.I32_rotl(eX^eU,b)
eZ=p+eV+eY
e0=base.I32_rotl(eZ^eW,a)
e1=e0+eX
e2=eT+e1
e3=base.I32_rotl(e2^eL,b)
e4=r+(e3+eS)
e5=base.I32_rotl(e4^eT,a)
e6=base.I32_rotl(eO^eR,a)
e7=e6+eP
e8=base.I32_rotl(e7^eQ,d)
e9=l+e8+ey
fa=base.I32_rotl(e0^e9,c)
fb=fa+eK
fc=base.I32_rotl(fb^e8,b)
fd=v+e9+fc
fe=ew+ez
ff=base.I32_rotl(fe^ex,d)
fg=eZ+w+ff
fh=base.I32_rotl(eJ^fg,c)
fi=fh+e7
fj=base.I32_rotl(fi^ff,b)
fk=j+fg+fj
fl=base.I32_rotl(fk^fh,a)
fm=fl+fi
fn=base.I32_rotl(fm^fj,d)
fo=p+fd+fn
fp=base.I32_rotl(e5^fo,c)
fq=base.I32_rotl(e1^eY,d)
fr=o+(fq+eI)
fs=base.I32_rotl(e6^fr,c)
ft=fe+fs
fu=base.I32_rotl(ft^fq,b)
fv=s+fr+fu
fw=base.I32_rotl(fv^fs,a)
fx=fw+ft
fy=fp+fx
fz=base.I32_rotl(fy^fn,b)
fA=k+(fz+fo)
fB=base.I32_rotl(fA^fp,a)
fC=fB+fy
fD=base.I32_rotl(fa^fd,a)
fE=fD+fb
fF=base.I32_rotl(fE^fc,d)
fG=g+(e4+fF)
fH=base.I32_rotl(fw^fG,c)
fI=fH+fm
fJ=base.I32_rotl(fI^fF,b)
fK=h+fG+fJ
fL=base.I32_rotl(fK^fH,a)
fM=base.I32_rotl(fx^fu,d)
fN=u+(fk+fM)
fO=base.I32_rotl(fD^fN,c)
fP=e2+e5
fQ=fO+fP
fR=base.I32_rotl(fQ^fM,b)
fS=i+fN+fR
fT=base.I32_rotl(fS^fO,a)
fU=fT+fQ
fV=base.I32_rotl(fU^fR,d)
fW=base.I32_rotl(fP^e3,d)
fX=n+(fW+fv)
fY=base.I32_rotl(fX^fl,c)
fZ=fY+fE
f0=base.I32_rotl(fZ^fW,b)
f1=t+fX+f0
f2=p+(fV+f1)
f3=base.I32_rotl(fL^f2,c)
f4=fC+f3
f5=base.I32_rotl(fV^f4,b)
f6=g+(f2+f5)
f7=base.I32_rotl(f3^f6,a)
f8=f4+f7
f9=base.I32_rotl(fY^f1,a)
ga=f9+fZ
gb=base.I32_rotl(ga^f0,d)
gc=h+(gb+fK)
gd=base.I32_rotl(fB^gc,c)
ge=fU+gd
gf=base.I32_rotl(gb^ge,b)
gg=i+(gc+gf)
gh=base.I32_rotl(gd^gg,a)
gi=base.I32_rotl(fz^fC,d)
gj=fL+fI
gk=j+(gi+fS)
gl=base.I32_rotl(f9^gk,c)
gm=gj+gl
gn=base.I32_rotl(gi^gm,b)
gp=t+(gk+gn)
gq=base.I32_rotl(gl^gp,a)
gr=gm+gq
gs=base.I32_rotl(gn^gr,d)
gt=base.I32_rotl(gj^fJ,d)
gu=u+(gt+fA)
gv=base.I32_rotl(fT^gu,c)
gw=ga+gv
gx=base.I32_rotl(gt^gw,b)
gy=s+(gu+gx)
gz=l+(gs+gy)
gA=base.I32_rotl(gh^gz,c)
gB=f8+gA
gC=base.I32_rotl(gs^gB,b)
gD=r+(gz+gC)
gE=base.I32_rotl(gA^gD,a)
gF=gB+gE
gG=base.I32_rotl(gv^gy,a)
gH=gw+gG
gI=base.I32_rotl(gx^gH,d)
gJ=k+(gI+gg)
gK=base.I32_rotl(f7^gJ,c)
gL=gr+gK
gM=base.I32_rotl(gI^gL,b)
gN=w+(gJ+gM)
gO=base.I32_rotl(gK^gN,a)
gP=base.I32_rotl(f5^f8,d)
gQ=gh+ge
gR=q+(gp+gP)
gS=base.I32_rotl(gG^gR,c)
gT=gQ+gS
gU=base.I32_rotl(gP^gT,b)
gV=n+(gR+gU)
gW=base.I32_rotl(gS^gV,a)
gX=gT+gW
gY=base.I32_rotl(gU^gX,d)
gZ=base.I32_rotl(gf^gQ,d)
g0=o+(gZ+f6)
g1=base.I32_rotl(gq^g0,c)
g2=gH+g1
g3=base.I32_rotl(gZ^g2,b)
g4=v+(g0+g3)
g5=n+(gY+g4)
g6=base.I32_rotl(gO^g5,c)
g7=gF+g6
g8=base.I32_rotl(gY^g7,b)
g9=h+(g5+g8)
ha=base.I32_rotl(g6^g9,a)
hb=g7+ha
hc=base.I32_rotl(g1^g4,a)
hd=g2+hc
he=base.I32_rotl(g3^hd,d)
hf=j+(he+gN)
hg=base.I32_rotl(gE^hf,c)
hh=gX+hg
hi=base.I32_rotl(he^hh,b)
hj=p+(hf+hi)
hk=base.I32_rotl(hg^hj,a)
hl=base.I32_rotl(gC^gF,d)
hm=gL+gO
hn=i+(gV+hl)
ho=base.I32_rotl(hc^hn,c)
hp=hm+ho
hq=base.I32_rotl(hl^hp,b)
hr=r+(hn+hq)
hs=base.I32_rotl(ho^hr,a)
ht=hp+hs
hu=base.I32_rotl(hq^ht,d)
hv=base.I32_rotl(gM^hm,d)
hw=v+(hv+gD)
hx=base.I32_rotl(gW^hw,c)
hy=hd+hx
hz=base.I32_rotl(hv^hy,b)
hA=k+(hw+hz)
hB=w+(hu+hA)
hC=base.I32_rotl(hk^hB,c)
hD=hb+hC
hE=base.I32_rotl(hu^hD,b)
hF=s+(hB+hE)
hG=base.I32_rotl(hC^hF,a)
hH=hD+hG
hI=base.I32_rotl(hx^hA,a)
hJ=hy+hI
hK=base.I32_rotl(hz^hJ,d)
hL=l+(hK+hj)
hM=base.I32_rotl(ha^hL,c)
hN=hM+ht
hO=base.I32_rotl(hK^hN,b)
hP=o+(hL+hO)
hQ=base.I32_rotl(hM^hP,a)
hR=base.I32_rotl(g8^hb,d)
hS=hh+hk
hT=t+(hr+hR)
hU=base.I32_rotl(hI^hT,c)
hV=hS+hU
hW=base.I32_rotl(hR^hV,b)
hX=q+(hT+hW)
hY=base.I32_rotl(hU^hX,a)
hZ=hV+hY
h0=base.I32_rotl(hW^hZ,d)
h1=base.I32_rotl(hS^hi,d)
h2=g+(h1+g9)
h3=base.I32_rotl(h2^hs,c)
h4=hJ+h3
h5=base.I32_rotl(h1^h4,b)
h6=u+(h2+h5)
h7=h+(h0+h6)
h8=base.I32_rotl(hQ^h7,c)
h9=hH+h8
ia=base.I32_rotl(h0^h9,b)
ib=k+(h7+ia)
ic=base.I32_rotl(h8^ib,a)
id=h9+ic
ie=base.I32_rotl(h6^h3,a)
ig=h4+ie
ih=base.I32_rotl(h5^ig,d)
ii=r+(ih+hP)
ij=base.I32_rotl(hG^ii,c)
ik=ij+hZ
il=base.I32_rotl(ih^ik,b)
im=v+(ii+il)
in=base.I32_rotl(ij^im,a)
io=base.I32_rotl(hE^hH,d)
ip=hN+hQ
iq=o+(hX+io)
ir=base.I32_rotl(ie^iq,c)
is=ip+ir
it=base.I32_rotl(io^is,b)
iu=g+(iq+it)
iv=base.I32_rotl(ir^iu,a)
iw=is+iv
ix=base.I32_rotl(it^iw,d)
iy=base.I32_rotl(hO^ip,d)
iz=q+(iy+hF)
iA=base.I32_rotl(hY^iz,c)
iB=ig+iA
iC=base.I32_rotl(iy^iB,b)
iD=l+(iz+iC)
iE=s+(ix+iD)
iF=base.I32_rotl(in^iE,c)
iG=id+iF
iH=base.I32_rotl(ix^iG,b)
iI=t+(iE+iH)
iJ=base.I32_rotl(iF^iI,a)
iK=iG+iJ
iL=base.I32_rotl(iA^iD,a)
iM=iB+iL
iN=base.I32_rotl(iC^iM,d)
iO=p+(iN+im)
iP=base.I32_rotl(ic^iO,c)
iQ=iP+iw
iR=base.I32_rotl(iN^iQ,b)
iS=u+(iO+iR)
iT=base.I32_rotl(iP^iS,a)
iU=base.I32_rotl(ia^id,d)
iV=ik+in
iW=j+(iu+iU)
iX=base.I32_rotl(iL^iW,c)
iY=iV+iX
iZ=base.I32_rotl(iU^iY,b)
i0=w+(iW+iZ)
i1=base.I32_rotl(iX^i0,a)
i2=iY+i1
i3=base.I32_rotl(iZ^i2,d)
i4=base.I32_rotl(iV^il,d)
i5=i+(i4+ib)
i6=base.I32_rotl(iv^i5,c)
i7=iM+i6
i8=base.I32_rotl(i4^i7,b)
i9=n+(i5+i8)
ja=l+(i3+i9)
jb=base.I32_rotl(iT^ja,c)
jc=iK+jb
jd=base.I32_rotl(i3^jc,b)
je=u+(ja+jd)
jf=base.I32_rotl(jb^je,a)
jg=jc+jf
jh=base.I32_rotl(i6^i9,a)
ji=i7+jh
jj=base.I32_rotl(i8^ji,d)
jk=n+(jj+iS)
jl=base.I32_rotl(iJ^jk,c)
jm=jl+i2
jn=base.I32_rotl(jj^jm,b)
jo=o+(jk+jn)
jp=base.I32_rotl(jl^jo,a)
jq=base.I32_rotl(iH^iK,d)
jr=iQ+iT
js=s+(i0+jq)
jt=base.I32_rotl(jh^js,c)
ju=jr+jt
jv=base.I32_rotl(jq^ju,b)
jw=w+(jv+js)
jx=base.I32_rotl(jt^jw,a)
jy=ju+jx
jz=base.I32_rotl(jv^jy,d)
jA=base.I32_rotl(iR^jr,d)
jB=p+(jA+iI)
jC=base.I32_rotl(i1^jB,c)
jD=ji+jC
jE=base.I32_rotl(jA^jD,b)
jF=t+(jB+jE)
jG=i+(jz+jF)
jH=base.I32_rotl(jp^jG,c)
jI=jg+jH
jJ=base.I32_rotl(jz^jI,b)
jK=q+(jG+jJ)
jL=base.I32_rotl(jH^jK,a)
jM=jI+jL
jN=jm+jp
jO=base.I32_rotl(jn^jN,d)
jP=k+(jO+je)
jQ=base.I32_rotl(jC^jF,a)
jR=jD+jQ
jS=base.I32_rotl(jP^jx,c)
jT=jR+jS
jU=base.I32_rotl(jO^jT,b)
jV=h+(jP+jU)
jW=D^jM^jV
*(*int32)(unsafe.Add(e,uint32(l0)+4))=jW
jX=base.I32_rotl(jS^jV,a)
jY=jX^(B^base.I32_rotl(jM^jJ,d))
*(*int32)(unsafe.Add(e,uint32(l0)+16))=jY
jZ=base.I32_rotl(jE^jR,d)
j0=v+(jZ+jo)
j1=base.I32_rotl(jf^j0,c)
j2=jy+j1
j3=base.I32_rotl(jZ^j2,b)
j4=j+(j0+j3)
j5=base.I32_rotl(j1^j4,a)
j6=j2+j5
j7=base.I32_rotl(jd^jg,d)
j8=g+(j7+jw)
j9=base.I32_rotl(j8^jQ,c)
ka=jN+j9
kb=base.I32_rotl(j7^ka,b)
kc=r+(j8+kb)
kd=G^j6^kc
*(*int32)(unsafe.Add(e,uint32(l0)))=kd
ke=jX+jT
kf=E^ke^jK
*(*int32)(unsafe.Add(e,uint32(l0)+12))=kf
kg=base.I32_rotl(j9^kc,a)
kh=ka+kg
ki=F^kh^j4
*(*int32)(unsafe.Add(e,uint32(l0)+8))=ki
kj=y^base.I32_rotl(j6^j3,d)^kg
*(*int32)(unsafe.Add(e,uint32(l0)+28))=kj
kk=z^base.I32_rotl(ke^jU,d)^jL
*(*int32)(unsafe.Add(e,uint32(l0)+24))=kk
kl=A^base.I32_rotl(kb^kh,d)^j5
*(*int32)(unsafe.Add(e,uint32(l0)+20))=kl
km=C+x
if l2!=km{D=jW
y=kj
z=kk
A=kl
B=jY
C=km
E=kf
F=ki
G=kd
K=I
continue
}
break
break
}
return
}
func Fn26086(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var n,eq,er,es,b,et,br,eu,ar,E,bs,F,bt,bu,bv,as int32
var bw,r,at,bx,ev,au,av,by,bz,ew,G,aw,s,ax,bA,bB int32
var ex,bC,ey,ez,bD,eA,eB,H,I,eC,eD,ay,bE,eE,eF,bF int32
var eG,eH,o,bG,bH,eI,bI,eJ,bJ,eK,i,eL,bK,bL,eM,eN int32
var eO,t,az,bM,bN,bO,bP,bQ,bR,bS,bT,eP,J,bU,bV,bW int32
var bX,bY,eQ,c,d,f,bZ,b0,h,eR,b1,b2,eS,aA,eT,b3 int32
var u,b4,eU,aB,b5,b6,aC,b7,b8,b9,ca,eV,cb,cc,cd,K int32
var eW,eX,ce,eY,aD,eZ,cf,v,e0,aE,cg,ch,ci,cj,aF,e1 int32
var e2,ck,cl,cm,aG,cn,co,e3,cp,e4,aH,aI,cq,e5,aJ,w int32
var aK,cr,cs,e6,ct,e7,e8,cu,e9,fa,L,l,cv,fb,cw,fc int32
var fd,fe,ff,fg,fh,fi,fj,fk,fl,N,fm,cx,fn,aL,cy,fo int32
var fp,cz,cA,cB,cC,aM,O,cD,cE,cF,aN,P,aO,cG,cH,cI int32
var cJ,aP,aQ,fq,Q,cK,fr,g,fs,aR,aS,cL,cM,ft,fu,fv int32
var cN,fw,cO,fx,cP,fy,cQ,fz,j,cR,fA,fB,fC,cS,fD,fE int32
var fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,cT,cU,fP,fQ,fR,fS int32
var fT,fU,fV,fW,fX,fY,fZ,f0,cV,f1,f2,f3,cW,f4,f5,f6 int32
var cX,f7,f8,f9,cY,ga,gb,gc,cZ,c0,gd,ge,gf,gg,gh,gi int32
var gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy,gz int32
var c1,gA,gB,gC,gD,c2,c3,c4,c5,c6,c7,c8,aT,c9,da,db int32
var aU,dc,aV,aW,dd,gE,de,df,dg,dh,di,dj,dk,aX,aY,dl int32
var dm,aZ,dn,a0,do,dp,R,a1,a2,dq,gF,gG,gH,gI,p,dr int32
var gJ,ds,x,gK,gL,dt,a3,gM,du,dv,gN,S,dw,gO,gP,gQ int32
var gR,gS,gT,gU,dx,gV,gW,gX,gY,dy,gZ,g0,g1,g2,dz,a4 int32
var a5,g3,dA,g4,g5,g6,T,U,g7,dB,g8,V,g9,W,X,ha int32
var dC,hb,Y,dD,hc,hd,he,hf,Z,aa,ab,dE,ac,a6,dF,hg int32
var dG,y,hh,dH,hi,hj,dI,dJ,hk,dK,hl,hm,dL,hn,ho,dM int32
var hp,hq,hr,dN,ad,hs,ht,hu,hv,dO,hw,a7,dP,dQ,dR,hx int32
var k,ae,hy,a8,hz,hA,hB,af,dS,ag,hC,a9,hD,hE,hF,ah int32
var z,A,ai,ba,bb,bc,bd,dT,B,dU,dV,hG,hH,hI,hJ,hK int32
var dW,hL,hM,hN,be,bf,hO,hP,hQ,hR,dX,hS,hT,hU,hV,hW int32
var hX,dY,dZ,d0,hY,bg,d1,d2,hZ,d3,h0,h1,q,d4,h2,h3 int32
var h4,d5,C,h5,h6,d6,bh,h7,d7,d8,h8,aj,d9,h9,ia,ea int32
var ib,D,ic,id,ie,ig,bi,eb,ak,ih,ec,ii,ed,ee,ij,ik int32
var il,im,in,bj,ef,io,bk,ip,e int32
var iq,bl,eg,eh,al,ei,am,bm,ej,bn,ek,an,ir,is,it,bo int64
var el,em,ao,en,ap,bp,eo,bq,ep,aq,iu,iv,iw,ix int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=e0,fE,fH,fK,fN,f2,f5,f8,gb,ge,gi,gQ,gT,gW,gZ,g5
_,_=he,hn
n=0
eq=m.G0
er=m.G4
if eq-er<65536{goto X
}
es=m.G0
b=es-560
m.G0=b
et= *_i32(a,uint32(l1)+28)
if et==0{goto t
}
br= *_i32(a,uint32(l0)+4)
eu= *_i32(a,uint32(br)+972)
if eu!=0{goto t
}
*_i32(a,uint32(br)+976)=l6
t:ar=l9&2
E=int32(uint32(ar)>>1)
bs= -1
F= *_i32(a,uint32(l1)+8)
if F==bs{goto Y
}
if E!=0{goto Z
}
bu=base.B2i32(6<F)
aa:bv=0
if bv<F{goto ab
}
as=bv
ac:if 9<=as{goto ad
}
bw=as
ae:r=bu
at=bw
af:bx= *_i32(a,uint32(l0))
ev= *_i32(a,uint32(bx)+8)
if ev==0{goto u
}
au=0
av=bx
by=1
bz=n
ag:ew= *_i32(a,uint32(av))
G=ew+au<<3
aw=au
ah:s= *_i32(a,uint32(G))
ax=8925835
bA=0
bB=1
ex=Fn37990(m,s,ax)
a=m.M
if ex==bA{H=bB
goto n
}
if l3!=0{goto ai
}
bC=9361119
aj:ey=Fn38000(m,s,bC,6)
a=m.M
if ey==0{goto ak
}
al:if l3!=0{goto am
}
bD=9362088
an:eA=Fn38000(m,s,bA+bD,2)
a=m.M
if eA!=0{H=0
goto n
}
eB=Fn37990(m,s+2,ax)
a=m.M
H=base.B2i32(eB==0)
n:if H!=0{goto ao
}
bI=aw+1
eJ= *_i32(a,uint32(av)+8)
if uint32(bI)<uint32(eJ){G=G+8
aw=bI
goto ah
}
if by&1!=0{goto u
}
bJ=bz
ap:eK= *_i32(a,uint32(l0)+4)
t=eK
az=bJ
aq: *_i32(a,uint32(t)+980)=az
bM=l0+4
bN=1
bO=t+72
if az==0{bU=t
bV=bM
bW=n
bX=bN
bY=bO
goto v
}
bP=t
bQ=bM
bR=bO
bS=n
bT=bN
ar:eP= *_i32(a,uint32(l6<<2)+uint32(_consts[19]))
c=bP
d=bQ
f=bR
bZ=bS
b0=bT
h=eP
as:eR= *_i32(a,uint32(c)+40)
if eR==0{goto at
}
c1=25
gA= *_i32(a,uint32(c)+84)
gB= *_i32(a,uint32(l2))
if gA!=gB{e=c1
goto b
}
gC= *_i32(a,uint32(c)+88)
gD= *_i32(a,uint32(l2)+4)
if gC!=gD{e=c1
goto b
}
if l3!=0{goto au
}
c3=64
if l7&3==0{goto av
}
c4=c3
c5=44
c6=40
aw:c7= *_i32(a,uint32(c6+l1))
c8=0
if c8<c7{goto ax
}
aT=c8
ay:if 63<=aT{goto az
}
c9=aT
aA: *_i32(a,uint32(c)+192)=c9
da= *_i32(a,uint32(l1+c5))
db=0
if db<da{goto aB
}
aU=db
aC:if 63<=aU{goto aD
}
dc=aU
aE: *_i32(a,uint32(c)+196)=dc
aV=c4
aW=0
w:dd=l7&aV
if dd==0{goto x
}
gE= *_i32(a,uint32(c)+168)
if 1<uint32(gE){goto x
}
if h==0{goto aF
}
if l3!=0{goto aG
}
df=44
aH:dg= *_i32(a,uint32(l1+df))
dh=h-4
if l3!=0{goto aI
}
di=40
aJ:dj= *_i32(a,uint32(l1+di))
dk=0
if dk<dj{goto aK
}
aX=dk
aL:if 63<=aX{goto aM
}
aY=aX
aN:if aY<dh{goto aO
}
dl=aY
aP: *_i32(a,uint32(c)+192)=dl
dm=0
if dm<dg{goto aQ
}
aZ=dm
aR:dn=h+4
if aZ<dn{goto aS
}
a0=dn
aT:if 63<=a0{goto aU
}
do=a0
aV:dp=do
aW: *_i32(a,uint32(c)+196)=dp
aX:R=c+44
if R!=0{goto aY
}
dr=8
aZ:if dr==0{goto y
}
gJ= *_i32(a,uint32(l0)+8)
ds= *_i32(a,uint32(l0)+4)
x=ds+44
if x==0{goto a0
}
gK= *_i32(a,uint32(x)+8)
gL=Fn26091(m,gK)
a=m.M
dt=gL
a1:a3=0
if x==a3{S=a3
goto z
}
gM= *_i32(a,uint32(x)+8)
if gM==0{S=a3
goto z
}
du= *_i32(a,uint32(x)+24)
if du!=0{goto a2
}
dv=ds+56
a3:gN= *_i32(a,uint32(dv))
S=gN
z: *_i32(a,uint32(b)+404)=dt
*_i32(a,uint32(b)+400)=9552162
if S!=0{goto a4
}
dw=8797191
a5: *_i32(a,uint32(b)+408)=dw
Fn25952(m,gJ,8623177,b+400)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
e=1
b:m.G0=b+560
return e
X:base.Wasm_trap_unreachable()
for{}
Y:if E!=0{goto a6
}
bt=0
a7:r=bt
at=bs
goto af
a6:bt=2
goto a7
Z:bu=2
goto aa
ab:as=F
goto ac
ad:bw=9
goto ae
v:eQ=base.I32_div_s(l6*-63+6350,int32(100))
c=bU
d=bV
f=bY
bZ=bW
b0=bX
h=eQ
goto as
d: *_i32(a,uint32(i)+980)=0
bU=i
bV=bK
bW=J
bX=base.B2i32(l6==100)
bY=i+72
goto v
u:i= *_i32(a,uint32(l0)+4)
eL= *_i32(a,uint32(i)+40)
if eL==0{goto a8
}
eO= *_i32(a,uint32(i)+980)
t=i
az=eO
goto aq
ai:bC=9362102
goto aj
ak:ez=Fn37990(m,s+6,ax)
a=m.M
if ez==0{H=bB
goto n
}
goto al
am:bD=9362106
goto an
ao:I= *_i32(a,uint32(G+4))
eC=Fn37981(m,I,b+424,10)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
ay=0
bE=int32(*_u8(a,uint32(I)))
if bE==ay{o=ay
goto e
}
eE= *_i32(a,uint32(b)+424)
eF=int32(*_u8(a,uint32(eE)))
bF=0
if base.B2i32(eF==bF)&base.B2i32(eC==10)==bF{goto a9
}
ba:o=1
e:bG=aw+1
bH= *_i32(a,uint32(l0))
eI= *_i32(a,uint32(bH)+8)
if uint32(bG)<uint32(eI){au=bG
av=bH
by=ay
bz=o
goto ag
}
bJ=o
goto ap
a:return 0
a9:if bE!=105{o=0
goto e
}
eG=int32(*_u8(a,uint32(I)+1))
if eG!=113{o=0
goto e
}
eH=int32(*_u8(a,uint32(I)+2))
if eH!=0{o=0
goto e
}
goto ba
a8:bK=l0+4
if l3!=0{J=n
goto d
}
if l6==100{J=n
goto d
}
bL=1
eM=int32(*_u16(a,uint32(l2)+80))
if eM==0{J=bL
goto d
}
if E&1==0{goto bb
}
bc: *_i32(a,uint32(i)+980)=1
bP=i
bQ=bK
bR=i+72
bS=10
bT=n
goto ar
bb:eN= *_i32(a,uint32(l1)+28)
if eN==0{J=bL
goto d
}
goto bc
f:dz= *_i32(a,uint32(d))
a4= *_i32(a,uint32(dz)+972)
a5= *_i32(a,uint32(l1)+28)
if uint32(a5)<uint32(a4){goto bd
}
if a5!=0{goto be
}
bf:iq= *_i64(a,uint32(l1)+68)
*_i64(a,uint32(b)+424)=iq
T=b+424
bl=int64(*_i32(a,uint32(T)))
eg=bl>>63
eh=bl^eg-eg
al=int64(*_i32(a,uint32(T)+4))
if al!=0{goto bg
}
an=eh
bh:if 2<=uint64(an){goto bi
}
bj:U= *_i32(a,uint32(b)+428)
g7= *_i32(a,uint32(b)+424)
switch g7-1{case 0:goto bk
default:case 2:goto bl
case 3:goto bm
}
g:e=25
goto b
at:b1= *_i32(a,uint32(l2)+12)
if l3==0{goto bn
}
aA=258
bo:eT= *_i32(a,uint32(l2)+8)
if 8<uint32(eT){goto bp
}
b3=aA
bq: *_i32(a,uint32(c)+968)=b3
u=c+956
*_i32(a,uint32(u)+8)=0
*_i64(a,uint32(u))=0
switch b1-2{case 0:b4=4
goto A
case 1:goto B
case 2:goto br
default:}
bs:if f==0{goto C
}
eU=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if eU&2!=0{goto bt
}
cd=4
bu:K=cd
bv:if K!=0{goto bw
}
aD=1
eZ=base.B2i32(r==aD)
if r==aD{goto bx
}
cf=3
by: *_i32(a,uint32(c)+168)=cf
v= *_i32(a,uint32(l2)+8)
e0=base.B2i32(v==12)
if v==12{goto bz
}
aE=0
bA:if l3!=0{aF=aE
goto D
}
if v==12{aF=aE
goto D
}
cg=2
ch= *_i32(a,uint32(l2)+12)
if ch==cg{goto bB
}
ci=0
bC:if ch==1{goto bD
}
cj=ci
bE:aF=cj
D: *_i32(a,uint32(c)+108)=v
*_i32(a,uint32(c)+104)=v
*_i32(a,uint32(c)+80)=aF
e1= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+84)=e1
e2= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c)+88)=e2
if ar!=0{goto bF
}
bG:if E&1!=0{goto E
}
ck= *_i32(a,uint32(l1)+12)
if ck<=0{goto E
}
*_i32(a,uint32(c)+244)=ck
E:cl= *_i32(a,uint32(l1)+28)
if cl==0{goto F
}
*_i32(a,uint32(c)+128)=0
cm=1
*_i32(a,uint32(c)+92)=cl+cm
if r==cm{goto F
}
*_i32(a,uint32(c)+792)=2
F:if l8!=0{goto bH
}
bI:aG= *_i32(a,uint32(l1)+4)
if 2<=aG{goto bJ
}
bK:if l3==0{goto bL
}
bM: *_i32(a,uint32(c)+260)=1
bN:cp= *_i32(a,uint32(l0))
e4= *_i32(a,uint32(cp)+8)
if e4!=0{goto bO
}
cz=eZ
bP:if l3!=0{goto bQ
}
cA=44
bR:cB= *_i32(a,uint32(l1+cA))
cC=0
if cC<cB{goto bS
}
aM=cC
bT:if 63<=aM{goto bU
}
O=aM
bV:if l3!=0{goto bW
}
cD=40
bX:cE= *_i32(a,uint32(l1+cD))
cF=0
if cF<cE{goto bY
}
aN=cF
bZ:if 63<=aN{goto b0
}
P=aN
b1:if cz==0{goto b2
}
aO=0
if h==aO{aP=aO
aQ=aO
goto G
}
cG=h+4
if cG<O{goto b3
}
cH=O
b4:cI=h-4
if P<cI{goto b5
}
cJ=P
b6:aP=cH
aQ=cJ
G: *_i32(a,uint32(c)+196)=aP
*_i32(a,uint32(c)+192)=aQ
fq= *_i32(a,uint32(l2)+8)
if 8<uint32(fq){goto b7
}
Q=0
b8:cK=8
fr= *_i32(a,uint32(d))
g=fr+44
if g==0{goto H
}
if f==0{goto H
}
fs= *(*int32)(unsafe.Add(a,_consts[21]))
if fs!=7{j=3
goto c
}
aR=4
aS= *(*int32)(unsafe.Add(a,_consts[20]))
if aS&2==0{j=aR
goto c
}
cL=65536
if aS&cL!=0{goto b9
}
cM=Q&cL
ca:if cM!=0{j=aR
goto c
}
if Q&262144!=0{goto cb
}
ft= *_i32(a,uint32(f)+32)
if uint32(ft)<9{goto I
}
*_i32(a,uint32(g)+12)=9468114
j=8
c: *_i32(a,uint32(g)+8)=j
cR=j
cc:if cR!=0{goto cd
}
cS= *_i32(a,uint32(d))
*_i32(a,uint32(cS)+40)=1
fD= *_i32(a,uint32(c)+168)
if fD&-2==2{goto ce
}
cf:if h==0{goto cg
}
ch:if l4!=0{goto ci
}
cj:if l5!=0{goto ck
}
cl:cT= *_i32(a,uint32(l1)+28)
if cT==0{goto J
}
cU=1
fP= *_i32(a,uint32(d))
*_i32(a,uint32(b)+224)=cT+cU
fQ=Fn26095(m,fP+44,27,b+224)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if fQ==0{goto J
}
fS= *_i32(a,uint32(l0)+8)
fT= *_i32(a,uint32(l0)+4)
Fn26089(m,fS,9540979,fT+44)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
e=cU
goto b
bn:b2=b1-1
if!(4<=uint32(b2)){eS=int32(*_u16(a,uint32(b2<<1)+uint32(_consts[22])))
aA=eS
goto bo
}
*_i32(a,uint32(c)+968)=0
e=1
goto b
bp:b3=aA|2048
goto bq
A: *_i32(a,uint32(u+b4))=1
goto bs
B: *_i32(a,uint32(u)+4)=1
b4=8
goto A
br: *_i32(a,uint32(u))=1
goto B
C:K=8
goto bv
bt:aB=0
b5= *(*int32)(unsafe.Add(a,_consts[23]))
if aB<b5{goto cm
}
b6=aB
cn:aC=aB
b7=b6+1
co:b8=b7-1
if b8==0{goto C
}
b9= *(*int32)(unsafe.Add(a,_consts[24]))
ca=aC+884
eV= *_i32(a,uint32(b9+aC))
if eV!=r{aC=ca
b7=b8
goto co
}
cb=744
base.MemoryCopy(m,f,ca+b9-884,cb)
cc=0
base.MemoryFill(m,f+cb,cc,int32(140))
*_i32(a,uint32(f)+868)=3
*_i64(a,uint32(f)+752)=17179869312
cd=cc
goto bu
cm:b6=b5
goto cn
bw:eW= *_i32(a,uint32(l0)+8)
if uint32(K)<=9{goto cp
}
ce=8984287
cq: *_i32(a,uint32(b)+320)=ce
Fn25952(m,eW,8629622,b+320)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
e=1
goto b
cp:eX= *_i32(a,uint32(K<<2)+uint32(_consts[25]))
ce=eX
goto cq
bx:cf=aD
goto by
bz:aE=2
goto bA
bB:ci=cg
goto bC
bD:cj=1
goto bE
bF: *_i32(a,uint32(c)+92)=1
goto bG
bH: *_i32(a,uint32(c)+128)=0
goto bI
bJ:cn=64
if uint32(cn)<=uint32(aG){goto cr
}
co=aG
cs: *_i32(a,uint32(c)+76)=co
goto bK
cr:co=cn
goto cs
bL:e3= *_i32(a,uint32(l2)+12)
if e3!=4{goto bN
}
goto bM
bO:aH=4
aI=cp
cq=0
ct:e5= *_i32(a,uint32(aI))
aJ=e5+aH
w= *_i32(a,uint32(aJ-4))
aK=8963851
cr=0
cs=1
e6=Fn37990(m,w,aK)
a=m.M
if e6==cr{L=cs
goto o
}
if l3!=0{goto cu
}
ct=9361119
cv:e7=Fn38000(m,w,ct,6)
a=m.M
if e7==0{goto cw
}
cx:if l3!=0{goto cy
}
cu=9362088
cz:e9=Fn38000(m,w,cr+cu,2)
a=m.M
if e9!=0{L=0
goto o
}
fa=Fn37990(m,w+2,aK)
a=m.M
L=base.B2i32(fa==0)
o:if L!=0{goto cA
}
aL=aI
cB:cy=cq+1
fo= *_i32(a,uint32(aL)+8)
if uint32(cy)<uint32(fo){aH=aH+8
aI=aL
cq=cy
goto ct
}
fp= *_i32(a,uint32(c)+168)
cz=base.B2i32(uint32(fp)<2)
goto bP
cu:ct=9362102
goto cv
cw:e8=Fn37990(m,w+6,aK)
a=m.M
if e8==0{L=cs
goto o
}
goto cx
cy:cu=9362106
goto cz
cA:l= *_i32(a,uint32(aJ))
cv=Fn37981(m,l,b+424,10)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
cw=int32(*_u8(a,uint32(l)))
if cw==0{goto K
}
fc= *_i32(a,uint32(b)+424)
fd=int32(*_u8(a,uint32(fc)))
if fd!=0{goto K
}
if uint32(cv)<4{cx=cv
goto L
}
K:fe=Fn37990(m,l,8682035)
a=m.M
if fe==0{goto cC
}
ff=Fn37990(m,l,8682067)
a=m.M
if ff==0{goto cD
}
switch cw-99{case 0:goto cE
default:case 14:goto cF
}
p:fj= *_i32(a,uint32(l0)+8)
fk= *_i32(a,uint32(aJ))
*_i32(a,uint32(b)+304)=fk
Fn25952(m,fj,8628010,b+304)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
e=19
goto b
L: *_i32(a,uint32(f)+96)=cx
fn= *_i32(a,uint32(l0))
aL=fn
goto cB
h:fm= *_i32(a,uint32(N)+4)
cx=fm
goto L
cC:N=27922912
goto h
cD:N=27922920
goto h
cF:fi=int32(*_u8(a,uint32(l)+1))
if fi!=0{goto p
}
N=27922936
goto h
cE:fg=int32(*_u8(a,uint32(l)+1))
if fg!=113{goto p
}
fh=int32(*_u8(a,uint32(l)+2))
if fh!=0{goto p
}
N=27922928
goto h
bQ:cA=52
goto bR
bS:aM=cB
goto bT
bU:O=63
goto bV
bW:cD=48
goto bX
bY:aN=cE
goto bZ
b0:P=63
goto b1
b2:aP=O
aQ=P
goto G
b3:cH=cG
goto b4
b5:cJ=cI
goto b6
b7:Q=262144
goto b8
I:fu=25350780
fv= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(g)+20)=f
*_i32(a,uint32(g)+4)=fu
cN=0
*_i32(a,uint32(g)+24)=cN
*_i32(a,uint32(g)+16)=Q
*_i32(a,uint32(g))=fv
fw= *(*int32)(unsafe.Add(a,_consts[27]))
cO=m.T0[fw].(func(*base.Module,int32)int32)(m,g)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
if cO==0{j=cN
goto c
}
cP= *_i32(a,uint32(g)+24)
if cP!=0{goto cG
}
cQ=0
cH: *_i32(a,uint32(g)+12)=cQ
Fn26094(m,g)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
j=cO
goto c
H:if g==0{cR=cK
goto cc
}
j=cK
goto c
b9:cM=0
goto ca
cb:if aS&262144==0{j=aR
goto c
}
goto I
cG:fy= *_i32(a,uint32(cP))
cQ=fy
goto cH
cd:fA= *_i32(a,uint32(l0)+8)
fB= *_i32(a,uint32(l0)+4)
Fn26089(m,fA,9551858,fB+44)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
e=1
goto b
ce: *_i32(a,uint32(b)+288)=h
fE=Fn26095(m,cS+44,25,b+288)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
goto cf
cg:fG= *_i32(a,uint32(d))
*_i32(a,uint32(b)+272)=1
fH=Fn26095(m,fG+44,31,b+272)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
goto ch
ci:fJ= *_i32(a,uint32(d))
*_i32(a,uint32(b)+256)=l4
fK=Fn26095(m,fJ+44,34,b+256)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto cj
ck:fM= *_i32(a,uint32(d))
*_i32(a,uint32(b)+240)=l5
fN=Fn26095(m,fM+44,33,b+240)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
goto cl
J:if at== -1{goto M
}
fV= *_i32(a,uint32(d))
*_i32(a,uint32(b)+208)=at
fW=Fn26095(m,fV+44,13,b+208)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if fW==0{goto M
}
fY= *_i32(a,uint32(l0)+8)
fZ= *_i32(a,uint32(l0)+4)
Fn26089(m,fY,9542681,fZ+44)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
e=1
goto b
M:if l3==0{goto cI
}
c0=1
cJ:gd= *_i32(a,uint32(d))
*_i32(a,uint32(b)+128)=c0
ge=Fn26095(m,gd+44,52,b+128)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
cK:gg= *_i32(a,uint32(f))
if gg==2{goto cL
}
cM:if b0!=0{goto N
}
gk= *_i32(a,uint32(d))
*_i32(a,uint32(b)+96)=bZ
gl=Fn26095(m,gk+44,24,b+96)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
if gl==0{goto N
}
gn= *_i32(a,uint32(l0)+8)
gp= *_i32(a,uint32(l0)+4)
Fn26089(m,gn,9542451,gp+44)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
e=1
goto b
cI:cV=int32(*_u16(a,uint32(l2)+76))
if cV!=2{goto cN
}
cO:cW=int32(*_u16(a,uint32(l2)+78))
if cW!=2{goto cP
}
cQ:cX=int32(*_u16(a,uint32(l2)+80))
if cX!=2{goto cR
}
cS:cY= *_i32(a,uint32(l2)+20)
if cY!=0{goto cT
}
cU:cZ= *_i32(a,uint32(l2)+16)
if cZ==0{goto cK
}
c0=cZ
goto cJ
cN:f1= *_i32(a,uint32(d))
*_i32(a,uint32(b)+192)=cV
f2=Fn26095(m,f1+44,45,b+192)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
goto cO
cP:f4= *_i32(a,uint32(d))
*_i32(a,uint32(b)+176)=cW
f5=Fn26095(m,f4+44,46,b+176)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto cQ
cR:f7= *_i32(a,uint32(d))
*_i32(a,uint32(b)+160)=cX
f8=Fn26095(m,f7+44,47,b+160)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
goto cS
cT:ga= *_i32(a,uint32(d))
*_i32(a,uint32(b)+144)=cY
gb=Fn26095(m,ga+44,48,b+144)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
goto cU
cL:gh= *_i32(a,uint32(d))
*_i32(a,uint32(b)+112)=1
gi=Fn26095(m,gh+44,157,b+112)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto cM
N:gr=Fn26090(m,l0,l3)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if gr==0{goto cV
}
gt= *_i32(a,uint32(l2)+8)
if gt!=12{goto f
}
gu= *_i32(a,uint32(d))
*_i32(a,uint32(b)+80)=0
gv=Fn26095(m,gu+44,59,b+80)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
if gv==0{goto f
}
gx= *_i32(a,uint32(l0)+8)
gy= *_i32(a,uint32(l0)+4)
Fn26089(m,gx,9542009,gy+44)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
e=1
goto b
cV:e=19
goto b
av:aV=c3
aW=1
goto w
au:c2=128
if l7&12==0{aV=c2
aW=1
goto w
}
c4=c2
c5=52
c6=48
goto aw
ax:aT=c7
goto ay
az:c9=63
goto aA
aB:aU=da
goto aC
aD:dc=63
goto aE
y:if l7&16!=0{goto cW
}
cX:if l7&32!=0{goto cY
}
cZ:if dd!=0{goto c0
}
c1:if l7&1073741824==0{goto f
}
g1=Fn26090(m,l0,l3)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
if g1!=0{goto f
}
e=19
goto b
x:if aW!=0{goto y
}
goto aX
aF:de=0
*_i32(a,uint32(c)+192)=de
dp=de
goto aW
aG:df=52
goto aH
aI:di=48
goto aJ
aK:aX=dj
goto aL
aM:aY=63
goto aN
aO:dl=dh
goto aP
aQ:aZ=dg
goto aR
aS:a0=aZ
goto aT
aU:do=63
goto aV
aY:a1=8
a2= *_i32(a,uint32(R)+4)
if a2==0{p=a1
goto i
}
if f==0{p=a1
goto i
}
dq= *_i32(a,uint32(R)+24)
if dq==0{p=a1
goto i
}
gF=int32(*_u8(a,uint32(a2)+8))
if gF&2==0{p=4
goto i
}
gG= *_i32(a,uint32(a2)+60)
gH=m.T0[gG].(func(*base.Module,int32,int32)int32)(m,dq,f)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
p=gH
i: *_i32(a,uint32(R)+8)=p
dr=p
goto aZ
a0:dt=8659884
goto a1
a2:dv=du
goto a3
a4:dw=S
goto a5
cW:gP= *_i32(a,uint32(d))
*_i32(a,uint32(b)+384)=l4
gQ=Fn26095(m,gP+44,34,b+384)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
goto cX
cY:gS= *_i32(a,uint32(d))
*_i32(a,uint32(b)+368)=l5
gT=Fn26095(m,gS+44,33,b+368)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
goto cZ
c0:dx= *_i32(a,uint32(d))
gV= *_i32(a,uint32(c)+168)
if gV&-2==2{goto c2
}
dy=dx
c3: *_i32(a,uint32(b)+336)=base.B2i32(h==0)
gZ=Fn26095(m,dy+44,31,b+336)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
goto c1
c2: *_i32(a,uint32(b)+352)=h
gW=Fn26095(m,dx+44,25,b+352)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
gY= *_i32(a,uint32(d))
dy=gY
goto c3
bd:g3= *_i32(a,uint32(l0)+8)
dA=1
*_i32(a,uint32(b)+4)=a4+dA
*_i32(a,uint32(b))=a5+dA
Fn25952(m,g3,9449028,b)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
e=24
goto b
be: *_i32(a,uint32(b)+64)=a4
g5=Fn26095(m,dz+44,12,b- -64)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
goto bf
bg:ei=al>>63
bm=al^ei-ei
bn=eh
am=bm
ej=bn
c4:ek=base.I64_rem_u_s(ej,am)
if ek!=0{bm=ek
bn=am
am=bm
ej=bn
goto c4
}
an=am
goto bh
bi:ir=base.I64_div_s(al,an)
*_u32(a,uint32(T)+4)=uint32(ir)
is=base.I64_div_s(bl,an)
*_u32(a,uint32(T))=uint32(is)
goto bj
j:g9= *_i32(a,uint32(V)+8)
*_i32(a,uint32(b)+552)=g9
it= *_i64(a,uint32(l1)+76)
*_i64(a,uint32(b)+424)=it
W=b+424
bo=int64(*_i32(a,uint32(W)))
el=bo>>63
em=bo^el-el
ao=int64(*_i32(a,uint32(W)+4))
if ao!=0{goto c5
}
aq=em
c6:if 2<=uint64(aq){goto c7
}
c8:X= *_i32(a,uint32(b)+428)
ha= *_i32(a,uint32(b)+424)
switch ha-1{case 0:goto c9
default:case 2:goto da
case 3:goto db
}
k:e=25
goto b
dc:V=24780476
goto j
dd:g8= *_i32(a,uint32(dB<<2)+uint32(_consts[28]))
V=g8
goto j
bm:if U!=5{goto g
}
V=24780488
goto j
bl:switch U-4{case 0:V=24780464
goto j
case 1:goto dc
default:goto g
}
bk:if base.I32_popcnt(U)!=1{goto g
}
dB=base.I32_ctz(U)
if uint32(dB)<4{goto dd
}
goto g
c5:en=ao>>63
bp=ao^en-en
bq=em
ap=bp
eo=bq
de:ep=base.I64_rem_u_s(eo,ap)
if ep!=0{bp=ep
bq=ap
ap=bp
eo=bq
goto de
}
aq=ap
goto c6
c7:iu=base.I64_div_s(ao,aq)
*_u32(a,uint32(W)+4)=uint32(iu)
iv=base.I64_div_s(bo,aq)
*_u32(a,uint32(W))=uint32(iv)
goto c8
l:dD= *_i32(a,uint32(Y)+8)
*_i32(a,uint32(b)+556)=dD
hc= *_i32(a,uint32(b)+552)
if dD|hc!=0{goto df
}
dg:Z=1
aa= *_i32(a,uint32(l2)+4)
ab= *_i32(a,uint32(l2))
if ab==Z{goto dh
}
dE=1
if aa==dE{dK=dE
goto O
}
base.MemoryFill(m,b+424,int32(0),int32(128))
*_i32(a,uint32(b)+468)=aa
*_i32(a,uint32(b)+464)=ab
*_i32(a,uint32(b)+456)=aa
*_i32(a,uint32(b)+452)=ab
ac= *_i32(a,uint32(d))
a6= *_i32(a,uint32(ac)+968)
*_i32(a,uint32(b)+424)=a6
dF=8
hg= *_i32(a,uint32(l2)+8)
if uint32(dF)<uint32(hg){goto di
}
dG=dF
dj: *_i32(a,uint32(b)+460)=dG
switch a6-2306{case 0:goto P
case 1,2:goto dk
case 3:goto dl
case 4:goto dm
default:}
switch a6-258{case 0:y=12
goto m
default:case 4:goto P
}
dk:y=16
m: *_i32(a,uint32(b)+516)=y
if l3==0{goto dn
}
dJ=1
*_i32(a,uint32(b)+448)=dJ
*_i64(a,uint32(b)+480)=4294967297
*_i32(a,uint32(b)+440)=dJ
hk= *_i32(a,uint32(l2)+52)
*_i32(a,uint32(b)+488)=hk
dY=0
dZ=56
d0=b+500
do:hY= *_i32(a,uint32(l2+dZ))
*_i32(a,uint32(d0))=hY
bg=dY
Q:d1= *_i32(a,uint32(d))
d2=l9&1
hZ= *_i32(a,uint32(d1)+972)
if hZ!=0{goto dp
}
d3=d2
dq:h0=Fn26101(m,d1+44,b+424,d3)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
if bg!=0{goto dr
}
ds:if h0!=0{goto dt
}
*_i32(a,uint32(b)+420)=0
ia= *_i32(a,uint32(d))
ea=Fn26102(m,ia+44,b+420)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
if ea!=0{goto du
}
dv:if ar==0{goto dw
}
dx:ik=Fn26085(m,l0,l10)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
if ik==0{goto dy
}
im= *_i32(a,uint32(d))
Fn26094(m,im+44)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
bj=0
ef= *_i32(a,uint32(d))
*_i32(a,uint32(ef)+40)=bj
io= *_i32(a,uint32(l1)+28)
if io==bj{e=bj
goto b
}
bk=ef
dz:ip= *_i32(a,uint32(bk)+972)
*_i32(a,uint32(bk)+972)=ip+1
dA:e=0
goto b
dB:Y=24780476
goto l
dC:hb= *_i32(a,uint32(dC<<2)+uint32(_consts[28]))
Y=hb
goto l
db:if X!=5{goto k
}
Y=24780488
goto l
da:switch X-4{case 0:Y=24780464
goto l
case 1:goto dB
default:goto k
}
c9:if base.I32_popcnt(X)!=1{goto k
}
dC=base.I32_ctz(X)
if uint32(dC)<4{goto dC
}
goto k
df:hd= *_i32(a,uint32(d))
*_i32(a,uint32(b)+48)=b+552
he=Fn26095(m,hd+44,11,b+48)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
goto dg
R:dP= *_i32(a,uint32(l2)+12)
if dP==4{goto dD
}
dR=3
dE:if a7!=0{goto dF
}
hS= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(b)+488)=hS
hT= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(b)+500)=hT
if dP==4{goto S
}
iw= *_i64(a,uint32(l2)+28)
*_i64(a,uint32(b)+492)=iw
ix= *_i64(a,uint32(l2)+40)
*_i64(a,uint32(b)+504)=ix
S:hU=int32(*_u16(a,uint32(l2)+76))
*_i32(a,uint32(b)+428)=hU
hV=int32(*_u16(a,uint32(l2)+78))
*_i32(a,uint32(b)+432)=hV
hW=int32(*_u16(a,uint32(l2)+80))
*_i32(a,uint32(b)+436)=hW
hX= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(b)+444)=hX
dY=a7
dZ=16
d0=b+448
goto do
O:hl= *_i32(a,uint32(d))
hm= *_i32(a,uint32(hl)+968)
dL=0
hn=Fn26104(m,b+424,hm,ab,dK,dL,dL)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if l3==0{a7=Z
goto R
}
dM=1
*_i32(a,uint32(b)+440)=dM
*_i32(a,uint32(b)+448)=dM
hp= *_i32(a,uint32(l2)+4)
if hp==0{bg=Z
goto Q
}
hq= *_i32(a,uint32(l2))
hr= *_i32(a,uint32(l2)+8)
dN=hq<<(uint(base.B2i32(8<uint32(hr)))%32)
ad=0
dG:if dN!=0{goto dH
}
dI:dO=ad+1
hw= *_i32(a,uint32(l2)+4)
if uint32(dO)<uint32(hw){ad=dO
goto dG
}
bg=Z
goto Q
dh:dK=aa
goto O
di:dG=16
goto dj
dm:y=48
goto m
dl:y=32
goto m
P:y=24
goto m
dn:hh= *_i32(a,uint32(ac)+956)
if hh!=0{goto dJ
}
hi= *_i32(a,uint32(ac)+960)
*_i32(a,uint32(b)+480)=hi
hj= *_i32(a,uint32(ac)+964)
dI=hj
dK: *_i32(a,uint32(b)+484)=dI
a7=0
goto R
dJ:dH=1
*_i32(a,uint32(b)+480)=dH
dI=dH
goto dK
dH:hs= *_i32(a,uint32(b)+488)
ht= *_i32(a,uint32(b)+500)
hu= *_i32(a,uint32(l2)+52)
hv= *_i32(a,uint32(l2)+56)
base.MemoryCopy(m,hs+ht*ad,hu+hv*ad,dN)
goto dI
dD:dQ=1
*_i32(a,uint32(b)+440)=dQ
dR=dQ
goto dE
dF:hx= *_i32(a,uint32(l2)+8)
k=0
dL:ae=0
if k!=0{goto dM
}
dN:hB= *_i32(a,uint32(l2))
af=hB
q:dS=af
dO:ag=0
if k!=0{goto dP
}
dQ:hF= *_i32(a,uint32(l2)+4)
ah=hF
r:z=ah
dR:if z==0{goto s
}
A=dS<<(uint(base.B2i32(8<uint32(hx)))%32)
ai=k<<2
ba=b+500+ai
bb=b+488+ai
bc=ai+(l2+36)
bd=ai+(l2+24)
dT=0
if z!=1{goto dS
}
bf=dT
dT:if A==0{goto s
}
hO= *_i32(a,uint32(bb))
hP= *_i32(a,uint32(ba))
hQ= *_i32(a,uint32(bd))
hR= *_i32(a,uint32(bc))
base.MemoryCopy(m,hO+hP*bf,hQ+hR*bf,A)
s:dX=k+1
if dX!=dR{k=dX
goto dL
}
goto S
dM:if uint32(k)<=2{goto dU
}
if k!=3{af=ae
goto q
}
hA= *_i32(a,uint32(l2)+52)
if hA==0{af=ae
goto q
}
goto dN
dU:hy= *_i32(a,uint32(l2)+12)
switch hy-2{case 0,1:goto dV
case 2:af=ae
goto q
default:a8=ae
}
dW:hz= *_i32(a,uint32(l2))
dS=int32(uint32(a8+hz)>>(uint(a8)%32))
goto dO
dV:a8=1
goto dW
dP:if uint32(k)<=2{goto dX
}
if k!=3{ah=ag
goto r
}
hE= *_i32(a,uint32(l2)+52)
if hE==0{ah=ag
goto r
}
goto dQ
dX:hC= *_i32(a,uint32(l2)+12)
switch hC-3{case 0:goto dY
case 1:ah=ag
goto r
default:a9=ag
}
dZ:hD= *_i32(a,uint32(l2)+4)
z=int32(uint32(a9+hD)>>(uint(a9)%32))
goto dR
dY:a9=1
goto dZ
dS:B=dT
d0:dU=0
dV=base.B2i32(A==dU)
if dV==dU{goto d1
}
d2:if dV==0{goto d3
}
d4:be=B+2
if z&-2!=be{B=be
goto d0
}
if z&1==0{goto s
}
bf=be
goto dT
d1:hG= *_i32(a,uint32(bb))
hH= *_i32(a,uint32(ba))
hI= *_i32(a,uint32(bd))
hJ= *_i32(a,uint32(bc))
base.MemoryCopy(m,hG+hH*B,hI+hJ*B,A)
goto d2
d3:hK= *_i32(a,uint32(bb))
dW=B+1
hL= *_i32(a,uint32(ba))
hM= *_i32(a,uint32(bd))
hN= *_i32(a,uint32(bc))
base.MemoryCopy(m,hK+dW*hL,hM+hN*dW,A)
goto d4
dp:d3=d2|58195968
goto dq
dr:q=b+424
if q==0{goto T
}
Fn26106(m,q)
a=m.M
d4= *_i32(a,uint32(q)+108)
if d4==0{goto U
}
h2= *_i32(a,uint32(q)+112)
if h2==0{goto U
}
Fn26114(m,d4)
a=m.M
U:h3= *_i32(a,uint32(q)+116)
if h3==0{goto T
}
Fn38023(m,q)
a=m.M
T:goto ds
dt:h4= *_i32(a,uint32(l0)+8)
d5= *_i32(a,uint32(l0)+4)
C=d5+44
if C==0{goto d5
}
h5= *_i32(a,uint32(C)+8)
h6=Fn26091(m,h5)
a=m.M
d6=h6
d6:bh=0
if C==bh{aj=bh
goto V
}
h7= *_i32(a,uint32(C)+8)
if h7==0{aj=bh
goto V
}
d7= *_i32(a,uint32(C)+24)
if d7!=0{goto d7
}
d8=d5+56
d8:h8= *_i32(a,uint32(d8))
aj=h8
V: *_i32(a,uint32(b)+20)=d6
*_i32(a,uint32(b)+16)=9556549
if aj!=0{goto d9
}
d9=8797191
ea: *_i32(a,uint32(b)+24)=d9
Fn25952(m,h4,8623177,b+16)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
e=1
goto b
d5:d6=8659884
goto d6
d7:d8=d7
goto d8
d9:d9=aj
goto ea
du:D=ea
eb:ic= *_i32(a,uint32(D))
if ic==0{goto ec
}
ed:ih= *_i32(a,uint32(d))
ec=Fn26102(m,ih+44,b+420)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
if ec!=0{D=ec
goto eb
}
goto dv
ec:id= *_i32(a,uint32(D)+8)
ie= *_i32(a,uint32(D)+12)
ig= *_i32(a,uint32(D)+28)
bi=Fn26029(m,l10)
a=m.M
if bi==0{goto ee
}
eb=Fn25956(m,bi,id,ie)
a=m.M
if eb!=0{goto ef
}
*_i32(a,uint32(bi)+8)=ig&1
ak=0
W:if ak!=0{e=ak
goto b
}
goto ed
ee:ak=26
goto W
ef:Fn26030(m,l10)
a=m.M
ak=eb
goto W
dw:ed= *_i32(a,uint32(l1)+28)
if ed==0{goto dA
}
ee= *_i32(a,uint32(d))
ij= *_i32(a,uint32(ee)+972)
if ed!=ij{bk=ee
goto dz
}
goto dx
dy:e=1
goto b
}
func Fn27091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,eT,e,eU,b,eV,eW,eX,eY,eZ,af,i,cg,e0,ch,e1 int32
var A,ci,e2,cj,ck,e3,cl,e4,a9,ba,bb,e5,bc,bd,cm,e6 int32
var cn,be,co,e7,cp,bf,cq,e8,e9,cr,cs,ct,bg,cu,ag,fa int32
var fb,cv,cw,cx,fc,ah,cy,cz,fd,cA,fe,bh,ff,ai,cB,fg int32
var fh,fi,cC,K,L,fj,fk,h,k,N,bi,aj,fl,cD,O,bj int32
var ak,fm,cE,cF,cG,q,B,r,C,cH,fn,fo,fp,fq,fr,cI int32
var P,fs,cJ,bk,cK,bl,ft,bm,fu,fv,fw,fx,cL,bn,cM,al int32
var fy,fz,cN,cO,cP,cQ,am,s,bo,an,cR,ao,bp,bq,ap,fA int32
var fB,t,fC,fD,fE,cS,fF,fG,fH,cT,cU,br,fI,cV,bs,bt int32
var fJ,Q,R,bu,aq,fK,cW,S,T,bv,ar,fL,cX,cY,cZ,as int32
var D,at,au,av,aw,ax,c0,fM,fN,fO,fP,fQ,c1,c2,fR,fS int32
var fT,fU,c3,bw,c4,ay,fV,fW,az,bx,c5,c6,c7,aA,by,c8 int32
var aB,bz,fX,fY,c9,fZ,f0,f1,f2,f3,f4,f5,f6,f7,da,f8 int32
var f9,db,dc,bA,bB,ga,E,gb,dd,gc,gd,de,ge,gf,gg,df int32
var dg,gh,bC,gi,gj,aC,dh,di,bD,dj,U,gk,gl,gm,dk,aD int32
var dl,dm,aE,bE,bF,aF,dn,do,gn,g,aG,dp,gp,gq,bG,dq int32
var gr,gs,gt,gu,gv,gw,gx,gy,gz,dr,aH,gA,gB,gC,gD,gE int32
var gF,gG,gH,gI,gJ,gK,ds,gL,aI,l,F,u,v,bH,gM,dt int32
var bI,gN,du,dv,dw,dx,dy,dz,dA,aJ,aK,dB,aL,dC,aM,aN int32
var gO,dD,dE,gP,gQ,gR,gS,bJ,bK,bL,gT,gU,gV,n,gW,dF int32
var bM,dG,aO,gX,gY,aP,gZ,bN,dH,dI,V,w,j,W,g0,dJ int32
var x,dK,g1,dL,dM,g2,aQ,dN,bO,y,g3,g4,aR,dO,f,dP int32
var g5,G,bP,aS,bQ,aT,bR,bS,bT,dQ,g6,g7,dR,dS,dT,g8 int32
var g9,ha,hb,dU,aU,X,z,hc,o,bU,hd,he,hf,hg,hh,dV int32
var aV,dW,hi,hj,hk,hl,hm,hn,dX,ho,hp,hq,bV,dY,hr,hs int32
var ht,dZ,d0,d1,d2,bW,d3,hu,hv,hw,d4,d5,d6,d7,bX,hx int32
var d8,hy,Y,d9,hz,ea,Z,eb,bY,hA,hB,hC,ec,hD,hE,ed int32
var aW,bZ,hF,hG,hH,hI,hJ,hK,hL,aa,hM,hN,hO,ee,ef,b0 int32
var b1,hP,eg,aX,eh,b2,b3,b4,H,hQ,hR,hS,aY,hT,hU,aZ int32
var hV,ei,hW,hX,ej,ek,el,em,a0,a1,b5,b6,b7,b8,en,eo int32
var ep,hY,hZ,h0,h1,b9,h2,h3,h4,h5,h6,h7,h8,I,h9,ia int32
var ib,eq,a2,ic,id,ie,ig,er,es,et,ca,ih,eu,ii,ij,a3 int32
var ik,a4,il,im,in,io,ip,iq,ir,is,ev,it,c,ew,p,ex int32
var iu,ab,ey,ez,cb,a5,iv,eA,iw,ix,eB,iy,iz,ac,eC,cc int32
var eD,iA,eE,iB,iC,cd,ce,cf,a6,iD,iE,eF,iF,iG,iH,eG int32
var iI,iJ,iK,iL,iM,iN,iO,eH,eI,iP,iQ,iR,eJ,iS,iT,eK int32
var iU,iV,iW,J,iX,iY,ad,eL,iZ,i0,i1,ae,i2,i3,eM,i4 int32
var i5,i6,i7,i8,i9,ja,jb,jc,jd,je,eN,eO,jf,jg,jh,eP int32
var eQ,ji,jj,jk,jl,jm,jn,jo,jp,jq,jr,js,jt,ju,jv,jw int32
var jx,jy int32
var eR,jz,jA,jB,jC,jD,jE,jF,jG,jH,jI,jJ,jK,jL,jM,eS int64
var a7,a8 int64
_,_,_,_,_,_=fl,fm,fK,fL,gM,gN
d=0
eT=m.G0
e=eT-32
m.G0=e
eU= *_i32(a,uint32(l0)+uint32(_consts[29]))
*_i32(a,uint32(l0)+uint32(_consts[30]))=eU
b=l0+11232
if l6==d{goto g
}
eV= *_i32(a,uint32(l0)+uint32(_consts[31]))
if eV!=0{goto h
}
eW= *_i32(a,uint32(l0)+uint32(_consts[32]))
if eW!=0{goto h
}
eX= *_i32(a,uint32(l0)+uint32(_consts[33]))
if eX!=0{goto h
}
eY= *_i32(a,uint32(l0)+uint32(_consts[34]))
cv=eY
M:cw=int32(*_u8(a,uint32(cv)+76))
cx=int32(69696)<<(uint(cw)%32)
fc= *_i32(a,uint32(l0)+uint32(_consts[35]))
if cx==fc{goto g
}
ah=0
N:if ah!=8{goto O
}
*_i64(a,uint32(l0)+uint32(_consts[35]))=0
fe= *_i32(a,uint32(l0)+uint32(_consts[36]))
Fn26114(m,fe)
a=m.M
bh=0
*_i32(a,uint32(l0)+uint32(_consts[36]))=bh
ff= *_i32(a,uint32(l0)+uint32(_consts[37]))
Fn26114(m,ff)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[37]))=bh
ai=bh
P:if ai==8{goto Q
}
cB=ai+(l0+280508)
fg= *_i32(a,uint32(cB))
Fn26114(m,fg)
a=m.M
*_i32(a,uint32(cB))=0
ai=ai+4
goto P
g:fi= *_i32(a,uint32(l0)+uint32(_consts[34]))
cC=int32(*_u8(a,uint32(fi)+77))
K= *_i32(a,uint32(l0)+uint32(_consts[38]))
L= *_i32(a,uint32(l0)+uint32(_consts[39]))
if L<2{aI=K
goto m
}
if K==0{goto n
}
fj= *_i32(a,uint32(l0)+uint32(_consts[40]))
if fj!=0{goto n
}
if l4<l5{goto o
}
R:aI=1
m:l= *_i32(a,uint32(l0)+uint32(_consts[41]))
F= *_i32(a,uint32(l0)+uint32(_consts[42]))
u= *_i32(a,uint32(l0)+uint32(_consts[43]))
v= *_i32(a,uint32(l0)+uint32(_consts[44]))
if aI!=0{goto S
}
dA= *_i32(a,uint32(l0)+uint32(_consts[45]))
aJ=l
aK=d
dB=dA
aL=d
dC=dA
aM=F
T:if aM<=aK{c=l1
goto b
}
if aJ<=aL{c=l1
goto b
}
if l5<l*aK+aL{c=l1
goto b
}
if(aM-1)*l+aJ<=l4{c=l1
goto b
}
aN=l0+280552
if aI!=0{goto U
}
gR=int32(*_u8(a,uint32(l0)+uint32(_consts[46])))
Fn27095(m,l0,l1,l2,aN,l4,l5)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
bJ=gR^1
bK=0
p:bL=l*F
gT= *_i32(a,uint32(l0)+uint32(_consts[47]))
if gT!=0{goto V
}
W:Fn27096(m,l0,bL)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
X:n=l0+27584
gW= *_i32(a,uint32(l0)+uint32(_consts[48]))
if gW!=0{goto q
}
dF=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){aO=dF
goto r
}
bM=Fn38022(m,32787)
a=m.M
if bM==0{aO=dF
goto r
}
dG=(bM+19)& -16
*_i32(a,uint32(dG-4))=bM
aO=dG
r: *_i32(a,uint32(l0)+uint32(_consts[48]))=aO
if aO!=0{goto q
}
gX= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn26098(m,gX,2,8805944,0)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
q: *_i32(a,uint32(l0)+uint32(_consts[49]))=17317
*_i32(a,uint32(l0)+uint32(_consts[50]))=17318
aP=17319
*_i32(a,uint32(l0)+uint32(_consts[51]))=aP
*_i32(a,uint32(l0)+uint32(_consts[52]))=aP
*_i32(a,uint32(l0)+uint32(_consts[53]))=aP
*_i32(a,uint32(l0)+uint32(_consts[54]))=aP
*_i32(a,uint32(l0)+uint32(_consts[52]))=17320
*_i32(a,uint32(l0)+uint32(_consts[54]))=17321
*_i32(a,uint32(l0)+uint32(_consts[49]))=17322
*_i32(a,uint32(l0)+uint32(_consts[50]))=17323
*_i32(a,uint32(l0)+uint32(_consts[51]))=17324
*_i32(a,uint32(l0)+uint32(_consts[53]))=17325
base.MemoryCopy(m,n,l0,int32(11232))
*_i32(a,uint32(l0)+uint32(_consts[55]))=0
jz= *_i64(a,uint32(l0)+uint32(_consts[56]))
*_i64(a,uint32(l0)+uint32(_consts[57]))=jz
gZ= *_i32(a,uint32(l0)+uint32(_consts[36]))
*_i32(a,uint32(l0)+uint32(_consts[58]))=gZ
jA= *_i64(a,uint32(l0)+uint32(_consts[59]))
*_i64(a,uint32(l0)+uint32(_consts[60]))=jA
bN=l0+334644
dH=l0+31608
dI=l0+38816
V=aK
Y:if V!=aM{goto Z
}
iq= *_i32(a,uint32(l0)+uint32(_consts[38]))
if iq!=0{goto aa
}
is= *_i32(a,uint32(l0)+uint32(_consts[47]))
ev=is+l5*21344
ab:it= *_i32(a,uint32(ev+24)+4)
c=it
b: *_i32(a,uint32(l3))=c
if cC!=0{goto ac
}
ad:iG= *_i32(a,uint32(l0)+uint32(_consts[41]))
iH= *_i32(a,uint32(l0)+uint32(_consts[42]))
if l5!=iG*iH-1{goto i
}
eG=l0+27528
iI= *_i32(a,uint32(l0)+uint32(_consts[61]))
Fn26212(m,b,l0+27548,eG,iI,1)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
iK=int32(*_u8(a,uint32(l0)+uint32(_consts[62])))
if iK!=0{goto c
}
iL= *_i32(a,uint32(l0)+uint32(_consts[63]))
if iL!=0{goto c
}
iM= *_i32(a,uint32(l0)+uint32(_consts[64]))
if iM==0{goto ae
}
af:iO= *_i32(a,uint32(l0)+uint32(_consts[65]))
if cC!=0{goto ag
}
eH=3
ah:eI=0
iP= *_i32(a,uint32(l0)+uint32(_consts[66]))
iQ= *_i32(a,uint32(l0)+uint32(_consts[61]))
Fn26894(m,iO+1228,b,l0,0,eH,eI,iP,iQ,l0+27292,eI)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
ai:eJ=0
iS= *_i32(a,uint32(l0)+uint32(_consts[67]))
if iS!=0{J=eJ
goto d
}
iT=int32(*_u8(a,uint32(l0)+uint32(_consts[68])))
if iT!=0{J=eJ
goto d
}
eK=1
iU= *_i32(a,uint32(l0)+uint32(_consts[69]))
if iU!=0{J=eK
goto d
}
iV= *_i32(a,uint32(l0)+uint32(_consts[70]))
if iV!=0{J=eK
goto d
}
iW= *_i32(a,uint32(l0)+uint32(_consts[71]))
J=base.B2i32(iW!=0)
d:iX= *_i32(a,uint32(l0)+uint32(_consts[72]))
iY= *_i32(a,uint32(l0)+uint32(_consts[73]))
ad=(J^ -1)&base.B2i32(iX==iY)
eL=1
iZ= *_i32(a,uint32(l0)+uint32(_consts[31]))
if iZ!=0{ae=eL
goto s
}
i0= *_i32(a,uint32(l0)+uint32(_consts[32]))
if i0!=0{ae=eL
goto s
}
i1= *_i32(a,uint32(l0)+uint32(_consts[33]))
ae=base.B2i32(i1!=0)
s:if ad==0{goto aj
}
if ae==0{goto c
}
eP= *_i32(a,uint32(l0)+uint32(_consts[74]))
eQ= *_i32(a,uint32(l0)+uint32(_consts[61]))
if 2<=eQ{goto ak
}
Fn26196(m,eP,b,ad,l0+27384)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
c:jl= *_i32(a,uint32(l0)+uint32(_consts[75]))
if jl==0{goto al
}
Fn26098(m,l0+334644,7,9477182,0)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
t:js= *_i32(a,uint32(l0)+uint32(_consts[38]))
if js==0{goto am
}
an:jv= *_i32(a,uint32(l0)+uint32(_consts[76]))
if jv==0{goto i
}
jw= *_i32(a,uint32(l0)+uint32(_consts[34]))
jx= *_i32(a,uint32(jw)+40)
if jx!=0{goto i
}
jy= *_i32(a,uint32(l0)+uint32(_consts[77]))
*_i32(a,uint32(l0)+uint32(_consts[77]))=jy+1
i:m.G0=e+32
return
h:Fn26215(m,b,1)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
af=0
i=l0+25088
ao:cg= *_i32(a,uint32(l0)+uint32(_consts[34]))
e0=int32(*_u8(a,uint32(cg)+77))
if e0!=0{goto ap
}
ch=3
aq:if uint32(ch)<=uint32(af){cv=cg
goto M
}
e1=m.G0
A=e1-16
m.G0=A
ci=0
e2= *_i32(a,uint32(l0)+uint32(_consts[73]))
if base.B2i32(af!=ci)==ci{goto ar
}
ck= *_i32(a,uint32(l0)+uint32(_consts[34]))
e3= *_i32(a,uint32(ck)+100)
cl=0
e4= *_i32(a,uint32(ck)+96)
a9=base.B2i32(e3!=cl)
ba=base.B2i32(e4!=cl)
as:bb=1
*_i32(a,uint32(A+12))=(e2+int32(uint32(int32(1)<<(uint(ba)%32))>>(uint(bb)%32)))>>(uint(ba)%32)
e5= *_i32(a,uint32(l0)+uint32(_consts[78]))
*_i32(a,uint32(A+8))=(e5+int32(uint32(bb<<(uint(a9)%32))>>(uint(bb)%32)))>>(uint(a9)%32)
bc=1
bd= *_i32(a,uint32(i)+4)
cm=bd>>(uint(bc)%32)
e6= *_i32(a,uint32(A)+12)
cn=base.I32_div_s(cm+e6,bd)
if cn<=bc{goto at
}
be=cn
au: *_i32(a,uint32(i)+16)=be
co=1
e7= *_i32(a,uint32(A)+8)
cp=base.I32_div_s(e7+cm,bd)
if cp<=co{goto av
}
bf=cp
aw: *_i32(a,uint32(i)+12)=bf
*_i32(a,uint32(i)+8)=be*bf
cq= *_i32(a,uint32(i)+20)
if cq!=0{goto ax
}
ay:e9= *_i32(a,uint32(i)+8)
cr=e9<<6
cs=0
ct=19
if uint64(2147418112-base.I64_extend_i32_u(ct))<uint64(base.I64_extend_i32_u(cr)){ag=cs
goto u
}
bg=Fn38022(m,cr+ct)
a=m.M
if bg==0{ag=cs
goto u
}
cu=(bg+19)& -16
*_i32(a,uint32(cu-4))=bg
ag=cu
u: *_i32(a,uint32(i)+20)=ag
if ag==0{goto az
}
aA:m.G0=A+16
af=af+1
i=i+44
goto ao
a:return
ap:ch=1
goto aq
ar:cj=0
a9=cj
ba=cj
goto as
at:be=bc
goto au
av:bf=co
goto aw
ax:e8= *_i32(a,uint32(cq-4))
Fn38023(m,e8)
a=m.M
goto ay
az:fa= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn26098(m,fa,2,8701969,0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto aA
Q:Fn27092(m,b,l0+27584,cx,cw)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto g
O:cy=ah+(l0+280484)
cz= *_i32(a,uint32(cy))
fd= *_i32(a,uint32(l0)+uint32(_consts[79]))
if fd!=0{goto aB
}
cA=cz
aC:Fn26114(m,cA)
a=m.M
*_i32(a,uint32(cy))=0
ah=ah+4
goto N
aB:cA=cz<<1
goto aC
aD:f9= *_i32(a,uint32(l0)+uint32(_consts[80]))
if f9==s{goto v
}
db=0
if db<P{goto aE
}
dc=db
aF:bA=21308
bB=dc
aG:if bB==0{goto aH
}
ga= *_i32(a,uint32(l0)+uint32(_consts[47]))
E=ga+bA
if E!=0{goto aI
}
aJ: *_i32(a,uint32(E))=s
dd=Fn26111(m,8,s<<2)
a=m.M
*_i32(a,uint32(E+4))=dd
if dd==0{goto aK
}
aL:de=1
*_i32(a,uint32(E+8))=de
bA=bA+21344
bB=bB-de
goto aG
w:if ax<=aw{c=l1
goto b
}
if av<=at{c=l1
goto b
}
if l5<D*aw+at{c=l1
goto b
}
if(ax-1)*D+av<=l4{c=l1
goto b
}
c0=l0+280552
Fn27093(m,l0)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN= *_i32(a,uint32(l0)+uint32(_consts[38]))
if fN!=0{goto aM
}
Fn27095(m,l0,l1,l2,c0,l4,l5)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
c1=0
aN:c2=l5-l4
fR= *_i32(a,uint32(l0)+uint32(_consts[47]))
if fR!=0{goto aO
}
aP:Fn27096(m,l0,as)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
aQ:fU= *_i32(a,uint32(l0)+uint32(_consts[48]))
if fU!=0{goto x
}
c3=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){ay=c3
goto y
}
bw=Fn38022(m,32787)
a=m.M
if bw==0{ay=c3
goto y
}
c4=(bw+19)& -16
*_i32(a,uint32(c4-4))=bw
ay=c4
y: *_i32(a,uint32(l0)+uint32(_consts[48]))=ay
if ay!=0{goto x
}
fV= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn26098(m,fV,2,8805944,0)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
x:if c2<L{goto aR
}
az=L
aS:bx=0
if bx<au{goto aT
}
c5=bx
aU:c6=0
if c6<D{goto aV
}
c7=c6
aW:aA=0
by=bx
aX:if aA!=c5{goto aY
}
Fn27098(m,l0,D,au,aw,ax,at,av,l4,l5)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
Fn27100(m,l0,17312,az)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
Fn27101(m,l0,l2,az)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
Fn27102(m,l0,az)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
f3= *_i32(a,uint32(l0)+uint32(_consts[75]))
if f3!=0{goto aZ
}
a0:f5= *_i32(a,uint32(l0)+uint32(_consts[38]))
if f5!=0{goto a1
}
f7= *_i32(a,uint32(l0)+uint32(_consts[47]))
da=f7+l5*21344
a2:f8= *_i32(a,uint32(da+24)+4)
c=f8
goto b
o:fJ= *_i32(a,uint32(l0)+uint32(_consts[40]))
if fJ==0{goto R
}
Q= *_i32(a,uint32(l0)+uint32(_consts[43]))
R= *_i32(a,uint32(l0)+uint32(_consts[41]))
if Q<R{goto a3
}
bu=R
a4:aq=0
fK=base.B2i32(aq<=Q)
if aq<=Q{goto a5
}
cW=aq
a6:S= *_i32(a,uint32(l0)+uint32(_consts[44]))
T= *_i32(a,uint32(l0)+uint32(_consts[42]))
if S<T{goto a7
}
bv=T
a8:ar=0
fL=base.B2i32(ar<=S)
if ar<=S{goto a9
}
cX=ar
ba:if aq<=Q{goto bb
}
cY=R
bc:if ar<=S{goto bd
}
cZ=T
be:as=R*T
D=R
at=cW
au=T
av=cY
aw=cX
ax=cZ
goto w
n:fk= *_i32(a,uint32(l0)+uint32(_consts[81]))
if fk!=0{goto bf
}
if l5<=l4{aI=K
goto m
}
if K!=0{goto o
}
bs= *_i32(a,uint32(l0)+uint32(_consts[42]))
bt= *_i32(a,uint32(l0)+uint32(_consts[41]))
as=bs*bt
D=bt
at=d
au=bs
av=bt
aw=d
ax=bs
goto w
bf:h= *_i32(a,uint32(l0)+uint32(_consts[41]))
k= *_i32(a,uint32(l0)+uint32(_consts[42]))
if K==0{goto bg
}
N= *_i32(a,uint32(l0)+uint32(_consts[43]))
if N<h{goto bh
}
bi=h
bi:aj=0
fl=base.B2i32(aj<=N)
if aj<=N{goto bj
}
cD=aj
bk:O= *_i32(a,uint32(l0)+uint32(_consts[44]))
if O<k{goto bl
}
bj=k
bm:ak=0
fm=base.B2i32(ak<=O)
if ak<=O{goto bn
}
cE=ak
bo:if aj<=N{goto bp
}
cF=h
bq:if ak<=O{goto br
}
cG=k
bs:q=cE
B=cF
r=cD
C=cG
bt:if C<=q{c=l1
goto b
}
if B<=r{c=l1
goto b
}
if l5<h*q+r{c=l1
goto b
}
if(C-1)*h+B<=l4{c=l1
goto b
}
cH=l0+280552
Fn27093(m,l0)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo= *_i32(a,uint32(l0)+uint32(_consts[38]))
if fo!=0{goto bu
}
Fn27095(m,l0,l1,l2,cH,l4,l5)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
cI=0
bv:P=h*k
fs= *_i32(a,uint32(l0)+uint32(_consts[47]))
if fs==0{goto z
}
cJ= *_i32(a,uint32(l0)+uint32(_consts[82]))
if P==cJ{goto A
}
bk=0
cK=cJ
bl=21308
bw:if cK<=bk{goto z
}
ft= *_i32(a,uint32(l0)+uint32(_consts[47]))
bm=ft+bl
if bm!=0{goto bx
}
by:fv= *_i32(a,uint32(l0)+uint32(_consts[82]))
bk=bk+1
cK=fv
bl=bl+21344
goto bw
bg:q=d
B=h
r=d
C=k
goto bt
bh:bi=N
goto bi
bj:cD=bi
goto bk
bl:bj=O
goto bm
bn:cE=bj
goto bo
bp:cF=bi+1
goto bq
br:cG=bj+1
goto bs
bu:fp=Fn27094(m,l0,l1,l2,cH)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
cI=fp
goto bv
A:fx= *_i32(a,uint32(l0)+uint32(_consts[48]))
if fx!=0{goto B
}
cL=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){al=cL
goto C
}
bn=Fn38022(m,32787)
a=m.M
if bn==0{al=cL
goto C
}
cM=(bn+19)& -16
*_i32(a,uint32(cM-4))=bn
al=cM
C: *_i32(a,uint32(l0)+uint32(_consts[48]))=al
if al!=0{goto B
}
fy= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn26098(m,fy,2,8805944,0)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
B:cN=0
if cN<k{goto bz
}
cO=cN
bA:cP=0
if cP<h{goto bB
}
cQ=cP
bC:am=0
s=d
bo=d
an=d
bD:if an==cO{goto aD
}
cR=0
ao=cR
bp=cR
bq=am
ap=s
bE:if ao==cQ{goto bF
}
fA= *_i32(a,uint32(l0)+uint32(_consts[47]))
fB= *_i32(a,uint32(l0)+uint32(_consts[41]))
t=fA+bo*fB+bp
Fn26144(m,t,b,an)
a=m.M
Fn26145(m,t,b,ao)
a=m.M
fC= *_i32(a,uint32(t)+4)
fD= *_i32(a,uint32(t))
fE= *_i32(a,uint32(l0)+uint32(_consts[34]))
cS= *_i32(a,uint32(fE)+36)
if ap<=int32(int64(fC+(fD^-1))+int64(int32(1)<<(uint(cS)%32)))>>(uint(cS)%32){goto bG
}
cU=ap
bH:br=1
fI=Fn26150(m,b,t)
a=m.M
if fI==br{goto bI
}
cV=2
bJ:ao=ao+br
bp=bp+21344
bq=cV+bq
ap=cU
goto bE
z:Fn27096(m,l0,P)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
goto A
bx:fu= *_i32(a,uint32(bm)+4)
Fn26114(m,fu)
a=m.M
base.MemoryFill(m,bm,int32(0),int32(36))
goto by
bz:cO=k
goto bA
bB:cQ=h
goto bC
bF:am=bq
s=ap
bo=bo+21344
an=an+1
goto bD
bG:fF= *_i32(a,uint32(t)+4)
fG= *_i32(a,uint32(t))
fH= *_i32(a,uint32(l0)+uint32(_consts[34]))
cT= *_i32(a,uint32(fH)+36)
cU=int32(int64(fF+(fG^-1))+int64(int32(1)<<(uint(cT)%32)))>>(uint(cT)%32)
goto bH
bI:cV=br
goto bJ
a3:bu=Q
goto a4
a5:cW=bu
goto a6
a7:bv=S
goto a8
a9:cX=bv
goto ba
bb:cY=bu+1
goto bc
bd:cZ=bv+1
goto be
aM:fO=Fn27094(m,l0,l1,l2,c0)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
c1=fO
goto aN
aO:fS= *_i32(a,uint32(l0)+uint32(_consts[82]))
if as==fS{goto aQ
}
goto aP
aR:az=c2+1
goto aS
aT:c5=au
goto aU
aV:c7=D
goto aW
aY:c8=0
aB=c8
bz=c8
bK:if aB!=c7{fX= *_i32(a,uint32(l0)+uint32(_consts[47]))
fY= *_i32(a,uint32(l0)+uint32(_consts[41]))
c9=fX+by*fY+bz
Fn26144(m,c9,b,aA)
a=m.M
Fn26145(m,c9,b,aB)
a=m.M
aB=aB+1
bz=bz+21344
goto bK
}
aA=aA+1
by=by+21344
goto aX
aZ:Fn26098(m,l0+334644,7,9146453,0)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
goto a0
a1:if as!=1{c=c1
goto b
}
f6= *_i32(a,uint32(l0)+uint32(_consts[47]))
da=f6
goto a2
v:Fn27098(m,l0,h,k,q,C,r,B,l4,l5)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
gf= *_i32(a,uint32(l0)+uint32(_consts[83]))
gg= *_i32(a,uint32(l0)+uint32(_consts[34]))
df= *_i32(a,uint32(gg)+36)
dg=1
gh= *_i32(a,uint32(l0)+uint32(_consts[84]))
bC=(gf>>(uint(df)%32)+dg)*(gh>>(uint(df)%32)+dg)
gi= *_i32(a,uint32(l0)+uint32(_consts[85]))
if gi<bC{goto bL
}
bM:if am<L{goto bN
}
aD=L
bO:eR=0
*_i64(a,uint32(l0)+uint32(_consts[86]))=eR
*_i32(a,uint32(l0)+uint32(_consts[87]))=l5
*_i32(a,uint32(l0)+uint32(_consts[88]))=l4
*_i32(a,uint32(l0)+uint32(_consts[89]))=B
*_i32(a,uint32(l0)+uint32(_consts[90]))=r
*_i32(a,uint32(l0)+uint32(_consts[91]))=C
*_i32(a,uint32(l0)+uint32(_consts[92]))=q
*_i64(a,uint32(l0)+uint32(_consts[93]))=eR
dl=21344
dm=s<<2
aE=q
bE=q*dl
bP:if aE!=C{goto bQ
}
Fn27100(m,l0,17313,aD)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
Fn27101(m,l0,l2,aD)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
Fn27102(m,l0,aD)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
gG= *_i32(a,uint32(l0)+uint32(_consts[75]))
if gG!=0{goto bR
}
bS:gI= *_i32(a,uint32(l0)+uint32(_consts[38]))
if gI!=0{goto bT
}
gK= *_i32(a,uint32(l0)+uint32(_consts[47]))
ds=gK+l5*21344
bU:gL= *_i32(a,uint32(ds+24)+4)
c=gL
goto b
aE:dc=P
goto aF
aH: *_i32(a,uint32(l0)+uint32(_consts[80]))=s
goto v
aI:gb= *_i32(a,uint32(E)+4)
Fn26114(m,gb)
a=m.M
base.MemoryFill(m,E,int32(0),int32(36))
goto aJ
aK:gc= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn26098(m,gc,2,8788138,0)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
goto aL
bL:gj= *_i32(a,uint32(l0)+uint32(_consts[94]))
Fn26114(m,gj)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[94]))=0
aC=bC*241664
dh=0
di=35
if uint64(2147418112-base.I64_extend_i32_u(di))<uint64(base.I64_extend_i32_u(aC)){U=dh
goto D
}
bD=Fn38022(m,aC+di)
a=m.M
if bD==0{U=dh
goto D
}
dj=(bD+35)& -32
*_i32(a,uint32(dj-4))=bD
U=dj
D: *_i32(a,uint32(l0)+uint32(_consts[94]))=U
if U==0{goto bV
}
dk=U
bW:if aC!=0{goto bX
}
bY: *_i32(a,uint32(l0)+uint32(_consts[85]))=bC
goto bM
bV:gk= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn26098(m,gk,2,8907802,0)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
gm= *_i32(a,uint32(l0)+uint32(_consts[94]))
dk=gm
goto bW
bX:base.MemoryFill(m,dk,int32(0),aC)
goto bY
bN:aD=am
goto bO
bQ:bF=r*dl
aF=r
bZ:if aF==B{goto b0
}
dn= *_i32(a,uint32(l0)+uint32(_consts[41]))
do=aF+aE*dn
if do<l4{goto j
}
if l5<do{goto j
}
gn= *_i32(a,uint32(l0)+uint32(_consts[47]))
g=gn+dn*bE+bF
aG=0
*_i32(a,uint32(g)+uint32(_consts[95]))=aG
*_i64(a,uint32(g)+uint32(_consts[96]))=0
dp= -1
gp= *_i32(a,uint32(l0)+uint32(_consts[34]))
gq= *_i32(a,uint32(gp)+36)
bG=dp<<(uint(gq)%32)
dq=int32(int64(bG)^int64(dp))
gr= *_i32(a,uint32(g+4))
gs= *_i32(a,uint32(g))
*_i32(a,uint32(g)+uint32(_consts[97]))=(dq+(gr-gs))&bG
gt= *_i32(a,uint32(g+12))
gu= *_i32(a,uint32(g+8))
*_i32(a,uint32(g)+uint32(_consts[98]))=(gt+dq-gu)&bG
gv=int32(*_u8(a,uint32(l0)+uint32(_consts[99])))
if gv&253!=0{aH=aG
goto k
}
gw=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
if gw!=1{aH=aG
goto k
}
gx=int32(*_u8(a,uint32(l0)+uint32(_consts[62])))
if gx==0{aH=aG
goto k
}
gy= *_i32(a,uint32(l0)+uint32(_consts[34]))
gz=int32(*_u8(a,uint32(gy)+28))
if gz==15{goto b1
}
dr=4
b2:aH=dr
k: *_i32(a,uint32(g)+uint32(_consts[101]))=aH
gA= *_i32(a,uint32(l0)+uint32(_consts[86]))
gB= *_i32(a,uint32(g)+uint32(_consts[97]))
*_i32(a,uint32(l0)+uint32(_consts[86]))=gA+gB
if dm==0{goto j
}
gC= *_i32(a,uint32(g)+uint32(_consts[102]))
base.MemoryFill(m,gC,int32(255),dm)
j:bF=bF+21344
aF=aF+1
goto bZ
b0:aE=aE+1
bE=bE+21344
goto bP
b1:dr=2
goto b2
bR:Fn26098(m,l0+334644,7,9146453,0)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto bS
bT:if P!=1{c=cI
goto b
}
gJ= *_i32(a,uint32(l0)+uint32(_consts[47]))
ds=gJ
goto bU
S:if u<l{goto b3
}
bH=l
b4:gM=base.B2i32(u<0)
if u<0{goto b5
}
dt=bH
b6:if v<F{goto b7
}
bI=F
b8:gN=base.B2i32(v<0)
if v<0{goto b9
}
du=bI
ca:if u<0{goto cb
}
dv=bH+1
cc:dw= *_i32(a,uint32(l0)+uint32(_consts[45]))
if dw!=0{goto cd
}
dx=0
ce:if dw!=0{goto cf
}
dy=0
cg:if v<0{goto ch
}
dz=bI+1
ci:aJ=dv
aK=du
dB=dy
aL=dt
dC=dx
aM=dz
goto T
b3:bH=u
goto b4
b5:dt=0
goto b6
b7:bI=v
goto b8
b9:du=0
goto ca
cb:dv=l
goto cc
cd:dx=int32(uint32(v)>>31)
goto ce
cf:dy=int32(uint32(u)>>31)
goto cg
ch:dz=F
goto ci
U:gO= *_i32(a,uint32(l0)+uint32(_consts[40]))
if gO==0{goto cj
}
gP=Fn27094(m,l0,l1,l2,aN)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
bJ=d
bK=gP
goto p
cj:dD=aN+v<<9+u<<3
*_i32(a,uint32(dD))=l1
dE= *_i32(a,uint32(l0)+uint32(_consts[103]))
*_i32(a,uint32(dD)+4)=dE
bJ=d
bK=l1+dE
goto p
V:gU= *_i32(a,uint32(l0)+uint32(_consts[82]))
if bL==gU{goto X
}
goto W
Z:if dC!=0{goto ck
}
w=V
cl:j=w<<2
W=aL
cm:if aJ!=W{goto cn
}
V=V+1
goto Y
ck:w=F+(V^ -1)
goto cl
e:W=W+1
goto cm
f:il= *_i32(a,uint32(l0)+uint32(_consts[55]))
*_i32(a,uint32(l0)+uint32(_consts[55]))=il|a4
im= *_i32(a,uint32(l0)+uint32(_consts[55]))
in= *_i32(a,uint32(l0)+uint32(_consts[75]))
*_i32(a,uint32(l0)+uint32(_consts[75]))=in|im
io= *_i32(a,uint32(l0)+uint32(_consts[75]))
if io==0{goto e
}
Fn26098(m,bN,7,9146453,0)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
goto e
E:a4=1
goto f
cn:g0= *_i32(a,uint32(l0)+uint32(_consts[41]))
dJ=g0*w
if dB!=0{goto co
}
x=W
cp:dK=dJ+x
if dK<l4{goto e
}
if l5<dK{goto e
}
g1= *_i32(a,uint32(l0)+uint32(_consts[47]))
dL=21344
dM=g1+dJ*dL+x*dL
*_i32(a,uint32(l0)+uint32(_consts[104]))=dM+24
base.MemoryFill(m,dI,int32(0),int32(196608))
Fn26144(m,dH,b,w)
a=m.M
Fn26145(m,dH,b,x)
a=m.M
g2= *_i32(a,uint32(l0)+uint32(_consts[105]))
*_i32(a,uint32(l0)+uint32(_consts[106]))=g2
aQ= *_i32(a,uint32(l0)+uint32(_consts[104]))
dN=aN+w<<9+x<<3
bO= *_i32(a,uint32(dN)+4)
y= *_i32(a,uint32(dN))
if uint32(l2-y)<=uint32(bO-1){goto cq
}
cr:if y==0{goto cs
}
ct: *_i32(a,uint32(aQ))=y
aR=y+bO
*_i32(a,uint32(aQ)+4)=aR
dO=8
f=aQ+dO
*_i64(a,uint32(f)+16)= -4081385014820865
*_i32(a,uint32(f)+12)=y
*_i32(a,uint32(f)+4)= -14
*_i32(a,uint32(f))=y
*_i32(a,uint32(f)+8)=aR
dP=int32(*_i16(a,uint32(f)+22))
g5= *_i32(a,uint32(f)+16)
bP=y
bQ=dP
bR=dO-dP
bT=g5
G=bP
aS=bQ
aT=bR
bS=bT
cu:if aT<0{goto F
}
if uint32(aR)<=uint32(G){goto F
}
dQ=8
g6=int32(*_u8(a,uint32(G)))
bP=G+1
bQ=aS+dQ
bR=aT-dQ
bT=int32(int64(g6<<(uint(aT)%32))^int64(bS))
G=bP
aS=bQ
aT=bR
bS=bT
goto cu
co:x=l+(W^ -1)
goto cp
cq:g3= *_i32(a,uint32(l0)+uint32(_consts[107]))
*_i32(a,uint32(l0)+uint32(_consts[108]))=g3
Fn26098(m,bN,7,8825927,0)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
goto cr
G:if dT!=0{goto cv
}
cw: *_u8(a,uint32(aQ)+32)=uint8(bJ)
ha= *_i32(a,uint32(l0)+uint32(_consts[34]))
hb=int32(*_u8(a,uint32(ha)+77))
if hb!=0{goto cx
}
dU=4008
cy:aU=b+624
X=0
cz:if base.B2i32(X==dU)==0{goto cA
}
hd= *_i32(a,uint32(l0)+uint32(_consts[109]))
*_i32(a,uint32(l0)+uint32(_consts[110]))=hd
he= *_i32(a,uint32(l0)+uint32(_consts[29]))
*_i32(a,uint32(l0)+uint32(_consts[111]))=he
hf= *_i32(a,uint32(l0)+uint32(_consts[34]))
Fn26230(m,l0+34460,hf)
a=m.M
hg= *_i32(a,uint32(l0)+uint32(_consts[34]))
hh=int32(*_u8(a,uint32(hg)+77))
if hh!=0{goto cB
}
dV=12
cC:aV=0
cD:if aV!=dV{goto cE
}
hk= *_i32(a,uint32(l0)+uint32(_consts[112]))
hl= *_i32(a,uint32(hk+j))
*_i32(a,uint32(l0)+uint32(_consts[113]))=hl
hm= *_i32(a,uint32(l0)+uint32(_consts[114]))
hn= *_i32(a,uint32(hm+j))
*_i32(a,uint32(l0)+uint32(_consts[115]))=hn
dX=dM- -64
ho= *_i32(a,uint32(l0)+uint32(_consts[116]))
base.MemoryCopy(m,dX,ho,int32(21244))
*_i32(a,uint32(l0)+uint32(_consts[117]))=dX
hp= *_i32(a,uint32(l0)+uint32(_consts[34]))
hq=int32(*_u8(a,uint32(hp)+77))
bV=e+8
dY=b+w<<2
hr= *_i32(a,uint32(dY)+uint32(_consts[118]))
hs= *_i32(a,uint32(dY)+uint32(_consts[119]))
*_i32(a,uint32(bV)+16)=w
ht= *_i32(a,uint32(l0)+uint32(_consts[34]))
dZ= *_i32(a,uint32(ht)+36)
*_i32(a,uint32(bV))=hs<<(uint(dZ)%32)
d0=hr<<(uint(dZ)%32)
d1= *_i32(a,uint32(l0)+uint32(_consts[84]))
if d0<d1{goto cF
}
d2=d1
cG: *_i32(a,uint32(bV)+4)=d2
bW=e+8
d3=b+x<<2
hu= *_i32(a,uint32(d3)+uint32(_consts[120]))
hv= *_i32(a,uint32(d3)+uint32(_consts[121]))
*_i32(a,uint32(bW)+20)=x
hw= *_i32(a,uint32(l0)+uint32(_consts[34]))
d4= *_i32(a,uint32(hw)+36)
*_i32(a,uint32(bW)+8)=hv<<(uint(d4)%32)
d5=hu<<(uint(d4)%32)
d6= *_i32(a,uint32(l0)+uint32(_consts[83]))
if d5<d6{goto cH
}
d7=d6
cI: *_i32(a,uint32(bW)+12)=d7
bX= *_i32(a,uint32(l0)+uint32(_consts[34]))
hx=int32(*_u8(a,uint32(bX)+77))
d8= *_i32(a,uint32(bX)+96)
hy= *_i32(a,uint32(e)+20)
Y= *_i32(a,uint32(e)+16)
d9= -1
hz= *_i32(a,uint32(bX)+36)
ea=d9<<(uint(hz)%32)
Z=(hy-Y+int32(int64(ea)^int64(d9)))&ea
eb=0
bY=base.B2i32(Z==eb)
if bY==eb{goto cJ
}
cK:if hx!=0{goto l
}
hC= *_i32(a,uint32(l0)+uint32(_consts[122]))
ec= *_i32(a,uint32(hC+j))
if ec==0{goto H
}
hD= *_i32(a,uint32(l0)+uint32(_consts[123]))
hE= *_i32(a,uint32(hD+j))
if hE==0{goto H
}
ed=Y>>(uint(d8)%32)
aW=Z>>(uint(d8)%32)
bZ=0
hF=base.B2i32(aW==bZ)
if hF==bZ{goto cL
}
cM:if aW==bZ{goto l
}
hG= *_i32(a,uint32(l0)+uint32(_consts[123]))
hH= *_i32(a,uint32(hG+j))
base.MemoryFill(m,hH+ed,int32(0),aW)
l:if bY==0{goto cN
}
cO:if hq!=0{goto cP
}
aa=3
cQ:if bY==0{goto cR
}
cS:hO=0
*_u8(a,uint32(l0)+uint32(_consts[124]))=uint8(hO)
ee=2
if aa<ee{goto cT
}
ef=4
cU:b0=l0+34445
b1=ef
cV:if b1!=0{goto cW
}
aX=0
if aX<aa{goto cX
}
eh=aX
cY:b2=aX
b3=eh
b4=aX
cZ:if b3!=0{goto c0
}
hS= *_i32(a,uint32(e)+8)
aY=hS
c1:hT= *_i32(a,uint32(e)+12)
if aY<hT{goto c2
}
I= *_i32(a,uint32(l0)+uint32(_consts[104]))
h9=Fn27040(m,I+8)
a=m.M
ia= *_i32(a,uint32(I)+4)
ib= *_i32(a,uint32(I))
if ia-ib<int32(uint32(h9+7)>>3){goto E
}
eq=1
a2=I+8
ic= *_i32(a,uint32(a2)+4)
id=int32(*_i16(a,uint32(a2)+22))
ie= *_i32(a,uint32(a2)+12)
ig= *_i32(a,uint32(a2))
er=7
es=ic-id+(ie-ig)<<3+er
et=int32(base.Ui32(int32(128))>>(uint(es&er)%32))
ca=1
ih= *_i32(a,uint32(I))
eu=ih+int32(uint32(es)>>3)
ii=int32(*_u8(a,uint32(eu-ca)))
if(et<<(uint(ca)%32)-ca)&ii!=et{a4=eq
goto f
}
ij= *_i32(a,uint32(I)+4)
a3=eu
c3:if uint32(ij)<=uint32(a3){goto c4
}
ik=int32(*_u8(a,uint32(a3)))
if ik==0{a3=a3+1
goto c3
}
a4=eq
goto f
cs:if bO!=0{dT=1
goto G
}
goto ct
c5:dT=0
goto G
c6:if uint32(aR)<=uint32(G){goto c7
}
dS=aS
c8: *_u16(a,uint32(f)+22)=uint16(dS)
*_i32(a,uint32(f)+16)=bS
*_i32(a,uint32(f)+12)=G
goto c5
F:goto c6
c7:g7= *_i32(a,uint32(f)+4)
dR=16384
*_i32(a,uint32(f)+4)=g7-base.I32_extend16_s(aS)+dR
dS=dR
goto c8
cv:g8= *_i32(a,uint32(l0)+uint32(_consts[107]))
*_i32(a,uint32(l0)+uint32(_consts[108]))=g8
*_i32(a,uint32(e))=1
Fn26098(m,bN,2,9098066,e)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
goto cw
cx:dU=1336
goto cy
cA:z=n+X
hc=int32(*_u8(a,uint32(z+16)))
if hc==0{goto c9
}
o=z+96
if X==1336{goto da
}
jJ= *_i64(a,uint32(aU)+24)
*_i64(a,uint32(o)+24)=jJ
jK= *_i64(a,uint32(aU)+16)
*_i64(a,uint32(o)+16)=jK
jL= *_i64(a,uint32(aU)+8)
*_i64(a,uint32(o)+8)=jL
jM= *_i64(a,uint32(aU))
*_i64(a,uint32(o))=jM
bU=l0+20400
I:base.MemoryCopy(m,z+136,bU,int32(608))
X=X+1336
goto cz
c9:jB= *_i64(a,uint32(l0)+uint32(_consts[125]))
*_i64(a,uint32(z+120))=jB
jC= *_i64(a,uint32(l0)+uint32(_consts[126]))
*_i64(a,uint32(z+112))=jC
jD= *_i64(a,uint32(l0)+uint32(_consts[127]))
*_i64(a,uint32(z+104))=jD
jE= *_i64(a,uint32(l0)+uint32(_consts[128]))
*_i64(a,uint32(z+96))=jE
bU=l0+19184
goto I
da:jF= *_i64(a,uint32(l0)+uint32(_consts[129]))
*_i64(a,uint32(o)+24)=jF
jG= *_i64(a,uint32(l0)+uint32(_consts[130]))
*_i64(a,uint32(o)+16)=jG
jH= *_i64(a,uint32(l0)+uint32(_consts[131]))
*_i64(a,uint32(o)+8)=jH
jI= *_i64(a,uint32(l0)+uint32(_consts[132]))
*_i64(a,uint32(o))=jI
bU=l0+19792
goto I
cB:dV=4
goto cC
cE:dW=l0+aV
hi= *_i32(a,uint32(dW)+uint32(_consts[133]))
hj= *_i32(a,uint32(hi+j))
*_i32(a,uint32(dW)+uint32(_consts[134]))=hj
aV=aV+4
goto cD
cF:d2=d0
goto cG
cH:d7=d5
goto cI
cJ:hA= *_i32(a,uint32(l0)+uint32(_consts[133]))
hB= *_i32(a,uint32(hA+j))
base.MemoryFill(m,hB+Y,int32(0),Z)
goto cK
H:hI= *_i32(a,uint32(l0)+uint32(_consts[111]))
Fn26098(m,hI,7,8589662,0)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
goto l
cL:base.MemoryFill(m,ec+ed,int32(0),aW)
goto cM
cN:hK= *_i32(a,uint32(l0)+uint32(_consts[112]))
hL= *_i32(a,uint32(hK+j))
base.MemoryFill(m,hL+Y,int32(0),Z)
goto cO
cP:aa=1
goto cQ
cR:hM= *_i32(a,uint32(l0)+uint32(_consts[114]))
hN= *_i32(a,uint32(hM+j))
base.MemoryFill(m,hN+Y,int32(64),Z)
goto cS
cT:ef=ee
goto cU
cW:hP=0
*_u8(a,uint32(b0))=uint8(hP)
eg=1
b0=b0+eg
b1=b1-eg
goto cV
cX:eh=aa
goto cY
c0:H=n+b4
hQ=3
*_u16(a,uint32(H)+uint32(_consts[135]))=uint16(hQ)
*_i32(a,uint32(H)+uint32(_consts[136]))= -458749
hR=15
*_u16(a,uint32(H)+uint32(_consts[137]))=uint16(hR)
*_i32(a,uint32(H)+uint32(_consts[138]))=1048569
eS=1125869843120106
*_i64(a,uint32(H)+uint32(_consts[139]))=eS
*_i64(a,uint32(H)+uint32(_consts[140]))=eS
*_i64(a,uint32(n+b2)+uint32(_consts[141]))=137438953440
b2=b2+12
b3=b3-1
b4=b4+32
goto cZ
c2:base.MemoryFill(m,l0+31704,int32(0),int32(96))
a7=0
*_i64(a,uint32(l0)+uint32(_consts[142]))=a7
*_i64(a,uint32(l0)+uint32(_consts[143]))=a7
*_i64(a,uint32(l0)+uint32(_consts[144]))=a7
*_i64(a,uint32(l0)+uint32(_consts[145]))=a7
a8=4629771061636907072
*_i64(a,uint32(l0)+uint32(_consts[146]))=a8
*_i64(a,uint32(l0)+uint32(_consts[147]))=a8
*_i64(a,uint32(l0)+uint32(_consts[148]))=a8
*_i64(a,uint32(l0)+uint32(_consts[149]))=a8
hU= *_i32(a,uint32(e)+16)
aZ=hU
db:hV= *_i32(a,uint32(e)+20)
if!(aZ<hV){h7= *_i32(a,uint32(l0)+uint32(_consts[34]))
h8= *_i32(a,uint32(h7)+32)
aY=h8+aY
goto c1
}
ei=0
hW= *_i32(a,uint32(l0)+uint32(_consts[83]))
hX= *_i32(a,uint32(l0)+uint32(_consts[34]))
ej= *_i32(a,uint32(hX)+36)
ek=1
el=ei>>(uint(ej)%32)
em=241664
a0=dI+(hW>>(uint(ej)%32)+ek)*el*em+el*em
a1=ei
b5=11164
b6=a0
b7=a0+196608
b8=11184
dc:if a1==aa<<(uint(ek)%32){goto dd
}
*_i32(a,uint32(n+b8))=b7
*_i32(a,uint32(n+b5))=b6
en=a1+n
eo=0
*_u16(a,uint32(en)+uint32(_consts[150]))=uint16(eo)
*_u16(a,uint32(en)+uint32(_consts[151]))=uint16(eo)
ep=4
a1=a1+2
b5=b5+ep
b6=b6+65536
b7=b7+4096
b8=b8+ep
goto dc
de:hY= *_i32(a,uint32(l0)+uint32(_consts[104]))
hZ= *_i32(a,uint32(l0)+uint32(_consts[34]))
h0=int32(*_u8(a,uint32(hZ)+28))
Fn27107(m,l0,n,aY,aZ,hY,h0,3)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
b9= *_i32(a,uint32(l0)+uint32(_consts[104]))
h2=Fn27040(m,b9+8)
a=m.M
h3= *_i32(a,uint32(b9)+4)
h4= *_i32(a,uint32(b9))
if h3-h4<int32(uint32(h2+7)>>3){goto E
}
h5= *_i32(a,uint32(l0)+uint32(_consts[34]))
h6= *_i32(a,uint32(h5)+32)
aZ=h6+aZ
goto db
dd: *_i32(a,uint32(l0)+uint32(_consts[152]))=0
*_i32(a,uint32(l0)+uint32(_consts[153]))=a0+225280
*_i32(a,uint32(l0)+uint32(_consts[154]))=a0+208896
goto de
c4:a4=0
goto f
aa:if bL!=1{c=bK
goto b
}
ir= *_i32(a,uint32(l0)+uint32(_consts[47]))
ev=ir
goto ab
ac:ew= *_i32(a,uint32(l0)+uint32(_consts[34]))
p= *_i32(a,uint32(l0)+uint32(_consts[74]))
ex=1
iu=int32(*_u8(a,uint32(ew)+76))
if iu==0{goto df
}
eB=1
iy= *_i32(a,uint32(ew)+72)
iz=eB<<(uint(iy-eB)%32)
ac=ex
dg:if ac==3{goto J
}
eC=0
cc=base.B2i32(ac!=eC)<<2
eD=p+24+cc
iA= *_i32(a,uint32(eD))
if iA<=eC{goto K
}
eE=cc+(p+16)
iB= *_i32(a,uint32(eE))
iC= *_i32(a,uint32(p+40+ac<<2))
cd=iC<<1
ce=cd
cf=iB
dh:if cf!=0{goto di
}
a6=1
dj:iD= *_i32(a,uint32(eD))
if iD<=a6{goto K
}
iE= *_i32(a,uint32(eE))
eF=iE<<1
if eF!=0{goto dk
}
dl:a6=a6+1
goto dj
J:goto ad
df:ab=ex
dm:if ab==3{goto J
}
ey=2
ez=0
cb=base.B2i32(ab!=ez)<<(uint(ey)%32)
a5=ez
dn:iv= *_i32(a,uint32(cb+(p+24)))
if iv<=a5{goto do
}
eA= *_i32(a,uint32(p+16+cb))
if eA!=0{goto dp
}
dq:a5=a5+1
goto dn
do:ab=ab+1
goto dm
dp:iw= *_i32(a,uint32(p+40+ab<<(uint(ey)%32)))
ix= *_i32(a,uint32(cb+(p+32)))
base.MemoryFill(m,iw+ix*a5,int32(128),eA)
goto dq
K:ac=ac+1
goto dg
di: *_u16(a,uint32(ce))=uint16(iz)
ce=ce+2
cf=cf-1
goto dh
dk:iF= *_i32(a,uint32(cc+(p+32)))
base.MemoryCopy(m,cd+iF*a6<<1,cd,eF)
goto dl
ae:iN= *_i32(a,uint32(l0)+uint32(_consts[155]))
if iN==0{goto ai
}
goto af
ag:eH=1
goto ah
aj:if ae!=0{goto dr
}
ds:if J==0{goto L
}
eM= *_i32(a,uint32(l0)+uint32(_consts[61]))
if 2<=eM{goto dt
}
i7= *_i32(a,uint32(l0)+uint32(_consts[65]))
Fn26891(m,i7+1228,b,l0)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
L:i9= *_i32(a,uint32(l0)+uint32(_consts[72]))
ja= *_i32(a,uint32(l0)+uint32(_consts[73]))
if i9!=ja{goto du
}
dv:if ae==0{goto c
}
jd= *_i32(a,uint32(l0)+uint32(_consts[65]))
Fn26198(m,jd+1228,b,1)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
eN= *_i32(a,uint32(l0)+uint32(_consts[74]))
eO= *_i32(a,uint32(l0)+uint32(_consts[61]))
if 2<=eO{goto dw
}
Fn26196(m,eN,b,ad,l0+27384)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
goto c
dr:i2= *_i32(a,uint32(l0)+uint32(_consts[65]))
Fn26198(m,i2+1228,b,0)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
goto ds
dt:i4= *_i32(a,uint32(l0)+uint32(_consts[156]))
i5= *_i32(a,uint32(l0)+uint32(_consts[66]))
Fn26900(m,b,l0,i4,i5,eG,eM,0)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
goto L
du:jb= *_i32(a,uint32(l0)+uint32(_consts[157]))
Fn26171(m,b,jb,0)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
goto dv
dw:jf= *_i32(a,uint32(l0)+uint32(_consts[66]))
Fn26897(m,eN,b,ad,jf,eO,l0+27336,l0+27384,0)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
goto c
ak:ji= *_i32(a,uint32(l0)+uint32(_consts[66]))
Fn26897(m,eP,b,ad,ji,eQ,l0+27336,l0+27384,0)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
goto c
al:jm=int32(*_u8(a,uint32(l0)+uint32(_consts[158])))
if jm!=1{goto t
}
jn= *_i32(a,uint32(l0)+uint32(_consts[116]))
jo= *_i32(a,uint32(l0)+uint32(_consts[47]))
jp= *_i32(a,uint32(l0)+uint32(_consts[159]))
base.MemoryCopy(m,jn,jo+jp*21344- -64,int32(21244))
jq= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn27019(m,jq)
a=m.M
goto t
am:jt= *_i32(a,uint32(l0)+uint32(_consts[65]))
ju= *_i32(a,uint32(l0)+uint32(_consts[116]))
base.MemoryCopy(m,jt+1416,ju,int32(21244))
goto an
}
func Fn29225(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,cJ,w,b,cK,cL,q,cM,cN,cO,cP,cQ,cR,cS,cT,cU int32
var cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da int32
var db,dc,dd,de,df,r,dg,dh,di,dj,dk,dl,dm,dn,do,dp int32
var dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF int32
var dG,dH,dI,dJ,dK,dL,x,y,z,A,B,C,D,E,F,G int32
var dM,H,I,J,K,L,dN,e,g,dO,N,j,dP,O,dQ,P int32
var Q,dR,dS,dT,dU,dV,R,S,T,U,V,W,X,Y,Z,dW int32
var aa,ab,ac,ad,dX,ae,dY,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,dZ,as,at,au,av,d0,aw,ax,ay,az,aA,aB int32
var aC,aD,aE,aF,aG,h,aH,n,i,aI,aJ,aK,aL,s,aM,aN int32
var d1,d2,d3,d4,d5,d6,aO,aP,aQ,aR,d7,aS,aT,aU,d8,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,t,bi,k,o,bj,l,bk,u,p,bl int32
var bm,d9,bn,bo,bp,bq,br,bs,bt,bu,ea,eb,bv,bw,bx,by int32
var ec,ed,ee,ef,eg,v,eh,ei,ej,ek,el,em,en,bz,bA,bB int32
var bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,eo,ep,eq int32
var er,es,et,eu,ev,ew,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce int32
var cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu int32
var cv,cw,cx,cy,cz,cA,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG int32
var eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW int32
var eX,eY,eZ,e0,e1 int32
var e2,d,cB,c,e3,cC,e4,cD,e5,e6,e7,e8,cE,e9,fa,fb int64
var cF,fc,fd,cG,fe,ff,cH,fg,fh,fi,fj,fk,fl,fm,fn,fo int64
var fp,fq,cI,fr,fs,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC,fD int64
var fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT int64
var fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8,f9 int64
var ga,gb,gc,gd,ge int64
f=0
cJ=m.G0
w=128
b=cJ-w
m.G0=b
cK= *_i32(a,uint32(l0)+124)
cL= *_i32(a,uint32(l0))
q=cK+cL
*_i32(a,uint32(l1))=q
cM= *_i32(a,uint32(l0)+120)
cN= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=cM+cN
cO= *_i32(a,uint32(l0)+116)
cP= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=cO+cP
cQ= *_i32(a,uint32(l0)+112)
cR= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=cQ+cR
cS= *_i32(a,uint32(l0)+108)
cT= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+16)=cS+cT
cU= *_i32(a,uint32(l0)+104)
cV= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=cU+cV
cW= *_i32(a,uint32(l0)+100)
cX= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+24)=cW+cX
cY= *_i32(a,uint32(l0)+96)
cZ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=cY+cZ
c0= *_i32(a,uint32(l0)+92)
c1= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+32)=c0+c1
c2= *_i32(a,uint32(l0)+88)
c3= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+36)=c2+c3
c4= *_i32(a,uint32(l0)+84)
c5= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+40)=c4+c5
c6= *_i32(a,uint32(l0)+80)
c7= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+44)=c6+c7
c8= *_i32(a,uint32(l0)+76)
c9= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+48)=c8+c9
da= *_i32(a,uint32(l0)+72)
db= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+52)=da+db
dc= *_i32(a,uint32(l0)+68)
dd= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+56)=dc+dd
de= *_i32(a,uint32(l0)+64)
df= *_i32(a,uint32(l0)+60)
r=de+df
*_i32(a,uint32(l1)+60)=r
dg= *_i32(a,uint32(l0)+60)
dh= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l1)+64)=dg-dh
di= *_i32(a,uint32(l0)+56)
dj= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l1)+68)=di-dj
dk= *_i32(a,uint32(l0)+52)
dl= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l1)+72)=dk-dl
dm= *_i32(a,uint32(l0)+48)
dn= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l1)+76)=dm-dn
do= *_i32(a,uint32(l0)+44)
dp= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l1)+80)=do-dp
dq= *_i32(a,uint32(l0)+40)
dr= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l1)+84)=dq-dr
ds= *_i32(a,uint32(l0)+36)
dt= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l1)+88)=ds-dt
du= *_i32(a,uint32(l0)+32)
dv= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l1)+92)=du-dv
dw= *_i32(a,uint32(l0)+28)
dx= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(l1)+96)=dw-dx
dy= *_i32(a,uint32(l0)+24)
dz= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l1)+100)=dy-dz
dA= *_i32(a,uint32(l0)+20)
dB= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l1)+104)=dA-dB
dC= *_i32(a,uint32(l0)+16)
dD= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l1)+108)=dC-dD
dE= *_i32(a,uint32(l0)+12)
dF= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l1)+112)=dE-dF
dG= *_i32(a,uint32(l0)+8)
dH= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l1)+116)=dG-dH
dI= *_i32(a,uint32(l0)+4)
dJ= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l1)+120)=dI-dJ
dK= *_i32(a,uint32(l0))
dL= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(l1)+124)=dK-dL
*_i32(a,uint32(b))=r+q
x= *_i32(a,uint32(l1)+56)
y= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=x+y
z= *_i32(a,uint32(l1)+52)
A= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=z+A
B= *_i32(a,uint32(l1)+48)
C= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=B+C
D= *_i32(a,uint32(l1)+44)
E= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=D+E
F= *_i32(a,uint32(l1)+40)
G= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+20)=F+G
*_i32(a,uint32(b)+60)=q-r
*_i32(a,uint32(b)+56)=y-x
*_i32(a,uint32(b)+52)=A-z
*_i32(a,uint32(b)+48)=C-B
*_i32(a,uint32(b)+44)=E-D
*_i32(a,uint32(b)+40)=G-F
e2= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(b)+64)=e2
dM= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(b)+72)=dM
H= *_i32(a,uint32(l1)+36)
I= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=H+I
*_i32(a,uint32(b)+36)=I-H
J= *_i32(a,uint32(l1)+28)
K= *_i32(a,uint32(l1)+32)
L=J-K
*_i32(a,uint32(b)+32)=L
*_i32(a,uint32(b)+28)=K+J
dN= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+76)=dN
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
e=l2<<8+25277216
g= *_i32(a,uint32(e-2432))
dO= *_i32(a,uint32(l1)+108)
cB=d+base.I64_extend_i32_s(g*dO)
N= *_i32(a,uint32(l1)+80)
j=f-g
c=base.I64_extend_i32_u(l2)
e3=(cB+base.I64_extend_i32_s(N*j))>>(uint(c)%64)
*_u32(a,uint32(b)+80)=uint32(e3)
dP= *_i32(a,uint32(l1)+104)
cC=d+base.I64_extend_i32_s(g*dP)
O= *_i32(a,uint32(l1)+84)
e4=(cC+base.I64_extend_i32_s(O*j))>>(uint(c)%64)
*_u32(a,uint32(b)+84)=uint32(e4)
dQ= *_i32(a,uint32(l1)+100)
cD=d+base.I64_extend_i32_s(g*dQ)
P= *_i32(a,uint32(l1)+88)
e5=(cD+base.I64_extend_i32_s(P*j))>>(uint(c)%64)
*_u32(a,uint32(b)+88)=uint32(e5)
Q= *_i32(a,uint32(l1)+92)
dR= *_i32(a,uint32(l1)+96)
e6=(cB+base.I64_extend_i32_s(g*N))>>(uint(c)%64)
*_u32(a,uint32(b)+108)=uint32(e6)
e7=(cC+base.I64_extend_i32_s(g*O))>>(uint(c)%64)
*_u32(a,uint32(b)+104)=uint32(e7)
e8=(cD+base.I64_extend_i32_s(g*P))>>(uint(c)%64)
*_u32(a,uint32(b)+100)=uint32(e8)
cE=d+base.I64_extend_i32_s(g*dR)
e9=(cE+base.I64_extend_i32_s(g*Q))>>(uint(c)%64)
*_u32(a,uint32(b)+96)=uint32(e9)
fa=(cE+base.I64_extend_i32_s(Q*j))>>(uint(c)%64)
*_u32(a,uint32(b)+92)=uint32(fa)
dS= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(b)+112)=dS
dT= *_i32(a,uint32(l1)+116)
*_i32(a,uint32(b)+116)=dT
dU= *_i32(a,uint32(l1)+120)
*_i32(a,uint32(b)+120)=dU
dV= *_i32(a,uint32(l1)+124)
*_i32(a,uint32(b)+124)=dV
*_i32(a,uint32(l1)+32)=L
R= *_i32(a,uint32(b)+28)
S= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=R+S
T= *_i32(a,uint32(b)+24)
U= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+4)=T+U
V= *_i32(a,uint32(b)+20)
W= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=V+W
*_i32(a,uint32(l1)+28)=S-R
*_i32(a,uint32(l1)+24)=U-T
*_i32(a,uint32(l1)+20)=W-V
X= *_i32(a,uint32(b)+12)
Y= *_i32(a,uint32(b)+16)
Z=X-Y
*_i32(a,uint32(l1)+16)=Z
*_i32(a,uint32(l1)+12)=X+Y
dW= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+36)=dW
fb= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l1)+56)=fb
aa= *_i32(a,uint32(b)+92)
ab= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l1)+64)=aa+ab
ac= *_i32(a,uint32(b)+88)
ad= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l1)+68)=ac+ad
dX= *_i32(a,uint32(b)+52)
cF=d+base.I64_extend_i32_s(g*dX)
ae= *_i32(a,uint32(b)+40)
fc=(cF+base.I64_extend_i32_s(ae*j))>>(uint(c)%64)
*_u32(a,uint32(l1)+40)=uint32(fc)
fd=(cF+base.I64_extend_i32_s(g*ae))>>(uint(c)%64)
*_u32(a,uint32(l1)+52)=uint32(fd)
dY= *_i32(a,uint32(b)+48)
cG=d+base.I64_extend_i32_s(g*dY)
af= *_i32(a,uint32(b)+44)
fe=(cG+base.I64_extend_i32_s(g*af))>>(uint(c)%64)
*_u32(a,uint32(l1)+48)=uint32(fe)
ff=(cG+base.I64_extend_i32_s(af*j))>>(uint(c)%64)
*_u32(a,uint32(l1)+44)=uint32(ff)
ag= *_i32(a,uint32(b)+84)
ah= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l1)+72)=ag+ah
ai= *_i32(a,uint32(b)+80)
aj= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l1)+92)=ab-aa
*_i32(a,uint32(l1)+88)=ad-ac
*_i32(a,uint32(l1)+84)=ah-ag
*_i32(a,uint32(l1)+80)=aj-ai
*_i32(a,uint32(l1)+76)=ai+aj
ak= *_i32(a,uint32(b)+124)
al= *_i32(a,uint32(b)+96)
*_i32(a,uint32(l1)+96)=ak-al
am= *_i32(a,uint32(b)+120)
an= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l1)+100)=am-an
ao= *_i32(a,uint32(b)+116)
ap= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l1)+104)=ao-ap
aq= *_i32(a,uint32(b)+112)
ar= *_i32(a,uint32(b)+108)
*_i32(a,uint32(l1)+124)=ak+al
*_i32(a,uint32(l1)+120)=am+an
*_i32(a,uint32(l1)+116)=ao+ap
*_i32(a,uint32(l1)+112)=aq+ar
*_i32(a,uint32(l1)+108)=aq-ar
*_i32(a,uint32(b)+16)=Z
dZ= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+28)=dZ
as= *_i32(a,uint32(l1)+12)
at= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=as+at
*_i32(a,uint32(b)+12)=at-as
au= *_i32(a,uint32(l1)+4)
av= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=au-av
*_i32(a,uint32(b)+4)=au+av
d0= *_i32(a,uint32(l1)+24)
cH=d+base.I64_extend_i32_s(g*d0)
aw= *_i32(a,uint32(l1)+20)
fg=(cH+base.I64_extend_i32_s(g*aw))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(fg)
fh=(cH+base.I64_extend_i32_s(aw*j))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(fh)
ax= *_i32(a,uint32(l1)+44)
ay= *_i32(a,uint32(l1)+32)
az=ax+ay
*_i32(a,uint32(b)+32)=az
*_i32(a,uint32(b)+44)=ay-ax
fi= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(b)+64)=fi
aA= *_i32(a,uint32(l1)+36)
aB= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+40)=aA-aB
*_i32(a,uint32(b)+36)=aA+aB
aC= *_i32(a,uint32(l1)+60)
aD= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(b)+48)=aC-aD
*_i32(a,uint32(b)+60)=aC+aD
aE= *_i32(a,uint32(l1)+56)
aF= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(b)+56)=aE+aF
*_i32(a,uint32(b)+52)=aE-aF
aG= *_i32(a,uint32(l1)+116)
h= *_i32(a,uint32(e-2368))
aH= *_i32(a,uint32(l1)+72)
n= *_i32(a,uint32(e-2496))
i=f-n
fj=(base.I64_extend_i32_s(aG*h)+(d+base.I64_extend_i32_s(aH*i)))>>(uint(c)%64)
*_u32(a,uint32(b)+72)=uint32(fj)
aI= *_i32(a,uint32(l1)+112)
aJ= *_i32(a,uint32(l1)+76)
fk=(base.I64_extend_i32_s(h*aI)+(d+base.I64_extend_i32_s(aJ*i)))>>(uint(c)%64)
*_u32(a,uint32(b)+76)=uint32(fk)
aK= *_i32(a,uint32(l1)+108)
aL= *_i32(a,uint32(l1)+80)
s=f-h
fl=(base.I64_extend_i32_s(aK*i)+(d+base.I64_extend_i32_s(aL*s)))>>(uint(c)%64)
*_u32(a,uint32(b)+80)=uint32(fl)
aM= *_i32(a,uint32(l1)+104)
aN= *_i32(a,uint32(l1)+84)
fm=(base.I64_extend_i32_s(aM*i)+(d+base.I64_extend_i32_s(aN*s)))>>(uint(c)%64)
*_u32(a,uint32(b)+84)=uint32(fm)
d1= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(b)+88)=d1
d2= *_i32(a,uint32(l1)+92)
*_i32(a,uint32(b)+92)=d2
d3= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(b)+96)=d3
d4= *_i32(a,uint32(l1)+100)
fn=(base.I64_extend_i32_s(aG*n)+(d+base.I64_extend_i32_s(h*aH)))>>(uint(c)%64)
*_u32(a,uint32(b)+116)=uint32(fn)
fo=(base.I64_extend_i32_s(n*aI)+(d+base.I64_extend_i32_s(h*aJ)))>>(uint(c)%64)
*_u32(a,uint32(b)+112)=uint32(fo)
fp=(base.I64_extend_i32_s(h*aK)+(d+base.I64_extend_i32_s(i*aL)))>>(uint(c)%64)
*_u32(a,uint32(b)+108)=uint32(fp)
fq=(base.I64_extend_i32_s(h*aM)+(d+base.I64_extend_i32_s(i*aN)))>>(uint(c)%64)
*_u32(a,uint32(b)+104)=uint32(fq)
*_i32(a,uint32(b)+100)=d4
d5= *_i32(a,uint32(l1)+120)
*_i32(a,uint32(b)+120)=d5
d6= *_i32(a,uint32(l1)+124)
*_i32(a,uint32(b)+124)=d6
*_i32(a,uint32(l1)+32)=az
aO= *_i32(a,uint32(b)+16)
aP= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+20)=aO-aP
*_i32(a,uint32(l1)+16)=aO+aP
aQ= *_i32(a,uint32(b)+28)
aR= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+28)=aQ+aR
*_i32(a,uint32(l1)+24)=aQ-aR
d7= *_i32(a,uint32(b))
cI=d+base.I64_extend_i32_s(g*d7)
aS= *_i32(a,uint32(b)+4)
fr=(cI+base.I64_extend_i32_s(aS*j))>>(uint(c)%64)
*_u32(a,uint32(l1)+4)=uint32(fr)
fs=(cI+base.I64_extend_i32_s(g*aS))>>(uint(c)%64)
*_u32(a,uint32(l1))=uint32(fs)
aT= *_i32(a,uint32(b)+12)
aU= *_i32(a,uint32(b)+8)
ft=(base.I64_extend_i32_s(h*aT)+(d+base.I64_extend_i32_s(aU*i)))>>(uint(c)%64)
*_u32(a,uint32(l1)+12)=uint32(ft)
fu=(base.I64_extend_i32_s(aT*n)+(d+base.I64_extend_i32_s(aU*h)))>>(uint(c)%64)
*_u32(a,uint32(l1)+8)=uint32(fu)
fv= *_i64(a,uint32(b)+44)
*_i64(a,uint32(l1)+44)=fv
d8= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+60)=d8
aV= *_i32(a,uint32(b)+76)
aW= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l1)+64)=aV+aW
aX= *_i32(a,uint32(b)+72)
aY= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l1)+68)=aX+aY
*_i32(a,uint32(l1)+72)=aY-aX
*_i32(a,uint32(l1)+76)=aW-aV
aZ= *_i32(a,uint32(b)+56)
a0= *_i32(a,uint32(b)+36)
fw=(base.I64_extend_i32_s(h*aZ)+(d+base.I64_extend_i32_s(a0*i)))>>(uint(c)%64)
*_u32(a,uint32(l1)+36)=uint32(fw)
a1= *_i32(a,uint32(b)+40)
a2= *_i32(a,uint32(b)+52)
fx=(d+base.I64_extend_i32_s(a1*s)+base.I64_extend_i32_s(a2*i))>>(uint(c)%64)
*_u32(a,uint32(l1)+40)=uint32(fx)
fy=(base.I64_extend_i32_s(h*a2)+(d+base.I64_extend_i32_s(i*a1)))>>(uint(c)%64)
*_u32(a,uint32(l1)+52)=uint32(fy)
fz=(base.I64_extend_i32_s(aZ*n)+(d+base.I64_extend_i32_s(a0*h)))>>(uint(c)%64)
*_u32(a,uint32(l1)+56)=uint32(fz)
a3= *_i32(a,uint32(b)+92)
a4= *_i32(a,uint32(b)+80)
*_i32(a,uint32(l1)+80)=a3-a4
a5= *_i32(a,uint32(b)+88)
a6= *_i32(a,uint32(b)+84)
*_i32(a,uint32(l1)+92)=a3+a4
*_i32(a,uint32(l1)+88)=a5+a6
*_i32(a,uint32(l1)+84)=a5-a6
a7= *_i32(a,uint32(b)+108)
a8= *_i32(a,uint32(b)+96)
*_i32(a,uint32(l1)+96)=a7+a8
a9= *_i32(a,uint32(b)+104)
ba= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l1)+108)=a8-a7
*_i32(a,uint32(l1)+104)=ba-a9
*_i32(a,uint32(l1)+100)=a9+ba
bb= *_i32(a,uint32(b)+124)
bc= *_i32(a,uint32(b)+112)
*_i32(a,uint32(l1)+112)=bb-bc
bd= *_i32(a,uint32(b)+120)
be= *_i32(a,uint32(b)+116)
*_i32(a,uint32(l1)+124)=bb+bc
*_i32(a,uint32(l1)+120)=bd+be
*_i32(a,uint32(l1)+116)=bd-be
fA= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=fA
fB= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=fB
bf= *_i32(a,uint32(l1)+32)
bg= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+36)=bf-bg
*_i32(a,uint32(b)+32)=bf+bg
bh= *_i32(a,uint32(l1)+28)
t= *_i32(a,uint32(e-2528))
bi= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(e-2336))
fC=(base.I64_extend_i32_s(bh*t)+(d+base.I64_extend_i32_s(bi*k)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(fC)
o=f-t
fD=(base.I64_extend_i32_s(k*bh)+(d+base.I64_extend_i32_s(bi*o)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(fD)
bj= *_i32(a,uint32(l1)+24)
l= *_i32(a,uint32(e-2464))
bk= *_i32(a,uint32(l1)+20)
u= *_i32(a,uint32(e-2400))
p=f-u
fE=(base.I64_extend_i32_s(bj*l)+(d+base.I64_extend_i32_s(bk*p)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(fE)
fF=(base.I64_extend_i32_s(bj*u)+(d+base.I64_extend_i32_s(l*bk)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(fF)
bl= *_i32(a,uint32(l1)+44)
bm= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+44)=bl+bm
*_i32(a,uint32(b)+40)=bl-bm
d9= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(b)+64)=d9
bn= *_i32(a,uint32(l1)+48)
bo= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(b)+52)=bn-bo
*_i32(a,uint32(b)+48)=bn+bo
bp= *_i32(a,uint32(l1)+60)
bq= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(b)+60)=bp+bq
*_i32(a,uint32(b)+56)=bp-bq
br= *_i32(a,uint32(l1)+120)
bs= *_i32(a,uint32(l1)+68)
fG=(base.I64_extend_i32_s(k*br)+(d+base.I64_extend_i32_s(bs*o)))>>(uint(c)%64)
*_u32(a,uint32(b)+68)=uint32(fG)
bt= *_i32(a,uint32(l1)+116)
bu= *_i32(a,uint32(l1)+72)
fH=(base.I64_extend_i32_s(bt*o)+(d+base.I64_extend_i32_s(f-k*bu)))>>(uint(c)%64)
*_u32(a,uint32(b)+72)=uint32(fH)
ea= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+76)=ea
eb= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(b)+80)=eb
bv= *_i32(a,uint32(l1)+104)
bw= *_i32(a,uint32(l1)+84)
fI=(base.I64_extend_i32_s(l*bv)+(d+base.I64_extend_i32_s(bw*p)))>>(uint(c)%64)
*_u32(a,uint32(b)+84)=uint32(fI)
bx= *_i32(a,uint32(l1)+100)
by= *_i32(a,uint32(l1)+88)
fJ=(base.I64_extend_i32_s(bx*p)+(d+base.I64_extend_i32_s(f-l*by)))>>(uint(c)%64)
*_u32(a,uint32(b)+88)=uint32(fJ)
ec= *_i32(a,uint32(l1)+92)
*_i32(a,uint32(b)+92)=ec
ed= *_i32(a,uint32(l1)+96)
fK=(base.I64_extend_i32_s(u*bv)+(d+base.I64_extend_i32_s(l*bw)))>>(uint(c)%64)
*_u32(a,uint32(b)+104)=uint32(fK)
fL=(base.I64_extend_i32_s(l*bx)+(d+base.I64_extend_i32_s(p*by)))>>(uint(c)%64)
*_u32(a,uint32(b)+100)=uint32(fL)
*_i32(a,uint32(b)+96)=ed
ee= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(b)+108)=ee
ef= *_i32(a,uint32(l1)+112)
fM=(base.I64_extend_i32_s(br*t)+(d+base.I64_extend_i32_s(k*bs)))>>(uint(c)%64)
*_u32(a,uint32(b)+120)=uint32(fM)
fN=(base.I64_extend_i32_s(k*bt)+(d+base.I64_extend_i32_s(o*bu)))>>(uint(c)%64)
*_u32(a,uint32(b)+116)=uint32(fN)
*_i32(a,uint32(b)+112)=ef
eg= *_i32(a,uint32(l1)+124)
*_i32(a,uint32(b)+124)=eg
v= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=v
eh= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+4)=eh
ei= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=ei
ej= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+12)=ej
ek= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+16)=ek
el= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+20)=el
em= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+24)=em
en= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=en
bz= *_i32(a,uint32(b)+60)
bA= *_i32(a,uint32(e-2544))
bB= *_i32(a,uint32(b)+32)
bC= *_i32(a,uint32(e-2320))
fO=(base.I64_extend_i32_s(bz*bA)+(d+base.I64_extend_i32_s(bB*bC)))>>(uint(c)%64)
*_u32(a,uint32(l1)+32)=uint32(fO)
fP=(base.I64_extend_i32_s(bC*bz)+(d+base.I64_extend_i32_s(f-bB*bA)))>>(uint(c)%64)
*_u32(a,uint32(l1)+60)=uint32(fP)
bD= *_i32(a,uint32(b)+64)
bE= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l1)+68)=bD-bE
*_i32(a,uint32(l1)+64)=bD+bE
bF= *_i32(a,uint32(b)+56)
bG= *_i32(a,uint32(e-2416))
bH= *_i32(a,uint32(b)+36)
bI= *_i32(a,uint32(e-2448))
fQ=(base.I64_extend_i32_s(bF*bG)+(d+base.I64_extend_i32_s(bH*bI)))>>(uint(c)%64)
*_u32(a,uint32(l1)+36)=uint32(fQ)
bJ= *_i32(a,uint32(b)+52)
bK= *_i32(a,uint32(e-2480))
bL= *_i32(a,uint32(b)+40)
bM= *_i32(a,uint32(e-2384))
fR=(base.I64_extend_i32_s(bJ*bK)+(d+base.I64_extend_i32_s(bL*bM)))>>(uint(c)%64)
*_u32(a,uint32(l1)+40)=uint32(fR)
bN= *_i32(a,uint32(b)+48)
bO= *_i32(a,uint32(e-2352))
bP= *_i32(a,uint32(b)+44)
bQ= *_i32(a,uint32(e-2512))
fS=(base.I64_extend_i32_s(bN*bO)+(d+base.I64_extend_i32_s(bP*bQ)))>>(uint(c)%64)
*_u32(a,uint32(l1)+44)=uint32(fS)
fT=(base.I64_extend_i32_s(bJ*bM)+(d+base.I64_extend_i32_s(f-bK*bL)))>>(uint(c)%64)
*_u32(a,uint32(l1)+52)=uint32(fT)
fU=(base.I64_extend_i32_s(bI*bF)+(d+base.I64_extend_i32_s(f-bH*bG)))>>(uint(c)%64)
*_u32(a,uint32(l1)+56)=uint32(fU)
fV=(base.I64_extend_i32_s(bQ*bN)+(d+base.I64_extend_i32_s(f-bP*bO)))>>(uint(c)%64)
*_u32(a,uint32(l1)+48)=uint32(fV)
bR= *_i32(a,uint32(b)+76)
bS= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l1)+76)=bR+bS
*_i32(a,uint32(l1)+72)=bR-bS
bT= *_i32(a,uint32(b)+80)
bU= *_i32(a,uint32(b)+84)
*_i32(a,uint32(l1)+84)=bT-bU
*_i32(a,uint32(l1)+80)=bT+bU
bV= *_i32(a,uint32(b)+92)
bW= *_i32(a,uint32(b)+88)
*_i32(a,uint32(l1)+92)=bV+bW
*_i32(a,uint32(l1)+88)=bV-bW
bX= *_i32(a,uint32(b)+96)
bY= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l1)+100)=bX-bY
*_i32(a,uint32(l1)+96)=bX+bY
bZ= *_i32(a,uint32(b)+108)
b0= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l1)+108)=bZ+b0
*_i32(a,uint32(l1)+104)=bZ-b0
b1= *_i32(a,uint32(b)+112)
b2= *_i32(a,uint32(b)+116)
*_i32(a,uint32(l1)+116)=b1-b2
*_i32(a,uint32(l1)+112)=b1+b2
b3= *_i32(a,uint32(b)+124)
b4= *_i32(a,uint32(b)+120)
*_i32(a,uint32(l1)+124)=b3+b4
*_i32(a,uint32(l1)+120)=b3-b4
*_i32(a,uint32(b))=v
eo= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=eo
ep= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=ep
eq= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=eq
er= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=er
es= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+20)=es
et= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=et
eu= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+28)=eu
ev= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+32)=ev
ew= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+36)=ew
fW= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=fW
fX= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+48)=fX
fY= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(b)+56)=fY
b5= *_i32(a,uint32(l1)+124)
b6= *_i32(a,uint32(e-2552))
b7= *_i32(a,uint32(l1)+64)
b8= *_i32(a,uint32(e-2312))
fZ=(base.I64_extend_i32_s(b5*b6)+(d+base.I64_extend_i32_s(b7*b8)))>>(uint(c)%64)
*_u32(a,uint32(b)+64)=uint32(fZ)
b9= *_i32(a,uint32(l1)+120)
ca= *_i32(a,uint32(e-2424))
cb= *_i32(a,uint32(l1)+68)
cc= *_i32(a,uint32(e-2440))
f0=(base.I64_extend_i32_s(b9*ca)+(d+base.I64_extend_i32_s(cb*cc)))>>(uint(c)%64)
*_u32(a,uint32(b)+68)=uint32(f0)
cd= *_i32(a,uint32(l1)+116)
ce= *_i32(a,uint32(e-2488))
cf= *_i32(a,uint32(l1)+72)
cg= *_i32(a,uint32(e-2376))
f1=(base.I64_extend_i32_s(cd*ce)+(d+base.I64_extend_i32_s(cf*cg)))>>(uint(c)%64)
*_u32(a,uint32(b)+72)=uint32(f1)
ch= *_i32(a,uint32(l1)+112)
ci= *_i32(a,uint32(e-2360))
cj= *_i32(a,uint32(l1)+76)
ck= *_i32(a,uint32(e-2504))
f2=(base.I64_extend_i32_s(ch*ci)+(d+base.I64_extend_i32_s(cj*ck)))>>(uint(c)%64)
*_u32(a,uint32(b)+76)=uint32(f2)
cl= *_i32(a,uint32(l1)+108)
cm= *_i32(a,uint32(e-2520))
cn= *_i32(a,uint32(l1)+80)
co= *_i32(a,uint32(e-2344))
f3=(base.I64_extend_i32_s(cl*cm)+(d+base.I64_extend_i32_s(cn*co)))>>(uint(c)%64)
*_u32(a,uint32(b)+80)=uint32(f3)
cp= *_i32(a,uint32(l1)+104)
cq= *_i32(a,uint32(e-2392))
cr= *_i32(a,uint32(l1)+84)
cs= *_i32(a,uint32(e-2472))
f4=(base.I64_extend_i32_s(cp*cq)+(d+base.I64_extend_i32_s(cr*cs)))>>(uint(c)%64)
*_u32(a,uint32(b)+84)=uint32(f4)
ct= *_i32(a,uint32(l1)+100)
cu= *_i32(a,uint32(e-2456))
cv= *_i32(a,uint32(l1)+88)
cw= *_i32(a,uint32(e-2408))
f5=(base.I64_extend_i32_s(ct*cu)+(d+base.I64_extend_i32_s(cv*cw)))>>(uint(c)%64)
*_u32(a,uint32(b)+88)=uint32(f5)
cx= *_i32(a,uint32(l1)+96)
cy= *_i32(a,uint32(l1)+92)
f6=(base.I64_extend_i32_s(b8*b5)+(d+base.I64_extend_i32_s(f-b7*b6)))>>(uint(c)%64)
*_u32(a,uint32(b)+124)=uint32(f6)
f7=(base.I64_extend_i32_s(cc*b9)+(d+base.I64_extend_i32_s(f-cb*ca)))>>(uint(c)%64)
*_u32(a,uint32(b)+120)=uint32(f7)
f8=(base.I64_extend_i32_s(cg*cd)+(d+base.I64_extend_i32_s(f-cf*ce)))>>(uint(c)%64)
*_u32(a,uint32(b)+116)=uint32(f8)
f9=(base.I64_extend_i32_s(ch*ck)+(d+base.I64_extend_i32_s(f-cj*ci)))>>(uint(c)%64)
*_u32(a,uint32(b)+112)=uint32(f9)
ga=(base.I64_extend_i32_s(cl*co)+(d+base.I64_extend_i32_s(f-cm*cn)))>>(uint(c)%64)
*_u32(a,uint32(b)+108)=uint32(ga)
gb=(base.I64_extend_i32_s(cp*cs)+(d+base.I64_extend_i32_s(f-cq*cr)))>>(uint(c)%64)
*_u32(a,uint32(b)+104)=uint32(gb)
gc=(base.I64_extend_i32_s(ct*cw)+(d+base.I64_extend_i32_s(f-cu*cv)))>>(uint(c)%64)
*_u32(a,uint32(b)+100)=uint32(gc)
cz= *_i32(a,uint32(e-2536))
cA= *_i32(a,uint32(e-2328))
gd=(d+base.I64_extend_i32_s(cy*cz)+base.I64_extend_i32_s(cx*cA))>>(uint(c)%64)
*_u32(a,uint32(b)+92)=uint32(gd)
ge=(base.I64_extend_i32_s(cx*cz)+(d+base.I64_extend_i32_s(f-cy*cA)))>>(uint(c)%64)
*_u32(a,uint32(b)+96)=uint32(ge)
*_i32(a,uint32(l1))=v
ex= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l1)+4)=ex
ey= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+8)=ey
ez= *_i32(a,uint32(b)+96)
*_i32(a,uint32(l1)+12)=ez
eA= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+16)=eA
eB= *_i32(a,uint32(b)+80)
*_i32(a,uint32(l1)+20)=eB
eC= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+24)=eC
eD= *_i32(a,uint32(b)+112)
*_i32(a,uint32(l1)+28)=eD
eE= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+32)=eE
eF= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l1)+36)=eF
eG= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+40)=eG
eH= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l1)+44)=eH
eI= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+48)=eI
eJ= *_i32(a,uint32(b)+88)
*_i32(a,uint32(l1)+52)=eJ
eK= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l1)+56)=eK
eL= *_i32(a,uint32(b)+120)
*_i32(a,uint32(l1)+60)=eL
eM= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+64)=eM
eN= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l1)+68)=eN
eO= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+72)=eO
eP= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l1)+76)=eP
eQ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+80)=eQ
eR= *_i32(a,uint32(b)+84)
*_i32(a,uint32(l1)+84)=eR
eS= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1)+88)=eS
eT= *_i32(a,uint32(b)+116)
*_i32(a,uint32(l1)+92)=eT
eU= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+96)=eU
eV= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l1)+100)=eV
eW= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l1)+104)=eW
eX= *_i32(a,uint32(b)+108)
*_i32(a,uint32(l1)+108)=eX
eY= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+112)=eY
eZ= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l1)+116)=eZ
e0= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+120)=e0
e1= *_i32(a,uint32(b)+124)
*_i32(a,uint32(l1)+124)=e1
m.G0=b+w
return
}
func Fn30002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 float32,l6 int32,l7 int32)int32{a:=m.M
var G,nw,au,ae,e,es,et,nx,eu,bT,ev,ny,ew,nz,ex,ey int32
var ez,eA,U,av,bU,a1,eB,eC,eD,nA,nB,a2,eE,nC,eF,a3 int32
var nD,eG,eH,eI,a4,bV,nE,eJ,nF,nG,bW,eK,nH,bX,eL,nI int32
var nJ,eM,nK,eN,eO,eP,k,V,nL,nM,aw,eQ,D,c,t,nN int32
var nO,nP,bY,eR,nQ,bZ,eS,nR,nS,nT,nU,nV,nW,nX,nY,nZ int32
var n0,n1,n2,n3,n4,eT,eU,eV,a5,ax,j,b0,n5,d,eW,n6 int32
var n7,af,W,n8,ag,eX,f,ay,b1,eY,n9,oa,v,az,X,ob int32
var aA,b2,eZ,e0,a6,E,Y,e1,aB,e2,ah,e3,b3,e4,e5,e6 int32
var e7,e8,b4,b5,b6,b7,a7,a8,a9,b8,ba,b9,e9,fa,fb,ca int32
var fc,aC,aD,fd,oc,bb,od,oe,of,og,oh,fe,ff,bc,bd,oi int32
var fg,oj,fh,ok,fi,fj,fk,cb,fl,aE,aF,fm,ol,be,om,on int32
var oo,op,oq,fn,fo,bf,bg,or,fp,os,fq,ot,fr,ai,ou,ov int32
var ow,ox,fs,cc,ft,cd,ce,cf,oy,oz,oA,oB,bh,fu,fv,aj int32
var oC,oD,oE,oF,oG,oH,oI,fw,cg,fx,ch,ci,cj,oJ,oK,oL int32
var oM,oN,oO,oP,bi,fy,fz,fA,ck,fB,aG,L,fC,fD,q,oQ int32
var oR,fE,oS,oT,oU,oV,oW,oX,fF,fG,oY,oZ,fH,o0,o1,o2 int32
var o3,o4,o5,fI,fJ,o6,o7,fK,o8,o9,pa,pb,pc,pd,fL,cl int32
var pe,pf,pg,fM,fN,fO,cm,N,cn,ak,al,aH,bj,fP,fQ,fR int32
var fS,fT,aI,co,cp,cq,cr,aJ,cs,ct,cu,cv,cw,Z,cx,cy int32
var cz,fU,fV,fW,fX,fY,fZ,f0,f1,cA,cB,O,cC,cD,f2,f3 int32
var f4,ph,cE,pi,f5,f6,f7,pj,cF,f8,f9,ga,gb,pk,gc,pl int32
var cG,gd,ge,pm,pn,po,pp,gf,pq,pr,gg,gh,ps,cH,gi,gj int32
var gk,pt,pu,cI,gl,gm,gn,gp,am,pv,pw,px,py,pz,pA,pB int32
var gq,cJ,cK,cL,cM,gr,pC,pD,pE,pF,pG,pH,pI,bk,gs,gt int32
var gu,cN,gv,aK,P,gw,gx,r,pJ,pK,gy,pL,pM,pN,pO,pP int32
var pQ,gz,gA,pR,pS,gB,pT,pU,pV,pW,pX,pY,gC,gD,pZ,p0 int32
var gE,p1,p2,p3,p4,p5,p6,gF,cO,p7,p8,p9,gG,qa,qb,qc int32
var qd,gH,gI,gJ,gK,gL,gM,gN,gO,cP,cQ,cR,cS,gP,cT,bl int32
var cU,cV,qe,gQ,qf,qg,cW,gR,gS,gT,gU,gV,gW,gX,cX,bm int32
var gY,cY,cZ,c0,c1,c2,gZ,g0,aL,bn,g1,g2,g3,g4,g5,c3 int32
var c4,g6,g7,g8,g9,ha,Q,H,qh,qi,qj,qk,ql,qm,hb,aa int32
var c5,hc,qn,g,hd,he,hf,hg,hh,hi,hj,hk,ab,b,hl,qo int32
var hm,qp,qq,bo,c6,qr,hn,qs,ho,aM,bp,hp,hq,bq,hr,u int32
var l,n,an,hs,br,bs,bt,bu,ht,aN,c7,hu,hv,hw,qt,qu int32
var hx,hy,qv,qw,qx,hz,qy,hA,hB,qz,hC,hD,hE,hF,hG,qA int32
var hH,aO,c8,hI,hJ,hK,qB,qC,hL,hM,qD,qE,qF,hN,qG,hO int32
var hP,qH,hQ,hR,hS,hT,hU,hV,qI,qJ,qK,qL,qM,qN,hW,hX int32
var hY,hZ,bv,c9,aP,o,h0,qO,s,qP,qQ,qR,qS,qT,qU,qV int32
var h1,da,h2,ao,db,h3,qW,qX,dc,dd,qY,qZ,q0,q1,q2,q3 int32
var q4,q5,q6,h4,h5,h6,q7,q8,q9,ra,rb,rc,rd,re,rf,rg int32
var rh,h7,h8,h9,ri,rj,rk,ia,ib,ic,id,bw,bx,ie,rl,I int32
var rm,rn,ro,ig,de,ih,df,dg,ii,rp,rq,dh,di,dj,rr,ij int32
var rs,rt,ru,rv,ik,il,im,rw,rx,ry,in,rz,rA,rB,rC,io int32
var ip,iq,rD,rE,rF,dk,ir,is,it,iu,h,iv,dl,rG,iw,ix int32
var by,iy,bz,iz,bA,bB,bC,iA,iB,ap,rH,w,rI,rJ,rK,iC int32
var rL,rM,rN,rO,iD,iE,iF,iG,iH,iI,rP,rQ,iJ,iK,rR,rS int32
var iL,rT,rU,rV,rW,iM,iN,iO,rX,rY,iP,rZ,r0,r1,r2,iQ int32
var r3,r4,r5,r6,iR,dm,iS,aq,r7,x,r8,r9,sa,iT,sb,sc int32
var sd,se,iU,dn,iV,iW,iX,iY,iZ,sf,sg,i0,i1,sh,si,i2 int32
var sj,sk,sl,sm,i3,i4,i5,sn,so,i6,sp,sq,sr,ss,i7,st int32
var su,sv,sw,i8,i9,ja,jb,jc,bD,jd,do,sx,sy,je,jf,sz int32
var sA,sB,dp,jg,aQ,ac,jh,bE,bF,dq,ji,jj,dr,sC,jk,jl int32
var jm,sD,R,sE,sF,sG,jn,ds,jo,jp,jq,jr,sH,sI,js,jt int32
var sJ,sK,ju,jv,jw,sL,sM,jx,sN,sO,sP,sQ,jy,sR,aR,sS int32
var dt,jz,du,dv,jA,jB,jC,jD,sT,sU,jE,jF,jG,sV,sW,sX int32
var sY,jH,jI,jJ,sZ,s0,jK,s1,s2,s3,s4,jL,jM,dw,jN,jO int32
var dx,s5,s6,jP,s7,s8,s9,dy,ta,tb,bG,aS,dz,dA,jQ,tc int32
var td,jR,jS,te,tf,tg,jT,th,jU,jV,ti,jW,jX,jY,jZ,j0 int32
var j1,j2,dB,j3,tj,tk,j4,j5,tl,tm,tn,j6,to,j7,j8,tp int32
var j9,ka,kb,kc,dC,kd,dD,ke,kf,kg,kh,ki,kj,kk,kl,km int32
var kn,J,y,z,aT,ko,dE,dF,kp,aU,kq,dG,kr,ks,kt,tq int32
var tr,ku,kv,ts,tt,tu,kw,tv,kx,ky,tw,kz,kA,kB,kC,kD int32
var kE,kF,tx,ty,tz,S,kG,dH,aV,A,kH,tA,F,kI,tB,tC int32
var tD,tE,kJ,dI,kK,ar,dJ,kL,tF,tG,dK,dL,tH,tI,kM,tJ int32
var tK,tL,tM,kN,kO,kP,tN,tO,tP,tQ,kQ,tR,tS,tT,tU,kR int32
var kS,kT,tV,tW,tX,kU,kV,kW,kX,bH,bI,kY,tY,K,tZ,t0 int32
var t1,kZ,dM,k0,dN,dO,k1,t2,t3,dP,dQ,dR,t4,k2,t5,t6 int32
var t7,t8,k3,k4,k5,t9,ua,ub,k6,uc,ud,ue,uf,k7,k8,k9 int32
var ug,uh,ui,p,la,lb,lc,ld,i,le,dS,uj,lf,lg,bJ,lh int32
var bK,li,bL,bM,bN,lj,lk,as,uk,B,ul,um,un,ll,uo,up int32
var uq,ur,lm,ln,lo,lp,lq,lr,us,ut,ls,lt,uu,uv,lu,uw int32
var ux,uy,uz,lv,lw,lx,uA,uB,ly,uC,uD,uE,uF,lz,uG,uH int32
var uI,uJ,lA,dT,lB,at,uK,C,uL,uM,uN,lC,uO,uP,uQ,uR int32
var lD,dU,lE,lF,lG,lH,lI,uS,uT,lJ,lK,uU,uV,lL,uW,uX int32
var uY,uZ,lM,lN,lO,u0,u1,lP,u2,u3,u4,u5,lQ,u6,u7,u8 int32
var u9,lR,lS,lT,lU,lV,bO,lW,dV,va,vb,lX,lY,vc,vd,ve int32
var dW,lZ,aW,ad,l8,bP,bQ,dX,l9,ma,dY,vf,mb,mc,md,vg int32
var T,vh,vi,vj,me,dZ,mf,mg,mh,mi,vk,vl,mj,mk,vm,vn int32
var ml,mm,mn,vo,vp,mo,vq,vr,vs,vt,mp,vu,aX,vv,d0,mq int32
var d1,d2,mr,ms,mt,mu,vw,vx,mv,mw,mx,vy,vz,vA,vB,my int32
var mz,mA,vC,vD,mB,vE,vF,vG,vH,mC,mD,d3,mE,mF,d4,vI int32
var vJ,mG,vK,vL,vM,vN,vO,bR,aY,d5,d6,mH,vP,vQ,mI,mJ int32
var vR,vS,vT,mK,vU,mL,mM,vV,mN,mO,mP,mQ,mR,mS,mT,d7 int32
var mU,vW,vX,mV,mW,vY,vZ,v0,mX,v1,mY,mZ,v2,m0,m1,m2 int32
var m3,d8,m4,d9,m5,v3,aZ int32
var ea,m6,m7,m8,eb,m9,na,nb,nc,nd,ne,nf,ng,nh,ni,nj int64
var nk,nl,ec,nm,ed,v4,a0,bS,v5,nn int64
var ee,ef,v6,no,eg,eh,v7,np,ei,ej,v8,nq,ek,el,v9,nr float64
var em,ns,nt,wa,nu,nv,wb,en,eo,ep,wc,eq,er,wd,we float64
_=ql
G=0
nw=m.G0
au=nw-240
m.G0=au
ae= *_i32(a,uint32(l7)+12)
e= *_i32(a,uint32(l7)+8)
es=1
if l3!=0{goto p
}
eA=es
q:U=eA
av=0
h:bU=0
*_i32(a,uint32(l7))=bU
*_i32(a,uint32(l7)+4)=av
a1= *_i32(a,uint32(l7)+8)
eB= *_i32(a,uint32(l7)+12)
eC=base.B2i32(a1<=bU)|base.B2i32(eB<=bU)
if eC!=0{goto r
}
switch av{case 0,4:goto i
default:eD=4
}
s:nA=Fn30144(m,l7,eD)
a=m.M
if nA!=0{goto i
}
a4=0
e:if a4==0{aZ=G
goto d
}
if l6==0{goto f
}
if e<4{goto f
}
if ae<4{goto f
}
bV= *(*int32)(unsafe.Add(a,_consts[160]))
if bV==28240704{goto t
}
*(*int32)(unsafe.Add(a,_consts[161]))=bV
eJ=bV
u:nF= *(*int32)(unsafe.Add(a,_consts[162]))
if eJ!=nF{goto v
}
w:eM= *_i32(a,uint32(l7)+16)
nK= *_i32(a,uint32(l7)+28)
eN= *_i32(a,uint32(l7)+20)
eO= *_i32(a,uint32(l7)+32)
eP= *_i32(a,uint32(l7)+24)
k= *_i32(a,uint32(l7)+8)
V= *_i32(a,uint32(l7)+12)
nL= *(*int32)(unsafe.Add(a,_consts[163]))
nM=m.G0
aw=nM-16
m.G0=aw
*_i32(a,uint32(aw)+12)=13
*_i32(a,uint32(aw)+8)=nL
eQ=aw+8
D=0
if eP==D{H=D
goto b
}
if eN==0{H=D
goto b
}
if eM==0{H=D
goto b
}
if l2==0{H=D
goto b
}
if l1==0{H=D
goto b
}
if l0==0{H=D
goto b
}
if uint32(k-2147483647)<2147483650{H=D
goto b
}
if uint32(V-2147483647)<2147483650{H=D
goto b
}
c= *_i32(a,uint32(eQ)+4)
t= *_i32(a,uint32(eQ))
nN= *(*int32)(unsafe.Add(a,_consts[161]))
nO= *(*int32)(unsafe.Add(a,_consts[162]))
if nN!=nO{goto x
}
y:nT= *_i32(a,uint32(t)+40)
nU= *_i32(a,uint32(t)+36)
nV= *_i32(a,uint32(t)+32)
nW= *_i32(a,uint32(t)+20)
nX= *_i32(a,uint32(t)+16)
nY= *_i32(a,uint32(t)+8)
nZ= *_i32(a,uint32(t)+4)
n0= *_i32(a,uint32(t))
n1= *_i32(a,uint32(t)+24)
n2= *_i32(a,uint32(t)+44)
n3= *_i32(a,uint32(t)+28)
n4= *_i32(a,uint32(t)+12)
eT=1
eU=V+eT
eV= -2
a5=eU&eV
ax=k+eT
j=ax&eV
b0=j*3
nf=base.I64_extend_i32_s(b0)<<2
if uint64(nf)<=4294967295{goto z
}
d=G
A:ng=base.I64_extend_i32_s(j)
nh=ng*base.I64_extend_i32_s(a5)<<1
if uint64(nh)<=4294967295{goto B
}
af=G
W=G
C:ni=ng<<2
if uint64(ni)<=4294967295{goto D
}
ag=G
E:eX=1
f=ax>>(uint(eX)%32)
ay=f*3
nj=base.I64_extend_i32_s(ay)
b1=eU>>(uint(eX)%32)
nk=nj*base.I64_extend_i32_s(b1)<<1
if uint64(nk)<=4294967295{goto F
}
v=D
az=G
G:X=0
nl=nj<<1
if uint64(nl)<=4294967295{goto H
}
aA=G
I:if d==0{Q=X
goto c
}
if ag==0{Q=X
goto c
}
if az==0{Q=X
goto c
}
if af==0{Q=X
goto c
}
if W==0{Q=X
goto c
}
if v==0{Q=X
goto c
}
if aA==0{Q=X
goto c
}
b2=2
if V<=0{goto J
}
a6=1
E=d+b0<<(uint(a6)%32)
Y=j<<2
e1=E+Y
aB=j<<(uint(a6)%32)
e2=E+aB
if j<=a6{goto K
}
ah=j
L:e3=1
b3=l4<<(uint(e3)%32)
e4=6
e5=f*e4
e6=j*e4
e7=d+Y
e8=d+aB
b4=v
b5=af
b6=aB+W
b7=W
a7=l1
a8=l0
a9=l2
b8=aB+af
ba=az
b9=G
M:e9=1
if k<=e9{goto N
}
fa=k
O:fb=1
ca=k+fb
fc=ca& -2
aC=d
aD=0
fd=fa
P:oc=int32(*_u8(a,uint32(a8+aD)))
bb=2
od=oc<<(uint(bb)%32)
*_u16(a,uint32(aC))=uint16(od)
oe=int32(*_u8(a,uint32(a7+aD)))
of=oe<<(uint(bb)%32)
*_u16(a,uint32(aC+ca<<(uint(fb)%32)&-4))=uint16(of)
og=int32(*_u8(a,uint32(a9+aD)))
oh=og<<(uint(bb)%32)
*_u16(a,uint32(aC+fc<<2))=uint16(oh)
fe=fd-1
if fe!=0{aC=aC+bb
aD=aD+4
fd=fe
goto P
}
if k&1!=0{goto Q
}
R:if b9!=V-e3{goto S
}
if e6==0{goto j
}
base.MemoryCopy(m,E,d,e6)
j:fr=ah
ai=0
T:ou=int32(*_u16(a,uint32(ai+d)))
ov=int32(*_u16(a,uint32(ai+e8)))
ow=int32(*_u16(a,uint32(ai+e7)))
ox=int32(uint32(ou*13933+ov*46871+ow*4732+32768)>>16)
*_u16(a,uint32(ai+b7))=uint16(ox)
fs=fr-1
if fs!=0{fr=fs
ai=ai+2
goto T
}
cc=e2
ft=ah
cd=b6
ce=E
cf=e1
U:oy=int32(*_u16(a,uint32(ce)))
oz=int32(*_u16(a,uint32(cc)))
oA=int32(*_u16(a,uint32(cf)))
oB=int32(uint32(oy*13933+oz*46871+oA*4732+32768)>>16)
*_u16(a,uint32(cd))=uint16(oB)
bh=2
fu=ft-1
if fu!=0{cc=cc+bh
ft=fu
cd=cd+bh
ce=ce+bh
cf=cf+bh
goto U
}
fv=ah
aj=0
V:oC=int32(*_u16(a,uint32(aj+d)))
oD=Fn30201(m,oC,c)
a=m.M
oE=int32(*_u16(a,uint32(aj+e8)))
oF=Fn30201(m,oE,c)
a=m.M
oG=int32(*_u16(a,uint32(aj+e7)))
oH=Fn30201(m,oG,c)
a=m.M
oI=Fn30202(m,base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(oD)*13933+base.I64_extend_i32_u(oF)*46871+base.I64_extend_i32_u(oH)*4732+32768)>>16)),c)
a=m.M
*_u16(a,uint32(aj+b5))=uint16(oI)
fw=fv-1
if fw!=0{fv=fw
aj=aj+2
goto V
}
cg=e2
fx=ah
ch=b8
ci=E
cj=e1
W:oJ=int32(*_u16(a,uint32(ci)))
oK=Fn30201(m,oJ,c)
a=m.M
oL=int32(*_u16(a,uint32(cg)))
oM=Fn30201(m,oL,c)
a=m.M
oN=int32(*_u16(a,uint32(cj)))
oO=Fn30201(m,oN,c)
a=m.M
oP=Fn30202(m,base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(oK)*13933+base.I64_extend_i32_u(oM)*46871+base.I64_extend_i32_u(oO)*4732+32768)>>16)),c)
a=m.M
*_u16(a,uint32(ch))=uint16(oP)
bi=2
fy=fx-1
if fy!=0{cg=cg+bi
fx=fy
ch=ch+bi
ci=ci+bi
cj=cj+bi
goto W
}
fz=1
if f<=fz{goto X
}
fA=f
Y:ck=f<<2
fB=f<<3
aG=ba
L=0
fC=fA
Z:fD=E+L
q=2
oQ=int32(*_u16(a,uint32(fD+q)))
oR=int32(*_u16(a,uint32(fD)))
fE=d+L
oS=int32(*_u16(a,uint32(fE+q)))
oT=int32(*_u16(a,uint32(fE)))
oU=Fn30201(m,oT,c)
a=m.M
oV=Fn30201(m,oS,c)
a=m.M
oW=Fn30201(m,oR,c)
a=m.M
oX=Fn30201(m,oQ,c)
a=m.M
fF=Fn30202(m,int32(uint32(oU+oV+oW+oX+q)>>(uint(q)%32)),c)
a=m.M
fG=L+(E+ck)
oY=int32(*_u16(a,uint32(fG+q)))
oZ=int32(*_u16(a,uint32(fG)))
fH=L+(d+ck)
o0=int32(*_u16(a,uint32(fH+q)))
o1=int32(*_u16(a,uint32(fH)))
o2=Fn30201(m,o1,c)
a=m.M
o3=Fn30201(m,o0,c)
a=m.M
o4=Fn30201(m,oZ,c)
a=m.M
o5=Fn30201(m,oY,c)
a=m.M
fI=Fn30202(m,int32(uint32(o2+o3+o4+o5+q)>>(uint(q)%32)),c)
a=m.M
fJ=L+(E+fB)
o6=int32(*_u16(a,uint32(fJ+q)))
o7=int32(*_u16(a,uint32(fJ)))
fK=L+(d+fB)
o8=int32(*_u16(a,uint32(fK+q)))
o9=int32(*_u16(a,uint32(fK)))
pa=Fn30201(m,o9,c)
a=m.M
pb=Fn30201(m,o8,c)
a=m.M
pc=Fn30201(m,o7,c)
a=m.M
pd=Fn30201(m,o6,c)
a=m.M
fL=Fn30202(m,int32(uint32(pa+pb+pc+pd+q)>>(uint(q)%32)),c)
a=m.M
cl=int32(uint32(fF*13933+fI*46871+fL*4732+32768)>>16)
pe=fF-cl
*_u16(a,uint32(aG))=uint16(pe)
pf=fI-cl
*_u16(a,uint32(aG+f<<1))=uint16(pf)
pg=fL-cl
*_u16(a,uint32(aG+ck))=uint16(pg)
fM=fC-1
if fM!=0{aG=aG+q
L=L+4
fC=fM
goto Z
}
if e5!=0{goto aa
}
ab:fN=ay<<1
fO=b9+2
if fO<V{b4=fN+b4
b5=b5+Y
b6=b6+Y
b7=b7+Y
a7=a7+b3
a8=b3+a8
a9=b3+a9
b8=Y+b8
ba=ba+fN
b9=fO
goto M
}
cm=ah
N=aB
cn=Y
ac:ak=1
al=d+b0<<(uint(ak)%32)
aH=j<<(uint(ak)%32)
bj=2
fP=int32(uint32(ax)>>(uint(ak)%32))
fQ=f<<(uint(ak)%32)
fR=fQ-bj
fS=j-ak
fT=fS>>(uint(ak)%32)
aI=0
ec= -1
k:cp=v
cr=v
ed=0
cs=v
cu=af
cw=az
cx=W
cz=0
co=cp
cq=cr
nm=ed
aJ=cs
ct=cu
cv=cw
Z=cx
cy=cz
ad:fU=Z+fS<<1
fV=0
fW=aJ+fR
if cy<a5-bj{goto ae
}
fX=fV
af:fY=fX<<1
fZ=2
f0=Z+aH
f1=fY+aJ
cA=fP*12
cB=fV
O=0
cC=fP<<4-bj
cD=N-bj
f2= -3
ag:f3=cB+d
f4=0
ph=int32(*_u16(a,uint32(Z)))
cE=O+aJ
pi=int32(*_i16(a,uint32(cE)))
f5=2
f6=pi*3+f5
f7=O+cq
pj=int32(*_i16(a,uint32(f7)))
cF=ph+(f6+pj)>>(uint(f5)%32)
if f4<=cF{goto ah
}
f8=f4
ai:if cF&-1024!=0{goto aj
}
f9=cF
ak: *_u16(a,uint32(f3))=uint16(f9)
ga=cA+d
gb=0
pk=int32(*_u16(a,uint32(f0)))
gc=O+f1
pl=int32(*_i16(a,uint32(gc)))
cG=pk+(f6+pl)>>2
if gb<=cG{goto al
}
gd=gb
am:if cG&-1024!=0{goto an
}
ge=cG
ao: *_u16(a,uint32(ga))=uint16(ge)
pm= *(*int32)(unsafe.Add(a,_consts[164]))
m.T0[pm].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,cE,f7,fT,Z+fZ,f3+2,10)
a=m.M
pn=m.ExcPending
if pn!=0{goto a
}
po= *(*int32)(unsafe.Add(a,_consts[164]))
m.T0[po].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,cE,gc,fT,f0+fZ,ga+2,10)
a=m.M
pp=m.ExcPending
if pp!=0{goto a
}
gf=0
pq=int32(*_u16(a,uint32(fU)))
pr=int32(*_i16(a,uint32(O+fW)))
gg=2
gh=pr*3+gg
ps=int32(*_i16(a,uint32(O+(cq+fR))))
cH=pq+(gh+ps)>>(uint(gg)%32)
if gf<=cH{goto ap
}
gi=gf
aq:if cH&-1024!=0{goto ar
}
gj=cH
as: *_u16(a,uint32(d+cD))=uint16(gj)
gk=0
pt=int32(*_u16(a,uint32(fU+aH)))
pu=int32(*_i16(a,uint32(O+(fW+fY))))
cI=pt+(gh+pu)>>2
if gk<=cI{goto at
}
gl=gk
au:if cI&-1024!=0{goto av
}
gm=cI
aw: *_u16(a,uint32(d+cC))=uint16(gm)
gn=f2+1
if gn!=0{cA=cA+N
cB=cB+N
O=O+fQ
cC=N+cC
cD=N+cD
f2=gn
goto ag
}
gp=cm
am=0
ax:pv=int32(*_u16(a,uint32(am+d)))
pw=Fn30201(m,pv,c)
a=m.M
px=int32(*_u16(a,uint32(am+(d+aH))))
py=Fn30201(m,px,c)
a=m.M
pz=int32(*_u16(a,uint32(am+(d+cn))))
pA=Fn30201(m,pz,c)
a=m.M
pB=Fn30202(m,base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(pw)*13933+base.I64_extend_i32_u(py)*46871+base.I64_extend_i32_u(pA)*4732+32768)>>16)),c)
a=m.M
*_u16(a,uint32(am+ag))=uint16(pB)
gq=gp-1
if gq!=0{gp=gq
am=am+2
goto ax
}
cJ=al+cn
cK=al+aH
cL=al
cM=ag+aH
gr=cm
ay:pC=int32(*_u16(a,uint32(cL)))
pD=Fn30201(m,pC,c)
a=m.M
pE=int32(*_u16(a,uint32(cK)))
pF=Fn30201(m,pE,c)
a=m.M
pG=int32(*_u16(a,uint32(cJ)))
pH=Fn30201(m,pG,c)
a=m.M
pI=Fn30202(m,base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(pD)*13933+base.I64_extend_i32_u(pF)*46871+base.I64_extend_i32_u(pH)*4732+32768)>>16)),c)
a=m.M
*_u16(a,uint32(cM))=uint16(pI)
bk=2
gs=gr-1
if gs!=0{cJ=cJ+bk
cK=cK+bk
cL=cL+bk
cM=cM+bk
gr=gs
goto ay
}
gt=1
if f<=gt{goto az
}
gu=f
aA:cN=f<<2
gv=f<<3
aK=aA
P=0
gw=gu
aB:gx=al+P
r=2
pJ=int32(*_u16(a,uint32(gx+r)))
pK=int32(*_u16(a,uint32(gx)))
gy=d+P
pL=int32(*_u16(a,uint32(gy+r)))
pM=int32(*_u16(a,uint32(gy)))
pN=Fn30201(m,pM,c)
a=m.M
pO=Fn30201(m,pL,c)
a=m.M
pP=Fn30201(m,pK,c)
a=m.M
pQ=Fn30201(m,pJ,c)
a=m.M
gz=Fn30202(m,int32(uint32(pN+pO+pP+pQ+r)>>(uint(r)%32)),c)
a=m.M
gA=P+(al+cN)
pR=int32(*_u16(a,uint32(gA+r)))
pS=int32(*_u16(a,uint32(gA)))
gB=P+(d+cN)
pT=int32(*_u16(a,uint32(gB+r)))
pU=int32(*_u16(a,uint32(gB)))
pV=Fn30201(m,pU,c)
a=m.M
pW=Fn30201(m,pT,c)
a=m.M
pX=Fn30201(m,pS,c)
a=m.M
pY=Fn30201(m,pR,c)
a=m.M
gC=Fn30202(m,int32(uint32(pV+pW+pX+pY+r)>>(uint(r)%32)),c)
a=m.M
gD=P+(al+gv)
pZ=int32(*_u16(a,uint32(gD+r)))
p0=int32(*_u16(a,uint32(gD)))
gE=P+(d+gv)
p1=int32(*_u16(a,uint32(gE+r)))
p2=int32(*_u16(a,uint32(gE)))
p3=Fn30201(m,p2,c)
a=m.M
p4=Fn30201(m,p1,c)
a=m.M
p5=Fn30201(m,p0,c)
a=m.M
p6=Fn30201(m,pZ,c)
a=m.M
gF=Fn30202(m,int32(uint32(p3+p4+p5+p6+r)>>(uint(r)%32)),c)
a=m.M
cO=int32(uint32(gz*13933+gC*46871+gF*4732+32768)>>16)
p7=gz-cO
*_u16(a,uint32(aK))=uint16(p7)
p8=gC-cO
*_u16(a,uint32(aK+f<<1))=uint16(p8)
p9=gF-cO
*_u16(a,uint32(aK+cN))=uint16(p9)
gG=gw-1
if gG!=0{aK=aK+r
P=P+4
gw=gG
goto aB
}
qa= *(*int32)(unsafe.Add(a,_consts[165]))
v4=m.T0[qa].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,ct,ag,Z,N,10)
a=m.M
qb=m.ExcPending
if qb!=0{goto a
}
qc= *(*int32)(unsafe.Add(a,_consts[166]))
m.T0[qc].(func(*base.Module,int32,int32,int32,int32))(m,cv,aA,co,ay)
a=m.M
qd=m.ExcPending
if qd!=0{goto a
}
a0=nm+v4
gH=1
gI=ay<<(uint(gH)%32)
gJ=N<<(uint(gH)%32)
gK=cy+2
if gK<a5{cp=co+gI
cr=aJ
ed=a0
cs=f1
cu=ct+gJ
cw=cv+gI
cx=gJ+Z
cz=gK
co=cp
cq=cr
nm=ed
aJ=cs
ct=cu
cv=cw
Z=cx
cy=cz
goto ad
}
if aI==0{aI=1
ec=a0
goto k
}
if uint64(a0)<uint64(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(j),float64(3)),base.F64_convert_i32_s(a5)))){goto l
}
if uint64(ec)<uint64(a0){goto l
}
if uint32(aI)<3{aI=aI+1
ec=a0
goto k
}
l:gL=1
if V<=gL{goto aC
}
gM=V
aD:gN=1
if k<=gN{goto aE
}
gO=k
aF:cP=v
cQ=W
cR=0
cS=eM
aG:gP=0
cT=gP
bl=gP
aH:cU=int32(*_u16(a,uint32(cQ+cT)))
cV=cP+bl&-2
qe=int32(*_i16(a,uint32(cV)))
gQ=1
qf=int32(*_i16(a,uint32(cV+f<<(uint(gQ)%32))))
qg=int32(*_i16(a,uint32(cV+j<<(uint(gQ)%32))))
cW=(n0*(cU+qe)+131072+nZ*(qf+cU)+nY*(qg+cU)+n4<<(uint(b2)%32))>>18
if 255<uint32(cW&65535){goto aI
}
gR=cW
aJ: *_u8(a,uint32(bl+cS))=uint8(gR)
gS=bl+1
if gO!=gS{cT=cT+2
bl=gS
goto aH
}
if cR&1!=0{goto aK
}
gT=0
aL:gU=1
gV=cR+gU
if gV!=gM{cP=cP+gT*f<<(uint(gU)%32)
cQ=cQ+ax<<1&-4
cR=gV
cS=nK+cS
goto aG
}
gW=1
if b1<=gW{goto aM
}
gX=b1
aN:cX=f*6
bm=1
if f<=bm{goto aO
}
gY=f
aP:cY=v
cZ=eN
c0=v+f<<(uint(bm)%32)
c1=eP
c2=v+ax<<(uint(bm)%32)&-4
gZ=0
aQ:g0=0
aL=g0
bn=g0
aR:g1=int32(*_i16(a,uint32(aL+cY)))
g2=131072
g3=int32(*_i16(a,uint32(aL+c0)))
g4=int32(*_i16(a,uint32(aL+c2)))
g5=18
c3=(nV*g1+g2+nU*g3+nT*g4+n2<<(uint(b2)%32))>>(uint(g5)%32)
c4=(g1*nX+g2+g3*nW+g4*n1+n3<<(uint(b2)%32))>>(uint(g5)%32)
if 255<uint32(c4&65535){goto aS
}
g6=c4
aT: *_u8(a,uint32(bn+cZ))=uint8(g6)
if 255<uint32(c3&65535){goto aU
}
g7=c3
aV: *_u8(a,uint32(bn+c1))=uint8(g7)
g8=aL+2
if gY<<1!=g8{aL=g8
bn=bn+1
goto aR
}
g9=1
ha=gZ+g9
if ha!=gX{cY=cY+cX
cZ=cZ+eO
c0=c0+cX
c1=c1+eO
c2=c2+cX
gZ=ha
goto aQ
}
Q=g9
c:Fn38023(m,W)
a=m.M
Fn38023(m,v)
a=m.M
Fn38023(m,af)
a=m.M
Fn38023(m,az)
a=m.M
Fn38023(m,ag)
a=m.M
Fn38023(m,aA)
a=m.M
Fn38023(m,d)
a=m.M
H=Q
b:m.G0=aw+16
if H==0{goto aW
}
if U!=0{aZ=1
goto d
}
aX:qi= *_i32(a,uint32(l7)+36)
qj= *_i32(a,uint32(l7)+40)
qk= *(*int32)(unsafe.Add(a,_consts[167]))
ql=m.T0[qk].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l3,l4,e,ae,qi,qj)
a=m.M
qm=m.ExcPending
if qm!=0{goto a
}
aY:aZ=1
d:m.G0=au+240
return aZ
p:et= *(*int32)(unsafe.Add(a,_consts[160]))
nx= *(*int32)(unsafe.Add(a,_consts[168]))
if et!=nx{goto aZ
}
a0:eu=0
if ae<=eu{U=es
av=eu
goto h
}
bT=l3
ev=ae+1
a1:ny= *(*int32)(unsafe.Add(a,_consts[169]))
ew=m.T0[ny].(func(*base.Module,int32,int32)int32)(m,bT,e)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
ex=base.B2i32(ew==0)
if ew!=0{U=ex
av=4
goto h
}
ey=1
ez=ev-ey
if ey<ez{bT=l4+bT
ev=ez
goto a1
}
eA=ex
goto q
aZ: *(*int32)(unsafe.Add(a,_consts[170]))=18828
*(*int32)(unsafe.Add(a,_consts[171]))=18829
*(*int32)(unsafe.Add(a,_consts[172]))=18830
*(*int32)(unsafe.Add(a,_consts[173]))=18831
*(*int32)(unsafe.Add(a,_consts[174]))=18832
*(*int32)(unsafe.Add(a,_consts[175]))=18833
*(*int32)(unsafe.Add(a,_consts[176]))=18834
*(*int32)(unsafe.Add(a,_consts[167]))=18835
*(*int32)(unsafe.Add(a,_consts[177]))=18836
*(*int32)(unsafe.Add(a,_consts[178]))=18837
*(*int32)(unsafe.Add(a,_consts[169]))=18838
*(*int32)(unsafe.Add(a,_consts[179]))=18839
*(*int32)(unsafe.Add(a,_consts[168]))=et
goto a0
a:return 0
i:nB= *_i32(a,uint32(l7)+156)
Fn38023(m,nB)
a=m.M
ea=0
*_i64(a,uint32(l7)+16)=ea
a2=0
*_i32(a,uint32(l7)+156)=a2
*_i64(a,uint32(l7)+24)=ea
*_i64(a,uint32(l7)+32)=ea
*_i32(a,uint32(l7)+40)=a2
m6=base.I64_extend_i32_s(a1)
m7=1
m8=int64(uint64(m6+m7)>>(uint(m7)%64))
eE=base.I32_wrap_i64(m8)
if eC|base.B2i32(eE<=a2)==a2{goto a2
}
a3:nC=Fn30144(m,l7,5)
a=m.M
a4=nC
goto e
r:eD=5
goto s
a4:eF=av<<29>>31&a1
nb=base.I64_extend_i32_s(eF)*eb
nc=eb*m6
nd=1
ne=base.I64_extend32_s(m8)*(na>>(uint(nd)%64))
a3=Fn30193(m,nb+nc+ne<<(uint(nd)%64),1)
a=m.M
if a3==0{goto a5
}
*_i32(a,uint32(l7)+40)=eF
*_i32(a,uint32(l7)+32)=eE
*_i32(a,uint32(l7)+28)=a1
*_i32(a,uint32(l7)+156)=a3
*_i32(a,uint32(l7)+16)=a3
eG=a3+base.I32_wrap_i64(nc)
*_i32(a,uint32(l7)+20)=eG
eH=base.I32_wrap_i64(ne)
eI=eG+eH
*_i32(a,uint32(l7)+24)=eI
if nb!=0{goto a6
}
a7:a4=1
goto e
a2:eb=base.I64_extend_i32_s(eB)
m9=1
na=eb+m9
if 0<base.I32_wrap_i64(int64(uint64(na)>>(uint(m9)%64))){goto a4
}
goto a3
a5:nD=Fn30144(m,l7,1)
a=m.M
a4=nD
goto e
a6: *_i32(a,uint32(l7)+36)=eH+eI
goto a7
a8:v3= *_i32(a,uint32(l7)+92)
if v3==0{goto a9
}
ba:aZ=0
goto d
f:hb=1
aa=(e+hb)>>(uint(hb)%32)
c5=2
bS=base.I64_extend_i32_s(aa<<(uint(c5)%32))
hc=0
if bS!=0{goto bb
}
bc:qn=Fn38022(m,c5*base.I32_wrap_i64(bS))
a=m.M
g=qn
m:hd= *_i32(a,uint32(l7)+36)
he= *_i32(a,uint32(l7)+24)
hf= *_i32(a,uint32(l7)+20)
hg= *_i32(a,uint32(l7)+16)
if base.F32_gt(l5,float32(0))==0{goto bd
}
hh=au+16
hi=au+8
base.MemoryCopy(m,hh,int32(25651312),int32(220))
*_i64(a,uint32(hi))=133143986176
if base.F32_gt(l5,float32(1))!=0{goto be
}
hj=base.I32_trunc_sat_f32_u(base.F32_mul(l5,float32(256)))
bf:if base.F32_lt(l5,float32(0))!=0{goto bg
}
hk=hj
bh: *_i32(a,uint32(hi)+228)=hk
ab=hh
b=au+8
bi:hl= *(*int32)(unsafe.Add(a,_consts[160]))
qo= *(*int32)(unsafe.Add(a,_consts[180]))
if hl!=qo{goto bj
}
bk:hm= *(*int32)(unsafe.Add(a,_consts[160]))
qp= *(*int32)(unsafe.Add(a,_consts[181]))
if hm!=qp{goto bl
}
bm:if g==0{goto a8
}
hq=ae>>1
if 0<hq{goto bn
}
J=l0
y=l1
z=l2
aT=l3
ko=hg
dE=he
dF=hf
kp=hd
bo:if ae&1==0{goto g
}
if 0<e{goto bp
}
bq:if U==0{goto br
}
bs:S=0
kG=e>>1
if kG<=S{goto bt
}
dH=4
aV=g
A=0
kH=kG
bu:tA=int32(*_u8(a,uint32(A+(J+dH))))
F=1
kI=int32(*_u16(a,uint32(tA<<(uint(F)%32))+uint32(_consts[182])))
tB=int32(*_u8(a,uint32(A+(J+S))))
tC=int32(*_u16(a,uint32(tB<<(uint(F)%32))+uint32(_consts[182])))
tD=int32(*_u8(a,uint32(J+A)))
tE=int32(*_u16(a,uint32(tD<<(uint(F)%32))+uint32(_consts[182])))
kJ=kI+(tC+(kI+tE))
dI=511
kK=kJ&dI
ar=7
dJ=4092
kL=int32(uint32(kJ)>>(uint(ar)%32))&dJ
tF= *_i32(a,uint32(kL)+uint32(_consts[183]))
tG= *_i32(a,uint32(kL)+uint32(_consts[184]))
dK=512
dL= -64
tH=int32(uint32(kK*tF+tG*(dK-kK)-dL)>>(uint(ar)%32))
*_u16(a,uint32(aV))=uint16(tH)
tI=int32(*_u8(a,uint32(A+(y+dH))))
kM=int32(*_u16(a,uint32(tI<<(uint(F)%32))+uint32(_consts[182])))
tJ=int32(*_u8(a,uint32(A+(y+S))))
tK=int32(*_u16(a,uint32(tJ<<(uint(F)%32))+uint32(_consts[182])))
tL=int32(*_u8(a,uint32(y+A)))
tM=int32(*_u16(a,uint32(tL<<(uint(F)%32))+uint32(_consts[182])))
kN=kM+(tK+(kM+tM))
kO=kN&dI
kP=int32(uint32(kN)>>(uint(ar)%32))&dJ
tN= *_i32(a,uint32(kP)+uint32(_consts[183]))
tO= *_i32(a,uint32(kP)+uint32(_consts[184]))
tP=int32(uint32(kO*tN+tO*(dK-kO)-dL)>>(uint(ar)%32))
*_u16(a,uint32(aV+2))=uint16(tP)
tQ=int32(*_u8(a,uint32(A+(z+dH))))
kQ=int32(*_u16(a,uint32(tQ<<(uint(F)%32))+uint32(_consts[182])))
tR=int32(*_u8(a,uint32(A+(z+S))))
tS=int32(*_u16(a,uint32(tR<<(uint(F)%32))+uint32(_consts[182])))
tT=int32(*_u8(a,uint32(z+A)))
tU=int32(*_u16(a,uint32(tT<<(uint(F)%32))+uint32(_consts[182])))
kR=kQ+(tS+(kQ+tU))
kS=kR&dI
kT=int32(uint32(kR)>>(uint(ar)%32))&dJ
tV= *_i32(a,uint32(kT)+uint32(_consts[183]))
tW= *_i32(a,uint32(kT)+uint32(_consts[184]))
tX=int32(uint32(kS*tV+tW*(dK-kS)-dL)>>(uint(ar)%32))
*_u16(a,uint32(aV+4))=uint16(tX)
kU=8
kV=aV+kU
kW=A+kU
kX=kH-F
if kX!=0{aV=kV
A=kW
kH=kX
goto bu
}
bH=kV
bI=kW
bv:if e&1!=0{goto bw
}
n:if b==0{goto bx
}
if 0<aa{goto by
}
g:Fn38023(m,g)
a=m.M
goto aY
t:nE= *(*int32)(unsafe.Add(a,_consts[161]))
eJ=nE
goto u
v: *(*int32)(unsafe.Add(a,_consts[166]))=19024
*(*int32)(unsafe.Add(a,_consts[165]))=19025
*(*int32)(unsafe.Add(a,_consts[164]))=19026
nG= *(*int32)(unsafe.Add(a,_consts[185]))
if nG==0{goto bz
}
bA:nJ= *(*int32)(unsafe.Add(a,_consts[161]))
*(*int32)(unsafe.Add(a,_consts[162]))=nJ
goto w
bz:ee=float64(0)
bW= -4100
bB:ef=base.F64_mul(ee,float64(0.0009765625))
if base.F64_gt(ef,float64(0.08124285829863151))==0{goto bC
}
v6=Fn37887(m,base.F64_mul(base.F64_add(ef,float64(0.09929682680944)),float64(0.909672415686275)),float64(2.2222222222222223))
a=m.M
no=v6
bD: *_i32(a,uint32(bW)+uint32(_consts[186]))=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(no,float64(65536)),float64(0.5)))
eK=bW+4
if eK!=0{ee=base.F64_add(ee,float64(1))
bW=eK
goto bB
}
nH= *(*int32)(unsafe.Add(a,_consts[187]))
*(*int32)(unsafe.Add(a,_consts[186]))=nH
eg=float64(0)
bX= -2052
bE:eh=base.F64_mul(eg,float64(0.001953125))
if base.F64_gt(eh,float64(0.018053968510807))==0{goto bF
}
v7=Fn37887(m,eh,float64(0.44999999999999996))
a=m.M
np=base.F64_add(base.F64_mul(v7,float64(1.09929682680944)),float64(-0.09929682680944))
bG: *_i32(a,uint32(bX)+uint32(_consts[188]))=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(np,float64(65536)),float64(0.5)))
eL=bX+4
if eL!=0{eg=base.F64_add(eg,float64(1))
bX=eL
goto bE
}
*(*int32)(unsafe.Add(a,_consts[185]))=1
nI= *(*int32)(unsafe.Add(a,_consts[189]))
*(*int32)(unsafe.Add(a,_consts[188]))=nI
goto bA
bC:no=base.F64_div(ef,float64(4.5))
goto bD
bF:np=base.F64_mul(eh,float64(4.5))
goto bG
x: *(*int32)(unsafe.Add(a,_consts[166]))=19024
*(*int32)(unsafe.Add(a,_consts[165]))=19025
*(*int32)(unsafe.Add(a,_consts[164]))=19026
nP= *(*int32)(unsafe.Add(a,_consts[185]))
if nP==0{goto bH
}
bI:nS= *(*int32)(unsafe.Add(a,_consts[161]))
*(*int32)(unsafe.Add(a,_consts[162]))=nS
goto y
bH:ei=float64(0)
bY= -4100
bJ:ej=base.F64_mul(ei,float64(0.0009765625))
if base.F64_gt(ej,float64(0.08124285829863151))==0{goto bK
}
v8=Fn37887(m,base.F64_mul(base.F64_add(ej,float64(0.09929682680944)),float64(0.909672415686275)),float64(2.2222222222222223))
a=m.M
nq=v8
bL: *_i32(a,uint32(bY)+uint32(_consts[186]))=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(nq,float64(65536)),float64(0.5)))
eR=bY+4
if eR!=0{ei=base.F64_add(ei,float64(1))
bY=eR
goto bJ
}
nQ= *(*int32)(unsafe.Add(a,_consts[187]))
*(*int32)(unsafe.Add(a,_consts[186]))=nQ
ek=float64(0)
bZ= -2052
bM:el=base.F64_mul(ek,float64(0.001953125))
if base.F64_gt(el,float64(0.018053968510807))==0{goto bN
}
v9=Fn37887(m,el,float64(0.44999999999999996))
a=m.M
nr=base.F64_add(base.F64_mul(v9,float64(1.09929682680944)),float64(-0.09929682680944))
bO: *_i32(a,uint32(bZ)+uint32(_consts[188]))=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(nr,float64(65536)),float64(0.5)))
eS=bZ+4
if eS!=0{ek=base.F64_add(ek,float64(1))
bZ=eS
goto bM
}
*(*int32)(unsafe.Add(a,_consts[185]))=1
nR= *(*int32)(unsafe.Add(a,_consts[189]))
*(*int32)(unsafe.Add(a,_consts[188]))=nR
goto bI
bK:nq=base.F64_div(ej,float64(4.5))
goto bL
bN:nr=base.F64_mul(el,float64(4.5))
goto bO
z:n5=Fn38022(m,base.I32_wrap_i64(nf))
a=m.M
d=n5
goto A
B:eW=base.I32_wrap_i64(nh)
n6=Fn38022(m,eW)
a=m.M
n7=Fn38022(m,eW)
a=m.M
af=n7
W=n6
goto C
D:n8=Fn38022(m,base.I32_wrap_i64(ni))
a=m.M
ag=n8
goto E
F:eY=base.I32_wrap_i64(nk)
n9=Fn38022(m,eY)
a=m.M
oa=Fn38022(m,eY)
a=m.M
v=n9
az=oa
goto G
H:ob=Fn38022(m,base.I32_wrap_i64(nl))
a=m.M
aA=ob
goto I
J:eZ=1
if j<=eZ{goto bP
}
e0=j
bQ:cm=e0
N=j<<1
cn=j<<2
goto ac
bP:e0=eZ
goto bQ
K:ah=a6
goto L
N:fa=e9
goto O
Q:ff=1
bc=d+k<<(uint(ff)%32)
bd=2
oi=int32(*_u16(a,uint32(bc-bd)))
*_u16(a,uint32(bc))=uint16(oi)
fg=bc+fc<<(uint(ff)%32)
oj=int32(*_u16(a,uint32(fg-bd)))
*_u16(a,uint32(fg))=uint16(oj)
fh=bc+ca<<(uint(bd)%32)
ok=int32(*_u16(a,uint32(fh-bd)))
*_u16(a,uint32(fh))=uint16(ok)
goto R
S:fi=1
if k<=fi{goto bR
}
fj=k
bS:fk=1
cb=k+fk
fl=cb& -2
aE=E
aF=0
fm=fj
bT:ol=int32(*_u8(a,uint32(a8+l4+aF)))
be=2
om=ol<<(uint(be)%32)
*_u16(a,uint32(aE))=uint16(om)
on=int32(*_u8(a,uint32(a7+l4+aF)))
oo=on<<(uint(be)%32)
*_u16(a,uint32(aE+cb<<(uint(fk)%32)&-4))=uint16(oo)
op=int32(*_u8(a,uint32(a9+l4+aF)))
oq=op<<(uint(be)%32)
*_u16(a,uint32(aE+fl<<2))=uint16(oq)
fn=fm-1
if fn!=0{aE=aE+be
aF=aF+4
fm=fn
goto bT
}
if k&1!=0{goto bU
}
bV:goto j
bR:fj=fi
goto bS
bU:fo=1
bf=E+k<<(uint(fo)%32)
bg=2
or=int32(*_u16(a,uint32(bf-bg)))
*_u16(a,uint32(bf))=uint16(or)
fp=bf+fl<<(uint(fo)%32)
os=int32(*_u16(a,uint32(fp-bg)))
*_u16(a,uint32(fp))=uint16(os)
fq=bf+cb<<(uint(bg)%32)
ot=int32(*_u16(a,uint32(fq-bg)))
*_u16(a,uint32(fq))=uint16(ot)
goto bV
X:fA=fz
goto Y
aa:base.MemoryCopy(m,b4,ba,e5)
goto ab
ae:fX=ay
goto af
ah:f8=1023
goto ai
aj:f9=f8
goto ak
al:gd=1023
goto am
an:ge=gd
goto ao
ap:gi=1023
goto aq
ar:gj=gi
goto as
at:gl=1023
goto au
av:gm=gl
goto aw
az:gu=gt
goto aA
aC:gM=gL
goto aD
aE:gO=gN
goto aF
aI:gR=int32(uint32(base.I32_extend16_s(cW)^-1)>>15)
goto aJ
aK:gT=3
goto aL
aM:gX=gW
goto aN
aO:gY=bm
goto aP
aS:g6=int32(uint32(base.I32_extend16_s(c4)^-1)>>15)
goto aT
aU:g7=int32(uint32(base.I32_extend16_s(c3)^-1)>>15)
goto aV
aW:qh= *_i32(a,uint32(l7)+92)
if qh==0{goto bW
}
bX:if U|1==0{goto aX
}
aZ=0
goto d
bW: *_i32(a,uint32(l7)+92)=1
goto bX
bb:v5=base.I64_div_u_s(int64(2147418112),bS)
nn=base.I64_extend_i32_u(c5)
if 4294967295<uint64(bS*nn){g=hc
goto m
}
if uint64(v5)<uint64(nn){g=hc
goto m
}
goto bc
bd:ab=8
b=0
goto bi
be:hj=256
goto bf
bg:hk=0
goto bh
bj: *(*int32)(unsafe.Add(a,_consts[190]))=18952
*(*int32)(unsafe.Add(a,_consts[191]))=18953
*(*int32)(unsafe.Add(a,_consts[192]))=18954
*(*int32)(unsafe.Add(a,_consts[193]))=18955
*(*int32)(unsafe.Add(a,_consts[194]))=18956
*(*int32)(unsafe.Add(a,_consts[180]))=hl
goto bk
bl:qq= *(*int32)(unsafe.Add(a,_consts[195]))
if qq==0{goto bY
}
bZ: *(*int32)(unsafe.Add(a,_consts[181]))=hm
goto bm
bY:bo=28238976
c6=1
em=float64(0)
b0:ns=float64(0.00392156862745098)
nt=float64(0.8)
wa=Fn37887(m,base.F64_mul(em,ns),nt)
a=m.M
nu=float64(4095)
nv=float64(0.5)
qr=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(wa,nu),nv))
*_u16(a,uint32(bo))=uint16(qr)
hn=2
wb=Fn37887(m,base.F64_mul(base.F64_convert_i32_u(c6),ns),nt)
a=m.M
qs=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(wb,nu),nv))
*_u16(a,uint32(bo+hn))=uint16(qs)
ho=c6+hn
if ho!=257{bo=bo+4
c6=ho
em=base.F64_add(em,float64(2))
goto b0
}
aM=28239488
bp=2
en=float64(0)
b1:eo=float64(0.03125763125763126)
ep=float64(1.25)
wc=Fn37887(m,base.F64_mul(en,eo),ep)
a=m.M
eq=float64(255)
er=float64(0.5)
*_i32(a,uint32(aM))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(wc,eq),er))
wd=Fn37887(m,base.F64_mul(base.F64_convert_i32_u(bp),eo),ep)
a=m.M
*_i32(a,uint32(aM+8))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(wd,eq),er))
we=Fn37887(m,base.F64_mul(base.F64_convert_i32_u(bp-1),eo),ep)
a=m.M
*_i32(a,uint32(aM+4))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(we,eq),er))
hp=bp+3
if hp!=35{aM=aM+12
bp=hp
en=base.F64_add(en,float64(3))
goto b1
}
*(*int32)(unsafe.Add(a,_consts[195]))=1
goto bZ
bn:bq=l4<<1
if U!=0{goto b2
}
hr=bq
b3:u=l0
l=l1
n=l2
an=l3
hs=G
br=hg
bs=he
bt=hf
bu=hd
b4:if 0<e{goto b5
}
b6:qI= *_i32(a,uint32(l7)+28)
if U==0{goto b7
}
hX=bu
b8:hY=0
hZ=e>>1
if hZ<=hY{goto b9
}
bv=4
c9=l4+bv
aP=g
o=0
h0=hZ
ca:qO=int32(*_u8(a,uint32(o+(u+c9))))
s=1
qP=int32(*_u16(a,uint32(qO<<(uint(s)%32))+uint32(_consts[182])))
qQ=int32(*_u8(a,uint32(o+(u+l4))))
qR=int32(*_u16(a,uint32(qQ<<(uint(s)%32))+uint32(_consts[182])))
qS=int32(*_u8(a,uint32(o+(u+bv))))
qT=int32(*_u16(a,uint32(qS<<(uint(s)%32))+uint32(_consts[182])))
qU=int32(*_u8(a,uint32(u+o)))
qV=int32(*_u16(a,uint32(qU<<(uint(s)%32))+uint32(_consts[182])))
h1=qP+(qR+(qT+qV))
da=511
h2=h1&da
ao=7
db=4092
h3=int32(uint32(h1)>>(uint(ao)%32))&db
qW= *_i32(a,uint32(h3)+uint32(_consts[183]))
qX= *_i32(a,uint32(h3)+uint32(_consts[184]))
dc=512
dd= -64
qY=int32(uint32(h2*qW+qX*(dc-h2)-dd)>>(uint(ao)%32))
*_u16(a,uint32(aP))=uint16(qY)
qZ=int32(*_u8(a,uint32(o+(l+c9))))
q0=int32(*_u16(a,uint32(qZ<<(uint(s)%32))+uint32(_consts[182])))
q1=int32(*_u8(a,uint32(o+(l+l4))))
q2=int32(*_u16(a,uint32(q1<<(uint(s)%32))+uint32(_consts[182])))
q3=int32(*_u8(a,uint32(o+(l+bv))))
q4=int32(*_u16(a,uint32(q3<<(uint(s)%32))+uint32(_consts[182])))
q5=int32(*_u8(a,uint32(l+o)))
q6=int32(*_u16(a,uint32(q5<<(uint(s)%32))+uint32(_consts[182])))
h4=q0+(q2+(q4+q6))
h5=h4&da
h6=int32(uint32(h4)>>(uint(ao)%32))&db
q7= *_i32(a,uint32(h6)+uint32(_consts[183]))
q8= *_i32(a,uint32(h6)+uint32(_consts[184]))
q9=int32(uint32(h5*q7+q8*(dc-h5)-dd)>>(uint(ao)%32))
*_u16(a,uint32(aP+2))=uint16(q9)
ra=int32(*_u8(a,uint32(o+(n+c9))))
rb=int32(*_u16(a,uint32(ra<<(uint(s)%32))+uint32(_consts[182])))
rc=int32(*_u8(a,uint32(o+(n+l4))))
rd=int32(*_u16(a,uint32(rc<<(uint(s)%32))+uint32(_consts[182])))
re=int32(*_u8(a,uint32(o+(n+bv))))
rf=int32(*_u16(a,uint32(re<<(uint(s)%32))+uint32(_consts[182])))
rg=int32(*_u8(a,uint32(n+o)))
rh=int32(*_u16(a,uint32(rg<<(uint(s)%32))+uint32(_consts[182])))
h7=rb+(rd+(rf+rh))
h8=h7&da
h9=int32(uint32(h7)>>(uint(ao)%32))&db
ri= *_i32(a,uint32(h9)+uint32(_consts[183]))
rj= *_i32(a,uint32(h9)+uint32(_consts[184]))
rk=int32(uint32(h8*ri+rj*(dc-h8)-dd)>>(uint(ao)%32))
*_u16(a,uint32(aP+4))=uint16(rk)
ia=8
ib=aP+ia
ic=o+ia
id=h0-s
if id!=0{aP=ib
o=ic
h0=id
goto ca
}
bw=ib
bx=ic
cb:if e&1!=0{goto cc
}
cd:dy=hX
ce:if b==0{goto cf
}
if 0<aa{goto cg
}
o:kf=qI<<1+br
kg=an+hr
kh=l+bq
ki=n+bq
kj=u+bq
kk= *_i32(a,uint32(l7)+32)
kl=bs+kk
km=kk+bt
kn=hs+1
if kn!=hq{u=kj
l=kh
n=ki
an=kg
hs=kn
br=kf
bs=kl
bt=km
bu=dy
goto b4
}
J=kj
y=kh
z=ki
aT=kg
ko=kf
dE=kl
dF=km
kp=dy
goto bo
b2:hr=0
goto b3
b5:ht=0
aN=ht
c7=ht
ch:hu=int32(*_u8(a,uint32(n+aN)))
hv=int32(*_u8(a,uint32(l+aN)))
hw=int32(*_u8(a,uint32(u+aN)))
if b!=0{goto ci
}
hF=int32(uint32(hw*16839+hv*33059+hu*6420+1081344)>>16)
cj: *_u8(a,uint32(c7+br))=uint8(hF)
hG=c7+1
if e!=hG{aN=aN+4
c7=hG
goto ch
}
qA= *_i32(a,uint32(l7)+28)
hH=e
aO=l4
c8=br+qA
ck:hI=int32(*_u8(a,uint32(n+aO)))
hJ=int32(*_u8(a,uint32(l+aO)))
hK=int32(*_u8(a,uint32(u+aO)))
if b!=0{goto cl
}
hT=int32(uint32(hK*16839+hJ*33059+hI*6420+1081344)>>16)
cm: *_u8(a,uint32(c8))=uint8(hT)
hU=1
hV=hH-hU
if hV!=0{hH=hV
aO=aO+4
c8=c8+hU
goto ck
}
goto b6
ci:qt= *_i32(a,uint32(b)+228)
qu= *_i32(a,uint32(b))
hx=2
hy=ab+qu<<(uint(hx)%32)
qv= *_i32(a,uint32(hy))
qw= *_i32(a,uint32(b)+4)
qx= *_i32(a,uint32(ab+qw<<(uint(hx)%32)))
hz=qv-qx
*_i32(a,uint32(hy))=hz&2147483647
qy= *_i32(a,uint32(b))
hA=qy+1
if hA!=55{goto cn
}
hB=0
co: *_i32(a,uint32(b))=hB
qz= *_i32(a,uint32(b)+4)
hC=qz+1
if hC!=55{goto cp
}
hD=0
cq: *_i32(a,uint32(b)+4)=hD
hE=16
hF=(hw*16839+hv*33059+hu*6420+qt*(hz<<1>>(uint(hE)%32))>>8+1081344)>>(uint(hE)%32)
goto cj
cn:hB=hA
goto co
cp:hD=hC
goto cq
cl:qB= *_i32(a,uint32(b)+228)
qC= *_i32(a,uint32(b))
hL=2
hM=ab+qC<<(uint(hL)%32)
qD= *_i32(a,uint32(hM))
qE= *_i32(a,uint32(b)+4)
qF= *_i32(a,uint32(ab+qE<<(uint(hL)%32)))
hN=qD-qF
*_i32(a,uint32(hM))=hN&2147483647
qG= *_i32(a,uint32(b))
hO=qG+1
if hO!=55{goto cr
}
hP=0
cs: *_i32(a,uint32(b))=hP
qH= *_i32(a,uint32(b)+4)
hQ=qH+1
if hQ!=55{goto ct
}
hR=0
cu: *_i32(a,uint32(b)+4)=hR
hS=16
hT=(hK*16839+hJ*33059+hI*6420+qB*(hN<<1>>(uint(hS)%32))>>8+1081344)>>(uint(hS)%32)
goto cm
cr:hP=hO
goto cs
ct:hR=hQ
goto cu
cv:dk=0
ir=e>>1
if ir<=dk{goto cw
}
is=u+l4
it=n+l4
iu=l+l4
h=dk
iv=ir
cx:dl=u+h
rG=int32(*_u8(a,uint32(dl)))
iw=int32(*_u16(a,uint32(rG<<1)+uint32(_consts[182])))
ix=h+(an+l4)
by=int32(*_u8(a,uint32(ix)))
iy=an+h
bz=int32(*_u8(a,uint32(iy)))
iz=4
bA=int32(*_u8(a,uint32(iy+iz)))
bB=int32(*_u8(a,uint32(ix+iz)))
bC=by+bz+bA+bB
if bC!=0{goto cy
}
iA=0
cz:if iA==0{goto cA
}
dm= *_i32(a,uint32(bC<<2)+uint32(_consts[196]))
iS=l+h
aq=4
r7=int32(*_u8(a,uint32(iS+aq)))
x=1
r8=int32(*_u16(a,uint32(r7<<(uint(x)%32))+uint32(_consts[182])))
r9=int32(*_u8(a,uint32(iS)))
sa=int32(*_u16(a,uint32(r9<<(uint(x)%32))+uint32(_consts[182])))
iT=h+iu
sb=int32(*_u8(a,uint32(iT)))
sc=int32(*_u16(a,uint32(sb<<(uint(x)%32))+uint32(_consts[182])))
sd=int32(*_u8(a,uint32(iT+aq)))
se=int32(*_u16(a,uint32(sd<<(uint(x)%32))+uint32(_consts[182])))
iU=dm*(r8*bA+sa*bz+sc*by+se*bB)
dn=17
iV=511
iW=int32(uint32(iU)>>(uint(dn)%32))&iV
iX=24
iY=252
iZ=int32(uint32(iU)>>(uint(iX)%32))&iY
sf= *_i32(a,uint32(iZ)+uint32(_consts[183]))
sg= *_i32(a,uint32(iZ)+uint32(_consts[184]))
i0=512
i1= -64
sh=int32(*_u8(a,uint32(dl+aq)))
si=int32(*_u16(a,uint32(sh<<(uint(x)%32))+uint32(_consts[182])))
i2=h+is
sj=int32(*_u8(a,uint32(i2)))
sk=int32(*_u16(a,uint32(sj<<(uint(x)%32))+uint32(_consts[182])))
sl=int32(*_u8(a,uint32(i2+aq)))
sm=int32(*_u16(a,uint32(sl<<(uint(x)%32))+uint32(_consts[182])))
i3=(si*bA+iw*bz+sk*by+sm*bB)*dm
i4=int32(uint32(i3)>>(uint(dn)%32))&iV
i5=int32(uint32(i3)>>(uint(iX)%32))&iY
sn= *_i32(a,uint32(i5)+uint32(_consts[183]))
so= *_i32(a,uint32(i5)+uint32(_consts[184]))
i6=n+h
sp=int32(*_u8(a,uint32(i6+aq)))
sq=int32(*_u16(a,uint32(sp<<(uint(x)%32))+uint32(_consts[182])))
sr=int32(*_u8(a,uint32(i6)))
ss=int32(*_u16(a,uint32(sr<<(uint(x)%32))+uint32(_consts[182])))
i7=h+it
st=int32(*_u8(a,uint32(i7)))
su=int32(*_u16(a,uint32(st<<(uint(x)%32))+uint32(_consts[182])))
sv=int32(*_u8(a,uint32(i7+aq)))
sw=int32(*_u16(a,uint32(sv<<(uint(x)%32))+uint32(_consts[182])))
i8=(sq*bA+ss*bz+su*by+sw*bB)*dm
i9=int32(uint32(i8)>>(uint(dn)%32))
ja=int32(uint32(i8)>>26)
jb=i4*sn+so*(i0-i4)-i1
jc=iW*sf+sg*(i0-iW)-i1
cB:bD=g+h
*_u16(a,uint32(bD+6))=uint16(bC)
jd=2
do=7
sx=int32(uint32(jc)>>(uint(do)%32))
*_u16(a,uint32(bD+jd))=uint16(sx)
sy=int32(uint32(jb)>>(uint(do)%32))
*_u16(a,uint32(bD))=uint16(sy)
je=i9&511
jf=ja<<(uint(jd)%32)
sz= *_i32(a,uint32(jf)+uint32(_consts[183]))
sA= *_i32(a,uint32(jf)+uint32(_consts[184]))
sB=int32(uint32(je*sz+sA*(512-je)- -64)>>(uint(do)%32))
*_u16(a,uint32(bD+4))=uint16(sB)
dp=h+8
jg=iv-1
if jg!=0{h=dp
iv=jg
goto cx
}
aQ=g+dp
ac=dp
cC:if e&1!=0{goto cD
}
cE:dy=hW
goto ce
b7:qJ= *_i32(a,uint32(l7)+40)
qK= *(*int32)(unsafe.Add(a,_consts[167]))
qL=m.T0[qK].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,an,l4,e,2,bu,qJ)
a=m.M
qM=m.ExcPending
if qM!=0{goto a
}
qN= *_i32(a,uint32(l7)+40)
hW=bu+qN<<1
if qL==0{goto cv
}
hX=hW
goto b8
b9:bw=g
bx=hY
goto cb
cc:ie=u+bx
rl=int32(*_u8(a,uint32(ie+l4)))
I=1
rm=int32(*_u16(a,uint32(rl<<(uint(I)%32))+uint32(_consts[182])))
rn=int32(*_u8(a,uint32(ie)))
ro=int32(*_u16(a,uint32(rn<<(uint(I)%32))+uint32(_consts[182])))
ig=rm+ro
de=510
ih=ig<<(uint(I)%32)&de
df=6
dg=2044
ii=int32(uint32(ig)>>(uint(df)%32))&dg
rp= *_i32(a,uint32(ii)+uint32(_consts[183]))
rq= *_i32(a,uint32(ii)+uint32(_consts[184]))
dh=512
di= -64
dj=7
rr=int32(uint32(ih*rp+rq*(dh-ih)-di)>>(uint(dj)%32))
*_u16(a,uint32(bw))=uint16(rr)
ij=l+bx
rs=int32(*_u8(a,uint32(ij+l4)))
rt=int32(*_u16(a,uint32(rs<<(uint(I)%32))+uint32(_consts[182])))
ru=int32(*_u8(a,uint32(ij)))
rv=int32(*_u16(a,uint32(ru<<(uint(I)%32))+uint32(_consts[182])))
ik=rt+rv
il=ik<<(uint(I)%32)&de
im=int32(uint32(ik)>>(uint(df)%32))&dg
rw= *_i32(a,uint32(im)+uint32(_consts[183]))
rx= *_i32(a,uint32(im)+uint32(_consts[184]))
ry=int32(uint32(il*rw+rx*(dh-il)-di)>>(uint(dj)%32))
*_u16(a,uint32(bw)+2)=uint16(ry)
in=n+bx
rz=int32(*_u8(a,uint32(in+l4)))
rA=int32(*_u16(a,uint32(rz<<(uint(I)%32))+uint32(_consts[182])))
rB=int32(*_u8(a,uint32(in)))
rC=int32(*_u16(a,uint32(rB<<(uint(I)%32))+uint32(_consts[182])))
io=rA+rC
ip=io<<(uint(I)%32)&de
iq=int32(uint32(io)>>(uint(df)%32))&dg
rD= *_i32(a,uint32(iq)+uint32(_consts[183]))
rE= *_i32(a,uint32(iq)+uint32(_consts[184]))
rF=int32(uint32(ip*rD+rE*(dh-ip)-di)>>(uint(dj)%32))
*_u16(a,uint32(bw)+4)=uint16(rF)
goto cd
cw:aQ=g
ac=dk
goto cC
cy:iA=base.B2i32(bC!=1020)
goto cz
cA:iB=l+h
ap=4
rH=int32(*_u8(a,uint32(iB+ap)))
w=1
rI=int32(*_u16(a,uint32(rH<<(uint(w)%32))+uint32(_consts[182])))
rJ=int32(*_u8(a,uint32(iB)))
rK=int32(*_u16(a,uint32(rJ<<(uint(w)%32))+uint32(_consts[182])))
iC=h+iu
rL=int32(*_u8(a,uint32(iC)))
rM=int32(*_u16(a,uint32(rL<<(uint(w)%32))+uint32(_consts[182])))
rN=int32(*_u8(a,uint32(iC+ap)))
rO=int32(*_u16(a,uint32(rN<<(uint(w)%32))+uint32(_consts[182])))
iD=rI+rK+rM+rO
iE=511
iF=iD&iE
iG=7
iH=4092
iI=int32(uint32(iD)>>(uint(iG)%32))&iH
rP= *_i32(a,uint32(iI)+uint32(_consts[183]))
rQ= *_i32(a,uint32(iI)+uint32(_consts[184]))
iJ=512
iK= -64
rR=int32(*_u8(a,uint32(dl+ap)))
rS=int32(*_u16(a,uint32(rR<<(uint(w)%32))+uint32(_consts[182])))
iL=h+is
rT=int32(*_u8(a,uint32(iL)))
rU=int32(*_u16(a,uint32(rT<<(uint(w)%32))+uint32(_consts[182])))
rV=int32(*_u8(a,uint32(iL+ap)))
rW=int32(*_u16(a,uint32(rV<<(uint(w)%32))+uint32(_consts[182])))
iM=rS+iw+rU+rW
iN=iM&iE
iO=int32(uint32(iM)>>(uint(iG)%32))&iH
rX= *_i32(a,uint32(iO)+uint32(_consts[183]))
rY= *_i32(a,uint32(iO)+uint32(_consts[184]))
iP=n+h
rZ=int32(*_u8(a,uint32(iP+ap)))
r0=int32(*_u16(a,uint32(rZ<<(uint(w)%32))+uint32(_consts[182])))
r1=int32(*_u8(a,uint32(iP)))
r2=int32(*_u16(a,uint32(r1<<(uint(w)%32))+uint32(_consts[182])))
iQ=h+it
r3=int32(*_u8(a,uint32(iQ)))
r4=int32(*_u16(a,uint32(r3<<(uint(w)%32))+uint32(_consts[182])))
r5=int32(*_u8(a,uint32(iQ+ap)))
r6=int32(*_u16(a,uint32(r5<<(uint(w)%32))+uint32(_consts[182])))
iR=r0+r2+r4+r6
i9=iR
ja=int32(uint32(iR)>>9)
jb=iN*rX+rY*(iJ-iN)-iK
jc=iF*rP+rQ*(iJ-iF)-iK
goto cB
cD:jh=an+ac
bE=int32(*_u8(a,uint32(jh+l4)))
bF=int32(*_u8(a,uint32(jh)))
dq=bE+bF
ji=1
jj=dq<<(uint(ji)%32)
dr=u+ac
sC=int32(*_u8(a,uint32(dr)))
jk=int32(*_u16(a,uint32(sC<<(uint(ji)%32))+uint32(_consts[182])))
if dq!=0{goto cF
}
jl=0
cG:if jl==0{goto cH
}
sR=int32(*_u8(a,uint32(l4+dr)))
aR=1
sS=int32(*_u16(a,uint32(sR<<(uint(aR)%32))+uint32(_consts[182])))
dt= *_i32(a,uint32(jj<<2)+uint32(_consts[196]))
jz=(sS*bE+jk*bF)*dt
du=16
dv=511
jA=int32(uint32(jz)>>(uint(du)%32))&dv
jB=23
jC=252
jD=int32(uint32(jz)>>(uint(jB)%32))&jC
sT= *_i32(a,uint32(jD)+uint32(_consts[183]))
sU= *_i32(a,uint32(jD)+uint32(_consts[184]))
jE=512
jF= -64
jG=l+ac
sV=int32(*_u8(a,uint32(jG+l4)))
sW=int32(*_u16(a,uint32(sV<<(uint(aR)%32))+uint32(_consts[182])))
sX=int32(*_u8(a,uint32(jG)))
sY=int32(*_u16(a,uint32(sX<<(uint(aR)%32))+uint32(_consts[182])))
jH=(sW*bE+sY*bF)*dt
jI=int32(uint32(jH)>>(uint(du)%32))&dv
jJ=int32(uint32(jH)>>(uint(jB)%32))&jC
sZ= *_i32(a,uint32(jJ)+uint32(_consts[183]))
s0= *_i32(a,uint32(jJ)+uint32(_consts[184]))
jK=n+ac
s1=int32(*_u8(a,uint32(jK+l4)))
s2=int32(*_u16(a,uint32(s1<<(uint(aR)%32))+uint32(_consts[182])))
s3=int32(*_u8(a,uint32(jK)))
s4=int32(*_u16(a,uint32(s3<<(uint(aR)%32))+uint32(_consts[182])))
jL=(s2*bE+s4*bF)*dt
jM=jI*sZ+s0*(jE-jI)-jF
dw=int32(uint32(jL)>>(uint(du)%32))&dv
jN=jA*sT+sU*(jE-jA)-jF
jO=int32(uint32(jL)>>25)&63
cI: *_u16(a,uint32(aQ)+6)=uint16(jj)
dx=7
s5=int32(uint32(jM)>>(uint(dx)%32))
*_u16(a,uint32(aQ)+2)=uint16(s5)
s6=int32(uint32(jN)>>(uint(dx)%32))
*_u16(a,uint32(aQ))=uint16(s6)
jP=jO<<2
s7= *_i32(a,uint32(jP)+uint32(_consts[183]))
s8= *_i32(a,uint32(jP)+uint32(_consts[184]))
s9=int32(uint32(dw*s7+s8*(512-dw)- -64)>>(uint(dx)%32))
*_u16(a,uint32(aQ)+4)=uint16(s9)
goto cE
cF:jl=base.B2i32(dq!=510)
goto cG
cH:jm=l+ac
sD=int32(*_u8(a,uint32(jm+l4)))
R=1
sE=int32(*_u16(a,uint32(sD<<(uint(R)%32))+uint32(_consts[182])))
sF=int32(*_u8(a,uint32(jm)))
sG=int32(*_u16(a,uint32(sF<<(uint(R)%32))+uint32(_consts[182])))
jn=sE+sG
ds=510
jo=jn<<(uint(R)%32)&ds
jp=6
jq=2044
jr=int32(uint32(jn)>>(uint(jp)%32))&jq
sH= *_i32(a,uint32(jr)+uint32(_consts[183]))
sI= *_i32(a,uint32(jr)+uint32(_consts[184]))
js=512
jt= -64
sJ=int32(*_u8(a,uint32(l4+dr)))
sK=int32(*_u16(a,uint32(sJ<<(uint(R)%32))+uint32(_consts[182])))
ju=sK+jk
jv=ju<<(uint(R)%32)&ds
jw=int32(uint32(ju)>>(uint(jp)%32))&jq
sL= *_i32(a,uint32(jw)+uint32(_consts[183]))
sM= *_i32(a,uint32(jw)+uint32(_consts[184]))
jx=n+ac
sN=int32(*_u8(a,uint32(jx+l4)))
sO=int32(*_u16(a,uint32(sN<<(uint(R)%32))+uint32(_consts[182])))
sP=int32(*_u8(a,uint32(jx)))
sQ=int32(*_u16(a,uint32(sP<<(uint(R)%32))+uint32(_consts[182])))
jy=sO+sQ
jM=jo*sH+sI*(js-jo)-jt
dw=jy<<(uint(R)%32)&ds
jN=jv*sL+sM*(js-jv)-jt
jO=int32(uint32(jy)>>8)
goto cI
cf:ta= *(*int32)(unsafe.Add(a,_consts[194]))
m.T0[ta].(func(*base.Module,int32,int32,int32,int32))(m,g,bt,bs,aa)
a=m.M
tb=m.ExcPending
if tb!=0{goto a
}
goto o
cg:bG=b+8
aS=g
dz=bt
dA=bs
jQ=aa
cJ:tc= *_i32(a,uint32(b)+228)
td= *_i32(a,uint32(b))
jR=2
jS=bG+td<<(uint(jR)%32)
te= *_i32(a,uint32(jS))
tf= *_i32(a,uint32(b)+4)
tg= *_i32(a,uint32(bG+tf<<(uint(jR)%32)))
jT=te-tg
*_i32(a,uint32(jS))=jT&2147483647
th= *_i32(a,uint32(b)+4)
jU=th+1
if jU!=55{goto cK
}
jV=0
cL: *_i32(a,uint32(b)+4)=jV
ti= *_i32(a,uint32(b))
jW=ti+1
if jW!=55{goto cM
}
jX=0
cN: *_i32(a,uint32(b))=jX
jY=int32(*_u16(a,uint32(aS)))
jZ=int32(*_u16(a,uint32(aS+2)))
j0=int32(*_u16(a,uint32(aS+4)))
j1=(jY*-9719+jZ*-19081+j0*28800+tc*(jT<<1>>14)>>8+33685504)>>18
j2=0
if j2<j1{goto cO
}
dB=j2
cP:if 255<=dB{goto cQ
}
j3=dB
cR: *_u8(a,uint32(dz))=uint8(j3)
tj= *_i32(a,uint32(b)+228)
tk= *_i32(a,uint32(b))
j4=2
j5=bG+tk<<(uint(j4)%32)
tl= *_i32(a,uint32(j5))
tm= *_i32(a,uint32(b)+4)
tn= *_i32(a,uint32(bG+tm<<(uint(j4)%32)))
j6=tl-tn
*_i32(a,uint32(j5))=j6&2147483647
to= *_i32(a,uint32(b))
j7=to+1
if j7!=55{goto cS
}
j8=0
cT: *_i32(a,uint32(b))=j8
tp= *_i32(a,uint32(b)+4)
j9=tp+1
if j9!=55{goto cU
}
ka=0
cV: *_i32(a,uint32(b)+4)=ka
kb=(jY*28800+jZ*-24116+j0*-4684+tj*(j6<<1>>14)>>8+33685504)>>18
kc=0
if kc<kb{goto cW
}
dC=kc
cX:if 255<=dC{goto cY
}
kd=dC
cZ: *_u8(a,uint32(dA))=uint8(kd)
dD=1
ke=jQ-dD
if ke!=0{aS=aS+8
dz=dz+dD
dA=dA+dD
jQ=ke
goto cJ
}
goto o
cK:jV=jU
goto cL
cM:jX=jW
goto cN
cO:dB=j1
goto cP
cQ:j3=255
goto cR
cS:j8=j7
goto cT
cU:ka=j9
goto cV
cW:dC=kb
goto cX
cY:kd=255
goto cZ
bp:aU=0
kq=e
dG=ko
c0:kr=int32(*_u8(a,uint32(z+aU)))
ks=int32(*_u8(a,uint32(y+aU)))
kt=int32(*_u8(a,uint32(J+aU)))
if b!=0{goto c1
}
kC=int32(uint32(kt*16839+ks*33059+kr*6420+1081344)>>16)
c2: *_u8(a,uint32(dG))=uint8(kC)
kD=1
kE=kq-kD
if kE!=0{aU=aU+4
kq=kE
dG=dG+kD
goto c0
}
goto bq
c1:tq= *_i32(a,uint32(b)+228)
tr= *_i32(a,uint32(b))
ku=2
kv=ab+tr<<(uint(ku)%32)
ts= *_i32(a,uint32(kv))
tt= *_i32(a,uint32(b)+4)
tu= *_i32(a,uint32(ab+tt<<(uint(ku)%32)))
kw=ts-tu
*_i32(a,uint32(kv))=kw&2147483647
tv= *_i32(a,uint32(b))
kx=tv+1
if kx!=55{goto c3
}
ky=0
c4: *_i32(a,uint32(b))=ky
tw= *_i32(a,uint32(b)+4)
kz=tw+1
if kz!=55{goto c5
}
kA=0
c6: *_i32(a,uint32(b)+4)=kA
kB=16
kC=(kt*16839+ks*33059+kr*6420+tq*(kw<<1>>(uint(kB)%32))>>8+1081344)>>(uint(kB)%32)
goto c2
c3:ky=kx
goto c4
c5:kA=kz
goto c6
c7:p=0
la=e>>1
if la<=p{goto c8
}
lb=J+p
lc=z+p
ld=y+p
i=p
le=la
c9:dS=J+i
uj=int32(*_u8(a,uint32(dS)))
lf=int32(*_u16(a,uint32(uj<<1)+uint32(_consts[182])))
lg=i+(aT+p)
bJ=int32(*_u8(a,uint32(lg)))
lh=aT+i
bK=int32(*_u8(a,uint32(lh)))
li=4
bL=int32(*_u8(a,uint32(lh+li)))
bM=int32(*_u8(a,uint32(lg+li)))
bN=bJ+bK+bL+bM
if bN!=0{goto da
}
lj=0
db:if lj==0{goto dc
}
dT= *_i32(a,uint32(bN<<2)+uint32(_consts[196]))
lB=y+i
at=4
uK=int32(*_u8(a,uint32(lB+at)))
C=1
uL=int32(*_u16(a,uint32(uK<<(uint(C)%32))+uint32(_consts[182])))
uM=int32(*_u8(a,uint32(lB)))
uN=int32(*_u16(a,uint32(uM<<(uint(C)%32))+uint32(_consts[182])))
lC=i+ld
uO=int32(*_u8(a,uint32(lC)))
uP=int32(*_u16(a,uint32(uO<<(uint(C)%32))+uint32(_consts[182])))
uQ=int32(*_u8(a,uint32(lC+at)))
uR=int32(*_u16(a,uint32(uQ<<(uint(C)%32))+uint32(_consts[182])))
lD=dT*(uL*bL+uN*bK+uP*bJ+uR*bM)
dU=17
lE=511
lF=int32(uint32(lD)>>(uint(dU)%32))&lE
lG=24
lH=252
lI=int32(uint32(lD)>>(uint(lG)%32))&lH
uS= *_i32(a,uint32(lI)+uint32(_consts[183]))
uT= *_i32(a,uint32(lI)+uint32(_consts[184]))
lJ=512
lK= -64
uU=int32(*_u8(a,uint32(dS+at)))
uV=int32(*_u16(a,uint32(uU<<(uint(C)%32))+uint32(_consts[182])))
lL=i+lb
uW=int32(*_u8(a,uint32(lL)))
uX=int32(*_u16(a,uint32(uW<<(uint(C)%32))+uint32(_consts[182])))
uY=int32(*_u8(a,uint32(lL+at)))
uZ=int32(*_u16(a,uint32(uY<<(uint(C)%32))+uint32(_consts[182])))
lM=(uV*bL+lf*bK+uX*bJ+uZ*bM)*dT
lN=int32(uint32(lM)>>(uint(dU)%32))&lE
lO=int32(uint32(lM)>>(uint(lG)%32))&lH
u0= *_i32(a,uint32(lO)+uint32(_consts[183]))
u1= *_i32(a,uint32(lO)+uint32(_consts[184]))
lP=z+i
u2=int32(*_u8(a,uint32(lP+at)))
u3=int32(*_u16(a,uint32(u2<<(uint(C)%32))+uint32(_consts[182])))
u4=int32(*_u8(a,uint32(lP)))
u5=int32(*_u16(a,uint32(u4<<(uint(C)%32))+uint32(_consts[182])))
lQ=i+lc
u6=int32(*_u8(a,uint32(lQ)))
u7=int32(*_u16(a,uint32(u6<<(uint(C)%32))+uint32(_consts[182])))
u8=int32(*_u8(a,uint32(lQ+at)))
u9=int32(*_u16(a,uint32(u8<<(uint(C)%32))+uint32(_consts[182])))
lR=(u3*bL+u5*bK+u7*bJ+u9*bM)*dT
lS=int32(uint32(lR)>>(uint(dU)%32))
lT=int32(uint32(lR)>>26)
lU=lN*u0+u1*(lJ-lN)-lK
lV=lF*uS+uT*(lJ-lF)-lK
dd:bO=g+i
*_u16(a,uint32(bO+6))=uint16(bN)
lW=2
dV=7
va=int32(uint32(lV)>>(uint(dV)%32))
*_u16(a,uint32(bO+lW))=uint16(va)
vb=int32(uint32(lU)>>(uint(dV)%32))
*_u16(a,uint32(bO))=uint16(vb)
lX=lS&511
lY=lT<<(uint(lW)%32)
vc= *_i32(a,uint32(lY)+uint32(_consts[183]))
vd= *_i32(a,uint32(lY)+uint32(_consts[184]))
ve=int32(uint32(lX*vc+vd*(512-lX)- -64)>>(uint(dV)%32))
*_u16(a,uint32(bO+4))=uint16(ve)
dW=i+8
lZ=le-1
if lZ!=0{i=dW
le=lZ
goto c9
}
aW=g+dW
ad=dW
de:if e&1!=0{goto df
}
dg:goto n
br:kF=0
tx= *(*int32)(unsafe.Add(a,_consts[167]))
ty=m.T0[tx].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aT,kF,e,1,kp,kF)
a=m.M
tz=m.ExcPending
if tz!=0{goto a
}
if ty==0{goto c7
}
goto bs
bt:bH=g
bI=S
goto bv
bw:kY=J+bI
tY=int32(*_u8(a,uint32(kY+S)))
K=1
tZ=int32(*_u16(a,uint32(tY<<(uint(K)%32))+uint32(_consts[182])))
t0=int32(*_u8(a,uint32(kY)))
t1=int32(*_u16(a,uint32(t0<<(uint(K)%32))+uint32(_consts[182])))
kZ=tZ+t1
dM=510
k0=kZ<<(uint(K)%32)&dM
dN=6
dO=2044
k1=int32(uint32(kZ)>>(uint(dN)%32))&dO
t2= *_i32(a,uint32(k1)+uint32(_consts[183]))
t3= *_i32(a,uint32(k1)+uint32(_consts[184]))
dP=512
dQ= -64
dR=7
t4=int32(uint32(k0*t2+t3*(dP-k0)-dQ)>>(uint(dR)%32))
*_u16(a,uint32(bH))=uint16(t4)
k2=y+bI
t5=int32(*_u8(a,uint32(k2+S)))
t6=int32(*_u16(a,uint32(t5<<(uint(K)%32))+uint32(_consts[182])))
t7=int32(*_u8(a,uint32(k2)))
t8=int32(*_u16(a,uint32(t7<<(uint(K)%32))+uint32(_consts[182])))
k3=t6+t8
k4=k3<<(uint(K)%32)&dM
k5=int32(uint32(k3)>>(uint(dN)%32))&dO
t9= *_i32(a,uint32(k5)+uint32(_consts[183]))
ua= *_i32(a,uint32(k5)+uint32(_consts[184]))
ub=int32(uint32(k4*t9+ua*(dP-k4)-dQ)>>(uint(dR)%32))
*_u16(a,uint32(bH)+2)=uint16(ub)
k6=z+bI
uc=int32(*_u8(a,uint32(k6+S)))
ud=int32(*_u16(a,uint32(uc<<(uint(K)%32))+uint32(_consts[182])))
ue=int32(*_u8(a,uint32(k6)))
uf=int32(*_u16(a,uint32(ue<<(uint(K)%32))+uint32(_consts[182])))
k7=ud+uf
k8=k7<<(uint(K)%32)&dM
k9=int32(uint32(k7)>>(uint(dN)%32))&dO
ug= *_i32(a,uint32(k9)+uint32(_consts[183]))
uh= *_i32(a,uint32(k9)+uint32(_consts[184]))
ui=int32(uint32(k8*ug+uh*(dP-k8)-dQ)>>(uint(dR)%32))
*_u16(a,uint32(bH)+4)=uint16(ui)
goto n
c8:aW=g
ad=p
goto de
da:lj=base.B2i32(bN!=1020)
goto db
dc:lk=y+i
as=4
uk=int32(*_u8(a,uint32(lk+as)))
B=1
ul=int32(*_u16(a,uint32(uk<<(uint(B)%32))+uint32(_consts[182])))
um=int32(*_u8(a,uint32(lk)))
un=int32(*_u16(a,uint32(um<<(uint(B)%32))+uint32(_consts[182])))
ll=i+ld
uo=int32(*_u8(a,uint32(ll)))
up=int32(*_u16(a,uint32(uo<<(uint(B)%32))+uint32(_consts[182])))
uq=int32(*_u8(a,uint32(ll+as)))
ur=int32(*_u16(a,uint32(uq<<(uint(B)%32))+uint32(_consts[182])))
lm=ul+un+up+ur
ln=511
lo=lm&ln
lp=7
lq=4092
lr=int32(uint32(lm)>>(uint(lp)%32))&lq
us= *_i32(a,uint32(lr)+uint32(_consts[183]))
ut= *_i32(a,uint32(lr)+uint32(_consts[184]))
ls=512
lt= -64
uu=int32(*_u8(a,uint32(dS+as)))
uv=int32(*_u16(a,uint32(uu<<(uint(B)%32))+uint32(_consts[182])))
lu=i+lb
uw=int32(*_u8(a,uint32(lu)))
ux=int32(*_u16(a,uint32(uw<<(uint(B)%32))+uint32(_consts[182])))
uy=int32(*_u8(a,uint32(lu+as)))
uz=int32(*_u16(a,uint32(uy<<(uint(B)%32))+uint32(_consts[182])))
lv=uv+lf+ux+uz
lw=lv&ln
lx=int32(uint32(lv)>>(uint(lp)%32))&lq
uA= *_i32(a,uint32(lx)+uint32(_consts[183]))
uB= *_i32(a,uint32(lx)+uint32(_consts[184]))
ly=z+i
uC=int32(*_u8(a,uint32(ly+as)))
uD=int32(*_u16(a,uint32(uC<<(uint(B)%32))+uint32(_consts[182])))
uE=int32(*_u8(a,uint32(ly)))
uF=int32(*_u16(a,uint32(uE<<(uint(B)%32))+uint32(_consts[182])))
lz=i+lc
uG=int32(*_u8(a,uint32(lz)))
uH=int32(*_u16(a,uint32(uG<<(uint(B)%32))+uint32(_consts[182])))
uI=int32(*_u8(a,uint32(lz+as)))
uJ=int32(*_u16(a,uint32(uI<<(uint(B)%32))+uint32(_consts[182])))
lA=uD+uF+uH+uJ
lS=lA
lT=int32(uint32(lA)>>9)
lU=lw*uA+uB*(ls-lw)-lt
lV=lo*us+ut*(ls-lo)-lt
goto dd
df:l8=aT+ad
bP=int32(*_u8(a,uint32(l8+p)))
bQ=int32(*_u8(a,uint32(l8)))
dX=bP+bQ
l9=1
ma=dX<<(uint(l9)%32)
dY=J+ad
vf=int32(*_u8(a,uint32(dY)))
mb=int32(*_u16(a,uint32(vf<<(uint(l9)%32))+uint32(_consts[182])))
if dX!=0{goto dh
}
mc=0
di:if mc==0{goto dj
}
vu=int32(*_u8(a,uint32(p+dY)))
aX=1
vv=int32(*_u16(a,uint32(vu<<(uint(aX)%32))+uint32(_consts[182])))
d0= *_i32(a,uint32(ma<<2)+uint32(_consts[196]))
mq=(vv*bP+mb*bQ)*d0
d1=16
d2=511
mr=int32(uint32(mq)>>(uint(d1)%32))&d2
ms=23
mt=252
mu=int32(uint32(mq)>>(uint(ms)%32))&mt
vw= *_i32(a,uint32(mu)+uint32(_consts[183]))
vx= *_i32(a,uint32(mu)+uint32(_consts[184]))
mv=512
mw= -64
mx=y+ad
vy=int32(*_u8(a,uint32(mx+p)))
vz=int32(*_u16(a,uint32(vy<<(uint(aX)%32))+uint32(_consts[182])))
vA=int32(*_u8(a,uint32(mx)))
vB=int32(*_u16(a,uint32(vA<<(uint(aX)%32))+uint32(_consts[182])))
my=(vz*bP+vB*bQ)*d0
mz=int32(uint32(my)>>(uint(d1)%32))&d2
mA=int32(uint32(my)>>(uint(ms)%32))&mt
vC= *_i32(a,uint32(mA)+uint32(_consts[183]))
vD= *_i32(a,uint32(mA)+uint32(_consts[184]))
mB=z+ad
vE=int32(*_u8(a,uint32(mB+p)))
vF=int32(*_u16(a,uint32(vE<<(uint(aX)%32))+uint32(_consts[182])))
vG=int32(*_u8(a,uint32(mB)))
vH=int32(*_u16(a,uint32(vG<<(uint(aX)%32))+uint32(_consts[182])))
mC=(vF*bP+vH*bQ)*d0
mD=mz*vC+vD*(mv-mz)-mw
d3=int32(uint32(mC)>>(uint(d1)%32))&d2
mE=mr*vw+vx*(mv-mr)-mw
mF=int32(uint32(mC)>>25)&63
dk: *_u16(a,uint32(aW)+6)=uint16(ma)
d4=7
vI=int32(uint32(mD)>>(uint(d4)%32))
*_u16(a,uint32(aW)+2)=uint16(vI)
vJ=int32(uint32(mE)>>(uint(d4)%32))
*_u16(a,uint32(aW))=uint16(vJ)
mG=mF<<2
vK= *_i32(a,uint32(mG)+uint32(_consts[183]))
vL= *_i32(a,uint32(mG)+uint32(_consts[184]))
vM=int32(uint32(d3*vK+vL*(512-d3)- -64)>>(uint(d4)%32))
*_u16(a,uint32(aW)+4)=uint16(vM)
goto dg
dh:mc=base.B2i32(dX!=510)
goto di
dj:md=y+ad
vg=int32(*_u8(a,uint32(md+p)))
T=1
vh=int32(*_u16(a,uint32(vg<<(uint(T)%32))+uint32(_consts[182])))
vi=int32(*_u8(a,uint32(md)))
vj=int32(*_u16(a,uint32(vi<<(uint(T)%32))+uint32(_consts[182])))
me=vh+vj
dZ=510
mf=me<<(uint(T)%32)&dZ
mg=6
mh=2044
mi=int32(uint32(me)>>(uint(mg)%32))&mh
vk= *_i32(a,uint32(mi)+uint32(_consts[183]))
vl= *_i32(a,uint32(mi)+uint32(_consts[184]))
mj=512
mk= -64
vm=int32(*_u8(a,uint32(p+dY)))
vn=int32(*_u16(a,uint32(vm<<(uint(T)%32))+uint32(_consts[182])))
ml=vn+mb
mm=ml<<(uint(T)%32)&dZ
mn=int32(uint32(ml)>>(uint(mg)%32))&mh
vo= *_i32(a,uint32(mn)+uint32(_consts[183]))
vp= *_i32(a,uint32(mn)+uint32(_consts[184]))
mo=z+ad
vq=int32(*_u8(a,uint32(mo+p)))
vr=int32(*_u16(a,uint32(vq<<(uint(T)%32))+uint32(_consts[182])))
vs=int32(*_u8(a,uint32(mo)))
vt=int32(*_u16(a,uint32(vs<<(uint(T)%32))+uint32(_consts[182])))
mp=vr+vt
mD=mf*vk+vl*(mj-mf)-mk
d3=mp<<(uint(T)%32)&dZ
mE=mm*vo+vp*(mj-mm)-mk
mF=int32(uint32(mp)>>8)
goto dk
bx:vN= *(*int32)(unsafe.Add(a,_consts[194]))
m.T0[vN].(func(*base.Module,int32,int32,int32,int32))(m,g,dF,dE,aa)
a=m.M
vO=m.ExcPending
if vO!=0{goto a
}
goto g
by:bR=b+8
aY=g
d5=dF
d6=dE
mH=aa
dl:vP= *_i32(a,uint32(b)+228)
vQ= *_i32(a,uint32(b))
mI=2
mJ=bR+vQ<<(uint(mI)%32)
vR= *_i32(a,uint32(mJ))
vS= *_i32(a,uint32(b)+4)
vT= *_i32(a,uint32(bR+vS<<(uint(mI)%32)))
mK=vR-vT
*_i32(a,uint32(mJ))=mK&2147483647
vU= *_i32(a,uint32(b)+4)
mL=vU+1
if mL!=55{goto dm
}
mM=0
dn: *_i32(a,uint32(b)+4)=mM
vV= *_i32(a,uint32(b))
mN=vV+1
if mN!=55{goto do
}
mO=0
dp: *_i32(a,uint32(b))=mO
mP=int32(*_u16(a,uint32(aY)))
mQ=int32(*_u16(a,uint32(aY+2)))
mR=int32(*_u16(a,uint32(aY+4)))
mS=(mP*-9719+mQ*-19081+mR*28800+vP*(mK<<1>>14)>>8+33685504)>>18
mT=0
if mT<mS{goto dq
}
d7=mT
dr:if 255<=d7{goto ds
}
mU=d7
dt: *_u8(a,uint32(d5))=uint8(mU)
vW= *_i32(a,uint32(b)+228)
vX= *_i32(a,uint32(b))
mV=2
mW=bR+vX<<(uint(mV)%32)
vY= *_i32(a,uint32(mW))
vZ= *_i32(a,uint32(b)+4)
v0= *_i32(a,uint32(bR+vZ<<(uint(mV)%32)))
mX=vY-v0
*_i32(a,uint32(mW))=mX&2147483647
v1= *_i32(a,uint32(b))
mY=v1+1
if mY!=55{goto du
}
mZ=0
dv: *_i32(a,uint32(b))=mZ
v2= *_i32(a,uint32(b)+4)
m0=v2+1
if m0!=55{goto dw
}
m1=0
dx: *_i32(a,uint32(b)+4)=m1
m2=(mP*28800+mQ*-24116+mR*-4684+vW*(mX<<1>>14)>>8+33685504)>>18
m3=0
if m3<m2{goto dy
}
d8=m3
dz:if 255<=d8{goto dA
}
m4=d8
dB: *_u8(a,uint32(d6))=uint8(m4)
d9=1
m5=mH-d9
if m5!=0{aY=aY+8
d5=d5+d9
d6=d6+d9
mH=m5
goto dl
}
goto g
dm:mM=mL
goto dn
do:mO=mN
goto dp
dq:d7=mS
goto dr
ds:mU=255
goto dt
du:mZ=mY
goto dv
dw:m1=m0
goto dx
dy:d8=m2
goto dz
dA:m4=255
goto dB
a9: *_i32(a,uint32(l7)+92)=1
goto ba
}
func Fn31294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var dP,b,dQ,dR,dS,dT,bc,dU,bd,dV,dW,am,dX,H,an,be int32
var ao,ap,bf,bg,I,aq,ar,bh,dY,as,bi,dZ,d0,bj,d1,d2 int32
var bk,d3,at,bl,x,J,bm,K,bn,bo,d4,bp,d5,bq,d6,d7 int32
var L,au,br,y,bs,d8,N,av,bt,z,bu,d9,aw,ea,eb,bv int32
var ec,bw,ed,ee,O,bx,by,bz,bA,bB,ef,P,bC,bD,bE,bF int32
var bG,Q,eg,R,ax,bH,e,bI,eh,bJ,ei,ej,ay,ek,el,bK int32
var em,az,bL,bM,S,T,en,eo,bN,bO,bP,bQ,ep,eq,A,er int32
var es,et,eu,ev,aA,ew,aB,U,V,ex,aC,aD,bR,aE,bS,bT int32
var ey,ez,eA,eB,eC,eD,bU,bV,eE,eF,bW,bX,B,eG,aF,W int32
var X,eH,aG,aH,bY,aI,bZ,b0,b1,b2,eI,eJ,Y,b3,b4,b5 int32
var b6,b7,eK,eL,b8,eM,eN,aJ,eO,o,b9,ca,eP,cb,cc,eQ int32
var cd,aK,eR,eS,eT,ce,eU,cf,cg,eV,ch,ci,eW,aL,cj,aM int32
var eX,j,aN,eY,k,eZ,e0,ck,Z,aa,cl,cm,cn,f,co,aO int32
var cp,l,d,e1,e2,cq,e3,cr,cs,e4,ct,cu,e5,e6,e7,e8 int32
var cv,cw,cx,e9,n,cy,cz,p,q,fa,fb,fc,cA,fd,fe,ff int32
var cB,fg,fh,fi,cC,fj,C,D,fk,fl,cD,cE,cF,aP,aQ,cG int32
var cH,cI,fm,cJ,fn,cK,fo,fp,cL,fq,cM,i,u,cN,aR,ab int32
var ac,aS,fr,fs,ft,cO,fu,cP,aT,aU,cQ,g,ad,cR,r,ae int32
var fv,aV,fw,E,fx,cS,aW,fy,af,fz,fA,fB,fC,cT,cU,cV int32
var cW,cX,fD,ag,cY,cZ,aX,aY,fE,fF,fG,fH,fI,c0,fJ,c1 int32
var F,G,c2,ah,aZ,c3,ai,a0,c4,a1,c5,fK,fL,c6,c7,c8 int32
var a2,a3,c9,h,v,da,db,dc,aj,fM,s,fN,dd,de,fO,df int32
var fP,dg,fQ,fR,dh,fS,fT,di,dj,dk,dl,dm,fU,dn,do,dp int32
var fV,fW,fX,fY,dq,fZ,dr,ds,dt,a4,a5,du,dv,w,a6,dw int32
var a7,dx,dy,dz,f0,dA,dB,dC,f1,f2,a8,a9,dD,f3,t,f4 int32
var f5,f6,f7,f8,f9,ga,gb,dE,gc,c int32
var gd,dF,ak,dG,dH,dI,dJ,ge,dK,al,dL,dM,dN,dO,gf,ba int64
var bb int64
_,_=ex,eH
dP=m.G0
b=dP-48
m.G0=b
dQ= *_i32(a,uint32(l0)+852)
switch dQ-1{case 0,1:goto p
case 2:goto q
default:c=2
}
a:m.G0=b+48
return c
i:b8=0
if l3&5242880!=0{c=b8
goto a
}
eM=int32(*_u8(a,uint32(l5)+18))
if eM!=7{c=b8
goto a
}
eN= *_i32(a,uint32(l0)+84)
aJ= *_i32(a,uint32(eN))
if b!=0{goto r
}
s:eO=m.G0
o=eO-16
m.G0=o
b9=0
*_i32(a,uint32(o)+12)=b9
if aJ==b9{goto t
}
ca=6
if l5==0{t=ca
goto e
}
if b==0{t=ca
goto e
}
eP=int32(*_u8(a,uint32(l5)+18))
if uint32((eP-1)&255)<=6{goto u
}
*_i32(a,uint32(o)+12)=6
eW= *_i32(a,uint32(b)+12)
aL=eW
v:cj= *_i32(a,uint32(l5)+12)
aM= *_i32(a,uint32(l5)+8)
if aM<0{goto w
}
j=cj
x:aN= *_i32(a,uint32(b)+8)
if aN<0{goto y
}
k=aL
z:eZ=int32(*_u8(a,uint32(l5)+18))
switch eZ-1{case 0:goto A
case 1,4,5:goto B
case 2:goto C
case 3:goto D
case 6:goto E
default:}
c:f3= *_i32(a,uint32(o)+12)
t=f3
e:m.G0=o+16
if t!=0{goto F
}
f5=int32(*_u8(a,uint32(b)+18))
*_u8(a,uint32(l5)+18)=uint8(f5)
f6= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l5)+8)=f6
f7=int32(*_u16(a,uint32(b)+16))
*_u16(a,uint32(l5)+16)=uint16(f7)
f8= *_i32(a,uint32(l0)+84)
f9= *_i32(a,uint32(b)+12)
Fn30754(m,f8,f9)
a=m.M
ga=m.ExcPending
if ga!=0{goto b
}
gb= *_i32(a,uint32(l0)+84)
dE= *_i32(a,uint32(gb)+156)
gc= *_i32(a,uint32(dE)+4)
*_i32(a,uint32(dE)+4)=gc|1
c=t
goto a
q: *_i32(a,uint32(l6))=0
d0= *_i32(a,uint32(l0)+16)
if uint32(d0)<uint32(l2){goto G
}
bj=int32(uint32(l3)>>22)
d1= *_i32(a,uint32(l0)+844)
d2= *_i32(a,uint32(l0)+860)
bk=2
d3= *_i32(a,uint32(d2+l1<<(uint(bk)%32)))
at= *_i32(a,uint32(d1+d3<<(uint(bk)%32))+8)
bl=8
x=int32(uint32((at^base.I32_rotr(at,int32(16)))&-16711936)>>(uint(bl)%32))^base.I32_rotr(at,bl)
J=l2
bm=5
K=0
H:bn= *_i32(a,uint32(l0)+920)
if uint32(bn)<=uint32(x){goto I
}
bo=J<<2
if uint32(bn-x)<uint32(bo+12){goto J
}
d4= *_i32(a,uint32(l0)+916)
bp=Fn30803(m,l4,d4+(bo+(x+4)))
a=m.M
d5=m.ExcPending
if d5!=0{goto b
}
if bp!=0{c=bp
goto a
}
bq=Fn30819(m,l4,8)
a=m.M
d6=m.ExcPending
if d6!=0{goto b
}
if bq!=0{c=bq
goto a
}
d7= *_i32(a,uint32(l4)+36)
L= *_i32(a,uint32(l4)+32)
if uint32(L+3)<uint32(d7){goto K
}
y=0
bs=L
L: *_i32(a,uint32(l4)+32)=bs
d8= *_i32(a,uint32(l4)+36)
N= *_i32(a,uint32(l4)+32)
if uint32(N+3)<uint32(d8){goto M
}
z=0
bu=N
N: *_i32(a,uint32(l4)+32)=bu
Fn30821(m,l4)
a=m.M
d9=m.ExcPending
if d9!=0{goto b
}
if z==y{goto O
}
if uint32(z)<uint32(y){goto P
}
aw=z-y
if uint32(aw)<8{goto Q
}
ea= *_i32(a,uint32(l0)+920)
if uint32(ea-x)<uint32(z){c=3
goto a
}
eb= *_i32(a,uint32(l0)+916)
bv=Fn30803(m,l4,eb+(y+x))
a=m.M
ec=m.ExcPending
if ec!=0{goto b
}
if bv!=0{c=bv
goto a
}
bw=Fn30819(m,l4,aw)
a=m.M
ed=m.ExcPending
if ed!=0{goto b
}
if bw!=0{c=bw
goto a
}
ee= *_i32(a,uint32(l4)+36)
O= *_i32(a,uint32(l4)+32)
if uint32(O+1)<uint32(ee){goto R
}
bz=0
bA=O
S: *_i32(a,uint32(l4)+32)=bA
bB=bz&65535
ef= *_i32(a,uint32(l4)+36)
P= *_i32(a,uint32(l4)+32)
if uint32(P+1)<uint32(ef){goto T
}
bE=0
bF=P
U: *_i32(a,uint32(l4)+32)=bF
bG=bE&65535
Q=7
eg= *_i32(a,uint32(l4)+36)
R= *_i32(a,uint32(l4)+32)
if uint32(R+3)<uint32(eg){goto V
}
e=0
bI=R
W: *_i32(a,uint32(l4)+32)=bI
if e<=1718380911{goto X
}
if e<=1785751327{goto Y
}
if e<=1919378027{goto Z
}
if e==1919378028{goto j
}
if e!=1953064550{A=Q
goto f
}
j:A=2
f:Fn30821(m,l4)
a=m.M
er=m.ExcPending
if er!=0{goto b
}
c=A
goto a
p:dR= *_i32(a,uint32(l0)+920)
if dR==0{goto aa
}
dS= *_i32(a,uint32(l0)+860)
dT= *_i32(a,uint32(dS+l1<<2))
bc= *_i32(a,uint32(l0)+104)
dU= *_i32(a,uint32(l0)+916)
bd=Fn30803(m,bc,dU)
a=m.M
dV=m.ExcPending
if dV!=0{goto b
}
if bd!=0{c=bd
goto a
}
*_i32(a,uint32(b)+4)=bc
dW=0
*_u16(a,uint32(b)+16)=uint16(dW)
*_i32(a,uint32(b)+12)=l6
*_i32(a,uint32(b))=l0
gd= *_i64(a,uint32(l0)+916)
*_i64(a,uint32(b)+20)=gd
am= *_i32(a,uint32(l0)+844)
*_i32(a,uint32(b)+36)=am
dX= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b)+8)=dX+76
H= *_i32(a,uint32(l0)+848)
*_i32(a,uint32(b)+40)=am+H
an=3
be=dT*48
if uint32(H)<uint32(be+55){c=an
goto a
}
ao=be+am
ap= *_i32(a,uint32(ao)+8)
bf=16
bg= -16711936
I=8
aq=int32(uint32((ap^base.I32_rotr(ap,bf))&bg)>>(uint(I)%32))^base.I32_rotr(ap,I)
*_i32(a,uint32(b)+28)=aq
ar= *_i32(a,uint32(ao)+16)
bh=int32(uint32((ar^base.I32_rotr(ar,bf))&bg)>>(uint(I)%32))^base.I32_rotr(ar,I)
*_i32(a,uint32(b)+32)=bh
dY=int32(*_u8(a,uint32(ao)+54))
*_u8(a,uint32(b)+18)=uint8(dY)
if uint32(H)<uint32(aq){c=an
goto a
}
if uint32(int32(uint32(H-aq)>>3))<uint32(bh){c=an
goto a
}
as=0
bi=Fn31295(m,b,l2,as,as,as,int32(uint32(l3)>>22)&1)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto b
}
if bi==0{goto i
}
c=bi
goto a
aa:c=142
goto a
b:return 0
G:c=6
goto a
ab:c=6
goto a
I:c=3
goto a
J:c=3
goto a
K:au= *_i32(a,uint32(L))
br=8
y=int32(uint32((au^base.I32_rotr(au,int32(16)))&-16711936)>>(uint(br)%32))^base.I32_rotr(au,br)
bs=L+4
goto L
M:av= *_i32(a,uint32(N))
bt=8
z=int32(uint32((av^base.I32_rotr(av,int32(16)))&-16711936)>>(uint(bt)%32))^base.I32_rotr(av,bt)
bu=N+4
goto N
O:c=157
goto a
P:c=3
goto a
Q:c=3
goto a
R:bx=int32(*_u16(a,uint32(O)))
by=8
bz=bx<<(uint(by)%32)|int32(uint32(bx)>>(uint(by)%32))
bA=O+2
goto S
T:bC=int32(*_u16(a,uint32(P)))
bD=8
bE=bC<<(uint(bD)%32)|int32(uint32(bC)>>(uint(bD)%32))
bF=P+2
goto U
k:b2=bm-1
if b2==0{goto ac
}
eJ= *_i32(a,uint32(l4)+36)
Y= *_i32(a,uint32(l4)+32)
if uint32(Y+1)<uint32(eJ){goto ad
}
b5=0
b6=Y
ae: *_i32(a,uint32(l4)+32)=b6
b7=b5&65535
Fn30821(m,l4)
a=m.M
eK=m.ExcPending
if eK!=0{goto b
}
eL= *_i32(a,uint32(l0)+16)
if uint32(b7)<=uint32(eL){J=b7
bm=b2
K=b1
goto H
}
goto ab
l:Fn31297(m,l0,0,J,b,b+46)
a=m.M
et=m.ExcPending
if et!=0{goto b
}
*_u16(a,uint32(l6)+10)=uint16(bB)
*_u16(a,uint32(l6)+4)=uint16(bB)
*_u16(a,uint32(l6)+12)=uint16(bG)
eu=int32(*_u16(a,uint32(l6)))
ev=eu+bG
*_u16(a,uint32(l6)+6)=uint16(ev)
aA=int32(*_u16(a,uint32(b)+46))
ew= *_i32(a,uint32(l0)+88)
aB=int32(*_u16(a,uint32(ew)+12))
U=int32(*_u16(a,uint32(l0)+178))
V=0
dF=base.I64_extend_i32_s(U)
ex=base.B2i32(U<V)
if U<V{goto af
}
ak=dF
ag:if ak==0{goto ah
}
dG=base.I64_extend_i32_s(aB)
if aB<0{goto ai
}
dH=dG
aj:dI=base.I64_extend_i32_s(aA)
if aA<0{goto ak
}
dJ=dI
al:ge=base.I64_div_u_s(dH*dJ+int64(uint64(ak)>>1),ak)
aC=base.I32_wrap_i64(ge)
am:aD=0
bR=aA>>31|1
if aB<aD{goto an
}
aE=bR
ao:if U<V{goto ap
}
bS=aE
aq:if bS<0{goto ar
}
bT=aC
as: *_u16(a,uint32(l6)+8)=uint16(bT)
ey=int32(*_u8(a,uint32(l0)+305))
if ey!=0{goto at
}
eB=int32(*_u16(a,uint32(l0)+388))
if eB!=65535{goto au
}
eE=int32(*_i16(a,uint32(l0)+220))
eF=int32(*_i16(a,uint32(l0)+222))
bW=eE-eF
bX=bW>>31
B=bW^bX-bX
m:eG= *_i32(a,uint32(l0)+88)
aF=int32(*_u16(a,uint32(eG)+12))
W=int32(*_u16(a,uint32(l0)+178))
X=0
dK=base.I64_extend_i32_s(W)
eH=base.B2i32(W<X)
if W<X{goto av
}
al=dK
aw:if al==0{goto ax
}
dL=base.I64_extend_i32_s(aF)
if aF<0{goto ay
}
dM=dL
az:dN=base.I64_extend_i32_s(B)
if B<0{goto aA
}
dO=dN
aB:gf=base.I64_div_u_s(dM*dO+int64(uint64(al)>>1),al)
aG=base.I32_wrap_i64(gf)
aC:aH=0
bY=B>>31|1
if aF<aH{goto aD
}
aI=bY
aE:if W<X{goto aF
}
bZ=aI
aG:if bZ<0{goto aH
}
b0=aG
aI: *_u16(a,uint32(l6)+14)=uint16(b0)
goto i
g:Fn30821(m,l4)
a=m.M
es=m.ExcPending
if es!=0{goto b
}
if ay!=0{c=ay
goto a
}
goto l
V:ax= *_i32(a,uint32(R))
bH=8
e=int32(uint32((ax^base.I32_rotr(ax,int32(16)))&-16711936)>>(uint(bH)%32))^base.I32_rotr(ax,bH)
bI=R+4
goto W
X:if e!=1685418085{A=Q
goto f
}
b1=K
goto k
Y:if e!=1718380912{A=Q
goto f
}
b1=K^1
goto k
Z:if e==1785751328{goto j
}
if e!=1886283552{A=Q
goto f
}
eh= *_i32(a,uint32(l0)+84)
bJ=0
ei= *_i32(a,uint32(l4)+28)
ej= *_i32(a,uint32(l4)+32)
ay=Fn31296(m,eh,bJ,bJ,32,l6,ei,ej,aw-8,1,bj&1)
a=m.M
ek=m.ExcPending
if ek!=0{goto b
}
if K&255==0{goto g
}
if bj&1!=0{goto g
}
if ay!=0{goto g
}
el= *_i32(a,uint32(l5))
if el==0{goto n
}
bK= *_i32(a,uint32(l5)+4)
if uint32(bK)<2{goto n
}
em= *_i32(a,uint32(l5)+12)
az=em
bL=0
aJ:bM=az+bK<<2
S=bM-4
T=az
aK:en= *_i32(a,uint32(S))
eo= *_i32(a,uint32(T))
*_i32(a,uint32(S))=eo
*_i32(a,uint32(T))=en
bN=4
bO=T+bN
bP=S-bN
if uint32(bO)<uint32(bP){S=bP
T=bO
goto aK
}
bQ=bL+1
ep= *_i32(a,uint32(l5))
if uint32(bQ)<uint32(ep){az=bM
bL=bQ
goto aJ
}
n:Fn30821(m,l4)
a=m.M
eq=m.ExcPending
if eq!=0{goto b
}
goto l
af:ak=0-dF
goto ag
ah:aC=2147483647
goto am
ai:dH=0-dG
goto aj
ak:dJ=0-dI
goto al
an:aE=aD-bR
goto ao
ap:bS=aD-aE
goto aq
ar:bT=V-aC
goto as
at:Fn31297(m,l0,1,J,b,b+46)
a=m.M
ez=m.ExcPending
if ez!=0{goto b
}
eA=int32(*_u16(a,uint32(b)+46))
B=eA
goto m
au:eC=int32(*_i16(a,uint32(l0)+458))
eD=int32(*_i16(a,uint32(l0)+460))
bU=eC-eD
bV=bU>>31
B=bU^bV-bV
goto m
av:al=0-dK
goto aw
ax:aG=2147483647
goto aC
ay:dM=0-dL
goto az
aA:dO=0-dN
goto aB
aD:aI=aH-bY
goto aE
aF:bZ=aH-aI
goto aG
aH:b0=X-aG
goto aI
ac:Fn30821(m,l4)
a=m.M
eI=m.ExcPending
if eI!=0{goto b
}
c=3
goto a
ad:b3=int32(*_u16(a,uint32(Y)))
b4=8
b5=b3<<(uint(b4)%32)|int32(uint32(b3)>>(uint(b4)%32))
b6=Y+2
goto ae
r:ba=0
*_i64(a,uint32(b)+16)=ba
*_i64(a,uint32(b)+8)=ba
*_i64(a,uint32(b))=ba
goto s
t:t=33
goto e
u:cb= *_i32(a,uint32(aJ))
cc= *_i32(a,uint32(b)+8)
if cc!=0{goto o
}
eQ= *_i32(a,uint32(l5)+8)
if 0<=eQ{goto o
}
cd=1
aL:aK= *_i32(a,uint32(l5)+4)
eR= *_i32(a,uint32(b)+12)
Fn30730(m,cb,eR)
a=m.M
eS=m.ExcPending
if eS!=0{goto b
}
bb=0
*_i64(a,uint32(b)+16)=bb
*_i64(a,uint32(b)+8)=bb
*_i64(a,uint32(b))=bb
eT=2
*_u8(a,uint32(b)+18)=uint8(eT)
ce= *_i32(a,uint32(l5))
*_i32(a,uint32(b))=ce
eU= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(b)+4)=eU
cf=0
cg=Fn30786(m,cb,aK,cf,ce,cf,o+12)
a=m.M
eV=m.ExcPending
if eV!=0{goto b
}
*_i32(a,uint32(b)+12)=cg
ch= *_i32(a,uint32(o)+12)
if ch!=0{t=ch
goto e
}
if cd!=0{goto aM
}
ci=aK
aN: *_i32(a,uint32(b)+8)=ci
aL=cg
goto v
o:cd=int32(uint32(cc)>>31)
goto aL
aM:ci=0-aK
goto aN
w:eX= *_i32(a,uint32(l5))
j=cj+(1-eX)*aM
goto x
y:eY= *_i32(a,uint32(b))
k=aL+(1-eY)*aN
goto z
E:fZ=256
*_u16(a,uint32(b)+16)=uint16(fZ)
dr= *_i32(a,uint32(l5))
if dr==0{goto c
}
ds=aM
dt=aN
a4=k
a5=j
du=dr
aO:dv= *_i32(a,uint32(l5)+4)
if dv!=0{goto aP
}
a8=ds
a9=dt
aQ:dD=du-1
if dD!=0{ds=a8
dt=a9
a4=a9+a4
a5=a8+a5
du=dD
goto aO
}
goto c
D:fJ=16
*_u16(a,uint32(b)+16)=uint16(fJ)
c1= *_i32(a,uint32(l5))
if c1==0{goto c
}
F=k
G=j
c2=c1
aR:ah= *_i32(a,uint32(l5)+4)
aZ=int32(uint32(ah)>>1)
if aZ==0{goto aS
}
c3=aZ&3
if c3!=0{goto aT
}
a2=F
a3=G
c9=aZ
aU:if 8<=uint32(ah){goto aV
}
dl=a2
dm=a3
aW:fU= *_i32(a,uint32(l5)+4)
dn=dl
do=dm
dp=fU
aX:if dp&1!=0{goto aY
}
aZ:fX= *_i32(a,uint32(b)+8)
fY= *_i32(a,uint32(l5)+8)
dq=c2-1
if dq!=0{F=F+fX
G=G+fY
c2=dq
goto aR
}
goto c
C:fq=4
*_u16(a,uint32(b)+16)=uint16(fq)
cM= *_i32(a,uint32(l5))
if cM==0{goto c
}
i=k
u=j
cN=cM
a0:aR= *_i32(a,uint32(l5)+4)
ab=int32(uint32(aR)>>2)
if ab==0{goto a1
}
if aR&4!=0{goto a2
}
aT=i
aU=u
cQ=ab
a3:if ab!=1{goto a4
}
cW=aT
cX=aU
a5:fD= *_i32(a,uint32(l5)+4)
ag=cW
cY=cX
cZ=fD
a6:aX=cZ&3
if aX==0{goto h
}
aY=int32(*_u8(a,uint32(cY)))
fE=int32(uint32(aY)>>6)
*_u8(a,uint32(ag))=uint8(fE)
if aX==1{goto h
}
fF=int32(uint32(aY)>>4)&3
*_u8(a,uint32(ag)+1)=uint8(fF)
if aX==2{goto h
}
fG=int32(uint32(aY)>>2)&3
*_u8(a,uint32(ag)+2)=uint8(fG)
h:fH= *_i32(a,uint32(b)+8)
fI= *_i32(a,uint32(l5)+8)
c0=cN-1
if c0!=0{i=i+fH
u=u+fI
cN=c0
goto a0
}
goto c
B:fj=256
*_u16(a,uint32(b)+16)=uint16(fj)
C= *_i32(a,uint32(l5))
if C==0{goto c
}
D= *_i32(a,uint32(l5)+4)
if C&1!=0{goto a7
}
cD=k
cE=j
cF=C
a8:if C==1{goto c
}
aP=cD
aQ=cE
cG=cF
a9:cH=0
cI=base.B2i32(D==cH)
if cI==cH{goto ba
}
bb:fm= *_i32(a,uint32(l5)+8)
cJ=aQ+fm
fn= *_i32(a,uint32(b)+8)
cK=aP+fn
if cI==0{goto bc
}
bd:fo= *_i32(a,uint32(b)+8)
fp= *_i32(a,uint32(l5)+8)
cL=cG-2
if cL!=0{aP=cK+fo
aQ=cJ+fp
cG=cL
goto a9
}
goto c
A:e0=2
*_u16(a,uint32(b)+16)=uint16(e0)
ck= *_i32(a,uint32(l5))
if ck==0{goto c
}
Z=k
aa=j
cl=ck
be:cm= *_i32(a,uint32(l5)+4)
cn=int32(uint32(cm)>>3)
if cn!=0{goto bf
}
n=Z
cy=aa
cz=cm
bg:p=cz&7
if p==0{goto d
}
q=int32(*_u8(a,uint32(cy)))
fa=int32(uint32(q)>>7)
*_u8(a,uint32(n))=uint8(fa)
if p==1{goto d
}
fb=int32(uint32(q)>>6)&1
*_u8(a,uint32(n)+1)=uint8(fb)
if p==2{goto d
}
fc=int32(uint32(q)>>5)&1
*_u8(a,uint32(n)+2)=uint8(fc)
if p==3{goto d
}
cA=4
fd=int32(uint32(q)>>(uint(cA)%32))&1
*_u8(a,uint32(n)+3)=uint8(fd)
if p==cA{goto d
}
fe=int32(uint32(q)>>3)&1
*_u8(a,uint32(n)+4)=uint8(fe)
if p==5{goto d
}
ff=int32(uint32(q)>>2)&1
*_u8(a,uint32(n)+5)=uint8(ff)
if p==6{goto d
}
cB=1
fg=int32(uint32(q)>>(uint(cB)%32))&cB
*_u8(a,uint32(n)+6)=uint8(fg)
d:fh= *_i32(a,uint32(b)+8)
fi= *_i32(a,uint32(l5)+8)
cC=cl-1
if cC!=0{Z=Z+fh
aa=aa+fi
cl=cC
goto be
}
goto c
bf:f=Z
co=cn
aO=aa
bh:cp=7
l=int32(*_u8(a,uint32(aO)))
d=1
e1=l&d
*_u8(a,uint32(f+cp))=uint8(e1)
e2=int32(uint32(l)>>(uint(cp)%32))
*_u8(a,uint32(f))=uint8(e2)
cq=6
e3=int32(uint32(l)>>(uint(d)%32))&d
*_u8(a,uint32(f+cq))=uint8(e3)
cr=5
cs=2
e4=int32(uint32(l)>>(uint(cs)%32))&d
*_u8(a,uint32(f+cr))=uint8(e4)
ct=4
cu=3
e5=int32(uint32(l)>>(uint(cu)%32))&d
*_u8(a,uint32(f+ct))=uint8(e5)
e6=int32(uint32(l)>>(uint(ct)%32))&d
*_u8(a,uint32(f+cu))=uint8(e6)
e7=int32(uint32(l)>>(uint(cr)%32))&d
*_u8(a,uint32(f+cs))=uint8(e7)
e8=int32(uint32(l)>>(uint(cq)%32))&d
*_u8(a,uint32(f+d))=uint8(e8)
cv=aO+d
cw=f+8
cx=co-d
if cx!=0{f=cw
co=cx
aO=cv
goto bh
}
e9= *_i32(a,uint32(l5)+4)
n=cw
cy=cv
cz=e9
goto bg
a7:if D!=0{goto bi
}
bj:fk= *_i32(a,uint32(b)+8)
fl= *_i32(a,uint32(l5)+8)
cD=k+fk
cE=j+fl
cF=C-1
goto a8
bi:base.MemoryCopy(m,k,j,D)
goto bj
ba:base.MemoryCopy(m,aP,aQ,D)
goto bb
bc:base.MemoryCopy(m,cK,cJ,D)
goto bd
a1:ag=i
cY=u
cZ=aR
goto a6
a2:ac=int32(*_u8(a,uint32(u)))
aS=3
fr=ac&aS
*_u8(a,uint32(i)+3)=uint8(fr)
fs=int32(uint32(ac)>>6)
*_u8(a,uint32(i))=uint8(fs)
ft=int32(uint32(ac)>>2)&aS
*_u8(a,uint32(i)+2)=uint8(ft)
cO=4
fu=int32(uint32(ac)>>(uint(cO)%32))&aS
*_u8(a,uint32(i)+1)=uint8(fu)
cP=1
aT=i+cO
aU=u+cP
cQ=ab-cP
goto a3
a4:g=aT
ad=aU
cR=cQ
bk:r=3
ae=int32(*_u8(a,uint32(ad)))
fv=ae&r
*_u8(a,uint32(g+r))=uint8(fv)
aV=6
fw=int32(uint32(ae)>>(uint(aV)%32))
*_u8(a,uint32(g))=uint8(fw)
E=2
fx=int32(uint32(ae)>>(uint(E)%32))&r
*_u8(a,uint32(g+E))=uint8(fx)
cS=1
aW=4
fy=int32(uint32(ae)>>(uint(aW)%32))&r
*_u8(a,uint32(g+cS))=uint8(fy)
af=int32(*_u8(a,uint32(ad+cS)))
fz=af&r
*_u8(a,uint32(g+7))=uint8(fz)
fA=int32(uint32(af)>>(uint(aV)%32))
*_u8(a,uint32(g+aW))=uint8(fA)
fB=int32(uint32(af)>>(uint(E)%32))&r
*_u8(a,uint32(g+aV))=uint8(fB)
fC=int32(uint32(af)>>(uint(aW)%32))&r
*_u8(a,uint32(g+5))=uint8(fC)
cT=g+8
cU=ad+E
cV=cR-E
if cV!=0{g=cT
ad=cU
cR=cV
goto bk
}
cW=cT
cX=cU
goto a5
aS:dn=F
do=G
dp=ah
goto aX
aT:ai=F
a0=G
c4=c3
bl:a1=1
c5=int32(*_u8(a,uint32(a0)))
fK=c5&15
*_u8(a,uint32(ai+a1))=uint8(fK)
fL=int32(uint32(c5)>>4)
*_u8(a,uint32(ai))=uint8(fL)
c6=ai+2
c7=a0+a1
c8=c4-a1
if c8!=0{ai=c6
a0=c7
c4=c8
goto bl
}
a2=c6
a3=c7
c9=int32(uint32(ah)>>1)&2147483644
goto aU
aV:h=a2
v=a3
da=c9
bm:db=1
dc=int32(*_u8(a,uint32(v)))
aj=15
fM=dc&aj
*_u8(a,uint32(h+db))=uint8(fM)
s=4
fN=int32(uint32(dc)>>(uint(s)%32))
*_u8(a,uint32(h))=uint8(fN)
dd=3
de=int32(*_u8(a,uint32(v+db)))
fO=de&aj
*_u8(a,uint32(h+dd))=uint8(fO)
df=2
fP=int32(uint32(de)>>(uint(s)%32))
*_u8(a,uint32(h+df))=uint8(fP)
dg=int32(*_u8(a,uint32(v+df)))
fQ=dg&aj
*_u8(a,uint32(h+5))=uint8(fQ)
fR=int32(uint32(dg)>>(uint(s)%32))
*_u8(a,uint32(h+s))=uint8(fR)
dh=int32(*_u8(a,uint32(v+dd)))
fS=dh&aj
*_u8(a,uint32(h+7))=uint8(fS)
fT=int32(uint32(dh)>>(uint(s)%32))
*_u8(a,uint32(h+6))=uint8(fT)
di=h+8
dj=v+s
dk=da-s
if dk!=0{h=di
v=dj
da=dk
goto bm
}
dl=di
dm=dj
goto aW
aY:fV=int32(*_u8(a,uint32(do)))
fW=int32(uint32(fV)>>4)
*_u8(a,uint32(dn))=uint8(fW)
goto aZ
aP:w=a5
a6=a4
dw=dv
bn:a7=int32(*_u8(a,uint32(w+3)))
if a7!=0{goto bo
}
dA=0
bp: *_u8(a,uint32(a6))=uint8(dA)
dB=1
dC=dw-dB
if dC!=0{w=w+4
a6=a6+dB
dw=dC
goto bn
}
f1= *_i32(a,uint32(b)+8)
f2= *_i32(a,uint32(l5)+8)
a8=f2
a9=f1
goto aQ
bo:dx=int32(*_u8(a,uint32(w+1)))
dy=int32(*_u8(a,uint32(w)))
dz=int32(*_u8(a,uint32(w+2)))
f0=base.I32_div_u_s(int32(uint32(dx*dx*46868+dy*dy*4731+dz*dz*13937)>>16),a7)
dA=a7-f0
goto bp
F:Fn30850(m,aJ,b)
a=m.M
f4=m.ExcPending
if f4!=0{goto b
}
c=t
goto a
}
func Fn31373(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cp,j7,b,j8,cq,j9,ka,kb,bk,kc,kd,ke,ey,kf,ez,eA int32
var cr,kg,eB,kh,ki,eC,kj,kk,eD,kl,eE,km,kn,ko,kp,kq int32
var eF,eG,an,kr,aL,ks,cs,kt,ku,eH,eI,p,kv,eJ,x,kw int32
var eK,eL,eM,eN,eO,eP,eQ,eR,kx,bl,ky,eS,kz,eT,eU,aM int32
var eV,ct,kA,kB,eW,cu,eX,ao,J,bm,kC,kD,kE,eY,eZ,ap int32
var e0,cv,K,kF,e1,kG,cw,cx,e2,y,e3,bn,kH,kI,kJ,kK int32
var e4,e5,e6,aN,e7,cy,kL,X,q,bo,kM,e8,kN,cz,e9,Y int32
var cA,fa,fb,Z,fc,fd,fe,kO,bp,ff,kP,fg,kQ,fh,kR,cB int32
var fi,fj,fk,fl,fm,fn,bq,fo,fp,kS,fq,fr,fs,cC,cD,kT int32
var ft,kU,cE,cF,cG,fu,fv,aO,br,fw,fx,kV,fy,kW,kX,cH int32
var cI,fz,cJ,kY,kZ,k0,bs,fA,aq,k1,aP,k2,cK,k3,k4,fB int32
var fC,r,k5,fD,z,k6,fE,fF,fG,fH,fI,fJ,fK,fL,k7,bt int32
var k8,fM,k9,fN,fO,aQ,fP,cL,la,lb,fQ,cM,fR,ar,L,bu int32
var lc,ld,le,fS,fT,as,fU,cN,N,lf,fV,lg,cO,cP,fW,A int32
var fX,bv,lh,li,lj,lk,fY,fZ,f0,aR,f1,cQ,ll,aa,s,bw int32
var lm,f2,ln,cR,f3,ab,cS,f4,f5,ac,f6,f7,f8,lo,bx,f9 int32
var lp,ga,lq,gb,lr,cT,gc,gd,ge,gf,gg,gh,by,gi,gj,ls int32
var gk,gl,gm,cU,cV,lt,gn,lu,cW,cX,cY,gp,gq,aS,bz,gr int32
var gs,lv,gt,lw,lx,cZ,c0,gu,c1,ly,lz,lA,lB,lC,lD,c2 int32
var lE,lF,lG,lH,lI,lJ,c3,lK,lL,lM,lN,lO,c4,lP,gv,gw int32
var gx,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,lQ,bA int32
var B,aT,d,di,dj,at,au,av,gy,aU,dk,bB,dl,bC,bD,bE int32
var bF,gz,dm,lR,gA,lS,gB,bG,gC,gD,gE,gF,gG,aw,ax,e int32
var C,gH,lT,lU,aV,lV,gI,gJ,lW,O,g,gK,gL,bH,i,P int32
var Q,t,u,dn,ay,do,gM,R,D,ad,gN,gO,gP,gQ,gR,gS int32
var gT,gU,dp,dq,dr,gV,ds,dt,du,bI,bJ,bK,bL,az,gW,gX int32
var gY,dv,dw,bM,bN,aA,gZ,g0,dx,dy,dz,dA,g1,ae,g2,g3 int32
var g4,g5,g6,g7,g8,g9,dB,dC,dD,ha,dE,dF,dG,bO,bP,bQ int32
var bR,hb,aB,hc,hd,dH,dI,bS,bT,aC,he,hf,dJ,dK,dL,dM int32
var hg,bU,af,bV,bW,lX,hh,hi,ag,f,v,w,E,F,hj,dN int32
var bX,lY,dO,dP,aW,bY,ah,hk,lZ,hl,hm,hn,l2,ho,hp,hq int32
var l3,hr,dQ,dR,hs,ht,S,aX,dS,bZ,ai,dT,l4,hu,hv,hw int32
var l5,hx,hy,hz,l6,hA,dU,dV,hB,hC,aD,hD,hE,hF,l7,l8 int32
var hG,hH,dW,aY,hI,dX,aE,hJ,hK,hL,hM,l9,dY,aF,aZ,b0 int32
var T,hN,hO,a0,hP,hQ,hR,hS,dZ,hT,hU,hV,hW,ma,hX,hY int32
var hZ,h0,h1,h2,mb,h3,b1,b2,d0,a1,h4,G,mc,md,h5,h6 int32
var h7,h8,me,d1,b3,b4,b5,aG,d2,b6,d3,b7,h9,mf,mg,ia int32
var ib,mh,ic,id,ie,h,aj,ak,al,mi,ig,ih,mj,ii,ij,k int32
var l,n,H,ik,a2,a3,j,o,mk,il,im,in,io,d4,d5,ip int32
var d6,d7,iq,a4,ir,is,it,iu,iv,b8,iw,ix,d8,iy,iz,iA int32
var b9,iB,iC,d9,a5,iD,iE,iF,iG,iH,iI,iJ,iK,iL,ea,eb int32
var iM,ec,ed,iN,a6,iO,iP,iQ,iR,iS,ca,iT,iU,ee,iV,iW int32
var iX,cb,iY,iZ,ef,a7,i0,i1,i2,i3,i4,i5,i6,i7,a8,i8 int32
var cc,i9,U,ja,jb,cd,ce,eg,jc,eh,ml,aH,a9,jd,ba,bb int32
var bc,bd,cf,be,cg,bf,ch,ci,cj,ck,je,I,ei,c,ej,jf int32
var am,jg,jh,aI,aJ,ji,jj,ek,el,em,en,jk,jl,eo,ep,jm int32
var bg,jn,jo,eq,mm,jp,mn,er,mo,jq,mp,jr,js,jt,ju,mq int32
var es,jv,jw,jx,jy,jz,mr,et,jA,jB,jC,jD,eu,ms,jE,cl int32
var bh,jF,mt,mu,mv,mw,jG,mx,jH,jI,cm,cn,my,jJ,V,jK int32
var W,jL,mz,aK,jM,bi,jN,mA,jO,mB,mC,jP,mD,ev,jQ,jR int32
var mE,mF,jS,mG,jT,mH,jU,mI,mJ,jV,mK,jW,co,jX,ew,jY int32
var bj,jZ,mL,mM,j0,mN,mO,ex,j1,j2,mP,mQ,j3,j4,j5,j6 int32
var mR,mS,mT,mU,mV,mW,mX,mY int64
_,_,_=lX,mi,mj
cp=0
j7=m.G0
b=j7-7840
m.G0=b
j8=int32(*_u16(a,uint32(l1)+68))
*_i32(a,uint32(l0)+44)=j8
cq= *_i32(a,uint32(l1)+92)
j9=Fn30785(m,l1)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
if j9==0{goto P
}
V=l0
jK=l1
W=b
jL=cq
Q:mz= *_i32(a,uint32(V)+36)
aK= *_i32(a,uint32(mz))
jM= *_i32(a,uint32(aK)+92)
bi= *_i32(a,uint32(aK)+100)
jN=Fn30766(m,aK)
a=m.M
mA=m.ExcPending
if mA!=0{goto a
}
*_i32(a,uint32(W)+1088)=jN
if jN!=0{goto e
}
*_i32(a,uint32(V)+40)=0
jO=Fn30775(m,bi,24,W+1088)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
*_i32(a,uint32(V)+40)=jO
mC= *_i32(a,uint32(W)+1088)
if mC!=0{goto e
}
jP=Fn30739(m,jO,bi)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
*_i32(a,uint32(W)+1088)=jP
if jP!=0{goto e
}
ev= -7480
R:jQ= *_i32(a,uint32(ev)+uint32(_consts[197]))
jR=Fn30765(m,aK,jQ)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
if jR!=0{goto S
}
T:jT=ev+8
if jT!=0{ev=jT
goto R
}
*_i32(a,uint32(aK)+92)=jM
mH= *_i32(a,uint32(W)+1088)
if mH==0{goto U
}
V:jU= *_i32(a,uint32(V)+40)
if jU!=0{goto W
}
jV=0
X:Fn30730(m,bi,jV)
a=m.M
mK=m.ExcPending
if mK!=0{goto a
}
*_i32(a,uint32(V)+40)=0
U:j3=jK
j4=W
j5=jL
j6=0
Y: *_i32(a,uint32(j3)+92)=j5
m.G0=j4+7840
return j6
Z:jW= *_i32(a,uint32(I)+36)
co= *_i32(a,uint32(jW)+4)
if co==0{goto m
}
jX= *_i32(a,uint32(jW)+8)
ew= *_i32(a,uint32(jf))
jY=0
if co!=1{goto aa
}
j1=jY
ab:j2=jX+j1<<1
mP=int32(*_u16(a,uint32(j2)))
if ew!=mP&8191{goto m
}
mQ=66
*_u16(a,uint32(j2))=uint16(mQ)
m:j3=ei
j4=c
j5=ej
j6= -1
goto Y
a:return 0
P:kb= *_i32(a,uint32(l1)+100)
bk=0
base.MemoryFill(m,b+1088|4,bk,int32(2756))
*_i32(a,uint32(l0)+572)=bk
*_i32(a,uint32(l0)+56)=bk
*_i32(a,uint32(b)+1088)=kb
kc= *_i32(a,uint32(l0))
kd= *_i32(a,uint32(kc)+8)
ke= *_i32(a,uint32(kd<<2)+uint32(_consts[198]))
ey= *_i32(a,uint32(ke)+16)
kf=int32(*_u8(a,uint32(ey)))
if kf==bk{goto b
}
ez=ey
ac:eA=ez-1
ad:cr=eA+1
kg=int32(*_u8(a,uint32(cr)))
if kg==32{eA=cr
goto ad
}
eB=Fn31356(m,cr,l0,b+7792,b)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
ki= *_i32(a,uint32(b))
if 1<uint32(ki){goto r
}
eC= *_i32(a,uint32(b)+uint32(_consts[199]))
if eC==0{goto r
}
kj=Fn30727(m,l1,eC,1)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
if kj!=0{goto b
}
eD= *_i32(a,uint32(l1)+84)
kl=int32(*_u16(a,uint32(eD)+110))
if kl==0{goto b
}
eE=0
base.MemoryFill(m,b,eE,int32(1080))
*_i64(a,uint32(b)+8)=281474976776192
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+3836)=eE
km= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+44)=km
*_i32(a,uint32(b)+3844)=b
kn=Fn31362(m,b+1088,eD+108)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
if kn!=0{goto b
}
kp=Fn31374(m,b+1088,0)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
if kp!=0{goto b
}
eF=b+1088
eG=b+1140
an= *_i32(a,uint32(eF)+60)
if an!=0{goto ae
}
aL=0
af:ks= *_i32(a,uint32(eF)+2756)
cs= *_i32(a,uint32(ks)+44)
kt=base.I32_div_s(cs,int32(256))
if uint32(an)<uint32(aL){goto ag
}
ah:cu= *_i32(a,uint32(b)+1148)
if cu==0{cv=cp
goto s
}
eX= *_i32(a,uint32(b)+1140)
if eX==0{cv=cp
goto s
}
ao=cu
J=cp
ai:bm= *_i32(a,uint32(ao+20))
if bm==0{ap=J
goto f
}
if uint32(bm)<=uint32(ao){ap=J
goto f
}
kC= *_i32(a,uint32(bm)+20)
if ao!=kC{ap=J
goto f
}
if 15<uint32(J){ap=J
goto f
}
kD=int32(*_i16(a,uint32(ao+2)))
kE=int32(*_i16(a,uint32(bm)+2))
eY=kD-kE
eZ=eY>>31
*_i32(a,uint32(l0+60+J*12))=eY^eZ-eZ
ap=J+1
f:e0=ao+44
if uint32(e0)<uint32(cu+eX*44){ao=e0
J=ap
goto ai
}
cv=ap
s: *_i32(a,uint32(b)+uint32(_consts[200]))=cv
K=l0+60
kF= *_i32(a,uint32(b)+44)
e1=base.I32_div_u_s(kF,int32(100))
kG= *_i32(a,uint32(b)+uint32(_consts[200]))
switch kG{case 0:cJ=1
goto t
case 1:goto aj
default:}
cw= -1
cx=K
e2=1
ak:y=cx
e3=cw
al:bn=y+12
kH= *_i32(a,uint32(bn))
kI= *_i32(a,uint32(y))
if kH<kI{goto am
}
an:e5=1
e6=e2+e5
aN= *_i32(a,uint32(b)+uint32(_consts[200]))
if uint32(e6)<uint32(aN){cw=cw-e5
cx=cx+12
e2=e6
goto ak
}
if uint32(aN)<2{goto ao
}
e7=1
cy=aN-e7
kL= *_i32(a,uint32(K))
X=e7
q=0
bo=kL
ap:kM= *_i32(a,uint32(K+X*12))
e8=kM-bo
kN=base.B2i32(X==cy)
if X==cy{goto u
}
if e1<e8{goto u
}
cE=q
cF=X
cG=bo
v:fu=cF+1
if uint32(fu)<uint32(aN){X=fu
q=cE
bo=cG
goto ap
}
fv=1
aO=l0+72
br=fv
fw=fv
fx=aN
aq:kV= *_i32(a,uint32(aO))
if kV!=0{goto ar
}
cH=br
cI=fx
as:fz=fw+1
if uint32(fz)<uint32(cI){aO=aO+12
br=cH
fw=fz
fx=cI
goto aq
}
cJ=cH
t: *_i32(a,uint32(b)+uint32(_consts[200]))=cJ
aj:kY= *_i32(a,uint32(b)+uint32(_consts[200]))
*_i32(a,uint32(l0)+56)=kY
kZ=Fn31374(m,b+1088,1)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
if kZ!=0{goto b
}
bs=0
fA=b+2488
aq= *_i32(a,uint32(b+2436)+60)
if aq!=0{goto at
}
aP=bs
au:k2= *_i32(a,uint32(b+1088)+2756)
cK= *_i32(a,uint32(k2)+44)
k3=base.I32_div_s(cK,int32(256))
if uint32(aq)<uint32(aP){goto av
}
aw:cM= *_i32(a,uint32(b)+2496)
if cM==0{cN=bs
goto w
}
fR= *_i32(a,uint32(b)+2488)
if fR==0{cN=bs
goto w
}
ar=cM
L=bs
ax:bu= *_i32(a,uint32(ar+20))
if bu==0{as=L
goto g
}
if uint32(bu)<=uint32(ar){as=L
goto g
}
lc= *_i32(a,uint32(bu)+20)
if ar!=lc{as=L
goto g
}
if 15<uint32(L){as=L
goto g
}
ld=int32(*_i16(a,uint32(ar+2)))
le=int32(*_i16(a,uint32(bu)+2))
fS=ld-le
fT=fS>>31
*_i32(a,uint32(l0+576+L*12))=fS^fT-fT
as=L+1
g:fU=ar+44
if uint32(fU)<uint32(cM+fR*44){ar=fU
L=as
goto ax
}
cN=as
w: *_i32(a,uint32(b)+uint32(_consts[200]))=cN
N=l0+576
lf= *_i32(a,uint32(b)+44)
fV=base.I32_div_u_s(lf,int32(100))
lg= *_i32(a,uint32(b)+uint32(_consts[200]))
switch lg{case 0:c1=1
goto x
case 1:goto ay
default:}
cO= -1
cP=N
fW=1
az:A=cP
fX=cO
aA:bv=A+12
lh= *_i32(a,uint32(bv))
li= *_i32(a,uint32(A))
if lh<li{goto aB
}
aC:fZ=1
f0=fW+fZ
aR= *_i32(a,uint32(b)+uint32(_consts[200]))
if uint32(f0)<uint32(aR){cO=cO-fZ
cP=cP+12
fW=f0
goto az
}
if uint32(aR)<2{goto aD
}
f1=1
cQ=aR-f1
ll= *_i32(a,uint32(N))
aa=f1
s=0
bw=ll
aE:lm= *_i32(a,uint32(N+aa*12))
f2=lm-bw
ln=base.B2i32(aa==cQ)
if aa==cQ{goto y
}
if fV<f2{goto y
}
cW=s
cX=aa
cY=bw
z:gp=cX+1
if uint32(gp)<uint32(aR){aa=gp
s=cW
bw=cY
goto aE
}
gq=1
aS=l0+588
bz=gq
gr=gq
gs=aR
aF:lv= *_i32(a,uint32(aS))
if lv!=0{goto aG
}
cZ=bz
c0=gs
aH:gu=gr+1
if uint32(gu)<uint32(c0){aS=aS+12
bz=cZ
gr=gu
gs=c0
goto aF
}
c1=cZ
x: *_i32(a,uint32(b)+uint32(_consts[200]))=c1
ay:ly= *_i32(a,uint32(b)+uint32(_consts[200]))
*_i32(a,uint32(l0)+572)=ly
b:lA= *_i32(a,uint32(l0)+56)
if lA!=0{goto aI
}
lC= *_i32(a,uint32(l0)+44)
lD=base.I32_div_s(lC*50,int32(2048))
c2=lD
aJ:lE=0
*_u8(a,uint32(l0)+260)=uint8(lE)
*_i32(a,uint32(l0)+256)=c2
lF=base.I32_div_s(c2,int32(5))
*_i32(a,uint32(l0)+252)=lF
lG= *_i32(a,uint32(l0)+572)
if lG!=0{goto aK
}
lI= *_i32(a,uint32(l0)+44)
lJ=base.I32_div_s(lI*50,int32(2048))
c3=lJ
aL:lK=0
*_u8(a,uint32(l0)+776)=uint8(lK)
*_i32(a,uint32(l0)+772)=c3
lL=base.I32_div_s(c3,int32(5))
*_i32(a,uint32(l0)+768)=lL
Fn31377(m,b+1088)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
lN= *_i32(a,uint32(l0)+44)
lO=base.I32_div_u_s(lN,int32(14))
c4= *_i32(a,uint32(l0))
lP= *_i32(a,uint32(c4)+12)
gv=lP<<3
gw= *_i32(a,uint32(gv)+uint32(_consts[201]))
if gw!=5531{goto aM
}
I=l0
ei=l1
c=b
ej=cq
jf=c4
aN:am= *_i32(a,uint32(I)+780)
if am==0{goto Z
}
jg=am&3
jh=0
if 4<=uint32(am){goto aO
}
el=jh
aP:em=el*36+I+784
en=c+7792+el<<2
jk=jg
aQ: *_i32(a,uint32(en))=em
jl=jk-1
if jl!=0{em=em+36
en=en+4
jk=jl
goto aQ
}
aR:if am!=1{goto aS
}
aT:eu=0
*_i32(a,uint32(c))=eu
ms= *(*int32)(unsafe.Add(a,_consts[202]))
*_i32(a,uint32(c)+1104)=ms
mX= *(*int64)(unsafe.Add(a,_consts[203]))
*_i64(a,uint32(c)+1096)=mX
mY= *(*int64)(unsafe.Add(a,_consts[204]))
*_i64(a,uint32(c)+1088)=mY
jE=c+1088
cl=eu
bh=eu
aU:jF=Fn31356(m,jE,I,c+7792,c+7836)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
mu= *_i32(a,uint32(c)+uint32(_consts[200]))
if 1<uint32(mu){cm=cl
cn=bh
goto h
}
mv= *_i32(a,uint32(I)+36)
mw= *_i32(a,uint32(mv))
jG= *_i32(a,uint32(c)+uint32(_consts[199]))
Fn30726(m,mw,jG,c)
a=m.M
mx=m.ExcPending
if mx!=0{goto a
}
if jG==0{cm=cl
cn=bh
goto h
}
jH=1
jI= *_i32(a,uint32(c))
if cl&255==0{goto aV
}
if jI==bh{cm=jH
cn=bh
goto h
}
jJ=0
aW: *_u8(a,uint32(I)+32)=uint8(jJ)
V=I
jK=ei
W=c
jL=ej
goto Q
r:lz=int32(*_u8(a,uint32(eB)))
if lz!=0{ez=eB
goto ac
}
goto b
ae:kr= *_i32(a,uint32(eG))
aL=an+kr*44
goto af
ag:ku=base.I32_div_s(cs*6000,int32(2048))
if uint32(cs+255)<511{goto aX
}
eH=kt
aY:eI= *_i32(a,uint32(eG)+24)
p=an
aZ:kv=int32(*_i8(a,uint32(p)+1))
if kv==eI{goto a0
}
a1:eU=p+44
if uint32(eU)<uint32(aL){p=eU
goto aZ
}
aM=an
a2:eV=aM+20
ct= *_i32(a,uint32(eV))
if ct==0{goto A
}
kA= *_i32(a,uint32(ct)+20)
if aM==kA{goto A
}
*_i32(a,uint32(eV))=0
kB= *_i32(a,uint32(ct)+20)
*_i32(a,uint32(aM+24))=kB
A:eW=aM+44
if uint32(eW)<uint32(aL){aM=eW
goto a2
}
goto ah
aX:eH=1
goto aY
a0:eJ=int32(*_i16(a,uint32(p)+2))
x=an
a3:kw=int32(*_i8(a,uint32(x+1)))
if eI!=0-kw{goto i
}
eK=int32(*_i16(a,uint32(x+2)))
if eK<=eJ{goto i
}
eL=int32(*_i16(a,uint32(p)+8))
eM=int32(*_i16(a,uint32(x+8)))
if eL<eM{goto a4
}
eN=eM
a5:eO=int32(*_i16(a,uint32(p)+6))
eP=int32(*_i16(a,uint32(x+6)))
if eP<eO{goto a6
}
eQ=eP
a7:eR=eN-eQ
if eR<eH{goto i
}
kx=base.I32_div_s(ku,eR)
bl=eK-eJ+kx
ky= *_i32(a,uint32(p)+28)
if bl<ky{goto a8
}
a9:eS=x+28
kz= *_i32(a,uint32(eS))
if kz<=bl{goto i
}
*_i32(a,uint32(x+20))=p
*_i32(a,uint32(eS))=bl
i:eT=x+44
if uint32(eT)<uint32(aL){x=eT
goto a3
}
goto a1
a4:eN=eL
goto a5
a6:eQ=eO
goto a7
a8: *_i32(a,uint32(p)+20)=x
*_i32(a,uint32(p)+28)=bl
goto a9
am:mR= *_i64(a,uint32(y))
mS= *_i64(a,uint32(bn))
*_i64(a,uint32(y))=mS
kJ= *_i32(a,uint32(y)+8)
kK= *_i32(a,uint32(y+20))
*_i32(a,uint32(y)+8)=kK
*_i32(a,uint32(bn)+8)=kJ
*_i64(a,uint32(bn))=mR
e4=e3+1
if e4!=0{y=y-12
e3=e4
goto al
}
goto an
ao:cJ=1
goto t
u:cz=0
e9=kN&base.B2i32(e8<=e1)
Y=X+e9
if uint32(Y)<=uint32(q){cC=cz
cD=q
goto B
}
cA=X+e9-q
fa=3
fb=cA&fa
if uint32(fa)<=uint32(cA-1){goto ba
}
fl=cz
fm=q
bb:fn=12
bq=K+fm*fn
fo=fl
fp=fb*fn
bc:kS= *_i32(a,uint32(bq))
*_i32(a,uint32(bq))=0
fq=12
fr=fo+kS
fs=fp-fq
if fs!=0{bq=bq+fq
fo=fr
fp=fs
goto bc
}
cC=fr
cD=Y
B:kT=base.I32_div_s(cC,cD)
*_i32(a,uint32(K+q*12))=kT
if uint32(cy)<=uint32(Y){cE=q
cF=Y
cG=bo
goto v
}
ft=Y+1
kU= *_i32(a,uint32(K+ft*12))
cE=ft
cF=Y
cG=kU
goto v
ba:Z=K+q*12
fc=cz
fd=cA& -4
fe=q
bd:kO= *_i32(a,uint32(Z))
bp=0
*_i32(a,uint32(Z))=bp
ff=Z+12
kP= *_i32(a,uint32(ff))
*_i32(a,uint32(ff))=bp
fg=Z+24
kQ= *_i32(a,uint32(fg))
*_i32(a,uint32(fg))=bp
fh=Z+36
kR= *_i32(a,uint32(fh))
*_i32(a,uint32(fh))=bp
cB=kR+(kQ+(kP+(fc+kO)))
fi=4
fj=fe+fi
fk=fd-fi
if fk!=0{Z=Z+48
fc=cB
fd=fk
fe=fj
goto bd
}
if fb==0{cC=cB
cD=Y
goto B
}
fl=cB
fm=fj
goto bb
ar:fy=K+br*12
kW= *_i32(a,uint32(aO)+8)
*_i32(a,uint32(fy)+8)=kW
mT= *_i64(a,uint32(aO))
*_i64(a,uint32(fy))=mT
kX= *_i32(a,uint32(b)+uint32(_consts[200]))
cH=br+1
cI=kX
goto as
at:k1= *_i32(a,uint32(fA))
aP=aq+k1*44
goto au
av:k4=base.I32_div_s(cK*6000,int32(2048))
if uint32(cK+255)<511{goto be
}
fB=k3
bf:fC= *_i32(a,uint32(fA)+24)
r=aq
bg:k5=int32(*_i8(a,uint32(r)+1))
if k5==fC{goto bh
}
bi:fO=r+44
if uint32(fO)<uint32(aP){r=fO
goto bg
}
aQ=aq
bj:fP=aQ+20
cL= *_i32(a,uint32(fP))
if cL==0{goto C
}
la= *_i32(a,uint32(cL)+20)
if aQ==la{goto C
}
*_i32(a,uint32(fP))=0
lb= *_i32(a,uint32(cL)+20)
*_i32(a,uint32(aQ+24))=lb
C:fQ=aQ+44
if uint32(fQ)<uint32(aP){aQ=fQ
goto bj
}
goto aw
be:fB=1
goto bf
bh:fD=int32(*_i16(a,uint32(r)+2))
z=aq
bk:k6=int32(*_i8(a,uint32(z+1)))
if fC!=0-k6{goto j
}
fE=int32(*_i16(a,uint32(z+2)))
if fE<=fD{goto j
}
fF=int32(*_i16(a,uint32(r)+8))
fG=int32(*_i16(a,uint32(z+8)))
if fF<fG{goto bl
}
fH=fG
bm:fI=int32(*_i16(a,uint32(r)+6))
fJ=int32(*_i16(a,uint32(z+6)))
if fJ<fI{goto bn
}
fK=fJ
bo:fL=fH-fK
if fL<fB{goto j
}
k7=base.I32_div_s(k4,fL)
bt=fE-fD+k7
k8= *_i32(a,uint32(r)+28)
if bt<k8{goto bp
}
bq:fM=z+28
k9= *_i32(a,uint32(fM))
if k9<=bt{goto j
}
*_i32(a,uint32(z+20))=r
*_i32(a,uint32(fM))=bt
j:fN=z+44
if uint32(fN)<uint32(aP){z=fN
goto bk
}
goto bi
bl:fH=fF
goto bm
bn:fK=fI
goto bo
bp: *_i32(a,uint32(r)+20)=z
*_i32(a,uint32(r)+28)=bt
goto bq
aB:mU= *_i64(a,uint32(A))
mV= *_i64(a,uint32(bv))
*_i64(a,uint32(A))=mV
lj= *_i32(a,uint32(A)+8)
lk= *_i32(a,uint32(A+20))
*_i32(a,uint32(A)+8)=lk
*_i32(a,uint32(bv)+8)=lj
*_i64(a,uint32(bv))=mU
fY=fX+1
if fY!=0{A=A-12
fX=fY
goto aA
}
goto aC
aD:c1=1
goto x
y:cR=0
f3=ln&base.B2i32(f2<=fV)
ab=aa+f3
if uint32(ab)<=uint32(s){cU=cR
cV=s
goto D
}
cS=aa+f3-s
f4=3
f5=cS&f4
if uint32(f4)<=uint32(cS-1){goto br
}
gf=cR
gg=s
bs:gh=12
by=N+gg*gh
gi=gf
gj=f5*gh
bt:ls= *_i32(a,uint32(by))
*_i32(a,uint32(by))=0
gk=12
gl=gi+ls
gm=gj-gk
if gm!=0{by=by+gk
gi=gl
gj=gm
goto bt
}
cU=gl
cV=ab
D:lt=base.I32_div_s(cU,cV)
*_i32(a,uint32(N+s*12))=lt
if uint32(cQ)<=uint32(ab){cW=s
cX=ab
cY=bw
goto z
}
gn=ab+1
lu= *_i32(a,uint32(N+gn*12))
cW=gn
cX=ab
cY=lu
goto z
br:ac=N+s*12
f6=cR
f7=cS& -4
f8=s
bu:lo= *_i32(a,uint32(ac))
bx=0
*_i32(a,uint32(ac))=bx
f9=ac+12
lp= *_i32(a,uint32(f9))
*_i32(a,uint32(f9))=bx
ga=ac+24
lq= *_i32(a,uint32(ga))
*_i32(a,uint32(ga))=bx
gb=ac+36
lr= *_i32(a,uint32(gb))
*_i32(a,uint32(gb))=bx
cT=lr+(lq+(lp+(f6+lo)))
gc=4
gd=f8+gc
ge=f7-gc
if ge!=0{ac=ac+48
f6=cT
f7=ge
f8=gd
goto bu
}
if f5==0{cU=cT
cV=ab
goto D
}
gf=cT
gg=gd
goto bs
aG:gt=N+bz*12
lw= *_i32(a,uint32(aS)+8)
*_i32(a,uint32(gt)+8)=lw
mW= *_i64(a,uint32(aS))
*_i64(a,uint32(gt))=mW
lx= *_i32(a,uint32(b)+uint32(_consts[200]))
cZ=bz+1
c0=lx
goto aH
aI:lB= *_i32(a,uint32(l0)+60)
c2=lB
goto aJ
aK:lH= *_i32(a,uint32(l0)+576)
c3=lH
goto aL
aM:gx=8
c5=l0
c6=l1
c7=gw
c8=gv+25747600
c9=b
da=l0+784
db=cq
dc=lO
dd=c4
de=b+1084
df=b+1088|gx
dg=b-4
dh=b|gx
bv:lQ=int32(*_u8(a,uint32(c7)+uint32(_consts[205])))
if lQ==0{ba=c5
bb=c6
bc=c9
bd=c8
cf=da
be=db
cg=dc
bf=dd
ch=de
ci=df
cj=dg
ck=dh
goto n
}
bA=0
B=c5
aT=c6
d=c9
di=bA
dj=bA
at=bA
au=bA
av=c8
gy=c7+25742064
aU=da
dk=db
bB=dc
dl=dd
bC=de
bD=df
bE=dg
bF=dh
bw:gz=gy-1
bx:dm=gz+1
lR=int32(*_u8(a,uint32(dm)))
if lR==32{gz=dm
goto bx
}
gA=Fn31356(m,dm,B,d+7836,d+7792)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
gB= *_i32(a,uint32(d)+uint32(_consts[199]))
if gB==0{a2=di
a3=dj
j=at
o=au
goto o
}
bG=int32(*_u16(a,uint32(av)+4))
gC=bG&1
if gC!=0{goto by
}
gD=2147483647
bz:gE=bG&4
gF=0
gG= *_i32(a,uint32(d)+uint32(_consts[200]))
aw=di
ax=dj
e=gD
C=gF
gH=gF
bA:if gG==0{k=aw
l=ax
n=e
H=C
goto c
}
lT=Fn30727(m,aT,gG,1)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
if lT!=0{k=aw
l=ax
n=e
H=C
goto c
}
aV= *_i32(a,uint32(aT)+84)
lV=int32(*_u16(a,uint32(aV)+110))
if uint32(lV)<3{k=aw
l=ax
n=e
H=C
goto c
}
gI=int32(*_u16(a,uint32(aV)+108))
if gI==0{goto bB
}
lW= *_i32(a,uint32(aV)+120)
O= *_i32(a,uint32(aV)+116)
g= *_i32(a,uint32(aV)+112)
gK=g+12
gL=0
bH= -1
i=gL
P=bH
Q=bH
t=aw
u=ax
dn=gL
ay=bH
do=bH
bC:gM=1
R=P+gM
D=int32(*_u16(a,uint32(lW+dn<<(uint(gM)%32))))
if R<D{goto bD
}
ag=i
f=Q
v=t
w=u
E=ay
F=do
bE:hj=dn+1
if hj!=gI{i=ag
P=D
Q=f
t=v
u=w
dn=hj
ay=E
do=F
goto bC
}
dN=0
if f<dN{goto bF
}
bX= *_i32(a,uint32(g+f<<3))
lY=int32(*_u8(a,uint32(f+O)))
if lY&1!=0{goto bG
}
dO= -1
bH:dP=dO
aW=dO
bY=f
bI:if F<bY{goto bJ
}
ah=E
bK:hk=g+ah<<3
lZ= *_i32(a,uint32(hk)+4)
hl=lZ-ag
hm=hl>>31
hn=hl^hm-hm
if 6<=uint32(hn){goto bL
}
bM:if 0<=aW{goto bN
}
hq=ah
bO:l3=int32(*_u8(a,uint32(ah+O)))
hr=l3&1
if hr!=0{goto bP
}
dQ=aW
bQ:if hr!=0{goto bR
}
dR=dP
bS:if f!=ah{dP=dR
aW=dQ
bY=ah
goto bI
}
hs=dR
ht=dQ
S=f
bT:aX=hs
dS=ht
bZ=f
bU:if bZ<E{goto bV
}
ai=F
bW:dT=g+ai<<3
l4= *_i32(a,uint32(dT)+4)
hu=l4-ag
hv=hu>>31
hw=hu^hv-hv
if 6<=uint32(hw){goto bX
}
bY:if 0<=aX{goto bZ
}
hz=ai
b0:l6=int32(*_u8(a,uint32(ai+O)))
hA=l6&1
if hA!=0{goto b1
}
dU=aX
b2:if hA!=0{goto b3
}
dV=dS
b4:if f!=ai{aX=dU
dS=dV
bZ=ai
goto bU
}
hB=dU
hC=dV
aD=f
b5:if bG&16==0{goto k
}
hD= *_i32(a,uint32(B)+44)
hE=base.I32_div_u_s(hD,int32(25))
hF=3
l7= *_i32(a,uint32(g+aD<<(uint(hF)%32)))
l8= *_i32(a,uint32(g+S<<(uint(hF)%32)))
hG=l7-l8
hH=hG>>31
if uint32(hE)<=uint32(hG^hH-hH){goto k
}
if E-F<aD-S+2{goto k
}
dW=f
b6:if F<dW{goto b7
}
aY=E
b8:hI= *_i32(a,uint32(g+aY<<3))
if bX==hI{goto b9
}
ca:if f==aY{k=v
l=w
n=e
H=C
goto c
}
dX=0
aE=aD
hJ=dX
hK=aD
hL=dX
hM=dX
cb:if hM==0{goto cc
}
aF=hJ
aZ=hK
b0=hL
cd:if aE<E{goto ce
}
T=F
cf:hN=0
hO=g+aZ<<3
a0= *_i32(a,uint32(hO)+4)
hP=ag-a0
hQ=hP>>31
if uint32(int32(uint32(hD)>>2))<uint32(hP^hQ-hQ){b3=aF
b4=b0
b5=hN
goto l
}
hR=g+T<<3
hS= *_i32(a,uint32(hR))
dZ= *_i32(a,uint32(hO))
hT=hS-dZ
hU=31
hV=hT>>(uint(hU)%32)
hW=hT^hV-hV
ma= *_i32(a,uint32(hR)+4)
hX=ma-a0
hY=hX>>(uint(hU)%32)
hZ=hX^hY-hY
h0=hZ*20
if base.B2i32(uint32(hW)<=uint32(h0))&base.B2i32(6<=uint32(hZ))!=0{b3=aF
b4=b0
b5=hN
goto l
}
h1=1
if 0<=aF{goto cg
}
h2=T
ch:mb=int32(*_u8(a,uint32(T+O)))
h3=mb&1
if h3!=0{goto ci
}
b1=aF
cj:if h3!=0{goto ck
}
b2=b0
cl:if base.B2i32(dZ<hS)^base.B2i32(hI<bX)!=0{b3=b1
b4=b2
b5=h1
goto l
}
if uint32(hW)<uint32(hE){b3=b1
b4=b2
b5=h1
goto l
}
d0=T
a1=b1
h4=b2
cm:if d0<E{goto cn
}
G=F
co:mc= *_i32(a,uint32(g+G<<3)+4)
if 4294967284<uint32(mc+(-6-a0)){goto E
}
md= *_i32(a,uint32(dT))
h5=md-dZ
h6=h5>>31
if uint32(h0)<uint32(h5^h6-h6){goto E
}
if F<G{goto cp
}
h7=E
cq:aG=a0
d2=h7
b6=a1
d3=aZ
b7=h4
F:if b6<0{goto G
}
if b7<0{goto G
}
h9=3
mf= *_i32(a,uint32(g+b7<<(uint(h9)%32)))
mg= *_i32(a,uint32(g+b6<<(uint(h9)%32)))
ia=mf-mg
ib=ia>>31
if uint32(bB)<uint32(ia^ib-ib){h=aG
aj=v
ak=w
al=dN
goto d
}
G:mh=int32(*_u8(a,uint32(O+d3)))
if mh&1!=0{goto cr
}
if gE!=0{k=v
l=w
n=e
H=C
goto c
}
h=aG
aj=v
ak=w
al=1
d:if gC!=0{goto cs
}
mj=base.B2i32(h<e)
if h<e{goto ct
}
ii=C
cu:if h<e{goto cv
}
ij=e
cw:k=aj
l=ak
n=ij
H=ii
c:ik=gH+1
if ik!=gB{aw=k
ax=l
e=n
C=H
gH=ik
goto bA
}
if uint32(n-2147483647)<2{a2=k
a3=l
j=at
o=au
goto o
}
if H&255!=0{goto cx
}
*_i32(a,uint32(d+1088+au<<2))=n
a2=k
a3=l
j=at
o=au+1
o:mk=int32(*_u8(a,uint32(gA)))
if mk!=0{di=a2
dj=a3
at=j
au=o
gy=gA
goto bw
}
if j|o==0{ba=B
bb=aT
bc=d
bd=av
cf=aU
be=dk
cg=bB
bf=dl
ch=bC
ci=bD
cj=bE
ck=bF
goto n
}
if uint32(j)<2{goto p
}
il=1
if j!=2{goto cy
}
d9=il
cz:a5=bE+d9<<2
iD=d9
cA:iE=a5+4
iF= *_i32(a,uint32(iE))
iG= *_i32(a,uint32(a5))
if iG<=iF{goto p
}
*_i32(a,uint32(a5))=iF
*_i32(a,uint32(iE))=iG
iH=iD-1
if iH!=0{a5=a5-4
iD=iH
goto cA
}
p:if 2<=uint32(o){goto cB
}
i7= *_i32(a,uint32(B)+780)
*_i32(a,uint32(B)+780)=i7+1
a8=aU+i7*36
if o==0{goto cC
}
if j!=0{U=a8
goto H
}
cc=a8
cD:i9= *_i32(a,uint32(d+1088+o<<1&-4))
*_i32(a,uint32(cc)+12)=i9
*_i32(a,uint32(cc))=i9
eh=cc
I:ml=int32(*_u16(a,uint32(av)+4))
aH=eh
a9=ml
J: *_i32(a,uint32(aH)+28)=a3
*_i32(a,uint32(aH)+24)=a2
jd=a9<<1&14|a9&96
*_i32(a,uint32(aH)+32)=jd
if a9&8==0{ba=B
bb=aT
bc=d
bd=av
cf=aU
be=dk
cg=bB
bf=dl
ch=bC
ci=bD
cj=bE
ck=bF
goto n
}
*_i32(a,uint32(aH)+32)=jd|16
ba=B
bb=aT
bc=d
bd=av
cf=aU
be=dk
cg=bB
bf=dl
ch=bC
ci=bD
cj=bE
ck=bF
n:je= *_i32(a,uint32(bd)+8)
if je!=5531{c5=ba
c6=bb
c7=je
c8=bd+8
c9=bc
da=cf
db=be
dc=cg
dd=bf
de=ch
df=ci
dg=cj
dh=ck
goto bv
}
I=ba
ei=bb
c=bc
ej=be
jf=bf
goto aN
by:gD= -2147483648
goto bz
bB:gJ=0
h=gJ
aj=aw
ak=ax
al=gJ
goto d
bD:if bG&3!=0{goto cE
}
if(D-P)&1==0{goto cF
}
ae= *_i32(a,uint32(g+R<<3)+4)
if Q<0{goto K
}
if ae<i{goto K
}
if ae<t{goto cG
}
g2=ae
cH:g4=i
g5=Q
g6=g2
g7=u
g8=i
cI:g9=g4
dB=g5
dC=g6
dD=g7
ha=g8
dE=P+2
cJ:if P==D-1{bU=g9
af=dB
bV=dC
bW=dD
goto q
}
dF=ha
dG=dB
bO=dE
bP=gK+dE<<3
bQ=dC
bR=dD
cK:hb=0
aB= *_i32(a,uint32(bP-8))
if base.B2i32(hb<=dG)&base.B2i32(dF<=aB)==hb{goto cL
}
if aB<bQ{goto cM
}
hd=aB
cN:dH=dF
dI=dG
bS=hd
bT=bR
cO:aC= *_i32(a,uint32(bP))
if dI<0{goto L
}
if aC<dH{goto L
}
if aC<bS{goto cP
}
he=aC
cQ:dJ=dH
dK=dI
dL=he
dM=bT
cR:hg=bO+2
if D+1!=hg{dF=dJ
dG=dK
bO=hg
bP=bP+16
bQ=dL
bR=dM
goto cK
}
bU=dJ
af=dK
bV=dL
bW=dM
q:lX=base.B2i32(ay<af)
if ay<af{goto cS
}
hh=do
cT:if ay<af{goto cU
}
hi=ay
cV:ag=bU
f=af
v=bV
w=bW
E=hi
F=hh
goto bE
cE:if(D-P)&1==0{goto cW
}
ad= *_i32(a,uint32(g+R<<3)+4)
if Q<0{goto M
}
if i<ad{goto M
}
if u<ad{goto cX
}
gN=ad
cY:gP=i
gQ=Q
gR=t
gS=gN
gT=i
cZ:gU=gP
dp=gQ
dq=gR
dr=gS
gV=gT
ds=P+2
c0:if P==D-1{bU=gU
af=dp
bV=dq
bW=dr
goto q
}
dt=gV
du=dp
bI=ds
bJ=gK+ds<<3
bK=dq
bL=dr
c1:az= *_i32(a,uint32(bJ-8))
gW=0
if base.B2i32(az<=dt)&base.B2i32(gW<=du)==gW{goto c2
}
if bL<az{goto c3
}
gY=az
c4:dv=dt
dw=du
bM=bK
bN=gY
c5:aA= *_i32(a,uint32(bJ))
if dw<0{goto N
}
if dv<aA{goto N
}
if bN<aA{goto c6
}
gZ=aA
c7:dx=dv
dy=dw
dz=bM
dA=gZ
c8:g1=bI+2
if D+1!=g1{dt=dx
du=dy
bI=g1
bJ=bJ+16
bK=dz
bL=dA
goto c1
}
bU=dx
af=dy
bV=dz
bW=dA
goto q
cW:gU=i
dp=Q
dq=t
dr=u
gV=i
ds=R
goto c0
M:if ad<t{goto c9
}
gO=ad
da:gP=ad
gQ=R
gR=gO
gS=u
gT=ad
goto cZ
cX:gN=u
goto cY
c9:gO=t
goto da
c2:if az<bK{goto db
}
gX=az
dc:dv=az
dw=bI
bM=gX
bN=bL
goto c5
db:gX=bK
goto dc
c3:gY=bL
goto c4
N:if aA<bM{goto dd
}
g0=aA
de:dx=aA
dy=bI+1
dz=g0
dA=bN
goto c8
c6:gZ=bN
goto c7
dd:g0=bM
goto de
cF:g9=i
dB=Q
dC=t
dD=u
ha=i
dE=R
goto cJ
K:if u<ae{goto df
}
g3=ae
dg:g4=ae
g5=R
g6=t
g7=g3
g8=ae
goto cI
cG:g2=t
goto cH
df:g3=u
goto dg
cL:if bR<aB{goto dh
}
hc=aB
di:dH=aB
dI=bO
bS=bQ
bT=hc
goto cO
dh:hc=bR
goto di
cM:hd=bQ
goto cN
L:if bT<aC{goto dj
}
hf=aC
dk:dJ=aC
dK=bO+1
dL=bS
dM=hf
goto cR
cP:he=bS
goto cQ
dj:hf=bT
goto dk
cS:hh=R
goto cT
cU:hi=D
goto cV
bF:h=ag
aj=v
ak=w
al=dN
goto d
bG:dO=f
goto bH
bJ:ah=bY-1
goto bK
bL:l2= *_i32(a,uint32(hk))
ho=l2-bX
hp=ho>>31
if uint32(ho^hp-hp)<=uint32(hn*20){hs=dP
ht=aW
S=bY
goto bT
}
goto bM
bN:hq=aW
goto bO
bP:dQ=hq
goto bQ
bR:dR=ah
goto bS
bV:ai=bZ+1
goto bW
bX:l5= *_i32(a,uint32(dT))
hx=l5-bX
hy=hx>>31
if uint32(hx^hy-hy)<=uint32(hw*20){hB=aX
hC=dS
aD=bZ
goto b5
}
goto bY
bZ:hz=aX
goto b0
b1:dU=hz
goto b2
b3:dV=ai
goto b4
k:aG=ag
d2=aD
b6=hB
d3=S
b7=hC
goto F
b7:aY=dW-1
goto b8
b9:if f!=aY{dW=aY
goto b6
}
goto ca
cc:l9=int32(*_u8(a,uint32(aE+O)))
if l9&1!=0{goto dl
}
dY= -1
dm:aF=dY
aZ=aE
b0=dY
goto cd
dl:dY=aE
goto dm
ce:T=aE+1
goto cf
l:if T!=S{aE=T
hJ=b3
hK=aZ
hL=b4
hM=b5
goto cb
}
goto k
cg:h2=aF
goto ch
ci:b1=h2
goto cj
ck:b2=T
goto cl
dn:aG=a0
d2=S
b6=d1
d3=aZ
b7=S
goto F
E:if a1<0{goto do
}
h8=a1
dp:me=int32(*_u8(a,uint32(G+O)))
if me&1!=0{goto dq
}
d1=a1
dr:if G!=S{d0=G
a1=d1
h4=G
goto cm
}
goto dn
cn:G=d0+1
goto co
cp:h7=G-1
goto cq
do:h8=G
goto dp
dq:d1=h8
goto dr
cr:ic=int32(*_u8(a,uint32(d2+O)))
id=1
ie=(ic^ -1)&id
if ic&id!=0{h=aG
aj=v
ak=w
al=ie
goto d
}
if gE==0{h=aG
aj=v
ak=w
al=ie
goto d
}
k=v
l=w
n=e
H=C
goto c
cs:mi=base.B2i32(e<h)
if e<h{goto ds
}
ig=C
dt:if e<h{goto du
}
ih=e
dv:k=aj
l=ak
n=ih
H=ig
goto c
ds:ig=al
goto dt
du:ih=h
goto dv
ct:ii=al
goto cu
cv:ij=h
goto cw
cx: *_i32(a,uint32(d+at<<2))=n
a2=k
a3=l
j=at+1
o=au
goto o
cy:im=1
in=j-im
io= -2
d4=io
d5= -1
ip=il
d6=d
d7=bF
iq=0
dw:a4=d6
ir=d5
dx:is=a4+4
it= *_i32(a,uint32(is))
iu= *_i32(a,uint32(a4))
if it<iu{goto dy
}
dz:b8=d7
iw=d4
dA:ix= *_i32(a,uint32(b8))
d8=b8-4
iy= *_i32(a,uint32(d8))
if ix<iy{goto dB
}
dC:iA=8
b9=2
iB=ip+b9
iC=iq+b9
if iC!=in&io{d4=d4-b9
d5=d5-b9
ip=iB
d6=d6+iA
d7=d7+iA
iq=iC
goto dw
}
if in&im==0{goto p
}
d9=iB
goto cz
dy: *_i32(a,uint32(a4))=it
*_i32(a,uint32(is))=iu
iv=ir+1
if iv!=0{a4=a4-4
ir=iv
goto dx
}
goto dz
dB: *_i32(a,uint32(d8))=ix
*_i32(a,uint32(b8))=iy
iz=iw+1
if iz!=0{b8=d8
iw=iz
goto dA
}
goto dC
H:ja=1
jb= -4
cd= *_i32(a,uint32(d+1088+o<<(uint(ja)%32)&jb))
*_i32(a,uint32(U))=cd
ce= *_i32(a,uint32(d+j<<(uint(ja)%32)&jb))
*_i32(a,uint32(U)+12)=ce
if cd==ce{eh=U
goto I
}
eg=int32(*_u16(a,uint32(av)+4))
if base.B2i32(eg&3!=0)^base.B2i32(ce<=cd)!=0{aH=U
a9=eg
goto J
}
jc=base.I32_div_s(cd+ce,int32(2))
*_i32(a,uint32(U))=jc
*_i32(a,uint32(U)+12)=jc
aH=U
a9=eg
goto J
cB:iI=1
if o!=2{goto dD
}
ef=iI
dE:a7=bC+ef<<2
i0=ef
dF:i1=a7+4
i2= *_i32(a,uint32(i1))
i3= *_i32(a,uint32(a7))
if i3<=i2{goto O
}
*_i32(a,uint32(a7))=i2
*_i32(a,uint32(i1))=i3
i4=i0-1
if i4!=0{a7=a7-4
i0=i4
goto dF
}
O:i5= *_i32(a,uint32(B)+780)
*_i32(a,uint32(B)+780)=i5+1
i6=aU+i5*36
if j==0{cc=i6
goto cD
}
U=i6
goto H
dD:iJ=1
iK=o-iJ
iL= -2
ea=iL
eb= -1
iM=iI
ec=d+1088
ed=bD
iN=0
dG:a6=ec
iO=eb
dH:iP=a6+4
iQ= *_i32(a,uint32(iP))
iR= *_i32(a,uint32(a6))
if iQ<iR{goto dI
}
dJ:ca=ed
iT=ea
dK:iU= *_i32(a,uint32(ca))
ee=ca-4
iV= *_i32(a,uint32(ee))
if iU<iV{goto dL
}
dM:iX=8
cb=2
iY=iM+cb
iZ=iN+cb
if iZ!=iK&iL{ea=ea-cb
eb=eb-cb
iM=iY
ec=ec+iX
ed=ed+iX
iN=iZ
goto dG
}
if iK&iJ==0{goto O
}
ef=iY
goto dE
dI: *_i32(a,uint32(a6))=iQ
*_i32(a,uint32(iP))=iR
iS=iO+1
if iS!=0{a6=a6-4
iO=iS
goto dH
}
goto dJ
dL: *_i32(a,uint32(ee))=iU
*_i32(a,uint32(ca))=iV
iW=iT+1
if iW!=0{ca=ee
iT=iW
goto dK
}
goto dM
cC:i8= *_i32(a,uint32(d+j<<1&-4))
*_i32(a,uint32(a8)+12)=i8
*_i32(a,uint32(a8))=i8
eh=a8
goto I
aO:aI=I+892
aJ=c+7792
ji=jh
dN: *_i32(a,uint32(aJ+12))=aI
*_i32(a,uint32(aJ+8))=aI-36
jj=4
*_i32(a,uint32(aJ+jj))=aI-72
*_i32(a,uint32(aJ))=aI-108
ek=ji+jj
if am&-4!=ek{aI=aI+144
aJ=aJ+16
ji=ek
goto dN
}
if jg==0{goto aR
}
el=ek
goto aP
aS:eo= -1
ep=c+7792
jm=1
dO:bg=ep
jn=eo
dP:jo=bg+4
eq= *_i32(a,uint32(jo))
mm=int32(*_u8(a,uint32(eq)+32))
if mm&6!=0{goto dQ
}
jp=12
dR:mn= *_i32(a,uint32(eq+jp))
er= *_i32(a,uint32(bg))
mo=int32(*_u8(a,uint32(er)+32))
if mo&6!=0{goto dS
}
jq=12
dT:mp= *_i32(a,uint32(er+jq))
if mn<mp{goto dU
}
dV:js=1
jt=jm+js
if jt!=am{eo=eo-js
ep=ep+4
jm=jt
goto dO
}
ju= *_i32(a,uint32(c)+uint32(_consts[199]))
mq= *_i32(a,uint32(ju)+32)
es=c+7792|4
jv=ju
jw=am-1
jx=mq
dW:if jx&6!=0{goto dX
}
jy=0
dY:jz=jv+jy
mr= *_i32(a,uint32(jz))
et= *_i32(a,uint32(es))
jA= *_i32(a,uint32(et)+32)
if jA&6!=0{goto dZ
}
jB=0
d0:jC= *_i32(a,uint32(et+jB))
if jC<mr{goto d1
}
d2:jD=jw-1
if jD!=0{es=es+4
jv=et
jw=jD
jx=jA
goto dW
}
goto aT
dQ:jp=0
goto dR
dS:jq=0
goto dT
dU: *_i32(a,uint32(bg))=eq
*_i32(a,uint32(jo))=er
jr=jn+1
if jr!=0{bg=bg-4
jn=jr
goto dP
}
goto dV
dX:jy=12
goto dY
dZ:jB=12
goto d0
d1: *_i32(a,uint32(jz))=jC
goto d2
d3:jJ=1
goto aW
h:my=int32(*_u8(a,uint32(jF)))
if my!=0{jE=jF
cl=cm
bh=cn
goto aU
}
goto d3
aV:cm=jH
cn=jI
goto h
e: *_i32(a,uint32(aK)+92)=jM
goto V
S:mF= *_i32(a,uint32(V)+40)
jS=Fn30743(m,jR,jQ,mF,bi)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
*_i32(a,uint32(W)+1088)=jS
if jS!=0{goto e
}
goto T
W:Fn30742(m,jU,bi)
a=m.M
mI=m.ExcPending
if mI!=0{goto a
}
mJ= *_i32(a,uint32(V)+40)
jV=mJ
goto X
aa:bj=jX
jZ=jY
d4:mL=int32(*_u16(a,uint32(bj)))
if mL&8191==ew{goto d5
}
d6:j0=bj+2
mN=int32(*_u16(a,uint32(j0)))
if mN&8191==ew{goto d7
}
d8:ex=jZ+2
if co&-2!=ex{bj=bj+4
jZ=ex
goto d4
}
if co&1==0{goto m
}
j1=ex
goto ab
d5:mM=66
*_u16(a,uint32(bj))=uint16(mM)
goto d6
d7:mO=66
*_u16(a,uint32(j0))=uint16(mO)
goto d8
}
func Fn31668(m*base.Module,l0 int32){base.Wasm_trap_unreachable()
for{}
}
func Fn32807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c7,fQ,j,bM,fR,c8,bN,fS,fT,bO,fU,c9,da,fV,fW,fX int32
var fY,d,fZ,af,aV,f0,f1,f2,db,dc,f3,ag,bP,dd,de,df int32
var aW,f4,bQ,dg,f5,dh,f6,di,dj,aX,dk,dl,f7,dm,f8,dn int32
var bR,f9,do,ga,bS,ah,gb,gc,dp,gd,dq,dr,ge,gf,gg,gh int32
var gi,gj,gk,gl,aY,gm,gn,p,gp,ds,dt,gq,gr,gs,gt,gu int32
var gv,gw,du,dv,gx,gy,dw,dx,gz,gA,dy,dz,gB,gC,dA,dB int32
var gD,gE,dC,dD,gF,gG,dE,dF,gH,gI,dG,dH,gJ,C,gK,dI int32
var dJ,dK,gL,dL,aZ,a0,a1,a2,a3,a4,a5,a6,dM,dN,a7,dO int32
var a8,dP,a9,dQ,ba,dR,bb,dS,bc,dT,bd,dU,bT,gM,gN,gO int32
var gP,gQ,dV,gR,J,bU,dW,gS,bV,dX,gT,gU,gV,dY,e,ai int32
var aj,ak,gW,D,gX,gY,b,gZ,bW,g0,bX,g1,bY,g2,bZ,g3 int32
var b0,g4,b1,g5,b2,g6,b3,g7,b4,g8,b5,g9,ha,hb,g,hc int32
var hd,b6,he,dZ,hf,hg,E,hh,hi,hj,b7,al,am,hk,hl,hm int32
var hn,ho,d0,hp,b8,hq,b9,ca,hr,be,hs,an,ht,hu,bf,d1 int32
var cb,d2,cc,hv,hw,hx,h,F,hy,bg,hz,hA,hB,hC,hD,K int32
var bh,d3,hE,d4,hF,G,bi,d5,hG,d6,hH,d7,cd,hI,ce,d8 int32
var hJ,d9,hK,hL,ea,hM,eb,hN,ec,hO,bj,hP,hQ,hR,ed,hS int32
var ee,ef,eg,cf,cg,eh,ao,hT,hU,ch,ci,ei,bk,hV,hW,ej int32
var hX,ek,el,cj,hY,hZ,h0,h1,h2,em,en,eo,h3,h4,h5,u int32
var h6,v,h7,h8,ck,bl,h9,bm,ia,cl,cm,cn,bn,ib,bo,ic int32
var ap,id,ie,co,aq,bp,cp,w,ig,ep,ih,ii,q,ij,ik,il int32
var eq,bq,x,cq,i,im,br,in,io,ip,iq,ir,L,bs,er,is int32
var it,es,iu,N,k,bt,et,ar,iv,eu,iw,cr,ix,cs,ev,iy int32
var ew,iz,iA,ex,iB,iC,O,iD,ct,iE,ey,ez,eA,eB,iF,eC int32
var iG,bu,iH,iI,as,cu,iJ,P,cv,cw,iK,eD,bv,iL,iM,iN int32
var iO,eE,bw,eF,iP,eG,cx,iQ,cy,cz,eH,iR,eI,eJ,cA,cB int32
var cC,iS,eK,cD,cE,eL,at,iT,iU,cF,Q,cG,r,iV,iW,au int32
var iX,iY,iZ,i0,cH,R,bx,cI,i1,S,cJ,cK,i2,eM,by,i3 int32
var i4,i5,i6,eN,eO,i7,cL,bz,i8,eP,eQ,i9,ja,eR,cM,eS int32
var jb,eT,eU,jc,bA,bB,jd,av,y,z,je,jf,jg,jh,eV,eW int32
var ji,eX,bC,eY,jj,jk,jl,eZ,jm,bD,e0,jn,jo,jp,e1,jq int32
var bE,cN,cO,cP,cQ,jr,js,bF,aw,ax,ay,az,H,I,f,T int32
var U,V,aA,aB,aC,W,aD,aE,aF,aG,jt,ju,jv,e2,jw,jx int32
var e3,jy,e4,jz,e5,jA,e6,jB,e7,jC,e8,jD,e9,jE,fa,jF int32
var fb,jG,fc,jH,jI,bG,jJ,fd,jK,s,jL,jM,jN,fe,jO,jP int32
var jQ,n,bH,ff,jR,jS,jT,fg,jU,bI,fh,jV,jW,jX,fi,jY int32
var cR,jZ,fj,j0,X,Y,Z,aa,l,aH,aI,aJ,o,c,ab,t int32
var ac,aK,ad,j1,fk,j2,fl,j3,aL,j4,fm,fn,fo,aM,fp,j5 int32
var fq,fr,j6,fs,bJ,ft,fu,cS,fv,fw,fx,fy,cT,fz,fA,fB int32
var j7,cU,cV,fC,fD,fE,fF,j8,cW,cX,fG,j9,fH,fI,ka,kb int32
var fJ,kc,kd,cY,A,bK,cZ,c0,c1,ae,c2,ke,kf,kg,fK,kh int32
var fL,ki,kj,kk,kl,aN,aO,aP,aQ,aR,aS,aT,B,bL,aU,fM int32
var km,c3,kn,fN,c4,ko,kp,c5,kq,fO,fP,kr,ks,kt,c6 int32
var ku int64
_,_,_,_,_,_,_,_=gU,hn,hP,iH,iM,i4,jO,kk
c7=0
fQ=int32(*_u16(a,uint32(l2)+200))
if fQ!=0{goto O
}
j= *_i32(a,uint32(l1)+4)
bM=1
fR=int32(*_u8(a,uint32(l2)+4))
if fR!=bM{bN=bM
goto p
}
c8= *_i32(a,uint32(l2)+68)
if c8&64!=0{bN=bM
goto p
}
bN=int32(uint32(c8&128)>>7)
p:if bN==0{goto q
}
fS=int32(*_u16(a,uint32(l0)+724))
if uint32(fS)<32{goto q
}
fT=int32(*_u8(a,uint32(l1)+12))
bO=Fn33551(m,l1,l0+720,fT)
a=m.M
fU= *_i32(a,uint32(l0)+728)
c9=int32(*_i16(a,uint32(l0)+724))
if c9<0{goto P
}
da=c9>>5
Q:if bO==da{goto R
}
S:fW= *_i32(a,uint32(l1)+8)
fX= *_i32(a,uint32(l1)+4)
if fW-fX==bO{aT=l0
B=l1
bL=l2
aU=1
fM=j
goto T
}
q:fY=m.G0
d=fY-80
m.G0=d
fZ=int32(*_u16(a,uint32(l0)+16))
if 32<=uint32(fZ){goto U
}
ah= -1
V:gb= *_i32(a,uint32(l1)+8)
gc= *_i32(a,uint32(l1)+4)
dp=gb-gc
gd= *_i32(a,uint32(l0)+20)
dq=int32(*_i16(a,uint32(l0)+16))
if dq<0{goto W
}
dr=dq>>5
X:if dr==ah{goto Y
}
gj=int32(*_u16(a,uint32(l0)+80))
if 32<=uint32(gj){goto Z
}
aY= -1
aa:if ah!=dp{goto ab
}
p=1
ac:gp= *_i32(a,uint32(l0)+84)
ds=int32(*_i16(a,uint32(l0)+80))
if ds<0{goto ad
}
dt=ds>>5
ae:if dt==aY{goto af
}
gv=int32(*_u8(a,uint32(l0)+140))
if gv==0{goto ag
}
dV=16
gR=m.G0
J=gR-dV
m.G0=J
bU= *_i32(a,uint32(l1))
dW=int32(*_u16(a,uint32(bU)+4))
if dW&17!=0{bV=0
goto r
}
if dW&2!=0{bV=bU+6
goto r
}
gS= *_i32(a,uint32(bU)+16)
bV=gS
r:dX= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(J)+12)=bV+dX<<1
gT= *_i32(a,uint32(l1)+8)
gU=Fn35510(m,d+dV,0,J+12,gT-dX)
a=m.M
gV= *_i32(a,uint32(J)+12)
*_i32(a,uint32(J)+8)=gV
m.G0=J+16
*_i64(a,uint32(d)+8)= -4294967296
*_i32(a,uint32(d)+4)=25935596
dY=0
*_i32(a,uint32(d))=dY
e= *_i32(a,uint32(l0)+784)
ai=d+16
aj=d+4
ak=l2+200
gW=m.G0
D=gW-448
m.G0=D
gX= *_i32(a,uint32(l3))
if dY<gX{cY=l0
A=l1
bK=l2
cZ=l3
c0=D
c1=p
ae=d
c2=j
goto s
}
gY=m.G0
b=gY-240
m.G0=b
Fn35368(m,28251272)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[206]))
if bW!=0{goto ah
}
ai:bX= *(*int32)(unsafe.Add(a,_consts[207]))
if bX!=0{goto aj
}
ak:bY= *(*int32)(unsafe.Add(a,_consts[208]))
if bY!=0{goto al
}
am:bZ= *(*int32)(unsafe.Add(a,_consts[209]))
if bZ!=0{goto an
}
ao:b0= *(*int32)(unsafe.Add(a,_consts[210]))
if b0!=0{goto ap
}
aq:b1= *(*int32)(unsafe.Add(a,_consts[211]))
if b1!=0{goto ar
}
as:b2= *(*int32)(unsafe.Add(a,_consts[212]))
if b2!=0{goto at
}
au:b3= *(*int32)(unsafe.Add(a,_consts[213]))
if b3!=0{goto av
}
aw:b4= *(*int32)(unsafe.Add(a,_consts[214]))
if b4!=0{goto ax
}
ay:b5= *(*int32)(unsafe.Add(a,_consts[215]))
if b5!=0{goto az
}
aA:ha= *(*int32)(unsafe.Add(a,_consts[216]))
Fn37808(m,ha)
a=m.M
hb= *_i32(a,uint32(l3))
if hb<=0{goto aB
}
X=l0
Y=l1
Z=l2
aa=l3
l=0
aH=b
aI=l3
aJ=e
o=ai
c=D
ab=p
t=d
ac=aj
aK=ak
ad=j
d:m.G0=aH+240
j1= *_i32(a,uint32(aI))
if 0<j1{cY=X
A=Y
bK=Z
cZ=aa
c0=c
c1=ab
ae=t
c2=ad
goto s
}
fk= *_i32(a,uint32(l)+168)
j2= *_i32(a,uint32(l)+172)
fl= *_i32(a,uint32(l)+160)
j3= *_i32(a,uint32(l)+164)
aL= *_i32(a,uint32(ac)+4)
j4= *_i32(a,uint32(o)+8)
fm=int32(*_i16(a,uint32(o)+4))
if fm<0{goto aC
}
fn=fm>>5
aD:fo=fn-aL
if 100<=fo{goto aE
}
aM=fo
aF:fp=c+240
j5= *_i32(a,uint32(o)+16)
fq=int32(*_u16(a,uint32(o)+4))
if fq&2!=0{goto aG
}
fr=j5
aH:j6= *_i32(a,uint32(o)+8)
fs=base.I32_extend16_s(fq)
if fs<0{goto aI
}
bJ=fs>>5
aJ:if aL<bJ{goto aK
}
ft=bJ
aL:fu=0
if fu<=aL{goto aM
}
cS=fu
aN:fv=fr+cS<<1
if fp==fv{goto f
}
fw=bJ-cS
if aM<fw{goto aO
}
fx=fw
aP:fy=0
if fy<=aM{goto aQ
}
cT=fy
aR:if cT<=0{goto f
}
fz=cT<<1
if fz==0{goto f
}
base.MemoryCopy(m,fp,fv,fz)
f:fA=c+240
*_i32(a,uint32(c)+8)=fA
*_i32(a,uint32(c)+28)=0
fB=Fn35749(m,c+32,100,fA,aM,aJ,c+28)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
*_i32(a,uint32(t))=0
Fn35201(m,fl,j3,c+32,fB,t,c+24,c+20)
a=m.M
*_i32(a,uint32(c)+12)= -1
Fn35201(m,fk,j2,c+240,fB,t,c+16,c+12)
a=m.M
cU= *_i32(a,uint32(c)+16)
cV= *_i32(a,uint32(c)+24)
if cV<cU{goto t
}
fC= *_i32(a,uint32(c)+20)
if fC== -1{goto t
}
fE=cV
fF=fl+fC<<4
aS:j8= *_i32(a,uint32(fF))
cW=j8
cX=aK
fG=4
aT:j9=int32(*_u8(a,uint32(cW)))
*_u16(a,uint32(cX))=uint16(j9)
fH=1
fI=fG-fH
if fI!=0{cW=cW+fH
cX=cX+2
fG=fI
goto aT
}
*_i32(a,uint32(ac)+4)=aL+fE
u:Fn35368(m,28251272)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
kb= *_i32(a,uint32(l)+176)
fJ=kb-1
*_i32(a,uint32(l)+176)=fJ
if fJ==0{goto aU
}
aV:kd= *(*int32)(unsafe.Add(a,_consts[216]))
Fn37808(m,kd)
a=m.M
cY=X
A=Y
bK=Z
cZ=aa
c0=c
c1=ab
ae=t
c2=ad
s:m.G0=c0+448
if c1==0{goto aW
}
fK=1
aX:kh= *_i32(a,uint32(cZ))
if 0<kh{goto aY
}
fL= *_i32(a,uint32(ae)+8)
if fL!=0{ki= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=ki+fL
kj= *_i32(a,uint32(A)+4)
*_i32(a,uint32(bK)+64)=kj
}
aY:kk=Fn35521(m,ae+16)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
aN=cY
aO=A
aP=bK
aQ=fK
aR=ae
aS=c2
e:m.G0=aR+80
aT=aN
B=aO
bL=aP
aU=aQ&1
fM=aS
T:km=int32(*_u16(a,uint32(bL)+200))
if km==0{goto aZ
}
c3=1
kn=int32(*_u8(a,uint32(bL)+4))
if kn!=c3{c4=c3
goto v
}
fN= *_i32(a,uint32(bL)+68)
if fN&64!=0{c4=c3
goto v
}
c4=int32(uint32(fN&128)>>7)
v:if c4!=0{c6=aU
goto w
}
ko=int32(*_u16(a,uint32(aT)+660))
if uint32(ko)<32{c6=aU
goto w
}
kp=int32(*_u8(a,uint32(B)+12))
c5=Fn33551(m,B,aT+656,kp)
a=m.M
kq= *_i32(a,uint32(aT)+664)
fO=int32(*_i16(a,uint32(aT)+660))
if fO<0{goto a0
}
fP=fO>>5
a1:if c5==fP{goto a2
}
a3:if aU!=0{goto a4
}
ks= *_i32(a,uint32(B)+8)
kt= *_i32(a,uint32(B)+4)
c6=base.B2i32(ks-kt==c5)
w:return c6
O:return 0
P:da=fU
goto Q
R:fV= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=fV+bO
goto S
U:af=l0+12
aV=0
f0= *_i32(a,uint32(l1)+8)
f1= *_i32(a,uint32(l1)+4)
f2= *_i32(a,uint32(af)+8)
db=int32(*_i16(a,uint32(af)+4))
if db<aV{goto a5
}
dc=db>>5
a6:f3=Fn35351(m,f0-f1,dc)
a=m.M
if f3<=0{bS=aV
goto x
}
ag=aV
bP=aV
a7:dd=65535
de= *_i32(a,uint32(l1)+4)
df=ag+de
aW= *_i32(a,uint32(l1))
f4= *_i32(a,uint32(aW)+8)
bQ=int32(*_i16(a,uint32(aW)+4))
if bQ<0{goto a8
}
dg=bQ>>5
a9:if uint32(df)<uint32(dg){goto ba
}
di=dd
bb:dj= *_i32(a,uint32(af)+8)
aX=int32(*_i16(a,uint32(af)+4))
dk=aX>>5
if aX<0{goto bc
}
dl=dk
bd:if uint32(ag)<uint32(dl){goto be
}
dn=dd
bf:if dn!=di{bS=ag
goto x
}
bR=ag+1
f9= *_i32(a,uint32(l1)+8)
if aX<0{goto bg
}
do=dk
bh:ga=Fn35351(m,f9-de,do)
a=m.M
if bR<ga{ag=bR
bP=bP+2
goto a7
}
bS=bR
x:ah=bS
goto V
a5:dc=f2
goto a6
a8:dg=f4
goto a9
ba:f5= *_i32(a,uint32(aW)+16)
if bQ&2!=0{goto bi
}
dh=f5
bj:f6=int32(*_u16(a,uint32(df<<1+dh)))
di=f6
goto bb
bi:dh=aW+6
goto bj
bc:dl=dj
goto bd
be:f7= *_i32(a,uint32(af)+16)
if aX&2!=0{goto bk
}
dm=f7
bl:f8=int32(*_u16(a,uint32(dm+bP)))
dn=f8
goto bf
bk:dm=l0+18
goto bl
bg:do=dj
goto bh
W:dr=gd
goto X
Y:ge=int32(*_u16(a,uint32(l0)+8))
*_u16(a,uint32(l2)+204)=uint16(ge)
gf= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2)+200)=gf
gg=0
*_u16(a,uint32(l2)+206)=uint16(gg)
gh= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=gh+ah
gi= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+64)=gi
aN=l0
aO=l1
aP=l2
aQ=base.B2i32(ah==dp)
aR=d
aS=j
goto e
Z:gk=int32(*_u8(a,uint32(l1)+12))
gl=Fn33551(m,l1,l0+76,gk)
a=m.M
aY=gl
goto aa
ab:gm= *_i32(a,uint32(l1)+8)
gn= *_i32(a,uint32(l1)+4)
p=base.B2i32(gm-gn==aY)
goto ac
ad:dt=gp
goto ae
af:gq=int32(*_u16(a,uint32(l0)+8))
*_u16(a,uint32(l2)+204)=uint16(gq)
gr= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2)+200)=gr
gs=0
*_u16(a,uint32(l2)+206)=uint16(gs)
gt= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=gt+aY
gu= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+64)=gu
aN=l0
aO=l1
aP=l2
aQ=p
aR=d
aS=j
goto e
ag:gw=int32(*_u8(a,uint32(l1)+12))
du=Fn33551(m,l1,l0+144,gw)
a=m.M
dv=int32(*_i16(a,uint32(l0)+148))
gx= *_i32(a,uint32(l0)+152)
gy=int32(*_u8(a,uint32(l1)+12))
dw=Fn33551(m,l1,l0+208,gy)
a=m.M
dx=int32(*_i16(a,uint32(l0)+212))
gz= *_i32(a,uint32(l0)+216)
gA=int32(*_u8(a,uint32(l1)+12))
dy=Fn33551(m,l1,l0+272,gA)
a=m.M
dz=int32(*_i16(a,uint32(l0)+276))
gB= *_i32(a,uint32(l0)+280)
gC=int32(*_u8(a,uint32(l1)+12))
dA=Fn33551(m,l1,l0+336,gC)
a=m.M
dB=int32(*_i16(a,uint32(l0)+340))
gD= *_i32(a,uint32(l0)+344)
gE=int32(*_u8(a,uint32(l1)+12))
dC=Fn33551(m,l1,l0+400,gE)
a=m.M
dD=int32(*_i16(a,uint32(l0)+404))
gF= *_i32(a,uint32(l0)+408)
gG=int32(*_u8(a,uint32(l1)+12))
dE=Fn33551(m,l1,l0+464,gG)
a=m.M
dF=int32(*_i16(a,uint32(l0)+468))
gH= *_i32(a,uint32(l0)+472)
gI=int32(*_u8(a,uint32(l1)+12))
dG=Fn33551(m,l1,l0+528,gI)
a=m.M
dH=int32(*_i16(a,uint32(l0)+532))
gJ= *_i32(a,uint32(l0)+536)
C=0
gK=int32(*_u8(a,uint32(l1)+12))
dI=Fn33551(m,l1,l0+592,gK)
a=m.M
dJ=0
dK=base.B2i32(C<du)|base.B2i32(C<dw)|base.B2i32(C<dy)|base.B2i32(C<dA)|base.B2i32(C<dC)|base.B2i32(C<dE)|base.B2i32(C<dG)|base.B2i32(dJ<dI)|p
gL= *_i32(a,uint32(l0)+600)
dL=int32(*_i16(a,uint32(l0)+596))
if dL<dJ{goto bm
}
aZ=dL>>5
bn:if dH<0{goto bo
}
a0=dH>>5
bp:if dF<0{goto bq
}
a1=dF>>5
br:if dD<0{goto bs
}
a2=dD>>5
bt:if dB<0{goto bu
}
a3=dB>>5
bv:if dz<0{goto bw
}
a4=dz>>5
bx:if dx<0{goto by
}
a5=dx>>5
bz:if dv<0{goto bA
}
a6=dv>>5
bB:dM=0
if dM<a6{goto bC
}
dN=dM
bD:if du==a6{goto bE
}
a7=0
bF:if a7<a5{goto bG
}
dO=a7
bH:if dw==a5{goto bI
}
a8=a7
bJ:if a8<a4{goto bK
}
dP=a8
bL:if a4==dy{goto bM
}
a9=a8
bN:if a9<a3{goto bO
}
dQ=a9
bP:if a3==dA{goto bQ
}
ba=a9
bR:if ba<a2{goto bS
}
dR=ba
bT:if a2==dC{goto bU
}
bb=ba
bV:if bb<a1{goto bW
}
dS=bb
bX:if a1==dE{goto bY
}
bc=bb
bZ:if bc<a0{goto b0
}
dT=bc
b1:if a0==dG{goto b2
}
bd=bc
b3:if bd<aZ{goto b4
}
dU=bd
b5:if dI==aZ{goto b6
}
bT=bd
b7:if bT==0{aN=l0
aO=l1
aP=l2
aQ=dK
aR=d
aS=j
goto e
}
gM=int32(*_u16(a,uint32(l0)+8))
*_u16(a,uint32(l2)+204)=uint16(gM)
gN= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2)+200)=gN
gO=0
*_u16(a,uint32(l2)+206)=uint16(gO)
gP= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=gP+bT
gQ= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+64)=gQ
aN=l0
aO=l1
aP=l2
aQ=dK
aR=d
aS=j
goto e
bm:aZ=gL
goto bn
bo:a0=gJ
goto bp
bq:a1=gH
goto br
bs:a2=gF
goto bt
bu:a3=gD
goto bv
bw:a4=gB
goto bx
by:a5=gz
goto bz
bA:a6=gx
goto bB
bC:dN=a6
goto bD
bE:a7=dN
goto bF
bG:dO=a5
goto bH
bI:a8=dO
goto bJ
bK:dP=a4
goto bL
bM:a9=dP
goto bN
bO:dQ=a3
goto bP
bQ:ba=dQ
goto bR
bS:dR=a2
goto bT
bU:bb=dR
goto bV
bW:dS=a1
goto bX
bY:bc=dS
goto bZ
b0:dT=a0
goto b1
b2:bd=dT
goto b3
b4:dU=aZ
goto b5
b6:bT=dU
goto b7
a:return 0
aB:b6=Fn35203(m)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
dZ=0
*_i32(a,uint32(b)+96)=dZ
if e==dZ{goto b8
}
E=e
b9: *_i32(a,uint32(b)+32)=E
hh=Fn37997(m,E)
a=m.M
*_i32(a,uint32(b)+36)=hh
ku= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+16)=ku
Fn35315(m,b+40,b+16,b+96)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
hj= *_i32(a,uint32(b)+96)
if 0<hj{goto ca
}
b7= *_i32(a,uint32(b)+40)
al=0
*_i32(a,uint32(b)+236)=al
*_i32(a,uint32(b)+188)=40
*_i32(a,uint32(b)+184)=b+193
*_u16(a,uint32(b)+192)=uint16(al)
*_i32(a,uint32(b)+104)=al
am=b+176
*_i32(a,uint32(am))=b7
if b7==al{goto cb
}
hk=Fn37997(m,b7)
a=m.M
*_i32(a,uint32(am)+4)=hk
cc:hl= *_i32(a,uint32(am))
hm= *_i32(a,uint32(am)+4)
hn=Fn34270(m,b+184,hl,hm,b+104)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
d0=0
hp= *_i32(a,uint32(b)+104)
if hp<=d0{goto cd
}
en=al
eo=d0
ce:h3=int32(*_u8(a,uint32(b)+192))
if h3!=0{goto cf
}
cg:u=Fn34278(m,en)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
if u==0{goto ch
}
v=Fn34278(m,eo)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
if v==0{goto ci
}
ck=0
*_i32(a,uint32(b)+184)=ck
*_i32(a,uint32(b)+176)=ck
bl=Fn35240(m,20633,20634,ck,b+184)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
bm=Fn35240(m,20633,20634,0,b+176)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
cl=0
cm=cl
cn=cl
bn=cl
cj: *_i32(a,uint32(b)+96)=0
ib= *_i32(a,uint32(b)+40)
bo=Fn35658(m,8636814,ib,b+96)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
ap=Fn35666(m,bo,26244195,0,b+96)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
if ap==0{goto ck
}
ie= *_i32(a,uint32(ap)+108)
co=ie
cl:if 0<co{goto cm
}
cD=cm
cE=cn
cn:eL=0
*_i32(a,uint32(b)+172)=eL
at=Fn35666(m,bo,26244208,eL,b+172)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
if at==0{goto co
}
iU= *_i32(a,uint32(at)+108)
cF=iU
cp:if 0<cF{goto cq
}
eQ=cD
cr:i9=Fn35204(m,b+40)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
if i9!=0{goto cs
}
eR=2
ct:bA=eR
bB=eQ
y:if at==0{av=bA
y=bB
z=cE
goto g
}
Fn35641(m,at)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
av=bA
y=bB
z=cE
g:if ap!=0{goto cu
}
cv:if bo!=0{goto cw
}
cx:if av!=0{goto cy
}
cm=y
cn=z
bn=bn+1
goto cj
b:hc= *_i32(a,uint32(g)+176)
*_i32(a,uint32(g)+176)=hc+1
hd= *(*int32)(unsafe.Add(a,_consts[216]))
Fn37808(m,hd)
a=m.M
X=l0
Y=l1
Z=l2
aa=l3
l=g
aH=b
aI=l3
aJ=e
o=ai
c=D
ab=p
t=d
ac=aj
aK=ak
ad=j
goto d
ah:g0=Fn37990(m,e,bW)
a=m.M
if g0==0{g=bW
goto b
}
goto ai
aj:g1=Fn37990(m,e,bX)
a=m.M
if g1==0{g=bX
goto b
}
goto ak
al:g2=Fn37990(m,e,bY)
a=m.M
if g2==0{g=bY
goto b
}
goto am
an:g3=Fn37990(m,e,bZ)
a=m.M
if g3==0{g=bZ
goto b
}
goto ao
ap:g4=Fn37990(m,e,b0)
a=m.M
if g4==0{g=b0
goto b
}
goto aq
ar:g5=Fn37990(m,e,b1)
a=m.M
if g5==0{g=b1
goto b
}
goto as
at:g6=Fn37990(m,e,b2)
a=m.M
if g6==0{g=b2
goto b
}
goto au
av:g7=Fn37990(m,e,b3)
a=m.M
if g7==0{g=b3
goto b
}
goto aw
ax:g8=Fn37990(m,e,b4)
a=m.M
if g8==0{g=b4
goto b
}
goto ay
az:g9=Fn37990(m,e,b5)
a=m.M
if g9==0{g=b5
goto b
}
goto aA
b8:hf=Fn34392(m)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
E=hf
goto b9
h:jt=int32(*_u8(a,uint32(H)+48))
if jt!=0{goto cz
}
cA:e2=0
jw= *_i32(a,uint32(I))
if e2<jw{X=aw
Y=ax
Z=ay
aa=az
l=e2
aH=H
aI=I
aJ=f
o=aA
c=aB
ab=aC
t=aD
ac=aE
aK=aF
ad=aG
goto d
}
Fn35368(m,28251272)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
e3= *(*int32)(unsafe.Add(a,_consts[206]))
if e3!=0{goto cB
}
cC:e4= *(*int32)(unsafe.Add(a,_consts[207]))
if e4==0{goto z
}
jz=Fn37990(m,f,e4)
a=m.M
if jz!=0{goto z
}
n=1
c:if 0<U{goto cD
}
cE:Fn34280(m,W)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
if 0<V{goto cF
}
cG:Fn34280(m,T)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
cR= *_i32(a,uint32(n<<2)+uint32(_consts[206]))
jZ= *_i32(a,uint32(cR)+176)
*_i32(a,uint32(cR)+176)=jZ+1
fj=cR
cH:j0= *(*int32)(unsafe.Add(a,_consts[216]))
Fn37808(m,j0)
a=m.M
X=aw
Y=ax
Z=ay
aa=az
l=fj
aH=H
aI=I
aJ=f
o=aA
c=aB
ab=aC
t=aD
ac=aE
aK=aF
ad=aG
goto d
i:bF=0
aw=l0
ax=l1
ay=l2
az=l3
H=b
I=l3
f=e
T=bF
U=bF
V=bF
aA=ai
aB=D
aC=p
W=bF
aD=d
aE=aj
aF=ak
aG=j
goto h
ca: *_i32(a,uint32(l3))=1
goto i
cb: *_i32(a,uint32(am)+4)=0
goto cc
cd:b8=Fn35203(m)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
b9=c7
ca=c7
cI: *_i32(a,uint32(b)+172)=0
hr= *_i32(a,uint32(b)+184)
be=Fn35658(m,8636814,hr,b+172)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
an=Fn35666(m,be,26244195,0,b+172)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
if an==0{goto cJ
}
hu= *_i32(a,uint32(an)+108)
bf=hu
cK:if 0<bf{goto cL
}
cf=b9
cg=ca
cM:eh=0
*_i32(a,uint32(b)+104)=eh
ao=Fn35666(m,be,26244208,eh,b+104)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
if ao==0{goto cN
}
hU= *_i32(a,uint32(ao)+108)
ch=hU
cO:if 0<ch{goto cP
}
cj=cg
cQ:hY=Fn35204(m,b+184)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
if ao!=0{goto cR
}
cS:if an!=0{goto cT
}
cU:if be!=0{goto cV
}
cW:if hY!=0{b9=cf
ca=cj
goto cI
}
em=4
en=cj<<(uint(em)%32)
eo=cf<<(uint(em)%32)
goto ce
cJ:bf=0
goto cK
cL:d1=b9
cb=0
cX:d2=d1+1
cc=Fn35653(m,an,cb,0,b+172)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
hw=Fn35656(m,cc,0,b+168,b+172)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if b8!=0{goto cY
}
ed=d2
cZ:if cc!=0{goto c0
}
c1:ee=1
ef=ed+ee
eg=cb+ee
if eg!=bf{d1=ef
cb=eg
goto cX
}
cf=ef
cg=bf+ca
goto cM
cY: *_i32(a,uint32(b)+100)=hw
h=b+104
F= *_i32(a,uint32(b)+168)
hy=8
*_u16(a,uint32(h)+4)=uint16(hy)
*_i32(a,uint32(h))=26254004
bg= *_i32(a,uint32(b+100))
if bg==0{goto c2
}
if F< -1{goto j
}
if 0&base.B2i32(F== -1)!=0{goto j
}
if F== -1{goto c3
}
hA=int32(*_u16(a,uint32(bg+F<<1)))
if hA!=0{goto j
}
K=F
bh=8
A:if K<=1023{goto c4
}
*_i32(a,uint32(h)+8)=K
d3=bh| -32
c5: *_i32(a,uint32(h)+16)=bg
*_u16(a,uint32(h)+4)=uint16(d3)
*_i32(a,uint32(h)+12)=K+1
B:hE= *_i32(a,uint32(b8))
d4=Fn35250(m,hE,h)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
if d4==0{goto c6
}
G=d4
bi=0
c7:d5=int32(*_u16(a,uint32(G)+4))
if d5&1!=0{goto c8
}
d6=int32(*_u16(a,uint32(b)+108))
if d6&1!=0{goto k
}
hH= *_i32(a,uint32(G)+8)
d7=base.I32_extend16_s(d5)
if d7<0{goto c9
}
cd=d7>>5
da:hI= *_i32(a,uint32(b)+112)
ce=base.I32_extend16_s(d6)
if ce<0{goto db
}
d8=ce>>5
dc:if cd!=d8{goto k
}
hJ= *_i32(a,uint32(b)+120)
if ce&2!=0{goto dd
}
d9=hJ
de:hK= *_i32(a,uint32(G)+16)
hL=int32(*_u16(a,uint32(G)+4))
if hL&2!=0{goto df
}
ea=hK
dg:hM=Fn37983(m,ea,d9,cd<<1)
a=m.M
if hM==0{bj=bi
goto l
}
k:eb=bi+1
hN= *_i32(a,uint32(b8))
ec=Fn35250(m,hN,G)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
if ec!=0{G=ec
bi=eb
goto c7
}
bj=eb
l:hP=Fn35521(m,h)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
hR= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+12)=hR
ed=bj+d2
goto cZ
c2:hz=2
*_u16(a,uint32(h)+4)=uint16(hz)
goto B
c3:if F!= -1{K=F
bh=8
goto A
}
hC=Fn35766(m,bg)
a=m.M
hD=int32(*_u16(a,uint32(h)+4))
K=hC
bh=hD
goto A
j:hB=1
*_u16(a,uint32(h)+4)=uint16(hB)
*_i64(a,uint32(h)+12)=0
goto B
c4:d3=bh&31|K<<5
goto c5
c6:bj=0
goto l
c8:hG=int32(*_u16(a,uint32(b)+108))
if hG&1==0{goto k
}
bj=bi
goto l
c9:cd=hH
goto da
db:d8=hI
goto dc
dd:d9=b+110
goto de
df:ea=G+6
goto dg
c0:Fn35641(m,cc)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
goto c1
cN:ch=0
goto cO
cP:ci=0
ei=cg
dh:bk=Fn35653(m,ao,ci,0,b+104)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
if bk==0{goto di
}
hW= *_i32(a,uint32(bk)+108)
ej=hW
dj:if bk!=0{goto dk
}
dl:ek=ei+ej
el=ci+1
if ch!=el{ci=el
ei=ek
goto dh
}
cj=ek
goto cQ
di:ej=0
goto dj
dk:Fn35641(m,bk)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
goto dl
cR:Fn35641(m,ao)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
goto cS
cT:Fn35641(m,an)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
goto cU
cV:Fn35641(m,be)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
goto cW
cf:h4= *_i32(a,uint32(b)+184)
Fn34280(m,h4)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
goto cg
ch: *_i32(a,uint32(l3))=7
goto i
ci:Fn34280(m,u)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
*_i32(a,uint32(l3))=7
goto i
dm:base.Wasm_trap_unreachable()
for{}
C:if bm!=0{goto dn
}
do:if bl==0{aw=l0
ax=l1
ay=l2
az=l3
H=b
I=l3
f=e
T=cN
U=cO
V=cP
aA=ai
aB=D
aC=p
W=cQ
aD=d
aE=aj
aF=ak
aG=j
goto h
}
Fn35245(m,bl)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
aw=l0
ax=l1
ay=l2
az=l3
H=b
I=l3
f=e
T=cN
U=cO
V=cP
aA=ai
aB=D
aC=p
W=cQ
aD=d
aE=aj
aF=ak
aG=j
goto h
D:if 0<y{goto dp
}
dq:Fn34280(m,u)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
if 0<z{goto dr
}
ds:Fn34280(m,v)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
bE=0
cN=bE
cO=bE
cP=bE
cQ=bE
goto C
E: *_i32(a,uint32(l3))=eX
goto D
F:ji= *_i32(a,uint32(l3))
if 0<ji{goto D
}
cN=v
cO=y
cP=z
cQ=u
goto C
dt:Fn37972(m,u,y,16,22835)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
Fn37972(m,v,z,16,22835)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
eV= *_i32(a,uint32(b)+184)
if 0<eV{eX=eV
goto E
}
eW= *_i32(a,uint32(b)+176)
if 0<eW{eX=eW
goto E
}
goto F
du: *_i32(a,uint32(l3))=7
eT=bx+Q
eU=10
if r==0{bA=eU
bB=eT
goto y
}
Fn35641(m,r)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
bA=eU
bB=eT
goto y
G: *_i32(a,uint32(l3))=7
eS=10
if w==0{av=eS
y=cM
z=as
goto g
}
Fn35641(m,w)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
av=eS
y=cM
z=as
goto g
ck:co=0
goto cl
cm:aq=cm
bp=cn
cp=0
dv:w=Fn35653(m,ap,cp,0,b+96)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
ep=Fn35656(m,w,0,b+172,b+96)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
if w==0{goto dw
}
ii= *_i32(a,uint32(w))
q=ii
dx:if bn!=0{goto dy
}
dz:Fn35252(m,bl,q,q,b+184)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
eq=bp<<4
bq=v+eq
*_i32(a,uint32(bq)+12)=0
x= *_i32(a,uint32(b)+172)
*_i32(a,uint32(bq)+8)=x
*_i32(a,uint32(bq)+4)=ep
*_i32(a,uint32(bq))=q
cq=bp+1
if b6!=0{goto dA
}
as=cq
dB:cu=Fn35656(m,w,1,b+172,b+96)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
P= *_i32(a,uint32(b)+172)
cv=0
*_i32(a,uint32(b)+104)=cv
cw=Fn35749(m,cv,cv,cu,P,E,b+104)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
*_i32(a,uint32(b)+104)=0
if P<cw{goto dC
}
eD=P
dD:bv=Fn34278(m,eD<<1)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
if bv==0{cM=aq
goto G
}
iM=Fn35749(m,bv,cw,cu,P,E,b+104)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
iO= *_i32(a,uint32(b)+104)
if 0<iO{goto dE
}
dF:bw=u+aq<<4
eF=1
*_i32(a,uint32(bw)+12)=eF
iP= *_i32(a,uint32(b)+172)
*_i32(a,uint32(bw)+8)=iP
*_i32(a,uint32(bw)+4)=bv
*_i32(a,uint32(bw))=q
eG=aq+eF
cx=Fn34278(m,6)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
if cx==0{cM=eG
goto G
}
cy=q
cz=cx
eH=3
dG:iR=int32(*_u8(a,uint32(cy)))
*_u16(a,uint32(cz))=uint16(iR)
eI=1
eJ=eH-eI
if eJ!=0{cy=cy+eI
cz=cz+2
eH=eJ
goto dG
}
cA=v+as<<4
*_i64(a,uint32(cA)+8)=4294967299
*_i32(a,uint32(cA)+4)=cx
*_i32(a,uint32(cA))=q
cB=eG
cC=as+1
dH:if w!=0{goto dI
}
dJ:eK=cp+1
if eK!=co{aq=cB
bp=cC
cp=eK
goto dv
}
cD=cB
cE=cC
goto cn
dw:q=0
goto dx
dy:ij=Fn35250(m,bl,q)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
if ij!=0{cB=aq
cC=bp
goto dH
}
goto dz
dA: *_i32(a,uint32(b)+28)=ep
i=b+104
im=8
*_u16(a,uint32(i)+4)=uint16(im)
*_i32(a,uint32(i))=26254004
br= *_i32(a,uint32(b+28))
if br==0{goto dK
}
if x< -1{goto m
}
if 0&base.B2i32(x== -1)!=0{goto m
}
if x== -1{goto dL
}
io=int32(*_u16(a,uint32(br+x<<1)))
if io!=0{goto m
}
L=x
bs=8
H:if L<=1023{goto dM
}
*_i32(a,uint32(i)+8)=L
er=bs| -32
dN: *_i32(a,uint32(i)+16)=br
*_u16(a,uint32(i)+4)=uint16(er)
*_i32(a,uint32(i)+12)=L+1
I:is= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+8)=is
it= *_i32(a,uint32(b6))
es=Fn35250(m,it,i)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if es==0{bu=cq
goto n
}
N=eq+(v+28)
k=es
bt=cq
dO:et=int32(*_u16(a,uint32(k)+4))
ar=base.I32_extend16_s(et)
if et&1!=0{goto dP
}
eu=int32(*_u16(a,uint32(b)+108))
if eu&1!=0{O=ar
goto o
}
iw= *_i32(a,uint32(k)+8)
if ar<0{goto dQ
}
cr=ar>>5
dR:ix= *_i32(a,uint32(b)+112)
cs=base.I32_extend16_s(eu)
if cs<0{goto dS
}
ev=cs>>5
dT:if cr!=ev{O=ar
goto o
}
iy= *_i32(a,uint32(b)+120)
if cs&2!=0{goto dU
}
ew=iy
dV:iz= *_i32(a,uint32(k)+16)
iA=int32(*_u16(a,uint32(k)+4))
if iA&2!=0{goto dW
}
ex=iz
dX:iB=Fn37983(m,ex,ew,cr<<1)
a=m.M
if iB==0{bu=bt
goto n
}
iC=int32(*_u16(a,uint32(k)+4))
O=iC
o:if O&17!=0{ct=0
goto J
}
if O&2!=0{ct=k+6
goto J
}
iD= *_i32(a,uint32(k)+16)
ct=iD
J:iE= *_i32(a,uint32(k)+8)
ey=0
*_i32(a,uint32(N))=ey
*_i32(a,uint32(N-8))=ct
*_i32(a,uint32(N-12))=q
ez=base.I32_extend16_s(O)
if ez<ey{goto dY
}
eA=ez>>5
dZ: *_i32(a,uint32(N-4))=eA
eB=bt+1
iF= *_i32(a,uint32(b6))
eC=Fn35250(m,iF,k)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
if eC!=0{N=N+16
k=eC
bt=eB
goto dO
}
bu=eB
n:iH=Fn35521(m,i)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
as=bu
goto dB
dK:in=2
*_u16(a,uint32(i)+4)=uint16(in)
goto I
dL:if x!= -1{L=x
bs=8
goto H
}
iq=Fn35766(m,br)
a=m.M
ir=int32(*_u16(a,uint32(i)+4))
L=iq
bs=ir
goto H
m:ip=1
*_u16(a,uint32(i)+4)=uint16(ip)
*_i64(a,uint32(i)+12)=0
goto I
dM:er=bs&31|L<<5
goto dN
dP:iv=int32(*_u16(a,uint32(b)+108))
if iv&1==0{O=ar
goto o
}
bu=bt
goto n
dQ:cr=iw
goto dR
dS:ev=ix
goto dT
dU:ew=b+110
goto dV
dW:ex=k+6
goto dX
dY:eA=iE
goto dZ
dC:eD=cw
goto dD
dE:if P<=0{goto K
}
eE=P<<1
if eE==0{goto K
}
base.MemoryCopy(m,bv,cu,eE)
K:goto dF
dI:Fn35641(m,w)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
goto dJ
co:cF=0
goto cp
cq:Q=cD
cG=0
d0:r=Fn35653(m,at,cG,0,b+172)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
if r==0{goto d1
}
iW= *_i32(a,uint32(r))
au=iW
d2:if bn!=0{goto d3
}
d4:Fn35252(m,bm,au,au,b+176)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
if r==0{goto d5
}
i0= *_i32(a,uint32(r)+108)
cH=i0
d6:if cH<=0{bz=Q
goto L
}
R=u+Q<<4
bx=0
d7:cI=Fn35656(m,r,bx,b+168,b+172)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
S= *_i32(a,uint32(b)+168)
cJ=0
*_i32(a,uint32(b)+104)=cJ
cK=Fn35749(m,cJ,cJ,cI,S,E,b+104)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
*_i32(a,uint32(b)+104)=0
if S<cK{goto d8
}
eM=S
d9:by=Fn34278(m,eM<<1)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
if by==0{goto du
}
i4=Fn35749(m,by,cK,cI,S,E,b+104)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
i6= *_i32(a,uint32(b)+104)
if 0<i6{goto ea
}
eb: *_i32(a,uint32(R))=au
eO=1
*_i32(a,uint32(R+12))=eO
i7= *_i32(a,uint32(b)+168)
*_i32(a,uint32(R+8))=i7
*_i32(a,uint32(R+4))=by
cL=bx+eO
if cH!=cL{R=R+16
bx=cL
goto d7
}
bz=cL+Q
L:if r!=0{goto ec
}
ed:eP=cG+1
if eP!=cF{Q=bz
cG=eP
goto d0
}
eQ=bz
goto cr
d1:au=0
goto d2
d3:iX=Fn35250(m,bm,au)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
if iX!=0{bz=Q
goto L
}
goto d4
d5:cH=0
goto d6
d8:eM=cK
goto d9
ea:if S<=0{goto M
}
eN=S<<1
if eN==0{goto M
}
base.MemoryCopy(m,by,cI,eN)
M:goto eb
ec:Fn35641(m,r)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
goto ed
cs:eR=0
goto ct
cu:Fn35641(m,ap)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
goto cv
cw:Fn35641(m,bo)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
goto cx
cy:switch av-3{case 0,1,2,3,4,5,6:goto dm
case 7:goto F
default:goto dt
}
dp:bC=u+12
eY=y
ee:jj=int32(*_u8(a,uint32(bC)))
if jj&1!=0{goto ef
}
eg:eZ=eY-1
if eZ!=0{bC=bC+16
eY=eZ
goto ee
}
goto dq
ef:jk= *_i32(a,uint32(bC-8))
Fn34280(m,jk)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
goto eg
dr:bD=v+12
e0=z
eh:jn=int32(*_u8(a,uint32(bD)))
if jn&1!=0{goto ei
}
ej:e1=e0-1
if e1!=0{bD=bD+16
e0=e1
goto eh
}
goto ds
ei:jo= *_i32(a,uint32(bD-8))
Fn34280(m,jo)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
goto ej
dn:Fn35245(m,bm)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
goto do
cz:ju= *_i32(a,uint32(H)+40)
Fn34280(m,ju)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
goto cA
cB:jy=Fn37990(m,f,e3)
a=m.M
if jy==0{n=0
goto c
}
goto cC
z:e5= *(*int32)(unsafe.Add(a,_consts[208]))
if e5==0{goto ek
}
jA=Fn37990(m,f,e5)
a=m.M
if jA==0{n=2
goto c
}
ek:e6= *(*int32)(unsafe.Add(a,_consts[209]))
if e6==0{goto el
}
jB=Fn37990(m,f,e6)
a=m.M
if jB==0{n=3
goto c
}
el:e7= *(*int32)(unsafe.Add(a,_consts[210]))
if e7==0{goto em
}
jC=Fn37990(m,f,e7)
a=m.M
if jC==0{n=4
goto c
}
em:e8= *(*int32)(unsafe.Add(a,_consts[211]))
if e8==0{goto en
}
jD=Fn37990(m,f,e8)
a=m.M
if jD==0{n=5
goto c
}
en:e9= *(*int32)(unsafe.Add(a,_consts[212]))
if e9==0{goto eo
}
jE=Fn37990(m,f,e9)
a=m.M
if jE==0{n=6
goto c
}
eo:fa= *(*int32)(unsafe.Add(a,_consts[213]))
if fa==0{goto ep
}
jF=Fn37990(m,f,fa)
a=m.M
if jF==0{n=7
goto c
}
ep:fb= *(*int32)(unsafe.Add(a,_consts[214]))
if fb==0{goto eq
}
jG=Fn37990(m,f,fb)
a=m.M
if jG==0{n=8
goto c
}
eq:fc= *(*int32)(unsafe.Add(a,_consts[215]))
if fc==0{goto er
}
jH=Fn37990(m,f,fc)
a=m.M
if jH==0{n=9
goto c
}
er:jI=int32(*(*uint8)(unsafe.Add(a,_consts[217])))
bG= *_i32(a,uint32(jI<<2)+uint32(_consts[206]))
if bG==0{goto N
}
jJ= *_i32(a,uint32(bG)+176)
fd=jJ-1
*_i32(a,uint32(bG)+176)=fd
if fd!=0{goto N
}
Fn35202(m,bG)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
N:s=Fn34278(m,180)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
if s==0{goto es
}
fe=int32(*(*uint8)(unsafe.Add(a,_consts[217])))
*_i32(a,uint32(fe<<2)+uint32(_consts[206]))=s
jO=Fn37985(m,s,f)
a=m.M
*_i32(a,uint32(s)+176)=2
*_i32(a,uint32(s)+172)=V
*_i32(a,uint32(s)+168)=T
*_i32(a,uint32(s)+164)=U
*_i32(a,uint32(s)+160)=W
jP=base.I32_rem_u_s((fe+1)&255,int32(10))
*(*uint8)(unsafe.Add(a,_consts[217]))=uint8(jP)
Fn34999(m,13,22834)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
fj=s
goto cH
es:Fn35206(m,W,U)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
Fn35206(m,T,V)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
*_i32(a,uint32(I))=7
X=aw
Y=ax
Z=ay
aa=az
l=0
aH=H
aI=I
aJ=f
o=aA
c=aB
ab=aC
t=aD
ac=aE
aK=aF
ad=aG
goto d
cD:bH=W+12
ff=U
et:jR=int32(*_u8(a,uint32(bH)))
if jR&1!=0{goto eu
}
ev:fg=ff-1
if fg!=0{bH=bH+16
ff=fg
goto et
}
goto cE
eu:jS= *_i32(a,uint32(bH-8))
Fn34280(m,jS)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
goto ev
cF:bI=T+12
fh=V
ew:jV=int32(*_u8(a,uint32(bI)))
if jV&1!=0{goto ex
}
ey:fi=fh-1
if fi!=0{bI=bI+16
fh=fi
goto ew
}
goto cG
ex:jW= *_i32(a,uint32(bI-8))
Fn34280(m,jW)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
goto ey
aC:fn=j4
goto aD
aE:aM=100
goto aF
aG:fr=o+6
goto aH
aI:bJ=j6
goto aJ
aK:ft=aL
goto aL
aM:cS=ft
goto aN
aO:fx=aM
goto aP
aQ:cT=fx
goto aR
t:if cU<cV{goto u
}
fD= *_i32(a,uint32(c)+12)
if fD== -1{goto u
}
fE=cU
fF=fk+fD<<4
goto aS
aU:Fn35202(m,l)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
goto aV
aW:ke= *_i32(a,uint32(ae))
kf= *_i32(a,uint32(A)+8)
kg= *_i32(a,uint32(A)+4)
fK=base.B2i32(ke==kf-kg)
goto aX
aZ: *_i32(a,uint32(B)+4)=fM
return aU
a0:fP=kq
goto a1
a2:kr= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=kr+c5
goto a3
a4:return 1
}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
