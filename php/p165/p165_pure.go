//go:build !arm64 && !amd64

package p165
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p164"
"math"
"unsafe"
)
func Fn225(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e0,ai,bC,aK,aL,e1,e2,aj,e3,e4,e5,c,e6,e7,y,e8 int32
var e9,fa,fb,fc,fd,bD,fe,bE,ff,fg,b,fh,bF,fi,fj,fk int32
var ak,fl,e,fm,n,o,bG,al,bH,fn,bI,bJ,bK,bL,bM,bN int32
var aM,fo,bO,bP,aN,bQ,bR,bS,aO,z,fp,fq,p,q,bT,am int32
var bU,fr,bV,bW,bX,bY,bZ,b0,aP,fs,b1,b2,aQ,b3,b4,b5 int32
var aR,A,ft,fu,fv,d,fw,j,b6,fx,b7,fy,fz int32
var b8,aS,b9,aT,aU,ca,an,fA,fB,fC,fD,fE,aV,B,cb,cc int64
var cd,ce,cf,cg,ch,ci,cj,ck,cl,fF,fG,fH,fI,fJ,r,fK int64
var cm,aW,cn,co,ao,cp,cq,fL,C,fM,cr,aX,cs,ct,D,cu int64
var cv,fN,cw,fO,E,cx,cy,aY,cz,cA,cB,ap,aZ,cC,cD,cE int64
var F,fP,cF,a0,cG,cH,aq,cI,cJ,fQ,ar,fR,a1,cK,cL,G int64
var cM,cN,fS,cO,cP,fT,as,a2,cQ,H,I,cR,a3,cS,cT,cU int64
var cV,at,a4,a5,cW,cX,a6,J,cY,a7,cZ,c0,c1,a8,f,a9 int64
var g,fU,fV,ba,fW,fX,c2,fY,K,c3,k,bb,fZ,f0,f1,s int64
var c4,c5,c6,bc,t,au,c7,c8,c9,L,av,aw,da,db,N,dc int64
var dd,bd,ax,de,df,O,P,u,Q,be,dg,dh,di,ay,dj,dk int64
var dl,dm,bf,dn,do,R,f2,f3,dp,f4,bg,dq,f5,f6,dr,ds int64
var dt,du,dv,dw,f7,dx,dy,f8,S,f9,dz,bh,dA,dB,az,dC int64
var dD,ga,T,gb,dE,bi,dF,dG,U,dH,dI,gc,dJ,gd,V,dK int64
var dL,bj,dM,dN,dO,aA,bk,dP,dQ,dR,W,ge,dS,bl,dT,dU int64
var aB,dV,dW,gf,aC,gg,bm,dX,dY,X,dZ,d0,gh,d1,d2,gi int64
var aD,bn,d3,Y,Z,d4,bo,d5,d6,d7,d8,aE,bp,bq,d9,ea int64
var br,aa,eb,bs,ec,ed,ee,bt,h,bu,i,gj,gk,bv,gl,gm int64
var ef,gn,ab,eg,l,bw,gp,gq,gr,v,eh,ei,ej,bx,w,aF int64
var ek,el,em,ac,aG,aH,en,eo,ad,ep,eq,by,aI,er,es,ae int64
var af,x,ag,bz,et,eu,ev,aJ,ew,ex,ey,ez,bA,eA,eB,ah int64
var gs,gt,eC,gu,bB,eD,gv,gw,eE,eF,eG,eH,eI,eJ,gx,eK int64
var eL,gy,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ int64
_=fa
e0=m.G0
ai=e0-16
m.G0=ai
bC= *_i32(a,uint32(l0))
aK=bC-8
aL= *_i32(a,uint32(aK))
if aL==0{goto o
}
aj= *_i32(a,uint32(l1))
e3=int32(*_u8(a,uint32(aj-8)))
if e3==0{goto p
}
c= *_i32(a,uint32(aj-16))
e6= *_i32(a,uint32(c)+96)
if e6==0{goto q
}
r:if l2!=0{goto s
}
bE=0
Fn10898(m,bE,2,8725541,bE)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
b:m.G0=ai+16
return
o:e1= *_i32(a,uint32(bC)+16)
Fn195(m,e1)
a=m.M
e2=m.ExcPending
if e2==0{goto b
}
a:return
p:e4= *_i32(a,uint32(aj)+16)
Fn195(m,e4)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto b
t:fg= *_i32(a,uint32(aj-12))
if fg==2{goto u
}
d=Fn371(m,aL)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
j= *_i32(a,uint32(c)+68)
b6=0
base.MemoryFill(m,d+72,b6,int32(104))
*_i32(a,uint32(d)+204)=b6
*_i32(a,uint32(d)+196)=1
eM= *_i64(a,uint32(c))
if j!=0{goto v
}
eN=0-eM
w: *_i64(a,uint32(d)+72)=eN
eO= *_i64(a,uint32(c)+8)
if j!=0{goto x
}
eP=0-eO
y: *_i64(a,uint32(d)+80)=eP
eQ= *_i64(a,uint32(c)+16)
if j!=0{goto z
}
eR=0-eQ
A: *_i64(a,uint32(d)+88)=eR
eS= *_i64(a,uint32(c)+24)
if j!=0{goto B
}
eT=0-eS
C: *_i64(a,uint32(d)+96)=eT
eU= *_i64(a,uint32(c)+32)
if j!=0{goto D
}
eV=0-eU
E: *_i64(a,uint32(d)+104)=eV
eW= *_i64(a,uint32(c)+40)
if j!=0{goto F
}
eX=0-eW
G: *_i64(a,uint32(d)+112)=eX
eY= *_i64(a,uint32(c)+48)
if j!=0{goto H
}
eZ=0-eY
I: *_i64(a,uint32(d)+120)=eZ
Fn387(m,d,0)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
Fn390(m,d)
a=m.M
*_i32(a,uint32(d)+196)=0
b7=d
J:fy= *_i32(a,uint32(aK))
Fn369(m,fy)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
*_i32(a,uint32(aK))=b7
goto b
q:e7= *_i32(a,uint32(c)+100)
if e7==0{goto t
}
goto r
s:y=Fn12010(m)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
*_i32(a,uint32(ai))=y+20
e9= *(*int32)(unsafe.Add(a,_consts[0]))
fa=Fn11991(m,e9,0,8725535,ai)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc=int32(*_u8(a,uint32(y)+4))
if fc&64!=0{goto b
}
fd= *_i32(a,uint32(y))
bD=fd-1
*_i32(a,uint32(y))=bD
if bD!=0{goto b
}
Fn11415(m,y)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
goto b
u:b=Fn371(m,aL)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
bF=0
*_i32(a,uint32(b)+204)=bF
*_i32(a,uint32(b)+196)=1
fi= *_i32(a,uint32(c)+96)
if fi==bF{goto K
}
L:base.MemoryCopy(m,b+72,c,int32(104))
Fn387(m,b,0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
Fn390(m,b)
a=m.M
M:ft= *_i32(a,uint32(b)+216)
if ft==3{goto N
}
O: *_i32(a,uint32(b)+196)=0
b7=b
goto J
P:ak= *_i32(a,uint32(c)+68)
base.MemoryFill(m,b+72,int32(0),int32(104))
b8= *_i64(a,uint32(c))
if ak!=0{goto Q
}
aS=0-b8
R: *_i64(a,uint32(b)+72)=aS
b9= *_i64(a,uint32(c)+8)
if ak!=0{goto S
}
aT=0-b9
T: *_i64(a,uint32(b)+80)=aT
aU= *_i64(a,uint32(c)+16)
if ak!=0{goto U
}
ca=0-aU
V: *_i64(a,uint32(b)+88)=ca
if aS|(aU|aT)!=0{goto W
}
X:if ak!=0{goto Y
}
an=1
Z:fA= *_i64(a,uint32(c)+48)
if fA==0{goto aa
}
e=Fn374(m,c)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
aV= *_i64(a,uint32(e)+40)
B= *_i64(a,uint32(e)+48)
if B<0{goto ab
}
if uint64(B)<1000000{cl=aV
goto ac
}
cg=1000000
ch=base.I64_div_u_s(B,cg)
ci=aV+ch
*_i64(a,uint32(e)+40)=ci
cj=ci
ck=B-ch*cg
ad: *_i64(a,uint32(e)+48)=ck
cl=cj
ac:fF= *_i64(a,uint32(e)+24)
fG= *_i64(a,uint32(e)+32)
fH= *_i64(a,uint32(b)+176)
*_i64(a,uint32(b)+176)=fH-(fG*60+fF*3600+cl)*an
Fn390(m,b)
a=m.M
fI= *_i64(a,uint32(b)+48)
fJ= *_i64(a,uint32(e)+48)
r=fI-fJ*an
*_i64(a,uint32(b)+48)=r
if r== -9999999{goto i
}
if r<0{goto ae
}
ao=r
af:if ao<1000000{goto i
}
cp=1000000
cq=base.I64_div_u_s(ao,cp)
fL= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+40)=cq+fL
*_i64(a,uint32(b)+48)=ao-cq*cp
i:C= *_i64(a,uint32(b)+40)
if C== -9999999{goto e
}
if C<0{goto ag
}
D=C
ah:if 60<=D{goto ai
}
if D== -9999999{goto e
}
fO= *_i64(a,uint32(b)+32)
E=fO
aj:cx= *_i64(a,uint32(b)+24)
if E<0{goto ak
}
ap=E
aZ=cx
al:if 60<=ap{goto am
}
F=aZ
an:if F<0{goto ao
}
aq=F
ap:if aq<24{goto e
}
cI=24
cJ=base.I64_div_u_s(aq,cI)
fQ= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=cJ+fQ
*_i64(a,uint32(b)+24)=aq-cJ*cI
e:ar= *_i64(a,uint32(b)+8)
if ar<=0{goto aq
}
G=ar
ar:if 13<=G{goto as
}
fT= *_i64(a,uint32(b))
as=G
a2=fT
at:n=b+8
o=b+16
cQ= *_i64(a,uint32(b)+16)
if base.B2i32(a2==1970)&base.B2i32(as==1)==0{goto au
}
dm=cQ-1
bf=dm+719468
if bf<0{goto av
}
dn=bf
aw:do=base.I64_div_s(dn,int64(146097))
R=do*-146097+bf
f2=base.I64_div_u_s(R,int64(36524))
f3=base.I64_div_u_s(R,int64(146096))
dp=1460
f4=base.I64_div_u_s(R,dp)
bg=f2+R-(f3+f4)
dq=base.I64_div_u_s(bg,int64(365))
*_i64(a,uint32(b))=dq+do*400
f5=base.I64_div_u_s(bg,dp)
f6=base.I64_div_u_s(bg,int64(36500))
dr=R-f5+f6+dq*-365
ds=5
dt=2
du=dr*ds+dt
dv=153
dw=base.I64_div_u_s(du,dv)
f7=base.I64_div_u_s(dw*dv+dt,ds)
*_i64(a,uint32(o))=dr-f7+1
if uint64(du)<1530{goto ax
}
dx= -9
ay:dy=dx+dw
*_i64(a,uint32(n))=dy
f8= *_i64(a,uint32(b))
*_i64(a,uint32(b))=f8+base.I64_extend_i32_u(base.B2i32(dy<3))
az:Fn387(m,b,0)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
Fn373(m,e)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
aA:S= *_i64(a,uint32(b)+48)
if S== -9999999{goto j
}
if S<0{goto aB
}
az=S
aC:if az<1000000{goto j
}
dC=1000000
dD=base.I64_div_u_s(az,dC)
ga= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+40)=dD+ga
*_i64(a,uint32(b)+48)=az-dD*dC
j:T= *_i64(a,uint32(b)+40)
if T== -9999999{goto f
}
if T<0{goto aD
}
U=T
aE:if 60<=U{goto aF
}
if U== -9999999{goto f
}
gd= *_i64(a,uint32(b)+32)
V=gd
aG:dK= *_i64(a,uint32(b)+24)
if V<0{goto aH
}
aA=V
bk=dK
aI:if 60<=aA{goto aJ
}
W=bk
aK:if W<0{goto aL
}
aB=W
aM:if aB<24{goto f
}
dV=24
dW=base.I64_div_u_s(aB,dV)
gf= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=dW+gf
*_i64(a,uint32(b)+24)=aB-dW*dV
f:aC= *_i64(a,uint32(b)+8)
if aC<=0{goto aN
}
X=aC
aO:if 13<=X{goto aP
}
gi= *_i64(a,uint32(b))
aD=X
bn=gi
aQ:p=b+8
q=b+16
d3= *_i64(a,uint32(b)+16)
if base.B2i32(bn==1970)&base.B2i32(aD==1)==0{goto aR
}
ez=d3-1
bA=ez+719468
if bA<0{goto aS
}
eA=bA
aT:eB=base.I64_div_s(eA,int64(146097))
ah=eB*-146097+bA
gs=base.I64_div_u_s(ah,int64(36524))
gt=base.I64_div_u_s(ah,int64(146096))
eC=1460
gu=base.I64_div_u_s(ah,eC)
bB=gs+ah-(gt+gu)
eD=base.I64_div_u_s(bB,int64(365))
*_i64(a,uint32(b))=eD+eB*400
gv=base.I64_div_u_s(bB,eC)
gw=base.I64_div_u_s(bB,int64(36500))
eE=ah-gv+gw+eD*-365
eF=5
eG=2
eH=eE*eF+eG
eI=153
eJ=base.I64_div_u_s(eH,eI)
gx=base.I64_div_u_s(eJ*eI+eG,eF)
*_i64(a,uint32(q))=eE-gx+1
if uint64(eH)<1530{goto aU
}
eK= -9
aV:eL=eK+eJ
*_i64(a,uint32(p))=eL
gy= *_i64(a,uint32(b))
*_i64(a,uint32(b))=gy+base.I64_extend_i32_u(base.B2i32(eL<3))
aW:goto M
K:fj= *_i32(a,uint32(c)+100)
if fj==0{goto P
}
goto L
Q:aS=b8
goto R
S:aT=b9
goto T
U:ca=aU
goto V
W:Fn387(m,b,0)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
goto X
Y:an= -1
goto Z
aa:fB= *_i64(a,uint32(c)+24)
fC= *_i64(a,uint32(c)+32)
fD= *_i64(a,uint32(c)+40)
fE= *_i64(a,uint32(b)+176)
*_i64(a,uint32(b)+176)=fE-(fC*60+fB*3600+fD)*an
Fn390(m,b)
a=m.M
goto aA
ab:cb= -1
cc=B^cb
cd=1000000
ce=base.I64_div_u_s(cc,cd)
cf=aV+(ce^cb)
*_i64(a,uint32(e)+40)=cf
cj=cf
ck=ce*cd-cc+999999
goto ad
ae:fK= *_i64(a,uint32(b)+40)
cm= -1
aW=1000000
cn=base.I64_div_u_s(r^cm,aW)
*_i64(a,uint32(b)+40)=fK+(cn^cm)
co=r+cn*aW+aW
*_i64(a,uint32(b)+48)=co
ao=co
goto af
ag:fM= *_i64(a,uint32(b)+32)
cr= -1
aX=60
cs=base.I64_div_u_s(C^cr,aX)
*_i64(a,uint32(b)+32)=fM+(cs^cr)
ct=C+cs*aX+aX
*_i64(a,uint32(b)+40)=ct
D=ct
goto ah
ai:cu=60
cv=base.I64_div_u_s(D,cu)
fN= *_i64(a,uint32(b)+32)
cw=cv+fN
*_i64(a,uint32(b)+32)=cw
*_i64(a,uint32(b)+40)=D-cv*cu
E=cw
goto aj
ak:cy= -1
aY=60
cz=base.I64_div_u_s(E^cy,aY)
cA=cx+(cz^cy)
*_i64(a,uint32(b)+24)=cA
cB=E+cz*aY+aY
*_i64(a,uint32(b)+32)=cB
ap=cB
aZ=cA
goto al
am:cC=60
cD=base.I64_div_u_s(ap,cC)
cE=aZ+cD
*_i64(a,uint32(b)+24)=cE
*_i64(a,uint32(b)+32)=ap-cD*cC
F=cE
goto an
ao:fP= *_i64(a,uint32(b)+16)
cF= -1
a0=24
cG=base.I64_div_u_s(F^cF,a0)
*_i64(a,uint32(b)+16)=fP+(cG^cF)
cH=F+cG*a0+a0
*_i64(a,uint32(b)+24)=cH
aq=cH
goto ap
aq:fR= *_i64(a,uint32(b))
a1=12
cK=base.I64_div_s(0-ar,a1)
*_i64(a,uint32(b))=fR+(cK^ -1)
cL=ar+cK*a1+a1
*_i64(a,uint32(b)+8)=cL
G=cL
goto ar
as:cM=12
cN=base.I64_div_u_s(G,cM)
fS= *_i64(a,uint32(b))
cO=cN+fS
*_i64(a,uint32(b))=cO
cP=G-cN*cM
*_i64(a,uint32(b)+8)=cP
as=cP
a2=cO
goto at
au:H=as
I=cQ
cR=as
a3=a2
aX:if uint64(I-146097)<=18446744073709259422{goto aY
}
at=I
a4=a3
aZ:if H<=0{goto a0
}
J=H
cY=cR
a7=a4
a1:if 13<=J{goto a2
}
f=J
a9=cY
g=a7
a3:if g&3!=0{al=10237328
goto k
}
fU=base.I64_rem_s(g,int64(100))
if fU!=0{al=10237264
goto k
}
fV=base.I64_rem_s(g,int64(400))
if fV==0{goto a4
}
bG=10237328
a5:al=bG
k:if 0<at{goto a6
}
if f<=0{Q=a9
goto a7
}
bH=base.I32_wrap_i64(f)
fn=base.B2i32(f==1)
if f==1{goto a8
}
bI=bH-1
a9:ba=g-base.I64_extend_i32_u(fn)
if ba&3==0{goto ba
}
bM=10237328
bb:c2=f-1
*_i64(a,uint32(n))=c2
fY=int64(*_i32(a,uint32(bM+bI<<2)))
K=at+fY
*_i64(a,uint32(o))=K
if K<=0{goto bc
}
c6=K
bc=c2
bd:t=bc
au=c6
c7=bc
bQ=1
be:bR=base.I32_wrap_i64(t)
c8=int64(*_i32(a,uint32(al+bR<<2)))
if au<=c8{O=t
P=au
u=c7
z=bQ
goto c
}
c9=t+1
*_i64(a,uint32(n))=c9
L=au-c8
*_i64(a,uint32(o))=L
bS=1
if L<=0{bd=L
ax=c9
goto g
}
if 11<t{de=L
goto bf
}
av=t
aw=L
aO=al+bR<<2+4
bg:da=int64(*_i32(a,uint32(aO)))
if aw<=da{goto bh
}
db=av+2
*_i64(a,uint32(n))=db
N=aw-da
*_i64(a,uint32(o))=N
if N<=0{bd=N
ax=db
goto g
}
dc=av+1
if dc<=11{av=dc
aw=N
aO=aO+4
goto bg
}
de=N
bf:df=13
O=df
P=de
u=df
z=bS
c:if z!=0{H=O
I=P
cR=u
a3=g
goto aX
}
Q=u
a7:if Q<=0{goto bi
}
ay=Q
dj=g
bj:if 13<=ay{goto bk
}
bl:goto az
aY:cS=146097
cT=base.I64_div_s(I,cS)
cU=I-cT*cS
*_i64(a,uint32(b)+16)=cU
cV=a3+cT*400
*_i64(a,uint32(b))=cV
at=cU
a4=cV
goto aZ
a0:a5=12
cW=base.I64_div_s(0-H,a5)
cX=a4+(cW^ -1)
*_i64(a,uint32(b))=cX
a6=H+cW*a5+a5
*_i64(a,uint32(b)+8)=a6
J=a6
cY=a6
a7=cX
goto a1
a2:cZ=12
c0=base.I64_div_u_s(J,cZ)
c1=a7+c0
*_i64(a,uint32(b))=c1
a8=J-c0*cZ
*_i64(a,uint32(b)+8)=a8
f=a8
a9=a8
g=c1
goto a3
a4:bG=10237264
goto a5
g:O=ax
P=bd
u=ax
z=bS
goto c
bh:bd=aw
ax=av+1
goto g
bm: *_i64(a,uint32(o))=s
*_i64(a,uint32(n))=c5+1
dd=0
O=dd
P=s
u=dd
z=bN
goto c
a6:t=f
au=at
c7=a9
bQ=0
goto be
a8:bI=12
goto a9
ba:bJ=10237264
fW=base.I64_rem_s(ba,int64(400))
if fW==0{goto bn
}
bK=10237328
bo:fX=base.I64_rem_s(ba,int64(100))
if fX!=0{goto bp
}
bL=bK
bq:bM=bL
goto bb
bn:bK=bJ
goto bo
bp:bL=bJ
goto bq
bc:bN=1
if f==1{goto br
}
c3=K
k=f-2
aM=bH-2
bs:fo=base.B2i32(k==0)
if k==0{goto bt
}
bO=aM
bu:bb=g-base.I64_extend_i32_u(fo)
if bb&3==0{goto bv
}
bw:aN=10237328
l:f1=int64(*_i32(a,uint32(aN+bO<<2)))
s=c3+f1
if s<=0{goto bx
}
*_i64(a,uint32(n))=k
*_i64(a,uint32(o))=s
c6=s
bc=k
goto bd
br:O=0
P=K
u=0
z=bN
goto c
bt:bO=12
goto bu
bv:fZ=base.I64_rem_s(bb,int64(400))
bP=10237264
f0=base.I64_rem_s(bb,int64(100))
if f0!=0{aN=bP
goto l
}
if fZ==0{aN=bP
goto l
}
goto bw
bx:c4=1
c5=k-c4
if k+c4<2{goto bm
}
c3=s
k=c5
aM=aM-1
goto bs
bi:be=12
dg=base.I64_div_s(0-Q,be)
dh=g+(dg^ -1)
*_i64(a,uint32(b))=dh
di=Q+dg*be+be
*_i64(a,uint32(b)+8)=di
ay=di
dj=dh
goto bj
bk:dk=12
dl=base.I64_div_u_s(ay,dk)
*_i64(a,uint32(b))=dj+dl
*_i64(a,uint32(b)+8)=ay-dl*dk
goto bl
av:dn=dm+573372
goto aw
ax:dx=3
goto ay
aB:f9= *_i64(a,uint32(b)+40)
dz= -1
bh=1000000
dA=base.I64_div_u_s(S^dz,bh)
*_i64(a,uint32(b)+40)=f9+(dA^dz)
dB=S+dA*bh+bh
*_i64(a,uint32(b)+48)=dB
az=dB
goto aC
aD:gb= *_i64(a,uint32(b)+32)
dE= -1
bi=60
dF=base.I64_div_u_s(T^dE,bi)
*_i64(a,uint32(b)+32)=gb+(dF^dE)
dG=T+dF*bi+bi
*_i64(a,uint32(b)+40)=dG
U=dG
goto aE
aF:dH=60
dI=base.I64_div_u_s(U,dH)
gc= *_i64(a,uint32(b)+32)
dJ=dI+gc
*_i64(a,uint32(b)+32)=dJ
*_i64(a,uint32(b)+40)=U-dI*dH
V=dJ
goto aG
aH:dL= -1
bj=60
dM=base.I64_div_u_s(V^dL,bj)
dN=dK+(dM^dL)
*_i64(a,uint32(b)+24)=dN
dO=V+dM*bj+bj
*_i64(a,uint32(b)+32)=dO
aA=dO
bk=dN
goto aI
aJ:dP=60
dQ=base.I64_div_u_s(aA,dP)
dR=bk+dQ
*_i64(a,uint32(b)+24)=dR
*_i64(a,uint32(b)+32)=aA-dQ*dP
W=dR
goto aK
aL:ge= *_i64(a,uint32(b)+16)
dS= -1
bl=24
dT=base.I64_div_u_s(W^dS,bl)
*_i64(a,uint32(b)+16)=ge+(dT^dS)
dU=W+dT*bl+bl
*_i64(a,uint32(b)+24)=dU
aB=dU
goto aM
aN:gg= *_i64(a,uint32(b))
bm=12
dX=base.I64_div_s(0-aC,bm)
*_i64(a,uint32(b))=gg+(dX^ -1)
dY=aC+dX*bm+bm
*_i64(a,uint32(b)+8)=dY
X=dY
goto aO
aP:dZ=12
d0=base.I64_div_u_s(X,dZ)
gh= *_i64(a,uint32(b))
d1=d0+gh
*_i64(a,uint32(b))=d1
d2=X-d0*dZ
*_i64(a,uint32(b)+8)=d2
aD=d2
bn=d1
goto aQ
aR:Y=aD
Z=d3
d4=aD
bo=bn
by:if uint64(Z-146097)<=18446744073709259422{goto bz
}
aE=Z
bp=bo
bA:if Y<=0{goto bB
}
aa=Y
eb=d4
bs=bp
bC:if 13<=aa{goto bD
}
h=aa
bu=eb
i=bs
bE:if i&3!=0{am=10237328
goto m
}
gj=base.I64_rem_s(i,int64(100))
if gj!=0{am=10237264
goto m
}
gk=base.I64_rem_s(i,int64(400))
if gk==0{goto bF
}
bT=10237328
bG:am=bT
m:if 0<aE{goto bH
}
if h<=0{ag=bu
goto bI
}
bU=base.I32_wrap_i64(h)
fr=base.B2i32(h==1)
if h==1{goto bJ
}
bV=bU-1
bK:bv=i-base.I64_extend_i32_u(fr)
if bv&3==0{goto bL
}
bZ=10237328
bM:ef=h-1
*_i64(a,uint32(p))=ef
gn=int64(*_i32(a,uint32(bZ+bV<<2)))
ab=aE+gn
*_i64(a,uint32(q))=ab
if ab<=0{goto bN
}
ej=ab
bx=ef
bO:w=bx
aF=ej
ek=bx
b3=1
bP:b4=base.I32_wrap_i64(w)
el=int64(*_i32(a,uint32(am+b4<<2)))
if aF<=el{ae=w
af=aF
x=ek
A=b3
goto d
}
em=w+1
*_i64(a,uint32(p))=em
ac=aF-el
*_i64(a,uint32(q))=ac
b5=1
if ac<=0{by=ac
aI=em
goto h
}
if 11<w{er=ac
goto bQ
}
aG=w
aH=ac
aR=am+b4<<2+4
bR:en=int64(*_i32(a,uint32(aR)))
if aH<=en{goto bS
}
eo=aG+2
*_i64(a,uint32(p))=eo
ad=aH-en
*_i64(a,uint32(q))=ad
if ad<=0{by=ad
aI=eo
goto h
}
ep=aG+1
if ep<=11{aG=ep
aH=ad
aR=aR+4
goto bR
}
er=ad
bQ:es=13
ae=es
af=er
x=es
A=b5
d:if A!=0{Y=ae
Z=af
d4=x
bo=i
goto by
}
ag=x
bI:if ag<=0{goto bT
}
aJ=ag
ew=i
bU:if 13<=aJ{goto bV
}
bW:goto aW
bz:d5=146097
d6=base.I64_div_s(Z,d5)
d7=Z-d6*d5
*_i64(a,uint32(b)+16)=d7
d8=bo+d6*400
*_i64(a,uint32(b))=d8
aE=d7
bp=d8
goto bA
bB:bq=12
d9=base.I64_div_s(0-Y,bq)
ea=bp+(d9^ -1)
*_i64(a,uint32(b))=ea
br=Y+d9*bq+bq
*_i64(a,uint32(b)+8)=br
aa=br
eb=br
bs=ea
goto bC
bD:ec=12
ed=base.I64_div_u_s(aa,ec)
ee=bs+ed
*_i64(a,uint32(b))=ee
bt=aa-ed*ec
*_i64(a,uint32(b)+8)=bt
h=bt
bu=bt
i=ee
goto bE
bF:bT=10237264
goto bG
h:ae=aI
af=by
x=aI
A=b5
goto d
bS:by=aH
aI=aG+1
goto h
bX: *_i64(a,uint32(q))=v
*_i64(a,uint32(p))=ei+1
eq=0
ae=eq
af=v
x=eq
A=b0
goto d
bH:w=h
aF=aE
ek=bu
b3=0
goto bP
bJ:bV=12
goto bK
bL:bW=10237264
gl=base.I64_rem_s(bv,int64(400))
if gl==0{goto bY
}
bX=10237328
bZ:gm=base.I64_rem_s(bv,int64(100))
if gm!=0{goto b0
}
bY=bX
b1:bZ=bY
goto bM
bY:bX=bW
goto bZ
b0:bY=bW
goto b1
bN:b0=1
if h==1{goto b2
}
eg=ab
l=h-2
aP=bU-2
b3:fs=base.B2i32(l==0)
if l==0{goto b4
}
b1=aP
b5:bw=i-base.I64_extend_i32_u(fs)
if bw&3==0{goto b6
}
b7:aQ=10237328
n:gr=int64(*_i32(a,uint32(aQ+b1<<2)))
v=eg+gr
if v<=0{goto b8
}
*_i64(a,uint32(p))=l
*_i64(a,uint32(q))=v
ej=v
bx=l
goto bO
b2:ae=0
af=ab
x=0
A=b0
goto d
b4:b1=12
goto b5
b6:gp=base.I64_rem_s(bw,int64(400))
b2=10237264
gq=base.I64_rem_s(bw,int64(100))
if gq!=0{aQ=b2
goto n
}
if gp==0{aQ=b2
goto n
}
goto b7
b8:eh=1
ei=l-eh
if l+eh<2{goto bX
}
eg=v
l=ei
aP=aP-1
goto b3
bT:bz=12
et=base.I64_div_s(0-ag,bz)
eu=i+(et^ -1)
*_i64(a,uint32(b))=eu
ev=ag+et*bz+bz
*_i64(a,uint32(b)+8)=ev
aJ=ev
ew=eu
goto bU
bV:ex=12
ey=base.I64_div_u_s(aJ,ex)
*_i64(a,uint32(b))=ew+ey
*_i64(a,uint32(b)+8)=aJ-ey*ex
goto bW
aS:eA=ez+573372
goto aT
aU:eK=3
goto aV
N:fu= *_i32(a,uint32(b)+64)
Fn393(m,b,fu)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto O
v:eN=eM
goto w
x:eP=eO
goto y
z:eR=eQ
goto A
B:eT=eS
goto C
D:eV=eU
goto E
F:eX=eW
goto G
H:eZ=eY
goto I
}
func Fn2365(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var ab,e,j,ac,ad,f,A,B,ae,C,D,E,F,G,af,k int32
var l,n,H,I,ag,ah,ai,J,aj,o,K,L,N,O,ak,p int32
var P,al,q,am,an,ao,Q,r,s,R,S,T,t,ap,aq,ar int32
var c,g,h,as,u,at,au,av,U,V,i,W,aw,v,ax,ay int32
var az,X,w,d,Y,x,Z,aa,y,aA,aB,aC,b int32
var z int64
ab=m.G0
e=ab-16
m.G0=e
j= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(j)+16)
if l2==0{goto e
}
ad= *_i32(a,uint32(l2))
f=Fn13251(m,ad,8643260,9)
a=m.M
if f==0{goto e
}
A=int32(*_u8(a,uint32(f)+8))
if A==10{goto l
}
C=f
D=A
m:E=0
if D&255!=6{r=E
s=E
goto c
}
F=1
G= *_i32(a,uint32(C))
af= *_i32(a,uint32(G)+16)
if af==F{goto n
}
k=0
l= *(*int32)(unsafe.Add(a,_consts[1]))
if l==k{p=k
goto f
}
n= *_i32(a,uint32(l)+12)
H=int32(*_u8(a,uint32(n)))
if H==1{O=n
goto g
}
I= *_i32(a,uint32(l))
ag=int32(*_u8(a,uint32(I)+24))
if ag&252==204{goto o
}
o=n
K=H
p:switch K-1{case 0:O=o
goto g
case 1:goto q
default:p=k
}
f:P=p
r: *_i32(a,uint32(e))=P
Fn13880(m,8840899,e)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
q=0
am= *(*int32)(unsafe.Add(a,_consts[2]))
if am!=0{b=q
goto a
}
if l1&268435456!=0{goto s
}
Fn13803(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if l1&134217728!=0{goto t
}
*_i32(a,uint32(l0)+8)=2
b=q
a:m.G0=e+16
return b
c:switch ac-14{case 0:c=4
g=46
h=3
goto d
default:case 3:goto u
}
v:t=0
ap= *(*int32)(unsafe.Add(a,_consts[2]))
if ap!=0{b=t
goto a
}
if l1&268435456!=0{goto w
}
Fn13803(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if l1&134217728!=0{goto x
}
*_i32(a,uint32(l0)+8)=2
b=t
goto a
e:Q=0
r=Q
s=Q
goto c
l:B= *_i32(a,uint32(f))
ae=int32(*_u8(a,uint32(B)+16))
C=B+8
D=ae
goto m
n:r=F
s=G+20
goto c
g:ak= *_i32(a,uint32(O)+8)
p=ak+20
goto f
q:L= *_i32(a,uint32(o)+8)
if L!=0{goto y
}
N=8749315
z:P=N
goto r
o:ah= *(*int32)(unsafe.Add(a,_consts[3]))
ai= *_i32(a,uint32(I)+16)
J= *_i32(a,uint32(ah+ai<<2))
aj=int32(*_u8(a,uint32(J)))
o=J
K=aj
goto p
y:N=L+20
goto z
b:return 0
s:Fn13803(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
t: *_i32(a,uint32(l0)+8)=1
b=q
goto a
d:if r==0{goto h
}
as=int32(*_i8(a,uint32(s)))
if g==as{goto h
}
u=0
at= *(*int32)(unsafe.Add(a,_consts[2]))
if at!=0{b=u
goto a
}
if l1&268435456!=0{goto A
}
Fn13803(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if l1&134217728!=0{goto B
}
*_i32(a,uint32(l0)+8)=2
b=u
goto a
C:c=S
g=58
h=R
goto d
u:R=6
S=2
T=int32(*_u8(a,uint32(j)+22))
switch T-45{case 0:c=S
g=T
h=R
goto d
default:goto v
case 13:goto C
}
w:Fn13803(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
x: *_i32(a,uint32(l0)+8)=1
b=t
goto a
h:U=j+20
V=1
i=0
D:W=i*(c|V)
if uint32(h-V)<=uint32(i){goto i
}
aw=int32(*_i8(a,uint32(W+(U+c))))
if g==aw{goto i
}
v=0
ax= *(*int32)(unsafe.Add(a,_consts[2]))
if ax!=0{b=v
goto a
}
if l1&268435456!=0{goto E
}
Fn13803(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if l1&134217728!=0{goto F
}
*_i32(a,uint32(l0)+8)=2
b=v
goto a
A:Fn13803(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
B: *_i32(a,uint32(l0)+8)=1
b=u
goto a
G:y=0
aA= *(*int32)(unsafe.Add(a,_consts[2]))
if aA!=0{b=y
goto a
}
if l1&268435456!=0{goto H
}
Fn13803(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if l1&134217728!=0{goto I
}
*_i32(a,uint32(l0)+8)=2
b=y
goto a
i:X=W+U
w=X
z=0
J:d=int32(*_u8(a,uint32(w)))
Y=d-48
if uint32(Y&255)<10{x=Y
goto j
}
if uint32((d-97)&255)<=5{goto K
}
if 5<uint32((d-65)&255){goto k
}
x=d-55
j:if 1152921504606846975<uint64(z){goto k
}
Z=w+1
if uint32(Z)<uint32(X+c){w=Z
z=base.I64_extend_i32_u(x)&255+z<<4
goto J
}
aa=i+1
if aa!=h{i=aa
goto D
}
b=0
goto a
E:Fn13803(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
F: *_i32(a,uint32(l0)+8)=1
b=v
goto a
k:goto G
K:x=d-87
goto j
H:Fn13803(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
I: *_i32(a,uint32(l0)+8)=1
b=y
goto a
}
func Fn2449(m*base.Module,l0 int32,l1 int32){a:=m.M
var aJ,b,aK,X,aL,i,aM,j,e,aN,aO,k,aP,Y,aQ,v int32
var w,Z,aa,ab,l,ac,n,ad,aR,x,aS,aT,aU,y,aV,aW int32
var aX,ae,aY,z,aZ,a0,a1,af,a2,A,a3,a4,a5,ag,a6,B int32
var a7,a8,a9,ah,ba,C,bb,bc,bd,ai,be,bf,bg,D,aj,E int32
var F,ak,c,bh,d,o,al,bi,f,am,p,an,bj,g,ao,G int32
var H,ap,I,J,K,L,N,aq,ar,as,at,au,O,h,q,P int32
var Q,r,s,av int32
var bk,bl,bm,bn,bo,aw,t,R,ax,ay,az,aA,aB,S,aC,u int64
var T,U,V,W,aD,aE,aF,aG,aH,aI int64
aJ=m.G0
b=aJ-48
m.G0=b
aK= *_i32(a,uint32(l0)+28)
if aK!=6{goto n
}
j=l0+48
e= *(*int32)(unsafe.Add(a,_consts[4]))
aN=int32(*_u8(a,uint32(l0)+56))
if aN==8{goto o
}
x=e
p:if x==0{goto q
}
aT= *_i32(a,uint32(x)+4)
Fn11503(m,3,1,aT+20,0,j)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=b+48
return
n:X=6
Fn11502(m,X,X)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
aM=m.ExcPending
if aM==0{goto b
}
a:return
e:y=l0- -64
aV=int32(*_u8(a,uint32(l0)+72))
if aV==4{goto r
}
aW=Fn11526(m,y,b+40,2)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto h
}
ae=0
Fn11503(m,9,2,ae,ae,y)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
o:if e==0{goto e
}
aO= *_i32(a,uint32(j))
k= *_i32(a,uint32(aO)+16)
if k==e{goto e
}
aP=int32(*_u8(a,uint32(e)+16))
if aP&1!=0{goto s
}
ab=k
t:l= *_i32(a,uint32(ab)+8)
ac=base.B2i32(l==e)
if l==e{n=ac
goto f
}
if l!=0{ab=l
goto t
}
n=ac
f:ad=n
u:if ad!=0{goto e
}
aR= *(*int32)(unsafe.Add(a,_consts[4]))
x=aR
goto p
s:Y= *_i32(a,uint32(k)+312)
if Y==0{goto v
}
aQ= *_i32(a,uint32(k)+328)
v=aQ
w=Y-1
w:Z= *_i32(a,uint32(v))
aa=base.B2i32(Z==e)
if Z==e{n=aa
goto f
}
if w!=0{v=v+4
w=w-1
goto w
}
n=aa
goto f
v:ad=0
goto u
q:Fn11503(m,9,1,0,18,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
h:z=l0+80
aZ=int32(*_u8(a,uint32(l0)+88))
if aZ==4{goto x
}
a0=Fn11526(m,z,b+32,3)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{goto i
}
af=0
Fn11503(m,9,3,af,af,z)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
r:bk= *_i64(a,uint32(y))
*_i64(a,uint32(b)+40)=bk
goto h
i:A=l0+96
a3=int32(*_u8(a,uint32(l0)+104))
if a3==4{goto y
}
a4=Fn11526(m,A,b+24,4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto j
}
ag=0
Fn11503(m,9,4,ag,ag,A)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
x:bl= *_i64(a,uint32(z))
*_i64(a,uint32(b)+32)=bl
goto i
j:B=l0+112
a7=int32(*_u8(a,uint32(l0)+120))
if a7==4{goto z
}
a8=Fn11526(m,B,b+16,5)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto k
}
ah=0
Fn11503(m,9,5,ah,ah,B)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
y:bm= *_i64(a,uint32(A))
*_i64(a,uint32(b)+24)=bm
goto j
k:C=l0+128
bb=int32(*_u8(a,uint32(l0)+136))
if bb==4{goto A
}
bc=Fn11526(m,C,b+8,6)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto l
}
ai=0
Fn11503(m,9,6,ai,ai,C)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
z:bn= *_i64(a,uint32(B))
*_i64(a,uint32(b)+16)=bn
goto k
l:aw= *_i64(a,uint32(b)+24)
if 2147483648<=uint64(aw){goto B
}
bg= *_i32(a,uint32(j))
D= *_i32(a,uint32(bg-8))
aj= *_i32(a,uint32(b)+40)
E= *_i32(a,uint32(b)+32)
F= *_i32(a,uint32(b)+8)
ak=1
c=base.I32_wrap_i64(aw)>>(uint(ak)%32)
bh= *_i32(a,uint32(b)+16)
d=bh>>(uint(ak)%32)
o=0
if c|d|d<o{goto C
}
if c==0{f=o
goto c
}
if d==0{f=o
goto c
}
if d==0{f=o
goto c
}
al=base.I32_div_u_s(int32(2147483647),d)
if al<c{f=1
goto c
}
bi=base.I32_div_u_s(al,d)
f=base.B2i32(bi<c)
c:am=f
D:if am!=0{goto g
}
p=0
if d|c|c<p{goto E
}
if d==0{g=p
goto d
}
if c==0{g=p
goto d
}
if c==0{g=p
goto d
}
an=base.I32_div_u_s(int32(2147483647),c)
if an<d{g=1
goto d
}
bj=base.I32_div_u_s(an,c)
g=base.B2i32(bj<d)
d:ao=g
F:if ao!=0{goto g
}
t=base.I64_extend_i32_s(c)
R=t+base.I64_extend_i32_s(aj)
G=aj-c
ax=base.I64_extend_i32_s(G)
if ax<=R{goto G
}
H:if c<=0{goto g
}
aA=base.I64_extend_i32_s(d)
aB=aA*aA
S=1
aC=aB*t
ap= -2
I=E
u=aC
J=G
K=E
L=c
T=aC<<(uint(S)%64)
U=0
N=base.I32_wrap_i64(R)
I:if u<=0{goto J
}
aq=1
ar=I-aq
as=K+aq
V=U+t*t<<(uint(S)%64)
W=u-V
if 0<W{h=ar
aG=W
q=J
P=as
Q=L
aH=T
aI=V
r=N
goto K
}
at=ar
aD=W
au=as
aE=V
L:O=1
aF=T-aB<<(uint(S)%64)
h=at
aG=aD+aF
q=J+O
P=au
Q=L-O
aH=aF
aI=aE
r=N-O
K:if h==ap{goto m
}
if r<q{goto m
}
s=q
M:Fn2721(m,D,s,P,F)
a=m.M
Fn2721(m,D,s,h,F)
a=m.M
av=s+1
if r+1!=av{s=av
goto M
}
m:if 0<Q{ap=h
I=h
u=aG
J=q
K=P
L=Q
T=aH
U=aI
N=r
goto I
}
g: *_i32(a,uint32(l1)+8)=3
goto b
A:bo= *_i64(a,uint32(C))
*_i64(a,uint32(b)+8)=bo
goto l
B: *_i32(a,uint32(b))=2147483647
Fn11511(m,4,9102204,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
C:am=1
goto D
E:ao=1
goto F
G:H=G
ay=ax-1
N:Fn2721(m,D,H,E,F)
a=m.M
az=ay+1
if az<R{H=H+1
ay=az
goto N
}
goto H
J:at=I
aD=u
au=K
aE=U
goto L
}
func Fn2923(m*base.Module,l0 int32,l1 int32){a:=m.M
var aV,b,F,G,H,I,aW,aX,ax,J,f,K,k,L,l,N int32
var ay,O,n,P,o,Q,p,R,g,S,aY,az,aZ,a0,aA,a1 int32
var a2,a3,aB,aC,aD,T,c,U,q,V,aE,W,r,X,s,Y int32
var t,Z,h,aa,u,ab,a4,ac,a5,aF,a6,a7,aG,a8,a9,ba int32
var bb,aH,aI,aJ,ad,d,ae,v,af,w,ag,aK,ah,x,ai,y int32
var aj,z,ak,i,al,bc,am,bd,aL,be,bf,aM,bg,bh,bi,bj int32
var aN,aO,aP,an,e,ao,A,ap,aQ,aq,B,ar,C,as,j,at int32
var D,au,E,av,bk,aw,bl,aR,bm,bn,aS,bo,bp,bq,br,aT int32
var aU int32
var bs,bt,bu,bv,bw,bx,by int64
aV=m.G0
b=aV+ -64
m.G0=b
F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=aW
bs= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(b)+4)=bs
bt= *_i64(a,uint32(l1)+12)
*_i64(a,uint32(b)+12)=bt
bu= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(b)+20)=bu
bv= *_i64(a,uint32(l1)+28)
*_i64(a,uint32(b)+28)=bv
bw= *_i64(a,uint32(l1)+36)
*_i64(a,uint32(b)+36)=bw
bx= *_i64(a,uint32(l1)+44)
*_i64(a,uint32(b)+44)=bx
by= *_i64(a,uint32(l1)+52)
*_i64(a,uint32(b)+52)=by
aX= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b)+60)=aX
J=I
K= -16
L=F
N=G
O=I
P=F
Q=H
R=H
S=G
ax=J
f=K
k=L
l=N
ay=O
n=P
o=Q
p=R
g=S
for{aY=int32(*_u8(a,uint32(f)+uint32(_consts[5])))
az=2
aZ= *_i32(a,uint32(b+aY<<(uint(az)%32)))
a0=int32(*_u8(a,uint32(f)+uint32(_consts[6])))
aA=base.I32_rotl(aZ+(ay+(n^(l^p))),a0)
a1=int32(*_u8(a,uint32(f)+uint32(_consts[7])))
a2= *_i32(a,uint32(b+a1<<(uint(az)%32)))
a3=int32(*_u8(a,uint32(f)+uint32(_consts[8])))
aB=base.I32_rotl(a2+(ax+(k&(o^g)^g))+1352829926,a3)
aC=f+1
if aC!=0{J=k
K=aC
L=g
N=p
O=n
P=l
Q=aB
R=aA
S=o
ax=J
f=K
k=L
l=N
ay=O
n=P
o=Q
p=R
g=S
continue
}
break
break
}
T=k
U=16
V=g
W=n
X=aB
Y=aA
Z=p
aa=l
ab=o
aD=T
c=U
q=V
aE=W
r=X
s=Y
t=Z
h=aa
u=ab
for{a4=int32(*_u8(a,uint32(c)+uint32(_consts[9])))
ac=2
a5= *_i32(a,uint32(b+a4<<(uint(ac)%32)))
aF=int32(uint32(c)>>(uint(ac)%32))&1073741820
a6= *_i32(a,uint32(aF)+uint32(_consts[10]))
a7=int32(*_u8(a,uint32(c)+uint32(_consts[11])))
aG=base.I32_rotl(a5+(aD+(q^(r|(u^-1))))+a6,a7)
a8= *_i32(a,uint32(aF)+uint32(_consts[12]))
a9=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
ba= *_i32(a,uint32(b+a9<<(uint(ac)%32)))
bb=int32(*_u8(a,uint32(c)+uint32(_consts[14])))
aH=base.I32_rotl(a8+(ba+(aE+(s&(t^h)^h))),bb)
aI=c+1
if aI!=32{T=q
U=aI
V=u
W=h
X=aG
Y=aH
Z=s
aa=t
ab=r
aD=T
c=U
q=V
aE=W
r=X
s=Y
t=Z
h=aa
u=ab
continue
}
break
break
}
ad=q
ae=32
af=r
ag=s
ah=h
ai=t
aj=aG
ak=aH
al=u
aJ=ad
d=ae
v=af
w=ag
aK=ah
x=ai
y=aj
z=ak
i=al
for{bc=int32(*_u8(a,uint32(d)+uint32(_consts[9])))
am=2
bd= *_i32(a,uint32(b+bc<<(uint(am)%32)))
aL=int32(uint32(d)>>(uint(am)%32))&1073741820
be= *_i32(a,uint32(aL)+uint32(_consts[10]))
bf=int32(*_u8(a,uint32(d)+uint32(_consts[11])))
aM=base.I32_rotl(bd+(aJ+(y&(v^i)^i))+be,bf)
bg= *_i32(a,uint32(aL)+uint32(_consts[12]))
bh=int32(*_u8(a,uint32(d)+uint32(_consts[13])))
bi= *_i32(a,uint32(b+bh<<(uint(am)%32)))
bj=int32(*_u8(a,uint32(d)+uint32(_consts[14])))
aN=base.I32_rotl(bg+(bi+(aK+(x^(z|(w^-1))))),bj)
aO=d+1
if aO!=48{ad=i
ae=aO
af=y
ag=z
ah=x
ai=w
aj=aM
ak=aN
al=v
aJ=ad
d=ae
v=af
w=ag
aK=ah
x=ai
y=aj
z=ak
i=al
continue
}
break
break
}
an=i
ao=48
ap=v
aq=x
ar=aM
as=aN
at=z
au=y
av=w
aP=an
e=ao
A=ap
aQ=aq
B=ar
C=as
j=at
D=au
E=av
for{bk=int32(*_u8(a,uint32(e)+uint32(_consts[9])))
aw=2
bl= *_i32(a,uint32(b+bk<<(uint(aw)%32)))
aR=int32(uint32(e)>>(uint(aw)%32))&1073741820
bm= *_i32(a,uint32(aR)+uint32(_consts[10]))
bn=int32(*_u8(a,uint32(e)+uint32(_consts[11])))
aS=base.I32_rotl(bl+(aP+(A^(D^B)))+bm,bn)
bo= *_i32(a,uint32(aR)+uint32(_consts[12]))
bp=int32(*_u8(a,uint32(e)+uint32(_consts[13])))
bq= *_i32(a,uint32(b+bp<<(uint(aw)%32)))
br=int32(*_u8(a,uint32(e)+uint32(_consts[14])))
aT=base.I32_rotl(bo+(bq+(aQ+(E&(C^j)^j))),br)
aU=e+1
if aU!=64{an=A
ao=aU
ap=D
aq=E
ar=aS
as=aT
at=C
au=B
av=j
aP=an
e=ao
A=ap
aQ=aq
B=ar
C=as
j=at
D=au
E=av
continue
}
break
break
}
*_i32(a,uint32(l0)+12)=aT+I+B
*_i32(a,uint32(l0)+8)=E+F+aS
*_i32(a,uint32(l0)+4)=j+G+A
*_i32(a,uint32(l0))=C+H+D
base.MemoryFill(m,b,int32(0),int32(64))
m.G0=b- -64
return
}
func Fn3567(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,X,b,Y,z,A,Z,u,aa,ab,B,C,ac,s,v,ad int32
var D,ae,af,E,F,G,H,I,J,K,ag,w,ah,L,ai,N int32
var aj,x,ak,al,O,am,an,g,ao,d,ap,aq,ar,as,at,au int32
var av,aw,P,h,ax,c,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var p,aI,Q,aJ,aK,aL,aM,aN,e,aO,aP,aQ,aR,aS,aT,aU int32
var aV,R,i,aW,aX,aY,aZ,a0,a1,r,a2,l,a3,S,q,a4 int32
var a5,a6,a7,a8,j,n,a9,t,ba,bb,bc,bd,T,be,bf,bg int32
var bh,bi,bj,bk,U,f,bl,bm,bn,bo,bp,bq,br,bs,V,k int32
var bt int32
var bu,y,W int64
_,_,_,_=aK,aM,a0,bc
o=0
X=m.G0
b=X-96
m.G0=b
*_i32(a,uint32(b)+92)=o
*_i32(a,uint32(b)+88)=o
*_i64(a,uint32(b)+80)=0
Fn3096(m,o)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z= *_i32(a,uint32(l0)+28)
if uint32(z-3)<=4294967293{goto l
}
u=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa==6{goto m
}
B=1
C=Fn11520(m,u,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if C!=0{s=C
goto i
}
E=u
F=B
G=4
n:H=9
I=E
J=G
K=F
o:Fn11503(m,H,K,0,J,I)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=b+96
return
a:return
g:w= *_i32(a,uint32(l0)+16)
Fn3096(m,w-16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
L=w-8
ai= *_i32(a,uint32(L))
if ai==0{goto p
}
x= *_i32(a,uint32(s)+16)
if x<0{goto q
}
al=int32(*_u8(a,uint32(s)+20))
if al==91{goto r
}
s:Fn11511(m,1,8709362,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
l:A=1
Fn11502(m,A,2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
H=A
I=o
J=o
K=o
goto o
i:if z==1{goto g
}
v=l0- -64
ad=int32(*_u8(a,uint32(l0)+72))
if ad==4{goto t
}
D=2
ae=Fn11526(m,v,b+80,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto g
}
E=v
F=D
G=0
goto n
m:ab= *_i32(a,uint32(u))
s=ab
goto i
t:bu= *_i64(a,uint32(v))
*_i64(a,uint32(b)+80)=bu
goto g
p:N=0
Fn13876(m,N,8664634,N)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
q: *_i32(a,uint32(b))=2147483647
Fn11511(m,1,8837299,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
u:g=w-12
Fn3088(m,b+92,b+88,O,x,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d= *_i32(a,uint32(g))
if 0<d{goto v
}
c=Fn34278(m,152)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if c!=0{goto w
}
x:W= *_i64(a,uint32(b)+80)
if int32(base.Ui32(int32(171))>>(uint(base.I32_wrap_i64(W))%32))&base.B2i32(uint64(W)<8)==0{goto y
}
aE= *_i32(a,uint32(b)+92)
aF= *_i32(a,uint32(b)+88)
aG= *_i32(a,uint32(b)+80)
aH=m.G0
p=aH-80
m.G0=p
if g==0{goto h
}
aI= *_i32(a,uint32(g))
if 0<aI{goto h
}
if c==0{goto z
}
Q=Fn35508(m,p+16,aE,aF)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i64(a,uint32(p)+8)= -4294967296
*_i32(a,uint32(p)+4)=25935596
aK=Fn35475(m,c,Q,p+4,aG,0,g)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn35521(m,Q)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
h:m.G0=p+80
e= *_i32(a,uint32(g))
if 0<e{goto A
}
a0=Fn35449(m,c)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
r= *_i32(a,uint32(L))
a2= *_i32(a,uint32(g))
if a2<=0{goto B
}
C:n=0
j:if n!=0{goto D
}
E:Fn35720(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+92)
Fn11415(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
U= *_i32(a,uint32(g))
if U<=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[15]))=U
f= *_i32(a,uint32(g))
if uint32(f)<=31{goto F
}
if uint32(f+128)<=8{goto G
}
if uint32(f-65536)<=34{goto H
}
if uint32(f-65792)<=32{goto I
}
if uint32(f-66048)<=13{goto J
}
if uint32(f-66304)<=21{goto K
}
if uint32(f-66560)<=8{goto L
}
if f&-2==66816{goto M
}
V=9160398
N:k=V
c: *_i32(a,uint32(b)+36)=k
*_i32(a,uint32(b)+32)=f
Fn10898(m,0,2,8634750,b+32)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
r:O=s+20
am=int32(*_u8(a,uint32(O+x-1)))
if am==93{goto u
}
goto s
v:if uint32(d)<=31{goto O
}
if uint32(d+128)<=8{goto P
}
if uint32(d-65536)<=34{goto Q
}
if uint32(d-65792)<=32{goto R
}
if uint32(d-66048)<=13{goto S
}
if uint32(d-66304)<=21{goto T
}
if uint32(d-66560)<=8{goto U
}
if d&-2==66816{goto V
}
P=9160398
W:h=P
d: *_i32(a,uint32(b)+68)=h
*_i32(a,uint32(b)+64)=d
Fn11511(m,1,8634705,b- -64)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
O:ap= *_i32(a,uint32(d<<2)+uint32(_consts[16]))
h=ap
goto d
P:aq= *_i32(a,uint32(d<<2)+uint32(_consts[17]))
h=aq
goto d
Q:ar= *_i32(a,uint32(d<<2)+uint32(_consts[18]))
h=ar
goto d
R:as= *_i32(a,uint32(d<<2)+uint32(_consts[19]))
h=as
goto d
S:at= *_i32(a,uint32(d<<2)+uint32(_consts[20]))
h=at
goto d
T:au= *_i32(a,uint32(d<<2)+uint32(_consts[21]))
h=au
goto d
U:av= *_i32(a,uint32(d<<2)+uint32(_consts[22]))
h=av
goto d
V:aw= *_i32(a,uint32(d<<2)+uint32(_consts[23]))
P=aw
goto W
w:y=0
*_i64(a,uint32(c)+24)=y
az=0
*_u8(a,uint32(c)+20)=uint8(az)
*_i64(a,uint32(c)+12)=4294967321
*_i64(a,uint32(c)+32)=y
*_i64(a,uint32(c)+40)=y
*_i64(a,uint32(c)+48)=4785074604081152
*_i32(a,uint32(c)+8)=c+52
*_i32(a,uint32(c)+4)=26253776
*_i32(a,uint32(c))=26253720
goto x
y: *_i32(a,uint32(b)+16)=9549936
Fn11511(m,2,8635152,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn35720(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+92)
Fn11415(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
z: *_i32(a,uint32(g))=1
goto h
A:if uint32(e)<=31{goto X
}
if uint32(e+128)<=8{goto Y
}
if uint32(e-65536)<=34{goto Z
}
if uint32(e-65792)<=32{goto aa
}
if uint32(e-66048)<=13{goto ab
}
if uint32(e-66304)<=21{goto ac
}
if uint32(e-66560)<=8{goto ad
}
if e&-2==66816{goto ae
}
R=9160398
af:i=R
e: *_i32(a,uint32(b)+52)=i
*_i32(a,uint32(b)+48)=e
Fn11511(m,1,8634640,b+48)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn35720(m,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+92)
Fn11415(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
X:aO= *_i32(a,uint32(e<<2)+uint32(_consts[16]))
i=aO
goto e
Y:aP= *_i32(a,uint32(e<<2)+uint32(_consts[17]))
i=aP
goto e
Z:aQ= *_i32(a,uint32(e<<2)+uint32(_consts[18]))
i=aQ
goto e
aa:aR= *_i32(a,uint32(e<<2)+uint32(_consts[19]))
i=aR
goto e
ab:aS= *_i32(a,uint32(e<<2)+uint32(_consts[20]))
i=aS
goto e
ac:aT= *_i32(a,uint32(e<<2)+uint32(_consts[21]))
i=aT
goto e
ad:aU= *_i32(a,uint32(e<<2)+uint32(_consts[22]))
i=aU
goto e
ae:aV= *_i32(a,uint32(e<<2)+uint32(_consts[23]))
R=aV
goto af
B:if r==0{goto ag
}
l=3
a3= *_i32(a,uint32(r)+4)
if a3!=944111087{j=l
goto f
}
S= *_i32(a,uint32(r)+12)
if S==0{n=r
goto j
}
q= *_i32(a,uint32(S))
if q==0{j=l
goto f
}
a4= *_i32(a,uint32(q))
if a4!=944111087{j=l
goto f
}
a5=int32(*_u8(a,uint32(q)+4))
if a5!=2{j=l
goto f
}
a6=int32(*_u8(a,uint32(q)+5))
if a6!=0{j=l
goto f
}
a7=int32(*_u8(a,uint32(q)+6))
if a7!=0{j=l
goto f
}
a8=int32(*_u8(a,uint32(q)+7))
if a8==0{n=r
goto j
}
j=l
f: *_i32(a,uint32(g))=j
goto C
ag:j=1
goto f
D:a9=int32(*_u8(a,uint32(c)+20))
if a9&1!=0{goto ah
}
t=Fn35418(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if t!=0{goto ai
}
aj: *_i32(a,uint32(g))=7
k:goto E
ah: *_i32(a,uint32(g))=1
goto k
ak:bc=Fn35455(m,t)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
T= *_i32(a,uint32(n)+16)
if T!=0{goto al
}
am: *_i32(a,uint32(n)+16)=t
bh= *_i32(a,uint32(n)+8)
*_i32(a,uint32(n)+8)=bh|64
goto k
ai:bb=int32(*_u8(a,uint32(t)+20))
if bb&1==0{goto ak
}
goto aj
al:be=Fn35414(m,T)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn33742(m,be)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto am
F:bl= *_i32(a,uint32(f<<2)+uint32(_consts[16]))
k=bl
goto c
G:bm= *_i32(a,uint32(f<<2)+uint32(_consts[17]))
k=bm
goto c
H:bn= *_i32(a,uint32(f<<2)+uint32(_consts[18]))
k=bn
goto c
I:bo= *_i32(a,uint32(f<<2)+uint32(_consts[19]))
k=bo
goto c
J:bp= *_i32(a,uint32(f<<2)+uint32(_consts[20]))
k=bp
goto c
K:bq= *_i32(a,uint32(f<<2)+uint32(_consts[21]))
k=bq
goto c
L:br= *_i32(a,uint32(f<<2)+uint32(_consts[22]))
k=br
goto c
M:bs= *_i32(a,uint32(f<<2)+uint32(_consts[23]))
V=bs
goto N
}
func Fn4243(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,N,O,o,P,p,y,j,Q,R,S,q,T,U,V,z int32
var W,X,c,Y,Z,aa,A,k,ab,ac,ad,ae,B,r,s,C int32
var l,af,t,ag,u,i,D,E,ah,ai,aj,v,ak,al,am,F int32
var an,ao,d,ap,aq,ar,as,G,at,au,av,aw,w,H,n,ax int32
var ay,az,x,aA,aB,aC,I,aD,aE,e,aF,aG,aH,J,K,b int32
var aI int32
var f,aJ,g,h,aK int64
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
m.G0=O-32
o=int32(*_u8(a,uint32(l1)))
P= *_i32(a,uint32(o<<2)+uint32(_consts[24]))
if P!=255{goto e
}
if o!=0{goto f
}
ae=int32(*_u8(a,uint32(l0)+128))
if ae!=1{goto c
}
B= *_i32(a,uint32(l0)+72)
r= *_i32(a,uint32(l0)+68)
if uint32(B)<uint32(r+2){goto g
}
t=r
h:ag=12092
*_u16(a,uint32(t))=uint16(ag)
u=t+2
*_i32(a,uint32(l0)+68)=u
i= *_i32(a,uint32(l0)+32)
D= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(i)+4)=D
E= *_i32(a,uint32(l0)+64)
if u!=E{goto i
}
G=D
j:at= *_i32(a,uint32(l0)+44)
Fn3912(m,at,G,11)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b=l2
b:aI=m.G0
m.G0=aI+32
return b
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l0))=3151
p= *_i32(a,uint32(l0)+64)
y= *_i32(a,uint32(l0)+68)
if p!=y{goto k
}
A=p
l: *_i32(a,uint32(l0)+68)=A
k= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(k))=l1
aJ= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(k)+8)=aJ
ab= *_i32(a,uint32(k)+44)
*_i32(a,uint32(k)+44)=ab|1
b=l1
goto b
k:j= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(j)+40)=2
*_i32(a,uint32(j)+20)=y
*_i32(a,uint32(j)+16)=p
Q=int32(*_u8(a,uint32(l0)+120))
if Q&16==0{goto m
}
q=j
n:T=int32(*_u8(a,uint32(q)+44))
if T&1!=0{goto o
}
z=q
p:W= *_i32(a,uint32(l0)+12)
X= *_i32(a,uint32(l0)+8)
c=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,l0,z,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto q
}
f=0
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
aa= *_i32(a,uint32(l0)+64)
A=aa
goto l
m:Fn4163(m,l0)
a=m.M
R=m.ExcPending
if R==0{S= *_i32(a,uint32(l0)+32)
q=S
goto n
}
a:return 0
o:Fn4164(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+32)
z=V
goto p
q:Z= *_i32(a,uint32(l0)+124)
if Z==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
r: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
c: *_i32(a,uint32(l0))=3153
av= *_i32(a,uint32(l0)+44)
Fn3912(m,av,l1,20)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
w= *_i32(a,uint32(l0)+64)
H= *_i32(a,uint32(l0)+68)
if w!=H{goto s
}
J=w
t: *_i32(a,uint32(l0)+68)=J
K= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(K))=l1
aK= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(K)+8)=aK
b=l1
goto b
f:if o!=62{goto c
}
*_i32(a,uint32(l0))=3149
ac= *_i32(a,uint32(l0)+44)
Fn3912(m,ac,l1,25)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b=l1+1
goto b
g:s= *_i32(a,uint32(l0)+64)
C=B-s+4098
l=Fn4328(m,s,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0)+64)=l
if l==0{goto r
}
*_i32(a,uint32(l0)+72)=l+C
t=l+(r-s)
goto h
i: *_i32(a,uint32(i)+20)=u
*_i32(a,uint32(i)+16)=E
*_i32(a,uint32(i)+40)=2
ah=int32(*_u8(a,uint32(l0)+120))
if ah&16==0{goto u
}
v=i
v:ak=int32(*_u8(a,uint32(v)+44))
if ak&1!=0{goto w
}
F=v
x:an= *_i32(a,uint32(l0)+12)
ao= *_i32(a,uint32(l0)+8)
d=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,l0,F,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto y
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
ar= *_i32(a,uint32(l0)+32)
as= *_i32(a,uint32(ar)+4)
G=as
goto j
u:Fn4163(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+32)
v=aj
goto v
w:Fn4164(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+32)
F=am
goto x
y:aq= *_i32(a,uint32(l0)+124)
if aq==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
s:n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(n)+40)=2
*_i32(a,uint32(n)+20)=H
*_i32(a,uint32(n)+16)=w
ax=int32(*_u8(a,uint32(l0)+120))
if ax&16==0{goto z
}
x=n
A:aA=int32(*_u8(a,uint32(x)+44))
if aA&1!=0{goto B
}
I=x
C:aD= *_i32(a,uint32(l0)+12)
aE= *_i32(a,uint32(l0)+8)
e=m.T0[aE].(func(*base.Module,int32,int32,int32)int32)(m,l0,I,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto D
}
h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
aH= *_i32(a,uint32(l0)+64)
J=aH
goto t
z:Fn4163(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0)+32)
x=az
goto A
B:Fn4164(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+32)
I=aC
goto C
D:aG= *_i32(a,uint32(l0)+124)
if aG==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
}
func Fn4555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,l,n,D,E,F,G,H,I,v,al,am,J,K,w,x int32
var y,L,d,e,h,b,N,an,o,p,O,ao,q,r,P,Q int32
var R,S,T,U,z,ap,aq,V,W,A,ar,s,t,X,Y,Z int32
var aa,ab,ac,B,as,at,ad,ae,C,af,c,ag,ah,ai,u,aj int32
var f,g,ak,i,j int32
k=l1<<1
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(l-n)<uint32(k){goto j
}
w=n
x=l
k:if l1==0{i=w
j=x
goto d
}
y=l0
L=l1
d=w
e=k-2
h=x
l:b= *_i32(a,uint32(y))
if uint32(b)<=1119{goto m
}
if uint32(b+-8192)<=4351{o=b<<1+22589024
goto f
}
if uint32(b-19968)<=20991{o=b<<1+22574176
goto f
}
N= *(*int32)(unsafe.Add(a,_consts[25]))
if uint32(b)<uint32(N){goto g
}
an= *(*int32)(unsafe.Add(a,_consts[26]))
if uint32(an)<=uint32(b){goto g
}
o=(b-N)<<1+22656096
f:p=int32(*_u16(a,uint32(o)))
if p!=0{goto n
}
g:if b<=65292{goto o
}
switch b-65504{case 0:goto p
case 1:goto q
case 2:goto r
default:}
if b==65293{goto s
}
if b!=65340{goto e
}
c=8512
a:ah=c
ai=129
u=c&127
t:if ah&256!=0{goto u
}
aj=u+126
v: *_u8(a,uint32(d)+1)=uint8(aj)
*_u8(a,uint32(d))=uint8(ai)
f=d+2
g=h
b:ak=L-1
if ak!=0{y=y+4
L=ak
d=f
e=e-2
h=g
goto l
}
i=f
j=g
d: *_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=i
return
j:D= *_i32(a,uint32(l2)+24)
E=1
F=l-D-20
G=int32(uint32(F)>>(uint(E)%32))
if uint32(k)<uint32(G){goto w
}
H=k
x:I=H+F
v=Fn11479(m,D,E,I,21)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
if v==0{i=n
j=l
goto d
}
am= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=v
J=20
K=v+J
w=K+(n-am)-J
x=I+K
goto k
w:H=G
goto x
c:return
y:if uint32(C)<24320{goto z
}
ag=177
A:ah=A
ai=int32(uint32(int32(uint32(C)>>8)+511)>>1)+ag
u=A&255
goto t
s:c=8541
goto a
h: *_u8(a,uint32(d))=uint8(af)
f=d+1
g=h
goto b
B:C=p&65535
if 255<uint32(C){goto y
}
af=p
goto h
i:c=8497
goto a
n:A=p&65535
if uint32(A)<32896{goto B
}
*_i32(a,uint32(l2)+4)=h
*_i32(a,uint32(l2))=d
Fn4757(m,b,3342,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
s= *_i32(a,uint32(l2)+4)
t= *_i32(a,uint32(l2))
if uint32(e)<=uint32(s-t){f=t
g=s
goto b
}
X= *_i32(a,uint32(l2)+24)
Y=1
Z=s-X-20
aa=int32(uint32(Z)>>(uint(Y)%32))
if uint32(e)<uint32(aa){goto C
}
ab=e
D:ac=ab+Z
B=Fn11479(m,X,Y,ac,21)
a=m.M
as=m.ExcPending
if as!=0{goto c
}
if B==0{i=t
j=s
goto d
}
at= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=B
ad=20
ae=B+ad
f=ae+(t-at)-ad
g=ae+ac
goto b
m:o=b<<1+22603168
goto f
e: *_i32(a,uint32(l2)+4)=h
*_i32(a,uint32(l2))=d
Fn4757(m,b,3342,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
q= *_i32(a,uint32(l2)+4)
r= *_i32(a,uint32(l2))
if uint32(e)<=uint32(q-r){f=r
g=q
goto b
}
P= *_i32(a,uint32(l2)+24)
Q=1
R=q-P-20
S=int32(uint32(R)>>(uint(Q)%32))
if uint32(e)<uint32(S){goto E
}
T=e
F:U=T+R
z=Fn11479(m,P,Q,U,21)
a=m.M
ap=m.ExcPending
if ap!=0{goto c
}
if z==0{i=r
j=q
goto d
}
aq= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=z
V=20
W=z+V
f=W+(r-aq)-V
g=W+U
goto b
G:O=0
if b==O{af=O
goto h
}
goto e
o:if b<=8253{goto H
}
if b==8254{goto i
}
if b!=8741{goto e
}
c=8514
goto a
H:switch b-165{case 0:c=8559
goto a
case 1,2,3,4,5,6,7,8,9:goto e
case 10:goto i
default:goto G
}
r:c=8780
goto a
q:c=8562
goto a
p:c=8561
goto a
E:T=S
goto F
C:ab=aa
goto D
z:ag=113
goto A
u:aj=u-base.B2i32(uint32(u)<96)+32
goto v
}
func Fn4629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aJ,f,g,h,Q,R,S,T,U,V,A,aK,aL,W,X,Y int32
var Z,B,n,i,b,j,aM,c,aa,aN,o,ab,aO,p,aP,C int32
var ac,ad,ae,af,ag,ah,D,aQ,aR,ai,aj,E,ak,al,F,am int32
var G,an,ao,ap,H,aS,I,aq,ar,as,at,au,av,J,aT,aU int32
var aw,ax,d,ay,aV,q,r,K,az,aW,e,aA,s,aB,aX,t int32
var aC,aD,u,L,v,w,x,aY,aE,aZ,aF,a0,aG,a1,N,aH int32
var O,P,a2,y,z,aI,k,l int32
aJ=m.G0
f=aJ-16
m.G0=f
g= *_i32(a,uint32(l2)+4)
h= *_i32(a,uint32(l2))
if uint32(g-h)<uint32(l1){goto f
}
if l1==0{k=h
l=g
goto a
}
Y=h
Z=g
g:B=l0
n=l1
i=Y
b=Z
h:j= *_i32(a,uint32(B))
if uint32(j)<=127{goto i
}
aM=38
*_u8(a,uint32(i))=uint8(aM)
c=i+1
aa= *(*int32)(unsafe.Add(a,_consts[27]))
if aa==0{goto c
}
aN= *(*int32)(unsafe.Add(a,_consts[28]))
if aN!=j{goto j
}
p=aa
k:aP=Fn37997(m,p)
a=m.M
C=aP+n
if uint32(b-c)<uint32(C){goto l
}
E=c
ak=b
m:al=int32(*_u8(a,uint32(p)))
if al!=0{goto n
}
H=E
o:aS=59
*_u8(a,uint32(H))=uint8(aS)
y=ak
z=H+1
d:aI=n-1
if aI!=0{B=B+4
n=aI
i=z
b=y
goto h
}
k=z
l=y
a: *_i32(a,uint32(l2)+4)=l
*_i32(a,uint32(l2))=k
m.G0=f+16
return
f:Q= *_i32(a,uint32(l2)+24)
R=1
S=g-Q-20
T=int32(uint32(S)>>(uint(R)%32))
if uint32(l1)<uint32(T){goto p
}
U=l1
q:V=U+S
A=Fn11479(m,Q,R,V,21)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if A==0{k=h
l=g
goto a
}
aL= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=A
W=20
X=A+W
Y=X+(h-aL)-W
Z=V+X
goto g
p:U=T
goto q
b:return
i: *_u8(a,uint32(i))=uint8(j)
y=b
z=i+1
goto d
c:I=n+11
if uint32(b-c)<uint32(I){goto r
}
d=c
ay=b
s:aV=35
*_u8(a,uint32(d))=uint8(aV)
q=0
r=j
t:K=10
az=base.I32_div_u_s(r,K)
aW=int32(*_u8(a,uint32(r-az*K)+uint32(_consts[29])))
*_u8(a,uint32(f+15+q))=uint8(aW)
e=q-1
if base.B2i32(uint32(r)<uint32(K))==0{q=e
r=az
goto t
}
aA=d+1
if 12<e+13{O=d
P=aA
goto e
}
if(0-e)&3!=0{goto u
}
aD=d
u=aA
L=e+12
v:if uint32(e^-1)<3{O=aD
P=u
goto e
}
v=0
w:w=v+u
x=v+(f+4+L)
aY=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(w))=uint8(aY)
aE=1
aZ=int32(*_u8(a,uint32(x+aE)))
*_u8(a,uint32(w+aE))=uint8(aZ)
aF=2
a0=int32(*_u8(a,uint32(x+aF)))
*_u8(a,uint32(w+aF))=uint8(a0)
aG=3
a1=int32(*_u8(a,uint32(x+aG)))
*_u8(a,uint32(w+aG))=uint8(a1)
N=v+4
if 12-L!=N{v=N
goto w
}
aH=N+u
O=aH-1
P=aH
e:a2=59
*_u8(a,uint32(P))=uint8(a2)
y=ay
z=O+2
goto d
j:o=22570812
x:ab= *_i32(a,uint32(o-4))
if ab==0{goto c
}
aO= *_i32(a,uint32(o))
if j!=aO{o=o+8
goto x
}
p=ab
goto k
l:ac= *_i32(a,uint32(l2)+24)
ad=1
ae=b-ac-20
af=int32(uint32(ae)>>(uint(ad)%32))
if uint32(C)<uint32(af){goto y
}
ag=C
z:ah=ag+ae
D=Fn11479(m,ac,ad,ah,21)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if D==0{k=c
l=b
goto a
}
aR= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=D
ai=20
aj=D+ai
E=aj+(c-aR)-ai
ak=ah+aj
goto m
y:ag=af
goto z
n:F=p+1
am=al
G=E
A: *_u8(a,uint32(G))=uint8(am)
an=1
ao=G+an
ap=int32(*_u8(a,uint32(F)))
if ap!=0{F=F+an
am=ap
G=ao
goto A
}
H=ao
goto o
r:aq= *_i32(a,uint32(l2)+24)
ar=1
as=b-aq-20
at=int32(uint32(as)>>(uint(ar)%32))
if uint32(I)<uint32(at){goto B
}
au=I
C:av=au+as
J=Fn11479(m,aq,ar,av,21)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if J==0{k=c
l=b
goto a
}
aU= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
aw=20
ax=J+aw
d=ax+(c-aU)-aw
ay=ax+av
goto s
B:au=at
goto C
u:s=0
D:aB=1
aX=int32(*_u8(a,uint32(s+(e+(f+16)))))
*_u8(a,uint32(s+d+aB))=uint8(aX)
t=s+aB
if(q^1)&3!=t{s=t
goto D
}
aC=t+d
aD=aC
u=aC+1
L=e+t+12
goto v
}
func Fn4922(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,j,G,H,I,J,c,r,K,s,t,k,L,N,O int32
var P,Q,R,S,T,U,f,V,W,d,u,X,v,w,l,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,g,ah,ai,e,x,aj,y,z int32
var n,ak,al,am,an,ao,ap,aq,ar,as,h,at,A,au,av,i int32
var aw,B,ax,ay,az,aA,aB,aC int64
var o,aD,C,p,aE,D,q,aF,E float64
F=m.G0
b=F-32
m.G0=b
j= *_i32(a,uint32(l0)+16)
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+16
H=Fn11538(m,G,8391719,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto i
}
j:m.G0=b+32
return
a:return
i:aw= *_i64(a,uint32(b)+16)
B=aw+1003
if uint64(B)<=2{goto k
}
A=2
au=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
if au!=1{i=A
goto e
}
Fn13870(m,2,8714116,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
i=A
e: *_i32(a,uint32(l1)+8)=i
goto j
k:switch base.I32_wrap_i64(B)-1{case 0:goto l
case 1:goto m
default:}
ai= *_i32(a,uint32(b)+28)
e=ai
n:x=int32(*_u8(a,uint32(e)+8))
if x!=10{goto o
}
at= *_i32(a,uint32(e))
e=at+8
goto n
l:W= *_i32(a,uint32(b)+28)
d=W
p:u=int32(*_u8(a,uint32(d)+8))
if u!=10{goto q
}
ah= *_i32(a,uint32(d))
d=ah+8
goto p
m:J= *_i32(a,uint32(b)+28)
c=J
r:r=int32(*_u8(a,uint32(c)+8))
if r==10{V= *_i32(a,uint32(c))
c=V+8
goto r
}
switch r-3{case 0:goto f
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
default:}
y:f=0
b: *_i64(a,uint32(j-16))=base.I64_extend_i32_u(f)
i=3
goto e
x:U= *_i32(a,uint32(c))
ay= *_i64(a,uint32(U)+8)
f=base.B2i32(ay!=0)
goto b
w:P= *_i32(a,uint32(c))
Q= *_i32(a,uint32(P)+20)
R= *_i32(a,uint32(Q)+72)
if R==3658{goto z
}
S=Fn13669(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=S
goto b
v:N= *_i32(a,uint32(c))
O= *_i32(a,uint32(N)+24)
f=base.B2i32(O!=0)
goto b
f:f=1
goto b
u:s= *_i32(a,uint32(c))
t= *_i32(a,uint32(s)+16)
if 1<uint32(t){goto f
}
k=0
if t==k{f=k
goto b
}
L=int32(*_u8(a,uint32(s)+20))
if L==48{f=k
goto b
}
goto f
t:o= *_f64(a,uint32(c))
if base.F64_ne(o,o)!=0{goto A
}
C=o
B:if base.F64_ne(C,float64(0))!=0{goto f
}
goto y
s:ax= *_i64(a,uint32(c))
f=base.B2i32(ax!=0)
goto b
A:Fn13644(m,18)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
aD= *_f64(a,uint32(c))
C=aD
goto B
z:f=1
goto b
q:switch u-3{case 0:goto g
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
default:}
I:g=0
c: *_u8(a,uint32(j-8))=uint8(g)
i=3
goto e
H:ag= *_i32(a,uint32(d))
aA= *_i64(a,uint32(ag)+8)
g=base.B2i32(aA!=0)
goto c
G:ab= *_i32(a,uint32(d))
ac= *_i32(a,uint32(ab)+20)
ad= *_i32(a,uint32(ac)+72)
if ad==3658{goto J
}
ae=Fn13669(m,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
g=ae
goto c
F:Z= *_i32(a,uint32(d))
aa= *_i32(a,uint32(Z)+24)
g=base.B2i32(aa!=0)
goto c
g:g=1
goto c
E:v= *_i32(a,uint32(d))
w= *_i32(a,uint32(v)+16)
if 1<uint32(w){goto g
}
l=0
if w==l{g=l
goto c
}
Y=int32(*_u8(a,uint32(v)+20))
if Y==48{g=l
goto c
}
goto g
D:p= *_f64(a,uint32(d))
if base.F64_ne(p,p)!=0{goto K
}
D=p
L:if base.F64_ne(D,float64(0))!=0{goto g
}
goto I
C:az= *_i64(a,uint32(d))
g=base.B2i32(az!=0)
goto c
K:Fn13644(m,18)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
aE= *_f64(a,uint32(d))
D=aE
goto L
J:g=1
goto c
o:switch x-3{case 0:goto h
case 1:goto M
case 2:goto N
case 3:goto O
case 4:goto P
case 5:goto Q
case 6:goto R
default:}
S:h=0
d: *_u8(a,uint32(j-7))=uint8(h)
i=3
goto e
R:as= *_i32(a,uint32(e))
aC= *_i64(a,uint32(as)+8)
h=base.B2i32(aC!=0)
goto d
Q:an= *_i32(a,uint32(e))
ao= *_i32(a,uint32(an)+20)
ap= *_i32(a,uint32(ao)+72)
if ap==3658{goto T
}
aq=Fn13669(m,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
h=aq
goto d
P:al= *_i32(a,uint32(e))
am= *_i32(a,uint32(al)+24)
h=base.B2i32(am!=0)
goto d
h:h=1
goto d
O:y= *_i32(a,uint32(e))
z= *_i32(a,uint32(y)+16)
if 1<uint32(z){goto h
}
n=0
if z==n{h=n
goto d
}
ak=int32(*_u8(a,uint32(y)+20))
if ak==48{h=n
goto d
}
goto h
N:q= *_f64(a,uint32(e))
if base.F64_ne(q,q)!=0{goto U
}
E=q
V:if base.F64_ne(E,float64(0))!=0{goto h
}
goto S
M:aB= *_i64(a,uint32(e))
h=base.B2i32(aB!=0)
goto d
U:Fn13644(m,18)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
aF= *_f64(a,uint32(e))
E=aF
goto V
T:h=1
goto d
}
func Fn5151(m*base.Module,l0 int32,l1 int32){a:=m.M
var ak,al,am,d,an,ao,ap,aq,l,ar,p,q,as,r,s,t int32
var E,F,G,u,H,v,I,at,j,au,f,c,J,av,aw,ax int32
var ay,K,az,aA,aB,b,w,aC,aD,aE,n,aF,o,aG,aH,g int32
var aI,L,x,N,aJ,aK,aL,y,O,aM,aN,aO,aP,P,Q,aQ int32
var R,h,z,S,aR,aS,T,aT,aU,U,A,e,aV,i,aW,aX int32
var aY,aZ,a0,a1,a2,V,B,a3,a4,W,a5,X,a6,a7,a8,a9 int32
var ba,C,bb,bc,bd,be,Y,Z,aa,ab,ac,bf,bg,bh,bi,bj int32
var bk,bl,ad,bm,D,ae,af int32
var bn,bo,bp,bq,ag,br,ah,bs,ai,bt,bu,bv,k,bw,aj int64
var bx float64
_=aN
ak=m.G0
al=m.G4
if ak-al<65536{goto m
}
am=m.G0
d=am-16
m.G0=d
an=0
*_u8(a,uint32(d)+11)=uint8(an)
ao= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+12
*_i32(a,uint32(d)+4)=d+11
ap=Fn11538(m,ao,9136260,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!= -1{goto n
}
o:m.G0=d+16
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:l= *(*int32)(unsafe.Add(a,_consts[31]))
if l==0{goto b
}
ar=int32(*_u8(a,uint32(l)))
if ar==0{goto b
}
p=Fn37997(m,l)
a=m.M
q= *(*int32)(unsafe.Add(a,_consts[32]))
if q==0{goto f
}
as=Fn37997(m,q)
a=m.M
if uint32(as)<uint32(p){goto f
}
r=0
if p==r{v=r
goto g
}
s=q
t=l
E=p
p:F=int32(*_u8(a,uint32(s)))
G=int32(*_u8(a,uint32(t)))
if F==G{goto q
}
v=F-G
g:if v==0{goto b
}
f:I=2
Fn13870(m,I,8874591,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
af=I
r: *_i32(a,uint32(l1)+8)=af
goto o
b:j= *_i32(a,uint32(d)+12)
au=int32(*_u8(a,uint32(d)+11))
f=m.G0
c=f+ -64
m.G0=c
J= -1
av=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if av!=1{D=J
goto h
}
aw=Fn5240(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{D=J
goto h
}
ay= *(*int32)(unsafe.Add(a,_consts[34]))
K=m.T0[ay].(func(*base.Module,int32)int32)(m,j)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if K==0{goto s
}
b=K
w= -1
t:aC= *(*int32)(unsafe.Add(a,_consts[35]))
if aC!=0{goto u
}
v:aP= *(*int32)(unsafe.Add(a,_consts[36]))
P=aP+48
Q=0
ag= *_i64(a,uint32(b)+8)
if ag==0{goto w
}
ah=ag
x:aQ= *_i32(a,uint32(P))
bs= *(*int64)(unsafe.Add(a,_consts[37]))
ai=bs^ah
bt=int64(*_u32(a,uint32(P)+12))
bu=base.I64_rem_u_s(ai,bt)
R= *_i32(a,uint32(aQ+base.I32_wrap_i64(bu)<<2))
if R==0{A=Q
goto c
}
h=R
y:bv= *_i64(a,uint32(h))
if bv!=ai{goto d
}
z= *_i32(a,uint32(h)+8)
if b!=z{goto z
}
A:T= *_i32(a,uint32(h)+16)
aT=int32(*_u8(a,uint32(h)+20))
if aT!=1{A=T
goto c
}
aU= *_i32(a,uint32(T)+16)
e=aU
B:if e==0{C=w
goto i
}
aV=int32(*_u8(a,uint32(e)+296))
if aV!=0{C=w
goto i
}
i=f+ -40
k=0
*_i64(a,uint32(i)+32)=k
*_i64(a,uint32(i)+24)=k
*_i64(a,uint32(i)+16)=k
*_i64(a,uint32(i)+8)=k
*_i64(a,uint32(i))=k
aW=int32(*_u8(a,uint32(b)+4))
if aW&64==0{goto C
}
D: *_i32(a,uint32(i)+20)=b
*_i32(a,uint32(c)+48)=b
if au!=0{goto j
}
aY=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if aY&1==0{goto j
}
aZ=Fn5236(m,e,f+-40)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!= -1{goto E
}
j:Fn5224(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(e)+296))
if a2!=0{goto e
}
*_i64(a,uint32(e)+288)=0
V=1
*_u8(a,uint32(e)+296)=uint8(V)
B= *(*int32)(unsafe.Add(a,_consts[39]))
a3= *_i32(a,uint32(B)+12)
a4= *_i32(a,uint32(e)+344)
W=a3+a4
*_i32(a,uint32(B)+12)=W
a5=int32(*_u8(a,uint32(B)+16))
if a5!=V{goto e
}
bx= *(*float64)(unsafe.Add(a,_consts[40]))
bw= *(*int64)(unsafe.Add(a,_consts[41]))
if base.F64_le(bx,base.F64_div(base.F64_convert_i32_u(W),base.F64_convert_i64_s(bw)))==0{goto e
}
X= *(*int32)(unsafe.Add(a,_consts[36]))
a6= *_i32(a,uint32(X)+56)
a7= *_i32(a,uint32(X)+60)
Fn5232(m,base.B2i32(a6==a7))
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
e:Fn5223(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
E: *_i32(a,uint32(c)+48)=0
Fn13768(m,f+-40)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
C= -1
i:bb=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if bb!=0{goto k
}
aj=1
*_i64(a,uint32(c)+40)=aj
*_i64(a,uint32(c)+32)=aj
*_i32(a,uint32(c)+24)=2
*_i32(a,uint32(c)+16)=f+ -40
bc= *(*int32)(unsafe.Add(a,_consts[43]))
bd=Fn14043(m,bc,8,f+-48)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!= -1{goto k
}
Y= *(*int32)(unsafe.Add(a,_consts[44]))
Z= *(*int32)(unsafe.Add(a,_consts[45]))
if Z==0{goto F
}
ab=Z
G:if uint32(Y)<=76{goto H
}
ac=0
I:bf=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[46])))
bg= *_i32(a,uint32(ab)+20)
bh=Fn37851(m,bf+26781896,bg)
a=m.M
*_i32(a,uint32(c))=bh
bi= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(c)+4)=bi
Fn5134(m,4,9536993,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
k:bk=int32(*_u8(a,uint32(b)+4))
if bk&64!=0{goto l
}
bl= *_i32(a,uint32(b))
ad=bl-1
*_i32(a,uint32(b))=ad
if ad!=0{goto l
}
Fn11415(m,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
l:D=C^ -1
h:m.G0=c- -64
if D!=0{goto J
}
ae=3
K:af=ae
goto r
q:u=1
H=E-u
if H!=0{s=s+u
t=t+u
E=H
goto p
}
v=r
goto g
s:aA=int32(*_u8(a,uint32(j)+4))
if aA&64==0{goto L
}
M:b=j
w=0
goto t
L:aB= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aB+1
goto M
u:aD=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if aD==0{goto N
}
O:goto v
N:aE= *(*int32)(unsafe.Add(a,_consts[35]))
n=Fn37997(m,aE)
a=m.M
aF= *_i32(a,uint32(b)+16)
o=Fn11462(m,n+aF+38)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if n!=0{goto P
}
Q:g=n+o
aI=47
*_u8(a,uint32(g))=uint8(aI)
bn= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(g)+1)=bn
bo= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(g)+9)=bo
bp= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(g)+17)=bp
bq= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(g)+25)=bq
L=g+33
x= *_i32(a,uint32(b)+16)
if x!=0{goto R
}
S:N=L+x
aJ=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
*_u8(a,uint32(N)+4)=uint8(aJ)
aK= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(N))=aK
aL=m.G0
y=aL-16
m.G0=y
O=Fn14097(m,o,y+12,28254700,28254704,1)
a=m.M
if O== -1{goto T
}
aM= *(*int32)(unsafe.Add(a,_consts[54]))
aN=Fn37760(m,O,aM)
a=m.M
U:m.G0=y+16
Fn11415(m,o)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto O
P:aH= *(*int32)(unsafe.Add(a,_consts[35]))
base.MemoryCopy(m,o,aH,n)
goto Q
R:base.MemoryCopy(m,L,b+20,x)
goto S
T: *(*int32)(unsafe.Add(a,_consts[44]))=44
goto U
w:br=Fn13772(m,b)
a=m.M
ah=br
goto x
c:e=A
goto B
V:A=Q
goto c
d:U= *_i32(a,uint32(h)+12)
if U!=0{h=U
goto y
}
goto V
z:S= *_i32(a,uint32(z)+16)
aR= *_i32(a,uint32(b)+16)
if S!=aR{goto d
}
aS=Fn37983(m,z+20,b+20,S)
a=m.M
if aS!=0{goto d
}
goto A
C:aX= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aX+1
goto D
F:aa=28255024
*(*int32)(unsafe.Add(a,_consts[45]))=aa
ab=aa
goto G
H:ac=Y
goto I
J:ae=2
goto K
}
func Fn5524(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,K,b,r,L,f,N,h,O,P,s,Q,R,e,t,S int32
var T,i,u,v,U,w,V,W,j,x,y,X,k,Y,Z,aa int32
var ab,ac,z,A,ad,ae,af,ag,l,c,ah,ai,aj,ak,al,am int32
var an,ao,B,ap,C,D,n,aq,o,ar,as,E,at,F,G,p int32
var au,q,av,aw,ax,ay,az,H int32
var d,aA,I,aB,aC,J,aD int64
g=0
d=0
K=m.G0
b=K-160
m.G0=b
*_i64(a,uint32(b)+152)=d
*_i64(a,uint32(b)+144)=d
*_i64(a,uint32(b)+136)=d
*_i64(a,uint32(b)+128)=d
*_i64(a,uint32(b)+120)=d
*_i64(a,uint32(b)+112)=d
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i32(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i32(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)= -1
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=g
if uint32(r-5)<=4294967293{goto e
}
h=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto f
}
s=Fn11520(m,h,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s!=0{e=s
goto d
}
Fn11503(m,9,1,0,4,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:Fn11603(m,b+40)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn11603(m,b+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
H=2
g: *_i32(a,uint32(l1)+8)=H
m.G0=b+160
return
e:Fn11502(m,3,4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return
d:t=l0- -64
S=Fn11608(m,t,b+112,b+40,b+4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto h
}
w=l0+80
V=Fn11608(m,w,b- -64,b+16,b+4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto i
}
if r==3{goto c
}
k=l0+96
Y=int32(*_u8(a,uint32(l0)+104))
if Y==4{goto j
}
Z=Fn11526(m,k,b+8,4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto c
}
ab= *_i32(a,uint32(b)+4)
Fn11503(m,9,4,ab,0,k)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
f:P= *_i32(a,uint32(h))
e=P
goto d
h:i= *_i32(a,uint32(b)+4)
if i!=0{goto k
}
u=9
l:if i!=0{goto m
}
v=12
n:Fn11503(m,u,2,i,v,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
k:u=2
goto l
m:v=0
goto n
i:j= *_i32(a,uint32(b)+4)
if j!=0{goto o
}
x=9
p:if j!=0{goto q
}
y=12
r:Fn11503(m,x,3,j,y,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
o:x=2
goto p
q:y=0
goto r
c:z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(z-8))
ad= *_i32(a,uint32(A)+60)
if ad==0{goto s
}
l= *_i32(a,uint32(A)+4)
c=Fn11470(m,1,72)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l))
aj= *_i32(a,uint32(b)+8)
ak=Fn23090(m,ai,e+20,aj,1,c,0,4146,4147)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto t
}
Fn11415(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
j:aA= *_i64(a,uint32(k))
*_i64(a,uint32(b)+8)=aA
goto c
s:ae= *_i32(a,uint32(z)+16)
af= *_i32(a,uint32(ae)+4)
*_i32(a,uint32(b))=af+20
Fn13876(m,0,9022203,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
t:am=int32(*_u8(a,uint32(e)+4))
if am&64==0{goto u
}
v: *_i32(a,uint32(c)+8)=e
I= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+32)=I
aB= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+40)=aB
ao= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+48)=ao
if base.I32_wrap_i64(I)==28090144{goto w
}
x:n= *_i32(a,uint32(c)+44)
if n!=0{goto y
}
z:o= *_i32(a,uint32(c)+48)
if o!=0{goto A
}
B:as= *_i32(a,uint32(b)+32)
*_i32(a,uint32(c)+68)=as
aC= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+60)=aC
J= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+52)=J
if base.I32_wrap_i64(J)==28090144{goto C
}
D:p= *_i32(a,uint32(c)+64)
if p!=0{goto E
}
F:q= *_i32(a,uint32(c)+68)
if q!=0{goto G
}
H:aD= *_i64(a,uint32(b)+8)
*_u32(a,uint32(c)+4)=uint32(aD)
aw= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=c
*_i32(a,uint32(c))=aw
H=3
goto g
u:an= *_i32(a,uint32(e))
*_i32(a,uint32(e))=an+1
goto v
w:B=Fn11446(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
C=c+32
D= *_i32(a,uint32(C))
base.MemoryCopy(m,B,D,int32(156))
*_i32(a,uint32(D)+8)=0
*_i32(a,uint32(C))=B
goto x
y:aq= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aq+1
goto z
A:ar= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ar+1
goto B
C:E=Fn11446(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
F=c+52
G= *_i32(a,uint32(F))
base.MemoryCopy(m,E,G,int32(156))
*_i32(a,uint32(G)+8)=0
*_i32(a,uint32(F))=E
goto D
E:au= *_i32(a,uint32(p))
*_i32(a,uint32(p))=au+1
goto F
G:av= *_i32(a,uint32(q))
*_i32(a,uint32(q))=av+1
goto H
}
func Fn6166(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,d,V,W,c,X,Y,Z,aa,ab,ac,ad,b,y,ae,z int32
var af,ag,ah,ai,aj,r,A,ak,al,am,an,B,ao,ap,aq,f int32
var C,ar,D,as,g,h,E,at,F,au,e,i,n,av,G,aw int32
var H,ax,ay,az,I,s,aA,aB,aC,aD,J,aE,aF,aG,o,aH int32
var K,L,t,j,u,l,N,v,O,P,p,q,Q,R,aI,aJ int32
var aK,w,aL,aM,k,aN,aO,S,aP,x,aQ,T,aR int32
_,_=Y,aF
U=m.G0
d=U-16
m.G0=d
*_i32(a,uint32(d)+8)=0
V=int32(*_u8(a,uint32(l0)+24))
if V==8{goto i
}
j:X= *(*int32)(unsafe.Add(a,_consts[55]))
Y=Fn11970(m,X,8421528,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
k: *_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
l:ad=m.G0
b=ad-48
m.G0=b
y=0
*_i32(a,uint32(b)+44)=y
*_i32(a,uint32(b)+40)=y
ae= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+36
z= -1
af=Fn11538(m,ae,9599255,b+32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af== -1{e=z
goto c
}
ah= *_i32(a,uint32(b)+36)
ai=Fn6482(m,ah,b+44,b+40)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai== -1{e=z
goto c
}
r= *_i32(a,uint32(b)+40)
A= *_i32(a,uint32(b)+44)
if A==0{goto f
}
if r==0{goto f
}
*_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=A
ak=Fn6514(m,c,0,d,9272815,9208792,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
B=ak
m: *_i32(a,uint32(d+4))=B
ao= *_i32(a,uint32(b)+44)
ap= *_i32(a,uint32(b)+40)
Fn6479(m,c,ao,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f= *_i32(a,uint32(b)+44)
if f==0{goto d
}
C= *_i32(a,uint32(f)+4)
if C&64!=0{goto d
}
ar= *_i32(a,uint32(f))
D=ar-1
*_i32(a,uint32(f))=D
if D!=0{goto d
}
if C&128!=0{goto n
}
Fn11415(m,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d:g=0
h= *_i32(a,uint32(b)+40)
if h==g{e=g
goto c
}
E= *_i32(a,uint32(h)+4)
if E&64!=0{e=g
goto c
}
at= *_i32(a,uint32(h))
F=at-1
*_i32(a,uint32(h))=F
if F!=0{e=g
goto c
}
if E&128!=0{goto o
}
Fn11415(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e=g
c:m.G0=b+48
if e== -1{goto p
}
i= *_i32(a,uint32(d)+4)
n= *_i32(a,uint32(d))
av=int32(*_u8(a,uint32(c)+148))
if av&2!=0{goto q
}
aA=Fn6489(m,c,n,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if 0<=aA{goto g
}
Fn11415(m,n)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:aa=Fn6590(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if 0<=aa{goto l
}
Fn6055(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto k
i:W= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(W-8))
if c!=0{goto r
}
goto j
a:return
f: *_i32(a,uint32(b)+16)=r
am=Fn6514(m,c,0,d,9272815,9223099,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
B=am
goto m
n:Fn38023(m,f)
a=m.M
goto d
o:Fn38023(m,h)
a=m.M
e=g
goto c
p: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn11415(m,n)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
J=int32(*_u16(a,uint32(c)+148))
if J==0{goto s
}
if J&2!=0{goto h
}
o=Fn6501(m,c,d+12)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if o!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=2
goto b
q:G= *_i32(a,uint32(c)+164)
if G!=0{goto v
}
w:Fn13748(m,c+164,i)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(c)+164)
az= *_i32(a,uint32(c)+168)
I=ay
s=az
x:if i!=0{goto y
}
z: *_i32(a,uint32(c)+168)=i+s
goto g
v:aw= *_i32(a,uint32(c)+172)
H= *_i32(a,uint32(c)+168)
if uint32(i)<uint32(aw-H){I=G
s=H
goto x
}
goto w
y:base.MemoryCopy(m,I+s,n,i)
goto z
s:aE= *_i32(a,uint32(d)+8)
aF=Fn6531(m,l0,l1,c,0,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
h:aK= *_i32(a,uint32(d)+8)
w=Fn6595(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(w)+8)=aK
*_i32(a,uint32(w))=4577
aM=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(w)+4)=uint8(aM)
k= *_i32(a,uint32(l0)+16)
aN=int32(*_u8(a,uint32(l0)+24))
if aN!=10{goto A
}
x= *_i32(a,uint32(k)+8)
aQ= *_i32(a,uint32(k)+12)
T= *_i32(a,uint32(k)+16)
*_i32(a,uint32(l1)+8)=T
*_i32(a,uint32(l1)+4)=aQ
*_i32(a,uint32(l1))=x
if T&65280==0{goto b
}
aR= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aR+1
goto b
t:K=9314852
L=int32(*_u8(a,uint32(o)))
if L==0{goto B
}
t=o+1
j=K
u=6
l=L
C:N=int32(*_u8(a,uint32(j)))
if l!=N{p=j
q=l
goto e
}
if N==0{p=j
q=l
goto e
}
if u==0{p=j
q=l
goto e
}
v=1
O=j+v
P=int32(*_u8(a,uint32(t)))
if P!=0{t=t+v
j=O
u=u-v
l=P
goto C
}
p=O
q=0
e:Q=p
R=q
D:aI=int32(*_u8(a,uint32(Q)))
Fn11415(m,o)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if R-aI==0{goto h
}
goto u
B:Q=K
R=0
goto D
A:aO= *_i32(a,uint32(l0)+20)
S= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=S
*_i32(a,uint32(l1)+4)=aO
*_i32(a,uint32(l1))=k
if S&65280==0{goto b
}
aP= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aP+1
goto b
}
func Fn6718(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,e,n,i,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,c,T,o,U,V,p,W,q,X int32
var f,Y,Z,r,aa,k,ab,s,ac,ad,ae,g,t,j,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,d int32
var aw,u,ax,ay,v,az,w,aA,h,aB,aC,x,aD,l,aE,y int32
var aF,aG,aH,aI int32
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
switch A-1{case 0:goto c
case 1:goto d
default:}
Fn11495(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
a:m.G0=b+16
return
d:g= *_i32(a,uint32(l0)+16)
t=0
*_i32(a,uint32(b)+12)=t
*_u16(a,uint32(g-83304))=uint16(t)
j=g-83320
af= *_i32(a,uint32(j))
ag=Fn6358(m,l0,af,9238195,b,b+8,b+6)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag== -1{goto e
}
ai=int32(*_i16(a,uint32(b)+6))
aj= *_i32(a,uint32(b))
ak= *_i32(a,uint32(b)+8)
al=Fn6974(m,j,ai,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if 0<=al{goto f
}
g:ao= *_i32(a,uint32(b))
Fn11415(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
c:e= *_i32(a,uint32(l0)+16)
n=0
*_i32(a,uint32(b)+12)=n
*_u16(a,uint32(e-83304))=uint16(n)
i=e-83320
B= *_i32(a,uint32(i))
C=Fn6361(m,l0,B,9238195,b,b+8,b+6)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C== -1{goto h
}
E=int32(*_i16(a,uint32(b)+6))
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b)+8)
H=Fn6974(m,i,E,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if 0<=H{goto i
}
j:K= *_i32(a,uint32(b))
Fn11415(m,K)
a=m.M
L=m.ExcPending
if L==0{*_i32(a,uint32(l1)+8)=2
goto a
}
b:return
h: *_i32(a,uint32(l1)+8)=2
goto a
k:N= *_i32(a,uint32(b))
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(i))
Q=int32(*_u16(a,uint32(P)+148))
if Q==1{goto l
}
ad= *_i32(a,uint32(b)+12)
Fn6976(m,l0,l1,i,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
i:J= *_i32(a,uint32(e-1328))
if J==0{goto k
}
goto j
l:R=int32(*_u16(a,uint32(b)+6))
S= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
o=0
*_i32(a,uint32(c)+12)=o
*_i32(a,uint32(c)+8)=S
*_u16(a,uint32(c)+4)=uint16(R)
*_i32(a,uint32(c))=4977
U= *_i32(a,uint32(i))
V=int32(*_u8(a,uint32(U)+200))
*_u8(a,uint32(c)+16)=uint8(V)
p=e-17756
W= *_i32(a,uint32(p))
if W==o{goto m
}
q=e-17752
X= *_i32(a,uint32(q))
*_i32(a,uint32(X)+12)=c
*_i32(a,uint32(q))=c
n:f= *_i32(a,uint32(l0)+16)
Y=int32(*_u8(a,uint32(l0)+24))
if Y!=10{goto o
}
k= *_i32(a,uint32(f)+8)
ab= *_i32(a,uint32(f)+12)
s= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=ab
*_i32(a,uint32(l1))=k
if s&65280==0{goto a
}
ac= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ac+1
goto a
m: *_i32(a,uint32(p))=c
*_i32(a,uint32(e-17752))=c
goto n
o:Z= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=r
*_i32(a,uint32(l1)+4)=Z
*_i32(a,uint32(l1))=f
if r&65280==0{goto a
}
aa= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aa+1
goto a
e: *_i32(a,uint32(l1)+8)=2
goto a
p:aq= *_i32(a,uint32(b))
Fn11415(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as= *_i32(a,uint32(j))
at=int32(*_u16(a,uint32(as)+148))
if at==1{goto q
}
aG= *_i32(a,uint32(b)+12)
Fn6988(m,l0,l1,j,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
goto a
f:an= *_i32(a,uint32(g-1328))
if an==0{goto p
}
goto g
q:au=int32(*_u16(a,uint32(b)+6))
av= *_i32(a,uint32(b)+12)
d=Fn11436(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
u=0
*_i32(a,uint32(d)+12)=u
*_i32(a,uint32(d)+8)=av
*_u16(a,uint32(d)+4)=uint16(au)
*_i32(a,uint32(d))=4990
ax= *_i32(a,uint32(j))
ay=int32(*_u8(a,uint32(ax)+200))
*_u8(a,uint32(d)+16)=uint8(ay)
v=g-17756
az= *_i32(a,uint32(v))
if az==u{goto r
}
w=g-17752
aA= *_i32(a,uint32(w))
*_i32(a,uint32(aA)+12)=d
*_i32(a,uint32(w))=d
s:h= *_i32(a,uint32(l0)+16)
aB=int32(*_u8(a,uint32(l0)+24))
if aB!=10{goto t
}
l= *_i32(a,uint32(h)+8)
aE= *_i32(a,uint32(h)+12)
y= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=y
*_i32(a,uint32(l1)+4)=aE
*_i32(a,uint32(l1))=l
if y&65280==0{goto a
}
aF= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aF+1
goto a
r: *_i32(a,uint32(v))=d
*_i32(a,uint32(g-17752))=d
goto s
t:aC= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=aC
*_i32(a,uint32(l1))=h
if x&65280==0{goto a
}
aD= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aD+1
goto a
}
func Fn6846(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,e,n,i,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,c,T,o,U,V,p,W,q,X int32
var f,Y,Z,r,aa,k,ab,s,ac,ad,ae,g,t,j,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,d int32
var aw,u,ax,ay,v,az,w,aA,h,aB,aC,x,aD,l,aE,y int32
var aF,aG,aH,aI int32
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
switch A-1{case 0:goto c
case 1:goto d
default:}
Fn11495(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
a:m.G0=b+16
return
d:g= *_i32(a,uint32(l0)+16)
t=0
*_i32(a,uint32(b)+12)=t
*_u16(a,uint32(g-83304))=uint16(t)
j=g-83320
af= *_i32(a,uint32(j))
ag=Fn6358(m,l0,af,9176232,b,b+8,b+6)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag== -1{goto e
}
ai=int32(*_i16(a,uint32(b)+6))
aj= *_i32(a,uint32(b))
ak= *_i32(a,uint32(b)+8)
al=Fn6974(m,j,ai,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if 0<=al{goto f
}
g:ao= *_i32(a,uint32(b))
Fn11415(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
c:e= *_i32(a,uint32(l0)+16)
n=0
*_i32(a,uint32(b)+12)=n
*_u16(a,uint32(e-83304))=uint16(n)
i=e-83320
B= *_i32(a,uint32(i))
C=Fn6361(m,l0,B,9176232,b,b+8,b+6)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C== -1{goto h
}
E=int32(*_i16(a,uint32(b)+6))
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b)+8)
H=Fn6974(m,i,E,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if 0<=H{goto i
}
j:K= *_i32(a,uint32(b))
Fn11415(m,K)
a=m.M
L=m.ExcPending
if L==0{*_i32(a,uint32(l1)+8)=2
goto a
}
b:return
h: *_i32(a,uint32(l1)+8)=2
goto a
k:N= *_i32(a,uint32(b))
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(i))
Q=int32(*_u16(a,uint32(P)+148))
if Q==1{goto l
}
ad= *_i32(a,uint32(b)+12)
Fn6985(m,l0,l1,i,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
i:J= *_i32(a,uint32(e-1328))
if J==0{goto k
}
goto j
l:R=int32(*_u16(a,uint32(b)+6))
S= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
o=0
*_i32(a,uint32(c)+12)=o
*_i32(a,uint32(c)+8)=S
*_u16(a,uint32(c)+4)=uint16(R)
*_i32(a,uint32(c))=5005
U= *_i32(a,uint32(i))
V=int32(*_u8(a,uint32(U)+200))
*_u8(a,uint32(c)+16)=uint8(V)
p=e-17756
W= *_i32(a,uint32(p))
if W==o{goto m
}
q=e-17752
X= *_i32(a,uint32(q))
*_i32(a,uint32(X)+12)=c
*_i32(a,uint32(q))=c
n:f= *_i32(a,uint32(l0)+16)
Y=int32(*_u8(a,uint32(l0)+24))
if Y!=10{goto o
}
k= *_i32(a,uint32(f)+8)
ab= *_i32(a,uint32(f)+12)
s= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=ab
*_i32(a,uint32(l1))=k
if s&65280==0{goto a
}
ac= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ac+1
goto a
m: *_i32(a,uint32(p))=c
*_i32(a,uint32(e-17752))=c
goto n
o:Z= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=r
*_i32(a,uint32(l1)+4)=Z
*_i32(a,uint32(l1))=f
if r&65280==0{goto a
}
aa= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aa+1
goto a
e: *_i32(a,uint32(l1)+8)=2
goto a
p:aq= *_i32(a,uint32(b))
Fn11415(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as= *_i32(a,uint32(j))
at=int32(*_u16(a,uint32(as)+148))
if at==1{goto q
}
aG= *_i32(a,uint32(b)+12)
Fn6985(m,l0,l1,j,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
goto a
f:an= *_i32(a,uint32(g-1328))
if an==0{goto p
}
goto g
q:au=int32(*_u16(a,uint32(b)+6))
av= *_i32(a,uint32(b)+12)
d=Fn11436(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
u=0
*_i32(a,uint32(d)+12)=u
*_i32(a,uint32(d)+8)=av
*_u16(a,uint32(d)+4)=uint16(au)
*_i32(a,uint32(d))=5005
ax= *_i32(a,uint32(j))
ay=int32(*_u8(a,uint32(ax)+200))
*_u8(a,uint32(d)+16)=uint8(ay)
v=g-17756
az= *_i32(a,uint32(v))
if az==u{goto r
}
w=g-17752
aA= *_i32(a,uint32(w))
*_i32(a,uint32(aA)+12)=d
*_i32(a,uint32(w))=d
s:h= *_i32(a,uint32(l0)+16)
aB=int32(*_u8(a,uint32(l0)+24))
if aB!=10{goto t
}
l= *_i32(a,uint32(h)+8)
aE= *_i32(a,uint32(h)+12)
y= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=y
*_i32(a,uint32(l1)+4)=aE
*_i32(a,uint32(l1))=l
if y&65280==0{goto a
}
aF= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aF+1
goto a
r: *_i32(a,uint32(v))=d
*_i32(a,uint32(g-17752))=d
goto s
t:aC= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=aC
*_i32(a,uint32(l1))=h
if x&65280==0{goto a
}
aD= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aD+1
goto a
}
func Fn6847(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,b,A,e,n,i,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,c,T,o,U,V,p,W,q,X int32
var f,Y,Z,r,aa,k,ab,s,ac,ad,ae,g,t,j,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,d int32
var aw,u,ax,ay,v,az,w,aA,h,aB,aC,x,aD,l,aE,y int32
var aF,aG,aH,aI int32
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
switch A-1{case 0:goto c
case 1:goto d
default:}
Fn11495(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
a:m.G0=b+16
return
d:g= *_i32(a,uint32(l0)+16)
t=0
*_i32(a,uint32(b)+12)=t
*_u16(a,uint32(g-83304))=uint16(t)
j=g-83320
af= *_i32(a,uint32(j))
ag=Fn6358(m,l0,af,9249443,b,b+8,b+6)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag== -1{goto e
}
ai=int32(*_i16(a,uint32(b)+6))
aj= *_i32(a,uint32(b))
ak= *_i32(a,uint32(b)+8)
al=Fn6974(m,j,ai,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if 0<=al{goto f
}
g:ao= *_i32(a,uint32(b))
Fn11415(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
c:e= *_i32(a,uint32(l0)+16)
n=0
*_i32(a,uint32(b)+12)=n
*_u16(a,uint32(e-83304))=uint16(n)
i=e-83320
B= *_i32(a,uint32(i))
C=Fn6361(m,l0,B,9249443,b,b+8,b+6)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C== -1{goto h
}
E=int32(*_i16(a,uint32(b)+6))
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b)+8)
H=Fn6974(m,i,E,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if 0<=H{goto i
}
j:K= *_i32(a,uint32(b))
Fn11415(m,K)
a=m.M
L=m.ExcPending
if L==0{*_i32(a,uint32(l1)+8)=2
goto a
}
b:return
h: *_i32(a,uint32(l1)+8)=2
goto a
k:N= *_i32(a,uint32(b))
Fn11415(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(i))
Q=int32(*_u16(a,uint32(P)+148))
if Q==1{goto l
}
ad= *_i32(a,uint32(b)+12)
Fn6985(m,l0,l1,i,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
i:J= *_i32(a,uint32(e-1328))
if J==0{goto k
}
goto j
l:R=int32(*_u16(a,uint32(b)+6))
S= *_i32(a,uint32(b)+12)
c=Fn11436(m)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
o=0
*_i32(a,uint32(c)+12)=o
*_i32(a,uint32(c)+8)=S
*_u16(a,uint32(c)+4)=uint16(R)
*_i32(a,uint32(c))=5005
U= *_i32(a,uint32(i))
V=int32(*_u8(a,uint32(U)+200))
*_u8(a,uint32(c)+16)=uint8(V)
p=e-17756
W= *_i32(a,uint32(p))
if W==o{goto m
}
q=e-17752
X= *_i32(a,uint32(q))
*_i32(a,uint32(X)+12)=c
*_i32(a,uint32(q))=c
n:f= *_i32(a,uint32(l0)+16)
Y=int32(*_u8(a,uint32(l0)+24))
if Y!=10{goto o
}
k= *_i32(a,uint32(f)+8)
ab= *_i32(a,uint32(f)+12)
s= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+4)=ab
*_i32(a,uint32(l1))=k
if s&65280==0{goto a
}
ac= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ac+1
goto a
m: *_i32(a,uint32(p))=c
*_i32(a,uint32(e-17752))=c
goto n
o:Z= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=r
*_i32(a,uint32(l1)+4)=Z
*_i32(a,uint32(l1))=f
if r&65280==0{goto a
}
aa= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aa+1
goto a
e: *_i32(a,uint32(l1)+8)=2
goto a
p:aq= *_i32(a,uint32(b))
Fn11415(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as= *_i32(a,uint32(j))
at=int32(*_u16(a,uint32(as)+148))
if at==1{goto q
}
aG= *_i32(a,uint32(b)+12)
Fn6985(m,l0,l1,j,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
goto a
f:an= *_i32(a,uint32(g-1328))
if an==0{goto p
}
goto g
q:au=int32(*_u16(a,uint32(b)+6))
av= *_i32(a,uint32(b)+12)
d=Fn11436(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
u=0
*_i32(a,uint32(d)+12)=u
*_i32(a,uint32(d)+8)=av
*_u16(a,uint32(d)+4)=uint16(au)
*_i32(a,uint32(d))=5005
ax= *_i32(a,uint32(j))
ay=int32(*_u8(a,uint32(ax)+200))
*_u8(a,uint32(d)+16)=uint8(ay)
v=g-17756
az= *_i32(a,uint32(v))
if az==u{goto r
}
w=g-17752
aA= *_i32(a,uint32(w))
*_i32(a,uint32(aA)+12)=d
*_i32(a,uint32(w))=d
s:h= *_i32(a,uint32(l0)+16)
aB=int32(*_u8(a,uint32(l0)+24))
if aB!=10{goto t
}
l= *_i32(a,uint32(h)+8)
aE= *_i32(a,uint32(h)+12)
y= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=y
*_i32(a,uint32(l1)+4)=aE
*_i32(a,uint32(l1))=l
if y&65280==0{goto a
}
aF= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aF+1
goto a
r: *_i32(a,uint32(v))=d
*_i32(a,uint32(g-17752))=d
goto s
t:aC= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=aC
*_i32(a,uint32(l1))=h
if x&65280==0{goto a
}
aD= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aD+1
goto a
}
func Fn7439(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,K,b,v,i,q,n,o,w,x,j,g,L,y,N,r int32
var z,A,B,O,k,h,P,C,Q,D,s,R,E,S,T,F int32
var G,e,c,d,f,U,p,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,H,aj,t,I,J,ak,u,al,am,an,ao int32
var ap int32
var aq int64
_=S
l=0
K=m.G0
b=K-256
m.G0=b
v=b+224
i=l
q=l
n=l
o=l
w= -1
d:if w!=1{goto e
}
e=i
c=q
d=n
f=o
f:U=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if U==1{goto g
}
W=1
*(*uint8)(unsafe.Add(a,_consts[56]))=uint8(W)
*_i32(a,uint32(b)+240)=d
*_i32(a,uint32(b)+244)=e
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+252)=f
X=Fn12020(m,0,27997048,b+192,2,b+208)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto h
}
aa=int32(*_u8(a,uint32(b)+200))
if aa!=0{goto b
}
*_i32(a,uint32(b)+200)=1
b:ab=0
*(*uint8)(unsafe.Add(a,_consts[56]))=uint8(ab)
i: *_i32(a,uint32(b)+244)=e
*_i32(a,uint32(b)+240)=d
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+252)=f
Fn13803(m,b+208)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+244)=e
*_i32(a,uint32(b)+240)=d
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+252)=f
Fn13803(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[57]))=d
ae=1
*(*uint8)(unsafe.Add(a,_consts[58]))=uint8(ae)
*_i32(a,uint32(b)+240)=d
*_i32(a,uint32(b)+244)=e
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+252)=f
af=Fn7440(m,b+192)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+244)=e
*_i32(a,uint32(b)+240)=d
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+252)=f
Fn13803(m,b+192)
a=m.M
ah=m.ExcPending
if ah==0{m.G0=b+256
return af
}
a:ai=int32(m.ExcTag)
aq=int64(m.ExcVals[0])
m.ExcPending=0
if ai==0{goto j
}
m.ExcPending=1
k:return 0
e:x= *_i32(a,uint32(l1)+4)
if x&64!=0{goto l
}
*_i32(a,uint32(b)+240)=n
*_i32(a,uint32(b)+244)=i
*_i32(a,uint32(b)+248)=q
*_i32(a,uint32(b)+252)=o
j= *_i32(a,uint32(l1)+16)
g=Fn11462(m,(j+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(g)+16)=j
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
y=g+20
if j!=0{goto m
}
n:N=0
*_u8(a,uint32(j+y))=uint8(N)
r=g
z=22
A=g
o: *_i32(a,uint32(b)+208)=A
if z&64!=0{goto p
}
B=262
q: *_i32(a,uint32(b)+216)=B
O=int32(*_u8(a,uint32(l2)+4))
if O&64!=0{goto r
}
*_i32(a,uint32(b)+240)=n
*_i32(a,uint32(b)+244)=i
*_i32(a,uint32(b)+248)=v
*_i32(a,uint32(b)+252)=r
k= *_i32(a,uint32(l2)+16)
h=Fn11462(m,(k+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(h)+16)=k
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
C=h+20
if k!=0{goto s
}
t:Q=0
*_u8(a,uint32(C+k))=uint8(Q)
D=h
s=h
u: *_i32(a,uint32(b)+224)=s
R= *_i32(a,uint32(s)+4)
if R&64!=0{goto v
}
E=262
w: *_i32(a,uint32(b)+232)=E
S=28089328
T= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=b+16
F=b+16
G=b+12
if G==0{goto x
}
*_i32(a,uint32(F)+4)=1
*_i32(a,uint32(F))=G
e=D
c=v
d=T
f=r
goto f
l:r=o
z=x
A=l1
goto o
m:base.MemoryCopy(m,y,l1+20,j)
goto n
p:B=6
goto q
r:D=i
s=l2
goto u
s:base.MemoryCopy(m,C,l2+20,k)
goto t
v:E=6
goto w
x:base.Wasm_trap_unreachable()
for{}
g:p=0
*(*uint8)(unsafe.Add(a,_consts[56]))=uint8(p)
*_i32(a,uint32(b)+200)=p
*_i32(a,uint32(b)+240)=d
*_i32(a,uint32(b)+244)=e
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+252)=f
Fn10898(m,p,2,8662288,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto i
h: *_i32(a,uint32(b)+244)=e
*_i32(a,uint32(b)+240)=d
*_i32(a,uint32(b)+248)=c
*_i32(a,uint32(b)+252)=f
Fn13803(m,b+192)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+200)=0
goto b
j:H=int32(aq)
m.G0=b
aj= *_i32(a,uint32(H+4))
t= *_i32(a,uint32(H))
I=b+12
J= *_i32(a,uint32(t)+4)
if J==0{goto c
}
if I==0{goto c
}
ak= *_i32(a,uint32(t))
if ak==I{goto y
}
u=0
z:if u!=0{goto A
}
Fn14365(m,t,aj)
a=m.M
ap=m.ExcPending
if ap!=0{goto k
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
y:u=J
goto z
A:al= *_i32(a,uint32(b)+252)
am= *_i32(a,uint32(b)+248)
an= *_i32(a,uint32(b)+244)
ao= *_i32(a,uint32(b)+240)
i=an
q=am
n=ao
o=al
w=u
goto d
}
func Fn7954(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,C,D,E,F,G,H,I,J,K,L,N,O,P,Q int32
var R,S,T,r,f,U,k,h,V,l,W,d,n,s,c,t int32
var u,o,v,X,i,g,Y,j,Z,aa,ab,w,ac,ad,ae,af int32
var ag,ah,x int32
var p,ai,q,aj,ak,al,am,y,z,an,ao,A,B int64
_=ac
e=m.G0
b=e+ -64
m.G0=b
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+-44))=e+ -32
*_i32(a,uint32(e+-48))=e+ -8
*_i32(a,uint32(b)+12)=e+ -28
*_i32(a,uint32(b)+8)=e+ -4
*_i32(a,uint32(b)+4)=e+ -16
*_i32(a,uint32(b))=e+ -24
D=Fn11538(m,C,8543743,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto e
}
p= *_i64(a,uint32(b)+40)
if p<=15{goto f
}
if 65<=uint64(p){goto g
}
ai= *_i64(a,uint32(b)+48)
if ai<0{goto h
}
O= *_i32(a,uint32(b)+36)
if O!=8{goto i
}
R= *_i32(a,uint32(b)+32)
if R!=32{goto j
}
r=base.I32_wrap_i64(p)
f=Fn11462(m,(r+28)&248)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(f)+16)=r
q=0
*_i64(a,uint32(f)+8)=q
*_i64(a,uint32(f))=94489280513
k=f+20
h= *_i32(a,uint32(b)+40)
aj= *_i64(a,uint32(b)+48)
V= *_i32(a,uint32(b)+60)
l= *_i32(a,uint32(b)+56)
W=m.G0
d=W-32
m.G0=d
*_i64(a,uint32(d)+24)=q
*_i64(a,uint32(d)+8)=q
*_i64(a,uint32(d))=aj
ak= *_i64(a,uint32(V))
*_i64(a,uint32(d)+16)=ak
if uint32(h-65)<=4294967246{goto k
}
n=d+16
if 4294967232<=uint32(h-65){goto l
}
d:m.G0=d+32
af= *_i32(a,uint32(b)+40)
ag=0
*_u8(a,uint32(k+af))=uint8(ag)
*_i32(a,uint32(l1))=f
ah= *_i32(a,uint32(f)+4)
if ah&64!=0{goto m
}
x=262
n: *_i32(a,uint32(l1)+8)=x
b:m.G0=b- -64
return
a:return
e:F= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
f:H= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11514(m,H,1,9249260,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
g:J= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11514(m,J,1,9175711,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
h:L= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11514(m,L,2,9434711,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
i:P= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11514(m,P,3,8839243,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
j:S= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11514(m,S,4,8838290,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
k: *(*int32)(unsafe.Add(a,_consts[44]))=28
goto d
l:s=m.G0
c=(s-512)& -64
m.G0=c
if k==0{goto c
}
if uint32((h-65)&255)<=191{goto c
}
if l==0{goto c
}
if l==0{goto c
}
if d==0{goto o
}
al= *_i64(a,uint32(d)+8)
am= *_i64(a,uint32(d))
y=al^ -7276294671716946913
z=am^5840696475078001361
p:if n==0{goto q
}
an= *_i64(a,uint32(n)+8)
ao= *_i64(a,uint32(n))
A=an^6620516959819538809
B=ao^2270897969802886507
r:t=0
base.MemoryFill(m,c- -64,t,int32(293))
*_i64(a,uint32(c)+56)=A
*_i64(a,uint32(c)+48)=B
*_i64(a,uint32(c)+40)=y
*_i64(a,uint32(c)+32)=z
*_i64(a,uint32(c)+24)= -6534734903238641935
*_i64(a,uint32(c)+16)=4354685564936845355
*_i64(a,uint32(c)+8)= -4942790177534073029
*_i64(a,uint32(c))=base.I64_extend_i32_u(h)|8192^7640891576939301128
u=96
base.MemoryFill(m,c+416,t,u)
o=c+384
base.MemoryCopy(m,o,l,int32(32))
v=128
base.MemoryCopy(m,c+u,o,v)
*_i32(a,uint32(c)+352)=v
X=m.G0
i=X-16
*_i32(a,uint32(i)+12)=o
g=0
s:Y= *_i32(a,uint32(i)+12)
j=0
*_u8(a,uint32(Y+g))=uint8(j)
Z= *_i32(a,uint32(i)+12)
*_u8(a,uint32(Z+g+1))=uint8(j)
aa= *_i32(a,uint32(i)+12)
*_u8(a,uint32(aa+g+2))=uint8(j)
ab= *_i32(a,uint32(i)+12)
*_u8(a,uint32(ab+g+3))=uint8(j)
w=g+4
if 128!=w{g=w
goto s
}
ac=Fn36903(m,c,k,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
m.G0=s
goto d
c:Fn37036(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:y= -7276294671716946913
z=5840696475078001361
goto p
q:A=6620516959819538809
B=2270897969802886507
goto r
m:x=6
goto n
}
func Fn8506(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aX,b,ai,aj,aY,aZ,a0,a1,a2,f,o,a3,a4,C,D,a5 int32
var ak,a6,E,F,a7,al,G,p,q,g,a8,am,a9,H,I,ba int32
var an,bb,J,K,bc,ao,v,ap,h,L,bd,aq,ar,w,c,be int32
var N,as,bf,bg,at,bh,bi,x,bj,au,bk,av,bl,bm,y,bn int32
var bo,bp,aw,bq,br,bs,bt,bu,bv,bw,bx,ax,by,bz,bA,bB int32
var ay,bC,bD,bE,bF,bG,bH,az,r,O,z,bI,P,Q,s,aA int32
var R,aB,aC,aD,S,bJ,aE,aF,aG,bK,i,bL,bM,bN,bO,bP int32
var bQ,aH,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,aI,b2,b3 int32
var b4,b5,d,j,b6,aJ,b7,T,U,b8,aK,b9,V,W,ca,aL int32
var e,aM,cb,cc,X,Y,cd,aN,Z,aa,ce,aO,k,t,u,l int32
var cf,aP,cg,ab,ac,ch,aQ,ci,ad,ae,cj,aR,A,aS,n,af int32
var ck,cl,cm int32
var cn,aT,aU,co,aV,ag,aW,ah,B,cp int64
_,_,_,_,_,_,_,_,_=aZ,bv,bC,bG,bL,bN,bW,bZ,cl
aX=m.G0
b=aX-48
m.G0=b
ai= *_i32(a,uint32(l0)+24)
if ai<=0{goto v
}
a1=Fn13257(m,ai)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l2)+8)=775
*_i32(a,uint32(l2))=a1
f=l0- -64
o= *_i32(a,uint32(l0)+20)
a3=int32(*_u8(a,uint32(l0)+8))
if a3&4!=0{goto w
}
if o!=0{goto x
}
*_i32(a,uint32(f))=0
k:p=0
q= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(f))
a8= *_i32(a,uint32(l0)+8)
am=a8&4
if am!=0{goto y
}
if uint32(q)<=uint32(g){h=p
goto c
}
bb= *_i32(a,uint32(l0)+16)
J=g
K=bb+g<<5+8
z:bc=int32(*_u8(a,uint32(K)))
if bc!=0{v=J
goto l
}
ao=J+1
if q!=ao{J=ao
K=K+32
goto z
}
h=p
c:L=h
A:if L==0{goto b
}
bd= *(*int32)(unsafe.Add(a,_consts[2]))
if bd!=0{goto b
}
if l1==1{goto B
}
aq=12
C:ar=L
D:w= *_i32(a,uint32(ar))
c= *_i32(a,uint32(w))
be= *_i32(a,uint32(c))
*_i32(a,uint32(c))=be+1
N= *_i32(a,uint32(w)+8)
as= *_i32(a,uint32(w)+16)
*_i32(a,uint32(b)+16)=as
bf= *_i32(a,uint32(w)+12)
*_i32(a,uint32(b)+12)=bf
*_i32(a,uint32(b)+8)=N
if as&65280!=0{goto E
}
F:at= *_i32(a,uint32(c)+16)
bh= *_i32(a,uint32(at)+284)
bi= *_i32(a,uint32(bh)+4)
x=0
Fn12023(m,bi,c,at,b+24,x,x,x,x)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
au=int32(*_u8(a,uint32(b)+32))
if au==0{goto m
}
Fn13803(m,b+24)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if au!=3{goto m
}
av= *_i32(a,uint32(c)+16)
bl= *_i32(a,uint32(av)+284)
bm= *_i32(a,uint32(bl+aq))
y=0
Fn12023(m,bm,c,av,b+24,y,y,y,y)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=int32(*_u8(a,uint32(b)+32))
if bo!=0{goto G
}
bp= *_i32(a,uint32(c))
aw=bp-1
*_i32(a,uint32(c))=aw
if aw==0{goto H
}
br= *_i32(a,uint32(c)+4)
if br&-1008!=0{goto n
}
Fn13207(m,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
n:Fn13803(m,b+8)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *(*int32)(unsafe.Add(a,_consts[60]))
bv=Fn11970(m,bu,9000979,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
b:m.G0=b+48
return
v:if l1==1{goto I
}
aj=8418371
J: *_i32(a,uint32(b))=aj
aY= *(*int32)(unsafe.Add(a,_consts[60]))
aZ=Fn11991(m,aY,0,8640701,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
I:aj=8485641
goto J
a:return
i: *_i32(a,uint32(f))=G
goto k
o:G=o
goto i
x:a6= *_i32(a,uint32(l0)+16)
E=0
F=a6+8
K:a7=int32(*_u8(a,uint32(F)))
if a7!=0{G=E
goto i
}
al=E+1
if o!=al{E=al
F=F+32
goto K
}
goto o
L:a4= *_i32(a,uint32(l0)+16)
C=0
D=a4+8
M:a5=int32(*_u8(a,uint32(D)))
if a5!=0{G=C
goto i
}
ak=C+1
if o!=ak{C=ak
D=D+16
goto M
}
goto o
w:if o!=0{goto L
}
*_i32(a,uint32(f))=0
goto k
l:if uint32(q)<=uint32(v){h=p
goto c
}
ap= *_i32(a,uint32(l0)+16)
if am!=0{goto N
}
h=ap+v<<5
goto c
y:if uint32(q)<=uint32(g){h=p
goto c
}
a9= *_i32(a,uint32(l0)+16)
H=g
I=a9+g<<4+8
O:ba=int32(*_u8(a,uint32(I)))
if ba!=0{v=H
goto l
}
an=H+1
if q!=an{H=an
I=I+16
goto O
}
h=p
goto c
N:L=ap+v<<4
goto A
B:aq=8
goto C
P:cl=Fn11970(m,ay,8640736,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
E:bg= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bg+1
goto F
p:if aU&2!=0{goto Q
}
bY= *_i32(a,uint32(l2))
bZ=Fn13301(m,bY,b+24)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
j:b1= *_i32(a,uint32(c))
aI=b1-1
*_i32(a,uint32(c))=aI
if aI==0{goto R
}
b3= *_i32(a,uint32(c)+4)
if b3&-1008!=0{goto q
}
Fn13207(m,c)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
q:Fn13803(m,b+8)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
d= *_i32(a,uint32(l0)+20)
j= *_i32(a,uint32(f))
b6= *_i32(a,uint32(l0)+8)
aJ=b6&4
if aJ!=0{goto S
}
if uint32(d)<=uint32(j){goto d
}
b9= *_i32(a,uint32(l0)+16)
V=j
W=b9+j<<5+8
T:ca=int32(*_u8(a,uint32(W)))
if ca!=0{e=V
goto r
}
aL=V+1
if d!=aL{V=aL
W=W+32
goto T
}
d:t=0
u= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(f))
cf= *_i32(a,uint32(l0)+8)
aP=cf&4
if aP!=0{goto U
}
if uint32(u)<=uint32(l){n=t
goto e
}
ci= *_i32(a,uint32(l0)+16)
ad=l
ae=ci+l<<5+8
V:cj=int32(*_u8(a,uint32(ae)))
if cj!=0{A=ad
goto s
}
aR=ad+1
if u!=aR{ad=aR
ae=ae+32
goto V
}
n=t
e:af=n
W:if af==0{goto b
}
ck= *(*int32)(unsafe.Add(a,_consts[2]))
if ck==0{ar=af
goto D
}
goto b
m:aT= *_i64(a,uint32(l0)+72)
if base.I32_wrap_i64(aT&1)!=0{goto X
}
*_i32(a,uint32(b)+32)=1
aU=aT
goto p
G:cn= *_i64(a,uint32(l0)+72)
aU=cn
goto p
H:Fn13596(m,c)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto n
X:bx= *_i32(a,uint32(c))
ax=bx-1
*_i32(a,uint32(c))=ax
if ax==0{goto Y
}
bz= *_i32(a,uint32(c)+4)
if bz&-1008!=0{goto t
}
Fn13207(m,c)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
t:Fn13803(m,b+8)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[60]))
if l1!=1{goto P
}
bC=Fn11970(m,ay,8640777,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
Y:Fn13596(m,c)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto t
Q:bE=int32(*_u8(a,uint32(b)+16))
switch bE-4{case 0:goto Z
default:case 2:goto aa
}
Fn13803(m,b+24)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(c))
aH=bQ-1
*_i32(a,uint32(c))=aH
if aH==0{goto ab
}
bS= *_i32(a,uint32(c)+4)
if bS&-1008!=0{goto u
}
Fn13207(m,c)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
u:Fn13803(m,b+8)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *(*int32)(unsafe.Add(a,_consts[61]))
bW=Fn11970(m,bV,9259963,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
aa:az= *_i32(a,uint32(l2))
r= *_i32(a,uint32(b)+8)
O=int32(*_i8(a,uint32(r)+20))
if 57<O{goto h
}
z= *_i32(a,uint32(r)+16)
if O<=47{goto ac
}
ad:P=r+20
Q=b+40
s=0
aA=int32(*_u8(a,uint32(P)))
R=base.B2i32(aA==45)
aB=P+R
aV=int64(*_i8(a,uint32(aB)))
if base.B2i32(1<uint32(z))&base.B2i32(aV==48)!=0{i=s
goto f
}
if 19<z-R{i=s
goto f
}
ag=aV-48
*_i64(a,uint32(Q))=ag
if aA==45{goto ae
}
aC=1
af:if z!=aC{goto ag
}
B=ag
ah:bK=int32(*_u8(a,uint32(P)))
if bK==45{goto ai
}
if B<0{i=s
goto f
}
aj:i=1
f:if i==0{goto h
}
cp= *_i64(a,uint32(b)+40)
bL=Fn13303(m,az,cp,b+24)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto j
Z:bF= *_i32(a,uint32(l2))
co= *_i64(a,uint32(b)+8)
bG=Fn13303(m,bF,co,b+24)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto j
h:bN=Fn13286(m,az,r,b+24)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto j
ac:if O!=45{goto h
}
bI=int32(*_u8(a,uint32(r)+21))
if uint32((bI-58)&255)<246{goto h
}
goto ad
ae:aC=2
goto af
ag:aD=R^ -1+z
aW=ag
S=aB+1
ak:bJ=int32(*_u8(a,uint32(S)))
aE=bJ-48
if 9<uint32(aE&255){i=s
goto f
}
ah=aW*10+base.I64_extend_i32_u(aE)&255
*_i64(a,uint32(Q))=ah
aF=1
aG=aD-aF
if aG!=0{aD=aG
aW=ah
S=S+aF
goto ak
}
B=ah
goto ah
ai:if B-1<0{i=s
goto f
}
*_i64(a,uint32(Q))=0-B
goto aj
ab:Fn13596(m,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto u
R:Fn13596(m,c)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto q
r:if uint32(d)<=uint32(e){goto d
}
aM=d-1
if aJ!=0{goto al
}
if e==aM{k=d
goto g
}
cc= *_i32(a,uint32(l0)+16)
Z=cc+e<<5+40
aa=e+1
am:ce=int32(*_u8(a,uint32(Z)))
if ce==0{goto an
}
k=aa
g: *_i32(a,uint32(f))=k
goto d
S:if uint32(d)<=uint32(j){goto d
}
b7= *_i32(a,uint32(l0)+16)
T=j
U=b7+j<<4+8
ao:b8=int32(*_u8(a,uint32(U)))
if b8!=0{e=T
goto r
}
aK=T+1
if d!=aK{T=aK
U=U+16
goto ao
}
goto d
ap:X=cb+e<<4+24
Y=e+1
aq:cd=int32(*_u8(a,uint32(X)))
if cd==0{goto ar
}
k=Y
goto g
al:if e==aM{k=d
goto g
}
cb= *_i32(a,uint32(l0)+16)
goto ap
ar:aN=Y+1
if aN!=d{X=X+16
Y=aN
goto aq
}
k=d
goto g
an:aO=aa+1
if aO!=d{Z=Z+32
aa=aO
goto am
}
k=d
goto g
s:if uint32(u)<=uint32(A){n=t
goto e
}
aS= *_i32(a,uint32(l0)+16)
if aP!=0{goto as
}
n=aS+A<<5
goto e
U:if uint32(u)<=uint32(l){n=t
goto e
}
cg= *_i32(a,uint32(l0)+16)
ab=l
ac=cg+l<<4+8
at:ch=int32(*_u8(a,uint32(ac)))
if ch!=0{A=ab
goto s
}
aQ=ab+1
if u!=aQ{ab=aQ
ac=ac+16
goto at
}
n=t
goto e
as:af=aS+A<<4
goto W
}
func Fn8693(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,k,B,l,C,D,n,E,F,G,H,I,J,e,K,L int32
var o,N,c,p,O,q,P,d,r,Q,s,R,S,j,t,T int32
var U,V,W,f,X,Y,u,Z,g,aa,ab,v,ac,ad,ae,h int32
var af,ag,w,ah,i,ai,aj,x,ak,y,al,am,an,z,ao,ap int32
var aq,ar,as,at int32
var A int64
_,_=E,G
b= *(*int32)(unsafe.Add(a,_consts[62]))
if b!=0{goto l
}
m:Fn13313(m,28000456)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[63]))
if n!= -1{goto n
}
o:F=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if F!=1{goto e
}
G=Fn14212(m,6,9324597)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13706(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn13705(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[72]))
if e==0{goto e
}
K=int32(*_u8(a,uint32(e)+4))
if K&64!=0{goto f
}
L= *_i32(a,uint32(e))
o=L-1
*_i32(a,uint32(e))=o
if o!=0{goto f
}
Fn11415(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
f: *(*int32)(unsafe.Add(a,_consts[72]))=0
e:c= *(*int32)(unsafe.Add(a,_consts[65]))
if c!=0{goto p
}
q:d= *(*int32)(unsafe.Add(a,_consts[66]))
if d!=0{goto r
}
s:S=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if S==1{goto t
}
u:t= *(*int32)(unsafe.Add(a,_consts[70]))
if t!=0{goto v
}
w:T=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if T!=0{goto x
}
y:V= *(*int32)(unsafe.Add(a,_consts[73]))
if V!=0{goto z
}
A:f= *(*int32)(unsafe.Add(a,_consts[74]))
if f!=0{goto B
}
C: *(*int32)(unsafe.Add(a,_consts[75]))=0
g= *(*int32)(unsafe.Add(a,_consts[76]))
if g!=0{goto D
}
E: *(*int32)(unsafe.Add(a,_consts[77]))=0
ad= *(*int32)(unsafe.Add(a,_consts[78]))
if ad!=0{goto F
}
G:h= *(*int32)(unsafe.Add(a,_consts[79]))
if h!=0{goto H
}
I: *(*int32)(unsafe.Add(a,_consts[80]))=0
i= *(*int32)(unsafe.Add(a,_consts[81]))
if i!=0{goto J
}
K: *(*int32)(unsafe.Add(a,_consts[82]))=0
y= *(*int32)(unsafe.Add(a,_consts[83]))
if y!=0{goto L
}
M:z= *(*int32)(unsafe.Add(a,_consts[84]))
if z!=0{goto N
}
O:ar=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if ar!=0{goto P
}
g:Fn13803(m,28000880)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
A= -1
*(*int64)(unsafe.Add(a,_consts[86]))=A
*(*int64)(unsafe.Add(a,_consts[87]))=A
return 0
l:k= *_i32(a,uint32(b)+4)
if k&64!=0{goto b
}
B= *_i32(a,uint32(b))
l=B-1
*_i32(a,uint32(b))=l
if l!=0{goto b
}
if k&128!=0{goto Q
}
Fn11415(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[62]))=0
goto m
Q:Fn38023(m,b)
a=m.M
goto b
a:return 0
n:E=Fn13998(m,n)
a=m.M
goto o
p:p= *_i32(a,uint32(c)+4)
if p&64!=0{goto c
}
O= *_i32(a,uint32(c))
q=O-1
*_i32(a,uint32(c))=q
if q!=0{goto c
}
if p&128!=0{goto R
}
Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c: *(*int32)(unsafe.Add(a,_consts[65]))=0
goto q
R:Fn38023(m,c)
a=m.M
goto c
r:r= *_i32(a,uint32(d)+4)
if r&64!=0{goto d
}
Q= *_i32(a,uint32(d))
s=Q-1
*_i32(a,uint32(d))=s
if s!=0{goto d
}
if r&128!=0{goto S
}
Fn11415(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[66]))=0
goto s
S:Fn38023(m,d)
a=m.M
goto d
t:j=0
*(*int32)(unsafe.Add(a,_consts[68]))=j
*(*int32)(unsafe.Add(a,_consts[69]))=j
*(*uint8)(unsafe.Add(a,_consts[67]))=uint8(j)
goto u
v:Fn38023(m,t)
a=m.M
*(*int32)(unsafe.Add(a,_consts[70]))=0
goto w
x:Fn13803(m,28000416)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[71]))=0
goto y
z:Fn9390(m,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[88]))=0
*(*int32)(unsafe.Add(a,_consts[73]))=0
goto A
B:X=int32(*_u8(a,uint32(f)+4))
if X&64!=0{goto h
}
Y= *_i32(a,uint32(f))
u=Y-1
*_i32(a,uint32(f))=u
if u!=0{goto h
}
Fn11415(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h: *(*int32)(unsafe.Add(a,_consts[74]))=0
goto C
D:aa=int32(*_u8(a,uint32(g)+4))
if aa&64!=0{goto i
}
ab= *_i32(a,uint32(g))
v=ab-1
*_i32(a,uint32(g))=v
if v!=0{goto i
}
Fn11415(m,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i: *(*int32)(unsafe.Add(a,_consts[76]))=0
goto E
F:Fn9390(m,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[89]))=0
*(*int32)(unsafe.Add(a,_consts[78]))=0
goto G
H:af=int32(*_u8(a,uint32(h)+4))
if af&64!=0{goto j
}
ag= *_i32(a,uint32(h))
w=ag-1
*_i32(a,uint32(h))=w
if w!=0{goto j
}
Fn11415(m,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j: *(*int32)(unsafe.Add(a,_consts[79]))=0
goto I
J:ai=int32(*_u8(a,uint32(i)+4))
if ai&64!=0{goto k
}
aj= *_i32(a,uint32(i))
x=aj-1
*_i32(a,uint32(i))=x
if x!=0{goto k
}
Fn11415(m,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
k: *(*int32)(unsafe.Add(a,_consts[81]))=0
goto K
L:Fn13518(m,y)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[83]))
Fn11415(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[83]))=0
goto M
N:Fn13313(m,z)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[84]))
Fn11415(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[84]))=0
goto O
P:Fn8758(m,28001568,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto g
goto g
}
func Fn8811(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,aO,e,P,ag,aP,D,aQ,ah,ai,aR,aj,E,aS,aT,ak int32
var Q,aU,al,aV,aW,am,an,ao,ap,n,o,p,q,aX,r,aY int32
var aZ,a0,a1,a2,a3,aq,ar,a4,k,b,a5,a6,a7,a8,f,a9 int32
var F,ba,s,bb,bc,t,u,G,H,v,as,bd,be,d,bf,at int32
var I,au,av,g,J,w,aw,R,ax,bg,S,ay,bh,az,T,aA int32
var U,K,V,aB,aC,aD,aE,W,X,Y,Z,aa,ab,L,x,N int32
var h,ac,y,l,i,z,A,ad,B,aF,aG,C,j,ae,aH,bi int32
var aI,af,bj,aJ,aK,aL,aM,bk,bl,bm,bn int32
var bo,O,aN,bp int64
_=bl
c=0
aO=m.G0
e=aO-16
m.G0=e
*_i64(a,uint32(e)+8)=0
P= *_i32(a,uint32(l0)+28)
if uint32(P-4)<=4294967292{goto q
}
D=l0+48
aQ=int32(*_u8(a,uint32(l0)+56))
if aQ!=6{goto r
}
aj= *_i32(a,uint32(D))
if aj!=0{E=aj
goto h
}
ak=0
s:if P==1{r=c
goto b
}
Q=l0- -64
aU=int32(*_u8(a,uint32(l0)+72))
if aU==4{goto t
}
al=2
aV=Fn11526(m,Q,e+8,al)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto i
}
n=Q
o=9
p=al
q=0
c:Fn11503(m,o,p,0,q,n)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e:m.G0=e+16
return
b:O= *_i64(a,uint32(e)+8)
if O&-24!=0{goto u
}
Fn11185(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if r!=0{goto v
}
a3=int32(*_u8(a,uint32(e)+8))
if a3&16!=0{k=c
goto f
}
aq= *(*int32)(unsafe.Add(a,_consts[90]))
if aq!=0{k=aq
goto f
}
ar=Fn11243(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=ar
k=ar
f:b=Fn11241(m,ak+20,9137603,base.I32_wrap_i64(O)&1|8,0,k)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if b==0{goto w
}
a7=Fn13254(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a7
f=Fn11229(m,b,-1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if f==0{goto j
}
F=f+20
ba= *_i32(a,uint32(f)+16)
s=F+ba
if f==0{goto x
}
bc= *_i32(a,uint32(f)+16)
t=f+20
u=bc
y:G= *_i32(a,uint32(b)+100)
if G&4!=0{goto z
}
if G&8!=0{goto A
}
be=Fn37982(m,t,10,u)
a=m.M
d=be
d:if d==0{goto B
}
bf= *_i32(a,uint32(b)+100)
at=bf&8
if at!=0{goto C
}
I=10
D:au=0
if O&2!=0{goto E
}
W=d
X=c
Y=au
Z=c
aa=I
ab=0
k:x=W
h=ab
y=F
i=X
A=Y
B=Z
L=x
N=h
ac=y
l=i
z=A
ad=B
g:switch N{case 0:goto F
case 1:goto G
default:}
if l==s{goto l
}
if ad!=0{goto l
}
C=l
j=s
ae=0
aH=1
H:if aH&1==0{goto I
}
Fn11564(m,l1,base.I64_extend_i32_s(z),C,j-C)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aI=z+1
af=Fn37982(m,j,aa&255,s-j)
a=m.M
if af!=0{goto m
}
bj= *(*int32)(unsafe.Add(a,_consts[91]))
aJ=af
aK=j
aL=aI
aM=bj
J:x=aJ
h=2
y=C
i=aK
A=aL
B=aM
L=x
N=h
ac=y
l=i
z=A
ad=B
goto g
q:ag=1
Fn11502(m,ag,3)
a=m.M
aP=m.ExcPending
if aP==0{n=c
o=ag
p=c
q=0
goto c
}
a:return
h:aS= *_i32(a,uint32(E)+16)
aT=Fn37997(m,E+20)
a=m.M
if aS==aT{ak=E
goto s
}
n=D
o=9
p=1
q=16
goto c
r:ah=1
ai=Fn11520(m,D,ah)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ai!=0{E=ai
goto h
}
n=D
o=9
p=ah
q=16
goto c
i:am=3
if P!=am{r=c
goto b
}
an=l0+80
ao=9
ap=int32(*_u8(a,uint32(l0)+88))
if ap==ao{goto K
}
if ap==1{r=c
goto b
}
n=an
o=ao
p=am
q=15
goto c
t:bo= *_i64(a,uint32(Q))
*_i64(a,uint32(e)+8)=bo
goto i
K:r=an
goto b
u:Fn11511(m,2,8883798,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto e
v:a0= *(*int32)(unsafe.Add(a,_consts[92]))
a1=Fn13505(m,r,8450230,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
k=a1
goto f
w:Fn11186(m,k)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
j:bl=Fn11207(m,b,3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn11186(m,k)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto e
n:W=aB
X=aC
Y=aD
Z=aE
aa=I
ab=2
goto k
B:W=d
X=s
Y=0
Z=c
aa=10
ab=1
goto k
x:bb= *_i32(a,uint32(b)+128)
aN= *_i64(a,uint32(b)+136)
bp= *_i64(a,uint32(b)+144)
t=bb+base.I32_wrap_i64(aN)
u=base.I32_wrap_i64(bp-aN)
goto y
z:H=Fn37982(m,t,13,u)
a=m.M
v=Fn37982(m,t,10,u)
a=m.M
if H==0{goto o
}
if v==H+1{goto o
}
if uint32(v)<uint32(H){goto L
}
as=0
M:if as==0{*_i32(a,uint32(b)+100)=G&-13|8
d=H
goto d
}
N: *_i32(a,uint32(b)+100)=G& -5
d=v
goto d
o:if v!=0{goto N
}
d=0
goto d
L:as=v
goto M
A:bd=Fn37982(m,t,13,u)
a=m.M
d=bd
goto d
C:I=13
goto D
E:av= *(*int32)(unsafe.Add(a,_consts[91]))
g=d
J=F
w=au
aw=av
R=av
O:if aw!=0{aB=g
aC=J
aD=w
aE=R
goto n
}
ax=0
if at!=0{S=ax
goto p
}
if g==F{S=0
goto p
}
bg=int32(*_u8(a,uint32(g-1)))
S=base.B2i32(bg==13)
p:ay=S+J
if base.B2i32(ay==g)&base.B2i32(O&4!=0)==0{goto P
}
T=w
aA=ax
U=R
Q:K=g+1
V=Fn37982(m,K,I,s-K)
a=m.M
if V!=0{g=V
J=K
w=T
aw=aA
R=U
goto O
}
aB=V
aC=K
aD=T
aE=U
goto n
P:Fn11564(m,l1,base.I64_extend_i32_s(w),J,g-ay)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[91]))
T=w+1
aA=az
U=az
goto Q
m:x=af
h=0
y=j
i=j
A=aI
B=ae
L=x
N=h
ac=y
l=i
z=A
ad=B
goto g
l:Fn11415(m,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto j
G:aG= *(*int32)(unsafe.Add(a,_consts[91]))
C=ac
j=l
ae=aG
aH=base.B2i32(aG==0)
goto H
F:aF=1
h=aF
i=L+aF
N=h
l=i
goto g
I:aJ=L
aK=C
aL=z
aM=ae
goto J
goto m
}
func Fn9199(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,Z,b,h,z,aa,A,ab,ac,k,ad,ae,af,ag,B,C int32
var D,E,l,n,F,G,ah,o,p,q,r,ai,H,I,J,s int32
var t,aj,ak,c,u,i,K,v,L,al,N,am,an,ao,ap,aq int32
var O,d,ar,f,as,at,au,P,av,Q,w,aw,ax,ay,R,az int32
var S,aA,T,U,aB,aC,g,aD,aE,V,aF,aG int32
var x,aH,y,j float64
var aI,W,X,Y int64
e=0
Z=m.G0
b=Z-48
m.G0=b
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=e
h= *_i32(a,uint32(l0)+28)
if uint32(h-4)<=4294967292{goto l
}
A=l0+48
ab=int32(*_u8(a,uint32(l0)+56))
if ab==9{goto m
}
n:B= *(*int32)(unsafe.Add(a,_consts[2]))
if B!=0{goto o
}
C=14
p:D=1
if B!=0{goto q
}
E=9
r:o=E
p=A
q=C
r=D
d:Fn11503(m,o,r,0,q,p)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:m.G0=b+48
return
s:Fn11511(m,2,8884188,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
e:if base.F64_lt(j,float64(0))!=0{t=0
goto f
}
if base.F64_ge(j,float64(1.844674407370955e+13))!=0{t=0
goto f
}
W=base.I64_trunc_sat_f64_u(base.F64_mul(j,float64(1e+06)))
X=1000000
Y=base.I64_div_u_s(W,X)
*_i64(a,uint32(b)+24)=Y
*_i64(a,uint32(b)+32)=W-Y*X
t=b+24
f:Fn11185(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=m.G0
c=ak-80
m.G0=c
u=0
base.MemoryFill(m,c+12,u,int32(68))
*_i32(a,uint32(c)+24)=t
*_i32(a,uint32(c)+8)=3
if s!=0{goto t
}
i=u
u:if i!=0{goto v
}
K=u
w:v=b+16
if v!=0{goto x
}
L=0
y:al=K|L
*_u8(a,uint32(c)+12)=uint8(al)
N=Fn11214(m,l,7,0,c+8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if N==0{goto z
}
O=N
A:m.G0=c+80
d= *_i32(a,uint32(b)+44)
if O!=0{goto g
}
ar= *_i32(a,uint32(b)+20)
if ar==0{goto g
}
if d==0{goto h
}
f= *_i32(a,uint32(s))
as= *_i32(a,uint32(f)+24)
if as!=0{goto B
}
Fn13804(m,f+8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
P= *_i32(a,uint32(b)+44)
*_i32(a,uint32(f)+8)=P
av= *_i32(a,uint32(P)+4)
if av&64!=0{goto C
}
Q=262
D: *_i32(a,uint32(f)+16)=Q
h:w= *_i32(a,uint32(b)+20)
aw= *_i32(a,uint32(w)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=aw
ax=int32(*_u16(a,uint32(w)+80))
ay=ax|16
*_u16(a,uint32(w)+80)=uint16(ay)
E:Fn11188(m,l)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g= *_i32(a,uint32(b)+16)
if g==0{goto b
}
aD=int32(*_u8(a,uint32(g)+4))
if aD&64!=0{goto b
}
aE= *_i32(a,uint32(g))
V=aE-1
*_i32(a,uint32(g))=V
if V!=0{goto b
}
Fn11415(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
i:if 18437736874454810624<=uint64(base.I64_reinterpret_f64(y)<<1){goto s
}
if h==3{goto F
}
J=0
G:s=J
j=y
goto e
H:aH= *_f64(a,uint32(n))
y=aH
goto i
j:aI= *(*int64)(unsafe.Add(a,_consts[93]))
s=I
j=base.F64_convert_i64_s(aI)
goto e
I:if h==3{goto J
}
H=0
K:I=H
goto j
l:z=1
Fn11502(m,z,3)
a=m.M
aa=m.ExcPending
if aa==0{o=z
p=e
q=e
r=e
goto d
}
a:return
k:l= *_i32(a,uint32(k)+20)
if h==1{I=0
goto j
}
n=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==5{goto H
}
if F==1{goto I
}
G=2
x=Fn11529(m,n,G)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if base.F64_eq(x,x)!=0{y=x
goto i
}
o=9
p=n
q=21
r=G
goto d
m:ac= *(*int32)(unsafe.Add(a,_consts[94]))
k= *_i32(a,uint32(A))
ad= *_i32(a,uint32(k)+16)
if ac==ad{goto k
}
ae= *(*int32)(unsafe.Add(a,_consts[95]))
af= *_i32(a,uint32(k)+16)
if ae==af{goto k
}
Fn11510(m,1,8987137,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto n
o:C=0
goto p
q:E=D
goto r
J:H=l0+80
goto K
F:J=l0+80
goto G
t:i=b+44
goto u
v:K=2
goto w
x:L=4
goto y
z:an= *_i32(a,uint32(c)+52)
*_i32(a,uint32(b+20))=an
if i!=0{goto L
}
M:if v!=0{goto N
}
O:aq= *_i32(a,uint32(c)+72)
O=aq
goto A
L:ao= *_i32(a,uint32(c)+64)
*_i32(a,uint32(i))=ao
goto M
N:ap= *_i32(a,uint32(c)+68)
*_i32(a,uint32(v))=ap
goto O
g:if d==0{goto c
}
R= *_i32(a,uint32(d)+4)
if R&64!=0{goto c
}
az= *_i32(a,uint32(d))
S=az-1
*_i32(a,uint32(d))=S
if S!=0{goto c
}
if R&128!=0{goto P
}
Fn11415(m,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c:T= *_i32(a,uint32(b)+16)
if T!=0{goto Q
}
U=8646096
R: *_i32(a,uint32(b))=U
Fn11193(m,l,0,2,1,12,8629057,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto E
B:Fn11619(m,f,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto h
C:Q=6
goto D
P:Fn38023(m,d)
a=m.M
goto c
Q:U=T+20
goto R
}
func Fn9230(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,aT,h,V,aU,W,aV,aW,C,aX,aY,aZ,a0,X,Y,Z int32
var aa,D,b,a1,ab,a2,a3,ac,E,a4,a5,ad,ae,a6,af,ag int32
var ah,F,G,H,I,a7,J,a8,e,c,a9,ba,d,f,ai,n int32
var aj,ak,w,bb,bc,al,am,K,L,bd,an,be,N,o,bf,bg int32
var ao,bh,k,O,x,ap,i,aq,ar,as,bi,bj,bk,y,at,p int32
var q,au,r,av,aw,z,bl,bm,ax,ay,P,Q,bn,az,bo,R int32
var s,bp,bq,aA,br,l,A,t,aB,aC,S,T,u,bs,bt,aD int32
var bu,bv,v,U,j,bw,aE,aF,bx,by,g,bz,aG,aH,bA int32
var bB,aI,aJ,aK,aL,bC,aM,bD,bE,aN,aO,bF,aP,bG,bH,aQ int64
var aR,aS,bI,bJ int64
B=0
aT=m.G0
h=aT-16
m.G0=h
V= *_i32(a,uint32(l0)+28)
if V&-2!=2{goto v
}
W=l0+48
aV=int32(*_u8(a,uint32(l0)+56))
if aV==9{goto w
}
x:X=1
Y= *(*int32)(unsafe.Add(a,_consts[2]))
if Y!=0{goto y
}
Z=9
z:if Y!=0{goto A
}
aa=14
B:F=Z
G=aa
H=X
I=W
h:Fn11503(m,F,H,0,G,I)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
i:m.G0=h+16
return
j:aI= *_i64(a,uint32(h)+8)
if aI<0{goto C
}
if aI==0{goto D
}
E:Fn11185(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
aJ=4026531840
aK= *_i64(a,uint32(h)+8)
if aJ<=aK{goto F
}
aL=aK
G:d=base.I32_wrap_i64(aL)
if d==0{g=0
goto b
}
if c!=0{goto H
}
x=0
I:if x!=0{t=x
goto e
}
bD= *_i64(a,uint32(b)+144)
bE= *_i64(a,uint32(b)+136)
ap=base.I32_wrap_i64(bD-bE)
if uint32(d)<=uint32(ap){t=x
goto e
}
i=ap
J:aq=d-i
ar= *_i32(a,uint32(b)+152)
if uint32(aq)<uint32(ar){goto K
}
as=ar
L:bi=Fn11209(m,b,as+i)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!= -1{goto k
}
bk=int32(*_u8(a,uint32(b)+81))
if bk&2==0{goto k
}
g=0
b:if g!=0{goto M
}
aH=2
N: *_i32(a,uint32(l1)+8)=aH
Fn11188(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto i
l:a8= *_i32(a,uint32(J)+16)
e=J+20
c=a8
goto j
v:Fn11502(m,2,3)
a=m.M
aU=m.ExcPending
if aU==0{F=1
G=B
H=B
I=B
goto h
}
a:return
m:D=l0- -64
b= *_i32(a,uint32(C)+20)
a1=int32(*_u8(a,uint32(l0)+72))
if a1==4{goto O
}
ab=2
a2=Fn11526(m,D,h+8,ab)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto n
}
af=ab
ag=D
ah=0
P:F=9
G=ah
H=af
I=ag
goto h
w:aW= *(*int32)(unsafe.Add(a,_consts[94]))
C= *_i32(a,uint32(W))
aX= *_i32(a,uint32(C)+16)
if aW==aX{goto m
}
aY= *(*int32)(unsafe.Add(a,_consts[95]))
aZ= *_i32(a,uint32(C)+16)
if aY==aZ{goto m
}
Fn11510(m,1,8987137,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto x
y:Z=X
goto z
A:aa=0
goto B
n:if V==2{goto Q
}
E=l0+80
a4=int32(*_u8(a,uint32(l0)+88))
if a4==6{goto R
}
ad=3
ae=Fn11520(m,E,ad)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if ae!=0{J=ae
goto l
}
af=ad
ag=E
ah=4
goto P
O:bB= *_i64(a,uint32(D))
*_i64(a,uint32(h)+8)=bB
goto n
Q:ac=0
e=ac
c=ac
goto j
R:a5= *_i32(a,uint32(E))
J=a5
goto l
C:Fn11511(m,2,9434711,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto i
D: *_i64(a,uint32(h)+8)=8192
goto E
F:aL=aJ
goto G
f:j=Fn11474(m,(v+28)&-8)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if j==0{g=0
goto b
}
*_i32(a,uint32(j)+16)=v
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
aE=j+20
aF=Fn11211(m,b,aE,v)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(j)+16)=aF
if U!=0{goto S
}
T:by=0
*_u8(a,uint32(aF+aE))=uint8(by)
g=j
goto b
U:bu= *_i32(a,uint32(b)+128)
bv= *_i32(a,uint32(b)+136)
v=t-(bu+bv)
U=1
goto f
o:u=base.I32_wrap_i64(aR-aQ)
if base.B2i32(c==0)&base.B2i32(uint32(d)<=uint32(u))!=0{v=d
U=T
goto f
}
if uint32(d)<=uint32(u){goto p
}
bs=int32(*_u8(a,uint32(b)+80))
if bs&8!=0{goto p
}
g=0
goto b
g:bG= *_i64(a,uint32(b)+136)
bH= *_i64(a,uint32(b)+144)
T=S
aQ=bG
aR=bH
goto o
e:aB=0
aC=base.B2i32(t!=aB)
if c==aB{S=aC
goto g
}
if t!=0{goto U
}
S=aC
goto g
H:f=0
bC= *_i64(a,uint32(b)+144)
aM= *_i64(a,uint32(b)+136)
ai=base.I32_wrap_i64(bC-aM)
if uint32(d)<uint32(ai){goto V
}
n=ai
W:if uint32(n)<=uint32(f){k=f
goto c
}
aj=base.I32_wrap_i64(aM)
ak= *_i32(a,uint32(b)+128)
w=aj+(ak+f)
if c==1{goto X
}
al=n-f
if uint32(al)<uint32(c){k=f
goto c
}
am=n+ak+aj
if base.B2i32(1023<uint32(al))&base.B2i32(9<=uint32(c))==0{goto Y
}
bh=Fn13719(m,w,e,c,am)
a=m.M
k=bh
c:O=k
q:x=O
goto I
V:n=d
goto W
X:bb=int32(*_i8(a,uint32(e)))
bc=Fn37982(m,w,bb,n-f)
a=m.M
O=bc
goto q
Y:K=am-c
if uint32(K)<uint32(w){k=f
goto c
}
L=1
bd=int32(*_i8(a,uint32(e)))
an=c-L
be=int32(*_u8(a,uint32(e+an)))
N=w
Z:o=Fn37982(m,N,bd,K+L-N)
a=m.M
if o==0{k=f
goto c
}
bf=int32(*_u8(a,uint32(o+an)))
if be!=bf{goto r
}
bg=Fn37983(m,e+L,o+1,c-2)
a=m.M
if bg!=0{goto r
}
O=o
goto q
aa:k=f
goto c
r:ao=o+1
if uint32(ao)<=uint32(K){N=ao
goto Z
}
goto aa
ab:S=0
goto g
k:aN= *_i64(a,uint32(b)+144)
aO= *_i64(a,uint32(b)+136)
y=base.I32_wrap_i64(aN-aO)
if c==0{goto s
}
if i==y{goto s
}
at=i-(c-1)
if uint32(at)<=uint32(i){goto ac
}
p=0
ad:q=0
bF= *_i64(a,uint32(b)+144)
aP= *_i64(a,uint32(b)+136)
au=base.I32_wrap_i64(bF-aP)
if uint32(d)<uint32(au){goto ae
}
r=au
af:if uint32(r)<=uint32(p){l=q
goto d
}
av=base.I32_wrap_i64(aP)
aw= *_i32(a,uint32(b)+128)
z=av+(aw+p)
if c==1{goto ag
}
ax=r-p
if uint32(ax)<uint32(c){l=q
goto d
}
ay=r+aw+av
if base.B2i32(1023<uint32(ax))&base.B2i32(9<=uint32(c))==0{goto ah
}
br=Fn13719(m,z,e,c,ay)
a=m.M
l=br
d:A=l
t:if A!=0{t=A
goto e
}
ai:if uint32(y)<uint32(d){i=y
goto J
}
goto ab
K:as=aq
goto L
s:if i!=y{goto ai
}
T=0
aQ=aO
aR=aN
goto o
ac:p=at
goto ad
ae:r=d
goto af
ag:bl=int32(*_i8(a,uint32(e)))
bm=Fn37982(m,z,bl,r-p)
a=m.M
A=bm
goto t
ah:P=ay-c
if uint32(P)<uint32(z){l=q
goto d
}
Q=1
bn=int32(*_i8(a,uint32(e)))
az=c-Q
bo=int32(*_u8(a,uint32(e+az)))
R=z
aj:s=Fn37982(m,R,bn,P+Q-R)
a=m.M
if s==0{l=q
goto d
}
bp=int32(*_u8(a,uint32(s+az)))
if bo!=bp{goto u
}
bq=Fn37983(m,e+Q,s+1,c-2)
a=m.M
if bq!=0{goto u
}
A=s
goto t
ak:l=q
goto d
u:aA=s+1
if uint32(aA)<=uint32(P){R=aA
goto aj
}
goto ak
p:if u!=0{goto al
}
bt=int32(*_u8(a,uint32(b)+80))
if bt&8!=0{g=0
goto b
}
al:if uint32(d)<uint32(u){goto am
}
aD=u
an:v=aD
U=T
goto f
am:aD=d
goto an
S:aS=base.I64_extend_i32_u(c)
bI= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+136)=aS+bI
bJ= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+120)=bJ+aS
goto T
M: *_i32(a,uint32(l1))=g
bz=int32(*_u8(a,uint32(g)+4))
if bz&64!=0{goto ao
}
aG=262
ap:aH=aG
goto N
ao:aG=6
goto ap
}
func Fn10876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ac,b,n,ad,ae,af,s,B,C,ag,h,ah,o,ai,D,E int32
var aj,p,ak,t,F,al,am,an,i,ao,ap,G,aq,ar,as,j int32
var at,au,H,I,av,q,J,K,k,aw,ax,ay,az,L,aA,N int32
var O,u,v,w,aB,P,x,aC,aD,Q,aE,R,S,y,T,aF int32
var aG,z,aH,U,c,e,aI,aJ,aK,l,aL,aM,g,aN,V,W int32
var X,Y,aO,aP,A,Z,aQ,f,aR,aS,aT,aU,aV,aW,r,aa int32
var aX,ab,aY,d int32
_,_=ax,aC
ac=m.G0
b=ac-4112
m.G0=b
n=l2+l3
if base.I32_popcnt(l5)!=1{goto e
}
if l5&15==0{goto e
}
ad=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if ad==1{goto i
}
j:s=0
*(*uint8)(unsafe.Add(a,_consts[96]))=uint8(s)
if l1!=0{goto k
}
B=s
l: *_i32(a,uint32(n))=B
d=s
b:m.G0=b+4112
return d
e:C= -1
if l1==0{d=C
goto b
}
ag=int32(*_u8(a,uint32(l1)+20))
if ag==0{d=C
goto b
}
*_i64(a,uint32(b)+uint32(_consts[97]))=0
h=Fn11471(m,l1+20)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if h==0{goto d
}
o=h
m:ai=int32(*_u8(a,uint32(o)))
if ai==0{goto d
}
D=58
E=Fn37989(m,o,D)
a=m.M
aj=int32(*_u8(a,uint32(E)))
if aj==D{goto n
}
p=0
o:if p!=0{goto p
}
t=0
q:F=0
al=Fn10877(m,o,b,F,F,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto r
}
aq=Fn10878(m,b,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto s
}
Fn11415(m,h)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
j= *_i32(a,uint32(b)+uint32(_consts[97]))
if j==0{goto c
}
at=int32(*_u8(a,uint32(j)+4))
if at&64!=0{goto c
}
au= *_i32(a,uint32(j))
H=au-1
*_i32(a,uint32(j))=H
if H!=0{goto c
}
I=j
t:Fn11415(m,I)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d= -1
goto b
i:ae= *_i32(a,uint32(n))
Fn11415(m,ae)
a=m.M
af=m.ExcPending
if af==0{goto j
}
a:return 0
k:B=l1+20
goto l
c:d= -1
goto b
d:Fn11415(m,h)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
z= *_i32(a,uint32(b)+uint32(_consts[97]))
if z!=0{goto u
}
aQ= *(*int32)(unsafe.Add(a,_consts[98]))
f=aQ
f:aR=Fn11471(m,f+20)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if aT==1{goto v
}
w:aW=1
*(*uint8)(unsafe.Add(a,_consts[96]))=uint8(aW)
*_i32(a,uint32(n))=aR
r=0
aa= *_i32(a,uint32(f)+4)
if aa&64!=0{d=r
goto b
}
aX= *_i32(a,uint32(f))
ab=aX-1
*_i32(a,uint32(f))=ab
if ab!=0{d=r
goto b
}
if aa&128!=0{goto x
}
Fn11415(m,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d=r
goto b
n:p=E
goto o
p:ak=0
*_u8(a,uint32(p))=uint8(ak)
t=p+1
goto q
s:q= *_i32(a,uint32(b)+uint32(_consts[97]))
if q==0{goto y
}
K= *_i32(a,uint32(q)+16)
if K==0{goto z
}
k=K+1
aw= *_i32(a,uint32(b)+uint32(_consts[99]))
if uint32(aw)<=uint32(k){goto A
}
L=q
B:aA=58
*_u8(a,uint32(L+k+19))=uint8(aA)
N= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(N)+16)=k
O=N
u=k
C:v=Fn37997(m,b)
a=m.M
w=u+v
aB= *_i32(a,uint32(b)+uint32(_consts[99]))
if uint32(w)<uint32(aB){R=O
S=u
y=v
T=w
goto D
}
P=v
x=w
E:aC=Fn13743(m,b+4104,x,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Q= *_i32(a,uint32(b)+uint32(_consts[97]))
aE= *_i32(a,uint32(Q)+16)
R=Q
S=aE
y=P
T=x
D:if y!=0{goto F
}
G:aF= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(aF)+16)=T
if t!=0{o=t
goto m
}
goto d
r:Fn11415(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
i= *_i32(a,uint32(b)+uint32(_consts[97]))
if i==0{goto c
}
ao=int32(*_u8(a,uint32(i)+4))
if ao&64!=0{goto c
}
ap= *_i32(a,uint32(i))
G=ap-1
*_i32(a,uint32(i))=G
if G==0{I=i
goto t
}
goto c
y:J=Fn37997(m,b)
a=m.M
P=J
x=J
goto E
z:O=q
u=0
goto C
A:ax=Fn13743(m,b+4104,k,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+uint32(_consts[97]))
L=az
goto B
F:base.MemoryCopy(m,R+S+20,b,y)
goto G
u:aH= *_i32(a,uint32(z)+16)
U=0
*_u8(a,uint32(z+aH)+20)=uint8(U)
c= *_i32(a,uint32(b)+uint32(_consts[97]))
if c!=0{goto H
}
Z=U
I: *_i32(a,uint32(b)+uint32(_consts[97]))=0
f=Z
goto f
H:e= *_i32(a,uint32(c)+16)
aI= *_i32(a,uint32(b)+uint32(_consts[99]))
if uint32(aI)<=uint32(e){goto J
}
aJ=int32(*_u8(a,uint32(c)+4))
if aJ&64!=0{goto g
}
aK= *_i32(a,uint32(c))
if aK!=1{goto g
}
l=Fn11467(m,c,1,e,24)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i64(a,uint32(l)+8)=0
*_i32(a,uint32(l)+16)=e
aM= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=aM& -513
A=l
h: *_i32(a,uint32(b)+uint32(_consts[99]))=e
Z=A
goto I
J: *_i32(a,uint32(b)+uint32(_consts[97]))=0
f=c
goto f
g:g=Fn11462(m,(e+28)&-8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(g)+16)=e
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
V= *_i32(a,uint32(c)+16)
if uint32(e)<uint32(V){goto K
}
W=V
L:X=W+1
if X!=0{goto M
}
N:aO=int32(*_u8(a,uint32(c)+4))
if aO&64!=0{A=g
goto h
}
aP= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aP-1
A=g
goto h
K:W=e
goto L
M:Y=20
base.MemoryCopy(m,g+Y,c+Y,X)
goto N
v:aU= *_i32(a,uint32(n))
Fn11415(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto w
x:Fn38023(m,f)
a=m.M
d=r
goto b
}
func Fn11547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,U,V,W,i,h,X,r,o,Y,Z,aa,s,t,ab,j int32
var ac,u,ad,ae,v,p,k,w,af,e,f,x,ag,q,y,z int32
var ah,A,ai,B,C,D,l,E,n,F,G,H,I,J,K,b int32
var c,L,N,O,P,Q,R,S,T,aj,ak,d int32
var al,am,an,ao,ap,aq,ar,as,at,au int64
g=0
U=m.G0
V=m.G4
if U-V<65536{goto f
}
W=m.G0
i=W-16
m.G0=i
h= *_i32(a,uint32(l1)+16)
if h&268435539!=0{goto g
}
if h&4096!=0{goto c
}
Z=Fn11543(m,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z==0{goto c
}
*_i32(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)=1
d= -1
a:m.G0=i+16
return d
f:base.Wasm_trap_unreachable()
for{}
g:X= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(i))=X
if h&1!=0{o=9204602
goto d
}
if h&2!=0{o=9200894
goto d
}
if h&268435456!=0{goto h
}
r=9201108
i:o=r
d:Fn13876(m,0,o,i)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)=1
d= -1
goto a
h:r=9202714
goto i
b:return 0
c:s= *_i32(a,uint32(l1)+292)
if s==0{goto j
}
aj=m.T0[s].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=aj
d=g
goto a
j:t=Fn13602(m,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=t
j= *_i32(a,uint32(l1)+24)
if j==0{d=g
goto a
}
ac=int32(*_u8(a,uint32(l1)+19))
if ac&2==0{goto e
}
u= *_i32(a,uint32(l1)+216)
if u==0{goto e
}
ad= *(*int32)(unsafe.Add(a,_consts[100]))
ae= *_i32(a,uint32(ad+u))
v=ae
k:p=t+32
k= *_i32(a,uint32(v))
w=k+j<<4
af=int32(*_u8(a,uint32(l1)))
if af!=1{goto l
}
D=j&3
if D!=0{goto m
}
J=p
K=k
n:if uint32((j-1)&268435455)<3{d=g
goto a
}
b=J
c=K
o:an= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=an
ao= *_i64(a,uint32(c))
*_i64(a,uint32(b))=ao
L=24
ap= *_i64(a,uint32(c+L))
*_i64(a,uint32(b+L))=ap
N=16
aq= *_i64(a,uint32(c+N))
*_i64(a,uint32(b+N))=aq
O=40
ar= *_i64(a,uint32(c+O))
*_i64(a,uint32(b+O))=ar
P=32
as= *_i64(a,uint32(c+P))
*_i64(a,uint32(b+P))=as
Q=48
at= *_i64(a,uint32(c+Q))
*_i64(a,uint32(b+Q))=at
R=56
au= *_i64(a,uint32(c+R))
*_i64(a,uint32(b+R))=au
S= -64
T=c-S
if T!=w{b=b-S
c=T
goto o
}
d=g
goto a
e:v=l1+32
goto k
l:e=p
f=k
p:x=4
ag= *_i32(a,uint32(f+x))
q= *_i32(a,uint32(f))
y=8
z= *_i32(a,uint32(f+y))
*_i32(a,uint32(e+y))=z
*_i32(a,uint32(e+x))=ag
*_i32(a,uint32(e))=q
if z&65280!=0{goto q
}
r:A=12
ai= *_i32(a,uint32(f+A))
*_i32(a,uint32(e+A))=ai
B=16
C=f+B
if C!=w{e=e+B
f=C
goto p
}
d=g
goto a
q:ah= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ah+1
goto r
m:l=p
E=D
n=k
s:al= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=al
am= *_i64(a,uint32(n))
*_i64(a,uint32(l))=am
F=16
G=l+F
H=n+F
I=E-1
if I!=0{l=G
E=I
n=H
goto s
}
J=G
K=H
goto n
}
func Fn11927(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,n,o,ac,ad,C,ae,D,b,p,af,ag,ah,ai,E,d int32
var e,q,F,G,H,r,aj,I,ak,al,am,J,K,an,ao,j int32
var ap,aq,ar,s,t,L,f,g,u,N,O,P,v,as,Q,at int32
var au,av,R,S,aw,ax,k,ay,az,aA,w,x,T,U,h,i int32
var y,V,W,X,z,aB,Y,aC,aD,aE,Z,aa,aF,aG,l,aH int32
var aI,aJ,A,B,ab int32
var aK,aL,aM int64
c= *(*int32)(unsafe.Add(a,_consts[101]))
n= *_i32(a,uint32(c)+64)
*_i32(a,uint32(c)+64)=n+1
o= *(*int32)(unsafe.Add(a,_consts[102]))
if uint32(n)<uint32(o){goto i
}
*(*int32)(unsafe.Add(a,_consts[102]))=o<<2
ad= *_i32(a,uint32(c)+68)
C=Fn11463(m,ad,o*112)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(c)+68)=C
D=C
j:b=D+n*28
p=0
*_u16(a,uint32(b)+25)=uint16(p)
*_i64(a,uint32(b)+4)= -1
*_i64(a,uint32(b)+12)=4294967295
*_u8(a,uint32(b)+27)=uint8(p)
af= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(b)+20)=af
if l1==p{goto k
}
ai=55
*_u8(a,uint32(b)+24)=uint8(ai)
E=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(b)+25)=uint8(E)
if E==1{goto l
}
al= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+4)=al
b:L=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(b)+26)=uint8(L)
if L==1{goto m
}
au= *_i32(a,uint32(l2)+8)
T=au
n: *_i32(a,uint32(b)+8)=T
U=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(b)+27)=uint8(U)
if U==1{goto o
}
aD= *_i32(a,uint32(l0)+8)
ab=aD
p: *_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+12)=ab
return b
i:ac= *_i32(a,uint32(c)+68)
D=ac
goto j
a:return 0
k: *_i32(a,uint32(l0)+8)= -1
ag=2
*_u8(a,uint32(l0))=uint8(ag)
ah=54
*_u8(a,uint32(b)+24)=uint8(ah)
goto b
c:K= *_i32(a,uint32(l0)+8)
an=int32(*_u8(a,uint32(l0)+16))
if an!=6{s=K
goto d
}
ao= *(*int32)(unsafe.Add(a,_consts[105]))
j=m.T0[ao].(func(*base.Module,int32)int32)(m,K)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+8)=j
aq=int32(*_u8(a,uint32(j)+4))
if aq&64==0{s=j
goto d
}
ar=0
*_u8(a,uint32(l0)+17)=uint8(ar)
s=j
d:aK= *_i64(a,uint32(l0)+12)
t=J+e<<4
*_i32(a,uint32(t)+12)=0
*_i64(a,uint32(t)+4)=aK
*_i32(a,uint32(t))=s
*_i32(a,uint32(b)+4)=e
goto b
q:am= *_i32(a,uint32(d)+124)
J=am
goto c
l:d= *(*int32)(unsafe.Add(a,_consts[101]))
e= *_i32(a,uint32(d)+116)
*_i32(a,uint32(d)+116)=e+1
q= *(*int32)(unsafe.Add(a,_consts[104]))
if uint32(e)<uint32(q){goto q
}
F=q
G=q<<4
r:H=G+256
r=F+16
if uint32(r)<=uint32(e){F=r
G=H
goto r
}
*(*int32)(unsafe.Add(a,_consts[104]))=r
aj= *_i32(a,uint32(d)+124)
I=Fn11463(m,aj,H)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(d)+124)=I
J=I
goto c
e:S= *_i32(a,uint32(l2)+8)
aw=int32(*_u8(a,uint32(l2)+16))
if aw!=6{w=S
goto f
}
ax= *(*int32)(unsafe.Add(a,_consts[105]))
k=m.T0[ax].(func(*base.Module,int32)int32)(m,S)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l2)+8)=k
az=int32(*_u8(a,uint32(k)+4))
if az&64==0{w=k
goto f
}
aA=0
*_u8(a,uint32(l2)+17)=uint8(aA)
w=k
f:aL= *_i64(a,uint32(l2)+12)
x=R+g<<4
*_i32(a,uint32(x)+12)=0
*_i64(a,uint32(x)+4)=aL
*_i32(a,uint32(x))=w
T=g
goto n
s:av= *_i32(a,uint32(f)+124)
R=av
goto e
m:f= *(*int32)(unsafe.Add(a,_consts[101]))
g= *_i32(a,uint32(f)+116)
*_i32(a,uint32(f)+116)=g+1
u= *(*int32)(unsafe.Add(a,_consts[104]))
if uint32(g)<uint32(u){goto s
}
N=u
O=u<<4
t:P=O+256
v=N+16
if uint32(v)<=uint32(g){N=v
O=P
goto t
}
*(*int32)(unsafe.Add(a,_consts[104]))=v
as= *_i32(a,uint32(f)+124)
Q=Fn11463(m,as,P)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(f)+124)=Q
R=Q
goto e
g:aa= *_i32(a,uint32(l0)+8)
aF=int32(*_u8(a,uint32(l0)+16))
if aF!=6{A=aa
goto h
}
aG= *(*int32)(unsafe.Add(a,_consts[105]))
l=m.T0[aG].(func(*base.Module,int32)int32)(m,aa)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l0)+8)=l
aI=int32(*_u8(a,uint32(l)+4))
if aI&64==0{A=l
goto h
}
aJ=0
*_u8(a,uint32(l0)+17)=uint8(aJ)
A=l
h:aM= *_i64(a,uint32(l0)+12)
B=Z+i<<4
*_i32(a,uint32(B)+12)=0
*_i64(a,uint32(B)+4)=aM
*_i32(a,uint32(B))=A
ab=i
goto p
u:aE= *_i32(a,uint32(h)+124)
Z=aE
goto g
o:h= *(*int32)(unsafe.Add(a,_consts[101]))
i= *_i32(a,uint32(h)+116)
*_i32(a,uint32(h)+116)=i+1
y= *(*int32)(unsafe.Add(a,_consts[104]))
if uint32(i)<uint32(y){goto u
}
V=y
W=y<<4
v:X=W+256
z=V+16
if uint32(z)<=uint32(i){V=z
W=X
goto v
}
*(*int32)(unsafe.Add(a,_consts[104]))=z
aB= *_i32(a,uint32(h)+124)
Y=Fn11463(m,aB,X)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(h)+124)=Y
Z=Y
goto g
}
func Fn12296(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,f,S,k,o,z,A,B,b,p,T,U,V,g,W,C int32
var D,X,E,F,r,Y,Z,aa,s,ab,ac,G,ad,H,ae,af int32
var ag,ah,ai,h,aj,ak,al,am,an,I,ao,ap,c,i,aq,J int32
var ar,as,at,au,t,av,d,aw,K,L,ax,ay,l,az,aA,u int32
var aB,aC,aD,aE,aF,N,aG,v,aH,e,aI,aJ,q,w,aK,O int32
var aL,n,aM,x,aN,aO,y,P,aP,j,aQ,Q,aR,aS,aT,aU int32
var aV,aW int32
R=m.G0
f=R-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
S= *_i32(a,uint32(l1)+4)
k=l0+S
o=int32(*_u8(a,uint32(k)+8))
if o==7{goto k
}
if o==10{goto l
}
b=k
p=o
m:if p!=8{goto n
}
g= *_i32(a,uint32(b))
W= *_i32(a,uint32(g))
C=1
*_i32(a,uint32(g))=W+C
D= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(D)+12)
if X==C{goto o
}
E=0
p:F= *_i32(a,uint32(l1)+32)
r=l0+F
Y=int32(*_u8(a,uint32(r)+8))
switch Y{case 0:goto q
default:s=r
case 10:goto r
}
f:Fn12278(m,g,D+E,s,l1,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(g))
G=ac-1
*_i32(a,uint32(g))=G
if G!=0{goto b
}
Fn13596(m,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:aW= *_i32(a,uint32(l0))
m.G0=f+16
return aW+56
d:aU=int32(*_u8(a,uint32(l1)+27))
if aU==0{goto b
}
aV= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aV)+8)=1
goto b
c:i= *_i32(a,uint32(c))
aq= *_i32(a,uint32(i))
if uint32(aq)<2{goto s
}
J=Fn13279(m,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=J
as=int32(*_u8(a,uint32(i)+4))
if as&64!=0{t=J
goto g
}
at= *_i32(a,uint32(i))
*_i32(a,uint32(i))=at-1
au= *_i32(a,uint32(c))
t=au
g:av= *_i32(a,uint32(l1)+8)
d=Fn12280(m,t,av,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if d==0{goto d
}
K= *_i32(a,uint32(l1)+32)
L=l0+K
ax=int32(*_u8(a,uint32(L)+8))
if ax==0{goto t
}
l=L
u:az=int32(*_u8(a,uint32(d)+9))
if az==0{e=d
goto h
}
aA=int32(*_u8(a,uint32(d)+8))
if aA==10{goto v
}
v=d
w:aH= *_i32(a,uint32(v))
*_i32(a,uint32(f)+12)=aH
e=v
h:aI=int32(*_u8(a,uint32(l)+8))
if aI==10{goto x
}
q=l
y:w= *_i32(a,uint32(q))
aK= *_i32(a,uint32(q)+4)
O= *_i32(a,uint32(q)+8)
*_i32(a,uint32(e)+8)=O
*_i32(a,uint32(e)+4)=aK
*_i32(a,uint32(e))=w
if O&65280==0{n=e
goto i
}
aL= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aL+1
n=e
i:aM=int32(*_u8(a,uint32(l1)+27))
if aM==0{goto j
}
x= *_i32(a,uint32(n))
aN= *_i32(a,uint32(n)+4)
aO= *_i32(a,uint32(l1)+12)
y=l0+aO
P= *_i32(a,uint32(n)+8)
*_i32(a,uint32(y)+8)=P
*_i32(a,uint32(y)+4)=aN
*_i32(a,uint32(y))=x
if P&65280==0{goto j
}
aP= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aP+1
j:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aQ= *_i32(a,uint32(j))
Q=aQ-1
*_i32(a,uint32(j))=Q
if Q==0{goto z
}
aS= *_i32(a,uint32(j)+4)
if aS&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
k:c=k
goto c
l:z= *_i32(a,uint32(k))
A=z+8
B=int32(*_u8(a,uint32(z)+16))
if B==7{c=A
goto c
}
b=A
p=B
goto m
A:if uint32(p)<=2{goto B
}
Fn12279(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
n:if p!=6{goto A
}
T= *_i32(a,uint32(l1)+8)
U= *_i32(a,uint32(l1)+32)
Fn12277(m,b,T,l0+U,l1,l0)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return 0
o:E=16
goto p
r:aa= *_i32(a,uint32(r))
s=aa+8
goto f
q:Fn12090(m,F,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s=28089048
goto f
B:if o!=10{goto e
}
H= *_i32(a,uint32(k))
ae= *_i32(a,uint32(H)+24)
if ae==0{goto e
}
af=Fn12087(m,H)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto e
}
ah=int32(*_u8(a,uint32(l1)+27))
if ah&6==0{goto b
}
ai= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ai)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b))=h
ak=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if ak!=2{c=b
goto c
}
al= *_i32(a,uint32(h))
*_i32(a,uint32(h))=al+1
Fn13870(m,8192,9041323,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(h))
I=an-1
*_i32(a,uint32(h))=I
if I!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
s:t=i
goto g
t:Fn12090(m,K,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l=28089048
goto u
v:u= *_i32(a,uint32(d))
aB= *_i32(a,uint32(u)+24)
if aB!=0{goto C
}
N=u+8
aG=int32(*_u8(a,uint32(u)+17))
if aG==0{e=N
goto h
}
v=N
goto w
C:aC= *_i32(a,uint32(l0)+12)
aD= *_i32(a,uint32(aC)+4)
aE=Fn12092(m,d,l,8,int32(uint32(aD)>>31),f+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
n=aE
goto i
x:aJ= *_i32(a,uint32(l))
q=aJ+8
goto y
z:Fn13802(m,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
goto b
}
func Fn12445(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,p,q,K,L,c,b,i,N,O,P,Q,R,f,S,T int32
var U,V,h,W,r,s,t,X,d,j,k,Y,u,Z,aa,g int32
var ab,ac,ad,v,ae,af,ag,ah,ai,l,e,aj,w,ak,al,am int32
var an,n,ao,ap,aq,ar,x,as,at,au,av,aw,ax,o,ay,az int32
var aA,aB,y,aC,aD,z,aE,aF,aG,aH,A,aI,aJ,B,aK,C int32
var aL,D,aM,aN,E,aO,aP int32
var aQ,aR,F int64
var aS,aT,G,H,I float64
J= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+4)
q=l0+p
K=int32(*_u8(a,uint32(q)+8))
if K==0{goto h
}
c=q
i:b=l0+J
i= *_i32(a,uint32(l1)+16)
switch i-4{case 0:goto j
case 1:goto k
case 2:goto l
default:}
s=int32(*_u8(a,uint32(c)+8))
if s==10{goto m
}
d=c
j=s
n:if j&255==i{goto o
}
if i==7{goto p
}
at= *(*int32)(unsafe.Add(a,_consts[106]))
au=Fn13602(m,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=au
aw=int32(*_u8(a,uint32(d)+8))
switch aw-1{case 0:goto b
default:case 4:goto q
case 6:goto r
}
e:z=Fn13254(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b))
*_i32(a,uint32(aF)+24)=z
aG= *(*int32)(unsafe.Add(a,_consts[107]))
aH= *_i32(a,uint32(aG)+76)
A=Fn13285(m,z,aH,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=int32(*_u8(a,uint32(A)+9))
if aJ==0{goto b
}
B= *_i32(a,uint32(A))
aK= *_i32(a,uint32(B))
*_i32(a,uint32(B))=aK+1
b:aP= *_i32(a,uint32(l0))
return aP+28
h:Fn12090(m,p,l0)
a=m.M
L=m.ExcPending
if L==0{c=28089048
goto i
}
a:return 0
l:R=int32(*_u8(a,uint32(c)+8))
if R==6{goto s
}
U=Fn13655(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h=U
f: *_i32(a,uint32(b))=h
W= *_i32(a,uint32(h)+4)
if W&64!=0{goto t
}
r=262
u: *_i32(a,uint32(b)+8)=r
goto b
k:P=int32(*_u8(a,uint32(c)+8))
if P==5{goto v
}
aT=Fn13654(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
G=aT
w: *_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=G
goto b
j:N=int32(*_u8(a,uint32(c)+8))
if N==4{goto x
}
aR=Fn13641(m,c,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
F=aR
y: *_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=F
goto b
x:aQ= *_i64(a,uint32(c))
F=aQ
goto y
v:aS= *_f64(a,uint32(c))
G=aS
goto w
s:f= *_i32(a,uint32(c))
S=int32(*_u8(a,uint32(f)+4))
if S&64!=0{h=f
goto f
}
T= *_i32(a,uint32(f))
*_i32(a,uint32(f))=T+1
h=f
goto f
t:r=6
goto u
m:t= *_i32(a,uint32(c))
X=int32(*_u8(a,uint32(t)+16))
d=t+8
j=X
goto n
o:k= *_i32(a,uint32(d))
Y= *_i32(a,uint32(d)+4)
u= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=Y
*_i32(a,uint32(b))=k
if u&65280==0{goto b
}
Z= *_i32(a,uint32(k))
*_i32(a,uint32(k))=Z+1
goto b
c:C=Fn13254(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=C
D=Fn13300(m,C,0,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(D)+9))
if aN==0{goto b
}
E= *_i32(a,uint32(D))
aO= *_i32(a,uint32(E))
*_i32(a,uint32(E))=aO+1
goto b
p:switch j&255-1{case 0:goto z
default:goto c
case 4:goto A
case 7:}
g= *_i32(a,uint32(d))
ab= *_i32(a,uint32(g)+16)
ac= *(*int32)(unsafe.Add(a,_consts[108]))
if ab==ac{goto c
}
ad= *_i32(a,uint32(g)+24)
if ad!=0{goto d
}
v= *_i32(a,uint32(g)+20)
ae= *_i32(a,uint32(v)+100)
if ae!=0{goto d
}
af= *_i32(a,uint32(v)+56)
if af!=2583{goto d
}
ag= *_i32(a,uint32(g)+12)
if ag&-1073741824==1073741824{goto d
}
ah=Fn13539(m,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=ah
goto b
z: *_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
goto b
A:H= *_f64(a,uint32(d))
if base.F64_eq(H,H)!=0{goto c
}
Fn13644(m,7)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
d:l=1
e=Fn13592(m,d,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if e==0{*_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
goto b
}
w= *_i32(a,uint32(d))
ak= *_i32(a,uint32(w)+16)
al= *_i32(a,uint32(ak)+24)
if al!=0{n=l
goto g
}
am= *_i32(a,uint32(w)+20)
if am!=23768808{n=l
goto g
}
an=int32(*_u8(a,uint32(e)+4))
n=int32(uint32(an&32)>>5)
g:ao=Fn13345(m,e,n)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=ao
aq=int32(*_u8(a,uint32(e)+4))
if aq&64!=0{goto b
}
ar= *_i32(a,uint32(e))
x=ar-1
*_i32(a,uint32(e))=x
if x!=0{goto b
}
Fn13315(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
q:I= *_f64(a,uint32(d))
if base.F64_eq(I,I)!=0{goto e
}
Fn13644(m,8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto e
r:ax= *_i32(a,uint32(d))
o=Fn13344(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(o)+4))
if az&64!=0{goto B
}
y=o
C:aC= *_i32(a,uint32(b))
*_i32(a,uint32(aC)+24)=y
goto b
B:aA=Fn13279(m,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
y=aA
goto C
}
func Fn12528(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ad,f,E,d,s,ae,F,af,k,ag,ah,ai,aj,t,G,ak int32
var l,al,H,am,b,an,h,I,g,u,q,ao,v,w,n,J int32
var x,K,L,N,y,ap,O,P,Q,aq,j,ar,o,z,as,at int32
var au,av,aw,R,ax,ay,az,aA,p,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,S,aN,T,aO,aP,aQ,aR,aS,aT,aU,A int32
var aV,U,aW,V,aX,aY,aZ,W int32
var a0,X,B,Y,C,r,a1,a2,i,Z,a3,e,aa int64
var c,ab,D,ac float64
_,_=aD,aS
ad=m.G0
f=ad-32
m.G0=f
*_i32(a,uint32(l0))=l1
E= *_i32(a,uint32(l1)+4)
d=l0+E
s=int32(*_u8(a,uint32(d)+8))
ae=int32(*_u8(a,uint32(l1)+16))
if ae&1!=0{goto j
}
if s!=0{goto k
}
Fn12090(m,E,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
t=28089048
G=aj
l:if G&255==10{goto m
}
l=t
n:al=int32(*_u8(a,uint32(l)+9))
if al==0{b=l
goto f
}
H= *_i32(a,uint32(l))
am= *_i32(a,uint32(H))
*_i32(a,uint32(H))=am+1
b=l
f:an= *_i32(a,uint32(l1)+8)
h=l0+an
I=int32(*_u8(a,uint32(h)+8))
if I!=6{goto o
}
g= *_i32(a,uint32(h))
u=int32(*_i8(a,uint32(g)+20))
if 57<u{p=g
goto c
}
q= *_i32(a,uint32(g)+16)
if u<=47{goto p
}
q:v=g+20
w=f+24
n=0
J=int32(*_u8(a,uint32(v)))
x=base.B2i32(J==45)
K=v+x
X=int64(*_i8(a,uint32(K)))
if base.B2i32(1<uint32(q))&base.B2i32(X==48)!=0{j=n
goto d
}
if 19<q-x{j=n
goto d
}
B=X-48
*_i64(a,uint32(w))=B
if J==45{goto r
}
L=1
s:if q!=L{goto t
}
r=B
u:aq=int32(*_u8(a,uint32(v)))
if aq==45{goto v
}
if r<0{j=n
goto d
}
w:j=1
d:if j==0{p=g
goto c
}
a1= *_i64(a,uint32(f)+24)
aa=a1
x:aQ= *_i32(a,uint32(l1)+12)
aR= *_i32(a,uint32(l0+aQ))
aS=Fn13303(m,aR,aa,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e:aU= *_i32(a,uint32(l1)+8)
A=l0+aU
aV=int32(*_u8(a,uint32(A)+9))
if aV==0{goto g
}
U= *_i32(a,uint32(A))
aW= *_i32(a,uint32(U))
V=aW-1
*_i32(a,uint32(U))=V
if V!=0{goto g
}
aX= *_i32(a,uint32(A))
Fn13802(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
g:aZ= *_i32(a,uint32(l0))
W=aZ+28
y:m.G0=f+32
return W
j:switch s{case 0:goto z
default:case 10:goto A
}
B:k=Fn11437(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i64(a,uint32(k))=111669149698
*_i32(a,uint32(k)+24)=0
ah= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=778
a0= *_i64(a,uint32(d))
*_i32(a,uint32(d))=k
*_i32(a,uint32(k)+16)=ah
*_i64(a,uint32(k)+8)=a0
b=d
goto f
z: *_i32(a,uint32(d)+8)=1
goto B
A:F= *_i32(a,uint32(d))
af= *_i32(a,uint32(F))
*_i32(a,uint32(F))=af+1
b=d
goto f
a:return 0
k:t=d
G=s
goto l
m:ak= *_i32(a,uint32(t))
l=ak+8
goto n
b: *_i64(a,uint32(f)+24)=e
aa=e
goto x
C:Fn12533(m,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(b)+9))
if aM==0{goto e
}
S= *_i32(a,uint32(b))
aN= *_i32(a,uint32(S))
T=aN-1
*_i32(a,uint32(S))=T
if T!=0{goto e
}
aO= *_i32(a,uint32(b))
Fn13802(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto e
D:aI= *_i32(a,uint32(h))
Z= *_i64(a,uint32(aI)+8)
*_i64(a,uint32(f)+8)=Z
*_i64(a,uint32(f))=Z
Fn13870(m,2,9531794,f)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(h))
a3= *_i64(a,uint32(aK)+8)
e=a3
goto b
E:e=1
goto b
F:e=0
goto b
G:c= *_f64(a,uint32(h))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto H
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto I
}
i=base.I64_trunc_sat_f64_s(c)
h:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{e=i
goto b
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{e=i
goto b
}
if base.F64_eq(c,base.F64_convert_i64_s(i))!=0{e=i
goto b
}
Fn13652(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e=i
goto b
c:aB= *_i32(a,uint32(l1)+12)
aC= *_i32(a,uint32(l0+aB))
aD=Fn13286(m,aC,p,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto e
J:ar= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b))
z= *_i32(a,uint32(b)+8)
if z&65280!=0{goto K
}
L:Fn13870(m,8192,9081252,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn13803(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(b)+8)=z
*_i32(a,uint32(b)+4)=ar
*_i32(a,uint32(b))=o
av= *(*int32)(unsafe.Add(a,_consts[2]))
if av!=0{goto M
}
aA= *(*int32)(unsafe.Add(a,_consts[98]))
p=aA
goto c
N:a2= *_i64(a,uint32(h))
e=a2
goto b
o:switch I-1{case 0:goto J
case 1:goto F
case 2:goto E
case 3:goto N
case 4:goto G
default:goto C
case 8:goto D
}
p:if u!=45{p=g
goto c
}
ao=int32(*_u8(a,uint32(g)+21))
if uint32((ao-58)&255)<246{p=g
goto c
}
goto q
r:L=2
goto s
t:N=x^ -1+q
Y=B
y=K+1
O:ap=int32(*_u8(a,uint32(y)))
O=ap-48
if 9<uint32(O&255){j=n
goto d
}
C=Y*10+base.I64_extend_i32_u(O)&255
*_i64(a,uint32(w))=C
P=1
Q=N-P
if Q!=0{N=Q
Y=C
y=y+P
goto O
}
r=C
goto u
v:if r-1<0{j=n
goto d
}
*_i64(a,uint32(w))=0-r
goto w
K:as= *_i32(a,uint32(o))
*_i32(a,uint32(o))=as+1
goto L
M:if z&65280==0{goto i
}
aw= *_i32(a,uint32(o))
R=aw-1
*_i32(a,uint32(o))=R
if R!=0{goto i
}
ax= *_i32(a,uint32(b))
Fn13802(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
i:az= *_i32(a,uint32(l0))
W=az
goto y
H:Fn13653(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i=0
goto h
I:Fn13653(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
ab=float64(1.8446744073709552e+19)
D=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),ab)),c)
if base.F64_lt(D,float64(0))!=0{goto P
}
ac=D
Q:i=base.I64_trunc_sat_f64_u(ac)
goto h
P:ac=base.F64_add(D,ab)
goto Q
}
func Fn12789(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aK,k,aL,w,aM,o,aN,b,i,T,c,x,p,aO,y,z int32
var l,U,A,V,W,X,B,aP,Y,Z,aa,aQ,j,ab,aR,aS int32
var ac,aT,ad,aU,ae,af,q,aV,ag,C,D,ah,aW,aX,ai,aY int32
var aj,aZ,ak,al,r,a0,am,E,F,a1,a2,a3,a4,G,a5,an int32
var H,ao,s,t,ap,a6,a7,aq,I,ar,J,K,g,as,a8,L int32
var at,a9,ba,d,au,bb,av,aw,N,bc,bd,be,bf,bg,bh,bi int32
var bj,bk,f,bl,bm,bn,bo,bp,bq,e,br,O,bs,ax,bt,ay int32
var bu,bv,bw,bx,az,by,aA,bz,bA,aB,aC,bB,bC,bD,aD,aE int32
var bE,aF,bF,bG,h int32
var aG,P,aH,Q,u,v,bH,bI,n,bJ,bK,aI,bL,bM,R,bN int64
var bO,bP int64
var S,bQ,aJ float64
_,_,_=bz,bC,bL
aK=m.G0
k=aK-16
m.G0=k
*_i32(a,uint32(l0))=l1
aL= *_i32(a,uint32(l1)+8)
w=l0+aL
aM= *_i32(a,uint32(l1)+4)
o=l0+aM
aN=int32(*_u8(a,uint32(o)+8))
if aN==7{goto t
}
bm=int32(*_u8(a,uint32(l1)+16))
if bm&1==0{goto u
}
bp=Fn12784(m,o,w,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto c
}
e=bp
a:br= *_i32(a,uint32(l1)+4)
O=l0+br
bs=int32(*_u8(a,uint32(O)+9))
if bs==0{goto l
}
ax= *_i32(a,uint32(O))
bt= *_i32(a,uint32(ax))
ay=bt-1
*_i32(a,uint32(ax))=ay
if ay!=0{goto l
}
bu= *_i32(a,uint32(O))
Fn13802(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto c
}
l:bw= *(*int32)(unsafe.Add(a,_consts[2]))
if bw!=0{goto v
}
az=int32(*_u8(a,uint32(l1)+27))
if az!=18{goto w
}
if e!=0{goto x
}
bz=27830836
bA= *(*int32)(unsafe.Add(a,_consts[110]))
aB=bA-1
*(*int32)(unsafe.Add(a,_consts[110]))=aB
aC= *_i32(a,uint32(l1)+36)
if aB==0{goto y
}
z:bB=int32(*(*uint8)(unsafe.Add(a,_consts[111])))
if bB==1{aF=aC
goto m
}
h=aC
d:m.G0=k+16
return h
t:b= *_i32(a,uint32(o))
i=w
A:T=int32(*_u8(a,uint32(i)+8))
if T!=6{goto B
}
c= *_i32(a,uint32(i))
x=int32(*_i8(a,uint32(c)+20))
if 57<x{goto f
}
p= *_i32(a,uint32(c)+16)
if x<=47{goto C
}
D:y=c+20
z=k+8
l=0
U=int32(*_u8(a,uint32(y)))
A=base.B2i32(U==45)
V=y+A
aG=int64(*_i8(a,uint32(V)))
if base.B2i32(1<uint32(p))&base.B2i32(aG==48)!=0{j=l
goto e
}
if 19<p-A{j=l
goto e
}
P=aG-48
*_i64(a,uint32(z))=P
if U==45{goto E
}
W=1
F:if p!=W{goto G
}
u=P
H:aQ=int32(*_u8(a,uint32(y)))
if aQ==45{goto I
}
if u<0{j=l
goto e
}
J:j=1
e:if j==0{goto f
}
v= *_i64(a,uint32(k)+8)
ab=0
aR=int32(*_u8(a,uint32(b)+8))
if aR&4!=0{goto K
}
ad= *_i32(a,uint32(b)+16)
aU= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(ad+(aU|base.I32_wrap_i64(v))<<2))
if ae== -1{C=ab
goto h
}
af=ae
L:q=af+ad
bI= *_i64(a,uint32(q)+16)
if bI!=v{goto n
}
aV= *_i32(a,uint32(q)+24)
if aV!=0{goto n
}
D=q
o:g=D
i:as=1
a8=int32(*_u8(a,uint32(l1)+16))
if a8&as==0{goto M
}
if g==0{e=as
goto a
}
d=g
N:au=int32(*_u8(a,uint32(d)+8))
if au!=10{goto O
}
bl= *_i32(a,uint32(d))
d=bl+8
goto N
f:aI= *_i64(a,uint32(c)+8)
if aI==0{goto P
}
R=aI
Q:G= *_i32(a,uint32(b)+16)
a5= *_i32(a,uint32(b)+12)
an= *_i32(a,uint32(G+(a5|base.I32_wrap_i64(R))<<2))
if an== -1{goto R
}
H=an+G
ao= *_i32(a,uint32(H)+24)
if ao==c{J=H
goto p
}
s=H
t=ao
S:bN= *_i64(a,uint32(s)+16)
if bN!=R{goto j
}
if t==0{goto j
}
ap= *_i32(a,uint32(t)+16)
a6= *_i32(a,uint32(c)+16)
if ap!=a6{goto j
}
a7=Fn37983(m,t+20,c+20,ap)
a=m.M
if a7==0{J=s
goto p
}
j:aq= *_i32(a,uint32(s)+12)
if aq== -1{goto T
}
I=aq+G
ar= *_i32(a,uint32(I)+24)
if ar!=c{s=I
t=ar
goto S
}
J=I
p:K=J
q:g=K
goto i
U:a2=Fn12782(m,b,i,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto c
}
a4= *(*int32)(unsafe.Add(a,_consts[2]))
if a4==0{g=a2
goto i
}
e=0
goto a
V:a1= *_i32(a,uint32(i))
i=a1+8
goto A
W:n= *_i64(a,uint32(i))
*_i64(a,uint32(k)+8)=n
ah=0
aW=int32(*_u8(a,uint32(b)+8))
if aW&4!=0{goto X
}
aj= *_i32(a,uint32(b)+16)
aZ= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(aj+(aZ|base.I32_wrap_i64(n))<<2))
if ak== -1{E=ah
goto k
}
al=ak
Y:r=al+aj
bK= *_i64(a,uint32(r)+16)
if bK!=n{goto r
}
a0= *_i32(a,uint32(r)+24)
if a0!=0{goto r
}
F=r
s:g=F
goto i
B:switch T-4{case 0:goto W
default:goto U
case 6:goto V
}
C:if x!=45{goto f
}
aO=int32(*_u8(a,uint32(c)+21))
if uint32((aO-58)&255)<246{goto f
}
goto D
E:W=2
goto F
G:X=A^ -1+p
aH=P
B=V+1
Z:aP=int32(*_u8(a,uint32(B)))
Y=aP-48
if 9<uint32(Y&255){j=l
goto e
}
Q=aH*10+base.I64_extend_i32_u(Y)&255
*_i64(a,uint32(z))=Q
Z=1
aa=X-Z
if aa!=0{X=aa
aH=Q
B=B+Z
goto Z
}
u=Q
goto H
I:if u-1<0{j=l
goto e
}
*_i64(a,uint32(z))=0-u
goto J
h:D=C
goto o
K:bH=int64(*_u32(a,uint32(b)+20))
if uint64(v)<uint64(bH){goto aa
}
ab:D=0
goto o
aa:aS= *_i32(a,uint32(b)+16)
ac=aS+base.I32_wrap_i64(v)<<4
aT=int32(*_u8(a,uint32(ac)+8))
if aT!=0{C=ac
goto h
}
goto ab
ac:C=ab
goto h
n:ag= *_i32(a,uint32(q)+12)
if ag!= -1{af=ag
goto L
}
goto ac
k:F=E
goto s
X:bJ=int64(*_u32(a,uint32(b)+20))
if uint64(n)<uint64(bJ){goto ad
}
ae:F=0
goto s
ad:aX= *_i32(a,uint32(b)+16)
ai=aX+base.I32_wrap_i64(n)<<4
aY=int32(*_u8(a,uint32(ai)+8))
if aY!=0{E=ai
goto k
}
goto ae
af:E=ah
goto k
r:am= *_i32(a,uint32(r)+12)
if am!= -1{al=am
goto Y
}
goto af
c:return 0
P:bL=Fn13772(m,c)
a=m.M
bM= *_i64(a,uint32(c)+8)
R=bM
goto Q
R:K=0
goto q
T:K=0
goto q
M:L=0
if g==L{e=L
goto a
}
at=int32(*_u8(a,uint32(g)+8))
if uint32(at)<2{e=L
goto a
}
if at!=10{e=1
goto a
}
a9= *_i32(a,uint32(g))
ba=int32(*_u8(a,uint32(a9)+16))
e=base.B2i32(ba!=1)
goto a
O:switch au-3{case 0:goto g
case 1:goto ag
case 2:goto ah
case 3:goto ai
case 4:goto aj
case 5:goto ak
case 6:goto al
default:}
am:f=0
b:e=f^1
goto a
al:bk= *_i32(a,uint32(d))
bP= *_i64(a,uint32(bk)+8)
f=base.B2i32(bP!=0)
goto b
ak:bf= *_i32(a,uint32(d))
bg= *_i32(a,uint32(bf)+20)
bh= *_i32(a,uint32(bg)+72)
if bh==3658{goto an
}
bi=Fn13669(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto c
}
f=bi
goto b
aj:bd= *_i32(a,uint32(d))
be= *_i32(a,uint32(bd)+24)
f=base.B2i32(be!=0)
goto b
g:f=1
goto b
ai:av= *_i32(a,uint32(d))
aw= *_i32(a,uint32(av)+16)
if 1<uint32(aw){goto g
}
N=0
if aw==N{f=N
goto b
}
bc=int32(*_u8(a,uint32(av)+20))
if bc==48{f=N
goto b
}
goto g
ah:S= *_f64(a,uint32(d))
if base.F64_ne(S,S)!=0{goto ao
}
aJ=S
ap:if base.F64_ne(aJ,float64(0))!=0{goto g
}
goto am
ag:bO= *_i64(a,uint32(d))
f=base.B2i32(bO!=0)
goto b
ao:Fn13644(m,18)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
bQ= *_f64(a,uint32(d))
aJ=bQ
goto ap
an:f=1
goto b
u:bn=Fn12783(m,o,w,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto c
}
e=bn
goto a
v:bx= *_i32(a,uint32(l0))
h=bx
goto d
m:bF=Fn12112(m,l0,aF)
a=m.M
bG=m.ExcPending
if bG!=0{goto c
}
h=bF
goto d
aq:if e==0{goto ar
}
bC=27830836
bD= *(*int32)(unsafe.Add(a,_consts[110]))
aD=bD-1
*(*int32)(unsafe.Add(a,_consts[110]))=aD
aE= *_i32(a,uint32(l1)+36)
if aD==0{goto as
}
at:bE=int32(*(*uint8)(unsafe.Add(a,_consts[111])))
if bE!=1{h=aE
goto d
}
aF=aE
goto m
w:if az==34{goto aq
}
by= *_i32(a,uint32(l1)+12)
if e!=0{goto au
}
aA=2
av: *_i32(a,uint32(l0+by)+8)=aA
h=l1+28
goto d
au:aA=3
goto av
x:h=l1+56
goto d
y: *(*int32)(unsafe.Add(a,_consts[110]))=65536
m.Gophper.Yield(m)
a=m.M
goto z
ar:h=l1+56
goto d
as: *(*int32)(unsafe.Add(a,_consts[110]))=65536
m.Gophper.Yield(m)
a=m.M
goto at
}
func Fn13586(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,W,X,d,Y,t,Z,f,aa,ab,n,u,v,g,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,i,al,w,am,an,ao,ap,x,aq int32
var y,b,c,j,ar,o,as,at,au,av,z,A,aw,ax,B,ay int32
var az,p,k,C,aA,D,E,F,G,H,aB,I,aC,aD,l,J int32
var aE,h,K,aF,aG,L,aH,aI,aJ,aK,N,aL,aM,O,aN,P int32
var aO,aP,aQ,aR,aS,aT,q,aU,aV,aW,Q,aX,aY,r,s,aZ int32
var a0,R,a1,a2,a3,a4,S,a5,a6,T,a7,e int32
var U float64
_,_=ab,al
V=m.G0
W=m.G4
if V-W<65536{goto k
}
X=m.G0
d=X-32
m.G0=d
Y= *(*int32)(unsafe.Add(a,_consts[112]))
if uint32(d)<=uint32(Y){goto l
}
f=int32(*_u8(a,uint32(l0)+8))
aa=int32(*_u8(a,uint32(l1)+8))
if f!=aa{goto m
}
y=0
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if b==c{e=y
goto b
}
j= *_i32(a,uint32(b)+16)
ar= *_i32(a,uint32(c)+16)
if j!=ar{goto n
}
o= *_i32(a,uint32(b)+24)
if o!=0{goto c
}
as= *_i32(a,uint32(c)+24)
if as!=0{goto c
}
at= *_i32(a,uint32(b)+12)
if 1073741823<uint32(at){goto c
}
au= *_i32(a,uint32(c)+12)
if 1073741823<uint32(au){goto c
}
av= *_i32(a,uint32(j)+24)
if av==0{e=y
goto b
}
z= *_i32(a,uint32(b)+4)
if z&32!=0{goto o
}
*_i32(a,uint32(b)+4)=z|32
ax= *_i32(a,uint32(b))
B=1
*_i32(a,uint32(b))=ax+B
ay= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ay+B
az= *_i32(a,uint32(j)+24)
if 0<az{goto p
}
q:h=0
e:K= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(K)+4)
*_i32(a,uint32(K)+4)=aF& -33
aG= *_i32(a,uint32(b))
L=aG-1
*_i32(a,uint32(b))=L
if L==0{goto r
}
aI= *_i32(a,uint32(b)+4)
if aI&-1008!=0{goto f
}
Fn13207(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
f:aK= *_i32(a,uint32(c))
N=aK-1
*_i32(a,uint32(c))=N
if N==0{goto s
}
aM= *_i32(a,uint32(c)+4)
if aM&-1008==0{T=h
goto g
}
e=h
b:m.G0=d+32
return e
k:base.Wasm_trap_unreachable()
for{}
l:t=0
Fn13876(m,t,8711306,t)
a=m.M
Z=m.ExcPending
if Z==0{e=1
goto b
}
a:return 0
g:Fn13207(m,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
e=T
goto b
c:aN= *_i32(a,uint32(b))
P=1
*_i32(a,uint32(b))=aN+P
aO= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aO+P
aP= *_i32(a,uint32(b)+12)
if 1073741824<=uint32(aP){goto t
}
if o!=0{q=o
goto h
}
aS=Fn13538(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
q=aS
h:aU= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aU){goto u
}
Q= *_i32(a,uint32(c)+24)
if Q!=0{r=Q
goto i
}
aX=Fn13538(m,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
r=aX
i:s=Fn13686(m,q,r)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b))
R=a0-1
*_i32(a,uint32(b))=R
if R==0{goto v
}
a2= *_i32(a,uint32(b)+4)
if a2&-1008!=0{goto j
}
Fn13207(m,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
j:a4= *_i32(a,uint32(c))
S=a4-1
*_i32(a,uint32(c))=S
if S==0{goto w
}
a6= *_i32(a,uint32(c)+4)
if a6&-1008!=0{e=s
goto b
}
T=s
goto g
x:if f==8{goto y
}
O= -1
z:e=O
goto b
m:ab=base.B2i32(f==8)
if f==8{goto A
}
n=l1
B:u= *_i32(a,uint32(n))
if f==8{goto C
}
v=l0
D:g=int32(*_u8(a,uint32(v)+8))
ac= *_i32(a,uint32(u)+20)
ad= *_i32(a,uint32(ac)+72)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,u,d+16,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{goto E
}
F:if f==8{goto G
}
ao=Fn13685(m,l0,d+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
x=ao
H:Fn13803(m,d+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=x
goto b
A:n=l0
goto B
C:v=l1
goto D
E:if g&254!=4{goto x
}
ag= *_i32(a,uint32(n))
ah= *_i32(a,uint32(ag)+16)
ai= *_i32(a,uint32(ah)+4)
aj= *_i32(a,uint32(g<<2)+uint32(_consts[113]))
*_i32(a,uint32(d)+4)=aj
*_i32(a,uint32(d))=ai
Fn13870(m,8,8614725,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
i=4
al=base.B2i32(g==i)
if g==i{goto I
}
w=5
J: *_i32(a,uint32(d)+24)=w
if g==i{goto K
}
U=float64(1)
L: *_f64(a,uint32(d)+16)=U
goto F
I:w=i
goto J
K:U=float64(5e-324)
goto L
G:am=Fn13685(m,d+16,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
x=am
goto H
n:e=1
goto b
o:A=0
Fn13876(m,A,9332733,A)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e=1
goto b
p:p=0
k=j
C=0
M:aA= *_i32(a,uint32(k)+224)
D= *_i32(a,uint32(aA+p))
if D==0{l=k
goto d
}
E= *_i32(a,uint32(D))
F=c+E
G=int32(*_u8(a,uint32(F)+8))
H=b+E
aB=int32(*_u8(a,uint32(H)+8))
if aB!=0{goto N
}
if G==0{l=k
goto d
}
O:h=1
goto e
d:J=C+1
aE= *_i32(a,uint32(l)+24)
if J<aE{p=p+4
k=l
C=J
goto M
}
goto q
N:if G==0{goto O
}
I=Fn13685(m,H,F)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if I!=0{h=I
goto e
}
aD= *_i32(a,uint32(b)+16)
l=aD
goto d
r:Fn13596(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto f
s:Fn13596(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
e=h
goto b
y:O=1
goto z
t:aQ=Fn13497(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
q=aQ
goto h
u:aV=Fn13497(m,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
r=aV
goto i
v:Fn13596(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto j
w:Fn13596(m,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
e=s
goto b
}
func Fn14390(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,at,d,au,n,av,aw,D,ax,e,ay,g,o,az,E,aA int32
var aB,p,h,F,f,G,H,I,J,q,aC,aD,K,r,aE,s int32
var t,L,aF,aG,aH,i,N,O,aI,c,P,Q,R,S,u,aJ int32
var aK,T,v,aL,w,x,U,aM,aN,aO,j,V,W,X,Y,Z int32
var aa,y,aP,aQ,ab,z,aR,A,B,ac,aS,aT,aU,k,ad,ae int32
var aV,aW,af,aX,aY,aZ,a0,ag,a1,a2,a3,a4,a5,ah,a6,a7 int32
var a8,a9,ai,ba,bb,aj,bc,bd,be,bf,ak,bg,al,bh,bi,am int32
var bj,bk,bl,bm,bn,bo,an,l,ao,bp,bq,ap,br,bs,bt,aq int32
var bu,bv,bw,bx,by,ar,bz,bA,bB,as,bC,bD,bE,bF,bG,b int32
var bH,bI,bJ int64
C=0
at=m.G0
d=at-32
m.G0=d
au= *_i32(a,uint32(l1))
switch au-2{case 0:goto s
case 1:goto t
default:}
*_i32(a,uint32(l0)+4)=9311947
*_i32(a,uint32(l0))=7
c:b=0
a:m.G0=d+32
return b
e: *_i32(a,uint32(l0)+180)=0
*_i32(a,uint32(l0)+96)=3
b=1
goto a
f:bA=Fn14392(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
if bA==0{b=c
goto a
}
as=0
bC=Fn14393(m,l0,9510576,1,as,as)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
if bC==0{b=c
goto a
}
bE= *_i32(a,uint32(l0)+64)
if bE==0{goto e
}
bF=Fn14392(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
if bF==0{b=c
goto a
}
goto e
k:l=an
u:ao=0
bp=Fn14393(m,l0,9283972,1,ao,ao)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if bp==0{b=c
goto a
}
ap= *_i32(a,uint32(l))
br=Fn37997(m,ap)
a=m.M
bs=Fn14399(m,l0,ap,br)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if bs==0{b=c
goto a
}
aq= *_i32(a,uint32(l+4))
bu=Fn37997(m,aq)
a=m.M
bv=Fn14400(m,l0,aq,bu,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if bv==0{b=c
goto a
}
bx=Fn14392(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if bx==0{b=c
goto a
}
ar=l+8
bz= *_i32(a,uint32(l1)+12)
if ar!=bz{l=ar
goto u
}
goto f
s:bi= *_i32(a,uint32(l0)+180)
if bi==2{goto v
}
l:bn=Fn14424(m,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if bn==0{goto c
}
*_i32(a,uint32(l0)+96)=17
b=1
goto a
t:n= *_i32(a,uint32(l1)+4)
if n==0{goto m
}
av= *_i32(a,uint32(n))
if av==1{goto w
}
x: *_i32(a,uint32(l0)+4)=8874818
*_i32(a,uint32(l0))=7
goto c
m:D= *_i32(a,uint32(l1)+8)
ax= *_i32(a,uint32(l1)+12)
if D!=ax{goto y
}
z:c=0
bI= *(*int64)(unsafe.Add(a,_consts[114]))
*_i64(a,uint32(d)+16)=bI
P=d+16
Q= *_i32(a,uint32(P))
R= *_i32(a,uint32(l0)+128)
S= *_i32(a,uint32(l0)+136)
if R==S{goto n
}
u=R
A:aJ= *_i32(a,uint32(u))
aK=Fn37990(m,Q,aJ)
a=m.M
if aK!=0{goto B
}
V=1
C:W=V
D:if W==0{b=c
goto a
}
bJ= *(*int64)(unsafe.Add(a,_consts[115]))
*_i64(a,uint32(d)+8)=bJ
X=d+8
Y= *_i32(a,uint32(X))
Z= *_i32(a,uint32(l0)+128)
aa= *_i32(a,uint32(l0)+136)
if Z==aa{goto o
}
y=Z
E:aP= *_i32(a,uint32(y))
aQ=Fn37990(m,Y,aP)
a=m.M
if aQ!=0{goto F
}
ad=1
G:ae=ad
H:if ae==0{b=c
goto a
}
if l2==0{goto p
}
aV= *_i32(a,uint32(l0)+64)
if aV!=0{goto p
}
aW= *_i32(a,uint32(l1)+16)
af=aW
I:aX= *_i32(a,uint32(l1)+4)
if aX==0{goto J
}
K:a0= *_i32(a,uint32(l0)+180)
if a0==0{goto q
}
ag=0
a1=Fn14393(m,l0,9490605,1,ag,ag)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if a1==0{b=c
goto a
}
a3=Fn14392(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if a3==0{b=c
goto a
}
q: *_i32(a,uint32(l0)+180)=0
a5= *_i32(a,uint32(l1)+4)
if a5!=0{goto L
}
al= *_i32(a,uint32(l1)+8)
bh= *_i32(a,uint32(l1)+12)
if al!=bh{an=al
goto k
}
if af!=0{goto e
}
goto f
w:aw= *_i32(a,uint32(n)+4)
if 4294967293<uint32(aw-3){goto m
}
goto x
y:e=D
M:ay= *_i32(a,uint32(e)+4)
g= *_i32(a,uint32(e))
o=Fn37997(m,g)
a=m.M
if o==0{f=8395496
goto d
}
az=int32(*_u8(a,uint32(g)))
if az!=33{f=9581279
goto d
}
E=g+o-1
aA=int32(*_u8(a,uint32(E)))
if aA!=33{f=9581310
goto d
}
aB=int32(*_u8(a,uint32(ay)))
if 3<=o{goto N
}
O:if aB&255!=0{goto P
}
f=8395082
d: *_i32(a,uint32(l0)+4)=f
*_i32(a,uint32(l0))=7
goto c
P:bH= *_i64(a,uint32(e))
*_i64(a,uint32(d)+24)=bH
G=d+24
H= *_i32(a,uint32(G))
I= *_i32(a,uint32(l0)+128)
J= *_i32(a,uint32(l0)+136)
if I==J{goto r
}
q=I
Q:aC= *_i32(a,uint32(q))
aD=Fn37990(m,H,aC)
a=m.M
if aD!=0{goto R
}
*_i32(a,uint32(l0)+4)=8874886
*_i32(a,uint32(l0))=7
S:N=0
T:if N==0{b=0
goto a
}
O=e+8
aI= *_i32(a,uint32(l1)+12)
if O!=aI{e=O
goto M
}
goto z
U:f=8408382
goto d
N:p=g+1
V:h=int32(*_u8(a,uint32(p)))
if uint32((h-48)&255)<10{goto g
}
if uint32((h&223-65)&255)<26{goto g
}
if h==95{goto g
}
if h!=45{goto U
}
g:F=p+1
if uint32(F)<uint32(E){p=F
goto V
}
goto O
r:r=Fn14367(m,H)
a=m.M
aE= *_i32(a,uint32(G)+4)
s=Fn14367(m,aE)
a=m.M
if r==0{goto h
}
if s==0{goto h
}
t=l0+136
L= *_i32(a,uint32(l0)+136)
aF= *_i32(a,uint32(l0)+132)
if L==aF{goto W
}
i=L
X: *_i32(a,uint32(i)+4)=s
*_i32(a,uint32(i))=r
*_i32(a,uint32(t))=i+8
N=1
goto T
R:K=q+8
if J!=K{q=K
goto Q
}
goto r
h: *_i32(a,uint32(l0))=1
Fn909(m,r)
a=m.M
Fn909(m,s)
a=m.M
goto S
W:aG=Fn14370(m,l0+128,t,l0+132)
a=m.M
if aG==0{goto h
}
aH= *_i32(a,uint32(t))
i=aH
goto X
Y:V=0
goto C
n:v=Fn14367(m,Q)
a=m.M
aL= *_i32(a,uint32(P)+4)
w=Fn14367(m,aL)
a=m.M
if v==0{goto i
}
if w==0{goto i
}
x=l0+136
U= *_i32(a,uint32(l0)+136)
aM= *_i32(a,uint32(l0)+132)
if U==aM{goto Z
}
j=U
aa: *_i32(a,uint32(j)+4)=w
*_i32(a,uint32(j))=v
*_i32(a,uint32(x))=j+8
W=1
goto D
B:T=u+8
if S!=T{u=T
goto A
}
goto n
i: *_i32(a,uint32(l0))=1
Fn909(m,v)
a=m.M
Fn909(m,w)
a=m.M
goto Y
Z:aN=Fn14370(m,l0+128,x,l0+132)
a=m.M
if aN==0{goto i
}
aO= *_i32(a,uint32(x))
j=aO
goto aa
ab:ad=0
goto G
o:z=Fn14367(m,Y)
a=m.M
aR= *_i32(a,uint32(X)+4)
A=Fn14367(m,aR)
a=m.M
if z==0{goto j
}
if A==0{goto j
}
B=l0+136
ac= *_i32(a,uint32(l0)+136)
aS= *_i32(a,uint32(l0)+132)
if ac==aS{goto ac
}
k=ac
ad: *_i32(a,uint32(k)+4)=A
*_i32(a,uint32(k))=z
*_i32(a,uint32(B))=k+8
ae=1
goto H
F:ab=y+8
if aa!=ab{y=ab
goto E
}
goto o
j: *_i32(a,uint32(l0))=1
Fn909(m,z)
a=m.M
Fn909(m,A)
a=m.M
goto ab
ac:aT=Fn14370(m,l0+128,B,l0+132)
a=m.M
if aT==0{goto j
}
aU= *_i32(a,uint32(B))
k=aU
goto ad
p:af=0
goto I
J:aY= *_i32(a,uint32(l1)+8)
aZ= *_i32(a,uint32(l1)+12)
if aY==aZ{goto q
}
goto K
b:return 0
L:ah=0
a6=Fn14393(m,l0,9259188,1,ah,ah)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if a6==0{goto c
}
a8= *_i32(a,uint32(l1)+4)
a9= *_i32(a,uint32(a8)+4)
if a9==1{goto ae
}
aj=0
bc=Fn14393(m,l0,9412617,1,aj,aj)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
if bc==0{b=c
goto a
}
af:be=Fn14392(m,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if be==0{goto c
}
ak= *_i32(a,uint32(l1)+8)
bg= *_i32(a,uint32(l1)+12)
if ak==bg{goto f
}
an=ak
goto k
ae:ai=0
ba=Fn14393(m,l0,9425569,1,ai,ai)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
if ba!=0{goto af
}
b=c
goto a
v:am=0
bj=Fn14393(m,l0,9490605,1,am,am)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if bj==0{b=C
goto a
}
*_i32(a,uint32(l0)+180)=0
bl=Fn14392(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if bl==0{b=C
goto a
}
goto l
goto l
}
func Fn14514(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,bt,bu,bv,bw,D,bx,al,c,p,g,h,am,an,ao,E int32
var F,by,ap,G,w,aq,ar,bz,bA,bB,as,at,au,av,H,aw int32
var bC,I,bD,bE,ax,ay,bF,bG,az,aA,bH,k,l,aB,bI,x int32
var n,aC,aD,J,K,bJ,aE,aF,q,bK,aG,L,aH,N,O,P int32
var aI,Q,R,aJ,aK,S,aL,aM,aN,aO,T,aP,aQ,U,bL,b int32
var e,f,bM,aR,bN,aS,V,W,aT,bO,aU,i,aV,aW,bP,X int32
var aX,aY,aZ,a0,bQ,a1,bR,a2,a3,a4,r,s,bS,Y,bT,bU int32
var d,bV,a5,a6,bW,bX,bY,bZ,a7,b0,b1,t,b2,Z,aa,a8 int32
var b3,a9,y,ba,b4,bb,z,bc,b5,bd,ab,o,b6,u,be,b7 int32
var bf,b8,ac,b9,ca,A,bg,bh,ad,ae,B,bi,cb,cc,cd,af int32
var ag,ah,bj,ai,bk,bl,ce,cf,cg,bm,bn,bo,v,j,bp,bq int32
var aj,br,ch,bs,ak,ci int32
_=b6
C=0
bt=m.G0
bu=m.G4
if bt-bu<65536{goto p
}
bv=m.G0
m.G0=bv-32
bw= *_i32(a,uint32(l0)+uint32(_consts[116]))
if bw&-2!=2{ak=l2
goto k
}
D= *_i32(a,uint32(l1)+28)
if D==0{goto l
}
bx= *_i32(a,uint32(D))
if bx!=68{goto l
}
al= *_i32(a,uint32(l1)+20)
if al!=0{goto q
}
aW=l2
r:if aW!=0{goto a
}
bP= *_i32(a,uint32(l1)+28)
X=bP
s:if X==0{goto e
}
aX= *_i32(a,uint32(X))
if aX==114{goto j
}
if aX!=4{goto e
}
aY= *_i32(a,uint32(l1)+12)
if aY==0{goto e
}
aZ= *_i32(a,uint32(aY)+28)
if aZ==0{goto e
}
a0=1
bQ= *_i32(a,uint32(aZ))
if bQ==a0{j=a0
goto c
}
e:a1= *_i32(a,uint32(l1)+12)
if a1==0{goto t
}
bR= *_i32(a,uint32(a1)+44)
a2=base.B2i32(bR==4)
u:if a2==0{goto j
}
a3=l0+6592
a4=0
r= *_i32(a,uint32(l1)+12)
if r==a4{t=a4
goto f
}
s= *_i32(a,uint32(r)+36)
bS= *_i32(a,uint32(r)+40)
if uint32(bS)<=uint32(s){t=0
goto f
}
Y= *_i32(a,uint32(l0)+68)
bT= *_i32(a,uint32(Y)+84)
bU=int32(*_u8(a,uint32(bT+s)))
*_u8(a,uint32(l0)+uint32(_consts[117]))=uint8(bU)
d=0
v:bV= *_i32(a,uint32(r)+40)
a5=d+s
if uint32(a5+1)<uint32(bV){goto w
}
t=d+1
f:b2=0
*_u8(a,uint32(t+a3))=uint8(b2)
Z=a3
x:aa=int32(*_i8(a,uint32(Z)))
if aa==0{goto j
}
a8=1
if uint32(aa)<=127{goto y
}
a9=0
z:if a9!=0{Z=Z+a8
goto x
}
j=a8
c:bp= *_i32(a,uint32(l1)+12)
if bp==0{ak=j
goto k
}
bq=j
aj=bp
A:br=Fn14514(m,l0,aj,bq)
a=m.M
ch=m.ExcPending
if ch!=0{goto g
}
bs= *_i32(a,uint32(aj)+8)
if bs!=0{bq=br
aj=bs
goto A
}
ak=br
k:ci=m.G0
m.G0=ci+32
return ak
p:base.Wasm_trap_unreachable()
for{}
a:j=1
goto c
j:y=0
ba= *_i32(a,uint32(l1)+28)
if ba==y{j=y
goto c
}
b4= *_i32(a,uint32(ba))
if b4!=62{j=y
goto c
}
bb= *_i32(a,uint32(l1)+20)
if bb!=0{goto B
}
C:ab=0
D:if ab==0{goto a
}
o= *_i32(a,uint32(ab)+24)
if o==0{goto a
}
b6=8515744
u=0
if o==u{ac=u
goto m
}
be=0
b7=int32(*_u8(a,uint32(o)))
if b7==be{ac=be
goto m
}
bf=1
b8=Fn37997(m,o+bf)
a=m.M
ac=b8+bf
m:b9=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if b9==0{A=u
goto E
}
ca=Fn37997(m,8515745)
a=m.M
A=ca+1
E:bg=ac-A
if bg<0{v=u
goto h
}
bh=1
ad=o+bh
ae=u
F:B=o+ae
bi=int32(*_i8(a,uint32(B)))
cb=Fn14713(m,bi)
a=m.M
cc=int32(*(*int8)(unsafe.Add(a,_consts[118])))
cd=Fn14713(m,cc)
a=m.M
if cb==cd{goto G
}
bm=A
H:if bm==0{v=B
goto h
}
bn=1
bo=ae+bn
if bo!=bg+bh{ad=ad+bn
ae=bo
goto F
}
v=0
h:if v!=0{j=y
goto c
}
goto a
I:t=d+2
goto f
J:Fn14610(m,l0,l1,778)
a=m.M
b1=m.ExcPending
if b1!=0{goto g
}
goto a
l:if l2!=0{goto a
}
X=D
goto s
q:c=al
p=C
g=C
h=C
K:am= *_i32(a,uint32(c)+4)
if am==0{goto L
}
an= *_i32(a,uint32(am))
if an==63{goto M
}
x=p
n=h
aC=an
N:if aC!=36{goto O
}
aD= *_i32(a,uint32(c)+24)
if aD==0{goto P
}
J=aD
Q:K=int32(*_i8(a,uint32(J)))
if K==0{goto R
}
if uint32(K)<=127{goto S
}
aE=0
T:if aE!=0{J=J+1
goto Q
}
aF=1
q= *_i32(a,uint32(c)+24)
bK=9361222
aG=5
if q==0{goto U
}
L=int32(*_u8(a,uint32(q)))
aH=int32(*(*uint8)(unsafe.Add(a,_consts[119])))
if L==aH{goto V
}
aL=aG
aM=aH
aN=L
W:if aL==0{goto X
}
if base.I32_extend8_s(aM)<base.I32_extend8_s(aN){goto Y
}
aO= -1
Z:T=aO
n:U=T
o:if U!=0{b=aF
e=g
f=n
goto b
}
Fn14610(m,l0,l1,743)
a=m.M
bL=m.ExcPending
if bL!=0{goto g
}
b=aF
e=1
f=n
b:bM= *_i32(a,uint32(l0)+uint32(_consts[120]))
if bM==0{goto aa
}
aR= *_i32(a,uint32(c)+4)
if aR==0{goto ab
}
bN= *_i32(a,uint32(aR))
if bN!=23{goto ac
}
aS= *_i32(a,uint32(c)+24)
if aS==0{goto ad
}
V=aS
ae:W=int32(*_i8(a,uint32(V)))
if W==0{goto af
}
aT=1
if uint32(W)<=127{goto ag
}
aU=0
ah:if aU!=0{V=V+aT
goto ae
}
i=aT
d:aV= *_i32(a,uint32(c))
if aV!=0{c=aV
p=i
g=e
h=f
goto K
}
if e|f!=0{goto J
}
aW=l2|i
goto r
L:b=p
e=g
f=h
goto b
M:ao= *_i32(a,uint32(c)+24)
if ao==0{k=p
l=h
goto i
}
E=ao
ai:F=int32(*_i8(a,uint32(E)))
if F==0{k=p
l=h
goto i
}
if uint32(F)<=127{goto aj
}
ap=0
ak:if ap!=0{E=E+1
goto ai
}
G=1
w= *_i32(a,uint32(c)+24)
if w==0{k=G
l=h
goto i
}
aq=8829207
ar=int32(*_i8(a,uint32(w)))
bz=Fn14713(m,ar)
a=m.M
bA=int32(*(*int8)(unsafe.Add(a,_consts[121])))
bB=Fn14713(m,bA)
a=m.M
if bz==bB{goto al
}
ax=w
ay=aq
am:bF=int32(*_i8(a,uint32(ax)))
bG=int32(*_i8(a,uint32(ay)))
if bG<bF{goto an
}
az= -1
ao:aA=az
ap:if aA!=0{k=G
l=h
goto i
}
Fn14610(m,l0,l1,742)
a=m.M
bH=m.ExcPending
if bH!=0{goto g
}
k=G
l=1
i:aB= *_i32(a,uint32(c)+4)
if aB==0{goto aq
}
bI= *_i32(a,uint32(aB))
x=k
n=l
aC=bI
goto N
aj:by= *_i32(a,uint32(F<<2)+uint32(_consts[122]))
ap=int32(uint32(by)>>3)&1
goto ak
al:as=w
at=aq
au=ar
ar:if au&255==0{goto as
}
av=1
H=as+av
aw=int32(*_i8(a,uint32(H)))
bC=Fn14713(m,aw)
a=m.M
I=at+av
bD=int32(*_i8(a,uint32(I)))
bE=Fn14713(m,bD)
a=m.M
if bC==bE{as=H
at=I
au=aw
goto ar
}
ax=H
ay=I
goto am
as:aA=0
goto ap
an:az=1
goto ao
g:return 0
aq:b=k
e=g
f=l
goto b
O:b=x
e=g
f=n
goto b
P:b=x
e=g
f=n
goto b
R:b=x
e=g
f=n
goto b
S:bJ= *_i32(a,uint32(K<<2)+uint32(_consts[122]))
aE=int32(uint32(bJ)>>3)&1
goto T
U:if q!=0{goto at
}
aP= -1
au:if q!=bK{goto av
}
aQ=0
aw:U=aQ
goto o
V:N=q+1
O=9361223
P=aG
aI=L
ax:Q=0
if aI==Q{T=Q
goto n
}
if P==0{T=Q
goto n
}
R=1
aJ=P-R
aK=int32(*_u8(a,uint32(O)))
S=int32(*_u8(a,uint32(N)))
if aK==S{N=N+R
O=O+R
P=aJ
aI=S
goto ax
}
aL=aJ
aM=aK
aN=S
goto W
X:U=0
goto o
Y:aO=1
goto Z
at:aP=1
goto au
av:aQ=aP
goto aw
aa:i=b
goto d
ab:i=b
goto d
ac:i=b
goto d
ad:i=b
goto d
af:i=b
goto d
ag:bO= *_i32(a,uint32(W<<2)+uint32(_consts[122]))
aU=int32(uint32(bO)>>3)&1
goto ah
t:a2=0
goto u
w:a6=l0+d
bW= *_i32(a,uint32(Y)+84)
bX=int32(*_u8(a,uint32(bW+s+d+1)))
*_u8(a,uint32(a6)+uint32(_consts[123]))=uint8(bX)
if d==126{t=127
goto f
}
bY= *_i32(a,uint32(r)+40)
if uint32(bY)<=uint32(a5+2){goto I
}
bZ= *_i32(a,uint32(Y)+84)
a7=2
b0=int32(*_u8(a,uint32(bZ+s+d+a7)))
*_u8(a,uint32(a6)+uint32(_consts[124]))=uint8(b0)
d=d+a7
goto v
y:b3= *_i32(a,uint32(aa<<2)+uint32(_consts[122]))
a9=int32(uint32(b3)>>3)&1
goto z
B:z=bb
ay:bc= *_i32(a,uint32(z)+4)
if bc==0{goto az
}
b5= *_i32(a,uint32(bc))
if b5==124{ab=z
goto D
}
az:bd= *_i32(a,uint32(z))
if bd!=0{z=bd
goto ay
}
goto C
G:af=A
ag=ad
ah=8515745
bj=bi
aA:if bj&255==0{v=B
goto h
}
if af==0{v=B
goto h
}
ai=1
bk=af-ai
bl=int32(*_i8(a,uint32(ag)))
ce=Fn14713(m,bl)
a=m.M
cf=int32(*_i8(a,uint32(ah)))
cg=Fn14713(m,cf)
a=m.M
if cg==ce{af=bk
ag=ag+ai
ah=ah+ai
bj=bl
goto aA
}
bm=bk
goto H
}
func Fn14552(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,ab,ac,d,i,ad,D,ae,b,af,ag,ah,ai,aj,ak,n int32
var e,E,j,al,o,f,am,an,ao,p,ap,aq,q,g,F,G int32
var ar,H,as,I,at,au,av,J,r,K,aw,s,ax,t,L,ay int32
var az,N,k,u,O,aA,P,aB,aC,aD,aE,c,aF,Q,aG,aH int32
var v,R,aI,w,x,S,aJ,y,T,z,aK,aL,aM,aN,aO,aP int32
var aQ,aR,U,A,B,l,C,V,W,aS,X,aT,aU,h,aV,aW int32
var Y,aX,Z,aY,aZ int32
aa=m.G0
ab=m.G4
if aa-ab<65536{goto u
}
ac=m.G0
m.G0=ac-32
d= *_i32(a,uint32(l0)+68)
*_i64(a,uint32(d)+96)=0
i= *_i32(a,uint32(d)+116)
ad= *_i32(a,uint32(d)+112)
*_i32(a,uint32(d)+116)=ad
D=Fn14735(m,l0,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if D!=0{goto v
}
w:Z=0
Fn14607(m,l0,l1,Z,602,Z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(d)+116)=i
g:aZ=m.G0
m.G0=aZ+32
return
u:base.Wasm_trap_unreachable()
for{}
a:return
v:b=D
x:af= *_i32(a,uint32(b)+28)
ag= *_i32(a,uint32(l1)+28)
if af==ag{goto y
}
n= *_i32(a,uint32(b)+44)
if 13<uint32(n){goto e
}
if int32(1)<<(uint(n)%32)&7948==0{goto z
}
*_i32(a,uint32(b))=l1
o= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=o
if o==0{goto j
}
*_i32(a,uint32(o)+8)=b
k: *_i32(a,uint32(l1)+16)=b
A:g=1
c:if g!=0{goto b
}
F= *_i32(a,uint32(b)+44)
G= *_i32(a,uint32(b)+28)
if G==0{goto B
}
if F==6{c=b
goto l
}
ar= *_i32(a,uint32(G))
H=ar-107
if 5<uint32(H){goto h
}
if int32(1)<<(uint(H)%32)&37==0{goto h
}
as= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(as)+12)=1
I=Fn14731(m,l0,115)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn14607(m,l0,l1,I,609,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=I
l:aF= *_i32(a,uint32(c)+44)
if aF!=6{goto m
}
Q= *_i32(a,uint32(c)+28)
if Q==0{goto n
}
aG= *_i32(a,uint32(Q))
if aG!=37{goto n
}
aH= *_i32(a,uint32(l0)+uint32(_consts[125]))
*_i32(a,uint32(l0)+uint32(_consts[125]))=aH|1
h=c
f:Fn14607(m,l0,l1,h,565,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn14716(m,l0,h)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
b:Y=Fn14735(m,l0,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if Y!=0{b=Y
goto x
}
goto w
y:ah= *_i32(a,uint32(b)+44)
if ah==6{goto C
}
aj= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aj)+12)=1
Fn14607(m,l0,l1,b,638,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
D: *_i32(a,uint32(l1)+56)=1
*_i32(a,uint32(d)+116)=i
goto g
C:Fn14716(m,l0,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto D
o: *_i32(a,uint32(b))=e
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(e)+12)=b
goto A
E: *_i32(a,uint32(e)+16)=b
goto o
j: *_i32(a,uint32(l1)+12)=b
goto k
e:f=0
am= *_i32(a,uint32(b)+28)
if am==f{g=f
goto c
}
an=Fn14580(m,b)
a=m.M
if an==0{g=f
goto c
}
ao=Fn14583(m,b)
a=m.M
if ao==0{g=f
goto c
}
p= *_i32(a,uint32(b)+28)
if p!=0{goto F
}
G:aq=int32(*_u8(a,uint32(p)+9))
if aq&224==0{g=f
goto c
}
*_i32(a,uint32(b))=l1
q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=q
if q==0{goto j
}
*_i32(a,uint32(q)+8)=b
goto k
z:if n!=13{goto e
}
e=l1
H:if e==0{goto e
}
E= *_i32(a,uint32(e))
if E!=0{e=E
goto H
}
j= *_i32(a,uint32(e)+12)
if j==0{goto E
}
al= *_i32(a,uint32(j)+44)
if al==13{goto e
}
*_i32(a,uint32(j)+4)=b
goto o
F:ap= *_i32(a,uint32(p))
if ap!=0{g=f
goto c
}
goto G
h:if b==0{goto I
}
av= *_i32(a,uint32(b)+44)
J=base.B2i32(av==4)
J:if J==0{goto K
}
L:ax= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=ax
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(b)+8)=l1
t= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=t
L= *_i32(a,uint32(b)+4)
if L!=0{goto M
}
N:ay= *_i32(a,uint32(t)+12)
if l1==ay{goto O
}
P:Fn14607(m,l0,l1,b,638,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(d)+24)=1
N= *_i32(a,uint32(b)+44)
if N==4{goto d
}
k= *_i32(a,uint32(b)+28)
if k==0{goto d
}
u= *_i32(a,uint32(l0)+68)
O= *_i32(a,uint32(k)+16)
if O&1!=0{goto Q
}
if O&16!=0{goto p
}
*_i32(a,uint32(u)+16)=0
p:if N==7{goto d
}
P= *_i32(a,uint32(k)+20)
if P==0{goto d
}
*_i32(a,uint32(u)+72)=b
m.T0[P].(func(*base.Module,int32,int32,int32))(m,l0,b,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d: *_i32(a,uint32(d)+24)=0
goto b
B:if F==4{goto h
}
h=b
goto f
R:aC= *_i32(a,uint32(b)+28)
aD=int32(*_u8(a,uint32(aC)+16))
if aD&4==0{c=b
goto l
}
Fn14538(m,l0,l1,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
I:J=0
goto J
K:r=0
if b==r{s=r
goto q
}
K= *_i32(a,uint32(b)+28)
if K==0{s=r
goto q
}
aw= *_i32(a,uint32(K)+16)
s=base.B2i32(aw&24!=0)
q:if s==0{goto R
}
goto L
M: *_i32(a,uint32(L)+8)=b
goto N
O: *_i32(a,uint32(t)+12)=b
goto P
Q: *_i32(a,uint32(u)+8)=0
aA= *_i32(a,uint32(k)+20)
if aA!=0{goto p
}
goto d
m:aO= *_i32(a,uint32(c)+28)
aP=int32(*_u8(a,uint32(aO)+16))
if aP&128==0{goto S
}
if c==0{goto T
}
U= *_i32(a,uint32(c)+44)
if U==5{goto U
}
A=base.B2i32(U==7)
r:if A==0{h=c
goto f
}
*_i32(a,uint32(c))=l1
B= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(c)+4)=B
if B!=0{goto V
}
*_i32(a,uint32(l1)+12)=c
W: *_i32(a,uint32(l1)+16)=c
l= *_i32(a,uint32(c)+28)
if l==0{goto b
}
C= *_i32(a,uint32(l0)+68)
V= *_i32(a,uint32(l)+16)
if V&1!=0{goto X
}
if V&16!=0{goto i
}
*_i32(a,uint32(C)+16)=0
i:X= *_i32(a,uint32(l)+20)
if X==0{goto b
}
aT= *_i32(a,uint32(c)+44)
if aT==7{goto b
}
*_i32(a,uint32(C)+72)=c
m.T0[X].(func(*base.Module,int32,int32,int32))(m,l0,c,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
n:v=0
if c==v{w=v
goto s
}
R= *_i32(a,uint32(c)+28)
if R==0{w=v
goto s
}
aI= *_i32(a,uint32(R)+16)
w=base.B2i32(aI&640!=0)
s:if w!=0{h=c
goto f
}
x=0
if c==x{y=x
goto t
}
S= *_i32(a,uint32(c)+28)
if S==0{y=x
goto t
}
aJ= *_i32(a,uint32(S)+16)
y=base.B2i32(aJ&24!=0)
t:if y!=0{h=c
goto f
}
T=l1
Y:z= *_i32(a,uint32(T))
if z==0{goto m
}
aK= *_i32(a,uint32(c)+28)
aL= *_i32(a,uint32(z)+28)
if aK!=aL{T=z
goto Y
}
Fn14607(m,l0,l1,c,601,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aN)+12)=1
*_i32(a,uint32(d)+116)=i
goto g
S:aQ= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aQ)+12)=1
Fn14607(m,l0,l1,c,638,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(d)+116)=i
goto g
T:A=0
goto r
U:A=1
goto r
V: *_i32(a,uint32(B)+8)=c
goto W
X:W=0
*_i32(a,uint32(C)+8)=W
aS= *_i32(a,uint32(l)+20)
if aS==W{goto b
}
goto i
goto i
}
func Fn15201(m*base.Module,l0 int32){a:=m.M
var T,f,g,d,U,V,W,X,Y,Z,C,D,t,aa,ab,ac int32
var E,i,c,F,u,ad,ae,G,af,j,h,v,k,H,ag,ah int32
var ai,aj,ak,l,al,w,am,I,an,ao,ap,aq,n,ar,x,as int32
var at,J,b,K,o,p,y,q,L,au,av,aw,ax,ay,az,e int32
var r,aA,aB,N,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,O,aM int32
var aN,P,z,Q,A,aO,aP,aQ,aR,R,B,S,s,aS int32
_,_,_,_,_=ad,aj,ax,aE,aP
T=m.G0
f=T-32
m.G0=f
g= *_i32(a,uint32(l0)+36)
d= *_i32(a,uint32(g)+16)
U=int32(*_u8(a,uint32(d)))
if U!=60{goto c
}
V=int32(*_u8(a,uint32(d)+1))
if V!=63{goto c
}
W=int32(*_u8(a,uint32(d)+2))
if W!=120{goto c
}
X=int32(*_u8(a,uint32(d)+3))
if X!=109{goto c
}
Y=int32(*_u8(a,uint32(d)+4))
if Y!=108{goto c
}
Z=int32(*_u8(a,uint32(d)+5))
C=Z-9
if 23<uint32(C){goto c
}
if int32(1)<<(uint(C)%32)&8388627==0{goto c
}
D=5
t=d+D
*_i32(a,uint32(g)+16)=t
aa= *_i32(a,uint32(g)+32)
*_i32(a,uint32(g)+32)=aa+D
ab=int32(*_u8(a,uint32(t)))
if ab!=0{goto j
}
E=0
k:i=t
c=g
F=0
u=E
h:if u==0{goto l
}
j=i
h=F
v=i
m:k=int32(*_u8(a,uint32(j)))
if k==32{goto e
}
if 2<=uint32((k-9)&255){goto n
}
if k!=10{goto e
}
H=1
*_i32(a,uint32(c)+32)=H
ag= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=ag+H
o:R=h+1
if R<h{goto p
}
B=R
q:S=1
s=j+S
aS=int32(*_u8(a,uint32(s)))
if aS!=0{j=s
h=B
v=v+S
goto m
}
*_i32(a,uint32(c)+16)=s
i=s
F=B
u=0
goto h
b:m.G0=f+32
return
j:E=1
goto k
c:Fn15278(m,l0,56,0)
a=m.M
ac=m.ExcPending
if ac==0{goto b
}
a:return
l:ad=Fn15280(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
G= *_i32(a,uint32(l0)+36)
af= *_i32(a,uint32(G)+16)
i=af
c=G
u=1
goto h
e:aR= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=aR+1
goto o
r: *_i32(a,uint32(c)+16)=j
if 5<=h{goto s
}
if h!=0{goto d
}
*_i32(a,uint32(f)+16)=9827844
l=0
Fn15275(m,l0,1,65,3,l,l,l,l,8635152,f+16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:w=Fn15227(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if w==0{goto t
}
ap=Fn15196(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{x=w
goto i
}
*_i32(a,uint32(f))=9760121
n=0
Fn15275(m,l0,1,65,3,n,n,n,n,8635152,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
x=w
i:as= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(as)+48)=x
Fn15228(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
J=0
u:b= *_i32(a,uint32(l0)+36)
K= *_i32(a,uint32(b)+16)
o=K
p=J
y=K
v:q=int32(*_u8(a,uint32(o)))
if q==32{goto f
}
if 2<=uint32((q-9)&255){goto w
}
if q!=10{goto f
}
L=1
*_i32(a,uint32(b)+32)=L
au= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=au+L
x:P=p+1
if P<p{goto y
}
z=P
z:Q=1
A=o+Q
aO=int32(*_u8(a,uint32(A)))
if aO!=0{o=A
p=z
y=y+Q
goto v
}
*_i32(a,uint32(b)+16)=A
aP=Fn15280(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
J=z
goto u
n:if k!=13{goto r
}
goto e
s:ah=int32(*_u8(a,uint32(c)+52))
if ah&64!=0{goto d
}
ai= *_i32(a,uint32(c)+20)
if 249<ai-v{goto d
}
aj=Fn15280(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto d
t:I=Fn15579(m,9433393)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if I!=0{x=I
goto i
}
Fn15273(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
f:aN= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aN+1
goto x
A: *_i32(a,uint32(b)+16)=o
if p<5{e=b
goto g
}
av=int32(*_u8(a,uint32(b)+52))
if av&64!=0{e=b
goto g
}
aw= *_i32(a,uint32(b)+20)
if 249<aw-y{e=b
goto g
}
ax=Fn15280(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0)+36)
e=az
g:r= *_i32(a,uint32(e)+16)
aA=int32(*_u8(a,uint32(r)))
switch aA-62{case 0:goto B
case 1:goto C
default:}
D:Fn15278(m,l0,57,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
E:aJ= *_i32(a,uint32(l0)+212)
if 1<aJ{goto b
}
aK= *_i32(a,uint32(l0)+36)
aL= *_i32(a,uint32(aK)+16)
O=int32(*_u8(a,uint32(aL)))
if O==0{goto b
}
Fn15283(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if O!=62{goto E
}
goto b
w:if q!=13{goto A
}
goto f
B:Fn15278(m,l0,57,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn15283(m,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
C:aB=int32(*_u8(a,uint32(r)+1))
if aB!=62{goto D
}
N=2
*_i32(a,uint32(e)+16)=r+N
aC= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+32)=aC+N
aD=int32(*_u8(a,uint32(r)+2))
if aD!=0{goto b
}
aE=Fn15280(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
y:z=2147483647
goto z
p:B=2147483647
goto q
}
func Fn15304(m*base.Module,l0 int32){a:=m.M
var ag,ah,ai,c,d,n,o,p,aj,q,r,ak,e,b,s,al int32
var am,t,an,ao,u,v,ap,w,aq,ar,as,f,g,x,y,z int32
var at,A,B,au,h,C,av,aw,D,ax,ay,E,az,aA,F,aB int32
var aC,G,aD,aE,H,aF,aG,I,aH,aI,J,aJ,aK,K,aL,aM int32
var j,aN,aO,L,aP,aQ,N,aR,aS,O,aT,aU,P,aV,Q,aW int32
var aX,i,aY,aZ,a0,a1,a2,a3,a4,a5,R,a6,a7,S,a8,a9 int32
var T,ba,bb,U,bc,V,bd,W,k,X,be,bf,Y,l,Z,bg int32
var bh,aa,bi,bj,ab,bk,bl,ac,bm,bn,ad,bo,bp,ae,bq,br int32
var af,bs,bt,bu,bv int32
ag=m.G0
ah=m.G4
if ag-ah<65536{goto g
}
ai=m.G0
m.G0=ai-32
if l0!=0{goto h
}
i:bv=m.G0
m.G0=bv+32
return
g:base.Wasm_trap_unreachable()
for{}
h:c=0
if l0==c{e=c
goto b
}
d= *_i32(a,uint32(l0)+40)
if d<=0{e=c
goto b
}
n=1
o=d-n
*_i32(a,uint32(l0)+40)=o
p= *_i32(a,uint32(l0)+48)
if d!=n{goto j
}
q=c
k: *_i32(a,uint32(l0)+36)=q
r=p+o<<2
ak= *_i32(a,uint32(r))
*_i32(a,uint32(r))=0
e=ak
b:if e!=0{goto l
}
m:C= *_i32(a,uint32(l0)+244)
if C!=0{goto n
}
o:D= *_i32(a,uint32(l0)+196)
if D!=0{goto p
}
q:E= *_i32(a,uint32(l0)+64)
if E!=0{goto r
}
s:F= *_i32(a,uint32(l0)+460)
if F!=0{goto t
}
u:G= *_i32(a,uint32(l0)+48)
if G!=0{goto v
}
w:H= *_i32(a,uint32(l0)+20)
if H!=0{goto x
}
y:I= *_i32(a,uint32(l0)+24)
if I!=0{goto z
}
A:J= *_i32(a,uint32(l0)+224)
if J!=0{goto B
}
C:K= *_i32(a,uint32(l0)+228)
if K!=0{goto D
}
E:j= *_i32(a,uint32(l0))
if j==0{goto c
}
if j==24053960{goto c
}
aN= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aN].(func(*base.Module,int32))(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c:L= *_i32(a,uint32(l0)+180)
if L!=0{goto F
}
G:N= *_i32(a,uint32(l0)+132)
if N!=0{goto H
}
I:O= *_i32(a,uint32(l0)+300)
if O!=0{goto J
}
K:P= *_i32(a,uint32(l0)+296)
if P!=0{goto L
}
M:Q= *_i32(a,uint32(l0)+336)
if Q!=0{goto N
}
O:i= *_i32(a,uint32(l0)+484)
if i!=0{goto P
}
Q:R= *_i32(a,uint32(l0)+492)
if R!=0{goto R
}
S:S= *_i32(a,uint32(l0)+344)
if S!=0{goto T
}
U:T= *_i32(a,uint32(l0)+340)
if T!=0{goto V
}
W:U= *_i32(a,uint32(l0)+348)
if U!=0{goto X
}
Y:V= *_i32(a,uint32(l0)+352)
if V!=0{goto Z
}
aa:W= *_i32(a,uint32(l0)+372)
if W!=0{goto ab
}
ac:Y= *_i32(a,uint32(l0)+380)
if Y!=0{goto ad
}
ae:aa= *_i32(a,uint32(l0)+392)
if aa!=0{goto af
}
ag:ab= *_i32(a,uint32(l0)+400)
if ab!=0{goto ah
}
ai:ac= *_i32(a,uint32(l0)+408)
if ac!=0{goto aj
}
ak:ad= *_i32(a,uint32(l0)+412)
if ad!=0{goto al
}
am:ae= *_i32(a,uint32(l0)+416)
if ae!=0{goto an
}
ao:af= *_i32(a,uint32(l0)+284)
if af!=0{goto ap
}
d:bt= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bt].(func(*base.Module,int32))(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto i
j:aj= *_i32(a,uint32(p+d<<2-8))
q=aj
goto k
l:b=e
aq:s= *_i32(a,uint32(b)+4)
if s!=0{goto ar
}
as:t= *_i32(a,uint32(b)+48)
if t!=0{goto at
}
au:u= *_i32(a,uint32(b)+40)
if u==0{goto e
}
v= *_i32(a,uint32(b)+12)
if v==0{goto e
}
m.T0[u].(func(*base.Module,int32))(m,v)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:w= *_i32(a,uint32(b))
if w!=0{goto av
}
aw:ar= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[ar].(func(*base.Module,int32))(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
f=0
if l0==f{h=f
goto f
}
g= *_i32(a,uint32(l0)+40)
if g<=0{h=f
goto f
}
x=1
y=g-x
*_i32(a,uint32(l0)+40)=y
z= *_i32(a,uint32(l0)+48)
if g!=x{goto ax
}
A=f
ay: *_i32(a,uint32(l0)+36)=A
B=z+y<<2
au= *_i32(a,uint32(B))
*_i32(a,uint32(B))=0
h=au
f:if h!=0{b=h
goto aq
}
goto m
ar:al= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[al].(func(*base.Module,int32))(m,s)
a=m.M
am=m.ExcPending
if am==0{goto as
}
a:return
at:an= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[an].(func(*base.Module,int32))(m,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto au
av:Fn15548(m,w)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto aw
ax:at= *_i32(a,uint32(z+g<<2-8))
A=at
goto ay
n:av= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[av].(func(*base.Module,int32))(m,C)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto o
p:ax= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[ax].(func(*base.Module,int32))(m,D)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto q
r:az= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[az].(func(*base.Module,int32))(m,E)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto s
t:aB= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aB].(func(*base.Module,int32))(m,F)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto u
v:aD= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aD].(func(*base.Module,int32))(m,G)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto w
x:aF= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aF].(func(*base.Module,int32))(m,H)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto y
z:aH= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aH].(func(*base.Module,int32))(m,I)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto A
B:aJ= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aJ].(func(*base.Module,int32))(m,J)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto C
D:aL= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aL].(func(*base.Module,int32))(m,K)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto E
F:aP= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aP].(func(*base.Module,int32))(m,L)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto G
H:aR= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aR].(func(*base.Module,int32))(m,N)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto I
J:aT= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aT].(func(*base.Module,int32))(m,O)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto K
L:Fn15097(m,P)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto M
N:aW= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aW].(func(*base.Module,int32))(m,Q)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto O
P:aY= *_i32(a,uint32(i))
aZ= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aZ].(func(*base.Module,int32))(m,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(i)+12)
a2= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[a2].(func(*base.Module,int32))(m,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[a4].(func(*base.Module,int32))(m,i)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto Q
R:a6= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[a6].(func(*base.Module,int32))(m,R)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto S
T:a8= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[a8].(func(*base.Module,int32))(m,S)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto U
V:ba= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[ba].(func(*base.Module,int32))(m,T)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto W
X:Fn15165(m,U,10348)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto Y
Z:Fn15165(m,V,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto aa
ab:k=W
az:X= *_i32(a,uint32(k)+24)
be= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[be].(func(*base.Module,int32))(m,k)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if X!=0{k=X
goto az
}
goto ac
ad:l=Y
aA:Z= *_i32(a,uint32(l)+24)
bg= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bg].(func(*base.Module,int32))(m,l)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if Z!=0{l=Z
goto aA
}
goto ae
af:bi= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bi].(func(*base.Module,int32))(m,aa)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto ag
ah:bk= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bk].(func(*base.Module,int32))(m,ab)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto ai
aj:bm= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bm].(func(*base.Module,int32))(m,ac)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto ak
al:bo= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bo].(func(*base.Module,int32))(m,ad)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto am
an:bq= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bq].(func(*base.Module,int32))(m,ae)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto ao
ap:Fn15628(m,af)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto d
goto d
}
func Fn15964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var B,aj,ak,al,am,C,D,an,ao,ap,b,E,q,F,aq,r int32
var ar,as,at,c,G,j,s,au,H,k,av,aw,t,ax,u,ay int32
var az,aA,aB,I,J,K,aC,v,aD,aE,aF,aG,L,N,O,aH int32
var aI,P,Q,w,R,aJ,S,T,aK,U,V,W,x,X,g,aL int32
var aM,l,aN,n,aO,y,aP,aQ,aR,aS,Y,Z,aa,aT,ab,z int32
var o,aU,h,A,i,p,aV,aW,aX,aY,ac,d,e,ad,ae,af int32
var ag,aZ,a0,a1,a2,a3,a4,ah,a5,a6,a7,f,a8,ai,a9 int32
B=0
aj=m.G0
ak=m.G4
if aj-ak<65536{goto h
}
al=m.G0
m.G0=al-32
am= *_i32(a,uint32(l0)+96)
C=am+1
*_i32(a,uint32(l0)+96)=C
D= *_i32(a,uint32(l0)+176)
if base.B2i32(D!= -1)&base.B2i32(D<=C)!=0{goto d
}
an=Fn15956(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an== -1{goto i
}
b= *_i32(a,uint32(l0)+108)
E= *_i32(a,uint32(l0)+40)
q=0
if E==q{r=q
goto e
}
F= *_i32(a,uint32(E)+36)
if F==0{r=q
goto e
}
aq= *_i32(a,uint32(F)+28)
r=aq
e: *_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=r
ar= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=ar|32
if 0<l4{goto j
}
k:if 0<l6{goto l
}
m:a5=Fn15958(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!= -1{goto d
}
Fn15891(m,l0,8603578,9555036)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b: *_i32(a,uint32(l0)+52)= -1
f= *_i32(a,uint32(l0)+40)
if f==0{goto d
}
*_i32(a,uint32(f)+212)=2
a8= *_i32(a,uint32(f)+84)
if a8!=0{goto d
}
ai=111
*_i32(a,uint32(f)+388)=ai
*_i32(a,uint32(f)+84)=ai
*_i32(a,uint32(f)+12)=0
d:a9=m.G0
m.G0=a9+32
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:Fn15891(m,l0,8603578,9554999)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
j:as= *_i32(a,uint32(b)+68)
at= *_i32(a,uint32(b)+72)
c=at
G=l4
j=l5
s=as
n:if s<c{goto o
}
if c<=0{goto p
}
if 268435455<uint32(c){goto q
}
H=1
k=int32(uint32(c+H)>>(uint(H)%32))+c
r:av= *_i32(a,uint32(b)+64)
aw= *(*int32)(unsafe.Add(a,_consts[127]))
t=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,av,k<<3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if t!=0{goto s
}
u=0
if l0!=0{goto t
}
I=u
J=u
K=u
u:Fn15147(m,J,K,I,17,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
f:R=Q+w<<3
aJ= *_i32(a,uint32(j))
*_i32(a,uint32(R))=aJ
S=4
T= *_i32(a,uint32(j+S))
aK=int32(*_u8(a,uint32(T)))
U=w+1
*_i32(a,uint32(b)+68)=U
if aK!=0{goto v
}
V=0
w: *_i32(a,uint32(R+S))=V
W=G-1
if W!=0{c=P
G=W
j=j+8
s=U
goto n
}
goto k
o:au= *_i32(a,uint32(b)+64)
P=c
Q=au
w=s
goto f
s: *_i32(a,uint32(b)+72)=k
*_i32(a,uint32(b)+64)=t
aI= *_i32(a,uint32(b)+68)
P=k
Q=t
w=aI
goto f
q:v=0
if l0!=0{goto x
}
L=v
N=v
O=v
y:Fn15147(m,N,O,L,17,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
p:k=5
goto r
t: *_i32(a,uint32(l0)+52)=2
ay= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=ay+1
az= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(l0)+8)
aB= *_i32(a,uint32(l0)+4)
I=aB
J=az
K=aA
goto u
x: *_i32(a,uint32(l0)+52)=2
aD= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aD+1
aE= *_i32(a,uint32(l0)+16)
aF= *_i32(a,uint32(l0)+8)
aG= *_i32(a,uint32(l0)+4)
L=aG
N=aE
O=aF
goto y
v:V=T
goto w
l:x=B
X=B
z:g=l8+x<<2
aL= *_i32(a,uint32(g)+16)
aM= *_i32(a,uint32(g)+12)
l=aL-aM
aN= *(*int32)(unsafe.Add(a,_consts[128]))
n=m.T0[aN].(func(*base.Module,int32)int32)(m,l+1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if n!=0{goto A
}
y=0
if l0!=0{goto B
}
Y=y
Z=y
aa=y
C:Fn15147(m,Z,aa,Y,17,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
g:ag=0
*_u8(a,uint32(af+n))=uint8(ag)
aZ= *_i32(a,uint32(b)+8)
a0= *_i32(a,uint32(g))
a1= *_i32(a,uint32(g)+8)
a2=Fn15957(m,l0,ag,aZ,a0,a1,n)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2== -1{goto D
}
ah=X+1
if ah!=l6{x=x+5
X=ah
goto z
}
goto m
E:ab=0
z=ab
o=ab
F:aU= *_i32(a,uint32(g)+12)
h=aU+o
A=int32(*_u8(a,uint32(h)))
i=1
if l-4<=o{d=i
e=A
goto c
}
if A&255!=38{d=i
e=A
goto c
}
p=38
aV=int32(*_u8(a,uint32(h+1)))
if aV!=35{d=i
e=p
goto c
}
aW=int32(*_u8(a,uint32(h+2)))
if aW!=51{d=i
e=p
goto c
}
aX=int32(*_u8(a,uint32(h+3)))
if aX!=56{d=i
e=p
goto c
}
aY=int32(*_u8(a,uint32(h+4)))
if aY==59{goto G
}
ac=1
H:d=ac
e=p
c: *_u8(a,uint32(z+n))=uint8(e)
ad=z+1
ae=d+o
if ae<l{z=ad
o=ae
goto F
}
af=ad
goto g
A:if 0<l{goto E
}
af=0
goto g
B: *_i32(a,uint32(l0)+52)=2
aP= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aP+1
aQ= *_i32(a,uint32(l0)+16)
aR= *_i32(a,uint32(l0)+8)
aS= *_i32(a,uint32(l0)+4)
Y=aS
Z=aQ
aa=aR
goto C
G:ac=5
goto H
D:Fn15891(m,l0,8603578,9556107)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
goto b
}
func Fn16222(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,al,am,an,b,ao,ap,B,aq,ar,C,as,at,k,D,E int32
var F,au,G,H,av,q,aw,ax,I,ay,az,J,aA,aB,l,K int32
var L,N,aC,O,P,aD,r,aE,aF,Q,aG,aH,R,aI,aJ,n int32
var o,S,T,U,aK,V,W,aL,f,X,d,g,s,Y,Z,e int32
var h,aa,ab,p,aM,ac,ad,aN,ae,aO,i,t,af,ag,ah,j int32
var u,aP,ai,v,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,w,c,x,aj,y,ak,z float64
A=0
al=m.G0
am=m.G4
if al-am<65536{goto q
}
an=m.G0
b=an-80
m.G0=b
if l1<=1{goto r
}
if 4<=uint32(l1){goto s
}
if l1==3{goto t
}
w=float64(0)
u:I= *_i32(a,uint32(l0)+16)
if I==0{goto g
}
ay= *_i32(a,uint32(I))
if ay==3{goto h
}
Fn16188(m,l0,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
J= *_i32(a,uint32(l0)+16)
if J==0{goto g
}
aA= *_i32(a,uint32(J))
if aA==3{goto h
}
g: *_i32(a,uint32(b)+48)=8922361
Fn16140(m,l0,11,9742251,b+48)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:m.G0=b+80
return
q:base.Wasm_trap_unreachable()
for{}
r:if l0==0{goto b
}
*_i32(a,uint32(b))=8536904
Fn16140(m,l0,12,9742251,b)
a=m.M
ao=m.ExcPending
if ao==0{goto b
}
a:return
s:if l0==0{goto b
}
*_i32(a,uint32(b)+16)=8536904
Fn16140(m,l0,12,9742251,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
t:B= *_i32(a,uint32(l0)+16)
if B==0{goto i
}
aq= *_i32(a,uint32(B))
if aq==3{goto j
}
Fn16188(m,l0,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
C= *_i32(a,uint32(l0)+16)
if C==0{goto i
}
as= *_i32(a,uint32(C))
if as==3{goto j
}
i: *_i32(a,uint32(b)+32)=8922361
Fn16140(m,l0,11,9742251,b+32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
j:k= *_i32(a,uint32(l0)+20)
if k<=0{goto v
}
D=1
E=k-D
*_i32(a,uint32(l0)+20)=E
F= *_i32(a,uint32(l0)+28)
if k!=D{goto w
}
G=A
x: *_i32(a,uint32(l0)+16)=G
H=F+E<<2
av= *_i32(a,uint32(H))
*_i32(a,uint32(H))=0
q=av
y:a2= *_f64(a,uint32(q)+16)
aw= *_i32(a,uint32(l0)+12)
Fn16146(m,aw,q)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
w=a2
goto u
v:q=0
goto y
w:au= *_i32(a,uint32(F+k<<2-8))
G=au
goto x
h:l= *_i32(a,uint32(l0)+20)
if l<=0{goto z
}
K=1
L=l-K
*_i32(a,uint32(l0)+20)=L
N= *_i32(a,uint32(l0)+28)
if l!=K{goto A
}
O=A
B: *_i32(a,uint32(l0)+16)=O
P=N+L<<2
aD= *_i32(a,uint32(P))
*_i32(a,uint32(P))=0
r=aD
C:c= *_f64(a,uint32(r)+16)
aE= *_i32(a,uint32(l0)+12)
Fn16146(m,aE,r)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Q= *_i32(a,uint32(l0)+16)
if Q==0{goto k
}
aG= *_i32(a,uint32(Q))
if aG==4{goto l
}
Fn16215(m,l0,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
R= *_i32(a,uint32(l0)+16)
if R==0{goto k
}
aI= *_i32(a,uint32(R))
if aI==4{goto l
}
k: *_i32(a,uint32(b)+64)=8922361
Fn16140(m,l0,11,9742251,b- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
z:r=0
goto C
A:aC= *_i32(a,uint32(N+l<<2-8))
O=aC
goto B
l:n=0
if l0==n{f=n
goto m
}
o= *_i32(a,uint32(l0)+20)
if o<=0{f=n
goto m
}
S=1
T=o-S
*_i32(a,uint32(l0)+20)=T
U= *_i32(a,uint32(l0)+28)
if o!=S{goto D
}
V=n
E: *_i32(a,uint32(l0)+16)=V
W=U+T<<2
aL= *_i32(a,uint32(W))
*_i32(a,uint32(W))=0
f=aL
m:if base.F64_lt(c,float64(2.147483647e+09))==0{d=2147483647
goto d
}
if base.F64_ge(c,float64(1))==0{d=1
goto d
}
X=base.I32_trunc_sat_f64_s(c)
if base.F64_ge(base.F64_sub(c,base.F64_floor(c)),float64(0.5))==0{d=X
goto d
}
d=X+1
d:if l1!=3{g=2147483646
goto e
}
x=base.F64_floor(w)
if base.F64_ge(base.F64_sub(w,x),float64(0.5))!=0{goto F
}
aj=x
G:y=base.F64_floor(c)
if base.F64_ge(base.F64_sub(c,y),float64(0.5))!=0{goto H
}
ak=y
I:z=base.F64_add(aj,ak)
if base.F64_ge(z,float64(1))==0{g=0
goto e
}
if base.F64_lt(z,float64(2.147483647e+09))==0{g=2147483646
goto e
}
g=base.I32_trunc_sat_f64_s(z)-1
e:if g<d{goto n
}
s= *_i32(a,uint32(f)+24)
Y=0
if s==Y{goto J
}
Z=int32(*_u8(a,uint32(s)))
if Z==0{goto K
}
e=s
h=Z
aa=Y
L:ab=e+1
if 0<=base.I32_extend8_s(h){i=ab
goto f
}
p= -1
aM=int32(*_i8(a,uint32(ab)))
if-65<aM{j=p
goto c
}
ac=e+2
ad=224
if h&ad!=ad{i=ac
goto f
}
aN=int32(*_i8(a,uint32(ac)))
if-65<aN{j=p
goto c
}
ae=240
if h&ae==ae{goto M
}
i=e+3
f:t=aa+1
af=int32(*_u8(a,uint32(i)))
if af!=0{e=i
h=af
aa=t
goto L
}
ag=0
if ag<t{goto N
}
ah=ag
O:j=ah
c:u=j
o:if u<d{goto n
}
aP= *_i32(a,uint32(f)+24)
ai=d-1
v=Fn15601(m,aP,ai,g-ai)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if v==0{goto P
}
p:aS=Fn16187(m,l0,v)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn16145(m,l0,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aV].(func(*base.Module,int32))(m,v)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Q:a0= *_i32(a,uint32(l0)+12)
Fn16146(m,a0,f)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
D:aK= *_i32(a,uint32(U+o<<2-8))
V=aK
goto E
n:aX=Fn16187(m,l0,9844351)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn16145(m,l0,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto Q
F:aj=base.F64_add(x,float64(1))
goto G
H:ak=base.F64_add(y,float64(1))
goto I
J:u= -1
goto o
K:u=0
goto o
M:if h&248!=240{j=p
goto c
}
aO=int32(*_i8(a,uint32(e)+3))
if-65<aO{j=p
goto c
}
i=e+4
goto f
N:ah=t
goto O
P:Fn16138(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto p
goto p
}
func Fn16226(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,bL,c,bM,J,bN,as,bO,at,bP,bQ,j,au,av,aw,ax int32
var K,ay,bR,az,aA,L,aB,bS,N,r,aC,bT,bU,bV,d,aD int32
var O,aE,bW,aF,aG,bX,P,s,aH,bY,bZ,b0,e,aI,aJ,aK int32
var b1,aL,aM,b2,t,b3,b4,b5,aN,aO,aP,aQ,Q,aR,aS,aT int32
var aU,R,aV,aW,b6,aX,aY,aZ,b7,a0,b8,b9,u,ca,cb,S int32
var a1,a2,f,k,a3,a4,v,cc,a5,a6,cd,a7,ce,l,T,a8 int32
var a9,ba,n,U,bb,bc,b,V,W,bd,X,w,Y,x,Z,cf int32
var be,bf,o,bg,aa,bh,bi,y,z,A,ab,ac,ad,bj,cg,ae int32
var bk,bl,bm,bn,bo,B,af,bp,ch,ag,bq,g,h,ah,ai,br int32
var aj,C,bs,bt,ak,D,bu,ci,al,bv,am,i,p,bw,an,E int32
var F,ao,ap,G,cj,bx,by,q,bz,bA,bB,bC,bD,bE,ck,cl int32
var bF,bG,bH,H,aq,bI,cm,cn,ar,bJ,bK,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz int32
_=ck
I=0
bL=m.G0
c=bL-48
m.G0=c
if l0==I{goto f
}
if l1!=3{goto v
}
J= *_i32(a,uint32(l0)+20)
if J<=2{goto w
}
as= *_i32(a,uint32(l0)+16)
if as!=0{goto x
}
y:at=J-1
*_i32(a,uint32(l0)+20)=at
bP= *_i32(a,uint32(l0)+28)
ax=J
K=bP
ay=at
z:bR= *_i32(a,uint32(K+ax<<2-8))
az=K
aA=bR
L=ay
A: *_i32(a,uint32(l0)+16)=aA
aB=az+L<<2
bS= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=0
N=L
r=bS
B:aC= *_i32(a,uint32(l0)+16)
if aC==0{d=N
goto m
}
bT= *_i32(a,uint32(aC))
if bT==4{d=N
goto m
}
Fn16215(m,l0,1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(l0)+20)
d=bV
m:if d<=0{goto C
}
aD=1
O=d-aD
*_i32(a,uint32(l0)+20)=O
aE= *_i32(a,uint32(l0)+28)
if d!=aD{goto D
}
aF=0
E: *_i32(a,uint32(l0)+16)=aF
aG=aE+O<<2
bX= *_i32(a,uint32(aG))
*_i32(a,uint32(aG))=0
P=O
s=bX
F:aH= *_i32(a,uint32(l0)+16)
if aH==0{e=P
goto n
}
bY= *_i32(a,uint32(aH))
if bY==4{e=P
goto n
}
Fn16215(m,l0,1)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l0)+20)
e=b0
n:if e<=0{goto G
}
aI=1
aJ=e-aI
*_i32(a,uint32(l0)+20)=aJ
aK= *_i32(a,uint32(l0)+28)
if e!=aI{goto H
}
aL=0
I: *_i32(a,uint32(l0)+16)=aL
aM=aK+aJ<<2
b2= *_i32(a,uint32(aM))
*_i32(a,uint32(aM))=0
t=b2
J:b3= *_i32(a,uint32(l0)+8)
if b3!=0{goto g
}
b4= *_i32(a,uint32(l0)+12)
b5= *_i32(a,uint32(b4)+204)
if b5==0{goto h
}
aN= *_i32(a,uint32(s)+24)
if aN==0{goto K
}
aO=Fn37997(m,aN)
a=m.M
aP=0
if aP<aO{goto L
}
aQ=aP
M:Q=aQ
N:aR= *_i32(a,uint32(t)+24)
if aR==0{goto O
}
aS=Fn37997(m,aR)
a=m.M
aT=0
if aT<aS{goto P
}
aU=aT
Q:R=aU
R:if Q==0{goto h
}
if R==0{goto h
}
aV= -1
aW=10
b6=base.I32_div_u_s(R,aW)
aX=1
aY=b6+aX
aZ=base.I32_div_u_s(Q,aW)
b7=base.I32_div_u_s(aV,aY)
if uint32(b7)<=uint32(aZ){goto S
}
a0=aY*(aZ+aX)
T:b8=Fn16227(m,l0,a0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8<0{goto g
}
h:u=Fn15070(m,50)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if u==0{goto U
}
S= *_i32(a,uint32(r)+24)
a1=0
if S==a1{goto V
}
a2=int32(*_u8(a,uint32(S)))
if a2==0{goto W
}
f=S
k=a2
a3=a1
X:a4=f+1
if 0<=base.I32_extend8_s(k){l=a4
goto i
}
v= -1
cc=int32(*_i8(a,uint32(a4)))
if-65<cc{n=v
goto c
}
a5=f+2
a6=224
if k&a6!=a6{l=a5
goto i
}
cd=int32(*_i8(a,uint32(a5)))
if-65<cd{n=v
goto c
}
a7=240
if k&a7==a7{goto Y
}
l=f+3
i:T=a3+1
a8=int32(*_u8(a,uint32(l)))
if a8!=0{f=l
k=a8
a3=T
goto X
}
a9=0
if a9<T{goto Z
}
ba=a9
aa:n=ba
c:U=n
o:bb= *_i32(a,uint32(t)+24)
bc=int32(*_u8(a,uint32(bb)))
if bc==0{goto p
}
b=bb
V=bc
ab:W= *_i32(a,uint32(s)+24)
bd=0
X= -1
if W==bd{g=X
goto b
}
if b==0{g=X
goto b
}
w=int32(*_u8(a,uint32(b)))
if w==0{o=b
goto d
}
Y=b+1
if 0<=base.I32_extend8_s(w){o=Y
goto d
}
if w&64==0{o=Y
goto d
}
x=Y
Z=w
ac:cf=int32(*_u8(a,uint32(x)))
if cf==0{o=x
goto d
}
be=1
bf=x+be
if Z&32!=0{x=bf
Z=Z<<(uint(be)%32)
goto ac
}
o=bf
d:bg=int32(*_u8(a,uint32(W)))
if bg==0{g=X
goto b
}
aa=o-b
bh=0
if bh<aa{goto ad
}
bi=bh
ae:y=W
z=bg
A=bd
af:if aa<=0{goto j
}
if y==b{goto j
}
ab=y
ac=b
ad=bi-1
ag:bj=int32(*_u8(a,uint32(ab)))
cg=int32(*_u8(a,uint32(ac)))
if bj!=cg{goto ah
}
if ad==0{goto j
}
ae=1
if bj!=0{ab=ab+ae
ac=ac+ae
ad=ad-ae
goto ag
}
j:bk=0
if bk<A{goto ai
}
bl=bk
aj:h=bl
ak:if 0<=h{goto al
}
p=b
am:bw=0
if p==bw{bE=bw
goto an
}
an=1
E=p
ao:F=int32(*_u8(a,uint32(E)))
if F==0{bA=E
goto ap
}
ao=E+1
if 0<=base.I32_extend8_s(F){q=ao
goto k
}
if F&64==0{q=ao
goto k
}
ap=F
G=ao
aq:cj=int32(*_u8(a,uint32(G)))
if cj==0{q=G
goto k
}
bx=1
by=G+bx
if ap&32!=0{ap=ap<<(uint(bx)%32)
G=by
goto aq
}
q=by
k:bz=1
if bz<an{an=an-bz
E=q
goto ao
}
bA=q
ap:bB=bA-p
bC=0
if bC<bB{goto ar
}
bD=bC
as:bE=bD
an:ck=Fn15083(m,u,p,bE)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
q:bF=b+1
if 0<=base.I32_extend8_s(V){ar=bF
goto r
}
bG=V&255
bH=192
if bG&bH==bH{goto at
}
au: *_i32(a,uint32(c)+16)=8962137
Fn16140(m,l0,21,9742251,c+16)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
p:bK=Fn15072(m,u)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if bK==0{goto av
}
cq=Fn16216(m,l0,bK)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn16145(m,l0,cq)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
s:Fn15073(m,u)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
g:cu= *_i32(a,uint32(l0)+12)
Fn16146(m,cu,t)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(l0)+12)
Fn16146(m,cw,s)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(l0)+12)
Fn16146(m,cy,r)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
f:m.G0=c+48
return
v: *_i32(a,uint32(c)+32)=8536904
Fn16140(m,l0,12,9742251,c+32)
a=m.M
bM=m.ExcPending
if bM==0{goto f
}
a:return
w: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto f
aw:Fn16215(m,l0,1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
j= *_i32(a,uint32(l0)+20)
if j<=0{goto ax
}
au=1
av=j-au
*_i32(a,uint32(l0)+20)=av
aw= *_i32(a,uint32(l0)+28)
if j==au{az=aw
aA=I
L=0
goto A
}
ax=j
K=aw
ay=av
goto z
x:bO= *_i32(a,uint32(as))
if bO!=4{goto aw
}
goto y
ax:N=j
r=I
goto B
C:P=d
s=0
goto F
D:bW= *_i32(a,uint32(aE+d<<2-8))
aF=bW
goto E
G:t=0
goto J
H:b1= *_i32(a,uint32(aK+e<<2-8))
aL=b1
goto I
K:Q=0
goto N
L:aQ=aO
goto M
O:R=0
goto R
P:aU=aS
goto Q
S:a0=aV
goto T
U:Fn16138(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto g
V:U= -1
goto o
W:U=0
goto o
Y:if k&248!=240{n=v
goto c
}
ce=int32(*_i8(a,uint32(f)+3))
if-65<ce{n=v
goto c
}
l=f+4
goto i
Z:ba=T
goto aa
b:h=g
goto ak
ad:bi=aa
goto ae
ay:g= -1
goto b
ah:bm=y+1
if 0<=base.I32_extend8_s(z){ag=bm
goto t
}
bn= -1
bo=192
if z&bo!=bo{g=bn
goto b
}
B=bm
af=z
az:if af&64==0{ag=B
goto t
}
bp=1
ch=int32(*_i8(a,uint32(B)))
if ch< -64{B=B+bp
af=af<<(uint(bp)%32)
goto az
}
g=bn
goto b
ai:bl=A
goto aj
t:bq=int32(*_u8(a,uint32(ag)))
if bq!=0{y=ag
z=bq
A=A+1
goto af
}
goto ay
al:if U<=h{goto q
}
ah= *_i32(a,uint32(r)+24)
ai=0
if ah==ai{am=ai
goto l
}
if h<0{am=ai
goto l
}
if h==0{goto aA
}
br=h
aj=ah
aB:C=int32(*_u8(a,uint32(aj)))
if C==0{goto aC
}
bs=aj+1
if 0<=base.I32_extend8_s(C){al=bs
goto u
}
bt=192
if C&bt!=bt{goto aD
}
ak=C
D=bs
aE:if ak&64==0{al=D
goto u
}
bu=1
ci=int32(*_i8(a,uint32(D)))
if ci< -64{ak=ak<<(uint(bu)%32)
D=D+bu
goto aE
}
i=0
e:if i==0{goto q
}
p=i
goto am
l:i=am
goto e
aA:i=ah
goto e
aF:am=al
goto l
aC:i=0
goto e
u:bv=br-1
if bv!=0{br=bv
aj=al
goto aB
}
goto aF
aD:i=0
goto e
ar:bD=bB
goto as
r:bJ=int32(*_u8(a,uint32(ar)))
if bJ!=0{b=ar
V=bJ
goto ab
}
goto p
at:H=bF
aq=bG
aG:if aq&64==0{ar=H
goto r
}
bI=1
cm=int32(*_i8(a,uint32(H)))
if cm< -64{H=H+bI
aq=aq<<(uint(bI)%32)
goto aG
}
goto au
av:Fn16138(m,l0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto s
goto s
}
func Fn17957(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,af,d,b,ag,h,ah,ai,y,z,aj,ak,A,al,am,B int32
var an,C,ao,ap,D,aq,ar,as,E,at,F,au,av,aw,G,ax int32
var ay,az,aA,H,aB,aC,I,J,K,aD,L,aE,aF,N,aG,aH int32
var O,aI,aJ,P,aK,aL,Q,aM,R,aN,S,aO,k,aP,aQ,T int32
var aR,q,aS,aT,r,aU,aV,aW,U,aX,l,f,e,V,aY,g int32
var n,i,aZ,W,s,X,Y,t,u,v,Z,o,j,aa,ab,ac int32
var ad,ae,w,a0,a1,a2,a3,c int32
var x int64
_=a2
p=0
af=m.G0
d=af-16
m.G0=d
b= *_i32(a,uint32(l0)+40)
if l0==p{goto f
}
ag= *_i32(a,uint32(l0)+44)
h=ag
g:if b==0{c=p
goto b
}
if h==0{c=p
goto b
}
ah= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=ah& -16
ai= *_i32(a,uint32(b)+16)
if ai==1{goto c
}
x=0
*_i64(a,uint32(b)+2568)=x
y=0
*_i32(a,uint32(b)+8)=y
*_i64(a,uint32(b))=x
*_i32(a,uint32(b)+16)=1
z= *_i32(a,uint32(b)+28)
*_i64(a,uint32(z)+84)=x
*_i32(a,uint32(z))=y
aj= *_i32(a,uint32(l0)+28)
if aj&-1&256==0{goto c
}
ak= *_i32(a,uint32(b)+28)
*_i32(a,uint32(ak)+88)=1
c:A= *_i32(a,uint32(b)+4)
if 1502<=A{goto h
}
C= *_i32(a,uint32(b))
if 1503<=C{goto i
}
if C<A{goto j
}
F= *_i32(a,uint32(b)+2568)
au= *_i32(a,uint32(b)+2572)
if uint32(F)<uint32(au){goto k
}
ay= *_i32(a,uint32(b)+2564)
if uint32(ay)<uint32(F){goto l
}
aC= *_i32(a,uint32(b)+2560)
I=b+2568
J=b+2572
K=Fn17958(m,l0,h,aC,I,J)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if K<=0{c=K
goto b
}
L= *_i32(a,uint32(b)+4)
if L<0{goto m
}
*_i32(a,uint32(d)+8)=L
aH= *_i32(a,uint32(b))
*_i32(a,uint32(d)+12)=aH
O=Fn17958(m,l0,h,b+32,d+12,d+8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(d)+12)
*_i32(a,uint32(b))=aJ
P= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+4)=P
if O<=0{c=O
goto b
}
if 1503<=P{goto n
}
if l1==0{goto o
}
R=0
if l2<=R{c=R
goto b
}
aN=base.I32_div_u_s(l2,int32(48))
S=2
aO=base.I32_div_u_s(l2+S,int32(3))
k=aN<<1+aO<<(uint(S)%32)+82
if k<0{goto p
}
q= *_i32(a,uint32(b)+2560)
if q!=0{goto q
}
r:Fn18829(m,q,9135073,472)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i64(a,uint32(b)+2560)=0
r=Fn18826(m,k,9135073,475)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+2560)=r
if r==0{goto s
}
*_i32(a,uint32(b)+2564)=k
l=r
t:f=0
*_i32(a,uint32(d)+4)=f
e= *_i32(a,uint32(b)+28)
V=d+4
aY=m.G0
g=aY-16
m.G0=g
*_i32(a,uint32(V))=f
if l2<=f{w=f
goto d
}
n= *_i32(a,uint32(e))
i=48-n
if l2<i{goto u
}
if n==0{goto v
}
W=e+4
if i!=0{goto w
}
x:s=0
*_i32(a,uint32(g)+12)=s
X=Fn18017(m,e,l,W,48,g+12)
a=m.M
*_i32(a,uint32(e))=s
Y=l+X
*_u8(a,uint32(Y))=uint8(s)
t=Y
u=l1+i
v=l2-i
Z=X
y:o=0
*_i32(a,uint32(g)+8)=o
j=base.I32_rem_s(v,int32(48))
aa=v-j
ab=Fn18017(m,e,t,u,aa,g+8)
a=m.M
*_u8(a,uint32(t+ab))=uint8(o)
ac=ab+Z
if o<=ac{goto z
}
ad=o
ae=f
A: *_i32(a,uint32(V))=ae
w=ad
d:m.G0=g+16
if w==0{goto B
}
*_i32(a,uint32(b)+2572)=0
a0= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+2568)=a0
a1= *_i32(a,uint32(b)+2560)
a2=Fn17958(m,l0,h,a1,I,J)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=l2
b:m.G0=d+16
return c
f:h=0
goto g
h:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9135073,429,8889870)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
B=0
Fn17930(m,32,786691,B,B)
a=m.M
an=m.ExcPending
if an==0{c= -1
goto b
}
a:return 0
i:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9135073,433,8889870)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
D=0
Fn17930(m,32,786691,D,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c= -1
goto b
j:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9135073,437,8889870)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
E=0
Fn17930(m,32,786691,E,E)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c= -1
goto b
k:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9135073,441,8889870)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
G=0
Fn17930(m,32,786691,G,G)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c= -1
goto b
l:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9135073,445,8889870)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
H=0
Fn17930(m,32,786691,H,H)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c= -1
goto b
m:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9135073,163,8481331)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
N=0
Fn17930(m,32,786691,N,N)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c= -1
goto b
n:Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9135073,457,8889870)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Q=0
Fn17930(m,32,786691,Q,Q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c= -1
goto b
o:c=0
goto b
p:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9135073,467,8889870)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
T=0
Fn17930(m,32,102,T,T)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c= -1
goto b
q:aS= *_i32(a,uint32(b)+2564)
if uint32(k)<=uint32(aS){l=q
goto t
}
goto r
s:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9135073,477,8889870)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
U=0
Fn17930(m,32,786688,U,U)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c= -1
goto b
u:if l2!=0{goto C
}
D:aZ= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aZ+l2
w=1
goto d
C:base.MemoryCopy(m,e+n+4,l1,l2)
goto D
v:t=l
u=l1
v=l2
Z=f
goto y
w:base.MemoryCopy(m,n+W,l1,i)
goto x
z:if j==0{goto e
}
if j==0{goto e
}
base.MemoryCopy(m,e+4,u+aa,j)
e: *_i32(a,uint32(e))=j
ad=1
ae=ac
goto A
B:c= -1
goto b
}
func Fn19927(m*base.Module,l0 int32)int32{a:=m.M
var al,am,an,c,ao,f,G,H,I,ap,J,aq,v,w,g,x int32
var q,ar,as,at,o,au,y,h,r,av,aw,ax,p,ay,az,K int32
var aA,z,s,A,t,aB,aC,aD,i,b,aE,aF,aG,B,aH,aI int32
var aJ,L,aK,aL,aM,aN,C,N,aO,aP,O,j,aQ,P,aR,aS int32
var aT,aU,aV,aW,Q,R,aX,aY,d,aZ,a0,a1,S,T,U,V int32
var W,X,a2,u,a3,Y,a4,a5,Z,a6,a7,a8,a9,k,l,ba int32
var bb,bc,bd,aa,ab,ac,be,bf,bg,bh,bi,D,bj,bk,ad,bl int32
var bm,bn,n,ae,af,bo,ag,bp,E,ah,ai,aj,F,bq,br,ak int32
var e int32
al=m.G0
am=m.G4
if al-am<65536{goto n
}
an=m.G0
c=an-32
m.G0=c
ao= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(ao)+20)
if f&4194308==0{goto o
}
G=f&4
if f&4194304==0{goto f
}
H=f&12
if f&8388608==0{goto p
}
J= *_i32(a,uint32(l0)+84)
if J==0{goto q
}
aq= *_i32(a,uint32(J))
v=aq
r:if v<=0{goto f
}
w=v
k:g=0
s: *_i32(a,uint32(l0)+96)=g
x= *_i32(a,uint32(l0)+84)
q=0
if x==q{o=q
goto g
}
if g<0{o=q
goto g
}
ar= *_i32(a,uint32(x))
if ar<=g{o=q
goto g
}
as= *_i32(a,uint32(x)+4)
at= *_i32(a,uint32(as+g<<2))
o=at
g: *_i32(a,uint32(l0)+104)=o
au=int32(*_u8(a,uint32(o)+133))
if au&32!=0{goto t
}
y= *_i32(a,uint32(l0)+84)
h=g+1
r=0
if y==r{p=r
goto h
}
if h<0{p=r
goto h
}
av= *_i32(a,uint32(y))
if av<=h{p=r
goto h
}
aw= *_i32(a,uint32(y)+4)
ax= *_i32(a,uint32(aw+h<<2))
p=ax
h: *_i32(a,uint32(l0)+108)=p
if p==0{goto u
}
K= *_i32(a,uint32(l0)+16)
if K==0{goto v
}
aA= *_i32(a,uint32(K))
z=aA
w:if z<0{goto c
}
s= *_i32(a,uint32(l0)+96)
if z<=s{goto c
}
A= *_i32(a,uint32(l0)+16)
t=0
if A==t{i=t
goto i
}
if s<0{i=t
goto i
}
aB= *_i32(a,uint32(A))
if aB<=s{i=t
goto i
}
aC= *_i32(a,uint32(A)+4)
aD= *_i32(a,uint32(aC+s<<2))
i=aD
i:if i==0{goto c
}
b=Fn19100(m,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if b==0{goto c
}
if b==0{goto x
}
aF= *_i32(a,uint32(b)+16)
aG=Fn19452(m,aF)
a=m.M
B=aG
y:if B<=0{goto z
}
aH=Fn19099(m,i)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto A
}
aK= *_i32(a,uint32(l0)+84)
aL= *_i32(a,uint32(l0))
aM=Fn19896(m,b,aK,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM<=0{k=b
l=0
goto d
}
C=0
B:N=c+8
if b==0{goto C
}
aO= *_i32(a,uint32(b)+16)
aP=Fn19453(m,aO,C)
a=m.M
O=aP
D:j= *_i32(a,uint32(O))
if j==0{goto l
}
if N!=0{goto E
}
l:P= *_i32(a,uint32(c)+8)
if P!=0{goto F
}
Q=0
G:R=0
aX= *_i32(a,uint32(l0)+104)
aY= *_i32(a,uint32(l0)+108)
d=Fn19105(m,Q,aX,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if d==0{k=b
l=R
goto d
}
a0= *_i32(a,uint32(d))
a1= *_i32(a,uint32(j))
S=Fn19073(m,a0,a1)
a=m.M
if S!=0{u=S
goto j
}
T=8
U=Fn17056(m,d+T,j+T)
a=m.M
if U!=0{u=U
goto j
}
V=24
W=Fn17056(m,d+V,j+V)
a=m.M
if W!=0{u=W
goto j
}
X=40
a2=Fn16995(m,d+X,j+X)
a=m.M
u=a2
j:if u!=0{goto H
}
a4=Fn19103(m,b,d,c+28,c+24,c+20,c+16,c+12)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if 0<a4{goto I
}
J:k=b
l=d
d:Fn19083(m,l)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn19096(m,k)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
c:if base.B2i32(H==12)==0{goto K
}
L:bj=Fn19929(m,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{n=h
goto e
}
M:e=0
b:m.G0=c+32
return e
n:base.Wasm_trap_unreachable()
for{}
o:e=1
goto b
f:if G==0{goto N
}
ae=12582912
if f&ae==ae{goto O
}
if f&8!=0{goto P
}
bp= *_i32(a,uint32(l0)+124)
if bp!=0{goto Q
}
E=0
R:ah=1
ai=4194312
aj=base.B2i32(f&ai==ai)
if E<aj{e=ah
goto b
}
F=aj
S: *_i32(a,uint32(l0)+96)=F
bq=Fn19929(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto M
}
ak=F+1
if ak!=E+1{F=ak
goto S
}
e=ah
goto b
p:I=1
if H==12{w=I
goto k
}
ap= *_i32(a,uint32(l0)+124)
if ap==0{w=I
goto k
}
e=1
goto b
q:v= -1
goto r
e:if n!=w{g=n
goto s
}
goto f
t:n=g+1
goto e
T:Fn19083(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn19096(m,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
n=h
goto e
m: *_i32(a,uint32(l0)+100)=ac
be= *_i32(a,uint32(l0)+32)
bf=m.T0[be].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e=bf
goto b
u:ay= *_i32(a,uint32(l0)+20)
az=int32(*_u8(a,uint32(ay)+22))
if az&8!=0{n=h
goto e
}
ac=74
goto m
v:z= -1
goto w
a:return 0
U:Fn19083(m,d)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn19096(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if Z!=1{goto c
}
aa= *_i32(a,uint32(l0)+100)
if aa!=0{goto V
}
ab=74
W:ac=ab
goto m
x:B= -1
goto y
z:k=b
l=0
goto d
A:Fn19096(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
L=0
k=L
l=L
goto d
C:O=0
goto D
E:aQ= *_i32(a,uint32(j))
*_i32(a,uint32(N))=aQ
goto l
F:aR=Fn19065(m,P)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn19057(m,aR)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn18477(m,aT)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Q=aV
goto G
H:Fn19083(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Y=C+1
if B!=Y{C=Y
goto B
}
k=b
l=R
goto d
I:Z= *_i32(a,uint32(c)+28)
if Z!=0{goto U
}
a6= *_i32(a,uint32(c)+16)
a7= *_i32(a,uint32(c)+12)
a8=Fn19104(m,a6,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto T
}
goto J
V:ab=aa
goto W
X: *_i32(a,uint32(l0)+100)=74
ad=0
bl= *_i32(a,uint32(l0)+32)
bm=m.T0[bl].(func(*base.Module,int32,int32)int32)(m,ad,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{e=ad
goto b
}
n=h
goto e
K:D=0
if base.B2i32(g==D)&base.B2i32(G!=D)==D{goto X
}
goto L
N:e=1
goto b
O:e=1
goto b
P:af= *_i32(a,uint32(l0)+84)
if af==0{goto Y
}
bo= *_i32(a,uint32(af))
ag=bo
Z:E=ag-1
goto R
Y:ag= -1
goto Z
Q:e=1
goto b
}
func Fn20044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,w,x,k,y,f,z,A,B,C,e,D,c,E,F,G int32
var H,I,J,K,L,N,O,P,Q,R,S,T,l,U,g,d int32
var V,b,n,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,o,al,am,an,ao,ap,h,aq,p,i,ar,j,as,q int32
var at,au,r,s,t,u,av int32
v=m.G0
w=m.G4
if v-w<65536{goto h
}
x=m.G0
m.G0=x-32
k=Fn22815(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l3))=k
if k!=0{goto i
}
j:Fn18735(m,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j= *_i32(a,uint32(l3))
if j==0{goto k
}
as= *_i32(a,uint32(j)+4)
q=as
l:Fn18735(m,q)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn22816(m,j)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
r=0
*_i32(a,uint32(l3))=r
u=r
m:av=m.G0
m.G0=av+32
return u
h:base.Wasm_trap_unreachable()
for{}
a:return 0
n:s= *_i32(a,uint32(l3))
if s!=0{goto o
}
p:t= *_i32(a,uint32(l3))
if t!=0{goto q
}
r: *_i32(a,uint32(l2))=24380800
u=1
goto m
i:f=Fn18827(m,164,9120782,486)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if f!=0{goto s
}
p=0
t:i=p
f:if i!=0{goto n
}
goto j
s:A=Fn18734(m,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto u
}
e=Fn18739(m,f,17)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{l=0
goto g
}
c=l1
e:E= *_i32(a,uint32(c))
switch E{case 0:goto v
default:case 42:goto w
case 43:goto x
case 44:goto y
case 45:goto z
case 48:goto A
case 49:goto B
case 50:goto C
}
c:c=c+8
goto e
u:Fn18829(m,f,9120782,489)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i=0
goto f
g:if l==0{goto D
}
g=0
if f==g{h=g
goto b
}
d=Fn18739(m,f,18)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if d==0{h=g
goto b
}
*_i32(a,uint32(d))=l0
b=l1
d:n= *_i32(a,uint32(b))
switch n-105{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
case 4:goto I
case 5:goto J
case 6:goto K
default:}
switch n{case 0:goto L
default:case 4:goto M
}
N:b=b+8
goto d
v:l=1
goto g
z:S= *_i32(a,uint32(e)+24)
if S!=0{goto c
}
T= *_i32(a,uint32(c+4))
*_i32(a,uint32(e)+24)=T
goto c
y:Q= *_i32(a,uint32(e)+20)
if Q!=0{goto c
}
R= *_i32(a,uint32(c+4))
*_i32(a,uint32(e)+20)=R
c=c+8
goto e
C:O= *_i32(a,uint32(e)+16)
if O!=0{goto c
}
P= *_i32(a,uint32(c+4))
*_i32(a,uint32(e)+16)=P
c=c+8
goto e
A:L= *_i32(a,uint32(e)+12)
if L!=0{goto c
}
N= *_i32(a,uint32(c+4))
*_i32(a,uint32(e)+12)=N
c=c+8
goto e
B:J= *_i32(a,uint32(e)+8)
if J!=0{goto c
}
K= *_i32(a,uint32(c+4))
*_i32(a,uint32(e)+8)=K
c=c+8
goto e
x:H= *_i32(a,uint32(e)+4)
if H!=0{goto c
}
I= *_i32(a,uint32(c+4))
*_i32(a,uint32(e)+4)=I
c=c+8
goto e
w:F= *_i32(a,uint32(e))
if F!=0{goto c
}
G= *_i32(a,uint32(c+4))
*_i32(a,uint32(e))=G
c=c+8
goto e
D:Fn18735(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i=0
goto f
b:if h==0{goto O
}
*_i32(a,uint32(f)+156)=1
p=f
goto t
L:ae= *_i32(a,uint32(d)+12)
if ae==0{h=g
goto b
}
af= *_i32(a,uint32(d)+16)
if af==0{h=g
goto b
}
ag= *_i32(a,uint32(d)+24)
if ag==0{h=g
goto b
}
ah= *_i32(a,uint32(d)+28)
if ah==0{h=g
goto b
}
ai= *_i32(a,uint32(d)+32)
if ai==0{h=g
goto b
}
aj= *_i32(a,uint32(d)+36)
if aj==0{h=g
goto b
}
ak= *_i32(a,uint32(d)+40)
if ak==0{h=g
goto b
}
o=Fn19029(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(d)+8)=o
if o==0{h=g
goto b
}
am= *_i32(a,uint32(d))
an= *_i32(a,uint32(d)+16)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,am,11649,11650,11651,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h=base.B2i32(ao!=0)
goto b
K:ad= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+40)=ad
goto N
J:ac= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+36)=ac
b=b+8
goto d
I:ab= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+32)=ab
b=b+8
goto d
H:aa= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+28)=aa
b=b+8
goto d
G:Z= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+24)=Z
b=b+8
goto d
F:Y= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+20)=Y
b=b+8
goto d
E:X= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+16)=X
b=b+8
goto d
M:W= *_i32(a,uint32(b+4))
*_i32(a,uint32(d)+12)=W
b=b+8
goto d
O:Fn18735(m,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
i=0
goto f
k:q=0
goto l
o: *_i32(a,uint32(s)+4)=i
goto p
q: *_i32(a,uint32(t))=l0
goto r
}
func Fn21586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,ab,f,ac,ad,ae,af,ag,C,ah,ai,aj,ak,D,al,E int32
var am,F,an,G,ao,j,ap,aq,ar,H,as,s,I,k,l,at int32
var au,J,av,n,aw,ax,ay,b,az,o,p,q,K,i,aA,aB int32
var aC,aD,aE,aF,aG,aH,g,L,x,N,aI,aJ,aK,aL,aM,aN int32
var O,t,r,aO,u,aP,aQ,P,Q,aR,aS,aT,R,S,aU,aV int32
var aW,T,U,aX,aY,aZ,y,z,v,A,V,a0,a1,a2,B,W int32
var X,Y,c,d,a3,a4,h int32
var w,Z,aa int64
e=0
ab=m.G0
f=ab-80
m.G0=f
ac=Fn21587(m,l0,l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{h=e
goto c
}
ae= *_i32(a,uint32(l0)+4)
if ae==0{goto h
}
ai= *_i32(a,uint32(l0)+12)
if ai==0{goto i
}
E= *_i32(a,uint32(l0+32))
am= *_i32(a,uint32(l0)+40)
w= *_i64(a,uint32(l0)+24)
F= *_i32(a,uint32(l0)+16)
an= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(l0)+4)
j=Fn18082(m,E)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if j<=0{h=e
goto c
}
if l2!= -1{goto e
}
if j!=1{goto e
}
Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9135365,469,8877805)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
H=0
Fn17930(m,57,105,H,H)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
h=e
c:m.G0=f+80
return h
a:return 0
h:Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9135365,316,8877801)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
C=0
Fn17930(m,57,130,C,C)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=e
goto c
i:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9135365,321,8877801)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
D=0
Fn17930(m,57,131,D,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
h=e
goto c
e:if am!=0{goto j
}
if w!=0{goto f
}
k=123
l=298
d:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9135365,l,9047072)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
J=0
Fn17930(m,57,k,J,J)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h=e
goto c
f:n=Fn18693(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if n==0{h=e
goto c
}
ax=Fn18689(m,n,ao,G,E)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{c=e
d=e
goto b
}
b=Fn18693(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if b==0{goto k
}
if l2==0{goto l
}
o=l1
p=l2
q=1
m:K=8
*_i32(a,uint32(f)+12)=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(K)%32))^base.I32_rotr(q,K)
i=0
aA=Fn18695(m,b,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{c=b
d=i
goto b
}
aC=Fn18690(m,b,an,F)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{c=b
d=i
goto b
}
aE=Fn18690(m,b,f+12,4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{c=b
d=i
goto b
}
aG=Fn18691(m,b,f+16,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{c=b
d=i
goto b
}
if p<j{goto n
}
g=j
o:if g!=0{goto p
}
q:if 2<=uint64(w){goto r
}
s:X=1
Y=p-g
if Y!=0{o=o+g
p=Y
q=q+X
goto m
}
c=b
d=X
b:Fn18694(m,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn18694(m,n)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
h=d
goto c
j:s=294
if G==0{goto t
}
I=112
if uint32(l2<<3)<uint32(I){goto u
}
if F<16{k=I
l=s
goto d
}
if 1000<=uint64(w){goto f
}
k=123
l=s
goto d
t:k=254
l=s
goto d
u:k=171
l=s
goto d
k:c=0
d=e
goto b
l:c=b
d=1
goto b
n:g=p
goto o
p:base.MemoryCopy(m,o,f+16,g)
goto q
r:L=1
if g<=L{goto v
}
x=g
w:N=x&3
Z=1
x:aI=Fn18695(m,b,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{c=b
d=i
goto b
}
aK=Fn18690(m,b,f+16,j)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{c=b
d=i
goto b
}
aM=Fn18691(m,b,f+16,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{c=b
d=i
goto b
}
if p<=0{goto g
}
O=0
if 4<=g{goto y
}
z=O
z:v=o+z
A=f+16+z
V=N
A:a0=int32(*_u8(a,uint32(v)))
a1=int32(*_u8(a,uint32(A)))
a2=a0^a1
*_u8(a,uint32(v))=uint8(a2)
B=1
W=V-B
if W!=0{v=v+B
A=A+B
V=W
goto A
}
g:aa=Z+1
if aa!=w{Z=aa
goto x
}
goto s
v:x=L
goto w
y:t=O
B:r=o+t
aO=int32(*_u8(a,uint32(r)))
u=f+16+t
aP=int32(*_u8(a,uint32(u)))
aQ=aO^aP
*_u8(a,uint32(r))=uint8(aQ)
P=1
Q=r+P
aR=int32(*_u8(a,uint32(Q)))
aS=int32(*_u8(a,uint32(u+P)))
aT=aR^aS
*_u8(a,uint32(Q))=uint8(aT)
R=2
S=r+R
aU=int32(*_u8(a,uint32(S)))
aV=int32(*_u8(a,uint32(u+R)))
aW=aU^aV
*_u8(a,uint32(S))=uint8(aW)
T=3
U=r+T
aX=int32(*_u8(a,uint32(U)))
aY=int32(*_u8(a,uint32(u+T)))
aZ=aX^aY
*_u8(a,uint32(U))=uint8(aZ)
y=t+4
if x&2147483644!=y{t=y
goto B
}
if N==0{goto g
}
z=y
goto z
}
func Fn21800(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,aR,d,e,aS,aT,R,aU,aV,c,aW,aX,S,q,T,aY int32
var U,V,r,aZ,a0,a1,a2,W,s,X,a3,Y,Z,t,a4,a5 int32
var a6,a7,aa,u,ab,a8,ac,ad,v,a9,ba,bb,bc,ae,w,af int32
var bd,ag,ah,x,be,bf,bg,bh,ai,y,aj,bi,ak,al,z,am int32
var bj,bk,an,A,ao,bl,ap,aq,B,C,ar,as,bm,k,bn,bo int32
var at,D,au,bp,av,aw,h,bq,br,bs,bt,ax,E,ay,bu,az int32
var aA,F,bv,bw,bx,aB,G,aC,by,aD,aE,i,aF,bz,bA,H int32
var bB,bC,bD,aG,bE,f,bF,bG,l,bH,bI,bJ,bK,bL,bM,bN int32
var aH,j,n,aI,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ int32
var b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var b,cg,ch,ci,cj,aJ,ck,aK,I,cl,o,aL,p,J,K,aM int32
var aN,cm,cn,L,N,O,aO,co,cp,P,cq,cr,aP,aQ,cs,Q int32
g=0
aR=m.G0
d=aR-32
m.G0=d
*_i32(a,uint32(d)+16)=g
*_i32(a,uint32(d)+12)=g
e= *_i32(a,uint32(l0)+8)
if e==g{goto z
}
aV= *_i32(a,uint32(l0)+44)
c=Fn17281(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if c==0{Q=g
goto e
}
Fn17286(m,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if l1==0{goto f
}
S= *_i32(a,uint32(l1))
if S==0{goto f
}
q=l1
T=S
A:aY=Fn37990(m,8870585,T)
a=m.M
if aY==0{goto B
}
U=q+20
V= *_i32(a,uint32(U))
if V!=0{q=U
T=V
goto A
}
f:r=0
C:if r==0{goto g
}
aZ=Fn17710(m,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn18897(m,r,aZ)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto g
}
b=0
b:cg= *_i32(a,uint32(d)+12)
Fn18829(m,cg,9121902,757)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(d)+16)
Fn18829(m,ci,9121902,758)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if c!=0{goto D
}
h:Fn17285(m,c)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
Q=b
e:m.G0=d+32
return Q
z:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9121902,675,8569520)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
R=0
Fn17930(m,57,177,R,R)
a=m.M
aU=m.ExcPending
if aU==0{Q=g
goto e
}
a:return 0
g:if l1==0{goto i
}
W= *_i32(a,uint32(l1))
if W==0{goto i
}
s=l1
X=W
E:a3=Fn37990(m,8541551,X)
a=m.M
if a3==0{goto F
}
Y=s+20
Z= *_i32(a,uint32(Y))
if Z!=0{s=Y
X=Z
goto E
}
i:t=0
G:if t==0{goto j
}
a4=Fn17763(m,e)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn18897(m,t,a4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto j
}
b=0
goto b
B:r=q
goto C
j:if l1==0{goto k
}
aa= *_i32(a,uint32(l1))
if aa==0{goto k
}
u=l1
ab=aa
H:a8=Fn37990(m,8967613,ab)
a=m.M
if a8==0{goto I
}
ac=u+20
ad= *_i32(a,uint32(ac))
if ad!=0{u=ac
ab=ad
goto H
}
k:v=0
J:if v==0{goto l
}
a9=Fn17770(m,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn18897(m,v,a9)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto l
}
b=0
goto b
F:t=s
goto G
l:if l1==0{goto m
}
ae= *_i32(a,uint32(l1))
if ae==0{goto m
}
w=l1
af=ae
K:bd=Fn37990(m,8541416,af)
a=m.M
if bd==0{goto L
}
ag=w+20
ah= *_i32(a,uint32(ag))
if ah!=0{w=ag
af=ah
goto K
}
m:x=0
M:if x==0{goto n
}
be=Fn17764(m,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=Fn18897(m,x,be)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto n
}
b=0
goto b
I:v=u
goto J
n:if l1==0{goto o
}
ai= *_i32(a,uint32(l1))
if ai==0{goto o
}
y=l1
aj=ai
N:bi=Fn37990(m,8402745,aj)
a=m.M
if bi==0{goto O
}
ak=y+20
al= *_i32(a,uint32(ak))
if al!=0{y=ak
aj=al
goto N
}
o:z=0
P:if z!=0{goto Q
}
R:if l1==0{goto p
}
an= *_i32(a,uint32(l1))
if an==0{goto p
}
A=l1
ao=an
S:bl=Fn37990(m,8501587,ao)
a=m.M
if bl==0{goto T
}
ap=A+20
aq= *_i32(a,uint32(ap))
if aq!=0{A=ap
ao=aq
goto S
}
p:B=0
U:if B!=0{goto V
}
W:if l1==0{goto q
}
at= *_i32(a,uint32(l1))
if at==0{goto q
}
D=l1
au=at
X:bp=Fn37990(m,8464472,au)
a=m.M
if bp==0{goto Y
}
av=D+20
aw= *_i32(a,uint32(av))
if aw!=0{D=av
au=aw
goto X
}
q:h=0
Z:if l2==0{goto aa
}
if h==0{goto c
}
bs=Fn18915(m,h,9399557)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto c
}
b=0
goto b
L:x=w
goto M
O:z=y
goto P
Q:am=0
bj=Fn18897(m,z,am)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{b=am
goto b
}
goto R
T:B=A
goto U
V:C=0
ar= -1
if l0==C{k=ar
goto r
}
as= *_i32(a,uint32(l0)+8)
if as==0{k=ar
goto r
}
bm= *_i32(a,uint32(as)+24)
k=bm
r:if k<0{b=C
goto b
}
bn=Fn18897(m,B,k)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{b=C
goto b
}
goto W
Y:h=D
goto Z
c:if l1==0{goto s
}
aB= *_i32(a,uint32(l1))
if aB==0{goto s
}
G=l1
aC=aB
ab:by=Fn37990(m,8414207,aC)
a=m.M
if by==0{goto ac
}
aD=G+20
aE= *_i32(a,uint32(aD))
if aE!=0{G=aD
aC=aE
goto ab
}
s:i=0
ad:if i==0{goto t
}
aF= *_i32(a,uint32(l0)+12)
if aF==0{goto ae
}
bC= *_i32(a,uint32(i)+8)
bD= *_i32(a,uint32(i)+12)
aG=Fn17793(m,e,aF,4,bC,bD,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(i)+16)=aG
if aG!=0{goto t
}
b=0
goto b
u:if l1==0{goto v
}
ax= *_i32(a,uint32(l1))
if ax==0{goto v
}
E=l1
ay=ax
af:bu=Fn37990(m,8862317,ay)
a=m.M
if bu==0{goto ag
}
az=E+20
aA= *_i32(a,uint32(az))
if aA!=0{E=az
ay=aA
goto af
}
v:F=0
ah:if F==0{goto c
}
bv= *_i32(a,uint32(l0)+32)
bw=Fn18897(m,F,int32(uint32(bv)>>12)&1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw!=0{goto c
}
b=0
goto b
aa:if h==0{goto u
}
bq=Fn18915(m,h,9380371)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto u
}
b=0
goto b
ag:F=E
goto ah
t:f=0
*_i32(a,uint32(d)+28)=f
*_i32(a,uint32(d)+24)=f
*_i32(a,uint32(d)+20)=f
bF= *_i32(a,uint32(e))
bG= *_i32(a,uint32(bF)+4)
if bG!=407{goto w
}
l=0
bH= *_i32(a,uint32(e))
bI= *_i32(a,uint32(bH)+4)
if bI!=407{j=l
goto d
}
bJ= *_i32(a,uint32(e)+44)
if bJ==0{j=l
goto d
}
bK= *_i32(a,uint32(e)+48)
if bK==0{j=l
goto d
}
bL= *_i32(a,uint32(e)+52)
if bL==0{goto ai
}
bM= *_i32(a,uint32(e)+56)
if bM==0{j=l
goto d
}
bN= *_i32(a,uint32(e)+60)
if bN!=0{goto aj
}
aH=683
ak:j=aH
d:n=j
al:if n==682{goto am
}
if n!=683{b=f
goto b
}
aI=8573729
an:bO=Fn17770(m,e)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=Fn18888(m,0,l1,8784280,bO)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{b=f
goto b
}
bS=Fn18889(m,0,l1,8916653,aI)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{b=f
goto b
}
if n==682{goto ao
}
bZ=Fn17786(m,e,d+28,d+24,d+20)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{b=f
goto b
}
b1= *_i32(a,uint32(d)+28)
b2=Fn18888(m,0,l1,9418157,b1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{b=f
goto b
}
b4= *_i32(a,uint32(d)+24)
b5=Fn18888(m,0,l1,9404081,b4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5==0{b=f
goto b
}
b7= *_i32(a,uint32(d)+20)
b8=Fn18888(m,0,l1,9399032,b7)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8==0{b=f
goto b
}
w:ca=Fn17717(m,e,0,l1,c,d+12)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{b=f
goto b
}
cc=Fn21811(m,l0,0,l1,1,d+16)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc==0{b=f
goto b
}
ce=Fn21812(m,l0,0,l1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
b=base.B2i32(ce!=0)
goto b
ac:i=G
goto ad
ae:Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9121902,741,8569520)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
H=0
Fn17930(m,57,220,H,H)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
b=H
goto b
ai:n=682
goto al
aj:aH=0
goto ak
am:aI=8573719
goto an
ao:bU=Fn17785(m,e,d+28)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==0{b=f
goto b
}
bW= *_i32(a,uint32(d)+28)
bX=Fn18888(m,0,l1,8688891,bW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto w
}
b=f
goto b
D:aJ= *_i32(a,uint32(c)+36)
if aJ!=0{goto ap
}
ck= *_i32(a,uint32(c)+24)
aK=ck-1
*_i32(a,uint32(c)+24)=aK
I= *_i32(a,uint32(c)+32)
cl= *_i32(a,uint32(c)+20)
o= *_i32(a,uint32(cl+aK<<2))
if uint32(I)<=uint32(o){goto x
}
aL= *_i32(a,uint32(c)+12)
p=I-o
*_i32(a,uint32(c)+12)=aL-p
J=1
K=(aL-J)&15
if p&J==0{L=p
N=K
goto y
}
aM=1
aN=p-aM
if K!=0{L=aN
N=K-aM
goto y
}
cm= *_i32(a,uint32(c)+4)
cn= *_i32(a,uint32(cm)+320)
*_i32(a,uint32(c)+4)=cn
L=aN
N=15
y:if I==o+J{goto x
}
O=N
aO=L
aq:if O==0{goto ar
}
P=O-1
as:if P!=0{goto at
}
cq= *_i32(a,uint32(c)+4)
cr= *_i32(a,uint32(cq)+320)
*_i32(a,uint32(c)+4)=cr
aP=15
au:aQ=aO-2
if aQ!=0{O=aP
aO=aQ
goto aq
}
x: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=o
goto h
ap: *_i32(a,uint32(c)+36)=aJ-1
goto h
ar:co= *_i32(a,uint32(c)+4)
cp= *_i32(a,uint32(co)+320)
*_i32(a,uint32(c)+4)=cp
P=15
goto as
at:aP=P-1
goto au
}
func Fn22943(m*base.Module,l0 int32)int32{a:=m.M
var R,ar,as,at,g,b,au,av,I,J,r,K,S,B,T,k int32
var C,s,aw,L,U,ax,h,l,N,V,W,ay,X,Y,Z,aa int32
var ab,ac,O,ad,az,aA,aB,ae,aC,aD,af,aE,t,ag,P,D int32
var aF,aG,aH,u,aI,aJ,aK,n,aL,v,w,aM,aN,c,aO,aP int32
var i,aQ,o,ah,Q,E,aR,aS,aT,e,f,ai,F,aj,aU,aV int32
var aW,p,aX,x,G,aY,aZ,d,a0,a1,q,a2,j,ak,a3,H int32
var a4,a5,a6,al,am,y,a7,a8 int32
var a9,ba,bb,bc,an,bd,z,be,ao,bf,bg,ap,bh,A,bi,aq int64
var bj int64
R=0
ar=m.G0
as=m.G4
if ar-as<65536{goto g
}
at=m.G0
g=at-16
m.G0=g
b= *_i32(a,uint32(l0)+20)
au=int32(*_u8(a,uint32(b)+21))
av=au|4
*_u8(a,uint32(b)+21)=uint8(av)
I= *_i32(a,uint32(l0)+24)
a9=int64(*_u32(a,uint32(b)+156))
ba= *_i64(a,uint32(b)+168)
bb=base.I64_div_s(a9,ba)
J=base.I32_wrap_i64(bb)
r=(I-1)&(0-J)
K= *_i32(a,uint32(b)+28)
if uint32(K)<uint32(I){goto h
}
if uint32(K)<uint32(J+r){goto i
}
S=J
j:B=S
k:if B<=0{goto l
}
T=r+1
k=R
C=R
m:s=T+C
aw= *_i32(a,uint32(l0)+24)
if s==aw{goto b
}
L= *_i32(a,uint32(b)+60)
if L==0{goto b
}
U=r+C
ax= *_i32(a,uint32(L))
if uint32(ax)<=uint32(U){goto b
}
h=U
l=L
n:N= *_i32(a,uint32(l)+8)
if N!=0{goto o
}
ay= *_i32(a,uint32(l))
if 4001<=uint32(ay){goto p
}
az=int32(*_u8(a,uint32(l+int32(uint32(h)>>3))+12))
if int32(uint32(az)>>(uint(h&7)%32))&1!=0{goto f
}
b:aA= *_i32(a,uint32(b)+164)
if s==aA{e=0
f=k
goto c
}
aB= *_i32(a,uint32(b)+220)
ae=m.T0[aB].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,s,g+12,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if ae!=0{y=ae
goto d
}
aD= *_i32(a,uint32(g)+12)
af=Fn22944(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
t= *_i32(a,uint32(g)+12)
ag=int32(*_u16(a,uint32(t)+28))
if ag&8!=0{goto q
}
P=k
r:if ag&32!=0{goto s
}
Fn22906(m,t)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e=af
f=P
c:ai=C+1
if base.B2i32(e==0)&base.B2i32(ai<B)!=0{k=f
C=ai
goto m
}
if e!=0{y=e
goto d
}
if f==0{y=e
goto d
}
F=T
aj=B
t:aU= *_i32(a,uint32(b)+228)
aV= *_i32(a,uint32(aU)+52)
aW= *(*int32)(unsafe.Add(a,_consts[129]))
p=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,aV,F,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if p==0{goto e
}
x= *_i32(a,uint32(b)+228)
G= *_i32(a,uint32(p)+4)
aY= *_i32(a,uint32(G))
if aY!=0{goto u
}
aZ= *_i32(a,uint32(p)+4)
d=aZ
v:A=0
*_i64(a,uint32(d)+40)=A
*_i64(a,uint32(d)+32)=A
*_i64(a,uint32(d)+24)=A
*_i64(a,uint32(d)+16)=A
a0= *_i32(a,uint32(p))
*_i64(a,uint32(d)+48)=A
*_i32(a,uint32(d))=p
*_i32(a,uint32(d)+12)=x
*_i32(a,uint32(d)+8)=d+48
a1=1
*_u16(a,uint32(d)+28)=uint16(a1)
*_i32(a,uint32(d)+24)=F
*_i32(a,uint32(d)+4)=a0
q= *_i32(a,uint32(p)+4)
a2= *_i32(a,uint32(q))
if a2==0{d=q
goto v
}
bi= *_i64(a,uint32(x)+16)
aq=1
*_i64(a,uint32(x)+16)=bi+aq
bj= *_i64(a,uint32(q)+32)
*_i64(a,uint32(q)+32)=bj+aq
if q==0{goto e
}
j=q
w:ak=int32(*_u16(a,uint32(j)+28))
a3=ak|8
*_u16(a,uint32(j)+28)=uint16(a3)
if ak&32!=0{goto x
}
Fn22906(m,j)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
e:al=1
am=aj-al
if am!=0{F=F+al
aj=am
goto t
}
y=e
d:a7=int32(*_u8(a,uint32(b)+21))
a8=a7&251
*_u8(a,uint32(b)+21)=uint8(a8)
m.G0=g+16
return y
g:base.Wasm_trap_unreachable()
for{}
h:B=I-r
goto k
i:S=K-r
goto j
l:y=0
goto d
f:u=0
aI= *_i32(a,uint32(b)+228)
aJ= *_i32(a,uint32(aI)+52)
aK= *(*int32)(unsafe.Add(a,_consts[129]))
n=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,aJ,s,u)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if n==0{e=u
f=k
goto c
}
v= *_i32(a,uint32(b)+228)
w= *_i32(a,uint32(n)+4)
aM= *_i32(a,uint32(w))
if aM!=0{goto y
}
aN= *_i32(a,uint32(n)+4)
c=aN
z:z=0
*_i64(a,uint32(c)+40)=z
*_i64(a,uint32(c)+32)=z
*_i64(a,uint32(c)+24)=z
*_i64(a,uint32(c)+16)=z
aO= *_i32(a,uint32(n))
*_i64(a,uint32(c)+48)=z
*_i32(a,uint32(c))=n
*_i32(a,uint32(c)+12)=v
*_i32(a,uint32(c)+8)=c+48
aP=1
*_u16(a,uint32(c)+28)=uint16(aP)
*_i32(a,uint32(c)+24)=s
*_i32(a,uint32(c)+4)=aO
i= *_i32(a,uint32(n)+4)
aQ= *_i32(a,uint32(i))
if aQ==0{c=i
goto z
}
be= *_i64(a,uint32(v)+16)
ao=1
*_i64(a,uint32(v)+16)=be+ao
bf= *_i64(a,uint32(i)+32)
*_i64(a,uint32(i)+32)=bf+ao
*_i32(a,uint32(g)+12)=i
if i==0{e=u
f=k
goto c
}
o=i
A:ah=int32(*_u16(a,uint32(o)+28))
if ah&8!=0{goto B
}
Q=k
C:if ah&32!=0{goto D
}
Fn22906(m,o)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e=u
f=Q
goto c
o:V=base.I32_div_u_s(h,N)
W= *_i32(a,uint32(l+V<<2)+12)
if W!=0{h=h-V*N
l=W
goto n
}
goto b
p:X=l+12
Y=base.I32_rem_u_s(h,int32(125))
Z= *_i32(a,uint32(X+Y<<2))
if Z==0{goto b
}
aa=Y
ab=Z
E:if h+1==ab{goto f
}
ac=aa+1
if ac!=125{goto F
}
O=0
G:ad= *_i32(a,uint32(X+O<<2))
if ad!=0{aa=O
ab=ad
goto E
}
goto b
F:O=ac
goto G
a:return 0
q:P=1
goto r
s:D= *_i32(a,uint32(t)+20)
aF= *_i32(a,uint32(D)+144)
*_i32(a,uint32(D)+144)=t
*_i32(a,uint32(t)+16)=aF
aG= *_i32(a,uint32(D)+128)
*_i32(a,uint32(D)+128)=aG-1
e=af
f=P
goto c
y:bc= *_i64(a,uint32(v)+16)
an=1
*_i64(a,uint32(v)+16)=bc+an
bd= *_i64(a,uint32(w)+32)
*_i64(a,uint32(w)+32)=bd+an
*_i32(a,uint32(g)+12)=w
o=w
goto A
B:Q=1
goto C
D:E= *_i32(a,uint32(o)+20)
aR= *_i32(a,uint32(E)+144)
*_i32(a,uint32(E)+144)=o
*_i32(a,uint32(o)+16)=aR
aS= *_i32(a,uint32(E)+128)
*_i32(a,uint32(E)+128)=aS-1
e=u
f=Q
goto c
u:bg= *_i64(a,uint32(x)+16)
ap=1
*_i64(a,uint32(x)+16)=bg+ap
bh= *_i64(a,uint32(G)+32)
*_i64(a,uint32(G)+32)=bh+ap
j=G
goto w
x:H= *_i32(a,uint32(j)+20)
a4= *_i32(a,uint32(H)+144)
*_i32(a,uint32(H)+144)=j
*_i32(a,uint32(j)+16)=a4
a5= *_i32(a,uint32(H)+128)
*_i32(a,uint32(H)+128)=a5-1
goto e
}
func Fn23085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,ab,ac,ad,b,D,E,ae,af,ag,ah,ai,aj,ak,d,F int32
var f,G,n,al,am,o,an,ao,p,H,q,ap,aq,r,s,ar int32
var I,J,t,u,as,g,at,v,h,au,w,K,av,aw,L,ax int32
var i,N,O,x,ay,y,j,az,z,k,aA,A,P,aB,aC,Q int32
var R,B,S,aD,aE,aF,T,aG,C,U,V,aH,W,X,c,aI int32
var Y,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,Z,aV,aW int32
var aa,aX,l int32
_,_,_=aj,aP,aR
e=0
ab=m.G0
ac=m.G4
if ab-ac<65536{goto j
}
ad=m.G0
b=ad-32
m.G0=b
if l0==0{l=e
goto b
}
D=int32(*_u8(a,uint32(l0)+97))
switch D-109{case 0,9:goto e
case 1,2,3,4,5,6,7,8:goto k
default:}
if D==186{goto e
}
k: *_i32(a,uint32(b)+16)=9018971
E=21
Fn22847(m,E,8657264,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=188644
*_i32(a,uint32(b))=8900726
Fn22847(m,21,9158234,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
l=E
b:m.G0=b+32
return l
j:base.Wasm_trap_unreachable()
for{}
e:ag=int32(*_u8(a,uint32(l0)+94))
if ag&8!=0{goto l
}
m:d= *_i32(a,uint32(l0)+20)
if 0<d{goto n
}
o:O= *_i32(a,uint32(l0)+396)
if O!=0{goto p
}
q:R= *_i32(a,uint32(l0)+412)
if R!=0{goto r
}
s:Fn23086(m,l0,68)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if l1!=0{goto f
}
aF= *_i32(a,uint32(l0)+4)
if aF!=0{goto g
}
T= *_i32(a,uint32(l0)+20)
if T<=0{goto f
}
aG= *_i32(a,uint32(l0)+16)
C=aG+4
U=T
t:V= *_i32(a,uint32(C))
if V!=0{goto u
}
v:W=U-1
if W!=0{C=C+16
U=W
goto t
}
f:X= *_i32(a,uint32(l0)+532)
if X!=0{goto w
}
x:aV=167
*_u8(a,uint32(l0)+97)=uint8(aV)
Fn22925(m,l0)
a=m.M
aW=m.ExcPending
if aW==0{l=e
goto b
}
a:return 0
l:ah= *_i32(a,uint32(l0)+220)
ai= *_i32(a,uint32(l0)+216)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32)int32)(m,8,ah,l0,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto m
n:F= *_i32(a,uint32(l0)+16)
if d!=1{goto y
}
H=e
z:q= *_i32(a,uint32(F+H<<4)+4)
if q==0{goto h
}
ap= *_i32(a,uint32(q)+4)
aq= *_i32(a,uint32(q))
*_i32(a,uint32(ap)+4)=aq
h:r=d
s=0
A:ar= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(ar+s<<4)+12)
if I==0{i=r
goto i
}
J= *_i32(a,uint32(I)+16)
if J==0{i=r
goto i
}
t=J
B:u= *_i32(a,uint32(t)+8)
as=int32(*_u8(a,uint32(u)+43))
if as!=1{goto c
}
g= *_i32(a,uint32(u)+52)
if g==0{goto c
}
at= *_i32(a,uint32(g))
if l0==at{goto C
}
v=g
D:h= *_i32(a,uint32(v)+24)
if h==0{goto c
}
au= *_i32(a,uint32(h))
if au!=l0{v=h
goto D
}
w=h
K=v+24
E:av= *_i32(a,uint32(w)+24)
*_i32(a,uint32(K))=av
Fn22950(m,w)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:L= *_i32(a,uint32(t))
if L!=0{t=L
goto B
}
ax= *_i32(a,uint32(l0)+20)
i=ax
i:N=s+1
if N<i{r=i
s=N
goto A
}
goto o
y:f=F+20
G=e
F:n= *_i32(a,uint32(f-16))
if n!=0{goto G
}
H:o= *_i32(a,uint32(f))
if o!=0{goto I
}
J:p=G+2
if d&2147483646!=p{f=f+32
G=p
goto F
}
if d&1==0{goto h
}
H=p
goto z
G:al= *_i32(a,uint32(n)+4)
am= *_i32(a,uint32(n))
*_i32(a,uint32(al)+4)=am
goto H
I:an= *_i32(a,uint32(o)+4)
ao= *_i32(a,uint32(o))
*_i32(a,uint32(an)+4)=ao
goto J
C:w=g
K=u+52
goto E
p:x=O
K:ay= *_i32(a,uint32(x)+8)
y= *_i32(a,uint32(ay)+20)
if y==0{goto d
}
j= *_i32(a,uint32(y)+52)
if j==0{goto d
}
az= *_i32(a,uint32(j))
if l0==az{goto L
}
z=j
M:k= *_i32(a,uint32(z)+24)
if k==0{goto d
}
aA= *_i32(a,uint32(k))
if aA!=l0{z=k
goto M
}
A=k
P=z+24
N:aB= *_i32(a,uint32(A)+24)
*_i32(a,uint32(P))=aB
Fn22950(m,A)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d:Q= *_i32(a,uint32(x))
if Q!=0{x=Q
goto K
}
goto q
L:A=j
P=y+52
goto N
r: *_i32(a,uint32(l0)+412)=0
B=R
O:S= *_i32(a,uint32(B)+24)
Fn22950(m,B)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if S!=0{B=S
goto O
}
goto s
g:aa=5
Fn22926(m,l0,aa,8559427,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
l=aa
goto b
u:aH= *_i32(a,uint32(V)+16)
if aH!=0{goto g
}
goto v
w:c=X
P:aI= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+532)=aI
Y= *_i32(a,uint32(c)+8)
if Y!=0{goto Q
}
R:aL= *(*int32)(unsafe.Add(a,_consts[130]))
if aL!=0{goto S
}
T:aT= *(*int32)(unsafe.Add(a,_consts[131]))
m.T0[aT].(func(*base.Module,int32))(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Z= *_i32(a,uint32(l0)+532)
if Z!=0{c=Z
goto P
}
goto x
Q:aJ= *_i32(a,uint32(c)+4)
m.T0[Y].(func(*base.Module,int32))(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto R
S:aM= *(*int32)(unsafe.Add(a,_consts[132]))
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=28166848
aQ= *(*int32)(unsafe.Add(a,_consts[133]))
*(*int32)(unsafe.Add(a,_consts[133]))=aQ-aN
aR=28166884
aS= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=aS-1
goto T
}
func Fn23307(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,Y,b,Z,j,aa,k,x,r,y,ab,e,f,ac,ad,ae int32
var af,ag,ah,z,ai,aj,ak,al,am,an,l,ao,g,ap,aq,h int32
var d,ar,as,n,A,B,at,au,av,aw,i,ax,ay,C,az,s int32
var D,E,aA,F,G,H,aB,aC,aD,I,J,o,t,aE,u,K int32
var aF,L,N,O,P,aG,Q,p,aH,R,aI,S,aJ,aK,T,aL int32
var v,aM,U,aN,aO,aP,aQ,aR,V,W,aS,w,X,aT,c int32
q=l1
Y=m.G0
b=Y-32
m.G0=b
Z=int32(*_u8(a,uint32(l0)+12))
if Z==0{goto i
}
j:if l4==0{goto k
}
if l3==0{k=l4
goto e
}
base.MemoryCopy(m,l4,l2,l3)
k=l4
e:x=8
*_i32(a,uint32(k))=int32(uint32((l5^base.I32_rotr(l5,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(l5,x)
r=int32(*_u8(a,uint32(l0)+12))
y=1
ab=r+y
*_u8(a,uint32(l0)+12)=uint8(ab)
*_i32(a,uint32(l0+r<<2)+36)=k
*_u16(a,uint32(l0+r<<(uint(y)%32))+28)=uint16(q)
f:c=0
a:m.G0=b+32
return c
c: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=w
*_i32(a,uint32(b)+16)=8713303
X=11
Fn22847(m,X,9158234,b+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
c=X
goto a
l: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=75094
*_i32(a,uint32(b))=8713303
W=11
Fn22847(m,W,9158234,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
c=W
goto a
m:e= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(e)+20)
ac=int32(*_u8(a,uint32(e)+28))
if ac&4==0{goto g
}
ad= *_i32(a,uint32(f)+28)
ae= *_i32(a,uint32(e)+24)
if uint32(ad)<uint32(ae){goto g
}
af= *_i32(a,uint32(f)+104)
if af==0{goto n
}
ag=Fn22942(m,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
l=ag
h:if l!=0{c=l
goto a
}
n:ao=int32(*_u8(a,uint32(l0)+9))
g= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+28)=0
ap=int32(*_u16(a,uint32(l0)+18))
aq=int32(*_u16(a,uint32(l0)+24))
h=ap+aq<<1
d=ao+g
ar=int32(*_u8(a,uint32(d)+5))
as=int32(*_u8(a,uint32(d)+6))
n=ar<<8|as
if uint32(n)<uint32(h){goto o
}
av= *_i32(a,uint32(l0)+52)
aw= *_i32(a,uint32(av)+40)
if aw<n{w=75077
goto c
}
i=n
p:ax=int32(*_u8(a,uint32(d)+2))
if ax==0{goto q
}
if uint32(i)<uint32(h+2){goto d
}
r:C=Fn23304(m,l0,l3,b+28)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if C!=0{goto s
}
D= *_i32(a,uint32(b)+28)
if D!=0{c=D
goto a
}
d:if i<h+j{goto t
}
J=i
u:o=J-l3
t=8
aE=o<<(uint(t)%32)|int32(uint32(o&65280)>>(uint(t)%32))
*_u16(a,uint32(d)+5)=uint16(aE)
u=o
K=int32(uint32(o)>>(uint(t)%32))
v:aF= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aF-j&65535
L=u+g
N=l3-4
if N!=0{goto w
}
x:P=8
*_i32(a,uint32(L))=int32(uint32((l5^base.I32_rotr(l5,int32(16)))&-16711936)>>(uint(P)%32))^base.I32_rotr(l5,P)
aG= *_i32(a,uint32(l0)+64)
Q=1
p=aG+q<<(uint(Q)%32)
aH=int32(*_u16(a,uint32(l0)+24))
R=(aH-q)<<(uint(Q)%32)
if R!=0{goto y
}
z: *_u8(a,uint32(p)+1)=uint8(u)
*_u8(a,uint32(p))=uint8(K)
aI=int32(*_u16(a,uint32(l0)+24))
S=1
aJ=aI+S
*_u16(a,uint32(l0)+24)=uint16(aJ)
aK=int32(*_u8(a,uint32(l0)+9))
T=g+aK
aL=int32(*_u8(a,uint32(T)+4))
v=aL+S
*_u8(a,uint32(T)+4)=uint8(v)
if v!=v&255{goto A
}
B:aP= *_i32(a,uint32(l0)+52)
aQ=int32(*_u8(a,uint32(aP)+17))
if aQ==0{goto f
}
*_i32(a,uint32(b)+28)=0
Fn23222(m,l0,l0,l2,b+28)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
V= *_i32(a,uint32(b)+28)
if V!=0{c=V
goto a
}
goto f
i:j=l3+2
aa= *_i32(a,uint32(l0)+20)
if j<=aa{goto m
}
goto j
k:k=l2
goto e
g:z= *_i32(a,uint32(f)+44)
if z!=0{c=z
goto a
}
ai= *_i32(a,uint32(f)+156)
aj= *_i32(a,uint32(f)+168)
if uint32(aj)<uint32(ai){goto C
}
am=Fn22944(m,e)
a=m.M
an=m.ExcPending
if an==0{l=am
goto h
}
b:return 0
C:ak=Fn22943(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
l=ak
goto h
o:A=75074
if n!=0{w=A
goto c
}
B=65536
at= *_i32(a,uint32(l0)+52)
au= *_i32(a,uint32(at)+40)
if au==B{i=B
goto p
}
w=A
goto c
q:ay=int32(*_u8(a,uint32(d)+1))
if ay==0{goto d
}
if uint32(h+2)<=uint32(i){goto r
}
goto d
s:s=C-g
if s<=h{goto l
}
u=s
K=int32(uint32(s)>>8)
goto v
t:E=4
aA= *_i32(a,uint32(l0)+20)
F=aA-j
if E<=F{goto D
}
G=F
E:H=Fn23305(m,l0,G)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if H!=0{c=H
goto a
}
aC=int32(*_u8(a,uint32(d)+6))
aD=int32(*_u8(a,uint32(d)+5))
I=1
J=(aC|aD<<8-I)&65535+I
goto u
D:G=E
goto E
w:O=4
base.MemoryCopy(m,L+O,l2+O,N)
goto x
y:base.MemoryCopy(m,p+2,p,R)
goto z
A:aM=int32(*_u8(a,uint32(l0)+9))
U=g+aM
aN=int32(*_u8(a,uint32(U)+3))
aO=aN+1
*_u8(a,uint32(U)+3)=uint8(aO)
goto B
}
func Fn23536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,ak,al,p,b,am,A,an,ao,l,B,ap,q,aq,C,r int32
var s,ar,t,D,as,E,at,au,F,av,G,H,aw,ax,ay,u int32
var I,az,aA,aB,J,v,aC,g,n,k,aD,e,K,L,N,O int32
var P,Q,aE,aF,aG,aH,o,R,aI,S,aJ,aK,aL,aM,aN,aO int32
var j,aP,h,aQ,T,w,aR,U,V,aS,aT,aU,f,aV,aW,x int32
var aX,y,W,X,aY,Y,Z,aZ,a0,aa,a1,ab,a2,z,ac,a3 int32
var i,a4,a5,a6,a7,ad,a8,ae,af,a9,ag,ba,ah,bb,bc,bd int32
var be,bf,bg,bh,ai,bi,bj,bk,aj,d int32
_,_=aM,bc
c=0
ak=m.G0
al=m.G4
if ak-al<65536{goto j
}
p=m.G0
b=p+ -64
m.G0=b
if l2==0{d=c
goto a
}
am= *_i32(a,uint32(l1)+4)
if am&33562624!=0{d=c
goto a
}
A=l3+l4*48+8
an=int32(*_u8(a,uint32(A)+12))
if an&80!=0{d=c
goto a
}
ao= *_i32(a,uint32(l1)+44)
if ao!=0{goto k
}
H= *_i32(a,uint32(l1)+60)
if H==0{goto e
}
aw= *_i32(a,uint32(H)+8)
if aw==0{d=c
goto a
}
e:ax= *_i32(a,uint32(l1)+52)
if ax!=0{d=c
goto a
}
ay=int32(*_u8(a,uint32(l2)))
if ay==44{goto l
}
g=l2
n=c
m:k=0
aD=m.G0
e=aD-32
m.G0=e
K=l3+l4*48
L=int32(*_u8(a,uint32(K+20)))
if L&64!=0{j=k
goto c
}
N=8
O=K+N
P= *_i32(a,uint32(g)+4)
Q=P&1
if L&N!=0{goto n
}
if Q!=0{j=k
goto c
}
o:if P&3==0{goto d
}
aG=int32(*_u8(a,uint32(l3)+20))
if aG&64==0{goto d
}
if l4<=0{goto d
}
aH= *_i32(a,uint32(g)+36)
o=l3+20
R=l4
p:aI= *_i32(a,uint32(o+4))
if aI!=aH{goto q
}
aJ=int32(*_u8(a,uint32(o)))
if aJ&64!=0{j=k
goto c
}
d:aK= *_i32(a,uint32(O)+16)
*_i32(a,uint32(e)+28)=aK
*_i32(a,uint32(e)+12)=15672
*_i32(a,uint32(e)+8)=15581
*_i32(a,uint32(e)+4)=0
aL=3
*_u16(a,uint32(e)+24)=uint16(aL)
aM=Fn23462(m,e+4,g)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
aO=int32(*_u16(a,uint32(e)+24))
j=aO
c:m.G0=e+32
if j==0{d=n
goto a
}
aP= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aP|16777216
h=l1
r:aQ= *_i32(a,uint32(l0))
T=0
w=Fn23499(m,aQ,g,T,T)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
U= -1
V=1
aS=m.G0
aT=m.G4
if aS-aT<65536{goto s
}
aU=m.G0
m.G0=aU-32
if w!=0{goto t
}
u:a1=m.G0
m.G0=a1+32
*_i32(a,uint32(b)+8)=l0
*_i64(a,uint32(b)+20)=0
ab= *_i32(a,uint32(A)+16)
*_i32(a,uint32(b)+16)=ab
*_i32(a,uint32(b)+12)=ab
a2= *_i32(a,uint32(h)+20)
*_i32(a,uint32(b)+28)=a2
z=h
v:ac= *_i32(a,uint32(z)+44)
if ac!=0{z=ac
goto v
}
a3= *_i32(a,uint32(z)+20)
*_i32(a,uint32(b)+32)=a3
i=Fn23703(m,p+-56,w)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(l0)+40)
if a5!=0{goto f
}
a6=int32(*_u8(a,uint32(i)))
if a6!=50{goto f
}
a7=int32(*_u8(a,uint32(i)+5))
if a7&16==0{goto f
}
ad= *_i32(a,uint32(i)+20)
a8= *_i32(a,uint32(ad)+4)
ae=32
*_i32(a,uint32(ad)+4)=a8|ae
af= *_i32(a,uint32(g)+20)
a9= *_i32(a,uint32(af)+4)
*_i32(a,uint32(af)+4)=a9|ae
f:ag= *_i32(a,uint32(h)+60)
if ag==0{goto g
}
ba= *_i32(a,uint32(ag)+8)
*_i32(a,uint32(b)+60)=ba
ah=0
*_i32(a,uint32(b)+44)=ah
*_i32(a,uint32(b)+40)=15655
bb=1
*_u16(a,uint32(b)+56)=uint16(bb)
*_i32(a,uint32(b)+36)=l0
if i==ah{goto g
}
bc=Fn23462(m,p+-28,i)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
be=int32(*_u16(a,uint32(b)+56))
if be!=0{goto g
}
bf= *_i32(a,uint32(l0))
Fn22853(m,bf,i)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
d=n
a:m.G0=b- -64
return d
j:base.Wasm_trap_unreachable()
for{}
k:l=l1
B=c
w:ap=int32(*_u8(a,uint32(l)))
switch ap-136{case 0,3:q=B
goto x
default:}
q=1
x:aq= *_i32(a,uint32(l)+60)
if aq!=0{d=c
goto a
}
C= *_i32(a,uint32(l)+44)
if C!=0{l=C
B=q
goto w
}
if q==0{goto e
}
r=l1
y:s= *_i32(a,uint32(r)+20)
ar= *_i32(a,uint32(s))
if 0<ar{goto z
}
A:G= *_i32(a,uint32(r)+44)
if G!=0{r=G
goto y
}
goto e
z:t=s+8
D=0
B:as= *_i32(a,uint32(t))
E=Fn23081(m,l0,as)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if E==0{goto C
}
au= *_i32(a,uint32(E)+12)
if au!=15583{d=c
goto a
}
C:F=D+1
av= *_i32(a,uint32(s))
if F<av{t=t+16
D=F
goto B
}
goto A
b:return 0
l:u=l2
I=c
D:az= *_i32(a,uint32(u)+16)
aA=Fn23536(m,l0,l1,az,l3,l4)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
J=aA+I
v= *_i32(a,uint32(u)+12)
aC=int32(*_u8(a,uint32(v)))
if aC==44{u=v
I=J
goto D
}
g=v
n=J
goto m
n:if Q==0{j=k
goto c
}
aE= *_i32(a,uint32(g)+36)
aF= *_i32(a,uint32(O)+16)
if aE==aF{goto o
}
j=k
goto c
q:S=R-1
if S!=0{o=o+48
R=S
goto p
}
goto d
i:d=n+1
goto a
s:base.Wasm_trap_unreachable()
for{}
t:f=w
E:aV= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=aV& -4
aW=int32(*_u8(a,uint32(f)))
switch aW-168{case 0:default:case 4:goto F
}
h:a0= *_i32(a,uint32(f)+12)
Fn23533(m,a0,U,V)
a=m.M
aa= *_i32(a,uint32(f)+16)
if aa!=0{f=aa
goto E
}
goto u
F:x= *_i32(a,uint32(f)+20)
if x==0{goto h
}
aX= *_i32(a,uint32(x))
if aX<=0{goto h
}
y=8
W=x
X=0
G:aY= *_i32(a,uint32(y+W))
Fn23533(m,aY,U,V)
a=m.M
Y=X+1
Z= *_i32(a,uint32(f)+20)
aZ= *_i32(a,uint32(Z))
if Y<aZ{y=y+16
W=Z
X=Y
goto G
}
goto h
g:bh= *_i32(a,uint32(h)+4)
ai=h+bh&8
bi= *_i32(a,uint32(ai)+28)
bj=Fn23456(m,l0,bi,i)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
*_i32(a,uint32(ai)+28)=bj
aj= *_i32(a,uint32(h)+44)
if aj!=0{h=aj
goto r
}
goto i
goto i
}
func Fn24002(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,ap,aq,ar,E,g,F,G,p,H,q,I,r,J,b,K int32
var L,h,s,as,at,au,N,av,aw,O,ax,ay,az,aA,P,aB int32
var Q,aC,R,aD,aE,aF,t,S,T,aG,aH,u,U,i,aI,V int32
var v,W,w,X,Y,aJ,aK,Z,aa,aL,x,ab,y,ac,ad,aM int32
var aN,aO,aP,z,ae,aQ,af,aR,aS,aT,aU,aV,aW,A,ag,aX int32
var ah,aY,aZ,a0,a1,ai,a2,a3,a4,a5,B,C,aj,a6,a7,a8 int32
var ak,a9,ba,al,am,an,D,c,j,bb,bc,bd,be,d,ao,k int32
var bf,bg,bh,bi,l,e,bj int32
var bk,bl,n,o,bm int64
_=av
f=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto j
}
ar=m.G0
m.G0=ar-32
*_i64(a,uint32(l1)+4)=0
E= *_i32(a,uint32(l1))
switch E-4{case 0,5:goto k
default:}
aI= *_i32(a,uint32(l1)+16)
if aI!=0{goto l
}
*_i32(a,uint32(l1)+4)=1
e=0
b:bj=m.G0
m.G0=bj+32
return e
j:base.Wasm_trap_unreachable()
for{}
c:e=l
goto b
g:if ai!=0{l=0
goto c
}
a2= *_i32(a,uint32(l1))
switch a2-1{case 0:goto m
case 1:goto n
default:case 3:goto o
case 8:goto p
}
bh=Fn24082(m,l0,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
l=bh
goto c
k:g= *_i32(a,uint32(l1)+32)
F= *_i32(a,uint32(g)+8)
if 0<F{goto q
}
r:i=0
h: *_i32(a,uint32(l1)+4)=i
ai=i
goto g
q:G=F
p=f
s:H=1
q= *_i32(a,uint32(g+12+p<<2))
I= *_i32(a,uint32(q)+16)
if I==0{i=H
goto h
}
if 0<I{goto t
}
u=G
u:U=p+1
if U<u{G=u
p=U
goto s
}
goto r
t:r=0
v:J=q+20+r*24
b=J
K=0
w:L=b+16
h= *_i32(a,uint32(b)+16)
if h!=0{goto x
}
y:ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(b)+4)
az= *_i32(a,uint32(b)+8)
aA=int32(*_u8(a,uint32(J)))
P=0
aB= *_i32(a,uint32(l0)+12)
if aB!=0{goto z
}
Q=P
A:aC= *_i32(a,uint32(g)+4)
R=Fn24099(m,ax,ay,az,base.B2i32(aA!=P)|Q,aC,L)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if R!=0{l=R
goto c
}
aE= *_i32(a,uint32(b)+16)
aF=int32(*_u8(a,uint32(aE)+16))
if aF!=0{goto B
}
t=1
C:S= *_i32(a,uint32(b)+20)
if S!=0{b=S
K=t
goto w
}
if t==0{i=H
goto h
}
T=r+1
aG= *_i32(a,uint32(q)+16)
if T<aG{r=T
goto v
}
aH= *_i32(a,uint32(g)+8)
u=aH
goto u
x:s= *_i32(a,uint32(h)+28)
as= *_i32(a,uint32(h)+24)
Fn24060(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn24061(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
N= *_i32(a,uint32(s)+52)
if N!=0{goto D
}
E:O=0
*_i32(a,uint32(L))=O
*_i32(a,uint32(s)+44)=O
goto y
a:return 0
D: *_i32(a,uint32(s)+52)=0
av=Fn23062(m,N)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto E
z:Q=2
goto A
B:t=K
goto C
i:ad= *_i32(a,uint32(l1)+40)
bk= *_i64(a,uint32(ad)+24)
*_i64(a,uint32(l1)+24)=bk
switch ab-1{case 0:goto F
case 1:goto G
default:}
a0= *_i32(a,uint32(ad)+4)
*_i32(a,uint32(l1)+4)=a0
d:if x!=0{l=x
goto c
}
a1= *_i32(a,uint32(l1)+4)
ai=a1
goto g
H:v=l1+40
W=f
w=1
I:X= *_i32(a,uint32(v))
Y=Fn24002(m,l0,X)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(X)+4)
Z=aK+W
aa= *_i32(a,uint32(l1)+36)
if aa<=w{goto J
}
if Y==0{v=v+4
W=Z
w=w+1
goto I
}
J:aL= *_i32(a,uint32(l1))
x=Y
ab=aL
y=Z
ac=aa
goto i
l:V= *_i32(a,uint32(l1)+36)
if 0<V{goto H
}
x=f
ab=E
y=f
ac=V
goto i
F:if y!=ac{goto d
}
aT=m.G0
aU=m.G4
if aT-aU<65536{goto K
}
aV=m.G0
m.G0=aV-32
*_i64(a,uint32(l1)+4)=1
aW= *_i32(a,uint32(l1)+36)
if 0<aW{goto L
}
M:aZ=m.G0
m.G0=aZ+32
goto d
G:if y<=0{goto d
}
aM=m.G0
aN=m.G4
if aM-aN<65536{goto N
}
aO=m.G0
m.G0=aO-32
*_i64(a,uint32(l1)+4)=1
aP= *_i32(a,uint32(l1)+36)
if 0<aP{goto O
}
P:aS=m.G0
m.G0=aS+32
goto d
N:base.Wasm_trap_unreachable()
for{}
O:z=l1+40
ae=0
Q:aQ= *_i32(a,uint32(z))
Fn24097(m,aQ)
a=m.M
af=ae+1
aR= *_i32(a,uint32(l1)+36)
if af<aR{z=z+4
ae=af
goto Q
}
goto P
K:base.Wasm_trap_unreachable()
for{}
L:A=l1+40
ag=0
R:aX= *_i32(a,uint32(A))
Fn24097(m,aX)
a=m.M
ah=ag+1
aY= *_i32(a,uint32(l1)+36)
if ah<aY{A=A+4
ag=ah
goto R
}
goto M
m:al= *_i32(a,uint32(l1)+40)
am= *_i32(a,uint32(l1)+36)
if 2<=am{goto S
}
k=al
T:bf= *_i32(a,uint32(k)+4)
*_i32(a,uint32(l1)+4)=bf
bm= *_i64(a,uint32(k)+24)
*_i64(a,uint32(l1)+24)=bm
bg= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l1)+8)=bg
e=0
goto b
n:a9=Fn24081(m,l0,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
e=a9
goto b
o:a5= *_i32(a,uint32(l1)+32)
B= *_i32(a,uint32(a5)+12)
C= *_i32(a,uint32(B)+36)
aj= *_i32(a,uint32(C)+12)
*_i32(a,uint32(B)+8)=aj
a6= *_i32(a,uint32(l0)+4)
a7= *_i32(a,uint32(a6)+68)
if a7==0{goto U
}
V:ak=0
*_i32(a,uint32(l1)+8)=base.B2i32(aj==ak)
bl= *_i64(a,uint32(C))
*_i64(a,uint32(l1)+24)=bl
e=ak
goto b
p:a3=Fn24080(m,l0,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
e=a3
goto b
U:a8= *_i32(a,uint32(C)+8)
*_i32(a,uint32(B)+4)=a8
goto V
S:an=am-1
D=l1+44
c=al
W:j= *_i32(a,uint32(D))
bb= *_i32(a,uint32(j)+4)
if bb!=0{d=c
goto e
}
bc= *_i32(a,uint32(c)+4)
if bc!=0{goto f
}
n= *_i64(a,uint32(j)+24)
o= *_i64(a,uint32(c)+24)
bd= *_i32(a,uint32(l0)+12)
if bd==0{goto X
}
if n<o{d=c
goto e
}
if o<n{goto f
}
Y:be= *_i32(a,uint32(j)+8)
if be!=0{d=c
goto e
}
f:d=j
e:ao=an-1
if ao!=0{an=ao
D=D+4
c=d
goto W
}
k=d
goto T
X:if o<n{d=c
goto e
}
if o<=n{goto Y
}
goto f
goto f
}
func Fn24847(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,e,l,b,V,f,W,s,t,u,X,Y,v,n,w,Z int32
var x,o,h,aa,ab,y,ac,z,i,j,ad,ae,A,k,af,ag int32
var ah,ai,B,C,aj,ak,al,am,an,D,ao,ap,aq,ar,E,as int32
var F,at,G,H,au,I,av,aw,ax,ay,az,d,aA,J,K,aB int32
var aC,aD,L,aE,aF,N,aG,aH,aI,O,aJ,aK,aL,aM,aN,aO int32
var aP,p,P,Q,aQ,aR,aS,g,aT,aU,R,aV,aW,aX,aY,aZ int32
var a0,c int32
var a1,q,S,r,T,a2 int64
U=m.G0
e=U-16
m.G0=e
l= *_i32(a,uint32(l0)+16)
b=Fn25192(m,l,8746198)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
f=Fn24524(m,l0,8398581)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
s=0
*_u8(a,uint32(e)+15)=uint8(s)
t=2
if b==s{c=t
goto a
}
if f==0{c=t
goto a
}
u=0
*_i32(a,uint32(l1))=u
X= *_i32(a,uint32(l)+196)
if X==u{goto e
}
Y= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(Y+196))
if v!=0{goto l
}
o=0
m:h=Fn24405(m,l0,1,0,e+15)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if h==27{c=h
goto a
}
if h==0{goto n
}
if o!=0{c=h
goto a
}
af= *_i32(a,uint32(b)+136)
if af!=0{c=h
goto a
}
*_i32(a,uint32(l1))= -1
ag=Fn24850(m,l0,b,l)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
c=ag
a:m.G0=e+16
return c
b:return 0
e:ai=int32(*_u8(a,uint32(b)+152))
if ai!=0{goto o
}
p:am= *_i32(a,uint32(f)+8)
if uint32(am)<=1{goto q
}
Fn25138(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
g=0
aT=int32(*_u8(a,uint32(b)+155))
if aT&32!=0{c=g
goto a
}
*_i32(a,uint32(l1))=1
aU=int32(*_u8(a,uint32(l0)+1075))
if aU&64==0{c=g
goto a
}
R= *_i32(a,uint32(l0)+2064)
if R!=0{goto r
}
aX= *(*int32)(unsafe.Add(a,_consts[135]))
if aX<=0{c=g
goto a
}
s:aY=int32(*_u8(a,uint32(b)+152))
*_i32(a,uint32(e)+4)=0
aZ= *_i32(a,uint32(aY<<2)+uint32(_consts[136]))
*_i32(a,uint32(e))=aZ
Fn24498(m,l0,9099820,e)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
c=g
goto a
l:n=v
t:w= *_i32(a,uint32(n))
Z=base.B2i32(w==27920784)
if w==27920784{goto u
}
x= *_i32(a,uint32(n)+4)
if x!=0{n=x
goto t
}
u:o=Z
goto m
n:ab=int32(*_u8(a,uint32(e)+15))
if(ab|o)&1!=0{goto e
}
y=0
ac= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(ac+4)+192)
if z==y{k=y
goto f
}
i=z
v:j=int32(*_u8(a,uint32(i)+17))
if j&1!=0{k=j
goto f
}
ad= *_i32(a,uint32(i))
ae=int32(*_u8(a,uint32(ad)+4))
if ae&1!=0{k=j
goto f
}
A= *_i32(a,uint32(i)+4)
if A!=0{i=A
goto v
}
k=j
f:if k&1!=0{goto e
}
c=0
goto a
o:B=0
C=Fn24830(m,l0,b,B,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
ak=int32(*_u8(a,uint32(b)+152))
if ak==0{goto w
}
x:if C!=0{c=C
goto a
}
al=int32(*_u8(a,uint32(b)+155))
if al&32==0{goto y
}
*_i32(a,uint32(l1))=0
goto p
w: *_i32(a,uint32(l1))=1
goto x
y:c=0
goto a
q:an=int32(*_u8(a,uint32(b)+155))
if an&32!=0{goto z
}
G= *_i32(a,uint32(l0)+2164)
if G&65536!=0{goto A
}
*_i64(a,uint32(f)+16)= -1
az=m.G0
d=az-32
m.G0=d
aA=int32(*_u8(a,uint32(l0)+2165))
if aA&2==0{goto h
}
J= *_i32(a,uint32(l0)+1916)
if J==0{goto h
}
*_i32(a,uint32(d)+12)=J
K=d+12
aB=Fn25415(m,K,d+24,9223372036854775807)
a=m.M
aC=Fn25413(m,K,45)
a=m.M
if aC!=0{goto c
}
aD=Fn25415(m,d+12,d+16,9223372036854775807)
a=m.M
if aD!=0{goto B
}
if aB!=0{goto C
}
S= *_i64(a,uint32(d)+16)
r= *_i64(a,uint32(d)+24)
if S<r{goto c
}
T=S-r
if T==9223372036854775807{goto c
}
*_i64(a,uint32(l0)+128)=T+1
*_i64(a,uint32(l0)+1920)=r
g:L=0
D:m.G0=d+32
if L!=0{goto d
}
a2= *_i64(a,uint32(l0)+128)
if 0<=a2{goto E
}
F:N= *_i32(a,uint32(l0)+2164)
if N&16384==0{goto G
}
H:aH= *_i32(a,uint32(l0)+776)
if aH!=0{goto i
}
aI= *_i32(a,uint32(f)+8)
if aI!=0{goto d
}
O=Fn24853(m,l0,b,f,1,21)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if O==0{goto d
}
c=O
goto a
z:D=Fn24405(m,l0,1,0,e+14)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if D!=0{c=D
goto a
}
ap=int32(*_u8(a,uint32(e)+14))
if ap==1{goto I
}
F=Fn24852(m,l0,b)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if F!=0{c=F
goto a
}
c=0
goto a
I:aq=int32(*_u8(a,uint32(b)+155))
ar=aq&223
*_u8(a,uint32(b)+155)=uint8(ar)
E=Fn24851(m,l0,b)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if E!=0{c=E
goto a
}
*_i32(a,uint32(l1))=1
c=0
goto a
A:H=Fn24853(m,l0,b,f,int32(uint32(G&8192)>>13),24)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if H!=0{c=H
goto a
}
I=0
av=Fn24830(m,l0,b,I,I)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax=int32(*_u8(a,uint32(b)+152))
ay=int32(*_u8(a,uint32(b)+155))
*_i32(a,uint32(l1))=base.B2i32(ax|ay&32==0)
c=av
goto a
d:P=0
Q=Fn24830(m,l0,b,P,P)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR=int32(*_u8(a,uint32(b)+152))
if aR!=0{c=Q
goto a
}
*_i32(a,uint32(l1))=1
c=Q
goto a
c:L=33
goto D
h: *_i64(a,uint32(l0)+128)= -1
goto g
B:a1= *_i64(a,uint32(d)+24)
*_i64(a,uint32(l0)+1920)=a1
goto g
C:q= *_i64(a,uint32(d)+16)
if q==0{goto c
}
*_i64(a,uint32(l0)+128)=q
*_i64(a,uint32(l0)+1920)=0-q
goto g
E:aE=int32(*_u8(a,uint32(b)+155))
aF=aE|2
*_u8(a,uint32(b)+155)=uint8(aF)
goto F
j:if p!=0{c=p
goto a
}
goto d
k:aO=Fn24853(m,l0,b,f,int32(uint32(N&8192)>>13),23)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
p=aO
goto j
i:aL= *_i32(a,uint32(b)+100)
if aL!=0{goto k
}
aM=Fn24853(m,l0,b,f,1,22)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
p=aM
goto j
J:aK= *_i32(a,uint32(l0)+776)
if aK==0{goto k
}
goto i
G:aG= *_i32(a,uint32(b)+100)
if aG!=0{goto J
}
goto H
r:aV= *_i32(a,uint32(R)+4)
if aV<=0{c=g
goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[135]))
if 0<aW{goto s
}
c=g
goto a
}
func Fn25911(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var cg,y,ch,aB,ci,aC,z,aD,cj,aE,aF,e,ck,b,aG,k int32
var h,A,aH,aI,B,aJ,C,aK,aL,D,E,aM,aN,aO,F,aP int32
var G,aQ,aR,H,I,aS,aT,aU,J,K,aV,aW,L,N,aX,aY int32
var aZ,p,a0,cl,cm,cn,co,O,q,cp,P,a1,r,a2,Q,o int32
var cq,cr,a3,a4,f,cs,c,a5,l,i,R,a6,a7,S,a8,T int32
var a9,ba,U,V,bb,bc,bd,W,be,X,bf,bg,Y,Z,bh,bi int32
var bj,aa,ab,bk,bl,ac,ad,bm,bn,bo,s,t,ae,bp,af,bq int32
var br,ag,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,ct,ah,ai,cu int32
var cv,cw,cx,u,cy,bC,v,bD,bE,cz,cA,bF,bG,g,cB,d int32
var bH,n,j,aj,bI,bJ,ak,bK,al,bL,bM,am,an,bN,bO,bP int32
var ao,bQ,ap,bR,bS,aq,ar,bT,bU,bV,as,at,bW,bX,au,av int32
var bY,bZ,b0,w,x,aw,b1,ax,b2,b3,b4,ay,b5,b6,b7,b8 int32
var b9,ca,cb,cc,cd,cC,az,aA,cD,cE,cF,cG,cH,cI,cJ,ce int32
var cK,cf,cL,cM int32
cg= *_i32(a,uint32(l0)+228)
if cg!=1229209940{goto l
}
m: *_i32(a,uint32(l0)+232)=l1
O=l2
g: *_i32(a,uint32(l0)+236)=O
q=Fn14998(m,l0+232,l3)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
P= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(l0)+236)=0
a1= *_i32(a,uint32(l0)+248)
if a1!=0{u=a1
goto h
}
r= *_i32(a,uint32(l0)+288)
a2=4
Q=r+a2
o= *_i32(a,uint32(l0)+292)
cq=int32(*_u8(a,uint32(l0)+216))
if cq&a2!=0{goto b
}
cr=int32(*_u8(a,uint32(l0)+776))
if cr!=0{goto b
}
a3= -1
a4= *_i32(a,uint32(l0)+376)
if 32767<uint32(a4){s=a3
goto d
}
f= *_i32(a,uint32(l0)+364)
if 32767<uint32(f){s=a3
goto d
}
cs=int32(*_u8(a,uint32(l0)+436))
if cs!=0{goto n
}
s=(a4+1)*f
d:t=s
o:if 16384<uint32(t){goto b
}
ae=int32(*_u8(a,uint32(Q)))
if ae&15!=8{goto b
}
bp=ae&240
if 112<uint32(bp){goto b
}
af=int32(uint32(ae)>>4)
bq=int32(128)<<(uint(af)%32)
if uint32(bq)<uint32(t){goto b
}
br=af<<12
ag=af-1
bs=br^ -2048
bt=bp+8
bu=br|2048
bv=bq
p:bw=bt-16
bx=4096
by=bs+bx
bz=bu-bx
if ag==0{goto q
}
bA=1
bB=int32(uint32(bv)>>(uint(bA)%32))
if uint32(t)<=uint32(bB){ag=ag-bA
bs=by
bt=bw
bu=bz
bv=bB
goto p
}
q: *_u8(a,uint32(r)+4)=uint8(bw)
ct=int32(*_u8(a,uint32(r)+5))
ah=ct&224
ai=31
cu=base.I32_div_u_s(ah+bz,ai)
cv=ah|(ah-cu*ai-by)^ai
*_u8(a,uint32(r)+5)=uint8(cv)
b:if o!=0{goto r
}
s: *_i32(a,uint32(l0)+248)=o
*_i32(a,uint32(l0)+244)=Q
cx= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=cx|4
if l3==0{u=o
goto h
}
if q==0{O=P
goto g
}
u=o
h:if q!=0{goto t
}
if P!=0{O=P
goto g
}
if l3!=4{goto i
}
Fn25806(m,l0,8994760)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:cJ= *_i32(a,uint32(l0)+256)
if cJ==0{goto u
}
v:cL= *_i32(a,uint32(l0)+256)
Fn25806(m,l0,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:cH= *_i32(a,uint32(l0)+256)
Fn25806(m,l0,cH)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:y= *_i32(a,uint32(l0)+288)
if y==0{goto x
}
aC= *_i32(a,uint32(y))
if aC==0{goto k
}
*_i32(a,uint32(y))=0
z=aC
y:aD= *_i32(a,uint32(z))
Fn25824(m,l0,z)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if aD!=0{z=aD
goto y
}
k:aE= -1
aF= *_i32(a,uint32(l0)+376)
if 32767<uint32(aF){p=aE
goto e
}
e= *_i32(a,uint32(l0)+364)
if 32767<uint32(e){p=aE
goto e
}
ck=int32(*_u8(a,uint32(l0)+436))
if ck!=0{goto z
}
p=(aF+1)*e
e:a0=p
A:cl=Fn25913(m,l0,1229209940,a0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl!=0{goto w
}
cn= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(l0)+248)=cn
co= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(l0)+244)=co+4
goto m
x:ch= *_i32(a,uint32(l0)+292)
aB=Fn25826(m,l0,ch+4)
a=m.M
ci=m.ExcPending
if ci==0{*_i32(a,uint32(aB))=0
*_i32(a,uint32(l0)+288)=aB
goto k
}
a:return
z:b=int32(*_u8(a,uint32(l0)+442))
aG=3
k=int32(uint32(b)>>(uint(aG)%32))
h= *_i32(a,uint32(l0)+360)
A=int32(uint32(h+7)>>(uint(aG)%32))
if A!=0{goto B
}
B=0
C:aJ=3
C=int32(uint32(h+aJ)>>(uint(aJ)%32))
if C!=0{goto D
}
D=B
E:E=int32(uint32(h+3)>>2)
if E!=0{goto F
}
F=D
G:aP=h+1
G=int32(uint32(aP)>>2)
if G!=0{goto H
}
H=F
I:I=int32(uint32(aP)>>1)
if I!=0{goto J
}
J=H
K:K=int32(uint32(h)>>1)
if K!=0{goto L
}
N=J
M:if h==0{p=N
goto e
}
aX=7
if uint32(aX)<uint32(b){goto N
}
aY=int32(uint32(h*b+aX)>>3)
O:aZ=1
a0=(aY+aZ)*int32(uint32(e)>>(uint(aZ)%32))+N
goto A
B:aH=7
if uint32(aH)<uint32(b){goto P
}
aI=int32(uint32(A*b+aH)>>3)
Q:B=(aI+1)*int32(uint32(e+7)>>3)
goto C
P:aI=A*k
goto Q
D:aK=7
if uint32(aK)<uint32(b){goto R
}
aL=int32(uint32(b*C+aK)>>3)
S:D=(aL+1)*int32(uint32(e+7)>>3)+B
goto E
R:aL=C*k
goto S
F:aM=7
if uint32(aM)<uint32(b){goto T
}
aN=int32(uint32(b*E+aM)>>3)
U:aO=3
F=(aN+1)*int32(uint32(e+aO)>>(uint(aO)%32))+D
goto G
T:aN=E*k
goto U
H:aQ=7
if uint32(aQ)<uint32(b){goto V
}
aR=int32(uint32(b*G+aQ)>>3)
W:H=(aR+1)*int32(uint32(e+3)>>2)+F
goto I
V:aR=G*k
goto W
J:aS=7
if uint32(aS)<uint32(b){goto X
}
aT=int32(uint32(b*I+aS)>>3)
Y:aU=1
J=(aT+aU)*int32(uint32(e+aU)>>2)+H
goto K
X:aT=I*k
goto Y
L:aV=7
if uint32(aV)<uint32(b){goto Z
}
aW=int32(uint32(b*K+aV)>>3)
aa:L=1
N=(aW+L)*int32(uint32(e+L)>>(uint(L)%32))+J
goto M
Z:aW=K*k
goto aa
N:aY=h*k
goto O
i:return
t:if l3!=4{goto j
}
if q!=1{goto j
}
bC= *_i32(a,uint32(l0)+292)
v= *_i32(a,uint32(l0)+288)
bD=4
bE=v+bD
cz=int32(*_u8(a,uint32(l0)+216))
if cz&bD!=0{goto c
}
cA=int32(*_u8(a,uint32(l0)+776))
if cA!=0{goto c
}
bF= -1
bG= *_i32(a,uint32(l0)+376)
if 32767<uint32(bG){w=bF
goto f
}
g= *_i32(a,uint32(l0)+364)
if 32767<uint32(g){w=bF
goto f
}
cB=int32(*_u8(a,uint32(l0)+436))
if cB!=0{goto ab
}
w=(bG+1)*g
f:x=w
ac:if 16384<uint32(x){goto c
}
aw=int32(*_u8(a,uint32(bE)))
if aw&15!=8{goto c
}
b1=aw&240
if 112<uint32(b1){goto c
}
ax=int32(uint32(aw)>>4)
b2=int32(128)<<(uint(ax)%32)
if uint32(b2)<uint32(x){goto c
}
b3=ax<<12
b4=b1+8
ay=ax-1
b5=b3|2048
b6=b3^ -2048
b7=b2
ad:b8=b4-16
b9=4096
ca=b6+b9
cb=b5-b9
if ay==0{goto ae
}
cc=1
cd=int32(uint32(b7)>>(uint(cc)%32))
if uint32(x)<=uint32(cd){b4=b8
ay=ay-cc
b5=cb
b6=ca
b7=cd
goto ad
}
ae: *_u8(a,uint32(v)+4)=uint8(b8)
cC=int32(*_u8(a,uint32(v)+5))
az=cC&224
aA=31
cD=base.I32_div_u_s(az+cb,aA)
cE=az|(az-cD*aA-ca)^aA
*_u8(a,uint32(v)+5)=uint8(cE)
c:if bC!=u{goto af
}
ag: *_i64(a,uint32(l0)+244)=0
*_i32(a,uint32(l0)+228)=0
cG= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=cG|12
goto i
n:c=int32(*_u8(a,uint32(l0)+442))
a5=3
l=int32(uint32(c)>>(uint(a5)%32))
i= *_i32(a,uint32(l0)+360)
R=int32(uint32(i+7)>>(uint(a5)%32))
if R!=0{goto ah
}
S=0
ai:a8=3
T=int32(uint32(i+a8)>>(uint(a8)%32))
if T!=0{goto aj
}
U=S
ak:V=int32(uint32(i+3)>>2)
if V!=0{goto al
}
W=U
am:be=i+1
X=int32(uint32(be)>>2)
if X!=0{goto an
}
Y=W
ao:Z=int32(uint32(be)>>1)
if Z!=0{goto ap
}
aa=Y
aq:ab=int32(uint32(i)>>1)
if ab!=0{goto ar
}
ad=aa
as:if i==0{s=ad
goto d
}
bm=7
if uint32(bm)<uint32(c){goto at
}
bn=int32(uint32(i*c+bm)>>3)
au:bo=1
t=(bn+bo)*int32(uint32(f)>>(uint(bo)%32))+ad
goto o
ah:a6=7
if uint32(a6)<uint32(c){goto av
}
a7=int32(uint32(R*c+a6)>>3)
aw:S=(a7+1)*int32(uint32(f+7)>>3)
goto ai
av:a7=R*l
goto aw
aj:a9=7
if uint32(a9)<uint32(c){goto ax
}
ba=int32(uint32(c*T+a9)>>3)
ay:U=(ba+1)*int32(uint32(f+7)>>3)+S
goto ak
ax:ba=T*l
goto ay
al:bb=7
if uint32(bb)<uint32(c){goto az
}
bc=int32(uint32(c*V+bb)>>3)
aA:bd=3
W=(bc+1)*int32(uint32(f+bd)>>(uint(bd)%32))+U
goto am
az:bc=V*l
goto aA
an:bf=7
if uint32(bf)<uint32(c){goto aB
}
bg=int32(uint32(c*X+bf)>>3)
aC:Y=(bg+1)*int32(uint32(f+3)>>2)+W
goto ao
aB:bg=X*l
goto aC
ap:bh=7
if uint32(bh)<uint32(c){goto aD
}
bi=int32(uint32(c*Z+bh)>>3)
aE:bj=1
aa=(bi+bj)*int32(uint32(f+bj)>>2)+Y
goto aq
aD:bi=Z*l
goto aE
ar:bk=7
if uint32(bk)<uint32(c){goto aF
}
bl=int32(uint32(c*ab+bk)>>3)
aG:ac=1
ad=(bl+ac)*int32(uint32(f+ac)>>(uint(ac)%32))+aa
goto as
aF:bl=ab*l
goto aG
at:bn=i*l
goto au
r:Fn25910(m,l0,1229209940,Q,o)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto s
ab:d=int32(*_u8(a,uint32(l0)+442))
bH=3
n=int32(uint32(d)>>(uint(bH)%32))
j= *_i32(a,uint32(l0)+360)
aj=int32(uint32(j+7)>>(uint(bH)%32))
if aj!=0{goto aH
}
ak=0
aI:bK=3
al=int32(uint32(j+bK)>>(uint(bK)%32))
if al!=0{goto aJ
}
am=ak
aK:an=int32(uint32(j+3)>>2)
if an!=0{goto aL
}
ao=am
aM:bQ=j+1
ap=int32(uint32(bQ)>>2)
if ap!=0{goto aN
}
aq=ao
aO:ar=int32(uint32(bQ)>>1)
if ar!=0{goto aP
}
as=aq
aQ:at=int32(uint32(j)>>1)
if at!=0{goto aR
}
av=as
aS:if j==0{w=av
goto f
}
bY=7
if uint32(bY)<uint32(d){goto aT
}
bZ=int32(uint32(j*d+bY)>>3)
aU:b0=1
x=(bZ+b0)*int32(uint32(g)>>(uint(b0)%32))+av
goto ac
aH:bI=7
if uint32(bI)<uint32(d){goto aV
}
bJ=int32(uint32(aj*d+bI)>>3)
aW:ak=(bJ+1)*int32(uint32(g+7)>>3)
goto aI
aV:bJ=aj*n
goto aW
aJ:bL=7
if uint32(bL)<uint32(d){goto aX
}
bM=int32(uint32(d*al+bL)>>3)
aY:am=(bM+1)*int32(uint32(g+7)>>3)+ak
goto aK
aX:bM=al*n
goto aY
aL:bN=7
if uint32(bN)<uint32(d){goto aZ
}
bO=int32(uint32(d*an+bN)>>3)
a0:bP=3
ao=(bO+1)*int32(uint32(g+bP)>>(uint(bP)%32))+am
goto aM
aZ:bO=an*n
goto a0
aN:bR=7
if uint32(bR)<uint32(d){goto a1
}
bS=int32(uint32(d*ap+bR)>>3)
a2:aq=(bS+1)*int32(uint32(g+3)>>2)+ao
goto aO
a1:bS=ap*n
goto a2
aP:bT=7
if uint32(bT)<uint32(d){goto a3
}
bU=int32(uint32(d*ar+bT)>>3)
a4:bV=1
as=(bU+bV)*int32(uint32(g+bV)>>2)+aq
goto aQ
a3:bU=ar*n
goto a4
aR:bW=7
if uint32(bW)<uint32(d){goto a5
}
bX=int32(uint32(d*at+bW)>>3)
a6:au=1
av=(bX+au)*int32(uint32(g+au)>>(uint(au)%32))+as
goto aS
a5:bX=at*n
goto a6
aT:bZ=j*n
goto aU
af:Fn25910(m,l0,1229209940,bE,bC-u)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto ag
u:ce=q+7
if uint32(ce)<=9{goto a7
}
cf=8984415
a8: *_i32(a,uint32(l0)+256)=cf
goto v
a7:cK= *_i32(a,uint32(ce<<2)+uint32(_consts[137]))
cf=cK
goto a8
}
func Fn26880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32){a:=m.M
var H,I,c,b,h,f,J,K,L,N,O,P,g,u,Q,a5 int32
var a6,v,i,a7,d,w,R,S,T,x,j,U,V,W,X,Y int32
var Z,aa,a8,a9,ab,ac,ad,ae,ba,af,ag,ah,k,y,bb,ai int32
var bc,z,aj,bd,be,e,A,ak,al,am,B,l,an,ao,ap,aq int32
var ar,as,at,bf,bg,au,av,aw,ax,bh,n,ay,az,aA,aB,aC int32
var aD,o,C,D,p,aE,aF,aG,aH,aI,aJ,aK,E,aL,aM,aN int32
var aO,bi,bj,aP,aQ,aR,aS,q,r,s,t,aT,aU,aV,aW,aX int32
var aY,aZ,F,a0,bk,a1,a2,a3,G,bl,a4 int32
H=0
I=3
c=I-l5
b=I-l4
h=l13<<(uint(l15)%32)
f=l12<<(uint(l15)%32)
if l7==H{goto b
}
if f!=0{goto b
}
if h!=0{goto b
}
J=int32(1)<<(uint(c)%32)
K=0
if K<J{goto d
}
L=K
e:N=0
if N<l11{goto f
}
O=N
g:P=int32(2)<<(uint(b)%32)
g=H
h:if O==g{goto c
}
u=1
Q=l10+g<<(uint(u)%32)
a5=int32(*_u8(a,uint32(Q)))
a6=int32(*_u8(a,uint32(Q)+1))
v=l3+(a5<<(uint(c)%32)*288+a6<<(uint(b)%32)<<(uint(u)%32))
i=0
i:if i==L{goto j
}
if P!=0{goto k
}
l:v=v+288
i=i+1
goto i
c:return
b:switch l9{case 0:goto m
case 1:goto n
default:}
a:n=l15+(l14-base.B2i32(l9!=0))
ay=8
az=int32(uint32(ay)>>(uint(l5)%32))
aA=int32(uint32(ay)>>(uint(l4)%32))
aB=base.B2i32(h==0)
if l0!=0{goto o
}
aQ=0
if aQ<l11{goto p
}
aR=aQ
q:if l7!=0{goto r
}
aS=l2
s:q=l10
r=0
t:if aR==r{goto c
}
s=int32(*_u8(a,uint32(q+1)))
t=int32(*_u8(a,uint32(q)))
if l9==0{goto u
}
F=f
v:if F!=0{goto w
}
a0=8
x:bk= *_i32(a,uint32(aB<<2+25026720+a0))
if l7!=0{goto y
}
a1=s<<(uint(b)%32)
a2=a1
a3=int32(int64(a1)+int64(t<<(uint(c)%32)*l2))
z:G=1
if f!=0{goto A
}
a4=0
B:m.T0[bk].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,l1+a3<<(uint(G)%32),aS,l3+t*144<<(uint(c)%32)<<(uint(G)%32)+a2<<(uint(G)%32),F,h,a4,n,n,l15,aA,az)
a=m.M
q=q+2
r=r+1
goto t
d:L=J
goto e
f:O=l11
goto g
j:g=g+1
goto h
k:base.MemoryCopy(m,l1+g<<(uint(b+c)%32)<<(uint(u)%32)+i<<(uint(b)%32)<<1,v,P)
goto l
C:e=l10
A=0
D:if A<l11-1{goto E
}
if l11&1!=0{goto F
}
G:goto a
n:if l4==l5{goto a
}
if l4!=0{goto H
}
af=25026672
I:ag=0
if ag<l11{goto J
}
ah=ag
K:k=l10
y=ah
L:if y==0{goto a
}
bb=int32(*_u8(a,uint32(k)))
ai=1
bc=int32(*_u8(a,uint32(k+ai)))
z=2
aj=l6+bb<<6+bc<<(uint(z)%32)
bd= *_i32(a,uint32(aj))
be= *_i32(a,uint32(af+bd<<(uint(z)%32)))
*_i32(a,uint32(aj))=be
k=k+z
y=y-ai
goto L
m:if l7==0{goto C
}
a7= *_i32(a,uint32(l7))
if a7!=0{goto a
}
d=l10
w=0
M:if w<l11-1{goto N
}
if l11&1!=0{goto O
}
P: *_i32(a,uint32(l7))=1
goto a
N:R=int32(*_u8(a,uint32(d)))
S=2304
T=int32(*_u8(a,uint32(d+1)))
x=4
j=2
U=int32(*_u8(a,uint32(d+j)))
V=int32(*_u8(a,uint32(d+3)))
W=T<<(uint(j)%32)
X=6
Y=R<<(uint(X)%32)
Z=V<<(uint(j)%32)
aa=U<<(uint(X)%32)
a8=Fn26869(m,l3+R*S+T<<(uint(x)%32),W+(l8+Y),l15)
a=m.M
*_i32(a,uint32(l6+Y+W))=a8
a9=Fn26869(m,l3+U*S+V<<(uint(x)%32),Z+(l8+aa),l15)
a=m.M
*_i32(a,uint32(l6+aa+Z))=a9
d=d+x
w=w+j
goto M
O:ab=int32(*_u8(a,uint32(d)))
ac=ab<<6
ad=int32(*_u8(a,uint32(d+1)))
ae=ad<<2
ba=Fn26869(m,l3+ab*2304+ad<<4,l8+ac+ae,l15)
a=m.M
*_i32(a,uint32(l6+ac+ae))=ba
goto P
H:af=25026640
goto I
J:ah=l11
goto K
E:ak=int32(*_u8(a,uint32(e)))
al=2304
am=int32(*_u8(a,uint32(e+1)))
B=4
l=2
an=int32(*_u8(a,uint32(e+l)))
ao=int32(*_u8(a,uint32(e+3)))
ap=am<<(uint(l)%32)
aq=6
ar=ak<<(uint(aq)%32)
as=ao<<(uint(l)%32)
at=an<<(uint(aq)%32)
bf=Fn26869(m,l3+ak*al+am<<(uint(B)%32),ap+(l8+ar),l15)
a=m.M
*_i32(a,uint32(l6+ar+ap))=bf
bg=Fn26869(m,l3+an*al+ao<<(uint(B)%32),as+(l8+at),l15)
a=m.M
*_i32(a,uint32(l6+at+as))=bg
e=e+B
A=A+l
goto D
F:au=int32(*_u8(a,uint32(e)))
av=au<<6
aw=int32(*_u8(a,uint32(e+1)))
ax=aw<<2
bh=Fn26869(m,l3+au*2304+aw<<4,l8+av+ax,l15)
a=m.M
*_i32(a,uint32(l6+av+ax))=bh
goto G
o:aC=0
if aC<l11{goto Q
}
aD=aC
R:o=l10
C=aD
S:if C==0{goto c
}
D=int32(*_u8(a,uint32(o+1)))
p=int32(*_u8(a,uint32(o)))
if l9==0{goto T
}
E=f
U:aL=D<<(uint(b)%32)
aM=1
aN=0
if E!=0{goto V
}
aO=8
W:bi= *_i32(a,uint32(aB<<2+25026704+aO))
if f!=0{goto X
}
aP=aN
Y:m.T0[bi].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,int32(int64(aL)+int64(l0+p<<(uint(c)%32)*l2)),l2,l3+p*144<<(uint(c)%32)<<(uint(aM)%32)+aL<<(uint(aM)%32),E,h,aP,n,n,l15,aA,az)
a=m.M
o=o+2
C=C-1
goto S
Q:aD=l11
goto R
T:aE=6
aF= *_i32(a,uint32(l8+p<<(uint(aE)%32)+D<<2))
aG=aF>>(uint(aE)%32)
if aG!=0{goto Z
}
aJ=4
aa:if aF!=0{goto ab
}
aK=0
ac:E=aK
goto U
Z:aH=base.I32_clz(aG)
if 12<=uint32(aH^28){goto ad
}
aI=35-aH
ae:aJ=aI
goto aa
ad:aI=16
goto ae
ab:aK=(f*aJ+8)>>4
goto ac
V:aO=aN
goto W
X:bj= *_i32(a,uint32(l6+p<<6+D<<2))
aP=bj
goto Y
p:aR=l11
goto q
r:aS=int32(1)<<(uint(b)%32)
goto s
u:aT=6
aU= *_i32(a,uint32(l8+t<<(uint(aT)%32)+s<<2))
aV=aU>>(uint(aT)%32)
if aV!=0{goto af
}
aY=4
ag:if aU!=0{goto ah
}
aZ=0
ai:F=aZ
goto v
af:aW=base.I32_clz(aV)
if 12<=uint32(aW^28){goto aj
}
aX=35-aW
ak:aY=aX
goto ag
aj:aX=16
goto ak
ah:aZ=(f*aY+8)>>4
goto ai
w:a0=0
goto x
y:a2=s<<(uint(b)%32)
a3=r<<(uint(b+c)%32)
goto z
A:bl= *_i32(a,uint32(l6+t<<6+s<<2))
a4=bl
goto B
}
func Fn27045(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,cx,b,cy,cz,cA,cB,cC,cD,cE,cF,R,f,S,T,U int32
var V,W,X,Y,h,cG,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,d int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,cH,i,cI,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var cJ,cK,e,c,cL,cM,cN,cO,bd,cP,cQ,cR,cS,j,be,bf int64
var k,bg,bh,bi,l,bj,bk,n,bl,bm,bn,o,bo,bp,p,bq int64
var br,bs,q,bt,bu,r,bv,bw,bx,s,by,bz,t,bA,bB,bC int64
var u,bD,bE,v,bF,bG,bH,w,bI,bJ,x,bK,bL,bM,y,bN int64
var bO,z,bP,bQ,bR,bS,cT,cU,A,bT,bU,B,bV,bW,bX,C int64
var bY,bZ,D,b0,b1,b2,E,b3,b4,F,b5,b6,b7,G,b8,b9 int64
var H,ca,cb,cc,I,cd,ce,J,cf,cg,ch,K,ci,cj,L,ck int64
var cl,cm,N,cn,co,O,cp,cq,cr,P,cs,ct,Q,cu,cv,cw int64
g=0
cx=m.G0
b=cx-32
m.G0=b
cy= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=cy
cz= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+4)=cz
cA= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=cA
cB= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+12)=cB
cC= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+16)=cC
cD= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=cD
cE= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+24)=cE
cF= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=cF
cJ= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=cJ
cK= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=cK
e=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
R= *_i32(a,uint32(l1)+16)
f=l2<<8+25277216
S= *_i32(a,uint32(f-2336))
T= *_i32(a,uint32(f-2528))
U= *_i32(a,uint32(l1)+28)
c=base.I64_extend_i32_u(l2)
cL=(e+base.I64_extend_i32_s(R*S)+base.I64_extend_i32_s(g-T*U))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(cL)
cM=(base.I64_extend_i32_s(S*U)+(e+base.I64_extend_i32_s(R*T)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(cM)
V= *_i32(a,uint32(l1)+24)
W= *_i32(a,uint32(f-2464))
X= *_i32(a,uint32(f-2400))
Y= *_i32(a,uint32(l1)+20)
cN=(base.I64_extend_i32_s(V*W)+(e+base.I64_extend_i32_s(X*Y)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(cN)
cO=(base.I64_extend_i32_s(g-X*V)+(e+base.I64_extend_i32_s(Y*W)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(cO)
h= *_i32(a,uint32(f-2432))
cG= *_i32(a,uint32(b))
bd=e+base.I64_extend_i32_s(h*cG)
Z= *_i32(a,uint32(b)+4)
aa=g-h
cP=(bd+base.I64_extend_i32_s(Z*aa))>>(uint(c)%64)
*_u32(a,uint32(l1)+4)=uint32(cP)
cQ=(bd+base.I64_extend_i32_s(h*Z))>>(uint(c)%64)
*_u32(a,uint32(l1))=uint32(cQ)
ab= *_i32(a,uint32(f-2496))
ac= *_i32(a,uint32(b)+8)
ad= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(f-2368))
cR=(e+base.I64_extend_i32_s(ab*ac)+base.I64_extend_i32_s(ad*ae))>>(uint(c)%64)
*_u32(a,uint32(l1)+12)=uint32(cR)
cS=(base.I64_extend_i32_s(g-ab*ad)+(e+base.I64_extend_i32_s(ae*ac)))>>(uint(c)%64)
*_u32(a,uint32(l1)+8)=uint32(cS)
af= *_i32(a,uint32(b)+20)
ag= *_i32(a,uint32(b)+16)
ah=af+ag
ai=int32(*_i8(a,uint32(l3)+3))
if g<ai{j=1
be=j<<(uint(base.I64_extend_i32_u(ai)-j)%64)
bf=0-be
k=base.I64_extend_i32_s(ah)
bg=be-j
if k<bg{bh=k
}else{bh=bg
}
if k<bf{bi=bf
}else{bi=bh
}
aj=base.I32_wrap_i64(bi)
}else{aj=ah
}
*_i32(a,uint32(l1)+16)=aj
ak=ag-af
al=int32(*_i8(a,uint32(l3)+3))
if 0<al{l=1
bj=l<<(uint(base.I64_extend_i32_u(al)-l)%64)
bk=0-bj
n=base.I64_extend_i32_s(ak)
bl=bj-l
if n<bl{bm=n
}else{bm=bl
}
if n<bk{bn=bk
}else{bn=bm
}
am=base.I32_wrap_i64(bn)
}else{am=ak
}
*_i32(a,uint32(l1)+20)=am
an= *_i32(a,uint32(b)+28)
ao= *_i32(a,uint32(b)+24)
ap=an-ao
aq=int32(*_i8(a,uint32(l3)+3))
if 0<aq{o=1
bo=o<<(uint(base.I64_extend_i32_u(aq)-o)%64)
bp=0-bo
p=base.I64_extend_i32_s(ap)
bq=bo-o
if p<bq{br=p
}else{br=bq
}
if p<bp{bs=bp
}else{bs=br
}
ar=base.I32_wrap_i64(bs)
}else{ar=ap
}
*_i32(a,uint32(l1)+24)=ar
as=an+ao
at=int32(*_i8(a,uint32(l3)+3))
if 0<at{q=1
bt=q<<(uint(base.I64_extend_i32_u(at)-q)%64)
bu=0-bt
r=base.I64_extend_i32_s(as)
bv=bt-q
if r<bv{bw=r
}else{bw=bv
}
if r<bu{bx=bu
}else{bx=bw
}
au=base.I32_wrap_i64(bx)
}else{au=as
}
*_i32(a,uint32(l1)+28)=au
av= *_i32(a,uint32(l1)+12)
aw= *_i32(a,uint32(l1))
ax=av+aw
d=int32(*_i8(a,uint32(l3)+4))
if 0<d{s=1
by=s<<(uint(base.I64_extend_i32_u(d)-s)%64)
bz=0-by
t=base.I64_extend_i32_s(ax)
bA=by-s
if t<bA{bB=t
}else{bB=bA
}
if t<bz{bC=bz
}else{bC=bB
}
ay=base.I32_wrap_i64(bC)
}else{ay=ax
}
*_i32(a,uint32(b))=ay
az= *_i32(a,uint32(l1)+8)
aA= *_i32(a,uint32(l1)+4)
aB=az+aA
if 0<d{u=1
bD=u<<(uint(base.I64_extend_i32_u(d)-u)%64)
bE=0-bD
v=base.I64_extend_i32_s(aB)
bF=bD-u
if v<bF{bG=v
}else{bG=bF
}
if v<bE{bH=bE
}else{bH=bG
}
aC=base.I32_wrap_i64(bH)
}else{aC=aB
}
*_i32(a,uint32(b)+4)=aC
aD=aA-az
if 0<d{w=1
bI=w<<(uint(base.I64_extend_i32_u(d)-w)%64)
bJ=0-bI
x=base.I64_extend_i32_s(aD)
bK=bI-w
if x<bK{bL=x
}else{bL=bK
}
if x<bJ{bM=bJ
}else{bM=bL
}
aE=base.I32_wrap_i64(bM)
}else{aE=aD
}
*_i32(a,uint32(b)+8)=aE
aF=aw-av
if 0<d{y=1
bN=y<<(uint(base.I64_extend_i32_u(d)-y)%64)
bO=0-bN
z=base.I64_extend_i32_s(aF)
bP=bN-y
if z<bP{bQ=z
}else{bQ=bP
}
if z<bO{bR=bO
}else{bR=bQ
}
aG=base.I32_wrap_i64(bR)
}else{aG=aF
}
*_i32(a,uint32(b)+12)=aG
cH= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=cH
i= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+28)=i
cI= *_i32(a,uint32(l1)+24)
bS=e+base.I64_extend_i32_s(h*cI)
aH= *_i32(a,uint32(l1)+20)
cT=(bS+base.I64_extend_i32_s(h*aH))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(cT)
cU=(bS+base.I64_extend_i32_s(aH*aa))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(cU)
aI= *_i32(a,uint32(b))
aJ=i+aI
aK=int32(*_i8(a,uint32(l3)+5))
if 0<aK{A=1
bT=A<<(uint(base.I64_extend_i32_u(aK)-A)%64)
bU=0-bT
B=base.I64_extend_i32_s(aJ)
bV=bT-A
if B<bV{bW=B
}else{bW=bV
}
if B<bU{bX=bU
}else{bX=bW
}
aL=base.I32_wrap_i64(bX)
}else{aL=aJ
}
*_i32(a,uint32(l1))=aL
aM= *_i32(a,uint32(b)+24)
aN= *_i32(a,uint32(b)+4)
aO=aM+aN
aP=int32(*_i8(a,uint32(l3)+5))
if 0<aP{C=1
bY=C<<(uint(base.I64_extend_i32_u(aP)-C)%64)
bZ=0-bY
D=base.I64_extend_i32_s(aO)
b0=bY-C
if D<b0{b1=D
}else{b1=b0
}
if D<bZ{b2=bZ
}else{b2=b1
}
aQ=base.I32_wrap_i64(b2)
}else{aQ=aO
}
*_i32(a,uint32(l1)+4)=aQ
aR= *_i32(a,uint32(b)+20)
aS= *_i32(a,uint32(b)+8)
aT=aR+aS
aU=int32(*_i8(a,uint32(l3)+5))
if 0<aU{E=1
b3=E<<(uint(base.I64_extend_i32_u(aU)-E)%64)
b4=0-b3
F=base.I64_extend_i32_s(aT)
b5=b3-E
if F<b5{b6=F
}else{b6=b5
}
if F<b4{b7=b4
}else{b7=b6
}
aV=base.I32_wrap_i64(b7)
}else{aV=aT
}
*_i32(a,uint32(l1)+8)=aV
aW= *_i32(a,uint32(b)+16)
aX= *_i32(a,uint32(b)+12)
aY=aW+aX
aZ=int32(*_i8(a,uint32(l3)+5))
if 0<aZ{G=1
b8=G<<(uint(base.I64_extend_i32_u(aZ)-G)%64)
b9=0-b8
H=base.I64_extend_i32_s(aY)
ca=b8-G
if H<ca{cb=H
}else{cb=ca
}
if H<b9{cc=b9
}else{cc=cb
}
a0=base.I32_wrap_i64(cc)
}else{a0=aY
}
*_i32(a,uint32(l1)+12)=a0
a1=aX-aW
a2=int32(*_i8(a,uint32(l3)+5))
if 0<a2{I=1
cd=I<<(uint(base.I64_extend_i32_u(a2)-I)%64)
ce=0-cd
J=base.I64_extend_i32_s(a1)
cf=cd-I
if J<cf{cg=J
}else{cg=cf
}
if J<ce{ch=ce
}else{ch=cg
}
a3=base.I32_wrap_i64(ch)
}else{a3=a1
}
*_i32(a,uint32(l1)+16)=a3
a4=aS-aR
a5=int32(*_i8(a,uint32(l3)+5))
if 0<a5{K=1
ci=K<<(uint(base.I64_extend_i32_u(a5)-K)%64)
cj=0-ci
L=base.I64_extend_i32_s(a4)
ck=ci-K
if L<ck{cl=L
}else{cl=ck
}
if L<cj{cm=cj
}else{cm=cl
}
a6=base.I32_wrap_i64(cm)
}else{a6=a4
}
*_i32(a,uint32(l1)+20)=a6
a7=aN-aM
a8=int32(*_i8(a,uint32(l3)+5))
if 0<a8{N=1
cn=N<<(uint(base.I64_extend_i32_u(a8)-N)%64)
co=0-cn
O=base.I64_extend_i32_s(a7)
cp=cn-N
if O<cp{cq=O
}else{cq=cp
}
if O<co{cr=co
}else{cr=cq
}
a9=base.I32_wrap_i64(cr)
}else{a9=a7
}
*_i32(a,uint32(l1)+24)=a9
ba=aI-i
bb=int32(*_i8(a,uint32(l3)+5))
if 0<bb{P=1
cs=P<<(uint(base.I64_extend_i32_u(bb)-P)%64)
ct=0-cs
Q=base.I64_extend_i32_s(ba)
cu=cs-P
if Q<cu{cv=Q
}else{cv=cu
}
if Q<ct{cw=ct
}else{cw=cv
}
bc=base.I32_wrap_i64(cw)
}else{bc=ba
}
*_i32(a,uint32(l1)+28)=bc
m.G0=b+32
return
}
func Fn27614(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var d,cw,cx,l,f,e,cy,r,j,X,Y,cz,Z,aa,ab,ac int32
var cA,ad,ae,cB,cC,cD,cE,n,cF,o,af,cG,b,cH,c,s int32
var cI,cJ,cK,ag,cL,A,cM,t,ah,cN,cO,cP,cQ,ai,cR,cS int32
var cT,cU,cV,cW,aj,cX,cY,ak,cZ,u,B,c0,c1,al,v,k int32
var c2,C,am,c3,c4,D,c5,an,c6,ao,ap,c7,aq,ar,p,c8 int32
var E,c9,da,db,dc,as,dd,de,df,dg,dh,di,at,au,F,av int32
var aw,dj,dk,dl,q,dm,ax,dn,do,dp,dq,ay,dr,az,aA,aB int32
var ds,aC,aD,dt,du,aE,dv,aF,aG,aH,dw,dx,aI,G,aJ,aK int32
var aL,aM,dy,dz,aN,aO,dA,aP,dB,dC,aQ,aR,aS,dD,dE,aT int32
var aU,dF,dG,aV,dH,aW,H,dI,dJ,aX,aY,aZ,I,dK,dL,a0 int32
var a1,dM,a2,dN,dO,dP,dQ,a3,a4,a5,dR,dS,dT,dU,a6,a7 int32
var dV,dW,a8,dX,a9,J,dY,dZ,ba,bb,bc,K,d0,d1,bd,be int32
var d2,bf,L,bg,d3,bh,bi,bj,N,bk,d4,bl,bm,bn,bo,bp int32
var bq,br,bs,d5,bt,bu,bv,bw,bx,O,by,bz,bA,P,d6,d7 int32
var bB,bC,bD,Q,bE,R,d8,d9,bF,bG,ea,eb,S,bH,bI,ec int32
var bJ,bK,bL,bM,T,bN,ed,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var ee,bX,ef,bY,eg,eh,bZ,ei,ej,b0,ek,el,b1,em,en,eo int32
var ep,b2,eq,er,b3,es,et,eu,ev,ew,g,h,ex,ey,ez,b4 int32
var i,eA,eB,b5,eC,U,eD,b6,b7,b8,b9,ca,eE,cb,eF,eG int32
var eH,eI,eJ,eK,eL,eM,cc,cd,ce,eN,cf,cg,eO,eP,V,W int32
var w,eQ,eR,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,x int32
var y,z,eS int32
var eT,eU,eV,eW,eX,eY,ct,eZ,e0,e1,cu,e2,e3,e4,cv,e5 int64
var e6,e7,e8,e9,fa,fb,fc int64
d=l5
cw=m.G0
cx=m.G4
if cw-cx<65536{goto k
}
l=m.G0
f=l+ -64
m.G0=f
e= *_i32(a,uint32(l6)+4)
cy= *_i32(a,uint32(e)+uint32(_consts[138]))
r= *_i32(a,uint32(cy))
j=e+224
X=int32(*_u8(a,uint32(l4)+uint32(_consts[139])))
Y= *_i32(a,uint32(e)+uint32(_consts[140]))
if Y<0{goto l
}
Z=X
m:aa=Z>>2
ab=int32(*_u8(a,uint32(l4)+uint32(_consts[141])))
ac= *_i32(a,uint32(e)+uint32(_consts[142]))
if ac<0{goto n
}
ad=ab
o:ae=ad>>2
if aa<=l2{goto c
}
if ae<=l3{goto c
}
if l0==0{goto p
}
q:n=e+l0*72
cF= *_i32(a,uint32(n)+4)
o= *_i32(a,uint32(l6))
af=0
*_i32(a,uint32(f)+60)=af
cG= *_i32(a,uint32(l6)+16)
b=cG+l2
cH= *_i32(a,uint32(l6)+12)
c=cH+l3
s=e+l0*1336+240
cI= *_i32(a,uint32(s)+28)
cJ= *_i32(a,uint32(s)+12)
cK=int32(*_u8(a,uint32(r)+155))
if cK&64==af{goto r
}
eB= *_i32(a,uint32(n)+16)
b5=0
*_u16(a,uint32(eB+l1<<1))=uint16(b5)
eC= *_i32(a,uint32(n)+20)
*_u8(a,uint32(eC+l1))=uint8(b5)
U=0
g:eD= *_i32(a,uint32(n)+20)
b6=int32(*_u8(a,uint32(eD+l1)))
b7=d<<2
b8= *_i32(a,uint32(b7)+uint32(_consts[143]))
if b8!=0{goto s
}
t:b9= *_i32(a,uint32(b7)+uint32(_consts[144]))
if b9!=0{goto u
}
v:ca=l1<<1
eE= *_i32(a,uint32(n)+16)
cb=int32(*_u16(a,uint32(ca+eE)))
if cb==0{goto w
}
eH=0
*_u8(a,uint32(r)+132)=uint8(eH)
eI= *_i32(a,uint32(s)+28)
eJ=int32(*_u8(a,uint32(o)+uint32(_consts[145])))
Fn27063(m,j,cF+l1<<6,U,d,cJ+(l2*cI+l3)<<2,eI,cb,eJ)
a=m.M
eK=m.ExcPending
if eK!=0{goto e
}
if l0!=0{goto c
}
eL= *_i32(a,uint32(n)+16)
eM=int32(*_u16(a,uint32(eL+ca)))
if eM!=0{goto c
}
x:cc=0
cd= *_i32(a,uint32(e)+uint32(_consts[146]))
ce=cd*l2
eN= *_i32(a,uint32(e)+uint32(_consts[147]))
*_u8(a,uint32(ce+eN+l3))=uint8(cc)
if int32(1)<<(uint(d)%32)&399376==cc{goto h
}
cf=2
cg=d<<(uint(cf)%32)
eO= *_i32(a,uint32(cg)+uint32(_consts[144]))
eP= *_i32(a,uint32(cg)+uint32(_consts[143]))
V=l3+ce
W=0
y:if eO<=W{goto h
}
w=0
z:if eP<=w{goto A
}
eQ= *_i32(a,uint32(e)+uint32(_consts[147]))
eR=0
*_u8(a,uint32(eQ+V+w))=uint8(eR)
w=w+4
goto z
k:base.Wasm_trap_unreachable()
for{}
l:cz= *_i32(a,uint32(j+l0*1336+24))
Z=Y>>(uint(cz+3)%32)+X
goto m
n:cA= *_i32(a,uint32(j+l0*1336+20))
ad=ac>>(uint(cA+3)%32)+ab
goto o
c:m.G0=f- -64
return
B:ch=d<<2
ci= *_i32(a,uint32(ch)+uint32(_consts[143]))
cj=ae-l3
if ci<cj{goto C
}
ck=cj
D:cl= *_i32(a,uint32(ch)+uint32(_consts[144]))
cm=aa-l2
if cl<cm{goto E
}
cn=cm
F:co=int32(*_u8(a,uint32(d)+uint32(_consts[148])))
cp=co<<2
cq= *_i32(a,uint32(cp)+uint32(_consts[144]))
cr= *_i32(a,uint32(cp)+uint32(_consts[143]))
cs=l1
x=0
G:if cn<=x{goto c
}
y=0
z=cs
H:if ck<=y{goto I
}
Fn27614(m,0,z,l2+x,y+l3,l4,co,l6,l7)
a=m.M
eS=m.ExcPending
if eS!=0{goto e
}
y=y+cr
z=z+cq*cr
goto H
p:cB=int32(*_u8(a,uint32(l4)+uint32(_consts[149])))
cC=int32(*_u8(a,uint32(l4)+uint32(_consts[150])))
cD=int32(*_u8(a,uint32(l4)+uint32(_consts[151])))
cE=int32(*_u8(a,uint32(int32(int64(r+l3>>(uint(cB)%32))+int64(l2>>(uint(cC)%32)<<(uint(cD)%32)))+134)))
if d!=cE{goto B
}
goto q
r:ag=int32(*_u8(a,uint32(s)))
cL=int32(*_u8(a,uint32(o)+uint32(_consts[145])))
A=0
cM= *_i32(a,uint32(e)+uint32(_consts[138]))
t= *_i32(a,uint32(cM))
ah=int32(*_u16(a,uint32(t)+155))
cN= *_i32(a,uint32(j+ah&7<<2)+uint32(_consts[152]))
if cN!=0{v=A
goto f
}
if int32(1)<<(uint(d)%32)&399376!=0{v=A
goto f
}
if ag==0{goto J
}
ai=ah&128
if ai!=0{goto i
}
cR=int32(*_i8(a,uint32(t)+16))
if 0<cR{goto i
}
cS=int32(*_u8(a,uint32(t)+3))
cT=int32(*_u8(a,uint32(cS)+uint32(_consts[153])))
cU=int32(*_u8(a,uint32(cT)+uint32(_consts[154])))
u=cU
B=A
j:c0=Fn27607(m,d,B,cL)
a=m.M
c1= *_i32(a,uint32(c0<<6+u&255<<2)+uint32(_consts[155]))
if c1!=0{goto K
}
al=0
L:v=al
f:k=v&255
c2=int32(*_u8(a,uint32(o)+uint32(_consts[156])))
C=2
am=d<<(uint(C)%32)
c3= *_i32(a,uint32(am)+uint32(_consts[157]))
c4= *_i32(a,uint32(am)+uint32(_consts[158]))
D=e+l0*72
c5= *_i32(a,uint32(D))
an=int32(*_u8(a,uint32(l4)+uint32(_consts[141])))
c6= *_i32(a,uint32(D)+24)
ao= *_i32(a,uint32(D)+40)
ap=e+l0*1336
c7= *_i32(a,uint32(ap+252))
aq= *_i32(a,uint32(ap+268))
Fn27598(m,e,c3,c4,c5+(l2*an+l3)<<3,an,c6+(ao*l2+l3)<<(uint(C)%32),ao,c7+(aq*l2+l3)<<(uint(C)%32),aq,l0,l4,l3,l2,k,c2)
a=m.M
ar=int32(*_u8(a,uint32(l6)+21))
p=l+ -28
*_u8(a,uint32(p)+1)=uint8(d)
*_u8(a,uint32(p))=uint8(k)
c8= *_i32(a,uint32(e)+uint32(_consts[138]))
E= *_i32(a,uint32(c8))
c9=int32(*_u16(a,uint32(E)+155))
da= *_i32(a,uint32(e+c9&7<<2)+uint32(_consts[159]))
*_i32(a,uint32(p)+4)=da
db=int32(*_u8(a,uint32(E)+155))
if db&128!=0{goto M
}
dc=int32(*_i8(a,uint32(E)+16))
as=base.B2i32(0<dc)
N:dd=int32(*_u8(a,uint32(o)+uint32(_consts[145])))
de=Fn27607(m,d,as,dd)
a=m.M
*_u8(a,uint32(p)+16)=uint8(de)
df= *_i32(a,uint32(e)+uint32(_consts[160]))
*_i32(a,uint32(p)+8)=df
dg= *_i32(a,uint32(e)+uint32(_consts[161]))
dh= *_i32(a,uint32(dg)+140)
*_i32(a,uint32(p)+12)=int32(uint32(dh)>>3)&1
di= *_i32(a,uint32(o)+uint32(_consts[162]))
at=1
au=0
F=(base.B2i32(l7==au)|base.B2i32(ar!=2))&base.B2i32(ar!=au)
*_i32(a,uint32(f)+28)=F
*_i32(a,uint32(f)+24)=di
*_u8(a,uint32(f)+12)=uint8(d)
*_i32(a,uint32(f)+8)=int32(base.Ui32(int32(400920))>>(uint(d)%32))&at+int32(base.Ui32(int32(6160))>>(uint(d)%32))&at
*_i64(a,uint32(f)+16)=0
*_i32(a,uint32(f)+32)=F^1
av=o+244276
aw=l+ -56
dj=Fn27034(m,av,j,l0,d,k)
a=m.M
*_i32(a,uint32(aw)+8)=dj
dk=Fn27032(m,av,j,l0,d,k)
a=m.M
*_i32(a,uint32(aw)+12)=dk
Fn27603(m,e,l0,l1,l2,l3,l4,l+-28,l+-56)
a=m.M
dl=m.ExcPending
if dl!=0{goto e
}
if F==0{U=k
goto g
}
q=0
switch d{case 0:goto O
case 1:goto P
case 2:goto Q
case 3:goto R
default:}
bv=1
bw=d<<2
bx= *_i32(a,uint32(bw)+uint32(_consts[143]))
if bx<=bv{goto S
}
O=bx
T:by= *_i32(a,uint32(bw)+uint32(_consts[144]))
bz=0
bA=bz
P=bz
U:d6=int32(*_u8(a,uint32(c+P)))
d7=int32(*_i8(a,uint32(int32(uint32(d6)>>3))+uint32(_consts[163])))
bB=bA+d7
bC=P+1
if O!=bC{bA=bB
P=bC
goto U
}
bD=1
if by<=bD{goto V
}
Q=by
W:bE=bB
R=0
X:d8=int32(*_u8(a,uint32(b+R)))
d9=int32(*_i8(a,uint32(int32(uint32(d8)>>3))+uint32(_consts[163])))
bF=bE+d9
bG=R+1
if Q!=bG{bE=bF
R=bG
goto X
}
ea=int32(*_i8(a,uint32(bF)+uint32(_consts[164])))
*_i32(a,uint32(f)+4)=ea
if l0==0{goto Y
}
bX=0
switch d-4{case 0:goto Z
case 1:goto aa
case 2:goto ab
case 3:goto ac
case 4:goto ad
case 5:goto ae
case 6:goto af
case 7:goto ag
case 8:goto ah
case 9:goto ai
case 10:goto aj
case 11:goto ak
case 12:goto al
case 13:goto am
case 14:goto an
default:g=bX
h=bX
}
a:ex=int32(*_u8(a,uint32(l4)+uint32(_consts[165])))
ey=int32(*_u8(a,uint32(d)+uint32(_consts[166])))
ez=int32(*_u8(a,uint32(ey)+uint32(_consts[165])))
if uint32(ez)<uint32(ex){goto ao
}
b4=7
ap:i=g+h+b4
b: *_i32(a,uint32(f))=i
eA= *_i32(a,uint32(l6))
Fn27601(m,eA,e,l0,l1,d,k,f,l+-4)
a=m.M
U=k
goto g
J:cO= *_i32(a,uint32(e)+uint32(_consts[147]))
cP= *_i32(a,uint32(e)+uint32(_consts[146]))
cQ=int32(*_u8(a,uint32(cO+cP*l2+l3)))
v=cQ
goto f
i:cV= *_i32(a,uint32(e)+uint32(_consts[147]))
cW= *_i32(a,uint32(e)+uint32(_consts[146]))
aj=j+ag*1336
cX= *_i32(a,uint32(aj)+24)
cY= *_i32(a,uint32(aj)+20)
ak=int32(*_u8(a,uint32(int32(int64(cV+cW*(l2<<(uint(cX)%32)))+int64(l3<<(uint(cY)%32))))))
if ai!=0{u=ak
B=1
goto j
}
cZ=int32(*_i8(a,uint32(t)+16))
u=ak
B=base.B2i32(0<cZ)
goto j
K:al=u
goto L
M:as=1
goto N
e:return
d:i=0
goto b
R:a9=q
J=q
aq:dY=int32(*_u8(a,uint32(c+J)))
dZ=int32(*_i8(a,uint32(int32(uint32(dY)>>3))+uint32(_consts[163])))
ba=a9+dZ
bb=J+1
if bb!=8{a9=ba
J=bb
goto aq
}
bc=ba
K=0
ar:d0=int32(*_u8(a,uint32(b+K)))
d1=int32(*_i8(a,uint32(int32(uint32(d0)>>3))+uint32(_consts[163])))
bd=bc+d1
be=K+1
if be!=8{bc=bd
K=be
goto ar
}
d2=int32(*_i8(a,uint32(bd)+uint32(_consts[164])))
*_i32(a,uint32(f)+4)=d2
if l0==0{goto as
}
eT= *_i64(a,uint32(c))
bt=10
if uint32((l4-bt)&255)<6{goto at
}
bu=7
au:eU= *_i64(a,uint32(b))
i=base.B2i32(eT!=0)+bu+base.B2i32(eU!=0)
goto b
Q:aW=q
H=q
av:dI=int32(*_u8(a,uint32(c+H)))
dJ=int32(*_i8(a,uint32(int32(uint32(dI)>>3))+uint32(_consts[163])))
aX=aW+dJ
aY=H+1
if aY!=4{aW=aX
H=aY
goto av
}
aZ=aX
I=0
aw:dK=int32(*_u8(a,uint32(b+I)))
dL=int32(*_i8(a,uint32(int32(uint32(dK)>>3))+uint32(_consts[163])))
a0=aZ+dL
a1=I+1
if a1!=4{aZ=a0
I=a1
goto aw
}
dM=int32(*_i8(a,uint32(a0)+uint32(_consts[164])))
*_i32(a,uint32(f)+4)=dM
if l0==0{goto ax
}
dW= *_i32(a,uint32(c))
if int32(1)<<(uint(l4)%32)&3211136!=0{goto ay
}
a8=7
az:dX= *_i32(a,uint32(b))
i=base.B2i32(dW!=0)+a8+base.B2i32(dX!=0)
goto b
P:aF=q
aG=1
aH=q
aA:dw=int32(*_u8(a,uint32(c+aH)))
dx=int32(*_i8(a,uint32(int32(uint32(dw)>>3))+uint32(_consts[163])))
aI=aF+dx
G=1
aJ=0
if aG&G!=0{aF=aI
aG=aJ
aH=G
goto aA
}
aK=aI
aL=aJ
aM=G
aB:dy=int32(*_u8(a,uint32(b+aL)))
dz=int32(*_i8(a,uint32(int32(uint32(dy)>>3))+uint32(_consts[163])))
aN=aK+dz
aO=1
if aM&aO!=0{aK=aN
aL=aO
aM=0
goto aB
}
dA=int32(*_i8(a,uint32(aN)+uint32(_consts[164])))
*_i32(a,uint32(f)+4)=dA
if l0==0{goto aC
}
dG=int32(*_u16(a,uint32(c)))
if int32(1)<<(uint(l4)%32)&3997680!=0{goto aD
}
aV=7
aE:dH=int32(*_u16(a,uint32(b)))
i=base.B2i32(dG!=0)+aV+base.B2i32(dH!=0)
goto b
O:dm=int32(*_u8(a,uint32(c)))
ax=3
dn=int32(*_i8(a,uint32(int32(uint32(dm)>>(uint(ax)%32)))+uint32(_consts[163])))
do=int32(*_u8(a,uint32(b)))
dp=int32(*_i8(a,uint32(int32(uint32(do)>>(uint(ax)%32)))+uint32(_consts[163])))
dq=int32(*_i8(a,uint32(dn+dp)+uint32(_consts[164])))
*_i32(a,uint32(f)+4)=dq
if l0==0{goto aF
}
du=int32(*_u8(a,uint32(c)))
if l4!=0{goto aG
}
aE=7
aH:dv=int32(*_u8(a,uint32(b)))
i=base.B2i32(du!=0)+aE+base.B2i32(dv!=0)
goto b
aF:if l4==0{goto d
}
ay=4
dr=int32(*_u8(a,uint32(c)))
az=dr&7
if uint32(ay)<=uint32(az){goto aI
}
aA=az
aJ:aB=4
ds=int32(*_u8(a,uint32(b)))
aC=ds&7
if uint32(aB)<=uint32(aC){goto aK
}
aD=aC
aL:dt=int32(*_u8(a,uint32(aA*5+aD)+uint32(_consts[167])))
i=dt
goto b
aI:aA=ay
goto aJ
aK:aD=aB
goto aL
aG:aE=10
goto aH
aC:if l4==3{goto d
}
aP=4
dB=int32(*_u8(a,uint32(c)+1))
dC=int32(*_u8(a,uint32(c)))
aQ=(dB|dC)&7
if uint32(aP)<=uint32(aQ){goto aM
}
aR=aQ
aN:aS=4
dD=int32(*_u8(a,uint32(b)+1))
dE=int32(*_u8(a,uint32(b)))
aT=(dD|dE)&7
if uint32(aS)<=uint32(aT){goto aO
}
aU=aT
aP:dF=int32(*_u8(a,uint32(aR*5+aU)+uint32(_consts[167])))
i=dF
goto b
aM:aR=aP
goto aN
aO:aU=aS
goto aP
aD:aV=10
goto aE
ax:if l4==6{goto d
}
a2=4
dN=int32(*_u8(a,uint32(c)+3))
dO=int32(*_u8(a,uint32(c)+2))
dP=int32(*_u8(a,uint32(c)+1))
dQ=int32(*_u8(a,uint32(c)))
a3=(dN|(dO|(dP|dQ)))&7
if uint32(a2)<=uint32(a3){goto aQ
}
a4=a3
aR:a5=4
dR=int32(*_u8(a,uint32(b)+3))
dS=int32(*_u8(a,uint32(b)+2))
dT=int32(*_u8(a,uint32(b)+1))
dU=int32(*_u8(a,uint32(b)))
a6=(dR|(dS|(dT|dU)))&7
if uint32(a5)<=uint32(a6){goto aS
}
a7=a6
aT:dV=int32(*_u8(a,uint32(a4*5+a7)+uint32(_consts[167])))
i=dV
goto b
aQ:a4=a2
goto aR
aS:a7=a5
goto aT
ay:a8=10
goto az
as:if l4==9{goto d
}
bf=0
L=bf
bg=bf
aU:d3=int32(*_u8(a,uint32(c+L)))
bh=bg|d3
bi=L+1
if bi!=8{L=bi
bg=bh
goto aU
}
bj=0
N=bj
bk=bj
aV:d4=int32(*_u8(a,uint32(N+b)))
bl=bk|d4
bm=N+1
if bm!=8{N=bm
bk=bl
goto aV
}
bn=4
bo=bh&7
if uint32(bn)<=uint32(bo){goto aW
}
bp=bo
aX:bq=4
br=bl&7
if uint32(bq)<=uint32(br){goto aY
}
bs=br
aZ:d5=int32(*_u8(a,uint32(bp*5+bs)+uint32(_consts[167])))
i=d5
goto b
aW:bp=bn
goto aX
aY:bs=bq
goto aZ
at:bu=bt
goto au
S:O=bv
goto T
V:Q=bD
goto W
Y:eb=int32(*_u8(a,uint32(d)+uint32(_consts[166])))
if l4==eb{goto d
}
S=c
bH=0
bI=O
a0:ec=int32(*_u8(a,uint32(S)))
bJ=bH|ec
bK=1
bL=bI-bK
if bL!=0{S=S+bK
bH=bJ
bI=bL
goto a0
}
bM=0
T=b
bN=Q
a1:ed=int32(*_u8(a,uint32(T)))
bO=bM|ed
bP=1
bQ=bN-bP
if bQ!=0{bM=bO
T=T+bP
bN=bQ
goto a1
}
bR=4
bS=bJ&7
if uint32(bR)<=uint32(bS){goto a2
}
bT=bS
a3:bU=4
bV=bO&7
if uint32(bU)<=uint32(bV){goto a4
}
bW=bV
a5:ee=int32(*_u8(a,uint32(bT*5+bW)+uint32(_consts[167])))
i=ee
goto b
a2:bT=bR
goto a3
a4:bW=bU
goto a5
an:ew= *_i32(a,uint32(b))
fb= *_i64(a,uint32(c)+8)
fc= *_i64(a,uint32(c))
g=base.B2i32(fb|fc!=0)
h=base.B2i32(ew!=0)
goto a
am:ev= *_i32(a,uint32(c))
e9= *_i64(a,uint32(b)+8)
fa= *_i64(a,uint32(b))
g=base.B2i32(ev!=0)
h=base.B2i32(e9|fa!=0)
goto a
al:eu=int32(*_u16(a,uint32(b)))
e8= *_i64(a,uint32(c))
g=base.B2i32(e8!=0)
h=base.B2i32(eu!=0)
goto a
ak:e7= *_i64(a,uint32(b))
et=int32(*_u16(a,uint32(c)))
g=base.B2i32(et!=0)
h=base.B2i32(e7!=0)
goto a
aj:er=int32(*_u8(a,uint32(b)))
b3=0
es= *_i32(a,uint32(c))
g=base.B2i32(es!=b3)
h=base.B2i32(er!=b3)
goto a
ai:ep= *_i32(a,uint32(b))
b2=0
eq=int32(*_u8(a,uint32(c)))
g=base.B2i32(eq!=b2)
h=base.B2i32(ep!=b2)
goto a
ah:e4= *_i64(a,uint32(b))
cv=0
e5= *_i64(a,uint32(c)+8)
e6= *_i64(a,uint32(c))
g=base.B2i32(e5|e6!=cv)
h=base.B2i32(e4!=cv)
goto a
ag:e1= *_i64(a,uint32(c))
cu=0
e2= *_i64(a,uint32(b)+8)
e3= *_i64(a,uint32(b))
g=base.B2i32(e1!=cu)
h=base.B2i32(e2|e3!=cu)
goto a
Z:eX= *_i64(a,uint32(b)+8)
eY= *_i64(a,uint32(b))
ct=0
eZ= *_i64(a,uint32(c)+8)
e0= *_i64(a,uint32(c))
g=base.B2i32(eZ|e0!=ct)
h=base.B2i32(eX|eY!=ct)
goto a
af:eo= *_i32(a,uint32(b))
eW= *_i64(a,uint32(c))
g=base.B2i32(eW!=0)
h=base.B2i32(eo!=0)
goto a
ae:eV= *_i64(a,uint32(b))
en= *_i32(a,uint32(c))
g=base.B2i32(en!=0)
h=base.B2i32(eV!=0)
goto a
ad:el=int32(*_u16(a,uint32(b)))
b1=0
em= *_i32(a,uint32(c))
g=base.B2i32(em!=b1)
h=base.B2i32(el!=b1)
goto a
ac:ej= *_i32(a,uint32(b))
b0=0
ek=int32(*_u16(a,uint32(c)))
g=base.B2i32(ek!=b0)
h=base.B2i32(ej!=b0)
goto a
ab:eh=int32(*_u8(a,uint32(b)))
bZ=0
ei=int32(*_u16(a,uint32(c)))
g=base.B2i32(ei!=bZ)
h=base.B2i32(eh!=bZ)
goto a
aa:ef=int32(*_u16(a,uint32(b)))
bY=0
eg=int32(*_u8(a,uint32(c)))
g=base.B2i32(eg!=bY)
h=base.B2i32(ef!=bY)
goto a
ao:b4=10
goto ap
s:base.MemoryFill(m,c,b6,b8)
goto t
u:base.MemoryFill(m,b,b6,b9)
goto v
w:eF=int32(*_u8(a,uint32(r)+132))
eG=eF&1
*_u8(a,uint32(r)+132)=uint8(eG)
if l0==0{goto x
}
goto c
h:goto c
A:V=V+cd<<(uint(cf)%32)
W=W+4
goto y
C:ck=ci
goto D
E:cn=cl
goto F
I:cs=z
x=x+cq
goto G
}
func Fn29051(m*base.Module,l0 int32){a:=m.M
var aJ,p,z,aK,aL,J,K,c,aM,aN,L,N,q,h,O,aO int32
var A,B,P,aP,Q,aQ,R,aR,C,D,r,s,aS,aT,aU,i int32
var S,j,T,U,V,aV,E,f,F,G,b,W,aW,X,aX,Y int32
var aY,Z,aZ,a0,a1,a2,a3,a4,t,aa,a5,ab,a6,a7,a8,a9 int32
var ba,ac,bb,u,ad,bc,ae,bd,af,be,k,bf,ag,ah,d,H int32
var v,ai,aj,l,ak,bg,al,bh,am,w,x,bi,an,bj,ao,bk int32
var I,bl,bm,bn,y,bo,bp,bq,br,n,bs,bt,bu,bv,bw,ap int32
var bx,by,o,bz,bA,bB,bC,aq,bD,ar,bE,g,bF,bG,bH,bI int32
var as,at,bJ,au,bK,bL,av,bM,aw,bN,ax,ay,bO,e,bP,bQ int32
var az,aA,bR,bS,aB,aC,bT,bU,aD,aE,aF,bV int32
var aG,aH,aI int64
if l0==0{goto a
}
aJ= *_i32(a,uint32(l0)+uint32(_consts[168]))
if aJ==0{goto b
}
p=4
e:if p==300{goto f
}
c=p+(l0+49304)
if c==0{goto g
}
aM= *_i32(a,uint32(c)+80)
if aM!=0{goto h
}
i:L= *_i32(a,uint32(c)+68)
if L!=0{goto j
}
k:N= *_i32(a,uint32(c)+72)
if N!=0{goto l
}
m:Fn26182(m,c)
a=m.M
base.MemoryFill(m,c,int32(0),int32(148))
g:p=p+148
goto e
a:return
b:q=24072
n:if q==24200{goto o
}
aF= *_i32(a,uint32(l0+q))
if aF!=0{goto p
}
q:q=q+4
goto n
f:z=l0+49604
if z==0{goto r
}
aK= *_i32(a,uint32(l0)+uint32(_consts[169]))
if aK!=0{goto s
}
t:J= *_i32(a,uint32(l0)+uint32(_consts[171]))
if J!=0{goto u
}
v:K= *_i32(a,uint32(l0)+uint32(_consts[172]))
if K!=0{goto w
}
x:Fn26182(m,z)
a=m.M
base.MemoryFill(m,z,int32(0),int32(148))
r:goto b
s:aL= *_i32(a,uint32(l0)+uint32(_consts[170]))
Fn26114(m,aL)
a=m.M
goto t
u:Fn26177(m,J)
a=m.M
goto v
w:Fn26180(m,K)
a=m.M
goto x
h:aN= *_i32(a,uint32(c)+76)
Fn26114(m,aN)
a=m.M
goto i
j:Fn26177(m,L)
a=m.M
goto k
l:Fn26180(m,N)
a=m.M
goto m
o:h= *_i32(a,uint32(l0)+236)
O=0
if h!=0{goto y
}
z:Q= *_i32(a,uint32(l0)+uint32(_consts[173]))
if Q!=0{goto A
}
B: *_i32(a,uint32(l0)+uint32(_consts[173]))=0
R= *_i32(a,uint32(l0)+uint32(_consts[174]))
if R!=0{goto C
}
D:C=l0+69320
D=l0+69172
r=l0+61792
s=61988
E:if s==69092{goto F
}
ay= *_i32(a,uint32(r))
if ay!=0{goto G
}
H:e=l0+s
if e==0{goto I
}
bP= *_i32(a,uint32(e)+80)
if bP!=0{goto J
}
K:az= *_i32(a,uint32(e)+68)
if az!=0{goto L
}
M:aA= *_i32(a,uint32(e)+72)
if aA!=0{goto N
}
O:Fn26182(m,e)
a=m.M
base.MemoryFill(m,e,int32(0),int32(148))
I:if D==0{goto P
}
bR= *_i32(a,uint32(l0)+uint32(_consts[175]))
if bR!=0{goto Q
}
R:aB= *_i32(a,uint32(l0)+uint32(_consts[177]))
if aB!=0{goto S
}
T:aC= *_i32(a,uint32(l0)+uint32(_consts[178]))
if aC!=0{goto U
}
V:Fn26182(m,D)
a=m.M
base.MemoryFill(m,D,int32(0),int32(148))
P:if C==0{goto W
}
bT= *_i32(a,uint32(l0)+uint32(_consts[179]))
if bT!=0{goto X
}
Y:aD= *_i32(a,uint32(l0)+uint32(_consts[181]))
if aD!=0{goto Z
}
aa:aE= *_i32(a,uint32(l0)+uint32(_consts[182]))
if aE!=0{goto ab
}
ac:Fn26182(m,C)
a=m.M
base.MemoryFill(m,C,int32(0),int32(148))
W: *_i32(a,uint32(r))=0
*_i64(a,uint32(l0)+uint32(_consts[183]))= -1
r=r+4
s=s+148
goto E
y:aO= *_i32(a,uint32(h)+40)
if aO!=0{goto ad
}
ae:Fn38023(m,h)
a=m.M
goto z
ad:A=O
B=O
af:P= *_i32(a,uint32(h)+40)
aP= *_i32(a,uint32(h))
if!(aP<=A){Fn26181(m,P+B)
a=m.M
A=A+1
B=B+176
goto af
}
Fn38023(m,P)
a=m.M
goto ae
A:aQ= *_i32(a,uint32(Q-4))
Fn38023(m,aQ)
a=m.M
goto B
C:aR= *_i32(a,uint32(R-4))
Fn38023(m,aR)
a=m.M
goto D
F:aS= *_i32(a,uint32(l0)+uint32(_consts[184]))
Fn26114(m,aS)
a=m.M
aG=0
*_i64(a,uint32(l0)+uint32(_consts[185]))=aG
*_i64(a,uint32(l0)+uint32(_consts[184]))=aG
Fn29127(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto ag
}
aU=int32(*_u8(a,uint32(l0)+uint32(_consts[186])))
if aU!=0{goto ah
}
i=3
ai:S= *_i32(a,uint32(l0)+uint32(_consts[187]))
j= *_i32(a,uint32(l0)+uint32(_consts[188]))
if S<j{goto aj
}
T=j
ak:U= *_i32(a,uint32(l0)+uint32(_consts[189]))
if U<j{goto al
}
V=j
am:aV=int32(*_u8(a,uint32(l0)+uint32(_consts[190])))
E=j
f=1
an:F= *_i32(a,uint32(l0)+uint32(_consts[191]))
if f<E{goto ao
}
if F!=0{goto ap
}
aq: *_i32(a,uint32(l0)+uint32(_consts[191]))=0
av= *_i32(a,uint32(l0)+uint32(_consts[233]))
if av!=0{goto ar
}
as:aw=0
*_i32(a,uint32(l0)+uint32(_consts[188]))=aw
*_i32(a,uint32(l0)+uint32(_consts[233]))=aw
if l0!=0{goto at
}
au:goto a
ag:return
ah:i=1
goto ai
aj:T=S
goto ak
al:V=U
goto am
c:E=ax
f=f+1
goto an
ao:G=F+f*404
b= *_i32(a,uint32(G)+8)
*_i32(a,uint32(G)+4)=b
if b==0{ax=E
goto c
}
W= *_i32(a,uint32(b)+uint32(_consts[192]))
if W!=0{goto av
}
aw:X= *_i32(a,uint32(b)+uint32(_consts[193]))
if X!=0{goto ax
}
ay:Y= *_i32(a,uint32(b)+uint32(_consts[194]))
if Y!=0{goto az
}
aA:Z= *_i32(a,uint32(b)+uint32(_consts[195]))
if Z!=0{goto aB
}
aC:a0= *_i32(a,uint32(b)+uint32(_consts[196]))
Fn26114(m,a0)
a=m.M
a1= *_i32(a,uint32(b)+uint32(_consts[197]))
Fn26114(m,a1)
a=m.M
a2= *_i32(a,uint32(b)+uint32(_consts[198]))
Fn26114(m,a2)
a=m.M
a3= *_i32(a,uint32(b)+uint32(_consts[199]))
Fn26114(m,a3)
a=m.M
a4= *_i32(a,uint32(b)+uint32(_consts[200]))
Fn26114(m,a4)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[200]))=0
aH=0
*_i64(a,uint32(b)+uint32(_consts[198]))=aH
*_i64(a,uint32(b)+uint32(_consts[196]))=aH
t=153136
aD:if t==153144{goto aE
}
au= *_i32(a,uint32(b+t))
if au!=0{goto aF
}
aG:t=t+4
goto aD
av:aW= *_i32(a,uint32(W-4))
Fn38023(m,aW)
a=m.M
goto aw
ax:aX= *_i32(a,uint32(X-4))
Fn38023(m,aX)
a=m.M
goto ay
az:aY= *_i32(a,uint32(Y-4))
Fn38023(m,aY)
a=m.M
goto aA
aB:aZ= *_i32(a,uint32(Z-4))
Fn38023(m,aZ)
a=m.M
goto aC
aE:aa= *_i32(a,uint32(b)+uint32(_consts[201]))
if aa!=0{goto aH
}
aI:ab= *_i32(a,uint32(b)+uint32(_consts[202]))
if ab!=0{goto aJ
}
aK:a7= *_i32(a,uint32(b)+uint32(_consts[203]))
Fn26114(m,a7)
a=m.M
a8= *_i32(a,uint32(b)+uint32(_consts[204]))
Fn26114(m,a8)
a=m.M
a9= *_i32(a,uint32(b)+uint32(_consts[205]))
Fn26114(m,a9)
a=m.M
ba= *_i32(a,uint32(b)+uint32(_consts[206]))
Fn26114(m,ba)
a=m.M
aI=0
*_i64(a,uint32(b)+uint32(_consts[204]))=aI
*_i64(a,uint32(b)+uint32(_consts[206]))=aI
ac= *_i32(a,uint32(b)+uint32(_consts[207]))
if ac!=0{goto aL
}
aM:u=153072
aN:if u==153080{goto aO
}
as=b+u
at= *_i32(a,uint32(as))
if at!=0{goto aP
}
aQ: *_i32(a,uint32(as))=0
u=u+4
goto aN
aH:a5= *_i32(a,uint32(aa-4))
Fn38023(m,a5)
a=m.M
goto aI
aJ:a6= *_i32(a,uint32(ab-4))
Fn38023(m,a6)
a=m.M
goto aK
aL:bb= *_i32(a,uint32(ac-4))
Fn38023(m,bb)
a=m.M
goto aM
aO:ad= *_i32(a,uint32(b)+uint32(_consts[208]))
if ad!=0{goto aR
}
aS: *_i32(a,uint32(b)+uint32(_consts[208]))=0
ae= *_i32(a,uint32(b)+uint32(_consts[209]))
if ae!=0{goto aT
}
aU: *_i32(a,uint32(b)+uint32(_consts[209]))=0
af= *_i32(a,uint32(b)+uint32(_consts[210]))
if af!=0{goto aV
}
aW:k= *_i32(a,uint32(b)+uint32(_consts[211]))
if k==0{goto d
}
bf= *_i32(a,uint32(k)+312)
Fn26114(m,bf)
a=m.M
ag=0
if ag<i{goto aX
}
ah=ag
aY:d=k+252
H=ah
aZ:if H==0{goto a0
}
l=0
*_i32(a,uint32(d))=l
*_i32(a,uint32(d+24))=l
*_i32(a,uint32(d+12))=l
ak=d+36
bg= *_i32(a,uint32(ak))
Fn26114(m,bg)
a=m.M
*_i32(a,uint32(ak))=l
al=d+48
bh= *_i32(a,uint32(al))
Fn26114(m,bh)
a=m.M
*_i32(a,uint32(al))=l
d=d+4
H=H-1
goto aZ
aR:bc= *_i32(a,uint32(ad-4))
Fn38023(m,bc)
a=m.M
goto aS
aT:bd= *_i32(a,uint32(ae-4))
Fn38023(m,bd)
a=m.M
goto aU
aV:be= *_i32(a,uint32(af-4))
Fn38023(m,be)
a=m.M
goto aW
a1:am=0
*_i32(a,uint32(b)+uint32(_consts[211]))=am
w=am
a2:if w==12{goto a3
}
x=b+153028+w
bi= *_i32(a,uint32(x))
Fn26114(m,bi)
a=m.M
an=x+12
bj= *_i32(a,uint32(an))
Fn26114(m,bj)
a=m.M
ao=x+24
bk= *_i32(a,uint32(ao))
Fn26114(m,bk)
a=m.M
I=0
*_i32(a,uint32(ao))=I
*_i32(a,uint32(an))=I
*_i32(a,uint32(x))=I
w=w+4
goto a2
d:goto a1
aX:ah=i
goto aY
a0:v=244
a4:if v==252{goto a5
}
ai=k+v
aj= *_i32(a,uint32(ai))
if aj!=0{goto a6
}
a7:v=v+4
goto a4
a5:Fn26114(m,k)
a=m.M
goto d
a6:Fn26114(m,aj)
a=m.M
*_i32(a,uint32(ai))=0
goto a7
a3:bl= *_i32(a,uint32(b)+uint32(_consts[212]))
Fn26114(m,bl)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[212]))=0
if f<V{goto a8
}
a9:if f<T{goto ba
}
bb:bw= *_i32(a,uint32(b)+uint32(_consts[222]))
Fn26114(m,bw)
a=m.M
ap=0
*_i32(a,uint32(b)+uint32(_consts[222]))=ap
bx= *_i32(a,uint32(b)+uint32(_consts[223]))
Fn26114(m,bx)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[223]))=ap
by= *_i32(a,uint32(b)+uint32(_consts[224]))
Fn26114(m,by)
a=m.M
o=0
*_i32(a,uint32(b)+uint32(_consts[224]))=o
bz= *_i32(a,uint32(b)+uint32(_consts[225]))
Fn26114(m,bz)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[225]))=o
Fn27594(m,b,i)
a=m.M
bA= *_i32(a,uint32(b)+uint32(_consts[226]))
Fn26114(m,bA)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[226]))=o
bB= *_i32(a,uint32(b)+uint32(_consts[227]))
Fn26114(m,bB)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[227]))=o
bC= *_i32(a,uint32(b)+uint32(_consts[228]))
Fn26114(m,bC)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[228]))=o
aq= *_i32(a,uint32(b)+uint32(_consts[229]))
if aq!=0{goto bc
}
bd: *_i32(a,uint32(b)+uint32(_consts[229]))=0
ar= *_i32(a,uint32(b)+uint32(_consts[230]))
if ar!=0{goto be
}
bf:g=0
*_i32(a,uint32(b)+uint32(_consts[230]))=g
bF= *_i32(a,uint32(b)+uint32(_consts[231]))
Fn27549(m,bF,i,g,g,g)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[231]))=g
bG= *_i32(a,uint32(b)+uint32(_consts[232]))
Fn26114(m,bG)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[232]))=g
if b!=0{goto bg
}
bh: *_i64(a,uint32(G)+4)=0
bI= *_i32(a,uint32(l0)+uint32(_consts[188]))
ax=bI
goto c
a8:if aV!=0{goto bi
}
bj:bn= *_i32(a,uint32(b)+uint32(_consts[214]))
Fn26114(m,bn)
a=m.M
y=0
*_i32(a,uint32(b)+uint32(_consts[214]))=y
bo= *_i32(a,uint32(b)+uint32(_consts[215]))
Fn26114(m,bo)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[215]))=y
bp= *_i32(a,uint32(b)+uint32(_consts[216]))
Fn26114(m,bp)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[216]))=y
bq= *_i32(a,uint32(b)+uint32(_consts[213]))
Fn26114(m,bq)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[213]))=y
goto a9
bi:bm= *_i32(a,uint32(b)+uint32(_consts[213]))
*_i32(a,uint32(b)+uint32(_consts[213]))=bm<<1
goto bj
ba:br= *_i32(a,uint32(b)+uint32(_consts[217]))
Fn26114(m,br)
a=m.M
n=0
*_i32(a,uint32(b)+uint32(_consts[217]))=n
bs= *_i32(a,uint32(b)+uint32(_consts[218]))
Fn26114(m,bs)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[218]))=n
bt= *_i32(a,uint32(b)+uint32(_consts[219]))
Fn26114(m,bt)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[219]))=n
bu= *_i32(a,uint32(b)+uint32(_consts[220]))
Fn26114(m,bu)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[220]))=n
bv= *_i32(a,uint32(b)+uint32(_consts[221]))
Fn26114(m,bv)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[221]))=n
goto bb
bc:bD= *_i32(a,uint32(aq-4))
Fn38023(m,bD)
a=m.M
goto bd
be:bE= *_i32(a,uint32(ar-4))
Fn38023(m,bE)
a=m.M
goto bf
bg:bH= *_i32(a,uint32(b-4))
Fn38023(m,bH)
a=m.M
goto bh
aP:bJ= *_i32(a,uint32(at-4))
Fn38023(m,bJ)
a=m.M
goto aQ
aF:bK= *_i32(a,uint32(au-4))
Fn38023(m,bK)
a=m.M
goto aG
ap:bL= *_i32(a,uint32(F-4))
Fn38023(m,bL)
a=m.M
goto aq
ar:bM= *_i32(a,uint32(av-4))
Fn38023(m,bM)
a=m.M
goto as
at:bN= *_i32(a,uint32(l0-4))
Fn38023(m,bN)
a=m.M
goto au
G:bO= *_i32(a,uint32(ay-4))
Fn38023(m,bO)
a=m.M
goto H
J:bQ= *_i32(a,uint32(e)+76)
Fn26114(m,bQ)
a=m.M
goto K
L:Fn26177(m,az)
a=m.M
goto M
N:Fn26180(m,aA)
a=m.M
goto O
Q:bS= *_i32(a,uint32(l0)+uint32(_consts[176]))
Fn26114(m,bS)
a=m.M
goto R
S:Fn26177(m,aB)
a=m.M
goto T
U:Fn26180(m,aC)
a=m.M
goto V
X:bU= *_i32(a,uint32(l0)+uint32(_consts[180]))
Fn26114(m,bU)
a=m.M
goto Y
Z:Fn26177(m,aD)
a=m.M
goto aa
ab:Fn26180(m,aE)
a=m.M
goto ac
p:bV= *_i32(a,uint32(aF-4))
Fn38023(m,bV)
a=m.M
goto q
}
func Fn30123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){d:=m.M
var h,i,T,U,V,j,W,X,Y,Z,aa,ab,ac,k,u,e int32
var v,a,w,x,y,ad,z,ae,l,n,o,A,af,B,b,C int32
var D,ag,ah,f,g,c,ai,p,aj,ak,al,am,an,ao,q,ap int32
var aq,ar,E,as,r,s,at,au,av,aw,t,ax,ay,az,F,G int32
var aA,aB,aC,aD,aE,aF,aG,H,aH,aI,aJ,aK,aL,aM,aN,aO int32
var I,J,K,aP,aQ,aR,aS,aT,aU,aV,L,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,N,O,a4,a5,a6,a7,a8,a9,ba,P,bb,bc,bd int32
var be,bf,bg,bh,bi,Q,R,S,bj,bk,bl int32
if 3<=l0{h= *(*int32)(unsafe.Add(d,uint32(l2)+4))
i= *(*int32)(unsafe.Add(d,uint32(l2)))
if l4!=0{T=8
U=int32(uint32(h)>>(uint(T)%32))
V=255
j=16711935
W=16
X= -16711936
Y=int32(uint32(i)>>(uint(T)%32))
Z=(Y&V+i&j+Y<<(uint(W)%32))&j|i&X
aa=(U&V+h&j+U<<(uint(W)%32))&j|h&X
}else{Z=i
aa=h
}
ab=2
ac=l1<<(uint(ab)%32)
u=l2+4
v=Z
w=aa
y=l3+1
z=l0-ab
k=u
e=v
a=w
x=y
ad=z
for{ae=k+4
l= *(*int32)(unsafe.Add(d,uint32(ae)))
n= *(*int32)(unsafe.Add(d,uint32(k+ac)))
o= *(*int32)(unsafe.Add(d,uint32(k+(0-ac))))
if l4!=0{A=8
af=int32(uint32(l)>>(uint(A)%32))
B=255
b=16711935
C=16
D= -16711936
ag=int32(uint32(n)>>(uint(A)%32))
ah=int32(uint32(o)>>(uint(A)%32))
f=(ag&B+n&b+ag<<(uint(C)%32))&b|n&D
g=(ah&B+o&b+ah<<(uint(C)%32))&b|o&D
c=(af&B+l&b+af<<(uint(C)%32))&b|l&D
}else{f=n
g=o
c=l
}
ai=24
p=int32(uint32(a)>>(uint(ai)%32))
aj=p-int32(uint32(g)>>(uint(ai)%32))
ak=31
al=aj>>(uint(ak)%32)
am=aj^al-al
an=16
ao=255
q=int32(uint32(a)>>(uint(an)%32))&ao
ap=q-int32(uint32(g)>>(uint(an)%32))&ao
aq=ap>>(uint(ak)%32)
ar=ap^aq-aq
if uint32(ar)<uint32(am){E=am
}else{E=ar
}
as=8
r=255
s=int32(uint32(a)>>(uint(as)%32))&r
at=s-int32(uint32(g)>>(uint(as)%32))&r
au=31
av=at>>(uint(au)%32)
aw=at^av-av
t=a&r
ax=t-g&r
ay=ax>>(uint(au)%32)
az=ax^ay-ay
if uint32(az)<uint32(aw){F=aw
}else{F=az
}
if uint32(F)<uint32(E){G=E
}else{G=F
}
aA=p-int32(uint32(f)>>24)
aB=31
aC=aA>>(uint(aB)%32)
aD=aA^aC-aC
aE=q-int32(uint32(f)>>16)&255
aF=aE>>(uint(aB)%32)
aG=aE^aF-aF
if uint32(aG)<uint32(aD){H=aD
}else{H=aG
}
aH=255
aI=s-int32(uint32(f)>>8)&aH
aJ=31
aK=aI>>(uint(aJ)%32)
aL=aI^aK-aK
aM=t-f&aH
aN=aM>>(uint(aJ)%32)
aO=aM^aN-aN
if uint32(aO)<uint32(aL){I=aL
}else{I=aO
}
if uint32(I)<uint32(H){J=H
}else{J=I
}
if uint32(J)<uint32(G){K=G
}else{K=J
}
aP=p-int32(uint32(e)>>24)
aQ=31
aR=aP>>(uint(aQ)%32)
aS=aP^aR-aR
aT=q-int32(uint32(e)>>16)&255
aU=aT>>(uint(aQ)%32)
aV=aT^aU-aU
if uint32(aV)<uint32(aS){L=aS
}else{L=aV
}
aW=255
aX=s-int32(uint32(e)>>8)&aW
aY=31
aZ=aX>>(uint(aY)%32)
a0=aX^aZ-aZ
a1=t-e&aW
a2=a1>>(uint(aY)%32)
a3=a1^a2-a2
if uint32(a3)<uint32(a0){N=a0
}else{N=a3
}
if uint32(N)<uint32(L){O=L
}else{O=N
}
a4=p-int32(uint32(c)>>24)
a5=31
a6=a4>>(uint(a5)%32)
a7=a4^a6-a6
a8=q-int32(uint32(c)>>16)&255
a9=a8>>(uint(a5)%32)
ba=a8^a9-a9
if uint32(ba)<uint32(a7){P=a7
}else{P=ba
}
bb=255
bc=s-int32(uint32(c)>>8)&bb
bd=31
be=bc>>(uint(bd)%32)
bf=bc^be-be
bg=t-c&bb
bh=bg>>(uint(bd)%32)
bi=bg^bh-bh
if uint32(bi)<uint32(bf){Q=bf
}else{Q=bi
}
if uint32(Q)<uint32(P){R=P
}else{R=Q
}
if uint32(R)<uint32(O){S=O
}else{S=R
}
if uint32(S)<uint32(K){bj=K
}else{bj=S
}
*(*uint8)(unsafe.Add(d,uint32(x)))=uint8(bj)
bk=1
bl=ad-bk
if bl!=0{u=ae
v=a
w=c
y=x+bk
z=bl
k=u
e=v
a=w
x=y
ad=z
continue
}
break
break
}
}else{}
return
}
func Fn30343(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,u,ai,aj,ak,p,v,l,n,al,w,am,x,an,y int32
var ao,c,z,ap,d,A,B,aq,ar,C,as,at,au,D,av,aw int32
var e,E,F,ax,ay,G,az,aA,aB,H,aC,aD,f,I,J,aE int32
var aF,K,aG,aH,aI,L,aJ,aK,g,N,O,aL,P,aM,aN,aO int32
var Q,aP,aQ,h,R,S,aR,aS,T,aT,aU,aV,U,aW,aX,q int32
var i,V,r,aY,W,aZ,a0,X,a1,a2,a3,Y,a4,a5,j,Z int32
var aa,a6,ab,a7,a8,a9,ac,ba,bb,ad,s,k,ae,t,bc,bd int32
var be,af,bf,bg,bh,ag,bi,bj,ah int32
o=0
b= *_i32(a,uint32(l0+l1<<2+72))
if b==o{goto k
}
l:p=o
v=o
m:l=1
n=p+b
al=int32(*_u16(a,uint32(n)))
if 255<uint32(al){goto n
}
w=v
o:am=int32(*_u16(a,uint32(n+2)))
if 255<uint32(am){goto p
}
x=w
q:an=int32(*_u16(a,uint32(n+4)))
if 255<uint32(an){goto r
}
y=x
s:ao=int32(*_u16(a,uint32(n+6)))
if 255<uint32(ao){goto t
}
c=y
u:z=p+8
if z!=128{p=z
v=c
goto m
}
ap= *_i32(a,uint32(b)+128)
if ap==0{goto v
}
w:return c
k:u= *_i32(a,uint32(l0))
*_i32(a,uint32(u)+24)=l1
*_i32(a,uint32(u)+20)=52
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai))
m.T0[aj].(func(*base.Module,int32))(m,l0)
a=m.M
ak=m.ExcPending
if ak==0{goto l
}
a:return 0
n:w=l
goto o
p:x=l
goto q
r:y=l
goto s
t:c=l
goto u
v:d= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(d))
B=1
*_i32(a,uint32(d))=A+B
aq=255
*_u8(a,uint32(A))=uint8(aq)
ar= *_i32(a,uint32(d)+4)
C=ar-B
*_i32(a,uint32(d)+4)=C
if C!=0{goto b
}
as= *_i32(a,uint32(d)+12)
at=m.T0[as].(func(*base.Module,int32)int32)(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto b
}
D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+20)=24
av= *_i32(a,uint32(D))
m.T0[av].(func(*base.Module,int32))(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:e= *_i32(a,uint32(l0)+24)
E= *_i32(a,uint32(e))
F=1
*_i32(a,uint32(e))=E+F
ax=219
*_u8(a,uint32(E))=uint8(ax)
ay= *_i32(a,uint32(e)+4)
G=ay-F
*_i32(a,uint32(e)+4)=G
if G!=0{goto c
}
az= *_i32(a,uint32(e)+12)
aA=m.T0[az].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto c
}
H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+20)=24
aC= *_i32(a,uint32(H))
m.T0[aC].(func(*base.Module,int32))(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c:f= *_i32(a,uint32(l0)+24)
I= *_i32(a,uint32(f))
J=1
*_i32(a,uint32(f))=I+J
aE=0
*_u8(a,uint32(I))=uint8(aE)
aF= *_i32(a,uint32(f)+4)
K=aF-J
*_i32(a,uint32(f)+4)=K
if K!=0{goto d
}
aG= *_i32(a,uint32(f)+12)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto d
}
L= *_i32(a,uint32(l0))
*_i32(a,uint32(L)+20)=24
aJ= *_i32(a,uint32(L))
m.T0[aJ].(func(*base.Module,int32))(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
d:g= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(g))
*_i32(a,uint32(g))=N+1
if c!=0{goto x
}
O=67
y: *_u8(a,uint32(N))=uint8(O)
aL= *_i32(a,uint32(g)+4)
P=aL-1
*_i32(a,uint32(g)+4)=P
if P!=0{goto e
}
aM= *_i32(a,uint32(g)+12)
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto e
}
Q= *_i32(a,uint32(l0))
*_i32(a,uint32(Q)+20)=24
aP= *_i32(a,uint32(Q))
m.T0[aP].(func(*base.Module,int32))(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
e:h= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(h))
S=1
*_i32(a,uint32(h))=R+S
aR=c<<4+l1
*_u8(a,uint32(R))=uint8(aR)
aS= *_i32(a,uint32(h)+4)
T=aS-S
*_i32(a,uint32(h)+4)=T
if T!=0{goto f
}
aT= *_i32(a,uint32(h)+12)
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto f
}
U= *_i32(a,uint32(l0))
*_i32(a,uint32(U)+20)=24
aW= *_i32(a,uint32(U))
m.T0[aW].(func(*base.Module,int32))(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
f:if c!=0{goto z
}
s= -256
A:k= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(k))
t=1
*_i32(a,uint32(k))=ae+t
bc= *_i32(a,uint32(s)+uint32(_consts[234]))
bd=int32(*_u8(a,uint32(b+bc<<(uint(t)%32))))
*_u8(a,uint32(ae))=uint8(bd)
be= *_i32(a,uint32(k)+4)
af=be-t
*_i32(a,uint32(k)+4)=af
if af!=0{goto g
}
bf= *_i32(a,uint32(k)+12)
bg=m.T0[bf].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto g
}
ag= *_i32(a,uint32(l0))
*_i32(a,uint32(ag)+20)=24
bi= *_i32(a,uint32(ag))
m.T0[bi].(func(*base.Module,int32))(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
g:ah=s+4
if ah!=0{s=ah
goto A
}
h: *_i32(a,uint32(b)+128)=1
goto w
x:O= -125
goto y
z:q= -256
B:i= *_i32(a,uint32(l0)+24)
V= *_i32(a,uint32(i))
r=1
*_i32(a,uint32(i))=V+r
aY= *_i32(a,uint32(q)+uint32(_consts[234]))
W=int32(*_u16(a,uint32(b+aY<<(uint(r)%32))))
aZ=int32(uint32(W)>>8)
*_u8(a,uint32(V))=uint8(aZ)
a0= *_i32(a,uint32(i)+4)
X=a0-r
*_i32(a,uint32(i)+4)=X
if X!=0{goto i
}
a1= *_i32(a,uint32(i)+12)
a2=m.T0[a1].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto i
}
Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y)+20)=24
a4= *_i32(a,uint32(Y))
m.T0[a4].(func(*base.Module,int32))(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
i:j= *_i32(a,uint32(l0)+24)
Z= *_i32(a,uint32(j))
aa=1
*_i32(a,uint32(j))=Z+aa
*_u8(a,uint32(Z))=uint8(W)
a6= *_i32(a,uint32(j)+4)
ab=a6-aa
*_i32(a,uint32(j)+4)=ab
if ab!=0{goto j
}
a7= *_i32(a,uint32(j)+12)
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto j
}
ac= *_i32(a,uint32(l0))
*_i32(a,uint32(ac)+20)=24
ba= *_i32(a,uint32(ac))
m.T0[ba].(func(*base.Module,int32))(m,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
j:ad=q+4
if ad!=0{q=ad
goto B
}
goto h
goto h
}
func Fn30387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,aC,aD,aE,L,N,O,P,w,x,Q,R,n,S,aF,y int32
var c,z,T,U,V,W,X,Y,Z,aa,b,ab,A,ac,ad,ae int32
var B,C,af,aG,ag,e,D,E,f,ah,ai,o,aH,aI,aj,aJ int32
var aK,ak,g,al,h,p,am,aL,aM,aN,aO,aP,aQ,aR,an,ao int32
var ap,aq,ar,i,j,k,F,l,as,d,aS,aT,aU,aV,aW,q int32
var G,aX,aY,aZ,a0,a1,a2,a3,a4,H,a5,I,a6,at,J,a7 int32
var a8,au,av,r,s,t,aw,u,a9,ba,bb,ax,bc,v,bd,be int32
var ay,az,bf,bg,bh,bi,aA,bj,aB int32
K=0
aC= *_i32(a,uint32(l1)+28)
aD= *_i32(a,uint32(l0)+332)
aE= *_i32(a,uint32(aD)+20)
if aE!=0{L=K
}else{L=3
}
N=aC<<(uint(L)%32)
O= *_i32(a,uint32(l0)+236)
if O< -1{}else{P=N<<1
w= *_i32(a,uint32(l0)+28)
x=P-w
if x<=0{}else{Q=x&7
R=w-P
n=K
for{S=2
aF= *_i32(a,uint32(l2-4+n<<(uint(S)%32)))
y=aF+w<<1
c=int32(*_u16(a,uint32(y-S)))
if Q!=0{z=y
T=R
U=Q
for{*_u16(a,uint32(z))=uint16(c)
V=1
W=T+V
X=z+2
Y=U-V
if Y!=0{z=X
T=W
U=Y
continue
}
break
break
}
Z=X
aa=0-W
}else{Z=y
aa=x
}
if base.B2i32(4294967288<uint32(R))==0{b=Z
ab=aa+8
for{*_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
A=8
*_u16(a,uint32(b+A))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
ac=ab-A
if A<ac{b=b+16
ab=ac
continue
}
break
break
}
}else{}
if n!=O+1{n=n+1
continue
}
break
break
}
}
}
ad= *_i32(a,uint32(l1)+12)
if 0<ad{ae= *_i32(a,uint32(l0)+192)
B=ae<<4
C=ae*-80+16384
af=N-2
aG= *_i32(a,uint32(l2))
ag=0
e=aG
D=ag
E=ag
for{f=2
ah= *_i32(a,uint32(l3+D<<(uint(f)%32)))
ai=l2+E<<(uint(f)%32)
o= *_i32(a,uint32(ai)+4)
aH=int32(*_i16(a,uint32(o)))
aI=int32(*_i16(a,uint32(e)))
aj=aH+aI
aJ=int32(*_i16(a,uint32(e)+2))
aK=int32(*_i16(a,uint32(o)+2))
ak=E+f
g= *_i32(a,uint32(l2+ak<<(uint(f)%32)))
al=int32(*_i16(a,uint32(g)))
h=4
p= *_i32(a,uint32(ai-h))
am=int32(*_i16(a,uint32(p)))
aL=int32(*_i16(a,uint32(p)+4))
aM=int32(*_i16(a,uint32(g)+4))
aN=int32(*_i16(a,uint32(o)+4))
aO=int32(*_i16(a,uint32(e)+4))
aP=int32(*_i16(a,uint32(g)+2))
aQ=int32(*_i16(a,uint32(p)+2))
aR=int32(uint32((aj+aJ+aK)*C+(al+am+aL+aM+(aN+(aO+(aP+(aQ+(am+aj)+al))))<<1)*B+32768)>>16)
*_u16(a,uint32(ah))=uint16(aR)
an=e+h
ao=ah+f
ap=o+h
aq=g+h
ar=p+h
if af!=0{i=aq
j=an
k=ap
F=ao
l=ar
as=af
for{d=2
aS=int32(*_i16(a,uint32(k+d)))
aT=int32(*_i16(a,uint32(k)))
aU=int32(*_i16(a,uint32(j+d)))
aV=int32(*_i16(a,uint32(j)))
aW=int32(*_i16(a,uint32(i-d)))
q=4
G=l+q
aX=int32(*_i16(a,uint32(G)))
aY=int32(*_i16(a,uint32(l-d)))
aZ=int32(*_i16(a,uint32(k-d)))
a0=int32(*_i16(a,uint32(j-d)))
a1=int32(*_i16(a,uint32(i+d)))
a2=int32(*_i16(a,uint32(i)))
a3=int32(*_i16(a,uint32(l+d)))
a4=int32(*_i16(a,uint32(l)))
H=j+q
a5=int32(*_i16(a,uint32(H)))
I=k+q
a6=int32(*_i16(a,uint32(I)))
at=1
J=i+q
a7=int32(*_i16(a,uint32(J)))
a8=int32(uint32((aS+(aT+(aU+aV)))*C+(aW+(aX+aY+(aZ+(a0+(a1+(a2+(a3+a4)))+a5)+a6)<<(uint(at)%32))+a7)*B+32768)>>16)
*_u16(a,uint32(F))=uint16(a8)
au=F+d
av=as-at
if av!=0{i=J
j=H
k=I
F=au
l=G
as=av
continue
}
break
break
}
r=J
s=H
t=I
aw=au
u=G
}else{r=aq
s=an
t=ap
aw=ao
u=ar
}
a9=int32(*_i16(a,uint32(t)))
ba=int32(*_i16(a,uint32(t)+2))
bb=int32(*_i16(a,uint32(s)+2))
ax=ba+bb
bc=int32(*_i16(a,uint32(s)))
v=2
bd=int32(*_i16(a,uint32(r-v)))
be=int32(*_i16(a,uint32(u-v)))
ay=int32(*_i16(a,uint32(r)+2))
az=int32(*_i16(a,uint32(u)+2))
bf=int32(*_i16(a,uint32(t-v)))
bg=int32(*_i16(a,uint32(s-v)))
bh=int32(*_i16(a,uint32(r)))
bi=int32(*_i16(a,uint32(u)))
aA=1
bj=int32(uint32((a9+(ax+bc))*C+(bd+(be+(ay+az))+(bf+(bg+(bh+(ax+bi+az)+ay)))<<(uint(aA)%32))*B+32768)>>16)
*_u16(a,uint32(aw))=uint16(bj)
aB=D+aA
if aB!=ad{e=g
D=aB
E=ak
continue
}
break
break
}
}else{}
return
}
func Fn30392(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,aC,aD,aE,L,N,O,P,w,x,Q,R,n,S,aF,y int32
var c,z,T,U,V,W,X,Y,Z,aa,b,ab,A,ac,ad,ae int32
var B,C,af,aG,ag,e,D,E,f,ah,ai,o,aH,aI,aj,aJ int32
var aK,ak,g,al,h,p,am,aL,aM,aN,aO,aP,aQ,aR,an,ao int32
var ap,aq,ar,i,j,k,F,l,as,d,aS,aT,aU,aV,aW,q int32
var G,aX,aY,aZ,a0,a1,a2,a3,a4,H,a5,I,a6,at,J,a7 int32
var a8,au,av,r,s,t,aw,u,a9,ba,bb,ax,bc,v,bd,be int32
var ay,az,bf,bg,bh,bi,aA,bj,aB int32
K=0
aC= *_i32(a,uint32(l1)+28)
aD= *_i32(a,uint32(l0)+332)
aE= *_i32(a,uint32(aD)+20)
if aE!=0{L=K
}else{L=3
}
N=aC<<(uint(L)%32)
O= *_i32(a,uint32(l0)+236)
if O< -1{}else{P=N<<1
w= *_i32(a,uint32(l0)+28)
x=P-w
if x<=0{}else{Q=x&7
R=w-P
n=K
for{S=2
aF= *_i32(a,uint32(l2-4+n<<(uint(S)%32)))
y=aF+w<<1
c=int32(*_u16(a,uint32(y-S)))
if Q!=0{z=y
T=R
U=Q
for{*_u16(a,uint32(z))=uint16(c)
V=1
W=T+V
X=z+2
Y=U-V
if Y!=0{z=X
T=W
U=Y
continue
}
break
break
}
Z=X
aa=0-W
}else{Z=y
aa=x
}
if base.B2i32(4294967288<uint32(R))==0{b=Z
ab=aa+8
for{*_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
A=8
*_u16(a,uint32(b+A))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
ac=ab-A
if A<ac{b=b+16
ab=ac
continue
}
break
break
}
}else{}
if n!=O+1{n=n+1
continue
}
break
break
}
}
}
ad= *_i32(a,uint32(l1)+12)
if 0<ad{ae= *_i32(a,uint32(l0)+192)
B=ae<<4
C=ae*-80+16384
af=N-2
aG= *_i32(a,uint32(l2))
ag=0
e=aG
D=ag
E=ag
for{f=2
ah= *_i32(a,uint32(l3+D<<(uint(f)%32)))
ai=l2+E<<(uint(f)%32)
o= *_i32(a,uint32(ai)+4)
aH=int32(*_u16(a,uint32(o)))
aI=int32(*_u16(a,uint32(e)))
aj=aH+aI
aJ=int32(*_u16(a,uint32(e)+2))
aK=int32(*_u16(a,uint32(o)+2))
ak=E+f
g= *_i32(a,uint32(l2+ak<<(uint(f)%32)))
al=int32(*_u16(a,uint32(g)))
h=4
p= *_i32(a,uint32(ai-h))
am=int32(*_u16(a,uint32(p)))
aL=int32(*_u16(a,uint32(p)+4))
aM=int32(*_u16(a,uint32(g)+4))
aN=int32(*_u16(a,uint32(o)+4))
aO=int32(*_u16(a,uint32(e)+4))
aP=int32(*_u16(a,uint32(g)+2))
aQ=int32(*_u16(a,uint32(p)+2))
aR=int32(uint32((aj+aJ+aK)*C+(al+am+aL+aM+(aN+(aO+(aP+(aQ+(am+aj)+al))))<<1)*B+32768)>>16)
*_u16(a,uint32(ah))=uint16(aR)
an=e+h
ao=ah+f
ap=o+h
aq=g+h
ar=p+h
if af!=0{i=aq
j=an
k=ap
F=ao
l=ar
as=af
for{d=2
aS=int32(*_u16(a,uint32(k+d)))
aT=int32(*_u16(a,uint32(k)))
aU=int32(*_u16(a,uint32(j+d)))
aV=int32(*_u16(a,uint32(j)))
aW=int32(*_u16(a,uint32(i-d)))
q=4
G=l+q
aX=int32(*_u16(a,uint32(G)))
aY=int32(*_u16(a,uint32(l-d)))
aZ=int32(*_u16(a,uint32(k-d)))
a0=int32(*_u16(a,uint32(j-d)))
a1=int32(*_u16(a,uint32(i+d)))
a2=int32(*_u16(a,uint32(i)))
a3=int32(*_u16(a,uint32(l+d)))
a4=int32(*_u16(a,uint32(l)))
H=j+q
a5=int32(*_u16(a,uint32(H)))
I=k+q
a6=int32(*_u16(a,uint32(I)))
at=1
J=i+q
a7=int32(*_u16(a,uint32(J)))
a8=int32(uint32((aS+(aT+(aU+aV)))*C+(aW+(aX+aY+(aZ+(a0+(a1+(a2+(a3+a4)))+a5)+a6)<<(uint(at)%32))+a7)*B+32768)>>16)
*_u16(a,uint32(F))=uint16(a8)
au=F+d
av=as-at
if av!=0{i=J
j=H
k=I
F=au
l=G
as=av
continue
}
break
break
}
r=J
s=H
t=I
aw=au
u=G
}else{r=aq
s=an
t=ap
aw=ao
u=ar
}
a9=int32(*_u16(a,uint32(t)))
ba=int32(*_u16(a,uint32(t)+2))
bb=int32(*_u16(a,uint32(s)+2))
ax=ba+bb
bc=int32(*_u16(a,uint32(s)))
v=2
bd=int32(*_u16(a,uint32(r-v)))
be=int32(*_u16(a,uint32(u-v)))
ay=int32(*_u16(a,uint32(r)+2))
az=int32(*_u16(a,uint32(u)+2))
bf=int32(*_u16(a,uint32(t-v)))
bg=int32(*_u16(a,uint32(s-v)))
bh=int32(*_u16(a,uint32(r)))
bi=int32(*_u16(a,uint32(u)))
aA=1
bj=int32(uint32((a9+(ax+bc))*C+(bd+(be+(ay+az))+(bf+(bg+(bh+(ax+bi+az)+ay)))<<(uint(aA)%32))*B+32768)>>16)
*_u16(a,uint32(aw))=uint16(bj)
aB=D+aA
if aB!=ad{e=g
D=aB
E=ak
continue
}
break
break
}
}else{}
return
}
func Fn30517(m*base.Module,l0 int32)int32{a:=m.M
var I,aq,ar,as,k,g,at,J,l,K,au,av,L,aw,ax,ay int32
var az,aA,N,aB,O,P,aC,aD,e,Q,q,h,r,n,s,R int32
var aE,o,S,T,i,t,U,V,W,f,aF,u,v,X,Y,j int32
var w,x,aG,Z,y,z,aa,ab,A,ac,B,b,c,ad,ae,af int32
var ag,C,ah,ai,aH,aI,aJ,aK,aL,aM,aj,ak,aN,D,al,am int32
var an,d,E,aO,F,ao,p,aP,ap,aQ,aR,aS,aT,aU,G,H int32
I=0
aq=m.G0
ar=m.G4
if aq-ar<65536{goto e
}
as=m.G0
k=as-16
m.G0=k
g= *_i32(a,uint32(l0)+428)
at= *_i32(a,uint32(l0)+328)
if 0<at{goto f
}
g:O= *_i32(a,uint32(g)+44)
P= *_i32(a,uint32(g)+48)
if O<P{goto h
}
d=l0
E=k
i:aO= *_i32(a,uint32(d)+148)
F=aO+1
*_i32(a,uint32(d)+148)=F
ao= *_i32(a,uint32(d)+320)
if uint32(F)<uint32(ao){goto j
}
aS= *_i32(a,uint32(d)+436)
aT= *_i32(a,uint32(aS)+12)
m.T0[aT].(func(*base.Module,int32))(m,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
G=E
H=4
b:m.G0=G+16
return H
e:base.Wasm_trap_unreachable()
for{}
f:J=I
l=I
k:K= *_i32(a,uint32(l0+l+332))
au= *_i32(a,uint32(K)+4)
av= *_i32(a,uint32(g+96+au<<2))
L= *_i32(a,uint32(K)+12)
aw= *_i32(a,uint32(l0)+148)
ax= *_i32(a,uint32(l0)+4)
ay= *_i32(a,uint32(ax)+32)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,av,L*aw,L,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l+k))=az
N=J+1
aB= *_i32(a,uint32(l0)+328)
if N<aB{J=N
l=l+4
goto k
}
goto g
a:return 0
h:aC= *_i32(a,uint32(l0)+348)
aD= *_i32(a,uint32(g)+40)
e=l0
Q=P
q=aC
h=g
r=aD
n=O
s=k
R=g+52
aE=l0+332
l:if uint32(r)<uint32(q){goto m
}
D=Q
al=q
n:am=0
*_i32(a,uint32(h)+40)=am
an=n+1
if an<D{Q=D
q=al
r=am
n=an
goto l
}
d=e
E=s
goto i
m:o=r
o:S= *_i32(a,uint32(e)+328)
if 0<S{goto p
}
q:ai= *_i32(a,uint32(e)+444)
aH= *_i32(a,uint32(ai)+16)
if aH==0{goto r
}
s:aK= *_i32(a,uint32(ai)+4)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,e,R)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto t
}
aj=o+1
ak= *_i32(a,uint32(e)+348)
if uint32(aj)<uint32(ak){o=aj
goto o
}
aN= *_i32(a,uint32(h)+48)
D=aN
al=ak
goto n
p:T=0
i=T
t=T
u:U=t<<2
V= *_i32(a,uint32(aE+U))
W= *_i32(a,uint32(V)+56)
if W<=0{C=i
goto c
}
f= *_i32(a,uint32(V)+52)
if f<=0{C=i
goto c
}
aF= *_i32(a,uint32(U+s))
u=2
v=0
X=7
Y=f&X
j=i
w=v
x=R+i<<(uint(u)%32)
v:aG= *_i32(a,uint32(aF+n<<(uint(u)%32)+w<<2))
Z=aG+o*f<<(uint(X)%32)
if Y!=0{goto w
}
ac=Z
B=j
x:if base.B2i32(uint32(f)<8)==0{goto y
}
z:af=j+f
ag=w+1
if ag!=W{j=af
w=ag
x=x+f<<(uint(u)%32)
goto v
}
C=af
c:ah=t+1
if ah!=S{i=C
t=ah
goto u
}
goto q
w:y=x
z=Z
aa=0
A: *_i32(a,uint32(y))=z
ab=z+128
A=aa-1
if v-Y!=A{y=y+4
z=ab
aa=A
goto A
}
ac=ab
B=j-A
goto x
y:b=h+B<<2
c=ac
ad=B+(v-f)
B: *_i32(a,uint32(b+80))=c+896
*_i32(a,uint32(b+76))=c+768
*_i32(a,uint32(b+72))=c+640
*_i32(a,uint32(b+68))=c+512
*_i32(a,uint32(b- -64))=c+384
*_i32(a,uint32(b+60))=c+256
*_i32(a,uint32(b+56))=c+128
*_i32(a,uint32(b+52))=c
ae=ad+8
if j!=ae{b=b+32
c=c+1024
ad=ae
goto B
}
goto z
r:aI= *_i32(a,uint32(e)+420)
aJ= *_i32(a,uint32(e)+148)
*_i32(a,uint32(aI)+108)=aJ
goto s
t: *_i32(a,uint32(h)+40)=o
*_i32(a,uint32(h)+44)=n
G=s
H=0
goto b
j:p= *_i32(a,uint32(d)+428)
aP= *_i32(a,uint32(d)+328)
if 2<=aP{goto C
}
ap= *_i32(a,uint32(d)+332)
if uint32(F)<uint32(ao-1){goto D
}
aR= *_i32(a,uint32(ap)+72)
*_i32(a,uint32(p)+48)=aR
d: *_i64(a,uint32(p)+40)=0
G=E
H=3
goto b
C: *_i32(a,uint32(p)+48)=1
goto d
D:aQ= *_i32(a,uint32(ap)+12)
*_i32(a,uint32(p)+48)=aQ
goto d
}
func Fn30575(m*base.Module,l0 int32){a:=m.M
var Y,Z,aa,i,b,ab,r,c,s,t,u,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,j,am,k,l,n,an,ao,v,ap,aq,ar int32
var as,w,o,d,x,at,au,y,z,A,p,B,q,e,f,av int32
var C,D,E,F,aw,ax,ay,az,aA,aB,G,H,I,J,aC,K int32
var L,g,N,aD,O,P,aE,aF,Q,aG,h,R,aH,aI,S,aJ int32
var T,aK,U,V,aL,W,aM,aN int32
var X int64
Y=m.G0
Z=m.G4
if Y-Z<65536{goto e
}
aa=m.G0
m.G0=aa-32
i= *_i32(a,uint32(l0)+404)
b= *_i32(a,uint32(l0)+400)
if b!=0{goto f
}
r=base.B2i32(i!=0)
g:c= *_i32(a,uint32(l0)+444)
s= *_i32(a,uint32(l0)+412)
if 13<s{goto c
}
t= *_i32(a,uint32(l0)+408)
if base.B2i32(t!=0)&base.B2i32(s!=t-1)!=0{goto c
}
if r==0{goto h
}
c:u= *_i32(a,uint32(l0))
*_i32(a,uint32(u)+24)=b
*_i32(a,uint32(u)+20)=16
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(ac)+28)=ad
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(l0)+408)
*_i32(a,uint32(ae)+32)=af
ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(ag)+36)=ah
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai))
m.T0[aj].(func(*base.Module,int32))(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h:al= *_i32(a,uint32(l0)+328)
if 0<al{goto i
}
if b!=0{goto j
}
U=19523
k:if b!=0{goto l
}
V=19525
m:aL= *_i32(a,uint32(l0)+408)
if aL!=0{goto n
}
W=V
o: *_i32(a,uint32(c)+4)=W
b:X=0
*_i64(a,uint32(c)+24)=X
*_i64(a,uint32(c)+16)=X
aM= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(c)+48)=aM
aN=m.G0
m.G0=aN+32
return
e:base.Wasm_trap_unreachable()
for{}
f:ab= *_i32(a,uint32(l0)+328)
r=base.B2i32(i<b)|base.B2i32(63<i)|base.B2i32(ab!=1)
goto g
a:return
i:j=0
p:am= *_i32(a,uint32(l0+332+j<<2))
k= *_i32(a,uint32(am)+4)
l=k<<8
n= *_i32(a,uint32(l0)+160)
an= *_i32(a,uint32(l0)+36)
if b==0{goto d
}
ao= *_i32(a,uint32(l+n))
if 0<=ao{goto d
}
v= *_i32(a,uint32(l0))
*_i32(a,uint32(v)+24)=k
*_i32(a,uint32(v)+20)=115
ap= *_i32(a,uint32(l0))
*_i32(a,uint32(ap)+28)=0
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+4)
m.T0[ar].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d:w= *_i32(a,uint32(l0)+400)
if 0<w{goto q
}
o=w
r:d=n+(l+o<<2)
x=o-1
s:at= *_i32(a,uint32(l0)+144)
if 2<=at{goto t
}
y=0
u: *_i32(a,uint32(d+an<<8))=y
z=x+1
A=9
p= *_i32(a,uint32(l0)+404)
if p<=A{goto v
}
B=p
w:if z<B{d=d+4
x=z
goto s
}
q= *_i32(a,uint32(l0)+400)
if q<=p{goto x
}
y:G=j+1
H= *_i32(a,uint32(l0)+328)
if G<H{j=G
goto p
}
if b!=0{goto z
}
I=19523
A:if b!=0{goto B
}
J=19525
C:aC= *_i32(a,uint32(l0)+408)
if aC!=0{goto D
}
K=J
E: *_i32(a,uint32(c)+4)=K
if H<=0{goto b
}
L=c+52
if b!=0{goto F
}
h=332
R=0
G:aH= *_i32(a,uint32(l0)+408)
if aH==0{goto H
}
I: *_i32(a,uint32(h+c-300))=0
T=R+1
aK= *_i32(a,uint32(l0)+328)
if T<aK{h=h+4
R=T
goto G
}
goto b
q:o=1
goto r
t:au= *_i32(a,uint32(d))
y=au
goto u
v:B=A
goto w
x:e=n+(l+q<<2)
f=q
J:av= *_i32(a,uint32(l0)+408)
C= *_i32(a,uint32(e))
D=0
if D<C{goto K
}
E=D
L:if av!=E{goto M
}
N:aA= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(e))=aA
aB= *_i32(a,uint32(l0)+404)
if f<aB{e=e+4
f=f+1
goto J
}
goto y
K:E=C
goto L
M:F= *_i32(a,uint32(l0))
*_i32(a,uint32(F)+24)=k
*_i32(a,uint32(F)+20)=115
aw= *_i32(a,uint32(l0))
*_i32(a,uint32(aw)+28)=f
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+4)
m.T0[ay].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto N
z:I=19522
goto A
B:J=19524
goto C
D:K=I
goto E
F:g=332
N=0
O:aD= *_i32(a,uint32(l0+g))
O= *_i32(a,uint32(aD)+24)
P=L+O<<2
Fn30497(m,l0,0,O,P)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(g+c-300))=0
aF= *_i32(a,uint32(P))
*_i32(a,uint32(c)+68)=aF
Q=N+1
aG= *_i32(a,uint32(l0)+328)
if Q<aG{g=g+4
N=Q
goto O
}
goto b
H:aI= *_i32(a,uint32(l0+h))
S= *_i32(a,uint32(aI)+20)
Fn30497(m,l0,1,S,L+S<<2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto I
j:U=19522
goto k
l:V=19524
goto m
n:W=U
goto o
}
func Fn30696(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var I,b,j,q,r,s,aF,aG,aH,t,aI,J,u,K,L,N int32
var aJ,aK,aL,O,P,Q,v,R,S,T,U,c,e,f,w,V int32
var W,X,Y,Z,aa,ab,ac,ad,ae,g,aM,k,h,i,aN,d int32
var aO,af,ag,ah,aP,ai,aQ,aR,aS,x,aj,aT,aU,aV,ak,al int32
var am,an,aW,ao,y,ap,z,aX,l,A,aY,n,aZ,o,B,C int32
var aq,ar,as,at,au,p,D,av,E,F,aw,ax,ay,az,aA,G int32
var aB,H,aC,aD int32
var aE int64
I=0
if I<l3{goto a
}
b:return
c:p= *_i32(a,uint32(b)+40)
if l3!=1{goto d
}
G=p
e:aB= *_i32(a,uint32(b)+36)
if G!=0{goto f
}
H=aB
g:aC=0
*_i32(a,uint32(H)+8)=aC
*_i64(a,uint32(H))=0
aD=base.B2i32(G==aC)
h: *_i32(a,uint32(b)+40)=aD
return
a:b= *_i32(a,uint32(l0)+460)
j= *_i32(a,uint32(l0)+112)
q=j*12
if j==0{goto c
}
r= *_i32(a,uint32(l0)+324)
s= *_i32(a,uint32(l0)+136)
aF= *_i32(a,uint32(s)+8)
aG= *_i32(a,uint32(s)+4)
aH= *_i32(a,uint32(s))
t= *_i32(a,uint32(b)+44)
aI= *_i32(a,uint32(b)+28)
J=j-1
u=I
i:K=u<<2
L= *_i32(a,uint32(l2+K))
N= *_i32(a,uint32(l1+K))
aJ= *_i32(a,uint32(b)+40)
if aJ!=0{goto j
}
aL= *_i32(a,uint32(b)+36)
O=1
P=N
Q=aL
v=3
R=O
S=L
T=O
k: *_i32(a,uint32(b)+40)=R
U=1
c=0
e=P
f=Q
w=S
V=c
W=c
X=c
Y=c
Z=c
aa=c
ab=c
ac=c
ad=c
ae=j
l:g=f+v<<2
aM= *_i32(a,uint32(g))
k=8
h=4
i=2
aN= *_i32(a,uint32(t+(V+aM+k)>>(uint(h)%32)<<(uint(i)%32)))
d=1
aO=int32(*_i16(a,uint32(e)))
af=int32(*_i16(a,uint32(r+aN<<(uint(d)%32)+aO<<(uint(d)%32))))
ag=7
ah=af>>(uint(ag)%32)
aP= *_i32(a,uint32(aI+ah<<(uint(i)%32)))
ai=g+h
aQ= *_i32(a,uint32(ai))
aR= *_i32(a,uint32(t+(W+aQ+k)>>(uint(h)%32)<<(uint(i)%32)))
aS=int32(*_i16(a,uint32(e+i)))
x=int32(*_i16(a,uint32(r+aR<<(uint(d)%32)+aS<<(uint(d)%32))))
aj=g+k
aT= *_i32(a,uint32(aj))
aU= *_i32(a,uint32(t+(X+aT+k)>>(uint(h)%32)<<(uint(i)%32)))
aV=int32(*_i16(a,uint32(e+h)))
ak=int32(*_i16(a,uint32(r+aU<<(uint(d)%32)+aV<<(uint(d)%32))))
al=ak>>(uint(ag)%32)
am=aP+x&-64+al<<(uint(d)%32)
an=int32(*_u16(a,uint32(am)))
if an!=0{goto m
}
Fn30700(m,l0,ah,x>>6,al)
a=m.M
aW=int32(*_u16(a,uint32(am)))
ao=aW
n:y=1
ap=ao&65535-y
*_u16(a,uint32(w))=uint16(ap)
z=ap<<(uint(y)%32)
aX=int32(*_i16(a,uint32(aF+z)))
l=ak-aX
A=3
*_i32(a,uint32(f+8))=l*A+aa
aY=int32(*_i16(a,uint32(z+aG)))
n=x-aY
*_i32(a,uint32(f+4))=n*A+Z
aZ=int32(*_i16(a,uint32(z+aH)))
o=af-aZ
*_i32(a,uint32(f))=o*A+Y
B=7
C=5
aq=l*C+ad
ar=n*C+ac
as=o*C+ab
at=ae-y
if at!=0{e=e+v<<(uint(U)%32)
f=g
w=w+T<<(uint(U)%32)
V=o*B
W=n*B
X=l*B
Y=as
Z=ar
aa=aq
ab=o
ac=n
ad=l
ae=at
goto l
}
*_i32(a,uint32(g))=as
*_i32(a,uint32(aj))=aq
*_i32(a,uint32(ai))=ar
au=u+1
if au!=l3{u=au
goto i
}
goto b
j:aK= *_i32(a,uint32(b)+36)
P=N+J*6
Q=aK+q+12
v= -3
R=0
S=L+J<<1
T= -1
goto k
m:ao=an
goto n
d:D= *_i32(a,uint32(b)+36)
av=D+q+12
if p!=0{goto o
}
E=av
p:if p!=0{goto q
}
F=D
r:aw=l3&2147483646
s:ax=0
*_i32(a,uint32(F)+8)=ax
aE=0
*_i64(a,uint32(F))=aE
*_i32(a,uint32(E)+8)=ax
*_i64(a,uint32(E))=aE
ay=aw-2
if ay!=0{aw=ay
goto s
}
az=0
aA=base.B2i32(p!=az)
if l3&1==az{aD=aA
goto h
}
G=aA
goto e
o:E=D
goto p
q:F=av
goto r
f:H=aB+q+12
goto g
}
func Fn31095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,ap,b,h,c,aq,L,N,O,P,ar,as,at,au,av,Q int32
var aw,d,R,ax,i,r,s,j,x,ay,az,aA,S,t,y,aB int32
var aC,T,z,A,aD,U,B,C,D,V,W,X,aE,aF,aG,aH int32
var E,Y,F,aI,Z,e,aJ,aa,ab,ac,aK,aL,f,G,ad,ae int32
var af,k,l,ag,H,n,aM,aN,I,ah,ai,o,aj,u,ak,al int32
var am,aO,aP,aQ,an,aR,v,J,ao,w,K,aS,aT,g,aU,aV int32
var p int32
q=0
ap=m.G0
b=ap-16
m.G0=b
*_i32(a,uint32(l1))=q
*_i32(a,uint32(b)+8)=q
h= *_i32(a,uint32(l0))
c= *_i32(a,uint32(h)+28)
aq= *_i32(a,uint32(l0)+28)
if aq!=0{goto f
}
*_i32(a,uint32(b)+12)=0
L= *_i32(a,uint32(l0)+12)
if L!=0{goto i
}
j: *_i32(a,uint32(b)+8)=0
f:Y=0
F= *_i32(a,uint32(l0)+12)
if F==Y{p=Y
goto c
}
aI= *_i32(a,uint32(l0)+24)
Z=0
e=Fn30786(m,c,4,Z,F+1,Z,b+8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aa= *_i32(a,uint32(b)+8)
if aa!=0{g=aa
goto e
}
ab=F+aI
if l2!=0{goto k
}
f=q
l:G= *_i32(a,uint32(l0)+32)
if l2!=0{goto m
}
ad=G
n: *_i32(a,uint32(e))=ad
ae= *_i32(a,uint32(l0)+12)
if ae!=0{goto o
}
p: *_i32(a,uint32(l1))=e
if l2!=0{goto q
}
r:if l3==0{w=f
goto g
}
*_i32(a,uint32(l3))=ab
w=f
g:K= *_i32(a,uint32(b)+8)
if K==0{g=K
goto e
}
if w==0{g=K
goto e
}
Fn30730(m,c,w)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(b)+8)
g=aT
e:if g==0{p=g
goto c
}
if e==0{p=g
goto c
}
Fn30730(m,c,e)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b)+8)
p=aV
c:m.G0=b+16
return p
d:aG= *_i32(a,uint32(l0)+28)
Fn30730(m,c,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
E= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=E
if E!=0{p=E
goto c
}
goto f
i:N=int32(*_u8(a,uint32(l0)+16))
O=0
P=L+1
ar=Fn30786(m,c,4,O,P,O,b+12)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l0)+28)=ar
at= *_i32(a,uint32(b)+12)
if at!=0{goto d
}
au= *_i32(a,uint32(l0)+8)
av= *_i32(a,uint32(l0)+4)
Q=Fn30803(m,h,au+av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+12)=Q
if Q!=0{goto d
}
d=P*N
R=Fn30819(m,h,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+12)=R
if R!=0{goto d
}
i= *_i32(a,uint32(h)+32)
r=i+d
s= *_i32(a,uint32(l0)+28)
switch N-1{case 0:goto s
case 1:goto t
case 2:goto u
default:}
if d==0{goto b
}
B=i
C=s
v:D= *_i32(a,uint32(B))
V=8
*_i32(a,uint32(C))=int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(D,V)
W=4
X=B+W
if uint32(X)<uint32(r){B=X
C=C+W
goto v
}
b:Fn30821(m,h)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+12)
if aF!=0{goto d
}
goto j
a:return 0
s:if d==0{goto b
}
z=i
A=s
w:aD=int32(*_u8(a,uint32(z)))
*_i32(a,uint32(A))=aD
U=z+1
if uint32(U)<uint32(r){z=U
A=A+4
goto w
}
goto b
t:if d==0{goto b
}
t=i
y=s
x:aB=int32(*_u8(a,uint32(t+1)))
aC=int32(*_u8(a,uint32(t)))
*_i32(a,uint32(y))=aB|aC<<8
T=t+2
if uint32(T)<uint32(r){t=T
y=y+4
goto x
}
goto b
u:if d==0{goto b
}
j=i
x=s
y:ay=int32(*_u8(a,uint32(j+2)))
az=int32(*_u8(a,uint32(j+1)))
aA=int32(*_u8(a,uint32(j)))
*_i32(a,uint32(x))=ay|(az<<8|aA<<16)
S=j+3
if uint32(S)<uint32(r){j=S
x=x+4
goto y
}
goto b
k:ac=Fn30728(m,c,ab,b+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+8)
if aL!=0{w=ac
goto g
}
f=ac
goto l
m:ad=f
goto n
o:af=0
k=af
l=af
ag=1
H=ae
n=q
z:aM= *_i32(a,uint32(l0)+28)
aN= *_i32(a,uint32(aM+l+4))
I=aN-1
if uint32(k)<=uint32(I){goto A
}
o=k
B:if l2==0{goto C
}
aj=l+e
u=aj+4
ak=o+f+n
*_i32(a,uint32(u))=ak
if o==k{v=H
J=n
goto h
}
al= *_i32(a,uint32(aj))
am=ak-al
if am!=0{goto D
}
E:aO= *_i32(a,uint32(u))
aP=0
*_u8(a,uint32(aO))=uint8(aP)
aQ= *_i32(a,uint32(u))
an=1
*_i32(a,uint32(u))=aQ+an
aR= *_i32(a,uint32(l0)+12)
v=aR
J=n+an
h:ao=ag+1
if uint32(ao)<=uint32(v){k=o
l=l+4
ag=ao
H=v
n=J
goto z
}
goto p
A:ah= *_i32(a,uint32(l0)+24)
if uint32(I)<uint32(ah){goto F
}
ai=ah
G:o=ai
goto B
F:ai=I
goto G
C: *_i32(a,uint32(l+e+4))=o+G
v=H
J=n
goto h
D:base.MemoryCopy(m,al,k+G,am)
goto E
q: *_i32(a,uint32(l2))=f
goto r
}
func Fn33148(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,aw,c,ax,ay,H,k,az,aA,aB,h,I,y,J,aC,f int32
var l,n,o,d,K,p,L,aD,N,O,P,q,z,A,Q,r int32
var s,R,aE,S,aF,T,aG,B,U,C,V,W,t,u,X,i int32
var D,Y,Z,v,aa,ab,ac,ad,b,e,ae,aH,af,aI,ag,aJ int32
var ah,aK,ai,aL,aj,aM,ak,aN,al,g,am,w,an,ao,aO,E int32
var F,aP,ap,aQ,aR,aS,x,aq,ar,G,as,at,au,av,aT,aU int32
var aV,aW int32
_=aV
j=0
aw=m.G0
c=aw-288
m.G0=c
ax= *_i32(a,uint32(l4))
if j<ax{goto c
}
switch l3{case 0:goto d
case 1:goto g
default:}
h:k=Fn35894(m,c+268,l4)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn33048(m,l1,l2,l3,0,k,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l4))
if 0<aB{goto b
}
h= *_i32(a,uint32(k)+4)
if h==0{goto i
}
y= *_i32(a,uint32(k)+16)
J=2
aC=int32(*_u16(a,uint32(y+h<<(uint(J)%32)-J)))
*_i32(a,uint32(l0)+28)=aC<<16
if h<=0{goto j
}
f=j
l= -1
n=j
k:o= *_i32(a,uint32(y+n<<2))
d=int32(uint32(o)>>24)
if d<=f{C=f
goto e
}
K=(d-f)&3
if K!=0{goto l
}
q=f
m:if 4294967292<uint32(f-d){C=d
goto e
}
z=c
A=o
Q=d
n:r=q+z
s=q+A
*_u8(a,uint32(r))=uint8(s)
R=3
aE=s+R
*_u8(a,uint32(r+R))=uint8(aE)
S=2
aF=s+S
*_u8(a,uint32(r+S))=uint8(aF)
T=1
aG=s+T
*_u8(a,uint32(r+T))=uint8(aG)
B=4
U=Q-B
if q!=U{z=z+B
A=A+B
Q=U
goto n
}
C=d
e:if o&16711680!=0{goto o
}
t=C
u=l
p:X=n+1
if X!=h{f=t
l=u
n=X
goto k
}
if 255<uint32(t){g=u
goto f
}
i=t
D=u
q:Y=(0-i)&7
if Y!=0{goto r
}
ad=i
s:if uint32(i^255)<7{g=D
goto f
}
b=ad
t:e=b+c
*_u8(a,uint32(e))=uint8(b)
ae=7
aH=b+ae
*_u8(a,uint32(e+ae))=uint8(aH)
af=6
aI=b+af
*_u8(a,uint32(e+af))=uint8(aI)
ag=5
aJ=b+ag
*_u8(a,uint32(e+ag))=uint8(aJ)
ah=4
aK=b+ah
*_u8(a,uint32(e+ah))=uint8(aK)
ai=3
aL=b+ai
*_u8(a,uint32(e+ai))=uint8(aL)
aj=2
aM=b+aj
*_u8(a,uint32(e+aj))=uint8(aM)
ak=1
aN=b+ak
*_u8(a,uint32(e+ak))=uint8(aN)
al=b+8
if al!=256{b=al
goto t
}
g=D
f:am=0
if am<=g{goto u
}
w=am
v:an=w+l3
ao= *_i32(a,uint32(l0)+48)
if an<=ao{goto w
}
E=(an+3)& -4
F=Fn34278(m,E<<2+256)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if F==0{goto x
}
aQ= *_i32(a,uint32(l0)+48)
if aQ!=0{goto y
}
z: *_i32(a,uint32(l0)+48)=E
*_i32(a,uint32(l0)+40)=F
x=F
aq=E
A:ar=2
base.MemoryCopy(m,x+aq<<(uint(ar)%32),c,int32(256))
G=l3<<(uint(ar)%32)
if G!=0{goto B
}
C:as=x+G
at=w<<2
if at!=0{goto D
}
E: *_i32(a,uint32(l0)+44)=l3
*_i32(a,uint32(l0)+36)=w
*_i32(a,uint32(l0)+32)=as
aT= *_i32(a,uint32(l0)+40)
aU= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+24)=aT+aU<<2
b:aV=Fn35896(m,k)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:m.G0=c+288
return
d:H=0
*_i32(a,uint32(l0)+44)=H
*_i32(a,uint32(l0)+36)=H
*_i64(a,uint32(l0)+24)=0
goto c
g:ay= *_i32(a,uint32(l2))
if ay!=103{goto h
}
goto d
a:return
i:I=0
*_i32(a,uint32(l0)+44)=I
*_i32(a,uint32(l0)+36)=I
*_i64(a,uint32(l0)+24)=0
goto b
j:i=j
D= -1
goto q
l:p=f
L=K
F:aD=p+o
*_u8(a,uint32(p+c))=uint8(aD)
N=1
O=p+N
P=L-N
if P!=0{p=O
L=P
goto F
}
q=O
goto m
o:V=0
*_u8(a,uint32(c+d))=uint8(V)
if l<V{goto G
}
W=l
H:t=d+1
u=W
goto p
G:W=n
goto H
r:Z=Y
v=i
I: *_u8(a,uint32(v+c))=uint8(v)
aa=1
ab=v+aa
ac=Z-aa
if ac!=0{Z=ac
v=ab
goto I
}
ad=ab
goto s
u:w=h-g
goto v
w:aO= *_i32(a,uint32(l0)+40)
x=aO
aq=ao
goto A
x:ap=0
*_i32(a,uint32(l0)+44)=ap
*_i32(a,uint32(l0)+36)=ap
*_i64(a,uint32(l0)+24)=0
*_i32(a,uint32(l4))=7
goto b
y:aR= *_i32(a,uint32(l0)+40)
Fn34280(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto z
B:base.MemoryCopy(m,x,l2,G)
goto C
D:au=0
if au<g{goto J
}
av=au
K:base.MemoryCopy(m,as,y+av<<2,at)
goto E
J:av=g
goto K
}
func Fn33319(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var ad,bh,bi,ae,aA,bj,bk,bl,z,aB,bm,aC,bn,af,A,ag int32
var B,C,i,j,D,aD,aE,E,aF,d,ah,ai,k,aj,bo,bp int32
var bq,w,aG,br,aH,bs,ak,F,al,G,H,l,n,I,aI,aJ int32
var J,aK,e,K,aL,am,an,bt,bu,bv,x,aM,bw,aN,bx,ao int32
var L,ap,N,O,o,p,P,aO,aP,Q,aQ,f,aR,by,R,bz int32
var u,aq,aS,bA,bB,bC,b,aT,bD,bE,bF,c,ar,S,as,T int32
var U,bG,q,bH,r,V,aU,aV,W,aW,g,bI,bJ,bK,bL,aX int32
var bM,at,X,au,Y,Z,bN,s,bO,t,aa,aY,aZ,ab,a0,h int32
var bP,bQ,bR,bS,a1,bT,a2,a3,a4,a5,v,a6,av,bU,bV,bW int32
var aw,y,a7,ax,bX,bY,bZ,ay,ac,a8,az,b0,b1 int32
var a9,ba,bb,bc,bd,be,bf,bg,b2,b3 float64
ad=0
*_i32(a,uint32(l5))=ad
*_i32(a,uint32(l6))=ad
bh= *_i32(a,uint32(l7))
if ad<bh{goto i
}
bi=int32(*_u8(a,uint32(l0)+84))
if bi==0{goto o
}
ae= *_i32(a,uint32(l0)+80)
if ae==0{ac=l0+68
goto g
}
aA=0
bj= *_i32(a,uint32(ae)+4)
if bj<=aA{z=aA
goto p
}
bk= *_i32(a,uint32(ae)+12)
bl= *_i32(a,uint32(bk+0))
z=bl
p:a9= *_f64(a,uint32(z))
if l2!=0{goto q
}
ba=a9
r:if base.F64_gt(ba,l1)!=0{ac=l0+68
goto g
}
ah= *_i32(a,uint32(l0)+80)
ai= *_i32(a,uint32(ah)+4)
k=ai-1
aj=0
if k<aj{w=aj
goto j
}
bo= *_i32(a,uint32(ah)+4)
if bo<=k{w=aj
goto j
}
bp= *_i32(a,uint32(ah)+12)
bq= *_i32(a,uint32(bp+k<<2))
w=bq
j:bb= *_f64(a,uint32(w))
if l2!=0{goto s
}
bc=bb
t:if base.F64_lt(bc,l1)==0{goto u
}
by= *_i32(a,uint32(l0)+76)
if by!=0{goto v
}
w:a6= *_i32(a,uint32(l0)+80)
av=0
if k<av{aw=av
goto k
}
bU= *_i32(a,uint32(a6)+4)
if bU<=k{aw=av
goto k
}
bV= *_i32(a,uint32(a6)+12)
bW= *_i32(a,uint32(bV+k<<2))
aw=bW
k:ac=aw+12
g:a8= *_i32(a,uint32(ac))
if a8==0{goto i
}
az=a8
x:b0= *_i32(a,uint32(az)+68)
*_i32(a,uint32(l5))=b0
b1= *_i32(a,uint32(az)+72)
*_i32(a,uint32(l6))=b1
i:return
o: *_i32(a,uint32(l7))=27
return
q:aB= *_i32(a,uint32(z)+8)
bm= *_i32(a,uint32(aB)+68)
aC= *_i32(a,uint32(z)+12)
bn= *_i32(a,uint32(aC)+68)
af= *_i32(a,uint32(aB)+72)
A=0
ag= *_i32(a,uint32(aC)+72)
B=base.B2i32(af==A)&base.B2i32(ag!=A)
C=base.B2i32(ag==A)&base.B2i32(af!=A)
i=ag+bn
j=af+bm
if j<=i{goto y
}
E=l4&3
if C&base.B2i32(E==1)!=0{goto z
}
if B&base.B2i32(E==3)!=0{goto A
}
if base.B2i32(E==1)&B!=0{d=j
goto a
}
if base.B2i32(E==3)&C!=0{d=j
goto a
}
if l4&12==4{goto B
}
aF=i
C:d=aF
a:ba=base.F64_add(a9,base.F64_convert_i32_s(d))
goto r
y:D=l3&3
if base.B2i32(D==1)&C!=0{d=j
goto a
}
if base.B2i32(D==3)&B!=0{d=j
goto a
}
if B&base.B2i32(D==1)!=0{goto D
}
if C&base.B2i32(D==3)!=0{goto E
}
aD=12
if l3&aD==aD{goto F
}
aE=i
G:d=aE
goto a
D:d=i
goto a
E:d=i
goto a
F:aE=j
goto G
z:d=i
goto a
A:d=i
goto a
B:aF=j
goto C
h:a7= *_i32(a,uint32(l0)+80)
ax=0
if y<ax{ay=ax
goto l
}
bX= *_i32(a,uint32(a7)+4)
if bX<=y{ay=ax
goto l
}
bY= *_i32(a,uint32(a7)+12)
bZ= *_i32(a,uint32(bY+y<<2))
ay=bZ
l:ac=ay+12
goto g
H:y=K-1
goto h
s:aG= *_i32(a,uint32(w)+8)
br= *_i32(a,uint32(aG)+68)
aH= *_i32(a,uint32(w)+12)
bs= *_i32(a,uint32(aH)+68)
ak= *_i32(a,uint32(aG)+72)
F=0
al= *_i32(a,uint32(aH)+72)
G=base.B2i32(ak==F)&base.B2i32(al!=F)
H=base.B2i32(al==F)&base.B2i32(ak!=F)
l=al+bs
n=ak+br
if n<=l{goto I
}
J=l4&3
if H&base.B2i32(J==1)!=0{goto J
}
if G&base.B2i32(J==3)!=0{goto K
}
if base.B2i32(J==1)&G!=0{e=n
goto b
}
if base.B2i32(J==3)&H!=0{e=n
goto b
}
if l4&12==4{goto L
}
aK=l
M:e=aK
b:bc=base.F64_add(bb,base.F64_convert_i32_s(e))
goto t
I:I=l3&3
if base.B2i32(I==1)&H!=0{e=n
goto b
}
if base.B2i32(I==3)&G!=0{e=n
goto b
}
if G&base.B2i32(I==1)!=0{goto N
}
if H&base.B2i32(I==3)!=0{goto O
}
aI=12
if l3&aI==aI{goto P
}
aJ=l
Q:e=aJ
goto b
N:e=l
goto b
O:e=l
goto b
P:aJ=n
goto Q
J:e=l
goto b
K:e=l
goto b
L:aK=n
goto M
u:if ai<=0{y=k
goto h
}
K=ai
R:aL= *_i32(a,uint32(l0)+80)
am=K-1
an=0
if am<an{x=an
goto m
}
bt= *_i32(a,uint32(aL)+4)
if bt<=am{x=an
goto m
}
bu= *_i32(a,uint32(aL)+12)
bv= *_i32(a,uint32(bu+am<<2))
x=bv
m:bd= *_f64(a,uint32(x))
if l2!=0{goto S
}
be=bd
T:if base.F64_le(be,l1)!=0{goto H
}
aR=K-1
if 0<aR{K=aR
goto R
}
y= -1
goto h
S:aM= *_i32(a,uint32(x)+8)
bw= *_i32(a,uint32(aM)+68)
aN= *_i32(a,uint32(x)+12)
bx= *_i32(a,uint32(aN)+68)
ao= *_i32(a,uint32(aM)+72)
L=0
ap= *_i32(a,uint32(aN)+72)
N=base.B2i32(ao==L)&base.B2i32(ap!=L)
O=base.B2i32(ap==L)&base.B2i32(ao!=L)
o=ap+bx
p=ao+bw
if p<=o{goto U
}
Q=l4&3
if O&base.B2i32(Q==1)!=0{goto V
}
if N&base.B2i32(Q==3)!=0{goto W
}
if base.B2i32(Q==1)&N!=0{f=p
goto c
}
if base.B2i32(Q==3)&O!=0{f=p
goto c
}
if l4&12==4{goto X
}
aQ=o
Y:f=aQ
c:be=base.F64_add(bd,base.F64_convert_i32_s(f))
goto T
U:P=l3&3
if base.B2i32(P==1)&O!=0{f=p
goto c
}
if base.B2i32(P==3)&N!=0{f=p
goto c
}
if N&base.B2i32(P==1)!=0{goto Z
}
if O&base.B2i32(P==3)!=0{goto aa
}
aO=12
if l3&aO==aO{goto ab
}
aP=o
ac:f=aP
goto c
Z:f=o
goto c
aa:f=o
goto c
ab:aP=p
goto ac
V:f=o
goto c
W:f=o
goto c
X:aQ=p
goto Y
v:R=0
bz=m.G0
u=bz-16
m.G0=u
aq= *_i32(a,uint32(l0)+76)
if aq==R{v=R
goto f
}
aS=0
bA= *_i32(a,uint32(aq)+4)
if bA<=aS{b=aS
goto ad
}
bB= *_i32(a,uint32(aq)+12)
bC= *_i32(a,uint32(bB+0))
b=bC
ad:aT= *_i32(a,uint32(l0)+76)
bD= *_i32(a,uint32(aT)+4)
if bD<=1{c=0
goto ae
}
bE= *_i32(a,uint32(aT)+12)
bF= *_i32(a,uint32(bE+4))
c=bF
ae:if b==0{v=R
goto f
}
if c==0{v=R
goto f
}
if l2!=0{goto af
}
bf=l1
ag:bI= *_i32(a,uint32(c)+68)
bJ= *_i32(a,uint32(c)+72)
bK= *_i32(a,uint32(b))
bL= *_i32(a,uint32(bK)+40)
aX=m.T0[bL].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,b,bf,bI,bJ,1,u+8)
a=m.M
bM=m.ExcPending
if bM!=0{goto n
}
if l2!=0{goto ah
}
bg=l1
ai:bP= *_i32(a,uint32(b)+68)
bQ= *_i32(a,uint32(b)+72)
bR= *_i32(a,uint32(c))
bS= *_i32(a,uint32(bR)+40)
a1=m.T0[bS].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,c,bg,bP,bQ,1,u)
a=m.M
bT=m.ExcPending
if bT!=0{goto n
}
if a1!=0{goto aj
}
a2=0
ak:if a2==0{goto al
}
b2= *_f64(a,uint32(u)+8)
b3= *_f64(a,uint32(u))
if base.F64_gt(b2,b3)!=0{goto am
}
a5=c
an:v=a5
f:m.G0=u+16
if v!=0{az=v
goto x
}
goto w
af:ar= *_i32(a,uint32(c)+72)
S=0
as= *_i32(a,uint32(b)+72)
T=base.B2i32(ar==S)&base.B2i32(as!=S)
U=base.B2i32(as==S)&base.B2i32(ar!=S)
bG= *_i32(a,uint32(b)+68)
q=bG+as
bH= *_i32(a,uint32(c)+68)
r=bH+ar
if r<=q{goto ao
}
W=l4&3
if U&base.B2i32(W==1)!=0{goto ap
}
if T&base.B2i32(W==3)!=0{goto aq
}
if base.B2i32(W==1)&T!=0{g=r
goto d
}
if base.B2i32(W==3)&U!=0{g=r
goto d
}
if l4&12==4{goto ar
}
aW=q
as:g=aW
d:bf=base.F64_sub(l1,base.F64_convert_i32_s(g))
goto ag
ao:V=l3&3
if base.B2i32(V==1)&U!=0{g=r
goto d
}
if base.B2i32(V==3)&T!=0{g=r
goto d
}
if T&base.B2i32(V==1)!=0{goto at
}
if U&base.B2i32(V==3)!=0{goto au
}
aU=12
if l3&aU==aU{goto av
}
aV=q
aw:g=aV
goto d
at:g=q
goto d
au:g=q
goto d
av:aV=r
goto aw
ap:g=q
goto d
aq:g=q
goto d
ar:aW=r
goto as
n:return
ah:at= *_i32(a,uint32(b)+72)
X=0
au= *_i32(a,uint32(c)+72)
Y=base.B2i32(at==X)&base.B2i32(au!=X)
Z=base.B2i32(au==X)&base.B2i32(at!=X)
bN= *_i32(a,uint32(c)+68)
s=bN+au
bO= *_i32(a,uint32(b)+68)
t=bO+at
if t<=s{goto ax
}
ab=l4&3
if Z&base.B2i32(ab==1)!=0{goto ay
}
if Y&base.B2i32(ab==3)!=0{goto az
}
if base.B2i32(ab==1)&Y!=0{h=t
goto e
}
if base.B2i32(ab==3)&Z!=0{h=t
goto e
}
if l4&12==4{goto aA
}
a0=s
aB:h=a0
e:bg=base.F64_sub(l1,base.F64_convert_i32_s(h))
goto ai
ax:aa=l3&3
if base.B2i32(aa==1)&Z!=0{h=t
goto e
}
if base.B2i32(aa==3)&Y!=0{h=t
goto e
}
if Y&base.B2i32(aa==1)!=0{goto aC
}
if Z&base.B2i32(aa==3)!=0{goto aD
}
aY=12
if l3&aY==aY{goto aE
}
aZ=s
aF:h=aZ
goto e
aC:h=s
goto e
aD:h=s
goto e
aE:aZ=t
goto aF
ay:h=s
goto e
az:h=s
goto e
aA:a0=t
goto aB
aj:a2=aX
goto ak
al:if a1!=0{goto aG
}
a3=0
aH:if aX!=0{goto aI
}
a4=a3
aJ:v=a4
goto f
aG:a3=c
goto aH
aI:a4=b
goto aJ
am:a5=b
goto an
}
func Fn33603(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,E,F,b,G,H,I,c,d,J,e,g,K,L,N,h int32
var O,P,Q,i,R,S,T,r,U,V,s,W,X,Y,Z,j int32
var aa,ab,ac,ad,t,ae,af,u,ag,ah,v,ai,aj,w,ak,al int32
var k,am,an,ao,x,ap,aq,l,ar,as,at,y,au,av,n,aw int32
var ax,ay,z,az,aA,o,aB,aC,aD,A,aE,aF,p,aG,aH,aI int32
var B,aJ,aK,q,aL,aM,aN,aO,C,aP,aQ,aR,aS int32
var f,aT,aU,aV,aW,aX int64
_,_,_,_,_,_,_,_,_,_,_=H,ae,ag,ai,ak,ap,au,az,aE,aJ,aP
D=m.G0
E=m.G4
if D-E<65536{goto c
}
F=m.G0
m.G0=F-32
b=Fn32062(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b))=25885452
H=Fn34399(m,b+76)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+836)=0
c=2
*_u16(a,uint32(b)+748)=uint16(c)
d=26254004
*_i32(a,uint32(b)+744)=d
*_u16(a,uint32(b)+684)=uint16(c)
*_i32(a,uint32(b)+680)=d
*_u16(a,uint32(b)+616)=uint16(c)
*_i32(a,uint32(b)+612)=d
*_u16(a,uint32(b)+512)=uint16(c)
*_i32(a,uint32(b)+508)=d
*_u16(a,uint32(b)+448)=uint16(c)
*_i32(a,uint32(b)+444)=d
*_u16(a,uint32(b)+384)=uint16(c)
*_i32(a,uint32(b)+380)=d
*_u16(a,uint32(b)+320)=uint16(c)
*_i32(a,uint32(b)+316)=d
*_u16(a,uint32(b)+256)=uint16(c)
*_i32(a,uint32(b)+252)=d
*_u16(a,uint32(b)+192)=uint16(c)
*_i32(a,uint32(b)+188)=d
*_u16(a,uint32(b)+128)=uint16(c)
*_i32(a,uint32(b)+124)=d
f=0
*_i64(a,uint32(b)+116)=f
*_i64(a,uint32(b)+824)=f
*_i64(a,uint32(b)+816)=f
*_i64(a,uint32(b)+808)=f
J=m.G0
e=J-16
m.G0=e
if b!=l1{goto d
}
e:m.G0=e+16
aS=m.G0
m.G0=aS+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g= *_i32(a,uint32(b)+116)
if g!=0{goto f
}
g:h= *_i32(a,uint32(b)+120)
if h!=0{goto h
}
i: *_i32(a,uint32(b)+120)=0
i= *_i32(a,uint32(b)+836)
if i!=0{goto j
}
k: *_i32(a,uint32(b)+836)=0
r=76
Fn34404(m,b+r,l1+r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(b)+112)=V
s= *_i32(a,uint32(l1)+116)
W= *_i32(a,uint32(s))
X= *_i32(a,uint32(W)+16)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+116)=Y
j= *_i32(a,uint32(l1)+120)
if j!=0{goto l
}
m:t=124
ae=Fn35527(m,b+t,l1+t)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
u=680
ag=Fn35527(m,b+u,l1+u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
v=744
ai=Fn35527(m,b+v,l1+v)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(e)+12)=0
w=188
ak=Fn35527(m,b+w,l1+w)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
k= *_i32(a,uint32(b)+808)
if k!=0{goto n
}
o: *_i32(a,uint32(b)+808)=0
x=252
ap=Fn35527(m,b+x,l1+x)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
l= *_i32(a,uint32(b)+812)
if l!=0{goto p
}
q: *_i32(a,uint32(b)+812)=0
y=316
au=Fn35527(m,b+y,l1+y)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
n= *_i32(a,uint32(b)+816)
if n!=0{goto r
}
s: *_i32(a,uint32(b)+816)=0
z=380
az=Fn35527(m,b+z,l1+z)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
o= *_i32(a,uint32(b)+820)
if o!=0{goto t
}
u: *_i32(a,uint32(b)+820)=0
A=444
aE=Fn35527(m,b+A,l1+A)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
p= *_i32(a,uint32(b)+824)
if p!=0{goto v
}
w: *_i32(a,uint32(b)+824)=0
B=508
aJ=Fn35527(m,b+B,l1+B)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
q= *_i32(a,uint32(b)+828)
if q!=0{goto x
}
b: *_i32(a,uint32(b)+828)=0
Fn33600(m,b,e+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
C=612
aP=Fn35527(m,b+C,l1+C)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aT= *_i64(a,uint32(l1)+604)
*_i64(a,uint32(b)+604)=aT
aU= *_i64(a,uint32(l1)+596)
*_i64(a,uint32(b)+596)=aU
aV= *_i64(a,uint32(l1)+588)
*_i64(a,uint32(b)+588)=aV
aW= *_i64(a,uint32(l1)+580)
*_i64(a,uint32(b)+580)=aW
aX= *_i64(a,uint32(l1)+572)
*_i64(a,uint32(b)+572)=aX
aR= *_i32(a,uint32(l1)+676)
*_i32(a,uint32(b)+676)=aR
goto e
f:K= *_i32(a,uint32(g))
L= *_i32(a,uint32(K)+4)
m.T0[L].(func(*base.Module,int32))(m,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto g
h:O= *_i32(a,uint32(h))
P= *_i32(a,uint32(O)+4)
m.T0[P].(func(*base.Module,int32))(m,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto i
j:R= *_i32(a,uint32(i))
S= *_i32(a,uint32(R)+4)
m.T0[S].(func(*base.Module,int32))(m,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto k
l:aa= *_i32(a,uint32(j))
ab= *_i32(a,uint32(aa)+16)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+120)=ac
goto m
n:am= *_i32(a,uint32(k))
an= *_i32(a,uint32(am)+4)
m.T0[an].(func(*base.Module,int32))(m,k)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto o
p:ar= *_i32(a,uint32(l))
as= *_i32(a,uint32(ar)+4)
m.T0[as].(func(*base.Module,int32))(m,l)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto q
r:aw= *_i32(a,uint32(n))
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32))(m,n)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto s
t:aB= *_i32(a,uint32(o))
aC= *_i32(a,uint32(aB)+4)
m.T0[aC].(func(*base.Module,int32))(m,o)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto u
v:aG= *_i32(a,uint32(p))
aH= *_i32(a,uint32(aG)+4)
m.T0[aH].(func(*base.Module,int32))(m,p)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto w
x:aL= *_i32(a,uint32(q))
aM= *_i32(a,uint32(aL)+4)
m.T0[aM].(func(*base.Module,int32))(m,q)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
goto b
}
func Fn35168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var P,Q,R,f,j,S,k,B,o,C,p,D,E,q,g,r int32
var d,F,T,U,G,H,I,h,J,V,W,c,l,s,b,X int32
var e,t,K,u,v,n,i,Y,w,x,Z,L,y,aa,z,ab int32
var ac,ad,N,A,O int32
P=m.G0
Q=m.G4
if P-Q<65536{goto e
}
R=m.G0
f=R-128
m.G0=f
j= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(l0)+8)
k=int32(*_i8(a,uint32(l1+l2)))
B=k<<2&224
if B==0{goto f
}
o=B
g:C=k&7<<5+32
if uint32(C)<=uint32(o){goto h
}
p=o
D=C
i:E=l4<<8
q= -1
g=p
r=S+(l2<<10|p<<2)
j:d= *_i32(a,uint32(r))
if 0<=d{goto k
}
switch int32(uint32(d)>>20)&15{case 0:goto l
case 1:goto m
default:c= -1
case 4:goto n
case 5:goto o
}
a: *_i32(a,uint32(f+g&31<<2))=c
l=q&c
p:s=g+1
if s&31!=0{A=l
goto c
}
if l<0{A=l
goto c
}
b=g-31|E
X=int32(*_u8(a,uint32(l5)+172))
switch X-8{case 0:goto q
case 1:goto r
default:e=b
}
b:t= *_i32(a,uint32(l5)+160)
K= *_i32(a,uint32(l5)+24)
u=f
v=0
s:n= *_i32(a,uint32(u))
if 0<=n{goto t
}
u:N=v+1
if N!=32{u=u+4
v=N
goto s
}
A= -1
c:if uint32(s)<uint32(D){q=A
g=s
r=r+4
goto j
}
h:O=1
v:m.G0=f+128
return O
e:base.Wasm_trap_unreachable()
for{}
f:if!(k<=63){*_i32(a,uint32(f))= -1
o=1
goto g
}
p=0
D=k&7<<5+32
goto i
k:F=int32(uint32(d)>>24)
T=int32(*_i8(a,uint32(l1+F)))
if T<0{goto w
}
U=Fn35168(m,l0,l1,F,d&16777215+l3,g|E,l5)
a=m.M
if U==0{O=0
goto v
}
w: *_i32(a,uint32(f+g&31<<2))= -1
l=q
goto p
m:c=d&1048575+65536
goto a
o:I=d&65535+l3
h=int32(*_u16(a,uint32(j+I<<1)))
if uint32(h)<55296{c=h
goto a
}
J=I+1
if uint32(h)<=56319{goto x
}
if h!=57344{c= -1
goto a
}
W=int32(*_u16(a,uint32(j+J<<1)))
c=W
goto a
n:G=int32(*_u16(a,uint32(j+l3<<1+d&65535<<1)))
if 65534<=uint32(G){goto y
}
H=G
z:c=H
goto a
l:c=d&65535
goto a
y:H= -1
goto z
x:V=int32(*_u16(a,uint32(j+J<<1)))
c=V+h<<10&1047552+9216
goto a
r:if uint32(b)<16777216{e=b
goto b
}
if uint32(b)<=2399141887{goto A
}
e=b&16744447
goto b
q:if uint32(b)<65536{e=b
goto b
}
if!(uint32(b)<=9371647){e=b&65407
goto b
}
e=b&32767
goto b
A:e=b&8388607
goto b
t:i=e+v
Y=int32(*_u16(a,uint32(K+int32(uint32(n)>>9)&8388606)))
w=2
x=K+Y<<(uint(w)%32)+int32(uint32(n)>>(uint(w)%32))&252
Z= *_i32(a,uint32(x))
L=n&15
y=Z<<4&1048560|L
aa=int32(*_u8(a,uint32(l5)+172))
switch aa-w{case 0,7:goto B
case 1:goto C
default:}
*_u16(a,uint32(t+y<<1))=uint16(i)
d:ad= *_i32(a,uint32(x))
*_i32(a,uint32(x))=int32(int64(ad)|int64(int32(65536)<<(uint(L)%32)))
goto u
C: *_i32(a,uint32(t+y<<2))=i
goto d
B:z=t+y*3
*_u8(a,uint32(z)+2)=uint8(i)
ab=int32(uint32(i)>>8)
*_u8(a,uint32(z)+1)=uint8(ab)
ac=int32(uint32(i)>>16)
*_u8(a,uint32(z))=uint8(ac)
goto d
}
func Fn35226(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,P,b,Q,k,R,x,y,z,n,S,T,A,B,U,V int32
var W,X,C,Y,Z,aa,ab,ac,ad,D,d,ae,o,af,ag,ah int32
var E,ai,aj,F,ak,G,H,al,am,I,J,an,ao,ap,g,aq int32
var ar,K,as,at,au,av,p,aw,ax,ay,l,az,j,L,aA,aB int32
var c,aC,h,aD,aE,aF,aG,aH,aI,N,q,aJ,r,aK,aL,aM int32
var aN,aO,aP,s,aQ,aR,aS,aT,t,O,aU,aV,aW,aX,aY,aZ int32
var a0,i,u,a1,a2,a3,a4,a5,a6,a7,a8,a9,e int32
var v,w,ba,bb,bc int64
_,_=at,aO
f=0
P=m.G0
b=P-224
m.G0=b
Q= *_i32(a,uint32(l2))
if f<Q{e=f
goto b
}
k=b+196
v=0
*_i64(a,uint32(k)+16)=v
*_i64(a,uint32(k)+8)=v
*_i64(a,uint32(k))=v
*_i32(a,uint32(k)+24)= -1
if 0<=l1{goto h
}
ad=Fn37997(m,l0)
a=m.M
D=Fn37984(m,l0,47,ad+1)
a=m.M
if D!=0{goto i
}
d=l0
j:ae=int32(*_u8(a,uint32(d)))
if ae==0{goto k
}
ag=Fn35219(m,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
E=0
ai= *_i32(a,uint32(l2))
if E<ai{e=E
goto b
}
aj=Fn37997(m,d)
a=m.M
F=Fn37984(m,d,47,aj+1)
a=m.M
Fn35368(m,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if F!=0{goto l
}
G=d
m:H=Fn35250(m,ag,G)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[235]))
Fn37808(m,am)
a=m.M
if H!=0{goto n
}
o:J=0
an= *_i32(a,uint32(l2))
if J<an{e=J
goto b
}
ao=Fn34599(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=Fn35215(m,b,ao,d,l0,8527000,1,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b+196)+4)
if ar!=0{goto d
}
p:K=Fn35216(m,g,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if K==0{goto d
}
at=Fn35349(m,b+196,K,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b+196)+4)
if base.B2i32(av!=0)==0{goto p
}
d:p=0
aw= *_i32(a,uint32(l2))
if p<aw{u=p
goto e
}
ax= *_i32(a,uint32(b+196)+4)
if base.B2i32(ax!=0)==0{goto q
}
Fn35211(m,b+196,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l=b+196
az=m.G0
j=az-16
m.G0=j
*_i32(a,uint32(j)+12)=0
L=Fn35219(m,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l2))
if 0<aB{i=f
goto c
}
c=Fn34278(m,8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if c==0{goto r
}
h=Fn35229(m,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+4)=h
aE= *_i32(a,uint32(l2))
if 0<aE{goto s
}
aG=int32(*_u8(a,uint32(h)+12))
ba= *_i64(a,uint32(l)+8)
*_i64(a,uint32(h)+8)=ba
bb= *_i64(a,uint32(l))
*_i64(a,uint32(h))=bb
bc= *_i64(a,uint32(l)+16)
*_i64(a,uint32(h)+16)=bc
aH= *_i32(a,uint32(l)+24)
*_i32(a,uint32(h)+24)=aH
*_u8(a,uint32(h)+12)=uint8(aG)
aI=Fn37997(m,d)
a=m.M
N=Fn37984(m,d,47,aI+1)
a=m.M
if N!=0{goto t
}
q=d
u:aJ=Fn37997(m,q)
a=m.M
r=Fn34278(m,aJ+1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(c))=r
if r==0{goto v
}
aO=Fn37985(m,r,q)
a=m.M
Fn35368(m,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
s=Fn35250(m,L,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if s!=0{goto w
}
aR= *_i32(a,uint32(c))
Fn35252(m,L,aR,c,j+12)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
x:aT= *(*int32)(unsafe.Add(a,_consts[235]))
Fn37808(m,aT)
a=m.M
t= *_i32(a,uint32(j)+12)
O=0
if base.B2i32(t!= -127)&base.B2i32(t<=O)==O{goto y
}
a0= *_i32(a,uint32(c)+4)
i=a0
c:m.G0=j+16
u=i
e:a1=int32(*_u8(a,uint32(g)+144))
if a1!=0{goto z
}
A:a4=int32(*_u8(a,uint32(g)+88))
if a4!=0{goto B
}
C:a7=int32(*_u8(a,uint32(g)+32))
if a7!=0{goto D
}
f:e=u
b:m.G0=b+224
return e
h:if 9<uint32(l1){e=f
goto b
}
Fn35368(m,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x=l1<<2
y= *_i32(a,uint32(x)+uint32(_consts[236]))
if y==0{goto E
}
B=y
F:U= *(*int32)(unsafe.Add(a,_consts[235]))
Fn37808(m,U)
a=m.M
e=B
goto b
a:return 0
g:V= *(*int32)(unsafe.Add(a,_consts[235]))
Fn37808(m,V)
a=m.M
w=0
*_i64(a,uint32(b)+16)=w
*_i64(a,uint32(b)+8)=w
*_i64(a,uint32(b))=w
*_i32(a,uint32(b)+24)= -1
W=int32(*(*uint8)(unsafe.Add(a,_consts[237])))
if W==218{goto G
}
H:C=26276568
I: *_i32(a,uint32(b)+4)=C
Fn35211(m,b,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn35217(m,b,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn35368(m,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(x)+uint32(_consts[236]))
ac= *(*int32)(unsafe.Add(a,_consts[235]))
Fn37808(m,ac)
a=m.M
e=ab
goto b
E:if l1==0{goto g
}
z=l1
n=28251328
J:S= *_i32(a,uint32(n))
T= *_i32(a,uint32(S)+4)
if T==26276560{B=0
goto F
}
A=z-1
if A!=0{z=A
n=n+4
goto J
}
goto g
G:X=int32(*(*uint8)(unsafe.Add(a,_consts[238])))
if X==39{C=26276560
goto I
}
goto H
i:d=D+1
goto j
k:o=0
af= *_i32(a,uint32(l2))
if o<af{e=o
goto b
}
*_i32(a,uint32(l2))=4
e=o
goto b
l:G=F+1
goto m
n:I= *_i32(a,uint32(H)+4)
if I!=0{e=I
goto b
}
goto o
q: *_i32(a,uint32(l2))=4
u=p
goto e
r: *_i32(a,uint32(l2))=7
i=f
goto c
s:Fn34280(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i=f
goto c
t:q=N+1
goto u
v: *_i32(a,uint32(l2))=7
aL= *_i32(a,uint32(c)+4)
Fn34280(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn34280(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
i=f
goto c
w: *_i32(a,uint32(j)+12)= -127
goto x
y: *_i32(a,uint32(l2))=t
aU= *_i32(a,uint32(c))
Fn34280(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(c)+4)
Fn34280(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn34280(m,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if s==0{i=f
goto c
}
aZ= *_i32(a,uint32(s)+4)
i=aZ
goto c
z:a2= *_i32(a,uint32(g)+136)
Fn34280(m,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto A
B:a5= *_i32(a,uint32(g)+80)
Fn34280(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto C
D:a8= *_i32(a,uint32(g)+24)
Fn34280(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto f
goto f
}
func Fn35309(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,ak,f,al,i,am,x,b,q,K,r,s,L,g,y,N int32
var an,O,j,h,d,k,ao,ap,aq,P,z,ar,as,Q,at,A int32
var B,R,C,S,au,D,T,av,aw,ax,U,t,V,W,ay,az int32
var E,u,X,v,Y,F,Z,w,l,G,aa,aA,aB,aC,aD,ab int32
var H,ac,ad,ae,aE,aF,aG,I,n,af,J,ag,ah,ai,aH,aI int32
var aJ,aj,o,p,e int32
c=0
ak=m.G0
f=ak-208
m.G0=f
al= *_i32(a,uint32(l4))
if c<al{e=c
goto a
}
i= *_i32(a,uint32(l0)+4)
if i==0{e=c
goto a
}
switch l1-45{case 0:goto j
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto g
case 19:w=i
l=c
goto h
default:}
if l1!=95{goto g
}
j:am= *_i32(a,uint32(l0))
x=l3
b=i
q=am
K=c
k:r=1
s= -1
L=0
if b==L{j=r
h=s
d=L
goto d
}
g=0
l:y=int32(*_u8(a,uint32(g+q)))
if uint32(y-45)<2{goto e
}
if y==64{goto e
}
if y==95{goto e
}
N=g+1
if b!=N{g=N
goto l
}
j=r
h=s
d=b
d:k=d+K
if 180<=uint32(k){goto m
}
if l2!=0{goto n
}
U=x
o:if j!=0{e=k
goto a
}
t=q+h
V=int32(*_u8(a,uint32(t)))
switch V-46{case 0,18:e=k
goto a
default:}
W=b-h
if uint32(W)<3{goto f
}
if V!=45{goto f
}
ay=int32(*_u8(a,uint32(t)+1))
switch ay-84{case 0,1,4,32,33,36:goto p
default:}
f:E=1
x=U
b=W-E
q=t+E
K=k+E
goto k
a:m.G0=f+208
return e
b:e=o+p
goto a
h:G= *_i32(a,uint32(l0))
aa=int32(*_u8(a,uint32(G)))
switch aa-46{case 0,18:o=c
p=l
goto b
default:}
if l3==0{goto q
}
if l2==0{goto i
}
aA= *_i32(a,uint32(l2))
aB= *_i32(a,uint32(aA)+8)
m.T0[aB].(func(*base.Module,int32,int32,int32))(m,l2,9155648,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
aD=int32(*_u8(a,uint32(G)))
ab=aD
r:H=base.I32_extend8_s(ab)
if uint32((H-97)&255)<26{goto s
}
ac=H
t:ad=base.I32_extend8_s(ac)
if ad&-2==44{goto u
}
ae=ad
v: *_u8(a,uint32(f)+16)=uint8(ae)
aE= *_i32(a,uint32(l2))
aF= *_i32(a,uint32(aE)+8)
m.T0[aF].(func(*base.Module,int32,int32,int32))(m,l2,f+16,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
i:I=1
if w==I{o=I
p=l
goto b
}
n=I
w:af=int32(*_u8(a,uint32(G+n)))
switch af-46{case 0,18:o=n
p=l
goto b
default:}
if n==179{goto x
}
if l2!=0{goto y
}
z:aj=n+1
if w!=aj{n=aj
goto w
}
o=w
p=l
goto b
g:u= *_i32(a,uint32(l0))
X=Fn37982(m,u,64,i)
a=m.M
if u==0{e=c
goto a
}
if X!=0{goto A
}
v= -1
B:if v== -1{e=c
goto a
}
Y=1
*_i32(a,uint32(l0))=u+v+Y
F=v+Y
Z=i-F
if Z!=0{w=Z
l=F
goto h
}
o=c
p=F
goto b
e:if g==b{j=r
h=s
d=b
goto d
}
if g== -1{j=r
h=s
d=b
goto d
}
an=base.B2i32(b-1==g)
if b-1==g{goto C
}
O=g
D:j=an
h=g
d=O
goto d
C:O=b
goto D
m: *_i32(a,uint32(l4))=1
e=0
goto a
n:if x&1!=0{goto E
}
F:P=179
if d<P{goto G
}
z=P
H: *_i32(a,uint32(f)+12)=0
ar= *_i32(a,uint32(l2))
as= *_i32(a,uint32(ar)+12)
Q=m.T0[as].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l2,z,z,f+16,179,f+12)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
if d!=0{goto I
}
J:av= *_i32(a,uint32(l2))
aw= *_i32(a,uint32(av)+8)
m.T0[aw].(func(*base.Module,int32,int32,int32))(m,l2,Q,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
U=1
goto o
E:ao= *_i32(a,uint32(l2))
ap= *_i32(a,uint32(ao)+8)
m.T0[ap].(func(*base.Module,int32,int32,int32))(m,l2,9155648,1)
a=m.M
aq=m.ExcPending
if aq==0{goto F
}
c:return 0
G:z=d
goto H
I:A=q
B=Q
R=d
K:C=int32(*_i8(a,uint32(A)))
if uint32((C-97)&255)<26{goto L
}
S=C
M:au=base.I32_extend8_s(S)
*_u8(a,uint32(B))=uint8(au)
D=1
T=R-D
if T!=0{A=A+D
B=B+D
R=T
goto K
}
goto J
L:S=C-32
goto M
p:az=int32(*_u8(a,uint32(t)+2))
if az==45{e=k
goto a
}
goto f
A:v=X-u
goto B
q:if l2!=0{ab=aa
goto r
}
goto i
s:ac=H-32
goto t
u:ae=95
goto v
x: *_i32(a,uint32(l4))=1
e=c
goto a
y:J=base.I32_extend8_s(af)
if uint32((J-97)&255)<26{goto N
}
ag=J
O:ah=base.I32_extend8_s(ag)
if ah&-2==44{goto P
}
ai=ah
Q: *_u8(a,uint32(f)+16)=uint8(ai)
aH= *_i32(a,uint32(l2))
aI= *_i32(a,uint32(aH)+8)
m.T0[aI].(func(*base.Module,int32,int32,int32))(m,l2,f+16,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
goto z
N:ag=J-32
goto O
P:ai=95
goto Q
}
func Fn37203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bj,d,ae,bk,g,o,bl,af,A,ag,p,ah,bm,bn,ai,aj int32
var bo,bp,bq,b,br,bs,bt,bu,bv,B,ak,al,C,am,an,ao int32
var ap,D,q,aq,ar,as,E,r,at,au,F,av,aw,s,bw,ax int32
var bx,by,bz,bA,bB,bC,bD,G,ay,az,H,aA,aB,aC,aD,I int32
var t,aE,aF,aG,J,u,aH,aI,K,aJ,aK,v,bE,aL,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,aM,aN,bO int32
var bP,aO,c,aP,e,w,aQ,aR,j,aS,aT,f,x,aU,aV,k float64
var aW float64
var l,L,h,aX,aY,aZ,a0,N,a1,a2,a3,O,P,Q,a4,a5 int64
var R,S,y,T,a6,U,a7,n,V,i,a8,a9,ba,bb,W,bc int64
var bd,be,X,Y,Z,bf,bg,aa,ab,z,ac,bh,ad,bi int64
bj=m.G0
d=bj-80
m.G0=d
ae= *_i32(a,uint32(l3))
if ae!=0{goto n
}
o:g=0
p:bP= *_f64(a,uint32(l1+l2<<3+(g^-1)<<3))
aO=base.F64_floor(base.F64_add(bP,float64(0.5)))
if base.F64_lt(aO,float64(0))!=0{goto q
}
c=aO
r:af=12
A= *_i32(a,uint32(l3)+uint32(_consts[239]))
if A<=0{goto s
}
ag=l3-8+A*af
t:if g<A{goto u
}
p=ag
v:if g==0{goto f
}
ah= *_i32(a,uint32(p))
if ah!=0{goto w
}
Fn15094(m,l4,9510092)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
f:if base.F64_gt(c,float64(0))!=0{goto x
}
ai= -1
y:if base.F64_eq(base.F64_abs(c),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto z
}
aj=0
A:switch aj+1{case 0:goto B
default:case 2:goto C
}
if base.F64_ne(c,c)!=0{goto D
}
b= *_i32(a,uint32(p)+4)
switch base.I32_rotl(b-65,int32(29)){case 0:goto E
case 1:goto F
default:case 4:goto G
case 5:goto H
}
if b<=2917{goto I
}
if b<=3429{goto J
}
if b<=3791{goto K
}
if b==3872{goto c
}
if b!=3792{goto a
}
c:bJ= *_i32(a,uint32(p)+8)
bK= *_i32(a,uint32(l0)+24)
bL= *_i32(a,uint32(l0)+28)
bM= *_i32(a,uint32(l0)+32)
Fn37205(m,l4,c,b,bJ,bK,bL,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
a:aM=g+1
if aM!=l2{g=aM
goto p
}
aN= *_i32(a,uint32(l3)+uint32(_consts[240]))
if aN!=0{goto L
}
g:m.G0=d+80
return
n:Fn15094(m,l4,ae)
a=m.M
bk=m.ExcPending
if bk==0{goto o
}
b:return
q:o=0
Fn37099(m,o,o,o,9757987,o)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
c=float64(0)
goto r
s:ag=26753772
goto t
u:p=l3+4+g*af
goto v
w:Fn15094(m,l4,ah)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
goto f
C:Fn15094(m,l4,8397116)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
goto a
B:Fn15094(m,l4,8397115)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
goto a
x:ai=1
goto y
z:aj=ai
goto A
D:Fn15094(m,l4,9242706)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
goto a
H:Fn37206(m,l0,l4,c,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
goto a
F:Fn37206(m,l0,l4,c,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
goto a
G:if base.F64_lt(c,float64(1))!=0{goto M
}
bD=0
*_u8(a,uint32(d)+64)=uint8(bD)
aT=c
G=63
N:ay=G+d
f=base.F64_add(aT,float64(-1))
x=float64(26)
n=base.I64_reinterpret_f64(x)
V=n<<1
if V==0{goto h
}
if base.F64_ne(x,x)!=0{goto h
}
i=base.I64_reinterpret_f64(f)
az=2047
H=base.I32_wrap_i64(int64(uint64(i)>>52))&az
if H!=az{goto O
}
h:aU=base.F64_mul(f,x)
k=base.F64_div(aU,aU)
d:bE=int32(*_u8(a,uint32(base.I32_trunc_sat_f64_s(k))+uint32(_consts[241])))
*_u8(a,uint32(ay))=uint8(bE)
aW=base.F64_div(f,float64(26))
if base.F64_lt(aW,float64(1))!=0{goto P
}
aL=G-1
if aL!= -1{aT=aW
G=aL
goto N
}
Fn15094(m,l4,d)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
goto a
E:if base.F64_lt(c,float64(1))!=0{goto Q
}
bv=0
*_u8(a,uint32(d)+64)=uint8(bv)
aP=c
B=63
R:ak=B+d
e=base.F64_add(aP,float64(-1))
w=float64(26)
l=base.I64_reinterpret_f64(w)
L=l<<1
if L==0{goto i
}
if base.F64_ne(w,w)!=0{goto i
}
h=base.I64_reinterpret_f64(e)
al=2047
C=base.I32_wrap_i64(int64(uint64(h)>>52))&al
if C!=al{goto S
}
i:aQ=base.F64_mul(e,w)
j=base.F64_div(aQ,aQ)
e:bw=int32(*_u8(a,uint32(base.I32_trunc_sat_f64_s(j))+uint32(_consts[242])))
*_u8(a,uint32(ak))=uint8(bw)
aS=base.F64_div(e,float64(26))
if base.F64_lt(aS,float64(1))!=0{goto T
}
ax=B-1
if ax!= -1{aP=aS
B=ax
goto R
}
Fn15094(m,l4,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
goto a
Q:br= *_i32(a,uint32(l0)+24)
bs= *_i32(a,uint32(l0)+28)
bt= *_i32(a,uint32(l0)+32)
Fn37205(m,l4,c,48,1,br,bs,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
goto a
T:Fn15094(m,l4,ak)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
goto a
S:aX=h<<1
if uint64(aX)<=uint64(L){goto U
}
am=base.I32_wrap_i64(int64(uint64(l)>>52))&2047
if C==0{goto V
}
q=C
N=h&4503599627370495|4503599627370496
W:if am==0{goto X
}
r=am
O=l&4503599627370495|4503599627370496
Y:if r<q{goto Z
}
R=N
F=q
aa:S=R-O
if S<0{y=R
goto j
}
if S!=0{y=S
goto j
}
j=base.F64_mul(e,float64(0))
goto e
U:if L==aX{goto ab
}
aR=e
ac:j=aR
goto e
ab:aR=base.F64_mul(e,float64(0))
goto ac
V:an=0
aY=h<<12
if 0<=aY{goto ad
}
D=an
ae:q=D
N=h<<(uint(base.I64_extend_i32_u(1-D))%64)
goto W
ad:aZ=aY
ao=an
af:ap=ao-1
a0=aZ<<1
if 0<=a0{aZ=a0
ao=ap
goto af
}
D=ap
goto ae
X:aq=0
a1=l<<12
if 0<=a1{goto ag
}
E=aq
ah:r=E
O=l<<(uint(base.I64_extend_i32_u(1-E))%64)
goto Y
ag:a2=a1
ar=aq
ai:as=ar-1
a3=a2<<1
if 0<=a3{a2=a3
ar=as
goto ai
}
E=as
goto ah
Z:P=N
at=q
aj:Q=P-O
if Q<0{a4=P
goto k
}
if Q!=0{a4=Q
goto k
}
j=base.F64_mul(e,float64(0))
goto e
ak:R=a5
F=r
goto aa
k:a5=a4<<1
au=at-1
if r<au{P=a5
at=au
goto aj
}
goto ak
j:if uint64(y)<=4503599627370495{goto al
}
U=y
s=F
am:if 0<s{goto an
}
a7=int64(uint64(U)>>(uint(base.I64_extend_i32_u(1-s))%64))
ao:j=base.F64_reinterpret_i64(a7|h&int64(-9223372036854775807-1))
goto e
al:T=y
av=F
ap:aw=av-1
a6=T<<1
if uint64(T)<2251799813685248{T=a6
av=aw
goto ap
}
U=a6
s=aw
goto am
an:a7=U-4503599627370496|base.I64_extend_i32_u(s)<<52
goto ao
M:bz= *_i32(a,uint32(l0)+24)
bA= *_i32(a,uint32(l0)+28)
bB= *_i32(a,uint32(l0)+32)
Fn37205(m,l4,c,48,1,bz,bA,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
goto a
P:Fn15094(m,l4,ay)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
goto a
O:a8=i<<1
if uint64(a8)<=uint64(V){goto aq
}
aA=base.I32_wrap_i64(int64(uint64(n)>>52))&2047
if H==0{goto ar
}
t=H
W=i&4503599627370495|4503599627370496
as:if aA==0{goto at
}
u=aA
X=n&4503599627370495|4503599627370496
au:if u<t{goto av
}
aa=W
K=t
aw:ab=aa-X
if ab<0{z=aa
goto l
}
if ab!=0{z=ab
goto l
}
k=base.F64_mul(f,float64(0))
goto d
aq:if V==a8{goto ax
}
aV=f
ay:k=aV
goto d
ax:aV=base.F64_mul(f,float64(0))
goto ay
ar:aB=0
a9=i<<12
if 0<=a9{goto az
}
I=aB
aA:t=I
W=i<<(uint(base.I64_extend_i32_u(1-I))%64)
goto as
az:ba=a9
aC=aB
aB:aD=aC-1
bb=ba<<1
if 0<=bb{ba=bb
aC=aD
goto aB
}
I=aD
goto aA
at:aE=0
bc=n<<12
if 0<=bc{goto aC
}
J=aE
aD:u=J
X=n<<(uint(base.I64_extend_i32_u(1-J))%64)
goto au
aC:bd=bc
aF=aE
aE:aG=aF-1
be=bd<<1
if 0<=be{bd=be
aF=aG
goto aE
}
J=aG
goto aD
av:Y=W
aH=t
aF:Z=Y-X
if Z<0{bf=Y
goto m
}
if Z!=0{bf=Z
goto m
}
k=base.F64_mul(f,float64(0))
goto d
aG:aa=bg
K=u
goto aw
m:bg=bf<<1
aI=aH-1
if u<aI{Y=bg
aH=aI
goto aF
}
goto aG
l:if uint64(z)<=4503599627370495{goto aH
}
ad=z
v=K
aI:if 0<v{goto aJ
}
bi=int64(uint64(ad)>>(uint(base.I64_extend_i32_u(1-v))%64))
aK:k=base.F64_reinterpret_i64(bi|i&int64(-9223372036854775807-1))
goto d
aH:ac=z
aJ=K
aL:aK=aJ-1
bh=ac<<1
if uint64(ac)<2251799813685248{ac=bh
aJ=aK
goto aL
}
ad=bh
v=aK
goto aI
aJ:bi=ad-4503599627370496|base.I64_extend_i32_u(v)<<52
goto aK
I:if b<=2405{goto aM
}
if b<=2661{goto aN
}
if b==2662{goto c
}
if b==2790{goto c
}
goto a
aM:if b==48{goto c
}
if b==1632{goto c
}
if b==1776{goto c
}
goto a
aN:if b==2406{goto c
}
if b==2534{goto c
}
goto a
J:if b==2918{goto c
}
if b==3174{goto c
}
if b==3302{goto c
}
goto a
K:if b==3430{goto c
}
if b==3664{goto c
}
goto a
L:Fn15094(m,l4,aN)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
goto g
goto g
}
func Fn37252(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,ac,ad,ae,f,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,C,ar,D,o,l,E,as,F,p,G,at,q,au,av,b int32
var aw,ax,ay,H,az,I,aA,n,aB,aC,J,h,aD,r,aE,s int32
var aF,t,u,v,K,aG,L,i,N,aH,aI,aJ,aK,O,aL,aM int32
var P,Q,aN,aO,R,aP,w,aQ,aR,aS,aT,aU,aV,aW,S,aX int32
var aY,T,U,d,x,V,j,W,aZ,a0,X,a1,y,g,k,a2 int32
var a3,a4,a5,a6,a7,a8,Y,a9,ba,bb,bc,bd,be,bf,bg,bh int32
var z,Z,A,aa,B,bi,bj,ab,bk,bl,c int32
_,_=aX,bi
e=0
ac=m.G0
ad=m.G4
if ac-ad<65536{goto m
}
ae=m.G0
f=ae-32
m.G0=f
af= *_i32(a,uint32(l2)+4)
switch af-2{case 0:goto n
case 1:goto o
case 2:goto p
default:case 7:goto q
case 8,9,10,12,13,14,15,17,18:c=e
goto b
case 16:goto r
}
g:at= *_i32(a,uint32(l3)+32)
q=Fn15415(m,l2,at,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if q!=0{goto s
}
bk= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(f))=bk
Fn37099(m,l0,0,l1,9815667,f)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c=e
b:m.G0=f+32
return c
m:base.Wasm_trap_unreachable()
for{}
q:C= *_i32(a,uint32(l2)+8)
if C==0{goto g
}
ar=int32(*_u8(a,uint32(C)))
if ar!=32{goto g
}
D= *_i32(a,uint32(l2)+12)
if D==0{c=e
goto b
}
o=D
l=e
t:E=Fn37252(m,l0,l1,o,l3,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if l!=0{goto u
}
F=E
v:if E!=0{goto w
}
p=l
x:G= *_i32(a,uint32(o)+24)
if G!=0{o=G
l=p
goto t
}
c=p
goto b
r:ap=Fn37250(m,l0,l1,l3,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=ap
goto b
n:an=Fn37249(m,l0,l1,l3,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=an
goto b
p:ak= *_i32(a,uint32(l2)+40)
al=Fn37238(m,l0,l3,ak,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=al
goto b
o:ag= *_i32(a,uint32(l2)+40)
ah= *_i32(a,uint32(l2)+8)
ai=Fn37238(m,l0,l3,ag,base.B2i32(ah==24056021))
a=m.M
aj=m.ExcPending
if aj==0{c=ai
goto b
}
a:return 0
u:F=l
goto v
w:p=F
goto x
s:av= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(q)+32)=av
b=Fn15399(m,l3,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if b==0{goto y
}
H= *_i32(a,uint32(l3)+16)
if H!=b{c=H
goto b
}
*_i32(a,uint32(b)+24)=0
az= *_i32(a,uint32(l2)+4)
if az!=1{A=l4
goto h
}
if l4!=0{goto e
}
I= *_i32(a,uint32(l2)+20)
if I==0{goto e
}
aA= *_i32(a,uint32(I)+4)
switch aA-9{case 0,4:goto e
default:}
n=Fn15432(m,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if n==0{goto f
}
aC= *_i32(a,uint32(n))
J=aC
h=n
z:aD= *_i32(a,uint32(J)+12)
r=Fn15433(m,l3,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if r!=0{goto A
}
B:N= *_i32(a,uint32(h))
aH= *_i32(a,uint32(N)+8)
aI= *_i32(a,uint32(N)+12)
aJ=Fn15353(m,b,aH,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
O=aJ
C:aL= *_i32(a,uint32(l2)+36)
aM= *_i32(a,uint32(h))
if aL==aM{goto D
}
E:P=h+4
Q= *_i32(a,uint32(P))
if Q!=0{J=Q
h=P
goto z
}
aN= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aN].(func(*base.Module,int32))(m,n)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f:w= *_i32(a,uint32(l2)+36)
if w!=0{goto F
}
aV= *_i32(a,uint32(l3)+4)
if aV!=1{goto c
}
aW= *_i32(a,uint32(l3)+36)
if aW==0{goto c
}
S=0
aX=Fn37183(m,l0,l1,S,S,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c:T=1
U= *_i32(a,uint32(l2)+44)
if U==0{A=T
goto h
}
d=U
x=0
V=e
G:j= *_i32(a,uint32(d)+36)
if j==x{y=x
g=V
goto i
}
if j==0{goto H
}
aZ= *_i32(a,uint32(j)+8)
a0= *_i32(a,uint32(j)+12)
X=Fn37183(m,l0,l1,aZ,a0,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if X==0{goto j
}
y=j
g=X
i:k= *_i32(a,uint32(d)+12)
if k!=0{goto I
}
bf= *_i32(a,uint32(d)+8)
bg=Fn15374(m,b,g,bf,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
z=bg
k:if z==0{goto j
}
Z= *_i32(a,uint32(d)+24)
if Z!=0{d=Z
x=y
V=g
goto G
}
j:A=T
h:aa= *_i32(a,uint32(l2)+12)
if aa==0{goto J
}
B=aa
K:bi=Fn37252(m,l0,l1,B,b,A)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ab= *_i32(a,uint32(B)+24)
if ab!=0{B=ab
goto K
}
c=b
goto b
y:ax= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(f)+16)=ax
Fn37099(m,l0,0,l1,9815667,f+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=e
goto b
e:R= *_i32(a,uint32(l2)+48)
if R==0{goto f
}
Fn37251(m,b,R)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto f
A:s= *_i32(a,uint32(r)+8)
aF= *_i32(a,uint32(h))
t= *_i32(a,uint32(aF)+8)
if s==t{goto L
}
if s==0{goto M
}
if t==0{goto N
}
u=s
v=t
O:K=int32(*_u8(a,uint32(u)))
aG=int32(*_u8(a,uint32(v)))
if K!=aG{goto P
}
L=1
if K!=0{u=u+L
v=v+L
goto O
}
i=1
d:if i!=0{O=r
goto C
}
goto B
L:i=1
goto d
M:i=0
goto d
N:i=0
goto d
P:i=0
goto d
D: *_i32(a,uint32(b)+36)=O
goto E
F:aQ= *_i32(a,uint32(b)+36)
if aQ!=0{goto c
}
aR= *_i32(a,uint32(w)+8)
aS= *_i32(a,uint32(w)+12)
aT=Fn37183(m,l0,l1,aR,aS,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+36)=aT
goto c
H:W=0
y=W
g=W
goto i
I:a2= *_i32(a,uint32(k)+4)
if a2!=3{goto l
}
a3= *_i32(a,uint32(k)+24)
if a3!=0{goto l
}
a4= *_i32(a,uint32(d)+8)
a5= *_i32(a,uint32(k)+40)
a6=Fn15374(m,b,g,a4,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
z=a6
goto k
l:a8= *_i32(a,uint32(d)+32)
Y=Fn15371(m,a8,k,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(d)+8)
bb=Fn15374(m,b,g,ba,Y)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[bd].(func(*base.Module,int32))(m,Y)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
z=bb
goto k
J:c=b
goto b
}
func Fn37329(m*base.Module,l0 int32)int32{a:=m.M
var e,N,O,aB,s,aC,aD,b,aE,aF,aG,aH,P,t,l,d int32
var n,j,h,aI,o,Q,u,R,S,v,T,U,V,W,X,Y int32
var w,x,y,c,p,z,Z,aa,A,ab,ac,ad,ae,af,B,C int32
var D,E,F,k,aJ,ag,ah,G,ai,H,aj,I,ak,f,g,i int32
var al,am,an,ao,ap,aq,ar,as,J,aK,at,aL,aM,K int32
var au,q,av,aw,ax,ay,r,az,L float64
var aA int64
e=0
au=float64(0)
N=int32(*_u8(a,uint32(l0)))
O=l0+base.B2i32(N==45)
aB=int32(*_u8(a,uint32(O)))
if aB!=80{K=e
goto c
}
s=O+1
aC=int32(*_u8(a,uint32(s)))
if aC==0{K=e
goto c
}
aD= *(*int32)(unsafe.Add(a,_consts[128]))
b=m.T0[aD].(func(*base.Module,int32)int32)(m,16)
a=m.M
aE=m.ExcPending
if aE!=0{goto d
}
if b==0{goto f
}
aA=0
*_i64(a,uint32(b)+8)=aA
*_i64(a,uint32(b))=aA
P=int32(*_u8(a,uint32(s)))
if P==0{goto g
}
t=P
l=e
d=e
n=s
j=e
q=au
h=e
h:if 5<uint32(l){goto a
}
if t&255==84{goto i
}
if l==3{goto a
}
o=t
Q=l
u=n
j:R=0
if 9<uint32((o-48)&255){goto k
}
S=o
v=R
T=u
l:if 214748364<v{goto a
}
U=v*10
V=S&255
if-2147483601-V<U{goto a
}
W=48
X=V+U-W
Y=1
w=T+Y
x=int32(*_u8(a,uint32(w)))
if uint32((x-W)&255)<10{S=x
v=X
T=w
goto l
}
y=x
c=X
p=w
z=Y
m:Z=y&255
if Z!=46{goto n
}
aa=p+1
A=int32(*_u8(a,uint32(p)+1))
if 9<uint32((A-48)&255){D=A
r=q
E=aa
F=z
goto e
}
ab=A
av=q
ac=aa
aw=float64(1)
o:ad=255
ae=48
ax=base.F64_div(aw,float64(10))
ay=base.F64_add(base.F64_mul(base.F64_convert_i32_u(ab&ad-ae),ax),av)
af=1
B=ac+af
C=int32(*_u8(a,uint32(B)))
if uint32((C-ae)&ad)<10{ab=C
av=ay
ac=B
aw=ax
goto o
}
D=C
r=ay
E=B
F=af
e:k=Q
p:aJ=int32(*_u8(a,uint32(k)+uint32(_consts[243])))
if aJ!=D&255{goto q
}
if F==0{goto a
}
if base.B2i32(Z==46)&base.B2i32(k!=5)!=0{goto a
}
switch k{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
default:f=d
g=j
i=h
}
b:al=1
am=E+al
an=int32(*_u8(a,uint32(am)))
if an!=0{t=an
l=k+al
d=f
n=am
j=g
q=r
h=i
goto h
}
ao=base.I32_div_s(g,int32(86400))
if ao^2147483647<f{goto a
}
ap=ao
aq=f
ar=g
az=r
as=i
x:J=ap+aq
*_i32(a,uint32(b)+4)=J
aK=base.I32_rem_s(ar,int32(86400))
L=base.F64_add(az,base.F64_convert_i32_s(aK))
*_f64(a,uint32(b)+8)=L
if N!=45{goto y
}
at=0
*_i32(a,uint32(b)+4)=at-J
*_i32(a,uint32(b))=at-as
if base.F64_eq(L,float64(0))!=0{goto z
}
*_i32(a,uint32(b)+4)=J^ -1
*_f64(a,uint32(b)+8)=base.F64_sub(float64(86400),L)
return b
c:return K
d:return 0
f:aF= *(*int32)(unsafe.Add(a,_consts[244]))
aG= *(*int32)(unsafe.Add(a,_consts[245]))
m.T0[aG].(func(*base.Module,int32,int32,int32))(m,aF,9722426,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
return 0
a:aL= *(*int32)(unsafe.Add(a,_consts[126]))
m.T0[aL].(func(*base.Module,int32))(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto d
}
K=0
goto c
g:ap=0
aq=e
ar=e
az=au
as=e
goto x
i:if 3<uint32(l){goto a
}
aI=int32(*_u8(a,uint32(n)+1))
o=aI
Q=3
u=n+1
goto j
k:y=o
c=R
p=u
z=0
goto m
n:D=y
r=q
E=p
F=z
goto e
q:switch k-2{case 0,3:goto a
default:k=k+1
goto p
}
w:I=base.I32_div_s(c,int32(86400))
if I^2147483647<d{goto a
}
ak=I+d
*_i32(a,uint32(b)+4)=ak
f=ak
g=c-I*86400+j
i=h
goto b
v:H=base.I32_div_s(c,int32(1440))
if H^2147483647<d{goto a
}
aj=H+d
*_i32(a,uint32(b)+4)=aj
f=aj
g=(c-H*1440)*60+j
i=h
goto b
u:G=base.I32_div_s(c,int32(24))
if G^2147483647<d{goto a
}
ai=G+d
*_i32(a,uint32(b)+4)=ai
f=ai
g=(c-G*24)*3600
i=h
goto b
t: *_i32(a,uint32(b)+4)=c
f=c
g=j
i=h
goto b
s:if c^2147483647<h{goto a
}
ah=c+h
*_i32(a,uint32(b))=ah
f=d
g=j
i=ah
goto b
r:if 178956970<c{goto a
}
ag=c*12
*_i32(a,uint32(b))=ag
f=d
g=j
i=ag
goto b
y:return b
z:return b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
