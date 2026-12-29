//go:build !arm64 && !amd64

package p86
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p85"
"math"
"unsafe"
)
func Fn169(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,du,b,dv,n,dw,aX,dx,dy,dz,dA,o,dB,dC,aY,dD int32
var F,aZ,a0,G,a1,a2,dE,a3,a4,dF,dG,dH,dI,dJ,dK,dL int32
var h,a5,d,e,a6,dM,dN,a7,H,dO,dP,a8,dQ,dR,dS,dT int32
var a9,I,dU,dV,ba,dW,dX,bb,dY,J,dZ,d0,bc,K,d1,d2 int32
var d3,bd,L,d4,d5,d6,be,N,d7,d8,O,u,bf,v,P,bg int32
var bh,bi,bj,bk,d9,bl,Q,ea,bm,R,S,k,bn,bo,T,eb int32
var ec,ed,U,w,bp,x,V,bq,br,bs,bt,bu,ee,bv,W,ef int32
var bw,X,Y,l,bx,by,Z,eg,eh,ei,ej,ek,el,em,en,eo int32
var ep,eq,er,es,et,eu,bz,aa,ev,ew,ab,ex,ey,ac,ez,eA int32
var eB,eC,bA,eD,eE,bB,bC,eF,eG,bD,eH,eI,bE,eJ,eK,bF int32
var eL,eM,bG,eN,eO,eP,eQ,bH,eR,bI,eS,eT,eU,eV,bJ,eW int32
var bK,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,bL,fa int32
var fb,y,fc,fd,fe,ff,fg,fh,bM,bN,ad,bO,ae,bP,bQ,fi int32
var bR,bS,bT,bU,bV,bW,fj,fk,fl,bX,fm,fn,fo,fp,fq,fr int32
var fs,ft,fu,fv,fw,fx,z,bY,af,bZ,b0,b1,fy,b2,b3,b4 int32
var ag,ah,fz,fA,b5,fB,fC,fD,b6,fE,fF,fG,fH,fI,fJ,fK int32
var b7,ai,b8,aj,b9,ca,fL,cb,cc,cd,ce,cf,cg,fM,fN,ch int32
var ak,fO,fP,ci,fQ,fR,fS,fT,fU,fV,cj,al,ck,am,cl,cm int32
var fW,cn,co,cp,cq,cr,cs,fX,fY,fZ,f0,ct,f1,cu,cv,f2 int32
var c,f,g,an,cw,ao,f3,ap,f4,f5,cx,f6,aq,cy,cz,cA int32
var cB,cC,cD,f7,ar,f8 int32
var f9,ga,as,gb,gc,at,au,gd,av,cE,cF,cG,cH,ge,aw,gf int64
var gg,ax,ay,gh,az,cI,cJ,cK,cL,cM,cN,gi,cO,aA,gj,gk int64
var aB,aC,gl,aD,cP,cQ,cR,gm,aE,gn,gp,aF,aG,aH,gq,aI int64
var cS,cT,cU,cV,aJ,gr,gs,gt,gu,gv,gw,i,cW,cX,A,gx int64
var gy,B,gz,gA,gB,gC,cY,cZ,p,q,gD,aK,aL,c0,c1,aM int64
var c2,c3,gE,c4,gF,c5,c6,c7,gG,j,c8,c9,C,gH,gI,D int64
var gJ,gK,gL,gM,da,db,r,s,gN,aN,aO,dc,dd,aP,de,df int64
var gO,dg,gP,dh,di,dj,gQ,gR,gS,aQ,gT,gU,gV,gW,gX,gY int64
var aR,dk,E,dl,aS,dm,gZ,g0,g1,dn,do,g2,g3,dp,g4,g5 int64
var g6,g7,g8,g9,ha,hb,aT,hc,hd,aU,aV,he,aW,dq,dr,ds int64
var dt,hf,hg int64
_,_=dF,f4
t=0
du=m.G0
b=du-912
m.G0=b
*_i64(a,uint32(b)+904)=0
if l1==t{goto C
}
if l3==0{h=t
goto c
}
dv= *_i32(a,uint32(l2)+216)
switch dv-1{case 0:goto D
case 1:goto E
case 2:goto F
default:}
dK=Fn376(m)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
h=dK
c:a5=t
d=0
e=t
G:a6=int32(*_u8(a,uint32(l0+d)))
switch a6-65{case 0:goto H
case 1:goto I
default:cu=a6
cv=d
case 3:goto J
case 5:goto K
case 6:goto L
case 7:goto M
case 8:goto N
case 11:goto O
case 12:goto P
case 13:goto Q
case 14:bM=9844351
goto e
case 15:goto f
case 18:goto R
case 19:goto S
case 20:goto T
case 22:goto U
case 23:goto V
case 24:goto W
case 25:goto X
case 27:goto Y
case 32:goto Z
case 34:goto aa
case 35:goto ab
case 36:goto ac
case 38:goto ad
case 39:goto ae
case 40:goto af
case 41:goto ag
case 43:goto ah
case 44:goto ai
case 45:goto aj
case 46:goto ak
case 47:goto al
case 49:goto am
case 50:goto an
case 51:goto ao
case 52:goto ap
case 53:goto aq
case 54:goto ar
case 55:goto as
case 56:goto at
case 57:goto au
}
av:f2=0
*_u8(a,uint32(b)+801)=uint8(f2)
*_u8(a,uint32(b)+800)=uint8(cu)
c=1
f=cv
g=e
b:an= *_i32(a,uint32(b)+904)
if an!=0{goto aw
}
ap=c
ax:f4=Fn13743(m,b+904,ap,0)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
cx= *_i32(a,uint32(b)+904)
f6= *_i32(a,uint32(cx)+16)
aq=ap
cy=cx
cz=f6
ay:if c!=0{goto az
}
aA:cA= *_i32(a,uint32(b)+904)
*_i32(a,uint32(cA)+16)=aq
cB=f+1
if uint32(cB)<uint32(l1){a5=c
d=cB
e=g
goto G
}
cC=0
*_u8(a,uint32(aq+cA)+20)=uint8(cC)
cD=b+904
if l3==cC{ar=cD
goto g
}
Fn377(m,h)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
ar=cD
g:f8= *_i32(a,uint32(ar))
m.G0=b+912
return f8
C:ar=28094516
goto g
F:f9= *_i64(a,uint32(l2)+176)
dH= *_i32(a,uint32(l2)+64)
dI=Fn359(m,f9,dH)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
h=dI
goto c
D:o=Fn376(m)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
*_i64(a,uint32(o)+4)=0
dC= *_i32(a,uint32(l2)+56)
*_i32(a,uint32(o))=dC
aY=Fn11435(m)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
*_i32(a,uint32(o)+12)=aY
F= *_i32(a,uint32(o))
if F<0{goto aB
}
aZ=43
aC: *_i32(a,uint32(b)+768)=aZ
a0=3600
G=base.I32_div_s(F,a0)
a1=31
a2=G>>(uint(a1)%32)
*_i32(a,uint32(b)+772)=G^a2-a2
dE=base.I32_div_s(base.I32_extend16_s(F-G*a0),int32(60))
a3=base.I32_extend16_s(dE)
a4=a3>>(uint(a1)%32)
*_i32(a,uint32(b)+776)=a3^a4-a4
dF=Fn11088(m,aY,9,9091342,b+768)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
h=o
goto c
E:n=Fn376(m)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
*_i32(a,uint32(n)+4)=0
aX= *_i32(a,uint32(l2)+68)
*_i32(a,uint32(n)+8)=aX
dx= *_i32(a,uint32(l2)+56)
*_i32(a,uint32(n))=dx+aX*3600
dy= *_i32(a,uint32(l2)+60)
dz=Fn11471(m,dy)
a=m.M
dA=m.ExcPending
if dA==0{*_i32(a,uint32(n)+12)=dz
h=n
goto c
}
a:return 0
aB:aZ=45
goto aC
Y:ct=d+1
f1=int32(*_u8(a,uint32(l0+ct)))
cu=f1
cv=ct
goto av
T:hg= *_i64(a,uint32(l2)+176)
*_i64(a,uint32(b)+752)=hg
fZ=Fn11086(m,b+800,97,9012999,b+752)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
c=fZ
f=d
g=e
goto b
am:aT= *_i64(a,uint32(l2))
hc= *_i64(a,uint32(l2)+8)
hd= *_i64(a,uint32(l2)+16)
aU=base.I64_rem_s(aT,int64(100))
aV=base.I64_rem_s(aT,int64(400))
if aT&3==0{goto aD
}
aE:ak=9854432
h:he=int64(*_i32(a,uint32(ak+base.I32_wrap_i64(hc)<<2)))
aW=63
dq=aU>>(uint(aW)%64)&100+aU
fO=base.I32_div_u_s(base.I32_wrap_i64(aV>>(uint(aW)%64)&400+aV)&65535,int32(100))
dr=7
ds=base.I64_rem_s(he+(hd+dq+int64(uint64(dq)>>2)-base.I64_extend_i32_u(fO<<1))+6,dr)
dt=ds>>(uint(aW)%64)&dr+ds
if dt<0{goto aF
}
fP= *_i32(a,uint32(base.I32_wrap_i64(dt)<<2)+uint32(_consts[0]))
ci=fP
aG:fQ= *_i32(a,uint32(l2)+8)
fR= *_i32(a,uint32(fQ<<2)+uint32(_consts[1]))
fS= *_i32(a,uint32(l2)+40)
fT= *_i32(a,uint32(l2)+32)
fU= *_i32(a,uint32(l2)+24)
hf= *_i64(a,uint32(l2))
fV= *_i32(a,uint32(l2)+16)
if l3==0{goto aH
}
al= *_i32(a,uint32(h))
ck=3600
am=base.I32_div_s(al,ck)
cl=31
cm=am>>(uint(cl)%32)
fW=base.I32_div_s(base.I32_extend16_s(al-am*ck),int32(60))
cn=base.I32_extend16_s(fW)
co=cn>>(uint(cl)%32)
if al<0{goto aI
}
cp=43
aJ:cq=am^cm-cm
cr=cn^co-co
cs=cp
aK: *_i32(a,uint32(b+748))=cr
*_i32(a,uint32(b+744))=cq
*_i32(a,uint32(b+740))=cs
*_i32(a,uint32(b+736))=fS
*_i32(a,uint32(b+732))=fT
*_i32(a,uint32(b+728))=fU
*_i64(a,uint32(b+720))=hf
*_i32(a,uint32(b)+712)=fR
*_i32(a,uint32(b)+708)=fV
*_i32(a,uint32(b)+704)=ci
fX=Fn11086(m,b+800,97,9091356,b+704)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
c=fX
f=d
g=e
goto b
aa:fG= *_i32(a,uint32(l2)+40)
fH= *_i32(a,uint32(l2)+32)
fI= *_i32(a,uint32(l2)+24)
fJ= *_i32(a,uint32(l2)+16)
fK= *_i32(a,uint32(l2)+8)
hb= *_i64(a,uint32(l2))
if l3==0{goto aL
}
ai= *_i32(a,uint32(h))
b8=3600
aj=base.I32_div_s(ai,b8)
b9=31
ca=aj>>(uint(b9)%32)
fL=base.I32_div_s(base.I32_extend16_s(ai-aj*b8),int32(60))
cb=base.I32_extend16_s(fL)
cc=cb>>(uint(b9)%32)
if ai<0{goto aM
}
cd=43
aN:ce=cb^cc-cc
cf=aj^ca-ca
cg=cd
aO: *_i32(a,uint32(b+692))=ce
*_i32(a,uint32(b+688))=cf
*_i32(a,uint32(b+684))=cg
*_i32(a,uint32(b+680))=fG
*_i32(a,uint32(b+676))=fH
*_i32(a,uint32(b+672))=fI
*_i32(a,uint32(b)+668)=fJ
*_i32(a,uint32(b)+664)=fK
*_i64(a,uint32(b)+656)=hb
fM=Fn11086(m,b+800,97,9091417,b+656)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
c=fM
f=d
g=e
goto b
X:if l3!=0{goto aP
}
b6=0
aQ: *_i32(a,uint32(b)+640)=b6
fE=Fn11086(m,b+800,97,9106399,b+640)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
c=fE
f=d
g=e
goto b
ac:if l3==0{goto aR
}
fq= *_i32(a,uint32(l2)+216)
switch fq-1{case 0:goto aS
case 1:goto aT
case 2:goto aU
default:c=a5
f=d
g=e
goto b
}
S:if l3!=0{goto aV
}
bX=9190804
aW: *_i32(a,uint32(b)+544)=bX
fm=Fn11086(m,b+800,97,8635152,b+544)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
c=fm
f=d
g=e
goto b
e:if l3==0{goto aX
}
ad= *_i32(a,uint32(h))
bO=3600
ae=base.I32_div_s(ad,bO)
bP=31
bQ=ae>>(uint(bP)%32)
fi=base.I32_div_s(base.I32_extend16_s(ad-ae*bO),int32(60))
bR=base.I32_extend16_s(fi)
bS=bR>>(uint(bP)%32)
if ad<0{goto aY
}
bT=43
aZ:bU=ae^bQ-bQ
bV=bR^bS-bS
bW=bT
a0: *_i32(a,uint32(b)+540)=bV
*_i32(a,uint32(b)+536)=bM
*_i32(a,uint32(b)+532)=bU
*_i32(a,uint32(b)+528)=bW
fj=Fn11086(m,b+800,97,9091329,b+528)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
c=fj
f=d
g=e
goto b
f:bM=9362624
goto e
al:if l3==0{goto d
}
y= *_i32(a,uint32(h)+12)
fc=Fn37990(m,y,9320635)
a=m.M
if fc==0{goto d
}
fd=int32(*_u8(a,uint32(y)))
if fd==90{goto a1
}
a2:ff=Fn37990(m,y,9432363)
a=m.M
if ff!=0{goto f
}
d: *_i32(a,uint32(b)+512)=9166412
fg=Fn11086(m,b+800,97,8635152,b+512)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
c=fg
f=d
g=e
goto b
N:if l3!=0{goto a3
}
bL=0
a4: *_i32(a,uint32(b)+496)=bL
fa=Fn11086(m,b+800,97,9106399,b+496)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
c=fa
f=d
g=e
goto b
aq:g9= *_i64(a,uint32(l2)+48)
ha=base.I64_div_s(g9,int64(1000))
*_u32(a,uint32(b)+480)=uint32(ha)
e7=Fn11086(m,b+800,97,9091202,b+480)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
c=e7
f=d
g=e
goto b
ap:g8= *_i64(a,uint32(l2)+48)
*_u32(a,uint32(b)+464)=uint32(g8)
e5=Fn11086(m,b+800,97,9090929,b+464)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
c=e5
f=d
g=e
goto b
an:g7= *_i64(a,uint32(l2)+40)
*_u32(a,uint32(b)+448)=uint32(g7)
e3=Fn11086(m,b+800,97,9091559,b+448)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
c=e3
f=d
g=e
goto b
af:g6= *_i64(a,uint32(l2)+32)
*_u32(a,uint32(b)+432)=uint32(g6)
e1=Fn11086(m,b+800,97,9091559,b+432)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
c=e1
f=d
g=e
goto b
M:g5= *_i64(a,uint32(l2)+24)
*_u32(a,uint32(b)+416)=uint32(g5)
eZ=Fn11086(m,b+800,97,9091559,b+416)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
c=eZ
f=d
g=e
goto b
ae:bJ=12
dp= *_i64(a,uint32(l2)+24)
eW=base.I32_rem_s(base.I32_wrap_i64(dp),bJ)
g4=base.I64_rem_s(dp,int64(12))
if g4==0{goto a5
}
bK=eW
a6: *_i32(a,uint32(b)+400)=bK
eX=Fn11086(m,b+800,97,9091559,b+400)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
c=eX
f=d
g=e
goto b
L:g3= *_i64(a,uint32(l2)+24)
*_u32(a,uint32(b)+384)=uint32(g3)
eU=Fn11086(m,b+800,97,9106399,b+384)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
c=eU
f=d
g=e
goto b
ad:bH=12
do= *_i64(a,uint32(l2)+24)
eR=base.I32_rem_s(base.I32_wrap_i64(do),bH)
g2=base.I64_rem_s(do,int64(12))
if g2==0{goto a7
}
bI=eR
a8: *_i32(a,uint32(b)+368)=bI
eS=Fn11086(m,b+800,97,9106399,b+368)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
c=eS
f=d
g=e
goto b
I:g1= *_i64(a,uint32(l2)+176)
dn=base.I64_rem_s(g1,int64(86400))
if dn< -3600{goto a9
}
bG=36000
ba:eN=base.I32_div_u_s(base.I32_wrap_i64(dn)*10+bG,int32(864))
eO=base.I32_rem_u_s(eN,int32(1000))
*_i32(a,uint32(b)+352)=eO
eP=Fn11086(m,b+800,97,9091202,b+352)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
c=eP
f=d
g=e
goto b
H:g0= *_i64(a,uint32(l2)+24)
if 11<g0{goto bb
}
bF=9255841
bc: *_i32(a,uint32(b)+336)=bF
eL=Fn11086(m,b+800,97,8635152,b+336)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
c=eL
f=d
g=e
goto b
Z:gZ= *_i64(a,uint32(l2)+24)
if 11<gZ{goto bd
}
bE=8783746
be: *_i32(a,uint32(b)+320)=bE
eJ=Fn11086(m,b+800,97,8635152,b+320)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
c=eJ
f=d
g=e
goto b
V:aS= *_i64(a,uint32(l2))
if aS<0{goto bf
}
bD=9510954
bg: *_i32(a,uint32(b)+304)=bD
dm=aS>>63
*_i64(a,uint32(b)+312)=aS^dm-dm
eH=Fn11086(m,b+800,97,8442079,b+304)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
c=eH
f=d
g=e
goto b
as:E= *_i64(a,uint32(l2))
dl=E>>63
*_i64(a,uint32(b)+296)=E^dl-dl
if 9999<E{goto bh
}
bB=9844351
bi:if E<0{goto bj
}
bC=bB
bk: *_i32(a,uint32(b)+288)=bC
eF=Fn11086(m,b+800,97,8442079,b+288)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
c=eF
f=d
g=e
goto b
W:aR= *_i64(a,uint32(l2))
if aR<0{goto bl
}
bA=9844351
bm: *_i32(a,uint32(b)+272)=bA
dk=aR>>63
*_i64(a,uint32(b)+280)=aR^dk-dk
eD=Fn11086(m,b+800,97,8442079,b+272)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
c=eD
f=d
g=e
goto b
at:gX= *_i64(a,uint32(l2))
gY=base.I64_rem_s(gX,int64(100))
*_u32(a,uint32(b)+256)=uint32(gY)
eB=Fn11086(m,b+800,97,9091559,b+256)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
c=eB
f=d
g=e
goto b
O:ab= *_i32(a,uint32(l2))
if ab&3!=0{ac=0
goto i
}
ex=base.I32_rem_s(ab,int32(100))
if ex!=0{ac=1
goto i
}
ey=base.I32_rem_s(ab,int32(400))
ac=base.B2i32(ey==0)
i: *_i32(a,uint32(b)+240)=ac
ez=Fn11086(m,b+800,97,9106399,b+240)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
c=ez
f=d
g=e
goto b
ao:aQ= *_i64(a,uint32(l2))
gT= *_i64(a,uint32(l2)+8)
if aQ&3==0{goto bn
}
bo:aa=9854304
j:gW=int64(*_i32(a,uint32(aa+base.I32_wrap_i64(gT)<<2)))
*_u32(a,uint32(b)+224)=uint32(gW)
ev=Fn11086(m,b+800,97,9106399,b+224)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
c=ev
f=d
g=e
goto b
aj:gS= *_i64(a,uint32(l2)+8)
*_u32(a,uint32(b)+208)=uint32(gS)
et=Fn11086(m,b+800,97,9106399,b+208)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
c=et
f=d
g=e
goto b
P:ep= *_i32(a,uint32(l2)+8)
eq= *_i32(a,uint32(ep<<2)+uint32(_consts[1]))
*_i32(a,uint32(b)+192)=eq
er=Fn11086(m,b+800,97,8635152,b+192)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
c=er
f=d
g=e
goto b
ai:gR= *_i64(a,uint32(l2)+8)
*_u32(a,uint32(b)+176)=uint32(gR)
en=Fn11086(m,b+800,97,9091559,b+176)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
c=en
f=d
g=e
goto b
K:ej= *_i32(a,uint32(l2)+8)
ek= *_i32(a,uint32(ej<<2)+uint32(_consts[2]))
*_i32(a,uint32(b)+160)=ek
el=Fn11086(m,b+800,97,8635152,b+160)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
c=el
f=d
g=e
goto b
ak:if e==0{goto bp
}
bq:gQ= *_i64(a,uint32(b)+784)
*_i64(a,uint32(b)+144)=gQ
eh=Fn11086(m,b+800,97,9012999,b+144)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
c=eh
f=d
g=1
goto b
U:if e==0{goto br
}
bs:gG= *_i64(a,uint32(b)+792)
*_u32(a,uint32(b)+128)=uint32(gG)
ec=Fn11086(m,b+800,97,9091559,b+128)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
c=ec
f=d
g=1
goto b
au:aJ= *_i64(a,uint32(l2))
gr= *_i64(a,uint32(l2)+8)
gs= *_i64(a,uint32(l2)+16)
if aJ&3==0{goto bt
}
bu:N=9854176
k:gv=int64(*_i32(a,uint32(N+base.I32_wrap_i64(gr)<<2)))
gw=gs+gv-1
*_u32(a,uint32(b)+112)=uint32(gw)
d7=Fn11086(m,b+800,97,9106399,b+112)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
c=d7
f=d
g=e
goto b
Q:aE= *_i64(a,uint32(l2))
gn= *_i64(a,uint32(l2)+8)
gp= *_i64(a,uint32(l2)+16)
aF=base.I64_rem_s(aE,int64(100))
aG=base.I64_rem_s(aE,int64(400))
if aE&3==0{goto bv
}
bw:L=9854432
l:aH=7
gq=int64(*_i32(a,uint32(L+base.I32_wrap_i64(gn)<<2)))
aI=63
cS=aF>>(uint(aI)%64)&100+aF
d4=base.I32_div_u_s(base.I32_wrap_i64(aG>>(uint(aI)%64)&400+aG)&65535,int32(100))
cT=base.I64_rem_s(gq+(gp+cS+int64(uint64(cS)>>2)-base.I64_extend_i32_u(d4<<1))+6,aH)
cU=cT>>(uint(aI)%64)&aH+cT
if cU==0{goto bx
}
cV=cU
by: *_u32(a,uint32(b)+96)=uint32(cV)
d5=Fn11086(m,b+800,97,9106399,b+96)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
c=d5
f=d
g=e
goto b
ar:aA= *_i64(a,uint32(l2))
gj= *_i64(a,uint32(l2)+8)
gk= *_i64(a,uint32(l2)+16)
aB=base.I64_rem_s(aA,int64(100))
aC=base.I64_rem_s(aA,int64(400))
if aA&3==0{goto bz
}
bA:K=9854432
m:gl=int64(*_i32(a,uint32(K+base.I32_wrap_i64(gj)<<2)))
aD=63
cP=aB>>(uint(aD)%64)&100+aB
d1=base.I32_div_u_s(base.I32_wrap_i64(aC>>(uint(aD)%64)&400+aC)&65535,int32(100))
cQ=7
cR=base.I64_rem_s(gl+(gk+cP+int64(uint64(cP)>>2)-base.I64_extend_i32_u(d1<<1))+6,cQ)
gm=cR>>(uint(aD)%64)&cQ+cR
*_u32(a,uint32(b)+80)=uint32(gm)
d2=Fn11086(m,b+800,97,9106399,b+80)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
c=d2
f=d
g=e
goto b
R:bb=8828291
cM= *_i64(a,uint32(l2)+16)
cN=10
if uint64(cM-cN)<uint64(cN){J=bb
goto n
}
gi=base.I64_rem_s(cM,int64(10))
cO=gi-1
if 2<uint64(cO){J=bb
goto n
}
dY= *_i32(a,uint32(base.I32_wrap_i64(cO)<<2)+uint32(_consts[3]))
J=dY
n: *_i32(a,uint32(b)+64)=J
dZ=Fn11086(m,b+800,97,8635152,b- -64)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
c=dZ
f=d
g=e
goto b
ah:aw= *_i64(a,uint32(l2))
gf= *_i64(a,uint32(l2)+8)
gg= *_i64(a,uint32(l2)+16)
ax=base.I64_rem_s(aw,int64(100))
ay=base.I64_rem_s(aw,int64(400))
if aw&3==0{goto bB
}
bC:I=9854432
o:gh=int64(*_i32(a,uint32(I+base.I32_wrap_i64(gf)<<2)))
az=63
cI=ax>>(uint(az)%64)&100+ax
dU=base.I32_div_u_s(base.I32_wrap_i64(ay>>(uint(az)%64)&400+ay)&65535,int32(100))
cJ=7
cK=base.I64_rem_s(gh+(gg+cI+int64(uint64(cI)>>2)-base.I64_extend_i32_u(dU<<1))+6,cJ)
cL=cK>>(uint(az)%64)&cJ+cK
if cL<0{goto bD
}
dV= *_i32(a,uint32(base.I32_wrap_i64(cL)<<2)+uint32(_consts[4]))
ba=dV
bE: *_i32(a,uint32(b)+48)=ba
dW=Fn11086(m,b+800,97,8635152,b+48)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
c=dW
f=d
g=e
goto b
ag:ge= *_i64(a,uint32(l2)+16)
*_u32(a,uint32(b)+32)=uint32(ge)
dS=Fn11086(m,b+800,97,9106399,b+32)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
c=dS
f=d
g=e
goto b
J:as= *_i64(a,uint32(l2))
gb= *_i64(a,uint32(l2)+8)
gc= *_i64(a,uint32(l2)+16)
at=base.I64_rem_s(as,int64(100))
au=base.I64_rem_s(as,int64(400))
if as&3==0{goto bF
}
bG:H=9854432
p:gd=int64(*_i32(a,uint32(H+base.I32_wrap_i64(gb)<<2)))
av=63
cE=at>>(uint(av)%64)&100+at
dO=base.I32_div_u_s(base.I32_wrap_i64(au>>(uint(av)%64)&400+au)&65535,int32(100))
cF=7
cG=base.I64_rem_s(gd+(gc+cE+int64(uint64(cE)>>2)-base.I64_extend_i32_u(dO<<1))+6,cF)
cH=cG>>(uint(av)%64)&cF+cG
if cH<0{goto bH
}
dP= *_i32(a,uint32(base.I32_wrap_i64(cH)<<2)+uint32(_consts[0]))
a8=dP
bI: *_i32(a,uint32(b)+16)=a8
dQ=Fn11086(m,b+800,97,8635152,b+16)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
c=dQ
f=d
g=e
goto b
ab:ga= *_i64(a,uint32(l2)+16)
*_u32(a,uint32(b))=uint32(ga)
dM=Fn11086(m,b+800,97,9091559,b)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
c=dM
f=d
g=e
goto b
bF:a7=9854368
if at!=0{H=a7
goto p
}
if au==0{H=a7
goto p
}
goto bG
bH:a8=8707961
goto bI
bB:a9=9854368
if ax!=0{I=a9
goto o
}
if ay==0{I=a9
goto o
}
goto bC
bD:ba=8707961
goto bE
bz:bc=9854368
if aB!=0{K=bc
goto m
}
if aC==0{K=bc
goto m
}
goto bA
bv:bd=9854368
if aF!=0{L=bd
goto l
}
if aG==0{L=bd
goto l
}
goto bw
bx:cV=aH
goto by
bt:be=9854112
gt=base.I64_rem_s(aJ,int64(100))
if gt!=0{N=be
goto k
}
gu=base.I64_rem_s(aJ,int64(400))
if gu==0{N=be
goto k
}
goto bu
br:i= *_i64(a,uint32(l2))
cW= *_i64(a,uint32(l2)+8)
cX= *_i64(a,uint32(l2)+16)
O=b+792
u=b+784
bf=0
A=i&3
if A!=0{v=bf
goto q
}
gx=base.I64_rem_s(i,int64(100))
if gx!=0{v=1
goto q
}
gy=base.I64_rem_s(i,int64(400))
v=base.B2i32(gy==0)
q:B=i-1
if B&3!=0{P=bf
goto r
}
gz=base.I64_rem_s(B,int64(100))
if gz!=0{P=1
goto r
}
gA=base.I64_rem_s(B,int64(400))
P=base.B2i32(gA==0)
r:if A!=0{goto bJ
}
bg=9854112
cY=base.I64_rem_s(i,int64(400))
if cY==0{goto bK
}
bh=9854176
bL:cZ=base.I64_rem_s(i,int64(100))
if cZ!=0{goto bM
}
bi=bh
bN:p=cZ
q=cY
bj=bi
bO:bk=base.I32_wrap_i64(cW)
d9= *_i32(a,uint32(bj+bk<<2))
if A==0{goto bP
}
bQ:Q=9854432
s:gD=int64(*_i32(a,uint32(Q)+4))
aK=63
aL=p>>(uint(aK)%64)&100+p
c0=int64(uint64(aL)>>2)
ea=base.I32_div_u_s(base.I32_wrap_i64(q>>(uint(aK)%64)&400+q)&65535,int32(100))
c1=base.I64_extend_i32_u(ea<<1)
aM=7
c2=base.I64_rem_s(gD+(c0+aL-c1)+aM,aM)
c3=c2>>(uint(aK)%64)&aM+c2
if A==0{goto bR
}
bS:R=9854432
t:S=base.B2i32(2<cW)&v+(d9+base.I32_wrap_i64(cX))
gE=int64(*_i32(a,uint32(R+bk<<2)))
c4=base.I64_rem_s(gE+(aL+cX+c0-c1)+6,int64(7))
if c3==0{goto bT
}
k=base.I32_wrap_i64(c3)
bU:if k<5{goto u
}
if 8-k<S{goto u
}
*_i64(a,uint32(u))=B
bn=0
if base.B2i32(P&base.B2i32(k==6)==bn)&base.B2i32(k!=5)==bn{goto bV
}
*_i64(a,uint32(O))=52
v:gF= *_i64(a,uint32(u))
if i==gF{goto bW
}
bX:goto bs
bJ:gB=base.I64_rem_s(i,int64(100))
gC=base.I64_rem_s(i,int64(400))
p=gB
q=gC
bj=9854176
goto bO
bK:bh=bg
goto bL
bM:bi=bg
goto bN
bP:bl=9854368
if p!=0{Q=bl
goto s
}
if q==0{Q=bl
goto s
}
goto bQ
bR:bm=9854368
if p!=0{R=bm
goto t
}
if q==0{R=bm
goto t
}
goto bS
u: *_i64(a,uint32(u))=i
goto v
bT:k=7
goto bU
bV: *_i64(a,uint32(O))=53
goto v
bW:if v!=0{goto bY
}
bo=365
bZ:c5=c4>>63&7+c4
if c5==0{goto b0
}
T=base.I32_wrap_i64(c5)
b1:if bo-S<4-T{goto b2
}
eb=base.I32_div_s(k+S-T+6,int32(7))
c7=base.I64_extend_i32_s(eb)-base.I64_extend_i32_u(base.B2i32(4<k))
b3: *_i64(a,uint32(O))=c7
goto bX
bY:bo=367
goto bZ
b0:T=7
goto b1
b2:c6=1
*_i64(a,uint32(u))=i+c6
c7=c6
goto b3
bp:j= *_i64(a,uint32(l2))
c8= *_i64(a,uint32(l2)+8)
c9= *_i64(a,uint32(l2)+16)
U=b+792
w=b+784
bp=0
C=j&3
if C!=0{x=bp
goto w
}
gH=base.I64_rem_s(j,int64(100))
if gH!=0{x=1
goto w
}
gI=base.I64_rem_s(j,int64(400))
x=base.B2i32(gI==0)
w:D=j-1
if D&3!=0{V=bp
goto x
}
gJ=base.I64_rem_s(D,int64(100))
if gJ!=0{V=1
goto x
}
gK=base.I64_rem_s(D,int64(400))
V=base.B2i32(gK==0)
x:if C!=0{goto b4
}
bq=9854112
da=base.I64_rem_s(j,int64(400))
if da==0{goto b5
}
br=9854176
b6:db=base.I64_rem_s(j,int64(100))
if db!=0{goto b7
}
bs=br
b8:r=db
s=da
bt=bs
b9:bu=base.I32_wrap_i64(c8)
ee= *_i32(a,uint32(bt+bu<<2))
if C==0{goto ca
}
cb:W=9854432
y:gN=int64(*_i32(a,uint32(W)+4))
aN=63
aO=r>>(uint(aN)%64)&100+r
dc=int64(uint64(aO)>>2)
ef=base.I32_div_u_s(base.I32_wrap_i64(s>>(uint(aN)%64)&400+s)&65535,int32(100))
dd=base.I64_extend_i32_u(ef<<1)
aP=7
de=base.I64_rem_s(gN+(dc+aO-dd)+aP,aP)
df=de>>(uint(aN)%64)&aP+de
if C==0{goto cc
}
cd:X=9854432
z:Y=base.B2i32(2<c8)&x+(ee+base.I32_wrap_i64(c9))
gO=int64(*_i32(a,uint32(X+bu<<2)))
dg=base.I64_rem_s(gO+(aO+c9+dc-dd)+6,int64(7))
if df==0{goto ce
}
l=base.I32_wrap_i64(df)
cf:if l<5{goto A
}
if 8-l<Y{goto A
}
*_i64(a,uint32(w))=D
bx=0
if base.B2i32(V&base.B2i32(l==6)==bx)&base.B2i32(l!=5)==bx{goto cg
}
*_i64(a,uint32(U))=52
B:gP= *_i64(a,uint32(w))
if j==gP{goto ch
}
ci:goto bq
b4:gL=base.I64_rem_s(j,int64(100))
gM=base.I64_rem_s(j,int64(400))
r=gL
s=gM
bt=9854176
goto b9
b5:br=bq
goto b6
b7:bs=bq
goto b8
ca:bv=9854368
if r!=0{W=bv
goto y
}
if s==0{W=bv
goto y
}
goto cb
cc:bw=9854368
if r!=0{X=bw
goto z
}
if s==0{X=bw
goto z
}
goto cd
A: *_i64(a,uint32(w))=j
goto B
ce:l=7
goto cf
cg: *_i64(a,uint32(U))=53
goto B
ch:if x!=0{goto cj
}
by=365
ck:dh=dg>>63&7+dg
if dh==0{goto cl
}
Z=base.I32_wrap_i64(dh)
cm:if by-Y<4-Z{goto cn
}
eg=base.I32_div_s(l+Y-Z+6,int32(7))
dj=base.I64_extend_i32_s(eg)-base.I64_extend_i32_u(base.B2i32(4<l))
co: *_i64(a,uint32(U))=dj
goto ci
cj:by=367
goto ck
cl:Z=7
goto cm
cn:di=1
*_i64(a,uint32(w))=j+di
dj=di
goto co
bn:bz=9854240
gU=base.I64_rem_s(aQ,int64(100))
if gU!=0{aa=bz
goto j
}
gV=base.I64_rem_s(aQ,int64(400))
if gV==0{aa=bz
goto j
}
goto bo
bl:bA=9510599
goto bm
bh:bB=9510954
goto bi
bj:bC=9510599
goto bk
bf:bD=9510599
goto bg
bd:bE=8773210
goto be
bb:bF=9253660
goto bc
a9:bG=900000
goto ba
a7:bI=bH
goto a8
a5:bK=bJ
goto a6
a3:e9= *_i32(a,uint32(h)+8)
bL=e9
goto a4
a1:fe=int32(*_u8(a,uint32(y)+1))
if fe==0{goto d
}
goto a2
aX:bN=0
bU=bN
bV=bN
bW=43
goto a0
aY:bT=45
goto aZ
aV:fl= *_i32(a,uint32(h)+12)
bX=fl
goto aW
aR: *_i32(a,uint32(b)+624)=9320635
fo=Fn11086(m,b+800,97,8635152,b+624)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
c=fo
f=d
g=e
goto b
aS:z= *_i32(a,uint32(h))
bY=3600
af=base.I32_div_s(z,bY)
bZ=31
b0=af>>(uint(bZ)%32)
b1=af^b0-b0
fy=base.I32_div_s(base.I32_extend16_s(z-af*bY),int32(60))
b2=base.I32_extend16_s(fy)
b3=b2>>(uint(bZ)%32)
b4=b2^b3-b3
if z<0{goto cp
}
ag=43
cq:ah=base.I32_rem_s(z,int32(60))
if ah==0{goto cr
}
*_i32(a,uint32(b)+616)=b4
*_i32(a,uint32(b)+612)=b1
*_i32(a,uint32(b)+608)=ag
b5=ah>>31
*_i32(a,uint32(b)+620)=ah^b5-b5
fB=Fn11086(m,b+800,97,9091460,b+608)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
c=fB
f=d
g=e
goto b
aT:fv= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b)+576)=fv
fw=Fn11086(m,b+800,97,8635152,b+576)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
c=fw
f=d
g=e
goto b
aU:fr= *_i32(a,uint32(l2)+64)
fs= *_i32(a,uint32(fr))
*_i32(a,uint32(b)+560)=fs
ft=Fn11086(m,b+800,97,8635152,b+560)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
c=ft
f=d
g=e
goto b
cp:ag=45
goto cq
cr: *_i32(a,uint32(b)+600)=b4
*_i32(a,uint32(b)+596)=b1
*_i32(a,uint32(b)+592)=ag
fz=Fn11086(m,b+800,97,9091448,b+592)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
c=fz
f=d
g=e
goto b
aP:fD= *_i32(a,uint32(h))
b6=fD
goto aQ
aL:b7=0
ce=b7
cf=b7
cg=43
goto aO
aM:cd=45
goto aN
aD:ch=9854368
if aU!=0{ak=ch
goto h
}
if aV==0{ak=ch
goto h
}
goto aE
aF:ci=8707961
goto aG
aH:cj=0
cq=cj
cr=cj
cs=43
goto aK
aI:cp=45
goto aJ
aw:cw= *_i32(a,uint32(an)+16)
ao=cw+c
f3= *_i32(a,uint32(b)+908)
if uint32(ao)<uint32(f3){aq=ao
cy=an
cz=cw
goto ay
}
ap=ao
goto ax
az:base.MemoryCopy(m,cy+cz+20,b+800,c)
goto aA
}
func Fn4506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,dr,b,ds,j,a5,dt,du,dv,dw,dx,dy,dz,dA,a6,a7 int32
var W,a8,s,g,a9,h,i,ba,bb,bc,dB,dC,X,Y,dD,dE int32
var l,dF,dG,dH,c,Z,bd,dI,J,d,n,dJ,f,be,dK,dL int32
var dM,dN,dO,bf,dP,dQ,dR,dS,dT,K,dU,bg,dV,dW,dX,dY int32
var dZ,L,aa,bh,ab,d0,ac,d1,d2,bi,d3,bj,bk,bl,d4,bm int32
var d5,bn,p,d6,d7,e,bo,d8,d9,bp,bq,br,ad,u,ea,ae int32
var bs,af,eb,ag,ec,ed,bt,ee,bu,bv,bw,ef,w,bx,eg,eh int32
var by,bz,bA,ah,bB,ai,bC,aj,ei,ak,ej,ek,bD,el,bE,bF int32
var bG,em,en,al,bH,bI,bJ,eo,ep,eq,am,an,bK,ao,er,ap int32
var es,et,bL,eu,bM,bN,bO,ev,ew,A,bP,ex,ey,bQ,bR,bS int32
var aq,ar,as,bT,at,N,au,bU,av,ez,aw,eA,eB,bV,eC,bW int32
var bX,bY,eD,v,bZ,q,ax,b0,b1,eE,eF,b2,b3,b4,ay,az int32
var b5,b6,b7,x,b8,b9,ca,eG,eH,eI,aA,O,aB,cb,aC,eJ int32
var aD,eK,eL,cc,eM,cd,ce,cf,eN,cg,eO,eP,eQ,eR,ch,aE int32
var aF,ci,aG,P,aH,cj,aI,eS,aJ,eT,eU,ck,eV,cl,cm,cn int32
var eW,eX,B,C,aK,y,eY,Q,R,aL,co,aM,eZ,aN,e0,e1 int32
var cp,e2,cq,cr,cs,e3,ct,e4,S,e5,aO,T,aP,cu,aQ,e6 int32
var aR,e7,e8,cv,e9,cw,cx,cy,fa,aS,cz,aT,fb,aU,fc,fd int32
var cA,fe,cB,cC,cD,ff,fg,k,fh,D,aV,cE,aW,fi,aX,fj int32
var fk,cF,fl,cG,cH,cI,fm,fn,cJ,cK,cL,fo,fp,cM,cN,cO int32
var E,fq,fr,cP,fs,t,ft,fu,cQ,fv,fw,fx,o,r,fy,fz int32
var fA,F,fB,fC,G,fD,cR,cS,cT,cU,fE,fF,fG,H,fH,cV int32
var fI,fJ,fK,cW,U,cX,fL,cY,fM,fN,fO,fP,cZ,fQ,c0,fR int32
var c1,fS,fT,fU,fV,aY,fW,fX,fY,fZ,f0,f1,c2,V,aZ,c3 int32
var a0,f2,a1,f3,f4,c4,f5,c5,c6,c7,c8,f6,I,f7,f8,c9 int32
var f9,ga,gb,gc,da,db,gd,dc,dd,de,a2,df,a3,ge,a4,gf int32
var gg,dg,gh,dh,di,dj,gi,gj,gk,dk,dl,dm,gl int32
var dn,do,dp,dq,gm int64
_,_,_,_,_,_,_,_,_,_,_,_,_=d1,ec,ej,es,eA,eK,eT,e0,e7,fc,fj,f3,gf
z=0
dn=0
dr=m.G0
b=dr-336
m.G0=b
*_i64(a,uint32(b)+232)=dn
*_i64(a,uint32(b)+224)=dn
ds= *(*int32)(unsafe.Add(a,_consts[5]))
j= *_i32(a,uint32(ds)+8)
*_i32(a,uint32(b)+128)=z
*_i32(a,uint32(b)+112)=z
a5= *_i32(a,uint32(l0)+28)
if l3==z{goto J
}
*_i32(a,uint32(b+92))=b+112
*_i32(a,uint32(b+88))=b+128
*_i32(a,uint32(b+84))=b+244
*_i32(a,uint32(b+80))=b+248
*_i32(a,uint32(b)+76)=b+252
*_i32(a,uint32(b)+72)=b+272
*_i32(a,uint32(b)+68)=b+328
*_i32(a,uint32(b)+64)=b+332
dv=Fn11538(m,a5,9599868,b- -64)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if dv== -1{goto d
}
K:dx= *_i32(a,uint32(b)+248)
dy= *_i32(a,uint32(b)+244)
dz=Fn4448(m,dx,dy,j)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz==0{goto L
}
a6= *_i32(a,uint32(b)+128)
if a6!=0{goto M
}
bc= *(*int32)(unsafe.Add(a,_consts[5]))
dB= *_i32(a,uint32(bc)+108)
dC= *_i32(a,uint32(bc)+104)
X=dB
Y=dC
n:dD= *_i32(a,uint32(b)+332)
dE= *_i32(a,uint32(b)+328)
l=Fn4502(m,dD,dE,l2|Y,X)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if l==0{goto N
}
if l3==0{goto O
}
dG=Fn13883(m,8995430)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
c=b+224
Z=dG
P:bd= *_i32(a,uint32(b)+248)
dI= *_i32(a,uint32(b)+244)
J=bd+dI
d=Fn38022(m,20)
a=m.M
if d!=0{goto Q
}
R:n=bd
o:dJ= *_i32(a,uint32(b)+248)
f=Fn38022(m,36)
a=m.M
if f!=0{goto S
}
T:bf=0
*_i32(a,uint32(f)+12)=bf
*_i32(a,uint32(f)+32)=bf
*_i64(a,uint32(f)+24)=0
dP= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(f))=dP
dQ= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(f)+4)=dQ
dR= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(f)+8)=dR
dS= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(f)+16)=dS
dT= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(f)+20)=dT
dp= *(*int64)(unsafe.Add(a,_consts[11]))
if uint64(dp)<=4294967295{goto U
}
V:dq= *(*int64)(unsafe.Add(a,_consts[12]))
if uint64(dq)<=4294967295{goto W
}
X:K=Fn36232(m,l,dJ,J,n,J,d,f)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if f!=0{goto Y
}
Z:if K<= -2{goto aa
}
if 0<=K{goto ab
}
D=J-n
if 0<D{goto ac
}
ad:if d==0{goto g
}
fn= *_i32(a,uint32(d))
if 0<fn{goto ae
}
af:cL= *_i32(a,uint32(d)+16)
if cL!=0{goto ag
}
g:if Z!=0{goto ah
}
ai:if d!=0{goto aj
}
ak:E= *_i32(a,uint32(b)+224)
if E!=0{goto al
}
am: *_i32(a,uint32(b)+228)=0
t= *_i32(a,uint32(b)+232)
if K<= -2{goto an
}
if t!=0{goto ao
}
fG= *(*int32)(unsafe.Add(a,_consts[13]))
H=fG
h: *_i32(a,uint32(l1))=H
fH= *_i32(a,uint32(H)+4)
if fH&64!=0{goto ap
}
cV=262
aq: *_i32(a,uint32(l1)+8)=cV
d:m.G0=b+336
return
J: *_i32(a,uint32(b+60))=b+112
*_i32(a,uint32(b+56))=b+128
*_i32(a,uint32(b+52))=b+244
*_i32(a,uint32(b+48))=b+248
*_i32(a,uint32(b)+44)=b+320
*_i32(a,uint32(b)+40)=b+324
*_i32(a,uint32(b)+36)=b+328
*_i32(a,uint32(b)+32)=b+332
dt=Fn11538(m,a5,9599861,b+32)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt!= -1{goto K
}
goto d
a:return
L: *_i32(a,uint32(l1)+8)=1
goto d
ar: *_i32(a,uint32(b)+16)=base.I32_extend8_s(a9)
Fn13880(m,9030429,b+16)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
goto d
M:a7= *_i32(a,uint32(b)+112)
if a7==0{goto as
}
W=a6
a8=a7
s=27933704
g=z
at:a9=int32(*_u8(a,uint32(W)))
switch a9-98{case 0:goto au
case 1:goto av
case 2:goto aw
default:goto ar
case 5:goto ax
case 7:goto ay
case 8:h=27934020
i=g
goto b
case 10:goto az
case 11:goto aA
case 12:goto aB
case 14:goto aC
case 16:goto aD
case 17:goto aE
case 19:goto aF
case 22:goto aG
case 24:goto aH
}
as:X=27933704
Y=z
goto n
aI:X=h
Y=i
goto n
b:ba=1
bb=a8-ba
if bb!=0{W=W+ba
a8=bb
s=h
g=i
goto at
}
goto aI
aw:h=27933860
i=g
goto b
au:h=27933820
i=g
goto b
aH:h=27934060
i=g
goto b
aD:h=27933704
i=g
goto b
av:h=27933900
i=g
goto b
ax:h=27933940
i=g
goto b
aF:h=27933980
i=g
goto b
aB:h=s
i=g|32
goto b
az:h=s
i=g|16
goto b
aC:h=s
i=g|12
goto b
aE:h=s
i=g|8
goto b
aA:h=s
i=g|4
goto b
aG:h=s
i=g|2
goto b
ay:h=s
i=g|1
goto b
N: *_i32(a,uint32(l1)+8)=2
goto d
O:c=b+232
Z=0
goto P
Q: *_i32(a,uint32(d)+16)=0
do=0
*_i64(a,uint32(d)+8)=do
*_i64(a,uint32(d))=do
goto R
S:be=0
*_i32(a,uint32(f)+12)=be
*_i32(a,uint32(f)+32)=be
*_i64(a,uint32(f)+24)=0
dK= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(f))=dK
dL= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(f)+4)=dL
dM= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(f)+8)=dM
dN= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(f)+16)=dN
dO= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(f)+20)=dO
goto T
U: *_u32(a,uint32(f))=uint32(dp)
goto V
W: *_u32(a,uint32(f)+4)=uint32(dq)
goto X
Y:bg= *_i32(a,uint32(f)+28)
if bg!=0{goto aJ
}
aK:Fn38023(m,f)
a=m.M
goto Z
aJ:Fn38023(m,bg)
a=m.M
goto aK
e:gc= *_i32(a,uint32(d)+12)
da= *_i32(a,uint32(gc))
db= *_i32(a,uint32(b)+248)
if n-db<da{goto aL
}
if uint32(n)<uint32(J){goto aM
}
aN:if d==0{goto p
}
gk= *_i32(a,uint32(d))
if 0<gk{goto aO
}
aP:dm= *_i32(a,uint32(d)+16)
if dm!=0{goto aQ
}
p:n=n+1
goto o
aR:fI=Fn13254(m)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
*_i32(a,uint32(b)+120)=775
*_i32(a,uint32(b)+112)=fI
fK= *_i32(a,uint32(d)+4)
if 0<fK{goto aS
}
aT:c0= *_i32(a,uint32(l)+84)
if c0==0{goto aU
}
fR= *_i32(a,uint32(c0)+8)
c1=fR
aV:if 0<c1{goto aW
}
aX:fV= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+136)=fV
gm= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+128)=gm
aY= *_i32(a,uint32(b)+224)
if aY!=0{goto aY
}
aZ: *_i32(a,uint32(b)+308)=1
*_i32(a,uint32(b)+300)=b+128
*_i32(a,uint32(b)+296)=b+96
fY=Fn12021(m,b+272,b+252)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if fY!=0{goto q
}
f0=int32(*_u8(a,uint32(b)+104))
switch f0{case 0:goto q
default:case 6:goto a0
}
Fn13646(m,b+96)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
a0:c2= *_i32(a,uint32(b)+96)
V= *_i32(a,uint32(c2)+16)
aZ= *_i32(a,uint32(b)+232)
if aZ!=0{goto a1
}
a1=V
a2:f3=Fn13743(m,b+232,a1,0)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
c4= *_i32(a,uint32(b)+232)
f5= *_i32(a,uint32(c4)+16)
c5=a1
c6=f5
c7=c4
a3:if V!=0{goto a4
}
a5:f6= *_i32(a,uint32(b)+232)
*_i32(a,uint32(f6)+16)=c5
I= *_i32(a,uint32(b)+224)
if I!=0{goto a6
}
a7: *_i32(a,uint32(b)+228)=0
Fn13803(m,b+96)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
q:Fn13803(m,b+112)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto e
aa:Fn36266(m,b+128,K,0)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
*_i32(a,uint32(b))=b+128
Fn10898(m,0,2,8632565,b)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto g
ab:dX= *_i32(a,uint32(b)+248)
dY= *_i32(a,uint32(d)+8)
dZ= *_i32(a,uint32(dY))
L=dX+dZ-n
aa= *_i32(a,uint32(b)+232)
if aa!=0{goto a8
}
ac=L
a9:d1=Fn13743(m,b+232,ac,0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
bi= *_i32(a,uint32(b)+232)
d3= *_i32(a,uint32(bi)+16)
bj=ac
bk=d3
bl=bi
ba:if L!=0{goto bb
}
bc:d4= *_i32(a,uint32(b)+232)
*_i32(a,uint32(d4)+16)=bj
if l3!=0{goto aR
}
bm= *_i32(a,uint32(b)+320)
if bm==0{goto e
}
d5= *(*int32)(unsafe.Add(a,_consts[14]))
if d5!=0{goto e
}
bn= *_i32(a,uint32(b)+324)
p=bn+bm
d6= *_i32(a,uint32(b)+244)
d7= *_i32(a,uint32(b)+248)
e=bn
bd:if j==0{goto r
}
bo= *_i32(a,uint32(j)+16)
if bo!=0{goto be
}
bp=2
bq= *_i32(a,uint32(j)+20)
if bq&bp!=0{ad=bp
goto s
}
br=4
if bq&br!=0{ad=br
goto s
}
r:ad=1
s:u=ad
bf:if u==1{goto bg
}
bh:ae= *_i32(a,uint32(c))
if ae!=0{goto bi
}
ag=u
bj:ec=Fn13743(m,c,ag,0)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
bt= *_i32(a,uint32(c))
ee= *_i32(a,uint32(bt)+16)
bu=ag
bv=bt
bw=ee
bk:if u!=0{goto bl
}
bm:ef= *_i32(a,uint32(c))
*_i32(a,uint32(ef)+16)=bu
k=e+u
c:if uint32(p)<=uint32(k){goto e
}
fh= *(*int32)(unsafe.Add(a,_consts[14]))
if fh==0{e=k
goto bd
}
goto e
a8:bh= *_i32(a,uint32(aa)+16)
ab=bh+L
d0= *_i32(a,uint32(b)+236)
if uint32(ab)<uint32(d0){bj=ab
bk=bh
bl=aa
goto ba
}
ac=ab
goto a9
bb:base.MemoryCopy(m,bk+bl+20,n,L)
goto bc
bn:w=e+1
if j==0{goto t
}
bx= *_i32(a,uint32(j)+16)
if bx!=0{goto bo
}
by=2
bz= *_i32(a,uint32(j)+20)
if bz&by!=0{ah=by
goto u
}
bA=4
if bz&bA!=0{ah=bA
goto u
}
t:ah=1
u:bB=ah
bp:if base.B2i32(bB==1)&base.B2i32(w!=p)==0{goto bq
}
al=int32(*_u8(a,uint32(w)))
if 9<=uint32(al-49){goto br
}
bH=0
bI= *_i32(a,uint32(l)+72)
if bI&128!=0{am=bH
goto v
}
bJ= *_i32(a,uint32(l)+84)
if bJ==0{goto i
}
eo= *_i32(a,uint32(bJ)+8)
if eo<=0{goto i
}
if bI&256!=0{goto i
}
ep= *_i32(a,uint32(l)+76)
eq= *_i32(a,uint32(ep)+8)
if eq&128!=0{am=bH
goto v
}
i:am=1
v:if am!=0{goto bs
}
an= *_i32(a,uint32(c))
if an!=0{goto bt
}
ap=2
bu:es=Fn13743(m,c,ap,0)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
bL= *_i32(a,uint32(c))
eu= *_i32(a,uint32(bL)+16)
bM=ap
bN=bL
bO=eu
bv:ev=int32(*_u16(a,uint32(e)))
*_u16(a,uint32(bN+bO)+20)=uint16(ev)
ew= *_i32(a,uint32(c))
*_i32(a,uint32(ew)+16)=bM
k=e+2
goto c
be:if e==0{goto r
}
d8=int32(*_u8(a,uint32(e)))
d9=int32(*_u8(a,uint32(bo+d8)))
u=d9
goto bf
bg:ea=int32(*_u8(a,uint32(e)))
if ea==92{goto bn
}
goto bh
bi:bs= *_i32(a,uint32(ae)+16)
af=bs+u
eb= *_i32(a,uint32(c)+4)
if uint32(af)<uint32(eb){bu=af
bv=ae
bw=bs
goto bk
}
ag=af
goto bj
bl:base.MemoryCopy(m,bv+bw+20,e,u)
goto bm
bo:if w==0{goto t
}
eg=int32(*_u8(a,uint32(w)))
eh=int32(*_u8(a,uint32(bx+eg)))
bB=eh
goto bp
bq:ai= *_i32(a,uint32(c))
if ai==0{goto bw
}
bC= *_i32(a,uint32(ai)+16)
aj=bC+1
ei= *_i32(a,uint32(c)+4)
if uint32(aj)<uint32(ei){bE=ai
bF=aj
bG=bC
goto bx
}
ak=aj
by:ej=Fn13743(m,c,ak,0)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
bD= *_i32(a,uint32(c))
el= *_i32(a,uint32(bD)+16)
bE=bD
bF=ak
bG=el
bx:em=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(bE+bG)+20)=uint8(em)
en= *_i32(a,uint32(c))
*_i32(a,uint32(en)+16)=bF
k=w
goto c
bw:ak=1
goto by
bz:aS= *_i32(a,uint32(c))
if aS==0{goto bA
}
cz= *_i32(a,uint32(aS)+16)
aT=cz+1
fb= *_i32(a,uint32(c)+4)
if uint32(aT)<uint32(fb){cB=aS
cC=aT
cD=cz
goto bB
}
aU=aT
bC:fc=Fn13743(m,c,aU,0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
cA= *_i32(a,uint32(c))
fe= *_i32(a,uint32(cA)+16)
cB=cA
cC=aU
cD=fe
bB:ff=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(cB+cD)+20)=uint8(ff)
fg= *_i32(a,uint32(c))
*_i32(a,uint32(fg)+16)=cC
k=w
goto c
bD:ct=aK<<2
e4= *_i32(a,uint32(d)+8)
S= *_i32(a,uint32(ct+e4))
if S<0{k=y
goto c
}
e5= *_i32(a,uint32(d)+12)
aO= *_i32(a,uint32(e5+ct))
if aO<=S{k=y
goto c
}
if uint32(d6)<uint32(aO){k=y
goto c
}
T=aO-S
aP= *_i32(a,uint32(c))
if aP!=0{goto bE
}
aR=T
bF:e7=Fn13743(m,c,aR,0)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
cv= *_i32(a,uint32(c))
e9= *_i32(a,uint32(cv)+16)
cw=aR
cx=cv
cy=e9
bG:if T!=0{goto bH
}
bI:fa= *_i32(a,uint32(c))
*_i32(a,uint32(fa)+16)=cw
k=y
goto c
j:R=Q-e
aL= *_i32(a,uint32(c))
if aL!=0{goto bJ
}
aN=R
bK:e0=Fn13743(m,c,aN,0)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
cp= *_i32(a,uint32(c))
e2= *_i32(a,uint32(cp)+16)
cq=aN
cr=cp
cs=e2
bL:if R!=0{goto bM
}
bN:e3= *_i32(a,uint32(c))
*_i32(a,uint32(e3)+16)=cq
k=Q
goto c
w:eY= *_i32(a,uint32(d)+4)
if aK<eY{goto bD
}
Q=y
goto j
f:if C<0{Q=B
goto j
}
aK=C
y=B
goto w
bs:eX=int32(*_i8(a,uint32(e)+1))
B=e+2
C=eX-48
goto f
bO:A=e+2
if j==0{goto x
}
bP= *_i32(a,uint32(j)+16)
if bP!=0{goto bP
}
bQ=2
bR= *_i32(a,uint32(j)+20)
if bR&bQ!=0{aq=bQ
goto y
}
bS=4
if bR&bS!=0{aq=bS
goto y
}
x:aq=1
y:ar=aq
bQ:if A==p{goto z
}
if ar!=1{goto z
}
as=int32(*_u8(a,uint32(A)))
if as==39{goto A
}
if as==60{goto A
}
z:bT=A+ar
if uint32(bT)<uint32(p){goto bR
}
at=p
bS:N=at-e
au= *_i32(a,uint32(c))
if au!=0{goto bT
}
aw=N
bU:eA=Fn13743(m,c,aw,0)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
bV= *_i32(a,uint32(c))
eC= *_i32(a,uint32(bV)+16)
bW=aw
bX=bV
bY=eC
bV:if N!=0{goto bW
}
bX:eD= *_i32(a,uint32(c))
*_i32(a,uint32(eD)+16)=bW
k=at
goto c
br:if al==107{goto bO
}
if al!=48{goto bz
}
aK=0
y=e+2
goto w
bt:bK= *_i32(a,uint32(an)+16)
ao=bK+2
er= *_i32(a,uint32(c)+4)
if uint32(ao)<uint32(er){bM=ao
bN=an
bO=bK
goto bv
}
ap=ao
goto bu
bP:if A==0{goto x
}
ex=int32(*_u8(a,uint32(A)))
ey=int32(*_u8(a,uint32(bP+ex)))
ar=ey
goto bQ
A:v=e+3
if uint32(p)<=uint32(v){goto bY
}
if as==60{goto bZ
}
bZ=39
b0:q=v
ax=1
b1:b0=0
if j==b0{goto B
}
b1= *_i32(a,uint32(j)+16)
if b1!=0{goto b2
}
b2=2
b3= *_i32(a,uint32(j)+20)
if b3&b2!=0{ay=b2
goto C
}
b4=4
if b3&b4!=0{ay=b4
goto C
}
B:ay=1
C:az=ay
b3:if az!=1{ch=b0
goto D
}
b5=int32(*_i8(a,uint32(q)))
if b5!=bZ{goto b4
}
b7=q-v
if b7<=0{aF=q
goto k
}
x=q+1
if ax&255!=0{goto b5
}
eQ=Fn36128(m,l,v,q,d)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
B=x
C=eQ
goto f
bR:at=bT
goto bS
bT:bU= *_i32(a,uint32(au)+16)
av=bU+N
ez= *_i32(a,uint32(c)+4)
if uint32(av)<uint32(ez){bW=av
bX=au
bY=bU
goto bV
}
aw=av
goto bU
bW:base.MemoryCopy(m,bX+bY+20,e,N)
goto bX
k:ci=aF+1
if uint32(ci)<uint32(p){goto b6
}
aG=p
b7:P=aG-e
aH= *_i32(a,uint32(c))
if aH!=0{goto b8
}
aJ=P
b9:eT=Fn13743(m,c,aJ,0)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
ck= *_i32(a,uint32(c))
eV= *_i32(a,uint32(ck)+16)
cl=aJ
cm=ck
cn=eV
ca:if P!=0{goto cb
}
cc:eW= *_i32(a,uint32(c))
*_i32(a,uint32(eW)+16)=cl
k=aG
goto c
bY:aF=v
goto k
bZ:bZ=62
goto b0
cd:aF=aE
goto k
D:aE=q+az
if uint32(aE)<uint32(p){q=aE
ax=ch
goto b1
}
goto cd
b2:if q==0{goto B
}
eE=int32(*_u8(a,uint32(q)))
eF=int32(*_u8(a,uint32(b1+eE)))
az=eF
goto b3
b4:if uint32((b5-48)&255)<10{goto ce
}
b6=0
cf:ch=b6
goto D
ce:b6=ax
goto cf
b5:b8=0
b9= *_i32(a,uint32(l)+72)
if b9&128!=0{aA=b8
goto E
}
ca= *_i32(a,uint32(l)+84)
if ca==0{goto l
}
eG= *_i32(a,uint32(ca)+8)
if eG<=0{goto l
}
if b9&256!=0{goto l
}
eH= *_i32(a,uint32(l)+76)
eI= *_i32(a,uint32(eH)+8)
if eI&128!=0{aA=b8
goto E
}
l:aA=1
E:if aA==0{goto cg
}
cg=int32(*_i8(a,uint32(v)))
if b7==1{B=x
C=cg-48
goto f
}
if cg==48{Q=x
goto j
}
eO=Fn37980(m,v,0,10)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
B=x
C=eO
goto f
cg:O=x-e
aB= *_i32(a,uint32(c))
if aB!=0{goto ch
}
aD=O
ci:eK=Fn13743(m,c,aD,0)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
cc= *_i32(a,uint32(c))
eM= *_i32(a,uint32(cc)+16)
cd=aD
ce=cc
cf=eM
cj:if O!=0{goto ck
}
cl:eN= *_i32(a,uint32(c))
*_i32(a,uint32(eN)+16)=cd
k=x
goto c
ch:cb= *_i32(a,uint32(aB)+16)
aC=cb+O
eJ= *_i32(a,uint32(c)+4)
if uint32(aC)<uint32(eJ){cd=aC
ce=aB
cf=cb
goto cj
}
aD=aC
goto ci
ck:base.MemoryCopy(m,ce+cf+20,e,O)
goto cl
b6:aG=ci
goto b7
b8:cj= *_i32(a,uint32(aH)+16)
aI=cj+P
eS= *_i32(a,uint32(c)+4)
if uint32(aI)<uint32(eS){cl=aI
cm=aH
cn=cj
goto ca
}
aJ=aI
goto b9
cb:base.MemoryCopy(m,cm+cn+20,e,P)
goto cc
bJ:co= *_i32(a,uint32(aL)+16)
aM=co+R
eZ= *_i32(a,uint32(c)+4)
if uint32(aM)<uint32(eZ){cq=aM
cr=aL
cs=co
goto bL
}
aN=aM
goto bK
bM:base.MemoryCopy(m,cr+cs+20,e,R)
goto bN
bE:cu= *_i32(a,uint32(aP)+16)
aQ=cu+T
e6= *_i32(a,uint32(c)+4)
if uint32(aQ)<uint32(e6){cw=aQ
cx=aP
cy=cu
goto bG
}
aR=aQ
goto bF
bH:base.MemoryCopy(m,cx+cy+20,S+d7,T)
goto bI
bA:aU=1
goto bC
ac:aV= *_i32(a,uint32(b)+232)
if aV!=0{goto cm
}
aX=D
cn:fj=Fn13743(m,b+232,aX,0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
cF= *_i32(a,uint32(b)+232)
fl= *_i32(a,uint32(cF)+16)
cG=fl
cH=aX
cI=cF
co:if D!=0{goto cp
}
cq:fm= *_i32(a,uint32(b)+232)
*_i32(a,uint32(fm)+16)=cH
goto ad
cm:cE= *_i32(a,uint32(aV)+16)
aW=cE+D
fi= *_i32(a,uint32(b)+236)
if uint32(aW)<uint32(fi){cG=cE
cH=aW
cI=aV
goto co
}
aX=aW
goto cn
cp:base.MemoryCopy(m,cG+cI+20,n,D)
goto cq
ae:cJ= *_i32(a,uint32(d)+8)
if cJ!=0{goto cr
}
cs:cK= *_i32(a,uint32(d)+12)
if cK!=0{goto ct
}
cu: *_i32(a,uint32(d))=0
goto af
cr:Fn38023(m,cJ)
a=m.M
goto cs
ct:Fn38023(m,cK)
a=m.M
goto cu
ag:Fn36221(m,cL)
a=m.M
*_i32(a,uint32(d)+16)=0
goto g
ah:Fn11415(m,Z)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
goto ai
aj:if d==0{goto cv
}
fp= *_i32(a,uint32(d))
if 0<fp{goto cw
}
cx:cO= *_i32(a,uint32(d)+16)
if cO!=0{goto cy
}
cz:Fn38023(m,d)
a=m.M
cv:goto ak
cw:cM= *_i32(a,uint32(d)+8)
if cM!=0{goto cA
}
cB:cN= *_i32(a,uint32(d)+12)
if cN!=0{goto cC
}
cD: *_i32(a,uint32(d))=0
goto cx
cA:Fn38023(m,cM)
a=m.M
goto cB
cC:Fn38023(m,cN)
a=m.M
goto cD
cy:Fn36221(m,cO)
a=m.M
*_i32(a,uint32(d)+16)=0
goto cz
al:fq=int32(*_u8(a,uint32(E)+4))
if fq&64!=0{goto F
}
fr= *_i32(a,uint32(E))
cP=fr-1
*_i32(a,uint32(E))=cP
if cP!=0{goto F
}
Fn11415(m,E)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
F: *_i32(a,uint32(b)+224)=0
goto am
an:if t==0{goto m
}
ft=int32(*_u8(a,uint32(t)+4))
if ft&64!=0{goto m
}
fu= *_i32(a,uint32(t))
cQ=fu-1
*_i32(a,uint32(t))=cQ
if cQ!=0{goto m
}
Fn11415(m,t)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
m: *_i32(a,uint32(l1)+8)=2
goto d
ao:fw= *_i32(a,uint32(t)+16)
fx=0
*_u8(a,uint32(t+fw)+20)=uint8(fx)
o= *_i32(a,uint32(b)+232)
r= *_i32(a,uint32(o)+16)
fy= *_i32(a,uint32(b)+236)
if uint32(fy)<=uint32(r){goto cE
}
fz=int32(*_u8(a,uint32(o)+4))
if fz&64!=0{goto G
}
fA= *_i32(a,uint32(o))
if fA!=1{goto G
}
F=Fn11467(m,o,1,r,24)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
*_i64(a,uint32(F)+8)=0
*_i32(a,uint32(F)+16)=r
fC= *_i32(a,uint32(F)+4)
*_i32(a,uint32(F)+4)=fC& -513
*_i32(a,uint32(b)+236)=r
H=F
goto h
cE:H=o
goto h
G:G=Fn11462(m,(r+28)&-8)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
*_i32(a,uint32(G)+16)=r
*_i64(a,uint32(G))=94489280513
*_i64(a,uint32(G)+8)=0
cR= *_i32(a,uint32(o)+16)
if uint32(r)<uint32(cR){goto cF
}
cS=cR
cG:cT=cS+1
if cT!=0{goto cH
}
cI:fE=int32(*_u8(a,uint32(o)+4))
if fE&64==0{goto cJ
}
cK: *_i32(a,uint32(b)+236)=r
H=G
goto h
cF:cS=r
goto cG
cH:cU=20
base.MemoryCopy(m,G+cU,o+cU,cT)
goto cI
cJ:fF= *_i32(a,uint32(o))
*_i32(a,uint32(o))=fF-1
goto cK
ap:cV=6
goto aq
aS:cW=0
U=cW
cX=cW
cL:fL= *_i32(a,uint32(d)+8)
cY= *_i32(a,uint32(fL+U))
fM= *_i32(a,uint32(b)+248)
fN= *_i32(a,uint32(d)+12)
fO= *_i32(a,uint32(fN+U))
Fn11572(m,b+112,cY+fM,fO-cY)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
cZ=cX+1
fQ= *_i32(a,uint32(d)+4)
if cZ<fQ{U=U+4
cX=cZ
goto cL
}
goto aT
aU:c1=0
goto aV
aW:fS= *_i32(a,uint32(b)+248)
*_i32(a,uint32(b)+132)=fS
*_i32(a,uint32(b)+140)=d
fT= *_i32(a,uint32(b)+244)
*_i32(a,uint32(b)+136)=fT
*_i32(a,uint32(b)+128)=b+112
Fn36124(m,l,b+128)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto aX
aY:fW= *_i32(a,uint32(aY)+16)
fX=0
*_u8(a,uint32(aY+fW)+20)=uint8(fX)
goto aZ
a1:c3= *_i32(a,uint32(aZ)+16)
a0=c3+V
f2= *_i32(a,uint32(b)+236)
if uint32(a0)<uint32(f2){c5=a0
c6=c3
c7=aZ
goto a3
}
a1=a0
goto a2
a4:c8=20
base.MemoryCopy(m,c6+c7+c8,c2+c8,V)
goto a5
a6:f7=int32(*_u8(a,uint32(I)+4))
if f7&64!=0{goto H
}
f8= *_i32(a,uint32(I))
c9=f8-1
*_i32(a,uint32(I))=c9
if c9!=0{goto H
}
Fn11415(m,I)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
H: *_i32(a,uint32(b)+224)=0
goto a7
aL:if d==0{goto I
}
gd= *_i32(a,uint32(d))
if 0<gd{goto cM
}
cN:de= *_i32(a,uint32(d)+16)
if de!=0{goto cO
}
I:n=db+da
goto o
cM:dc= *_i32(a,uint32(d)+8)
if dc!=0{goto cP
}
cQ:dd= *_i32(a,uint32(d)+12)
if dd!=0{goto cR
}
cS: *_i32(a,uint32(d))=0
goto cN
cP:Fn38023(m,dc)
a=m.M
goto cQ
cR:Fn38023(m,dd)
a=m.M
goto cS
cO:Fn36221(m,de)
a=m.M
*_i32(a,uint32(d)+16)=0
goto I
aM:a2= *_i32(a,uint32(b)+232)
if a2==0{goto cT
}
df= *_i32(a,uint32(a2)+16)
a3=df+1
ge= *_i32(a,uint32(b)+236)
if uint32(a3)<uint32(ge){dh=a2
di=a3
dj=df
goto cU
}
a4=a3
cV:gf=Fn13743(m,b+232,a4,0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
dg= *_i32(a,uint32(b)+232)
gh= *_i32(a,uint32(dg)+16)
dh=dg
di=a4
dj=gh
cU:gi=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(dh+dj)+20)=uint8(gi)
gj= *_i32(a,uint32(b)+232)
*_i32(a,uint32(gj)+16)=di
goto aN
cT:a4=1
goto cV
aO:dk= *_i32(a,uint32(d)+8)
if dk!=0{goto cW
}
cX:dl= *_i32(a,uint32(d)+12)
if dl!=0{goto cY
}
cZ: *_i32(a,uint32(d))=0
goto aP
cW:Fn38023(m,dk)
a=m.M
goto cX
cY:Fn38023(m,dl)
a=m.M
goto cZ
aQ:Fn36221(m,dm)
a=m.M
*_i32(a,uint32(d)+16)=0
goto p
}
func Fn5441(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ce,fM,fN,fO,b,P,fP,cf,Q,cg,fQ,fR,ch,fS,ci,fT int32
var cj,ck,ay,fU,cl,bq,p,fV,fW,cm,q,r,az,cn,co,aA int32
var R,cp,cq,fX,cr,cs,ct,aB,aC,S,br,cu,o,cv,bs,cw int32
var cx,bt,s,bu,T,cy,bv,cz,cA,aD,aE,cB,cC,fY,cD,fZ int32
var cE,f0,f1,f2,f3,f4,bw,bx,f5,aF,by,cF,U,cG,cH,f6 int32
var cI,cJ,cK,bz,f7,cL,bA,cM,cN,f8,f9,ga,gb,gc,c,gd int32
var bB,ge,gf,gg,cO,gh,gi,gj,gk,gl,cP,V,cQ,gm,gn,cR int32
var gp,cS,gq,cT,cU,aG,gr,cV,bC,t,gs,gt,W,cW,gu,gv int32
var cX,gw,cY,gx,cZ,c0,aH,gy,c1,bD,u,gz,gA,c2,c3,gB int32
var X,c4,gC,gD,c5,gE,c6,gF,c7,c8,aI,gG,c9,bE,v,gH int32
var gI,gJ,gK,Y,da,gL,gM,db,gN,dc,gO,dd,de,aJ,gP,df int32
var bF,w,gQ,gR,gS,gT,Z,dg,gU,gV,dh,gW,di,gX,dj,dk int32
var aK,gY,dl,bG,x,gZ,g0,aa,ab,dm,g1,g2,dn,g3,do,g4 int32
var dp,dq,aL,g5,dr,bH,y,g6,g7,z,g8,ds,g9,ha,hb,hc int32
var hd,ac,dt,he,hf,du,hg,dv,hh,dw,dx,aM,hi,dy,bI,A int32
var hj,hk,hl,hm,ad,dz,hn,ho,dA,hp,dB,hq,dC,dD,aN,hr int32
var dE,bJ,B,hs,ae,ht,hu,dF,hv,d,dG,hw,hx,hy,dH,hz int32
var hA,hB,hC,bK,dI,hD,dJ,hE,hF,hG,dK,hH,af,dL,hI,hJ int32
var dM,hK,dN,hL,dO,dP,aO,hM,dQ,bL,C,hN,ag,hO,hP,dR int32
var hQ,n,hR,dS,hS,hT,hU,hV,hW,dT,hX,dU,hY,hZ,h0,dV int32
var h1,ah,dW,h2,h3,dX,h4,dY,h5,dZ,d0,aP,h6,d1,bM,D int32
var h7,h8,h9,d2,ia,ib,ic,id,ie,aQ,ai,ig,ih,d3,ii,d4 int32
var ij,d5,d6,aR,ik,d7,bN,E,il,aj,im,in,io,ip,e,ak int32
var d8,iq,ir,d9,is,ea,it,eb,ec,aS,iu,ed,bO,F,iv,al int32
var iw,ix,iy,iz,f,aT,am,iA,iB,ee,iC,ef,iD,eg,eh,aU int32
var iE,ei,bP,G,iF,an,iG,iH,iI,iJ,g,ao,ej,iK,iL,ek int32
var iM,el,iN,em,en,aV,iO,eo,bQ,H,iP,ap,iQ,iR,iS,iT int32
var h,aq,ep,iU,iV,eq,iW,er,iX,es,et,aW,iY,eu,bR,I int32
var iZ,ar,i0,i1,i2,i3,i,i4,ev,ew,ex,ey,ez,eA,i5,i6 int32
var i7,i8,i9,ja,eB,jb,jc,jd,eC,je,jf,jg,eD,jh,ji,jj int32
var eE,jk,jl,jm,eF,jn,as,eG,jo,jp,eH,jq,eI,jr,eJ,eK int32
var aX,js,eL,bS,J,jt,at,ju,jv,eM,jw,j,jx,eN,jy,jz int32
var jA,jB,jC,jD,jE,eO,jF,jG,jH,eP,jI,au,eQ,jJ,jK,eR int32
var jL,eS,jM,eT,eU,aY,jN,eV,bT,K,jO,jP,aZ,jQ,eW,eX int32
var jR,eY,jS,jT,jU,jV,eZ,jW,av,e0,jX,jY,e1,jZ,e2,j0 int32
var e3,e4,a0,j1,e5,bU,L,j2,j3,j4,e6,j5,j6,j7,j8,e7 int32
var j9,e8,ka,e9,kb,kc,kd,ke,fa,kf,bV,bW,fb,a1,aw,bX int32
var fc,fd,fe,kg,ff,fg,fh,fi,fj,bY,fk,fl,fm,fn,kh,fo int32
var bZ,fp,fq,ki,kj,fr,fs,kk,b0,kl,km,kn,ko,kp,ft,b1 int32
var b2,kq,kr,ks,kt,ku,b3,ax,fu,kv,fv,kw,fw,kx,ky,kz int32
var kA,kB,fx,kC,kD,fy,kE,fz,kF,kG,kH,kI,kJ,kK,fA,fB int32
var kL,kM,kN,k,kO,kP,kQ,kR,kS,kT,kU,kV,kW,kX,kY,kZ int32
var k0,k1,k2,k3,k4,k5,k6,k7,k8 int32
var b4,a2,k9,la,lb,lc,fC,l,a3,a4,a5,N,fD,fE,fF,b5 int64
var b6,O,b7,fG,a6,b8,a7,ld,le,lf,lg,b9,a8,lh,li,lj int64
var lk,ca,a9,ll,lm,ln,lo,cb,ba,lp,lq,lr,ls,cc,bb,lt int64
var lu,lv,lw,fH,bc,lx,ly,lz,lA,fI,bd,lB,lC,lD,lE,fJ int64
var be,lF,lG,bf,lH,lI,bg,lJ,lK,lL,lM,fK,bh,lN,lO,bi int64
var lP,lQ,bj,lR,lS,bk,lT,lU,bl,lV,lW,bm,lX,lY,bn,lZ int64
var l2,l3,l4,cd,l5,fL,bo,l6,l7,l8,l9,bp int64
_,_=f6,i7
ce=0
fM=m.G0
fN=m.G4
if fM-fN<65536{goto aY
}
fO=m.G0
b=fO-112
m.G0=b
*_i32(a,uint32(b)+64)=8511246
P=0
*_i32(a,uint32(b)+60)=P
*_i32(a,uint32(b)+56)=9383465
*_i32(a,uint32(b)+52)=8468567
*_i32(a,uint32(b)+48)=P
*_i32(a,uint32(b)+44)=8454998
*_i32(a,uint32(b)+40)=8455570
*_i32(a,uint32(b)+36)=P
*_i32(a,uint32(b)+32)=9844351
*_i32(a,uint32(b)+28)=8935151
b4=0
*_i64(a,uint32(b)+20)=b4
*_i32(a,uint32(b)+16)=8506380
*_i64(a,uint32(b)+92)=b4
*_i32(a,uint32(b)+88)=8998892
*_i64(a,uint32(b)+80)=b4
*_i32(a,uint32(b)+76)=8661596
*_i32(a,uint32(b)+72)=P
fP= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(b)+68)=fP
cf=196608
if l1==P{q=cf
goto Q
}
Q= *_i32(a,uint32(l1))
a2=1012
cg=0
fQ=int32(*_u8(a,uint32(Q)+8))
if fQ&4!=0{goto aZ
}
ci= *_i32(a,uint32(Q)+16)
fT= *_i32(a,uint32(Q)+12)
cj= *_i32(a,uint32(ci+(fT|base.I32_wrap_i64(a2))<<2))
if cj== -1{bq=cg
goto h
}
ck=cj
a0:ay=ck+ci
la= *_i64(a,uint32(ay)+16)
if la!=a2{goto R
}
fU= *_i32(a,uint32(ay)+24)
if fU!=0{goto R
}
p=ay
S:if p==0{q=cf
goto Q
}
fV=int32(*_u8(a,uint32(p)+8))
if fV==4{goto a1
}
lc=Fn13641(m,p,0)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fC=lc
a2:if fC==0{goto a3
}
cm=196608
a4:q=cm
Q:r= *_i32(a,uint32(l0)+24)
l=int64(*_u32(a,uint32(l0)+28))
if l!=0{goto a5
}
a6:f8=int32(*_u8(a,uint32(l0)+16))
if f8&1!=0{goto a7
}
gb=Fn11470(m,1,24)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
c=gb
a8: *_i64(a,uint32(c)+16)=0
gd=int32(*_u8(a,uint32(l0)+16))
bB=Fn10649(m,gd&1)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
*_i32(a,uint32(c))=bB
if bB==0{goto a9
}
gg=int32(*_u8(a,uint32(l0)+16))
if gg&1!=0{goto ba
}
bb:gk=122
*_u8(a,uint32(l0)+17)=uint8(gk)
*_i32(a,uint32(l0)+4)=c
gl=int32(*_u8(a,uint32(c)+4))
cP=gl&-14|12
*_u8(a,uint32(c)+4)=uint8(cP)
if l1!=0{goto bc
}
eW=q
eX=cP
bd: *_i32(a,uint32(b)+4)=int32(uint32(eX)>>5)&1
jR= *_i32(a,uint32(c))
eY= *_i32(a,uint32(jR))
jS= *_i32(a,uint32(eY)+864)
jT= *_i32(a,uint32(jS)+144)
jU=m.T0[jT].(func(*base.Module,int32,int32,int32)int32)(m,eY,8,b+4)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
if jU!=0{goto be
}
l5=int64(*_u8(a,uint32(l0)+16))
fL=int64(uint64(l5)>>5)&1
if l1==0{bp=fL
goto i
}
av= *_i32(a,uint32(l1))
bo=17
e0=0
jX=int32(*_u8(a,uint32(av)+8))
if jX&4!=0{goto bf
}
e2= *_i32(a,uint32(av)+16)
j0= *_i32(a,uint32(av)+12)
e3= *_i32(a,uint32(e2+(j0|base.I32_wrap_i64(bo))<<2))
if e3== -1{bU=e0
goto j
}
e4=e3
bg:a0=e4+e2
l7= *_i64(a,uint32(a0)+16)
if l7!=bo{goto T
}
j1= *_i32(a,uint32(a0)+24)
if j1!=0{goto T
}
L=a0
U:if L==0{bp=fL
goto i
}
j2=int32(*_u8(a,uint32(L)+8))
if j2==4{goto bh
}
l9=Fn13641(m,L,0)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
bp=l9
i: *_i32(a,uint32(b))=base.B2i32(bp==0)
j4= *_i32(a,uint32(c))
e6= *_i32(a,uint32(j4))
j5= *_i32(a,uint32(e6)+864)
j6= *_i32(a,uint32(j5)+144)
j7=m.T0[j6].(func(*base.Module,int32,int32,int32)int32)(m,e6,201,b)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
if j7!=0{goto bi
}
e8= *_i32(a,uint32(b)+20)
if e8==0{goto V
}
ka= *_i32(a,uint32(c))
e9= *_i32(a,uint32(ka))
kb= *_i32(a,uint32(e9)+864)
kc= *_i32(a,uint32(kb)+144)
kd=m.T0[kc].(func(*base.Module,int32,int32,int32)int32)(m,e9,7,e8)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
if kd==0{goto V
}
fa=0
Fn5440(m,l0,fa,9124145,924)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
k=fa
b:kO= *_i32(a,uint32(b)+24)
if kO!=0{goto bj
}
bk:kR= *_i32(a,uint32(b)+36)
if kR!=0{goto bl
}
bm:kU= *_i32(a,uint32(b)+48)
if kU!=0{goto bn
}
bo:kX= *_i32(a,uint32(b)+60)
if kX!=0{goto bp
}
bq:k0= *_i32(a,uint32(b)+72)
if k0!=0{goto br
}
bs:k3= *_i32(a,uint32(b)+84)
if k3!=0{goto bt
}
bu:k6= *_i32(a,uint32(b)+96)
if k6!=0{goto bv
}
W: *_i32(a,uint32(l0))=23284472
m.G0=b+112
return k
aY:base.Wasm_trap_unreachable()
for{}
h:p=bq
goto S
aZ:k9=int64(*_u32(a,uint32(Q)+20))
if uint64(a2)<uint64(k9){goto bw
}
bx:p=0
goto S
bw:fR= *_i32(a,uint32(Q)+16)
ch=fR+base.I32_wrap_i64(a2)<<4
fS=int32(*_u8(a,uint32(ch)+8))
if fS!=0{bq=ch
goto h
}
goto bx
by:bq=cg
goto h
R:cl= *_i32(a,uint32(ay)+12)
if cl!= -1{ck=cl
goto a0
}
goto by
a1:lb= *_i64(a,uint32(p))
fC=lb
goto a2
a:return 0
a3:cm=131072
goto a4
a5:a3=0
az=ce
bz:cn=int32(*_u8(a,uint32(r+base.I32_wrap_i64(a3))))
if cn!=61{goto bA
}
co=0
a4=a3+1
if uint64(a4)<uint64(l){goto bB
}
b6=a4
cs=co
bC:O=b6
aB=cs
aC=base.I32_wrap_i64(b6)
X:S=base.I32_wrap_i64(a4)
br=S+(az^ -1)
cu=az+r
o=b+16
cv=7
bD:bs= *_i32(a,uint32(o))
if br==0{goto bE
}
cw=int32(*_u8(a,uint32(cu)))
if cw==0{goto bF
}
cx=1
bt=cu+cx
s=bs
bu=br-cx
T=cw
bG:cy=int32(*_u8(a,uint32(s)))
if T!=cy{aD=s
aE=T
goto k
}
if cy==0{aD=s
aE=T
goto k
}
if bu==0{aD=s
aE=T
goto k
}
bv=1
cz=s+bv
cA=int32(*_u8(a,uint32(bt)))
if cA!=0{bt=bt+bv
s=cz
bu=bu-bv
T=cA
goto bG
}
aD=cz
aE=0
k:cB=aD
cC=aE
bH:fY=int32(*_u8(a,uint32(cB)))
cD=cC-fY
bI:if cD!=0{goto Y
}
fZ=int32(*_u8(a,uint32(br+bs)))
if fZ!=0{goto Y
}
cE=o+8
f0= *_i32(a,uint32(cE))
if f0!=0{goto bJ
}
bK:if aB==0{goto bL
}
bw=aC-S
bx=Fn11462(m,bw-aB+1)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
*_i32(a,uint32(o+4))=bx
if bw==0{bz=bx
goto Z
}
aF=bx
by=r+S
cF=bw
bM:U=int32(*_u8(a,uint32(by)))
if U==0{bz=aF
goto Z
}
*_u8(a,uint32(aF))=uint8(U)
cG=1
cH=aF+cG
f6=base.B2i32(U==59)
if U==59{goto bN
}
cI=cG
bO:if U==59{goto bP
}
cJ= -1
bQ:cK=cJ+cF
if cK!=0{aF=cH
by=by+cI
cF=cK
goto bM
}
bz=cH
Z:f7=0
*_u8(a,uint32(bz))=uint8(f7)
bR: *_i32(a,uint32(cE))=1
bS:if uint64(l)<=uint64(O){a6=O
goto aa
}
bA=r+base.I32_wrap_i64(O)
b7=O
bT:cM=int32(*_u8(a,uint32(bA)))
if base.B2i32(5<=uint32(cM-9))&base.B2i32(cM!=32)!=0{a6=b7
goto aa
}
fG=b7+1
if l!=fG{bA=bA+1
b7=fG
goto bT
}
a6=l
aa:b8=a6
cN=base.I32_wrap_i64(a6)
bU:if uint64(b8)<uint64(l){a3=b8
az=cN
goto bz
}
bV:goto a6
bA:if cn==0{goto bV
}
b8=a3+1
cN=az
goto bU
l:if R!= -1{goto bW
}
ct=0
bX:O=N+1
aB=aA
aC=ct
goto X
bB:aA=co
a5=a4
bY:R=base.I32_wrap_i64(a5)
N=a5
bZ:cp=R+r
cq=int32(*_u8(a,uint32(cp)))
if cq==0{goto l
}
if cq==59{goto b0
}
fE=N+1
if uint64(fE)<uint64(l){R=R+1
N=fE
goto bZ
}
fF=a5+1
if uint64(fF)<uint64(l){goto b1
}
b5=fF
b2:O=b5
aB=aA
aC=base.I32_wrap_i64(b5)
goto X
b3:b6=N+2
cs=cr
goto bC
b0:if uint64(l)<=uint64(N+1){goto l
}
fX=int32(*_u8(a,uint32(cp+1)))
if fX!=59{goto l
}
cr=aA+1
fD=N+2
if uint64(l)<=uint64(fD){goto b3
}
aA=cr
a5=fD
goto bY
b1:b5=l
goto b2
bW:ct=R
goto bX
Y:cL=cv-1
if cL!=0{o=o+12
cv=cL
goto bD
}
goto bS
bE:cD=0
goto bI
bF:cB=bs
cC=0
goto bH
bJ:f1= *_i32(a,uint32(o+4))
Fn11415(m,f1)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
goto bK
bL:f3=Fn11472(m,r+S,aC-S)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
*_i32(a,uint32(o+4))=f3
goto bR
bN:cI=2
goto bO
bP:cJ= -2
goto bQ
a7:f9=Fn11492(m,1,24)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
c=f9
goto a8
a9:Fn5440(m,l0,0,9124145,724)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
k=ce
goto b
ba:cO= *_i32(a,uint32(bB))
gh= *_i32(a,uint32(cO)+864)
gi= *_i32(a,uint32(gh)+172)
m.T0[gi].(func(*base.Module,int32))(m,cO)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto bb
m:k=0
goto b
bc:V= *_i32(a,uint32(l1))
a7=2
cQ=0
gm=int32(*_u8(a,uint32(V)+8))
if gm&4!=0{goto b4
}
cS= *_i32(a,uint32(V)+16)
gq= *_i32(a,uint32(V)+12)
cT= *_i32(a,uint32(cS+(gq|base.I32_wrap_i64(a7))<<2))
if cT== -1{bC=cQ
goto n
}
cU=cT
b5:aG=cU+cS
le= *_i64(a,uint32(aG)+16)
if le!=a7{goto ab
}
gr= *_i32(a,uint32(aG)+24)
if gr!=0{goto ab
}
t=aG
ac:if t==0{b9=30
goto ad
}
gs=int32(*_u8(a,uint32(t)+8))
if gs==4{goto b6
}
lg=Fn13641(m,t,0)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
b9=lg
ad: *_i64(a,uint32(b)+8)=b9
W= *_i32(a,uint32(l1))
a8=1000
cW=0
gu=int32(*_u8(a,uint32(W)+8))
if gu&4!=0{goto b7
}
cY= *_i32(a,uint32(W)+16)
gx= *_i32(a,uint32(W)+12)
cZ= *_i32(a,uint32(cY+(gx|base.I32_wrap_i64(a8))<<2))
if cZ== -1{bD=cW
goto o
}
c0=cZ
b8:aH=c0+cY
li= *_i64(a,uint32(aH)+16)
if li!=a8{goto ae
}
gy= *_i32(a,uint32(aH)+24)
if gy!=0{goto ae
}
u=aH
af:if u==0{ca=1
goto ag
}
gz=int32(*_u8(a,uint32(u)+8))
if gz==4{goto b9
}
lk=Fn13641(m,u,0)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
ca=lk
ag:c2=4
c3=int32(*_u8(a,uint32(c)+4))
gB=base.I32_wrap_i64(ca)<<2&c2|c3&251
*_u8(a,uint32(c)+4)=uint8(gB)
X= *_i32(a,uint32(l1))
a9=20
c4=0
gC=int32(*_u8(a,uint32(X)+8))
if gC&c2!=0{goto ca
}
c6= *_i32(a,uint32(X)+16)
gF= *_i32(a,uint32(X)+12)
c7= *_i32(a,uint32(c6+(gF|base.I32_wrap_i64(a9))<<2))
if c7== -1{bE=c4
goto p
}
c8=c7
cb:aI=c8+c6
lm= *_i64(a,uint32(aI)+16)
if lm!=a9{goto ah
}
gG= *_i32(a,uint32(aI)+24)
if gG!=0{goto ah
}
v=aI
ai:if v==0{cb=base.I64_extend_i32_u(int32(uint32(c3)>>3))
goto aj
}
gH=int32(*_u8(a,uint32(v)+8))
if gH==4{goto cc
}
lo=Fn13641(m,v,0)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
cb=lo
aj:gJ=int32(*_u8(a,uint32(c)+4))
gK=base.I32_wrap_i64(cb)<<3&8|gJ&247
*_u8(a,uint32(c)+4)=uint8(gK)
Y= *_i32(a,uint32(l1))
ba=21
da=0
gL=int32(*_u8(a,uint32(Y)+8))
if gL&4!=0{goto cd
}
dc= *_i32(a,uint32(Y)+16)
gO= *_i32(a,uint32(Y)+12)
dd= *_i32(a,uint32(dc+(gO|base.I32_wrap_i64(ba))<<2))
if dd== -1{bF=da
goto q
}
de=dd
ce:aJ=de+dc
lq= *_i64(a,uint32(aJ)+16)
if lq!=ba{goto ak
}
gP= *_i32(a,uint32(aJ)+24)
if gP!=0{goto ak
}
w=aJ
al:if w==0{cc=0
goto am
}
gQ=int32(*_u8(a,uint32(w)+8))
if gQ==4{goto cf
}
ls=Fn13641(m,w,0)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
cc=ls
am:gS=int32(*_u8(a,uint32(c)+4))
gT=gS&254|base.B2i32(cc==1073741824)
*_u8(a,uint32(c)+4)=uint8(gT)
Z= *_i32(a,uint32(l1))
bb=1004
dg=0
gU=int32(*_u8(a,uint32(Z)+8))
if gU&4!=0{goto cg
}
di= *_i32(a,uint32(Z)+16)
gX= *_i32(a,uint32(Z)+12)
dj= *_i32(a,uint32(di+(gX|base.I32_wrap_i64(bb))<<2))
if dj== -1{bG=dg
goto r
}
dk=dj
ch:aK=dk+di
lu= *_i64(a,uint32(aK)+16)
if lu!=bb{goto an
}
gY= *_i32(a,uint32(aK)+24)
if gY!=0{goto an
}
x=aK
ao:if x==0{aa=q
goto ap
}
gZ=int32(*_u8(a,uint32(x)+8))
if gZ==4{goto ci
}
lw=Fn13641(m,x,0)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
fH=lw
cj:if fH==0{aa=q
goto ap
}
aa=q|2
ap:ab= *_i32(a,uint32(l1))
bc=1005
dm=0
g1=int32(*_u8(a,uint32(ab)+8))
if g1&4!=0{goto ck
}
do= *_i32(a,uint32(ab)+16)
g4= *_i32(a,uint32(ab)+12)
dp= *_i32(a,uint32(do+(g4|base.I32_wrap_i64(bc))<<2))
if dp== -1{bH=dm
goto s
}
dq=dp
cl:aL=dq+do
ly= *_i64(a,uint32(aL)+16)
if ly!=bc{goto aq
}
g5= *_i32(a,uint32(aL)+24)
if g5!=0{goto aq
}
y=aL
ar:if y==0{z=aa
goto as
}
g6=int32(*_u8(a,uint32(y)+8))
if g6==4{goto cm
}
lA=Fn13641(m,y,0)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
fI=lA
cn:if fI==0{z=aa
goto as
}
z=aa|256
as:g8= *_i32(a,uint32(c))
ds= *_i32(a,uint32(g8))
g9= *_i32(a,uint32(ds)+864)
ha= *_i32(a,uint32(g9)+144)
hb=m.T0[ha].(func(*base.Module,int32,int32,int32)int32)(m,ds,0,b+8)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if hb!=0{goto co
}
ac= *_i32(a,uint32(l1))
bd=1001
dt=0
he=int32(*_u8(a,uint32(ac)+8))
if he&4!=0{goto cp
}
dv= *_i32(a,uint32(ac)+16)
hh= *_i32(a,uint32(ac)+12)
dw= *_i32(a,uint32(dv+(hh|base.I32_wrap_i64(bd))<<2))
if dw== -1{bI=dt
goto t
}
dx=dw
cq:aM=dx+dv
lC= *_i64(a,uint32(aM)+16)
if lC!=bd{goto at
}
hi= *_i32(a,uint32(aM)+24)
if hi!=0{goto at
}
A=aM
au:if A==0{goto av
}
hj=int32(*_u8(a,uint32(A)+8))
if hj==4{goto cr
}
lE=Fn13641(m,A,0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
fJ=lE
cs:if fJ==0{goto av
}
hl=int32(*_u8(a,uint32(c)+4))
hm=hl|32
*_u8(a,uint32(c)+4)=uint8(hm)
av:ad= *_i32(a,uint32(l1))
be=1014
dz=0
hn=int32(*_u8(a,uint32(ad)+8))
if hn&4!=0{goto ct
}
dB= *_i32(a,uint32(ad)+16)
hq= *_i32(a,uint32(ad)+12)
dC= *_i32(a,uint32(dB+(hq|base.I32_wrap_i64(be))<<2))
if dC== -1{bJ=dz
goto u
}
dD=dC
cu:aN=dD+dB
lG= *_i64(a,uint32(aN)+16)
if lG!=be{goto aw
}
hr= *_i32(a,uint32(aN)+24)
if hr!=0{goto aw
}
B=aN
ax:if B==0{goto c
}
hs=int32(*_u8(a,uint32(B)+8))
if hs==6{goto cv
}
dF=Fn13649(m,B)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if dF==0{goto c
}
d=dF
ay:dG=d+20
hw=Fn10881(m,dG)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if hw!=0{goto c
}
hy= *_i32(a,uint32(c))
dH= *_i32(a,uint32(hy))
hz= *_i32(a,uint32(dH)+864)
hA= *_i32(a,uint32(hz)+144)
hB=m.T0[hA].(func(*base.Module,int32,int32,int32)int32)(m,dH,43,dG)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
bK= *_i32(a,uint32(d)+4)
dI=bK&64
if hB!=0{goto cw
}
if dI!=0{goto c
}
hG= *_i32(a,uint32(d))
dK=hG-1
*_i32(a,uint32(d))=dK
if dK!=0{goto c
}
if bK&128!=0{goto cx
}
Fn11415(m,d)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
c:af= *_i32(a,uint32(l1))
bf=1002
dL=0
hI=int32(*_u8(a,uint32(af)+8))
if hI&4!=0{goto cy
}
dN= *_i32(a,uint32(af)+16)
hL= *_i32(a,uint32(af)+12)
dO= *_i32(a,uint32(dN+(hL|base.I32_wrap_i64(bf))<<2))
if dO== -1{bL=dL
goto v
}
dP=dO
cz:aO=dP+dN
lI= *_i64(a,uint32(aO)+16)
if lI!=bf{goto az
}
hM= *_i32(a,uint32(aO)+24)
if hM!=0{goto az
}
C=aO
aA:if C==0{goto d
}
hN=int32(*_u8(a,uint32(C)+8))
if hN==6{goto cA
}
dR=Fn13649(m,C)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
if dR==0{goto d
}
n=dR
aB:hR= *_i32(a,uint32(c))
dS= *_i32(a,uint32(hR))
hS= *_i32(a,uint32(dS)+864)
hT= *_i32(a,uint32(hS)+144)
hU=m.T0[hT].(func(*base.Module,int32,int32,int32)int32)(m,dS,3,n+20)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
hW= *_i32(a,uint32(n)+4)
dT=hW&64
if hU!=0{goto cB
}
if dT!=0{goto d
}
h0= *_i32(a,uint32(n))
dV=h0-1
*_i32(a,uint32(n))=dV
if dV!=0{goto d
}
Fn11415(m,n)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
d:ah= *_i32(a,uint32(l1))
bg=1003
dW=0
h2=int32(*_u8(a,uint32(ah)+8))
if h2&4!=0{goto cC
}
dY= *_i32(a,uint32(ah)+16)
h5= *_i32(a,uint32(ah)+12)
dZ= *_i32(a,uint32(dY+(h5|base.I32_wrap_i64(bg))<<2))
if dZ== -1{bM=dW
goto w
}
d0=dZ
cD:aP=d0+dY
lK= *_i64(a,uint32(aP)+16)
if lK!=bg{goto aC
}
h6= *_i32(a,uint32(aP)+24)
if h6!=0{goto aC
}
D=aP
aD:if D==0{goto x
}
h7=int32(*_u8(a,uint32(D)+8))
if h7==4{goto cE
}
lM=Fn13641(m,D,0)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
fK=lM
cF:if fK==0{goto x
}
h9= *_i32(a,uint32(c))
d2= *_i32(a,uint32(h9))
ia= *_i32(a,uint32(d2)+864)
ib= *_i32(a,uint32(ia)+144)
ic=m.T0[ib].(func(*base.Module,int32,int32,int32)int32)(m,d2,1,0)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
if ic==0{goto x
}
Fn5440(m,l0,0,9124145,846)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
k=0
goto b
n:t=bC
goto ac
b4:ld=int64(*_u32(a,uint32(V)+20))
if uint64(a7)<uint64(ld){goto cG
}
cH:t=0
goto ac
cG:gn= *_i32(a,uint32(V)+16)
cR=gn+base.I32_wrap_i64(a7)<<4
gp=int32(*_u8(a,uint32(cR)+8))
if gp!=0{bC=cR
goto n
}
goto cH
cI:bC=cQ
goto n
ab:cV= *_i32(a,uint32(aG)+12)
if cV!= -1{cU=cV
goto b5
}
goto cI
b6:lf= *_i64(a,uint32(t))
b9=lf
goto ad
o:u=bD
goto af
b7:lh=int64(*_u32(a,uint32(W)+20))
if uint64(a8)<uint64(lh){goto cJ
}
cK:u=0
goto af
cJ:gv= *_i32(a,uint32(W)+16)
cX=gv+base.I32_wrap_i64(a8)<<4
gw=int32(*_u8(a,uint32(cX)+8))
if gw!=0{bD=cX
goto o
}
goto cK
cL:bD=cW
goto o
ae:c1= *_i32(a,uint32(aH)+12)
if c1!= -1{c0=c1
goto b8
}
goto cL
b9:lj= *_i64(a,uint32(u))
ca=lj
goto ag
p:v=bE
goto ai
ca:ll=int64(*_u32(a,uint32(X)+20))
if uint64(a9)<uint64(ll){goto cM
}
cN:v=0
goto ai
cM:gD= *_i32(a,uint32(X)+16)
c5=gD+base.I32_wrap_i64(a9)<<4
gE=int32(*_u8(a,uint32(c5)+8))
if gE!=0{bE=c5
goto p
}
goto cN
cO:bE=c4
goto p
ah:c9= *_i32(a,uint32(aI)+12)
if c9!= -1{c8=c9
goto cb
}
goto cO
cc:ln= *_i64(a,uint32(v))
cb=ln
goto aj
q:w=bF
goto al
cd:lp=int64(*_u32(a,uint32(Y)+20))
if uint64(ba)<uint64(lp){goto cP
}
cQ:w=0
goto al
cP:gM= *_i32(a,uint32(Y)+16)
db=gM+base.I32_wrap_i64(ba)<<4
gN=int32(*_u8(a,uint32(db)+8))
if gN!=0{bF=db
goto q
}
goto cQ
cR:bF=da
goto q
ak:df= *_i32(a,uint32(aJ)+12)
if df!= -1{de=df
goto ce
}
goto cR
cf:lr= *_i64(a,uint32(w))
cc=lr
goto am
r:x=bG
goto ao
cg:lt=int64(*_u32(a,uint32(Z)+20))
if uint64(bb)<uint64(lt){goto cS
}
cT:x=0
goto ao
cS:gV= *_i32(a,uint32(Z)+16)
dh=gV+base.I32_wrap_i64(bb)<<4
gW=int32(*_u8(a,uint32(dh)+8))
if gW!=0{bG=dh
goto r
}
goto cT
cU:bG=dg
goto r
an:dl= *_i32(a,uint32(aK)+12)
if dl!= -1{dk=dl
goto ch
}
goto cU
ci:lv= *_i64(a,uint32(x))
fH=lv
goto cj
s:y=bH
goto ar
ck:lx=int64(*_u32(a,uint32(ab)+20))
if uint64(bc)<uint64(lx){goto cV
}
cW:y=0
goto ar
cV:g2= *_i32(a,uint32(ab)+16)
dn=g2+base.I32_wrap_i64(bc)<<4
g3=int32(*_u8(a,uint32(dn)+8))
if g3!=0{bH=dn
goto s
}
goto cW
cX:bH=dm
goto s
aq:dr= *_i32(a,uint32(aL)+12)
if dr!= -1{dq=dr
goto cl
}
goto cX
cm:lz= *_i64(a,uint32(y))
fI=lz
goto cn
co:Fn5440(m,l0,0,9124145,779)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
goto m
t:A=bI
goto au
cp:lB=int64(*_u32(a,uint32(ac)+20))
if uint64(bd)<uint64(lB){goto cY
}
cZ:A=0
goto au
cY:hf= *_i32(a,uint32(ac)+16)
du=hf+base.I32_wrap_i64(bd)<<4
hg=int32(*_u8(a,uint32(du)+8))
if hg!=0{bI=du
goto t
}
goto cZ
c0:bI=dt
goto t
at:dy= *_i32(a,uint32(aM)+12)
if dy!= -1{dx=dy
goto cq
}
goto c0
cr:lD= *_i64(a,uint32(A))
fJ=lD
goto cs
u:B=bJ
goto ax
ct:lF=int64(*_u32(a,uint32(ad)+20))
if uint64(be)<uint64(lF){goto c1
}
c2:B=0
goto ax
c1:ho= *_i32(a,uint32(ad)+16)
dA=ho+base.I32_wrap_i64(be)<<4
hp=int32(*_u8(a,uint32(dA)+8))
if hp!=0{bJ=dA
goto u
}
goto c2
c3:bJ=dz
goto u
aw:dE= *_i32(a,uint32(aN)+12)
if dE!= -1{dD=dE
goto cu
}
goto c3
cv:ae= *_i32(a,uint32(B))
ht=int32(*_u8(a,uint32(ae)+4))
if ht&64!=0{d=ae
goto ay
}
hu= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=hu+1
d=ae
goto ay
cw:if dI!=0{goto y
}
hD= *_i32(a,uint32(d))
dJ=hD-1
*_i32(a,uint32(d))=dJ
if dJ!=0{goto y
}
if bK&128!=0{goto c4
}
Fn11415(m,d)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
y:Fn5440(m,l0,0,9124145,797)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
k=0
goto b
c4:Fn38023(m,d)
a=m.M
goto y
cx:Fn38023(m,d)
a=m.M
goto c
v:C=bL
goto aA
cy:lH=int64(*_u32(a,uint32(af)+20))
if uint64(bf)<uint64(lH){goto c5
}
c6:C=0
goto aA
c5:hJ= *_i32(a,uint32(af)+16)
dM=hJ+base.I32_wrap_i64(bf)<<4
hK=int32(*_u8(a,uint32(dM)+8))
if hK!=0{bL=dM
goto v
}
goto c6
c7:bL=dL
goto v
az:dQ= *_i32(a,uint32(aO)+12)
if dQ!= -1{dP=dQ
goto cz
}
goto c7
cA:ag= *_i32(a,uint32(C))
hO=int32(*_u8(a,uint32(ag)+4))
if hO&64!=0{n=ag
goto aB
}
hP= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=hP+1
n=ag
goto aB
cB:if dT!=0{goto aE
}
hX= *_i32(a,uint32(n))
dU=hX-1
*_i32(a,uint32(n))=dU
if dU!=0{goto aE
}
Fn11415(m,n)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
aE:Fn5440(m,l0,0,9124145,817)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
k=0
goto b
x:aQ=0
ai= *_i32(a,uint32(l1))
bh=1006
ig=int32(*_u8(a,uint32(ai)+8))
if ig&4!=0{goto c8
}
d4= *_i32(a,uint32(ai)+16)
ij= *_i32(a,uint32(ai)+12)
d5= *_i32(a,uint32(d4+(ij|base.I32_wrap_i64(bh))<<2))
if d5== -1{bN=aQ
goto z
}
d6=d5
c9:aR=d6+d4
lO= *_i64(a,uint32(aR)+16)
if lO!=bh{goto aF
}
ik= *_i32(a,uint32(aR)+24)
if ik!=0{goto aF
}
E=aR
aG:if E==0{e=aQ
goto A
}
il=int32(*_u8(a,uint32(E)+8))
if il==6{goto da
}
io=Fn13649(m,E)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
e=io
A:ak= *_i32(a,uint32(l1))
bi=1007
d8=0
iq=int32(*_u8(a,uint32(ak)+8))
if iq&4!=0{goto db
}
ea= *_i32(a,uint32(ak)+16)
it= *_i32(a,uint32(ak)+12)
eb= *_i32(a,uint32(ea+(it|base.I32_wrap_i64(bi))<<2))
if eb== -1{bO=d8
goto B
}
ec=eb
dc:aS=ec+ea
lQ= *_i64(a,uint32(aS)+16)
if lQ!=bi{goto aH
}
iu= *_i32(a,uint32(aS)+24)
if iu!=0{goto aH
}
F=aS
aI:if F==0{f=aQ
goto C
}
iv=int32(*_u8(a,uint32(F)+8))
if iv==6{goto dd
}
iy=Fn13649(m,F)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
f=iy
C:aT=0
am= *_i32(a,uint32(l1))
bj=1008
iA=int32(*_u8(a,uint32(am)+8))
if iA&4!=0{goto de
}
ef= *_i32(a,uint32(am)+16)
iD= *_i32(a,uint32(am)+12)
eg= *_i32(a,uint32(ef+(iD|base.I32_wrap_i64(bj))<<2))
if eg== -1{bP=aT
goto D
}
eh=eg
df:aU=eh+ef
lS= *_i64(a,uint32(aU)+16)
if lS!=bj{goto aJ
}
iE= *_i32(a,uint32(aU)+24)
if iE!=0{goto aJ
}
G=aU
aK:if G==0{g=aT
goto E
}
iF=int32(*_u8(a,uint32(G)+8))
if iF==6{goto dg
}
iI=Fn13649(m,G)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
g=iI
E:ao= *_i32(a,uint32(l1))
bk=1009
ej=0
iK=int32(*_u8(a,uint32(ao)+8))
if iK&4!=0{goto dh
}
el= *_i32(a,uint32(ao)+16)
iN= *_i32(a,uint32(ao)+12)
em= *_i32(a,uint32(el+(iN|base.I32_wrap_i64(bk))<<2))
if em== -1{bQ=ej
goto F
}
en=em
di:aV=en+el
lU= *_i64(a,uint32(aV)+16)
if lU!=bk{goto aL
}
iO= *_i32(a,uint32(aV)+24)
if iO!=0{goto aL
}
H=aV
aM:if H==0{h=aT
goto G
}
iP=int32(*_u8(a,uint32(H)+8))
if iP==6{goto dj
}
iS=Fn13649(m,H)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
h=iS
G:aq= *_i32(a,uint32(l1))
bl=1010
ep=0
iU=int32(*_u8(a,uint32(aq)+8))
if iU&4!=0{goto dk
}
er= *_i32(a,uint32(aq)+16)
iX= *_i32(a,uint32(aq)+12)
es= *_i32(a,uint32(er+(iX|base.I32_wrap_i64(bl))<<2))
if es== -1{bR=ep
goto H
}
et=es
dl:aW=et+er
lW= *_i64(a,uint32(aW)+16)
if lW!=bl{goto aN
}
iY= *_i32(a,uint32(aW)+24)
if iY!=0{goto aN
}
I=aW
aO:if I==0{goto dm
}
iZ=int32(*_u8(a,uint32(I)+8))
if iZ==6{goto dn
}
i2=Fn13649(m,I)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
i=i2
I:if e!=0{goto e
}
if f!=0{goto e
}
if g!=0{goto e
}
if h!=0{goto e
}
if i==0{goto f
}
e:i4= *_i32(a,uint32(c))
ev= *_i32(a,uint32(i4))
if e!=0{goto do
}
ew=0
dp:if f!=0{goto dq
}
ex=0
dr:if g!=0{goto ds
}
ey=0
dt:if h!=0{goto du
}
ez=0
dv:if i!=0{goto dw
}
eA=0
dx:i5= *_i32(a,uint32(ev)+864)
i6= *_i32(a,uint32(i5)+184)
i7=m.T0[i6].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,ev,ew,ex,ey,ez,eA)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
if e==0{goto J
}
i9=int32(*_u8(a,uint32(e)+4))
if i9&64!=0{goto J
}
ja= *_i32(a,uint32(e))
eB=ja-1
*_i32(a,uint32(e))=eB
if eB!=0{goto J
}
Fn11415(m,e)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
J:if f==0{goto K
}
jc=int32(*_u8(a,uint32(f)+4))
if jc&64!=0{goto K
}
jd= *_i32(a,uint32(f))
eC=jd-1
*_i32(a,uint32(f))=eC
if eC!=0{goto K
}
Fn11415(m,f)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
K:if g==0{goto L
}
jf=int32(*_u8(a,uint32(g)+4))
if jf&64!=0{goto L
}
jg= *_i32(a,uint32(g))
eD=jg-1
*_i32(a,uint32(g))=eD
if eD!=0{goto L
}
Fn11415(m,g)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
L:if h==0{goto M
}
ji=int32(*_u8(a,uint32(h)+4))
if ji&64!=0{goto M
}
jj= *_i32(a,uint32(h))
eE=jj-1
*_i32(a,uint32(h))=eE
if eE!=0{goto M
}
Fn11415(m,h)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
M:if i==0{goto f
}
jl=int32(*_u8(a,uint32(i)+4))
if jl&64!=0{goto f
}
jm= *_i32(a,uint32(i))
eF=jm-1
*_i32(a,uint32(i))=eF
if eF!=0{goto f
}
Fn11415(m,i)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
f:as= *_i32(a,uint32(l1))
bm=1011
eG=0
jo=int32(*_u8(a,uint32(as)+8))
if jo&4!=0{goto dy
}
eI= *_i32(a,uint32(as)+16)
jr= *_i32(a,uint32(as)+12)
eJ= *_i32(a,uint32(eI+(jr|base.I32_wrap_i64(bm))<<2))
if eJ== -1{bS=eG
goto N
}
eK=eJ
dz:aX=eK+eI
lY= *_i64(a,uint32(aX)+16)
if lY!=bm{goto aP
}
js= *_i32(a,uint32(aX)+24)
if js!=0{goto aP
}
J=aX
aQ:if J==0{goto g
}
jt=int32(*_u8(a,uint32(J)+8))
if jt==6{goto dA
}
eM=Fn13649(m,J)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
if eM==0{goto g
}
j=eM
aR:jx= *_i32(a,uint32(c))
eN= *_i32(a,uint32(jx))
jy= *_i32(a,uint32(eN)+864)
jz= *_i32(a,uint32(jy)+144)
jA=m.T0[jz].(func(*base.Module,int32,int32,int32)int32)(m,eN,35,j+20)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
if jA!=0{goto dB
}
jG=int32(*_u8(a,uint32(j)+4))
if jG&64!=0{goto g
}
jH= *_i32(a,uint32(j))
eP=jH-1
*_i32(a,uint32(j))=eP
if eP!=0{goto g
}
Fn11415(m,j)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
g:au= *_i32(a,uint32(l1))
bn=1013
eQ=0
jJ=int32(*_u8(a,uint32(au)+8))
if jJ&4!=0{goto dC
}
eS= *_i32(a,uint32(au)+16)
jM= *_i32(a,uint32(au)+12)
eT= *_i32(a,uint32(eS+(jM|base.I32_wrap_i64(bn))<<2))
if eT== -1{bT=eQ
goto O
}
eU=eT
dD:aY=eU+eS
l2= *_i64(a,uint32(aY)+16)
if l2!=bn{goto aS
}
jN= *_i32(a,uint32(aY)+24)
if jN!=0{goto aS
}
K=aY
aT:if K==0{aZ=z
goto P
}
jO=int32(*_u8(a,uint32(K)+8))
if jO==4{goto dE
}
l4=Fn13641(m,K,0)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
cd=l4
dF:if cd==0{goto dG
}
if cd== -1{aZ=z
goto P
}
aZ=z|1073741824
P:jQ=int32(*_u8(a,uint32(c)+4))
eW=aZ
eX=jQ
goto bd
w:D=bM
goto aD
cC:lJ=int64(*_u32(a,uint32(ah)+20))
if uint64(bg)<uint64(lJ){goto dH
}
dI:D=0
goto aD
dH:h3= *_i32(a,uint32(ah)+16)
dX=h3+base.I32_wrap_i64(bg)<<4
h4=int32(*_u8(a,uint32(dX)+8))
if h4!=0{bM=dX
goto w
}
goto dI
dJ:bM=dW
goto w
aC:d1= *_i32(a,uint32(aP)+12)
if d1!= -1{d0=d1
goto cD
}
goto dJ
cE:lL= *_i64(a,uint32(D))
fK=lL
goto cF
z:E=bN
goto aG
c8:lN=int64(*_u32(a,uint32(ai)+20))
if uint64(bh)<uint64(lN){goto dK
}
dL:E=0
goto aG
dK:ih= *_i32(a,uint32(ai)+16)
d3=ih+base.I32_wrap_i64(bh)<<4
ii=int32(*_u8(a,uint32(d3)+8))
if ii!=0{bN=d3
goto z
}
goto dL
dM:bN=aQ
goto z
aF:d7= *_i32(a,uint32(aR)+12)
if d7!= -1{d6=d7
goto c9
}
goto dM
da:aj= *_i32(a,uint32(E))
im=int32(*_u8(a,uint32(aj)+4))
if im&64!=0{e=aj
goto A
}
in= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=in+1
e=aj
goto A
B:F=bO
goto aI
db:lP=int64(*_u32(a,uint32(ak)+20))
if uint64(bi)<uint64(lP){goto dN
}
dO:F=0
goto aI
dN:ir= *_i32(a,uint32(ak)+16)
d9=ir+base.I32_wrap_i64(bi)<<4
is=int32(*_u8(a,uint32(d9)+8))
if is!=0{bO=d9
goto B
}
goto dO
dP:bO=d8
goto B
aH:ed= *_i32(a,uint32(aS)+12)
if ed!= -1{ec=ed
goto dc
}
goto dP
dd:al= *_i32(a,uint32(F))
iw=int32(*_u8(a,uint32(al)+4))
if iw&64!=0{f=al
goto C
}
ix= *_i32(a,uint32(al))
*_i32(a,uint32(al))=ix+1
f=al
goto C
D:G=bP
goto aK
de:lR=int64(*_u32(a,uint32(am)+20))
if uint64(bj)<uint64(lR){goto dQ
}
dR:G=0
goto aK
dQ:iB= *_i32(a,uint32(am)+16)
ee=iB+base.I32_wrap_i64(bj)<<4
iC=int32(*_u8(a,uint32(ee)+8))
if iC!=0{bP=ee
goto D
}
goto dR
dS:bP=aT
goto D
aJ:ei= *_i32(a,uint32(aU)+12)
if ei!= -1{eh=ei
goto df
}
goto dS
dg:an= *_i32(a,uint32(G))
iG=int32(*_u8(a,uint32(an)+4))
if iG&64!=0{g=an
goto E
}
iH= *_i32(a,uint32(an))
*_i32(a,uint32(an))=iH+1
g=an
goto E
F:H=bQ
goto aM
dh:lT=int64(*_u32(a,uint32(ao)+20))
if uint64(bk)<uint64(lT){goto dT
}
dU:H=0
goto aM
dT:iL= *_i32(a,uint32(ao)+16)
ek=iL+base.I32_wrap_i64(bk)<<4
iM=int32(*_u8(a,uint32(ek)+8))
if iM!=0{bQ=ek
goto F
}
goto dU
dV:bQ=ej
goto F
aL:eo= *_i32(a,uint32(aV)+12)
if eo!= -1{en=eo
goto di
}
goto dV
dj:ap= *_i32(a,uint32(H))
iQ=int32(*_u8(a,uint32(ap)+4))
if iQ&64!=0{h=ap
goto G
}
iR= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=iR+1
h=ap
goto G
H:I=bR
goto aO
dk:lV=int64(*_u32(a,uint32(aq)+20))
if uint64(bl)<uint64(lV){goto dW
}
dX:I=0
goto aO
dW:iV= *_i32(a,uint32(aq)+16)
eq=iV+base.I32_wrap_i64(bl)<<4
iW=int32(*_u8(a,uint32(eq)+8))
if iW!=0{bR=eq
goto H
}
goto dX
dY:bR=ep
goto H
aN:eu= *_i32(a,uint32(aW)+12)
if eu!= -1{et=eu
goto dl
}
goto dY
dm:i=0
goto I
dn:ar= *_i32(a,uint32(I))
i0=int32(*_u8(a,uint32(ar)+4))
if i0&64!=0{i=ar
goto I
}
i1= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=i1+1
i=ar
goto I
do:ew=e+20
goto dp
dq:ex=f+20
goto dr
ds:ey=g+20
goto dt
du:ez=h+20
goto dv
dw:eA=i+20
goto dx
N:J=bS
goto aQ
dy:lX=int64(*_u32(a,uint32(as)+20))
if uint64(bm)<uint64(lX){goto dZ
}
d0:J=0
goto aQ
dZ:jp= *_i32(a,uint32(as)+16)
eH=jp+base.I32_wrap_i64(bm)<<4
jq=int32(*_u8(a,uint32(eH)+8))
if jq!=0{bS=eH
goto N
}
goto d0
d1:bS=eG
goto N
aP:eL= *_i32(a,uint32(aX)+12)
if eL!= -1{eK=eL
goto dz
}
goto d1
dA:at= *_i32(a,uint32(J))
ju=int32(*_u8(a,uint32(at)+4))
if ju&64!=0{j=at
goto aR
}
jv= *_i32(a,uint32(at))
*_i32(a,uint32(at))=jv+1
j=at
goto aR
dB:Fn5440(m,l0,0,9124145,886)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
jD=int32(*_u8(a,uint32(j)+4))
if jD&64!=0{goto m
}
jE= *_i32(a,uint32(j))
eO=jE-1
*_i32(a,uint32(j))=eO
if eO!=0{goto m
}
Fn11415(m,j)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
k=0
goto b
O:K=bT
goto aT
dC:lZ=int64(*_u32(a,uint32(au)+20))
if uint64(bn)<uint64(lZ){goto d2
}
d3:K=0
goto aT
d2:jK= *_i32(a,uint32(au)+16)
eR=jK+base.I32_wrap_i64(bn)<<4
jL=int32(*_u8(a,uint32(eR)+8))
if jL!=0{bT=eR
goto O
}
goto d3
d4:bT=eQ
goto O
aS:eV= *_i32(a,uint32(aY)+12)
if eV!= -1{eU=eV
goto dD
}
goto d4
dE:l3= *_i64(a,uint32(K))
cd=l3
goto dF
dG:aZ=z|64
goto P
be:eZ=0
Fn5440(m,l0,eZ,9124145,911)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
k=eZ
goto b
j:L=bU
goto U
bf:l6=int64(*_u32(a,uint32(av)+20))
if uint64(bo)<uint64(l6){goto d5
}
d6:L=0
goto U
d5:jY= *_i32(a,uint32(av)+16)
e1=jY+base.I32_wrap_i64(bo)<<4
jZ=int32(*_u8(a,uint32(e1)+8))
if jZ!=0{bU=e1
goto j
}
goto d6
d7:bU=e0
goto j
T:e5= *_i32(a,uint32(a0)+12)
if e5!= -1{e4=e5
goto bg
}
goto d7
bh:l8= *_i64(a,uint32(L))
bp=l8
goto i
bi:e7=0
Fn5440(m,l0,e7,9124145,918)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
k=e7
goto b
V:bV= *_i32(a,uint32(b)+44)
bW= *_i32(a,uint32(b)+32)
fb= *_i32(a,uint32(b)+56)
if fb!=0{goto d8
}
fq=3306
d9:if bV!=0{goto ea
}
fs=0
eb:kk= *_i32(a,uint32(l0)+8)
if kk!=0{goto aU
}
b0= *_i32(a,uint32(b)+80)
if b0==0{goto aU
}
kl=int32(*_u8(a,uint32(l0)+16))
if kl&1!=0{goto ec
}
ko=Fn11471(m,b0)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
ft=ko
ed: *_i32(a,uint32(l0)+8)=ft
aU:b1= *_i32(a,uint32(l0)+12)
if b1!=0{ax=b1
goto aV
}
b2= *_i32(a,uint32(b)+92)
if b2==0{ax=b1
goto aV
}
kq=int32(*_u8(a,uint32(l0)+16))
if kq&1!=0{goto ee
}
kt=Fn11471(m,b2)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
b3=kt
ef: *_i32(a,uint32(l0)+12)=b3
ax=b3
aV:fu=0
if bW!=0{goto eg
}
fv=fu
eh:if ax!=0{goto ei
}
fw=fu
ej:kx= *_i32(a,uint32(c))
ky= *_i32(a,uint32(l0)+8)
kz=Fn10648(m,kx,bV,ky,ax,fw,bW,fv,fq,fs,eW)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
if kz==0{goto ek
}
fx=int32(*_u8(a,uint32(l0)+16))
if fx&2==0{goto el
}
fA=fx
em:fB=2
*_u8(a,uint32(l0)+22)=uint8(fB)
*_i32(a,uint32(l0))=23284472
kL=fA|8
*_u8(a,uint32(l0)+16)=uint8(kL)
kM=int32(*_u8(a,uint32(c)+4))
kN=kM|fB
*_u8(a,uint32(c)+4)=uint8(kN)
k=1
goto b
d8:a1=fb
aW:aw=a1+1
bX=int32(*_i8(a,uint32(a1)))
fc=bX&255
if fc==32{a1=aw
goto aW
}
if 4294967290<uint32(bX-14){a1=aw
goto aW
}
fd=1
switch fc-43{case 0:fe=fd
goto aX
default:case 2:goto en
}
ff=aw-1
fg=bX
fh=fd
eo:fi=0
fj=fg-48
if uint32(fj)<=9{goto ep
}
bZ=fi
eq:if fh!=0{goto er
}
fp=bZ
es:fq=fp
goto d9
aX:kg=int32(*_i8(a,uint32(aw)))
ff=aw
fg=kg
fh=fe
goto eo
en:fe=0
goto aX
ep:bY=ff+1
fk=fj
fl=fi
et:fm=10
fn=fl*fm-fk
kh=int32(*_i8(a,uint32(bY)))
fo=kh-48
if uint32(fo)<uint32(fm){bY=bY+1
fk=fo
fl=fn
goto et
}
bZ=fn
goto eq
er:fp=0-bZ
goto es
ea:ki= *_i32(a,uint32(b)+68)
kj=Fn37990(m,8454998,bV)
a=m.M
if kj!=0{goto eu
}
fr=ki
ev:fs=fr
goto eb
eu:fr=0
goto ev
ec:km=Fn11493(m,b0)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
ft=km
goto ed
ee:kr=Fn11493(m,b2)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
b3=kr
goto ef
eg:kv=Fn37997(m,bW)
a=m.M
fv=kv
goto eh
ei:kw=Fn37997(m,ax)
a=m.M
fw=kw
goto ej
ek:Fn5440(m,l0,0,9124145,965)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
k=0
goto b
el:kC= *_i32(a,uint32(l0)+4)
kD= *_i32(a,uint32(kC))
fy= *_i32(a,uint32(kD))
kE=int32(*_u8(a,uint32(l0)+16))
fz=1
kF= *_i32(a,uint32(fy)+864)
kG= *_i32(a,uint32(kF)+192)
kH=m.T0[kG].(func(*base.Module,int32,int32)int32)(m,fy,int32(uint32(kE)>>(uint(fz)%32))&fz)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
if kH!=0{goto ew
}
ex:kK=int32(*_u8(a,uint32(l0)+16))
fA=kK
goto em
ew:Fn5440(m,l0,0,9124145,410)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
goto ex
bj:kP= *_i32(a,uint32(b)+20)
Fn11415(m,kP)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
goto bk
bl:kS= *_i32(a,uint32(b)+32)
Fn11415(m,kS)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
goto bm
bn:kV= *_i32(a,uint32(b)+44)
Fn11415(m,kV)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
goto bo
bp:kY= *_i32(a,uint32(b)+56)
Fn11415(m,kY)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
goto bq
br:k1= *_i32(a,uint32(b)+68)
Fn11415(m,k1)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
goto bs
bt:k4= *_i32(a,uint32(b)+80)
Fn11415(m,k4)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
goto bu
bv:k7= *_i32(a,uint32(b)+92)
Fn11415(m,k7)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
goto W
goto W
}
func Fn7640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ba,dt,du,dv,b,y,dw,g,P,dx,bb,dy,bc,bd,h,Q int32
var dz,be,dA,bf,bg,i,bh,R,dB,bi,dC,bj,bk,j,S,dD int32
var bl,dE,bm,bn,k,T,dF,bo,dG,bp,e,dH,bq,dI,br,dJ int32
var dK,dL,dM,dN,dO,bs,bt,dP,bu,bv,dQ,U,dR,z,dS,bw int32
var dT,dU,V,bx,W,by,bz,dV,X,dW,A,dX,bA,dY,dZ,Y int32
var bB,Z,bC,bD,bE,d0,aa,d1,B,d2,bF,d3,d4,ab,ac,bG int32
var bH,bI,d5,ad,d6,C,d7,bJ,d8,d9,ae,af,bK,bL,bM,bN int32
var ea,ag,eb,D,ec,bO,ed,ee,ah,ai,bP,bQ,bR,ef,aj,eg int32
var E,eh,bS,ei,ej,ak,al,bT,bU,bV,bW,ek,am,el,F,em int32
var bX,en,eo,an,ao,bY,bZ,b0,ep,ap,eq,G,er,b1,es,et int32
var aq,ar,b2,b3,b4,b5,eu,as,ev,H,ew,b6,ex,ey,at,au int32
var b7,b8,b9,ez,av,eA,aw,l,ca,ax,eB,cb,eC,cc,cd,ay int32
var eD,eE,az,aA,ce,cf,cg,eF,aB,eG,aC,n,ch,aD,eH,ci int32
var eI,cj,aE,ck,eJ,eK,aF,I,cl,aG,cm,cn,eL,eM,eN,co int32
var cp,eO,aH,eP,aI,o,cq,aJ,eQ,cr,eR,cs,aK,ct,eS,J int32
var aL,aM,cu,eT,cv,eU,eV,eW,eX,eY,cw,eZ,K,x,cx,aN int32
var e0,cy,e1,e2,aO,cz,f,e3,cA,aP,cB,cC,e4,e5,e6,e7 int32
var e8,e9,cD,fa,aQ,L,aR,cE,cF,fb,fc,cG,c,fd,cH,aS int32
var cI,cJ,fe,ff,fg,fh,fi,fj,cK,aT,p,cL,cM,aU,fk,cN int32
var fl,cO,aV,cP,q,cQ,aW,fm,cR,fn,cS,aX,cT,r,cU,cV int32
var aY,fo,cW,fp,cX,aZ,cY,s,cZ,a0,fq,c0,fr,c1,a1,c2 int32
var t,c3,a2,fs,c4,ft,c5,d,c6,fu,fv,c7,fw,fx,fy,fz int32
var c8,fA,a3,c9,da,fB,fC,db,N,fD,dc,a4,dd,de,fE,fF int32
var fG,fH,fI,fJ,df,a5,u,dg,dh,a6,fK,di,fL,dj,a7,dk int32
var v,dl,a8,fM,dm,fN,dn,do,dp,dq,dr,ds,a9,fO,fP,fQ int32
var fR int32
var w,O int64
_,_,_,_,_,_,_,_=eU,eW,e4,e6,fe,fh,fE,fH
ba=0
dt=m.G0
du=m.G4
if dt-du<65536{goto d
}
dv=m.G0
b=dv-16
m.G0=b
y= *_i32(a,uint32(l3))
dw=int32(*_i8(a,uint32(y)))
*_i32(a,uint32(l0))=dw
*_i32(a,uint32(l3))=y+1
g= *_i32(a,uint32(y)+1)
*_i32(a,uint32(l3))=y+5
if g!=2147483647{goto e
}
bc=ba
f: *_i32(a,uint32(l0)+8)=bc
bd= *_i32(a,uint32(l3))
h= *_i32(a,uint32(bd))
*_i32(a,uint32(l3))=bd+4
if h!=2147483647{goto g
}
bf=0
h: *_i32(a,uint32(l0)+12)=bf
bg= *_i32(a,uint32(l3))
i= *_i32(a,uint32(bg))
*_i32(a,uint32(l3))=bg+4
bh=0
if i!=2147483647{goto i
}
bj=bh
j: *_i32(a,uint32(l0)+36)=bj
bk= *_i32(a,uint32(l3))
j= *_i32(a,uint32(bk))
*_i32(a,uint32(l3))=bk+4
if j!=2147483647{goto k
}
bm=bh
l: *_i32(a,uint32(l0)+40)=bm
bn= *_i32(a,uint32(l3))
k= *_i32(a,uint32(bn))
*_i32(a,uint32(l3))=bn+4
if k!=2147483647{goto m
}
bp=0
n: *_i32(a,uint32(l0)+44)=bp
e= *_i32(a,uint32(l3))
dH=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(l0)+4)=uint8(dH)
bq=1
*_i32(a,uint32(l3))=e+bq
dI=int32(*_i8(a,uint32(e)+1))
br=2
*_i32(a,uint32(l3))=e+br
*_i32(a,uint32(l0)+48)=dI
dJ=int32(*_u8(a,uint32(e)+5))
dK=int32(*_u8(a,uint32(e)+4))
dL=int32(*_u8(a,uint32(e)+3))
dM=int32(*_u8(a,uint32(e)+2))
*_i32(a,uint32(l3))=e+6
dN= *_i32(a,uint32(l2+dL<<10+dM<<(uint(br)%32)+dK<<18+dJ<<26))
*_i32(a,uint32(l0)+28)=dN
dO=int32(*_u8(a,uint32(e)+6))
bs=e+7
*_i32(a,uint32(l3))=bs
if dO!=bq{K=bs
goto b
}
bt=Fn11439(m)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
*_i32(a,uint32(l0)+24)=bt
bu=0
bv= *_i32(a,uint32(l3))
dQ=int32(*_u8(a,uint32(bv)))
if dQ==1{goto o
}
V=bt
bx=bu
W=bv
p: *_i32(a,uint32(V)+4)=bx
by=1
bz=W+by
*_i32(a,uint32(l3))=bz
dV=int32(*_u8(a,uint32(W)+1))
if dV==by{goto q
}
Y=V
bB=bu
Z=bz
r: *_i32(a,uint32(Y)+8)=bB
bC=1
bD=Z+bC
*_i32(a,uint32(l3))=bD
bE=0
d0=int32(*_u8(a,uint32(Z)+1))
if d0==bC{goto s
}
ab=Y
ac=bD
bG=bE
t: *_i32(a,uint32(ab)+12)=bG
bH=1
bI=ac+bH
*_i32(a,uint32(l3))=bI
d5=int32(*_u8(a,uint32(ac)+1))
if d5==bH{goto u
}
ae=ab
af=bI
bK=bE
v: *_i32(a,uint32(ae)+16)=bK
bL=1
bM=af+bL
*_i32(a,uint32(l3))=bM
bN=0
ea=int32(*_u8(a,uint32(af)+1))
if ea==bL{goto w
}
ah=ae
ai=bM
bP=bN
x: *_i32(a,uint32(ah)+20)=bP
bQ=1
bR=ai+bQ
*_i32(a,uint32(l3))=bR
ef=int32(*_u8(a,uint32(ai)+1))
if ef==bQ{goto y
}
ak=ah
al=bR
bT=bN
z: *_i32(a,uint32(ak)+24)=bT
bU=1
bV=al+bU
*_i32(a,uint32(l3))=bV
bW=0
ek=int32(*_u8(a,uint32(al)+1))
if ek==bU{goto A
}
an=ak
ao=bV
bY=bW
B: *_i32(a,uint32(an)+28)=bY
bZ=1
b0=ao+bZ
*_i32(a,uint32(l3))=b0
ep=int32(*_u8(a,uint32(ao)+1))
if ep==bZ{goto C
}
aq=an
ar=b0
b2=bW
D: *_i32(a,uint32(aq)+32)=b2
b3=1
b4=ar+b3
*_i32(a,uint32(l3))=b4
b5=0
eu=int32(*_u8(a,uint32(ar)+1))
if eu==b3{goto E
}
at=aq
au=b4
b7=b5
F: *_i32(a,uint32(at)+36)=b7
b8=1
b9=au+b8
*_i32(a,uint32(l3))=b9
ez=int32(*_u8(a,uint32(au)+1))
if ez==b8{goto G
}
az=at
aA=b9
ce=b5
H: *_i32(a,uint32(az)+40)=ce
cf=1
cg=aA+cf
*_i32(a,uint32(l3))=cg
eF=int32(*_u8(a,uint32(aA)+1))
if eF==cf{goto I
}
aF=az
I=cg
cl=0
J: *_i32(a,uint32(aF)+44)=cl
*_i32(a,uint32(l3))=I+1
aG= *_i32(a,uint32(I)+1)
cm=I+5
*_i32(a,uint32(l3))=cm
if aG!=0{goto K
}
*_i32(a,uint32(aF))=0
K=cm
b:x= *_i32(a,uint32(K))
cx=K+4
*_i32(a,uint32(l3))=cx
if x==0{goto L
}
aN=Fn11465(m,x+1,4,0)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
*_i32(a,uint32(aN))=0
cy=Fn11440(m)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
*_i32(a,uint32(l0)+16)=cy
Fn13253(m,cy,x,5777,0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
aO=aN+x<<2
cz=x
M:f=Fn11440(m)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
*_i32(a,uint32(f)+48)=0
w=0
*_i64(a,uint32(f)+40)=w
*_i64(a,uint32(f)+32)=w
*_i64(a,uint32(f)+24)=w
*_i64(a,uint32(f)+16)=w
*_i64(a,uint32(f)+8)=w
*_i64(a,uint32(f))=w
cA= *_i32(a,uint32(l3))
aP= *_i32(a,uint32(cA))
cB=cA+4
*_i32(a,uint32(l3))=cB
cC= *_i32(a,uint32(l0)+16)
if aP==2147483647{goto N
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=f
e6=Fn13291(m,cC,cB,aP,b)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=e8+aP
O:Fn7640(m,f,l1,l2,l3)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
*_i32(a,uint32(aO))=f
cD=cz-1
if cD!=0{aO=aO-4
cz=cD
goto M
}
fa= *_i32(a,uint32(l3))
aQ=fa
L=aN
P:aR= *_i32(a,uint32(aQ))
cE=aQ+4
*_i32(a,uint32(l3))=cE
if aR!=0{goto Q
}
a9=cE
R:fO=int32(*_u8(a,uint32(a9)))
*_i32(a,uint32(l3))=a9+1
if fO!=0{goto S
}
T:if L!=0{goto U
}
c:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
e:P=Fn11462(m,g+1)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bb= *_i32(a,uint32(l3))
if g!=0{goto V
}
W:dy=0
*_u8(a,uint32(g+P))=uint8(dy)
*_i32(a,uint32(l3))=g+bb
bc=P
goto f
a:return
V:base.MemoryCopy(m,P,bb,g)
goto W
g:Q=Fn11462(m,h+1)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
be= *_i32(a,uint32(l3))
if h!=0{goto X
}
Y:dA=0
*_u8(a,uint32(h+Q))=uint8(dA)
*_i32(a,uint32(l3))=h+be
bf=Q
goto h
X:base.MemoryCopy(m,Q,be,h)
goto Y
i:R=Fn11462(m,i+1)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
bi= *_i32(a,uint32(l3))
if i!=0{goto Z
}
aa:dC=0
*_u8(a,uint32(i+R))=uint8(dC)
*_i32(a,uint32(l3))=i+bi
bj=R
goto j
Z:base.MemoryCopy(m,R,bi,i)
goto aa
k:S=Fn11462(m,j+1)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
bl= *_i32(a,uint32(l3))
if j!=0{goto ab
}
ac:dE=0
*_u8(a,uint32(j+S))=uint8(dE)
*_i32(a,uint32(l3))=j+bl
bm=S
goto l
ab:base.MemoryCopy(m,S,bl,j)
goto ac
m:T=Fn11462(m,k+1)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
bo= *_i32(a,uint32(l3))
if k!=0{goto ad
}
ae:dG=0
*_u8(a,uint32(k+T))=uint8(dG)
*_i32(a,uint32(l3))=k+bo
bp=T
goto n
ad:base.MemoryCopy(m,T,bo,k)
goto ae
o:U=Fn11434(m)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
z= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=z+1
dS= *_i32(a,uint32(z)+1)
bw=z+5
*_i32(a,uint32(l3))=bw
*_i32(a,uint32(U))=dS
dT=int32(*_u8(a,uint32(z)+5))
*_u8(a,uint32(U)+4)=uint8(dT)
dU= *_i32(a,uint32(l0)+24)
V=dU
bx=U
W=bw
goto p
q:X=Fn11434(m)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
A= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=A+1
dX= *_i32(a,uint32(A)+1)
bA=A+5
*_i32(a,uint32(l3))=bA
*_i32(a,uint32(X))=dX
dY=int32(*_u8(a,uint32(A)+5))
*_u8(a,uint32(X)+4)=uint8(dY)
dZ= *_i32(a,uint32(l0)+24)
Y=dZ
bB=X
Z=bA
goto r
s:aa=Fn11434(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
B= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=B+1
d2= *_i32(a,uint32(B)+1)
bF=B+5
*_i32(a,uint32(l3))=bF
*_i32(a,uint32(aa))=d2
d3=int32(*_u8(a,uint32(B)+5))
*_u8(a,uint32(aa)+4)=uint8(d3)
d4= *_i32(a,uint32(l0)+24)
ab=d4
ac=bF
bG=aa
goto t
u:ad=Fn11434(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
C= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=C+1
d7= *_i32(a,uint32(C)+1)
bJ=C+5
*_i32(a,uint32(l3))=bJ
*_i32(a,uint32(ad))=d7
d8=int32(*_u8(a,uint32(C)+5))
*_u8(a,uint32(ad)+4)=uint8(d8)
d9= *_i32(a,uint32(l0)+24)
ae=d9
af=bJ
bK=ad
goto v
w:ag=Fn11434(m)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
D= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=D+1
ec= *_i32(a,uint32(D)+1)
bO=D+5
*_i32(a,uint32(l3))=bO
*_i32(a,uint32(ag))=ec
ed=int32(*_u8(a,uint32(D)+5))
*_u8(a,uint32(ag)+4)=uint8(ed)
ee= *_i32(a,uint32(l0)+24)
ah=ee
ai=bO
bP=ag
goto x
y:aj=Fn11434(m)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
E= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=E+1
eh= *_i32(a,uint32(E)+1)
bS=E+5
*_i32(a,uint32(l3))=bS
*_i32(a,uint32(aj))=eh
ei=int32(*_u8(a,uint32(E)+5))
*_u8(a,uint32(aj)+4)=uint8(ei)
ej= *_i32(a,uint32(l0)+24)
ak=ej
al=bS
bT=aj
goto z
A:am=Fn11434(m)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
F= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=F+1
em= *_i32(a,uint32(F)+1)
bX=F+5
*_i32(a,uint32(l3))=bX
*_i32(a,uint32(am))=em
en=int32(*_u8(a,uint32(F)+5))
*_u8(a,uint32(am)+4)=uint8(en)
eo= *_i32(a,uint32(l0)+24)
an=eo
ao=bX
bY=am
goto B
C:ap=Fn11434(m)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
G= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=G+1
er= *_i32(a,uint32(G)+1)
b1=G+5
*_i32(a,uint32(l3))=b1
*_i32(a,uint32(ap))=er
es=int32(*_u8(a,uint32(G)+5))
*_u8(a,uint32(ap)+4)=uint8(es)
et= *_i32(a,uint32(l0)+24)
aq=et
ar=b1
b2=ap
goto D
E:as=Fn11434(m)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
H= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=H+1
ew= *_i32(a,uint32(H)+1)
b6=H+5
*_i32(a,uint32(l3))=b6
*_i32(a,uint32(as))=ew
ex=int32(*_u8(a,uint32(H)+5))
*_u8(a,uint32(as)+4)=uint8(ex)
ey= *_i32(a,uint32(l0)+24)
at=ey
au=b6
b7=as
goto F
G:av=Fn11434(m)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
aw= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aw+1
l= *_i32(a,uint32(aw)+1)
ca=aw+5
*_i32(a,uint32(l3))=ca
if l!=2147483647{goto af
}
cd=0
ay=ca
ag: *_i32(a,uint32(av))=cd
eD=int32(*_u8(a,uint32(ay)))
*_u8(a,uint32(av)+4)=uint8(eD)
eE= *_i32(a,uint32(l0)+24)
az=eE
aA=ay
ce=av
goto H
af:ax=Fn11462(m,l+1)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
cb= *_i32(a,uint32(l3))
if l!=0{goto ah
}
ai:eC=0
*_u8(a,uint32(l+ax))=uint8(eC)
cc=l+cb
*_i32(a,uint32(l3))=cc
cd=ax
ay=cc
goto ag
ah:base.MemoryCopy(m,ax,cb,l)
goto ai
I:aB=Fn11434(m)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
aC= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aC+1
n= *_i32(a,uint32(aC)+1)
ch=aC+5
*_i32(a,uint32(l3))=ch
if n!=2147483647{goto aj
}
aE=ch
ck=0
ak: *_i32(a,uint32(aB))=ck
eJ=int32(*_u8(a,uint32(aE)))
*_u8(a,uint32(aB)+4)=uint8(eJ)
eK= *_i32(a,uint32(l0)+24)
aF=eK
I=aE
cl=aB
goto J
aj:aD=Fn11462(m,n+1)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
ci= *_i32(a,uint32(l3))
if n!=0{goto al
}
am:eI=0
*_u8(a,uint32(n+aD))=uint8(eI)
cj=n+ci
*_i32(a,uint32(l3))=cj
aE=cj
ck=aD
goto ak
al:base.MemoryCopy(m,aD,ci,n)
goto am
K:cn=Fn11440(m)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
eM= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(eM))=cn
Fn13253(m,cn,aG,5783,0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
co=aG
an:cp= *_i32(a,uint32(l3))
eO=int32(*_u8(a,uint32(cp)))
if eO==1{goto ao
}
J=cp
aL=0
ap: *_i32(a,uint32(l3))=J+1
aM= *_i32(a,uint32(J)+1)
cu=J+5
*_i32(a,uint32(l3))=cu
eT= *_i32(a,uint32(l0)+24)
cv= *_i32(a,uint32(eT))
if aM==2147483647{goto aq
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=aL
eW=Fn13291(m,cv,cu,aM,b)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=eY+aM
ar:cw=co-1
if cw!=0{co=cw
goto an
}
eZ= *_i32(a,uint32(l3))
K=eZ
goto b
ao:aH=Fn11434(m)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
aI= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aI+1
o= *_i32(a,uint32(aI)+1)
cq=aI+5
*_i32(a,uint32(l3))=cq
if o!=2147483647{goto as
}
aK=cq
ct=0
at: *_i32(a,uint32(aH))=ct
eS=int32(*_u8(a,uint32(aK)))
*_u8(a,uint32(aH)+4)=uint8(eS)
J=aK
aL=aH
goto ap
as:aJ=Fn11462(m,o+1)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
cr= *_i32(a,uint32(l3))
if o!=0{goto au
}
av:eR=0
*_u8(a,uint32(o+aJ))=uint8(eR)
cs=cr+o
*_i32(a,uint32(l3))=cs
aK=cs
ct=aJ
goto at
au:base.MemoryCopy(m,aJ,cr,o)
goto av
aq: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=aL
eU=Fn13301(m,cv,b)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
goto ar
L:aQ=cx
L=ba
goto P
N: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=f
e4=Fn13301(m,cC,b)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto O
Q:cF=Fn11440(m)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
*_i32(a,uint32(l0)+20)=cF
Fn13253(m,cF,aR,5778,0)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
cG=aR
aw:c=Fn11438(m)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
*_i32(a,uint32(c)+32)=0
O=0
*_i64(a,uint32(c)+24)=O
*_i64(a,uint32(c)+16)=O
*_i64(a,uint32(c)+8)=O
*_i64(a,uint32(c))=O
cH= *_i32(a,uint32(l3))
aS= *_i32(a,uint32(cH))
cI=cH+4
*_i32(a,uint32(l3))=cI
cJ= *_i32(a,uint32(l0)+20)
if aS==2147483647{goto ax
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=c
fh=Fn13291(m,cJ,cI,aS,b)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
fj= *_i32(a,uint32(l3))
cK=fj+aS
*_i32(a,uint32(l3))=cK
aT=cK
ay:p= *_i32(a,uint32(aT))
cL=aT+4
*_i32(a,uint32(l3))=cL
cM=0
if p!=2147483647{goto az
}
aV=cL
cP=cM
aA: *_i32(a,uint32(c))=cP
q= *_i32(a,uint32(aV))
cQ=aV+4
*_i32(a,uint32(l3))=cQ
if q!=2147483647{goto aB
}
aX=cQ
cT=cM
aC: *_i32(a,uint32(c)+4)=cT
r= *_i32(a,uint32(aX))
cU=aX+4
*_i32(a,uint32(l3))=cU
cV=0
if r!=2147483647{goto aD
}
aZ=cU
cY=cV
aE: *_i32(a,uint32(c)+8)=cY
s= *_i32(a,uint32(aZ))
cZ=aZ+4
*_i32(a,uint32(l3))=cZ
if s!=2147483647{goto aF
}
a1=cZ
c2=cV
aG: *_i32(a,uint32(c)+12)=c2
t= *_i32(a,uint32(a1))
c3=a1+4
*_i32(a,uint32(l3))=c3
if t!=2147483647{goto aH
}
d=c3
c6=0
aI: *_i32(a,uint32(c)+16)=c6
fu=int32(*_i8(a,uint32(d)))
*_i32(a,uint32(l3))=d+1
*_i32(a,uint32(c)+20)=fu
fv=int32(*_i8(a,uint32(d)+1))
c7=2
*_i32(a,uint32(l3))=d+c7
*_i32(a,uint32(c)+24)=fv
fw=int32(*_u8(a,uint32(d)+5))
fx=int32(*_u8(a,uint32(d)+4))
fy=int32(*_u8(a,uint32(d)+3))
fz=int32(*_u8(a,uint32(d)+2))
*_i32(a,uint32(l3))=d+6
c8=10
fA= *_i32(a,uint32(l2+fy<<(uint(c8)%32)+fz<<(uint(c7)%32)+fx<<18+fw<<26))
*_i32(a,uint32(c)+32)=fA
a3= *_i32(a,uint32(d)+6)
c9=d+c8
*_i32(a,uint32(l3))=c9
if a3!=0{goto aJ
}
dr=c9
aK:ds=cG-1
if ds!=0{cG=ds
goto aw
}
a9=dr
goto R
ax: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=c
fe=Fn13301(m,cJ,b)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg= *_i32(a,uint32(l3))
aT=fg
goto ay
az:aU=Fn11462(m,p+1)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
cN= *_i32(a,uint32(l3))
if p!=0{goto aL
}
aM:fl=0
*_u8(a,uint32(p+aU))=uint8(fl)
cO=p+cN
*_i32(a,uint32(l3))=cO
aV=cO
cP=aU
goto aA
aL:base.MemoryCopy(m,aU,cN,p)
goto aM
aB:aW=Fn11462(m,q+1)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
cR= *_i32(a,uint32(l3))
if q!=0{goto aN
}
aO:fn=0
*_u8(a,uint32(q+aW))=uint8(fn)
cS=q+cR
*_i32(a,uint32(l3))=cS
aX=cS
cT=aW
goto aC
aN:base.MemoryCopy(m,aW,cR,q)
goto aO
aD:aY=Fn11462(m,r+1)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
cW= *_i32(a,uint32(l3))
if r!=0{goto aP
}
aQ:fp=0
*_u8(a,uint32(r+aY))=uint8(fp)
cX=r+cW
*_i32(a,uint32(l3))=cX
aZ=cX
cY=aY
goto aE
aP:base.MemoryCopy(m,aY,cW,r)
goto aQ
aF:a0=Fn11462(m,s+1)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
c0= *_i32(a,uint32(l3))
if s!=0{goto aR
}
aS:fr=0
*_u8(a,uint32(s+a0))=uint8(fr)
c1=s+c0
*_i32(a,uint32(l3))=c1
a1=c1
c2=a0
goto aG
aR:base.MemoryCopy(m,a0,c0,s)
goto aS
aH:a2=Fn11462(m,t+1)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
c4= *_i32(a,uint32(l3))
if t!=0{goto aT
}
aU:ft=0
*_u8(a,uint32(t+a2))=uint8(ft)
c5=c4+t
*_i32(a,uint32(l3))=c5
d=c5
c6=a2
goto aI
aT:base.MemoryCopy(m,a2,c4,t)
goto aU
aJ:da=Fn11440(m)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
*_i32(a,uint32(c)+28)=da
Fn13253(m,da,a3,5782,0)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
db=a3
aV:N=Fn11434(m)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
dc= *_i32(a,uint32(l3))
a4= *_i32(a,uint32(dc))
dd=dc+4
*_i32(a,uint32(l3))=dd
de= *_i32(a,uint32(c)+28)
if a4==2147483647{goto aW
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=N
fH=Fn13291(m,de,dd,a4,b)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
fJ= *_i32(a,uint32(l3))
df=fJ+a4
*_i32(a,uint32(l3))=df
a5=df
aX:u= *_i32(a,uint32(a5))
dg=a5+4
*_i32(a,uint32(l3))=dg
dh=0
if u!=2147483647{goto aY
}
a7=dg
dk=dh
aZ: *_i32(a,uint32(N))=dk
v= *_i32(a,uint32(a7))
dl=a7+4
*_i32(a,uint32(l3))=dl
if v!=2147483647{goto a0
}
do=dl
dp=dh
a1: *_i32(a,uint32(N)+4)=dp
dq=db-1
if dq!=0{db=dq
goto aV
}
dr=do
goto aK
aW: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=N
fE=Fn13301(m,de,b)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
fG= *_i32(a,uint32(l3))
a5=fG
goto aX
aY:a6=Fn11462(m,u+1)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
di= *_i32(a,uint32(l3))
if u!=0{goto a2
}
a3:fL=0
*_u8(a,uint32(u+a6))=uint8(fL)
dj=u+di
*_i32(a,uint32(l3))=dj
a7=dj
dk=a6
goto aZ
a2:base.MemoryCopy(m,a6,di,u)
goto a3
a0:a8=Fn11462(m,v+1)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
dm= *_i32(a,uint32(l3))
if v!=0{goto a4
}
a5:fN=0
*_u8(a,uint32(v+a8))=uint8(fN)
dn=v+dm
*_i32(a,uint32(l3))=dn
do=dn
dp=a8
goto a1
a4:base.MemoryCopy(m,a8,dm,v)
goto a5
S:fP=Fn7667(m,l1,L,l3)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
*_i32(a,uint32(l0)+32)=fP
goto T
U:Fn11415(m,L)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
goto c
goto c
}
func Fn7792(m*base.Module,l0 int32,l1 int32){a:=m.M
var aq,bW,b,bX,ar,bY,C,bZ,S,r,b0,b1,D,b2,as,b3 int32
var T,U,at,au,av,E,aw,F,ax,b4,V,b5,W,b6,b7,b8 int32
var ay,b9,ca,cb,X,cc,cd,ce,az,cf,G,g,cg,aA,ch,c int32
var ci,o,Y,cj,ck,aB,aC,cl,cm,cn,co,cp,cq,aD,aE,cr int32
var cs,ct,s,Z,cu,cv,aa,aF,cw,p,cx,cy,cz,h,cA,cB int32
var cC,cD,cE,aG,cF,t,cG,cH,ab,aH,cI,aI,cJ,H,aJ,cK int32
var d,ac,aK,cL,cM,aL,aM,cN,cO,ad,cP,cQ,cR,cS,cT,cU int32
var cV,aN,cW,cX,cY,cZ,aO,aP,aQ,c0,c1,c2,u,ae,c3,c4 int32
var af,aR,c5,c6,c7,q,c8,aS,aT,c9,aU,aV,da,db,dc,aW int32
var i,dd,de,aX,df,dg,dh,v,di,dj,ag,aY,dk,dl,dm,dn int32
var do,dp,dq,dr,ds,w,dt,du,ah,aZ,dv,dw,dx,a0,a1,dy int32
var a2,a3,dz,dA,dB,a4,j,dC,ai,dD,a5,dE,e,aj,I,dF int32
var a6,dG,dH,dI,a7,dJ,dK,J,K,a8,a9,ba,dL,dM,bb,dN int32
var dO,L,bc,dP,dQ,dR,bd,dS,dT,dU,be,dV,dW,dX,dY,bf int32
var bg,dZ,bh,bi,d0,d1,d2,bj,k,d3,bk,d4,bl,d5,d6,bm int32
var bn,d7,bo,bp,d8,d9,ea,bq,l,eb,br,ec,ed,ee,bs,ef int32
var eg,eh,ei,bt,bu,ej,bv,bw,ek,el,em,bx,n,by,en,ak int32
var eo,bz,ep,f,al,N,eq,bA,er,es,et,bB,eu,ev,O,P int32
var bC,bD,bE,ew,ex,bF,ey,ez,Q,bG,eA,eB,eC,bH,eD,eE int32
var eF,bI,eG,eH,eI,eJ,eK,bJ,eL,A,B,eM,eN,eO,eP,eQ int32
var x,eR,eS,am,bK,eT int32
var y,eU,eV,z,R,bL,bM,bN,bO,eW,eX,an,bP,bQ,eY,eZ int64
var e0,ao,e1,e2,ap,bR,e3,e4,bS,e5,e6,bT,e7,e8,bU,e9 int64
var fa,bV int64
aq=0
y=0
bW=m.G0
b=bW-384
m.G0=b
*_i64(a,uint32(b)+344)=y
*_i64(a,uint32(b)+336)=y
*_i64(a,uint32(b)+328)=y
*_i64(a,uint32(b)+320)=y
*_i64(a,uint32(b)+312)=y
*_i64(a,uint32(b)+304)=y
*_i64(a,uint32(b)+296)=y
*_i64(a,uint32(b)+288)=y
bX= *_i32(a,uint32(l0)+28)
if bX!=4{goto Q
}
S=l0+48
r= *(*int32)(unsafe.Add(a,_consts[16]))
b0=int32(*_u8(a,uint32(l0)+56))
if b0==8{goto R
}
V=r
S:if V!=0{goto T
}
Fn11503(m,9,1,0,18,S)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b:m.G0=b+384
return
Q:ar=4
Fn11502(m,ar,ar)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
C=0
Fn11503(m,1,C,C,C,C)
a=m.M
bZ=m.ExcPending
if bZ==0{goto b
}
a:return
u:X=l0+80
cc=int32(*_u8(a,uint32(l0)+88))
if cc==4{goto U
}
cd=Fn11526(m,X,b+272,3)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{goto v
}
az=0
Fn11503(m,9,3,az,az,X)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
T:ca= *_i32(a,uint32(V)+4)
Fn11503(m,3,1,ca+20,0,S)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
l:W=l0- -64
b6=int32(*_u8(a,uint32(l0)+72))
if b6==4{goto V
}
b7=Fn11526(m,W,b+280,2)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto u
}
ay=0
Fn11503(m,9,2,ay,ay,W)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto b
R:if r==0{goto l
}
b1= *_i32(a,uint32(S))
D= *_i32(a,uint32(b1)+16)
if D==r{goto l
}
b2=int32(*_u8(a,uint32(r)+16))
if b2&1!=0{goto W
}
av=D
X:E= *_i32(a,uint32(av)+8)
aw=base.B2i32(E==r)
if E==r{F=aw
goto m
}
if E!=0{av=E
goto X
}
F=aw
m:ax=F
Y:if ax!=0{goto l
}
b4= *(*int32)(unsafe.Add(a,_consts[16]))
V=b4
goto S
W:as= *_i32(a,uint32(D)+312)
if as==0{goto Z
}
b3= *_i32(a,uint32(D)+328)
T=b3
U=as-1
aa:at= *_i32(a,uint32(T))
au=base.B2i32(at==r)
if at==r{F=au
goto m
}
if U!=0{T=T+4
U=U-1
goto aa
}
F=au
goto m
Z:ax=0
goto Y
V:eU= *_i64(a,uint32(W))
*_i64(a,uint32(b)+280)=eU
goto u
v:G= *_i32(a,uint32(l0)+48)
g=G-32
cg= *_i32(a,uint32(g))
if cg<0{goto ab
}
c=l0+96
*(*int32)(unsafe.Add(a,_consts[17]))=0
z= *_i64(a,uint32(b)+272)
R= *_i64(a,uint32(b)+280)
if 6<uint64(R){goto ac
}
switch base.I32_wrap_i64(R)-1{case 0,1,2,3,4:goto w
case 5:goto ad
default:}
cK=m.G0
d=cK-96
m.G0=d
ac=base.I32_wrap_i64(z)
switch ac-32{case 0:goto ae
case 1:goto af
case 2:goto ag
default:q=1
case 10,11,12,13,14,15:goto ah
}
h:m.G0=d+96
switch q{case 0:goto ai
case 1:goto i
default:}
*_i32(a,uint32(l1)+8)=2
goto b
U:eV= *_i64(a,uint32(X))
*_i64(a,uint32(b)+272)=eV
goto v
ab:aA=0
Fn11514(m,aA,1,9049039,aA)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
j:eM= *_i32(a,uint32(g))
eN= *_i32(a,uint32(b)+280)
eO= *_i32(a,uint32(b)+272)
eP=Fn14030(m,eM,eN,eO,B,A)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if eP!=0{goto aj
}
*_i32(a,uint32(l1)+8)=3
goto b
x:eJ=int32(*_u8(a,uint32(l0)+104))
if eJ==4{goto ak
}
fa=Fn13641(m,c,0)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
bV=fa
al:bJ=base.I32_wrap_i64(bV)
*_i32(a,uint32(b)+360)=bJ
if uint32(bJ)<65536{goto am
}
*_i32(a,uint32(b)+176)=65535
Fn11511(m,4,8446915,b+176)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
goto b
i:eH=int32(*_u8(a,uint32(l0)+104))
if eH==4{goto an
}
e8=Fn13641(m,c,0)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
bU=e8
ao: *_u32(a,uint32(b)+360)=uint32(bU)
A=4
B=b+360
goto j
y: *_i32(a,uint32(b)+264)=6514035
eg=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
*_u8(a,uint32(b)+380)=uint8(eg)
eh= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+376)=eh
ei=int32(*_u8(a,uint32(l0)+104))
switch ei-7{case 0:goto ap
case 1:goto aq
default:}
bt=int32(*_u8(a,uint32(c)+8))
if bt==10{goto ar
}
bv=c
bw=bt
as:switch bw&255-2{case 0:goto at
case 1:goto au
case 2:goto av
case 3:goto aw
case 4:goto ax
case 5:goto ay
case 6:goto az
case 7:goto aA
case 8,9,13,15:goto aB
case 10:goto aC
case 11:goto aD
case 12:goto aE
case 14:goto aF
case 16:goto aG
case 17:goto aH
default:bx=8793884
}
aI:n=bx
c: *_i32(a,uint32(b)+100)=n
if z==66{goto aJ
}
by=9242362
aK: *_i32(a,uint32(b)+96)=by
Fn11510(m,4,8754339,b+96)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto b
z:if R!=2147483647{goto aL
}
d6=int32(*_u8(a,uint32(l0)+104))
if d6!=4{goto aM
}
bR= *_i64(a,uint32(c))
if bR==0{goto aN
}
br=base.I32_wrap_i64(bR)
switch br-24{case 0,12:goto aO
default:}
bs=0
Fn10898(m,bs,2,8658229,bs)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
aP:switch base.I32_wrap_i64(bP)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13:goto i
case 14,15:goto y
default:goto z
}
A:dY=int32(*_u8(a,uint32(l0)+104))
if dY!=6{goto aQ
}
bk= *_i32(a,uint32(c))
d4= *_i32(a,uint32(bk)+16)
A=d4
B=bk+20
goto j
w:bP=z-51
if uint64(bP)<=16{goto aP
}
bQ=z-13
if 12<uint64(bQ){goto aR
}
switch base.I32_wrap_i64(bQ)-1{case 0,1,2,3,4,5,6,7,8,9,10:goto i
case 11:goto A
default:}
*_i64(a,uint32(b)+264)=28823076404682604
dw=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
*_u8(a,uint32(b)+368)=uint8(dw)
eY= *(*int64)(unsafe.Add(a,_consts[21]))
*_i64(a,uint32(b)+360)=eY
dx=int32(*_u8(a,uint32(l0)+104))
switch dx-7{case 0:goto aS
case 1:goto aT
default:}
a0=int32(*_u8(a,uint32(c)+8))
if a0==10{goto aU
}
a2=c
a3=a0
aV:switch a3&255-2{case 0:goto aW
case 1:goto aX
case 2:goto aY
case 3:goto aZ
case 4:goto a0
case 5:goto a1
case 6:goto a2
case 7:goto a3
case 8,9,13,15:goto a4
case 10:goto a5
case 11:goto a6
case 12:goto a7
case 14:goto a8
case 16:goto a9
case 17:goto ba
default:a4=8793884
}
bb:j=a4
d: *_i32(a,uint32(b)+16)=j
Fn11510(m,4,8757308,b+16)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto b
ad:bO=z-13
if 54<uint64(bO){goto bc
}
switch base.I32_wrap_i64(bO)-1{case 0,1,2,3,5,6,7,8,9,10,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,38,39,40,41,42,43,44,45,46,47,48,49,50,51:goto i
case 4:goto bd
case 11:goto A
case 37:goto z
case 52,53:goto y
default:}
c8=int32(*_u8(a,uint32(l0)+104))
if c8!=6{goto be
}
de= *_i32(a,uint32(g))
aX= *_i32(a,uint32(c))
df= *_i32(a,uint32(aX)+16)
dg=Fn14030(m,de,6,13,aX+20,df)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg!=0{goto bf
}
*_i32(a,uint32(l1)+8)=3
goto b
bg: *_i32(a,uint32(l1)+8)=2
goto b
ac:if R!=41{goto w
}
ci=m.G0
o=ci-16
m.G0=o
Y=base.I32_wrap_i64(z)
switch Y-17{case 0:goto bh
case 1:goto bi
case 2:goto bj
default:p=1
case 25,26,27,28,29,30:goto bk
}
k:m.G0=o+16
if p==1{goto bl
}
aJ=p
bm:if aJ!=0{goto bg
}
*_i32(a,uint32(l1)+8)=3
goto b
B:cr= *_i32(a,uint32(g))
cs=Fn14030(m,cr,41,Y,aE,4)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{goto bn
}
s= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(g)+8)=s
*(*int32)(unsafe.Add(a,_consts[22]))=s
Z= -1
if s==6{p=Z
goto k
}
if s==26{p=Z
goto k
}
if s<= -10001{goto bo
}
cv=Fn37789(m,s)
a=m.M
aa=cv
bp:if aa!=0{goto bq
}
aF=9844351
br: *_i32(a,uint32(o)+8)=aF
*_i32(a,uint32(o)+4)=s
*_i32(a,uint32(o))=8713852
Fn10898(m,0,2,8631619,o)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
p=Z
goto k
C: *_i32(a,uint32(o)+12)=aD
aE=o+12
goto B
bi:Fn13640(m,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
bL= *_i64(a,uint32(c))
if uint64(bL-256)<=18446744073709551358{goto bs
}
aD=base.I32_wrap_i64(bL)
goto C
bj:cn=Fn13668(m,c)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aD=cn
goto C
bh:aC=o+12
cl=Fn7806(m,c,aC)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl!= -1{aE=aC
goto B
}
p= -1
goto k
bk:cj=Fn7805(m,g,41,Y,c)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj== -1{goto bt
}
aB=0
bu:p=aB
goto k
bt:aB= -1
goto bu
bs:Fn11511(m,4,9386540,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
p= -1
goto k
bn:p=0
goto k
bo:cu=Fn14059(m,-10000-s)
a=m.M
aa=cu
goto bp
bq:aF=aa
goto br
bl:cx= *_i32(a,uint32(b)+280)
cy= *_i32(a,uint32(b)+272)
cz=m.G0
h=cz-32
m.G0=h
bM=0
*_i64(a,uint32(h)+24)=bM
*_i64(a,uint32(h)+16)=bM
*_i32(a,uint32(h)+12)=0
if cy!=50{H=1
goto D
}
cA=Fn7845(m,c,g,5945,20,8701473,h+12,h+16)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(h)+16)
if cC!=0{goto bv
}
cE= *_i32(a,uint32(g))
aG=Fn14030(m,cE,cx,50,cA,20)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if aG==0{goto n
}
t= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(g)+8)=t
*(*int32)(unsafe.Add(a,_consts[22]))=t
if t==6{goto n
}
if t==26{goto n
}
if t<= -10001{goto bw
}
cH=Fn37789(m,t)
a=m.M
ab=cH
bx:if ab!=0{goto by
}
aH=9844351
bz: *_i32(a,uint32(h)+8)=aH
*_i32(a,uint32(h)+4)=t
*_i32(a,uint32(h))=8713852
Fn10898(m,0,2,8631619,h)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
n:if aG!=0{goto bA
}
aI=0
bB:Fn7815(m,h+12)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
H=aI
D:m.G0=h+32
if H==1{goto i
}
aJ=H
goto bm
bv:Fn7814(m,h+16)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
H= -1
goto D
bw:cG=Fn14059(m,-10000-t)
a=m.M
ab=cG
goto bx
by:aH=ab
goto bz
bA:aI= -1
goto bB
E: *_i32(a,uint32(d)+16)=ad
c6= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(d)+20)=c6
Fn10898(m,0,2,9097734,d+16)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
q=aM
goto h
F:c0= *_i32(a,uint32(g))
c1=Fn14030(m,c0,0,ac,aP,aQ)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1==0{goto bC
}
u= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(g)+8)=u
*(*int32)(unsafe.Add(a,_consts[22]))=u
ae= -1
if u==6{q=ae
goto h
}
if u==26{q=ae
goto h
}
if u<= -10001{goto bD
}
c4=Fn37789(m,u)
a=m.M
af=c4
bE:if af!=0{goto bF
}
aR=9844351
bG: *_i32(a,uint32(d)+8)=aR
*_i32(a,uint32(d)+4)=u
*_i32(a,uint32(d))=8713852
Fn10898(m,0,2,8631619,d)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
q=ae
goto h
G: *_u8(a,uint32(d)+64)=uint8(aO)
aP=d- -64
aQ=1
goto F
af:Fn13640(m,c)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bN= *_i64(a,uint32(c))
if 256<=uint64(bN){goto bH
}
aO=base.I32_wrap_i64(bN)
goto G
ag:cW=Fn13668(m,c)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
aO=cW
goto G
ae:aM= -1
cN=Fn7806(m,c,d+60)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN== -1{q=aM
goto h
}
ad= *_i32(a,uint32(d)+60)
if ad!=0{goto bI
}
aN=0
bJ: *_i32(a,uint32(d)+56)=aN
aP=d+56
aQ=4
goto F
ah:aK=0
cL=Fn7805(m,g,aK,ac,c)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL== -1{goto bK
}
aL=aK
bL:q=aL
goto h
bK:aL= -1
goto bL
bI: *_i32(a,uint32(d)+80)=ad
cP= *_i32(a,uint32(g))
*_i32(a,uint32(d)+48)=d- -64
cQ=Fn14044(m,cP,35088,d+48)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ== -1{goto E
}
cS= *_i32(a,uint32(g))
*_i32(a,uint32(d)+32)=d- -64
cT=Fn14044(m,cS,35093,d+32)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT== -1{goto E
}
cV= *_i32(a,uint32(d)+84)
aN=cV
goto bJ
bH:Fn11511(m,4,9386567,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
q= -1
goto h
bC:q=0
goto h
bD:c3=Fn14059(m,-10000-u)
a=m.M
af=c3
goto bE
bF:aR=af
goto bG
ai: *_i32(a,uint32(l1)+8)=3
goto b
bc:if z!=103{goto i
}
goto x
bd:dl=int32(*_u8(a,uint32(l0)+104))
if dl==4{goto bM
}
eX=Fn13641(m,c,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
an=eX
bN:if 4294967296<=uint64(an){goto bO
}
*_u32(a,uint32(b)+360)=uint32(an)
do= *_i32(a,uint32(g))
dp= *_i32(a,uint32(b)+280)
dq= *_i32(a,uint32(b)+272)
dr=Fn14030(m,do,dp,dq,b+360,4)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr==0{goto bP
}
w= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[22]))=w
*_i32(a,uint32(G-24))=w
if w==6{goto H
}
if w==26{goto H
}
if w<= -10001{goto bQ
}
du=Fn37789(m,w)
a=m.M
ah=du
bR:if ah!=0{goto bS
}
aZ=9844351
bT: *_i32(a,uint32(b)+248)=aZ
*_i32(a,uint32(b)+244)=w
*_i32(a,uint32(b)+240)=8713852
Fn10898(m,0,2,8631619,b+240)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
H: *_i32(a,uint32(l1)+8)=2
goto b
be:aS=int32(*_u8(a,uint32(c)+8))
if aS==10{goto bU
}
aU=c
aV=aS
bV:switch aV&255-2{case 0:goto bW
case 1:goto bX
case 2:goto bY
case 3:goto bZ
case 4:goto b0
case 5:goto b1
case 6:goto b2
case 7:goto b3
case 8,9,13,15:goto b4
case 10:goto b5
case 11:goto b6
case 12:goto b7
case 14:goto b8
case 16:goto b9
case 17:goto ca
default:aW=8793884
}
cb:i=aW
e: *_i32(a,uint32(b)+208)=i
Fn11510(m,4,8757547,b+208)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto b
b9:aW=8787396
goto cb
bX:i=8879606
goto e
bW:i=8905609
goto e
b4:base.Wasm_trap_unreachable()
for{}
ca:i=8524527
goto e
b8:i=9023364
goto e
b7:i=9017202
goto e
b1:i=8423666
goto e
b6:i=8952703
goto e
b5:i=8952984
goto e
b3:i=8987399
goto e
b0:i=8850815
goto e
bZ:i=8524692
goto e
bY:i=8482294
goto e
b2:da= *_i32(a,uint32(aU))
db= *_i32(a,uint32(da)+16)
dc= *_i32(a,uint32(db)+4)
i=dc+20
goto e
bU:aT= *_i32(a,uint32(c))
c9=int32(*_u8(a,uint32(aT)+16))
aU=aT+8
aV=c9
goto bV
bf:v= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[22]))=v
*_i32(a,uint32(G-24))=v
if v==6{goto I
}
if v==26{goto I
}
if v<= -10001{goto cc
}
dj=Fn37789(m,v)
a=m.M
ag=dj
cd:if ag!=0{goto ce
}
aY=9844351
cf: *_i32(a,uint32(b)+200)=aY
*_i32(a,uint32(b)+196)=v
*_i32(a,uint32(b)+192)=8713852
Fn10898(m,0,2,8631619,b+192)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
I: *_i32(a,uint32(l1)+8)=2
goto b
cc:di=Fn14059(m,-10000-v)
a=m.M
ag=di
goto cd
ce:aY=ag
goto cf
bM:eW= *_i64(a,uint32(c))
an=eW
goto bN
bO: *_i32(a,uint32(b)+224)= -1
Fn11511(m,4,8446915,b+224)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto b
bP: *_i32(a,uint32(l1)+8)=3
goto b
bQ:dt=Fn14059(m,-10000-w)
a=m.M
ah=dt
goto bR
bS:aZ=ah
goto bT
aR:if z==103{goto x
}
goto i
J:K=Fn13251(m,aj,b+360,8)
a=m.M
if K!=0{goto cg
}
ch:if e==0{goto o
}
dL=int32(*_u8(a,uint32(e)+4))
if dL&64!=0{goto o
}
dM= *_i32(a,uint32(e))
bb=dM-1
*_i32(a,uint32(e))=bb
if bb!=0{goto o
}
Fn13315(m,e)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
o: *_i32(a,uint32(b)+48)=b+360
Fn11511(m,4,9584906,b+48)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto b
K:I=Fn13251(m,aj,b+264,7)
a=m.M
if I!=0{goto ci
}
cj:if e==0{goto p
}
dH=int32(*_u8(a,uint32(e)+4))
if dH&64!=0{goto p
}
dI= *_i32(a,uint32(e))
a7=dI-1
*_i32(a,uint32(e))=a7
if a7!=0{goto p
}
Fn13315(m,e)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
p: *_i32(a,uint32(b)+32)=b+264
Fn11511(m,4,9584906,b+32)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto b
aS:dE= *_i32(a,uint32(c))
e=aq
aj=dE
goto K
aT:ai=Fn13592(m,c,1)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if ai!=0{goto ck
}
a5=23707240
cl:e=ai
aj=a5
goto K
a9:a4=8787396
goto bb
aX:j=8879606
goto d
aW:j=8905609
goto d
a4:base.Wasm_trap_unreachable()
for{}
ba:j=8524527
goto d
a8:j=9023364
goto d
a7:j=9017202
goto d
a1:j=8423666
goto d
a6:j=8952703
goto d
a5:j=8952984
goto d
a3:j=8987399
goto d
a0:j=8850815
goto d
aZ:j=8524692
goto d
aY:j=8482294
goto d
a2:dz= *_i32(a,uint32(a2))
dA= *_i32(a,uint32(dz)+16)
dB= *_i32(a,uint32(dA)+4)
j=dB+20
goto d
aU:a1= *_i32(a,uint32(c))
dy=int32(*_u8(a,uint32(a1)+16))
a2=a1+8
a3=dy
goto aV
ck:a5=ai
goto cl
ci:dF=int32(*_u8(a,uint32(I)+8))
if dF!=12{J=I
goto J
}
a6= *_i32(a,uint32(I))
dG=int32(*_u8(a,uint32(a6)+8))
if dG!=0{J=a6
goto J
}
goto cj
L:dP=int32(*_u8(a,uint32(J)+8))
if dP==4{goto cm
}
e0=Fn13641(m,J,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
dR=int32(*_u8(a,uint32(L)+8))
bd=dR
ao=e0
cn:if bd==4{goto co
}
e2=Fn13641(m,L,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
ap=e2
cp:if e==0{goto q
}
dT=int32(*_u8(a,uint32(e)+4))
if dT&64!=0{goto q
}
dU= *_i32(a,uint32(e))
be=dU-1
*_i32(a,uint32(e))=be
if be!=0{goto q
}
Fn13315(m,e)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
q:if 65536<=uint64(ao){goto cq
}
if 65536<=uint64(ap){goto cr
}
*_u32(a,uint32(b)+380)=uint32(ap)
*_u32(a,uint32(b)+376)=uint32(ao)
A=8
B=b+376
goto j
cg:a8=int32(*_u8(a,uint32(K)+8))
if a8!=12{L=K
bc=a8
goto L
}
a9= *_i32(a,uint32(K))
ba=int32(*_u8(a,uint32(a9)+8))
if ba!=0{L=a9
bc=ba
goto L
}
goto ch
cm:eZ= *_i64(a,uint32(J))
bd=bc
ao=eZ
goto cn
co:e1= *_i64(a,uint32(L))
ap=e1
goto cp
cq: *_i32(a,uint32(b)+68)=65535
*_i32(a,uint32(b)+64)=b+264
Fn11511(m,4,8446910,b- -64)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto b
cr: *_i32(a,uint32(b)+84)=65535
*_i32(a,uint32(b)+80)=b+360
Fn11511(m,4,8446910,b+80)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto b
aQ:bf=int32(*_u8(a,uint32(c)+8))
if bf==10{goto cs
}
bh=c
bi=bf
ct:switch bi&255-2{case 0:goto cu
case 1:goto cv
case 2:goto cw
case 3:goto cx
case 4:goto cy
case 5:goto cz
case 6:goto cA
case 7:goto cB
case 8,9,13,15:goto cC
case 10:goto cD
case 11:goto cE
case 12:goto cF
case 14:goto cG
case 16:goto cH
case 17:goto cI
default:bj=8793884
}
cJ:k=bj
f: *_i32(a,uint32(b)+144)=k
Fn11510(m,4,8757710,b+144)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
goto b
cH:bj=8787396
goto cJ
cv:k=8879606
goto f
cu:k=8905609
goto f
cC:base.Wasm_trap_unreachable()
for{}
cI:k=8524527
goto f
cG:k=9023364
goto f
cF:k=9017202
goto f
cz:k=8423666
goto f
cE:k=8952703
goto f
cD:k=8952984
goto f
cB:k=8987399
goto f
cy:k=8850815
goto f
cx:k=8524692
goto f
cw:k=8482294
goto f
cA:d0= *_i32(a,uint32(bh))
d1= *_i32(a,uint32(d0)+16)
d2= *_i32(a,uint32(d1)+4)
k=d2+20
goto f
cs:bg= *_i32(a,uint32(c))
dZ=int32(*_u8(a,uint32(bg)+16))
bh=bg+8
bi=dZ
goto ct
aL:bl=0
Fn10898(m,bl,2,8798471,bl)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
aM:bm=int32(*_u8(a,uint32(c)+8))
if bm==10{goto cK
}
bo=c
bp=bm
cL:switch bp&255-2{case 0:goto cM
case 1:goto cN
case 2:goto cO
case 3:goto cP
case 4:goto cQ
case 5:goto cR
case 6:goto cS
case 7:goto cT
case 8,9,13,15:goto cU
case 10:goto cV
case 11:goto cW
case 12:goto cX
case 14:goto cY
case 16:goto cZ
case 17:goto c0
default:bq=8793884
}
c1:l=bq
g: *_i32(a,uint32(b)+160)=l
Fn11510(m,4,8757625,b+160)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto b
cZ:bq=8787396
goto c1
cN:l=8879606
goto g
cM:l=8905609
goto g
cU:base.Wasm_trap_unreachable()
for{}
c0:l=8524527
goto g
cY:l=9023364
goto g
cX:l=9017202
goto g
cR:l=8423666
goto g
cW:l=8952703
goto g
cV:l=8952984
goto g
cT:l=8987399
goto g
cQ:l=8850815
goto g
cP:l=8524692
goto g
cO:l=8482294
goto g
cS:d8= *_i32(a,uint32(bo))
d9= *_i32(a,uint32(d8)+16)
ea= *_i32(a,uint32(d9)+4)
l=ea+20
goto g
cK:bn= *_i32(a,uint32(c))
d7=int32(*_u8(a,uint32(bn)+16))
bo=bn+8
bp=d7
goto cL
aN: *_i64(a,uint32(b)+272)=68
*_i32(a,uint32(b)+360)=1
A=4
B=b+360
goto j
aO:ec=22
*_u16(a,uint32(b)+296)=uint16(ec)
ed=32
*_u16(a,uint32(b)+288)=uint16(ed)
ee=2
*_u16(a,uint32(b)+360)=uint16(ee)
*_i32(a,uint32(b)+292)=br-4096
*_i32(a,uint32(b)+364)=b+288
A=8
B=b+360
goto j
M:P=Fn13251(m,al,b+376,4)
a=m.M
if P!=0{goto c2
}
c3:if f==0{goto r
}
ew=int32(*_u8(a,uint32(f)+4))
if ew&64!=0{goto r
}
ex= *_i32(a,uint32(f))
bF=ex-1
*_i32(a,uint32(f))=bF
if bF!=0{goto r
}
Fn13315(m,f)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
r: *_i32(a,uint32(b)+128)=b+376
Fn11511(m,4,9584906,b+128)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto b
N:N=Fn13251(m,al,b+264,3)
a=m.M
if N!=0{goto c4
}
c5:if f==0{goto s
}
es=int32(*_u8(a,uint32(f)+4))
if es&64!=0{goto s
}
et= *_i32(a,uint32(f))
bB=et-1
*_i32(a,uint32(f))=bB
if bB!=0{goto s
}
Fn13315(m,f)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
s: *_i32(a,uint32(b)+112)=b+264
Fn11511(m,4,9584906,b+112)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto b
ap:ep= *_i32(a,uint32(c))
f=aq
al=ep
goto N
aq:ak=Fn13592(m,c,1)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if ak!=0{goto c6
}
bz=23707240
c7:f=ak
al=bz
goto N
aG:bx=8787396
goto aI
au:n=8879606
goto c
at:n=8905609
goto c
aB:base.Wasm_trap_unreachable()
for{}
aH:n=8524527
goto c
aF:n=9023364
goto c
aE:n=9017202
goto c
ay:n=8423666
goto c
aD:n=8952703
goto c
aC:n=8952984
goto c
aA:n=8987399
goto c
ax:n=8850815
goto c
aw:n=8524692
goto c
av:n=8482294
goto c
az:ek= *_i32(a,uint32(bv))
el= *_i32(a,uint32(ek)+16)
em= *_i32(a,uint32(el)+4)
n=em+20
goto c
ar:bu= *_i32(a,uint32(c))
ej=int32(*_u8(a,uint32(bu)+16))
bv=bu+8
bw=ej
goto as
aJ:by=9242350
goto aK
c6:bz=ak
goto c7
c4:eq=int32(*_u8(a,uint32(N)+8))
if eq!=12{O=N
goto M
}
bA= *_i32(a,uint32(N))
er=int32(*_u8(a,uint32(bA)+8))
if er!=0{O=bA
goto M
}
goto c5
O:eA=int32(*_u8(a,uint32(O)+8))
if eA==4{goto c8
}
e4=Fn13641(m,O,0)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC=int32(*_u8(a,uint32(Q)+8))
bH=eC
bS=e4
c9:if bH==4{goto da
}
e6=Fn13641(m,Q,0)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
bT=e6
db:if f==0{goto t
}
eE=int32(*_u8(a,uint32(f)+4))
if eE&64!=0{goto t
}
eF= *_i32(a,uint32(f))
bI=eF-1
*_i32(a,uint32(f))=bI
if bI!=0{goto t
}
Fn13315(m,f)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
t: *_i64(a,uint32(b)+368)=bT
*_i64(a,uint32(b)+360)=bS
A=16
B=b+360
goto j
c2:bC=int32(*_u8(a,uint32(P)+8))
if bC!=12{Q=P
bG=bC
goto O
}
bD= *_i32(a,uint32(P))
bE=int32(*_u8(a,uint32(bD)+8))
if bE!=0{Q=bD
bG=bE
goto O
}
goto c3
c8:e3= *_i64(a,uint32(O))
bH=bG
bS=e3
goto c9
da:e5= *_i64(a,uint32(Q))
bT=e5
goto db
an:e7= *_i64(a,uint32(c))
bU=e7
goto ao
ak:e9= *_i64(a,uint32(c))
bV=e9
goto al
am:A=4
B=b+360
goto j
aj:x= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[22]))=x
*_i32(a,uint32(G-24))=x
if x==6{goto P
}
if x==26{goto P
}
if x<= -10001{goto dc
}
eS=Fn37789(m,x)
a=m.M
am=eS
dd:if am!=0{goto de
}
bK=9844351
df: *_i32(a,uint32(b)+8)=bK
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b))=8713852
Fn10898(m,0,2,8631619,b)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
P: *_i32(a,uint32(l1)+8)=2
goto b
dc:eR=Fn14059(m,-10000-x)
a=m.M
am=eR
goto dd
de:bK=am
goto df
}
func Fn11868(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a9,do,c,ba,dp,x,p,y,bb,an,bc,bd,ao,q,dq,b int32
var be,L,t,u,dr,ds,bf,dt,du,dv,bg,dw,N,g,dx,dy int32
var dz,O,h,dA,dB,dC,bh,bi,bj,ap,bk,dD,dE,dF,z,aq int32
var bl,dG,bm,dH,dI,dJ,P,bn,bo,dK,bp,dL,bq,Q,dM,dN int32
var dO,br,dP,dQ,ar,l,dR,bs,bt,bu,as,bv,dS,dT,dU,A int32
var at,bw,dV,bx,dW,dX,dY,R,by,bz,dZ,bA,d0,bB,S,d1 int32
var bC,d2,d3,i,d4,bD,bE,d5,d6,bF,d7,bG,d8,d9,au,ea int32
var eb,ec,j,ed,bH,av,ee,bI,aw,bJ,T,U,bK,ef,eg,bL int32
var ax,bM,ay,az,k,bN,aA,eh,aB,bO,ei,ej,ek,el,em,en int32
var aC,eo,V,ep,f,eq,bP,aD,er,r,es,bQ,bR,bS,aE,aF int32
var bT,et,bU,eu,bV,aG,bW,aH,ev,aI,ew,bX,aJ,bY,W,X int32
var bZ,ex,ey,b0,aK,b1,aL,B,ez,eA,aM,Y,eB,e,eC,eD int32
var eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,b2,Z,eQ,eR int32
var eS,eT,C,eU,eV,eW,n,eX,b3,b4,b5,aN,b6,eY,eZ,e0 int32
var D,aO,b7,e1,b8,e2,e3,e4,aa,b9,ca,e5,cb,e6,cc,ab int32
var e7,cd,e8,e9,ce,cf,fa,cg,fb,ch,fc,fd,ac,aP,ci,aQ int32
var o,fe,cj,ck,cl,aR,cm,ff,fg,fh,E,aS,cn,fi,co,fj int32
var fk,fl,ad,cp,cq,fm,cr,fn,cs,ae,fo,ct,cu,fp,fq,fr int32
var cv,cw,cx,fs,ft,cy,cz,cA,fu,aT,aU,fv,cB,cC,fw,cD int32
var fx,fy,af,fz,fA,fB,cE,cF,v,fC,fD,fE,fF,fG,ag,fH int32
var fI,cG,fJ,s,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV int32
var fW,fX,fY,ah,fZ,cH,f0,f1,f2,f3,f4,cI,f5,cJ,f6,f7 int32
var f8,f9,cK,ga,cL,gb,gc,gd,ge,gf,gg,gh,gi,gj,F,aV int32
var aW,gk,gl,cM,gm,cN,d,cO,gn,cP,cQ,gp,cR,gq,G,H int32
var aX,cS,cT,cU,aY,gr,cV,gs,gt,gu,gv,gw,gx,gy,gz,gA int32
var cW,gB,cX,gC,gD,aZ,cY,cZ,gE,I,J,a0,c0,c1,c2,a1 int32
var gF,c3,gG,gH,c4,gI,ai,gJ,gK,a2,c5,gL,w,gM,gN,c6 int32
var gO,gP,c7,gQ,gR,gS,c8,gT,gU,gV,aj,gW,gX,gY,gZ,g0 int32
var K,ak,a3,c9,da,db,a4,g1,dc,g2,al,dd,a5,de,g3,g4 int32
var g5,g6,g7,g8,g9,df,ha,dg,hb,hc,a6,dh,hd,he,hf,hg int32
var hh,hi,di,hj,dj,hk,hl,am,hm,dk,hn,ho int32
var dl,hp,hq,a7,hr,dm,hs,ht,a8,hu,hv,hw,hx,dn int64
_,_,_,_,_,_=d4,ev,ez,gP,hp,hs
a9=0
do=m.G0
c=do-144
m.G0=c
ba= *_i32(a,uint32(l1)+40)
dp= *_i32(a,uint32(l1)+32)
x= *_i32(a,uint32(l1)+28)
p= *_i32(a,uint32(l1)+24)
y= *(*int32)(unsafe.Add(a,_consts[23]))
bb= *_i32(a,uint32(y)+4)
an= *_i32(a,uint32(y))
if 376<=uint32(bb-an){goto D
}
bc=392
bd=bb-y
if uint32(bd)<=uint32(bc){goto E
}
ao=bd
F:q=Fn11462(m,ao)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i32(a,uint32(q)+8)=y
*(*int32)(unsafe.Add(a,_consts[23]))=q
*_i32(a,uint32(q)+4)=ao+q
*_i32(a,uint32(q))=q+392
b=q+16
G:be= *(*int32)(unsafe.Add(a,_consts[24]))
L= *_i32(a,uint32(l1)+12)
if L&4!=0{goto H
}
if be!=0{goto I
}
k= *_i32(a,uint32(l1)+20)
if L&268435456!=0{aA=8938367
goto p
}
if L&1!=0{aA=8939090
goto p
}
if L&2!=0{goto J
}
bN=8937602
K:aA=bN
p:Fn11816(m,k,aA)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
aB= *(*int32)(unsafe.Add(a,_consts[25]))
if aB!=0{goto L
}
em=int32(*_u8(a,uint32(k)+4))
if em&64!=0{aC=k
goto q
}
en= *_i32(a,uint32(k))
*_i32(a,uint32(k))=en+1
aC=k
q:eo= *(*int32)(unsafe.Add(a,_consts[26]))
V=m.T0[eo].(func(*base.Module,int32)int32)(m,aC)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
f=Fn13712(m,V,0)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bP= *(*int32)(unsafe.Add(a,_consts[27]))
if bP==0{goto r
}
aD=Fn13252(m,bP,k)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if aD==0{goto r
}
r= *_i32(a,uint32(aD)+16)
es= *_i32(a,uint32(f)+16)
if r!=es{goto s
}
bQ=20
bR=f+bQ
bS=aD+bQ
if bR==bS{goto M
}
if r==0{goto t
}
aE=bR
aF=bS
bT=r
N:et=int32(*_u8(a,uint32(aE)))
bU=int32(*_u8(a,uint32(et)+uint32(_consts[28])))
eu=int32(*_u8(a,uint32(aF)))
bV=int32(*_u8(a,uint32(eu)+uint32(_consts[28])))
if bU==bV{goto O
}
aH=bU-bV
u:if aH!=0{goto s
}
r:ev=28088760
dm= *_i64(a,uint32(f)+8)
if dm==0{goto P
}
a8=dm
Q:aI= *(*int32)(unsafe.Add(a,_consts[29]))
ew= *(*int32)(unsafe.Add(a,_consts[30]))
bX= *_i32(a,uint32(aI+(ew|base.I32_wrap_i64(a8))<<2))
if bX== -1{goto R
}
aJ=bX+aI
bY= *_i32(a,uint32(aJ)+24)
if bY==f{aL=aJ
goto v
}
W=aJ
X=bY
S:hu= *_i64(a,uint32(W)+16)
if hu!=a8{goto d
}
if X==0{goto d
}
bZ= *_i32(a,uint32(X)+16)
ex= *_i32(a,uint32(f)+16)
if bZ!=ex{goto d
}
ey=Fn37983(m,X+20,f+20,bZ)
a=m.M
if ey==0{aL=W
goto v
}
d:b0= *_i32(a,uint32(W)+12)
if b0== -1{goto T
}
aK=b0+aI
b1= *_i32(a,uint32(aK)+24)
if b1!=f{W=aK
X=b1
goto S
}
aL=aK
v:B=aL
w:if B!=0{goto U
}
*_i32(a,uint32(c)+128)=4
*_i64(a,uint32(c)+120)=1
ez=Fn13285(m,28088760,f,c+120)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
aM=f
Y=V
x:eB= *(*int32)(unsafe.Add(a,_consts[26]))
e=m.T0[eB].(func(*base.Module,int32)int32)(m,aM)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
*_i32(a,uint32(b)+4)=Y
eD=2
*_u8(a,uint32(b))=uint8(eD)
Fn11842(m,b,1)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
eF=int32(*_u8(a,uint32(l1)+12))
if eF&4==0{goto V
}
W:eI=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if eI&128!=0{goto X
}
Y:eO= *_i32(a,uint32(b)+16)
eP= *_i32(a,uint32(l1)+12)
b2=eO|eP
*_i32(a,uint32(b)+16)=b2
Z= *(*int32)(unsafe.Add(a,_consts[32]))
eQ=int32(*_u8(a,uint32(Z)+4))
if eQ&64==0{goto Z
}
aa: *_i32(a,uint32(b)+360)=Z
eS= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+364)=eS
eT= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+368)=eT
C= *_i32(a,uint32(l1)+16)
if C!=0{goto ab
}
ac:eW=int32(*_u8(a,uint32(l1)+12))
if eW&4!=0{goto ad
}
ae:if p!=0{goto af
}
ag: *(*int32)(unsafe.Add(a,_consts[24]))=b
ce= *_i32(a,uint32(l1)+36)
if ce!=0{goto ah
}
ai:if x!=0{goto aj
}
ak:fs=int32(*_u8(a,uint32(b)+19))
if fs&16!=0{goto al
}
am:Fn11869(m,dp)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ= *_i32(a,uint32(l1)+4)
*(*int32)(unsafe.Add(a,_consts[33]))=fQ
fR= *_i32(a,uint32(b)+16)
if fR&83==16{goto an
}
ao: *(*int32)(unsafe.Add(a,_consts[24]))=be
if l2!=0{goto ap
}
aq:fU= *_i32(a,uint32(b)+312)
if fU!=0{goto c
}
fV= *_i32(a,uint32(b)+316)
if fV!=0{goto c
}
fW= *_i32(a,uint32(b)+324)
if fW!=0{goto c
}
fX=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if fX&64!=0{goto c
}
if l2!=0{goto ar
}
if p!=0{goto c
}
as:Fn13350(m,b)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
Fn13373(m,b)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
gj= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=gj|8
c:F= *(*int32)(unsafe.Add(a,_consts[34]))
aV= *_i32(a,uint32(F)+64)
*_i32(a,uint32(F)+64)=aV+1
aW= *(*int32)(unsafe.Add(a,_consts[35]))
if uint32(aV)<uint32(aW){goto at
}
*(*int32)(unsafe.Add(a,_consts[35]))=aW<<2
gl= *_i32(a,uint32(F)+68)
cM=Fn11463(m,gl,aW*112)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
*_i32(a,uint32(F)+68)=cM
cN=cM
au:d=cN+aV*28
*_i64(a,uint32(d)+12)=4294967295
cO=0
*_i32(a,uint32(d)+24)=cO
*_i64(a,uint32(d)+4)= -1
gn= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(d)+20)=gn
cP= *_i32(a,uint32(b)+8)
if cP==cO{goto av
}
cQ=Fn13712(m,cP,0)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
cR=1
*_u8(a,uint32(d)+26)=uint8(cR)
gq= *_i32(a,uint32(cQ)+4)
G= *(*int32)(unsafe.Add(a,_consts[34]))
H= *_i32(a,uint32(G)+116)
*_i32(a,uint32(G)+116)=H+cR
aX= *(*int32)(unsafe.Add(a,_consts[36]))
if uint32(H)<uint32(aX){goto aw
}
cS=aX
cT=aX<<4
ax:cU=cT+256
aY=cS+16
if uint32(aY)<=uint32(H){cS=aY
cT=cU
goto ax
}
*(*int32)(unsafe.Add(a,_consts[36]))=aY
gr= *_i32(a,uint32(G)+124)
cV=Fn11463(m,gr,cU)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
*_i32(a,uint32(G)+124)=cV
cW=cV
ay:gB= *(*int32)(unsafe.Add(a,_consts[26]))
cX=m.T0[gB].(func(*base.Module,int32)int32)(m,cQ)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD= *_i32(a,uint32(cX)+4)
aZ=cW+H<<4
*_i32(a,uint32(aZ)+12)=0
*_i32(a,uint32(aZ))=cX
if gD&64|gq&64!=0{goto az
}
cY=262
aA: *_i32(a,uint32(aZ)+8)=cY
*_i32(a,uint32(d)+8)=H
av:cZ=1
*_u8(a,uint32(d)+25)=uint8(cZ)
gE= *_i32(a,uint32(e)+4)
I= *(*int32)(unsafe.Add(a,_consts[34]))
J= *_i32(a,uint32(I)+116)
*_i32(a,uint32(I)+116)=J+cZ
a0= *(*int32)(unsafe.Add(a,_consts[36]))
if uint32(a0)<=uint32(J){goto aB
}
gH= *_i32(a,uint32(I)+124)
c4=gH
aC:gI= *(*int32)(unsafe.Add(a,_consts[26]))
ai=m.T0[gI].(func(*base.Module,int32)int32)(m,e)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
gK= *_i32(a,uint32(ai)+4)
a2=c4+J<<4
*_i32(a,uint32(a2)+12)=0
*_i32(a,uint32(a2))=ai
if(gK|gE)&64!=0{goto aD
}
c5=262
aE: *_i32(a,uint32(a2)+8)=c5
*_i32(a,uint32(d)+4)=J
gL=int32(*_u8(a,uint32(l1)+12))
if gL&4==0{goto aF
}
al= *(*int32)(unsafe.Add(a,_consts[34]))
dd= *_i32(a,uint32(al)+56)
a5=4
*_i32(a,uint32(al)+56)=dd+a5
de= *_i32(a,uint32(al)+44)
*_i32(a,uint32(al)+44)=de+1
*_i32(a,uint32(d)+12)=de
*_u8(a,uint32(l0))=uint8(a5)
g3=146
*_u8(a,uint32(d)+24)=uint8(g3)
*_u8(a,uint32(d)+27)=uint8(a5)
*_i32(a,uint32(d)+16)=dd
g4= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+8)=g4
g5= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(c)+128)=13
*_i32(a,uint32(c)+120)=b
g6=Fn13284(m,g5,ai,c+120)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if g6!=0{goto b
}
*_i32(a,uint32(c)+32)=Y
Fn13872(m,1,8835865,c+32)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D: *_i32(a,uint32(y))=an+376
b=an
goto G
E:ao=bc
goto F
a:return
b:m.G0=c+144
return
aw:gA= *_i32(a,uint32(G)+124)
cW=gA
goto ay
y:dn= *_i64(a,uint32(c)+136)
*_i64(a,uint32(c)+120)=dn
*_i64(a,uint32(c)+64)=dn
gx=Fn11832(m,c- -64,0)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
*_i32(a,uint32(c)+48)=gx
Fn13872(m,64,8759752,c+48)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aG: *_i32(a,uint32(c)+84)=8939093
*_i32(a,uint32(c)+80)=o
Fn13872(m,64,9026084,c+80)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aH: *_i32(a,uint32(c)+100)=8937604
*_i32(a,uint32(c)+96)=n
Fn13872(m,64,9026084,c+96)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s: *_i32(a,uint32(c)+112)=V
Fn13872(m,64,9515269,c+112)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I:Fn13872(m,64,9028239,0)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
H:t=0
u=a9
aI:if u==0{goto e
}
dr=int32(*_u8(a,uint32(u)+4))
if dr&64!=0{goto e
}
ds= *_i32(a,uint32(u))
bf=ds-1
*_i32(a,uint32(u))=bf
if bf!=0{goto e
}
Fn11415(m,u)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
e:if t==0{goto f
}
du=int32(*_u8(a,uint32(t)+4))
if du&64!=0{goto f
}
dv= *_i32(a,uint32(t))
bg=dv-1
*_i32(a,uint32(t))=bg
if bg!=0{goto f
}
Fn11415(m,t)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
f:N=m.G0
g=N+ -64
m.G0=g
dx= *_i32(a,uint32(l1)+4)
dy= *(*int32)(unsafe.Add(a,_consts[34]))
dz= *_i32(a,uint32(dy)+104)
O= *_i32(a,uint32(l1)+24)
if O!=0{goto aJ
}
br= *_i32(a,uint32(l1)+28)
if br==0{goto aK
}
ar= *_i32(a,uint32(br)+12)
l= *_i32(a,uint32(ar)+8)
dR=int32(*_u16(a,uint32(ar)+2))
if dR!=0{goto aL
}
bC=0
aM:d2=Fn11865(m,l,bC)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
i=d2
g:d4=28088956
bD= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(N+-48))=bD
*(*int32)(unsafe.Add(a,_consts[38]))=bD+1
bE=0
*_i32(a,uint32(g)+4)=bE
*_i32(a,uint32(g)+8)=dz
*_i32(a,uint32(g)+12)=dx
*_i32(a,uint32(g))=i
d5=Fn13852(m,bE,8432967,g)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
bF= *_i32(a,uint32(i)+4)
if bF&64!=0{goto h
}
d7= *_i32(a,uint32(i))
bG=d7-1
*_i32(a,uint32(i))=bG
if bG!=0{goto h
}
if bF&128!=0{goto aN
}
Fn11415(m,i)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
h:d9= *(*int32)(unsafe.Add(a,_consts[26]))
au=m.T0[d9].(func(*base.Module,int32)int32)(m,d5)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
m.G0=g- -64
j=Fn13712(m,au,0)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[37]))
dl= *_i64(a,uint32(j)+8)
if dl==0{goto aO
}
a7=dl
aP:av= *_i32(a,uint32(bH)+16)
ee= *_i32(a,uint32(bH)+12)
bI= *_i32(a,uint32(av+(ee|base.I32_wrap_i64(a7))<<2))
if bI== -1{goto aQ
}
aw=bI+av
bJ= *_i32(a,uint32(aw)+24)
if bJ==j{ay=aw
goto z
}
T=aw
U=bJ
aR:hr= *_i64(a,uint32(T)+16)
if hr!=a7{goto i
}
if U==0{goto i
}
bK= *_i32(a,uint32(U)+16)
ef= *_i32(a,uint32(j)+16)
if bK!=ef{goto i
}
eg=Fn37983(m,U+20,j+20,bK)
a=m.M
if eg==0{ay=T
goto z
}
i:bL= *_i32(a,uint32(T)+12)
if bL== -1{goto aS
}
ax=bL+av
bM= *_i32(a,uint32(ax)+24)
if bM!=j{T=ax
U=bM
goto aR
}
ay=ax
z:az=ay
A:if az!=0{t=j
u=au
goto aI
}
aM=j
Y=au
goto x
aT: *_i32(a,uint32(g)+36)=8939093
*_i32(a,uint32(g)+32)=l
Fn13872(m,64,9026084,N+-32)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aU: *_i32(a,uint32(g)+52)=8937604
*_i32(a,uint32(g)+48)=h
Fn13872(m,64,9026084,N+-16)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aJ:h= *_i32(a,uint32(O)+8)
dA=int32(*_u16(a,uint32(O)+2))
if dA==0{goto aV
}
bh= *_i32(a,uint32(h)+16)
bi= *(*int32)(unsafe.Add(a,_consts[39]))
bj= *_i32(a,uint32(bi)+260)
ap= *_i32(a,uint32(bj)+16)
if bh==ap{goto aW
}
z=bh
aq=bi
aX:bl= *_i32(a,uint32(aq)+264)
dG= *_i32(a,uint32(bl)+16)
if dG==z{goto aY
}
P=z
bn=aq
aZ:bo= *_i32(a,uint32(bn)+84)
dK= *_i32(a,uint32(bo)+16)
if dK!=P{goto a0
}
bp=20
dL=Fn13678(m,h+bp,P,bo+bp,P)
a=m.M
if dL!=0{goto a1
}
bq=3
a2:Q=bq
j:if Q!=0{goto aU
}
dM=int32(*_u16(a,uint32(O)+2))
dN=Fn11865(m,h,dM)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
i=dN
goto g
aV:dB=Fn11865(m,h,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
i=dB
goto g
aW:bk=20
dD=Fn13678(m,h+bk,ap,bj+bk,ap)
a=m.M
if dD!=0{dE= *(*int32)(unsafe.Add(a,_consts[39]))
dF= *_i32(a,uint32(h)+16)
z=dF
aq=dE
goto aX
}
Q=1
goto j
aY:bm=20
dH=Fn13678(m,h+bm,z,bl+bm,z)
a=m.M
if dH!=0{dI= *(*int32)(unsafe.Add(a,_consts[39]))
dJ= *_i32(a,uint32(h)+16)
P=dJ
bn=dI
goto aZ
}
Q=2
goto j
a0:Q=0
goto j
a1:bq=0
goto a2
aK:dP= *(*int32)(unsafe.Add(a,_consts[39]))
dQ= *_i32(a,uint32(dP)+12)
i=dQ
goto g
aL:bs= *_i32(a,uint32(l)+16)
bt= *(*int32)(unsafe.Add(a,_consts[39]))
bu= *_i32(a,uint32(bt)+260)
as= *_i32(a,uint32(bu)+16)
if bs==as{goto a3
}
A=bs
at=bt
a4:bw= *_i32(a,uint32(at)+264)
dV= *_i32(a,uint32(bw)+16)
if dV==A{goto a5
}
R=A
by=at
a6:bz= *_i32(a,uint32(by)+84)
dZ= *_i32(a,uint32(bz)+16)
if dZ!=R{goto a7
}
bA=20
d0=Fn13678(m,l+bA,R,bz+bA,R)
a=m.M
if d0!=0{goto a8
}
bB=3
a9:S=bB
k:if S!=0{goto aT
}
d1=int32(*_u16(a,uint32(ar)+2))
bC=d1
goto aM
a3:bv=20
dS=Fn13678(m,l+bv,as,bu+bv,as)
a=m.M
if dS!=0{dT= *(*int32)(unsafe.Add(a,_consts[39]))
dU= *_i32(a,uint32(l)+16)
A=dU
at=dT
goto a4
}
S=1
goto k
a5:bx=20
dW=Fn13678(m,l+bx,A,bw+bx,A)
a=m.M
if dW!=0{dX= *(*int32)(unsafe.Add(a,_consts[39]))
dY= *_i32(a,uint32(l)+16)
R=dY
by=dX
goto a6
}
S=2
goto k
a7:S=0
goto k
a8:bB=0
goto a9
aN:Fn38023(m,i)
a=m.M
goto h
aO:hp=Fn13772(m,j)
a=m.M
hq= *_i64(a,uint32(j)+8)
a7=hq
goto aP
aQ:az=0
goto A
aS:az=0
goto A
J:bN=8937326
goto K
L:bO=20
ei= *_i32(a,uint32(aB)+16)
ej= *_i32(a,uint32(k)+16)
ek=Fn13786(m,aB+bO,ei,9165863,1,k+bO,ej)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
aC=ek
goto q
M:aH=0
goto u
t:aH=base.B2i32(uint32(r)<uint32(r))-base.B2i32(uint32(r)<uint32(r))
goto u
O:aG=1
bW=bT-aG
if bW!=0{aE=aE+aG
aF=aF+aG
bT=bW
goto N
}
goto t
P:hs=Fn13772(m,f)
a=m.M
ht= *_i64(a,uint32(f)+8)
a8=ht
goto Q
R:B=0
goto w
T:B=0
goto w
U:hv= *_i64(a,uint32(B))
*_i64(a,uint32(B))=hv|1
aM=f
Y=V
goto x
V:eG= *_i32(a,uint32(b)+4)
Fn13886(m,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto W
X:eJ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=eJ|1024
eK=Fn13884(m)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
*_i32(a,uint32(b)+40)=eK
eM=Fn13884(m)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
*_i32(a,uint32(b)+216)=eM
goto Y
Z:eR= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=eR+1
goto aa
ab:eU=int32(*_u8(a,uint32(C)+4))
if eU&64==0{goto ba
}
bb: *_i32(a,uint32(b)+356)=C
goto ac
ba:eV= *_i32(a,uint32(C))
*_i32(a,uint32(C))=eV+1
goto bb
ad: *_i32(a,uint32(b)+16)=b2|536870912
goto ae
af:n= *_i32(a,uint32(p)+8)
eX=int32(*_u16(a,uint32(p)+2))
if eX!=0{goto bc
}
cd=0
bd:e8=Fn11865(m,n,cd)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
*_i32(a,uint32(b)+8)=e8
goto ag
bc:b3= *_i32(a,uint32(n)+16)
b4= *(*int32)(unsafe.Add(a,_consts[39]))
b5= *_i32(a,uint32(b4)+260)
aN= *_i32(a,uint32(b5)+16)
if b3==aN{goto be
}
D=b3
aO=b4
bf:b7= *_i32(a,uint32(aO)+264)
e1= *_i32(a,uint32(b7)+16)
if e1==D{goto bg
}
aa=D
b9=aO
bh:ca= *_i32(a,uint32(b9)+84)
e5= *_i32(a,uint32(ca)+16)
if e5!=aa{goto bi
}
cb=20
e6=Fn13678(m,n+cb,aa,ca+cb,aa)
a=m.M
if e6!=0{goto bj
}
cc=3
bk:ab=cc
l:if ab!=0{goto aH
}
e7=int32(*_u16(a,uint32(p)+2))
cd=e7
goto bd
be:b6=20
eY=Fn13678(m,n+b6,aN,b5+b6,aN)
a=m.M
if eY!=0{eZ= *(*int32)(unsafe.Add(a,_consts[39]))
e0= *_i32(a,uint32(n)+16)
D=e0
aO=eZ
goto bf
}
ab=1
goto l
bg:b8=20
e2=Fn13678(m,n+b8,D,b7+b8,D)
a=m.M
if e2!=0{e3= *(*int32)(unsafe.Add(a,_consts[39]))
e4= *_i32(a,uint32(n)+16)
aa=e4
b9=e3
goto bh
}
ab=2
goto l
bi:ab=0
goto l
bj:cc=0
goto bk
ah:cf=0
Fn11870(m,b+344,ce,cf,1,cf)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto ai
aj:cg= *(*int32)(unsafe.Add(a,_consts[24]))
fb= *_i32(a,uint32(x)+8)
ch=Fn11462(m,fb<<3)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
fd= *_i32(a,uint32(x)+8)
if fd==0{goto bl
}
ac=ch
aP=x+12
ci=a9
bm:aQ= *_i32(a,uint32(aP))
o= *_i32(a,uint32(aQ)+8)
fe=int32(*_u16(a,uint32(aQ)+2))
if fe!=0{goto bn
}
ct=0
bo:cu=Fn11865(m,o,ct)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
*_i32(a,uint32(ac))=cu
fq=Fn13712(m,cu,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
*_i32(a,uint32(ac+4))=fq
cv=ci+1
cw= *_i32(a,uint32(x)+8)
if uint32(cv)<uint32(cw){ac=ac+8
aP=aP+4
ci=cv
goto bm
}
cx=cw
bp: *_i32(a,uint32(cg)+328)=ch
*_i32(a,uint32(cg)+312)=cx
goto ak
bl:cx=0
goto bp
bn:cj= *_i32(a,uint32(o)+16)
ck= *(*int32)(unsafe.Add(a,_consts[39]))
cl= *_i32(a,uint32(ck)+260)
aR= *_i32(a,uint32(cl)+16)
if cj==aR{goto bq
}
E=cj
aS=ck
br:cn= *_i32(a,uint32(aS)+264)
fi= *_i32(a,uint32(cn)+16)
if fi==E{goto bs
}
ad=E
cp=aS
bt:cq= *_i32(a,uint32(cp)+84)
fm= *_i32(a,uint32(cq)+16)
if fm!=ad{goto bu
}
cr=20
fn=Fn13678(m,o+cr,ad,cq+cr,ad)
a=m.M
if fn!=0{goto bv
}
cs=3
bw:ae=cs
m:if ae!=0{goto aG
}
fo=int32(*_u16(a,uint32(aQ)+2))
ct=fo
goto bo
bq:cm=20
ff=Fn13678(m,o+cm,aR,cl+cm,aR)
a=m.M
if ff!=0{fg= *(*int32)(unsafe.Add(a,_consts[39]))
fh= *_i32(a,uint32(o)+16)
E=fh
aS=fg
goto br
}
ae=1
goto m
bs:co=20
fj=Fn13678(m,o+co,E,cn+co,E)
a=m.M
if fj!=0{fk= *(*int32)(unsafe.Add(a,_consts[39]))
fl= *_i32(a,uint32(o)+16)
ad=fl
cp=fk
goto bt
}
ae=2
goto m
bu:ae=0
goto m
bv:cs=0
goto bw
al:if ba!=0{goto bx
}
by:aT= *_i32(a,uint32(b)+312)
aU=aT+1
*_i32(a,uint32(b)+312)=aU
fv= *_i32(a,uint32(b)+348)
if fv!=0{goto bz
}
cC=aU
bA:fw= *_i32(a,uint32(b)+328)
cD=Fn11463(m,fw,cC<<3)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
*_i32(a,uint32(b)+328)=cD
fy= *(*int32)(unsafe.Add(a,_consts[40]))
af= *_i32(a,uint32(fy)+4)
fz=int32(*_u8(a,uint32(af)+4))
if fz&64!=0{goto bB
}
fA= *_i32(a,uint32(af))
*_i32(a,uint32(af))=fA+1
fB= *_i32(a,uint32(b)+328)
cE=fB
bC:cF=aT<<3
*_i32(a,uint32(cE+cF))=af
v=Fn11437(m)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD=0
*_u8(a,uint32(v)+28)=uint8(fD)
*_i64(a,uint32(v)+20)=7887331704433110645
*_i64(a,uint32(v))=94489280513
*_i32(a,uint32(v)+16)=8
*_i64(a,uint32(v)+8)=0
fE= *_i32(a,uint32(b)+328)
*_i32(a,uint32(fE+cF)+4)=v
fF= *_i32(a,uint32(b)+348)
if fF!=0{goto bD
}
bE: *_i32(a,uint32(b)+280)=28090792
Fn11954(m,b)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
goto am
bx:Fn11871(m,c+136,ba,0,c+120)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
cy= *_i32(a,uint32(c)+140)
if cy&29360128!=0{goto y
}
cz=cy&262143
if cz!=16{goto bF
}
cA=4
bG: *_i32(a,uint32(b)+348)=cA
hw= *_i64(a,uint32(c)+136)
*_i64(a,uint32(c)+72)=hw
Fn13621(m,c+72,0)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
goto by
bF:if cz!=64{goto y
}
cA=6
goto bG
bz:cB=aT+2
*_i32(a,uint32(b)+312)=cB
cC=cB
goto bA
bB:cE=cD
goto bC
bD:fG= *(*int32)(unsafe.Add(a,_consts[41]))
ag= *_i32(a,uint32(fG)+4)
fH=int32(*_u8(a,uint32(ag)+4))
if fH&64==0{goto bH
}
bI:cG=aU<<3
fJ= *_i32(a,uint32(b)+328)
*_i32(a,uint32(cG+fJ))=ag
s=Fn11437(m)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
*_i64(a,uint32(s))=94489280513
fL=0
*_u8(a,uint32(s)+30)=uint8(fL)
hx= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(s)+20)=hx
fM=int32(*(*uint16)(unsafe.Add(a,_consts[43])))
*_u16(a,uint32(s)+28)=uint16(fM)
*_i32(a,uint32(s)+16)=10
*_i64(a,uint32(s)+8)=0
fN= *_i32(a,uint32(b)+328)
*_i32(a,uint32(fN+cG)+4)=s
goto bE
bH:fI= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=fI+1
goto bI
an:Fn13378(m,b)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
goto ao
ap:fT= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=fT|512
goto aq
ar:if p!=0{goto bJ
}
f7= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(c)+128)=13
*_i32(a,uint32(c)+120)=b
f8=Fn13284(m,f7,e,c+120)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if f8==0{goto as
}
cK= *_i32(a,uint32(e)+4)
if cK&64!=0{goto n
}
ga= *_i32(a,uint32(e))
cL=ga-1
*_i32(a,uint32(e))=cL
if cL!=0{goto n
}
if cK&128!=0{goto bK
}
Fn11415(m,e)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
n:Fn13350(m,b)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
Fn13373(m,b)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
ge= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=ge|8
gf=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if gf!=1{goto b
}
Fn13612(m,b,e)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
goto b
bJ:fY= *_i32(a,uint32(b)+8)
ah=Fn12027(m,fY,0,128)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if ah==0{goto c
}
cH= *(*int32)(unsafe.Add(a,_consts[45]))
f0=int32(*_u8(a,uint32(ah)))
if f0==1{goto bL
}
if cH&8192==0{goto B
}
f1= *_i32(a,uint32(ah)+360)
f2= *_i32(a,uint32(b)+360)
if f1!=f2{goto c
}
B:f3=Fn13384(m,b,ah,e,0)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
if f3==0{goto c
}
cI= *_i32(a,uint32(e)+4)
if cI&64!=0{goto b
}
f5= *_i32(a,uint32(e))
cJ=f5-1
*_i32(a,uint32(e))=cJ
if cJ!=0{goto b
}
if cI&128!=0{goto bM
}
Fn11415(m,e)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto b
bL:if cH&16==0{goto B
}
goto c
bM:Fn38023(m,e)
a=m.M
goto b
bK:Fn38023(m,e)
a=m.M
goto n
at:gk= *_i32(a,uint32(F)+68)
cN=gk
goto au
az:cY=6
goto aA
aB:c0=a0
c1=a0<<4
bN:c2=c1+256
a1=c0+16
if uint32(a1)<=uint32(J){c0=a1
c1=c2
goto bN
}
*(*int32)(unsafe.Add(a,_consts[36]))=a1
gF= *_i32(a,uint32(I)+124)
c3=Fn11463(m,gF,c2)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
*_i32(a,uint32(I)+124)=c3
c4=c3
goto aC
aD:c5=6
goto aE
C:ha= *(*int32)(unsafe.Add(a,_consts[26]))
dg=m.T0[ha].(func(*base.Module,int32)int32)(m,aj)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
hc= *_i32(a,uint32(dg)+4)
a6=df+ak<<4
*_i32(a,uint32(a6)+12)=0
*_i32(a,uint32(a6))=dg
if(g0|hc)&64!=0{goto bO
}
dh=262
bP: *_i32(a,uint32(a6)+8)=dh
hd=144
*_u8(a,uint32(d)+24)=uint8(hd)
if l2==0{goto b
}
he=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if he&32==0{goto b
}
hf= *_i32(a,uint32(b)+312)
if hf!=0{goto b
}
hg= *_i32(a,uint32(b)+316)
if hg!=0{goto b
}
hh= *_i32(a,uint32(b)+324)
if hh!=0{goto b
}
if p==0{goto bQ
}
bR:am= *(*int32)(unsafe.Add(a,_consts[34]))
hm= *_i32(a,uint32(am)+4)
*_i32(a,uint32(am)+4)=hm|65536
dk= *_i32(a,uint32(am)+56)
*_i32(a,uint32(am)+56)=dk+4
hn=145
*_u8(a,uint32(d)+24)=uint8(hn)
ho=0
*_u8(a,uint32(d)+27)=uint8(ho)
*_i32(a,uint32(d)+16)=dk
*_i32(a,uint32(d)+12)= -1
goto b
bS:g9= *_i32(a,uint32(K)+124)
df=g9
goto C
aF:w=0
bT:if w==0{goto o
}
gM=int32(*_u8(a,uint32(w)+4))
if gM&64!=0{goto o
}
gN= *_i32(a,uint32(w))
c6=gN-1
*_i32(a,uint32(w))=c6
if c6!=0{goto o
}
Fn11415(m,w)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
o:gP=28088956
c7= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=c7+1
gQ= *_i32(a,uint32(l1)+4)
gR= *(*int32)(unsafe.Add(a,_consts[34]))
gS= *_i32(a,uint32(gR)+104)
*_i32(a,uint32(c+16))=c7
c8=0
*_i32(a,uint32(c))=c8
*_i32(a,uint32(c)+4)=ai
*_i32(a,uint32(c)+8)=gS
*_i32(a,uint32(c)+12)=gQ
gT=Fn13852(m,c8,8432992,c)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
gV= *(*int32)(unsafe.Add(a,_consts[26]))
aj=m.T0[gV].(func(*base.Module,int32)int32)(m,gT)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
gX= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(c)+128)=13
*_i32(a,uint32(c)+120)=b
gY=Fn13284(m,gX,aj,c+120)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
if gY==0{w=aj
goto bT
}
g0= *_i32(a,uint32(aj)+4)
K= *(*int32)(unsafe.Add(a,_consts[34]))
ak= *_i32(a,uint32(K)+116)
*_i32(a,uint32(K)+116)=ak+1
a3= *(*int32)(unsafe.Add(a,_consts[36]))
if uint32(ak)<uint32(a3){goto bS
}
c9=a3
da=a3<<4
bU:db=da+256
a4=c9+16
if uint32(a4)<=uint32(ak){c9=a4
da=db
goto bU
}
*(*int32)(unsafe.Add(a,_consts[36]))=a4
g1= *_i32(a,uint32(K)+124)
dc=Fn11463(m,g1,db)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
*_i32(a,uint32(K)+124)=dc
df=dc
goto C
bO:dh=6
goto bP
bQ:hi=1
*_u8(a,uint32(d)+26)=uint8(hi)
di= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(c)+120)=di
hj= *_i32(a,uint32(di)+4)
if hj&64!=0{goto bV
}
dj=262
bW: *_i32(a,uint32(c)+128)=dj
hk=Fn11872(m,c+120)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
*_i32(a,uint32(d)+8)=hk
goto bR
bV:dj=6
goto bW
}
func Fn13623(m*base.Module,l0 int32){a:=m.M
var aO,cU,s,b,L,cV,aP,cW,N,aQ,cX,O,cY,cZ,aR,c0 int32
var aS,c1,c2,aT,aU,at,aV,u,c3,aW,c4,aX,c5,c6,aY,c7 int32
var aZ,c8,v,c9,da,a0,db,P,dc,dd,a1,de,Q,df,dg,a2 int32
var dh,w,di,dj,a3,dk,c,dl,dm,a4,dn,do,dp,dq,a5,dr int32
var R,a6,ds,S,dt,du,a7,dv,dw,T,dx,dy,a8,dz,a9,dA int32
var dB,dC,dD,dE,U,ba,au,V,dF,dG,bb,dH,dI,av,W,dJ int32
var dK,bc,dL,bd,dM,dN,dO,X,be,t,bf,Y,x,dP,dQ,bg int32
var dR,dS,Z,aa,y,dT,dU,bh,dV,dW,dX,n,z,dY,dZ,bi int32
var d0,d1,d2,ab,d3,bj,aw,bk,bl,d4,ac,bm,bn,ax,ay,ad int32
var d5,d6,bo,d7,d8,A,az,aA,ae,d9,ea,bp,eb,bq,ec,aB int32
var B,ed,aC,aD,br,bs,af,ee,ef,bt,eg,eh,ag,bu,aE,ei int32
var bv,ej,aF,bw,bx,by,ek,aG,bz,ah,bA,el,o,em,bB,en int32
var bC,eo,bD,ep,bE,bF,eq,bG,bH,er,bI,es,aH,bJ,ai,bK int32
var et,p,eu,bL,ev,bM,ew,bN,ex,bO,bP,ey,bQ,bR,ez,bS int32
var eA,bT,eB,aj,bU,eC,q,eD,ak,eE,eF,bV,eG,C,eH,eI int32
var bW,eJ,d,eK,eL,bX,eM,eN,eO,eP,aI,bY,eQ,eR,bZ,b0 int32
var eS,b1,b2,eT,eU,eV,b3,eW,al,b4,eX,r,eY,eZ,e0,b5 int32
var e1,b6,e2,e3,D,e4,e5,b7,e6,e,e7,e8,b8,e9,fa,fb int32
var b9,ca,fc,fd,fe,ff,fg,f,fh,fi,cb,fj,fk,fl,E,fm int32
var fn,cc,g,fo,fp,cd,fq,fr,fs,aJ,ce,am,cf,ft,aK,fu int32
var cg,ch,ci,fv,cj,aL,ck,an,cl,fw,aM,fx,cm,cn,co,fy int32
var cp,cq,fz,ao,cr,fA,F,fB,G,cs,fC,ct,fD,fE,h,fF int32
var fG,cu,fH,fI,fJ,cv,cw,fK,ap,fL,fM,cx,cy,fN,aq,cz int32
var fO,H,fP,fQ,fR,i,fS,fT,cA,fU,fV,fW,cB,cC,fX,fY int32
var cD,fZ,ar,cE,f0,j,f1,f2,f3,f4,aN,f5,cF,I,f6,f7 int32
var cG,k,f8,f9,cH,ga,gb,gc,cI,cJ,gd,cK,cL,ge,gf,cM int32
var l,gg,gh,cN,gi,gj,gk,gl,as,cO,gm,J,cP,gn,cQ,gp int32
var gq,K,cR,gr,cS,gs,cT,gt,gu int32
var gv,gw int64
aO=0
cU=m.G0
s=cU-16
m.G0=s
b= *_i32(a,uint32(l0))
L= *_i32(a,uint32(b)+16)
if L&128!=0{goto b
}
cV= *_i32(a,uint32(l0)+8)
if cV==14{goto b
}
if L&134217728!=0{goto W
}
c7= *_i32(a,uint32(b)+12)
aZ=c7-1
*_i32(a,uint32(b)+12)=aZ
if aZ!=0{goto b
}
c8=int32(*_u8(a,uint32(b)))
switch c8-1{case 0:goto X
case 1:goto Y
default:}
b:m.G0=s+16
return
W:aP= *_i32(a,uint32(b)+180)
if aP!=0{goto Z
}
aa:at= *_i32(a,uint32(b)+32)
if at==0{goto b
}
aV= *_i32(a,uint32(b)+24)
if aV<=0{goto b
}
u=at
ab:c3=int32(*_u8(a,uint32(u+9)))
if c3==0{goto D
}
aW= *_i32(a,uint32(u))
c4= *_i32(a,uint32(aW))
aX=c4-1
*_i32(a,uint32(aW))=aX
if aX!=0{goto D
}
c5= *_i32(a,uint32(u))
Fn13802(m,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
D:aY=u+16
if uint32(aY)<uint32(at+aV<<4){u=aY
goto ab
}
goto b
Z:cW= *_i32(a,uint32(b)+176)
N=cW
aQ=aP<<5
ac:cX=int32(*_u8(a,uint32(N+8)))
if cX==0{goto e
}
O= *_i32(a,uint32(N))
cY= *_i32(a,uint32(O)+24)
if cY!=b{goto e
}
cZ=int32(*_u8(a,uint32(O)+9))
if cZ==0{goto e
}
aR= *_i32(a,uint32(O))
c0= *_i32(a,uint32(aR))
aS=c0-1
*_i32(a,uint32(aR))=aS
if aS!=0{goto e
}
c1= *_i32(a,uint32(O))
Fn13802(m,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
e:aT=32
aU=aQ-aT
if aU!=0{N=N+aT
aQ=aU
goto ac
}
goto aa
a:return
X:E= *_i32(a,uint32(b)+356)
if E==0{goto p
}
fm=int32(*_u8(a,uint32(E)+4))
if fm&64!=0{goto p
}
fn= *_i32(a,uint32(E))
cc=fn-1
*_i32(a,uint32(E))=cc
if cc!=0{goto p
}
Fn38023(m,E)
a=m.M
p:g= *_i32(a,uint32(b)+352)
if g==0{goto f
}
fo=int32(*_u8(a,uint32(g)+4))
if fo&64!=0{goto f
}
fp= *_i32(a,uint32(g))
cd=fp-1
*_i32(a,uint32(g))=cd
if cd!=0{goto f
}
Fn13313(m,g)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
fr=int32(*_u8(a,uint32(g)+4))
if fr&128!=0{goto ad
}
Fn11415(m,g)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
f:aJ= *_i32(a,uint32(b)+32)
if aJ!=0{goto ae
}
af:aL= *_i32(a,uint32(b)+36)
if aL!=0{goto ag
}
ah:cq= *_i32(a,uint32(b)+124)
if cq!=0{goto ai
}
aj:Fn13313(m,b+104)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
ap= *_i32(a,uint32(b)+4)
fL=int32(*_u8(a,uint32(ap)+4))
if fL&64!=0{goto E
}
fM= *_i32(a,uint32(ap))
cx=fM-1
*_i32(a,uint32(ap))=cx
if cx!=0{goto E
}
Fn38023(m,ap)
a=m.M
E:cy= *_i32(a,uint32(b)+68)
if cy!=0{goto ak
}
al:Fn13313(m,b+48)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
fY= *_i32(a,uint32(b)+184)
if fY!=0{goto am
}
an:cK= *_i32(a,uint32(b)+284)
if cK!=0{goto ao
}
ap:cL= *_i32(a,uint32(b)+288)
if cL!=0{goto aq
}
ar:ge= *_i32(a,uint32(b)+312)
if ge!=0{goto as
}
at:cM= *_i32(a,uint32(b)+224)
if cM!=0{goto au
}
av:l= *_i32(a,uint32(b)+344)
if l==0{goto g
}
gg=int32(*_u8(a,uint32(l)+4))
if gg&64!=0{goto g
}
gh= *_i32(a,uint32(l))
cN=gh-1
*_i32(a,uint32(l))=cN
if cN!=0{goto g
}
Fn13313(m,l)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
gj=int32(*_u8(a,uint32(l)+4))
if gj&128!=0{goto aw
}
Fn11415(m,l)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
g:gl= *_i32(a,uint32(b)+316)
if gl!=0{goto ax
}
ay:Fn38023(m,b)
a=m.M
goto b
Y:if L&4194304!=0{goto q
}
if L&131072!=0{goto h
}
v= *_i32(a,uint32(b)+8)
if v==0{goto h
}
c9=int32(*_u8(a,uint32(v)+4))
if c9&64!=0{goto h
}
da= *_i32(a,uint32(v))
a0=da-1
*_i32(a,uint32(v))=a0
if a0!=0{goto h
}
Fn11415(m,v)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
h:P= *_i32(a,uint32(b)+4)
dc=int32(*_u8(a,uint32(P)+4))
if dc&64!=0{goto F
}
dd= *_i32(a,uint32(P))
a1=dd-1
*_i32(a,uint32(P))=a1
if a1!=0{goto F
}
Fn11415(m,P)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
F:Q= *_i32(a,uint32(b)+360)
df=int32(*_u8(a,uint32(Q)+4))
if df&64!=0{goto G
}
dg= *_i32(a,uint32(Q))
a2=dg-1
*_i32(a,uint32(Q))=a2
if a2!=0{goto G
}
Fn11415(m,Q)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
G:w= *_i32(a,uint32(b)+356)
if w==0{goto r
}
di=int32(*_u8(a,uint32(w)+4))
if di&64!=0{goto r
}
dj= *_i32(a,uint32(w))
a3=dj-1
*_i32(a,uint32(w))=a3
if a3!=0{goto r
}
Fn11415(m,w)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
r:c= *_i32(a,uint32(b)+344)
if c==0{goto i
}
dl=int32(*_u8(a,uint32(c)+4))
if dl&64!=0{goto i
}
dm= *_i32(a,uint32(c))
a4=dm-1
*_i32(a,uint32(c))=a4
if a4!=0{goto i
}
Fn13313(m,c)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do=int32(*_u8(a,uint32(c)+4))
if do&128!=0{goto az
}
Fn11415(m,c)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
i:dq= *_i32(a,uint32(b)+312)
if dq==0{goto H
}
a5=4
dr=int32(*_u8(a,uint32(b)+18))
if dr&a5!=0{goto H
}
R=a5
a6=aO
aA:ds= *_i32(a,uint32(b)+328)
S= *_i32(a,uint32(ds+R-4))
dt=int32(*_u8(a,uint32(S)+4))
if dt&64!=0{goto I
}
du= *_i32(a,uint32(S))
a7=du-1
*_i32(a,uint32(S))=a7
if a7!=0{goto I
}
Fn11415(m,S)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
I:dw= *_i32(a,uint32(b)+328)
T= *_i32(a,uint32(dw+R))
dx=int32(*_u8(a,uint32(T)+4))
if dx&64!=0{goto J
}
dy= *_i32(a,uint32(T))
a8=dy-1
*_i32(a,uint32(T))=a8
if a8!=0{goto J
}
Fn11415(m,T)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
J:a9=a6+1
dA= *_i32(a,uint32(b)+312)
if uint32(a9)<uint32(dA){R=R+8
a6=a9
goto aA
}
dB= *_i32(a,uint32(b)+328)
Fn11415(m,dB)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
H:dD= *_i32(a,uint32(b)+316)
if dD==0{goto q
}
dE= *_i32(a,uint32(b)+316)
if dE!=0{goto aB
}
aC:dN= *_i32(a,uint32(b)+332)
Fn11415(m,dN)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
X= *_i32(a,uint32(b)+336)
if X!=0{goto aD
}
aE:ac= *_i32(a,uint32(b)+340)
if ac!=0{goto aF
}
q:aG= *_i32(a,uint32(b)+32)
if aG!=0{goto aG
}
aH:aH= *_i32(a,uint32(b)+36)
if aH!=0{goto aI
}
aJ:bT= *_i32(a,uint32(b)+124)
if bT!=0{goto aK
}
aL:Fn13313(m,b+104)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
Fn13313(m,b+48)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV= *_i32(a,uint32(b)+184)
if eV==0{goto K
}
b3= *_i32(a,uint32(b)+180)
if b3==0{goto K
}
eW= *_i32(a,uint32(b)+176)
al=eW
b4=b3<<5
aM:eX=int32(*_u8(a,uint32(al+8)))
if eX==0{goto c
}
r= *_i32(a,uint32(al))
eY= *_i32(a,uint32(r)+24)
if b!=eY{goto aN
}
aO:e0=int32(*_u8(a,uint32(r)+9))
if e0==0{goto L
}
b5= *_i32(a,uint32(r))
e1= *_i32(a,uint32(b5))
b6=e1-1
*_i32(a,uint32(b5))=b6
if b6!=0{goto L
}
e2= *_i32(a,uint32(r))
Fn13802(m,e2)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
L:D= *_i32(a,uint32(r)+16)
if D==0{goto s
}
e4=int32(*_u8(a,uint32(D)+4))
if e4&64!=0{goto s
}
e5= *_i32(a,uint32(D))
b7=e5-1
*_i32(a,uint32(D))=b7
if b7!=0{goto s
}
Fn11415(m,D)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
s:e= *_i32(a,uint32(r)+20)
if e==0{goto c
}
e7=int32(*_u8(a,uint32(e)+4))
if e7&64!=0{goto c
}
e8= *_i32(a,uint32(e))
b8=e8-1
*_i32(a,uint32(e))=b8
if b8!=0{goto c
}
Fn13313(m,e)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
fa=int32(*_u8(a,uint32(e)+4))
if fa&128!=0{goto aP
}
Fn11415(m,e)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
c:b9=32
ca=b4-b9
if ca!=0{al=al+b9
b4=ca
goto aM
}
K:Fn13313(m,b+160)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
fd= *_i32(a,uint32(b)+312)
if fd==0{goto M
}
fe=int32(*_u8(a,uint32(b)+18))
if fe&4==0{goto M
}
ff= *_i32(a,uint32(b)+328)
Fn11415(m,ff)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
M:f= *_i32(a,uint32(b)+352)
if f==0{goto b
}
fh=int32(*_u8(a,uint32(f)+4))
if fh&64!=0{goto b
}
fi= *_i32(a,uint32(f))
cb=fi-1
*_i32(a,uint32(f))=cb
if cb!=0{goto b
}
Fn13313(m,f)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk=int32(*_u8(a,uint32(f)+4))
if fk&128!=0{goto aQ
}
Fn11415(m,f)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
goto b
az:Fn38023(m,c)
a=m.M
goto i
aB:U=4
ba=0
aR:au= *_i32(a,uint32(b)+332)
V= *_i32(a,uint32(au+U-4))
dF=int32(*_u8(a,uint32(V)+4))
if dF&64!=0{av=au
goto N
}
dG= *_i32(a,uint32(V))
bb=dG-1
*_i32(a,uint32(V))=bb
if bb!=0{av=au
goto N
}
Fn11415(m,V)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI= *_i32(a,uint32(b)+332)
av=dI
N:W= *_i32(a,uint32(U+av))
dJ=int32(*_u8(a,uint32(W)+4))
if dJ&64!=0{goto O
}
dK= *_i32(a,uint32(W))
bc=dK-1
*_i32(a,uint32(W))=bc
if bc!=0{goto O
}
Fn11415(m,W)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
O:bd=ba+1
dM= *_i32(a,uint32(b)+316)
if uint32(bd)<uint32(dM){U=U+8
ba=bd
goto aR
}
goto aC
aD:be= *_i32(a,uint32(X))
if be!=0{goto aS
}
bl=X
aT:Fn11415(m,bl)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto aE
aS:t=0
bf=be
Y=X
aU:x= *_i32(a,uint32(bf))
if x==0{Z=Y
goto t
}
dP=int32(*_u8(a,uint32(x)+4))
if dP&64!=0{Z=Y
goto t
}
dQ= *_i32(a,uint32(x))
bg=dQ-1
*_i32(a,uint32(x))=bg
if bg!=0{Z=Y
goto t
}
Fn11415(m,x)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(b)+336)
Z=dS
t:aa= *_i32(a,uint32(t+Z))
y= *_i32(a,uint32(aa)+4)
if y==0{n=aa
goto u
}
dT=int32(*_u8(a,uint32(y)+4))
if dT&64!=0{n=aa
goto u
}
dU= *_i32(a,uint32(y))
bh=dU-1
*_i32(a,uint32(y))=bh
if bh!=0{n=aa
goto u
}
Fn11415(m,y)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(b)+336)
dX= *_i32(a,uint32(dW+t))
n=dX
u:z= *_i32(a,uint32(n)+8)
if z==0{ab=n
goto v
}
dY=int32(*_u8(a,uint32(z)+4))
if dY&64!=0{ab=n
goto v
}
dZ= *_i32(a,uint32(z))
bi=dZ-1
*_i32(a,uint32(z))=bi
if bi!=0{ab=n
goto v
}
Fn11415(m,z)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1= *_i32(a,uint32(b)+336)
d2= *_i32(a,uint32(d1+t))
ab=d2
v:Fn11415(m,ab)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
bj=4
aw= *_i32(a,uint32(b)+336)
bk= *_i32(a,uint32(aw+t+bj))
if bk!=0{t=t+bj
bf=bk
Y=aw
goto aU
}
bl=aw
goto aT
aF:bm= *_i32(a,uint32(ac))
if bm!=0{goto aV
}
by=ac
aW:Fn11415(m,by)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto q
aV:bn=bm
ax=ac
ay=aO
aX:ad= *_i32(a,uint32(bn))
d5=int32(*_u8(a,uint32(ad)+4))
if d5&64!=0{A=ax
goto P
}
d6= *_i32(a,uint32(ad))
bo=d6-1
*_i32(a,uint32(ad))=bo
if bo!=0{A=ax
goto P
}
Fn11415(m,ad)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *_i32(a,uint32(b)+340)
A=d8
P:az=ay<<2
aA= *_i32(a,uint32(A+az))
ae= *_i32(a,uint32(aA)+4)
d9=int32(*_u8(a,uint32(ae)+4))
if d9&64!=0{aB=A
B=aA
goto Q
}
ea= *_i32(a,uint32(ae))
bp=ea-1
*_i32(a,uint32(ae))=bp
if bp!=0{aB=A
B=aA
goto Q
}
Fn11415(m,ae)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bq= *_i32(a,uint32(b)+340)
ec= *_i32(a,uint32(bq+az))
aB=bq
B=ec
Q:ed= *_i32(a,uint32(B)+8)
if ed!=0{goto aY
}
bv=B
aZ:Fn11415(m,bv)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
aF= *_i32(a,uint32(b)+340)
bw=ay+1
bx= *_i32(a,uint32(aF+bw<<2))
if bx!=0{bn=bx
ax=aF
ay=bw
goto aX
}
by=aF
goto aW
aY:aC=12
aD=aB
br=B
bs=0
a0:af= *_i32(a,uint32(aC+br))
ee=int32(*_u8(a,uint32(af)+4))
if ee&64!=0{ag=aD
goto R
}
ef= *_i32(a,uint32(af))
bt=ef-1
*_i32(a,uint32(af))=bt
if bt!=0{ag=aD
goto R
}
Fn11415(m,af)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh= *_i32(a,uint32(b)+340)
ag=eh
R:bu=bs+1
aE= *_i32(a,uint32(ag+az))
ei= *_i32(a,uint32(aE)+8)
if uint32(bu)<uint32(ei){aC=aC+4
aD=ag
br=aE
bs=bu
goto a0
}
bv=aE
goto aZ
aG:bz= *_i32(a,uint32(b)+24)
if bz!=0{goto a1
}
bI=aG
a2:Fn11415(m,bI)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto aH
a1:ah=aG
bA=bz<<4
a3:el=int32(*_u8(a,uint32(ah+9)))
if el==0{goto j
}
o= *_i32(a,uint32(ah))
em= *_i32(a,uint32(o))
bB=em-1
*_i32(a,uint32(o))=bB
if bB==0{goto a4
}
bC= *_i32(a,uint32(o)+4)
if bC==26{goto a5
}
bE=o
bF=bC
a6:if bF&-1008!=0{goto j
}
Fn13207(m,bE)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
j:bG=16
bH=bA-bG
if bH!=0{ah=ah+bG
bA=bH
goto a3
}
er= *_i32(a,uint32(b)+32)
bI=er
goto a2
a4:Fn13802(m,o)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto j
a5:eo=int32(*_u8(a,uint32(o)+17))
if eo&2==0{goto j
}
bD= *_i32(a,uint32(o)+8)
ep= *_i32(a,uint32(bD)+4)
bE=bD
bF=ep
goto a6
aI:bJ= *_i32(a,uint32(b)+28)
if bJ!=0{goto a7
}
bS=aH
a8:Fn11415(m,bS)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto aJ
a7:ai=aH
bK=bJ<<4
a9:et=int32(*_u8(a,uint32(ai+9)))
if et==0{goto k
}
p= *_i32(a,uint32(ai))
eu= *_i32(a,uint32(p))
bL=eu-1
*_i32(a,uint32(p))=bL
if bL==0{goto ba
}
bM= *_i32(a,uint32(p)+4)
if bM==26{goto bb
}
bO=p
bP=bM
bc:if bP&-1008!=0{goto k
}
Fn13207(m,bO)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
k:bQ=16
bR=bK-bQ
if bR!=0{ai=ai+bQ
bK=bR
goto a9
}
ez= *_i32(a,uint32(b)+36)
bS=ez
goto a8
ba:Fn13802(m,p)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto k
bb:ew=int32(*_u8(a,uint32(p)+17))
if ew&2==0{goto k
}
bN= *_i32(a,uint32(p)+8)
ex= *_i32(a,uint32(bN)+4)
bO=bN
bP=ex
goto bc
aK:eB= *_i32(a,uint32(b)+120)
aj=eB
bU=bT<<5
bd:eC=int32(*_u8(a,uint32(aj+8)))
if eC==0{goto l
}
q= *_i32(a,uint32(aj))
eD= *_i32(a,uint32(q)+20)
if eD!=b{goto l
}
ak= *_i32(a,uint32(q)+8)
eE=int32(*_u8(a,uint32(ak)+4))
if eE&64!=0{goto S
}
eF= *_i32(a,uint32(ak))
bV=eF-1
*_i32(a,uint32(ak))=bV
if bV!=0{goto S
}
Fn11415(m,ak)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
S:C= *_i32(a,uint32(q)+12)
if C==0{goto w
}
eH=int32(*_u8(a,uint32(C)+4))
if eH&64!=0{goto w
}
eI= *_i32(a,uint32(C))
bW=eI-1
*_i32(a,uint32(C))=bW
if bW!=0{goto w
}
Fn11415(m,C)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
w:d= *_i32(a,uint32(q)+16)
if d==0{goto m
}
eK=int32(*_u8(a,uint32(d)+4))
if eK&64!=0{goto m
}
eL= *_i32(a,uint32(d))
bX=eL-1
*_i32(a,uint32(d))=bX
if bX!=0{goto m
}
Fn13313(m,d)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=int32(*_u8(a,uint32(d)+4))
if eN&128!=0{goto be
}
Fn11415(m,d)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
m:gv= *_i64(a,uint32(q)+24)
*_i64(a,uint32(s))=gv
Fn13621(m,s,0)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
aI= *_i32(a,uint32(q)+36)
if aI==0{goto l
}
bY= *_i32(a,uint32(aI))
if bY!=0{goto bf
}
bZ=aI
bg:b0= *_i32(a,uint32(bZ)+4)
if b0==0{goto l
}
Fn13619(m,b0)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
l:b1=32
b2=bU-b1
if b2!=0{aj=aj+b1
bU=b2
goto bd
}
goto aL
be:Fn38023(m,d)
a=m.M
goto m
bf:Fn13619(m,bY)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR= *_i32(a,uint32(q)+36)
bZ=eR
goto bg
aN:eZ=int32(*_u8(a,uint32(r)+12))
if eZ&8==0{goto c
}
goto aO
aP:Fn38023(m,e)
a=m.M
goto c
aQ:Fn38023(m,f)
a=m.M
goto b
ad:Fn38023(m,g)
a=m.M
goto f
ae:ce= *_i32(a,uint32(b)+24)
if ce!=0{goto bh
}
cj=aJ
bi:Fn38023(m,cj)
a=m.M
goto af
bh:am=aJ
cf=ce<<4
bj:ft=int32(*_u8(a,uint32(am)+9))
if ft==0{goto T
}
aK= *_i32(a,uint32(am))
fu= *_i32(a,uint32(aK))
cg=fu-1
*_i32(a,uint32(aK))=cg
if cg!=0{goto T
}
Fn38023(m,aK)
a=m.M
T:ch=16
ci=cf-ch
if ci!=0{am=am+ch
cf=ci
goto bj
}
fv= *_i32(a,uint32(b)+32)
cj=fv
goto bi
ag:ck= *_i32(a,uint32(b)+28)
if ck!=0{goto bk
}
cp=aL
bl:Fn38023(m,cp)
a=m.M
goto ah
bk:an=aL
cl=ck<<4
bm:fw=int32(*_u8(a,uint32(an)+9))
if fw==0{goto U
}
aM= *_i32(a,uint32(an))
fx= *_i32(a,uint32(aM))
cm=fx-1
*_i32(a,uint32(aM))=cm
if cm!=0{goto U
}
Fn38023(m,aM)
a=m.M
U:cn=16
co=cl-cn
if co!=0{an=an+cn
cl=co
goto bm
}
fy= *_i32(a,uint32(b)+36)
cp=fy
goto bl
ai:fz= *_i32(a,uint32(b)+120)
ao=fz
cr=cq<<5
bn:fA=int32(*_u8(a,uint32(ao+8)))
if fA==0{goto V
}
F= *_i32(a,uint32(ao))
fB= *_i32(a,uint32(F)+20)
if fB!=b{goto V
}
G= *_i32(a,uint32(F)+8)
cs= *_i32(a,uint32(G)+4)
if cs&64!=0{goto x
}
fC= *_i32(a,uint32(G))
ct=fC-1
*_i32(a,uint32(G))=ct
if ct!=0{goto x
}
if cs&128!=0{goto bo
}
Fn11415(m,G)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
x:gw= *_i64(a,uint32(F)+24)
*_i64(a,uint32(s)+8)=gw
Fn13621(m,s+8,1)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
h= *_i32(a,uint32(F)+16)
if h==0{goto n
}
fF=int32(*_u8(a,uint32(h)+4))
if fF&64!=0{goto n
}
fG= *_i32(a,uint32(h))
cu=fG-1
*_i32(a,uint32(h))=cu
if cu!=0{goto n
}
Fn13313(m,h)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
fI=int32(*_u8(a,uint32(h)+4))
if fI&128!=0{goto bp
}
Fn11415(m,h)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
n:Fn38023(m,F)
a=m.M
V:cv=32
cw=cr-cv
if cw!=0{ao=ao+cv
cr=cw
goto bn
}
goto aj
bo:Fn38023(m,G)
a=m.M
goto x
bp:Fn38023(m,h)
a=m.M
goto n
ak:fN= *_i32(a,uint32(b)+64)
aq=fN
cz=cy<<5
bq:fO=int32(*_u8(a,uint32(aq+8)))
if fO==0{goto o
}
H= *_i32(a,uint32(aq))
fP= *_i32(a,uint32(H)+12)
if fP!=b{goto o
}
fQ=int32(*_u8(a,uint32(H)+6))
if fQ&16!=0{goto o
}
Fn13620(m,H,1)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
i= *_i32(a,uint32(H)+32)
if i==0{goto o
}
fS=int32(*_u8(a,uint32(i)+4))
if fS&64!=0{goto y
}
fT= *_i32(a,uint32(i))
cA=fT-1
*_i32(a,uint32(i))=cA
if cA!=0{goto y
}
Fn13313(m,i)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
fV=int32(*_u8(a,uint32(i)+4))
if fV&128!=0{goto br
}
Fn11415(m,i)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
y: *_i32(a,uint32(H)+32)=0
o:cB=32
cC=cz-cB
if cC!=0{aq=aq+cB
cz=cC
goto bq
}
goto al
br:Fn38023(m,i)
a=m.M
goto y
am:cD= *_i32(a,uint32(b)+180)
if cD!=0{goto bs
}
bt:Fn13313(m,b+160)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
goto an
bs:fZ= *_i32(a,uint32(b)+176)
ar=fZ
cE=cD<<5
bu:f0=int32(*_u8(a,uint32(ar+8)))
if f0!=0{goto bv
}
bw:cI=32
cJ=cE-cI
if cJ!=0{ar=ar+cI
cE=cJ
goto bu
}
goto bt
bv:j= *_i32(a,uint32(ar))
f1= *_i32(a,uint32(j)+24)
if f1!=b{goto d
}
f2=int32(*_u8(a,uint32(j)+8))
if f2==11{goto bx
}
f4=int32(*_u8(a,uint32(j)+9))
if f4==0{goto z
}
aN= *_i32(a,uint32(j))
f5= *_i32(a,uint32(aN))
cF=f5-1
*_i32(a,uint32(aN))=cF
if cF!=0{goto z
}
Fn38023(m,aN)
a=m.M
z:I= *_i32(a,uint32(j)+16)
if I==0{goto A
}
f6=int32(*_u8(a,uint32(I)+4))
if f6&64!=0{goto A
}
f7= *_i32(a,uint32(I))
cG=f7-1
*_i32(a,uint32(I))=cG
if cG!=0{goto A
}
Fn38023(m,I)
a=m.M
A:k= *_i32(a,uint32(j)+20)
if k==0{goto d
}
f8=int32(*_u8(a,uint32(k)+4))
if f8&64!=0{goto d
}
f9= *_i32(a,uint32(k))
cH=f9-1
*_i32(a,uint32(k))=cH
if cH!=0{goto d
}
Fn13313(m,k)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
gb=int32(*_u8(a,uint32(k)+4))
if gb&128!=0{goto by
}
Fn11415(m,k)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
d:Fn38023(m,j)
a=m.M
goto bw
bx:f3= *_i32(a,uint32(j))
Fn38023(m,f3)
a=m.M
goto z
by:Fn38023(m,k)
a=m.M
goto d
ao:Fn38023(m,cK)
a=m.M
goto ap
aq:Fn38023(m,cL)
a=m.M
goto ar
as:gf= *_i32(a,uint32(b)+328)
Fn38023(m,gf)
a=m.M
goto at
au:Fn38023(m,cM)
a=m.M
goto av
aw:Fn38023(m,l)
a=m.M
goto g
ax:as=4
cO=0
bz:gm= *_i32(a,uint32(b)+332)
J= *_i32(a,uint32(gm+as-4))
cP= *_i32(a,uint32(J)+4)
if cP&64!=0{goto B
}
gn= *_i32(a,uint32(J))
cQ=gn-1
*_i32(a,uint32(J))=cQ
if cQ!=0{goto B
}
if cP&128!=0{goto bA
}
Fn11415(m,J)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
B:gq= *_i32(a,uint32(b)+332)
K= *_i32(a,uint32(gq+as))
cR= *_i32(a,uint32(K)+4)
if cR&64!=0{goto C
}
gr= *_i32(a,uint32(K))
cS=gr-1
*_i32(a,uint32(K))=cS
if cS!=0{goto C
}
if cR&128!=0{goto bB
}
Fn11415(m,K)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
C:cT=cO+1
gt= *_i32(a,uint32(b)+316)
if uint32(cT)<uint32(gt){as=as+8
cO=cT
goto bz
}
gu= *_i32(a,uint32(b)+332)
Fn38023(m,gu)
a=m.M
goto ay
bA:Fn38023(m,J)
a=m.M
goto B
bB:Fn38023(m,K)
a=m.M
goto C
}
func Fn14902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var adS,oh,eJ,eK,eL,h0,yV,yW,yX,oi,adT,yY,yZ,adU,y0,h1 int32
var y1,y2,y3,oj,y4,h2,ok,h3,y5,be,y6,y7,y8,y9,za,ol int32
var zb,h4,zc,om,adV,on,zd,ze,oo,op,zf,b,i,b0,j,d int32
var c,h,au,v,u,z,oq,aH,B,b1,aq,b2,b3,av,aI,b4 int32
var bf,bg,bh,or,aw,zg,adW,adX,eM,zh,zi,zj,zk,eN,zl,zm int32
var zn,zo,zp,b5,eO,adY,adZ,zq,b6,os,ad0,ad1,zr,ot,bi,zs int32
var ad2,h5,bj,C,ad3,ou,ad4,zt,ov,h6,h7,ad5,h8,eP,h9,zu int32
var zv,zw,ad6,ad7,zx,ow,zy,ad8,zz,zA,ox,zB,zC,ad9,aea,oy int32
var oz,b7,zD,zE,zF,zG,zH,zI,oA,aeb,aec,ia,zJ,aed,zK,zL int32
var ib,oB,oC,aee,aef,eQ,zM,zN,aeg,aeh,zO,oD,zP,aei,zQ,zR int32
var oE,zS,zT,zU,aej,aek,ael,eR,aem,zV,bk,ic,zW,zX,eS,id int32
var aen,zY,aJ,ie,zZ,z0,aeo,z1,z2,aep,z3,aeq,z4,z5,z6,z7 int32
var z8,z9,Aa,Ab,Ac,oF,eT,Ad,Ae,Af,oG,ig,eU,Ag,Ah,Ai int32
var oH,Aj,Ak,oI,Al,b8,oJ,oK,oL,Am,aer,aes,An,Ao,ih,Ap int32
var oM,Aq,Ar,As,b9,eV,aet,aeu,At,ca,oN,aev,aew,Au,cb,ii int32
var Av,oO,Aw,aex,ij,bl,D,aey,oP,aez,Ax,oQ,ik,il,aeA,im int32
var eW,in,Ay,Az,AA,aeB,aeC,AB,oR,AC,aeD,AD,AE,oS,AF,AG int32
var aeE,aeF,oT,oU,cc,AH,AI,AJ,AK,AL,AM,oV,aeG,aeH,io,AN int32
var aeI,AO,AP,ip,oW,oX,aeJ,aeK,eX,AQ,AR,aeL,aeM,AS,oY,AT int32
var aeN,AU,AV,oZ,AW,AX,AY,aeO,aeP,aeQ,eY,aeR,o0,AZ,E,o1 int32
var A0,A1,ax,aK,aeS,A2,k,aL,iq,ir,aeT,A3,is,o2,aeU,A4 int32
var aeV,A5,aeW,A6,aeX,A7,aeY,A8,aeZ,A9,Ba,Bb,Bc,Bd,Be,Bf int32
var o3,eZ,Bg,Bh,Bi,o4,it,e0,Bj,Bk,Bl,o5,Bm,Bn,Bo,Bp int32
var cd,o6,o7,o8,Bq,ae0,ae1,Br,Bs,iu,Bt,o9,Bu,Bv,Bw,ce int32
var e1,ae2,ae3,Bx,cf,pa,ae4,ae5,By,cg,iv,Bz,pb,ae6,iw,bm int32
var F,ae7,BA,pc,BB,ae8,BC,BD,BE,pd,ix,iy,ae9,iz,e2,iA int32
var BF,BG,BH,BI,afa,afb,BJ,pe,BK,afc,BL,BM,pf,BN,BO,afd int32
var afe,pg,ph,ch,BP,BQ,BR,BS,BT,BU,pi,aff,afg,iB,BV,afh int32
var BW,BX,iC,pj,pk,afi,afj,e3,BY,BZ,B0,afk,afl,B1,pl,B2 int32
var afm,B3,B4,pm,B5,B6,B7,afn,afo,afp,e4,B8,afq,B9,Ca,iD int32
var pn,po,Cb,afr,Cc,iE,Cd,Ce,afs,Cf,Cg,Ch,Ci,e5,pp,Cj int32
var Ck,Cl,iF,pq,e6,Cm,Cn,Co,pr,Cp,Cq,ps,Cr,pt,ci,pu int32
var pv,Cs,aft,afu,Ct,Cu,iG,Cv,pw,Cw,Cx,Cy,cj,e7,afv,afw int32
var Cz,ck,px,afx,afy,CA,cl,iH,CB,py,CC,afz,iI,bn,G,afA int32
var pz,afB,CD,pA,iJ,iK,afC,iL,e8,iM,CE,CF,CG,CH,pB,CI int32
var afD,CJ,CK,pC,CL,CM,afE,afF,pD,pE,cm,CN,CO,CP,CQ,CR int32
var CS,pF,afG,iN,CT,CU,CV,iO,pG,pH,afH,afI,e9,CW,CX,CY int32
var pI,CZ,afJ,C0,C1,pJ,C2,C3,C4,afK,fa,afL,C5,bo,iP,C6 int32
var C7,fb,iQ,afM,C8,aM,iR,C9,Da,afN,Db,Dc,afO,Dd,afP,De int32
var Df,Dg,Dh,Di,Dj,Dk,Dl,Dm,pK,fc,Dn,Do,Dp,pL,iS,fd int32
var Dq,Dr,Ds,pM,Dt,Du,pN,Dv,cn,pO,pP,pQ,Dw,afQ,afR,Dx int32
var Dy,iT,Dz,pR,DA,DB,DC,co,fe,afS,afT,DD,cp,pS,afU,afV int32
var DE,cq,iU,DF,pT,DG,afW,iV,bp,H,afX,pU,afY,DH,pV,iW int32
var iX,afZ,iY,ff,iZ,DI,DJ,DK,DL,pW,DM,af0,DN,DO,pX,DP int32
var DQ,af1,af2,pY,pZ,cr,DR,DS,DT,DU,DV,DW,p0,af3,i0,DX int32
var DY,DZ,i1,p1,p2,af4,af5,fg,D0,D1,D2,p3,D3,af6,D4,D5 int32
var p4,D6,D7,D8,af7,fh,af8,p5,D9,I,p6,Ea,Eb,ay,aN,af9 int32
var Ec,l,aO,i2,i3,aga,Ed,i4,p7,agb,Ee,agc,Ef,agd,Eg,age int32
var Eh,agf,Ei,agg,Ej,Ek,El,Em,En,Eo,Ep,p8,fi,Eq,Er,Es int32
var p9,i5,fj,Et,Eu,Ev,qa,Ew,Ex,Ey,Ez,qb,cs,qc,qd,EA int32
var agh,agi,EB,EC,i6,ED,qe,EE,EF,EG,ct,fk,agj,agk,EH,cu int32
var qf,agl,agm,EI,cv,i7,EJ,qg,agn,i8,bq,J,ago,EK,qh,EL int32
var agp,EM,EN,EO,qi,i9,ja,agq,jb,fl,jc,EP,EQ,ER,ES,ET int32
var qj,EU,agr,EV,EW,qk,EX,EY,ags,agt,ql,qm,cw,EZ,E0,E1 int32
var E2,E3,E4,qn,agu,jd,E5,E6,E7,je,qo,qp,agv,agw,fm,E8 int32
var E9,Fa,Fb,qq,Fc,agx,Fd,Fe,qr,Ff,Fg,Fh,agy,fn,Fi,agz int32
var Fj,Fk,jf,qs,qt,Fl,agA,Fm,jg,Fn,Fo,agB,Fp,Fq,Fr,Fs int32
var fo,qu,Ft,Fu,Fv,jh,qv,fp,Fw,Fx,Fy,qw,Fz,FA,qx,FB int32
var qy,cx,qz,qA,FC,agC,agD,FD,FE,ji,FF,qB,FG,FH,FI,cy int32
var fq,agE,agF,FJ,cz,qC,agG,agH,FK,cA,jj,FL,qD,FM,agI,jk int32
var br,K,agJ,qE,agK,FN,qF,jl,jm,agL,jn,fr,jo,FO,FP,FQ int32
var FR,qG,FS,agM,FT,FU,qH,FV,FW,agN,agO,qI,qJ,cB,FX,FY int32
var FZ,F0,F1,F2,qK,agP,jp,F3,F4,F5,jq,qL,qM,agQ,agR,fs int32
var F6,F7,F8,qN,F9,agS,Ga,Gb,qO,Gc,Gd,Ge,agT,ft,agU,Gf int32
var bs,jr,Gg,Gh,fu,js,agV,Gi,aP,jt,Gj,Gk,agW,Gl,Gm,agX int32
var Gn,agY,Go,Gp,Gq,Gr,Gs,Gt,Gu,Gv,Gw,qP,fv,Gx,Gy,Gz int32
var qQ,ju,fw,GA,GB,GC,qR,GD,GE,qS,GF,cC,qT,qU,qV,GG int32
var agZ,ag0,GH,GI,jv,GJ,qW,GK,GL,GM,cD,fx,ag1,ag2,GN,cE int32
var qX,ag3,ag4,GO,cF,jw,GP,qY,GQ,ag5,jx,bt,L,ag6,qZ,ag7 int32
var GR,q0,jy,jz,ag8,jA,fy,jB,GS,GT,GU,GV,q1,GW,ag9,GX int32
var GY,q2,GZ,G1,aha,ahb,q3,q4,cG,G2,G3,G4,G5,G6,G7,q5 int32
var ahc,jC,G8,G9,Ha,jD,q6,q7,ahd,ahe,fz,Hb,Hc,Hd,q8,He int32
var ahf,Hf,Hg,q9,Hh,Hi,Hj,ahg,fA,ahh,ra,Hk,N,rb,Hl,Hm int32
var az,aQ,ahi,Hn,n,aR,jE,jF,ahj,Ho,jG,rc,ahk,Hp,ahl,Hq int32
var ahm,Hr,ahn,Hs,aho,Ht,ahp,Hu,Hv,Hw,Hx,Hy,Hz,HA,rd,fB int32
var HB,HC,HD,re,jH,fC,HE,HF,HG,rf,HH,HI,HJ,HK,rg,cH int32
var rh,ri,HL,ahq,ahr,HM,HN,jI,HO,rj,HP,HQ,HR,cI,fD,ahs int32
var aht,HS,cJ,rk,ahu,ahv,HT,cK,jJ,HU,rl,ahw,jK,bu,O,ahx int32
var HV,rm,HW,ahy,HX,HY,HZ,rn,jL,jM,ahz,jN,fE,jO,H0,H1 int32
var H2,H3,H4,ro,H5,ahA,H6,H7,rp,H8,H9,ahB,ahC,rq,rr,cL int32
var Ia,Ib,Ic,Id,Ie,If,rs,ahD,jP,Ig,Ih,Ii,jQ,rt,ru,ahE int32
var ahF,fF,Ij,Ik,Il,Im,rv,In,ahG,Io,Ip,rw,Iq,Ir,Is,ahH int32
var fG,It,ahI,Iu,Iv,jR,rx,ry,Iw,ahJ,Ix,jS,Iy,Iz,ahK,IA int32
var IB,IC,ID,fH,rz,IE,IF,IG,jT,rA,fI,IH,II,IJ,rB,IK int32
var IL,rC,IM,rD,cM,rE,rF,IN,ahL,ahM,IO,IP,jU,IQ,rG,IR int32
var IS,IT,cN,fJ,ahN,ahO,IU,cO,rH,ahP,ahQ,IV,cP,jV,IW,rI int32
var w,ahR,jW,rJ,ahS,rK,g,bv,cQ,bw,e,ahT,ahU,fK,IX,IY int32
var IZ,cR,I0,I1,I2,I3,fL,cS,ahV,ahW,I4,rL,cT,ahX,ahY,rM int32
var I5,rN,x,P,y,I6,ahZ,jX,bx,Q,ah0,rO,ah1,I7,rP,jY int32
var jZ,ah2,j0,fM,j1,I8,I9,Ja,ah3,ah4,Jb,rQ,Jc,ah5,Jd,Je int32
var rR,Jf,Jg,ah6,ah7,rS,rT,cU,Jh,Ji,Jj,Jk,Jl,rU,ah8,ah9 int32
var j2,Jm,aia,Jn,Jo,j3,rV,rW,aib,aic,fN,Jp,Jq,aid,aie,Jr int32
var rX,Js,aif,Jt,Ju,rY,Jv,Jw,Jx,aig,aih,aii,fO,aij,Jy,by int32
var j4,Jz,JA,fP,j5,aik,JB,aS,j6,JC,JD,ail,JE,JF,aim,JG int32
var ain,JH,JI,JJ,JK,JL,JM,JN,JO,JP,rZ,fQ,JQ,JR,JS,r0 int32
var j7,fR,JT,JU,JV,r1,JW,r2,JX,cV,r3,r4,r5,JY,aio,aip int32
var JZ,J0,j8,J1,r6,J2,J3,J4,cW,fS,aiq,air,J5,cX,r7,ais int32
var ait,J6,cY,j9,J7,r8,J8,aiu,ka,bz,R,aiv,r9,aiw,J9,sa int32
var kb,kc,aix,kd,fT,ke,Ka,Kb,Kc,aiy,aiz,Kd,sb,Ke,aiA,Kf int32
var Kg,sc,Kh,Ki,aiB,aiC,sd,se,cZ,Kj,Kk,Kl,Km,Kn,sf,aiD int32
var aiE,kf,Ko,aiF,Kp,Kq,kg,sg,sh,aiG,aiH,fU,Kr,Ks,aiI,aiJ int32
var Kt,si,Ku,aiK,Kv,Kw,sj,Kx,Ky,Kz,aiL,aiM,aiN,fV,aiO,sk int32
var KA,S,sl,KB,KC,aA,aT,aiP,KD,o,aU,kh,ki,aiQ,KE,kj int32
var sm,aiR,KF,aiS,KG,aiT,KH,aiU,KI,aiV,KJ,aiW,KK,KL,KM,KN int32
var KO,KP,KQ,sn,fW,KR,KS,KT,so,kk,fX,KU,KV,KW,sp,KX int32
var KY,KZ,c0,sq,sr,ss,K0,aiX,aiY,K1,K2,kl,K3,st,K4,K5 int32
var K6,c1,fY,aiZ,ai0,K7,c2,su,ai1,ai2,K8,c3,km,K9,sv,ai3 int32
var kn,bA,T,ai4,La,sw,Lb,ai5,Lc,Ld,Le,sx,ko,kp,ai6,kq int32
var fZ,kr,Lf,Lg,Lh,Li,ai7,ai8,Lj,sy,Lk,ai9,Ll,Lm,sz,Ln int32
var Lo,aja,ajb,sA,sB,c4,Lp,Lq,Lr,Ls,Lt,sC,ajc,ajd,ks,Lu int32
var aje,Lv,Lw,kt,sD,sE,ajf,ajg,f0,Lx,Ly,Lz,ajh,aji,LA,sF int32
var LB,ajj,LC,LD,sG,LE,LF,LG,ajk,ajl,ajm,f1,LH,ajn,LI,LJ int32
var ku,sH,sI,LK,ajo,LL,kv,LM,LN,ajp,LO,LP,LQ,LR,f2,sJ int32
var LS,LT,LU,kw,sK,f3,LV,LW,LX,sL,LY,sM,LZ,sN,c5,sO int32
var sP,L0,ajq,ajr,L2,L5,kx,L8,sQ,Ma,Mb,Mc,c6,f4,ajs,ajt int32
var Md,c7,sR,aju,ajv,Me,c8,ky,Mf,sS,Mg,ajw,kz,bB,U,ajx int32
var sT,ajy,Mh,sU,kA,kB,ajz,kC,f5,kD,Mi,Mj,Mk,Ml,sV,Mm int32
var ajA,Mn,Mo,sW,Mp,Mq,ajB,ajC,sX,sY,c9,Mr,Ms,Mt,Mu,Mv int32
var sZ,ajD,kE,Mw,Mx,My,kF,s0,s1,ajE,ajF,f6,Mz,MA,MB,s2 int32
var MC,ajG,MD,ME,s3,MF,MG,MH,ajH,f7,ajI,MI,bC,kG,MJ,MK int32
var f8,kH,ajJ,ML,aV,kI,MM,MN,ajK,MO,MP,ajL,MQ,ajM,MR,MS int32
var MT,MU,MV,MW,MX,MY,MZ,s4,f9,M0,M1,M2,s5,kJ,ga,M3 int32
var M4,M5,s6,M6,s7,M7,da,s8,s9,ta,M8,ajN,ajO,M9,Na,kK int32
var Nb,tb,Nc,Nd,Ne,db,gb,ajP,ajQ,Nf,dc,tc,ajR,ajS,Ng,dd int32
var kL,Nh,td,Ni,ajT,kM,bD,V,ajU,te,ajV,Nj,tf,kN,kO,ajW int32
var kP,gc,kQ,Nk,Nl,Nm,Nn,tg,No,ajX,Np,Nq,th,Nr,Ns,ajY int32
var ajZ,ti,tj,de,Nt,Nu,Nv,Nw,Nx,tk,aj0,kR,Ny,Nz,NA,kS int32
var tl,tm,aj1,aj2,gd,NB,NC,ND,tn,NE,aj3,NF,NG,to,NH,NI int32
var NJ,aj4,ge,aj5,tp,NK,W,tq,NL,NM,aB,aW,aj6,NN,p,aX int32
var kT,kU,aj7,NO,kV,tr,aj8,NP,aj9,NQ,aka,NR,akb,NS,akc,NT int32
var akd,NU,NV,NW,NX,NY,NZ,N0,ts,gf,N1,N2,N3,tt,kW,gg int32
var N4,N5,N6,tu,N7,N8,N9,tv,df,tw,tx,Oa,ake,akf,Ob,Oc int32
var kX,Od,ty,Oe,Of,Og,dg,gh,akg,akh,Oh,dh,tz,aki,akj,Oi int32
var di,kY,Oj,tA,akk,kZ,bE,X,akl,Ok,tB,Ol,akm,Om,On,Oo int32
var tC,k0,k1,akn,k2,gi,k3,Op,Oq,Or,Os,Ot,tD,Ou,ako,Ov int32
var Ow,tE,Ox,Oy,akp,akq,tF,tG,dj,Oz,OA,OB,OC,OD,tH,akr int32
var k4,OE,OF,OG,k5,tI,tJ,aks,akt,gj,OH,OI,OJ,OK,tK,OL int32
var aku,OM,ON,tL,OO,OP,OQ,akv,gk,OR,akw,OS,OT,k6,tM,tN int32
var OU,akx,OV,k7,OW,OX,aky,OY,OZ,O0,O1,gl,tO,O2,O3,O4 int32
var k8,tP,gm,O5,O6,O7,tQ,O8,tR,O9,tS,dk,tT,tU,Pa,akz int32
var akA,Pb,Pc,k9,Pd,tV,Pe,Pf,Pg,dl,gn,akB,akC,Ph,dm,tW int32
var akD,akE,Pi,dn,la,Pj,tX,Pk,akF,lb,bF,Y,akG,tY,akH,Pl int32
var tZ,lc,ld,akI,le,gp,lf,Pm,Pn,Po,Pp,t0,Pq,akJ,Pr,Ps int32
var t1,Pt,Pu,akK,akL,t2,t3,do,Pv,Pw,Px,Py,Pz,t4,akM,lg int32
var PA,PB,PC,lh,t5,t6,akN,akO,gq,PD,PE,PF,t7,PG,akP,PH int32
var PI,t8,PJ,PK,PL,akQ,gr,akR,PM,bG,li,PN,PO,gs,lj,akS int32
var PP,aY,lk,PQ,PR,akT,PS,PT,akU,PU,akV,PV,PW,PX,PY,PZ int32
var P0,P1,P2,P3,t9,gt,P4,P5,P6,ua,ll,gu,P7,P8,P9,ub int32
var Qa,uc,Qb,dp,ud,ue,uf,Qc,akW,akX,Qd,Qe,lm,Qf,ug,Qg int32
var Qh,Qi,dq,gv,akY,akZ,Qj,dr,uh,ak0,ak1,Qk,ds,ln,Ql,ui int32
var Qm,ak2,lo,bH,Z,ak3,uj,ak4,Qn,uk,lp,lq,ak5,lr,gw,ls int32
var Qo,Qp,Qq,Qr,ul,Qs,ak6,Qt,Qu,um,Qv,Qw,ak7,ak8,un,uo int32
var dt,Qx,Qy,Qz,QA,QB,up,ak9,lt,QC,QD,QE,lu,uq,ur,ala int32
var alb,gx,QF,QG,QH,us,QI,alc,QJ,QK,ut,QL,QM,QN,ald,gy int32
var ale,uu,QO,aa,uv,QP,QQ,aC,aZ,alf,QR,q,a0,lv,lw,alg int32
var QS,lx,uw,alh,QT,ali,QU,alj,QV,alk,QW,all,QX,alm,QY,QZ int32
var Q0,Q1,Q2,Q3,Q4,ux,gz,Q5,Q6,Q7,uy,ly,gA,Q8,Q9,Ra int32
var uz,Rb,Rc,Rd,uA,du,uB,uC,Re,aln,alo,Rf,Rg,lz,Rh,uD int32
var Ri,Rj,Rk,dv,gB,alp,alq,Rl,dw,uE,alr,als,Rm,dx,lA,Rn int32
var uF,alt,lB,bI,ab,alu,Ro,uG,Rp,alv,Rq,Rr,Rs,uH,lC,lD int32
var alw,lE,gC,lF,Rt,Ru,Rv,Rw,Rx,uI,Ry,alx,Rz,RA,uJ,RB int32
var RC,aly,alz,uK,uL,dy,RD,RE,RF,RG,RH,uM,alA,lG,RI,RJ int32
var RK,lH,uN,uO,alB,alC,gD,RL,RM,RN,RO,uP,RP,alD,RQ,RR int32
var uQ,RS,RT,RU,alE,gE,RV,alF,RW,RX,lI,uR,uS,RY,alG,RZ int32
var lJ,R0,R1,alH,R2,R3,R4,R5,gF,uT,R6,R7,R8,lK,uU,gG int32
var R9,Sa,Sb,uV,Sc,uW,Sd,uX,dz,uY,uZ,Se,alI,alJ,Sf,Sg int32
var lL,Sh,u0,Si,Sj,Sk,dA,gH,alK,alL,Sl,dB,u1,alM,alN,Sm int32
var dC,lM,Sn,u2,ac,So,Sp,f,alO,alP,gI,Sq,Sr,Ss,dD,St int32
var Su,Sv,Sw,dE,gJ,alQ,alR,Sx,dF,u3,alS,alT,u4,Sy,u5,a1 int32
var bJ,a2,Sz,alU,lN,bK,ad,alV,u6,alW,SA,u7,lO,lP,alX,lQ int32
var gK,lR,SB,SC,SD,alY,alZ,SE,u8,SF,al0,SG,SH,u9,SI,SJ int32
var al1,al2,va,vb,dG,SK,SL,SM,SN,SO,vc,al3,al4,lS,SP,al5 int32
var SQ,SR,lT,vd,ve,al6,al7,gL,SS,ST,al8,al9,SU,vf,SV,ama int32
var SW,SX,vg,SY,SZ,S0,amb,amc,amd,gM,ame,S1,bL,lU,S2,S3 int32
var gN,lV,amf,S4,a3,lW,S5,S6,amg,S7,S8,amh,S9,ami,Ta,Tb int32
var Tc,Td,Te,Tf,Tg,Th,Ti,vh,gO,Tj,Tk,Tl,vi,lX,gP,Tm int32
var Tn,To,vj,Tp,vk,Tq,dH,vl,vm,vn,Tr,amj,amk,Ts,Tt,lY int32
var Tu,vo,Tv,Tw,Tx,dI,gQ,aml,amm,Ty,dJ,vp,amn,amo,Tz,dK int32
var lZ,TA,vq,TB,amp,l5,bM,ae,amq,vr,amr,TC,vs,l6,l7,ams int32
var l8,gR,l9,TD,TE,TF,amt,amu,TG,vt,TH,amv,TI,TJ,vu,TK int32
var TL,amw,amx,vv,vw,dL,TM,TN,TO,TP,TQ,vx,amy,amz,ma,TR int32
var amA,TS,TT,mb,vy,vz,amB,amC,gS,TU,TV,amD,amE,TW,vA,TX int32
var amF,TY,TZ,vB,T0,T1,T2,amG,amH,amI,gT,amJ,vC,T3,af,vD int32
var T4,T5,aD,a4,amK,T6,r,a5,mc,md,amL,T7,me,vE,amM,T8 int32
var amN,T9,amO,Ua,amP,Ub,amQ,Uc,amR,Ud,Ue,Uf,Ug,Uh,Ui,Uj int32
var vF,gU,Uk,Ul,Um,vG,mf,gV,Un,Uo,Up,vH,Uq,Ur,Us,dM int32
var vI,vJ,vK,Ut,amS,amT,Uu,Uv,mg,Uw,vL,Ux,Uy,Uz,dN,gW int32
var amU,amV,UA,dO,vM,amW,amX,UB,dP,mh,UC,vN,amY,mi,bN,ag int32
var amZ,UD,vO,UE,am0,UF,UG,UH,vP,mj,mk,am1,ml,gX,mm,UI int32
var UJ,UK,UL,am2,am3,UM,vQ,UN,am4,UO,UP,vR,UQ,UR,am5,am6 int32
var vS,vT,dQ,US,UT,UU,UV,UW,vU,am7,am8,mn,UX,am9,UY,UZ int32
var mo,vV,vW,ana,anb,gY,U0,U1,U2,anc,and,U3,vX,U4,ane,U5 int32
var U6,vY,U7,U8,U9,anf,ang,anh,gZ,Va,ani,Vb,Vc,mp,vZ,v0 int32
var Vd,anj,Ve,mq,Vf,Vg,ank,Vh,Vi,Vj,Vk,g0,v1,Vl,Vm,Vn int32
var mr,v2,g1,Vo,Vp,Vq,v3,Vr,v4,Vs,v5,dR,v6,v7,Vt,anl int32
var anm,Vu,Vv,ms,Vw,v8,Vx,Vy,Vz,dS,g2,ann,ano,VA,dT,v9 int32
var anp,anq,VB,dU,mt,VC,wa,VD,anr,mu,bO,ah,ans,wb,ant,VE int32
var wc,mv,mw,anu,mx,g3,my,VF,VG,VH,VI,wd,VJ,anv,VK,VL int32
var we,VM,VN,anw,anx,wf,wg,dV,VO,VP,VQ,VR,VS,wh,anz,mz int32
var VT,VU,VV,mA,wi,wj,anA,anB,g4,VW,VX,VY,wk,VZ,anC,V0 int32
var V1,wl,V2,V3,V4,anD,g5,anE,V5,bP,mB,V6,V7,g6,mC,anF int32
var V8,a6,mD,V9,Wa,anG,Wb,Wc,anH,Wd,anI,We,Wf,Wg,Wh,Wi int32
var Wj,Wk,Wl,Wm,wm,g7,Wn,Wo,Wp,wn,mE,g8,Wq,Wr,Ws,wo int32
var Wt,wp,Wu,dW,wq,wr,ws,Wv,anJ,anK,Ww,Wx,mF,Wy,wt,Wz int32
var WA,WB,dX,g9,anL,anM,WC,dY,wu,anN,anO,WD,dZ,mG,WE,wv int32
var WF,anP,mH,bQ,ai,anQ,ww,anR,WG,wx,mI,mJ,anS,mK,ha,mL int32
var WH,WI,WJ,WK,wy,WL,anT,WM,WN,wz,WO,WP,anU,anV,wA,wB int32
var d0,WQ,WR,WS,WT,WU,wC,anW,mM,WV,WW,WX,mN,wD,wE,anX int32
var anY,hb,WY,WZ,W0,wF,W1,anZ,W2,W3,wG,W4,W5,W6,an0,hc int32
var an1,wH,W7,aj,wI,W8,W9,aE,a7,an2,Xa,s,a8,mO,mP,an3 int32
var Xb,mQ,wJ,an4,Xc,an5,Xd,an6,Xe,an7,Xf,an8,Xg,an9,Xh,Xi int32
var Xj,Xk,Xl,Xm,Xn,wK,hd,Xo,Xp,Xq,wL,mR,he,Xr,Xs,Xt int32
var wM,Xu,Xv,Xw,wN,d1,wO,wP,Xx,aoa,aob,Xy,Xz,mS,XA,wQ int32
var XB,XC,XD,d2,hf,aoc,aod,XE,d3,wR,aoe,aof,XF,d4,mT,XG int32
var wS,aog,mU,bR,ak,aoh,XH,wT,XI,aoi,XJ,XK,XL,wU,mV,mW int32
var aoj,mX,hg,mY,XM,XN,XO,XP,XQ,wV,XR,aok,XS,XT,wW,XU int32
var XV,aol,aom,wX,wY,d5,XW,XX,XY,XZ,X0,wZ,aon,mZ,X1,X2 int32
var X3,m0,w0,w1,aoo,aop,hh,X4,X5,X6,X7,w2,X8,aoq,X9,Ya int32
var w3,Yb,Yc,Yd,aor,hi,Ye,aos,Yf,Yg,m1,w4,w5,Yh,aot,Yi int32
var m2,Yj,Yk,aou,Yl,Ym,Yn,Yo,hj,w6,Yp,Yq,Yr,m3,w7,hk int32
var Ys,Yt,Yu,w8,Yv,w9,Yw,xa,d6,xb,xc,Yx,aov,aow,Yy,Yz int32
var m4,YA,xd,YB,YC,YD,d7,hl,aox,aoy,YE,d8,xe,aoz,aoA,YF int32
var d9,m5,YG,xf,YH,aoB,m6,bS,al,aoC,xg,aoD,YI,xh,m7,m8 int32
var aoE,m9,hm,na,YJ,YK,YL,YM,xi,YN,aoF,YO,YP,xj,YQ,YR int32
var aoG,aoH,xk,xl,ea,YS,YT,YU,YV,YW,xm,aoI,nb,YX,YY,YZ int32
var nc,xn,xo,aoJ,aoK,hn,Y0,Y1,Y2,xp,Y3,aoL,Y4,Y5,xq,Y6 int32
var Y7,Y8,aoM,ho,aoN,Y9,bT,nd,Za,Zb,hp,ne,aoO,Zc,a9,nf int32
var Zd,Ze,aoP,Zf,Zg,aoQ,Zh,aoR,Zi,Zj,Zk,Zl,Zm,Zn,Zo,Zp int32
var Zq,xr,hq,Zr,Zs,Zt,xs,ng,hr,Zu,Zv,Zw,xt,Zx,xu,Zy int32
var eb,xv,xw,xx,Zz,aoS,aoT,ZA,ZB,nh,ZC,xy,ZD,ZE,ZF,ec int32
var hs,aoU,aoV,ZG,ed,xz,aoW,aoX,ZH,ee,ni,ZI,xA,ZJ,aoY,nj int32
var bU,am,aoZ,xB,ao0,ZK,xC,nk,nl,ao1,nm,ht,nn,ZL,ZM,ZN int32
var ZO,xD,ZP,ao2,ZQ,ZR,xE,ZS,ZT,ao3,ao4,xF,xG,ef,ZU,ZV int32
var ZW,ZX,ZY,xH,ao5,no,ZZ,Z0,Z1,np,xI,xJ,ao6,ao7,hu,Z2 int32
var Z3,Z4,xK,Z5,ao8,Z6,Z7,xL,Z8,Z9,aaa,ao9,hv,apa,xM,aab int32
var an,xN,aac,aad,aF,ba,apb,aae,t,bb,nq,nr,apc,aaf,ns,xO int32
var apd,aag,ape,aah,apf,aai,apg,aaj,aph,aak,api,aal,aam,aan,aao,aap int32
var aaq,aar,xP,hw,aas,aat,aau,xQ,nt,hx,aav,aaw,aax,xR,aay,aaz int32
var aaA,xS,eg,xT,xU,aaB,apj,apk,aaC,aaD,nu,aaE,xV,aaF,aaG,aaH int32
var eh,hy,apl,apm,aaI,ei,xW,apn,apo,aaJ,ej,nv,aaK,xX,app,nw int32
var bV,ao,apq,aaL,xY,aaM,apr,aaN,aaO,aaP,xZ,nx,ny,aps,nz,hz int32
var nA,aaQ,aaR,aaS,aaT,aaU,x0,aaV,apt,aaW,aaX,x1,aaY,aaZ,apu,apv int32
var x2,x3,ek,aa0,aa1,aa2,aa3,aa4,x4,apw,nB,aa5,aa6,aa7,nC,x5 int32
var x6,apx,apy,hA,aa8,aa9,aba,abb,x7,abc,apz,abd,abe,x8,abf,abg int32
var abh,apA,hB,abi,apB,abj,abk,nD,x9,ya,abl,apC,abm,nE,abn,abo int32
var apD,abp,abq,abr,abs,hC,yb,abt,abu,abv,nF,yc,hD,abw,abx,aby int32
var yd,abz,ye,abA,yf,el,yg,yh,abB,apE,apF,abC,abD,nG,abE,yi int32
var abF,abG,abH,em,hE,apG,apH,abI,en,yj,apI,apJ,abJ,eo,nH,abK int32
var yk,ap,abL,abM,yl,ym,hF,aG,ar,bc,nI,yn,hG,apK,abN,apL int32
var yo,hH,hI,bd,nJ,yp,yq,bW,bX,nK,hJ,ep,abO,abP,abQ,abR int32
var abS,abT,hK,eq,abU,abV,abW,abX,er,yr,abY,ys,yt,abZ,apM,yu int32
var ab0,ab1,ab2,ab3,ab4,as,at,apN,ab5,apO,ab6,apP,ab7,apQ,ab8,apR int32
var ab9,apS,aca,apT,acb,apU,acc,acd,apV,yv,apW,apX,apY,ace,bY,acf int32
var apZ,acg,ap0,nL,ach,aci,acj,ack,yw,acl,acm,nM,yx,ap1,yy,acn int32
var aco,nN,A,yz,bZ,yA,acp,yB,es,yC,ap2,ap3,hL,yD,acq,acr int32
var acs,act,hM,acu,acv,acw,acx,acy,et,hN,ap4,ap5,acz,eu,yE,ap6 int32
var ap7,acA,nO,acB,ap8,ev,acC,ap9,acD,aqa,acE,ew,hO,hP,ex,ey int32
var ez,eA,eB,eC,hQ,hR,eD,eE,hS,hT,eF,hU,eG,eH,hV,hW int32
var eI,hX,hY,hZ,yF,acF,acG,acH,nP,yG,yH,acI,yI,acJ,acK,acL int32
var yJ,acM,acN,acO int32
var acP,yK,aqb,aqc,acQ,nQ,acR,acS,nR,acT,acU,acV,yL,nS,acW,acX int64
var aqd,aqe,aqf,aqg,aqh,aqi,aqj,aqk,aql,aqm,aqn,aqo,nT,acY,acZ,aqp int64
var aqq,aqr,aqs,aqt,aqu,aqv,aqw,aqx,aqy,aqz,aqA,nU,ac0,ac1,aqB,aqC int64
var aqD,aqE,aqF,aqG,aqH,aqI,aqJ,aqK,aqL,aqM,ac2,yM,nV,ac3,ac4,aqN int64
var aqO,aqP,aqQ,aqR,aqS,aqT,aqU,aqV,aqW,aqX,aqY,nW,ac5,ac6,aqZ,aq0 int64
var aq1,aq2,aq3,aq4,aq5,aq6,aq7,aq8,aq9,ara,nX,ac7,ac8,arb,arc,ard int64
var are,arf,arg,arh,ari,arj,ark,arl,arm,ac9,yN,nY,ada,adb,nZ,adc int64
var add,n0,ade,adf,adg,yO,n1,adh,adi,arn,aro,arp,arq,arr,ars,art int64
var aru,arv,arw,arx,ary,n2,adj,adk,arz,arA,arB,arC,arD,arE,arF,arG int64
var arH,arI,arJ,arK,n3,adl,adm,arL,arM,arN,arO,arP,arQ,arR,arS,arT int64
var arU,arV,arW,adn,yP,n4,ado,adp,arX,arY,arZ,ar0,ar1,ar2,ar3,ar4 int64
var ar5,ar6,ar7,ar8,n5,adq,adr,ar9,asa,asb,asc,asd,ase,asf,asg,ash int64
var asi,asj,ask,n6,ads,adt,asl,asm,asn,aso,asp,asq,asr,ass,ast,asu int64
var asv,asw,adu,yQ,n7,adv,adw,n8,adx,ady,n9,adz,adA,adB,yR,oa int64
var adC,adD,asx,asy,asz,asA,asB,asC,asD,asE,asF,asG,asH,asI,ob,adE int64
var adF,asJ,asK,asL,asM,asN,asO,asP,asQ,asR,asS,asT,asU,oc,adG,adH int64
var asV,asW,asX,asY,asZ,as0,as1,as2,as3,as4,as5,as6,adI,yS,od,adJ int64
var adK,as7,as8,as9,ata,atb,atc,atd,ate,atf,atg,ath,ati,oe,adL,adM int64
var atj,atk,atl,atm,atn,ato,atp,atq,atr,ats,att,atu,of,adN,adO,atv int64
var atw,atx,aty,atz,atA,atB,atC,atD,atE,atF,atG,adP,yT,og,adQ,atH int64
var atI,atJ,atK,atL,atM,atN,atO,atP,atQ,atR,atS,atT,atU,adR,yU,atV int64
var atW,atX,atY int64
_=ahR
adS=m.G0
oh=adS-16
m.G0=oh
eJ= *_i32(a,uint32(l2)+4)
eK= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
eL= *_i32(a,uint32(l0)+4)
h0= *_i32(a,uint32(l0)+12)
yV=eL+h0
yW=base.B2i32(l3==yV)
yX=l3+yW
oi=yX-eL
adT= *_i32(a,uint32(l0)+184)
yY=int32(1)<<(uint(adT)%32)
if uint32(yY)<uint32(oi-h0){goto cP
}
yZ=h0
cQ:adU= *_i32(a,uint32(l0)+24)
if adU!=0{goto cR
}
y0=yZ
cS:h1=oi-y0
y1=base.B2i32(uint32(h1)<uint32(eK))
y2=base.B2i32(uint32(h1)<uint32(eJ))
y3= *_i32(a,uint32(l0)+196)
oj=4
y4= *_i32(a,uint32(l0)+200)
if uint32(y4)<=uint32(oj){goto cT
}
h2=y4
cU:if 6<=uint32(h2){goto cV
}
ok=h2
cW:h3= *_i32(a,uint32(l0)+28)
y5=8
be=l3+l4
y6=be-15
y7=h3+eL
y8=y6-y7
if uint32(y5)<=uint32(y8){goto cX
}
y9=y8
cY:za=be-16
if uint32(y7)<=uint32(za){goto cZ
}
ol=0
c0:if uint32(h3)<uint32(h3+ol){goto c1
}
c2:if uint32(h1)<uint32(eK){goto c3
}
oo=eK
c4:if uint32(h1)<uint32(eJ){goto c5
}
op=eJ
c6:if yW<l4-16{goto c7
}
yF=l2
acF=l3
acG=be
acH=oh
nP=oo
yG=op
yH=eK
acI=eJ
yI=y1
acJ=y2
c8:if yI!=0{goto c9
}
acK=0
da:if nP!=0{goto db
}
acL=acK
dc: *_i32(a,uint32(yF))=acL
if acJ!=0{goto dd
}
yJ=0
de:if nP!=0{goto df
}
acM=yJ
dg:if yI!=0{goto dh
}
acN=yJ
di:if yG!=0{goto dj
}
acO=acN
dk: *_i32(a,uint32(yF)+4)=acO
m.G0=acH+16
return acG-acF
cP:yZ=oi-yY
goto cQ
cR:y0=h0
goto cS
cT:h2=oj
goto cU
cV:ok=6
goto cW
cX:y9=y5
goto cY
cZ:ol=y9
goto c0
c1:zb= *_i32(a,uint32(l0)+36)
acP=base.I64_extend_i32_u(56-zb)
yK= *_i64(a,uint32(l0)+80)
h4=h3
zc=ol
dl:om=h4+eL
switch ok-5{case 0:goto dm
case 1:goto dn
default:}
adV= *_i32(a,uint32(om))
on=int32(uint32(adV*-1640531535^base.I32_wrap_i64(yK))>>(uint(24-zb)%32))
N: *_i32(a,uint32(l0+44+h4&7<<2))=on
zd=1
ze=zc-zd
if ze!=0{h4=h4+zd
zc=ze
goto dl
}
goto c2
dn:aqc= *_i64(a,uint32(om))
on=base.I32_wrap_i64(int64(uint64(aqc*-3523014627193847808^yK)>>(uint(acP)%64)))
goto N
dm:aqb= *_i64(a,uint32(om))
on=base.I32_wrap_i64(int64(uint64(aqb*-3523014627271114752^yK)>>(uint(acP)%64)))
goto N
c3:oo=0
goto c4
c5:op=0
goto c6
c7:if uint32(oj)<uint32(y3){goto do
}
zf=4
dp:b=l0
i=l1
b0=l2
j=l3
d=yX
c=be
h=oh
au=oo
v=be-3
u=zf
z=za
oq=op
aH=eL
B=be-32
b1=eK
aq=be-1
b2=eJ
b3=y1
av=h2-4
aI=yV
b4=y2
bf=ok
bg=y6
bh=l0+44
dq:or=0
aw=or-au
zg=d+1
if au==or{bi=or
goto O
}
adW= *_i32(a,uint32(zg-au))
adX= *_i32(a,uint32(d)+1)
if adW!=adX{bi=0
goto O
}
eM=d+5
zh=eM+aw
if uint32(v)<=uint32(eM){goto dr
}
zi= *_i32(a,uint32(zh))
zj= *_i32(a,uint32(eM))
if zi!=zj{goto ds
}
zk=d+9
eN=0
dt:zl=eN+zk
if uint32(v)<=uint32(zl){goto du
}
zm=eN+4
zn= *_i32(a,uint32(eN+(zk+aw)))
zo= *_i32(a,uint32(zl))
if zn==zo{eN=zm
goto dt
}
ot=int32(uint32(base.I32_ctz(zn^zo))>>3)+zm
P:bi=ot+4
O: *_i32(a,uint32(h)+12)=999999999
switch av{case 0:goto dv
case 1:goto dw
default:}
switch u-4{case 0:goto dx
case 1:goto dy
default:}
ahw=m.G0
jK=ahw-256
m.G0=jK
bu= *_i32(a,uint32(b)+4)
O=d-bu
ahx= *_i32(a,uint32(b)+184)
HV=int32(1)<<(uint(ahx)%32)
rm= *_i32(a,uint32(b)+16)
if uint32(HV)<uint32(O-rm){goto dz
}
HW=rm
dA:ahy= *_i32(a,uint32(b)+24)
HX=6
HY= *_i32(a,uint32(b)+196)
if uint32(HX)<=uint32(HY){goto dB
}
HZ=HY
dC:ac8= *_i64(a,uint32(b)+80)
rn= *_i32(a,uint32(b)+36)
jL= *_i32(a,uint32(b)+40)
jM= *_i32(a,uint32(b)+92)
ahz= *_i32(a,uint32(b)+220)
if ahz==0{goto dD
}
*_i32(a,uint32(b)+28)=O
arm= *_i64(a,uint32(d))
fG=base.I32_wrap_i64(int64(uint64(arm*-3523014627193847808^ac8)>>(uint(base.I64_extend_i32_u(56-rn))%64)))
dE:if ahy!=0{goto dF
}
It=HW
dG:ahI= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=ahI+fG
Iu=fG&255*16843009
Iv=int32(uint32(fG)>>2)&1073741760
jR=jL+Iv
rx=int32(*_u8(a,uint32(jR)))
ry=72
ac9=0
dH:Iw=ry+jR
ahJ= *_i32(a,uint32(Iw-12))
Ix=ahJ^Iu
jS= -2139062144
Iy=16843009
Iz=2113665
ahK= *_i32(a,uint32(Iw-16))
IA=ahK^Iu
yN=base.I64_extend_i32_u(int32(uint32((Ix|jS-Iy|Ix)&jS*Iz)>>24)&240)|ac9<<8|base.I64_extend_i32_u(int32(uint32((IA|jS-Iy|IA)&jS*Iz)>>28))
IB=ry-8
if 11<IB{ry=IB
ac9=yN
goto dH
}
IC=jM+Iv<<2
ID=0
if yN== -1{fI=ID
goto i
}
fH=ID
nY=base.I64_rotr(yN^-1,base.I64_extend_i32_u(rx))
rz=int32(1)<<(uint(HZ)%32)
dI:IE=(base.I32_wrap_i64(base.I64_ctz(nY))+rx)&63
if IE!=0{goto dJ
}
jT=fH
rA=rz
dK:ada=(nY-1)&nY
if ada==0{fI=jT
goto i
}
if rA!=0{fH=jT
nY=ada
rz=rA
goto dI
}
fI=jT
i:IH=63
II=(rx-1)&IH
if II!=0{goto dL
}
IJ=IH
dM:rB=IJ+II
*_u8(a,uint32(jR))=uint8(rB)
*_u8(a,uint32(rB+jR))=uint8(fG)
IK= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=IK+1
*_i32(a,uint32(IC+rB<<2))=IK
if fI==0{goto dN
}
IL=4
rC=3
IM=c-rC
rD=0
cM=rC
dO:rE= *_i32(a,uint32(jK+rD<<2))
rF=bu+rE
IN=3
ahL= *_i32(a,uint32(rF+cM-IN))
ahM= *_i32(a,uint32(d+cM-IN))
if ahL!=ahM{jV=cM
goto Q
}
if uint32(IM)<=uint32(d){goto dP
}
IO= *_i32(a,uint32(rF))
IP= *_i32(a,uint32(d))
if IO==IP{goto dQ
}
cP=int32(uint32(base.I32_ctz(IO^IP))>>3)
R:if uint32(cP)<=uint32(cM){jV=cM
goto Q
}
*_i32(a,uint32(h+12))=O+rC-rE
if d+cP==c{rI=cP
goto S
}
jV=cP
Q:IW=rD+1
if IW!=fI{rD=IW
cM=jV
goto dO
}
rI=jV
S:m.G0=jK+256
w=rI
a:ahR=base.B2i32(uint32(bi)<uint32(w))
if uint32(bi)<uint32(w){goto dR
}
jW=bi
dS:if 4<=uint32(jW){goto dT
}
ace=d-j
*_i32(a,uint32(b)+220)=base.B2i32(2047<uint32(ace))
hO=b
hP=i
ex=b0
ey=j
ez=d+int32(uint32(ace)>>8)+1
eA=c
eB=h
eC=au
hQ=v
hR=u
eD=z
eE=oq
hS=aH
hT=B
eF=b1
hU=aq
eG=b2
eH=b3
hV=av
hW=aI
eI=b4
hX=bf
hY=bg
hZ=bh
f:if uint32(ez)<uint32(eD){b=hO
i=hP
b0=ex
j=ey
d=ez
c=eA
h=eB
au=eC
v=hQ
u=hR
z=eD
oq=eE
aH=hS
B=hT
b1=eF
aq=hU
b2=eG
b3=eH
av=hV
aI=hW
b4=eI
bf=hX
bg=hY
bh=hZ
goto dq
}
yF=ex
acF=ey
acG=eA
acH=eB
nP=eC
yG=eE
yH=eF
acI=eG
yI=eH
acJ=eI
goto c8
do:zf=y3
goto dp
ds:ot=int32(uint32(base.I32_ctz(zi^zj))>>3)
goto P
T:if uint32(aq)<=uint32(b5){b6=b5
os=eO
goto U
}
adY=int32(*_u16(a,uint32(eO)))
adZ=int32(*_u16(a,uint32(b5)))
if adY!=adZ{b6=b5
os=eO
goto U
}
zq=2
b6=b5+zq
os=eO+zq
U:if uint32(b6)<uint32(c){goto dU
}
zr=b6
dV:ot=zr-eM
goto P
dr:b5=eM
eO=zh
goto T
du:zp=d+eN+9
b5=zp
eO=zp+aw
goto T
dU:ad0=int32(*_u8(a,uint32(os)))
ad1=int32(*_u8(a,uint32(b6)))
zr=b6+base.B2i32(ad0==ad1)
goto dV
j: *_i32(a,uint32(bY))=aG
*_u16(a,uint32(bY)+4)=uint16(bW)
acf=yp-3
if 65536<=uint32(acf){goto dW
}
dX: *_u16(a,uint32(bY)+6)=uint16(acf)
acg=bY+8
*_i32(a,uint32(i)+4)=acg
ap0= *_i32(a,uint32(b)+220)
if ap0!=0{goto dY
}
dZ:nN=bd+yp
if nJ==0{goto V
}
if uint32(z)<uint32(nN){goto V
}
yz=nN
yA=nJ
yB=acg
yC=yq
A=yz
bZ=yA
acp=yB
es=yC
d0:ap2= *_i32(a,uint32(A))
ap3= *_i32(a,uint32(A-bZ))
if ap2!=ap3{goto d1
}
hL=A+4
yD=0-bZ
acq=hL+yD
if uint32(v)<=uint32(hL){goto d2
}
acr= *_i32(a,uint32(acq))
acs= *_i32(a,uint32(hL))
if acr!=acs{goto d3
}
act=A+8
hM=0
d4:acu=hM+act
if uint32(v)<=uint32(acu){goto d5
}
acv=hM+4
acw= *_i32(a,uint32(act+yD+hM))
acx= *_i32(a,uint32(acu))
if acw==acx{hM=acv
goto d4
}
nO=int32(uint32(base.I32_ctz(acx^acw))>>3)+acv
W:if uint32(A)<=uint32(B){goto d6
}
ev=acp
d7:acC=1
*_i32(a,uint32(ev))=acC
ap9=0
*_u16(a,uint32(ev)+4)=uint16(ap9)
acD=nO+acC
if 65536<=uint32(acD){goto d8
}
d9: *_u16(a,uint32(ev)+6)=uint16(acD)
acE=ev+8
*_i32(a,uint32(i)+4)=acE
ew=A+nO+4
if es==0{goto ea
}
if uint32(ew)<=uint32(z){yz=ew
yA=es
yB=acE
yC=bZ
A=yz
bZ=yA
acp=yB
es=yC
goto d0
}
hO=b
hP=i
ex=b0
ey=ew
ez=ew
eA=c
eB=h
eC=bZ
hQ=v
hR=u
eD=z
eE=es
hS=aH
hT=B
eF=b1
hU=aq
eG=b2
eH=b3
hV=av
hW=aI
eI=b4
hX=bf
hY=bg
hZ=bh
goto f
dw:switch u-4{case 0:goto eb
case 1:goto ec
default:}
agn=m.G0
i8=agn-256
m.G0=i8
bq= *_i32(a,uint32(b)+4)
J=d-bq
ago= *_i32(a,uint32(b)+184)
EK=int32(1)<<(uint(ago)%32)
qh= *_i32(a,uint32(b)+16)
if uint32(EK)<uint32(J-qh){goto ed
}
EL=qh
ee:agp= *_i32(a,uint32(b)+24)
EM=6
EN= *_i32(a,uint32(b)+196)
if uint32(EM)<=uint32(EN){goto ef
}
EO=EN
eg:ac1= *_i64(a,uint32(b)+80)
qi= *_i32(a,uint32(b)+36)
i9= *_i32(a,uint32(b)+40)
ja= *_i32(a,uint32(b)+92)
agq= *_i32(a,uint32(b)+220)
if agq==0{goto eh
}
*_i32(a,uint32(b)+28)=J
aqM= *_i64(a,uint32(d))
fn=base.I32_wrap_i64(int64(uint64(aqM*-3523014627271114752^ac1)>>(uint(base.I64_extend_i32_u(56-qi))%64)))
ei:if agp!=0{goto ej
}
Fi=EL
ek:agz= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=agz+fn
Fj=fn&255*16843009
Fk=int32(uint32(fn)>>2)&1073741760
jf=i9+Fk
qs=int32(*_u8(a,uint32(jf)))
qt=72
ac2=0
el:Fl=qt+jf
agA= *_i32(a,uint32(Fl-12))
Fm=agA^Fj
jg= -2139062144
Fn=16843009
Fo=2113665
agB= *_i32(a,uint32(Fl-16))
Fp=agB^Fj
yM=base.I64_extend_i32_u(int32(uint32((Fm|jg-Fn|Fm)&jg*Fo)>>24)&240)|ac2<<8|base.I64_extend_i32_u(int32(uint32((Fp|jg-Fn|Fp)&jg*Fo)>>28))
Fq=qt-8
if 11<Fq{qt=Fq
ac2=yM
goto el
}
Fr=ja+Fk<<2
Fs=0
if yM== -1{fp=Fs
goto k
}
fo=Fs
nV=base.I64_rotr(yM^-1,base.I64_extend_i32_u(qs))
qu=int32(1)<<(uint(EO)%32)
em:Ft=(base.I32_wrap_i64(base.I64_ctz(nV))+qs)&63
if Ft!=0{goto en
}
jh=fo
qv=qu
eo:ac3=(nV-1)&nV
if ac3==0{fp=jh
goto k
}
if qv!=0{fo=jh
nV=ac3
qu=qv
goto em
}
fp=jh
k:Fw=63
Fx=(qs-1)&Fw
if Fx!=0{goto ep
}
Fy=Fw
eq:qw=Fy+Fx
*_u8(a,uint32(jf))=uint8(qw)
*_u8(a,uint32(qw+jf))=uint8(fn)
Fz= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Fz+1
*_i32(a,uint32(Fr+qw<<2))=Fz
if fp==0{goto er
}
FA=4
qx=3
FB=c-qx
qy=0
cx=qx
es:qz= *_i32(a,uint32(i8+qy<<2))
qA=bq+qz
FC=3
agC= *_i32(a,uint32(qA+cx-FC))
agD= *_i32(a,uint32(d+cx-FC))
if agC!=agD{jj=cx
goto X
}
if uint32(FB)<=uint32(d){goto et
}
FD= *_i32(a,uint32(qA))
FE= *_i32(a,uint32(d))
if FD==FE{goto eu
}
cA=int32(uint32(base.I32_ctz(FD^FE))>>3)
Y:if uint32(cA)<=uint32(cx){jj=cx
goto X
}
*_i32(a,uint32(h+12))=J+qx-qz
if d+cA==c{qD=cA
goto Z
}
jj=cA
X:FL=qy+1
if FL!=fp{qy=FL
cx=jj
goto es
}
qD=jj
Z:m.G0=i8+256
w=qD
goto a
dv:switch u-4{case 0:goto ev
case 1:goto ew
default:}
ae6=m.G0
iw=ae6-256
m.G0=iw
bm= *_i32(a,uint32(b)+4)
F=d-bm
ae7= *_i32(a,uint32(b)+184)
BA=int32(1)<<(uint(ae7)%32)
pc= *_i32(a,uint32(b)+16)
if uint32(BA)<uint32(F-pc){goto ex
}
BB=pc
ey:ae8= *_i32(a,uint32(b)+24)
BC=6
BD= *_i32(a,uint32(b)+196)
if uint32(BC)<=uint32(BD){goto ez
}
BE=BD
eA:acU= *_i64(a,uint32(b)+80)
pd= *_i32(a,uint32(b)+36)
ix= *_i32(a,uint32(b)+40)
iy= *_i32(a,uint32(b)+92)
ae9= *_i32(a,uint32(b)+220)
if ae9==0{goto eB
}
afp= *_i32(a,uint32(d))
*_i32(a,uint32(b)+28)=F
e4=int32(uint32(base.I32_wrap_i64(acU)^afp*-1640531535)>>(uint(24-pd)%32))
eC:if ae8!=0{goto eD
}
B8=BB
eE:afq= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=afq+e4
B9=e4&255*16843009
Ca=int32(uint32(e4)>>2)&1073741760
iD=ix+Ca
pn=int32(*_u8(a,uint32(iD)))
po=72
acV=0
eF:Cb=po+iD
afr= *_i32(a,uint32(Cb-12))
Cc=afr^B9
iE= -2139062144
Cd=16843009
Ce=2113665
afs= *_i32(a,uint32(Cb-16))
Cf=afs^B9
yL=base.I64_extend_i32_u(int32(uint32((Cc|iE-Cd|Cc)&iE*Ce)>>24)&240)|acV<<8|base.I64_extend_i32_u(int32(uint32((Cf|iE-Cd|Cf)&iE*Ce)>>28))
Cg=po-8
if 11<Cg{po=Cg
acV=yL
goto eF
}
Ch=iy+Ca<<2
Ci=0
if yL== -1{e6=Ci
goto l
}
e5=Ci
nS=base.I64_rotr(yL^-1,base.I64_extend_i32_u(pn))
pp=int32(1)<<(uint(BE)%32)
eG:Cj=(base.I32_wrap_i64(base.I64_ctz(nS))+pn)&63
if Cj!=0{goto eH
}
iF=e5
pq=pp
eI:acW=(nS-1)&nS
if acW==0{e6=iF
goto l
}
if pq!=0{e5=iF
nS=acW
pp=pq
goto eG
}
e6=iF
l:Cm=63
Cn=(pn-1)&Cm
if Cn!=0{goto eJ
}
Co=Cm
eK:pr=Co+Cn
*_u8(a,uint32(iD))=uint8(pr)
*_u8(a,uint32(pr+iD))=uint8(e4)
Cp= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Cp+1
*_i32(a,uint32(Ch+pr<<2))=Cp
if e6==0{goto eL
}
Cq=4
ps=3
Cr=c-ps
pt=0
ci=ps
eM:pu= *_i32(a,uint32(iw+pt<<2))
pv=bm+pu
Cs=3
aft= *_i32(a,uint32(pv+ci-Cs))
afu= *_i32(a,uint32(d+ci-Cs))
if aft!=afu{iH=ci
goto aa
}
if uint32(Cr)<=uint32(d){goto eN
}
Ct= *_i32(a,uint32(pv))
Cu= *_i32(a,uint32(d))
if Ct==Cu{goto eO
}
cl=int32(uint32(base.I32_ctz(Ct^Cu))>>3)
ab:if uint32(cl)<=uint32(ci){iH=ci
goto aa
}
*_i32(a,uint32(h+12))=F+ps-pu
if d+cl==c{py=cl
goto ac
}
iH=cl
aa:CB=pt+1
if CB!=e6{pt=CB
ci=iH
goto eM
}
py=iH
ac:m.G0=iw+256
w=py
goto a
ew:Aw=0
aex=m.G0
ij=aex-256
m.G0=ij
bl= *_i32(a,uint32(b)+4)
D=d-bl
aey= *_i32(a,uint32(b)+184)
oP= *_i32(a,uint32(b)+16)
aez= *_i32(a,uint32(b)+24)
Ax= *_i32(a,uint32(b)+196)
acS= *_i64(a,uint32(b)+80)
oQ= *_i32(a,uint32(b)+36)
ik= *_i32(a,uint32(b)+40)
il= *_i32(a,uint32(b)+92)
aeA= *_i32(a,uint32(b)+220)
if aeA==Aw{goto eP
}
aeQ= *_i32(a,uint32(d))
*_i32(a,uint32(b)+28)=D
eY=int32(uint32(base.I32_wrap_i64(acS)^aeQ*-1640531535)>>(uint(24-oQ)%32))
eQ:aeR= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=aeR+eY
o0=3
AZ=int32(uint32(eY)>>(uint(o0)%32))&536870880
E=ik+AZ
o1=int32(*_u8(a,uint32(E)))
A0=il+AZ<<2
A1=0
ax=16843009
aK=eY&255*ax
aeS= *_i32(a,uint32(E)+28)
A2=aK^aeS
k= -2139062144
aL=2113665
iq=24
ir=240
aeT= *_i32(a,uint32(E)+24)
A3=aeT^aK
is=28
o2=8
aeU= *_i32(a,uint32(E)+20)
A4=aeU^aK
aeV= *_i32(a,uint32(E)+16)
A5=aeV^aK
aeW= *_i32(a,uint32(E)+12)
A6=aeW^aK
aeX= *_i32(a,uint32(E)+8)
A7=aeX^aK
aeY= *_i32(a,uint32(E)+4)
A8=aeY^aK
aeZ= *_i32(a,uint32(E))
A9=aeZ^aK
Ba=(((int32(uint32((A2|k-ax|A2)&k*aL)>>(uint(iq)%32))&ir|int32(uint32((A3|k-ax|A3)&k*aL)>>(uint(is)%32)))<<(uint(o2)%32)|int32(uint32((A4|k-ax|A4)&k*aL)>>(uint(iq)%32))&ir|int32(uint32((A5|k-ax|A5)&k*aL)>>(uint(is)%32)))<<(uint(o2)%32)|int32(uint32((A6|k-ax|A6)&k*aL)>>(uint(iq)%32))&ir|int32(uint32((A7|k-ax|A7)&k*aL)>>(uint(is)%32)))<<(uint(o2)%32)|int32(uint32((A8|k-ax|A8)&k*aL)>>(uint(iq)%32))&ir|int32(uint32((A9|k-ax|A9)&k*aL)>>(uint(is)%32))
if Ba== -1{e0=A1
goto m
}
Bb=int32(1)<<(uint(aey)%32)
if uint32(Bb)<uint32(D-oP){goto eR
}
Bc=oP
eS:if aez!=0{goto eT
}
Bd=Bc
eU:Be=5
if uint32(Be)<=uint32(Ax){goto eV
}
Bf=Ax
eW:o3=int32(1)<<(uint(Bf)%32)
eZ=A1
nR=base.I64_extend_i32_u(base.I32_rotr(Ba^-1,o1))
eX:Bg=(base.I32_wrap_i64(base.I64_ctz(nR))+o1)&31
if Bg!=0{goto eY
}
o4=o3
it=eZ
eZ:acT=(nR-1)&nR
if acT==0{e0=it
goto m
}
if o4!=0{o3=o4
eZ=it
nR=acT
goto eX
}
e0=it
m:Bj=31
Bk=(o1-1)&Bj
if Bk!=0{goto e0
}
Bl=Bj
e1:o5=Bl+Bk
*_u8(a,uint32(E))=uint8(o5)
*_u8(a,uint32(o5+E))=uint8(eY)
Bm= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Bm+1
*_i32(a,uint32(A0+o5<<2))=Bm
if e0==0{pb=o0
goto ad
}
Bn=4
Bo=3
Bp=c-Bo
cd=o0
o6=0
e2:o7= *_i32(a,uint32(ij+o6<<2))
o8=bl+o7
Bq=3
ae0= *_i32(a,uint32(o8+cd-Bq))
ae1= *_i32(a,uint32(d+cd-Bq))
if ae0!=ae1{iv=cd
goto ae
}
if uint32(Bp)<=uint32(d){goto e3
}
Br= *_i32(a,uint32(o8))
Bs= *_i32(a,uint32(d))
if Br==Bs{goto e4
}
cg=int32(uint32(base.I32_ctz(Bs^Br))>>3)
af:if uint32(cg)<=uint32(cd){iv=cd
goto ae
}
*_i32(a,uint32(h+12))=D+Bo-o7
if d+cg==c{pb=cg
goto ad
}
iv=cg
ae:Bz=o6+1
if Bz!=e0{cd=iv
o6=Bz
goto e2
}
pb=iv
ad:m.G0=ij+256
w=pb
goto a
ev:zs=0
ad2=m.G0
h5=ad2-256
m.G0=h5
bj= *_i32(a,uint32(b)+4)
C=d-bj
ad3= *_i32(a,uint32(b)+184)
ou= *_i32(a,uint32(b)+16)
ad4= *_i32(a,uint32(b)+24)
zt= *_i32(a,uint32(b)+196)
acQ= *_i64(a,uint32(b)+80)
ov= *_i32(a,uint32(b)+36)
h6= *_i32(a,uint32(b)+40)
h7= *_i32(a,uint32(b)+92)
ad5= *_i32(a,uint32(b)+220)
if ad5==zs{goto e5
}
ael= *_i32(a,uint32(d))
*_i32(a,uint32(b)+28)=C
eR=int32(uint32(base.I32_wrap_i64(acQ)^ael*-1640531535)>>(uint(24-ov)%32))
e6:aem= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=aem+eR
zV=int32(uint32(eR)>>4)&268435440
bk=h6+zV
ic=int32(*_u8(a,uint32(bk)))
zW=h7+zV<<2
zX=0
eS=16843009
id=eR&255*eS
aen= *_i32(a,uint32(bk)+12)
zY=id^aen
aJ= -2139062144
ie=2113665
zZ=24
z0=240
aeo= *_i32(a,uint32(bk)+8)
z1=aeo^id
z2=28
aep= *_i32(a,uint32(bk)+4)
z3=aep^id
aeq= *_i32(a,uint32(bk))
z4=aeq^id
z5=(int32(uint32((zY|aJ-eS|zY)&aJ*ie)>>(uint(zZ)%32))&z0|int32(uint32((z1|aJ-eS|z1)&aJ*ie)>>(uint(z2)%32)))<<8|int32(uint32((z3|aJ-eS|z3)&aJ*ie)>>(uint(zZ)%32))&z0|int32(uint32((z4|aJ-eS|z4)&aJ*ie)>>(uint(z2)%32))
if z5==65535{eU=zX
goto n
}
z6=int32(1)<<(uint(ad3)%32)
if uint32(z6)<uint32(C-ou){goto e7
}
z7=ou
e8:if ad4!=0{goto e9
}
z8=z7
fa:z9=4
if uint32(z9)<=uint32(zt){goto fb
}
Aa=zt
fc:Ab=z5^ -1
Ac=15
oF=int32(1)<<(uint(Aa)%32)
eT=zX
nQ=base.I64_extend_i32_u(int32(int64(int32(uint32(Ab&65535)>>(uint(ic&Ac)%32)))|int64(Ab<<(uint((0-ic)&Ac)%32))))&65535
fd:Ad=(base.I32_wrap_i64(base.I64_ctz(nQ))+ic)&15
if Ad!=0{goto fe
}
oG=oF
ig=eT
ff:acR=(nQ-1)&nQ
if acR==0{eU=ig
goto n
}
if oG!=0{oF=oG
eT=ig
nQ=acR
goto fd
}
eU=ig
n:Ag=15
Ah=(ic-1)&Ag
if Ah!=0{goto fg
}
Ai=Ag
fh:oH=Ai+Ah
*_u8(a,uint32(bk))=uint8(oH)
*_u8(a,uint32(oH+bk))=uint8(eR)
Aj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Aj+1
*_i32(a,uint32(zW+oH<<2))=Aj
if eU==0{goto fi
}
Ak=4
oI=3
Al=c-oI
b8=oI
oJ=0
fj:oK= *_i32(a,uint32(h5+oJ<<2))
oL=bj+oK
Am=3
aer= *_i32(a,uint32(oL+b8-Am))
aes= *_i32(a,uint32(d+b8-Am))
if aer!=aes{ii=b8
goto ag
}
if uint32(Al)<=uint32(d){goto fk
}
An= *_i32(a,uint32(oL))
Ao= *_i32(a,uint32(d))
if An==Ao{goto fl
}
cb=int32(uint32(base.I32_ctz(Ao^An))>>3)
ah:if uint32(cb)<=uint32(b8){ii=b8
goto ag
}
*_i32(a,uint32(h+12))=C+oI-oK
if d+cb==c{oO=cb
goto ai
}
ii=cb
ag:Av=oJ+1
if Av!=eU{b8=ii
oJ=Av
goto fj
}
oO=ii
ai:m.G0=h5+256
w=oO
goto a
e5:h8=b+44
eP= *_i32(a,uint32(b)+28)
if uint32(C-eP)<385{goto fm
}
if uint32(eP)<=4294967199{goto fn
}
oy=h7
oz=h6
fo:b7=C-32
zD=8
zE=1
zF=d+zE
zG=b7+bj
zH=zF-zG+zE
if uint32(zD)<=uint32(zH){goto fp
}
zI=zH
fq:if uint32(zG)<=uint32(zF){goto fr
}
oA=0
fs:if uint32(b7+oA)<=uint32(b7){ib=b7
oB=oy
oC=oz
goto aj
}
aeb= *_i32(a,uint32(b)+36)
aec= *_i32(a,uint32(b)+80)
ia=b7
zJ=oA
ft:aed= *_i32(a,uint32(ia+bj))
*_i32(a,uint32(h8+ia&7<<2))=int32(uint32(aed*-1640531535^aec)>>(uint(24-aeb)%32))
zK=1
zL=zJ-zK
if zL!=0{ia=ia+zK
zJ=zL
goto ft
}
ib=b7
oB=oy
oC=oz
aj:if uint32(ib)<uint32(C){goto fu
}
fv: *_i32(a,uint32(b)+28)=C
zU=h8+C&7<<2
aej= *_i32(a,uint32(zU))
aek= *_i32(a,uint32(C+bj)+8)
*_i32(a,uint32(zU))=int32(uint32(base.I32_wrap_i64(acQ)^aek*-1640531535)>>(uint(24-ov)%32))
eR=aej
goto e6
fm:ib=eP
oB=h7
oC=h6
goto aj
fn:h9=zs
fw:zu=eP+h9
zv=h8+zu&7<<2
zw= *_i32(a,uint32(zv))
ad6= *_i32(a,uint32(b)+80)
ad7= *_i32(a,uint32(h9+(eP+bj+8)))
*_i32(a,uint32(zv))=int32(uint32(ad6^ad7*-1640531535)>>(uint(24-ov)%32))
zx=int32(uint32(zw)>>4)&268435440
ow=h6+zx
zy=15
ad8=int32(*_u8(a,uint32(ow)))
zz=(ad8-1)&zy
if zz!=0{goto fx
}
zA=zy
fy:ox=zA+zz
*_u8(a,uint32(ow))=uint8(ox)
*_u8(a,uint32(ow+ox))=uint8(zw)
zB=2
*_i32(a,uint32(h7+zx<<(uint(zB)%32)+ox<<(uint(zB)%32)))=zu
zC=h9+1
if zC!=96{h9=zC
goto fw
}
ad9= *_i32(a,uint32(b)+40)
aea= *_i32(a,uint32(b)+92)
oy=aea
oz=ad9
goto fo
fx:zA=0
goto fy
fp:zI=zD
goto fq
fr:oA=zI
goto fs
fu:aee= *_i32(a,uint32(b)+4)
aef= *_i32(a,uint32(b)+36)
eQ=ib
fz:zM=h8+eQ&7<<2
zN= *_i32(a,uint32(zM))
aeg= *_i32(a,uint32(b)+80)
aeh= *_i32(a,uint32(eQ+(aee+8)))
*_i32(a,uint32(zM))=int32(uint32(aeg^aeh*-1640531535)>>(uint(24-aef)%32))
zO=int32(uint32(zN)>>4)&268435440
oD=oC+zO
zP=15
aei=int32(*_u8(a,uint32(oD)))
zQ=(aei-1)&zP
if zQ!=0{goto fA
}
zR=zP
fB:oE=zR+zQ
*_u8(a,uint32(oD))=uint8(oE)
*_u8(a,uint32(oE+oD))=uint8(zN)
zS=2
*_i32(a,uint32(oB+zO<<(uint(zS)%32)+oE<<(uint(zS)%32)))=eQ
zT=eQ+1
if uint32(zT)<uint32(C){eQ=zT
goto fz
}
goto fv
fA:zR=0
goto fB
e7:z7=C-z6
goto e8
e9:z8=ou
goto fa
fb:Aa=z9
goto fc
fe:Ae= *_i32(a,uint32(zW+Ad<<2))
if uint32(Ae)<uint32(z8){eU=eT
goto n
}
*_i32(a,uint32(h5+eT<<2))=Ae
Af=1
oG=oF-Af
ig=eT+Af
goto ff
fg:Ai=0
goto fh
fi:oO=3
goto ai
ak:if uint32(c-1)<=uint32(b9){ca=b9
oN=eV
goto al
}
aet=int32(*_u16(a,uint32(eV)))
aeu=int32(*_u16(a,uint32(b9)))
if aet!=aeu{ca=b9
oN=eV
goto al
}
At=2
ca=b9+At
oN=eV+At
al:if uint32(ca)<uint32(c){goto fC
}
Au=ca
fD:cb=Au-d
goto ah
fk:b9=d
eV=oL
goto ak
fl:ih=0
fE:Ap=ih+(oK+(bj+Ak))
oM=ih+(d+Ak)
if uint32(Al)<=uint32(oM){b9=oM
eV=Ap
goto ak
}
Aq=ih+4
Ar= *_i32(a,uint32(Ap))
As= *_i32(a,uint32(oM))
if Ar==As{ih=Aq
goto fE
}
cb=int32(uint32(base.I32_ctz(As^Ar))>>3)+Aq
goto ah
fC:aev=int32(*_u8(a,uint32(oN)))
aew=int32(*_u8(a,uint32(ca)))
Au=ca+base.B2i32(aev==aew)
goto fD
eP:im=b+44
eW= *_i32(a,uint32(b)+28)
if uint32(D-eW)<385{goto fF
}
if uint32(eW)<=4294967199{goto fG
}
oT=ik
oU=il
fH:cc=D-32
AH=8
AI=1
AJ=d+AI
AK=cc+bl
AL=AJ-AK+AI
if uint32(AH)<=uint32(AL){goto fI
}
AM=AL
fJ:if uint32(AK)<=uint32(AJ){goto fK
}
oV=0
fL:if uint32(cc+oV)<=uint32(cc){ip=cc
oW=oT
oX=oU
goto am
}
aeG= *_i32(a,uint32(b)+36)
aeH= *_i32(a,uint32(b)+80)
io=cc
AN=oV
fM:aeI= *_i32(a,uint32(io+bl))
*_i32(a,uint32(im+io&7<<2))=int32(uint32(aeI*-1640531535^aeH)>>(uint(24-aeG)%32))
AO=1
AP=AN-AO
if AP!=0{io=io+AO
AN=AP
goto fM
}
ip=cc
oW=oT
oX=oU
am:if uint32(ip)<uint32(D){goto fN
}
fO: *_i32(a,uint32(b)+28)=D
AY=im+D&7<<2
aeO= *_i32(a,uint32(AY))
aeP= *_i32(a,uint32(D+bl)+8)
*_i32(a,uint32(AY))=int32(uint32(base.I32_wrap_i64(acS)^aeP*-1640531535)>>(uint(24-oQ)%32))
eY=aeO
goto eQ
fF:ip=eW
oW=ik
oX=il
goto am
fG:in=Aw
fP:Ay=eW+in
Az=im+Ay&7<<2
AA= *_i32(a,uint32(Az))
aeB= *_i32(a,uint32(b)+80)
aeC= *_i32(a,uint32(in+(eW+bl+8)))
*_i32(a,uint32(Az))=int32(uint32(aeB^aeC*-1640531535)>>(uint(24-oQ)%32))
AB=int32(uint32(AA)>>3)&536870880
oR=ik+AB
AC=31
aeD=int32(*_u8(a,uint32(oR)))
AD=(aeD-1)&AC
if AD!=0{goto fQ
}
AE=AC
fR:oS=AE+AD
*_u8(a,uint32(oR))=uint8(oS)
*_u8(a,uint32(oS+oR))=uint8(AA)
AF=2
*_i32(a,uint32(il+AB<<(uint(AF)%32)+oS<<(uint(AF)%32)))=Ay
AG=in+1
if AG!=96{in=AG
goto fP
}
aeE= *_i32(a,uint32(b)+92)
aeF= *_i32(a,uint32(b)+40)
oT=aeF
oU=aeE
goto fH
fQ:AE=0
goto fR
fI:AM=AH
goto fJ
fK:oV=AM
goto fL
fN:aeJ= *_i32(a,uint32(b)+4)
aeK= *_i32(a,uint32(b)+36)
eX=ip
fS:AQ=im+eX&7<<2
AR= *_i32(a,uint32(AQ))
aeL= *_i32(a,uint32(b)+80)
aeM= *_i32(a,uint32(eX+(aeJ+8)))
*_i32(a,uint32(AQ))=int32(uint32(aeL^aeM*-1640531535)>>(uint(24-aeK)%32))
AS=int32(uint32(AR)>>3)&536870880
oY=oW+AS
AT=31
aeN=int32(*_u8(a,uint32(oY)))
AU=(aeN-1)&AT
if AU!=0{goto fT
}
AV=AT
fU:oZ=AV+AU
*_u8(a,uint32(oY))=uint8(oZ)
*_u8(a,uint32(oZ+oY))=uint8(AR)
AW=2
*_i32(a,uint32(oX+AS<<(uint(AW)%32)+oZ<<(uint(AW)%32)))=eX
AX=eX+1
if uint32(AX)<uint32(D){eX=AX
goto fS
}
goto fO
fT:AV=0
goto fU
eR:Bc=D-Bb
goto eS
eT:Bd=oP
goto eU
eV:Bf=Be
goto eW
eY:Bh= *_i32(a,uint32(A0+Bg<<2))
if uint32(Bh)<uint32(Bd){e0=eZ
goto m
}
*_i32(a,uint32(ij+eZ<<2))=Bh
Bi=1
o4=o3-Bi
it=eZ+Bi
goto eZ
e0:Bl=0
goto e1
an:if uint32(c-1)<=uint32(ce){cf=ce
pa=e1
goto ao
}
ae2=int32(*_u16(a,uint32(e1)))
ae3=int32(*_u16(a,uint32(ce)))
if ae2!=ae3{cf=ce
pa=e1
goto ao
}
Bx=2
cf=ce+Bx
pa=e1+Bx
ao:if uint32(cf)<uint32(c){goto fV
}
By=cf
fW:cg=By-d
goto af
e3:ce=d
e1=o8
goto an
e4:iu=0
fX:Bt=iu+(o7+(bl+Bn))
o9=iu+(d+Bn)
if uint32(Bp)<=uint32(o9){ce=o9
e1=Bt
goto an
}
Bu=iu+4
Bv= *_i32(a,uint32(Bt))
Bw= *_i32(a,uint32(o9))
if Bv==Bw{iu=Bu
goto fX
}
cg=int32(uint32(base.I32_ctz(Bw^Bv))>>3)+Bu
goto af
fV:ae4=int32(*_u8(a,uint32(pa)))
ae5=int32(*_u8(a,uint32(cf)))
By=cf+base.B2i32(ae4==ae5)
goto fW
ex:BB=F-BA
goto ey
ez:BE=BC
goto eA
eB:iz=b+44
e2= *_i32(a,uint32(b)+28)
if uint32(F-e2)<385{goto fY
}
if uint32(e2)<=4294967199{goto fZ
}
pg=ix
ph=iy
f0:ch=F-32
BP=8
BQ=1
BR=d+BQ
BS=ch+bm
BT=BR-BS+BQ
if uint32(BP)<=uint32(BT){goto f1
}
BU=BT
f2:if uint32(BS)<=uint32(BR){goto f3
}
pi=0
f4:if uint32(ch+pi)<=uint32(ch){iC=ch
pj=pg
pk=ph
goto ap
}
aff= *_i32(a,uint32(b)+36)
afg= *_i32(a,uint32(b)+80)
iB=ch
BV=pi
f5:afh= *_i32(a,uint32(iB+bm))
*_i32(a,uint32(iz+iB&7<<2))=int32(uint32(afh*-1640531535^afg)>>(uint(24-aff)%32))
BW=1
BX=BV-BW
if BX!=0{iB=iB+BW
BV=BX
goto f5
}
iC=ch
pj=pg
pk=ph
ap:if uint32(iC)<uint32(F){goto f6
}
f7: *_i32(a,uint32(b)+28)=F
B7=iz+F&7<<2
afn= *_i32(a,uint32(B7))
afo= *_i32(a,uint32(F+bm)+8)
*_i32(a,uint32(B7))=int32(uint32(base.I32_wrap_i64(acU)^afo*-1640531535)>>(uint(24-pd)%32))
e4=afn
goto eC
fY:iC=e2
pj=ix
pk=iy
goto ap
fZ:iA=0
f8:BF=e2+iA
BG=2
BH=iz+BF&7<<(uint(BG)%32)
BI= *_i32(a,uint32(BH))
afa= *_i32(a,uint32(b)+80)
afb= *_i32(a,uint32(iA+(e2+bm+8)))
*_i32(a,uint32(BH))=int32(uint32(afa^afb*-1640531535)>>(uint(24-pd)%32))
BJ=int32(uint32(BI)>>(uint(BG)%32))&1073741760
pe=ix+BJ
BK=63
afc=int32(*_u8(a,uint32(pe)))
BL=(afc-1)&BK
if BL!=0{goto f9
}
BM=BK
ga:pf=BM+BL
*_u8(a,uint32(pe))=uint8(pf)
*_u8(a,uint32(pe+pf))=uint8(BI)
BN=2
*_i32(a,uint32(iy+BJ<<(uint(BN)%32)+pf<<(uint(BN)%32)))=BF
BO=iA+1
if BO!=96{iA=BO
goto f8
}
afd= *_i32(a,uint32(b)+92)
afe= *_i32(a,uint32(b)+40)
pg=afe
ph=afd
goto f0
f9:BM=0
goto ga
f1:BU=BP
goto f2
f3:pi=BU
goto f4
f6:afi= *_i32(a,uint32(b)+4)
afj= *_i32(a,uint32(b)+36)
e3=iC
gb:BY=2
BZ=iz+e3&7<<(uint(BY)%32)
B0= *_i32(a,uint32(BZ))
afk= *_i32(a,uint32(b)+80)
afl= *_i32(a,uint32(e3+(afi+8)))
*_i32(a,uint32(BZ))=int32(uint32(afk^afl*-1640531535)>>(uint(24-afj)%32))
B1=int32(uint32(B0)>>(uint(BY)%32))&1073741760
pl=pj+B1
B2=63
afm=int32(*_u8(a,uint32(pl)))
B3=(afm-1)&B2
if B3!=0{goto gc
}
B4=B2
gd:pm=B4+B3
*_u8(a,uint32(pl))=uint8(pm)
*_u8(a,uint32(pl+pm))=uint8(B0)
B5=2
*_i32(a,uint32(pk+B1<<(uint(B5)%32)+pm<<(uint(B5)%32)))=e3
B6=e3+1
if uint32(B6)<uint32(F){e3=B6
goto gb
}
goto f7
gc:B4=0
goto gd
eD:B8=pc
goto eE
eH:Ck= *_i32(a,uint32(Ch+Cj<<2))
if uint32(Ck)<uint32(B8){e6=e5
goto l
}
*_i32(a,uint32(iw+e5<<2))=Ck
Cl=1
iF=e5+Cl
pq=pp-Cl
goto eI
eJ:Co=0
goto eK
eL:py=3
goto ac
aq:if uint32(c-1)<=uint32(cj){ck=cj
px=e7
goto ar
}
afv=int32(*_u16(a,uint32(e7)))
afw=int32(*_u16(a,uint32(cj)))
if afv!=afw{ck=cj
px=e7
goto ar
}
Cz=2
ck=cj+Cz
px=e7+Cz
ar:if uint32(ck)<uint32(c){goto ge
}
CA=ck
gf:cl=CA-d
goto ab
eN:cj=d
e7=pv
goto aq
eO:iG=0
gg:Cv=pu+(bm+Cq)+iG
pw=iG+(d+Cq)
if uint32(Cr)<=uint32(pw){cj=pw
e7=Cv
goto aq
}
Cw=iG+4
Cx= *_i32(a,uint32(Cv))
Cy= *_i32(a,uint32(pw))
if Cx==Cy{iG=Cw
goto gg
}
cl=int32(uint32(base.I32_ctz(Cy^Cx))>>3)+Cw
goto ab
ge:afx=int32(*_u8(a,uint32(px)))
afy=int32(*_u8(a,uint32(ck)))
CA=ck+base.B2i32(afx==afy)
goto gf
ec:DG=0
afW=m.G0
iV=afW-256
m.G0=iV
bp= *_i32(a,uint32(b)+4)
H=d-bp
afX= *_i32(a,uint32(b)+184)
pU= *_i32(a,uint32(b)+16)
afY= *_i32(a,uint32(b)+24)
DH= *_i32(a,uint32(b)+196)
acZ= *_i64(a,uint32(b)+80)
pV= *_i32(a,uint32(b)+36)
iW= *_i32(a,uint32(b)+40)
iX= *_i32(a,uint32(b)+92)
afZ= *_i32(a,uint32(b)+220)
if afZ==DG{goto gh
}
*_i32(a,uint32(b)+28)=H
aqA= *_i64(a,uint32(d))
fh=base.I32_wrap_i64(int64(uint64(aqA*-3523014627271114752^acZ)>>(uint(base.I64_extend_i32_u(56-pV))%64)))
gi:af8= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=af8+fh
p5=3
D9=int32(uint32(fh)>>(uint(p5)%32))&536870880
I=iW+D9
p6=int32(*_u8(a,uint32(I)))
Ea=iX+D9<<2
Eb=0
ay=16843009
aN=fh&255*ay
af9= *_i32(a,uint32(I)+28)
Ec=aN^af9
l= -2139062144
aO=2113665
i2=24
i3=240
aga= *_i32(a,uint32(I)+24)
Ed=aga^aN
i4=28
p7=8
agb= *_i32(a,uint32(I)+20)
Ee=agb^aN
agc= *_i32(a,uint32(I)+16)
Ef=agc^aN
agd= *_i32(a,uint32(I)+12)
Eg=agd^aN
age= *_i32(a,uint32(I)+8)
Eh=age^aN
agf= *_i32(a,uint32(I)+4)
Ei=agf^aN
agg= *_i32(a,uint32(I))
Ej=agg^aN
Ek=(((int32(uint32((Ec|l-ay|Ec)&l*aO)>>(uint(i2)%32))&i3|int32(uint32((Ed|l-ay|Ed)&l*aO)>>(uint(i4)%32)))<<(uint(p7)%32)|int32(uint32((Ee|l-ay|Ee)&l*aO)>>(uint(i2)%32))&i3|int32(uint32((Ef|l-ay|Ef)&l*aO)>>(uint(i4)%32)))<<(uint(p7)%32)|int32(uint32((Eg|l-ay|Eg)&l*aO)>>(uint(i2)%32))&i3|int32(uint32((Eh|l-ay|Eh)&l*aO)>>(uint(i4)%32)))<<(uint(p7)%32)|int32(uint32((Ei|l-ay|Ei)&l*aO)>>(uint(i2)%32))&i3|int32(uint32((Ej|l-ay|Ej)&l*aO)>>(uint(i4)%32))
if Ek== -1{fj=Eb
goto o
}
El=int32(1)<<(uint(afX)%32)
if uint32(El)<uint32(H-pU){goto gj
}
Em=pU
gk:if afY!=0{goto gl
}
En=Em
gm:Eo=5
if uint32(Eo)<=uint32(DH){goto gn
}
Ep=DH
gp:p8=int32(1)<<(uint(Ep)%32)
fi=Eb
nU=base.I64_extend_i32_u(base.I32_rotr(Ek^-1,p6))
gq:Eq=(base.I32_wrap_i64(base.I64_ctz(nU))+p6)&31
if Eq!=0{goto gr
}
p9=p8
i5=fi
gs:ac0=(nU-1)&nU
if ac0==0{fj=i5
goto o
}
if p9!=0{p8=p9
fi=i5
nU=ac0
goto gq
}
fj=i5
o:Et=31
Eu=(p6-1)&Et
if Eu!=0{goto gt
}
Ev=Et
gu:qa=Ev+Eu
*_u8(a,uint32(I))=uint8(qa)
*_u8(a,uint32(qa+I))=uint8(fh)
Ew= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Ew+1
*_i32(a,uint32(Ea+qa<<2))=Ew
if fj==0{qg=p5
goto as
}
Ex=4
Ey=3
Ez=c-Ey
qb=0
cs=p5
gv:qc= *_i32(a,uint32(iV+qb<<2))
qd=bp+qc
EA=3
agh= *_i32(a,uint32(qd+cs-EA))
agi= *_i32(a,uint32(d+cs-EA))
if agh!=agi{i7=cs
goto at
}
if uint32(Ez)<=uint32(d){goto gw
}
EB= *_i32(a,uint32(qd))
EC= *_i32(a,uint32(d))
if EB==EC{goto gx
}
cv=int32(uint32(base.I32_ctz(EC^EB))>>3)
au:if uint32(cv)<=uint32(cs){i7=cs
goto at
}
*_i32(a,uint32(h+12))=H+Ey-qc
if d+cv==c{qg=cv
goto as
}
i7=cv
at:EJ=qb+1
if EJ!=fj{qb=EJ
cs=i7
goto gv
}
qg=i7
as:m.G0=iV+256
w=qg
goto a
eb:CC=0
afz=m.G0
iI=afz-256
m.G0=iI
bn= *_i32(a,uint32(b)+4)
G=d-bn
afA= *_i32(a,uint32(b)+184)
pz= *_i32(a,uint32(b)+16)
afB= *_i32(a,uint32(b)+24)
CD= *_i32(a,uint32(b)+196)
acX= *_i64(a,uint32(b)+80)
pA= *_i32(a,uint32(b)+36)
iJ= *_i32(a,uint32(b)+40)
iK= *_i32(a,uint32(b)+92)
afC= *_i32(a,uint32(b)+220)
if afC==CC{goto gy
}
*_i32(a,uint32(b)+28)=G
aqo= *_i64(a,uint32(d))
fa=base.I32_wrap_i64(int64(uint64(aqo*-3523014627271114752^acX)>>(uint(base.I64_extend_i32_u(56-pA))%64)))
gz:afL= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=afL+fa
C5=int32(uint32(fa)>>4)&268435440
bo=iJ+C5
iP=int32(*_u8(a,uint32(bo)))
C6=iK+C5<<2
C7=0
fb=16843009
iQ=fa&255*fb
afM= *_i32(a,uint32(bo)+12)
C8=iQ^afM
aM= -2139062144
iR=2113665
C9=24
Da=240
afN= *_i32(a,uint32(bo)+8)
Db=afN^iQ
Dc=28
afO= *_i32(a,uint32(bo)+4)
Dd=afO^iQ
afP= *_i32(a,uint32(bo))
De=afP^iQ
Df=(int32(uint32((C8|aM-fb|C8)&aM*iR)>>(uint(C9)%32))&Da|int32(uint32((Db|aM-fb|Db)&aM*iR)>>(uint(Dc)%32)))<<8|int32(uint32((Dd|aM-fb|Dd)&aM*iR)>>(uint(C9)%32))&Da|int32(uint32((De|aM-fb|De)&aM*iR)>>(uint(Dc)%32))
if Df==65535{fd=C7
goto p
}
Dg=int32(1)<<(uint(afA)%32)
if uint32(Dg)<uint32(G-pz){goto gA
}
Dh=pz
gB:if afB!=0{goto gC
}
Di=Dh
gD:Dj=4
if uint32(Dj)<=uint32(CD){goto gE
}
Dk=CD
gF:Dl=Df^ -1
Dm=15
pK=int32(1)<<(uint(Dk)%32)
fc=C7
nT=base.I64_extend_i32_u(int32(int64(int32(uint32(Dl&65535)>>(uint(iP&Dm)%32)))|int64(Dl<<(uint((0-iP)&Dm)%32))))&65535
gG:Dn=(base.I32_wrap_i64(base.I64_ctz(nT))+iP)&15
if Dn!=0{goto gH
}
pL=pK
iS=fc
gI:acY=(nT-1)&nT
if acY==0{fd=iS
goto p
}
if pL!=0{pK=pL
fc=iS
nT=acY
goto gG
}
fd=iS
p:Dq=15
Dr=(iP-1)&Dq
if Dr!=0{goto gJ
}
Ds=Dq
gK:pM=Ds+Dr
*_u8(a,uint32(bo))=uint8(pM)
*_u8(a,uint32(pM+bo))=uint8(fa)
Dt= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Dt+1
*_i32(a,uint32(C6+pM<<2))=Dt
if fd==0{goto gL
}
Du=4
pN=3
Dv=c-pN
cn=pN
pO=0
gM:pP= *_i32(a,uint32(iI+pO<<2))
pQ=bn+pP
Dw=3
afQ= *_i32(a,uint32(pQ+cn-Dw))
afR= *_i32(a,uint32(d+cn-Dw))
if afQ!=afR{iU=cn
goto av
}
if uint32(Dv)<=uint32(d){goto gN
}
Dx= *_i32(a,uint32(pQ))
Dy= *_i32(a,uint32(d))
if Dx==Dy{goto gO
}
cq=int32(uint32(base.I32_ctz(Dy^Dx))>>3)
aw:if uint32(cq)<=uint32(cn){iU=cn
goto av
}
*_i32(a,uint32(h+12))=G+pN-pP
if d+cq==c{pT=cq
goto ax
}
iU=cq
av:DF=pO+1
if DF!=fd{cn=iU
pO=DF
goto gM
}
pT=iU
ax:m.G0=iI+256
w=pT
goto a
gy:iL=b+44
e8= *_i32(a,uint32(b)+28)
if uint32(G-e8)<385{goto gP
}
if uint32(e8)<=4294967199{goto gQ
}
pD=iK
pE=iJ
gR:cm=G-32
CN=8
CO=1
CP=d+CO
CQ=cm+bn
CR=CP-CQ+CO
if uint32(CN)<=uint32(CR){goto gS
}
CS=CR
gT:if uint32(CQ)<=uint32(CP){goto gU
}
pF=0
gV:if uint32(cm+pF)<=uint32(cm){iO=cm
pG=pD
pH=pE
goto ay
}
afG= *_i32(a,uint32(b)+36)
aqg= *_i64(a,uint32(b)+80)
iN=cm
CT=pF
gW:aqh= *_i64(a,uint32(iN+bn))
aqi=int64(uint64(aqh*-3523014627271114752^aqg)>>(uint(base.I64_extend_i32_u(56-afG))%64))
*_u32(a,uint32(iL+iN&7<<2))=uint32(aqi)
CU=1
CV=CT-CU
if CV!=0{iN=iN+CU
CT=CV
goto gW
}
iO=cm
pG=pD
pH=pE
ay:if uint32(iO)<uint32(G){goto gX
}
gY: *_i32(a,uint32(b)+28)=G
C4=iL+G&7<<2
afK= *_i32(a,uint32(C4))
aqm= *_i64(a,uint32(G+bn)+8)
aqn=int64(uint64(aqm*-3523014627271114752^acX)>>(uint(base.I64_extend_i32_u(56-pA))%64))
*_u32(a,uint32(C4))=uint32(aqn)
fa=afK
goto gz
gP:iO=e8
pG=iK
pH=iJ
goto ay
gQ:iM=CC
gZ:CE=e8+iM
CF=iL+CE&7<<2
CG= *_i32(a,uint32(CF))
aqd= *_i64(a,uint32(b)+80)
aqe= *_i64(a,uint32(iM+(e8+bn+8)))
aqf=int64(uint64(aqd^aqe*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-pA))%64))
*_u32(a,uint32(CF))=uint32(aqf)
CH=int32(uint32(CG)>>4)&268435440
pB=iJ+CH
CI=15
afD=int32(*_u8(a,uint32(pB)))
CJ=(afD-1)&CI
if CJ!=0{goto g0
}
CK=CI
g1:pC=CK+CJ
*_u8(a,uint32(pB))=uint8(pC)
*_u8(a,uint32(pB+pC))=uint8(CG)
CL=2
*_i32(a,uint32(iK+CH<<(uint(CL)%32)+pC<<(uint(CL)%32)))=CE
CM=iM+1
if CM!=96{iM=CM
goto gZ
}
afE= *_i32(a,uint32(b)+40)
afF= *_i32(a,uint32(b)+92)
pD=afF
pE=afE
goto gR
g0:CK=0
goto g1
gS:CS=CN
goto gT
gU:pF=CS
goto gV
gX:afH= *_i32(a,uint32(b)+4)
afI= *_i32(a,uint32(b)+36)
e9=iO
g2:CW=iL+e9&7<<2
CX= *_i32(a,uint32(CW))
aqj= *_i64(a,uint32(b)+80)
aqk= *_i64(a,uint32(e9+(afH+8)))
aql=int64(uint64(aqj^aqk*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-afI))%64))
*_u32(a,uint32(CW))=uint32(aql)
CY=int32(uint32(CX)>>4)&268435440
pI=pH+CY
CZ=15
afJ=int32(*_u8(a,uint32(pI)))
C0=(afJ-1)&CZ
if C0!=0{goto g3
}
C1=CZ
g4:pJ=C1+C0
*_u8(a,uint32(pI))=uint8(pJ)
*_u8(a,uint32(pJ+pI))=uint8(CX)
C2=2
*_i32(a,uint32(pG+CY<<(uint(C2)%32)+pJ<<(uint(C2)%32)))=e9
C3=e9+1
if uint32(C3)<uint32(G){e9=C3
goto g2
}
goto gY
g3:C1=0
goto g4
gA:Dh=G-Dg
goto gB
gC:Di=pz
goto gD
gE:Dk=Dj
goto gF
gH:Do= *_i32(a,uint32(C6+Dn<<2))
if uint32(Do)<uint32(Di){fd=fc
goto p
}
*_i32(a,uint32(iI+fc<<2))=Do
Dp=1
pL=pK-Dp
iS=fc+Dp
goto gI
gJ:Ds=0
goto gK
gL:pT=3
goto ax
az:if uint32(c-1)<=uint32(co){cp=co
pS=fe
goto aA
}
afS=int32(*_u16(a,uint32(fe)))
afT=int32(*_u16(a,uint32(co)))
if afS!=afT{cp=co
pS=fe
goto aA
}
DD=2
cp=co+DD
pS=fe+DD
aA:if uint32(cp)<uint32(c){goto g5
}
DE=cp
g6:cq=DE-d
goto aw
gN:co=d
fe=pQ
goto az
gO:iT=0
g7:Dz=iT+(pP+(bn+Du))
pR=iT+(d+Du)
if uint32(Dv)<=uint32(pR){co=pR
fe=Dz
goto az
}
DA=iT+4
DB= *_i32(a,uint32(Dz))
DC= *_i32(a,uint32(pR))
if DB==DC{iT=DA
goto g7
}
cq=int32(uint32(base.I32_ctz(DC^DB))>>3)+DA
goto aw
g5:afU=int32(*_u8(a,uint32(pS)))
afV=int32(*_u8(a,uint32(cp)))
DE=cp+base.B2i32(afU==afV)
goto g6
gh:iY=b+44
ff= *_i32(a,uint32(b)+28)
if uint32(H-ff)<385{goto g8
}
if uint32(ff)<=4294967199{goto g9
}
pY=iX
pZ=iW
ha:cr=H-32
DR=8
DS=1
DT=d+DS
DU=cr+bp
DV=DT-DU+DS
if uint32(DR)<=uint32(DV){goto hb
}
DW=DV
hc:if uint32(DU)<=uint32(DT){goto hd
}
p0=0
he:if uint32(cr+p0)<=uint32(cr){i1=cr
p1=pY
p2=pZ
goto aB
}
af3= *_i32(a,uint32(b)+36)
aqs= *_i64(a,uint32(b)+80)
i0=cr
DX=p0
hf:aqt= *_i64(a,uint32(i0+bp))
aqu=int64(uint64(aqt*-3523014627271114752^aqs)>>(uint(base.I64_extend_i32_u(56-af3))%64))
*_u32(a,uint32(iY+i0&7<<2))=uint32(aqu)
DY=1
DZ=DX-DY
if DZ!=0{i0=i0+DY
DX=DZ
goto hf
}
i1=cr
p1=pY
p2=pZ
aB:if uint32(i1)<uint32(H){goto hg
}
hh: *_i32(a,uint32(b)+28)=H
D8=iY+H&7<<2
af7= *_i32(a,uint32(D8))
aqy= *_i64(a,uint32(H+bp)+8)
aqz=int64(uint64(aqy*-3523014627271114752^acZ)>>(uint(base.I64_extend_i32_u(56-pV))%64))
*_u32(a,uint32(D8))=uint32(aqz)
fh=af7
goto gi
g8:i1=ff
p1=iX
p2=iW
goto aB
g9:iZ=DG
hi:DI=ff+iZ
DJ=iY+DI&7<<2
DK= *_i32(a,uint32(DJ))
aqp= *_i64(a,uint32(b)+80)
aqq= *_i64(a,uint32(iZ+(ff+bp+8)))
aqr=int64(uint64(aqp^aqq*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-pV))%64))
*_u32(a,uint32(DJ))=uint32(aqr)
DL=int32(uint32(DK)>>3)&536870880
pW=iW+DL
DM=31
af0=int32(*_u8(a,uint32(pW)))
DN=(af0-1)&DM
if DN!=0{goto hj
}
DO=DM
hk:pX=DO+DN
*_u8(a,uint32(pW))=uint8(pX)
*_u8(a,uint32(pX+pW))=uint8(DK)
DP=2
*_i32(a,uint32(iX+DL<<(uint(DP)%32)+pX<<(uint(DP)%32)))=DI
DQ=iZ+1
if DQ!=96{iZ=DQ
goto hi
}
af1= *_i32(a,uint32(b)+40)
af2= *_i32(a,uint32(b)+92)
pY=af2
pZ=af1
goto ha
hj:DO=0
goto hk
hb:DW=DR
goto hc
hd:p0=DW
goto he
hg:af4= *_i32(a,uint32(b)+4)
af5= *_i32(a,uint32(b)+36)
fg=i1
hl:D0=iY+fg&7<<2
D1= *_i32(a,uint32(D0))
aqv= *_i64(a,uint32(b)+80)
aqw= *_i64(a,uint32(fg+(af4+8)))
aqx=int64(uint64(aqv^aqw*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-af5))%64))
*_u32(a,uint32(D0))=uint32(aqx)
D2=int32(uint32(D1)>>3)&536870880
p3=p2+D2
D3=31
af6=int32(*_u8(a,uint32(p3)))
D4=(af6-1)&D3
if D4!=0{goto hm
}
D5=D3
hn:p4=D5+D4
*_u8(a,uint32(p3))=uint8(p4)
*_u8(a,uint32(p3+p4))=uint8(D1)
D6=2
*_i32(a,uint32(p1+D2<<(uint(D6)%32)+p4<<(uint(D6)%32)))=fg
D7=fg+1
if uint32(D7)<uint32(H){fg=D7
goto hl
}
goto hh
hm:D5=0
goto hn
gj:Em=H-El
goto gk
gl:En=pU
goto gm
gn:Ep=Eo
goto gp
gr:Er= *_i32(a,uint32(Ea+Eq<<2))
if uint32(Er)<uint32(En){fj=fi
goto o
}
*_i32(a,uint32(iV+fi<<2))=Er
Es=1
p9=p8-Es
i5=fi+Es
goto gs
gt:Ev=0
goto gu
aC:if uint32(c-1)<=uint32(ct){cu=ct
qf=fk
goto aD
}
agj=int32(*_u16(a,uint32(fk)))
agk=int32(*_u16(a,uint32(ct)))
if agj!=agk{cu=ct
qf=fk
goto aD
}
EH=2
cu=ct+EH
qf=fk+EH
aD:if uint32(cu)<uint32(c){goto ho
}
EI=cu
hp:cv=EI-d
goto au
gw:ct=d
fk=qd
goto aC
gx:i6=0
hq:ED=i6+(qc+(bp+Ex))
qe=i6+(d+Ex)
if uint32(Ez)<=uint32(qe){ct=qe
fk=ED
goto aC
}
EE=i6+4
EF= *_i32(a,uint32(ED))
EG= *_i32(a,uint32(qe))
if EF==EG{i6=EE
goto hq
}
cv=int32(uint32(base.I32_ctz(EG^EF))>>3)+EE
goto au
ho:agl=int32(*_u8(a,uint32(qf)))
agm=int32(*_u8(a,uint32(cu)))
EI=cu+base.B2i32(agl==agm)
goto hp
ed:EL=J-EK
goto ee
ef:EO=EM
goto eg
eh:jb=b+44
fl= *_i32(a,uint32(b)+28)
if uint32(J-fl)<385{goto hr
}
if uint32(fl)<=4294967199{goto hs
}
ql=i9
qm=ja
ht:cw=J-32
EZ=8
E0=1
E1=d+E0
E2=cw+bq
E3=E1-E2+E0
if uint32(EZ)<=uint32(E3){goto hu
}
E4=E3
hv:if uint32(E2)<=uint32(E1){goto hw
}
qn=0
hx:if uint32(cw+qn)<=uint32(cw){je=cw
qo=ql
qp=qm
goto aE
}
agu= *_i32(a,uint32(b)+36)
aqE= *_i64(a,uint32(b)+80)
jd=cw
E5=qn
hy:aqF= *_i64(a,uint32(jd+bq))
aqG=int64(uint64(aqF*-3523014627271114752^aqE)>>(uint(base.I64_extend_i32_u(56-agu))%64))
*_u32(a,uint32(jb+jd&7<<2))=uint32(aqG)
E6=1
E7=E5-E6
if E7!=0{jd=jd+E6
E5=E7
goto hy
}
je=cw
qo=ql
qp=qm
aE:if uint32(je)<uint32(J){goto hz
}
hA: *_i32(a,uint32(b)+28)=J
Fh=jb+J&7<<2
agy= *_i32(a,uint32(Fh))
aqK= *_i64(a,uint32(J+bq)+8)
aqL=int64(uint64(aqK*-3523014627271114752^ac1)>>(uint(base.I64_extend_i32_u(56-qi))%64))
*_u32(a,uint32(Fh))=uint32(aqL)
fn=agy
goto ei
hr:je=fl
qo=i9
qp=ja
goto aE
hs:jc=0
hB:EP=fl+jc
EQ=2
ER=jb+EP&7<<(uint(EQ)%32)
ES= *_i32(a,uint32(ER))
aqB= *_i64(a,uint32(b)+80)
aqC= *_i64(a,uint32(jc+(fl+bq+8)))
aqD=int64(uint64(aqB^aqC*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-qi))%64))
*_u32(a,uint32(ER))=uint32(aqD)
ET=int32(uint32(ES)>>(uint(EQ)%32))&1073741760
qj=i9+ET
EU=63
agr=int32(*_u8(a,uint32(qj)))
EV=(agr-1)&EU
if EV!=0{goto hC
}
EW=EU
hD:qk=EW+EV
*_u8(a,uint32(qj))=uint8(qk)
*_u8(a,uint32(qj+qk))=uint8(ES)
EX=2
*_i32(a,uint32(ja+ET<<(uint(EX)%32)+qk<<(uint(EX)%32)))=EP
EY=jc+1
if EY!=96{jc=EY
goto hB
}
ags= *_i32(a,uint32(b)+92)
agt= *_i32(a,uint32(b)+40)
ql=agt
qm=ags
goto ht
hC:EW=0
goto hD
hu:E4=EZ
goto hv
hw:qn=E4
goto hx
hz:agv= *_i32(a,uint32(b)+4)
agw= *_i32(a,uint32(b)+36)
fm=je
hE:E8=2
E9=jb+fm&7<<(uint(E8)%32)
Fa= *_i32(a,uint32(E9))
aqH= *_i64(a,uint32(b)+80)
aqI= *_i64(a,uint32(fm+(agv+8)))
aqJ=int64(uint64(aqH^aqI*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-agw))%64))
*_u32(a,uint32(E9))=uint32(aqJ)
Fb=int32(uint32(Fa)>>(uint(E8)%32))&1073741760
qq=qo+Fb
Fc=63
agx=int32(*_u8(a,uint32(qq)))
Fd=(agx-1)&Fc
if Fd!=0{goto hF
}
Fe=Fc
hG:qr=Fe+Fd
*_u8(a,uint32(qq))=uint8(qr)
*_u8(a,uint32(qq+qr))=uint8(Fa)
Ff=2
*_i32(a,uint32(qp+Fb<<(uint(Ff)%32)+qr<<(uint(Ff)%32)))=fm
Fg=fm+1
if uint32(Fg)<uint32(J){fm=Fg
goto hE
}
goto hA
hF:Fe=0
goto hG
ej:Fi=qh
goto ek
en:Fu= *_i32(a,uint32(Fr+Ft<<2))
if uint32(Fu)<uint32(Fi){fp=fo
goto k
}
*_i32(a,uint32(i8+fo<<2))=Fu
Fv=1
jh=fo+Fv
qv=qu-Fv
goto eo
ep:Fy=0
goto eq
er:qD=3
goto Z
aF:if uint32(c-1)<=uint32(cy){cz=cy
qC=fq
goto aG
}
agE=int32(*_u16(a,uint32(fq)))
agF=int32(*_u16(a,uint32(cy)))
if agE!=agF{cz=cy
qC=fq
goto aG
}
FJ=2
cz=cy+FJ
qC=fq+FJ
aG:if uint32(cz)<uint32(c){goto hH
}
FK=cz
hI:cA=FK-d
goto Y
et:cy=d
fq=qA
goto aF
eu:ji=0
hJ:FF=qz+(bq+FA)+ji
qB=ji+(d+FA)
if uint32(FB)<=uint32(qB){cy=qB
fq=FF
goto aF
}
FG=ji+4
FH= *_i32(a,uint32(FF))
FI= *_i32(a,uint32(qB))
if FH==FI{ji=FG
goto hJ
}
cA=int32(uint32(base.I32_ctz(FI^FH))>>3)+FG
goto Y
hH:agG=int32(*_u8(a,uint32(qC)))
agH=int32(*_u8(a,uint32(cz)))
FK=cz+base.B2i32(agG==agH)
goto hI
dy:GQ=0
ag5=m.G0
jx=ag5-256
m.G0=jx
bt= *_i32(a,uint32(b)+4)
L=d-bt
ag6= *_i32(a,uint32(b)+184)
qZ= *_i32(a,uint32(b)+16)
ag7= *_i32(a,uint32(b)+24)
GR= *_i32(a,uint32(b)+196)
ac6= *_i64(a,uint32(b)+80)
q0= *_i32(a,uint32(b)+36)
jy= *_i32(a,uint32(b)+40)
jz= *_i32(a,uint32(b)+92)
ag8= *_i32(a,uint32(b)+220)
if ag8==GQ{goto hK
}
*_i32(a,uint32(b)+28)=L
ara= *_i64(a,uint32(d))
fA=base.I32_wrap_i64(int64(uint64(ara*-3523014627193847808^ac6)>>(uint(base.I64_extend_i32_u(56-q0))%64)))
hL:ahh= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=ahh+fA
ra=3
Hk=int32(uint32(fA)>>(uint(ra)%32))&536870880
N=jy+Hk
rb=int32(*_u8(a,uint32(N)))
Hl=jz+Hk<<2
Hm=0
az=16843009
aQ=fA&255*az
ahi= *_i32(a,uint32(N)+28)
Hn=aQ^ahi
n= -2139062144
aR=2113665
jE=24
jF=240
ahj= *_i32(a,uint32(N)+24)
Ho=ahj^aQ
jG=28
rc=8
ahk= *_i32(a,uint32(N)+20)
Hp=ahk^aQ
ahl= *_i32(a,uint32(N)+16)
Hq=ahl^aQ
ahm= *_i32(a,uint32(N)+12)
Hr=ahm^aQ
ahn= *_i32(a,uint32(N)+8)
Hs=ahn^aQ
aho= *_i32(a,uint32(N)+4)
Ht=aho^aQ
ahp= *_i32(a,uint32(N))
Hu=ahp^aQ
Hv=(((int32(uint32((Hn|n-az|Hn)&n*aR)>>(uint(jE)%32))&jF|int32(uint32((Ho|n-az|Ho)&n*aR)>>(uint(jG)%32)))<<(uint(rc)%32)|int32(uint32((Hp|n-az|Hp)&n*aR)>>(uint(jE)%32))&jF|int32(uint32((Hq|n-az|Hq)&n*aR)>>(uint(jG)%32)))<<(uint(rc)%32)|int32(uint32((Hr|n-az|Hr)&n*aR)>>(uint(jE)%32))&jF|int32(uint32((Hs|n-az|Hs)&n*aR)>>(uint(jG)%32)))<<(uint(rc)%32)|int32(uint32((Ht|n-az|Ht)&n*aR)>>(uint(jE)%32))&jF|int32(uint32((Hu|n-az|Hu)&n*aR)>>(uint(jG)%32))
if Hv== -1{fC=Hm
goto q
}
Hw=int32(1)<<(uint(ag6)%32)
if uint32(Hw)<uint32(L-qZ){goto hM
}
Hx=qZ
hN:if ag7!=0{goto hO
}
Hy=Hx
hP:Hz=5
if uint32(Hz)<=uint32(GR){goto hQ
}
HA=GR
hR:rd=int32(1)<<(uint(HA)%32)
fB=Hm
nX=base.I64_extend_i32_u(base.I32_rotr(Hv^-1,rb))
hS:HB=(base.I32_wrap_i64(base.I64_ctz(nX))+rb)&31
if HB!=0{goto hT
}
re=rd
jH=fB
hU:ac7=(nX-1)&nX
if ac7==0{fC=jH
goto q
}
if re!=0{rd=re
fB=jH
nX=ac7
goto hS
}
fC=jH
q:HE=31
HF=(rb-1)&HE
if HF!=0{goto hV
}
HG=HE
hW:rf=HG+HF
*_u8(a,uint32(N))=uint8(rf)
*_u8(a,uint32(rf+N))=uint8(fA)
HH= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=HH+1
*_i32(a,uint32(Hl+rf<<2))=HH
if fC==0{rl=ra
goto aH
}
HI=4
HJ=3
HK=c-HJ
rg=0
cH=ra
hX:rh= *_i32(a,uint32(jx+rg<<2))
ri=bt+rh
HL=3
ahq= *_i32(a,uint32(ri+cH-HL))
ahr= *_i32(a,uint32(d+cH-HL))
if ahq!=ahr{jJ=cH
goto aI
}
if uint32(HK)<=uint32(d){goto hY
}
HM= *_i32(a,uint32(ri))
HN= *_i32(a,uint32(d))
if HM==HN{goto hZ
}
cK=int32(uint32(base.I32_ctz(HN^HM))>>3)
aJ:if uint32(cK)<=uint32(cH){jJ=cH
goto aI
}
*_i32(a,uint32(h+12))=L+HJ-rh
if d+cK==c{rl=cK
goto aH
}
jJ=cK
aI:HU=rg+1
if HU!=fC{rg=HU
cH=jJ
goto hX
}
rl=jJ
aH:m.G0=jx+256
w=rl
goto a
dx:FM=0
agI=m.G0
jk=agI-256
m.G0=jk
br= *_i32(a,uint32(b)+4)
K=d-br
agJ= *_i32(a,uint32(b)+184)
qE= *_i32(a,uint32(b)+16)
agK= *_i32(a,uint32(b)+24)
FN= *_i32(a,uint32(b)+196)
ac4= *_i64(a,uint32(b)+80)
qF= *_i32(a,uint32(b)+36)
jl= *_i32(a,uint32(b)+40)
jm= *_i32(a,uint32(b)+92)
agL= *_i32(a,uint32(b)+220)
if agL==FM{goto h0
}
*_i32(a,uint32(b)+28)=K
aqY= *_i64(a,uint32(d))
ft=base.I32_wrap_i64(int64(uint64(aqY*-3523014627193847808^ac4)>>(uint(base.I64_extend_i32_u(56-qF))%64)))
h1:agU= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=agU+ft
Gf=int32(uint32(ft)>>4)&268435440
bs=jl+Gf
jr=int32(*_u8(a,uint32(bs)))
Gg=jm+Gf<<2
Gh=0
fu=16843009
js=ft&255*fu
agV= *_i32(a,uint32(bs)+12)
Gi=js^agV
aP= -2139062144
jt=2113665
Gj=24
Gk=240
agW= *_i32(a,uint32(bs)+8)
Gl=agW^js
Gm=28
agX= *_i32(a,uint32(bs)+4)
Gn=agX^js
agY= *_i32(a,uint32(bs))
Go=agY^js
Gp=(int32(uint32((Gi|aP-fu|Gi)&aP*jt)>>(uint(Gj)%32))&Gk|int32(uint32((Gl|aP-fu|Gl)&aP*jt)>>(uint(Gm)%32)))<<8|int32(uint32((Gn|aP-fu|Gn)&aP*jt)>>(uint(Gj)%32))&Gk|int32(uint32((Go|aP-fu|Go)&aP*jt)>>(uint(Gm)%32))
if Gp==65535{fw=Gh
goto r
}
Gq=int32(1)<<(uint(agJ)%32)
if uint32(Gq)<uint32(K-qE){goto h2
}
Gr=qE
h3:if agK!=0{goto h4
}
Gs=Gr
h5:Gt=4
if uint32(Gt)<=uint32(FN){goto h6
}
Gu=FN
h7:Gv=Gp^ -1
Gw=15
qP=int32(1)<<(uint(Gu)%32)
fv=Gh
nW=base.I64_extend_i32_u(int32(int64(int32(uint32(Gv&65535)>>(uint(jr&Gw)%32)))|int64(Gv<<(uint((0-jr)&Gw)%32))))&65535
h8:Gx=(base.I32_wrap_i64(base.I64_ctz(nW))+jr)&15
if Gx!=0{goto h9
}
qQ=qP
ju=fv
ia:ac5=(nW-1)&nW
if ac5==0{fw=ju
goto r
}
if qQ!=0{qP=qQ
fv=ju
nW=ac5
goto h8
}
fw=ju
r:GA=15
GB=(jr-1)&GA
if GB!=0{goto ib
}
GC=GA
ic:qR=GC+GB
*_u8(a,uint32(bs))=uint8(qR)
*_u8(a,uint32(qR+bs))=uint8(ft)
GD= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=GD+1
*_i32(a,uint32(Gg+qR<<2))=GD
if fw==0{goto id
}
GE=4
qS=3
GF=c-qS
cC=qS
qT=0
ie:qU= *_i32(a,uint32(jk+qT<<2))
qV=br+qU
GG=3
agZ= *_i32(a,uint32(qV+cC-GG))
ag0= *_i32(a,uint32(d+cC-GG))
if agZ!=ag0{jw=cC
goto aK
}
if uint32(GF)<=uint32(d){goto ig
}
GH= *_i32(a,uint32(qV))
GI= *_i32(a,uint32(d))
if GH==GI{goto ih
}
cF=int32(uint32(base.I32_ctz(GI^GH))>>3)
aL:if uint32(cF)<=uint32(cC){jw=cC
goto aK
}
*_i32(a,uint32(h+12))=K+qS-qU
if d+cF==c{qY=cF
goto aM
}
jw=cF
aK:GP=qT+1
if GP!=fw{cC=jw
qT=GP
goto ie
}
qY=jw
aM:m.G0=jk+256
w=qY
goto a
h0:jn=b+44
fr= *_i32(a,uint32(b)+28)
if uint32(K-fr)<385{goto ii
}
if uint32(fr)<=4294967199{goto ij
}
qI=jm
qJ=jl
ik:cB=K-32
FX=8
FY=1
FZ=d+FY
F0=cB+br
F1=FZ-F0+FY
if uint32(FX)<=uint32(F1){goto il
}
F2=F1
im:if uint32(F0)<=uint32(FZ){goto in
}
qK=0
io:if uint32(cB+qK)<=uint32(cB){jq=cB
qL=qI
qM=qJ
goto aN
}
agP= *_i32(a,uint32(b)+36)
aqQ= *_i64(a,uint32(b)+80)
jp=cB
F3=qK
ip:aqR= *_i64(a,uint32(jp+br))
aqS=int64(uint64(aqR*-3523014627193847808^aqQ)>>(uint(base.I64_extend_i32_u(56-agP))%64))
*_u32(a,uint32(jn+jp&7<<2))=uint32(aqS)
F4=1
F5=F3-F4
if F5!=0{jp=jp+F4
F3=F5
goto ip
}
jq=cB
qL=qI
qM=qJ
aN:if uint32(jq)<uint32(K){goto iq
}
ir: *_i32(a,uint32(b)+28)=K
Ge=jn+K&7<<2
agT= *_i32(a,uint32(Ge))
aqW= *_i64(a,uint32(K+br)+8)
aqX=int64(uint64(aqW*-3523014627193847808^ac4)>>(uint(base.I64_extend_i32_u(56-qF))%64))
*_u32(a,uint32(Ge))=uint32(aqX)
ft=agT
goto h1
ii:jq=fr
qL=jm
qM=jl
goto aN
ij:jo=FM
is:FO=fr+jo
FP=jn+FO&7<<2
FQ= *_i32(a,uint32(FP))
aqN= *_i64(a,uint32(b)+80)
aqO= *_i64(a,uint32(jo+(fr+br+8)))
aqP=int64(uint64(aqN^aqO*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-qF))%64))
*_u32(a,uint32(FP))=uint32(aqP)
FR=int32(uint32(FQ)>>4)&268435440
qG=jl+FR
FS=15
agM=int32(*_u8(a,uint32(qG)))
FT=(agM-1)&FS
if FT!=0{goto it
}
FU=FS
iu:qH=FU+FT
*_u8(a,uint32(qG))=uint8(qH)
*_u8(a,uint32(qG+qH))=uint8(FQ)
FV=2
*_i32(a,uint32(jm+FR<<(uint(FV)%32)+qH<<(uint(FV)%32)))=FO
FW=jo+1
if FW!=96{jo=FW
goto is
}
agN= *_i32(a,uint32(b)+40)
agO= *_i32(a,uint32(b)+92)
qI=agO
qJ=agN
goto ik
it:FU=0
goto iu
il:F2=FX
goto im
in:qK=F2
goto io
iq:agQ= *_i32(a,uint32(b)+4)
agR= *_i32(a,uint32(b)+36)
fs=jq
iv:F6=jn+fs&7<<2
F7= *_i32(a,uint32(F6))
aqT= *_i64(a,uint32(b)+80)
aqU= *_i64(a,uint32(fs+(agQ+8)))
aqV=int64(uint64(aqT^aqU*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-agR))%64))
*_u32(a,uint32(F6))=uint32(aqV)
F8=int32(uint32(F7)>>4)&268435440
qN=qM+F8
F9=15
agS=int32(*_u8(a,uint32(qN)))
Ga=(agS-1)&F9
if Ga!=0{goto iw
}
Gb=F9
ix:qO=Gb+Ga
*_u8(a,uint32(qN))=uint8(qO)
*_u8(a,uint32(qO+qN))=uint8(F7)
Gc=2
*_i32(a,uint32(qL+F8<<(uint(Gc)%32)+qO<<(uint(Gc)%32)))=fs
Gd=fs+1
if uint32(Gd)<uint32(K){fs=Gd
goto iv
}
goto ir
iw:Gb=0
goto ix
h2:Gr=K-Gq
goto h3
h4:Gs=qE
goto h5
h6:Gu=Gt
goto h7
h9:Gy= *_i32(a,uint32(Gg+Gx<<2))
if uint32(Gy)<uint32(Gs){fw=fv
goto r
}
*_i32(a,uint32(jk+fv<<2))=Gy
Gz=1
qQ=qP-Gz
ju=fv+Gz
goto ia
ib:GC=0
goto ic
id:qY=3
goto aM
aO:if uint32(c-1)<=uint32(cD){cE=cD
qX=fx
goto aP
}
ag1=int32(*_u16(a,uint32(fx)))
ag2=int32(*_u16(a,uint32(cD)))
if ag1!=ag2{cE=cD
qX=fx
goto aP
}
GN=2
cE=cD+GN
qX=fx+GN
aP:if uint32(cE)<uint32(c){goto iy
}
GO=cE
iz:cF=GO-d
goto aL
ig:cD=d
fx=qV
goto aO
ih:jv=0
iA:GJ=jv+(qU+(br+GE))
qW=jv+(d+GE)
if uint32(GF)<=uint32(qW){cD=qW
fx=GJ
goto aO
}
GK=jv+4
GL= *_i32(a,uint32(GJ))
GM= *_i32(a,uint32(qW))
if GL==GM{jv=GK
goto iA
}
cF=int32(uint32(base.I32_ctz(GM^GL))>>3)+GK
goto aL
iy:ag3=int32(*_u8(a,uint32(qX)))
ag4=int32(*_u8(a,uint32(cE)))
GO=cE+base.B2i32(ag3==ag4)
goto iz
hK:jA=b+44
fy= *_i32(a,uint32(b)+28)
if uint32(L-fy)<385{goto iB
}
if uint32(fy)<=4294967199{goto iC
}
q3=jz
q4=jy
iD:cG=L-32
G2=8
G3=1
G4=d+G3
G5=cG+bt
G6=G4-G5+G3
if uint32(G2)<=uint32(G6){goto iE
}
G7=G6
iF:if uint32(G5)<=uint32(G4){goto iG
}
q5=0
iH:if uint32(cG+q5)<=uint32(cG){jD=cG
q6=q3
q7=q4
goto aQ
}
ahc= *_i32(a,uint32(b)+36)
aq2= *_i64(a,uint32(b)+80)
jC=cG
G8=q5
iI:aq3= *_i64(a,uint32(jC+bt))
aq4=int64(uint64(aq3*-3523014627193847808^aq2)>>(uint(base.I64_extend_i32_u(56-ahc))%64))
*_u32(a,uint32(jA+jC&7<<2))=uint32(aq4)
G9=1
Ha=G8-G9
if Ha!=0{jC=jC+G9
G8=Ha
goto iI
}
jD=cG
q6=q3
q7=q4
aQ:if uint32(jD)<uint32(L){goto iJ
}
iK: *_i32(a,uint32(b)+28)=L
Hj=jA+L&7<<2
ahg= *_i32(a,uint32(Hj))
aq8= *_i64(a,uint32(L+bt)+8)
aq9=int64(uint64(aq8*-3523014627193847808^ac6)>>(uint(base.I64_extend_i32_u(56-q0))%64))
*_u32(a,uint32(Hj))=uint32(aq9)
fA=ahg
goto hL
iB:jD=fy
q6=jz
q7=jy
goto aQ
iC:jB=GQ
iL:GS=fy+jB
GT=jA+GS&7<<2
GU= *_i32(a,uint32(GT))
aqZ= *_i64(a,uint32(b)+80)
aq0= *_i64(a,uint32(jB+(fy+bt+8)))
aq1=int64(uint64(aqZ^aq0*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-q0))%64))
*_u32(a,uint32(GT))=uint32(aq1)
GV=int32(uint32(GU)>>3)&536870880
q1=jy+GV
GW=31
ag9=int32(*_u8(a,uint32(q1)))
GX=(ag9-1)&GW
if GX!=0{goto iM
}
GY=GW
iN:q2=GY+GX
*_u8(a,uint32(q1))=uint8(q2)
*_u8(a,uint32(q2+q1))=uint8(GU)
GZ=2
*_i32(a,uint32(jz+GV<<(uint(GZ)%32)+q2<<(uint(GZ)%32)))=GS
G1=jB+1
if G1!=96{jB=G1
goto iL
}
aha= *_i32(a,uint32(b)+40)
ahb= *_i32(a,uint32(b)+92)
q3=ahb
q4=aha
goto iD
iM:GY=0
goto iN
iE:G7=G2
goto iF
iG:q5=G7
goto iH
iJ:ahd= *_i32(a,uint32(b)+4)
ahe= *_i32(a,uint32(b)+36)
fz=jD
iO:Hb=jA+fz&7<<2
Hc= *_i32(a,uint32(Hb))
aq5= *_i64(a,uint32(b)+80)
aq6= *_i64(a,uint32(fz+(ahd+8)))
aq7=int64(uint64(aq5^aq6*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-ahe))%64))
*_u32(a,uint32(Hb))=uint32(aq7)
Hd=int32(uint32(Hc)>>3)&536870880
q8=q7+Hd
He=31
ahf=int32(*_u8(a,uint32(q8)))
Hf=(ahf-1)&He
if Hf!=0{goto iP
}
Hg=He
iQ:q9=Hg+Hf
*_u8(a,uint32(q8))=uint8(q9)
*_u8(a,uint32(q8+q9))=uint8(Hc)
Hh=2
*_i32(a,uint32(q6+Hd<<(uint(Hh)%32)+q9<<(uint(Hh)%32)))=fz
Hi=fz+1
if uint32(Hi)<uint32(L){fz=Hi
goto iO
}
goto iK
iP:Hg=0
goto iQ
hM:Hx=L-Hw
goto hN
hO:Hy=qZ
goto hP
hQ:HA=Hz
goto hR
hT:HC= *_i32(a,uint32(Hl+HB<<2))
if uint32(HC)<uint32(Hy){fC=fB
goto q
}
*_i32(a,uint32(jx+fB<<2))=HC
HD=1
re=rd-HD
jH=fB+HD
goto hU
hV:HG=0
goto hW
aR:if uint32(c-1)<=uint32(cI){cJ=cI
rk=fD
goto aS
}
ahs=int32(*_u16(a,uint32(fD)))
aht=int32(*_u16(a,uint32(cI)))
if ahs!=aht{cJ=cI
rk=fD
goto aS
}
HS=2
cJ=cI+HS
rk=fD+HS
aS:if uint32(cJ)<uint32(c){goto iR
}
HT=cJ
iS:cK=HT-d
goto aJ
hY:cI=d
fD=ri
goto aR
hZ:jI=0
iT:HO=jI+(rh+(bt+HI))
rj=jI+(d+HI)
if uint32(HK)<=uint32(rj){cI=rj
fD=HO
goto aR
}
HP=jI+4
HQ= *_i32(a,uint32(HO))
HR= *_i32(a,uint32(rj))
if HQ==HR{jI=HP
goto iT
}
cK=int32(uint32(base.I32_ctz(HR^HQ))>>3)+HP
goto aJ
iR:ahu=int32(*_u8(a,uint32(rk)))
ahv=int32(*_u8(a,uint32(cJ)))
HT=cJ+base.B2i32(ahu==ahv)
goto iS
dz:HW=O-HV
goto dA
dB:HZ=HX
goto dC
dD:jN=b+44
fE= *_i32(a,uint32(b)+28)
if uint32(O-fE)<385{goto iU
}
if uint32(fE)<=4294967199{goto iV
}
rq=jL
rr=jM
iW:cL=O-32
Ia=8
Ib=1
Ic=d+Ib
Id=cL+bu
Ie=Ic-Id+Ib
if uint32(Ia)<=uint32(Ie){goto iX
}
If=Ie
iY:if uint32(Id)<=uint32(Ic){goto iZ
}
rs=0
i0:if uint32(cL+rs)<=uint32(cL){jQ=cL
rt=rq
ru=rr
goto aT
}
ahD= *_i32(a,uint32(b)+36)
are= *_i64(a,uint32(b)+80)
jP=cL
Ig=rs
i1:arf= *_i64(a,uint32(jP+bu))
arg=int64(uint64(arf*-3523014627193847808^are)>>(uint(base.I64_extend_i32_u(56-ahD))%64))
*_u32(a,uint32(jN+jP&7<<2))=uint32(arg)
Ih=1
Ii=Ig-Ih
if Ii!=0{jP=jP+Ih
Ig=Ii
goto i1
}
jQ=cL
rt=rq
ru=rr
aT:if uint32(jQ)<uint32(O){goto i2
}
i3: *_i32(a,uint32(b)+28)=O
Is=jN+O&7<<2
ahH= *_i32(a,uint32(Is))
ark= *_i64(a,uint32(O+bu)+8)
arl=int64(uint64(ark*-3523014627193847808^ac8)>>(uint(base.I64_extend_i32_u(56-rn))%64))
*_u32(a,uint32(Is))=uint32(arl)
fG=ahH
goto dE
iU:jQ=fE
rt=jL
ru=jM
goto aT
iV:jO=0
i4:H0=fE+jO
H1=2
H2=jN+H0&7<<(uint(H1)%32)
H3= *_i32(a,uint32(H2))
arb= *_i64(a,uint32(b)+80)
arc= *_i64(a,uint32(jO+(fE+bu+8)))
ard=int64(uint64(arb^arc*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-rn))%64))
*_u32(a,uint32(H2))=uint32(ard)
H4=int32(uint32(H3)>>(uint(H1)%32))&1073741760
ro=jL+H4
H5=63
ahA=int32(*_u8(a,uint32(ro)))
H6=(ahA-1)&H5
if H6!=0{goto i5
}
H7=H5
i6:rp=H7+H6
*_u8(a,uint32(ro))=uint8(rp)
*_u8(a,uint32(ro+rp))=uint8(H3)
H8=2
*_i32(a,uint32(jM+H4<<(uint(H8)%32)+rp<<(uint(H8)%32)))=H0
H9=jO+1
if H9!=96{jO=H9
goto i4
}
ahB= *_i32(a,uint32(b)+92)
ahC= *_i32(a,uint32(b)+40)
rq=ahC
rr=ahB
goto iW
i5:H7=0
goto i6
iX:If=Ia
goto iY
iZ:rs=If
goto i0
i2:ahE= *_i32(a,uint32(b)+4)
ahF= *_i32(a,uint32(b)+36)
fF=jQ
i7:Ij=2
Ik=jN+fF&7<<(uint(Ij)%32)
Il= *_i32(a,uint32(Ik))
arh= *_i64(a,uint32(b)+80)
ari= *_i64(a,uint32(fF+(ahE+8)))
arj=int64(uint64(arh^ari*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-ahF))%64))
*_u32(a,uint32(Ik))=uint32(arj)
Im=int32(uint32(Il)>>(uint(Ij)%32))&1073741760
rv=rt+Im
In=63
ahG=int32(*_u8(a,uint32(rv)))
Io=(ahG-1)&In
if Io!=0{goto i8
}
Ip=In
i9:rw=Ip+Io
*_u8(a,uint32(rv))=uint8(rw)
*_u8(a,uint32(rv+rw))=uint8(Il)
Iq=2
*_i32(a,uint32(ru+Im<<(uint(Iq)%32)+rw<<(uint(Iq)%32)))=fF
Ir=fF+1
if uint32(Ir)<uint32(O){fF=Ir
goto i7
}
goto i3
i8:Ip=0
goto i9
dF:It=rm
goto dG
dJ:IF= *_i32(a,uint32(IC+IE<<2))
if uint32(IF)<uint32(It){fI=fH
goto i
}
*_i32(a,uint32(jK+fH<<2))=IF
IG=1
jT=fH+IG
rA=rz-IG
goto dK
dL:IJ=0
goto dM
dN:rI=3
goto S
aU:if uint32(c-1)<=uint32(cN){cO=cN
rH=fJ
goto aV
}
ahN=int32(*_u16(a,uint32(fJ)))
ahO=int32(*_u16(a,uint32(cN)))
if ahN!=ahO{cO=cN
rH=fJ
goto aV
}
IU=2
cO=cN+IU
rH=fJ+IU
aV:if uint32(cO)<uint32(c){goto ja
}
IV=cO
jb:cP=IV-d
goto R
dP:cN=d
fJ=rF
goto aU
dQ:jU=0
jc:IQ=rE+(bu+IL)+jU
rG=jU+(d+IL)
if uint32(IM)<=uint32(rG){cN=rG
fJ=IQ
goto aU
}
IR=jU+4
IS= *_i32(a,uint32(IQ))
IT= *_i32(a,uint32(rG))
if IS==IT{jU=IR
goto jc
}
cP=int32(uint32(base.I32_ctz(IT^IS))>>3)+IR
goto R
ja:ahP=int32(*_u8(a,uint32(rH)))
ahQ=int32(*_u8(a,uint32(cO)))
IV=cO+base.B2i32(ahP==ahQ)
goto jb
dR:jW=w
goto dS
dT:if uint32(bi)<uint32(w){goto jd
}
rJ=zg
je:ahS= *_i32(a,uint32(h)+12)
if uint32(bi)<uint32(w){goto jf
}
rK=1
jg:if uint32(z)<=uint32(d){aG=rK
ar=rJ
bc=jW
goto g
}
g=d
bv=rK
cQ=rJ
bw=jW
jh:e=g+1
if bv==0{goto ji
}
if au==0{x=bv
P=cQ
y=bw
goto d
}
ahT= *_i32(a,uint32(e))
ahU= *_i32(a,uint32(e+aw))
if ahT!=ahU{x=bv
P=cQ
y=bw
goto d
}
fK=g+5
IX=fK+aw
if uint32(v)<=uint32(fK){goto jj
}
IY= *_i32(a,uint32(IX))
IZ= *_i32(a,uint32(fK))
if IY==IZ{goto jk
}
rN=int32(uint32(base.I32_ctz(IZ^IY))>>3)|4
jl:if rN*3<=base.I32_clz(bv)+bw*3-30{x=bv
P=cQ
y=bw
goto d
}
x=1
P=e
y=rN
d: *_i32(a,uint32(h)+8)=999999999
switch av{case 0:goto jm
case 1:goto jn
default:}
switch u-4{case 0:goto jo
case 1:goto jp
default:}
alt=m.G0
lB=alt-256
m.G0=lB
bI= *_i32(a,uint32(b)+4)
ab=e-bI
alu= *_i32(a,uint32(b)+184)
Ro=int32(1)<<(uint(alu)%32)
uG= *_i32(a,uint32(b)+16)
if uint32(Ro)<uint32(ab-uG){goto jq
}
Rp=uG
jr:alv= *_i32(a,uint32(b)+24)
Rq=6
Rr= *_i32(a,uint32(b)+196)
if uint32(Rq)<=uint32(Rr){goto js
}
Rs=Rr
jt:adt= *_i64(a,uint32(b)+80)
uH= *_i32(a,uint32(b)+36)
lC= *_i32(a,uint32(b)+40)
lD= *_i32(a,uint32(b)+92)
alw= *_i32(a,uint32(b)+220)
if alw==0{goto ju
}
*_i32(a,uint32(b)+28)=ab
asw= *_i64(a,uint32(e))
gE=base.I32_wrap_i64(int64(uint64(asw*-3523014627193847808^adt)>>(uint(base.I64_extend_i32_u(56-uH))%64)))
jv:if alv!=0{goto jw
}
RV=Rp
jx:alF= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=alF+gE
RW=gE&255*16843009
RX=int32(uint32(gE)>>2)&1073741760
lI=lC+RX
uR=int32(*_u8(a,uint32(lI)))
uS=72
adu=0
jy:RY=uS+lI
alG= *_i32(a,uint32(RY-12))
RZ=alG^RW
lJ= -2139062144
R0=16843009
R1=2113665
alH= *_i32(a,uint32(RY-16))
R2=alH^RW
yQ=base.I64_extend_i32_u(int32(uint32((RZ|lJ-R0|RZ)&lJ*R1)>>24)&240)|adu<<8|base.I64_extend_i32_u(int32(uint32((R2|lJ-R0|R2)&lJ*R1)>>28))
R3=uS-8
if 11<R3{uS=R3
adu=yQ
goto jy
}
R4=lD+RX<<2
R5=0
if yQ== -1{gG=R5
goto s
}
gF=R5
n7=base.I64_rotr(yQ^-1,base.I64_extend_i32_u(uR))
uT=int32(1)<<(uint(Rs)%32)
jz:R6=(base.I32_wrap_i64(base.I64_ctz(n7))+uR)&63
if R6!=0{goto jA
}
lK=gF
uU=uT
jB:adv=(n7-1)&n7
if adv==0{gG=lK
goto s
}
if uU!=0{gF=lK
n7=adv
uT=uU
goto jz
}
gG=lK
s:R9=63
Sa=(uR-1)&R9
if Sa!=0{goto jC
}
Sb=R9
jD:uV=Sb+Sa
*_u8(a,uint32(lI))=uint8(uV)
*_u8(a,uint32(uV+lI))=uint8(gE)
Sc= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Sc+1
*_i32(a,uint32(R4+uV<<2))=Sc
if gG==0{goto jE
}
uW=3
Sd=c-uW
uX=0
dz=uW
jF:uY= *_i32(a,uint32(lB+uX<<2))
uZ=bI+uY
Se=3
alI= *_i32(a,uint32(uZ+dz-Se))
alJ= *_i32(a,uint32(e+dz-Se))
if alI!=alJ{lM=dz
goto aW
}
if uint32(Sd)<=uint32(e){goto jG
}
Sf= *_i32(a,uint32(uZ))
Sg= *_i32(a,uint32(e))
if Sf==Sg{goto jH
}
dC=int32(uint32(base.I32_ctz(Sf^Sg))>>3)
aX:if uint32(dC)<=uint32(dz){lM=dz
goto aW
}
*_i32(a,uint32(h+8))=ab+uW-uY
if e+dC==c{u2=dC
goto aY
}
lM=dC
aW:Sn=uX+1
if Sn!=gG{uX=Sn
dz=lM
goto jF
}
u2=lM
aY:m.G0=lB+256
ac=u2
b:if uint32(ac)<4{goto aZ
}
So= *_i32(a,uint32(h)+8)
Sp=2
if base.I32_clz(So)+ac<<(uint(Sp)%32)-31<=base.I32_clz(x)+y<<(uint(Sp)%32)-27{goto aZ
}
yl=So
ym=ac
hF=e
jI:if uint32(hF)<uint32(z){g=hF
bv=yl
cQ=hF
bw=ym
goto jh
}
aG=yl
ar=hF
bc=ym
g:if uint32(aG)<4{goto jJ
}
if uint32(ar)<=uint32(j){goto jK
}
if uint32(ar-aG+3)<=uint32(aI){goto jL
}
nI=ar
yn=bc
jM:hG=nI-1
apK=int32(*_u8(a,uint32(hG)))
abN=2-aG+nI
apL=int32(*_u8(a,uint32(abN)))
if apK!=apL{goto jN
}
yo=yn+1
if uint32(hG)<=uint32(j){hH=hG
hI=yo
goto h
}
if uint32(aI)<uint32(abN){nI=hG
yn=yo
goto jM
}
hH=hG
hI=yo
h:bd=hH
nJ=au
yp=hI
yq=aG-3
jO:bW=bd-j
bX= *_i32(a,uint32(i)+12)
if uint32(bd)<=uint32(B){goto jP
}
if uint32(j)<=uint32(B){goto jQ
}
er=j
yr=bX
jR:if uint32(bd)<=uint32(er){goto t
}
abY=(bd-er)&7
if abY==0{goto jS
}
ys=yr
yt=er
abZ=abY
jT:apM=int32(*_u8(a,uint32(yt)))
*_u8(a,uint32(ys))=uint8(apM)
yu=1
ab0=ys+yu
ab1=yt+yu
ab2=abZ-yu
if ab2!=0{ys=ab0
yt=ab1
abZ=ab2
goto jT
}
ab3=ab0
ab4=ab1
jU:if 4294967288<uint32(er-bd){goto t
}
as=ab3
at=ab4
jV:apN=int32(*_u8(a,uint32(at)))
*_u8(a,uint32(as))=uint8(apN)
ab5=1
apO=int32(*_u8(a,uint32(at+ab5)))
*_u8(a,uint32(as+ab5))=uint8(apO)
ab6=2
apP=int32(*_u8(a,uint32(at+ab6)))
*_u8(a,uint32(as+ab6))=uint8(apP)
ab7=3
apQ=int32(*_u8(a,uint32(at+ab7)))
*_u8(a,uint32(as+ab7))=uint8(apQ)
ab8=4
apR=int32(*_u8(a,uint32(at+ab8)))
*_u8(a,uint32(as+ab8))=uint8(apR)
ab9=5
apS=int32(*_u8(a,uint32(at+ab9)))
*_u8(a,uint32(as+ab9))=uint8(apS)
aca=6
apT=int32(*_u8(a,uint32(at+aca)))
*_u8(a,uint32(as+aca))=uint8(apT)
acb=7
apU=int32(*_u8(a,uint32(at+acb)))
*_u8(a,uint32(as+acb))=uint8(apU)
acc=8
acd=at+acc
if acd!=bd{as=as+acc
at=acd
goto jV
}
t:apV= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+12)=apV+bW
yv= *_i32(a,uint32(i)+4)
if uint32(bW)<65536{bY=yv
goto j
}
*_i32(a,uint32(i)+36)=1
apW= *_i32(a,uint32(i))
*_i32(a,uint32(i)+40)=(yv-apW)>>3
bY=yv
goto j
jd:rJ=d
goto je
jf:rK=ahS
goto jg
ji:x=0
P=cQ
y=bw
goto d
u:I5=rM-fK
if 4294967291<uint32(I5){x=bv
P=cQ
y=bw
goto d
}
rN=I5+4
goto jl
a0:if uint32(aq)<=uint32(cS){rL=fL
cT=cS
goto a1
}
ahV=int32(*_u16(a,uint32(fL)))
ahW=int32(*_u16(a,uint32(cS)))
if ahV!=ahW{rL=fL
cT=cS
goto a1
}
I4=2
rL=fL+I4
cT=cS+I4
a1:if uint32(c)<=uint32(cT){rM=cT
goto u
}
ahX=int32(*_u8(a,uint32(rL)))
ahY=int32(*_u8(a,uint32(cT)))
rM=cT+base.B2i32(ahX==ahY)
goto u
jj:fL=IX
cS=fK
goto a0
jk:cR=g+9
jW:I0=cR+aw
if uint32(v)<=uint32(cR){fL=I0
cS=cR
goto a0
}
I1= *_i32(a,uint32(cR))
I2=cR+4
I3= *_i32(a,uint32(I0))
if I1==I3{cR=I2
goto jW
}
rM=I2+int32(uint32(base.I32_ctz(I3^I1))>>3)-4
goto u
aZ:if uint32(z)<=uint32(e){aG=x
ar=P
bc=y
goto g
}
f=g+2
if x==0{goto jX
}
if au==0{a1=x
bJ=P
a2=y
goto e
}
alO= *_i32(a,uint32(f))
alP= *_i32(a,uint32(f+aw))
if alO!=alP{a1=x
bJ=P
a2=y
goto e
}
gI=g+6
Sq=gI+aw
if uint32(v)<=uint32(gI){goto jY
}
Sr= *_i32(a,uint32(Sq))
Ss= *_i32(a,uint32(gI))
if Sr==Ss{goto jZ
}
u5=int32(uint32(base.I32_ctz(Ss^Sr))>>3)|4
j0:if u5<<2<=base.I32_clz(x)+y<<2-30{a1=x
bJ=P
a2=y
goto e
}
a1=1
bJ=f
a2=u5
e: *_i32(a,uint32(h)+4)=999999999
switch av{case 0:goto j1
case 1:goto j2
default:}
switch u-4{case 0:goto j3
case 1:goto j4
default:}
app=m.G0
nw=app-256
m.G0=nw
bV= *_i32(a,uint32(b)+4)
ao=f-bV
apq= *_i32(a,uint32(b)+184)
aaL=int32(1)<<(uint(apq)%32)
xY= *_i32(a,uint32(b)+16)
if uint32(aaL)<uint32(ao-xY){goto j5
}
aaM=xY
j6:apr= *_i32(a,uint32(b)+24)
aaN=6
aaO= *_i32(a,uint32(b)+196)
if uint32(aaN)<=uint32(aaO){goto j7
}
aaP=aaO
j8:adO= *_i64(a,uint32(b)+80)
xZ= *_i32(a,uint32(b)+36)
nx= *_i32(a,uint32(b)+40)
ny= *_i32(a,uint32(b)+92)
aps= *_i32(a,uint32(b)+220)
if aps==0{goto j9
}
*_i32(a,uint32(b)+28)=ao
atG= *_i64(a,uint32(f))
hB=base.I32_wrap_i64(int64(uint64(atG*-3523014627193847808^adO)>>(uint(base.I64_extend_i32_u(56-xZ))%64)))
ka:if apr!=0{goto kb
}
abi=aaM
kc:apB= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=apB+hB
abj=hB&255*16843009
abk=int32(uint32(hB)>>2)&1073741760
nD=nx+abk
x9=int32(*_u8(a,uint32(nD)))
ya=72
adP=0
kd:abl=ya+nD
apC= *_i32(a,uint32(abl-12))
abm=apC^abj
nE= -2139062144
abn=16843009
abo=2113665
apD= *_i32(a,uint32(abl-16))
abp=apD^abj
yT=base.I64_extend_i32_u(int32(uint32((abm|nE-abn|abm)&nE*abo)>>24)&240)|adP<<8|base.I64_extend_i32_u(int32(uint32((abp|nE-abn|abp)&nE*abo)>>28))
abq=ya-8
if 11<abq{ya=abq
adP=yT
goto kd
}
abr=ny+abk<<2
abs=0
if yT== -1{hD=abs
goto v
}
hC=abs
og=base.I64_rotr(yT^-1,base.I64_extend_i32_u(x9))
yb=int32(1)<<(uint(aaP)%32)
ke:abt=(base.I32_wrap_i64(base.I64_ctz(og))+x9)&63
if abt!=0{goto kf
}
nF=hC
yc=yb
kg:adQ=(og-1)&og
if adQ==0{hD=nF
goto v
}
if yc!=0{hC=nF
og=adQ
yb=yc
goto ke
}
hD=nF
v:abw=63
abx=(x9-1)&abw
if abx!=0{goto kh
}
aby=abw
ki:yd=aby+abx
*_u8(a,uint32(nD))=uint8(yd)
*_u8(a,uint32(yd+nD))=uint8(hB)
abz= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=abz+1
*_i32(a,uint32(abr+yd<<2))=abz
if hD==0{goto kj
}
ye=3
abA=c-ye
yf=0
el=ye
kk:yg= *_i32(a,uint32(nw+yf<<2))
yh=bV+yg
abB=3
apE= *_i32(a,uint32(yh+el-abB))
apF= *_i32(a,uint32(f+el-abB))
if apE!=apF{nH=el
goto a2
}
if uint32(abA)<=uint32(f){goto kl
}
abC= *_i32(a,uint32(yh))
abD= *_i32(a,uint32(f))
if abC==abD{goto km
}
eo=int32(uint32(base.I32_ctz(abC^abD))>>3)
a3:if uint32(eo)<=uint32(el){nH=el
goto a2
}
*_i32(a,uint32(h+4))=ao+ye-yg
if f+eo==c{yk=eo
goto a4
}
nH=eo
a2:abK=yf+1
if abK!=hD{yf=abK
el=nH
goto kk
}
yk=nH
a4:m.G0=nw+256
ap=yk
c:if uint32(ap)<4{aG=a1
ar=bJ
bc=a2
goto g
}
abL= *_i32(a,uint32(h)+4)
abM=2
if base.I32_clz(abL)+ap<<(uint(abM)%32)-31<=base.I32_clz(a1)+a2<<(uint(abM)%32)-24{aG=a1
ar=bJ
bc=a2
goto g
}
yl=abL
ym=ap
hF=f
goto jI
jn:switch u-4{case 0:goto kn
case 1:goto ko
default:}
akk=m.G0
kZ=akk-256
m.G0=kZ
bE= *_i32(a,uint32(b)+4)
X=e-bE
akl= *_i32(a,uint32(b)+184)
Ok=int32(1)<<(uint(akl)%32)
tB= *_i32(a,uint32(b)+16)
if uint32(Ok)<uint32(X-tB){goto kp
}
Ol=tB
kq:akm= *_i32(a,uint32(b)+24)
Om=6
On= *_i32(a,uint32(b)+196)
if uint32(Om)<=uint32(On){goto kr
}
Oo=On
ks:adm= *_i64(a,uint32(b)+80)
tC= *_i32(a,uint32(b)+36)
k0= *_i32(a,uint32(b)+40)
k1= *_i32(a,uint32(b)+92)
akn= *_i32(a,uint32(b)+220)
if akn==0{goto kt
}
*_i32(a,uint32(b)+28)=X
arW= *_i64(a,uint32(e))
gk=base.I32_wrap_i64(int64(uint64(arW*-3523014627271114752^adm)>>(uint(base.I64_extend_i32_u(56-tC))%64)))
ku:if akm!=0{goto kv
}
OR=Ol
kw:akw= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=akw+gk
OS=gk&255*16843009
OT=int32(uint32(gk)>>2)&1073741760
k6=k0+OT
tM=int32(*_u8(a,uint32(k6)))
tN=72
adn=0
kx:OU=tN+k6
akx= *_i32(a,uint32(OU-12))
OV=akx^OS
k7= -2139062144
OW=16843009
OX=2113665
aky= *_i32(a,uint32(OU-16))
OY=aky^OS
yP=base.I64_extend_i32_u(int32(uint32((OV|k7-OW|OV)&k7*OX)>>24)&240)|adn<<8|base.I64_extend_i32_u(int32(uint32((OY|k7-OW|OY)&k7*OX)>>28))
OZ=tN-8
if 11<OZ{tN=OZ
adn=yP
goto kx
}
O0=k1+OT<<2
O1=0
if yP== -1{gm=O1
goto w
}
gl=O1
n4=base.I64_rotr(yP^-1,base.I64_extend_i32_u(tM))
tO=int32(1)<<(uint(Oo)%32)
ky:O2=(base.I32_wrap_i64(base.I64_ctz(n4))+tM)&63
if O2!=0{goto kz
}
k8=gl
tP=tO
kA:ado=(n4-1)&n4
if ado==0{gm=k8
goto w
}
if tP!=0{gl=k8
n4=ado
tO=tP
goto ky
}
gm=k8
w:O5=63
O6=(tM-1)&O5
if O6!=0{goto kB
}
O7=O5
kC:tQ=O7+O6
*_u8(a,uint32(k6))=uint8(tQ)
*_u8(a,uint32(tQ+k6))=uint8(gk)
O8= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=O8+1
*_i32(a,uint32(O0+tQ<<2))=O8
if gm==0{goto kD
}
tR=3
O9=c-tR
tS=0
dk=tR
kE:tT= *_i32(a,uint32(kZ+tS<<2))
tU=bE+tT
Pa=3
akz= *_i32(a,uint32(tU+dk-Pa))
akA= *_i32(a,uint32(e+dk-Pa))
if akz!=akA{la=dk
goto a5
}
if uint32(O9)<=uint32(e){goto kF
}
Pb= *_i32(a,uint32(tU))
Pc= *_i32(a,uint32(e))
if Pb==Pc{goto kG
}
dn=int32(uint32(base.I32_ctz(Pb^Pc))>>3)
a6:if uint32(dn)<=uint32(dk){la=dk
goto a5
}
*_i32(a,uint32(h+8))=X+tR-tT
if e+dn==c{tX=dn
goto a7
}
la=dn
a5:Pj=tS+1
if Pj!=gm{tS=Pj
dk=la
goto kE
}
tX=la
a7:m.G0=kZ+256
ac=tX
goto b
jm:switch u-4{case 0:goto kH
case 1:goto kI
default:}
ai3=m.G0
kn=ai3-256
m.G0=kn
bA= *_i32(a,uint32(b)+4)
T=e-bA
ai4= *_i32(a,uint32(b)+184)
La=int32(1)<<(uint(ai4)%32)
sw= *_i32(a,uint32(b)+16)
if uint32(La)<uint32(T-sw){goto kJ
}
Lb=sw
kK:ai5= *_i32(a,uint32(b)+24)
Lc=6
Ld= *_i32(a,uint32(b)+196)
if uint32(Lc)<=uint32(Ld){goto kL
}
Le=Ld
kM:adf= *_i64(a,uint32(b)+80)
sx= *_i32(a,uint32(b)+36)
ko= *_i32(a,uint32(b)+40)
kp= *_i32(a,uint32(b)+92)
ai6= *_i32(a,uint32(b)+220)
if ai6==0{goto kN
}
ajm= *_i32(a,uint32(e))
*_i32(a,uint32(b)+28)=T
f1=int32(uint32(base.I32_wrap_i64(adf)^ajm*-1640531535)>>(uint(24-sx)%32))
kO:if ai5!=0{goto kP
}
LH=Lb
kQ:ajn= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=ajn+f1
LI=f1&255*16843009
LJ=int32(uint32(f1)>>2)&1073741760
ku=ko+LJ
sH=int32(*_u8(a,uint32(ku)))
sI=72
adg=0
kR:LK=sI+ku
ajo= *_i32(a,uint32(LK-12))
LL=ajo^LI
kv= -2139062144
LM=16843009
LN=2113665
ajp= *_i32(a,uint32(LK-16))
LO=ajp^LI
yO=base.I64_extend_i32_u(int32(uint32((LL|kv-LM|LL)&kv*LN)>>24)&240)|adg<<8|base.I64_extend_i32_u(int32(uint32((LO|kv-LM|LO)&kv*LN)>>28))
LP=sI-8
if 11<LP{sI=LP
adg=yO
goto kR
}
LQ=kp+LJ<<2
LR=0
if yO== -1{f3=LR
goto x
}
f2=LR
n1=base.I64_rotr(yO^-1,base.I64_extend_i32_u(sH))
sJ=int32(1)<<(uint(Le)%32)
kS:LS=(base.I32_wrap_i64(base.I64_ctz(n1))+sH)&63
if LS!=0{goto kT
}
kw=f2
sK=sJ
kU:adh=(n1-1)&n1
if adh==0{f3=kw
goto x
}
if sK!=0{f2=kw
n1=adh
sJ=sK
goto kS
}
f3=kw
x:LV=63
LW=(sH-1)&LV
if LW!=0{goto kV
}
LX=LV
kW:sL=LX+LW
*_u8(a,uint32(ku))=uint8(sL)
*_u8(a,uint32(sL+ku))=uint8(f1)
LY= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=LY+1
*_i32(a,uint32(LQ+sL<<2))=LY
if f3==0{goto kX
}
sM=3
LZ=c-sM
sN=0
c5=sM
kY:sO= *_i32(a,uint32(kn+sN<<2))
sP=bA+sO
L0=3
ajq= *_i32(a,uint32(sP+c5-L0))
ajr= *_i32(a,uint32(e+c5-L0))
if ajq!=ajr{ky=c5
goto a8
}
if uint32(LZ)<=uint32(e){goto kZ
}
L2= *_i32(a,uint32(sP))
L5= *_i32(a,uint32(e))
if L2==L5{goto k0
}
c8=int32(uint32(base.I32_ctz(L2^L5))>>3)
a9:if uint32(c8)<=uint32(c5){ky=c5
goto a8
}
*_i32(a,uint32(h+8))=T+sM-sO
if e+c8==c{sS=c8
goto ba
}
ky=c8
a8:Mf=sN+1
if Mf!=f3{sN=Mf
c5=ky
goto kY
}
sS=ky
ba:m.G0=kn+256
ac=sS
goto b
kI:J8=0
aiu=m.G0
ka=aiu-256
m.G0=ka
bz= *_i32(a,uint32(b)+4)
R=e-bz
aiv= *_i32(a,uint32(b)+184)
r9= *_i32(a,uint32(b)+16)
aiw= *_i32(a,uint32(b)+24)
J9= *_i32(a,uint32(b)+196)
add= *_i64(a,uint32(b)+80)
sa= *_i32(a,uint32(b)+36)
kb= *_i32(a,uint32(b)+40)
kc= *_i32(a,uint32(b)+92)
aix= *_i32(a,uint32(b)+220)
if aix==J8{goto k1
}
aiN= *_i32(a,uint32(e))
*_i32(a,uint32(b)+28)=R
fV=int32(uint32(base.I32_wrap_i64(add)^aiN*-1640531535)>>(uint(24-sa)%32))
k2:aiO= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=aiO+fV
sk=3
KA=int32(uint32(fV)>>(uint(sk)%32))&536870880
S=kb+KA
sl=int32(*_u8(a,uint32(S)))
KB=kc+KA<<2
KC=0
aA=16843009
aT=fV&255*aA
aiP= *_i32(a,uint32(S)+28)
KD=aT^aiP
o= -2139062144
aU=2113665
kh=24
ki=240
aiQ= *_i32(a,uint32(S)+24)
KE=aiQ^aT
kj=28
sm=8
aiR= *_i32(a,uint32(S)+20)
KF=aiR^aT
aiS= *_i32(a,uint32(S)+16)
KG=aiS^aT
aiT= *_i32(a,uint32(S)+12)
KH=aiT^aT
aiU= *_i32(a,uint32(S)+8)
KI=aiU^aT
aiV= *_i32(a,uint32(S)+4)
KJ=aiV^aT
aiW= *_i32(a,uint32(S))
KK=aiW^aT
KL=(((int32(uint32((KD|o-aA|KD)&o*aU)>>(uint(kh)%32))&ki|int32(uint32((KE|o-aA|KE)&o*aU)>>(uint(kj)%32)))<<(uint(sm)%32)|int32(uint32((KF|o-aA|KF)&o*aU)>>(uint(kh)%32))&ki|int32(uint32((KG|o-aA|KG)&o*aU)>>(uint(kj)%32)))<<(uint(sm)%32)|int32(uint32((KH|o-aA|KH)&o*aU)>>(uint(kh)%32))&ki|int32(uint32((KI|o-aA|KI)&o*aU)>>(uint(kj)%32)))<<(uint(sm)%32)|int32(uint32((KJ|o-aA|KJ)&o*aU)>>(uint(kh)%32))&ki|int32(uint32((KK|o-aA|KK)&o*aU)>>(uint(kj)%32))
if KL== -1{fX=KC
goto y
}
KM=int32(1)<<(uint(aiv)%32)
if uint32(KM)<uint32(R-r9){goto k3
}
KN=r9
k4:if aiw!=0{goto k5
}
KO=KN
k6:KP=5
if uint32(KP)<=uint32(J9){goto k7
}
KQ=J9
k8:sn=int32(1)<<(uint(KQ)%32)
fW=KC
n0=base.I64_extend_i32_u(base.I32_rotr(KL^-1,sl))
k9:KR=(base.I32_wrap_i64(base.I64_ctz(n0))+sl)&31
if KR!=0{goto la
}
so=sn
kk=fW
lb:ade=(n0-1)&n0
if ade==0{fX=kk
goto y
}
if so!=0{sn=so
fW=kk
n0=ade
goto k9
}
fX=kk
y:KU=31
KV=(sl-1)&KU
if KV!=0{goto lc
}
KW=KU
ld:sp=KW+KV
*_u8(a,uint32(S))=uint8(sp)
*_u8(a,uint32(sp+S))=uint8(fV)
KX= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=KX+1
*_i32(a,uint32(KB+sp<<2))=KX
if fX==0{sv=sk
goto bb
}
KY=3
KZ=c-KY
c0=sk
sq=0
le:sr= *_i32(a,uint32(ka+sq<<2))
ss=bz+sr
K0=3
aiX= *_i32(a,uint32(ss+c0-K0))
aiY= *_i32(a,uint32(e+c0-K0))
if aiX!=aiY{km=c0
goto bc
}
if uint32(KZ)<=uint32(e){goto lf
}
K1= *_i32(a,uint32(ss))
K2= *_i32(a,uint32(e))
if K1==K2{goto lg
}
c3=int32(uint32(base.I32_ctz(K2^K1))>>3)
bd:if uint32(c3)<=uint32(c0){km=c0
goto bc
}
*_i32(a,uint32(h+8))=R+KY-sr
if e+c3==c{sv=c3
goto bb
}
km=c3
bc:K9=sq+1
if K9!=fX{c0=km
sq=K9
goto le
}
sv=km
bb:m.G0=ka+256
ac=sv
goto b
kH:I6=0
ahZ=m.G0
jX=ahZ-256
m.G0=jX
bx= *_i32(a,uint32(b)+4)
Q=e-bx
ah0= *_i32(a,uint32(b)+184)
rO= *_i32(a,uint32(b)+16)
ah1= *_i32(a,uint32(b)+24)
I7= *_i32(a,uint32(b)+196)
adb= *_i64(a,uint32(b)+80)
rP= *_i32(a,uint32(b)+36)
jY= *_i32(a,uint32(b)+40)
jZ= *_i32(a,uint32(b)+92)
ah2= *_i32(a,uint32(b)+220)
if ah2==I6{goto lh
}
aii= *_i32(a,uint32(e))
*_i32(a,uint32(b)+28)=Q
fO=int32(uint32(base.I32_wrap_i64(adb)^aii*-1640531535)>>(uint(24-rP)%32))
li:aij= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=aij+fO
Jy=int32(uint32(fO)>>4)&268435440
by=jY+Jy
j4=int32(*_u8(a,uint32(by)))
Jz=jZ+Jy<<2
JA=0
fP=16843009
j5=fO&255*fP
aik= *_i32(a,uint32(by)+12)
JB=j5^aik
aS= -2139062144
j6=2113665
JC=24
JD=240
ail= *_i32(a,uint32(by)+8)
JE=ail^j5
JF=28
aim= *_i32(a,uint32(by)+4)
JG=aim^j5
ain= *_i32(a,uint32(by))
JH=ain^j5
JI=(int32(uint32((JB|aS-fP|JB)&aS*j6)>>(uint(JC)%32))&JD|int32(uint32((JE|aS-fP|JE)&aS*j6)>>(uint(JF)%32)))<<8|int32(uint32((JG|aS-fP|JG)&aS*j6)>>(uint(JC)%32))&JD|int32(uint32((JH|aS-fP|JH)&aS*j6)>>(uint(JF)%32))
if JI==65535{fR=JA
goto z
}
JJ=int32(1)<<(uint(ah0)%32)
if uint32(JJ)<uint32(Q-rO){goto lj
}
JK=rO
lk:if ah1!=0{goto ll
}
JL=JK
lm:JM=4
if uint32(JM)<=uint32(I7){goto ln
}
JN=I7
lo:JO=JI^ -1
JP=15
rZ=int32(1)<<(uint(JN)%32)
fQ=JA
nZ=base.I64_extend_i32_u(int32(int64(int32(uint32(JO&65535)>>(uint(j4&JP)%32)))|int64(JO<<(uint((0-j4)&JP)%32))))&65535
lp:JQ=(base.I32_wrap_i64(base.I64_ctz(nZ))+j4)&15
if JQ!=0{goto lq
}
r0=rZ
j7=fQ
lr:adc=(nZ-1)&nZ
if adc==0{fR=j7
goto z
}
if r0!=0{rZ=r0
fQ=j7
nZ=adc
goto lp
}
fR=j7
z:JT=15
JU=(j4-1)&JT
if JU!=0{goto ls
}
JV=JT
lt:r1=JV+JU
*_u8(a,uint32(by))=uint8(r1)
*_u8(a,uint32(r1+by))=uint8(fO)
JW= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=JW+1
*_i32(a,uint32(Jz+r1<<2))=JW
if fR==0{goto lu
}
r2=3
JX=c-r2
cV=r2
r3=0
lv:r4= *_i32(a,uint32(jX+r3<<2))
r5=bx+r4
JY=3
aio= *_i32(a,uint32(r5+cV-JY))
aip= *_i32(a,uint32(e+cV-JY))
if aio!=aip{j9=cV
goto be
}
if uint32(JX)<=uint32(e){goto lw
}
JZ= *_i32(a,uint32(r5))
J0= *_i32(a,uint32(e))
if JZ==J0{goto lx
}
cY=int32(uint32(base.I32_ctz(J0^JZ))>>3)
bf:if uint32(cY)<=uint32(cV){j9=cV
goto be
}
*_i32(a,uint32(h+8))=Q+r2-r4
if e+cY==c{r8=cY
goto bg
}
j9=cY
be:J7=r3+1
if J7!=fR{cV=j9
r3=J7
goto lv
}
r8=j9
bg:m.G0=jX+256
ac=r8
goto b
lh:j0=b+44
fM= *_i32(a,uint32(b)+28)
if uint32(Q-fM)<385{goto ly
}
if uint32(fM)<=4294967199{goto lz
}
rS=jZ
rT=jY
lA:cU=Q-32
Jh=8
Ji=g+2
Jj=cU+bx
Jk=Ji-Jj+1
if uint32(Jh)<=uint32(Jk){goto lB
}
Jl=Jk
lC:if uint32(Jj)<=uint32(Ji){goto lD
}
rU=0
lE:if uint32(cU+rU)<=uint32(cU){j3=cU
rV=rS
rW=rT
goto bh
}
ah8= *_i32(a,uint32(b)+36)
ah9= *_i32(a,uint32(b)+80)
j2=cU
Jm=rU
lF:aia= *_i32(a,uint32(j2+bx))
*_i32(a,uint32(j0+j2&7<<2))=int32(uint32(aia*-1640531535^ah9)>>(uint(24-ah8)%32))
Jn=1
Jo=Jm-Jn
if Jo!=0{j2=j2+Jn
Jm=Jo
goto lF
}
j3=cU
rV=rS
rW=rT
bh:if uint32(j3)<uint32(Q){goto lG
}
lH: *_i32(a,uint32(b)+28)=Q
Jx=j0+Q&7<<2
aig= *_i32(a,uint32(Jx))
aih= *_i32(a,uint32(Q+bx)+8)
*_i32(a,uint32(Jx))=int32(uint32(base.I32_wrap_i64(adb)^aih*-1640531535)>>(uint(24-rP)%32))
fO=aig
goto li
ly:j3=fM
rV=jZ
rW=jY
goto bh
lz:j1=I6
lI:I8=fM+j1
I9=j0+I8&7<<2
Ja= *_i32(a,uint32(I9))
ah3= *_i32(a,uint32(b)+80)
ah4= *_i32(a,uint32(j1+(fM+bx+8)))
*_i32(a,uint32(I9))=int32(uint32(ah3^ah4*-1640531535)>>(uint(24-rP)%32))
Jb=int32(uint32(Ja)>>4)&268435440
rQ=jY+Jb
Jc=15
ah5=int32(*_u8(a,uint32(rQ)))
Jd=(ah5-1)&Jc
if Jd!=0{goto lJ
}
Je=Jc
lK:rR=Je+Jd
*_u8(a,uint32(rQ))=uint8(rR)
*_u8(a,uint32(rQ+rR))=uint8(Ja)
Jf=2
*_i32(a,uint32(jZ+Jb<<(uint(Jf)%32)+rR<<(uint(Jf)%32)))=I8
Jg=j1+1
if Jg!=96{j1=Jg
goto lI
}
ah6= *_i32(a,uint32(b)+40)
ah7= *_i32(a,uint32(b)+92)
rS=ah7
rT=ah6
goto lA
lJ:Je=0
goto lK
lB:Jl=Jh
goto lC
lD:rU=Jl
goto lE
lG:aib= *_i32(a,uint32(b)+4)
aic= *_i32(a,uint32(b)+36)
fN=j3
lL:Jp=j0+fN&7<<2
Jq= *_i32(a,uint32(Jp))
aid= *_i32(a,uint32(b)+80)
aie= *_i32(a,uint32(fN+(aib+8)))
*_i32(a,uint32(Jp))=int32(uint32(aid^aie*-1640531535)>>(uint(24-aic)%32))
Jr=int32(uint32(Jq)>>4)&268435440
rX=rW+Jr
Js=15
aif=int32(*_u8(a,uint32(rX)))
Jt=(aif-1)&Js
if Jt!=0{goto lM
}
Ju=Js
lN:rY=Ju+Jt
*_u8(a,uint32(rX))=uint8(rY)
*_u8(a,uint32(rY+rX))=uint8(Jq)
Jv=2
*_i32(a,uint32(rV+Jr<<(uint(Jv)%32)+rY<<(uint(Jv)%32)))=fN
Jw=fN+1
if uint32(Jw)<uint32(Q){fN=Jw
goto lL
}
goto lH
lM:Ju=0
goto lN
lj:JK=Q-JJ
goto lk
ll:JL=rO
goto lm
ln:JN=JM
goto lo
lq:JR= *_i32(a,uint32(Jz+JQ<<2))
if uint32(JR)<uint32(JL){fR=fQ
goto z
}
*_i32(a,uint32(jX+fQ<<2))=JR
JS=1
r0=rZ-JS
j7=fQ+JS
goto lr
ls:JV=0
goto lt
lu:r8=3
goto bg
bi:if uint32(c-1)<=uint32(cW){cX=cW
r7=fS
goto bj
}
aiq=int32(*_u16(a,uint32(fS)))
air=int32(*_u16(a,uint32(cW)))
if aiq!=air{cX=cW
r7=fS
goto bj
}
J5=2
cX=cW+J5
r7=fS+J5
bj:if uint32(cX)<uint32(c){goto lO
}
J6=cX
lP:cY=J6-e
goto bf
lw:cW=e
fS=r5
goto bi
lx:j8=0
lQ:J1=j8+(r4+(bx+4))
r6=j8+(g+5)
if uint32(JX)<=uint32(r6){cW=r6
fS=J1
goto bi
}
J2=j8+4
J3= *_i32(a,uint32(J1))
J4= *_i32(a,uint32(r6))
if J3==J4{j8=J2
goto lQ
}
cY=int32(uint32(base.I32_ctz(J4^J3))>>3)+J2
goto bf
lO:ais=int32(*_u8(a,uint32(r7)))
ait=int32(*_u8(a,uint32(cX)))
J6=cX+base.B2i32(ais==ait)
goto lP
k1:kd=b+44
fT= *_i32(a,uint32(b)+28)
if uint32(R-fT)<385{goto lR
}
if uint32(fT)<=4294967199{goto lS
}
sd=kb
se=kc
lT:cZ=R-32
Kj=8
Kk=g+2
Kl=cZ+bz
Km=Kk-Kl+1
if uint32(Kj)<=uint32(Km){goto lU
}
Kn=Km
lV:if uint32(Kl)<=uint32(Kk){goto lW
}
sf=0
lX:if uint32(cZ+sf)<=uint32(cZ){kg=cZ
sg=sd
sh=se
goto bk
}
aiD= *_i32(a,uint32(b)+36)
aiE= *_i32(a,uint32(b)+80)
kf=cZ
Ko=sf
lY:aiF= *_i32(a,uint32(kf+bz))
*_i32(a,uint32(kd+kf&7<<2))=int32(uint32(aiF*-1640531535^aiE)>>(uint(24-aiD)%32))
Kp=1
Kq=Ko-Kp
if Kq!=0{kf=kf+Kp
Ko=Kq
goto lY
}
kg=cZ
sg=sd
sh=se
bk:if uint32(kg)<uint32(R){goto lZ
}
l0: *_i32(a,uint32(b)+28)=R
Kz=kd+R&7<<2
aiL= *_i32(a,uint32(Kz))
aiM= *_i32(a,uint32(R+bz)+8)
*_i32(a,uint32(Kz))=int32(uint32(base.I32_wrap_i64(add)^aiM*-1640531535)>>(uint(24-sa)%32))
fV=aiL
goto k2
lR:kg=fT
sg=kb
sh=kc
goto bk
lS:ke=J8
l1:Ka=fT+ke
Kb=kd+Ka&7<<2
Kc= *_i32(a,uint32(Kb))
aiy= *_i32(a,uint32(b)+80)
aiz= *_i32(a,uint32(ke+(fT+bz+8)))
*_i32(a,uint32(Kb))=int32(uint32(aiy^aiz*-1640531535)>>(uint(24-sa)%32))
Kd=int32(uint32(Kc)>>3)&536870880
sb=kb+Kd
Ke=31
aiA=int32(*_u8(a,uint32(sb)))
Kf=(aiA-1)&Ke
if Kf!=0{goto l2
}
Kg=Ke
l3:sc=Kg+Kf
*_u8(a,uint32(sb))=uint8(sc)
*_u8(a,uint32(sc+sb))=uint8(Kc)
Kh=2
*_i32(a,uint32(kc+Kd<<(uint(Kh)%32)+sc<<(uint(Kh)%32)))=Ka
Ki=ke+1
if Ki!=96{ke=Ki
goto l1
}
aiB= *_i32(a,uint32(b)+92)
aiC= *_i32(a,uint32(b)+40)
sd=aiC
se=aiB
goto lT
l2:Kg=0
goto l3
lU:Kn=Kj
goto lV
lW:sf=Kn
goto lX
lZ:aiG= *_i32(a,uint32(b)+4)
aiH= *_i32(a,uint32(b)+36)
fU=kg
l4:Kr=kd+fU&7<<2
Ks= *_i32(a,uint32(Kr))
aiI= *_i32(a,uint32(b)+80)
aiJ= *_i32(a,uint32(fU+(aiG+8)))
*_i32(a,uint32(Kr))=int32(uint32(aiI^aiJ*-1640531535)>>(uint(24-aiH)%32))
Kt=int32(uint32(Ks)>>3)&536870880
si=sg+Kt
Ku=31
aiK=int32(*_u8(a,uint32(si)))
Kv=(aiK-1)&Ku
if Kv!=0{goto l5
}
Kw=Ku
l6:sj=Kw+Kv
*_u8(a,uint32(si))=uint8(sj)
*_u8(a,uint32(sj+si))=uint8(Ks)
Kx=2
*_i32(a,uint32(sh+Kt<<(uint(Kx)%32)+sj<<(uint(Kx)%32)))=fU
Ky=fU+1
if uint32(Ky)<uint32(R){fU=Ky
goto l4
}
goto l0
l5:Kw=0
goto l6
k3:KN=R-KM
goto k4
k5:KO=r9
goto k6
k7:KQ=KP
goto k8
la:KS= *_i32(a,uint32(KB+KR<<2))
if uint32(KS)<uint32(KO){fX=fW
goto y
}
*_i32(a,uint32(ka+fW<<2))=KS
KT=1
so=sn-KT
kk=fW+KT
goto lb
lc:KW=0
goto ld
bl:if uint32(c-1)<=uint32(c1){c2=c1
su=fY
goto bm
}
aiZ=int32(*_u16(a,uint32(fY)))
ai0=int32(*_u16(a,uint32(c1)))
if aiZ!=ai0{c2=c1
su=fY
goto bm
}
K7=2
c2=c1+K7
su=fY+K7
bm:if uint32(c2)<uint32(c){goto l7
}
K8=c2
l8:c3=K8-e
goto bd
lf:c1=e
fY=ss
goto bl
lg:kl=0
l9:K3=kl+(sr+(bz+4))
st=kl+(g+5)
if uint32(KZ)<=uint32(st){c1=st
fY=K3
goto bl
}
K4=kl+4
K5= *_i32(a,uint32(K3))
K6= *_i32(a,uint32(st))
if K5==K6{kl=K4
goto l9
}
c3=int32(uint32(base.I32_ctz(K6^K5))>>3)+K4
goto bd
l7:ai1=int32(*_u8(a,uint32(su)))
ai2=int32(*_u8(a,uint32(c2)))
K8=c2+base.B2i32(ai1==ai2)
goto l8
kJ:Lb=T-La
goto kK
kL:Le=Lc
goto kM
kN:kq=b+44
fZ= *_i32(a,uint32(b)+28)
if uint32(T-fZ)<385{goto ma
}
if uint32(fZ)<=4294967199{goto mb
}
sA=ko
sB=kp
mc:c4=T-32
Lp=8
Lq=g+2
Lr=c4+bA
Ls=Lq-Lr+1
if uint32(Lp)<=uint32(Ls){goto md
}
Lt=Ls
me:if uint32(Lr)<=uint32(Lq){goto mf
}
sC=0
mg:if uint32(c4+sC)<=uint32(c4){kt=c4
sD=sA
sE=sB
goto bn
}
ajc= *_i32(a,uint32(b)+36)
ajd= *_i32(a,uint32(b)+80)
ks=c4
Lu=sC
mh:aje= *_i32(a,uint32(ks+bA))
*_i32(a,uint32(kq+ks&7<<2))=int32(uint32(aje*-1640531535^ajd)>>(uint(24-ajc)%32))
Lv=1
Lw=Lu-Lv
if Lw!=0{ks=ks+Lv
Lu=Lw
goto mh
}
kt=c4
sD=sA
sE=sB
bn:if uint32(kt)<uint32(T){goto mi
}
mj: *_i32(a,uint32(b)+28)=T
LG=kq+T&7<<2
ajk= *_i32(a,uint32(LG))
ajl= *_i32(a,uint32(T+bA)+8)
*_i32(a,uint32(LG))=int32(uint32(base.I32_wrap_i64(adf)^ajl*-1640531535)>>(uint(24-sx)%32))
f1=ajk
goto kO
ma:kt=fZ
sD=ko
sE=kp
goto bn
mb:kr=0
mk:Lf=fZ+kr
Lg=2
Lh=kq+Lf&7<<(uint(Lg)%32)
Li= *_i32(a,uint32(Lh))
ai7= *_i32(a,uint32(b)+80)
ai8= *_i32(a,uint32(kr+(fZ+bA+8)))
*_i32(a,uint32(Lh))=int32(uint32(ai7^ai8*-1640531535)>>(uint(24-sx)%32))
Lj=int32(uint32(Li)>>(uint(Lg)%32))&1073741760
sy=ko+Lj
Lk=63
ai9=int32(*_u8(a,uint32(sy)))
Ll=(ai9-1)&Lk
if Ll!=0{goto ml
}
Lm=Lk
mm:sz=Lm+Ll
*_u8(a,uint32(sy))=uint8(sz)
*_u8(a,uint32(sy+sz))=uint8(Li)
Ln=2
*_i32(a,uint32(kp+Lj<<(uint(Ln)%32)+sz<<(uint(Ln)%32)))=Lf
Lo=kr+1
if Lo!=96{kr=Lo
goto mk
}
aja= *_i32(a,uint32(b)+92)
ajb= *_i32(a,uint32(b)+40)
sA=ajb
sB=aja
goto mc
ml:Lm=0
goto mm
md:Lt=Lp
goto me
mf:sC=Lt
goto mg
mi:ajf= *_i32(a,uint32(b)+4)
ajg= *_i32(a,uint32(b)+36)
f0=kt
mn:Lx=2
Ly=kq+f0&7<<(uint(Lx)%32)
Lz= *_i32(a,uint32(Ly))
ajh= *_i32(a,uint32(b)+80)
aji= *_i32(a,uint32(f0+(ajf+8)))
*_i32(a,uint32(Ly))=int32(uint32(ajh^aji*-1640531535)>>(uint(24-ajg)%32))
LA=int32(uint32(Lz)>>(uint(Lx)%32))&1073741760
sF=sD+LA
LB=63
ajj=int32(*_u8(a,uint32(sF)))
LC=(ajj-1)&LB
if LC!=0{goto mo
}
LD=LB
mp:sG=LD+LC
*_u8(a,uint32(sF))=uint8(sG)
*_u8(a,uint32(sF+sG))=uint8(Lz)
LE=2
*_i32(a,uint32(sE+LA<<(uint(LE)%32)+sG<<(uint(LE)%32)))=f0
LF=f0+1
if uint32(LF)<uint32(T){f0=LF
goto mn
}
goto mj
mo:LD=0
goto mp
kP:LH=sw
goto kQ
kT:LT= *_i32(a,uint32(LQ+LS<<2))
if uint32(LT)<uint32(LH){f3=f2
goto x
}
*_i32(a,uint32(kn+f2<<2))=LT
LU=1
kw=f2+LU
sK=sJ-LU
goto kU
kV:LX=0
goto kW
kX:sS=3
goto ba
bo:if uint32(c-1)<=uint32(c6){c7=c6
sR=f4
goto bp
}
ajs=int32(*_u16(a,uint32(f4)))
ajt=int32(*_u16(a,uint32(c6)))
if ajs!=ajt{c7=c6
sR=f4
goto bp
}
Md=2
c7=c6+Md
sR=f4+Md
bp:if uint32(c7)<uint32(c){goto mq
}
Me=c7
mr:c8=Me-e
goto a9
kZ:c6=e
f4=sP
goto bo
k0:kx=0
ms:L8=sO+(bA+4)+kx
sQ=kx+(g+5)
if uint32(LZ)<=uint32(sQ){c6=sQ
f4=L8
goto bo
}
Ma=kx+4
Mb= *_i32(a,uint32(L8))
Mc= *_i32(a,uint32(sQ))
if Mb==Mc{kx=Ma
goto ms
}
c8=int32(uint32(base.I32_ctz(Mc^Mb))>>3)+Ma
goto a9
mq:aju=int32(*_u8(a,uint32(sR)))
ajv=int32(*_u8(a,uint32(c7)))
Me=c7+base.B2i32(aju==ajv)
goto mr
ko:Ni=0
ajT=m.G0
kM=ajT-256
m.G0=kM
bD= *_i32(a,uint32(b)+4)
V=e-bD
ajU= *_i32(a,uint32(b)+184)
te= *_i32(a,uint32(b)+16)
ajV= *_i32(a,uint32(b)+24)
Nj= *_i32(a,uint32(b)+196)
adk= *_i64(a,uint32(b)+80)
tf= *_i32(a,uint32(b)+36)
kN= *_i32(a,uint32(b)+40)
kO= *_i32(a,uint32(b)+92)
ajW= *_i32(a,uint32(b)+220)
if ajW==Ni{goto mt
}
*_i32(a,uint32(b)+28)=V
arK= *_i64(a,uint32(e))
ge=base.I32_wrap_i64(int64(uint64(arK*-3523014627271114752^adk)>>(uint(base.I64_extend_i32_u(56-tf))%64)))
mu:aj5= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=aj5+ge
tp=3
NK=int32(uint32(ge)>>(uint(tp)%32))&536870880
W=kN+NK
tq=int32(*_u8(a,uint32(W)))
NL=kO+NK<<2
NM=0
aB=16843009
aW=ge&255*aB
aj6= *_i32(a,uint32(W)+28)
NN=aW^aj6
p= -2139062144
aX=2113665
kT=24
kU=240
aj7= *_i32(a,uint32(W)+24)
NO=aj7^aW
kV=28
tr=8
aj8= *_i32(a,uint32(W)+20)
NP=aj8^aW
aj9= *_i32(a,uint32(W)+16)
NQ=aj9^aW
aka= *_i32(a,uint32(W)+12)
NR=aka^aW
akb= *_i32(a,uint32(W)+8)
NS=akb^aW
akc= *_i32(a,uint32(W)+4)
NT=akc^aW
akd= *_i32(a,uint32(W))
NU=akd^aW
NV=(((int32(uint32((NN|p-aB|NN)&p*aX)>>(uint(kT)%32))&kU|int32(uint32((NO|p-aB|NO)&p*aX)>>(uint(kV)%32)))<<(uint(tr)%32)|int32(uint32((NP|p-aB|NP)&p*aX)>>(uint(kT)%32))&kU|int32(uint32((NQ|p-aB|NQ)&p*aX)>>(uint(kV)%32)))<<(uint(tr)%32)|int32(uint32((NR|p-aB|NR)&p*aX)>>(uint(kT)%32))&kU|int32(uint32((NS|p-aB|NS)&p*aX)>>(uint(kV)%32)))<<(uint(tr)%32)|int32(uint32((NT|p-aB|NT)&p*aX)>>(uint(kT)%32))&kU|int32(uint32((NU|p-aB|NU)&p*aX)>>(uint(kV)%32))
if NV== -1{gg=NM
goto A
}
NW=int32(1)<<(uint(ajU)%32)
if uint32(NW)<uint32(V-te){goto mv
}
NX=te
mw:if ajV!=0{goto mx
}
NY=NX
my:NZ=5
if uint32(NZ)<=uint32(Nj){goto mz
}
N0=Nj
mA:ts=int32(1)<<(uint(N0)%32)
gf=NM
n3=base.I64_extend_i32_u(base.I32_rotr(NV^-1,tq))
mB:N1=(base.I32_wrap_i64(base.I64_ctz(n3))+tq)&31
if N1!=0{goto mC
}
tt=ts
kW=gf
mD:adl=(n3-1)&n3
if adl==0{gg=kW
goto A
}
if tt!=0{ts=tt
gf=kW
n3=adl
goto mB
}
gg=kW
A:N4=31
N5=(tq-1)&N4
if N5!=0{goto mE
}
N6=N4
mF:tu=N6+N5
*_u8(a,uint32(W))=uint8(tu)
*_u8(a,uint32(tu+W))=uint8(ge)
N7= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=N7+1
*_i32(a,uint32(NL+tu<<2))=N7
if gg==0{tA=tp
goto bq
}
N8=3
N9=c-N8
tv=0
df=tp
mG:tw= *_i32(a,uint32(kM+tv<<2))
tx=bD+tw
Oa=3
ake= *_i32(a,uint32(tx+df-Oa))
akf= *_i32(a,uint32(e+df-Oa))
if ake!=akf{kY=df
goto br
}
if uint32(N9)<=uint32(e){goto mH
}
Ob= *_i32(a,uint32(tx))
Oc= *_i32(a,uint32(e))
if Ob==Oc{goto mI
}
di=int32(uint32(base.I32_ctz(Oc^Ob))>>3)
bs:if uint32(di)<=uint32(df){kY=df
goto br
}
*_i32(a,uint32(h+8))=V+N8-tw
if e+di==c{tA=di
goto bq
}
kY=di
br:Oj=tv+1
if Oj!=gg{tv=Oj
df=kY
goto mG
}
tA=kY
bq:m.G0=kM+256
ac=tA
goto b
kn:Mg=0
ajw=m.G0
kz=ajw-256
m.G0=kz
bB= *_i32(a,uint32(b)+4)
U=e-bB
ajx= *_i32(a,uint32(b)+184)
sT= *_i32(a,uint32(b)+16)
ajy= *_i32(a,uint32(b)+24)
Mh= *_i32(a,uint32(b)+196)
adi= *_i64(a,uint32(b)+80)
sU= *_i32(a,uint32(b)+36)
kA= *_i32(a,uint32(b)+40)
kB= *_i32(a,uint32(b)+92)
ajz= *_i32(a,uint32(b)+220)
if ajz==Mg{goto mJ
}
*_i32(a,uint32(b)+28)=U
ary= *_i64(a,uint32(e))
f7=base.I32_wrap_i64(int64(uint64(ary*-3523014627271114752^adi)>>(uint(base.I64_extend_i32_u(56-sU))%64)))
mK:ajI= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=ajI+f7
MI=int32(uint32(f7)>>4)&268435440
bC=kA+MI
kG=int32(*_u8(a,uint32(bC)))
MJ=kB+MI<<2
MK=0
f8=16843009
kH=f7&255*f8
ajJ= *_i32(a,uint32(bC)+12)
ML=kH^ajJ
aV= -2139062144
kI=2113665
MM=24
MN=240
ajK= *_i32(a,uint32(bC)+8)
MO=ajK^kH
MP=28
ajL= *_i32(a,uint32(bC)+4)
MQ=ajL^kH
ajM= *_i32(a,uint32(bC))
MR=ajM^kH
MS=(int32(uint32((ML|aV-f8|ML)&aV*kI)>>(uint(MM)%32))&MN|int32(uint32((MO|aV-f8|MO)&aV*kI)>>(uint(MP)%32)))<<8|int32(uint32((MQ|aV-f8|MQ)&aV*kI)>>(uint(MM)%32))&MN|int32(uint32((MR|aV-f8|MR)&aV*kI)>>(uint(MP)%32))
if MS==65535{ga=MK
goto B
}
MT=int32(1)<<(uint(ajx)%32)
if uint32(MT)<uint32(U-sT){goto mL
}
MU=sT
mM:if ajy!=0{goto mN
}
MV=MU
mO:MW=4
if uint32(MW)<=uint32(Mh){goto mP
}
MX=Mh
mQ:MY=MS^ -1
MZ=15
s4=int32(1)<<(uint(MX)%32)
f9=MK
n2=base.I64_extend_i32_u(int32(int64(int32(uint32(MY&65535)>>(uint(kG&MZ)%32)))|int64(MY<<(uint((0-kG)&MZ)%32))))&65535
mR:M0=(base.I32_wrap_i64(base.I64_ctz(n2))+kG)&15
if M0!=0{goto mS
}
s5=s4
kJ=f9
mT:adj=(n2-1)&n2
if adj==0{ga=kJ
goto B
}
if s5!=0{s4=s5
f9=kJ
n2=adj
goto mR
}
ga=kJ
B:M3=15
M4=(kG-1)&M3
if M4!=0{goto mU
}
M5=M3
mV:s6=M5+M4
*_u8(a,uint32(bC))=uint8(s6)
*_u8(a,uint32(s6+bC))=uint8(f7)
M6= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=M6+1
*_i32(a,uint32(MJ+s6<<2))=M6
if ga==0{goto mW
}
s7=3
M7=c-s7
da=s7
s8=0
mX:s9= *_i32(a,uint32(kz+s8<<2))
ta=bB+s9
M8=3
ajN= *_i32(a,uint32(ta+da-M8))
ajO= *_i32(a,uint32(e+da-M8))
if ajN!=ajO{kL=da
goto bt
}
if uint32(M7)<=uint32(e){goto mY
}
M9= *_i32(a,uint32(ta))
Na= *_i32(a,uint32(e))
if M9==Na{goto mZ
}
dd=int32(uint32(base.I32_ctz(Na^M9))>>3)
bu:if uint32(dd)<=uint32(da){kL=da
goto bt
}
*_i32(a,uint32(h+8))=U+s7-s9
if e+dd==c{td=dd
goto bv
}
kL=dd
bt:Nh=s8+1
if Nh!=ga{da=kL
s8=Nh
goto mX
}
td=kL
bv:m.G0=kz+256
ac=td
goto b
mJ:kC=b+44
f5= *_i32(a,uint32(b)+28)
if uint32(U-f5)<385{goto m0
}
if uint32(f5)<=4294967199{goto m1
}
sX=kB
sY=kA
m2:c9=U-32
Mr=8
Ms=g+2
Mt=c9+bB
Mu=Ms-Mt+1
if uint32(Mr)<=uint32(Mu){goto m3
}
Mv=Mu
m4:if uint32(Mt)<=uint32(Ms){goto m5
}
sZ=0
m6:if uint32(c9+sZ)<=uint32(c9){kF=c9
s0=sX
s1=sY
goto bw
}
ajD= *_i32(a,uint32(b)+36)
arq= *_i64(a,uint32(b)+80)
kE=c9
Mw=sZ
m7:arr= *_i64(a,uint32(kE+bB))
ars=int64(uint64(arr*-3523014627271114752^arq)>>(uint(base.I64_extend_i32_u(56-ajD))%64))
*_u32(a,uint32(kC+kE&7<<2))=uint32(ars)
Mx=1
My=Mw-Mx
if My!=0{kE=kE+Mx
Mw=My
goto m7
}
kF=c9
s0=sX
s1=sY
bw:if uint32(kF)<uint32(U){goto m8
}
m9: *_i32(a,uint32(b)+28)=U
MH=kC+U&7<<2
ajH= *_i32(a,uint32(MH))
arw= *_i64(a,uint32(U+bB)+8)
arx=int64(uint64(arw*-3523014627271114752^adi)>>(uint(base.I64_extend_i32_u(56-sU))%64))
*_u32(a,uint32(MH))=uint32(arx)
f7=ajH
goto mK
m0:kF=f5
s0=kB
s1=kA
goto bw
m1:kD=Mg
na:Mi=f5+kD
Mj=kC+Mi&7<<2
Mk= *_i32(a,uint32(Mj))
arn= *_i64(a,uint32(b)+80)
aro= *_i64(a,uint32(kD+(f5+bB+8)))
arp=int64(uint64(arn^aro*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-sU))%64))
*_u32(a,uint32(Mj))=uint32(arp)
Ml=int32(uint32(Mk)>>4)&268435440
sV=kA+Ml
Mm=15
ajA=int32(*_u8(a,uint32(sV)))
Mn=(ajA-1)&Mm
if Mn!=0{goto nb
}
Mo=Mm
nc:sW=Mo+Mn
*_u8(a,uint32(sV))=uint8(sW)
*_u8(a,uint32(sV+sW))=uint8(Mk)
Mp=2
*_i32(a,uint32(kB+Ml<<(uint(Mp)%32)+sW<<(uint(Mp)%32)))=Mi
Mq=kD+1
if Mq!=96{kD=Mq
goto na
}
ajB= *_i32(a,uint32(b)+40)
ajC= *_i32(a,uint32(b)+92)
sX=ajC
sY=ajB
goto m2
nb:Mo=0
goto nc
m3:Mv=Mr
goto m4
m5:sZ=Mv
goto m6
m8:ajE= *_i32(a,uint32(b)+4)
ajF= *_i32(a,uint32(b)+36)
f6=kF
nd:Mz=kC+f6&7<<2
MA= *_i32(a,uint32(Mz))
art= *_i64(a,uint32(b)+80)
aru= *_i64(a,uint32(f6+(ajE+8)))
arv=int64(uint64(art^aru*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-ajF))%64))
*_u32(a,uint32(Mz))=uint32(arv)
MB=int32(uint32(MA)>>4)&268435440
s2=s1+MB
MC=15
ajG=int32(*_u8(a,uint32(s2)))
MD=(ajG-1)&MC
if MD!=0{goto ne
}
ME=MC
nf:s3=ME+MD
*_u8(a,uint32(s2))=uint8(s3)
*_u8(a,uint32(s3+s2))=uint8(MA)
MF=2
*_i32(a,uint32(s0+MB<<(uint(MF)%32)+s3<<(uint(MF)%32)))=f6
MG=f6+1
if uint32(MG)<uint32(U){f6=MG
goto nd
}
goto m9
ne:ME=0
goto nf
mL:MU=U-MT
goto mM
mN:MV=sT
goto mO
mP:MX=MW
goto mQ
mS:M1= *_i32(a,uint32(MJ+M0<<2))
if uint32(M1)<uint32(MV){ga=f9
goto B
}
*_i32(a,uint32(kz+f9<<2))=M1
M2=1
s5=s4-M2
kJ=f9+M2
goto mT
mU:M5=0
goto mV
mW:td=3
goto bv
bx:if uint32(c-1)<=uint32(db){dc=db
tc=gb
goto by
}
ajP=int32(*_u16(a,uint32(gb)))
ajQ=int32(*_u16(a,uint32(db)))
if ajP!=ajQ{dc=db
tc=gb
goto by
}
Nf=2
dc=db+Nf
tc=gb+Nf
by:if uint32(dc)<uint32(c){goto ng
}
Ng=dc
nh:dd=Ng-e
goto bu
mY:db=e
gb=ta
goto bx
mZ:kK=0
ni:Nb=kK+(s9+(bB+4))
tb=kK+(g+5)
if uint32(M7)<=uint32(tb){db=tb
gb=Nb
goto bx
}
Nc=kK+4
Nd= *_i32(a,uint32(Nb))
Ne= *_i32(a,uint32(tb))
if Nd==Ne{kK=Nc
goto ni
}
dd=int32(uint32(base.I32_ctz(Ne^Nd))>>3)+Nc
goto bu
ng:ajR=int32(*_u8(a,uint32(tc)))
ajS=int32(*_u8(a,uint32(dc)))
Ng=dc+base.B2i32(ajR==ajS)
goto nh
mt:kP=b+44
gc= *_i32(a,uint32(b)+28)
if uint32(V-gc)<385{goto nj
}
if uint32(gc)<=4294967199{goto nk
}
ti=kO
tj=kN
nl:de=V-32
Nt=8
Nu=g+2
Nv=de+bD
Nw=Nu-Nv+1
if uint32(Nt)<=uint32(Nw){goto nm
}
Nx=Nw
nn:if uint32(Nv)<=uint32(Nu){goto no
}
tk=0
np:if uint32(de+tk)<=uint32(de){kS=de
tl=ti
tm=tj
goto bz
}
aj0= *_i32(a,uint32(b)+36)
arC= *_i64(a,uint32(b)+80)
kR=de
Ny=tk
nq:arD= *_i64(a,uint32(kR+bD))
arE=int64(uint64(arD*-3523014627271114752^arC)>>(uint(base.I64_extend_i32_u(56-aj0))%64))
*_u32(a,uint32(kP+kR&7<<2))=uint32(arE)
Nz=1
NA=Ny-Nz
if NA!=0{kR=kR+Nz
Ny=NA
goto nq
}
kS=de
tl=ti
tm=tj
bz:if uint32(kS)<uint32(V){goto nr
}
ns: *_i32(a,uint32(b)+28)=V
NJ=kP+V&7<<2
aj4= *_i32(a,uint32(NJ))
arI= *_i64(a,uint32(V+bD)+8)
arJ=int64(uint64(arI*-3523014627271114752^adk)>>(uint(base.I64_extend_i32_u(56-tf))%64))
*_u32(a,uint32(NJ))=uint32(arJ)
ge=aj4
goto mu
nj:kS=gc
tl=kO
tm=kN
goto bz
nk:kQ=Ni
nt:Nk=gc+kQ
Nl=kP+Nk&7<<2
Nm= *_i32(a,uint32(Nl))
arz= *_i64(a,uint32(b)+80)
arA= *_i64(a,uint32(kQ+(gc+bD+8)))
arB=int64(uint64(arz^arA*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-tf))%64))
*_u32(a,uint32(Nl))=uint32(arB)
Nn=int32(uint32(Nm)>>3)&536870880
tg=kN+Nn
No=31
ajX=int32(*_u8(a,uint32(tg)))
Np=(ajX-1)&No
if Np!=0{goto nu
}
Nq=No
nv:th=Nq+Np
*_u8(a,uint32(tg))=uint8(th)
*_u8(a,uint32(th+tg))=uint8(Nm)
Nr=2
*_i32(a,uint32(kO+Nn<<(uint(Nr)%32)+th<<(uint(Nr)%32)))=Nk
Ns=kQ+1
if Ns!=96{kQ=Ns
goto nt
}
ajY= *_i32(a,uint32(b)+40)
ajZ= *_i32(a,uint32(b)+92)
ti=ajZ
tj=ajY
goto nl
nu:Nq=0
goto nv
nm:Nx=Nt
goto nn
no:tk=Nx
goto np
nr:aj1= *_i32(a,uint32(b)+4)
aj2= *_i32(a,uint32(b)+36)
gd=kS
nw:NB=kP+gd&7<<2
NC= *_i32(a,uint32(NB))
arF= *_i64(a,uint32(b)+80)
arG= *_i64(a,uint32(gd+(aj1+8)))
arH=int64(uint64(arF^arG*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-aj2))%64))
*_u32(a,uint32(NB))=uint32(arH)
ND=int32(uint32(NC)>>3)&536870880
tn=tm+ND
NE=31
aj3=int32(*_u8(a,uint32(tn)))
NF=(aj3-1)&NE
if NF!=0{goto nx
}
NG=NE
ny:to=NG+NF
*_u8(a,uint32(tn))=uint8(to)
*_u8(a,uint32(tn+to))=uint8(NC)
NH=2
*_i32(a,uint32(tl+ND<<(uint(NH)%32)+to<<(uint(NH)%32)))=gd
NI=gd+1
if uint32(NI)<uint32(V){gd=NI
goto nw
}
goto ns
nx:NG=0
goto ny
mv:NX=V-NW
goto mw
mx:NY=te
goto my
mz:N0=NZ
goto mA
mC:N2= *_i32(a,uint32(NL+N1<<2))
if uint32(N2)<uint32(NY){gg=gf
goto A
}
*_i32(a,uint32(kM+gf<<2))=N2
N3=1
tt=ts-N3
kW=gf+N3
goto mD
mE:N6=0
goto mF
bA:if uint32(c-1)<=uint32(dg){dh=dg
tz=gh
goto bB
}
akg=int32(*_u16(a,uint32(gh)))
akh=int32(*_u16(a,uint32(dg)))
if akg!=akh{dh=dg
tz=gh
goto bB
}
Oh=2
dh=dg+Oh
tz=gh+Oh
bB:if uint32(dh)<uint32(c){goto nz
}
Oi=dh
nA:di=Oi-e
goto bs
mH:dg=e
gh=tx
goto bA
mI:kX=0
nB:Od=kX+(tw+(bD+4))
ty=kX+(g+5)
if uint32(N9)<=uint32(ty){dg=ty
gh=Od
goto bA
}
Oe=kX+4
Of= *_i32(a,uint32(Od))
Og= *_i32(a,uint32(ty))
if Of==Og{kX=Oe
goto nB
}
di=int32(uint32(base.I32_ctz(Og^Of))>>3)+Oe
goto bs
nz:aki=int32(*_u8(a,uint32(tz)))
akj=int32(*_u8(a,uint32(dh)))
Oi=dh+base.B2i32(aki==akj)
goto nA
kp:Ol=X-Ok
goto kq
kr:Oo=Om
goto ks
kt:k2=b+44
gi= *_i32(a,uint32(b)+28)
if uint32(X-gi)<385{goto nC
}
if uint32(gi)<=4294967199{goto nD
}
tF=k0
tG=k1
nE:dj=X-32
Oz=8
OA=g+2
OB=dj+bE
OC=OA-OB+1
if uint32(Oz)<=uint32(OC){goto nF
}
OD=OC
nG:if uint32(OB)<=uint32(OA){goto nH
}
tH=0
nI:if uint32(dj+tH)<=uint32(dj){k5=dj
tI=tF
tJ=tG
goto bC
}
akr= *_i32(a,uint32(b)+36)
arO= *_i64(a,uint32(b)+80)
k4=dj
OE=tH
nJ:arP= *_i64(a,uint32(k4+bE))
arQ=int64(uint64(arP*-3523014627271114752^arO)>>(uint(base.I64_extend_i32_u(56-akr))%64))
*_u32(a,uint32(k2+k4&7<<2))=uint32(arQ)
OF=1
OG=OE-OF
if OG!=0{k4=k4+OF
OE=OG
goto nJ
}
k5=dj
tI=tF
tJ=tG
bC:if uint32(k5)<uint32(X){goto nK
}
nL: *_i32(a,uint32(b)+28)=X
OQ=k2+X&7<<2
akv= *_i32(a,uint32(OQ))
arU= *_i64(a,uint32(X+bE)+8)
arV=int64(uint64(arU*-3523014627271114752^adm)>>(uint(base.I64_extend_i32_u(56-tC))%64))
*_u32(a,uint32(OQ))=uint32(arV)
gk=akv
goto ku
nC:k5=gi
tI=k0
tJ=k1
goto bC
nD:k3=0
nM:Op=gi+k3
Oq=2
Or=k2+Op&7<<(uint(Oq)%32)
Os= *_i32(a,uint32(Or))
arL= *_i64(a,uint32(b)+80)
arM= *_i64(a,uint32(k3+(gi+bE+8)))
arN=int64(uint64(arL^arM*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-tC))%64))
*_u32(a,uint32(Or))=uint32(arN)
Ot=int32(uint32(Os)>>(uint(Oq)%32))&1073741760
tD=k0+Ot
Ou=63
ako=int32(*_u8(a,uint32(tD)))
Ov=(ako-1)&Ou
if Ov!=0{goto nN
}
Ow=Ou
nO:tE=Ow+Ov
*_u8(a,uint32(tD))=uint8(tE)
*_u8(a,uint32(tD+tE))=uint8(Os)
Ox=2
*_i32(a,uint32(k1+Ot<<(uint(Ox)%32)+tE<<(uint(Ox)%32)))=Op
Oy=k3+1
if Oy!=96{k3=Oy
goto nM
}
akp= *_i32(a,uint32(b)+92)
akq= *_i32(a,uint32(b)+40)
tF=akq
tG=akp
goto nE
nN:Ow=0
goto nO
nF:OD=Oz
goto nG
nH:tH=OD
goto nI
nK:aks= *_i32(a,uint32(b)+4)
akt= *_i32(a,uint32(b)+36)
gj=k5
nP:OH=2
OI=k2+gj&7<<(uint(OH)%32)
OJ= *_i32(a,uint32(OI))
arR= *_i64(a,uint32(b)+80)
arS= *_i64(a,uint32(gj+(aks+8)))
arT=int64(uint64(arR^arS*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-akt))%64))
*_u32(a,uint32(OI))=uint32(arT)
OK=int32(uint32(OJ)>>(uint(OH)%32))&1073741760
tK=tI+OK
OL=63
aku=int32(*_u8(a,uint32(tK)))
OM=(aku-1)&OL
if OM!=0{goto nQ
}
ON=OL
nR:tL=ON+OM
*_u8(a,uint32(tK))=uint8(tL)
*_u8(a,uint32(tK+tL))=uint8(OJ)
OO=2
*_i32(a,uint32(tJ+OK<<(uint(OO)%32)+tL<<(uint(OO)%32)))=gj
OP=gj+1
if uint32(OP)<uint32(X){gj=OP
goto nP
}
goto nL
nQ:ON=0
goto nR
kv:OR=tB
goto kw
kz:O3= *_i32(a,uint32(O0+O2<<2))
if uint32(O3)<uint32(OR){gm=gl
goto w
}
*_i32(a,uint32(kZ+gl<<2))=O3
O4=1
k8=gl+O4
tP=tO-O4
goto kA
kB:O7=0
goto kC
kD:tX=3
goto a7
bD:if uint32(c-1)<=uint32(dl){dm=dl
tW=gn
goto bE
}
akB=int32(*_u16(a,uint32(gn)))
akC=int32(*_u16(a,uint32(dl)))
if akB!=akC{dm=dl
tW=gn
goto bE
}
Ph=2
dm=dl+Ph
tW=gn+Ph
bE:if uint32(dm)<uint32(c){goto nS
}
Pi=dm
nT:dn=Pi-e
goto a6
kF:dl=e
gn=tU
goto bD
kG:k9=0
nU:Pd=tT+(bE+4)+k9
tV=k9+(g+5)
if uint32(O9)<=uint32(tV){dl=tV
gn=Pd
goto bD
}
Pe=k9+4
Pf= *_i32(a,uint32(Pd))
Pg= *_i32(a,uint32(tV))
if Pf==Pg{k9=Pe
goto nU
}
dn=int32(uint32(base.I32_ctz(Pg^Pf))>>3)+Pe
goto a6
nS:akD=int32(*_u8(a,uint32(tW)))
akE=int32(*_u8(a,uint32(dm)))
Pi=dm+base.B2i32(akD==akE)
goto nT
jp:Qm=0
ak2=m.G0
lo=ak2-256
m.G0=lo
bH= *_i32(a,uint32(b)+4)
Z=e-bH
ak3= *_i32(a,uint32(b)+184)
uj= *_i32(a,uint32(b)+16)
ak4= *_i32(a,uint32(b)+24)
Qn= *_i32(a,uint32(b)+196)
adr= *_i64(a,uint32(b)+80)
uk= *_i32(a,uint32(b)+36)
lp= *_i32(a,uint32(b)+40)
lq= *_i32(a,uint32(b)+92)
ak5= *_i32(a,uint32(b)+220)
if ak5==Qm{goto nV
}
*_i32(a,uint32(b)+28)=Z
ask= *_i64(a,uint32(e))
gy=base.I32_wrap_i64(int64(uint64(ask*-3523014627193847808^adr)>>(uint(base.I64_extend_i32_u(56-uk))%64)))
nW:ale= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=ale+gy
uu=3
QO=int32(uint32(gy)>>(uint(uu)%32))&536870880
aa=lp+QO
uv=int32(*_u8(a,uint32(aa)))
QP=lq+QO<<2
QQ=0
aC=16843009
aZ=gy&255*aC
alf= *_i32(a,uint32(aa)+28)
QR=aZ^alf
q= -2139062144
a0=2113665
lv=24
lw=240
alg= *_i32(a,uint32(aa)+24)
QS=alg^aZ
lx=28
uw=8
alh= *_i32(a,uint32(aa)+20)
QT=alh^aZ
ali= *_i32(a,uint32(aa)+16)
QU=ali^aZ
alj= *_i32(a,uint32(aa)+12)
QV=alj^aZ
alk= *_i32(a,uint32(aa)+8)
QW=alk^aZ
all= *_i32(a,uint32(aa)+4)
QX=all^aZ
alm= *_i32(a,uint32(aa))
QY=alm^aZ
QZ=(((int32(uint32((QR|q-aC|QR)&q*a0)>>(uint(lv)%32))&lw|int32(uint32((QS|q-aC|QS)&q*a0)>>(uint(lx)%32)))<<(uint(uw)%32)|int32(uint32((QT|q-aC|QT)&q*a0)>>(uint(lv)%32))&lw|int32(uint32((QU|q-aC|QU)&q*a0)>>(uint(lx)%32)))<<(uint(uw)%32)|int32(uint32((QV|q-aC|QV)&q*a0)>>(uint(lv)%32))&lw|int32(uint32((QW|q-aC|QW)&q*a0)>>(uint(lx)%32)))<<(uint(uw)%32)|int32(uint32((QX|q-aC|QX)&q*a0)>>(uint(lv)%32))&lw|int32(uint32((QY|q-aC|QY)&q*a0)>>(uint(lx)%32))
if QZ== -1{gA=QQ
goto C
}
Q0=int32(1)<<(uint(ak3)%32)
if uint32(Q0)<uint32(Z-uj){goto nX
}
Q1=uj
nY:if ak4!=0{goto nZ
}
Q2=Q1
n0:Q3=5
if uint32(Q3)<=uint32(Qn){goto n1
}
Q4=Qn
n2:ux=int32(1)<<(uint(Q4)%32)
gz=QQ
n6=base.I64_extend_i32_u(base.I32_rotr(QZ^-1,uv))
n3:Q5=(base.I32_wrap_i64(base.I64_ctz(n6))+uv)&31
if Q5!=0{goto n4
}
uy=ux
ly=gz
n5:ads=(n6-1)&n6
if ads==0{gA=ly
goto C
}
if uy!=0{ux=uy
gz=ly
n6=ads
goto n3
}
gA=ly
C:Q8=31
Q9=(uv-1)&Q8
if Q9!=0{goto n6
}
Ra=Q8
n7:uz=Ra+Q9
*_u8(a,uint32(aa))=uint8(uz)
*_u8(a,uint32(uz+aa))=uint8(gy)
Rb= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Rb+1
*_i32(a,uint32(QP+uz<<2))=Rb
if gA==0{uF=uu
goto bF
}
Rc=3
Rd=c-Rc
uA=0
du=uu
n8:uB= *_i32(a,uint32(lo+uA<<2))
uC=bH+uB
Re=3
aln= *_i32(a,uint32(uC+du-Re))
alo= *_i32(a,uint32(e+du-Re))
if aln!=alo{lA=du
goto bG
}
if uint32(Rd)<=uint32(e){goto n9
}
Rf= *_i32(a,uint32(uC))
Rg= *_i32(a,uint32(e))
if Rf==Rg{goto oa
}
dx=int32(uint32(base.I32_ctz(Rg^Rf))>>3)
bH:if uint32(dx)<=uint32(du){lA=du
goto bG
}
*_i32(a,uint32(h+8))=Z+Rc-uB
if e+dx==c{uF=dx
goto bF
}
lA=dx
bG:Rn=uA+1
if Rn!=gA{uA=Rn
du=lA
goto n8
}
uF=lA
bF:m.G0=lo+256
ac=uF
goto b
jo:Pk=0
akF=m.G0
lb=akF-256
m.G0=lb
bF= *_i32(a,uint32(b)+4)
Y=e-bF
akG= *_i32(a,uint32(b)+184)
tY= *_i32(a,uint32(b)+16)
akH= *_i32(a,uint32(b)+24)
Pl= *_i32(a,uint32(b)+196)
adp= *_i64(a,uint32(b)+80)
tZ= *_i32(a,uint32(b)+36)
lc= *_i32(a,uint32(b)+40)
ld= *_i32(a,uint32(b)+92)
akI= *_i32(a,uint32(b)+220)
if akI==Pk{goto ob
}
*_i32(a,uint32(b)+28)=Y
ar8= *_i64(a,uint32(e))
gr=base.I32_wrap_i64(int64(uint64(ar8*-3523014627193847808^adp)>>(uint(base.I64_extend_i32_u(56-tZ))%64)))
oc:akR= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=akR+gr
PM=int32(uint32(gr)>>4)&268435440
bG=lc+PM
li=int32(*_u8(a,uint32(bG)))
PN=ld+PM<<2
PO=0
gs=16843009
lj=gr&255*gs
akS= *_i32(a,uint32(bG)+12)
PP=lj^akS
aY= -2139062144
lk=2113665
PQ=24
PR=240
akT= *_i32(a,uint32(bG)+8)
PS=akT^lj
PT=28
akU= *_i32(a,uint32(bG)+4)
PU=akU^lj
akV= *_i32(a,uint32(bG))
PV=akV^lj
PW=(int32(uint32((PP|aY-gs|PP)&aY*lk)>>(uint(PQ)%32))&PR|int32(uint32((PS|aY-gs|PS)&aY*lk)>>(uint(PT)%32)))<<8|int32(uint32((PU|aY-gs|PU)&aY*lk)>>(uint(PQ)%32))&PR|int32(uint32((PV|aY-gs|PV)&aY*lk)>>(uint(PT)%32))
if PW==65535{gu=PO
goto D
}
PX=int32(1)<<(uint(akG)%32)
if uint32(PX)<uint32(Y-tY){goto od
}
PY=tY
oe:if akH!=0{goto of
}
PZ=PY
og:P0=4
if uint32(P0)<=uint32(Pl){goto oh
}
P1=Pl
oi:P2=PW^ -1
P3=15
t9=int32(1)<<(uint(P1)%32)
gt=PO
n5=base.I64_extend_i32_u(int32(int64(int32(uint32(P2&65535)>>(uint(li&P3)%32)))|int64(P2<<(uint((0-li)&P3)%32))))&65535
oj:P4=(base.I32_wrap_i64(base.I64_ctz(n5))+li)&15
if P4!=0{goto ok
}
ua=t9
ll=gt
ol:adq=(n5-1)&n5
if adq==0{gu=ll
goto D
}
if ua!=0{t9=ua
gt=ll
n5=adq
goto oj
}
gu=ll
D:P7=15
P8=(li-1)&P7
if P8!=0{goto om
}
P9=P7
on:ub=P9+P8
*_u8(a,uint32(bG))=uint8(ub)
*_u8(a,uint32(ub+bG))=uint8(gr)
Qa= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Qa+1
*_i32(a,uint32(PN+ub<<2))=Qa
if gu==0{goto oo
}
uc=3
Qb=c-uc
dp=uc
ud=0
op:ue= *_i32(a,uint32(lb+ud<<2))
uf=bF+ue
Qc=3
akW= *_i32(a,uint32(uf+dp-Qc))
akX= *_i32(a,uint32(e+dp-Qc))
if akW!=akX{ln=dp
goto bI
}
if uint32(Qb)<=uint32(e){goto oq
}
Qd= *_i32(a,uint32(uf))
Qe= *_i32(a,uint32(e))
if Qd==Qe{goto or
}
ds=int32(uint32(base.I32_ctz(Qe^Qd))>>3)
bJ:if uint32(ds)<=uint32(dp){ln=dp
goto bI
}
*_i32(a,uint32(h+8))=Y+uc-ue
if e+ds==c{ui=ds
goto bK
}
ln=ds
bI:Ql=ud+1
if Ql!=gu{dp=ln
ud=Ql
goto op
}
ui=ln
bK:m.G0=lb+256
ac=ui
goto b
ob:le=b+44
gp= *_i32(a,uint32(b)+28)
if uint32(Y-gp)<385{goto os
}
if uint32(gp)<=4294967199{goto ot
}
t2=ld
t3=lc
ou:do=Y-32
Pv=8
Pw=g+2
Px=do+bF
Py=Pw-Px+1
if uint32(Pv)<=uint32(Py){goto ov
}
Pz=Py
ow:if uint32(Px)<=uint32(Pw){goto ox
}
t4=0
oy:if uint32(do+t4)<=uint32(do){lh=do
t5=t2
t6=t3
goto bL
}
akM= *_i32(a,uint32(b)+36)
ar0= *_i64(a,uint32(b)+80)
lg=do
PA=t4
oz:ar1= *_i64(a,uint32(lg+bF))
ar2=int64(uint64(ar1*-3523014627193847808^ar0)>>(uint(base.I64_extend_i32_u(56-akM))%64))
*_u32(a,uint32(le+lg&7<<2))=uint32(ar2)
PB=1
PC=PA-PB
if PC!=0{lg=lg+PB
PA=PC
goto oz
}
lh=do
t5=t2
t6=t3
bL:if uint32(lh)<uint32(Y){goto oA
}
oB: *_i32(a,uint32(b)+28)=Y
PL=le+Y&7<<2
akQ= *_i32(a,uint32(PL))
ar6= *_i64(a,uint32(Y+bF)+8)
ar7=int64(uint64(ar6*-3523014627193847808^adp)>>(uint(base.I64_extend_i32_u(56-tZ))%64))
*_u32(a,uint32(PL))=uint32(ar7)
gr=akQ
goto oc
os:lh=gp
t5=ld
t6=lc
goto bL
ot:lf=Pk
oC:Pm=gp+lf
Pn=le+Pm&7<<2
Po= *_i32(a,uint32(Pn))
arX= *_i64(a,uint32(b)+80)
arY= *_i64(a,uint32(lf+(gp+bF+8)))
arZ=int64(uint64(arX^arY*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-tZ))%64))
*_u32(a,uint32(Pn))=uint32(arZ)
Pp=int32(uint32(Po)>>4)&268435440
t0=lc+Pp
Pq=15
akJ=int32(*_u8(a,uint32(t0)))
Pr=(akJ-1)&Pq
if Pr!=0{goto oD
}
Ps=Pq
oE:t1=Ps+Pr
*_u8(a,uint32(t0))=uint8(t1)
*_u8(a,uint32(t0+t1))=uint8(Po)
Pt=2
*_i32(a,uint32(ld+Pp<<(uint(Pt)%32)+t1<<(uint(Pt)%32)))=Pm
Pu=lf+1
if Pu!=96{lf=Pu
goto oC
}
akK= *_i32(a,uint32(b)+40)
akL= *_i32(a,uint32(b)+92)
t2=akL
t3=akK
goto ou
oD:Ps=0
goto oE
ov:Pz=Pv
goto ow
ox:t4=Pz
goto oy
oA:akN= *_i32(a,uint32(b)+4)
akO= *_i32(a,uint32(b)+36)
gq=lh
oF:PD=le+gq&7<<2
PE= *_i32(a,uint32(PD))
ar3= *_i64(a,uint32(b)+80)
ar4= *_i64(a,uint32(gq+(akN+8)))
ar5=int64(uint64(ar3^ar4*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-akO))%64))
*_u32(a,uint32(PD))=uint32(ar5)
PF=int32(uint32(PE)>>4)&268435440
t7=t6+PF
PG=15
akP=int32(*_u8(a,uint32(t7)))
PH=(akP-1)&PG
if PH!=0{goto oG
}
PI=PG
oH:t8=PI+PH
*_u8(a,uint32(t7))=uint8(t8)
*_u8(a,uint32(t8+t7))=uint8(PE)
PJ=2
*_i32(a,uint32(t5+PF<<(uint(PJ)%32)+t8<<(uint(PJ)%32)))=gq
PK=gq+1
if uint32(PK)<uint32(Y){gq=PK
goto oF
}
goto oB
oG:PI=0
goto oH
od:PY=Y-PX
goto oe
of:PZ=tY
goto og
oh:P1=P0
goto oi
ok:P5= *_i32(a,uint32(PN+P4<<2))
if uint32(P5)<uint32(PZ){gu=gt
goto D
}
*_i32(a,uint32(lb+gt<<2))=P5
P6=1
ua=t9-P6
ll=gt+P6
goto ol
om:P9=0
goto on
oo:ui=3
goto bK
bM:if uint32(c-1)<=uint32(dq){dr=dq
uh=gv
goto bN
}
akY=int32(*_u16(a,uint32(gv)))
akZ=int32(*_u16(a,uint32(dq)))
if akY!=akZ{dr=dq
uh=gv
goto bN
}
Qj=2
dr=dq+Qj
uh=gv+Qj
bN:if uint32(dr)<uint32(c){goto oI
}
Qk=dr
oJ:ds=Qk-e
goto bJ
oq:dq=e
gv=uf
goto bM
or:lm=0
oK:Qf=lm+(ue+(bF+4))
ug=lm+(g+5)
if uint32(Qb)<=uint32(ug){dq=ug
gv=Qf
goto bM
}
Qg=lm+4
Qh= *_i32(a,uint32(Qf))
Qi= *_i32(a,uint32(ug))
if Qh==Qi{lm=Qg
goto oK
}
ds=int32(uint32(base.I32_ctz(Qi^Qh))>>3)+Qg
goto bJ
oI:ak0=int32(*_u8(a,uint32(uh)))
ak1=int32(*_u8(a,uint32(dr)))
Qk=dr+base.B2i32(ak0==ak1)
goto oJ
nV:lr=b+44
gw= *_i32(a,uint32(b)+28)
if uint32(Z-gw)<385{goto oL
}
if uint32(gw)<=4294967199{goto oM
}
un=lq
uo=lp
oN:dt=Z-32
Qx=8
Qy=g+2
Qz=dt+bH
QA=Qy-Qz+1
if uint32(Qx)<=uint32(QA){goto oO
}
QB=QA
oP:if uint32(Qz)<=uint32(Qy){goto oQ
}
up=0
oR:if uint32(dt+up)<=uint32(dt){lu=dt
uq=un
ur=uo
goto bO
}
ak9= *_i32(a,uint32(b)+36)
asc= *_i64(a,uint32(b)+80)
lt=dt
QC=up
oS:asd= *_i64(a,uint32(lt+bH))
ase=int64(uint64(asd*-3523014627193847808^asc)>>(uint(base.I64_extend_i32_u(56-ak9))%64))
*_u32(a,uint32(lr+lt&7<<2))=uint32(ase)
QD=1
QE=QC-QD
if QE!=0{lt=lt+QD
QC=QE
goto oS
}
lu=dt
uq=un
ur=uo
bO:if uint32(lu)<uint32(Z){goto oT
}
oU: *_i32(a,uint32(b)+28)=Z
QN=lr+Z&7<<2
ald= *_i32(a,uint32(QN))
asi= *_i64(a,uint32(Z+bH)+8)
asj=int64(uint64(asi*-3523014627193847808^adr)>>(uint(base.I64_extend_i32_u(56-uk))%64))
*_u32(a,uint32(QN))=uint32(asj)
gy=ald
goto nW
oL:lu=gw
uq=lq
ur=lp
goto bO
oM:ls=Qm
oV:Qo=gw+ls
Qp=lr+Qo&7<<2
Qq= *_i32(a,uint32(Qp))
ar9= *_i64(a,uint32(b)+80)
asa= *_i64(a,uint32(ls+(gw+bH+8)))
asb=int64(uint64(ar9^asa*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-uk))%64))
*_u32(a,uint32(Qp))=uint32(asb)
Qr=int32(uint32(Qq)>>3)&536870880
ul=lp+Qr
Qs=31
ak6=int32(*_u8(a,uint32(ul)))
Qt=(ak6-1)&Qs
if Qt!=0{goto oW
}
Qu=Qs
oX:um=Qu+Qt
*_u8(a,uint32(ul))=uint8(um)
*_u8(a,uint32(um+ul))=uint8(Qq)
Qv=2
*_i32(a,uint32(lq+Qr<<(uint(Qv)%32)+um<<(uint(Qv)%32)))=Qo
Qw=ls+1
if Qw!=96{ls=Qw
goto oV
}
ak7= *_i32(a,uint32(b)+40)
ak8= *_i32(a,uint32(b)+92)
un=ak8
uo=ak7
goto oN
oW:Qu=0
goto oX
oO:QB=Qx
goto oP
oQ:up=QB
goto oR
oT:ala= *_i32(a,uint32(b)+4)
alb= *_i32(a,uint32(b)+36)
gx=lu
oY:QF=lr+gx&7<<2
QG= *_i32(a,uint32(QF))
asf= *_i64(a,uint32(b)+80)
asg= *_i64(a,uint32(gx+(ala+8)))
ash=int64(uint64(asf^asg*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-alb))%64))
*_u32(a,uint32(QF))=uint32(ash)
QH=int32(uint32(QG)>>3)&536870880
us=ur+QH
QI=31
alc=int32(*_u8(a,uint32(us)))
QJ=(alc-1)&QI
if QJ!=0{goto oZ
}
QK=QI
o0:ut=QK+QJ
*_u8(a,uint32(us))=uint8(ut)
*_u8(a,uint32(us+ut))=uint8(QG)
QL=2
*_i32(a,uint32(uq+QH<<(uint(QL)%32)+ut<<(uint(QL)%32)))=gx
QM=gx+1
if uint32(QM)<uint32(Z){gx=QM
goto oY
}
goto oU
oZ:QK=0
goto o0
nX:Q1=Z-Q0
goto nY
nZ:Q2=uj
goto n0
n1:Q4=Q3
goto n2
n4:Q6= *_i32(a,uint32(QP+Q5<<2))
if uint32(Q6)<uint32(Q2){gA=gz
goto C
}
*_i32(a,uint32(lo+gz<<2))=Q6
Q7=1
uy=ux-Q7
ly=gz+Q7
goto n5
n6:Ra=0
goto n7
bP:if uint32(c-1)<=uint32(dv){dw=dv
uE=gB
goto bQ
}
alp=int32(*_u16(a,uint32(gB)))
alq=int32(*_u16(a,uint32(dv)))
if alp!=alq{dw=dv
uE=gB
goto bQ
}
Rl=2
dw=dv+Rl
uE=gB+Rl
bQ:if uint32(dw)<uint32(c){goto o1
}
Rm=dw
o2:dx=Rm-e
goto bH
n9:dv=e
gB=uC
goto bP
oa:lz=0
o3:Rh=lz+(uB+(bH+4))
uD=lz+(g+5)
if uint32(Rd)<=uint32(uD){dv=uD
gB=Rh
goto bP
}
Ri=lz+4
Rj= *_i32(a,uint32(Rh))
Rk= *_i32(a,uint32(uD))
if Rj==Rk{lz=Ri
goto o3
}
dx=int32(uint32(base.I32_ctz(Rk^Rj))>>3)+Ri
goto bH
o1:alr=int32(*_u8(a,uint32(uE)))
als=int32(*_u8(a,uint32(dw)))
Rm=dw+base.B2i32(alr==als)
goto o2
jq:Rp=ab-Ro
goto jr
js:Rs=Rq
goto jt
ju:lE=b+44
gC= *_i32(a,uint32(b)+28)
if uint32(ab-gC)<385{goto o4
}
if uint32(gC)<=4294967199{goto o5
}
uK=lC
uL=lD
o6:dy=ab-32
RD=8
RE=g+2
RF=dy+bI
RG=RE-RF+1
if uint32(RD)<=uint32(RG){goto o7
}
RH=RG
o8:if uint32(RF)<=uint32(RE){goto o9
}
uM=0
pa:if uint32(dy+uM)<=uint32(dy){lH=dy
uN=uK
uO=uL
goto bR
}
alA= *_i32(a,uint32(b)+36)
aso= *_i64(a,uint32(b)+80)
lG=dy
RI=uM
pb:asp= *_i64(a,uint32(lG+bI))
asq=int64(uint64(asp*-3523014627193847808^aso)>>(uint(base.I64_extend_i32_u(56-alA))%64))
*_u32(a,uint32(lE+lG&7<<2))=uint32(asq)
RJ=1
RK=RI-RJ
if RK!=0{lG=lG+RJ
RI=RK
goto pb
}
lH=dy
uN=uK
uO=uL
bR:if uint32(lH)<uint32(ab){goto pc
}
pd: *_i32(a,uint32(b)+28)=ab
RU=lE+ab&7<<2
alE= *_i32(a,uint32(RU))
asu= *_i64(a,uint32(ab+bI)+8)
asv=int64(uint64(asu*-3523014627193847808^adt)>>(uint(base.I64_extend_i32_u(56-uH))%64))
*_u32(a,uint32(RU))=uint32(asv)
gE=alE
goto jv
o4:lH=gC
uN=lC
uO=lD
goto bR
o5:lF=0
pe:Rt=gC+lF
Ru=2
Rv=lE+Rt&7<<(uint(Ru)%32)
Rw= *_i32(a,uint32(Rv))
asl= *_i64(a,uint32(b)+80)
asm= *_i64(a,uint32(lF+(gC+bI+8)))
asn=int64(uint64(asl^asm*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-uH))%64))
*_u32(a,uint32(Rv))=uint32(asn)
Rx=int32(uint32(Rw)>>(uint(Ru)%32))&1073741760
uI=lC+Rx
Ry=63
alx=int32(*_u8(a,uint32(uI)))
Rz=(alx-1)&Ry
if Rz!=0{goto pf
}
RA=Ry
pg:uJ=RA+Rz
*_u8(a,uint32(uI))=uint8(uJ)
*_u8(a,uint32(uI+uJ))=uint8(Rw)
RB=2
*_i32(a,uint32(lD+Rx<<(uint(RB)%32)+uJ<<(uint(RB)%32)))=Rt
RC=lF+1
if RC!=96{lF=RC
goto pe
}
aly= *_i32(a,uint32(b)+92)
alz= *_i32(a,uint32(b)+40)
uK=alz
uL=aly
goto o6
pf:RA=0
goto pg
o7:RH=RD
goto o8
o9:uM=RH
goto pa
pc:alB= *_i32(a,uint32(b)+4)
alC= *_i32(a,uint32(b)+36)
gD=lH
ph:RL=2
RM=lE+gD&7<<(uint(RL)%32)
RN= *_i32(a,uint32(RM))
asr= *_i64(a,uint32(b)+80)
ass= *_i64(a,uint32(gD+(alB+8)))
ast=int64(uint64(asr^ass*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-alC))%64))
*_u32(a,uint32(RM))=uint32(ast)
RO=int32(uint32(RN)>>(uint(RL)%32))&1073741760
uP=uN+RO
RP=63
alD=int32(*_u8(a,uint32(uP)))
RQ=(alD-1)&RP
if RQ!=0{goto pi
}
RR=RP
pj:uQ=RR+RQ
*_u8(a,uint32(uP))=uint8(uQ)
*_u8(a,uint32(uP+uQ))=uint8(RN)
RS=2
*_i32(a,uint32(uO+RO<<(uint(RS)%32)+uQ<<(uint(RS)%32)))=gD
RT=gD+1
if uint32(RT)<uint32(ab){gD=RT
goto ph
}
goto pd
pi:RR=0
goto pj
jw:RV=uG
goto jx
jA:R7= *_i32(a,uint32(R4+R6<<2))
if uint32(R7)<uint32(RV){gG=gF
goto s
}
*_i32(a,uint32(lB+gF<<2))=R7
R8=1
lK=gF+R8
uU=uT-R8
goto jB
jC:Sb=0
goto jD
jE:u2=3
goto aY
bS:if uint32(c-1)<=uint32(dA){dB=dA
u1=gH
goto bT
}
alK=int32(*_u16(a,uint32(gH)))
alL=int32(*_u16(a,uint32(dA)))
if alK!=alL{dB=dA
u1=gH
goto bT
}
Sl=2
dB=dA+Sl
u1=gH+Sl
bT:if uint32(dB)<uint32(c){goto pk
}
Sm=dB
pl:dC=Sm-e
goto aX
jG:dA=e
gH=uZ
goto bS
jH:lL=0
pm:Sh=uY+(bI+4)+lL
u0=lL+(g+5)
if uint32(Sd)<=uint32(u0){dA=u0
gH=Sh
goto bS
}
Si=lL+4
Sj= *_i32(a,uint32(Sh))
Sk= *_i32(a,uint32(u0))
if Sj==Sk{lL=Si
goto pm
}
dC=int32(uint32(base.I32_ctz(Sk^Sj))>>3)+Si
goto aX
pk:alM=int32(*_u8(a,uint32(u1)))
alN=int32(*_u8(a,uint32(dB)))
Sm=dB+base.B2i32(alM==alN)
goto pl
jX:a1=0
bJ=P
a2=y
goto e
E:Sy=u4-gI
if 4294967291<uint32(Sy){a1=x
bJ=P
a2=y
goto e
}
u5=Sy+4
goto j0
bU:if uint32(aq)<=uint32(dE){dF=dE
u3=gJ
goto bV
}
alQ=int32(*_u16(a,uint32(gJ)))
alR=int32(*_u16(a,uint32(dE)))
if alQ!=alR{dF=dE
u3=gJ
goto bV
}
Sx=2
dF=dE+Sx
u3=gJ+Sx
bV:if uint32(c)<=uint32(dF){u4=dF
goto E
}
alS=int32(*_u8(a,uint32(u3)))
alT=int32(*_u8(a,uint32(dF)))
u4=dF+base.B2i32(alS==alT)
goto E
jY:dE=gI
gJ=Sq
goto bU
jZ:dD=g+10
pn:St=dD+aw
if uint32(v)<=uint32(dD){dE=dD
gJ=St
goto bU
}
Su= *_i32(a,uint32(dD))
Sv=dD+4
Sw= *_i32(a,uint32(St))
if Su==Sw{dD=Sv
goto pn
}
u4=Sv+int32(uint32(base.I32_ctz(Su^Sw))>>3)-4
goto E
j2:switch u-4{case 0:goto po
case 1:goto pp
default:}
aog=m.G0
mU=aog-256
m.G0=mU
bR= *_i32(a,uint32(b)+4)
ak=f-bR
aoh= *_i32(a,uint32(b)+184)
XH=int32(1)<<(uint(aoh)%32)
wT= *_i32(a,uint32(b)+16)
if uint32(XH)<uint32(ak-wT){goto pq
}
XI=wT
pr:aoi= *_i32(a,uint32(b)+24)
XJ=6
XK= *_i32(a,uint32(b)+196)
if uint32(XJ)<=uint32(XK){goto ps
}
XL=XK
pt:adH= *_i64(a,uint32(b)+80)
wU= *_i32(a,uint32(b)+36)
mV= *_i32(a,uint32(b)+40)
mW= *_i32(a,uint32(b)+92)
aoj= *_i32(a,uint32(b)+220)
if aoj==0{goto pu
}
*_i32(a,uint32(b)+28)=ak
as6= *_i64(a,uint32(f))
hi=base.I32_wrap_i64(int64(uint64(as6*-3523014627271114752^adH)>>(uint(base.I64_extend_i32_u(56-wU))%64)))
pv:if aoi!=0{goto pw
}
Ye=XI
px:aos= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=aos+hi
Yf=hi&255*16843009
Yg=int32(uint32(hi)>>2)&1073741760
m1=mV+Yg
w4=int32(*_u8(a,uint32(m1)))
w5=72
adI=0
py:Yh=w5+m1
aot= *_i32(a,uint32(Yh-12))
Yi=aot^Yf
m2= -2139062144
Yj=16843009
Yk=2113665
aou= *_i32(a,uint32(Yh-16))
Yl=aou^Yf
yS=base.I64_extend_i32_u(int32(uint32((Yi|m2-Yj|Yi)&m2*Yk)>>24)&240)|adI<<8|base.I64_extend_i32_u(int32(uint32((Yl|m2-Yj|Yl)&m2*Yk)>>28))
Ym=w5-8
if 11<Ym{w5=Ym
adI=yS
goto py
}
Yn=mW+Yg<<2
Yo=0
if yS== -1{hk=Yo
goto F
}
hj=Yo
od=base.I64_rotr(yS^-1,base.I64_extend_i32_u(w4))
w6=int32(1)<<(uint(XL)%32)
pz:Yp=(base.I32_wrap_i64(base.I64_ctz(od))+w4)&63
if Yp!=0{goto pA
}
m3=hj
w7=w6
pB:adJ=(od-1)&od
if adJ==0{hk=m3
goto F
}
if w7!=0{hj=m3
od=adJ
w6=w7
goto pz
}
hk=m3
F:Ys=63
Yt=(w4-1)&Ys
if Yt!=0{goto pC
}
Yu=Ys
pD:w8=Yu+Yt
*_u8(a,uint32(m1))=uint8(w8)
*_u8(a,uint32(w8+m1))=uint8(hi)
Yv= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Yv+1
*_i32(a,uint32(Yn+w8<<2))=Yv
if hk==0{goto pE
}
w9=3
Yw=c-w9
xa=0
d6=w9
pF:xb= *_i32(a,uint32(mU+xa<<2))
xc=bR+xb
Yx=3
aov= *_i32(a,uint32(xc+d6-Yx))
aow= *_i32(a,uint32(f+d6-Yx))
if aov!=aow{m5=d6
goto bW
}
if uint32(Yw)<=uint32(f){goto pG
}
Yy= *_i32(a,uint32(xc))
Yz= *_i32(a,uint32(f))
if Yy==Yz{goto pH
}
d9=int32(uint32(base.I32_ctz(Yy^Yz))>>3)
bX:if uint32(d9)<=uint32(d6){m5=d6
goto bW
}
*_i32(a,uint32(h+4))=ak+w9-xb
if f+d9==c{xf=d9
goto bY
}
m5=d9
bW:YG=xa+1
if YG!=hk{xa=YG
d6=m5
goto pF
}
xf=m5
bY:m.G0=mU+256
ap=xf
goto c
j1:switch u-4{case 0:goto pI
case 1:goto pJ
default:}
amY=m.G0
mi=amY-256
m.G0=mi
bN= *_i32(a,uint32(b)+4)
ag=f-bN
amZ= *_i32(a,uint32(b)+184)
UD=int32(1)<<(uint(amZ)%32)
vO= *_i32(a,uint32(b)+16)
if uint32(UD)<uint32(ag-vO){goto pK
}
UE=vO
pL:am0= *_i32(a,uint32(b)+24)
UF=6
UG= *_i32(a,uint32(b)+196)
if uint32(UF)<=uint32(UG){goto pM
}
UH=UG
pN:adA= *_i64(a,uint32(b)+80)
vP= *_i32(a,uint32(b)+36)
mj= *_i32(a,uint32(b)+40)
mk= *_i32(a,uint32(b)+92)
am1= *_i32(a,uint32(b)+220)
if am1==0{goto pO
}
anh= *_i32(a,uint32(f))
*_i32(a,uint32(b)+28)=ag
gZ=int32(uint32(base.I32_wrap_i64(adA)^anh*-1640531535)>>(uint(24-vP)%32))
pP:if am0!=0{goto pQ
}
Va=UE
pR:ani= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=ani+gZ
Vb=gZ&255*16843009
Vc=int32(uint32(gZ)>>2)&1073741760
mp=mj+Vc
vZ=int32(*_u8(a,uint32(mp)))
v0=72
adB=0
pS:Vd=v0+mp
anj= *_i32(a,uint32(Vd-12))
Ve=anj^Vb
mq= -2139062144
Vf=16843009
Vg=2113665
ank= *_i32(a,uint32(Vd-16))
Vh=ank^Vb
yR=base.I64_extend_i32_u(int32(uint32((Ve|mq-Vf|Ve)&mq*Vg)>>24)&240)|adB<<8|base.I64_extend_i32_u(int32(uint32((Vh|mq-Vf|Vh)&mq*Vg)>>28))
Vi=v0-8
if 11<Vi{v0=Vi
adB=yR
goto pS
}
Vj=mk+Vc<<2
Vk=0
if yR== -1{g1=Vk
goto G
}
g0=Vk
oa=base.I64_rotr(yR^-1,base.I64_extend_i32_u(vZ))
v1=int32(1)<<(uint(UH)%32)
pT:Vl=(base.I32_wrap_i64(base.I64_ctz(oa))+vZ)&63
if Vl!=0{goto pU
}
mr=g0
v2=v1
pV:adC=(oa-1)&oa
if adC==0{g1=mr
goto G
}
if v2!=0{g0=mr
oa=adC
v1=v2
goto pT
}
g1=mr
G:Vo=63
Vp=(vZ-1)&Vo
if Vp!=0{goto pW
}
Vq=Vo
pX:v3=Vq+Vp
*_u8(a,uint32(mp))=uint8(v3)
*_u8(a,uint32(v3+mp))=uint8(gZ)
Vr= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Vr+1
*_i32(a,uint32(Vj+v3<<2))=Vr
if g1==0{goto pY
}
v4=3
Vs=c-v4
v5=0
dR=v4
pZ:v6= *_i32(a,uint32(mi+v5<<2))
v7=bN+v6
Vt=3
anl= *_i32(a,uint32(v7+dR-Vt))
anm= *_i32(a,uint32(f+dR-Vt))
if anl!=anm{mt=dR
goto bZ
}
if uint32(Vs)<=uint32(f){goto p0
}
Vu= *_i32(a,uint32(v7))
Vv= *_i32(a,uint32(f))
if Vu==Vv{goto p1
}
dU=int32(uint32(base.I32_ctz(Vu^Vv))>>3)
b0:if uint32(dU)<=uint32(dR){mt=dR
goto bZ
}
*_i32(a,uint32(h+4))=ag+v4-v6
if f+dU==c{wa=dU
goto b1
}
mt=dU
bZ:VC=v5+1
if VC!=g1{v5=VC
dR=mt
goto pZ
}
wa=mt
b1:m.G0=mi+256
ap=wa
goto c
pJ:TB=0
amp=m.G0
l5=amp-256
m.G0=l5
bM= *_i32(a,uint32(b)+4)
ae=f-bM
amq= *_i32(a,uint32(b)+184)
vr= *_i32(a,uint32(b)+16)
amr= *_i32(a,uint32(b)+24)
TC= *_i32(a,uint32(b)+196)
ady= *_i64(a,uint32(b)+80)
vs= *_i32(a,uint32(b)+36)
l6= *_i32(a,uint32(b)+40)
l7= *_i32(a,uint32(b)+92)
ams= *_i32(a,uint32(b)+220)
if ams==TB{goto p2
}
amI= *_i32(a,uint32(f))
*_i32(a,uint32(b)+28)=ae
gT=int32(uint32(base.I32_wrap_i64(ady)^amI*-1640531535)>>(uint(24-vs)%32))
p3:amJ= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=amJ+gT
vC=3
T3=int32(uint32(gT)>>(uint(vC)%32))&536870880
af=l6+T3
vD=int32(*_u8(a,uint32(af)))
T4=l7+T3<<2
T5=0
aD=16843009
a4=gT&255*aD
amK= *_i32(a,uint32(af)+28)
T6=a4^amK
r= -2139062144
a5=2113665
mc=24
md=240
amL= *_i32(a,uint32(af)+24)
T7=amL^a4
me=28
vE=8
amM= *_i32(a,uint32(af)+20)
T8=amM^a4
amN= *_i32(a,uint32(af)+16)
T9=amN^a4
amO= *_i32(a,uint32(af)+12)
Ua=amO^a4
amP= *_i32(a,uint32(af)+8)
Ub=amP^a4
amQ= *_i32(a,uint32(af)+4)
Uc=amQ^a4
amR= *_i32(a,uint32(af))
Ud=amR^a4
Ue=(((int32(uint32((T6|r-aD|T6)&r*a5)>>(uint(mc)%32))&md|int32(uint32((T7|r-aD|T7)&r*a5)>>(uint(me)%32)))<<(uint(vE)%32)|int32(uint32((T8|r-aD|T8)&r*a5)>>(uint(mc)%32))&md|int32(uint32((T9|r-aD|T9)&r*a5)>>(uint(me)%32)))<<(uint(vE)%32)|int32(uint32((Ua|r-aD|Ua)&r*a5)>>(uint(mc)%32))&md|int32(uint32((Ub|r-aD|Ub)&r*a5)>>(uint(me)%32)))<<(uint(vE)%32)|int32(uint32((Uc|r-aD|Uc)&r*a5)>>(uint(mc)%32))&md|int32(uint32((Ud|r-aD|Ud)&r*a5)>>(uint(me)%32))
if Ue== -1{gV=T5
goto H
}
Uf=int32(1)<<(uint(amq)%32)
if uint32(Uf)<uint32(ae-vr){goto p4
}
Ug=vr
p5:if amr!=0{goto p6
}
Uh=Ug
p7:Ui=5
if uint32(Ui)<=uint32(TC){goto p8
}
Uj=TC
p9:vF=int32(1)<<(uint(Uj)%32)
gU=T5
n9=base.I64_extend_i32_u(base.I32_rotr(Ue^-1,vD))
qa:Uk=(base.I32_wrap_i64(base.I64_ctz(n9))+vD)&31
if Uk!=0{goto qb
}
vG=vF
mf=gU
qc:adz=(n9-1)&n9
if adz==0{gV=mf
goto H
}
if vG!=0{vF=vG
gU=mf
n9=adz
goto qa
}
gV=mf
H:Un=31
Uo=(vD-1)&Un
if Uo!=0{goto qd
}
Up=Un
qe:vH=Up+Uo
*_u8(a,uint32(af))=uint8(vH)
*_u8(a,uint32(vH+af))=uint8(gT)
Uq= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Uq+1
*_i32(a,uint32(T4+vH<<2))=Uq
if gV==0{vN=vC
goto b2
}
Ur=3
Us=c-Ur
dM=vC
vI=0
qf:vJ= *_i32(a,uint32(l5+vI<<2))
vK=bM+vJ
Ut=3
amS= *_i32(a,uint32(vK+dM-Ut))
amT= *_i32(a,uint32(f+dM-Ut))
if amS!=amT{mh=dM
goto b3
}
if uint32(Us)<=uint32(f){goto qg
}
Uu= *_i32(a,uint32(vK))
Uv= *_i32(a,uint32(f))
if Uu==Uv{goto qh
}
dP=int32(uint32(base.I32_ctz(Uv^Uu))>>3)
b4:if uint32(dP)<=uint32(dM){mh=dM
goto b3
}
*_i32(a,uint32(h+4))=ae+Ur-vJ
if f+dP==c{vN=dP
goto b2
}
mh=dP
b3:UC=vI+1
if UC!=gV{dM=mh
vI=UC
goto qf
}
vN=mh
b2:m.G0=l5+256
ap=vN
goto c
pI:Sz=0
alU=m.G0
lN=alU-256
m.G0=lN
bK= *_i32(a,uint32(b)+4)
ad=f-bK
alV= *_i32(a,uint32(b)+184)
u6= *_i32(a,uint32(b)+16)
alW= *_i32(a,uint32(b)+24)
SA= *_i32(a,uint32(b)+196)
adw= *_i64(a,uint32(b)+80)
u7= *_i32(a,uint32(b)+36)
lO= *_i32(a,uint32(b)+40)
lP= *_i32(a,uint32(b)+92)
alX= *_i32(a,uint32(b)+220)
if alX==Sz{goto qi
}
amd= *_i32(a,uint32(f))
*_i32(a,uint32(b)+28)=ad
gM=int32(uint32(base.I32_wrap_i64(adw)^amd*-1640531535)>>(uint(24-u7)%32))
qj:ame= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=ame+gM
S1=int32(uint32(gM)>>4)&268435440
bL=lO+S1
lU=int32(*_u8(a,uint32(bL)))
S2=lP+S1<<2
S3=0
gN=16843009
lV=gM&255*gN
amf= *_i32(a,uint32(bL)+12)
S4=lV^amf
a3= -2139062144
lW=2113665
S5=24
S6=240
amg= *_i32(a,uint32(bL)+8)
S7=amg^lV
S8=28
amh= *_i32(a,uint32(bL)+4)
S9=amh^lV
ami= *_i32(a,uint32(bL))
Ta=ami^lV
Tb=(int32(uint32((S4|a3-gN|S4)&a3*lW)>>(uint(S5)%32))&S6|int32(uint32((S7|a3-gN|S7)&a3*lW)>>(uint(S8)%32)))<<8|int32(uint32((S9|a3-gN|S9)&a3*lW)>>(uint(S5)%32))&S6|int32(uint32((Ta|a3-gN|Ta)&a3*lW)>>(uint(S8)%32))
if Tb==65535{gP=S3
goto I
}
Tc=int32(1)<<(uint(alV)%32)
if uint32(Tc)<uint32(ad-u6){goto qk
}
Td=u6
ql:if alW!=0{goto qm
}
Te=Td
qn:Tf=4
if uint32(Tf)<=uint32(SA){goto qo
}
Tg=SA
qp:Th=Tb^ -1
Ti=15
vh=int32(1)<<(uint(Tg)%32)
gO=S3
n8=base.I64_extend_i32_u(int32(int64(int32(uint32(Th&65535)>>(uint(lU&Ti)%32)))|int64(Th<<(uint((0-lU)&Ti)%32))))&65535
qq:Tj=(base.I32_wrap_i64(base.I64_ctz(n8))+lU)&15
if Tj!=0{goto qr
}
vi=vh
lX=gO
qs:adx=(n8-1)&n8
if adx==0{gP=lX
goto I
}
if vi!=0{vh=vi
gO=lX
n8=adx
goto qq
}
gP=lX
I:Tm=15
Tn=(lU-1)&Tm
if Tn!=0{goto qt
}
To=Tm
qu:vj=To+Tn
*_u8(a,uint32(bL))=uint8(vj)
*_u8(a,uint32(vj+bL))=uint8(gM)
Tp= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Tp+1
*_i32(a,uint32(S2+vj<<2))=Tp
if gP==0{goto qv
}
vk=3
Tq=c-vk
dH=vk
vl=0
qw:vm= *_i32(a,uint32(lN+vl<<2))
vn=bK+vm
Tr=3
amj= *_i32(a,uint32(vn+dH-Tr))
amk= *_i32(a,uint32(f+dH-Tr))
if amj!=amk{lZ=dH
goto b5
}
if uint32(Tq)<=uint32(f){goto qx
}
Ts= *_i32(a,uint32(vn))
Tt= *_i32(a,uint32(f))
if Ts==Tt{goto qy
}
dK=int32(uint32(base.I32_ctz(Tt^Ts))>>3)
b6:if uint32(dK)<=uint32(dH){lZ=dH
goto b5
}
*_i32(a,uint32(h+4))=ad+vk-vm
if f+dK==c{vq=dK
goto b7
}
lZ=dK
b5:TA=vl+1
if TA!=gP{dH=lZ
vl=TA
goto qw
}
vq=lZ
b7:m.G0=lN+256
ap=vq
goto c
qi:lQ=b+44
gK= *_i32(a,uint32(b)+28)
if uint32(ad-gK)<385{goto qz
}
if uint32(gK)<=4294967199{goto qA
}
va=lP
vb=lO
qB:dG=ad-32
SK=8
SL=g+3
SM=dG+bK
SN=SL-SM+1
if uint32(SK)<=uint32(SN){goto qC
}
SO=SN
qD:if uint32(SM)<=uint32(SL){goto qE
}
vc=0
qF:if uint32(dG+vc)<=uint32(dG){lT=dG
vd=va
ve=vb
goto b8
}
al3= *_i32(a,uint32(b)+36)
al4= *_i32(a,uint32(b)+80)
lS=dG
SP=vc
qG:al5= *_i32(a,uint32(lS+bK))
*_i32(a,uint32(lQ+lS&7<<2))=int32(uint32(al5*-1640531535^al4)>>(uint(24-al3)%32))
SQ=1
SR=SP-SQ
if SR!=0{lS=lS+SQ
SP=SR
goto qG
}
lT=dG
vd=va
ve=vb
b8:if uint32(lT)<uint32(ad){goto qH
}
qI: *_i32(a,uint32(b)+28)=ad
S0=lQ+ad&7<<2
amb= *_i32(a,uint32(S0))
amc= *_i32(a,uint32(ad+bK)+8)
*_i32(a,uint32(S0))=int32(uint32(base.I32_wrap_i64(adw)^amc*-1640531535)>>(uint(24-u7)%32))
gM=amb
goto qj
qz:lT=gK
vd=lP
ve=lO
goto b8
qA:lR=Sz
qJ:SB=gK+lR
SC=lQ+SB&7<<2
SD= *_i32(a,uint32(SC))
alY= *_i32(a,uint32(b)+80)
alZ= *_i32(a,uint32(lR+(gK+bK+8)))
*_i32(a,uint32(SC))=int32(uint32(alY^alZ*-1640531535)>>(uint(24-u7)%32))
SE=int32(uint32(SD)>>4)&268435440
u8=lO+SE
SF=15
al0=int32(*_u8(a,uint32(u8)))
SG=(al0-1)&SF
if SG!=0{goto qK
}
SH=SF
qL:u9=SH+SG
*_u8(a,uint32(u8))=uint8(u9)
*_u8(a,uint32(u8+u9))=uint8(SD)
SI=2
*_i32(a,uint32(lP+SE<<(uint(SI)%32)+u9<<(uint(SI)%32)))=SB
SJ=lR+1
if SJ!=96{lR=SJ
goto qJ
}
al1= *_i32(a,uint32(b)+40)
al2= *_i32(a,uint32(b)+92)
va=al2
vb=al1
goto qB
qK:SH=0
goto qL
qC:SO=SK
goto qD
qE:vc=SO
goto qF
qH:al6= *_i32(a,uint32(b)+4)
al7= *_i32(a,uint32(b)+36)
gL=lT
qM:SS=lQ+gL&7<<2
ST= *_i32(a,uint32(SS))
al8= *_i32(a,uint32(b)+80)
al9= *_i32(a,uint32(gL+(al6+8)))
*_i32(a,uint32(SS))=int32(uint32(al8^al9*-1640531535)>>(uint(24-al7)%32))
SU=int32(uint32(ST)>>4)&268435440
vf=ve+SU
SV=15
ama=int32(*_u8(a,uint32(vf)))
SW=(ama-1)&SV
if SW!=0{goto qN
}
SX=SV
qO:vg=SX+SW
*_u8(a,uint32(vf))=uint8(vg)
*_u8(a,uint32(vg+vf))=uint8(ST)
SY=2
*_i32(a,uint32(vd+SU<<(uint(SY)%32)+vg<<(uint(SY)%32)))=gL
SZ=gL+1
if uint32(SZ)<uint32(ad){gL=SZ
goto qM
}
goto qI
qN:SX=0
goto qO
qk:Td=ad-Tc
goto ql
qm:Te=u6
goto qn
qo:Tg=Tf
goto qp
qr:Tk= *_i32(a,uint32(S2+Tj<<2))
if uint32(Tk)<uint32(Te){gP=gO
goto I
}
*_i32(a,uint32(lN+gO<<2))=Tk
Tl=1
vi=vh-Tl
lX=gO+Tl
goto qs
qt:To=0
goto qu
qv:vq=3
goto b7
b9:if uint32(c-1)<=uint32(dI){dJ=dI
vp=gQ
goto ca
}
aml=int32(*_u16(a,uint32(gQ)))
amm=int32(*_u16(a,uint32(dI)))
if aml!=amm{dJ=dI
vp=gQ
goto ca
}
Ty=2
dJ=dI+Ty
vp=gQ+Ty
ca:if uint32(dJ)<uint32(c){goto qP
}
Tz=dJ
qQ:dK=Tz-f
goto b6
qx:dI=f
gQ=vn
goto b9
qy:lY=0
qR:Tu=lY+(vm+(bK+4))
vo=lY+(g+6)
if uint32(Tq)<=uint32(vo){dI=vo
gQ=Tu
goto b9
}
Tv=lY+4
Tw= *_i32(a,uint32(Tu))
Tx= *_i32(a,uint32(vo))
if Tw==Tx{lY=Tv
goto qR
}
dK=int32(uint32(base.I32_ctz(Tx^Tw))>>3)+Tv
goto b6
qP:amn=int32(*_u8(a,uint32(vp)))
amo=int32(*_u8(a,uint32(dJ)))
Tz=dJ+base.B2i32(amn==amo)
goto qQ
p2:l8=b+44
gR= *_i32(a,uint32(b)+28)
if uint32(ae-gR)<385{goto qS
}
if uint32(gR)<=4294967199{goto qT
}
vv=l6
vw=l7
qU:dL=ae-32
TM=8
TN=g+3
TO=dL+bM
TP=TN-TO+1
if uint32(TM)<=uint32(TP){goto qV
}
TQ=TP
qW:if uint32(TO)<=uint32(TN){goto qX
}
vx=0
qY:if uint32(dL+vx)<=uint32(dL){mb=dL
vy=vv
vz=vw
goto cb
}
amy= *_i32(a,uint32(b)+36)
amz= *_i32(a,uint32(b)+80)
ma=dL
TR=vx
qZ:amA= *_i32(a,uint32(ma+bM))
*_i32(a,uint32(l8+ma&7<<2))=int32(uint32(amA*-1640531535^amz)>>(uint(24-amy)%32))
TS=1
TT=TR-TS
if TT!=0{ma=ma+TS
TR=TT
goto qZ
}
mb=dL
vy=vv
vz=vw
cb:if uint32(mb)<uint32(ae){goto q0
}
q1: *_i32(a,uint32(b)+28)=ae
T2=l8+ae&7<<2
amG= *_i32(a,uint32(T2))
amH= *_i32(a,uint32(ae+bM)+8)
*_i32(a,uint32(T2))=int32(uint32(base.I32_wrap_i64(ady)^amH*-1640531535)>>(uint(24-vs)%32))
gT=amG
goto p3
qS:mb=gR
vy=l6
vz=l7
goto cb
qT:l9=TB
q2:TD=gR+l9
TE=l8+TD&7<<2
TF= *_i32(a,uint32(TE))
amt= *_i32(a,uint32(b)+80)
amu= *_i32(a,uint32(l9+(gR+bM+8)))
*_i32(a,uint32(TE))=int32(uint32(amt^amu*-1640531535)>>(uint(24-vs)%32))
TG=int32(uint32(TF)>>3)&536870880
vt=l6+TG
TH=31
amv=int32(*_u8(a,uint32(vt)))
TI=(amv-1)&TH
if TI!=0{goto q3
}
TJ=TH
q4:vu=TJ+TI
*_u8(a,uint32(vt))=uint8(vu)
*_u8(a,uint32(vu+vt))=uint8(TF)
TK=2
*_i32(a,uint32(l7+TG<<(uint(TK)%32)+vu<<(uint(TK)%32)))=TD
TL=l9+1
if TL!=96{l9=TL
goto q2
}
amw= *_i32(a,uint32(b)+92)
amx= *_i32(a,uint32(b)+40)
vv=amx
vw=amw
goto qU
q3:TJ=0
goto q4
qV:TQ=TM
goto qW
qX:vx=TQ
goto qY
q0:amB= *_i32(a,uint32(b)+4)
amC= *_i32(a,uint32(b)+36)
gS=mb
q5:TU=l8+gS&7<<2
TV= *_i32(a,uint32(TU))
amD= *_i32(a,uint32(b)+80)
amE= *_i32(a,uint32(gS+(amB+8)))
*_i32(a,uint32(TU))=int32(uint32(amD^amE*-1640531535)>>(uint(24-amC)%32))
TW=int32(uint32(TV)>>3)&536870880
vA=vy+TW
TX=31
amF=int32(*_u8(a,uint32(vA)))
TY=(amF-1)&TX
if TY!=0{goto q6
}
TZ=TX
q7:vB=TZ+TY
*_u8(a,uint32(vA))=uint8(vB)
*_u8(a,uint32(vB+vA))=uint8(TV)
T0=2
*_i32(a,uint32(vz+TW<<(uint(T0)%32)+vB<<(uint(T0)%32)))=gS
T1=gS+1
if uint32(T1)<uint32(ae){gS=T1
goto q5
}
goto q1
q6:TZ=0
goto q7
p4:Ug=ae-Uf
goto p5
p6:Uh=vr
goto p7
p8:Uj=Ui
goto p9
qb:Ul= *_i32(a,uint32(T4+Uk<<2))
if uint32(Ul)<uint32(Uh){gV=gU
goto H
}
*_i32(a,uint32(l5+gU<<2))=Ul
Um=1
vG=vF-Um
mf=gU+Um
goto qc
qd:Up=0
goto qe
cc:if uint32(c-1)<=uint32(dN){dO=dN
vM=gW
goto cd
}
amU=int32(*_u16(a,uint32(gW)))
amV=int32(*_u16(a,uint32(dN)))
if amU!=amV{dO=dN
vM=gW
goto cd
}
UA=2
dO=dN+UA
vM=gW+UA
cd:if uint32(dO)<uint32(c){goto q8
}
UB=dO
q9:dP=UB-f
goto b4
qg:dN=f
gW=vK
goto cc
qh:mg=0
ra:Uw=mg+(vJ+(bM+4))
vL=mg+(g+6)
if uint32(Us)<=uint32(vL){dN=vL
gW=Uw
goto cc
}
Ux=mg+4
Uy= *_i32(a,uint32(Uw))
Uz= *_i32(a,uint32(vL))
if Uy==Uz{mg=Ux
goto ra
}
dP=int32(uint32(base.I32_ctz(Uz^Uy))>>3)+Ux
goto b4
q8:amW=int32(*_u8(a,uint32(vM)))
amX=int32(*_u8(a,uint32(dO)))
UB=dO+base.B2i32(amW==amX)
goto q9
pK:UE=ag-UD
goto pL
pM:UH=UF
goto pN
pO:ml=b+44
gX= *_i32(a,uint32(b)+28)
if uint32(ag-gX)<385{goto rb
}
if uint32(gX)<=4294967199{goto rc
}
vS=mj
vT=mk
rd:dQ=ag-32
US=8
UT=g+3
UU=dQ+bN
UV=UT-UU+1
if uint32(US)<=uint32(UV){goto re
}
UW=UV
rf:if uint32(UU)<=uint32(UT){goto rg
}
vU=0
rh:if uint32(dQ+vU)<=uint32(dQ){mo=dQ
vV=vS
vW=vT
goto ce
}
am7= *_i32(a,uint32(b)+36)
am8= *_i32(a,uint32(b)+80)
mn=dQ
UX=vU
ri:am9= *_i32(a,uint32(mn+bN))
*_i32(a,uint32(ml+mn&7<<2))=int32(uint32(am9*-1640531535^am8)>>(uint(24-am7)%32))
UY=1
UZ=UX-UY
if UZ!=0{mn=mn+UY
UX=UZ
goto ri
}
mo=dQ
vV=vS
vW=vT
ce:if uint32(mo)<uint32(ag){goto rj
}
rk: *_i32(a,uint32(b)+28)=ag
U9=ml+ag&7<<2
anf= *_i32(a,uint32(U9))
ang= *_i32(a,uint32(ag+bN)+8)
*_i32(a,uint32(U9))=int32(uint32(base.I32_wrap_i64(adA)^ang*-1640531535)>>(uint(24-vP)%32))
gZ=anf
goto pP
rb:mo=gX
vV=mj
vW=mk
goto ce
rc:mm=0
rl:UI=gX+mm
UJ=2
UK=ml+UI&7<<(uint(UJ)%32)
UL= *_i32(a,uint32(UK))
am2= *_i32(a,uint32(b)+80)
am3= *_i32(a,uint32(mm+(gX+bN+8)))
*_i32(a,uint32(UK))=int32(uint32(am2^am3*-1640531535)>>(uint(24-vP)%32))
UM=int32(uint32(UL)>>(uint(UJ)%32))&1073741760
vQ=mj+UM
UN=63
am4=int32(*_u8(a,uint32(vQ)))
UO=(am4-1)&UN
if UO!=0{goto rm
}
UP=UN
rn:vR=UP+UO
*_u8(a,uint32(vQ))=uint8(vR)
*_u8(a,uint32(vQ+vR))=uint8(UL)
UQ=2
*_i32(a,uint32(mk+UM<<(uint(UQ)%32)+vR<<(uint(UQ)%32)))=UI
UR=mm+1
if UR!=96{mm=UR
goto rl
}
am5= *_i32(a,uint32(b)+92)
am6= *_i32(a,uint32(b)+40)
vS=am6
vT=am5
goto rd
rm:UP=0
goto rn
re:UW=US
goto rf
rg:vU=UW
goto rh
rj:ana= *_i32(a,uint32(b)+4)
anb= *_i32(a,uint32(b)+36)
gY=mo
ro:U0=2
U1=ml+gY&7<<(uint(U0)%32)
U2= *_i32(a,uint32(U1))
anc= *_i32(a,uint32(b)+80)
and= *_i32(a,uint32(gY+(ana+8)))
*_i32(a,uint32(U1))=int32(uint32(anc^and*-1640531535)>>(uint(24-anb)%32))
U3=int32(uint32(U2)>>(uint(U0)%32))&1073741760
vX=vV+U3
U4=63
ane=int32(*_u8(a,uint32(vX)))
U5=(ane-1)&U4
if U5!=0{goto rp
}
U6=U4
rq:vY=U6+U5
*_u8(a,uint32(vX))=uint8(vY)
*_u8(a,uint32(vX+vY))=uint8(U2)
U7=2
*_i32(a,uint32(vW+U3<<(uint(U7)%32)+vY<<(uint(U7)%32)))=gY
U8=gY+1
if uint32(U8)<uint32(ag){gY=U8
goto ro
}
goto rk
rp:U6=0
goto rq
pQ:Va=vO
goto pR
pU:Vm= *_i32(a,uint32(Vj+Vl<<2))
if uint32(Vm)<uint32(Va){g1=g0
goto G
}
*_i32(a,uint32(mi+g0<<2))=Vm
Vn=1
mr=g0+Vn
v2=v1-Vn
goto pV
pW:Vq=0
goto pX
pY:wa=3
goto b1
cf:if uint32(c-1)<=uint32(dS){dT=dS
v9=g2
goto cg
}
ann=int32(*_u16(a,uint32(g2)))
ano=int32(*_u16(a,uint32(dS)))
if ann!=ano{dT=dS
v9=g2
goto cg
}
VA=2
dT=dS+VA
v9=g2+VA
cg:if uint32(dT)<uint32(c){goto rr
}
VB=dT
rs:dU=VB-f
goto b0
p0:dS=f
g2=v7
goto cf
p1:ms=0
rt:Vw=v6+(bN+4)+ms
v8=ms+(g+6)
if uint32(Vs)<=uint32(v8){dS=v8
g2=Vw
goto cf
}
Vx=ms+4
Vy= *_i32(a,uint32(Vw))
Vz= *_i32(a,uint32(v8))
if Vy==Vz{ms=Vx
goto rt
}
dU=int32(uint32(base.I32_ctz(Vz^Vy))>>3)+Vx
goto b0
rr:anp=int32(*_u8(a,uint32(v9)))
anq=int32(*_u8(a,uint32(dT)))
VB=dT+base.B2i32(anp==anq)
goto rs
pp:WF=0
anP=m.G0
mH=anP-256
m.G0=mH
bQ= *_i32(a,uint32(b)+4)
ai=f-bQ
anQ= *_i32(a,uint32(b)+184)
ww= *_i32(a,uint32(b)+16)
anR= *_i32(a,uint32(b)+24)
WG= *_i32(a,uint32(b)+196)
adF= *_i64(a,uint32(b)+80)
wx= *_i32(a,uint32(b)+36)
mI= *_i32(a,uint32(b)+40)
mJ= *_i32(a,uint32(b)+92)
anS= *_i32(a,uint32(b)+220)
if anS==WF{goto ru
}
*_i32(a,uint32(b)+28)=ai
asU= *_i64(a,uint32(f))
hc=base.I32_wrap_i64(int64(uint64(asU*-3523014627271114752^adF)>>(uint(base.I64_extend_i32_u(56-wx))%64)))
rv:an1= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=an1+hc
wH=3
W7=int32(uint32(hc)>>(uint(wH)%32))&536870880
aj=mI+W7
wI=int32(*_u8(a,uint32(aj)))
W8=mJ+W7<<2
W9=0
aE=16843009
a7=hc&255*aE
an2= *_i32(a,uint32(aj)+28)
Xa=a7^an2
s= -2139062144
a8=2113665
mO=24
mP=240
an3= *_i32(a,uint32(aj)+24)
Xb=an3^a7
mQ=28
wJ=8
an4= *_i32(a,uint32(aj)+20)
Xc=an4^a7
an5= *_i32(a,uint32(aj)+16)
Xd=an5^a7
an6= *_i32(a,uint32(aj)+12)
Xe=an6^a7
an7= *_i32(a,uint32(aj)+8)
Xf=an7^a7
an8= *_i32(a,uint32(aj)+4)
Xg=an8^a7
an9= *_i32(a,uint32(aj))
Xh=an9^a7
Xi=(((int32(uint32((Xa|s-aE|Xa)&s*a8)>>(uint(mO)%32))&mP|int32(uint32((Xb|s-aE|Xb)&s*a8)>>(uint(mQ)%32)))<<(uint(wJ)%32)|int32(uint32((Xc|s-aE|Xc)&s*a8)>>(uint(mO)%32))&mP|int32(uint32((Xd|s-aE|Xd)&s*a8)>>(uint(mQ)%32)))<<(uint(wJ)%32)|int32(uint32((Xe|s-aE|Xe)&s*a8)>>(uint(mO)%32))&mP|int32(uint32((Xf|s-aE|Xf)&s*a8)>>(uint(mQ)%32)))<<(uint(wJ)%32)|int32(uint32((Xg|s-aE|Xg)&s*a8)>>(uint(mO)%32))&mP|int32(uint32((Xh|s-aE|Xh)&s*a8)>>(uint(mQ)%32))
if Xi== -1{he=W9
goto J
}
Xj=int32(1)<<(uint(anQ)%32)
if uint32(Xj)<uint32(ai-ww){goto rw
}
Xk=ww
rx:if anR!=0{goto ry
}
Xl=Xk
rz:Xm=5
if uint32(Xm)<=uint32(WG){goto rA
}
Xn=WG
rB:wK=int32(1)<<(uint(Xn)%32)
hd=W9
oc=base.I64_extend_i32_u(base.I32_rotr(Xi^-1,wI))
rC:Xo=(base.I32_wrap_i64(base.I64_ctz(oc))+wI)&31
if Xo!=0{goto rD
}
wL=wK
mR=hd
rE:adG=(oc-1)&oc
if adG==0{he=mR
goto J
}
if wL!=0{wK=wL
hd=mR
oc=adG
goto rC
}
he=mR
J:Xr=31
Xs=(wI-1)&Xr
if Xs!=0{goto rF
}
Xt=Xr
rG:wM=Xt+Xs
*_u8(a,uint32(aj))=uint8(wM)
*_u8(a,uint32(wM+aj))=uint8(hc)
Xu= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Xu+1
*_i32(a,uint32(W8+wM<<2))=Xu
if he==0{wS=wH
goto ch
}
Xv=3
Xw=c-Xv
wN=0
d1=wH
rH:wO= *_i32(a,uint32(mH+wN<<2))
wP=bQ+wO
Xx=3
aoa= *_i32(a,uint32(wP+d1-Xx))
aob= *_i32(a,uint32(f+d1-Xx))
if aoa!=aob{mT=d1
goto ci
}
if uint32(Xw)<=uint32(f){goto rI
}
Xy= *_i32(a,uint32(wP))
Xz= *_i32(a,uint32(f))
if Xy==Xz{goto rJ
}
d4=int32(uint32(base.I32_ctz(Xz^Xy))>>3)
cj:if uint32(d4)<=uint32(d1){mT=d1
goto ci
}
*_i32(a,uint32(h+4))=ai+Xv-wO
if f+d4==c{wS=d4
goto ch
}
mT=d4
ci:XG=wN+1
if XG!=he{wN=XG
d1=mT
goto rH
}
wS=mT
ch:m.G0=mH+256
ap=wS
goto c
po:VD=0
anr=m.G0
mu=anr-256
m.G0=mu
bO= *_i32(a,uint32(b)+4)
ah=f-bO
ans= *_i32(a,uint32(b)+184)
wb= *_i32(a,uint32(b)+16)
ant= *_i32(a,uint32(b)+24)
VE= *_i32(a,uint32(b)+196)
adD= *_i64(a,uint32(b)+80)
wc= *_i32(a,uint32(b)+36)
mv= *_i32(a,uint32(b)+40)
mw= *_i32(a,uint32(b)+92)
anu= *_i32(a,uint32(b)+220)
if anu==VD{goto rK
}
*_i32(a,uint32(b)+28)=ah
asI= *_i64(a,uint32(f))
g5=base.I32_wrap_i64(int64(uint64(asI*-3523014627271114752^adD)>>(uint(base.I64_extend_i32_u(56-wc))%64)))
rL:anE= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=anE+g5
V5=int32(uint32(g5)>>4)&268435440
bP=mv+V5
mB=int32(*_u8(a,uint32(bP)))
V6=mw+V5<<2
V7=0
g6=16843009
mC=g5&255*g6
anF= *_i32(a,uint32(bP)+12)
V8=mC^anF
a6= -2139062144
mD=2113665
V9=24
Wa=240
anG= *_i32(a,uint32(bP)+8)
Wb=anG^mC
Wc=28
anH= *_i32(a,uint32(bP)+4)
Wd=anH^mC
anI= *_i32(a,uint32(bP))
We=anI^mC
Wf=(int32(uint32((V8|a6-g6|V8)&a6*mD)>>(uint(V9)%32))&Wa|int32(uint32((Wb|a6-g6|Wb)&a6*mD)>>(uint(Wc)%32)))<<8|int32(uint32((Wd|a6-g6|Wd)&a6*mD)>>(uint(V9)%32))&Wa|int32(uint32((We|a6-g6|We)&a6*mD)>>(uint(Wc)%32))
if Wf==65535{g8=V7
goto K
}
Wg=int32(1)<<(uint(ans)%32)
if uint32(Wg)<uint32(ah-wb){goto rM
}
Wh=wb
rN:if ant!=0{goto rO
}
Wi=Wh
rP:Wj=4
if uint32(Wj)<=uint32(VE){goto rQ
}
Wk=VE
rR:Wl=Wf^ -1
Wm=15
wm=int32(1)<<(uint(Wk)%32)
g7=V7
ob=base.I64_extend_i32_u(int32(int64(int32(uint32(Wl&65535)>>(uint(mB&Wm)%32)))|int64(Wl<<(uint((0-mB)&Wm)%32))))&65535
rS:Wn=(base.I32_wrap_i64(base.I64_ctz(ob))+mB)&15
if Wn!=0{goto rT
}
wn=wm
mE=g7
rU:adE=(ob-1)&ob
if adE==0{g8=mE
goto K
}
if wn!=0{wm=wn
g7=mE
ob=adE
goto rS
}
g8=mE
K:Wq=15
Wr=(mB-1)&Wq
if Wr!=0{goto rV
}
Ws=Wq
rW:wo=Ws+Wr
*_u8(a,uint32(bP))=uint8(wo)
*_u8(a,uint32(wo+bP))=uint8(g5)
Wt= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Wt+1
*_i32(a,uint32(V6+wo<<2))=Wt
if g8==0{goto rX
}
wp=3
Wu=c-wp
dW=wp
wq=0
rY:wr= *_i32(a,uint32(mu+wq<<2))
ws=bO+wr
Wv=3
anJ= *_i32(a,uint32(ws+dW-Wv))
anK= *_i32(a,uint32(f+dW-Wv))
if anJ!=anK{mG=dW
goto ck
}
if uint32(Wu)<=uint32(f){goto rZ
}
Ww= *_i32(a,uint32(ws))
Wx= *_i32(a,uint32(f))
if Ww==Wx{goto r0
}
dZ=int32(uint32(base.I32_ctz(Wx^Ww))>>3)
cl:if uint32(dZ)<=uint32(dW){mG=dW
goto ck
}
*_i32(a,uint32(h+4))=ah+wp-wr
if f+dZ==c{wv=dZ
goto cm
}
mG=dZ
ck:WE=wq+1
if WE!=g8{dW=mG
wq=WE
goto rY
}
wv=mG
cm:m.G0=mu+256
ap=wv
goto c
rK:mx=b+44
g3= *_i32(a,uint32(b)+28)
if uint32(ah-g3)<385{goto r1
}
if uint32(g3)<=4294967199{goto r2
}
wf=mw
wg=mv
r3:dV=ah-32
VO=8
VP=g+3
VQ=dV+bO
VR=VP-VQ+1
if uint32(VO)<=uint32(VR){goto r4
}
VS=VR
r5:if uint32(VQ)<=uint32(VP){goto r6
}
wh=0
r7:if uint32(dV+wh)<=uint32(dV){mA=dV
wi=wf
wj=wg
goto cn
}
anz= *_i32(a,uint32(b)+36)
asA= *_i64(a,uint32(b)+80)
mz=dV
VT=wh
r8:asB= *_i64(a,uint32(mz+bO))
asC=int64(uint64(asB*-3523014627271114752^asA)>>(uint(base.I64_extend_i32_u(56-anz))%64))
*_u32(a,uint32(mx+mz&7<<2))=uint32(asC)
VU=1
VV=VT-VU
if VV!=0{mz=mz+VU
VT=VV
goto r8
}
mA=dV
wi=wf
wj=wg
cn:if uint32(mA)<uint32(ah){goto r9
}
sa: *_i32(a,uint32(b)+28)=ah
V4=mx+ah&7<<2
anD= *_i32(a,uint32(V4))
asG= *_i64(a,uint32(ah+bO)+8)
asH=int64(uint64(asG*-3523014627271114752^adD)>>(uint(base.I64_extend_i32_u(56-wc))%64))
*_u32(a,uint32(V4))=uint32(asH)
g5=anD
goto rL
r1:mA=g3
wi=mw
wj=mv
goto cn
r2:my=VD
sb:VF=g3+my
VG=mx+VF&7<<2
VH= *_i32(a,uint32(VG))
asx= *_i64(a,uint32(b)+80)
asy= *_i64(a,uint32(my+(g3+bO+8)))
asz=int64(uint64(asx^asy*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-wc))%64))
*_u32(a,uint32(VG))=uint32(asz)
VI=int32(uint32(VH)>>4)&268435440
wd=mv+VI
VJ=15
anv=int32(*_u8(a,uint32(wd)))
VK=(anv-1)&VJ
if VK!=0{goto sc
}
VL=VJ
sd:we=VL+VK
*_u8(a,uint32(wd))=uint8(we)
*_u8(a,uint32(wd+we))=uint8(VH)
VM=2
*_i32(a,uint32(mw+VI<<(uint(VM)%32)+we<<(uint(VM)%32)))=VF
VN=my+1
if VN!=96{my=VN
goto sb
}
anw= *_i32(a,uint32(b)+40)
anx= *_i32(a,uint32(b)+92)
wf=anx
wg=anw
goto r3
sc:VL=0
goto sd
r4:VS=VO
goto r5
r6:wh=VS
goto r7
r9:anA= *_i32(a,uint32(b)+4)
anB= *_i32(a,uint32(b)+36)
g4=mA
se:VW=mx+g4&7<<2
VX= *_i32(a,uint32(VW))
asD= *_i64(a,uint32(b)+80)
asE= *_i64(a,uint32(g4+(anA+8)))
asF=int64(uint64(asD^asE*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-anB))%64))
*_u32(a,uint32(VW))=uint32(asF)
VY=int32(uint32(VX)>>4)&268435440
wk=wj+VY
VZ=15
anC=int32(*_u8(a,uint32(wk)))
V0=(anC-1)&VZ
if V0!=0{goto sf
}
V1=VZ
sg:wl=V1+V0
*_u8(a,uint32(wk))=uint8(wl)
*_u8(a,uint32(wl+wk))=uint8(VX)
V2=2
*_i32(a,uint32(wi+VY<<(uint(V2)%32)+wl<<(uint(V2)%32)))=g4
V3=g4+1
if uint32(V3)<uint32(ah){g4=V3
goto se
}
goto sa
sf:V1=0
goto sg
rM:Wh=ah-Wg
goto rN
rO:Wi=wb
goto rP
rQ:Wk=Wj
goto rR
rT:Wo= *_i32(a,uint32(V6+Wn<<2))
if uint32(Wo)<uint32(Wi){g8=g7
goto K
}
*_i32(a,uint32(mu+g7<<2))=Wo
Wp=1
wn=wm-Wp
mE=g7+Wp
goto rU
rV:Ws=0
goto rW
rX:wv=3
goto cm
co:if uint32(c-1)<=uint32(dX){dY=dX
wu=g9
goto cp
}
anL=int32(*_u16(a,uint32(g9)))
anM=int32(*_u16(a,uint32(dX)))
if anL!=anM{dY=dX
wu=g9
goto cp
}
WC=2
dY=dX+WC
wu=g9+WC
cp:if uint32(dY)<uint32(c){goto sh
}
WD=dY
si:dZ=WD-f
goto cl
rZ:dX=f
g9=ws
goto co
r0:mF=0
sj:Wy=mF+(wr+(bO+4))
wt=mF+(g+6)
if uint32(Wu)<=uint32(wt){dX=wt
g9=Wy
goto co
}
Wz=mF+4
WA= *_i32(a,uint32(Wy))
WB= *_i32(a,uint32(wt))
if WA==WB{mF=Wz
goto sj
}
dZ=int32(uint32(base.I32_ctz(WB^WA))>>3)+Wz
goto cl
sh:anN=int32(*_u8(a,uint32(wu)))
anO=int32(*_u8(a,uint32(dY)))
WD=dY+base.B2i32(anN==anO)
goto si
ru:mK=b+44
ha= *_i32(a,uint32(b)+28)
if uint32(ai-ha)<385{goto sk
}
if uint32(ha)<=4294967199{goto sl
}
wA=mJ
wB=mI
sm:d0=ai-32
WQ=8
WR=g+3
WS=d0+bQ
WT=WR-WS+1
if uint32(WQ)<=uint32(WT){goto sn
}
WU=WT
so:if uint32(WS)<=uint32(WR){goto sp
}
wC=0
sq:if uint32(d0+wC)<=uint32(d0){mN=d0
wD=wA
wE=wB
goto cq
}
anW= *_i32(a,uint32(b)+36)
asM= *_i64(a,uint32(b)+80)
mM=d0
WV=wC
sr:asN= *_i64(a,uint32(mM+bQ))
asO=int64(uint64(asN*-3523014627271114752^asM)>>(uint(base.I64_extend_i32_u(56-anW))%64))
*_u32(a,uint32(mK+mM&7<<2))=uint32(asO)
WW=1
WX=WV-WW
if WX!=0{mM=mM+WW
WV=WX
goto sr
}
mN=d0
wD=wA
wE=wB
cq:if uint32(mN)<uint32(ai){goto ss
}
st: *_i32(a,uint32(b)+28)=ai
W6=mK+ai&7<<2
an0= *_i32(a,uint32(W6))
asS= *_i64(a,uint32(ai+bQ)+8)
asT=int64(uint64(asS*-3523014627271114752^adF)>>(uint(base.I64_extend_i32_u(56-wx))%64))
*_u32(a,uint32(W6))=uint32(asT)
hc=an0
goto rv
sk:mN=ha
wD=mJ
wE=mI
goto cq
sl:mL=WF
su:WH=ha+mL
WI=mK+WH&7<<2
WJ= *_i32(a,uint32(WI))
asJ= *_i64(a,uint32(b)+80)
asK= *_i64(a,uint32(mL+(ha+bQ+8)))
asL=int64(uint64(asJ^asK*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-wx))%64))
*_u32(a,uint32(WI))=uint32(asL)
WK=int32(uint32(WJ)>>3)&536870880
wy=mI+WK
WL=31
anT=int32(*_u8(a,uint32(wy)))
WM=(anT-1)&WL
if WM!=0{goto sv
}
WN=WL
sw:wz=WN+WM
*_u8(a,uint32(wy))=uint8(wz)
*_u8(a,uint32(wz+wy))=uint8(WJ)
WO=2
*_i32(a,uint32(mJ+WK<<(uint(WO)%32)+wz<<(uint(WO)%32)))=WH
WP=mL+1
if WP!=96{mL=WP
goto su
}
anU= *_i32(a,uint32(b)+40)
anV= *_i32(a,uint32(b)+92)
wA=anV
wB=anU
goto sm
sv:WN=0
goto sw
sn:WU=WQ
goto so
sp:wC=WU
goto sq
ss:anX= *_i32(a,uint32(b)+4)
anY= *_i32(a,uint32(b)+36)
hb=mN
sx:WY=mK+hb&7<<2
WZ= *_i32(a,uint32(WY))
asP= *_i64(a,uint32(b)+80)
asQ= *_i64(a,uint32(hb+(anX+8)))
asR=int64(uint64(asP^asQ*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-anY))%64))
*_u32(a,uint32(WY))=uint32(asR)
W0=int32(uint32(WZ)>>3)&536870880
wF=wE+W0
W1=31
anZ=int32(*_u8(a,uint32(wF)))
W2=(anZ-1)&W1
if W2!=0{goto sy
}
W3=W1
sz:wG=W3+W2
*_u8(a,uint32(wF))=uint8(wG)
*_u8(a,uint32(wF+wG))=uint8(WZ)
W4=2
*_i32(a,uint32(wD+W0<<(uint(W4)%32)+wG<<(uint(W4)%32)))=hb
W5=hb+1
if uint32(W5)<uint32(ai){hb=W5
goto sx
}
goto st
sy:W3=0
goto sz
rw:Xk=ai-Xj
goto rx
ry:Xl=ww
goto rz
rA:Xn=Xm
goto rB
rD:Xp= *_i32(a,uint32(W8+Xo<<2))
if uint32(Xp)<uint32(Xl){he=hd
goto J
}
*_i32(a,uint32(mH+hd<<2))=Xp
Xq=1
wL=wK-Xq
mR=hd+Xq
goto rE
rF:Xt=0
goto rG
cr:if uint32(c-1)<=uint32(d2){d3=d2
wR=hf
goto cs
}
aoc=int32(*_u16(a,uint32(hf)))
aod=int32(*_u16(a,uint32(d2)))
if aoc!=aod{d3=d2
wR=hf
goto cs
}
XE=2
d3=d2+XE
wR=hf+XE
cs:if uint32(d3)<uint32(c){goto sA
}
XF=d3
sB:d4=XF-f
goto cj
rI:d2=f
hf=wP
goto cr
rJ:mS=0
sC:XA=mS+(wO+(bQ+4))
wQ=mS+(g+6)
if uint32(Xw)<=uint32(wQ){d2=wQ
hf=XA
goto cr
}
XB=mS+4
XC= *_i32(a,uint32(XA))
XD= *_i32(a,uint32(wQ))
if XC==XD{mS=XB
goto sC
}
d4=int32(uint32(base.I32_ctz(XD^XC))>>3)+XB
goto cj
sA:aoe=int32(*_u8(a,uint32(wR)))
aof=int32(*_u8(a,uint32(d3)))
XF=d3+base.B2i32(aoe==aof)
goto sB
pq:XI=ak-XH
goto pr
ps:XL=XJ
goto pt
pu:mX=b+44
hg= *_i32(a,uint32(b)+28)
if uint32(ak-hg)<385{goto sD
}
if uint32(hg)<=4294967199{goto sE
}
wX=mV
wY=mW
sF:d5=ak-32
XW=8
XX=g+3
XY=d5+bR
XZ=XX-XY+1
if uint32(XW)<=uint32(XZ){goto sG
}
X0=XZ
sH:if uint32(XY)<=uint32(XX){goto sI
}
wZ=0
sJ:if uint32(d5+wZ)<=uint32(d5){m0=d5
w0=wX
w1=wY
goto ct
}
aon= *_i32(a,uint32(b)+36)
asY= *_i64(a,uint32(b)+80)
mZ=d5
X1=wZ
sK:asZ= *_i64(a,uint32(mZ+bR))
as0=int64(uint64(asZ*-3523014627271114752^asY)>>(uint(base.I64_extend_i32_u(56-aon))%64))
*_u32(a,uint32(mX+mZ&7<<2))=uint32(as0)
X2=1
X3=X1-X2
if X3!=0{mZ=mZ+X2
X1=X3
goto sK
}
m0=d5
w0=wX
w1=wY
ct:if uint32(m0)<uint32(ak){goto sL
}
sM: *_i32(a,uint32(b)+28)=ak
Yd=mX+ak&7<<2
aor= *_i32(a,uint32(Yd))
as4= *_i64(a,uint32(ak+bR)+8)
as5=int64(uint64(as4*-3523014627271114752^adH)>>(uint(base.I64_extend_i32_u(56-wU))%64))
*_u32(a,uint32(Yd))=uint32(as5)
hi=aor
goto pv
sD:m0=hg
w0=mV
w1=mW
goto ct
sE:mY=0
sN:XM=hg+mY
XN=2
XO=mX+XM&7<<(uint(XN)%32)
XP= *_i32(a,uint32(XO))
asV= *_i64(a,uint32(b)+80)
asW= *_i64(a,uint32(mY+(hg+bR+8)))
asX=int64(uint64(asV^asW*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-wU))%64))
*_u32(a,uint32(XO))=uint32(asX)
XQ=int32(uint32(XP)>>(uint(XN)%32))&1073741760
wV=mV+XQ
XR=63
aok=int32(*_u8(a,uint32(wV)))
XS=(aok-1)&XR
if XS!=0{goto sO
}
XT=XR
sP:wW=XT+XS
*_u8(a,uint32(wV))=uint8(wW)
*_u8(a,uint32(wV+wW))=uint8(XP)
XU=2
*_i32(a,uint32(mW+XQ<<(uint(XU)%32)+wW<<(uint(XU)%32)))=XM
XV=mY+1
if XV!=96{mY=XV
goto sN
}
aol= *_i32(a,uint32(b)+92)
aom= *_i32(a,uint32(b)+40)
wX=aom
wY=aol
goto sF
sO:XT=0
goto sP
sG:X0=XW
goto sH
sI:wZ=X0
goto sJ
sL:aoo= *_i32(a,uint32(b)+4)
aop= *_i32(a,uint32(b)+36)
hh=m0
sQ:X4=2
X5=mX+hh&7<<(uint(X4)%32)
X6= *_i32(a,uint32(X5))
as1= *_i64(a,uint32(b)+80)
as2= *_i64(a,uint32(hh+(aoo+8)))
as3=int64(uint64(as1^as2*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-aop))%64))
*_u32(a,uint32(X5))=uint32(as3)
X7=int32(uint32(X6)>>(uint(X4)%32))&1073741760
w2=w0+X7
X8=63
aoq=int32(*_u8(a,uint32(w2)))
X9=(aoq-1)&X8
if X9!=0{goto sR
}
Ya=X8
sS:w3=Ya+X9
*_u8(a,uint32(w2))=uint8(w3)
*_u8(a,uint32(w2+w3))=uint8(X6)
Yb=2
*_i32(a,uint32(w1+X7<<(uint(Yb)%32)+w3<<(uint(Yb)%32)))=hh
Yc=hh+1
if uint32(Yc)<uint32(ak){hh=Yc
goto sQ
}
goto sM
sR:Ya=0
goto sS
pw:Ye=wT
goto px
pA:Yq= *_i32(a,uint32(Yn+Yp<<2))
if uint32(Yq)<uint32(Ye){hk=hj
goto F
}
*_i32(a,uint32(mU+hj<<2))=Yq
Yr=1
m3=hj+Yr
w7=w6-Yr
goto pB
pC:Yu=0
goto pD
pE:xf=3
goto bY
cu:if uint32(c-1)<=uint32(d7){d8=d7
xe=hl
goto cv
}
aox=int32(*_u16(a,uint32(hl)))
aoy=int32(*_u16(a,uint32(d7)))
if aox!=aoy{d8=d7
xe=hl
goto cv
}
YE=2
d8=d7+YE
xe=hl+YE
cv:if uint32(d8)<uint32(c){goto sT
}
YF=d8
sU:d9=YF-f
goto bX
pG:d7=f
hl=xc
goto cu
pH:m4=0
sV:YA=xb+(bR+4)+m4
xd=m4+(g+6)
if uint32(Yw)<=uint32(xd){d7=xd
hl=YA
goto cu
}
YB=m4+4
YC= *_i32(a,uint32(YA))
YD= *_i32(a,uint32(xd))
if YC==YD{m4=YB
goto sV
}
d9=int32(uint32(base.I32_ctz(YD^YC))>>3)+YB
goto bX
sT:aoz=int32(*_u8(a,uint32(xe)))
aoA=int32(*_u8(a,uint32(d8)))
YF=d8+base.B2i32(aoz==aoA)
goto sU
j4:ZJ=0
aoY=m.G0
nj=aoY-256
m.G0=nj
bU= *_i32(a,uint32(b)+4)
am=f-bU
aoZ= *_i32(a,uint32(b)+184)
xB= *_i32(a,uint32(b)+16)
ao0= *_i32(a,uint32(b)+24)
ZK= *_i32(a,uint32(b)+196)
adM= *_i64(a,uint32(b)+80)
xC= *_i32(a,uint32(b)+36)
nk= *_i32(a,uint32(b)+40)
nl= *_i32(a,uint32(b)+92)
ao1= *_i32(a,uint32(b)+220)
if ao1==ZJ{goto sW
}
*_i32(a,uint32(b)+28)=am
atu= *_i64(a,uint32(f))
hv=base.I32_wrap_i64(int64(uint64(atu*-3523014627193847808^adM)>>(uint(base.I64_extend_i32_u(56-xC))%64)))
sX:apa= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=apa+hv
xM=3
aab=int32(uint32(hv)>>(uint(xM)%32))&536870880
an=nk+aab
xN=int32(*_u8(a,uint32(an)))
aac=nl+aab<<2
aad=0
aF=16843009
ba=hv&255*aF
apb= *_i32(a,uint32(an)+28)
aae=ba^apb
t= -2139062144
bb=2113665
nq=24
nr=240
apc= *_i32(a,uint32(an)+24)
aaf=apc^ba
ns=28
xO=8
apd= *_i32(a,uint32(an)+20)
aag=apd^ba
ape= *_i32(a,uint32(an)+16)
aah=ape^ba
apf= *_i32(a,uint32(an)+12)
aai=apf^ba
apg= *_i32(a,uint32(an)+8)
aaj=apg^ba
aph= *_i32(a,uint32(an)+4)
aak=aph^ba
api= *_i32(a,uint32(an))
aal=api^ba
aam=(((int32(uint32((aae|t-aF|aae)&t*bb)>>(uint(nq)%32))&nr|int32(uint32((aaf|t-aF|aaf)&t*bb)>>(uint(ns)%32)))<<(uint(xO)%32)|int32(uint32((aag|t-aF|aag)&t*bb)>>(uint(nq)%32))&nr|int32(uint32((aah|t-aF|aah)&t*bb)>>(uint(ns)%32)))<<(uint(xO)%32)|int32(uint32((aai|t-aF|aai)&t*bb)>>(uint(nq)%32))&nr|int32(uint32((aaj|t-aF|aaj)&t*bb)>>(uint(ns)%32)))<<(uint(xO)%32)|int32(uint32((aak|t-aF|aak)&t*bb)>>(uint(nq)%32))&nr|int32(uint32((aal|t-aF|aal)&t*bb)>>(uint(ns)%32))
if aam== -1{hx=aad
goto L
}
aan=int32(1)<<(uint(aoZ)%32)
if uint32(aan)<uint32(am-xB){goto sY
}
aao=xB
sZ:if ao0!=0{goto s0
}
aap=aao
s1:aaq=5
if uint32(aaq)<=uint32(ZK){goto s2
}
aar=ZK
s3:xP=int32(1)<<(uint(aar)%32)
hw=aad
of=base.I64_extend_i32_u(base.I32_rotr(aam^-1,xN))
s4:aas=(base.I32_wrap_i64(base.I64_ctz(of))+xN)&31
if aas!=0{goto s5
}
xQ=xP
nt=hw
s6:adN=(of-1)&of
if adN==0{hx=nt
goto L
}
if xQ!=0{xP=xQ
hw=nt
of=adN
goto s4
}
hx=nt
L:aav=31
aaw=(xN-1)&aav
if aaw!=0{goto s7
}
aax=aav
s8:xR=aax+aaw
*_u8(a,uint32(an))=uint8(xR)
*_u8(a,uint32(xR+an))=uint8(hv)
aay= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=aay+1
*_i32(a,uint32(aac+xR<<2))=aay
if hx==0{xX=xM
goto cw
}
aaz=3
aaA=c-aaz
xS=0
eg=xM
s9:xT= *_i32(a,uint32(nj+xS<<2))
xU=bU+xT
aaB=3
apj= *_i32(a,uint32(xU+eg-aaB))
apk= *_i32(a,uint32(f+eg-aaB))
if apj!=apk{nv=eg
goto cx
}
if uint32(aaA)<=uint32(f){goto ta
}
aaC= *_i32(a,uint32(xU))
aaD= *_i32(a,uint32(f))
if aaC==aaD{goto tb
}
ej=int32(uint32(base.I32_ctz(aaD^aaC))>>3)
cy:if uint32(ej)<=uint32(eg){nv=eg
goto cx
}
*_i32(a,uint32(h+4))=am+aaz-xT
if f+ej==c{xX=ej
goto cw
}
nv=ej
cx:aaK=xS+1
if aaK!=hx{xS=aaK
eg=nv
goto s9
}
xX=nv
cw:m.G0=nj+256
ap=xX
goto c
j3:YH=0
aoB=m.G0
m6=aoB-256
m.G0=m6
bS= *_i32(a,uint32(b)+4)
al=f-bS
aoC= *_i32(a,uint32(b)+184)
xg= *_i32(a,uint32(b)+16)
aoD= *_i32(a,uint32(b)+24)
YI= *_i32(a,uint32(b)+196)
adK= *_i64(a,uint32(b)+80)
xh= *_i32(a,uint32(b)+36)
m7= *_i32(a,uint32(b)+40)
m8= *_i32(a,uint32(b)+92)
aoE= *_i32(a,uint32(b)+220)
if aoE==YH{goto tc
}
*_i32(a,uint32(b)+28)=al
ati= *_i64(a,uint32(f))
ho=base.I32_wrap_i64(int64(uint64(ati*-3523014627193847808^adK)>>(uint(base.I64_extend_i32_u(56-xh))%64)))
td:aoN= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=aoN+ho
Y9=int32(uint32(ho)>>4)&268435440
bT=m7+Y9
nd=int32(*_u8(a,uint32(bT)))
Za=m8+Y9<<2
Zb=0
hp=16843009
ne=ho&255*hp
aoO= *_i32(a,uint32(bT)+12)
Zc=ne^aoO
a9= -2139062144
nf=2113665
Zd=24
Ze=240
aoP= *_i32(a,uint32(bT)+8)
Zf=aoP^ne
Zg=28
aoQ= *_i32(a,uint32(bT)+4)
Zh=aoQ^ne
aoR= *_i32(a,uint32(bT))
Zi=aoR^ne
Zj=(int32(uint32((Zc|a9-hp|Zc)&a9*nf)>>(uint(Zd)%32))&Ze|int32(uint32((Zf|a9-hp|Zf)&a9*nf)>>(uint(Zg)%32)))<<8|int32(uint32((Zh|a9-hp|Zh)&a9*nf)>>(uint(Zd)%32))&Ze|int32(uint32((Zi|a9-hp|Zi)&a9*nf)>>(uint(Zg)%32))
if Zj==65535{hr=Zb
goto M
}
Zk=int32(1)<<(uint(aoC)%32)
if uint32(Zk)<uint32(al-xg){goto te
}
Zl=xg
tf:if aoD!=0{goto tg
}
Zm=Zl
th:Zn=4
if uint32(Zn)<=uint32(YI){goto ti
}
Zo=YI
tj:Zp=Zj^ -1
Zq=15
xr=int32(1)<<(uint(Zo)%32)
hq=Zb
oe=base.I64_extend_i32_u(int32(int64(int32(uint32(Zp&65535)>>(uint(nd&Zq)%32)))|int64(Zp<<(uint((0-nd)&Zq)%32))))&65535
tk:Zr=(base.I32_wrap_i64(base.I64_ctz(oe))+nd)&15
if Zr!=0{goto tl
}
xs=xr
ng=hq
tm:adL=(oe-1)&oe
if adL==0{hr=ng
goto M
}
if xs!=0{xr=xs
hq=ng
oe=adL
goto tk
}
hr=ng
M:Zu=15
Zv=(nd-1)&Zu
if Zv!=0{goto tn
}
Zw=Zu
to:xt=Zw+Zv
*_u8(a,uint32(bT))=uint8(xt)
*_u8(a,uint32(xt+bT))=uint8(ho)
Zx= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=Zx+1
*_i32(a,uint32(Za+xt<<2))=Zx
if hr==0{goto tp
}
xu=3
Zy=c-xu
eb=xu
xv=0
tq:xw= *_i32(a,uint32(m6+xv<<2))
xx=bS+xw
Zz=3
aoS= *_i32(a,uint32(xx+eb-Zz))
aoT= *_i32(a,uint32(f+eb-Zz))
if aoS!=aoT{ni=eb
goto cz
}
if uint32(Zy)<=uint32(f){goto tr
}
ZA= *_i32(a,uint32(xx))
ZB= *_i32(a,uint32(f))
if ZA==ZB{goto ts
}
ee=int32(uint32(base.I32_ctz(ZB^ZA))>>3)
cA:if uint32(ee)<=uint32(eb){ni=eb
goto cz
}
*_i32(a,uint32(h+4))=al+xu-xw
if f+ee==c{xA=ee
goto cB
}
ni=ee
cz:ZI=xv+1
if ZI!=hr{eb=ni
xv=ZI
goto tq
}
xA=ni
cB:m.G0=m6+256
ap=xA
goto c
tc:m9=b+44
hm= *_i32(a,uint32(b)+28)
if uint32(al-hm)<385{goto tt
}
if uint32(hm)<=4294967199{goto tu
}
xk=m8
xl=m7
tv:ea=al-32
YS=8
YT=g+3
YU=ea+bS
YV=YT-YU+1
if uint32(YS)<=uint32(YV){goto tw
}
YW=YV
tx:if uint32(YU)<=uint32(YT){goto ty
}
xm=0
tz:if uint32(ea+xm)<=uint32(ea){nc=ea
xn=xk
xo=xl
goto cC
}
aoI= *_i32(a,uint32(b)+36)
ata= *_i64(a,uint32(b)+80)
nb=ea
YX=xm
tA:atb= *_i64(a,uint32(nb+bS))
atc=int64(uint64(atb*-3523014627193847808^ata)>>(uint(base.I64_extend_i32_u(56-aoI))%64))
*_u32(a,uint32(m9+nb&7<<2))=uint32(atc)
YY=1
YZ=YX-YY
if YZ!=0{nb=nb+YY
YX=YZ
goto tA
}
nc=ea
xn=xk
xo=xl
cC:if uint32(nc)<uint32(al){goto tB
}
tC: *_i32(a,uint32(b)+28)=al
Y8=m9+al&7<<2
aoM= *_i32(a,uint32(Y8))
atg= *_i64(a,uint32(al+bS)+8)
ath=int64(uint64(atg*-3523014627193847808^adK)>>(uint(base.I64_extend_i32_u(56-xh))%64))
*_u32(a,uint32(Y8))=uint32(ath)
ho=aoM
goto td
tt:nc=hm
xn=m8
xo=m7
goto cC
tu:na=YH
tD:YJ=hm+na
YK=m9+YJ&7<<2
YL= *_i32(a,uint32(YK))
as7= *_i64(a,uint32(b)+80)
as8= *_i64(a,uint32(na+(hm+bS+8)))
as9=int64(uint64(as7^as8*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-xh))%64))
*_u32(a,uint32(YK))=uint32(as9)
YM=int32(uint32(YL)>>4)&268435440
xi=m7+YM
YN=15
aoF=int32(*_u8(a,uint32(xi)))
YO=(aoF-1)&YN
if YO!=0{goto tE
}
YP=YN
tF:xj=YP+YO
*_u8(a,uint32(xi))=uint8(xj)
*_u8(a,uint32(xi+xj))=uint8(YL)
YQ=2
*_i32(a,uint32(m8+YM<<(uint(YQ)%32)+xj<<(uint(YQ)%32)))=YJ
YR=na+1
if YR!=96{na=YR
goto tD
}
aoG= *_i32(a,uint32(b)+40)
aoH= *_i32(a,uint32(b)+92)
xk=aoH
xl=aoG
goto tv
tE:YP=0
goto tF
tw:YW=YS
goto tx
ty:xm=YW
goto tz
tB:aoJ= *_i32(a,uint32(b)+4)
aoK= *_i32(a,uint32(b)+36)
hn=nc
tG:Y0=m9+hn&7<<2
Y1= *_i32(a,uint32(Y0))
atd= *_i64(a,uint32(b)+80)
ate= *_i64(a,uint32(hn+(aoJ+8)))
atf=int64(uint64(atd^ate*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-aoK))%64))
*_u32(a,uint32(Y0))=uint32(atf)
Y2=int32(uint32(Y1)>>4)&268435440
xp=xo+Y2
Y3=15
aoL=int32(*_u8(a,uint32(xp)))
Y4=(aoL-1)&Y3
if Y4!=0{goto tH
}
Y5=Y3
tI:xq=Y5+Y4
*_u8(a,uint32(xp))=uint8(xq)
*_u8(a,uint32(xq+xp))=uint8(Y1)
Y6=2
*_i32(a,uint32(xn+Y2<<(uint(Y6)%32)+xq<<(uint(Y6)%32)))=hn
Y7=hn+1
if uint32(Y7)<uint32(al){hn=Y7
goto tG
}
goto tC
tH:Y5=0
goto tI
te:Zl=al-Zk
goto tf
tg:Zm=xg
goto th
ti:Zo=Zn
goto tj
tl:Zs= *_i32(a,uint32(Za+Zr<<2))
if uint32(Zs)<uint32(Zm){hr=hq
goto M
}
*_i32(a,uint32(m6+hq<<2))=Zs
Zt=1
xs=xr-Zt
ng=hq+Zt
goto tm
tn:Zw=0
goto to
tp:xA=3
goto cB
cD:if uint32(c-1)<=uint32(ec){ed=ec
xz=hs
goto cE
}
aoU=int32(*_u16(a,uint32(hs)))
aoV=int32(*_u16(a,uint32(ec)))
if aoU!=aoV{ed=ec
xz=hs
goto cE
}
ZG=2
ed=ec+ZG
xz=hs+ZG
cE:if uint32(ed)<uint32(c){goto tJ
}
ZH=ed
tK:ee=ZH-f
goto cA
tr:ec=f
hs=xx
goto cD
ts:nh=0
tL:ZC=nh+(xw+(bS+4))
xy=nh+(g+6)
if uint32(Zy)<=uint32(xy){ec=xy
hs=ZC
goto cD
}
ZD=nh+4
ZE= *_i32(a,uint32(ZC))
ZF= *_i32(a,uint32(xy))
if ZE==ZF{nh=ZD
goto tL
}
ee=int32(uint32(base.I32_ctz(ZF^ZE))>>3)+ZD
goto cA
tJ:aoW=int32(*_u8(a,uint32(xz)))
aoX=int32(*_u8(a,uint32(ed)))
ZH=ed+base.B2i32(aoW==aoX)
goto tK
sW:nm=b+44
ht= *_i32(a,uint32(b)+28)
if uint32(am-ht)<385{goto tM
}
if uint32(ht)<=4294967199{goto tN
}
xF=nl
xG=nk
tO:ef=am-32
ZU=8
ZV=g+3
ZW=ef+bU
ZX=ZV-ZW+1
if uint32(ZU)<=uint32(ZX){goto tP
}
ZY=ZX
tQ:if uint32(ZW)<=uint32(ZV){goto tR
}
xH=0
tS:if uint32(ef+xH)<=uint32(ef){np=ef
xI=xF
xJ=xG
goto cF
}
ao5= *_i32(a,uint32(b)+36)
atm= *_i64(a,uint32(b)+80)
no=ef
ZZ=xH
tT:atn= *_i64(a,uint32(no+bU))
ato=int64(uint64(atn*-3523014627193847808^atm)>>(uint(base.I64_extend_i32_u(56-ao5))%64))
*_u32(a,uint32(nm+no&7<<2))=uint32(ato)
Z0=1
Z1=ZZ-Z0
if Z1!=0{no=no+Z0
ZZ=Z1
goto tT
}
np=ef
xI=xF
xJ=xG
cF:if uint32(np)<uint32(am){goto tU
}
tV: *_i32(a,uint32(b)+28)=am
aaa=nm+am&7<<2
ao9= *_i32(a,uint32(aaa))
ats= *_i64(a,uint32(am+bU)+8)
att=int64(uint64(ats*-3523014627193847808^adM)>>(uint(base.I64_extend_i32_u(56-xC))%64))
*_u32(a,uint32(aaa))=uint32(att)
hv=ao9
goto sX
tM:np=ht
xI=nl
xJ=nk
goto cF
tN:nn=ZJ
tW:ZL=ht+nn
ZM=nm+ZL&7<<2
ZN= *_i32(a,uint32(ZM))
atj= *_i64(a,uint32(b)+80)
atk= *_i64(a,uint32(nn+(ht+bU+8)))
atl=int64(uint64(atj^atk*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-xC))%64))
*_u32(a,uint32(ZM))=uint32(atl)
ZO=int32(uint32(ZN)>>3)&536870880
xD=nk+ZO
ZP=31
ao2=int32(*_u8(a,uint32(xD)))
ZQ=(ao2-1)&ZP
if ZQ!=0{goto tX
}
ZR=ZP
tY:xE=ZR+ZQ
*_u8(a,uint32(xD))=uint8(xE)
*_u8(a,uint32(xE+xD))=uint8(ZN)
ZS=2
*_i32(a,uint32(nl+ZO<<(uint(ZS)%32)+xE<<(uint(ZS)%32)))=ZL
ZT=nn+1
if ZT!=96{nn=ZT
goto tW
}
ao3= *_i32(a,uint32(b)+40)
ao4= *_i32(a,uint32(b)+92)
xF=ao4
xG=ao3
goto tO
tX:ZR=0
goto tY
tP:ZY=ZU
goto tQ
tR:xH=ZY
goto tS
tU:ao6= *_i32(a,uint32(b)+4)
ao7= *_i32(a,uint32(b)+36)
hu=np
tZ:Z2=nm+hu&7<<2
Z3= *_i32(a,uint32(Z2))
atp= *_i64(a,uint32(b)+80)
atq= *_i64(a,uint32(hu+(ao6+8)))
atr=int64(uint64(atp^atq*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-ao7))%64))
*_u32(a,uint32(Z2))=uint32(atr)
Z4=int32(uint32(Z3)>>3)&536870880
xK=xJ+Z4
Z5=31
ao8=int32(*_u8(a,uint32(xK)))
Z6=(ao8-1)&Z5
if Z6!=0{goto t0
}
Z7=Z5
t1:xL=Z7+Z6
*_u8(a,uint32(xK))=uint8(xL)
*_u8(a,uint32(xK+xL))=uint8(Z3)
Z8=2
*_i32(a,uint32(xI+Z4<<(uint(Z8)%32)+xL<<(uint(Z8)%32)))=hu
Z9=hu+1
if uint32(Z9)<uint32(am){hu=Z9
goto tZ
}
goto tV
t0:Z7=0
goto t1
sY:aao=am-aan
goto sZ
s0:aap=xB
goto s1
s2:aar=aaq
goto s3
s5:aat= *_i32(a,uint32(aac+aas<<2))
if uint32(aat)<uint32(aap){hx=hw
goto L
}
*_i32(a,uint32(nj+hw<<2))=aat
aau=1
xQ=xP-aau
nt=hw+aau
goto s6
s7:aax=0
goto s8
cG:if uint32(c-1)<=uint32(eh){ei=eh
xW=hy
goto cH
}
apl=int32(*_u16(a,uint32(hy)))
apm=int32(*_u16(a,uint32(eh)))
if apl!=apm{ei=eh
xW=hy
goto cH
}
aaI=2
ei=eh+aaI
xW=hy+aaI
cH:if uint32(ei)<uint32(c){goto t2
}
aaJ=ei
t3:ej=aaJ-f
goto cy
ta:eh=f
hy=xU
goto cG
tb:nu=0
t4:aaE=nu+(xT+(bU+4))
xV=nu+(g+6)
if uint32(aaA)<=uint32(xV){eh=xV
hy=aaE
goto cG
}
aaF=nu+4
aaG= *_i32(a,uint32(aaE))
aaH= *_i32(a,uint32(xV))
if aaG==aaH{nu=aaF
goto t4
}
ej=int32(uint32(base.I32_ctz(aaH^aaG))>>3)+aaF
goto cy
t2:apn=int32(*_u8(a,uint32(xW)))
apo=int32(*_u8(a,uint32(ei)))
aaJ=ei+base.B2i32(apn==apo)
goto t3
j5:aaM=ao-aaL
goto j6
j7:aaP=aaN
goto j8
j9:nz=b+44
hz= *_i32(a,uint32(b)+28)
if uint32(ao-hz)<385{goto t5
}
if uint32(hz)<=4294967199{goto t6
}
x2=nx
x3=ny
t7:ek=ao-32
aa0=8
aa1=g+3
aa2=ek+bV
aa3=aa1-aa2+1
if uint32(aa0)<=uint32(aa3){goto t8
}
aa4=aa3
t9:if uint32(aa2)<=uint32(aa1){goto ua
}
x4=0
ub:if uint32(ek+x4)<=uint32(ek){nC=ek
x5=x2
x6=x3
goto cI
}
apw= *_i32(a,uint32(b)+36)
aty= *_i64(a,uint32(b)+80)
nB=ek
aa5=x4
uc:atz= *_i64(a,uint32(nB+bV))
atA=int64(uint64(atz*-3523014627193847808^aty)>>(uint(base.I64_extend_i32_u(56-apw))%64))
*_u32(a,uint32(nz+nB&7<<2))=uint32(atA)
aa6=1
aa7=aa5-aa6
if aa7!=0{nB=nB+aa6
aa5=aa7
goto uc
}
nC=ek
x5=x2
x6=x3
cI:if uint32(nC)<uint32(ao){goto ud
}
ue: *_i32(a,uint32(b)+28)=ao
abh=nz+ao&7<<2
apA= *_i32(a,uint32(abh))
atE= *_i64(a,uint32(ao+bV)+8)
atF=int64(uint64(atE*-3523014627193847808^adO)>>(uint(base.I64_extend_i32_u(56-xZ))%64))
*_u32(a,uint32(abh))=uint32(atF)
hB=apA
goto ka
t5:nC=hz
x5=nx
x6=ny
goto cI
t6:nA=0
uf:aaQ=hz+nA
aaR=2
aaS=nz+aaQ&7<<(uint(aaR)%32)
aaT= *_i32(a,uint32(aaS))
atv= *_i64(a,uint32(b)+80)
atw= *_i64(a,uint32(nA+(hz+bV+8)))
atx=int64(uint64(atv^atw*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-xZ))%64))
*_u32(a,uint32(aaS))=uint32(atx)
aaU=int32(uint32(aaT)>>(uint(aaR)%32))&1073741760
x0=nx+aaU
aaV=63
apt=int32(*_u8(a,uint32(x0)))
aaW=(apt-1)&aaV
if aaW!=0{goto ug
}
aaX=aaV
uh:x1=aaX+aaW
*_u8(a,uint32(x0))=uint8(x1)
*_u8(a,uint32(x0+x1))=uint8(aaT)
aaY=2
*_i32(a,uint32(ny+aaU<<(uint(aaY)%32)+x1<<(uint(aaY)%32)))=aaQ
aaZ=nA+1
if aaZ!=96{nA=aaZ
goto uf
}
apu= *_i32(a,uint32(b)+92)
apv= *_i32(a,uint32(b)+40)
x2=apv
x3=apu
goto t7
ug:aaX=0
goto uh
t8:aa4=aa0
goto t9
ua:x4=aa4
goto ub
ud:apx= *_i32(a,uint32(b)+4)
apy= *_i32(a,uint32(b)+36)
hA=nC
ui:aa8=2
aa9=nz+hA&7<<(uint(aa8)%32)
aba= *_i32(a,uint32(aa9))
atB= *_i64(a,uint32(b)+80)
atC= *_i64(a,uint32(hA+(apx+8)))
atD=int64(uint64(atB^atC*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-apy))%64))
*_u32(a,uint32(aa9))=uint32(atD)
abb=int32(uint32(aba)>>(uint(aa8)%32))&1073741760
x7=x5+abb
abc=63
apz=int32(*_u8(a,uint32(x7)))
abd=(apz-1)&abc
if abd!=0{goto uj
}
abe=abc
uk:x8=abe+abd
*_u8(a,uint32(x7))=uint8(x8)
*_u8(a,uint32(x7+x8))=uint8(aba)
abf=2
*_i32(a,uint32(x6+abb<<(uint(abf)%32)+x8<<(uint(abf)%32)))=hA
abg=hA+1
if uint32(abg)<uint32(ao){hA=abg
goto ui
}
goto ue
uj:abe=0
goto uk
kb:abi=xY
goto kc
kf:abu= *_i32(a,uint32(abr+abt<<2))
if uint32(abu)<uint32(abi){hD=hC
goto v
}
*_i32(a,uint32(nw+hC<<2))=abu
abv=1
nF=hC+abv
yc=yb-abv
goto kg
kh:aby=0
goto ki
kj:yk=3
goto a4
cJ:if uint32(c-1)<=uint32(em){en=em
yj=hE
goto cK
}
apG=int32(*_u16(a,uint32(hE)))
apH=int32(*_u16(a,uint32(em)))
if apG!=apH{en=em
yj=hE
goto cK
}
abI=2
en=em+abI
yj=hE+abI
cK:if uint32(en)<uint32(c){goto ul
}
abJ=en
um:eo=abJ-f
goto a3
kl:em=f
hE=yh
goto cJ
km:nG=0
un:abE=yg+(bV+4)+nG
yi=nG+(g+6)
if uint32(abA)<=uint32(yi){em=yi
hE=abE
goto cJ
}
abF=nG+4
abG= *_i32(a,uint32(abE))
abH= *_i32(a,uint32(yi))
if abG==abH{nG=abF
goto un
}
eo=int32(uint32(base.I32_ctz(abH^abG))>>3)+abF
goto a3
ul:apI=int32(*_u8(a,uint32(yj)))
apJ=int32(*_u8(a,uint32(en)))
abJ=en+base.B2i32(apI==apJ)
goto um
jJ:bd=ar
nJ=oq
yp=bc
yq=au
goto jO
jK:hH=ar
hI=bc
goto h
jL:hH=ar
hI=bc
goto h
jN:hH=nI
hI=yn
goto h
cL:apX= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+12)=apX+bW
apY= *_i32(a,uint32(i)+4)
bY=apY
goto j
jP:atH= *_i64(a,uint32(j))
atI= *_i64(a,uint32(j)+8)
*_i64(a,uint32(bX)+8)=atI
*_i64(a,uint32(bX))=atH
if uint32(bW)<17{goto cL
}
atJ= *_i64(a,uint32(j)+16)
nK= *_i32(a,uint32(i)+12)
atK= *_i64(a,uint32(j)+24)
*_i64(a,uint32(nK)+24)=atK
*_i64(a,uint32(nK)+16)=atJ
if uint32(bW)<33{goto cL
}
hJ=j+48
ep=nK+32
uo:abO=16
abP=hJ-abO
atL= *_i64(a,uint32(abP))
atM= *_i64(a,uint32(abP)+8)
*_i64(a,uint32(ep)+8)=atM
*_i64(a,uint32(ep))=atL
atN= *_i64(a,uint32(hJ))
atO= *_i64(a,uint32(hJ)+8)
*_i64(a,uint32(ep+24))=atO
*_i64(a,uint32(ep+abO))=atN
abQ=32
abR=ep+abQ
if uint32(abR)<uint32(nK+bW){hJ=hJ+abQ
ep=abR
goto uo
}
goto t
jQ:atP= *_i64(a,uint32(j))
atQ= *_i64(a,uint32(j)+8)
*_i64(a,uint32(bX)+8)=atQ
*_i64(a,uint32(bX))=atP
abS=B-j
abT=bX+abS
if 17<=uint32(abS){goto up
}
uq:er=B
yr=abT
goto jR
up:hK=j+32
eq=bX+16
ur:abU=16
abV=hK-abU
atR= *_i64(a,uint32(abV))
atS= *_i64(a,uint32(abV)+8)
*_i64(a,uint32(eq)+8)=atS
*_i64(a,uint32(eq))=atR
atT= *_i64(a,uint32(hK))
atU= *_i64(a,uint32(hK)+8)
*_i64(a,uint32(eq+24))=atU
*_i64(a,uint32(eq+abU))=atT
abW=32
abX=eq+abW
if uint32(abX)<uint32(abT){hK=hK+abW
eq=abX
goto ur
}
goto uq
jS:ab3=yr
ab4=er
goto jU
dW: *_i32(a,uint32(i)+36)=2
apZ= *_i32(a,uint32(i))
*_i32(a,uint32(i)+40)=(bY-apZ)>>3
goto dX
dY:nL= *_i32(a,uint32(b)+28)
ach=8
aci=nL+aH
acj=bg-aci
if uint32(ach)<=uint32(acj){goto us
}
ack=acj
ut:if uint32(aci)<=uint32(z){goto uu
}
yw=0
uv:if uint32(nL)<uint32(nL+yw){goto uw
}
ux: *_i32(a,uint32(b)+220)=0
goto dZ
us:ack=ach
goto ut
uu:yw=ack
goto uv
uw:acl= *_i32(a,uint32(b)+36)
adR=base.I64_extend_i32_u(56-acl)
yU= *_i64(a,uint32(b)+80)
acm=yw
nM=nL
uy:yx=nM+aH
switch bf-5{case 0:goto uz
case 1:goto uA
default:}
ap1= *_i32(a,uint32(yx))
yy=int32(uint32(ap1*-1640531535^base.I32_wrap_i64(yU))>>(uint(24-acl)%32))
cM: *_i32(a,uint32(bh+nM&7<<2))=yy
acn=1
aco=acm-acn
if aco!=0{acm=aco
nM=nM+acn
goto uy
}
goto ux
uA:atW= *_i64(a,uint32(yx))
yy=base.I32_wrap_i64(int64(uint64(atW*-3523014627193847808^yU)>>(uint(adR)%64)))
goto cM
uz:atV= *_i64(a,uint32(yx))
yy=base.I32_wrap_i64(int64(uint64(atV*-3523014627271114752^yU)>>(uint(adR)%64)))
goto cM
V:hO=b
hP=i
ex=b0
ey=nN
ez=nN
eA=c
eB=h
eC=yq
hQ=v
hR=u
eD=z
eE=nJ
hS=aH
hT=B
eF=b1
hU=aq
eG=b2
eH=b3
hV=av
hW=aI
eI=b4
hX=bf
hY=bg
hZ=bh
goto f
d1:hO=b
hP=i
ex=b0
ey=A
ez=A
eA=c
eB=h
eC=es
hQ=v
hR=u
eD=z
eE=bZ
hS=aH
hT=B
eF=b1
hU=aq
eG=b2
eH=b3
hV=av
hW=aI
eI=b4
hX=bf
hY=bg
hZ=bh
goto f
d3:nO=int32(uint32(base.I32_ctz(acr^acs))>>3)
goto W
cN:if uint32(aq)<=uint32(et){eu=et
yE=hN
goto cO
}
ap4=int32(*_u16(a,uint32(hN)))
ap5=int32(*_u16(a,uint32(et)))
if ap4!=ap5{eu=et
yE=hN
goto cO
}
acz=2
eu=et+acz
yE=hN+acz
cO:if uint32(eu)<uint32(c){goto uB
}
acA=eu
uC:nO=acA-hL
goto W
d2:et=hL
hN=acq
goto cN
d5:acy=A+hM+8
et=acy
hN=acy+yD
goto cN
uB:ap6=int32(*_u8(a,uint32(yE)))
ap7=int32(*_u8(a,uint32(eu)))
acA=eu+base.B2i32(ap6==ap7)
goto uC
d6:atX= *_i64(a,uint32(A))
acB= *_i32(a,uint32(i)+12)
atY= *_i64(a,uint32(A)+8)
*_i64(a,uint32(acB)+8)=atY
*_i64(a,uint32(acB))=atX
ap8= *_i32(a,uint32(i)+4)
ev=ap8
goto d7
d8: *_i32(a,uint32(i)+36)=2
aqa= *_i32(a,uint32(i))
*_i32(a,uint32(i)+40)=(ev-aqa)>>3
goto d9
ea:hO=b
hP=i
ex=b0
ey=ew
ez=ew
eA=c
eB=h
eC=bZ
hQ=v
hR=u
eD=z
eE=es
hS=aH
hT=B
eF=b1
hU=aq
eG=b2
eH=b3
hV=av
hW=aI
eI=b4
hX=bf
hY=bg
hZ=bh
goto f
c9:acK=yH
goto da
db:acL=nP
goto dc
dd:yJ=acI
goto de
df:acM=yH
goto dg
dh:acN=acM
goto di
dj:acO=yG
goto dk
}
func Fn16028(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cE,cF,cG,cH,cI,cJ,cK,aa,cL,cM,aR,u,cN,cO,cP,ab int32
var b,ac,j,cQ,q,cR,C,cS,cT,aS,aT,cU,cV,cW,cX,cY int32
var aU,aV,cZ,c0,c1,c2,aW,ad,c3,c4,aX,c5,c6,c7,c8,aY int32
var aZ,c9,da,db,dc,a0,dd,a1,a2,a3,a4,de,df,r,dg,dh int32
var di,a5,a6,dj,dk,dl,dm,dn,a7,a8,do,dp,dq,dr,a9,ae int32
var ds,dt,ba,du,dv,dw,dx,bb,bc,dy,dz,dA,dB,dC,dD,dE int32
var dF,dG,dH,bd,dI,dJ,dK,dL,be,bf,dM,dN,bg,D,dO,bh int32
var dP,dQ,dR,dS,af,dT,bi,dU,dV,ag,dW,dX,dY,dZ,d0,d1 int32
var d2,d3,ah,d4,d5,bj,bk,bl,bm,bn,bo,d6,d7,d8,d9,bp int32
var ea,eb,ec,ed,ee,ef,eg,eh,ai,E,ei,ej,ek,el,aj,ak int32
var bq,al,br,em,en,am,bs,bt,an,bu,v,bv,ao,bw,eo,ap int32
var ep,eq,er,bx,es,by,et,eu,bz,aq,bA,ev,ew,ar,bB,bC int32
var ex,bD,ey,ez,eA,bE,eB,eC,bF,eD,eE,eF,F,eG,s,eH int32
var G,eI,bG,bH,as,eJ,eK,eL,eM,eN,eO,at,bI,bJ,eP,bK int32
var bL,bM,H,eQ,eR,w,eS,eT,t,eU,eV,bN,bO,au,eW,eX int32
var eY,eZ,e0,e1,av,bP,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb int32
var fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,fm,aw,fn,fo,fp,fq int32
var bQ,bR,fr,fs,k,ft,fu,fv,fw,fx,l,n,fy,fz,fA,fB int32
var fC,fD,fE,fF,fG,fH,fI,I,J,g,fJ,c,fK,K,fL,fM int32
var bS,fN,ax,L,bT,fO,x,fP,bU,fQ,fR,bV,ay,fS,fT,bW int32
var fU,az,fV,bX,y,fW,bY,aA,fX,fY,aB,fZ,f0,bZ,N,O int32
var f1,f2,f3,P,Q,f,f4,d,f5,R,f6,f7,b0,f8,aC,S int32
var b1,f9,z,ga,b2,gb,gc,b3,aD,gd,ge,b4,b5,b6,gf,T int32
var gg,b7,A,gh,b8,aE,gi,gj,aF,gk,gl,U,b9,ca,gm,V int32
var gn,gp,cb,W,cc,B,aG,gq,gr,gs,X,gt,gu,gv,gw,gx int32
var gy,cd,ce,e,cf,gz,gA,gB,gC,aH,gD,gE,cg,Y,gF,aI int32
var gG,gH,aJ,ch,ci,aK,cj,gI,gJ,aL,ck,gK,cl,cm,gL,cn int32
var gM,gN,gO,gP,gQ,co,gR,aM,gS,gT,gU,cp,gV,gW,cq,aN int32
var cr,gX,gY,aO,cs,ct,gZ,cu,g0,g1,g2,cv,g3,g4,g5,g6 int32
var cw,cx,g7,Z,g8,g9,cy,aP,cz,ha,hb,aQ,cA,hc,cB,cC int32
var hd,he,hf,hg,hh,cD,hi,hj,hk,hl,hm,h,i,hn int32
var o,p int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cW,c1,c7,dl,dq,dw,dD,dG,dK,ec,ek,ey,eE,eN,e0,e3
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=e6,e9,fc,ff,fi,fl,fp,fw,fF,gv,gP,g0,g5,he,hl
cE=m.G0
cF=m.G4
if cE-cF<65536{goto z
}
cG=m.G0
m.G0=cG-32
if l1==0{goto A
}
ab=1
b= *_i32(a,uint32(l1)+12)
if b==0{h=ab
goto c
}
ac= *_i32(a,uint32(b))
switch ac-1{case 0:goto B
case 1:goto C
default:case 5:goto D
case 6:goto E
case 7:goto F
case 13:goto G
case 16:h=ab
goto c
}
switch ac-1{case 0,3:ce=8718872
goto H
case 1:goto I
case 2,8,9,10,11,12,18,19,20:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 7:goto N
case 13:goto O
case 14:goto P
case 15:goto Q
case 16:goto R
case 17:goto S
case 21:goto T
case 22:goto U
case 23:goto V
case 24:goto W
case 25:goto X
default:}
switch ac-2000{case 0:goto Y
case 1:goto Z
default:}
J:ce=8486425
H:e=ce
b:cf=e
aa:gz=Fn15578(m,9716496)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
gB=Fn15592(m,gz,8799381)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
aH=Fn15592(m,gB,9822789)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
gE= *_i32(a,uint32(l0))
switch gE-1{case 0:goto ab
case 1:cg=1818
goto m
default:}
ac:aI=0
if aH==aI{h=aI
goto c
}
gG= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[gG].(func(*base.Module,int32))(m,aH)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
h=aI
c:i=h
d:hn=m.G0
m.G0=hn+32
return i
z:base.Wasm_trap_unreachable()
for{}
A:cH=Fn15578(m,9716496)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=Fn15592(m,cH,9259900)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
aa=Fn15592(m,cJ,9822789)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(l0))
switch cM-1{case 0:goto ad
case 1:aR=1818
goto n
default:}
ae:if aa==0{h=1
goto c
}
cO= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[cO].(func(*base.Module,int32))(m,aa)
a=m.M
cP=m.ExcPending
if cP==0{i=1
goto d
}
a:return 0
n:u=0
Fn15894(m,l0,2,aR,u,u,aa,8799504,u,u,u)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto ae
ad:aR=3069
goto n
o:g7= *_i32(a,uint32(l0)+64)
Z=Fn15775(m,g7,cw,0)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
*_i32(a,uint32(l0)+76)=Z
g9= *_i32(a,uint32(l1)+12)
cy= *_i32(a,uint32(g9)+12)
if cy==0{goto af
}
aP=cy
cz=1
ag:ha=Fn16028(m,l0,aP)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if ha!=0{goto ah
}
aQ=0
ai:cA= *_i32(a,uint32(aP)+8)
if cA!=0{aP=cA
cz=aQ
goto ag
}
hc= *_i32(a,uint32(cx))
cB=aQ
cC=hc
aj:hd= *_i32(a,uint32(l0)+64)
he=Fn15775(m,hd,cC,Z)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
hg= *_i32(a,uint32(l0)+64)
hh= *_i32(a,uint32(l0)+76)
cD=Fn15775(m,hg,hh,0)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
*_i32(a,uint32(l0)+76)=cD
hj= *_i32(a,uint32(l1)+16)
if hj!=0{h=cB
goto c
}
hk= *_i32(a,uint32(l0)+64)
hl=Fn15775(m,hk,Z,cD)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
i=1
goto d
ak:if aj<2{cw=v
cx=bu
goto o
}
co=0
gR= *_i32(a,uint32(l0)+64)
aM=Fn15775(m,gR,v,co)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
*_i32(a,uint32(l0)+76)=aM
gT= *_i32(a,uint32(l0)+64)
gU= *_i32(a,uint32(l1)+16)
cp=Fn15776(m,gT,gU-1,1073741824)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
gW= *_i32(a,uint32(l1)+12)
cq= *_i32(a,uint32(gW)+12)
if cq!=0{goto al
}
ct=0
am:gZ= *_i32(a,uint32(l0)+64)
cu= *_i32(a,uint32(l0)+76)
g0=Fn15777(m,gZ,cu,aM,cp)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2= *_i32(a,uint32(l0)+64)
cv=Fn15778(m,g2,cu,0,cp)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
*_i32(a,uint32(l0)+76)=cv
if ct!=0{h=co
goto c
}
g4= *_i32(a,uint32(l0)+64)
g5=Fn15775(m,g4,aM,cv)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
i=1
goto d
p:ci= *_i32(a,uint32(b)+12)
if ci==0{goto an
}
aK=ci
cj=1
ao:gI=Fn16028(m,l0,aK)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if gI!=0{goto ap
}
aL=0
aq:ck= *_i32(a,uint32(aK)+8)
if ck!=0{aK=ck
cj=aL
goto ao
}
gK= *_i32(a,uint32(ch))
cl=aL
cm=gK
ar:gL= *_i32(a,uint32(l0)+64)
cn=Fn15775(m,gL,cm,0)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
*_i32(a,uint32(l0)+76)=cn
gN= *_i32(a,uint32(l1)+16)
if gN!=0{h=cl
goto c
}
gO= *_i32(a,uint32(l0)+64)
gP=Fn15775(m,gO,aJ,cn)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
i=1
goto d
B:gy= *_i32(a,uint32(b)+88)
if gy==45{goto as
}
cd=8718872
at:cf=cd
goto aa
F:bR= *_i32(a,uint32(b)+12)
if bR==0{h=ab
goto c
}
fr= *_i32(a,uint32(l0)+76)
fs= *_i32(a,uint32(l0)+64)
k=Fn15774(m,fs)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
fu= *_i32(a,uint32(l0)+64)
fv= *_i32(a,uint32(l0)+76)
fw=Fn15775(m,fu,fv,k)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
l=bR
au: *_i32(a,uint32(l0)+76)=k
n= *_i32(a,uint32(l)+12)
if n==0{goto av
}
fy=int32(*_u8(a,uint32(n)+50))
if fy&2!=0{goto aw
}
fH= *_i32(a,uint32(l)+16)
switch fH{case 0:goto ax
case 1:goto ay
default:}
e:cb= *_i32(a,uint32(l)+8)
if cb!=0{l=cb
goto au
}
W=0
cc= *_i32(a,uint32(l0)+76)
B= *_i32(a,uint32(l0)+64)
if B==W{X=W
goto q
}
if cc==0{X=W
goto q
}
aG=Fn15747(m,B)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if aG!=0{goto az
}
aA:gs= *_i32(a,uint32(B)+28)
X=gs
q: *_i32(a,uint32(l0)+76)=X
gt= *_i32(a,uint32(l1)+16)
if gt!=0{h=W
goto c
}
gu= *_i32(a,uint32(l0)+64)
gv=Fn15775(m,gu,fr,X)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
i=1
goto d
E:F= *_i32(a,uint32(l0)+76)
eG= *_i32(a,uint32(l0)+64)
s=Fn15774(m,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
G= *_i32(a,uint32(l1)+20)
if G!=1073741824{goto aB
}
bJ=G
aC:eP= *_i32(a,uint32(l0)+64)
bK=1
bL= *_i32(a,uint32(l1)+16)
if bL<=bK{goto aD
}
bM=bL
aE:H=Fn15776(m,eP,bM-1,bJ)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR= *_i32(a,uint32(l0)+64)
w=Fn15774(m,eR)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT= *_i32(a,uint32(l0)+64)
t=Fn15774(m,eT)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV= *_i32(a,uint32(l1)+12)
bN= *_i32(a,uint32(eV)+12)
if bN!=0{goto aF
}
fe= *_i32(a,uint32(l0)+64)
ff=Fn15775(m,fe,F,t)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
fh= *_i32(a,uint32(l0)+64)
fi=Fn15777(m,fh,w,t,H)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk= *_i32(a,uint32(l0)+64)
fl=Fn15778(m,fk,w,s,H)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
r:aw=0
s:fn= *_i32(a,uint32(l1)+16)
if fn==0{goto aG
}
bQ=aw
aH: *_i32(a,uint32(l0)+76)=s
i=bQ
goto d
D:aj= *_i32(a,uint32(l1)+16)
if aj==1{goto aI
}
bu=l0+76
v= *_i32(a,uint32(l0)+76)
bv= *_i32(a,uint32(l1)+20)
if 1073741823<bv{goto ak
}
if 1<aj{ao=v
goto k
}
if 1<bv{ao=v
goto k
}
aJ=v
ch=bu
goto p
G:bf= *_i32(a,uint32(b)+48)
if bf&131072!=0{goto aJ
}
bg=0
if bf&16!=0{h=bg
goto c
}
D= *_i32(a,uint32(l1)+20)
if D==1{goto aK
}
af= *_i32(a,uint32(l1)+16)
if D<1073741824{goto t
}
if 1<af{goto t
}
dT= *_i32(a,uint32(l0)+64)
bi= *_i32(a,uint32(l0)+76)
dU= *_i32(a,uint32(b)+8)
dV= *_i32(a,uint32(b)+52)
ag=Fn15772(m,dT,bi,0,dU,dV,b)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
*_i32(a,uint32(l0)+76)=ag
dX= *_i32(a,uint32(l0)+64)
dY= *_i32(a,uint32(b)+8)
dZ= *_i32(a,uint32(b)+52)
d0=Fn15772(m,dX,ag,ag,dY,dZ,b)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
ai=bi
E=d0
u: *_i32(a,uint32(l0)+76)=E
ei= *_i32(a,uint32(l1)+16)
if ei!=0{h=bg
goto c
}
ej= *_i32(a,uint32(l0)+64)
ek=Fn15775(m,ej,ai,E)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
i=1
goto d
C:j= *_i32(a,uint32(l0)+76)
cQ= *_i32(a,uint32(l0)+64)
q=Fn15774(m,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
C= *_i32(a,uint32(l1)+20)
if C!=1073741824{goto aL
}
a0=C
aM:dd= *_i32(a,uint32(l0)+64)
a1=1
a2= *_i32(a,uint32(l1)+16)
if a2<=a1{goto aN
}
a3=a2
aO:a4=Fn15776(m,dd,a3-1,a0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(l0)+64)
r=Fn15774(m,df)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(b)+28)
if dh==1{goto aP
}
a9= *_i32(a,uint32(b)+32)
if a9!=0{goto aQ
}
bc= *_i32(a,uint32(b)+36)
if bc==0{goto l
}
dy= *_i32(a,uint32(l0)+64)
dz= *_i32(a,uint32(bc)+4)
dA=Fn15773(m,dy,j,r,dz,b)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
*_i32(a,uint32(l0)+76)=dA
l:dC= *_i32(a,uint32(l0)+64)
dD=Fn15777(m,dC,r,j,a4)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
dF= *_i32(a,uint32(l0)+64)
dG=Fn15778(m,dF,r,q,a4)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
h:bd=0
dI= *_i32(a,uint32(l1)+16)
if dI==bd{goto aR
}
be=bd
aS: *_i32(a,uint32(l0)+76)=q
i=be
goto d
aL:if C!=1{a0=C-1
goto aM
}
cS= *_i32(a,uint32(b)+28)
if cS==1{goto aT
}
aW= *_i32(a,uint32(b)+32)
if aW!=0{goto aU
}
aZ= *_i32(a,uint32(b)+36)
if aZ==0{goto h
}
c9= *_i32(a,uint32(l0)+64)
da= *_i32(a,uint32(aZ)+4)
db=Fn15773(m,c9,j,q,da,b)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(l0)+76)=db
goto h
aT:cT= *_i32(a,uint32(l0)+64)
aS=9511338
aT=Fn15772(m,cT,j,0,aS,aS,b)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(l0)+76)=aT
cV= *_i32(a,uint32(l0)+64)
cW=Fn15775(m,cV,aT,q)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(l0)+64)
aU=0
aV=Fn15772(m,cY,j,aU,9511338,aU,b)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(l0)+76)=aV
c0= *_i32(a,uint32(l0)+64)
c1=Fn15775(m,c0,aV,q)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto h
aU:ad=aW
aV: *_i32(a,uint32(l0)+76)=j
c3= *_i32(a,uint32(l0)+64)
c4= *_i32(a,uint32(ad)+4)
aX=Fn15772(m,c3,j,0,9511338,c4,b)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(l0)+76)=aX
c6= *_i32(a,uint32(l0)+64)
c7=Fn15775(m,c6,aX,q)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
aY= *_i32(a,uint32(ad))
if aY!=0{ad=aY
goto aV
}
goto h
aN:a3=a1
goto aO
aP:di= *_i32(a,uint32(l0)+64)
a5=9511338
a6=Fn15772(m,di,j,0,a5,a5,b)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(l0)+76)=a6
dk= *_i32(a,uint32(l0)+64)
dl=Fn15775(m,dk,a6,r)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(l0)+64)
a7=0
a8=Fn15772(m,dn,j,a7,9511338,a7,b)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(l0)+76)=a8
dp= *_i32(a,uint32(l0)+64)
dq=Fn15775(m,dp,a8,r)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto l
aQ:ae=a9
aW:ds= *_i32(a,uint32(l0)+64)
dt= *_i32(a,uint32(ae)+4)
ba=Fn15772(m,ds,j,0,9511338,dt,b)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(l0)+76)=ba
dv= *_i32(a,uint32(l0)+64)
dw=Fn15775(m,dv,ba,r)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bb= *_i32(a,uint32(ae))
if bb!=0{ae=bb
goto aW
}
goto l
aR:dJ= *_i32(a,uint32(l0)+64)
dK=Fn15775(m,dJ,j,q)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
be=1
goto aS
aJ:dM=Fn16033(m,l0,l1,-1,0)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
i=dM
goto d
aK:dO= *_i32(a,uint32(l0)+64)
bh= *_i32(a,uint32(l0)+76)
dP= *_i32(a,uint32(b)+8)
dQ= *_i32(a,uint32(b)+52)
dR=Fn15772(m,dO,bh,0,dP,dQ,b)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
ai=bh
E=dR
goto u
t:d2= *_i32(a,uint32(l0)+64)
d3= *_i32(a,uint32(l0)+76)
ah=Fn15775(m,d2,d3,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5= *_i32(a,uint32(l0)+64)
bj=1
if af<=bj{goto aX
}
bk=af
aY:bl=1
bm=1073741824
if D==bm{goto aZ
}
bn=D-bl
a0:bo=Fn15776(m,d5,bk-bl,bn)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
d7= *_i32(a,uint32(l0)+64)
d8= *_i32(a,uint32(b)+8)
d9= *_i32(a,uint32(b)+52)
bp=Fn15772(m,d7,ah,0,d8,d9,b)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
*_i32(a,uint32(l0)+76)=bp
eb= *_i32(a,uint32(l0)+64)
ec=Fn15777(m,eb,bp,ah,bo)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee= *_i32(a,uint32(l0)+64)
ef= *_i32(a,uint32(l0)+76)
eg=Fn15778(m,ee,ef,0,bo)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ai=ah
E=eg
goto u
aX:bk=bj
goto aY
aZ:bn=bm
goto a0
k:bw=0
eo= *_i32(a,uint32(l0)+64)
ap=Fn15775(m,eo,ao,bw)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
*_i32(a,uint32(l0)+76)=ap
eq= *_i32(a,uint32(l0)+64)
er= *_i32(a,uint32(l1)+16)
bx=1
es= *_i32(a,uint32(l1)+20)
by=Fn15776(m,eq,er-bx,es-bx)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu= *_i32(a,uint32(l1)+12)
bz= *_i32(a,uint32(eu)+12)
if bz!=0{goto a1
}
bC=1
a2:ex= *_i32(a,uint32(l0)+64)
bD= *_i32(a,uint32(l0)+76)
ey=Fn15777(m,ex,bD,ap,by)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA= *_i32(a,uint32(l0)+64)
bE=Fn15778(m,eA,bD,0,by)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
*_i32(a,uint32(l0)+76)=bE
eC= *_i32(a,uint32(l1)+16)
if bC!=0{goto a3
}
bF=eC
a4:if bF!=0{h=bw
goto c
}
eD= *_i32(a,uint32(l0)+64)
eE=Fn15775(m,eD,ap,bE)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
i=1
goto d
a5:if ak<2{aJ=an
ch=bt
goto p
}
ao=an
goto k
aI:ak= *_i32(a,uint32(l1)+20)
if ak==1{goto a6
}
bt=l0+76
an= *_i32(a,uint32(l0)+76)
if ak<=1073741823{goto a5
}
cw=an
cx=bt
goto o
a6:bq= *_i32(a,uint32(b)+12)
if bq==0{goto a7
}
al=bq
br=1
a8:em=Fn16028(m,l0,al)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if em!=0{goto a9
}
am=0
ba:bs= *_i32(a,uint32(al)+8)
if bs!=0{al=bs
br=am
goto a8
}
h=am
goto c
a7:i=1
goto d
a9:am=br
goto ba
a1:aq=bz
bA=1
bb:ev=Fn16028(m,l0,aq)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if ev!=0{goto bc
}
ar=0
bd:bB= *_i32(a,uint32(aq)+8)
if bB!=0{aq=bB
bA=ar
goto bb
}
bC=base.B2i32(ar!=0)
goto a2
bc:ar=bA
goto bd
a3:bF=0
goto a4
aB:if G!=1{bJ=G-1
goto aC
}
eI= *_i32(a,uint32(l1)+12)
bG= *_i32(a,uint32(eI)+12)
if bG==0{goto r
}
bH=0
as=bG
be: *_i32(a,uint32(l0)+76)=F
eJ=Fn16028(m,l0,as)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL= *_i32(a,uint32(l0)+64)
eM= *_i32(a,uint32(l0)+76)
eN=Fn15775(m,eL,eM,s)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eJ!=0{goto bf
}
at=bH
bg:bI= *_i32(a,uint32(as)+8)
if bI!=0{bH=at
as=bI
goto be
}
aw=at
goto s
bf:at=1
goto bg
aD:bM=bK
goto aE
aF:bO=0
au=bN
bh: *_i32(a,uint32(l0)+76)=t
eW=Fn16028(m,l0,au)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY= *_i32(a,uint32(l0)+64)
eZ= *_i32(a,uint32(l0)+76)
e0=Fn15775(m,eY,eZ,w)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if eW!=0{goto bi
}
av=bO
bj:bP= *_i32(a,uint32(au)+8)
if bP!=0{bO=av
au=bP
goto bh
}
e2= *_i32(a,uint32(l0)+64)
e3=Fn15775(m,e2,F,t)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5= *_i32(a,uint32(l0)+64)
e6=Fn15777(m,e5,w,t,H)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8= *_i32(a,uint32(l0)+64)
e9=Fn15778(m,e8,w,s,H)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if av==0{goto r
}
fb= *_i32(a,uint32(l0)+64)
fc=Fn15775(m,fb,t,s)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
aw=1
goto s
bi:av=1
goto bj
aG:fo= *_i32(a,uint32(l0)+64)
fp=Fn15775(m,fo,F,s)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
bQ=1
goto aH
av:Fn15891(m,l0,8799504,8773059)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
i=0
goto d
aw:fz= *_i32(a,uint32(l0)+64)
fA= *_i32(a,uint32(l)+16)
fB= *_i32(a,uint32(l)+20)
fC=Fn15776(m,fz,fA,fB)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
fE= *_i32(a,uint32(l0)+76)
fF=Fn16033(m,l0,l,fC,fE)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
goto e
ax:f3= *_i32(a,uint32(l)+20)
if f3!=1{goto e
}
P= *_i32(a,uint32(n)+8)
Q= *_i32(a,uint32(n)+52)
f= *_i32(a,uint32(l0)+64)
if f==0{goto f
}
if k==0{goto f
}
if P==0{goto f
}
f4= *(*int32)(unsafe.Add(a,_consts[47]))
d=m.T0[f4].(func(*base.Module,int32)int32)(m,64)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if d==0{goto bk
}
p=0
*_i64(a,uint32(d)+8)=p
*_i64(a,uint32(d))=p
*_i64(a,uint32(d)+56)=p
*_i64(a,uint32(d)+48)=p
*_i64(a,uint32(d)+40)=p
*_i64(a,uint32(d)+32)=p
*_i64(a,uint32(d)+24)=p
*_i64(a,uint32(d)+16)=p
*_i32(a,uint32(d)+8)=2
*_i32(a,uint32(d)+4)=5
if Q!=0{goto bl
}
bm:b0=Fn15578(m,P)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
*_i32(a,uint32(d)+20)=b0
if b0!=0{goto v
}
i:Fn15757(m,d)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
f:goto e
ay:fI= *_i32(a,uint32(l)+20)
if fI!=1{goto e
}
I= *_i32(a,uint32(n)+8)
J= *_i32(a,uint32(n)+52)
g= *_i32(a,uint32(l0)+64)
if g==0{goto g
}
if k==0{goto g
}
if I==0{goto g
}
fJ= *(*int32)(unsafe.Add(a,_consts[47]))
c=m.T0[fJ].(func(*base.Module,int32)int32)(m,64)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if c==0{goto bn
}
o=0
*_i64(a,uint32(c)+8)=o
*_i64(a,uint32(c))=o
*_i64(a,uint32(c)+56)=o
*_i64(a,uint32(c)+48)=o
*_i64(a,uint32(c)+40)=o
*_i64(a,uint32(c)+32)=o
*_i64(a,uint32(c)+24)=o
*_i64(a,uint32(c)+16)=o
*_i32(a,uint32(c)+8)=2
*_i32(a,uint32(c)+4)=5
if J!=0{goto bo
}
bp:bS=Fn15578(m,I)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
*_i32(a,uint32(c)+20)=bS
if bS!=0{goto w
}
j:Fn15757(m,c)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
g:goto e
bn: *_i32(a,uint32(g)+12)=2
K=0
Fn15147(m,K,K,K,14,K)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto g
w:bV=1
*_i32(a,uint32(c)+16)=bV
*_i32(a,uint32(c)+12)=bV
*_i32(a,uint32(c)+8)=6
*_i32(a,uint32(c)+60)=n
ay=Fn15771(m,g)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if ay<0{goto j
}
fT= *_i32(a,uint32(g)+68)
*_i64(a,uint32(fT+ay<<3))=4294967297
if k==0{goto bq
}
az=k
br:Fn15753(m,g,k,c,az,ay,-1)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
bX= *_i32(a,uint32(g)+40)
y= *_i32(a,uint32(g)+36)
if bX<y{goto bs
}
if y<=0{goto bt
}
if 536870911<uint32(y){goto x
}
bY=1
aA=int32(uint32(y+bY)>>(uint(bY)%32))+y
bu:fX= *_i32(a,uint32(g)+44)
fY= *(*int32)(unsafe.Add(a,_consts[48]))
aB=m.T0[fY].(func(*base.Module,int32,int32)int32)(m,fX,aA<<2)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if aB==0{goto x
}
*_i32(a,uint32(g)+36)=aA
*_i32(a,uint32(g)+44)=aB
f0= *_i32(a,uint32(g)+40)
bZ=aB
N=f0
bv: *_i32(a,uint32(c))=N
*_i32(a,uint32(g)+28)=az
*_i32(a,uint32(g)+40)=N+1
*_i32(a,uint32(bZ+N<<2))=c
goto g
bw:ax=Fn37997(m,J)
a=m.M
L=Fn37997(m,I)
a=m.M
bT=ax+L
fO= *(*int32)(unsafe.Add(a,_consts[47]))
x=m.T0[fO].(func(*base.Module,int32)int32)(m,bT+2)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if x==0{goto j
}
if L!=0{goto bx
}
by:bU=x+L
fQ=124
*_u8(a,uint32(bU))=uint8(fQ)
if ax!=0{goto bz
}
bA:fR=0
*_u8(a,uint32(x+bT+1))=uint8(fR)
*_i32(a,uint32(c)+20)=x
goto w
bo:fM=int32(*_u8(a,uint32(J)))
if fM!=0{goto bw
}
goto bp
bx:base.MemoryCopy(m,x,I,L)
goto by
bz:base.MemoryCopy(m,bU+1,J,ax)
goto bA
bq:bW=Fn15747(m,g)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if bW==0{goto j
}
az=bW
goto br
x: *_i32(a,uint32(g)+12)=2
O=0
Fn15147(m,O,O,O,14,O)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
goto j
bs:fW= *_i32(a,uint32(g)+44)
bZ=fW
N=bX
goto bv
bt:aA=4
goto bu
bk: *_i32(a,uint32(f)+12)=2
R=0
Fn15147(m,R,R,R,14,R)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto f
v:b3=1
*_i32(a,uint32(d)+16)=b3
*_i32(a,uint32(d)+60)=n
*_i32(a,uint32(d)+12)=b3
aD=Fn15771(m,f)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
if aD<0{goto i
}
ge= *_i32(a,uint32(f)+68)
b4=ge+aD<<3
*_i32(a,uint32(b4)+4)=1
b5=0
*_i32(a,uint32(b4))=b5
if k==b5{goto bB
}
T=k
bC:Fn15753(m,f,k,d,T,aD,-1)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
b7= *_i32(a,uint32(f)+40)
A= *_i32(a,uint32(f)+36)
if b7<A{goto bD
}
if A<=0{goto bE
}
if 536870911<uint32(A){goto y
}
b8=1
aE=int32(uint32(A+b8)>>(uint(b8)%32))+A
bF:gi= *_i32(a,uint32(f)+44)
gj= *(*int32)(unsafe.Add(a,_consts[48]))
aF=m.T0[gj].(func(*base.Module,int32,int32)int32)(m,gi,aE<<2)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if aF==0{goto y
}
*_i32(a,uint32(f)+36)=aE
*_i32(a,uint32(f)+44)=aF
gl= *_i32(a,uint32(f)+40)
U=gl
b9=aF
bG: *_i32(a,uint32(d))=U
*_i32(a,uint32(f)+28)=T
*_i32(a,uint32(f)+40)=U+1
*_i32(a,uint32(b9+U<<2))=d
ca= -1
Fn15753(m,f,k,0,T,ca,ca)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
goto f
bH:aC=Fn37997(m,Q)
a=m.M
S=Fn37997(m,P)
a=m.M
b1=aC+S
f9= *(*int32)(unsafe.Add(a,_consts[47]))
z=m.T0[f9].(func(*base.Module,int32)int32)(m,b1+2)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if z==0{goto i
}
if S!=0{goto bI
}
bJ:b2=z+S
gb=124
*_u8(a,uint32(b2))=uint8(gb)
if aC!=0{goto bK
}
bL:gc=0
*_u8(a,uint32(z+b1+1))=uint8(gc)
*_i32(a,uint32(d)+20)=z
goto v
bl:f7=int32(*_u8(a,uint32(Q)))
if f7!=0{goto bH
}
goto bm
bI:base.MemoryCopy(m,z,P,S)
goto bJ
bK:base.MemoryCopy(m,b2+1,Q,aC)
goto bL
bB:b6=Fn15747(m,f)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if b6==0{goto i
}
T=b6
goto bC
y: *_i32(a,uint32(f)+12)=2
V=0
Fn15147(m,V,V,V,14,V)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
goto i
bD:gh= *_i32(a,uint32(f)+44)
U=b7
b9=gh
goto bG
bE:aE=4
goto bF
az: *_i32(a,uint32(B)+28)=aG
Fn15753(m,B,cc,0,aG,-1,1193046)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
goto aA
as:cd=8718586
goto at
Z:e=8719903
goto b
Y:e=8990488
goto b
I:e=9512072
goto b
V:e=8480609
goto b
U:e=8480585
goto b
T:e=8480636
goto b
W:e=8949671
goto b
N:e=9526375
goto b
M:e=9530713
goto b
L:e=9530657
goto b
S:e=8731458
goto b
Q:e=8718477
goto b
R:e=8718454
goto b
P:e=8731494
goto b
X:e=8901933
goto b
O:e=8731438
goto b
K:e=8718586
goto b
m:Y=0
Fn15894(m,l0,2,cg,Y,Y,aH,8799504,cf,Y,Y)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
goto ac
ab:cg=3069
goto m
an:cl=1
cm=aJ
goto ar
ap:aL=cj
goto aq
al:aN=cq
cr=1
bM:gX=Fn16028(m,l0,aN)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if gX!=0{goto bN
}
aO=0
bO:cs= *_i32(a,uint32(aN)+8)
if cs!=0{aN=cs
cr=aO
goto bM
}
ct=base.B2i32(aO==0)
goto am
bN:aO=cr
goto bO
af:cB=1
cC=Z
goto aj
ah:aQ=cz
goto ai
}
func Fn16917(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,cs,ct,cu,b,cv,n,aO,cw,cx,aP,cy,aQ,aR,cz,cA int32
var cB,o,cC,cD,cE,aS,cF,cG,cH,aT,cI,z,cJ,cK,aU,cL int32
var R,cM,S,cN,aV,cO,cP,aW,cQ,cR,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,T,c1,aX,c2,c3,c4,c5,U,aY,c6,c7,c8,c9 int32
var aZ,da,V,db,dc,dd,a0,de,df,dg,dh,di,a1,dj,p,dk int32
var dl,dm,a2,dn,a3,a4,do,dp,dq,dr,a5,ds,dt,W,du,dv int32
var i,dw,dx,dy,dz,dA,a6,dB,dC,dD,dE,dF,dG,dH,dI,dJ int32
var dK,dL,dM,dN,a7,dO,dP,dQ,a8,X,Y,l,dR,dS,dT,K int32
var dU,dV,dW,a9,dX,dY,ba,dZ,Z,d0,d1,d2,d3,d4,d5,d6 int32
var d7,d8,bb,aa,d9,ea,bc,eb,A,ec,ed,ee,bd,ef,be,eg int32
var eh,ei,ej,ek,el,em,en,ab,bf,eo,ep,eq,bg,er,es,et int32
var w,eu,ev,ew,bh,ex,B,ey,j,bi,ez,eA,eB,eC,eD,C int32
var h,eE,bj,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR int32
var bk,bl,eS,eT,eU,eV,ac,eW,eX,bm,eY,eZ,e0,bn,bo,e1 int32
var e2,d,e,f,e3,e4,bp,e5,e6,e7,e8,e9,q,fa,k,fb int32
var ad,fc,fd,bq,fe,ae,ff,fg,fh,fi,br,fj,D,r,fk,fl int32
var fm,bs,fn,fo,fp,fq,fr,fs,bt,ft,bu,fu,fv,fw,af,fx int32
var fy,fz,g,fA,fB,fC,ag,fD,fE,fF,fG,fH,bv,fI,fJ,fK int32
var fL,fM,bw,fN,bx,fO,fP,fQ,fR,by,fS,fT,fU,fV,fW,bz int32
var fX,fY,fZ,f0,f1,f2,f3,f4,f5,bA,f6,x,E,F,G,f7 int32
var f8,f9,ah,ga,H,bB,bC,bD,y,ai,aj,ak,gb,bE,gc,al int32
var L,bF,bG,bH,am,bI,bJ,an,ao,bK,bL,ap,aq,bM,ar,as int32
var bN,at,au,bO,bP,bQ,bR,bS,bT,bU,bV,gd,av,bW,bX,aw int32
var bY,ax,ay,bZ,az,aA,b0,aB,aC,b1,b2,aD,ge,gf,gg,N int32
var b3,b4,aE,aF,b5,b6,b7,gh,b8,aG,I,aH,b9,ca,gi,gj int32
var cb,cc,cd,ce,cf,gk,gl,gm,gn,cg,gp,gq,aI,aJ,gr,gs int32
var ch,gt,ci,gu,gv,cj,gw,aK,aL,gx,gy,ck,gz,gA,gB,gC int32
var cl,aM,aN,gD,gE,cm,gF,cn,gG,gH,gI,co,cp,t,u,v int32
var gJ,gK,cq,gL,cr,gM,gN,J,O,P,Q,gO,gP,gQ,gR,gS int32
var gT,gU,gV,gW,gX,s int32
c=0
cs=m.G0
ct=m.G4
if cs-ct<65536{goto w
}
cu=m.G0
b=cu-784
m.G0=b
cv= *_i32(a,uint32(l0)+608)
n= *_i32(a,uint32(cv)+16)
if n&456!=0{goto x
}
y:if n&65!=0{goto z
}
if n&258!=0{goto A
}
if n&132!=0{goto B
}
if n&16!=0{goto C
}
if n&512!=0{goto D
}
if n&32!=0{goto E
}
if n&8!=0{goto F
}
Fn17928(m)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
Fn17929(m,9121391,4039,8962159)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
cj=0
Fn16899(m,l0,80,786691,cj,cj)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
b:gS= *_i32(a,uint32(l0)+700)
gT= *_i32(a,uint32(l0)+704)
Fn18831(m,gS,gT,9121391,4045)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
*_i64(a,uint32(l0)+700)=0
gV= *_i32(a,uint32(l0)+708)
gW= *_i32(a,uint32(l0)+712)
Fn18831(m,gV,gW,9121391,4049)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
*_i64(a,uint32(l0)+708)=0
s=0
d:m.G0=b+784
return s
w:base.Wasm_trap_unreachable()
for{}
g:Fn18832(m,b,J)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
Fn18832(m,b+512,257)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
Fn18831(m,P,J,9121391,3527)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
Fn18831(m,Q,O,9121391,3528)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
goto b
l:J=0
O=c
P=c
Q=c
goto g
x:aO= *_i32(a,uint32(l0)+1972)
if aO==0{goto G
}
aQ=512
aR=b+aQ
base.MemoryFill(m,aR,int32(0),int32(257))
cz= *_i32(a,uint32(l0)+32)
cA= *_i32(a,uint32(l0)+1896)
cB= *_i32(a,uint32(cA)+656)
o=m.T0[aO].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,cz,cB,aR,256,b,aQ)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if 513<=uint32(o){goto H
}
if o==0{goto I
}
z=Fn37997(m,b+512)
a=m.M
if 257<=uint32(z){goto J
}
R=Fn18843(m,b,o,9121391,3502)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
S=Fn18840(m,b+512,9121391,3503)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if S!=0{goto K
}
aV=0
L:if aV==0{goto M
}
cR= *_i32(a,uint32(l0)+708)
Fn18829(m,cR,9121391,3509)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(l0)+712)=o
*_i32(a,uint32(l0)+708)=R
cT= *_i32(a,uint32(l0)+1896)
cU= *_i32(a,uint32(cT)+660)
Fn18829(m,cU,9121391,3513)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(cW)+660)=S
cX=Fn18873(m,l1,b+512,z,2)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX!=0{goto N
}
Fn17928(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17929(m,9121391,3518,8949864)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
T=0
Fn16899(m,l0,80,786691,T,T)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
aX=T
O:J=o
O=z
P=aX
Q=0
goto g
G:Fn17928(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn17929(m,9121391,3476,8949864)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aP=0
Fn16899(m,l0,80,224,aP,aP)
a=m.M
cy=m.ExcPending
if cy==0{goto l
}
a:return 0
H:Fn17928(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17929(m,9121391,3488,8949864)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aS=0
Fn16899(m,l0,40,786691,aS,aS)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
J=512
O=c
P=c
Q=c
goto g
I:Fn17928(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
Fn17929(m,9121391,3492,8949864)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aT=0
Fn16899(m,l0,40,223,aT,aT)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto l
N:Fn18832(m,b,o)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn18832(m,b+512,257)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn18831(m,0,o,9121391,3527)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn18831(m,0,z,9121391,3528)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto y
J:Fn17928(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn17929(m,9121391,3498,8949864)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
aU=0
Fn16899(m,l0,80,786691,aU,aU)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aX=c
goto O
K:aV=R
goto L
M:Fn17928(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn17929(m,9121391,3505,8949864)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
aW=0
Fn16899(m,l0,80,524303,aW,aW)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
J=o
O=z
P=R
Q=S
goto g
m:Fn18831(m,p,48,9121391,3616)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
Fn18622(m,cr)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
goto b
e:Fn17928(m)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
Fn17929(m,9121391,v,9149136)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
cq=0
Fn16899(m,l0,80,u,cq,cq)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
cr=t
goto m
n:t=0
u=co
v=cp
goto e
z: *_i32(a,uint32(b))=0
U= *_i32(a,uint32(l0)+4)
aY= *_i32(a,uint32(l0)+1896)
c6= *_i32(a,uint32(aY)+668)
if c6!=0{goto o
}
c7= *_i32(a,uint32(aY)+672)
if c7!=0{goto o
}
Fn17928(m)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn17929(m,9121391,3551,9149136)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
aZ=0
Fn16899(m,l0,80,786691,aZ,aZ)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto b
o:V=Fn16945(m,l0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if V==0{goto P
}
df=Fn18588(m,V,9328761)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df==0{goto Q
}
p=Fn18826(m,48,9121391,3566)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if p==0{goto R
}
a3=int32(*_u16(a,uint32(l0)+2036))
a4=8
do=a3<<(uint(a4)%32)|int32(uint32(a3)>>(uint(a4)%32))
*_u16(a,uint32(p))=uint16(do)
dp= *_i32(a,uint32(U))
dq=Fn19282(m,dp,p+2,46,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq<=0{goto S
}
a5=786691
ds=Fn18859(m,l1,2)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds==0{goto T
}
W=3588
du= *_i32(a,uint32(U))
dv= *_i32(a,uint32(U)+672)
i=Fn18623(m,du,V,dv)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if i==0{goto U
}
dx=Fn17948(m,i)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx<=0{goto V
}
dz=Fn17953(m,i,0,b+512,p,48)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz<=0{goto W
}
a6=3593
dB= *_i32(a,uint32(b)+512)
dC=Fn18855(m,l1,dB,b)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if dC==0{goto X
}
dE= *_i32(a,uint32(b))
dF=Fn17953(m,i,dE,b+512,p,48)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if dF<=0{goto Y
}
Fn18622(m,i)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=Fn18860(m,l1)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI==0{goto Z
}
dK= *_i32(a,uint32(b))
dL= *_i32(a,uint32(b)+512)
if uint32(dL)<=7{goto aa
}
dP=Fn16504(m,9328761,l0,dK,8,p,48)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
a8=dP
ab:if a8==0{goto ac
}
*_i32(a,uint32(l0)+704)=48
*_i32(a,uint32(l0)+700)=p
s=1
goto d
P:Fn17928(m)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn17929(m,9121391,3556,9149136)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
a0=0
Fn16899(m,l0,80,786691,a0,a0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto b
Q:Fn17928(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn17929(m,9121391,3561,9149136)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
a1=0
Fn16899(m,l0,80,786691,a1,a1)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto b
R:Fn17928(m)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
Fn17929(m,9121391,3568,9149136)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
a2=0
Fn16899(m,l0,80,524303,a2,a2)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto b
S:co=524324
cp=3575
goto n
T:co=a5
cp=3581
goto n
U:t=i
u=524294
v=W
goto e
V:t=i
u=524294
v=W
goto e
W:t=i
u=524294
v=W
goto e
X:t=i
u=119
v=a6
goto e
Y:t=i
u=119
v=a6
goto e
Z:t=0
u=a5
v=3601
goto e
aa:Fn17928(m)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
Fn17929(m,9133944,7312,8962262)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
a7=0
Fn16899(m,l0,80,786691,a7,a7)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
a8=0
goto ab
ac:cr=0
goto m
p:gG= *_i32(a,uint32(b)+512)
Fn18829(m,gG,9121391,3680)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
Fn18570(m,cn)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
goto b
j:Fn17928(m)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
Fn17929(m,9121391,aN,8957915)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
cm=0
Fn16899(m,l0,80,786691,cm,cm)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
cn=aM
goto p
q:aM=0
aN=cl
goto j
A:X=0
*_i32(a,uint32(b))=X
*_i32(a,uint32(b)+512)=X
Y= *_i32(a,uint32(l0)+932)
if Y==X{goto ad
}
l=Fn16343(m,l0,Y)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if l==0{goto ae
}
dS=Fn16347(m,l0,l,Y,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS==0{cn=l
goto p
}
K=Fn18596(m,l,b+512)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if K==0{goto af
}
ba=Fn18600(m,l)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if ba==K{goto r
}
Z=ba-K
d0=Fn18857(m,l1,Z,b,2)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0==0{goto ag
}
if Z==0{goto r
}
d2= *_i32(a,uint32(b))
base.MemoryFill(m,d2,int32(0),Z)
r:d3= *_i32(a,uint32(b)+512)
d4=Fn18873(m,l1,d3,K,2)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4==0{goto ah
}
d6= *_i32(a,uint32(b)+512)
Fn18829(m,d6,9121391,3680)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
Fn18570(m,l)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
s=1
goto d
ad:cl=3633
goto q
ae:cl=3639
goto q
af:Fn17928(m)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
Fn17929(m,9121391,3653,8957915)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
a9=0
Fn16899(m,l0,80,786691,a9,a9)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn18570(m,l)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto b
ag:aM=l
aN=3667
goto j
ah:aM=l
aN=3674
goto j
s:gA= *_i32(a,uint32(b))
Fn18829(m,gA,9121391,3724)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
Fn18570(m,A)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
goto b
k:Fn17928(m)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn17929(m,9121391,aL,8957840)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
ck=0
Fn16899(m,l0,80,aK,ck,ck)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
goto s
B:bb=0
*_i32(a,uint32(b))=bb
aa= *_i32(a,uint32(l0)+932)
if aa==bb{goto ai
}
A=Fn16343(m,l0,aa)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if A==0{goto aj
}
ed=Fn16347(m,l0,A,aa,0)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if ed==0{goto s
}
bd=Fn18596(m,A,b)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if bd==0{goto ak
}
be=1
eg= *_i32(a,uint32(b))
eh=Fn18873(m,l1,eg,bd,be)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if eh==0{goto al
}
ej= *_i32(a,uint32(b))
Fn18829(m,ej,9121391,3724)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
Fn18570(m,A)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
s=be
goto d
ai:Fn17928(m)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
Fn17929(m,9121391,3694,8957840)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
bc=0
Fn16899(m,l0,80,786691,bc,bc)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto b
aj:aK=524308
aL=3700
goto k
ak:aK=524304
aL=3713
goto k
al:aK=786691
aL=3718
goto k
C:em= *_i32(a,uint32(l0)+608)
en= *_i32(a,uint32(em)+20)
ab= *_i32(a,uint32(l0)+4)
bf=Fn16945(m,l0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if bf==0{goto am
}
es= *_i32(a,uint32(ab))
et= *_i32(a,uint32(ab)+672)
w=Fn18623(m,es,bf,et)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if w==0{goto an
}
B=Fn18826(m,32,9121391,3771)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if B==0{goto ao
}
j=786691
bi=3781
ez=Fn17948(m,w)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if ez<=0{d=bi
e=j
f=c
goto c
}
eB= *_i32(a,uint32(ab))
eC=Fn19282(m,eB,B,32,0)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if eC<=0{d=bi
e=j
f=c
goto c
}
C=3798
h=Fn17984(m)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if h==0{goto ap
}
if en&128!=0{goto aq
}
bj=809
ar:eF=Fn19057(m,bj)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH=Fn18477(m,eF)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ=Fn17990(m,h,eH)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if eJ<=0{goto as
}
eL=Fn17992(m,h,l0+260,32)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if eL<=0{goto at
}
eN=Fn17992(m,h,l0+228,32)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN<=0{goto au
}
eP=Fn17994(m,h,b+512,b+776)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if eP<=0{goto av
}
Fn17985(m,h)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
bk=512
bl=8
eS=Fn18636(m,w,-1,bk,bl,bl,b+bk)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
if eS<=0{goto aw
}
*_i32(a,uint32(b)+780)=255
eU=Fn17953(m,w,b,b+780,B,32)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eU<=0{goto ax
}
ac=3822
eW=Fn18870(m,l1,48,1)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if eW==0{d=ac
e=j
f=c
goto c
}
bm= *_i32(a,uint32(b)+780)
if 128<=uint32(bm){goto ay
}
bn=bm
az:bo=1
e1=Fn18873(m,l1,b,bn,bo)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1!=0{goto aA
}
d=ac
e=j
f=c
c:Fn17928(m)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
Fn17929(m,9121391,d,8455575)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
bp=0
Fn16899(m,l0,80,e,bp,bp)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
Fn18622(m,w)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
Fn18831(m,B,32,9121391,3833)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
Fn17985(m,f)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
goto b
am:Fn17928(m)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
Fn17929(m,9121391,3752,8455575)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bg=0
Fn16899(m,l0,40,330,bg,bg)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
goto b
an:Fn17928(m)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
Fn17929(m,9121391,3760,8455575)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
bh=0
Fn16899(m,l0,80,524294,bh,bh)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
goto b
aA:Fn18622(m,w)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
*_i32(a,uint32(l0)+704)=32
*_i32(a,uint32(l0)+700)=B
s=bo
goto d
ao:d=3773
e=524303
f=c
goto c
ap:d=C
e=j
f=h
goto c
aq:bj=982
goto ar
as:d=C
e=j
f=h
goto c
at:d=C
e=j
f=h
goto c
au:d=C
e=j
f=h
goto c
av:d=C
e=j
f=h
goto c
aw:d=3806
e=274
f=c
goto c
ax:d=3815
e=274
f=c
goto c
ay:eY=Fn18870(m,l1,129,1)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if eY==0{d=ac
e=j
f=c
goto c
}
e0= *_i32(a,uint32(b)+780)
bn=e0
goto az
D:q=0
fa=m.G0
k=fa-48
m.G0=k
*_i32(a,uint32(k)+12)=q
fb= *_i32(a,uint32(l0)+608)
ad= *_i32(a,uint32(fb)+24)
if ad&12582912==q{goto aB
}
ae= *_i32(a,uint32(l0)+4)
ff=Fn16927(m,l0,k+16)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if ff==0{goto aC
}
D=32
r=Fn18826(m,D,9121391,3905)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if r==0{goto aD
}
fo= *_i32(a,uint32(ae))
fp=Fn19282(m,fo,r,32,0)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if fp<=0{goto aE
}
bu=Fn16945(m,l0)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if bu==0{goto aF
}
fy= *_i32(a,uint32(ae))
fz= *_i32(a,uint32(ae)+672)
g=Fn18623(m,fy,bu,fz)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
if g==0{goto aG
}
fE=Fn17948(m,g)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
if fE<=0{goto aH
}
fJ=Fn18636(m,g,-1,512,8,32,k+16)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if fJ<=0{goto aI
}
if ad&4194304!=0{goto aJ
}
bx=ad<<8>>31&1013
aK:fO=Fn18636(m,g,-1,512,12,bx,0)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if fO<=0{goto aL
}
fT=Fn17953(m,g,0,k+8,r,32)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if fT<=0{goto aM
}
fY= *_i32(a,uint32(k)+8)
fZ=Fn18855(m,l1,fY,k+12)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if fZ!=0{goto aN
}
aO:Fn17928(m)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
Fn17929(m,9121391,3958,9369461)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
bA=0
Fn16899(m,l0,80,524294,bA,bA)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
x=g
f:E=D
F=x
G=r
h:Fn18622(m,F)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
Fn18831(m,G,E,9121391,3970)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
ah=0
t:m.G0=k+48
if ah==0{goto b
}
s=1
goto d
aB:Fn17928(m)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
Fn17929(m,9121391,3894,9369461)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
bq=0
Fn16899(m,l0,80,786691,bq,bq)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
ah=q
goto t
aP:Fn18622(m,g)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
*_i32(a,uint32(l0)+704)=32
*_i32(a,uint32(l0)+700)=r
ah=1
goto t
aC:Fn17928(m)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
Fn17929(m,9121391,3899,9369461)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
br=0
Fn16899(m,l0,80,786691,br,br)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
E=q
F=q
G=q
goto h
aD:Fn17928(m)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
Fn17929(m,9121391,3907,9369461)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
bs=0
Fn16899(m,l0,80,524303,bs,bs)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
E=D
F=q
G=0
goto h
aE:Fn17928(m)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
Fn17929(m,9121391,3912,9369461)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
bt=0
Fn16899(m,l0,80,786691,bt,bt)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
x=q
goto f
aF:Fn17928(m)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
Fn17929(m,9121391,3919,9369461)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
af=0
Fn16899(m,l0,40,330,af,af)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
x=af
goto f
aG:Fn17928(m)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
Fn17929(m,9121391,3927,9369461)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
ag=0
Fn16899(m,l0,80,524294,ag,ag)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
x=ag
goto f
aH:Fn17928(m)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
Fn17929(m,9121391,3932,9369461)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
bv=0
Fn16899(m,l0,80,786691,bv,bv)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
x=g
goto f
aI:Fn17928(m)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
Fn17929(m,9121391,3940,9369461)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
bw=0
Fn16899(m,l0,80,274,bw,bw)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
E=D
F=g
G=r
goto h
aJ:bx=1188
goto aK
aL:Fn17928(m)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
Fn17929(m,9121391,3947,9369461)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
by=0
Fn16899(m,l0,80,274,by,by)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
x=g
goto f
aM:Fn17928(m)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
Fn17929(m,9121391,3952,9369461)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
bz=0
Fn16899(m,l0,80,524294,bz,bz)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
E=D
F=g
G=r
goto h
aN:f1= *_i32(a,uint32(k)+12)
f2=Fn17953(m,g,f1,k+8,r,32)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if 0<f2{goto aP
}
goto aO
E:ga=m.G0
H=ga-16
m.G0=H
bB=0
*_i32(a,uint32(H)+12)=bB
bC=786691
bD=3986
y= *_i32(a,uint32(l0)+2676)
if y==bB{aI=bC
aJ=bD
goto u
}
ai=0
aj= *_i32(a,uint32(y)+4)
ak=aj-1
gb=int32(*_u8(a,uint32(y)+16))
if gb&4!=0{goto aQ
}
if aj==0{goto aR
}
gd= *_i32(a,uint32(y))
av= *_i32(a,uint32(gd+ak<<2))
bW=0
bX=16
aw=int32(uint32(av)>>(uint(bX)%32))
if aw!=0{goto aS
}
bY=bW
aT:if aw!=0{goto aU
}
ax=av
aV:ay=int32(uint32(ax)>>8)
if ay!=0{goto aW
}
bZ=0
aX:if ay!=0{goto aY
}
az=ax
aZ:aA=int32(uint32(az)>>4)
if aA!=0{goto a0
}
b0=0
a1:if aA!=0{goto a2
}
aB=az
a3:aC=int32(uint32(aB)>>2)
if aC!=0{goto a4
}
b1=0
a5:if aC!=0{goto a6
}
b2=aB
a7:aD=ak<<5|base.B2i32(av!=bW)|bY|bZ|b0|b1+base.B2i32(1<uint32(b2))
v:ge=base.I32_div_s(aD+7,int32(8))
gf=Fn18857(m,l1,ge,H+12,2)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if gf==0{aI=bC
aJ=bD
goto u
}
N= *_i32(a,uint32(l0)+2676)
b3= *_i32(a,uint32(H)+12)
b4=0
aE=Fn17304(m,N)
a=m.M
aF=base.I32_div_s(aE+7,int32(8))
b5= *_i32(a,uint32(N)+8)
if b5==b4{goto a8
}
if uint32(aE+14)<15{goto i
}
b6=1
b7=0
gh= *_i32(a,uint32(N)+4)
b8=2
aG=b7-gh<<(uint(b8)%32)
I=b7
aH=aF
b9=b4
a9:ca=31
gi= *_i32(a,uint32(N))
gj= *_i32(a,uint32(gi+I&-4))
cb=255
cc=aG>>(uint(ca)%32)&int32(uint32(gj)>>(uint(I<<3)%32))&cb
cd=cc+b9
*_u8(a,uint32(aH+(b3-b6)))=uint8(cd)
ce=1
cf=aH-ce
if cf!=0{aG=aG+ce
I=int32(uint32(I+(b6-b5<<(uint(b8)%32)))>>(uint(ca)%32))+I
aH=cf
b9=base.B2i32(uint32(cd&cb)<uint32(cc))
goto a9
}
i:gk= *_i32(a,uint32(l0)+1896)
gl= *_i32(a,uint32(gk)+772)
Fn18829(m,gl,9121391,3991)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
gn= *_i32(a,uint32(l0)+2656)
cg=Fn18840(m,gn,9121391,3992)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(gq)+772)=cg
if cg!=0{ci=1
goto ba
}
aI=524303
aJ=3994
u:Fn17928(m)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
Fn17929(m,9121391,aJ,8689116)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
ch=0
Fn16899(m,l0,80,aI,ch,ch)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
ci=0
ba:m.G0=H+16
if ci==0{goto b
}
s=1
goto d
aQ:bE= *_i32(a,uint32(y)+8)
if 0<bE{goto bb
}
bU=ai
bc:if aj!=0{goto bd
}
bV=0
be:aD=bV
goto v
bb:gc= *_i32(a,uint32(y))
al=gc
L=ak
bF=ai
bG=bE
bH=ai
bf:if L!=0{goto bg
}
am= -1
bh:bI=0
bJ=16
an= *_i32(a,uint32(al))
ao=int32(uint32(an)>>(uint(bJ)%32))
if ao!=0{goto bi
}
bK=bI
bj:bL=0
if ao!=0{goto bk
}
ap=an
bl:aq=int32(uint32(ap)>>8)
if aq!=0{goto bm
}
bM=bL
bn:if aq!=0{goto bo
}
ar=ap
bp:as=int32(uint32(ar)>>4)
if as!=0{goto bq
}
bN=0
br:if as!=0{goto bs
}
at=ar
bt:au=int32(uint32(at)>>2)
if au!=0{goto bu
}
bO=0
bv:if au!=0{goto bw
}
bP=at
bx:if L!=0{goto by
}
bQ=bK|base.B2i32(an!=bL)|bM|bN|bO+base.B2i32(1<uint32(bP))
bz:bR=(am^-1)&32+bF+bQ
bS=1
bT=bG-bS
if bT!=0{al=al+4
L=L-bS
bF=bR
bG=bT
bH=am
goto bf
}
bU=bR
goto bc
bg:am=bH
goto bh
bi:bK=bJ
goto bj
bk:ap=ao
goto bl
bm:bM=8
goto bn
bo:ar=aq
goto bp
bq:bN=4
goto br
bs:at=as
goto bt
bu:bO=2
goto bv
bw:bP=au
goto bx
by:bQ=bI
goto bz
bd:bV=bU
goto be
aR:aD=0
goto v
aS:bY=bX
goto aT
aU:ax=aw
goto aV
aW:bZ=8
goto aX
aY:az=ay
goto aZ
a0:b0=4
goto a1
a2:aB=aA
goto a3
a4:b1=2
goto a5
a6:b2=aC
goto a7
a8:if uint32(aE+14)<15{goto i
}
if aF==0{goto i
}
base.MemoryFill(m,b3,int32(0),aF)
goto i
F:s=1
goto d
}
func Fn17078(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var x,aY,aZ,a0,b,S,T,a1,a2,U,a3,a4,a5,V,a6,g int32
var W,d,a7,a8,X,a9,y,ba,Y,Z,bb,bc,aa,bd,be,bf int32
var bg,bh,bi,bj,ab,bk,bl,r,bm,bn,bo,bp,ac,bq,br,z int32
var bs,ad,bt,bu,bv,ae,bw,af,bx,by,ag,bz,bA,bB,bC,bD int32
var bE,bF,ah,bG,bH,bI,bJ,bK,bL,A,bM,bN,ai,bO,bP,bQ int32
var bR,bS,bT,bU,bV,bW,aj,bX,bY,ak,bZ,al,am,an,b0,b1 int32
var b2,ao,b3,b4,b5,b6,b7,ap,b8,b9,ca,aq,cb,cc,cd,ce int32
var cf,cg,ar,ch,ci,cj,as,ck,at,s,cl,cm,B,cn,co,cp int32
var cq,au,av,aw,ax,C,e,j,k,cr,h,cs,ct,cu,ay,l int32
var cv,cw,az,cx,cy,cz,aA,cA,cB,cC,aB,cD,cE,cF,cG,D int32
var aC,E,cH,aD,cI,cJ,aE,cK,cL,aF,cM,cN,n,t,u,cO int32
var F,cP,cQ,cR,cS,aG,cT,G,H,I,J,aH,cU,aI,K,cV int32
var o,cW,cX,cY,cZ,aJ,c0,c1,c2,c3,aK,c4,aL,c5,p,v int32
var aM,L,c6,c7,q,c8,c9,aN,aO,N,da,i,aP,db,dc,dd int32
var de,df,aQ,dg,dh,aR,di,f,O,dj,dk,aS,aT,dl,dm,P int32
var aU,Q,w,dn,do,dp,aV,dq,dr,ds,dt,du,dv,dw,dx,aW int32
var dy,dz,dA,dB,aX,dC,R,dD,dE,dF,dG,dH,c int32
_=bZ
x=0
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto s
}
a0=m.G0
b=a0-48
m.G0=b
*_i32(a,uint32(b)+44)=l2
S=0
*_i32(a,uint32(b)+40)=S
if l3!=0{goto t
}
T=S
u:if T==0{goto v
}
if l2<=0{goto w
}
g= *_i32(a,uint32(l3)+16)
if g!=0{goto x
}
y:d=0
z:if 30<=l8{goto A
}
y=l8+1
ba=int32(*_u8(a,uint32(l3)))
switch ba{case 0:goto B
case 1,6:goto C
case 2:goto D
default:c=x
case 4:goto E
case 5:goto F
}
c:m.G0=b+48
return c
s:base.Wasm_trap_unreachable()
for{}
t:T=l0
goto u
v:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9133343,208,8821458)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
U=0
Fn17930(m,13,786690,U,U)
a=m.M
a3=m.ExcPending
if a3==0{c=x
goto c
}
a:return 0
w:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9133343,212,8821458)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
V=0
Fn17930(m,13,224,V,V)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=x
goto c
x:W= *_i32(a,uint32(g)+16)
if W!=0{d=W
goto z
}
goto y
l:c=0
goto c
b:dG= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(b)+4)=dG
*_i32(a,uint32(b))=9358711
Fn17926(m,2,b)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto l
A:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9133343,222,8821458)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
X=0
Fn17930(m,13,201,X,X)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
h:dD= *_i32(a,uint32(R)+12)
dE= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(b)+28)=dE
*_i32(a,uint32(b)+24)=9358709
*_i32(a,uint32(b)+20)=dD
*_i32(a,uint32(b)+16)=9358776
Fn17926(m,4,b+16)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto l
G:Fn17096(m,aS,f)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
Fn17928(m)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
Fn17929(m,9133343,338,8821458)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
aX=0
Fn17930(m,13,524554,aX,aX)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if f==0{goto b
}
R=f
goto h
d:Fn17928(m)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn17929(m,9133343,507,8821458)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
aW=0
Fn17930(m,13,100,aW,aW)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto b
f:dh= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+40)=dh
aR= *_i32(a,uint32(l3)+12)
if aR<=0{goto H
}
di= *_i32(a,uint32(l3)+8)
f=di
O=0
I:dj= *_i32(a,uint32(l0))
dk= *_i32(a,uint32(f)+8)
aS=dj+dk
aT=Fn17081(m,aS,b+40,l2,f,1,l7,y,l9,l10)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if aT!= -1{goto J
}
P=O+1
aU= *_i32(a,uint32(l3)+12)
if P<aU{f=f+20
O=P
goto I
}
Q=aU
w=P
m:if Q==w{goto K
}
dr= *_i32(a,uint32(l0))
ds= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(dr+ds))=w
if d!=0{goto L
}
n:dv= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1))=dv
c=1
goto c
M:Fn17928(m)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn17929(m,9133343,471,8821458)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
aQ=0
Fn17930(m,13,148,aQ,aQ)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto b
o:cU= *_i32(a,uint32(l3)+12)
if J<cU{goto N
}
O:aL= *_i32(a,uint32(l1))
c5= *_i32(a,uint32(b)+40)
p=c5-aL
v=1
if l0==0{i=v
goto e
}
aM= *_i32(a,uint32(l0))
if aM==0{i=v
goto e
}
L= *_i32(a,uint32(l3)+16)
if L==0{i=v
goto e
}
c6=int32(*_u8(a,uint32(L)+4))
if c6&2==0{i=v
goto e
}
c7= *_i32(a,uint32(L)+20)
q=aM+c7
c8= *_i32(a,uint32(q))
Fn18829(m,c8,9127103,172)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
aN=0
if p<=aN{goto P
}
N=Fn18826(m,p,9127103,177)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i32(a,uint32(q))=N
if N==0{i=aN
goto e
}
if p!=0{goto Q
}
R: *_i32(a,uint32(q)+8)=0
*_i32(a,uint32(q)+4)=p
i=1
e:aP=i
S:if aP==0{goto d
}
if d!=0{goto T
}
U:dd= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1))=dd
c=1
goto c
i:if ap&base.B2i32(G!=0)!=0{goto M
}
J=H
aH=I
goto o
g:Fn17928(m)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn17929(m,9133343,466,8821458)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aG=0
Fn17930(m,13,137,aG,aG)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto b
j: *_i32(a,uint32(b)+44)=n
cO=int32(*_u8(a,uint32(b)+32))
if cO==0{G=n
H=t
I=u
goto i
}
if n<2{goto g
}
F= *_i32(a,uint32(b)+40)
cP=int32(*_u8(a,uint32(F)))
if cP!=0{goto g
}
cQ=int32(*_u8(a,uint32(F)+1))
if cQ!=0{goto g
}
*_i32(a,uint32(b)+40)=F+2
G=1
H=t
I=u
goto i
V:cN= *_i32(a,uint32(b)+44)
n=cN
t=0
u=as
goto j
W:Fn17928(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn17929(m,9133343,270,8821458)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aF=0
Fn17930(m,13,139,aF,aF)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto b
C:bY= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+40)=bY
ak=0
bZ=base.B2i32(l4== -1)
if l4== -1{goto X
}
al=l4
Y:if l4== -1{goto Z
}
am=l5
aa:an=Fn17083(m,b+44,ak,ak,b+32,b+39,b+40,l2,al,am,l6,l7)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
switch an+1{case 0:c=an
goto c
case 1:goto ab
default:}
if g==0{goto p
}
b4=int32(*_u8(a,uint32(g)+4))
if b4&4==0{goto p
}
b5= *_i32(a,uint32(l1))
b6= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+44)=b5+(l2-b6)
ap=0
ac:b8=int32(*_u8(a,uint32(b)+39))
if b8==0{goto ad
}
cc= *_i32(a,uint32(l0))
if cc!=0{goto q
}
cd=Fn17104(m,l0,l3,l9,l10)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{goto q
}
Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9133343,393,8821458)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ar=0
Fn17930(m,13,524554,ar,ar)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
D:if l4!= -1{goto ae
}
if d!=0{goto af
}
ag:bJ= *_i32(a,uint32(l0))
if bJ!=0{goto ah
}
bT=Fn17104(m,l0,l3,l9,l10)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT!=0{goto f
}
Fn17928(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn17929(m,9133343,314,8821458)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aj=0
Fn17930(m,13,524554,aj,aj)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
E:ag= *_i32(a,uint32(g)+32)
if ag!=0{goto ai
}
bB= *_i32(a,uint32(g)+16)
bC=m.T0[bB].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5,l6,l7)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
c=bC
goto c
F:if l4!= -1{goto aj
}
bl= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+40)=bl
r=0
bm=Fn17083(m,r,b+32,b+39,r,r,b+40,l2,-1,r,1,l7)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto ak
}
br=int32(*_u8(a,uint32(b)+39))
if br!=0{goto al
}
z= *_i32(a,uint32(b)+32)
if uint32(z)<=30{goto am
}
ad=0
an:bt= *_i32(a,uint32(l3)+4)
if ad&bt==0{goto ao
}
af=0
bx=Fn17082(m,l0,l1,l2,l3,z,af,af,l7)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
c=bx
goto c
B:Y= *_i32(a,uint32(l3)+8)
if Y!=0{goto ap
}
bg=Fn17082(m,l0,l1,l2,l3,l4,l5,l6,l7)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
c=bg
goto c
ap:Z=0
if base.B2i32(l6==Z)&base.B2i32(l4== -1)==Z{goto aq
}
be=Fn17081(m,l0,l1,l2,Y,0,l7,y,l9,l10)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c=be
goto c
aq:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9133343,237,8821458)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
aa=0
Fn17930(m,13,170,aa,aa)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
aj:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9133343,252,8821458)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ab=0
Fn17930(m,13,230,ab,ab)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
ak:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9133343,261,8821458)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ac=0
Fn17930(m,13,524554,ac,ac)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
al:if l6==0{goto W
}
c= -1
goto c
am:bs= *_i32(a,uint32(z<<2)+uint32(_consts[49]))
ad=bs
goto an
ao:if l6!=0{goto ar
}
Fn17928(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17929(m,9133343,279,8821458)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ae=0
Fn17930(m,13,140,ae,ae)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
ar:c= -1
goto c
ai:bz=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4,l5,l6,l7,l9,l10)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c=bz
goto c
ae:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9133343,298,8821458)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ah=0
Fn17930(m,13,230,ah,ah)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
af:bH=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,4,l0,l3,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto d
}
goto ag
ah:bK= *_i32(a,uint32(l0))
bL= *_i32(a,uint32(l3)+4)
A= *_i32(a,uint32(bK+bL))
if A<0{goto f
}
bM= *_i32(a,uint32(l3)+12)
if bM<=A{goto f
}
bN= *_i32(a,uint32(l3)+8)
ai=bN+A*20
bO= *_i32(a,uint32(l0))
bP= *_i32(a,uint32(ai)+8)
Fn17096(m,bO+bP,ai)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(bR+bS))= -1
goto f
ab:Fn17928(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17929(m,9133343,375,8821458)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
ao=0
Fn17930(m,13,524554,ao,ao)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
X:al=16
goto Y
Z:am=0
goto aa
p:b7=int32(*_u8(a,uint32(b)+32))
ap=base.B2i32(b7==0)
goto ac
ad:Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9133343,387,8821458)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aq=0
Fn17930(m,13,149,aq,aq)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
q:if d!=0{goto as
}
at:as= *_i32(a,uint32(l3)+8)
ck= *_i32(a,uint32(l3)+12)
if ck<=0{goto V
}
at=0
s=as
au:cl=int32(*_u8(a,uint32(s)+1))
if cl&3==0{goto r
}
cm= *_i32(a,uint32(l0))
B=Fn17135(m,cm,s,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if B==0{goto r
}
co= *_i32(a,uint32(l0))
cp= *_i32(a,uint32(B)+8)
Fn17096(m,co+cp,B)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
r:au=at+1
av= *_i32(a,uint32(l3)+12)
if au<av{at=au
s=s+20
goto au
}
aw= *_i32(a,uint32(l3)+8)
ax= *_i32(a,uint32(b)+44)
C=0
if av<=C{n=ax
t=C
u=aw
goto j
}
e=ax
j=C
k=aw
av:cr= *_i32(a,uint32(l0))
h=Fn17135(m,cr,k,1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if h==0{goto b
}
ct= *_i32(a,uint32(l0))
cu= *_i32(a,uint32(h)+8)
ay=ct+cu
if e!=0{goto aw
}
aD=0
*_i32(a,uint32(b)+44)=aD
cI=int32(*_u8(a,uint32(b)+32))
if cI==aD{J=j
aH=k
goto o
}
goto g
as:ci=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,4,l0,l3,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto d
}
goto at
ax:cJ=0
*_u8(a,uint32(b)+32)=uint8(cJ)
aE=e+l-az
*_i32(a,uint32(b)+44)=aE
G=aE
H=j
I=k
goto i
aw:l= *_i32(a,uint32(b)+40)
if e<2{goto k
}
cv=int32(*_u8(a,uint32(l)))
if cv!=0{goto k
}
cw=int32(*_u8(a,uint32(l)+1))
if cw!=0{goto k
}
az=l+2
*_i32(a,uint32(b)+40)=az
cx=int32(*_u8(a,uint32(b)+32))
if cx!=0{goto ax
}
Fn17928(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn17929(m,9133343,427,8821458)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aA=0
Fn17930(m,13,159,aA,aA)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto b
k:cB= *_i32(a,uint32(l3)+12)
if cB-1!=j{goto ay
}
aB=0
az:cD=Fn17081(m,ay,b+40,e,h,aB,l7,y,l9,l10)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
switch cD+1{case 0:goto aA
case 1:R=h
goto h
default:}
cG= *_i32(a,uint32(b)+40)
D=e+l-cG
aB:aC=k+20
E=j+1
cH= *_i32(a,uint32(l3)+12)
if E<cH{e=D
j=E
k=aC
goto av
}
n=D
t=E
u=aC
goto j
aA:Fn17096(m,ay,h)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
D=e
goto aB
ay:cC= *_i32(a,uint32(h))
aB=cC&1
goto az
N:aI=J
K=aH
aC:cV= *_i32(a,uint32(l0))
o=Fn17135(m,cV,K,1)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if o==0{goto b
}
cX=int32(*_u8(a,uint32(o)))
if cX&1==0{goto aD
}
c1= *_i32(a,uint32(l0))
c2= *_i32(a,uint32(o)+8)
Fn17096(m,c1+c2,o)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
aK=aI+1
c4= *_i32(a,uint32(l3)+12)
if aK<c4{aI=aK
K=K+20
goto aC
}
goto O
aD:Fn17928(m)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
Fn17929(m,9133343,491,8821458)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
aJ=0
Fn17930(m,13,121,aJ,aJ)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
R=o
goto h
P:aO=0
*_i32(a,uint32(q))=aO
aP=aO
goto S
Q:base.MemoryCopy(m,N,aL,p)
goto R
T:db=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,5,l0,l3,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db==0{goto d
}
goto U
H:Q=aR
w=0
goto m
J:if aT<=0{goto G
}
dm= *_i32(a,uint32(l3)+12)
Q=dm
w=O
goto m
K:if l6!=0{goto aE
}
Fn17928(m)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn17929(m,9133343,350,8821458)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
aV=0
Fn17930(m,13,143,aV,aV)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto b
aE:Fn17098(m,l0,l3)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
c= -1
goto c
L:dt=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,5,l0,l3,0)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt==0{goto d
}
goto n
goto n
}
func Fn17081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var u,b,v,l,n,o,w,p,x,y,z,q,A,B,d,r int32
var C,g,h,D,E,e,f,F,G,i,H,I,J,s,j,k int32
var K,L,t,N,c int32
u=m.G0
b=u-16
m.G0=b
if l0==0{goto f
}
v= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+8)=v
l= *_i32(a,uint32(l3))
if l&16!=0{goto g
}
I=Fn17084(m,l0,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
b:m.G0=b+16
return c
f:c=0
goto b
c:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9133343,j,8821396)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
t=0
Fn17930(m,13,k,t,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=0
goto b
e: *_i32(a,uint32(l1))=s
c=1
goto b
g:n=524554
o=0
w= *_i32(a,uint32(l3)+4)
p=Fn17083(m,b+12,o,o,b+7,b+6,b+8,l2,w,l&192,l4,l5)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
switch p+1{case 0:c=p
goto b
case 1:j=551
k=n
goto c
default:}
y=int32(*_u8(a,uint32(b)+6))
if y==0{goto h
}
z= *_i32(a,uint32(b)+8)
q= *_i32(a,uint32(b)+12)
A=Fn17084(m,l0,b+8,q,l3,0,l5,l6,l7,l8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto i
}
d= *_i32(a,uint32(b)+8)
r=z-d+q
C=int32(*_u8(a,uint32(b)+7))
if C!=0{goto j
}
if r==0{s=d
goto e
}
e=579
f=119
d:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9133343,e,8821396)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
i=0
Fn17930(m,13,f,i,i)
a=m.M
H=m.ExcPending
if H==0{c=i
goto b
}
a:return 0
h:j=556
k=120
goto c
i:j=563
k=n
goto c
j:g=137
h=571
if r<2{e=h
f=g
goto d
}
D=int32(*_u8(a,uint32(d)))
if D!=0{e=h
f=g
goto d
}
E=int32(*_u8(a,uint32(d)+1))
if E!=0{e=h
f=g
goto d
}
s=d+2
goto e
}
func Fn17084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var L,b,N,f,e,v,j,O,w,x,y,k,P,d,g,Q int32
var R,z,l,n,A,S,T,U,o,V,W,X,Y,Z,B,aa int32
var C,D,h,i,ab,ac,ad,ae,af,p,ag,ah,ai,aj,E,ak int32
var al,am,an,q,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
var aA,r,aB,aC,aD,aE,aF,aG,F,aH,aI,aJ,s,aK,aL,aM int32
var G,aN,aO,H,aP,aQ,I,aR,aS,aT,t,aU,J,aV,aW,aX int32
var K,aY,aZ,a0,a1,u,a2,c int32
L=m.G0
b=L-32
m.G0=b
*_i32(a,uint32(b)+28)=l2
N= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+20)=N
f= *_i32(a,uint32(l3))
if f&4096!=0{goto g
}
e=l0
h:v=f&192
if f&6!=0{goto i
}
aO= *_i32(a,uint32(l3)+16)
H=m.T0[aO].(func(*base.Module)int32)(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if f&8!=0{goto j
}
J=Fn17078(m,e,b+20,l2,H,-1,0,l4,l5,l6,l7,l8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
switch J+1{case 0:c=J
goto b
case 1:goto k
default:}
c:aZ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1))=aZ
c=1
b:m.G0=b+32
return c
g: *_i32(a,uint32(b)+24)=l0
e=b+24
goto h
l:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9133343,658,8821434)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
u=0
Fn17930(m,13,524303,u,u)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
c=u
goto b
i:j=0
if f&8!=0{goto m
}
if f&2!=0{goto n
}
w=16
o:x=0
y=w
p:k=Fn17083(m,b+28,j,j,b+19,j,b+20,l2,y,x,l4,l5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
switch k+1{case 0:c=k
goto b
case 1:goto q
default:}
d= *_i32(a,uint32(e))
if d==0{goto r
}
if d==0{goto s
}
R= *_i32(a,uint32(d))
z=R
t:if 0<z{goto e
}
u:aa= *_i32(a,uint32(e))
C=aa
v:if C==0{goto l
}
D= *_i32(a,uint32(b)+28)
if 0<D{goto w
}
x:aH=int32(*_u8(a,uint32(b)+19))
if aH==0{goto c
}
Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9133343,694,8821434)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
s=0
Fn17930(m,13,137,s,s)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=s
goto b
q:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9133343,639,8821434)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
G=0
Fn17930(m,13,524554,G,G)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c=k
goto b
m:O= *_i32(a,uint32(l3)+4)
x=v
y=O
goto p
n:w=17
goto o
a:return 0
r:g=Fn19435(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if g!=0{goto y
}
z: *_i32(a,uint32(e))=g
C=g
goto v
y: *_i32(a,uint32(g)+24)=10936
goto z
s:z= -1
goto t
e:l=0
if d==l{o=l
goto f
}
n= *_i32(a,uint32(d))
if n==0{o=l
goto f
}
A=n-1
*_i32(a,uint32(d))=A
S= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(S!=0)|base.B2i32(n<3)
T= *_i32(a,uint32(d)+4)
U= *_i32(a,uint32(T+A<<2))
o=U
f: *_i32(a,uint32(b)+12)=o
V= *_i32(a,uint32(l3)+16)
W=m.T0[V].(func(*base.Module)int32)(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17098(m,b+12,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if d==0{goto A
}
Z= *_i32(a,uint32(d))
B=Z
B:if 0<B{goto e
}
goto u
A:B= -1
goto B
w:h=D
C:i= *_i32(a,uint32(b)+20)
if h==1{goto d
}
ab=int32(*_u8(a,uint32(i)))
if ab!=0{goto d
}
ac=int32(*_u8(a,uint32(i)+1))
if ac!=0{goto d
}
*_i32(a,uint32(b)+20)=i+2
ad=int32(*_u8(a,uint32(b)+19))
if ad!=0{goto c
}
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9133343,669,8821434)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p=0
Fn17930(m,13,159,p,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=p
goto b
d: *_i32(a,uint32(b)+12)=0
ah= *_i32(a,uint32(l3)+16)
ai=m.T0[ah].(func(*base.Module)int32)(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
E=0
ak=Fn17078(m,b+12,b+20,h,ai,-1,E,E,l5,l6,l7,l8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak<=0{goto D
}
au= *_i32(a,uint32(b)+20)
av= *_i32(a,uint32(e))
aw= *_i32(a,uint32(b)+12)
ax=Fn19448(m,av,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto E
}
F=i+h-au
if 0<F{h=F
goto C
}
goto x
D:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9133343,681,8821434)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
q=0
Fn17930(m,13,524554,q,q)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+12)
aq= *_i32(a,uint32(l3)+16)
ar=m.T0[aq].(func(*base.Module)int32)(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17094(m,ap,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=q
goto b
E:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9133343,688,8821434)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
r=0
Fn17930(m,13,524303,r,r)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+12)
aD= *_i32(a,uint32(l3)+16)
aE=m.T0[aD].(func(*base.Module)int32)(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17094(m,aC,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=r
goto b
j:aQ= *_i32(a,uint32(l3)+4)
I=Fn17078(m,e,b+20,l2,H,aQ,v,l4,l5,l6,l7,l8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
switch I+1{case 0:c=I
goto b
case 1:default:goto c
}
Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9133343,703,8821434)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
t=0
Fn17930(m,13,524554,t,t)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c=t
goto b
k:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9133343,712,8821434)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
K=0
Fn17930(m,13,524554,K,K)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c=0
goto b
}
func Fn23773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,bK,r,aQ,bL,b,A,aR,am,an,bM,bN,bO,z,ao,aS int32
var ap,aq,aT,aU,aV,aW,bP,aX,bQ,aY,bR,bS,E,bT,d,aZ int32
var bU,bV,X,bW,y,e,bX,a0,bY,bZ,b0,b1,l,b2,a1,b3 int32
var b4,ar,b5,b6,b7,n,b8,a2,b9,ca,as,cb,cc,cd,a3,ce int32
var f,cf,a4,cg,ch,ci,cj,o,ck,a5,cl,cm,at,cn,co,cp int32
var g,cq,a6,cr,cs,ct,cu,p,cv,a7,cw,cx,au,cy,cz,cA int32
var cB,cC,cD,cE,av,h,cF,a8,cG,cH,cI,cJ,q,cK,a9,cL int32
var cM,aw,cN,cO,cP,ax,cQ,ba,cR,ay,cS,az,cT,bb,bc,cU int32
var cV,bd,cW,be,cX,t,cY,cZ,B,c0,c1,c2,aA,c3,c4,c5 int32
var c6,aB,aC,ab,c7,aD,c8,ac,c9,da,aE,ad,bf,db,ae,aF int32
var C,w,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp int32
var dq,dr,ds,bg,dt,D,du,Y,c,dv,bh,dw,dx,bi,dy,k int32
var dz,bj,dA,dB,dC,bk,dD,x,dE,dF,dG,aG,aH,aI,bl,dH int32
var bm,dI,dJ,dK,dL,aJ,dM,u,dN,bn,bo,af,bp,dO,aK,dP int32
var dQ,dR,dS,ag,aL,dT,dU,dV,dW,dX,dY,Z,dZ,d0,ah,aa int32
var bq,d1,i,d2,aM,aN,d3,v,d4,br,bs,bt,bu,ai,d5,d6 int32
var aO,d7,d8,d9,bv,ea,eb,bw,ec,ed,ee,ef,eg,j,eh,bx int32
var by,ei,ej,ek,bz,bA,bB,el,bC,em,en,eo,ep,eq,bD,aj int32
var ak,er,bE,es,bF,et,eu,ev,ew,ex,ey,aP,bG,bH,F int32
var bI,G,al,H,I,J,K,L,N,O,P,Q,R,ez,eA,eB int64
var eC,S,T,U,bJ,V,W int64
_,_=dn,dp
s=0
bK=m.G0
r=bK-32
m.G0=r
aQ=base.B2i32(l3!=s)
bL=int32(*_u8(a,uint32(l2+aQ)+25))
b= *_i32(a,uint32(l0))
bI= *_i64(a,uint32(b)+32)
if bI&34359738368==0{goto v
}
A=s
w:if base.B2i32(A==7)&base.B2i32(bI&524288!=0)!=0{F=s
goto c
}
aR=l2+aQ<<2
am= *_i32(a,uint32(aR)+28)
if A==0{F=am
goto c
}
if am!=0{F=am
goto c
}
an=0
*_i32(a,uint32(r)+28)=an
*_i32(a,uint32(r)+24)=an
bM=Fn23621(m,l0,l1,l2,r+28,r+24)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=0{F=an
goto c
}
bO= *_i32(a,uint32(l2)+20)
if bO<=0{goto x
}
z=s
ao=s
aS=s
ap=s
aq=s
aT=s
y:aU= *_i32(a,uint32(r)+24)
if aU!=0{goto z
}
aV=l2+36
A:aW= *_i32(a,uint32(r)+28)
if aW!=0{goto B
}
aX=l1+32
C:bQ= *_i32(a,uint32(aV))
aY=0
bR= *_i32(a,uint32(l1)+4)
bS=int32(*_i16(a,uint32(aX)))
E= *_i32(a,uint32(bR+bS*12))
if E!=0{goto D
}
d=aY
E:aZ=bQ*12
bU= *_i32(a,uint32(l2))
bV= *_i32(a,uint32(bU)+4)
X= *_i32(a,uint32(aZ+bV))
if X!=0{goto F
}
y=aY
G:e=Fn22872(m,b,56)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if e!=0{goto H
}
I:al=base.I64_extend_i32_u(d+53)
l=Fn22872(m,b,al)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if l!=0{goto J
}
K:b6=Fn23421(m,l0,142,e,l)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
n=Fn22872(m,b,base.I64_extend_i32_u(y+53))
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if n!=0{goto L
}
M:cc=Fn23421(m,l0,54,b6,n)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
a3=Fn23456(m,l0,aS,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if l3!=0{goto N
}
av=ap
O:if(base.B2i32(l3!=0)|base.B2i32(A!=10))&base.B2i32(A!=7)==0{ad=z
goto f
}
switch A-9{case 0:goto P
case 1:goto Q
default:}
be=Fn22872(m,b,52)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if be!=0{t=be
goto g
}
B=0
d:if z==0{goto R
}
aA= *_i32(a,uint32(z))
c3= *_i32(a,uint32(z)+4)
if aA<c3{goto S
}
c4= *_i32(a,uint32(l0))
c5=Fn23509(m,c4,z,B)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
aB=c5
T:if aB!=0{ab=aB
goto h
}
ad=0
f:bf=aT+1
db= *_i32(a,uint32(l2)+20)
if bf<db{z=ad
ao=ao+2
aS=a3
ap=av
aq=aq+4
aT=bf
goto y
}
ae=ad
aF=a3
C=av
U:w= *_i32(a,uint32(r)+24)
if w==0{goto e
}
if b==0{goto i
}
dc= *_i32(a,uint32(b)+356)
if uint32(dc)<=uint32(w){goto j
}
dd= *_i32(a,uint32(b)+348)
if uint32(dd)<=uint32(w){goto V
}
df= *_i32(a,uint32(b)+352)
if uint32(w)<uint32(df){goto j
}
dg= *_i32(a,uint32(b)+336)
*_i32(a,uint32(w))=dg
*_i32(a,uint32(b)+336)=w
e:bg=0
dt= *_i32(a,uint32(l2))
D= *_i32(a,uint32(dt))
if D!=0{goto W
}
Y=bg
X:if A!=7{goto Y
}
c=Fn22872(m,b,82)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if c!=0{goto Z
}
dD= *_i32(a,uint32(l0))
x=Fn22872(m,dD,52)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if x==0{goto aa
}
T=0
*_i64(a,uint32(x)+32)=T
*_i64(a,uint32(x))=T
*_i64(a,uint32(x)+24)=T
*_i32(a,uint32(x)+48)=0
*_i64(a,uint32(x)+40)=T
*_i64(a,uint32(x)+16)=T
*_i64(a,uint32(x)+8)=T
dF=65535
*_u16(a,uint32(x)+34)=uint16(dF)
dG=72
*_u8(a,uint32(x))=uint8(dG)
aG=x
aH=1
ab: *_i32(a,uint32(aG)+24)=aH
aI=aG
bl=aH
ac:dH= *_i32(a,uint32(l0))
bm= *_i32(a,uint32(dH)+132)
if bm<bl{goto ad
}
ae:dJ=2
*_u8(a,uint32(aI)+1)=uint8(dJ)
aJ=aI
k:dM= *_i32(a,uint32(l0))
u=Fn22872(m,dM,56)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if u!=0{goto af
}
ag:dW= *_i32(a,uint32(l0))
dX=Fn23443(m,dW,aJ)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
Z=0
dZ=Fn23434(m,l0,dX,u,aF,Z,Z,Z,Z,Z)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
ah=dZ
aa=0
ah:bq=0
*_u16(a,uint32(b)+308)=uint16(bq)
d1= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=d1+1
i=Fn22872(m,b,80)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if i==0{goto ai
}
aM=0
base.MemoryFill(m,i,aM,int32(80))
aN=i+36
*_i32(a,uint32(i)+28)=aN
d3= *_i32(a,uint32(l0))
v=Fn22872(m,d3,56)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if v==0{goto aj
}
V=0
*_i64(a,uint32(v+48))=V
br=v+24
*_i64(a,uint32(br))=V
bs=v+8
*_i64(a,uint32(bs))=V
*_i64(a,uint32(v+16))=V
*_i64(a,uint32(v+32))=V
*_i64(a,uint32(v+40))=V
bt=v+52
bu=0
*_i32(a,uint32(bt))=bu
*_i64(a,uint32(v))=4294967297
*_i32(a,uint32(br))= -1
*_i32(a,uint32(i)+48)=v
if D==bu{aO=aM
goto l
}
ai=Fn22872(m,b,base.I64_extend_i32_u(Y+1))
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if ai==0{aO=aM
goto l
}
if Y!=0{goto ak
}
al:d6=0
*_u8(a,uint32(Y+ai))=uint8(d6)
aO=ai
l: *_i32(a,uint32(bs))=aO
d7= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(bt))=d7
d8=int32(*_u8(a,uint32(v)+23))
d9=d8|1
*_u8(a,uint32(v)+23)=uint8(d9)
am:bv=0
if aa!=0{goto an
}
bw=bv
ao: *_i32(a,uint32(i)+52)=bw
ec=Fn23514(m,b,ae,1)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(i)+56)=ec
ee=Fn23513(m,b,ah,1)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(i)+44)=ee
if C==0{aj=bv
ak=aN
goto m
}
eg= *_i32(a,uint32(l0))
j=Fn22872(m,eg,52)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if j!=0{goto ap
}
ep= *_i32(a,uint32(l0))
Fn22853(m,ep,C)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bD=0
aq: *_i32(a,uint32(i)+12)=bD
aj=j
ak=aN
m:er= *_i32(a,uint32(b)+304)
bE=er-1
*_i32(a,uint32(b)+304)=bE
if bE!=0{goto ar
}
es=int32(*_u16(a,uint32(b)+310))
bF=es
as: *_u16(a,uint32(b)+308)=uint16(bF)
if aa!=0{goto at
}
au:if aj!=0{goto av
}
aw:if ae!=0{goto ax
}
ay:if ah!=0{goto az
}
aA:ex=int32(*_u8(a,uint32(b)+87))
if ex==1{goto aB
}
switch A-7{case 0:aP=139
goto n
default:case 3:goto aC
}
aD:aP=130
n: *_i32(a,uint32(ak)+4)=i
*_u8(a,uint32(ak))=uint8(aP)
*_i32(a,uint32(aR+28))=i
bG= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(i)+24)=bG
*_i32(a,uint32(i)+20)=bG
if l3!=0{goto aE
}
bH= -127
aF: *_u8(a,uint32(i)+8)=uint8(bH)
F=i
c:m.G0=r+32
return F
v:A=bL
goto w
a:return 0
x:ae=s
aF=s
C=s
goto U
z:aV=aU+aq
goto A
B:bP= *_i32(a,uint32(aW)+4)
aX=bP+ao
goto C
D:bT=Fn37997(m,E)
a=m.M
d=bT&1073741823
goto E
F:bW=Fn37997(m,X)
a=m.M
y=bW&1073741823
goto G
H:G=0
*_i64(a,uint32(e)+32)=G
*_i64(a,uint32(e))=G
*_i64(a,uint32(e)+8)=G
*_i64(a,uint32(e)+24)=G
a0=0
*_i32(a,uint32(e)+48)=a0
*_i64(a,uint32(e)+40)=G
*_i64(a,uint32(e)+16)=G
*_u8(a,uint32(e)+55)=uint8(a0)
bY=65535
*_u16(a,uint32(e)+34)=uint16(bY)
bZ=60
*_u8(a,uint32(e))=uint8(bZ)
*_i32(a,uint32(e)+8)=e+52
b0=int32(*(*uint16)(unsafe.Add(a,_consts[50])))
*_u16(a,uint32(e)+52)=uint16(b0)
b1=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
*_u8(a,uint32(e)+54)=uint8(b1)
*_i32(a,uint32(e)+24)=1
goto I
J:H=0
*_i64(a,uint32(l)+32)=H
*_i64(a,uint32(l))=H
*_i64(a,uint32(l)+8)=H
a1=0
*_i32(a,uint32(l)+48)=a1
*_i64(a,uint32(l)+40)=H
*_i64(a,uint32(l)+24)=H
*_i64(a,uint32(l)+16)=H
b3=65535
*_u16(a,uint32(l)+34)=uint16(b3)
b4=60
*_u8(a,uint32(l))=uint8(b4)
ar=l+52
*_i32(a,uint32(l)+8)=ar
if d==a1{goto o
}
if d==0{goto o
}
base.MemoryCopy(m,ar,E,d)
o: *_i32(a,uint32(l)+24)=1
b5=0
*_u8(a,uint32(d+ar))=uint8(b5)
goto K
L:I=0
*_i64(a,uint32(n)+32)=I
*_i64(a,uint32(n))=I
*_i64(a,uint32(n)+8)=I
a2=0
*_i32(a,uint32(n)+48)=a2
*_i64(a,uint32(n)+40)=I
*_i64(a,uint32(n)+24)=I
*_i64(a,uint32(n)+16)=I
b9=65535
*_u16(a,uint32(n)+34)=uint16(b9)
ca=60
*_u8(a,uint32(n))=uint8(ca)
as=n+52
*_i32(a,uint32(n)+8)=as
if y==a2{goto p
}
if y==0{goto p
}
base.MemoryCopy(m,as,X,y)
p: *_i32(a,uint32(n)+24)=1
cb=0
*_u8(a,uint32(y+as))=uint8(cb)
goto M
N:f=Fn22872(m,b,56)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if f!=0{goto aG
}
aH:o=Fn22872(m,b,al)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if o!=0{goto aI
}
aJ:co=Fn23421(m,l0,142,f,o)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
g=Fn22872(m,b,56)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if g!=0{goto aK
}
aL:p=Fn22872(m,b,al)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if p!=0{goto aM
}
aN:cz=Fn23421(m,l0,142,g,p)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=Fn23421(m,l0,45,co,cz)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn23456(m,l0,ap,cB)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
av=cD
goto O
aG:J=0
*_i64(a,uint32(f)+32)=J
*_i64(a,uint32(f))=J
*_i64(a,uint32(f)+8)=J
*_i64(a,uint32(f)+24)=J
a4=0
*_i32(a,uint32(f)+48)=a4
*_i64(a,uint32(f)+40)=J
*_i64(a,uint32(f)+16)=J
*_u8(a,uint32(f)+55)=uint8(a4)
cg=65535
*_u16(a,uint32(f)+34)=uint16(cg)
ch=60
*_u8(a,uint32(f))=uint8(ch)
*_i32(a,uint32(f)+8)=f+52
ci=int32(*(*uint16)(unsafe.Add(a,_consts[50])))
*_u16(a,uint32(f)+52)=uint16(ci)
cj=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
*_u8(a,uint32(f)+54)=uint8(cj)
*_i32(a,uint32(f)+24)=1
goto aH
aI:K=0
*_i64(a,uint32(o)+32)=K
*_i64(a,uint32(o))=K
*_i64(a,uint32(o)+8)=K
a5=0
*_i32(a,uint32(o)+48)=a5
*_i64(a,uint32(o)+40)=K
*_i64(a,uint32(o)+24)=K
*_i64(a,uint32(o)+16)=K
cl=65535
*_u16(a,uint32(o)+34)=uint16(cl)
cm=60
*_u8(a,uint32(o))=uint8(cm)
at=o+52
*_i32(a,uint32(o)+8)=at
if d==a5{goto q
}
if d==0{goto q
}
base.MemoryCopy(m,at,E,d)
q: *_i32(a,uint32(o)+24)=1
cn=0
*_u8(a,uint32(d+at))=uint8(cn)
goto aJ
aK:L=0
*_i64(a,uint32(g)+32)=L
*_i64(a,uint32(g))=L
*_i64(a,uint32(g)+8)=L
*_i64(a,uint32(g)+24)=L
a6=0
*_i32(a,uint32(g)+48)=a6
*_i64(a,uint32(g)+40)=L
*_i64(a,uint32(g)+16)=L
*_u8(a,uint32(g)+55)=uint8(a6)
cr=65535
*_u16(a,uint32(g)+34)=uint16(cr)
cs=60
*_u8(a,uint32(g))=uint8(cs)
*_i32(a,uint32(g)+8)=g+52
ct=int32(*(*uint16)(unsafe.Add(a,_consts[52])))
*_u16(a,uint32(g)+52)=uint16(ct)
cu=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
*_u8(a,uint32(g)+54)=uint8(cu)
*_i32(a,uint32(g)+24)=1
goto aL
aM:N=0
*_i64(a,uint32(p)+32)=N
*_i64(a,uint32(p))=N
*_i64(a,uint32(p)+8)=N
a7=0
*_i32(a,uint32(p)+48)=a7
*_i64(a,uint32(p)+40)=N
*_i64(a,uint32(p)+24)=N
*_i64(a,uint32(p)+16)=N
cw=65535
*_u16(a,uint32(p)+34)=uint16(cw)
cx=60
*_u8(a,uint32(p))=uint8(cx)
au=p+52
*_i32(a,uint32(p)+8)=au
if d==a7{goto r
}
if d==0{goto r
}
base.MemoryCopy(m,au,E,d)
r: *_i32(a,uint32(p)+24)=1
cy=0
*_u8(a,uint32(d+au))=uint8(cy)
goto aN
g:Q=0
*_i64(a,uint32(t)+32)=Q
*_i64(a,uint32(t))=Q
*_i64(a,uint32(t)+24)=Q
*_i32(a,uint32(t)+48)=0
*_i64(a,uint32(t)+40)=Q
*_i64(a,uint32(t)+16)=Q
*_i64(a,uint32(t)+8)=Q
cY=65535
*_u16(a,uint32(t)+34)=uint16(cY)
cZ=122
*_u8(a,uint32(t))=uint8(cZ)
*_i32(a,uint32(t)+24)=1
B=t
goto d
P:ax= *_i32(a,uint32(l2))
cQ= *_i32(a,uint32(ax)+4)
ba=cQ+aZ
cR=int32(*_u8(a,uint32(ba)+10))
if cR&96!=0{goto b
}
ay=int32(*_u16(a,uint32(ba)+8))
if ay==0{goto b
}
cS=int32(*_u8(a,uint32(ax)+43))
if cS!=0{goto b
}
az= *_i32(a,uint32(ax)+52)
if az==0{goto b
}
cT= *_i32(a,uint32(az))
if cT<ay{goto b
}
bb= *_i32(a,uint32(az+ay<<4-8))
if bb==0{goto b
}
bc=0
cU=Fn23499(m,b,bb,bc,bc)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
B=cU
goto d
Q:h=Fn22872(m,b,56)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if h!=0{goto aO
}
aP:q=Fn22872(m,b,al)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if q!=0{goto aQ
}
aR:cO=Fn23421(m,l0,142,h,q)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
B=cO
goto d
aO:O=0
*_i64(a,uint32(h)+32)=O
*_i64(a,uint32(h))=O
*_i64(a,uint32(h)+8)=O
*_i64(a,uint32(h)+24)=O
a8=0
*_i32(a,uint32(h)+48)=a8
*_i64(a,uint32(h)+40)=O
*_i64(a,uint32(h)+16)=O
*_u8(a,uint32(h)+55)=uint8(a8)
cG=65535
*_u16(a,uint32(h)+34)=uint16(cG)
cH=60
*_u8(a,uint32(h))=uint8(cH)
*_i32(a,uint32(h)+8)=h+52
cI=int32(*(*uint16)(unsafe.Add(a,_consts[52])))
*_u16(a,uint32(h)+52)=uint16(cI)
cJ=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
*_u8(a,uint32(h)+54)=uint8(cJ)
*_i32(a,uint32(h)+24)=1
goto aP
aQ:P=0
*_i64(a,uint32(q)+32)=P
*_i64(a,uint32(q))=P
*_i64(a,uint32(q)+8)=P
a9=0
*_i32(a,uint32(q)+48)=a9
*_i64(a,uint32(q)+40)=P
*_i64(a,uint32(q)+24)=P
*_i64(a,uint32(q)+16)=P
cL=65535
*_u16(a,uint32(q)+34)=uint16(cL)
cM=60
*_u8(a,uint32(q))=uint8(cM)
aw=q+52
*_i32(a,uint32(q)+8)=aw
if d==a9{goto s
}
if d==0{goto s
}
base.MemoryCopy(m,aw,E,d)
s: *_i32(a,uint32(q)+24)=1
cN=0
*_u8(a,uint32(d+aw))=uint8(cN)
goto aR
b:bd=Fn22872(m,b,52)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if bd!=0{t=bd
goto g
}
B=0
goto d
h:c7= *_i32(a,uint32(ab))
aD=0
if X==aD{aE=aD
goto t
}
c8= *_i32(a,uint32(l0))
ac=Fn22872(m,c8,base.I64_extend_i32_u(y+1))
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if ac==0{aE=aD
goto t
}
if y!=0{goto aS
}
aT:da=0
*_u8(a,uint32(ac+y))=uint8(da)
aE=ac
t: *_i32(a,uint32(ab+c7<<4-4))=aE
ad=ab
goto f
S: *_i32(a,uint32(z))=aA+1
aC=z+aA<<4
*_i32(a,uint32(aC+20))=0
*_i64(a,uint32(aC+12))=0
*_i32(a,uint32(aC+8))=B
ab=z
goto h
R:c0= *_i32(a,uint32(l0))
c1=Fn23443(m,c0,B)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aB=c1
goto T
aS:base.MemoryCopy(m,ac,X,y)
goto aT
i:dj= *(*int32)(unsafe.Add(a,_consts[54]))
if dj!=0{goto aU
}
aV:dr= *(*int32)(unsafe.Add(a,_consts[55]))
m.T0[dr].(func(*base.Module,int32))(m,w)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto e
j:dh= *_i32(a,uint32(b)+528)
if dh==0{goto i
}
Fn22852(m,b,w)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto e
V:de= *_i32(a,uint32(b)+344)
*_i32(a,uint32(w))=de
*_i32(a,uint32(b)+344)=w
goto e
aU:dk= *(*int32)(unsafe.Add(a,_consts[56]))
dl=m.T0[dk].(func(*base.Module,int32)int32)(m,w)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=28166848
do= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=do-dl
dp=28166884
dq= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=dq-1
goto aV
W:du=Fn37997(m,D)
a=m.M
Y=du&1073741823
goto X
Y:ah=bg
aa=aF
goto ah
aW:dK= *_i32(a,uint32(l0))
Fn22853(m,dK,c)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
aJ=0
goto k
Z:R=0
*_i64(a,uint32(c)+32)=R
*_i64(a,uint32(c))=R
*_i64(a,uint32(c)+8)=R
bh=0
*_i32(a,uint32(c)+48)=bh
*_i64(a,uint32(c)+40)=R
*_i64(a,uint32(c)+24)=R
*_i64(a,uint32(c)+16)=R
dw=65535
*_u16(a,uint32(c)+34)=uint16(dw)
dx=118
*_u8(a,uint32(c))=uint8(dx)
*_i32(a,uint32(c)+8)=c+52
ez= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(c)+52)=ez
eA= *(*int64)(unsafe.Add(a,_consts[60]))
*_i64(a,uint32(c)+60)=eA
eB= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(c)+68)=eB
eC= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(c)+73)=eC
*_u8(a,uint32(c)+81)=uint8(bh)
bi=1
*_i32(a,uint32(c)+24)=bi
dy= *_i32(a,uint32(l0))
k=Fn22872(m,dy,52)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if k==0{goto aW
}
S=0
*_i64(a,uint32(k)+24)=S
*_i64(a,uint32(k)+32)=S
*_i64(a,uint32(k))=S
*_i64(a,uint32(k)+8)=S
bj=0
*_i32(a,uint32(k)+48)=bj
*_i64(a,uint32(k)+40)=S
*_i64(a,uint32(k)+16)=S
*_i32(a,uint32(k)+24)=1
dA=65535
*_u16(a,uint32(k)+34)=uint16(dA)
dB=72
*_u8(a,uint32(k))=uint8(dB)
*_i32(a,uint32(k)+12)=c
dC= *_i32(a,uint32(c)+4)
*_i32(a,uint32(k)+4)=dC&4194824
bk= *_i32(a,uint32(c)+24)
if bk<=bj{aI=k
bl=bi
goto ac
}
aG=k
aH=bk+1
goto ab
aa:aJ=0
goto k
ad: *_i32(a,uint32(r)+16)=bm
Fn22913(m,l0,9538071,r+16)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto ae
af:bn=u+24
U=0
*_i64(a,uint32(bn))=U
*_i64(a,uint32(u+48))=U
*_i64(a,uint32(u))=4294967297
bo=u+8
*_i64(a,uint32(bo))=U
*_i64(a,uint32(u+16))=U
*_i64(a,uint32(u+32))=U
*_i64(a,uint32(u+40))=U
*_i32(a,uint32(bn))= -1
af=0
bp=u+52
*_i32(a,uint32(bp))=af
if D==af{aL=af
goto u
}
dO=Fn37997(m,D)
a=m.M
aK=dO+1
bJ=base.I64_extend_i32_u(aK)
if b!=0{goto aX
}
dR=Fn22859(m,bJ)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
ag=dR
aY:if ag==0{aL=af
goto u
}
if aK!=0{goto aZ
}
a0:aL=ag
u:dT=int32(*_u8(a,uint32(u)+23))
dU=dT|1
*_u8(a,uint32(u)+23)=uint8(dU)
*_i32(a,uint32(bo))=aL
dV= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(bp))=dV
goto ag
aX:dP=Fn22872(m,b,bJ)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
ag=dP
goto aY
aZ:base.MemoryCopy(m,ag,D,aK)
goto a0
ai:aj=C
ak=0
goto m
aj: *_i32(a,uint32(i)+48)=0
goto am
ak:base.MemoryCopy(m,ai,D,Y)
goto al
an:ea=Fn23499(m,b,aa,1,0)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bw=ea
goto ao
ap:W=0
*_i64(a,uint32(j)+24)=W
*_i64(a,uint32(j)+32)=W
*_i64(a,uint32(j))=W
*_i64(a,uint32(j)+8)=W
bx=0
*_i32(a,uint32(j)+48)=bx
*_i64(a,uint32(j)+40)=W
*_i64(a,uint32(j)+16)=W
by=1
*_i32(a,uint32(j)+24)=by
ei=65535
*_u16(a,uint32(j)+34)=uint16(ei)
ej=19
*_u8(a,uint32(j))=uint8(ej)
*_i32(a,uint32(j)+12)=C
ek= *_i32(a,uint32(C)+4)
*_i32(a,uint32(j)+4)=ek&4194824
bz= *_i32(a,uint32(C)+24)
if bx<bz{goto a1
}
bB=by
a2:el= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(el)+132)
if bC<bB{goto a3
}
a4:en=Fn23499(m,b,j,1,0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
bD=en
goto aq
a1:bA=bz+1
*_i32(a,uint32(j)+24)=bA
bB=bA
goto a2
a3: *_i32(a,uint32(r))=bC
Fn22913(m,l0,9538071,r)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto a4
ar:bF=bq
goto as
at:Fn22853(m,b,aa)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto au
av:Fn22853(m,b,aj)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto aw
ax:Fn23061(m,b,ae)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto ay
az:Fn23322(m,b,ah,1)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
goto aA
aB:Fn23291(m,b,i)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
F=0
goto c
aC:if l3!=0{goto aD
}
aP=129
goto n
aE:bH= -126
goto aF
}
func Fn27566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var dV,ih,dW,f,bk,al,dX,dY,dZ,r,d0,d1,bl,d2,bm,s float64
var d3,am,an,ao,ap,d4,aq,d5,d6,d7,bn,ar,bo,bp,bq,ii float64
var br,bs,d8,d9,as,k,bt,ea,at,bu,eb,ec,ed,bv,ee,ef float64
var au,l,bw,eg,av,ij,aw,ik,il,eh,ei,D,bx,im,in,io float64
var ip,iq,ir,by,ej,ek,bz,el,E,em,en,eo,ep,eq,j,ax float64
var er,bA,es,et,bB,bC,bD,bE,is,it,iu,t,iv,iw,ix,eu float64
var ev,ew,iy,iz,F,bF,iA,iB,iC,iD,iE,bG,ex,bH,ey,G float64
var ez,eA,eB,eC,eD,n,bI,iF float64
var iG,e,iH,iI,iJ,iK,iL,iM,c,iN,iO,iP,iQ,ay,bJ,eE int32
var eF,eG,eH,iR,iS,eI,iT,iU,iV,iW,iX,bK,iY,iZ,H,az int32
var aA,eJ,i0,i1,i2,bL,i3,eK,i4,i5,i6,i7,eL,i8,eM,i9 int32
var eN,ja,eO,eP,eQ,jb,bM,eR,jc,eS,eT,eU,eV,jd,je,aB int32
var aC,eW,eX,eY,aD,bN,bO,eZ,I,e0,e1,e2,J,bP,jf,e3 int32
var aE,bQ,bR,e4,e5,e6,e7,jg,e8,jh,bS,e9,K,bT,fa,fb int32
var fc,fd,fe,bU,ji,L,ff,jj,bV,b,fg,bW,fh,fi,aF,N int32
var bX,bY,bZ,b0,b1,jk,jl,fj,O,fk,fl,fm,fn,jm,fo,jn int32
var aG,fp,b2,P,jo,jp,jq,jr,js,jt,ju,jv,jw,jx,jy,fq int32
var fr,fs,jz,ft,jA,b3,jB,jC,b4,jD,fu,jE,fv,b5,jF,o int32
var fw,fx,fy,aH,aI,fz,aJ,jG,g,b6,b7,b8,b9,aK,jH,fA int32
var ca,cb,cc,cd,aL,jI,fB,fC,p,Q,ce,u,fD,fE,fF,cf int32
var fG,fH,aM,fI,fJ,fK,cg,fL,fM,aN,fN,R,S,ch,fO,ci int32
var fP,fQ,jJ,fR,jK,cj,jL,ck,cl,cm,cn,T,co,fS,cp,jM int32
var jN,jO,cq,fT,aO,cr,cs,ct,cu,jP,U,V,cv,fU,aP,fV int32
var jQ,fW,fX,jR,fY,jS,fZ,cw,cx,cy,cz,W,cA,f0,cB,jT int32
var jU,jV,cC,f1,cD,cE,cF,jW,f2,cG,cH,aQ,aR,cI,aS,f3 int32
var f4,f5,jX,aT,f6,f7,cJ,cK,v,f8,jY,cL,jZ,j0,X,aU int32
var f9,cM,cN,j1,ga,gb,cO,gc,gd,j2,j3,j4,j5,j6,w,Y int32
var j7,Z,j8,ge,j9,gf,ka,kb,aV,kc,aW,kd,ke,kf,cP,h int32
var gg,cQ,gh,aX,gi,gj,aY,kg,gk,gl,aZ,a0,gm,gn,a1,kh int32
var gp,gq,gr,ki,kj,kk,kl,a2,aa,ab,km,kn,ko,kp,gs,kq int32
var gt,cR,a3,cS,a4,kr,cT,a5,ks,x,cU,gu,gv,cV,gw,gx int32
var kt,ku,kv,kw,kx,a6,ac,ad,ky,kz,kA,kB,gy,kC,y,gz int32
var gA,gB,kD,cW,i,gC,cX,a7,cY,a8,kE,cZ,a9,kF,z,c0 int32
var kG,gD,gE,c1,gF,gG,kH,gH,c2,gI,c3,ba,gJ,gK,ae,c4 int32
var kI,kJ,gL,kK,kL,c5,kM,kN,gM,kO,kP,gN,c6,gO,c7,kQ int32
var kR,kS,kT,kU,d,gP,gQ,gR,gS,c8,gT,kV,gU,gV,gW,gX int32
var c9,kW,gY,kX,gZ,kY,da,kZ,g0,k0,g1,k1,k2,g2,g3,k3 int32
var g4,g5,db,g6,g7,dc,g8,g9,dd,ha,hb,de,df,dg,dh,di int32
var dj,hc,hd,he,hf,dk,k4,hg,k5,hh,k6,k7,hi,k8,hj,k9 int32
var hk,la,lb,hl,hm,hn,lc,ld,ho,dl,dm,hp,le,hq,bb,dn int32
var bc,lf,hr,hs,do,bd,lg,ht,hu,hv,lh,hw,hx,dp,dq,li int32
var hy,hz,be,hA,lj,bf,lk,ll,dr,lm,ds,hB,hC,dt,hD,hE int32
var A,ln,hF,hG,lo,hH,du,dv,hI,dw,q,lp,hJ,dx,af,lq int32
var hK,dy,dz,hL,dA,dB,dC,dD,dE,lr,ls,lt,lu,lv,lw,hM int32
var hN,dF,lx,ly,lz,lA,ag,lB,lC,lD,hO,hP,lE,lF,lG,lH int32
var lI,lJ,lK,lL,lM,hQ,hR,dG,lN,lO,lP,lQ,ah,lR,lS,lT int32
var hS,hT,ai,hU,hV,hW,dH,dI,bg,dJ,lU,lV,lW,hX,hY,hZ int32
var bh,h0,dK,lX,lY,lZ,dL,h1,dM,h2,h3,h4,h5,l8,l9,dN int64
var dO,aj,h6,h7,ma,ak,dP,mb,dQ,bi,mc,h8,h9,md,B,ia int64
var ib,bj,me,ic,id,mf,C,ie,ig,dR,dS,mg,dT,dU int64
_=j1
dV=float64(0)
iG=m.G0
e=iG-128
m.G0=e
iH= *_i32(a,uint32(l0)+uint32(_consts[63]))
if iH!=0{goto l
}
iI= *_i32(a,uint32(l0)+uint32(_consts[64]))
if iI!=0{goto l
}
iJ= *_i32(a,uint32(l0)+uint32(_consts[65]))
if iJ!=0{goto l
}
iK= *_i32(a,uint32(l0)+uint32(_consts[66]))
if iK==0{goto s
}
l:iL=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if iL&253==0{goto s
}
iM=m.G0
c=iM-1328
m.G0=c
bh=0
*_i64(a,uint32(c)+1296)=bh
*_i64(a,uint32(c)+1304)=bh
*_i64(a,uint32(c)+1312)=bh
iN= *_i32(a,uint32(l0)+uint32(_consts[68]))
iO=int32(*_u8(a,uint32(iN)+28))
*_i64(a,uint32(c)+1320)=bh
if l2!=0{goto J
}
K:iP= *_i32(a,uint32(l1)+uint32(_consts[69]))
iQ= *_i32(a,uint32(iP))
ay= *_i32(a,uint32(l0)+uint32(_consts[70]))
if ay!=0{goto L
}
bJ=1
M:eE=l1+4664
Fn26978(m,l0+243744,l1+224,iQ,bJ,c+1172,eE,l1+6520,0,c+1204,c+1236)
a=m.M
if ay!=0{goto N
}
eF=4
O:eG=c+1296+eF
if ay!=0{goto P
}
eH=1161
Q:iR=int32(*_u8(a,uint32(c+12+eH)))
if iR!=0{goto R
}
if ay!=0{goto S
}
eI=1196
T:Fn29337(m,c+8,c+12+eI)
a=m.M
iT= *_i32(a,uint32(c)+8)
*_i32(a,uint32(eG))=iT
U:Fn29418(m,l3,c+1296)
a=m.M
m.G0=c+1328
s:iU= *_i32(a,uint32(l0)+uint32(_consts[71]))
if iU!=0{goto V
}
iV= *_i32(a,uint32(l0))
iW= *_i32(a,uint32(iV)+uint32(_consts[72]))
if iW==0{goto W
}
iX=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
bK=base.B2i32(iX==1)
t:if bK==0{goto u
}
iY=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
if iY!=1{goto u
}
iZ= *_i32(a,uint32(l0)+uint32(_consts[74]))
if iZ==0{goto h
}
u:H= *_i32(a,uint32(l0))
az=int32(*_u8(a,uint32(H)+uint32(_consts[75])))
aA=int32(*_u8(a,uint32(l0)+uint32(_consts[76])))
*_i64(a,uint32(l1)+uint32(_consts[77]))=0
eJ=0
if 95<aA{bL=eJ
goto v
}
i0= *_i32(a,uint32(H)+uint32(_consts[78]))
if i0==0{bL=eJ
goto v
}
i1= *_i32(a,uint32(H)+uint32(_consts[79]))
i2=int32(*_u8(a,uint32(i1+aA*80)))
bL=i2
v:if bL==0{goto b
}
i3=int32(*_u8(a,uint32(l0)+uint32(_consts[76])))
eK=int32(*_u8(a,uint32(H+i3)+256))
if 3<uint32(eK){goto b
}
if eK==1{goto b
}
i4=int32(*_u8(a,uint32(l0)+uint32(_consts[80])))
if i4!=0{goto b
}
i5= *_i32(a,uint32(l0))
i6=int32(*_u8(a,uint32(i5+aA)+256))
if i6==4{goto X
}
i7= *_i32(a,uint32(H)+uint32(_consts[79]))
eL=i7+aA*80
i8= *_i32(a,uint32(eL)+48)
eM= *_i32(a,uint32(eL)+4)
base.MemoryFill(m,e- -64,int32(0),int32(56))
i9= *_i32(a,uint32(l0)+uint32(_consts[68]))
eN=int32(*_u8(a,uint32(i9)+28))
ja=int32(*_u8(a,uint32(eN)+uint32(_consts[81])))
eO=l5+ja
eP= *_i32(a,uint32(l0)+uint32(_consts[82]))
if eO<eP{goto Y
}
eQ=eP
Z:jb=int32(*_u8(a,uint32(eN)+uint32(_consts[83])))
bM=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
eR=base.I32_div_s((l6+jb)*bM+4,int32(8))
jc= *_i32(a,uint32(l0)+uint32(_consts[85]))
eS=(jc+7)>>2& -2
if eR<eS{goto aa
}
eT=eS
ab:eU=4
eV=8
jd=base.I32_div_s(int32(int64(bM<<(uint(az)%32))+int64(eU)),eV)
je=base.I32_div_s(bM*l6+eU,eV)
aB=l5
ac:if eQ<=aB{goto ad
}
aC=je
ae:if eT<=aC{goto af
}
eW=0
base.MemoryFill(m,e,eW,int32(56))
eX=(aB>>(uint(az)%32)*i8+aC>>(uint(az)%32))*200
eY=eX+eM
h0= *_i64(a,uint32(eY)+80)
aD=1
bN=eM+88+eX
bO=eW
dK=h0
ag:if aD==7{goto ah
}
dL= *_i64(a,uint32(bN))
e1=base.B2i32(dK<=dL)|base.B2i32(dL==0)
if e1!=0{goto ai
}
e2=aD
aj:if e1!=0{goto ak
}
h1=dL
al:aD=aD+1
bN=bN+8
bO=e2
dK=h1
goto ag
J:Fn29348(m,l0,l2,l1,l5,l6,iO)
a=m.M
goto K
L:bJ=7
goto M
N:eF=28
goto O
P:eH=1167
goto Q
R:Fn29337(m,c+8,eE+bJ<<6)
a=m.M
iS= *_i32(a,uint32(c)+8)
*_i32(a,uint32(eG))=iS
goto U
S:eI=1220
goto T
h:hX=0
*_i32(a,uint32(l1)+uint32(_consts[86]))=hX
*_u8(a,uint32(l1)+uint32(_consts[87]))=uint8(hX)
hY= *_i32(a,uint32(l1)+uint32(_consts[88]))
if hY!=0{goto am
}
an:hZ=0
base.MemoryFill(m,l1+86440,hZ,int32(4096))
*_u8(a,uint32(l4)+32)=uint8(hZ)
dU=9223372036854775807
*_i64(a,uint32(l4)+24)=dU
*_i64(a,uint32(l4)+16)=dU
*_i64(a,uint32(l4)+8)=dU
*_i64(a,uint32(l4))=2147483647
m.G0=e+128
return
V:bK=0
goto t
W:bK=1
goto t
b:bU=0
*_i32(a,uint32(l1)+uint32(_consts[89]))=bU
*_i32(a,uint32(l1)+uint32(_consts[90]))=bU
if l7==bU{goto h
}
ji= *_i32(a,uint32(l0)+uint32(_consts[91]))
if ji==0{goto h
}
L= *_i32(a,uint32(l0)+uint32(_consts[92]))
ff= *_i32(a,uint32(l0)+uint32(_consts[68]))
jj=int32(*_u8(a,uint32(ff)+77))
if jj!=0{goto ao
}
bV=3
ap:b=int32(*_u8(a,uint32(ff)+28))
fg=0
*_i32(a,uint32(l1)+uint32(_consts[93]))=L
if fg<bV{goto aq
}
bW=fg
ar:if 3<=bW{goto as
}
fh=bW
at:fi=int32(1)<<(uint(b)%32)
aF=0
N=aF
bX=aF
bY=L+40
au:if N!=fh*72{goto av
}
jm= *_i32(a,uint32(l0)+uint32(_consts[94]))
fo= -1
jn= *_i32(a,uint32(l0)+uint32(_consts[68]))
aG= *_i32(a,uint32(jn)+36)
fp=(jm+int32(int64(fo<<(uint(aG)%32))^int64(fo)))>>(uint(aG)%32)*(l5>>(uint(aG)%32))+l6>>(uint(aG)%32)
b2= *_i32(a,uint32(l0)+uint32(_consts[95]))
P= *_i32(a,uint32(l0)+uint32(_consts[96]))
jo= *_i32(a,uint32(l0)+uint32(_consts[97]))
if jo==0{goto w
}
jp=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
if jp!=1{goto w
}
jq= *_i32(a,uint32(l0)+uint32(_consts[99]))
jr= *_i32(a,uint32(jq+fp<<2))
d=jr
a: *_i32(a,uint32(l1)+uint32(_consts[100]))=d
gP= *_i32(a,uint32(l1)+uint32(_consts[101]))
gQ=256-P
if d<gQ{goto aw
}
gR=gQ
ax:if d<P{goto ay
}
gS=gR
az:c8=gS-gP
gT=c8>>31
kV=base.I32_div_s(P,int32(4))
gU=0
gV=(c8^gT-gT+kV)&(gU-P)
if c8<gU{goto aA
}
gW=gV
aB:gX=gW+gP
if gX<=1{goto aC
}
c9=gX
aD:kW= *_i32(a,uint32(l0)+uint32(_consts[95]))
gY=c9-kW
*_i32(a,uint32(l1)+uint32(_consts[102]))=gY
kX= *_i32(a,uint32(l0)+uint32(_consts[103]))
if kX!=0{goto aE
}
gZ=0
aF: *_i32(a,uint32(l1)+uint32(_consts[104]))=gZ
Fn29348(m,l0,l2,l1,l5,l6,b)
a=m.M
kY= *_i32(a,uint32(l1)+uint32(_consts[69]))
da= *_i32(a,uint32(kY))
kZ=int32(*_u16(a,uint32(da)+155))
g0=kZ& -8
*_u16(a,uint32(da)+155)=uint16(g0)
k0=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
if k0!=0{goto aG
}
aH:k5= *_i32(a,uint32(l1)+uint32(_consts[69]))
hh= *_i32(a,uint32(k5))
k6= *_i32(a,uint32(l0)+uint32(_consts[103]))
if k6!=0{goto aI
}
k7= *_i32(a,uint32(l0)+uint32(_consts[95]))
hi=k7
aJ: *_i32(a,uint32(hh)+4)=hi
k8=int32(*_u16(a,uint32(hh)+155))
hj=0
Fn27462(m,l0,l1,k8&7,hj)
a=m.M
k9= *_i32(a,uint32(l1)+uint32(_consts[106]))
hk= *_i32(a,uint32(l1)+uint32(_consts[104]))
*_i32(a,uint32(l1)+uint32(_consts[106]))=k9|base.B2i32(hk!=hj)
la=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if la!=1{goto m
}
lb= *_i32(a,uint32(l0)+uint32(_consts[103]))
if lb==0{goto m
}
hl=0
hm= -63
hn= *_i32(a,uint32(l0)+uint32(_consts[108]))
lc=base.I32_div_s(hn,int32(2))
ld=base.I32_div_s(hk,int32(4))
ho=(lc+ld)&(hl-hn)
if ho<=hm{goto aK
}
dl=ho
aL:if 63<=dl{goto aM
}
dm=dl
aN:hp= *_i32(a,uint32(l0)+uint32(_consts[68]))
le=int32(*_u8(a,uint32(hp)+77))
if le!=0{goto aO
}
hq=4
aP:bb= *_i32(a,uint32(hp)+32)
dn=l5
bc=hl
aQ:lf= *_i32(a,uint32(l0)+uint32(_consts[82]))
hr=lf-l5
if bb<hr{goto aR
}
hs=hr
aS:if hs<=bc{goto m
}
do=l6
bd=0
aT:lg= *_i32(a,uint32(l0)+uint32(_consts[94]))
ht=lg-l6
if bb<ht{goto aU
}
hu=ht
aV:if hu<=bd{goto aW
}
lh= *_i32(a,uint32(l0)+uint32(_consts[109]))
hw= *_i32(a,uint32(l0)+uint32(_consts[110]))
hx=160
*_u8(a,uint32(lh+(l6+bd+hw*(l5+bc))*hx)+150)=uint8(dm)
dp=hq
dq=(do+hw*dn)*hx+151
aX:if dp!=0{goto aY
}
hz=1
do=do+hz
bd=bd+hz
goto aT
X: *_i64(a,uint32(l1)+uint32(_consts[77]))=72340172838076673
goto b
Y:eQ=eO
goto Z
aa:eT=eR
goto ab
ad:J=0
bP=e-4
aZ:if J==6{goto a0
}
e9=J+1
*_i32(a,uint32(e+J<<2))=e9
K=bP
bT=J
a1:if 0<bT{goto a2
}
J=e9
bP=bP+4
goto aZ
af:aB=int32(int64(aB)+int64(int32(1)<<(uint(az)%32)))
goto ac
ah:eZ=bO<<3
lX= *_i64(a,uint32(eZ+(eY+80)))
*_i64(a,uint32(e+eZ))=lX-h0
I=8
a3:if I!=56{e0=e- -64+I
lY= *_i64(a,uint32(e0))
lZ= *_i64(a,uint32(I+e))
*_i64(a,uint32(e0))=lY+lZ
I=I+8
goto a3
}
aC=aC+jd
goto ae
ai:e2=bO
goto aj
ak:h1=dK
goto al
a0:jf=257
*_u16(a,uint32(l1)+uint32(_consts[77]))=uint16(jf)
e3=0
aE=e3
bQ=e-4
bR=e3
a4:if aE==6{goto b
}
e4=bQ+4
e5= *_i32(a,uint32(e4))
e6=l1+85376+e5
e7=1
*_u8(a,uint32(e6+e7))=uint8(e7)
if uint32(aE)<3{bS=bR
goto x
}
if bR!=0{goto y
}
dM= *_i64(a,uint32(e- -64+e5<<3))
if dM==0{goto y
}
h2=63
h3=dM>>(uint(h2)%64)
jg= *_i32(a,uint32(bQ))
h4= *_i64(a,uint32(e- -64+jg<<3))
h5=h4>>(uint(h2)%64)
if uint64(int64(uint64(h4^h5-h5)>>3))<=uint64(dM^h3-h3){bS=0
goto x
}
y:e8=1
jh=0
*_u8(a,uint32(e6+e8))=uint8(jh)
bS=e8
x:aE=aE+1
bQ=e4
bR=bS
goto a4
a2:fa=e- -64
fb= *_i32(a,uint32(K))
fc=3
l8= *_i64(a,uint32(fa+fb<<(uint(fc)%32)))
fd=K+4
fe= *_i32(a,uint32(fd))
l9= *_i64(a,uint32(fa+fe<<(uint(fc)%32)))
if l9<l8{goto a5
}
a6:K=K-4
bT=bT-1
goto a1
a5: *_i32(a,uint32(K))=fe
*_i32(a,uint32(fd))=fb
goto a6
ao:bV=1
goto ap
aq:bW=bV
goto ar
as:fh=3
goto at
av:bZ=0
b0=2
b1=base.B2i32(N!=bZ)<<(uint(b0)%32)
jk= *_i32(a,uint32(L+16+b1))
jl= *_i32(a,uint32(b1+(L+24)))
fj= *_i32(a,uint32(bY))
O=l1+N
fk= *_i32(a,uint32(b1+(L+32)))
*_i32(a,uint32(O+40))=fk
*_i32(a,uint32(O+36))=jl
*_i32(a,uint32(O+32))=jk
*_i32(a,uint32(O+28))=fj
fl=l1+bX
fm= *_i32(a,uint32(fl+248))
fn= *_i32(a,uint32(fl+244))
*_i32(a,uint32(O+24))=fj+fk*((l5-base.B2i32(fm!=bZ)&l5&base.B2i32(fi&131077!=aF))<<(uint(b0)%32)>>(uint(fm)%32))+(l6-base.B2i32(fn!=bZ)&l6&base.B2i32(fi&65539!=aF))<<(uint(b0)%32)>>(uint(fn)%32)
N=N+72
bX=bX+1336
bY=bY+4
goto au
w:js= *_i32(a,uint32(l0)+uint32(_consts[111]))
if js==0{goto i
}
jt=int32(*_u8(a,uint32(l0)+uint32(_consts[112])))
if jt&1==0{goto i
}
ju= *_i32(a,uint32(l0)+uint32(_consts[113]))
if ju==0{goto i
}
jv= *_i32(a,uint32(l0)+uint32(_consts[114]))
if jv==0{goto i
}
jw= *_i32(a,uint32(l0)+uint32(_consts[115]))
if jw==0{d=b2
goto a
}
jx=Fn27585(m,l0,l1,0,b,l5,l6)
a=m.M
jy= *_i32(a,uint32(l0)+uint32(_consts[114]))
fq= *_i32(a,uint32(jy+fp<<3))
if fq== -1{goto a7
}
fr=fq
a8:d=fr
goto a
i:fs=int32(*_u8(a,uint32(l0)+uint32(_consts[116])))
switch fs-1{case 0:goto a9
case 1:goto ba
case 2:goto bb
case 3:goto bc
default:}
kR=int32(*_u8(a,uint32(l0)+uint32(_consts[117])))
if kR!=0{goto z
}
if fs!=6{d=b2
goto a
}
kS=Fn27445(m,l0,l1)
a=m.M
kT=m.ExcPending
if kT!=0{goto bd
}
d=kS
goto a
a7:fr=jx
goto a8
z:kU= *_i32(a,uint32(l0)+uint32(_consts[95]))
d=kU
goto a
be:kQ=int32(*_u8(a,uint32(l0)+uint32(_consts[117])))
if kQ!=1{d=b2
goto a
}
goto z
bc:ae= *_i32(a,uint32(l0)+uint32(_consts[95]))
if ae==0{c7=ae
goto A
}
if ae==255{c7=ae
goto A
}
c4=1
kI= *_i32(a,uint32(l0)+uint32(_consts[118]))
kJ= *_i32(a,uint32(l0)+uint32(_consts[68]))
gL=int32(*_u8(a,uint32(kJ)+28))
kK=int32(*_u8(a,uint32(gL)+uint32(_consts[119])))
kL=base.I32_div_s(l5,kK)
c5=int32(*_u8(a,uint32(gL)+uint32(_consts[120])))
kM= *_i32(a,uint32(l0)+uint32(_consts[94]))
kN=base.I32_div_s(c5+kM-c4,c5)
gM=2
kO=base.I32_div_s(l6,c5)
kP= *_i32(a,uint32(kI+kL*kN<<(uint(gM)%32)+kO<<(uint(gM)%32)))
gN=ae+kP
if gN<=c4{goto bf
}
c6=gN
bg:if 255<=c6{goto bh
}
gO=c6
bi:c7=gO
A:d=c7
goto a
bb:j4= *_i32(a,uint32(l0)+uint32(_consts[121]))
if j4!=0{goto bj
}
kf= *_i32(a,uint32(l0)+uint32(_consts[68]))
cP= *_i32(a,uint32(kf)+72)
h= *_i32(a,uint32(l0)+uint32(_consts[95]))
d8=float64(1)
ma= *_i64(a,uint32(l0)+uint32(_consts[122]))
gg=int32(*_u8(a,uint32(b)+uint32(_consts[120])))
cQ=Fn27444(m,l0,b,l5,l6)
a=m.M
gh=int32(*_u8(a,uint32(b)+uint32(_consts[119])))
aX=int32(uint32(gh)>>1)
if aX<=l5{goto bk
}
aY=cQ
bl:kg= *_i32(a,uint32(l0)+uint32(_consts[82]))
if l5<=kg-(aX+gh){goto bm
}
aZ=aY
bn:a0=int32(uint32(gg)>>1)
if a0<=l6{goto bo
}
a1=aZ
bp:kh= *_i32(a,uint32(l0)+uint32(_consts[94]))
if l6<=kh-(a0+gg){goto bq
}
gr=a1
br:d9=base.F64_div(d8,base.F64_div(base.F64_convert_i64_s(ma),base.F64_convert_i32_u(gr)))
ki=int32(*_u8(a,uint32(b)+uint32(_consts[120])))
kj=int32(*_u8(a,uint32(b)+uint32(_consts[119])))
kk= *_i32(a,uint32(l0)+uint32(_consts[123]))
kl=int32(*_u8(a,uint32(l0)+uint32(_consts[124])))
a2=int32(*_u8(a,uint32(kl)+uint32(_consts[120])))
aa=l5
as=float64(10)
bs:if aa<l5+kj{goto bt
}
if base.F64_lt(as,float64(1))!=0{goto bu
}
bu=as
bv:if base.F64_lt(d9,bu)!=0{goto bw
}
eb=bu
bx:ec=base.F64_div(d8,eb)
ed=float64(4)
if base.F64_lt(ec,ed)!=0{goto by
}
bv=ed
bz:ee=float64(0.25)
if base.F64_gt(bv,ee)!=0{goto bA
}
ef=ee
bB:gt=0
cR=Fn27028(m,h,gt,cP)
a=m.M
a3=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_div(base.F64_convert_i32_s(cR),base.F64_sqrt(ef))))
if a3!=cR{goto bC
}
cU=gt
bD:gu= *_i32(a,uint32(l0)+uint32(_consts[96]))
gv=gu*20-1
if cU<gv{goto bE
}
cV=gv
bF:gw=gu*-20|1
if gw<cV{goto bG
}
gx=gw
bH:kt= *_i32(a,uint32(l0)+uint32(_consts[95]))
gH=h
c2=gx+kt
bI:gI=0
if gI<c2{goto bJ
}
c3=gI
bK:if 255<=c3{goto bL
}
ba=c3
bM:if uint32(ba)<=1{goto bN
}
gJ=ba
bO:if 0<gH{goto bP
}
gK=ba
bQ:d=gK
goto a
a9:j2=int32(*_u8(a,uint32(l0)+uint32(_consts[125])))
if j2!=1{goto be
}
j3=Fn27585(m,l0,l1,0,b,l5,l6)
a=m.M
d=j3
goto a
ba:jz= *_i32(a,uint32(l0)+uint32(_consts[71]))
if 2<=uint32(jz){goto bR
}
dW=float64(10)
bS:ft=1
jA= *_i32(a,uint32(l1)+24)
b3= *_i32(a,uint32(l1)+40)
jB= *_i32(a,uint32(l1)+uint32(_consts[93]))
jC= *_i32(a,uint32(jB)+140)
b4=3
jD=int32(*_u8(a,uint32(b)+uint32(_consts[126])))
fu=int32(uint32(jD)>>(uint(b4)%32))
jE=int32(*_u8(a,uint32(b)+uint32(_consts[127])))
fv=int32(uint32(jE)>>(uint(b4)%32))
b5=0
jF=m.G0
o=jF-256
m.G0=o
if b5<fu{goto bT
}
fw=b5
bU:fx=0
if fx<fv{goto bV
}
fy=fx
bW:aH=b5
dN=0
bX:if aH!=fw{goto bY
}
m.G0=o+256
jX=int32(*_u8(a,uint32(b)+uint32(_consts[128])))
f=base.F64_convert_i32_u(int32(uint32(base.I32_wrap_i64(dN)<<8)>>(uint(jX)%32)))
bk=float64(0)
aj=base.I64_reinterpret_f64(f)
if aj<=4601133429810003967{goto bZ
}
if uint64(aj)<=9218868437227405311{goto B
}
am=f
n:an=base.F64_sub(am,dW)
h7=base.I64_reinterpret_f64(an)
f6=base.I32_wrap_i64(int64(uint64(h7)>>52))&2047
if uint32(f6)<=1074{goto b0
}
d6=an
b1:d7=d6
b2:f7=base.I32_trunc_sat_f64_s(d7)
if f7<= -4{goto b3
}
cJ=f7
b4:if 0<cJ{goto b5
}
cK=cJ
b6: *_i32(a,uint32(l1)+uint32(_consts[90]))=cK
v= *_i32(a,uint32(l0)+uint32(_consts[95]))
f8=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
jY= *_i32(a,uint32(cK<<2)+uint32(_consts[129]))
bn= *_f64(a,uint32(jY<<3)+uint32(_consts[130]))
cL=Fn29486(m,l0,f8,v,float64(1),0)
a=m.M
jZ= *_i32(a,uint32(l0)+uint32(_consts[131]))
j0= *_i32(a,uint32(l0)+uint32(_consts[132]))
X=j0
aU=jZ
b7:if X<aU{goto b8
}
cO=X-v
if v==0-cO{goto b9
}
gc=cO
ca:if v!=0{goto cb
}
gd=cO
cc:d=gd+v
goto a
bR:ih= *_f64(a,uint32(l0)+uint32(_consts[133]))
dW=ih
goto bS
bT:fw=fu
goto bU
bV:fy=fv
goto bW
bY:aI=0
dO=dN
cd:if aI==fy{goto ce
}
fz=jA+aH*(b3<<3)+aI<<3
aJ=0
jG=m.G0
g=jG-512
m.G0=g
if int32(uint32(jC)>>(uint(b4)%32))&ft==aJ{goto cf
}
fA=1
ca=fz<<(uint(fA)%32)
cb=aJ
cc=o
cg:if cb==8{goto C
}
cd=cc
aL=0
ch:if aL!=16{goto ci
}
ca=ca+b3<<(uint(fA)%32)
cb=cb+1
cc=cc+32
goto cg
ce:aH=aH+1
dN=dO
goto bX
C:fC=8
p=fC
Q=fC
ce=aJ
cj:if ce!=3{goto ck
}
m.G0=g+512
f2=0
cG=o
cH=f2
aQ=f2
cl:if aQ!=8{goto cm
}
aI=aI+1
dO=dO+base.I64_extend_i32_u(cH)
goto cd
cf:b6=fz
b7=aJ
b8=o
cn:if b7==8{goto C
}
b9=b8
aK=0
co:if aK==8{b6=b6+b3
b7=b7+1
b8=b8+32
goto cn
}
jH=int32(*_u8(a,uint32(b6+aK)))
*_i32(a,uint32(b9))=jH<<2
b9=b9+4
aK=aK+1
goto co
ci:jI=int32(*_u16(a,uint32(ca+aL)))
fB=2
*_i32(a,uint32(cd))=jI<<(uint(fB)%32)
cd=cd+4
aL=aL+fB
goto ch
cp:p=fD
Q=fE
ce=ce+1
goto cj
ck:u=1
fD=(p+u)>>(uint(u)%32)
fE=(Q+u)>>(uint(u)%32)
fF=2
cf=fE<<(uint(fF)%32)
fG=Q<<(uint(fF)%32)
fH=int32(uint32(Q)>>(uint(u)%32))
aM=0
cq:if p==aM{goto cr
}
aN=o+aM<<5
if fG!=0{goto cs
}
ct:fN=aN+cf
R=g
S=aN
ch=fH-u
cu:fO=S+cf
ci= *_i32(a,uint32(R))
fP=ci<<1
if ch!=0{goto cv
}
*_i32(a,uint32(S))=fP
jL= *_i32(a,uint32(R+4))
*_i32(a,uint32(fO))=jL-ci
cl=fH
cn=fN
co=aN
cp=fN
ck=cl
cm=cn
T=co
fS=cp
cw:if ck!=0{goto cx
}
aM=aM+1
goto cq
cy:aO=o
cr=0
cz:if cr==Q{goto cp
}
cs=fM
ct=aO
cu=p
cA:if cu!=0{goto cB
}
U=fM
V=g
cv=fJ-fI
cC:fU=V+cg
aP= *_i32(a,uint32(U))
if cv!=0{goto cD
}
*_i32(a,uint32(V))=aP
jS= *_i32(a,uint32(U+4))
fZ=1
*_i32(a,uint32(fU))=(jS-aP+fZ)>>(uint(fZ)%32)
cx=fJ
cz=fL
cA=g
cB=fL
cw=cx
cy=cz
W=cA
f0=cB
cE:if cw!=0{goto cF
}
cD=g
cE=aO
cF=p
cG:if cF==0{goto cH
}
jW= *_i32(a,uint32(cD))
*_i32(a,uint32(cE))=jW
cD=cD+4
cE=cE+32
cF=cF-1
goto cG
cr:fI=1
fJ=int32(uint32(p)>>(uint(fI)%32))
fK=2
cg=fD<<(uint(fK)%32)
fL=g+cg
fM=g+p<<(uint(fK)%32)
goto cy
cs:base.MemoryCopy(m,g,aN,fG)
goto ct
cv: *_i32(a,uint32(S))=fP
fQ=4
jJ= *_i32(a,uint32(R+fQ))
fR=R+8
jK= *_i32(a,uint32(fR))
cj=1
*_i32(a,uint32(fO))=jJ-(ci+jK+cj)>>(uint(cj)%32)
R=fR
S=S+fQ
ch=ch-cj
goto cu
cx:jM= *_i32(a,uint32(T))
jN= *_i32(a,uint32(fS))
jO= *_i32(a,uint32(T+cf))
cq=1
*_i32(a,uint32(T))=jM+(jN+jO+cq)>>(uint(cq)%32)
fT=4
cl=ck-cq
cn=cm+fT
co=T+fT
cp=cm
ck=cl
cm=cn
T=co
fS=cp
goto cw
cH:aO=aO+4
cr=cr+1
goto cz
cB:jP= *_i32(a,uint32(ct))
*_i32(a,uint32(cs))=jP
cs=cs+4
ct=ct+32
cu=cu-1
goto cA
cD: *_i32(a,uint32(V))=aP
fV=4
jQ= *_i32(a,uint32(U+fV))
fW=1
fX=U+8
jR= *_i32(a,uint32(fX))
fY=2
*_i32(a,uint32(fU))=(jQ<<(uint(fW)%32)-(aP+jR)+fY)>>(uint(fY)%32)
U=fX
V=V+fV
cv=cv-fW
goto cC
cF:jT= *_i32(a,uint32(W))
jU= *_i32(a,uint32(f0))
jV= *_i32(a,uint32(W+cg))
cC=1
*_i32(a,uint32(W))=jT+(jU+jV+cC)>>(uint(cC)%32)
f1=4
cx=cw-cC
cz=cy+f1
cA=W+f1
cB=cy
cw=cx
cy=cz
W=cA
f0=cB
goto cE
cm:aR=0
cI=cG
aS=cH
cI:if aR==8{goto cJ
}
if base.B2i32(uint32(aR)<4)&base.B2i32(uint32(aQ)<=3)==0{goto cK
}
f5=aS
cL:aR=aR+1
cI=cI+4
aS=f5
goto cI
cJ:cG=cG+32
cH=aS
aQ=aQ+1
goto cl
cK:f3= *_i32(a,uint32(cI))
f4=f3>>31
f5=aS+(f3^f4-f4)
goto cL
D:am=d3
goto n
E:bl=base.F64_div(r,base.F64_add(r,float64(2)))
d2=base.F64_mul(r,base.F64_mul(r,float64(0.5)))
bm=base.F64_mul(bl,bl)
s=base.F64_mul(bm,bm)
d3=base.F64_add(base.F64_mul(d0,float64(0.6931471803691238)),base.F64_add(r,base.F64_sub(base.F64_add(base.F64_mul(bl,base.F64_add(d2,base.F64_add(base.F64_mul(s,base.F64_add(base.F64_mul(s,base.F64_add(base.F64_mul(s,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(bm,base.F64_add(base.F64_mul(s,base.F64_add(base.F64_mul(s,base.F64_add(base.F64_mul(s,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),d1),d2)))
goto D
B:al=base.F64_add(f,float64(1))
h6=base.I64_reinterpret_f64(al)
aT=base.I32_wrap_i64(int64(uint64(h6)>>32))+614242
if uint32(aT)<=1129316351{goto cM
}
dY=bk
cN:dZ=base.F64_convert_i32_s(int32(uint32(aT)>>20)-1023)
r=base.F64_add(base.F64_reinterpret_i64(h6&4294967295|base.I64_extend_i32_u(aT&1048575+1072079006)<<32),float64(-1))
d0=dZ
d1=base.F64_add(base.F64_mul(dZ,float64(1.9082149292705877e-10)),dY)
goto E
bZ:if 13830554455654793216<=uint64(aj){goto cO
}
if uint32(base.I32_wrap_i64(int64(uint64(aj)>>31)))<2034237440{goto cP
}
if 13822319959671308288<=uint64(aj){goto B
}
r=f
d0=bk
d1=bk
goto E
cO:if base.F64_eq(f,float64(-1))!=0{d3=math.Float64frombits(uint64(0xfff0000000000000))
goto D
}
am=base.F64_div(base.F64_sub(f,f),float64(0))
goto n
cP:am=f
goto n
cM:if 1074790399<uint32(aT){goto cQ
}
dX=base.F64_sub(f,base.F64_add(al,float64(-1)))
cR:dY=base.F64_div(dX,al)
goto cN
cQ:dX=base.F64_add(base.F64_sub(f,al),float64(1))
goto cR
b0:if uint32(f6)<=1021{goto cS
}
ao=base.F64_abs(an)
ap=base.F64_sub(base.F64_add(base.F64_add(ao,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),ao)
if base.F64_gt(ap,float64(0.5))!=0{goto cT
}
d4=base.F64_add(ao,ap)
if base.F64_le(ap,float64(-0.5))==0{aq=d4
goto F
}
aq=base.F64_add(d4,float64(1))
F:if h7<0{goto cU
}
d5=aq
cV:d6=d5
goto b1
cS:d7=base.F64_mul(an,float64(0))
goto b2
cT:aq=base.F64_add(base.F64_add(ao,ap),float64(-1))
goto F
cU:d5=base.F64_neg(aq)
goto cV
b3:cJ= -4
goto b4
b5:cK=ft
goto b6
b8:f9=1
cM=(X+aU)>>(uint(f9)%32)
cN=Fn29486(m,l0,f8,cM,float64(1),0)
a=m.M
j1=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(bn,base.F64_convert_i32_s(cL)))<cN)
if base.I32_trunc_sat_f64_s(base.F64_mul(bn,base.F64_convert_i32_s(cL)))<cN{goto cW
}
ga=X
cX:if base.I32_trunc_sat_f64_s(base.F64_mul(bn,base.F64_convert_i32_s(cL)))<cN{goto cY
}
gb=cM
cZ:X=ga
aU=gb
goto b7
cW:ga=cM+f9
goto cX
cY:gb=aU
goto cZ
b9:gc=1-v
goto ca
cb:gd=gc
goto cc
c0:ku=int32(*_u8(a,uint32(b)+uint32(_consts[120])))
kv=int32(*_u8(a,uint32(b)+uint32(_consts[119])))
kw= *_i32(a,uint32(l0)+uint32(_consts[123]))
kx=int32(*_u8(a,uint32(l0)+uint32(_consts[124])))
a6=int32(*_u8(a,uint32(kx)+uint32(_consts[120])))
ac=l5
au=float64(10)
c1:if ac<l5+kv{goto c2
}
ij= *_f64(a,uint32(l0)+uint32(_consts[134]))
aw=base.F64_div(base.F64_sub(base.F64_mul(bo,ij),ar),ar)
ak=base.I64_reinterpret_f64(aw)
y=base.I32_wrap_i64(int64(uint64(ak)>>52))&2047
if 63<=uint32(y-969){goto c3
}
gA=y
c4:eh= *(*float64)(unsafe.Add(a,_consts[135]))
ei=base.F64_add(aw,eh)
D=base.F64_sub(aw,base.F64_sub(ei,eh))
bx=base.F64_mul(D,D)
im= *(*float64)(unsafe.Add(a,_consts[136]))
in= *(*float64)(unsafe.Add(a,_consts[137]))
io= *(*float64)(unsafe.Add(a,_consts[138]))
ip= *(*float64)(unsafe.Add(a,_consts[139]))
iq= *(*float64)(unsafe.Add(a,_consts[140]))
dP=base.I64_reinterpret_f64(ei)
gB=base.I32_wrap_i64(dP)<<4&2032
ir= *_f64(a,uint32(gB)+uint32(_consts[141]))
by=base.F64_add(base.F64_mul(base.F64_mul(bx,bx),base.F64_add(base.F64_mul(D,im),in)),base.F64_add(base.F64_mul(bx,base.F64_add(base.F64_mul(D,io),ip)),base.F64_add(base.F64_mul(D,iq),ir)))
mb= *_i64(a,uint32(gB)+uint32(_consts[142]))
dQ=mb+dP<<45
if gA==0{goto c5
}
eq=base.F64_reinterpret_i64(dQ)
j=base.F64_add(base.F64_mul(eq,by),eq)
c:kD= *_i32(a,uint32(l0)+uint32(_consts[68]))
cW= *_i32(a,uint32(kD)+72)
i= *_i32(a,uint32(l0)+uint32(_consts[95]))
ax=float64(1)
er=base.F64_div(ax,base.F64_mul(j,j))
if base.F64_lt(au,ax)!=0{goto c6
}
bA=au
c7:if base.F64_lt(er,bA)!=0{goto c8
}
es=bA
c9:gC=0
cX=Fn27028(m,i,gC,cW)
a=m.M
a7=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_div(base.F64_convert_i32_s(cX),base.F64_sqrt(base.F64_div(ax,es)))))
if a7!=cX{goto da
}
c0=gC
db:kG= *_i32(a,uint32(l0)+uint32(_consts[96]))
gD=kG*10
gE=gD-1
if c0<gE{goto dc
}
c1=gE
dd:gF=1-gD
if gF<c1{goto de
}
gG=gF
df:kH= *_i32(a,uint32(l0)+uint32(_consts[95]))
gH=i
c2=gG+kH
goto bI
bj:j5=int32(*_u8(a,uint32(b)+uint32(_consts[120])))
j6=int32(*_u8(a,uint32(l0)+uint32(_consts[124])))
w=int32(*_u8(a,uint32(j6)+uint32(_consts[120])))
Y=l5
ar=dV
bo=dV
dg:if l5+j5<=Y{goto c0
}
j7=int32(*_u8(a,uint32(b)+uint32(_consts[119])))
Z=l6
bp=ar
bq=bo
dh:if l6+j7<=Z{goto di
}
j8= *_i32(a,uint32(l0)+uint32(_consts[143]))
ge= *_i32(a,uint32(l0)+uint32(_consts[123]))
j9=base.I32_div_s(Y,w)
gf=3
ka=base.I32_div_s(Z,w)
ii= *_f64(a,uint32(j8+ge*j9<<(uint(gf)%32)+ka<<(uint(gf)%32)))
kb= *_i32(a,uint32(l0)+uint32(_consts[144]))
br=bp
aV=0
dj:if uint32(aV)<=3{goto dk
}
Z=Z+4
bp=br
bq=base.F64_add(bq,ii)
goto dh
di:Y=Y+4
ar=bp
bo=bq
goto dg
dk:kc=base.I32_div_s(Y+aV,w)
aW=0
bs=br
dl:if!(4<=uint32(aW)){kd=base.I32_div_s(Z+aW,w)
ke= *_i32(a,uint32(kb+kc*ge<<2+kd<<2))
aW=aW+w
bs=base.F64_add(bs,base.F64_convert_i32_s(ke))
goto dl
}
br=bs
aV=w+aV
goto dj
bk:gi=Fn27444(m,l0,b,l5-aX,l6)
a=m.M
if uint32(cQ)<uint32(gi){goto dm
}
gj=gi
dn:aY=gj
goto bl
dm:gj=cQ
goto dn
bm:gk=Fn27444(m,l0,b,l5+aX,l6)
a=m.M
if uint32(aY)<uint32(gk){goto do
}
gl=gk
dp:aZ=gl
goto bn
do:gl=aY
goto dp
bo:gm=Fn27444(m,l0,b,l5,l6-a0)
a=m.M
if uint32(aZ)<uint32(gm){goto dq
}
gn=gm
dr:a1=gn
goto bp
dq:gn=aZ
goto dr
bq:gp=Fn27444(m,l0,b,l5,l6+a0)
a=m.M
if uint32(a1)<uint32(gp){goto ds
}
gq=gp
dt:gr=gq
goto br
ds:gq=a1
goto dt
bt:ab=l6
k=as
du:if l6+ki<=ab{goto dv
}
km= *_i32(a,uint32(l0)+uint32(_consts[82]))
if km<=aa{at=k
goto o
}
kn= *_i32(a,uint32(l0)+uint32(_consts[94]))
if kn<=ab{at=k
goto o
}
ko= *_i32(a,uint32(l0)+uint32(_consts[145]))
kp=base.I32_div_s(aa,a2)
gs=56
kq=base.I32_div_s(ab,a2)
bt= *_f64(a,uint32(ko+kp*kk*gs+kq*gs)+48)
if base.F64_lt(bt,float64(1))!=0{at=k
goto o
}
if base.F64_gt(k,bt)!=0{goto dw
}
ea=k
dx:at=ea
o:ab=ab+a2
k=at
goto du
dv:aa=aa+a2
as=k
goto bs
dw:ea=bt
goto dx
bu:bu=float64(1)
goto bv
bw:eb=d9
goto bx
by:bv=ec
goto bz
bA:ef=bv
goto bB
bC:if a3<cR{goto dy
}
if 254<h{x=h
goto f
}
cT=h
dz:a5=cT+1
ks=Fn27028(m,a5,0,cP)
a=m.M
if 253<cT{x=a5
goto f
}
if ks<a3{cT=a5
goto dz
}
x=a5
f:cU=x-h
goto bD
dy:if h<=0{x=h
goto f
}
cS=h
dA:a4=cS-1
kr=Fn27028(m,a4,0,cP)
a=m.M
if uint32(cS)<2{x=a4
goto f
}
if a3<kr{cS=a4
goto dA
}
x=a4
goto f
bE:cV=cU
goto bF
bG:gx=cV
goto bH
c2:ad=l6
l=au
dB:if l6+ku<=ad{goto dC
}
ky= *_i32(a,uint32(l0)+uint32(_consts[82]))
if ky<=ac{av=l
goto p
}
kz= *_i32(a,uint32(l0)+uint32(_consts[94]))
if kz<=ad{av=l
goto p
}
kA= *_i32(a,uint32(l0)+uint32(_consts[145]))
kB=base.I32_div_s(ac,a6)
gy=56
kC=base.I32_div_s(ad,a6)
bw= *_f64(a,uint32(kA+kB*kw*gy+kC*gy)+48)
if base.F64_lt(bw,float64(1))!=0{av=l
goto p
}
if base.F64_gt(l,bw)!=0{goto dD
}
eg=l
dE:av=eg
p:ad=ad+a6
l=av
goto dB
dC:ac=ac+a6
au=l
goto c1
dD:eg=bw
goto dE
c3:if uint32(y)<969{goto dF
}
if uint32(y)<1033{goto G
}
if ak== -4503599627370496{goto dG
}
if y==2047{goto dH
}
if 0<=ak{goto dI
}
if uint64(ak)<13875814752300564480{goto G
}
il=Fn37870(m,0)
a=m.M
j=il
goto c
dF:j=float64(1)
goto c
G:if uint64(ak<<1)<=9302747980287180800{goto dJ
}
gz=0
dK:gA=gz
goto c4
dG:j=float64(0)
goto c
dH:j=base.F64_add(aw,float64(1))
goto c
dI:ik=Fn37871(m,0)
a=m.M
j=ik
goto c
dJ:gz=y
goto dK
c5:if dP&2147483648==0{goto dL
}
bz=base.F64_reinterpret_i64(dQ+4602678819172646912)
el=base.F64_mul(bz,by)
E=base.F64_add(el,bz)
if base.F64_lt(E,float64(1))!=0{goto dM
}
eo=E
dN:ep=base.F64_mul(eo,float64(2.2250738585072014e-308))
dO:j=ep
goto c
dL:ej=base.F64_reinterpret_i64(dQ-4503599627370496)
ek=base.F64_add(base.F64_mul(ej,by),ej)
ep=base.F64_add(ek,ek)
goto dO
dM:em=float64(1)
en=base.F64_add(E,em)
eo=base.F64_add(base.F64_add(en,base.F64_add(base.F64_add(el,base.F64_sub(bz,E)),base.F64_add(E,base.F64_sub(em,en)))),float64(-1))
goto dN
c6:bA=ax
goto c7
c8:es=er
goto c9
da:if a7<cX{goto dP
}
if 254<i{z=i
goto g
}
cZ=i
dQ:a9=cZ+1
kF=Fn27028(m,a9,0,cW)
a=m.M
if 253<cZ{z=a9
goto g
}
if kF<a7{cZ=a9
goto dQ
}
z=a9
g:c0=z-i
goto db
dP:if i<=0{z=i
goto g
}
cY=i
dR:a8=cY-1
kE=Fn27028(m,a8,0,cW)
a=m.M
if uint32(cY)<2{z=a8
goto g
}
if a7<kE{cY=a8
goto dR
}
z=a8
goto g
dc:c1=c0
goto dd
de:gG=c1
goto df
bJ:c3=c2
goto bK
bL:ba=255
goto bM
bN:gJ=1
goto bO
bP:gK=gJ
goto bQ
bf:c6=c4
goto bg
bh:gO=255
goto bi
bd:return
aw:gR=d
goto ax
ay:gS=P
goto az
aA:gW=0-gV
goto aB
aC:c9=1
goto aD
aE:gZ=gY
goto aF
aG:g1=0
k1= *_i32(a,uint32(l0)+uint32(_consts[146]))
if k1==g1{goto dS
}
hg=g1
dT:Fn27462(m,l0,l1,hg,0)
a=m.M
goto aH
dS:k2=int32(*_u8(a,uint32(l0)+uint32(_consts[147])))
if k2!=0{goto dU
}
g2=253708
dV:g3= *_i32(a,uint32(l0+g2))
if g3!=0{goto dW
}
dk=0
dX:k4=g0|dk
*_u16(a,uint32(da)+155)=uint16(k4)
hg=dk
goto dT
dU:g2=442776
goto dV
dW:k3= *_i32(a,uint32(l0)+uint32(_consts[82]))
g4=k3-l5
g5=int32(*_u8(a,uint32(b)+uint32(_consts[148])))
if g4<g5{goto dY
}
db=g5
dZ:g6=0
if g6<db{goto d0
}
g7=g6
d1:dc= *_i32(a,uint32(l0)+uint32(_consts[94]))
g8=dc-l6
g9=int32(*_u8(a,uint32(b)+uint32(_consts[149])))
if g8<g9{goto d2
}
dd=g9
d3:ha=0
if ha<dd{goto d4
}
hb=ha
d5:de=8
df=g3+l5*dc+l6
dg=0
d6:if dg!=g7{goto d7
}
dk=de&7
goto dX
dY:db=g4
goto dZ
d0:g7=db
goto d1
d2:dd=g8
goto d3
d4:hb=dd
goto d5
d7:dh=de
di=df
dj=hb
d8:if dj==0{de=dh
df=df+dc
dg=dg+1
goto d6
}
hc=dh&255
hd=int32(*_u8(a,uint32(di)))
if uint32(hc)<uint32(hd){goto d9
}
he=hd
ea:hf=1
dh=he
di=di+hf
dj=dj-hf
goto d8
d9:he=hc
goto ea
aI:hi=c9
goto aJ
m:et=float64(0)
be= *_i32(a,uint32(l0))
hA= *_i32(a,uint32(be)+uint32(_consts[150]))
lj=base.I32_div_s(hA,int32(100))
bf=int32(*_u8(a,uint32(l0)+uint32(_consts[76])))
if 95<uint32(bf){goto d
}
lk= *_i32(a,uint32(be)+uint32(_consts[79]))
ll=int32(*_u8(a,uint32(lk+bf*80)))
if ll==0{goto d
}
dr=int32(*_u8(a,uint32(be+256+bf)))
if 3<uint32(dr){goto d
}
if dr==1{goto d
}
lm=int32(*_u8(a,uint32(l0)+uint32(_consts[80])))
if lm!=0{goto d
}
if 1599<hA{goto eb
}
ds=lj
ec:hB=6
hC= *_i32(a,uint32(be+bf<<2)+1008)
if hB<=hC{goto ed
}
dt=hC
ee:hD=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
hE=4
A=base.I32_div_s(l5,hE)
ln= *_i32(a,uint32(l0)+uint32(_consts[82]))
hF=3
hG=base.I32_div_s(ln+hF,hE)
lo=int32(*_u8(a,uint32(b)+uint32(_consts[151])))
hH=A+int32(uint32(lo+hF)>>2)
if hG<hH{goto ef
}
du=hH
eg:if du<A{goto eh
}
dv=du
ei:hI=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
dw=4
q=base.I32_div_s(l6*hI+dw,int32(32))
lp= *_i32(a,uint32(l0)+uint32(_consts[85]))
hJ=2
dx=3
af=base.I32_div_s((lp+7)>>(uint(hJ)%32)&-2+dx,dw)
lq=int32(*_u8(a,uint32(b)+uint32(_consts[152])))
hK=q+int32(uint32(int32(uint32((lq*hI+dw)&65528)>>(uint(dx)%32))+dx)>>(uint(hJ)%32))
if af<hK{goto ej
}
dy=hK
ek:if dy<q{goto el
}
dz=dy
em:hL=A*af
dA=3
dB=hL<<(uint(dA)%32)+q<<(uint(dA)%32)
bB=et
dC=A
bC=et
en:if dv!=dC{goto eo
}
ls= *_i32(a,uint32(l0)+uint32(_consts[153]))
lt= *_i32(a,uint32(l0)+uint32(_consts[95]))
lu= *_i32(a,uint32(l0)+uint32(_consts[68]))
lv= *_i32(a,uint32(lu)+72)
lw= *_i32(a,uint32(l0)+uint32(_consts[154]))
hM=1
hN= *_i32(a,uint32(l0)+uint32(_consts[71]))
if uint32(hM)<uint32(hN){ag=hM
goto j
}
dF=0
if hN!=0{ag=dF
goto j
}
lx=int32(*_u8(a,uint32(l0)+uint32(_consts[155])))
if lx!=0{ag=dF
goto j
}
ly= *_i32(a,uint32(l0))
lz= *_i32(a,uint32(ly)+uint32(_consts[72]))
if lz==0{ag=dF
goto j
}
lA=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
ag=base.B2i32(lA!=1)
j:lB= *_i32(a,uint32(l0)+uint32(_consts[156]))
lC=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
lD=Fn29522(m,lv,dr,ls+lt,lB,lC)
a=m.M
bi=base.I64_extend_i32_s(lD)
if hD==0{B=bi
goto q
}
if lw!=0{B=bi
goto q
}
if ag==0{B=bi
goto q
}
hO=2
mc=int64(*_i32(a,uint32(dt<<(uint(hO)%32))+uint32(_consts[157])))
h8=7
h9=mc*bi>>(uint(h8)%64)
md=int64(*_i32(a,uint32(ds<<(uint(hO)%32))+uint32(_consts[158])))
B=h9*md>>(uint(h8)%64)+h9
q:ia=2147483647
if ia<=B{goto ep
}
ib=B
eq:if B<=0{goto er
}
hP=base.I32_wrap_i64(ib)
es:lE= *_i32(a,uint32(l0)+uint32(_consts[153]))
lF= *_i32(a,uint32(l1)+uint32(_consts[102]))
lG= *_i32(a,uint32(l0)+uint32(_consts[95]))
lH= *_i32(a,uint32(l0)+uint32(_consts[68]))
lI= *_i32(a,uint32(lH)+72)
lJ= *_i32(a,uint32(l0))
lK=int32(*_u8(a,uint32(l0)+uint32(_consts[76])))
lL=int32(*_u8(a,uint32(lJ+lK)+256))
lM= *_i32(a,uint32(l0)+uint32(_consts[154]))
hQ=1
hR= *_i32(a,uint32(l0)+uint32(_consts[71]))
if uint32(hQ)<uint32(hR){ah=hQ
goto k
}
dG=0
if hR!=0{ah=dG
goto k
}
lN=int32(*_u8(a,uint32(l0)+uint32(_consts[155])))
if lN!=0{ah=dG
goto k
}
lO= *_i32(a,uint32(l0))
lP= *_i32(a,uint32(lO)+uint32(_consts[72]))
if lP==0{ah=dG
goto k
}
lQ=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
ah=base.B2i32(lQ!=1)
k:lR= *_i32(a,uint32(l0)+uint32(_consts[156]))
lS=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
lT=Fn29522(m,lI,lL,lE+(lF+lG),lR,lS)
a=m.M
bj=base.I64_extend_i32_s(lT)
if hD==0{C=bj
goto r
}
if lM!=0{C=bj
goto r
}
if ah==0{C=bj
goto r
}
hS=2
me=int64(*_i32(a,uint32(dt<<(uint(hS)%32))+uint32(_consts[157])))
ic=7
id=me*bj>>(uint(ic)%64)
mf=int64(*_i32(a,uint32(ds<<(uint(hS)%32))+uint32(_consts[158])))
C=id*mf>>(uint(ic)%64)+id
r:ie=2147483647
if ie<=C{goto et
}
ig=C
eu:if C<=0{goto ev
}
hT=base.I32_wrap_i64(ig)
ew:iu=Fn37880(m,base.F64_div(base.F64_convert_i32_s(hT),base.F64_convert_i32_s(hP)))
a=m.M
t=base.F64_sub(iu,base.F64_div(bB,bC))
if base.F64_gt(t,float64(700))!=0{bI=float64(1.7976931348623157e+308)
goto H
}
if base.F64_lt(t,float64(-700))!=0{bI=float64(0)
goto H
}
dR=base.I64_reinterpret_f64(t)
ai=base.I32_wrap_i64(int64(uint64(dR)>>52))&2047
if uint32(ai-969)<63{goto ex
}
if uint32(ai)<969{goto ey
}
if uint32(ai)<1033{hU=0
goto I
}
if dR== -4503599627370496{goto ez
}
if ai==2047{goto eA
}
if dR<0{goto eB
}
iw=Fn37871(m,0)
a=m.M
n=iw
e:bI=n
H:hW=3
dH=A
dI=(q+hL)<<(uint(hW)%32)
eC:if dH==dv{goto d
}
bg=dI
dJ=dz-q
eD:if dJ!=0{goto eE
}
dH=dH+1
dI=af<<(uint(hW)%32)+dI
goto eC
aK:dl=hm
goto aL
aM:dm=63
goto aN
aO:hq=2
goto aP
aR:hs=bb
goto aS
aU:hu=bb
goto aV
aW:hv=1
dn=dn+hv
bc=bc+hv
goto aQ
aY:li= *_i32(a,uint32(l0)+uint32(_consts[109]))
*_u8(a,uint32(li+dq))=uint8(dm)
hy=1
dp=dp-hy
dq=dq+hy
goto aX
d:goto h
eb:ds=15
goto ec
ed:dt=hB
goto ee
ef:du=hG
goto eg
eh:dv=A
goto ei
ej:dy=af
goto ek
el:dz=q
goto em
eo:dD=dz-q
dE=dB
bD=bB
bE=bC
eF:if dD==0{dB=dB+af<<(uint(dA)%32)
bB=bD
dC=dC+1
bC=bE
goto en
}
lr= *_i32(a,uint32(l0)+uint32(_consts[159]))
is= *_f64(a,uint32(lr+dE))
it=Fn37880(m,is)
a=m.M
dD=dD-1
dE=dE+8
bD=base.F64_add(bD,it)
bE=base.F64_add(bE,float64(1))
goto eF
ep:ib=ia
goto eq
er:hP=1
goto es
et:ig=ie
goto eu
ev:hT=1
goto ew
I:ix= *(*float64)(unsafe.Add(a,_consts[160]))
eu= *(*float64)(unsafe.Add(a,_consts[161]))
ev=base.F64_add(base.F64_mul(t,ix),eu)
ew=base.F64_sub(ev,eu)
iy= *(*float64)(unsafe.Add(a,_consts[162]))
iz= *(*float64)(unsafe.Add(a,_consts[163]))
F=base.F64_add(base.F64_mul(ew,iy),base.F64_add(base.F64_mul(ew,iz),t))
bF=base.F64_mul(F,F)
iA= *(*float64)(unsafe.Add(a,_consts[164]))
iB= *(*float64)(unsafe.Add(a,_consts[165]))
iC= *(*float64)(unsafe.Add(a,_consts[166]))
iD= *(*float64)(unsafe.Add(a,_consts[167]))
dS=base.I64_reinterpret_f64(ev)
hV=base.I32_wrap_i64(dS)<<4&2032
iE= *_f64(a,uint32(hV)+uint32(_consts[141]))
bG=base.F64_add(base.F64_mul(base.F64_mul(bF,bF),base.F64_add(base.F64_mul(F,iA),iB)),base.F64_add(base.F64_mul(bF,base.F64_add(base.F64_mul(F,iC),iD)),base.F64_add(iE,F)))
mg= *_i64(a,uint32(hV)+uint32(_consts[142]))
dT=mg+dS<<45
if hU==0{goto eG
}
eD=base.F64_reinterpret_i64(dT)
n=base.F64_add(base.F64_mul(eD,bG),eD)
goto e
ex:hU=ai
goto I
ey:n=float64(1)
goto e
ez:n=float64(0)
goto e
eA:n=base.F64_add(t,float64(1))
goto e
eB:iv=Fn37870(m,0)
a=m.M
n=iv
goto e
eG:if dS&2147483648==0{goto eH
}
bH=base.F64_reinterpret_i64(dT+4602678819172646912)
ey=base.F64_mul(bH,bG)
G=base.F64_add(ey,bH)
if base.F64_lt(G,float64(1))!=0{goto eI
}
eB=G
eJ:eC=base.F64_mul(eB,float64(2.2250738585072014e-308))
eK:n=eC
goto e
eH:ex=base.F64_reinterpret_i64(dT-4544132024016830464)
eC=base.F64_mul(base.F64_add(base.F64_mul(ex,bG),ex),float64(5.486124068793689e+303))
goto eK
eI:ez=float64(1)
eA=base.F64_add(G,ez)
eB=base.F64_add(base.F64_add(eA,base.F64_add(base.F64_add(ey,base.F64_sub(bH,G)),base.F64_add(G,base.F64_sub(ez,eA)))),float64(-1))
goto eJ
eE:lU= *_i32(a,uint32(l0))
lV= *_i32(a,uint32(lU)+uint32(_consts[168]))
lW= *_i32(a,uint32(l0)+uint32(_consts[159]))
iF= *_f64(a,uint32(lW+bg))
*_f64(a,uint32(lV+bg))=base.F64_mul(bI,iF)
bg=bg+8
dJ=dJ-1
goto eD
am: *_i64(a,uint32(hY)+uint32(_consts[169]))=0
goto an
}
func Fn29495(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aR,fy,d,b,aS,r,fz,fA,fB,fC,fD,aT,fE,fF,U,fG int32
var fH,aU,ci,fI,aV,fJ,V,cj,ck,fK,cl,fL,fM,fN,cm,fO int32
var fP,aW,cn,fQ,co,cp,aX,fR,W,cq,aY,cr,cs,ct,aZ,a0 int32
var X,Y,cu,Z,a1,aa,a2,a3,a4,a5,a6,ab,a7,fS,fT,a8 int32
var a9,ac,cv,fU,fV,fW,fX,cw,fY,ba,fZ,cx,ad,cy,f0,cz int32
var cA,cB,cC,cD,y,p,bb,f1,f2,f3,ae,af,cE,cF,cG,cH int32
var cI,cJ,cK,ag,cL,cM,bc,s,f4,cN,f5,f6,cO,bd,ah,f7 int32
var f8,f9,cP,cQ,cR,cS,ga,be,cT,cU,ai,gb,gc,gd,G,H int32
var t,ge,gf,gg,cV,cW,cX,gh,cY,cZ,c0,bf,gi,gj,I,aj int32
var c1,bg,bh,gk,c2,c3,c4,c5,ak,c6,c7,gl,gm,gn,gp,bi int32
var gq,gr,gs,gt,c8,bj,gu,gv,J,al,c9,bk,bl,gw,da,db int32
var dc,dd,de,K,df,am,dg,g,dh,k,gx,gy,L,gz,gA,gB int32
var gC,bm,gD,gE,di,bn,dj,an,gF,dk,dl,dm,dn,ao,do,dp int32
var z,dq,gG,gH,dr,ds,dt,bo,l,du,dv,gI,dw,ap,dx,gJ int32
var dy,dz,dA,dB,dC,A,f,bp,aq,gK,c,gL,dD,gM,gN,gO int32
var gP,gQ,dE,B,ar,dF,as,i,N,gR,gS,gT,gU,gV,gW,gX int32
var dG,dH,dI,gY,dJ,gZ,g0,g1,g2,g3,g4,g5,dK,dL,dM,g6 int32
var bq,dN,dO,dP,dQ,at,au,g7,dR,dS,dT,g8,g9,ha,hb,hc int32
var hd,he,hf,hg,hh,hi,dU,hj,av,dV,br,dW,dX,dY,dZ,aw int32
var ax,hk,bs,bt,hl,d0,d1,d2,d3,hm,hn,ho,hp,hq,hr,hs int32
var ht,hu,hv,d4,d5,d6,bu,d7,d8,d9,ea,ay,az,hw,bv,bw int32
var hx,eb,ec,ed,ee,hy,hz,hA,hB,hC,hD,hE,hF,hG,ef,eg int32
var eh,ei,hH,bx,ej,ek,n,el,aA,em,C,en,u,by,hI,hJ int32
var bz,bA,hK,hL,O,aB,eo,bB,bC,hM,ep,eq,er,hN,hO,hP int32
var bD,hQ,hR,P,aC,es,bE,bF,hS,et,eu,aD,bG,ev,ew,hT int32
var hU,hV,hW,bH,ex,hX,hY,e,hZ,h0,h1,h2,h3,h4,h5,h6 int32
var ey,h7,bI,bJ,ez,bK,eA,h8,bL,h9,eB,eC,eD,eE,aE,ia int32
var ib,bM,eF,ic,eG,bN,D,q,id,ie,ig,ih,eH,bO,ii,bP int32
var bQ,eI,eJ,eK,eL,bR,h,ij,j,eM,ik,eN,aF,eO,eP,bS int32
var w,Q,il,im,eQ,in,io,ip,iq,ir,is,it,eR,bT,eS,iu int32
var iv,bU,eT,eU,eV,eW,aG,aH,iw,eX,eY,eZ,ix,iy,iz,iA int32
var iB,iC,iD,iE,iF,iG,iH,iI,iJ,iK,e0,e1,e2,bV,e3,e4 int32
var e5,e6,aI,aJ,iL,bW,bX,iM,e7,e8,e9,fa,iN,iO,fb,fc int32
var iP,x,E,aK,fd,R,fe,F,iQ,iR,iS,bY,bZ,iT,iU,S int32
var aL,ff,b0,b1,iV,fg,fh,b2,fi,fj,iW,aM,aN,iX,iY,fk int32
var fl,fm,v,iZ int32
var aO,b3,i0,fn,i1,fo,i2,fp,fq,o,T,i3,fr,aP,i4,fs int64
var i5,i6 int64
var ft,i7,aQ,fu,b4,b5,b6,b7,b8,b9,fv,ca,cb,fw,cc,cd float64
var i8,ce,cf,cg,ch,fx float64
_,_,_,_,_,_,_,_,_=fW,gk,gw,hl,hx,hM,hS,iM,iV
aR=0
fy=m.G0
d=fy-4112
m.G0=d
b= *_i32(a,uint32(l0))
aS=b+256
r= *_i32(a,uint32(l0)+uint32(_consts[170]))
if r==3{goto S
}
T:fA= *_i32(a,uint32(l0)+uint32(_consts[71]))
if fA!=0{goto U
}
fB= *_i32(a,uint32(l0))
fC= *_i32(a,uint32(fB)+uint32(_consts[72]))
if fC==0{goto V
}
fD=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
aT=base.B2i32(fD==1)
D:if aT==0{goto E
}
if r!=1{goto W
}
*_i64(a,uint32(l0)+uint32(_consts[171]))= -1
fE= *_i32(a,uint32(l0)+uint32(_consts[172]))
if fE==0{goto a
}
fF=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if fF==0{goto a
}
U= *_i32(a,uint32(l0)+uint32(_consts[173]))
if U==0{goto a
}
fG= *_i32(a,uint32(l0)+uint32(_consts[174]))
if fG!=0{goto a
}
fH= *_i32(a,uint32(l0)+uint32(_consts[175]))
aU= *_i32(a,uint32(l0+fH<<2)+uint32(_consts[176]))
ci= *_i32(a,uint32(aU)+1260)
fI= *_i32(a,uint32(aU)+1268)
aV= *_i32(a,uint32(U)+32)
fJ= *_i32(a,uint32(U)+40)
V=aR
X:cj=V+4
if cj!=12{goto Y
}
*_i64(a,uint32(l0)+uint32(_consts[171]))=0
cm= *_i32(a,uint32(l0)+uint32(_consts[68]))
fO= *_i32(a,uint32(cm)+32)
fP=int32(*_u8(a,uint32(cm)+28))
aW=fO>>(uint(base.B2i32(fP==15))%32)
cn=aW-1
fQ= *_i32(a,uint32(l0)+uint32(_consts[82]))
co=base.I32_div_s(cn+fQ,aW)
cp=0
if cp<co{goto Z
}
aX=cp
aa:fR= *_i32(a,uint32(l0)+uint32(_consts[94]))
W=base.I32_div_s(cn+fR,aW)
cq=0
if cq<W{goto ab
}
aY=cq
ac:cr=6
cs=fI
ct=fJ
aO=0
aZ=aR
ad:if aZ==aX{goto ae
}
a0=0
X=cs
Y=ct
b3=aO
af:if a0==aY{goto ag
}
cu=0
base.MemoryFill(m,d,cu,int32(4096))
Z=cu
a1=d
ah:if uint32(Z)<=63{goto ai
}
fU= *_i32(a,uint32(l0))
fV= *_i32(a,uint32(fU)+uint32(_consts[177]))
fW=m.T0[fV].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,64,X,ci,d+4108)
a=m.M
fX=m.ExcPending
if fX!=0{goto aj
}
cw= -64
i0=int64(*_u32(a,uint32(d)+uint32(_consts[178])))
a0=a0+1
X=X-cw
Y=Y-cw
b3=b3+i0
goto af
b:iZ=int32(*_u8(a,uint32(l3+aS)))
if iZ==3{goto ak
}
al:m.G0=d+4112
return v
a:e= *_i32(a,uint32(l0))
o= *_i64(a,uint32(e)+uint32(_consts[179]))
T=o>>3
hZ=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if hZ&253==0{goto am
}
bL= *_i32(a,uint32(l0)+uint32(_consts[180]))
if bL<2{goto an
}
eB= *_i32(a,uint32(l0)+uint32(_consts[181]))
eC= *_i32(a,uint32(eB)+uint32(_consts[182]))
eD= *_i32(a,uint32(eB)+uint32(_consts[183]))
if eC<eD{goto ao
}
eE=eD
ap:aE=eE
aq:ia= *_i32(a,uint32(l0)+uint32(_consts[184]))
if 0<ia{goto ar
}
as:bM= *_i32(a,uint32(e)+uint32(_consts[185]))
if bM<aE{goto at
}
eF=aE
au:ic= *_i32(a,uint32(l0)+uint32(_consts[186]))
if uint32(ic)<uint32(bL*5){goto av
}
eG=bM
aw:bN=eG
ax:D= *_i32(a,uint32(l0)+uint32(_consts[131]))
if D<bN{goto ay
}
q=bN
az:aP= *_i64(a,uint32(e)+uint32(_consts[187]))
if o<aP{goto aA
}
if aP<=T{goto aB
}
if T==0{bR=q
goto F
}
if o!=T{goto aC
}
eL=0
aD:bR=eL+q
F:h=bR
e:ij= *_i32(a,uint32(l0)+uint32(_consts[68]))
j= *_i32(a,uint32(ij)+72)
eM=j-8
if uint32(eM)<=4{goto aE
}
eN=0
aF:aF= *_i32(a,uint32(l0)+uint32(_consts[132]))
eO= *_i32(a,uint32(l0)+uint32(_consts[188]))
eP= *_i32(a,uint32(l0)+uint32(_consts[189]))
if eO<eP{goto aG
}
bS=eP
aH:w=base.B2i32(479<bS)+base.B2i32(607<bS)
Q=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
il=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if il&253==0{goto aI
}
iF= *_i32(a,uint32(l0)+uint32(_consts[70]))
if iF!=0{goto f
}
iG= *_i32(a,uint32(e)+uint32(_consts[190]))
if iG!=0{goto f
}
iH= *_i32(a,uint32(l0)+uint32(_consts[191]))
if iH==0{goto f
}
iI=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
if iI==0{goto aJ
}
aK:iK= *_i32(a,uint32(l0)+uint32(_consts[193]))
if 2<=iK{goto aL
}
e2=h
aM:bV=base.B2i32(Q&255==1)
e3=0
switch j-8{case 0:goto aN
default:aI=e3
aJ=e3
case 2:goto aO
case 4:goto aP
}
k:iL= *_i32(a,uint32(e)+uint32(_consts[150]))
if Q&255==1{goto aQ
}
bW= *_i32(a,uint32(e)+uint32(_consts[194]))
bX= *_i32(a,uint32(w<<2)+uint32(_consts[195]))
iM=base.B2i32(bW<bX)
if bW<bX{goto aR
}
e7=4994
aS:if bW<bX{goto aT
}
e8=100
aU:e9=e7
fa=e8
aV:iN=Fn29519(m,e2,iL,fa,e9,aI,aJ)
a=m.M
x=iN
E=aF
g:aK= *_i32(a,uint32(l0)+uint32(_consts[131]))
if x<aK{goto aW
}
fd=aK
aX:if x<E{goto aY
}
R=fd
aZ:if h<aK{goto a0
}
fe=aK
a1:if h<R{goto a2
}
F=fe
a3: *_i32(a,uint32(l5))=F
*_i32(a,uint32(l4))=R
iQ=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if iQ!=0{goto l
}
iR= *_i32(a,uint32(e)+uint32(_consts[196]))
if iR!=0{goto l
}
iS= *_i32(a,uint32(l0)+uint32(_consts[186]))
if iS==0{goto l
}
bY=0
bZ=Fn29486(m,l0,bY,F,float64(1),bY)
a=m.M
iT= *_i32(a,uint32(l0)+uint32(_consts[131]))
iU= *_i32(a,uint32(l0)+uint32(_consts[132]))
S=iU
aL=iT
a4:if S<aL{goto a5
}
b2=S-F+F
*_i32(a,uint32(l5))=b2
fi= *_i32(a,uint32(l4))
if fi<b2{goto a6
}
fj=fi
a7: *_i32(a,uint32(l5))=fj
l:iW= *_i32(a,uint32(l0)+uint32(_consts[197]))
aM=Fn29492(m,l0,iW,R,F,l1,l2)
a=m.M
aN= *_i32(a,uint32(l5))
if aN<aM{goto a8
}
fk=aN
a9:fl=fk
fm=aM
ba: *_i32(a,uint32(l0)+uint32(_consts[198]))=fl
v=fm
goto b
ae:if aY*aX<=0{goto a
}
fp=1
if uint64(aO)<=uint64(fp){goto bb
}
fq=aO
bc: *_i64(a,uint32(l0)+uint32(_consts[171]))=fq
goto a
W:ds= *_i32(a,uint32(l0)+uint32(_consts[188]))
dt= *_i32(a,uint32(l0)+uint32(_consts[189]))
if ds<dt{goto bd
}
bo=dt
be:l=int32(*_u8(a,uint32(l0)+uint32(_consts[73])))
du=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
dv=du&253
gI= *_i32(a,uint32(l0)+uint32(_consts[199]))
dw=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
ap= *_i32(a,uint32(l0)+uint32(_consts[200]))
dx= *_i32(a,uint32(l0)+uint32(_consts[170]))
if dx&-2!=2{f=ap
goto h
}
if 1<uint32(gI-3){A=ap
goto G
}
if dw==8{A=ap
goto G
}
if dv==0{goto bf
}
dz=0
bg:dA=dz*(dw-8)+ap
dB=0
if dB<dA{goto bh
}
dC=dB
bi:A=dC
G:if dx!=2{f=A
goto h
}
fo= *_i64(a,uint32(b)+uint32(_consts[201]))
if fo<=0{f=A
goto h
}
i2= *_i64(a,uint32(b)+uint32(_consts[202]))
fu=base.F64_div(base.F64_convert_i64_s(i2),base.F64_convert_i64_u(fo))
if base.F64_lt(fu,float64(0.1))==0{f=A
goto h
}
f=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(fu,base.F64_convert_i32_s(A)),float64(0.1)))
h:bp= *_i32(a,uint32(b)+uint32(_consts[203]))
aq= *_i32(a,uint32(l0)+uint32(_consts[186]))
gK= *_i32(a,uint32(l0)+uint32(_consts[68]))
c= *_i32(a,uint32(gK)+72)
if du==0{goto bj
}
dD= *_i32(a,uint32(b)+uint32(_consts[204]))
gM= *_i32(a,uint32(l0)+uint32(_consts[70]))
if gM!=0{goto H
}
gN=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
if gN!=0{goto I
}
gO=int32(*_u8(a,uint32(l0)+uint32(_consts[205])))
if gO!=0{goto I
}
gP=int32(*_u8(a,uint32(l0)+uint32(_consts[206])))
if gP!=1{goto H
}
I:if aq!=1{B=dD
goto i
}
gQ=base.I32_div_s(bp*5,int32(4))
B=gQ
i:ar=base.B2i32(607<bo)
dF= *_i32(a,uint32(l0)+uint32(_consts[131]))
switch c-8{case 0:goto bk
default:as=aR
case 2:goto bl
case 4:goto bm
}
m:i=base.B2i32(479<bo)+ar
if B<dF{goto bn
}
N=dF
bo:if dv==0{goto bp
}
hf= *_i32(a,uint32(l0)+uint32(_consts[70]))
if hf!=0{goto J
}
hg=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
if hg==0{goto bq
}
br:hi= *_i32(a,uint32(l0)+uint32(_consts[193]))
if 2<=hi{goto bs
}
bt:hj= *_i32(a,uint32(b)+uint32(_consts[207]))
av=hj
bu:switch r-2{case 0:goto bv
case 1:goto bw
default:}
bu=base.B2i32(l&255==1)
d7=0
switch c-8{case 0:goto bx
default:ay=d7
az=d7
case 2:goto by
case 4:goto bz
}
n:hw= *_i32(a,uint32(b)+uint32(_consts[150]))
if l&255==1{goto bA
}
bv= *_i32(a,uint32(b)+uint32(_consts[194]))
bw= *_i32(a,uint32(i<<2)+uint32(_consts[195]))
hx=base.B2i32(bv<bw)
if bv<bw{goto bB
}
eb=4994
bC:if bv<bw{goto bD
}
ec=100
bE:ed=eb
ee=ec
bF:hy=Fn29519(m,av,hw,ee,ed,ay,az)
a=m.M
n=hy
c:el= *_i32(a,uint32(l0)+uint32(_consts[132]))
aA= *_i32(a,uint32(l0)+uint32(_consts[131]))
if n<aA{goto bG
}
em=aA
bH:if n<el{goto bI
}
C=em
bJ:if N<aA{goto bK
}
en=aA
bL:if N<C{goto bM
}
u=en
bN: *_i32(a,uint32(l5))=u
*_i32(a,uint32(l4))=C
by=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if by!=0{goto o
}
hI= *_i32(a,uint32(b)+uint32(_consts[196]))
if hI!=0{goto o
}
hJ= *_i32(a,uint32(l0)+uint32(_consts[186]))
if hJ==0{goto o
}
bz=0
bA=Fn29486(m,l0,bz,u,float64(1),bz)
a=m.M
hK= *_i32(a,uint32(l0)+uint32(_consts[131]))
hL= *_i32(a,uint32(l0)+uint32(_consts[132]))
O=hL
aB=hK
bO:if O<aB{goto bP
}
aD=O-u
p:bG=aD+u
*_i32(a,uint32(l5))=bG
ev= *_i32(a,uint32(l4))
if ev<bG{goto bQ
}
ew=ev
bR: *_i32(a,uint32(l5))=ew
if r==3{v=C
goto b
}
hT=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if hT!=0{goto K
}
hU= *_i32(a,uint32(b)+uint32(_consts[196]))
if hU==0{goto K
}
hV= *_i32(a,uint32(b)+uint32(_consts[208]))
v=hV
goto b
E:fY=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
ba=fY&253
fZ= *_i32(a,uint32(l0)+uint32(_consts[199]))
cx=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
ad= *_i32(a,uint32(l0)+uint32(_consts[200]))
cy= *_i32(a,uint32(l0)+uint32(_consts[170]))
if cy&-2!=2{p=ad
goto j
}
if 1<uint32(fZ-3){y=ad
goto L
}
if cx==8{y=ad
goto L
}
if ba==0{goto bS
}
cA=0
bT:cB=cA*(cx-8)+ad
cC=0
if cC<cB{goto bU
}
cD=cC
bV:y=cD
L:if cy!=2{p=y
goto j
}
fn= *_i64(a,uint32(b)+uint32(_consts[201]))
if fn<=0{p=y
goto j
}
i1= *_i64(a,uint32(b)+uint32(_consts[202]))
ft=base.F64_div(base.F64_convert_i64_s(i1),base.F64_convert_i64_u(fn))
if base.F64_lt(ft,float64(0.1))==0{p=y
goto j
}
p=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(ft,base.F64_convert_i32_s(y)),float64(0.1)))
j:if r==3{goto bW
}
s= *_i32(a,uint32(l0)+uint32(_consts[198]))
*_i32(a,uint32(d)+uint32(_consts[178]))=s
if ba!=0{goto bX
}
Fn29497(m,l0,l1,l2,d,d+4108,p)
a=m.M
cQ= *_i32(a,uint32(l0))
cR= *_i32(a,uint32(d)+uint32(_consts[178]))
cS= *_i32(a,uint32(d))
ga= *_i32(a,uint32(l0)+uint32(_consts[170]))
if ga==3{G=cR
H=cQ
t=cS
goto bY
}
cT=cR
cU=cS
ai=cQ
bZ:gb= *_i32(a,uint32(ai)+uint32(_consts[209]))
gc= *_i32(a,uint32(ai)+uint32(_consts[210]))
gd=base.I32_div_s(gc,int32(-4))
G=gb+cT
H=ai
t=gd+cU
bY:ge=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if ge&253!=0{goto M
}
gf= *_i32(a,uint32(H)+uint32(_consts[196]))
if gf==0{goto M
}
gg= *_i32(a,uint32(H)+uint32(_consts[211]))
if 94<gg{ak=G
goto b0
}
M:cV=int32(*_u8(a,uint32(l0)+uint32(_consts[76])))
cW=H+cV
cX=int32(*_u8(a,uint32(cW)+uint32(_consts[212])))
gh=int32(*_u8(a,uint32(cW)+256))
if int32(1)<<(uint(gh)%32)&50!=0{goto b1
}
cY=6
cZ= *_i32(a,uint32(H+cV<<2)+1008)
if cY<=cZ{goto b2
}
c0=cZ
b3:i7= *_f64(a,uint32(c0<<3)+uint32(_consts[213]))
aQ=i7
b4:bf=Fn29486(m,l0,cX,G,float64(1),0)
a=m.M
gi= *_i32(a,uint32(l0)+uint32(_consts[131]))
gj= *_i32(a,uint32(l0)+uint32(_consts[132]))
I=gj
aj=gi
b5:if I<aj{goto b6
}
c4=I-G+G
if t<c4{goto b7
}
c5=t
b8:ak=c5
b0:c6=1
c7= *_i32(a,uint32(l0)+uint32(_consts[188]))
gl= *_i32(a,uint32(l0)+uint32(_consts[85]))
if c7!=gl{bi=c6
goto N
}
gm= *_i32(a,uint32(l0)+uint32(_consts[214]))
if c7!=gm{bi=c6
goto N
}
gn= *_i32(a,uint32(l0)+uint32(_consts[215]))
gp= *_i32(a,uint32(l0)+uint32(_consts[216]))
bi=base.B2i32(gn!=gp)
N:if bi==0{K=t
goto O
}
gq=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
gr= *_i32(a,uint32(l0))
gs=int32(*_u8(a,uint32(l0)+uint32(_consts[76])))
gt=int32(*_u8(a,uint32(gr+gs)+256))
if base.B2i32(gq&253==0)|base.B2i32(gt&254==2)!=0{K=t
goto O
}
c8=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
bj=Fn29486(m,l0,c8,t,float64(1),0)
a=m.M
gu= *_i32(a,uint32(l0)+uint32(_consts[131]))
gv= *_i32(a,uint32(l0)+uint32(_consts[132]))
J=gv
al=gu
b9:if J<al{goto ca
}
dc=J-t+t
dd= *_i32(a,uint32(l0)+uint32(_consts[132]))
if dd<dc{goto cb
}
de=dd
cc:K=de
O:df= *_i32(a,uint32(l0)+uint32(_consts[132]))
am= *_i32(a,uint32(l0)+uint32(_consts[131]))
if K<am{goto cd
}
dg=am
ce:if K<df{goto cf
}
g=dg
cg:if ak<am{goto ch
}
dh=am
ci:if ak<g{goto cj
}
k=dh
ck:gx= *_i32(a,uint32(l0)+uint32(_consts[170]))
if gx==3{z=g
goto q
}
gy=int32(*_u8(a,uint32(l0)+uint32(_consts[67])))
if gy&253!=0{goto P
}
L= *_i32(a,uint32(l0))
gz= *_i32(a,uint32(L)+uint32(_consts[196]))
if gz!=0{goto cl
}
gA= *_i32(a,uint32(L)+uint32(_consts[217]))
if gA<99{goto P
}
gB= *_i32(a,uint32(l0)+uint32(_consts[218]))
if 1<gB{z=g
goto q
}
P:gC= *_i32(a,uint32(l0)+uint32(_consts[197]))
bm=Fn29492(m,l0,gC,g,k,l1,l2)
a=m.M
if k<bm{goto cm
}
bn=bm
cn:if g<bn{goto co
}
dj=g
cp:z=dj
q:if k<z{goto cq
}
dq=k
cr:gG= *_i32(a,uint32(l0)+uint32(_consts[197]))
gH= *_i32(a,uint32(l0)+uint32(_consts[219]))
if gG<gH{goto cs
}
dr=dq
ct: *_i32(a,uint32(l5))=dr
*_i32(a,uint32(l4))=g
v=z
goto b
S:fz=int32(*_u8(a,uint32(l3+aS)))
if fz!=3{goto E
}
goto T
U:aT=0
goto D
V:aT=1
goto D
Y:ck=V+U
fK= *_i32(a,uint32(ck))
cl=V+aU
fL= *_i32(a,uint32(cl+1228))
if fK!=fL{goto a
}
fM= *_i32(a,uint32(ck+8))
fN= *_i32(a,uint32(cl+1236))
if fM==fN{V=cj
goto X
}
goto a
Z:aX=co
goto aa
ab:aY=W
goto ac
ag:cs=X+(ci-W)<<(uint(cr)%32)
ct=Y+(aV-W)<<(uint(cr)%32)
aO=b3
aZ=aZ+1
goto ad
ai:aa=0
a2=a1
cu:if 64<=uint32(aa){goto cv
}
a3=0
a4=aa+(Y+aV*Z)
a5=a3
a6=a3
cw:if base.B2i32(a5==4)==0{goto cx
}
fT=(a6+8)>>4
a8=a2
a9=a3
cy:if a9!=4{goto cz
}
cv=4
aa=aa+cv
a2=a2+cv
goto cu
cv:Z=Z+4
a1=a1+256
goto ah
cx:ab=0
a7=a6
cA:if base.B2i32(ab==4)!=0{a4=a4+aV
a5=a5+1
a6=a7
goto cw
}
fS=int32(*_u8(a,uint32(a4+ab)))
ab=ab+1
a7=a7+fS
goto cA
cz:ac=0
cB:if ac!=4{*_u8(a,uint32(ac+a8))=uint8(fT)
ac=ac+1
goto cB
}
a8=a8- -64
a9=a9+1
goto cy
aj:return 0
bS:f0= *_i32(a,uint32(l0)+uint32(_consts[218]))
if 2<=f0{goto cC
}
cz=0
cD:cA=cz
goto bT
cC:cz= -2
goto cD
bU:cD=cB
goto bV
bW:bb= *_i32(a,uint32(l0)+uint32(_consts[198]))
*_i32(a,uint32(d)+uint32(_consts[178]))=bb
if ba==0{goto cE
}
f3=Fn29498(m,l0,bb,p,l3)
a=m.M
ae=bb
af=f3
cF:cE= *_i32(a,uint32(l0)+uint32(_consts[132]))
cF= *_i32(a,uint32(l0)+uint32(_consts[131]))
if ae<cF{goto cG
}
cG=cF
cH:if ae<cE{goto cI
}
cH=cG
cJ: *_i32(a,uint32(l5))=cH
cI= *_i32(a,uint32(l0)+uint32(_consts[132]))
cJ=1
if af<=cJ{goto cK
}
cK=af
cL:if 0<p{goto cM
}
ag=af
cN:cL= *_i32(a,uint32(l0)+uint32(_consts[131]))
if ag<cL{goto cO
}
cM=cL
cP:if ag<cI{goto cQ
}
bc=cM
cR: *_i32(a,uint32(l4))=bc
v=bc
goto b
cE:Fn29497(m,l0,l1,l2,d,d+4108,p)
a=m.M
f1= *_i32(a,uint32(d)+uint32(_consts[178]))
f2= *_i32(a,uint32(d))
ae=f1
af=f2
goto cF
cG:cG=ae
goto cH
cI:cH=cE
goto cJ
cK:cK=cJ
goto cL
cM:ag=cK
goto cN
cO:cM=ag
goto cP
cQ:bc=cI
goto cR
r:cT=be
cU=ah
ai=b
goto bZ
bX:f4=int32(*_u8(a,uint32(l3+aS)))
cN= *_i32(a,uint32(b+l3<<2+1008))
if uint32(cN-7)<=4294967290{goto cS
}
f6= *_i32(a,uint32(b+cN<<2)+uint32(_consts[220]))
cO=f6+1
if cO<s{goto cT
}
bd=s
cU:ah=int32(uint32(s-bd)>>1)+bd
cV: *_i32(a,uint32(d))=ah
f7= *_i32(a,uint32(l0)+uint32(_consts[70]))
if f7!=0{be=s
goto r
}
f8=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
if f8!=0{goto Q
}
f9=int32(*_u8(a,uint32(l0)+uint32(_consts[206])))
if f9!=0{goto Q
}
if f4&255!=6{be=s
goto r
}
Q:cP=base.I32_div_s(s*3+ah+2,int32(4))
*_i32(a,uint32(d)+uint32(_consts[178]))=cP
be=cP
goto r
cS:f5=Fn29498(m,l0,s,p,l3)
a=m.M
ah=f5
goto cV
cT:bd=cO
goto cU
b1:aQ=float64(1)
goto b4
b2:c0=cY
goto b3
b6:c1=1
bg=(I+aj)>>(uint(c1)%32)
bh=Fn29486(m,l0,cX,bg,float64(1),0)
a=m.M
gk=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(aQ,base.F64_convert_i32_s(bf)))<bh)
if base.I32_trunc_sat_f64_s(base.F64_mul(aQ,base.F64_convert_i32_s(bf)))<bh{goto cW
}
c2=I
cX:if base.I32_trunc_sat_f64_s(base.F64_mul(aQ,base.F64_convert_i32_s(bf)))<bh{goto cY
}
c3=bg
cZ:I=c2
aj=c3
goto b5
cW:c2=bg+c1
goto cX
cY:c3=aj
goto cZ
b7:c5=c4
goto b8
ca:c9=1
bk=(J+al)>>(uint(c9)%32)
bl=Fn29486(m,l0,c8,bk,float64(1),0)
a=m.M
gw=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bj)))<bl)
if base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bj)))<bl{goto c0
}
da=J
c1:if base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bj)))<bl{goto c2
}
db=bk
c3:J=da
al=db
goto b9
c0:da=bk+c9
goto c1
c2:db=al
goto c3
cb:de=dc
goto cc
cd:dg=K
goto ce
cf:g=df
goto cg
ch:dh=ak
goto ci
cj:k=g
goto ck
cl:an= *_i32(a,uint32(L)+uint32(_consts[208]))
gF= *_i32(a,uint32(L)+uint32(_consts[211]))
if 95<=gF{goto c4
}
dm=base.I32_div_s(g+k,int32(2))
if an<dm{goto c5
}
dn=dm
c6:ao=dn
c7:if ao<k{goto c8
}
do=k
c9:if ao<g{goto da
}
dp=do
db:z=dp
goto q
cm:gD= *_i32(a,uint32(l0)+uint32(_consts[197]))
gE= *_i32(a,uint32(l0)+uint32(_consts[219]))
if gD<gE{goto dc
}
di=bm
dd:bn=di
goto cn
dc:di=k
goto dd
co:dj=bn
goto cp
c4:dk= *_i32(a,uint32(L)+uint32(_consts[221]))
if dk<an{goto de
}
dl=an
df:ao=dl
goto c7
de:dl=dk
goto df
c5:dn=an
goto c6
c8:do=ao
goto c9
da:dp=g
goto db
cq:dq=z
goto cr
cs:dr=k
goto ct
bd:bo=ds
goto be
bf:gJ= *_i32(a,uint32(l0)+uint32(_consts[218]))
if 2<=gJ{goto dg
}
dy=0
dh:dz=dy
goto bg
dg:dy= -2
goto dh
bh:dC=dA
goto bi
bj:if aq!=0{B=bp<<1
goto i
}
gL= *_i32(a,uint32(l0)+uint32(_consts[131]))
B=gL
goto i
H:if aq==1{goto di
}
dE=dD
dj:B=dE<<1
goto i
di:dE=bp
goto dj
bm:as=base.B2i32(l&255==1)<<11|ar<<10+28230032
goto m
bl:as=base.B2i32(l&255==1)<<11|ar<<10+28208528
goto m
bk:as=base.B2i32(l&255==1)<<11|ar<<10+28187024
goto m
bn:N=B
goto bo
bp:if r==3{goto dk
}
gY= *_i32(a,uint32(b)+uint32(_consts[196]))
if gY!=0{goto dl
}
g6= *_i32(a,uint32(b)+uint32(_consts[207]))
bq=base.B2i32(l&255==1)
dN=0
switch c-8{case 0:goto dm
default:at=dN
au=dN
case 2:goto dn
case 4:goto do
}
s:g7= *_i32(a,uint32(b)+uint32(_consts[222]))
if l&255==1{goto dp
}
dR=553
dq:if l&255==1{goto dr
}
dS=8000
ds:dT=Fn29519(m,g6,g7,dR,dS,at,au)
a=m.M
switch c-8{case 0:b8=float64(0.25)
goto t
default:b9=float64(-1)
case 2:goto dt
case 4:goto du
}
dv:if l1*l2<101377{goto dw
}
fv=float64(1)
dx:g9= *_i32(a,uint32(l0)+uint32(_consts[132]))
ha= *_i32(a,uint32(l0)+uint32(_consts[131]))
hb=Fn29508(m,b9,c,g9,ha)
a=m.M
hc= *_i32(a,uint32(l0)+uint32(_consts[132]))
hd= *_i32(a,uint32(l0)+uint32(_consts[131]))
he=Fn29508(m,base.F64_mul(b9,fv),c,hc,hd)
a=m.M
n=he-hb+dT
goto c
dk:switch c-8{case 0:b4=float64(0.25)
goto u
default:b5=float64(-1)
case 2:goto dy
case 4:goto dz
}
dA:gS= *_i32(a,uint32(l0)+uint32(_consts[132]))
gT= *_i32(a,uint32(l0)+uint32(_consts[131]))
gU=Fn29508(m,b5,c,gS,gT)
a=m.M
gV= *_i32(a,uint32(l0)+uint32(_consts[132]))
gW= *_i32(a,uint32(l0)+uint32(_consts[131]))
gX=Fn29508(m,base.F64_mul(b5,float64(0.25)),c,gV,gW)
a=m.M
dG=gX-gU+f
dH= *_i32(a,uint32(l0)+uint32(_consts[132]))
if dH<dG{goto dB
}
dI=dH
dC:n=dI
goto c
u:gR=Fn27029(m,f,0,c)
a=m.M
b5=base.F64_mul(b4,base.F64_convert_i32_s(gR))
goto dA
dz:b4=float64(0.015625)
goto u
dy:b4=float64(0.0625)
goto u
dB:dI=dG
goto dC
dl:dJ= *_i32(a,uint32(b)+uint32(_consts[208]))
switch c-8{case 0:b6=float64(0.25)
goto v
default:b7=float64(-1)
case 2:goto dD
case 4:goto dE
}
dF:g0= *_i32(a,uint32(l0)+uint32(_consts[132]))
g1= *_i32(a,uint32(l0)+uint32(_consts[131]))
g2=Fn29508(m,b7,c,g0,g1)
a=m.M
g3= *_i32(a,uint32(l0)+uint32(_consts[132]))
g4= *_i32(a,uint32(l0)+uint32(_consts[131]))
g5=Fn29508(m,base.F64_mul(b7,float64(0.75)),c,g3,g4)
a=m.M
dK=g5-g2+dJ
dL= *_i32(a,uint32(l0)+uint32(_consts[132]))
if dL<dK{goto dG
}
dM=dL
dH:n=dM
goto c
v:gZ=Fn27029(m,dJ,0,c)
a=m.M
b7=base.F64_mul(b6,base.F64_convert_i32_s(gZ))
goto dF
dE:b6=float64(0.015625)
goto v
dD:b6=float64(0.0625)
goto v
dG:dM=dK
goto dH
do:dQ=bq<<11|base.B2i32(1<uint32(i))<<10
at=dQ+28213648
au=dQ+28217744
goto s
dn:dP=bq<<11|base.B2i32(1<uint32(i))<<10
at=dP+28192144
au=dP+28196240
goto s
dm:dO=bq<<11|base.B2i32(1<uint32(i))<<10
at=dO+28170640
au=dO+28174736
goto s
dp:dR=400
goto dq
dr:dS=5000
goto ds
t:g8=Fn27029(m,dT,0,c)
a=m.M
b9=base.F64_mul(b8,base.F64_convert_i32_s(g8))
goto dv
du:b8=float64(0.015625)
goto t
dt:b8=float64(0.0625)
goto t
dw:fv=float64(0.75)
goto dx
J:if r==3{goto dI
}
if 1<uint32(aq){goto dJ
}
ei=45132
dK:hH= *_i32(a,uint32(b+ei))
bx= *_i32(a,uint32(as+hH<<2))
if f<bx{goto dL
}
ej=f
dM:if r==2{goto dN
}
ek=bx
dO:n=ek
goto c
bq:hh=int32(*_u8(a,uint32(l0)+uint32(_consts[206])))
if hh!=1{goto J
}
goto br
bs:dU= *_i32(a,uint32(b)+uint32(_consts[185]))
if dU<N{av=dU
goto bu
}
goto bt
bw:switch c-8{case 0:ca=float64(0.25)
goto w
default:cb=float64(-1)
case 2:goto dP
case 4:goto dQ
}
dR:hp=int32(*_u8(a,uint32(l0)+uint32(_consts[206])))
if hp!=0{goto dS
}
fw=float64(0.5)
dT:hq= *_i32(a,uint32(l0)+uint32(_consts[132]))
hr= *_i32(a,uint32(l0)+uint32(_consts[131]))
hs=Fn29508(m,cb,c,hq,hr)
a=m.M
ht= *_i32(a,uint32(l0)+uint32(_consts[132]))
hu= *_i32(a,uint32(l0)+uint32(_consts[131]))
hv=Fn29508(m,base.F64_mul(cb,fw),c,ht,hu)
a=m.M
d4=hv-hs+f
d5= *_i32(a,uint32(l0)+uint32(_consts[132]))
if d5<d4{goto dU
}
d6=d5
dV:n=d6
goto c
bv:if f<av{goto dW
}
dV=f
dX:br=base.B2i32(l&255==1)
dW=0
switch c-8{case 0:goto dY
default:aw=dW
ax=dW
case 2:goto dZ
case 4:goto d0
}
x:hk= *_i32(a,uint32(b)+uint32(_consts[150]))
if l&255==1{goto d1
}
bs= *_i32(a,uint32(b)+uint32(_consts[194]))
bt= *_i32(a,uint32(i<<2)+uint32(_consts[195]))
hl=base.B2i32(bs<bt)
if bs<bt{goto d2
}
d0=4994
d3:if bs<bt{goto d4
}
d1=100
d5:d2=d0
d3=d1
d6:hm=Fn29519(m,dV,hk,d3,d2,aw,ax)
a=m.M
hn=base.I32_div_s(hm*15,int32(16))
n=hn
goto c
dW:dV=av
goto dX
d0:dZ=br<<11|base.B2i32(1<uint32(i))<<10
aw=dZ+28221840
ax=dZ+28225936
goto x
dZ:dY=br<<11|base.B2i32(1<uint32(i))<<10
aw=dY+28200336
ax=dY+28204432
goto x
dY:dX=br<<11|base.B2i32(1<uint32(i))<<10
aw=dX+28178832
ax=dX+28182928
goto x
d1:d2=2400
d3=300
goto d6
d2:d0=2875
goto d3
d4:d1=562
goto d5
w:ho=Fn27029(m,f,0,c)
a=m.M
cb=base.F64_mul(ca,base.F64_convert_i32_s(ho))
goto dR
dQ:ca=float64(0.015625)
goto w
dP:ca=float64(0.0625)
goto w
dS:fw=float64(0.4)
goto dT
dU:d6=d4
goto dV
bz:ea=bu<<11|base.B2i32(1<uint32(i))<<10
ay=ea+28221840
az=ea+28225936
goto n
by:d9=bu<<11|base.B2i32(1<uint32(i))<<10
ay=d9+28200336
az=d9+28204432
goto n
bx:d8=bu<<11|base.B2i32(1<uint32(i))<<10
ay=d8+28178832
az=d8+28182928
goto n
bA:ed=2400
ee=300
goto bF
bB:eb=2875
goto bC
bD:ec=562
goto bE
dI:switch c-8{case 0:cc=float64(0.25)
goto y
default:cd=float64(-1)
case 2:goto d7
case 4:goto d8
}
d9:hA= *_i32(a,uint32(l0)+uint32(_consts[186]))
i8= *_f64(a,uint32(hA&15<<3)+uint32(_consts[223]))
hB= *_i32(a,uint32(l0)+uint32(_consts[132]))
hC= *_i32(a,uint32(l0)+uint32(_consts[131]))
hD=Fn29508(m,cd,c,hB,hC)
a=m.M
hE= *_i32(a,uint32(l0)+uint32(_consts[132]))
hF= *_i32(a,uint32(l0)+uint32(_consts[131]))
hG=Fn29508(m,base.F64_mul(cd,i8),c,hE,hF)
a=m.M
ef=hG-hD+f
eg= *_i32(a,uint32(l0)+uint32(_consts[132]))
if eg<ef{goto ea
}
eh=eg
eb:n=eh
goto c
y:hz=Fn27029(m,f,0,c)
a=m.M
cd=base.F64_mul(cc,base.F64_convert_i32_s(hz))
goto d9
d8:cc=float64(0.015625)
goto y
d7:cc=float64(0.0625)
goto y
ea:eh=ef
goto eb
dJ:ei=45136
goto dK
dL:ej=bx
goto dM
dN:ek=ej
goto dO
bG:em=n
goto bH
bI:C=el
goto bJ
bK:en=N
goto bL
bM:u=C
goto bN
o:er=0
hN= *_i32(a,uint32(l0)+uint32(_consts[70]))
if hN!=0{aD=er
goto p
}
hO=int32(*_u8(a,uint32(l0)+uint32(_consts[192])))
if hO==0{goto ec
}
ed:bD=Fn29486(m,l0,by,u,float64(1),0)
a=m.M
hQ= *_i32(a,uint32(l0)+uint32(_consts[131]))
hR= *_i32(a,uint32(l0)+uint32(_consts[132]))
P=hR
aC=hQ
ee:if P<aC{goto ef
}
aD=P-u
goto p
bP:eo=1
bB=(O+aB)>>(uint(eo)%32)
bC=Fn29486(m,l0,bz,bB,float64(1),0)
a=m.M
hM=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bA)))<bC)
if base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bA)))<bC{goto eg
}
ep=O
eh:if base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bA)))<bC{goto ei
}
eq=bB
ej:O=ep
aB=eq
goto bO
eg:ep=bB+eo
goto eh
ei:eq=aB
goto ej
ec:hP=int32(*_u8(a,uint32(l0)+uint32(_consts[206])))
if hP!=1{aD=er
goto p
}
goto ed
ef:es=1
bE=(P+aC)>>(uint(es)%32)
bF=Fn29486(m,l0,by,bE,float64(1),0)
a=m.M
hS=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(float64(1.75),base.F64_convert_i32_s(bD)))<bF)
if base.I32_trunc_sat_f64_s(base.F64_mul(float64(1.75),base.F64_convert_i32_s(bD)))<bF{goto ek
}
et=P
el:if base.I32_trunc_sat_f64_s(base.F64_mul(float64(1.75),base.F64_convert_i32_s(bD)))<bF{goto em
}
eu=bE
en:P=et
aC=eu
goto ee
ek:et=bE+es
goto el
em:eu=aC
goto en
bQ:ew=bG
goto bR
K:hW= *_i32(a,uint32(l0)+uint32(_consts[197]))
bH=Fn29492(m,l0,hW,C,u,l1,l2)
a=m.M
ex= *_i32(a,uint32(l5))
if ex<bH{goto eo
}
ep:v=bH
goto b
eo:hX= *_i32(a,uint32(l0)+uint32(_consts[197]))
hY= *_i32(a,uint32(l0)+uint32(_consts[219]))
if hX<hY{v=ex
goto b
}
*_i32(a,uint32(l5))=bH
goto ep
bb:fq=fp
goto bc
am:h0= *_i32(a,uint32(l0)+uint32(_consts[224]))
if h0==0{goto d
}
h1= *_i32(a,uint32(l0)+uint32(_consts[225]))
if h1!=1{goto d
}
i3= *_i64(a,uint32(l0)+uint32(_consts[226]))
if 999<uint64(i3){goto d
}
fr= *_i64(a,uint32(e)+uint32(_consts[187]))
if fr<=o{goto d
}
h2= *_i32(a,uint32(l0)+uint32(_consts[227]))
if o<=base.I64_extend_i32_s(h2<<3){goto d
}
h3= *_i32(a,uint32(l0)+uint32(_consts[228]))
h4= *_i32(a,uint32(l0)+uint32(_consts[229]))
if h4<<3<=h3{goto d
}
if o+T<fr{goto eq
}
ey= *_i32(a,uint32(l0)+uint32(_consts[131]))
h7= *_i32(a,uint32(e)+uint32(_consts[185]))
bI=ey
bJ=(ey+h7)>>1
er:ez= *_i32(a,uint32(l0)+uint32(_consts[132]))
if ez<bJ{goto es
}
bK=ez
et:if bI<bK{goto eu
}
eA=bK
ev:h=eA
goto e
d:h8= *_i32(a,uint32(l0)+uint32(_consts[131]))
h=h8
goto e
eq:h5= *_i32(a,uint32(l0)+uint32(_consts[131]))
h6= *_i32(a,uint32(e)+uint32(_consts[185]))
bI=h5
bJ=h6
goto er
es:bK=bJ
goto et
eu:eA=bI
goto ev
an:h9= *_i32(a,uint32(e)+uint32(_consts[207]))
aE=h9
goto aq
ao:eE=eC
goto ap
ar:ib= *_i32(a,uint32(l0)+uint32(_consts[193]))
if ib<bL<<1{bN=aE
goto ax
}
goto as
at:eF=bM
goto au
av:eG=eF
goto aw
ay:q=D
goto az
aA:id=int32(*_u8(a,uint32(l0)+uint32(_consts[80])))
if id!=3{goto z
}
ie= *_i32(a,uint32(e)+uint32(_consts[190]))
if ie!=0{goto z
}
ig= *_i32(a,uint32(l0)+uint32(_consts[230]))
if ig!=1{goto z
}
ih=base.I32_div_s(q,int32(16))
if q<=79{bP=q
bQ=ih
goto R
}
eI=q
eJ=4
ew:i4= *_i64(a,uint32(e)+uint32(_consts[231]))
fs=base.I64_div_s(i4-o,base.I64_extend_i32_s(eJ))
if fs==0{goto ex
}
i5=base.I64_div_s(aP-o,fs)
eK=base.I32_wrap_i64(i5)
ey:h=eI-eK
goto e
R:if bQ==0{bR=bP
goto F
}
eI=bP
eJ=bQ
goto ew
z:eH=base.I32_div_s(q*5,int32(4))
if D<eH{goto ez
}
bO=eH
eA:ii=base.I32_div_s(bO,int32(3))
bP=bO
bQ=ii
goto R
ez:bO=D
goto eA
ex:eK=0
goto ey
aB:h=D
goto e
aC:i6=base.I64_div_s(base.I64_extend_i32_u(D-q)*(o-aP),o-T)
eL=base.I32_wrap_i64(i6)
goto aD
aE:ik= *_i32(a,uint32(eM<<2)+uint32(_consts[232]))
eN=ik
goto aF
aG:bS=eO
goto aH
aI:im= *_i32(a,uint32(e)+uint32(_consts[196]))
if im!=0{goto eB
}
iu= *_i32(a,uint32(l0)+uint32(_consts[186]))
if iu==0{x=aF
E=aF
goto g
}
iv= *_i32(a,uint32(e)+uint32(_consts[207]))
bU=base.B2i32(Q&255==1)
eT=0
switch j-8{case 0:goto eC
default:aG=eT
aH=eT
case 2:goto eD
case 4:goto eE
}
A:iw= *_i32(a,uint32(e)+uint32(_consts[222]))
if Q&255==1{goto eF
}
eX=553
eG:if Q&255==1{goto eH
}
eY=8000
eI:eZ=Fn29519(m,iv,iw,eX,eY,aG,aH)
a=m.M
switch j-8{case 0:cg=float64(0.25)
goto B
default:ch=float64(-1)
case 2:goto eJ
case 4:goto eK
}
eL:if l1*l2<101377{goto eM
}
fx=float64(1)
eN:iy= *_i32(a,uint32(l0)+uint32(_consts[132]))
iz= *_i32(a,uint32(l0)+uint32(_consts[131]))
iA=Fn29508(m,ch,j,iy,iz)
a=m.M
iB= *_i32(a,uint32(l0)+uint32(_consts[132]))
iC= *_i32(a,uint32(l0)+uint32(_consts[131]))
iD=Fn29508(m,base.F64_mul(ch,fx),j,iB,iC)
a=m.M
iE= *_i32(a,uint32(l0)+uint32(_consts[132]))
x=iD-iA+eZ
E=iE
goto g
eB:eQ= *_i32(a,uint32(e)+uint32(_consts[208]))
switch j-8{case 0:ce=float64(0.25)
goto C
default:cf=float64(-1)
case 2:goto eO
case 4:goto eP
}
eQ:io= *_i32(a,uint32(l0)+uint32(_consts[132]))
ip= *_i32(a,uint32(l0)+uint32(_consts[131]))
iq=Fn29508(m,cf,j,io,ip)
a=m.M
ir= *_i32(a,uint32(l0)+uint32(_consts[132]))
is= *_i32(a,uint32(l0)+uint32(_consts[131]))
it=Fn29508(m,base.F64_mul(cf,float64(0.75)),j,ir,is)
a=m.M
eR=it-iq+eQ
bT= *_i32(a,uint32(l0)+uint32(_consts[132]))
if bT<eR{goto eR
}
eS=bT
eS:x=eS
E=bT
goto g
C:in=Fn27029(m,eQ,0,j)
a=m.M
cf=base.F64_mul(ce,base.F64_convert_i32_s(in))
goto eQ
eP:ce=float64(0.015625)
goto C
eO:ce=float64(0.0625)
goto C
eR:eS=eR
goto eS
eE:eW=bU<<11|base.B2i32(1<uint32(w))<<10
aG=eW+28213648
aH=eW+28217744
goto A
eD:eV=bU<<11|base.B2i32(1<uint32(w))<<10
aG=eV+28192144
aH=eV+28196240
goto A
eC:eU=bU<<11|base.B2i32(1<uint32(w))<<10
aG=eU+28170640
aH=eU+28174736
goto A
eF:eX=400
goto eG
eH:eY=5000
goto eI
B:ix=Fn27029(m,eZ,0,j)
a=m.M
ch=base.F64_mul(cg,base.F64_convert_i32_s(ix))
goto eL
eK:cg=float64(0.015625)
goto B
eJ:cg=float64(0.0625)
goto B
eM:fx=float64(0.75)
goto eN
f:iO= *_i32(a,uint32(l0)+uint32(_consts[186]))
fb= *_i32(a,uint32(e+base.B2i32(1<uint32(iO))<<2)+uint32(_consts[207]))
if fb<h{goto eT
}
fc=h
eU:iP= *_i32(a,uint32(eN+fc<<2))
x=iP
E=aF
goto g
aJ:iJ=int32(*_u8(a,uint32(l0)+uint32(_consts[206])))
if iJ!=1{goto f
}
goto aK
aL:e0= *_i32(a,uint32(e)+uint32(_consts[185]))
if e0<h{goto eV
}
e1=h
eW:e2=e1
goto aM
eV:e1=e0
goto eW
aP:e6=bV<<11|base.B2i32(1<uint32(w))<<10
aI=e6+28221840
aJ=e6+28225936
goto k
aO:e5=bV<<11|base.B2i32(1<uint32(w))<<10
aI=e5+28200336
aJ=e5+28204432
goto k
aN:e4=bV<<11|base.B2i32(1<uint32(w))<<10
aI=e4+28178832
aJ=e4+28182928
goto k
aQ:e9=2400
fa=300
goto aV
aR:e7=2875
goto aS
aT:e8=562
goto aU
eT:fc=fb
goto eU
aW:fd=x
goto aX
aY:R=E
goto aZ
a0:fe=h
goto a1
a2:F=R
goto a3
a5:ff=1
b0=(S+aL)>>(uint(ff)%32)
b1=Fn29486(m,l0,bY,b0,float64(1),0)
a=m.M
iV=base.B2i32(base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bZ)))<b1)
if base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bZ)))<b1{goto eX
}
fg=S
eY:if base.I32_trunc_sat_f64_s(base.F64_mul(float64(2),base.F64_convert_i32_s(bZ)))<b1{goto eZ
}
fh=b0
e0:S=fg
aL=fh
goto a4
eX:fg=b0+ff
goto eY
eZ:fh=aL
goto e0
a6:fj=b2
goto a7
a8:iX= *_i32(a,uint32(l0)+uint32(_consts[197]))
iY= *_i32(a,uint32(l0)+uint32(_consts[219]))
if iX<iY{fl=aN
fm=aN
goto ba
}
*_i32(a,uint32(l5))=aM
fk=aM
goto a9
ak: *_i32(a,uint32(b)+uint32(_consts[233]))=v
goto al
}
func Fn31122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var du,dv,dw,b,A,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,a9 int32
var ar,dH,L,dI,ba,as,bb,at,f,dJ,dK,au,dL,dM,dN,bc int32
var av,dO,N,dP,bd,be,dQ,bf,aw,dR,ax,dS,g,dT,Z,dU int32
var aa,dV,t,dW,dX,dY,dZ,d0,d1,d2,d3,d4,u,bg,ay,bh int32
var bi,bj,bk,bl,bm,bn,bo,bp,d5,bq,B,d6,d7,d8,br,w int32
var bs,d9,bt,bu,ab,O,az,bv,bw,aA,bx,ea,aB,by,bz,v int32
var bA,eb,ec,bB,bC,ed,ee,ef,eg,eh,aC,ac,aD,P,bD,ei int32
var aE,ej,h,ek,el,n,em,en,bE,eo,ep,bF,bG,bH,bI,bJ int32
var bK,C,bL,aF,bM,bN,bO,bP,r,ad,aG,aH,bQ,Q,bR,R int32
var eq,ae,bS,bT,er,af,bU,es,bV,bW,et,bX,bY,aI,aJ,ag int32
var eu,S,T,ev,ew,ex,aK,ah,s,aL,aM,ey,ez,x,bZ,b0 int32
var eA,eB,b1,D,b2,b3,eC,eD,ai,b4,aN,E,y,b5,aO,eE int32
var eF,b6,aj,ak,b7,b8,U,b9,ca,cb,aP,aQ,aR,cc,cd,ce int32
var cf,j,V,eG,eH,eI,eJ,aS,eK,eL,eM,eN,W,eO,cg,ch int32
var ci,cj,ck,cl,cm,cn,co,cp,eP,eQ,X,F,cq,cr,eR,cs int32
var al,ct,cu,eS,cv,cw,am,cx,eT,cy,G,cz,cA,eU,cB,cC int32
var cD,o,p,q,k,H,c,Y,i,eV,eW,aT,aU,cE,cF,cG int32
var eX,aV,aW,eY,cH,eZ,cI,aX,cJ,aY,z,cK,cL,e0,cM,e1 int32
var e2,cN,cO,cP,cQ,cR,cS,e3,cT,aZ,e4,cU,cV,l,cW,I int32
var cX,cY,cZ,c0,an,c1,c2,c3,c4,c5,c6,c7,J,a0,c8,c9 int32
var da,db,e5,dc,e6,ao,dd,de,df,a1,K,dg,dh,a2,di,a3 int32
var dj,a4,dk,ap,dl,dm,dn,do,a5,dp,a6,dq,a7,dr,aq,e7 int32
var ds,e8,a8,e9,fa,dt,fb,fc,fd,d,e int32
var fe,ff int64
du=m.G0
dv=m.G4
if du-dv<65536{goto r
}
dw=m.G0
b=dw-32
m.G0=b
A=2
dx=Fn30803(m,l0,0)
a=m.M
dy=m.ExcPending
if dy!=0{goto b
}
if dx!=0{d=A
e=b
goto a
}
dz=Fn30831(m,l0,25735600,l1+132)
a=m.M
dA=m.ExcPending
if dA!=0{goto b
}
if dz!=0{d=A
e=b
goto a
}
dB= *_i32(a,uint32(l1)+168)
dC= *_i32(a,uint32(l1)+204)
*_i32(a,uint32(l1)+168)=dB+dC<<16
dD= *_i32(a,uint32(l1)+132)
if dD!=1346785840{d=A
e=b
goto a
}
dE= *_i32(a,uint32(l1)+136)
if 4<uint32(dE){d=A
e=b
goto a
}
dF= *_i32(a,uint32(l1)+144)
if uint32(dF)<58{d=A
e=b
goto a
}
dG= *_i32(a,uint32(l1)+140)
if dG!=3338{d=A
e=b
goto a
}
a9= *_i32(a,uint32(l1)+152)
ar=Fn30803(m,l0,a9)
a=m.M
dH=m.ExcPending
if dH!=0{goto b
}
*_i32(a,uint32(b)+12)=ar
if ar!=0{d=ar
e=b
goto a
}
L=Fn30802(m,l0,b+12)
a=m.M
dI=m.ExcPending
if dI!=0{goto b
}
ba= *_i32(a,uint32(b)+12)
if ba!=0{d=ba
e=b
goto a
}
as=8
if 13106<uint32(L){d=as
e=b
goto a
}
bb= *_i32(a,uint32(l0)+4)
if uint32(bb-a9)<=uint32(L*5+2){d=as
e=b
goto a
}
if uint32(bb)<=uint32(L*23+95){d=as
e=b
goto a
}
*_i32(a,uint32(l1))=L
at=0
*_i32(a,uint32(b)+24)=at
if l2<at{d=at
e=b
goto a
}
f=l2&65535
if uint32(L)<=uint32(f){goto s
}
dJ= *_i32(a,uint32(l1)+204)
dK= *_i32(a,uint32(l1)+152)
au=Fn30803(m,l0,dK)
a=m.M
dL=m.ExcPending
if dL!=0{goto b
}
*_i32(a,uint32(b)+12)=au
if au!=0{d=au
e=b
goto a
}
dM=Fn30802(m,l0,b+12)
a=m.M
dN=m.ExcPending
if dN!=0{goto b
}
bc= *_i32(a,uint32(b)+12)
if bc!=0{d=bc
e=b
goto a
}
if uint32(dM)<=uint32(f){d=6
e=b
goto a
}
av=Fn30804(m,l0,f*5)
a=m.M
dO=m.ExcPending
if dO!=0{goto b
}
*_i32(a,uint32(b)+12)=av
if av!=0{d=av
e=b
goto a
}
N=Fn30802(m,l0,b+12)
a=m.M
dP=m.ExcPending
if dP!=0{goto b
}
bd= *_i32(a,uint32(b)+12)
if bd!=0{d=bd
e=b
goto a
}
be=Fn30829(m,l0,b+12)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto b
}
bf= *_i32(a,uint32(b)+12)
if bf!=0{d=bf
e=b
goto a
}
*_i32(a,uint32(l1)+244)=be
*_i32(a,uint32(l1)+240)=N
aw=Fn30803(m,l0,be)
a=m.M
dR=m.ExcPending
if dR!=0{goto b
}
*_i32(a,uint32(b)+12)=aw
if aw!=0{d=aw
e=b
goto a
}
ax=Fn30819(m,l0,N)
a=m.M
dS=m.ExcPending
if dS!=0{goto b
}
*_i32(a,uint32(b)+12)=ax
if ax!=0{d=ax
e=b
goto a
}
if uint32(N)<13{goto d
}
g= *_i32(a,uint32(l0)+32)
dT=int32(*_u8(a,uint32(g)+1))
Z=16
dU=int32(*_u8(a,uint32(g)))
aa=24
dV=int32(*_u8(a,uint32(g)+2))
t=8
*_i32(a,uint32(l1)+248)=(dT<<(uint(Z)%32)|dU<<(uint(aa)%32)|dV<<(uint(t)%32))>>(uint(t)%32)
dW=int32(*_u8(a,uint32(g)+4))
dX=int32(*_u8(a,uint32(g)+3))
dY=int32(*_u8(a,uint32(g)+5))
*_i32(a,uint32(l1)+252)=(dW<<(uint(Z)%32)|dX<<(uint(aa)%32)|dY<<(uint(t)%32))>>(uint(t)%32)
dZ=int32(*_u8(a,uint32(g)+7))
d0=int32(*_u8(a,uint32(g)+6))
d1=int32(*_u8(a,uint32(g)+8))
*_i32(a,uint32(l1)+256)=(dZ<<(uint(Z)%32)|d0<<(uint(aa)%32)|d1<<(uint(t)%32))>>(uint(t)%32)
d2=int32(*_u8(a,uint32(g)+10))
d3=int32(*_u8(a,uint32(g)+9))
d4=int32(*_u8(a,uint32(g)+11))
*_i32(a,uint32(l1)+260)=(d2<<(uint(Z)%32)|d3<<(uint(aa)%32)|d4<<(uint(t)%32))>>(uint(t)%32)
u=int32(*_u8(a,uint32(g)+12))
bg=u&4
if bg!=0{goto t
}
bj=0
u:bk=u&32
if bk!=0{goto v
}
bl=14
w:bm=u&16
if bm!=0{goto x
}
bn=13
y:if uint32(N)<uint32(bj+bn){goto d
}
bo=g+13
if bg==0{w=bo
goto k
}
bp=int32(*_u8(a,uint32(bo)))
if u&8!=0{goto z
}
bq=bp
B=g+14
A: *_i32(a,uint32(l1)+268)=bq
if u&3!=0{w=B
goto k
}
d6=int32(*_u8(a,uint32(B)+1))
d7=int32(*_u8(a,uint32(B)))
d8=int32(*_u8(a,uint32(B)+2))
br=8
*_i32(a,uint32(l1)+276)=(d6<<16|d7<<24|d8<<(uint(br)%32))>>(uint(br)%32)
w=B+3
k:if bm==0{goto B
}
bs=int32(*_u8(a,uint32(w)))
if bk!=0{goto C
}
bt=bs
bu=w+1
D: *_i32(a,uint32(l1)+272)=bt
ab=bu
E:O=g+N
if u&64==0{goto F
}
az=ab+1
if uint32(O)<uint32(az){goto f
}
bv=int32(*_u8(a,uint32(ab)))
if bv!=0{goto G
}
bz=az
H: *_i32(a,uint32(b)+12)=0
v=bz
I:bA=v+5
if uint32(O)<uint32(bA){goto d
}
eb=int32(*_u8(a,uint32(v)+1))
ec=int32(*_u8(a,uint32(v)))
bB=8
bC=eb|ec<<(uint(bB)%32)
*_i32(a,uint32(l1)+280)=bC
ed=int32(*_u8(a,uint32(v)+4))
ee=int32(*_u8(a,uint32(v)+3))
ef=int32(*_u8(a,uint32(v)+2))
*_i32(a,uint32(l1)+284)=ed|(ee<<(uint(bB)%32)|ef<<16)
if dJ==0{goto g
}
if uint32(O)<uint32(v+6){goto d
}
eg=int32(*_u8(a,uint32(bA)))
*_i32(a,uint32(l1)+280)=eg<<16|bC
g:Fn30821(m,l0)
a=m.M
eh=m.ExcPending
if eh!=0{goto b
}
aC= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+24)=aC
if aC!=0{d=aC
e=b
goto a
}
ac= *_i32(a,uint32(l1)+280)
aD= *_i32(a,uint32(l1)+284)
P= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+428)=l1+424
*_i32(a,uint32(l1)+424)=0
*_i32(a,uint32(l1)+292)=aD
*_i32(a,uint32(l1)+288)=P
bD=Fn30803(m,l0,aD)
a=m.M
ei=m.ExcPending
if ei!=0{goto b
}
if bD!=0{d=bD
e=b
goto a
}
aE=Fn30819(m,l0,ac)
a=m.M
ej=m.ExcPending
if ej!=0{goto b
}
*_i32(a,uint32(b)+12)=aE
if aE!=0{d=aE
e=b
goto a
}
h= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+436)=h
if uint32(ac)<15{o=l0
p=l1
q=f
k=b
goto c
}
ek=int32(*_u8(a,uint32(h)+1))
el=int32(*_u8(a,uint32(h)))
n=8
*_i32(a,uint32(l1)+296)=ek|el<<(uint(n)%32)
em=int32(*_u8(a,uint32(h)+3))
en=int32(*_u8(a,uint32(h)+2))
bE=em|en<<(uint(n)%32)
*_i32(a,uint32(l1)+300)=bE
eo=int32(*_u8(a,uint32(h)+5))
ep=int32(*_u8(a,uint32(h)+4))
bF=eo|ep<<(uint(n)%32)
*_i32(a,uint32(l1)+304)=bF
bG=int32(*_u16(a,uint32(h)+6))
*_i32(a,uint32(l1)+308)=base.I32_extend16_s(bG<<(uint(n)%32)|int32(uint32(bG)>>(uint(n)%32)))
bH=int32(*_u16(a,uint32(h)+8))
*_i32(a,uint32(l1)+312)=base.I32_extend16_s(bH<<(uint(n)%32)|int32(uint32(bH)>>(uint(n)%32)))
bI=int32(*_u16(a,uint32(h)+10))
*_i32(a,uint32(l1)+316)=base.I32_extend16_s(bI<<(uint(n)%32)|int32(uint32(bI)>>(uint(n)%32)))
bJ=int32(*_u16(a,uint32(h)+12))
*_i32(a,uint32(l1)+320)=base.I32_extend16_s(bJ<<(uint(n)%32)|int32(uint32(bJ)>>(uint(n)%32)))
bK=int32(*_i8(a,uint32(h)+14))
C=bK&255
*_i32(a,uint32(l1)+324)=C
bL=h+15
*_i32(a,uint32(b)+28)=bL
if bE==0{o=l0
p=l1
q=f
k=b
goto c
}
if bF==0{o=l0
p=l1
q=f
k=b
goto c
}
aF=C&4
if aF==0{goto J
}
bP=bL
K:r=ac+h
if bK<0{goto L
}
S=bP
M:T=S+3
if uint32(r)<uint32(T){o=l0
p=l1
q=f
k=b
goto c
}
*_i32(a,uint32(b)+28)=T
ev=int32(*_u8(a,uint32(S)+2))
ew=int32(*_u8(a,uint32(S)+1))
ex=int32(*_u8(a,uint32(S)))
aK=ev|(ew<<8|ex<<16)
if aK!=0{goto N
}
aN=T
O:E=aN+1
if uint32(r)<uint32(E){o=l0
p=l1
q=f
k=b
goto c
}
*_i32(a,uint32(b)+28)=E
y=int32(*_u8(a,uint32(aN)))
*_i32(a,uint32(l1)+392)=y
if uint32(r)<uint32(E+y<<1){o=l0
p=l1
q=f
k=b
goto c
}
b5=0
aO=Fn30786(m,P,4,b5,y,b5,b+12)
a=m.M
eE=m.ExcPending
if eE!=0{goto b
}
*_i32(a,uint32(l1)+396)=aO
eF= *_i32(a,uint32(b)+12)
if eF!=0{H=l0
c=l1
Y=f
i=b
goto e
}
if y==0{j=E
goto l
}
b6=0
if y!=1{goto P
}
aR=E
cc=b6
Q:cd=2
ce=int32(*_u16(a,uint32(aR)))
cf=8
*_i32(a,uint32(aO+cc<<(uint(cd)%32)))=base.I32_extend16_s(ce<<(uint(cf)%32)|int32(uint32(ce)>>(uint(cf)%32)))
j=aR+cd
l:V=j+8
if uint32(r)<uint32(V){o=l0
p=l1
q=f
k=b
goto c
}
*_i32(a,uint32(b)+28)=j+1
eG=int32(*_u8(a,uint32(j)))
*_i32(a,uint32(l1)+400)=eG
*_i32(a,uint32(b)+28)=j+2
eH=int32(*_u8(a,uint32(j)+1))
*_i32(a,uint32(l1)+404)=eH
*_i32(a,uint32(b)+28)=j+4
eI=int32(*_u8(a,uint32(j)+3))
eJ=int32(*_u8(a,uint32(j)+2))
aS=8
*_i32(a,uint32(l1)+356)=eI|eJ<<(uint(aS)%32)
eK=int32(*_u8(a,uint32(j)+5))
eL=int32(*_u8(a,uint32(j)+4))
*_i32(a,uint32(l1)+344)=eK|eL<<(uint(aS)%32)
eM=int32(*_u8(a,uint32(j)+7))
eN=int32(*_u8(a,uint32(j)+6))
W=eM|eN<<(uint(aS)%32)
*_i32(a,uint32(l1)+408)=W
*_i32(a,uint32(b)+28)=V
eO= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+412)=V+aD-eO
if W==0{o=l0
p=l1
q=f
k=b
goto c
}
cg=1
ch=int32(uint32(C)>>3)&cg
ci=C&16
cj=4
ck=C&32
cl=5
cm=C&2
if cm!=0{goto R
}
cn=cj
S:if uint32(r)<uint32(V+W*(ch|int32(uint32(aF)>>(uint(cg)%32))+int32(uint32(ci)>>(uint(cj)%32))+int32(uint32(ck)>>(uint(cl)%32))+cn)){o=l0
p=l1
q=f
k=b
goto c
}
co=0
cp=Fn30786(m,P,16,co,W,co,b+12)
a=m.M
eP=m.ExcPending
if eP!=0{goto b
}
*_i32(a,uint32(l1)+416)=cp
eQ= *_i32(a,uint32(b)+12)
if eQ!=0{H=l0
c=l1
Y=f
i=b
goto e
}
X=V
F=cp
cq=W
T:cr=int32(*_u8(a,uint32(X)))
if cm!=0{goto U
}
cs=cr
al=X+1
V: *_i32(a,uint32(F))=cs
if aF!=0{goto W
}
eS= *_i32(a,uint32(l1)+328)
cv=eS
cw=al
X: *_i32(a,uint32(F+4))=cv
am=cw+ch
cx=int32(*_u8(a,uint32(am)))
if ci!=0{goto Y
}
cy=cx
G=am+1
Z: *_i32(a,uint32(F+8))=cy
cz=int32(*_u8(a,uint32(G)+1))
cA=int32(*_u8(a,uint32(G)))
if ck!=0{goto aa
}
cB=cA<<8|cz
cC=G+2
ab: *_i32(a,uint32(F+12))=cB
cD=cq-1
if cD!=0{X=cC
F=F+16
cq=cD
goto T
}
H=l0
c=l1
Y=f
i=b
e:Fn30821(m,H)
a=m.M
eV=m.ExcPending
if eV!=0{goto b
}
eW= *_i32(a,uint32(H)+8)
*_i32(a,uint32(c)+436)=0
*_i32(a,uint32(c)+432)=eW
aT= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+24)=aT
if aT!=0{d=aT
e=i
goto a
}
*_i32(a,uint32(c)+4)=Y
aU= *_i32(a,uint32(c)+408)
cE=1
*_i32(a,uint32(c)+16)=aU+cE
cF= *_i32(a,uint32(c)+8)
cG=cF|cE
*_i32(a,uint32(c)+8)=cG
if aU==0{goto m
}
eX= *_i32(a,uint32(c)+416)
aV=eX+12
aW=aU
ac:eY= *_i32(a,uint32(aV))
if eY==0{goto ad
}
if aW!=0{cI=cG
goto ae
}
m:eZ= *_i32(a,uint32(c)+380)
if eZ==0{goto af
}
cI=cF& -2
ae:aX= *_i32(a,uint32(c)+324)
if aX&1!=0{goto ag
}
cJ=16
ah:aY=cI|(aX^-1)&4|cJ
*_i32(a,uint32(c)+8)=aY
z= *_i32(a,uint32(c)+380)
if z!=0{goto ai
}
cL=aY
aj:e0= *_i32(a,uint32(c)+420)
if e0!=0{goto ak
}
al:cM= *_i32(a,uint32(c)+372)
*_i32(a,uint32(c)+20)=cM
if cM==0{goto am
}
an: *_i64(a,uint32(c)+28)=0
e2= *_i32(a,uint32(c)+376)
*_i32(a,uint32(c)+24)=e2
fe= *_i64(a,uint32(c)+308)
*_i64(a,uint32(c)+52)=fe
ff= *_i64(a,uint32(c)+316)
*_i64(a,uint32(c)+60)=ff
cN= *_i32(a,uint32(c)+300)
*_u16(a,uint32(c)+68)=uint16(cN)
cO= *_i32(a,uint32(c)+320)
*_u16(a,uint32(c)+70)=uint16(cO)
cP= *_i32(a,uint32(c)+312)
*_u16(a,uint32(c)+72)=uint16(cP)
cQ=base.I32_extend16_s(cO)-base.I32_extend16_s(cP)
cR=base.I32_div_u_s(cN&65535*12,int32(10))
if base.I32_extend16_s(cR)<cQ{goto ao
}
cS=cR
ap: *_u16(a,uint32(c)+74)=uint16(cS)
if z!=0{goto aq
}
dc=aX
ar:if dc&4==0{goto as
}
ao= *_i32(a,uint32(c)+408)
if ao==0{goto at
}
dd=ao&3
de= *_i32(a,uint32(c)+416)
df=0
if 4<=uint32(ao){goto au
}
dn=df
do=de
av:a5=dn
dp=dd
a6=do+4
aw:dq= *_i32(a,uint32(a6))
if dq<a5{goto ax
}
a7=dq
ay:dr=dp-1
if dr!=0{a5=a7
dp=dr
a6=a6+16
goto aw
}
aq=a7
h: *_u16(a,uint32(c)+76)=uint16(aq)
e7=int32(*_u16(a,uint32(c)+74))
*_u16(a,uint32(c)+78)=uint16(e7)
ds=int32(*_u16(a,uint32(c)+68))
e8=base.I32_div_u_s(ds,int32(30))
*_u16(a,uint32(c)+82)=uint16(e8)
a8=0
e9=base.I32_div_u_s(ds,int32(10))
fa=a8-e9
*_u16(a,uint32(c)+80)=uint16(fa)
*_i32(a,uint32(i)+12)=c
*_i64(a,uint32(i)+16)=281489831782755
dt=Fn30787(m,25735416,a8,i+12,a8)
a=m.M
fb=m.ExcPending
if fb!=0{goto b
}
fc= *_i32(a,uint32(c)+420)
if fc==0{d=dt
e=i
goto a
}
fd= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=fd|64
d=dt
e=i
a:m.G0=e+32
return d
r:base.Wasm_trap_unreachable()
for{}
b:return 0
s:d=6
e=b
goto a
f: *_i32(a,uint32(b)+12)=8
goto g
d: *_i32(a,uint32(b)+12)=8
goto g
t:if u&8!=0{goto az
}
ay=1
aA:bh=3
if u&bh!=0{goto aB
}
bi=ay+bh
aC:bj=bi
goto u
az:ay=2
goto aA
aB:bi=ay
goto aC
v:bl=15
goto w
x:bn=bl
goto y
z:d5=int32(*_u8(a,uint32(g)+14))
bq=base.I32_extend16_s(d5|bp<<8)
B=g+15
goto A
B:ab=w
goto E
C:d9=int32(*_u8(a,uint32(w)+1))
bt=base.I32_extend16_s(d9|bs<<8)
bu=w+2
goto D
F:v=ab
goto I
G:bw=bv
aA=az
aD:bx=aA+2
if uint32(O)<uint32(bx){goto f
}
ea=int32(*_u8(a,uint32(aA)))
aB=bx+ea
if uint32(O)<uint32(aB){goto f
}
by=bw-1
if by!=0{bw=by
aA=aB
goto aD
}
bz=aB
goto H
c: *_i32(a,uint32(k)+12)=8
H=o
c=p
Y=q
i=k
goto e
J:if uint32(ac)<17{o=l0
p=l1
q=f
k=b
goto c
}
bM=int32(*_u16(a,uint32(h)+15))
bN=8
*_i32(a,uint32(l1)+328)=base.I32_extend16_s(bM<<(uint(bN)%32)|int32(uint32(bM)>>(uint(bN)%32)))
bO=h+17
*_i32(a,uint32(b)+28)=bO
bP=bO
goto K
L:ad=b+28
aG= *_i32(a,uint32(ad))
aH=aG+1
if uint32(r)<uint32(aH){aI=8
aJ=aG
goto n
}
bQ=int32(*_u8(a,uint32(aG)))
if bQ!=0{goto aE
}
bY=aH
aF:aI=0
aJ=bY
n: *_i32(a,uint32(ad))=aJ
ag=aI
o: *_i32(a,uint32(b)+12)=ag
if ag!=0{H=l0
c=l1
Y=f
i=b
goto e
}
eu= *_i32(a,uint32(b)+28)
S=eu
goto M
aE:Q=aH
bR=bQ
aG:R=Q+2
if uint32(r)<uint32(R){goto aH
}
eq=int32(*_u8(a,uint32(Q)))
ae=R+eq
if uint32(r)<uint32(ae){goto aI
}
bS= *(*int32)(unsafe.Add(a,_consts[234]))
if bS==0{goto p
}
bT=int32(*_u8(a,uint32(Q)+1))
er= *(*int32)(unsafe.Add(a,_consts[235]))
if bT!=er{goto aJ
}
bV=bS
aK:bW=m.T0[bV].(func(*base.Module,int32,int32,int32)int32)(m,R,ae,l1+288)
a=m.M
et=m.ExcPending
if et!=0{goto b
}
if bW!=0{aI=bW
aJ=R
goto n
}
p:bX=bR-1
if bX!=0{Q=ae
bR=bX
goto aG
}
bY=ae
goto aF
aH: *_i32(a,uint32(ad))=Q
ag=8
goto o
aI: *_i32(a,uint32(ad))=R
ag=8
goto o
aJ:af=25735736
aL:bU= *_i32(a,uint32(af+4))
if bU==0{goto p
}
es= *_i32(a,uint32(af))
if bT!=es{af=af+8
goto aL
}
bV=bU
goto aK
N:ah=T+aK
if uint32(r)<uint32(ah){o=l0
p=l1
q=f
k=b
goto c
}
*_i32(a,uint32(b)+28)=ah
s=T
aL=aK
aM:aM=s+4
if uint32(ah)<uint32(aM){goto i
}
ey=int32(*_u8(a,uint32(s)+1))
ez=int32(*_u8(a,uint32(s)))
x=ey|ez<<8
if uint32(x)<4{goto i
}
if uint32(aL)<uint32(x){goto i
}
bZ=int32(*_u16(a,uint32(s)+2))
b0=8
switch(bZ<<(uint(b0)%32)|int32(uint32(bZ)>>(uint(b0)%32)))&65535-1{case 0:goto aN
case 1:goto aO
case 2:goto aP
default:}
j:b4=aL-x
if b4!=0{s=s+x
aL=b4
goto aM
}
i:aN=ah
goto O
q: *_i32(a,uint32(b)+12)=ai
if ai!=0{d=ai
e=b
goto a
}
goto j
aP:eC=Fn31123(m,aM,x-4,P,l1+376)
a=m.M
eD=m.ExcPending
if eD!=0{goto b
}
ai=eC
goto q
aO:if uint32(x)<36{goto j
}
b1=int32(*_u16(a,uint32(s)+14))
D=8
*_i32(a,uint32(l1)+332)=base.I32_extend16_s(b1<<(uint(D)%32)|int32(uint32(b1)>>(uint(D)%32)))
b2=int32(*_u16(a,uint32(s)+16))
*_i32(a,uint32(l1)+336)=base.I32_extend16_s(b2<<(uint(D)%32)|int32(uint32(b2)>>(uint(D)%32)))
b3=int32(*_u16(a,uint32(s)+18))
*_i32(a,uint32(l1)+340)=base.I32_extend16_s(b3<<(uint(D)%32)|int32(uint32(b3)>>(uint(D)%32)))
goto j
aN:eA=Fn31123(m,aM,x-4,P,l1+372)
a=m.M
eB=m.ExcPending
if eB!=0{goto b
}
ai=eA
goto q
P:aj=aO
ak=E
b7=b6
aQ:b8=int32(*_u16(a,uint32(ak)))
U=8
*_i32(a,uint32(aj))=base.I32_extend16_s(b8<<(uint(U)%32)|int32(uint32(b8)>>(uint(U)%32)))
b9=4
ca=2
cb=int32(*_u16(a,uint32(ak+ca)))
*_i32(a,uint32(aj+b9))=base.I32_extend16_s(cb<<(uint(U)%32)|int32(uint32(cb)>>(uint(U)%32)))
aP=ak+b9
aQ=b7+ca
if y&254!=aQ{aj=aj+U
ak=aP
b7=aQ
goto aQ
}
if y&1==0{j=aP
goto l
}
aR=aP
cc=aQ
goto Q
R:cn=cl
goto S
U:eR=int32(*_u8(a,uint32(X)+1))
cs=eR|cr<<8
al=X+2
goto V
W:ct=int32(*_u16(a,uint32(al)))
cu=8
cv=base.I32_extend16_s(ct<<(uint(cu)%32)|int32(uint32(ct)>>(uint(cu)%32)))
cw=al+2
goto X
Y:eT=int32(*_u8(a,uint32(am)+1))
cy=eT|cx<<8
G=am+2
goto Z
aa:eU=int32(*_u8(a,uint32(G)+2))
cB=eU|(cz<<8|cA<<16)
cC=G+3
goto ab
ad:cH=aW-1
if cH!=0{aV=aV+16
aW=cH
goto ac
}
goto m
af:d=3
e=i
goto a
ag:cJ=32
goto ah
ai:cK=aY|2
*_i32(a,uint32(c)+8)=cK
cL=cK
goto aj
ak: *_i32(a,uint32(c)+8)=cL|64
goto al
am:e1= *_i32(a,uint32(c)+368)
*_i32(a,uint32(c)+20)=e1
goto an
ao:cS=cQ
goto ap
aq:e3= *_i32(a,uint32(c)+100)
cT=0
aZ=Fn30786(m,e3,16,cT,z,cT,i+24)
a=m.M
e4=m.ExcPending
if e4!=0{goto b
}
*_i32(a,uint32(c)+32)=aZ
cU= *_i32(a,uint32(i)+24)
if cU!=0{d=cU
e=i
goto a
}
cV= *_i32(a,uint32(c)+388)
if z!=1{goto aR
}
J=aZ
a0=cV
aS:c8= *_i32(a,uint32(a0)+4)
*_u16(a,uint32(J))=uint16(c8)
c9= *_i32(a,uint32(a0))
*_u16(a,uint32(J)+2)=uint16(c9)
da=6
db=c8<<(uint(da)%32)
*_i32(a,uint32(J)+12)=db
*_i32(a,uint32(J)+8)=c9<<(uint(da)%32)
*_i32(a,uint32(J)+4)=db
aT: *_i32(a,uint32(c)+28)=z
e5= *_i32(a,uint32(c)+324)
dc=e5
goto ar
aR:l=aZ
cW=z& -2
I=cV
aU:cX=2
cY= *_i32(a,uint32(I))
*_u16(a,uint32(l+cX))=uint16(cY)
cZ=4
c0= *_i32(a,uint32(I+cZ))
*_u16(a,uint32(l))=uint16(c0)
an=6
*_i32(a,uint32(l+8))=cY<<(uint(an)%32)
c1= *_i32(a,uint32(I+40))
*_u16(a,uint32(l+16))=uint16(c1)
c2= *_i32(a,uint32(I+36))
*_u16(a,uint32(l+18))=uint16(c2)
c3=c0<<(uint(an)%32)
*_i32(a,uint32(l+12))=c3
*_i32(a,uint32(l+cZ))=c3
c4=c1<<(uint(an)%32)
*_i32(a,uint32(l+28))=c4
*_i32(a,uint32(l+24))=c2<<(uint(an)%32)
*_i32(a,uint32(l+20))=c4
c5=I+72
c6=l+32
c7=cW-cX
if c7!=0{l=c6
cW=c7
I=c5
goto aU
}
if z&1==0{goto aT
}
J=c6
a0=c5
goto aS
as:e6= *_i32(a,uint32(c)+328)
aq=e6
goto h
at:aq=0
goto h
au:a1=df
K=de
dg=ao& -4
aV:dh= *_i32(a,uint32(K+4))
if dh<a1{goto aW
}
a2=dh
aX:di= *_i32(a,uint32(K+20))
if di<a2{goto aY
}
a3=di
aZ:dj= *_i32(a,uint32(K+36))
if dj<a3{goto a0
}
a4=dj
a1:dk= *_i32(a,uint32(K+52))
if dk<a4{goto a2
}
ap=dk
a3:dl=K- -64
dm=dg-4
if dm!=0{a1=ap
K=dl
dg=dm
goto aV
}
if dd==0{aq=ap
goto h
}
dn=ap
do=dl
goto av
aW:a2=a1
goto aX
aY:a3=a2
goto aZ
a0:a4=a3
goto a1
a2:ap=a4
goto a3
ax:a7=a5
goto ay
}
func Fn31471(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ch,nu,c,aU,nv,X,Q,db,nw,nx,eL,ny,dc,nz,eM,dd int32
var aV,A,aW,Y,Z,eN,eO,eP,eQ,eR,eS,de,df,dg,ci,aX int32
var eT,aY,nA,eU,nB,eV,eW,eX,dh,di,dj,cj,aa,eY,aZ,nC int32
var nD,eZ,nE,e0,e1,e2,e3,e4,f,nF,g,R,a0,e5,nG,ck int32
var e6,e,cl,e7,d,h,a1,nH,u,e8,v,nI,nJ,dk,nK,nL int32
var cm,nM,a2,nN,nO,ab,e9,nP,S,nQ,ac,fa,nR,dl,nS,dm int32
var fb,fc,a3,a4,fd,B,a5,nT,ad,fe,nU,ff,nV,fg,fh,fi int32
var nW,fj,nX,ae,af,ag,fk,a6,a7,fl,fm,a8,fn,fo,cn,fp int32
var fq,a9,co,cp,fr,fs,dn,cq,cr,ft,ba,do,bb,bc,nY,fu int32
var fv,fw,fx,fy,nZ,dp,dq,fz,fA,ah,fB,ai,aj,T,dr,n0 int32
var ds,fC,fD,dt,fE,bd,fF,fG,fH,du,fI,be,fJ,fK,fL,cs int32
var ak,al,am,bf,fM,fN,fO,fP,dv,ct,dw,fQ,i,bg,fR,fS int32
var C,n1,fT,fU,n2,fV,fW,fX,fY,fZ,bh,bi,dx,an,cu,f0 int32
var n3,f1,bj,f2,f3,f4,f5,f6,f7,f8,f9,n4,ga,gb,gc,cv int32
var gd,ge,gf,gg,gh,dy,gi,cw,n5,gj,cx,gk,n6,gl,dz,gm int32
var cy,gn,n7,b,ao,dA,gp,ap,gq,dB,gr,dC,gs,dD,w,gt int32
var U,x,dE,n8,gu,gv,aq,bk,gw,gx,gy,gz,dF,cz,dG,gA int32
var j,bl,gB,gC,D,n9,gD,gE,oa,gF,gG,gH,gI,gJ,bm,bn int32
var dH,ar,cA,gK,ob,gL,bo,gM,gN,gO,gP,gQ,gR,gS,gT,oc int32
var gU,gV,gW,cB,gX,gY,gZ,g0,g1,dI,g2,as,g3,dJ,dK,od int32
var g4,at,bp,g5,g6,g7,g8,dL,cC,dM,g9,k,bq,ha,hb,E int32
var oe,hc,hd,of,he,hf,hg,hh,hi,br,bs,dN,au,cD,hj,og int32
var hk,bt,hl,hm,hn,ho,hp,hq,hr,hs,oh,ht,hu,hv,cE,hw int32
var hx,hy,hz,hA,dO,hB,av,hC,dP,dQ,oi,hD,hE,aw,bu,hF int32
var hG,hH,hI,dR,cF,dS,hJ,l,bv,hK,hL,F,oj,hM,hN,ok int32
var hO,hP,hQ,hR,hS,bw,bx,dT,ax,cG,hT,ol,hU,by,hV,hW int32
var hX,hY,hZ,h0,h1,h2,om,h3,h4,h5,cH,h6,h7,h8,h9,ia int32
var dU,ib,ay,ic,dV,id,on,ie,az,bz,ig,ih,ii,ij,dW,cI int32
var dX,ik,n,bA,il,im,G,oo,in,io,op,ip,iq,ir,is,it int32
var bB,bC,dY,aA,cJ,iu,oq,iv,bD,iw,ix,iy,iz,iA,iB,iC int32
var iD,or,iE,iF,iG,cK,iH,iI,iJ,iK,iL,dZ,iM,bE,os,iN int32
var iO,H,iP,ot,iQ,aB,bF,iR,iS,iT,iU,d0,cL,d1,iV,o int32
var bG,iW,iX,I,ou,iY,iZ,ov,i0,i1,i2,i3,i4,bH,bI,d2 int32
var aC,cM,i5,ow,i6,bJ,i7,i8,i9,ja,jb,jc,jd,je,ox,jf int32
var jg,jh,cN,ji,jj,jk,jl,jm,d3,jn,bK,oy,jo,jp,d4,V int32
var d5,d6,jq,jr,js,jt,d7,d8,d9,cO,ju,W,y,ea,aD,oz int32
var jv,jw,aE,bL,jx,jy,jz,jA,eb,cP,ec,jB,p,bM,jC,jD int32
var J,oA,jE,jF,oB,jG,jH,jI,jJ,jK,bN,bO,ed,aF,cQ,jL int32
var oC,jM,bP,jN,jO,jP,jQ,jR,jS,jT,jU,oD,jV,jW,jX,cR int32
var jY,jZ,j0,j1,j2,ee,j3,aG,j4,ef,eg,oE,j5,aH,bQ,j6 int32
var j7,j8,j9,eh,cS,ei,ka,q,bR,kb,kc,K,oF,kd,ke,oG int32
var kf,kg,kh,ki,kj,bS,bT,ej,aI,cT,kk,oH,kl,bU,km,kn int32
var ko,kp,kq,kr,ks,kt,oI,ku,kv,kw,cU,kx,ky,kz,kA,kB int32
var ek,kC,aJ,kD,el,em,oJ,kE,kF,aK,bV,kG,kH,kI,kJ,en int32
var cV,eo,kK,r,bW,kL,kM,L,oK,kN,kO,oL,kP,kQ,kR,kS int32
var kT,bX,bY,ep,aL,cW,kU,oM,kV,bZ,kW,kX,kY,kZ,k0,k1 int32
var k2,k3,oN,k4,k5,k6,cX,k7,k8,k9,la,lb,eq,lc,aM,ld int32
var er,le,oO,lf,aN,b0,lg,lh,li,lj,es,cY,et,lk,s,b1 int32
var ll,lm,N,oP,ln,lo,oQ,lp,lq,lr,ls,lt,b2,b3,eu,aO int32
var cZ,lu,oR,lv,b4,lw,lx,ly,lz,lA,lB,lC,lD,oS,lE,lF int32
var lG,c0,lH,lI,lJ,lK,lL,ev,lM,b5,oT,lN,lO,O,lP,oU int32
var lQ,aP,b6,lR,lS,lT,lU,ew,c1,ex,lV,t,b7,lW,lX,P int32
var oV,lY,lZ,oW,l2,l3,l4,l5,l6,b8,b9,ey,aQ,c2,l7,oX int32
var l8,ca,l9,ma,mb,mc,md,me,mf,mg,oY,mh,mi,mj,c3,mk int32
var ml,mm,mn,mo,ez,mp,cb,oZ,mq,mr,aR,ms,cc,cd,o0,eA int32
var o1,eB,o2,o3,aS,eC,mt,eD,mu,eE,eF,o4,mv,eG,mw,eH int32
var mx,o5,o6,c4,eI,o7,eJ,ce,my,mz,mA,mB,c5,mC,mD,o8 int32
var mE,mF,mG,aT,cf,o9,pa,z int32
var pb,pc,pd,pe,pf,pg,ph,pi,mH,mI,eK,pj,c6,c7,c8,pk int64
var pl,pm,mJ,c9,mK,mL,pn,mM,po,mN,mO,pp,mP,pq,mQ,mR int64
var mS,mT,pr,ps,mU,pt,pu,cg,mV,mW,mX,mY,mZ,pv,m0,m1 int64
var m2,pw,m3,m4,m5,px,m6,py,m7,m8,pz,m9,pA,na,nb,pB int64
var nc,nd,ne,pC,nf,ng,nh,pD,ni,nj,nk,pE,nl,pF,nm,nn int64
var pG,no,pH,np,nq,pI,nr,da,ns,nt,pJ int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=nN,nZ,n1,n2,n3,n4,n9,oa,ob,oc,oe,of,og,oh,oj,ok
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ol,om,oo,op,oq,or,ou,ov,ow,ox,oA,oB,oC,oD,oF,oG
_,_,_,_,_,_,_,_,_,_,_,_,_,_=oH,oI,oK,oL,oM,oN,oP,oQ,oR,oS,oV,oW,oX,oY
ch=0
nu=m.G0
c=nu-80
m.G0=c
*_i32(a,uint32(c)+76)=ch
aU=6
if l0==ch{z=aU
goto b
}
if l1==0{z=aU
goto b
}
nv= *_i32(a,uint32(l1)+8)
if nv!=8{goto H
}
X= *_i32(a,uint32(l1)+4)
if X==0{z=aU
goto b
}
Q= *_i32(a,uint32(l1))
if Q==0{z=aU
goto b
}
db= *_i32(a,uint32(l0))
if db==0{goto I
}
nw= *_i32(a,uint32(l1)+48)
if uint32(nw-33)<4294967265{z=aU
goto b
}
nx= *_i32(a,uint32(Q)+4)
eL=0
ny= *_i32(a,uint32(Q))
dc=Fn30786(m,db,nx<<4,eL,ny,eL,c+76)
a=m.M
nz=m.ExcPending
if nz!=0{goto B
}
*_i32(a,uint32(c)+8)=dc
eM= *_i32(a,uint32(c)+76)
if eM!=0{cf=eM
goto f
}
pb= *_i64(a,uint32(l1))
*_i64(a,uint32(c)+20)=pb
pc= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(c)+28)=pc
pd= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(c)+36)=pd
pe= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(c)+44)=pe
pf= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(c)+52)=pf
pg= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(c)+60)=pg
ph= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(c)+68)=ph
pi= *_i64(a,uint32(Q))
*_i64(a,uint32(c)+12)=base.I64_rotl(pi,int64(32))
dd=6
aV=c+8
A= *_i32(a,uint32(aV)+4)
aW= *_i32(a,uint32(X)+4)
if A<aW{f=dd
goto a
}
Y= *_i32(a,uint32(aV)+8)
Z= *_i32(a,uint32(X))
if Y<Z{f=dd
goto a
}
eN=int32(*_u8(a,uint32(X)+18))
if eN==0{f=dd
goto a
}
eO=2
eP=base.I32_div_s(Y-Z,eO)
eQ=base.I32_div_s(A-aW,eO)
eR= *_i32(a,uint32(X)+12)
eS= *_i32(a,uint32(aV))
switch eN-1{case 0:goto J
case 1:goto K
default:f=7
}
a: *_i32(a,uint32(c)+76)=f
if f!=0{cf=f
goto f
}
nF=m.G0
g=nF-16
m.G0=g
R=c+8
a0= *_i32(a,uint32(R))
if a0!=0{goto L
}
cy=6
M:m.G0=g+16
*_i32(a,uint32(c)+76)=cy
if cy!=0{cf=cy
goto f
}
gn=0
n7=m.G0
b=n7-16
m.G0=b
ao=c+8
dA= *_i32(a,uint32(ao))
if dA==gn{goto N
}
gp= *_i32(a,uint32(ao)+8)
if gp<2{aR=gn
goto i
}
ap= *_i32(a,uint32(ao)+4)
gq=1
dB=ap<<4
gr=2
dC=ap<<5+dA-32
gs=gq
dD=dA
O:if base.B2i32(ap<3)==0{goto P
}
Q:if base.B2i32(ap<gr)==0{goto R
}
S:jp=gs+1
if jp!=gp{dC=dC+dB
gs=jp
dD=dD+dB
goto O
}
d4= *_i32(a,uint32(ao)+8)
if d4<2{goto T
}
V= *_i32(a,uint32(ao)+4)
d5=2
d6=4
jq=0-V<<(uint(d6)%32)
jr=d4-d5
js=V*(d4<<(uint(d6)%32)-16)
jt= *_i32(a,uint32(ao))
d7=jr
d8=jt
d9=js+jt-32
U:if base.B2i32(V<3)==0{goto V
}
W:if base.B2i32(V<d5)==0{goto X
}
Y:mr=0
if mr<d7{d7=d7-1
d8=d8+jq
d9=jq+d9
goto U
}
aR=mr
i:m.G0=b+16
*_i32(a,uint32(c)+76)=aR
if aR!=0{cf=aR
goto f
}
ms=6
cc= *_i32(a,uint32(Q)+4)
cd=c+8
o0= *_i32(a,uint32(cd)+4)
if cc!=o0{aT=ms
goto g
}
eA= *_i32(a,uint32(Q))
o1= *_i32(a,uint32(cd)+8)
if eA!=o1{aT=ms
goto g
}
eB=0
if eA<=eB{aT=eB
goto g
}
if cc<=0{aT=eB
goto g
}
o2= *_i32(a,uint32(Q)+12)
o3= *_i32(a,uint32(cd)+60)
aS=o3<<16
eC=12
mt=0
eD=o2
Z:mu=cc
eE=eC
eF=eD
aa:o4= *_i32(a,uint32(cd))
mv=o4+eE
eG= *_i32(a,uint32(mv-12))
if eG<aS{goto ab
}
mw=aS
ac:if eG<0{goto ad
}
eH=mw
ae:mx=0
o5=int32(*_u8(a,uint32(cd)+64))
o6=int32(*_u8(a,uint32(mv)))
if base.B2i32(o5==mx)^base.B2i32(uint32(o6)<127)!=0{goto af
}
c4=mx-eH
ag:eI=0
nr=base.I64_extend_i32_s(aS)
o7=base.B2i32(aS<eI)
if aS<eI{goto ah
}
da=nr
ai:if da==0{goto aj
}
ns=base.I64_extend_i32_s(c4)
if c4<0{goto ak
}
nt=ns
al:pJ=base.I64_div_u_s(nt<<16+int64(uint64(da)>>1),da)
eJ=base.I32_wrap_i64(pJ)
am:if base.B2i32(c4<0)^o7!=0{goto an
}
ce=eJ
ao:my=ce>>31
mz=ce^my-my
mA=int32(uint32(mz)>>9)
if 65535<uint32(mz){goto ap
}
mB=mA
aq:if 0<ce{goto ar
}
c5=mA
as:if 128<=uint32(c5){goto at
}
mC=c5
au:if ce<0{goto av
}
mD=c5
aw:o8=mD^128
*_u8(a,uint32(eF))=uint8(o8)
mE=1
mF=mu-mE
if mF!=0{mu=mF
eE=eE+16
eF=eF+mE
goto aa
}
mG=mt+1
if mG!=eA{eC=eC+cc<<4
mt=mG
eD=cc+eD
goto Z
}
aT=0
g: *_i32(a,uint32(c)+76)=aT
cf=aT
f:if dc==0{z=cf
goto b
}
Fn30730(m,db,dc)
a=m.M
o9=m.ExcPending
if o9!=0{goto B
}
pa= *_i32(a,uint32(c)+76)
z=pa
b:m.G0=c+80
return z
H:z=97
goto b
I:z=32
goto b
B:return 0
J:dh=0
if Y<=dh{f=dh
goto a
}
if A<=0{f=dh
goto a
}
di=eS
dj=ch
ax:cj=dj-eP
aa=0-eQ
eY=A
aZ=di
ay:mI=0
*_i64(a,uint32(aZ)+8)=mI
*_i64(a,uint32(aZ))=mI
if base.B2i32(0<=cj)&base.B2i32(cj<Z)&(base.B2i32(aa<aW)&base.B2i32(0<=aa))!=0{goto az
}
aA:e2=1
e3=eY-e2
if e3!=0{aa=aa+e2
eY=e3
aZ=aZ+16
goto ay
}
e4=dj+1
if e4!=Y{di=di+A<<4
dj=e4
goto ax
}
f=0
goto a
K:de=0
if Y<=de{f=de
goto a
}
if A<=0{f=de
goto a
}
df=eS
dg=ch
aB:ci=dg-eP
aX=df
eT=A
aY=0-eQ
aC:mH=0
*_i64(a,uint32(aX)+8)=mH
*_i64(a,uint32(aX))=mH
if base.B2i32(0<=ci)&base.B2i32(ci<Z)&(base.B2i32(aY<aW)&base.B2i32(0<=aY))!=0{goto aD
}
aE:eV=1
eW=eT-eV
if eW!=0{aX=aX+16
eT=eW
aY=aY+eV
goto aC
}
eX=dg+1
if eX!=Y{df=df+A<<4
dg=eX
goto aB
}
f=0
goto a
aD:nA=int32(*_u8(a,uint32(aV)+65))
if nA!=0{goto aF
}
eU=ci
aG:nB=int32(*_u8(a,uint32(eR+(aY+eU*aW))))
*_u8(a,uint32(aX+12))=uint8(nB)
goto aE
aF:eU=Z+(ci^ -1)
goto aG
az:nC= *_i32(a,uint32(X)+8)
nD=int32(*_u8(a,uint32(aV)+65))
if nD!=0{goto aH
}
eZ=cj
aI:nE=int32(*_u8(a,uint32(eR+nC*eZ+int32(uint32(aa)>>3))))
e0=7
if int32(uint32(nE<<(uint(aa&e0)%32)&128)>>(uint(e0)%32))!=0{goto aJ
}
e1=0
aK: *_u8(a,uint32(aZ+12))=uint8(e1)
goto aA
aH:eZ=Z+(cj^ -1)
goto aI
aJ:e1= -1
goto aK
L:e5= *_i32(a,uint32(R)+8)
if 0<e5{goto aL
}
aM:cy=0
goto M
aL:nG= *_i32(a,uint32(R)+4)
ck=nG
e6=e5
e=0
aN:if ck<=0{goto aO
}
cl=e+1
e7=0
d=ck
h=e7
aP:a1=(h+d*e)<<4
nH= *_i32(a,uint32(R))
u=a1+nH
e8=int32(*_u8(a,uint32(u)+12))
if e8==0{goto C
}
v= *_i32(a,uint32(R)+8)
if e8!=255{goto c
}
nI=base.B2i32(v<e)
if base.B2i32(e==e7)|nI!=0{goto aQ
}
nJ=int32(*_u8(a,uint32(u-d<<4)+12))
if nJ==0{goto c
}
dk=1
aR:nK=base.B2i32(v<=cl)
if nK==0{goto aS
}
cm=dk
aT:if h==0{a2=cm
goto D
}
if v<=e{a2=cm
goto D
}
nM=int32(*_u8(a,uint32(u-4)))
if nM==0{goto j
}
a2=cm+1
D:nN=base.B2i32(d<=h+1)
if d<=h+1{ab=a2
goto E
}
if v<=e{ab=a2
goto E
}
nO=int32(*_u8(a,uint32(u)+28))
if nO==0{goto c
}
ab=a2+1
E:if v<e{S=ab
goto k
}
if e==0{S=ab
goto k
}
if h==0{S=ab
goto k
}
e9=4
nP=int32(*_u8(a,uint32(u-d<<(uint(e9)%32)-e9)))
if nP==0{goto j
}
S=ab+1
k:if v<e{ac=S
goto l
}
if e==0{ac=S
goto l
}
if d<=h+1{ac=S
goto l
}
nQ=int32(*_u8(a,uint32(u-d<<4)+28))
if nQ==0{goto c
}
ac=S+1
l:if h==0{dl=ac
goto F
}
if v<=cl{dl=ac
goto F
}
fa=4
nR=int32(*_u8(a,uint32(u+d<<(uint(fa)%32)-fa)))
if nR==0{goto j
}
dl=ac+1
F:if d<=h+1{goto c
}
if v<=cl{goto c
}
nS=int32(*_u8(a,uint32(u+d<<4)+28))
if nS==0{goto c
}
if dl==7{goto C
}
c:dm=a0+a1
fb=dm+4
if h!=0{a3=dm
a4=fb
goto G
}
ak=fb
al=dm
cg=0
h: *_i64(a,uint32(al)+4)=cg
if ak==0{goto aU
}
mV= *_i64(a,uint32(ak))
mW=int64(uint64(mV)>>32)
am=base.I32_wrap_i64(mW)
bf=base.I32_wrap_i64(mV)
if bf==0{goto aV
}
fN=bf>>31
fO=bf^fN-fN
if mW!=0{goto aW
}
gi=fO
aX:cw=gi
m: *_i32(a,uint32(al))=cw
n5= *_i32(a,uint32(R)+4)
cx=n5
aY:gk=h+1
if gk<cx{d=cx
h=gk
goto aP
}
n6= *_i32(a,uint32(R)+8)
gl=cx
dz=n6
gm=cl
aZ:if gm<dz{ck=gl
e6=dz
e=e+1
goto aN
}
goto aM
aO:gl=ck
dz=e6
gm=e+1
goto aZ
C:gj=a0+a1
*_i32(a,uint32(gj)+8)=13107200
*_i64(a,uint32(gj))=56294995368345600
cx=d
goto aY
G:eK=0
if e==0{ak=a4
al=a3
cg=eK
goto h
}
fd=d-1
if fd<=h{ak=a4
al=a3
cg=eK
goto h
}
if v-1<=e{ak=a4
al=a3
cg=eK
goto h
}
B=a0+a1
a5=4
nT=int32(*_u8(a,uint32(B+(1-d)<<(uint(a5)%32))+12))
ad=8
fe=nT<<(uint(ad)%32)
nU=int32(*_u8(a,uint32(B+(d^-1)<<(uint(a5)%32))+12))
ff=nU<<(uint(ad)%32)
nV=int32(*_u8(a,uint32(B+fd<<(uint(a5)%32))+12))
fg=nV<<(uint(ad)%32)
pj=int64(*_u8(a,uint32(B-a5)))
c6=23726336
c7=32768
c8=16
pk=int64(*_u8(a,uint32(B)+28))
fh=d<<(uint(a5)%32)
fi=B+fh
nW=int32(*_u8(a,uint32(fi+28)))
fj=nW<<(uint(ad)%32)
*_i32(a,uint32(g)+8)=fe-ff-(fg+base.I32_wrap_i64(int64(uint64(pj*c6+c7)>>(uint(c8)%64))))+base.I32_wrap_i64(int64(uint64(pk*c6+c7)>>(uint(c8)%64)))+fj
pl=int64(*_u8(a,uint32(fi)+12))
pm=int64(*_u8(a,uint32(B-fh)+12))
*_i32(a,uint32(g)+12)=base.I32_wrap_i64(int64(uint64(pl*c6+c7)>>(uint(c8)%64)))+(fg-(ff+(fe+base.I32_wrap_i64(int64(uint64(pm*c6+c7)>>(uint(c8)%64)))))+fj)
nX=int32(*_u8(a,uint32(B)+12))
ae=nX<<(uint(ad)%32)
af=g+ad
ag= *_i32(a,uint32(af)+4)
fk=ag>>31
a6=ag^fk-fk
a7= *_i32(a,uint32(af))
if a7==0{goto a0
}
fm=a7>>31
a8=a7^fm-fm
if ag==0{goto a1
}
fo=1
if uint32(a6)<uint32(a8){goto a2
}
cn=a6+int32(uint32(a8)>>(uint(fo)%32))
a3:fp=base.I32_clz(cn)
if uint32(cn)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(fp)%32))){goto a4
}
fq= -16
a5:a9=fq+fp
if 0<a9{goto a6
}
dn=0-a9
cq=int32(uint32(a8)>>(uint(dn)%32))
cr=int32(uint32(a6)>>(uint(dn)%32))
ft=int32(uint32(cn)>>(uint(dn)%32))
a7:ba=65536-ft
a8:do=16
bb=ba*cq>>(uint(do)%32)+cq
bc=ba*cr>>(uint(do)%32)+cr
nY=base.I32_div_s(bb*bb+bc*bc,int32(-512))
fu=(ba>>8+256)*nY
if 65535<fu{ba=int32(uint32(fu)>>(uint(do)%32))+ba
goto a8
}
fv=0
if ag<fv{goto a9
}
fw=bc
ba: *_i32(a,uint32(af)+4)=fw
fx=0
if a7<fx{goto bb
}
fy=bb
bc: *_i32(a,uint32(af))=fy
nZ=base.I32_div_s(cq*bb+cr*bc,int32(65536))
if!(0<a9){}
n:dp= *_i32(a,uint32(g)+8)
if dp!=0{goto bd
}
be:cs=32768-ae
o:mP=base.I64_extend_i32_s(cs)
pq=int64(*_i32(a,uint32(g)+8))
mQ=mP*pq
mR=63
mS=32768
mT=16
pr=int64(uint64(mQ+mQ>>(uint(mR)%64)+mS)>>(uint(mT)%64))
*_u32(a,uint32(g)+8)=uint32(pr)
ps=int64(*_i32(a,uint32(g)+12))
mU=ps*mP
pt=int64(uint64(mU+mU>>(uint(mR)%64)+mS)>>(uint(mT)%64))
*_u32(a,uint32(g)+12)=uint32(pt)
pu= *_i64(a,uint32(g)+8)
ak=a4
al=a3
cg=pu
goto h
j:fc=a0+a1
a3=fc
a4=fc+4
goto G
aQ:dk=0
goto aR
aS:nL=int32(*_u8(a,uint32(u+d<<4)+12))
if nL==0{goto c
}
cm=dk+1
goto aT
a0:if ag==0{goto n
}
if ag<0{goto bf
}
fl=65536
bg: *_i32(a,uint32(af)+4)=fl
goto n
bf:fl= -65536
goto bg
a1:if a7<0{goto bh
}
fn=65536
bi: *_i32(a,uint32(af))=fn
goto n
bh:fn= -65536
goto bi
a2:cn=int32(uint32(a6)>>(uint(fo)%32))+a8
goto a3
a4:fq= -15
goto a5
a6:co=a8<<(uint(a9)%32)
cp=a6<<(uint(a9)%32)
fr=1
if uint32(cp)<uint32(co){goto bj
}
fs=int32(int64(int32(uint32(co)>>(uint(fr)%32)))+int64(cp))
bk:cq=co
cr=cp
ft=fs
goto a7
bj:fs=int32(int64(co)+int64(int32(uint32(cp)>>(uint(fr)%32))))
goto bk
a9:fw=fv-bc
goto ba
bb:fy=fx-bb
goto bc
bl:fz=31
fA=dp>>(uint(fz)%32)
ah=dp^fA-fA
fB=dq>>(uint(fz)%32)
ai=dq^fB-fB
if uint32(ah)<uint32(ai){goto bm
}
aj=ai
bn:if uint32(ai)<uint32(ah){goto bo
}
T=ai
bp:dr=0
mJ=base.I64_extend_i32_s(T)
n0=base.B2i32(T<dr)
if T<dr{goto bq
}
c9=mJ
br:if c9==0{goto bs
}
mK=base.I64_extend_i32_s(aj)
if aj<0{goto bt
}
mL=mK
bu:pn=base.I64_div_u_s(mL<<16+int64(uint64(c9)>>1),c9)
ds=base.I32_wrap_i64(pn)
bv:if base.B2i32(aj<0)^n0!=0{goto bw
}
fC=ds
bx:fD=base.I32_div_s(fC,int32(2))
if ae<fD{goto by
}
if uint32(ae)<uint32(65536-fD){goto bz
}
mO=32768
du=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(T)*int64(uint64(base.I64_extend_i32_u(aj)*base.I64_extend_i32_u(65536-ae)+mO)>>16)+mO)>>15))& -2
if du==0{goto bA
}
fI=1
be=fI<<(uint(int32(uint32(48-base.I32_clz(du))>>(uint(fI)%32)))%32)
bB:pp=base.I64_div_u_s(base.I64_extend_i32_u(du)<<16-1,base.I64_extend_i32_u(be))
fJ=1
fK=int32(uint32(be+base.I32_wrap_i64(pp)+fJ)>>(uint(fJ)%32))
if be!=fK{be=fK
goto bB
}
fL=be
bC:cs=fL-int32(uint32(ai+ah)>>1)
goto o
bd:dq= *_i32(a,uint32(g)+12)
if dq!=0{goto bl
}
goto be
bm:aj=ah
goto bn
bo:T=ah
goto bp
bq:c9=0-mJ
goto br
bs:ds=2147483647
goto bv
bt:mL=0-mK
goto bu
bw:fC=dr-ds
goto bx
by:mM=32768
dt=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(T)*int64(uint64(base.I64_extend_i32_u(aj)*base.I64_extend_i32_u(ae)+mM)>>16)+mM)>>15))& -2
if dt==0{goto bD
}
fE=1
bd=fE<<(uint(int32(uint32(48-base.I32_clz(dt))>>(uint(fE)%32)))%32)
bE:po=base.I64_div_u_s(base.I64_extend_i32_u(dt)<<16-1,base.I64_extend_i32_u(bd))
fF=1
fG=int32(uint32(bd+base.I32_wrap_i64(po)+fF)>>(uint(fF)%32))
if bd!=fG{bd=fG
goto bE
}
fH=bd
bF:cs=int32(uint32(ai+ah)>>1)-fH
goto o
bD:fH=0
goto bF
bz:mN=base.I64_extend_i32_s(32768-ae)*base.I64_extend_i32_u(T)
cs=base.I32_wrap_i64(int64(uint64(mN+mN>>63+32768)>>16))
goto o
bA:fL=0
goto bC
aU:cw=0
goto m
aV:fM=am>>31
cw=am^fM-fM
goto m
aW:fP=am>>31
dv=am^fP-fP|fO
ct=base.I32_clz(dv)
dw=ct-2
if uint32(dv)<=1073741823{goto bG
}
fQ=2-ct
i=am>>(uint(fQ)%32)
bg=bf>>(uint(fQ)%32)
bH:fR=0
fS=fR-i
C=fR-bg
if bg<i{goto bI
}
n2=base.B2i32(i<C)
if i<C{goto bJ
}
fV=i
bK:if i<C{goto bL
}
fW=bg
bM:fX=fV
fY=fW
bN:fZ=1
bh=fZ
bi=fZ
dx=fY
an=fX
bO:cu=0
f0=(bh+dx)>>(uint(bi)%32)
n3=base.B2i32(cu<an)
if cu<an{goto bP
}
f1=f0
bQ:bj=an+f1
f2=0
f3=(bh+an)>>(uint(bi)%32)
if cu<an{goto bR
}
f4=f2-f3
bS:f5=dx+f4
f6=1
f7=bh<<(uint(f6)%32)
f8=bi+f6
f9=(f5+f7)>>(uint(f8)%32)
n4=base.B2i32(0<bj)
if 0<bj{goto bT
}
ga=f9
bU:gb=(bj+f7)>>(uint(f8)%32)
if 0<bj{goto bV
}
gc=0-gb
bW:cv=f5+gc
gd=2
ge=bi+gd
if ge!=23{bh=bh<<(uint(gd)%32)
bi=ge
dx=cv
an=bj+ga
goto bO
}
gf=0
gg=cv>>31
gh=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cv^gg-gg)*3688454934+1073741824)>>32))
if cv<gf{goto bX
}
dy=gh
bY:if uint32(dv)<=536870911{goto bZ
}
gi=dy<<(uint(2-ct)%32)
goto aX
bG:i=am<<(uint(dw)%32)
bg=bf<<(uint(dw)%32)
goto bH
bI:n1=base.B2i32(C<i)
if C<i{goto b0
}
fT=fS
b1:if C<i{goto b2
}
fU=C
b3:fX=fT
fY=fU
goto bN
b0:fT=C
goto b1
b2:fU=i
goto b3
bJ:fV=bg
goto bK
bL:fW=fS
goto bM
bP:f1=cu-f0
goto bQ
bR:f4=f3
goto bS
bT:ga=f2-f9
goto bU
bV:gc=gb
goto bW
bX:dy=gf-gh
goto bY
bZ:cw=int32(int64(dy)+int64(int32(1)<<(uint(ct-3)%32)))>>(uint(dw)%32)
goto m
N:aR=6
goto i
P:w=dD
gt=ap-gr
b4:U=w+dB
x=U+16
dE= *_i32(a,uint32(x))
if dE<=32768{goto d
}
n8= *_i32(a,uint32(w))
if n8-65536<dE{goto b5
}
dK=dE
b6:od= *_i32(a,uint32(w+16))
if od-65536<dK{goto b7
}
dQ=dK
b8:oi= *_i32(a,uint32(w+32))
if oi-65536<dQ{goto b9
}
id=dQ
ca:on= *_i32(a,uint32(U))
if id<=on-65536{goto d
}
m6= *_i64(a,uint32(U+4))
py=int64(uint64(m6)>>32)
*_u32(a,uint32(b)+12)=uint32(py)
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(m6)-65536
ie=b+8
if ie==0{goto cb
}
m7= *_i64(a,uint32(ie))
m8=int64(uint64(m7)>>32)
az=base.I32_wrap_i64(m8)
bz=base.I32_wrap_i64(m7)
if bz==0{goto cc
}
ih=bz>>31
ii=bz^ih-ih
if m8!=0{goto cd
}
iM=ii
ce:bE=iM
p:os= *_i32(a,uint32(x))
if os<=bE{goto d
}
*_i32(a,uint32(x))=bE
pz= *_i64(a,uint32(b)+8)
*_i64(a,uint32(U+20))=pz
d:iN=gt-1
if iN!=0{w=w+16
gt=iN
goto b4
}
goto Q
b5:mX= *_i64(a,uint32(w+4))
gu=65536
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(mX)-gu
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(mX)>>32))-gu
gv=b+8
if gv==0{goto cf
}
mY= *_i64(a,uint32(gv))
mZ=int64(uint64(mY)>>32)
aq=base.I32_wrap_i64(mZ)
bk=base.I32_wrap_i64(mY)
if bk==0{goto cg
}
gx=bk>>31
gy=bk^gx-gx
if mZ!=0{goto ch
}
g2=gy
ci:as=g2
q:g3= *_i32(a,uint32(x))
if as<g3{goto cj
}
dJ=g3
ck:if dJ<32769{goto d
}
dK=dJ
goto b6
cf:as=0
goto q
cg:gw=aq>>31
as=aq^gw-gw
goto q
ch:gz=aq>>31
dF=aq^gz-gz|gy
cz=base.I32_clz(dF)
dG=cz-2
if uint32(dF)<=1073741823{goto cl
}
gA=2-cz
j=aq>>(uint(gA)%32)
bl=bk>>(uint(gA)%32)
cm:gB=0
gC=gB-j
D=gB-bl
if bl<j{goto cn
}
oa=base.B2i32(j<D)
if j<D{goto co
}
gF=j
cp:if j<D{goto cq
}
gG=bl
cr:gH=gF
gI=gG
cs:gJ=1
bm=gJ
bn=gJ
dH=gI
ar=gH
ct:cA=0
gK=(bm+dH)>>(uint(bn)%32)
ob=base.B2i32(cA<ar)
if cA<ar{goto cu
}
gL=gK
cv:bo=ar+gL
gM=0
gN=(bm+ar)>>(uint(bn)%32)
if cA<ar{goto cw
}
gO=gM-gN
cx:gP=dH+gO
gQ=1
gR=bm<<(uint(gQ)%32)
gS=bn+gQ
gT=(gP+gR)>>(uint(gS)%32)
oc=base.B2i32(0<bo)
if 0<bo{goto cy
}
gU=gT
cz:gV=(bo+gR)>>(uint(gS)%32)
if 0<bo{goto cA
}
gW=0-gV
cB:cB=gP+gW
gX=2
gY=bn+gX
if gY!=23{bm=bm<<(uint(gX)%32)
bn=gY
dH=cB
ar=bo+gU
goto ct
}
gZ=0
g0=cB>>31
g1=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cB^g0-g0)*3688454934+1073741824)>>32))
if cB<gZ{goto cC
}
dI=g1
cD:if uint32(dF)<=536870911{goto cE
}
g2=dI<<(uint(2-cz)%32)
goto ci
cl:j=aq<<(uint(dG)%32)
bl=bk<<(uint(dG)%32)
goto cm
cn:n9=base.B2i32(D<j)
if D<j{goto cF
}
gD=gC
cG:if D<j{goto cH
}
gE=D
cI:gH=gD
gI=gE
goto cs
cF:gD=D
goto cG
cH:gE=j
goto cI
co:gF=bl
goto cp
cq:gG=gC
goto cr
cu:gL=cA-gK
goto cv
cw:gO=gN
goto cx
cy:gU=gM-gT
goto cz
cA:gW=gV
goto cB
cC:dI=gZ-g1
goto cD
cE:as=int32(int64(dI)+int64(int32(1)<<(uint(cz-3)%32)))>>(uint(dG)%32)
goto q
cj: *_i32(a,uint32(x))=as
pv= *_i64(a,uint32(b)+8)
*_i64(a,uint32(U+20))=pv
dJ=as
goto ck
b7:m0= *_i64(a,uint32(w+20))
*_u32(a,uint32(b)+8)=uint32(m0)
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(m0)>>32))-65536
g4=b+8
if g4==0{goto cJ
}
m1= *_i64(a,uint32(g4))
m2=int64(uint64(m1)>>32)
at=base.I32_wrap_i64(m2)
bp=base.I32_wrap_i64(m1)
if bp==0{goto cK
}
g6=bp>>31
g7=bp^g6-g6
if m2!=0{goto cL
}
hB=g7
cM:av=hB
r:hC= *_i32(a,uint32(x))
if av<hC{goto cN
}
dP=hC
cO:if dP<32769{goto d
}
dQ=dP
goto b8
cJ:av=0
goto r
cK:g5=at>>31
av=at^g5-g5
goto r
cL:g8=at>>31
dL=at^g8-g8|g7
cC=base.I32_clz(dL)
dM=cC-2
if uint32(dL)<=1073741823{goto cP
}
g9=2-cC
k=at>>(uint(g9)%32)
bq=bp>>(uint(g9)%32)
cQ:ha=0
hb=ha-k
E=ha-bq
if bq<k{goto cR
}
of=base.B2i32(k<E)
if k<E{goto cS
}
he=k
cT:if k<E{goto cU
}
hf=bq
cV:hg=he
hh=hf
cW:hi=1
br=hi
bs=hi
dN=hh
au=hg
cX:cD=0
hj=(br+dN)>>(uint(bs)%32)
og=base.B2i32(cD<au)
if cD<au{goto cY
}
hk=hj
cZ:bt=au+hk
hl=0
hm=(br+au)>>(uint(bs)%32)
if cD<au{goto c0
}
hn=hl-hm
c1:ho=dN+hn
hp=1
hq=br<<(uint(hp)%32)
hr=bs+hp
hs=(ho+hq)>>(uint(hr)%32)
oh=base.B2i32(0<bt)
if 0<bt{goto c2
}
ht=hs
c3:hu=(bt+hq)>>(uint(hr)%32)
if 0<bt{goto c4
}
hv=0-hu
c5:cE=ho+hv
hw=2
hx=bs+hw
if hx!=23{br=br<<(uint(hw)%32)
bs=hx
dN=cE
au=bt+ht
goto cX
}
hy=0
hz=cE>>31
hA=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cE^hz-hz)*3688454934+1073741824)>>32))
if cE<hy{goto c6
}
dO=hA
c7:if uint32(dL)<=536870911{goto c8
}
hB=dO<<(uint(2-cC)%32)
goto cM
cP:k=at<<(uint(dM)%32)
bq=bp<<(uint(dM)%32)
goto cQ
cR:oe=base.B2i32(E<k)
if E<k{goto c9
}
hc=hb
da:if E<k{goto db
}
hd=E
dc:hg=hc
hh=hd
goto cW
c9:hc=E
goto da
db:hd=k
goto dc
cS:he=bq
goto cT
cU:hf=hb
goto cV
cY:hk=cD-hj
goto cZ
c0:hn=hm
goto c1
c2:ht=hl-hs
goto c3
c4:hv=hu
goto c5
c6:dO=hy-hA
goto c7
c8:av=int32(int64(dO)+int64(int32(1)<<(uint(cC-3)%32)))>>(uint(dM)%32)
goto r
cN: *_i32(a,uint32(x))=av
pw= *_i64(a,uint32(b)+8)
*_i64(a,uint32(U+20))=pw
dP=av
goto cO
b9:m3= *_i64(a,uint32(w+36))
hD=65536
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(m3)+hD
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(m3)>>32))-hD
hE=b+8
if hE==0{goto dd
}
m4= *_i64(a,uint32(hE))
m5=int64(uint64(m4)>>32)
aw=base.I32_wrap_i64(m5)
bu=base.I32_wrap_i64(m4)
if bu==0{goto de
}
hG=bu>>31
hH=bu^hG-hG
if m5!=0{goto df
}
ib=hH
dg:ay=ib
s:ic= *_i32(a,uint32(x))
if ay<ic{goto dh
}
dV=ic
di:if dV<32769{goto d
}
id=dV
goto ca
dd:ay=0
goto s
de:hF=aw>>31
ay=aw^hF-hF
goto s
df:hI=aw>>31
dR=aw^hI-hI|hH
cF=base.I32_clz(dR)
dS=cF-2
if uint32(dR)<=1073741823{goto dj
}
hJ=2-cF
l=aw>>(uint(hJ)%32)
bv=bu>>(uint(hJ)%32)
dk:hK=0
hL=hK-l
F=hK-bv
if bv<l{goto dl
}
ok=base.B2i32(l<F)
if l<F{goto dm
}
hO=l
dn:if l<F{goto do
}
hP=bv
dp:hQ=hO
hR=hP
dq:hS=1
bw=hS
bx=hS
dT=hR
ax=hQ
dr:cG=0
hT=(bw+dT)>>(uint(bx)%32)
ol=base.B2i32(cG<ax)
if cG<ax{goto ds
}
hU=hT
dt:by=ax+hU
hV=0
hW=(bw+ax)>>(uint(bx)%32)
if cG<ax{goto du
}
hX=hV-hW
dv:hY=dT+hX
hZ=1
h0=bw<<(uint(hZ)%32)
h1=bx+hZ
h2=(hY+h0)>>(uint(h1)%32)
om=base.B2i32(0<by)
if 0<by{goto dw
}
h3=h2
dx:h4=(by+h0)>>(uint(h1)%32)
if 0<by{goto dy
}
h5=0-h4
dz:cH=hY+h5
h6=2
h7=bx+h6
if h7!=23{bw=bw<<(uint(h6)%32)
bx=h7
dT=cH
ax=by+h3
goto dr
}
h8=0
h9=cH>>31
ia=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cH^h9-h9)*3688454934+1073741824)>>32))
if cH<h8{goto dA
}
dU=ia
dB:if uint32(dR)<=536870911{goto dC
}
ib=dU<<(uint(2-cF)%32)
goto dg
dj:l=aw<<(uint(dS)%32)
bv=bu<<(uint(dS)%32)
goto dk
dl:oj=base.B2i32(F<l)
if F<l{goto dD
}
hM=hL
dE:if F<l{goto dF
}
hN=F
dG:hQ=hM
hR=hN
goto dq
dD:hM=F
goto dE
dF:hN=l
goto dG
dm:hO=bv
goto dn
do:hP=hL
goto dp
ds:hU=cG-hT
goto dt
du:hX=hW
goto dv
dw:h3=hV-h2
goto dx
dy:h5=h4
goto dz
dA:dU=h8-ia
goto dB
dC:ay=int32(int64(dU)+int64(int32(1)<<(uint(cF-3)%32)))>>(uint(dS)%32)
goto s
dh: *_i32(a,uint32(x))=ay
px= *_i64(a,uint32(b)+8)
*_i64(a,uint32(U+20))=px
dV=ay
goto di
cb:bE=0
goto p
cc:ig=az>>31
bE=az^ig-ig
goto p
cd:ij=az>>31
dW=az^ij-ij|ii
cI=base.I32_clz(dW)
dX=cI-2
if uint32(dW)<=1073741823{goto dH
}
ik=2-cI
n=az>>(uint(ik)%32)
bA=bz>>(uint(ik)%32)
dI:il=0
im=il-n
G=il-bA
if bA<n{goto dJ
}
op=base.B2i32(n<G)
if n<G{goto dK
}
ip=n
dL:if n<G{goto dM
}
iq=bA
dN:ir=ip
is=iq
dO:it=1
bB=it
bC=it
dY=is
aA=ir
dP:cJ=0
iu=(bB+dY)>>(uint(bC)%32)
oq=base.B2i32(cJ<aA)
if cJ<aA{goto dQ
}
iv=iu
dR:bD=aA+iv
iw=0
ix=(bB+aA)>>(uint(bC)%32)
if cJ<aA{goto dS
}
iy=iw-ix
dT:iz=dY+iy
iA=1
iB=bB<<(uint(iA)%32)
iC=bC+iA
iD=(iz+iB)>>(uint(iC)%32)
or=base.B2i32(0<bD)
if 0<bD{goto dU
}
iE=iD
dV:iF=(bD+iB)>>(uint(iC)%32)
if 0<bD{goto dW
}
iG=0-iF
dX:cK=iz+iG
iH=2
iI=bC+iH
if iI!=23{bB=bB<<(uint(iH)%32)
bC=iI
dY=cK
aA=bD+iE
goto dP
}
iJ=0
iK=cK>>31
iL=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cK^iK-iK)*3688454934+1073741824)>>32))
if cK<iJ{goto dY
}
dZ=iL
dZ:if uint32(dW)<=536870911{goto d0
}
iM=dZ<<(uint(2-cI)%32)
goto ce
dH:n=az<<(uint(dX)%32)
bA=bz<<(uint(dX)%32)
goto dI
dJ:oo=base.B2i32(G<n)
if G<n{goto d1
}
in=im
d2:if G<n{goto d3
}
io=G
d4:ir=in
is=io
goto dO
d1:in=G
goto d2
d3:io=n
goto d4
dK:ip=bA
goto dL
dM:iq=im
goto dN
dQ:iv=cJ-iu
goto dR
dS:iy=ix
goto dT
dU:iE=iw-iD
goto dV
dW:iG=iF
goto dX
dY:dZ=iJ-iL
goto dZ
d0:bE=int32(int64(dZ)+int64(int32(1)<<(uint(cI-3)%32)))>>(uint(dX)%32)
goto p
R:iO=ap-gq
H=dC
d5:iP= *_i32(a,uint32(H))
if iP<32769{goto t
}
ot= *_i32(a,uint32(H+16))
if iP<=ot-65536{goto t
}
m9= *_i64(a,uint32(H+20))
pA=int64(uint64(m9)>>32)
*_u32(a,uint32(b)+12)=uint32(pA)
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(m9)+65536
iQ=b+8
if iQ==0{goto d6
}
na= *_i64(a,uint32(iQ))
nb=int64(uint64(na)>>32)
aB=base.I32_wrap_i64(nb)
bF=base.I32_wrap_i64(na)
if bF==0{goto d7
}
iS=bF>>31
iT=bF^iS-iS
if nb!=0{goto d8
}
jn=iT
d9:bK=jn
u:oy= *_i32(a,uint32(H))
if oy<=bK{goto t
}
*_i32(a,uint32(H))=bK
pB= *_i64(a,uint32(b)+8)
*_i64(a,uint32(H+4))=pB
t:jo=iO-1
if 0<jo{iO=jo
H=H-16
goto d5
}
goto S
d6:bK=0
goto u
d7:iR=aB>>31
bK=aB^iR-iR
goto u
d8:iU=aB>>31
d0=aB^iU-iU|iT
cL=base.I32_clz(d0)
d1=cL-2
if uint32(d0)<=1073741823{goto ea
}
iV=2-cL
o=aB>>(uint(iV)%32)
bG=bF>>(uint(iV)%32)
eb:iW=0
iX=iW-o
I=iW-bG
if bG<o{goto ec
}
ov=base.B2i32(o<I)
if o<I{goto ed
}
i0=o
ee:if o<I{goto ef
}
i1=bG
eg:i2=i0
i3=i1
eh:i4=1
bH=i4
bI=i4
d2=i3
aC=i2
ei:cM=0
i5=(bH+d2)>>(uint(bI)%32)
ow=base.B2i32(cM<aC)
if cM<aC{goto ej
}
i6=i5
ek:bJ=aC+i6
i7=0
i8=(bH+aC)>>(uint(bI)%32)
if cM<aC{goto el
}
i9=i7-i8
em:ja=d2+i9
jb=1
jc=bH<<(uint(jb)%32)
jd=bI+jb
je=(ja+jc)>>(uint(jd)%32)
ox=base.B2i32(0<bJ)
if 0<bJ{goto en
}
jf=je
eo:jg=(bJ+jc)>>(uint(jd)%32)
if 0<bJ{goto ep
}
jh=0-jg
eq:cN=ja+jh
ji=2
jj=bI+ji
if jj!=23{bH=bH<<(uint(ji)%32)
bI=jj
d2=cN
aC=bJ+jf
goto ei
}
jk=0
jl=cN>>31
jm=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cN^jl-jl)*3688454934+1073741824)>>32))
if cN<jk{goto er
}
d3=jm
es:if uint32(d0)<=536870911{goto et
}
jn=d3<<(uint(2-cL)%32)
goto d9
ea:o=aB<<(uint(d1)%32)
bG=bF<<(uint(d1)%32)
goto eb
ec:ou=base.B2i32(I<o)
if I<o{goto eu
}
iY=iX
ev:if I<o{goto ew
}
iZ=I
ex:i2=iY
i3=iZ
goto eh
eu:iY=I
goto ev
ew:iZ=o
goto ex
ed:i0=bG
goto ee
ef:i1=iX
goto eg
ej:i6=cM-i5
goto ek
el:i9=i8
goto em
en:jf=i7-je
goto eo
ep:jh=jg
goto eq
er:d3=jk-jm
goto es
et:bK=int32(int64(d3)+int64(int32(1)<<(uint(cL-3)%32)))>>(uint(d1)%32)
goto u
T:aR=0
goto i
V:cO=d8
ju=V-d5
ey:W=cO+V*jr<<(uint(d6)%32)
y=W+16
ea= *_i32(a,uint32(y))
if ea<=32768{goto e
}
aD=cO+js
oz= *_i32(a,uint32(aD))
if oz-65536<ea{goto ez
}
eg=ea
eA:oE= *_i32(a,uint32(aD+16))
if oE-65536<eg{goto eB
}
em=eg
eC:oJ= *_i32(a,uint32(aD+32))
if oJ-65536<em{goto eD
}
le=em
eE:oO= *_i32(a,uint32(W))
if le<=oO-65536{goto e
}
nl= *_i64(a,uint32(W+4))
pF=int64(uint64(nl)>>32)
*_u32(a,uint32(b)+12)=uint32(pF)
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(nl)-65536
lf=b+8
if lf==0{goto eF
}
nm= *_i64(a,uint32(lf))
nn=int64(uint64(nm)>>32)
aN=base.I32_wrap_i64(nn)
b0=base.I32_wrap_i64(nm)
if b0==0{goto eG
}
lh=b0>>31
li=b0^lh-lh
if nn!=0{goto eH
}
lM=li
eI:b5=lM
v:oT= *_i32(a,uint32(y))
if oT<=b5{goto e
}
*_i32(a,uint32(y))=b5
pG= *_i64(a,uint32(b)+8)
*_i64(a,uint32(W+20))=pG
e:lN=ju-1
if lN!=0{cO=cO+16
ju=lN
goto ey
}
goto W
ez:nc= *_i64(a,uint32(aD+4))
jv=65536
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(nc)-jv
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(nc)>>32))+jv
jw=b+8
if jw==0{goto eJ
}
nd= *_i64(a,uint32(jw))
ne=int64(uint64(nd)>>32)
aE=base.I32_wrap_i64(ne)
bL=base.I32_wrap_i64(nd)
if bL==0{goto eK
}
jy=bL>>31
jz=bL^jy-jy
if ne!=0{goto eL
}
j3=jz
eM:aG=j3
w:j4= *_i32(a,uint32(y))
if aG<j4{goto eN
}
ef=j4
eO:if ef<32769{goto e
}
eg=ef
goto eA
eJ:aG=0
goto w
eK:jx=aE>>31
aG=aE^jx-jx
goto w
eL:jA=aE>>31
eb=aE^jA-jA|jz
cP=base.I32_clz(eb)
ec=cP-2
if uint32(eb)<=1073741823{goto eP
}
jB=2-cP
p=aE>>(uint(jB)%32)
bM=bL>>(uint(jB)%32)
eQ:jC=0
jD=jC-p
J=jC-bM
if bM<p{goto eR
}
oB=base.B2i32(p<J)
if p<J{goto eS
}
jG=p
eT:if p<J{goto eU
}
jH=bM
eV:jI=jG
jJ=jH
eW:jK=1
bN=jK
bO=jK
ed=jJ
aF=jI
eX:cQ=0
jL=(bN+ed)>>(uint(bO)%32)
oC=base.B2i32(cQ<aF)
if cQ<aF{goto eY
}
jM=jL
eZ:bP=aF+jM
jN=0
jO=(bN+aF)>>(uint(bO)%32)
if cQ<aF{goto e0
}
jP=jN-jO
e1:jQ=ed+jP
jR=1
jS=bN<<(uint(jR)%32)
jT=bO+jR
jU=(jQ+jS)>>(uint(jT)%32)
oD=base.B2i32(0<bP)
if 0<bP{goto e2
}
jV=jU
e3:jW=(bP+jS)>>(uint(jT)%32)
if 0<bP{goto e4
}
jX=0-jW
e5:cR=jQ+jX
jY=2
jZ=bO+jY
if jZ!=23{bN=bN<<(uint(jY)%32)
bO=jZ
ed=cR
aF=bP+jV
goto eX
}
j0=0
j1=cR>>31
j2=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cR^j1-j1)*3688454934+1073741824)>>32))
if cR<j0{goto e6
}
ee=j2
e7:if uint32(eb)<=536870911{goto e8
}
j3=ee<<(uint(2-cP)%32)
goto eM
eP:p=aE<<(uint(ec)%32)
bM=bL<<(uint(ec)%32)
goto eQ
eR:oA=base.B2i32(J<p)
if J<p{goto e9
}
jE=jD
fa:if J<p{goto fb
}
jF=J
fc:jI=jE
jJ=jF
goto eW
e9:jE=J
goto fa
fb:jF=p
goto fc
eS:jG=bM
goto eT
eU:jH=jD
goto eV
eY:jM=cQ-jL
goto eZ
e0:jP=jO
goto e1
e2:jV=jN-jU
goto e3
e4:jX=jW
goto e5
e6:ee=j0-j2
goto e7
e8:aG=int32(int64(ee)+int64(int32(1)<<(uint(cP-3)%32)))>>(uint(ec)%32)
goto w
eN: *_i32(a,uint32(y))=aG
pC= *_i64(a,uint32(b)+8)
*_i64(a,uint32(W+20))=pC
ef=aG
goto eO
eB:nf= *_i64(a,uint32(aD+20))
*_u32(a,uint32(b)+8)=uint32(nf)
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(nf)>>32))+65536
j5=b+8
if j5==0{goto fd
}
ng= *_i64(a,uint32(j5))
nh=int64(uint64(ng)>>32)
aH=base.I32_wrap_i64(nh)
bQ=base.I32_wrap_i64(ng)
if bQ==0{goto fe
}
j7=bQ>>31
j8=bQ^j7-j7
if nh!=0{goto ff
}
kC=j8
fg:aJ=kC
x:kD= *_i32(a,uint32(y))
if aJ<kD{goto fh
}
el=kD
fi:if el<32769{goto e
}
em=el
goto eC
fd:aJ=0
goto x
fe:j6=aH>>31
aJ=aH^j6-j6
goto x
ff:j9=aH>>31
eh=aH^j9-j9|j8
cS=base.I32_clz(eh)
ei=cS-2
if uint32(eh)<=1073741823{goto fj
}
ka=2-cS
q=aH>>(uint(ka)%32)
bR=bQ>>(uint(ka)%32)
fk:kb=0
kc=kb-q
K=kb-bR
if bR<q{goto fl
}
oG=base.B2i32(q<K)
if q<K{goto fm
}
kf=q
fn:if q<K{goto fo
}
kg=bR
fp:kh=kf
ki=kg
fq:kj=1
bS=kj
bT=kj
ej=ki
aI=kh
fr:cT=0
kk=(bS+ej)>>(uint(bT)%32)
oH=base.B2i32(cT<aI)
if cT<aI{goto fs
}
kl=kk
ft:bU=aI+kl
km=0
kn=(bS+aI)>>(uint(bT)%32)
if cT<aI{goto fu
}
ko=km-kn
fv:kp=ej+ko
kq=1
kr=bS<<(uint(kq)%32)
ks=bT+kq
kt=(kp+kr)>>(uint(ks)%32)
oI=base.B2i32(0<bU)
if 0<bU{goto fw
}
ku=kt
fx:kv=(bU+kr)>>(uint(ks)%32)
if 0<bU{goto fy
}
kw=0-kv
fz:cU=kp+kw
kx=2
ky=bT+kx
if ky!=23{bS=bS<<(uint(kx)%32)
bT=ky
ej=cU
aI=bU+ku
goto fr
}
kz=0
kA=cU>>31
kB=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cU^kA-kA)*3688454934+1073741824)>>32))
if cU<kz{goto fA
}
ek=kB
fB:if uint32(eh)<=536870911{goto fC
}
kC=ek<<(uint(2-cS)%32)
goto fg
fj:q=aH<<(uint(ei)%32)
bR=bQ<<(uint(ei)%32)
goto fk
fl:oF=base.B2i32(K<q)
if K<q{goto fD
}
kd=kc
fE:if K<q{goto fF
}
ke=K
fG:kh=kd
ki=ke
goto fq
fD:kd=K
goto fE
fF:ke=q
goto fG
fm:kf=bR
goto fn
fo:kg=kc
goto fp
fs:kl=cT-kk
goto ft
fu:ko=kn
goto fv
fw:ku=km-kt
goto fx
fy:kw=kv
goto fz
fA:ek=kz-kB
goto fB
fC:aJ=int32(int64(ek)+int64(int32(1)<<(uint(cS-3)%32)))>>(uint(ei)%32)
goto x
fh: *_i32(a,uint32(y))=aJ
pD= *_i64(a,uint32(b)+8)
*_i64(a,uint32(W+20))=pD
el=aJ
goto fi
eD:ni= *_i64(a,uint32(aD+36))
kE=65536
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(ni)+kE
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(ni)>>32))+kE
kF=b+8
if kF==0{goto fH
}
nj= *_i64(a,uint32(kF))
nk=int64(uint64(nj)>>32)
aK=base.I32_wrap_i64(nk)
bV=base.I32_wrap_i64(nj)
if bV==0{goto fI
}
kH=bV>>31
kI=bV^kH-kH
if nk!=0{goto fJ
}
lc=kI
fK:aM=lc
y:ld= *_i32(a,uint32(y))
if aM<ld{goto fL
}
er=ld
fM:if er<32769{goto e
}
le=er
goto eE
fH:aM=0
goto y
fI:kG=aK>>31
aM=aK^kG-kG
goto y
fJ:kJ=aK>>31
en=aK^kJ-kJ|kI
cV=base.I32_clz(en)
eo=cV-2
if uint32(en)<=1073741823{goto fN
}
kK=2-cV
r=aK>>(uint(kK)%32)
bW=bV>>(uint(kK)%32)
fO:kL=0
kM=kL-r
L=kL-bW
if bW<r{goto fP
}
oL=base.B2i32(r<L)
if r<L{goto fQ
}
kP=r
fR:if r<L{goto fS
}
kQ=bW
fT:kR=kP
kS=kQ
fU:kT=1
bX=kT
bY=kT
ep=kS
aL=kR
fV:cW=0
kU=(bX+ep)>>(uint(bY)%32)
oM=base.B2i32(cW<aL)
if cW<aL{goto fW
}
kV=kU
fX:bZ=aL+kV
kW=0
kX=(bX+aL)>>(uint(bY)%32)
if cW<aL{goto fY
}
kY=kW-kX
fZ:kZ=ep+kY
k0=1
k1=bX<<(uint(k0)%32)
k2=bY+k0
k3=(kZ+k1)>>(uint(k2)%32)
oN=base.B2i32(0<bZ)
if 0<bZ{goto f0
}
k4=k3
f1:k5=(bZ+k1)>>(uint(k2)%32)
if 0<bZ{goto f2
}
k6=0-k5
f3:cX=kZ+k6
k7=2
k8=bY+k7
if k8!=23{bX=bX<<(uint(k7)%32)
bY=k8
ep=cX
aL=bZ+k4
goto fV
}
k9=0
la=cX>>31
lb=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cX^la-la)*3688454934+1073741824)>>32))
if cX<k9{goto f4
}
eq=lb
f5:if uint32(en)<=536870911{goto f6
}
lc=eq<<(uint(2-cV)%32)
goto fK
fN:r=aK<<(uint(eo)%32)
bW=bV<<(uint(eo)%32)
goto fO
fP:oK=base.B2i32(L<r)
if L<r{goto f7
}
kN=kM
f8:if L<r{goto f9
}
kO=L
ga:kR=kN
kS=kO
goto fU
f7:kN=L
goto f8
f9:kO=r
goto ga
fQ:kP=bW
goto fR
fS:kQ=kM
goto fT
fW:kV=cW-kU
goto fX
fY:kY=kX
goto fZ
f0:k4=kW-k3
goto f1
f2:k6=k5
goto f3
f4:eq=k9-lb
goto f5
f6:aM=int32(int64(eq)+int64(int32(1)<<(uint(cV-3)%32)))>>(uint(eo)%32)
goto y
fL: *_i32(a,uint32(y))=aM
pE= *_i64(a,uint32(b)+8)
*_i64(a,uint32(W+20))=pE
er=aM
goto fM
eF:b5=0
goto v
eG:lg=aN>>31
b5=aN^lg-lg
goto v
eH:lj=aN>>31
es=aN^lj-lj|li
cY=base.I32_clz(es)
et=cY-2
if uint32(es)<=1073741823{goto gb
}
lk=2-cY
s=aN>>(uint(lk)%32)
b1=b0>>(uint(lk)%32)
gc:ll=0
lm=ll-s
N=ll-b1
if b1<s{goto gd
}
oQ=base.B2i32(s<N)
if s<N{goto ge
}
lp=s
gf:if s<N{goto gg
}
lq=b1
gh:lr=lp
ls=lq
gi:lt=1
b2=lt
b3=lt
eu=ls
aO=lr
gj:cZ=0
lu=(b2+eu)>>(uint(b3)%32)
oR=base.B2i32(cZ<aO)
if cZ<aO{goto gk
}
lv=lu
gl:b4=aO+lv
lw=0
lx=(b2+aO)>>(uint(b3)%32)
if cZ<aO{goto gm
}
ly=lw-lx
gn:lz=eu+ly
lA=1
lB=b2<<(uint(lA)%32)
lC=b3+lA
lD=(lz+lB)>>(uint(lC)%32)
oS=base.B2i32(0<b4)
if 0<b4{goto gp
}
lE=lD
gq:lF=(b4+lB)>>(uint(lC)%32)
if 0<b4{goto gr
}
lG=0-lF
gs:c0=lz+lG
lH=2
lI=b3+lH
if lI!=23{b2=b2<<(uint(lH)%32)
b3=lI
eu=c0
aO=b4+lE
goto gj
}
lJ=0
lK=c0>>31
lL=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(c0^lK-lK)*3688454934+1073741824)>>32))
if c0<lJ{goto gt
}
ev=lL
gu:if uint32(es)<=536870911{goto gv
}
lM=ev<<(uint(2-cY)%32)
goto eI
gb:s=aN<<(uint(et)%32)
b1=b0<<(uint(et)%32)
goto gc
gd:oP=base.B2i32(N<s)
if N<s{goto gw
}
ln=lm
gx:if N<s{goto gy
}
lo=N
gz:lr=ln
ls=lo
goto gi
gw:ln=N
goto gx
gy:lo=s
goto gz
ge:lp=b1
goto gf
gg:lq=lm
goto gh
gk:lv=cZ-lu
goto gl
gm:ly=lx
goto gn
gp:lE=lw-lD
goto gq
gr:lG=lF
goto gs
gt:ev=lJ-lL
goto gu
gv:b5=int32(int64(ev)+int64(int32(1)<<(uint(cY-3)%32)))>>(uint(et)%32)
goto v
X:lO=V-1
O=d9
gA:lP= *_i32(a,uint32(O))
if lP<32769{goto z
}
oU= *_i32(a,uint32(O+16))
if lP<=oU-65536{goto z
}
no= *_i64(a,uint32(O+20))
pH=int64(uint64(no)>>32)
*_u32(a,uint32(b)+12)=uint32(pH)
*_i32(a,uint32(b)+8)=base.I32_wrap_i64(no)+65536
lQ=b+8
if lQ==0{goto gB
}
np= *_i64(a,uint32(lQ))
nq=int64(uint64(np)>>32)
aP=base.I32_wrap_i64(nq)
b6=base.I32_wrap_i64(np)
if b6==0{goto gC
}
lS=b6>>31
lT=b6^lS-lS
if nq!=0{goto gD
}
mp=lT
gE:cb=mp
A:oZ= *_i32(a,uint32(O))
if oZ<=cb{goto z
}
*_i32(a,uint32(O))=cb
pI= *_i64(a,uint32(b)+8)
*_i64(a,uint32(O+4))=pI
z:mq=lO-1
if 0<mq{lO=mq
O=O-16
goto gA
}
goto Y
gB:cb=0
goto A
gC:lR=aP>>31
cb=aP^lR-lR
goto A
gD:lU=aP>>31
ew=aP^lU-lU|lT
c1=base.I32_clz(ew)
ex=c1-2
if uint32(ew)<=1073741823{goto gF
}
lV=2-c1
t=aP>>(uint(lV)%32)
b7=b6>>(uint(lV)%32)
gG:lW=0
lX=lW-t
P=lW-b7
if b7<t{goto gH
}
oW=base.B2i32(t<P)
if t<P{goto gI
}
l2=t
gJ:if t<P{goto gK
}
l3=b7
gL:l4=l2
l5=l3
gM:l6=1
b8=l6
b9=l6
ey=l5
aQ=l4
gN:c2=0
l7=(b8+ey)>>(uint(b9)%32)
oX=base.B2i32(c2<aQ)
if c2<aQ{goto gO
}
l8=l7
gP:ca=aQ+l8
l9=0
ma=(b8+aQ)>>(uint(b9)%32)
if c2<aQ{goto gQ
}
mb=l9-ma
gR:mc=ey+mb
md=1
me=b8<<(uint(md)%32)
mf=b9+md
mg=(mc+me)>>(uint(mf)%32)
oY=base.B2i32(0<ca)
if 0<ca{goto gS
}
mh=mg
gT:mi=(ca+me)>>(uint(mf)%32)
if 0<ca{goto gU
}
mj=0-mi
gV:c3=mc+mj
mk=2
ml=b9+mk
if ml!=23{b8=b8<<(uint(mk)%32)
b9=ml
ey=c3
aQ=ca+mh
goto gN
}
mm=0
mn=c3>>31
mo=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(c3^mn-mn)*3688454934+1073741824)>>32))
if c3<mm{goto gW
}
ez=mo
gX:if uint32(ew)<=536870911{goto gY
}
mp=ez<<(uint(2-c1)%32)
goto gE
gF:t=aP<<(uint(ex)%32)
b7=b6<<(uint(ex)%32)
goto gG
gH:oV=base.B2i32(P<t)
if P<t{goto gZ
}
lY=lX
g0:if P<t{goto g1
}
lZ=P
g2:l4=lY
l5=lZ
goto gM
gZ:lY=P
goto g0
g1:lZ=t
goto g2
gI:l2=b7
goto gJ
gK:l3=lX
goto gL
gO:l8=c2-l7
goto gP
gQ:mb=ma
goto gR
gS:mh=l9-mg
goto gT
gU:mj=mi
goto gV
gW:ez=mm-mo
goto gX
gY:cb=int32(int64(ez)+int64(int32(1)<<(uint(c1-3)%32)))>>(uint(ex)%32)
goto A
ab:mw=eG
goto ac
ad:eH=aS
goto ae
af:c4=eH
goto ag
ah:da=0-nr
goto ai
aj:eJ=2147483647
goto am
ak:nt=0-ns
goto al
an:ce=eI-eJ
goto ao
ap:mB=127
goto aq
ar:c5=mB
goto as
at:mC=128
goto au
av:mD=0-mC
goto aw
}
func Fn34446(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,f,d,g,h,i,j,k,c,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N int32
var O,P,Q,R int64
e=m.G0
b=e-192
m.G0=b
f= *_i32(a,uint32(l3))
if 0<f{goto e
}
*_i32(a,uint32(b)+188)=2
*_i32(a,uint32(b)+184)=8836553
O= *_i64(a,uint32(b)+184)
*_i64(a,uint32(b)+32)=O
Fn34447(m,l0,l1,b+32,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l3))
if 0<h{goto b
}
i= *_i32(a,uint32(l0)+52)
if i!=0{goto b
}
if l1==0{goto f
}
c=l1
g: *_i32(a,uint32(b)+120)=c
l=Fn37997(m,c)
a=m.M
*_i32(a,uint32(b)+124)=l
P= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+24)=P
Fn35305(m,b+128,b+24,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn34265(m,l0,b+128)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(b)+136))
if p!=0{goto h
}
i:s= *_i32(a,uint32(l3))
if 0<s{goto b
}
if l2==0{goto b
}
t= *_i32(a,uint32(l0)+52)
if t!=0{goto b
}
*_i32(a,uint32(b)+116)=2
*_i32(a,uint32(b)+112)=8997911
Q= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+16)=Q
Fn34447(m,b+128,l1,b+16,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn34265(m,l0,b+128)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u8(a,uint32(b)+136))
if w!=0{goto j
}
c:z= *_i32(a,uint32(l3))
if 0<z{goto b
}
A= *_i32(a,uint32(l0)+52)
if A!=0{goto b
}
*_i32(a,uint32(b)+108)=0
Fn34443(m,b+128,l1,b+108)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+108)
if 0<C{goto d
}
D= *_i32(a,uint32(b)+180)
*_i32(a,uint32(b)+48)=D
E= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b)+44)=E
R= *_i64(a,uint32(b)+44)
*_i64(a,uint32(b)+8)=R
Fn35305(m,b+52,b+8,l3)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn34265(m,l0,b+52)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(b)+60))
if H==0{goto d
}
I= *_i32(a,uint32(b)+52)
Fn34280(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d:K=int32(*_u8(a,uint32(b)+136))
if K==0{goto b
}
L= *_i32(a,uint32(b)+128)
Fn34280(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+192
return
e:d=0
*_i32(a,uint32(l0)+52)=d
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(d)
*_i32(a,uint32(l0))=l0+9
goto b
a:return
f:j=Fn34392(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c=j
goto g
h:q= *_i32(a,uint32(b)+128)
Fn34280(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto i
j:x= *_i32(a,uint32(b)+128)
Fn34280(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto c
goto c
}
func Fn35866(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bY,ee,ef,eg,b,eh,bZ,a4,a5,ei,a6,b0,b1,b2,A,b3 int32
var ej,ek,el,em,en,eo,ep,eq,b4,er,b5,b6,es,et,b7,b8 int32
var O,eu,am,b9,an,ev,a7,ao,ca,ew,cb,ex,ey,ez,cc,eA int32
var P,ap,eB,cd,Q,eC,R,aq,eD,a8,a9,ce,ar,cf,eE,eF int32
var eG,eH,eI,cg,eJ,eK,eL,eM,eN,S,ch,eO,B,eP,ci,ba int32
var cj,eQ,ck,eR,T,eS,cl,cm,eT,eU,cn,as,co,cp,bb,cq int32
var bc,eV,bd,C,eW,be,cr,bf,cs,eX,bg,at,bh,ct,cu,cv int32
var U,eY,cw,bi,eZ,cx,cy,cz,cA,e0,bj,au,cB,cC,e1,e2 int32
var e3,e4,e5,e6,av,cD,cE,e7,cF,cG,bk,bl,V,bm,bn,bo int32
var F,e8,cH,e9,cI,fa,cJ,cK,fb,fc,fd,aw,G,ax,ay,az int32
var aA,aB,aC,fe,ff,fg,aD,u,H,W,v,aE,X,aF,fh,fi int32
var cL,fj,fk,fl,Y,I,Z,fm,fn,fo,fp,fq,cM,fr,w,cN int32
var bp,fs,j,bq,ft,cO,fu,fv,fw,aG,fx,fy,fz,cP,fA,fB int32
var cQ,fC,br,cR,cS,cT,t,c,e,cU,bs,fD,fE,bt,fF,k int32
var aH,fG,cV,fH,fI,fJ,aI,fK,bu,bv,fL,aa,cW,cX,bw,cY int32
var fM,bx,l,fN,cZ,fO,fP,fQ,aJ,fR,c0,by,aK,fS,c1,aL int32
var c2,c3,c4,bz,fT,n,bA,fU,c5,fV,fW,fX,aM,fY,c6,ab int32
var fZ,c7,f0,f1,f2,bB,c8,c9,D,bC,f3,J,da,db,bD,dc int32
var f4,dd,i,de,f5,f6,f7,f8,f9,df,ga,gb,gc,aN,gd,dg int32
var aO,dh,di,bE,dj,ge,dk,o,gf,dl,gg,gh,gi,aP,gj,dm int32
var bF,bG,gk,dn,do,gl,gm,gn,gp,dp,ac,dq,dr,bH,gq,p int32
var ds,gr,dt,gs,gt,gu,aQ,gv,du,dv,dw,x,gw,gx,bI,gy int32
var E,dx,h,y,K,z,gz,gA,gB,ad,dy,dz,q,bJ,dA,gC int32
var dB,gD,bK,gE,gF,dC,dD,bL,gG,aR,aS,gH,ae,dE,r,bM int32
var dF,gI,dG,gJ,bN,gK,gL,dH,dI,bO,gM,aT,aU,gN,dJ,gO int32
var dK,gP,dL,L,gQ,dM,af,ag,dN,s,ah,bP,dO,gR,dP,gS int32
var bQ,gT,gU,dQ,dR,bR,gV,aV,ai,f,dS,gW,gX,bS,gY,gZ int32
var g0,dT,dU,g1,aW,dV,aX,g2,bT,aY,dW,g3,dX,g4,g5,g6 int32
var dY,g7,bU,aj,N,aZ,g8,dZ,ak,g9,al,a0,ha,bV,bW,d0 int32
var a1,d1,hb,d2,hc,a2,d3,hd,d4,he,d5,d6,hf,hg,hh,bX int32
var d7,a3,hi,hj,hk,hl,hm,d8,hn,d9,ho,ea,eb,hp,hq,hr int32
var g,d,hs,ht,ec,ed int32
var hu int64
_,_,_,_,_,_,_=e1,fb,fA,hf,hi,hp,hs
bY=0
ee=m.G0
ef=m.G4
if ee-ef<65536{goto X
}
eg=m.G0
b=eg-144
m.G0=b
eh= *_i32(a,uint32(l6))
if eh<=0{goto Y
}
ec=bY
ed=b
Z:m.G0=ed+144
return ec
X:base.Wasm_trap_unreachable()
for{}
Y: *_i32(a,uint32(b)+80)=26254004
bZ=2
*_u16(a,uint32(b)+84)=uint16(bZ)
a4=l1+6
a5=l1+16
ei= *_i32(a,uint32(a5))
a6=l1+4
b0=int32(*_u16(a,uint32(a6)))
if b0&bZ!=0{goto aa
}
b1=ei
ab:if b0&17!=0{goto ac
}
b2=b1
ad:A=l2<<1+b2
b3=base.B2i32(l3<4)
if l3<4{goto ae
}
ej=int32(*_u16(a,uint32(A)))
if ej!=120{goto f
}
ek=int32(*_u16(a,uint32(A)+2))
if ek!=110{goto f
}
el=int32(*_u16(a,uint32(A)+4))
if el!=45{goto f
}
em=int32(*_u16(a,uint32(A)+6))
if em!=45{goto f
}
if l3!=4{goto af
}
ag:eo= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=eo|1024
ep=Fn35867(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
g=ep
d=b
b:hs=Fn35521(m,d+80)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
ec=g
ed=d
goto Z
aa:b1=a4
goto ab
ac:b2=0
goto ad
i:g=0
d=b
goto b
g:fh=int32(*_u16(a,uint32(u)))
if fh==45{goto ah
}
ai:cL=u+H<<1
fj=int32(*_u16(a,uint32(cL-2)))
if fj==45{goto aj
}
ak:fl= *_i32(a,uint32(l0)+8)
Y=u
I=0
al:Z=int32(*_u16(a,uint32(Y)))
if uint32(Z)<=127{goto am
}
cM=Z|I
if Z!=65533{w=cM
goto e
}
fr= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=fr|128
w=cM
e:cN=Y+2
if uint32(cN)<uint32(cL){Y=cN
I=w
goto al
}
bp=int32(*_u16(a,uint32(u)))
if bp&64512!=55296{goto an
}
fs=int32(*_u16(a,uint32(u)+2))
j=fs+bp<<10-56613888
bq=2
ao:if uint32(j)<=55295{goto ap
}
if uint32(j)<=65535{goto aq
}
if 1114111<uint32(j){aG=4756
goto j
}
fv=int32(*_u16(a,uint32(int32(uint32(j)>>10)&4194302)+uint32(_consts[236])))
fw=int32(*_u16(a,uint32(int32(uint32(j)>>4)&126+fv<<1)+uint32(_consts[237])))
aG=j&31+fw<<2
j:fx=int32(*_u16(a,uint32(aG<<1)+uint32(_consts[237])))
if int32(1)<<(uint(fx&31)%32)&448!=0{goto ar
}
t=l3
c=u
e=H
as:cU= *_i32(a,uint32(l5)+4)
if cU&1984==0{goto at
}
if X!=0{goto h
}
*_i32(a,uint32(l5)+4)=cU|1024
hl=Fn35867(m,l0,l1,l2,t,l4,l5,l6)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
g=hl
d=b
goto b
E:fe=int32(*_u16(a,uint32(G)+4))
if fe!=45{aD=aw
u=G
H=ax
W=ay
v=az
aE=aA
X=aB
aF=aC
goto g
}
ff=int32(*_u16(a,uint32(G)+6))
if ff!=45{aD=aw
u=G
H=ax
W=ay
v=az
aE=aA
X=aB
aF=aC
goto g
}
fg= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=fg|32
aD=aw
u=G
H=ax
W=ay
v=az
aE=aA
X=aB
aF=aC
goto g
f:aw=a4
G=A
ax=l3
ay=l2
az=l1
aA=a5
aB=1
aC=a6
goto E
F:if V==0{goto au
}
if V<4{aD=bk
u=bl
H=V
W=bm
v=F
aE=bn
X=b3
aF=bo
goto g
}
aw=bk
G=bl
ax=V
ay=bm
az=F
aA=bn
aB=b3
aC=bo
goto E
ae:bk=a4
bl=A
V=l3
bm=l2
bn=a5
bo=a6
F=l1
goto F
G:b4=Fn35525(m,b+80,-1)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if b4==0{goto av
}
*_i32(a,uint32(b)+76)=0
b5=A+8
b6=l3-4
es= *_i32(a,uint32(b)+92)
et=int32(*_u16(a,uint32(b)+84))
if et&2!=0{goto aw
}
b7=es
ax:b8=Fn35854(m,b5,b6,b4,b7,b+76)
a=m.M
O=b+80
eu= *_i32(a,uint32(b)+76)
if eu==15{goto ay
}
P=b8
az:if P< -1{goto H
}
ap=int32(*_u16(a,uint32(O)+4))
if ap&16==0{goto H
}
eB= *_i32(a,uint32(O)+12)
cd=ap&2
if cd!=0{goto aA
}
Q=eB
aB:if P== -1{goto aC
}
if P<Q{goto aD
}
ce=Q
aE:ar=ce
aF:if ar<=1023{goto aG
}
*_i32(a,uint32(O)+8)=ar
cf=ap| -32
aH:eE=cf&65519
*_u16(a,uint32(O)+4)=uint16(eE)
H:eF= *_i32(a,uint32(b)+76)
if 0<eF{goto aI
}
cg= *_i32(a,uint32(l0)+4)
eJ= *_i32(a,uint32(cg))
eK= *_i32(a,uint32(eJ)+44)
eL=m.T0[eK].(func(*base.Module,int32,int32,int32)int32)(m,cg,b+80,l6)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN= *_i32(a,uint32(l6))
if 0<eN{goto aJ
}
if eL!=0{goto aK
}
aL:e3= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=e3|1024
e4=Fn35867(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
g=e4
d=b
goto b
af:if uint32(l3)<6{goto G
}
en=int32(*_u16(a,uint32(A+l3<<1-2)))
if en!=45{goto G
}
goto ag
a:return 0
av: *_i32(a,uint32(l6))=7
g=l3
d=b
goto b
aw:b7=29
goto ax
ay:am=b+80
b9=0
an=int32(*_u16(a,uint32(am)+4))
if an&16==0{goto aM
}
ev= *_i32(a,uint32(am)+12)
if an&2!=0{goto aN
}
a7=ev
aO:if b9<a7{goto aP
}
ao=a7
aQ:if ao<=1023{goto aR
}
*_i32(a,uint32(am)+8)=ao
ca=an| -32
aS:ew=ca&65519
*_u16(a,uint32(am)+4)=uint16(ew)
aM:cb=Fn35525(m,b+80,b8)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if cb==0{goto aT
}
*_i32(a,uint32(b)+76)=0
ey= *_i32(a,uint32(b)+92)
ez=int32(*_u16(a,uint32(b)+84))
if ez&2!=0{goto aU
}
cc=ey
aV:eA=Fn35854(m,b5,b6,cb,cc,b+76)
a=m.M
P=eA
goto az
aN:a7=29
goto aO
aP:ao=b9
goto aQ
aR:ca=an&31|ao<<5
goto aS
aT: *_i32(a,uint32(l6))=7
g=l3
d=b
goto b
aU:cc=29
goto aV
aA:Q=29
goto aB
aC:eC= *_i32(a,uint32(O)+16)
if cd!=0{goto aW
}
R=eC
aX:if Q<=0{a9=R
goto I
}
aq=R
aY:eD=int32(*_u16(a,uint32(aq)))
if eD==0{a9=aq
goto I
}
a8=aq+2
if uint32(a8)<uint32(R+Q<<1){aq=a8
goto aY
}
a9=a8
I:ar=(a9-R)>>1
goto aF
aW:R=b+86
goto aX
aD:ce=P
goto aE
aG:cf=ap&31|ar<<5
goto aH
aI:eG= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=eG|256
eH=Fn35867(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
g=eH
d=b
goto b
aJ:g=l3
d=b
goto b
aZ:e6= *_i32(a,uint32(b)+88)
av=int32(*_i16(a,uint32(b)+84))
if av<0{goto a0
}
cD=av>>5
a1:cE=b+86
e7= *_i32(a,uint32(b)+96)
if av&2!=0{goto a2
}
cF=e7
a3:if av&17!=0{goto a4
}
cG=cF
a5:bk=cE
bl=cG
V=cD
bm=bY
bn=b+96
bo=b+84
F=b+80
goto F
aK:S=b+12
ch=0
eO=m.G0
B=eO-16
m.G0=B
eP=int32(*(*uint16)(unsafe.Add(a,_consts[238])))
if eP!=0{goto a6
}
ck=ch
a7: *_i32(a,uint32(B)+12)=ck
*_i32(a,uint32(B)+8)=26275648
hu= *_i64(a,uint32(B)+8)
*_i64(a,uint32(B))=hu
eR=m.G0
T=eR-16
m.G0=T
eS=2
*_u16(a,uint32(S)+4)=uint16(eS)
*_i32(a,uint32(S))=26254004
cl= *_i32(a,uint32(B)+4)
if 0<=cl{goto a8
}
eU=1
*_u16(a,uint32(S)+4)=uint16(eU)
*_i64(a,uint32(S)+12)=0
a9:cn=16
m.G0=T+cn
m.G0=B+cn
as=b+80
co=int32(*_u16(a,uint32(as)+4))
cp=1
bb=b+12
cq=int32(*_u16(a,uint32(bb)+4))
if cq&cp!=0{cC=co&cp
goto ba
}
if co&1!=0{goto bb
}
bc=0
eV= *_i32(a,uint32(bb)+8)
bd=base.I32_extend16_s(cq)
if bd<bc{goto bc
}
C=bd>>5
bd:eW= *_i32(a,uint32(bb)+16)
if bd&2!=0{goto be
}
be=eW
bf:cr=0
if cr<C{goto bg
}
bf=cr
bh:cs=int32(*_u16(a,uint32(as)+4))
if cs&1!=0{goto bi
}
eX= *_i32(a,uint32(as)+8)
bg=base.I32_extend16_s(cs)
if bg<0{goto bj
}
at=bg>>5
bk:if bc<at{goto bl
}
bh=at
bm:ct=at-bh
if C<ct{goto bn
}
cu=ct
bo:cv=0
if cv<=C{goto bp
}
U=cv
bq:if be==0{goto br
}
eY= *_i32(a,uint32(as)+16)
cw=C&(C>>31)<<1
bi=be+cw
if bf<0{goto bs
}
cx=bf
bt:if cx!=U{goto bu
}
cy=1
if U==0{bj=cy
goto J
}
if bg&2!=0{goto bv
}
cz=eY
bw:cA=bh<<1+cz
if cA==bi{bj=cy
goto J
}
e0=Fn35777(m,cA,bi,U)
a=m.M
bj=base.B2i32(e0==0)
J:au=bj
k:cB=base.B2i32(au!=0)
bx:cC=cB
ba:e1=Fn35521(m,b+12)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if cC==0{goto aZ
}
goto aL
a6:ci=ch
ba=26275650
by:cj=ci+1
eQ=int32(*_u16(a,uint32(ba)))
if eQ!=0{ci=cj
ba=ba+2
goto by
}
ck=cj
goto a7
a8:cm= *_i32(a,uint32(B))
*_i32(a,uint32(T)+12)=cm
Fn35513(m,S,0,T+12,cl)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
*_i32(a,uint32(T)+8)=cm
goto a9
bb:cB=0
goto bx
bc:C=eV
goto bd
be:be=b+18
goto bf
bg:bf=C
goto bh
bi:au=0
goto k
bj:at=eX
goto bk
bl:bh=bc
goto bm
bn:cu=C
goto bo
bp:U=cu
goto bq
br:au=base.B2i32(U==0)
goto k
bs:eZ=Fn35766(m,bi+cw)
a=m.M
cx=eZ
goto bt
bu:au=0
goto k
bv:cz=b+86
goto bw
a0:cD=e6
goto a1
a2:cF=cE
goto a3
a4:cG=0
goto a5
au:e8= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=e8|1
cH=0
if l1==F{g=cH
d=b
goto b
}
e9= *_i32(a,uint32(l6))
if 0<e9{g=cH
d=b
goto b
}
cI=0
fa= *_i32(a,uint32(F)+8)
cJ=int32(*_i16(a,uint32(F)+4))
if cJ<cI{goto bz
}
cK=cJ>>5
bA:fb=Fn35558(m,l1,l2,l3,F,cI,cK)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
fd=int32(*_u8(a,uint32(l1)+4))
if fd&1==0{goto i
}
*_i32(a,uint32(l6))=7
goto i
bz:cK=fa
goto bA
ah:fi= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=fi|8
goto ai
aj:fk= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=fk|16
goto ak
am:if Z==46{goto bB
}
if fl&2==0{w=I
goto e
}
fo=int32(*_i8(a,uint32(Z)+uint32(_consts[239])))
if 0<=fo{w=I
goto e
}
fp=65533
*_u16(a,uint32(Y))=uint16(fp)
fq= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=fq|128
w=I
goto e
bB:fm=65533
*_u16(a,uint32(Y))=uint16(fm)
fn= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=fn|512
w=I
goto e
an:j=bp
bq=1
goto ao
ap:ft=int32(*_u16(a,uint32(int32(uint32(j)>>4)&268435454)+uint32(_consts[237])))
aG=j&31+ft<<2
goto j
aq:if uint32(j)<56320{goto bC
}
cO=0
bD:fu=int32(*_u16(a,uint32(int32(uint32(j)>>4)&268435454+cO)+uint32(_consts[237])))
aG=j&31+fu<<2
goto j
bC:cO=640
goto bD
ar:fy= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=fy|64
fz=65533
*_u16(a,uint32(b)+12)=uint16(fz)
cP=0
fA=Fn35518(m,v,W,bq,b+12,cP,1)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
cQ=int32(*_u16(a,uint32(aF)))
if cQ&17!=0{br=cP
goto K
}
if cQ&2!=0{br=aD
goto K
}
fC= *_i32(a,uint32(aE))
br=fC
K:cR=1
cS=H-bq+cR
if l1==v{goto bE
}
cT=l3
bF:t=cT
c=br+W<<(uint(cR)%32)
e=cS
goto as
bE:cT=cS
goto bF
h:d8=0
hn= *_i32(a,uint32(l6))
if d8<hn{g=d8
d=b
goto b
}
if l1==v{goto bG
}
d9=0
ho= *_i32(a,uint32(v)+8)
ea=int32(*_i16(a,uint32(v)+4))
if ea<d9{goto bH
}
eb=ea>>5
bI:hp=Fn35558(m,l1,l2,t,v,d9,eb)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
hr=int32(*_u8(a,uint32(l1)+4))
if hr&1==0{g=e
d=b
goto b
}
*_i32(a,uint32(l6))=7
goto i
at:bs= *_i32(a,uint32(l0)+8)
if bs&4==0{bB=bs
goto L
}
fD=int32(*_u8(a,uint32(l5)+9))
if fD!=0{goto bJ
}
bK:bt=int32(*_u16(a,uint32(c)))
if bt&64512!=55296{goto bL
}
fF=int32(*_u16(a,uint32(c)+2))
k=fF+bt<<10-56613888
aH=2
bM:if uint32(k)<=55295{goto bN
}
if uint32(k)<=65535{goto bO
}
if 1114111<uint32(k){aI=3796
goto l
}
fI=int32(*_u16(a,uint32(int32(uint32(k)>>10)&4194302)+uint32(_consts[240])))
fJ=int32(*_u16(a,uint32(int32(uint32(k)>>4)&126+fI<<1)+uint32(_consts[241])))
aI=k&31+fJ<<2
l:fK=int32(*_u16(a,uint32(aI<<1)+uint32(_consts[241])))
bu=fK&31
bv=int32(1)<<(uint(bu)%32)
if bv&-8196!=0{goto bP
}
bQ:aa=e
bR:if aa<=aH{by=aa
aK=bv
goto bS
}
cW=1
cX=aa-cW
bw=int32(*_u16(a,uint32(c+cX<<(uint(cW)%32))))
if bw&64512!=56320{goto bT
}
cY=aa-2
fM=int32(*_u16(a,uint32(c+cY<<1)))
bx=cY
l=bw+fM<<10-56613888
bU:if uint32(l)<=55295{goto bV
}
if uint32(l)<=65535{goto bW
}
if 1114111<uint32(l){aJ=3796
goto m
}
fP=int32(*_u16(a,uint32(int32(uint32(l)>>10)&4194302)+uint32(_consts[240])))
fQ=int32(*_u16(a,uint32(int32(uint32(l)>>4)&126+fP<<1)+uint32(_consts[241])))
aJ=l&31+fQ<<2
m:fR=int32(*_u16(a,uint32(aJ<<1)+uint32(_consts[241])))
c0=fR&31
if c0==17{aa=bx
goto bR
}
by=bx
aK=int32(1)<<(uint(c0)%32)
bS:if bu==0{goto bX
}
if aK&-8231==0{goto M
}
bY:fS=0
*_u8(a,uint32(l5)+10)=uint8(fS)
M:c1=int32(int64(bv)|int64(aK))
if aH<by{goto bZ
}
ab=c1
b0:if bu==0{goto b1
}
if ab&-402559!=0{goto b2
}
b3:c7=36
if ab&c7!=c7{goto N
}
b4:f0=0
*_u8(a,uint32(l5)+10)=uint8(f0)
N:if ab&8226!=0{goto b5
}
b6:f2= *_i32(a,uint32(l0)+8)
bB=f2
L:if bB&8==0{goto n
}
c8=8204
if w&c8!=c8{goto n
}
c9=0
if e<=c9{x=1
goto d
}
D=c9
b7:bC=c+D<<1
f3=int32(*_u16(a,uint32(bC)))
switch f3-8204{case 0:goto b8
case 1:goto b9
default:}
o:dv=1
dw=D+dv
if dw!=e{D=dw
goto b7
}
x=dv
d:if x!=0{goto n
}
gw= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gw|4096
n:gx=int32(*_u8(a,uint32(l0)+8))
if gx&64==0{goto O
}
if uint32(w&65535)<183{goto O
}
bI=0
gy=m.G0
E=gy-16
m.G0=E
if bI<e{goto ca
}
cb:m.G0=E+16
O:if l4==0{goto h
}
if X==0{goto cc
}
if 128<=uint32(w&65535){goto cd
}
if e<64{goto h
}
hk= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=hk|2
goto h
bJ:fE=int32(*_u8(a,uint32(l5)+10))
if fE==0{bB=bs
goto L
}
goto bK
bL:k=bt
aH=1
goto bM
bN:fG=int32(*_u16(a,uint32(int32(uint32(k)>>4)&268435454)+uint32(_consts[241])))
aI=k&31+fG<<2
goto l
bO:if uint32(k)<56320{goto ce
}
cV=0
cf:fH=int32(*_u16(a,uint32(int32(uint32(k)>>4)&268435454+cV)+uint32(_consts[241])))
aI=k&31+fH<<2
goto l
ce:cV=640
goto cf
bP:fL=0
*_u8(a,uint32(l5)+10)=uint8(fL)
goto bQ
bT:bx=cX
l=bw
goto bU
bV:fN=int32(*_u16(a,uint32(int32(uint32(l)>>4)&268435454)+uint32(_consts[241])))
aJ=l&31+fN<<2
goto m
bW:if uint32(l)<56320{goto cg
}
cZ=0
ch:fO=int32(*_u16(a,uint32(int32(uint32(l)>>4)&268435454+cZ)+uint32(_consts[241])))
aJ=l&31+fO<<2
goto m
cg:cZ=640
goto ch
bX:if aK&-6!=0{goto bY
}
goto M
bZ:aL=aH
c2=c1
ci:c3=1
c4=aL+c3
bz=int32(*_u16(a,uint32(c+aL<<(uint(c3)%32))))
if bz&64512!=55296{goto cj
}
fT=int32(*_u16(a,uint32(c+c4<<1)))
n=fT+bz<<10-56613888
bA=aL+2
ck:if uint32(n)<=55295{goto cl
}
if uint32(n)<=65535{goto cm
}
if 1114111<uint32(n){aM=3796
goto p
}
fW=int32(*_u16(a,uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[240])))
fX=int32(*_u16(a,uint32(int32(uint32(n)>>4)&126+fW<<1)+uint32(_consts[241])))
aM=n&31+fX<<2
p:fY=int32(*_u16(a,uint32(aM<<1)+uint32(_consts[241])))
c6=int32(int64(int32(1)<<(uint(fY&31)%32))|int64(c2))
if bA<by{aL=bA
c2=c6
goto ci
}
ab=c6
goto b0
cj:n=bz
bA=c4
goto ck
cl:fU=int32(*_u16(a,uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[241])))
aM=n&31+fU<<2
goto p
cm:if uint32(n)<56320{goto cn
}
c5=0
co:fV=int32(*_u16(a,uint32(int32(uint32(n)>>4)&268435454+c5)+uint32(_consts[241])))
aM=n&31+fV<<2
goto p
cn:c5=640
goto co
b1:if ab&-394334!=0{goto b4
}
goto N
b2:fZ=0
*_u8(a,uint32(l5)+10)=uint8(fZ)
goto b3
b5:f1=1
*_u8(a,uint32(l5)+9)=uint8(f1)
goto b6
P:if dp&-2!=2{x=J
goto d
}
ac=D+1
cp:if ac==e{x=J
goto d
}
dq=1
dr=ac+dq
bH=int32(*_u16(a,uint32(c+ac<<(uint(dq)%32))))
if bH&64512!=55296{goto cq
}
gq=int32(*_u16(a,uint32(c+dr<<1)))
p=gq+bH<<10-56613888
ds=ac+2
cr:if uint32(p)<=55295{goto cs
}
if uint32(p)<=65535{goto ct
}
if 1114111<uint32(p){aQ=3796
goto q
}
gt=int32(*_u16(a,uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[240])))
gu=int32(*_u16(a,uint32(int32(uint32(p)>>4)&126+gt<<1)+uint32(_consts[241])))
aQ=p&31+gu<<2
q:gv=int32(*_u16(a,uint32(aQ<<1)+uint32(_consts[241])))
du=int32(uint32(gv)>>5)&7
if du==5{ac=ds
goto cp
}
switch du-2{case 0,2:goto o
default:x=J
goto d
}
b9:bF=0
if D==bF{x=bF
goto d
}
bG=int32(*_u16(a,uint32(bC-2)))
if bG&64512==56320{goto cu
}
dn=bG
cv:do= *_i32(a,uint32(l0)+4)
gl= *_i32(a,uint32(do))
gm= *_i32(a,uint32(gl)+40)
gn=m.T0[gm].(func(*base.Module,int32,int32)int32)(m,do,dn)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
if gn!=9{x=bF
goto d
}
goto o
b8:J=0
if D==J{x=J
goto d
}
da=1
db=D-da
bD=int32(*_u16(a,uint32(c+db<<(uint(da)%32))))
if bD&64512==56320{goto cw
}
dd=db
i=bD
cx:de= *_i32(a,uint32(l0)+4)
f5= *_i32(a,uint32(de))
f6= *_i32(a,uint32(f5)+40)
f7=m.T0[f6].(func(*base.Module,int32,int32)int32)(m,de,i)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7==9{goto o
}
if uint32(i)<=55295{goto cy
}
if uint32(i)<=65535{goto cz
}
if 1114111<uint32(i){aN=3796
goto r
}
gb=int32(*_u16(a,uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[240])))
gc=int32(*_u16(a,uint32(int32(uint32(i)>>4)&126+gb<<1)+uint32(_consts[241])))
aN=i&31+gc<<2
r:gd=int32(*_u16(a,uint32(aN<<1)+uint32(_consts[241])))
dg=int32(uint32(gd)>>5)&7
if dg!=5{dp=dg
goto P
}
aO=dd
cA:if aO==0{x=J
goto d
}
dh=1
di=aO-dh
bE=int32(*_u16(a,uint32(c+di<<(uint(dh)%32))))
if bE&64512!=56320{goto cB
}
dj=aO-2
ge=int32(*_u16(a,uint32(c+dj<<1)))
dk=dj
o=bE+ge<<10-56613888
cC:if uint32(o)<=55295{goto cD
}
if uint32(o)<=65535{goto cE
}
if 1114111<uint32(o){aP=3796
goto s
}
gh=int32(*_u16(a,uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[240])))
gi=int32(*_u16(a,uint32(int32(uint32(o)>>4)&126+gh<<1)+uint32(_consts[241])))
aP=o&31+gi<<2
s:gj=int32(*_u16(a,uint32(aP<<1)+uint32(_consts[241])))
dm=int32(uint32(gj)>>5)&7
if dm==5{aO=dk
goto cA
}
dp=dm
goto P
cw:dc=D-2
f4=int32(*_u16(a,uint32(c+dc<<1)))
dd=dc
i=bD+f4<<10-56613888
goto cx
cy:f9=int32(*_u16(a,uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[241])))
aN=i&31+f9<<2
goto r
cz:if uint32(i)<56320{goto cF
}
df=0
cG:ga=int32(*_u16(a,uint32(int32(uint32(i)>>4)&268435454+df)+uint32(_consts[241])))
aN=i&31+ga<<2
goto r
cF:df=640
goto cG
cB:dk=di
o=bE
goto cC
cD:gf=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[241])))
aP=o&31+gf<<2
goto s
cE:if uint32(o)<56320{goto cH
}
dl=0
cI:gg=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454+dl)+uint32(_consts[241])))
aP=o&31+gg<<2
goto s
cH:dl=640
goto cI
cu:gk=int32(*_u16(a,uint32(bC-4)))
dn=bG+gk<<10-56613888
goto cv
cq:p=bH
ds=dr
goto cr
cs:gr=int32(*_u16(a,uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[241])))
aQ=p&31+gr<<2
goto q
ct:if uint32(p)<56320{goto cJ
}
dt=0
cK:gs=int32(*_u16(a,uint32(int32(uint32(p)>>4)&268435454+dt)+uint32(_consts[241])))
aQ=p&31+gs<<2
goto q
cJ:dt=640
goto cK
ca:dx=e-1
h=bI
y=bI
cL:K=c+y<<1
z=int32(*_u16(a,uint32(K)))
if uint32(z)<183{f=h
goto c
}
if uint32(z)<=1785{goto cM
}
if z!=12539{f=h
goto c
}
dL=0
*_i32(a,uint32(E)+4)=dL
L=dL
Q:if e<=L{goto cN
}
dM=1
af=L+dM
ag=int32(*_u16(a,uint32(c+L<<(uint(dM)%32))))
if ag&64512!=55296{s=ag
ah=af
goto t
}
if af==e{s=ag
ah=af
goto t
}
dN=int32(*_u16(a,uint32(c+af<<1)))
if dN&64512!=56320{s=ag
ah=af
goto t
}
s=ag<<10+dN-56613888
ah=L+2
t:bP=E+4
dO= -1
if bP==0{aV=dO
goto u
}
gR= *_i32(a,uint32(bP))
if 0<gR{aV=dO
goto u
}
if 1114112<=uint32(s){goto cO
}
if uint32(s)<=55295{bQ=int32(uint32(s)>>4)&268435454+26129888
goto R
}
if uint32(s)<56320{goto cP
}
dP=0
cQ:if uint32(s)<=65535{bQ=int32(uint32(s)>>4)&268435454+dP+26129888
goto R
}
gS=int32(*_u16(a,uint32(int32(uint32(s)>>10)&4194302)+uint32(_consts[242])))
bQ=int32(uint32(s)>>4)&126+gS<<1+26129888
R:gT=int32(*_u16(a,uint32(bQ)))
gU=int32(*_u16(a,uint32(gT<<3+s&31<<1)+uint32(_consts[243])))
dQ= *_i32(a,uint32(gU<<2)+uint32(_consts[244]))
dR=dQ&1023
bR=dQ&4095
if uint32(bR)<1024{aV=dR
goto u
}
if uint32(bR)<2048{goto cR
}
if uint32(bR)<3072{goto cS
}
gV=int32(*_u16(a,uint32(dR<<1)+uint32(_consts[245])))
aV=gV
u:ai=aV
v:if 22<uint32(ai){L=ah
goto Q
}
if int32(1)<<(uint(ai)%32)&5373952==0{L=ah
goto Q
}
f=h
c:dS=y+1
if dS!=e{h=f
y=dS
goto cL
}
goto cb
cM:if z!=885{goto cT
}
if y<dx{goto cU
}
cV:gH= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gH|8192
f=h
goto c
cW:if uint32((z-1523)&65535)<=1{goto cX
}
if uint32(z)<1632{f=h
goto c
}
if uint32(z)<=1641{goto cY
}
if uint32(z)<1776{f=h
goto c
}
dK=1
if 0<=h{f=dK
goto c
}
gP= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gP|16384
f=dK
goto c
cT:if z!=183{goto cW
}
if y==0{goto w
}
gz=int32(*_u16(a,uint32(K-2)))
if gz!=108{goto w
}
if dx<=y{goto w
}
gA=int32(*_u16(a,uint32(K)+2))
if gA==108{f=h
goto c
}
w:gB= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gB|8192
f=h
goto c
cU: *_i32(a,uint32(E)+12)=0
ad=int32(*_u16(a,uint32(K)+2))
if ad&64512!=55296{q=ad
goto x
}
dy=y+2
if dy==e{q=ad
goto x
}
dz=int32(*_u16(a,uint32(c+dy<<1)))
if dz&64512!=56320{q=ad
goto x
}
q=ad<<10+dz-56613888
x:bJ=E+12
dA= -1
if bJ==0{aR=dA
goto y
}
gC= *_i32(a,uint32(bJ))
if 0<gC{aR=dA
goto y
}
if 1114112<=uint32(q){goto cZ
}
if uint32(q)<=55295{bK=int32(uint32(q)>>4)&268435454+26129888
goto S
}
if uint32(q)<56320{goto c0
}
dB=0
c1:if uint32(q)<=65535{bK=int32(uint32(q)>>4)&268435454+dB+26129888
goto S
}
gD=int32(*_u16(a,uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[242])))
bK=int32(uint32(q)>>4)&126+gD<<1+26129888
S:gE=int32(*_u16(a,uint32(bK)))
gF=int32(*_u16(a,uint32(gE<<3+q&31<<1)+uint32(_consts[243])))
dC= *_i32(a,uint32(gF<<2)+uint32(_consts[244]))
dD=dC&1023
bL=dC&4095
if uint32(bL)<1024{aR=dD
goto y
}
if uint32(bL)<2048{goto c2
}
if uint32(bL)<3072{goto c3
}
gG=int32(*_u16(a,uint32(dD<<1)+uint32(_consts[245])))
aR=gG
y:aS=aR
z:if aS==14{f=h
goto c
}
goto cV
cZ: *_i32(a,uint32(bJ))=1
aS= -1
goto z
c0:dB=640
goto c1
c2:aS=0
goto z
c3:aS=1
goto z
cX:if y!=0{goto c4
}
c5:gN= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gN|8192
f=h
goto c
c4: *_i32(a,uint32(E)+8)=0
ae=int32(*_u16(a,uint32(K-2)))
if y==1{r=ae
goto A
}
if ae&64512!=56320{r=ae
goto A
}
dE=int32(*_u16(a,uint32(K-4)))
if dE&64512!=55296{r=ae
goto A
}
r=ae+dE<<10-56613888
A:bM=E+8
dF= -1
if bM==0{aT=dF
goto B
}
gI= *_i32(a,uint32(bM))
if 0<gI{aT=dF
goto B
}
if 1114112<=uint32(r){goto c6
}
if uint32(r)<=55295{bN=int32(uint32(r)>>4)&268435454+26129888
goto T
}
if uint32(r)<56320{goto c7
}
dG=0
c8:if uint32(r)<=65535{bN=int32(uint32(r)>>4)&268435454+dG+26129888
goto T
}
gJ=int32(*_u16(a,uint32(int32(uint32(r)>>10)&4194302)+uint32(_consts[242])))
bN=int32(uint32(r)>>4)&126+gJ<<1+26129888
T:gK=int32(*_u16(a,uint32(bN)))
gL=int32(*_u16(a,uint32(gK<<3+r&31<<1)+uint32(_consts[243])))
dH= *_i32(a,uint32(gL<<2)+uint32(_consts[244]))
dI=dH&1023
bO=dH&4095
if uint32(bO)<1024{aT=dI
goto B
}
if uint32(bO)<2048{goto c9
}
if uint32(bO)<3072{goto da
}
gM=int32(*_u16(a,uint32(dI<<1)+uint32(_consts[245])))
aT=gM
B:aU=aT
C:if aU==19{f=h
goto c
}
goto c5
c6: *_i32(a,uint32(bM))=1
aU= -1
goto C
c7:dG=640
goto c8
c9:aU=0
goto C
da:aU=1
goto C
cY:dJ= -1
if h<=0{f=dJ
goto c
}
gO= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gO|16384
f=dJ
goto c
cN:gQ= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gQ|8192
f=h
goto c
cO: *_i32(a,uint32(bP))=1
ai= -1
goto v
cP:dP=640
goto cQ
cR:ai=0
goto v
cS:ai=1
goto v
cc:if!(t<64){gW= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=gW|2
g=t
d=b
goto b
}
g=t
d=b
goto b
cd:gX=2
*_u16(a,uint32(b)+16)=uint16(gX)
*_i32(a,uint32(b)+12)=26254004
bS=Fn35525(m,b+12,63)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if bS==0{goto db
}
*_i64(a,uint32(bS))=12666567232716920
*_i32(a,uint32(b)+76)=0
gZ= *_i32(a,uint32(b)+24)
g0=int32(*_u16(a,uint32(b)+16))
if g0&2!=0{goto dc
}
dT=gZ-4
dd:dU=Fn35853(m,c,e,bS+8,dT,b+76)
a=m.M
g1= *_i32(a,uint32(b)+76)
if g1==15{goto de
}
bU=dU
df:aj=b+12
N=bU+4
if N< -1{goto U
}
aZ=int32(*_u16(a,uint32(aj)+4))
if aZ&16==0{goto U
}
g8= *_i32(a,uint32(aj)+12)
dZ=aZ&2
if dZ!=0{goto dg
}
ak=g8
dh:if N== -1{goto di
}
if N<ak{goto dj
}
d0=ak
dk:a1=d0
dl:if a1<=1023{goto dm
}
*_i32(a,uint32(aj)+8)=a1
d1=aZ| -32
dn:hb=d1&65519
*_u16(a,uint32(aj)+4)=uint16(hb)
U:d2= *_i32(a,uint32(b)+76)
if 0<d2{goto do
}
if 60<=bU{goto dp
}
dq:a2=b+12
d3=0
hd= *_i32(a,uint32(l6))
if d3<hd{bX=d3
goto V
}
if a2==l1{d7=N
goto dr
}
d4=0
he= *_i32(a,uint32(a2)+8)
d5=int32(*_i16(a,uint32(a2)+4))
if d5<d4{goto ds
}
d6=d5>>5
dt:hf=Fn35558(m,l1,l2,t,a2,d4,d6)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
hh=int32(*_u8(a,uint32(l1)+4))
if hh&1==0{bX=N
goto V
}
*_i32(a,uint32(l6))=7
bX=0
V:d7=bX
dr:a3=d7
D:hi=Fn35521(m,b+12)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
g=a3
d=b
goto b
db: *_i32(a,uint32(l6))=7
a3=t
goto D
dc:dT=25
goto dd
de: *_i32(a,uint32(b)+76)=0
aW=b+12
dV=4
aX=int32(*_u16(a,uint32(aW)+4))
if aX&16==0{goto du
}
g2= *_i32(a,uint32(aW)+12)
if aX&2!=0{goto dv
}
bT=g2
dw:if dV<bT{goto dx
}
aY=bT
dy:if aY<=1023{goto dz
}
*_i32(a,uint32(aW)+8)=aY
dW=aX| -32
dA:g3=dW&65519
*_u16(a,uint32(aW)+4)=uint16(g3)
du:dX=Fn35525(m,b+12,dU+4)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if dX==0{goto dB
}
g5= *_i32(a,uint32(b)+24)
g6=int32(*_u16(a,uint32(b)+16))
if g6&2!=0{goto dC
}
dY=g5-4
dD:g7=Fn35853(m,c,e,dX+8,dY,b+76)
a=m.M
bU=g7
goto df
dv:bT=29
goto dw
dx:aY=dV
goto dy
dz:dW=aX&31|aY<<5
goto dA
dB: *_i32(a,uint32(l6))=7
a3=t
goto D
dC:dY=25
goto dD
dg:ak=29
goto dh
di:g9= *_i32(a,uint32(aj)+16)
if dZ!=0{goto dE
}
al=g9
dF:if ak<=0{bW=al
goto W
}
a0=al
dG:ha=int32(*_u16(a,uint32(a0)))
if ha==0{bW=a0
goto W
}
bV=a0+2
if uint32(bV)<uint32(al+ak<<1){a0=bV
goto dG
}
bW=bV
W:a1=(bW-al)>>1
goto dl
dE:al=b+18
goto dF
dj:d0=N
goto dk
dm:d1=aZ&31|a1<<5
goto dn
do: *_i32(a,uint32(l6))=d2
a3=t
goto D
dp:hc= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=hc|2
goto dq
ds:d6=he
goto dt
bG:g=e
d=b
goto b
bH:eb=ho
goto bI
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
