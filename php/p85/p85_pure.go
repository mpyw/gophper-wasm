//go:build !arm64 && !amd64

package p85
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p84"
"unsafe"
)
func Fn532(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,dq,dr,aN,c,aO,ds,ao,dt,ap,du,bl,bm,dv,bn,dw int32
var aq,bo,dx,dy,bp,bq,ar,dz,br,bs,dA,bt,dB,as,bu,dC int32
var dD,bv,bw,S,bx,aP,N,at,dE,by,dF,aQ,aR,bz,bA,bB int32
var au,bC,av,bD,dG,dH,bE,dI,bF,dJ,bG,dK,dL,dM,bH,aw int32
var i,bI,bJ,dN,B,aS,dO,dP,dQ,bK,dR,ax,bL,bM,dS,dT int32
var bN,aT,bO,bP,dU,dV,bQ,dW,bR,e,C,T,d,dX,dY,bS int32
var dZ,j,d0,bT,d1,bU,bV,t,d2,d3,bW,D,d4,bX,d5,E int32
var bY,f,d6,d7,d8,bZ,d9,ea,eb,Z,ec,ed,ee,ef,eg,eh int32
var ei,ej,ek,el,em,en,eo,ep,eq,er,b0,es,aU,et,b1,eu int32
var ev,ew,ex,b2,ey,ez,ay,eA,eB,eC,eD,eE,b3,eF,eG,eH int32
var b4,eI,g,eJ,eK,az,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU int32
var b5,eV,eW,b6,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,aA,b7 int32
var b8,e7,e8,b9,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,ca int32
var fk,fl,fm,fn,cb,cc,cd,ce,cf,fo,fp,fq,aV,fr,fs,ft int32
var aW,fu,k,fv,fw,fx,fy,fz,cg,fA,fB,aB,ch,fC,H,fD int32
var ci,aa,aC,fE,fF,fG,aD,cj,aX,fH,ck,fI,fJ,fK,cl,cm int32
var cn,fL,co,O,fM,cp,fN,fO,fP,fQ,cq,fR,cr,fS,fT,fU int32
var fV,fW,aY,fX,fY,fZ,f0,cs,f1,f2,aE,aF,f3,l,f4,f5 int32
var ct,f6,cu,f7,f8,cv,cw,f9,ga,gb,gc,gd,cx,ge,gf,gg int32
var gh,cy,b,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,gu,gv int32
var gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL int32
var gM,gN,U,gO,gP,gQ,cz,gR,cA,cB,gS,gT,gU,gV,gW,gX int32
var cC,aZ,gY,P,gZ,g0,cD,ab,aG,g1,g2,g3,Q,cE,g4,cF int32
var g5,cG,g6,cH,a0,g7,cI,g8,g9,ha,cJ,cK,cL,hb,cM,a1 int32
var cN,cO,hc,hd,he,a2,hf,hg,hh,V,hi,hj,cP,a3,hk,cQ int32
var hl,hm,hn,ho,hp,hq,h,hr,ac,a4,hs,ht,cR,hu,hv,cS int32
var ad,aH,hw,hx,hy,aI,hz,hA,cT,hB,cU,cV,hC,hD,hE,hF int32
var ae,af,ag,ah,ai,aj,ak,al,am,hG,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,I,u,n,A,J,bf,K,L,cW,F,cX,hH int32
var cY,cZ,hI,W,c0,hJ,aJ,hK,hL,c1,hM,bg,hN,c2,hO,hP int32
var bh,c3,hQ,R,c4,c5,hR,hS,aK,c6,c7,c8,hT,an,hU,hV int32
var G,c9,hW,hX,hY,hZ,da,db,h0,dc,h1,dd,h2,de,df,h3 int32
var X,dg,h4,aL,h5,h6,dh,h7,di,h8,h9,ia,dj,ib,dk,dl int32
var ic,Y,dm,id,aM,ie,ig,dn,ih,bi,bj,bk,r,v,w,o int32
var x,s,y,z,ii,ij,ik,il,im,in,io,ip,do,dp,iq,p int32
var ir int64
_,_,_,_=hC,hO,ij,il
q=0
dq=m.G0
dr=m.G4
if dq-dr<65536{goto N
}
aN=m.G0
c=aN+ -64
m.G0=c
*_i64(a,uint32(c)+56)=64
aO= *_i32(a,uint32(l0)+28)
if uint32(aO-8)<=4294967292{goto O
}
ap=l0+48
du=int32(*_u8(a,uint32(l0)+56))
if du!=6{goto P
}
bn= *_i32(a,uint32(ap))
if bn!=0{aq=bn
goto v
}
dw= *_i32(a,16)
bp=dw
bq=0
Q:ar=l0- -64
dz=int32(*_u8(a,uint32(l0)+72))
if dz!=6{goto R
}
bt= *_i32(a,uint32(ar))
if bt!=0{as=bt
goto w
}
dB= *_i32(a,16)
bv=dB
bw=0
S:S=l0+80
bx=int32(*_u8(a,uint32(l0)+88))
if bx==8{goto T
}
bE=bx
U:if bE&255==6{goto V
}
bF=Fn11520(m,S,3)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if bF!=0{bH=bF
goto x
}
bG= *(*int32)(unsafe.Add(a,_consts[0]))
if bG==0{goto W
}
dL= *_i32(a,uint32(bG)+4)
Fn11503(m,5,3,dL+20,0,S)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
p=c
d:m.G0=p- -64
return
N:base.Wasm_trap_unreachable()
for{}
O:Fn11502(m,5,7)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
ao=0
Fn11503(m,1,ao,ao,ao,ao)
a=m.M
dt=m.ExcPending
if dt==0{p=c
goto d
}
a:return
y:Fn11503(m,9,dp,0,16,do)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
p=c
goto d
v:bo= *_i32(a,uint32(aq)+16)
dx=Fn37997(m,aq+20)
a=m.M
if bo==dx{bp=bo
bq=aq
goto Q
}
Fn11503(m,9,1,0,16,ap)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
p=c
goto d
P:bl=1
bm=Fn11520(m,ap,bl)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if bm!=0{aq=bm
goto v
}
do=ap
dp=bl
goto y
w:bu= *_i32(a,uint32(as)+16)
dC=Fn37997(m,as+20)
a=m.M
if bu==dC{bv=bu
bw=as
goto S
}
Fn11503(m,9,2,0,16,ar)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
p=c
goto d
R:br=2
bs=Fn11520(m,ar,br)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if bs==0{do=ar
dp=br
goto y
}
as=bs
goto w
f:bI=l0+112
bJ=int32(*_u8(a,uint32(l0)+120))
if bJ==7{goto X
}
if bJ!=1{goto Y
}
B=0
Z:if aO==5{goto g
}
aS=l0+128
dO=int32(*_u8(a,uint32(l0)+136))
if dO==4{goto aa
}
dP=Fn11526(m,aS,aN+-8,6)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP!=0{goto z
}
bK=0
Fn11503(m,9,6,bK,bK,aS)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
p=c
goto d
x:aw=0
i=bH
goto f
T:aP= *_i32(a,uint32(S))
N= *(*int32)(unsafe.Add(a,_consts[0]))
if N==0{aw=aP
i=q
goto f
}
at= *_i32(a,uint32(aP)+16)
if at==N{aw=aP
i=q
goto f
}
dE=int32(*_u8(a,uint32(N)+16))
if dE&1!=0{goto ab
}
bB=at
ac:au= *_i32(a,uint32(bB)+8)
bC=base.B2i32(au==N)
if au==N{av=bC
goto j
}
if au!=0{bB=au
goto ac
}
av=bC
j:bD=av
ad:if bD!=0{goto ae
}
dH=int32(*_u8(a,uint32(l0)+88))
bE=dH
goto U
ab:by= *_i32(a,uint32(at)+312)
if by==0{goto af
}
dF= *_i32(a,uint32(at)+328)
aQ=dF
aR=by-1
ag:bz= *_i32(a,uint32(aQ))
bA=base.B2i32(bz==N)
if bz==N{av=bA
goto j
}
if aR!=0{aQ=aQ+4
aR=aR-1
goto ag
}
av=bA
goto j
af:bD=0
goto ad
ae:dG= *_i32(a,uint32(S))
aw=dG
i=q
goto f
V:dI= *_i32(a,uint32(S))
bH=dI
goto x
W:Fn11503(m,9,3,0,34,S)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
p=c
goto d
X:B=bI
goto Z
Y:Fn11503(m,9,5,0,7,bI)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
p=c
goto d
e:Fn19175(m,v)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
ij=Fn17198(m,x)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
il=Fn17198(m,w)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
if r!=0{goto ah
}
A:Fn18570(m,z)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
if s==0{p=o
goto d
}
if y==0{p=o
goto d
}
Fn20024(m,s)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
p=o
goto d
k:bk=0
r=bi
v=q
w=bj
o=c
x=bk
s=bk
y=i
z=bk
goto e
B:T=0
d=Fn577(m,l0+96,T,9844351,T,4)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if d==0{goto ai
}
j=Fn567(m,aw,i,3)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if j==0{goto aj
}
bV=bq+20
t=Fn582(m,bV,bp,1,8685424)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if t==0{goto ak
}
bW=bw+20
D=Fn582(m,bW,bv,2,8437053)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if D==0{goto al
}
E= *_i32(a,uint32(c)+56)
bY=0
f=Fn19174(m,bY,bY)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if f==0{goto am
}
ea=Fn19199(m,f,22)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea==0{ae=e
af=D
ag=c
ah=t
ai=j
aj=B
ak=i
al=d
am=C
goto h
}
Z=Fn17099(m,24339304)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if Z==0{goto C
}
ed=Fn19199(m,Z,21)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if ed==0{goto C
}
ef= *_i32(a,uint32(f)+16)
eg=Fn19065(m,ef)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
switch eg-22{case 0:goto an
default:case 3:goto ao
}
Fn17928(m)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
Fn17929(m,9134218,108,8482827)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
b0=0
Fn17930(m,33,112,b0,b0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
aU=0
D:if aU!=0{b1=1
goto ap
}
C:Fn19175(m,Z)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
b1=0
ap:if b1==0{ae=e
af=D
ag=c
ah=t
ai=j
aj=B
ak=i
al=d
am=C
goto h
}
if d==0{goto E
}
eu=Fn19830(m,j,d)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if eu==0{goto aq
}
ez=m.G0
ay=ez-16
m.G0=ay
eA=Fn18590(m,d,ay+12)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if 0<eA{goto ar
}
as:aF=0
l:Fn17094(m,aF,24339560)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
l=0
at:m.G0=ay+16
if l==0{goto au
}
if f!=0{goto av
}
cu=0
aw: *_i32(a,uint32(l)+32)=cu
if E&2!=0{goto F
}
f7=Fn19201(m,f,j)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7!=0{goto F
}
h=0
b:Fn19451(m,h,11087)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
ac=0
i:a4=ac
G:if a4!=0{goto E
}
Fn17928(m)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
Fn17929(m,9131698,41,8429954)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
cR=0
Fn17930(m,33,153,cR,cR)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
ae=e
af=D
ag=c
ah=t
ai=j
aj=B
ak=i
al=d
am=C
h:Fn19175(m,f)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
a5=0
a6=ae
a7=af
a8=ag
a9=ah
ba=ai
bb=aj
bc=ak
bd=al
be=am
H:I=a6
u=a7
n=a8
A=a9
J=ba
bf=bb
K=bc
L=bd
cW=be
F=a5
ax:if F==0{goto ay
}
c2=0
hO=Fn17205(m,A,1,c2,c2)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
if bf==0{goto m
}
bh= *_i32(a,uint32(bf))
c3= *_i32(a,uint32(bh)+20)
if c3==0{goto m
}
hQ= *_i32(a,uint32(bh)+16)
R=hQ
c4=0
c5=c3
az:hR=int32(*_u8(a,uint32(bh)+8))
if hR&4!=0{goto aA
}
hS= *_i32(a,uint32(R)+24)
aK=hS
c6=R+32
aB:c7=int32(*_u8(a,uint32(R)+8))
if c7!=6{goto aC
}
an= *_i32(a,uint32(R))
hU=int32(*_u8(a,uint32(an)+4))
if hU&64!=0{G=an
goto I
}
hV= *_i32(a,uint32(an))
*_i32(a,uint32(an))=hV+1
G=an
I:if aK!=0{goto aD
}
*_i32(a,uint32(n)+32)=G+20
hY=Fn17237(m,u,9742251,n+32)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
da=hY
aE:db= *_i32(a,uint32(G)+4)
if db&64!=0{goto n
}
h0= *_i32(a,uint32(G))
dc=h0-1
*_i32(a,uint32(G))=dc
if dc!=0{goto n
}
if db&128!=0{goto aF
}
Fn11415(m,G)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
n:if 0<=da{goto J
}
dd=Fn17917(m)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
if dd==0{r=I
v=F
w=u
o=n
x=A
s=J
y=K
z=L
goto e
}
de= *(*int32)(unsafe.Add(a,_consts[1]))
if de==0{goto aG
}
X=de
aH:dg=dd
aI:h4= *_i32(a,uint32(X)+64)
aL=base.I32_rem_s(h4+1,int32(16))
*_i32(a,uint32(X)+64)=aL
h5= *_i32(a,uint32(X)+68)
if h5==aL{goto aJ
}
aK: *_i32(a,uint32(X+aL<<2))=dg
dh=Fn17917(m)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
if dh!=0{dg=dh
goto aI
}
r=I
v=F
w=u
o=n
x=A
s=J
y=K
z=L
goto e
g: *_i32(a,uint32(l1)+8)=2
e=0
C=l1+8
goto B
z:if aO!=7{goto g
}
ax=l0+144
bL=int32(*_u8(a,uint32(l0)+152))
if bL!=6{goto aL
}
bN= *_i32(a,uint32(ax))
if bN==0{goto g
}
aT=bN
aM:bO= *_i32(a,uint32(aT)+16)
bP=aT+20
dU=Fn37997(m,bP)
a=m.M
if bO!=dU{goto aN
}
*_i32(a,uint32(l1)+8)=2
bQ=Fn570(m,bP,bO,7)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if bQ!=0{e=bQ
C=l1+8
goto B
}
bR=0
bi=bR
bj=bR
goto k
aa:ir= *_i64(a,uint32(aS))
*_i64(a,uint32(c)+56)=ir
goto z
aL:if bL==1{goto g
}
bM=Fn11520(m,ax,7)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if bM!=0{aT=bM
goto aM
}
Fn11503(m,9,7,0,17,ax)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
p=c
goto d
aN:Fn11503(m,9,7,0,17,ax)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
p=c
goto d
ai:dY= *(*int32)(unsafe.Add(a,_consts[2]))
if dY!=0{bi=e
bj=T
goto k
}
bS=0
Fn10898(m,bS,2,8415438,bS)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
bi=e
bj=T
goto k
aj:bT=0
Fn10898(m,bT,2,9027122,bT)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
bU=0
r=e
v=q
w=T
o=c
x=bU
s=bU
y=i
z=d
goto e
ak: *_i32(a,uint32(c))=bV
Fn10898(m,0,2,9600296,c)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
r=e
v=q
w=T
o=c
x=0
s=j
y=i
z=d
goto e
al: *_i32(a,uint32(c)+16)=bW
bX=0
Fn10898(m,bX,2,9600266,aN+-48)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
r=e
v=q
w=bX
o=c
x=t
s=j
y=i
z=d
goto e
am:Fn17928(m)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
Fn17929(m,9131698,30,8429954)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
bZ=0
Fn17930(m,33,524321,bZ,bZ)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
I=e
u=D
n=c
A=t
J=j
bf=B
K=i
L=d
cW=C
F=0
goto ax
ao:em= *_i32(a,uint32(f)+20)
en= *_i32(a,uint32(em)+8)
Fn19175(m,en)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ep= *_i32(a,uint32(f)+20)
*_i32(a,uint32(ep)+8)=Z
aU=1
goto D
an:ei= *_i32(a,uint32(f)+20)
ej= *_i32(a,uint32(ei)+20)
Fn19175(m,ej)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
el= *_i32(a,uint32(f)+20)
*_i32(a,uint32(el)+20)=Z
aU=1
goto D
E:if E&2!=0{goto K
}
if e==0{goto aO
}
hv= *_i32(a,uint32(e))
cS=hv
aP:if cS<=0{goto K
}
ad=0
aQ:aH=0
if e==aH{aI=aH
goto o
}
if ad<0{aI=aH
goto o
}
hw= *_i32(a,uint32(e))
if hw<=ad{aI=aH
goto o
}
hx= *_i32(a,uint32(e)+4)
hy= *_i32(a,uint32(hx+ad<<2))
aI=hy
o:hz=Fn19201(m,f,aI)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if hz==0{ae=e
af=D
ag=c
ah=t
ai=j
aj=B
ak=i
al=d
am=C
goto h
}
cT=ad+1
if e==0{goto aR
}
hB= *_i32(a,uint32(e))
cU=hB
aS:if cT<cU{ad=cT
goto aQ
}
K:if E&64!=0{goto aT
}
aU:if E&20480!=0{a5=f
a6=e
a7=D
a8=c
a9=t
ba=j
bb=B
bc=i
bd=d
be=C
goto H
}
hE=Fn19207(m,f,t,E)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
if hE!=0{a5=f
a6=e
a7=D
a8=c
a9=t
ba=j
bb=B
bc=i
bd=d
be=C
goto H
}
ae=e
af=D
ag=c
ah=t
ai=j
aj=B
ak=i
al=d
am=C
goto h
aq:Fn17928(m)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
Fn17929(m,9131698,123,8662807)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
b2=0
Fn17930(m,33,127,b2,b2)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
a4=0
goto G
aV:g=Fn17099(m,24339560)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if g==0{goto aW
}
eK=m.G0
az=eK-16
m.G0=az
eL= *_i32(a,uint32(g))
eM=Fn17000(m,eL,1)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if eM==0{k=q
goto c
}
eO= *_i32(a,uint32(g)+4)
eP= *_i32(a,uint32(j)+28)
eQ=Fn19984(m,eO,eP)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if eQ==0{k=q
goto c
}
eS= *_i32(a,uint32(g)+4)
eT= *_i32(a,uint32(eS)+4)
Fn17052(m,eT)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
b5=Fn17050(m,j+4)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW= *_i32(a,uint32(g)+4)
*_i32(a,uint32(eW)+4)=b5
if b5==0{k=q
goto c
}
b6= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=b6+1
if base.B2i32(0<b6)==0{k=q
goto c
}
*_i32(a,uint32(g)+28)=d
eX= *_i32(a,uint32(g)+8)
eY= *_i32(a,uint32(b3))
eZ=Fn19055(m,eY)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
e1=Fn17141(m,eX,eZ,5,0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1==0{k=q
goto c
}
e3=Fn18588(m,d,9323131)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if e3==0{goto aX
}
aY:aA= -1
b7= *_i32(a,uint32(g)+8)
if b7==0{k=aA
goto c
}
b8= *_i32(a,uint32(b7))
if b8==0{k=aA
goto c
}
e7= *_i32(a,uint32(g)+16)
e8= *_i32(a,uint32(g)+28)
b9=Fn19065(m,b8)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if b9==0{k=aA
goto c
}
fa= *_i32(a,uint32(e8))
fb=Fn19077(m,az+12,b9,fa)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if fb==0{k=aA
goto c
}
fd= *_i32(a,uint32(az)+12)
fe=Fn19055(m,fd)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg=Fn17141(m,e7,fe,-1,0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
k=fg
c:m.G0=az+16
if k<=0{aF=g
goto l
}
fv= *_i32(a,uint32(f)+16)
fw=Fn19065(m,fv)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
switch fw-22{case 0,2:goto aZ
default:}
Fn17928(m)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
Fn17929(m,9134218,213,8662829)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
cg=0
Fn17930(m,33,113,cg,cg)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
aE=0
p:if aE!=0{l=g
goto at
}
aF=g
goto l
ar:eC= *_i32(a,uint32(ay)+12)
eD=Fn19057(m,eC)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
b3=Fn18477(m,eD)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if b3!=0{goto aV
}
Fn17928(m)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
Fn17929(m,9134218,407,8909112)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
b4=0
Fn17930(m,33,151,b4,b4)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
goto as
aW:aF=0
goto l
a0:fi=Fn18588(m,d,9328761)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi!=0{goto a1
}
cc= *_i32(a,uint32(d)+8)
if cc==0{goto q
}
cd= *_i32(a,uint32(cc)+92)
if cd==0{goto q
}
ce=1
cf=m.T0[cd].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,ce,0,g)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if 0<cf{k=ce
goto c
}
if cf== -2{goto q
}
Fn17928(m)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
Fn17929(m,9134218,388,8508390)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
aV=0
Fn17930(m,33,147,aV,aV)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
k=aV
goto c
aX:e5=Fn18588(m,d,9328846)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e5==0{goto a0
}
goto aY
a1:ca= *_i32(a,uint32(g)+16)
if ca!=0{goto a2
}
cb=1
a3:k=cb
goto c
a2:fk=Fn19055(m,6)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm=Fn17141(m,ca,fk,5,0)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
cb=fm
goto a3
q:Fn17928(m)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
Fn17929(m,9134218,392,8508390)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
aW=0
Fn17930(m,33,148,aW,aW)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
k=aW
goto c
aZ:fB= *_i32(a,uint32(g)+8)
aB= *_i32(a,uint32(fB))
ch= *_i32(a,uint32(f)+20)
fC= *_i32(a,uint32(ch)+16)
H= *_i32(a,uint32(ch)+4)
if H==0{goto a4
}
fD= *_i32(a,uint32(H))
ci=fD
a5:if 0<ci{goto a6
}
a7:O=Fn17099(m,24126696)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if O!=0{goto a8
}
a9:Fn17140(m,O)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
Fn17928(m)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
Fn17929(m,9134218,233,8662829)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
cq=0
Fn17930(m,33,524301,cq,cq)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
aE=0
goto p
L:if f!=0{goto ba
}
cs=0
bb: *_i32(a,uint32(g)+32)=cs
f1=Fn19448(m,fC,g)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
aE=f1
goto p
a4:ci= -1
goto a5
a6:aa=0
bc:aC=0
if H==aC{aD=aC
goto r
}
if aa<0{aD=aC
goto r
}
fE= *_i32(a,uint32(H))
if fE<=aa{aD=aC
goto r
}
fF= *_i32(a,uint32(H)+4)
fG= *_i32(a,uint32(fF+aa<<2))
aD=fG
r:cj= *_i32(a,uint32(aD))
aX= *_i32(a,uint32(aB)+12)
fH= *_i32(a,uint32(cj)+12)
ck=aX-fH
if ck!=0{goto bd
}
if aX==0{goto be
}
fI= *_i32(a,uint32(aB)+16)
fJ= *_i32(a,uint32(cj)+16)
fK=Fn37983(m,fI,fJ,aX)
a=m.M
cl=fK
bf:cm=cl
bg:if cm==0{goto L
}
cn=aa+1
if H==0{goto bh
}
fL= *_i32(a,uint32(H))
co=fL
bi:if cn<co{aa=cn
goto bc
}
goto a7
bd:cl=ck
goto bf
be:cm=0
goto bg
bh:co= -1
goto bi
bj:cr=Fn19065(m,aB)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if cr!=0{goto bk
}
fV=Fn19072(m,aB)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
aY=fV
bl: *_i32(a,uint32(O))=aY
fX= *_i32(a,uint32(O)+4)
*_i32(a,uint32(fX))=5
if aY!=0{goto bm
}
bn:Fn17140(m,O)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
aE=0
goto p
a8:cp=Fn17099(m,24126376)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
*_i32(a,uint32(O)+4)=cp
if cp!=0{goto bj
}
goto a9
bk:fT=Fn19055(m,cr)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
aY=fT
goto bl
bm:fY=Fn19448(m,H,O)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if fY!=0{goto L
}
goto bn
ba:cs=f+24
goto bb
au:Fn17928(m)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
Fn17929(m,9131698,128,8662807)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
ct=0
Fn17930(m,33,124,ct,ct)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
a4=0
goto G
av:cu=f+24
goto aw
F:if E&256!=0{ac=l
goto i
}
cv= *_i32(a,uint32(l)+12)
cw=Fn19807(m,cv,50,-1)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if 0<=cw{goto bo
}
cx=0
bp:if cx!=0{goto bq
}
ge=Fn19055(m,21)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
gg=Fn19197(m,l,50,6,ge)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
cy=gg
br:if cy==0{h=0
goto b
}
if E&512==0{goto bs
}
bt:if E&32768==0{ac=l
goto i
}
P=Fn19204(m,f)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
if P==0{goto bu
}
g0= *_i32(a,uint32(P))
cD=g0
bv:if cD<=0{goto s
}
ab=0
bw:aG=0
if P==aG{Q=aG
goto t
}
if ab<0{Q=aG
goto t
}
g1= *_i32(a,uint32(P))
if g1<=ab{Q=aG
goto t
}
g2= *_i32(a,uint32(P)+4)
g3= *_i32(a,uint32(g2+ab<<2))
Q=g3
t:if l==Q{goto s
}
cE= *_i32(a,uint32(Q)+12)
if cE==0{goto bx
}
g4= *_i32(a,uint32(cE))
cF=g4
by:if 0<cF{goto bz
}
bA:cL=ab+1
if P==0{goto bB
}
hb= *_i32(a,uint32(P))
cM=hb
bC:if cL<cM{ab=cL
goto bw
}
s:Fn17928(m)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
Fn17929(m,9131698,205,8464341)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
cP=154
bD:a3=0
Fn17930(m,33,cP,a3,a3)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
h=a3
goto b
bo:ga=Fn19808(m,cv,cw)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc=Fn19816(m,ga,0)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
cx=gc
goto bp
bq:cy=0
goto br
bE:cQ=0
hl= *_i32(a,uint32(V)+8)
hm= *_i32(a,uint32(V))
hn=Fn19190(m,l,hl,hm)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if hn==0{h=cQ
goto b
}
if E&16384!=0{ac=l
goto i
}
hp=Fn19196(m,l)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if hp!=0{ac=l
goto i
}
h=cQ
goto b
bs:b=Fn19435(m)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if b!=0{goto bF
}
bG:if b==0{goto bH
}
gl=Fn19057(m,427)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
gn=Fn18474(m,gl)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
if gn!=0{goto bI
}
bJ:gs=Fn19208(m,b,982)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if gs==0{h=b
goto b
}
gu=Fn19208(m,b,983)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
if gu==0{h=b
goto b
}
gw=Fn19208(m,b,809)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
if gw==0{h=b
goto b
}
gy=Fn19209(m,b,813,-1)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
if gy==0{h=b
goto b
}
gA=Fn19209(m,b,423,-1)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if gA==0{h=b
goto b
}
gC=Fn19209(m,b,419,-1)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if gC==0{h=b
goto b
}
gE=Fn19209(m,b,44,-1)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if gE==0{h=b
goto b
}
gG=Fn19209(m,b,37,128)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if gG==0{h=b
goto b
}
gI=Fn19209(m,b,37,64)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if gI==0{h=b
goto b
}
gK=Fn19209(m,b,31,-1)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
if gK==0{h=b
goto b
}
gM=Fn19209(m,b,37,40)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
if gM==0{h=b
goto b
}
U=Fn17051(m)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
if U==0{goto bK
}
cA=U+8
cB=Fn17089(m,b,cA,24126776)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
*_i32(a,uint32(U))=cB
if 0<cB{goto bL
}
bM:Fn17052(m,U)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
aZ=1
M:if aZ==0{h=b
goto b
}
Fn19451(m,b,11087)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
goto bt
bF: *_i32(a,uint32(b)+24)=11813
goto bG
bH:Fn17928(m)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
Fn17929(m,9131698,144,8662807)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
cP=524303
goto bD
bI:gq=Fn19189(m,b,427,-1)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if gq==0{h=b
goto b
}
goto bJ
bK:Fn17928(m)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
Fn17929(m,9123816,28,8695899)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
cz=0
Fn17930(m,33,524301,cz,cz)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
aZ=0
goto M
bN:gV=Fn19197(m,l,167,16,U)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if gV!=0{goto bO
}
Fn17052(m,U)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
cC=0
bP:aZ=cC
goto M
bL:gT= *_i32(a,uint32(cA))
if gT!=0{goto bN
}
goto bM
bO:cC=1
goto bP
bu:cD= -1
goto bv
bQ:a1=0
cN= *_i32(a,uint32(Q)+12)
cO=Fn19807(m,cN,51,-1)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if cO<0{V=a1
goto u
}
hd=Fn19808(m,cN,cO)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
a2=Fn19816(m,hd,0)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if a2==0{V=a1
goto u
}
hg= *_i32(a,uint32(a2))
if hg!=4{V=a1
goto u
}
hh= *_i32(a,uint32(a2)+4)
V=hh
u:if V!=0{goto bE
}
goto s
bx:cF= -1
goto by
bz:g5= *_i32(a,uint32(l)+8)
cG= *_i32(a,uint32(g5))
g6= *_i32(a,uint32(Q)+8)
cH= *_i32(a,uint32(g6))
a0= *_i32(a,uint32(cG)+12)
g7= *_i32(a,uint32(cH)+12)
cI=a0-g7
if cI!=0{goto bR
}
if a0==0{goto bS
}
g8= *_i32(a,uint32(cG)+16)
g9= *_i32(a,uint32(cH)+16)
ha=Fn37983(m,g8,g9,a0)
a=m.M
cJ=ha
bT:cK=cJ
bU:if cK==0{goto bQ
}
goto bA
bR:cJ=cI
goto bT
bS:cK=0
goto bU
bB:cM= -1
goto bC
aO:cS= -1
goto aP
aR:cU= -1
goto aS
aT:cV=1
hC=Fn19198(m,f,cV,cV)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
goto aU
ay:cX=Fn17917(m)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
if cX!=0{goto bV
}
bW:bg=0
Fn10898(m,bg,2,9601186,bg)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
r=I
v=bg
w=u
o=n
x=A
s=J
y=K
z=L
goto e
bV:cY= *(*int32)(unsafe.Add(a,_consts[1]))
if cY==0{goto bX
}
W=cY
bY:c0=cX
bZ:hJ= *_i32(a,uint32(W)+64)
aJ=base.I32_rem_s(hJ+1,int32(16))
*_i32(a,uint32(W)+64)=aJ
hK= *_i32(a,uint32(W)+68)
if hK==aJ{goto b0
}
b1: *_i32(a,uint32(W+aJ<<2))=c0
c1=Fn17917(m)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if c1!=0{c0=c1
goto bZ
}
goto bW
bX:cZ=Fn11492(m,1,72)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=cZ
W=cZ
goto bY
b0:hL=base.I32_rem_s(base.I32_extend8_s(aJ+1),int32(16))
*_i32(a,uint32(W)+68)=hL
goto b1
m:h8= *_i32(a,uint32(n)+56)
h9=Fn19205(m,u,F,A,h8)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if h9==0{goto b2
}
*_i32(a,uint32(cW))=3
r=I
v=F
w=u
o=n
x=A
s=J
y=K
z=L
goto e
aA:aK=c4
c6=R+16
goto aB
J:di=c5-1
if di!=0{R=c6
c4=aK
c5=di
goto az
}
goto m
aC:if c7==0{goto J
}
c8=Fn13649(m,R)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
if c8!=0{G=c8
goto I
}
r=I
v=F
w=u
o=n
x=A
s=J
y=K
z=L
goto e
aD:c9=20
*_i32(a,uint32(n)+52)=G+c9
*_i32(a,uint32(n)+48)=aK+c9
hW=Fn17237(m,u,9740193,n+48)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
da=hW
goto aE
aF:Fn38023(m,G)
a=m.M
goto n
aG:df=Fn11492(m,1,72)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=df
X=df
goto aH
aJ:h6=base.I32_rem_s(base.I32_extend8_s(aL+1),int32(16))
*_i32(a,uint32(X)+68)=h6
goto aK
b2:dj=Fn17917(m)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
if dj==0{r=I
v=F
w=u
o=n
x=A
s=J
y=K
z=L
goto e
}
dk= *(*int32)(unsafe.Add(a,_consts[1]))
if dk==0{goto b3
}
Y=dk
b4:dm=dj
b5:id= *_i32(a,uint32(Y)+64)
aM=base.I32_rem_s(id+1,int32(16))
*_i32(a,uint32(Y)+64)=aM
ie= *_i32(a,uint32(Y)+68)
if ie==aM{goto b6
}
b7: *_i32(a,uint32(Y+aM<<2))=dm
dn=Fn17917(m)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
if dn!=0{dm=dn
goto b5
}
r=I
v=F
w=u
o=n
x=A
s=J
y=K
z=L
goto e
b3:dl=Fn11492(m,1,72)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=dl
Y=dl
goto b4
b6:ig=base.I32_rem_s(base.I32_extend8_s(aM+1),int32(16))
*_i32(a,uint32(Y)+68)=ig
goto b7
ah:Fn19451(m,r,219)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
goto A
goto A
}
func Fn2602(m*base.Module,l0 int32,l1 float64,l2 float64,l3 int32,l4 int32)int32{a:=m.M
var aD,bj,aE,bk,aF,bl,U,V,W,X,q,de,df,dg,dh,di float64
var dj,dk,dl,aG,aH,aI,aJ,bm,bn,bo,bp,bq,dm,Y,br,bs float64
var bt,bu,bv,bw,bx,by,dn,Z,bz,bA,bB,bC,L,N,O,P float64
var bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO float64
var do,j,c,b,aa,aK,dp,bP,bQ,bR,n,aL,dq,bS,bT,bU int32
var o,dr,bV,bW,ds,dt,du,dv,dw,dx,bX,dy,bY,dz,bZ,dA int32
var b0,b1,b2,dB,dC,dD,dE,dF,dG,dH,dI,b3,dJ,b4,ab,dK int32
var dL,dM,dN,dO,aM,b5,dP,dQ,b6,dR,dS,dT,b7,dU,b8,dV int32
var b9,dW,ca,z,cb,dX,aN,cc,dY,dZ,cd,d0,d1,d2,d3,d4 int32
var ce,d5,cf,ac,aO,ad,cg,d6,d7,d8,ae,aP,aQ,d9,ea,eb int32
var ch,ec,ci,ed,cj,ee,ck,A,cl,ef,af,eg,eh,ei,ej,s int32
var cm,ek,ag,aR,ah,cn,el,em,en,ai,aS,aT,eo,ep,eq,er int32
var es,co,et,cp,aU,aj,aV,ak,cq,eu,ev,ew,aW,aX,aY,al int32
var ex,ey,ez,cr,eA,cs,eB,ct,eC,cu,B,cv,cw,cx,eD,am int32
var eE,eF,eG,eH,t,cy,eI,aZ,an,a0,ao,cz,eJ,eK,eL,a1 int32
var a2,a3,ap,eM,eN,eO,eP,eQ,cA,eR,cB,cC,C,D,a4,E int32
var aq,ar,cD,eS,eT,eU,F,G,cE,H,as,at,eV,eW,eX,cF int32
var eY,cG,eZ,cH,e0,cI,au,e1,e2,e3,e4,u,cJ,e5,I,J int32
var a5,K,av,cK,e6,e7,e8,v,w,cL,x,aw,e9,fa,fb,fc int32
var fd,cM,fe,cN,ax,ff,fg,fh,fi,d,e,f,g,Q,ay,cO int32
var cP,a6,cQ,R,az,cR,cS,a7,cT,S,aA,cU,cV,a8,cW,T int32
var cX,cY,a9,cZ,c0,c1,c2,p,aB,ba,bb,c3,bc,c4,bd,fj int32
var i,y,be,bf,c5,c6,fk,fl,fm,fn,fo,fp,fq,fr,c7,fs int32
var c8,l,bg,c9,r,bh,da,db,ft,fu,fv,fw,fx,fy,fz,fA int32
var dc,fB,aC,fC,fD,fE,fF,k,bi,dd,h int32
aD=float64(0)
do=m.G0
j=do-128
m.G0=j
c=base.I32_trunc_sat_f64_s(l2)
b=base.I32_trunc_sat_f64_s(l1)
aa= *_i32(a,uint32(l0)+uint32(_consts[3]))
switch aa-16{case 0:goto w
default:case 5:goto x
}
c0=l0+7296
if int32(base.Ui32(int32(4194361))>>(uint(aa)%32))&1!=0{goto y
}
c1=c0
z:if uint32(aa)<23{goto A
}
c2=c0
B:p= *_i32(a,uint32(c2))
if p==0{goto C
}
aB=1
ba=b-aB
q=float64(1)
de=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(ba),l1),q)
a=m.M
*_f64(a,uint32(j)+32)=de
bb=c-aB
df=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(bb),l2),q)
a=m.M
*_f64(a,uint32(j))=df
dg=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(b),l1),q)
a=m.M
*_f64(a,uint32(j)+40)=dg
dh=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(c),l2),q)
a=m.M
*_f64(a,uint32(j)+8)=dh
di=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(b+aB),l1),q)
a=m.M
*_f64(a,uint32(j)+48)=di
dj=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(c+aB),l2),q)
a=m.M
*_f64(a,uint32(j)+16)=dj
c3=2
bc=b+c3
dk=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(bc),l1),q)
a=m.M
*_f64(a,uint32(j)+56)=dk
c4=c+c3
dl=m.T0[p].(func(*base.Module,float64,float64)float64)(m,base.F64_sub(base.F64_convert_i32_s(c4),l2),q)
a=m.M
*_f64(a,uint32(j)+24)=dl
if l3== -1{goto D
}
bd=l3
E:fj= *_i32(a,uint32(l0)+uint32(_consts[4]))
aG=float64(0)
i=bb
aH=aD
aI=aD
aJ=aD
F:bm= *_f64(a,uint32(j+(i-bb)<<3))
if fj!=0{goto G
}
bv=aG
r=ba
bh=j+32
bw=aH
bx=aI
by=aJ
H:if l4!=0{goto I
}
J:fv= *_i32(a,uint32(l0)+uint32(_consts[5]))
if i<fv{k=l3
goto c
}
fw= *_i32(a,uint32(l0)+uint32(_consts[6]))
if fw<i{k=l3
goto c
}
fx= *_i32(a,uint32(l0)+uint32(_consts[7]))
if r<fx{k=l3
goto c
}
fy= *_i32(a,uint32(l0)+uint32(_consts[8]))
if fy<r{k=l3
goto c
}
fz= *_i32(a,uint32(l0))
fA= *_i32(a,uint32(fz+i<<2))
dc=int32(*_u8(a,uint32(fA+r)))
fB= *_i32(a,uint32(l0)+uint32(_consts[10]))
if dc==fB{k=bd
goto c
}
aC=dc<<2
fC= *_i32(a,uint32(l0+16+aC))
fD= *_i32(a,uint32(aC+(l0+6200)))
fE= *_i32(a,uint32(aC+(l0+1040)))
fF= *_i32(a,uint32(aC+(l0+2064)))
k=fC<<16+fD<<24+fE<<8+fF
c:dn= *_f64(a,uint32(bh))
Z=base.F64_mul(bm,dn)
bi=255
bz=base.F64_add(bx,base.F64_mul(Z,base.F64_convert_i32_u(k&bi)))
bA=base.F64_add(bw,base.F64_mul(Z,base.F64_convert_i32_u(int32(uint32(k)>>24)&127)))
dd=8
bB=base.F64_add(by,base.F64_mul(Z,base.F64_convert_i32_u(int32(uint32(k)>>(uint(dd)%32))&bi)))
bC=base.F64_add(bv,base.F64_mul(Z,base.F64_convert_i32_u(int32(uint32(k)>>16)&bi)))
if r<bc{bv=bC
r=r+1
bh=bh+dd
bw=bA
bx=bz
by=bB
goto H
}
L=bC
N=bA
O=bz
P=bB
K:if i<c4{aG=L
i=i+1
aH=N
aI=O
aJ=P
goto F
}
bD=float64(0)
if base.F64_lt(O,bD)!=0{goto L
}
bE=O
M:if base.F64_gt(O,float64(255))!=0{goto N
}
bF=base.F64_add(bE,float64(0.5))
O:bG=float64(0)
if base.F64_lt(P,bG)!=0{goto P
}
bH=P
Q:if base.F64_gt(P,float64(255))!=0{goto R
}
bI=base.F64_add(bH,float64(0.5))
S:bJ=float64(0)
if base.F64_lt(N,bJ)!=0{goto T
}
bK=N
U:if base.F64_gt(N,float64(127))!=0{goto V
}
bL=base.F64_add(bK,float64(0.5))
W:bM=float64(0)
if base.F64_lt(L,bM)!=0{goto X
}
bN=L
Y:if base.F64_gt(L,float64(255))!=0{goto Z
}
bO=base.F64_add(bN,float64(0.5))
aa:h=base.I32_trunc_sat_f64_s(bF)+base.I32_trunc_sat_f64_s(bI)<<8+base.I32_trunc_sat_f64_s(bL)<<24+base.I32_trunc_sat_f64_s(bO)<<16
a:m.G0=j+128
return h
x:dO= *_i32(a,uint32(l0)+uint32(_consts[4]))
if dO==1{goto ab
}
if l4!=0{goto ac
}
ad:cd= *_i32(a,uint32(l0)+uint32(_consts[5]))
if c<cd{s=l3
goto e
}
d0= *_i32(a,uint32(l0)+uint32(_consts[6]))
if d0<c{s=l3
goto e
}
d1= *_i32(a,uint32(l0)+uint32(_consts[7]))
if b<d1{s=l3
goto e
}
d2= *_i32(a,uint32(l0)+uint32(_consts[8]))
if d2<b{s=l3
goto e
}
d3= *_i32(a,uint32(l0))
d4= *_i32(a,uint32(d3+c<<2))
ce=int32(*_u8(a,uint32(d4+b)))
d5= *_i32(a,uint32(l0)+uint32(_consts[10]))
if ce!=d5{goto ae
}
if l3== -1{goto af
}
cf=l3
ag:s=cf
e:cm=b-1
if l4==0{ai=cm
aS=s
aT=cd
goto ah
}
ek= *_i32(a,uint32(l4))
ag=cm
aR=s
ah=ek
ai:if ag<ah{goto h
}
cn= *_i32(a,uint32(l4)+4)
if c<cn{goto h
}
el= *_i32(a,uint32(l4)+8)
if el+ah<=ag{goto h
}
em= *_i32(a,uint32(l4)+12)
if em+cn<=c{goto h
}
en= *_i32(a,uint32(l0)+uint32(_consts[5]))
ai=ag
aS=aR
aT=en
ah:if c<aT{t=l3
goto f
}
eo= *_i32(a,uint32(l0)+uint32(_consts[6]))
if eo<c{t=l3
goto f
}
ep= *_i32(a,uint32(l0)+uint32(_consts[7]))
if ai<ep{t=l3
goto f
}
eq= *_i32(a,uint32(l0)+uint32(_consts[8]))
if eq<ai{t=l3
goto f
}
er= *_i32(a,uint32(l0))
es= *_i32(a,uint32(er+c<<2))
co=int32(*_u8(a,uint32(es+ai)))
et= *_i32(a,uint32(l0)+uint32(_consts[10]))
if co!=et{goto aj
}
if l3== -1{goto ak
}
cp=l3
al:t=cp
f:cy=c-1
if l4==0{a1=aS
a2=aT
a3=t
ap=cy
goto am
}
eI= *_i32(a,uint32(l4))
aZ=aS
an=eI
a0=t
ao=cy
an:if b<an{goto i
}
cz= *_i32(a,uint32(l4)+4)
if ao<cz{goto i
}
eJ= *_i32(a,uint32(l4)+8)
if eJ+an<=b{goto i
}
eK= *_i32(a,uint32(l4)+12)
if eK+cz<=ao{goto i
}
eL= *_i32(a,uint32(l0)+uint32(_consts[5]))
a1=aZ
a2=eL
a3=a0
ap=ao
am:if ap<a2{u=l3
goto g
}
eM= *_i32(a,uint32(l0)+uint32(_consts[6]))
if eM<ap{u=l3
goto g
}
eN= *_i32(a,uint32(l0)+uint32(_consts[7]))
if b<eN{u=l3
goto g
}
eO= *_i32(a,uint32(l0)+uint32(_consts[8]))
if eO<b{u=l3
goto g
}
eP= *_i32(a,uint32(l0))
eQ= *_i32(a,uint32(eP+ap<<2))
cA=int32(*_u8(a,uint32(eQ+b)))
eR= *_i32(a,uint32(l0)+uint32(_consts[10]))
if cA!=eR{goto ao
}
if l3== -1{goto ap
}
cB=l3
aq:u=cB
g:cJ=c-1
if l4==0{v=u
w=a1
cL=a2
x=a3
aw=cJ
goto ar
}
e5= *_i32(a,uint32(l4))
I=u
J=a1
a5=e5
K=a3
av=cJ
as:if b<a5{d=l3
e=I
f=J
g=K
goto b
}
cK= *_i32(a,uint32(l4)+4)
if av<cK{d=l3
e=I
f=J
g=K
goto b
}
e6= *_i32(a,uint32(l4)+8)
if e6+a5<=b{d=l3
e=I
f=J
g=K
goto b
}
e7= *_i32(a,uint32(l4)+12)
if e7+cK<=av{d=l3
e=I
f=J
g=K
goto b
}
e8= *_i32(a,uint32(l0)+uint32(_consts[5]))
v=I
w=J
cL=e8
x=K
aw=av
ar:if aw<cL{d=l3
e=v
f=w
g=x
goto b
}
e9= *_i32(a,uint32(l0)+uint32(_consts[6]))
if e9<aw{d=l3
e=v
f=w
g=x
goto b
}
fa= *_i32(a,uint32(l0)+uint32(_consts[7]))
if b<fa{d=l3
e=v
f=w
g=x
goto b
}
fb= *_i32(a,uint32(l0)+uint32(_consts[8]))
if fb<b{d=l3
e=v
f=w
g=x
goto b
}
fc= *_i32(a,uint32(l0))
fd= *_i32(a,uint32(fc+aw<<2))
cM=int32(*_u8(a,uint32(fd+b)))
fe= *_i32(a,uint32(l0)+uint32(_consts[10]))
if cM==fe{goto at
}
ax=l0+cM<<2
ff= *_i32(a,uint32(ax)+16)
fg= *_i32(a,uint32(ax)+uint32(_consts[11]))
fh= *_i32(a,uint32(ax)+1040)
fi= *_i32(a,uint32(ax)+2064)
d=ff<<16+fg<<24+fh<<8+fi
e=v
f=w
g=x
b:Q=127
bj=float64(1)
aE=base.F64_sub(l1,base.F64_convert_i32_s(b))
bk=base.F64_sub(bj,aE)
aF=base.F64_sub(l2,base.F64_convert_i32_s(c))
bl=base.F64_sub(bj,aF)
U=base.F64_mul(bk,bl)
ay=24
V=base.F64_mul(aE,bl)
W=base.F64_mul(aE,aF)
X=base.F64_mul(bk,aF)
cO=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(U,base.F64_convert_i32_u(int32(uint32(d)>>(uint(ay)%32))&Q)),base.F64_add(base.F64_mul(V,base.F64_convert_i32_u(int32(uint32(e)>>(uint(ay)%32))&Q)),base.F64_add(base.F64_mul(W,base.F64_convert_i32_u(int32(uint32(f)>>(uint(ay)%32))&Q)),base.F64_mul(X,base.F64_convert_i32_u(int32(uint32(g)>>(uint(ay)%32))&Q))))))
cP=0
if cP<cO{goto au
}
a6=cP
av:if 127<=a6{goto aw
}
cQ=a6
ax:R=255
az=16
cR=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(U,base.F64_convert_i32_u(int32(uint32(d)>>(uint(az)%32))&R)),base.F64_add(base.F64_mul(V,base.F64_convert_i32_u(int32(uint32(e)>>(uint(az)%32))&R)),base.F64_add(base.F64_mul(W,base.F64_convert_i32_u(int32(uint32(f)>>(uint(az)%32))&R)),base.F64_mul(X,base.F64_convert_i32_u(int32(uint32(g)>>(uint(az)%32))&R))))))
cS=0
if cS<cR{goto ay
}
a7=cS
az:if 255<=a7{goto aA
}
cT=a7
aB:S=255
aA=8
cU=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(U,base.F64_convert_i32_u(int32(uint32(d)>>(uint(aA)%32))&S)),base.F64_add(base.F64_mul(V,base.F64_convert_i32_u(int32(uint32(e)>>(uint(aA)%32))&S)),base.F64_add(base.F64_mul(W,base.F64_convert_i32_u(int32(uint32(f)>>(uint(aA)%32))&S)),base.F64_mul(X,base.F64_convert_i32_u(int32(uint32(g)>>(uint(aA)%32))&S))))))
cV=0
if cV<cU{goto aC
}
a8=cV
aD:if 255<=a8{goto aE
}
cW=a8
aF:T=255
cX=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(U,base.F64_convert_i32_u(d&T)),base.F64_add(base.F64_mul(V,base.F64_convert_i32_u(e&T)),base.F64_add(base.F64_mul(W,base.F64_convert_i32_u(f&T)),base.F64_mul(X,base.F64_convert_i32_u(g&T))))))
cY=0
if cY<cX{goto aG
}
a9=cY
aH:if 255<=a9{goto aI
}
cZ=a9
aJ:h=cQ<<24|cT<<16|cW<<8|cZ
goto a
w:aK=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(l2,float64(0.5))))
dp= *_i32(a,uint32(l0)+8)
bP=dp-1
if aK<bP{goto aK
}
bQ=bP
aL:bR=0
if bR<=aK{goto aM
}
n=bR
aN:aL=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(l1,float64(0.5))))
dq= *_i32(a,uint32(l0)+4)
bS=dq-1
if aL<bS{goto aO
}
bT=bS
aP:bU=0
if bU<=aL{goto aQ
}
o=bU
aR:dr= *_i32(a,uint32(l0)+uint32(_consts[4]))
if dr==1{goto aS
}
if l4!=0{goto aT
}
aU:dD= *_i32(a,uint32(l0)+uint32(_consts[5]))
if n<dD{h=l3
goto a
}
dE= *_i32(a,uint32(l0)+uint32(_consts[6]))
if dE<n{h=l3
goto a
}
dF= *_i32(a,uint32(l0)+uint32(_consts[7]))
if o<dF{h=l3
goto a
}
dG= *_i32(a,uint32(l0)+uint32(_consts[8]))
if dG<o{h=l3
goto a
}
dH= *_i32(a,uint32(l0))
dI= *_i32(a,uint32(dH+n<<2))
b3=int32(*_u8(a,uint32(dI+o)))
dJ= *_i32(a,uint32(l0)+uint32(_consts[10]))
if b3==dJ{goto aV
}
ab=l0+b3<<2
dK= *_i32(a,uint32(ab)+16)
dL= *_i32(a,uint32(ab)+uint32(_consts[11]))
dM= *_i32(a,uint32(ab)+1040)
dN= *_i32(a,uint32(ab)+2064)
h=dK<<16+dL<<24+dM<<8+dN
goto a
aK:bQ=aK
goto aL
aM:n=bQ
goto aN
aO:bT=aL
goto aP
aQ:o=bT
goto aR
aS:if l4!=0{goto aW
}
aX:du= *_i32(a,uint32(l0)+uint32(_consts[5]))
if n<du{h=l3
goto a
}
dv= *_i32(a,uint32(l0)+uint32(_consts[6]))
if dv<n{h=l3
goto a
}
dw= *_i32(a,uint32(l0)+uint32(_consts[7]))
if o<dw{h=l3
goto a
}
dx= *_i32(a,uint32(l0)+uint32(_consts[8]))
if dx<o{h=l3
goto a
}
if l3== -1{goto aY
}
bX=l3
aZ:dy= *_i32(a,uint32(l0)+uint32(_consts[9]))
bY=2
dz= *_i32(a,uint32(dy+n<<(uint(bY)%32)))
bZ= *_i32(a,uint32(dz+o<<(uint(bY)%32)))
dA= *_i32(a,uint32(l0)+uint32(_consts[10]))
if bZ==dA{goto a0
}
b0=bZ
a1:h=b0
goto a
aW:bV= *_i32(a,uint32(l4))
if o<bV{h=l3
goto a
}
bW= *_i32(a,uint32(l4)+4)
if n<bW{h=l3
goto a
}
ds= *_i32(a,uint32(l4)+8)
if ds+bV<=o{h=l3
goto a
}
dt= *_i32(a,uint32(l4)+12)
if dt+bW<=n{h=l3
goto a
}
goto aX
aY:bX=2130706432
goto aZ
a0:b0=bX
goto a1
aT:b1= *_i32(a,uint32(l4))
if o<b1{h=l3
goto a
}
b2= *_i32(a,uint32(l4)+4)
if n<b2{h=l3
goto a
}
dB= *_i32(a,uint32(l4)+8)
if dB+b1<=o{h=l3
goto a
}
dC= *_i32(a,uint32(l4)+12)
if dC+b2<=n{h=l3
goto a
}
goto aU
aV:if l3== -1{goto a2
}
b4=l3
a3:h=b4
goto a
a2:b4=2130706432
goto a3
ao:au=l0+cA<<2
e1= *_i32(a,uint32(au)+16)
e2= *_i32(a,uint32(au)+uint32(_consts[11]))
e3= *_i32(a,uint32(au)+1040)
e4= *_i32(a,uint32(au)+2064)
u=e1<<16+e2<<24+e3<<8+e4
goto g
i:I=l3
J=aZ
a5=an
K=a0
av=c-1
goto as
q:if at<cE{d=l3
e=F
f=G
g=H
goto b
}
eV= *_i32(a,uint32(l0)+uint32(_consts[6]))
if eV<at{d=l3
e=F
f=G
g=H
goto b
}
eW= *_i32(a,uint32(l0)+uint32(_consts[7]))
if as<eW{d=l3
e=F
f=G
g=H
goto b
}
eX= *_i32(a,uint32(l0)+uint32(_consts[8]))
if eX<as{d=l3
e=F
f=G
g=H
goto b
}
if l3== -1{goto a4
}
cF=l3
a5:eY= *_i32(a,uint32(l0)+uint32(_consts[9]))
cG=2
eZ= *_i32(a,uint32(eY+at<<(uint(cG)%32)))
cH= *_i32(a,uint32(eZ+as<<(uint(cG)%32)))
e0= *_i32(a,uint32(l0)+uint32(_consts[10]))
if cH==e0{goto a6
}
cI=cH
a7:d=cI
e=F
f=G
g=H
goto b
r:if aq<a4{d=l3
e=C
f=D
g=E
goto b
}
cD= *_i32(a,uint32(l4)+4)
if ar<cD{d=l3
e=C
f=D
g=E
goto b
}
eS= *_i32(a,uint32(l4)+8)
if eS+a4<=aq{d=l3
e=C
f=D
g=E
goto b
}
eT= *_i32(a,uint32(l4)+12)
if eT+cD<=ar{d=l3
e=C
f=D
g=E
goto b
}
eU= *_i32(a,uint32(l0)+uint32(_consts[5]))
F=C
G=D
cE=eU
H=E
as=aq
at=ar
goto q
j:cC=1
C=l3
D=aU
a4=aj
E=aV
aq=b-cC
ar=c-cC
goto r
aj:am=l0+co<<2
eE= *_i32(a,uint32(am)+16)
eF= *_i32(a,uint32(am)+uint32(_consts[11]))
eG= *_i32(a,uint32(am)+1040)
eH= *_i32(a,uint32(am)+2064)
t=eE<<16+eF<<24+eG<<8+eH
goto f
h:aZ=aR
an=ah
a0=l3
ao=c-1
goto an
s:if al<aX{B=l3
goto k
}
ex= *_i32(a,uint32(l0)+uint32(_consts[6]))
if ex<al{B=l3
goto k
}
ey= *_i32(a,uint32(l0)+uint32(_consts[7]))
if b<ey{B=l3
goto k
}
ez= *_i32(a,uint32(l0)+uint32(_consts[8]))
if ez<b{B=l3
goto k
}
if l3== -1{goto a8
}
cr=l3
a9:eA= *_i32(a,uint32(l0)+uint32(_consts[9]))
cs=2
eB= *_i32(a,uint32(eA+al<<(uint(cs)%32)))
ct= *_i32(a,uint32(eB+b<<(uint(cs)%32)))
eC= *_i32(a,uint32(l0)+uint32(_consts[10]))
if ct==eC{goto ba
}
cu=ct
bb:B=cu
k:cv=1
cw=c-cv
cx=b-cv
if l4==0{F=B
G=aW
cE=aX
H=aY
as=cx
at=cw
goto q
}
eD= *_i32(a,uint32(l4))
C=B
D=aW
a4=eD
E=aY
aq=cx
ar=cw
goto r
t:if b<aj{goto j
}
cq= *_i32(a,uint32(l4)+4)
if ak<cq{goto j
}
eu= *_i32(a,uint32(l4)+8)
if eu+aj<=b{goto j
}
ev= *_i32(a,uint32(l4)+12)
if ev+cq<=ak{goto j
}
ew= *_i32(a,uint32(l0)+uint32(_consts[5]))
aW=aU
aX=ew
aY=aV
al=ak
goto s
l:aU=aO
aj=ad
aV=l3
ak=c-1
goto t
ae:af=l0+ce<<2
eg= *_i32(a,uint32(af)+16)
eh= *_i32(a,uint32(af)+uint32(_consts[11]))
ei= *_i32(a,uint32(af)+1040)
ej= *_i32(a,uint32(af)+2064)
s=eg<<16+eh<<24+ei<<8+ej
goto e
m:ag=b-1
aR=l3
ah=aN
goto ai
u:if c<aQ{A=l3
goto n
}
d9= *_i32(a,uint32(l0)+uint32(_consts[6]))
if d9<c{A=l3
goto n
}
ea= *_i32(a,uint32(l0)+uint32(_consts[7]))
if ae<ea{A=l3
goto n
}
eb= *_i32(a,uint32(l0)+uint32(_consts[8]))
if eb<ae{A=l3
goto n
}
if l3== -1{goto bc
}
ch=l3
bd:ec= *_i32(a,uint32(l0)+uint32(_consts[9]))
ci=2
ed= *_i32(a,uint32(ec+c<<(uint(ci)%32)))
cj= *_i32(a,uint32(ed+ae<<(uint(ci)%32)))
ee= *_i32(a,uint32(l0)+uint32(_consts[10]))
if cj==ee{goto be
}
ck=cj
bf:A=ck
n:cl=c-1
if l4==0{aW=aP
aX=aQ
aY=A
al=cl
goto s
}
ef= *_i32(a,uint32(l4))
aU=aP
aj=ef
aV=A
ak=cl
goto t
v:if ac<ad{goto l
}
cg= *_i32(a,uint32(l4)+4)
if c<cg{goto l
}
d6= *_i32(a,uint32(l4)+8)
if d6+ad<=ac{goto l
}
d7= *_i32(a,uint32(l4)+12)
if d7+cg<=c{goto l
}
d8= *_i32(a,uint32(l0)+uint32(_consts[5]))
ae=ac
aP=aO
aQ=d8
goto u
o:ac=b-1
aO=l3
ad=aM
goto v
ab:if l4!=0{goto bg
}
bh:b6= *_i32(a,uint32(l0)+uint32(_consts[5]))
if c<b6{z=l3
goto p
}
dR= *_i32(a,uint32(l0)+uint32(_consts[6]))
if dR<c{z=l3
goto p
}
dS= *_i32(a,uint32(l0)+uint32(_consts[7]))
if b<dS{z=l3
goto p
}
dT= *_i32(a,uint32(l0)+uint32(_consts[8]))
if dT<b{z=l3
goto p
}
if l3== -1{goto bi
}
b7=l3
bj:dU= *_i32(a,uint32(l0)+uint32(_consts[9]))
b8=2
dV= *_i32(a,uint32(dU+c<<(uint(b8)%32)))
b9= *_i32(a,uint32(dV+b<<(uint(b8)%32)))
dW= *_i32(a,uint32(l0)+uint32(_consts[10]))
if b9==dW{goto bk
}
ca=b9
bl:z=ca
p:cb=b-1
if l4==0{ae=cb
aP=z
aQ=b6
goto u
}
dX= *_i32(a,uint32(l4))
ac=cb
aO=z
ad=dX
goto v
bg:aM= *_i32(a,uint32(l4))
if b<aM{goto o
}
b5= *_i32(a,uint32(l4)+4)
if c<b5{goto o
}
dP= *_i32(a,uint32(l4)+8)
if dP+aM<=b{goto o
}
dQ= *_i32(a,uint32(l4)+12)
if dQ+b5<=c{goto o
}
goto bh
bi:b7=2130706432
goto bj
bk:ca=b7
goto bl
ac:aN= *_i32(a,uint32(l4))
if b<aN{goto m
}
cc= *_i32(a,uint32(l4)+4)
if c<cc{goto m
}
dY= *_i32(a,uint32(l4)+8)
if dY+aN<=b{goto m
}
dZ= *_i32(a,uint32(l4)+12)
if dZ+cc<=c{goto m
}
goto ad
af:cf=2130706432
goto ag
bc:ch=2130706432
goto bd
be:ck=ch
goto bf
ak:cp=2130706432
goto al
a8:cr=2130706432
goto a9
ba:cu=cr
goto bb
ap:cB=2130706432
goto aq
a4:cF=2130706432
goto a5
a6:cI=cF
goto a7
at:if l3== -1{goto bm
}
cN=l3
bn:d=cN
e=v
f=w
g=x
goto b
bm:cN=2130706432
goto bn
au:a6=cO
goto av
aw:cQ=Q
goto ax
ay:a7=cR
goto az
aA:cT=R
goto aB
aC:a8=cU
goto aD
aE:cW=S
goto aF
aG:a9=cX
goto aH
aI:cZ=T
goto aJ
y:c1=aa<<2+21253484
goto z
A:c2=c1
goto B
C:h= -1
goto a
D:bd=2130706432
goto E
G:bn=aG
y=ba
be=j+32
bf=b<<2-4
bo=aH
bp=aI
bq=aJ
bo:if l4!=0{goto bp
}
bq:fm= *_i32(a,uint32(l0)+uint32(_consts[5]))
if i<fm{l=l3
goto d
}
fn= *_i32(a,uint32(l0)+uint32(_consts[6]))
if fn<i{l=l3
goto d
}
fo= *_i32(a,uint32(l0)+uint32(_consts[7]))
if y<fo{l=l3
goto d
}
fp= *_i32(a,uint32(l0)+uint32(_consts[8]))
if fp<y{l=l3
goto d
}
fq= *_i32(a,uint32(l0)+uint32(_consts[9]))
fr= *_i32(a,uint32(fq+i<<2))
c7= *_i32(a,uint32(fr+bf))
fs= *_i32(a,uint32(l0)+uint32(_consts[10]))
if c7==fs{goto br
}
c8=c7
bs:l=c8
d:dm= *_f64(a,uint32(be))
Y=base.F64_mul(bm,dm)
bg=255
br=base.F64_add(bp,base.F64_mul(Y,base.F64_convert_i32_u(l&bg)))
bs=base.F64_add(bo,base.F64_mul(Y,base.F64_convert_i32_u(int32(uint32(l)>>24)&127)))
c9=8
bt=base.F64_add(bq,base.F64_mul(Y,base.F64_convert_i32_u(int32(uint32(l)>>(uint(c9)%32))&bg)))
bu=base.F64_add(bn,base.F64_mul(Y,base.F64_convert_i32_u(int32(uint32(l)>>16)&bg)))
if y<bc{bn=bu
y=y+1
be=be+c9
bf=bf+4
bo=bs
bp=br
bq=bt
goto bo
}
L=bu
N=bs
O=br
P=bt
goto K
bp:c5= *_i32(a,uint32(l4))
if y<c5{l=l3
goto d
}
c6= *_i32(a,uint32(l4)+4)
if i<c6{l=l3
goto d
}
fk= *_i32(a,uint32(l4)+8)
if fk+c5<=y{l=l3
goto d
}
fl= *_i32(a,uint32(l4)+12)
if fl+c6<=i{l=l3
goto d
}
goto bq
br:c8=bd
goto bs
I:da= *_i32(a,uint32(l4))
if r<da{k=l3
goto c
}
db= *_i32(a,uint32(l4)+4)
if i<db{k=l3
goto c
}
ft= *_i32(a,uint32(l4)+8)
if ft+da<=r{k=l3
goto c
}
fu= *_i32(a,uint32(l4)+12)
if fu+db<=i{k=l3
goto c
}
goto J
L:bE=bD
goto M
N:bF=float64(255.5)
goto O
P:bH=bG
goto Q
R:bI=float64(255.5)
goto S
T:bK=bJ
goto U
V:bL=float64(127.5)
goto W
X:bN=bM
goto Y
Z:bO=float64(255.5)
goto aa
}
func Fn5856(m*base.Module,l0 int32){a:=m.M
var U,aK,b,V,T,c,aL,W,aM,aN,aO,aP,aQ,aR,d,aS int32
var X,aT,aU,aV,aW,aX,aY,e,aZ,Y,a0,a1,a2,a3,a4,a5 int32
var f,a6,Z,a7,a8,a9,ba,bb,bc,g,bd,aa,be,bf,bg,bh int32
var bi,bj,h,bk,ab,bl,bm,bn,bo,bp,bq,i,br,ac,bs,bt int32
var bu,bv,bw,bx,j,by,ad,bz,bA,bB,bC,bD,bE,k,bF,ae int32
var bG,bH,bI,bJ,bK,bL,l,bM,af,bN,bO,bP,bQ,bR,bS,n int32
var bT,ag,bU,bV,bW,bX,bY,bZ,o,b0,ah,b1,b2,b3,b4,b5 int32
var b6,p,b7,ai,b8,b9,ca,cb,cc,cd,q,ce,aj,cf,cg,ch int32
var ci,cj,ck,r,cl,ak,cm,cn,co,cp,cq,cr,s,cs,al,ct int32
var cu,cv,cw,cx,cy,t,cz,am,cA,cB,cC,cD,cE,cF,u,cG int32
var an,cH,cI,cJ,cK,cL,cM,v,cN,ao,cO,cP,cQ,cR,cS,cT int32
var w,cU,ap,cV,cW,cX,cY,cZ,c0,x,c1,aq,c2,c3,c4,c5 int32
var c6,c7,y,c8,ar,c9,da,db,dc,dd,de,z,df,as,dg,dh int32
var di,dj,dk,dl,A,dm,at,dn,do,dp,dq,dr,ds,B,dt,au int32
var du,dv,dw,dx,dy,dz,C,dA,av,dB,dC,dD,dE,dF,dG,D int32
var dH,aw,dI,dJ,dK,dL,dM,dN,E,dO,ax,dP,dQ,dR,dS,dT int32
var dU,F,dV,ay,dW,dX,dY,dZ,d0,d1,G,d2,az,d3,d4,d5 int32
var d6,d7,d8,H,d9,aA,ea,eb,ec,ed,ee,ef,I,eg,aB,eh int32
var ei,ej,ek,el,em,J,en,aC,eo,ep,eq,er,es,et,K,eu int32
var aD,ev,ew,ex,ey,ez,eA,L,eB,aE,eC,eD,eE,eF,eG,eH int32
var N,eI,aF,eJ,eK,eL,eM,eN,eO,O,eP,aG,eQ,eR,eS,eT int32
var eU,eV,P,eW,aH,eX,eY,eZ,e0,e1,e2,Q,e3,aI,e4,e5 int32
var e6,e7,e8,e9,R,fa,aJ,fb,fc,fd,fe,ff,fg,S,fh,fi int32
var fj,fk,fl,fm,fn,fo,fp int32
var fq,fr,fs,ft,fu,fv,fw int64
U=0
aK=m.G0
b=aK-16
m.G0=b
base.MemoryFill(m,l0,U,int32(376))
V=1
*_u8(a,uint32(l0)+184)=uint8(V)
T=8
*_i32(a,uint32(l0)+128)=T
*_i32(a,uint32(l0)+64)=T
*_i32(a,uint32(l0)+8)=T
c=l0+320
Fn13253(m,c,U,4416,V)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
W=Fn13291(m,c,8559620,4,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if W!=0{goto b
}
c: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
X=Fn13291(m,c,9136225,1,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if X!=0{goto d
}
e: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
Y=Fn13291(m,c,9117138,2,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if Y!=0{goto f
}
g: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
Z=Fn13291(m,c,8689496,3,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if Z!=0{goto h
}
i: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aa=Fn13291(m,c,9510952,3,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if aa!=0{goto j
}
k: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ab=Fn13291(m,c,8997674,3,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if ab!=0{goto l
}
m: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ac=Fn13291(m,c,8835491,1,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if ac!=0{goto n
}
o: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ad=Fn13291(m,c,8836899,3,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ad!=0{goto p
}
q: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ae=Fn13291(m,c,8837002,3,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if ae!=0{goto r
}
s: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
af=Fn13291(m,c,8447893,3,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if af!=0{goto t
}
u: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ag=Fn13291(m,c,8997766,3,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if ag!=0{goto v
}
w: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ah=Fn13291(m,c,8693501,3,b)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if ah!=0{goto x
}
y: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ai=Fn13291(m,c,9112864,3,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if ai!=0{goto z
}
A: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aj=Fn13291(m,c,8813728,3,b)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if aj!=0{goto B
}
C: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ak=Fn13291(m,c,8691155,3,b)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if ak!=0{goto D
}
E: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
al=Fn13291(m,c,8547125,3,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if al!=0{goto F
}
G: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
am=Fn13291(m,c,8866645,3,b)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if am!=0{goto H
}
I: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
an=Fn13291(m,c,8772010,3,b)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if an!=0{goto J
}
K: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ao=Fn13291(m,c,8792282,4,b)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if ao!=0{goto L
}
M: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ap=Fn13291(m,c,8571109,5,b)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if ap!=0{goto N
}
O: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aq=Fn13291(m,c,8707067,3,b)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if aq!=0{goto P
}
Q: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ar=Fn13291(m,c,8925420,3,b)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if ar!=0{goto R
}
S: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
as=Fn13291(m,c,8836562,3,b)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if as!=0{goto T
}
U: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
at=Fn13291(m,c,8861517,4,b)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if at!=0{goto V
}
W: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
au=Fn13291(m,c,8573348,2,b)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if au!=0{goto X
}
Y: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
av=Fn13291(m,c,8817914,4,b)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if av!=0{goto Z
}
aa: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aw=Fn13291(m,c,9017669,3,b)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if aw!=0{goto ab
}
ac: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ax=Fn13291(m,c,9000606,3,b)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if ax!=0{goto ad
}
ae: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
ay=Fn13291(m,c,8437514,3,b)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if ay!=0{goto af
}
ag: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
az=Fn13291(m,c,9397452,3,b)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if az!=0{goto ah
}
ai: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aA=Fn13291(m,c,8836557,3,b)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if aA!=0{goto aj
}
ak: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aB=Fn13291(m,c,8861459,4,b)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if aB!=0{goto al
}
am: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aC=Fn13291(m,c,8868147,3,b)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if aC!=0{goto an
}
ao: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aD=Fn13291(m,c,8837056,3,b)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if aD!=0{goto ap
}
aq: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aE=Fn13291(m,c,8863328,3,b)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if aE!=0{goto ar
}
as: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aF=Fn13291(m,c,8866543,3,b)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if aF!=0{goto at
}
au: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aG=Fn13291(m,c,8867005,4,b)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if aG!=0{goto av
}
aw: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aH=Fn13291(m,c,8438660,3,b)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if aH!=0{goto ax
}
ay: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aI=Fn13291(m,c,8780537,3,b)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if aI!=0{goto az
}
aA: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=0
aJ=Fn13291(m,c,8792038,3,b)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if aJ!=0{goto aB
}
aC:fi= *(*int32)(unsafe.Add(a,_consts[12]))
*(*int32)(unsafe.Add(a,_consts[13]))=fi
fq= *(*int64)(unsafe.Add(a,_consts[14]))
*(*int64)(unsafe.Add(a,_consts[15]))=fq
fr= *(*int64)(unsafe.Add(a,_consts[16]))
*(*int64)(unsafe.Add(a,_consts[17]))=fr
fs= *(*int64)(unsafe.Add(a,_consts[18]))
*(*int64)(unsafe.Add(a,_consts[19]))=fs
ft= *(*int64)(unsafe.Add(a,_consts[20]))
*(*int64)(unsafe.Add(a,_consts[21]))=ft
fu= *(*int64)(unsafe.Add(a,_consts[22]))
*(*int64)(unsafe.Add(a,_consts[23]))=fu
fv= *(*int64)(unsafe.Add(a,_consts[24]))
*(*int64)(unsafe.Add(a,_consts[25]))=fv
fw= *(*int64)(unsafe.Add(a,_consts[26]))
*(*int64)(unsafe.Add(a,_consts[27]))=fw
fj= *(*int32)(unsafe.Add(a,_consts[28]))
*(*int32)(unsafe.Add(a,_consts[29]))=fj
fk= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[31]))=fk
fl= *(*int32)(unsafe.Add(a,_consts[32]))
*(*int32)(unsafe.Add(a,_consts[33]))=fl
fm= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[35]))=fm
fn= *(*int32)(unsafe.Add(a,_consts[36]))
*(*int32)(unsafe.Add(a,_consts[37]))=fn
fo= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[39]))=fo
fp= *(*int32)(unsafe.Add(a,_consts[40]))
*(*int32)(unsafe.Add(a,_consts[41]))=fp
m.G0=b+16
return
a:return
b:aN=int32(*_u8(a,uint32(l0)+324))
if aN&128!=0{goto aD
}
aQ=Fn11435(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=aQ
aE: *_i32(a,uint32(W))=d
aS=1
*_u8(a,uint32(d)+8)=uint8(aS)
*_i32(a,uint32(d)+4)=11
*_i32(a,uint32(d))=8792238
goto c
aD:aO=Fn11413(m,12)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d=aO
goto aE
d:aU=int32(*_u8(a,uint32(l0)+324))
if aU&128!=0{goto aF
}
aX=Fn11435(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
e=aX
aG: *_i32(a,uint32(X))=e
aZ=2
*_u8(a,uint32(e)+8)=uint8(aZ)
*_i32(a,uint32(e)+4)=12
*_i32(a,uint32(e))=8749369
goto e
aF:aV=Fn11413(m,12)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
e=aV
goto aG
f:a1=int32(*_u8(a,uint32(l0)+324))
if a1&128!=0{goto aH
}
a4=Fn11435(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f=a4
aI: *_i32(a,uint32(Y))=f
a6=2
*_u8(a,uint32(f)+8)=uint8(a6)
*_i32(a,uint32(f)+4)=12
*_i32(a,uint32(f))=8749369
goto g
aH:a2=Fn11413(m,12)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
f=a2
goto aI
h:a8=int32(*_u8(a,uint32(l0)+324))
if a8&128!=0{goto aJ
}
bb=Fn11435(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g=bb
aK: *_i32(a,uint32(Z))=g
bd=2
*_u8(a,uint32(g)+8)=uint8(bd)
*_i32(a,uint32(g)+4)=12
*_i32(a,uint32(g))=8749369
goto i
aJ:a9=Fn11413(m,12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g=a9
goto aK
j:bf=int32(*_u8(a,uint32(l0)+324))
if bf&128!=0{goto aL
}
bi=Fn11435(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
h=bi
aM: *_i32(a,uint32(aa))=h
bk=2
*_u8(a,uint32(h)+8)=uint8(bk)
*_i32(a,uint32(h)+4)=12
*_i32(a,uint32(h))=8749369
goto k
aL:bg=Fn11413(m,12)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
h=bg
goto aM
l:bm=int32(*_u8(a,uint32(l0)+324))
if bm&128!=0{goto aN
}
bp=Fn11435(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
i=bp
aO: *_i32(a,uint32(ab))=i
br=2
*_u8(a,uint32(i)+8)=uint8(br)
*_i32(a,uint32(i)+4)=12
*_i32(a,uint32(i))=8749369
goto m
aN:bn=Fn11413(m,12)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
i=bn
goto aO
n:bt=int32(*_u8(a,uint32(l0)+324))
if bt&128!=0{goto aP
}
bw=Fn11435(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
j=bw
aQ: *_i32(a,uint32(ac))=j
by=2
*_u8(a,uint32(j)+8)=uint8(by)
*_i32(a,uint32(j)+4)=12
*_i32(a,uint32(j))=8749369
goto o
aP:bu=Fn11413(m,12)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
j=bu
goto aQ
p:bA=int32(*_u8(a,uint32(l0)+324))
if bA&128!=0{goto aR
}
bD=Fn11435(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
k=bD
aS: *_i32(a,uint32(ad))=k
bF=2
*_u8(a,uint32(k)+8)=uint8(bF)
*_i32(a,uint32(k)+4)=12
*_i32(a,uint32(k))=8749369
goto q
aR:bB=Fn11413(m,12)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
k=bB
goto aS
r:bH=int32(*_u8(a,uint32(l0)+324))
if bH&128!=0{goto aT
}
bK=Fn11435(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
l=bK
aU: *_i32(a,uint32(ae))=l
bM=2
*_u8(a,uint32(l)+8)=uint8(bM)
*_i32(a,uint32(l)+4)=12
*_i32(a,uint32(l))=8749369
goto s
aT:bI=Fn11413(m,12)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
l=bI
goto aU
t:bO=int32(*_u8(a,uint32(l0)+324))
if bO&128!=0{goto aV
}
bR=Fn11435(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
n=bR
aW: *_i32(a,uint32(af))=n
bT=2
*_u8(a,uint32(n)+8)=uint8(bT)
*_i32(a,uint32(n)+4)=12
*_i32(a,uint32(n))=8749369
goto u
aV:bP=Fn11413(m,12)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
n=bP
goto aW
v:bV=int32(*_u8(a,uint32(l0)+324))
if bV&128!=0{goto aX
}
bY=Fn11435(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
o=bY
aY: *_i32(a,uint32(ag))=o
b0=2
*_u8(a,uint32(o)+8)=uint8(b0)
*_i32(a,uint32(o)+4)=12
*_i32(a,uint32(o))=8749369
goto w
aX:bW=Fn11413(m,12)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
o=bW
goto aY
x:b2=int32(*_u8(a,uint32(l0)+324))
if b2&128!=0{goto aZ
}
b5=Fn11435(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
p=b5
a0: *_i32(a,uint32(ah))=p
b7=0
*_u8(a,uint32(p)+8)=uint8(b7)
*_i32(a,uint32(p)+4)=2
*_i32(a,uint32(p))=9844351
goto y
aZ:b3=Fn11413(m,12)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
p=b3
goto a0
z:b9=int32(*_u8(a,uint32(l0)+324))
if b9&128!=0{goto a1
}
cc=Fn11435(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
q=cc
a2: *_i32(a,uint32(ai))=q
ce=0
*_u8(a,uint32(q)+8)=uint8(ce)
*_i32(a,uint32(q)+4)=2
*_i32(a,uint32(q))=9844351
goto A
a1:ca=Fn11413(m,12)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
q=ca
goto a2
B:cg=int32(*_u8(a,uint32(l0)+324))
if cg&128!=0{goto a3
}
cj=Fn11435(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
r=cj
a4: *_i32(a,uint32(aj))=r
cl=2
*_u8(a,uint32(r)+8)=uint8(cl)
*_i32(a,uint32(r)+4)=11
*_i32(a,uint32(r))=8813717
goto C
a3:ch=Fn11413(m,12)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
r=ch
goto a4
D:cn=int32(*_u8(a,uint32(l0)+324))
if cn&128!=0{goto a5
}
cq=Fn11435(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
s=cq
a6: *_i32(a,uint32(ak))=s
cs=2
*_u8(a,uint32(s)+8)=uint8(cs)
*_i32(a,uint32(s)+4)=11
*_i32(a,uint32(s))=8691144
goto E
a5:co=Fn11413(m,12)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
s=co
goto a6
F:cu=int32(*_u8(a,uint32(l0)+324))
if cu&128!=0{goto a7
}
cx=Fn11435(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
t=cx
a8: *_i32(a,uint32(al))=t
cz=2
*_u8(a,uint32(t)+8)=uint8(cz)
*_i32(a,uint32(t)+4)=10
*_i32(a,uint32(t))=8547120
goto G
a7:cv=Fn11413(m,12)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
t=cv
goto a8
H:cB=int32(*_u8(a,uint32(l0)+324))
if cB&128!=0{goto a9
}
cE=Fn11435(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
u=cE
ba: *_i32(a,uint32(am))=u
cG=2
*_u8(a,uint32(u)+8)=uint8(cG)
*_i32(a,uint32(u)+4)=11
*_i32(a,uint32(u))=8866634
goto I
a9:cC=Fn11413(m,12)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
u=cC
goto ba
J:cI=int32(*_u8(a,uint32(l0)+324))
if cI&128!=0{goto bb
}
cL=Fn11435(m)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
v=cL
bc: *_i32(a,uint32(an))=v
cN=2
*_u8(a,uint32(v)+8)=uint8(cN)
*_i32(a,uint32(v)+4)=11
*_i32(a,uint32(v))=8792238
goto K
bb:cJ=Fn11413(m,12)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
v=cJ
goto bc
L:cP=int32(*_u8(a,uint32(l0)+324))
if cP&128!=0{goto bd
}
cS=Fn11435(m)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
w=cS
be: *_i32(a,uint32(ao))=w
cU=2
*_u8(a,uint32(w)+8)=uint8(cU)
*_i32(a,uint32(w)+4)=11
*_i32(a,uint32(w))=8792238
goto M
bd:cQ=Fn11413(m,12)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
w=cQ
goto be
N:cW=int32(*_u8(a,uint32(l0)+324))
if cW&128!=0{goto bf
}
cZ=Fn11435(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
x=cZ
bg: *_i32(a,uint32(ap))=x
c1=2
*_u8(a,uint32(x)+8)=uint8(c1)
*_i32(a,uint32(x)+4)=11
*_i32(a,uint32(x))=8792238
goto O
bf:cX=Fn11413(m,12)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
x=cX
goto bg
P:c3=int32(*_u8(a,uint32(l0)+324))
if c3&128!=0{goto bh
}
c6=Fn11435(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
y=c6
bi: *_i32(a,uint32(aq))=y
c8=2
*_u8(a,uint32(y)+8)=uint8(c8)
*_i32(a,uint32(y)+4)=13
*_i32(a,uint32(y))=8707059
goto Q
bh:c4=Fn11413(m,12)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
y=c4
goto bi
R:da=int32(*_u8(a,uint32(l0)+324))
if da&128!=0{goto bj
}
dd=Fn11435(m)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
z=dd
bk: *_i32(a,uint32(ar))=z
df=2
*_u8(a,uint32(z)+8)=uint8(df)
*_i32(a,uint32(z)+4)=12
*_i32(a,uint32(z))=8861505
goto S
bj:db=Fn11413(m,12)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
z=db
goto bk
T:dh=int32(*_u8(a,uint32(l0)+324))
if dh&128!=0{goto bl
}
dk=Fn11435(m)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
A=dk
bm: *_i32(a,uint32(as))=A
dm=2
*_u8(a,uint32(A)+8)=uint8(dm)
*_i32(a,uint32(A)+4)=12
*_i32(a,uint32(A))=8861505
goto U
bl:di=Fn11413(m,12)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
A=di
goto bm
V:do=int32(*_u8(a,uint32(l0)+324))
if do&128!=0{goto bn
}
dr=Fn11435(m)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
B=dr
bo: *_i32(a,uint32(at))=B
dt=2
*_u8(a,uint32(B)+8)=uint8(dt)
*_i32(a,uint32(B)+4)=12
*_i32(a,uint32(B))=8861505
goto W
bn:dp=Fn11413(m,12)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
B=dp
goto bo
X:dv=int32(*_u8(a,uint32(l0)+324))
if dv&128!=0{goto bp
}
dy=Fn11435(m)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
C=dy
bq: *_i32(a,uint32(au))=C
dA=2
*_u8(a,uint32(C)+8)=uint8(dA)
*_i32(a,uint32(C)+4)=26
*_i32(a,uint32(C))=8474862
goto Y
bp:dw=Fn11413(m,12)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
C=dw
goto bq
Z:dC=int32(*_u8(a,uint32(l0)+324))
if dC&128!=0{goto br
}
dF=Fn11435(m)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
D=dF
bs: *_i32(a,uint32(av))=D
dH=2
*_u8(a,uint32(D)+8)=uint8(dH)
*_i32(a,uint32(D)+4)=12
*_i32(a,uint32(D))=8817908
goto aa
br:dD=Fn11413(m,12)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
D=dD
goto bs
ab:dJ=int32(*_u8(a,uint32(l0)+324))
if dJ&128!=0{goto bt
}
dM=Fn11435(m)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
E=dM
bu: *_i32(a,uint32(aw))=E
dO=2
*_u8(a,uint32(E)+8)=uint8(dO)
*_i32(a,uint32(E)+4)=12
*_i32(a,uint32(E))=8817908
goto ac
bt:dK=Fn11413(m,12)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
E=dK
goto bu
ad:dQ=int32(*_u8(a,uint32(l0)+324))
if dQ&128!=0{goto bv
}
dT=Fn11435(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
F=dT
bw: *_i32(a,uint32(ax))=F
dV=2
*_u8(a,uint32(F)+8)=uint8(dV)
*_i32(a,uint32(F)+4)=11
*_i32(a,uint32(F))=9000575
goto ae
bv:dR=Fn11413(m,12)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
F=dR
goto bw
af:dX=int32(*_u8(a,uint32(l0)+324))
if dX&128!=0{goto bx
}
d0=Fn11435(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
G=d0
by: *_i32(a,uint32(ay))=G
d2=2
*_u8(a,uint32(G)+8)=uint8(d2)
*_i32(a,uint32(G)+4)=17
*_i32(a,uint32(G))=8929682
goto ag
bx:dY=Fn11413(m,12)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
G=dY
goto by
ah:d4=int32(*_u8(a,uint32(l0)+324))
if d4&128!=0{goto bz
}
d7=Fn11435(m)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
H=d7
bA: *_i32(a,uint32(az))=H
d9=2
*_u8(a,uint32(H)+8)=uint8(d9)
*_i32(a,uint32(H)+4)=11
*_i32(a,uint32(H))=9397446
goto ai
bz:d5=Fn11413(m,12)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
H=d5
goto bA
aj:eb=int32(*_u8(a,uint32(l0)+324))
if eb&128!=0{goto bB
}
ee=Fn11435(m)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
I=ee
bC: *_i32(a,uint32(aA))=I
eg=2
*_u8(a,uint32(I)+8)=uint8(eg)
*_i32(a,uint32(I)+4)=12
*_i32(a,uint32(I))=8861447
goto ak
bB:ec=Fn11413(m,12)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
I=ec
goto bC
al:ei=int32(*_u8(a,uint32(l0)+324))
if ei&128!=0{goto bD
}
el=Fn11435(m)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
J=el
bE: *_i32(a,uint32(aB))=J
en=2
*_u8(a,uint32(J)+8)=uint8(en)
*_i32(a,uint32(J)+4)=12
*_i32(a,uint32(J))=8861447
goto am
bD:ej=Fn11413(m,12)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
J=ej
goto bE
an:ep=int32(*_u8(a,uint32(l0)+324))
if ep&128!=0{goto bF
}
es=Fn11435(m)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
K=es
bG: *_i32(a,uint32(aC))=K
eu=2
*_u8(a,uint32(K)+8)=uint8(eu)
*_i32(a,uint32(K)+4)=17
*_i32(a,uint32(K))=8868130
goto ao
bF:eq=Fn11413(m,12)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
K=eq
goto bG
ap:ew=int32(*_u8(a,uint32(l0)+324))
if ew&128!=0{goto bH
}
ez=Fn11435(m)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
L=ez
bI: *_i32(a,uint32(aD))=L
eB=2
*_u8(a,uint32(L)+8)=uint8(eB)
*_i32(a,uint32(L)+4)=11
*_i32(a,uint32(L))=8837045
goto aq
bH:ex=Fn11413(m,12)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
L=ex
goto bI
ar:eD=int32(*_u8(a,uint32(l0)+324))
if eD&128!=0{goto bJ
}
eG=Fn11435(m)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
N=eG
bK: *_i32(a,uint32(aE))=N
eI=2
*_u8(a,uint32(N)+8)=uint8(eI)
*_i32(a,uint32(N)+4)=29
*_i32(a,uint32(N))=8829390
goto as
bJ:eE=Fn11413(m,12)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
N=eE
goto bK
at:eK=int32(*_u8(a,uint32(l0)+324))
if eK&128!=0{goto bL
}
eN=Fn11435(m)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
O=eN
bM: *_i32(a,uint32(aF))=O
eP=2
*_u8(a,uint32(O)+8)=uint8(eP)
*_i32(a,uint32(O)+4)=12
*_i32(a,uint32(O))=8866993
goto au
bL:eL=Fn11413(m,12)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
O=eL
goto bM
av:eR=int32(*_u8(a,uint32(l0)+324))
if eR&128!=0{goto bN
}
eU=Fn11435(m)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
P=eU
bO: *_i32(a,uint32(aG))=P
eW=2
*_u8(a,uint32(P)+8)=uint8(eW)
*_i32(a,uint32(P)+4)=12
*_i32(a,uint32(P))=8866993
goto aw
bN:eS=Fn11413(m,12)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
P=eS
goto bO
ax:eY=int32(*_u8(a,uint32(l0)+324))
if eY&128!=0{goto bP
}
e1=Fn11435(m)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
Q=e1
bQ: *_i32(a,uint32(aH))=Q
e3=2
*_u8(a,uint32(Q)+8)=uint8(e3)
*_i32(a,uint32(Q)+4)=11
*_i32(a,uint32(Q))=8438649
goto ay
bP:eZ=Fn11413(m,12)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
Q=eZ
goto bQ
az:e5=int32(*_u8(a,uint32(l0)+324))
if e5&128!=0{goto bR
}
e8=Fn11435(m)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
R=e8
bS: *_i32(a,uint32(aI))=R
fa=2
*_u8(a,uint32(R)+8)=uint8(fa)
*_i32(a,uint32(R)+4)=11
*_i32(a,uint32(R))=8780526
goto aA
bR:e6=Fn11413(m,12)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
R=e6
goto bS
aB:fc=int32(*_u8(a,uint32(l0)+324))
if fc&128!=0{goto bT
}
ff=Fn11435(m)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
S=ff
bU: *_i32(a,uint32(aJ))=S
fh=2
*_u8(a,uint32(S)+8)=uint8(fh)
*_i32(a,uint32(S)+4)=10
*_i32(a,uint32(S))=8788636
goto aC
bT:fd=Fn11413(m,12)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
S=fd
goto bU
}
func Fn9148(m*base.Module,l0 int32,l1 int32){a:=m.M
var bc,c8,n,bd,c9,ay,da,db,be,bf,dc,az,aA,dd,de,bg int32
var bh,df,aB,aC,dg,bi,dh,di,bj,bk,bl,dj,bm,dk,dl,bn int32
var ad,v,b,i,ae,e,af,bo,aD,ag,dm,aE,K,D,bp,bq int32
var dn,do,br,ah,dp,L,q,ai,bs,bt,d,r,j,k,w,bu int32
var aj,bv,dq,bw,dr,ds,dt,du,dv,bx,dw,dx,by,dy,bz,dz int32
var bA,dA,bB,dB,dC,o,bC,bD,ak,p,bE,bF,s,bG,bH,bI int32
var bJ,bK,bL,g,t,dD,dE,dF,dG,N,dH,bM,dI,dJ,dK,bN int32
var aF,dL,aG,dM,dN,bO,h,x,O,dO,bP,dP,bQ,aH,dQ,E int32
var P,dR,bR,dS,bS,aI,dT,F,Q,dU,bT,dV,dW,dX,bU,dY int32
var dZ,aJ,y,d0,al,aK,aL,aM,aN,aO,d1,aP,bV,aQ,bW,d2 int32
var d3,bX,am,bY,aR,R,bZ,an,b0,aS,b1,b2,b3,z,A,ao int32
var aT,aU,ap,d4,aV,aW,S,b4,aX,b5,b6,b7,aY,d5,b8,b9 int32
var ca,d6,G,d7,d8,d9,ea,eb,ec,cb,ed,ee,ef,cc,eg,T int32
var U,V,eh,ei,cd,ej,B,W,ek,ce,el,em,en,cf,cg,ch int32
var ci,cj,ck,eo,f int32
var aZ,cl,ep,H,cm,aq,a0,C,cn,X,ar,co,I,as,cp,J int64
var cq,c,at,cr,au,cs,ct,a1,Y,av,cu,cv,Z,a2,cw,cx int64
var a3,cy,cz,cA,a4,cB,a5,a6,cC,a7,cD,cE,cF,eq,er,cG int64
var l,cH,cI,cJ,cK,cL,cM,cN,a8,u,cO,cP,cQ,cR,cS,cT int64
var cU,es,cV,cW,cX,cY,cZ,a9,c0,ba,aw,et,c1,c2,c3,aa int64
var ab,ac,c4,c5,ax,bb,c6 int64
var eu,c7 float32
_,_,_=d7,d9,eb
bc=0
aZ=0
c8=m.G0
n=c8-368
m.G0=n
*_i64(a,uint32(n)+360)=aZ
bd= *_i32(a,uint32(l0)+28)
if bd&-2!=2{goto D
}
ay=l0+48
da=int32(*_u8(a,uint32(l0)+56))
if da==6{goto E
}
be=1
bf=Fn11520(m,ay,be)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if bf==0{cf=ay
cg=be
goto q
}
az=bf
F:aA=l0- -64
dd=int32(*_u8(a,uint32(l0)+72))
if dd==6{goto G
}
bg=2
bh=Fn11520(m,aA,bg)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if bh==0{cf=aA
cg=bg
goto q
}
aB=bh
H:if bd==2{H=aZ
goto m
}
aC=l0+80
dg=int32(*_u8(a,uint32(l0)+88))
if dg==4{goto I
}
bi=3
dh=Fn11526(m,aC,n+360,bi)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh!=0{goto J
}
bj=aC
bk=bi
bl=9
K:ch=bl
ci=bj
cj=bk
ck=0
L:Fn11503(m,ch,cj,0,ck,ci)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
f=n
b:m.G0=f+368
return
q:ch=9
ci=cf
cj=cg
ck=4
goto L
m:if 0<=H{goto M
}
N:Fn11511(m,3,9538916,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
f=n
goto b
J:ep= *_i64(a,uint32(n)+360)
H=ep
goto m
D:Fn11502(m,2,3)
a=m.M
c9=m.ExcPending
if c9==0{bj=bc
bk=bc
bl=1
goto K
}
a:return
E:db= *_i32(a,uint32(ay))
az=db
goto F
G:de= *_i32(a,uint32(aA))
aB=de
goto H
I:cl= *_i64(a,uint32(aC))
*_i64(a,uint32(n)+360)=cl
H=cl
goto m
O:bm= *_i32(a,uint32(az)+16)
dk=Fn13254(m)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=dk
if bm==0{f=n
goto b
}
bn=20
ad=az+bn
v=l1
b=n
aq=base.I64_extend_i32_u(bm)
a0=aZ
i=aB+base.I32_wrap_i64(H)+bn
C=cm-H
P:ae=ad+1
e=int32(*_i8(a,uint32(ad)))
if aq==1{goto Q
}
af=0
bo=int32(*_u8(a,uint32(ae)))
switch bo-60{case 0:aD=af
goto r
default:aE=bo
K=2
D=ae
X=aq-1
case 2:goto R
}
S:if uint32((aE-48)&255)<=9{goto T
}
if aE&255!=42{I=X
L=1
q=D
goto s
}
I=X-1
L= -1
q=D+1
s:if I<=0{goto U
}
ai=q
as=I
V:bs=int32(*_u8(a,uint32(ai)))
bt=base.B2i32(bs==47)
if bs==47{d=K
r=ai
J=as
j=L
k=q
w=bt
goto f
}
cp=1
if cp<as{ai=ai+1
as=as-cp
goto V
}
d=K
r=q+base.I32_wrap_i64(I)
J=0
j=L
k=q
w=bt
f:bu=2
aj=e&255
bv=aj+ -64
switch bv{case 0:goto W
case 1,26,33:goto X
default:case 3,35,56:goto Y
case 5,37:goto Z
case 7,39:goto aa
case 8,40:goto ab
case 9,41:goto ac
case 10,16:goto ad
case 12,38,44:goto i
case 14,22:goto ae
case 17,36,49:goto af
case 19,51:o=bu
goto c
case 24:goto ag
case 46,54:goto ah
}
*_i32(a,uint32(b))=e
Fn13880(m,9135976,b)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
f=b
goto b
M:cm=int64(*_u32(a,uint32(aB)+16))
if H<=cm{goto O
}
goto N
ai: *_i32(a,uint32(b)+304)=e
Fn10898(m,0,2,8435023,b+304)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em= *_i32(a,uint32(v))
Fn13315(m,em)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(v)+8)=2
f=b
goto b
Q:d=2
r=ae
J=0
j=1
k=ae
w=0
goto f
r:ag=ad+2
cn=aq-2
if cn==0{goto aj
}
dm=int32(*_u8(a,uint32(ag)))
aE=dm
K=aD
D=ag
X=cn
goto S
R:aD=1
goto r
aj:d=aD
r=ag
J=0
j=1
k=ag
w=af
goto f
T:bp=0
*(*int32)(unsafe.Add(a,_consts[42]))=bp
bq=Fn37981(m,D,bp,10)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *(*int32)(unsafe.Add(a,_consts[42]))
if do!=0{goto ai
}
br=D+base.I32_wrap_i64(X)
ah=D
ar=X
ak:dp=int32(*_u8(a,uint32(ah)))
if 9<uint32((dp-48)&255){I=ar
L=bq
q=ah
goto s
}
co=1
if co<ar{ah=ah+1
ar=ar-co
goto ak
}
d=K
r=br
J=0
j=bq
k=br
w=af
goto f
U:d=K
r=q
J=I
j=L
k=q
w=af
goto f
n:c6=J-base.I64_extend_i32_u(w)
if 0<c6{ad=r+w
aq=c6
a0=bb
goto P
}
f=b
goto b
j:bE=200
bF=r-k
if bE<=bF{goto al
}
s=bF
am:bG=base.B2i32(d==1)
bH=0
if e!=104{goto an
}
bI=bH
ao:bJ=1
bK=p-bJ
bL=base.B2i32(d==0)
cq=base.I64_extend_i32_s(p)
g=ak
c=a0
t=bH
ap:dD= *(*int32)(unsafe.Add(a,_consts[43]))
if dD!=0{f=b
goto b
}
if 4294967293<uint32(g-1){goto t
}
if c<=base.I64_extend_i32_u(-2147483648-g){goto t
}
*_i32(a,uint32(b)+16)=e
Fn10898(m,0,2,8435023,b+16)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
dF= *_i32(a,uint32(v))
Fn13315(m,dF)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*_i32(a,uint32(v)+8)=2
f=b
goto b
aq:bC=1
if 0<j{goto ar
}
bD=j
as:ak=bD
p=1
goto j
c:if j!=0{ak=o
p=j
goto j
}
bb=a0
goto n
i:o=4
goto c
Z:if d==2{goto at
}
*_i32(a,uint32(b)+292)=e
if d!=0{goto au
}
bB=60
av: *_i32(a,uint32(b)+288)=bB
Fn13880(m,8545983,b+288)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
f=b
goto b
aa:if d==2{goto i
}
*_i32(a,uint32(b)+276)=e
if d!=0{goto aw
}
bA=60
ax: *_i32(a,uint32(b)+272)=bA
Fn13880(m,8545983,b+272)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
f=b
goto b
ad:if d==2{goto ay
}
*_i32(a,uint32(b)+260)=e
if d!=0{goto az
}
bz=60
aA: *_i32(a,uint32(b)+256)=bz
Fn13880(m,8545983,b+256)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
f=b
goto b
af:o=8
goto c
ae:if d==2{goto i
}
*_i32(a,uint32(b)+244)=e
if d!=0{goto aB
}
by=60
aC: *_i32(a,uint32(b)+240)=by
Fn13880(m,8545983,b+240)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
f=b
goto b
ac:if d==2{goto i
}
*_i32(a,uint32(b)+224)=e
Fn13880(m,9575441,b+224)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
f=b
goto b
ah:if d==2{o=bu
goto c
}
*_i32(a,uint32(b)+212)=e
if d!=0{goto aD
}
bx=60
aE: *_i32(a,uint32(b)+208)=bx
Fn13880(m,8545983,b+208)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
f=b
goto b
Y:if d==2{goto aF
}
*_i32(a,uint32(b)+192)=e
Fn13880(m,9575441,b+192)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
f=b
goto b
ab:if d==2{goto aq
}
*_i32(a,uint32(b)+176)=e
Fn13880(m,9575441,b+176)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
f=b
goto b
X:if d==2{ak=j
p=1
goto j
}
*_i32(a,uint32(b)+160)=e
Fn13880(m,9575441,b+160)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
f=b
goto b
W:if d==2{goto aG
}
*_i32(a,uint32(b)+144)=64
Fn13880(m,9575441,b+144)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
f=b
goto b
ag:if d!=2{goto aH
}
bw= -1
if 0<=j{o=bw
goto c
}
*_i32(a,uint32(b)+112)=88
Fn10898(m,0,2,9050644,b+112)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ak=bw
p=1
goto j
aH: *_i32(a,uint32(b)+128)=88
Fn13880(m,9575441,b+128)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
f=b
goto b
aG:o=0
goto c
aF:o=1
goto c
aD:bx=62
goto aE
aB:by=62
goto aC
ay:o=8
goto c
az:bz=62
goto aA
aw:bA=62
goto ax
at:o=8
goto c
au:bB=62
goto av
ar:bD=int32(uint32(j+bC)>>(uint(bC)%32))
goto as
al:s=bE
goto am
an:bI=4
goto ao
aI:bb=ax
goto n
t:at=base.I64_extend_i32_s(g)
if c+at<=C{goto aJ
}
if p<0{bb=c
goto n
}
c1=C-c
*_i64(a,uint32(b)+40)=c1
if c1==1{goto aK
}
cb=8913550
aL: *_i32(a,uint32(b+48))=cb
*_i32(a,uint32(b)+36)=g
*_i32(a,uint32(b)+32)=e
Fn10898(m,0,2,9073951,b+32)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee= *_i32(a,uint32(v))
Fn13315(m,ee)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(v)+8)=2
f=b
goto b
g:c4=ac+base.I64_extend_i32_s(B)
if 0<=c4{ax=c4
goto u
}
c5=0
if B== -1{ax=c5
goto u
}
*_i32(a,uint32(b)+64)=e
Fn10898(m,0,2,8849061,b- -64)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
ax=c5
u:ce=W+1
if ce!=p{g=B
c=ax
t=ce
goto ap
}
goto aI
o:eh=int32(*_u8(a,uint32(h)+4))
if eh&64!=0{ac=ab
B=U
W=V
goto g
}
ei= *_i32(a,uint32(h))
cd=ei-1
*_i32(a,uint32(h))=cd
if cd!=0{ac=ab
B=U
W=V
goto g
}
Fn11415(m,h)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ac=ab
B=U
W=V
goto g
k:if h==0{ac=aa
B=g
W=T
goto g
}
ab=aa
U=g
V=T
goto o
v:aa=c3
T=bK
goto k
w: *_i32(a,uint32(b)+96)=cc
Fn10898(m,0,2,8849061,b+96)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
c3=c2
goto v
aJ:if r==k{goto aM
}
if p==1{goto aN
}
bN=0
*_u8(a,uint32(b)+340)=uint8(bN)
aF=bN
au=base.I64_extend_i32_s(t+1)
aO:cs=10
ct=base.I64_div_u_s(au,cs)
dL=base.I32_wrap_i64(au-ct*cs)|48
*_u8(a,uint32(aF+b+339))=uint8(dL)
aG=aF-1
if 9<uint64(au){aF=aG
au=ct
goto aO
}
dM=Fn13785(m,k,s,aG+b+340,0-aG)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
bO=dM
aP:h=bO
a1=0
x:switch bv{case 0:goto aQ
case 1:goto aR
default:ao=g
case 3,35:goto aS
case 5,36,37:goto aT
case 7,38,39:goto aU
case 8,40:goto aV
case 9:goto aW
case 10,16,17,49:goto aX
case 12,14,22,44:goto aY
case 19,46,51,54:goto aZ
case 24:goto a0
case 26:goto a1
case 33:goto a2
case 41:goto a3
case 56:aa=c
T=t
goto k
}
a4:aT= *_i32(a,uint32(v))
if h!=0{goto a5
}
eb=Fn13303(m,aT,a1,b+344)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ac=c
B=ao
W=t
goto g
aM:h=0
a1=base.I64_extend_i32_s(t+1)
goto x
aN:if!(2<=uint32(s)){dJ=int32(*_u8(a,uint32(k)))
dK= *_i32(a,uint32(dJ<<2)+uint32(_consts[44]))
bO=dK
goto aP
}
N=Fn11465(m,s,1,24)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*_i32(a,uint32(N)+16)=s
cr=0
*_i64(a,uint32(N)+8)=cr
*_i64(a,uint32(N))=94489280513
bM=N+20
if s!=0{goto a6
}
a7:dI=0
*_u8(a,uint32(bM+s))=uint8(dI)
h=N
a1=cr
goto x
a6:base.MemoryCopy(m,bM,k,s)
goto a7
d: *_i32(a,uint32(b)+352)=A
ao=z
goto a4
e:z=g
A=4
goto d
aS:cX=int64(*_u8(a,uint32(i+base.I32_wrap_i64(c))))
if e==99{goto a8
}
cY=cX
a9: *_i64(a,uint32(b)+344)=cY
goto e
aQ:if cq<=C{aa=cq
T=bK
goto k
}
cc=64
c2=c
goto w
a0:if at<=c{aa=c
T=t
goto k
}
b3=0
cW=base.I64_extend_i32_s(b3-g)
if p<b3{c3=cW
goto v
}
cc=88
c2=cW
goto w
aT:b2=i+base.I32_wrap_i64(c)
if base.B2i32(e==101)|bL!=0{goto y
}
if base.B2i32(e==69)|bG==0{goto y
}
u= *_i64(a,uint32(b2))
cO=56
cP=65280
cQ=40
cR=16711680
cS=24
cT=4278190080
cU=8
cV=u<<(uint(cO)%64)|u&cP<<(uint(cQ)%64)|(u&cR<<(uint(cS)%64)|u&cT<<(uint(cU)%64))|(int64(uint64(u)>>(uint(cU)%64))&cT|int64(uint64(u)>>(uint(cS)%64))&cR|(int64(uint64(u)>>(uint(cQ)%64))&cP|int64(uint64(u)>>(uint(cO)%64))))
ba: *_i64(a,uint32(b)+344)=cV
z=g
A=5
goto d
aU:b0=i+base.I32_wrap_i64(c)
if bL|base.B2i32(e==103)!=0{goto z
}
if bG|base.B2i32(e==71)==0{goto z
}
aS= *_i32(a,uint32(b0))
b1=8
c7=base.F32_reinterpret_i32(int32(uint32((aS^base.I32_rotr(aS,int32(16)))&-16711936)>>(uint(b1)%32))^base.I32_rotr(aS,b1))
bb: *_f64(a,uint32(b)+344)=base.F64_promote_f32(c7)
z=g
A=5
goto d
aX:l= *_i64(a,uint32(i+base.I32_wrap_i64(c)))
switch aj-74{case 0:goto bc
default:case 6:a8=l
goto A
}
if d!=1{a8=l
goto A
}
bc:cH=56
cI=65280
cJ=40
cK=16711680
cL=24
cM=4278190080
cN=8
a8=l<<(uint(cH)%64)|l&cI<<(uint(cJ)%64)|(l&cK<<(uint(cL)%64)|l&cM<<(uint(cN)%64))|(int64(uint64(l)>>(uint(cN)%64))&cM|int64(uint64(l)>>(uint(cL)%64))&cK|(int64(uint64(l)>>(uint(cJ)%64))&cI|int64(uint64(l)>>(uint(cH)%64))))
A: *_i64(a,uint32(b)+344)=a8
goto e
aY:R= *_i32(a,uint32(i+base.I32_wrap_i64(c)))
switch aj-78{case 0:goto bd
default:case 8:an=R
goto B
}
if d!=1{an=R
goto B
}
bd:bZ=8
an=int32(uint32((R^base.I32_rotr(R,int32(16)))&-16711936)>>(uint(bZ)%32))^base.I32_rotr(R,bZ)
B:if e==108{goto be
}
cG=base.I64_extend_i32_u(an)
bf: *_i64(a,uint32(b)+344)=cG
goto e
aW:er=int64(*_u32(a,uint32(i+base.I32_wrap_i64(c))))
*_i64(a,uint32(b)+344)=er
goto e
a3:eq=int64(*_i32(a,uint32(i+base.I32_wrap_i64(c))))
*_i64(a,uint32(b)+344)=eq
goto e
aZ:am=int32(*_u16(a,uint32(i+base.I32_wrap_i64(c))))
switch aj-110{case 0:goto bg
default:case 8:aR=am
goto C
}
if d!=1{aR=am
goto C
}
bg:bY=8
aR=am<<(uint(bY)%32)|int32(uint32(am&65280)>>(uint(bY)%32))
C:cE=base.I64_extend_i32_u(aR)
if e==115{goto bh
}
cF=cE&65535
bi: *_i64(a,uint32(b)+344)=cF
goto e
aV:if 1073741824<=g{goto bj
}
if g<0{goto bk
}
a3=base.I64_extend_i32_u(g<<1)
bl:if 0<j{goto bm
}
cy=0
bn:cz=0
if cz<a3{goto bo
}
cA=cz
bp:a4=a3-cA
aJ=base.I32_wrap_i64(a4)
y=Fn11462(m,(aJ+28)&-8)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
*_i32(a,uint32(y)+16)=aJ
cB=0
*_i64(a,uint32(y)+8)=cB
*_i64(a,uint32(y))=94489280513
if cB<a4{goto bq
}
br: *_i32(a,uint32(b)+344)=y
d2=0
*_u8(a,uint32(y+aJ+20))=uint8(d2)
d3=int32(*_u8(a,uint32(y)+4))
if d3&64!=0{goto bs
}
bX=262
bt:z=g
A=bX
goto d
a1:bS=0
if g<bS{goto bu
}
Z=at
bv:if 0<Z{goto bw
}
F=bS
bx:Q=Fn11462(m,(F+28)&-8)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
*_i32(a,uint32(Q)+16)=F
*_i64(a,uint32(Q)+8)=0
*_i64(a,uint32(Q))=94489280513
bT=Q+20
if F!=0{goto by
}
bz:dV=0
*_u8(a,uint32(F+bT))=uint8(dV)
*_i32(a,uint32(b)+344)=Q
z=base.I32_wrap_i64(Z)
A=262
goto d
aR:if g<0{goto bA
}
Y=at
bB:bQ=base.I32_wrap_i64(Y)
if 0<Y{goto bC
}
E=bQ
bD:P=Fn11462(m,(E+28)&-8)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
*_i32(a,uint32(P)+16)=E
*_i64(a,uint32(P)+8)=0
*_i64(a,uint32(P))=94489280513
bR=P+20
if E!=0{goto bE
}
bF:dS=0
*_u8(a,uint32(E+bR))=uint8(dS)
*_i32(a,uint32(b)+344)=P
z=bQ
A=262
goto d
a2:if g<0{goto bG
}
x=g
bH:O=Fn11462(m,(x+28)&-8)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*_i32(a,uint32(O)+16)=x
*_i64(a,uint32(O)+8)=0
*_i64(a,uint32(O))=94489280513
bP=O+20
if x!=0{goto bI
}
bJ:dP=0
*_u8(a,uint32(x+bP))=uint8(dP)
*_i32(a,uint32(b)+344)=O
z=x
A=262
goto d
bG:x=base.I32_wrap_i64(C-c)
goto bH
bI:base.MemoryCopy(m,bP,i+base.I32_wrap_i64(c),x)
goto bJ
bA:Y=C-c
goto bB
bC:aH=base.I32_wrap_i64(Y+c)+i-1
av=Y
bK:dQ=int32(*_u8(a,uint32(aH)))
switch dQ{case 0,9,10,13,32:goto bL
default:cv=av
}
bM:E=base.I32_wrap_i64(cv)
goto bD
bN:cv=0
goto bM
bL:cu=1
if uint64(cu)<uint64(av){aH=aH-1
av=av-cu
goto bK
}
goto bN
bE:base.MemoryCopy(m,bR,i+base.I32_wrap_i64(c),E)
goto bF
bu:Z=C-c
goto bv
bw:aI=i+base.I32_wrap_i64(c)
a2=0
bO:dT=int32(*_u8(a,uint32(aI)))
if dT==0{cx=a2
goto bP
}
cw=a2+1
if Z!=cw{aI=aI+1
a2=cw
goto bO
}
cx=Z
bP:F=base.I32_wrap_i64(cx)
goto bx
by:base.MemoryCopy(m,bT,i+base.I32_wrap_i64(c),F)
goto bz
bj:if h==0{goto p
}
dW=int32(*_u8(a,uint32(h)+4))
if dW&64!=0{goto p
}
dX= *_i32(a,uint32(h))
bU=dX-1
*_i32(a,uint32(h))=bU
if bU!=0{goto p
}
Fn11415(m,h)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
p: *_i32(a,uint32(b)+80)=1073741823
Fn11511(m,1,9098292,b+80)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
f=b
goto b
bk:a3=(C-c)<<1
goto bl
bm:cy=base.I64_extend_i32_u(j&bJ)
goto bn
bo:cA=cy
goto bp
bq:aK=1
a6=0
aM=y+20
aO=bI
a7=a4
al=aK
a5=a6
aL=aM
aN=aO
cC=a7
bQ:d1=int32(*_i8(a,uint32(i+base.I32_wrap_i64(a5+c))))
aP=d1>>(uint(aN)%32)&15
if uint32(aP)<10{goto bR
}
bV=aP+87
bS: *_u8(a,uint32(aL))=uint8(bV)
aQ=1
if al!=0{goto bT
}
bW=aQ
bU:cD=cC-1
if cD!=0{aK=bW
a6=a5+base.I64_extend_i32_u(base.B2i32(al==0))
aM=aL+aQ
aO=aN^4
a7=cD
al=aK
a5=a6
aL=aM
aN=aO
cC=a7
goto bQ
}
goto br
bR:bV=aP|48
goto bS
bT:bW=al-aQ
goto bU
bs:bX=6
goto bt
bh:cF=base.I64_extend16_s(cE)
goto bi
be:cG=base.I64_extend_i32_s(an)
goto bf
z:eu= *_f32(a,uint32(b0))
c7=eu
goto bb
y:es= *_i64(a,uint32(b2))
cV=es
goto ba
a8:cY=base.I64_extend8_s(cX)
goto a9
a5:aU=int32(*_i8(a,uint32(h)+20))
if 57<aU{goto l
}
ap= *_i32(a,uint32(h)+16)
if aU<=47{goto bV
}
bW:aV=h+20
aW=b+320
S=0
b4=int32(*_u8(a,uint32(aV)))
aX=base.B2i32(b4==45)
b5=aV+aX
cZ=int64(*_i8(a,uint32(b5)))
if base.B2i32(1<uint32(ap))&base.B2i32(cZ==48)!=0{G=S
goto h
}
if 19<ap-aX{G=S
goto h
}
a9=cZ-48
*_i64(a,uint32(aW))=a9
if b4==45{goto bX
}
b6=1
bY:if ap!=b6{goto bZ
}
aw=a9
b0:d6=int32(*_u8(a,uint32(aV)))
if d6==45{goto b1
}
if aw<0{G=S
goto h
}
b2:G=1
h:if G==0{goto l
}
et= *_i64(a,uint32(b)+320)
d7=Fn13303(m,aT,et,b+344)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
ab=c
U=ao
V=t
goto o
l:d9=Fn13286(m,aT,h,b+344)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
ab=c
U=ao
V=t
goto o
bV:if aU!=45{goto l
}
d4=int32(*_u8(a,uint32(h)+21))
if uint32((d4-58)&255)<246{goto l
}
goto bW
bX:b6=2
goto bY
bZ:b7=aX^ -1+ap
c0=a9
aY=b5+1
b3:d5=int32(*_u8(a,uint32(aY)))
b8=d5-48
if 9<uint32(b8&255){G=S
goto h
}
ba=c0*10+base.I64_extend_i32_u(b8)&255
*_i64(a,uint32(aW))=ba
b9=1
ca=b7-b9
if ca!=0{b7=ca
c0=ba
aY=aY+b9
goto b3
}
aw=ba
goto b0
b1:if aw-1<0{G=S
goto h
}
*_i64(a,uint32(aW))=0-aw
goto b2
aK:cb=8602415
goto aL
}
func Fn11925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,c6,c,c7,b,ah,bc,bd,be,z,A,B,i,F,ai,C int32
var n,G,c8,c9,da,aj,db,dc,o,dd,de,df,X,bf,bg,bh int32
var dg,ak,H,al,am,dh,an,ao,ap,bi,bj,bk,aq,bl,ar,p int32
var bm,bn,bo,di,bp,t,D,u,v,dj,dk,Y,dl,bq,as,Z int32
var g,d,h,at,au,av,aw,dm,ax,dn,br,bs,do,dp,bt,dq int32
var ay,dr,ds,E,aa,az,aA,I,J,K,L,aB,aC,dt,du,bu int32
var dv,bv,k,dw,dx,bw,dy,N,O,aD,bx,by,bz,aE,dz,bA int32
var dA,bB,dB,aF,dC,dD,aG,dE,dF,dG,bC,bD,dH,bE,dI,dJ int32
var bF,ab,dK,dL,dM,dN,dO,dP,bG,bH,dQ,bI,dR,dS,bJ,bK int32
var bL,bM,dT,dU,bN,bO,dV,dW,dX,dY,bP,bQ,ac,dZ,aH,d0 int32
var d1,d2,bR,aI,aJ,aK,bS,ad,bT,d3,d4,bU,d5,bV,bW,aL int32
var aM,bX,bY,d6,aN,bZ,d7,b0,b1,d8,b2,d9,ea,eb,ec,b3 int32
var ed,ee,ef,eg,eh,b4,ei,ej,ek,el,b5,em,en,b6,eo,aO int32
var ep,eq,aP,er,aQ,aR,es,b7,aS,aT,aU,b8,b9,ca,aV,cb int32
var aW,P,aX,aY,et,eu,cc,ev,cd,w,ew,ce,cf,ex,ey,ez int32
var cg,eA,eB,eC,Q,aZ,a0,eD,eE,ch,eF,ci,q,eG,eH,cj int32
var eI,R,S,a1,ck,cl,cm,a2,eJ,cn,eK,eL,eM,eN,eO,eP int32
var co,cp,cq,eQ,eR,cr,cs,eS,eT,eU,eV,ct,cu,cv,cw,cx int32
var eW,cy,eX,eY,cz,cA,cB,eZ,cC,e0,e1,e2,e3,e4,e5,e6 int32
var e7,e8,e9,fa,cD,fb,fc,a3,cE,fd,fe,cF,ff,a4,fg,fh int32
var a5,cG,cH,cI,cJ,fi,fj,fk,fl,fm,f,e,cK,T,fn,fo int32
var cL,fp,U,V,a6,cM,cN,cO,a7,fq,cP,fr,fs,cQ,ft,cR int32
var fu,fv,a8,cS,cT,cU,cV,fw,cW,fx,fy,a9,cX,cY,cZ,x int32
var r,y,j,s,fz,c0,W,ba,bb,fA,fB,c1,fC,c2,ae,fD int32
var c3,c4,c5,af,ag,fE int32
var fF int64
_,_,_,_,_,_=dr,dM,ed,ei,ew,fk
l=0
c6=m.G0
c=c6-48
m.G0=c
*_u8(a,uint32(l2))=uint8(l)
c7= *_i32(a,uint32(l0)+8)
if c7!=0{goto H
}
if l3==0{af=c
ag=l
goto j
}
c3=c
c4=l
c5=l
I: *_u8(a,uint32(l4))=uint8(c4)
af=c3
ag=c5
j:m.G0=af+48
return ag
d:Fn11863(m)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
H:b=l1
ah=l
bc=l
bd=l
be=l
J:z=ah
A=bc
B=0
i=bd
F=ah
ai=be
K:C=ai+1
n= *_i32(a,uint32(l0+12+ai<<2))
G=int32(*_u16(a,uint32(n)))
if G!=549{goto L
}
aj= *_i32(a,uint32(n)+8)
db= *_i32(a,uint32(aj)+8)
dc= *(*int32)(unsafe.Add(a,_consts[45]))
o=m.T0[dc].(func(*base.Module,int32)int32)(m,db)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(aj)+8)=o
de=int32(*_u8(a,uint32(o)+4))
if de&64!=0{goto M
}
N:X= *_i32(a,uint32(n)+12)
bf=0
if z|base.B2i32(b==bf)==bf{goto O
}
P:bp=1
*_u8(a,uint32(l2))=uint8(bp)
t=o
D= -1
u=i
v=bp
k:if A==0{goto Q
}
Fn13872(m,64,8465589,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:W= *(*int32)(unsafe.Add(a,_consts[46]))
ba= *_i32(a,uint32(W)+64)
*_i32(a,uint32(W)+64)=ba+1
bb= *(*int32)(unsafe.Add(a,_consts[47]))
if uint32(ba)<uint32(bb){goto R
}
*(*int32)(unsafe.Add(a,_consts[47]))=bb<<2
fB= *_i32(a,uint32(W)+68)
c1=Fn11463(m,fB,bb*112)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
*_i32(a,uint32(W)+68)=c1
c2=c1
S:ae=c2+ba*28
*_i32(a,uint32(ae)+24)=199
*_i64(a,uint32(ae)+4)= -1
*_i64(a,uint32(ae)+12)=4294967295
fD= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(ae)+20)=fD
af=c
ag=c0
goto j
T:if l3!=0{c3=c
c4=r
c5=j
goto I
}
if s&1==0{af=c
ag=j
goto j
}
c0=j
goto n
c:fz= *_i32(a,uint32(l0)+8)
if uint32(C)<uint32(fz){z=x
A=r
B=y
i=j
F=s
ai=C
goto K
}
goto T
o:fw= *(*int32)(unsafe.Add(a,_consts[45]))
cW=m.T0[fw].(func(*base.Module,int32)int32)(m,E)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy= *_i32(a,uint32(cW)+4)
a9=cV+O<<4
*_i32(a,uint32(a9)+12)=0
*_i32(a,uint32(a9))=cW
if(fy|bw)&64!=0{goto U
}
cX=262
V: *_i32(a,uint32(a9)+8)=cX
*_i32(a,uint32(k)+8)=O
cY= *(*int32)(unsafe.Add(a,_consts[46]))
cZ= *_i32(a,uint32(cY)+56)
*_i32(a,uint32(cY)+56)=cZ+8
*_i32(a,uint32(k)+12)=cZ
x=0
r=0
y=I
j=J
s=K
goto c
b:cK=0
T=Fn11847(m,cK,f,c+24,cK)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if e!=0{goto W
}
*_i32(a,uint32(T)+8)=h
*_i32(a,uint32(T)+12)=h<<4+32
x=z
r=A
y=at
j=au
s=av
goto c
p:fi= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(c)<=uint32(fi){goto d
}
fj= *(*int32)(unsafe.Add(a,_consts[50]))
fk=Fn11900(m,c+24,g,4,1)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
Fn11892(m,fj,c+24,g)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
f=185
e=cJ
goto b
q:ff= *(*int32)(unsafe.Add(a,_consts[45]))
a4=m.T0[ff].(func(*base.Module,int32)int32)(m,d)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
fh= *_i32(a,uint32(a4)+4)
a5=cF+S<<4
*_i32(a,uint32(a5)+12)=0
*_i32(a,uint32(a5))=a4
if(fh|cj)&64!=0{goto X
}
cG=262
Y: *_i32(a,uint32(a5)+8)=cG
*_i32(a,uint32(q)+8)=S
cH= *(*int32)(unsafe.Add(a,_consts[46]))
cI= *_i32(a,uint32(cH)+56)
*_i32(a,uint32(cH)+56)=cI+8
*_i32(a,uint32(q)+12)=cI
cJ=a4
goto p
Z:fa= *(*int32)(unsafe.Add(a,_consts[50]))
cD= *_i32(a,uint32(n)+8)
Fn11891(m,c+24,cD)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
Fn11892(m,fa,c+24,cD)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
a3=0
cE=Fn11847(m,a3,165,c+24,a3)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
*_i32(a,uint32(cE)+12)=i<<4+32
*_i32(a,uint32(cE)+8)=i
fe= *_i32(a,uint32(l0)+8)
if uint32(C)<uint32(fe){b=a3
ah=1
bc=A
bd=i
be=C
goto J
}
c0=i
goto n
aa:e9= *_i32(a,uint32(R)+124)
cF=e9
goto q
ab:e8= *_i32(a,uint32(N)+124)
cV=e8
goto o
ac:Fn13872(m,64,8854949,0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ad:Fn13872(m,64,8988259,0)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ae:Fn13872(m,64,8487536,0)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
af:Fn13872(m,64,8854766,0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ag:Fn13872(m,64,8854949,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ah:Fn13872(m,64,8537048,0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:f=116
e=d
goto b
e:eL= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(c)<=uint32(eL){goto d
}
eM= *(*int32)(unsafe.Add(a,_consts[50]))
Fn11891(m,c+24,g)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
Fn11892(m,eM,c+24,g)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
eP=int32(*_u8(a,uint32(c)+24))
switch eP-4{case 0:goto ai
default:case 4:goto aj
}
if b==0{goto g
}
if h== -1{goto g
}
cA=h-1
cB= *_i32(a,uint32(b)+20)
if uint32(cA)<uint32(cB){cC=cA
goto r
}
eZ=int32(*_u8(a,uint32(b)+5))
if eZ&64!=0{cC=cB
goto r
}
f=65
e=d
goto b
f:aN=g
ak:bZ=int32(*_u16(a,uint32(aN)))
switch bZ-512{case 0,1,3:goto s
case 2:goto e
default:}
switch bZ-768{case 0,2:goto s
case 1:goto e
default:}
if b==0{goto t
}
if h== -1{goto t
}
b0=h-1
b1= *_i32(a,uint32(b)+20)
if uint32(b1)<=uint32(b0){goto al
}
b2=b0
am:d9= *_i32(a,uint32(b)+28)
ea=int32(*_u8(a,uint32(d9+b2*20)+11))
if ea&6==0{goto u
}
eb= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(c)<=uint32(eb){goto d
}
ec= *(*int32)(unsafe.Add(a,_consts[50]))
b3=1
ed=Fn11900(m,c+24,g,b3,b3)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
Fn11892(m,ec,c+24,g)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
f=67
e=d
goto b
an:ac= *_i32(a,uint32(g)+8)
dZ=int32(*_u16(a,uint32(ac)))
if dZ!=129{goto e
}
aH=0
d0=m.G0
d1=m.G4
if d0-d1<65536{goto ao
}
d2=m.G0
m.G0=d2-32
bR= *_i32(a,uint32(ac)+8)
if bR==0{goto ap
}
aI=aH
aJ=ac+12
aK=bR
bS=aH
aq:ad= *_i32(a,uint32(aJ))
if ad!=0{goto ar
}
aL=aI
aM=aK
as:bX=bS+1
if uint32(bX)<uint32(aM){aI=aL
aJ=aJ+4
aK=aM
bS=bX
goto aq
}
bY=aL
at:d6=m.G0
m.G0=d6+32
if bY==0{goto e
}
goto f
h:dK= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(c)<=uint32(dK){goto d
}
dL= *(*int32)(unsafe.Add(a,_consts[50]))
dM=Fn11900(m,c+24,g,ab,0)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
Fn11892(m,dL,c+24,g)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=int32(*_u8(a,uint32(c)+24))
if dP&3!=0{goto au
}
bK=50
if b==0{f=bK
e=d
goto b
}
if h== -1{f=bK
e=d
goto b
}
bL=h-1
bM= *_i32(a,uint32(b)+20)
if uint32(bM)<=uint32(bL){goto av
}
dU= *_i32(a,uint32(b)+28)
bN= *_i32(a,uint32(dU+bL*20)+8)
if bN&33554432==0{bP=bN
goto v
}
f=106
e=d
goto b
w:if b==0{ab=4
goto h
}
bC=h-1
bD= *_i32(a,uint32(b)+20)
if uint32(bC)<uint32(bD){bE=bC
goto x
}
dH=int32(*_u8(a,uint32(b)+5))
if dH&64!=0{bE=bD
goto x
}
ab=0
goto h
aw:if uint32(Z-768)<3{goto w
}
if Z!=256{goto e
}
aF= *_i32(a,uint32(g)+8)
dC=int32(*_u16(a,uint32(aF)))
if dC!=64{goto f
}
dD=int32(*_u8(a,uint32(aF)+16))
if dD!=6{goto f
}
aG= *_i32(a,uint32(aF)+8)
dE= *_i32(a,uint32(aG)+16)
if dE!=7{goto f
}
dF= *_i32(a,uint32(aG)+20)
dG= *_i32(a,uint32(aG+23))
if dF^1112493127|(dG^1397506370)!=0{goto f
}
ab=0
goto h
l:L= *(*int32)(unsafe.Add(a,_consts[46]))
aB= *_i32(a,uint32(L)+64)
*_i32(a,uint32(L)+64)=aB+1
aC= *(*int32)(unsafe.Add(a,_consts[47]))
if uint32(aB)<uint32(aC){goto ax
}
*(*int32)(unsafe.Add(a,_consts[47]))=aC<<2
du= *_i32(a,uint32(L)+68)
bu=Fn11463(m,du,aC*112)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(L)+68)=bu
bv=bu
ay:k=bv+aB*28
*_i32(a,uint32(k)+24)=213
*_i64(a,uint32(k)+4)= -1
*_i64(a,uint32(k)+12)=4294967295
dw= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(k)+20)=dw
if aA==0{goto az
}
bB=0
dB=int32(*_u16(a,uint32(az)))
if dB==1{goto aA
}
*_i32(a,uint32(k)+8)=aa
*_i32(a,uint32(k)+12)=aa<<4+32
x=0
r=bB
y=I
j=J
s=K
goto c
aB:br=X+2
bs=1
if t==0{goto aC
}
do=int32(*_u8(a,uint32(l5)+8))
if do!=0{goto aD
}
bt=Fn13254(m)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i32(a,uint32(l5)+8)=775
*_i32(a,uint32(l5))=bt
ay=bt
aE: *_i32(a,uint32(c)+16)=4
fF=int64(*_u32(a,uint32(ay)+24))
*_i64(a,uint32(c)+8)=fF
dr=Fn13284(m,ay,t,c+8)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
E=t
aa=D
az=br
aA=0
I=bs
J=u
K=v
goto l
aF:ax=1
dn=int32(*_u16(a,uint32(n)+2))
if dn==ax{goto aG
}
E=0
aa=C
az=n+2
aA=ax
I=B
J=as
K=F
goto l
aH:if z!=0{goto ac
}
aw=1
dm=int32(*_u16(a,uint32(X)+2))
if dm!=aw{goto aB
}
x=0
r=aw
y=1
j=u
s=v
goto c
y:switch Z-512{case 0,1,2,3,7:goto f
case 4,38:goto w
case 5,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto e
case 6:goto an
default:goto aw
}
aI:as=i+(Y^1)
if G==4{goto aF
}
Z=G
g=n
d=0
h=C
at=B
au=as
av=F
goto y
Q:bq=int32(*_u16(a,uint32(X)))
if bq==4{goto aH
}
Z=bq
g=X
d=t
h=D
at=1
au=u
av=v
goto y
aJ:if z!=0{goto af
}
if G==4{goto aK
}
Y=0
aL:if base.B2i32(Y==0)&(B&1)!=0{goto ae
}
if A==0{goto aI
}
if Y!=0{goto ad
}
Fn13872(m,64,8465589,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
L:if G!=258{goto aJ
}
if B&1!=0{goto ah
}
if l3!=0{goto ag
}
if b!=0{goto aM
}
aN:c9=1
*_u8(a,uint32(l2))=uint8(c9)
aO:da= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(da)<uint32(c){goto Z
}
goto d
aM:c8=int32(*_u8(a,uint32(b)+5))
if c8&64==0{goto aO
}
goto aN
a:return 0
M:df=0
*_u8(a,uint32(aj)+17)=uint8(df)
goto N
O:bg= -1
bh= *_i32(a,uint32(b)+20)
if bh==0{p=bg
goto m
}
dg= *_i32(a,uint32(b)+28)
ak=dg
H=1
aP:al= *_i32(a,uint32(ak))
if o==al{goto aQ
}
am= *_i32(a,uint32(al)+16)
dh= *_i32(a,uint32(o)+16)
if am!=dh{goto z
}
an=0
if am==an{ar=an
goto A
}
ao=al+20
ap=o+20
bi=am
aR:bj=int32(*_u8(a,uint32(ao)))
bk=int32(*_u8(a,uint32(ap)))
if bj==bk{goto aS
}
ar=bj-bk
A:if ar!=0{goto z
}
p=H
m:bm=1
bn=0
if(base.B2i32(p!=i+bm)|F)&bm==bn{goto aT
}
bo=1
if p!= -1{t=o
D=p
u=i
v=bo
goto k
}
di=int32(*_u8(a,uint32(b)+5))
if di&64==0{t=o
D= -1
u=i
v=bo
goto k
}
goto P
aU:p=bg
goto m
aQ:p=H
goto m
z:if uint32(H)<uint32(bh){ak=ak+20
H=H+1
goto aP
}
goto aU
aS:aq=1
bl=bi-aq
if bl!=0{ao=ao+aq
ap=ap+aq
bi=bl
goto aR
}
ar=an
goto A
aT:t=0
D=p
u=p
v=bn
goto k
aK:dk=int32(*_u16(a,uint32(n)+2))
Y=base.B2i32(dk==1)
goto aL
aG:x=0
r=ax
y=B
j=as
s=F
goto c
aC:E=0
aa=D
az=br
aA=aw
I=bs
J=u
K=v
goto l
aD:dp= *_i32(a,uint32(l5))
ay=dp
goto aE
ax:dt= *_i32(a,uint32(L)+68)
bv=dt
goto ay
az:dx=1
*_u8(a,uint32(k)+26)=uint8(dx)
bw= *_i32(a,uint32(E)+4)
if bw&64==0{goto aV
}
aW:N= *(*int32)(unsafe.Add(a,_consts[46]))
O= *_i32(a,uint32(N)+116)
*_i32(a,uint32(N)+116)=O+1
aD= *(*int32)(unsafe.Add(a,_consts[51]))
if uint32(O)<uint32(aD){goto ab
}
bx=aD
by=aD<<4
aX:bz=by+256
aE=bx+16
if uint32(aE)<=uint32(O){bx=aE
by=bz
goto aX
}
*(*int32)(unsafe.Add(a,_consts[51]))=aE
dz= *_i32(a,uint32(N)+124)
bA=Fn11463(m,dz,bz)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
*_i32(a,uint32(N)+124)=bA
cV=bA
goto o
aV:dy= *_i32(a,uint32(E))
*_i32(a,uint32(E))=dy+1
goto aW
aA:x=0
r=bB
y=I
j=J
s=K
goto c
x:dI= *_i32(a,uint32(b)+28)
dJ= *_i32(a,uint32(dI+bE*20)+8)
if dJ&100663296!=0{goto aY
}
bF=0
aZ:ab=bF
goto h
aY:bF=4
goto aZ
au:if b==0{goto g
}
bG=h-1
bH= *_i32(a,uint32(b)+20)
if uint32(bG)<uint32(bH){bI=bG
goto B
}
dQ=int32(*_u8(a,uint32(b)+5))
if dQ&64!=0{bI=bH
goto B
}
f=65
e=d
goto b
B:dR= *_i32(a,uint32(b)+28)
dS= *_i32(a,uint32(dR+bI*20)+8)
if dS&33554432!=0{goto a0
}
bJ=65
a1:f=bJ
e=d
goto b
a0:bJ=116
goto a1
v:if bP&67108864!=0{goto a2
}
bQ=117
a3:f=bQ
e=d
goto b
a4:bO=bM*20
dV= *_i32(a,uint32(b)+28)
dW=int32(*_u8(a,uint32(bO+dV)+11))
if dW&2!=0{goto a5
}
dX= *_i32(a,uint32(b)+28)
dY= *_i32(a,uint32(dX+bO)+8)
bP=dY
goto v
av:dT=int32(*_u8(a,uint32(b)+5))
if dT&64!=0{goto a4
}
f=117
e=d
goto b
a5:f=106
e=d
goto b
a2:bQ=65
goto a3
ao:base.Wasm_trap_unreachable()
for{}
ap:bY=aH
goto at
ar:bT= *_i32(a,uint32(ad)+8)
d3=int32(*_u16(a,uint32(bT)))
if d3!=129{goto a6
}
bU=Fn11902(m,bT)
a=m.M
*_u16(a,uint32(ad)+2)=uint16(bU)
d5= *_i32(a,uint32(ac)+8)
bV=bU
bW=d5
a7:aL=base.B2i32((aI|bV)&65535!=0)
aM=bW
goto as
a6:d4=int32(*_u16(a,uint32(ad)+2))
bV=d4
bW=aK
goto a7
s:d7= *_i32(a,uint32(aN)+8)
aN=d7
goto ak
t:em=int32(*_u16(a,uint32(g)))
if em!=256{goto C
}
en=int32(*_u16(a,uint32(l0)))
if en&65534==64{goto a8
}
b6=4
a9:eo= *_i32(a,uint32(l0+b6))
*(*int32)(unsafe.Add(a,_consts[48]))=eo
aO= *_i32(a,uint32(g)+8)
ep=int32(*_u16(a,uint32(aO)))
if ep!=64{goto i
}
eq=int32(*_u8(a,uint32(aO)+16))
if eq!=6{goto i
}
aP= *_i32(a,uint32(aO)+8)
er= *(*int32)(unsafe.Add(a,_consts[52]))
aQ= *_i32(a,uint32(er)+88)
if aP!=aQ{goto ba
}
bb:P= *(*int32)(unsafe.Add(a,_consts[46]))
aX= *_i32(a,uint32(P)+64)
*_i32(a,uint32(P)+64)=aX+1
aY= *(*int32)(unsafe.Add(a,_consts[47]))
if uint32(aX)<uint32(aY){goto bc
}
*(*int32)(unsafe.Add(a,_consts[47]))=aY<<2
eu= *_i32(a,uint32(P)+68)
cc=Fn11463(m,eu,aY*112)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
*_i32(a,uint32(P)+68)=cc
cd=cc
bd:w=cd+aX*28
*_i32(a,uint32(w)+4)= -1
*_i32(a,uint32(w)+24)=67109048
*_i64(a,uint32(w)+8)= -1
ew=28088596
ce= *(*int32)(unsafe.Add(a,_consts[46]))
cf= *_i32(a,uint32(ce)+44)
*_i32(a,uint32(ce)+44)=cf+1
ex= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(w)+12)=cf
*_i32(a,uint32(w)+16)=0
*_i32(a,uint32(w)+20)=ex
ey=4
*_u8(a,uint32(c)+24)=uint8(ey)
ez= *_i32(a,uint32(w)+12)
*_i32(a,uint32(c)+32)=ez
cg= *(*int32)(unsafe.Add(a,_consts[46]))
eA= *_i32(a,uint32(cg)+4)
*_i32(a,uint32(cg)+4)=eA|131072
f=66
e=d
goto b
u:eg= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(c)<=uint32(eg){goto d
}
eh= *(*int32)(unsafe.Add(a,_consts[50]))
b4=0
ei=Fn11900(m,c+24,g,b4,b4)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
Fn11892(m,eh,c+24,g)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
el=int32(*_u8(a,uint32(c)+24))
if el==2{goto be
}
b5=117
bf:f=b5
e=d
goto b
al:d8=int32(*_u8(a,uint32(b)+5))
if d8&64==0{goto u
}
b2=b1
goto am
be:b5=65
goto bf
C:Q= *(*int32)(unsafe.Add(a,_consts[46]))
aZ= *_i32(a,uint32(Q)+64)
*_i32(a,uint32(Q)+64)=aZ+1
a0= *(*int32)(unsafe.Add(a,_consts[47]))
if uint32(aZ)<uint32(a0){goto bg
}
*(*int32)(unsafe.Add(a,_consts[47]))=a0<<2
eE= *_i32(a,uint32(Q)+68)
ch=Fn11463(m,eE,a0*112)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
*_i32(a,uint32(Q)+68)=ch
ci=ch
bh:q=ci+aZ*28
*_i32(a,uint32(q)+24)=100
*_i64(a,uint32(q)+4)= -1
*_i64(a,uint32(q)+12)=4294967295
eG= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(q)+20)=eG
if d!=0{goto bi
}
*_i32(a,uint32(q)+8)=h
cJ=0
goto p
a8:b6=20
goto a9
i:eB=Fn11893(m,c+24,g,0)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if eB!=0{goto C
}
f=66
e=d
goto b
ba:aR= *_i32(a,uint32(aP)+16)
es= *_i32(a,uint32(aQ)+16)
if aR!=es{goto i
}
b7=20
aS=0
if aR==aS{aW=aS
goto D
}
aT=aP+b7
aU=aQ+b7
b8=aR
bj:b9=int32(*_u8(a,uint32(aT)))
ca=int32(*_u8(a,uint32(aU)))
if b9==ca{goto bk
}
aW=b9-ca
D:if aW!=0{goto i
}
goto bb
bk:aV=1
cb=b8-aV
if cb!=0{aT=aT+aV
aU=aU+aV
b8=cb
goto bj
}
aW=aS
goto D
bc:et= *_i32(a,uint32(P)+68)
cd=et
goto bd
bg:eD= *_i32(a,uint32(Q)+68)
ci=eD
goto bh
bi:eH=1
*_u8(a,uint32(q)+26)=uint8(eH)
cj= *_i32(a,uint32(d)+4)
if cj&64==0{goto bl
}
bm:R= *(*int32)(unsafe.Add(a,_consts[46]))
S= *_i32(a,uint32(R)+116)
*_i32(a,uint32(R)+116)=S+1
a1= *(*int32)(unsafe.Add(a,_consts[51]))
if uint32(S)<uint32(a1){goto aa
}
ck=a1
cl=a1<<4
bn:cm=cl+256
a2=ck+16
if uint32(a2)<=uint32(S){ck=a2
cl=cm
goto bn
}
*(*int32)(unsafe.Add(a,_consts[51]))=a2
eJ= *_i32(a,uint32(R)+124)
cn=Fn11463(m,eJ,cm)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
*_i32(a,uint32(R)+124)=cn
cF=cn
goto q
bl:eI= *_i32(a,uint32(d))
*_i32(a,uint32(d))=eI+1
goto bm
aj:cv=66
if b==0{f=cv
e=d
goto b
}
if h== -1{f=cv
e=d
goto b
}
cw=h-1
cx= *_i32(a,uint32(b)+20)
if uint32(cw)<uint32(cx){cy=cw
goto E
}
eW=int32(*_u8(a,uint32(b)+5))
if eW&64!=0{cy=cx
goto E
}
f=117
e=d
goto b
ai:co=50
if b==0{f=co
e=d
goto b
}
if h== -1{f=co
e=d
goto b
}
cp=h-1
cq= *_i32(a,uint32(b)+20)
if uint32(cq)<=uint32(cp){goto bo
}
eR= *_i32(a,uint32(b)+28)
cr= *_i32(a,uint32(eR+cp*20)+8)
if cr&33554432==0{ct=cr
goto F
}
f=106
e=d
goto b
F:if ct&67108864!=0{goto bp
}
cu=117
bq:f=cu
e=d
goto b
br:cs=cq*20
eS= *_i32(a,uint32(b)+28)
eT=int32(*_u8(a,uint32(cs+eS)+11))
if eT&2!=0{goto bs
}
eU= *_i32(a,uint32(b)+28)
eV= *_i32(a,uint32(eU+cs)+8)
ct=eV
goto F
bo:eQ=int32(*_u8(a,uint32(b)+5))
if eQ&64!=0{goto br
}
f=117
e=d
goto b
bs:f=106
e=d
goto b
bp:cu=65
goto bq
E:eX= *_i32(a,uint32(b)+28)
eY= *_i32(a,uint32(eX+cy*20)+8)
if eY&100663296!=0{goto bt
}
cz=117
bu:f=cz
e=d
goto b
bt:cz=67
goto bu
r:e0= *_i32(a,uint32(b)+28)
e1=int32(*_u8(a,uint32(e0+cC*20)+11))
if e1&2!=0{goto g
}
f=65
e=d
goto b
X:cG=6
goto Y
G:ft= *(*int32)(unsafe.Add(a,_consts[45]))
cR=m.T0[ft].(func(*base.Module,int32)int32)(m,e)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv= *_i32(a,uint32(cR)+4)
a8=cQ+V<<4
*_i32(a,uint32(a8)+12)=0
*_i32(a,uint32(a8))=cR
if(fv|cL)&64!=0{goto bv
}
cS=262
bw: *_i32(a,uint32(a8)+8)=cS
*_i32(a,uint32(T)+8)=V
cT= *(*int32)(unsafe.Add(a,_consts[46]))
cU= *_i32(a,uint32(cT)+56)
*_i32(a,uint32(cT)+56)=cU+8
*_i32(a,uint32(T)+12)=cU
x=z
r=A
y=at
j=au
s=av
goto c
bx:fs= *_i32(a,uint32(U)+124)
cQ=fs
goto G
W:fo=1
*_u8(a,uint32(T)+26)=uint8(fo)
cL= *_i32(a,uint32(e)+4)
if cL&64==0{goto by
}
bz:U= *(*int32)(unsafe.Add(a,_consts[46]))
V= *_i32(a,uint32(U)+116)
*_i32(a,uint32(U)+116)=V+1
a6= *(*int32)(unsafe.Add(a,_consts[51]))
if uint32(V)<uint32(a6){goto bx
}
cM=a6
cN=a6<<4
bA:cO=cN+256
a7=cM+16
if uint32(a7)<=uint32(V){cM=a7
cN=cO
goto bA
}
*(*int32)(unsafe.Add(a,_consts[51]))=a7
fq= *_i32(a,uint32(U)+124)
cP=Fn11463(m,fq,cO)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
*_i32(a,uint32(U)+124)=cP
cQ=cP
goto G
by:fp= *_i32(a,uint32(e))
*_i32(a,uint32(e))=fp+1
goto bz
bv:cS=6
goto bw
U:cX=6
goto V
R:fA= *_i32(a,uint32(W)+68)
c2=fA
goto S
}
func Fn14797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,K,dT,b,L,bs,bt,u,bu,d,r,bv,N,bw,aq,bx int32
var by,dU,dV,ar,bz,bA,bB,dW,dX,as,bC,at,bD,bE,dY,dZ int32
var c,O,o,d0,d1,bF,d2,d3,bG,P,Q,R,bH,bI,bJ,bK int32
var d4,S,bL,bM,bN,bO,bP,d5,bQ,d6,au,av,T,bR,bS,bT int32
var d7,bU,aw,bV,d8,bW,bX,bY,bZ,b0,ax,v,U,i,ay,az int32
var aA,h,C,b1,b2,s,b3,b4,d9,e,aB,b5,b6,b7,b8,j int32
var aC,p,b9,ca,aD,cb,cc,cd,ce,cf,aE,V,cg,W,X,aF int32
var aG,ea,aH,aI,aJ,aK,eb,ch,ci,Y,cj,ck,ec,ed,cl,Z int32
var cm,aL,cn,co,cp,aa,cq,ee,ef,cr,eg,aM,aN,k,cs,eh int32
var D,ei,ab,ej,ek,el,em,en,eo,ep,eq,er,es,ct,cu,cv int32
var cw,cx,l,cy,et,ac,eu,ad,ev,ew,ex,ey,ez,eA,eB,eC int32
var eD,eE,aO,cz,ae,cA,cB,eF,eG,cC,eH,cD,E,cE,cF,aP int32
var cG,cH,cI,aQ,aR,cJ,aS,cK,aT,eI,cL,aU,cM,F,aV,cN int32
var aW,cO,cP,G,aX,aY,aZ,a0,a1,a2,cQ,cR,a3,a4,af,H int32
var a5,cS,cT,eJ,eK,a6,cU,ag,a7,a8,cV,cW,eL,w,I,cX int32
var cY,eM,cZ,eN,c0,c1,c2,c3,c4,a9,eO,c5,c6,ba,eP,bb int32
var c7,bc,ah,ai,bd,be,c8,bf,bg,eQ,eR,bh,eS,eT,bi,eU int32
var c9,g,J,da,db,x,dc,eV,q,dd,eW,eX,eY,de,eZ,e0 int32
var e1,df,e2,e3,e4,dg,e5,e6,bj,dh,bk,di,e7,bl,dj,e8 int32
var e9,dk,dl,dm,bm,y,z,dn,do,dp,aj,fa,ak,al,dq,dr int32
var fb,ds,fc,dt,fd,du,dv,dw,dx,dy,dz,dA,bn,bo,dB,bp int32
var dC,fe,dD,dE,A,dF,dG,dH,dI,n,ff,am,fg,fh,fi,fj int32
var fk,fl,fm,bq,dJ,dK,an,dL,fn,fo,dM,ao,dN,dO,br,dP int32
var dQ,dR,fp,dS,fq,ap int32
var t,B int64
f=l2
K=0
dT=m.G0
b=dT-96
m.G0=b
L=(K-l4)&3
bs=l5-L
if uint32(bs)<=uint32(l5){goto k
}
bt=K
l:if uint32(bt)<4864{goto m
}
if 255<uint32(f){goto n
}
u=l4+L
bu=0
base.MemoryFill(m,u,bu,int32(4096))
if uint32(L)<=uint32(l5){goto o
}
d=bu
p:r=d+4096
base.MemoryFill(m,r,int32(0),int32(768))
bv=f+1
if f!=0{goto q
}
bC=K
r:at= *_i32(a,uint32(l1+bC<<2))
if uint32(at)<165{goto s
}
bD=189-base.I32_clz(at)
t:bE=r+bD<<2
dY=int32(*_u16(a,uint32(bE)))
dZ=dY+1
*_u16(a,uint32(bE))=uint16(dZ)
u:c=d+8
O=0
v:o=O+d
d0=int32(*_u16(a,uint32(o)+uint32(_consts[53])))
d1=int32(*_u16(a,uint32(o)+uint32(_consts[54])))
bF=d0+d1
*_u16(a,uint32(o)+uint32(_consts[55]))=uint16(bF)
*_u16(a,uint32(o)+uint32(_consts[53]))=uint16(bF)
if base.B2i32(O== -760)==0{goto w
}
if f==0{goto x
}
P=0
Q=l1
y:R= *_i32(a,uint32(Q))
if uint32(R)<165{goto z
}
bH=189-base.I32_clz(R)
A:bI=r+bH<<2
bJ=int32(*_u16(a,uint32(bI)+6))
bK=c+bJ<<3
*_i32(a,uint32(bK))=R
d4=bJ+1
*_u16(a,uint32(bI)+6)=uint16(d4)
*_u8(a,uint32(bK)+6)=uint8(P)
S= *_i32(a,uint32(Q+4))
if uint32(S)<165{goto B
}
bL=189-base.I32_clz(S)
C:bM=2
bN=r+bL<<(uint(bM)%32)
bO=int32(*_u16(a,uint32(bN)+6))
bP=1
d5=bO+bP
*_u16(a,uint32(bN)+6)=uint16(d5)
bQ=c+bO<<3
*_i32(a,uint32(bQ))=S
d6=P+bP
*_u8(a,uint32(bQ)+6)=uint8(d6)
au=P+bM
if bv&510!=au{P=au
Q=Q+8
goto y
}
if f&1!=0{goto D
}
av=au
E:T= *_i32(a,uint32(l1+av<<2))
if uint32(T)<165{goto F
}
bR=189-base.I32_clz(T)
G:bS=r+bR<<2
bT=int32(*_u16(a,uint32(bS)+6))
d7=bT+1
*_u16(a,uint32(bS)+6)=uint16(d7)
bU=c+bT<<3
*_u8(a,uint32(bU)+6)=uint8(av)
*_i32(a,uint32(bU))=T
D:aw=0
H:bV=aw+d
d8=int32(*_u16(a,uint32(bV)+uint32(_consts[56])))
bW=int32(*_u16(a,uint32(bV)+uint32(_consts[57])))
bX=d8-bW
if 2<=bX{goto I
}
J:bY=aw+4
if bY!=104{aw=bY
goto H
}
bZ=1
b0=f<<3+d
ax=f+bZ
v=ax
U=f+254
i=f+255
ay=b0+2047
az=f-bZ
aA=b0+15
h=f
K:C=1
b1=8
b2=i-C
s=c+h<<3
b3= *_i32(a,uint32(s))
if b3==0{v=v-C
U=U-C
i=b2
ay=ay-b1
az=az-C
aA=aA-b1
h=h-C
goto K
}
b4=256
*_u16(a,uint32(s)+4)=uint16(b4)
*_u16(a,uint32(s-4))=uint16(b4)
d9= *_i32(a,uint32(s-8))
*_i32(a,uint32(u)+2056)=d9+b3
if l3!=0{goto L
}
e=11
M:if 2<=h{goto N
}
*_i32(a,uint32(u))= -2147483648
cu=0
*_u8(a,uint32(s+2047))=uint8(cu)
if h<cu{goto c
}
d:cv=3
cw=v&cv
cx=0
if uint32(cv)<=uint32(h){goto O
}
cz=cx
P:ae=cz<<3+d+15
cA=cw
Q:cB=3
eF=int32(*_u16(a,uint32(ae-cB)))
eG=int32(*_u8(a,uint32(c+eF<<(uint(cB)%32))+7))
cC=1
eH=eG+cC
*_u8(a,uint32(ae))=uint8(eH)
cD=cA-cC
if cD!=0{ae=ae+8
cA=cD
goto Q
}
c:E=int32(*_u8(a,uint32(s)+7))
if uint32(E)<=uint32(e){goto R
}
cE=E-e
cF=h
aP=aA
cG=E
cH=0
S: *_u8(a,uint32(aP))=uint8(e)
cI=int32(int64(int32(int64(cH)+int64(int32(1)<<(uint(cE)%32))))+int64(int32(-1)<<(uint(E-cG)%32)))
aQ=cF-1
aR=aP-8
cJ=int32(*_u8(a,uint32(aR)))
if uint32(e)<uint32(cJ){cF=aQ
aP=aR
cG=cJ
cH=cI
goto S
}
aS=aR
cK=0
T:aT=cK+1
eI=int32(*_u8(a,uint32(aS)))
cL=aS-8
if eI==e{aS=cL
cK=aT
goto T
}
t= -1085102592571150096
*_i64(a,uint32(b)+48)=t
*_i64(a,uint32(b)+40)=t
*_i64(a,uint32(b)+32)=t
*_i64(a,uint32(b)+24)=t
*_i64(a,uint32(b)+16)=t
*_i64(a,uint32(b)+8)=t
*_i64(a,uint32(b))=t
aU=cI>>(uint(cE)%32)
cM=aQ-aT
F=cM+1
if F<0{goto e
}
if F&1==0{goto U
}
aW=F
cO=e
V:if aT-2==aQ-1{goto e
}
cP=aW<<3
G=aW
aX=cO
aY=cP+d+15
aZ=cP|L+l4+7
W:a0=int32(*_u8(a,uint32(aY)))
if uint32(a0)<uint32(aX){goto X
}
a1=aX
Y:a2=int32(*_u8(a,uint32(aZ)))
if uint32(a2)<uint32(a1){goto Z
}
cQ=a1
aa:cR=16
if 1<G{G=G-2
aX=cQ
aY=aY-cR
aZ=aZ-cR
goto W
}
e:if 0<aU{goto ab
}
ba=aU
ac:if 0<=ba{g=e
goto a
}
eP= *_i32(a,uint32(b)+4)
bb=eP
c7=ba
bc=F
ad:ah=d+23+bb<<3
ai=c7
bd=bb+252645136
ae:if bd==0{goto af
}
eT=int32(*_u8(a,uint32(ah)))
bi=1
eU=eT-bi
*_u8(a,uint32(ah))=uint8(eU)
c9=ai+bi
if c9!=0{ah=ah+8
ai=c9
bd=bd+bi
goto ae
}
g=e
a:if 12<uint32(g){goto ag
}
J=0
*_u16(a,uint32(b)+24)=uint16(J)
B=0
*_i64(a,uint32(b)+16)=B
*_i64(a,uint32(b)+8)=B
*_i64(a,uint32(b))=B
*_u16(a,uint32(b)+88)=uint16(J)
*_i64(a,uint32(b)+80)=B
*_i64(a,uint32(b)+72)=B
*_i64(a,uint32(b)+64)=B
if h<J{goto f
}
da=3
db=v&da
if uint32(da)<=uint32(h){goto ah
}
dh=J
ai:bk=dh<<3+d+15
di=db
aj:e7=int32(*_u8(a,uint32(bk)))
bl=1
dj=b+e7<<(uint(bl)%32)
e8=int32(*_u16(a,uint32(dj)))
e9=e8+bl
*_u16(a,uint32(dj))=uint16(e9)
dk=di-bl
if dk!=0{bk=bk+8
di=dk
goto aj
}
f:if g==0{goto g
}
dl=g&3
if 4<=uint32(g){goto ak
}
dy=0
dz=g
al:dA=dz<<1
bn=dy
bo=dA+b
dB=dl
bp=dA+(b- -64)
am: *_u16(a,uint32(bp))=uint16(bn)
dC=2
fe=int32(*_u16(a,uint32(bo)))
dD=1
dE=dB-dD
if dE!=0{bn=int32(uint32((fe+bn)&65534)>>(uint(dD)%32))
bo=bo-dC
dB=dE
bp=bp-dC
goto am
}
g:A=l0+4
dF=3
dG=ax&dF
dH=0
if uint32(dF)<=uint32(f){goto an
}
dJ=dH
ao:dK=dG
an=dJ<<3+d+15
ap:dL=1
fn=int32(*_u8(a,uint32(an-dL)))
fo=int32(*_u8(a,uint32(an)))
*_i32(a,uint32(A+fn<<2))=fo
dM=dK-dL
if dM!=0{dK=dM
an=an+8
goto ap
}
aq:ao=A
dN=f+1
ar:dO= *_i32(a,uint32(ao))
br=dO&255
dP=1
dQ=b- -64+br<<(uint(dP)%32)
dR=int32(*_u16(a,uint32(dQ)))
fp=dR+dP
*_u16(a,uint32(dQ))=uint16(fp)
if br!=0{goto as
}
at:dS=dN-1
if dS!=0{ao=ao+4
dN=dS
goto ar
}
fq=0
*_u16(a,uint32(l0)+2)=uint16(fq)
*_u8(a,uint32(l0)+1)=uint8(f)
*_u8(a,uint32(l0))=uint8(g)
ap=g
b:m.G0=b+96
return ap
k:bt=bs
goto l
m:ap= -66
goto b
n:ap= -46
goto b
o:d=u
goto p
q:N=l1
bw=K
au:aq= *_i32(a,uint32(N))
if uint32(aq)<165{goto av
}
bx=189-base.I32_clz(aq)
aw:by=r+bx<<2
dU=int32(*_u16(a,uint32(by)))
dV=dU+1
*_u16(a,uint32(by))=uint16(dV)
ar= *_i32(a,uint32(N+4))
if uint32(ar)<165{goto ax
}
bz=189-base.I32_clz(ar)
ay:bA=2
bB=r+bz<<(uint(bA)%32)
dW=int32(*_u16(a,uint32(bB)))
dX=dW+1
*_u16(a,uint32(bB))=uint16(dX)
as=bw+bA
if bv&510!=as{N=N+8
bw=as
goto au
}
if f&1!=0{goto u
}
bC=as
goto r
av:bx=aq
goto aw
ax:bz=ar
goto ay
s:bD=at
goto t
w:d2=int32(*_u16(a,uint32(o)+uint32(_consts[58])))
d3=int32(*_u16(a,uint32(o)+uint32(_consts[53])))
bG=d2+d3
*_u16(a,uint32(o)+uint32(_consts[59]))=uint16(bG)
*_u16(a,uint32(o)+uint32(_consts[58]))=uint16(bG)
O=O-8
goto v
x:av=0
goto E
z:bH=R
goto A
B:bL=S
goto C
F:bR=T
goto G
I:Fn14798(m,c+bW<<3,0,bX-1)
a=m.M
goto J
L:e=l3
goto M
N:aB=257
if i<=aB{goto az
}
b5=i
aA:b6=b5&7
if 264<=i{goto aB
}
ca=aB
aC:aD=ca<<3+d+8
cb=b6
aD: *_i32(a,uint32(aD))=1073741824
cc=cb-1
if cc!=0{aD=aD+8
cb=cc
goto aD
}
aE: *_i32(a,uint32(u))= -2147483648
cd=257
if i<=cd{goto aF
}
ce=i
aG:cf=256
aE=d+2064
V=h-2
cg=cf
W=cf
aH:X=3
aF= *_i32(a,uint32(c+V<<(uint(X)%32)))
aG= *_i32(a,uint32(c+W<<(uint(X)%32)))
ea=base.B2i32(uint32(aG)<=uint32(aF))
aH=W+ea
aI=V-base.B2i32(uint32(aF)<uint32(aG))
aJ= *_i32(a,uint32(c+aI<<(uint(X)%32)))
aK= *_i32(a,uint32(c+aH<<(uint(X)%32)))
eb=base.B2i32(uint32(aK)<=uint32(aJ))
if uint32(aK)<=uint32(aJ){goto aI
}
ch=aI
aJ:ci=c+ch<<3
Y=cg+1
*_u16(a,uint32(ci)+4)=uint16(Y)
if uint32(aG)<=uint32(aF){goto aK
}
cj=V
aL:ck=c+cj<<3
*_u16(a,uint32(ck)+4)=uint16(Y)
ec= *_i32(a,uint32(ci))
ed= *_i32(a,uint32(ck))
*_i32(a,uint32(aE))=ec+ed
if Y!=ce{aE=aE+8
V=aI-base.B2i32(uint32(aJ)<uint32(aK))
cg=Y
W=aH+eb
goto aH
}
cl=0
*_u8(a,uint32(s+2047))=uint8(cl)
Z=h+254
cm=256
if uint32(cm)<=uint32(Z){goto aM
}
aL=Z
aN:if(i-aL)&3!=0{goto aO
}
aN=Z
aP:if uint32(Z-aL)<3{goto d
}
k=aN<<3+d-12
cs=aN+4
aQ:eh=int32(*_u16(a,uint32(k+24)))
D=3
ei=int32(*_u8(a,uint32(c+eh<<(uint(D)%32))+7))
ab=1
ej=ei+ab
*_u8(a,uint32(k+27))=uint8(ej)
ek=int32(*_u16(a,uint32(k+16)))
el=int32(*_u8(a,uint32(c+ek<<(uint(D)%32))+7))
em=el+ab
*_u8(a,uint32(k+19))=uint8(em)
en=int32(*_u16(a,uint32(k+8)))
eo=int32(*_u8(a,uint32(c+en<<(uint(D)%32))+7))
ep=eo+ab
*_u8(a,uint32(k+11))=uint8(ep)
eq=int32(*_u16(a,uint32(k)))
er=int32(*_u8(a,uint32(c+eq<<(uint(D)%32))+7))
es=er+ab
*_u8(a,uint32(k+D))=uint8(es)
ct=cs-4
if 259<ct{k=k-32
cs=ct
goto aQ
}
goto d
az:b5=aB
goto aA
aB:b7=257
if i<=b7{goto aR
}
b8=i
aS:j=d
aC=256
aT:p=1073741824
*_i32(a,uint32(j+2120))=p
*_i32(a,uint32(j+2112))=p
*_i32(a,uint32(j+2104))=p
*_i32(a,uint32(j+2096))=p
*_i32(a,uint32(j+2088))=p
*_i32(a,uint32(j+2080))=p
*_i32(a,uint32(j+2072))=p
*_i32(a,uint32(j+2064))=p
b9=aC+8
if b8&2147483640!=b9{j=j- -64
aC=b9
goto aT
}
if b6==0{goto aE
}
ca=aC+9
goto aC
aR:b8=b7
goto aS
aF:ce=cd
goto aG
aI:ch=aH
goto aJ
aK:cj=W
goto aL
aM:aL=cm
goto aN
aO:cn=256
if uint32(cn)<=uint32(U){goto aU
}
co=U
aV:cp=cl
aa=ay
aW:cq=3
ee=int32(*_u16(a,uint32(aa-cq)))
ef=int32(*_u8(a,uint32(c+ee<<(uint(cq)%32))+7))
cr=1
eg=ef+cr
*_u8(a,uint32(aa))=uint8(eg)
aM=cp+cr
if(az-co)&3!=aM{cp=aM
aa=aa-8
goto aW
}
aN=b2-aM
goto aP
aU:co=cn
goto aV
O:l=d
cy=cx
aX:et=int32(*_u16(a,uint32(l+12)))
ac=3
eu=int32(*_u8(a,uint32(c+et<<(uint(ac)%32))+7))
ad=1
ev=eu+ad
*_u8(a,uint32(l+15))=uint8(ev)
ew=int32(*_u16(a,uint32(l+20)))
ex=int32(*_u8(a,uint32(c+ew<<(uint(ac)%32))+7))
ey=ex+ad
*_u8(a,uint32(l+23))=uint8(ey)
ez=int32(*_u16(a,uint32(l+28)))
eA=int32(*_u8(a,uint32(c+ez<<(uint(ac)%32))+7))
eB=eA+ad
*_u8(a,uint32(l+31))=uint8(eB)
eC=int32(*_u16(a,uint32(l+36)))
eD=int32(*_u8(a,uint32(c+eC<<(uint(ac)%32))+7))
eE=eD+ad
*_u8(a,uint32(l+39))=uint8(eE)
aO=cy+4
if v&-4!=aO{l=l+32
cy=aO
goto aX
}
if cw==0{goto c
}
cz=aO
goto P
R:g=E
goto a
U:aV=int32(*_u8(a,uint32(cL+8)))
if uint32(aV)<uint32(e){goto aY
}
cN=e
aZ:aW=cM
cO=cN
goto V
aY: *_i32(a,uint32(b+(e-aV)<<2))=F
cN=aV
goto aZ
X: *_i32(a,uint32(b+(e-a0)<<2))=G
a1=a0
goto Y
Z: *_i32(a,uint32(b+(e-a2)<<2))=G-1
cQ=a2
goto aa
ab:a3=aU
a0:a4=base.I32_clz(a3)
if a4==31{ag=1
goto h
}
af=b+124-a4<<2
H=32-a4
a1:a5= *_i32(a,uint32(af+4))
if a5!= -252645136{goto a2
}
a3:a6=1
cU=H-a6
if uint32(a6)<uint32(cU){af=af-4
H=cU
goto a1
}
ag=a6
h:a7=b+ag<<2
a8=ag
a4:cV= *_i32(a,uint32(a7))
if cV!= -252645136{goto a5
}
cW=a8+1
if cW!=13{a7=a7+4
a8=cW
goto a4
}
eL= *_i32(a,uint32(b)+52)
w=eL
I=13
i:cX=w<<3
cY=c+cX
eM=int32(*_u8(a,uint32(cY)+7))
cZ=1
eN=eM+cZ
*_u8(a,uint32(cY)+7)=uint8(eN)
c0= -252645136
c1=I-cZ
c2=b+c1<<2
c3= *_i32(a,uint32(c2))
if c3==c0{goto a6
}
c4=c3
a7: *_i32(a,uint32(c2))=c4
a9=int32(int64(int32(-1)<<(uint(c1)%32))+int64(a3))
if w!=0{goto a8
}
c6=c0
a9: *_i32(a,uint32(b+I<<2))=c6
if 0<a9{a3=a9
goto a0
}
ba=a9
goto ac
ba:if 12<uint32(H){w=a5
I=H
goto i
}
ag=H
goto h
j:goto ba
a2:cS= *_i32(a,uint32(af))
if cS== -252645136{goto j
}
cT=3
eJ= *_i32(a,uint32(c+a5<<(uint(cT)%32)))
eK= *_i32(a,uint32(c+cS<<(uint(cT)%32)))
if uint32(eJ)<=uint32(eK<<1){goto j
}
goto a3
a5:w=cV
I=a8
goto i
a6:c4=w
goto a7
a8:eO=int32(*_u8(a,uint32(cX+u)+7))
if eO!=e-I{goto bb
}
c5=w-1
bc:c6=c5
goto a9
bb:c5= -252645136
goto bc
af:be=d+31+bc<<3
c8=bc+1
bd:bf=c8-1
bg=be-8
eQ=int32(*_u8(a,uint32(be-16)))
if e==eQ{be=bg
c8=bf
goto bd
}
eR=int32(*_u8(a,uint32(bg)))
bh=1
eS=eR-bh
*_u8(a,uint32(bg))=uint8(eS)
if-2<ai{g=e
goto a
}
bb=bf+bh
c7=ai+bh
bc=bf
goto ad
ag:ap= -1
goto b
ah:x=d+39
dc=J
be:eV=int32(*_u8(a,uint32(x-24)))
q=1
dd=b+eV<<(uint(q)%32)
eW=int32(*_u16(a,uint32(dd)))
eX=eW+q
*_u16(a,uint32(dd))=uint16(eX)
eY=int32(*_u8(a,uint32(x-16)))
de=b+eY<<(uint(q)%32)
eZ=int32(*_u16(a,uint32(de)))
e0=eZ+q
*_u16(a,uint32(de))=uint16(e0)
e1=int32(*_u8(a,uint32(x-8)))
df=b+e1<<(uint(q)%32)
e2=int32(*_u16(a,uint32(df)))
e3=e2+q
*_u16(a,uint32(df))=uint16(e3)
e4=int32(*_u8(a,uint32(x)))
dg=b+e4<<(uint(q)%32)
e5=int32(*_u16(a,uint32(dg)))
e6=e5+q
*_u16(a,uint32(dg))=uint16(e6)
bj=dc+4
if v&-4!=bj{x=x+32
dc=bj
goto be
}
if db==0{goto f
}
dh=bj
goto ai
ak:dm=g<<1-6
bm=0
y=dm+b
z=dm+(b- -64)
dn=g
do=g&12
bf:dp=6
*_u16(a,uint32(z+dp))=uint16(bm)
aj=4
fa=int32(*_u16(a,uint32(y+dp)))
ak=65534
al=1
dq=int32(uint32((fa+bm)&ak)>>(uint(al)%32))
*_u16(a,uint32(z+aj))=uint16(dq)
dr=2
fb=int32(*_u16(a,uint32(y+aj)))
ds=int32(uint32((fb+dq)&ak)>>(uint(al)%32))
*_u16(a,uint32(z+dr))=uint16(ds)
fc=int32(*_u16(a,uint32(y+dr)))
dt=int32(uint32((fc+ds)&ak)>>(uint(al)%32))
*_u16(a,uint32(z))=uint16(dt)
fd=int32(*_u16(a,uint32(y)))
du=int32(uint32((fd+dt)&ak)>>(uint(al)%32))
dv=8
dw=dn-aj
dx=do-aj
if dx!=0{bm=du
y=y-dv
z=z-dv
dn=dw
do=dx
goto bf
}
if dl==0{goto g
}
dy=du
dz=dw
goto al
an:dI=dH
n=d
bg:ff=int32(*_u8(a,uint32(n+14)))
am=2
fg=int32(*_u8(a,uint32(n+15)))
*_i32(a,uint32(A+ff<<(uint(am)%32)))=fg
fh=int32(*_u8(a,uint32(n+22)))
fi=int32(*_u8(a,uint32(n+23)))
*_i32(a,uint32(A+fh<<(uint(am)%32)))=fi
fj=int32(*_u8(a,uint32(n+30)))
fk=int32(*_u8(a,uint32(n+31)))
*_i32(a,uint32(A+fj<<(uint(am)%32)))=fk
fl=int32(*_u8(a,uint32(n+38)))
fm=int32(*_u8(a,uint32(n+39)))
*_i32(a,uint32(A+fl<<(uint(am)%32)))=fm
bq=dI+4
if ax&508!=bq{dI=bq
n=n+32
goto bg
}
if dG==0{goto aq
}
dJ=bq
goto ao
as: *_i32(a,uint32(ao))=int32(int64(dR<<(uint(32-br)%32))|int64(dO))
goto at
}
func Fn22754(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bX,bY,an,i,l,h,ar,bZ,as,b0,ao,at,n,c,b,b1 int32
var d,e,b2,f,b3,g,b4,au,o,b5,b6,b7,b8,av,p,b9 int32
var ca,cb,cc,aw,ap,ax,cd,aq,ay,ce,az,q,cf,cg,ch,ci int32
var aA,r,cj,ck,cl,cm,aB,s,cn,co,cp,cq,aC,aD,cr,aE int32
var cs,aF,t,ct,cu,cv,cw,aG,u,cx,cy,cz,cA,aH,v,cB int32
var cC,cD,cE,aI,aJ,cF,aK,cG,aL,w,cH,cI,cJ,cK,aM,x int32
var cL,cM,cN,cO,aN,y,cP,cQ,cR,cS,aO,aP,cT,aQ,cU,aR int32
var z,cV,cW,cX,cY,aS,A,cZ,c0,c1,c2,aT,B,c3,c4,c5 int32
var c6,aU,aV,c7,aW,c8,aX,C,c9,da,db,dc,aY,D,dd,de int32
var df,dg,aZ,E,dh,di,dj,dk,a0,a1,dl,a2,dm,a3,F,dn int32
var do,dp,dq,a4,G,dr,ds,dt,du,a5,H,dv,dw,dx,dy,a6 int32
var a7,dz,a8,dA,a9,I,dB,dC,dD,dE,ba,J,dF,dG,dH,dI int32
var bb,K,dJ,dK,dL,dM,bc,bd,dN,be,dO,bf,L,dP,dQ,dR int32
var dS,bg,N,dT,dU,dV,dW,bh,O,dX,dY,dZ,d0,bi,bj,d1 int32
var bk,d2,bl,P,d3,d4,d5,d6,bm,Q,d7,d8,d9,ea,bn,R int32
var eb,ec,ed,ee,bo,bp,ef,bq,eg,br,S,eh,ei,ej,ek,bs int32
var T,el,em,en,eo,bt,U,ep,eq,er,es,bu,bv,et,bw,eu int32
var bx,V,ev,ew,ex,ey,by,W,ez,eA,eB,eC,bz,X,eD,eE int32
var eF,eG,bA,bB,eH,bC,eI,bD,Y,eJ,eK,eL,eM,bE,Z,eN int32
var eO,eP,eQ,bF,aa,eR,eS,eT,eU,bG,bH,eV,bI,eW,bJ,ab int32
var eX,eY,eZ,e0,bK,ac,e1,e2,e3,e4,bL,ad,e5,e6,e7,e8 int32
var bM,bN,e9,bO,fa,bP,ae,fb,fc,fd,fe,bQ,af,ff,fg,fh int32
var fi,bR,ag,fj,fk,fl,fm,bS,j,fn,fo,ah,fp,k,fq,fr int32
var fs,bT,ai,ft,fu,fv,fw,bU,aj,fx,fy,fz,fA,bV,ak,fB int32
var fC,fD,fE,bW,al,fF,fG,fH,am,fI,fJ,fK int32
bX= *_i32(a,uint32(l2)+120)
bY= *_i32(a,uint32(l2)+124)
an= *_i32(a,uint32(l0)+8)
i=16
l= -16711936
h=8
ar=int32(uint32((an^base.I32_rotr(an,i))&l)>>(uint(h)%32))^base.I32_rotr(an,h)
bZ= *_i32(a,uint32(l2))
as=ar^bZ
b0= *_i32(a,uint32(l2)+4)
ao= *_i32(a,uint32(l0)+12)
at=int32(uint32((ao^base.I32_rotr(ao,i))&l)>>(uint(h)%32))^base.I32_rotr(ao,h)
n=as^b0^at
c=6
b=1020
b1= *_i32(a,uint32(int32(uint32(n)>>(uint(c)%32))&b)+uint32(_consts[60]))
d=255
e=2
b2= *_i32(a,uint32(n&d<<(uint(e)%32))+uint32(_consts[61]))
f=14
b3= *_i32(a,uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[62]))
g=22
b4= *_i32(a,uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[63]))
au=b1^b2^b3^b4
o=au+as
b5= *_i32(a,uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[60]))
b6= *_i32(a,uint32(o&d<<(uint(e)%32))+uint32(_consts[61]))
b7= *_i32(a,uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[62]))
b8= *_i32(a,uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[63]))
av=b5^b6^b7^b8
p=av+au
b9= *_i32(a,uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[60]))
ca= *_i32(a,uint32(p&d<<(uint(e)%32))+uint32(_consts[61]))
cb= *_i32(a,uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[62]))
cc= *_i32(a,uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[63]))
aw=b9^ca^cb^cc
ap= *_i32(a,uint32(l0)+4)
ax=aw^(int32(uint32((ap^base.I32_rotr(ap,i))&l)>>(uint(h)%32))^base.I32_rotr(ap,h))
cd= *_i32(a,uint32(l2)+12)
aq= *_i32(a,uint32(l0))
ay=aw+av^(int32(uint32((aq^base.I32_rotr(aq,i))&l)>>(uint(h)%32))^base.I32_rotr(aq,h))
ce= *_i32(a,uint32(l2)+8)
az=ay^ce
q=ax^cd^az
cf= *_i32(a,uint32(int32(uint32(q)>>(uint(c)%32))&b)+uint32(_consts[60]))
cg= *_i32(a,uint32(q&d<<(uint(e)%32))+uint32(_consts[61]))
ch= *_i32(a,uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[62]))
ci= *_i32(a,uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[63]))
aA=cf^cg^ch^ci
r=aA+az
cj= *_i32(a,uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[60]))
ck= *_i32(a,uint32(r&d<<(uint(e)%32))+uint32(_consts[61]))
cl= *_i32(a,uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[62]))
cm= *_i32(a,uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[63]))
aB=cj^ck^cl^cm
s=aB+aA
cn= *_i32(a,uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[60]))
co= *_i32(a,uint32(s&d<<(uint(e)%32))+uint32(_consts[61]))
cp= *_i32(a,uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[62]))
cq= *_i32(a,uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[63]))
aC=cn^co^cp^cq
aD=aC^at
cr= *_i32(a,uint32(l2)+20)
aE=aC+aB^ar
cs= *_i32(a,uint32(l2)+16)
aF=aE^cs
t=aD^cr^aF
ct= *_i32(a,uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[60]))
cu= *_i32(a,uint32(t&d<<(uint(e)%32))+uint32(_consts[61]))
cv= *_i32(a,uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[62]))
cw= *_i32(a,uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[63]))
aG=ct^cu^cv^cw
u=aG+aF
cx= *_i32(a,uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[60]))
cy= *_i32(a,uint32(u&d<<(uint(e)%32))+uint32(_consts[61]))
cz= *_i32(a,uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[62]))
cA= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[63]))
aH=cx^cy^cz^cA
v=aH+aG
cB= *_i32(a,uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[60]))
cC= *_i32(a,uint32(v&d<<(uint(e)%32))+uint32(_consts[61]))
cD= *_i32(a,uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[62]))
cE= *_i32(a,uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[63]))
aI=cB^cC^cD^cE
aJ=aI^ax
cF= *_i32(a,uint32(l2)+28)
aK=aI+aH^ay
cG= *_i32(a,uint32(l2)+24)
aL=aK^cG
w=aJ^cF^aL
cH= *_i32(a,uint32(int32(uint32(w)>>(uint(c)%32))&b)+uint32(_consts[60]))
cI= *_i32(a,uint32(w&d<<(uint(e)%32))+uint32(_consts[61]))
cJ= *_i32(a,uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[62]))
cK= *_i32(a,uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[63]))
aM=cH^cI^cJ^cK
x=aM+aL
cL= *_i32(a,uint32(int32(uint32(x)>>(uint(c)%32))&b)+uint32(_consts[60]))
cM= *_i32(a,uint32(x&d<<(uint(e)%32))+uint32(_consts[61]))
cN= *_i32(a,uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[62]))
cO= *_i32(a,uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[63]))
aN=cL^cM^cN^cO
y=aN+aM
cP= *_i32(a,uint32(int32(uint32(y)>>(uint(c)%32))&b)+uint32(_consts[60]))
cQ= *_i32(a,uint32(y&d<<(uint(e)%32))+uint32(_consts[61]))
cR= *_i32(a,uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[62]))
cS= *_i32(a,uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[63]))
aO=cP^cQ^cR^cS
aP=aO^aD
cT= *_i32(a,uint32(l2)+36)
aQ=aO+aN^aE
cU= *_i32(a,uint32(l2)+32)
aR=aQ^cU
z=aP^cT^aR
cV= *_i32(a,uint32(int32(uint32(z)>>(uint(c)%32))&b)+uint32(_consts[60]))
cW= *_i32(a,uint32(z&d<<(uint(e)%32))+uint32(_consts[61]))
cX= *_i32(a,uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[62]))
cY= *_i32(a,uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[63]))
aS=cV^cW^cX^cY
A=aS+aR
cZ= *_i32(a,uint32(int32(uint32(A)>>(uint(c)%32))&b)+uint32(_consts[60]))
c0= *_i32(a,uint32(A&d<<(uint(e)%32))+uint32(_consts[61]))
c1= *_i32(a,uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[62]))
c2= *_i32(a,uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[63]))
aT=cZ^c0^c1^c2
B=aT+aS
c3= *_i32(a,uint32(int32(uint32(B)>>(uint(c)%32))&b)+uint32(_consts[60]))
c4= *_i32(a,uint32(B&d<<(uint(e)%32))+uint32(_consts[61]))
c5= *_i32(a,uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[62]))
c6= *_i32(a,uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[63]))
aU=c3^c4^c5^c6
aV=aU^aJ
c7= *_i32(a,uint32(l2)+44)
aW=aU+aT^aK
c8= *_i32(a,uint32(l2)+40)
aX=aW^c8
C=aV^c7^aX
c9= *_i32(a,uint32(int32(uint32(C)>>(uint(c)%32))&b)+uint32(_consts[60]))
da= *_i32(a,uint32(C&d<<(uint(e)%32))+uint32(_consts[61]))
db= *_i32(a,uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[62]))
dc= *_i32(a,uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[63]))
aY=c9^da^db^dc
D=aY+aX
dd= *_i32(a,uint32(int32(uint32(D)>>(uint(c)%32))&b)+uint32(_consts[60]))
de= *_i32(a,uint32(D&d<<(uint(e)%32))+uint32(_consts[61]))
df= *_i32(a,uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[62]))
dg= *_i32(a,uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[63]))
aZ=dd^de^df^dg
E=aZ+aY
dh= *_i32(a,uint32(int32(uint32(E)>>(uint(c)%32))&b)+uint32(_consts[60]))
di= *_i32(a,uint32(E&d<<(uint(e)%32))+uint32(_consts[61]))
dj= *_i32(a,uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[62]))
dk= *_i32(a,uint32(int32(uint32(E)>>(uint(g)%32))&b)+uint32(_consts[63]))
a0=dh^di^dj^dk
a1=a0^aP
dl= *_i32(a,uint32(l2)+52)
a2=a0+aZ^aQ
dm= *_i32(a,uint32(l2)+48)
a3=a2^dm
F=a1^dl^a3
dn= *_i32(a,uint32(int32(uint32(F)>>(uint(c)%32))&b)+uint32(_consts[60]))
do= *_i32(a,uint32(F&d<<(uint(e)%32))+uint32(_consts[61]))
dp= *_i32(a,uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[62]))
dq= *_i32(a,uint32(int32(uint32(F)>>(uint(g)%32))&b)+uint32(_consts[63]))
a4=dn^do^dp^dq
G=a4+a3
dr= *_i32(a,uint32(int32(uint32(G)>>(uint(c)%32))&b)+uint32(_consts[60]))
ds= *_i32(a,uint32(G&d<<(uint(e)%32))+uint32(_consts[61]))
dt= *_i32(a,uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[62]))
du= *_i32(a,uint32(int32(uint32(G)>>(uint(g)%32))&b)+uint32(_consts[63]))
a5=dr^ds^dt^du
H=a5+a4
dv= *_i32(a,uint32(int32(uint32(H)>>(uint(c)%32))&b)+uint32(_consts[60]))
dw= *_i32(a,uint32(H&d<<(uint(e)%32))+uint32(_consts[61]))
dx= *_i32(a,uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[62]))
dy= *_i32(a,uint32(int32(uint32(H)>>(uint(g)%32))&b)+uint32(_consts[63]))
a6=dv^dw^dx^dy
a7=a6^aV
dz= *_i32(a,uint32(l2)+60)
a8=a6+a5^aW
dA= *_i32(a,uint32(l2)+56)
a9=a8^dA
I=a7^dz^a9
dB= *_i32(a,uint32(int32(uint32(I)>>(uint(c)%32))&b)+uint32(_consts[60]))
dC= *_i32(a,uint32(I&d<<(uint(e)%32))+uint32(_consts[61]))
dD= *_i32(a,uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[62]))
dE= *_i32(a,uint32(int32(uint32(I)>>(uint(g)%32))&b)+uint32(_consts[63]))
ba=dB^dC^dD^dE
J=ba+a9
dF= *_i32(a,uint32(int32(uint32(J)>>(uint(c)%32))&b)+uint32(_consts[60]))
dG= *_i32(a,uint32(J&d<<(uint(e)%32))+uint32(_consts[61]))
dH= *_i32(a,uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[62]))
dI= *_i32(a,uint32(int32(uint32(J)>>(uint(g)%32))&b)+uint32(_consts[63]))
bb=dF^dG^dH^dI
K=bb+ba
dJ= *_i32(a,uint32(int32(uint32(K)>>(uint(c)%32))&b)+uint32(_consts[60]))
dK= *_i32(a,uint32(K&d<<(uint(e)%32))+uint32(_consts[61]))
dL= *_i32(a,uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[62]))
dM= *_i32(a,uint32(int32(uint32(K)>>(uint(g)%32))&b)+uint32(_consts[63]))
bc=dJ^dK^dL^dM
bd=bc^a1
dN= *_i32(a,uint32(l2)+68)
be=bc+bb^a2
dO= *_i32(a,uint32(l2)+64)
bf=be^dO
L=bd^dN^bf
dP= *_i32(a,uint32(int32(uint32(L)>>(uint(c)%32))&b)+uint32(_consts[60]))
dQ= *_i32(a,uint32(L&d<<(uint(e)%32))+uint32(_consts[61]))
dR= *_i32(a,uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[62]))
dS= *_i32(a,uint32(int32(uint32(L)>>(uint(g)%32))&b)+uint32(_consts[63]))
bg=dP^dQ^dR^dS
N=bg+bf
dT= *_i32(a,uint32(int32(uint32(N)>>(uint(c)%32))&b)+uint32(_consts[60]))
dU= *_i32(a,uint32(N&d<<(uint(e)%32))+uint32(_consts[61]))
dV= *_i32(a,uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[62]))
dW= *_i32(a,uint32(int32(uint32(N)>>(uint(g)%32))&b)+uint32(_consts[63]))
bh=dT^dU^dV^dW
O=bh+bg
dX= *_i32(a,uint32(int32(uint32(O)>>(uint(c)%32))&b)+uint32(_consts[60]))
dY= *_i32(a,uint32(O&d<<(uint(e)%32))+uint32(_consts[61]))
dZ= *_i32(a,uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[62]))
d0= *_i32(a,uint32(int32(uint32(O)>>(uint(g)%32))&b)+uint32(_consts[63]))
bi=dX^dY^dZ^d0
bj=bi^a7
d1= *_i32(a,uint32(l2)+76)
bk=bi+bh^a8
d2= *_i32(a,uint32(l2)+72)
bl=bk^d2
P=bj^d1^bl
d3= *_i32(a,uint32(int32(uint32(P)>>(uint(c)%32))&b)+uint32(_consts[60]))
d4= *_i32(a,uint32(P&d<<(uint(e)%32))+uint32(_consts[61]))
d5= *_i32(a,uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[62]))
d6= *_i32(a,uint32(int32(uint32(P)>>(uint(g)%32))&b)+uint32(_consts[63]))
bm=d3^d4^d5^d6
Q=bm+bl
d7= *_i32(a,uint32(int32(uint32(Q)>>(uint(c)%32))&b)+uint32(_consts[60]))
d8= *_i32(a,uint32(Q&d<<(uint(e)%32))+uint32(_consts[61]))
d9= *_i32(a,uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[62]))
ea= *_i32(a,uint32(int32(uint32(Q)>>(uint(g)%32))&b)+uint32(_consts[63]))
bn=d7^d8^d9^ea
R=bn+bm
eb= *_i32(a,uint32(int32(uint32(R)>>(uint(c)%32))&b)+uint32(_consts[60]))
ec= *_i32(a,uint32(R&d<<(uint(e)%32))+uint32(_consts[61]))
ed= *_i32(a,uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[62]))
ee= *_i32(a,uint32(int32(uint32(R)>>(uint(g)%32))&b)+uint32(_consts[63]))
bo=eb^ec^ed^ee
bp=bo^bd
ef= *_i32(a,uint32(l2)+84)
bq=bo+bn^be
eg= *_i32(a,uint32(l2)+80)
br=bq^eg
S=bp^ef^br
eh= *_i32(a,uint32(int32(uint32(S)>>(uint(c)%32))&b)+uint32(_consts[60]))
ei= *_i32(a,uint32(S&d<<(uint(e)%32))+uint32(_consts[61]))
ej= *_i32(a,uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[62]))
ek= *_i32(a,uint32(int32(uint32(S)>>(uint(g)%32))&b)+uint32(_consts[63]))
bs=eh^ei^ej^ek
T=bs+br
el= *_i32(a,uint32(int32(uint32(T)>>(uint(c)%32))&b)+uint32(_consts[60]))
em= *_i32(a,uint32(T&d<<(uint(e)%32))+uint32(_consts[61]))
en= *_i32(a,uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[62]))
eo= *_i32(a,uint32(int32(uint32(T)>>(uint(g)%32))&b)+uint32(_consts[63]))
bt=el^em^en^eo
U=bt+bs
ep= *_i32(a,uint32(int32(uint32(U)>>(uint(c)%32))&b)+uint32(_consts[60]))
eq= *_i32(a,uint32(U&d<<(uint(e)%32))+uint32(_consts[61]))
er= *_i32(a,uint32(int32(uint32(U)>>(uint(f)%32))&b)+uint32(_consts[62]))
es= *_i32(a,uint32(int32(uint32(U)>>(uint(g)%32))&b)+uint32(_consts[63]))
bu=ep^eq^er^es
bv=bu^bj
et= *_i32(a,uint32(l2)+92)
bw=bu+bt^bk
eu= *_i32(a,uint32(l2)+88)
bx=bw^eu
V=bv^et^bx
ev= *_i32(a,uint32(int32(uint32(V)>>(uint(c)%32))&b)+uint32(_consts[60]))
ew= *_i32(a,uint32(V&d<<(uint(e)%32))+uint32(_consts[61]))
ex= *_i32(a,uint32(int32(uint32(V)>>(uint(f)%32))&b)+uint32(_consts[62]))
ey= *_i32(a,uint32(int32(uint32(V)>>(uint(g)%32))&b)+uint32(_consts[63]))
by=ev^ew^ex^ey
W=by+bx
ez= *_i32(a,uint32(int32(uint32(W)>>(uint(c)%32))&b)+uint32(_consts[60]))
eA= *_i32(a,uint32(W&d<<(uint(e)%32))+uint32(_consts[61]))
eB= *_i32(a,uint32(int32(uint32(W)>>(uint(f)%32))&b)+uint32(_consts[62]))
eC= *_i32(a,uint32(int32(uint32(W)>>(uint(g)%32))&b)+uint32(_consts[63]))
bz=ez^eA^eB^eC
X=bz+by
eD= *_i32(a,uint32(int32(uint32(X)>>(uint(c)%32))&b)+uint32(_consts[60]))
eE= *_i32(a,uint32(X&d<<(uint(e)%32))+uint32(_consts[61]))
eF= *_i32(a,uint32(int32(uint32(X)>>(uint(f)%32))&b)+uint32(_consts[62]))
eG= *_i32(a,uint32(int32(uint32(X)>>(uint(g)%32))&b)+uint32(_consts[63]))
bA=eD^eE^eF^eG
bB=bA^bp
eH= *_i32(a,uint32(l2)+100)
bC=bA+bz^bq
eI= *_i32(a,uint32(l2)+96)
bD=bC^eI
Y=bB^eH^bD
eJ= *_i32(a,uint32(int32(uint32(Y)>>(uint(c)%32))&b)+uint32(_consts[60]))
eK= *_i32(a,uint32(Y&d<<(uint(e)%32))+uint32(_consts[61]))
eL= *_i32(a,uint32(int32(uint32(Y)>>(uint(f)%32))&b)+uint32(_consts[62]))
eM= *_i32(a,uint32(int32(uint32(Y)>>(uint(g)%32))&b)+uint32(_consts[63]))
bE=eJ^eK^eL^eM
Z=bE+bD
eN= *_i32(a,uint32(int32(uint32(Z)>>(uint(c)%32))&b)+uint32(_consts[60]))
eO= *_i32(a,uint32(Z&d<<(uint(e)%32))+uint32(_consts[61]))
eP= *_i32(a,uint32(int32(uint32(Z)>>(uint(f)%32))&b)+uint32(_consts[62]))
eQ= *_i32(a,uint32(int32(uint32(Z)>>(uint(g)%32))&b)+uint32(_consts[63]))
bF=eN^eO^eP^eQ
aa=bF+bE
eR= *_i32(a,uint32(int32(uint32(aa)>>(uint(c)%32))&b)+uint32(_consts[60]))
eS= *_i32(a,uint32(aa&d<<(uint(e)%32))+uint32(_consts[61]))
eT= *_i32(a,uint32(int32(uint32(aa)>>(uint(f)%32))&b)+uint32(_consts[62]))
eU= *_i32(a,uint32(int32(uint32(aa)>>(uint(g)%32))&b)+uint32(_consts[63]))
bG=eR^eS^eT^eU
bH=bG^bv
eV= *_i32(a,uint32(l2)+108)
bI=bG+bF^bw
eW= *_i32(a,uint32(l2)+104)
bJ=bI^eW
ab=bH^eV^bJ
eX= *_i32(a,uint32(int32(uint32(ab)>>(uint(c)%32))&b)+uint32(_consts[60]))
eY= *_i32(a,uint32(ab&d<<(uint(e)%32))+uint32(_consts[61]))
eZ= *_i32(a,uint32(int32(uint32(ab)>>(uint(f)%32))&b)+uint32(_consts[62]))
e0= *_i32(a,uint32(int32(uint32(ab)>>(uint(g)%32))&b)+uint32(_consts[63]))
bK=eX^eY^eZ^e0
ac=bK+bJ
e1= *_i32(a,uint32(int32(uint32(ac)>>(uint(c)%32))&b)+uint32(_consts[60]))
e2= *_i32(a,uint32(ac&d<<(uint(e)%32))+uint32(_consts[61]))
e3= *_i32(a,uint32(int32(uint32(ac)>>(uint(f)%32))&b)+uint32(_consts[62]))
e4= *_i32(a,uint32(int32(uint32(ac)>>(uint(g)%32))&b)+uint32(_consts[63]))
bL=e1^e2^e3^e4
ad=bL+bK
e5= *_i32(a,uint32(int32(uint32(ad)>>(uint(c)%32))&b)+uint32(_consts[60]))
e6= *_i32(a,uint32(ad&d<<(uint(e)%32))+uint32(_consts[61]))
e7= *_i32(a,uint32(int32(uint32(ad)>>(uint(f)%32))&b)+uint32(_consts[62]))
e8= *_i32(a,uint32(int32(uint32(ad)>>(uint(g)%32))&b)+uint32(_consts[63]))
bM=e5^e6^e7^e8
bN=bM^bB
e9= *_i32(a,uint32(l2)+116)
bO=bM+bL^bC
fa= *_i32(a,uint32(l2)+112)
bP=bO^fa
ae=bN^e9^bP
fb= *_i32(a,uint32(int32(uint32(ae)>>(uint(c)%32))&b)+uint32(_consts[60]))
fc= *_i32(a,uint32(ae&d<<(uint(e)%32))+uint32(_consts[61]))
fd= *_i32(a,uint32(int32(uint32(ae)>>(uint(f)%32))&b)+uint32(_consts[62]))
fe= *_i32(a,uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[63]))
bQ=fb^fc^fd^fe
af=bQ+bP
ff= *_i32(a,uint32(int32(uint32(af)>>(uint(c)%32))&b)+uint32(_consts[60]))
fg= *_i32(a,uint32(af&d<<(uint(e)%32))+uint32(_consts[61]))
fh= *_i32(a,uint32(int32(uint32(af)>>(uint(f)%32))&b)+uint32(_consts[62]))
fi= *_i32(a,uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[63]))
bR=ff^fg^fh^fi
ag=bR+bQ
fj= *_i32(a,uint32(int32(uint32(ag)>>(uint(c)%32))&b)+uint32(_consts[60]))
fk= *_i32(a,uint32(ag&d<<(uint(e)%32))+uint32(_consts[61]))
fl= *_i32(a,uint32(int32(uint32(ag)>>(uint(f)%32))&b)+uint32(_consts[62]))
fm= *_i32(a,uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[63]))
bS=fj^fk^fl^fm
j=bS^bH
*_u8(a,uint32(l1)+15)=uint8(j)
fn=int32(uint32(j)>>(uint(h)%32))
*_u8(a,uint32(l1)+14)=uint8(fn)
fo=int32(uint32(j)>>(uint(i)%32))
*_u8(a,uint32(l1)+13)=uint8(fo)
ah=24
fp=int32(uint32(j)>>(uint(ah)%32))
*_u8(a,uint32(l1)+12)=uint8(fp)
k=bR+bS^bI
*_u8(a,uint32(l1)+11)=uint8(k)
fq=int32(uint32(k)>>(uint(h)%32))
*_u8(a,uint32(l1)+10)=uint8(fq)
fr=int32(uint32(k)>>(uint(i)%32))
*_u8(a,uint32(l1)+9)=uint8(fr)
fs=int32(uint32(k)>>(uint(ah)%32))
*_u8(a,uint32(l1)+8)=uint8(fs)
bT=k^bX
ai=bT^(j^bY)
ft= *_i32(a,uint32(int32(uint32(ai)>>(uint(c)%32))&b)+uint32(_consts[60]))
fu= *_i32(a,uint32(ai&d<<(uint(e)%32))+uint32(_consts[61]))
fv= *_i32(a,uint32(int32(uint32(ai)>>(uint(f)%32))&b)+uint32(_consts[62]))
fw= *_i32(a,uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[63]))
bU=ft^fu^fv^fw
aj=bU+bT
fx= *_i32(a,uint32(int32(uint32(aj)>>(uint(c)%32))&b)+uint32(_consts[60]))
fy= *_i32(a,uint32(aj&d<<(uint(e)%32))+uint32(_consts[61]))
fz= *_i32(a,uint32(int32(uint32(aj)>>(uint(f)%32))&b)+uint32(_consts[62]))
fA= *_i32(a,uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[63]))
bV=fx^fy^fz^fA
ak=bV+bU
fB= *_i32(a,uint32(int32(uint32(ak)>>(uint(c)%32))&b)+uint32(_consts[60]))
fC= *_i32(a,uint32(ak&d<<(uint(e)%32))+uint32(_consts[61]))
fD= *_i32(a,uint32(int32(uint32(ak)>>(uint(f)%32))&b)+uint32(_consts[62]))
fE= *_i32(a,uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[63]))
bW=fB^fC^fD^fE
al=bW^bN
*_u8(a,uint32(l1)+7)=uint8(al)
fF=int32(uint32(al)>>(uint(h)%32))
*_u8(a,uint32(l1)+6)=uint8(fF)
fG=int32(uint32(al)>>(uint(i)%32))
*_u8(a,uint32(l1)+5)=uint8(fG)
fH=int32(uint32(al)>>(uint(ah)%32))
*_u8(a,uint32(l1)+4)=uint8(fH)
am=bV+bW^bO
*_u8(a,uint32(l1)+3)=uint8(am)
fI=int32(uint32(am)>>(uint(h)%32))
*_u8(a,uint32(l1)+2)=uint8(fI)
fJ=int32(uint32(am)>>(uint(i)%32))
*_u8(a,uint32(l1)+1)=uint8(fJ)
fK=int32(uint32(am)>>(uint(ah)%32))
*_u8(a,uint32(l1))=uint8(fK)
return
}
func Fn22755(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bX,bY,an,i,l,h,ar,bZ,as,b0,ao,at,n,c,b,b1 int32
var d,e,b2,f,b3,g,b4,au,o,b5,b6,b7,b8,av,p,b9 int32
var ca,cb,cc,aw,ap,ax,cd,aq,ay,ce,az,q,cf,cg,ch,ci int32
var aA,r,cj,ck,cl,cm,aB,s,cn,co,cp,cq,aC,aD,cr,aE int32
var cs,aF,t,ct,cu,cv,cw,aG,u,cx,cy,cz,cA,aH,v,cB int32
var cC,cD,cE,aI,aJ,cF,aK,cG,aL,w,cH,cI,cJ,cK,aM,x int32
var cL,cM,cN,cO,aN,y,cP,cQ,cR,cS,aO,aP,cT,aQ,cU,aR int32
var z,cV,cW,cX,cY,aS,A,cZ,c0,c1,c2,aT,B,c3,c4,c5 int32
var c6,aU,aV,c7,aW,c8,aX,C,c9,da,db,dc,aY,D,dd,de int32
var df,dg,aZ,E,dh,di,dj,dk,a0,a1,dl,a2,dm,a3,F,dn int32
var do,dp,dq,a4,G,dr,ds,dt,du,a5,H,dv,dw,dx,dy,a6 int32
var a7,dz,a8,dA,a9,I,dB,dC,dD,dE,ba,J,dF,dG,dH,dI int32
var bb,K,dJ,dK,dL,dM,bc,bd,dN,be,dO,bf,L,dP,dQ,dR int32
var dS,bg,N,dT,dU,dV,dW,bh,O,dX,dY,dZ,d0,bi,bj,d1 int32
var bk,d2,bl,P,d3,d4,d5,d6,bm,Q,d7,d8,d9,ea,bn,R int32
var eb,ec,ed,ee,bo,bp,ef,bq,eg,br,S,eh,ei,ej,ek,bs int32
var T,el,em,en,eo,bt,U,ep,eq,er,es,bu,bv,et,bw,eu int32
var bx,V,ev,ew,ex,ey,by,W,ez,eA,eB,eC,bz,X,eD,eE int32
var eF,eG,bA,bB,eH,bC,eI,bD,Y,eJ,eK,eL,eM,bE,Z,eN int32
var eO,eP,eQ,bF,aa,eR,eS,eT,eU,bG,bH,eV,bI,eW,bJ,ab int32
var eX,eY,eZ,e0,bK,ac,e1,e2,e3,e4,bL,ad,e5,e6,e7,e8 int32
var bM,bN,e9,bO,fa,bP,ae,fb,fc,fd,fe,bQ,af,ff,fg,fh int32
var fi,bR,ag,fj,fk,fl,fm,bS,j,fn,fo,ah,fp,k,fq,fr int32
var fs,bT,ai,ft,fu,fv,fw,bU,aj,fx,fy,fz,fA,bV,ak,fB int32
var fC,fD,fE,bW,al,fF,fG,fH,am,fI,fJ,fK int32
bX= *_i32(a,uint32(l2))
bY= *_i32(a,uint32(l2)+4)
an= *_i32(a,uint32(l0)+8)
i=16
l= -16711936
h=8
ar=int32(uint32((an^base.I32_rotr(an,i))&l)>>(uint(h)%32))^base.I32_rotr(an,h)
bZ= *_i32(a,uint32(l2)+120)
as=ar^bZ
b0= *_i32(a,uint32(l2)+124)
ao= *_i32(a,uint32(l0)+12)
at=int32(uint32((ao^base.I32_rotr(ao,i))&l)>>(uint(h)%32))^base.I32_rotr(ao,h)
n=as^b0^at
c=6
b=1020
b1= *_i32(a,uint32(int32(uint32(n)>>(uint(c)%32))&b)+uint32(_consts[60]))
d=255
e=2
b2= *_i32(a,uint32(n&d<<(uint(e)%32))+uint32(_consts[61]))
f=14
b3= *_i32(a,uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[62]))
g=22
b4= *_i32(a,uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[63]))
au=b1^b2^b3^b4
o=au+as
b5= *_i32(a,uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[60]))
b6= *_i32(a,uint32(o&d<<(uint(e)%32))+uint32(_consts[61]))
b7= *_i32(a,uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[62]))
b8= *_i32(a,uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[63]))
av=b5^b6^b7^b8
p=av+au
b9= *_i32(a,uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[60]))
ca= *_i32(a,uint32(p&d<<(uint(e)%32))+uint32(_consts[61]))
cb= *_i32(a,uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[62]))
cc= *_i32(a,uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[63]))
aw=b9^ca^cb^cc
ap= *_i32(a,uint32(l0)+4)
ax=aw^(int32(uint32((ap^base.I32_rotr(ap,i))&l)>>(uint(h)%32))^base.I32_rotr(ap,h))
cd= *_i32(a,uint32(l2)+116)
aq= *_i32(a,uint32(l0))
ay=aw+av^(int32(uint32((aq^base.I32_rotr(aq,i))&l)>>(uint(h)%32))^base.I32_rotr(aq,h))
ce= *_i32(a,uint32(l2)+112)
az=ay^ce
q=ax^cd^az
cf= *_i32(a,uint32(int32(uint32(q)>>(uint(c)%32))&b)+uint32(_consts[60]))
cg= *_i32(a,uint32(q&d<<(uint(e)%32))+uint32(_consts[61]))
ch= *_i32(a,uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[62]))
ci= *_i32(a,uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[63]))
aA=cf^cg^ch^ci
r=aA+az
cj= *_i32(a,uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[60]))
ck= *_i32(a,uint32(r&d<<(uint(e)%32))+uint32(_consts[61]))
cl= *_i32(a,uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[62]))
cm= *_i32(a,uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[63]))
aB=cj^ck^cl^cm
s=aB+aA
cn= *_i32(a,uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[60]))
co= *_i32(a,uint32(s&d<<(uint(e)%32))+uint32(_consts[61]))
cp= *_i32(a,uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[62]))
cq= *_i32(a,uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[63]))
aC=cn^co^cp^cq
aD=aC^at
cr= *_i32(a,uint32(l2)+108)
aE=aC+aB^ar
cs= *_i32(a,uint32(l2)+104)
aF=aE^cs
t=aD^cr^aF
ct= *_i32(a,uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[60]))
cu= *_i32(a,uint32(t&d<<(uint(e)%32))+uint32(_consts[61]))
cv= *_i32(a,uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[62]))
cw= *_i32(a,uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[63]))
aG=ct^cu^cv^cw
u=aG+aF
cx= *_i32(a,uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[60]))
cy= *_i32(a,uint32(u&d<<(uint(e)%32))+uint32(_consts[61]))
cz= *_i32(a,uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[62]))
cA= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[63]))
aH=cx^cy^cz^cA
v=aH+aG
cB= *_i32(a,uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[60]))
cC= *_i32(a,uint32(v&d<<(uint(e)%32))+uint32(_consts[61]))
cD= *_i32(a,uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[62]))
cE= *_i32(a,uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[63]))
aI=cB^cC^cD^cE
aJ=aI^ax
cF= *_i32(a,uint32(l2)+100)
aK=aI+aH^ay
cG= *_i32(a,uint32(l2)+96)
aL=aK^cG
w=aJ^cF^aL
cH= *_i32(a,uint32(int32(uint32(w)>>(uint(c)%32))&b)+uint32(_consts[60]))
cI= *_i32(a,uint32(w&d<<(uint(e)%32))+uint32(_consts[61]))
cJ= *_i32(a,uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[62]))
cK= *_i32(a,uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[63]))
aM=cH^cI^cJ^cK
x=aM+aL
cL= *_i32(a,uint32(int32(uint32(x)>>(uint(c)%32))&b)+uint32(_consts[60]))
cM= *_i32(a,uint32(x&d<<(uint(e)%32))+uint32(_consts[61]))
cN= *_i32(a,uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[62]))
cO= *_i32(a,uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[63]))
aN=cL^cM^cN^cO
y=aN+aM
cP= *_i32(a,uint32(int32(uint32(y)>>(uint(c)%32))&b)+uint32(_consts[60]))
cQ= *_i32(a,uint32(y&d<<(uint(e)%32))+uint32(_consts[61]))
cR= *_i32(a,uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[62]))
cS= *_i32(a,uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[63]))
aO=cP^cQ^cR^cS
aP=aO^aD
cT= *_i32(a,uint32(l2)+92)
aQ=aO+aN^aE
cU= *_i32(a,uint32(l2)+88)
aR=aQ^cU
z=aP^cT^aR
cV= *_i32(a,uint32(int32(uint32(z)>>(uint(c)%32))&b)+uint32(_consts[60]))
cW= *_i32(a,uint32(z&d<<(uint(e)%32))+uint32(_consts[61]))
cX= *_i32(a,uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[62]))
cY= *_i32(a,uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[63]))
aS=cV^cW^cX^cY
A=aS+aR
cZ= *_i32(a,uint32(int32(uint32(A)>>(uint(c)%32))&b)+uint32(_consts[60]))
c0= *_i32(a,uint32(A&d<<(uint(e)%32))+uint32(_consts[61]))
c1= *_i32(a,uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[62]))
c2= *_i32(a,uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[63]))
aT=cZ^c0^c1^c2
B=aT+aS
c3= *_i32(a,uint32(int32(uint32(B)>>(uint(c)%32))&b)+uint32(_consts[60]))
c4= *_i32(a,uint32(B&d<<(uint(e)%32))+uint32(_consts[61]))
c5= *_i32(a,uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[62]))
c6= *_i32(a,uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[63]))
aU=c3^c4^c5^c6
aV=aU^aJ
c7= *_i32(a,uint32(l2)+84)
aW=aU+aT^aK
c8= *_i32(a,uint32(l2)+80)
aX=aW^c8
C=aV^c7^aX
c9= *_i32(a,uint32(int32(uint32(C)>>(uint(c)%32))&b)+uint32(_consts[60]))
da= *_i32(a,uint32(C&d<<(uint(e)%32))+uint32(_consts[61]))
db= *_i32(a,uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[62]))
dc= *_i32(a,uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[63]))
aY=c9^da^db^dc
D=aY+aX
dd= *_i32(a,uint32(int32(uint32(D)>>(uint(c)%32))&b)+uint32(_consts[60]))
de= *_i32(a,uint32(D&d<<(uint(e)%32))+uint32(_consts[61]))
df= *_i32(a,uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[62]))
dg= *_i32(a,uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[63]))
aZ=dd^de^df^dg
E=aZ+aY
dh= *_i32(a,uint32(int32(uint32(E)>>(uint(c)%32))&b)+uint32(_consts[60]))
di= *_i32(a,uint32(E&d<<(uint(e)%32))+uint32(_consts[61]))
dj= *_i32(a,uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[62]))
dk= *_i32(a,uint32(int32(uint32(E)>>(uint(g)%32))&b)+uint32(_consts[63]))
a0=dh^di^dj^dk
a1=a0^aP
dl= *_i32(a,uint32(l2)+76)
a2=a0+aZ^aQ
dm= *_i32(a,uint32(l2)+72)
a3=a2^dm
F=a1^dl^a3
dn= *_i32(a,uint32(int32(uint32(F)>>(uint(c)%32))&b)+uint32(_consts[60]))
do= *_i32(a,uint32(F&d<<(uint(e)%32))+uint32(_consts[61]))
dp= *_i32(a,uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[62]))
dq= *_i32(a,uint32(int32(uint32(F)>>(uint(g)%32))&b)+uint32(_consts[63]))
a4=dn^do^dp^dq
G=a4+a3
dr= *_i32(a,uint32(int32(uint32(G)>>(uint(c)%32))&b)+uint32(_consts[60]))
ds= *_i32(a,uint32(G&d<<(uint(e)%32))+uint32(_consts[61]))
dt= *_i32(a,uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[62]))
du= *_i32(a,uint32(int32(uint32(G)>>(uint(g)%32))&b)+uint32(_consts[63]))
a5=dr^ds^dt^du
H=a5+a4
dv= *_i32(a,uint32(int32(uint32(H)>>(uint(c)%32))&b)+uint32(_consts[60]))
dw= *_i32(a,uint32(H&d<<(uint(e)%32))+uint32(_consts[61]))
dx= *_i32(a,uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[62]))
dy= *_i32(a,uint32(int32(uint32(H)>>(uint(g)%32))&b)+uint32(_consts[63]))
a6=dv^dw^dx^dy
a7=a6^aV
dz= *_i32(a,uint32(l2)+68)
a8=a6+a5^aW
dA= *_i32(a,uint32(l2)+64)
a9=a8^dA
I=a7^dz^a9
dB= *_i32(a,uint32(int32(uint32(I)>>(uint(c)%32))&b)+uint32(_consts[60]))
dC= *_i32(a,uint32(I&d<<(uint(e)%32))+uint32(_consts[61]))
dD= *_i32(a,uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[62]))
dE= *_i32(a,uint32(int32(uint32(I)>>(uint(g)%32))&b)+uint32(_consts[63]))
ba=dB^dC^dD^dE
J=ba+a9
dF= *_i32(a,uint32(int32(uint32(J)>>(uint(c)%32))&b)+uint32(_consts[60]))
dG= *_i32(a,uint32(J&d<<(uint(e)%32))+uint32(_consts[61]))
dH= *_i32(a,uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[62]))
dI= *_i32(a,uint32(int32(uint32(J)>>(uint(g)%32))&b)+uint32(_consts[63]))
bb=dF^dG^dH^dI
K=bb+ba
dJ= *_i32(a,uint32(int32(uint32(K)>>(uint(c)%32))&b)+uint32(_consts[60]))
dK= *_i32(a,uint32(K&d<<(uint(e)%32))+uint32(_consts[61]))
dL= *_i32(a,uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[62]))
dM= *_i32(a,uint32(int32(uint32(K)>>(uint(g)%32))&b)+uint32(_consts[63]))
bc=dJ^dK^dL^dM
bd=bc^a1
dN= *_i32(a,uint32(l2)+60)
be=bc+bb^a2
dO= *_i32(a,uint32(l2)+56)
bf=be^dO
L=bd^dN^bf
dP= *_i32(a,uint32(int32(uint32(L)>>(uint(c)%32))&b)+uint32(_consts[60]))
dQ= *_i32(a,uint32(L&d<<(uint(e)%32))+uint32(_consts[61]))
dR= *_i32(a,uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[62]))
dS= *_i32(a,uint32(int32(uint32(L)>>(uint(g)%32))&b)+uint32(_consts[63]))
bg=dP^dQ^dR^dS
N=bg+bf
dT= *_i32(a,uint32(int32(uint32(N)>>(uint(c)%32))&b)+uint32(_consts[60]))
dU= *_i32(a,uint32(N&d<<(uint(e)%32))+uint32(_consts[61]))
dV= *_i32(a,uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[62]))
dW= *_i32(a,uint32(int32(uint32(N)>>(uint(g)%32))&b)+uint32(_consts[63]))
bh=dT^dU^dV^dW
O=bh+bg
dX= *_i32(a,uint32(int32(uint32(O)>>(uint(c)%32))&b)+uint32(_consts[60]))
dY= *_i32(a,uint32(O&d<<(uint(e)%32))+uint32(_consts[61]))
dZ= *_i32(a,uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[62]))
d0= *_i32(a,uint32(int32(uint32(O)>>(uint(g)%32))&b)+uint32(_consts[63]))
bi=dX^dY^dZ^d0
bj=bi^a7
d1= *_i32(a,uint32(l2)+52)
bk=bi+bh^a8
d2= *_i32(a,uint32(l2)+48)
bl=bk^d2
P=bj^d1^bl
d3= *_i32(a,uint32(int32(uint32(P)>>(uint(c)%32))&b)+uint32(_consts[60]))
d4= *_i32(a,uint32(P&d<<(uint(e)%32))+uint32(_consts[61]))
d5= *_i32(a,uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[62]))
d6= *_i32(a,uint32(int32(uint32(P)>>(uint(g)%32))&b)+uint32(_consts[63]))
bm=d3^d4^d5^d6
Q=bm+bl
d7= *_i32(a,uint32(int32(uint32(Q)>>(uint(c)%32))&b)+uint32(_consts[60]))
d8= *_i32(a,uint32(Q&d<<(uint(e)%32))+uint32(_consts[61]))
d9= *_i32(a,uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[62]))
ea= *_i32(a,uint32(int32(uint32(Q)>>(uint(g)%32))&b)+uint32(_consts[63]))
bn=d7^d8^d9^ea
R=bn+bm
eb= *_i32(a,uint32(int32(uint32(R)>>(uint(c)%32))&b)+uint32(_consts[60]))
ec= *_i32(a,uint32(R&d<<(uint(e)%32))+uint32(_consts[61]))
ed= *_i32(a,uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[62]))
ee= *_i32(a,uint32(int32(uint32(R)>>(uint(g)%32))&b)+uint32(_consts[63]))
bo=eb^ec^ed^ee
bp=bo^bd
ef= *_i32(a,uint32(l2)+44)
bq=bo+bn^be
eg= *_i32(a,uint32(l2)+40)
br=bq^eg
S=bp^ef^br
eh= *_i32(a,uint32(int32(uint32(S)>>(uint(c)%32))&b)+uint32(_consts[60]))
ei= *_i32(a,uint32(S&d<<(uint(e)%32))+uint32(_consts[61]))
ej= *_i32(a,uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[62]))
ek= *_i32(a,uint32(int32(uint32(S)>>(uint(g)%32))&b)+uint32(_consts[63]))
bs=eh^ei^ej^ek
T=bs+br
el= *_i32(a,uint32(int32(uint32(T)>>(uint(c)%32))&b)+uint32(_consts[60]))
em= *_i32(a,uint32(T&d<<(uint(e)%32))+uint32(_consts[61]))
en= *_i32(a,uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[62]))
eo= *_i32(a,uint32(int32(uint32(T)>>(uint(g)%32))&b)+uint32(_consts[63]))
bt=el^em^en^eo
U=bt+bs
ep= *_i32(a,uint32(int32(uint32(U)>>(uint(c)%32))&b)+uint32(_consts[60]))
eq= *_i32(a,uint32(U&d<<(uint(e)%32))+uint32(_consts[61]))
er= *_i32(a,uint32(int32(uint32(U)>>(uint(f)%32))&b)+uint32(_consts[62]))
es= *_i32(a,uint32(int32(uint32(U)>>(uint(g)%32))&b)+uint32(_consts[63]))
bu=ep^eq^er^es
bv=bu^bj
et= *_i32(a,uint32(l2)+36)
bw=bu+bt^bk
eu= *_i32(a,uint32(l2)+32)
bx=bw^eu
V=bv^et^bx
ev= *_i32(a,uint32(int32(uint32(V)>>(uint(c)%32))&b)+uint32(_consts[60]))
ew= *_i32(a,uint32(V&d<<(uint(e)%32))+uint32(_consts[61]))
ex= *_i32(a,uint32(int32(uint32(V)>>(uint(f)%32))&b)+uint32(_consts[62]))
ey= *_i32(a,uint32(int32(uint32(V)>>(uint(g)%32))&b)+uint32(_consts[63]))
by=ev^ew^ex^ey
W=by+bx
ez= *_i32(a,uint32(int32(uint32(W)>>(uint(c)%32))&b)+uint32(_consts[60]))
eA= *_i32(a,uint32(W&d<<(uint(e)%32))+uint32(_consts[61]))
eB= *_i32(a,uint32(int32(uint32(W)>>(uint(f)%32))&b)+uint32(_consts[62]))
eC= *_i32(a,uint32(int32(uint32(W)>>(uint(g)%32))&b)+uint32(_consts[63]))
bz=ez^eA^eB^eC
X=bz+by
eD= *_i32(a,uint32(int32(uint32(X)>>(uint(c)%32))&b)+uint32(_consts[60]))
eE= *_i32(a,uint32(X&d<<(uint(e)%32))+uint32(_consts[61]))
eF= *_i32(a,uint32(int32(uint32(X)>>(uint(f)%32))&b)+uint32(_consts[62]))
eG= *_i32(a,uint32(int32(uint32(X)>>(uint(g)%32))&b)+uint32(_consts[63]))
bA=eD^eE^eF^eG
bB=bA^bp
eH= *_i32(a,uint32(l2)+28)
bC=bA+bz^bq
eI= *_i32(a,uint32(l2)+24)
bD=bC^eI
Y=bB^eH^bD
eJ= *_i32(a,uint32(int32(uint32(Y)>>(uint(c)%32))&b)+uint32(_consts[60]))
eK= *_i32(a,uint32(Y&d<<(uint(e)%32))+uint32(_consts[61]))
eL= *_i32(a,uint32(int32(uint32(Y)>>(uint(f)%32))&b)+uint32(_consts[62]))
eM= *_i32(a,uint32(int32(uint32(Y)>>(uint(g)%32))&b)+uint32(_consts[63]))
bE=eJ^eK^eL^eM
Z=bE+bD
eN= *_i32(a,uint32(int32(uint32(Z)>>(uint(c)%32))&b)+uint32(_consts[60]))
eO= *_i32(a,uint32(Z&d<<(uint(e)%32))+uint32(_consts[61]))
eP= *_i32(a,uint32(int32(uint32(Z)>>(uint(f)%32))&b)+uint32(_consts[62]))
eQ= *_i32(a,uint32(int32(uint32(Z)>>(uint(g)%32))&b)+uint32(_consts[63]))
bF=eN^eO^eP^eQ
aa=bF+bE
eR= *_i32(a,uint32(int32(uint32(aa)>>(uint(c)%32))&b)+uint32(_consts[60]))
eS= *_i32(a,uint32(aa&d<<(uint(e)%32))+uint32(_consts[61]))
eT= *_i32(a,uint32(int32(uint32(aa)>>(uint(f)%32))&b)+uint32(_consts[62]))
eU= *_i32(a,uint32(int32(uint32(aa)>>(uint(g)%32))&b)+uint32(_consts[63]))
bG=eR^eS^eT^eU
bH=bG^bv
eV= *_i32(a,uint32(l2)+20)
bI=bG+bF^bw
eW= *_i32(a,uint32(l2)+16)
bJ=bI^eW
ab=bH^eV^bJ
eX= *_i32(a,uint32(int32(uint32(ab)>>(uint(c)%32))&b)+uint32(_consts[60]))
eY= *_i32(a,uint32(ab&d<<(uint(e)%32))+uint32(_consts[61]))
eZ= *_i32(a,uint32(int32(uint32(ab)>>(uint(f)%32))&b)+uint32(_consts[62]))
e0= *_i32(a,uint32(int32(uint32(ab)>>(uint(g)%32))&b)+uint32(_consts[63]))
bK=eX^eY^eZ^e0
ac=bK+bJ
e1= *_i32(a,uint32(int32(uint32(ac)>>(uint(c)%32))&b)+uint32(_consts[60]))
e2= *_i32(a,uint32(ac&d<<(uint(e)%32))+uint32(_consts[61]))
e3= *_i32(a,uint32(int32(uint32(ac)>>(uint(f)%32))&b)+uint32(_consts[62]))
e4= *_i32(a,uint32(int32(uint32(ac)>>(uint(g)%32))&b)+uint32(_consts[63]))
bL=e1^e2^e3^e4
ad=bL+bK
e5= *_i32(a,uint32(int32(uint32(ad)>>(uint(c)%32))&b)+uint32(_consts[60]))
e6= *_i32(a,uint32(ad&d<<(uint(e)%32))+uint32(_consts[61]))
e7= *_i32(a,uint32(int32(uint32(ad)>>(uint(f)%32))&b)+uint32(_consts[62]))
e8= *_i32(a,uint32(int32(uint32(ad)>>(uint(g)%32))&b)+uint32(_consts[63]))
bM=e5^e6^e7^e8
bN=bM^bB
e9= *_i32(a,uint32(l2)+12)
bO=bM+bL^bC
fa= *_i32(a,uint32(l2)+8)
bP=bO^fa
ae=bN^e9^bP
fb= *_i32(a,uint32(int32(uint32(ae)>>(uint(c)%32))&b)+uint32(_consts[60]))
fc= *_i32(a,uint32(ae&d<<(uint(e)%32))+uint32(_consts[61]))
fd= *_i32(a,uint32(int32(uint32(ae)>>(uint(f)%32))&b)+uint32(_consts[62]))
fe= *_i32(a,uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[63]))
bQ=fb^fc^fd^fe
af=bQ+bP
ff= *_i32(a,uint32(int32(uint32(af)>>(uint(c)%32))&b)+uint32(_consts[60]))
fg= *_i32(a,uint32(af&d<<(uint(e)%32))+uint32(_consts[61]))
fh= *_i32(a,uint32(int32(uint32(af)>>(uint(f)%32))&b)+uint32(_consts[62]))
fi= *_i32(a,uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[63]))
bR=ff^fg^fh^fi
ag=bR+bQ
fj= *_i32(a,uint32(int32(uint32(ag)>>(uint(c)%32))&b)+uint32(_consts[60]))
fk= *_i32(a,uint32(ag&d<<(uint(e)%32))+uint32(_consts[61]))
fl= *_i32(a,uint32(int32(uint32(ag)>>(uint(f)%32))&b)+uint32(_consts[62]))
fm= *_i32(a,uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[63]))
bS=fj^fk^fl^fm
j=bS^bH
*_u8(a,uint32(l1)+15)=uint8(j)
fn=int32(uint32(j)>>(uint(h)%32))
*_u8(a,uint32(l1)+14)=uint8(fn)
fo=int32(uint32(j)>>(uint(i)%32))
*_u8(a,uint32(l1)+13)=uint8(fo)
ah=24
fp=int32(uint32(j)>>(uint(ah)%32))
*_u8(a,uint32(l1)+12)=uint8(fp)
k=bR+bS^bI
*_u8(a,uint32(l1)+11)=uint8(k)
fq=int32(uint32(k)>>(uint(h)%32))
*_u8(a,uint32(l1)+10)=uint8(fq)
fr=int32(uint32(k)>>(uint(i)%32))
*_u8(a,uint32(l1)+9)=uint8(fr)
fs=int32(uint32(k)>>(uint(ah)%32))
*_u8(a,uint32(l1)+8)=uint8(fs)
bT=k^bX
ai=bT^(j^bY)
ft= *_i32(a,uint32(int32(uint32(ai)>>(uint(c)%32))&b)+uint32(_consts[60]))
fu= *_i32(a,uint32(ai&d<<(uint(e)%32))+uint32(_consts[61]))
fv= *_i32(a,uint32(int32(uint32(ai)>>(uint(f)%32))&b)+uint32(_consts[62]))
fw= *_i32(a,uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[63]))
bU=ft^fu^fv^fw
aj=bU+bT
fx= *_i32(a,uint32(int32(uint32(aj)>>(uint(c)%32))&b)+uint32(_consts[60]))
fy= *_i32(a,uint32(aj&d<<(uint(e)%32))+uint32(_consts[61]))
fz= *_i32(a,uint32(int32(uint32(aj)>>(uint(f)%32))&b)+uint32(_consts[62]))
fA= *_i32(a,uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[63]))
bV=fx^fy^fz^fA
ak=bV+bU
fB= *_i32(a,uint32(int32(uint32(ak)>>(uint(c)%32))&b)+uint32(_consts[60]))
fC= *_i32(a,uint32(ak&d<<(uint(e)%32))+uint32(_consts[61]))
fD= *_i32(a,uint32(int32(uint32(ak)>>(uint(f)%32))&b)+uint32(_consts[62]))
fE= *_i32(a,uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[63]))
bW=fB^fC^fD^fE
al=bW^bN
*_u8(a,uint32(l1)+7)=uint8(al)
fF=int32(uint32(al)>>(uint(h)%32))
*_u8(a,uint32(l1)+6)=uint8(fF)
fG=int32(uint32(al)>>(uint(i)%32))
*_u8(a,uint32(l1)+5)=uint8(fG)
fH=int32(uint32(al)>>(uint(ah)%32))
*_u8(a,uint32(l1)+4)=uint8(fH)
am=bV+bW^bO
*_u8(a,uint32(l1)+3)=uint8(am)
fI=int32(uint32(am)>>(uint(h)%32))
*_u8(a,uint32(l1)+2)=uint8(fI)
fJ=int32(uint32(am)>>(uint(i)%32))
*_u8(a,uint32(l1)+1)=uint8(fJ)
fK=int32(uint32(am)>>(uint(ah)%32))
*_u8(a,uint32(l1))=uint8(fK)
return
}
func Fn23677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,bn,c,b,ad,t,D,bo,bp,bq,br,g,ae,u,E,h int32
var l,bs,i,n,bt,F,af,o,ag,bu,bv,ah,G,ai,p,aj int32
var ak,H,al,q,I,bw,J,am,an,ao,bx,by,bz,j,k,v int32
var K,ap,bA,bB,w,L,aq,bC,bD,bE,N,bF,bG,bH,bI,x int32
var ar,bJ,as,at,d,au,av,O,aw,ax,ay,P,az,bK,bL,aA int32
var aB,aC,aD,aE,aF,y,bM,bN,Q,R,S,aG,bO,bP,aH,aI int32
var aJ,aK,aL,aM,bQ,bR,bS,bT,z,r,aN,aO,bU,aP,aQ,aR int32
var aS,bV,aT,aU,bW,A,bX,bY,aV,bZ,b0,aW,b1,b2,b3,b4 int32
var b5,b6,b7,aX,aY,aZ,a0,T,a1,b8,a2,a3,U,V,W,X int32
var b9,ca,cb,cc,cd,ce,cf,cg,ch,a4,ci,a5,cj,a6,a7,s int32
var ck,a8,a9,Y,ba,Z,cl,cm,cn,co,cp,cq,cr,cs,ct,cu int32
var bb,B,bc,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,bd,cF,aa int32
var be,f,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT int32
var cU,cV,cW,bf,bg,bh,cX,ab,e,cY,cZ,c0,c1,c2,c3,c4 int32
var c5,c6,c7,c8,c9,da,db,dc,dd,de,bi,ac int32
var bj,bk,bl,bm int64
_,_,_,_,_,_,_,_=cp,cr,cz,cB,cR,cT,c9,db
C=0
bj=0
bn=m.G0
c=bn-48
m.G0=c
b= *_i32(a,uint32(l0))
*_i64(a,uint32(c)+32)=bj
*_i64(a,uint32(c)+24)=bj
if l1==C{goto B
}
t= *_i32(a,uint32(l1))
D=t*12
bk=base.I64_extend_i32_u(D)
if b!=0{goto C
}
bq=Fn22859(m,bk)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
g=bq
D:if g==0{goto k
}
if D==0{goto k
}
base.MemoryFill(m,g,int32(0),D)
k: *_i32(a,uint32(l3))=g
ae=32767
if ae<=t{goto E
}
u=t
F: *_u16(a,uint32(l2))=uint16(u)
E=l0+40
if t<=0{bg=g
bh=E
goto l
}
h=g
l=C
G:bs= *_i32(a,uint32(E))
if bs!=0{Y=l
goto m
}
i=l1+8+l<<4
n= *_i32(a,uint32(i)+4)
if n!=0{goto H
}
I:F= *_i32(a,uint32(i))
af= *_i32(a,uint32(F)+4)
if af&532480==0{p=F
goto n
}
o=F
ag=af
J:if ag&524288!=0{goto K
}
bv=int32(*_u8(a,uint32(o)))
if bv!=114{p=o
goto n
}
ah=o+12
L:G= *_i32(a,uint32(ah))
ai= *_i32(a,uint32(G)+4)
if ai&532480!=0{o=G
ag=ai
goto J
}
p=G
n:aj=int32(*_u8(a,uint32(p)))
if aj==142{goto M
}
q=p
I=aj
N:if I!=60{goto O
}
bz= *_i32(a,uint32(q)+8)
j=bz
c:if j==0{goto f
}
k=j
o:v=0
P:K=int32(*_u8(a,uint32(v+k)))
ap=int32(*_u8(a,uint32(v)+uint32(_consts[64])))
if K==ap{goto Q
}
bA=int32(*_u8(a,uint32(K)+uint32(_consts[65])))
bB=int32(*_u8(a,uint32(ap)+uint32(_consts[65])))
if bA==bB{goto p
}
w=0
R:L=int32(*_u8(a,uint32(w+k)))
aq=int32(*_u8(a,uint32(w)+uint32(_consts[66])))
if L==aq{goto S
}
bC=int32(*_u8(a,uint32(L)+uint32(_consts[65])))
bD=int32(*_u8(a,uint32(aq)+uint32(_consts[65])))
if bC!=bD{goto T
}
U:w=w+1
goto R
g:m.G0=ac+48
return
h:if e==0{goto d
}
if b==0{goto q
}
cY= *_i32(a,uint32(b)+356)
if uint32(cY)<=uint32(e){goto r
}
cZ= *_i32(a,uint32(b)+348)
if uint32(cZ)<=uint32(e){goto V
}
c1= *_i32(a,uint32(b)+352)
if uint32(e)<uint32(c1){goto r
}
c2= *_i32(a,uint32(b)+336)
*_i32(a,uint32(e))=c2
*_i32(a,uint32(b)+336)=e
d:bi=0
*_u16(a,uint32(l2))=uint16(bi)
*_i32(a,uint32(l3))=bi
ac=ab
goto g
l:bm=0
*_i64(a,uint32(c)+32)=bm
*_i64(a,uint32(c)+24)=bm
cX= *_i32(a,uint32(bh))
if cX==0{ac=c
goto g
}
ab=c
e=bg
goto h
B:ad=0
*_i32(a,uint32(l3))=ad
*_u16(a,uint32(l2))=uint16(ad)
bg=C
bh=l0+40
goto l
C:bo=Fn22872(m,b,bk)
a=m.M
bp=m.ExcPending
if bp==0{g=bo
goto D
}
a:return
E:u=ae
goto F
m:ba= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=0
Z= *_i32(a,uint32(c)+36)
if Z!=0{goto W
}
X:bb=0
*_i32(a,uint32(c)+24)=bb
*_i32(a,uint32(c)+36)=bb
if ba!=0{goto Y
}
Z:bd=0
*_i32(a,uint32(c)+28)=bd
cF= *_i32(a,uint32(E))
if cF==bd{ac=c
goto g
}
if Y==0{ab=c
e=g
goto h
}
aa=g
be=Y
aa:f= *_i32(a,uint32(aa))
if f==0{goto e
}
if b==0{goto s
}
cG= *_i32(a,uint32(b)+356)
if uint32(cG)<=uint32(f){goto t
}
cH= *_i32(a,uint32(b)+348)
if uint32(cH)<=uint32(f){goto ab
}
cJ= *_i32(a,uint32(b)+352)
if uint32(f)<uint32(cJ){goto t
}
cK= *_i32(a,uint32(b)+336)
*_i32(a,uint32(f))=cK
*_i32(a,uint32(b)+336)=f
e:bf=be-1
if bf!=0{aa=aa+12
be=bf
goto aa
}
ab=c
e=g
goto h
ac:Y=u
goto m
i: *_u8(a,uint32(h)+7)=uint8(V)
b9=int32(*_u8(a,uint32(i)+10))
if b9&1!=0{goto ad
}
ae:if X!=0{goto b
}
cc=Fn23095(m,c+24,W,i)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc!=i{goto b
}
ce=int32(*_u8(a,uint32(b)+87))
if ce!=0{goto b
}
cf=int32(*_u8(a,uint32(b)+88))
if cf!=0{goto b
}
cg=1
*_u8(a,uint32(b)+87)=uint8(cg)
ch= *_i32(a,uint32(b)+200)
if 0<ch{goto af
}
ag:a4=0
*_u16(a,uint32(b)+308)=uint16(a4)
ci= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=ci+1
a5= *_i32(a,uint32(b)+268)
if a5==a4{goto b
}
Fn22913(m,a5,8402340,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
a6= *_i32(a,uint32(b)+268)
*_i32(a,uint32(a6)+12)=7
a7= *_i32(a,uint32(a6)+168)
if a7==0{goto b
}
s=a7
ah: *_i32(a,uint32(s)+12)=7
ck= *_i32(a,uint32(s)+40)
*_i32(a,uint32(s)+40)=ck+1
a8= *_i32(a,uint32(s)+168)
if a8!=0{s=a8
goto ah
}
b:a9=l+1
if a9!=u{h=h+12
l=a9
goto G
}
goto ac
j:U=0
*_i32(a,uint32(h))=U
V=U
W=U
X=1
goto i
u:d=at
ai:au=int32(*_u8(a,uint32(d)))
if au==0{goto aj
}
av=au
O=d+1
aw=0
ak:ax=(aw+av&223)* -1640531535
ay=int32(*_u8(a,uint32(O)))
if ay!=0{av=ay
O=O+1
aw=ax
goto ak
}
P=ax
al:az= *_i32(a,uint32(c)+36)
if az!=0{goto am
}
aB=c+24|4
aC=c+32
an:aD= *_i32(a,uint32(aB))
if aD!=0{goto ao
}
aL= *(*int32)(unsafe.Add(a,_consts[67]))
if aL==0{goto v
}
aM=aL
ap:bQ=int32(*_u8(a,uint32(aM)+9))
if bQ&128!=0{goto aq
}
ar:bT=Fn37997(m,d)
a=m.M
z=bT&1073741823
switch z{case 0:aS=z
goto as
case 1:goto at
default:}
r=z-1
au:aN=int32(*_u8(a,uint32(r+d)))
if uint32((aN-58)&255)<=245{aP=r
aQ=aN
goto av
}
aO=1
if 2<r+aO{r=r-aO
goto au
}
at:bU=int32(*_u8(a,uint32(d)))
aP=0
aQ=bU
av:if aQ&255==58{goto aw
}
aR=z
ax:aS=aR
as: *_i32(a,uint32(c))=aS
*_i32(a,uint32(c)+4)=d
bV= *_i32(a,uint32(c)+44)
aT=bV+1
*_i32(a,uint32(c)+44)=aT
*_i32(a,uint32(c)+8)=aT
aU=Fn23042(m,b,8444029,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
A= *_i32(a,uint32(l0))
bX= *_i32(a,uint32(A)+296)
if bX!=0{goto ay
}
az:aV= *_i32(a,uint32(A)+372)
if aV==0{goto w
}
bZ= *_i32(a,uint32(l0)+12)
if bZ==9{goto x
}
b0= *_i32(a,uint32(l0)+104)
aW=b0+1
*_i32(a,uint32(l0)+104)=aW
b1= *_i32(a,uint32(A)+380)
if uint32(aW)<uint32(b1){goto w
}
b2= *_i32(a,uint32(A)+376)
b3=m.T0[aV].(func(*base.Module,int32)int32)(m,b2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{goto x
}
*_i32(a,uint32(l0)+12)=9
b5= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=b5+1
x: *_i32(a,uint32(l0)+104)=0
w:b6= *_i32(a,uint32(c)+44)
if 4<=uint32(b6){goto aA
}
aB:if aU==0{goto j
}
d=aU
goto ai
f: *_i32(a,uint32(c)+16)=l+1
ar=Fn23042(m,b,9091747,c+16)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
as=0
*_i32(a,uint32(c)+44)=as
if ar==as{goto j
}
at=ar
goto u
H:bt=int32(*_u8(a,uint32(i)+9))
if bt&3==0{k=n
goto o
}
goto I
K:bu= *_i32(a,uint32(o)+20)
ah=bu+8
goto L
M:ak=p
aC:H= *_i32(a,uint32(ak)+16)
al=int32(*_u8(a,uint32(H)))
if al==142{ak=H
goto aC
}
q=H
I=al
goto N
O:if I!=168{j=n
goto c
}
bw=int32(*_u8(a,uint32(q)+7))
if bw&3!=0{j=n
goto c
}
J= *_i32(a,uint32(q)+44)
if J==0{j=n
goto c
}
am=int32(*_i16(a,uint32(q)+32))
if 0<=am{ao=am
goto y
}
an=int32(*_i16(a,uint32(J)+32))
if 0<=an{ao=an
goto y
}
k=9016641
goto o
y:bx= *_i32(a,uint32(J)+4)
by= *_i32(a,uint32(bx+ao*12))
j=by
goto c
p:v=v+1
goto P
Q:if K==0{goto f
}
goto p
T:bE=Fn37997(m,k)
a=m.M
N=bE+1
bl=base.I64_extend_i32_u(N)
if b!=0{goto aD
}
bH=Fn22859(m,bl)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
x=bH
aE:if x==0{goto aF
}
if N!=0{goto aG
}
aH: *_i32(a,uint32(c)+44)=0
at=x
goto u
S:if L!=0{goto U
}
goto f
aD:bF=Fn22872(m,b,bl)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
x=bF
goto aE
aF: *_i32(a,uint32(c)+44)=0
goto j
aG:base.MemoryCopy(m,x,k,N)
goto aH
aI: *_i32(a,uint32(h))=d
aX=int32(*_u8(a,uint32(d)))
if aX==0{goto aJ
}
aZ=0
a0=aX
T=d+1
a1=aZ
aK:b8=int32(*_u8(a,uint32(a0&255)+uint32(_consts[65])))
a2=b8+a1
a3=int32(*_u8(a,uint32(T)))
if a3!=0{a0=a3
T=T+1
a1=a2
goto aK
}
V=a2
W=d
X=aZ
goto i
aj:P=0
goto al
am:bK= *_i32(a,uint32(c)+24)
bL=base.I32_rem_u_s(P,bK)
aA=az+bL<<3
aB=aA
aC=aA+4
goto an
v:goto aI
ao:aE=aC
aF=aD
aL:y= *_i32(a,uint32(aE))
bM= *_i32(a,uint32(y)+16)
if P!=bM{goto z
}
bN= *_i32(a,uint32(y)+12)
Q=bN
R=d
aM:S=int32(*_u8(a,uint32(Q)))
aG=int32(*_u8(a,uint32(R)))
if S==aG{goto aN
}
bO=int32(*_u8(a,uint32(S)+uint32(_consts[65])))
bP=int32(*_u8(a,uint32(aG)+uint32(_consts[65])))
if bO!=bP{goto z
}
aO:aH=1
Q=Q+aH
R=R+aH
goto aM
A:aK= *_i32(a,uint32(aJ)+8)
if aK!=0{aM=aK
goto ap
}
goto v
aP:aJ=28167332
goto A
z:aI=aF-1
if aI!=0{aE=y
aF=aI
goto aL
}
goto aP
aN:if S!=0{goto aO
}
aJ=y
goto A
aq:bR=int32(*_u16(a,uint32(h)+10))
bS=bR|1024
*_u16(a,uint32(h)+10)=uint16(bS)
goto ar
aw:aR=aP
goto ax
ay: *_i32(a,uint32(l0)+12)=9
bY= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bY+1
goto az
aA:Fn22879(m,4,c+44)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto aB
aJ:aY=0
V=aY
W=d
X=aY
goto i
ad:ca=int32(*_u16(a,uint32(h)+10))
cb=ca|1024
*_u16(a,uint32(h)+10)=uint16(cb)
goto ae
af: *_i32(a,uint32(b)+296)=1
goto ag
W:cl= *(*int32)(unsafe.Add(a,_consts[68]))
if cl!=0{goto aQ
}
aR:ct= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[ct].(func(*base.Module,int32))(m,Z)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto X
aQ:cm= *(*int32)(unsafe.Add(a,_consts[70]))
cn=m.T0[cm].(func(*base.Module,int32)int32)(m,Z)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=28166848
cq= *(*int32)(unsafe.Add(a,_consts[71]))
*(*int32)(unsafe.Add(a,_consts[71]))=cq-cn
cr=28166884
cs= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[72]))=cs-1
goto aR
Y:B=ba
aS:bc= *_i32(a,uint32(B))
cv= *(*int32)(unsafe.Add(a,_consts[68]))
if cv!=0{goto aT
}
aU:cD= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[cD].(func(*base.Module,int32))(m,B)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if bc!=0{B=bc
goto aS
}
goto Z
aT:cw= *(*int32)(unsafe.Add(a,_consts[70]))
cx=m.T0[cw].(func(*base.Module,int32)int32)(m,B)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=28166848
cA= *(*int32)(unsafe.Add(a,_consts[71]))
*(*int32)(unsafe.Add(a,_consts[71]))=cA-cx
cB=28166884
cC= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[72]))=cC-1
goto aU
s:cN= *(*int32)(unsafe.Add(a,_consts[68]))
if cN!=0{goto aV
}
aW:cV= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[cV].(func(*base.Module,int32))(m,f)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto e
t:cL= *_i32(a,uint32(b)+528)
if cL==0{goto s
}
Fn22852(m,b,f)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto e
ab:cI= *_i32(a,uint32(b)+344)
*_i32(a,uint32(f))=cI
*_i32(a,uint32(b)+344)=f
goto e
aV:cO= *(*int32)(unsafe.Add(a,_consts[70]))
cP=m.T0[cO].(func(*base.Module,int32)int32)(m,f)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=28166848
cS= *(*int32)(unsafe.Add(a,_consts[71]))
*(*int32)(unsafe.Add(a,_consts[71]))=cS-cP
cT=28166884
cU= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[72]))=cU-1
goto aW
q:c5= *(*int32)(unsafe.Add(a,_consts[68]))
if c5!=0{goto aX
}
aY:dd= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[dd].(func(*base.Module,int32))(m,e)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto d
r:c3= *_i32(a,uint32(b)+528)
if c3==0{goto q
}
Fn22852(m,b,e)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto d
V:c0= *_i32(a,uint32(b)+344)
*_i32(a,uint32(e))=c0
*_i32(a,uint32(b)+344)=e
goto d
aX:c6= *(*int32)(unsafe.Add(a,_consts[70]))
c7=m.T0[c6].(func(*base.Module,int32)int32)(m,e)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9=28166848
da= *(*int32)(unsafe.Add(a,_consts[71]))
*(*int32)(unsafe.Add(a,_consts[71]))=da-c7
db=28166884
dc= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[72]))=dc-1
goto aY
}
func Fn23774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var bl,bm,c4,c5,c6,c7,c8,c9,da,b,bn,d,db,bo,az,dc int32
var dd,de,df,s,bp,bq,aA,C,i,aB,dg,aC,br,aD,D,j int32
var bs,bt,dh,E,F,G,di,dj,dk,aE,aF,bu,bv,aG,bw,bx int32
var dl,by,bz,bA,H,dm,dn,I,bB,aH,do,dp,dq,dr,t,bC int32
var bD,bE,c,h,bF,ds,bG,bH,dt,e,J,k,aI,du,aJ,bI int32
var aK,K,l,bJ,bK,dv,L,N,O,dw,dx,dy,aL,aM,bL,bM int32
var aN,bN,bO,dz,bP,bQ,bR,P,dA,dB,Q,bS,aO,dC,dD,dE int32
var dF,u,bT,R,dG,bU,dH,dI,dJ,S,bV,dK,aP,dL,dM,dN int32
var dO,v,bW,dP,dQ,dR,aQ,dS,dT,dU,dV,w,bX,aR,dW,bY int32
var dX,dY,dZ,T,bZ,U,d0,d1,b0,b1,b2,aS,d2,b3,d3,b4 int32
var b5,d4,b6,b7,b8,g,b9,aT,d5,d6,d7,d8,x,d9,V,W int32
var n,aU,ea,aV,ca,aW,X,o,cb,cc,eb,Y,Z,aa,ec,ed int32
var ee,aX,aY,cd,ce,aZ,cf,cg,ef,ch,ci,cj,ab,eg,eh,ac int32
var ck,cl,a0,ei,ej,ek,el,y,cm,cn,em,a1,co,cp,cq,ad int32
var ae,af,p,a2,en,a3,cr,a4,ag,q,cs,ct,eo,ah,ai,aj int32
var ep,eq,er,a5,a6,cu,cv,a7,cw,cx,es,cy,cz,cA,ak,et int32
var eu,al,ev,f,a8,ew,a9,am,cB,r,cC,ex,an,ao,ap,ey int32
var ez,eA,ba,bb,cD,cE,cF,bc,cG,eB,cH,cI,cJ,aq,eC,eD int32
var ar,cK,eE,bd,eF,eG,eH,eI,z,as,eJ,eK,cL,at,eL,cM int32
var eM,eN,eO,au,cN,cO,eP,eQ,eR,cP,eS,eT,be,eU,eV,eW int32
var eX,A,bf,eY,eZ,cQ,cR,e0,e1,e2,cS,cT,e3,e4,e5,e6 int32
var e7,e8,av,bg,bh,e9,cU,fa,cV,fb,fc,cW,fd,fe,cX,bi int32
var ff,fg,fh,bj,cY,bk,fi,fj,fk,fl,B,cZ,c0,c1,aw,fm int32
var fn,fo,fp,fq,c2,ax,fr,c3,fs,ft,fu,ay int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dd,dp,dD,dM,dT,dX,d6,ej,eG,eM,eS,eV,fb,fj,fs
bl=0
bm= *_i32(a,uint32(l0)+8)
if bm==bl{goto u
}
b=bm
v:bn= *_i32(a,uint32(l0)+64)
d=bn-1
*_i32(a,uint32(l0)+64)=d
db= *_i32(a,uint32(l0)+44)
if 0<=l7{goto n
}
bo=int32(*_u8(a,uint32(l4)+24))
az= *_i32(a,uint32(b)+108)
dc= *_i32(a,uint32(b)+112)
if dc<=az{goto w
}
*_i32(a,uint32(b)+108)=az+1
df= *_i32(a,uint32(b)+104)
s=df+az*20
bp=0
*_i32(a,uint32(s)+16)=bp
*_i32(a,uint32(s)+12)=bp
*_i32(a,uint32(s)+8)=d
*_i32(a,uint32(s)+4)=bo
*_i32(a,uint32(s))=60
n:bq= *_i32(a,uint32(l4)+20)
if 0<bq{goto x
}
c=bq
y:h=db-1
if l8!=0{goto b
}
if l3==0{goto z
}
if c==1{goto A
}
b6= *_i32(a,uint32(l0)+32)
if c<=b6{goto B
}
b8= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=b8+c
g=b8+1
c:b9= *_i32(a,uint32(l3)+44)
aT= *_i32(a,uint32(b)+108)
d5= *_i32(a,uint32(b)+112)
if d5<=aT{goto C
}
*_i32(a,uint32(b)+108)=aT+1
d8= *_i32(a,uint32(b)+104)
x=d8+aT*20
*_i32(a,uint32(x)+16)=0
*_i32(a,uint32(x)+12)=l1
*_i32(a,uint32(x)+8)=b9
*_i32(a,uint32(x)+4)=h
*_i32(a,uint32(x))=114
D:Fn23578(m,l0,l3)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if 0<c{goto E
}
F:if l7!=1{goto d
}
em= *_i32(a,uint32(l4))
if l2!=em{goto d
}
a1= *_i32(a,uint32(b)+108)
if 0<c{goto G
}
at=a1
H:eL= *_i32(a,uint32(b)+112)
if eL<=at{goto I
}
*_i32(a,uint32(b)+108)=at+1
eO= *_i32(a,uint32(b)+104)
au=eO+at*20
cN=0
*_i32(a,uint32(au)+16)=cN
*_i32(a,uint32(au)+12)=cN
*_i32(a,uint32(au)+8)=d
*_i64(a,uint32(au))=9
d:cO= *_i32(a,uint32(l3)+16)
if cO!=0{goto J
}
eP= *_i32(a,uint32(l0))
eQ=Fn23581(m,eP,l3)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
cP=eQ
K:eS=Fn23478(m,b,98,g,c,0,cP,c)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
be= *_i32(a,uint32(b)+108)
eU= *_i32(a,uint32(b)+112)
if eU<=be{goto L
}
*_i32(a,uint32(b)+108)=be+1
eX= *_i32(a,uint32(b)+104)
A=eX+be*20
*_i32(a,uint32(A)+16)=c
*_i32(a,uint32(A)+12)=g
*_i32(a,uint32(A)+8)=d
*_i32(a,uint32(A)+4)=h
*_i32(a,uint32(A))=64797
M:if c==1{goto N
}
eZ= *_i32(a,uint32(l0)+32)
if c<=eZ{goto b
}
*_i32(a,uint32(l0)+36)=g
*_i32(a,uint32(l0)+32)=c
b:cQ=int32(*_u8(a,uint32(l4)+24))
if cQ!=0{bj=cQ
goto e
}
cR= *_i32(a,uint32(l0))
e0=int32(*_u8(a,uint32(cR)+34))
if e0&8!=0{goto f
}
e1= *_i32(a,uint32(l0)+120)
if e1!=0{goto f
}
e2=int32(*_u8(a,uint32(l0)+20))
if e2!=0{goto f
}
cS=0
cT= *_i32(a,uint32(l0)+8)
if cT==cS{goto O
}
av=cT
bg=cS
P:if bg!=0{goto Q
}
bh=l0
R:e9=int32(*_u16(a,uint32(bh)+27))
cU=2
fa=e9|cU
*_u16(a,uint32(bh)+27)=uint16(fa)
cV=0
fb=Fn23478(m,av,72,787,cU,cV,cV,-1)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
cW= *_i32(a,uint32(av)+108)
if cW<=0{goto g
}
fd= *_i32(a,uint32(av)+104)
fe=4
*_u16(a,uint32(fd+cW*20-18))=uint16(fe)
g:c0=0
c1=c0-bn
aw= *_i32(a,uint32(b)+12)
fm= *_i32(a,uint32(aw)+64)
fn= *_i32(a,uint32(aw)+68)
if fm+fn<c0{goto S
}
fq= *_i32(a,uint32(aw)+72)
c2= *_i32(a,uint32(b)+108)
*_i32(a,uint32(fq+c1<<2))=c2
ax=c2
T:fr= *_i32(a,uint32(b)+112)
if fr<=ax{goto U
}
*_i32(a,uint32(b)+108)=ax+1
fu= *_i32(a,uint32(b)+104)
ay=fu+ax*20
*_i32(a,uint32(ay)+16)=0
*_i64(a,uint32(ay)+8)=0
*_i32(a,uint32(ay)+4)=h
*_i32(a,uint32(ay))=124
return
u:c4= *_i32(a,uint32(l0)+120)
if c4!=0{goto o
}
c5= *_i32(a,uint32(l0))
c6=int32(*_u8(a,uint32(c5)+80))
if c6&8!=0{goto o
}
c7=int32(*_u16(a,uint32(l0)+27))
c8=c7|128
*_u16(a,uint32(l0)+27)=uint16(c8)
o:c9=Fn23043(m,l0)
a=m.M
da=m.ExcPending
if da==0{b=c9
goto v
}
a:return
w:dd=Fn23055(m,b,60,bo,d,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto n
x:aA=bl
V:C= *_i32(a,uint32(l5+aA<<2))
i=base.I32_extend16_s(C)
if i<0{I=i
goto h
}
aB= *_i32(a,uint32(l4))
dg= *_i32(a,uint32(aB)+28)
if dg&32==0{I=i
goto h
}
aC= *_i32(a,uint32(aB)+4)
if C&65535==0{goto W
}
br=3
aD=C&br
D=0
if uint32(br)<=uint32(i-1){goto X
}
bu=D
bv=D
Y:aG=aC+bv*12+10
bw=bu
bx=aD
Z:dl=int32(*_u16(a,uint32(aG)))
by=1
bz=int32(uint32(dl^-1)>>5)&by+bw
bA=bx-by
if bA!=0{aG=aG+12
bw=bz
bx=bA
goto Z
}
H=bz
p:dm=int32(*_u8(a,uint32(aC+i*12)+10))
if dm&32==0{goto aa
}
dn=int32(*_u16(a,uint32(aB)+36))
I=dn+(C-H)
h:bB=l6+1+base.I32_extend16_s(I)
aH= *_i32(a,uint32(b)+108)
do= *_i32(a,uint32(b)+112)
if do<=aH{goto ab
}
*_i32(a,uint32(b)+108)=aH+1
dr= *_i32(a,uint32(b)+104)
t=dr+aH*20
bC=0
*_i32(a,uint32(t)+16)=bC
*_i32(a,uint32(t)+12)=bC
*_i32(a,uint32(t)+8)=d
*_i32(a,uint32(t)+4)=bB
*_i32(a,uint32(t))=51
ac:bD=aA+1
bE= *_i32(a,uint32(l4)+20)
if bD<bE{aA=bD
goto V
}
c=bE
goto y
W:H=0
goto p
X:j=aC+46
bs=D
bt=D
ad:dh=int32(*_u16(a,uint32(j-36)))
E= -1
F=5
G=1
di=int32(*_u16(a,uint32(j-24)))
dj=int32(*_u16(a,uint32(j-12)))
dk=int32(*_u16(a,uint32(j)))
aE=int32(uint32(dh^E)>>(uint(F)%32))&G+bs+int32(uint32(di^E)>>(uint(F)%32))&G+int32(uint32(dj^E)>>(uint(F)%32))&G+int32(uint32(dk^E)>>(uint(F)%32))&G
aF=bt+4
if i-aD!=aF{j=j+48
bs=aE
bt=aF
goto ad
}
if aD==0{H=aE
goto p
}
bu=aE
bv=aF
goto Y
aa:I=H
goto h
ab:dp=Fn23055(m,b,51,bB,d,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto ac
z:bF=int32(*_u8(a,uint32(l0)+19))
if bF==0{goto ae
}
bH=bF-1
*_u8(a,uint32(l0)+19)=uint8(bH)
dt= *_i32(a,uint32(l0+bH&255<<2)+136)
e=dt
af:J= *_i32(a,uint32(l5))
k=base.I32_extend16_s(J)
if k<0{Q=k
goto i
}
aI= *_i32(a,uint32(l4))
du= *_i32(a,uint32(aI)+28)
if du&32==0{Q=k
goto i
}
aJ= *_i32(a,uint32(aI)+4)
if J&65535==0{goto ag
}
bI=3
aK=J&bI
K=0
if uint32(bI)<=uint32(k-1){goto ah
}
bL=K
bM=K
ai:aN=bM*12+aJ+10
bN=bL
bO=aK
aj:dz=int32(*_u16(a,uint32(aN)))
bP=1
bQ=int32(uint32(dz^-1)>>5)&bP+bN
bR=bO-bP
if bR!=0{aN=aN+12
bN=bQ
bO=bR
goto aj
}
P=bQ
q:dA=int32(*_u8(a,uint32(aJ+k*12)+10))
if dA&32==0{goto ak
}
dB=int32(*_u16(a,uint32(aI)+36))
Q=dB+(J-P)
i:bS=l6+base.I32_extend16_s(Q)+1
aO= *_i32(a,uint32(b)+108)
dC= *_i32(a,uint32(b)+112)
if dC<=aO{goto al
}
*_i32(a,uint32(b)+108)=aO+1
dF= *_i32(a,uint32(b)+104)
u=dF+aO*20
bT=0
*_i32(a,uint32(u)+16)=bT
*_i32(a,uint32(u)+12)=bT
*_i32(a,uint32(u)+8)=e
*_i32(a,uint32(u)+4)=bS
*_i32(a,uint32(u))=83
am:R= *_i32(a,uint32(b)+108)
dG= *_i32(a,uint32(b)+112)
if dG<=R{goto an
}
*_i32(a,uint32(b)+108)=R+1
dJ= *_i32(a,uint32(b)+104)
S=dJ+R*20
*_i32(a,uint32(S)+16)=0
*_i64(a,uint32(S)+8)=0
*_i32(a,uint32(S)+4)=e
*_i32(a,uint32(S))=13
bV=R
ao:if l7!=1{goto j
}
dK= *_i32(a,uint32(l4))
if l2!=dK{goto j
}
aP= *_i32(a,uint32(b)+108)
dL= *_i32(a,uint32(b)+112)
if dL<=aP{goto ap
}
*_i32(a,uint32(b)+108)=aP+1
dO= *_i32(a,uint32(b)+104)
v=dO+aP*20
*_i32(a,uint32(v)+16)=0
*_i32(a,uint32(v)+12)=e
*_i32(a,uint32(v)+8)=d
*_i32(a,uint32(v)+4)=l6
*_i32(a,uint32(v))=54
aq:bW= *_i32(a,uint32(b)+108)
if bW<=0{goto j
}
dP= *_i32(a,uint32(b)+104)
dQ=144
*_u16(a,uint32(dP+bW*20-18))=uint16(dQ)
j:Fn23479(m,l0,h,l1,l2,114)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
aQ= *_i32(a,uint32(b)+108)
dS= *_i32(a,uint32(b)+112)
if dS<=aQ{goto ar
}
*_i32(a,uint32(b)+108)=aQ+1
dV= *_i32(a,uint32(b)+104)
w=dV+aQ*20
bX=0
*_i32(a,uint32(w)+16)=bX
*_i32(a,uint32(w)+12)=e
*_i32(a,uint32(w)+8)=bX
*_i32(a,uint32(w)+4)=h
*_i32(a,uint32(w))=31
as:aR= *_i32(a,uint32(b)+108)
dW= *_i32(a,uint32(b)+112)
if dW<=aR{goto at
}
*_i32(a,uint32(b)+108)=aR+1
dZ= *_i32(a,uint32(b)+104)
T=dZ+aR*20
bZ=0
*_i32(a,uint32(T)+16)=bZ
*_i32(a,uint32(T)+12)=bZ
*_i32(a,uint32(T)+8)=d
*_i64(a,uint32(T))=9
au:U= *_i32(a,uint32(b)+108)
d0= *_i32(a,uint32(b))
d1=int32(*_u8(a,uint32(d0)+87))
if d1!=0{goto av
}
b0= *_i32(a,uint32(b)+104)
b1=20
*_i32(a,uint32(b0+U*b1-32))=U
b2=b0+bV*b1
aw: *_i32(a,uint32(b2)+8)=U
if e==0{goto b
}
aS=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aS){goto b
}
d2=aS+1
*_u8(a,uint32(l0)+19)=uint8(d2)
*_i32(a,uint32(l0+aS<<2)+136)=e
goto b
ae:ds= *_i32(a,uint32(l0)+48)
bG=ds+1
*_i32(a,uint32(l0)+48)=bG
e=bG
goto af
ag:P=0
goto q
ah:l=aJ+46
bJ=K
bK=K
ax:dv=int32(*_u16(a,uint32(l-36)))
L= -1
N=5
O=1
dw=int32(*_u16(a,uint32(l-24)))
dx=int32(*_u16(a,uint32(l-12)))
dy=int32(*_u16(a,uint32(l)))
aL=int32(uint32(dv^L)>>(uint(N)%32))&O+bJ+int32(uint32(dw^L)>>(uint(N)%32))&O+int32(uint32(dx^L)>>(uint(N)%32))&O+int32(uint32(dy^L)>>(uint(N)%32))&O
aM=bK+4
if k-aK!=aM{l=l+48
bJ=aL
bK=aM
goto ax
}
if aK==0{P=aL
goto q
}
bL=aL
bM=aM
goto ai
ak:Q=P
goto i
al:dD=Fn23055(m,b,83,bS,e,0)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto am
an:bU=0
dH=Fn23055(m,b,13,e,bU,bU)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
bV=dH
goto ao
ap:dM=Fn23055(m,b,54,l6,d,e)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto aq
ar:dT=Fn23055(m,b,31,h,0,e)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto as
at:bY=0
dX=Fn23055(m,b,9,bY,d,bY)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto au
av: *(*int32)(unsafe.Add(a,_consts[73]))=U
b2=28167352
goto aw
A:b3=int32(*_u8(a,uint32(l0)+19))
if b3!=0{b5=b3-1
*_u8(a,uint32(l0)+19)=uint8(b5)
d4= *_i32(a,uint32(l0+b5&255<<2)+136)
g=d4
goto c
}
d3= *_i32(a,uint32(l0)+48)
b4=d3+1
*_i32(a,uint32(l0)+48)=b4
g=b4
goto c
B: *_i32(a,uint32(l0)+32)=b6-c
b7= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=b7+c
g=b7
goto c
C:d6=Fn23055(m,b,114,h,b9,l1)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto D
E:V=0
ay:W= *_i32(a,uint32(l5+V<<2))
n=base.I32_extend16_s(W)
if n<0{ac=n
goto k
}
aU= *_i32(a,uint32(l4))
ea= *_i32(a,uint32(aU)+28)
if ea&32==0{ac=n
goto k
}
aV= *_i32(a,uint32(aU)+4)
if W&65535==0{goto az
}
ca=3
aW=W&ca
X=0
if uint32(ca)<=uint32(n-1){goto aA
}
cd=X
ce=X
aB:aZ=aV+ce*12+10
cf=cd
cg=aW
aC:ef=int32(*_u16(a,uint32(aZ)))
ch=1
ci=int32(uint32(ef^-1)>>5)&ch+cf
cj=cg-ch
if cj!=0{aZ=aZ+12
cf=ci
cg=cj
goto aC
}
ab=ci
r:eg=int32(*_u8(a,uint32(aV+n*12)+10))
if eg&32==0{goto aD
}
eh=int32(*_u16(a,uint32(aU)+36))
ac=eh+(W-ab)
k:ck=g+V
cl=l6+1+base.I32_extend16_s(ac)
a0= *_i32(a,uint32(b)+108)
ei= *_i32(a,uint32(b)+112)
if ei<=a0{goto aE
}
*_i32(a,uint32(b)+108)=a0+1
el= *_i32(a,uint32(b)+104)
y=el+a0*20
cm=0
*_i32(a,uint32(y)+16)=cm
*_i32(a,uint32(y)+12)=cm
*_i32(a,uint32(y)+8)=ck
*_i32(a,uint32(y)+4)=cl
*_i32(a,uint32(y))=82
aF:cn=V+1
if cn!=c{V=cn
goto ay
}
goto F
az:ab=0
goto r
aA:o=aV+46
cb=X
cc=X
aG:eb=int32(*_u16(a,uint32(o-36)))
Y= -1
Z=5
aa=1
ec=int32(*_u16(a,uint32(o-24)))
ed=int32(*_u16(a,uint32(o-12)))
ee=int32(*_u16(a,uint32(o)))
aX=int32(uint32(eb^Y)>>(uint(Z)%32))&aa+cb+int32(uint32(ec^Y)>>(uint(Z)%32))&aa+int32(uint32(ed^Y)>>(uint(Z)%32))&aa+int32(uint32(ee^Y)>>(uint(Z)%32))&aa
aY=cc+4
if n-aW!=aY{o=o+48
cb=aX
cc=aY
goto aG
}
if aW==0{ab=aX
goto r
}
cd=aX
ce=aY
goto aB
aD:ac=ab
goto k
aE:ej=Fn23055(m,b,82,cl,ck,0)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto aF
G:co=1
cp=c+a1+co
cq=l6+co
ad=a1
ae=0
aH:af= *_i32(a,uint32(l5+ae<<2))
p=base.I32_extend16_s(af)
if p<0{al=p
goto l
}
a2= *_i32(a,uint32(l4))
en= *_i32(a,uint32(a2)+28)
if en&32==0{al=p
goto l
}
a3= *_i32(a,uint32(a2)+4)
if af&65535==0{goto aI
}
cr=3
a4=af&cr
ag=0
if uint32(cr)<=uint32(p-1){goto aJ
}
cu=ag
cv=ag
aK:a7=a3+cv*12+10
cw=cu
cx=a4
aL:es=int32(*_u16(a,uint32(a7)))
cy=1
cz=int32(uint32(es^-1)>>5)&cy+cw
cA=cx-cy
if cA!=0{a7=a7+12
cw=cz
cx=cA
goto aL
}
ak=cz
s:et=int32(*_u8(a,uint32(a3+p*12)+10))
if et&32==0{goto aM
}
eu=int32(*_u16(a,uint32(a2)+36))
al=eu+(af-ak)
l:ev= *_i32(a,uint32(l3)+4)
f=int32(*_i16(a,uint32(ev+ae<<1)))
if f<0{ar=f
goto m
}
a8= *_i32(a,uint32(l3)+12)
ew= *_i32(a,uint32(a8)+28)
if ew&32==0{ar=f
goto m
}
a9= *_i32(a,uint32(a8)+4)
if f==0{goto aN
}
am=0
if 4<=uint32(f){goto aO
}
cD=am
cE=am
aP:cF=cD
bc=a9+cE*12+10
cG=f&3
aQ:eB=int32(*_u16(a,uint32(bc)))
cH=1
cI=int32(uint32(eB^-1)>>5)&cH+cF
cJ=cG-cH
if cJ!=0{cF=cI
bc=bc+12
cG=cJ
goto aQ
}
aq=cI
t:eC=int32(*_u8(a,uint32(a9+f*12)+10))
if eC&32==0{ar=aq
goto m
}
eD=int32(*_u16(a,uint32(a8)+36))
ar=eD+(f-aq)
m:cK=base.I32_extend16_s(al)+cq
eE=int32(*_u16(a,uint32(l2)+32))
if eE==f&65535{goto aR
}
bd=cq+base.I32_extend16_s(ar)
aS:eF= *_i32(a,uint32(b)+112)
if eF<=ad{goto aT
}
*_i32(a,uint32(b)+108)=ad+1
eI= *_i32(a,uint32(b)+104)
z=eI+ad*20
*_i32(a,uint32(z)+16)=0
*_i32(a,uint32(z)+12)=bd
*_i32(a,uint32(z)+8)=cp
*_i32(a,uint32(z)+4)=cK
*_i32(a,uint32(z))=53
aU:as= *_i32(a,uint32(b)+108)
if 0<as{goto aV
}
aW:cL=ae+1
if cL!=c{ad=as
ae=cL
goto aH
}
at=as
goto H
aI:ak=0
goto s
aJ:q=a3+46
cs=ag
ct=ag
aX:eo=int32(*_u16(a,uint32(q-36)))
ah= -1
ai=5
aj=1
ep=int32(*_u16(a,uint32(q-24)))
eq=int32(*_u16(a,uint32(q-12)))
er=int32(*_u16(a,uint32(q)))
a5=int32(uint32(eo^ah)>>(uint(ai)%32))&aj+cs+int32(uint32(ep^ah)>>(uint(ai)%32))&aj+int32(uint32(eq^ah)>>(uint(ai)%32))&aj+int32(uint32(er^ah)>>(uint(ai)%32))&aj
a6=ct+4
if p-a4!=a6{q=q+48
cs=a5
ct=a6
goto aX
}
if a4==0{ak=a5
goto s
}
cu=a5
cv=a6
goto aK
aM:al=ak
goto l
aN:aq=0
goto t
aO:cB=am
r=a9+46
cC=am
aY:ex=int32(*_u16(a,uint32(r-36)))
an= -1
ao=5
ap=1
ey=int32(*_u16(a,uint32(r-24)))
ez=int32(*_u16(a,uint32(r-12)))
eA=int32(*_u16(a,uint32(r)))
ba=int32(uint32(ex^an)>>(uint(ao)%32))&ap+cB+int32(uint32(ey^an)>>(uint(ao)%32))&ap+int32(uint32(ez^an)>>(uint(ao)%32))&ap+int32(uint32(eA^an)>>(uint(ao)%32))&ap
bb=cC+4
if f&32764!=bb{cB=ba
r=r+48
cC=bb
goto aY
}
if f&3==0{aq=ba
goto t
}
cD=ba
cE=bb
goto aP
aR:bd=l6
goto aS
aT:eG=Fn23055(m,b,53,cK,cp,bd)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto aU
aV:eJ= *_i32(a,uint32(b)+104)
eK=16
*_u16(a,uint32(eJ+as*20-18))=uint16(eK)
goto aW
I:cM=0
eM=Fn23055(m,b,9,cM,d,cM)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
goto d
J:cP=cO
goto K
L:eV=Fn23044(m,b,29,h,d,g,c)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto M
N:if g==0{goto b
}
bf=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(bf){goto b
}
eY=bf+1
*_u8(a,uint32(l0)+19)=uint8(eY)
*_i32(a,uint32(l0+bf<<2)+136)=g
goto b
e:cY=bj&255
bk= *_i32(a,uint32(b)+108)
fi= *_i32(a,uint32(b)+112)
if fi<=bk{goto aZ
}
*_i32(a,uint32(b)+108)=bk+1
fl= *_i32(a,uint32(b)+104)
B=fl+bk*20
cZ=0
*_i32(a,uint32(B)+16)=cZ
*_i32(a,uint32(B)+12)=cZ
*_i32(a,uint32(B)+8)=l7
*_i32(a,uint32(B)+4)=cY
*_i32(a,uint32(B))=160
goto g
f:if l7<=0{goto a0
}
cX= *_i32(a,uint32(l0)+120)
if cX!=0{goto a1
}
bi=l0
a2:ff=int32(*_u16(a,uint32(bi)+27))
fg=ff|2
*_u16(a,uint32(bi)+27)=uint16(fg)
fh=int32(*_u8(a,uint32(l4)+24))
bj=fh
goto e
O:e3=int32(*_u8(a,uint32(cR)+80))
if e3&8==0{goto a3
}
a4:e6=Fn23043(m,l0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8= *_i32(a,uint32(l0)+120)
av=e6
bg=e8
goto P
a3:e4=int32(*_u16(a,uint32(l0)+27))
e5=e4|128
*_u16(a,uint32(l0)+27)=uint16(e5)
goto a4
Q:bh=bg
goto R
a0:bj=0
goto e
a1:bi=cX
goto a2
aZ:fj=Fn23055(m,b,160,cY,l7,0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto g
S:Fn23618(m,aw,b,c1)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
fp= *_i32(a,uint32(b)+108)
ax=fp
goto T
U:c3=0
fs=Fn23055(m,b,124,h,c3,c3)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
return
}
func Fn29206(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var w,jE,e,aB,bL,q,j,k,jF,jG,bM,jH,eD,aC,bN,eE int32
var B,jI,i,aD,bO,eF,C,bP,jJ,jK,jL,jM,eG,jN,jO,d int32
var eH,eI,eJ,eK,eL,bQ,bR,eM,jP,bS,bT,D,jQ,jR,eN,bU int32
var eO,l,p,jS,jT,eP,bV,jU,h,bW,eQ,eR,eS,P,bX,bY int32
var eT,jV,aE,eU,f,eV,eW,g,eX,eY,eZ,c,e0,jW,jX,jY int32
var jZ,bZ,b0,aF,e1,b1,Q,b2,e2,e3,aG,b3,e4,e5,aH,b4 int32
var b5,b6,e6,b7,b8,aI,e7,b9,R,ca,e8,e9,aJ,cb,fa,fb int32
var aK,cc,cd,ce,fc,cf,cg,aL,ch,ci,cj,fd,fe,aM,ck,aN int32
var aO,S,ff,T,fg,fh,aP,cl,cm,cn,co,cp,cq,fi,fj,U int32
var cr,aQ,cs,fk,fl,fm,aR,ct,cu,aS,cv,fn,aT,cw,fo,cx int32
var cy,fp,fq,aU,cz,aV,aW,V,fr,W,fs,ft,aX,cA,cB,cC int32
var cD,cE,cF,fu,fv,X,cG,aY,cH,fw,fx,fy,aZ,cI,cJ,a0 int32
var cK,fz,a1,cL,fA,fB,a2,j0,fC,j1,fD,j2,cM,fE,fF,fG int32
var fH,cN,cO,cP,fI,fJ,fK,fL,E,cQ,fM,fN,fO,fP,x,fQ int32
var j3,j4,j5,Y,cR,fR,fS,cS,j6,j7,cT,a3,u,fT,fU,cU int32
var cV,fV,fW,cW,cX,a4,a5,fX,fY,j8,a6,fZ,a7,j9,Z,f0 int32
var F,a8,f1,ka,a9,f2,ba,kb,aa,f3,G,bb,f4,bc,kc,kd int32
var ke,kf,kg,kh,bd,ab,ki,kj,kk,f5,kl,km,kn,ac,f6,y int32
var s,t,ko,n,f7,f8,cY,f9,ga,gb,cZ,gc,H,c0,gd,c1 int32
var ge,c2,gf,gg,kp,kq,kr,ks,kt,ku,kv,kw,c3,gh,c4,v int32
var ad,gi,c5,be,c6,gj,c7,gk,gl,gm,gn,c8,gp,c9,da,gq int32
var db,kx,gr,dc,gs,gt,gu,dd,gv,gw,de,df,gx,gy,gz,gA int32
var gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL,gM,dg,ky,kz,gN int32
var bf,bg,kA,gO,gP,bh,dh,kB,gQ,kC,gR,kD,gS,kE,gT,gU int32
var gV,gW,di,dj,dk,bi,dl,dm,kF,gX,gY,gZ,g0,I,kG,g1 int32
var dn,kH,kI,g2,do,bj,bk,bl,g3,ae,bm,kJ,dp,z,bn,dq int32
var kK,af,kL,g4,kM,dr,bo,g5,g6,g7,ds,dt,du,dv,dw,dx int32
var dy,dz,kN,kO,g8,g9,dA,ha,hb,hc,hd,he,hf,hg,dB,dC int32
var dD,dE,dF,bp,hh,ag,bq,kP,dG,br,dH,dI,dJ,dK,dL,dM int32
var kQ,ah,kR,hi,hj,kS,dN,bs,hk,hl,hm,hn,dO,dP,dQ,dR int32
var dS,dT,dU,dV,kT,kU,ho,hp,hq,bt,hr,kV,kW,ai,aj,bu int32
var ak,al,am,an,kX,ao,hs,b,r,kY,kZ,ht,hu,hv,k0,k1 int32
var k2,k3,k4,k5,k6,k7,dW,hw,hx,hy,hz,hA,hB,hC,ap,dX int32
var hD,o,A,dY,hE,hF,dZ,hG,hH,d0,hI,k8,k9,hJ,hK,la int32
var hL,hM,hN,hO,d1,hP,hQ,d2,hR,lb,lc,hS,hT,hU,hV,J int32
var aq,d3,ar,bv,d4,bw,as,ld,hW,hX,d5,hY,hZ,d6,h0,le int32
var lf,h1,h2,h3,h4,h5,h6,lg,lh,h7,h8,h9,li,lj,lk,ll int32
var lm,ln,lo,lp,d7,ia,at,ib,d8,bx,d9,ic,ea,id,ie,ig int32
var ih,eb,ii,ec,ed,ij,ee,lq,ik,ef,il,im,in,eg,io,ip int32
var eh,ei,iq,ir,is,it,iu,iv,iw,ix,iy,iz,iA,iB,iC,iD int32
var iE,iF,iG,iH,lr,iI,iJ,ls,iK,iL,lt,lu,iM,lv,iN,iO int32
var lw,iP,iQ,lx,iR,ly,iS,iT,lz,lA,iU,iV,lB,iW,iX,lC int32
var lD,iY,by,lE,au,lF,av,lG,ej,ek,iZ,lH,lI,lJ,el,em int32
var i0,lK,i1,lL,lM,i2 int32
var en,i3,lN,i4,lO,bz,bA,lP,lQ,lR,lS,eo,lT,lU,ep,lV float64
var lW,bB,bC,lX,lY,lZ,l8,eq,l9,ma,er,mb,mc,md,me,mf float64
var mg,aw,K,es,bD,i5,ax,L,et,bE,i6,mh,mi,mj,mk,ml float64
var mm,mn,mo,mp,mq,mr,ms,mt,mu,mv,mw,mx,my,mz,mA,mB float64
var mC,mD,mE,mF,mG,mH,mI,mJ,mK,mL,mM,i7,i8,mN,mO,i9 float64
var mP,mQ,mR,ja,bF float64
var jb,N,jc,jd,je,eu,jf,jg,jh,ev,ji,jj,ew,bG,jk,jl int64
var ex,bH,jm,jn,bI,mS,jo,jp,ey,ay,jq,bJ,jr,az,ez,bK int64
var aA,eA,js,jt,ju,O,jv,jw,jx,eB,jy,jz,jA,eC,jB,jC int64
var jD int64
_,_,_,_,_=kJ,kL,kP,kR,lE
w=0
jE=m.G0
e=jE-48
m.G0=e
aB= *_i32(a,uint32(l0)+uint32(_consts[74]))
bL= *_i32(a,uint32(l0)+uint32(_consts[75]))
q= *_i32(a,uint32(bL)+32)
j= *_i32(a,uint32(bL)+24)
k= *_i32(a,uint32(bL)+16)
jF= *_i32(a,uint32(l0)+uint32(_consts[76]))
jG= *_i32(a,uint32(l0)+uint32(_consts[77]))
bM= *_i32(a,uint32(jG)+72)
jH= *_i32(a,uint32(l0)+uint32(_consts[78]))
eD= *_i32(a,uint32(l0)+uint32(_consts[79]))
*_u8(a,uint32(e)+47)=uint8(w)
en= *_f64(a,uint32(jH<<3)+uint32(_consts[80]))
aC= *_i32(a,uint32(l0)+uint32(_consts[75]))
bN=l2+l3<<2
eE= *_i32(a,uint32(bN))
B=e+47
jI=m.G0
i=jI-80
m.G0=i
aD= *_i32(a,uint32(aC)+72)
bO= *_i32(a,uint32(eE)+68)
eF=12
C= *_i32(a,uint32(aC)+68)
bP=Fn26174(m,aC,bM,eF,C)
a=m.M
jJ=Fn26174(m,eE,bM,eF,bO)
a=m.M
if bP|jJ<w{goto H
}
jL=Fn26178(m,aC,bM,jF,aD)
a=m.M
if jL==0{goto I
}
eG= *_i32(a,uint32(C)+12)
jN= *_i32(a,uint32(eG)+8)
jO= *_i32(a,uint32(eG)+4)
d=Fn26111(m,8,24)
a=m.M
if d!=0{goto J
}
K:jR=1
*_u8(a,uint32(B))=uint8(jR)
ac=w
c:m.G0=i+80
if ac!=0{goto L
}
lL=int32(*_u8(a,uint32(e)+47))
if lL!=1{goto k
}
Fn26098(m,l1,2,8556464,0)
a=m.M
lM=m.ExcPending
if lM!=0{goto l
}
k:m.G0=e+48
return
H:jK=1
*_u8(a,uint32(B))=uint8(jK)
ac=w
goto c
I:jM=1
*_u8(a,uint32(B))=uint8(jM)
ac=w
goto c
M:eN= *_i32(a,uint32(d)+20)
bU=eN<<4
eO=D+bU
l=eO+16
*_i32(a,uint32(d)+4)=l
p=l+bQ<<3
*_i32(a,uint32(d)+8)=p
if 2<=uint32(bP){goto N
}
h=w
bW=w
O:eQ=bU+D
eR=D+(bQ<<3+bU)
eS=eR+16
P=bP
m:if P<2{goto P
}
bX=0
bY=P-1
eT=bY<<4
jV= *_i32(a,uint32(C)+12)
aE=eT+jV
eU= *_i32(a,uint32(aE)+8)
f=eU>>3
if bX<f{goto Q
}
eV=bX
R:eW= *_i32(a,uint32(aE)+4)
g=eW>>3
eX=0
if eX<g{goto S
}
eY=eX
T:eZ=3
c= *_i32(a,uint32(d)+20)
e0=c<<(uint(eZ)%32)
jW= *_i32(a,uint32(bO)+12)
jX= *_i32(a,uint32(jW+eT))
jY= *_i32(a,uint32(aE))
jZ= *_i32(a,uint32(aE)+12)
bZ=l
b0=p
aF=bX
U:if eV!=aF{goto V
}
e1=0
if e1<f{goto W
}
b1=e1
X:Q=l-16
b2=b1
Y:if b2!=0{goto Z
}
e2=3
e3=g<<(uint(e2)%32)
aG=0
b3=l+e3
aa:if aG==b1{goto ab
}
lN= *_f64(a,uint32(l+c*aG<<3+e3-8))
aI=0
ac:if aI==16{goto ad
}
*_f64(a,uint32(aI+b3))=lN
aI=aI+8
goto ac
J:eH=3
eI=jN>>(uint(eH)%32)
*_i32(a,uint32(d)+16)=eI
eJ=jO>>(uint(eH)%32)
*_i32(a,uint32(d)+12)=eJ
eK=4
eL=eJ+eK
*_i32(a,uint32(d)+20)=eL
bQ=(eI+eK)*eL
bR=bQ<<1
eM=8
if bR!=0{goto ae
}
af:bS=bR*eM
bT=Fn26112(m,bS)
a=m.M
if bT==0{goto n
}
if bS!=0{goto ag
}
ah:D=bT
ai: *_i32(a,uint32(d))=D
if D!=0{goto M
}
if d!=0{goto aj
}
ak:goto K
n:D=0
goto ai
ae:jP=base.I32_div_u_s(int32(2147418101),bR)
if uint32(jP)<uint32(eM){goto n
}
goto af
ag:base.MemoryFill(m,bT,int32(0),bS)
goto ah
aj:jQ= *_i32(a,uint32(d-4))
Fn38023(m,jQ)
a=m.M
goto ak
al:km=1
*_u8(a,uint32(B))=uint8(km)
kn= *_i32(a,uint32(d))
Fn26114(m,kn)
a=m.M
Fn26114(m,d)
a=m.M
ac=0
goto c
o:kl= *_i32(a,uint32(d))
Fn26114(m,kl)
a=m.M
Fn26114(m,d)
a=m.M
ac=f5
goto c
P:if bW!=0{goto am
}
an:j5= *_i32(a,uint32(aD)+4)
Y=Fn26111(m,8,j5<<5)
a=m.M
if Y==0{goto al
}
cR=0
fR= *_i32(a,uint32(aD)+4)
if cR<fR{goto ao
}
fS=cR
ap:cS= *_i32(a,uint32(d)+20)
j6= *_i32(a,uint32(d)+16)
j7= *_i32(a,uint32(d)+12)
cT=fS
a3=aD+12
u=cR
aq:if cT!=0{goto ar
}
ki=Fn29184(m,Y,u,2,l4,1,B)
a=m.M
kj=m.ExcPending
if kj!=0{goto l
}
if Y!=0{goto as
}
at:f5=ki
goto o
au:j3=1
*_u8(a,uint32(B))=uint8(j3)
f5=0
goto o
N:jS= *_i32(a,uint32(C)+12)
jT= *_i32(a,uint32(jS)+24)
eP=3
bV=Fn26111(m,8,eN*(int32(uint32(jT)>>(uint(eP)%32))+4)<<(uint(eP)%32))
a=m.M
if bV==0{goto au
}
jU= *_i32(a,uint32(d)+20)
h=bV+jU<<4
bW=bV
goto O
Q:eV=f
goto R
S:eY=g
goto T
av:if j1>>(uint(fD)%32)<=a2{P=bY
goto m
}
cQ=0
if cQ<cM{goto aw
}
fM=cQ
ax:fN=3
fO=ch*f<<4
fP=ch*(a2-1)<<(uint(fN)%32)
x=cQ
ay:if fM<<(uint(fN)%32)==x{goto az
}
fQ=16
mf= *_f64(a,uint32(x+(eQ+fP)+fQ))
*_f64(a,uint32(eQ+fO+x+fQ))=mf
mg= *_f64(a,uint32(x+(eS+fP)))
*_f64(a,uint32(x+(eS+fO)))=mg
x=x+8
goto ay
p:goto av
V:E=0
aA:if E!=eY<<(uint(eZ)%32){goto aB
}
bZ=bZ+e0
b0=b0+e0
aF=aF+1
goto U
aC:e7=0
if e7<f{goto aD
}
b9=e7
aE:R=p-16
ca=b9
aF:if ca!=0{goto aG
}
e8=3
e9=g<<(uint(e8)%32)
aJ=0
cb=p+e9
aH:if aJ==b9{goto aI
}
lO= *_f64(a,uint32(p+c*aJ<<3+e9-8))
aL=0
aJ:if aL==16{goto aK
}
*_f64(a,uint32(aL+cb))=lO
aL=aL+8
goto aJ
W:b1=f
goto X
Z:i3= *_f64(a,uint32(Q+16))
*_f64(a,uint32(Q+8))=i3
*_f64(a,uint32(Q))=i3
Q=Q+c<<3
b2=b2-1
goto Y
ab:e4=3
e5=16
aH=g<<(uint(e4)%32)+32
b4=2
b5=l-c<<4-e5
aL:if b4==0{goto aM
}
if aH!=0{goto aN
}
aO:b4=b4-1
b5=b5+c<<(uint(e4)%32)
goto aL
aM:b6=3
e6=16
b7=2
b8=f*c<<(uint(b6)%32)+l-e6
aP:if b7==0{goto aC
}
if aH!=0{goto aQ
}
aR:b7=b7-1
b8=b8+c<<(uint(b6)%32)
goto aP
aQ:base.MemoryCopy(m,b8,l+c*(f-1)<<(uint(b6)%32)-e6,aH)
goto aR
aN:base.MemoryCopy(m,b5,l-e5,aH)
goto aO
ad:aG=aG+1
b3=b3+c<<(uint(e2)%32)
goto aa
aS:ch= *_i32(a,uint32(d)+20)
ci=0
if ci<f{goto aT
}
cj=ci
aU:fd=0
if fd<g{goto aV
}
fe=fd
aW:aM=ci
ck=l
aX:if base.B2i32(aM==cj)==0{goto aY
}
fh=4
aP=g<<(uint(fh)%32)
cl=2
cm=h-c<<(uint(fh)%32)
aZ:if cl==0{goto a0
}
if aP!=0{goto a1
}
a2:cl=cl-1
cm=cm+c<<3
goto aZ
aD:b9=f
goto aE
aG:i4= *_f64(a,uint32(R+16))
*_f64(a,uint32(R+8))=i4
*_f64(a,uint32(R))=i4
R=R+c<<3
ca=ca-1
goto aF
aI:fa=3
fb=16
aK=g<<(uint(fa)%32)+32
cc=2
cd=p-c<<4-fb
a3:if cc==0{goto a4
}
if aK!=0{goto a5
}
a6:cc=cc-1
cd=cd+c<<(uint(fa)%32)
goto a3
a4:ce=3
fc=16
cf=2
cg=f*c<<(uint(ce)%32)+p-fc
a7:if cf==0{goto aS
}
if aK!=0{goto a8
}
a9:cf=cf-1
cg=cg+c<<(uint(ce)%32)
goto a7
a8:base.MemoryCopy(m,cg,p+c*(f-1)<<(uint(ce)%32)-fc,aK)
goto a9
a5:base.MemoryCopy(m,cd,p-fb,aK)
goto a6
aK:aJ=aJ+1
cb=cb+c<<(uint(e8)%32)
goto aH
ba:cx=0
if cx<f{goto bb
}
cy=cx
bc:fp=0
if fp<g{goto bd
}
fq=fp
be:aU=cx
cz=p
bf:if base.B2i32(aU==cy)==0{goto bg
}
ft=4
aX=g<<(uint(ft)%32)
cA=2
cB=h-c<<(uint(ft)%32)
bh:if cA==0{goto bi
}
if aX!=0{goto bj
}
bk:cA=cA-1
cB=cB+c<<3
goto bh
aT:cj=f
goto aU
aV:fe=g
goto aW
aY:aN=0
aO=ck
bl:if aN==fe{aM=aM+1
ck=ck+c<<3
goto aX
}
S= -16
bz=float64(0)
bm:if S!=16{lR= *_f64(a,uint32(S+aO))
lS= *_f64(a,uint32(S)+uint32(_consts[81]))
S=S+8
bz=base.F64_add(base.F64_mul(lR,lS),bz)
goto bm
}
ff=h+c*aM<<3+aN<<4
*_f64(a,uint32(ff))=base.F64_add(bz,bz)
T=32
bA=float64(0)
bn:if T!=64{lP= *_f64(a,uint32(T+aO-40))
lQ= *_f64(a,uint32(T)+uint32(_consts[82]))
T=T+8
bA=base.F64_add(base.F64_mul(lP,lQ),bA)
goto bn
}
fg=8
*_f64(a,uint32(ff+fg))=base.F64_add(bA,bA)
aN=aN+1
aO=aO+fg
goto bl
a0:cn=3
co=2
cp=h+f*c<<(uint(cn)%32)
bo:if co==0{goto bp
}
if aP!=0{goto bq
}
br:co=co-1
cp=cp+c<<(uint(cn)%32)
goto bo
bs:cr=h-U
aQ=cq
cs=h-c<<4
bt:if aQ!=cj{goto bu
}
goto ba
bp:cq=0
fi=g<<1
if cq<fi{goto bv
}
fj=cq
bw:U=c<<3
goto bs
bv:fj=fi
goto bw
bq:base.MemoryCopy(m,cp,h+(f-1)*c<<(uint(cn)%32),aP)
goto br
bx:cr=cr+U
aQ=aQ+1
cs=U+cs
goto bt
bu:fk=1
fl=aQ<<(uint(fk)%32)
fm=3
aR=0
ct=cr
cu=cs
by:if aR==fj{goto bx
}
aS= -32
cv=cu
eo=float64(0)
bz:if aS!=0{goto bA
}
fn=aR<<3
*_f64(a,uint32(l+fl*c<<(uint(fm)%32)+fn))=eo
aT=32
cw=ct
ep=float64(0)
bB:if aT==64{goto bC
}
lV= *_f64(a,uint32(cw))
lW= *_f64(a,uint32(aT)+uint32(_consts[82]))
aT=aT+8
cw=U+cw
ep=base.F64_add(base.F64_mul(lV,lW),ep)
goto bB
bA:lT= *_f64(a,uint32(cv))
lU= *_f64(a,uint32(aS)+uint32(_consts[83]))
aS=aS+8
cv=U+cv
eo=base.F64_add(base.F64_mul(lT,lU),eo)
goto bz
bC: *_f64(a,uint32(fn+(l+(fl|fk)*c<<(uint(fm)%32))))=ep
fo=8
aR=aR+1
ct=ct+fo
cu=cu+fo
goto by
a1:base.MemoryCopy(m,cm,h,aP)
goto a2
bD:fB=1
a2=f<<(uint(fB)%32)
j0= *_i32(a,uint32(C)+12)
fC=j0+P<<4
j1= *_i32(a,uint32(fC-24))
fD=3
j2= *_i32(a,uint32(fC-28))
cM=j2>>(uint(fD)%32)
if cM<=g<<(uint(fB)%32){goto p
}
fE=0
if fE<a2{goto bE
}
fF=fE
bF:fG=ch<<3
fH=g<<4
cN=eO
cO=eR
cP=fF
bG:if cP==0{goto p
}
fI=cN+fH
fJ=16
fK=8
md= *_f64(a,uint32(fI+fK))
*_f64(a,uint32(fI+fJ))=md
fL=cO+fH
me= *_f64(a,uint32(fL+fK))
*_f64(a,uint32(fL+fJ))=me
cN=cN+fG
cO=cO+fG
cP=cP-1
goto bG
bb:cy=f
goto bc
bd:fq=g
goto be
bg:aV=0
aW=cz
bH:if aV==fq{aU=aU+1
cz=cz+c<<3
goto bf
}
V= -16
bB=float64(0)
bI:if V!=16{lZ= *_f64(a,uint32(V+aW))
l8= *_f64(a,uint32(V)+uint32(_consts[81]))
V=V+8
bB=base.F64_add(base.F64_mul(lZ,l8),bB)
goto bI
}
fr=h+c*aU<<3+aV<<4
*_f64(a,uint32(fr))=base.F64_add(bB,bB)
W=32
bC=float64(0)
bJ:if W!=64{lX= *_f64(a,uint32(W+aW-40))
lY= *_f64(a,uint32(W)+uint32(_consts[82]))
W=W+8
bC=base.F64_add(base.F64_mul(lX,lY),bC)
goto bJ
}
fs=8
*_f64(a,uint32(fr+fs))=base.F64_add(bC,bC)
aV=aV+1
aW=aW+fs
goto bH
bi:cC=3
cD=2
cE=h+f*c<<(uint(cC)%32)
bK:if cD==0{goto bL
}
if aX!=0{goto bM
}
bN:cD=cD-1
cE=cE+c<<(uint(cC)%32)
goto bK
bO:cG=h-X
aY=cF
cH=h-c<<4
bP:if aY!=cy{goto bQ
}
goto bD
bL:cF=0
fu=g<<1
if cF<fu{goto bR
}
fv=cF
bS:X=c<<3
goto bO
bR:fv=fu
goto bS
bM:base.MemoryCopy(m,cE,h+(f-1)*c<<(uint(cC)%32),aX)
goto bN
bT:cG=cG+X
aY=aY+1
cH=X+cH
goto bP
bQ:fw=1
fx=aY<<(uint(fw)%32)
fy=3
aZ=0
cI=cG
cJ=cH
bU:if aZ==fv{goto bT
}
a0= -32
cK=cJ
eq=float64(0)
bV:if a0!=0{goto bW
}
fz=aZ<<3
*_f64(a,uint32(p+fx*c<<(uint(fy)%32)+fz))=eq
a1=32
cL=cI
er=float64(0)
bX:if a1==64{goto bY
}
mb= *_f64(a,uint32(cL))
mc= *_f64(a,uint32(a1)+uint32(_consts[82]))
a1=a1+8
cL=X+cL
er=base.F64_add(base.F64_mul(mb,mc),er)
goto bX
bW:l9= *_f64(a,uint32(cK))
ma= *_f64(a,uint32(a0)+uint32(_consts[83]))
a0=a0+8
cK=X+cK
eq=base.F64_add(base.F64_mul(l9,ma),eq)
goto bV
bY: *_f64(a,uint32(fz+(p+(fx|fw)*c<<(uint(fy)%32))))=er
fA=8
aZ=aZ+1
cI=cI+fA
cJ=cJ+fA
goto bU
bj:base.MemoryCopy(m,cB,h,aX)
goto bk
bE:fF=a2
goto bF
aB:Fn29192(m,jY,jX,E,aF<<3,eW,eU,jZ,bZ+E,b0+E)
a=m.M
E=E+8
goto aA
aw:fM=cM
goto ax
az:P=bY
goto m
am:j4= *_i32(a,uint32(bW-4))
Fn38023(m,j4)
a=m.M
goto an
ao:fS=fR
goto ap
ar:fT= *_i32(a,uint32(a3-4))
fU=3
cU=fT-fU
cV=cU>>(uint(fU)%32)
if cV<=0{ab=u
goto b
}
if j7<=cV+2{ab=u
goto b
}
fV= *_i32(a,uint32(a3))
fW=3
cW=fV-fW
cX=cW>>(uint(fW)%32)
if cX<=0{ab=u
goto b
}
if j6<=cX+2{ab=u
goto b
}
aw=base.F64_mul(base.F64_convert_i32_u(cU&7),float64(0.125))
a4=i+48
K=base.F64_mul(aw,aw)
es=float64(-0.5)
bD=base.F64_mul(aw,K)
i5=float64(0.5)
*_f64(a,uint32(a4)+24)=base.F64_add(base.F64_mul(K,es),base.F64_mul(bD,i5))
*_f64(a,uint32(a4)+16)=base.F64_add(base.F64_mul(bD,float64(-1.5)),base.F64_add(base.F64_mul(aw,i5),base.F64_add(K,K)))
*_f64(a,uint32(a4)+8)=base.F64_add(base.F64_mul(bD,float64(1.5)),base.F64_add(base.F64_mul(K,float64(-2.5)),float64(1)))
*_f64(a,uint32(a4))=base.F64_add(base.F64_mul(bD,es),base.F64_add(base.F64_mul(aw,es),K))
ax=base.F64_mul(base.F64_convert_i32_u(cW&7),float64(0.125))
a5=i+16
L=base.F64_mul(ax,ax)
et=float64(-0.5)
bE=base.F64_mul(ax,L)
i6=float64(0.5)
*_f64(a,uint32(a5)+24)=base.F64_add(base.F64_mul(L,et),base.F64_mul(bE,i6))
*_f64(a,uint32(a5)+16)=base.F64_add(base.F64_mul(bE,float64(-1.5)),base.F64_add(base.F64_mul(ax,i6),base.F64_add(L,L)))
*_f64(a,uint32(a5)+8)=base.F64_add(base.F64_mul(bE,float64(1.5)),base.F64_add(base.F64_mul(L,float64(-2.5)),float64(1)))
*_f64(a,uint32(a5))=base.F64_add(base.F64_mul(bE,et),base.F64_add(base.F64_mul(ax,et),L))
fX=3
fY=(cX*cS+cV)<<(uint(fX)%32)
j8= *_i32(a,uint32(d)+4)
a6=i+48
fZ=16
a7=i+fZ
j9=m.G0
Z=j9-32
f0=cS<<(uint(fX)%32)
mh= *_f64(a,uint32(a6)+24)
mi= *_f64(a,uint32(a6)+16)
mj= *_f64(a,uint32(a6)+8)
mk= *_f64(a,uint32(a6))
F=fY+j8-f0+fZ
a8=0
bZ:if a8==32{goto b0
}
mt= *_f64(a,uint32(F))
f1=8
mu= *_f64(a,uint32(F-f1))
mv= *_f64(a,uint32(F-24))
mw= *_f64(a,uint32(F-16))
*_f64(a,uint32(a8+Z))=base.F64_add(base.F64_mul(mh,mt),base.F64_add(base.F64_mul(mi,mu),base.F64_add(base.F64_mul(mk,mv),base.F64_mul(mj,mw))))
F=f0+F
a8=a8+f1
goto bZ
b:cT=cT-1
a3=a3+8
u=ab
goto aq
b1: *_f64(a,uint32(i)+8)=base.F64_add(base.F64_mul(ml,mm),base.F64_add(base.F64_mul(mn,mo),base.F64_add(base.F64_mul(mp,mq),base.F64_mul(mr,ms))))
ka= *_i32(a,uint32(d)+8)
a9=i+48
f2=16
ba=i+f2
kb=m.G0
aa=kb-32
f3=cS<<3
mx= *_f64(a,uint32(a9)+24)
my= *_f64(a,uint32(a9)+16)
mz= *_f64(a,uint32(a9)+8)
mA= *_f64(a,uint32(a9))
G=ka+fY-f3+f2
bb=0
b2:if bb==32{goto b3
}
mJ= *_f64(a,uint32(G))
f4=8
mK= *_f64(a,uint32(G-f4))
mL= *_f64(a,uint32(G-24))
mM= *_f64(a,uint32(G-16))
*_f64(a,uint32(bb+aa))=base.F64_add(base.F64_mul(mx,mJ),base.F64_add(base.F64_mul(my,mK),base.F64_add(base.F64_mul(mA,mL),base.F64_mul(mz,mM))))
G=f3+G
bb=bb+f4
goto b2
b0:ml= *_f64(a,uint32(a7)+24)
mm= *_f64(a,uint32(Z)+24)
mn= *_f64(a,uint32(a7)+16)
mo= *_f64(a,uint32(Z)+16)
mp= *_f64(a,uint32(a7))
mq= *_f64(a,uint32(Z))
mr= *_f64(a,uint32(a7)+8)
ms= *_f64(a,uint32(Z)+8)
goto b1
b4: *_f64(a,uint32(i))=base.F64_add(base.F64_mul(mB,mC),base.F64_add(base.F64_mul(mD,mE),base.F64_add(base.F64_mul(mF,mG),base.F64_mul(mH,mI))))
bc= *_i32(a,uint32(C)+12)
kc= *_i32(a,uint32(bc))
kd= *_i32(a,uint32(bO)+12)
ke= *_i32(a,uint32(kd))
kf= *_i32(a,uint32(bc)+4)
kg= *_i32(a,uint32(bc)+8)
kh= *_i32(a,uint32(bc)+12)
Fn29192(m,kc,ke,cU,cW,kf,kg,kh,i+8,i)
a=m.M
bd=Y+u<<5
i7=base.F64_convert_i32_s(fV)
*_f64(a,uint32(bd)+8)=i7
i8=base.F64_convert_i32_s(fT)
*_f64(a,uint32(bd))=i8
mN= *_f64(a,uint32(i)+8)
*_f64(a,uint32(bd)+16)=base.F64_add(mN,i8)
mO= *_f64(a,uint32(i))
*_f64(a,uint32(bd)+24)=base.F64_add(mO,i7)
ab=u+1
goto b
b3:mB= *_f64(a,uint32(ba)+24)
mC= *_f64(a,uint32(aa)+24)
mD= *_f64(a,uint32(ba)+16)
mE= *_f64(a,uint32(aa)+16)
mF= *_f64(a,uint32(ba))
mG= *_f64(a,uint32(aa))
mH= *_f64(a,uint32(ba)+8)
mI= *_f64(a,uint32(aa)+8)
goto b4
l:return
as:kk= *_i32(a,uint32(Y-4))
Fn38023(m,kk)
a=m.M
goto at
L:f6=l3*36
if eD!=0{goto b5
}
y=25382872
b6:s=1
i9=en
a:if s&1==0{goto k
}
t=0
ko= *_i32(a,uint32(l4)+52)
if ko==t{s=t
goto a
}
n=e+8
f7= -4096
mP= *_f64(a,uint32(l4)+8)
f8=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_mul(mP,float64(64)),float64(0.5))))
if f8<=f7{goto b7
}
cY=f8
b8:if 4096<=cY{goto b9
}
f9=cY
ca: *_i32(a,uint32(n)+4)=f9<<10
ga= -4096
mQ= *_f64(a,uint32(l4))
gb=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_mul(mQ,float64(64)),float64(0.5))))
if gb<=ga{goto cb
}
cZ=gb
cc:if 4096<=cZ{goto cd
}
gc=cZ
ce: *_i32(a,uint32(n))=gc<<10
i2=16
H=0
c0=e+i2
cf:if H!=32{goto cg
}
gg= *_i32(a,uint32(n)+20)
if gg!=65536{goto d
}
kp= *_i32(a,uint32(n)+16)
if kp!=0{goto d
}
kq= *_i32(a,uint32(n)+8)
if kq!=65536{goto d
}
kr= *_i32(a,uint32(n)+12)
if kr!=0{goto d
}
ks= *_i32(a,uint32(n)+4)
if ks!=0{c3=1
goto g
}
kt= *_i32(a,uint32(n))
gh=base.B2i32(kt!=0)
ch:c4=0
*_u8(a,uint32(n)+33)=uint8(c4)
*_u8(a,uint32(n)+32)=uint8(gh)
v=e+8
ad= *_i32(a,uint32(v)+8)
if ad<=c4{dg=c4
goto q
}
gi=32768
if uint32(ad)<=uint32(gi){goto ci
}
c5=ad
cj:be= *_i32(a,uint32(v)+12)
c6=base.I32_clz(ad)
gj=int32(-2147483648)>>(uint(c6)%32)+ad
c7=c6^31
if 9<=uint32(c7){goto ck
}
gm=gj<<(uint(8-c7)%32)
cl:jb=1
N=base.I64_extend_i32_u(c7+14)
jc=int64(uint64(jb<<(uint(N)%64))>>(uint(jb)%64))
gn= -32768
if be<=gn{goto cm
}
c8=be
cn:gp=98303
if uint32(gp)<=uint32(c5){goto co
}
c9=c5
cp:jd=int64(*_i32(a,uint32(v)+16))
je=int64(*_i16(a,uint32(gm<<1)+uint32(_consts[84])))
eu=jd*je<<16
if eu<0{goto cq
}
jf=int64(uint64(jc+eu)>>(uint(N)%64))
cr:da=base.I32_wrap_i64(jf)
gq= -32768
jg=1
jh=int64(uint64(jg<<(uint(N)%64))>>(uint(jg)%64))
if gq<da{goto cs
}
db=gq
ct:kx= *_i32(a,uint32(v)+20)
ev=je*base.I64_extend_i32_s(be)*jd
if ev<0{goto cu
}
ji=int64(uint64(jh+ev)>>(uint(N)%64))
cv:gr=kx-base.I32_wrap_i64(ji)
if gr<=32768{goto cw
}
dc=gr
cx:gs=base.I32_extend16_s(c9)
if c9&32768!=0{goto cy
}
gt=int32(uint32(gs+32)>>6)
cz:gu=32767
if c8<32767{goto cA
}
dd=gu
cB:gv=gt<<6
*_u16(a,uint32(v)+24)=uint16(gv)
if be<0{goto cC
}
gw=int32(uint32(dd+32)>>6)
cD:if db<gu{goto cE
}
de=32767
cF:if dc<98303{goto cG
}
df=98303
cH:gx=gw<<6
*_u16(a,uint32(v)+26)=uint16(gx)
if da<0{goto cI
}
gy=int32(uint32(de+32)>>6)
cJ:gz=gy<<6
*_u16(a,uint32(v)+28)=uint16(gz)
gA=base.I32_extend16_s(df)
if df&32768!=0{goto cK
}
gB=int32(uint32(gA+32)>>6)
cL:gC=gB<<6
*_u16(a,uint32(v)+30)=uint16(gC)
gD=base.I32_extend16_s(gx)
gE=31
gF=gD>>(uint(gE)%32)
gG=base.I32_extend16_s(gv)
gH=gG>>(uint(gE)%32)
if uint32((gD^gF-gF)*7+(gG^gH-gH)<<2)<=65535{goto cM
}
cN:dg=0
q:if dg==0{s=t
goto a
}
ky=int32(*_u8(a,uint32(e)+40))
if uint32(ky)<2{s=t
goto a
}
kz= *_i32(a,uint32(l4)+48)
gN= *_i32(a,uint32(l4)+52)
bf=0
bg=l7*l6
kA=base.B2i32(bg==bf)
if kA==bf{goto cO
}
cP:gO=0
if gO<gN{goto cQ
}
gP=gO
cR:bh=kz
dh=gP
cS:if dh!=0{goto cT
}
gT=0
if gT<l7{goto cU
}
gU=gT
cV:gV=0
if gV<l6{goto cW
}
gW=gV
cX:di=l5
dj=0
dk=bf
cY:if dk!=gU{goto cZ
}
if 48<=dj{goto r
}
if bg==bf{goto r
}
base.MemoryFill(m,l5,int32(1),bg)
r:gZ= *_i32(a,uint32(bN))
g0= *_i32(a,uint32(gZ)+40)
I= *_i32(a,uint32(gZ)+32)
kG= *_i32(a,uint32(l0)+uint32(_consts[75]))
g1= *_i32(a,uint32(kG)+40)
jj=0
dn=0
kH= *_i32(a,uint32(l0)+uint32(_consts[85]))
kI= *_i32(a,uint32(kH)+140)
if int32(uint32(kI)>>3)&1==dn{goto c0
}
hb=6
hc=q<<(uint(hb)%32)
hd=I<<(uint(hb)%32)
he=1
hf=g1<<(uint(he)%32)
hg=g0<<(uint(he)%32)
dB=l5
dC=hg
dD=hf
dE=hf
dF=hg
bp=dn
ex=jj
c1:if j<=bp{bI=ex
goto s
}
hh=j-bp
if j<hh{goto c2
}
ag=hh
c3:bq=32
kP=base.B2i32(ag<bq)
if ag<bq{goto c4
}
dG=bq
c5:br=k
dH=dD
dI=0
dJ=dB
bH=ex
dK=dF
dL=dE
dM=dC
c6:if k<=dI{goto c7
}
kQ=int32(*_u8(a,uint32(dJ)))
if kQ!=0{goto c8
}
jn=bH
c9:bt= -64
hr=32
br=br-hr
dH=dH-bt
dI=dI+hr
dJ=dJ+1
bH=jn
dK=dK-bt
dL=dL-bt
dM=dM-bt
goto c6
b5:y=eD+f6+272
goto b6
b7:cY=f7
goto b8
b9:f9=4096
goto ca
cb:cZ=ga
goto cc
cd:gc=4096
goto ce
cg:mR= *_f64(a,uint32(H+(l4+i2)))
if H==24{goto da
}
gd=0
db:if H!=0{goto dc
}
c1=32768
dd:ge=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_mul(mR,float64(32768)),float64(0.5))))-c1
if ge<= -4096{goto de
}
c2=ge
df:if 4096<=c2{goto dg
}
gf=c2
dh: *_i32(a,uint32(c0))=(gf+c1)<<1
H=H+8
c0=c0+4
goto cf
da:gd=32768
goto db
dc:c1=gd
goto dd
de:c2= -4096
goto df
dg:gf=4096
goto dh
g:gh=c3
goto ch
d:ku= *_i32(a,uint32(n)+8)
if gg==ku{goto di
}
dj:c3=3
goto g
di:kv= *_i32(a,uint32(n)+12)
kw= *_i32(a,uint32(n)+16)
if kv==0-kw{c3=2
goto g
}
goto dj
ci:c5=gi
goto cj
ck:gk=1
gl=23-c6
gm=(int32(uint32(gk<<(uint(gl)%32))>>(uint(gk)%32))+gj)>>(uint(gl)%32)
goto cl
cm:c8=gn
goto cn
co:c9=gp
goto cp
cq:jf=0-int64(uint64(jc-eu)>>(uint(N)%64))
goto cr
cs:db=da
goto ct
cu:ji=0-int64(uint64(jh-ev)>>(uint(N)%64))
goto cv
cw:dc=32768
goto cx
cy:gt=0-int32(uint32(32-gs)>>6)
goto cz
cA:dd=c8
goto cB
cC:gw=0-int32(uint32(32-dd)>>6)
goto cD
cE:de=db
goto cF
cG:df=dc
goto cH
cI:gy=0-int32(uint32(32-de)>>6)
goto cJ
cK:gB=0-int32(uint32(32-gA)>>6)
goto cL
cM:gI=base.I32_extend16_s(gC)
gJ=31
gK=gI>>(uint(gJ)%32)
gL=base.I32_extend16_s(gz)
gM=gL>>(uint(gJ)%32)
if uint32(gI^gK-gK+(gL^gM-gM))<16384{dg=1
goto q
}
goto cN
cO:base.MemoryFill(m,l5,int32(0),bg)
goto cP
cQ:gP=gN
goto cR
cT:kB= *_i32(a,uint32(bh+4))
gQ=5
kC= *_i32(a,uint32(bh))
gR=l5+kB>>(uint(gQ)%32)*l6+kC>>(uint(gQ)%32)
kD=int32(*_u8(a,uint32(gR)))
gS=1
kE=kD+gS
*_u8(a,uint32(gR))=uint8(kE)
bh=bh+8
dh=dh-gS
goto cS
cU:gU=l7
goto cV
cW:gW=l6
goto cX
cZ:bi=di
dl=gW
dm=dj
dk:if dl==0{di=di+l6
dj=dm
dk=dk+1
goto cY
}
kF=int32(*_u8(a,uint32(bi)))
gX=base.B2i32(2<uint32(kF))
*_u8(a,uint32(bi))=uint8(gX)
gY=1
bi=bi+gY
dl=dl-gY
dm=gX+dm
goto dk
s:if bI==0{s=t
goto a
}
kV= *_i32(a,uint32(l0)+uint32(_consts[85]))
kW= *_i32(a,uint32(kV)+140)
ai=int32(uint32(kW)>>3)&1
aj= *_i32(a,uint32(l0)+uint32(_consts[86]))
bu= *_i32(a,uint32(bN))
ak= *_i32(a,uint32(bu)+40)
al= *_i32(a,uint32(bu)+16)
am= *_i32(a,uint32(bu)+24)
an= *_i32(a,uint32(bu)+32)
kX= *_i32(a,uint32(l0)+uint32(_consts[75]))
ao= *_i32(a,uint32(kX)+40)
hs=0
b=e+8
r=int32(*_u8(a,uint32(e)+40))
switch r{case 0:goto dl
case 1:goto t
case 2:goto dm
default:}
dn: *_u8(a,uint32(b)+32)=uint8(r)
hv= *_i32(a,uint32(b)+20)
if hv!=65536{goto e
}
k0= *_i32(a,uint32(b)+16)
if k0!=0{goto e
}
k1= *_i32(a,uint32(b)+8)
if k1!=65536{goto e
}
k2= *_i32(a,uint32(b)+12)
if k2!=0{goto e
}
k3= *_i32(a,uint32(b)+4)
if k3!=0{dW=1
goto h
}
k4= *_i32(a,uint32(b))
hw=base.B2i32(k4!=0)
do: *_u8(a,uint32(b)+32)=uint8(hw)
ja=base.F64_convert_i64_s(bI)
if aB==0{goto dp
}
hx= *_i32(a,uint32(r<<2)+uint32(_consts[87]))
jo=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(ja,float64(0.7)))))
jp=Fn29204(m,b,ai,aj,ak,al,am,an,ao,q,k,j,jo,l5,l6)
a=m.M
if jp<=jo{goto dq
}
jC=9223372036854775807
dr:jD=jC
ds:iG=int32(*_u8(a,uint32(e)+40))
if uint32(iG)<2{s=t
goto a
}
if uint32(iG)<=3{goto dt
}
i1=0
du:bF=base.F64_div(base.F64_convert_i64_s(jD),base.F64_convert_i64_s(bI))
if base.F64_gt(en,bF)&base.F64_lt(base.F64_mul(bF,base.F64_convert_i32_s(i1)),float64(20000))==0{s=t
goto a
}
if base.F64_lt(bF,i9)==0{s=t
goto a
}
base.MemoryCopy(m,l0+f6+258760,e+8,int32(36))
s=t
i9=bF
goto a
c0:g2=5
do=l5
bj=g1
ew=jj
bk=g0
bl=dn
dv:if j<=bl{bI=ew
goto s
}
g3=j-bl
if j<g3{goto dw
}
ae=g3
dx:bm=32
kJ=base.B2i32(ae<bm)
if ae<bm{goto dy
}
dp=bm
dz:z=0
bn=k
dq=do
bG=ew
dA:if k<=z{goto dB
}
kK=int32(*_u8(a,uint32(dq)))
if kK!=0{goto dC
}
jl=bG
dD:ha=32
z=z+ha
bn=bn-ha
dq=dq+1
bG=jl
goto dA
dw:ae=j
goto dx
dy:dp=ae
goto dz
dB:do=do+l6
bj=bj+q<<(uint(g2)%32)
ew=bG
bk=I<<(uint(g2)%32)+bk
bl=bl+32
goto dv
dC:if k<bn{goto dE
}
af=bn
dF:kL=base.B2i32(af<32)
if af<32{goto u
}
if ae<bm{goto u
}
g4=32
kM=Fn28201(m,z+bk,I,z+bj,q,g4,g4)
a=m.M
jk=base.I64_extend_i32_u(kM)
dG:jl=jk+bG
goto dD
u:if af<32{goto dH
}
dr=32
dI:bo=0
if bo<dp{goto dJ
}
g5=bo
dK:g6=0
if g6<dr{goto dL
}
g7=g6
dM:ds=z+bk
dt=z+bj
du=bo
dv=bo
dN:if dv!=g5{goto dO
}
jk=base.I64_extend_i32_s(du)
goto dG
dE:af=k
goto dF
dH:dr=af
goto dI
dJ:g5=dp
goto dK
dL:g7=dr
goto dM
dO:dw=ds
dx=g7
dy=du
dz=dt
dP:if dx==0{ds=ds+I
dt=dt+q
du=dy
dv=dv+1
goto dN
}
kN=int32(*_u8(a,uint32(dz)))
kO=int32(*_u8(a,uint32(dw)))
g8=kN-kO
g9=g8>>31
dA=1
dw=dw+dA
dx=dx-dA
dy=dy+(g8^g9-g9)
dz=dz+dA
goto dP
c2:ag=j
goto c3
c4:dG=ag
goto c5
c7:dB=dB+l6
dC=dC+hd
dD=dD+hc
dE=dE+hc
dF=dF+hd
bp=bp+32
ex=bH
goto c1
c8:if k<br{goto dQ
}
ah=br
dR:kR=base.B2i32(ah<32)
if ah<32{goto v
}
if ag<bq{goto v
}
hi=1
hj=32
kS=Fn28315(m,int32(uint32(dK)>>(uint(hi)%32)),I,int32(uint32(dH)>>(uint(hi)%32)),q,hj,hj)
a=m.M
jm=base.I64_extend_i32_u(kS)
dS:jn=jm+bH
goto c9
v:if ah<32{goto dT
}
dN=32
dU:bs=0
if bs<dG{goto dV
}
hk=bs
dW:hl=0
if hl<dN{goto dX
}
hm=hl
dY:hn=1
dO=dM
dP=dL
dQ=bs
dR=bs
dZ:if dR!=hk{goto d0
}
jm=base.I64_extend_i32_s(dQ)
goto dS
dQ:ah=k
goto dR
dT:dN=ah
goto dU
dV:hk=dG
goto dW
dX:hm=dN
goto dY
d0:dS=dP
dT=dO
dU=hm
dV=dQ
d1:if dU==0{dO=dO+I<<(uint(hn)%32)
dP=dP+q<<(uint(hn)%32)
dQ=dV
dR=dR+1
goto dZ
}
kT=int32(*_u16(a,uint32(dS)))
kU=int32(*_u16(a,uint32(dT)))
ho=kT-kU
hp=ho>>31
hq=2
dS=dS+hq
dT=dT+hq
dU=dU-1
dV=ho^hp-hp+dV
goto d1
w: *_i32(a,uint32(b)+20)=hu
*_i32(a,uint32(b)+16)=0-ht
goto dn
t: *_i64(a,uint32(b)+8)=65536
ht=hs
hu=65536
goto w
dl: *_i64(a,uint32(b))=0
goto t
dm:kY= *_i32(a,uint32(b)+12)
kZ= *_i32(a,uint32(b)+8)
ht=kY
hu=kZ
goto w
h:hw=dW
goto do
e:k5= *_i32(a,uint32(b)+8)
if hv==k5{goto d2
}
d3:dW=3
goto h
d2:k6= *_i32(a,uint32(b)+12)
k7= *_i32(a,uint32(b)+16)
if k6==0-k7{dW=2
goto h
}
goto d3
dp:mS=Fn29204(m,b,ai,aj,ak,al,am,an,ao,q,k,j,base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(en,ja)))),l5,l6)
a=m.M
jD=mS
goto ds
dq:hy=0
if hy<aB{goto d4
}
hz=hy
d5:hA=0
if hA<hx{goto d6
}
hB=hA
d7:hC=1
ey=jp
ap=hC<<(uint(aB-hC)%32)
dX=hs
d8:if dX!=hz{goto d9
}
h9= *_i32(a,uint32(b)+20)
if h9!=65536{goto f
}
li= *_i32(a,uint32(b)+16)
if li!=0{goto f
}
lj= *_i32(a,uint32(b)+8)
if lj!=65536{goto f
}
lk= *_i32(a,uint32(b)+12)
if lk!=0{goto f
}
ll= *_i32(a,uint32(b)+4)
if ll!=0{d7=1
goto i
}
lm= *_i32(a,uint32(b))
ia=base.B2i32(lm!=0)
ea: *_u8(a,uint32(b)+32)=uint8(ia)
at= *_i32(a,uint32(b)+8)
if at<=0{goto j
}
ib=32768
if uint32(at)<=uint32(ib){goto eb
}
d8=at
ec:bx= *_i32(a,uint32(b)+12)
d9=base.I32_clz(at)
ic=int32(-2147483648)>>(uint(d9)%32)+at
ea=d9^31
if 9<=uint32(ea){goto ed
}
ig=ic<<(uint(8-ea)%32)
ee:ju=1
O=base.I64_extend_i32_u(ea+14)
jv=int64(uint64(ju<<(uint(O)%64))>>(uint(ju)%64))
ih= -32768
if bx<=ih{goto ef
}
eb=bx
eg:ii=98303
if uint32(ii)<=uint32(d8){goto eh
}
ec=d8
ei:jw=int64(*_i32(a,uint32(b)+16))
jx=int64(*_i16(a,uint32(ig<<1)+uint32(_consts[84])))
eB=jw*jx<<16
if eB<0{goto ej
}
jy=int64(uint64(jv+eB)>>(uint(O)%64))
ek:ed=base.I32_wrap_i64(jy)
ij= -32768
jz=1
jA=int64(uint64(jz<<(uint(O)%64))>>(uint(jz)%64))
if ij<ed{goto el
}
ee=ij
em:lq= *_i32(a,uint32(b)+20)
eC=jx*base.I64_extend_i32_s(bx)*jw
if eC<0{goto en
}
jB=int64(uint64(jA+eC)>>(uint(O)%64))
eo:ik=lq-base.I32_wrap_i64(jB)
if ik<=32768{goto ep
}
ef=ik
eq:il=base.I32_extend16_s(ec)
if ec&32768!=0{goto er
}
im=int32(uint32(il+32)>>6)
es:in=32767
if eb<32767{goto et
}
eg=in
eu:io=im<<6
*_u16(a,uint32(b)+24)=uint16(io)
if bx<0{goto ev
}
ip=int32(uint32(eg+32)>>6)
ew:if ee<in{goto ex
}
eh=32767
ey:if ef<98303{goto ez
}
ei=98303
eA:iq=ip<<6
*_u16(a,uint32(b)+26)=uint16(iq)
if ed<0{goto eB
}
ir=int32(uint32(eh+32)>>6)
eC:is=ir<<6
*_u16(a,uint32(b)+28)=uint16(is)
it=base.I32_extend16_s(ei)
if ei&32768!=0{goto eD
}
iu=int32(uint32(it+32)>>6)
eE:iv=iu<<6
*_u16(a,uint32(b)+30)=uint16(iv)
iw=base.I32_extend16_s(iq)
ix=31
iy=iw>>(uint(ix)%32)
iz=base.I32_extend16_s(io)
iA=iz>>(uint(ix)%32)
if uint32((iw^iy-iy)*7+(iz^iA-iA)<<2)<=65535{goto eF
}
j:jC=ey
goto dr
d4:hz=aB
goto d5
d6:hB=hx
goto d7
d9:hD=0
o=hD
ay=ey
eG:if hB!=o{goto eH
}
hU=1
ey=ay
ap=ap>>(uint(hU)%32)
dX=dX+hU
goto d8
x:aq=hL
ar=hV
d4=hM
as=1
ez=bJ
aA=jr
J=aq
d3=ar
bv=d4
bw=as
az=ez
bK=aA
y:if d3==0{goto eI
}
if J==0{goto eJ
}
hW=65536
if o==5{goto eK
}
hX=0
eL:if o==2{goto eM
}
d5=hX
eN:hY= *_i32(a,uint32(base.B2i32(1<o)<<2)+uint32(_consts[88]))
hZ=J*ap+(bv-d5)>>(uint(hY)%32)
if hZ<= -4096{goto eO
}
d6=hZ
eP:if 4096<=d6{goto eQ
}
h0=d6
eR: *_i32(a,uint32(A))=int32(int64(h0<<(uint(hY)%32))+int64(d5))
switch r{case 0:goto eS
case 1:goto z
case 2:goto eT
default:}
eU: *_u8(a,uint32(b)+32)=uint8(r)
h3=0
eA=Fn29204(m,b,ai,aj,ak,al,am,an,ao,q,k,j,az,l5,l6)
a=m.M
if eA<az{goto eV
}
h4=h3
h5=bv
h6=J
js=az
jt=eA
eW:aq=h4
ar=1
d4=h5
as=h6
ez=js
aA=jt
J=aq
d3=ar
bv=d4
bw=as
az=ez
bK=aA
goto y
eX:hV=1
goto x
eH:A=b+o<<2
dY= *_i32(a,uint32(A))
hE=65536
if o==5{goto eY
}
hF=0
eZ:if o==2{goto e0
}
dZ=hF
e1:hG= *_i32(a,uint32(base.B2i32(1<o)<<2)+uint32(_consts[88]))
hH=hD-ap+(dY-dZ)>>(uint(hG)%32)
if hH<= -4096{goto e2
}
d0=hH
e3:if 4096<=d0{goto e4
}
hI=d0
e5: *_i32(a,uint32(A))=int32(int64(hI<<(uint(hG)%32))+int64(dZ))
switch r{case 0:goto e6
case 1:goto A
case 2:goto e7
default:}
e8: *_u8(a,uint32(b)+32)=uint8(r)
jq=Fn29204(m,b,ai,aj,ak,al,am,an,ao,q,k,j,ay,l5,l6)
a=m.M
if jq<ay{goto e9
}
hL=0
hM=dY
bJ=ay
fa:hN=65536
if o==5{goto fb
}
hO=0
fc:if o==2{goto fd
}
d1=hO
fe:hP= *_i32(a,uint32(base.B2i32(1<o)<<2)+uint32(_consts[88]))
hQ=ap+(dY-d1)>>(uint(hP)%32)
if hQ<= -4096{goto ff
}
d2=hQ
fg:if 4096<=d2{goto fh
}
hR=d2
fi: *_i32(a,uint32(A))=int32(int64(hR<<(uint(hP)%32))+int64(d1))
switch r{case 0:goto fj
case 1:goto B
case 2:goto fk
default:}
fl: *_u8(a,uint32(b)+32)=uint8(r)
jr=Fn29204(m,b,ai,aj,ak,al,am,an,ao,q,k,j,bJ,l5,l6)
a=m.M
if bJ<=jr{goto eX
}
hV=0
goto x
eY:hF=hE
goto eZ
e0:dZ=hE
goto e1
e2:d0= -4096
goto e3
e4:hI=4096
goto e5
C: *_i32(a,uint32(b)+20)=hK
*_i32(a,uint32(b)+16)=0-hJ
goto e8
A: *_i64(a,uint32(b)+8)=65536
hJ=0
hK=65536
goto C
e6: *_i64(a,uint32(b))=0
goto A
e7:k8= *_i32(a,uint32(b)+12)
k9= *_i32(a,uint32(b)+8)
hJ=k8
hK=k9
goto C
e9:la= *_i32(a,uint32(A))
hL= -1
hM=la
bJ=jq
goto fa
fb:hO=hN
goto fc
fd:d1=hN
goto fe
ff:d2= -4096
goto fg
fh:hR=4096
goto fi
D: *_i32(a,uint32(b)+20)=hT
*_i32(a,uint32(b)+16)=0-hS
goto fl
B: *_i64(a,uint32(b)+8)=65536
hS=0
hT=65536
goto D
fj: *_i64(a,uint32(b))=0
goto B
fk:lb= *_i32(a,uint32(b)+12)
lc= *_i32(a,uint32(b)+8)
hS=lb
hT=lc
goto D
eV:aq=h3
ar=0
as=J
aA=eA
J=aq
d3=ar
bw=as
bK=aA
goto y
eJ: *_i32(a,uint32(A))=bv
switch r{case 0:goto fm
case 1:goto E
case 2:goto fn
default:}
fo: *_u8(a,uint32(b)+32)=uint8(r)
o=o+1
ay=az
goto eG
eI:ld= *_i32(a,uint32(A))
h4=bw
h5=ld
h6=bw
js=bK
jt=bK
goto eW
eK:hX=hW
goto eL
eM:d5=hW
goto eN
eO:d6= -4096
goto eP
eQ:h0=4096
goto eR
F: *_i32(a,uint32(b)+20)=h2
*_i32(a,uint32(b)+16)=0-h1
goto eU
z: *_i64(a,uint32(b)+8)=65536
h1=0
h2=65536
goto F
eS: *_i64(a,uint32(b))=0
goto z
eT:le= *_i32(a,uint32(b)+12)
lf= *_i32(a,uint32(b)+8)
h1=le
h2=lf
goto F
G: *_i32(a,uint32(b)+20)=h8
*_i32(a,uint32(b)+16)=0-h7
goto fo
E: *_i64(a,uint32(b)+8)=65536
h7=0
h8=65536
goto G
fm: *_i64(a,uint32(b))=0
goto E
fn:lg= *_i32(a,uint32(b)+12)
lh= *_i32(a,uint32(b)+8)
h7=lg
h8=lh
goto G
i:ia=d7
goto ea
f:ln= *_i32(a,uint32(b)+8)
if h9==ln{goto fp
}
fq:d7=3
goto i
fp:lo= *_i32(a,uint32(b)+12)
lp= *_i32(a,uint32(b)+16)
if lo==0-lp{d7=2
goto i
}
goto fq
eb:d8=ib
goto ec
ed:id=1
ie=23-d9
ig=(int32(uint32(id<<(uint(ie)%32))>>(uint(id)%32))+ic)>>(uint(ie)%32)
goto ee
ef:eb=ih
goto eg
eh:ec=ii
goto ei
ej:jy=0-int64(uint64(jv-eB)>>(uint(O)%64))
goto ek
el:ee=ed
goto em
en:jB=0-int64(uint64(jA-eC)>>(uint(O)%64))
goto eo
ep:ef=32768
goto eq
er:im=0-int32(uint32(32-il)>>6)
goto es
et:eg=eb
goto eu
ev:ip=0-int32(uint32(32-eg)>>6)
goto ew
ex:eh=ee
goto ey
ez:ei=ef
goto eA
eB:ir=0-int32(uint32(32-eh)>>6)
goto eC
eD:iu=0-int32(uint32(32-it)>>6)
goto eE
eF:iB=base.I32_extend16_s(iv)
iC=31
iD=iB>>(uint(iC)%32)
iE=base.I32_extend16_s(is)
iF=iE>>(uint(iC)%32)
if uint32(iB^iD-iD+(iE^iF-iF))<16384{goto j
}
goto j
dt:iH=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
lr= *_i32(a,uint32(y)+8)
iI=1
iJ=32768
ls= *_i32(a,uint32(e)+16)
iK=65535
iL=4096
lt=Fn27488(m,8193,3,(base.I32_extend16_s(int32(uint32(lr)>>(uint(iI)%32))^iJ)+iL)&iK,(iL+base.I32_extend16_s(int32(uint32(ls)>>(uint(iI)%32))^iJ))&iK)
a=m.M
lu= *_i32(a,uint32(y)+12)
iM=1
lv= *_i32(a,uint32(e)+20)
iN=65535
iO=4096
lw=Fn27488(m,8193,3,(base.I32_extend16_s(int32(uint32(lu)>>(uint(iM)%32)))+iO)&iN,(iO+base.I32_extend16_s(int32(uint32(lv)>>(uint(iM)%32))))&iN)
a=m.M
iP=lt+lw
iQ=int32(*_u8(a,uint32(e)+40))
if 3<=uint32(iQ){goto fr
}
iY=iP
by=iQ
fs:lE=base.B2i32(by&255==1)
if by&255==1{goto ft
}
au=4097
fu:lF= *_i32(a,uint32(y))
if by&255==1{goto fv
}
av=10
fw:lG= *_i32(a,uint32(e)+8)
ej=1
ek=65535
iZ=au-ej
lH=Fn27488(m,(au<<(uint(ej)%32)-ej)&ek,3,(base.I32_extend16_s(lF>>(uint(av)%32))+iZ)&ek,(iZ+base.I32_extend16_s(lG>>(uint(av)%32)))&ek)
a=m.M
lI= *_i32(a,uint32(y)+4)
lJ= *_i32(a,uint32(e)+12)
el=1
em=65535
i0=au-el
lK=Fn27488(m,(au<<(uint(el)%32)-el)&em,3,(base.I32_extend16_s(lI>>(uint(av)%32))+i0)&em,(i0+base.I32_extend16_s(lJ>>(uint(av)%32)))&em)
a=m.M
i1=(lH+iY+lK)<<9
goto du
fr:lx= *_i32(a,uint32(y)+16)
iR=1
ly= *_i32(a,uint32(e)+24)
iS=65535
iT=4096
lz=Fn27488(m,8193,3,(base.I32_extend16_s(int32(uint32(lx)>>(uint(iR)%32)))+iT)&iS,(iT+base.I32_extend16_s(int32(uint32(ly)>>(uint(iR)%32))))&iS)
a=m.M
lA= *_i32(a,uint32(y)+20)
iU=1
iV=32768
lB= *_i32(a,uint32(e)+28)
iW=65535
iX=4096
lC=Fn27488(m,8193,3,(base.I32_extend16_s(int32(uint32(lA)>>(uint(iU)%32))^iV)+iX)&iW,(iX+base.I32_extend16_s(int32(uint32(lB)>>(uint(iU)%32))^iV))&iW)
a=m.M
lD=int32(*_u8(a,uint32(e)+40))
iY=lz+iP+lC
by=lD
goto fs
ft:au=int32(int64(int32(256)<<(uint(iH)%32))|int64(int32(1)))
goto fu
fv:av=14-iH
goto fw
}
func Fn29403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var h,c,b7,i,d,s,b,f,e,eJ,t,eK,eL,aq,b8,ar int32
var b9,ca,cb,cc,cd,ce,R,cf,as,S,cg,ch,o,at,au,av int32
var aw,ci,cj,ax,g,eM,ay,az,ck,z,aA,T,aB,aC,eN,U int32
var aD,eO,cl,cm,V,aE,aF,cn,W,aG,aH,aI,eP,eQ,co,cp int32
var u,aJ,eR,cq,cr,cs,ct,cu,cv,X,eS,cw,cx,cy,cz,cA int32
var cB,cC,cD,cE,cF,Y,aK,cG,aL,Z,aM,aa,eT,aN,aO,aP int32
var eU,eV,eW,cH,cI,aQ,aR,cJ,ab,eX,ac,eY,cK,cL,cM,cN int32
var cO,cP,aS,v,eZ,cQ,cR,cS,cT,cU,cV,A,cW,cX,cY,cZ int32
var c0,B,c1,w,ad,aT,c2,c3,c4,c5,c6,c7,c8,c9,da,db int32
var ae,af,C,ag,aU,dc,aV,dd,de,df,dg,dh,di,aW,dj,dk int32
var e0,D,e1,aX,aY,aZ,a0,a1,a2,a3,e2,e3,a4,e4,dl,dm int32
var dn,do,dp,dq,dr,a5,e5,ds,dt,du,dv,dw,dx,dy,dz,dA int32
var dB,dC,dD,E,dE,F,a6,G,a7,e6,H,e7,a8,x,dF,dG int32
var dH,a9,y,ba,e8,e9,dI,dJ,dK,dL,dM,dN,I,dO,dP,dQ int32
var j,bb,dR,dS,dT,k,bc,fa,dU,dV,bd,dW,dX,fb,J,fc int32
var fd,be,bf,bg,bh,bi,bj,bk,fe,ff,dY,bl,dZ,d0,d1,d2 int32
var d3,d4,ah,d5,ai,bm,d6,bn,p,bo,bp,bq,br,d7,d8,l int32
var bs,fg,bt,bu,d9,aj,bv,bw,ak,fh,al,bx,fi,ea,by,bz int32
var bA,bB,bC,bD,fj,fk,eb,bE,ec,ed,ee,ef,eg,eh,ei,ej int32
var ek,el,bF,am,em,en,q,bG,bH,bI,eo,ep,n,bJ,fl,bK int32
var bL,eq,K,bM,an,fm,ao,bN,fn,er,es,ap,bO,bP,et,eu int32
var ev,bQ,L,bR,fo,fp,ew,ex,ey,ez int32
var fq,N,eA,eB,eC,bS,r,fr,fs,O,ft,bT,fu,fv,fw,bU float32
var bV,bW,fx,fy,fz,bX,bY,bZ,fA,fB,fC,b0,b1,b2,fD,fE float32
var fF,P,eD,eE,eF,b3,b4,fG,fH,fI,Q,eG,eH,eI,b5,b6 float32
var fJ,fK float32
h=0
c= *_i32(a,uint32(l4)+4)
b7=1
i=c>>(uint(b7)%32)
d= *_i32(a,uint32(l4)+8)
s=d>>(uint(b7)%32)
b= *_i32(a,uint32(l4)+12)
f= *_i32(a,uint32(l4))
e=b*f
eJ= *_i32(a,uint32(l4)+24)
if eJ==h{goto c
}
t= *_i32(a,uint32(l4)+20)
if t<=1{goto e
}
f:eL=int32(*_u8(a,uint32(l4)+36))
switch eL{case 0:goto g
case 1:goto h
case 2:goto i
default:}
a:return
h:eb=0
if eb<c{goto j
}
bE=eb
k:ec=0
if ec<d{goto l
}
ed=ec
m:ee=0
if ee<f{goto n
}
ef=ee
o:eg=0
if eg<b{goto p
}
eh=eg
q:ei=2
ej=1
ek=l1-ej
el=l2-ej
bF=h
am=h
r:if am==eh{goto a
}
em=am<<2
en=0
q=en
bG=en
s:if q<l2{goto t
}
bF=bF+4
am=am+1
goto r
i:dY=0
if dY<c{goto u
}
bl=dY
v:dZ=0
if dZ<f{goto w
}
d0=dZ
x:d1=0
if d1<d{goto y
}
d2=d1
z:d3=0
if d3<b{goto A
}
d4=d3
B:ah=2
d5=l3<<(uint(ah)%32)
ai=h
bm=h
C:if ai==d4{goto a
}
d6=ai<<2
bn=0
p=bn
bo=bn
bp=bn
D:if p<=l2-d{goto E
}
ai=ai+1
bm=bm+4
goto C
c:cp=1
if l8<=cp{goto F
}
u=l8
G:if d!=1{goto d
}
if c!=1{goto d
}
aJ= *_i32(a,uint32(l4)+20)
eR=base.I32_rem_s(int32(1),int32(2))
cq=base.I32_rem_s(l2,aJ)
if cq!=0{goto H
}
cr=aJ
I:cs=2
ct=base.I32_div_s(eR+cr-1,cs)
cu=base.I32_div_s(int32(0),cs)
if ct<cu{goto J
}
cv=cu
K:X= *_i32(a,uint32(l4)+16)
eS=base.I32_rem_s(int32(1),int32(2))
cw=base.I32_rem_s(l1,X)
if cw!=0{goto L
}
cx=X
M:cy=2
cz=base.I32_div_s(eS+cx-1,cy)
cA=base.I32_div_s(int32(0),cy)
if cz<cA{goto N
}
cB=cA
O:cC=0
if cC<f{goto P
}
cD=cC
Q:cE=0
if cE<b{goto R
}
cF=cE
S:Y=0
aK=h
T:if Y==cF{goto a
}
cG=Y<<2
aL=0
Z=cv
U:if l2<=Z{goto V
}
aM=l6*aL+l7
aa=cB+l7*X
W:if l1<=aa{goto X
}
eT= *_i32(a,uint32(l4)+32)
ft= *_f32(a,uint32(eT+cG))
aN=l0
aO=cD
aP=aK
bT=ft
Y:if aO!=0{goto Z
}
eW= *_i32(a,uint32(l5+cG))
*_f32(a,uint32(eW+aM<<2))=bT
aM=aM+u
aa=aa+X*u
goto W
e:eK= *_i32(a,uint32(l4)+16)
if eK<2{goto c
}
goto f
g:aq=0
b8=2
if aq<c{goto aa
}
ar=aq
ab:b9=0
if b9<d{goto ac
}
ca=b9
ad:cb=0
if cb<f{goto ae
}
cc=cb
af:cd=0
if cd<b{goto ag
}
ce=cd
ah:R=2
cf=l3<<(uint(R)%32)
as=h
S=h
ai:if S==ce{goto a
}
cg=S<<2
ch=0
o=ch
at=aq-(l3*s<<(uint(b8)%32)+i<<(uint(b8)%32))
au=ch
aj:if o<l2{goto ak
}
as=as+4
S=S+1
goto ai
aa:ar=c
goto ab
ac:ca=d
goto ad
ae:cc=f
goto af
ag:ce=b
goto ah
ak:av=o+t
if l2<av{goto al
}
aw=av
am:if aw<o{goto an
}
ci=aw
ao:cj=0
ax=cj
g=cj
ap:if g<l1{goto aq
}
o=av
at=at+l3*t<<(uint(R)%32)
au=au+1
goto aj
al:aw=l2
goto am
an:ci=o
goto ao
ar:ax=ax+1
g=ay
goto ap
aq:eM= *_i32(a,uint32(l4)+16)
ay=eM+g
if l1<ay{goto as
}
az=ay
at:if az<g{goto au
}
ck=az
av:z=o
aA=at+g<<2
aw:if z==ci{goto ar
}
T=g
aB=g+(0-i)
aC=aA
ax:if T==ck{goto ay
}
eN= *_i32(a,uint32(l4)+32)
fq= *_f32(a,uint32(eN+cg))
U=0
N=fq
aD=as
az:if cc==U{goto aA
}
bS=N
V=0
aE=aC
aF=aD
aB:if V==ca{goto aC
}
cn=z-s+V
W=aB
aG=ar
aH=aE
r=bS
aI=aF
aD:if aG!=0{goto aE
}
bS=r
V=V+1
aE=aE+cf
aF=aF+e*ar<<2
goto aB
as:az=l1
goto at
au:ck=g
goto av
ay:z=z+1
aA=cf+aA
goto aw
aA:eO= *_i32(a,uint32(l5+cg))
cl=eO+l6*au<<2+ax<<2
if base.B2i32(o==z)&base.B2i32(T==g)!=0{goto aF
}
eA= *_f32(a,uint32(cl))
if base.F32_lt(N,eA)!=0{goto aG
}
eB=N
aH:eC=eB
aI: *_f32(a,uint32(cl))=eC
cm=1
T=T+cm
aB=aB+cm
aC=aC+4
goto ax
aF:eC=N
goto aI
aG:eB=eA
goto aH
aC:U=U+1
N=bS
aD=aD+b<<(uint(R)%32)
goto az
aE:if cn<0{O=r
goto b
}
if l2<=cn{O=r
goto b
}
if W<0{O=r
goto b
}
if l1<=W{O=r
goto b
}
eP= *_i32(a,uint32(l4)+28)
fr= *_f32(a,uint32(eP+aI))
eQ= *_i32(a,uint32(l0+U<<2))
fs= *_f32(a,uint32(eQ+aH))
O=base.F32_add(base.F32_mul(fr,fs),r)
b:co=1
W=W+co
aG=aG-co
aH=aH+4
r=O
aI=aI+e<<(uint(R)%32)
goto aD
F:u=cp
goto G
d:cH=1
cI=2
aQ=base.I32_rem_s(c-cH,cI)
aR=i-aQ
cJ=base.I32_rem_s(d-cH,cI)
ab=s-cJ
eX=int32(*_u8(a,uint32(l4)+36))
switch eX{case 0:goto aJ
case 1:goto aK
case 2:goto aL
default:goto a
}
H:cr=cq
goto I
J:cv=ct
goto K
L:cx=cw
goto M
N:cB=cz
goto O
P:cD=f
goto Q
R:cF=b
goto S
V:Y=Y+1
aK=aK+4
goto T
X:aL=aL+1
Z=Z+aJ
goto U
Z:eU= *_i32(a,uint32(l4)+28)
fu= *_f32(a,uint32(eU+aP))
eV= *_i32(a,uint32(aN))
fv= *_f32(a,uint32(eV+l3*Z<<2+aa<<2))
aN=aN+4
aO=aO-1
aP=aP+b<<2
bT=base.F32_add(base.F32_mul(fu,fv),bT)
goto Y
aL:dL=2
dM=l3<<(uint(dL)%32)
dN= *_i32(a,uint32(l4)+12)
I=l7
aM:if I<dN{goto aN
}
goto a
aK:a4= *_i32(a,uint32(l4)+20)
e4=base.I32_rem_s(d,int32(2))
dl=base.I32_rem_s(l2,a4)
if dl!=0{goto aO
}
dm=a4
aP:dn=1
do=2
dp=base.I32_div_s(e4+dm-dn,do)
dq=base.I32_div_s(d-dn,do)
if dp<dq{goto aQ
}
dr=dq
aR:a5= *_i32(a,uint32(l4)+16)
e5=base.I32_rem_s(c,int32(2))
ds=base.I32_rem_s(l1,a5)
if ds!=0{goto aS
}
dt=a5
aT:du=1
dv=2
dw=base.I32_div_s(e5+dt-du,dv)
dx=base.I32_div_s(c-du,dv)
if dw<dx{goto aU
}
dy=dx
aV:dz=0
if dz<f{goto aW
}
dA=dz
aX:dB=1
dC=l1-dB
dD=l2-dB
E=l7
aY:if b<=E{goto a
}
dE=E<<2
F=dr-ab
a6=0
aZ:if l2-ab<=F{goto a0
}
G=dy-aR
a7=l6*a6
a1:if l1-aR<=G{goto a2
}
e6= *_i32(a,uint32(l4)+32)
fz= *_f32(a,uint32(e6+dE))
bX=fz
H=0
a3:if H==dA{goto a4
}
a8=b*H+E
bY=bX
x=F
a5:if d+F<=x{goto a6
}
if x<dD{goto a7
}
dF=dD
a8:dG=0
if dG<=x{goto a9
}
dH=dG
ba:a9=a8<<2
y=G
ba=a8
bZ=bY
bb:if c+G<=y{goto bc
}
e8= *_i32(a,uint32(l4)+28)
fA= *_f32(a,uint32(e8+a9))
e9= *_i32(a,uint32(l0+H<<2))
if y<dC{goto bd
}
dI=dC
be:dJ=0
if dJ<=y{goto bf
}
dK=dJ
bg:fB= *_f32(a,uint32(e9+dH<<2+dK<<2))
a9=e<<2+a9
y=y+1
ba=ba+e
bZ=base.F32_add(base.F32_mul(fA,fB),bZ)
goto bb
aJ:ac= *_i32(a,uint32(l4)+20)
eY=base.I32_rem_s(d,int32(2))
cK=base.I32_rem_s(l2,ac)
if cK!=0{goto bh
}
cL=ac
bi:cM=1
cN=2
cO=base.I32_div_s(eY+cL-cM,cN)
cP=base.I32_div_s(d-cM,cN)
if cO<cP{goto bj
}
aS=cP
bk:v= *_i32(a,uint32(l4)+16)
eZ=base.I32_rem_s(c,int32(2))
cQ=base.I32_rem_s(l1,v)
if cQ!=0{goto bl
}
cR=v
bm:cS=1
cT=2
cU=base.I32_div_s(eZ+cR-cS,cT)
cV=base.I32_div_s(c-cS,cT)
if cU<cV{goto bn
}
A=cV
bo:cW=0
if cW<f{goto bp
}
cX=cW
bq:cY=2
cZ=l3<<(uint(cY)%32)
c0=1
B=l7
br:if b<=B{goto a
}
c1=B<<2
w=aS
ad=aS+cJ-s
aT=0
bs:if l2<=w{goto bt
}
c2=0
if c2<ad{goto bu
}
c3=c2
bv:c4=w+(s+c0)
if l2<c4{goto bw
}
c5=c4
bx:c6=w-ab
c7=0
if c7<c6{goto by
}
c8=c7
bz:c9=(ab-w)*c
da=0
if da<=c9{goto bA
}
db=da
bB:ae=i-A-aQ
af=i+A-l1+1
C=A
ag=A+aQ-i
aU=l6*aT
bC:if l1<=C{goto bD
}
dc=0
if dc<ae{goto bE
}
aV=dc
bF:dd=0
if dd<af{goto bG
}
de=dd
bH:df=0
if df<ag{goto bI
}
dg=df
bJ:dh=C+(i+c0)
if l1<dh{goto bK
}
di=dh
bL:aW=0
dj=C-aR
if aW<dj{goto bM
}
dk=aW
bN:e0= *_i32(a,uint32(l4)+32)
fw= *_f32(a,uint32(e0+c1))
bU=fw
D=aW
bO:if cX==D{goto bP
}
aX=db+B+b*D
bV=bU
aY=c8
aZ=cZ*c3+dg<<2
bQ:if c5<=aY{goto bR
}
a0=(aV*e+aX)<<2
a1=dk
a2=aZ
bW=bV
a3=aX+e*(aV+de)
bS:if di<=a1{goto bT
}
e2= *_i32(a,uint32(l4)+28)
fx= *_f32(a,uint32(e2+a0))
e3= *_i32(a,uint32(l0+D<<2))
fy= *_f32(a,uint32(e3+a2))
a0=a0+e<<(uint(cY)%32)
a1=a1+1
a2=a2+4
bW=base.F32_add(base.F32_mul(fx,fy),bW)
a3=a3+e
goto bS
bh:cL=cK
goto bi
bj:aS=cO
goto bk
bl:cR=cQ
goto bm
bn:A=cU
goto bo
bp:cX=f
goto bq
bt:B=B+u
goto br
bu:c3=ad
goto bv
bw:c5=l2
goto bx
by:c8=c6
goto bz
bA:db=c9*e
goto bB
bD:w=w+ac
ad=ad+ac
aT=aT+1
goto bs
bE:aV=ae
goto bF
bG:de=af
goto bH
bI:dg=ag
goto bJ
bK:di=l1
goto bL
bM:dk=dj
goto bN
bP:e1= *_i32(a,uint32(l5+c1))
*_f32(a,uint32(e1+aU<<2))=bU
ae=ae-v
af=v+af
C=v+C
ag=v+ag
aU=aU+1
goto bC
bR:bU=bV
D=D+1
goto bO
bT:aX=a3
bV=bW
aY=aY+1
aZ=cZ+aZ
goto bQ
aO:dm=dl
goto aP
aQ:dr=dp
goto aR
aS:dt=ds
goto aT
aU:dy=dw
goto aV
aW:dA=f
goto aX
a0:E=E+u
goto aY
a2:F=F+a4
a6=a6+1
goto aZ
a4:e7= *_i32(a,uint32(l5+dE))
*_f32(a,uint32(e7+a7<<2))=bX
G=a5+G
a7=a7+1
goto a1
a6:bX=bY
H=H+1
goto a3
a7:dF=x
goto a8
a9:dH=dF*l3
goto ba
bc:a8=ba
bY=bZ
x=x+1
goto a5
bd:dI=y
goto be
bf:dK=dI
goto bg
aN:dO=I<<2
dP= *_i32(a,uint32(l4)+8)
dQ=0
j=dQ
bb=dQ
bU:if l2-dP<j{goto bV
}
dR=j+dP
if dR<j{goto bW
}
dS=dR
bX:dT= *_i32(a,uint32(l4)+4)
k=0
bc=l6*bb
bY:if l1-dT<k{goto bZ
}
dU=dT+k
if dU<k{goto b0
}
dV=dU
b1:bd=0
dW= *_i32(a,uint32(l4))
if bd<dW{goto b2
}
dX=bd
b3:fb= *_i32(a,uint32(l4)+32)
fC= *_f32(a,uint32(fb+dO))
J=bd
b0=fC
b4:if dX==J{goto b5
}
be=j*dM+k<<2
bf=j
bg=dN*J+I
b1=b0
b6:if bf!=dS{goto b7
}
J=J+1
b0=b1
goto b4
bV:I=I+u
goto aM
bW:dS=j
goto bX
bZ:fa= *_i32(a,uint32(l4)+20)
j=fa+j
bb=bb+1
goto bU
b0:dV=k
goto b1
b2:dX=dW
goto b3
b5:fc= *_i32(a,uint32(l5+dO))
*_f32(a,uint32(fc+bc<<2))=b0
fd= *_i32(a,uint32(l4)+16)
k=fd+k
bc=bc+1
goto bY
b7:bh=dV-k
bi=be
bj=bg<<2
bk=bg
b2=b1
b8:if bh==0{be=be+dM
bf=bf+1
bg=bk
b1=b2
goto b6
}
fe= *_i32(a,uint32(l4)+28)
fD= *_f32(a,uint32(fe+bj))
ff= *_i32(a,uint32(l0+J<<2))
fE= *_f32(a,uint32(ff+bi))
bh=bh-1
bi=bi+4
bj=e<<(uint(dL)%32)+bj
bk=e+bk
b2=base.F32_add(base.F32_mul(fD,fE),b2)
goto b8
u:bl=c
goto v
w:d0=f
goto x
y:d2=d
goto z
A:d4=b
goto B
b9:p=bq
bo=bo+l3*t<<(uint(ah)%32)
bp=bp+1
goto D
E:bq=p+t
if l2<bq{goto ca
}
br=bq
cb:if br<p{goto cc
}
d7=br
cd:d8=0
l=d8
bs=d8
ce:if l1-c<l{goto b9
}
fg= *_i32(a,uint32(l4)+16)
bt=fg+l
if l1<bt{goto cf
}
bu=bt
cg:if bu<l{goto ch
}
d9=bu
ci:aj=p
bv=bo+l<<2
cj:if aj==d7{goto ck
}
bw=bv
ak=l
cl:if d9==ak{goto cm
}
fh= *_i32(a,uint32(l4)+32)
fF= *_f32(a,uint32(fh+d6))
al=0
P=fF
bx=bm
cn:if al==d0{goto co
}
b3=P
by=bx
bz=bw
bA=0
cp:if d2==bA{goto cq
}
bB=bz
bC=bl
bD=by
b4=b3
cr:if bC!=0{goto cs
}
b3=b4
by=by+e*bl<<2
bz=bz+d5
bA=bA+1
goto cp
ca:br=l2
goto cb
cc:d7=p
goto cd
cf:bu=l1
goto cg
ch:d9=l
goto ci
ck:l=bt
bs=bs+1
goto ce
cm:aj=aj+1
bv=d5+bv
goto cj
co:fi= *_i32(a,uint32(l5+d6))
ea=fi+l6*bp<<2+bs<<2
if base.B2i32(p==aj)&base.B2i32(l==ak)!=0{goto ct
}
eD= *_f32(a,uint32(ea))
if base.F32_lt(P,eD)!=0{goto cu
}
eE=P
cv:eF=eE
cw: *_f32(a,uint32(ea))=eF
bw=bw+4
ak=ak+1
goto cl
ct:eF=P
goto cw
cu:eE=eD
goto cv
cq:al=al+1
P=b3
bx=b<<(uint(ah)%32)+bx
goto cn
cs:fj= *_i32(a,uint32(l4)+28)
fG= *_f32(a,uint32(fj+bD))
fk= *_i32(a,uint32(l0+al<<2))
fH= *_f32(a,uint32(fk+bB))
bB=bB+4
bC=bC-1
bD=bD+e<<(uint(ah)%32)
b4=base.F32_add(base.F32_mul(fG,fH),b4)
goto cr
j:bE=c
goto k
l:ed=d
goto m
n:ef=f
goto o
p:eh=b
goto q
t:bH=q+t
if l2<bH{goto cx
}
bI=bH
cy:if bI<q{goto cz
}
eo=bI
cA:ep=0
n=ep
bJ=ep
cB:if n<l1{goto cC
}
q=bH
bG=bG+1
goto s
cx:bI=l2
goto cy
cz:eo=q
goto cA
cD:n=bK
bJ=bJ+1
goto cB
cC:fl= *_i32(a,uint32(l4)+16)
bK=fl+n
if l1<bK{goto cE
}
bL=bK
cF:if bL<n{goto cG
}
eq=bL
cH:K=q
cI:if K==eo{goto cD
}
bM=n+(0-i)
an=n
cJ:if an==eq{goto cK
}
fm= *_i32(a,uint32(l4)+32)
fI= *_f32(a,uint32(fm+em))
ao=0
Q=fI
bN=bF
cL:if ao==ef{goto cM
}
b5=Q
ap=0
bO=bN
cN:if ap==ed{goto cO
}
bP=ap+(K-s)
if bP<el{goto cP
}
et=el
cQ:eu=0
if eu<=bP{goto cR
}
ev=eu
cS:bQ=bE
L=bM
bR=bO
b6=b5
cT:if bQ!=0{goto cU
}
b5=b6
ap=ap+1
bO=bO+e*bE<<2
goto cN
cE:bL=l1
goto cF
cG:eq=n
goto cH
cK:K=K+1
goto cI
cM:fn= *_i32(a,uint32(l5+em))
er=fn+l6*bG<<2+bJ<<2
if base.B2i32(q==K)&base.B2i32(n==an)!=0{goto cV
}
eG= *_f32(a,uint32(er))
if base.F32_lt(Q,eG)!=0{goto cW
}
eH=Q
cX:eI=eH
cY: *_f32(a,uint32(er))=eI
es=1
bM=bM+es
an=an+es
goto cJ
cV:eI=Q
goto cY
cW:eH=eG
goto cX
cO:ao=ao+1
Q=b5
bN=b<<(uint(ei)%32)+bN
goto cL
cP:et=bP
goto cQ
cR:ev=et
goto cS
cU:fo= *_i32(a,uint32(l4)+28)
fJ= *_f32(a,uint32(fo+bR))
fp= *_i32(a,uint32(l0+ao<<2))
if L<ek{goto cZ
}
ew=ek
c0:ex=0
if ex<=L{goto c1
}
ey=ex
c2:fK= *_f32(a,uint32(fp+ev*l3<<2+ey<<2))
ez=1
bQ=bQ-ez
L=L+ez
bR=bR+e<<(uint(ei)%32)
b6=base.F32_add(base.F32_mul(fJ,fK),b6)
goto cT
cZ:ew=L
goto c0
c1:ey=ew
goto c2
}
func Fn31972(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var dJ,dK,dL,t,a5,dM,l,d,dN,dO,dP,dQ,dR,o,I,dS int32
var h,dT,a6,a7,x,ar,a8,as,a9,dU,at,au,dV,ba,dW,dX int32
var bb,bc,dY,bd,be,V,dZ,d0,d1,bf,W,bg,bh,y,p,J int32
var d2,i,d3,bi,bj,z,av,bk,aw,bl,d4,ax,ay,d5,bm,d6 int32
var d7,bn,bo,d8,bp,bq,X,d9,ea,eb,br,Y,bs,bt,A,q int32
var K,ec,j,ed,bu,bv,B,az,bw,aA,bx,ee,aB,aC,ef,by int32
var eg,eh,bz,bA,ei,bB,bC,Z,ej,ek,el,bD,aa,bE,bF,C int32
var r,L,em,k,en,bG,bH,D,aD,bI,aE,bJ,eo,aF,aG,ep int32
var bK,eq,er,bL,bM,es,bN,bO,ab,et,eu,ev,bP,ac,bQ,bR int32
var E,aH,ew,ex,ey,b,c,ez,bS,bT,bU,aI,aJ,bV,bW,bX int32
var aK,N,bY,bZ,b0,ad,O,eA,b1,b2,b3,aL,ae,b4,b5,af int32
var b6,b7,b8,aM,F,b9,ca,P,cb,cc,aN,cd,ce,ag,eB,cf int32
var cg,ah,eC,s,e,f,u,G,ch,eD,eE,eF,eG,eH,ci,aO int32
var eI,eJ,eK,cj,eL,ck,cl,eM,eN,eO,eP,eQ,cm,eR,ai,eS int32
var cn,aP,eT,eU,eV,eW,co,aQ,cp,eX,cq,eY,eZ,e0,cr,cs int32
var aR,ct,g,aS,e1,e2,cu,cv,aj,cw,e3,aT,e4,e5,e6,e7 int32
var e8,e9,fa,fb,cx,fc,fd,fe,aU,ak,ff,cy,fg,cz,fh,fi int32
var fj,fk,fl,fm,fn,fo,v,cA,cB,aV,cC,fp,aW,fq,fr,cD int32
var aX,cE,cF,cG,aY,al,cH,fs,ft,fu,cI,fv,fw,cJ,Q,cK int32
var cL,cM,cN,am,cO,an,cP,cQ,ao,cR,cS,aZ,H,fx,a0,a1 int32
var a2,cT,fy,fz,fA,fB,cU,fC,fD,fE,cV,fF,fG,fH,fI,fJ int32
var fK,fL,cW,fM,fN,fO,fP,fQ,fR,fS,cX,fT,fU,fV,fW,fX int32
var fY,cY,fZ,f0,f1,cZ,n,f2,c0,c1,c2,c3,c4,f3,f4,f5 int32
var c5,f6,c6,c7,f7,f8,R,f9,ga,gb,c8,c9,da,gc,db,gd int32
var ge,dc,gf,dd,de,w,df,gg,gh,gi,gj,gk,gl,a3,gm,gn int32
var dg,dh,gp,gq,gr,gs,gt,gu,di,gv,gw,dj,dk,gx,gy,gz int32
var gA,gB,gC,dl,gD,gE,gF,gG,gH,dm,gI,gJ,dn,do,gK,gL int32
var gM,gN,S,T,gO,a4,ap,dp,dq,dr,gP,gQ,gR,gS,gT,gU int32
var gV,ds,dt,du,gW,gX,gY,dv,gZ,dw,dx,g0,g1,g2,g3,dy int32
var g4,g5,g6,dz,dA,dB,g7,g8,g9,dC,ha,dD,dE,hb,hc,hd int32
var he,hf,hg,hh,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,hs,ht int32
var hu,hv,hw,hx,hy,hz int32
var hA,hB,hC,hD,hE,hF,hG,hH,dF,U int64
var hI,aq,dG,dH,dI float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eM,eO,eU,eY,fb,fh,fj,fl,fn,fq,ft,fz,fD,fH,fK,fN
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fR,fU,fX,f0,f7,f9,gd,gj,gm,gs,gv,gy,gA,gD,gG,gK
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gM,gU,g0,g2,g5,hb,hd,hf,hh,hj,hl,hn,hp,hr,ht,hv
_=hx
dJ=m.G0
dK=m.G4
if dJ-dK<65536{goto F
}
dL=m.G0
t=dL-816
m.G0=t
a5= *_i32(a,uint32(l0)+112)
if a5==0{goto G
}
*_i32(a,uint32(t)+812)=0
*_i32(a,uint32(t)+808)=25895776
l=t+812
d=Fn31920(m,t+72,a5+8)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO=int32(*_u8(a,uint32(d)+8))
if dO!=1{goto b
}
dP= *_i32(a,uint32(d)+32)
if dP!=0{goto b
}
dQ=int32(*_u8(a,uint32(d)+36))
if dQ!=1{goto b
}
dR=int32(*_u8(a,uint32(d)+47))
if dR&1!=0{goto b
}
o=d+520
I=0
dS=m.G0
h=dS-48
m.G0=h
dT= *_i32(a,uint32(o)+8)
a6=int32(*_i16(a,uint32(o)+4))
if a6<I{goto H
}
a7=a6>>5
I:if a7==0{y=I
goto c
}
x=0
ar=I
a8=I
as=I
a9=I
J:if x!=0{goto K
}
dY= *_i32(a,uint32(o)+8)
bd=int32(*_i16(a,uint32(o)+4))
if bd<0{goto L
}
be=bd>>5
M:if be<=0{y=ar
goto c
}
g: *_i32(a,uint32(h)+20)=a9
*_i32(a,uint32(h)+16)=x
*_i32(a,uint32(h)+28)=a8
*_i32(a,uint32(h)+24)=as
hA= *_i64(a,uint32(h)+16)
*_i64(a,uint32(h))=hA
hB= *_i64(a,uint32(h)+24)
*_i64(a,uint32(h)+8)=hB
Fn32357(m,h+32,h,o,l)
a=m.M
V=0
dZ= *_i32(a,uint32(l))
if V<dZ{y=V
goto c
}
d0= *_i32(a,uint32(h)+40)
d1= *_i32(a,uint32(h)+36)
bf= *_i32(a,uint32(h)+32)
W= *_i32(a,uint32(h)+44)
if 0<=W{goto o
}
bg=5
if uint32(W+bg)<uint32(bg){goto o
}
bh=W+15
if 9<uint32(bh){goto p
}
if int32(1)<<(uint(bh)%32)&993==0{goto p
}
y=1
c:m.G0=h+48
if y!=0{goto b
}
p=d+648
J=0
d2=m.G0
i=d2-48
m.G0=i
d3= *_i32(a,uint32(p)+8)
bi=int32(*_i16(a,uint32(p)+4))
if bi<J{goto N
}
bj=bi>>5
O:if bj==0{A=J
goto d
}
z=0
av=J
bk=J
aw=J
bl=J
P:if z!=0{goto Q
}
d8= *_i32(a,uint32(p)+8)
bp=int32(*_i16(a,uint32(p)+4))
if bp<0{goto R
}
bq=bp>>5
S:if bq<=0{A=av
goto d
}
h: *_i32(a,uint32(i)+20)=bl
*_i32(a,uint32(i)+16)=z
*_i32(a,uint32(i)+28)=bk
*_i32(a,uint32(i)+24)=aw
hC= *_i64(a,uint32(i)+16)
*_i64(a,uint32(i))=hC
hD= *_i64(a,uint32(i)+24)
*_i64(a,uint32(i)+8)=hD
Fn32357(m,i+32,i,p,l)
a=m.M
X=0
d9= *_i32(a,uint32(l))
if X<d9{A=X
goto d
}
ea= *_i32(a,uint32(i)+40)
eb= *_i32(a,uint32(i)+36)
br= *_i32(a,uint32(i)+32)
Y= *_i32(a,uint32(i)+44)
if 0<=Y{goto q
}
bs=5
if uint32(Y+bs)<uint32(bs){goto q
}
bt=Y+15
if 9<uint32(bt){goto r
}
if int32(1)<<(uint(bt)%32)&993==0{goto r
}
A=1
d:m.G0=i+48
if A!=0{goto b
}
q=d+172
K=0
ec=m.G0
j=ec-48
m.G0=j
ed= *_i32(a,uint32(q)+8)
bu=int32(*_i16(a,uint32(q)+4))
if bu<K{goto T
}
bv=bu>>5
U:if bv==0{C=K
goto e
}
B=0
az=K
bw=K
aA=K
bx=K
V:if B!=0{goto W
}
ei= *_i32(a,uint32(q)+8)
bB=int32(*_i16(a,uint32(q)+4))
if bB<0{goto X
}
bC=bB>>5
Y:if bC<=0{C=az
goto e
}
i: *_i32(a,uint32(j)+20)=bx
*_i32(a,uint32(j)+16)=B
*_i32(a,uint32(j)+28)=bw
*_i32(a,uint32(j)+24)=aA
hE= *_i64(a,uint32(j)+16)
*_i64(a,uint32(j))=hE
hF= *_i64(a,uint32(j)+24)
*_i64(a,uint32(j)+8)=hF
Fn32357(m,j+32,j,q,l)
a=m.M
Z=0
ej= *_i32(a,uint32(l))
if Z<ej{C=Z
goto e
}
ek= *_i32(a,uint32(j)+40)
el= *_i32(a,uint32(j)+36)
bD= *_i32(a,uint32(j)+32)
aa= *_i32(a,uint32(j)+44)
if 0<=aa{goto s
}
bE=5
if uint32(aa+bE)<uint32(bE){goto s
}
bF=aa+15
if 9<uint32(bF){goto t
}
if int32(1)<<(uint(bF)%32)&993==0{goto t
}
C=1
e:m.G0=j+48
if C!=0{goto b
}
r=d+300
L=0
em=m.G0
k=em-48
m.G0=k
en= *_i32(a,uint32(r)+8)
bG=int32(*_i16(a,uint32(r)+4))
if bG<L{goto Z
}
bH=bG>>5
aa:if bH==0{E=L
goto f
}
D=0
aD=L
bI=L
aE=L
bJ=L
ab:if D!=0{goto ac
}
es= *_i32(a,uint32(r)+8)
bN=int32(*_i16(a,uint32(r)+4))
if bN<0{goto ad
}
bO=bN>>5
ae:if bO<=0{E=aD
goto f
}
j: *_i32(a,uint32(k)+20)=bJ
*_i32(a,uint32(k)+16)=D
*_i32(a,uint32(k)+28)=bI
*_i32(a,uint32(k)+24)=aE
hG= *_i64(a,uint32(k)+16)
*_i64(a,uint32(k))=hG
hH= *_i64(a,uint32(k)+24)
*_i64(a,uint32(k)+8)=hH
Fn32357(m,k+32,k,r,l)
a=m.M
ab=0
et= *_i32(a,uint32(l))
if ab<et{E=ab
goto f
}
eu= *_i32(a,uint32(k)+40)
ev= *_i32(a,uint32(k)+36)
bP= *_i32(a,uint32(k)+32)
ac= *_i32(a,uint32(k)+44)
if 0<=ac{goto u
}
bQ=5
if uint32(ac+bQ)<uint32(bQ){goto u
}
bR=ac+15
if 9<uint32(bR){goto v
}
if int32(1)<<(uint(bR)%32)&993==0{goto v
}
E=1
f:m.G0=k+48
if E==0{goto af
}
b:aH= *_i32(a,uint32(l0)+112)
ew= *_i32(a,uint32(aH)+3476)
*_i32(a,uint32(d)+84)=ew
ex= *_i32(a,uint32(aH)+3460)
*_i32(a,uint32(d)+68)=ex
hI= *_f64(a,uint32(aH)+uint32(_consts[90]))
*_f64(a,uint32(d)+712)=hI
af:ey=m.G0
b=ey-2896
m.G0=b
c=t+8
ez=2
*_u16(a,uint32(c)+4)=uint16(ez)
*_i32(a,uint32(c))=26254004
bS=0
bT= *_i32(a,uint32(d)+56)
bU=100
if bT<bU{goto ag
}
aI=bU
ah:if aI<bS{goto ai
}
aJ=aI
aj:bV=0
bW= *_i32(a,uint32(d)+728)
bX=100
if bW<bX{goto ak
}
aK=bX
al:if aK<bV{goto am
}
N=aK
an:bY=int32(*_u8(a,uint32(d)+60))
bZ= *_i32(a,uint32(d)+52)
b0=100
if bZ<b0{goto ao
}
ad=b0
ap:dF= *_i64(a,uint32(d)+364)
O=Fn35514(m,b+2832,d+372)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
b1=0
b2= *_i32(a,uint32(d)+92)
b3=100
if b2<b3{goto aq
}
aL=b3
ar:if aL<b1{goto as
}
ae=aL
at:b4= *_i32(a,uint32(d)+72)
b5=100
if b4<b5{goto au
}
af=b5
av:b6=0
b7= *_i32(a,uint32(d)+84)
b8=100
if b7<b8{goto aw
}
aM=b8
ax:if aM<b6{goto ay
}
F=aM
az:b9= *_i32(a,uint32(d)+68)
ca=100
if b9<ca{goto aA
}
P=ca
aB:cb= *_i32(a,uint32(d)+96)
cc=100
if cb<cc{goto aC
}
aN=cc
aD:cd= *_i32(a,uint32(d)+76)
ce=100
if cd<ce{goto aE
}
ag=ce
aF:eB=int32(*_u8(a,uint32(d)+45))
cf= *_i32(a,uint32(d)+80)
cg=100
if cf<cg{goto aG
}
ah=cg
aH:eC=int32(*_u8(a,uint32(d)+46))
s=1
*_u8(a,uint32(b)+2828)=uint8(s)
*_u8(a,uint32(b)+2826)=uint8(s)
e=2
*_u16(a,uint32(b)+2764)=uint16(e)
f=26254004
*_i32(a,uint32(b)+2760)=f
*_u16(a,uint32(b)+2700)=uint16(e)
*_i32(a,uint32(b)+2696)=f
*_u16(a,uint32(b)+2636)=uint16(e)
*_i32(a,uint32(b)+2632)=f
*_u16(a,uint32(b)+2572)=uint16(e)
*_i32(a,uint32(b)+2568)=f
u=25857024
*_i32(a,uint32(b)+2564)=u
*_u8(a,uint32(b)+2562)=uint8(s)
*_u16(a,uint32(b)+2500)=uint16(e)
*_i32(a,uint32(b)+2496)=f
*_u16(a,uint32(b)+2436)=uint16(e)
*_i32(a,uint32(b)+2432)=f
*_u16(a,uint32(b)+2372)=uint16(e)
*_i32(a,uint32(b)+2368)=f
*_u16(a,uint32(b)+2308)=uint16(e)
*_i32(a,uint32(b)+2304)=f
*_i32(a,uint32(b)+2300)=u
*_u8(a,uint32(b)+2298)=uint8(s)
*_u16(a,uint32(b)+2236)=uint16(e)
*_i32(a,uint32(b)+2232)=f
*_u16(a,uint32(b)+2172)=uint16(e)
*_i32(a,uint32(b)+2168)=f
*_u16(a,uint32(b)+2108)=uint16(e)
*_i32(a,uint32(b)+2104)=f
*_u16(a,uint32(b)+2044)=uint16(e)
*_i32(a,uint32(b)+2040)=f
*_i32(a,uint32(b)+2036)=u
*_u8(a,uint32(b)+2034)=uint8(s)
*_u16(a,uint32(b)+1972)=uint16(e)
*_i32(a,uint32(b)+1968)=f
*_u16(a,uint32(b)+1908)=uint16(e)
*_i32(a,uint32(b)+1904)=f
*_u16(a,uint32(b)+1844)=uint16(e)
*_i32(a,uint32(b)+1840)=f
*_u16(a,uint32(b)+1780)=uint16(e)
*_i32(a,uint32(b)+1776)=f
*_i32(a,uint32(b)+1772)=u
*_u8(a,uint32(b)+1770)=uint8(s)
*_u16(a,uint32(b)+1708)=uint16(e)
*_i32(a,uint32(b)+1704)=f
*_u16(a,uint32(b)+1644)=uint16(e)
*_i32(a,uint32(b)+1640)=f
*_u16(a,uint32(b)+1580)=uint16(e)
*_i32(a,uint32(b)+1576)=f
*_u16(a,uint32(b)+1516)=uint16(e)
*_i32(a,uint32(b)+1512)=f
*_i32(a,uint32(b)+1508)=u
*_u8(a,uint32(b)+1506)=uint8(s)
*_u16(a,uint32(b)+1444)=uint16(e)
*_i32(a,uint32(b)+1440)=f
*_u16(a,uint32(b)+1380)=uint16(e)
*_i32(a,uint32(b)+1376)=f
*_u16(a,uint32(b)+1316)=uint16(e)
*_i32(a,uint32(b)+1312)=f
*_u16(a,uint32(b)+1252)=uint16(e)
*_i32(a,uint32(b)+1248)=f
*_i32(a,uint32(b)+1244)=u
*_u8(a,uint32(b)+1242)=uint8(s)
*_u16(a,uint32(b)+1180)=uint16(e)
*_i32(a,uint32(b)+1176)=f
*_u16(a,uint32(b)+1116)=uint16(e)
*_i32(a,uint32(b)+1112)=f
*_u16(a,uint32(b)+1052)=uint16(e)
*_i32(a,uint32(b)+1048)=f
*_u16(a,uint32(b)+988)=uint16(e)
*_i32(a,uint32(b)+984)=f
*_i32(a,uint32(b)+980)=u
*_u8(a,uint32(b)+978)=uint8(s)
*_u16(a,uint32(b)+916)=uint16(e)
*_i32(a,uint32(b)+912)=f
*_u16(a,uint32(b)+852)=uint16(e)
*_i32(a,uint32(b)+848)=f
*_u16(a,uint32(b)+788)=uint16(e)
*_i32(a,uint32(b)+784)=f
*_u16(a,uint32(b)+724)=uint16(e)
*_i32(a,uint32(b)+720)=f
*_i32(a,uint32(b)+716)=u
*_i32(a,uint32(b)+712)=25857168
*_u8(a,uint32(b)+710)=uint8(s)
*_u16(a,uint32(b)+648)=uint16(e)
*_i32(a,uint32(b)+644)=f
*_u16(a,uint32(b)+584)=uint16(e)
*_i32(a,uint32(b)+580)=f
*_u16(a,uint32(b)+520)=uint16(e)
*_i32(a,uint32(b)+516)=f
*_u16(a,uint32(b)+456)=uint16(e)
*_i32(a,uint32(b)+452)=f
*_i32(a,uint32(b)+448)=u
G=b+712
ch= *_i32(a,uint32(d)+32)
if ch==0{goto aI
}
eF=1
*_u8(a,uint32(b)+710)=uint8(eF)
Fn32548(m,G,ch,d,l)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH=int32(*_u8(a,uint32(b)+2828))
if eH!=0{goto aJ
}
ci=G
aK:aO=ci
aL:eI= *_i32(a,uint32(aO))
eJ= *_i32(a,uint32(eI)+16)
m.T0[eJ].(func(*base.Module,int32,int32,int32))(m,b+384,aO,256)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
cj=0
eL= *_i32(a,uint32(b)+392)
ck=int32(*_i16(a,uint32(b)+388))
if ck<cj{goto aM
}
cl=ck>>5
aN:eM=Fn35560(m,c,b+384,cj,cl)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO=Fn35521(m,b+384)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
aq= *_f64(a,uint32(d)+712)
eQ= *_i32(a,uint32(c)+8)
cm=int32(*_i16(a,uint32(c)+4))
eR=2
*_u16(a,uint32(b)+388)=uint16(eR)
*_i32(a,uint32(b)+384)=26254004
if aJ!=N{goto aO
}
ai=0
aP:if-1!=ag{goto aQ
}
if base.F64_eq(aq,float64(0))!=0{v=0
goto k
}
if P<0{goto n
}
dG=base.F64_add(aq,aq)
if base.F64_le(dG,float64(1))==0{goto n
}
aR=0
dH=dG
aR:ct=base.B2i32(P<=aR)
if ct==0{goto aS
}
aT:if ct==0{goto n
}
v=0
k:cA=1
cB= *_i32(a,uint32(b)+392)
aV=int32(*_i16(a,uint32(b)+388))
if aV<0{goto aU
}
cC=aV>>5
aV:if cC+v<ae{goto w
}
cF=aV
cG=cB
aW:if bY&cA!=0{goto aX
}
aY=1
aY:al=0-v
if al<F{goto aZ
}
cJ=cF
Q=v
cK=cG
a0:cL=base.I32_extend16_s(cJ)
if cL<0{goto a1
}
cM=cL>>5
a2:cN=cM+Q
if cN<aY{goto a3
}
am=cN
a4:if af!=100{goto a5
}
an=am
a6:if P!=100{goto a7
}
ao=Q
a8:if ao<an{goto a9
}
ba:if-1==ah{goto x
}
fT=69
*_u16(a,uint32(b)+320)=uint16(fT)
fU=Fn35502(m,c,b+320,0,1)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if eC&1!=0{goto bb
}
bc:if ah<=0{goto x
}
cY=ah
bd:fZ=48
*_u16(a,uint32(b)+320)=uint16(fZ)
f0=Fn35502(m,c,b+320,0,1)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
cZ=cY-1
if cZ!=0{cY=cZ
goto bd
}
x:if cm<0{goto be
}
n=cm>>5
bf:f2= *_i32(a,uint32(c)+8)
c0=int32(*_i16(a,uint32(c)+4))
c1=int32(*_u8(a,uint32(b)+2828))
if c1!=0{goto bg
}
c2=G
bh:c3=0
if c1!=0{goto bi
}
c4=264
bj:f3= *_i32(a,uint32(b+448+c4))
f4= *_i32(a,uint32(f3)+16)
m.T0[f4].(func(*base.Module,int32,int32,int32))(m,b+320,c2,c3)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
c5=0
f6= *_i32(a,uint32(b)+328)
c6=int32(*_i16(a,uint32(b)+324))
if c6<c5{goto bk
}
c7=c6>>5
bl:f7=Fn35560(m,c,b+320,c5,c7)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if c0<0{goto bm
}
R=c0>>5
bn:f9=Fn35521(m,b+320)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if ad<=0{a4=R
ap=n
goto y
}
if base.I32_wrap_i64(dF)&1!=0{a4=R
ap=n
goto y
}
gb= *_i32(a,uint32(c)+8)
c8=int32(*_i16(a,uint32(c)+4))
if c8<0{goto bo
}
c9=c8>>5
bp:if c9<ad{goto bq
}
w=R
br:switch base.I32_wrap_i64(int64(uint64(dF)>>32)){case 0:goto bs
case 1:goto bt
case 2:goto bu
case 3:goto bv
default:S=w
T=n
}
l:gO= *_i32(a,uint32(l))
if 0<gO{goto z
}
a4=S
ap=T
y:dp=int32(*_u8(a,uint32(b)+2828))
if dp!=0{goto bw
}
dq=G
bx:if dp!=0{goto by
}
dr=264
bz:gP= *_i32(a,uint32(b+448+dr))
gQ= *_i32(a,uint32(gP)+28)
gR=m.T0[gQ].(func(*base.Module,int32)int32)(m,dq)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if gR==0{goto z
}
gT=59
*_u16(a,uint32(b)+320)=uint16(gT)
gU=Fn35502(m,c,b+320,0,1)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
ds=int32(*_u8(a,uint32(b)+2828))
if ds!=0{goto bA
}
dt=G
bB:if ds!=0{goto bC
}
du=264
bD:gW= *_i32(a,uint32(b+448+du))
gX= *_i32(a,uint32(gW)+16)
m.T0[gX].(func(*base.Module,int32,int32,int32))(m,b+320,dt,768)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
dv=0
gZ= *_i32(a,uint32(b)+328)
dw=int32(*_i16(a,uint32(b)+324))
if dw<dv{goto bE
}
dx=dw>>5
bF:g0=Fn35560(m,c,b+320,dv,dx)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2=Fn35521(m,b+320)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
dy=Fn35514(m,b+320,c)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
g5=Fn35560(m,c,dy,ap,a4-ap)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
dz=int32(*_u8(a,uint32(b)+2828))
if dz!=0{goto bG
}
dA=G
bH:if dz!=0{goto bI
}
dB=264
bJ:g7= *_i32(a,uint32(b+448+dB))
g8= *_i32(a,uint32(g7)+16)
m.T0[g8].(func(*base.Module,int32,int32,int32))(m,b+256,dA,512)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
dC=0
ha= *_i32(a,uint32(b)+264)
dD=int32(*_i16(a,uint32(b)+260))
if dD<dC{goto bK
}
dE=dD>>5
bL:hb=Fn35560(m,c,b+256,dC,dE)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
hd=Fn35521(m,b+256)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf=Fn35521(m,dy)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
z:hh=Fn35521(m,b+384)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
hj=Fn31912(m,G)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
*_i32(a,uint32(b)+448)=25857024
hl=Fn35521(m,b+644)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
hn=Fn35521(m,b+580)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
hp=Fn35521(m,b+516)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
hr=Fn35521(m,b+452)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
ht=Fn35521(m,O)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
m.G0=b+2896
hv=Fn35529(m,l1,t+8)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
hx=Fn35521(m,t+8)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
Fn31911(m,d)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
bM:m.G0=t+816
return l1
F:base.Wasm_trap_unreachable()
for{}
G:Fn35503(m,l1)
a=m.M
dM=m.ExcPending
if dM==0{goto bM
}
a:return 0
H:a7=dT
goto I
bN:y=V
goto c
K:switch as{case 0:default:goto g
case 2:goto bO
}
dX= *_i32(a,uint32(o)+8)
bb=int32(*_i16(a,uint32(o)+4))
if bb<0{goto bP
}
bc=bb>>5
bQ:if x<bc{goto g
}
y=ar
goto c
bO:dU= *_i32(a,uint32(o)+8)
at=int32(*_i16(a,uint32(o)+4))
if at<0{goto bR
}
au=at>>5
bS:if uint32(au)<=uint32(x){goto g
}
if x!=au-1{goto g
}
dV= *_i32(a,uint32(o)+16)
if at&2!=0{goto bT
}
ba=dV
bU:dW=int32(*_u16(a,uint32(x<<1+ba)))
if dW!=39{goto g
}
y=0
goto c
bR:au=dU
goto bS
bT:ba=d+526
goto bU
bP:bc=dX
goto bQ
L:be=dY
goto M
o:if 0<=bf{x=bf
ar=V
a8=W
as=d0
a9=d1
goto J
}
goto bN
p:base.Wasm_trap_unreachable()
for{}
N:bj=d3
goto O
bV:A=X
goto d
Q:switch aw{case 0:default:goto h
case 2:goto bW
}
d7= *_i32(a,uint32(p)+8)
bn=int32(*_i16(a,uint32(p)+4))
if bn<0{goto bX
}
bo=bn>>5
bY:if z<bo{goto h
}
A=av
goto d
bW:d4= *_i32(a,uint32(p)+8)
ax=int32(*_i16(a,uint32(p)+4))
if ax<0{goto bZ
}
ay=ax>>5
b0:if uint32(ay)<=uint32(z){goto h
}
if z!=ay-1{goto h
}
d5= *_i32(a,uint32(p)+16)
if ax&2!=0{goto b1
}
bm=d5
b2:d6=int32(*_u16(a,uint32(z<<1+bm)))
if d6!=39{goto h
}
A=0
goto d
bZ:ay=d4
goto b0
b1:bm=d+654
goto b2
bX:bo=d7
goto bY
R:bq=d8
goto S
q:if 0<=br{z=br
av=X
bk=Y
aw=ea
bl=eb
goto P
}
goto bV
r:base.Wasm_trap_unreachable()
for{}
T:bv=ed
goto U
b3:C=Z
goto e
W:switch aA{case 0:default:goto i
case 2:goto b4
}
eh= *_i32(a,uint32(q)+8)
bz=int32(*_i16(a,uint32(q)+4))
if bz<0{goto b5
}
bA=bz>>5
b6:if B<bA{goto i
}
C=az
goto e
b4:ee= *_i32(a,uint32(q)+8)
aB=int32(*_i16(a,uint32(q)+4))
if aB<0{goto b7
}
aC=aB>>5
b8:if uint32(aC)<=uint32(B){goto i
}
if B!=aC-1{goto i
}
ef= *_i32(a,uint32(q)+16)
if aB&2!=0{goto b9
}
by=ef
ca:eg=int32(*_u16(a,uint32(B<<1+by)))
if eg!=39{goto i
}
C=0
goto e
b7:aC=ee
goto b8
b9:by=d+178
goto ca
b5:bA=eh
goto b6
X:bC=ei
goto Y
s:if 0<=bD{B=bD
az=Z
bw=aa
aA=ek
bx=el
goto V
}
goto b3
t:base.Wasm_trap_unreachable()
for{}
Z:bH=en
goto aa
cb:E=ab
goto f
ac:switch aE{case 0:default:goto j
case 2:goto cc
}
er= *_i32(a,uint32(r)+8)
bL=int32(*_i16(a,uint32(r)+4))
if bL<0{goto cd
}
bM=bL>>5
ce:if D<bM{goto j
}
E=aD
goto f
cc:eo= *_i32(a,uint32(r)+8)
aF=int32(*_i16(a,uint32(r)+4))
if aF<0{goto cf
}
aG=aF>>5
cg:if uint32(aG)<=uint32(D){goto j
}
if D!=aG-1{goto j
}
ep= *_i32(a,uint32(r)+16)
if aF&2!=0{goto ch
}
bK=ep
ci:eq=int32(*_u16(a,uint32(D<<1+bK)))
if eq!=39{goto j
}
E=0
goto f
cf:aG=eo
goto cg
ch:bK=d+306
goto ci
cd:bM=er
goto ce
ad:bO=es
goto ae
u:if 0<=bP{D=bP
aD=ab
bI=ac
aE=eu
bJ=ev
goto ab
}
goto cb
v:base.Wasm_trap_unreachable()
for{}
ag:aI=bT
goto ah
ai:aJ=bS
goto aj
ak:aK=bW
goto al
am:N=bV
goto an
ao:ad=bZ
goto ap
aq:aL=b2
goto ar
as:ae=b1
goto at
au:af=b4
goto av
aw:aM=b7
goto ax
ay:F=b6
goto az
aA:P=b9
goto aB
aC:aN=cb
goto aD
aE:ag=cd
goto aF
aG:ah=cf
goto aH
aI:Fn32547(m,b+448,d,l)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=1
*_u8(a,uint32(b)+2828)=uint8(eE)
aO=b+448
goto aL
aJ:ci=b+448
goto aK
aM:cl=eL
goto aN
aO:ai=aJ
goto aP
aQ:eS= *_i32(a,uint32(b)+392)
cn=int32(*_i16(a,uint32(b)+388))
if cn<0{goto cj
}
aP=cn>>5
ck:if aP<aN{goto A
}
cp=aP
cl:if ag<=cp{goto cm
}
cn:eX=35
*_u16(a,uint32(b)+320)=uint16(eX)
cq=0
eY=Fn35502(m,b+384,b+320,cq,1)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e0= *_i32(a,uint32(b)+392)
cr=int32(*_i16(a,uint32(b)+388))
if cr<0{goto co
}
cs=cr>>5
cp:if cs<ag{goto cn
}
v=cq
goto k
cj:aP=eS
goto ck
A:eT=64
*_u16(a,uint32(b)+320)=uint16(eT)
eU=Fn35502(m,b+384,b+320,0,1)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW= *_i32(a,uint32(b)+392)
co=int32(*_i16(a,uint32(b)+388))
if co<0{goto cq
}
aQ=co>>5
cr:if aQ<aN{goto A
}
cp=aQ
goto cl
cq:aQ=eW
goto cr
cm:v=0
goto k
co:cs=e0
goto cp
n:g=b+320
U=0
*_i64(a,uint32(g)+8)=U
aS=0
*_u8(a,uint32(g)+4)=uint8(aS)
*_u16(a,uint32(g)+16)=uint16(aS)
*_i64(a,uint32(g)+24)=U
*_i64(a,uint32(g)+32)=U
*_i64(a,uint32(g)+40)=U
*_i64(a,uint32(g)+48)=U
*_u16(a,uint32(g)+56)=uint16(aS)
*_i32(a,uint32(g))=25855028
Fn32429(m,g,aq)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
Fn32434(m,g)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
cu= *_i32(a,uint32(g)+40)
cv= *_i32(a,uint32(g)+8)
if cu<cv{goto cs
}
aj=cv
ct:cw=0-aj
e3=m.G0
aT=e3-16
m.G0=aT
e4= *_i32(a,uint32(g)+12)
if e4==0{goto B
}
e5= *_i32(a,uint32(g)+8)
e6=Fn34595(m,e5,cw,b+328)
a=m.M
e7= *_i32(a,uint32(g)+32)
e8=Fn34595(m,e7,cw,b+352)
a=m.M
if(e6|e8)&255!=0{goto B
}
e9= *_i32(a,uint32(g)+8)
fa= *_i32(a,uint32(g)+12)
fb=Fn34595(m,e9,fa,aT+12)
a=m.M
B:m.G0=aT+16
cx=ae-aj
fc= *_i32(a,uint32(g)+36)
if fc<cx{goto cu
}
cv:Fn32437(m,b+256,g)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe= *_i32(a,uint32(b)+264)
aU=int32(*_i16(a,uint32(b)+260))
if aU<0{goto cw
}
ak=aU>>5
cx:if ak==0{goto C
}
ff= *_i32(a,uint32(b)+272)
if aU&2!=0{goto cy
}
cy=ff
cz:fg=int32(*_u16(a,uint32(cy)))
if fg!=45{goto C
}
cz=1
fh=Fn35560(m,b+384,b+256,cz,ak-cz)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
cA:fl=Fn35521(m,b+256)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
fn=Fn32393(m,g)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
v=aj
goto k
aS:dI=base.F64_mul(dH,float64(10))
if base.F64_le(dI,float64(1))!=0{aR=aR+1
dH=dI
goto aR
}
goto aT
cs:aj=cu
goto ct
cu: *_i32(a,uint32(g)+36)=cx
goto cv
C:fj=Fn35560(m,b+384,b+256,0,ak)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto cA
cw:ak=fe
goto cx
cy:cy=b+262
goto cz
aU:cC=cB
goto aV
w:fp=48
*_u16(a,uint32(b)+320)=uint16(fp)
aW=0
fq=Fn35518(m,b+384,aW,aW,b+320,aW,1)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
cD= *_i32(a,uint32(b)+392)
aX=int32(*_i16(a,uint32(b)+388))
if aX<0{goto cB
}
cE=aX>>5
cC:if cE+v<ae{goto w
}
cF=aX
cG=cD
goto aW
cB:cE=cD
goto cC
aX:aY=N+ai+cA
goto aY
aZ:cH=al
cD:fs=48
*_u16(a,uint32(b)+320)=uint16(fs)
ft=Fn35502(m,b+384,b+320,0,1)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
cI=cH+1
if cI<F{cH=cI
goto cD
}
fv= *_i32(a,uint32(b)+392)
fw=int32(*_u16(a,uint32(b)+388))
cJ=fw
Q=0-F
cK=fv
goto a0
a1:cM=cK
goto a2
a3:am=aY
goto a4
a5:if am<af{goto cE
}
cO=am
cF:an=cO
goto a6
cE:cO=af
goto cF
a7:cP=0-P
if cP<Q{goto cG
}
cQ=Q
cH:ao=cQ
goto a8
cG:cQ=cP
goto cH
a9:cR=0
if F<al{goto cI
}
cS=al
cJ:aZ=v+cS-F-an
H=an-1
cK:fx= *_i32(a,uint32(b)+392)
a0=int32(*_i16(a,uint32(b)+388))
if a0<0{goto cL
}
a1=a0>>5
cM:a2=a1+aZ
cT=0
if base.B2i32(cT<=a2)&base.B2i32(a2<a1)==cT{goto cN
}
fB= *_i32(a,uint32(b)+400)
if a0&2!=0{goto cO
}
cU=fB
cP:fC=int32(*_u16(a,uint32(a2<<1+cU)))
*_u16(a,uint32(b)+320)=uint16(fC)
fD=Fn35502(m,c,b+320,0,1)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
cQ:cV=0
if base.B2i32(H==cV)&(base.B2i32(ao<cR)|eB)==cV{goto D
}
fF=int32(*_u8(a,uint32(d)+47))
if fF==1{goto cR
}
fJ=46
*_u16(a,uint32(b)+320)=uint16(fJ)
fK=Fn35502(m,c,b+320,0,1)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
D:if bY&1==0{goto m
}
cW=H+(cR-ai)
if H+1<2{goto E
}
if cW!=0{goto E
}
fM=44
*_u16(a,uint32(b)+320)=uint16(fM)
fN=Fn35502(m,c,b+320,0,1)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
E:if H<=ai{goto m
}
if N<=0{goto m
}
fP=base.I32_rem_u_s(cW,N)
if fP!=0{goto m
}
fQ=44
*_u16(a,uint32(b)+320)=uint16(fQ)
fR=Fn35502(m,c,b+320,0,1)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
m:cX=1
if ao<H{aZ=aZ+cX
H=H-cX
goto cK
}
goto ba
cI:cS=F
goto cJ
cL:a1=fx
goto cM
cN:fy=35
*_u16(a,uint32(b)+320)=uint16(fy)
fz=Fn35502(m,c,b+320,0,1)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
goto cQ
cO:cU=b+390
goto cP
cR:fG=164
*_u16(a,uint32(b)+320)=uint16(fG)
fH=Fn35502(m,c,b+320,0,1)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
goto D
bb:fW=43
*_u16(a,uint32(b)+320)=uint16(fW)
fX=Fn35502(m,c,b+320,0,1)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
goto bc
be:n=eQ
goto bf
bg:c2=b+448
goto bh
bi:c4=c3
goto bj
bk:c7=f6
goto bl
bm:R=f2
goto bn
bo:c9=gb
goto bp
bq:da=R
cS:gc=35
*_u16(a,uint32(b)+320)=uint16(gc)
db=0
gd=Fn35518(m,c,n,db,b+320,db,1)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
dc=da+1
gf= *_i32(a,uint32(c)+8)
dd=int32(*_i16(a,uint32(c)+4))
if dd<0{goto cT
}
de=dd>>5
cU:if de<ad{da=dc
goto cS
}
w=dc
goto br
cT:de=gf
goto cU
bv:gF=42
*_u16(a,uint32(b)+320)=uint16(gF)
gG=Fn35502(m,c,b+320,0,1)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
dm=Fn35514(m,b,O)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
gJ= *_i32(a,uint32(c)+8)
dn=int32(*_i16(a,uint32(c)+4))
if dn<0{goto cV
}
do=dn>>5
cW:gK=Fn32681(m,dm,c,do)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
gM=Fn35521(m,dm)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
S=w
T=n
goto l
bu:dk=Fn35514(m,b- -64,O)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
gy=Fn32681(m,dk,c,w)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
gA=Fn35521(m,dk)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC=42
*_u16(a,uint32(b)+320)=uint16(gC)
dl=0
gD=Fn35518(m,c,w,dl,b+320,dl,1)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
S=w
T=n
goto l
bt:dh=Fn35514(m,b+128,O)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq=Fn32681(m,dh,c,n)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
gs=Fn35521(m,dh)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
gu=42
*_u16(a,uint32(b)+320)=uint16(gu)
di=0
gv=Fn35518(m,c,n,di,b+320,di,1)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
dj=gq+1
S=dj+w
T=dj+n
goto l
bs:df=Fn35514(m,b+192,O)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
gh=Fn32681(m,df,c,0)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
gj=Fn35521(m,df)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
gl=42
*_u16(a,uint32(b)+320)=uint16(gl)
a3=0
gm=Fn35518(m,c,a3,a3,b+320,a3,1)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
dg=gh+1
S=dg+w
T=dg+n
goto l
cV:do=gJ
goto cW
bw:dq=b+448
goto bx
by:dr=0
goto bz
bA:dt=b+448
goto bB
bC:du=0
goto bD
bE:dx=gZ
goto bF
bG:dA=b+448
goto bH
bI:dB=0
goto bJ
bK:dE=ha
goto bL
}
func Fn32527(m*base.Module,l0 int32,l1 int32,l2 int32)int32{base.Wasm_trap_unreachable()
for{}
}
func Fn33617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var cy,j5,j6,j7,b,j8,eL,r,c,eM,cz,eN,eO,cA,aS,bL int32
var j9,x,s,ka,eP,kb,eQ,eR,kc,eS,kd,eT,eU,ke,eV,kf int32
var eW,eX,eY,kg,kh,cB,aT,ki,eZ,e0,e1,kj,e2,bM,e3,cC int32
var kk,e4,cD,e5,kl,e6,cE,e7,km,cF,e8,kn,e9,fa,ao,ko int32
var cG,kp,fb,fc,aU,l,v,fd,aF,cH,fe,d,ff,kq,kr,E int32
var ks,cI,kt,bN,fg,fh,ku,kv,kw,kx,ky,kz,kA,aV,kB,aG int32
var y,kC,fi,kD,fj,fk,kE,kF,cJ,aW,kG,fl,fm,fn,kH,fo int32
var bO,fp,cK,kI,fq,cL,fr,kJ,fs,cM,ft,kK,cN,fu,kL,fv int32
var fw,aX,kM,kN,kO,kP,aY,kQ,aH,z,kR,fx,kS,fy,fz,kT int32
var kU,cO,aZ,kV,fA,fB,fC,kW,fD,bP,fE,cP,kX,fF,cQ,fG int32
var kY,fH,cR,fI,kZ,cS,fJ,k0,fK,fL,a0,k1,k2,k3,k4,a1 int32
var a2,k5,g,U,k6,cT,cU,fM,k7,fN,fO,fP,fQ,fR,cV,bj int32
var k8,n,fS,k9,la,cW,bQ,lb,fT,cX,cY,a3,lc,cZ,fU,fV int32
var ld,fW,le,fX,fY,c0,fZ,c1,f0,lf,bR,f1,f2,bk,f3,c2 int32
var lg,c3,f4,lh,f5,f6,c4,f7,li,f8,V,W,X,bl,f9,ga int32
var c5,bS,lj,F,lk,gb,gc,c6,ll,gd,c7,c8,bm,ge,lm,gf int32
var c9,gg,bT,gh,gi,bn,gj,gk,gl,ln,gm,bU,da,bV,Y,ap int32
var aq,ar,gn,gp,gq,lo,gr,db,dc,lp,gs,bo,lq,lr,G,ls int32
var dd,lt,bW,gt,gu,lu,lv,lw,lx,ly,lz,lA,aI,a4,bX,lB int32
var h,lC,Z,lD,de,df,gv,lE,gw,gx,gy,gz,gA,dg,bp,lF int32
var o,gB,lG,lH,dh,bY,lI,gC,di,dj,a5,lJ,dk,gD,gE,lK int32
var gF,lL,gG,gH,dl,gI,dm,gJ,lM,bZ,gK,gL,bq,gM,dn,lN int32
var do,gN,lO,gO,gP,dp,gQ,lP,gR,aa,ab,ac,br,gS,gT,dq int32
var b0,lQ,H,lR,gU,gV,dr,lS,gW,ds,dt,bs,gX,lT,gY,du int32
var gZ,b1,g0,g1,bt,g2,g3,g4,lU,g5,b2,dv,b3,ad,as,at int32
var au,g6,g7,g8,lV,g9,dw,dx,lW,lX,ha,aJ,lY,lZ,l6,I int32
var l7,dy,l8,b4,hb,hc,l9,ma,mb,mc,md,me,mf,dz,b5,mg int32
var mh,A,mi,mj,hd,mk,he,b6,bu,hf,ml,hg,mm,hh,bv,mn int32
var dA,bw,dB,hi,mo,hj,dC,mp,hk,mq,dD,hl,mr,dE,ms,mt int32
var mu,mv,mw,mx,my,dF,ae,bx,b7,mz,mA,mB,mC,af,mD,mE int32
var b8,hm,mF,hn,b9,by,ho,mG,hp,mH,hq,bz,mI,ca,bA,dG int32
var hr,mJ,hs,dH,ht,mK,mL,mM,mN,mO,mP,mQ,mR,dI,mS,mT int32
var mU,mV,mW,mX,mY,mZ,m0,m1,m2,m3,m4,m5,m6,m7,m8,m9 int32
var aK,dJ,cb,na,hu,nb,nc,J,nd,ne,hv,nf,hw,hx,bB,dK int32
var hy,ng,hz,nh,hA,ni,hB,nj,hC,cc,cd,hD,hE,nk,hF,nl int32
var nm,ag,hG,hH,nn,no,np,nq,hI,nr,ns,nt,nu,nv,nw,nx int32
var hJ,hK,ny,nz,nA,nB,nC,nD,nE,dL,nF,hL,nG,dM,hM,nH int32
var dN,nI,nJ,nK,nL,ce,cf,cg,nM,nN,nO,aL,a6,a7,nP,nQ int32
var nR,p,e,B,K,nS,dO,nT,ch,hN,hO,nU,nV,nW,nX,nY int32
var nZ,n0,n1,hP,f,hQ,hR,n2,n3,aM,a8,ci,n4,i,n5,ah int32
var n6,dP,dQ,hS,n7,hT,hU,hV,hW,hX,dR,bC,n8,q,hY,n9 int32
var oa,dS,cj,ob,hZ,dT,dU,a9,oc,dV,h0,h1,od,h2,oe,h3 int32
var h4,dW,h5,dX,h6,of,ck,h7,h8,bD,h9,dY,og,dZ,ia,oh int32
var ib,ic,d0,id,oi,ie,ai,aj,ak,bE,ig,ih,d1,cl,oj,L int32
var ok,ii,ij,d2,ol,ik,d3,d4,bF,il,om,im,d5,in,cm,io int32
var ip,bG,iq,ir,is,on,it,cn,d6,co,al,av,aw,ax,iu,iv int32
var iw,oo,ix,d7,d8,op,oq,iy,bH,or,d9,os,ot,ou,N,ay int32
var iz,ea,ba,cp,ov,C,t,ow,iA,ox,iB,iC,oy,iD,oz,iE int32
var iF,oA,iG,oB,iH,iI,iJ,oC,oD,eb,bb,oE,iK,iL,iM,oF int32
var iN,cq,iO,ec,oG,iP,ed,iQ,oH,iR,ee,iS,oI,ef,iT,oJ int32
var iU,iV,bc,oK,eg,oL,oM,oN,O,az,eh,bd,cr,oO,D,u int32
var oP,iW,oQ,iX,iY,oR,iZ,oS,i0,i1,oT,i2,oU,i3,i4,i5 int32
var oV,oW,ei,be,oX,i6,i7,i8,oY,i9,cs,ja,ej,oZ,jb,ek int32
var jc,o0,jd,el,je,o1,em,jf,o2,jg,jh,bf,o3,en,o4,o5 int32
var o6,P,aA,bI,ji,o7,o8,Q,o9,jj,eo,jk,jl,pa,jm,bJ int32
var ep,jn,pb,jo,pc,jp,pd,jq,pe,jr,eq,er,js,jt,pf,ju int32
var bg,ct,pg,ph,pi,jv,pj,es,jw,pk,pl,pm,pn,po,pp,et int32
var cu,cv,cw,cx,pq,pr,ps,jx,jy,jz,jA,R,aN,aO,jB,pt int32
var pu,pv,pw,w,px,py,jC,pz,jD,jE,jF,eu,jG,bK,pA,jH int32
var pB,jI,pC,jJ,pD,jK,ev,ew,jL,jM,pE,jN,ex,jO,jP,ey int32
var ez,pF,pG,pH,jQ,pI,eA,jR,eB,pJ,pK,pL,jS,jT,eC,eD int32
var eE,pM,pN,pO,S,aB,aC,eF,jU,pP,pQ,pR,pS,pT,pU,pV int32
var jV,pW,jW,pX,pY,jX,pZ,p0,p1,am,aP,aQ,p2,p3,p4,p5 int32
var jY,jZ,p6,p7,T,aD,aE,p8,p9,qa,j0,j1,qb,qc,aR,bh int32
var bi,qd,j2,j3,qe,qf,qg,qh,j4,an,qi,qj,j,k,qk,ql int32
var eG,eH int32
var qm,eI,qn,eJ,qo,eK int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=kw,lw,mb,mn,mI,nt,nv,nW,pg,pF,pZ,p2,p6,qb,qi,qk
cy=0
j5=m.G0
j6=m.G4
if j5-j6<65536{goto aA
}
j7=m.G0
b=j7-304
m.G0=b
if l5!=0{goto aB
}
aC:j8= *_i32(a,uint32(l2)+8)
eL=int32(*_i16(a,uint32(l2)+4))
if eL<0{goto aD
}
r=eL>>5
aE:c= *_i32(a,uint32(l3)+4)
if 3<uint32(l1){goto R
}
if l1==2{goto R
}
*_i32(a,uint32(b)+236)= -1
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+228)=25935596
eO=cy
aF:cA=0
*_u8(a,uint32(b)+96)=uint8(cA)
aS=b+228
bL=b+96
j9=m.G0
x=j9-16
m.G0=x
s= *_i32(a,uint32(aS)+4)
*_i32(a,uint32(x)+12)=cA
if bL==cA{goto aG
}
eR=0
*_u8(a,uint32(bL))=uint8(eR)
kc=Fn33625(m,l0,l2,s,x+12)
a=m.M
eS= *_i32(a,uint32(x)+12)
if eS<=eR{goto aH
}
kd=1
*_u8(a,uint32(bL))=uint8(kd)
eT=kc
eU=eS
aI: *_i32(a,uint32(aS)+4)=s+eU
ao=eT
n:m.G0=x+16
ko= *_i32(a,uint32(b)+236)
if ko== -1{goto aJ
}
fb= -1
fc=2147483647
aK:aU=ao
l=fb
v=96
fd=eO
aF=fc
aL:cH=0
*_i32(a,uint32(b)+224)=cH
fe=l4&2
d=b+96
ff=b+160
*_u16(a,uint32(d)+4)=uint16(cH)
*_i32(a,uint32(d))=26254004
if ff==cH{goto aM
}
kr=0
*_i32(a,uint32(d)+16)=ff
*_u16(a,uint32(d)+4)=uint16(kr)
*_i32(a,uint32(d)+12)=32
aN:switch l1{case 0:dH=1
goto B
case 1:goto aO
case 2:goto aP
case 3:dz=6
goto S
case 4:goto aQ
case 5:goto aR
case 6:goto aS
case 7,9,11,13,15:goto aT
case 8,10,12,14,16:goto aU
case 17:goto aV
case 18:goto aW
case 19:goto aX
default:p=aU
e=l
B=v
}
c:if c<e{goto aY
}
n1=int32(*_u16(a,uint32(l1<<1)+uint32(_consts[91])))
hP=32
f=b+hP
hQ=b+240
hR=0
*_u16(a,uint32(f)+4)=uint16(hR)
*_i32(a,uint32(f))=26254004
if hQ==hR{goto aZ
}
n3=0
*_i32(a,uint32(f)+16)=hQ
*_u16(a,uint32(f)+4)=uint16(n3)
*_i32(a,uint32(f)+12)=hP
a0:if 19<uint32(l1){N=e
ay=aF
goto o
}
if r<=e{N=e
ay=aF
goto o
}
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
aM=0
*_u8(a,uint32(b)+28)=uint8(aM)
a8=b+228
ci=b+28
n4=m.G0
i=n4-32
m.G0=i
if ci!=0{goto a1
}
a2:ah= *_i32(a,uint32(a8)+4)
n6= *_i32(a,uint32(l2)+8)
dP=int32(*_i16(a,uint32(l2)+4))
if dP<0{goto a3
}
dQ=dP>>5
a4:if dQ<=ah{goto a5
}
if uint32(dQ)<=uint32(ah){goto a6
}
hS=1
n7= *_i32(a,uint32(l2)+16)
if dP&2!=0{goto a7
}
hT=n7
a8:hU=int32(*_u16(a,uint32(ah<<(uint(hS)%32)+hT)))
if hU&65503==90{goto a9
}
switch hU-43{case 0:hV=hS
goto T
default:case 2:goto ba
}
a6: *_i32(a,uint32(a8)+8)=ah
bH=aM
C:m.G0=i+32
or= *_i32(a,uint32(b)+236)
if or!= -1{N=e
ay=aF
goto o
}
d9= *_i32(a,uint32(b)+232)
if d9==r{goto U
}
os=int32(*_u8(a,uint32(b)+28))
if os!=0{goto U
}
if d9<=e{N=e
ay=aF
goto o
}
Fn35503(m,f)
a=m.M
ot=m.ExcPending
if ot!=0{goto a
}
ou= *_i32(a,uint32(b)+232)
N=ou
ay=bH
o:iz=n1|B
if r<=N{O=N
az=ay
goto p
}
if iz&32!=0{O=N
az=ay
goto p
}
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
ea=0
*_u8(a,uint32(b)+28)=uint8(ea)
ba=b+228
cp=b+28
ov=m.G0
C=ov-16
m.G0=C
t= *_i32(a,uint32(ba)+4)
*_i32(a,uint32(C)+12)=ea
if cp==ea{goto bb
}
iC=0
*_u8(a,uint32(cp))=uint8(iC)
oy=Fn33625(m,l0,l2,t,C+12)
a=m.M
iD= *_i32(a,uint32(C)+12)
if iD<=iC{goto bc
}
oz=1
*_u8(a,uint32(cp))=uint8(oz)
iE=oy
iF=iD
bd: *_i32(a,uint32(ba)+4)=t+iF
bc=iE
q:m.G0=C+16
oK= *_i32(a,uint32(b)+236)
if oK!= -1{O=N
az=ay
goto p
}
eg= *_i32(a,uint32(b)+232)
if eg==r{goto V
}
oL=int32(*_u8(a,uint32(b)+28))
if oL!=0{goto V
}
if eg<=N{O=N
az=ay
goto p
}
Fn35503(m,f)
a=m.M
oM=m.ExcPending
if oM!=0{goto a
}
oN= *_i32(a,uint32(b)+232)
O=oN
az=bc
p:if r<=O{P=O
aA=az
goto r
}
if iz&64!=0{P=O
aA=az
goto r
}
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
eh=0
*_u8(a,uint32(b)+28)=uint8(eh)
bd=b+228
cr=b+28
oO=m.G0
D=oO-16
m.G0=D
u= *_i32(a,uint32(bd)+4)
*_i32(a,uint32(D)+12)=eh
if cr==eh{goto be
}
iY=0
*_u8(a,uint32(cr))=uint8(iY)
oR=Fn33625(m,l0,l2,u,D+12)
a=m.M
iZ= *_i32(a,uint32(D)+12)
if iZ<=iY{goto bf
}
oS=1
*_u8(a,uint32(cr))=uint8(oS)
i0=oR
i1=iZ
bg: *_i32(a,uint32(bd)+4)=u+i1
bf=i0
s:m.G0=D+16
o3= *_i32(a,uint32(b)+236)
if o3!= -1{P=O
aA=az
goto r
}
en= *_i32(a,uint32(b)+232)
if en==r{goto W
}
o4=int32(*_u8(a,uint32(b)+28))
if o4!=0{goto W
}
if en<=O{P=O
aA=az
goto r
}
Fn35503(m,f)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
o6= *_i32(a,uint32(b)+232)
P=o6
aA=bf
r:bI=0
if l4&1==bI{goto bh
}
if r<=P{goto bi
}
ji= *_i32(a,uint32(l0)+116)
o7= *_i32(a,uint32(ji))
o8= *_i32(a,uint32(o7)+60)
Q=m.T0[o8].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ji,l2,c,118,b+224)
a=m.M
o9=m.ExcPending
if o9!=0{goto a
}
jj= *_i32(a,uint32(b)+224)
if 0<jj{goto bj
}
eo= -1
if Q==0{goto bk
}
jk= -1
jl= *_i32(a,uint32(Q)+4)
if jl==0{goto bl
}
pa= *_i32(a,uint32(jl)+4)
jm=pa
bm:if jm<=0{bg=jk
ct=eo
goto X
}
bJ=0
ep=jk
jn=eo
bn:pb= *_i32(a,uint32(Q)+4)
jo=Fn35883(m,pb,bJ)
a=m.M
if jo==0{goto bo
}
pc= *_i32(a,uint32(jo)+68)
jp=pc
bp:if ep<jp+c{goto bq
}
eq=ep
er=jn
br:js=bJ+1
jt= *_i32(a,uint32(Q)+4)
if jt==0{goto bs
}
pf= *_i32(a,uint32(jt)+4)
ju=pf
bt:if js<ju{bJ=js
ep=eq
jn=er
goto bn
}
bg=eq
ct=er
X:if bg<=P{et=p
goto Y
}
pg=Fn33621(m,l0,Q,ct,f)
a=m.M
ph=m.ExcPending
if ph!=0{goto a
}
pi= *_i32(a,uint32(Q)+4)
jv=Fn35883(m,pi,ct)
a=m.M
if jv==0{goto bu
}
pj= *_i32(a,uint32(jv))
es=pj
bv:if base.I32_popcnt(es)!=1{goto bw
}
jw=2147483647
switch base.I32_ctz(es)-1{case 0,3:cu=p
cv=bg
cw=1
cx=jw
goto D
case 1,4:goto bx
default:}
bw:cu=p
cv=bg
cw=0
cx=2147483647
D:pq= *_i32(a,uint32(Q))
pr= *_i32(a,uint32(pq)+4)
m.T0[pr].(func(*base.Module,int32))(m,Q)
a=m.M
ps=m.ExcPending
if ps!=0{goto a
}
jx=cu
jy=cv
jz=cw
jA=cx
by:if 0<jj{an=jx
goto d
}
R=jy
aN=jz
aO=jA
bz:if fe==0{S=R
aB=aN
aC=aO
goto h
}
if l1==4{S=R
aB=aN
aC=aO
goto h
}
if r<=R{S=R
aB=aN
aC=aO
goto h
}
jB=Fn33622(m,l0,b+224)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
pu= *_i32(a,uint32(b)+224)
if 0<pu{S=R
aB=aN
aC=aO
goto h
}
pv= *_i32(a,uint32(jB))
pw= *_i32(a,uint32(pv)+60)
w=m.T0[pw].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,jB,l2,c,118,b+224)
a=m.M
px=m.ExcPending
if px!=0{goto a
}
py= *_i32(a,uint32(b)+224)
if py<=0{goto bA
}
*_i32(a,uint32(l3)+8)=c
eB=0
if w==eB{an=eB
goto d
}
pJ= *_i32(a,uint32(w))
pK= *_i32(a,uint32(pJ)+4)
m.T0[pK].(func(*base.Module,int32))(m,w)
a=m.M
pL=m.ExcPending
if pL!=0{goto a
}
an=eB
d:qi=Fn35521(m,f)
a=m.M
qj=m.ExcPending
if qj!=0{goto a
}
j=b
k=an
b:qk=Fn35521(m,d)
a=m.M
ql=m.ExcPending
if ql!=0{goto a
}
eG=j
eH=k
Z:m.G0=eG+304
return eH
aA:base.Wasm_trap_unreachable()
for{}
aB: *_i32(a,uint32(l5))=0
goto aC
aD:r=j8
goto aE
i:if A!=0{goto bB
}
bC:if a7==0{j=b
k=aL
goto b
}
p=aL
e=a6
B=v
goto c
t:nM= *_i32(a,uint32(af))
nN= *_i32(a,uint32(nM)+4)
m.T0[nN].(func(*base.Module,int32))(m,af)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
aL=ce
a6=cf
a7=cg
goto i
bD:if bA<0{goto bE
}
if l5!=0{goto bF
}
bG: *_i32(a,uint32(l3)+4)=bz
nI=Fn33621(m,l0,af,bA,d)
a=m.M
nJ=m.ExcPending
if nJ!=0{goto a
}
nK=Fn33567(m,nI)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
ce=nK
cf=ca
cg=0
goto t
bH:p=aX
e=l
B=v|64
goto c
aX: *_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
m9=m.G0
aK=m9-144
m.G0=aK
dJ=b+228
cb= *_i32(a,uint32(dJ)+4)
Fn35503(m,d)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
*_i32(a,uint32(aK)+12)=0
hu= *_i32(a,uint32(l0)+116)
nb= *_i32(a,uint32(hu))
nc= *_i32(a,uint32(nb)+60)
J=m.T0[nc].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,hu,l2,cb,64,aK+12)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
ne= *_i32(a,uint32(aK)+12)
if ne<=0{goto bI
}
bJ: *_i32(a,uint32(dJ)+8)=cb
bK:if J!=0{goto bL
}
bM:m.G0=aK+144
nB= *_i32(a,uint32(b)+236)
if nB!= -1{p=aU
e=l
B=v
goto c
}
nC= *_i32(a,uint32(b)+232)
*_i32(a,uint32(l3)+4)=nC
nD=Fn33567(m,d)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
j=b
k=nD
goto b
aW: *_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
m3=Fn33624(m,l2,b+228,d)
a=m.M
m4=m.ExcPending
if m4!=0{goto a
}
m5= *_i32(a,uint32(b)+236)
if m5!= -1{p=aU
e=l
B=v
goto c
}
m6= *_i32(a,uint32(b)+232)
*_i32(a,uint32(l3)+4)=m6
m7=Fn33567(m,m3)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
j=b
k=m7
goto b
aV: *_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
mX=Fn33623(m,l2,b+228,d)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
mZ= *_i32(a,uint32(b)+236)
if mZ!= -1{p=aU
e=l
B=v
goto c
}
m0= *_i32(a,uint32(b)+232)
*_i32(a,uint32(l3)+4)=m0
m1=Fn33567(m,mX)
a=m.M
m2=m.ExcPending
if m2!=0{goto a
}
j=b
k=m1
goto b
B:ht=0
*_i32(a,uint32(b)+240)=ht
mK= *_i32(a,uint32(b)+224)
if ht<mK{goto aa
}
Fn35368(m,28248920)
a=m.M
mL=m.ExcPending
if mL!=0{goto a
}
mM= *_i32(a,uint32(l0)+120)
if mM==0{goto bN
}
bO:mP= *(*int32)(unsafe.Add(a,_consts[92]))
Fn37808(m,mP)
a=m.M
mQ= *_i32(a,uint32(b)+224)
if 0<mQ{goto aa
}
mR= *_i32(a,uint32(l0)+120)
dI=Fn33654(m,mR,l2,c,dH,d,b+240,b+224)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
mT= *_i32(a,uint32(b)+224)
if mT<=0{goto bP
}
aa: *_i32(a,uint32(l3)+8)=c
j=b
k=0
goto b
aP:dH=5
goto B
aO:dH=3
goto B
S:b5= *_i32(a,uint32(l0)+116)
mg= *_i32(a,uint32(b5))
mh= *_i32(a,uint32(mg)+60)
A=m.T0[mh].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b5,l2,c,dz,b+224)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
mj= *_i32(a,uint32(b)+224)
if 0<mj{goto bQ
}
if A==0{dF=b5
ae=l
goto E
}
hd= *_i32(a,uint32(A)+4)
if hd==0{goto bR
}
mk= *_i32(a,uint32(hd)+4)
he=mk
bS:if he<=0{dF=b5
ae=l
goto E
}
b6=0
bu=l
hf= -1
bT:ml= *_i32(a,uint32(A)+4)
hg=Fn35883(m,ml,b6)
a=m.M
if hg==0{goto bU
}
mm= *_i32(a,uint32(hg)+68)
hh=mm
bV:bv=hh+c
mn=base.B2i32(bu<bv)
if bu<bv{goto bW
}
dA=bu
bX:if bu<bv{goto bY
}
bw=hf
bZ:dB=b6+1
hi= *_i32(a,uint32(A)+4)
if hi==0{goto b0
}
mo= *_i32(a,uint32(hi)+4)
hj=mo
b1:if dB<hj{b6=dB
bu=dA
hf=bw
goto bT
}
if bw<0{dF=dB
ae=dA
goto E
}
if l5!=0{goto b2
}
b3: *_i32(a,uint32(l3)+4)=bv
ms=Fn33621(m,l0,A,bw,d)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
mu=Fn33567(m,ms)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
mw= *_i32(a,uint32(A))
mx= *_i32(a,uint32(mw)+4)
m.T0[mx].(func(*base.Module,int32))(m,A)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
j=b
k=mu
goto b
aQ:dz=48
goto S
aU: *_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
aI=0
*_u8(a,uint32(b)+28)=uint8(aI)
a4=b+228
bX=b+28
lB=m.G0
h=lB-32
m.G0=h
if bX!=0{goto b4
}
b5:Z= *_i32(a,uint32(a4)+4)
lD= *_i32(a,uint32(l2)+8)
de=int32(*_i16(a,uint32(l2)+4))
if de<0{goto b6
}
df=de>>5
b7:if df<=Z{goto b8
}
if uint32(df)<=uint32(Z){goto b9
}
gv=1
lE= *_i32(a,uint32(l2)+16)
if de&2!=0{goto ca
}
gw=lE
cb:gx=int32(*_u16(a,uint32(Z<<(uint(gv)%32)+gw)))
if gx&65503==90{goto cc
}
switch gx-43{case 0:gy=gv
goto ab
default:case 2:goto cd
}
b9: *_i32(a,uint32(a4)+8)=Z
aJ=aI
F:m.G0=h+32
lY= *_i32(a,uint32(b)+236)
if lY!= -1{p=aJ
e=l
B=v
goto c
}
lZ=int32(*_u8(a,uint32(b)+28))
if lZ==0{p=aJ
e=l
B=v
goto c
}
l6= *_i32(a,uint32(b)+232)
*_i32(a,uint32(l3)+4)=l6
if aJ==0{goto ce
}
me=Fn34204(m,aJ)
a=m.M
mf=m.ExcPending
if mf!=0{goto a
}
j=b
k=me
goto b
aT: *_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
a1=b+228
a2=0
k5=m.G0
g=k5-32
m.G0=g
U= *_i32(a,uint32(a1)+4)
k6= *_i32(a,uint32(l2)+8)
cT=int32(*_i16(a,uint32(l2)+4))
if cT<0{goto cf
}
cU=cT>>5
cg:if cU<=U{goto ch
}
if uint32(cU)<=uint32(U){goto ci
}
fM=1
k7= *_i32(a,uint32(l2)+16)
if cT&2!=0{goto cj
}
fN=k7
ck:fO=int32(*_u16(a,uint32(U<<(uint(fM)%32)+fN)))
if fO&65503==90{goto cl
}
switch fO-43{case 0:fP=fM
goto ac
default:case 2:goto cm
}
ci: *_i32(a,uint32(a1)+8)=U
bo=a2
G:m.G0=g+32
lq= *_i32(a,uint32(b)+236)
if lq!= -1{p=aU
e=l
B=v
goto c
}
lr= *_i32(a,uint32(b)+232)
*_i32(a,uint32(l3)+4)=lr
if bo==0{goto cn
}
lz=Fn34204(m,bo)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
j=b
k=lz
goto b
aS: *_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
aY=b+228
kQ=m.G0
aH=kQ-16
m.G0=aH
z= *_i32(a,uint32(aY)+4)
*_i32(a,uint32(aH)+12)=0
kR=Fn33625(m,l0,l2,z,aH+12)
a=m.M
fx= *_i32(a,uint32(aH)+12)
if 0<fx{goto co
}
kS=Fn33626(m,l0,l2,z,aH+12)
a=m.M
fy= *_i32(a,uint32(aH)+12)
if 0<fy{goto cp
}
fz=int32(*_u16(a,uint32(l0)+616))
if fz&1!=0{goto cq
}
kU= *_i32(a,uint32(l0)+620)
cO=base.I32_extend16_s(fz)
if cO<0{goto cr
}
aZ=cO>>5
cs:kV= *_i32(a,uint32(l0)+628)
if cO&2!=0{goto ct
}
fA=kV
cu:fB=0
if fB<aZ{goto cv
}
fC=fB
cw:kW=Fn35573(m,l2,z,aZ,fA,aZ&(aZ>>31),fC)
a=m.M
fD=kW
cx:if fD!=0{goto cy
}
fJ=0
k0= *_i32(a,uint32(l0)+620)
fK=int32(*_i16(a,uint32(l0)+616))
if fK<fJ{goto cz
}
fL=fK>>5
cA: *_i32(a,uint32(aY)+4)=fL+z
a0=fJ
u:m.G0=aH+16
k1= *_i32(a,uint32(b)+236)
if k1== -1{goto cB
}
p=a0
e=l
B=v|32
goto c
aR: *_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
aV=b+228
kB=m.G0
aG=kB-16
m.G0=aG
y= *_i32(a,uint32(aV)+4)
*_i32(a,uint32(aG)+12)=0
kC=Fn33625(m,l0,l2,y,aG+12)
a=m.M
fi= *_i32(a,uint32(aG)+12)
if 0<fi{goto cC
}
kD=Fn33626(m,l0,l2,y,aG+12)
a=m.M
fj= *_i32(a,uint32(aG)+12)
if 0<fj{goto cD
}
fk=int32(*_u16(a,uint32(l0)+616))
if fk&1!=0{goto cE
}
kF= *_i32(a,uint32(l0)+620)
cJ=base.I32_extend16_s(fk)
if cJ<0{goto cF
}
aW=cJ>>5
cG:kG= *_i32(a,uint32(l0)+628)
if cJ&2!=0{goto cH
}
fl=kG
cI:fm=0
if fm<aW{goto cJ
}
fn=fm
cK:kH=Fn35573(m,l2,y,aW,fl,aW&(aW>>31),fn)
a=m.M
fo=kH
cL:if fo!=0{goto cM
}
fu=0
kL= *_i32(a,uint32(l0)+620)
fv=int32(*_i16(a,uint32(l0)+616))
if fv<fu{goto cN
}
fw=fv>>5
cO: *_i32(a,uint32(aV)+4)=fw+y
aX=fu
v:m.G0=aG+16
kM= *_i32(a,uint32(b)+236)
if kM!= -1{goto bH
}
kN= *_i32(a,uint32(b)+232)
*_i32(a,uint32(l3)+4)=kN
kO=Fn33619(m,aX)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
j=b
k=kO
goto b
ad: *_i32(a,uint32(l3)+4)=cG
if ao==0{goto cP
}
kz=Fn34204(m,ao)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
eG=b
eH=kz
goto Z
R:eM= -1
*_i32(a,uint32(b)+236)=eM
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+228)=25935596
cz=base.B2i32(l1==4)
eN=2
switch l1-eN{case 0,2:eO=cz
goto aF
default:aU=cz|base.B2i32(l1==eN)
l=eM
v=cy
fd=cz
aF=2147483647
goto aL
}
ae:eY=int32(*_u16(a,uint32(l0)+616))
if eY&1!=0{goto cQ
}
kh= *_i32(a,uint32(l0)+620)
cB=base.I32_extend16_s(eY)
if cB<0{goto cR
}
aT=cB>>5
cS:ki= *_i32(a,uint32(l0)+628)
if cB&2!=0{goto cT
}
eZ=ki
cU:e0=0
if e0<aT{goto cV
}
e1=e0
cW:kj=Fn35573(m,l2,s,aT,eZ,aT&(aT>>31),e1)
a=m.M
e2=kj
cX:if e2!=0{goto cY
}
e8=0
kn= *_i32(a,uint32(l0)+620)
e9=int32(*_i16(a,uint32(l0)+616))
if e9<e8{goto cZ
}
fa=e9>>5
c0: *_i32(a,uint32(aS)+4)=fa+s
ao=e8
goto n
af: *_i32(a,uint32(aS)+4)=s+eX
ao=eW
goto n
aH:ke=Fn33626(m,l0,l2,s,x+12)
a=m.M
eV= *_i32(a,uint32(x)+12)
if eV<=0{goto ae
}
kf=1
*_u8(a,uint32(bL))=uint8(kf)
eW=ke
eX=eV
goto af
aG:ka=Fn33625(m,l0,l2,s,x+12)
a=m.M
eP= *_i32(a,uint32(x)+12)
if 0<eP{eT=ka
eU=eP
goto aI
}
kb=Fn33626(m,l0,l2,s,x+12)
a=m.M
eQ= *_i32(a,uint32(x)+12)
if 0<eQ{eW=kb
eX=eQ
goto af
}
goto ae
cQ:kg=int32(*_u8(a,uint32(l2)+4))
e2=(kg^ -1)&1
goto cX
cR:aT=kh
goto cS
cT:eZ=l0+618
goto cU
cV:e1=aT
goto cW
cY:bM=0
e3=25885808
cC=Fn35766(m,e3)
a=m.M
kk=Fn35573(m,l2,s,cC,e3,bM,cC)
a=m.M
if kk==bM{cF=cC
goto H
}
e4=25885816
cD=Fn35766(m,e4)
a=m.M
e5=0
kl=Fn35573(m,l2,s,cD,e4,e5,cD)
a=m.M
if kl==e5{cF=cD
goto H
}
e6=25885824
cE=Fn35766(m,e6)
a=m.M
e7=0
km=Fn35573(m,l2,s,cE,e6,e7,cE)
a=m.M
if km==e7{cF=cE
goto H
}
*_i32(a,uint32(aS)+8)=s
ao=bM
goto n
H: *_i32(a,uint32(aS)+4)=cF+s
ao=bM
goto n
cZ:fa=kn
goto c0
aJ:cG= *_i32(a,uint32(b)+232)
if cG==r{goto ad
}
kp=int32(*_u8(a,uint32(b)+96))
if kp!=0{goto ad
}
fb=cG
fc=ao
goto aK
aM:kq=2
*_u16(a,uint32(d)+4)=uint16(kq)
goto aN
cP: *_i32(a,uint32(b)+160)=25885872
E=b+240
ks=8
*_u16(a,uint32(E)+4)=uint16(ks)
*_i32(a,uint32(E))=26254004
cI= *_i32(a,uint32(b+160))
if cI==0{goto c1
}
bN=Fn35766(m,cI)
a=m.M
fg=int32(*_u16(a,uint32(E)+4))
if bN<=1023{goto c2
}
*_i32(a,uint32(E)+8)=bN
fh=fg| -32
c3: *_i32(a,uint32(E)+16)=cI
*_u16(a,uint32(E)+4)=uint16(fh)
*_i32(a,uint32(E)+12)=bN+1
c4:ku=Fn33567(m,E)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
kw=Fn35521(m,E)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
ky= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+24)=ky
eG=b
eH=ku
goto Z
c1:kt=2
*_u16(a,uint32(E)+4)=uint16(kt)
goto c4
c2:fh=fg&31|bN<<5
goto c3
a:return 0
cD: *_i32(a,uint32(aV)+4)=y+fj
aX=kD
goto v
cC: *_i32(a,uint32(aV)+4)=y+fi
aX=kC
goto v
cE:kE=int32(*_u8(a,uint32(l2)+4))
fo=(kE^ -1)&1
goto cL
cF:aW=kF
goto cG
cH:fl=l0+618
goto cI
cJ:fn=aW
goto cK
cM:bO=0
fp=25885808
cK=Fn35766(m,fp)
a=m.M
kI=Fn35573(m,l2,y,cK,fp,bO,cK)
a=m.M
if kI==bO{cN=cK
goto I
}
fq=25885816
cL=Fn35766(m,fq)
a=m.M
fr=0
kJ=Fn35573(m,l2,y,cL,fq,fr,cL)
a=m.M
if kJ==fr{cN=cL
goto I
}
fs=25885824
cM=Fn35766(m,fs)
a=m.M
ft=0
kK=Fn35573(m,l2,y,cM,fs,ft,cM)
a=m.M
if kK==ft{cN=cM
goto I
}
*_i32(a,uint32(aV)+8)=y
aX=bO
goto v
I: *_i32(a,uint32(aV)+4)=cN+y
aX=bO
goto v
cN:fw=kL
goto cO
cp: *_i32(a,uint32(aY)+4)=z+fy
a0=kS
goto u
co: *_i32(a,uint32(aY)+4)=z+fx
a0=kR
goto u
cq:kT=int32(*_u8(a,uint32(l2)+4))
fD=(kT^ -1)&1
goto cx
cr:aZ=kU
goto cs
ct:fA=l0+618
goto cu
cv:fC=aZ
goto cw
cy:bP=0
fE=25885808
cP=Fn35766(m,fE)
a=m.M
kX=Fn35573(m,l2,z,cP,fE,bP,cP)
a=m.M
if kX==bP{cS=cP
goto J
}
fF=25885816
cQ=Fn35766(m,fF)
a=m.M
fG=0
kY=Fn35573(m,l2,z,cQ,fF,fG,cQ)
a=m.M
if kY==fG{cS=cQ
goto J
}
fH=25885824
cR=Fn35766(m,fH)
a=m.M
fI=0
kZ=Fn35573(m,l2,z,cR,fH,fI,cR)
a=m.M
if kZ==fI{cS=cR
goto J
}
*_i32(a,uint32(aY)+8)=z
a0=bP
goto u
J: *_i32(a,uint32(aY)+4)=cS+z
a0=bP
goto u
cz:fL=k0
goto cA
cB:k2= *_i32(a,uint32(b)+232)
*_i32(a,uint32(l3)+4)=k2
k3=Fn33619(m,a0)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
j=b
k=k3
goto b
cf:cU=k6
goto cg
ch: *_i32(a,uint32(a1)+8)=U
bo=a2
goto G
ac:fQ= -1
*_i32(a,uint32(g)+28)=fQ
fR=U+1
*_i32(a,uint32(g)+24)=fR
*_i32(a,uint32(g)+20)=25935596
cV=g+20
bj= *_i32(a,uint32(cV)+4)
k8=m.G0
n=k8-32
fS=0
*_i32(a,uint32(n)+24)=fS
*_i64(a,uint32(n)+16)=0
k9= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(n)+8)=k9
qm= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(n))=qm
la= *_i32(a,uint32(l2)+8)
cW=int32(*_i16(a,uint32(l2)+4))
if cW<fS{goto c5
}
bQ=cW>>5
c6:if bQ<=bj{V=a2
W=fQ
X=a2
goto e
}
lb= *_i32(a,uint32(l2)+16)
if cW&2!=0{goto c7
}
fT=lb
c8:cX=bj<<1+fT
cY=bj
a3=a2
c9:if uint32(cY)<uint32(bQ){goto da
}
cZ=65535
db:fU=cZ&65535
if fU==58{goto dc
}
fX=a3<<2
fY=n+fX
c0= *_i32(a,uint32(fY))
if c0== -1{goto w
}
fZ=48
if 10<=uint32((cZ-fZ)&65535){goto dd
}
c1=fU-fZ
de:if c1<0{goto w
}
*_i32(a,uint32(fY))=c0+1
f0=n+16+fX
lf= *_i32(a,uint32(f0))
*_i32(a,uint32(f0))=lf*10+c1
bR=a3+base.B2i32(0<c0)
ag:f1=cY+1
if bQ<=f1{goto w
}
f2=2
if bR<=f2{cX=cX+f2
cY=f1
a3=bR
goto c9
}
w:bk= *_i32(a,uint32(n))
if bk==0{goto df
}
c2= *_i32(a,uint32(n)+16)
if 24<=c2{goto dg
}
c3=c2*3600000
f4=0
lh= *_i32(a,uint32(n)+4)
if lh!=2{V=bk
W=f4
X=c3
goto e
}
f5= *_i32(a,uint32(n)+20)
if 59<f5{V=bk
W=f4
X=c3
goto e
}
f6=bk+3
c4=f5*60000+c3
f7=1
li= *_i32(a,uint32(n)+8)
if li!=2{goto dh
}
f8= *_i32(a,uint32(n)+24)
if 59<f8{goto di
}
V=bk+6
W=2
X=f8*1000+c4
e:if W<0{goto dj
}
*_i32(a,uint32(cV)+4)=V+bj
bl=X
dk:f9= *_i32(a,uint32(g)+28)
if f9== -1{goto dl
}
if f9== -1{dc=bl
goto K
}
*_i32(a,uint32(a1)+8)=U
gs=0
dm:bo=gs
goto G
cm:fP= -1
goto ac
cj:fN=l2+6
goto ck
cl: *_i32(a,uint32(a1)+4)=U+1
bo=a2
goto G
c5:bQ=la
goto c6
c7:fT=l2+6
goto c8
da:lc=int32(*_u16(a,uint32(cX)))
cZ=lc
goto db
dc:if a3==0{goto dn
}
fW=n+a3<<2
le= *_i32(a,uint32(fW))
if le!= -1{goto w
}
*_i32(a,uint32(fW))=0
bR=a3
goto ag
dn:fV=0
ld= *_i32(a,uint32(n))
if ld!=0{bR=fV
goto ag
}
V=0
W= -1
X=fV
goto e
dd:c1= -1
goto de
df:f3=0
V=f3
W= -1
X=f3
goto e
dg:lg=base.I32_div_u_s(c2,int32(10))
V=1
W=0
X=lg*3600000
goto e
dh:V=f6
W=f7
X=c4
goto e
di:V=f6
W=f7
X=c4
goto e
dj: *_i32(a,uint32(cV)+8)=bj
bl=0
goto dk
K:lp= *_i32(a,uint32(g)+24)
*_i32(a,uint32(a1)+4)=lp
gs=dc*fP
goto dm
dl:ga= *_i32(a,uint32(g)+24)
if 3<ga-U{dc=bl
goto K
}
*_i32(a,uint32(g)+12)=fR
*_i32(a,uint32(g)+8)=25935596
*_i32(a,uint32(g)+16)= -1
c5=g+8
bS= *_i32(a,uint32(c5)+4)
lj=m.G0
F=lj-32
eI=0
*_i64(a,uint32(F)+16)=eI
*_i64(a,uint32(F)+8)=eI
*_i64(a,uint32(F))=eI
lk= *_i32(a,uint32(l2)+8)
gb=int32(*_u16(a,uint32(l2)+4))
gc=base.I32_extend16_s(gb)
if gc<0{goto do
}
c6=gc>>5
dp:ll= *_i32(a,uint32(l2)+16)
if gb&2!=0{goto dq
}
gd=ll
dr:c7=bS<<1+gd
c8=F
bm=0
ds:ge=bm+bS
if base.B2i32(c6<=ge)|base.B2i32(uint32(c6)<=uint32(ge))!=0{bT=bm
goto ah
}
lm=int32(*_u16(a,uint32(c7)))
gf=lm-48
if 10<=uint32(gf&65535){goto dt
}
c9=gf
du:if c9<0{bT=bm
goto ah
}
*_i32(a,uint32(c8))=c9
gg=bm+1
if gg!=6{c7=c7+2
c8=c8+4
bm=gg
goto ds
}
bT=6
ah:if 0<bT{goto dv
}
dw: *_i32(a,uint32(c5)+8)=bS
gq=0
dx:lo= *_i32(a,uint32(g)+16)
if lo!= -1{db=bl
goto ai
}
gr= *_i32(a,uint32(g)+12)
if gr<=ga{db=bl
goto ai
}
*_i32(a,uint32(g)+24)=gr
db=gq
ai:dc=db
goto K
do:c6=lk
goto dp
dq:gd=l2+6
goto dr
dt:c9= -1
goto du
dy: *_i32(a,uint32(c5)+4)=bV+bS
gp=60
gq=((ap*gp+aq)*gp+ar)*1000
goto dx
dv:gh= *_i32(a,uint32(F)+16)
gi= *_i32(a,uint32(F)+12)
bn=10
gj= *_i32(a,uint32(F)+8)
gk= *_i32(a,uint32(F)+4)
gl=gj+gk*bn
ln= *_i32(a,uint32(F)+20)
gm=gj*bn+gi
bU= *_i32(a,uint32(F))
da=bU*bn+gk
bV=bT
dz:Y=0
switch bV-1{case 0:goto dA
case 1:goto dB
case 2:goto dC
case 3:goto dD
case 4:goto dE
case 5:goto dF
default:ap=Y
aq=Y
ar=Y
}
j:if 23<ap{goto aj
}
if 59<aq{goto aj
}
if ar<60{goto dy
}
aj:gn=bV-1
if 0<gn{bV=gn
goto dz
}
goto dw
dF:ap=da
aq=gm
ar=ln+gh*bn
goto j
dE:ap=bU
aq=gl
ar=gh+gi*bn
goto j
dD:ap=da
aq=gm
ar=Y
goto j
dC:ap=bU
aq=gl
ar=Y
goto j
dB:ap=da
aq=Y
ar=Y
goto j
dA:ap=bU
aq=Y
ar=Y
goto j
cn: *_i32(a,uint32(b)+32)=25885872
G=b+240
ls=8
*_u16(a,uint32(G)+4)=uint16(ls)
*_i32(a,uint32(G))=26254004
dd= *_i32(a,uint32(b+32))
if dd==0{goto dG
}
bW=Fn35766(m,dd)
a=m.M
gt=int32(*_u16(a,uint32(G)+4))
if bW<=1023{goto dH
}
*_i32(a,uint32(G)+8)=bW
gu=gt| -32
dI: *_i32(a,uint32(G)+16)=dd
*_u16(a,uint32(G)+4)=uint16(gu)
*_i32(a,uint32(G)+12)=bW+1
dJ:lu=Fn33567(m,G)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
lw=Fn35521(m,G)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
ly= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+16)=ly
j=b
k=lu
goto b
dG:lt=2
*_u16(a,uint32(G)+4)=uint16(lt)
goto dJ
dH:gu=gt&31|bW<<5
goto dI
b4:lC=0
*_u8(a,uint32(bX))=uint8(lC)
goto b5
b6:df=lD
goto b7
b8: *_i32(a,uint32(a4)+8)=Z
aJ=aI
goto F
ab:gz= -1
*_i32(a,uint32(h)+28)=gz
gA=Z+1
*_i32(a,uint32(h)+24)=gA
*_i32(a,uint32(h)+20)=25935596
dg=h+20
bp= *_i32(a,uint32(dg)+4)
lF=m.G0
o=lF-32
gB=0
*_i32(a,uint32(o)+24)=gB
*_i64(a,uint32(o)+16)=0
lG= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(o)+8)=lG
qn= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(o))=qn
lH= *_i32(a,uint32(l2)+8)
dh=int32(*_i16(a,uint32(l2)+4))
if dh<gB{goto dK
}
bY=dh>>5
dL:if bY<=bp{aa=aI
ab=gz
ac=aI
goto f
}
lI= *_i32(a,uint32(l2)+16)
if dh&2!=0{goto dM
}
gC=lI
dN:di=bp<<1+gC
dj=bp
a5=aI
dO:if uint32(dj)<uint32(bY){goto dP
}
dk=65535
dQ:gD=dk&65535
if gD==58{goto dR
}
gG=a5<<2
gH=o+gG
dl= *_i32(a,uint32(gH))
if dl== -1{goto x
}
gI=48
if 10<=uint32((dk-gI)&65535){goto dS
}
dm=gD-gI
dT:if dm<0{goto x
}
*_i32(a,uint32(gH))=dl+1
gJ=o+16+gG
lM= *_i32(a,uint32(gJ))
*_i32(a,uint32(gJ))=lM*10+dm
bZ=a5+base.B2i32(0<dl)
ak:gK=dj+1
if bY<=gK{goto x
}
gL=2
if bZ<=gL{di=di+gL
dj=gK
a5=bZ
goto dO
}
x:bq= *_i32(a,uint32(o))
if bq==0{goto dU
}
dn= *_i32(a,uint32(o)+16)
if 24<=dn{goto dV
}
do=dn*3600000
gN=0
lO= *_i32(a,uint32(o)+4)
if lO!=2{aa=bq
ab=gN
ac=do
goto f
}
gO= *_i32(a,uint32(o)+20)
if 59<gO{aa=bq
ab=gN
ac=do
goto f
}
gP=bq+3
dp=gO*60000+do
gQ=1
lP= *_i32(a,uint32(o)+8)
if lP!=2{goto dW
}
gR= *_i32(a,uint32(o)+24)
if 59<gR{goto dX
}
aa=bq+6
ab=2
ac=gR*1000+dp
f:if ab<0{goto dY
}
*_i32(a,uint32(dg)+4)=aa+bp
br=ac
dZ:gS= *_i32(a,uint32(h)+28)
if gS== -1{goto d0
}
if gS== -1{dx=br
goto L
}
*_i32(a,uint32(a4)+8)=Z
ha=0
d1:aJ=ha
goto F
cd:gy= -1
goto ab
ca:gw=l2+6
goto cb
cc: *_i32(a,uint32(a4)+4)=Z+1
aJ=aI
goto F
dK:bY=lH
goto dL
dM:gC=l2+6
goto dN
dP:lJ=int32(*_u16(a,uint32(di)))
dk=lJ
goto dQ
dR:if a5==0{goto d2
}
gF=o+a5<<2
lL= *_i32(a,uint32(gF))
if lL!= -1{goto x
}
*_i32(a,uint32(gF))=0
bZ=a5
goto ak
d2:gE=0
lK= *_i32(a,uint32(o))
if lK!=0{bZ=gE
goto ak
}
aa=0
ab= -1
ac=gE
goto f
dS:dm= -1
goto dT
dU:gM=0
aa=gM
ab= -1
ac=gM
goto f
dV:lN=base.I32_div_u_s(dn,int32(10))
aa=1
ab=0
ac=lN*3600000
goto f
dW:aa=gP
ab=gQ
ac=dp
goto f
dX:aa=gP
ab=gQ
ac=dp
goto f
dY: *_i32(a,uint32(dg)+8)=bp
br=0
goto dZ
L:lW= *_i32(a,uint32(h)+24)
*_i32(a,uint32(a4)+4)=lW
if bX!=0{goto d3
}
d4:ha=dx*gy
goto d1
d0:gT= *_i32(a,uint32(h)+24)
if 3<gT-Z{dx=br
goto L
}
*_i32(a,uint32(h)+12)=gA
*_i32(a,uint32(h)+8)=25935596
*_i32(a,uint32(h)+16)= -1
dq=h+8
b0= *_i32(a,uint32(dq)+4)
lQ=m.G0
H=lQ-32
eJ=0
*_i64(a,uint32(H)+16)=eJ
*_i64(a,uint32(H)+8)=eJ
*_i64(a,uint32(H))=eJ
lR= *_i32(a,uint32(l2)+8)
gU=int32(*_u16(a,uint32(l2)+4))
gV=base.I32_extend16_s(gU)
if gV<0{goto d5
}
dr=gV>>5
d6:lS= *_i32(a,uint32(l2)+16)
if gU&2!=0{goto d7
}
gW=lS
d8:ds=b0<<1+gW
dt=H
bs=0
d9:gX=bs+b0
if base.B2i32(dr<=gX)|base.B2i32(uint32(dr)<=uint32(gX))!=0{b1=bs
goto al
}
lT=int32(*_u16(a,uint32(ds)))
gY=lT-48
if 10<=uint32(gY&65535){goto ea
}
du=gY
eb:if du<0{b1=bs
goto al
}
*_i32(a,uint32(dt))=du
gZ=bs+1
if gZ!=6{ds=ds+2
dt=dt+4
bs=gZ
goto d9
}
b1=6
al:if 0<b1{goto ec
}
ed: *_i32(a,uint32(dq)+8)=b0
g8=0
ee:lV= *_i32(a,uint32(h)+16)
if lV!= -1{dw=br
goto am
}
g9= *_i32(a,uint32(h)+12)
if g9<=gT{dw=br
goto am
}
*_i32(a,uint32(h)+24)=g9
dw=g8
am:dx=dw
goto L
d5:dr=lR
goto d6
d7:gW=l2+6
goto d8
ea:du= -1
goto eb
ef: *_i32(a,uint32(dq)+4)=b3+b0
g7=60
g8=((as*g7+at)*g7+au)*1000
goto ee
ec:g0= *_i32(a,uint32(H)+16)
g1= *_i32(a,uint32(H)+12)
bt=10
g2= *_i32(a,uint32(H)+8)
g3= *_i32(a,uint32(H)+4)
g4=g2+g3*bt
lU= *_i32(a,uint32(H)+20)
g5=g2*bt+g1
b2= *_i32(a,uint32(H))
dv=b2*bt+g3
b3=b1
eg:ad=0
switch b3-1{case 0:goto eh
case 1:goto ei
case 2:goto ej
case 3:goto ek
case 4:goto el
case 5:goto em
default:as=ad
at=ad
au=ad
}
k:if 23<as{goto an
}
if 59<at{goto an
}
if au<60{goto ef
}
an:g6=b3-1
if 0<g6{b3=g6
goto eg
}
goto ed
em:as=dv
at=g5
au=lU+g0*bt
goto k
el:as=b2
at=g4
au=g0+g1*bt
goto k
ek:as=dv
at=g5
au=ad
goto k
ej:as=b2
at=g4
au=ad
goto k
ei:as=dv
at=ad
au=ad
goto k
eh:as=b2
at=ad
au=ad
goto k
d3:lX=1
*_u8(a,uint32(bX))=uint8(lX)
goto d4
ce: *_i32(a,uint32(b)+32)=25885872
I=b+240
l7=8
*_u16(a,uint32(I)+4)=uint16(l7)
*_i32(a,uint32(I))=26254004
dy= *_i32(a,uint32(b+32))
if dy==0{goto en
}
b4=Fn35766(m,dy)
a=m.M
hb=int32(*_u16(a,uint32(I)+4))
if b4<=1023{goto eo
}
*_i32(a,uint32(I)+8)=b4
hc=hb| -32
ep: *_i32(a,uint32(I)+16)=dy
*_u16(a,uint32(I)+4)=uint16(hc)
*_i32(a,uint32(I)+12)=b4+1
eq:l9=Fn33567(m,I)
a=m.M
ma=m.ExcPending
if ma!=0{goto a
}
mb=Fn35521(m,I)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
md= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+20)=md
j=b
k=l9
goto b
en:l8=2
*_u16(a,uint32(I)+4)=uint16(l8)
goto eq
eo:hc=hb&31|b4<<5
goto ep
bQ: *_i32(a,uint32(l3)+8)=c
aL=0
a6=l
a7=cy
goto i
E:bx=1
if base.B2i32(fe==0)|(fd^bx)!=0{aL=dF
a6=ae
a7=bx
goto i
}
b7=Fn33622(m,l0,b+224)
a=m.M
mz=m.ExcPending
if mz!=0{goto a
}
mA= *_i32(a,uint32(b)+224)
if 0<mA{aL=b7
a6=ae
a7=bx
goto i
}
mB= *_i32(a,uint32(b7))
mC= *_i32(a,uint32(mB)+60)
af=m.T0[mC].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b7,l2,c,dz,b+224)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
mE= *_i32(a,uint32(b)+224)
if 0<mE{goto er
}
if af==0{goto es
}
hm= *_i32(a,uint32(af)+4)
if hm==0{goto et
}
mF= *_i32(a,uint32(hm)+4)
hn=mF
eu:if hn<=0{ce=b7
cf=ae
cg=bx
goto t
}
b9=0
by=ae
ho= -1
ev:mG= *_i32(a,uint32(af)+4)
hp=Fn35883(m,mG,b9)
a=m.M
if hp==0{goto ew
}
mH= *_i32(a,uint32(hp)+68)
hq=mH
ex:bz=hq+c
mI=base.B2i32(by<bz)
if by<bz{goto ey
}
ca=by
ez:if by<bz{goto eA
}
bA=ho
eB:dG=b9+1
hr= *_i32(a,uint32(af)+4)
if hr==0{goto eC
}
mJ= *_i32(a,uint32(hr)+4)
hs=mJ
eD:if dG<hs{b9=dG
by=ca
ho=bA
goto ev
}
goto bD
bR:he=0
goto bS
bU:hh=0
goto bV
bW:dA=bv
goto bX
bY:bw=b6
goto bZ
b0:hj=0
goto b1
b2:dC=0
mp= *_i32(a,uint32(A)+4)
hk=Fn35883(m,mp,bw)
a=m.M
if hk==dC{goto eE
}
mq= *_i32(a,uint32(hk))
dD=mq
eF:if base.I32_popcnt(dD)!=1{dE=dC
goto ao
}
hl=base.I32_ctz(dD)-1
if 4<uint32(hl){dE=dC
goto ao
}
mr=int32(*_u8(a,uint32(hl)+uint32(_consts[95])))
dE=mr
ao: *_i32(a,uint32(l5))=dE
goto b3
eE:dD=0
goto eF
er: *_i32(a,uint32(l3)+8)=c
b8=0
if af!=0{ce=b8
cf=ae
cg=b8
goto t
}
aL=b8
a6=ae
a7=b8
goto i
es:aL=0
a6=ae
a7=bx
goto i
et:hn=0
goto eu
ew:hq=0
goto ex
ey:ca=bz
goto ez
eA:bA=b9
goto eB
eC:hs=0
goto eD
bP:if dI<=0{p=dI
e=l
B=v
goto c
}
if l5!=0{goto eG
}
eH: *_i32(a,uint32(l3)+4)=dI+c
mV=Fn33567(m,d)
a=m.M
mW=m.ExcPending
if mW!=0{goto a
}
j=b
k=mV
goto b
bN:mN=Fn33648(m,l0+76,b+224)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
*_i32(a,uint32(l0)+120)=mN
goto bO
eG:mU= *_i32(a,uint32(b)+240)
*_i32(a,uint32(l5))=mU
goto eH
bI:if J==0{goto y
}
hv= *_i32(a,uint32(J)+4)
if hv==0{goto eI
}
nf= *_i32(a,uint32(hv)+4)
hw=nf
eJ:if hw<=0{goto y
}
hx= -1
bB=0
dK=hx
hy=hx
eK:ng= *_i32(a,uint32(J)+4)
hz=Fn35883(m,ng,bB)
a=m.M
if hz==0{goto eL
}
nh= *_i32(a,uint32(hz)+68)
hA=nh
eM:if dK<hA+cb{goto eN
}
cc=dK
cd=hy
eO:hD=bB+1
hE= *_i32(a,uint32(J)+4)
if hE==0{goto eP
}
nk= *_i32(a,uint32(hE)+4)
hF=nk
eQ:if hD<hF{bB=hD
dK=cc
hy=cd
goto eK
}
if cc<=0{goto y
}
*_i32(a,uint32(dJ)+4)=cc
nl=Fn33682(m,J,cd,d)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
if nl!=0{goto y
}
ag=aK+16
hG=aK+80
hH=0
*_u16(a,uint32(ag)+4)=uint16(hH)
*_i32(a,uint32(ag))=26254004
if hG==hH{goto eR
}
no=0
*_i32(a,uint32(ag)+16)=hG
*_u16(a,uint32(ag)+4)=uint16(no)
*_i32(a,uint32(ag)+12)=32
eS:np=Fn33683(m,J,cd,ag)
a=m.M
nq=m.ExcPending
if nq!=0{goto a
}
if np!=0{goto eT
}
eU:nv=Fn35521(m,ag)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
y:nx= *_i32(a,uint32(d)+8)
hJ=int32(*_i16(a,uint32(d)+4))
if hJ<0{goto eV
}
hK=hJ>>5
eW:if hK!=0{goto bK
}
goto bJ
eI:hw=0
goto eJ
eL:hA=0
goto eM
eN:ni= *_i32(a,uint32(J)+4)
hB=Fn35883(m,ni,bB)
a=m.M
if hB==0{goto eX
}
nj= *_i32(a,uint32(hB)+68)
hC=nj
eY:cc=hC+cb
cd=bB
goto eO
eX:hC=0
goto eY
eP:hF=0
goto eQ
eR:nn=2
*_u16(a,uint32(ag)+4)=uint16(nn)
goto eS
eT:hI= *_i32(a,uint32(l0)+116)
nr= *_i32(a,uint32(hI))
ns= *_i32(a,uint32(nr)+32)
nt=m.T0[ns].(func(*base.Module,int32,int32,int32,int32)int32)(m,hI,ag,l0+112,d)
a=m.M
nu=m.ExcPending
if nu!=0{goto a
}
goto eU
eV:hK=nx
goto eW
bL:ny= *_i32(a,uint32(J))
nz= *_i32(a,uint32(ny)+4)
m.T0[nz].(func(*base.Module,int32))(m,J)
a=m.M
nA=m.ExcPending
if nA!=0{goto a
}
goto bM
bE:ce=dG
cf=ca
cg=1
goto t
bF:dL=0
nF= *_i32(a,uint32(af)+4)
hL=Fn35883(m,nF,bA)
a=m.M
if hL==dL{goto eZ
}
nG= *_i32(a,uint32(hL))
dM=nG
e0:if base.I32_popcnt(dM)!=1{dN=dL
goto ap
}
hM=base.I32_ctz(dM)-1
if 4<uint32(hM){dN=dL
goto ap
}
nH=int32(*_u8(a,uint32(hM)+uint32(_consts[95])))
dN=nH
ap: *_i32(a,uint32(l5))=dN
goto bG
eZ:dM=0
goto e0
bB:nP= *_i32(a,uint32(A))
nQ= *_i32(a,uint32(nP)+4)
m.T0[nQ].(func(*base.Module,int32))(m,A)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
goto bC
aY: *_i32(a,uint32(l3)+4)=e
if aF==0{goto e1
}
nZ=Fn34204(m,aF)
a=m.M
n0=m.ExcPending
if n0!=0{goto a
}
j=b
k=nZ
goto b
e1: *_i32(a,uint32(b)+32)=25885872
K=b+240
nS=8
*_u16(a,uint32(K)+4)=uint16(nS)
*_i32(a,uint32(K))=26254004
dO= *_i32(a,uint32(b+32))
if dO==0{goto e2
}
ch=Fn35766(m,dO)
a=m.M
hN=int32(*_u16(a,uint32(K)+4))
if ch<=1023{goto e3
}
*_i32(a,uint32(K)+8)=ch
hO=hN| -32
e4: *_i32(a,uint32(K)+16)=dO
*_u16(a,uint32(K)+4)=uint16(hO)
*_i32(a,uint32(K)+12)=ch+1
e5:nU=Fn33567(m,K)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
nW=Fn35521(m,K)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
nY= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+12)=nY
j=b
k=nU
goto b
e2:nT=2
*_u16(a,uint32(K)+4)=uint16(nT)
goto e5
e3:hO=hN&31|ch<<5
goto e4
aZ:n2=2
*_u16(a,uint32(f)+4)=uint16(n2)
goto a0
aq: *_i32(a,uint32(l3)+8)=c
an=eF
goto d
l:if c<aR{goto e6
}
*_i32(a,uint32(l3)+8)=c
an=0
goto d
Y:if Q==0{jx=et
jy=P
jz=bI
jA=aA
goto by
}
cu=et
cv=P
cw=bI
cx=aA
goto D
W: *_i32(a,uint32(l3)+4)=en
po=Fn33619(m,bf)
a=m.M
pp=m.ExcPending
if pp!=0{goto a
}
an=po
goto d
V: *_i32(a,uint32(l3)+4)=eg
pm=Fn33619(m,bc)
a=m.M
pn=m.ExcPending
if pn!=0{goto a
}
an=pm
goto d
U: *_i32(a,uint32(l3)+4)=d9
pk=Fn33619(m,bH)
a=m.M
pl=m.ExcPending
if pl!=0{goto a
}
an=pk
goto d
a1:n5=0
*_u8(a,uint32(ci))=uint8(n5)
goto a2
a3:dQ=n6
goto a4
a5: *_i32(a,uint32(a8)+8)=ah
bH=aM
goto C
T:hW= -1
*_i32(a,uint32(i)+28)=hW
hX=ah+1
*_i32(a,uint32(i)+24)=hX
*_i32(a,uint32(i)+20)=25935596
dR=i+20
bC= *_i32(a,uint32(dR)+4)
n8=m.G0
q=n8-32
hY=0
*_i32(a,uint32(q)+24)=hY
*_i64(a,uint32(q)+16)=0
n9= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(q)+8)=n9
qo= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(q))=qo
oa= *_i32(a,uint32(l2)+8)
dS=int32(*_i16(a,uint32(l2)+4))
if dS<hY{goto e7
}
cj=dS>>5
e8:if cj<=bC{ai=aM
aj=hW
ak=aM
goto g
}
ob= *_i32(a,uint32(l2)+16)
if dS&2!=0{goto e9
}
hZ=ob
fa:dT=bC<<1+hZ
dU=bC
a9=aM
fb:if uint32(dU)<uint32(cj){goto fc
}
dV=65535
fd:h0=dV&65535
if h0==58{goto fe
}
h3=a9<<2
h4=q+h3
dW= *_i32(a,uint32(h4))
if dW== -1{goto z
}
h5=48
if 10<=uint32((dV-h5)&65535){goto ff
}
dX=h0-h5
fg:if dX<0{goto z
}
*_i32(a,uint32(h4))=dW+1
h6=q+16+h3
of= *_i32(a,uint32(h6))
*_i32(a,uint32(h6))=of*10+dX
ck=a9+base.B2i32(0<dW)
ar:h7=dU+1
if cj<=h7{goto z
}
h8=2
if ck<=h8{dT=dT+h8
dU=h7
a9=ck
goto fb
}
z:bD= *_i32(a,uint32(q))
if bD==0{goto fh
}
dY= *_i32(a,uint32(q)+16)
if 24<=dY{goto fi
}
dZ=dY*3600000
ia=0
oh= *_i32(a,uint32(q)+4)
if oh!=2{ai=bD
aj=ia
ak=dZ
goto g
}
ib= *_i32(a,uint32(q)+20)
if 59<ib{ai=bD
aj=ia
ak=dZ
goto g
}
ic=bD+3
d0=ib*60000+dZ
id=1
oi= *_i32(a,uint32(q)+8)
if oi!=2{goto fj
}
ie= *_i32(a,uint32(q)+24)
if 59<ie{goto fk
}
ai=bD+6
aj=2
ak=ie*1000+d0
g:if aj<0{goto fl
}
*_i32(a,uint32(dR)+4)=ai+bC
bE=ak
fm:ig= *_i32(a,uint32(i)+28)
if ig== -1{goto fn
}
if ig== -1{d8=bE
goto M
}
*_i32(a,uint32(a8)+8)=ah
iy=0
fo:bH=iy
goto C
ba:hV= -1
goto T
a7:hT=l2+6
goto a8
a9: *_i32(a,uint32(a8)+4)=ah+1
bH=aM
goto C
e7:cj=oa
goto e8
e9:hZ=l2+6
goto fa
fc:oc=int32(*_u16(a,uint32(dT)))
dV=oc
goto fd
fe:if a9==0{goto fp
}
h2=q+a9<<2
oe= *_i32(a,uint32(h2))
if oe!= -1{goto z
}
*_i32(a,uint32(h2))=0
ck=a9
goto ar
fp:h1=0
od= *_i32(a,uint32(q))
if od!=0{ck=h1
goto ar
}
ai=0
aj= -1
ak=h1
goto g
ff:dX= -1
goto fg
fh:h9=0
ai=h9
aj= -1
ak=h9
goto g
fi:og=base.I32_div_u_s(dY,int32(10))
ai=1
aj=0
ak=og*3600000
goto g
fj:ai=ic
aj=id
ak=d0
goto g
fk:ai=ic
aj=id
ak=d0
goto g
fl: *_i32(a,uint32(dR)+8)=bC
bE=0
goto fm
M:op= *_i32(a,uint32(i)+24)
*_i32(a,uint32(a8)+4)=op
if ci!=0{goto fq
}
fr:iy=d8*hV
goto fo
fn:ih= *_i32(a,uint32(i)+24)
if 3<ih-ah{d8=bE
goto M
}
*_i32(a,uint32(i)+12)=hX
*_i32(a,uint32(i)+8)=25935596
*_i32(a,uint32(i)+16)= -1
d1=i+8
cl= *_i32(a,uint32(d1)+4)
oj=m.G0
L=oj-32
eK=0
*_i64(a,uint32(L)+16)=eK
*_i64(a,uint32(L)+8)=eK
*_i64(a,uint32(L))=eK
ok= *_i32(a,uint32(l2)+8)
ii=int32(*_u16(a,uint32(l2)+4))
ij=base.I32_extend16_s(ii)
if ij<0{goto fs
}
d2=ij>>5
ft:ol= *_i32(a,uint32(l2)+16)
if ii&2!=0{goto fu
}
ik=ol
fv:d3=cl<<1+ik
d4=L
bF=0
fw:il=bF+cl
if base.B2i32(d2<=il)|base.B2i32(uint32(d2)<=uint32(il))!=0{cm=bF
goto as
}
om=int32(*_u16(a,uint32(d3)))
im=om-48
if 10<=uint32(im&65535){goto fx
}
d5=im
fy:if d5<0{cm=bF
goto as
}
*_i32(a,uint32(d4))=d5
in=bF+1
if in!=6{d3=d3+2
d4=d4+4
bF=in
goto fw
}
cm=6
as:if 0<cm{goto fz
}
fA: *_i32(a,uint32(d1)+8)=cl
iw=0
fB:oo= *_i32(a,uint32(i)+16)
if oo!= -1{d7=bE
goto at
}
ix= *_i32(a,uint32(i)+12)
if ix<=ih{d7=bE
goto at
}
*_i32(a,uint32(i)+24)=ix
d7=iw
at:d8=d7
goto M
fs:d2=ok
goto ft
fu:ik=l2+6
goto fv
fx:d5= -1
goto fy
fC: *_i32(a,uint32(d1)+4)=co+cl
iv=60
iw=((av*iv+aw)*iv+ax)*1000
goto fB
fz:io= *_i32(a,uint32(L)+16)
ip= *_i32(a,uint32(L)+12)
bG=10
iq= *_i32(a,uint32(L)+8)
ir= *_i32(a,uint32(L)+4)
is=iq+ir*bG
on= *_i32(a,uint32(L)+20)
it=iq*bG+ip
cn= *_i32(a,uint32(L))
d6=cn*bG+ir
co=cm
fD:al=0
switch co-1{case 0:goto fE
case 1:goto fF
case 2:goto fG
case 3:goto fH
case 4:goto fI
case 5:goto fJ
default:av=al
aw=al
ax=al
}
m:if 23<av{goto au
}
if 59<aw{goto au
}
if ax<60{goto fC
}
au:iu=co-1
if 0<iu{co=iu
goto fD
}
goto fA
fJ:av=d6
aw=it
ax=on+io*bG
goto m
fI:av=cn
aw=is
ax=io+ip*bG
goto m
fH:av=d6
aw=it
ax=al
goto m
fG:av=cn
aw=is
ax=al
goto m
fF:av=d6
aw=al
ax=al
goto m
fE:av=cn
aw=al
ax=al
goto m
fq:oq=1
*_u8(a,uint32(ci))=uint8(oq)
goto fr
av:iJ=int32(*_u16(a,uint32(l0)+616))
if iJ&1!=0{goto fK
}
oD= *_i32(a,uint32(l0)+620)
eb=base.I32_extend16_s(iJ)
if eb<0{goto fL
}
bb=eb>>5
fM:oE= *_i32(a,uint32(l0)+628)
if eb&2!=0{goto fN
}
iK=oE
fO:iL=0
if iL<bb{goto fP
}
iM=iL
fQ:oF=Fn35573(m,l2,t,bb,iK,bb&(bb>>31),iM)
a=m.M
iN=oF
fR:if iN!=0{goto fS
}
iT=0
oJ= *_i32(a,uint32(l0)+620)
iU=int32(*_i16(a,uint32(l0)+616))
if iU<iT{goto fT
}
iV=iU>>5
fU: *_i32(a,uint32(ba)+4)=iV+t
bc=iT
goto q
aw: *_i32(a,uint32(ba)+4)=t+iI
bc=iH
goto q
bc:oA=Fn33626(m,l0,l2,t,C+12)
a=m.M
iG= *_i32(a,uint32(C)+12)
if iG<=0{goto av
}
oB=1
*_u8(a,uint32(cp))=uint8(oB)
iH=oA
iI=iG
goto aw
bb:ow=Fn33625(m,l0,l2,t,C+12)
a=m.M
iA= *_i32(a,uint32(C)+12)
if 0<iA{iE=ow
iF=iA
goto bd
}
ox=Fn33626(m,l0,l2,t,C+12)
a=m.M
iB= *_i32(a,uint32(C)+12)
if 0<iB{iH=ox
iI=iB
goto aw
}
goto av
fK:oC=int32(*_u8(a,uint32(l2)+4))
iN=(oC^ -1)&1
goto fR
fL:bb=oD
goto fM
fN:iK=l0+618
goto fO
fP:iM=bb
goto fQ
fS:cq=0
iO=25885808
ec=Fn35766(m,iO)
a=m.M
oG=Fn35573(m,l2,t,ec,iO,cq,ec)
a=m.M
if oG==cq{ef=ec
goto N
}
iP=25885816
ed=Fn35766(m,iP)
a=m.M
iQ=0
oH=Fn35573(m,l2,t,ed,iP,iQ,ed)
a=m.M
if oH==iQ{ef=ed
goto N
}
iR=25885824
ee=Fn35766(m,iR)
a=m.M
iS=0
oI=Fn35573(m,l2,t,ee,iR,iS,ee)
a=m.M
if oI==iS{ef=ee
goto N
}
*_i32(a,uint32(ba)+8)=t
bc=cq
goto q
N: *_i32(a,uint32(ba)+4)=ef+t
bc=cq
goto q
fT:iV=oJ
goto fU
ax:i5=int32(*_u16(a,uint32(l0)+616))
if i5&1!=0{goto fV
}
oW= *_i32(a,uint32(l0)+620)
ei=base.I32_extend16_s(i5)
if ei<0{goto fW
}
be=ei>>5
fX:oX= *_i32(a,uint32(l0)+628)
if ei&2!=0{goto fY
}
i6=oX
fZ:i7=0
if i7<be{goto f0
}
i8=i7
f1:oY=Fn35573(m,l2,u,be,i6,be&(be>>31),i8)
a=m.M
i9=oY
f2:if i9!=0{goto f3
}
jf=0
o2= *_i32(a,uint32(l0)+620)
jg=int32(*_i16(a,uint32(l0)+616))
if jg<jf{goto f4
}
jh=jg>>5
f5: *_i32(a,uint32(bd)+4)=jh+u
bf=jf
goto s
ay: *_i32(a,uint32(bd)+4)=u+i4
bf=i3
goto s
bf:oT=Fn33626(m,l0,l2,u,D+12)
a=m.M
i2= *_i32(a,uint32(D)+12)
if i2<=0{goto ax
}
oU=1
*_u8(a,uint32(cr))=uint8(oU)
i3=oT
i4=i2
goto ay
be:oP=Fn33625(m,l0,l2,u,D+12)
a=m.M
iW= *_i32(a,uint32(D)+12)
if 0<iW{i0=oP
i1=iW
goto bg
}
oQ=Fn33626(m,l0,l2,u,D+12)
a=m.M
iX= *_i32(a,uint32(D)+12)
if 0<iX{i3=oQ
i4=iX
goto ay
}
goto ax
fV:oV=int32(*_u8(a,uint32(l2)+4))
i9=(oV^ -1)&1
goto f2
fW:be=oW
goto fX
fY:i6=l0+618
goto fZ
f0:i8=be
goto f1
f3:cs=0
ja=25885808
ej=Fn35766(m,ja)
a=m.M
oZ=Fn35573(m,l2,u,ej,ja,cs,ej)
a=m.M
if oZ==cs{em=ej
goto O
}
jb=25885816
ek=Fn35766(m,jb)
a=m.M
jc=0
o0=Fn35573(m,l2,u,ek,jb,jc,ek)
a=m.M
if o0==jc{em=ek
goto O
}
jd=25885824
el=Fn35766(m,jd)
a=m.M
je=0
o1=Fn35573(m,l2,u,el,jd,je,el)
a=m.M
if o1==je{em=el
goto O
}
*_i32(a,uint32(bd)+8)=u
bf=cs
goto s
O: *_i32(a,uint32(bd)+4)=em+u
bf=cs
goto s
f4:jh=o2
goto f5
bh:aR=P
bh=bI
bi=aA
goto l
bi:R=P
aN=bI
aO=aA
goto bz
bj: *_i32(a,uint32(l3)+8)=c
et=0
goto Y
bk:bg= -1
ct=eo
goto X
bl:jm=0
goto bm
bo:jp=0
goto bp
bq:pd= *_i32(a,uint32(Q)+4)
jq=Fn35883(m,pd,bJ)
a=m.M
if jq==0{goto f6
}
pe= *_i32(a,uint32(jq)+68)
jr=pe
f7:eq=jr+c
er=bJ
goto br
f6:jr=0
goto f7
bs:ju=0
goto bt
bu:es=0
goto bv
bx:cu=p
cv=bg
cw=2
cx=jw
goto D
h:if r<=S{am=S
aP=aB
aQ=aC
goto P
}
eF=0
*_i32(a,uint32(b)+28)=eF
jU=b+224
pP= *_i32(a,uint32(jU))
if pP<=eF{goto f8
}
jV=0
f9:pW= *_i32(a,uint32(b)+224)
if 0<pW{goto aq
}
jW=Fn33654(m,jV,l2,c,7,d,b+28,b+224)
a=m.M
pX=m.ExcPending
if pX!=0{goto a
}
pY= *_i32(a,uint32(b)+224)
if 0<pY{goto aq
}
if jW<=0{am=S
aP=aB
aQ=aC
goto P
}
jX=jW+c
if jX<=S{am=S
aP=aB
aQ=aC
goto P
}
pZ=Fn35515(m,f,d,0)
a=m.M
p0=m.ExcPending
if p0!=0{goto a
}
p1= *_i32(a,uint32(b)+28)
am=jX
aP=p1
aQ=2147483647
P:p2=base.B2i32(l1==17)
if l1==17{T=am
aD=aP
aE=aQ
goto A
}
if r<=am{T=am
aD=aP
aE=aQ
goto A
}
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
p3=Fn33623(m,l2,b+228,d)
a=m.M
p4=m.ExcPending
if p4!=0{goto a
}
p5= *_i32(a,uint32(b)+236)
if p5!= -1{T=am
aD=aP
aE=aQ
goto A
}
jY= *_i32(a,uint32(b)+232)
if jY<=am{T=am
aD=aP
aE=aQ
goto A
}
jZ=0
p6=Fn35515(m,f,p3,jZ)
a=m.M
p7=m.ExcPending
if p7!=0{goto a
}
T=jY
aD=jZ
aE=2147483647
A:if l1==17{aR=T
bh=aD
bi=aE
goto l
}
if r<=T{aR=T
bh=aD
bi=aE
goto l
}
*_i32(a,uint32(b)+232)=c
*_i32(a,uint32(b)+236)= -1
p8=Fn33624(m,l2,b+228,d)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
qa= *_i32(a,uint32(b)+236)
if qa!= -1{aR=T
bh=aD
bi=aE
goto l
}
j0= *_i32(a,uint32(b)+232)
if j0<=T{aR=T
bh=aD
bi=aE
goto l
}
j1=0
qb=Fn35515(m,f,p8,j1)
a=m.M
qc=m.ExcPending
if qc!=0{goto a
}
aR=j0
bh=j1
bi=2147483647
goto l
Q:pM= *_i32(a,uint32(w))
pN= *_i32(a,uint32(pM)+4)
m.T0[pN].(func(*base.Module,int32))(m,w)
a=m.M
pO=m.ExcPending
if pO!=0{goto a
}
S=eC
aB=eD
aC=eE
goto h
az:eC=ey
eD=jT
eE=jS
goto Q
ga:jS=jR
jT=2
goto az
bA:if w!=0{goto gb
}
jP= -1
if-2<R{S=R
aB=aN
aC=aO
goto h
}
ey=jP
ez=jP
gc:pF=Fn33621(m,l0,w,ez,f)
a=m.M
pG=m.ExcPending
if pG!=0{goto a
}
pH= *_i32(a,uint32(w)+4)
jQ=Fn35883(m,pH,ez)
a=m.M
if jQ==0{goto gd
}
pI= *_i32(a,uint32(jQ))
eA=pI
ge:if base.I32_popcnt(eA)!=1{goto gf
}
jR=2147483647
switch base.I32_ctz(eA)-1{case 0,3:eC=ey
eD=1
eE=jR
goto Q
case 1,4:goto ga
default:}
gf:jS=2147483647
jT=0
goto az
gb:jC= *_i32(a,uint32(w)+4)
if jC==0{goto gg
}
pz= *_i32(a,uint32(jC)+4)
jD=pz
gh:if jD<=0{goto gi
}
jF= -1
eu=jF
jG=jF
bK=0
gj:pA= *_i32(a,uint32(w)+4)
jH=Fn35883(m,pA,bK)
a=m.M
if jH==0{goto gk
}
pB= *_i32(a,uint32(jH)+68)
jI=pB
gl:if eu<jI+c{goto gm
}
ev=eu
ew=jG
gn:jL=bK+1
jM= *_i32(a,uint32(w)+4)
if jM==0{goto gp
}
pE= *_i32(a,uint32(jM)+4)
jN=pE
gq:if jL<jN{eu=ev
jG=ew
bK=jL
goto gj
}
ex=ev
jO=ew
gr:if R<ex{ey=ex
ez=jO
goto gc
}
eC=R
eD=aN
eE=aO
goto Q
gg:jD=0
goto gh
gi:jE= -1
ex=jE
jO=jE
goto gr
gk:jI=0
goto gl
gm:pC= *_i32(a,uint32(w)+4)
jJ=Fn35883(m,pC,bK)
a=m.M
if jJ==0{goto gs
}
pD= *_i32(a,uint32(jJ)+68)
jK=pD
gt:ev=jK+c
ew=bK
goto gn
gs:jK=0
goto gt
gp:jN=0
goto gq
gd:eA=0
goto ge
f8:Fn35368(m,28248920)
a=m.M
pQ=m.ExcPending
if pQ!=0{goto a
}
pR= *_i32(a,uint32(l0)+120)
if pR==0{goto gu
}
gv:pU= *(*int32)(unsafe.Add(a,_consts[92]))
Fn37808(m,pU)
a=m.M
pV= *_i32(a,uint32(l0)+120)
jV=pV
goto f9
gu:pS=Fn33648(m,l0+76,jU)
a=m.M
pT=m.ExcPending
if pT!=0{goto a
}
*_i32(a,uint32(l0)+120)=pS
goto gv
e6:qd= *_i32(a,uint32(f)+8)
j2=int32(*_i16(a,uint32(f)+4))
if j2<0{goto gw
}
j3=j2>>5
gx:if 0<j3{goto gy
}
qg=Fn33619(m,bi)
a=m.M
qh=m.ExcPending
if qh!=0{goto a
}
j4=qg
gz:if l5!=0{goto gA
}
gB: *_i32(a,uint32(l3)+4)=aR
an=j4
goto d
gw:j3=qd
goto gx
gy:qe=Fn33567(m,f)
a=m.M
qf=m.ExcPending
if qf!=0{goto a
}
j4=qe
goto gz
gA: *_i32(a,uint32(l5))=bh
goto gB
}
func Fn34648(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,c3,c4,c5,L,aF,aG,bA,c6,bB,c7,aH,c8,c9,bC,bD int32
var aI,da,an,N,db,c,dc,p,bE,ao,dd,H,bF,de,bG,df int32
var aJ,ap,dg,dh,bH,aq,di,bI,dj,dk,dl,dm,dn,do,dp,dq int32
var bJ,aK,dr,bK,bL,ds,ah,dt,bM,bN,aL,bO,ar,du,dv,dw int32
var dx,O,dy,dz,b,dA,dB,j,aM,V,ad,dC,as,dD,bP,dE int32
var bQ,bR,aN,Y,at,dF,dG,bS,dH,bT,bU,aO,I,W,dI,dJ int32
var bV,bW,aP,bX,bY,bZ,b0,b1,b2,b3,aQ,b4,b5,b6,b7,aR int32
var b8,b9,ca,aS,cb,cc,cd,ce,cf,cg,ch,aT,ci,cj,ck,cl int32
var aU,cm,cn,dK,dL,ai,dM,dN,aV,co,dO,dP,cp,cq,dQ,aW int32
var dR,cr,aX,cs,au,dS,dT,aY,dU,aZ,a0,aj,dV,ct,a1,cu int32
var dW,dX,cv,dY,dZ,d0,cw,d1,cx,cy,cz,av,aw,ax,d2,a2 int32
var Z,a3,cA,d3,cB,a4,cC,cD,d4,cE,d5,d6,cF,cG,ae,cH int32
var d7,ay,ak,a5,cI,d8,d9,J,al,ea,eb,ec,ed,ee,a6,ef int32
var cJ,cK,af,eg,eh,ei,cL,az,cM,a7,aa,cN,cO,cP,cQ,cR int32
var cS,cT,cU,cV,cW,cX,ej,ek,el,em,en,eo,ep,eq,er,es int32
var et,ag,eu,ev,ew,a8,ex,ey,q,k,ez,am,eA,d,eB,eC int32
var eD,eE,eF,eG,eH,a9,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR int32
var eS,v,eT,eU,r,eV,P,eW,eX,eY,aA,eZ,aB,e0,e1,e2 int32
var aC,e3,e4,e5,e6,e7,e8,e9,fa,cY,fb,fc,ab,fd,fe,ff int32
var cZ,c0,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,s,fq,i,fr int32
var ba,fs,e,Q,ft,t,fu,w,fv,x,fw,y,fx,fy,fz,bb int32
var fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP int32
var fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5 int32
var f6,f7,f8,l,f9,bc,ga,f,R,gb,z,gc,u,gd,A,ge int32
var gf,gg,bd,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,gu int32
var gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK int32
var gL,n,gM,be,gN,h,S,gO,B,gP,F,gQ,C,gR,gS,gT int32
var gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,g8,g9 int32
var ha,hb,hc,hd,he,hf,o,hg,bf,hh,g,T,hi,D,hj,G int32
var hk,E,hl,hm,hn,bg,ho,hp,hq,hr,hs,ht,hu,hv,hw,hx int32
var hy,hz,hA,hB,hC,hD,hE,hF,hG,hH,hI,hJ,hK,hL,hM,hN int32
var c1,hO,hP,hQ,c2,hR,hS,hT,ac,hU,U,hV,hW,hX,aD,aE int32
var K,hY,hZ,bh,bi,bj,bk,bl,bm,bn,h0,h1,bo,bp,bq,br int64
var h2,h3,bs,bt,bu,bv,h4,h5,bw,bx,by,bz,h6,h7 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ex,eE,eG,eP,eR,fb,fd,fB,fK,fM,fR,fT,fV,fX,fZ,f1
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=f3,f5,f7,gi,gs,gu,gy,gA,gC,gE,gG,gI,gK,gS,gX,g2
_,_,_,_,_,_,_,_,_,_,_,_=g4,ha,hc,he,hp,hy,hA,hD,hG,hI,hK,hM
X=0
c3=m.G0
c4=m.G4
if c3-c4<65536{goto F
}
c5=m.G0
L=c5-16
m.G0=L
aF=0
*_i32(a,uint32(L)+12)=aF
aG=L+12
bA= -1
if aG==aF{an=bA
goto h
}
c6= *_i32(a,uint32(aG))
if 0<c6{an=bA
goto h
}
if 1114112<=uint32(l1){goto G
}
if uint32(l1)<=55295{aH=int32(uint32(l1)>>4)&268435454+26129888
goto n
}
if uint32(l1)<56320{goto H
}
bB=0
I:if uint32(l1)<=65535{aH=int32(uint32(l1)>>4)&268435454+bB+26129888
goto n
}
c7=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[96])))
aH=int32(uint32(l1)>>4)&126+c7<<1+26129888
n:c8=int32(*_u16(a,uint32(aH)))
c9=int32(*_u16(a,uint32(c8<<3+l1&31<<1)+uint32(_consts[97])))
bC= *_i32(a,uint32(c9<<2)+uint32(_consts[98]))
bD=bC&1023
aI=bC&4095
if uint32(aI)<1024{an=bD
goto h
}
if uint32(aI)<2048{goto J
}
if uint32(aI)<3072{goto K
}
da=int32(*_u16(a,uint32(bD<<1)+uint32(_consts[99])))
an=da
h:N=an
i:db= *_i32(a,uint32(L)+12)
if 0<db{aD=aF
aE=L
goto j
}
c=L+12
dc=m.G0
p=dc-128
m.G0=p
bE=N-23
if 15<uint32(bE){q=X
k=L
goto o
}
if int32(1)<<(uint(bE)%32)&32803==0{q=X
k=L
goto o
}
ao=p- -64
dd=m.G0
H=dd-16
m.G0=H
bF=Fn35658(m,8636404,9844351,c)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
bG=Fn35660(m,bF,8771969,bF,c)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
aJ=0
if 212<uint32(N){aq=aJ
goto k
}
ap= *_i32(a,uint32(N<<2)+uint32(_consts[100]))
if ap==0{aq=aJ
goto k
}
dg=int32(*_i8(a,uint32(ap)+uint32(_consts[101])))
if dg<=0{aq=aJ
goto k
}
dh=int32(*_u8(a,uint32(ap)+uint32(_consts[102])))
if dh!=0{goto L
}
bH=0
M:aq=bH
k:di=2
*_u16(a,uint32(ao)+4)=uint16(di)
*_i32(a,uint32(ao))=26254004
*_i32(a,uint32(H)+12)=0
bI=Fn35668(m,bG,aq,H+12,c)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(H)+4)=bI
dk= *_i32(a,uint32(c))
if dk<=0{goto N
}
Fn35503(m,ao)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
O:Fn35641(m,bG)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
m.G0=H+16
dq= *_i32(a,uint32(c))
if 0<dq{a8=X
goto p
}
bJ=0
*_i32(a,uint32(p)+60)=bJ
*_i32(a,uint32(p)+12)=40
*_u16(a,uint32(p)+16)=uint16(bJ)
*_i32(a,uint32(p)+8)=p+17
aK=Fn34276(m,p+8,p- -64,c)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bK=p+8
bL= *_i32(a,uint32(bK)+52)
if bL<=0{goto P
}
ds= *_i32(a,uint32(bK))
ah=bL-1
Q:dt=int32(*_u8(a,uint32(ah+ds)))
if 46!=dt{goto R
}
bN=ah
S:aL=bN
T:bO=0
if bO<aL{goto U
}
ar=bO
V:du= *_i32(a,uint32(aK)+52)
if ar<du{goto W
}
X:dx= *_i32(a,uint32(p)+8)
O=Fn35679(m,8636404,dx,c)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
dz= *_i32(a,uint32(c))
if dz<=0{goto Y
}
if O==0{ag=X
goto e
}
Fn35641(m,O)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
ag=X
e:eu=int32(*_u8(a,uint32(p)+16))
if eu==0{a8=ag
goto p
}
ev= *_i32(a,uint32(p)+8)
Fn34280(m,ev)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
a8=ag
p:ex=Fn35521(m,p- -64)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
q=a8
k=L
o:m.G0=p+128
ez= *_i32(a,uint32(k)+12)
if 0<ez{goto f
}
if q==0{goto f
}
am=k+12
eA=m.G0
d=eA-240
m.G0=d
eB=2
*_u16(a,uint32(d)+172)=uint16(eB)
*_i32(a,uint32(d)+168)=26254004
switch N-28{case 0:goto Z
default:case 10:goto aa
}
a9=0
if q==a9{ab=a9
goto q
}
eI= *_i32(a,uint32(q))
Fn35245(m,eI)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
eK= *_i32(a,uint32(q)+144)
Fn35641(m,eK)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
Fn33742(m,q)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
ab=a9
q:fd=Fn35521(m,d+168)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
m.G0=d+240
ff= *_i32(a,uint32(k)+12)
cZ=0
if ab!=0{goto ab
}
c0=cZ
ac:if c0!=0{aD=ab
aE=k
goto j
}
if ab!=0{goto ad
}
if q!=0{goto ae
}
f: *_i32(a,uint32(k)+12)=0
fo= *_i32(a,uint32(l0))
fp= *_i32(a,uint32(fo)+20)
s=m.T0[fp].(func(*base.Module,int32,int32)int32)(m,l0,N)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if s!=0{goto af
}
ag:aD=0
aE=k
j:m.G0=aE+16
return aD
F:base.Wasm_trap_unreachable()
for{}
G: *_i32(a,uint32(aG))=1
N= -1
goto i
H:bB=640
goto I
J:N=0
goto i
K:N=1
goto i
a:return 0
L:bH=ap+25958449
goto M
N: *_i32(a,uint32(H)+8)=bI
dl= *_i32(a,uint32(H)+12)
Fn35513(m,ao,1,H+8,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(H)+8)
*_i32(a,uint32(H))=dn
goto O
P:aL= -1
goto T
R:bM=1
if 2<=ah+bM{ah=ah-bM
goto Q
}
bN= -1
goto S
U:ar=aL
goto V
W: *_i32(a,uint32(aK)+52)=ar
dv= *_i32(a,uint32(aK))
dw=0
*_u8(a,uint32(dv+ar))=uint8(dw)
goto X
Y:b=Fn34278(m,148)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if b==0{ag=X
goto e
}
dB=m.G0
j=dB-160
m.G0=j
*_i32(a,uint32(b)+144)=O
K=0
*_i64(a,uint32(b)+136)=K
aM=25984728
*_i32(a,uint32(b)+132)=aM
V=0
*_i32(a,uint32(b)+128)=V
*_i64(a,uint32(b)+120)=K
ad=25984788
*_i32(a,uint32(b)+116)=ad
*_i64(a,uint32(b)+108)=K
*_i32(a,uint32(b)+104)=aM
*_i32(a,uint32(b)+100)=V
*_i64(a,uint32(b)+92)=K
*_i32(a,uint32(b)+88)=ad
*_i32(a,uint32(b)+84)=V
*_i64(a,uint32(b)+76)=K
*_i32(a,uint32(b)+72)=ad
*_i64(a,uint32(b)+64)=K
*_i32(a,uint32(b)+60)=aM
*_i32(a,uint32(b)+56)=V
*_i64(a,uint32(b)+48)=K
*_i32(a,uint32(b)+44)=ad
*_i32(a,uint32(b)+40)=V
*_i64(a,uint32(b)+32)=K
*_i32(a,uint32(b)+28)=ad
*_i32(a,uint32(b)+24)=V
*_i64(a,uint32(b)+16)=K
*_i32(a,uint32(b)+12)=ad
*_i32(a,uint32(b)+8)=V
*_i64(a,uint32(b))=K
dC= *_i32(a,uint32(c))
if V<dC{goto r
}
as=Fn35666(m,O,8576739,0,c)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
bP= -1
if c==0{aN=bP
goto s
}
dE= *_i32(a,uint32(c))
if 0<dE{aN=bP
goto s
}
if as==0{goto ah
}
bQ= *_i32(a,uint32(as)+88)
if bQ&-268435456!=1879048192{goto ai
}
bR=4
aN=bQ<<(uint(bR)%32)>>(uint(bR)%32)
s:Y=aN
t:at=Fn35666(m,O,8540618,0,c)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(c))
if 0<dG{goto l
}
bS= -1
if c==0{aO=bS
goto u
}
dH= *_i32(a,uint32(c))
if 0<dH{aO=bS
goto u
}
if at==0{goto aj
}
bT= *_i32(a,uint32(at)+88)
if bT&-268435456!=1879048192{goto ak
}
bU=4
aO=bT<<(uint(bU)%32)>>(uint(bU)%32)
u:I=aO
v:W=Fn35668(m,O,8922776,0,c)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(c))
if 0<dJ{goto l
}
bV=25984460
bW=0
if W==bW{b8=bW
goto al
}
if W==bV{aR=0
goto w
}
aP=int32(*_u16(a,uint32(W)))
bX=int32(*(*uint16)(unsafe.Add(a,_consts[103])))
if aP!=bX{b6=bX
b7=aP
goto am
}
bY=bV
bZ=W
b0=aP
an:b1=0
if b0&65535==b1{aR=b1
goto w
}
b2=2
b3=bZ+b2
aQ=int32(*_u16(a,uint32(b3)))
b4=bY+b2
b5=int32(*_u16(a,uint32(b4)))
if aQ==b5{bY=b4
bZ=b3
b0=aQ
goto an
}
b6=b5
b7=aQ
am:aR=b7&65535-b6
w:b8=aR
al:if b8!=0{goto ao
}
cn=1
ap: *_i32(a,uint32(b)+4)=cn
aq:dK=Fn35668(m,O,8799498,0,c)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
*_i32(a,uint32(b)+8)=dK
ai=Fn35666(m,O,9147760,0,c)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
dN= *_i32(a,uint32(c))
if dN<=0{goto ar
}
as:if ai==0{goto l
}
Fn35641(m,ai)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
l:if at!=0{goto at
}
au:if as==0{goto r
}
Fn35641(m,as)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
r:m.G0=j+160
en= *_i32(a,uint32(c))
if en<=0{goto av
}
eo= *_i32(a,uint32(b))
Fn35245(m,eo)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq= *_i32(a,uint32(b)+144)
Fn35641(m,eq)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn33742(m,b)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
ag=X
goto e
ah: *_i32(a,uint32(c))=1
Y= -1
goto t
ai: *_i32(a,uint32(c))=17
Y= -1
goto t
aj: *_i32(a,uint32(c))=1
I= -1
goto v
ak: *_i32(a,uint32(c))=17
I= -1
goto v
ao:b9=25984482
ca=0
if W==ca{cm=ca
goto aw
}
if W==b9{aU=0
goto x
}
aS=int32(*_u16(a,uint32(W)))
cb=int32(*(*uint16)(unsafe.Add(a,_consts[104])))
if aS!=cb{ck=cb
cl=aS
goto ax
}
cc=b9
cd=W
ce=aS
ay:cf=0
if ce&65535==cf{aU=cf
goto x
}
cg=2
ch=cd+cg
aT=int32(*_u16(a,uint32(ch)))
ci=cc+cg
cj=int32(*_u16(a,uint32(ci)))
if aT==cj{cc=ci
cd=ch
ce=aT
goto ay
}
ck=cj
cl=aT
ax:aU=cl&65535-ck
x:cm=aU
aw:if cm!=0{goto aq
}
cn=2
goto ap
ar:aV=0
*_i32(a,uint32(j)+156)=aV
co=j+156
if c!=0{goto az
}
aA:au=0
y:dS=Fn35240(m,21777,21778,0,c)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
*_i32(a,uint32(b))=dS
aY=j+44
base.MemoryFill(m,aY,int32(0),int32(112))
*_i32(a,uint32(j)+36)= -1
*_i64(a,uint32(j)+28)=0
*_i32(a,uint32(j)+24)=26272392
Fn35665(m,O,8518196,aY,j+24,c)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
aZ=j+8
a0=j+24
aj=0
dV= *_i32(a,uint32(c))
if aj<dV{av=aj
aw=aj
ax=aj
goto m
}
ct= *_i32(a,uint32(a0)+12)
a1=ct&268435455
switch int32(uint32(ct)>>28)-8{case 0:goto aB
case 1:goto aC
default:}
*_i32(a,uint32(c))=17
cx=0
cy=cx
cz=cx
aD:av=0
aw=cy
ax=cz
m: *_i32(a,uint32(aZ)+8)=ax
*_i32(a,uint32(aZ)+4)=av
*_i32(a,uint32(aZ))=aw
d2= *_i32(a,uint32(c))
if 0<d2{goto z
}
a2= *_i32(a,uint32(j)+16)
if 0<a2{goto aE
}
aF:az=4
*_i32(a,uint32(b)+140)=az
*_i32(a,uint32(b)+128)=az
*_i32(a,uint32(b)+96)=I
*_i32(a,uint32(b)+80)=Y
*_i32(a,uint32(b)+52)=I
*_i32(a,uint32(b)+36)=Y
*_i32(a,uint32(b)+24)=Y
*_i32(a,uint32(b)+16)=au
cM=1
*_i32(a,uint32(b)+124)=I<<(uint(cM)%32)
a7=2
aa=I<<(uint(a7)%32)
*_i32(a,uint32(b)+112)=aa
*_i32(a,uint32(b)+100)=aa
*_i32(a,uint32(b)+84)=aa
*_i32(a,uint32(b)+68)=aa
*_i32(a,uint32(b)+56)=aa
*_i32(a,uint32(b)+40)=aa
cN=a2+cM
*_i32(a,uint32(b)+20)=cN
cO=au+cN*Y<<(uint(a7)%32)
*_i32(a,uint32(b)+32)=cO
cP=I*Y<<(uint(az)%32)
cQ=cO+cP
*_i32(a,uint32(b)+48)=cQ
cR=aa*I<<(uint(a7)%32)
cS=cQ+cR
*_i32(a,uint32(b)+64)=cS
cT=I<<(uint(az)%32)
cU=cS+cT
*_i32(a,uint32(b)+76)=cU
cV=cU+cP
*_i32(a,uint32(b)+92)=cV
cW=cV+cR
*_i32(a,uint32(b)+108)=cW
cX=cW+cT
*_i32(a,uint32(b)+120)=cX
*_i32(a,uint32(b)+136)=cX+I<<5
z:Fn35641(m,aY)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
goto as
az:dO= *_i32(a,uint32(c))
if 0<dO{au=aV
goto y
}
if ai!=0{goto aG
}
cs=1
aH: *_i32(a,uint32(c))=cs
goto aA
aG:dP= *_i32(a,uint32(ai)+4)
cp= *_i32(a,uint32(ai)+88)
if cp&-268435456== -536870912{goto aI
}
cr=0
aX=aV
aJ:if co!=0{goto aK
}
aL:if aX!=0{au=aX
goto y
}
cs=17
goto aH
aI:cq=cp&268435455
if cq!=0{goto aM
}
aW=26272376
aN:dR= *_i32(a,uint32(aW))
cr=dR
aX=aW+4
goto aJ
aM:dQ= *_i32(a,uint32(dP+20)+4)
aW=dQ+cq<<2
goto aN
aK: *_i32(a,uint32(co))=cr
goto aL
aC:dZ= *_i32(a,uint32(a0)+4)
d0= *_i32(a,uint32(dZ)+8)
cw=d0+a1<<1
d1=int32(*_u16(a,uint32(cw)))
cy=cw+2
cz=d1
goto aD
aB:if a1!=0{dW= *_i32(a,uint32(a0)+4)
dX= *_i32(a,uint32(dW)+4)
cv=dX+a1<<2
dY= *_i32(a,uint32(cv))
av=cv+4
aw=0
ax=dY
goto m
}
cu=0
av=cu
aw=cu
ax=aj
goto m
aE:Z=0
aO:a3=j+8
cA=j+24
if Z<0{goto A
}
d3= *_i32(a,uint32(a3)+8)
if d3<=Z{goto A
}
cB= *_i32(a,uint32(a3))
if cB!=0{goto aP
}
d5= *_i32(a,uint32(a3)+4)
d6= *_i32(a,uint32(d5+Z<<2))
cF=d6
aQ: *_i32(a,uint32(cA)+12)=cF
A:cG=j+24
ae=j+4
cH=0
d7= *_i32(a,uint32(c))
if d7<=cH{goto aR
}
cK=cH
aS:af=cK
d:eg= *_i32(a,uint32(b))
Fn35258(m,eg,af,Z,c)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei= *_i32(a,uint32(c))
if 0<ei{goto z
}
cL=Z+1
if a2!=cL{Z=cL
goto aO
}
goto aF
aP:a4=int32(*_u16(a,uint32(cB+Z<<1)))
cC= *_i32(a,uint32(cA)+4)
cD= *_i32(a,uint32(cC)+32)
if cD<=a4{goto aT
}
cE=a4
aU:cF=cE|1610612736
goto aQ
aT:d4= *_i32(a,uint32(cC)+28)
cE=d4+(a4-cD)
goto aU
aR:ay= *_i32(a,uint32(cG)+4)
ak= *_i32(a,uint32(cG)+12)
if ak&-268435456==1610612736{goto aV
}
if uint32(ak)<=268435455{goto aW
}
*_i32(a,uint32(c))=17
cJ=0
*_i32(a,uint32(ae))=cJ
cK=cJ
goto aS
aV:a5=ak&268435455
cI= *_i32(a,uint32(ay)+28)
if a5<cI{goto aX
}
d9= *_i32(a,uint32(ay)+8)
J=d9+(a5-cI)<<1
aY:al=int32(*_u16(a,uint32(J)))
if al&64512!=56320{goto aZ
}
if uint32(al)<=57326{goto a0
}
if uint32(al)<=57342{goto a1
}
ec=int32(*_u16(a,uint32(J)+4))
ed=int32(*_u16(a,uint32(J)+2))
*_i32(a,uint32(ae))=ec|ed<<16
af=J+6
goto d
aX:d8= *_i32(a,uint32(ay)+24)
J=d8+a5<<1
goto aY
aZ:ea=Fn35766(m,J)
a=m.M
*_i32(a,uint32(ae))=ea
af=J
goto d
a0: *_i32(a,uint32(ae))=al&1023
af=J+2
goto d
a1:eb=int32(*_u16(a,uint32(J)+2))
*_i32(a,uint32(ae))=eb|al<<16+537985024
af=J+4
goto d
aW:if ak!=0{goto a2
}
a6=26272368
a3:ef= *_i32(a,uint32(a6))
*_i32(a,uint32(ae))=ef
af=a6+4
goto d
a2:ee= *_i32(a,uint32(ay)+4)
a6=ee+ak<<2
goto a3
at:Fn35641(m,at)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto au
av:ag=b
goto e
B:v=d+16
bh=0
*_i64(a,uint32(v)+24)=bh
eT=0
*_u8(a,uint32(v)+20)=uint8(eT)
*_i64(a,uint32(v)+12)=4294967321
*_i64(a,uint32(v)+32)=bh
*_i64(a,uint32(v)+40)=bh
*_i64(a,uint32(v)+48)=4785074604081152
*_i32(a,uint32(v)+8)=d+68
*_i32(a,uint32(v)+4)=26253776
*_i32(a,uint32(v))=26253720
Fn35483(m,v,d+168,am)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
r=Fn34278(m,164)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if r!=0{goto a4
}
*_i32(a,uint32(am))=7
a5:cY=0
a6:fb=Fn35414(m,v)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
ab=cY
goto q
aa: *_i32(a,uint32(d)+236)=27
*_i32(a,uint32(d)+232)=25984544
eN=2
*_u16(a,uint32(d)+20)=uint16(eN)
*_i32(a,uint32(d)+16)=26254004
hZ= *_i64(a,uint32(d)+232)
*_i64(a,uint32(d))=hZ
Fn35561(m,d+16,d)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
eP=Fn35529(m,d+168,d+16)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR=Fn35521(m,d+16)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
goto B
Z: *_i32(a,uint32(d)+236)=27
*_i32(a,uint32(d)+232)=25984600
eC=2
*_u16(a,uint32(d)+20)=uint16(eC)
*_i32(a,uint32(d)+16)=26254004
hY= *_i64(a,uint32(d)+232)
*_i64(a,uint32(d)+8)=hY
Fn35561(m,d+16,d+8)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=Fn35529(m,d+168,d+16)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG=Fn35521(m,d+16)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto B
a4: *_i32(a,uint32(r))=25985296
*_i32(a,uint32(r))=25983124
P=r+4
bi=0
*_i64(a,uint32(P)+24)=bi
eW=0
*_u8(a,uint32(P)+20)=uint8(eW)
*_i64(a,uint32(P)+12)=4294967321
*_i64(a,uint32(P)+32)=bi
*_i64(a,uint32(P)+40)=bi
*_i64(a,uint32(P)+48)=4785074604081152
*_i32(a,uint32(P)+8)=r+56
*_i32(a,uint32(P)+4)=26253776
*_i32(a,uint32(P))=26253720
*_i32(a,uint32(r)+156)=q
*_i32(a,uint32(r))=25984512
eX= *_i32(a,uint32(am))
if 0<eX{goto a7
}
eY= *_i32(a,uint32(q)+4)
switch eY-1{case 0:goto a8
case 1:goto a9
default:}
base.Wasm_trap_unreachable()
for{}
C:e7= *_i32(a,uint32(am))
if e7<=0{cY=r
goto a6
}
e8= *_i32(a,uint32(r))
e9= *_i32(a,uint32(e8)+4)
m.T0[e9].(func(*base.Module,int32))(m,r)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto a5
ba:e4= *_i32(a,uint32(r))
e5= *_i32(a,uint32(e4)+20)
m.T0[e5].(func(*base.Module,int32,int32))(m,r,v)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
goto C
D: *_i32(a,uint32(r)+156)=0
goto C
a7: *_i32(a,uint32(r)+160)=0
goto D
g: *_i32(a,uint32(r)+160)=aC
e3= *_i32(a,uint32(am))
if e3<=0{goto ba
}
goto D
bb: *_i32(a,uint32(aA))=25984920
e2= *_i32(a,uint32(q))
*_i32(a,uint32(aA)+4)=e2
aC=aA
goto g
a9:aB=Fn34278(m,8)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if aB==0{goto bc
}
*_i32(a,uint32(aB))=25984984
e1= *_i32(a,uint32(q))
*_i32(a,uint32(aB)+4)=e1
aC=aB
goto g
a8:aA=Fn34278(m,8)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if aA!=0{goto bb
}
aC=0
goto g
bc:aC=0
goto g
ab:c0=base.B2i32(ff<=cZ)
goto ac
ad:fg= *_i32(a,uint32(ab))
fh= *_i32(a,uint32(fg)+4)
m.T0[fh].(func(*base.Module,int32))(m,ab)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto f
ae:fj= *_i32(a,uint32(q))
Fn35245(m,fj)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
fl= *_i32(a,uint32(q)+144)
Fn35641(m,fl)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
Fn33742(m,q)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto f
af:switch N-17{case 0,3,5:goto bd
case 1:goto be
default:U=s
case 6:goto bf
case 7:goto bg
case 11:goto bh
case 21:goto bi
}
b:hV= *_i32(a,uint32(U))
hW= *_i32(a,uint32(hV)+4)
m.T0[hW].(func(*base.Module,int32))(m,U)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
goto ag
c:hU= *_i32(a,uint32(k)+12)
if hU<=0{aD=ac
aE=k
goto j
}
U=ac
goto b
bd:c2=Fn34278(m,684)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
if c2==0{U=s
goto b
}
hS=Fn34617(m,c2,s,1,k+12)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
ac=hS
goto c
be:c1=Fn34278(m,684)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
if c1==0{U=s
goto b
}
hP=Fn34617(m,c1,s,0,k+12)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
ac=hP
goto c
bf:o=Fn34278(m,616)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
if o==0{U=s
goto b
}
bf=k+12
hh=m.G0
g=hh-240
m.G0=g
*_i32(a,uint32(o))=25985296
*_i32(a,uint32(o))=25983124
T=o+4
bw=0
*_i64(a,uint32(T)+24)=bw
hi=0
*_u8(a,uint32(T)+20)=uint8(hi)
*_i64(a,uint32(T)+12)=4294967321
*_i64(a,uint32(T)+32)=bw
*_i64(a,uint32(T)+40)=bw
*_i64(a,uint32(T)+48)=4785074604081152
*_i32(a,uint32(T)+8)=o+56
*_i32(a,uint32(T)+4)=26253776
*_i32(a,uint32(T))=26253720
*_i32(a,uint32(o))=25983640
D=o+156
bx=0
*_i64(a,uint32(D)+24)=bx
hj=0
*_u8(a,uint32(D)+20)=uint8(hj)
*_i64(a,uint32(D)+12)=4294967321
*_i64(a,uint32(D)+32)=bx
*_i64(a,uint32(D)+40)=bx
*_i64(a,uint32(D)+48)=4785074604081152
*_i32(a,uint32(D)+8)=o+208
*_i32(a,uint32(D)+4)=26253776
*_i32(a,uint32(D))=26253720
G=o+308
by=0
*_i64(a,uint32(G)+24)=by
hk=0
*_u8(a,uint32(G)+20)=uint8(hk)
*_i64(a,uint32(G)+12)=4294967321
*_i64(a,uint32(G)+32)=by
*_i64(a,uint32(G)+40)=by
*_i64(a,uint32(G)+48)=4785074604081152
*_i32(a,uint32(G)+8)=o+360
*_i32(a,uint32(G)+4)=26253776
*_i32(a,uint32(G))=26253720
E=o+460
bz=0
*_i64(a,uint32(E)+24)=bz
hl=0
*_u8(a,uint32(E)+20)=uint8(hl)
*_i64(a,uint32(E)+12)=4294967321
*_i64(a,uint32(E)+32)=bz
*_i64(a,uint32(E)+40)=bz
*_i64(a,uint32(E)+48)=4785074604081152
*_i32(a,uint32(E)+8)=o+512
*_i32(a,uint32(E)+4)=26253776
*_i32(a,uint32(E))=26253720
*_i32(a,uint32(o)+612)=s
*_i32(a,uint32(g)+84)=27
*_i32(a,uint32(g)+80)=25983668
hm=2
*_u16(a,uint32(g)+20)=uint16(hm)
*_i32(a,uint32(g)+16)=26254004
h6= *_i64(a,uint32(g)+80)
*_i64(a,uint32(g)+8)=h6
Fn35561(m,g+16,g+8)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
bg=Fn35481(m,g+80,g+16,bf)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
hp=Fn35521(m,g+16)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
hr= *_i32(a,uint32(bf))
if hr<=0{goto bj
}
E: *_i32(a,uint32(g)+236)=33
*_i32(a,uint32(g)+232)=25983724
hv=2
*_u16(a,uint32(g)+20)=uint16(hv)
*_i32(a,uint32(g)+16)=26254004
h7= *_i64(a,uint32(g)+232)
*_i64(a,uint32(g))=h7
Fn35561(m,g+16,g)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
Fn35483(m,E,g+16,bf)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
hy=Fn35521(m,g+16)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
hA=Fn35407(m,E,32)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
Fn35410(m,D,bg)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
hD=Fn35404(m,G,6016,6067)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
Fn35447(m,D,6098)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
hG=Fn35449(m,E)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
hI=Fn35449(m,D)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
hK=Fn35449(m,G)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
hM=Fn35414(m,bg)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
m.G0=g+240
ac=o
goto c
bh:n=Fn34278(m,616)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if n==0{U=s
goto b
}
be=k+12
gN=m.G0
h=gN-96
m.G0=h
*_i32(a,uint32(n))=25985296
*_i32(a,uint32(n))=25983124
S=n+4
bs=0
*_i64(a,uint32(S)+24)=bs
gO=0
*_u8(a,uint32(S)+20)=uint8(gO)
*_i64(a,uint32(S)+12)=4294967321
*_i64(a,uint32(S)+32)=bs
*_i64(a,uint32(S)+40)=bs
*_i64(a,uint32(S)+48)=4785074604081152
*_i32(a,uint32(S)+8)=n+56
*_i32(a,uint32(S)+4)=26253776
*_i32(a,uint32(S))=26253720
*_i32(a,uint32(n))=25983480
B=n+156
bt=0
*_i64(a,uint32(B)+24)=bt
gP=0
*_u8(a,uint32(B)+20)=uint8(gP)
*_i64(a,uint32(B)+12)=4294967321
*_i64(a,uint32(B)+32)=bt
*_i64(a,uint32(B)+40)=bt
*_i64(a,uint32(B)+48)=4785074604081152
*_i32(a,uint32(B)+8)=n+208
*_i32(a,uint32(B)+4)=26253776
*_i32(a,uint32(B))=26253720
F=n+308
bu=0
*_i64(a,uint32(F)+24)=bu
gQ=0
*_u8(a,uint32(F)+20)=uint8(gQ)
*_i64(a,uint32(F)+12)=4294967321
*_i64(a,uint32(F)+32)=bu
*_i64(a,uint32(F)+40)=bu
*_i64(a,uint32(F)+48)=4785074604081152
*_i32(a,uint32(F)+8)=n+360
*_i32(a,uint32(F)+4)=26253776
*_i32(a,uint32(F))=26253720
C=n+460
bv=0
*_i64(a,uint32(C)+24)=bv
gR=0
*_u8(a,uint32(C)+20)=uint8(gR)
*_i64(a,uint32(C)+12)=4294967321
*_i64(a,uint32(C)+32)=bv
*_i64(a,uint32(C)+40)=bv
*_i64(a,uint32(C)+48)=4785074604081152
*_i32(a,uint32(C)+8)=n+512
*_i32(a,uint32(C)+4)=26253776
*_i32(a,uint32(C))=26253720
*_i32(a,uint32(n)+612)=s
gS=Fn35404(m,F,4096,4138)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
*_i32(a,uint32(h)+92)=27
*_i32(a,uint32(h)+88)=25983508
gU=2
*_u16(a,uint32(h)+28)=uint16(gU)
*_i32(a,uint32(h)+24)=26254004
h4= *_i64(a,uint32(h)+88)
*_i64(a,uint32(h)+16)=h4
Fn35561(m,h+24,h+16)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
Fn35483(m,B,h+24,be)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
gX=Fn35521(m,h+24)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
*_i32(a,uint32(h)+92)=33
*_i32(a,uint32(h)+88)=25983564
gZ=2
*_u16(a,uint32(h)+28)=uint16(gZ)
*_i32(a,uint32(h)+24)=26254004
h5= *_i64(a,uint32(h)+88)
*_i64(a,uint32(h)+8)=h5
Fn35561(m,h+24,h+8)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
Fn35483(m,C,h+24,be)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2=Fn35521(m,h+24)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
g4=Fn35407(m,C,32)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6= *_i32(a,uint32(be))
if g6<=0{goto bk
}
bl:ha=Fn35449(m,C)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
hc=Fn35449(m,B)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
he=Fn35449(m,F)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
m.G0=h+96
ac=n
goto c
bg:l=Fn34278(m,616)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if l==0{U=s
goto b
}
bc=k+12
ga=m.G0
f=ga-240
m.G0=f
*_i32(a,uint32(l))=25985296
*_i32(a,uint32(l))=25983124
R=l+4
bo=0
*_i64(a,uint32(R)+24)=bo
gb=0
*_u8(a,uint32(R)+20)=uint8(gb)
*_i64(a,uint32(R)+12)=4294967321
*_i64(a,uint32(R)+32)=bo
*_i64(a,uint32(R)+40)=bo
*_i64(a,uint32(R)+48)=4785074604081152
*_i32(a,uint32(R)+8)=l+56
*_i32(a,uint32(R)+4)=26253776
*_i32(a,uint32(R))=26253720
*_i32(a,uint32(l))=25983320
z=l+156
bp=0
*_i64(a,uint32(z)+24)=bp
gc=0
*_u8(a,uint32(z)+20)=uint8(gc)
*_i64(a,uint32(z)+12)=4294967321
*_i64(a,uint32(z)+32)=bp
*_i64(a,uint32(z)+40)=bp
*_i64(a,uint32(z)+48)=4785074604081152
*_i32(a,uint32(z)+8)=l+208
*_i32(a,uint32(z)+4)=26253776
*_i32(a,uint32(z))=26253720
u=l+308
bq=0
*_i64(a,uint32(u)+24)=bq
gd=0
*_u8(a,uint32(u)+20)=uint8(gd)
*_i64(a,uint32(u)+12)=4294967321
*_i64(a,uint32(u)+32)=bq
*_i64(a,uint32(u)+40)=bq
*_i64(a,uint32(u)+48)=4785074604081152
*_i32(a,uint32(u)+8)=l+360
*_i32(a,uint32(u)+4)=26253776
*_i32(a,uint32(u))=26253720
A=l+460
br=0
*_i64(a,uint32(A)+24)=br
ge=0
*_u8(a,uint32(A)+20)=uint8(ge)
*_i64(a,uint32(A)+12)=4294967321
*_i64(a,uint32(A)+32)=br
*_i64(a,uint32(A)+40)=br
*_i64(a,uint32(A)+48)=4785074604081152
*_i32(a,uint32(A)+8)=l+512
*_i32(a,uint32(A)+4)=26253776
*_i32(a,uint32(A))=26253720
*_i32(a,uint32(l)+612)=s
*_i32(a,uint32(f)+84)=27
*_i32(a,uint32(f)+80)=25983348
gf=2
*_u16(a,uint32(f)+20)=uint16(gf)
*_i32(a,uint32(f)+16)=26254004
h2= *_i64(a,uint32(f)+80)
*_i64(a,uint32(f)+8)=h2
Fn35561(m,f+16,f+8)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
bd=Fn35481(m,f+80,f+16,bc)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
gi=Fn35521(m,f+16)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk= *_i32(a,uint32(bc))
if gk<=0{goto bm
}
bn: *_i32(a,uint32(f)+236)=33
*_i32(a,uint32(f)+232)=25983404
gp=2
*_u16(a,uint32(f)+20)=uint16(gp)
*_i32(a,uint32(f)+16)=26254004
h3= *_i64(a,uint32(f)+232)
*_i64(a,uint32(f))=h3
Fn35561(m,f+16,f)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
Fn35483(m,A,f+16,bc)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
gs=Fn35521(m,f+16)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
gu=Fn35407(m,A,32)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
Fn35410(m,z,bd)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
Fn35446(m,z,3776,3780)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
gy=Fn35404(m,u,3713,3758)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
gA=Fn35404(m,u,3804,3805)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC=Fn35404(m,u,3776,3780)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
gE=Fn35449(m,A)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
gG=Fn35449(m,z)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI=Fn35449(m,u)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
gK=Fn35414(m,bd)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
m.G0=f+240
ac=l
goto c
bi:i=Fn34278(m,768)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if i==0{U=s
goto b
}
ba=k+12
fs=m.G0
e=fs-240
m.G0=e
*_i32(a,uint32(i))=25985296
*_i32(a,uint32(i))=25983124
Q=i+4
bj=0
*_i64(a,uint32(Q)+24)=bj
ft=0
*_u8(a,uint32(Q)+20)=uint8(ft)
*_i64(a,uint32(Q)+12)=4294967321
*_i64(a,uint32(Q)+32)=bj
*_i64(a,uint32(Q)+40)=bj
*_i64(a,uint32(Q)+48)=4785074604081152
*_i32(a,uint32(Q)+8)=i+56
*_i32(a,uint32(Q)+4)=26253776
*_i32(a,uint32(Q))=26253720
*_i32(a,uint32(i))=25983160
t=i+156
bk=0
*_i64(a,uint32(t)+24)=bk
fu=0
*_u8(a,uint32(t)+20)=uint8(fu)
*_i64(a,uint32(t)+12)=4294967321
*_i64(a,uint32(t)+32)=bk
*_i64(a,uint32(t)+40)=bk
*_i64(a,uint32(t)+48)=4785074604081152
*_i32(a,uint32(t)+8)=i+208
*_i32(a,uint32(t)+4)=26253776
*_i32(a,uint32(t))=26253720
w=i+308
bl=0
*_i64(a,uint32(w)+24)=bl
fv=0
*_u8(a,uint32(w)+20)=uint8(fv)
*_i64(a,uint32(w)+12)=4294967321
*_i64(a,uint32(w)+32)=bl
*_i64(a,uint32(w)+40)=bl
*_i64(a,uint32(w)+48)=4785074604081152
*_i32(a,uint32(w)+8)=i+360
*_i32(a,uint32(w)+4)=26253776
*_i32(a,uint32(w))=26253720
x=i+460
bm=0
*_i64(a,uint32(x)+24)=bm
fw=0
*_u8(a,uint32(x)+20)=uint8(fw)
*_i64(a,uint32(x)+12)=4294967321
*_i64(a,uint32(x)+32)=bm
*_i64(a,uint32(x)+40)=bm
*_i64(a,uint32(x)+48)=4785074604081152
*_i32(a,uint32(x)+8)=i+512
*_i32(a,uint32(x)+4)=26253776
*_i32(a,uint32(x))=26253720
y=i+612
bn=0
*_i64(a,uint32(y)+24)=bn
fx=0
*_u8(a,uint32(y)+20)=uint8(fx)
*_i64(a,uint32(y)+12)=4294967321
*_i64(a,uint32(y)+32)=bn
*_i64(a,uint32(y)+40)=bn
*_i64(a,uint32(y)+48)=4785074604081152
*_i32(a,uint32(y)+8)=i+664
*_i32(a,uint32(y)+4)=26253776
*_i32(a,uint32(y))=26253720
*_i32(a,uint32(i)+764)=s
*_i32(a,uint32(e)+84)=27
*_i32(a,uint32(e)+80)=25983188
fy=2
*_u16(a,uint32(e)+20)=uint16(fy)
*_i32(a,uint32(e)+16)=26254004
h0= *_i64(a,uint32(e)+80)
*_i64(a,uint32(e)+8)=h0
Fn35561(m,e+16,e+8)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
bb=Fn35481(m,e+80,e+16,ba)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
fB=Fn35521(m,e+16)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD= *_i32(a,uint32(ba))
if fD<=0{goto bo
}
bp: *_i32(a,uint32(e)+236)=33
*_i32(a,uint32(e)+232)=25983244
fH=2
*_u16(a,uint32(e)+20)=uint16(fH)
*_i32(a,uint32(e)+16)=26254004
h1= *_i64(a,uint32(e)+232)
*_i64(a,uint32(e))=h1
Fn35561(m,e+16,e)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
Fn35483(m,y,e+16,ba)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
fK=Fn35521(m,e+16)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
fM=Fn35407(m,y,32)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
Fn35410(m,t,bb)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
Fn35447(m,t,3633)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
Fn35446(m,t,3648,3652)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
fR=Fn35404(m,w,3585,3630)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
fT=Fn35404(m,w,3648,3652)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
fV=Fn35407(m,x,3631)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fX=Fn35407(m,x,3654)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
fZ=Fn35449(m,y)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
f1=Fn35449(m,t)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
f3=Fn35449(m,w)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
f5=Fn35449(m,x)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7=Fn35414(m,bb)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
m.G0=e+240
ac=i
goto c
bo:fE= *_i32(a,uint32(i))
fF= *_i32(a,uint32(fE)+20)
m.T0[fF].(func(*base.Module,int32,int32))(m,i,bb)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
goto bp
bm:gl= *_i32(a,uint32(l))
gm= *_i32(a,uint32(gl)+20)
m.T0[gm].(func(*base.Module,int32,int32))(m,l,bd)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
goto bn
bk:g7= *_i32(a,uint32(n))
g8= *_i32(a,uint32(g7)+20)
m.T0[g8].(func(*base.Module,int32,int32))(m,n,B)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
goto bl
bj:hs= *_i32(a,uint32(o))
ht= *_i32(a,uint32(hs)+20)
m.T0[ht].(func(*base.Module,int32,int32))(m,o,bg)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
goto E
goto E
}
func Fn36938(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bz,kh,b,ag,bA,cV,ki,cW,kj,kk,cX,kl,bB,km,kn,cY int32
var as,bC,bD,cZ,ko,c0,kp,kq,kr,bE,ks,kt,c1,at,bF,bG int32
var c2,ku,kv,kw,kx,bH,ky,kz,c3,bI,bJ,y,c4,z,c5,P int32
var O,kA,kB,kC,kD,kE,kF,c6,kG,c7,bK,kH,r,bL,kI,kJ int32
var c8,kK,bM,bN,A,c9,da,db,c,j,kL,dc,kM,dd,kN,de int32
var df,kO,dg,kP,bO,kQ,dh,kR,kS,di,kT,kU,s,bP,kV,kW int32
var dj,kX,bQ,bR,B,dk,dl,dm,d,k,kY,dn,kZ,do,k0,dp int32
var dq,k1,dr,k2,bS,k3,ds,k4,k5,dt,k6,k7,t,bT,k8,k9 int32
var du,la,bU,bV,C,dv,dw,dx,e,l,lb,dy,lc,dz,ld,dA int32
var dB,le,dC,lf,bW,lg,dD,lh,li,dE,lj,lk,u,bX,ll,lm int32
var dF,ln,bY,bZ,D,dG,dH,dI,f,n,lo,dJ,lp,dK,lq,dL int32
var dM,lr,dN,ls,b0,lt,dO,lu,lv,dP,lw,lx,v,b1,ly,lz int32
var dQ,lA,b2,b3,E,dR,dS,dT,g,o,lB,dU,lC,dV,lD,dW int32
var dX,lE,dY,lF,b4,lG,dZ,lH,lI,d0,lJ,lK,w,b5,lL,lM int32
var d1,lN,b6,b7,F,d2,d3,d4,h,p,lO,d5,lP,d6,lQ,d7 int32
var d8,lR,d9,lS,b8,lT,ea,lU,lV,eb,lW,lX,x,b9,lY,lZ int32
var ec,l4,ca,cb,G,ed,ee,ef,i,q,l5,eg,l6,eh,l7,ei int32
var ej,l8,ek,l9,cc,ma,el,mb,mc,em,Q,en,au,cd,eo,md int32
var R,ep,eq,me,mf,er,es,et,mg,mh,mi,ce,eu,ev,S,ew int32
var av,cf,ex,mj,T,ey,ez,mk,ml,eA,eB,eC,mm,mn,mo,cg int32
var eD,eE,U,eF,aw,ch,eG,mp,V,eH,eI,mq,mr,eJ,eK,eL int32
var ms,mt,mu,ci,eM,eN,cj,ck,eO,eP,eQ,eR,mv,eS,eT,mw int32
var eU,cl,eV,eW,eX,eY,eZ,e0,e1,mx,e2,e3,my,e4,cm,e5 int32
var e6,e7,e8,e9,fa,mz,fb,fc,mA,fd,ax,mB,W,ay,az,fe int32
var ff,aA,mC,mD,mE,fg,fh,mF,mG,mH,fi,fj,mI,mJ,mK,fk int32
var fl,mL,mM,mN,fm,aB,aC,fn,fo,aD,mO,mP,mQ,fp,fq,mR int32
var mS,mT,fr,fs,mU,mV,mW,ft,fu,mX,mY,mZ,fv,cn,co,fw int32
var fx,fy,fz,m0,fA,fB,m1,fC,aE,m2,X,aF,aG,fD,fE,aH int32
var m3,m4,m5,fF,fG,m6,m7,m8,fH,fI,m9,na,nb,fJ,fK,nc int32
var nd,ne,fL,aI,aJ,fM,fN,aK,nf,ng,nh,fO,fP,ni,nj,nk int32
var fQ,fR,nl,nm,nn,fS,fT,no,np,nq,fU,cp,cq,fV,fW,fX int32
var fY,nr,fZ,f0,ns,f1,aL,nt,Y,aM,aN,f2,f3,aO,nu,nv int32
var nw,f4,f5,nx,ny,nz,f6,f7,nA,nB,nC,f8,f9,nD,nE,nF int32
var ga,aP,aQ,gb,gc,aR,nG,nH,nI,gd,ge,nJ,nK,nL,gf,gg int32
var nM,nN,nO,gh,gi,nP,nQ,nR,gj,cr,cs,gk,gl,gm,gn,nS int32
var gp,gq,nT,gr,aS,nU,Z,aT,aU,gs,gt,aV,nV,nW,nX,gu int32
var gv,nY,nZ,n0,gw,gx,n1,n2,n3,gy,gz,n4,n5,n6,gA,aW int32
var aX,gB,gC,aY,n7,n8,n9,gD,gE,oa,ob,oc,gF,gG,od,oe int32
var of,gH,gI,og,oh,oi,gJ,ct,cu,gK,gL,gM,gN,oj,gO,gP int32
var ok,gQ,aZ,gR,ah,gS,gT,a0,cv,gU,ol,gV,ai,gW,cw,om int32
var gX,gY,on,oo,gZ,g0,op,cx,g1,g2,cy,cz,g3,g4,a1,g5 int32
var g6,oq,g7,g8,or,g9,ha,aj,hb,hc,a2,cA,hd,os,he,ak int32
var hf,cB,ot,hg,hh,ou,ov,hi,hj,ow,cC,hk,hl,cD,cE,hm int32
var hn,a3,ho,hp,ox,hq,hr,oy,hs,a4,a5,ht,hu,a6,oz,oA int32
var oB,hv,hw,oC,oD,oE,hx,hy,oF,oG,oH,hz,hA,oI,oJ,oK int32
var hB,a7,a8,hC,hD,a9,oL,oM,oN,hE,hF,oO,oP,oQ,hG,hH int32
var oR,oS,oT,hI,hJ,oU,oV,oW,hK,ba,bb,hL,hM,bc,oX,oY int32
var oZ,hN,hO,o0,o1,o2,hP,hQ,o3,o4,o5,hR,hS,o6,o7,o8 int32
var hT,bd,be,hU,hV,bf,o9,pa,pb,hW,hX,pc,pd,pe,hY,hZ int32
var pf,pg,ph,h0,h1,pi,pj,pk,h2,bg,bh,h3,h4,bi,pl,pm int32
var pn,h5,h6,po,pp,pq,h7,h8,pr,ps,pt,h9,ia,pu,pv,pw int32
var ib,cF,cG,ic,id,ie,ig,px,ih,ii,py,ij,cH,ik,il,im int32
var in,io,ip,iq,pz,ir,is,pA,it,cI,iu,iv,iw,ix,iy,iz int32
var pB,iA,iB,pC,iC,cJ,cK,iD,iE,iF,iG,pD,iH,iI,pE,iJ int32
var cL,al,iK,iL,iM,iN,iO,iP,iQ,iR,iS,iT,iU,iV,iW,iX int32
var iY,iZ,cM,bj,i0,i1,i2,i3,i4,i5,i6,i7,i8,i9,ja,jb int32
var jc,jd,je,jf,jg,cN,bk,jh,ji,jj,jk,jl,jm,jn,jo,jp int32
var jq,jr,js,jt,ju,jv,jw,jx,cO,am,jy,jz,jA,jB,jC,jD int32
var jE,jF,jG,jH,jI,jJ,jK,jL,jM,jN,jO,cP,cQ,cR,aa,an int32
var bl,jP,jQ,jR,cS,jS,pF,jT,pG,pH,jU,jV,cT,ab,H,bm int32
var bn,pI,pJ,jW,jX,pK,pL,jY,pM,ao,ac,pN,bo,pO,pP,pQ int32
var jZ,pR,ap,ad,pS,bp,pT,pU,pV,j0,pW,aq,ae,pX,bq,pY int32
var pZ,p0,j1,p1,ar,af,p2,br,p3,p4,p5,j2 int32
var p6,p7,p8,p9,qa,qb,qc,qd,qe,qf,qg,qh,qi,qj,qk,ql int64
var qm,qn,qo,qp,qq,qr,qs,qt,qu,qv,qw,qx,qy,qz,qA,qB int64
var j3,bs,bt,bu,bv,bw,cU,j4,j5,j6,qC,j7,j8,j9,I,J int64
var K,L,N,bx,ka,by,kb,kc,kd,ke,kf,kg int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=kI,kJ,kK,kV,kW,kX,k8,k9,la,ll,lm,ln,ly,lz,lA,lL
_,_,_,_,_=lM,lN,lY,lZ,l4
bz=0
kh=m.G0
b=kh-12320
m.G0=b
p6= *_i64(a,uint32(l2+1176))
*_i64(a,uint32(b)+24)=p6
p7= *_i64(a,uint32(l2+1168))
*_i64(a,uint32(b)+16)=p7
p8= *_i64(a,uint32(l2+1160))
*_i64(a,uint32(b)+8)=p8
p9= *_i64(a,uint32(l2+1152))
*_i64(a,uint32(b))=p9
ag=l2
bA=bz
for{cV=b+9248+bA
ki=int32(*_u8(a,uint32(ag)))
cW=ag+1
kj=int32(*_u8(a,uint32(cW)))
kk=ki|kj<<8&3840
*_u16(a,uint32(cV))=uint16(kk)
cX=2
kl=int32(*_u8(a,uint32(ag+cX)))
bB=4
km=int32(*_u8(a,uint32(cW)))
kn=kl<<(uint(bB)%32)|int32(uint32(km)>>(uint(bB)%32))
*_u16(a,uint32(cV+cX))=uint16(kn)
cY=bA+bB
if cY!=512{ag=ag+3
bA=cY
continue
}
break
break
}
as=b+9762
bC=0
for{bD=l2+bC
cZ=bD+385
ko=int32(*_u8(a,uint32(cZ)))
c0=384
kp=int32(*_u8(a,uint32(bD+c0)))
kq=ko<<8&3840|kp
*_u16(a,uint32(as-2))=uint16(kq)
kr=int32(*_u8(a,uint32(bD+386)))
bE=4
ks=int32(*_u8(a,uint32(cZ)))
kt=kr<<(uint(bE)%32)|int32(uint32(ks)>>(uint(bE)%32))
*_u16(a,uint32(as))=uint16(kt)
c1=bC+3
if c1!=c0{as=as+bE
bC=c1
continue
}
break
break
}
at=b+10274
bF=0
for{bG=l2+bF
c2=bG+769
ku=int32(*_u8(a,uint32(c2)))
kv=int32(*_u8(a,uint32(bG+768)))
kw=ku<<8&3840|kv
*_u16(a,uint32(at-2))=uint16(kw)
kx=int32(*_u8(a,uint32(bG+770)))
bH=4
ky=int32(*_u8(a,uint32(c2)))
kz=kx<<(uint(bH)%32)|int32(uint32(ky)>>(uint(bH)%32))
*_u16(a,uint32(at))=uint16(kz)
c3=bF+3
if c3!=384{at=at+bH
bF=c3
continue
}
break
break
}
bI=l1
bJ=bz
for{y=b+544+bJ
c4=0
z=int32(*_i8(a,uint32(bI)))
if z<c4{c5=1665
}else{c5=c4
}
*_u16(a,uint32(y+14))=uint16(c5)
P=31
O=1665
kA=z<<25>>(uint(P)%32)&O
*_u16(a,uint32(y+12))=uint16(kA)
kB=z<<26>>(uint(P)%32)&O
*_u16(a,uint32(y+10))=uint16(kB)
kC=z<<27>>(uint(P)%32)&O
*_u16(a,uint32(y+8))=uint16(kC)
kD=z<<28>>(uint(P)%32)&O
*_u16(a,uint32(y+6))=uint16(kD)
kE=z<<29>>(uint(P)%32)&O
*_u16(a,uint32(y+4))=uint16(kE)
kF=z<<30>>(uint(P)%32)&O
*_u16(a,uint32(y+2))=uint16(kF)
c6=1
kG=(0-z&c6)&O
*_u16(a,uint32(y))=uint16(kG)
c7=bJ+16
if c7!=512{bI=bI+c6
bJ=c7
continue
}
break
break
}
Fn36932(m,b+3104,b,1)
a=m.M
bK=0
kH=m.G0
r=kH-432
m.G0=r
*_u8(a,uint32(r)+32)=uint8(bK)
qa= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(r)+24)=qa
qb= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(r)+16)=qb
qc= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(r)+8)=qc
qd= *_i64(a,uint32(l3))
*_i64(a,uint32(r))=qd
bL=r+48
kI=Fn37020(m,bL)
a=m.M
kJ=Fn37023(m,bL,r,33)
a=m.M
c8=r+304
kK=Fn37024(m,bL,c8,128)
a=m.M
bM=c8
bN=bK
for{A=b+10784+bN
c9=14
da= *_i32(a,uint32(bM))
db=1431655765
c=int32(uint32(da)>>1)&db+da&db
j=3
kL=int32(uint32(c)>>28)&j-int32(uint32(c)>>30)
*_u16(a,uint32(A+c9))=uint16(kL)
dc=12
kM=int32(uint32(c)>>24)&j-int32(uint32(c)>>26)&j
*_u16(a,uint32(A+dc))=uint16(kM)
dd=10
kN=int32(uint32(c)>>20)&j-int32(uint32(c)>>22)&j
*_u16(a,uint32(A+dd))=uint16(kN)
de=8
df=16
kO=int32(uint32(c)>>(uint(df)%32))&j-int32(uint32(c)>>18)&j
*_u16(a,uint32(A+de))=uint16(kO)
dg=6
kP=int32(uint32(c)>>(uint(dc)%32))&j-int32(uint32(c)>>(uint(c9)%32))&j
*_u16(a,uint32(A+dg))=uint16(kP)
bO=4
kQ=int32(uint32(c)>>(uint(de)%32))&j-int32(uint32(c)>>(uint(dd)%32))&j
*_u16(a,uint32(A+bO))=uint16(kQ)
dh=2
kR=int32(uint32(c)>>(uint(bO)%32))&j-int32(uint32(c)>>(uint(dg)%32))&j
*_u16(a,uint32(A+dh))=uint16(kR)
kS=c&j-int32(uint32(c)>>(uint(dh)%32))&j
*_u16(a,uint32(A))=uint16(kS)
di=bN+df
if di!=512{bM=bM+bO
bN=di
continue
}
break
break
}
Fn37037(m,r+48,256)
a=m.M
Fn37037(m,r+304,128)
a=m.M
m.G0=r+432
kT=1
kU=m.G0
s=kU-432
m.G0=s
*_u8(a,uint32(s)+32)=uint8(kT)
qe= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(s)+24)=qe
qf= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(s)+16)=qf
qg= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(s)+8)=qg
qh= *_i64(a,uint32(l3))
*_i64(a,uint32(s))=qh
bP=s+48
kV=Fn37020(m,bP)
a=m.M
kW=Fn37023(m,bP,s,33)
a=m.M
dj=s+304
kX=Fn37024(m,bP,dj,128)
a=m.M
bQ=dj
bR=0
for{B=b+11296+bR
dk=14
dl= *_i32(a,uint32(bQ))
dm=1431655765
d=int32(uint32(dl)>>1)&dm+dl&dm
k=3
kY=int32(uint32(d)>>28)&k-int32(uint32(d)>>30)
*_u16(a,uint32(B+dk))=uint16(kY)
dn=12
kZ=int32(uint32(d)>>24)&k-int32(uint32(d)>>26)&k
*_u16(a,uint32(B+dn))=uint16(kZ)
do=10
k0=int32(uint32(d)>>20)&k-int32(uint32(d)>>22)&k
*_u16(a,uint32(B+do))=uint16(k0)
dp=8
dq=16
k1=int32(uint32(d)>>(uint(dq)%32))&k-int32(uint32(d)>>18)&k
*_u16(a,uint32(B+dp))=uint16(k1)
dr=6
k2=int32(uint32(d)>>(uint(dn)%32))&k-int32(uint32(d)>>(uint(dk)%32))&k
*_u16(a,uint32(B+dr))=uint16(k2)
bS=4
k3=int32(uint32(d)>>(uint(dp)%32))&k-int32(uint32(d)>>(uint(do)%32))&k
*_u16(a,uint32(B+bS))=uint16(k3)
ds=2
k4=int32(uint32(d)>>(uint(bS)%32))&k-int32(uint32(d)>>(uint(dr)%32))&k
*_u16(a,uint32(B+ds))=uint16(k4)
k5=d&k-int32(uint32(d)>>(uint(ds)%32))&k
*_u16(a,uint32(B))=uint16(k5)
dt=bR+dq
if dt!=512{bQ=bQ+bS
bR=dt
continue
}
break
break
}
Fn37037(m,s+48,256)
a=m.M
Fn37037(m,s+304,128)
a=m.M
m.G0=s+432
k6=2
k7=m.G0
t=k7-432
m.G0=t
*_u8(a,uint32(t)+32)=uint8(k6)
qi= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(t)+24)=qi
qj= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(t)+16)=qj
qk= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(t)+8)=qk
ql= *_i64(a,uint32(l3))
*_i64(a,uint32(t))=ql
bT=t+48
k8=Fn37020(m,bT)
a=m.M
k9=Fn37023(m,bT,t,33)
a=m.M
du=t+304
la=Fn37024(m,bT,du,128)
a=m.M
bU=du
bV=0
for{C=b+11808+bV
dv=14
dw= *_i32(a,uint32(bU))
dx=1431655765
e=int32(uint32(dw)>>1)&dx+dw&dx
l=3
lb=int32(uint32(e)>>28)&l-int32(uint32(e)>>30)
*_u16(a,uint32(C+dv))=uint16(lb)
dy=12
lc=int32(uint32(e)>>24)&l-int32(uint32(e)>>26)&l
*_u16(a,uint32(C+dy))=uint16(lc)
dz=10
ld=int32(uint32(e)>>20)&l-int32(uint32(e)>>22)&l
*_u16(a,uint32(C+dz))=uint16(ld)
dA=8
dB=16
le=int32(uint32(e)>>(uint(dB)%32))&l-int32(uint32(e)>>18)&l
*_u16(a,uint32(C+dA))=uint16(le)
dC=6
lf=int32(uint32(e)>>(uint(dy)%32))&l-int32(uint32(e)>>(uint(dv)%32))&l
*_u16(a,uint32(C+dC))=uint16(lf)
bW=4
lg=int32(uint32(e)>>(uint(dA)%32))&l-int32(uint32(e)>>(uint(dz)%32))&l
*_u16(a,uint32(C+bW))=uint16(lg)
dD=2
lh=int32(uint32(e)>>(uint(bW)%32))&l-int32(uint32(e)>>(uint(dC)%32))&l
*_u16(a,uint32(C+dD))=uint16(lh)
li=e&l-int32(uint32(e)>>(uint(dD)%32))&l
*_u16(a,uint32(C))=uint16(li)
dE=bV+dB
if dE!=512{bU=bU+bW
bV=dE
continue
}
break
break
}
Fn37037(m,t+48,256)
a=m.M
Fn37037(m,t+304,128)
a=m.M
m.G0=t+432
lj=3
lk=m.G0
u=lk-432
m.G0=u
*_u8(a,uint32(u)+32)=uint8(lj)
qm= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(u)+24)=qm
qn= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(u)+16)=qn
qo= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(u)+8)=qo
qp= *_i64(a,uint32(l3))
*_i64(a,uint32(u))=qp
bX=u+48
ll=Fn37020(m,bX)
a=m.M
lm=Fn37023(m,bX,u,33)
a=m.M
dF=u+304
ln=Fn37024(m,bX,dF,128)
a=m.M
bY=dF
bZ=0
for{D=b+7712+bZ
dG=14
dH= *_i32(a,uint32(bY))
dI=1431655765
f=int32(uint32(dH)>>1)&dI+dH&dI
n=3
lo=int32(uint32(f)>>28)&n-int32(uint32(f)>>30)
*_u16(a,uint32(D+dG))=uint16(lo)
dJ=12
lp=int32(uint32(f)>>24)&n-int32(uint32(f)>>26)&n
*_u16(a,uint32(D+dJ))=uint16(lp)
dK=10
lq=int32(uint32(f)>>20)&n-int32(uint32(f)>>22)&n
*_u16(a,uint32(D+dK))=uint16(lq)
dL=8
dM=16
lr=int32(uint32(f)>>(uint(dM)%32))&n-int32(uint32(f)>>18)&n
*_u16(a,uint32(D+dL))=uint16(lr)
dN=6
ls=int32(uint32(f)>>(uint(dJ)%32))&n-int32(uint32(f)>>(uint(dG)%32))&n
*_u16(a,uint32(D+dN))=uint16(ls)
b0=4
lt=int32(uint32(f)>>(uint(dL)%32))&n-int32(uint32(f)>>(uint(dK)%32))&n
*_u16(a,uint32(D+b0))=uint16(lt)
dO=2
lu=int32(uint32(f)>>(uint(b0)%32))&n-int32(uint32(f)>>(uint(dN)%32))&n
*_u16(a,uint32(D+dO))=uint16(lu)
lv=f&n-int32(uint32(f)>>(uint(dO)%32))&n
*_u16(a,uint32(D))=uint16(lv)
dP=bZ+dM
if dP!=512{bY=bY+b0
bZ=dP
continue
}
break
break
}
Fn37037(m,u+48,256)
a=m.M
Fn37037(m,u+304,128)
a=m.M
m.G0=u+432
lw=4
lx=m.G0
v=lx-432
m.G0=v
*_u8(a,uint32(v)+32)=uint8(lw)
qq= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(v)+24)=qq
qr= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(v)+16)=qr
qs= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(v)+8)=qs
qt= *_i64(a,uint32(l3))
*_i64(a,uint32(v))=qt
b1=v+48
ly=Fn37020(m,b1)
a=m.M
lz=Fn37023(m,b1,v,33)
a=m.M
dQ=v+304
lA=Fn37024(m,b1,dQ,128)
a=m.M
b2=dQ
b3=0
for{E=b+8224+b3
dR=14
dS= *_i32(a,uint32(b2))
dT=1431655765
g=int32(uint32(dS)>>1)&dT+dS&dT
o=3
lB=int32(uint32(g)>>28)&o-int32(uint32(g)>>30)
*_u16(a,uint32(E+dR))=uint16(lB)
dU=12
lC=int32(uint32(g)>>24)&o-int32(uint32(g)>>26)&o
*_u16(a,uint32(E+dU))=uint16(lC)
dV=10
lD=int32(uint32(g)>>20)&o-int32(uint32(g)>>22)&o
*_u16(a,uint32(E+dV))=uint16(lD)
dW=8
dX=16
lE=int32(uint32(g)>>(uint(dX)%32))&o-int32(uint32(g)>>18)&o
*_u16(a,uint32(E+dW))=uint16(lE)
dY=6
lF=int32(uint32(g)>>(uint(dU)%32))&o-int32(uint32(g)>>(uint(dR)%32))&o
*_u16(a,uint32(E+dY))=uint16(lF)
b4=4
lG=int32(uint32(g)>>(uint(dW)%32))&o-int32(uint32(g)>>(uint(dV)%32))&o
*_u16(a,uint32(E+b4))=uint16(lG)
dZ=2
lH=int32(uint32(g)>>(uint(b4)%32))&o-int32(uint32(g)>>(uint(dY)%32))&o
*_u16(a,uint32(E+dZ))=uint16(lH)
lI=g&o-int32(uint32(g)>>(uint(dZ)%32))&o
*_u16(a,uint32(E))=uint16(lI)
d0=b3+dX
if d0!=512{b2=b2+b4
b3=d0
continue
}
break
break
}
Fn37037(m,v+48,256)
a=m.M
Fn37037(m,v+304,128)
a=m.M
m.G0=v+432
lJ=5
lK=m.G0
w=lK-432
m.G0=w
*_u8(a,uint32(w)+32)=uint8(lJ)
qu= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(w)+24)=qu
qv= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(w)+16)=qv
qw= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(w)+8)=qw
qx= *_i64(a,uint32(l3))
*_i64(a,uint32(w))=qx
b5=w+48
lL=Fn37020(m,b5)
a=m.M
lM=Fn37023(m,b5,w,33)
a=m.M
d1=w+304
lN=Fn37024(m,b5,d1,128)
a=m.M
b6=d1
b7=0
for{F=b+8736+b7
d2=14
d3= *_i32(a,uint32(b6))
d4=1431655765
h=int32(uint32(d3)>>1)&d4+d3&d4
p=3
lO=int32(uint32(h)>>28)&p-int32(uint32(h)>>30)
*_u16(a,uint32(F+d2))=uint16(lO)
d5=12
lP=int32(uint32(h)>>24)&p-int32(uint32(h)>>26)&p
*_u16(a,uint32(F+d5))=uint16(lP)
d6=10
lQ=int32(uint32(h)>>20)&p-int32(uint32(h)>>22)&p
*_u16(a,uint32(F+d6))=uint16(lQ)
d7=8
d8=16
lR=int32(uint32(h)>>(uint(d8)%32))&p-int32(uint32(h)>>18)&p
*_u16(a,uint32(F+d7))=uint16(lR)
d9=6
lS=int32(uint32(h)>>(uint(d5)%32))&p-int32(uint32(h)>>(uint(d2)%32))&p
*_u16(a,uint32(F+d9))=uint16(lS)
b8=4
lT=int32(uint32(h)>>(uint(d7)%32))&p-int32(uint32(h)>>(uint(d6)%32))&p
*_u16(a,uint32(F+b8))=uint16(lT)
ea=2
lU=int32(uint32(h)>>(uint(b8)%32))&p-int32(uint32(h)>>(uint(d9)%32))&p
*_u16(a,uint32(F+ea))=uint16(lU)
lV=h&p-int32(uint32(h)>>(uint(ea)%32))&p
*_u16(a,uint32(F))=uint16(lV)
eb=b7+d8
if eb!=512{b6=b6+b8
b7=eb
continue
}
break
break
}
Fn37037(m,w+48,256)
a=m.M
Fn37037(m,w+304,128)
a=m.M
m.G0=w+432
lW=6
lX=m.G0
x=lX-432
m.G0=x
*_u8(a,uint32(x)+32)=uint8(lW)
qy= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(x)+24)=qy
qz= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(x)+16)=qz
qA= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(x)+8)=qA
qB= *_i64(a,uint32(l3))
*_i64(a,uint32(x))=qB
b9=x+48
lY=Fn37020(m,b9)
a=m.M
lZ=Fn37023(m,b9,x,33)
a=m.M
ec=x+304
l4=Fn37024(m,b9,ec,128)
a=m.M
ca=ec
cb=0
for{G=b+32+cb
ed=14
ee= *_i32(a,uint32(ca))
ef=1431655765
i=int32(uint32(ee)>>1)&ef+ee&ef
q=3
l5=int32(uint32(i)>>28)&q-int32(uint32(i)>>30)
*_u16(a,uint32(G+ed))=uint16(l5)
eg=12
l6=int32(uint32(i)>>24)&q-int32(uint32(i)>>26)&q
*_u16(a,uint32(G+eg))=uint16(l6)
eh=10
l7=int32(uint32(i)>>20)&q-int32(uint32(i)>>22)&q
*_u16(a,uint32(G+eh))=uint16(l7)
ei=8
ej=16
l8=int32(uint32(i)>>(uint(ej)%32))&q-int32(uint32(i)>>18)&q
*_u16(a,uint32(G+ei))=uint16(l8)
ek=6
l9=int32(uint32(i)>>(uint(eg)%32))&q-int32(uint32(i)>>(uint(ed)%32))&q
*_u16(a,uint32(G+ek))=uint16(l9)
cc=4
ma=int32(uint32(i)>>(uint(ei)%32))&q-int32(uint32(i)>>(uint(eh)%32))&q
*_u16(a,uint32(G+cc))=uint16(ma)
el=2
mb=int32(uint32(i)>>(uint(cc)%32))&q-int32(uint32(i)>>(uint(ek)%32))&q
*_u16(a,uint32(G+el))=uint16(mb)
mc=i&q-int32(uint32(i)>>(uint(el)%32))&q
*_u16(a,uint32(G))=uint16(mc)
em=cb+ej
if em!=512{ca=ca+cc
cb=em
continue
}
break
break
}
Fn37037(m,x+48,256)
a=m.M
Fn37037(m,x+304,128)
a=m.M
m.G0=x+432
Q=128
en=1
for{au=0
cd=en
for{eo=1
md=int32(*_i16(a,uint32(cd<<(uint(eo)%32))+uint32(_consts[105])))
R=b+10784+au<<(uint(eo)%32)
ep=au
for{eq=R+Q<<1
me=int32(*_u16(a,uint32(R)))
mf=int32(*_i16(a,uint32(eq)))
er=mf*md
es=16
et=int32(uint32(er*-218038272>>(uint(es)%32)*-3329+er)>>(uint(es)%32))
mg=me-et
*_u16(a,uint32(eq))=uint16(mg)
mh=int32(*_u16(a,uint32(R)))
mi=mh+et
*_u16(a,uint32(R))=uint16(mi)
ce=ep+1
if uint32(ce)<uint32(Q+au){R=R+2
ep=ce
continue
}
break
break
}
eu=cd+1
ev=Q+ce
if uint32(ev)<256{au=ev
cd=eu
continue
}
break
break
}
if 3<uint32(Q){Q=int32(uint32(Q)>>1)
en=eu
continue
}
break
break
}
S=128
ew=1
for{av=0
cf=ew
for{ex=1
mj=int32(*_i16(a,uint32(cf<<(uint(ex)%32))+uint32(_consts[105])))
T=b+11296+av<<(uint(ex)%32)
ey=av
for{ez=T+S<<1
mk=int32(*_u16(a,uint32(T)))
ml=int32(*_i16(a,uint32(ez)))
eA=ml*mj
eB=16
eC=int32(uint32(eA*-218038272>>(uint(eB)%32)*-3329+eA)>>(uint(eB)%32))
mm=mk-eC
*_u16(a,uint32(ez))=uint16(mm)
mn=int32(*_u16(a,uint32(T)))
mo=mn+eC
*_u16(a,uint32(T))=uint16(mo)
cg=ey+1
if uint32(cg)<uint32(S+av){T=T+2
ey=cg
continue
}
break
break
}
eD=cf+1
eE=S+cg
if uint32(eE)<256{av=eE
cf=eD
continue
}
break
break
}
if 3<uint32(S){S=int32(uint32(S)>>1)
ew=eD
continue
}
break
break
}
U=128
eF=1
for{aw=0
ch=eF
for{eG=1
mp=int32(*_i16(a,uint32(ch<<(uint(eG)%32))+uint32(_consts[105])))
V=b+11808+aw<<(uint(eG)%32)
eH=aw
for{eI=V+U<<1
mq=int32(*_u16(a,uint32(V)))
mr=int32(*_i16(a,uint32(eI)))
eJ=mr*mp
eK=16
eL=int32(uint32(eJ*-218038272>>(uint(eK)%32)*-3329+eJ)>>(uint(eK)%32))
ms=mq-eL
*_u16(a,uint32(eI))=uint16(ms)
mt=int32(*_u16(a,uint32(V)))
mu=mt+eL
*_u16(a,uint32(V))=uint16(mu)
ci=eH+1
if uint32(ci)<uint32(U+aw){V=V+2
eH=ci
continue
}
break
break
}
eM=ch+1
eN=U+ci
if uint32(eN)<256{aw=eN
ch=eM
continue
}
break
break
}
if 3<uint32(U){U=int32(uint32(U)>>1)
eF=eM
continue
}
break
break
}
cj=bK
for{ck=b+10784+cj
eO=int32(*_i16(a,uint32(ck)))
eP=20159
eQ=26
eR= -3329
mv=eO*eP>>(uint(eQ)%32)*eR+eO
*_u16(a,uint32(ck))=uint16(mv)
eS=ck+2
eT=int32(*_i16(a,uint32(eS)))
mw=eT*eP>>(uint(eQ)%32)*eR+eT
*_u16(a,uint32(eS))=uint16(mw)
eU=cj+4
if eU!=512{cj=eU
continue
}
break
break
}
cl=0
for{eV=b+10784+cl
eW=512
eX=eV+eW
eY=int32(*_i16(a,uint32(eX)))
eZ=20159
e0=26
e1= -3329
mx=eY*eZ>>(uint(e0)%32)*e1+eY
*_u16(a,uint32(eX))=uint16(mx)
e2=eV+514
e3=int32(*_i16(a,uint32(e2)))
my=e3*eZ>>(uint(e0)%32)*e1+e3
*_u16(a,uint32(e2))=uint16(my)
e4=cl+4
if e4!=eW{cl=e4
continue
}
break
break
}
cm=0
for{e5=b+10784+cm
e6=e5+1024
e7=int32(*_i16(a,uint32(e6)))
e8=20159
e9=26
fa= -3329
mz=e7*e8>>(uint(e9)%32)*fa+e7
*_u16(a,uint32(e6))=uint16(mz)
fb=e5+1026
fc=int32(*_i16(a,uint32(fb)))
mA=fc*e8>>(uint(e9)%32)*fa+fc
*_u16(a,uint32(fb))=uint16(mA)
fd=cm+4
if fd!=512{cm=fd
continue
}
break
break
}
ax=b+1568
mB=m.G0
W=mB-512
m.G0=W
Fn36940(m,ax,b+3104,b+10784)
a=m.M
Fn36940(m,W,b+3616,b+11296)
a=m.M
ay= -512
for{az=ax+ay
fe=512
ff=az+fe
aA=ay+W
mC=int32(*_u16(a,uint32(aA+fe)))
mD=int32(*_u16(a,uint32(ff)))
mE=mC+mD
*_u16(a,uint32(ff))=uint16(mE)
fg=514
fh=az+fg
mF=int32(*_u16(a,uint32(aA+fg)))
mG=int32(*_u16(a,uint32(fh)))
mH=mF+mG
*_u16(a,uint32(fh))=uint16(mH)
fi=516
fj=az+fi
mI=int32(*_u16(a,uint32(aA+fi)))
mJ=int32(*_u16(a,uint32(fj)))
mK=mI+mJ
*_u16(a,uint32(fj))=uint16(mK)
fk=518
fl=az+fk
mL=int32(*_u16(a,uint32(aA+fk)))
mM=int32(*_u16(a,uint32(fl)))
mN=mL+mM
*_u16(a,uint32(fl))=uint16(mN)
fm=ay+8
if fm!=0{ay=fm
continue
}
break
break
}
Fn36940(m,W,b+4128,b+11808)
a=m.M
aB= -512
for{aC=ax+aB
fn=512
fo=aC+fn
aD=aB+W
mO=int32(*_u16(a,uint32(aD+fn)))
mP=int32(*_u16(a,uint32(fo)))
mQ=mO+mP
*_u16(a,uint32(fo))=uint16(mQ)
fp=514
fq=aC+fp
mR=int32(*_u16(a,uint32(aD+fp)))
mS=int32(*_u16(a,uint32(fq)))
mT=mR+mS
*_u16(a,uint32(fq))=uint16(mT)
fr=516
fs=aC+fr
mU=int32(*_u16(a,uint32(aD+fr)))
mV=int32(*_u16(a,uint32(fs)))
mW=mU+mV
*_u16(a,uint32(fs))=uint16(mW)
ft=518
fu=aC+ft
mX=int32(*_u16(a,uint32(aD+ft)))
mY=int32(*_u16(a,uint32(fu)))
mZ=mX+mY
*_u16(a,uint32(fu))=uint16(mZ)
fv=aB+8
if fv!=0{aB=fv
continue
}
break
break
}
cn=0
for{co=ax+cn
fw=int32(*_i16(a,uint32(co)))
fx=20159
fy=26
fz= -3329
m0=fw*fx>>(uint(fy)%32)*fz+fw
*_u16(a,uint32(co))=uint16(m0)
fA=co+2
fB=int32(*_i16(a,uint32(fA)))
m1=fB*fx>>(uint(fy)%32)*fz+fB
*_u16(a,uint32(fA))=uint16(m1)
fC=cn+4
if fC!=512{cn=fC
continue
}
break
break
}
m.G0=W+512
aE=b+2080
m2=m.G0
X=m2-512
m.G0=X
Fn36940(m,aE,b+4640,b+10784)
a=m.M
Fn36940(m,X,b+5152,b+11296)
a=m.M
aF= -512
for{aG=aE+aF
fD=512
fE=aG+fD
aH=aF+X
m3=int32(*_u16(a,uint32(aH+fD)))
m4=int32(*_u16(a,uint32(fE)))
m5=m3+m4
*_u16(a,uint32(fE))=uint16(m5)
fF=514
fG=aG+fF
m6=int32(*_u16(a,uint32(aH+fF)))
m7=int32(*_u16(a,uint32(fG)))
m8=m6+m7
*_u16(a,uint32(fG))=uint16(m8)
fH=516
fI=aG+fH
m9=int32(*_u16(a,uint32(aH+fH)))
na=int32(*_u16(a,uint32(fI)))
nb=m9+na
*_u16(a,uint32(fI))=uint16(nb)
fJ=518
fK=aG+fJ
nc=int32(*_u16(a,uint32(aH+fJ)))
nd=int32(*_u16(a,uint32(fK)))
ne=nc+nd
*_u16(a,uint32(fK))=uint16(ne)
fL=aF+8
if fL!=0{aF=fL
continue
}
break
break
}
Fn36940(m,X,b+5664,b+11808)
a=m.M
aI= -512
for{aJ=aE+aI
fM=512
fN=aJ+fM
aK=aI+X
nf=int32(*_u16(a,uint32(aK+fM)))
ng=int32(*_u16(a,uint32(fN)))
nh=nf+ng
*_u16(a,uint32(fN))=uint16(nh)
fO=514
fP=aJ+fO
ni=int32(*_u16(a,uint32(aK+fO)))
nj=int32(*_u16(a,uint32(fP)))
nk=ni+nj
*_u16(a,uint32(fP))=uint16(nk)
fQ=516
fR=aJ+fQ
nl=int32(*_u16(a,uint32(aK+fQ)))
nm=int32(*_u16(a,uint32(fR)))
nn=nl+nm
*_u16(a,uint32(fR))=uint16(nn)
fS=518
fT=aJ+fS
no=int32(*_u16(a,uint32(aK+fS)))
np=int32(*_u16(a,uint32(fT)))
nq=no+np
*_u16(a,uint32(fT))=uint16(nq)
fU=aI+8
if fU!=0{aI=fU
continue
}
break
break
}
cp=0
for{cq=aE+cp
fV=int32(*_i16(a,uint32(cq)))
fW=20159
fX=26
fY= -3329
nr=fV*fW>>(uint(fX)%32)*fY+fV
*_u16(a,uint32(cq))=uint16(nr)
fZ=cq+2
f0=int32(*_i16(a,uint32(fZ)))
ns=f0*fW>>(uint(fX)%32)*fY+f0
*_u16(a,uint32(fZ))=uint16(ns)
f1=cp+4
if f1!=512{cp=f1
continue
}
break
break
}
m.G0=X+512
aL=b+2592
nt=m.G0
Y=nt-512
m.G0=Y
Fn36940(m,aL,b+6176,b+10784)
a=m.M
Fn36940(m,Y,b+6688,b+11296)
a=m.M
aM= -512
for{aN=aL+aM
f2=512
f3=aN+f2
aO=aM+Y
nu=int32(*_u16(a,uint32(aO+f2)))
nv=int32(*_u16(a,uint32(f3)))
nw=nu+nv
*_u16(a,uint32(f3))=uint16(nw)
f4=514
f5=aN+f4
nx=int32(*_u16(a,uint32(aO+f4)))
ny=int32(*_u16(a,uint32(f5)))
nz=nx+ny
*_u16(a,uint32(f5))=uint16(nz)
f6=516
f7=aN+f6
nA=int32(*_u16(a,uint32(aO+f6)))
nB=int32(*_u16(a,uint32(f7)))
nC=nA+nB
*_u16(a,uint32(f7))=uint16(nC)
f8=518
f9=aN+f8
nD=int32(*_u16(a,uint32(aO+f8)))
nE=int32(*_u16(a,uint32(f9)))
nF=nD+nE
*_u16(a,uint32(f9))=uint16(nF)
ga=aM+8
if ga!=0{aM=ga
continue
}
break
break
}
Fn36940(m,Y,b+7200,b+11808)
a=m.M
aP= -512
for{aQ=aL+aP
gb=512
gc=aQ+gb
aR=aP+Y
nG=int32(*_u16(a,uint32(aR+gb)))
nH=int32(*_u16(a,uint32(gc)))
nI=nG+nH
*_u16(a,uint32(gc))=uint16(nI)
gd=514
ge=aQ+gd
nJ=int32(*_u16(a,uint32(aR+gd)))
nK=int32(*_u16(a,uint32(ge)))
nL=nJ+nK
*_u16(a,uint32(ge))=uint16(nL)
gf=516
gg=aQ+gf
nM=int32(*_u16(a,uint32(aR+gf)))
nN=int32(*_u16(a,uint32(gg)))
nO=nM+nN
*_u16(a,uint32(gg))=uint16(nO)
gh=518
gi=aQ+gh
nP=int32(*_u16(a,uint32(aR+gh)))
nQ=int32(*_u16(a,uint32(gi)))
nR=nP+nQ
*_u16(a,uint32(gi))=uint16(nR)
gj=aP+8
if gj!=0{aP=gj
continue
}
break
break
}
cr=0
for{cs=aL+cr
gk=int32(*_i16(a,uint32(cs)))
gl=20159
gm=26
gn= -3329
nS=gk*gl>>(uint(gm)%32)*gn+gk
*_u16(a,uint32(cs))=uint16(nS)
gp=cs+2
gq=int32(*_i16(a,uint32(gp)))
nT=gq*gl>>(uint(gm)%32)*gn+gq
*_u16(a,uint32(gp))=uint16(nT)
gr=cr+4
if gr!=512{cr=gr
continue
}
break
break
}
m.G0=Y+512
aS=b+1056
nU=m.G0
Z=nU-512
m.G0=Z
Fn36940(m,aS,b+9248,b+10784)
a=m.M
Fn36940(m,Z,b+9760,b+11296)
a=m.M
aT= -512
for{aU=aS+aT
gs=512
gt=aU+gs
aV=aT+Z
nV=int32(*_u16(a,uint32(aV+gs)))
nW=int32(*_u16(a,uint32(gt)))
nX=nV+nW
*_u16(a,uint32(gt))=uint16(nX)
gu=514
gv=aU+gu
nY=int32(*_u16(a,uint32(aV+gu)))
nZ=int32(*_u16(a,uint32(gv)))
n0=nY+nZ
*_u16(a,uint32(gv))=uint16(n0)
gw=516
gx=aU+gw
n1=int32(*_u16(a,uint32(aV+gw)))
n2=int32(*_u16(a,uint32(gx)))
n3=n1+n2
*_u16(a,uint32(gx))=uint16(n3)
gy=518
gz=aU+gy
n4=int32(*_u16(a,uint32(aV+gy)))
n5=int32(*_u16(a,uint32(gz)))
n6=n4+n5
*_u16(a,uint32(gz))=uint16(n6)
gA=aT+8
if gA!=0{aT=gA
continue
}
break
break
}
Fn36940(m,Z,b+10272,b+11808)
a=m.M
aW= -512
for{aX=aS+aW
gB=512
gC=aX+gB
aY=aW+Z
n7=int32(*_u16(a,uint32(aY+gB)))
n8=int32(*_u16(a,uint32(gC)))
n9=n7+n8
*_u16(a,uint32(gC))=uint16(n9)
gD=514
gE=aX+gD
oa=int32(*_u16(a,uint32(aY+gD)))
ob=int32(*_u16(a,uint32(gE)))
oc=oa+ob
*_u16(a,uint32(gE))=uint16(oc)
gF=516
gG=aX+gF
od=int32(*_u16(a,uint32(aY+gF)))
oe=int32(*_u16(a,uint32(gG)))
of=od+oe
*_u16(a,uint32(gG))=uint16(of)
gH=518
gI=aX+gH
og=int32(*_u16(a,uint32(aY+gH)))
oh=int32(*_u16(a,uint32(gI)))
oi=og+oh
*_u16(a,uint32(gI))=uint16(oi)
gJ=aW+8
if gJ!=0{aW=gJ
continue
}
break
break
}
ct=0
for{cu=aS+ct
gK=int32(*_i16(a,uint32(cu)))
gL=20159
gM=26
gN= -3329
oj=gK*gL>>(uint(gM)%32)*gN+gK
*_u16(a,uint32(cu))=uint16(oj)
gO=cu+2
gP=int32(*_i16(a,uint32(gO)))
ok=gP*gL>>(uint(gM)%32)*gN+gP
*_u16(a,uint32(gO))=uint16(ok)
gQ=ct+4
if gQ!=512{ct=gQ
continue
}
break
break
}
m.G0=Z+512
aZ=b+1568
gR=bz
for{ah=2
gS=127
for{gT=ah<<1
a0=0
cv=gS
for{gU=1
ol=int32(*_i16(a,uint32(cv<<(uint(gU)%32))+uint32(_consts[105])))
gV=a0
ai=aZ+a0<<(uint(gU)%32)
for{gW=int32(*_i16(a,uint32(ai)))
cw=ai+gT
om=int32(*_u16(a,uint32(cw)))
gX=gW+om
gY= -3329
on=base.I32_extend16_s(gX)*20159>>26*gY+gX
*_u16(a,uint32(ai))=uint16(on)
oo=int32(*_i16(a,uint32(cw)))
gZ=(oo-gW)*ol
g0=16
op=int32(uint32(gZ*-218038272>>(uint(g0)%32)*gY+gZ)>>(uint(g0)%32))
*_u16(a,uint32(cw))=uint16(op)
cx=gV+1
if uint32(cx)<uint32(a0+ah){gV=cx
ai=ai+2
continue
}
break
break
}
g1=cv-1
g2=cx+ah
if uint32(g2)<256{a0=g2
cv=g1
continue
}
break
break
}
if uint32(ah)<65{ah=gT
gS=g1
continue
}
break
break
}
cy=0
for{cz=cy+aZ
g3=int32(*_i16(a,uint32(cz)))
g4= -660537344
a1=16
g5= -3329
g6=1441
oq=int32(uint32(g3*g4>>(uint(a1)%32)*g5+g3*g6)>>(uint(a1)%32))
*_u16(a,uint32(cz))=uint16(oq)
g7=cz+2
g8=int32(*_i16(a,uint32(g7)))
or=int32(uint32(g8*g4>>(uint(a1)%32)*g5+g8*g6)>>(uint(a1)%32))
*_u16(a,uint32(g7))=uint16(or)
g9=cy+4
if g9!=512{cy=g9
continue
}
break
break
}
ha=gR+1
if ha!=3{aZ=aZ+512
gR=ha
continue
}
break
break
}
aj=2
hb=127
for{hc=aj<<1
a2=0
cA=hb
for{hd=1
os=int32(*_i16(a,uint32(cA<<(uint(hd)%32))+uint32(_consts[105])))
he=a2
ak=b+1056+a2<<(uint(hd)%32)
for{hf=int32(*_i16(a,uint32(ak)))
cB=ak+hc
ot=int32(*_u16(a,uint32(cB)))
hg=hf+ot
hh= -3329
ou=base.I32_extend16_s(hg)*20159>>26*hh+hg
*_u16(a,uint32(ak))=uint16(ou)
ov=int32(*_i16(a,uint32(cB)))
hi=(ov-hf)*os
hj=16
ow=int32(uint32(hi*-218038272>>(uint(hj)%32)*hh+hi)>>(uint(hj)%32))
*_u16(a,uint32(cB))=uint16(ow)
cC=he+1
if uint32(cC)<uint32(a2+aj){he=cC
ak=ak+2
continue
}
break
break
}
hk=cA-1
hl=cC+aj
if uint32(hl)<256{a2=hl
cA=hk
continue
}
break
break
}
if uint32(aj)<65{aj=hc
hb=hk
continue
}
break
break
}
cD=0
for{cE=b+1056+cD
hm=int32(*_i16(a,uint32(cE)))
hn= -660537344
a3=16
ho= -3329
hp=1441
ox=int32(uint32(hm*hn>>(uint(a3)%32)*ho+hm*hp)>>(uint(a3)%32))
*_u16(a,uint32(cE))=uint16(ox)
hq=cE+2
hr=int32(*_i16(a,uint32(hq)))
oy=int32(uint32(hr*hn>>(uint(a3)%32)*ho+hr*hp)>>(uint(a3)%32))
*_u16(a,uint32(hq))=uint16(oy)
hs=cD+4
if hs!=512{cD=hs
continue
}
break
break
}
a4= -512
for{a5=b+1568+a4
ht=512
hu=a5+ht
a6=b+7712+a4
oz=int32(*_u16(a,uint32(a6+ht)))
oA=int32(*_u16(a,uint32(hu)))
oB=oz+oA
*_u16(a,uint32(hu))=uint16(oB)
hv=514
hw=a5+hv
oC=int32(*_u16(a,uint32(a6+hv)))
oD=int32(*_u16(a,uint32(hw)))
oE=oC+oD
*_u16(a,uint32(hw))=uint16(oE)
hx=516
hy=a5+hx
oF=int32(*_u16(a,uint32(a6+hx)))
oG=int32(*_u16(a,uint32(hy)))
oH=oF+oG
*_u16(a,uint32(hy))=uint16(oH)
hz=518
hA=a5+hz
oI=int32(*_u16(a,uint32(a6+hz)))
oJ=int32(*_u16(a,uint32(hA)))
oK=oI+oJ
*_u16(a,uint32(hA))=uint16(oK)
hB=a4+8
if hB!=0{a4=hB
continue
}
break
break
}
a7= -512
for{a8=b+1568+a7
hC=1024
hD=a8+hC
a9=b+7712+a7
oL=int32(*_u16(a,uint32(a9+hC)))
oM=int32(*_u16(a,uint32(hD)))
oN=oL+oM
*_u16(a,uint32(hD))=uint16(oN)
hE=1026
hF=a8+hE
oO=int32(*_u16(a,uint32(a9+hE)))
oP=int32(*_u16(a,uint32(hF)))
oQ=oO+oP
*_u16(a,uint32(hF))=uint16(oQ)
hG=1028
hH=a8+hG
oR=int32(*_u16(a,uint32(a9+hG)))
oS=int32(*_u16(a,uint32(hH)))
oT=oR+oS
*_u16(a,uint32(hH))=uint16(oT)
hI=1030
hJ=a8+hI
oU=int32(*_u16(a,uint32(a9+hI)))
oV=int32(*_u16(a,uint32(hJ)))
oW=oU+oV
*_u16(a,uint32(hJ))=uint16(oW)
hK=a7+8
if hK!=0{a7=hK
continue
}
break
break
}
ba= -512
for{bb=b+1568+ba
hL=1536
hM=bb+hL
bc=b+7712+ba
oX=int32(*_u16(a,uint32(bc+hL)))
oY=int32(*_u16(a,uint32(hM)))
oZ=oX+oY
*_u16(a,uint32(hM))=uint16(oZ)
hN=1538
hO=bb+hN
o0=int32(*_u16(a,uint32(bc+hN)))
o1=int32(*_u16(a,uint32(hO)))
o2=o0+o1
*_u16(a,uint32(hO))=uint16(o2)
hP=1540
hQ=bb+hP
o3=int32(*_u16(a,uint32(bc+hP)))
o4=int32(*_u16(a,uint32(hQ)))
o5=o3+o4
*_u16(a,uint32(hQ))=uint16(o5)
hR=1542
hS=bb+hR
o6=int32(*_u16(a,uint32(bc+hR)))
o7=int32(*_u16(a,uint32(hS)))
o8=o6+o7
*_u16(a,uint32(hS))=uint16(o8)
hT=ba+8
if hT!=0{ba=hT
continue
}
break
break
}
bd= -512
for{be=b+1056+bd
hU=512
hV=be+hU
bf=b+32+bd
o9=int32(*_u16(a,uint32(bf+hU)))
pa=int32(*_u16(a,uint32(hV)))
pb=o9+pa
*_u16(a,uint32(hV))=uint16(pb)
hW=514
hX=be+hW
pc=int32(*_u16(a,uint32(bf+hW)))
pd=int32(*_u16(a,uint32(hX)))
pe=pc+pd
*_u16(a,uint32(hX))=uint16(pe)
hY=516
hZ=be+hY
pf=int32(*_u16(a,uint32(bf+hY)))
pg=int32(*_u16(a,uint32(hZ)))
ph=pf+pg
*_u16(a,uint32(hZ))=uint16(ph)
h0=518
h1=be+h0
pi=int32(*_u16(a,uint32(bf+h0)))
pj=int32(*_u16(a,uint32(h1)))
pk=pi+pj
*_u16(a,uint32(h1))=uint16(pk)
h2=bd+8
if h2!=0{bd=h2
continue
}
break
break
}
bg= -512
for{bh=b+1056+bg
h3=512
h4=bh+h3
bi=b+544+bg
pl=int32(*_u16(a,uint32(bi+h3)))
pm=int32(*_u16(a,uint32(h4)))
pn=pl+pm
*_u16(a,uint32(h4))=uint16(pn)
h5=514
h6=bh+h5
po=int32(*_u16(a,uint32(bi+h5)))
pp=int32(*_u16(a,uint32(h6)))
pq=po+pp
*_u16(a,uint32(h6))=uint16(pq)
h7=516
h8=bh+h7
pr=int32(*_u16(a,uint32(bi+h7)))
ps=int32(*_u16(a,uint32(h8)))
pt=pr+ps
*_u16(a,uint32(h8))=uint16(pt)
h9=518
ia=bh+h9
pu=int32(*_u16(a,uint32(bi+h9)))
pv=int32(*_u16(a,uint32(ia)))
pw=pu+pv
*_u16(a,uint32(ia))=uint16(pw)
ib=bg+8
if ib!=0{bg=ib
continue
}
break
break
}
cF=0
for{cG=b+1568+cF
ic=int32(*_i16(a,uint32(cG)))
id=20159
ie=26
ig= -3329
px=ic*id>>(uint(ie)%32)*ig+ic
*_u16(a,uint32(cG))=uint16(px)
ih=cG+2
ii=int32(*_i16(a,uint32(ih)))
py=ii*id>>(uint(ie)%32)*ig+ii
*_u16(a,uint32(ih))=uint16(py)
ij=cF+4
if ij!=512{cF=ij
continue
}
break
break
}
cH=0
for{ik=b+1568+cH
il=512
im=ik+il
in=int32(*_i16(a,uint32(im)))
io=20159
ip=26
iq= -3329
pz=in*io>>(uint(ip)%32)*iq+in
*_u16(a,uint32(im))=uint16(pz)
ir=ik+514
is=int32(*_i16(a,uint32(ir)))
pA=is*io>>(uint(ip)%32)*iq+is
*_u16(a,uint32(ir))=uint16(pA)
it=cH+4
if it!=il{cH=it
continue
}
break
break
}
cI=0
for{iu=b+1568+cI
iv=iu+1024
iw=int32(*_i16(a,uint32(iv)))
ix=20159
iy=26
iz= -3329
pB=iw*ix>>(uint(iy)%32)*iz+iw
*_u16(a,uint32(iv))=uint16(pB)
iA=iu+1026
iB=int32(*_i16(a,uint32(iA)))
pC=iB*ix>>(uint(iy)%32)*iz+iB
*_u16(a,uint32(iA))=uint16(pC)
iC=cI+4
if iC!=512{cI=iC
continue
}
break
break
}
cJ=0
for{cK=b+1056+cJ
iD=int32(*_i16(a,uint32(cK)))
iE=20159
iF=26
iG= -3329
pD=iD*iE>>(uint(iF)%32)*iG+iD
*_u16(a,uint32(cK))=uint16(pD)
iH=cK+2
iI=int32(*_i16(a,uint32(iH)))
pE=iI*iE>>(uint(iF)%32)*iG+iI
*_u16(a,uint32(iH))=uint16(pE)
iJ=cJ+4
if iJ!=512{cJ=iJ
continue
}
break
break
}
cL=0
for{al=b+1568+cL
iK=int32(*_u16(a,uint32(al)))
iL=iK-3329
if base.I32_extend16_s(iL)<0{iM=iK
}else{iM=iL
}
*_u16(a,uint32(al))=uint16(iM)
iN=al+2
iO=int32(*_u16(a,uint32(iN)))
iP=iO-3329
if base.I32_extend16_s(iP)<0{iQ=iO
}else{iQ=iP
}
*_u16(a,uint32(iN))=uint16(iQ)
iR=al+4
iS=int32(*_u16(a,uint32(iR)))
iT=iS-3329
if base.I32_extend16_s(iT)<0{iU=iS
}else{iU=iT
}
*_u16(a,uint32(iR))=uint16(iU)
iV=al+6
iW=int32(*_u16(a,uint32(iV)))
iX=iW-3329
if base.I32_extend16_s(iX)<0{iY=iW
}else{iY=iX
}
*_u16(a,uint32(iV))=uint16(iY)
iZ=cL+8
if iZ!=512{cL=iZ
continue
}
break
break
}
cM=0
for{bj=b+1568+cM
i0=bj+512
i1=int32(*_u16(a,uint32(i0)))
i2=i1-3329
if base.I32_extend16_s(i2)<0{i3=i1
}else{i3=i2
}
*_u16(a,uint32(i0))=uint16(i3)
i4=bj+514
i5=int32(*_u16(a,uint32(i4)))
i6=i5-3329
if base.I32_extend16_s(i6)<0{i7=i5
}else{i7=i6
}
*_u16(a,uint32(i4))=uint16(i7)
i8=bj+516
i9=int32(*_u16(a,uint32(i8)))
ja=i9-3329
if base.I32_extend16_s(ja)<0{jb=i9
}else{jb=ja
}
*_u16(a,uint32(i8))=uint16(jb)
jc=bj+518
jd=int32(*_u16(a,uint32(jc)))
je=jd-3329
if base.I32_extend16_s(je)<0{jf=jd
}else{jf=je
}
*_u16(a,uint32(jc))=uint16(jf)
jg=cM+8
if jg!=512{cM=jg
continue
}
break
break
}
cN=0
for{bk=b+1568+cN
jh=bk+1024
ji=int32(*_u16(a,uint32(jh)))
jj=ji-3329
if base.I32_extend16_s(jj)<0{jk=ji
}else{jk=jj
}
*_u16(a,uint32(jh))=uint16(jk)
jl=bk+1026
jm=int32(*_u16(a,uint32(jl)))
jn=jm-3329
if base.I32_extend16_s(jn)<0{jo=jm
}else{jo=jn
}
*_u16(a,uint32(jl))=uint16(jo)
jp=bk+1028
jq=int32(*_u16(a,uint32(jp)))
jr=jq-3329
if base.I32_extend16_s(jr)<0{js=jq
}else{js=jr
}
*_u16(a,uint32(jp))=uint16(js)
jt=bk+1030
ju=int32(*_u16(a,uint32(jt)))
jv=ju-3329
if base.I32_extend16_s(jv)<0{jw=ju
}else{jw=jv
}
*_u16(a,uint32(jt))=uint16(jw)
jx=cN+8
if jx!=512{cN=jx
continue
}
break
break
}
cO=0
for{am=b+1056+cO
jy=int32(*_u16(a,uint32(am)))
jz=jy-3329
if base.I32_extend16_s(jz)<0{jA=jy
}else{jA=jz
}
*_u16(a,uint32(am))=uint16(jA)
jB=am+2
jC=int32(*_u16(a,uint32(jB)))
jD=jC-3329
if base.I32_extend16_s(jD)<0{jE=jC
}else{jE=jD
}
*_u16(a,uint32(jB))=uint16(jE)
jF=am+4
jG=int32(*_u16(a,uint32(jF)))
jH=jG-3329
if base.I32_extend16_s(jH)<0{jI=jG
}else{jI=jH
}
*_u16(a,uint32(jF))=uint16(jI)
jJ=am+6
jK=int32(*_u16(a,uint32(jJ)))
jL=jK-3329
if base.I32_extend16_s(jL)<0{jM=jK
}else{jM=jL
}
*_u16(a,uint32(jJ))=uint16(jM)
jN=cO+8
if jN!=512{cO=jN
continue
}
break
break
}
jO=0
cP=l0
cQ=b+1568
for{cR=0
aa=cQ
for{an=cR+cP
j3=int64(*_i16(a,uint32(aa)))
bs=63
bt=3329
bu=4294967295
bv=165141504
bw=268354560
cU=29
j4=int64(uint64((j3>>(uint(bs)%64)&bt+j3)&bu*bv+bw)>>(uint(cU)%64))
*_u8(a,uint32(an))=uint8(j4)
bl=4
jP=6
j5=int64(*_i16(a,uint32(aa+jP)))
j6=(j5>>(uint(bs)%64)&bt+j5)&bu*bv+bw
qC=int64(uint64(j6)>>31)
*_u8(a,uint32(an+bl))=uint8(qC)
jQ=8
jR=3
cS=2
j7=int64(*_i16(a,uint32(aa+cS)))
jS=base.I32_wrap_i64(int64(uint64((j7>>(uint(bs)%64)&bt+j7)&bu*bv+bw)>>(uint(cU)%64)))
pF=int32(uint32(base.I32_wrap_i64(j4))>>(uint(jQ)%32))&jR|jS<<(uint(cS)%32)
*_u8(a,uint32(an+1))=uint8(pF)
j8=int64(*_i16(a,uint32(aa+bl)))
jT=base.I32_wrap_i64(int64(uint64((j8>>(uint(bs)%64)&bt+j8)&bu*bv+bw)>>(uint(cU)%64)))
pG=int32(uint32(base.I32_wrap_i64(j6))>>23)&192|int32(uint32(jT&1008)>>(uint(bl)%32))
*_u8(a,uint32(an+jR))=uint8(pG)
pH=jT<<(uint(bl)%32)|int32(uint32(jS&960)>>(uint(jP)%32))
*_u8(a,uint32(an+cS))=uint8(pH)
jU=cR+5
if jU!=320{cR=jU
aa=aa+jQ
continue
}
break
break
}
jV=jO+1
if jV!=3{jO=jV
cP=cP+320
cQ=cQ+512
continue
}
break
break
}
cT=0
ab=l0+963
for{H=b+1056+cT
j9=int64(*_i16(a,uint32(H+14)))
I=63
J=3329
K=4294967295
L=2580336
N=268354944
bx=25
bm=240
ka=int64(*_i16(a,uint32(H+12)))
by=29
bn=15
pI=base.I32_wrap_i64(int64(uint64((j9>>(uint(I)%64)&J+j9)&K*L+N)>>(uint(bx)%64)))&bm|base.I32_wrap_i64(int64(uint64((ka>>(uint(I)%64)&J+ka)&K*L+N)>>(uint(by)%64)))&bn
*_u8(a,uint32(ab))=uint8(pI)
kb=int64(*_i16(a,uint32(H+10)))
kc=int64(*_i16(a,uint32(H+8)))
pJ=base.I32_wrap_i64(int64(uint64((kb>>(uint(I)%64)&J+kb)&K*L+N)>>(uint(bx)%64)))&bm|base.I32_wrap_i64(int64(uint64((kc>>(uint(I)%64)&J+kc)&K*L+N)>>(uint(by)%64)))&bn
*_u8(a,uint32(ab-1))=uint8(pJ)
jW=2
kd=int64(*_i16(a,uint32(H+6)))
jX=4
ke=int64(*_i16(a,uint32(H+jX)))
pK=base.I32_wrap_i64(int64(uint64((kd>>(uint(I)%64)&J+kd)&K*L+N)>>(uint(bx)%64)))&bm|base.I32_wrap_i64(int64(uint64((ke>>(uint(I)%64)&J+ke)&K*L+N)>>(uint(by)%64)))&bn
*_u8(a,uint32(ab-jW))=uint8(pK)
kf=int64(*_i16(a,uint32(H+jW)))
kg=int64(*_i16(a,uint32(H)))
pL=base.I32_wrap_i64(int64(uint64((kf>>(uint(I)%64)&J+kf)&K*L+N)>>(uint(bx)%64)))&bm|base.I32_wrap_i64(int64(uint64((kg>>(uint(I)%64)&J+kg)&K*L+N)>>(uint(by)%64)))&bn
*_u8(a,uint32(ab-3))=uint8(pL)
jY=cT+16
if jY!=512{cT=jY
ab=ab+jX
continue
}
break
break
}
pM=m.G0
ao=pM-16
*_i32(a,uint32(ao)+12)=b+10784
ac=0
for{pN= *_i32(a,uint32(ao)+12)
bo=0
*_u8(a,uint32(pN+ac))=uint8(bo)
pO= *_i32(a,uint32(ao)+12)
*_u8(a,uint32(pO+ac+1))=uint8(bo)
pP= *_i32(a,uint32(ao)+12)
*_u8(a,uint32(pP+ac+2))=uint8(bo)
pQ= *_i32(a,uint32(ao)+12)
*_u8(a,uint32(pQ+ac+3))=uint8(bo)
jZ=ac+4
if 1536!=jZ{ac=jZ
continue
}
break
break
}
pR=m.G0
ap=pR-16
*_i32(a,uint32(ap)+12)=b+7712
ad=0
for{pS= *_i32(a,uint32(ap)+12)
bp=0
*_u8(a,uint32(pS+ad))=uint8(bp)
pT= *_i32(a,uint32(ap)+12)
*_u8(a,uint32(pT+ad+1))=uint8(bp)
pU= *_i32(a,uint32(ap)+12)
*_u8(a,uint32(pU+ad+2))=uint8(bp)
pV= *_i32(a,uint32(ap)+12)
*_u8(a,uint32(pV+ad+3))=uint8(bp)
j0=ad+4
if 1536!=j0{ad=j0
continue
}
break
break
}
pW=m.G0
aq=pW-16
*_i32(a,uint32(aq)+12)=b+32
ae=0
for{pX= *_i32(a,uint32(aq)+12)
bq=0
*_u8(a,uint32(pX+ae))=uint8(bq)
pY= *_i32(a,uint32(aq)+12)
*_u8(a,uint32(pY+ae+1))=uint8(bq)
pZ= *_i32(a,uint32(aq)+12)
*_u8(a,uint32(pZ+ae+2))=uint8(bq)
p0= *_i32(a,uint32(aq)+12)
*_u8(a,uint32(p0+ae+3))=uint8(bq)
j1=ae+4
if 512!=j1{ae=j1
continue
}
break
break
}
p1=m.G0
ar=p1-16
*_i32(a,uint32(ar)+12)=b+544
af=0
for{p2= *_i32(a,uint32(ar)+12)
br=0
*_u8(a,uint32(p2+af))=uint8(br)
p3= *_i32(a,uint32(ar)+12)
*_u8(a,uint32(p3+af+1))=uint8(br)
p4= *_i32(a,uint32(ar)+12)
*_u8(a,uint32(p4+af+2))=uint8(br)
p5= *_i32(a,uint32(ar)+12)
*_u8(a,uint32(p5+af+3))=uint8(br)
j2=af+4
if 512!=j2{af=j2
continue
}
break
break
}
m.G0=b+12320
return
}
func Fn37372(m*base.Module,l0 int32)int32{a:=m.M
var bS,ev,ew,ex,bT,ey,ez,eA,ab,eB,eC,H,az,bU,eD,bV int32
var bW,bX,eE,bY,w,bZ,eF,eG,p,eH,aA,b0,eI,eJ,eK,eL int32
var b1,eM,eN,I,eO,eP,eQ,eR,J,b2,b3,eS,eT,b4,aB,b5 int32
var j,aC,eU,K,b6,eV,eW,b7,eX,eY,aD,b8,aE,b9,ca,eZ int32
var e0,cb,aF,cc,e1,e2,cd,e3,ce,ac,cf,cg,ch,e4,ad,f int32
var e5,e6,ae,e7,e8,e9,fa,aG,ci,fb,fc,cj,fd,ck,cl,fe int32
var ff,cm,fg,cn,aH,x,fh,aI,fi,aJ,fj,af,y,fk,aK,fl int32
var aL,fm,ag,L,co,cp,fn,fo,cq,cr,s,cs,fp,fq,fr,ct int32
var fs,ft,fu,fv,aM,d,aN,cu,k,cv,fw,fx,fy,cw,fz,fA int32
var fB,fC,aO,fD,z,g,e,ah,fE,cx,fF,fG,ai,aP,c,A int32
var fH,fI,aQ,aj,ak,fJ,cy,l,fK,fL,fM,aR,fN,fO,fP,aS int32
var fQ,fR,fS,fT,fU,h,aT,aU,fV,fW,fX,u,fY,aV,fZ,f0 int32
var cz,cA,f1,f2,cB,cC,aW,f3,f4,f5,f6,f7,f8,f9,ga,gb int32
var gc,gd,ge,gf,cD,cE,gg,gh,cF,gi,al,am,aX,gj,gk,gl int32
var gm,gn,gp,gq,gr,an,gs,cG,aY,gt,gu,gv,gw,cH,gx,gy int32
var gz,n,gA,gB,N,cI,cJ,gC,gD,cK,gE,aZ,gF,gG,cL,cM int32
var gH,cN,gI,gJ,gK,gL,O,cO,cP,gM,gN,cQ,a0,cR,a1,cS int32
var cT,v,cU,gO,a2,b,a3,cV,gP,gQ,cW,gR,gS,cX,gT,gU int32
var gV,cY,cZ,gW,gX,gY,gZ,c0,c1,g0,g1,g2,c2,g3,g4,c3 int32
var g5,g6,c4,g7,g8,c5,g9,ha,c6,hb,hc,c7,c8,hd,he,c9 int32
var hf,hg,da,hh,hi,db,dc,hj,hk,dd,de,hl,hm,df,hn,ho int32
var dg,ao,hp,hq,dh,di,hr,hs,ht,dj,dk,hu,dl,hv,hw,dm int32
var dn,hx,hy,do,hz,dp,P,hA,dq,hB,a4,dr,hC,hD,ds,dt int32
var hE,hF,a5,hG,hH,hI,hJ,hK,hL,hM,hN,hO,hP,hQ,hR,du int32
var hS,hT,hU,hV,hW,hX,hY,hZ,a6,o,h0,a7,h1,a8,dv,a9 int32
var h2,h3,h4,dw,B,Q,dx,dy,h5,h6,dz,h7,h8,h9,ia,ib int32
var ic,id,ba,bb,ie,ig,q,ih int32
var R,dA,dB,dC,ap,aq,dD,ii,i,dE,S,C,ar,dF,dG,dH int64
var T,ij,bc,bd,dI,dJ,be,ik,as,dK,dL,U,at,bf,bg,dM int64
var dN,V,bh,bi,dO,dP,au,av,bj,W,bk,bl,bm,dQ,dR,bn int64
var X,Y,dS,dT,D,il,dU,im,in,dV,dW,t,bo,bp,io,ip int64
var dX,bq,br,aw,iq,E,dY,dZ,d0,Z,d1,ax,d2,ir,is,it int64
var F,d3,d4,G,bs,d5,aa,bt,bu,iu,bv,d6,iv,bw,d7,iw int64
var bx,d8,ix,by,d9,iy,bz,ea,iz,bA,eb,iA,bB,ec,iB,bC int64
var ed,iC,bD,ee,iD,bE,bF,iE,bG,ef,iF,bH,eg,iG,bI,eh int64
var iH,bJ,bK,iI,bL,ei,iJ,ej,ek,bM,el,iK,bN,em,iL,bO int64
var en,iM,bP,eo,iN,bQ,ep,iO,iP,eq,iQ,r,iR,iS int64
var er,bR,es,iT,ay,et,eu float64
_,_=fJ,hQ
bS=0
ev=m.G0
ew=m.G4
if ev-ew<65536{goto aP
}
ex=m.G0
m.G0=ex-32
bT= -1
if l0==0{ba=bT
goto k
}
ey=int32(*_u8(a,uint32(l0)+40))
if ey==0{goto aQ
}
aR:ab=1
u:R= *_i64(a,uint32(l0)+48)
eB=base.B2i32(R==0)
if eB==0{goto aS
}
bZ=ab
aT:eF=int32(*_u8(a,uint32(l0)+24))
if eF&16!=0{i=0
goto v
}
eG= *_i32(a,uint32(l0)+4)
if eG&8|bZ==0{goto f
}
p= *_i32(a,uint32(l0))
eH= *_i32(a,uint32(p))
if eH!=0{goto aU
}
b0= *_i32(a,uint32(p)+36)
if b0==3{I=0
goto j
}
eI= *_i32(a,uint32(p)+32)
if eI!=0{goto aV
}
b1=b0
aW:if b1!=0{goto aX
}
aY:ii=Fn37455(m,p,0,0,15)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if ii<0{I= -1
goto j
}
*_i32(a,uint32(p)+36)=3
I=0
j:if 0<=I{goto f
}
eO= *_i32(a,uint32(l0))
eP= *_i32(a,uint32(eO+12))
if eP==22{goto aZ
}
a0:J=l0+8
b2= *_i32(a,uint32(l0))
if b2==0{goto a1
}
b3=Fn37471(m,b2)
a=m.M
if J==0{goto w
}
eS= *_i32(a,uint32(b3))
*_i32(a,uint32(J))=eS
eT= *_i32(a,uint32(b3)+4)
b4=eT
a2: *_i32(a,uint32(J)+4)=b4
w:q= -1
c:ih=m.G0
m.G0=ih+32
return q
aP:base.Wasm_trap_unreachable()
for{}
a3:bb=l0+8
if bb!=0{goto a4
}
a5:ie= *_i32(a,uint32(l0))
Fn37498(m,ie)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
Fn38023(m,j)
a=m.M
q= -1
goto c
k:q=ba
goto c
aQ:ez=int32(*_u8(a,uint32(l0)+24))
if ez&8==0{ab=bS
goto u
}
eA=int32(*_u8(a,uint32(l0)+20))
if eA&4!=0{ab=bS
goto u
}
goto aR
f:Fn37391(m,l0)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
ba=0
goto k
v:b5=base.I32_wrap_i64(i)
j=Fn38022(m,b5<<4)
a=m.M
if j==0{ba=bT
goto k
}
if R==0{goto a6
}
dE=0
aC=12
S=dE
C= -1
ar=dE
dF=R
a7:eU= *_i32(a,uint32(l0)+64)
K=eU+aC
b6= *_i32(a,uint32(K-12))
if b6==0{T=C
goto l
}
eV= *_i32(a,uint32(K-4))
if eV!=0{goto x
}
eW=int32(*_u8(a,uint32(K)))
if eW!=0{goto x
}
b7= *_i32(a,uint32(K-8))
if b7==0{T=C
goto l
}
eX= *_i32(a,uint32(b7))
if eX==0{T=C
goto l
}
x:dG= *_i64(a,uint32(b6)+72)
if uint64(C)<uint64(dG){goto a8
}
dH=dG
a9:T=dH
l:eY=int32(*_u8(a,uint32(K)))
if eY==0{goto ba
}
bc=S
bd=dF
bb:dI=ar+1
if uint64(dI)<uint64(bd){aC=aC+16
S=bc
C=T
ar=dI
dF=bd
goto a7
}
dJ=bc
be=T
bc:if uint64(dJ)<uint64(i){goto bd
}
cc= *_i32(a,uint32(l0)+24)
if cc&8!=0{goto be
}
cd=cc
bf:if cd&8!=0{goto g
}
e3= *_i32(a,uint32(l0))
ik= *_i64(a,uint32(e3)+24)
if ik&131072==0{goto g
}
if be!= -1{bo=be
goto y
}
as= *_i64(a,uint32(l0)+48)
if as==0{goto g
}
ce= *_i32(a,uint32(l0)+64)
if as==1{goto bg
}
dL=0
ac=ce
U=dL
at=dL
bf= -1
bh:cf= *_i32(a,uint32(ac))
if cf==0{goto bi
}
bg= *_i64(a,uint32(cf)+72)
if uint64(U)<uint64(bg){goto bj
}
dM=U
bk:if uint64(bg)<uint64(U){goto bl
}
dN=at
bm:V=dM
bh=dN
bn:cg= *_i32(a,uint32(ac+16))
if cg==0{goto bo
}
bi= *_i64(a,uint32(cg)+72)
if uint64(V)<uint64(bi){goto bp
}
dO=V
bq:if uint64(bi)<uint64(V){goto br
}
dP=at+1
bs:au=dO
av=dP
bt:bj=at+2
if as&-2!=bj{ac=ac+32
U=au
at=bj
bf=av
goto bh
}
if as&1==0{bn=au
X=av
goto z
}
W=au
bk=bj
bl=av
bu:ch= *_i32(a,uint32(ce+base.I32_wrap_i64(bk)<<4))
if ch==0{bn=W
X=bl
goto z
}
bm= *_i64(a,uint32(ch)+72)
if uint64(bm)<uint64(W){goto bv
}
dQ=bk
bw:if uint64(W)<uint64(bm){goto bx
}
dR=W
by:bn=dR
X=dQ
z:if X== -1{bo=bn
goto y
}
Y=0
e4=m.G0
ad=e4-16
m.G0=ad
f=l0+8
dS=Fn37416(m,l0,X,f)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if dS==0{t=Y
goto e
}
e6= *_i32(a,uint32(l0)+64)
ae= *_i32(a,uint32(e6+base.I32_wrap_i64(X)<<4))
dT= *_i64(a,uint32(ae)+32)
D=dS+dT
if base.B2i32(uint64(dT)<=uint64(D))&base.B2i32(0<=D)==0{goto bz
}
e7=int32(*_u8(a,uint32(ae)+12))
if e7&8==0{goto bA
}
e8= *_i32(a,uint32(l0))
e9=Fn37499(m,e8,D,0)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
aG= *_i32(a,uint32(l0))
if e9<0{goto bB
}
il=Fn37497(m,aG,ad+12,4)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if il!=4{goto bC
}
fg= *_i32(a,uint32(ad)+12)
if fg==134695760{goto bD
}
dU=D
bE:cn=1
im= *_i64(a,uint32(ae)+40)
if 4294967294<uint64(im){aH=cn
goto A
}
in= *_i64(a,uint32(ae)+32)
if 4294967294<uint64(in){aH=cn
goto A
}
aH=0
A:if aH!=0{goto bF
}
dV=12
bG:dW=dU+dV
if dW<0{goto bH
}
t=dW
e:m.G0=ad+16
if t!=0{bp=t
goto B
}
Fn38023(m,j)
a=m.M
q= -1
goto c
bI:if w==0{goto f
}
if uint64(aq)<=uint64(R){i=aq
goto v
}
aB=l0+8
if aB!=0{goto bJ
}
bK:q= -1
goto c
aS:eC= *_i32(a,uint32(l0)+64)
H=eC+12
az=ab
dA=R
dB=0
bL:bU=int32(*_u8(a,uint32(H)))
eD= *_i32(a,uint32(H-4))
if eD!=0{goto bM
}
bW=1
if bU&bW!=0{ap=0
w=bW
goto m
}
dC=1
bX= *_i32(a,uint32(H-8))
if bX==0{ap=dC
w=az
goto m
}
eE= *_i32(a,uint32(bX))
if eE!=0{goto bN
}
bY=az
bO:ap=dC
w=bY
m:aq=ap+dB
dD=dA-1
if dD!=0{H=H+16
az=w
dA=dD
dB=aq
goto bL
}
if aq!=0{goto bI
}
bZ=w
goto aT
bM:bV=1
ap=base.I64_extend_i32_u(bU^bV)&255
w=bV
goto m
bN:bY=1
goto bO
aU:aA=p+12
if aA!=0{goto bP
}
bQ:I= -1
goto j
bP: *_i32(a,uint32(aA)+4)=0
*_i32(a,uint32(aA))=28
goto bQ
aV:eJ=Fn37456(m,p)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if eJ<0{I= -1
goto j
}
eL= *_i32(a,uint32(p)+36)
b1=eL
goto aW
a:return 0
aX:Fn37498(m,p)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
goto aY
aZ:eQ= *_i32(a,uint32(l0))
eR= *_i32(a,uint32(eQ+12)+4)
if eR==44{goto f
}
goto a0
a1:if J==0{goto w
}
*_i32(a,uint32(J))=18
b4=0
goto a2
bJ: *_i32(a,uint32(aB)+4)=0
*_i32(a,uint32(aB))=20
goto bK
a6:dJ=0
be= -1
goto bc
a8:dH=C
goto a9
ba:if uint64(i)<=uint64(S){goto bR
}
b8=j+base.I32_wrap_i64(S)<<4
*_i64(a,uint32(b8))=ar
aE=0
b9=l0+8
ca=Fn37387(m,l0,ar,aE,b9)
a=m.M
if ca==aE{goto bS
}
eZ= *_i32(a,uint32(ca)+48)
e0=Fn37517(m,eZ,0,aE,b9)
a=m.M
cb=e0
bT: *_i32(a,uint32(b8)+8)=cb
ij= *_i64(a,uint32(l0)+48)
bc=S+1
bd=ij
goto bb
bR:Fn38023(m,j)
a=m.M
aD=l0+8
if aD!=0{goto bU
}
bV:q= -1
goto c
bU: *_i32(a,uint32(aD)+4)=0
*_i32(a,uint32(aD))=20
goto bV
bS:cb=0
goto bT
bd:Fn38023(m,j)
a=m.M
aF=l0+8
if aF!=0{goto bW
}
bX:q= -1
goto c
bW: *_i32(a,uint32(aF)+4)=0
*_i32(a,uint32(aF))=20
goto bX
C:cr=0
s= *_i32(a,uint32(l0)+96)
if s==cr{aM=cr
goto D
}
cs= *_i32(a,uint32(s)+4)
if cs!=0{goto bY
}
bZ:ct= *_i32(a,uint32(s)+16)
if ct!=0{goto b0
}
b1:aM=0
D:if aM!=0{goto a3
}
if i!=0{goto b2
}
b3:cH= -1
gx= *_i32(a,uint32(l0))
it=Fn37505(m,gx)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if it<0{a6=cH
goto E
}
gz=m.G0
n=gz-160
m.G0=n
gA= *_i32(a,uint32(l0))
F=Fn37505(m,gA)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if F<0{goto b4
}
gE=int32(*_u8(a,uint32(l0)+24))
if gE&8!=0{goto b5
}
b6:if i==0{goto F
}
aZ=j
d3=i
b7:gF= *_i32(a,uint32(l0)+64)
gG= *_i32(a,uint32(aZ))
cL=gF+gG<<4
cM= *_i32(a,uint32(cL)+4)
if cM!=0{goto b8
}
gH= *_i32(a,uint32(cL))
cN=gH
b9:gI=Fn37379(m,l0,cN,512)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if 0<=gI{goto ca
}
*_i32(a,uint32(l0)+100)=0
r= -1
d:m.G0=n+160
if r<0{a6=cH
goto E
}
hY= *_i32(a,uint32(l0))
iR=Fn37505(m,hY)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
a6=base.I32_wrap_i64(iR>>63)
E:Fn38023(m,j)
a=m.M
if a6<0{goto G
}
o= *_i32(a,uint32(l0))
h0= *_i32(a,uint32(o))
if h0!=0{goto cb
}
h1= *_i32(a,uint32(o)+36)
if h1!=1{goto cc
}
dv= *_i32(a,uint32(o)+32)
if 2<=uint32(dv){goto cd
}
if dv!=1{goto H
}
h2=Fn37456(m,o)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
if 0<=h2{goto H
}
B= -1
h:if B==0{goto ce
}
Q=l0+8
dx= *_i32(a,uint32(l0))
if dx==0{goto cf
}
dy=Fn37471(m,dx)
a=m.M
if Q==0{goto I
}
h5= *_i32(a,uint32(dy))
*_i32(a,uint32(Q))=h5
h6= *_i32(a,uint32(dy)+4)
dz=h6
cg: *_i32(a,uint32(Q)+4)=dz
I:h7= *_i32(a,uint32(l0)+96)
Fn37445(m,h7)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
G:h9= *_i32(a,uint32(l0))
Fn37498(m,h9)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
q= -1
goto c
g:y= *_i32(a,uint32(l0))
fk= *_i32(a,uint32(y))
if fk!=0{goto ch
}
fl= *_i32(a,uint32(y)+36)
if fl==1{goto ci
}
ip=Fn37455(m,y,0,0,8)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if ip<0{ag= -1
goto n
}
*_i32(a,uint32(y)+36)=1
ag=0
n:if 0<=ag{dX=0
goto C
}
L=l0+8
co= *_i32(a,uint32(l0))
if co==0{goto cj
}
cp=Fn37471(m,co)
a=m.M
if L==0{goto J
}
fn= *_i32(a,uint32(cp))
*_i32(a,uint32(L))=fn
fo= *_i32(a,uint32(cp)+4)
cq=fo
ck: *_i32(a,uint32(L)+4)=cq
J:Fn38023(m,j)
a=m.M
q= -1
goto c
be:Fn37972(m,j,b5,16,23619)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *_i32(a,uint32(l0)+24)
cd=e2
goto bf
B:x= *_i32(a,uint32(l0))
fh= *_i32(a,uint32(x))
if fh!=0{goto cl
}
fi= *_i32(a,uint32(x)+36)
if fi==1{goto cm
}
io=Fn37455(m,x,0,bp,17)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if io<0{af= -1
goto o
}
*_i32(a,uint32(x)+36)=1
af=0
o:if 0<=af{dX=bp
goto C
}
goto g
y:if bo==0{goto g
}
bp=bo
goto B
bg:dK=0
W=dK
bk=dK
bl= -1
goto bu
bi:V=U
bh=bf
goto bn
bj:dM=bg
goto bk
bl:dN=bf
goto bm
bo:au=V
av=bh
goto bt
bp:dO=bi
goto bq
br:dP=bh
goto bs
bv:dQ=bl
goto bw
bx:dR=bm
goto by
bz:if f!=0{goto cn
}
co:t=Y
goto e
cn: *_i32(a,uint32(f)+4)=22
*_i32(a,uint32(f))=4
goto co
bA:t=D
goto e
bB:if aG==0{goto cp
}
ci=Fn37471(m,aG)
a=m.M
if f==0{goto K
}
fb= *_i32(a,uint32(ci))
*_i32(a,uint32(f))=fb
fc= *_i32(a,uint32(ci)+4)
cj=fc
cq: *_i32(a,uint32(f)+4)=cj
K:t=Y
goto e
cp:if f==0{goto K
}
*_i32(a,uint32(f))=18
cj=0
goto cq
bC:ck= *_i32(a,uint32(l0))
if ck==0{goto cr
}
cl=Fn37471(m,ck)
a=m.M
if f==0{goto L
}
fe= *_i32(a,uint32(cl))
*_i32(a,uint32(f))=fe
ff= *_i32(a,uint32(cl)+4)
cm=ff
cs: *_i32(a,uint32(f)+4)=cm
L:t=Y
goto e
cr:if f==0{goto L
}
*_i32(a,uint32(f))=18
cm=0
goto cs
bD:dU=D+4
goto bE
bF:dV=20
goto bG
bH:if f!=0{goto ct
}
cu:t=Y
goto e
ct: *_i32(a,uint32(f)+4)=22
*_i32(a,uint32(f))=4
goto cu
cl:aI=x+12
if aI!=0{goto cv
}
cw:af= -1
goto o
cv: *_i32(a,uint32(aI)+4)=0
*_i32(a,uint32(aI))=28
goto cw
cm:aJ=x+12
if aJ!=0{goto cx
}
cy:af= -1
goto o
cx: *_i32(a,uint32(aJ)+4)=0
*_i32(a,uint32(aJ))=18
goto cy
ch:aK=y+12
if aK!=0{goto cz
}
cA:ag= -1
goto n
cz: *_i32(a,uint32(aK)+4)=0
*_i32(a,uint32(aK))=28
goto cA
ci:aL=y+12
if aL!=0{goto cB
}
cC:ag= -1
goto n
cB: *_i32(a,uint32(aL)+4)=0
*_i32(a,uint32(aL))=18
goto cC
cj:if L==0{goto J
}
*_i32(a,uint32(L))=18
cq=0
goto ck
bY: *_i64(a,uint32(s)+40)=0
fp= *_i32(a,uint32(s))
fq= *_i32(a,uint32(s)+12)
m.T0[cs].(func(*base.Module,int32,float64,int32))(m,fp,float64(0),fq)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
goto bZ
b0:fs= *_i32(a,uint32(s))
ft= *_i32(a,uint32(s)+24)
fu=m.T0[ct].(func(*base.Module,int32,int32)int32)(m,fs,ft)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
if fu!=0{aM= -1
goto D
}
goto b1
ce:ib= *_i32(a,uint32(l0)+96)
Fn37445(m,ib)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
goto f
b2:d=l0+8
er=base.F64_convert_i64_u(i)
aN=j
bq=0
cD:bR=base.F64_div(base.F64_convert_i64_u(bq),er)
br=bq+1
es=base.F64_div(base.F64_convert_i64_u(br),er)
cu=0
k= *_i32(a,uint32(l0)+96)
if k==cu{aO=cu
goto M
}
*_f64(a,uint32(k)+56)=es
*_f64(a,uint32(k)+48)=bR
cv= *_i32(a,uint32(k)+4)
if cv==0{goto p
}
iT= *_f64(a,uint32(k)+32)
ay=base.F64_add(base.F64_mul(base.F64_sub(es,bR),float64(0)),bR)
et= *_f64(a,uint32(k)+40)
if base.F64_lt(iT,base.F64_sub(ay,et))==0{goto cE
}
cF:fw= *_i32(a,uint32(k))
fx= *_i32(a,uint32(k)+12)
m.T0[cv].(func(*base.Module,int32,float64,int32))(m,fw,ay,fx)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
*_f64(a,uint32(k)+40)=ay
p:cw= *_i32(a,uint32(k)+16)
if cw!=0{goto cG
}
cH:aO=0
M:if aO!=0{goto cI
}
fD= *_i32(a,uint32(l0)+64)
aw= *_i64(a,uint32(aN))
z=fD+base.I32_wrap_i64(aw)<<4
g= *_i32(a,uint32(z))
if g!=0{goto cJ
}
cK:e= *_i32(a,uint32(z)+4)
ah= *_i32(a,uint32(z)+8)
if ah!=0{ai=1
goto N
}
if e!=0{goto cL
}
cM:cx=0
fF=int32(*_u8(a,uint32(l0)+24))
if fF&8==cx{ai=cx
goto N
}
fG=int32(*_u8(a,uint32(l0)+20))
ai=base.B2i32(fG&4==0)
N:aP=z+4
if e!=0{aQ=ai
aj=aP
goto O
}
c=Fn38022(m,104)
a=m.M
if c!=0{goto cN
}
cO: *_i32(a,uint32(aP))=c
if c!=0{h=c
aT=aP
aU=ai
goto q
}
if d!=0{goto cP
}
b:Fn38023(m,j)
a=m.M
goto G
cE:if base.F64_ne(ay,float64(1))!=0{goto p
}
if base.F64_lt(et,float64(1))==0{goto p
}
goto cF
cG:fz= *_i32(a,uint32(k))
fA= *_i32(a,uint32(k)+24)
fB=m.T0[cw].(func(*base.Module,int32,int32)int32)(m,fz,fA)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if fB!=0{aO= -1
goto M
}
goto cH
i:if br!=i{aN=aN+16
bq=br
goto cD
}
goto b3
cI:if d!=0{goto cQ
}
cR:goto b
cQ: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=32
goto cR
cJ:iq= *_i64(a,uint32(g)+72)
if uint64(iq)<uint64(dX){goto i
}
goto cK
q:fV=Fn37411(m,l0,aw)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
if fV<0{goto b
}
fX=int32(*_u8(a,uint32(l0)+24))
if fX&8!=0{goto cS
}
cT:fZ= *_i32(a,uint32(l0))
dY=Fn37505(m,fZ)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if dY<0{goto cU
}
*_i64(a,uint32(h)+72)=dY
if aU!=0{goto cV
}
f7=int32(*_u16(a,uint32(h)+84))
if f7!=1{goto cW
}
cX:ga=Fn37379(m,l0,h,256)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
if ga<0{goto b
}
dZ=Fn37416(m,l0,aw,d)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
if dZ==0{goto b
}
gd= *_i32(a,uint32(l0))
ge=Fn37499(m,gd,dZ,0)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if ge<0{goto cY
}
d0= *_i64(a,uint32(h)+32)
gi=m.G0
al=gi+ -8192
m.G0=al
am=l0+8
eu=base.F64_convert_i64_u(d0)
Z=d0
cZ:if Z==0{goto c0
}
aX= -1
gj= *_i32(a,uint32(l0))
d1=8192
if uint64(d1)<=uint64(Z){goto c1
}
ax=Z
c2:gk=Fn37434(m,gj,al,ax,am)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
if gk<0{an=aX
goto r
}
gm=Fn37437(m,l0,al,ax)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
if gm<0{an=aX
goto r
}
gp= *_i32(a,uint32(l0)+96)
d2=Z-ax
gq=Fn37446(m,gp,base.F64_div(base.F64_sub(eu,base.F64_convert_i64_u(d2)),eu))
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if gq==0{Z=d2
goto cZ
}
if am!=0{goto c3
}
c4:an=aX
r:m.G0=al- -8192
if an<0{goto b
}
gs=int32(*_u8(a,uint32(h)+12))
if gs&8==0{goto i
}
cG=1
ir= *_i64(a,uint32(h)+40)
if 4294967294<uint64(ir){aY=cG
goto P
}
is= *_i64(a,uint32(h)+32)
if 4294967294<uint64(is){aY=cG
goto P
}
aY=0
P:gt=Fn37375(m,l0,h,aY)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if gt<0{goto b
}
goto i
O:if g==0{h=e
aT=aj
aU=aQ
goto q
}
ak=0
fJ=base.B2i32(ah!=ak)
cy=int32(*_u8(a,uint32(e)+5))
if cy==ak{goto c5
}
l= *_i32(a,uint32(e))
if l&16==0{goto c6
}
c7:if l&4==0{goto c8
}
c9:if l&1==0{goto da
}
if l&64!=0{goto s
}
if ah!=ak{aS=0
goto Q
}
db:fP=int32(*_u16(a,uint32(g)+84))
aS=fP
Q: *_u16(a,uint32(e)+84)=uint16(aS)
s:if l&8==0{goto dc
}
dd:if l&2==0{goto de
}
df:if l&32==0{goto dg
}
dh:if l&128==0{goto di
}
R:if cy==0{goto b
}
fU= *_i32(a,uint32(aj))
h=fU
aT=aj
aU=aQ
goto q
dj:aQ=1
aj=z+4
goto O
cL:fE=int32(*_u8(a,uint32(e)))
if fE&65!=0{goto dj
}
goto cM
cN:if g!=0{goto dk
}
E=0
*_i64(a,uint32(c)+32)=E
*_i64(a,uint32(c)+20)=E
*_i32(a,uint32(c)+16)= -1
A=0
*_u16(a,uint32(c)+12)=uint16(A)
*_i32(a,uint32(c)+8)=656191
fH=1
*_u16(a,uint32(c)+6)=uint16(fH)
*_u8(a,uint32(c)+4)=uint8(A)
*_i64(a,uint32(c)+40)=E
*_i64(a,uint32(c)+48)=E
*_i64(a,uint32(c)+56)=E
*_u16(a,uint32(c)+64)=uint16(A)
*_i32(a,uint32(c)+88)=A
*_u16(a,uint32(c)+84)=uint16(A)
*_i32(a,uint32(c)+80)=A
*_i64(a,uint32(c)+72)=E
*_i32(a,uint32(c)+68)= -2118778880
dl:fI=1
*_u8(a,uint32(c)+5)=uint8(fI)
*_i32(a,uint32(c))=0
goto cO
dk:base.MemoryCopy(m,c,g,int32(104))
goto dl
cP: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=14
goto b
c5:if d!=0{goto dm
}
dn:goto R
dm: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=20
goto dn
c6:fK= *_i32(a,uint32(g)+68)
*_i32(a,uint32(e)+68)=fK
fL=int32(*_u16(a,uint32(g)+64))
*_u16(a,uint32(e)+64)=uint16(fL)
goto c7
c8:fM= *_i32(a,uint32(g)+56)
*_i32(a,uint32(e)+56)=fM
goto c9
da:if ah!=ak{goto do
}
fN= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+16)=fN
fO= *_i32(a,uint32(g)+80)
*_i32(a,uint32(e)+80)=fO
if l&64==0{goto db
}
goto s
do:aR=0
*_i32(a,uint32(e)+80)=aR
*_i32(a,uint32(e)+16)= -1
if l&64==aR{aS=aR
goto Q
}
goto s
dc:fQ= *_i32(a,uint32(g)+52)
*_i32(a,uint32(e)+52)=fQ
goto dd
de:fR= *_i32(a,uint32(g)+48)
*_i32(a,uint32(e)+48)=fR
goto df
dg:fS= *_i32(a,uint32(g)+20)
*_i32(a,uint32(e)+20)=fS
goto dh
di:fT= *_i32(a,uint32(g)+88)
*_i32(a,uint32(e)+88)=fT
goto R
cS:u= *_i32(a,uint32(aT))
*_i32(a,uint32(u)+80)=65535
*_i32(a,uint32(u)+16)=8
fY=2
*_u16(a,uint32(u)+12)=uint16(fY)
*_i32(a,uint32(u)+8)=1310720
aV=0
*_i32(a,uint32(u)+68)=aV
*_u16(a,uint32(u)+64)=uint16(aV)
*_i32(a,uint32(u)+60)=aV
goto cT
cU:cz= *_i32(a,uint32(l0))
if cz==0{goto dp
}
cA=Fn37471(m,cz)
a=m.M
if d==0{goto S
}
f1= *_i32(a,uint32(cA))
*_i32(a,uint32(d))=f1
f2= *_i32(a,uint32(cA)+4)
cB=f2
dq: *_i32(a,uint32(d)+4)=cB
S:goto b
dp:if d==0{goto S
}
*_i32(a,uint32(d))=18
cB=0
goto dq
dr:gv=Fn37374(m,l0,cC,h)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
if 0<=gv{goto i
}
goto b
cV:cC= *_i32(a,uint32(z)+8)
if cC!=0{goto dr
}
aW=Fn37508(m,l0,aw,8,0,d)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if aW==0{goto b
}
f4=Fn37374(m,l0,aW,h)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
Fn37479(m,aW)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
if 0<=f4{goto i
}
goto b
cW:f8=int32(*_u16(a,uint32(h)+12))
f9=f8&65527
*_u16(a,uint32(h)+12)=uint16(f9)
goto cX
cY:cD= *_i32(a,uint32(l0))
if cD==0{goto ds
}
cE=Fn37471(m,cD)
a=m.M
if d==0{goto T
}
gg= *_i32(a,uint32(cE))
*_i32(a,uint32(d))=gg
gh= *_i32(a,uint32(cE)+4)
cF=gh
dt: *_i32(a,uint32(d)+4)=cF
T:goto b
ds:if d==0{goto T
}
*_i32(a,uint32(d))=18
cF=0
goto dt
c0:an=0
goto r
c1:ax=d1
goto c2
c3: *_i32(a,uint32(am)+4)=0
*_i32(a,uint32(am))=32
goto c4
b4:N=l0+8
cI= *_i32(a,uint32(l0))
if cI==0{goto du
}
cJ=Fn37471(m,cI)
a=m.M
if N==0{goto U
}
gC= *_i32(a,uint32(cJ))
*_i32(a,uint32(N))=gC
gD= *_i32(a,uint32(cJ)+4)
cK=gD
dv: *_i32(a,uint32(N)+4)=cK
U:r= -1
goto d
du:if N==0{goto U
}
*_i32(a,uint32(N))=18
cK=0
goto dv
b5: *_i32(a,uint32(l0)+100)=n+44
*_i32(a,uint32(n)+44)=0
goto b6
F: *_i32(a,uint32(l0)+100)=0
G= -1
gK= *_i32(a,uint32(l0))
bs=Fn37505(m,gK)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
if bs<0{goto dw
}
a0=n+48
d5=98
cR=0
if a0==0{goto dx
}
cT=Fn38022(m,24)
a=m.M
if cT==0{a2=cR
goto V
}
v=cT
cU=a0
dy: *_i64(a,uint32(v)+16)=0
*_i64(a,uint32(v)+8)=d5
*_i32(a,uint32(v)+4)=cU
gO=1
*_u8(a,uint32(v))=uint8(gO)
*_u8(a,uint32(v)+1)=uint8(base.B2i32(a0==0))
a2=v
V:b=a2
dz:if b==0{goto dA
}
aa=bs-F
if 65535<uint64(i){goto W
}
if 4294967295<uint64(F){goto W
}
if uint64(aa)<4294967296{goto t
}
W:cV=4
gP=int32(*_u8(a,uint32(b)))
if gP!=1{goto X
}
bt= *_i64(a,uint32(b)+16)
bu=bt+base.I64_extend_i32_u(cV)
if uint64(bu)<uint64(bt){goto X
}
iu= *_i64(a,uint32(b)+8)
if uint64(bu)<=uint64(iu){goto dB
}
X:gQ=0
*_u8(a,uint32(b))=uint8(gQ)
Y:gR=int32(*_u8(a,uint32(b)))
if gR!=1{goto Z
}
bv= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(bv){goto Z
}
d6=bv+8
iv= *_i64(a,uint32(b)+8)
if uint64(d6)<=uint64(iv){goto dC
}
Z:gS=0
*_u8(a,uint32(b))=uint8(gS)
aa:gT=45
gU=int32(*_u8(a,uint32(b)))
if gU!=1{goto ab
}
bw= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bw){goto ab
}
d7=bw+2
iw= *_i64(a,uint32(b)+8)
if uint64(d7)<=uint64(iw){goto dD
}
ab:gV=0
*_u8(a,uint32(b))=uint8(gV)
ac:gX=45
gY=int32(*_u8(a,uint32(b)))
if gY!=1{goto ad
}
bx= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bx){goto ad
}
d8=bx+2
ix= *_i64(a,uint32(b)+8)
if uint64(d8)<=uint64(ix){goto dE
}
ad:gZ=0
*_u8(a,uint32(b))=uint8(gZ)
ae:g1=int32(*_u8(a,uint32(b)))
if g1!=1{goto af
}
by= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(by){goto af
}
d9=by+4
iy= *_i64(a,uint32(b)+8)
if uint64(d9)<=uint64(iy){goto dF
}
af:g2=0
*_u8(a,uint32(b))=uint8(g2)
ag:g3=int32(*_u8(a,uint32(b)))
if g3!=1{goto ah
}
bz= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bz){goto ah
}
ea=bz+4
iz= *_i64(a,uint32(b)+8)
if uint64(ea)<=uint64(iz){goto dG
}
ah:g4=0
*_u8(a,uint32(b))=uint8(g4)
ai:g5=int32(*_u8(a,uint32(b)))
if g5!=1{goto aj
}
bA= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(bA){goto aj
}
eb=bA+8
iA= *_i64(a,uint32(b)+8)
if uint64(eb)<=uint64(iA){goto dH
}
aj:g6=0
*_u8(a,uint32(b))=uint8(g6)
ak:g7=int32(*_u8(a,uint32(b)))
if g7!=1{goto al
}
bB= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(bB){goto al
}
ec=bB+8
iB= *_i64(a,uint32(b)+8)
if uint64(ec)<=uint64(iB){goto dI
}
al:g8=0
*_u8(a,uint32(b))=uint8(g8)
am:g9=int32(*_u8(a,uint32(b)))
if g9!=1{goto an
}
bC= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(bC){goto an
}
ed=bC+8
iC= *_i64(a,uint32(b)+8)
if uint64(ed)<=uint64(iC){goto dJ
}
an:ha=0
*_u8(a,uint32(b))=uint8(ha)
ao:hb=int32(*_u8(a,uint32(b)))
if hb!=1{goto ap
}
bD= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(bD){goto ap
}
ee=bD+8
iD= *_i64(a,uint32(b)+8)
if uint64(ee)<=uint64(iD){goto dK
}
ap:hc=0
*_u8(a,uint32(b))=uint8(hc)
aq:c8=4
hd=int32(*_u8(a,uint32(b)))
if hd!=1{goto ar
}
bE= *_i64(a,uint32(b)+16)
bF=bE+base.I64_extend_i32_u(c8)
if uint64(bF)<uint64(bE){goto ar
}
iE= *_i64(a,uint32(b)+8)
if uint64(bF)<=uint64(iE){goto dL
}
ar:he=0
*_u8(a,uint32(b))=uint8(he)
as:hf=int32(*_u8(a,uint32(b)))
if hf!=1{goto at
}
bG= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bG){goto at
}
ef=bG+4
iF= *_i64(a,uint32(b)+8)
if uint64(ef)<=uint64(iF){goto dM
}
at:hg=0
*_u8(a,uint32(b))=uint8(hg)
au:hh=int32(*_u8(a,uint32(b)))
if hh!=1{goto av
}
bH= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(bH){goto av
}
eg=bH+8
iG= *_i64(a,uint32(b)+8)
if uint64(eg)<=uint64(iG){goto dN
}
av:hi=0
*_u8(a,uint32(b))=uint8(hi)
aw:dc=1
hj=int32(*_u8(a,uint32(b)))
if hj!=dc{goto ax
}
bI= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bI){goto ax
}
eh=bI+4
iH= *_i64(a,uint32(b)+8)
if uint64(eh)<=uint64(iH){goto dO
}
ax:hk=0
*_u8(a,uint32(b))=uint8(hk)
t:de=4
hl=int32(*_u8(a,uint32(b)))
if hl!=1{goto ay
}
bJ= *_i64(a,uint32(b)+16)
bK=bJ+base.I64_extend_i32_u(de)
if uint64(bK)<uint64(bJ){goto ay
}
iI= *_i64(a,uint32(b)+8)
if uint64(bK)<=uint64(iI){goto dP
}
ay:hm=0
*_u8(a,uint32(b))=uint8(hm)
az:hn=int32(*_u8(a,uint32(b)))
if hn!=1{goto aA
}
bL= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bL){goto aA
}
ei=bL+4
iJ= *_i64(a,uint32(b)+8)
if uint64(ei)<=uint64(iJ){goto dQ
}
aA:ho=0
*_u8(a,uint32(b))=uint8(ho)
aB:ej=65535
if uint64(ej)<=uint64(i){goto dR
}
ek=i
dS:ao=base.I32_wrap_i64(ek)
hp=int32(*_u8(a,uint32(b)))
if hp!=1{goto aC
}
bM= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bM){goto aC
}
el=bM+2
iK= *_i64(a,uint32(b)+8)
if uint64(el)<=uint64(iK){goto dT
}
aC:hq=0
*_u8(a,uint32(b))=uint8(hq)
aD:hs=int32(*_u8(a,uint32(b)))
if hs!=1{goto aE
}
bN= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bN){goto aE
}
em=bN+2
iL= *_i64(a,uint32(b)+8)
if uint64(em)<=uint64(iL){goto dU
}
aE:ht=0
*_u8(a,uint32(b))=uint8(ht)
aF:if 4294967294<uint64(aa){goto dV
}
dl=base.I32_wrap_i64(aa)
dW:hv=int32(*_u8(a,uint32(b)))
if hv!=1{goto aG
}
bO= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bO){goto aG
}
en=bO+4
iM= *_i64(a,uint32(b)+8)
if uint64(en)<=uint64(iM){goto dX
}
aG:hw=0
*_u8(a,uint32(b))=uint8(hw)
aH:if 4294967294<uint64(F){goto dY
}
dn=base.I32_wrap_i64(F)
dZ:hx=int32(*_u8(a,uint32(b)))
if hx!=1{goto aI
}
bP= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(bP){goto aI
}
eo=bP+4
iN= *_i64(a,uint32(b)+8)
if uint64(eo)<=uint64(iN){goto d0
}
aI:hy=0
*_u8(a,uint32(b))=uint8(hy)
aJ:hz=int32(*_u8(a,uint32(l0)+40))
if hz!=0{goto d1
}
dp=32
d2:P= *_i32(a,uint32(l0+dp))
hA=int32(*_u8(a,uint32(l0)+24))
if hA&8!=0{a4=22
goto aK
}
dq=0
if P==dq{a4=dq
goto aK
}
hB=int32(*_u16(a,uint32(P)+4))
a4=hB
aK:dr=a4&65535
hC=int32(*_u8(a,uint32(b)))
if hC!=1{goto aL
}
bQ= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(bQ){goto aL
}
ep=bQ+2
iO= *_i64(a,uint32(b)+8)
if uint64(ep)<=uint64(iO){goto d3
}
aL:hD=0
*_u8(a,uint32(b))=uint8(hD)
aM:hF=int32(*_u8(a,uint32(b)))
if hF==0{goto d4
}
hI= *_i32(a,uint32(b)+4)
hJ=int32(*_u8(a,uint32(b)))
if hJ==1{goto d5
}
eq=0
d6:hK=Fn37437(m,l0,hI,eq)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
if b!=0{goto d7
}
d8:if hK<0{r=G
goto d
}
hO=int32(*_u8(a,uint32(l0)+24))
if hO&8!=0{goto d9
}
if P==0{goto aN
}
hV= *_i32(a,uint32(P))
iQ=int64(*_u16(a,uint32(P)+4))
hW=Fn37437(m,l0,hV,iQ)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
if hW<0{r=G
goto d
}
aN:r=aa
goto d
b8:cN=cM
goto b9
ca:d4=d3-1
if d4==0{goto F
}
aZ=aZ+16
d3=d4
goto b7
dw:O=l0+8
cO= *_i32(a,uint32(l0))
if cO==0{goto ea
}
cP=Fn37471(m,cO)
a=m.M
if O==0{goto aO
}
gM= *_i32(a,uint32(cP))
*_i32(a,uint32(O))=gM
gN= *_i32(a,uint32(cP)+4)
cQ=gN
eb: *_i32(a,uint32(O)+4)=cQ
aO:r=G
goto d
ea:if O==0{goto aO
}
*_i32(a,uint32(O))=18
cQ=0
goto eb
dx:a1=Fn38022(m,base.I32_wrap_i64(d5))
a=m.M
if a1==0{a2=cR
goto V
}
cS=Fn38022(m,24)
a=m.M
if cS!=0{v=cS
cU=a1
goto dy
}
Fn38023(m,a1)
a=m.M
b=0
goto dz
dA:a3=l0+8
if a3!=0{goto ec
}
ed:r=G
goto d
ec: *_i32(a,uint32(a3)+4)=0
*_i32(a,uint32(a3))=14
goto ed
dB:cW= *_i32(a,uint32(b)+4)
if cW==0{goto Y
}
*_i64(a,uint32(b)+16)=bu
base.MemoryCopy(m,cW+base.I32_wrap_i64(bt),int32(9844201),cV)
goto Y
dC:cX= *_i32(a,uint32(b)+4)
if cX==0{goto aa
}
*_i64(a,uint32(b)+16)=d6
*_i64(a,uint32(cX+base.I32_wrap_i64(bv)))=44
goto aa
dD:cY= *_i32(a,uint32(b)+4)
if cY==0{goto ac
}
*_i64(a,uint32(b)+16)=d7
cZ=cY+base.I32_wrap_i64(bw)
gW=0
*_u8(a,uint32(cZ)+1)=uint8(gW)
*_u8(a,uint32(cZ))=uint8(gT)
goto ac
dE:c0= *_i32(a,uint32(b)+4)
if c0==0{goto ae
}
*_i64(a,uint32(b)+16)=d8
c1=c0+base.I32_wrap_i64(bx)
g0=0
*_u8(a,uint32(c1)+1)=uint8(g0)
*_u8(a,uint32(c1))=uint8(gX)
goto ae
dF:c2= *_i32(a,uint32(b)+4)
if c2==0{goto ag
}
*_i64(a,uint32(b)+16)=d9
*_i32(a,uint32(c2+base.I32_wrap_i64(by)))=0
goto ag
dG:c3= *_i32(a,uint32(b)+4)
if c3==0{goto ai
}
*_i64(a,uint32(b)+16)=ea
*_i32(a,uint32(c3+base.I32_wrap_i64(bz)))=0
goto ai
dH:c4= *_i32(a,uint32(b)+4)
if c4==0{goto ak
}
*_i64(a,uint32(b)+16)=eb
*_i64(a,uint32(c4+base.I32_wrap_i64(bA)))=i
goto ak
dI:c5= *_i32(a,uint32(b)+4)
if c5==0{goto am
}
*_i64(a,uint32(b)+16)=ec
*_i64(a,uint32(c5+base.I32_wrap_i64(bB)))=i
goto am
dJ:c6= *_i32(a,uint32(b)+4)
if c6==0{goto ao
}
*_i64(a,uint32(b)+16)=ed
*_i64(a,uint32(c6+base.I32_wrap_i64(bC)))=aa
goto ao
dK:c7= *_i32(a,uint32(b)+4)
if c7==0{goto aq
}
*_i64(a,uint32(b)+16)=ee
*_i64(a,uint32(c7+base.I32_wrap_i64(bD)))=F
goto aq
dL:c9= *_i32(a,uint32(b)+4)
if c9==0{goto as
}
*_i64(a,uint32(b)+16)=bF
base.MemoryCopy(m,c9+base.I32_wrap_i64(bE),int32(9844196),c8)
goto as
dM:da= *_i32(a,uint32(b)+4)
if da==0{goto au
}
*_i64(a,uint32(b)+16)=ef
*_i32(a,uint32(da+base.I32_wrap_i64(bG)))=0
goto au
dN:db= *_i32(a,uint32(b)+4)
if db==0{goto aw
}
*_i64(a,uint32(b)+16)=eg
*_i64(a,uint32(db+base.I32_wrap_i64(bH)))=bs
goto aw
dO:dd= *_i32(a,uint32(b)+4)
if dd==0{goto t
}
*_i64(a,uint32(b)+16)=eh
*_i32(a,uint32(dd+base.I32_wrap_i64(bI)))=dc
goto t
dP:df= *_i32(a,uint32(b)+4)
if df==0{goto az
}
*_i64(a,uint32(b)+16)=bK
base.MemoryCopy(m,df+base.I32_wrap_i64(bJ),int32(9844206),de)
goto az
dQ:dg= *_i32(a,uint32(b)+4)
if dg==0{goto aB
}
*_i64(a,uint32(b)+16)=ei
*_i32(a,uint32(dg+base.I32_wrap_i64(bL)))=0
goto aB
dR:ek=ej
goto dS
dT:dh= *_i32(a,uint32(b)+4)
if dh==0{goto aD
}
*_i64(a,uint32(b)+16)=el
di=dh+base.I32_wrap_i64(bM)
hr=int32(uint32(ao)>>8)
*_u8(a,uint32(di)+1)=uint8(hr)
*_u8(a,uint32(di))=uint8(ao)
goto aD
dU:dj= *_i32(a,uint32(b)+4)
if dj==0{goto aF
}
*_i64(a,uint32(b)+16)=em
dk=dj+base.I32_wrap_i64(bN)
hu=int32(uint32(ao)>>8)
*_u8(a,uint32(dk)+1)=uint8(hu)
*_u8(a,uint32(dk))=uint8(ao)
goto aF
dV:dl= -1
goto dW
dX:dm= *_i32(a,uint32(b)+4)
if dm==0{goto aH
}
*_i64(a,uint32(b)+16)=en
*_i32(a,uint32(dm+base.I32_wrap_i64(bO)))=dl
goto aH
dY:dn= -1
goto dZ
d0:do= *_i32(a,uint32(b)+4)
if do==0{goto aJ
}
*_i64(a,uint32(b)+16)=eo
*_i32(a,uint32(do+base.I32_wrap_i64(bP)))=dn
goto aJ
d1:dp=36
goto d2
d3:ds= *_i32(a,uint32(b)+4)
if ds==0{goto aM
}
*_i64(a,uint32(b)+16)=ep
dt=ds+base.I32_wrap_i64(bQ)
hE=int32(uint32(dr)>>8)
*_u8(a,uint32(dt)+1)=uint8(hE)
*_u8(a,uint32(dt))=uint8(dr)
goto aM
d4:a5=l0+8
if a5!=0{goto ee
}
ef:if b!=0{goto eg
}
eh:r=G
goto d
ee: *_i32(a,uint32(a5)+4)=0
*_i32(a,uint32(a5))=20
goto ef
eg:hG=int32(*_u8(a,uint32(b)+1))
if hG==1{goto ei
}
ej:Fn38023(m,b)
a=m.M
goto eh
ei:hH= *_i32(a,uint32(b)+4)
Fn38023(m,hH)
a=m.M
goto ej
d5:iP= *_i64(a,uint32(b)+16)
eq=iP
goto d6
d7:hM=int32(*_u8(a,uint32(b)+1))
if hM==1{goto ek
}
el:Fn38023(m,b)
a=m.M
goto d8
ek:hN= *_i32(a,uint32(b)+4)
Fn38023(m,hN)
a=m.M
goto el
d9:hP= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n))=hP
hQ=Fn37958(m,n+16,23,9176240,n)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
du=n+16
hS=Fn37997(m,du)
a=m.M
hT=Fn37437(m,l0,du,base.I64_extend_i32_u(hS))
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
if 0<=hT{goto aN
}
r=G
goto d
cb:a7=o+12
if a7!=0{goto em
}
en:B= -1
goto h
em: *_i32(a,uint32(a7)+4)=0
*_i32(a,uint32(a7))=28
goto en
cc:a8=o+12
if a8!=0{goto eo
}
ep:B= -1
goto h
eo: *_i32(a,uint32(a8)+4)=0
*_i32(a,uint32(a8))=18
goto ep
cd:a9=o+12
if a9!=0{goto eq
}
er:B= -1
goto h
eq: *_i32(a,uint32(a9)+4)=0
*_i32(a,uint32(a9))=29
goto er
H:iS=Fn37455(m,o,0,0,9)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if!(iS<0){dw=0
*_i32(a,uint32(o)+36)=dw
B=dw
goto h
}
*_i32(a,uint32(o)+36)=2
B= -1
goto h
cf:if Q==0{goto I
}
*_i32(a,uint32(Q))=18
dz=0
goto cg
a4: *_i32(a,uint32(bb)+4)=0
*_i32(a,uint32(bb))=32
goto a5
}
func _f32(a unsafe.Pointer,x uint32)*float32{return(*float32)(unsafe.Add(a,x))}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
