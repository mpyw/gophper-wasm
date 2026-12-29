//go:build !arm64 && !amd64

package p72
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p71"
"math"
"unsafe"
)
func Fn3278(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,cn,co,cp,i,cq,aX,cr,aY,ar,cs,aZ,ct,cu,as,cv int32
var a0,cw,cx,a1,a2,a3,a4,a5,a6,cy,t,cz,at,o,cA,cB int32
var cC,cD,au,p,cE,cF,cG,cH,j,h,e,cI,g,cJ,a7,a8 int32
var a9,cK,av,r,aw,s,ax,ba,cL,bb,cM,bc,cN,cO,bd,cP int32
var be,c,cQ,bf,cR,cS,d,bg,cT,cU,cV,cW,cX,ay,cY,cZ int32
var c0,az,c1,c2,aA,c3,c4,bh,U,c5,bi,x,c6,c7,V,c8 int32
var bj,B,aB,bk,c9,da,aC,db,dc,aD,dd,de,bl,bm,bn,bo int32
var df,W,dg,dh,bp,di,dj,dk,dl,dm,dn,do,dp,dq,aE,C int32
var bq,X,dr,aF,ds,br,dt,du,bs,dv,Y,Z,dw,aG,dx,bt int32
var bu,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM int32
var dN,dO,dP,dQ,bv,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1 int32
var d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh int32
var ei,ej,ek,el,em,en,eo,ep,bw,bx,aH,aI,eq,er,by,es int32
var et,eu,ev,bz,ew,aa,bA,bB,ex,ey,ez,eA,eB,eC,eD,eE int32
var eF,eG,eH,eI,ab,k,eJ,eK,b,eL,n,bC,eM,eN,bD,eO int32
var bE,eP,aJ,eQ,eR,bF,ac,eS,bG,u,eT,eU,D,eV,bH,E int32
var bI,eW,bJ,eX,aK,eY,eZ,bK,ad,e0,bL,v,e1,e2,F,e3 int32
var bM,aL,bN,e4,e5,bO,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff int32
var fg,fh,fi,fj,fk,bP,G,q,fl,H,fm,fn,fo,aM,fp,aN int32
var fq,bQ,fr,bR,fs,ft,bS,ae,aO,af,fu,fv,fw,bT,fx,I int32
var ag,y,aP,fy,J,aQ,fz,K,bU,bV,L,bW,aR,fA,aS,fB int32
var fC,f,fD,fE,fF,bX,fG,bY,fH,aT,fI,fJ,bZ,ah,fK,b0 int32
var w,fL,fM,N,fN,b1,aU,fO,b2,ai,b3,fP,b4,fQ,fR,fS int32
var fT,b5,b6,fU,fV,fW,fX,b7,fY,fZ,f0,f1,f2,f3,f4,f5 int32
var f6,f7,f8,f9,ga,gb,gc,gd,ge,z,gf,gg,O,aj,gh,b8 int32
var gi,gj,aV,gk,aW,gl,gm,gn,gp,gq,gr,gs,gt,b9,gu,gv int32
var gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL int32
var gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,ca,ak,al,am int32
var an,ao,gY,gZ,g0,ap,P,l,aq,Q,g1,g2,g3,g4,cb,g5 int32
var g6,cc,g7,cd,g8,ce,cf,cg,g9,ha,hb,hc,hd,he,hf,ch int32
var hg,hh,hi,hj float64
var hk,hl,R,S,hm,ci,A,hn,ho,hp,hq,hr,cj,ck,hs,ht int64
var cl,cm int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cK,cT,cV,c7,di,dk,dm,dF,dH,ea,ec,ei,ek,eu,eA,eC
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eE,eG,eU,e2,fM,f0,f5,f7,ga,gd,gn,gw,gD,gF,gI,gN
_,_,_,_,_,_,_,_,_=gP,gS,gU,g2,g4,g6,ha,hc,he
T=0
cn=m.G0
co=m.G4
if cn-co<65536{goto z
}
cp=m.G0
i=cp-288
m.G0=i
cq= *_i32(a,uint32(l0)+28)
if cq!=2{goto A
}
aY= *_i32(a,uint32(l0)+16)
ar=l0+48
cs=int32(*_u8(a,uint32(l0)+56))
if cs&254==4{goto B
}
aZ=1
ct=Fn11530(m,ar,i+284,aZ)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct==0{a1=aZ
a2=ar
goto C
}
D:as=l0- -64
cv=int32(*_u8(a,uint32(l0)+72))
if cv&254==4{goto E
}
a0=2
cw=Fn11530(m,as,i+280,a0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw!=0{goto m
}
a1=a0
a2=as
C:a3=22
a4=a1
a5=a2
a6=9
F:Fn11503(m,a6,a4,0,a3,a5)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
ch=i
G:m.G0=ch+288
return
z:base.Wasm_trap_unreachable()
for{}
m:t=aY-16
Fn3105(m,t)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(i)+276)=0
at= *_i32(a,uint32(i)+284)
o=Fn32037(m,i+176)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=int32(*_u8(a,uint32(at)+8))
if cB==5{goto H
}
hk= *_i64(a,uint32(at))
Fn32052(m,o,hk)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
I:au= *_i32(a,uint32(i)+280)
p=Fn32037(m,i+80)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=int32(*_u8(a,uint32(au)+8))
if cF==5{goto J
}
hl= *_i64(a,uint32(au))
Fn32052(m,p,hl)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
K:j=i+4
h= *_i32(a,uint32(aY-8))
e=i+276
cI= *_i32(a,uint32(e))
if 0<cI{goto L
}
g=Fn34278(m,424)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if g==0{goto M
}
*_i32(a,uint32(g))=25842336
cK=Fn32068(m,g+4)
a=m.M
av=0
*_i32(a,uint32(g)+280)=av
*_u8(a,uint32(g)+148)=uint8(av)
*_i32(a,uint32(g)+144)=8
*_i32(a,uint32(g)+140)=g+152
*_u8(a,uint32(g)+136)=uint8(av)
*_i32(a,uint32(g))=25858084
r=g+288
R=0
*_i64(a,uint32(r)+8)=R
aw=0
*_u8(a,uint32(r)+4)=uint8(aw)
*_u16(a,uint32(r)+16)=uint16(aw)
*_i64(a,uint32(r)+24)=R
*_i64(a,uint32(r)+32)=R
*_i64(a,uint32(r)+40)=R
*_i64(a,uint32(r)+48)=R
*_u16(a,uint32(r)+56)=uint16(aw)
*_i32(a,uint32(r))=25855028
s=g+352
S=0
*_i64(a,uint32(s)+8)=S
ax=0
*_u8(a,uint32(s)+4)=uint8(ax)
*_u16(a,uint32(s)+16)=uint16(ax)
*_i64(a,uint32(s)+24)=S
*_i64(a,uint32(s)+32)=S
*_i64(a,uint32(s)+40)=S
*_i64(a,uint32(s)+48)=S
*_u16(a,uint32(s)+56)=uint16(ax)
*_i32(a,uint32(s))=25855028
*_i32(a,uint32(g)+416)=3
ba= *_i32(a,uint32(e))
if ba<=0{goto N
}
*_i32(a,uint32(j)+8)=ba
*_i32(a,uint32(j)+4)=0
*_i32(a,uint32(j))=25858052
ak=o
al=l1
am=i
an=p
ao=t
i:gY= *_i32(a,uint32(g))
gZ= *_i32(a,uint32(gY)+4)
m.T0[gZ].(func(*base.Module,int32))(m,g)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
ap=ak
P=al
l=am
aq=an
Q=ao
j:Fn32255(m,l+16,l+4,l+276)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2=Fn32625(m,l+4)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
g4=27981296
cb=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
g5=1
*(*uint8)(unsafe.Add(a,_consts[0]))=uint8(g5)
g6=27981288
cm= *(*int64)(unsafe.Add(a,_consts[1]))
*(*int64)(unsafe.Add(a,_consts[1]))=0
cc= *_i32(a,uint32(l)+276)
if 0<cc{goto O
}
cd=Fn3116(m,l+16,l+276)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if cd!=0{goto P
}
ce= *_i32(a,uint32(l)+276)
if ce<=0{goto Q
}
cg=ce
R:Fn3102(m,Q,cg,9370394)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
S: *(*int64)(unsafe.Add(a,_consts[1]))=cm
*(*uint8)(unsafe.Add(a,_consts[0]))=uint8(cb)
T:ha=Fn35521(m,l+16)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
hc=Fn32044(m,aq)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
he=Fn32044(m,ap)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
ch=l
goto G
A:aX=2
Fn11502(m,aX,aX)
a=m.M
cr=m.ExcPending
if cr==0{a3=T
a4=T
a5=T
a6=1
goto F
}
a:return
B: *_i32(a,uint32(i)+284)=ar
goto D
E: *_i32(a,uint32(i)+280)=as
goto m
H:hg= *_f64(a,uint32(at))
Fn32050(m,o,hg)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto I
J:hh= *_f64(a,uint32(au))
Fn32050(m,p,hh)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto K
L: *_i64(a,uint32(j)+4)=4294967296
*_i32(a,uint32(j))=25858052
ap=o
P=l1
l=i
aq=p
Q=t
goto j
M:a7= *_i32(a,uint32(e))
if a7<=0{goto U
}
a9=a7
V: *_i32(a,uint32(j)+8)=a9
*_i32(a,uint32(j)+4)=0
*_i32(a,uint32(j))=25858052
ap=o
P=l1
l=i
aq=p
Q=t
goto j
U:a8=7
*_i32(a,uint32(e))=a8
a9=a8
goto V
N:Fn32057(m,o,r,e)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
bb= *_i32(a,uint32(e))
if 0<bb{goto W
}
Fn32057(m,p,g+352,e)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
bc= *_i32(a,uint32(e))
if 0<bc{goto X
}
cN=Fn32043(m,o,p)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
bd=0
cP= *_i32(a,uint32(e))
if bd<cP{ab=bd
goto c
}
be= *_i32(a,uint32(h)+520)
if be!=0{ab=be
goto c
}
c=Fn34278(m,1536)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if c==0{goto Y
}
cS=m.G0
d=cS-448
m.G0=d
bg=8
cT=Fn32492(m,c+bg,h+bg,e)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn32492(m,c+472,h+240,e)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX=int32(*_u8(a,uint32(h)+472))
*_u8(a,uint32(c)+936)=uint8(cX)
hm= *_i64(a,uint32(h)+476)
*_i64(a,uint32(c)+940)=hm
ay=c+952
cY=0
*_u16(a,uint32(ay)+6)=uint16(cY)
cZ=34
*_u16(a,uint32(ay)+4)=uint16(cZ)
*_i32(a,uint32(ay))=26254004
c0=2
*_u16(a,uint32(c)+1056)=uint16(c0)
*_i32(a,uint32(c)+1052)=26254004
az=0
*_i32(a,uint32(c)+1048)=az
*_u8(a,uint32(c)+1044)=uint8(az)
c1=65533
*_u16(a,uint32(c)+1032)=uint16(c1)
*_i32(a,uint32(c)+1024)=25855404
*_i32(a,uint32(c)+1016)=az
Fn35503(m,c+1052)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aA=0
*_u8(a,uint32(c)+1180)=uint8(aA)
*_i32(a,uint32(c)+1160)= -2
c3=1
*_u8(a,uint32(c)+1156)=uint8(c3)
*_i32(a,uint32(c)+1144)=aA
ci=0
*_i64(a,uint32(c)+1116)=ci
*_i32(a,uint32(c)+1208)=aA
c4=65535
*_u16(a,uint32(c)+1172)=uint16(c4)
bh=c+1216
*_i64(a,uint32(bh)+4)=ci
*_i32(a,uint32(bh))=25859152
U=0
*_i32(a,uint32(c)+1256)=U
*_i64(a,uint32(c)+1248)=0
*_i32(a,uint32(c)+1244)=25857888
c5=1
*_u8(a,uint32(c)+1240)=uint8(c5)
bi=25856312
*_i32(a,uint32(c)+1236)=bi
*_u8(a,uint32(c)+1232)=uint8(U)
*_i32(a,uint32(c)+1228)=bi
x=c+1264
*_i32(a,uint32(x)+80)=U
*_i64(a,uint32(x)+72)= -4294967296
*_u16(a,uint32(x)+68)=uint16(U)
c6=2
*_u16(a,uint32(x)+8)=uint16(c6)
*_i32(a,uint32(x)+4)=26254004
*_i32(a,uint32(x))=25857368
c7=Fn32571(m,c+1348)
a=m.M
V=c+1360
c8=17
*_u8(a,uint32(V)+10)=uint8(c8)
bj=0
*_u16(a,uint32(V)+8)=uint16(bj)
*_i32(a,uint32(V)+4)=bj
*_i32(a,uint32(V))=25849780
A=0
*_i64(a,uint32(c)+1432)=A
B=0
*_u8(a,uint32(c)+1424)=uint8(B)
*_i64(a,uint32(c)+1416)=4294967295
*_i32(a,uint32(c)+1408)=B
*_u8(a,uint32(c)+1384)=uint8(B)
*_i32(a,uint32(c)+1380)=2
*_i32(a,uint32(c)+1376)=c+1392
*_i64(a,uint32(c)+1440)=A
*_i64(a,uint32(c)+1448)=A
*_i64(a,uint32(c)+1456)=A
*_i64(a,uint32(c)+1464)=A
*_i64(a,uint32(c)+1472)=A
*_i32(a,uint32(c)+1528)=B
*_u8(a,uint32(c)+1488)=uint8(B)
*_i32(a,uint32(c)+1484)=3
aB=c+1492
*_i32(a,uint32(c)+1480)=aB
bk=c+180
c9=int32(*_u8(a,uint32(c)+936))
if c9!=0{goto n
}
da=Fn37990(m,bk,c+644)
a=m.M
if da==0{goto n
}
*_i32(a,uint32(e))=1
Z:m.G0=d+448
bz=0
ew= *_i32(a,uint32(e))
if bz<ew{bB=bz
goto o
}
aa= *_i32(a,uint32(h)+520)
if aa!=0{goto aa
}
bA=c
ab: *_i32(a,uint32(h)+520)=bA
if aa!=0{bB=aa
goto o
}
k=c
p:eJ= *_i32(a,uint32(e))
if 0<eJ{goto k
}
if k==0{goto ac
}
eK=m.G0
b=eK-944
m.G0=b
eL= *_i32(a,uint32(e))
if eL<=0{goto ad
}
ae:m.G0=b+944
gW= *_i32(a,uint32(e))
if 0<gW{goto k
}
Fn32081(m,g+4,e)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
k: *_i32(a,uint32(j))=25858052
ca= *_i32(a,uint32(e))
if ca<=0{goto af
}
*_i32(a,uint32(j)+8)=ca
*_i32(a,uint32(j)+4)=0
ak=o
al=l1
am=i
an=p
ao=t
goto i
W: *_i32(a,uint32(j)+8)=bb
*_i32(a,uint32(j)+4)=0
*_i32(a,uint32(j))=25858052
ak=o
al=l1
am=i
an=p
ao=t
goto i
X: *_i32(a,uint32(j)+8)=bc
*_i32(a,uint32(j)+4)=0
*_i32(a,uint32(j))=25858052
ak=o
al=l1
am=i
an=p
ao=t
goto i
c:k=ab
goto p
Y:bf=0
cR= *_i32(a,uint32(e))
if bf<cR{ab=bf
goto c
}
*_i32(a,uint32(e))=7
k=0
goto p
n:aC=d+244
db=0
*_u16(a,uint32(aC)+6)=uint16(db)
dc=34
*_u16(a,uint32(aC)+4)=uint16(dc)
*_i32(a,uint32(aC))=26254004
aD=h+484
dd=int32(*_u8(a,uint32(aD)+4))
switch dd{case 0:bn=9844351
goto q
case 1:goto ag
case 2:goto ah
default:}
base.Wasm_trap_unreachable()
for{}
r:df= *_i32(a,uint32(e))
if 0<df{goto d
}
W=Fn35658(m,0,bo,e)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(e))
if dh<=0{goto ai
}
aj:if W!=0{goto ak
}
al:dN= *_i32(a,uint32(e))
if 0<dN{goto d
}
Fn33565(m,c+948,d+240)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=int32(*_u8(a,uint32(c)+936))
if dP!=1{goto s
}
dQ= *_i32(a,uint32(c)+944)
bv=1
if uint32(bv)<uint32(dQ-bv){goto s
}
dR= *_i32(a,uint32(h)+20)
*_i32(a,uint32(d)+28)=dR
ho= *_i64(a,uint32(h)+12)
*_i64(a,uint32(d)+20)=ho
dS=Fn32289(m,d+32,h+24)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=Fn32289(m,d+44,h+36)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
base.MemoryCopy(m,d+56,h+48,int32(69))
dW=Fn32714(m,d+128,h+120)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
hp= *_i64(a,uint32(h)+136)
*_i64(a,uint32(d)+144)=hp
hq= *_i64(a,uint32(h)+128)
*_i64(a,uint32(d)+136)=hq
dY=Fn32603(m,d+152,h+144)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0=Fn32720(m,d+164,h+156)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2=Fn32720(m,d+176,h+168)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(h)+188)
*_i32(a,uint32(d)+196)=d4
hr= *_i64(a,uint32(h)+180)
*_i64(a,uint32(d)+188)=hr
d5=Fn34402(m,d+200,h+192)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
d7=1
*_u8(a,uint32(d)+144)=uint8(d7)
d8=Fn32446(m,c+1016)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=Fn32492(m,d8,d+16,e)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=Fn34397(m,d5)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
Fn32724(m,d2)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
Fn32724(m,d0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn32607(m,dY)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
Fn32717(m,dW)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=Fn32298(m,dU)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn32298(m,dS)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
s:Fn32959(m,d+16,aD,e)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en=int32(*_u8(a,uint32(c)+1488))
if en!=0{goto am
}
an:bw= *_i32(a,uint32(d)+20)
*_i32(a,uint32(c)+1484)=bw
bx=int32(*_u8(a,uint32(d)+24))
*_u8(a,uint32(c)+1488)=uint8(bx)
aH= *_i32(a,uint32(d)+16)
aI=d+28
if aH!=aI{goto ao
}
*_i32(a,uint32(c)+1480)=aB
by=bw*12
if by!=0{goto ap
}
aq:es= *_i32(a,uint32(d)+64)
*_i32(a,uint32(c)+1528)=es
if bx&255==0{goto d
}
Fn34280(m,aH)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
d:eu=Fn34827(m,d+240)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto Z
q:bo=bn
goto r
ag:bn=h+503
goto q
ah:de= *_i32(a,uint32(aD)+28)
bl= *_i32(a,uint32(de)+4)
if bl!=0{goto ar
}
bm=9844351
as:bo=bm
goto r
ar:bm=bl
goto as
ai: *_i32(a,uint32(d)+368)=25866012
*_i32(a,uint32(d)+372)=d+240
bp=0
*_i32(a,uint32(d)+364)=bp
*_i32(a,uint32(d)+316)=40
*_i32(a,uint32(d)+312)=d+321
*_u16(a,uint32(d)+320)=uint16(bp)
di=Fn34270(m,d+312,9437044,-1,e)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk=Fn34270(m,d+312,bk,-1,e)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm=Fn34270(m,d+312,8560880,-1,e)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *_i32(a,uint32(e))
if 0<do{goto l
}
*_i32(a,uint32(d)+308)=0
dp= *_i32(a,uint32(d)+312)
Fn35664(m,W,dp,d+368,d+308)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aE= *_i32(a,uint32(d)+308)
if aE<=0{goto t
}
if aE==2{goto t
}
*_i32(a,uint32(e))=aE
l:dJ=int32(*_u8(a,uint32(d)+320))
if dJ!=0{goto at
}
au:goto aj
t:C= *_i32(a,uint32(d)+372)
bq=int32(*_u16(a,uint32(C)+8))
X=base.I32_extend16_s(bq)
if bq&17!=0{aF=T
goto u
}
if X&2!=0{goto av
}
dr= *_i32(a,uint32(C)+20)
aF=dr
u:ds= *_i32(a,uint32(C)+12)
if X<0{goto aw
}
br=X>>5
ax:if br!=0{goto ay
}
az:Fn35664(m,W,8560861,d+368,e)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bs= *_i32(a,uint32(d)+372)
dv=int32(*_u16(a,uint32(bs)+8))
Y=dv
Z=bs
aA:if Y&17!=0{aG=0
goto v
}
if Y&2!=0{aG=Z+10
goto v
}
dw= *_i32(a,uint32(Z)+20)
aG=dw
v:dx= *_i32(a,uint32(Z)+12)
bt=base.I32_extend16_s(Y)
if bt<0{goto aB
}
bu=bt>>5
aC:if bu!=0{goto aD
}
aE: *_i32(a,uint32(d)+444)=7
*_i32(a,uint32(d)+440)=25866078
dz=2
*_u16(a,uint32(d)+380)=uint16(dz)
*_i32(a,uint32(d)+376)=26254004
hn= *_i64(a,uint32(d)+440)
*_i64(a,uint32(d)+8)=hn
Fn35561(m,d+376,d+8)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB=2
*_u16(a,uint32(d)+24)=uint16(dB)
*_i32(a,uint32(d)+20)=26254004
Fn34828(m,d+16,d+376,0,2147483647,e)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(d)+372)
Fn33565(m,dD,d+16)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
dF=Fn34827(m,d+16)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH=Fn35521(m,d+376)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto l
av:aF=C+10
goto u
aw:br=ds
goto ax
ay:dt=int32(*_u16(a,uint32(aF)))
if dt!=0{Y=X
Z=C
goto aA
}
goto az
aB:bu=dx
goto aC
aD:dy=int32(*_u16(a,uint32(aG)))
if dy!=0{goto l
}
goto aE
at:dK= *_i32(a,uint32(d)+312)
Fn34280(m,dK)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto au
ak:Fn35641(m,W)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto al
am:eo= *_i32(a,uint32(c)+1480)
Fn34280(m,eo)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
goto an
ao: *_i32(a,uint32(c)+1480)=aH
eq= *_i32(a,uint32(d)+64)
*_i32(a,uint32(c)+1528)=eq
er=0
*_u8(a,uint32(d)+24)=uint8(er)
*_i32(a,uint32(d)+20)=3
*_i32(a,uint32(d)+16)=aI
goto d
ap:base.MemoryCopy(m,aB,aI,by)
goto aq
o:ex=int32(*_u8(a,uint32(c)+1488))
if ex!=0{goto aF
}
aG:eA=Fn32446(m,c+1016)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC=Fn34827(m,c+948)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=Fn32446(m,c+472)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG=Fn32446(m,c+8)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
Fn33742(m,c)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
ab=bB
goto c
aa:bA=aa
goto ab
aF:ey= *_i32(a,uint32(c)+1480)
Fn34280(m,ey)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto aG
ac: *_i32(a,uint32(e))=5
goto k
ad:n=g+288
bC=Fn32395(m,b+880,n)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=2
*_u16(a,uint32(b)+504)=uint16(eN)
*_i32(a,uint32(b)+500)=26254004
bD=0
*_i32(a,uint32(b)+496)=bD
*_u8(a,uint32(b)+492)=uint8(bD)
eO=65533
*_u16(a,uint32(b)+480)=uint16(eO)
*_i32(a,uint32(b)+472)=25855404
bE=b+500
Fn35503(m,bE)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
aJ=0
*_u8(a,uint32(b)+628)=uint8(aJ)
*_i32(a,uint32(b)+608)= -2
eQ=1
*_u8(a,uint32(b)+604)=uint8(eQ)
*_i32(a,uint32(b)+592)=aJ
cj=0
*_i64(a,uint32(b)+564)=cj
*_i32(a,uint32(b)+656)=aJ
eR=65535
*_u16(a,uint32(b)+620)=uint16(eR)
bF=b+664
*_i64(a,uint32(bF)+4)=cj
*_i32(a,uint32(bF))=25859152
ac=0
*_i32(a,uint32(b)+704)=ac
*_i64(a,uint32(b)+696)=0
*_i32(a,uint32(b)+692)=25857888
eS=1
*_u8(a,uint32(b)+688)=uint8(eS)
bG=25856312
*_i32(a,uint32(b)+684)=bG
*_u8(a,uint32(b)+680)=uint8(ac)
*_i32(a,uint32(b)+676)=bG
u=b+712
*_i32(a,uint32(u)+80)=ac
*_i64(a,uint32(u)+72)= -4294967296
*_u16(a,uint32(u)+68)=uint16(ac)
eT=2
*_u16(a,uint32(u)+8)=uint16(eT)
*_i32(a,uint32(u)+4)=26254004
*_i32(a,uint32(u))=25857368
eU=Fn32571(m,b+796)
a=m.M
D=b+808
eV=17
*_u8(a,uint32(D)+10)=uint8(eV)
bH=0
*_u16(a,uint32(D)+8)=uint16(bH)
*_i32(a,uint32(D)+4)=bH
*_i32(a,uint32(D))=25849780
E=0
*_u8(a,uint32(b)+872)=uint8(E)
*_i64(a,uint32(b)+864)=4294967295
*_i32(a,uint32(b)+856)=E
*_u8(a,uint32(b)+832)=uint8(E)
bI=2
*_i32(a,uint32(b)+828)=bI
*_i32(a,uint32(b)+824)=b+840
*_u16(a,uint32(b)+96)=uint16(bI)
*_i32(a,uint32(b)+92)=26254004
*_i32(a,uint32(b)+88)=E
*_u8(a,uint32(b)+84)=uint8(E)
eW=65533
*_u16(a,uint32(b)+72)=uint16(eW)
*_i32(a,uint32(b)+64)=25855404
bJ=b+92
Fn35503(m,bJ)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
aK=0
*_u8(a,uint32(b)+220)=uint8(aK)
*_i32(a,uint32(b)+200)= -2
eY=1
*_u8(a,uint32(b)+196)=uint8(eY)
*_i32(a,uint32(b)+184)=aK
ck=0
*_i64(a,uint32(b)+156)=ck
*_i32(a,uint32(b)+248)=aK
eZ=65535
*_u16(a,uint32(b)+212)=uint16(eZ)
bK=b+256
*_i64(a,uint32(bK)+4)=ck
*_i32(a,uint32(bK))=25859152
ad=0
*_i32(a,uint32(b)+296)=ad
*_i64(a,uint32(b)+288)=0
*_i32(a,uint32(b)+284)=25857888
e0=1
*_u8(a,uint32(b)+280)=uint8(e0)
bL=25856312
*_i32(a,uint32(b)+276)=bL
*_u8(a,uint32(b)+272)=uint8(ad)
*_i32(a,uint32(b)+268)=bL
v=b+304
*_i32(a,uint32(v)+80)=ad
*_i64(a,uint32(v)+72)= -4294967296
*_u16(a,uint32(v)+68)=uint16(ad)
e1=2
*_u16(a,uint32(v)+8)=uint16(e1)
*_i32(a,uint32(v)+4)=26254004
*_i32(a,uint32(v))=25857368
e2=Fn32571(m,b+388)
a=m.M
F=b+400
e3=17
*_u8(a,uint32(F)+10)=uint8(e3)
bM=0
*_u16(a,uint32(F)+8)=uint16(bM)
*_i32(a,uint32(F)+4)=bM
*_i32(a,uint32(F))=25849780
aL=0
*_u8(a,uint32(b)+464)=uint8(aL)
*_i64(a,uint32(b)+456)=4294967295
*_i32(a,uint32(b)+448)=aL
*_u8(a,uint32(b)+424)=uint8(aL)
*_i32(a,uint32(b)+420)=2
*_i32(a,uint32(b)+416)=b+432
bN=k+8
Fn32495(m,bN,n,b+472,e)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5=int32(*_u8(a,uint32(k)+936))
if e5!=0{goto aH
}
bO=k+472
aI:Fn32495(m,bO,g+352,b- -64,e)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7= *_i32(a,uint32(e))
if 0<e7{goto e
}
e8= *_i32(a,uint32(b)+660)
e9= *_i32(a,uint32(b)+252)
fa=Fn32573(m,e8,e9)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa==0{goto w
}
fc= *_i32(a,uint32(b)+656)
fd= *_i32(a,uint32(b)+248)
fe=Fn32573(m,fc,fd)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe==0{goto w
}
fg= *_i32(a,uint32(b)+652)
fh= *_i32(a,uint32(b)+244)
fi=Fn32573(m,fg,fh)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi!=0{goto aJ
}
w:Fn32901(m,k,g,b+472,b- -64,e)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
*_i32(a,uint32(g)+416)=2
e: *_i32(a,uint32(b)+64)=25855404
gA=int32(*_u8(a,uint32(b)+424))
if gA!=0{goto aK
}
aL:gD=Fn32298(m,F)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
*_i32(a,uint32(v))=25857368
gF=Fn35521(m,b+308)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
*_i32(a,uint32(b)+284)=25857888
Fn32607(m,b+288)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI=Fn35521(m,bJ)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
*_i32(a,uint32(b)+472)=25855404
gK=int32(*_u8(a,uint32(b)+832))
if gK!=0{goto aM
}
aN:gN=Fn32298(m,D)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
*_i32(a,uint32(u))=25857368
gP=Fn35521(m,b+716)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
*_i32(a,uint32(b)+692)=25857888
Fn32607(m,b+696)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
gS=Fn35521(m,bE)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU=Fn32393(m,bC)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
goto ae
aH:bO=bN
goto aI
aJ:if cN!=0{goto aO
}
G= *_i32(a,uint32(n)+8)
q=g+352
fl= *_i32(a,uint32(q)+8)
if G!=fl{goto b
}
H= *_i32(a,uint32(n)+12)
fm= *_i32(a,uint32(q)+12)
if H!=fm{goto b
}
fn=int32(*_u8(a,uint32(n)+16))
fo=int32(*_u8(a,uint32(q)+16))
if fn!=fo{goto b
}
aM= *_i32(a,uint32(n)+36)
fp= *_i32(a,uint32(q)+36)
if aM!=fp{goto b
}
aN= *_i32(a,uint32(n)+40)
fq= *_i32(a,uint32(q)+40)
if aN!=fq{goto b
}
bQ=int32(*_u8(a,uint32(n)+17))
fr=int32(*_u8(a,uint32(q)+17))
if bQ!=fr{goto b
}
bR=1
if H==0{L=bR
goto f
}
if bQ!=0{goto aP
}
bS=G+H
if bS<aM{goto aQ
}
ae=bS
aR:if aN<G{goto aS
}
aO=G
aT:if ae<=aO{L=bR
goto f
}
af=G^ -1
fu= *_i32(a,uint32(n)+48)
fv= *_i32(a,uint32(q)+48)
hs= *_i64(a,uint32(q)+48)
ht= *_i64(a,uint32(n)+48)
fw=int32(*_u8(a,uint32(n)+56))
bT=1
fx=int32(*_u8(a,uint32(q)+56))
I=ae
ag=(ae+af)<<2
aU:y=I+af
if fw&bT!=0{goto aV
}
if 15<uint32(y){J=0
goto g
}
J=base.I32_wrap_i64(int64(uint64(ht)>>(uint(base.I64_extend_i32_u(ag))%64)))&15
g:if fx&bT!=0{goto aW
}
if 15<uint32(y){K=0
goto h
}
K=base.I32_wrap_i64(int64(uint64(hs)>>(uint(base.I64_extend_i32_u(ag))%64)))&15
h:if J&255!=K{goto b
}
bU=1
bV=I-bU
if aO<bV{I=bV
ag=ag-4
goto aU
}
L=bU
f:bW=L
aX:if bW!=0{goto aY
}
*_i32(a,uint32(g)+416)=2
aR=32
x:fA=int32(*_u8(a,uint32(k)+944))
switch aR|fA{case 0,1,16:goto aZ
case 2,17,18:goto a0
case 3,19,32,33,34,35:goto a1
default:}
base.Wasm_trap_unreachable()
for{}
aO:bP=0
*_i32(a,uint32(g)+416)=bP
aR=bP
goto x
b:L=0
goto f
aP:hi= *_f64(a,uint32(n)+24)
hj= *_f64(a,uint32(q)+24)
if base.F64_ne(hi,hj)!=0{L=0
goto f
}
fs= *_i32(a,uint32(n)+32)
ft= *_i32(a,uint32(q)+32)
bW=base.B2i32(fs==ft)
goto aX
aQ:ae=aM
goto aR
aS:aO=aN
goto aT
aV:aP=0
if y<aP{J=aP
goto g
}
if H<=y{J=aP
goto g
}
fy=int32(*_u8(a,uint32(I+(af+fu))))
J=fy
goto g
aW:aQ=0
if y<aQ{K=aQ
goto h
}
if H<=y{K=aQ
goto h
}
fz=int32(*_u8(a,uint32(I+(fv+af))))
K=fz
goto h
aY: *_i32(a,uint32(g)+416)=1
aR=16
goto x
a1:Fn32901(m,k,g,b+472,b- -64,e)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
goto e
aZ:z=b+472
gf= *_i32(a,uint32(e))
if gf<=0{goto a2
}
a3:goto e
a0:aS=Fn32395(m,b,bC)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
fC=m.G0
f=fC-416
m.G0=f
fD= *_i32(a,uint32(e))
if 0<fD{goto y
}
fE=int32(*_u8(a,uint32(k)+936))
if fE==1{goto a4
}
Fn32901(m,k,g,b+472,b- -64,e)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
y:m.G0=f+416
gd=Fn32393(m,aS)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto e
a4:fF=2
*_u16(a,uint32(f)+40)=uint16(fF)
bX=0
*_i32(a,uint32(f)+32)=bX
*_u8(a,uint32(f)+28)=uint8(bX)
fG=65533
*_u16(a,uint32(f)+16)=uint16(fG)
*_i32(a,uint32(f)+8)=25855404
*_i32(a,uint32(f)+36)=26254004
bY=f+36
Fn35503(m,bY)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
aT=0
*_u8(a,uint32(f)+164)=uint8(aT)
*_i32(a,uint32(f)+144)= -2
fI=1
*_u8(a,uint32(f)+140)=uint8(fI)
*_i32(a,uint32(f)+128)=aT
cl=0
*_i64(a,uint32(f)+100)=cl
*_i32(a,uint32(f)+192)=aT
fJ=65535
*_u16(a,uint32(f)+156)=uint16(fJ)
bZ=f+200
*_i64(a,uint32(bZ)+4)=cl
*_i32(a,uint32(bZ))=25859152
ah=0
*_i32(a,uint32(f)+240)=ah
*_i64(a,uint32(f)+232)=0
*_i32(a,uint32(f)+228)=25857888
fK=1
*_u8(a,uint32(f)+224)=uint8(fK)
b0=25856312
*_i32(a,uint32(f)+220)=b0
*_u8(a,uint32(f)+216)=uint8(ah)
*_i32(a,uint32(f)+212)=b0
w=f+248
*_i32(a,uint32(w)+80)=ah
*_i64(a,uint32(w)+72)= -4294967296
*_u16(a,uint32(w)+68)=uint16(ah)
fL=2
*_u16(a,uint32(w)+8)=uint16(fL)
*_i32(a,uint32(w)+4)=26254004
*_i32(a,uint32(w))=25857368
fM=Fn32571(m,f+332)
a=m.M
N=f+344
fN=17
*_u8(a,uint32(N)+10)=uint8(fN)
b1=0
*_u16(a,uint32(N)+8)=uint16(b1)
*_i32(a,uint32(N)+4)=b1
*_i32(a,uint32(N))=25849780
aU=0
*_u8(a,uint32(f)+408)=uint8(aU)
*_i64(a,uint32(f)+400)=4294967295
*_i32(a,uint32(f)+392)=aU
*_u8(a,uint32(f)+368)=uint8(aU)
*_i32(a,uint32(f)+364)=2
*_i32(a,uint32(f)+360)=f+376
Fn32495(m,k+1016,aS,f+8,e)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
b2=4
ai=g+b2
b3=Fn32494(m,f+8|b2,aS,ai,0,e)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
b4= *_i32(a,uint32(f)+196)
fQ= *_i32(a,uint32(b4))
fR= *_i32(a,uint32(fQ)+8)
fS=m.T0[fR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b4,ai,0,b3,e)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
b5= *_i32(a,uint32(f)+192)
b6=b3+fS
fU= *_i32(a,uint32(b5))
fV= *_i32(a,uint32(fU)+8)
fW=m.T0[fV].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b5,ai,0,b6,e)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
b7= *_i32(a,uint32(f)+188)
fY= *_i32(a,uint32(b7))
fZ= *_i32(a,uint32(fY)+8)
f0=m.T0[fZ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b7,ai,0,b6+fW,e)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
*_i32(a,uint32(f)+8)=25855404
f2=int32(*_u8(a,uint32(f)+368))
if f2!=0{goto a5
}
a6:f5=Fn32298(m,N)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
*_i32(a,uint32(w))=25857368
f7=Fn35521(m,f+252)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
*_i32(a,uint32(f)+228)=25857888
Fn32607(m,f+232)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ga=Fn35521(m,bY)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto y
a5:f3= *_i32(a,uint32(f)+360)
Fn34280(m,f3)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
goto a6
a2:gg=int32(*_u8(a,uint32(k)+936))
if gg==1{goto a7
}
Fn32901(m,k,g,z,b- -64,e)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
a8:goto a3
a7:O=g+4
aj=Fn32494(m,b+476,g+288,O,0,e)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
b8= *_i32(a,uint32(z)+188)
gi= *_i32(a,uint32(b8))
gj= *_i32(a,uint32(gi)+8)
aV=m.T0[gj].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b8,O,0,aj,e)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
aW= *_i32(a,uint32(z)+184)
gl= *_i32(a,uint32(z)+136)
if 0<gl{goto a9
}
gq= *_i32(a,uint32(aW))
gr= *_i32(a,uint32(gq)+8)
gs=m.T0[gr].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aW,O,0,aV+aj,e)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
b9= *_i32(a,uint32(z)+180)
gu= *_i32(a,uint32(b9))
gv= *_i32(a,uint32(gu)+8)
gw=m.T0[gv].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b9,O,0,gs+aV+aj,e)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
ba:goto a8
a9:gm= *_i32(a,uint32(z)+180)
gn=Fn32629(m,b+608,aW,gm,O,aV+aj,e)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
goto ba
aK:gB= *_i32(a,uint32(b)+416)
Fn34280(m,gB)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
goto aL
aM:gL= *_i32(a,uint32(b)+824)
Fn34280(m,gL)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
goto aN
af: *_i32(a,uint32(j)+8)=0
*_i32(a,uint32(j)+4)=g
ap=o
P=l1
l=i
aq=p
Q=t
goto j
P: *(*int64)(unsafe.Add(a,_consts[1]))=cm
*(*uint8)(unsafe.Add(a,_consts[0]))=uint8(cb)
*_i32(a,uint32(P)+8)=262
*_i32(a,uint32(P))=cd
goto T
O:Fn3102(m,Q,cc,8960686)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
goto S
Q:cf=1
*_i32(a,uint32(l)+276)=cf
cg=cf
goto R
}
func Fn3674(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f5,bk,f6,aN,f7,cT,cU,f8,f9,c,aO,b,v,D,aP,cV int32
var bl,ga,aQ,aR,bm,bn,bo,cW,cX,gb,gc,gd,cY,ge,bp,cZ int32
var c0,c1,c2,gf,bq,c3,gg,gh,gi,br,gj,e,E,V,c4,gk int32
var gl,c5,W,gm,w,bs,gn,c6,bt,c7,aS,aT,c8,gp,gq,c9 int32
var bu,da,bv,d,db,gr,X,gs,gt,dc,gu,gv,dd,de,gw,aU int32
var gx,gy,bw,gz,aV,gA,Y,gB,gC,df,gD,Z,gE,bx,dg,by int32
var gF,x,dh,gG,gH,aW,gI,di,dj,gJ,gK,gL,gM,dk,gN,gO int32
var p,gP,gQ,gR,gS,gT,aX,bz,bA,bB,dl,dm,gU,gV,gW,dn int32
var gX,bC,do,dp,dq,dr,gY,bD,ds,gZ,g0,aa,g1,g2,dt,g3 int32
var q,g4,g5,bE,du,bF,g6,aY,g7,dv,g8,g9,ha,hb,dw,hc int32
var hd,dx,y,he,hf,hg,dy,hh,dz,hi,dA,dB,hj,aZ,bG,bH int32
var bI,dC,dD,hk,hl,hm,dE,hn,bJ,dF,dG,dH,dI,ho,bK,dJ int32
var hp,k,hq,hr,ab,hs,ht,dK,hu,dL,hv,bL,bM,bN,bO,dM int32
var dN,hw,hx,hy,dO,hz,bP,dP,dQ,dR,dS,hA,bQ,dT,hB,f int32
var hC,hD,z,ac,hE,a0,hF,dU,ad,bR,ae,dV,hG,hH,dW,hI int32
var dX,hJ,dY,dZ,a1,hK,d0,bS,F,bT,hL,hM,af,hN,hO,bU int32
var hP,d1,d2,hQ,hR,hS,hT,hU,hV,bV,hW,d3,d4,hX,bW,d5 int32
var hY,hZ,h0,a2,h1,h2,h3,a3,h4,h5,h6,a4,h7,ag,h8,h9 int32
var d6,ia,ah,ib,ic,a5,id,ie,d7,ig,A,bX,ih,d8,bY,d9 int32
var a6,a7,ea,ii,ij,eb,bZ,ec,b0,G,ik,il,H,im,a8,ed int32
var in,ai,io,ip,ee,iq,aj,ir,I,ef,ak,b1,a9,h,eg,is int32
var it,r,iu,eh,al,iv,iw,ei,ix,iy,iz,iA,ej,iB,iC,iD int32
var iE,iF,iG,J,iH,iI,i,iJ,iK,iL,iM,iN,iO,ek,iP,l int32
var s,g,ba,b2,b3,b4,el,em,iQ,iR,iS,en,iT,b5,eo,ep int32
var eq,er,iU,b6,es,iV,et,eu,b7,iW,t,ev,u,iX,ew,bb int32
var iY,bc,iZ,ex,am,an,K,ao,ey,i0,i1,ez,i2,eA,i3,eB int32
var eC,bd,i4,eD,b8,L,b9,i5,i6,be,ca,cb,cc,eE,eF,i7 int32
var i8,i9,eG,ja,cd,eH,eI,eJ,eK,jb,ce,eL,jc,ap,eM,jd int32
var je,aq,jf,jg,cf,jh,ji,eN,eO,jj,bf,jk,ar,jl,jm,cg int32
var jn,eP,jo,jp,ch,jq,eQ,jr,js,eR,jt,ci,eS,cj,ju,j int32
var jv,jw,eT,eU,n,jx,eV,N,jy,jz,eW,bg,eX,jA,jB,jC int32
var eY,eZ,jD,jE,jF,e0,e1,jG,jH,jI,jJ,e2,e3,jK,jL,jM int32
var jN,B,jO,jP,as,jQ,jR,ck,jS,jT,e4,jU,e5,e6,cl,cm int32
var cn,e7,e8,e9,fa,fb,co,cp,cq,fc,fd,jV,jW,jX,fe,jY int32
var cr,ff,fg,fh,fi,jZ,cs,fj,j0,fk,fl,fm,fn,ct,O,fo int32
var j1,j2,j3,j4,j5,j6,fp,fq,fr,j7,fs,j8,j9,at,cu,cv int32
var cw,au,cx,ka,ft,fu,fv,fw,P,cy,cz,cA,cB,cC,cD,cE int32
var cF,cG,av,kb,fx,fy,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var kc,kd,o,aG,aH,bh,aI,C,Q,R,aJ,bi,ke,kf,fz,kg int32
var fA,kh,fB,ki,cH,fC,aK,fD,kj,fE,kk,fF,kl,cI,fG,aL int32
var fH,km,fI,kn,fJ,ko,cJ,fK,kp,kq,fL,fM,cK,kr,fN,ks int32
var fO,fP,cL,cM,fQ,cN,fR,bj,S,fS,fT,cO,kt,fU,ku,cP int32
var cQ int32
var fV,fW,kv,kw,cR,kx,ky,kz,kA,kB,kC,fX,kD,kE,kF,kG int64
var kH,kI,kJ,kK,kL,T,kM,kN,fY,aM,kO,kP,kQ,kR,kS,fZ int64
var kT,kU,f0,kV,kW,f1,f2,kX,kY,cS,kZ,k0,k1,f3,k2,k3 int64
var k4,k5,k6,U,k7,k8,f4 int64
_,_,_=g4,kv,kX
f5=m.G0
bk=f5-272
m.G0=bk
f6= *_i32(a,uint32(l1)+24)
aN=Fn11465(m,f6+1,4,0)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
cT=0
*_i32(a,uint32(aN))=cT
cU= *_i32(a,uint32(l1)+20)
if cU==cT{cP=bk
cQ=aN
goto A
}
f8= *_i32(a,uint32(l1)+8)
f9= *_i32(a,uint32(l1)+16)
c=l0
aO=l2
b=bk
v=aN
D=aN
aP=f9
cV=cU
bl=32-f8<<2&16
at:ga=int32(*_u8(a,uint32(aP)+8))
switch ga{case 0:fO=c
fP=aO
cL=b
cM=v
fQ=D
cN=bl
goto B
default:case 7:goto au
}
Fn11510(m,aO,8786961,0)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
bj=b
S=v
k:fS= *_i32(a,uint32(S))
if fS!=0{goto av
}
C:Fn11415(m,S)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
cP=bj
cQ=0
A:m.G0=cP+272
return cQ
a:return 0
B:fR=cV-1
if fR!=0{c=fO
aO=fP
b=cL
v=cM
D=fQ
aP=aP+cN
cV=fR
bl=cN
goto at
}
cP=cL
cQ=cM
goto A
h:if E==0{goto l
}
ke=int32(*_u8(a,uint32(E)+4))
if ke&64!=0{goto l
}
kf= *_i32(a,uint32(E))
fz=kf-1
*_i32(a,uint32(E))=fz
if fz!=0{goto l
}
Fn11415(m,E)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
l:if o==0{goto i
}
fA= *_i32(a,uint32(o)+4)
if fA&64!=0{goto i
}
kh= *_i32(a,uint32(o))
fB=kh-1
*_i32(a,uint32(o))=fB
if fB!=0{goto i
}
if fA&128!=0{goto aw
}
Fn11415(m,o)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
i:if Q!=0{goto ax
}
ay:if R!=0{goto az
}
aA:cJ= *_i32(a,uint32(b)+268)
fK=0
if bi|base.B2i32(cJ==fK)==fK{goto aB
}
aC:if aH!=0{goto aD
}
aE:if aJ!=0{goto aF
}
aG:if C!=0{goto aH
}
aI:if bh==0{goto aJ
}
*_i32(a,uint32(D)+4)=0
fO=c
fP=aO
cL=b
cM=v
fQ=D+4
cN=bl
goto B
e:kc=Fn35921(m,e+20,c5,b+264,1,D)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
o=ax
aG=ay
aH=az
bh=base.B2i32(kc==0)
aI=aA
C=aB
Q=aC
R=aD
aJ=aE
bi=aF
goto h
D:aw=0
ax=fx
ay=aw
az=aw
aA=aw
aB=fy
aC=aw
aD=aw
aE=V
aF=W
goto e
m: *_i32(a,uint32(b)+268)=av+20
kb= *_i32(a,uint32(av)+16)
*_i32(a,uint32(b)+264)=kb
fx=av
fy=0
goto D
n:o=cy
aG=cz
aH=cA
bh=cB
aI=cC
C=cD
Q=cE
R=cF
aJ=0
bi=cG
goto h
E:P=0
cy=P
cz=P
cA=fu
cB=fv
cC=P
cD=P
cE=P
cF=P
cG=fw
goto n
F:fu=ft
fv=0
fw=1
goto E
c:ft=0
goto F
G:cx=0
Fn10898(m,cx,2,8882597,cx)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
ft=cx
goto F
o:au=0
cy=cu
cz=au
cA=cv
cB=cw
cC=au
cD=au
cE=au
cF=au
cG=W
goto n
p:fo=O+20
j1=Fn36067(m,k,8391101,0)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
if j1!= -1{goto aK
}
fq= -1
aL:if fq== -1{goto aM
}
fs=0
j8=Fn36076(m,k,b+264,fs)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
if j8== -1{cu=O
cv=k
cw=fs
goto o
}
at=0
ax=O
ay=at
az=k
aA=at
aB=at
aC=at
aD=at
aE=V
aF=W
goto e
H:ct=0
o=ct
aG=fl
aH=f
bh=fm
aI=fn
C=ct
Q=a0
R=ct
aJ=ac
bi=W
goto h
I:fl=z
fm=fk
fn=0
goto H
f:co=0
cp= *(*int32)(unsafe.Add(a,_consts[2]))
if cp==co{cs=co
goto J
}
cq= *_i32(a,uint32(cp)+12)
fc=int32(*_u8(a,uint32(cq)))
if fc==1{fi=cq
goto K
}
fd= *_i32(a,uint32(cp))
jV=int32(*_u8(a,uint32(fd)+24))
if jV&252==204{goto aN
}
cr=cq
ff=fc
aO:switch ff-1{case 0:fi=cr
goto K
case 1:goto aP
default:cs=co
}
J:fj=cs
aQ: *_i32(a,uint32(b)+16)=fj
*_i32(a,uint32(b)+20)=e+20
Fn13878(m,8423313,b+16)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
goto c
aR:k4= *_i64(a,uint32(e)+20)
k5= *_i64(a,uint32(dd))
k6= *_i64(a,uint32(de))
if k4^3328217540524650033|(k5^3543829558940873009)|(k6^3690475792701993262)!=0{goto f
}
b7=0
iW= *_i32(a,uint32(d))
t= *_i32(a,uint32(iW)+24)
ev=t+1
u=Fn11465(m,ev,4,b7)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
ew=ev<<2
if ew!=0{goto aS
}
aT:bb=Fn11465(m,t,4,0)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
bc=Fn11465(m,t,4,0)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
if t!=0{goto aU
}
ci=b7
aV:eS=0
*_i32(a,uint32(u+t<<2))=eS
cj=b+264
ju=m.G0
j=ju-48
m.G0=j
if c!=0{goto aW
}
Fn37790(m,9260851,9127425,296,8880566)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
L:eu=0
cu=et
cv=eu
cw=eu
goto o
M:et=0
goto L
j:b2=0
b3= *(*int32)(unsafe.Add(a,_consts[2]))
if b3==b2{b6=b2
goto N
}
b4= *_i32(a,uint32(b3)+12)
el=int32(*_u8(a,uint32(b4)))
if el==1{er=b4
goto O
}
em= *_i32(a,uint32(b3))
iQ=int32(*_u8(a,uint32(em)+24))
if iQ&252==204{goto aX
}
b5=b4
eo=el
aY:switch eo-1{case 0:er=b5
goto O
case 1:goto aZ
default:b6=b2
}
N:es=b6
a0: *_i32(a,uint32(b)+144)=es
Fn13880(m,ba,b+144)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
goto M
b:g=0
if s!=0{o=l
aG=g
aH=g
bh=g
aI=g
C=g
Q=g
R=g
aJ=V
bi=g
goto h
}
ax=l
ay=g
az=g
aA=g
aB=g
aC=g
aD=g
aE=V
aF=g
goto e
a1:kO= *_i64(a,uint32(e)+20)
kP= *_i64(a,uint32(dA))
kQ= *_i64(a,uint32(dB))
if kO^3473462983738338866|(kP^3690474706024935726)|(kQ^4120288082122387507)!=0{goto f
}
h0= *_i32(a,uint32(d))
a2=Fn13251(m,h0,8913056,6)
a=m.M
if a2==0{goto a2
}
h1=int32(*_u8(a,uint32(a2)+8))
if h1==4{goto a3
}
kS=Fn13641(m,a2,0)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
fZ=kS
a4: *_u32(a,uint32(b)+236)=uint32(fZ)
h3= *_i32(a,uint32(d))
a3=Fn13251(m,h3,8658693,5)
a=m.M
if a3==0{goto a5
}
h4=int32(*_u8(a,uint32(a3)+8))
if h4==4{goto a6
}
kU=Fn13641(m,a3,0)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
f0=kU
a7: *_u32(a,uint32(b)+240)=uint32(f0)
h6= *_i32(a,uint32(d))
a4=Fn13251(m,h6,8880281,9)
a=m.M
if a4!=0{goto a8
}
ic= *_i32(a,uint32(d))
a5=Fn13251(m,ic,8507242,6)
a=m.M
if a5==0{goto a9
}
*_i32(a,uint32(b)+252)=0
id=int32(*_u8(a,uint32(a5)+8))
if id==4{goto ba
}
kW=Fn13641(m,a5,0)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
f1=kW
bb: *_u32(a,uint32(b)+244)=uint32(f1)
d7= *_i32(a,uint32(d))
ig= *(*int32)(unsafe.Add(a,_consts[3]))
A= *_i32(a,uint32(ig)+304)
f2= *_i64(a,uint32(A)+8)
if f2==0{goto bc
}
cS=f2
bd:bX= *_i32(a,uint32(d7)+16)
ih= *_i32(a,uint32(d7)+12)
d8= *_i32(a,uint32(bX+(ih|base.I32_wrap_i64(cS))<<2))
if d8== -1{goto be
}
bY=d8+bX
d9= *_i32(a,uint32(bY)+24)
if d9==A{b0=bY
goto P
}
a6=bY
a7=d9
bf:kZ= *_i64(a,uint32(a6)+16)
if kZ!=cS{goto q
}
if a7==0{goto q
}
ea= *_i32(a,uint32(a7)+16)
ii= *_i32(a,uint32(A)+16)
if ea!=ii{goto q
}
ij=Fn37983(m,a7+20,A+20,ea)
a=m.M
if ij==0{b0=a6
goto P
}
q:eb= *_i32(a,uint32(a6)+12)
if eb== -1{goto bg
}
bZ=eb+bX
ec= *_i32(a,uint32(bZ)+24)
if ec!=A{a6=bZ
a7=ec
goto bf
}
b0=bZ
P:G=b0
Q:if G==0{goto bh
}
ik=int32(*_u8(a,uint32(G)+8))
if ik==4{goto bi
}
k1=Fn13641(m,G,0)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
f3=k1
bj: *_u32(a,uint32(b)+248)=uint32(f3)
H=0
bk:im= *_i32(a,uint32(d))
a8=Fn13251(m,im,8450068,7)
a=m.M
if a8==0{goto bl
}
in=int32(*_u8(a,uint32(a8)+8))
if in==6{goto bm
}
ee=Fn13649(m,a8)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
if ee==0{et=H
goto L
}
aj=ee
R: *_i32(a,uint32(b)+220)=aj+20
ir= *_i32(a,uint32(aj)+16)
*_i32(a,uint32(b)+216)=ir
I=aj
ef=b+216
bn: *_i32(a,uint32(b)+256)=ef
ak=b+232
b1=b+264
a9=m.G0
h=a9+ -64
m.G0=h
if c==0{goto S
}
if ak==0{goto S
}
if b1!=0{goto bo
}
S:eg= -9
if c==0{i=eg
goto r
}
*_i32(a,uint32(c)+4)= -9
i=eg
r:m.G0=h- -64
if i!=0{goto bp
}
bq:if I==0{l=H
s=i
goto b
}
iN=int32(*_u8(a,uint32(I)+4))
if iN&64!=0{l=H
s=i
goto b
}
iO= *_i32(a,uint32(I))
ek=iO-1
*_i32(a,uint32(I))=ek
if ek!=0{l=H
s=i
goto b
}
Fn11415(m,I)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
l=H
s=i
goto b
au:aQ= *_i32(a,uint32(aP))
aR=Fn13251(m,aQ,9017430,3)
a=m.M
if aR==0{goto br
}
gh=int32(*_u8(a,uint32(aR)+8))
if gh==6{goto bs
}
br=Fn13649(m,aR)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
if br==0{bj=b
S=v
goto k
}
e=br
E=br
bt:V=0
c4=Fn13251(m,aQ,8804702,10)
a=m.M
if c4!=0{goto bu
}
c5=V
bv:fV=0
*_i64(a,uint32(b)+264)=fV
W=1
gm= *(*int32)(unsafe.Add(a,_consts[3]))
w= *_i32(a,uint32(gm)+92)
fW= *_i64(a,uint32(w)+8)
if fW==fV{goto bw
}
cR=fW
bx:bs= *_i32(a,uint32(aQ)+16)
gn= *_i32(a,uint32(aQ)+12)
c6= *_i32(a,uint32(bs+(gn|base.I32_wrap_i64(cR))<<2))
if c6== -1{goto by
}
bt=c6+bs
c7= *_i32(a,uint32(bt)+24)
if c7==w{bv=bt
goto T
}
aS=bt
aT=c7
bz:kx= *_i64(a,uint32(aS)+16)
if kx!=cR{goto s
}
if aT==0{goto s
}
c8= *_i32(a,uint32(aT)+16)
gp= *_i32(a,uint32(w)+16)
if c8!=gp{goto s
}
gq=Fn37983(m,aT+20,w+20,c8)
a=m.M
if gq==0{bv=aS
goto T
}
s:c9= *_i32(a,uint32(aS)+12)
if c9== -1{goto bA
}
bu=c9+bs
da= *_i32(a,uint32(bu)+24)
if da!=w{aS=bu
aT=da
goto bz
}
bv=bu
T:d=bv
U:if d==0{goto bB
}
gr=int32(*_u8(a,uint32(d)+8))
switch gr-6{case 0:goto bC
case 1:goto bD
default:}
dc=Fn13649(m,d)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if dc!=0{av=dc
goto m
}
goto c
br:bm=0
bn= *(*int32)(unsafe.Add(a,_consts[2]))
if bn==bm{bq=bm
goto V
}
bo= *_i32(a,uint32(bn)+12)
cW=int32(*_u8(a,uint32(bo)))
if cW==1{c2=bo
goto W
}
cX= *_i32(a,uint32(bn))
gb=int32(*_u8(a,uint32(cX)+24))
if gb&252==204{goto bE
}
bp=bo
cZ=cW
bF:switch cZ-1{case 0:c2=bp
goto W
case 1:goto bG
default:bq=bm
}
V:c3=bq
bH: *_i32(a,uint32(b))=c3
Fn13880(m,8418338,b)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
bj=b
S=v
goto k
W:gf= *_i32(a,uint32(c2)+8)
bq=gf+20
goto V
bG:c0= *_i32(a,uint32(bp)+8)
if c0!=0{goto bI
}
c1=8749315
bJ:c3=c1
goto bH
bE:gc= *(*int32)(unsafe.Add(a,_consts[4]))
gd= *_i32(a,uint32(cX)+16)
cY= *_i32(a,uint32(gc+gd<<2))
ge=int32(*_u8(a,uint32(cY)))
bp=cY
cZ=ge
goto bF
bI:c1=c0+20
goto bJ
bs:gi= *_i32(a,uint32(aR))
e=gi
E=0
goto bt
bu:gk=Fn13668(m,c4)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
c5=gk
goto bv
bw:kv=Fn13772(m,w)
a=m.M
kw= *_i64(a,uint32(w)+8)
cR=kw
goto bx
by:d=0
goto U
bA:d=0
goto U
bB:db=0
fx=db
fy=db
goto D
bD:gv= *_i32(a,uint32(e)+16)
switch gv-12{case 0:goto bK
default:goto f
case 2:goto bL
case 10:goto bM
case 11:goto bN
}
bC:X= *_i32(a,uint32(d))
gs=int32(*_u8(a,uint32(X)+4))
if gs&64!=0{av=X
goto m
}
gt= *_i32(a,uint32(X))
*_i32(a,uint32(X))=gt+1
av=X
goto m
bL:kI= *_i64(a,uint32(e)+20)
dL=e+26
kJ= *_i64(a,uint32(dL))
if kI^3328492409841724977|(kJ^3543826243108548145)!=0{goto bO
}
bP:hv= *_i32(a,uint32(d))
bL=Fn13251(m,hv,8549643,5)
a=m.M
if bL==0{goto bQ
}
f=Fn36072(m,1)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
if f==0{goto G
}
hD= *_i32(a,uint32(bL))
z= *_i32(a,uint32(hD)+24)
ac=Fn11465(m,z+1,4,0)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
a0=Fn11465(m,z,4,0)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
if z!=0{goto bR
}
bS: *_i32(a,uint32(ac+z<<2))=0
if f!=0{goto bT
}
Fn37790(m,9260470,9125207,320,9403309)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bN:kF= *_i64(a,uint32(e)+20)
dA=e+28
kG= *_i64(a,uint32(dA))
dB=e+35
kH= *_i64(a,uint32(dB))
if kF^3329904191361658417|(kG^3761687883672530480)|(kH^3687940318821431348)!=0{goto a1
}
hj= *_i32(a,uint32(d))
aZ=Fn13251(m,hj,8658246,6)
a=m.M
if aZ==0{goto bU
}
k=Fn36072(m,1)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if k==0{goto G
}
hr=int32(*_u8(a,uint32(aZ)+8))
if hr==6{goto bV
}
dK=Fn13649(m,aZ)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
if dK!=0{O=dK
goto p
}
fu=k
fv=0
fw=1
goto E
bK:kD= *_i64(a,uint32(e)+20)
kE=int64(*_u32(a,uint32(e+28)))
if kD^3328492409841724977|(kE^842083889)!=0{goto f
}
gT= *_i32(a,uint32(d))
aX=Fn13251(m,gT,8658246,6)
a=m.M
if aX==0{goto bW
}
g0=int32(*_u8(a,uint32(aX)+8))
if g0==6{goto bX
}
dt=Fn13649(m,aX)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
if dt==0{goto c
}
q=dt
X: *_i32(a,uint32(b)+232)=0
g4=Fn35999(m,c,49,b+232)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
bE=b+264
du=0
*_i32(a,uint32(c)+4)=du
bF=q+20
if bF==du{goto t
}
g6=int32(*_u8(a,uint32(bF)))
if g6==0{goto t
}
if bE==0{goto t
}
*_i64(a,uint32(bE))=0
aY=Fn35964(m,c)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if aY==0{goto bY
}
g8=Fn35938(m,aY,bF)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
if g8<0{goto bZ
}
ha=Fn36076(m,aY,bE,1)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if 0<=ha{goto b0
}
dw= -10
b1: *_i32(a,uint32(c)+4)=dw
b0:Fn36070(m,aY,1)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
hd= *_i32(a,uint32(c)+4)
y=hd
Y:if y!=0{goto b2
}
b3:dy= *_i32(a,uint32(q)+4)
if dy&64!=0{goto Z
}
hh= *_i32(a,uint32(q))
dz=hh-1
*_i32(a,uint32(q))=dz
if dz!=0{goto Z
}
if dy&128!=0{goto b4
}
Fn11415(m,q)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
Z:l=0
s=y
goto b
bM:ky= *_i64(a,uint32(e)+20)
dd=e+28
kz= *_i64(a,uint32(dd))
de=e+34
kA= *_i64(a,uint32(de))
if ky^3328217540524650033|(kz^3543829558940873009)|(kA^4121131407557669166)!=0{goto aR
}
*_i64(a,uint32(b)+232)=0
gw= *_i32(a,uint32(d))
aU=Fn13251(m,gw,8872313,4)
a=m.M
if aU!=0{goto b5
}
bw=1
b6:gz= *_i32(a,uint32(d))
aV=Fn13251(m,gz,8957663,6)
a=m.M
if aV==0{goto b7
}
gA=int32(*_u8(a,uint32(aV)+8))
if gA==6{goto b8
}
df=Fn13649(m,aV)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if df==0{goto c
}
Z=df
aa: *_i32(a,uint32(b)+236)=Z+20
gE= *_i32(a,uint32(Z)+16)
*_i32(a,uint32(b)+232)=gE
bx=Z
b9:dg=b+232
by=b+264
gF=m.G0
x=gF-16
m.G0=x
*_i64(a,uint32(x)+8)=0
if c==0{goto ab
}
if bw<=0{goto ab
}
if by!=0{goto ca
}
ab:dh= -9
if c==0{p=dh
goto u
}
*_i32(a,uint32(c)+4)= -9
p=dh
u:m.G0=x+16
if p==0{l=bx
s=p
goto b
}
gQ=Fn35913(m,p)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
*_i32(a,uint32(b)+36)=p
*_i32(a,uint32(b)+32)=gQ
Fn10898(m,0,2,9536199,b+32)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
l=bx
s=p
goto b
b5:gx=int32(*_u8(a,uint32(aU)+8))
if gx==4{goto cb
}
kC=Fn13641(m,aU,0)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
fX=kC
cc:bw=base.I32_wrap_i64(fX)
goto b6
cb:kB= *_i64(a,uint32(aU))
fX=kB
goto cc
b7:bx=0
goto b9
b8:Y= *_i32(a,uint32(aV))
gB=int32(*_u8(a,uint32(Y)+4))
if gB&64!=0{Z=Y
goto aa
}
gC= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=gC+1
Z=Y
goto aa
cd:Fn37790(m,9560263,9127436,71,8880597)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ca:gG= *_i32(a,uint32(c))
gH=int32(*_u16(a,uint32(gG)+48))
if gH!=2{goto cd
}
*_i64(a,uint32(by))=0
*_i32(a,uint32(c)+4)=0
aW=Fn35964(m,c)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if aW==0{goto ce
}
*_i32(a,uint32(x))=bw
if dg!=0{goto cf
}
dj=x+8
cg: *_i32(a,uint32(x)+4)=dj
gJ=Fn36067(m,aW,8390399,x)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
if gJ== -1{goto ch
}
gL=Fn36076(m,aW,by,1)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if gL!= -1{goto ci
}
dk= -10
cj: *_i32(a,uint32(c)+4)=dk
ci:Fn36070(m,aW,1)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO= *_i32(a,uint32(c)+4)
p=gO
goto u
ce:di= -10
*_i32(a,uint32(c)+4)=di
p=di
goto u
cf:dj=dg
goto cg
ch:dk= -3
goto cj
bW:bz=0
bA= *(*int32)(unsafe.Add(a,_consts[2]))
if bA==bz{bD=bz
goto ac
}
bB= *_i32(a,uint32(bA)+12)
dl=int32(*_u8(a,uint32(bB)))
if dl==1{dr=bB
goto ad
}
dm= *_i32(a,uint32(bA))
gU=int32(*_u8(a,uint32(dm)+24))
if gU&252==204{goto ck
}
bC=bB
do=dl
cl:switch do-1{case 0:dr=bC
goto ad
case 1:goto cm
default:bD=bz
}
ac:ds=bD
cn: *_i32(a,uint32(b)+80)=ds
Fn13880(m,8418157,b+80)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
goto c
ad:gY= *_i32(a,uint32(dr)+8)
bD=gY+20
goto ac
cm:dp= *_i32(a,uint32(bC)+8)
if dp!=0{goto co
}
dq=8749315
cp:ds=dq
goto cn
ck:gV= *(*int32)(unsafe.Add(a,_consts[4]))
gW= *_i32(a,uint32(dm)+16)
dn= *_i32(a,uint32(gV+gW<<2))
gX=int32(*_u8(a,uint32(dn)))
bC=dn
do=gX
goto cl
co:dq=dp+20
goto cp
bX:aa= *_i32(a,uint32(aX))
g1=int32(*_u8(a,uint32(aa)+4))
if g1&64!=0{q=aa
goto X
}
g2= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=g2+1
q=aa
goto X
t:dx= -9
*_i32(a,uint32(c)+4)=dx
y=dx
goto Y
bY:dv= -10
*_i32(a,uint32(c)+4)=dv
y=dv
goto Y
bZ:dw= -3
goto b1
b2:he=Fn35913(m,y)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
*_i32(a,uint32(b)+100)=y
*_i32(a,uint32(b)+96)=he
Fn10898(m,0,2,9536152,b+96)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
goto b3
b4:Fn38023(m,q)
a=m.M
l=0
s=y
goto b
bU:bG=0
bH= *(*int32)(unsafe.Add(a,_consts[2]))
if bH==bG{bK=bG
goto ae
}
bI= *_i32(a,uint32(bH)+12)
dC=int32(*_u8(a,uint32(bI)))
if dC==1{dI=bI
goto af
}
dD= *_i32(a,uint32(bH))
hk=int32(*_u8(a,uint32(dD)+24))
if hk&252==204{goto cq
}
bJ=bI
dF=dC
cr:switch dF-1{case 0:dI=bJ
goto af
case 1:goto cs
default:bK=bG
}
ae:dJ=bK
ct: *_i32(a,uint32(b)+112)=dJ
Fn13880(m,8418157,b+112)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
goto c
af:ho= *_i32(a,uint32(dI)+8)
bK=ho+20
goto ae
cs:dG= *_i32(a,uint32(bJ)+8)
if dG!=0{goto cu
}
dH=8749315
cv:dJ=dH
goto ct
cq:hl= *(*int32)(unsafe.Add(a,_consts[4]))
hm= *_i32(a,uint32(dD)+16)
dE= *_i32(a,uint32(hl+hm<<2))
hn=int32(*_u8(a,uint32(dE)))
bJ=dE
dF=hn
goto cr
cu:dH=dG+20
goto cv
bV:ab= *_i32(a,uint32(aZ))
hs=int32(*_u8(a,uint32(ab)+4))
if hs&64!=0{O=ab
goto p
}
ht= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=ht+1
O=ab
goto p
bO:kK= *_i64(a,uint32(e)+20)
kL= *_i64(a,uint32(dL))
if kK^3328492409841724977|(kL^3615883837146476081)!=0{goto f
}
goto bP
bQ:bM=0
bN= *(*int32)(unsafe.Add(a,_consts[2]))
if bN==bM{bQ=bM
goto ag
}
bO= *_i32(a,uint32(bN)+12)
dM=int32(*_u8(a,uint32(bO)))
if dM==1{dS=bO
goto ah
}
dN= *_i32(a,uint32(bN))
hw=int32(*_u8(a,uint32(dN)+24))
if hw&252==204{goto cw
}
bP=bO
dP=dM
cx:switch dP-1{case 0:dS=bP
goto ah
case 1:goto cy
default:bQ=bM
}
ag:dT=bQ
cz: *_i32(a,uint32(b)+176)=dT
Fn13880(m,8418050,b+176)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
goto c
ah:hA= *_i32(a,uint32(dS)+8)
bQ=hA+20
goto ag
cy:dQ= *_i32(a,uint32(bP)+8)
if dQ!=0{goto cA
}
dR=8749315
cB:dT=dR
goto cz
cw:hx= *(*int32)(unsafe.Add(a,_consts[4]))
hy= *_i32(a,uint32(dN)+16)
dO= *_i32(a,uint32(hx+hy<<2))
hz=int32(*_u8(a,uint32(dO)))
bP=dO
dP=hz
goto cx
cA:dR=dQ+20
goto cB
bR:dU=0
ad=dU
bR=dU
T=0
cC:ae= *_i32(a,uint32(bL))
dV=0
hG=int32(*_u8(a,uint32(ae)+8))
if hG&4!=0{goto cD
}
dX= *_i32(a,uint32(ae)+16)
hJ= *_i32(a,uint32(ae)+12)
dY= *_i32(a,uint32(dX+(hJ|base.I32_wrap_i64(T))<<2))
if dY== -1{bS=dV
goto v
}
dZ=dY
cE:a1=dZ+dX
kN= *_i64(a,uint32(a1)+16)
if kN!=T{goto ai
}
hK= *_i32(a,uint32(a1)+24)
if hK!=0{goto ai
}
F=a1
aj:if F==0{goto cF
}
hM=int32(*_u8(a,uint32(F)+8))
if hM==6{goto cG
}
bU=Fn13649(m,F)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
*_i32(a,uint32(ad+a0))=bU
if bU!=0{d2=bU
goto ak
}
d1=0
cH:fl=bR
fm=d1
fn=0
goto H
ak: *_i32(a,uint32(ad+ac))=d2+20
fY=T+1
if base.I64_extend_i32_u(z)!=fY{ad=ad+4
bR=bR+1
T=fY
goto cC
}
goto bS
v:F=bS
goto aj
cD:kM=int64(*_u32(a,uint32(ae)+20))
if uint64(T)<uint64(kM){goto cI
}
cJ:F=0
goto aj
cI:hH= *_i32(a,uint32(ae)+16)
dW=hH+base.I32_wrap_i64(T)<<4
hI=int32(*_u8(a,uint32(dW)+8))
if hI!=0{bS=dW
goto v
}
goto cJ
cK:bS=dV
goto v
ai:d0= *_i32(a,uint32(a1)+12)
if d0!= -1{dZ=d0
goto cE
}
goto cK
cF:bT=0
Fn10898(m,bT,2,8460424,bT)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
d1=bT
goto cH
cG:af= *_i32(a,uint32(F))
hN=int32(*_u8(a,uint32(af)+4))
if hN&64==0{goto cL
}
cM: *_i32(a,uint32(ad+a0))=af
d2=af
goto ak
cL:hO= *_i32(a,uint32(af))
*_i32(a,uint32(af))=hO+1
goto cM
cN: *_i32(a,uint32(b)+208)=ac
hU=Fn36067(m,f,8389945,b+208)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
if hU== -1{goto cO
}
d3=0
d4=Fn36076(m,f,b+264,d3)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
if 0<=d4{goto cP
}
*_i32(a,uint32(b)+192)=d4
d5=0
Fn10898(m,d5,2,9537211,b+192)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
fk=d5
goto I
bT:aM=0
*_i64(a,uint32(f)+4)=aM
*_i64(a,uint32(f)+36)=aM
*_i64(a,uint32(f)+28)=aM
*_i64(a,uint32(f)+20)=aM
*_i64(a,uint32(f)+12)=aM
hQ=2
*_u16(a,uint32(f))=uint16(hQ)
*_i32(a,uint32(f)+8)= -1
hR=1
*_u16(a,uint32(f)+2)=uint16(hR)
hS= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(f)+4)=hS
goto cN
cO:bV=0
Fn10898(m,bV,2,8460424,bV)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
fk=bV
goto I
cP:bW=0
ax=bW
ay=z
az=f
aA=bW
aB=d3
aC=a0
aD=bW
aE=ac
aF=W
goto e
a2:ba=8418279
goto j
a3:kR= *_i64(a,uint32(a2))
fZ=kR
goto a4
a5:ba=8418196
goto j
a6:kT= *_i64(a,uint32(a3))
f0=kT
goto a7
a8:h7=int32(*_u8(a,uint32(a4)+8))
if h7==6{goto cQ
}
d6=Fn13649(m,a4)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if d6==0{goto M
}
ah=d6
al: *_i32(a,uint32(b)+228)=ah+20
ib= *_i32(a,uint32(ah)+16)
*_i32(a,uint32(b)+224)=ib
*_i32(a,uint32(b)+252)=b+224
H=ah
goto bk
cQ:ag= *_i32(a,uint32(a4))
h8=int32(*_u8(a,uint32(ag)+4))
if h8&64!=0{ah=ag
goto al
}
h9= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=h9+1
ah=ag
goto al
a9:ba=8417965
goto j
ba:kV= *_i64(a,uint32(a5))
f1=kV
goto bb
bc:kX=Fn13772(m,A)
a=m.M
kY= *_i64(a,uint32(A)+8)
cS=kY
goto bd
be:G=0
goto Q
bg:G=0
goto Q
bh:ba=8417882
goto j
bi:k0= *_i64(a,uint32(G))
f3=k0
goto bj
bl:ed=0
I=ed
ef=ed
goto bn
bm:ai= *_i32(a,uint32(a8))
io=int32(*_u8(a,uint32(ai)+4))
if io&64!=0{aj=ai
goto R
}
ip= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=ip+1
aj=ai
goto R
cR:Fn37790(m,9560263,9127415,100,8880536)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bo:is= *_i32(a,uint32(c))
it=int32(*_u16(a,uint32(is)+48))
if it!=2{goto cR
}
*_i64(a,uint32(b1))=0
*_i32(a,uint32(c)+4)=0
r=Fn35964(m,c)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if r==0{goto cS
}
k2= *_i64(a,uint32(ak)+4)
*_i64(a,uint32(h)+48)=k2
al= -3
iv=Fn36067(m,r,8817461,a9+-16)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
if iv== -1{J=al
goto g
}
ei= *_i32(a,uint32(ak)+20)
if ei==0{goto cT
}
*_i32(a,uint32(h)+36)=ei
*_i32(a,uint32(h)+32)=129
iz=Fn36067(m,r,9240651,a9+-32)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
if iz== -1{J=al
goto g
}
cU:ej= *_i32(a,uint32(ak)+24)
if ej!=0{goto cV
}
cW:iD=Fn36067(m,r,8390571,0)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
if iD== -1{J=al
goto g
}
iF=Fn36076(m,r,b1,1)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
if iF!= -1{goto cX
}
J= -10
g: *_i32(a,uint32(c)+4)=J
cX:Fn36070(m,r,1)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
iI= *_i32(a,uint32(c)+4)
i=iI
goto r
cS:eh= -10
*_i32(a,uint32(c)+4)=eh
i=eh
goto r
cT:k3= *_i64(a,uint32(ak)+12)
*_i64(a,uint32(h)+20)=k3
*_i32(a,uint32(h)+16)=160
ix=Fn36067(m,r,8390512,a9+-48)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
if ix!= -1{goto cU
}
J=al
goto g
cV: *_i32(a,uint32(h)+4)=ej
*_i32(a,uint32(h))=4
iB=Fn36067(m,r,9240651,h)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
if iB== -1{J=al
goto g
}
goto cW
bp:iK=Fn35913(m,i)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
*_i32(a,uint32(b)+164)=i
*_i32(a,uint32(b)+160)=iK
Fn10898(m,0,2,9536252,b+160)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
goto bq
O:iU= *_i32(a,uint32(er)+8)
b6=iU+20
goto N
aZ:ep= *_i32(a,uint32(b5)+8)
if ep!=0{goto cY
}
eq=8749315
cZ:es=eq
goto a0
aX:iR= *(*int32)(unsafe.Add(a,_consts[4]))
iS= *_i32(a,uint32(em)+16)
en= *_i32(a,uint32(iR+iS<<2))
iT=int32(*_u8(a,uint32(en)))
b5=en
eo=iT
goto aY
cY:eq=ep+20
goto cZ
aS:base.MemoryFill(m,u,int32(0),ew)
goto aT
am:cy=0
cz=e7
cA=e8
cB=fb
cC=e9
cD=u
cE=bb
cF=bc
cG=fa
goto n
w:e7=cl
e8=cm
e9=K
fa=cn
fb=0
goto am
c0:e6=1
cl=an+e6
cm=0
cn=e6
goto w
aU:ex=0
am=ex
an=ex
K=b7
U=0
c1:ao= *_i32(a,uint32(d))
ey=0
i0=int32(*_u8(a,uint32(ao)+8))
if i0&4!=0{goto c2
}
eA= *_i32(a,uint32(ao)+16)
i3= *_i32(a,uint32(ao)+12)
eB= *_i32(a,uint32(eA+(i3|base.I32_wrap_i64(U))<<2))
if eB== -1{b8=ey
goto x
}
eC=eB
c3:bd=eC+eA
k8= *_i64(a,uint32(bd)+16)
if k8!=U{goto an
}
i4= *_i32(a,uint32(bd)+24)
if i4!=0{goto an
}
L=bd
ao:if L==0{goto c4
}
i6= *_i32(a,uint32(L))
be=Fn13251(m,i6,8635703,4)
a=m.M
if be==0{goto c5
}
ap=am+u
eM=Fn11435(m)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
*_i32(a,uint32(ap))=eM
je=int32(*_u8(a,uint32(be)+8))
if je==6{goto c6
}
cf=Fn13649(m,be)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
*_i32(a,uint32(am+bb))=cf
if cf!=0{goto c7
}
c8:cl=an
cm=0
cn=1
goto w
c9:ci=ch
goto aV
x:L=b8
goto ao
c2:k7=int64(*_u32(a,uint32(ao)+20))
if uint64(U)<uint64(k7){goto da
}
db:L=0
goto ao
da:i1= *_i32(a,uint32(ao)+16)
ez=i1+base.I32_wrap_i64(U)<<4
i2=int32(*_u8(a,uint32(ez)+8))
if i2!=0{b8=ez
goto x
}
goto db
dc:b8=ey
goto x
an:eD= *_i32(a,uint32(bd)+12)
if eD!= -1{eC=eD
goto c3
}
goto dc
c4:b9=0
Fn10898(m,b9,2,8459894,b9)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
cl=an
cm=b9
cn=1
goto w
ap: *_i32(a,uint32(eO))=eN+20
jj= *_i32(a,uint32(L))
bf=Fn13251(m,jj,9017430,3)
a=m.M
if bf!=0{goto dd
}
jp= *_i32(a,uint32(ap))
*_i32(a,uint32(jp)+4)=0
ch=K
de:jq= *_i32(a,uint32(L))
eQ=Fn13251(m,jq,8902057,7)
a=m.M
if eQ!=0{goto df
}
eR=0
dg:jt= *_i32(a,uint32(ap))
*_i32(a,uint32(jt)+8)=eR
f4=U+1
if base.I64_extend_i32_u(t)!=f4{am=am+4
an=an+1
K=ch
U=f4
goto c1
}
goto c9
c7:ji= *_i32(a,uint32(ap))
eN=cf
eO=ji
goto ap
c5:ca=0
cb= *(*int32)(unsafe.Add(a,_consts[2]))
if cb==ca{ce=ca
goto aq
}
cc= *_i32(a,uint32(cb)+12)
eE=int32(*_u8(a,uint32(cc)))
if eE==1{eK=cc
goto ar
}
eF= *_i32(a,uint32(cb))
i7=int32(*_u8(a,uint32(eF)+24))
if i7&252==204{goto dh
}
cd=cc
eH=eE
di:switch eH-1{case 0:eK=cd
goto ar
case 1:goto dj
default:ce=ca
}
aq:eL=ce
dk: *_i32(a,uint32(b)+64)=eL
Fn13880(m,8418113,b- -64)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
goto c8
ar:jb= *_i32(a,uint32(eK)+8)
ce=jb+20
goto aq
dj:eI= *_i32(a,uint32(cd)+8)
if eI!=0{goto dl
}
eJ=8749315
dm:eL=eJ
goto dk
dh:i8= *(*int32)(unsafe.Add(a,_consts[4]))
i9= *_i32(a,uint32(eF)+16)
eG= *_i32(a,uint32(i8+i9<<2))
ja=int32(*_u8(a,uint32(eG)))
cd=eG
eH=ja
goto di
dl:eJ=eI+20
goto dm
c6:aq= *_i32(a,uint32(be))
jf=int32(*_u8(a,uint32(aq)+4))
if jf&64==0{goto dn
}
do: *_i32(a,uint32(am+bb))=aq
eN=aq
eO=eM
goto ap
dn:jg= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=jg+1
goto do
dd:jk=int32(*_u8(a,uint32(bf)+8))
if jk==6{goto dp
}
cg=Fn13649(m,bf)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
*_i32(a,uint32(bc+K<<2))=cg
if cg==0{goto c0
}
eP=cg
dq:jo= *_i32(a,uint32(ap))
*_i32(a,uint32(jo)+4)=eP+20
ch=K+1
goto de
dp:ar= *_i32(a,uint32(bf))
jl=int32(*_u8(a,uint32(ar)+4))
if jl&64==0{goto dr
}
ds: *_i32(a,uint32(bc+K<<2))=ar
eP=ar
goto dq
dr:jm= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=jm+1
goto ds
df:jr=Fn13668(m,eQ)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
eR=jr
goto dg
dt:if as==0{goto du
}
jS=Fn35913(m,as)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
*_i32(a,uint32(b)+52)=as
*_i32(a,uint32(b)+48)=jS
e4=0
Fn10898(m,e4,2,9536107,b+48)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
e5=0
e7=t
e8=e4
e9=ci
fa=e5
fb=e5
goto am
dv:Fn37790(m,9560263,9127425,297,8880566)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aW:jv= *_i32(a,uint32(c))
jw=int32(*_u16(a,uint32(jv)+48))
if jw!=2{goto dv
}
if cj!=0{goto dw
}
eT=0
dx:if eT==0{goto dy
}
*_i64(a,uint32(cj))=0
*_i32(a,uint32(c)+4)=0
n=Fn35964(m,c)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
if n==0{goto dz
}
N= -3
jy=Fn36067(m,n,8391101,0)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
if jy== -1{B=N
goto d
}
eW= *_i32(a,uint32(u))
if eW!=0{goto dA
}
dB:jK=Fn36067(m,n,8390571,0)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
if jK== -1{B=N
goto d
}
jM=Fn36076(m,n,cj,1)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
if jM!= -1{goto dC
}
B= -10
d: *_i32(a,uint32(c)+4)=B
dC:Fn36070(m,n,1)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
jP= *_i32(a,uint32(c)+4)
as=jP
as:m.G0=j+48
goto dt
dw:eT=u
goto dx
dy:eU= -9
*_i32(a,uint32(c)+4)=eU
as=eU
goto as
dz:eV= -10
*_i32(a,uint32(c)+4)=eV
as=eV
goto as
dA:bg=u
eX=eW
dD:jA= *_i32(a,uint32(eX))
*_i32(a,uint32(j)+32)=jA
jB=Fn36067(m,n,8527542,j+32)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
if jB== -1{B=N
goto d
}
eY= *_i32(a,uint32(bg))
eZ= *_i32(a,uint32(eY)+4)
if eZ!=0{goto dE
}
e0=eY
dF:e1= *_i32(a,uint32(e0)+8)
if e1!=0{goto dG
}
dH:jI=Fn36067(m,n,8390571,0)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
if jI== -1{B=N
goto d
}
e2=bg+4
e3= *_i32(a,uint32(e2))
if e3!=0{bg=e2
eX=e3
goto dD
}
goto dB
dE: *_i32(a,uint32(j)+20)=eZ
*_i32(a,uint32(j)+16)=128
jD=Fn36067(m,n,8543613,j+16)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
if jD== -1{B=N
goto d
}
jF= *_i32(a,uint32(bg))
e0=jF
goto dF
dG: *_i32(a,uint32(j)+4)=e1
*_i32(a,uint32(j))=129
jG=Fn36067(m,n,9137305,j)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
if jG== -1{B=N
goto d
}
goto dH
du:ck=0
ax=ck
ay=t
az=ck
aA=ci
aB=u
aC=bb
aD=bc
aE=eS
aF=ck
goto e
K:jZ= *_i32(a,uint32(fi)+8)
cs=jZ+20
goto J
aP:fg= *_i32(a,uint32(cr)+8)
if fg!=0{goto dI
}
fh=8749315
dJ:fj=fh
goto aQ
aN:jW= *(*int32)(unsafe.Add(a,_consts[4]))
jX= *_i32(a,uint32(fd)+16)
fe= *_i32(a,uint32(jW+jX<<2))
jY=int32(*_u8(a,uint32(fe)))
cr=fe
ff=jY
goto aO
dI:fh=fg+20
goto dJ
aK:j3=Fn35943(m,k,fo)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
j5=Fn36067(m,k,8390571,0)
a=m.M
j6=m.ExcPending
if j6!=0{goto a
}
if j5== -1{goto dK
}
fp=j3
dL:fq=fp
goto aL
dK:fp= -1
goto dL
aM: *_i32(a,uint32(b)+128)=fo
fr=0
Fn10898(m,fr,2,8624059,b+128)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
cu=O
cv=k
cw=fr
goto o
aw:Fn38023(m,o)
a=m.M
goto i
ax:if aG!=0{goto dM
}
dN:Fn11415(m,Q)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
goto ay
dM:cH=Q
fC=aG
dO:aK= *_i32(a,uint32(cH))
fD= *_i32(a,uint32(aK)+4)
if fD&64!=0{goto y
}
kj= *_i32(a,uint32(aK))
fE=kj-1
*_i32(a,uint32(aK))=fE
if fE!=0{goto y
}
if fD&128!=0{goto dP
}
Fn11415(m,aK)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
y:fF=fC-1
if fF!=0{cH=cH+4
fC=fF
goto dO
}
goto dN
dP:Fn38023(m,aK)
a=m.M
goto y
az:if aI!=0{goto dQ
}
dR:Fn11415(m,R)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
goto aA
dQ:cI=R
fG=aI
dS:aL= *_i32(a,uint32(cI))
fH= *_i32(a,uint32(aL)+4)
if fH&64!=0{goto z
}
km= *_i32(a,uint32(aL))
fI=km-1
*_i32(a,uint32(aL))=fI
if fI!=0{goto z
}
if fH&128!=0{goto dT
}
Fn11415(m,aL)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
z:fJ=fG-1
if fJ!=0{cI=cI+4
fG=fJ
goto dS
}
goto dR
dT:Fn38023(m,aL)
a=m.M
goto z
aB:if cJ!=0{goto dU
}
dV:goto aC
dU:Fn38023(m,cJ)
a=m.M
goto dV
aD:Fn36070(m,aH,1)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
goto aE
aF:Fn11415(m,aJ)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
goto aG
aH:fL= *_i32(a,uint32(C))
if fL!=0{goto dW
}
dX:Fn11415(m,C)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
goto aI
dW:fM=fL
cK=C+4
dY:Fn11415(m,fM)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
fN= *_i32(a,uint32(cK))
if fN!=0{fM=fN
cK=cK+4
goto dY
}
goto dX
aJ: *_i32(a,uint32(D))=0
bj=b
S=v
goto k
av:fT=fS
cO=S+4
dZ:Fn35919(m,fT)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
fU= *_i32(a,uint32(cO))
if fU!=0{fT=fU
cO=cO+4
goto dZ
}
goto C
goto C
}
func Fn4807(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,ce,eW,K,eX,eY,Q,eZ,e0,cf,e1,aS,e2,aT,e3 int32
var e4,cg,aU,e5,aV,R,e6,e7,ch,e8,ci,e9,fa,fb,fc,h int32
var cj,s,fd,fe,ff,t,v,aW,aX,ck,cl,fg,fh,fi,fj,cm int32
var cn,aY,co,cp,aZ,cq,z,fk,cr,fl,cs,fm,S,A,a0,a1 int32
var ct,a2,fn,cu,a3,a4,cv,fo,a5,cw,cx,cy,aj,cz,cA,cB int32
var cC,cD,cE,cF,fp,a6,cG,fq,cH,cI,cJ,cK,ak,al,fr,cL int32
var cM,a7,cN,fs,ft,fu,a8,am,a9,fv,cO,ba,fw,cP,bb,cQ int32
var T,fx,fy,cR,cS,cT,bc,bd,cU,cV,an,ao,cW,fz,fA,U int32
var V,fB,cX,fC,fD,W,fE,fF,fG,ap,fH,fI,fJ,fK,fL,fM int32
var aq,be,cY,bf,fN,bg,fO,fP,cZ,fQ,c0,c1,c2,fR,fS,fT int32
var fU,fV,fW,c3,fX,fY,fZ,f0,f1,f2,f3,f4,f5,c4,f6,f7 int32
var f8,ar,f9,ga,c5,gb,c6,X,gc,gd,c7,ge,e,bh,gf,as int32
var g,gg,j,c8,bi,d,gh,L,at,bj,C,c9,da,gi,gj,gk int32
var db,dc,dd,au,c,Y,D,gl,de,df,dg,gm,dh,q,di,dj int32
var dk,gn,gp,gq,dl,gr,dm,H,bk,bl,bm,gs,dn,bn,gt,gu int32
var gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,av,gH,gI,aw int32
var bo,gJ,gK,do,dp,o,gL,bp,bq,br,gM,dq,Z,gN,dr,ds int32
var bs,ax,N,dt,du,bt,gO,bu,bv,dv,ay,dw,dx,dy,bw,gP int32
var dz,gQ,dA,dB,gR,gS,dC,gT,dD,dE,az,bx,by,bz,bA,bB int32
var dF,bC,dG,aa,gU,dH,gV,bD,bE,dI,aA,aB,gW,dJ,dK,gX int32
var dL,bF,bG,gY,dM,dN,bH,gZ,O,aC,bI,E,dO,dP,g0,g1 int32
var g2,dQ,dR,dS,aD,f,F,ab,aE,g3,dT,g4,dU,g5,dV,dW int32
var dX,dY,dZ,d0,I,d1,d2,r,g6,g7,g8,g9,ha,bJ,hb,hc int32
var hd,he,d3,d4,d5,aF,d6,bK,bL,hf,bM,bN,hg,d7,bO,k int32
var w,u,hh,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,hs,ht,hu int32
var aG,hv,hw,aH,bP,hx,hy,d8,d9,i,l,p,hz,n,bQ,P int32
var hA,hB,bR,ea,eb,aI,ec,ed,bS,ee,ef,hC,hD,hE,eg,bT int32
var eh,ei,aJ,ej,ek,ac,el,hF,hG,ad,hH,bU,bV,em,aK,en int32
var eo,ep,bW,hI,eq,hJ,er,es,hK,hL,et,hM,eu,ev,aL,bX int32
var bY,bZ,b0,b1,ew,b2,ae,ex,hN,ey,hO,b3,b4,ez,aM,aN int32
var hP,eA,hQ,hR,eB,hS,eC,b5,b6,hT,eD,eE,b7,b8,hU,af int32
var eF,b9,hV,hW,eG,eH,hX,eI,G,aO,aP,hY,hZ,ag,h0,h1 int32
var ah,h2,h3,ai,h4,eJ,eK,eL,eM,h5,h6,J,h7,h8,h9,x int32
var y,ia,ca,cb,eN int32
var eO,cc,aQ,eP,eQ,aR,eR,eS,ib,cd,eT,eU,eV int64
var ic,id float64
_,_=e6,fO
B=m.G0
b=B+ -64
m.G0=b
ce= *_i32(a,uint32(l0))
if ce==0{goto w
}
eW= *_i32(a,uint32(ce)+104)
K=eW
x:eX=int32(*_u8(a,uint32(K)+1))
eY=int32(*_u8(a,uint32(l1)+8))
switch eY-2{case 0:goto y
case 1:goto z
case 2:goto A
case 3:goto B
case 4:goto C
default:}
*_i64(a,uint32(b))=0
fJ= *_i32(a,uint32(K)+8)
switch fJ-2{case 0:goto D
case 1,2:goto E
case 3:goto F
default:}
fZ=Fn9457(m)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
*_i32(a,uint32(b)+48)=fZ
Fn9452(m,b,l1,B+-16)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
f2= *_i32(a,uint32(b)+48)
Fn9459(m,f2)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
f4= *_i32(a,uint32(b))
if f4!=0{goto G
}
c4=0
Fn10898(m,c4,2,8883905,c4)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
m:c6= *_i32(a,uint32(b))
if c6==0{goto j
}
X=c6
H:gc=int32(*_u8(a,uint32(X)+4))
if gc&64!=0{goto j
}
gd= *_i32(a,uint32(X))
c7=gd-1
*_i32(a,uint32(X))=c7
if c7!=0{goto j
}
Fn11415(m,X)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
j:ca=0
cb=b
n:m.G0=cb- -64
return ca
w:K=0
goto x
d:eV= *_i64(a,uint32(K)+40)
if eV<0{ca=x
cb=y
goto n
}
ia= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=ia|base.I32_wrap_i64(eV)<<16
ca=x
cb=y
goto n
g:bh= *_i32(a,uint32(e)+16)
if bh==0{x=e
y=b
goto d
}
ib= *(*int64)(unsafe.Add(a,_consts[6]))
if base.I64_extend_i32_u(bh)<ib{x=e
y=b
goto d
}
if eX&1==0{x=e
y=b
goto d
}
gf= *_i32(a,uint32(K)+16)
cd= *_i64(a,uint32(K)+24)
as=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(bh),float64(1.05)),float64(1)))
g=Fn11462(m,as)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
j= *_i32(a,uint32(e)+16)
c8=16
bi=0
switch gf-1{case 0:goto I
case 1:goto J
default:G=bi
aO=c8
aP=bi
}
k:hY= *_i32(a,uint32(e)+16)
id= *(*float64)(unsafe.Add(a,_consts[7]))
if base.F64_le(base.F64_convert_i32_u(hY),base.F64_mul(id,base.F64_convert_i32_u(G)))!=0{goto o
}
if aP==0{goto o
}
hZ= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=hZ|aO
ag=G+4
h0=int32(*_u8(a,uint32(e)+4))
if h0&64!=0{goto p
}
h1= *_i32(a,uint32(e))
if h1!=1{goto p
}
ah=Fn11467(m,e,1,ag,24)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
*_i64(a,uint32(ah)+8)=0
*_i32(a,uint32(ah)+16)=ag
h3= *_i32(a,uint32(ah)+4)
*_i32(a,uint32(ah)+4)=h3& -513
J=ah
K: *_i32(a,uint32(J)+20)=j
if G!=0{goto L
}
M:Fn11415(m,g)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
*_i64(a,uint32(J)+8)=0
h8= *_i32(a,uint32(J)+4)
*_i32(a,uint32(J)+4)=h8& -513
x=J
y=b
goto d
y:ap=Fn11436(m)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
*_i32(a,uint32(ap)+16)=0
*_i64(a,uint32(ap)+8)=0
*_i64(a,uint32(ap))=94489280513
fI= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=fI|3
x=ap
y=b
goto d
z:W=Fn11436(m)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF=49
*_u16(a,uint32(W)+20)=uint16(fF)
*_i32(a,uint32(W)+16)=1
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
fG= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=fG|3
x=W
y=b
goto d
B:ic= *_f64(a,uint32(l1))
fc=m.G0
h=fc-16
m.G0=h
cj=0
s=Fn13798(m,ic,cj,cj,h+12,h+11,h+4)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe=int32(*_u8(a,uint32(h)+11))
if fe==1{goto N
}
t=b
O:v= *_i32(a,uint32(h)+12)
if v==9999{goto P
}
if-3<=v{goto Q
}
R:fh=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(t))=uint8(fh)
fi=int32(*_u8(a,uint32(s)+1))
if fi==0{goto S
}
fj=46
*_u8(a,uint32(t)+1)=uint8(fj)
cm=int32(*_u8(a,uint32(s)+1))
*_u8(a,uint32(t)+2)=uint8(cm)
cn=t+2
if cm==0{z=cn
goto q
}
aY=s+2
co=cn
T:cp=1
aZ=co+cp
cq=int32(*_u8(a,uint32(aY)))
*_u8(a,uint32(aZ))=uint8(cq)
if cq!=0{aY=aY+cp
co=aZ
goto T
}
z=aZ
q:fk=101
*_u8(a,uint32(z))=uint8(fk)
cr=v-1
*_i32(a,uint32(h)+12)=cr
if v<=0{goto U
}
fm=43
*_u8(a,uint32(z)+1)=uint8(fm)
S=cr
V:A=10
a0=0
W:a1=a0+1
ct=A*10
if uint32(ct)<=uint32(S){A=ct
a0=a1
goto W
}
a2=base.I32_div_s(S,A)
fn=a2+48
*_u8(a,uint32(z)+2)=uint8(fn)
cu=z+3
eN=2
a3=a0+eN
if uint32(a3)<uint32(eN){T=cu
goto h
}
if a3&1==0{goto X
}
a5=cu
cw=S
cx=a2
cy=a3
Y:if a1==1{T=a5
goto h
}
aj=a5
cz=cy+2
cA=cw
cB=cx
Z:cC=10
cD=(cA-cB*A)*cC
cE=base.I32_div_s(cD,A)
cF=48
fp=cE+cF
*_u8(a,uint32(aj))=uint8(fp)
a6=(cD-cE*A)*cC
cG=base.I32_div_s(a6,A)
fq=cG+cF
*_u8(a,uint32(aj+1))=uint8(fq)
*_i32(a,uint32(h)+12)=a6
cH=2
cI=aj+cH
cJ=cz-cH
if 4<=cJ{aj=cI
cz=cJ
cA=a6
cB=cG
goto Z
}
T=cI
h:fx=0
*_u8(a,uint32(T))=uint8(fx)
r:an=s-4
ao= *_i32(a,uint32(an))
*_i32(a,uint32(s))=ao
*_i32(a,uint32(s)+4)=int32(1)<<(uint(ao)%32)
if 8<=ao{goto aa
}
cW=ao<<2
fz= *_i32(a,uint32(cW)+uint32(_consts[8]))
*_i32(a,uint32(an))=fz
*_i32(a,uint32(cW)+uint32(_consts[8]))=an
ab:fA= *(*int32)(unsafe.Add(a,_consts[9]))
if fA==s{goto ac
}
ad:m.G0=h+16
U=Fn37997(m,b)
a=m.M
V=Fn11462(m,(U+28)&-8)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
*_i32(a,uint32(V)+16)=U
*_i64(a,uint32(V)+8)=0
*_i64(a,uint32(V))=94489280513
cX=V+20
if U!=0{goto ae
}
af:fC=0
*_u8(a,uint32(U+cX))=uint8(fC)
fD= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=fD|2
x=V
y=b
goto d
A:eO=0
*_i64(a,uint32(b)+48)=eO
cf=B+ -33
cc= *_i64(a,uint32(l1))
if cc<eO{goto ag
}
e4=0
*_u8(a,uint32(b)+31)=uint8(e4)
cg=cf
aR=cc
ah:aU=cg-1
eR=10
eS=base.I64_div_u_s(aR,eR)
e5=base.I32_wrap_i64(aR-eS*eR)|48
*_u8(a,uint32(aU))=uint8(e5)
if 9<uint64(aR){cg=aU
aR=eS
goto ah
}
aV=aU
ai:R=cf-aV
e6=Fn13743(m,B+-16,R,0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if R!=0{goto aj
}
ak:ci= *_i32(a,uint32(b)+48)
*_i32(a,uint32(ci)+16)=R
e9=0
*_u8(a,uint32(ci+R)+20)=uint8(e9)
fa= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=fa|1
fb= *_i32(a,uint32(b)+48)
x=fb
y=b
goto d
C:Q= *_i32(a,uint32(l1))
eZ=int32(*_u8(a,uint32(Q)+4))
if eZ&64!=0{e=Q
goto g
}
e0= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=e0+1
e=Q
goto g
ag:e1=0
*_u8(a,uint32(b)+31)=uint8(e1)
aS=B+ -34
aQ=0-cc
al:eP=10
eQ=base.I64_div_u_s(aQ,eP)
e2=base.I32_wrap_i64(aQ-eQ*eP)|48
*_u8(a,uint32(aS))=uint8(e2)
aT=aS-1
if 9<uint64(aQ){aS=aT
aQ=eQ
goto al
}
e3=45
*_u8(a,uint32(aT))=uint8(e3)
aV=aT
goto ai
a:return 0
aj:ch= *_i32(a,uint32(b)+48)
e8= *_i32(a,uint32(ch)+16)
base.MemoryCopy(m,ch+e8+20,aV,R)
goto ak
N:ff=45
*_u8(a,uint32(b))=uint8(ff)
t=B+ -63
goto O
P:aW=t
aX=s
am:ck=int32(*_u8(a,uint32(aX)))
*_u8(a,uint32(aW))=uint8(ck)
cl=1
if ck!=0{aW=aW+cl
aX=aX+cl
goto am
}
goto r
an:fy=46
*_u8(a,uint32(t))=uint8(fy)
cR=t+1
if v<0{goto ao
}
cT=cR
ap: *_i32(a,uint32(h)+12)=0
bc=s
bd=cT
aq:cU=int32(*_u8(a,uint32(bc)))
*_u8(a,uint32(bd))=uint8(cU)
cV=1
if cU!=0{bc=bc+cV
bd=bd+cV
goto aq
}
goto r
ar:if v<=0{goto an
}
cK=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(t))=uint8(cK)
if cK!=0{goto as
}
cO=t
at:ba=cO
au:fw=48
*_u8(a,uint32(ba))=uint8(fw)
cP= *_i32(a,uint32(h)+12)
bb=1
*_i32(a,uint32(h)+12)=cP-bb
cQ=ba+bb
if bb<cP{ba=cQ
goto au
}
T=cQ
goto h
Q:fg= *_i32(a,uint32(h)+4)
if v<=fg-s+5{goto ar
}
goto R
S:z=t+1
goto q
U:fl=45
*_u8(a,uint32(z)+1)=uint8(fl)
cs=1-v
*_i32(a,uint32(h)+12)=cs
S=cs
goto V
X:a4=(S-a2*A)*10
cv=base.I32_div_s(a4,A)
fo=cv+48
*_u8(a,uint32(z)+3)=uint8(fo)
*_i32(a,uint32(h)+12)=a4
a5=z+4
cw=a4
cx=cv
cy=a1
goto Y
as:ak=t
al=s+1
av:fr= *_i32(a,uint32(h)+12)
cL=1
cM=fr-cL
*_i32(a,uint32(h)+12)=cM
a7=ak+cL
cN=int32(*_u8(a,uint32(al)))
if cM!=0{goto aw
}
if cN&255==0{goto ax
}
ft=46
*_u8(a,uint32(ak)+1)=uint8(ft)
fu=int32(*_u8(a,uint32(al)))
a8=fu
am=ak+2
ay: *_u8(a,uint32(am))=uint8(a8)
if a8&255!=0{ak=am
al=al+1
goto av
}
a9=am
az:fv= *_i32(a,uint32(h)+12)
if fv<=0{T=a9
goto h
}
cO=a9
goto at
aw:a8=cN
am=a7
goto ay
ax:fs=0
*_u8(a,uint32(a7))=uint8(fs)
a9=a7
goto az
ao:cS=0-v
if cS!=0{goto aA
}
aB:cT=t-v+1
goto ap
aA:base.MemoryFill(m,cR,int32(48),cS)
goto aB
aa:Fn38023(m,an)
a=m.M
goto ab
ac: *(*int32)(unsafe.Add(a,_consts[9]))=0
goto ad
ae:base.MemoryCopy(m,cX,b,U)
goto af
aC:c5=0
Fn10898(m,c5,2,8405312,c5)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto m
i:ar= *_i32(a,uint32(b))
f9= *(*int32)(unsafe.Add(a,_consts[10]))
if f9==0{e=ar
goto g
}
ga= *_i32(a,uint32(ar)+16)
if ga==0{e=ar
goto g
}
X=ar
goto H
E:Fn3654(m,b,l1,0)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
f8= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=f8|6
goto i
F:Fn4885(m,b,l1)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW= *_i32(a,uint32(b))
if fW==0{goto aD
}
fY= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=fY|7
goto i
D:fK=Fn3064(m,B+-16,B+-4,l1)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
if fK!=0{goto aC
}
fM= *_i32(a,uint32(b)+48)
aq= *_i32(a,uint32(b)+60)
be= *_i32(a,uint32(b))
if be!=0{goto aE
}
bg=aq
aF:fO=Fn13743(m,b,bg,0)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
cZ= *_i32(a,uint32(b))
fQ= *_i32(a,uint32(cZ)+16)
c0=bg
c1=fQ
c2=cZ
aG:if aq!=0{goto aH
}
aI:fR= *_i32(a,uint32(b))
*_i32(a,uint32(fR)+16)=c0
fS= *_i32(a,uint32(b)+48)
Fn11415(m,fS)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
fU= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=fU|5
goto i
aE:cY= *_i32(a,uint32(be)+16)
bf=cY+aq
fN= *_i32(a,uint32(b)+4)
if uint32(bf)<uint32(fN){c0=bf
c1=cY
c2=be
goto aG
}
bg=bf
goto aF
aH:base.MemoryCopy(m,c1+c2+20,fM,aq)
goto aI
aD:c3=0
Fn10898(m,c3,2,8811165,c3)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
goto m
G:f5= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=f5|4
goto i
I: *_i32(a,uint32(b))=as
hU=m.G0
af=hU-16
m.G0=af
*_i32(a,uint32(af)+12)=as
eT=9
if uint64(eT)<=uint64(cd){goto aJ
}
eU=cd
aK:if 0<=cd{goto aL
}
eF=0
aM:b9=Fn15022(m,g,af+12,e+20,j,eF)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
hW= *_i32(a,uint32(af)+12)
*_i32(a,uint32(b))=hW
eG=16
m.G0=af+eG
if b9!=0{goto aN
}
eH=48
aO:hX= *_i32(a,uint32(b))
if b9!=0{goto aP
}
eI=hX
aQ:G=eI
aO=eH
aP=base.B2i32(b9==0)
goto k
J:d=e+20
if j<=65535{goto aR
}
gZ=m.G0
O=gZ-32768
m.G0=O
aC=d+j
if 4<=j{goto aS
}
eB=0
if j==eB{b7=eB
goto s
}
hS=j-1
*_u8(a,uint32(g))=uint8(hS)
if 0<j{goto aT
}
aU:b7=j+1
s:m.G0=O+32768
b8=b7
aV:if b8==0{goto aW
}
G=b8
aO=80
aP=1
goto k
aR:gh=m.G0
L=gh-32768
m.G0=L
at=j+d
if 4<=j{goto aX
}
dK=0
if j==dK{bH=dK
goto t
}
gX=j-1
*_u8(a,uint32(g))=uint8(gX)
if 0<j{goto aY
}
aZ:bH=j+1
t:m.G0=L+32768
b8=bH
goto aV
aX:bj= -4
a0:C=bj+L
c9=32
*_i32(a,uint32(C+c9))=d
*_i32(a,uint32(C+28))=d
*_i32(a,uint32(C+24))=d
*_i32(a,uint32(C+20))=d
*_i32(a,uint32(C+16))=d
*_i32(a,uint32(C+12))=d
*_i32(a,uint32(C+8))=d
*_i32(a,uint32(C+4))=d
da=bj+c9
if uint32(da)<32764{bj=da
goto a0
}
gi=31
*_u8(a,uint32(g))=uint8(gi)
gj=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(g)+1)=uint8(gj)
gk=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(g)+2)=uint8(gk)
db=g+3
dc=2
dd=e+22
if 15<=uint32(j){goto a1
}
bz=dd
bA=dc
bB=db
a2:dF=at-1
if uint32(bz)<=uint32(dF){goto a3
}
aA=bA
aB=bB
a4:if aA!=0{goto a5
}
dJ=aB-1
a6:bH=dJ-g
goto t
a1:au=at-2
c=dd
Y=dc
D=db
a7:gl=int32(*_u8(a,uint32(c)))
de=int32(*_u8(a,uint32(c)+1))
df=8
dg=gl|de<<(uint(df)%32)
gm=int32(*_u8(a,uint32(c)+2))
dh=L+(int32(uint32(dg)>>3)^(gm<<(uint(df)%32)|de)^dg)&8191<<2
q= *_i32(a,uint32(dh))
*_i32(a,uint32(dh))=c
di=c+1
dj=int32(*_u8(a,uint32(c)))
if c==q{goto f
}
dk=c-q
if 8191<uint32(dk){goto f
}
gn=int32(*_u8(a,uint32(q)))
if gn!=dj&255{goto f
}
gp=int32(*_u8(a,uint32(q)+1))
gq=int32(*_u8(a,uint32(di)))
if gp!=gq{goto f
}
dl=int32(*_u8(a,uint32(q)+2))
gr=int32(*_u8(a,uint32(c)+2))
if dl!=gr{goto f
}
dm=q+3
H=dk-1
if H==0{goto a8
}
gt=int32(*_u8(a,uint32(dm)))
gu=int32(*_u8(a,uint32(c)+3))
if gt!=gu{goto a9
}
gv=int32(*_u8(a,uint32(q)+4))
gw=int32(*_u8(a,uint32(c)+4))
if gv!=gw{goto ba
}
gx=int32(*_u8(a,uint32(q)+5))
gy=int32(*_u8(a,uint32(c)+5))
if gx!=gy{goto bb
}
gz=int32(*_u8(a,uint32(q)+6))
gA=int32(*_u8(a,uint32(c)+6))
if gz!=gA{goto bc
}
gB=int32(*_u8(a,uint32(q)+7))
gC=int32(*_u8(a,uint32(c)+7))
if gB!=gC{goto bd
}
gD=int32(*_u8(a,uint32(q)+8))
gE=int32(*_u8(a,uint32(c)+8))
if gD!=gE{goto be
}
gF=int32(*_u8(a,uint32(q)+9))
gG=int32(*_u8(a,uint32(c)+9))
if gF!=gG{goto bf
}
av=c+11
gH=int32(*_u8(a,uint32(q)+10))
gI=int32(*_u8(a,uint32(c)+10))
if gH!=gI{o=av
goto b
}
if uint32(au)<=uint32(av){o=av
goto b
}
aw=av
bo=q+11
bg:gJ=int32(*_u8(a,uint32(bo)))
gK=int32(*_u8(a,uint32(aw)))
if gJ==gK{goto bh
}
bi:o=aw+1
b:if Y!=0{goto bj
}
bp=D-1
bk:bq=o-3
br=bq-c
if 263<=uint32(br){goto bl
}
ax=br
N=bp
bm:if uint32(ax)<=6{goto bn
}
*_u8(a,uint32(N)+2)=uint8(H)
dt=int32(uint32(H)>>8)-32
du=ax-7
bt=N+3
bo: *_u8(a,uint32(N)+1)=uint8(du)
*_u8(a,uint32(N))=uint8(dt)
gO=int32(*_u8(a,uint32(bq)))
bu=2
bv=o-bu
dv=int32(*_u8(a,uint32(bv)))
ay=8
dw=gO|dv<<(uint(ay)%32)
dx=3
dy=1
bw=o-dy
gP=int32(*_u8(a,uint32(bw)))
dz=8191
*_i32(a,uint32(L+(int32(uint32(dw)>>(uint(dx)%32))^(gP<<(uint(ay)%32)|dv)^dw)&dz<<(uint(bu)%32)))=bq
gQ=int32(*_u8(a,uint32(bv)))
dA=int32(*_u8(a,uint32(bw)))
dB=gQ|dA<<(uint(ay)%32)
gR=int32(*_u8(a,uint32(o)))
*_i32(a,uint32(L+(int32(uint32(dB)>>(uint(dx)%32))^(gR<<(uint(ay)%32)|dA)^dB)&dz<<(uint(bu)%32)))=bv
gS=31
*_u8(a,uint32(bt))=uint8(gS)
az=bw
bx=0
by=bt+dy
bp:if uint32(az)<uint32(at-12){c=az
Y=bx
D=by
goto a7
}
bz=az
bA=bx
bB=by
goto a2
f: *_u8(a,uint32(D))=uint8(dj)
dC=Y+1
if dC!=32{goto bq
}
gT=31
*_u8(a,uint32(D)+1)=uint8(gT)
dD=0
dE=D+2
br:az=di
bx=dD
by=dE
goto bp
a8:bk=c+3
if uint32(au)<=uint32(bk){o=bk
goto b
}
bl=bk
bm=dm
bs:gs=int32(*_u8(a,uint32(bm)))
if gs!=dl{o=bl
goto b
}
dn=1
bn=bl+dn
if uint32(bn)<uint32(au){bl=bn
bm=bm+dn
goto bs
}
o=bn
goto b
a9:o=c+4
goto b
ba:o=c+5
goto b
bb:o=c+6
goto b
bc:o=c+7
goto b
bd:o=c+8
goto b
be:o=c+9
goto b
bf:o=c+10
goto b
bh:do=1
dp=aw+do
if uint32(dp)<uint32(au){aw=dp
bo=bo+do
goto bg
}
goto bi
bj:gL=Y-1
*_u8(a,uint32(Y^-1+D))=uint8(gL)
bp=D
goto bk
bl:gM=int32(uint32(H)>>8)-32
dq=br
Z=bp
bt: *_u8(a,uint32(Z))=uint8(gM)
*_u8(a,uint32(Z+2))=uint8(H)
gN=253
*_u8(a,uint32(Z+1))=uint8(gN)
dr=Z+3
ds=262
bs=dq-ds
if uint32(ds)<uint32(bs){dq=bs
Z=dr
goto bt
}
ax=bs
N=dr
goto bm
bn:dt=ax<<5+int32(uint32(H)>>8)
du=H
bt=N+2
goto bo
bq:dD=dC
dE=D+1
goto br
a3:bC=bz
dG=bA
aa=bB
bu:gU=int32(*_u8(a,uint32(bC)))
*_u8(a,uint32(aa))=uint8(gU)
dH=dG+1
if dH!=32{goto bv
}
gV=31
*_u8(a,uint32(aa)+1)=uint8(gV)
bD=0
bE=aa+2
bw:dI=bC+1
if uint32(dI)<=uint32(dF){bC=dI
dG=bD
aa=bE
goto bu
}
aA=bD
aB=bE
goto a4
bv:bD=dH
bE=aa+1
goto bw
a5:gW=aA-1
*_u8(a,uint32(aA^-1+aB))=uint8(gW)
dJ=aB
goto a6
aY:dL=1
bF=d
bG=g+dL
bx:gY=int32(*_u8(a,uint32(bF)))
*_u8(a,uint32(bG))=uint8(gY)
dM=1
dN=bF+dM
if uint32(dN)<=uint32(at-dL){bF=dN
bG=bG+dM
goto bx
}
goto aZ
aS:bI= -4
by:E=bI+O
dO=32
*_i32(a,uint32(E+dO))=d
*_i32(a,uint32(E+28))=d
*_i32(a,uint32(E+24))=d
*_i32(a,uint32(E+20))=d
*_i32(a,uint32(E+16))=d
*_i32(a,uint32(E+12))=d
*_i32(a,uint32(E+8))=d
*_i32(a,uint32(E+4))=d
dP=bI+dO
if uint32(dP)<32764{bI=dP
goto by
}
g0=31
*_u8(a,uint32(g))=uint8(g0)
g1=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(g)+1)=uint8(g1)
g2=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(g)+2)=uint8(g2)
dQ=g+3
dR=2
dS=e+22
if 15<=uint32(j){goto bz
}
bZ=dS
b0=dQ
b1=dR
bA:ew=aC-1
if uint32(bZ)<=uint32(ew){goto bB
}
aM=b0
aN=b1
bC:if aN!=0{goto bD
}
eA=aM-1
bE:hQ=int32(*_u8(a,uint32(g)))
hR=hQ|32
*_u8(a,uint32(g))=uint8(hR)
b7=eA-g
goto s
bz:aD=aC-2
f=dS
F=dQ
ab=dR
bF:aE=int32(*_u8(a,uint32(f)))
g3=int32(*_u8(a,uint32(f-1)))
if aE!=g3{goto bG
}
dU=int32(*_u8(a,uint32(f)+1))
g5=int32(*_u8(a,uint32(f)+2))
dV=8
dW=dU|g5<<(uint(dV)%32)
if dW!=aE<<(uint(dV)%32)|aE{dX=dW
dY=dU
goto u
}
aF=f+3
d6=f+2
bH:bK=1
bL=0
if uint32(aD)<=uint32(aF){goto bI
}
hf=int32(*_u8(a,uint32(f)+2))
bM=aF
bN=d6
bJ:hg=int32(*_u8(a,uint32(bN)))
if hf!=hg{goto bK
}
d7=1
bO=bM+d7
if uint32(bO)<uint32(aD){bM=bO
bN=bN+d7
goto bJ
}
i=bO
l=bL
p=bK
c:if ab!=0{goto bL
}
n=F-1
bM:bQ=i-3
P=bQ-f
if uint32(l)<=8190{goto bN
}
ef=p+57344
if uint32(P)<=6{goto bO
}
eg=255
*_u8(a,uint32(n))=uint8(eg)
bT=n+1
eh=P-7
if uint32(eh)<uint32(eg){goto bP
}
ei=i-f-265
aJ=base.I32_div_u_s(ei,int32(255))
ej=aJ+1
if ej!=0{goto bQ
}
bR:ek=aJ*-255+ei
ac=bT+aJ
el=n+aJ+2
bS: *_u8(a,uint32(el))=uint8(ek)
*_u8(a,uint32(ac)+4)=uint8(p)
hF=int32(uint32(ef)>>8)
*_u8(a,uint32(ac)+3)=uint8(hF)
hG=255
*_u8(a,uint32(ac)+2)=uint8(hG)
ad=ac+5
l:hH=int32(*_u8(a,uint32(bQ)))
bU=2
bV=i-bU
em=int32(*_u8(a,uint32(bV)))
aK=8
en=hH|em<<(uint(aK)%32)
eo=3
ep=1
bW=i-ep
hI=int32(*_u8(a,uint32(bW)))
eq=8191
*_i32(a,uint32(O+(int32(uint32(en)>>(uint(eo)%32))^(hI<<(uint(aK)%32)|em)^en)&eq<<(uint(bU)%32)))=bQ
hJ=int32(*_u8(a,uint32(bV)))
er=int32(*_u8(a,uint32(bW)))
es=hJ|er<<(uint(aK)%32)
hK=int32(*_u8(a,uint32(i)))
*_i32(a,uint32(O+(int32(uint32(es)>>(uint(eo)%32))^(hK<<(uint(aK)%32)|er)^es)&eq<<(uint(bU)%32)))=bV
hL=31
*_u8(a,uint32(ad))=uint8(hL)
aL=bW
bX=0
bY=ad+ep
bT:if uint32(aL)<uint32(aC-12){f=aL
F=bY
ab=bX
goto bF
}
bZ=aL
b0=bY
b1=bX
goto bA
e: *_u8(a,uint32(F))=uint8(d2)
et=ab+1
if et!=32{goto bU
}
hM=31
*_u8(a,uint32(F)+1)=uint8(hM)
eu=0
ev=F+2
bV:aL=d1
bX=eu
bY=ev
goto bT
v:hh=int32(*_u8(a,uint32(w)))
hi=int32(*_u8(a,uint32(k)))
if hh!=hi{goto bW
}
hj=int32(*_u8(a,uint32(w)+1))
hk=int32(*_u8(a,uint32(k)+1))
if hj!=hk{goto bX
}
hl=int32(*_u8(a,uint32(w)+2))
hm=int32(*_u8(a,uint32(k)+2))
if hl!=hm{goto bY
}
hn=int32(*_u8(a,uint32(w)+3))
ho=int32(*_u8(a,uint32(k)+3))
if hn!=ho{goto bZ
}
hp=int32(*_u8(a,uint32(w)+4))
hq=int32(*_u8(a,uint32(k)+4))
if hp!=hq{goto b0
}
hr=int32(*_u8(a,uint32(w)+5))
hs=int32(*_u8(a,uint32(k)+5))
if hr!=hs{goto b1
}
ht=int32(*_u8(a,uint32(w)+6))
hu=int32(*_u8(a,uint32(k)+6))
if ht!=hu{goto b2
}
aG=k+8
hv=int32(*_u8(a,uint32(w)+7))
hw=int32(*_u8(a,uint32(k)+7))
if hv!=hw{i=aG
l=u
p=r
goto c
}
if uint32(aD)<=uint32(aG){i=aG
l=u
p=r
goto c
}
aH=aG
bP=w+8
b3:hx=int32(*_u8(a,uint32(bP)))
hy=int32(*_u8(a,uint32(aH)))
if hx==hy{goto b4
}
b5:i=aH+1
l=u
p=r
goto c
u:dZ=dY<<8|aE
d0=O+(int32(uint32(dZ)>>3)^dX^dZ)&8191<<2
I= *_i32(a,uint32(d0))
*_i32(a,uint32(d0))=f
d1=f+1
d2=int32(*_u8(a,uint32(f)))
r=f-I
if uint32(r-73725)<4294893572{goto e
}
g6=int32(*_u8(a,uint32(I)))
if g6!=d2&255{goto e
}
g7=int32(*_u8(a,uint32(I)+1))
g8=int32(*_u8(a,uint32(d1)))
if g7!=g8{goto e
}
g9=int32(*_u8(a,uint32(I)+2))
ha=int32(*_u8(a,uint32(f)+2))
if g9!=ha{goto e
}
bJ=I+3
if 8191<=uint32(r){goto b6
}
d4=f+3
d5=r-1
if d5!=0{k=d4
w=bJ
u=d5
goto v
}
aF=d4
d6=bJ
goto bH
bG:dT=int32(*_u8(a,uint32(f)+1))
g4=int32(*_u8(a,uint32(f)+2))
dX=dT|g4<<8
dY=dT
goto u
b6:hb=int32(*_u8(a,uint32(f)+3))
hc=int32(*_u8(a,uint32(bJ)))
if hb!=hc{goto e
}
hd=int32(*_u8(a,uint32(f)+4))
he=int32(*_u8(a,uint32(I)+4))
if hd!=he{goto e
}
d3=5
k=f+d3
w=I+d3
u=r-1
goto v
bI:i=aF
l=bL
p=bK
goto c
bK:i=bM
l=bL
p=bK
goto c
bW:i=k+1
l=u
p=r
goto c
bX:i=k+2
l=u
p=r
goto c
bY:i=k+3
l=u
p=r
goto c
bZ:i=k+4
l=u
p=r
goto c
b0:i=k+5
l=u
p=r
goto c
b1:i=k+6
l=u
p=r
goto c
b2:i=k+7
l=u
p=r
goto c
b4:d8=1
d9=aH+d8
if uint32(d9)<uint32(aD){aH=d9
bP=bP+d8
goto b3
}
goto b5
bL:hz=ab-1
*_u8(a,uint32(ab^-1+F))=uint8(hz)
n=F
goto bM
bN:if uint32(P)<=6{goto b7
}
hB=int32(uint32(l)>>8)|224
*_u8(a,uint32(n))=uint8(hB)
bR=n+1
ea=P-7
if uint32(ea)<255{goto b8
}
eb=i-f-265
aI=base.I32_div_u_s(eb,int32(255))
ec=aI+1
if ec!=0{goto b9
}
ca:ed=aI*-255+eb
bS=bR+aI
ee=n+aI+2
cb: *_u8(a,uint32(ee))=uint8(ed)
*_u8(a,uint32(bS)+2)=uint8(l)
ad=bS+3
goto l
b7: *_u8(a,uint32(n)+1)=uint8(l)
hA=P<<5|int32(uint32(l)>>8)
*_u8(a,uint32(n))=uint8(hA)
ad=n+2
goto l
b8:ed=ea
bS=n
ee=bR
goto cb
b9:base.MemoryFill(m,bR,int32(255),ec)
goto ca
bO: *_u8(a,uint32(n)+3)=uint8(p)
hC=255
*_u8(a,uint32(n)+1)=uint8(hC)
hD=int32(uint32(ef)>>8)
*_u8(a,uint32(n)+2)=uint8(hD)
hE=P<<5|31
*_u8(a,uint32(n))=uint8(hE)
ad=n+4
goto l
bP:ek=eh
ac=n
el=bT
goto bS
bQ:base.MemoryFill(m,bT,int32(255),ej)
goto bR
bU:eu=et
ev=F+1
goto bV
bB:b2=bZ
ae=b0
ex=b1
cc:hN=int32(*_u8(a,uint32(b2)))
*_u8(a,uint32(ae))=uint8(hN)
ey=ex+1
if ey!=32{goto cd
}
hO=31
*_u8(a,uint32(ae)+1)=uint8(hO)
b3=0
b4=ae+2
ce:ez=b2+1
if uint32(ez)<=uint32(ew){b2=ez
ae=b4
ex=b3
goto cc
}
aM=b4
aN=b3
goto bC
cd:b3=ey
b4=ae+1
goto ce
bD:hP=aN-1
*_u8(a,uint32(aN^-1+aM))=uint8(hP)
eA=aM
goto bE
aT:eC=1
b5=d
b6=g+eC
cf:hT=int32(*_u8(a,uint32(b5)))
*_u8(a,uint32(b6))=uint8(hT)
eD=1
eE=b5+eD
if uint32(eE)<=uint32(aC-eC){b5=eE
b6=b6+eD
goto cf
}
goto aU
aW:G=0
aO=c8
aP=bi
goto k
aJ:eU=eT
goto aK
aL:eF=base.I32_wrap_i64(eU)
goto aM
aN:eH=eG
goto aO
aP:eI=as
goto aQ
o:Fn11415(m,g)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
x=e
y=b
goto d
p:ai=Fn11462(m,G&-8+32)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
*_i32(a,uint32(ai)+16)=ag
*_i64(a,uint32(ai)+8)=0
*_i64(a,uint32(ai))=94489280513
eJ= *_i32(a,uint32(e)+16)
if uint32(ag)<uint32(eJ){goto cg
}
eK=eJ
ch:eL=eK+1
if eL!=0{goto ci
}
cj:h5=int32(*_u8(a,uint32(e)+4))
if h5&64==0{goto ck
}
cl:J=ai
goto K
cg:eK=ag
goto ch
ci:eM=20
base.MemoryCopy(m,ai+eM,e+eM,eL)
goto cj
ck:h6= *_i32(a,uint32(e))
*_i32(a,uint32(e))=h6-1
goto cl
L:base.MemoryCopy(m,J+24,g,G)
goto M
}
func Fn7713(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,ca,b,d,aC,aD,ae,f,e,j,g,h,i,aE,cb,cc int32
var cd,c,ce,aF,cf,cg,aG,aH,L,ch,aI,aJ,ci,aK,aL,cj int32
var ck,cl,aM,l,cm,V,cn,N,co,aN,aO,cp,aP,aQ,cq,cr int32
var cs,aR,n,ct,aS,cu,cv,cw,cx,cy,cz,cA,cB,cC,O,cD int32
var aT,aU,cE,aV,aW,cF,cG,cH,aX,o,cI,aY,cJ,cK,cL,cM int32
var C,cN,aZ,a0,cO,a1,a2,cP,cQ,cR,a3,p,cS,cT,a4,cU int32
var cV,cW,cX,P,cY,a5,a6,cZ,a7,a8,c0,c1,c2,a9,q,c3 int32
var af,W,c4,an,X,ao,c5,ap,ba,c6,bb,bc,bd,be,Y,bf int32
var bg,c7,aq,Z,c8,bh,c9,ar,bi,da,bj,bk,db,dc,dd,de int32
var Q,df,bl,bm,dg,bn,bo,dh,di,dj,bp,r,dk,bq,dl,br int32
var aa,dm,R,dn,bs,bt,do,bu,bv,dp,dq,dr,bw,s,ds,dt int32
var S,du,bx,by,dv,bz,bA,dw,dx,dy,bB,t,dz,dA,T,dB int32
var bC,bD,dC,bE,bF,dD,dE,dF,bG,u,dG,dH,as,bH,dI,D int32
var at,dJ,bI,au,bJ,ag,ah,bK,dK,dL,bL,av,bM,aw,z,dM int32
var bN,bO,dN,bP,bQ,dO,dP,dQ,bR,v,dR,dS,dT,E,ab,dU int32
var dV,dW,dX,bS,dY,dZ,bT,d0,bU,d1,bV,d2,d3,d4,bW,bX int32
var F,A,w,G,y,H,I,J,bY,d5,bZ,d6,d7,b0,b1,d8 int32
var d9,ac,ai,U,aj,ax,ak,al,am,ea,eb,ec,ed,ee,ef,eg int32
var eh,ei,b2,b3,ay,b4,b5,ej,az,ek,el,em,en,eo,ep,eq int32
var er,es int32
var k,b6,b7,b8,et,eu,ad,b9,ev,ew,aA,ex,ey,K,B,aB int64
var ez,eA int64
_,_,_,_,_=dX,dZ,d0,d3,ev
x=0
ca=m.G0
b=ca-416
m.G0=b
d=l0+16
aC= -1
aD=x
ae=x
f=x
e=x
j=x
g=x
h=x
i=x
k=0
aE=x
y:if aC==1{goto z
}
*_i32(a,uint32(b)+368)=0
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=ae
*_i32(a,uint32(b)+412)=d
cb= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+180)=b+368
*_i32(a,uint32(b)+176)=b+364
cc=Fn11538(m,cb,8821677,b+176)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc== -1{goto r
}
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=ae
*_i32(a,uint32(b)+412)=d
c=Fn11443(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aF=0
base.MemoryFill(m,c,aF,int32(96))
*_i32(a,uint32(c)+80)=1
cf=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
cg=int32(*(*uint8)(unsafe.Add(a,_consts[12])))
if cg!=0{goto A
}
aG=aF
B:b6=base.I64_extend8_s(base.I64_extend_i32_u(aG))
aH= *_i32(a,uint32(b)+368)
if aH!=0{goto C
}
cz= *_i32(a,uint32(b)+364)
if cz!=0{goto D
}
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
Fn11511(m,2,8793435,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
b: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
Fn7705(m,c)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
r:m.G0=b+416
return
a:ei=int32(m.ExcTag)
ez=int64(m.ExcVals[0])
m.ExcPending=0
if ei==0{goto E
}
m.ExcPending=1
F:return
G: *(*int32)(unsafe.Add(a,_consts[13]))=y
*_i32(a,uint32(b)+372)=y
*_i32(a,uint32(b)+376)=G
*_i32(a,uint32(b)+380)=H
*_i32(a,uint32(b)+384)=I
*_u8(a,uint32(b)+391)=uint8(J)
*_i64(a,uint32(b)+392)=B
*_i32(a,uint32(b)+404)=F
*_i32(a,uint32(b)+412)=A
*_i32(a,uint32(b)+408)=w
ee= *_i32(a,uint32(w)+68)
Fn15129(m,ee)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(w)+68)=0
*_i32(a,uint32(b)+372)=y
*_i32(a,uint32(b)+376)=G
*_i32(a,uint32(b)+380)=H
*_i32(a,uint32(b)+384)=I
*_u8(a,uint32(b)+391)=uint8(J)
*_i64(a,uint32(b)+392)=B
*_i32(a,uint32(b)+404)=F
*_i32(a,uint32(b)+408)=w
*_i32(a,uint32(b)+412)=A
Fn13860(m)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:if ac!=0{goto H
}
I:ed= *_i32(a,uint32(ai))
*_i32(a,uint32(ed-8))=U
*(*uint8)(unsafe.Add(a,_consts[14]))=uint8(am)
*(*int32)(unsafe.Add(a,_consts[15]))=al
*(*int32)(unsafe.Add(a,_consts[16]))=aj
*(*int32)(unsafe.Add(a,_consts[17]))=ak
goto r
s:if bY!=0{goto G
}
*_i32(a,uint32(b)+372)=y
*_i32(a,uint32(b)+376)=G
*_i32(a,uint32(b)+380)=H
*_i32(a,uint32(b)+384)=I
*_u8(a,uint32(b)+391)=uint8(J)
*_i64(a,uint32(b)+392)=B
*_i32(a,uint32(b)+404)=F
*_i32(a,uint32(b)+408)=w
*_i32(a,uint32(b)+412)=A
d5= *_i32(a,uint32(b)+364)
bZ=Fn7639(m,A,d5+20,B)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[13]))=y
*_i32(a,uint32(w))=bZ
d7= *_i32(a,uint32(w)+64)
if d7!=0{ac=F
ai=A
U=w
aj=G
ax=y
ak=H
al=I
am=J
aB=B
goto n
}
*_i32(a,uint32(b)+372)=y
*_i32(a,uint32(b)+376)=G
*_i32(a,uint32(b)+380)=H
*_i32(a,uint32(b)+384)=I
*_u8(a,uint32(b)+391)=uint8(J)
*_i64(a,uint32(b)+392)=B
*_i32(a,uint32(b)+404)=F
*_i32(a,uint32(b)+408)=w
*_i32(a,uint32(b)+412)=A
b0= *_i32(a,uint32(bZ)+80)
if b0!=0{goto J
}
b1=9437401
K:d8=Fn11471(m,b1)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(w)+64)=d8
ac=F
ai=A
U=w
aj=G
ax=y
ak=H
al=I
am=J
aB=B
goto n
z:F=j
A=aD
w=ae
G=f
y=e
H=g
I=h
J=i
bY=aE
B=k
goto s
A:aG=cf
goto B
m: *_i32(a,uint32(c)+56)=2
*_i32(a,uint32(c)+52)=ab
dU=0
*_u8(a,uint32(c)+8)=uint8(dU)
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=K
*_i32(a,uint32(b)+404)=E
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
dV=Fn13254(m)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
dX=27997736
bS=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
dY=1
*(*uint8)(unsafe.Add(a,_consts[14]))=uint8(dY)
dZ=27997712
bT= *(*int32)(unsafe.Add(a,_consts[15]))
*(*int32)(unsafe.Add(a,_consts[15]))=8654770
*_i32(a,uint32(c)+4)=dV
d0=27997720
bU= *(*int32)(unsafe.Add(a,_consts[17]))
d1= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[17]))=d1
bV= *(*int32)(unsafe.Add(a,_consts[16]))
d2= *_i32(a,uint32(b)+364)
if d2==0{goto L
}
d3=28089328
d4= *(*int32)(unsafe.Add(a,_consts[13]))
*(*int32)(unsafe.Add(a,_consts[13]))=b+192
bW=b+192
bX=b+188
if bX==0{goto M
}
*_i32(a,uint32(bW)+4)=1
*_i32(a,uint32(bW))=bX
F=E
A=d
w=c
G=bV
y=d4
H=bU
I=bT
J=bS
bY=0
B=K
goto s
t: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
cC= *_i32(a,uint32(b)+368)
O=Fn13251(m,cC,8640282,5)
a=m.M
if O!=0{goto N
}
O: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
cM= *_i32(a,uint32(b)+368)
C=Fn13251(m,cM,8857443,8)
a=m.M
if C!=0{goto P
}
Q: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
cX= *_i32(a,uint32(b)+368)
P=Fn13251(m,cX,8694890,8)
a=m.M
if P!=0{goto R
}
S: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
de= *_i32(a,uint32(b)+368)
Q=Fn13251(m,de,8694988,7)
a=m.M
if Q!=0{goto T
}
aa=0
U: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
dm= *_i32(a,uint32(b)+368)
R=Fn13251(m,dm,8587772,8)
a=m.M
if R!=0{goto V
}
W: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
dt= *_i32(a,uint32(b)+368)
S=Fn13251(m,dt,8800090,10)
a=m.M
if S!=0{goto X
}
ad=b6
Y: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
dA= *_i32(a,uint32(b)+368)
T=Fn13251(m,dA,8550648,11)
a=m.M
if T!=0{goto Z
}
aa: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
bH= *_i32(a,uint32(b)+368)
dI= *(*int32)(unsafe.Add(a,_consts[3]))
D= *_i32(a,uint32(dI)+124)
b9= *_i64(a,uint32(D)+8)
if b9==0{goto ab
}
aA=b9
ac:at= *_i32(a,uint32(bH)+16)
dJ= *_i32(a,uint32(bH)+12)
bI= *_i32(a,uint32(at+(dJ|base.I32_wrap_i64(aA))<<2))
if bI== -1{goto ad
}
au=bI+at
bJ= *_i32(a,uint32(au)+24)
if bJ==D{aw=au
goto u
}
ag=au
ah=bJ
ae:ex= *_i64(a,uint32(ag)+16)
if ex!=aA{goto o
}
if ah==0{goto o
}
bK= *_i32(a,uint32(ah)+16)
dK= *_i32(a,uint32(D)+16)
if bK!=dK{goto o
}
dL=Fn37983(m,ah+20,D+20,bK)
a=m.M
if dL==0{aw=ag
goto u
}
o:bL= *_i32(a,uint32(ag)+12)
if bL== -1{goto af
}
av=bL+at
bM= *_i32(a,uint32(av)+24)
if bM!=D{ag=av
ah=bM
goto ae
}
aw=av
u:z=aw
v:if z==0{E=aa
K=ad
ab=V
goto m
}
dM=int32(*_u8(a,uint32(z)+8))
switch dM-2{case 0:goto ag
case 1:goto ah
case 2:goto ai
default:}
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
bN=int32(*_u8(a,uint32(z)+8))
if bN==10{goto aj
}
bP=z
bQ=bN
ak:switch bQ&255-2{case 0,1,16:goto al
case 2:goto am
case 3:goto an
case 4:goto ao
case 5:goto ap
case 6:goto aq
case 7:goto ar
case 8,9,13,15:goto as
case 10:goto at
case 11:goto au
case 12:goto av
case 14:goto aw
case 17:goto ax
default:bR=8793884
}
ay:v=bR
c: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b))=v
Fn11510(m,2,8755586,b)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto b
az: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
Fn11511(m,2,9404792,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto b
C: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
L=Fn13251(m,aH,8740492,12)
a=m.M
if L!=0{goto aA
}
V=1
aB: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
cn= *_i32(a,uint32(b)+368)
N=Fn13251(m,cn,8814545,3)
a=m.M
if N!=0{goto aC
}
cx= *_i32(a,uint32(b)+364)
if cx!=0{goto t
}
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
Fn11511(m,2,8793435,0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
aA:ch=int32(*_u8(a,uint32(L)+8))
if ch!=4{goto aD
}
b7= *_i64(a,uint32(L))
b8=1
if uint64(b8)<uint64(b7-b8){goto az
}
V=base.I32_wrap_i64(b7)
goto aB
aD: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
aI=int32(*_u8(a,uint32(L)+8))
if aI==10{goto aE
}
aK=L
aL=aI
aF:switch aL&255-2{case 0,1,16:goto aG
case 2:goto aH
case 3:goto aI
case 4:goto aJ
case 5:goto aK
case 6:goto aL
case 7:goto aM
case 8,9,13,15:goto aN
case 10:goto aO
case 11:goto aP
case 12:goto aQ
case 14:goto aR
case 17:goto aS
default:aM=8793884
}
aT:l=aM
d: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+160)=l
Fn11510(m,2,8752977,b+160)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
aG:aM=8787396
goto aT
aN:base.Wasm_trap_unreachable()
for{}
aS:l=8524527
goto d
aR:l=9023364
goto d
aQ:l=9017202
goto d
aK:l=8423666
goto d
aP:l=8952703
goto d
aO:l=8952984
goto d
aM:l=8987399
goto d
aJ:l=8850815
goto d
aI:l=8524692
goto d
aH:l=8482294
goto d
aL:cj= *_i32(a,uint32(aK))
ck= *_i32(a,uint32(cj)+16)
cl= *_i32(a,uint32(ck)+4)
l=cl+20
goto d
aE:aJ= *_i32(a,uint32(L))
ci=int32(*_u8(a,uint32(aJ)+16))
aK=aJ+8
aL=ci
goto aF
aC:co=int32(*_u8(a,uint32(N)+8))
if co!=6{goto aU
}
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
aS= *_i32(a,uint32(N))
cu= *_i32(a,uint32(aS)+16)
cv=Fn11472(m,aS+20,cu)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(c)+64)=cv
goto t
aU: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
aN=int32(*_u8(a,uint32(N)+8))
if aN==10{goto aV
}
aP=N
aQ=aN
aW:switch aQ&255-2{case 0,1,16:goto aX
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
case 17:goto a9
default:aR=8793884
}
ba:n=aR
e: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+144)=n
Fn11510(m,2,8756451,b+144)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto b
aX:aR=8787396
goto ba
a4:base.Wasm_trap_unreachable()
for{}
a9:n=8524527
goto e
a8:n=9023364
goto e
a7:n=9017202
goto e
a1:n=8423666
goto e
a6:n=8952703
goto e
a5:n=8952984
goto e
a3:n=8987399
goto e
a0:n=8850815
goto e
aZ:n=8524692
goto e
aY:n=8482294
goto e
a2:cq= *_i32(a,uint32(aP))
cr= *_i32(a,uint32(cq)+16)
cs= *_i32(a,uint32(cr)+4)
n=cs+20
goto e
aV:aO= *_i32(a,uint32(N))
cp=int32(*_u8(a,uint32(aO)+16))
aP=aO+8
aQ=cp
goto aW
D:E=0
K=b6
ab=1
goto m
N:cD=int32(*_u8(a,uint32(O)+8))
if cD!=6{goto bb
}
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
aY= *_i32(a,uint32(O))
cJ= *_i32(a,uint32(aY)+16)
cK=Fn11472(m,aY+20,cJ)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(c)+60)=cK
goto O
bb: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
aT=int32(*_u8(a,uint32(O)+8))
if aT==10{goto bc
}
aV=O
aW=aT
bd:switch aW&255-2{case 0,1,16:goto be
case 2:goto bf
case 3:goto bg
case 4:goto bh
case 5:goto bi
case 6:goto bj
case 7:goto bk
case 8,9,13,15:goto bl
case 10:goto bm
case 11:goto bn
case 12:goto bo
case 14:goto bp
case 17:goto bq
default:aX=8793884
}
br:o=aX
f: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+128)=o
Fn11510(m,2,8756403,b+128)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
be:aX=8787396
goto br
bl:base.Wasm_trap_unreachable()
for{}
bq:o=8524527
goto f
bp:o=9023364
goto f
bo:o=9017202
goto f
bi:o=8423666
goto f
bn:o=8952703
goto f
bm:o=8952984
goto f
bk:o=8987399
goto f
bh:o=8850815
goto f
bg:o=8524692
goto f
bf:o=8482294
goto f
bj:cF= *_i32(a,uint32(aV))
cG= *_i32(a,uint32(cF)+16)
cH= *_i32(a,uint32(cG)+4)
o=cH+20
goto f
bc:aU= *_i32(a,uint32(O))
cE=int32(*_u8(a,uint32(aU)+16))
aV=aU+8
aW=cE
goto bd
P:cN=int32(*_u8(a,uint32(C)+8))
if cN!=6{goto bs
}
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
cT= *_i32(a,uint32(C))
a4=Fn15124(m,cT+20)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if a4==0{goto bt
}
*_i32(a,uint32(c)+68)=a4
goto Q
bs: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
aZ=int32(*_u8(a,uint32(C)+8))
if aZ==10{goto bu
}
a1=C
a2=aZ
bv:switch a2&255-2{case 0,1,16:goto bw
case 2:goto bx
case 3:goto by
case 4:goto bz
case 5:goto bA
case 6:goto bB
case 7:goto bC
case 8,9,13,15:goto bD
case 10:goto bE
case 11:goto bF
case 12:goto bG
case 14:goto bH
case 17:goto bI
default:a3=8793884
}
bJ:p=a3
g: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+112)=p
Fn11510(m,2,8756497,b+112)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto b
bw:a3=8787396
goto bJ
bD:base.Wasm_trap_unreachable()
for{}
bI:p=8524527
goto g
bH:p=9023364
goto g
bG:p=9017202
goto g
bA:p=8423666
goto g
bF:p=8952703
goto g
bE:p=8952984
goto g
bC:p=8987399
goto g
bz:p=8850815
goto g
by:p=8524692
goto g
bx:p=8482294
goto g
bB:cP= *_i32(a,uint32(a1))
cQ= *_i32(a,uint32(cP)+16)
cR= *_i32(a,uint32(cQ)+4)
p=cR+20
goto g
bu:a0= *_i32(a,uint32(C))
cO=int32(*_u8(a,uint32(a0)+16))
a1=a0+8
a2=cO
goto bv
bt: *_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
cV= *_i32(a,uint32(C))
*_i32(a,uint32(b)+96)=cV+20
Fn11511(m,2,8760040,b+96)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto b
R:cY=int32(*_u8(a,uint32(P)+8))
if cY!=7{goto bK
}
af= *_i32(a,uint32(P))
W= *_i32(a,uint32(af)+20)
if W==0{goto w
}
c4= *_i32(a,uint32(af)+8)
an=c4&4
X= *_i32(a,uint32(af)+16)
ao=0
if W&1==ao{goto bL
}
if an!=0{goto bM
}
c5= *_i32(a,uint32(X)+24)
ap=c5
ba=X+32
bN:c6=int32(*_u8(a,uint32(X)+8))
if ap!=0{goto bO
}
bb=c6
bP:if bb!=0{goto p
}
bc=ba
bd=ap
be=W-1
bQ:if W==1{goto w
}
Y=bc
bf=bd
bg=be
bR:if an!=0{goto bS
}
c7= *_i32(a,uint32(Y)+24)
aq=c7
Z=Y+32
bT:c8=int32(*_u8(a,uint32(Y)+8))
if aq!=0{goto bU
}
bh=c8
bV:if bh!=0{goto p
}
if an!=0{goto bW
}
c9= *_i32(a,uint32(Z)+24)
ar=c9
bi=Z+32
bX:da=int32(*_u8(a,uint32(Z)+8))
if ar!=0{goto bY
}
bj=da
bZ:if bj!=0{goto p
}
bk=bg-2
if bk!=0{Y=bi
bf=ar
bg=bk
goto bR
}
w: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
dc=Fn13279(m,af)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(c)+72)=dc
goto S
bK: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
a5=int32(*_u8(a,uint32(P)+8))
if a5==10{goto b0
}
a7=P
a8=a5
b1:switch a8&255-2{case 0,1,16:goto b2
case 2:goto b3
case 3:goto b4
case 4:goto b5
case 5:goto b6
case 6:goto b7
case 7:goto b8
case 8,9,13,15:goto b9
case 10:goto ca
case 11:goto cb
case 12:goto cc
case 14:goto cd
case 17:goto ce
default:a9=8793884
}
cf:q=a9
h: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+80)=q
Fn11510(m,2,8751671,b+80)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto b
b2:a9=8787396
goto cf
b9:base.Wasm_trap_unreachable()
for{}
ce:q=8524527
goto h
cd:q=9023364
goto h
cc:q=9017202
goto h
b6:q=8423666
goto h
cb:q=8952703
goto h
ca:q=8952984
goto h
b8:q=8987399
goto h
b5:q=8850815
goto h
b4:q=8524692
goto h
b3:q=8482294
goto h
b7:c0= *_i32(a,uint32(a7))
c1= *_i32(a,uint32(c0)+16)
c2= *_i32(a,uint32(c1)+4)
q=c2+20
goto h
b0:a6= *_i32(a,uint32(P))
cZ=int32(*_u8(a,uint32(a6)+16))
a7=a6+8
a8=cZ
goto b1
p: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
Fn11511(m,2,8423238,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto b
bL:bc=X
bd=ao
be=W
goto bQ
bM:ap=ao
ba=X+16
goto bN
bO:bb=0
goto bP
bS:aq=bf
Z=Y+16
goto bT
bU:bh=0
goto bV
bW:ar=aq
bi=Z+16
goto bX
bY:bj=0
goto bZ
T:df=int32(*_u8(a,uint32(Q)+8))
if df!=7{goto cg
}
bq= *_i32(a,uint32(Q))
dl= *_i32(a,uint32(bq)+24)
if dl!=0{goto ch
}
br=0
ci:aa=br
goto U
cg: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
bl=int32(*_u8(a,uint32(Q)+8))
if bl==10{goto cj
}
bn=Q
bo=bl
ck:switch bo&255-2{case 0,1,16:goto cl
case 2:goto cm
case 3:goto cn
case 4:goto co
case 5:goto cp
case 6:goto cq
case 7:goto cr
case 8,9,13,15:goto cs
case 10:goto ct
case 11:goto cu
case 12:goto cv
case 14:goto cw
case 17:goto cx
default:bp=8793884
}
cy:r=bp
i: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+64)=r
Fn11510(m,2,8751748,b- -64)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto b
cl:bp=8787396
goto cy
cs:base.Wasm_trap_unreachable()
for{}
cx:r=8524527
goto i
cw:r=9023364
goto i
cv:r=9017202
goto i
cp:r=8423666
goto i
cu:r=8952703
goto i
ct:r=8952984
goto i
cr:r=8987399
goto i
co:r=8850815
goto i
cn:r=8524692
goto i
cm:r=8482294
goto i
cq:dh= *_i32(a,uint32(bn))
di= *_i32(a,uint32(dh)+16)
dj= *_i32(a,uint32(di)+4)
r=dj+20
goto i
cj:bm= *_i32(a,uint32(Q))
dg=int32(*_u8(a,uint32(bm)+16))
bn=bm+8
bo=dg
goto ck
ch:br=bq
goto ci
V:dn=int32(*_u8(a,uint32(R)+8))
if dn==4{et= *_i64(a,uint32(R))
*_u32(a,uint32(c)+76)=uint32(et)
goto W
}
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
bs=int32(*_u8(a,uint32(R)+8))
if bs==10{goto cz
}
bu=R
bv=bs
cA:switch bv&255-2{case 0,1,16:goto cB
case 2:goto cC
case 3:goto cD
case 4:goto cE
case 5:goto cF
case 6:goto cG
case 7:goto cH
case 8,9,13,15:goto cI
case 10:goto cJ
case 11:goto cK
case 12:goto cL
case 14:goto cM
case 17:goto cN
default:bw=8793884
}
cO:s=bw
j: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+48)=s
Fn11510(m,2,8752929,b+48)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto b
cB:bw=8787396
goto cO
cI:base.Wasm_trap_unreachable()
for{}
cN:s=8524527
goto j
cM:s=9023364
goto j
cL:s=9017202
goto j
cF:s=8423666
goto j
cK:s=8952703
goto j
cJ:s=8952984
goto j
cH:s=8987399
goto j
cE:s=8850815
goto j
cD:s=8524692
goto j
cC:s=8482294
goto j
cG:dp= *_i32(a,uint32(bu))
dq= *_i32(a,uint32(dp)+16)
dr= *_i32(a,uint32(dq)+4)
s=dr+20
goto j
cz:bt= *_i32(a,uint32(R))
do=int32(*_u8(a,uint32(bt)+16))
bu=bt+8
bv=do
goto cA
X:du=int32(*_u8(a,uint32(S)+8))
if du==4{eu= *_i64(a,uint32(S))
ad=eu
goto Y
}
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
bx=int32(*_u8(a,uint32(S)+8))
if bx==10{goto cP
}
bz=S
bA=bx
cQ:switch bA&255-2{case 0,1,16:goto cR
case 2:goto cS
case 3:goto cT
case 4:goto cU
case 5:goto cV
case 6:goto cW
case 7:goto cX
case 8,9,13,15:goto cY
case 10:goto cZ
case 11:goto c0
case 12:goto c1
case 14:goto c2
case 17:goto c3
default:bB=8793884
}
c4:t=bB
k: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+32)=t
Fn11510(m,2,8753029,b+32)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto b
cR:bB=8787396
goto c4
cY:base.Wasm_trap_unreachable()
for{}
c3:t=8524527
goto k
c2:t=9023364
goto k
c1:t=9017202
goto k
cV:t=8423666
goto k
c0:t=8952703
goto k
cZ:t=8952984
goto k
cX:t=8987399
goto k
cU:t=8850815
goto k
cT:t=8524692
goto k
cS:t=8482294
goto k
cW:dw= *_i32(a,uint32(bz))
dx= *_i32(a,uint32(dw)+16)
dy= *_i32(a,uint32(dx)+4)
t=dy+20
goto k
cP:by= *_i32(a,uint32(S))
dv=int32(*_u8(a,uint32(by)+16))
bz=by+8
bA=dv
goto cQ
Z:dB=int32(*_u8(a,uint32(T)+8))
switch dB-2{case 0:as=0
goto q
case 1:goto c5
case 2:goto c6
default:}
*_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
bC=int32(*_u8(a,uint32(T)+8))
if bC==10{goto c7
}
bE=T
bF=bC
c8:switch bF&255-2{case 0,1,16:goto c9
case 2:goto da
case 3:goto db
case 4:goto dc
case 5:goto dd
case 6:goto de
case 7:goto df
case 8,9,13,15:goto dg
case 10:goto dh
case 11:goto di
case 12:goto dj
case 14:goto dk
case 17:goto dl
default:bG=8793884
}
dm:u=bG
l: *_i32(a,uint32(b)+376)=f
*_i32(a,uint32(b)+372)=e
*_i32(a,uint32(b)+380)=g
*_i32(a,uint32(b)+384)=h
*_u8(a,uint32(b)+391)=uint8(i)
*_i64(a,uint32(b)+392)=k
*_i32(a,uint32(b)+404)=j
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+16)=u
Fn11510(m,2,8755534,b+16)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto b
q: *_i32(a,uint32(c)+80)=as
goto aa
c6:dH= *_i32(a,uint32(T))
as=dH
goto q
c5:as=1
goto q
c9:bG=8787396
goto dm
dg:base.Wasm_trap_unreachable()
for{}
dl:u=8524527
goto l
dk:u=9023364
goto l
dj:u=9017202
goto l
dd:u=8423666
goto l
di:u=8952703
goto l
dh:u=8952984
goto l
df:u=8987399
goto l
dc:u=8850815
goto l
db:u=8524692
goto l
da:u=8482294
goto l
de:dD= *_i32(a,uint32(bE))
dE= *_i32(a,uint32(dD)+16)
dF= *_i32(a,uint32(dE)+4)
u=dF+20
goto l
c7:bD= *_i32(a,uint32(T))
dC=int32(*_u8(a,uint32(bD)+16))
bE=bD+8
bF=dC
goto c8
ab:ev=Fn13772(m,D)
a=m.M
ew= *_i64(a,uint32(D)+8)
aA=ew
goto ac
ad:z=0
goto v
af:z=0
goto v
ag:dT=0
*_u8(a,uint32(c)+88)=uint8(dT)
E=aa
K=ad
ab=V
goto m
ai:ey= *_i64(a,uint32(z))
*_u8(a,uint32(c)+88)=uint8(base.B2i32(ey!=0))
E=aa
K=ad
ab=V
goto m
ah:dS=1
*_u8(a,uint32(c)+88)=uint8(dS)
E=aa
K=ad
ab=V
goto m
al:bR=8787396
goto ay
as:base.Wasm_trap_unreachable()
for{}
ax:v=8524527
goto c
aw:v=9023364
goto c
av:v=9017202
goto c
ap:v=8423666
goto c
au:v=8952703
goto c
at:v=8952984
goto c
ar:v=8987399
goto c
ao:v=8850815
goto c
an:v=8524692
goto c
am:v=8482294
goto c
aq:dO= *_i32(a,uint32(bP))
dP= *_i32(a,uint32(dO)+16)
dQ= *_i32(a,uint32(dP)+4)
v=dQ+20
goto c
aj:bO= *_i32(a,uint32(z))
dN=int32(*_u8(a,uint32(bO)+16))
bP=bO+8
bQ=dN
goto ak
L:ac=E
ai=d
U=c
aj=bV
ax=e
ak=bU
al=bT
am=bS
aB=K
goto n
M:base.Wasm_trap_unreachable()
for{}
J:b1=b0
goto K
H: *_u8(a,uint32(b)+391)=uint8(am)
ea= *_i32(a,uint32(U))
*_i32(a,uint32(b)+376)=aj
*_i32(a,uint32(b)+372)=ax
*_i32(a,uint32(b)+380)=ak
*_i32(a,uint32(b)+384)=al
*_i64(a,uint32(b)+392)=aB
*_i32(a,uint32(b)+404)=ac
*_i32(a,uint32(b)+408)=U
*_i32(a,uint32(b)+412)=ai
eb=Fn7714(m,ea,ac)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
*_i32(a,uint32(U)+48)=eb
goto I
E:b2=int32(ez)
m.G0=b
b3= *_i32(a,uint32(b2+4))
ay= *_i32(a,uint32(b2))
b4=b+188
b5= *_i32(a,uint32(ay)+4)
if b5==0{goto x
}
if b4==0{goto x
}
ej= *_i32(a,uint32(ay))
if ej==b4{goto dn
}
az=0
do:if az!=0{goto dp
}
Fn14365(m,ay,b3)
a=m.M
es=m.ExcPending
if es!=0{goto F
}
base.Wasm_trap_unreachable()
for{}
x:base.Wasm_trap_unreachable()
for{}
dn:az=b5
goto do
dp:ek= *_i32(a,uint32(b)+412)
el= *_i32(a,uint32(b)+408)
em= *_i32(a,uint32(b)+404)
eA= *_i64(a,uint32(b)+392)
en=int32(*_u8(a,uint32(b)+391))
eo= *_i32(a,uint32(b)+384)
ep= *_i32(a,uint32(b)+380)
eq= *_i32(a,uint32(b)+376)
er= *_i32(a,uint32(b)+372)
aC=az
aD=ek
ae=el
f=eq
e=er
j=em
g=ep
h=eo
i=en
k=eA
aE=b3
goto y
}
func Fn8915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bX,ew,b,aj,ex,aX,w,x,v,y,Q,bY,bZ,o,b0,b1 int32
var F,ey,ez,R,eA,eB,G,eC,eD,b2,b3,eE,eF,ak,b4,eG int32
var b5,al,b6,p,b7,b8,H,eH,eI,S,eJ,eK,I,eL,eM,b9 int32
var ca,eN,eO,am,cb,eP,an,aY,cc,aZ,J,cd,ce,cf,q,cg int32
var ao,eQ,eR,T,eS,eT,K,eU,eV,ch,ci,eW,eX,ap,cj,eY int32
var a0,a1,ck,a2,cl,cm,eZ,e0,a3,e1,aq,cn,co,cp,cq,ar int32
var r,n,L,U,A,as,cr,e2,a4,a5,a6,a7,cs,ct,cu,cv int32
var cw,cx,V,a8,cy,cz,e3,e4,a9,e5,at,cA,cB,cC,ba,W int32
var bb,bc,cD,bd,cE,cF,e6,cG,cH,e7,e8,e9,au,cI,cJ,be int32
var cK,cL,fa,X,Y,cM,B,av,cN,Z,bf,cO,cP,fb,fc,bg int32
var fd,aw,cQ,cR,bh,aa,bi,bj,cS,bk,cT,cU,fe,cV,cW,ff int32
var fg,cX,cY,ax,fh,fi,ay,cZ,c0,c1,c2,c3,c4,c5,c6,c7 int32
var fj,fk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,c8,bv,c9,C int32
var g,l,z,bw,s,az,da,db,D,fl,h,fm,dc,f,e,ab int32
var dd,bx,de,fn,c,fo,df,fp,dg,fq,N,fr,fs,dh,ft,fu int32
var fv,di,fw,fx,fy,fz,aA,fA,aB,dj,by,dk,dl,fB,fC,fD int32
var dm,aC,fE,bz,dn,do,aD,fF,fG,fH,fI,aE,dp,dq,fJ,ac int32
var dr,bA,fK,bB,ds,bC,dt,fL,ad,aF,du,fM,fN,fO,fP,dv int32
var fQ,fR,fS,fT,dw,fU,dx,fV,dy,dz,fW,fX,fY,fZ,dA,dB int32
var dC,f0,f1,dD,f2,f3,aG,f4,bD,bE,aH,bF,bG,bH,dE,f5 int32
var f6,f7,f8,dF,dG,t,dH,aI,f9,ga,ae,gb,gc,O,gd,ge int32
var dI,dJ,gf,gg,aJ,dK,gh,gi,dL,bI,gj,bJ,aK,gk,gl,gm int32
var dM,bK,gn,bL,aL,gp,gq,gr,dN,bM,gs,bN,aM,gt,gu,gv int32
var gw,bO,aN,dO,gx,bP,gy,dP,gz,dQ,bQ,gA,dR,dS,u,dT int32
var aO,gB,gC,af,gD,gE,P,gF,gG,dU,dV,gH,gI,aP,dW,gJ int32
var i,j,k,dX,gK,dY,gL,aQ,ag,ah,aR,aS,aT,bR,dZ,gM int32
var gN,gO,d,gP,gQ,d0,d1 int32
var d2,d3,d4,d5,d6,d7,d8,d9,gR,gS,ai,ea,aU,eb,ec,gT int64
var gU,ed,aV,ee,ef,gV,gW,eg,gX,gY,eh,bS,ei,gZ,g0,ej int64
var bT,ek,g1,g2,el,bU,em,g3,g4,aW,en,eo,ep,eq,bV,er int64
var es,et,bW,eu,ev int64
var g5,g6,E float64
bX=0
ew=m.G0
b=ew-704
m.G0=b
*_i32(a,uint32(b)+180)=bX
aj=Fn11450(m)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
*_i32(a,uint32(aj)+16)=240
*_i64(a,uint32(aj)+8)=0
*_i64(a,uint32(aj))=94489280513
*_i32(a,uint32(b)+176)=aj
if l1!=0{goto y
}
aT=b
z:bR= *_i32(a,uint32(aT)+176)
dZ= *_i32(a,uint32(aT)+180)
*_i32(a,uint32(bR)+16)=dZ
gM=0
*_u8(a,uint32(dZ+bR)+20)=uint8(gM)
d0=bR
d1=aT
A:m.G0=d1+704
return d0
a:return 0
b:gP= *_i32(a,uint32(d)+176)
Fn11415(m,gP)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
d0=0
d1=d
goto A
B:if l4== -1{goto C
}
*_i32(a,uint32(b)+20)=l3+l4
*_i32(a,uint32(b)+16)=l4+aS+1
Fn13879(m,8758940,b+16)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
d=b
goto b
y:aX=b+192|1
w=l0
x=l1
v= -1
y=bX
D:Q=Fn37982(m,w,37,x)
a=m.M
if Q==0{goto E
}
if w==Q{goto F
}
b5= *_i32(a,uint32(b)+180)
al=Q-w
b6=b5+al
p= *_i32(a,uint32(b)+176)
b7= *_i32(a,uint32(p)+16)
if uint32(b6)<uint32(b7){goto G
}
b8=b7
H:H=b8<<1
if uint32(H)<=uint32(b6){b8=H
goto H
}
eH=int32(*_u8(a,uint32(p)+4))
if eH&64!=0{goto h
}
eI= *_i32(a,uint32(p))
if eI!=1{goto h
}
S=Fn11467(m,p,1,H,24)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
*_i64(a,uint32(S)+8)=0
*_i32(a,uint32(S)+16)=H
eK= *_i32(a,uint32(S)+4)
*_i32(a,uint32(S)+4)=eK& -513
am=S
i: *_i32(a,uint32(b)+176)=am
cb=am
I:if al!=0{goto J
}
K:eP= *_i32(a,uint32(b)+180)
*_i32(a,uint32(b)+180)=eP+al
an=Q
aY=w+x-Q
L:cc=1
aZ=aY-cc
J=an+cc
cd=int32(*_u8(a,uint32(an)+1))
if cd==37{goto M
}
a0=32
if uint32((cd|a0-97)&255)<26{goto N
}
a2=0
O:cl=a2+1
cm=int32(*_u8(a,uint32(a2+(an+1))))
if uint32((cm-48)&255)<10{a2=cl
goto O
}
if cm&255!=36{goto P
}
if cl==1{goto Q
}
d2=Fn37979(m,J,b+192,10)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if 2147483646<uint64(d2){goto R
}
a3=base.I32_wrap_i64(d2)
S:if a3<=0{goto T
}
aq= *_i32(a,uint32(b)+192)
if aq!=0{goto U
}
cn=J
V:if aq!=0{goto W
}
co=0
X:cp=aY+co-2
cq=cn+1
ar=a3-1
Y:r=cp
n=cq
L=a0
U=1
A=0
Z:as=int32(*_u8(a,uint32(n)))
switch as-32{case 0,16:goto aa
default:case 7:goto ab
case 10:goto ac
case 11:goto ad
case 13:cs=r
ct=n
cu=0
cv=L
cw=A
goto j
}
if 9<uint32((as-48)&255){goto ae
}
d5=Fn37979(m,n,b+192,10)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if 2147483647<=uint64(d5){goto af
}
au= *_i32(a,uint32(b)+192)
if au!=0{goto ag
}
cI=n
ah:if au!=0{goto ai
}
cJ=0
aj:be=cI
cK=cJ+r
d6=d5
cL=y
ak:fa=int32(*_u8(a,uint32(be)))
X=be
Y=cK
cM=fa
B=cL
av=base.I32_wrap_i64(d6)
al:if cM&255!=46{goto am
}
cN=int32(*_u8(a,uint32(X)+1))
if cN==42{goto an
}
cX=1
cY=Y-cX
ax=X+cX
if 9<uint32((cN-48)&255){goto ao
}
d9=Fn37979(m,ax,b+192,10)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if 2147483647<=uint64(d9){goto ap
}
ay= *_i32(a,uint32(b)+192)
if ay!=0{goto aq
}
cZ=ax
ar:c0=0
if ay!=0{goto as
}
c1=c0
at:c2=cZ
c3=c1+cY
c4=B
c5=1
c6=c0
c7=base.I32_wrap_i64(d9)
au:bv=c2
c9=c3
C=c7
g=L
l=U
z=A
bw=c4
s=av
az=ar
da=c5
db=c6
D=1
av:fl=base.B2i32(az== -1)
h=bw+fl
fm=int32(*_u8(a,uint32(bv)))
dc=base.B2i32(fm==108)
f=c9-dc
e=bv+dc
if az== -1{goto aw
}
ab=az
ax:if l3<=ab{goto ay
}
bx=int32(*_i8(a,uint32(e)))
de=bx&255
if da&base.B2i32(C== -1)==0{goto k
}
switch de-71{case 0,1,32,33:goto k
default:}
Fn13880(m,9277373,0)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
d=b
goto b
az:if 0<=aS{goto B
}
aT=b
goto z
l:goto az
E:bY= *_i32(a,uint32(b)+180)
bZ=bY+x
o= *_i32(a,uint32(b)+176)
b0= *_i32(a,uint32(o)+16)
if uint32(bZ)<uint32(b0){goto aA
}
b1=b0
aB:F=b1<<1
if uint32(F)<=uint32(bZ){b1=F
goto aB
}
ey=int32(*_u8(a,uint32(o)+4))
if ey&64!=0{goto m
}
ez= *_i32(a,uint32(o))
if ez!=1{goto m
}
R=Fn11467(m,o,1,F,24)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
*_i64(a,uint32(R)+8)=0
*_i32(a,uint32(R)+16)=F
eB= *_i32(a,uint32(R)+4)
*_i32(a,uint32(R)+4)=eB& -513
ak=R
n: *_i32(a,uint32(b)+176)=ak
b4=ak
aC:if x!=0{goto aD
}
aE:eG= *_i32(a,uint32(b)+180)
*_i32(a,uint32(b)+180)=eG+x
aS=v
goto l
aA:b4=o
goto aC
m:G=Fn11462(m,(F+28)&-8)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
*_i32(a,uint32(G)+16)=F
*_i64(a,uint32(G))=94489280513
*_i64(a,uint32(G)+8)=0
eD= *_i32(a,uint32(o)+16)
b2=eD+1
if b2!=0{goto aF
}
aG:eE=int32(*_u8(a,uint32(o)+4))
if eE&64!=0{ak=G
goto n
}
eF= *_i32(a,uint32(o))
*_i32(a,uint32(o))=eF-1
ak=G
goto n
aF:b3=20
base.MemoryCopy(m,G+b3,o+b3,b2)
goto aG
aD:base.MemoryCopy(m,b4+bY+20,w,x)
goto aE
F:an=w
aY=x
goto L
G:cb=p
goto I
h:I=Fn11462(m,(H+28)&-8)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
*_i32(a,uint32(I)+16)=H
*_i64(a,uint32(I))=94489280513
*_i64(a,uint32(I)+8)=0
eM= *_i32(a,uint32(p)+16)
b9=eM+1
if b9!=0{goto aH
}
aI:eN=int32(*_u8(a,uint32(p)+4))
if eN&64!=0{am=I
goto i
}
eO= *_i32(a,uint32(p))
*_i32(a,uint32(p))=eO-1
am=I
goto i
aH:ca=20
base.MemoryCopy(m,I+ca,p+ca,b9)
goto aI
J:base.MemoryCopy(m,cb+b5+20,w,al)
goto K
d:if ag!=0{w=aQ
x=ag
v=ah
y=aR
goto D
}
aS=ah
goto l
o: *_i32(a,uint32(b)+32)=dY
Fn13880(m,9595399,b+32)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
d=b
goto b
aJ:if f!=0{dY=0
goto o
}
Fn13880(m,8849088,0)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
d=b
goto b
c:dX=1
aQ=i+dX
ag=j-dX
ah=v
aR=k
goto d
M:ce= *_i32(a,uint32(b)+180)
cf=ce+1
q= *_i32(a,uint32(b)+176)
cg= *_i32(a,uint32(q)+16)
if uint32(cf)<uint32(cg){goto aK
}
ao=cg<<1
eQ=int32(*_u8(a,uint32(q)+4))
if eQ&64!=0{goto p
}
eR= *_i32(a,uint32(q))
if eR!=1{goto p
}
T=Fn11467(m,q,1,ao,24)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
*_i64(a,uint32(T)+8)=0
*_i32(a,uint32(T)+16)=ao
eT= *_i32(a,uint32(T)+4)
*_i32(a,uint32(T)+4)=eT& -513
ap=T
q: *_i32(a,uint32(b)+176)=ap
cj=ap
aL: *_i32(a,uint32(b)+180)=cf
eY=37
*_u8(a,uint32(cj+ce)+20)=uint8(eY)
i=J
j=aZ
k=y
goto c
aK:cj=q
goto aL
p:K=Fn11462(m,(ao+28)&-8)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
*_i32(a,uint32(K)+16)=ao
*_i64(a,uint32(K))=94489280513
*_i64(a,uint32(K)+8)=0
eV= *_i32(a,uint32(q)+16)
ch=eV+1
if ch!=0{goto aM
}
aN:eW=int32(*_u8(a,uint32(q)+4))
if eW&64!=0{ap=K
goto q
}
eX= *_i32(a,uint32(q))
*_i32(a,uint32(q))=eX-1
ap=K
goto q
aM:ci=20
base.MemoryCopy(m,K+ci,q+ci,ch)
goto aN
e:c8=0
bv=bl
c9=bm
C=bn
g=bo
l=bp
z=bq
bw=br
s=bs
az=bt
da=c8
db=bu
D=c8
goto av
N:a1=0
ck=1
bl=J
bm=aZ
bn=a1
bo=a0
bp=ck
bq=a1
br=y
bs=a1
bt= -1
bu=ck
goto e
P:cp=aZ
cq=J
ar= -1
goto Y
Q:Fn13880(m,8395271,0)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
d=b
goto b
R:a3= -1
goto S
T: *_i32(a,uint32(b)+64)=2147483647
Fn13880(m,9099432,b- -64)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
d=b
goto b
U:cn=aq
goto V
W:co=J-aq
goto X
af: *_i32(a,uint32(b)+80)=2147483647
Fn13880(m,9101982,b+80)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
d=b
goto b
aO:Fn13880(m,8660704,0)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
d=b
goto b
ac:V=n+1
a8=0
aP:cy=a8+1
cz=int32(*_u8(a,uint32(a8+V)))
if uint32((cz-48)&255)<10{a8=cy
goto aP
}
if cz&255==36{goto aQ
}
cC=1
ba=V
W=y
bb=y+cC
bc=r-cC
aR:if l3<=W{goto aS
}
bd=l2+W<<4
cE=int32(*_u8(a,uint32(bd)+8))
if cE==10{goto aT
}
cG=bd
cH=cE
aU:if cH&255!=4{goto aV
}
d4= *_i64(a,uint32(cG))
if uint64(d4)<2147483648{be=ba
cK=bc
d6=d4
cL=bb
goto ak
}
*_i32(a,uint32(b)+160)=2147483647
Fn13880(m,9101982,b+160)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
d=b
goto b
j:cx=1
r=cs-cx
n=ct+cx
L=cv
U=cu
A=cw
goto Z
f:cs=a4
ct=a5
cu=U
cv=a6
cw=a7
goto j
aa:a4=r
a5=n
a6=as
a7=A
goto f
ab:if uint32(r)<2{goto aO
}
cr=1
e2=int32(*_u8(a,uint32(n)+1))
a4=r-cr
a5=n+cr
a6=e2
a7=A
goto f
ad:a4=r
a5=n
a6=L
a7=1
goto f
aQ:if cy==1{goto aW
}
d3=Fn37979(m,V,b+192,10)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if 2147483646<uint64(d3){goto aX
}
a9=base.I32_wrap_i64(d3)
aY:if a9<=0{goto aZ
}
at= *_i32(a,uint32(b)+192)
if at!=0{goto a0
}
cA=V
a1:if at!=0{goto a2
}
cB=0
a3:ba=cA+1
W=a9-1
bb=y
bc=r+cB-2
goto aR
aW:Fn13880(m,8395271,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
d=b
goto b
aX:a9= -1
goto aY
aZ: *_i32(a,uint32(b)+144)=2147483647
Fn13880(m,9099432,b+144)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
d=b
goto b
a0:cA=at
goto a1
a2:cB=V-at
goto a3
aS:if W<v{goto a4
}
cD=W
a5:aQ=ba
ag=bc
ah=cD
aR=bb
goto d
a4:cD=v
goto a5
aT:cF= *_i32(a,uint32(bd))
e6=int32(*_u8(a,uint32(cF)+16))
cG=cF+8
cH=e6
goto aU
aV:Fn13880(m,8668579,0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
d=b
goto b
ae:X=n
Y=r
cM=as
B=y
av=0
goto al
ag:cI=au
goto ah
ai:cJ=n-au
goto aj
am:bl=X
bm=Y
bn=0
bo=L
bp=U
bq=A
br=B
bs=av
bt=ar
bu=1
goto e
an:Z=X+2
bf=0
a6:cO=bf+1
cP=int32(*_u8(a,uint32(bf+Z)))
if uint32((cP-48)&255)<10{bf=cO
goto a6
}
if cP&255==36{goto a7
}
bh=Z
aa=B
bi=B+1
bj=Y-2
a8:if l3<=aa{goto a9
}
bk=l2+aa<<4
cT=int32(*_u8(a,uint32(bk)+8))
if cT==10{goto ba
}
cV=bk
cW=cT
bb:if cW&255!=4{goto bc
}
d8= *_i64(a,uint32(cV))
if uint64(d8-2147483648)<=18446744071562067966{goto bd
}
c2=bh
c3=bj
c4=bi
c5=1
c6=0
c7=base.I32_wrap_i64(d8)
goto au
a7:if cO==1{goto be
}
d7=Fn37979(m,Z,b+192,10)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if 2147483646<uint64(d7){goto bf
}
bg=base.I32_wrap_i64(d7)
bg:if bg<=0{goto bh
}
aw= *_i32(a,uint32(b)+192)
if aw!=0{goto bi
}
cQ=Z
bj:if aw!=0{goto bk
}
cR=0
bl:bh=cQ+1
aa=bg-1
bi=B
bj=Y+cR-3
goto a8
be:Fn13880(m,8395271,0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
d=b
goto b
bf:bg= -1
goto bg
bh: *_i32(a,uint32(b)+96)=2147483647
Fn13880(m,9099432,b+96)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
d=b
goto b
bi:cQ=aw
goto bj
bk:cR=Z-aw
goto bl
a9:if aa<v{goto bm
}
cS=aa
bn:aQ=bh
ag=bj
ah=cS
aR=bi
goto d
bm:cS=v
goto bn
ba:cU= *_i32(a,uint32(bk))
fe=int32(*_u8(a,uint32(cU)+16))
cV=cU+8
cW=fe
goto bb
bc:Fn13880(m,8668550,0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
d=b
goto b
bd: *_i32(a,uint32(b)+112)=2147483647
Fn13880(m,9101550,b+112)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
d=b
goto b
ao:bl=ax
bm=cY
bn=0
bo=L
bp=U
bq=A
br=B
bs=av
bt=ar
bu=0
goto e
ap: *_i32(a,uint32(b)+128)=2147483647
Fn13880(m,9101947,b+128)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
d=b
goto b
aq:cZ=ay
goto ar
as:c1=ax-ay
goto at
aw:ab=bw
goto ax
ay:if ab<v{goto bo
}
dd=ab
bp:aQ=e
ag=f
ah=dd
aR=h
goto d
bo:dd=v
goto bp
k:c=l2+ab<<4
switch de{case 0:goto aJ
default:dY=bx
goto o
case 37:case 69,70,71,72,101,102,103,104:goto bq
case 88:goto br
case 98:goto bs
case 99:goto bt
case 100:goto bu
case 111:goto bv
case 115:goto bw
case 117:goto bx
case 120:goto by
}
dR= *_i32(a,uint32(b)+180)
dS=dR+1
u= *_i32(a,uint32(b)+176)
dT= *_i32(a,uint32(u)+16)
if uint32(dS)<uint32(dT){goto bz
}
aO=dT<<1
gB=int32(*_u8(a,uint32(u)+4))
if gB&64!=0{goto r
}
gC= *_i32(a,uint32(u))
if gC!=1{goto r
}
af=Fn11467(m,u,1,aO,24)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
*_i64(a,uint32(af)+8)=0
*_i32(a,uint32(af)+16)=aO
gE= *_i32(a,uint32(af)+4)
*_i32(a,uint32(af)+4)=gE& -513
aP=af
s: *_i32(a,uint32(b)+176)=aP
dW=aP
bA: *_i32(a,uint32(b)+180)=dS
gJ=37
*_u8(a,uint32(dW+dR)+20)=uint8(gJ)
i=e
j=f
k=h
goto c
bs:gu=int32(*_u8(a,uint32(c)+8))
if gu==4{goto bB
}
g4=Fn13641(m,c,0)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
aW=g4
bC:gw=0
*_u8(a,uint32(b)+691)=uint8(gw)
en=int64(uint64(aW)>>1)
eo=base.I64_clz(en)
if en==0{goto bD
}
ep=65-eo
eq=0
bO=b+691
bV=aW
er=eq
bE:aN=1
dO=base.I32_wrap_i64(bV)
gx=int32(*_u8(a,uint32(dO&aN)+uint32(_consts[18])))
*_u8(a,uint32(bO-aN))=uint8(gx)
bP=bO-2
gy=int32(*_u8(a,uint32(int32(uint32(dO)>>(uint(aN)%32))&aN)+uint32(_consts[18])))
*_u8(a,uint32(bP))=uint8(gy)
es=2
et=int64(uint64(bV)>>(uint(es)%64))
bW=er-es
if eq-ep&-2!=bW{bO=bP
bV=et
er=bW
goto bE
}
if ep&1==0{dQ=bP
goto bF
}
eu=et
ev=bW+499
bG:dP=b+base.I32_wrap_i64(ev)+191
gz=int32(*_u8(a,uint32(base.I32_wrap_i64(eu)&1)+uint32(_consts[18])))
*_u8(a,uint32(dP))=uint8(gz)
dQ=dP
bF:bQ=0
Fn8916(m,b+176,b+180,dQ,s,bQ,base.I32_extend8_s(g),l,65-base.I32_wrap_i64(eo),bQ,D,bQ)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
i=e
j=f
k=h
goto c
br:gq=int32(*_u8(a,uint32(c)+8))
if gq==4{goto bH
}
g2=Fn13641(m,c,0)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
el=g2
bI:dN=0
*_u8(a,uint32(b)+691)=uint8(dN)
bM=dN
bU=el
bJ:gs=int32(*_u8(a,uint32(base.I32_wrap_i64(bU)&15)+uint32(_consts[19])))
*_u8(a,uint32(bM+b+690))=uint8(gs)
bN=bM-1
em=int64(uint64(bU)>>4)
if em!=0{bM=bN
bU=em
goto bJ
}
aM=0
Fn8916(m,b+176,b+180,bN+b+691,s,aM,base.I32_extend8_s(g),l,aM-bN,aM,D,aM)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
i=e
j=f
k=h
goto c
by:gl=int32(*_u8(a,uint32(c)+8))
if gl==4{goto bK
}
g0=Fn13641(m,c,0)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
ej=g0
bL:dM=0
*_u8(a,uint32(b)+691)=uint8(dM)
bK=dM
bT=ej
bM:gn=int32(*_u8(a,uint32(base.I32_wrap_i64(bT)&15)+uint32(_consts[18])))
*_u8(a,uint32(bK+b+690))=uint8(gn)
bL=bK-1
ek=int64(uint64(bT)>>4)
if ek!=0{bK=bL
bT=ek
goto bM
}
aL=0
Fn8916(m,b+176,b+180,bL+b+691,s,aL,base.I32_extend8_s(g),l,aL-bL,aL,D,aL)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
i=e
j=f
k=h
goto c
bv:gh=int32(*_u8(a,uint32(c)+8))
if gh==4{goto bN
}
gY=Fn13641(m,c,0)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
eh=gY
bO:dL=0
*_u8(a,uint32(b)+691)=uint8(dL)
bI=dL
bS=eh
bP:gj=int32(*_u8(a,uint32(base.I32_wrap_i64(bS)&7)+uint32(_consts[18])))
*_u8(a,uint32(bI+b+690))=uint8(gj)
bJ=bI-1
ei=int64(uint64(bS)>>3)
if ei!=0{bI=bJ
bS=ei
goto bP
}
aK=0
Fn8916(m,b+176,b+180,bJ+b+691,s,aK,base.I32_extend8_s(g),l,aK-bJ,aK,D,aK)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
i=e
j=f
k=h
goto c
bt:f6=int32(*_u8(a,uint32(c)+8))
if f6==4{goto bQ
}
gW=Fn13641(m,c,0)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
eg=gW
bR:f8=base.I32_wrap_i64(eg)
dF= *_i32(a,uint32(b)+180)
dG=dF+1
t= *_i32(a,uint32(b)+176)
dH= *_i32(a,uint32(t)+16)
if uint32(dG)<uint32(dH){goto bS
}
aI=dH<<1
f9=int32(*_u8(a,uint32(t)+4))
if f9&64!=0{goto t
}
ga= *_i32(a,uint32(t))
if ga!=1{goto t
}
ae=Fn11467(m,t,1,aI,24)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
*_i64(a,uint32(ae)+8)=0
*_i32(a,uint32(ae)+16)=aI
gc= *_i32(a,uint32(ae)+4)
*_i32(a,uint32(ae)+4)=gc& -513
aJ=ae
u: *_i32(a,uint32(b)+176)=aJ
dK=aJ
bT: *_i32(a,uint32(b)+180)=dG
*_u8(a,uint32(dK+dF)+20)=uint8(f8)
i=e
j=f
k=h
goto c
bq:fG=int32(*_u8(a,uint32(c)+8))
if fG==5{goto bU
}
g6=Fn13654(m,c)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
fI=int32(*_u8(a,uint32(e)))
aE=fI
E=g6
bV:dp=0
*_i32(a,uint32(b)+188)=dp
*_u8(a,uint32(b)+187)=uint8(dp)
if db!=0{ac=6
goto v
}
if C<54{goto bW
}
dq=53
*_i32(a,uint32(b)+52)=dq
*_i32(a,uint32(b)+48)=C
Fn10898(m,0,8,8541036,b+48)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
ac=dq
v:if base.F64_ne(E,E)!=0{goto bX
}
if base.F64_eq(base.F64_abs(E),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto bY
}
ad=0
aF=aE&255
switch aF-69{case 0,1,32,33:goto bZ
case 2,3,34,35:goto b0
default:bF=ad
bG=ad
bH=ad
}
w:dE=0
Fn8916(m,b+176,b+180,bF,s,dE,base.I32_extend8_s(g),l,bG,bH,dE,z)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
i=e
j=f
k=h
goto c
bx:fC=int32(*_u8(a,uint32(c)+8))
if fC==4{goto b1
}
gU=Fn13641(m,c,0)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
ed=gU
b2:dm=0
*_u8(a,uint32(b)+691)=uint8(dm)
aC=dm
aV=ed
b3:ee=10
ef=base.I64_div_u_s(aV,ee)
fE=base.I32_wrap_i64(ef*246+aV)+48
*_u8(a,uint32(aC+b+690))=uint8(fE)
bz=aC-1
if uint64(aV)<uint64(ee){goto b4
}
if aC!= -498{aC=bz
aV=ef
goto b3
}
b4:if l!=0{goto b5
}
dn=32
b6:if g&255==48{goto b7
}
do=g
b8:aD=0
Fn8916(m,b+176,b+180,bz+b+691,s,0,base.I32_extend8_s(do),l,aD-bz,aD,aD,aD)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
i=e
j=f
k=h
goto c
bu:fx=int32(*_u8(a,uint32(c)+8))
if fx==4{goto b9
}
gS=Fn13641(m,c,0)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
ai=gS
ca:fz=0
*_u8(a,uint32(b)+691)=uint8(fz)
ea=ai>>63
aA=498
aU=ai^ea-ea
cb:eb=10
ec=base.I64_div_u_s(aU,eb)
fA=base.I32_wrap_i64(ec*246+aU)+48
*_u8(a,uint32(b+192+aA))=uint8(fA)
aB=aA-1
if uint64(aU)<uint64(eb){goto cc
}
if 2<uint32(aA+1){aA=aB
aU=ec
goto cb
}
cc:if ai<0{goto cd
}
if z==0{goto ce
}
dj=43
cf: *_u8(a,uint32(b+192+aB))=uint8(dj)
by=aB
cg:if l!=0{goto ch
}
dk=32
ci:if g&255==48{goto cj
}
dl=g
ck:Fn8916(m,b+176,b+180,b+192+by,s,0,base.I32_extend8_s(dl),l,499-by,base.I32_wrap_i64(int64(uint64(ai)>>63)),0,z)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
i=e
j=f
k=h
goto c
bw:fo=int32(*_u8(a,uint32(c)+8))
if fo==6{goto cl
}
N=Fn13655(m,c)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
fs= *_i32(a,uint32(N)+16)
dh=0
Fn8916(m,b+176,b+180,N+20,s,C,base.I32_extend8_s(g),l,fs,dh,D,dh)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
fu=int32(*_u8(a,uint32(N)+4))
if fu&64!=0{i=e
j=f
k=h
goto c
}
fv= *_i32(a,uint32(N))
di=fv-1
*_i32(a,uint32(N))=di
if di!=0{i=e
j=f
k=h
goto c
}
Fn11415(m,N)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
i=e
j=f
k=h
goto c
cl:df= *_i32(a,uint32(c))
fp= *_i32(a,uint32(df)+16)
dg=0
Fn8916(m,b+176,b+180,df+20,s,C,base.I32_extend8_s(g),l,fp,dg,D,dg)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
i=e
j=f
k=h
goto c
b9:gR= *_i64(a,uint32(c))
ai=gR
goto ca
cd:dj=45
goto cf
ce:by=aB+1
goto cg
ch:dk=g
goto ci
cj:dl=dk
goto ck
b1:gT= *_i64(a,uint32(c))
ed=gT
goto b2
b5:dn=g
goto b6
b7:do=dn
goto b8
bU:g5= *_f64(a,uint32(c))
aE=bx
E=g5
goto bV
bW:ac=C
goto v
bX:dr=3
bA=0
Fn8916(m,b+176,b+180,9242706,dr,bA,base.I32_extend8_s(g),l,dr,bA,bA,z)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
i=e
j=f
k=h
goto c
bY:bB=base.F64_lt(E,float64(0))
if bB!=0{goto cm
}
ds=9285248
cn:if bB!=0{goto co
}
bC=3
cp:dt=0
Fn8916(m,b+176,b+180,ds,bC,dt,base.I32_extend8_s(g),l,bC,bB,dt,z)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
i=e
j=f
k=h
goto c
cm:ds=9285247
goto cn
co:bC=4
goto cp
g: *_i32(a,uint32(b)+188)=aH
bF=bD
bG=aH
bH=bE
goto w
b0:dy=1
if uint32(ac)<=uint32(dy){goto cq
}
dz=ac
cr:if aE&223==71{goto cs
}
dA=46
ct:if uint32(aF)<73{goto cu
}
dB=101
cv:dC=Fn13800(m,E,dz,base.I32_extend8_s(dA),dB,aX)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
f1=0
*_u8(a,uint32(b)+187)=uint8(f1)
dD=int32(*_u8(a,uint32(dC)))
if dD==45{goto cw
}
if z==0{aG=dC
goto x
}
f3=43
*_u8(a,uint32(b)+192)=uint8(f3)
aG=b+192
x:f4=Fn37997(m,aG)
a=m.M
bD=aG
bE=base.B2i32(dD==45)
aH=f4
goto g
bZ:if aF==102{goto cx
}
du=aE
cy:fM=Fn14214(m)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if aF==102{goto cz
}
dv=46
cA:fQ=Fn11083(m,base.I32_extend8_s(du),E,0,ac,base.I32_extend8_s(dv),b+187,aX,b+188)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
fS=int32(*_u8(a,uint32(b)+187))
if fS==1{goto cB
}
dx= *_i32(a,uint32(b)+188)
if z==0{goto cC
}
fV=43
*_u8(a,uint32(b)+192)=uint8(fV)
bD=b+192
bE=ad
aH=dx+1
goto g
cx:du=70
goto cy
cz:fO= *_i32(a,uint32(fM))
fP=int32(*_u8(a,uint32(fO)))
dv=fP
goto cA
cB:fT=45
*_u8(a,uint32(b)+192)=uint8(fT)
dw=1
fU= *_i32(a,uint32(b)+188)
bD=b+192
bE=dw
aH=fU+dw
goto g
cC:bF=fQ
bG=dx
bH=ad
goto w
cq:dz=dy
goto cr
cs:fW=Fn14214(m)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
fY= *_i32(a,uint32(fW))
fZ=int32(*_u8(a,uint32(fY)))
dA=fZ
goto ct
cu:dB=69
goto cv
cw:f2=1
*_u8(a,uint32(b)+187)=uint8(f2)
aG=aX
goto x
bQ:gV= *_i64(a,uint32(c))
eg=gV
goto bR
bS:dK=t
goto bT
t:O=Fn11462(m,(aI+28)&-8)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
*_i32(a,uint32(O)+16)=aI
*_i64(a,uint32(O))=94489280513
*_i64(a,uint32(O)+8)=0
ge= *_i32(a,uint32(t)+16)
dI=ge+1
if dI!=0{goto cD
}
cE:gf=int32(*_u8(a,uint32(t)+4))
if gf&64!=0{aJ=O
goto u
}
gg= *_i32(a,uint32(t))
*_i32(a,uint32(t))=gg-1
aJ=O
goto u
cD:dJ=20
base.MemoryCopy(m,O+dJ,t+dJ,dI)
goto cE
bN:gX= *_i64(a,uint32(c))
eh=gX
goto bO
bK:gZ= *_i64(a,uint32(c))
ej=gZ
goto bL
bH:g1= *_i64(a,uint32(c))
el=g1
goto bI
bB:g3= *_i64(a,uint32(c))
aW=g3
goto bC
bD:eu=aW
ev=499
goto bG
bz:dW=u
goto bA
r:P=Fn11462(m,(aO+28)&-8)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
*_i32(a,uint32(P)+16)=aO
*_i64(a,uint32(P))=94489280513
*_i64(a,uint32(P)+8)=0
gG= *_i32(a,uint32(u)+16)
dU=gG+1
if dU!=0{goto cF
}
cG:gH=int32(*_u8(a,uint32(u)+4))
if gH&64!=0{aP=P
goto s
}
gI= *_i32(a,uint32(u))
*_i32(a,uint32(u))=gI-1
aP=P
goto s
cF:dV=20
base.MemoryCopy(m,P+dV,u+dV,dU)
goto cG
C: *_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=aS+1
Fn13880(m,8758847,b)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
d=b
goto b
}
func Fn13798(m*base.Module,l0 float64,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bb,hn,b,bc,bd,be,dH,ho,dI,dJ,b3,dK,dL,R,hp,b4 int32
var D,b5,b6,hq,b7,S,b8,dM,b9,hr,ca,T,cb,dN,hs,g int32
var ht,cc,cd,hu,hv,aj,dO,dP,dQ,dR,dS,dT,ce,E,dU,dV int32
var d,bf,bg,ak,dW,al,hw,cf,cg,ch,v,ci,bh,dX,cj,am int32
var F,dY,dZ,an,d0,ck,d1,cl,d2,bi,bj,bk,bl,bm,d3,d4 int32
var d5,cm,d6,d7,d8,d9,ao,bn,bo,bp,bq,ea,cn,eb,ap,ec int32
var ed,ee,br,hx,hy,hz,hA,hB,f,ef,w,G,co,aq,x,eg int32
var eh,cp,cq,cr,cs,ct,cu,ei,ej,ek,cv,el,bs,em,cw,cx int32
var cy,cz,en,ar,U,eo,ep,V,bt,eq,cA,cB,er,es,hC,W int32
var et,hD,eu,ev,hE,cC,bu,ew,ex,hF,ey,ez,cD,bv,cE,eA int32
var hG,bw,as,eB,eC,cF,hH,at,cG,hI,eD,eE,bx,eF,cH,hJ int32
var cI,by,cJ,H,bz,bA,bB,I,J,cK,cL,hK,eG,hL,eH,eI int32
var hM,hN,hO,au,X,cM,hP,cN,av,aw,hQ,hR,ax,eJ,ay,K int32
var az,eK,hS,aA,hT,cO,Y,hU,cP,Z,hV,cQ,aa,hW,cR,cS int32
var eL,eM,eN,eO,cT,eP,eQ,hX,hY,aB,hZ,h0,e,cU,eR,aC int32
var eS,eT,eU,eV,eW,h1,h2,h3,eX,h4,h5,y,s,t,L,bC int32
var h6,h7,eY,eZ,aD,e0,e1,e2,e3,e4,e5,e6,e7,aE,h,e8 int32
var e9,bD,fa,aF,fb,fc,cV,fd,cW,cX,h8,fe,bE,ff,bF,cY int32
var fg,fh,h9,ia,cZ,c0,ib,fi,fj,aG,aH,ab,fk,aI,fl,fm int32
var fn,bG,c1,fo,fp,fq,fr,ic,c2,c3,id,fs,ft,c4,aJ,fu int32
var ie,ig,ih,ii,fv,fw,ij,fx,aK,aL,fy,c5,ik,bH,bI,il int32
var fz,fA,im,in,fB,c,p,q,aM,aN,fC,bJ,fD,aO,fE,fF int32
var c6,fG,c7,c8,io,fH,bK,fI,bL,c9,fJ,fK,ip,iq,da,db int32
var ir,fL,fM,aP,aQ,ac,fN,aR,fO,fP,fQ,bM,dc,fR,fS,fT int32
var fU,is,dd,de,it,fV,fW,df,z,iu,fX,fY,aS,fZ,f0,f1 int32
var f2,aT,N,iv,iw,ix,f3,f4,aU,f5,f6,f7,f8,O,f9,ga int32
var iy,A,r,iz,gb,iA,iB,ad,iC,iD,gc,gd,aV,ge,gf,gg int32
var gh,gi,dg,ae,af,dh,iE,iF,di,gj,iG,gk,iH,iI,iJ,iK int32
var iL,gl,gm,aW,aX,aY,ag,iM,dj,gn,aZ,gp,gq,gr,iN,dk int32
var gs,iO,a0,a1,a2,bN,dl,dm,gt,iP,gu,gv,iQ,bO,gw,dn int32
var do,dp,dq,iR,a3,a4,a5,l,k,n,i,j,o,gx,gy,iS int32
var gz,gA,iT,gB,gC,iU,gD,gE,dr,bP,bQ,ds,gF,iV,gG,gH int32
var gI,gJ,B,u,C,gK,gL,iW,a6,bR,gM,bS,bT,bU,a7,a8 int32
var dt,du,gN,gO,gP,gQ,gR,gS,iX,iY,gT,gU,gV,gW,iZ,i0 int64
var gX,gY,gZ,g0,i1,i2,g1,g2,g3,g4,i3,i4,g5 int64
var i5,bV,g6,i6,ah,g7,g8,dv,i7,dw,g9,i8,ha,dx,i9,dy float64
var ai,P,bW,dz,hb,bX,ja,dA,jb,bY,a9,dB,bZ,dC,hc,hd float64
var he,dD,hf,hg,b0,hh,hi,dE,ba,Q,hj,b1,hk,hl,b2,dF float64
var dG,jc,hm float64
_,_,_,_,_,_=hw,hT,hU,hV,hW,iz
bb=0
hn=m.G0
b=hn-16
m.G0=b
bc= *(*int32)(unsafe.Add(a,_consts[9]))
if bc!=0{goto aa
}
ab: *_f64(a,uint32(b))=l0
dt=base.I64_reinterpret_f64(l0)
dI=base.I32_wrap_i64(int64(uint64(dt)>>32))
if dt<0{goto ac
}
b3=dI
dK=0
ad: *_u8(a,uint32(l4))=uint8(dK)
dL=2146435072
if b3&dL==dL{goto ae
}
i5= *_f64(a,uint32(b))
if base.F64_eq(i5,float64(0))!=0{goto af
}
g=Fn13789(m,b,b+8,b+12)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
cc= *_i32(a,uint32(b)+4)
cd=int32(uint32(cc)>>20)&2047
if cd!=0{goto ag
}
hu= *_i32(a,uint32(b)+8)
hv= *_i32(a,uint32(b)+12)
aj=hu+hv
if-1041<=aj{goto ah
}
dP= *_i32(a,uint32(b))
dQ=dP
dR=dP<<(uint(-1042-aj)%32)
ai:dS=cc
dT=dQ
gN=base.I64_reinterpret_f64(base.F64_convert_i32_u(dR))-139611588448485376
ce=aj-1
aj:bV=base.F64_add(base.F64_mul(base.F64_convert_i32_s(ce),float64(0.301029995663981)),base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(gN),float64(-1.5)),float64(0.289529654602168)),float64(0.1760912590558)))
E=base.I32_trunc_sat_f64_s(bV)-base.F64_ne(bV,base.F64_trunc(bV))&base.F64_lt(bV,float64(0))
if 22<uint32(E){d=E
bf=dS
bg=dT
goto C
}
g6= *_f64(a,uint32(b))
gO=base.I64_reinterpret_f64(g6)
dU=base.I32_wrap_i64(int64(uint64(gO)>>32))
dV=base.I32_wrap_i64(gO)
i6= *_f64(a,uint32(E<<3)+uint32(_consts[20]))
if base.F64_lt(g6,i6)==0{d=E
bf=dU
bg=dV
goto C
}
d=E-1
bf=dU
bg=dV
C:ak=0
dW= *_i32(a,uint32(b)+12)
al=dW+(ce^ -1)
hw=base.B2i32(ak<=al)
if ak<=al{goto ak
}
cf=ak-al
al:if ak<=al{goto am
}
cg=0
an:if 0<=d{goto ao
}
ch=cg
v=cf-d
ci=bb
bh=0-d
ap:dX= -1
cj=1
if uint32(l1)<=9{goto aq
}
am=0
ar:if uint32(am)<6{goto as
}
F=am-4
at:switch F-2{case 0:goto au
case 1:goto av
case 2:dY=cj
goto D
case 3:d0=cj
goto E
default:ao=bb
bn=dX
bo=cj
bp=bb
bq=dX
}
F:ea=ao<<2
cn= *_i32(a,uint32(ea)+uint32(_consts[8]))
if cn!=0{goto aw
}
eb=bp
ap=ao
ec=bn
ed=bo
ee=bq
ax:br=Fn38022(m,int32(int64(int32(4)<<(uint(ap)%32))+int64(int32(20))))
a=m.M
if br==0{goto ay
}
*_i32(a,uint32(br)+4)=ap
*_i32(a,uint32(br)+8)=int32(1)<<(uint(ap)%32)
f=br
ef=ap
w=ec
G=ed
co=eb
aq=ee
az: *_i64(a,uint32(f)+12)=0
*_i32(a,uint32(f))=ef
x=f+4
*(*int32)(unsafe.Add(a,_consts[9]))=x
if 5<uint32(am){bw=bf
as=bg
goto m
}
if 14<uint32(w){bw=bf
as=bg
goto m
}
ah= *_f64(a,uint32(b))
if 0<d{goto aA
}
ek=0
cv=2
if d==ek{goto aB
}
el=0
bs=el-d
i8= *_f64(a,uint32(bs&15<<3)+uint32(_consts[20]))
ha=base.F64_mul(ah,i8)
em=int32(uint32(bs)>>4)
if em==el{ai=ha
ar=cv
U=bs
goto n
}
dx=ha
cw=23770896
cx=cv
cy=em
aC:if cy&1!=0{goto aD
}
dy=dx
cz=cx
aE:en=int32(uint32(cy)>>1)
if en!=0{dx=dy
cw=cw+8
cx=cz
cy=en
goto aC
}
ai=dy
ar=cz
U=bs
n:if w<=0{goto o
}
if uint32(E)<23{goto o
}
if base.F64_lt(ai,float64(1))==0{goto o
}
if aq<=0{goto f
}
eo=1
P=base.F64_mul(ai,float64(10))
ep=ar+eo
V=aq
bt=d-eo
aF:bW=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(P,base.F64_convert_i32_s(ep)),float64(7)))-234187180623265792)
if V==0{goto aG
}
hb= *_f64(a,uint32(V<<3)+uint32(_consts[21]))
if G!=0{goto aH
}
ev=base.I32_trunc_sat_f64_s(P)
hE=ev+48
*_u8(a,uint32(x))=uint8(hE)
hg=base.F64_mul(hb,bW)
cC=5
b0=base.F64_sub(P,base.F64_convert_i32_s(ev))
if base.F64_eq(b0,float64(0))!=0{ba=b0
bv=cC
goto G
}
if V==1{ba=b0
bv=cC
goto G
}
hh=b0
bu=cC
ew=V
aI:hi=base.F64_mul(hh,float64(10))
ex=base.I32_trunc_sat_f64_s(hi)
hF=ex+48
*_u8(a,uint32(f+bu))=uint8(hF)
ey=bu-3
ez=bu+1
dE=base.F64_sub(hi,base.F64_convert_i32_s(ex))
if base.F64_ne(dE,float64(0))!=0{goto aJ
}
cD=ey
aK:if ey!=cD{hh=dE
bu=ez
ew=cD
goto aI
}
ba=dE
bv=ez
G: *_f64(a,uint32(b))=ba
if base.F64_gt(ba,base.F64_add(hg,float64(0.5)))!=0{gE=bv
goto H
}
if base.F64_lt(ba,base.F64_sub(float64(0.5),hg))==0{goto f
}
cE=f+bv+1
aL:eA=cE-1
hG=int32(*_u8(a,uint32(cE-2)))
if hG==48{cE=eA
goto aL
}
eX=eA
aM:B=eX
u=g
C=bt
c:gK= *_i32(a,uint32(u)+4)
if 8<=gK{goto aN
}
gL=gK<<2
iW= *_i32(a,uint32(gL)+uint32(_consts[8]))
*_i32(a,uint32(u))=iW
*_i32(a,uint32(gL)+uint32(_consts[8]))=u
a6=B
bR=C
p:gM=0
*_u8(a,uint32(a6))=uint8(gM)
*_i32(a,uint32(l3))=bR+1
if l5==gM{a7=b
a8=x
goto g
}
bS=a6
bT=b
bU=x
q: *_i32(a,uint32(l5))=bS
a7=bT
a8=bU
g:m.G0=a7+16
return a8
aa:bd=bc-4
be= *_i32(a,uint32(bd))
*_i32(a,uint32(bc))=be
*_i32(a,uint32(bc)+4)=int32(1)<<(uint(be)%32)
if be<=7{goto aO
}
Fn38023(m,bd)
a=m.M
aP: *(*int32)(unsafe.Add(a,_consts[9]))=0
goto ab
aO:dH=be<<2
ho= *_i32(a,uint32(dH)+uint32(_consts[8]))
*_i32(a,uint32(bd))=ho
*_i32(a,uint32(dH)+uint32(_consts[8]))=bd
goto aP
ac:dJ=dI&2147483647
*_i32(a,uint32(b)+4)=dJ
b3=dJ
dK=1
goto ad
ay:Fn13872(m,1,8402509,0)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aw:hA= *_i32(a,uint32(cn))
*_i32(a,uint32(ea)+uint32(_consts[8]))=hA
f=cn
ef=ao
w=bn
G=bo
co=bp
aq=bq
goto az
aQ:Fn13872(m,1,8402509,0)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aR:Fn13872(m,1,8402509,0)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aS:Fn13872(m,1,8402509,0)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ae: *_i32(a,uint32(l3))=9999
R= *(*int32)(unsafe.Add(a,_consts[8]))
if base.I32_wrap_i64(dt)|b3&1048575==0{goto aT
}
if R!=0{goto aU
}
b7=Fn38022(m,24)
a=m.M
if b7==0{goto aR
}
*_i64(a,uint32(b7)+4)=4294967296
S=b7
aV:b8=S+4
*(*int32)(unsafe.Add(a,_consts[9]))=b8
*_i64(a,uint32(S)+12)=0
dM=0
*_i32(a,uint32(S))=dM
*_i32(a,uint32(S)+4)=5136718
if l5==dM{a7=b
a8=b8
goto g
}
bS=S+7
bT=b
bU=b8
goto q
aT:if R!=0{goto aW
}
b4=Fn38022(m,24)
a=m.M
if b4==0{goto aS
}
*_i64(a,uint32(b4)+4)=4294967296
D=b4
aX: *_i64(a,uint32(D)+12)=0
b5=D+4
*(*int32)(unsafe.Add(a,_consts[9]))=b5
b6=0
*_i32(a,uint32(D))=b6
*_u8(a,uint32(D)+12)=uint8(b6)
*_i64(a,uint32(D)+4)=8751735898823355977
if l5==b6{a7=b
a8=b5
goto g
}
bS=D+12
bT=b
bU=b5
goto q
aW:hp= *_i32(a,uint32(R))
*(*int32)(unsafe.Add(a,_consts[8]))=hp
D=R
goto aX
aU:hq= *_i32(a,uint32(R))
*(*int32)(unsafe.Add(a,_consts[8]))=hq
S=R
goto aV
af: *_i32(a,uint32(l3))=1
b9= *(*int32)(unsafe.Add(a,_consts[8]))
if b9!=0{goto aY
}
ca=Fn38022(m,24)
a=m.M
if ca==0{goto aQ
}
*_i64(a,uint32(ca)+4)=4294967296
T=ca
aZ:cb=T+4
*(*int32)(unsafe.Add(a,_consts[9]))=cb
*_i64(a,uint32(T)+12)=0
dN=0
*_i32(a,uint32(T))=dN
hs=48
*_u16(a,uint32(T)+4)=uint16(hs)
if l5==dN{a7=b
a8=cb
goto g
}
bS=T+5
bT=b
bU=cb
goto q
aY:hr= *_i32(a,uint32(b9))
*(*int32)(unsafe.Add(a,_consts[8]))=hr
T=b9
goto aZ
a:return 0
ag:du= *_i64(a,uint32(b))
dS=base.I32_wrap_i64(int64(uint64(du)>>32))
dT=base.I32_wrap_i64(du)
gN=du&4503599627370495|4607182418800017408
ce=cd-1023
goto aj
ah:dO= *_i32(a,uint32(b))
dQ=dO
dR=int32(int64(cc<<(uint(-1010-aj)%32))|int64(int32(uint32(dO)>>(uint(aj+1042)%32))))
goto ai
ak:cf=ak
goto al
am:cg=al
goto an
ao:ch=cg+d
v=cf
ci=d
bh=0
goto ap
I:if uint32(bj)<20{goto a0
}
d3=536870927
if uint32(d3)<=uint32(bj){goto a1
}
d4=bj
a2:d5=4
cm= -1
a3:d6=1
d7=cm+d6
d8=d5<<(uint(d6)%32)
if uint32(d8+16)<=uint32(d4){d5=d8
cm=d7
goto a3
}
d9=cm+2
if 6<uint32(d7){eb=bi
ap=d9
ec=bk
ed=bl
ee=bm
goto ax
}
ao=d9
bn=bk
bo=bl
bp=bi
bq=bm
goto F
E:ck=1
d1=l2+d
cl=d1+ck
if cl<=ck{goto a4
}
d2=cl
a5:bi=l2
bj=d2
bk=cl
bl=d0
bm=d1
goto I
av:d0=0
goto E
D:dZ=1
if l2<=dZ{goto a6
}
an=l2
a7:bi=an
bj=an
bk=an
bl=dY
bm=an
goto I
au:dY=0
goto D
aq:am=l1
goto ar
as:F=am
goto at
a6:an=dZ
goto a7
a4:d2=ck
goto a5
a0:ao=bb
bn=bk
bo=bl
bp=bi
bq=bm
goto F
a1:d4=d3
goto a2
r:bQ=dr
a8:ds=bQ-1
gF=int32(*_u8(a,uint32(ds+f)))
if gF!=57{goto a9
}
if ds!=4{bQ=ds
goto a8
}
iV=48
*_u8(a,uint32(x))=uint8(iV)
gH=49
gI=bP+1
gJ=x
ba: *_u8(a,uint32(gJ))=uint8(gH)
B=bQ+f
u=g
C=gI
goto c
H:dr=gE
bP=bt
goto r
J: *_f64(a,uint32(b))=hm
B=f+gD
u=g
C=d
goto c
b:if k==0{goto K
}
gx= *_i32(a,uint32(k)+4)
if 8<=gx{goto bb
}
gy=gx<<2
iS= *_i32(a,uint32(gy)+uint32(_consts[8]))
*_i32(a,uint32(k))=iS
*_i32(a,uint32(gy)+uint32(_consts[8]))=k
K:if i!=0{goto bc
}
bd:if n!=0{B=l
u=n
C=o
goto c
}
a6=l
bR=o
goto p
d:l=x
k=a3
n=a4
i=a5
j=0
o=co^ -1
goto b
s:iR=49
*_u8(a,uint32(f+4))=uint8(iR)
l=f+5
k=dn
n=do
i=dp
j=0
o=dq+1
goto b
be:bO=0
if w<bO{goto bf
}
gw=0
jc= *_f64(a,uint32(b))
if base.F64_le(jc,base.F64_mul(Q,float64(5)))!=0{a3=gw
a4=g
a5=bO
goto d
}
dn=gw
do=g
dp=bO
dq=d
goto s
t:if 0<L{goto bg
}
switch F-3{case 0,2:goto bh
default:}
bg:if G==0{goto bi
}
fv=cT+cK
if fv<=0{goto bj
}
fw=Fn13792(m,s,fv)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
fx=fw
aK=fw
bk:if az==0{goto bl
}
fB=fx
bm:c=y
p=fB
q=aK
aM=4
aN=1
L:gY=0
fC= *_i32(a,uint32(c)+16)
bJ= *_i32(a,uint32(e)+16)
if fC<bJ{z=0
goto h
}
fD=1
aO=bJ-fD
fE=aO<<2
fF=c+fE
c6=20
fG= *_i32(a,uint32(fF+c6))
c7=e+c6
c8=c7+fE
io= *_i32(a,uint32(c8))
fH=io+fD
bK=base.I32_div_u_s(fG,fH)
fI=c+c6
if uint32(fG)<uint32(fH){aQ=fC
ac=aO
goto M
}
bL=fI
c9=c7
gZ=gY
g0=gY
bn:i1=int64(*_u32(a,uint32(bL)))
i2=int64(*_u32(a,uint32(c9)))
g1=i2*base.I64_extend_i32_u(bK)+g0
g2=i1-(gZ+g1&4294967295)
*_u32(a,uint32(bL))=uint32(g2)
fJ=4
g3=32
fK=c9+fJ
if uint32(fK)<=uint32(c8){bL=bL+fJ
c9=fK
gZ=int64(uint64(g2)>>(uint(g3)%64))&1
g0=int64(uint64(g1)>>(uint(g3)%64))
goto bn
}
ip= *_i32(a,uint32(fF+20))
if ip!=0{goto bo
}
if bJ<3{goto bp
}
da=aO
db=bJ<<2+16
bq:ir= *_i32(a,uint32(c+db-4))
if ir!=0{aP=da
goto N
}
fL=da-1
fM=db-4
if 24<fM{da=fL
db=fM
goto bq
}
aP=fL
N: *_i32(a,uint32(c)+16)=aP
aQ=aP
ac=aP
M:fN= *_i32(a,uint32(e)+16)
if fN==aQ{goto br
}
if aQ<fN{z=bK
goto h
}
O:bM=fI
g4=0
dc=c7
bs:i3=int64(*_u32(a,uint32(bM)))
i4=int64(*_u32(a,uint32(dc)))
g5=i3-(g4+i4)
*_u32(a,uint32(bM))=uint32(g5)
fR=4
fS=dc+fR
if uint32(fS)<=uint32(c8){bM=bM+fR
g4=int64(uint64(g5)>>32)&1
dc=fS
goto bs
}
fT=bK+1
fU=ac<<2
is= *_i32(a,uint32(c+fU+20))
if is!=0{z=fT
goto h
}
if ac<2{df=ac
goto P
}
dd=fU+20
de=ac
bt:it= *_i32(a,uint32(c+dd-4))
if it!=0{df=de
goto P
}
fV=de-1
fW=dd-4
if 24<fW{dd=fW
de=fV
goto bt
}
df=fV
P: *_i32(a,uint32(c)+16)=df
z=fT
h:iu= *_i32(a,uint32(c)+16)
fX= *_i32(a,uint32(q)+16)
fY=iu-fX
if fY!=0{aT=fY
goto Q
}
aS=fX<<2+16
bu:fZ= *_i32(a,uint32(aS+c))
f0= *_i32(a,uint32(aS+q))
if fZ!=f0{goto bv
}
f2=4
if 24<aS+f2{aS=aS-f2
goto bu
}
aT=0
Q:N=Fn13793(m,e,p)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
iw= *_i32(a,uint32(N)+12)
if iw!=0{goto bw
}
ix= *_i32(a,uint32(c)+16)
f3= *_i32(a,uint32(N)+16)
f4=ix-f3
if f4!=0{O=f4
goto u
}
aU=f3<<2+16
bx:f5= *_i32(a,uint32(aU+c))
f6= *_i32(a,uint32(N+aU))
if f5!=f6{goto by
}
f8=4
if 24<aU+f8{aU=aU-f8
goto bx
}
O=0
u:f9= *_i32(a,uint32(N)+4)
if 8<=f9{goto bz
}
ga=f9<<2
iy= *_i32(a,uint32(ga)+uint32(_consts[8]))
*_i32(a,uint32(N))=iy
*_i32(a,uint32(ga)+uint32(_consts[8]))=N
bA:A=f+aM
r=z+48
iz=base.B2i32(F==1)
if F==1{goto v
}
if O!=0{goto v
}
if as&1!=0{goto v
}
if r==57{dh=c
goto w
}
if 0<aT{goto bB
}
gb=r
bC: *_u8(a,uint32(A))=uint8(gb)
l=A+1
k=e
n=c
i=p
j=q
o=t
goto b
i:y=aB
s=X
t=d
L=w
goto t
bD:Fn13872(m,1,8402509,0)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bE:Fn13872(m,1,8402509,0)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bF: *_f64(a,uint32(b))=bZ
eX=f+W+5
goto aM
m:eB= *_i32(a,uint32(b)+8)
if 14<d{goto R
}
if eB<0{goto R
}
Q= *_f64(a,uint32(d<<3)+uint32(_consts[20]))
eC=0
if base.B2i32(co<eC)&base.B2i32(w<=eC)!=0{goto be
}
hj= *_f64(a,uint32(b))
cF=base.I32_trunc_sat_f64_s(base.F64_div(hj,Q))
hH=cF+48
*_u8(a,uint32(x))=uint8(hH)
b1=base.F64_sub(hj,base.F64_mul(Q,base.F64_convert_i32_s(cF)))
if base.F64_eq(b1,float64(0))!=0{goto bG
}
if w!=1{goto bH
}
eE=cF
bx=5
dF=b1
bI:dG=base.F64_add(dF,dF)
*_f64(a,uint32(b))=dG
if base.F64_lt(Q,dG)!=0{dr=bx
bP=d
goto r
}
eF=f+bx
if eE&1==0{B=eF
u=g
C=d
goto c
}
if base.F64_ne(Q,dG)!=0{B=eF
u=g
C=d
goto c
}
dr=bx
bP=d
goto r
aA:eg=int32(uint32(d)>>4)
eh=3
if d&256==0{goto bJ
}
cp=eh
cq=eg&15
g7=base.F64_div(ah,float64(1e+256))
bK:g8= *_f64(a,uint32(d&15<<(uint(eh)%32))+uint32(_consts[20]))
if cq!=0{goto bL
}
g9=g8
ej=cp
bM:ai=base.F64_div(g7,g9)
ar=ej
U=0
goto n
bJ:cp=2
cq=eg
g7=ah
goto bK
bL:dv=g8
cr=23770896
cs=cp
ct=cq
bN:if ct&1!=0{goto bO
}
dw=dv
cu=cs
bP:ei=int32(uint32(ct)>>1)
if ei!=0{dv=dw
cr=cr+8
cs=cu
ct=ei
goto bN
}
g9=dw
ej=cu
goto bM
bO:i7= *_f64(a,uint32(cr))
dw=base.F64_mul(dv,i7)
cu=cs+1
goto bP
aB:ai=ah
ar=cv
U=ek
goto n
aD:i9= *_f64(a,uint32(cw))
dy=base.F64_mul(i9,dx)
cz=cx+1
goto aE
f: *_f64(a,uint32(b))=ah
gP=base.I64_reinterpret_f64(ah)
bw=base.I32_wrap_i64(int64(uint64(gP)>>32))
as=base.I32_wrap_i64(gP)
goto m
o:P=ai
ep=ar
V=w
bt=d
goto aF
aG:dz=base.F64_add(P,float64(-5))
*_f64(a,uint32(b))=dz
eq=0
if base.F64_gt(dz,bW)!=0{goto bQ
}
if base.F64_lt(dz,base.F64_neg(bW))==0{goto f
}
a3=0
a4=g
a5=eq
goto d
bQ:dn=0
do=g
dp=eq
dq=bt
goto s
aH:bX=base.F64_sub(base.F64_div(float64(0.5),hb),bW)
if 0<=d{a9=bX
goto x
}
if U<307{a9=bX
goto x
}
ja= *_f64(a,uint32(U&15<<3)+uint32(_consts[20]))
cA=23770896
cB=int32(uint32(U-256)>>4)
dA=base.F64_mul(ja,float64(2.495031511498295e-68))
bR:if cB&1!=0{goto bS
}
bY=dA
bT:er=int32(uint32(cB)>>1)
if er!=0{cA=cA+8
cB=er
dA=bY
goto bR
}
if base.F64_lt(bX,bY)==0{a9=bX
goto x
}
a9=bY
x:es=base.I32_trunc_sat_f64_s(P)
hC=es+48
*_u8(a,uint32(x))=uint8(hC)
dB=base.F64_sub(P,base.F64_convert_i32_s(es))
if base.F64_lt(base.F64_sub(float64(1),dB),a9)==0{goto bU
}
hf=dB
eu=5
bV: *_f64(a,uint32(b))=hf
gE=eu
goto H
bS:jb= *_f64(a,uint32(cA))
bY=base.F64_mul(dA,jb)
goto bT
bU:bZ=dB
W=0
dC=a9
bW:if base.F64_lt(bZ,dC)!=0{goto bF
}
if V-1==W{goto f
}
hc=float64(10)
hd=base.F64_mul(bZ,hc)
et=base.I32_trunc_sat_f64_s(hd)
hD=et+48
*_u8(a,uint32(W+(f+5)))=uint8(hD)
he=base.F64_mul(dC,hc)
dD=base.F64_sub(hd,base.F64_convert_i32_s(et))
if base.F64_gt(he,base.F64_sub(float64(1),dD))==0{bZ=dD
W=W+1
dC=he
goto bW
}
hf=dD
eu=W+6
goto bV
aJ:cD=ew
goto aK
R:if G==0{goto bX
}
cH= *(*int32)(unsafe.Add(a,_consts[22]))
if cH!=0{goto bY
}
cI=Fn38022(m,28)
a=m.M
if cI==0{goto bE
}
*_i64(a,uint32(cI)+4)=8589934593
by=cI
bZ:if cd!=0{goto b0
}
cJ=eB+1075
b1: *_i32(a,uint32(by)+20)=1
*_i64(a,uint32(by)+12)=4294967296
H=cJ+ch
bz=by
bA=cJ+v
b2:if v<=0{I=bA
J=H
cK=v
goto S
}
if H<=0{I=bA
J=H
cK=v
goto S
}
if uint32(v)<uint32(H){goto b3
}
bB=H
b4:I=bA-bB
J=H-bB
cK=v-bB
S:if bh==0{goto b5
}
if G!=0{goto b6
}
hN=Fn13790(m,g,bh)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
au=hN
X=bz
y:cM= *(*int32)(unsafe.Add(a,_consts[22]))
if cM!=0{goto b7
}
cN=Fn38022(m,28)
a=m.M
if cN==0{goto bD
}
*_i64(a,uint32(cN)+4)=8589934593
av=cN
b8:aw=1
*_i32(a,uint32(av)+20)=aw
*_i64(a,uint32(av)+12)=4294967296
if 0<ci{goto b9
}
ax=av
ca:if base.B2i32(G==0)&base.B2i32(1<F)!=0{ay=I
K=J
az=aw
goto j
}
if as!=0{ay=I
K=J
az=aw
goto j
}
if bw&1048575!=0{ay=I
K=J
az=aw
goto j
}
if bw&2145386496==0{ay=I
K=J
az=aw
goto j
}
eJ=1
ay=I+eJ
K=J+eJ
az=0
j:eK=16
hS= *_i32(a,uint32(ax)+16)
aA= *_i32(a,uint32(ax+eK+hS<<2))
hT=base.B2i32(uint32(aA)<65536)
if uint32(aA)<65536{goto cb
}
cO=0
cc:if uint32(aA)<65536{goto cd
}
Y=aA
ce:hU=base.B2i32(uint32(Y)<16777216)
if uint32(Y)<16777216{goto cf
}
cP=cO
cg:if uint32(Y)<16777216{goto ch
}
Z=Y
ci:hV=base.B2i32(uint32(Z)<268435456)
if uint32(Z)<268435456{goto cj
}
cQ=cP
ck:if uint32(Z)<268435456{goto cl
}
aa=Z
cm:hW=base.B2i32(uint32(aa)<1073741824)
if uint32(aa)<1073741824{goto cn
}
cR=cQ
co:if uint32(aa)<1073741824{goto cp
}
cS=aa
cq:if uint32(cS)<1073741824{goto cr
}
eL=cR+1
cs:if cS<0{goto ct
}
eM=eL
cu:eN=0
if eN<K{goto cv
}
eO=eN
cw:cT=(eM-eO+28)&31
eP=cT+K
eQ=ay+cT
if 0<eQ{goto cx
}
aB=au
cy:if 0<eP{goto cz
}
e=ax
cA:if uint32(E)<23{goto i
}
cU= *_i32(a,uint32(aB)+16)
eR= *_i32(a,uint32(e)+16)
if cU==eR{goto cB
}
if eR<=cU{goto i
}
cC:eV=d-1
eW=Fn13788(m,aB,10,0)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
if G==0{y=eW
s=X
t=eV
L=aq
goto t
}
h2=Fn13788(m,X,10,0)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
y=eW
s=h2
t=eV
L=aq
goto t
bG:gD=5
hm=b1
goto J
bH:at=0
hk=b1
cD:hl=base.F64_mul(hk,float64(10))
cG=base.I32_trunc_sat_f64_s(base.F64_div(hl,Q))
hI=cG+48
*_u8(a,uint32(f+5+at))=uint8(hI)
b2=base.F64_sub(hl,base.F64_mul(Q,base.F64_convert_i32_s(cG)))
if base.F64_eq(b2,float64(0))!=0{goto cE
}
eD=at+1
if w-1!=eD{at=eD
hk=b2
goto cD
}
eE=cG
bx=at+6
dF=b2
goto bI
cE:gD=at+6
hm=b2
goto J
bX:H=ch
bz=0
bA=v
goto b2
bY:hJ= *_i32(a,uint32(cH))
*(*int32)(unsafe.Add(a,_consts[22]))=hJ
by=cH
goto bZ
b0:cJ=54-dW
goto b1
b3:bB=v
goto b4
b5:au=g
X=bz
goto y
b6:cL=Fn13790(m,bz,bh)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
eG=Fn13791(m,cL,g)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
eH= *_i32(a,uint32(g)+4)
if!(8<=eH){eI=eH<<2
hM= *_i32(a,uint32(eI)+uint32(_consts[8]))
*_i32(a,uint32(g))=hM
*_i32(a,uint32(eI)+uint32(_consts[8]))=g
au=eG
X=cL
goto y
}
Fn38023(m,g)
a=m.M
au=eG
X=cL
goto y
b7:hP= *_i32(a,uint32(cM))
*(*int32)(unsafe.Add(a,_consts[22]))=hP
av=cM
goto b8
b9:hQ=Fn13790(m,av,ci)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
ax=hQ
goto ca
cb:cO=eK
goto cc
cd:Y=aA<<16
goto ce
cf:cP=cO|8
goto cg
ch:Z=Y<<8
goto ci
cj:cQ=cP|4
goto ck
cl:aa=Z<<4
goto cm
cn:cR=cQ|2
goto co
cp:cS=aa<<2
goto cq
cr:eL=1073741824
goto cs
ct:eM=cR
goto cu
cv:eO=K
goto cw
cx:hX=Fn13792(m,au,eQ)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
aB=hX
goto cy
cz:hZ=Fn13792(m,ax,eP)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
e=hZ
goto cA
cB:aC=cU<<2+16
cF:eS= *_i32(a,uint32(aB+aC))
eT= *_i32(a,uint32(e+aC))
if eS!=eT{goto cG
}
eU=4
if 24<aC+eU{aC=aC-eU
goto cF
}
goto i
cG:if uint32(eT)<=uint32(eS){goto i
}
goto cC
bh:if L<0{a3=e
a4=y
a5=s
goto d
}
bC=Fn13788(m,e,5,0)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
h7= *_i32(a,uint32(y)+16)
eY= *_i32(a,uint32(bC)+16)
eZ=h7-eY
if eZ!=0{goto cH
}
aD=eY<<2+16
cI:e0= *_i32(a,uint32(y+aD))
e1= *_i32(a,uint32(bC+aD))
if e0!=e1{goto cJ
}
e3=4
if 24<aD+e3{aD=aD-e3
goto cI
}
e4=0
cK:e5=e4
cL:if 0<e5{dn=bC
do=y
dp=s
dq=t
goto s
}
a3=bC
a4=y
a5=s
goto d
cH:e4=eZ
goto cK
cJ:if uint32(e0)<uint32(e1){goto cM
}
e2=1
cN:e5=e2
goto cL
cM:e2= -1
goto cN
k:dl=bN
cO:dm=dl-1
gt=int32(*_u8(a,uint32(dm+f)))
if gt!=57{goto cP
}
if dm!=4{dl=dm
goto cO
}
iP=49
*_u8(a,uint32(f+4))=uint8(iP)
l=f+5
k=e
n=a0
i=a1
j=a2
o=t+1
goto b
z:dk=f+aY+1
cQ:gs=dk-1
iO=int32(*_u8(a,uint32(dk-2)))
if iO==48{dk=gs
goto cQ
}
l=gs
k=e
n=ag
i=aW
j=aX
o=t
goto b
cR:if gn<dj{a0=ag
a1=aW
a2=aX
bN=aY
goto k
}
goto z
cS:Fn13872(m,1,8402509,0)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
T:ag=Fn13792(m,gm,1)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
dj= *_i32(a,uint32(ag)+16)
gn= *_i32(a,uint32(e)+16)
if dj!=gn{goto cR
}
aZ=dj<<2+16
cT:gp= *_i32(a,uint32(aZ+ag))
gq= *_i32(a,uint32(e+aZ))
if gp!=gq{goto cU
}
gr=4
if 24<aZ+gr{aZ=aZ-gr
goto cT
}
if gl&1!=0{a0=ag
a1=aW
a2=aX
bN=aY
goto k
}
goto z
bi:e6=1
if L<=e6{goto cV
}
e7=L
cW:aE=0
h=y
cX:e8=f+aE
gQ=0
e9= *_i32(a,uint32(h)+16)
bD= *_i32(a,uint32(e)+16)
if e9<bD{aJ=0
goto l
}
fa=1
aF=bD-fa
fb=aF<<2
fc=h+fb
cV=20
fd= *_i32(a,uint32(fc+cV))
cW=e+cV
cX=cW+fb
h8= *_i32(a,uint32(cX))
fe=h8+fa
bE=base.I32_div_u_s(fd,fe)
ff=h+cV
if uint32(fd)<uint32(fe){aH=e9
ab=aF
goto U
}
bF=ff
cY=cW
gR=gQ
gS=gQ
cY:iX=int64(*_u32(a,uint32(bF)))
iY=int64(*_u32(a,uint32(cY)))
gT=iY*base.I64_extend_i32_u(bE)+gS
gU=iX-(gR+gT&4294967295)
*_u32(a,uint32(bF))=uint32(gU)
fg=4
gV=32
fh=cY+fg
if uint32(fh)<=uint32(cX){bF=bF+fg
cY=fh
gR=int64(uint64(gU)>>(uint(gV)%64))&1
gS=int64(uint64(gT)>>(uint(gV)%64))
goto cY
}
h9= *_i32(a,uint32(fc+20))
if h9!=0{goto cZ
}
if bD<3{goto c0
}
cZ=aF
c0=bD<<2+16
c1:ib= *_i32(a,uint32(h+c0-4))
if ib!=0{aG=cZ
goto V
}
fi=cZ-1
fj=c0-4
if 24<fj{cZ=fi
c0=fj
goto c1
}
aG=fi
V: *_i32(a,uint32(h)+16)=aG
aH=aG
ab=aG
U:fk= *_i32(a,uint32(e)+16)
if fk==aH{goto c2
}
if aH<fk{aJ=bE
goto l
}
W:bG=ff
gW=0
c1=cW
c3:iZ=int64(*_u32(a,uint32(bG)))
i0=int64(*_u32(a,uint32(c1)))
gX=iZ-(gW+i0)
*_u32(a,uint32(bG))=uint32(gX)
fo=4
fp=c1+fo
if uint32(fp)<=uint32(cX){bG=bG+fo
gW=int64(uint64(gX)>>32)&1
c1=fp
goto c3
}
fq=bE+1
fr=ab<<2
ic= *_i32(a,uint32(h+fr+20))
if ic!=0{aJ=fq
goto l
}
if ab<2{c4=ab
goto X
}
c2=fr+20
c3=ab
c4:id= *_i32(a,uint32(h+c2-4))
if id!=0{c4=c3
goto X
}
fs=c3-1
ft=c2-4
if 24<ft{c2=ft
c3=fs
goto c4
}
c4=fs
X: *_i32(a,uint32(h)+16)=c4
aJ=fq
l:fu=aJ+48
*_u8(a,uint32(e8+4))=uint8(fu)
ie= *_i32(a,uint32(h)+20)
if ie!=0{goto Y
}
ig= *_i32(a,uint32(h)+16)
if 2<=ig{goto Y
}
l=e8+5
k=e
n=h
i=s
j=0
o=t
goto b
cV:e7=e6
goto cW
c5:gl=fu
gm=h
aW=s
aX=0
aY=aE+5
goto T
cZ:ia= *_i32(a,uint32(h)+16)
aH=ia
ab=aF
goto U
c0:aG=aF
goto V
c2:aI=aH<<2+16
c6:fl= *_i32(a,uint32(h+aI))
fm= *_i32(a,uint32(e+aI))
if fl!=fm{goto c7
}
fn=4
if 24<aI+fn{aI=aI-fn
goto c6
}
goto W
c7:if uint32(fm)<=uint32(fl){goto W
}
aJ=bE
goto l
Y:if aE==e7-1{goto c5
}
ih=Fn13788(m,h,10,0)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
aE=aE+1
h=ih
goto cX
bj:fx=s
aK=s
goto bk
bl:aL= *_i32(a,uint32(aK)+4)
if 7<aL{goto Z
}
fy=aL<<2
c5= *_i32(a,uint32(fy)+uint32(_consts[8]))
if c5==0{goto Z
}
ik= *_i32(a,uint32(c5))
*_i32(a,uint32(fy)+uint32(_consts[8]))=ik
bI=c5
c8: *_i64(a,uint32(bI)+12)=0
il= *_i32(a,uint32(aK)+16)
fz=il<<2+8
if fz!=0{goto c9
}
da:im=Fn13792(m,bI,1)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
fB=im
goto bm
Z:bH=Fn38022(m,int32(int64(int32(4)<<(uint(aL)%32))+int64(int32(20))))
a=m.M
if bH==0{goto cS
}
*_i32(a,uint32(bH)+4)=aL
*_i32(a,uint32(bH)+8)=int32(1)<<(uint(aL)%32)
bI=bH
goto c8
c9:fA=12
base.MemoryCopy(m,bI+fA,aK+fA,fz)
goto da
bo:iq= *_i32(a,uint32(c)+16)
aQ=iq
ac=aO
goto M
bp:aP=aO
goto N
br:aR=aQ<<2+16
db:fO= *_i32(a,uint32(c+aR))
fP= *_i32(a,uint32(e+aR))
if fO!=fP{goto dc
}
fQ=4
if 24<aR+fQ{aR=aR-fQ
goto db
}
goto O
dc:if uint32(fP)<=uint32(fO){goto O
}
z=bK
goto h
bv:if uint32(fZ)<uint32(f0){goto dd
}
f1=1
de:aT=f1
goto Q
dd:f1= -1
goto de
bw:O=1
goto u
by:if uint32(f5)<uint32(f6){goto df
}
f7=1
dg:O=f7
goto u
df:f7= -1
goto dg
bz:Fn38023(m,N)
a=m.M
goto bA
dh: *_u8(a,uint32(A))=uint8(r)
di=aM+1
if aN==L{gl=r
gm=c
aW=p
aX=q
aY=di
goto T
}
gj=Fn13788(m,c,10,0)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
if p==q{goto di
}
iI=Fn13788(m,q,10,0)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
iK=Fn13788(m,p,10,0)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
c=gj
p=iK
q=iI
aM=di
aN=aN+1
goto L
dj:iF=z+49
*_u8(a,uint32(A))=uint8(iF)
l=A+1
k=e
n=c
i=p
j=q
o=t
goto b
w:iE=57
*_u8(a,uint32(A))=uint8(iE)
a0=dh
a1=p
a2=q
bN=aM+1
goto k
v:if 0<=aT{goto dk
}
dl:iA= *_i32(a,uint32(c)+20)
if iA==0{goto dm
}
if O<=0{ae=r
af=c
goto e
}
dn:ad=Fn13792(m,c,1)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
iD= *_i32(a,uint32(ad)+16)
gc= *_i32(a,uint32(e)+16)
gd=iD-gc
if gd!=0{goto do
}
aV=gc<<2+16
dp:ge= *_i32(a,uint32(ad+aV))
gf= *_i32(a,uint32(e+aV))
if ge!=gf{goto dq
}
gh=4
if 24<aV+gh{aV=aV-gh
goto dp
}
gi=0
dr:dg=gi
ds:if dg<=0{goto dt
}
du:if r==57{dh=ad
goto w
}
ae=z+49
af=ad
e: *_u8(a,uint32(A))=uint8(ae)
l=A+1
k=e
n=af
i=p
j=q
o=t
goto b
bB:gb=z+49
goto bC
A:if O<=0{goto dh
}
if r!=57{goto dj
}
dh=c
goto w
dk:if F==1{goto A
}
if aT!=0{goto A
}
if as&1!=0{goto A
}
goto dl
dm:if O<=0{ae=r
af=c
goto e
}
iB= *_i32(a,uint32(c)+16)
if 1<iB{goto dn
}
ae=r
af=c
goto e
do:gi=gd
goto dr
dq:if uint32(ge)<uint32(gf){goto dv
}
gg=1
dw:dg=gg
goto ds
dv:gg= -1
goto dw
dt:if dg!=0{ae=r
af=ad
goto e
}
if z&1==0{ae=r
af=ad
goto e
}
goto du
di:gk=Fn13788(m,p,10,0)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
c=gj
p=gk
q=gk
aM=di
aN=aN+1
goto L
cU:if uint32(gq)<=uint32(gp){a0=ag
a1=aW
a2=aX
bN=aY
goto k
}
goto z
cP:gu=f+dl
gv=1
iQ=gt+gv
*_u8(a,uint32(gu-gv))=uint8(iQ)
l=gu
k=e
n=a0
i=a1
j=a2
o=t
goto b
bf:a3=0
a4=g
a5=bO
goto d
bb:Fn38023(m,k)
a=m.M
goto K
bc:if j==0{goto B
}
if i==j{goto B
}
gz= *_i32(a,uint32(j)+4)
if 8<=gz{goto dx
}
gA=gz<<2
iT= *_i32(a,uint32(gA)+uint32(_consts[8]))
*_i32(a,uint32(j))=iT
*_i32(a,uint32(gA)+uint32(_consts[8]))=j
B:gB= *_i32(a,uint32(i)+4)
if 8<=gB{goto dy
}
gC=gB<<2
iU= *_i32(a,uint32(gC)+uint32(_consts[8]))
*_i32(a,uint32(i))=iU
*_i32(a,uint32(gC)+uint32(_consts[8]))=i
goto bd
dx:Fn38023(m,j)
a=m.M
goto B
dy:Fn38023(m,i)
a=m.M
if n!=0{B=l
u=n
C=o
goto c
}
a6=l
bR=o
goto p
a9:gG=1
gH=gF+gG
gI=bP
gJ=bQ+f-gG
goto ba
aN:Fn38023(m,u)
a=m.M
a6=B
bR=C
goto p
}
func Fn15253(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aG,f0,f1,f2,c,x,bX,K,f3,f4,f5,f6,f7,f8,bY,L int32
var N,aH,f9,ga,gb,gc,gd,y,ge,aI,aJ,gf,O,gg,gh,gi int32
var gj,gk,v,aK,gl,gm,P,gn,aL,bZ,b0,b1,b2,gp,gq,Q int32
var i,b,e,gr,gs,gt,gu,gv,gw,gx,gy,b3,b4,aM,gz,b5 int32
var b6,gA,gB,gC,gD,b7,gE,b8,gF,gG,b9,gH,gI,R,gJ,gK int32
var S,gL,ca,cb,gM,gN,aN,aO,cc,aP,aQ,cd,gO,ce,T,cf int32
var cg,ch,ci,cj,ck,aR,aS,aT,U,aU,cl,cm,V,cn,co,cp int32
var W,cq,cr,cs,ct,cu,cv,cw,z,gP,gQ,gR,gS,aV,gT,gU int32
var gV,aW,cx,cy,cz,j,gW,cA,gX,cB,aX,gY,gZ,aY,g0,g1 int32
var g2,cC,aZ,cD,cE,g3,cF,a0,g4,g5,a1,g6,g7,g8,cG,a2 int32
var cH,cI,cJ,cK,a3,cL,cM,cN,cO,a4,cP,cQ,cR,cS,cT,a5 int32
var g9,a6,cU,cV,cW,cX,cY,cZ,c0,ha,hb,a7,a8,c1,c2,c3 int32
var a9,c4,c5,hc,ba,c6,c7,c8,c9,da,db,dc,hd,he,hf,hg int32
var A,dd,bb,de,hh,df,hi,hj,bc,h,dg,bd,X,Y,be,Z int32
var dh,hk,hl,hm,hn,ho,hp,B,w,f,hq,aa,di,dj,dk,bf int32
var hr,dl,dm,hs,dn,ht,do,dp,bg,hu,dq,dr,hv,ds,hw,hx int32
var hy,hz,hA,hB,dt,du,dv,dw,dx,dy,bh,bi,bj,ab,bk,dz int32
var dA,ac,dB,dC,dD,ad,dE,dF,dG,dH,dI,dJ,dK,hC,hD,hE int32
var dL,hF,dM,hG,dN,hH,hI,hJ,hK,hL,hM,hN,dO,hO,hP,dP int32
var dQ,hQ,hR,bl,bm,dR,bn,bo,dS,hS,dT,ae,hT,hU,dU,bp int32
var dV,bq,hV,hW,hX,dW,hY,hZ,dX,af,h0,dY,dZ,d0,d1,C int32
var k,d,p,g,d2,ag,h1,h2,h3,d3,d4,d5,D,l,E,h4 int32
var h5,h6,d6,d7,br,q,r,s,t,n,ah,ai,bs,d8,d9,ea int32
var eb,ec,aj,ed,ee,ef,h7,eg,h8,eh,h9,ia,ib,ic,id,ei int32
var ej,ie,ek,ig,el,ih,ii,em,ij,en,eo,ep,eq,er,bt,es int32
var et,eu,ev,ew,bu,ik,il,im,in,io,ip,iq,ex,ey,ez,eA int32
var eB,bv,eC,eD,eE,eF,eG,bw,ir,is,it,iu,iv,iw,u,ak int32
var eH,eI,bx,eJ,eK,eL,eM,ix,iy,by,bz,eN,bA,bB,eO,iz int32
var eP,al,iA,iB,bC,eQ,iC,iD,iE,iF,am,an,iG,iH,eR,iI int32
var iJ,iK,iL,ao,iM,eS,iN,iO,iP,iQ,iR,bD,eT,eU,eV,ap int32
var iS,eW,aq,bE,eX,iT,eY,eZ,ar,e0,bF,e1,F,G,e2,e3 int32
var e4,e5,iU,as,at,iV,e6,au,e7,e8,bG,e9,fa,iW,fb,iX int32
var iY,iZ,av,fc,fd,bH,fe,ff,bI,i0,aw,fg,fh,fi,i1,fj int32
var ax,fk,fl,bJ,fm,fn,bK,fo,fp,fq,ay,i2,fr,az,bL,fs int32
var i3,ft,fu,aA,fv,bM,fw,H,I,fx,fy,fz,fA,i4,aB,aC int32
var i5,fB,aD,fC,fD,bN,fE,fF,i6,i7,i8,i9,ja,jb,jc,fG int32
var fH,jd,bO,fI,je,jf,fJ,fK,fL,jg,jh,ji,jj,fM,jk,jl int32
var jm,fN,jn,fO,jo,bP,jp,jq,jr,js,jt,J,ju,bQ,bR,jv int32
var jw,jx,jy,jz,fP,fQ,jA,fR,fS,fT,jB,fU,bS,jC,jD,aE int32
var jE,jF,jG,fV,fW,jH,jI,bT,bU,fX,bV,bW,fY,jJ,fZ,aF int32
var jK,jL,jM,o int32
_,_,_,_,_,_=hn,hW,h3,iK,iV,i5
aG=0
f0=m.G0
f1=m.G4
if f0-f1<65536{goto ai
}
f2=m.G0
c=f2-80
m.G0=c
x=115
if l0==0{o=x
goto f
}
if l2<0{o=x
goto f
}
if l2!=0{goto aj
}
bX=1
ak:if bX==0{o=x
goto f
}
K= *_i32(a,uint32(l0)+36)
if K==0{o=x
goto f
}
f3= *_i32(a,uint32(K))
if f3==0{o=x
goto f
}
f4= *_i32(a,uint32(l0)+212)
if f4!=0{goto s
}
f5= *_i32(a,uint32(K)+52)
*_i32(a,uint32(K)+52)=f5|64
f6= *_i32(a,uint32(l0)+172)
if f6==0{goto al
}
am:if l3!=0{L=l2
N=aG
goto t
}
if l1==0{L=l2
N=aG
goto t
}
if l2==0{L=l2
N=aG
goto t
}
f8=int32(*_u8(a,uint32(l1+l2-1)))
bY=base.B2i32(f8==13)
L=l2-bY
N=bY
t:aH= *_i32(a,uint32(l0)+36)
f9= *_i32(a,uint32(aH)+12)
ga= *_i32(a,uint32(aH)+16)
gb= *_i32(a,uint32(aH))
gc=Fn15570(m,gb,L,l1)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
y= *_i32(a,uint32(l0)+36)
ge= *_i32(a,uint32(y))
aI= *_i32(a,uint32(ge)+16)
if aI==0{goto F
}
if y==0{goto F
}
aJ= *_i32(a,uint32(aI))
*_i32(a,uint32(y)+12)=aJ
*_i32(a,uint32(y)+16)=ga-f9+aJ
gf= *_i32(a,uint32(aI)+8)
*_i32(a,uint32(y)+20)=aJ+gf
F:O= *_i32(a,uint32(l0)+36)
if gc<0{goto an
}
if O==0{goto b
}
gj= *_i32(a,uint32(O)+16)
gk= *_i32(a,uint32(O)+12)
if 4097<=gj-gk{goto ao
}
ap:gq= *_i32(a,uint32(l0)+212)
if gq!=0{goto b
}
aq:Q= *_i32(a,uint32(l0)+36)
i= *_i32(a,uint32(Q)+20)
b= *_i32(a,uint32(Q)+16)
if i==b{goto b
}
e=i-b
gr= *_i32(a,uint32(l0)+172)
switch gr+1{case 0:goto b
case 1:goto ar
case 2,5,15:goto as
default:case 4:goto at
case 7:goto au
case 8:goto av
case 10:goto aw
case 18:goto ax
}
*_i32(a,uint32(c)+32)=9742597
dX=1
af=0
Fn15275(m,l0,dX,dX,3,af,af,af,af,8635152,c+32)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
*_i32(a,uint32(l0)+172)= -1
c:jj= *_i32(a,uint32(l0)+212)
if jj==0{goto aq
}
b:fM= *_i32(a,uint32(l0)+36)
jk= *_i32(a,uint32(fM)+16)
jl= *_i32(a,uint32(fM)+12)
jm=int32(*_u8(a,uint32(l0)+362))
if jm&8!=0{goto ay
}
fN=10000000
az:if uint32(fN)<uint32(jk-jl){goto aA
}
aB:fO= *_i32(a,uint32(l0)+84)
if fO!=0{goto aC
}
aD:if N==0{goto G
}
bP= *_i32(a,uint32(l0)+36)
jp= *_i32(a,uint32(bP)+12)
jq= *_i32(a,uint32(bP)+16)
jr= *_i32(a,uint32(bP))
js=Fn15570(m,jr,1,9718170)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
J= *_i32(a,uint32(l0)+36)
ju= *_i32(a,uint32(J))
bQ= *_i32(a,uint32(ju)+16)
if bQ==0{goto H
}
if J==0{goto H
}
bR= *_i32(a,uint32(bQ))
*_i32(a,uint32(J)+12)=bR
*_i32(a,uint32(J)+16)=jq-jp+bR
jv= *_i32(a,uint32(bQ)+8)
*_i32(a,uint32(J)+20)=bR+jv
H:if 0<=js{goto G
}
jw= *_i32(a,uint32(l0)+36)
jx= *_i32(a,uint32(jw))
jy= *_i32(a,uint32(jx)+28)
Fn15274(m,l0,jy)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
s:jM= *_i32(a,uint32(l0)+84)
o=jM
f:m.G0=c+80
return o
ai:base.Wasm_trap_unreachable()
for{}
aj:bX=l1
goto ak
al:Fn15232(m,l0)
a=m.M
f7=m.ExcPending
if f7==0{goto am
}
a:return 0
an:gg= *_i32(a,uint32(O))
gh= *_i32(a,uint32(gg)+28)
Fn15274(m,l0,gh)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
goto s
ao:v= *_i32(a,uint32(l0)+36)
aK= *_i32(a,uint32(v))
if aK==0{goto I
}
gl= *_i32(a,uint32(v)+16)
gm= *_i32(a,uint32(v)+12)
P=gl-gm
if uint32(P)<81{goto I
}
gn= *_i32(a,uint32(aK)+16)
aL=Fn15074(m,gn,P-80)
a=m.M
if aL!=0{goto aE
}
b2=P
aF:gp= *_i32(a,uint32(aK)+16)
Fn15086(m,gp,v,b2)
a=m.M
I:goto ap
aE:bZ= *_i32(a,uint32(v)+36)
b0=bZ+aL
if uint32(b0)<uint32(bZ){goto aG
}
b1=b0
aH: *_i32(a,uint32(v)+36)=b1
b2=P-aL
goto aF
aG:b1= -1
goto aH
u:bO= *_i32(a,uint32(l0))
if bO==0{goto o
}
fI= *_i32(a,uint32(bO)+44)
if fI!=0{goto aI
}
fK=bO
aJ:fL= *_i32(a,uint32(fK)+48)
if fL==0{goto o
}
jg= *_i32(a,uint32(l0)+212)
if jg!=0{goto o
}
jh= *_i32(a,uint32(l0)+4)
m.T0[fL].(func(*base.Module,int32))(m,jh)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
o: *_i32(a,uint32(l0)+172)=1
goto c
J:Fn15366(m,fH)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto b
g:is= *_i32(a,uint32(l0)+324)
if is!=0{goto aK
}
iv=Fn15237(m,l0)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
u=iv
aL:if u==0{goto aM
}
iA= *_i32(a,uint32(l0)+104)
if iA==0{goto i
}
iB= *_i32(a,uint32(l0)+12)
if iB==0{goto i
}
bC= *_i32(a,uint32(l0)+8)
if bC==0{goto i
}
eQ= *_i32(a,uint32(l0)+52)
if eQ==0{goto i
}
iC= *_i32(a,uint32(bC)+12)
if eQ!=iC{goto i
}
iD=Fn15530(m,l0+108,bC)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
iF= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=iD&iF
i:am= *_i32(a,uint32(l0)+36)
an= *_i32(a,uint32(am)+16)
iG=int32(*_u8(a,uint32(an)))
switch iG-47{case 0:goto aN
default:case 15:goto aO
}
aP: *_i32(a,uint32(c)+48)=u
bI=0
Fn15275(m,l0,1,73,3,u,bI,bI,bI,9737467,c+48)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
aw= *_i32(a,uint32(l0)+56)
if 0<aw{goto aQ
}
aR:ax= *_i32(a,uint32(l0)+236)
if 0<ax{goto aS
}
aT:bK= *_i32(a,uint32(c)+68)
if bK<=0{goto p
}
fo= *_i32(a,uint32(l0)+328)
fp=fo-bK
if 0<bK{goto aU
}
aV: *_i32(a,uint32(l0)+328)=fp
p:jc= *_i32(a,uint32(l0)+188)
if jc!=0{goto aW
}
fG=14
aX: *_i32(a,uint32(l0)+172)=fG
goto c
d: *_i32(a,uint32(l0)+172)=6
goto c
aY:if base.B2i32(l3==0)&base.B2i32(uint32(e)<3)!=0{goto b
}
em=int32(*_u8(a,uint32(b)+2))
if em!=91{goto aZ
}
if base.B2i32(l3==0)&base.B2i32(uint32(e)<9)!=0{goto b
}
il=int32(*_u8(a,uint32(b)+3))
if il!=67{goto d
}
im=int32(*_u8(a,uint32(b)+4))
if im!=68{goto d
}
in=int32(*_u8(a,uint32(b)+5))
if in!=65{goto d
}
io=int32(*_u8(a,uint32(b)+6))
if io!=84{goto d
}
ip=int32(*_u8(a,uint32(b)+7))
if ip!=65{goto d
}
iq=int32(*_u8(a,uint32(b)+8))
if iq!=91{goto d
}
if l3==0{goto a0
}
a1: *_i32(a,uint32(l0)+172)=8
Fn15240(m,l0)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
*_i32(a,uint32(l0)+172)=7
goto c
at:if l3!=0{goto K
}
dY= *_i32(a,uint32(l0)+472)
dZ=1
d0= *_i32(a,uint32(l0)+204)
if uint32(d0)<=uint32(dZ){goto a2
}
d1=d0
a3:C=b+d1
if uint32(i)<=uint32(C){goto a4
}
k=dY
d=C
p=C
a5:g=int32(*_u8(a,uint32(d)))
switch k-32{case 0:goto a6
case 1,2,3,4,5,6,7,8,9,10,11,12:goto L
case 13:goto a7
default:}
if k!=0{goto a8
}
l=p
M:E=0
switch g-34{case 0,5:goto a9
case 1,2,3,4,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25:q=E
r=l
goto h
case 26:goto ba
default:}
if g!=93{q=E
r=l
goto h
}
a9:s=g
t=l
n=d+1
j:if uint32(n)<uint32(i){k=s
d=n
p=t
goto a5
}
ah=s
ai=n
bs=t
bb:d8=0
if ah!=0{goto bc
}
d9=d8
bd:if d9!=0{goto be
}
ea=3
if ai-bs<ea{goto bf
}
eb=ai-ea
bg:ec=eb
bh:aj=ec-b
if 0<=aj{goto bi
}
ed=d8
bj: *_i32(a,uint32(l0)+472)=ed
ee=0
if ee<aj{goto bk
}
ef=ee
bl: *_i32(a,uint32(l0)+204)=ef
if 0<=aj{goto b
}
K:Fn15250(m,l0)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
*_i32(a,uint32(l0)+216)=2
eg= *_i32(a,uint32(l0))
if eg==0{goto v
}
h8= *_i32(a,uint32(l0)+212)
if h8!=0{goto v
}
eh= *_i32(a,uint32(eg)+104)
if eh==0{goto v
}
h9= *_i32(a,uint32(l0)+4)
ia= *_i32(a,uint32(l0)+220)
ib= *_i32(a,uint32(l0)+228)
ic= *_i32(a,uint32(l0)+224)
m.T0[eh].(func(*base.Module,int32,int32,int32,int32))(m,h9,ia,ib,ic)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
v:ei=0
*_i32(a,uint32(l0)+216)=ei
ej= *_i32(a,uint32(l0)+352)
if ej==ei{goto N
}
Fn15181(m,ej,10347,l0)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
ek= *_i32(a,uint32(l0)+352)
if ek==0{goto bm
}
ig= *_i32(a,uint32(ek)+8)
el=ig
bn:if el!=0{goto N
}
ih= *_i32(a,uint32(l0)+352)
Fn15165(m,ih,0)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
*_i32(a,uint32(l0)+352)=0
N: *_i32(a,uint32(l0)+172)=4
goto c
O:Fn15273(m,l0)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
goto g
as:h=Q
dg=0
bd=b
bo:X=bd
Y=dg
be=bd
bp:Z=int32(*_u8(a,uint32(X)))
if Z==32{goto w
}
if 2<=uint32((Z-9)&255){goto bq
}
if Z!=10{goto w
}
dh=1
*_i32(a,uint32(h)+32)=dh
hk= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+28)=hk+dh
br:dU=Y+1
if dU<Y{goto bs
}
bp=dU
bt:dV=1
bq=X+dV
hV=int32(*_u8(a,uint32(bq)))
if hV!=0{X=bq
Y=bp
be=be+dV
goto bp
}
*_i32(a,uint32(h)+16)=bq
hW=Fn15280(m,l0)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
dW= *_i32(a,uint32(l0)+36)
hY= *_i32(a,uint32(dW)+16)
h=dW
dg=bp
bd=hY
goto bo
aw:if l3!=0{goto P
}
ba=0
if ba<e{goto bu
}
c6=ba
bv:c7=1
c8= *_i32(a,uint32(l0)+204)
if uint32(c8)<=uint32(c7){goto bw
}
c9=c8
bx:da=b+c9
db=Fn37982(m,da,62,i-da)
a=m.M
if db!=0{goto by
}
dc=c6
bz: *_i32(a,uint32(l0)+204)=dc
if e<0{goto P
}
if db==0{goto b
}
P:hd= *_i32(a,uint32(l0)+324)
if hd!=0{goto bA
}
Fn15238(m,l0)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
hj= *_i32(a,uint32(l0)+188)
bc=hj
Q:if bc==0{goto bB
}
*_i32(a,uint32(l0)+172)=7
goto c
av:cJ=int32(*_u8(a,uint32(b)))
if cJ!=38{goto bC
}
if l3!=0{goto R
}
a6=0
if a6<e{goto bD
}
cU=a6
bE:cV=1
cW= *_i32(a,uint32(l0)+204)
if uint32(cW)<=uint32(cV){goto bF
}
cX=cW
bG:cY=b+cX
cZ=Fn37982(m,cY,59,i-cY)
a=m.M
if cZ!=0{goto bH
}
c0=cU
bI: *_i32(a,uint32(l0)+204)=c0
if e<0{goto R
}
if cZ==0{goto b
}
R:Fn15234(m,l0)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
goto c
au:R=0
*_i32(a,uint32(c)+76)=R
*_i32(a,uint32(c)+72)=R
gJ= *_i32(a,uint32(Q)+28)
*_i32(a,uint32(c)+68)=R
if base.B2i32(l3==R)&base.B2i32(uint32(e)<2)!=0{goto b
}
gK=int32(*_u8(a,uint32(b)))
if gK!=60{goto bJ
}
if l3==0{goto bK
}
bL:z= *_i32(a,uint32(l0)+236)
if z==0{goto bM
}
j= *_i32(a,uint32(l0)+240)
gW= *_i32(a,uint32(l0)+232)
cA= *_i32(a,uint32(gW))
if cA== -2{goto bN
}
if z<j{goto bO
}
if j<=0{goto bP
}
if 536870911<uint32(j){goto O
}
cF=1
a0=int32(uint32(j+cF)>>(uint(cF)%32))+j
bQ:g4= *_i32(a,uint32(l0)+244)
g5= *(*int32)(unsafe.Add(a,_consts[23]))
a1=m.T0[g5].(func(*base.Module,int32,int32)int32)(m,g4,a0<<2)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
if a1==0{goto bR
}
*_i32(a,uint32(l0)+240)=a0
*_i32(a,uint32(l0)+244)=a1
g8= *_i32(a,uint32(l0)+236)
cG=g8
a2=a1
bS:cH=2
*_i32(a,uint32(a2+cG<<(uint(cH)%32)))=cA
cI= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(l0)+236)=cI+1
*_i32(a,uint32(l0)+232)=a2+cI<<(uint(cH)%32)
goto g
ax:if base.B2i32(l3==0)&base.B2i32(uint32(e)<2)!=0{goto b
}
gx=int32(*_u8(a,uint32(b)))
if gx!=60{goto S
}
gy=int32(*_u8(a,uint32(b)+1))
if gy!=63{goto S
}
if l3==0{goto bT
}
bU:gA=int32(*_u8(a,uint32(b)+2))
if gA!=120{goto k
}
gB=int32(*_u8(a,uint32(b)+3))
if gB!=109{goto k
}
gC=int32(*_u8(a,uint32(b)+4))
if gC!=108{goto k
}
gD=int32(*_u8(a,uint32(b)+5))
b7=gD-9
if 23<uint32(b7){goto k
}
if int32(1)<<(uint(b7)%32)&8388627==0{goto k
}
Fn15247(m,l0)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto u
ar:if base.B2i32(l3==0)&base.B2i32(uint32(e)<4)!=0{goto b
}
gs=int32(*_u8(a,uint32(b)))
if gs!=76{goto l
}
gt=int32(*_u8(a,uint32(b)+1))
if gt!=111{goto l
}
gu=int32(*_u8(a,uint32(b)+2))
if gu!=167{goto l
}
if l3!=0{goto l
}
if 199<uint32(e){goto l
}
gv=int32(*_u8(a,uint32(b)+3))
if gv==148{goto b
}
l:Fn15290(m,l0)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
*_i32(a,uint32(l0)+172)=17
goto c
S:b9=Fn15579(m,9433393)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
*_i32(a,uint32(l0)+20)=b9
if b9!=0{goto u
}
Fn15273(m,l0)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
goto c
bT:b3= *_i32(a,uint32(l0)+204)
if b3!=0{goto bV
}
b4=2
bW:aM=b+b4
gz=Fn38006(m,aM,9357749)
a=m.M
if gz!=0{goto bX
}
if uint32(i-aM)<2{goto bY
}
b5=i-1
bZ:b6=b5-b
if!(b6<0){*_i32(a,uint32(l0)+204)=b6
goto b
}
bX: *_i32(a,uint32(l0)+204)=0
goto bU
bV:b4=b3
goto bW
bY:b5=aM
goto bZ
k:b8=Fn15579(m,9433393)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
*_i32(a,uint32(l0)+20)=b8
if b8!=0{goto u
}
Fn15273(m,l0)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
goto c
bJ: *_i32(a,uint32(c)+64)=9002792
S=0
Fn15275(m,l0,1,4,3,S,S,S,S,8635152,c- -64)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
*_i32(a,uint32(l0)+172)= -1
ca= *_i32(a,uint32(l0))
if ca==0{goto T
}
cb= *_i32(a,uint32(ca)+52)
if cb==0{goto T
}
gM= *_i32(a,uint32(l0)+4)
m.T0[cb].(func(*base.Module,int32))(m,gM)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
T:aN= *_i32(a,uint32(l0)+8)
if aN==0{goto b
}
aO= *_i32(a,uint32(aN)+56)
cc=8488042
if aO==cc{goto b0
}
if aO==0{goto b1
}
aP=aO
aQ=cc
b2:cd=int32(*_u8(a,uint32(aP)))
gO=int32(*_u8(a,uint32(aQ)))
if cd!=gO{goto b3
}
ce=1
if cd!=0{aP=aP+ce
aQ=aQ+ce
goto b2
}
T=1
x:if T==0{goto b
}
fH=aN
goto J
b0:T=1
goto x
b1:T=0
goto x
b3:T=0
goto x
bK:cf= *_i32(a,uint32(l0)+472)
cg= *_i32(a,uint32(l0)+36)
ch= *_i32(a,uint32(cg)+16)
ci=1
cj= *_i32(a,uint32(l0)+204)
if uint32(cj)<=uint32(ci){goto b4
}
ck=cj
b5:aR=ch+ck
aS= *_i32(a,uint32(cg)+20)
if uint32(aR)<uint32(aS){goto b6
}
co=cf
cp=aR
b7:W=cp-ch
cq=0
if cq<W{goto b8
}
cr=cq
b9:cs=0
if cs<=W{goto ca
}
ct=cs
cb:cu=ct
cv=cr
cw=int32(uint32(W)>>31)
cc: *_i32(a,uint32(l0)+472)=cu
*_i32(a,uint32(l0)+204)=cv
if cw==0{goto b
}
goto bL
cd:cu=cm
cv=0
cw=1
goto cc
b4:ck=ci
goto b5
b6:aT=aR
U=cf
ce:aU=int32(*_u8(a,uint32(aT)))
if U!=0{goto cf
}
cm=0
switch aU-34{case 0,5:goto cg
default:V=cm
case 28:goto cd
}
U:cn=aT+1
if uint32(cn)<uint32(aS){aT=cn
U=V
goto ce
}
co=V
cp=aS
goto b7
cf:if U!=aU{goto ch
}
cl=0
ci:V=cl
goto U
ch:cl=U
goto ci
cg:V=aU
goto U
b8:cr=W
goto b9
ca:ct=co
goto cb
bM:gP= *_i32(a,uint32(l0)+240)
if 0<gP{goto cj
}
gR= *_i32(a,uint32(l0)+244)
gS= *(*int32)(unsafe.Add(a,_consts[23]))
aV=m.T0[gS].(func(*base.Module,int32,int32)int32)(m,gR,40)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
if aV==0{goto ck
}
*_i32(a,uint32(l0)+240)=10
*_i32(a,uint32(l0)+244)=aV
gV= *_i32(a,uint32(l0)+236)
aW=aV
cx=gV
cl:cy=2
*_i32(a,uint32(cx<<(uint(cy)%32)+aW))= -1
cz= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(l0)+236)=cz+1
*_i32(a,uint32(l0)+232)=aW+cz<<(uint(cy)%32)
goto g
cj:gQ= *_i32(a,uint32(l0)+244)
aW=gQ
cx=0
goto cl
ck:Fn15273(m,l0)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
goto g
bN:if z<j{goto cm
}
if j<=0{goto cn
}
if 536870911<uint32(j){goto O
}
cB=1
aX=int32(uint32(j+cB)>>(uint(cB)%32))+j
co:gY= *_i32(a,uint32(l0)+244)
gZ= *(*int32)(unsafe.Add(a,_consts[23]))
aY=m.T0[gZ].(func(*base.Module,int32,int32)int32)(m,gY,aX<<2)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
if aY==0{goto cp
}
*_i32(a,uint32(l0)+240)=aX
*_i32(a,uint32(l0)+244)=aY
g2= *_i32(a,uint32(l0)+236)
cC=g2
aZ=aY
cq:cD=2
*_i32(a,uint32(aZ+cC<<(uint(cD)%32)))= -1
cE= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(l0)+236)=cE+1
*_i32(a,uint32(l0)+232)=aZ+cE<<(uint(cD)%32)
goto g
cm:gX= *_i32(a,uint32(l0)+244)
cC=z
aZ=gX
goto cq
cn:aX=10
goto co
cp:Fn15273(m,l0)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
goto g
bO:g3= *_i32(a,uint32(l0)+244)
cG=z
a2=g3
goto bS
bP:a0=10
goto bQ
bR:Fn15273(m,l0)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
goto g
cr:if cK==33{goto aY
}
goto d
cs:if l3!=0{goto q
}
if 299<uint32(e){goto q
}
hb= *_i32(a,uint32(l0)+204)
a7=b+hb
if uint32(a7)<uint32(i){goto ct
}
c3=a7
cu:a9=c3-b
c4=0
if c4<a9{goto cv
}
c5=c4
cw: *_i32(a,uint32(l0)+204)=c5
if 0<=a9{goto b
}
q: *_i32(a,uint32(l0)+204)=0
Fn15217(m,l0,base.B2i32(l3==0))
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
goto c
bC:if cJ!=60{goto cs
}
if base.B2i32(l3==0)&base.B2i32(uint32(e)<2)!=0{goto b
}
cK=int32(*_u8(a,uint32(b)+1))
switch cK-47{case 0:goto cx
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto d
case 16:default:goto cr
}
if l3==0{goto cy
}
cz:Fn15221(m,l0)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
*_i32(a,uint32(l0)+172)=7
goto c
cx: *_i32(a,uint32(l0)+172)=9
goto c
cy:a3=2
cL= *_i32(a,uint32(l0)+36)
cM= *_i32(a,uint32(cL)+16)
cN= *_i32(a,uint32(l0)+204)
if cN!=0{goto cA
}
cO=a3
cB:a4=cM+cO
cP=Fn38006(m,a4,9357749)
a=m.M
if cP==0{goto cC
}
*_i32(a,uint32(l0)+204)=0
a5=cP
V:if a5==0{goto b
}
goto cz
cA:cO=cN
goto cB
cC:cQ= *_i32(a,uint32(cL)+20)
cR=cQ-a3
if uint32(cQ-a4)<uint32(a3){goto cD
}
cS=cR+1
cE:cT=cS-cM
if 0<=cT{goto cF
}
*_i32(a,uint32(l0)+204)=0
a5=cR
goto V
cD:cS=a4
goto cE
cF: *_i32(a,uint32(l0)+204)=cT
a5=0
goto V
bD:cU=e
goto bE
bF:cX=cV
goto bG
bH:c0=a6
goto bI
ct:a8=a7
cG:c1=int32(*_u8(a,uint32(a8)))
if c1==38{goto q
}
if c1==60{goto q
}
c2=a8+1
if uint32(c2)<uint32(i){a8=c2
goto cG
}
c3=e+b
goto cu
cv:c5=a9
goto cw
bu:c6=e
goto bv
bw:c9=c7
goto bx
by:dc=ba
goto bz
bA:he= *_i32(a,uint32(l0)+344)
hf= *_i32(a,uint32(l0)+188)
Fn15246(m,l0,he+hf<<4-16)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
A= *_i32(a,uint32(l0)+188)
if A<=0{goto cH
}
dd=1
bb=A-dd
*_i32(a,uint32(l0)+188)=bb
de= *_i32(a,uint32(l0)+196)
if A!=dd{goto cI
}
df=0
cJ: *_i32(a,uint32(l0)+184)=df
*_i32(a,uint32(de+bb<<2))=0
bc=bb
goto Q
cH:bc=A
goto Q
cI:hh= *_i32(a,uint32(de+A<<2-8))
df=hh
goto cJ
bB: *_i32(a,uint32(l0)+172)=14
goto c
w:hU= *_i32(a,uint32(h)+32)
*_i32(a,uint32(h)+32)=hU+1
goto br
cK: *_i32(a,uint32(h)+16)=X
if Y<5{B=h
goto y
}
hl=int32(*_u8(a,uint32(h)+52))
if hl&64!=0{B=h
goto y
}
hm= *_i32(a,uint32(h)+20)
if 249<hm-be{B=h
goto y
}
hn=Fn15280(m,l0)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
hp= *_i32(a,uint32(l0)+36)
B=hp
y:w= *_i32(a,uint32(B)+20)
f= *_i32(a,uint32(B)+16)
if w==f{goto b
}
hq=int32(*_u8(a,uint32(f)))
if hq!=60{goto e
}
aa=w-f
if base.B2i32(l3==0)&base.B2i32(uint32(aa)<2)!=0{goto b
}
di=int32(*_u8(a,uint32(f)+1))
if di!=33{goto cL
}
if base.B2i32(l3==0)&base.B2i32(uint32(aa)<3)!=0{goto b
}
dn=int32(*_u8(a,uint32(f)+2))
if dn==45{goto cM
}
ds= *_i32(a,uint32(l0)+172)
if ds!=1{dO=ds
goto W
}
if base.B2i32(l3==0)&base.B2i32(uint32(aa)<9)!=0{goto b
}
if dn!=68{goto e
}
hw=int32(*_u8(a,uint32(f)+3))
if hw!=79{goto e
}
hx=int32(*_u8(a,uint32(f)+4))
if hx!=67{goto e
}
hy=int32(*_u8(a,uint32(f)+5))
if hy!=84{goto e
}
hz=int32(*_u8(a,uint32(f)+6))
if hz!=89{goto e
}
hA=int32(*_u8(a,uint32(f)+7))
if hA!=80{goto e
}
hB=int32(*_u8(a,uint32(f)+8))
if hB!=69{goto e
}
if l3==0{goto cN
}
cO: *_i32(a,uint32(l0)+216)=1
Fn15236(m,l0)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
hD= *_i32(a,uint32(l0)+36)
hE= *_i32(a,uint32(hD)+16)
dL=int32(*_u8(a,uint32(hE)))
if dL!=62{goto cP
}
Fn15283(m,l0)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
cQ: *_i32(a,uint32(l0)+216)=2
dM= *_i32(a,uint32(l0))
if dM==0{goto z
}
hG= *_i32(a,uint32(l0)+212)
if hG!=0{goto z
}
dN= *_i32(a,uint32(dM)+104)
if dN==0{goto z
}
hH= *_i32(a,uint32(l0)+4)
hI= *_i32(a,uint32(l0)+220)
hJ= *_i32(a,uint32(l0)+228)
hK= *_i32(a,uint32(l0)+224)
m.T0[dN].(func(*base.Module,int32,int32,int32,int32))(m,hH,hI,hJ,hK)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
z: *_i32(a,uint32(l0)+216)=0
Fn15251(m,l0)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
*_i32(a,uint32(l0)+172)=4
goto c
bq:if Z!=13{goto cK
}
goto w
W:if dO==14{goto cR
}
*_i32(a,uint32(l0)+172)=6
goto c
e:hN= *_i32(a,uint32(l0)+172)
dO=hN
goto W
cL:if di!=63{goto e
}
if l3==0{goto cS
}
cT:Fn15221(m,l0)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
goto c
cS:dj= *_i32(a,uint32(l0)+204)
if dj!=0{goto cU
}
dk=2
cV:bf=f+dk
hr=Fn38006(m,bf,9357749)
a=m.M
if hr!=0{goto cW
}
if uint32(w-bf)<2{goto cX
}
dl=w-1
cY:dm=dl-f
if!(dm<0){*_i32(a,uint32(l0)+204)=dm
goto b
}
cW: *_i32(a,uint32(l0)+204)=0
goto cT
cU:dk=dj
goto cV
cX:dl=bf
goto cY
cM:if base.B2i32(l3==0)&base.B2i32(uint32(aa)<4)!=0{goto b
}
ht=int32(*_u8(a,uint32(f)+3))
if ht!=45{goto e
}
if l3==0{goto cZ
}
c0:Fn15220(m,l0)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
goto c
cZ:do= *_i32(a,uint32(l0)+204)
if do!=0{goto c1
}
dp=4
c2:bg=f+dp
hu=Fn38006(m,bg,9357934)
a=m.M
if hu!=0{goto c3
}
if uint32(w-bg)<3{goto c4
}
dq=w-2
c5:dr=dq-f
if!(dr<0){*_i32(a,uint32(l0)+204)=dr
goto b
}
c3: *_i32(a,uint32(l0)+204)=0
goto c0
c1:dp=do
goto c2
c4:dq=bg
goto c5
cN:dt= *_i32(a,uint32(l0)+472)
du= *_i32(a,uint32(l0)+36)
dv= *_i32(a,uint32(du)+16)
dw=1
dx= *_i32(a,uint32(l0)+204)
if uint32(dx)<=uint32(dw){goto c6
}
dy=dx
c7:bh=dv+dy
bi= *_i32(a,uint32(du)+20)
if uint32(bh)<uint32(bi){goto c8
}
dC=dt
dD=bh
c9:ad=dD-dv
dE=0
if dE<ad{goto da
}
dF=dE
db:dG=0
if dG<=ad{goto dc
}
dH=dG
dd:dI=dH
dJ=dF
dK=int32(uint32(ad)>>31)
de: *_i32(a,uint32(l0)+472)=dI
*_i32(a,uint32(l0)+204)=dJ
if dK==0{goto b
}
goto cO
df:dI=dA
dJ=0
dK=1
goto de
c6:dy=dw
goto c7
c8:bj=bh
ab=dt
dg:bk=int32(*_u8(a,uint32(bj)))
if ab!=0{goto dh
}
dA=0
switch bk-34{case 0,5:goto di
default:ac=dA
case 28:goto df
}
X:dB=bj+1
if uint32(dB)<uint32(bi){bj=dB
ab=ac
goto dg
}
dC=ac
dD=bi
goto c9
dh:if ab!=bk{goto dj
}
dz=0
dk:ac=dz
goto X
dj:dz=ab
goto dk
di:ac=bk
goto X
da:dF=ad
goto db
dc:dH=dC
goto dd
cP:if dL!=91{goto cQ
}
*_i32(a,uint32(l0)+172)=3
goto c
cR:hO= *_i32(a,uint32(l0)+84)
if hO==0{goto dl
}
dm: *_i32(a,uint32(l0)+172)= -1
dP= *_i32(a,uint32(l0))
if dP==0{goto Y
}
dQ= *_i32(a,uint32(dP)+52)
if dQ==0{goto Y
}
hQ= *_i32(a,uint32(l0)+4)
m.T0[dQ].(func(*base.Module,int32))(m,hQ)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
Y:bl= *_i32(a,uint32(l0)+8)
if bl==0{goto c
}
bm= *_i32(a,uint32(bl)+56)
dR=8488042
if bm==dR{goto dn
}
if bm==0{goto do
}
bn=bm
bo=dR
dp:dS=int32(*_u8(a,uint32(bn)))
hS=int32(*_u8(a,uint32(bo)))
if dS!=hS{goto dq
}
dT=1
if dS!=0{bn=bn+dT
bo=bo+dT
goto dp
}
ae=1
A:if ae==0{goto c
}
Fn15366(m,bl)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto c
dl:Fn15278(m,l0,5,0)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
goto dm
dn:ae=1
goto A
do:ae=0
goto A
dq:ae=0
goto A
bs:bp=2147483647
goto bt
a2:d1=dZ
goto a3
a4:ah=dY
ai=C
bs=C
goto bb
h:s=q
t=r
n=d+1
goto j
Z:s=d7
t=br
n=br
goto j
aa:d6=0
*_i32(a,uint32(l0)+472)=d6
*_i32(a,uint32(l0)+204)=d6
goto K
ab:if g==62{goto aa
}
l=d
goto M
m:s=D
t=p
n=d+1
goto j
dr:if g==32{goto ds
}
if g==62{goto aa
}
d5=32
if uint32((g-9)&255)<2{D=d5
goto m
}
if g==13{D=d5
goto m
}
if g!=93{l=d
goto M
}
D=93
goto m
L:h3=base.B2i32(k==g)
if k==g{goto dt
}
d3=p
du:if k==g{goto dv
}
d4=k
dw:s=d4
t=d3
n=d+1
goto j
a8:if k==93{goto dr
}
goto L
a7:ag=45
if g!=ag{D=ag
goto m
}
h1=int32(*_u8(a,uint32(d)+1))
if h1!=45{D=ag
goto m
}
h2=int32(*_u8(a,uint32(d)+2))
if h2!=62{q=ag
r=p
goto h
}
d7=0
br=d+3
goto Z
a6:d2=g-9
if 23<uint32(d2){goto ab
}
if int32(1)<<(uint(d2)%32)&8388627==0{goto ab
}
q=32
r=p
goto h
dt:d3=d+1
goto du
dv:d4=0
goto dw
ds:s=g
t=p
n=d+1
goto j
ba:h4=int32(*_u8(a,uint32(d)+1))
if h4!=33{q=E
r=l
goto h
}
h5=int32(*_u8(a,uint32(d)+2))
if h5!=45{q=E
r=l
goto h
}
h6=int32(*_u8(a,uint32(d)+3))
if h6!=45{q=E
r=l
goto h
}
d7=45
br=d+4
goto Z
bc:d9=base.B2i32(ah!=45)
goto bd
be:ec=ai
goto bh
bf:eb=bs
goto bg
bi:ed=ah
goto bj
bk:ef=aj
goto bl
bm:el= -1
goto bn
aZ:if em!=45{goto d
}
if base.B2i32(l3==0)&base.B2i32(uint32(e)<4)!=0{goto b
}
ij=int32(*_u8(a,uint32(b)+3))
if ij!=45{goto d
}
if l3==0{goto dx
}
dy:Fn15220(m,l0)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
*_i32(a,uint32(l0)+172)=7
goto c
dx:en=3
eo= *_i32(a,uint32(l0)+36)
ep= *_i32(a,uint32(eo)+16)
eq= *_i32(a,uint32(l0)+204)
if eq!=0{goto dz
}
er=4
dA:bt=ep+er
es=Fn38006(m,bt,9357934)
a=m.M
if es==0{goto dB
}
*_i32(a,uint32(l0)+204)=0
bu=es
ac:if bu==0{goto b
}
goto dy
dz:er=eq
goto dA
dB:et= *_i32(a,uint32(eo)+20)
eu=et-en
if uint32(et-bt)<uint32(en){goto dC
}
ev=eu+1
dD:ew=ev-ep
if 0<=ew{goto dE
}
*_i32(a,uint32(l0)+204)=0
bu=eu
goto ac
dC:ev=bt
goto dD
dE: *_i32(a,uint32(l0)+204)=ew
bu=0
goto ac
a0:ex=3
ey= *_i32(a,uint32(l0)+36)
ez= *_i32(a,uint32(ey)+16)
eA= *_i32(a,uint32(l0)+204)
if eA!=0{goto dF
}
eB=9
dG:bv=ez+eB
eC=Fn38006(m,bv,9357596)
a=m.M
if eC==0{goto dH
}
*_i32(a,uint32(l0)+204)=0
bw=eC
ad:if bw==0{goto b
}
goto a1
dF:eB=eA
goto dG
dH:eD= *_i32(a,uint32(ey)+20)
eE=eD-ex
if uint32(eD-bv)<uint32(ex){goto dI
}
eF=eE+1
dJ:eG=eF-ez
if 0<=eG{goto dK
}
*_i32(a,uint32(l0)+204)=0
bw=eE
goto ad
dI:eF=bv
goto dJ
dK: *_i32(a,uint32(l0)+204)=eG
bw=0
goto ad
aK:it=Fn15244(m,l0,c+76,c+72,c+68)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
u=it
goto aL
aM:ak= *_i32(a,uint32(l0)+236)
if 0<ak{goto dL
}
dM: *_i32(a,uint32(l0)+172)= -1
eL= *_i32(a,uint32(l0))
if eL==0{goto ae
}
eM= *_i32(a,uint32(eL)+52)
if eM==0{goto ae
}
ix= *_i32(a,uint32(l0)+4)
m.T0[eM].(func(*base.Module,int32))(m,ix)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
ae:by= *_i32(a,uint32(l0)+8)
if by==0{goto b
}
bz= *_i32(a,uint32(by)+56)
eN=8488042
if bz==eN{goto dN
}
if bz==0{goto dO
}
bA=bz
bB=eN
dP:eO=int32(*_u8(a,uint32(bA)))
iz=int32(*_u8(a,uint32(bB)))
if eO!=iz{goto dQ
}
eP=1
if eO!=0{bA=bA+eP
bB=bB+eP
goto dP
}
al=1
B:if al!=0{fH=by
goto J
}
goto b
dL:eH=1
eI=ak-eH
*_i32(a,uint32(l0)+236)=eI
bx= *_i32(a,uint32(l0)+244)
eJ=2
*_i32(a,uint32(bx+eI<<(uint(eJ)%32)))= -1
if ak==eH{goto dR
}
eK=bx+ak<<(uint(eJ)%32)-8
dS: *_i32(a,uint32(l0)+232)=eK
goto dM
dR:eK=bx
goto dS
dN:al=1
goto B
dO:al=0
goto B
dQ:al=0
goto B
aO:Fn15283(m,l0)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
i8= *_i32(a,uint32(c)+76)
i9= *_i32(a,uint32(c)+72)
ja= *_i32(a,uint32(c)+68)
Fn15245(m,l0,u,i8,i9,gJ,ja)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
goto p
aN:iH=int32(*_u8(a,uint32(an)+1))
if iH!=62{goto aP
}
eR=2
*_i32(a,uint32(am)+16)=an+eR
iI= *_i32(a,uint32(am)+32)
*_i32(a,uint32(am)+32)=iI+eR
iJ=int32(*_u8(a,uint32(an)+2))
if iJ==0{goto dT
}
dU:ao= *_i32(a,uint32(l0))
iM= *_i32(a,uint32(l0)+324)
if iM!=0{goto dV
}
if ao==0{goto n
}
fb= *_i32(a,uint32(ao)+60)
if fb==0{goto n
}
iX= *_i32(a,uint32(l0)+212)
if iX!=0{goto n
}
iY= *_i32(a,uint32(l0)+4)
m.T0[fb].(func(*base.Module,int32,int32))(m,iY,u)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
n:av= *_i32(a,uint32(l0)+236)
if av<=0{goto p
}
fc=1
fd=av-fc
*_i32(a,uint32(l0)+236)=fd
bH= *_i32(a,uint32(l0)+244)
fe=2
*_i32(a,uint32(bH+fd<<(uint(fe)%32)))= -1
if av==fc{goto dW
}
ff=bH+av<<(uint(fe)%32)-8
dX: *_i32(a,uint32(l0)+232)=ff
goto p
dT:iK=Fn15280(m,l0)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
goto dU
dV:if ao==0{goto C
}
eS= *_i32(a,uint32(ao)+120)
if eS==0{goto C
}
iN= *_i32(a,uint32(l0)+212)
if iN!=0{goto C
}
iO= *_i32(a,uint32(l0)+4)
iP= *_i32(a,uint32(c)+76)
iQ= *_i32(a,uint32(c)+72)
m.T0[eS].(func(*base.Module,int32,int32,int32,int32))(m,iO,u,iP,iQ)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
C:bD= *_i32(a,uint32(c)+68)
if bD<=0{goto n
}
eT= *_i32(a,uint32(l0)+328)
eU=eT-bD
if 0<bD{goto dY
}
dZ: *_i32(a,uint32(l0)+328)=eU
goto n
dY:eV= *_i32(a,uint32(l0)+336)
ap= *_i32(a,uint32(l0)+484)
iS= *_i32(a,uint32(ap))
eW=eT
d0:aq=eW-1
bE=iS+aq*20
eX= *_i32(a,uint32(eV+aq<<3))
if eX==0{goto d1
}
eY= *_i32(a,uint32(ap)+12)
eZ= *_i32(a,uint32(bE)+4)
ar= *_i32(a,uint32(ap)+4)
e0=eZ&(ar-1)
bF=eY+e0<<3
e1= *_i32(a,uint32(bF))
if e1==0{goto d2
}
F=bF
G=0
e2=e0
e3=e1
d3:e4= *_i32(a,uint32(F)+4)
if e4==2147483647{goto d4
}
if e3!=eZ{as=G
goto af
}
iU= *_i32(a,uint32(eV+e4<<3))
if iU==eX{fa=F
goto d5
}
as=G
af:at=e2+1
iV=base.B2i32(at==ar)
if at==ar{goto d6
}
e6=at
d7:if at==ar{goto d8
}
au=F+8
d9:e7= *_i32(a,uint32(au))
if e7!=0{F=au
G=as
e2=e6
e3=e7
goto d3
}
e8=au
bG=as
ea:if bG!=0{goto eb
}
e9=e8
ec:fa=e9
d5:iW= *_i32(a,uint32(bE)+16)
*_i32(a,uint32(fa)+4)=iW
ed:if eU<aq{eW=aq
goto d0
}
goto dZ
d1:iT= *_i32(a,uint32(bE)+16)
*_i32(a,uint32(ap)+20)=iT
goto ed
d2:e8=bF
bG=0
goto ea
d4:if G!=0{goto ee
}
e5=F
ef:as=e5
goto af
ee:e5=G
goto ef
d6:e6=0
goto d7
d8:au=eY
goto d9
eb:e9=bG
goto ec
dW:ff=bH
goto dX
aQ:fg=1
fh=aw-fg
*_i32(a,uint32(l0)+56)=fh
fi= *_i32(a,uint32(l0)+64)
if aw!=fg{goto eg
}
fj=0
eh: *_i32(a,uint32(l0)+52)=fj
*_i32(a,uint32(fi+fh<<2))=0
goto aR
eg:i1= *_i32(a,uint32(fi+aw<<2-8))
fj=i1
goto eh
aS:fk=1
fl=ax-fk
*_i32(a,uint32(l0)+236)=fl
bJ= *_i32(a,uint32(l0)+244)
fm=2
*_i32(a,uint32(bJ+fl<<(uint(fm)%32)))= -1
if ax==fk{goto ei
}
fn=bJ+ax<<(uint(fm)%32)-8
ej: *_i32(a,uint32(l0)+232)=fn
goto aT
ei:fn=bJ
goto ej
aU:fq= *_i32(a,uint32(l0)+336)
ay= *_i32(a,uint32(l0)+484)
i2= *_i32(a,uint32(ay))
fr=fo
ek:az=fr-1
bL=i2+az*20
fs= *_i32(a,uint32(fq+az<<3))
if fs==0{goto el
}
ft= *_i32(a,uint32(ay)+12)
fu= *_i32(a,uint32(bL)+4)
aA= *_i32(a,uint32(ay)+4)
fv=fu&(aA-1)
bM=ft+fv<<3
fw= *_i32(a,uint32(bM))
if fw==0{goto em
}
H=bM
I=0
fx=fv
fy=fw
en:fz= *_i32(a,uint32(H)+4)
if fz==2147483647{goto eo
}
if fy!=fu{aB=I
goto ag
}
i4= *_i32(a,uint32(fq+fz<<3))
if i4==fs{fF=H
goto ep
}
aB=I
ag:aC=fx+1
i5=base.B2i32(aC==aA)
if aC==aA{goto eq
}
fB=aC
er:if aC==aA{goto es
}
aD=H+8
et:fC= *_i32(a,uint32(aD))
if fC!=0{H=aD
I=aB
fx=fB
fy=fC
goto en
}
fD=aD
bN=aB
eu:if bN!=0{goto ev
}
fE=fD
ew:fF=fE
ep:i6= *_i32(a,uint32(bL)+16)
*_i32(a,uint32(fF)+4)=i6
ex:if fp<az{fr=az
goto ek
}
goto aV
el:i3= *_i32(a,uint32(bL)+16)
*_i32(a,uint32(ay)+20)=i3
goto ex
em:fD=bM
bN=0
goto eu
eo:if I!=0{goto ey
}
fA=H
ez:aB=fA
goto ag
ey:fA=I
goto ez
eq:fB=0
goto er
es:aD=ft
goto et
ev:fE=bN
goto ew
aW:fG=7
goto aX
aI:je= *_i32(a,uint32(l0)+4)
m.T0[fI].(func(*base.Module,int32,int32))(m,je,24054072)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
fJ= *_i32(a,uint32(l0))
if fJ==0{goto o
}
fK=fJ
goto aJ
ay:fN=1000000000
goto az
aA:Fn15278(m,l0,114,9776947)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
goto aB
aC:jo= *_i32(a,uint32(l0)+212)
if jo!=0{o=fO
goto f
}
goto aD
G:if l3==0{goto r
}
fP= *_i32(a,uint32(l0)+172)
switch fP+1{case 0,15:goto eA
default:}
fQ= *_i32(a,uint32(l0)+188)
if 0<fQ{goto eB
}
if fP==0{goto eC
}
*_i32(a,uint32(c)+16)=9763187
aE=0
Fn15275(m,l0,1,4,3,aE,aE,aE,aE,8635152,c+16)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
D:jG= *_i32(a,uint32(l0)+172)
if jG== -1{goto r
}
*_i32(a,uint32(l0)+172)= -1
fV= *_i32(a,uint32(l0))
if fV==0{goto ah
}
fW= *_i32(a,uint32(fV)+52)
if fW==0{goto ah
}
jH= *_i32(a,uint32(l0)+4)
m.T0[fW].(func(*base.Module,int32))(m,jH)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
ah:bT= *_i32(a,uint32(l0)+8)
if bT==0{goto r
}
bU= *_i32(a,uint32(bT)+56)
fX=8488042
if bU==fX{goto eD
}
if bU==0{goto eE
}
bV=bU
bW=fX
eF:fY=int32(*_u8(a,uint32(bV)))
jJ=int32(*_u8(a,uint32(bW)))
if fY!=jJ{goto eG
}
fZ=1
if fY!=0{bV=bV+fZ
bW=bW+fZ
goto eF
}
aF=1
E:if aF==0{goto r
}
Fn15366(m,bT)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
r:jL= *_i32(a,uint32(l0)+12)
if jL!=0{o=0
goto f
}
goto s
eA:Fn15281(m,l0,5)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
goto D
eB:jA= *_i32(a,uint32(l0)+196)
fR=1
fS=fQ-fR
fT= *_i32(a,uint32(jA+fS<<2))
jB= *_i32(a,uint32(l0)+344)
fU= *_i32(a,uint32(jB+fS<<4)+8)
bS=0
*_i32(a,uint32(c)+8)=bS
*_i32(a,uint32(c)+4)=fU
*_i32(a,uint32(c))=fT
Fn15275(m,l0,fR,77,3,fT,bS,bS,fU,9771718,c)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
goto D
eC:Fn15278(m,l0,4,0)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
goto D
eD:aF=1
goto E
eE:aF=0
goto E
eG:aF=0
goto E
}
func Fn16073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var g,a1,cz,cA,hz,hA,a2,cB,a3,cC,cD,hB,ab,cE,a4,cF int32
var cG,hC,hD,a5,cH,a6,cI,cJ,hE,ac,cK,a7,cL,hF,hG,z int32
var hH,hI,ad,cM,ae,K,a8,cN,a9,cO,cP,cQ,cR,hJ,ba,hK int32
var cS,cT,bb,u,hL,hM,hN,cU,cV,hO,e,hP,cW,cX,cY,bc int32
var j,cZ,c0,hQ,bd,hR,hS,hT,hU,c1,c2,hV,af,c3,hW,hX int32
var hY,hZ,c4,c5,h0,c6,h,h1,h2,ag,c7,ah,c8,be,k,c9 int32
var da,h3,bf,h4,h5,h6,h7,db,dc,h8,ai,dd,h9,ia,ib,ic int32
var de,df,id,dg,dh,di,dj,dk,ie,dl,dm,dn,do,dp,dq,ig int32
var A,ih,aj,dr,ds,bg,l,dt,du,ii,bh,ij,ik,il,im,dv int32
var dw,in,ak,dx,io,ip,iq,ir,dy,dz,is,dA,dB,dC,dD,dE int32
var it,dF,dG,dH,dI,dJ,dK,iu,dL,dM,dN,dO,iv,iw,ix,f int32
var iy,dP,dQ,dR,bi,n,dS,dT,iz,bj,iA,iB,iC,iD,dU,dV int32
var iE,al,dW,iF,iG,iH,iI,dX,dY,iJ,dZ,i,iK,am,d0,an int32
var d1,bk,o,d2,d3,iL,bl,iM,iN,iO,iP,d4,d5,iQ,ao,d6 int32
var iR,iS,iT,iU,d7,d8,iV,d9,ea,eb,ec,iW,ed,ee,ef,eg int32
var eh,ei,ej,iX,B,iY,ap,ek,el,bm,p,em,en,iZ,bn,i0 int32
var i1,i2,i3,eo,ep,i4,aq,eq,i5,i6,i7,i8,er,es,i9,et int32
var eu,ev,ew,ja,ex,ey,ez,eA,eB,eC,eD,jb,eE,eF,eG,eH int32
var jc,jd,je,eI,eJ,jf,jg,eK,eL,s,jh,eM,eN,eO,bo,q int32
var eP,eQ,ji,bp,jj,jk,jl,jm,eR,eS,jn,ar,eT,jo,jp,jq int32
var jr,eU,eV,js,eW,C,jt,ju,eX,eY,as,eZ,bq,r,e0,e1 int32
var jv,br,jw,jx,jy,jz,e2,e3,jA,at,e4,jB,jC,jD,jE,e5 int32
var e6,jF,e7,e8,e9,fa,fb,jG,fc,fd,fe,ff,fg,fh,fi,jH int32
var fj,au,jI,jJ,fk,fl,jK,av,fm,jL,aw,bs,ax,fn,fo,ay int32
var jM,fp,fq,jN,fr,jO,fs,ft,fu,jP,fv,bt,fw,fx,fy,fz int32
var fA,fB,fC,fD,fE,fF,jQ,c,jR,d,bu,bv,fG,jS,fH,L int32
var fI,fJ,bw,bx,N,by,fK,fL,fM,fN,jT,v,O,bz,fO,fP int32
var fQ,bA,bB,az,aA,fR,aB,jU,fS,fT,P,fU,fV,fW,bC,bD int32
var bE,fX,jV,bF,D,fY,bG,bH,Q,bI,fZ,f0,f1,f2,jW,w int32
var f3,bJ,E,bK,bL,aC,f4,f5,f6,f7,f8,f9,ga,gb,gc,jX int32
var gd,bM,aD,R,bN,ge,gf,gg,bO,bP,aE,bQ,bR,gh,gi,aF int32
var jY,gj,bS,gk,S,gl,gm,gn,bT,bU,bV,gp,jZ,aG,x,T int32
var bW,gq,gr,gs,bX,bY,aH,aI,gt,aJ,j0,gu,gv,U,gw,gx int32
var gy,bZ,b0,b1,gz,j1,b2,F,V,b3,gA,gB,gC,b4,b5,aK int32
var b6,b7,gD,gE,aL,j2,gF,b8,gG,W,gH,gI,gJ,b9,ca,cb int32
var gK,j3,aM,y,X,aN,gL,G,aO,gM,aP,H,aQ,cc,gN,gO int32
var gP,gQ,aR,aS,gR,gS,j4,gT,aT,gU,gV,j5,gW,gX,j6,Y int32
var aU,I,gY,gZ,g0,g1,g2,cd,j7,ce,j8,cf,g3,cg,g4,ch int32
var j9,ci,aV,cj,ck,cl,cm,g5,ka,g6,Z,cn,co,cp,cq,g7 int32
var kb,g8,aa,kc,kd,g9,ha,hb,ke,hc,hd,he,cr,cs,ct,cu int32
var kf,hf,hg,hh,hi,aW,hj,hk,cv,cw,cx,cy,kg,hl,hm,hn int32
var ho,aX,hp,hq,b,hr,hs,kh,ht,ki,aY,aZ,kj,kk int32
var kl,km,hu,hv,a0,kn,ko,kp,kq,kr,ks,kt,ku,kv,kw,hw float64
var hx,hy,kx,J,ky,t float64
var kz,kA float32
g= -2
switch l0-1{case 0,1,15,16,17,19,21,22,23,25,28,45:goto ag
case 2,29,30,31,32,33,34,35,36,37,38,39,40,41:goto ah
case 3,4,5,6,7,8,9,10:goto ai
case 11:goto aj
case 12,13:goto ak
case 14:goto al
default:b=g
case 20,27:goto am
case 42:goto an
case 43:goto ao
}
a:return b
k:Fn16058(m,aY)
a=m.M
kj=m.ExcPending
if kj!=0{goto b
}
Fn16058(m,aZ)
a=m.M
kk=m.ExcPending
if kk!=0{goto b
}
return-1
y:Fn16058(m,ht)
a=m.M
ki=m.ExcPending
if ki!=0{goto b
}
return-2
z:Fn16058(m,hr)
a=m.M
kh=m.ExcPending
if kh!=0{goto b
}
ht=hs
goto y
ao:if l4!=44{goto ap
}
if l1==0{goto aq
}
if l5==0{b=g
goto a
}
hj= *_i32(a,uint32(l1)+12)
hk= *_i32(a,uint32(l5)+12)
if hj==hk{goto ar
}
if uint32(hk)<uint32(hj){goto as
}
hq= -1
at:b=hq
goto a
an:if l4!=43{goto au
}
if l1==0{goto av
}
if l5==0{b=g
goto a
}
hd= *_i32(a,uint32(l1)+12)
he= *_i32(a,uint32(l5)+12)
if hd==he{goto aw
}
if uint32(hd)<=uint32(he){goto A
}
return 1
al:if l4!=15{goto ax
}
if l1==0{goto ay
}
if l5==0{b=g
goto a
}
hb= *_i32(a,uint32(l1)+8)
ke= *_i32(a,uint32(l5)+8)
if hb==ke{goto az
}
if hb!=0{goto aA
}
hc= -1
aB:return hc
ak:if 1<uint32(l4-13){goto aC
}
if l1==0{goto aD
}
if l5==0{goto aE
}
kc= *_i32(a,uint32(l1))
switch kc-13{case 0:goto aF
case 1:goto aG
default:b=g
goto a
}
am:if l1==0{goto aH
}
if l5==0{goto aI
}
switch l4-21{case 0,7:goto aJ
default:b=g
goto a
}
ag:if l1!=0{goto aK
}
c=l2
aL:if l5!=0{goto aM
}
d=l6
aN:switch l4-1{case 0,1,15,16,17,19,21,22,23,25,28,45:goto aO
default:b=g
goto a
}
ai:if 7<uint32(l4-4){goto aP
}
if l1==0{goto aQ
}
if l5==0{goto aR
}
hL= *_i32(a,uint32(l1)+8)
if uint32(hL-5867442)<4283232413{goto aS
}
hM= *_i32(a,uint32(l5)+8)
if uint32(hM-5867442)<4283232413{goto aT
}
hN=int32(*_u16(a,uint32(l5)+24))
cU=1
cV=hN&cU
hO=int32(*_u8(a,uint32(l1)+24))
if hO&cU!=0{goto aU
}
if cV==0{goto h
}
f=Fn16074(m,l5,float64(0))
a=m.M
iy=m.ExcPending
if iy!=0{goto b
}
if f==0{goto aV
}
dP=1
dQ= *_i32(a,uint32(f)+12)
dR=dQ&15
if uint32(dR)<=uint32(dP){goto aW
}
bi=dR
aX:n= *_i32(a,uint32(f)+8)
if n<=0{goto aY
}
al=n-1
dW=100
iF=base.I32_div_u_s(al,dW)
iG=base.I32_div_u_s(al,int32(400))
iH=base.I32_rem_u_s(n,dW)
if n&3==0{goto aZ
}
a0:iI=base.I32_rem_u_s(n,int32(400))
if iI!=0{goto a1
}
dX=24107104
a2:dY=dX
a3:iJ= *_i32(a,uint32(dY+bi<<2-4))
dZ=int32(uint32(al)>>2)-iF+iG+al*365+iJ
a4:i=Fn16074(m,l1,float64(-50400))
a=m.M
iK=m.ExcPending
if iK!=0{goto b
}
if i==0{ht=f
goto y
}
am=dZ+int32(uint32(dQ)>>4)&31
d0=1
an= *_i32(a,uint32(i)+12)
d1=an&15
if uint32(d1)<=uint32(d0){goto a5
}
bk=d1
a6:o= *_i32(a,uint32(i)+8)
if o<=0{goto a7
}
ao=o-1
d6=100
iR=base.I32_div_u_s(ao,d6)
iS=base.I32_div_u_s(ao,int32(400))
iT=base.I32_rem_u_s(o,d6)
if o&3==0{goto a8
}
a9:iU=base.I32_rem_u_s(o,int32(400))
if iU!=0{goto ba
}
d7=24107104
bb:d8=d7
bc:iV= *_i32(a,uint32(d8+bk<<2-4))
d9=int32(uint32(ao)>>2)-iR+iS+ao*365+iV
bd:ea=d9+int32(uint32(an)>>4)&31
if ea<am{aY=i
aZ=f
goto k
}
if am!=ea{eI=i
eJ=f
goto B
}
kr= *_f64(a,uint32(i)+16)
eb=14
ec=63
iW=int32(*_u16(a,uint32(i)+24))
ed=3
ee=4
ef=60
eg=9
eh=31
ei=3600
ks= *_f64(a,uint32(f)+16)
ej= *_i32(a,uint32(f)+12)
iX=int32(*_u16(a,uint32(f)+24))
if base.F64_lt(base.F64_add(kr,base.F64_convert_i32_s((int32(uint32(an)>>(uint(eb)%32))&ec+base.I32_extend16_s(iW<<(uint(ed)%32))>>(uint(ee)%32))*ef+int32(uint32(an)>>(uint(eg)%32))&eh*ei)),base.F64_add(ks,base.F64_convert_i32_s((int32(uint32(ej)>>(uint(eb)%32))&ec+base.I32_extend16_s(iX<<(uint(ed)%32))>>(uint(ee)%32))*ef+int32(uint32(ej)>>(uint(eg)%32))&eh*ei)))!=0{aY=i
aZ=f
goto k
}
B=Fn16074(m,l1,float64(50400))
a=m.M
iY=m.ExcPending
if iY!=0{goto b
}
if B==0{hr=i
hs=f
goto z
}
ap= *_i32(a,uint32(B)+12)
ek=1
el=ap&15
if uint32(el)<=uint32(ek){goto be
}
bm=el
bf:p= *_i32(a,uint32(B)+8)
if p<=0{goto bg
}
aq=p-1
eq=100
i5=base.I32_div_u_s(aq,eq)
i6=base.I32_div_u_s(aq,int32(400))
i7=base.I32_rem_u_s(p,eq)
if p&3==0{goto bh
}
bi:i8=base.I32_rem_u_s(p,int32(400))
if i8!=0{goto bj
}
er=24107104
bk:es=er
bl:i9= *_i32(a,uint32(es+bm<<2-4))
et=int32(uint32(aq)>>2)-i5+i6+aq*365+i9
bm:eu=int32(uint32(ap)>>4)&31+et
if am<eu{goto bn
}
if eu!=am{goto bo
}
kt= *_f64(a,uint32(B)+16)
ev=14
ew=63
ja=int32(*_u16(a,uint32(B)+24))
ex=3
ey=4
ez=60
eA=9
eB=31
eC=3600
ku= *_f64(a,uint32(f)+16)
eD= *_i32(a,uint32(f)+12)
jb=int32(*_u16(a,uint32(f)+24))
if base.F64_gt(base.F64_add(kt,base.F64_convert_i32_s((int32(uint32(ap)>>(uint(ev)%32))&ew+base.I32_extend16_s(ja<<(uint(ex)%32))>>(uint(ey)%32))*ez+int32(uint32(ap)>>(uint(eA)%32))&eB*eC)),base.F64_add(ku,base.F64_convert_i32_s((int32(uint32(eD)>>(uint(ev)%32))&ew+base.I32_extend16_s(jb<<(uint(ex)%32))>>(uint(ey)%32))*ez+int32(uint32(eD)>>(uint(eA)%32))&eB*eC)))!=0{goto bp
}
eE=2
bq:eF=eE
br:eG=eF
eH=0
bs:Fn16058(m,i)
a=m.M
jc=m.ExcPending
if jc!=0{goto b
}
Fn16058(m,f)
a=m.M
jd=m.ExcPending
if jd!=0{goto b
}
Fn16058(m,B)
a=m.M
je=m.ExcPending
if je!=0{goto b
}
if eH!=0{goto h
}
b=eG
goto a
aj:if l4!=12{goto bt
}
if l1==0{goto bu
}
if l5==0{b=g
goto a
}
a7=0
kl= *_f64(a,uint32(l1)+16)
km= *_f64(a,uint32(l5)+16)
hu=base.F64_sub(kl,km)
hv=float64(86400)
cL=base.I32_trunc_sat_f64_s(base.F64_div(hu,hv))
hF= *_i32(a,uint32(l1)+12)
hG= *_i32(a,uint32(l5)+12)
z=cL+(hF-hG)
a0=base.F64_sub(hu,base.F64_mul(base.F64_convert_i32_s(cL),hv))
hH= *_i32(a,uint32(l1)+8)
hI= *_i32(a,uint32(l5)+8)
ad=hH-hI
if ad==a7{goto bv
}
if 0<ad{goto bw
}
if 0<z{goto C
}
if base.F64_le(a0,float64(0))==0{goto C
}
u= -1
c:return u
ah:if l1==0{goto bx
}
if l5==0{goto by
}
if l0==l4{goto bz
}
if base.B2i32(l4!=3)&base.B2i32(13<=uint32(l4-30))!=0{b=g
goto a
}
a4= *_i32(a,uint32(l5)+8)
cF= *_i32(a,uint32(l1)+8)
cG=cF+1
hC=Fn37990(m,cG,9433450)
a=m.M
if hC!=0{goto D
}
hD=Fn37990(m,a4+1,9433450)
a=m.M
if hD!=0{goto D
}
return 0
bx:return-2
by:return-2
bz:a1= *_i32(a,uint32(l5)+8)
cz= *_i32(a,uint32(l1)+8)
cA=cz+1
hz=Fn37990(m,cA,9433450)
a=m.M
if hz!=0{goto bA
}
hA=Fn37990(m,a1+1,9433450)
a=m.M
if hA==0{return 0
}
bA:a2=int32(*_u8(a,uint32(cz)))
cB=int32(*_u8(a,uint32(a1)))
if a2!=cB{goto bB
}
if a2==45{goto bC
}
a3=1
bD:cC= *_i32(a,uint32(l1)+12)
cD= *_i32(a,uint32(l5)+12)
if cC!=cD{goto bE
}
hB=Fn37990(m,cA,a1+1)
a=m.M
ab=hB*a3
E:cE=0
return base.B2i32(cE<ab)-base.B2i32(ab<cE)
bB:ab=cB-a2
goto E
bC:a3= -1
goto bD
bE:ab=(cC-cD)*a3
goto E
D:a5=int32(*_u8(a,uint32(cF)))
cH=int32(*_u8(a,uint32(a4)))
if a5!=cH{goto bF
}
if a5==45{goto bG
}
a6=1
bH:cI= *_i32(a,uint32(l1)+12)
cJ= *_i32(a,uint32(l5)+12)
if cI!=cJ{goto bI
}
hE=Fn37990(m,cG,a4+1)
a=m.M
ac=hE*a6
F:cK=0
return base.B2i32(cK<ac)-base.B2i32(ac<cK)
bF:ac=cH-a5
goto F
bG:a6= -1
goto bH
bI:ac=(cI-cJ)*a6
goto F
bt:return-2
bu:return-2
bv:if z!=0{u=z>>31|1
goto c
}
if base.F64_eq(a0,float64(0))!=0{u=0
goto c
}
if base.F64_lt(a0,float64(0))!=0{goto bJ
}
cM=1
bK:u=cM
goto c
bJ:cM= -1
goto bK
p:u=bb
goto c
G:cN=12
a9=base.I32_div_u_s(K,cN)
if uint32(cN)<=uint32(K){goto bL
}
cP=a7
cQ=a7
bM:cR=(K-a9*12)<<2
hJ= *_i32(a,uint32(cR)+uint32(_consts[24]))
ba=hJ+cQ
hK= *_i32(a,uint32(cR)+uint32(_consts[25]))
cS=hK+cP
if base.B2i32(ba==cS)&base.B2i32(ae==ba)!=0{bb=0
goto p
}
if ba<ae{u=0-a8
goto c
}
if cS<=ae{goto bN
}
cT=a8
bO:bb=cT
goto p
bw:if base.B2i32(0<=z)&base.F64_ge(a0,float64(0))!=0{bb=1
goto p
}
ae=0-z
K=ad
a8=1
goto G
C:ae=z
K=0-ad
a8= -1
goto G
bL:if 70409303<uint32(K){u= -2
goto c
}
cO=a9*365+int32(uint32(a9+3)>>2)
cP=cO-1
cQ=cO
goto bM
bN:cT=2
goto bO
aP:return-2
aQ:return-2
aR:return-2
aS:return-2
aT:return-2
h:eK= *_i32(a,uint32(l1))
eL= *_i32(a,uint32(l5))
if eK==eL{goto bP
}
fk=0
fl=eK-4
if uint32(fl)<=7{goto bQ
}
av=fk
bR:fm=eL-4
if uint32(fm)<=7{goto bS
}
aw=fk
bT:bs=aw^av
if bs&1!=0{goto bU
}
ax=aw&av
if ax&1==0{goto H
}
fn= *_i32(a,uint32(l1)+8)
fo= *_i32(a,uint32(l5)+8)
if fn<fo{goto bV
}
if fn<=fo{goto H
}
return 1
B:Fn16058(m,eI)
a=m.M
jf=m.ExcPending
if jf!=0{goto b
}
Fn16058(m,eJ)
a=m.M
jg=m.ExcPending
if jg!=0{goto b
}
goto h
aU:if cV!=0{goto h
}
e=Fn16074(m,l1,float64(0))
a=m.M
hP=m.ExcPending
if hP!=0{goto b
}
if e==0{goto bW
}
cW=1
cX= *_i32(a,uint32(e)+12)
cY=cX&15
if uint32(cY)<=uint32(cW){goto bX
}
bc=cY
bY:j= *_i32(a,uint32(e)+8)
if j<=0{goto bZ
}
af=j-1
c3=100
hW=base.I32_div_u_s(af,c3)
hX=base.I32_div_u_s(af,int32(400))
hY=base.I32_rem_u_s(j,c3)
if j&3==0{goto b0
}
b1:hZ=base.I32_rem_u_s(j,int32(400))
if hZ!=0{goto b2
}
c4=24107104
b3:c5=c4
b4:h0= *_i32(a,uint32(c5+bc<<2-4))
c6=int32(uint32(af)>>2)-hW+hX+af*365+h0
b5:h=Fn16074(m,l5,float64(50400))
a=m.M
h1=m.ExcPending
if h1!=0{goto b
}
if h==0{goto b6
}
ag=c6+int32(uint32(cX)>>4)&31
c7=1
ah= *_i32(a,uint32(h)+12)
c8=ah&15
if uint32(c8)<=uint32(c7){goto b7
}
be=c8
b8:k= *_i32(a,uint32(h)+8)
if k<=0{goto b9
}
ai=k-1
dd=100
h9=base.I32_div_u_s(ai,dd)
ia=base.I32_div_u_s(ai,int32(400))
ib=base.I32_rem_u_s(k,dd)
if k&3==0{goto ca
}
cb:ic=base.I32_rem_u_s(k,int32(400))
if ic!=0{goto cc
}
de=24107104
cd:df=de
ce:id= *_i32(a,uint32(df+be<<2-4))
dg=int32(uint32(ai)>>2)-h9+ia+ai*365+id
cf:dh=dg+int32(uint32(ah)>>4)&31
if ag<dh{aY=e
aZ=h
goto k
}
if ag!=dh{eI=e
eJ=h
goto B
}
kn= *_f64(a,uint32(e)+16)
di= *_i32(a,uint32(e)+12)
dj=14
dk=63
ie=int32(*_u16(a,uint32(e)+24))
dl=3
dm=4
dn=60
do=9
dp=31
dq=3600
ko= *_f64(a,uint32(h)+16)
ig=int32(*_u16(a,uint32(h)+24))
if base.F64_lt(base.F64_add(kn,base.F64_convert_i32_s((int32(uint32(di)>>(uint(dj)%32))&dk+base.I32_extend16_s(ie<<(uint(dl)%32))>>(uint(dm)%32))*dn+int32(uint32(di)>>(uint(do)%32))&dp*dq)),base.F64_add(ko,base.F64_convert_i32_s((int32(uint32(ah)>>(uint(dj)%32))&dk+base.I32_extend16_s(ig<<(uint(dl)%32))>>(uint(dm)%32))*dn+int32(uint32(ah)>>(uint(do)%32))&dp*dq)))!=0{aY=e
aZ=h
goto k
}
A=Fn16074(m,l5,float64(-50400))
a=m.M
ih=m.ExcPending
if ih!=0{goto b
}
if A==0{hr=e
hs=h
goto z
}
aj= *_i32(a,uint32(A)+12)
dr=1
ds=aj&15
if uint32(ds)<=uint32(dr){goto cg
}
bg=ds
ch:l= *_i32(a,uint32(A)+8)
if l<=0{goto ci
}
ak=l-1
dx=100
io=base.I32_div_u_s(ak,dx)
ip=base.I32_div_u_s(ak,int32(400))
iq=base.I32_rem_u_s(l,dx)
if l&3==0{goto cj
}
ck:ir=base.I32_rem_u_s(l,int32(400))
if ir!=0{goto cl
}
dy=24107104
cm:dz=dy
cn:is= *_i32(a,uint32(dz+bg<<2-4))
dA=int32(uint32(ak)>>2)-io+ip+ak*365+is
co:dB=int32(uint32(aj)>>4)&31+dA
if dB<ag{goto cp
}
if dB!=ag{goto cq
}
kp= *_f64(a,uint32(e)+16)
dC= *_i32(a,uint32(e)+12)
dD=14
dE=63
it=int32(*_u16(a,uint32(e)+24))
dF=3
dG=4
dH=60
dI=9
dJ=31
dK=3600
kq= *_f64(a,uint32(A)+16)
iu=int32(*_u16(a,uint32(A)+24))
if base.F64_gt(base.F64_add(kp,base.F64_convert_i32_s((int32(uint32(dC)>>(uint(dD)%32))&dE+base.I32_extend16_s(it<<(uint(dF)%32))>>(uint(dG)%32))*dH+int32(uint32(dC)>>(uint(dI)%32))&dJ*dK)),base.F64_add(kq,base.F64_convert_i32_s((int32(uint32(aj)>>(uint(dD)%32))&dE+base.I32_extend16_s(iu<<(uint(dF)%32))>>(uint(dG)%32))*dH+int32(uint32(aj)>>(uint(dI)%32))&dJ*dK)))!=0{goto cr
}
dL=2
cs:dM=dL
ct:dN=dM
dO=0
cu:Fn16058(m,e)
a=m.M
iv=m.ExcPending
if iv!=0{goto b
}
Fn16058(m,h)
a=m.M
iw=m.ExcPending
if iw!=0{goto b
}
Fn16058(m,A)
a=m.M
ix=m.ExcPending
if ix!=0{goto b
}
if dO!=0{goto h
}
b=dN
goto a
b:return 0
bW:return-2
bX:bc=cW
goto bY
bZ:cZ=0
c0=cZ-j
hQ=base.I32_rem_u_s(c0,int32(100))
bd=j+1
hR=base.I32_div_s(bd,int32(400))
hS=base.I32_div_s(bd,int32(-100))
hT=base.I32_div_s(bd,int32(4))
if j&3==cZ{goto cv
}
cw:hU=base.I32_rem_u_s(c0,int32(400))
if hU!=0{goto cx
}
c1=24107104
cy:c2=c1
cz:hV= *_i32(a,uint32(c2+bc<<2-4))
c6=hV+(j*365+hT+hS+hR)
goto b5
cv:if hQ!=0{c2=24107104
goto cz
}
goto cw
cx:c1=24107152
goto cy
b0:if hY!=0{c5=24107104
goto b4
}
goto b1
b2:c4=24107152
goto b3
b6:Fn16058(m,e)
a=m.M
h2=m.ExcPending
if h2!=0{goto b
}
return-2
b7:be=c7
goto b8
b9:c9=0
da=c9-k
h3=base.I32_rem_u_s(da,int32(100))
bf=k+1
h4=base.I32_div_s(bf,int32(400))
h5=base.I32_div_s(bf,int32(-100))
h6=base.I32_div_s(bf,int32(4))
if k&3==c9{goto cA
}
cB:h7=base.I32_rem_u_s(da,int32(400))
if h7!=0{goto cC
}
db=24107104
cD:dc=db
cE:h8= *_i32(a,uint32(dc+be<<2-4))
dg=h8+(h6+k*365+h5+h4)
goto cf
cA:if h3!=0{dc=24107104
goto cE
}
goto cB
cC:db=24107152
goto cD
ca:if ib!=0{df=24107104
goto ce
}
goto cb
cc:de=24107152
goto cd
cg:bg=dr
goto ch
ci:dt=0
du=dt-l
ii=base.I32_rem_u_s(du,int32(100))
bh=l+1
ij=base.I32_div_s(bh,int32(400))
ik=base.I32_div_s(bh,int32(-100))
il=base.I32_div_s(bh,int32(4))
if l&3==dt{goto cF
}
cG:im=base.I32_rem_u_s(du,int32(400))
if im!=0{goto cH
}
dv=24107104
cI:dw=dv
cJ:in= *_i32(a,uint32(dw+bg<<2-4))
dA=in+(il+l*365+ik+ij)
goto co
cF:if ii!=0{dw=24107104
goto cJ
}
goto cG
cH:dv=24107152
goto cI
cj:if iq!=0{dz=24107104
goto cn
}
goto ck
cl:dy=24107152
goto cm
cp:dM=1
goto ct
cq:dN=0
dO=1
goto cu
cr:dL=1
goto cs
aV:return-2
aW:bi=dP
goto aX
aY:dS=0
dT=dS-n
iz=base.I32_rem_u_s(dT,int32(100))
bj=n+1
iA=base.I32_div_s(bj,int32(400))
iB=base.I32_div_s(bj,int32(-100))
iC=base.I32_div_s(bj,int32(4))
if n&3==dS{goto cK
}
cL:iD=base.I32_rem_u_s(dT,int32(400))
if iD!=0{goto cM
}
dU=24107104
cN:dV=dU
cO:iE= *_i32(a,uint32(dV+bi<<2-4))
dZ=iE+(n*365+iC+iB+iA)
goto a4
cK:if iz!=0{dV=24107104
goto cO
}
goto cL
cM:dU=24107152
goto cN
aZ:if iH!=0{dY=24107104
goto a3
}
goto a0
a1:dX=24107152
goto a2
a5:bk=d0
goto a6
a7:d2=0
d3=d2-o
iL=base.I32_rem_u_s(d3,int32(100))
bl=o+1
iM=base.I32_div_s(bl,int32(400))
iN=base.I32_div_s(bl,int32(-100))
iO=base.I32_div_s(bl,int32(4))
if o&3==d2{goto cP
}
cQ:iP=base.I32_rem_u_s(d3,int32(400))
if iP!=0{goto cR
}
d4=24107104
cS:d5=d4
cT:iQ= *_i32(a,uint32(d5+bk<<2-4))
d9=iQ+(iO+o*365+iN+iM)
goto bd
cP:if iL!=0{d5=24107104
goto cT
}
goto cQ
cR:d4=24107152
goto cS
a8:if iT!=0{d8=24107104
goto bc
}
goto a9
ba:d7=24107152
goto bb
be:bm=ek
goto bf
bg:em=0
en=em-p
iZ=base.I32_rem_u_s(en,int32(100))
bn=p+1
i0=base.I32_div_s(bn,int32(400))
i1=base.I32_div_s(bn,int32(-100))
i2=base.I32_div_s(bn,int32(4))
if p&3==em{goto cU
}
cV:i3=base.I32_rem_u_s(en,int32(400))
if i3!=0{goto cW
}
eo=24107104
cX:ep=eo
cY:i4= *_i32(a,uint32(ep+bm<<2-4))
et=i4+(i2+p*365+i1+i0)
goto bm
cU:if iZ!=0{ep=24107104
goto cY
}
goto cV
cW:eo=24107152
goto cX
bh:if i7!=0{es=24107104
goto bl
}
goto bi
bj:er=24107152
goto bk
bn:eF=1
goto br
bo:eG=0
eH=1
goto bs
bp:eE=1
goto bq
bP:s=Fn16074(m,l5,float64(0))
a=m.M
jh=m.ExcPending
if jh!=0{goto b
}
if s==0{goto cZ
}
eM=1
eN= *_i32(a,uint32(s)+12)
eO=eN&15
if uint32(eO)<=uint32(eM){goto c0
}
bo=eO
c1:q= *_i32(a,uint32(s)+8)
if q<=0{goto c2
}
ar=q-1
eT=100
jo=base.I32_div_u_s(ar,eT)
jp=base.I32_div_u_s(ar,int32(400))
jq=base.I32_rem_u_s(q,eT)
if q&3==0{goto c3
}
c4:jr=base.I32_rem_u_s(q,int32(400))
if jr!=0{goto c5
}
eU=24107104
c6:eV=eU
c7:js= *_i32(a,uint32(eV+bo<<2-4))
eW=int32(uint32(ar)>>2)-jo+jp+ar*365+js
c8:C=Fn16074(m,l1,float64(0))
a=m.M
jt=m.ExcPending
if jt!=0{goto b
}
if C==0{goto c9
}
eX=eW+int32(uint32(eN)>>4)&31
eY=1
as= *_i32(a,uint32(C)+12)
eZ=as&15
if uint32(eZ)<=uint32(eY){goto da
}
bq=eZ
db:r= *_i32(a,uint32(C)+8)
if r<=0{goto dc
}
at=r-1
e4=100
jB=base.I32_div_u_s(at,e4)
jC=base.I32_div_u_s(at,int32(400))
jD=base.I32_rem_u_s(r,e4)
if r&3==0{goto dd
}
de:jE=base.I32_rem_u_s(r,int32(400))
if jE!=0{goto df
}
e5=24107104
dg:e6=e5
dh:jF= *_i32(a,uint32(e6+bq<<2-4))
e7=int32(uint32(at)>>2)-jB+jC+at*365+jF
di:e8= -1
e9=e7+int32(uint32(as)>>4)&31
if e9<eX{au=e8
goto q
}
if e9<=eX{goto dj
}
dk:au=1
q:Fn16058(m,C)
a=m.M
jI=m.ExcPending
if jI!=0{goto b
}
Fn16058(m,s)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto b
}
return au
cZ:return-2
c0:bo=eM
goto c1
c2:eP=0
eQ=eP-q
ji=base.I32_rem_u_s(eQ,int32(100))
bp=q+1
jj=base.I32_div_s(bp,int32(400))
jk=base.I32_div_s(bp,int32(-100))
jl=base.I32_div_s(bp,int32(4))
if q&3==eP{goto dl
}
dm:jm=base.I32_rem_u_s(eQ,int32(400))
if jm!=0{goto dn
}
eR=24107104
do:eS=eR
dp:jn= *_i32(a,uint32(eS+bo<<2-4))
eW=jn+(q*365+jl+jk+jj)
goto c8
dl:if ji!=0{eS=24107104
goto dp
}
goto dm
dn:eR=24107152
goto do
c3:if jq!=0{eV=24107104
goto c7
}
goto c4
c5:eU=24107152
goto c6
c9:Fn16058(m,s)
a=m.M
ju=m.ExcPending
if ju!=0{goto b
}
return-2
da:bq=eY
goto db
dc:e0=0
e1=e0-r
jv=base.I32_rem_u_s(e1,int32(100))
br=r+1
jw=base.I32_div_s(br,int32(400))
jx=base.I32_div_s(br,int32(-100))
jy=base.I32_div_s(br,int32(4))
if r&3==e0{goto dq
}
dr:jz=base.I32_rem_u_s(e1,int32(400))
if jz!=0{goto ds
}
e2=24107104
dt:e3=e2
du:jA= *_i32(a,uint32(e3+bq<<2-4))
e7=jA+(r*365+jy+jx+jw)
goto di
dq:if jv!=0{e3=24107104
goto du
}
goto dr
ds:e2=24107152
goto dt
dd:if jD!=0{e6=24107104
goto dh
}
goto de
df:e5=24107152
goto dg
dj:kv= *_f64(a,uint32(C)+16)
fa=14
fb=63
jG=int32(*_u16(a,uint32(C)+24))
fc=3
fd=4
fe=60
ff=9
fg=31
fh=3600
kw= *_f64(a,uint32(s)+16)
fi= *_i32(a,uint32(s)+12)
jH=int32(*_u16(a,uint32(s)+24))
hw=base.F64_sub(base.F64_add(kv,base.F64_convert_i32_s((int32(uint32(as)>>(uint(fa)%32))&fb+base.I32_extend16_s(jG<<(uint(fc)%32))>>(uint(fd)%32))*fe+int32(uint32(as)>>(uint(ff)%32))&fg*fh)),base.F64_add(kw,base.F64_convert_i32_s((int32(uint32(fi)>>(uint(fa)%32))&fb+base.I32_extend16_s(jH<<(uint(fc)%32))>>(uint(fd)%32))*fe+int32(uint32(fi)>>(uint(ff)%32))&fg*fh)))
if base.F64_lt(hw,float64(0))!=0{au=e8
goto q
}
fj=0
if base.F64_gt(hw,float64(0))==fj{au=fj
goto q
}
goto dk
bQ:jK=int32(*_u8(a,uint32(fl)+uint32(_consts[26])))
av=jK
goto bR
bS:jL=int32(*_u8(a,uint32(fm)+uint32(_consts[26])))
aw=jL
goto bT
bU:return 2
H:ay=2
if bs&ay!=0{b=ay
goto a
}
if ax&2==0{goto I
}
jM= *_i32(a,uint32(l1)+12)
fp=15
fq=jM&fp
jN= *_i32(a,uint32(l5)+12)
fr=jN&fp
if uint32(fq)<uint32(fr){goto dv
}
if uint32(fq)<=uint32(fr){goto I
}
return 1
bV:return-1
I:if bs&4!=0{b=ay
goto a
}
if ax&4==0{goto J
}
jO= *_i32(a,uint32(l1)+12)
fs=4
ft=31
fu=int32(uint32(jO)>>(uint(fs)%32))&ft
jP= *_i32(a,uint32(l5)+12)
fv=int32(uint32(jP)>>(uint(fs)%32))&ft
if uint32(fu)<uint32(fv){goto dw
}
if uint32(fu)<=uint32(fv){goto J
}
return 1
dv:return-1
J:if aw!=av{b=ay
goto a
}
if 8<=uint32(ax){goto dx
}
dy:return 0
dw:return-1
dx:bt= -1
fw= *_i32(a,uint32(l1)+12)
fx=9
fy=31
fz=int32(uint32(fw)>>(uint(fx)%32))&fy
fA= *_i32(a,uint32(l5)+12)
fB=int32(uint32(fA)>>(uint(fx)%32))&fy
if uint32(fz)<uint32(fB){b=bt
goto a
}
if uint32(fB)<uint32(fz){goto dz
}
fC=14
fD=63
fE=int32(uint32(fw)>>(uint(fC)%32))&fD
fF=int32(uint32(fA)>>(uint(fC)%32))&fD
if uint32(fE)<uint32(fF){b=bt
goto a
}
if uint32(fF)<uint32(fE){goto dA
}
hx= *_f64(a,uint32(l1)+16)
hy= *_f64(a,uint32(l5)+16)
if base.F64_lt(hx,hy)!=0{b=bt
goto a
}
if base.F64_gt(hx,hy)!=0{b=1
goto a
}
goto dy
dz:return 1
dA:return 1
aK:jQ= *_i32(a,uint32(l1)+8)
c=jQ
goto aL
aM:jR= *_i32(a,uint32(l5)+8)
d=jR
goto aN
aO:switch l3-1{case 0:goto dB
case 1:goto dC
case 2:default:b=g
goto a
}
switch l7-1{case 0:goto dD
case 1:goto dE
case 2:goto dF
default:b=g
goto a
}
dC:switch l7-1{case 0:goto dG
case 1:goto dH
case 2:goto dI
default:b=g
goto a
}
dB:switch l7-1{case 0:goto dJ
case 1:goto dK
case 2:default:b=g
goto a
}
O=d
dL:bz=int32(*_u8(a,uint32(O)))
fO=bz-9
if int32(1)<<(uint(fO)%32)&8388627!=0{goto dM
}
fP=0
dN:if fP!=0{goto dO
}
fQ=int32(*_u8(a,uint32(c)))
if fQ!=0{goto dP
}
fW=O
bC=bz
dQ:bD=0
if bC==bD{bF=bD
goto K
}
bE=fW+1
fX=bC
dR:switch fX{case 0:bF=bD
goto K
default:case 9,10,13,32:goto dS
}
bF= -1
K:D=bF
i:return D
dK:fJ=int32(*_u8(a,uint32(c)))
if fJ!=0{goto dT
}
fN=d
dU:jT=int32(*_u8(a,uint32(fN)))
if jT==0{goto dV
}
v= -1
d:return v
dJ:if c==d{goto dW
}
if c==0{goto dX
}
if d==0{goto dY
}
bu=c
bv=d
dZ:fG=int32(*_u8(a,uint32(bu)))
jS=int32(*_u8(a,uint32(bv)))
if fG!=jS{goto d0
}
fH=1
if fG!=0{bu=bu+fH
bv=bv+fH
goto dZ
}
L=1
l:if L!=0{goto d1
}
fI=2
d2:return fI
dW:L=1
goto l
dX:L=0
goto l
dY:L=0
goto l
d0:L=0
goto l
d1:fI=0
goto d2
dT:bw=c+1
bx=d
N=fJ
d3:by=int32(*_u8(a,uint32(bx)))
switch by{case 0:goto d4
default:case 9,10,13:goto d5
}
if uint32(N)<uint32(by){goto d6
}
if N==by{goto L
}
v=1
goto d
d7:fN=fL
goto dU
L:fK=1
fL=bx+fK
fM=int32(*_u8(a,uint32(bw)))
if fM!=0{bw=bw+fK
bx=fL
N=fM
goto d3
}
goto d7
d4:v=1
goto d
d5:if N==32{goto L
}
if!(uint32(N)<=31){v=1
goto d
}
v= -1
goto d
d6:v= -1
goto d
dV:v=0
goto d
d8:D=1
goto i
d9:D=1
goto i
dM:fP=base.B2i32(uint32(fO)<=23)
goto dN
dO:O=O+1
goto dL
dP:bA=c
bB=O
az=fQ
aA=bz
ea:switch aA{case 0:goto d9
default:case 9,10,13,32:goto eb
}
fT=az&255
if uint32(fT)<uint32(aA){goto ec
}
if fT!=aA{goto d8
}
P=bB+1
M:fU=int32(*_u8(a,uint32(P)))
fV=int32(*_u8(a,uint32(bA)+1))
if fV!=0{bA=bA+1
bB=P
az=fV
aA=fU
goto ea
}
fW=P
bC=fU
goto dQ
eb:if az&255==32{goto ed
}
if uint32(az&255)<=31{goto ee
}
D=1
goto i
ed:fR=bB
ef:aB=fR+1
jU=int32(*_u8(a,uint32(aB)))
fS=jU-9
if 23<uint32(fS){P=aB
goto M
}
if int32(1)<<(uint(fS)%32)&8388627!=0{fR=aB
goto ef
}
P=aB
goto M
ee:D= -1
goto i
ec:D= -1
goto i
dS:jV=int32(*_u8(a,uint32(bE)))
bE=bE+1
fX=jV
goto dR
dI:R=d
eg:bN=int32(*_u8(a,uint32(R)))
ge=bN-9
if int32(1)<<(uint(ge)%32)&8388627!=0{goto eh
}
gf=0
ei:if gf!=0{goto ej
}
gg=int32(*_u8(a,uint32(c)))
if gg!=0{goto ek
}
gn=R
bT=bN
el:bU=0
if bT&255==bU{aG=bU
goto r
}
bV=gn+1
gp=bT
em:switch gp&255{case 0:aG=bU
goto r
default:case 9,10,13,32:goto en
}
aG= -1
r:x=aG
e:return x
dH:f3=int32(*_u8(a,uint32(c)))
if f3!=0{goto eo
}
gc=d
ep:jX=int32(*_u8(a,uint32(gc)))
if jX!=0{goto eq
}
gd=0
er:bM=gd
N:aD=bM
s:return aD
dG:fY=int32(*_u8(a,uint32(d)))
if fY!=0{goto es
}
f2=c
et:jW=int32(*_u8(a,uint32(f2)))
if jW==0{goto eu
}
w=1
f:return w
es:bG=d+1
bH=c
Q=fY
ev:bI=int32(*_u8(a,uint32(bH)))
switch bI{case 0:goto ew
default:case 9,10,13:goto ex
}
if uint32(Q)<uint32(bI){goto ey
}
if Q==bI{goto O
}
w= -1
goto f
ez:f2=f0
goto et
O:fZ=1
f0=bH+fZ
f1=int32(*_u8(a,uint32(bG)))
if f1!=0{bG=bG+fZ
bH=f0
Q=f1
goto ev
}
goto ez
ew:w= -1
goto f
ex:if Q==32{goto O
}
if!(uint32(Q)<=31){w= -1
goto f
}
w=1
goto f
ey:w=1
goto f
eu:w=0
goto f
eo:bJ=1
E=f3
bK=c+bJ
bL=d
eA:aC=int32(*_u8(a,uint32(bL)))
switch aC{case 0:bM=bJ
goto N
default:case 9,10,13,32:goto eB
}
f7=E-9
if 23<uint32(f7){goto P
}
if int32(1)<<(uint(f7)%32)&8388627==0{goto P
}
if 32<uint32(aC){goto eC
}
f8=1
eD:aD=f8
goto s
eE:gc=ga
goto ep
Q:f9=1
ga=bL+f9
gb=int32(*_u8(a,uint32(bK)))
if gb!=0{E=gb
bK=bK+f9
bL=ga
goto eA
}
goto eE
eB:f4=E-9
if int32(1)<<(uint(f4)%32)&8388627!=0{goto eF
}
f5=0
eG:if f5!=0{goto Q
}
if uint32(E)<32{goto eH
}
f6=1
eI:aD=f6
goto s
eF:f5=base.B2i32(uint32(f4)<=23)
goto eG
eH:f6= -1
goto eI
P:if uint32(E)<uint32(aC){aD= -1
goto s
}
if E!=aC{bM=bJ
goto N
}
goto Q
eC:f8= -1
goto eD
eq:gd= -1
goto er
eJ:x=1
goto e
eh:gf=base.B2i32(uint32(ge)<=23)
goto ei
ej:R=R+1
goto eg
ek:bO=c
bP=R
aE=gg
bQ=bN
eK:bR=bQ&255
switch bR{case 0:goto eJ
default:case 9,10,13,32:goto eL
}
bS=aE&255
gk=bS-9
if 23<uint32(gk){goto R
}
if int32(1)<<(uint(gk)%32)&8388627==0{goto R
}
if 33<=uint32(bQ&255){goto eM
}
x=1
goto e
eN:gn=S
bT=gl
goto el
t:gl=int32(*_u8(a,uint32(S)))
gm=int32(*_u8(a,uint32(bO)+1))
if gm!=0{bO=bO+1
bP=S
aE=gm
bQ=gl
goto eK
}
goto eN
eL:gh=aE&255-9
if 23<uint32(gh){goto S
}
if int32(1)<<(uint(gh)%32)&8388627==0{goto S
}
gi=bP
eO:aF=gi+1
jY=int32(*_u8(a,uint32(aF)))
gj=jY-9
if 23<uint32(gj){S=aF
goto t
}
if int32(1)<<(uint(gj)%32)&8388627!=0{gi=aF
goto eO
}
S=aF
goto t
S:if!(uint32(aE&255)<=31){x=1
goto e
}
x= -1
goto e
R:if uint32(bS)<uint32(bR){goto eP
}
if bS!=bR{aG=1
goto r
}
S=bP+1
goto t
eM:x= -1
goto e
eP:x= -1
goto e
en:jZ=int32(*_u8(a,uint32(bV)))
bV=bV+1
gp=jZ
goto em
dF:X=c
eQ:aN=int32(*_u8(a,uint32(X)))
gL=aN-9
if 23<uint32(gL){goto T
}
if int32(1)<<(uint(gL)%32)&8388627==0{goto T
}
X=X+1
goto eQ
dE:V=c
eR:b3=int32(*_u8(a,uint32(V)))
gA=b3-9
if int32(1)<<(uint(gA)%32)&8388627!=0{goto eS
}
gB=0
eT:if gB!=0{goto eU
}
gC=int32(*_u8(a,uint32(d)))
if gC!=0{goto eV
}
gJ=V
b9=b3
eW:ca=0
if b9&255==ca{aM=ca
goto u
}
cb=gJ+1
gK=b9
eX:switch gK&255{case 0:aM=ca
goto u
default:case 9,10,13,32:goto eY
}
aM=1
u:y=aM
g:return y
dD:T=c
eZ:bW=int32(*_u8(a,uint32(T)))
gq=bW-9
if int32(1)<<(uint(gq)%32)&8388627!=0{goto e0
}
gr=0
e1:if gr!=0{goto e2
}
gs=int32(*_u8(a,uint32(d)))
if gs!=0{goto e3
}
gy=T
bZ=bW
e4:b0=0
if bZ==b0{b2=b0
goto U
}
b1=gy+1
gz=bZ
e5:switch gz{case 0:b2=b0
goto U
default:case 9,10,13,32:goto e6
}
b2=1
U:F=b2
j:return F
e7:F= -1
goto j
e8:F= -1
goto j
e0:gr=base.B2i32(uint32(gq)<=23)
goto e1
e2:T=T+1
goto eZ
e3:bX=d
bY=T
aH=gs
aI=bW
e9:switch aI{case 0:goto e8
default:case 9,10,13,32:goto fa
}
gv=aH&255
if uint32(gv)<uint32(aI){goto fb
}
if gv!=aI{goto e7
}
U=bY+1
V:gw=int32(*_u8(a,uint32(U)))
gx=int32(*_u8(a,uint32(bX)+1))
if gx!=0{bX=bX+1
bY=U
aH=gx
aI=gw
goto e9
}
gy=U
bZ=gw
goto e4
fa:if aH&255==32{goto fc
}
if uint32(aH&255)<=31{goto fd
}
F= -1
goto j
fc:gt=bY
fe:aJ=gt+1
j0=int32(*_u8(a,uint32(aJ)))
gu=j0-9
if 23<uint32(gu){U=aJ
goto V
}
if int32(1)<<(uint(gu)%32)&8388627!=0{gt=aJ
goto fe
}
U=aJ
goto V
fd:F=1
goto j
fb:F=1
goto j
e6:j1=int32(*_u8(a,uint32(b1)))
b1=b1+1
gz=j1
goto e5
ff:y= -1
goto g
eS:gB=base.B2i32(uint32(gA)<=23)
goto eT
eU:V=V+1
goto eR
eV:b4=d
b5=V
aK=gC
b6=b3
fg:b7=b6&255
switch b7{case 0:goto ff
default:case 9,10,13,32:goto fh
}
b8=aK&255
gG=b8-9
if 23<uint32(gG){goto W
}
if int32(1)<<(uint(gG)%32)&8388627==0{goto W
}
if 33<=uint32(b6&255){goto fi
}
y= -1
goto g
fj:gJ=W
b9=gH
goto eW
v:gH=int32(*_u8(a,uint32(W)))
gI=int32(*_u8(a,uint32(b4)+1))
if gI!=0{b4=b4+1
b5=W
aK=gI
b6=gH
goto fg
}
goto fj
fh:gD=aK&255-9
if 23<uint32(gD){goto X
}
if int32(1)<<(uint(gD)%32)&8388627==0{goto X
}
gE=b5
fk:aL=gE+1
j2=int32(*_u8(a,uint32(aL)))
gF=j2-9
if 23<uint32(gF){W=aL
goto v
}
if int32(1)<<(uint(gF)%32)&8388627!=0{gE=aL
goto fk
}
W=aL
goto v
X:if!(uint32(aK&255)<=31){y= -1
goto g
}
y=1
goto g
W:if uint32(b8)<uint32(b7){goto fl
}
if b8!=b7{aM=1
goto u
}
W=b5+1
goto v
fi:y=1
goto g
fl:y= -1
goto g
eY:j3=int32(*_u8(a,uint32(cb)))
cb=cb+1
gK=j3
goto eX
m:return aV
fm:G=d
fn:aO=int32(*_u8(a,uint32(G)))
gM=aO-9
if 23<uint32(gM){goto Y
}
if int32(1)<<(uint(gM)%32)&8388627==0{goto Y
}
G=G+1
goto fn
T:goto fm
fo:if aN!=0{goto fp
}
cf=aO
g3=G
fq:cg=0
if cf&255==cg{ci=cg
goto w
}
g4=cf
ch=g3+1
fr:switch g4&255{case 0:ci=cg
goto w
default:case 9,10,13,32:goto fs
}
aV= -1
goto m
Y:goto fo
w:aV=ci
goto m
fp:if aO!=0{goto ft
}
gZ=aN
g0=X
g1=G
fu:g2=gZ
cd=g0+1
fv:switch g2{case 0:ce=g1
goto Z
default:case 9,10,13,32:goto fw
}
fx:ci=1
goto w
Z:j8=int32(*_u8(a,uint32(ce)))
cf=j8
g3=ce
goto fq
ft:aP=aO
H=aN
aQ=X
cc=G
fy:gN=H-9
if 23<uint32(gN){goto aa
}
if int32(1)<<(uint(gN)%32)&8388627==0{goto aa
}
gO=aP&255
gP=gO-9
if int32(1)<<(uint(gP)%32)&8388627!=0{goto fz
}
gQ=0
fA:if gQ==0{aV=H-gO
goto m
}
aR=H
aS=aQ
fB:gR=aR-9
if 23<uint32(gR){goto ab
}
if int32(1)<<(uint(gR)%32)&8388627==0{goto ab
}
gS=aS+1
j4=int32(*_u8(a,uint32(gS)))
aR=j4
aS=gS
goto fB
fC:gZ=Y
g0=aU
g1=I
goto fu
x:if Y==0{ce=I
goto Z
}
gY=int32(*_u8(a,uint32(I)))
if gY!=0{aP=gY
H=Y
aQ=aU
cc=I
goto fy
}
goto fC
aa:gW=aP&255
if uint32(H)<uint32(gW){aV= -1
goto m
}
if gW!=H{goto fx
}
gX=1
j6=int32(*_u8(a,uint32(aQ)+1))
Y=j6
aU=aQ+gX
I=cc+gX
goto x
fz:gQ=base.B2i32(uint32(gP)<=23)
goto fA
fD:gT=aP
aT=cc
fE:gU=gT&255-9
if 23<uint32(gU){Y=aR
aU=aS
I=aT
goto x
}
if int32(1)<<(uint(gU)%32)&8388627==0{Y=aR
aU=aS
I=aT
goto x
}
gV=aT+1
j5=int32(*_u8(a,uint32(gV)))
gT=j5
aT=gV
goto fE
ab:goto fD
fw:j7=int32(*_u8(a,uint32(cd)))
g2=j7
cd=cd+1
goto fv
fs:j9=int32(*_u8(a,uint32(ch)))
g4=j9
ch=ch+1
goto fr
aH:return-2
aI:return-2
aJ:cj= *_i32(a,uint32(l1)+8)
ck= *_i32(a,uint32(l5)+8)
if cj==ck{goto fF
}
if cj==0{goto fG
}
if ck==0{goto fH
}
cl=cj
cm=ck
fI:g5=int32(*_u8(a,uint32(cl)))
ka=int32(*_u8(a,uint32(cm)))
if g5!=ka{goto fJ
}
g6=1
if g5!=0{cl=cl+g6
cm=cm+g6
goto fI
}
Z=1
n:if Z==0{goto fK
}
cn= *_i32(a,uint32(l1)+12)
co= *_i32(a,uint32(l5)+12)
if cn==co{goto fL
}
if cn==0{goto fM
}
if co==0{goto fN
}
cp=cn
cq=co
fO:g7=int32(*_u8(a,uint32(cp)))
kb=int32(*_u8(a,uint32(cq)))
if g7!=kb{goto fP
}
g8=1
if g7!=0{cp=cp+g8
cq=cq+g8
goto fO
}
aa=1
o:if aa!=0{return 0
}
fK:return 2
fF:Z=1
goto n
fG:Z=0
goto n
fH:Z=0
goto n
fJ:Z=0
goto n
fL:aa=1
goto o
fM:aa=0
goto o
fN:aa=0
goto o
fP:aa=0
goto o
aC:return-2
aD:return-2
aE:return-2
ac:kd= *_i32(a,uint32(l5))
switch kd-13{case 0:goto fQ
case 1:goto fR
default:b=g
goto a
}
aF:kz= *_f32(a,uint32(l1)+8)
J=base.F64_promote_f32(kz)
goto ac
aG:kx= *_f64(a,uint32(l1)+8)
J=kx
goto ac
ad:if base.F64_ne(J,J)!=0{goto fS
}
g9= -1
if base.F64_ne(t,t)!=0{b=g9
goto a
}
if base.F64_lt(J,t)!=0{b=g9
goto a
}
if base.F64_gt(J,t)!=0{goto fT
}
if base.F64_ne(J,t)!=0{goto fU
}
ha=0
fV:return ha
fQ:kA= *_f32(a,uint32(l5)+8)
t=base.F64_promote_f32(kA)
goto ad
fR:ky= *_f64(a,uint32(l5)+8)
t=ky
goto ad
fS:return base.F64_eq(t,t)
fT:return 1
fU:ha=2
goto fV
ax:return-2
ay:return-2
az:return 0
aA:hc=1
goto aB
au:return-2
av:return-2
A:return-1
aw:cr= *_i32(a,uint32(l1)+8)
cs= *_i32(a,uint32(l5)+8)
if cr!=cs{goto fW
}
fX:hi=0
fY:aW=hi
ae:if aW<0{goto A
}
return base.B2i32(aW!=0)
fW:if cr==0{goto fZ
}
if cs==0{goto f0
}
ct=cr
cu=cs
f1:kf=int32(*_u8(a,uint32(ct)))
hf=int32(*_u8(a,uint32(cu)))
hg=kf-hf
if hg!=0{hi=hg
goto fY
}
hh=1
if hf!=0{ct=ct+hh
cu=cu+hh
goto f1
}
goto fX
fZ:aW= -1
goto ae
f0:aW=1
goto ae
ap:return-2
aq:return-2
ar:cv= *_i32(a,uint32(l1)+8)
cw= *_i32(a,uint32(l5)+8)
if cv!=cw{goto f2
}
f3:ho=0
f4:aX=ho
af:hp=0
return base.B2i32(hp<aX)-base.B2i32(aX<hp)
f2:if cv==0{goto f5
}
if cw==0{goto f6
}
cx=cv
cy=cw
f7:kg=int32(*_u8(a,uint32(cx)))
hl=int32(*_u8(a,uint32(cy)))
hm=kg-hl
if hm!=0{ho=hm
goto f4
}
hn=1
if hl!=0{cx=cx+hn
cy=cy+hn
goto f7
}
goto f3
f5:aX= -1
goto af
f6:aX=1
goto af
as:hq=1
goto at
}
func Fn22365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var hn,aF,cd,ho,hp,ce,hq,cf,hr,hs,cg,ht,bQ,cH,hu,hv int32
var hw,cI,hx,hy,hz,hA,hB,cJ,hC,cK,hD,hE,ch,hF,hG,hH int32
var ci,hI,bR,bS,bu,cj,o,ck,cl,cL,hJ,hK,hL,i,cm,aD int32
var bv,hM,y,hN,cM,cN,hO,hP,hQ,hR,hS,hT,hU,hV,hW,hX int32
var hY,hZ,h0,h1,h2,h3,h4,h5,h6,h7,h8,h9,ia,ib,ic,c int32
var cO,cn,ay,id,cP,az,cQ,co,cR,cS,cT,cU,cV,cW,ie,ig int32
var cX,aA,cp,cY,ih,ii,ij,ik,il,im,in,io,ip,iq,ir,is int32
var it,d,cZ,cq,aB,iu,c0,aC,c1,cr,c2,c3,c4,c5,c6,c7 int32
var j,v,w,iv,cs,c8,V,c9,aG,W,iw,da,db,ct,dc,dd int32
var de,cu,df,x,dg,dh,di,ix,dj,dk,r,iy,iz,iA,iB,iC int32
var iD,dl,iE,aE int32
var iF,iG,iH,iI,aH,z,iJ,iK,T,cv,dm,l,dn,e,aI,iL int64
var aJ,p,aK,A,iM,av,iN,aL,aM,B,iO,iP,aN,C,iQ,bT int64
var aO,D,iR,iS,bw,aP,E,do,dp,s,iT,iU,dq,dr,ds,dt int64
var du,dv,iV,iW,bx,dw,dx,dy,dz,aQ,iX,iY,dA,dB,dC,dD int64
var aR,dE,dF,dG,dH,iZ,i0,dI,dJ,dK,dL,aS,aT,dM,dN,dO int64
var dP,i1,i2,i3,dQ,dR,aU,dS,dT,dU,dV,dW,dX,aV,i4,i5 int64
var i6,dY,dZ,d0,d1,i7,i8,d2,d3,d4,d5,d6,d7,d8,d9,ea int64
var eb,ec,ed,ee,ef,eg,cw,aW,bU,i9,by,eh,ja,jb,ei,cx int64
var jc,bV,jd,ej,ek,je,bz,el,jf,jg,em,en,jh,bA,ji,eo int64
var jj,ep,jk,bW,jl,jm,bB,jn,jo,jp,bX,jq,jr,bY,js,jt int64
var bC,ju,jv,jw,bZ,jx,jy,eq,cy,jz,jA,jB,jC,aX,F,jD int64
var jE,U,cz,er,n,es,f,aY,jF,aZ,q,a0,G,jG,aw,jH int64
var a1,a2,H,jI,jJ,a3,I,jK,b0,a4,J,jL,jM,bD,a5,K int64
var et,eu,t,jN,jO,ev,ew,ex,ey,ez,eA,jP,jQ,bE,eB,eC int64
var eD,eE,a6,jR,jS,eF,eG,eH,eI,a7,eJ,eK,eL,eM,jT,jU int64
var eN,eO,eP,eQ,a8,a9,eR,eS,eT,eU,jV,jW,jX,eV,eW,ba int64
var eX,eY,eZ,e0,e1,e2,bb,jY,jZ,j0,e3,e4,e5,e6,j1,j2 int64
var e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,cA int64
var bc,b1,j3,bF,fm,j4,j5,fn,cB,j6,b2,j7,fo,fp,j8,bG int64
var fq,j9,ka,fr,fs,kb,bH,kc,ft,kd,fu,ke,b3,kf,kg,bI int64
var kh,ki,kj,b4,kk,kl,b5,km,kn,bJ,ko,kp,kq,b6,kr,ks int64
var fv,cC,kt,ku,kv,kw,kx,ky,u,bd,X,Y,kz,L,kA,ax int64
var k,Z,aa,kB,kC,ab,ac,kD,kE,ad,ae,kF,kG,be,af,kH int64
var kI,ag,fw,g,fx,b,fy,fz,fA,fB,fC,bf,N,fD,fE,bg int64
var O,h,bh,P,ah,ai,kJ,kK,bK,aj,kL,kM,ak,fF,fG,fH int64
var fI,bi,Q,kN,kO,al,am,kP,bj,an,ao,kQ,kR,ap,kS,aq int64
var ar,kT,kU,as,kV,kW,at,au,kX,kY,fJ,fK,fL,fM,kZ,k0 int64
var fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,bk,R,fX,fY,fZ,f0 int64
var f1,f2,bl,k1,k2,f3,bm,S,f4,f5,f6,f7,f8,f9,ga,gb int64
var gc,gd,ge,gf,bn,bo,k3,k4,gg,gh,gi,gj,gk,gl,gm,gn int64
var gp,gq,gr,gs,gt,gu,gv,gw,gx,gy,gz,bp,bq,gA,gB,gC int64
var gD,gE,gF,br,k5,k6,k7,gG,gH,gI,gJ,gK,gL,gM,gN,gO int64
var gP,bs,k8,k9,gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1 int64
var g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,cD,bt,b7,la,bL int64
var hd,lb,lc,he,cE,ld,b8,cF,le,hf,hg,lf,bM,hh,lg,lh int64
var hi,hj,li,bN,lj,hk,lk,hl,ll,b9,lm,ln,bO,lo,lp,lq int64
var ca,lr,ls,cb,lt,lu,bP,lv,lw,lx,cc,ly,lz,hm,cG,lA int64
var lB,lC,lD int64
hn=m.G0
aF=hn-80
m.G0=aF
cd= *_i32(a,uint32(l0)+4)
if l1==0{goto g
}
if uint32(l3)<=63{goto h
}
cf= *_i32(a,uint32(cd)+68)
if cf==0{goto i
}
bQ=int32(*_u8(a,uint32(l0)+272))
cH=bQ&2
if bQ&8!=0{goto j
}
if cH==0{bR=l4
bS=l5
bu=bQ
cj=cf
goto d
}
Fn17928(m)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
Fn17929(m,9129973,479,8750589)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
ci=0
Fn17930(m,57,243,ci,ci)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
aE=ci
c:m.G0=aF+80
return aE
e:aE=1
goto c
g: *_i32(a,uint32(l2))=64
goto e
h:Fn17928(m)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
Fn17929(m,9129973,434,8750589)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
ce=0
Fn17930(m,57,106,ce,ce)
a=m.M
hq=m.ExcPending
if hq==0{aE=ce
goto c
}
a:return 0
i:Fn17928(m)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
Fn17929(m,9129973,438,8750589)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
cg=0
Fn17930(m,57,221,cg,cg)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
aE=cg
goto c
d:o=0
ck=1
cl=int32(uint32(bu)>>2)&ck
cL=int32(uint32(bu)>>3)&ck
hJ= *_i32(a,uint32(l0)+528)
hK= *_i32(a,uint32(l0))
hL=m.G0
i=hL-368
m.G0=i
cm=l0+273
if cm!=0{goto k
}
aD=o
l:bv=Fn18003(m,hK,9409721,0)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
y=Fn17984(m)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
if aD!=0{goto m
}
cM=int32(uint32(bu)>>4)&ck
n:if cM!=0{r=o
goto b
}
if aD!=0{goto o
}
cN=1
p:if cN==0{r=o
goto b
}
if bv==0{r=o
goto b
}
if y==0{r=o
goto b
}
hO=Fn17991(m,y,bv)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
if hO==0{r=o
goto b
}
hQ=Fn17992(m,y,cj,32)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
if hQ==0{r=o
goto b
}
hS=Fn17994(m,y,i+304,i+12)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
if hS==0{r=o
goto b
}
hU=int32(*_u8(a,uint32(i)+304))
hV=hU&248
*_u8(a,uint32(i)+304)=uint8(hV)
hW=int32(*_u8(a,uint32(i)+335))
hX=hW&63|64
*_u8(a,uint32(i)+335)=uint8(hX)
hY=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
*_u8(a,uint32(i)+112)=uint8(hY)
iF= *(*int64)(unsafe.Add(a,_consts[28]))
*_i64(a,uint32(i)+104)=iF
iG= *(*int64)(unsafe.Add(a,_consts[29]))
*_i64(a,uint32(i)+96)=iG
iH= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(i)+88)=iH
iI= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(i)+80)=iI
hZ=Fn17991(m,y,bv)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
if hZ==0{r=o
goto b
}
if cl==0{goto f
}
if 255<uint32(aD){r=o
goto b
}
*_u8(a,uint32(i)+241)=uint8(aD)
*_u8(a,uint32(i)+240)=uint8(cL)
h1=Fn17992(m,y,i+80,32)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
if h1==0{r=o
goto b
}
h3=Fn17992(m,y,i+240,2)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if h3==0{r=o
goto b
}
h5=Fn17992(m,y,cm,aD)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
if h5!=0{goto f
}
r=o
b:Fn18832(m,i+240,64)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
Fn18832(m,i+304,64)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
Fn17981(m,bv)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
Fn17985(m,y)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
m.G0=i+368
if r==0{goto q
}
*_i32(a,uint32(l2))=64
goto e
j:if cH==0{goto r
}
cK=64
if l5==cK{bR=l4
bS=cK
bu=bQ
cj=cf
goto d
}
Fn17928(m)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
Fn17929(m,9129973,473,8750589)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
ch=0
Fn17930(m,57,166,ch,ch)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
aE=ch
goto c
r:hu= *_i32(a,uint32(l0))
hv=Fn18002(m,hu,l4,l5,aF+16,aF+12)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
if hv==0{goto s
}
cI=64
hx= *_i32(a,uint32(aF)+12)
if hx==cI{hy=int32(*_u8(a,uint32(l0)+272))
hz= *_i32(a,uint32(cd)+68)
bR=aF+16
bS=cI
bu=hy
cj=hz
goto d
}
s:Fn17928(m)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
Fn17929(m,9129973,467,8750589)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
cJ=0
Fn17930(m,57,241,cJ,cJ)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
aE=0
goto c
k:aD=hJ
goto l
m:cM=0
goto n
o:cN=cl
goto p
f:h7=Fn17992(m,y,i+336,32)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
if h7==0{r=o
goto b
}
h9=Fn17992(m,y,bR,bS)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if h9==0{r=o
goto b
}
ib=Fn17994(m,y,i+240,i+12)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
if ib==0{r=o
goto b
}
c=i+240
cO= *_i32(a,uint32(c)+44)
cn=5
ay=2097151
id= *_i32(a,uint32(c)+60)
aH=base.I64_extend_i32_u(int32(uint32(id)>>3))
z= -683901
iJ=int64(*_u16(a,uint32(c)+42))
iK=int64(*_u8(a,uint32(c)+44))
T=16
cv=2031616
dm=aH*z+(iJ|iK<<(uint(T)%64)&cv)
l= -1048576
dn=dm-l
e=21
aI=base.I64_extend_i32_u(int32(uint32(cO)>>(uint(cn)%32))&ay)+dn>>(uint(e)%64)
iL=int64(*_u32(a,uint32(c)+49))
aJ=7
p=2097151
aK=int64(uint64(iL)>>(uint(aJ)%64))&p
A= -997805
cP= *_i32(a,uint32(c)+23)
az=24
iM=int64(*_u8(a,uint32(c)+27))
av=8
iN=int64(*_u8(a,uint32(c)+28))
aL=2
cQ= *_i32(a,uint32(c)+52)
co=4
aM=base.I64_extend_i32_u(int32(uint32(cQ)>>(uint(co)%32))&ay)
B=654183
iO=int64(*_u8(a,uint32(c)+48))
iP=int64(*_u8(a,uint32(c)+49))
aN=int64(uint64(base.I64_extend_i32_u(int32(uint32(cO)>>(uint(az)%32)))|iO<<(uint(av)%64)|iP<<(uint(T)%64))>>(uint(aL)%64))&p
C=136657
iQ=int64(*_u32(a,uint32(c)+57))
bT=6
aO=int64(uint64(iQ)>>(uint(bT)%64))&p
D=666643
iR=int64(*_u8(a,uint32(c)+56))
iS=int64(*_u8(a,uint32(c)+57))
bw=1
aP=int64(uint64(base.I64_extend_i32_u(int32(uint32(cQ)>>(uint(az)%32)))|iR<<(uint(av)%64)|iS<<(uint(T)%64))>>(uint(bw)%64))&p
E=470296
do=aK*A+int64(uint64(base.I64_extend_i32_u(int32(uint32(cP)>>(uint(az)%32)))|iM<<(uint(av)%64)|iN<<(uint(T)%64))>>(uint(aL)%64))&p+aM*B+aN*C+aO*D+aP*E
dp=do-l
s= -2097152
iT=int64(*_u16(a,uint32(c)+21))
iU=int64(*_u8(a,uint32(c)+23))
dq=aK*E+(iT|iU<<(uint(T)%64)&cv)+aM*D+aN*B
dr=dq-l
ds=base.I64_extend_i32_u(int32(uint32(cP)>>(uint(cn)%32))&ay)+aK*B+aM*E+aN*A+aP*D+int64(uint64(dr)>>(uint(e)%64))
dt=ds-l
du=aI*z+do-dp&s+dt>>(uint(e)%64)
dv=du-l
cR= *_i32(a,uint32(c)+36)
iV=int64(*_u8(a,uint32(c)+40))
iW=int64(*_u8(a,uint32(c)+41))
bx=3
cS=6
dw=base.I64_extend_i32_u(int32(uint32(cR)>>(uint(cS)%32))&ay)+aH*A+aO*C+aP*z
dx=dw-l
dy=aH*C+int64(uint64(base.I64_extend_i32_u(int32(uint32(cR)>>(uint(az)%32)))|iV<<(uint(av)%64)|iW<<(uint(T)%64))>>(uint(bx)%64))+aO*z+dx>>(uint(e)%64)
dz=dy-l
aQ=dm-dn&s+dz>>(uint(e)%64)
cT= *_i32(a,uint32(c)+15)
iX=int64(*_u8(a,uint32(c)+19))
iY=int64(*_u8(a,uint32(c)+20))
dA=base.I64_extend_i32_u(int32(uint32(cT)>>(uint(cS)%32))&ay)+aN*D
dB=dA-l
dC=aK*D+int64(uint64(base.I64_extend_i32_u(int32(uint32(cT)>>(uint(az)%32)))|iX<<(uint(av)%64)|iY<<(uint(T)%64))>>(uint(bx)%64))+aN*E+int64(uint64(dB)>>(uint(e)%64))
dD=dC-l
aR=dy-dz&s
dE=dq-dr&17592183947264+int64(uint64(dD)>>(uint(e)%64))+aI*A+aQ*C+aR*z
dF=dE-l
dG=ds+aI*C-dt&s+aQ*z+dF>>(uint(e)%64)
dH=dG-l
cU= *_i32(a,uint32(c)+31)
iZ=int64(*_u8(a,uint32(c)+35))
i0=int64(*_u8(a,uint32(c)+36))
dI=base.I64_extend_i32_u(int32(uint32(cU)>>(uint(co)%32))&ay)+aK*z+aM*C+aH*E+aO*B+aP*A
dJ=dI-l
dK=aM*z+int64(uint64(base.I64_extend_i32_u(int32(uint32(cU)>>(uint(az)%32)))|iZ<<(uint(av)%64)|i0<<(uint(T)%64))>>(uint(bw)%64))&p+aH*B+aO*A+aP*C+dJ>>(uint(e)%64)
dL=dK-l
aS=dw-dx&s+dL>>(uint(e)%64)
aT=dK-dL&s
dM=dA-dB&8796090925056+aI*E+aQ*B+aR*A+aS*C+aT*z
dN=dM-l
dO=dC-dD&9223372036852678656+aI*B+aQ*A+aR*C+aS*z+dN>>(uint(e)%64)
dP=dO-l
cV= *_i32(a,uint32(c)+10)
i1=int64(*_u8(a,uint32(c)+14))
i2=int64(*_u8(a,uint32(c)+15))
i3=int64(*_u32(a,uint32(c)+28))
dQ=aK*C+int64(uint64(i3)>>(uint(aJ)%64))&p+aM*A+aN*z+aH*D+aO*E+aP*B+dp>>(uint(e)%64)
dR=dQ-l
aU=dI-dJ&s+dR>>(uint(e)%64)
dS=base.I64_extend_i32_u(int32(uint32(cV)>>(uint(co)%32))&ay)+aQ*D+aR*E+aS*B+aT*A+aU*C
dT=dS-l
dU=aI*D+int64(uint64(base.I64_extend_i32_u(int32(uint32(cV)>>(uint(az)%32)))|i1<<(uint(av)%64)|i2<<(uint(T)%64))>>(uint(bw)%64))&p+aQ*E+aR*B+aS*A+aT*C+aU*z+dT>>(uint(e)%64)
dV=dU-l
dW=dQ-dR&s+dv>>(uint(e)%64)
dX=dW-l
aV=dX>>(uint(e)%64)
i4=int64(*_u32(a,uint32(c)+7))
cW= *_i32(a,uint32(c)+2)
i5=int64(*_u8(a,uint32(c)+6))
i6=int64(*_u8(a,uint32(c)+7))
dY=aS*D+int64(uint64(base.I64_extend_i32_u(int32(uint32(cW)>>(uint(az)%32)))|i5<<(uint(av)%64)|i6<<(uint(T)%64))>>(uint(aL)%64))&p+aT*E+aU*B
dZ=dY-l
d0=aR*D+int64(uint64(i4)>>(uint(aJ)%64))&p+aS*E+aT*B+aU*A+dZ>>(uint(e)%64)
d1=d0-l
i7=int64(*_u16(a,uint32(c)))
i8=int64(*_u8(a,uint32(c)+2))
d2=aU*D+(i7|i8<<(uint(T)%64)&cv)
d3=d2-l
d4=base.I64_extend_i32_u(int32(uint32(cW)>>(uint(cn)%32))&ay)+aT*D+aU*E+d3>>(uint(e)%64)
d5=d4-l
d6=d2-d3&s+aV*D
d7=aV*E+d4-d5&s+d6>>(uint(e)%64)
d8=aV*B+dY-dZ&s+d5>>(uint(e)%64)+d7>>(uint(e)%64)
d9=d0+aV*A-d1&s+d8>>(uint(e)%64)
ea=aV*C+dS-dT&s+d1>>(uint(e)%64)+d9>>(uint(e)%64)
eb=dU+aV*z-dV&s+ea>>(uint(e)%64)
ec=dM-dN&s+dV>>(uint(e)%64)+eb>>(uint(e)%64)
ed=dO-dP&s+ec>>(uint(e)%64)
ee=dE-dF&s+dP>>(uint(e)%64)+ed>>(uint(e)%64)
ef=dG-dH&s+ee>>(uint(e)%64)
eg=du-dv&s+dH>>(uint(e)%64)+ef>>(uint(e)%64)
cw=eg>>(uint(e)%64)+(dW-dX&s)
aW=cw>>(uint(e)%64)
bU=aW*D+d6&p
*_u8(a,uint32(c))=uint8(bU)
i9=int64(uint64(bU)>>(uint(av)%64))
*_u8(a,uint32(c)+1)=uint8(i9)
by=aW*E+d7&p+bU>>(uint(e)%64)
eh=11
ja=int64(uint64(by)>>(uint(eh)%64))
*_u8(a,uint32(c)+4)=uint8(ja)
jb=int64(uint64(by)>>(uint(bx)%64))
*_u8(a,uint32(c)+3)=uint8(jb)
ei=31
cx=5
jc=int64(uint64(bU)>>(uint(T)%64))&ei|by<<(uint(cx)%64)
*_u8(a,uint32(c)+2)=uint8(jc)
bV=aW*B+d8&p+by>>(uint(e)%64)
jd=int64(uint64(bV)>>(uint(bT)%64))
*_u8(a,uint32(c)+6)=uint8(jd)
ej=1572864
ek=19
je=bV<<(uint(aL)%64)|int64(uint64(by&ej)>>(uint(ek)%64))
*_u8(a,uint32(c)+5)=uint8(je)
bz=aW*A+d9&p+bV>>(uint(e)%64)
el=9
jf=int64(uint64(bz)>>(uint(el)%64))
*_u8(a,uint32(c)+9)=uint8(jf)
jg=int64(uint64(bz)>>(uint(bw)%64))
*_u8(a,uint32(c)+8)=uint8(jg)
em=2080768
en=14
jh=bz<<(uint(aJ)%64)|int64(uint64(bV&em)>>(uint(en)%64))
*_u8(a,uint32(c)+7)=uint8(jh)
bA=aW*C+ea&p+bz>>(uint(e)%64)
ji=int64(uint64(bA)>>12)
*_u8(a,uint32(c)+12)=uint8(ji)
eo=4
jj=int64(uint64(bA)>>(uint(eo)%64))
*_u8(a,uint32(c)+11)=uint8(jj)
ep=17
jk=bA<<(uint(eo)%64)|int64(uint64(bz&1966080)>>(uint(ep)%64))
*_u8(a,uint32(c)+10)=uint8(jk)
bW=aW*z+eb&p+bA>>(uint(e)%64)
jl=int64(uint64(bW)>>(uint(aJ)%64))
*_u8(a,uint32(c)+14)=uint8(jl)
jm=bW<<(uint(bw)%64)|int64(uint64(bA&1048576)>>20)
*_u8(a,uint32(c)+13)=uint8(jm)
bB=ec&p+bW>>(uint(e)%64)
jn=int64(uint64(bB)>>10)
*_u8(a,uint32(c)+17)=uint8(jn)
jo=int64(uint64(bB)>>(uint(aL)%64))
*_u8(a,uint32(c)+16)=uint8(jo)
jp=bB<<(uint(bT)%64)|int64(uint64(bW&2064384)>>15)
*_u8(a,uint32(c)+15)=uint8(jp)
bX=ed&p+bB>>(uint(e)%64)
jq=int64(uint64(bX)>>13)
*_u8(a,uint32(c)+20)=uint8(jq)
jr=int64(uint64(bX)>>(uint(cx)%64))
*_u8(a,uint32(c)+19)=uint8(jr)
bY=ee&p+bX>>(uint(e)%64)
*_u8(a,uint32(c)+21)=uint8(bY)
js=bX<<(uint(bx)%64)|int64(uint64(bB&1835008)>>18)
*_u8(a,uint32(c)+18)=uint8(js)
jt=int64(uint64(bY)>>(uint(av)%64))
*_u8(a,uint32(c)+22)=uint8(jt)
bC=ef&p+bY>>(uint(e)%64)
ju=int64(uint64(bC)>>(uint(eh)%64))
*_u8(a,uint32(c)+25)=uint8(ju)
jv=int64(uint64(bC)>>(uint(bx)%64))
*_u8(a,uint32(c)+24)=uint8(jv)
jw=int64(uint64(bY)>>(uint(T)%64))&ei|bC<<(uint(cx)%64)
*_u8(a,uint32(c)+23)=uint8(jw)
bZ=eg&p+bC>>(uint(e)%64)
jx=int64(uint64(bZ)>>(uint(bT)%64))
*_u8(a,uint32(c)+27)=uint8(jx)
jy=bZ<<(uint(aL)%64)|int64(uint64(bC&ej)>>(uint(ek)%64))
*_u8(a,uint32(c)+26)=uint8(jy)
eq=bZ>>(uint(e)%64)
cy=eq+cw&p
jz=int64(uint64(cy)>>(uint(ep)%64))
*_u8(a,uint32(c)+31)=uint8(jz)
jA=int64(uint64(cy)>>(uint(el)%64))
*_u8(a,uint32(c)+30)=uint8(jA)
jB=cy<<(uint(aJ)%64)|int64(uint64(bZ&em)>>(uint(en)%64))
*_u8(a,uint32(c)+28)=uint8(jB)
jC=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(eq)+base.I32_wrap_i64(cw))>>1))
*_u8(a,uint32(c)+29)=uint8(jC)
Fn18297(m,i+80,i+240)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
ig=m.G0
cX=176
aA=ig-cX
m.G0=aA
cp=aA+96
Fn18304(m,cp,i+160)
a=m.M
cY=aA+48
Fn18302(m,cY,i+80,cp)
a=m.M
Fn18302(m,aA,i+120,cp)
a=m.M
Fn18305(m,l1,aA)
a=m.M
Fn18305(m,aA+144,cY)
a=m.M
ih=int32(*_u8(a,uint32(l1)+31))
ii=int32(*_u8(a,uint32(aA)+144))
ij=ih^ii<<7
*_u8(a,uint32(l1)+31)=uint8(ij)
m.G0=aA+cX
ik=Fn18299(m,y,bv,cl,cL,cm,aD)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
if ik==0{r=o
goto b
}
im=Fn17992(m,y,l1,32)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
if im==0{r=o
goto b
}
io=Fn17992(m,y,cd+9,32)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
if io==0{r=o
goto b
}
iq=Fn17992(m,y,bR,bS)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
if iq==0{r=o
goto b
}
is=Fn17994(m,y,i+16,i+12)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
if is==0{r=o
goto b
}
d=i+16
cZ= *_i32(a,uint32(d)+44)
cq=5
aB=2097151
iu= *_i32(a,uint32(d)+60)
aX=base.I64_extend_i32_u(int32(uint32(iu)>>3))
F= -683901
jD=int64(*_u16(a,uint32(d)+42))
jE=int64(*_u8(a,uint32(d)+44))
U=16
cz=2031616
er=aX*F+(jD|jE<<(uint(U)%64)&cz)
n= -1048576
es=er-n
f=21
aY=base.I64_extend_i32_u(int32(uint32(cZ)>>(uint(cq)%32))&aB)+es>>(uint(f)%64)
jF=int64(*_u32(a,uint32(d)+49))
aZ=7
q=2097151
a0=int64(uint64(jF)>>(uint(aZ)%64))&q
G= -997805
c0= *_i32(a,uint32(d)+23)
aC=24
jG=int64(*_u8(a,uint32(d)+27))
aw=8
jH=int64(*_u8(a,uint32(d)+28))
a1=2
c1= *_i32(a,uint32(d)+52)
cr=4
a2=base.I64_extend_i32_u(int32(uint32(c1)>>(uint(cr)%32))&aB)
H=654183
jI=int64(*_u8(a,uint32(d)+48))
jJ=int64(*_u8(a,uint32(d)+49))
a3=int64(uint64(base.I64_extend_i32_u(int32(uint32(cZ)>>(uint(aC)%32)))|jI<<(uint(aw)%64)|jJ<<(uint(U)%64))>>(uint(a1)%64))&q
I=136657
jK=int64(*_u32(a,uint32(d)+57))
b0=6
a4=int64(uint64(jK)>>(uint(b0)%64))&q
J=666643
jL=int64(*_u8(a,uint32(d)+56))
jM=int64(*_u8(a,uint32(d)+57))
bD=1
a5=int64(uint64(base.I64_extend_i32_u(int32(uint32(c1)>>(uint(aC)%32)))|jL<<(uint(aw)%64)|jM<<(uint(U)%64))>>(uint(bD)%64))&q
K=470296
et=a0*G+int64(uint64(base.I64_extend_i32_u(int32(uint32(c0)>>(uint(aC)%32)))|jG<<(uint(aw)%64)|jH<<(uint(U)%64))>>(uint(a1)%64))&q+a2*H+a3*I+a4*J+a5*K
eu=et-n
t= -2097152
jN=int64(*_u16(a,uint32(d)+21))
jO=int64(*_u8(a,uint32(d)+23))
ev=a0*K+(jN|jO<<(uint(U)%64)&cz)+a2*J+a3*H
ew=ev-n
ex=base.I64_extend_i32_u(int32(uint32(c0)>>(uint(cq)%32))&aB)+a0*H+a2*K+a3*G+a5*J+int64(uint64(ew)>>(uint(f)%64))
ey=ex-n
ez=aY*F+et-eu&t+ey>>(uint(f)%64)
eA=ez-n
c2= *_i32(a,uint32(d)+36)
jP=int64(*_u8(a,uint32(d)+40))
jQ=int64(*_u8(a,uint32(d)+41))
bE=3
c3=6
eB=base.I64_extend_i32_u(int32(uint32(c2)>>(uint(c3)%32))&aB)+aX*G+a4*I+a5*F
eC=eB-n
eD=aX*I+int64(uint64(base.I64_extend_i32_u(int32(uint32(c2)>>(uint(aC)%32)))|jP<<(uint(aw)%64)|jQ<<(uint(U)%64))>>(uint(bE)%64))+a4*F+eC>>(uint(f)%64)
eE=eD-n
a6=er-es&t+eE>>(uint(f)%64)
c4= *_i32(a,uint32(d)+15)
jR=int64(*_u8(a,uint32(d)+19))
jS=int64(*_u8(a,uint32(d)+20))
eF=base.I64_extend_i32_u(int32(uint32(c4)>>(uint(c3)%32))&aB)+a3*J
eG=eF-n
eH=a0*J+int64(uint64(base.I64_extend_i32_u(int32(uint32(c4)>>(uint(aC)%32)))|jR<<(uint(aw)%64)|jS<<(uint(U)%64))>>(uint(bE)%64))+a3*K+int64(uint64(eG)>>(uint(f)%64))
eI=eH-n
a7=eD-eE&t
eJ=ev-ew&17592183947264+int64(uint64(eI)>>(uint(f)%64))+aY*G+a6*I+a7*F
eK=eJ-n
eL=ex+aY*I-ey&t+a6*F+eK>>(uint(f)%64)
eM=eL-n
c5= *_i32(a,uint32(d)+31)
jT=int64(*_u8(a,uint32(d)+35))
jU=int64(*_u8(a,uint32(d)+36))
eN=base.I64_extend_i32_u(int32(uint32(c5)>>(uint(cr)%32))&aB)+a0*F+a2*I+aX*K+a4*H+a5*G
eO=eN-n
eP=a2*F+int64(uint64(base.I64_extend_i32_u(int32(uint32(c5)>>(uint(aC)%32)))|jT<<(uint(aw)%64)|jU<<(uint(U)%64))>>(uint(bD)%64))&q+aX*H+a4*G+a5*I+eO>>(uint(f)%64)
eQ=eP-n
a8=eB-eC&t+eQ>>(uint(f)%64)
a9=eP-eQ&t
eR=eF-eG&8796090925056+aY*K+a6*H+a7*G+a8*I+a9*F
eS=eR-n
eT=eH-eI&9223372036852678656+aY*H+a6*G+a7*I+a8*F+eS>>(uint(f)%64)
eU=eT-n
c6= *_i32(a,uint32(d)+10)
jV=int64(*_u8(a,uint32(d)+14))
jW=int64(*_u8(a,uint32(d)+15))
jX=int64(*_u32(a,uint32(d)+28))
eV=a0*I+int64(uint64(jX)>>(uint(aZ)%64))&q+a2*G+a3*F+aX*J+a4*K+a5*H+eu>>(uint(f)%64)
eW=eV-n
ba=eN-eO&t+eW>>(uint(f)%64)
eX=base.I64_extend_i32_u(int32(uint32(c6)>>(uint(cr)%32))&aB)+a6*J+a7*K+a8*H+a9*G+ba*I
eY=eX-n
eZ=aY*J+int64(uint64(base.I64_extend_i32_u(int32(uint32(c6)>>(uint(aC)%32)))|jV<<(uint(aw)%64)|jW<<(uint(U)%64))>>(uint(bD)%64))&q+a6*K+a7*H+a8*G+a9*I+ba*F+eY>>(uint(f)%64)
e0=eZ-n
e1=eV-eW&t+eA>>(uint(f)%64)
e2=e1-n
bb=e2>>(uint(f)%64)
jY=int64(*_u32(a,uint32(d)+7))
c7= *_i32(a,uint32(d)+2)
jZ=int64(*_u8(a,uint32(d)+6))
j0=int64(*_u8(a,uint32(d)+7))
e3=a8*J+int64(uint64(base.I64_extend_i32_u(int32(uint32(c7)>>(uint(aC)%32)))|jZ<<(uint(aw)%64)|j0<<(uint(U)%64))>>(uint(a1)%64))&q+a9*K+ba*H
e4=e3-n
e5=a7*J+int64(uint64(jY)>>(uint(aZ)%64))&q+a8*K+a9*H+ba*G+e4>>(uint(f)%64)
e6=e5-n
j1=int64(*_u16(a,uint32(d)))
j2=int64(*_u8(a,uint32(d)+2))
e7=ba*J+(j1|j2<<(uint(U)%64)&cz)
e8=e7-n
e9=base.I64_extend_i32_u(int32(uint32(c7)>>(uint(cq)%32))&aB)+a9*J+ba*K+e8>>(uint(f)%64)
fa=e9-n
fb=e7-e8&t+bb*J
fc=bb*K+e9-fa&t+fb>>(uint(f)%64)
fd=bb*H+e3-e4&t+fa>>(uint(f)%64)+fc>>(uint(f)%64)
fe=e5+bb*G-e6&t+fd>>(uint(f)%64)
ff=bb*I+eX-eY&t+e6>>(uint(f)%64)+fe>>(uint(f)%64)
fg=eZ+bb*F-e0&t+ff>>(uint(f)%64)
fh=eR-eS&t+e0>>(uint(f)%64)+fg>>(uint(f)%64)
fi=eT-eU&t+fh>>(uint(f)%64)
fj=eJ-eK&t+eU>>(uint(f)%64)+fi>>(uint(f)%64)
fk=eL-eM&t+fj>>(uint(f)%64)
fl=ez-eA&t+eM>>(uint(f)%64)+fk>>(uint(f)%64)
cA=fl>>(uint(f)%64)+(e1-e2&t)
bc=cA>>(uint(f)%64)
b1=bc*J+fb&q
*_u8(a,uint32(d))=uint8(b1)
j3=int64(uint64(b1)>>(uint(aw)%64))
*_u8(a,uint32(d)+1)=uint8(j3)
bF=bc*K+fc&q+b1>>(uint(f)%64)
fm=11
j4=int64(uint64(bF)>>(uint(fm)%64))
*_u8(a,uint32(d)+4)=uint8(j4)
j5=int64(uint64(bF)>>(uint(bE)%64))
*_u8(a,uint32(d)+3)=uint8(j5)
fn=31
cB=5
j6=int64(uint64(b1)>>(uint(U)%64))&fn|bF<<(uint(cB)%64)
*_u8(a,uint32(d)+2)=uint8(j6)
b2=bc*H+fd&q+bF>>(uint(f)%64)
j7=int64(uint64(b2)>>(uint(b0)%64))
*_u8(a,uint32(d)+6)=uint8(j7)
fo=1572864
fp=19
j8=b2<<(uint(a1)%64)|int64(uint64(bF&fo)>>(uint(fp)%64))
*_u8(a,uint32(d)+5)=uint8(j8)
bG=bc*G+fe&q+b2>>(uint(f)%64)
fq=9
j9=int64(uint64(bG)>>(uint(fq)%64))
*_u8(a,uint32(d)+9)=uint8(j9)
ka=int64(uint64(bG)>>(uint(bD)%64))
*_u8(a,uint32(d)+8)=uint8(ka)
fr=2080768
fs=14
kb=bG<<(uint(aZ)%64)|int64(uint64(b2&fr)>>(uint(fs)%64))
*_u8(a,uint32(d)+7)=uint8(kb)
bH=bc*I+ff&q+bG>>(uint(f)%64)
kc=int64(uint64(bH)>>12)
*_u8(a,uint32(d)+12)=uint8(kc)
ft=4
kd=int64(uint64(bH)>>(uint(ft)%64))
*_u8(a,uint32(d)+11)=uint8(kd)
fu=17
ke=bH<<(uint(ft)%64)|int64(uint64(bG&1966080)>>(uint(fu)%64))
*_u8(a,uint32(d)+10)=uint8(ke)
b3=bc*F+fg&q+bH>>(uint(f)%64)
kf=int64(uint64(b3)>>(uint(aZ)%64))
*_u8(a,uint32(d)+14)=uint8(kf)
kg=b3<<(uint(bD)%64)|int64(uint64(bH&1048576)>>20)
*_u8(a,uint32(d)+13)=uint8(kg)
bI=fh&q+b3>>(uint(f)%64)
kh=int64(uint64(bI)>>10)
*_u8(a,uint32(d)+17)=uint8(kh)
ki=int64(uint64(bI)>>(uint(a1)%64))
*_u8(a,uint32(d)+16)=uint8(ki)
kj=bI<<(uint(b0)%64)|int64(uint64(b3&2064384)>>15)
*_u8(a,uint32(d)+15)=uint8(kj)
b4=fi&q+bI>>(uint(f)%64)
kk=int64(uint64(b4)>>13)
*_u8(a,uint32(d)+20)=uint8(kk)
kl=int64(uint64(b4)>>(uint(cB)%64))
*_u8(a,uint32(d)+19)=uint8(kl)
b5=fj&q+b4>>(uint(f)%64)
*_u8(a,uint32(d)+21)=uint8(b5)
km=b4<<(uint(bE)%64)|int64(uint64(bI&1835008)>>18)
*_u8(a,uint32(d)+18)=uint8(km)
kn=int64(uint64(b5)>>(uint(aw)%64))
*_u8(a,uint32(d)+22)=uint8(kn)
bJ=fk&q+b5>>(uint(f)%64)
ko=int64(uint64(bJ)>>(uint(fm)%64))
*_u8(a,uint32(d)+25)=uint8(ko)
kp=int64(uint64(bJ)>>(uint(bE)%64))
*_u8(a,uint32(d)+24)=uint8(kp)
kq=int64(uint64(b5)>>(uint(U)%64))&fn|bJ<<(uint(cB)%64)
*_u8(a,uint32(d)+23)=uint8(kq)
b6=fl&q+bJ>>(uint(f)%64)
kr=int64(uint64(b6)>>(uint(b0)%64))
*_u8(a,uint32(d)+27)=uint8(kr)
ks=b6<<(uint(a1)%64)|int64(uint64(bJ&fo)>>(uint(fp)%64))
*_u8(a,uint32(d)+26)=uint8(ks)
fv=b6>>(uint(f)%64)
cC=fv+cA&q
kt=int64(uint64(cC)>>(uint(fu)%64))
*_u8(a,uint32(d)+31)=uint8(kt)
ku=int64(uint64(cC)>>(uint(fq)%64))
*_u8(a,uint32(d)+30)=uint8(ku)
kv=cC<<(uint(aZ)%64)|int64(uint64(b6&fr)>>(uint(fs)%64))
*_u8(a,uint32(d)+28)=uint8(kv)
kw=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(fv)+base.I32_wrap_i64(cA))>>1))
*_u8(a,uint32(d)+29)=uint8(kw)
j=l1+32
v=i+304
kx=int64(*_u16(a,uint32(v)+21))
ky=int64(*_u8(a,uint32(v)+23))
u=16
bd=2031616
X=kx|ky<<(uint(u)%64)&bd
w=i+16
iv= *_i32(a,uint32(w)+28)
cs=7
Y=base.I64_extend_i32_u(int32(uint32(iv)>>(uint(cs)%32)))
c8= *_i32(a,uint32(w)+23)
V=24
kz=int64(*_u8(a,uint32(w)+27))
L=8
kA=int64(*_u8(a,uint32(w)+28))
ax=2
k=2097151
Z=int64(uint64(base.I64_extend_i32_u(int32(uint32(c8)>>(uint(V)%32)))|kz<<(uint(L)%64)|kA<<(uint(u)%64))>>(uint(ax)%64))&k
c9= *_i32(a,uint32(v)+23)
aG=5
W=2097151
aa=base.I64_extend_i32_u(int32(uint32(c9)>>(uint(aG)%32))&W)
kB=int64(*_u16(a,uint32(w)+21))
kC=int64(*_u8(a,uint32(w)+23))
ab=kB|kC<<(uint(u)%64)&bd
iw= *_i32(a,uint32(v)+28)
ac=base.I64_extend_i32_u(int32(uint32(iw)>>(uint(cs)%32)))
kD=int64(*_u8(a,uint32(v)+27))
kE=int64(*_u8(a,uint32(v)+28))
ad=int64(uint64(base.I64_extend_i32_u(int32(uint32(c9)>>(uint(V)%32)))|kD<<(uint(L)%64)|kE<<(uint(u)%64))>>(uint(ax)%64))&k
ae=base.I64_extend_i32_u(int32(uint32(c8)>>(uint(aG)%32))&W)
da= *_i32(a,uint32(v)+15)
kF=int64(*_u8(a,uint32(v)+19))
kG=int64(*_u8(a,uint32(v)+20))
be=3
af=int64(uint64(base.I64_extend_i32_u(int32(uint32(da)>>(uint(V)%32)))|kF<<(uint(L)%64)|kG<<(uint(u)%64))>>(uint(be)%64))
db= *_i32(a,uint32(w)+15)
kH=int64(*_u8(a,uint32(w)+19))
kI=int64(*_u8(a,uint32(w)+20))
ag=int64(uint64(base.I64_extend_i32_u(int32(uint32(db)>>(uint(V)%32)))|kH<<(uint(L)%64)|kI<<(uint(u)%64))>>(uint(be)%64))
fw=aa*ae+af*Y+X*Z+ag*ac+ab*ad
g= -1048576
fx=fw-g
b=21
fy=X*Y+Z*aa+ab*ac+ad*ae+int64(uint64(fx)>>(uint(b)%64))
fz=fy-g
fA=ac*ae+Y*aa+Z*ad
fB=fA-g
fC=562949951324160
bf=int64(uint64(fz)>>(uint(b)%64))+(fA-fB&fC)
N=470296
fD=Y*ad+Z*ac+int64(uint64(fB)>>(uint(b)%64))
fE=fD-g
bg=fD-fE&fC
O=666643
h= -2097152
bh=fy-fz&h
P=654183
ct=6
ah=base.I64_extend_i32_u(int32(uint32(da)>>(uint(ct)%32))&W)
ai=base.I64_extend_i32_u(int32(uint32(db)>>(uint(ct)%32))&W)
dc= *_i32(a,uint32(v)+10)
kJ=int64(*_u8(a,uint32(v)+14))
kK=int64(*_u8(a,uint32(v)+15))
bK=1
aj=int64(uint64(base.I64_extend_i32_u(int32(uint32(dc)>>(uint(V)%32)))|kJ<<(uint(L)%64)|kK<<(uint(u)%64))>>(uint(bK)%64))&k
dd= *_i32(a,uint32(w)+10)
kL=int64(*_u8(a,uint32(w)+14))
kM=int64(*_u8(a,uint32(w)+15))
ak=int64(uint64(base.I64_extend_i32_u(int32(uint32(dd)>>(uint(V)%32)))|kL<<(uint(L)%64)|kM<<(uint(u)%64))>>(uint(bK)%64))&k
fF=aj*Y+Z*ah+ae*af+aa*ag+X*ab+ak*ac+ad*ai
fG=fF-g
fH=Z*af+ah*Y+aa*ab+X*ae+ac*ai+ad*ag+int64(uint64(fG)>>(uint(b)%64))
fI=fH-g
bi=fw-fx&h+int64(uint64(fI)>>(uint(b)%64))
Q= -997805
kN=int64(*_u16(a,uint32(v)))
kO=int64(*_u8(a,uint32(v)+2))
al=kN|kO<<(uint(u)%64)&bd
de= *_i32(a,uint32(v)+2)
am=base.I64_extend_i32_u(int32(uint32(de)>>(uint(aG)%32))&W)
kP=int64(*_u32(a,uint32(v)+7))
bj=7
an=int64(uint64(kP)>>(uint(bj)%64))&k
cu=4
ao=base.I64_extend_i32_u(int32(uint32(dc)>>(uint(cu)%32))&W)
kQ=int64(*_u8(a,uint32(v)+6))
kR=int64(*_u8(a,uint32(v)+7))
ap=int64(uint64(base.I64_extend_i32_u(int32(uint32(de)>>(uint(V)%32)))|kQ<<(uint(L)%64)|kR<<(uint(u)%64))>>(uint(ax)%64))&k
kS=int64(*_u32(a,uint32(w)+7))
aq=int64(uint64(kS)>>(uint(bj)%64))&k
ar=base.I64_extend_i32_u(int32(uint32(dd)>>(uint(cu)%32))&W)
df= *_i32(a,uint32(w)+2)
kT=int64(*_u8(a,uint32(w)+6))
kU=int64(*_u8(a,uint32(w)+7))
as=int64(uint64(base.I64_extend_i32_u(int32(uint32(df)>>(uint(V)%32)))|kT<<(uint(L)%64)|kU<<(uint(u)%64))>>(uint(ax)%64))&k
kV=int64(*_u16(a,uint32(w)))
kW=int64(*_u8(a,uint32(w)+2))
at=kV|kW<<(uint(u)%64)&bd
au=base.I64_extend_i32_u(int32(uint32(df)>>(uint(aG)%32))&W)
x=i+240
dg= *_i32(a,uint32(x)+23)
kX=int64(*_u16(a,uint32(x)+21))
kY=int64(*_u8(a,uint32(x)+23))
fJ=kX+(ab*al+ag*am+ak*an+ao*ar+ai*ap+ah*as+aj*aq+af*au+X*at)+kY<<(uint(u)%64)&bd
fK=fJ-g
fL=al*ae+ab*am+an*ai+ak*ao+ap*ag+ah*aq+aj*ar+af*as+at*aa+X*au+base.I64_extend_i32_u(int32(uint32(dg)>>(uint(aG)%32))&W)+int64(uint64(fK)>>(uint(b)%64))
fM=fL-g
dh= *_i32(a,uint32(x)+15)
kZ=int64(*_u8(a,uint32(x)+19))
k0=int64(*_u8(a,uint32(x)+20))
fN=base.I64_extend_i32_u(int32(uint32(dh)>>(uint(ct)%32))&W)+(ai*al+ak*am+an*aq+ao*as+ap*ar+ah*at+aj*au)
fO=fN-g
fP=ag*al+ai*am+an*ar+ao*aq+ak*ap+ah*au+aj*as+af*at+int64(uint64(base.I64_extend_i32_u(int32(uint32(dh)>>(uint(V)%32)))|kZ<<(uint(L)%64)|k0<<(uint(u)%64))>>(uint(be)%64))+int64(uint64(fO)>>(uint(b)%64))
fQ=fP-g
fR=bh*N+bf*O+bi*P+int64(uint64(fQ)>>(uint(b)%64))+fJ-fK&h
fS=fR-g
fT=bf*N+bg*O+bh*P+bi*Q+fL-fM&h+fS>>(uint(b)%64)
fU=fT-g
fV=Y*ac
fW=fV-g
bk=int64(uint64(fW)>>(uint(b)%64))
R= -683901
fX=Z*ao+Y*an+ab*ah+aj*ae+af*ag+aa*ak+X*ai+ac*aq+ad*ar
fY=fX-g
fZ=ae*ah+Y*ao+Z*aj+ab*af+aa*ai+X*ag+ac*ar+ad*ak+int64(uint64(fY)>>(uint(b)%64))
f0=fZ-g
f1=fF+bk*R-fG&h+int64(uint64(f0)>>(uint(b)%64))
f2=f1-g
bl=fH-fI&h+f2>>(uint(b)%64)
k1=int64(*_u8(a,uint32(x)+27))
k2=int64(*_u8(a,uint32(x)+28))
f3=Z*al+ae*am+ag*an+ai*ao+ab*ap+ah*ar+aj*ak+af*aq+aa*au+X*as+ad*at+int64(uint64(base.I64_extend_i32_u(int32(uint32(dg)>>(uint(V)%32)))|k1<<(uint(L)%64)|k2<<(uint(u)%64))>>(uint(ax)%64))&k
bm=fV-fW&2251799811588096+int64(uint64(fE)>>(uint(b)%64))
S=136657
f4=f3-g
f5=f3+(bg*N+bm*O+bf*P+bh*Q+bi*S+int64(uint64(fM)>>(uint(b)%64)))-f4&h
f6=f5-g
f7=fU>>(uint(b)%64)+bl*R+f5-f6&h
f8=ae*an+Y*am+ab*ao+Z*ap+ah*ai+aj*ag+ak*af+aa*aq+X*ar+ac*au+ad*as
f9=f8-g
ga=ae*ao+Z*an+Y*ap+ah*ag+aj*ab+ai*af+aa*ar+X*ak+ac*as+ad*aq+int64(uint64(f9)>>(uint(b)%64))
gb=ga-g
gc=fX+bk*Q+bm*S+bg*R-fY&h+int64(uint64(gb)>>(uint(b)%64))
gd=gc-g
ge=bm*R+bk*S+fZ-f0&h+gd>>(uint(b)%64)
gf=ge-g
bn=f1-f2&h+gf>>(uint(b)%64)
bo=ge-gf&h
di= *_i32(a,uint32(x)+10)
k3=int64(*_u8(a,uint32(x)+14))
k4=int64(*_u8(a,uint32(x)+15))
gg=base.I64_extend_i32_u(int32(uint32(di)>>(uint(cu)%32))&W)+(al*ar+am*aq+an*au+ao*at+ap*as)
gh=gg-g
gi=ak*al+am*ar+an*as+ao*au+ap*aq+aj*at+int64(uint64(base.I64_extend_i32_u(int32(uint32(di)>>(uint(V)%32)))|k3<<(uint(L)%64)|k4<<(uint(u)%64))>>(uint(bK)%64))&k+int64(uint64(gh)>>(uint(b)%64))
gj=gi-g
gk=fN+bi*O-fO&h+int64(uint64(gj)>>(uint(b)%64))
gl=gk-g
gm=bi*N+bh*O+fP+gl>>(uint(b)%64)-fQ&h
gn=gm-g
gp=bn*S+bl*Q+bo*R+gn>>(uint(b)%64)+fR-fS&h
gq=gp-g
gr=bn*R+bl*S+fT-fU&h+gq>>(uint(b)%64)
gs=gr-g
gt=f7-g
ix= *_i32(a,uint32(x)+28)
gu=base.I64_extend_i32_u(int32(uint32(ix)>>(uint(cs)%32)))+(Y*al+Z*am+ab*an+ag*ao+ae*ap+ah*ak+aj*ai+af*ar+aa*as+X*aq+ac*at+ad*au)+int64(uint64(f4)>>(uint(b)%64))
gv=gu-g
gw=bm*P+bk*N+bg*Q+f8+bf*S+bh*R-f9&h+int64(uint64(gv)>>(uint(b)%64))
gx=gw-g
gy=bm*Q+bk*P+bg*S+bf*R+ga-gb&h+gx>>(uint(b)%64)
gz=gy-g
bp=gc-gd&h+gz>>(uint(b)%64)
bq=gy-gz&h
gA=gk+bl*N-gl&h+bn*P+bo*Q+bp*S+bq*R
gB=gA-g
gC=bn*Q+bl*P+bo*S+gm-gn&h+bp*R+gB>>(uint(b)%64)
gD=gC-g
gE=bm*N+bk*O+bg*P+bf*Q+bh*S+bi*R+gu-gv&h+f6>>(uint(b)%64)
gF=gE-g
br=gw-gx&h+gF>>(uint(b)%64)
k5=int64(*_u32(a,uint32(x)+7))
dj= *_i32(a,uint32(x)+2)
k6=int64(*_u8(a,uint32(x)+6))
k7=int64(*_u8(a,uint32(x)+7))
gG=al*as+am*au+ap*at+int64(uint64(base.I64_extend_i32_u(int32(uint32(dj)>>(uint(V)%32)))|k6<<(uint(L)%64)|k7<<(uint(u)%64))>>(uint(ax)%64))&k
gH=gG-g
gI=al*aq+am*as+an*at+ap*au+int64(uint64(k5)>>(uint(bj)%64))&k+int64(uint64(gH)>>(uint(b)%64))
gJ=gI-g
gK=gg-gh&h+int64(uint64(gJ)>>(uint(b)%64))+bn*O+bo*N+br*S+bp*P+bq*Q
gL=gK-g
gM=bl*O+gi-gj&h+bn*N+bo*P+br*R+bp*Q+bq*S+gL>>(uint(b)%64)
gN=gM-g
gO=gE-gF&h+gt>>(uint(b)%64)
gP=gO-g
bs=gP>>(uint(b)%64)
k8=int64(*_u16(a,uint32(x)))
k9=int64(*_u8(a,uint32(x)+2))
gQ=al*at+(k8|k9<<(uint(u)%64)&bd)
gR=gQ-g
gS=base.I64_extend_i32_u(int32(uint32(dj)>>(uint(aG)%32))&W)+(al*au+am*at)+int64(uint64(gR)>>(uint(b)%64))
gT=gS-g
gU=gG+int64(uint64(gT)>>(uint(b)%64))-gH&h+br*P+bp*O+bq*N
gV=gU-g
gW=gI-gJ&h+bo*O+br*Q+bp*N+bq*P+gV>>(uint(b)%64)
gX=gW-g
gY=gQ-gR&17592183947264+br*O
gZ=gY-g
g0=gS-gT&h+br*N+bq*O+gZ>>(uint(b)%64)
g1=g0-g
g2=gY-gZ&h+bs*O
g3=g0+bs*N-g1&h+g2>>(uint(b)%64)
g4=gU+bs*P-gV&h+g1>>(uint(b)%64)+g3>>(uint(b)%64)
g5=gW+bs*Q-gX&h+g4>>(uint(b)%64)
g6=gK+bs*S-gL&h+gX>>(uint(b)%64)+g5>>(uint(b)%64)
g7=gM+bs*R-gN&h+g6>>(uint(b)%64)
g8=gA-gB&h+gN>>(uint(b)%64)+g7>>(uint(b)%64)
g9=gC-gD&h+g8>>(uint(b)%64)
ha=gp-gq&h+gD>>(uint(b)%64)+g9>>(uint(b)%64)
hb=gr-gs&h+ha>>(uint(b)%64)
hc=f7+gs>>(uint(b)%64)-gt&h+hb>>(uint(b)%64)
cD=hc>>(uint(b)%64)+(gO-gP&h)
bt=cD>>(uint(b)%64)
b7=bt*O+g2&k
*_u8(a,uint32(j))=uint8(b7)
la=int64(uint64(b7)>>(uint(L)%64))
*_u8(a,uint32(j)+1)=uint8(la)
bL=bt*N+g3&k+b7>>(uint(b)%64)
hd=11
lb=int64(uint64(bL)>>(uint(hd)%64))
*_u8(a,uint32(j)+4)=uint8(lb)
lc=int64(uint64(bL)>>(uint(be)%64))
*_u8(a,uint32(j)+3)=uint8(lc)
he=31
cE=5
ld=int64(uint64(b7)>>(uint(u)%64))&he|bL<<(uint(cE)%64)
*_u8(a,uint32(j)+2)=uint8(ld)
b8=bt*P+g4&k+bL>>(uint(b)%64)
cF=6
le=int64(uint64(b8)>>(uint(cF)%64))
*_u8(a,uint32(j)+6)=uint8(le)
hf=1572864
hg=19
lf=b8<<(uint(ax)%64)|int64(uint64(bL&hf)>>(uint(hg)%64))
*_u8(a,uint32(j)+5)=uint8(lf)
bM=bt*Q+g5&k+b8>>(uint(b)%64)
hh=9
lg=int64(uint64(bM)>>(uint(hh)%64))
*_u8(a,uint32(j)+9)=uint8(lg)
lh=int64(uint64(bM)>>(uint(bK)%64))
*_u8(a,uint32(j)+8)=uint8(lh)
hi=2080768
hj=14
li=bM<<(uint(bj)%64)|int64(uint64(b8&hi)>>(uint(hj)%64))
*_u8(a,uint32(j)+7)=uint8(li)
bN=bt*S+g6&k+bM>>(uint(b)%64)
lj=int64(uint64(bN)>>12)
*_u8(a,uint32(j)+12)=uint8(lj)
hk=4
lk=int64(uint64(bN)>>(uint(hk)%64))
*_u8(a,uint32(j)+11)=uint8(lk)
hl=17
ll=bN<<(uint(hk)%64)|int64(uint64(bM&1966080)>>(uint(hl)%64))
*_u8(a,uint32(j)+10)=uint8(ll)
b9=bt*R+g7&k+bN>>(uint(b)%64)
lm=int64(uint64(b9)>>(uint(bj)%64))
*_u8(a,uint32(j)+14)=uint8(lm)
ln=b9<<(uint(bK)%64)|int64(uint64(bN&1048576)>>20)
*_u8(a,uint32(j)+13)=uint8(ln)
bO=g8&k+b9>>(uint(b)%64)
lo=int64(uint64(bO)>>10)
*_u8(a,uint32(j)+17)=uint8(lo)
lp=int64(uint64(bO)>>(uint(ax)%64))
*_u8(a,uint32(j)+16)=uint8(lp)
lq=bO<<(uint(cF)%64)|int64(uint64(b9&2064384)>>15)
*_u8(a,uint32(j)+15)=uint8(lq)
ca=g9&k+bO>>(uint(b)%64)
lr=int64(uint64(ca)>>13)
*_u8(a,uint32(j)+20)=uint8(lr)
ls=int64(uint64(ca)>>(uint(cE)%64))
*_u8(a,uint32(j)+19)=uint8(ls)
cb=ha&k+ca>>(uint(b)%64)
*_u8(a,uint32(j)+21)=uint8(cb)
lt=ca<<(uint(be)%64)|int64(uint64(bO&1835008)>>18)
*_u8(a,uint32(j)+18)=uint8(lt)
lu=int64(uint64(cb)>>(uint(L)%64))
*_u8(a,uint32(j)+22)=uint8(lu)
bP=hb&k+cb>>(uint(b)%64)
lv=int64(uint64(bP)>>(uint(hd)%64))
*_u8(a,uint32(j)+25)=uint8(lv)
lw=int64(uint64(bP)>>(uint(be)%64))
*_u8(a,uint32(j)+24)=uint8(lw)
lx=int64(uint64(cb)>>(uint(u)%64))&he|bP<<(uint(cE)%64)
*_u8(a,uint32(j)+23)=uint8(lx)
cc=hc&k+bP>>(uint(b)%64)
ly=int64(uint64(cc)>>(uint(cF)%64))
*_u8(a,uint32(j)+27)=uint8(ly)
lz=cc<<(uint(ax)%64)|int64(uint64(bP&hf)>>(uint(hg)%64))
*_u8(a,uint32(j)+26)=uint8(lz)
hm=cc>>(uint(b)%64)
cG=hm+cD&k
lA=int64(uint64(cG)>>(uint(hl)%64))
*_u8(a,uint32(j)+31)=uint8(lA)
lB=int64(uint64(cG)>>(uint(hh)%64))
*_u8(a,uint32(j)+30)=uint8(lB)
lC=cG<<(uint(bj)%64)|int64(uint64(cc&hi)>>(uint(hj)%64))
*_u8(a,uint32(j)+28)=uint8(lC)
dk=1
lD=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(hm)+base.I32_wrap_i64(cD))>>(uint(dk)%32)))
*_u8(a,uint32(j)+29)=uint8(lD)
r=dk
goto b
q:Fn17928(m)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
Fn17929(m,9129973,488,8750589)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
dl=0
Fn17930(m,57,175,dl,dl)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
aE=o
goto c
}
func Fn24242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,iX,iY,iZ,b,i0,cN,ah,cO,i1,i2,i3,i4,bs,i5,i6 int32
var aG,i7,cP,cQ,cR,i8,bt,bu,cS,bv,cT,cU,cV,i9,ja,cW int32
var cX,cY,jb,cZ,jc,jd,ai,je,jf,q,v,c,jg,bw,aH,bx int32
var jh,ji,w,aI,aJ,c0,c1,by,c2,c3,Q,bz,c4,jj,c5,jk int32
var c6,jl,R,jm,jn,jo,H,jp,jq,c7,jr,c8,js,bA,jt,ju int32
var jv,I,jw,jx,c9,jy,da,jz,bB,db,jA,bC,jB,dc,jC,jD int32
var aK,jE,jF,J,jG,jH,dd,jI,jJ,bD,jK,e,d,aj,de,jL int32
var df,jM,jN,jO,jP,bE,r,jQ,dg,dh,bF,aL,bG,di,K,aM int32
var dj,bH,bI,S,dk,s,t,dl,dm,bJ,bK,bL,bM,dn,do,dp int32
var jR,jS,jT,ak,bN,dq,bO,dr,ds,jU,T,U,dt,bP,du,dv int32
var dw,dx,dy,dz,dA,bQ,dB,dC,dD,dE,jV,jW,jX,jY,aN,aO int32
var jZ,dF,al,aP,j0,j1,dG,bR,j2,dH,dI,dJ,dK,dL,aQ,am int32
var dM,dN,dO,aR,bS,j3,dP,V,z,dQ,j4,W,dR,L,X,bT int32
var bU,aS,bV,aT,an,aU,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1 int32
var d2,d3,ao,aV,d4,d5,d6,d7,d8,ap,aW,d9,ea,eb,ec,ed int32
var ee,ef,eg,eh,ei,ej,ek,aq,aX,el,em,en,eo,ep,ar,eq int32
var er,Y,es,j5,j6,et,Z,eu,j7,j8,ev,ew,aa,ex,aY,aZ int32
var ey,ez,eA,eB,j9,ka,eC,kb,eD,kc,kd,eE,a0,eF,bW,bX int32
var bY,eG,ab,bZ,eH,eI,eJ,ke,eK,ac,kf,ad,eL,N,kg,a1 int32
var kh,ki,b0,eM,b1,kj,kk,b2,kl,eN,km,eO,kn,b3,b4,eP int32
var b5,eQ,eR,eS,ko,kp,eT,eU,eV,kq,b6,eW,kr,as,a2,eX int32
var eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,at,a3,e8,e9,fa,fb int32
var fc,n,ks,kt,ku,kv,kw,kx,ky,kz,kA,kB,fd,kC,fe,kD int32
var au,ff,fg,kE,fh,b7,kF,kG,fi,kH,u,b8,fj,fk,b9,kI int32
var kJ,kK,fl,fm,kL,fn,ca,cb,cc,fo,fp,fq,kM,kN,cd,fr int32
var fs,a4,a5,ft,ce,av,cf,cg,ch,ci,kO,kP,fu,kQ,o,fv int32
var fw,fx,O,fy,a6,fz,fA,ae,fB,fC,cj,ck,fD,cl,fE,fF int32
var a7,a8,fG,fH,kR,kS,kT,kU,fI,fJ,a9,ba,fK,fL,fM,fN int32
var bb,aw,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,bc,ax,fZ int32
var f0,f1,f2,f3,kV,bd,f4,f5,cm,f6,f7,kW,f8,cn,f9,kX int32
var ga,kY,co,kZ,k0,gb,cp,gc,gd,cq,k1,A,cr,k2,ge,be int32
var gf,af,cs,gg,k3,k4,k5,k6,gh,k7,ct,gi,cu,k8,k9,gj int32
var gk,la,lb,cv,lc,ld,B,gl,le,gm,gn,lf,lg,lh,li,lj int32
var cw,gp,gq,bf,bg,gr,cx,ay,cy,cz,cA,cB,lk,ll,gs,lm int32
var p,gt,gu,gv,P,gw,bh,gx,gy,ag,gz,gA,cC,cD,gB,cE int32
var gC,gD,bi,bj,gE,gF,ln,lo,lp,lq,gG,gH,bk,bl,gI,gJ int32
var gK,gL,bm,az,gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW,bn int32
var aA,gX,gY,gZ,g0,g1,lr,bo,g2,g3,cF,g4,g5,ls,g6,cG int32
var lt,lu,lv,lw,i,f,g,h,j,k,lx,ly,lz,lA,lB,lC int32
var lD,lE,lF,lG,lH,lI,lJ,lK,aB,aC int32
var g7,lL,C,g8,g9,ha,hb,hc,hd,he,lM,lN,lO,lP,lQ,lR int64
var lS,lT,lU,lV,lW,lX,lY,lZ,l4,l5,l6,l7,l8,l9,ma,mb int64
var mc,md,me,mf,mg,mh,mi,mj,mk,ml,mm,mn,mo,mp,mq,mr int64
var ms,mt,mu,mv,mw,mx,my,mz,mA,mB,mC,mD,mE,mF,mG,mH int64
var mI,mJ,mK,mL,mM,D,hf,hg,hh,hi,hj,hk,hl,hm,mN,hn int64
var mO,mP,mQ,mR,mS,mT,mU,mV,mW,mX,mY,E,ho,hp,hq,hr int64
var hs,ht,hu,x,mZ,m0,m1,m2,m3,m4,m5,m6,hv,hw,hx,hy int64
var hz,hA,hB,m7,m8,m9,na,nb,nc,nd,ne,bp,nf,ng,nh,ni int64
var nj,nk,nl,nm,nn,no,np,nq,nr,ns,y,nt,nu,nv,nw,nx int64
var ny,nz,nA,hC,hD,hE,hF,hG,hH,hI,hJ,hK int64
var nB,nC,nD,nE,hL,hM,hN,hO,hP,hQ,hR,hS,hT,hU,hV,hW float32
var nF,nG,nH,nI,nJ,nK,nL,hX,hY,nM,nN,nO,nP,nQ,nR,nS float32
var nT,nU,nV,nW,nX,nY,nZ,n0,n1,n2,n3,n4,n5,hZ,h0,h1 float32
var h2,h3,h4,n6,n7,n8,n9,h5,h6,h7,h8,h9,ia,oa,ob,oc float32
var od,ib,ic,id,ie,ig,ih float32
var cH,ii,ij,cI,cJ,ik,il,im,aD,bq,in,io,ip,iq,ir,is float64
var it,iu,iv,iw,ix,iy,iz,aE,aF,iA,iB,br,F,iC,iD,iE float64
var iF,G,iG,iH,iI,iJ,iK,iL,iM,iN,iO,iP,iQ,iR,iS,iT float64
var iU,cK,cL,iV,cM,iW float64
_,_,_,_,_,_,_,_,_=i2,kg,kw,ky,k4,lx,lz,lF,lH
l=0
iX=m.G0
iY=m.G4
if iX-iY<65536{goto P
}
iZ=m.G0
b=iZ-112
m.G0=b
if l3<=0{goto h
}
g7= *_i64(a,uint32(l2))
i0=base.I32_rem_u_s(base.I32_wrap_i64(g7),int32(97))
cN= *_i32(a,uint32(l0+i0<<2)+112)
if cN==0{goto h
}
ah=cN
Q:lL= *_i64(a,uint32(ah)+8)
if g7!=lL{goto R
}
i1= *_i32(a,uint32(ah))
i2=Fn24232(m,l0,i1)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
if l1!=0{goto S
}
T: *_i32(a,uint32(ah))=l1
h:bs= *_i32(a,uint32(l1)+24)
i5=int32(*_u8(a,uint32(bs)+2))
i6=int32(*_u8(a,uint32(bs)+3))
aG=i5<<8|i6
i7= *_i32(a,uint32(l0)+16)
cP=int32(*_u8(a,uint32(l0)+23))
cQ=base.I32_div_s(i7-4,cP)
if aG<cQ{goto U
}
V:if aG==cQ{goto W
}
lj=m.G0
cw=lj-48
gp= *_i32(a,uint32(l1))
if gp==0{goto l
}
gq=12
bf=l2+gq
bg=cw+gq
cx=l1
cy=gp
cA=1
gr=cx
ay=cy
cz=cA
X:cB= *_i32(a,uint32(ay)+24)
lk=int32(*_u8(a,uint32(cB)+2))
ll=int32(*_u8(a,uint32(cB)+3))
gs=lk<<8|ll
if gs==0{goto m
}
y= *_i64(a,uint32(gr)+8)
lm=int32(*_u8(a,uint32(l0)+23))
p=cB
gt=gs
Y:nt=int64(*_u8(a,uint32(p+11)))
nu=int64(*_u8(a,uint32(p+5)))
gu=p+4
nv=int64(*_u8(a,uint32(gu)))
nw=int64(*_u8(a,uint32(p+6)))
nx=int64(*_u8(a,uint32(p+7)))
ny=int64(*_u8(a,uint32(p+8)))
nz=int64(*_u8(a,uint32(p+9)))
nA=int64(*_u8(a,uint32(p+10)))
if y!=nt+(nu<<48|nv<<56|nw<<40|nx<<32|ny<<24|nz<<16|nA<<8){goto Z
}
P=int32(*_u8(a,uint32(l0)+21))
gw=0
bh=gw
gx=gw
aa:gy=bh+cw
ag=8
gz=p+bh
gA=12
cC= *_i32(a,uint32(gz+gA))
cD=16
gB= -16711936
*_i32(a,uint32(gy+ag))=int32(uint32((cC^base.I32_rotr(cC,cD))&gB)>>(uint(ag)%32))^base.I32_rotr(cC,ag)
cE= *_i32(a,uint32(gz+cD))
*_i32(a,uint32(gy+gA))=int32(uint32((cE^base.I32_rotr(cE,cD))&gB)>>(uint(ag)%32))^base.I32_rotr(cE,ag)
gC=gx+2
if uint32(gC)<uint32(P){bh=bh+ag
gx=gC
goto aa
}
gD=int32(*_u8(a,uint32(l0)+22))
if gD!=1{goto ab
}
if P==0{goto c
}
bi=bf
bj=bg
gE=0
ac:gF=4
ln= *_i32(a,uint32(bi-gF))
lo= *_i32(a,uint32(bj-gF))
if ln<lo{goto d
}
lp= *_i32(a,uint32(bi))
lq= *_i32(a,uint32(bj))
if lq<lp{goto d
}
gG=8
gH=gE+2
if uint32(gH)<uint32(P){bi=bi+gG
bj=bj+gG
gE=gH
goto ac
}
c:g6= *_i32(a,uint32(ay))
if g6==0{goto l
}
if base.B2i32(cz==100)==0{cx=ay
cy=g6
cA=cz+1
gr=cx
ay=cy
cz=cA
goto X
}
m:cG=267
ad:if cG!=0{aB=b
aC=cG
goto e
}
hJ= *_i64(a,uint32(l1)+8)
hK= *_i64(a,uint32(l2))
if l3==0{goto ae
}
lv=Fn24256(m,l0,hK,hJ)
a=m.M
lw=m.ExcPending
if lw!=0{goto a
}
aB=b
aC=lv
e:m.G0=aB+112
return aC
P:base.Wasm_trap_unreachable()
for{}
R:cO= *_i32(a,uint32(ah)+28)
if cO!=0{ah=cO
goto Q
}
goto h
a:return 0
S:i4= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=i4+1
goto T
b:lx=Fn24232(m,l0,j)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
lz=Fn24232(m,l0,k)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
if i!=0{aB=f
aC=g
goto e
}
lB= *(*int32)(unsafe.Add(a,_consts[32]))
if lB!=0{goto af
}
ag:lJ= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[lJ].(func(*base.Module,int32))(m,h)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
aB=f
aC=g
goto e
n:i=1
f=b
g=ai
h=0
j=l
k=l
goto b
U:cR=bs+cP*aG
C= *_i64(a,uint32(l2))
g8=56
g9=65280
ha=40
hb=16711680
hc=24
hd=4278190080
he=8
*_i64(a,uint32(cR+4))=C<<(uint(g8)%64)|C&g9<<(uint(ha)%64)|(C&hb<<(uint(hc)%64)|C&hd<<(uint(he)%64))|(int64(uint64(C)>>(uint(he)%64))&hd|int64(uint64(C)>>(uint(hc)%64))&hb|(int64(uint64(C)>>(uint(ha)%64))&g9|int64(uint64(C)>>(uint(g8)%64))))
i8=int32(*_u8(a,uint32(l0)+21))
if i8!=0{goto ah
}
ai:ja= *_i32(a,uint32(l1)+24)
cW=1
cX=aG+cW
cY=8
jb=cX<<(uint(cY)%32)|int32(uint32(cX&65280)>>(uint(cY)%32))
*_u16(a,uint32(ja)+2)=uint16(jb)
*_i32(a,uint32(l1)+20)=cW
goto V
ah:bt=cR+12
bu=l2+8
cS=0
aj:bv= *_i32(a,uint32(bu))
cT=8
*_i32(a,uint32(bt))=int32(uint32((bv^base.I32_rotr(bv,int32(16)))&-16711936)>>(uint(cT)%32))^base.I32_rotr(bv,cT)
cU=4
cV=cS+1
i9=int32(*_u8(a,uint32(l0)+21))
if uint32(cV)<uint32(i9){bt=bt+cU
bu=bu+cU
cS=cV
goto aj
}
goto ai
W:cZ= *_i32(a,uint32(l1)+24)
jc=int32(*_u8(a,uint32(cZ)+2))
jd=int32(*_u8(a,uint32(cZ)+3))
ai=7
je=Fn22857(m)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
if je!=0{goto n
}
q=jc<<8|jd
v=q+1
c=Fn22859(m,base.I64_extend_i32_u(v*52))
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
if c==0{goto n
}
bw=v<<2
if bw!=0{goto ak
}
al:if q!=0{goto am
}
an:jk= *_i32(a,uint32(l0)+16)
c6=jk-2
if c6!=0{goto ao
}
ap: *_i32(a,uint32(l1)+20)=1
R=c+q*48
lU= *_i64(a,uint32(l2)+40)
*_i64(a,uint32(R)+40)=lU
lV= *_i64(a,uint32(l2)+32)
*_i64(a,uint32(R)+32)=lV
lW= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(R)+24)=lW
lX= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(R)+16)=lX
lY= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(R)+8)=lY
lZ= *_i64(a,uint32(l2))
*_i64(a,uint32(R))=lZ
l4= *_i64(a,uint32(l1)+8)
if l4==1{goto aq
}
jD= *_i32(a,uint32(l0)+16)
aK= *_i32(a,uint32(l1))
jE=Fn22857(m)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
if jE!=0{bD=l
goto o
}
J=Fn22859(m,base.I64_extend_i32_u(jD+32))
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
if J==0{bD=l
goto o
}
jH= *_i32(a,uint32(l0)+16)
dd=jH+32
if dd!=0{goto ar
}
as: *_i32(a,uint32(J)+24)=J+32
*_i64(a,uint32(J)+16)=4294967297
*_i32(a,uint32(J))=aK
jI= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=jI+1
if aK!=0{goto at
}
au:bD=J
o:jK= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=jK+1
e=bD
d=l1
av:aj=0
if d==aj{i=aj
f=b
g=ai
h=c
j=e
k=d
goto b
}
if e==0{i=aj
f=b
g=ai
h=c
j=e
k=d
goto b
}
de= *_i32(a,uint32(l0)+16)
if de!=0{goto aw
}
ax:df= *_i32(a,uint32(l0)+16)
if df!=0{goto ay
}
az:jN=int32(*_u8(a,uint32(l0)+20))
jO=Fn22857(m)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
if jO!=0{i=aj
f=b
g=ai
h=c
j=e
k=d
goto b
}
bE=(jN+1)*(bw+4)
r=Fn22859(m,base.I64_extend_i32_u(bE))
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
if r==0{i=aj
f=b
g=ai
h=c
j=e
k=d
goto b
}
dg=int32(*_u8(a,uint32(l0)+20))
if bE!=0{goto aA
}
aB:dh=int32(*_u8(a,uint32(l0)+20))
if dh==0{ab=l
bZ=l
goto p
}
bF=2
aL=r+dg<<(uint(bF)%32)+dg*v<<(uint(bF)%32)
bG=q+1
di=bG&7
K=0
aM=r
dj=dh
aC:bH=2
bI=dj<<(uint(bH)%32)
S=r+bI+K*v<<(uint(bH)%32)
*_i32(a,uint32(r+K<<(uint(bH)%32)))=S
dk=0
if 7<=uint32(q){goto aD
}
bK=dk
aE:bL=bK
bM=aM+(bI+bK<<2)
dn=di
aF: *_i32(a,uint32(bM))=bL
do=1
dp=dn-do
if dp!=0{bL=bL+do
bM=bM+4
dn=dp
goto aF
}
aG:jR=m.G0
jS=m.G4
if jR-jS<65536{goto aH
}
jT=m.G0
m.G0=jT-32
if 2<=v{goto aI
}
aJ:jZ=m.G0
m.G0=jZ+32
dF=K+1
al=int32(*_u8(a,uint32(l0)+20))
if uint32(dF)<uint32(al){K=dF
aM=aM+bG<<(uint(bF)%32)
dj=al
goto aC
}
if al==0{ab=l
bZ=l
goto p
}
aP=c+12
j0= *_i32(a,uint32(l0)+16)
j1=int32(*_u8(a,uint32(l0)+23))
dG=base.I32_div_s(j0-4,j1)
bR=base.I32_div_s(dG,int32(3))
j2=base.I32_div_s(dG,int32(-3))
dH=j2+v
dI=b+76
dJ=b+28
dK=b+72
dL=b+24
aQ=al-2
am=l
dM=l
dN=l
cJ=float64(0)
aK:ik=float64(0)
dO=0
if bR<=dH{goto aL
}
cM=ik
eF=dO
aM:bW=base.B2i32(am==0)|base.F64_lt(cM,cJ)
if bW!=0{goto aN
}
bX=dN
aO:if bW!=0{goto aP
}
bY=dM
aQ:if bW!=0{goto aR
}
iW=cJ
aS:eG=am+1
if eG!=al{am=eG
dM=bY
dN=bX
cJ=iW
goto aK
}
ab=bY
bZ=bX
p:eH=2
eI=r+bZ<<(uint(eH)%32)
eJ= *_i32(a,uint32(eI))
ke= *_i32(a,uint32(eJ))
eK=48
ac=c+ke*eK
mB= *_i64(a,uint32(ac))
*_i64(a,uint32(b)+64)=mB
mC= *_i64(a,uint32(ac)+8)
*_i64(a,uint32(b)+72)=mC
mD= *_i64(a,uint32(ac)+16)
*_i64(a,uint32(b)+80)=mD
mE= *_i64(a,uint32(ac)+24)
*_i64(a,uint32(b)+88)=mE
mF= *_i64(a,uint32(ac)+32)
*_i64(a,uint32(b)+96)=mF
mG= *_i64(a,uint32(ac)+40)
*_i64(a,uint32(b)+104)=mG
kf= *_i32(a,uint32(eJ+ab<<(uint(eH)%32)))
ad=c+kf*eK
mH= *_i64(a,uint32(ad))
*_i64(a,uint32(b)+16)=mH
mI= *_i64(a,uint32(ad)+8)
*_i64(a,uint32(b)+24)=mI
mJ= *_i64(a,uint32(ad)+16)
*_i64(a,uint32(b)+32)=mJ
mK= *_i64(a,uint32(ad)+24)
*_i64(a,uint32(b)+40)=mK
mL= *_i64(a,uint32(ad)+32)
*_i64(a,uint32(b)+48)=mL
mM= *_i64(a,uint32(ad)+40)
*_i64(a,uint32(b)+56)=mM
eL=c+12
N=0
aT:kg=base.B2i32(N<ab)
if N<ab{goto aU
}
a1=e
aV:kh= *_i32(a,uint32(eI))
ki= *_i32(a,uint32(kh+N<<2))
b0=ki*48
eM=c+b0
b1= *_i32(a,uint32(a1)+24)
kj=int32(*_u8(a,uint32(b1)+2))
kk=int32(*_u8(a,uint32(b1)+3))
b2=kj<<8|kk
kl= *_i32(a,uint32(l0)+16)
eN=int32(*_u8(a,uint32(l0)+23))
km=base.I32_div_s(kl-4,eN)
if b2<km{goto aW
}
aX:if N<ab{goto aY
}
b6=b+16
aZ:eW=int32(*_u8(a,uint32(l0)+21))
kr=int32(*_u8(a,uint32(l0)+22))
if kr!=0{goto a0
}
at=b6+12
a3=b0+eL
e8=0
a1:hZ= *_f32(a,uint32(at))
h0= *_f32(a,uint32(a3))
if base.F32_gt(hZ,h0)!=0{goto a2
}
h1=h0
a3: *_f32(a,uint32(at))=h1
e9=4
fa=at-e9
h2= *_f32(a,uint32(fa))
h3= *_f32(a,uint32(a3-e9))
if base.F32_lt(h2,h3)!=0{goto a4
}
h4=h3
a5: *_f32(a,uint32(fa))=h4
fb=8
fc=e8+2
if uint32(fc)<uint32(eW){at=at+fb
a3=a3+fb
e8=fc
goto a1
}
a6:if N!=q{N=N+1
goto aT
}
n=0
ks= *(*int32)(unsafe.Add(a,_consts[32]))
if ks!=0{goto a7
}
a8:kA= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[kA].(func(*base.Module,int32))(m,r)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
fd=Fn24249(m,l0,e)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
if fd!=0{i=n
f=b
g=fd
h=c
j=e
k=d
goto b
}
hm= *_i64(a,uint32(d)+8)
if hm==0{goto a9
}
hn=hm
ba: *_i64(a,uint32(b)+64)=hn
mO= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+16)=mO
au= *_i32(a,uint32(d))
mP= *_i64(a,uint32(l1)+8)
if mP==1{goto bb
}
fh= *_i32(a,uint32(d))
if fh==0{goto bc
}
b7= *_i32(a,uint32(fh)+24)
kF=int32(*_u8(a,uint32(b7)+2))
kG=int32(*_u8(a,uint32(b7)+3))
fi=kF<<8|kG
if fi!=0{goto bd
}
be:b9=267
bf:if b9!=0{i=n
f=b
g=b9
h=c
j=e
k=d
goto b
}
kI= *_i32(a,uint32(au)+24)
kJ=int32(*_u8(a,uint32(l0)+23))
kK= *_i32(a,uint32(b)+12)
fl=kI+kJ*kK
fm=b- -64
E= *_i64(a,uint32(fm))
ho=56
hp=65280
hq=40
hr=16711680
hs=24
ht=4278190080
hu=8
*_i64(a,uint32(fl+4))=E<<(uint(ho)%64)|E&hp<<(uint(hq)%64)|(E&hr<<(uint(hs)%64)|E&ht<<(uint(hu)%64))|(int64(uint64(E)>>(uint(hu)%64))&ht|int64(uint64(E)>>(uint(hs)%64))&hr|(int64(uint64(E)>>(uint(hq)%64))&hp|int64(uint64(E)>>(uint(ho)%64))))
kL=int32(*_u8(a,uint32(l0)+21))
if kL!=0{goto bg
}
bh: *_i32(a,uint32(au)+20)=1
kN=m.G0
cd=kN-48
fr= *_i32(a,uint32(au))
if fr==0{goto q
}
fs=12
a4=b- -64+fs
a5=cd+fs
ce=au
cf=fr
ch=1
ft=ce
av=cf
cg=ch
bi:ci= *_i32(a,uint32(av)+24)
kO=int32(*_u8(a,uint32(ci)+2))
kP=int32(*_u8(a,uint32(ci)+3))
fu=kO<<8|kP
if fu==0{goto r
}
x= *_i64(a,uint32(ft)+8)
kQ=int32(*_u8(a,uint32(l0)+23))
o=ci
fv=fu
bj:mZ=int64(*_u8(a,uint32(o+11)))
m0=int64(*_u8(a,uint32(o+5)))
fw=o+4
m1=int64(*_u8(a,uint32(fw)))
m2=int64(*_u8(a,uint32(o+6)))
m3=int64(*_u8(a,uint32(o+7)))
m4=int64(*_u8(a,uint32(o+8)))
m5=int64(*_u8(a,uint32(o+9)))
m6=int64(*_u8(a,uint32(o+10)))
if x!=mZ+(m0<<48|m1<<56|m2<<40|m3<<32|m4<<24|m5<<16|m6<<8){goto bk
}
O=int32(*_u8(a,uint32(l0)+21))
fy=0
a6=fy
fz=fy
bl:fA=a6+cd
ae=8
fB=o+a6
fC=12
cj= *_i32(a,uint32(fB+fC))
ck=16
fD= -16711936
*_i32(a,uint32(fA+ae))=int32(uint32((cj^base.I32_rotr(cj,ck))&fD)>>(uint(ae)%32))^base.I32_rotr(cj,ae)
cl= *_i32(a,uint32(fB+ck))
*_i32(a,uint32(fA+fC))=int32(uint32((cl^base.I32_rotr(cl,ck))&fD)>>(uint(ae)%32))^base.I32_rotr(cl,ae)
fE=fz+2
if uint32(fE)<uint32(O){a6=a6+ae
fz=fE
goto bl
}
fF=int32(*_u8(a,uint32(l0)+22))
if fF!=1{goto bm
}
if O==0{goto f
}
a7=a4
a8=a5
fG=0
bn:fH=4
kR= *_i32(a,uint32(a7-fH))
kS= *_i32(a,uint32(a8-fH))
if kR<kS{goto g
}
kT= *_i32(a,uint32(a7))
kU= *_i32(a,uint32(a8))
if kU<kT{goto g
}
fI=8
fJ=fG+2
if uint32(fJ)<uint32(O){a7=a7+fI
a8=a8+fI
fG=fJ
goto bn
}
f:f8= *_i32(a,uint32(av))
if f8==0{goto q
}
if base.B2i32(cg==100)==0{ce=av
cf=f8
ch=cg+1
ft=ce
av=cf
cg=ch
goto bi
}
r:cn=267
bo:if cn!=0{i=n
f=b
g=cn
h=c
j=e
k=d
goto b
}
f9=l3+1
bp:kX= *_i32(a,uint32(e))
ga=Fn24242(m,l0,kX,b+16,f9)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
if ga!=0{i=n
f=b
g=ga
h=c
j=e
k=d
goto b
}
co= *_i32(a,uint32(e)+24)
kZ=int32(*_u8(a,uint32(co)+2))
k0=int32(*_u8(a,uint32(co)+3))
if kZ<<8|k0!=0{goto bq
}
nj= *_i64(a,uint32(l1)+8)
if nj!=1{goto s
}
br:gk= *_i32(a,uint32(d)+24)
la=int32(*_u8(a,uint32(gk)+2))
lb=int32(*_u8(a,uint32(gk)+3))
if la<<8|lb==0{goto bs
}
cv=0
bt:lc= *_i32(a,uint32(d)+24)
ld=int32(*_u8(a,uint32(l0)+23))
B=lc+cv*ld
nk=int64(*_u8(a,uint32(B+5)))
nl=int64(*_u8(a,uint32(B+4)))
nm=int64(*_u8(a,uint32(B+6)))
nn=int64(*_u8(a,uint32(B+7)))
no=int64(*_u8(a,uint32(B+8)))
np=int64(*_u8(a,uint32(B+9)))
nq=int64(*_u8(a,uint32(B+10)))
nr=int64(*_u8(a,uint32(B+11)))
gl=Fn24258(m,l0,nk<<48|nl<<56|nm<<40|nn<<32|no<<24|np<<16|nq<<8+nr,d,l3)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
if gl!=0{i=n
f=b
g=gl
h=c
j=e
k=d
goto b
}
gm=cv+1
gn= *_i32(a,uint32(d)+24)
lf=int32(*_u8(a,uint32(gn)+2))
lg=int32(*_u8(a,uint32(gn)+3))
if uint32(gm)<uint32(lf<<8|lg){cv=gm
goto bt
}
i=n
f=b
g=0
h=c
j=e
k=d
goto b
ak:base.MemoryFill(m,c+v*48,int32(0),bw)
goto al
am:aH=l
bx=c+12
bu:jh= *_i32(a,uint32(l1)+24)
ji=int32(*_u8(a,uint32(l0)+23))
w=jh+aH*ji
lM=int64(*_u8(a,uint32(w+5)))
lN=int64(*_u8(a,uint32(w+4)))
lO=int64(*_u8(a,uint32(w+6)))
lP=int64(*_u8(a,uint32(w+7)))
lQ=int64(*_u8(a,uint32(w+8)))
lR=int64(*_u8(a,uint32(w+9)))
lS=int64(*_u8(a,uint32(w+10)))
lT=int64(*_u8(a,uint32(w+11)))
*_i64(a,uint32(c+aH*48))=lM<<48|lN<<56|lO<<40|lP<<32|lQ<<24|lR<<16|lS<<8+lT
aI=w+12
aJ=bx
c0=0
bv:c1=4
by= *_i32(a,uint32(aI))
c2=16
c3= -16711936
Q=8
*_i32(a,uint32(aJ-c1))=int32(uint32((by^base.I32_rotr(by,c2))&c3)>>(uint(Q)%32))^base.I32_rotr(by,Q)
bz= *_i32(a,uint32(aI+c1))
*_i32(a,uint32(aJ))=int32(uint32((bz^base.I32_rotr(bz,c2))&c3)>>(uint(Q)%32))^base.I32_rotr(bz,Q)
c4=c0+2
jj=int32(*_u8(a,uint32(l0)+21))
if uint32(c4)<uint32(jj){aI=aI+Q
aJ=aJ+Q
c0=c4
goto bv
}
c5=aH+1
if c5!=q{aH=c5
bx=bx+48
goto bu
}
goto an
ao:jl= *_i32(a,uint32(l1)+24)
base.MemoryFill(m,jl+2,int32(0),c6)
goto ap
aq:jm= *_i32(a,uint32(l0)+16)
jn=Fn22857(m)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
if jn!=0{bA=l
goto t
}
H=Fn22859(m,base.I64_extend_i32_u(jm+32))
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
if H==0{bA=l
goto t
}
jq= *_i32(a,uint32(l0)+16)
c7=jq+32
if c7!=0{goto bw
}
bx: *_i64(a,uint32(H)+16)=4294967297
*_i32(a,uint32(H)+24)=H+32
*_i32(a,uint32(H))=l1
jr= *_i32(a,uint32(l0)+60)
c8=1
*_i32(a,uint32(l0)+60)=jr+c8
js= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=js+c8
bA=H
t:jt= *_i32(a,uint32(l0)+16)
ju=Fn22857(m)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
if ju!=0{bB=l
goto u
}
I=Fn22859(m,base.I64_extend_i32_u(jt+32))
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
if I==0{bB=l
goto u
}
jx= *_i32(a,uint32(l0)+16)
c9=jx+32
if c9!=0{goto by
}
bz: *_i64(a,uint32(I)+16)=4294967297
*_i32(a,uint32(I)+24)=I+32
*_i32(a,uint32(I))=l1
jy= *_i32(a,uint32(l0)+60)
da=1
*_i32(a,uint32(l0)+60)=jy+da
jz= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=jz+da
bB=I
u:db=1
*_i32(a,uint32(l1)+20)=db
jA= *_i32(a,uint32(l0)+28)
bC=jA+db
*_i32(a,uint32(l0)+28)=bC
jB= *_i32(a,uint32(l1)+24)
dc=8
jC=bC<<(uint(dc)%32)|int32(uint32(bC&65280)>>(uint(dc)%32))
*_u16(a,uint32(jB))=uint16(jC)
e=bA
d=bB
goto av
bw:base.MemoryFill(m,H,int32(0),c7)
goto bx
by:base.MemoryFill(m,I,int32(0),c9)
goto bz
ar:base.MemoryFill(m,J,int32(0),dd)
goto as
at:jJ= *_i32(a,uint32(aK)+16)
*_i32(a,uint32(aK)+16)=jJ+1
goto au
aw:jL= *_i32(a,uint32(d)+24)
base.MemoryFill(m,jL,int32(0),de)
goto ax
ay:jM= *_i32(a,uint32(e)+24)
base.MemoryFill(m,jM,int32(0),df)
goto az
aA:base.MemoryFill(m,r,int32(0),bE)
goto aB
aD:s=dk
t=bI+aM
bA: *_i32(a,uint32(t))=s
*_i32(a,uint32(t+28))=s+7
*_i32(a,uint32(t+24))=s+6
*_i32(a,uint32(t+20))=s+5
dl=4
*_i32(a,uint32(t+16))=s+dl
*_i32(a,uint32(t+12))=s+3
dm=8
*_i32(a,uint32(t+dm))=s+2
*_i32(a,uint32(t+dl))=s+1
bJ=s+dm
if bJ!=bG&131064{s=bJ
t=t+32
goto bA
}
if di==0{goto aG
}
bK=bJ
goto aE
aH:base.Wasm_trap_unreachable()
for{}
aI:ak=int32(uint32(v)>>1)
Fn24254(m,l0,S,ak,K,c,aL)
a=m.M
bN=ak<<2
dq=S+bN
bO=v-ak
Fn24254(m,l0,dq,bO,K,c,aL)
a=m.M
if bN!=0{goto bB
}
bC:dr=K<<3
ds=0
jU=int32(*_u8(a,uint32(l0)+22))
T=ds
U=ds
v:dt=2
bP=U<<(uint(dt)%32)
du= *_i32(a,uint32(dq+bP))
dv=48
dw=c+du*dv+dr
dx=12
dy=dw+dx
dz=8
dA=dw+dz
bQ=T<<(uint(dt)%32)
dB= *_i32(a,uint32(aL+bQ))
dC=c+dB*dv+dr
dD=dC+dx
dE=dC+dz
if jU==0{goto bD
}
jV= *_i32(a,uint32(dy))
jW= *_i32(a,uint32(dD))
jX= *_i32(a,uint32(dE))
jY= *_i32(a,uint32(dA))
cH=base.F64_convert_i32_s(jX)
ii=base.F64_convert_i32_s(jV)
ij=base.F64_convert_i32_s(jW)
cI=base.F64_convert_i32_s(jY)
bE:if T==ak{goto i
}
if U==bO{goto w
}
if base.F64_lt(cH,cI)!=0{goto w
}
if base.F64_ne(cH,cI)!=0{goto i
}
if base.F64_gt(ii,ij)==0{goto i
}
w: *_i32(a,uint32(S+bQ+bP))=dB
aN=T+1
aO=U
bF:if aN<ak{T=aN
U=aO
goto v
}
if aO<bO{T=aN
U=aO
goto v
}
goto aJ
bB:base.MemoryCopy(m,aL,S,bN)
goto bC
bD:nB= *_f32(a,uint32(dy))
nC= *_f32(a,uint32(dD))
nD= *_f32(a,uint32(dE))
nE= *_f32(a,uint32(dA))
cH=base.F64_promote_f32(nD)
ii=base.F64_promote_f32(nB)
ij=base.F64_promote_f32(nC)
cI=base.F64_promote_f32(nE)
goto bE
i: *_i32(a,uint32(S+bQ+bP))=du
aN=T
aO=U+1
goto bF
aL:aR=2
bS= *_i32(a,uint32(r+am<<(uint(aR)%32)))
j3= *_i32(a,uint32(bS+q<<(uint(aR)%32)))
dP=48
V=c+j3*dP
z=int32(*_u8(a,uint32(l0)+21))
dQ=z+aR
j4= *_i32(a,uint32(bS))
W=c+j4*dP
dR=z<<(uint(aR)%32)
il=float64(0)
L=int32(*_u8(a,uint32(l0)+22))
X=bR
bT=L
im=ik
aD=il
bU=dO
bq=il
bG:l5= *_i64(a,uint32(W))
*_i64(a,uint32(b)+64)=l5
l6= *_i64(a,uint32(W)+8)
*_i64(a,uint32(b)+72)=l6
l7= *_i64(a,uint32(W)+16)
*_i64(a,uint32(b)+80)=l7
l8= *_i64(a,uint32(W)+24)
*_i64(a,uint32(b)+88)=l8
l9= *_i64(a,uint32(W)+32)
*_i64(a,uint32(b)+96)=l9
ma= *_i64(a,uint32(W)+40)
*_i64(a,uint32(b)+104)=ma
mb= *_i64(a,uint32(V))
*_i64(a,uint32(b)+16)=mb
mc= *_i64(a,uint32(V)+8)
*_i64(a,uint32(b)+24)=mc
md= *_i64(a,uint32(V)+16)
*_i64(a,uint32(b)+32)=md
me= *_i64(a,uint32(V)+24)
*_i64(a,uint32(b)+40)=me
mf= *_i64(a,uint32(V)+32)
*_i64(a,uint32(b)+48)=mf
mg= *_i64(a,uint32(V)+40)
*_i64(a,uint32(b)+56)=mg
if 2<=uint32(q){goto bH
}
er=bT
bI:Y=b- -64+dR
es=dQ
in=float64(0)
bJ:if L==0{goto bK
}
j5= *_i32(a,uint32(Y+4))
j6= *_i32(a,uint32(Y))
io=base.F64_convert_i32_s(j5)
ip=base.F64_convert_i32_s(j6)
bL:iq=base.F64_add(in,base.F64_sub(io,ip))
et=es-2
if 3<uint32(et){Y=Y-8
es=et
in=iq
goto bJ
}
Z=dR+(b+16)
eu=dQ
ir=float64(0)
bM:if L==0{goto bN
}
j7= *_i32(a,uint32(Z))
j8= *_i32(a,uint32(Z+4))
is=base.F64_convert_i32_s(j7)
it=base.F64_convert_i32_s(j8)
bO:iu=base.F64_add(ir,base.F64_sub(it,is))
ev=eu-2
if 3<uint32(ev){Z=Z-8
eu=ev
ir=iu
goto bM
}
if z!=0{goto bP
}
br=float64(1)
bQ:if L==0{goto bR
}
G=float64(1)
switch aQ{case 0:iI=G
goto x
case 1:iH=G
goto y
case 2:iG=G
goto z
case 3:goto bS
default:iJ=G
}
bT:mp=int64(*_i32(a,uint32(b)+76))
mq=int64(*_i32(a,uint32(b)+72))
switch aQ{case 0:iQ=G
goto A
case 1:iP=G
goto B
case 2:iO=G
goto C
case 3:goto bU
default:iR=G
}
bV:mz=int64(*_i32(a,uint32(b)+28))
mA=int64(*_i32(a,uint32(b)+24))
iS=base.F64_mul(iJ,base.F64_convert_i64_s(mp-mq))
iT=base.F64_mul(iR,base.F64_convert_i64_s(mz-mA))
bW:iU=base.F64_add(iS,iT)
if X==bR{goto D
}
if base.F64_lt(br,aD)!=0{goto D
}
if base.F64_ne(br,aD)!=0{cK=aD
a0=bU
cL=bq
goto E
}
if base.F64_lt(iU,bq)==0{cK=aD
a0=bU
cL=bq
goto E
}
D:cK=br
a0=X
cL=iU
E:iV=base.F64_add(base.F64_add(im,iq),iu)
if X!=dH{X=X+1
bT=er
im=iV
aD=cK
bU=a0
bq=cL
goto bG
}
cM=iV
eF=a0
goto aM
bH:aS=1
bV=bT
bX:aT= *_i32(a,uint32(bS+aS<<2))
if aS<X{goto bY
}
if bV&255!=0{goto bZ
}
ek=0
aq=dJ
aX=aP+aT*48
el=ek
b0:hR= *_f32(a,uint32(aq))
hS= *_f32(a,uint32(aX))
if base.F32_gt(hR,hS)!=0{goto b1
}
hT=hS
b2: *_f32(a,uint32(aq))=hT
em=4
en=aq-em
hU= *_f32(a,uint32(en))
hV= *_f32(a,uint32(aX-em))
if base.F32_lt(hU,hV)!=0{goto b3
}
hW=hV
b4: *_f32(a,uint32(en))=hW
eo=8
ep=el+2
if uint32(ep)<uint32(z){aq=aq+eo
aX=aX+eo
el=ep
goto b0
}
ar=ek
j:eq=aS+1
if eq!=q{aS=eq
bV=ar
goto bX
}
er=ar
goto bI
bY:if L!=0{goto b5
}
d3=0
ao=dI
aV=aP+aT*48
d4=d3
b6:hL= *_f32(a,uint32(ao))
hM= *_f32(a,uint32(aV))
if base.F32_gt(hL,hM)!=0{goto b7
}
hN=hM
b8: *_f32(a,uint32(ao))=hN
d5=4
d6=ao-d5
hO= *_f32(a,uint32(d6))
hP= *_f32(a,uint32(aV-d5))
if base.F32_lt(hO,hP)!=0{goto b9
}
hQ=hP
ca: *_f32(a,uint32(d6))=hQ
d7=8
d8=d4+2
if uint32(d8)<uint32(z){ao=ao+d7
aV=aV+d7
d4=d8
goto b6
}
ar=d3
goto j
b5:an=dI
aU=aP+aT*48
dS=0
cb:dT= *_i32(a,uint32(an))
dU= *_i32(a,uint32(aU))
if dU<dT{goto cc
}
dV=dU
cd: *_i32(a,uint32(an))=dV
dW=4
dX=an-dW
dY= *_i32(a,uint32(dX))
dZ= *_i32(a,uint32(aU-dW))
if dY<dZ{goto ce
}
d0=dZ
cf: *_i32(a,uint32(dX))=d0
d1=8
d2=dS+2
if uint32(d2)<uint32(z){an=an+d1
aU=aU+d1
dS=d2
goto cb
}
ar=L
goto j
cc:dV=dT
goto cd
ce:d0=dY
goto cf
b7:hN=hL
goto b8
b9:hQ=hO
goto ca
bZ:ap=dJ
aW=aP+aT*48
d9=0
cg:ea= *_i32(a,uint32(ap))
eb= *_i32(a,uint32(aW))
if eb<ea{goto ch
}
ec=eb
ci: *_i32(a,uint32(ap))=ec
ed=4
ee=ap-ed
ef= *_i32(a,uint32(ee))
eg= *_i32(a,uint32(aW-ed))
if ef<eg{goto cj
}
eh=eg
ck: *_i32(a,uint32(ee))=eh
ei=8
ej=d9+2
if uint32(ej)<uint32(z){ap=ap+ei
aW=aW+ei
d9=ej
goto cg
}
ar=bV
goto j
ch:ec=ea
goto ci
cj:eh=ef
goto ck
b1:hT=hR
goto b2
b3:hW=hU
goto b4
bK:nF= *_f32(a,uint32(Y+4))
nG= *_f32(a,uint32(Y))
io=base.F64_promote_f32(nF)
ip=base.F64_promote_f32(nG)
goto bL
bN:nH= *_f32(a,uint32(Z))
nI= *_f32(a,uint32(Z+4))
is=base.F64_promote_f32(nH)
it=base.F64_promote_f32(nI)
goto bO
bP:ew=0
aa=ew
ex=ew
iv=float64(1)
cl:aY=b- -64+aa
aZ=b+16+aa
if L==0{goto cm
}
eB=8
j9= *_i32(a,uint32(aY+eB))
ka= *_i32(a,uint32(aZ+eB))
if ka<j9{goto cn
}
eC=dL
co:kb= *_i32(a,uint32(eC+aa))
ix=base.F64_convert_i32_s(kb)
eD=12
kc= *_i32(a,uint32(aY+eD))
iy=base.F64_convert_i32_s(kc)
kd= *_i32(a,uint32(aZ+eD))
iz=base.F64_convert_i32_s(kd)
if base.F64_lt(iy,iz)==0{aE=iz
aF=ix
goto k
}
aE=iy
aF=ix
k:if base.F64_lt(aE,aF)!=0{goto cp
}
iA=base.F64_mul(iv,base.F64_sub(aE,aF))
eE=ex+2
if uint32(eE)<uint32(z){aa=aa+8
ex=eE
iv=iA
goto cl
}
iB=iA
cq:br=base.F64_add(iB,float64(0))
goto bQ
cr:aE=base.F64_promote_f32(hY)
aF=iw
goto k
cm:ey=8
nJ= *_f32(a,uint32(aY+ey))
nK= *_f32(a,uint32(aZ+ey))
if base.F32_gt(nJ,nK)!=0{goto cs
}
ez=dL
ct:nL= *_f32(a,uint32(ez+aa))
iw=base.F64_promote_f32(nL)
eA=12
hX= *_f32(a,uint32(aY+eA))
hY= *_f32(a,uint32(aZ+eA))
if base.F32_lt(hX,hY)==0{goto cr
}
aE=base.F64_promote_f32(hX)
aF=iw
goto k
cs:ez=dK
goto ct
cn:eC=dK
goto co
cp:iB=float64(0)
goto cq
A:mx=int64(*_i32(a,uint32(b)+36))
my=int64(*_i32(a,uint32(b)+32))
iR=base.F64_mul(iQ,base.F64_convert_i64_s(mx-my))
goto bV
B:mv=int64(*_i32(a,uint32(b)+44))
mw=int64(*_i32(a,uint32(b)+40))
iQ=base.F64_mul(iP,base.F64_convert_i64_s(mv-mw))
goto A
C:mt=int64(*_i32(a,uint32(b)+52))
mu=int64(*_i32(a,uint32(b)+48))
iP=base.F64_mul(iO,base.F64_convert_i64_s(mt-mu))
goto B
bU:mr=int64(*_i32(a,uint32(b)+60))
ms=int64(*_i32(a,uint32(b)+56))
iO=base.F64_convert_i64_s(mr-ms)
goto C
F:n4= *_f32(a,uint32(b)+28)
n5= *_f32(a,uint32(b)+24)
iS=base.F64_mul(iF,base.F64_promote_f32(base.F32_sub(nU,nV)))
iT=base.F64_mul(iN,base.F64_promote_f32(base.F32_sub(n4,n5)))
goto bW
G:n2= *_f32(a,uint32(b)+36)
n3= *_f32(a,uint32(b)+32)
iN=base.F64_mul(iM,base.F64_promote_f32(base.F32_sub(n2,n3)))
goto F
H:n0= *_f32(a,uint32(b)+44)
n1= *_f32(a,uint32(b)+40)
iM=base.F64_mul(iL,base.F64_promote_f32(base.F32_sub(n0,n1)))
goto G
I:nY= *_f32(a,uint32(b)+52)
nZ= *_f32(a,uint32(b)+48)
iL=base.F64_mul(iK,base.F64_promote_f32(base.F32_sub(nY,nZ)))
goto H
cu:nW= *_f32(a,uint32(b)+60)
nX= *_f32(a,uint32(b)+56)
iK=base.F64_promote_f32(base.F32_sub(nW,nX))
goto I
bR:F=float64(1)
switch aQ{case 0:iE=F
goto J
case 1:iD=F
goto K
case 2:iC=F
goto L
case 3:goto cv
default:iF=F
}
cw:nU= *_f32(a,uint32(b)+76)
nV= *_f32(a,uint32(b)+72)
switch aQ{case 0:iM=F
goto G
case 1:iL=F
goto H
case 2:iK=F
goto I
case 3:goto cu
default:iN=F
goto F
}
J:nS= *_f32(a,uint32(b)+84)
nT= *_f32(a,uint32(b)+80)
iF=base.F64_mul(iE,base.F64_promote_f32(base.F32_sub(nS,nT)))
goto cw
K:nQ= *_f32(a,uint32(b)+92)
nR= *_f32(a,uint32(b)+88)
iE=base.F64_mul(iD,base.F64_promote_f32(base.F32_sub(nQ,nR)))
goto J
L:nO= *_f32(a,uint32(b)+100)
nP= *_f32(a,uint32(b)+96)
iD=base.F64_mul(iC,base.F64_promote_f32(base.F32_sub(nO,nP)))
goto K
cv:nM= *_f32(a,uint32(b)+108)
nN= *_f32(a,uint32(b)+104)
iC=base.F64_promote_f32(base.F32_sub(nM,nN))
goto L
x:mn=int64(*_i32(a,uint32(b)+84))
mo=int64(*_i32(a,uint32(b)+80))
iJ=base.F64_mul(iI,base.F64_convert_i64_s(mn-mo))
goto bT
y:ml=int64(*_i32(a,uint32(b)+92))
mm=int64(*_i32(a,uint32(b)+88))
iI=base.F64_mul(iH,base.F64_convert_i64_s(ml-mm))
goto x
z:mj=int64(*_i32(a,uint32(b)+100))
mk=int64(*_i32(a,uint32(b)+96))
iH=base.F64_mul(iG,base.F64_convert_i64_s(mj-mk))
goto y
bS:mh=int64(*_i32(a,uint32(b)+108))
mi=int64(*_i32(a,uint32(b)+104))
iG=base.F64_convert_i64_s(mh-mi)
goto z
aN:bX=am
goto aO
aP:bY=eF
goto aQ
aR:iW=cM
goto aS
aU:a1=d
goto aV
aW:eO=b1+eN*b2
D= *_i64(a,uint32(eM))
hf=56
hg=65280
hh=40
hi=16711680
hj=24
hk=4278190080
hl=8
*_i64(a,uint32(eO+4))=D<<(uint(hf)%64)|D&hg<<(uint(hh)%64)|(D&hi<<(uint(hj)%64)|D&hk<<(uint(hl)%64))|(int64(uint64(D)>>(uint(hl)%64))&hk|int64(uint64(D)>>(uint(hj)%64))&hi|(int64(uint64(D)>>(uint(hh)%64))&hg|int64(uint64(D)>>(uint(hf)%64))))
kn=int32(*_u8(a,uint32(l0)+21))
if kn!=0{goto cx
}
cy:kp= *_i32(a,uint32(a1)+24)
eT=1
eU=b2+eT
eV=8
kq=eU<<(uint(eV)%32)|int32(uint32(eU&65280)>>(uint(eV)%32))
*_u16(a,uint32(kp)+2)=uint16(kq)
*_i32(a,uint32(a1)+20)=eT
goto aX
cx:b3=eO+12
b4=eM+8
eP=0
cz:b5= *_i32(a,uint32(b4))
eQ=8
*_i32(a,uint32(b3))=int32(uint32((b5^base.I32_rotr(b5,int32(16)))&-16711936)>>(uint(eQ)%32))^base.I32_rotr(b5,eQ)
eR=4
eS=eP+1
ko=int32(*_u8(a,uint32(l0)+21))
if uint32(eS)<uint32(ko){b3=b3+eR
b4=b4+eR
eP=eS
goto cz
}
goto cy
aY:b6=b- -64
goto aZ
a0:as=b6+12
a2=b0+eL
eX=0
cA:eY= *_i32(a,uint32(as))
eZ= *_i32(a,uint32(a2))
if eZ<eY{goto cB
}
e0=eZ
cC: *_i32(a,uint32(as))=e0
e1=4
e2=as-e1
e3= *_i32(a,uint32(e2))
e4= *_i32(a,uint32(a2-e1))
if e3<e4{goto cD
}
e5=e4
cE: *_i32(a,uint32(e2))=e5
e6=8
e7=eX+2
if uint32(e7)<uint32(eW){as=as+e6
a2=a2+e6
eX=e7
goto cA
}
goto a6
cB:e0=eY
goto cC
cD:e5=e3
goto cE
a2:h1=hZ
goto a3
a4:h4=h2
goto a5
a7:kt= *(*int32)(unsafe.Add(a,_consts[34]))
ku=m.T0[kt].(func(*base.Module,int32)int32)(m,r)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
kw=28166848
kx= *(*int32)(unsafe.Add(a,_consts[35]))
*(*int32)(unsafe.Add(a,_consts[35]))=kx-ku
ky=28166884
kz= *(*int32)(unsafe.Add(a,_consts[36]))
*(*int32)(unsafe.Add(a,_consts[36]))=kz-1
goto a8
a9:fe=Fn24249(m,l0,d)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
if fe!=0{i=n
f=b
g=fe
h=c
j=e
k=d
goto b
}
mN= *_i64(a,uint32(d)+8)
hn=mN
goto ba
bb:ff=l3+1
fg=Fn24242(m,l0,au,b- -64,ff)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
if fg==0{f9=ff
goto bp
}
i=n
f=b
g=fg
h=c
j=e
k=d
goto b
M: *_i32(a,uint32(b+12))=fk
b9=0
goto bf
bc:fk= -1
goto M
bd:mQ= *_i64(a,uint32(d)+8)
kH=int32(*_u8(a,uint32(l0)+23))
u=b7
b8=0
cF:mR=int64(*_u8(a,uint32(u+11)))
mS=int64(*_u8(a,uint32(u+5)))
mT=int64(*_u8(a,uint32(u+4)))
mU=int64(*_u8(a,uint32(u+6)))
mV=int64(*_u8(a,uint32(u+7)))
mW=int64(*_u8(a,uint32(u+8)))
mX=int64(*_u8(a,uint32(u+9)))
mY=int64(*_u8(a,uint32(u+10)))
if mR+(mS<<48|mT<<56|mU<<40|mV<<32|mW<<24|mX<<16|mY<<8)==mQ{fk=b8
goto M
}
fj=b8+1
if fi!=fj{u=u+kH
b8=fj
goto cF
}
goto be
bg:fn=0
ca=fl+12
cb=fm+8
cG:cc= *_i32(a,uint32(cb))
fo=8
*_i32(a,uint32(ca))=int32(uint32((cc^base.I32_rotr(cc,int32(16)))&-16711936)>>(uint(fo)%32))^base.I32_rotr(cc,fo)
fp=4
fq=fn+1
kM=int32(*_u8(a,uint32(l0)+21))
if uint32(fq)<uint32(kM){fn=fq
ca=ca+fp
cb=cb+fp
goto cG
}
goto bh
q:cn=0
goto bo
bk:fx=fv-1
if fx!=0{o=kQ+o
fv=fx
goto bj
}
goto r
g:if fF!=0{goto cH
}
bc=a4
ax=a5
fZ=0
cI:h5= *_f32(a,uint32(ax))
h6= *_f32(a,uint32(bc))
if base.F32_gt(h5,h6)!=0{goto cJ
}
h7=h6
cK: *_f32(a,uint32(ax))=h7
f0=4
f1=ax-f0
h8= *_f32(a,uint32(f1))
h9= *_f32(a,uint32(bc-f0))
if base.F32_lt(h8,h9)!=0{goto cL
}
ia=h9
cM: *_f32(a,uint32(f1))=ia
f2=8
f3=fZ+2
if uint32(f3)<uint32(O){bc=bc+f2
ax=ax+f2
fZ=f3
goto cI
}
cN:hv=56
hw=65280
hx=40
hy=16711680
hz=24
hA=4278190080
hB=8
*_i64(a,uint32(fw))=x<<(uint(hv)%64)|x&hw<<(uint(hx)%64)|(x&hy<<(uint(hz)%64)|x&hA<<(uint(hB)%64))|(int64(uint64(x)>>(uint(hB)%64))&hA|int64(uint64(x)>>(uint(hz)%64))&hy|(int64(uint64(x)>>(uint(hx)%64))&hw|int64(uint64(x)>>(uint(hv)%64))))
kV=int32(*_u8(a,uint32(l0)+21))
if kV!=0{goto cO
}
cP: *_i32(a,uint32(av)+20)=1
goto f
cQ:a9=a4
ba=a5
fK=0
cR:fL=4
n6= *_f32(a,uint32(a9-fL))
n7= *_f32(a,uint32(ba-fL))
if base.F32_lt(n6,n7)!=0{goto g
}
n8= *_f32(a,uint32(a9))
n9= *_f32(a,uint32(ba))
if base.F32_gt(n8,n9)!=0{goto g
}
fM=8
fN=fK+2
if uint32(fN)<uint32(O){a9=a9+fM
ba=ba+fM
fK=fN
goto cR
}
goto f
bm:if O==0{goto f
}
goto cQ
cH:bb=a4
aw=a5
fO=0
cS:fP= *_i32(a,uint32(aw))
fQ= *_i32(a,uint32(bb))
if fQ<fP{goto cT
}
fR=fQ
cU: *_i32(a,uint32(aw))=fR
fS=4
fT=aw-fS
fU= *_i32(a,uint32(fT))
fV= *_i32(a,uint32(bb-fS))
if fU<fV{goto cV
}
fW=fV
cW: *_i32(a,uint32(fT))=fW
fX=8
fY=fO+2
if uint32(fY)<uint32(O){bb=bb+fX
aw=aw+fX
fO=fY
goto cS
}
goto cN
cT:fR=fP
goto cU
cV:fW=fU
goto cW
cJ:h7=h5
goto cK
cL:ia=h8
goto cM
cO:bd=8
f4=0
cX:f5=4
cm= *_i32(a,uint32(bd+cd))
f6=8
*_i32(a,uint32(o+bd+f5))=int32(uint32((cm^base.I32_rotr(cm,int32(16)))&-16711936)>>(uint(f6)%32))^base.I32_rotr(cm,f6)
f7=f4+1
kW=int32(*_u8(a,uint32(l0)+21))
if uint32(f7)<uint32(kW){bd=bd+f5
f4=f7
goto cX
}
goto cP
s:ns= *_i64(a,uint32(l2))
lh=Fn24258(m,l0,ns,d,l3)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
i=n
f=b
g=lh
h=c
j=e
k=d
goto b
bq:if l3!=0{goto cY
}
gb=15727
cZ:cp=0
gc=co
gd=cp
cq=cp
c0:k1=int32(*_u8(a,uint32(l0)+23))
A=gc+cq*k1
m7=int64(*_u8(a,uint32(A+5)))
m8=int64(*_u8(a,uint32(A+4)))
m9=int64(*_u8(a,uint32(A+6)))
na=int64(*_u8(a,uint32(A+7)))
nb=int64(*_u8(a,uint32(A+8)))
nc=int64(*_u8(a,uint32(A+9)))
nd=int64(*_u8(a,uint32(A+10)))
ne=int64(*_u8(a,uint32(A+11)))
bp=m7<<48|m8<<56|m9<<40|na<<32|nb<<24|nc<<16|nd<<8+ne
if l3<=cp{goto N
}
cr=0
k2=base.I32_rem_u_s(base.I32_wrap_i64(bp),int32(97))
ge= *_i32(a,uint32(l0+112+k2<<2))
if ge==cr{af=cr
goto O
}
be=ge
c1:nf= *_i64(a,uint32(be)+8)
if bp==nf{goto c2
}
gf= *_i32(a,uint32(be)+28)
if gf!=0{be=gf
goto c1
}
af=cr
O:cs=e
c3:if cs==af{goto c4
}
gg= *_i32(a,uint32(cs))
if gg!=0{cs=gg
goto c3
}
if af==0{goto N
}
k3= *_i32(a,uint32(af))
k4=Fn24232(m,l0,k3)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
*_i32(a,uint32(af))=e
k6= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=k6+1
N:ng= *_i64(a,uint32(e)+8)
gh=m.T0[gb].(func(*base.Module,int32,int64,int64)int32)(m,l0,bp,ng)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
if gh!=0{i=n
f=b
g=gh
h=c
j=e
k=d
goto b
}
nh= *_i64(a,uint32(l2))
if bp==nh{goto c5
}
ct=gd
c6:gi=cq+1
cu= *_i32(a,uint32(e)+24)
k8=int32(*_u8(a,uint32(cu)+2))
k9=int32(*_u8(a,uint32(cu)+3))
if uint32(gi)<uint32(k8<<8|k9){gc=cu
gd=ct
cq=gi
goto c0
}
ni= *_i64(a,uint32(l1)+8)
if ni==1{goto br
}
gj=0
if ct==gj{goto s
}
i=n
f=b
g=gj
h=c
j=e
k=d
goto b
cY:gb=15726
goto cZ
c2:af=be
goto O
c4:i=n
f=b
g=267
h=c
j=e
k=d
goto b
c5:ct=1
goto c6
bs:i=n
f=b
g=0
h=c
j=e
k=d
goto b
l:cG=0
goto ad
Z:gv=gt-1
if gv!=0{p=lm+p
gt=gv
goto Y
}
goto m
d:if gD!=0{goto c7
}
bn=bf
aA=bg
gX=0
c8:ib= *_f32(a,uint32(aA))
ic= *_f32(a,uint32(bn))
if base.F32_gt(ib,ic)!=0{goto c9
}
id=ic
da: *_f32(a,uint32(aA))=id
gY=4
gZ=aA-gY
ie= *_f32(a,uint32(gZ))
ig= *_f32(a,uint32(bn-gY))
if base.F32_lt(ie,ig)!=0{goto db
}
ih=ig
dc: *_f32(a,uint32(gZ))=ih
g0=8
g1=gX+2
if uint32(g1)<uint32(P){bn=bn+g0
aA=aA+g0
gX=g1
goto c8
}
dd:hC=56
hD=65280
hE=40
hF=16711680
hG=24
hH=4278190080
hI=8
*_i64(a,uint32(gu))=y<<(uint(hC)%64)|y&hD<<(uint(hE)%64)|(y&hF<<(uint(hG)%64)|y&hH<<(uint(hI)%64))|(int64(uint64(y)>>(uint(hI)%64))&hH|int64(uint64(y)>>(uint(hG)%64))&hF|(int64(uint64(y)>>(uint(hE)%64))&hD|int64(uint64(y)>>(uint(hC)%64))))
lr=int32(*_u8(a,uint32(l0)+21))
if lr!=0{goto de
}
df: *_i32(a,uint32(ay)+20)=1
goto c
dg:bk=bf
bl=bg
gI=0
dh:gJ=4
oa= *_f32(a,uint32(bk-gJ))
ob= *_f32(a,uint32(bl-gJ))
if base.F32_lt(oa,ob)!=0{goto d
}
oc= *_f32(a,uint32(bk))
od= *_f32(a,uint32(bl))
if base.F32_gt(oc,od)!=0{goto d
}
gK=8
gL=gI+2
if uint32(gL)<uint32(P){bk=bk+gK
bl=bl+gK
gI=gL
goto dh
}
goto c
ab:if P==0{goto c
}
goto dg
c7:bm=bf
az=bg
gM=0
di:gN= *_i32(a,uint32(az))
gO= *_i32(a,uint32(bm))
if gO<gN{goto dj
}
gP=gO
dk: *_i32(a,uint32(az))=gP
gQ=4
gR=az-gQ
gS= *_i32(a,uint32(gR))
gT= *_i32(a,uint32(bm-gQ))
if gS<gT{goto dl
}
gU=gT
dm: *_i32(a,uint32(gR))=gU
gV=8
gW=gM+2
if uint32(gW)<uint32(P){bm=bm+gV
az=az+gV
gM=gW
goto di
}
goto dd
dj:gP=gN
goto dk
dl:gU=gS
goto dm
c9:id=ib
goto da
db:ih=ie
goto dc
de:bo=8
g2=0
dn:g3=4
cF= *_i32(a,uint32(bo+cw))
g4=8
*_i32(a,uint32(p+bo+g3))=int32(uint32((cF^base.I32_rotr(cF,int32(16)))&-16711936)>>(uint(g4)%32))^base.I32_rotr(cF,g4)
g5=g2+1
ls=int32(*_u8(a,uint32(l0)+21))
if uint32(g5)<uint32(ls){bo=bo+g3
g2=g5
goto dn
}
goto df
ae:lt=Fn24257(m,l0,hK,hJ)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
aB=b
aC=lt
goto e
af:lC= *(*int32)(unsafe.Add(a,_consts[34]))
lD=m.T0[lC].(func(*base.Module,int32)int32)(m,h)
a=m.M
lE=m.ExcPending
if lE!=0{goto a
}
lF=28166848
lG= *(*int32)(unsafe.Add(a,_consts[35]))
*(*int32)(unsafe.Add(a,_consts[35]))=lG-lD
lH=28166884
lI= *(*int32)(unsafe.Add(a,_consts[36]))
*(*int32)(unsafe.Add(a,_consts[36]))=lI-1
goto ag
}
func Fn27203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var z,iW,n,cM,iX,V,iY,A,iZ,i0,i,i1,b,i2,c,bd int32
var cN,i3,be,i4,bf,cO,cP,cQ,cR,cS,cT,i5,cU,cV,cW,cX int32
var i6,i7,cY,bg,cZ,c0,c1,c2,i8,i9,c3,c4,bh,c5,ja,jb int32
var c6,c7,c8,jc,jd,c9,da,je,jf,db,jg,dc,bi,jh,ji,dd int32
var de,df,bj,jj,jk,dg,dh,bk,di,jl,jm,jn,jo,dj,dk,dl int32
var jp,jq,jr,js,dm,dn,jt,ju,do,jv,dp,bl,jw,jx,dq,dr int32
var ds,bm,jy,jz,dt,du,bn,dv,bo,dw,jA,dx,dy,dz,bp,dA int32
var jB,dB,dC,dD,dE,dF,dG,dH,dI,jC,dJ,dK,dL,dM,dN,dO int32
var bq,dP,br,dQ,jD,jE,dR,dS,dT,dU,bs,dV,bt,dW,jF,jG int32
var dX,dY,dZ,bu,jH,d0,bv,d1,jI,d2,d3,d4,bw,d5,d6,jJ int32
var d7,d8,d9,ea,eb,ec,ed,ee,ef,jK,eg,jL,eh,jM,jN,ei int32
var jO,jP,ej,jQ,jR,ek,jS,jT,jU,jV,el,jW,jX,em,jY,jZ int32
var j0,j1,j2,d,e,j3,j4,j5,en,B,j,k,j6,C,eo,j7 int32
var ep,j8,j9,ka,p,kb,f,eq,D,er,es,bx,et,kc,by,bz int32
var eu,ev,W,bA,X,ew,ex,kd,ke,kf,kg,v,ey,kh,ki,kj int32
var bB,kk,ez,g,kl,w,km,kn,eA,ko,kp,eB,eC,kq,kr,ks int32
var kt,x,ku,eD,eE,eF,kv,Y,bC,eG,Z,eH,eI,eJ,kw,kx int32
var eK,ky,eL,eM,bD,eN,kz,bE,eO,eP,bF,eQ,eR,eS,aa,bG int32
var ab,eT,eU,kA,kB,kC,kD,bH,kE,ac,eV,kF,eW,kG,kH,kI int32
var eX,kJ,kK,kL,kM,kN,kO,kP,kQ,eY,kR,ad,E,eZ,e0,kS int32
var bI,e1,kT,e2,ae,q,s,af,ag,kU,h,kV,kW,kX,e3,kY int32
var e4,e5,e6,e7,kZ,bJ,e8,e9,fa,ah,bK,ai,fb,fc,k0,k1 int32
var fd,fe,ff,k2,bL,fg,fh,aj,bM,ak,fi,fj,k3,k4,fk,fl int32
var fm,k5,bN,fn,fo,al,bO,am,fp,fq,k6,k7,fr,fs,ft,fu int32
var k8,bP,fv,fw,an,bQ,ao,fx,fy,k9,la,fz,fA,fB,lb,bR int32
var fC,fD,ap,bS,aq,fE,fF,lc,ld,fG,fH,fI,le,bT,fJ,fK int32
var ar,bU,as,fL,fM,lf,lg,fN,fO,fP,lh,bV,fQ,fR,at,bW int32
var au,fS,fT,li,lj,r,fU,fV,fW,bX,fX,fY,fZ,f0,lk,f1 int32
var bY,f2,f3,av,bZ,aw,f4,f5,ll,lm,f6,ax,b0,ln,f7,f8 int32
var f9,ga,b1,gb,gc,gd,ge,ay,F,gf,gg,lo,lp,gh,b2,gi int32
var gj,gk,b3,lq,b4,gl,gm,gn,az,b5,aA,gp,gq,lr,ls,gr int32
var aB,gs,gt,gu,gv,aC,gw,gx,aD,gy,b6,gz,gA,b7,lt,gB int32
var gC,aE,b8,aF,gD,gE,lu,lv,gF,b9,ca,gG,gH,gI,gJ,gK int32
var gL,gM,cb,aG,gN,aH,aI,gO,aJ,aK,G,gP,gQ,gR,gS,gT int32
var gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,lw,lx int32
var cc,aL,ly,cd,g8,g9,aM,ce,aN,ha,hb,lz,lA,hc,hd,he int32
var hf,hg,hh,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,cf,cg,hs int32
var ht,ch,lB,ci,hu,hv,aO,cj,aP,hw,hx,lC,lD,hy,ck,hz int32
var aQ,hA,aR,o,H,hB,l,lE,lF,hC,lG,lH,cl,lI,lJ,lK int32
var lL,lM,lN,lO,lP,lQ,lR,lS,lT,cm,cn,co,hD,lU,lV,hE int32
var hF,aS,lW,lX,lY,lZ,I,cp,aT,l7,cq,hG,hH,aU,cr,aV int32
var hI,hJ,l8,l9,hK,hL,hM,hN,ma,cs,mb,aW,hO,ct,mc,hP int32
var J,hQ,md,hR,hS,aX,hT,me,hU,hV,aY,K,cu,L,cv,cw int32
var hW,hX,cx,mf,cy,hY,hZ,aZ,cz,a0,h0,h1,mg,mh,h2,cA int32
var a1,h3,h4,h5,h6,y,N,O,mi,h7,a2,h8,h9,ia,P,a3 int32
var ib,ic,id,mj,ie,cB,ig,ih,a4,cC,a5,ii,ij,mk,ml,mm int32
var ik,Q,cD,il,im,cE,cF,mn,in,cG,mo,mp,a6,io,ip,iq int32
var ir,is,it,mq,iu,iv,a7,iw,ix,iy,iz,t,mr,cH,ms,a8 int32
var iA,R,u,iB,mt,mu,iC,S,iD,iE,mv,mw,iF,T,iG,mx int32
var my,mz,cI,mA,a9,iH,mB,iI,mC,mD,mE,iJ,mF,mG,mH,mI int32
var mJ,mK,mL,mM,iK,mN,ba,U,iL,iM,mO,cJ,iN,mP,iO,bb int32
var mQ,iP,iQ,mR,mS,iR,cK,cL,bc,mT,iS int32
var mU,mV,mW,mX,mY,mZ,iT,m0,m1,m2,iU,m3,m4,m5,iV,m6 int64
var m7,m8,m9,na,nb,nc,nd int64
z=0
iW=m.G0
n=iW-1312
m.G0=n
cM=1
iX= *_i32(a,uint32(l1)+4048)
V= *_i32(a,uint32(iX))
iY=int32(*_u8(a,uint32(V)))
A=l1+l3*1336
iZ= *_i32(a,uint32(A+20))
i0= *_i32(a,uint32(A+24))
i=int32(*_u8(a,uint32(iY<<2+24791040+iZ<<(uint(cM)%32)+i0)))
i1= *_i32(a,uint32(A+92))
b=i1+l4
i2= *_i32(a,uint32(A+88))
c=i2+l5
switch l6{case 0:goto K
case 1:goto L
case 2:goto M
case 3:goto N
default:}
dL=l6<<2
dM= *_i32(a,uint32(dL)+uint32(_consts[37]))
dN=1
dO= *_i32(a,uint32(dL)+uint32(_consts[38]))
if dO<=dN{goto O
}
bq=dO
P:dP=z
br=c
dQ=bq
Q:jD=int32(*_u8(a,uint32(br)))
jE=int32(*_i8(a,uint32(int32(uint32(jD)>>3))+uint32(_consts[39])))
dR=dP+jE
dS=1
dT=dQ-dS
if dT!=0{dP=dR
br=br+dS
dQ=dT
goto Q
}
dU=1
if dM<=dU{goto R
}
bs=dM
S:dV=dR
bt=b
dW=bs
T:jF=int32(*_u8(a,uint32(bt)))
jG=int32(*_i8(a,uint32(int32(uint32(jF)>>3))+uint32(_consts[39])))
dX=dV+jG
dY=1
dZ=dW-dY
if dZ!=0{dV=dX
bt=bt+dY
dW=dZ
goto T
}
bu=int32(*_u8(a,uint32(dX)+uint32(_consts[40])))
if l3==0{goto U
}
eg=0
switch l6-4{case 0:goto V
case 1:goto W
case 2:goto X
case 3:goto Y
case 4:goto Z
case 5:goto aa
case 6:goto ab
case 7:goto ac
case 8:goto ad
case 9:goto ae
case 10:goto af
case 11:goto ag
case 12:goto ah
case 13:goto ai
case 14:goto aj
default:d=eg
e=eg
}
a:j3=int32(*_u8(a,uint32(i)+uint32(_consts[41])))
j4=int32(*_u8(a,uint32(l6)+uint32(_consts[42])))
j5=int32(*_u8(a,uint32(j4)+uint32(_consts[41])))
if uint32(j5)<uint32(j3){goto ak
}
en=7
al:j=bu
k=d+e+en
b:j6=int32(*_u16(a,uint32(V)+155))
C=1
eo=l1+l3<<(uint(C)%32)
j7=int32(*_u16(a,uint32(eo)+uint32(_consts[43])))
ep=l1+l3<<2
j8= *_i32(a,uint32(ep)+uint32(_consts[44]))
j9=int32(*_u8(a,uint32(l6)+uint32(_consts[45])))
ka=int32(*_u8(a,uint32(l6)+uint32(_consts[46])))
p=int32(uint32(j9+ka+C)>>(uint(C)%32))
kb= *_i32(a,uint32(l1)+uint32(_consts[47]))
f= *_i32(a,uint32(l1)+uint32(_consts[48]))
eq=3
switch l6-11{case 0,1:D=eq
goto e
case 2,3,4,5:goto am
case 6:goto an
case 7:goto ao
default:}
if l6==4{D=eq
goto e
}
am:D=l6
e:er=A+16
es=base.B2i32(l3!=0)
bx=f+p*78+k*6
et=Fn27039(m,l2+8,bx,2)
a=m.M
kc=int32(*_u8(a,uint32(l2)+32))
if kc!=0{goto ap
}
aq:kf= *_i32(a,uint32(ep)+uint32(_consts[49]))
kg=int32(*_u16(a,uint32(eo)+uint32(_consts[50])))
v=kf+kg<<2
*_i32(a,uint32(v))=0
if et!=0{goto ar
}
bB=D<<2
kk= *_i32(a,uint32(bB)+uint32(_consts[51]))
ez= *_i32(a,uint32(bB)+uint32(_consts[52]))
g= *_i32(a,uint32(bB)+uint32(_consts[53]))
if l3==0{goto as
}
at:kD=int32(*_u8(a,uint32(l0)+449))
bH=0
kE= *_i32(a,uint32(l1)+4048)
ac= *_i32(a,uint32(kE))
eV=int32(*_u16(a,uint32(ac)+155))
kF= *_i32(a,uint32(l1+eV&7<<2)+uint32(_consts[54]))
if kF!=0{ae=bH
goto k
}
eW=int32(1)<<(uint(l6)%32)
if eW&399376!=0{ae=bH
goto k
}
if es==0{goto au
}
eX=eV&128
if eX!=0{goto t
}
kJ=int32(*_i8(a,uint32(ac)+16))
if 0<kJ{goto t
}
kK=int32(*_u8(a,uint32(ac)+3))
kL=int32(*_u8(a,uint32(kK)+uint32(_consts[55])))
kM=int32(*_u8(a,uint32(kL)+uint32(_consts[56])))
ad=kM
E=bH
u:if eW&99848!=0{bI=E
goto v
}
if kD!=0{goto av
}
e0=1
kS=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l6)%32))&e0|E<<(uint(e0)%32))+uint32(_consts[57])))
bI=kS
v:e1=255
kT= *_i32(a,uint32(bI&e1<<6+ad&e1<<2)+uint32(_consts[58]))
if kT!=0{goto aw
}
e2=0
ax:ae=e2
k:q=ae&255
s=base.B2i32(9<uint32(q))
af=int32(*_u8(a,uint32(q)+uint32(_consts[59])))
ag= *_i32(a,uint32(l6<<7+25324160+q<<3))
kU=int32(*_u8(a,uint32(l6)+uint32(_consts[60])))
h=base.B2i32(l3!=0)
if uint32(q)<=8{goto ay
}
e3=l0+4076
az:kY=Fn27033(m,l6)
a=m.M
e4= *_i32(a,uint32(e3+kY<<2))
switch kU{case 0:goto aA
case 1:goto aB
case 2:goto aC
case 3:goto aD
case 4:goto aE
case 5:goto aF
default:}
fN=f+h*48+s*24
fO=fN+1374
fP=Fn27039(m,l2+8,fO,11)
a=m.M
lh=int32(*_u8(a,uint32(l2)+32))
if lh!=0{goto aG
}
aH:r=fP
c:fU=0
fV=1
fW=(r+fV)<<(uint(fV)%32)
bX=int32(*_i16(a,uint32(fW)+uint32(_consts[61])))
if bX<=fU{f8=fU
goto w
}
fX=1
fY=f+p*108+h*54+r*6
fZ=fY+378
f0=Fn27039(m,l2+8,fZ,2)
a=m.M
lk=int32(*_u8(a,uint32(l2)+32))
if lk!=0{goto aI
}
aJ:if f0!=0{goto aK
}
f6=0
aL:ax=bX-2
b0=f6
aM:if ax== -1{f8=b0
goto w
}
ln=Fn27037(m,l2+8)
a=m.M
if ln!=0{goto aN
}
f7=0
aO:ax=ax-1
b0=f7+b0
goto aM
d:j=B
k=0
goto b
N:dp=z
bl=0
aP:jw=int32(*_u8(a,uint32(c+bl)))
jx=int32(*_i8(a,uint32(int32(uint32(jw)>>3))+uint32(_consts[39])))
dq=dp+jx
dr=bl+1
if dr!=8{dp=dq
bl=dr
goto aP
}
ds=dq
bm=0
aQ:jy=int32(*_u8(a,uint32(b+bm)))
jz=int32(*_i8(a,uint32(int32(uint32(jy)>>3))+uint32(_consts[39])))
dt=ds+jz
du=bm+1
if du!=8{ds=dt
bm=du
goto aQ
}
bn=int32(*_u8(a,uint32(dt)+uint32(_consts[40])))
if l3==0{goto aR
}
mU= *_i64(a,uint32(c))
dJ=10
if uint32((i-dJ)&255)<6{goto aS
}
dK=7
aT:mV= *_i64(a,uint32(b))
j=bn
k=base.B2i32(mU!=0)+dK+base.B2i32(mV!=0)
goto b
M:dc=z
bi=0
aU:jh=int32(*_u8(a,uint32(c+bi)))
ji=int32(*_i8(a,uint32(int32(uint32(jh)>>3))+uint32(_consts[39])))
dd=dc+ji
de=bi+1
if de!=4{dc=dd
bi=de
goto aU
}
df=dd
bj=0
aV:jj=int32(*_u8(a,uint32(b+bj)))
jk=int32(*_i8(a,uint32(int32(uint32(jj)>>3))+uint32(_consts[39])))
dg=df+jk
dh=bj+1
if dh!=4{df=dg
bj=dh
goto aV
}
bk=int32(*_u8(a,uint32(dg)+uint32(_consts[40])))
if l3==0{goto aW
}
ju= *_i32(a,uint32(c))
if int32(1)<<(uint(i)%32)&3211136!=0{goto aX
}
do=7
aY:jv= *_i32(a,uint32(b))
j=bk
k=base.B2i32(ju!=0)+do+base.B2i32(jv!=0)
goto b
L:cV=z
cW=cM
cX=z
aZ:i6=int32(*_u8(a,uint32(c+cX)))
i7=int32(*_i8(a,uint32(int32(uint32(i6)>>3))+uint32(_consts[39])))
cY=cV+i7
bg=1
cZ=0
if cW&bg!=0{cV=cY
cW=cZ
cX=bg
goto aZ
}
c0=cY
c1=cZ
c2=bg
a0:i8=int32(*_u8(a,uint32(b+c1)))
i9=int32(*_i8(a,uint32(int32(uint32(i8)>>3))+uint32(_consts[39])))
c3=c0+i9
c4=1
if c2&c4!=0{c0=c3
c1=c4
c2=0
goto a0
}
bh=int32(*_u8(a,uint32(c3)+uint32(_consts[40])))
if l3==0{goto a1
}
jf=int32(*_u16(a,uint32(c)))
if int32(1)<<(uint(i)%32)&3997680!=0{goto a2
}
db=7
a3:jg=int32(*_u16(a,uint32(b)))
j=bh
k=base.B2i32(jf!=0)+db+base.B2i32(jg!=0)
goto b
K:bd=int32(*_u8(a,uint32(c)))
cN=3
i3=int32(*_i8(a,uint32(int32(uint32(bd)>>(uint(cN)%32)))+uint32(_consts[39])))
be=int32(*_u8(a,uint32(b)))
i4=int32(*_i8(a,uint32(int32(uint32(be)>>(uint(cN)%32)))+uint32(_consts[39])))
bf=int32(*_u8(a,uint32(i3+i4)+uint32(_consts[40])))
if l3==0{goto a4
}
if i!=0{goto a5
}
cU=7
a6:j=bf
k=base.B2i32(bd!=0)+cU+base.B2i32(be!=0)
goto b
a4:if i==0{B=bf
goto d
}
cO=4
cP=bd&7
if uint32(cO)<=uint32(cP){goto a7
}
cQ=cP
a8:cR=4
cS=be&7
if uint32(cR)<=uint32(cS){goto a9
}
cT=cS
ba:i5=int32(*_u8(a,uint32(cQ*5+cT)+uint32(_consts[62])))
j=bf
k=i5
goto b
a7:cQ=cO
goto a8
a9:cT=cR
goto ba
a5:cU=10
goto a6
a1:if i==3{B=bh
goto d
}
c5=4
ja=int32(*_u8(a,uint32(c)+1))
jb=int32(*_u8(a,uint32(c)))
c6=(ja|jb)&7
if uint32(c5)<=uint32(c6){goto bb
}
c7=c6
bc:c8=4
jc=int32(*_u8(a,uint32(b)+1))
jd=int32(*_u8(a,uint32(b)))
c9=(jc|jd)&7
if uint32(c8)<=uint32(c9){goto bd
}
da=c9
be:je=int32(*_u8(a,uint32(c7*5+da)+uint32(_consts[62])))
j=bh
k=je
goto b
bb:c7=c5
goto bc
bd:da=c8
goto be
a2:db=10
goto a3
aW:if i==6{B=bk
goto d
}
di=4
jl=int32(*_u8(a,uint32(c)+3))
jm=int32(*_u8(a,uint32(c)+2))
jn=int32(*_u8(a,uint32(c)+1))
jo=int32(*_u8(a,uint32(c)))
dj=(jl|(jm|(jn|jo)))&7
if uint32(di)<=uint32(dj){goto bf
}
dk=dj
bg:dl=4
jp=int32(*_u8(a,uint32(b)+3))
jq=int32(*_u8(a,uint32(b)+2))
jr=int32(*_u8(a,uint32(b)+1))
js=int32(*_u8(a,uint32(b)))
dm=(jp|(jq|(jr|js)))&7
if uint32(dl)<=uint32(dm){goto bh
}
dn=dm
bi:jt=int32(*_u8(a,uint32(dk*5+dn)+uint32(_consts[62])))
j=bk
k=jt
goto b
bf:dk=di
goto bg
bh:dn=dl
goto bi
aX:do=10
goto aY
aR:if i==9{B=bn
goto d
}
dv=0
bo=dv
dw=dv
bj:jA=int32(*_u8(a,uint32(bo+c)))
dx=dw|jA
dy=bo+1
if dy!=8{bo=dy
dw=dx
goto bj
}
dz=0
bp=dz
dA=dz
bk:jB=int32(*_u8(a,uint32(bp+b)))
dB=dA|jB
dC=bp+1
if dC!=8{bp=dC
dA=dB
goto bk
}
dD=4
dE=dx&7
if uint32(dD)<=uint32(dE){goto bl
}
dF=dE
bm:dG=4
dH=dB&7
if uint32(dG)<=uint32(dH){goto bn
}
dI=dH
bo:jC=int32(*_u8(a,uint32(dF*5+dI)+uint32(_consts[62])))
j=bn
k=jC
goto b
bl:dF=dD
goto bm
bn:dI=dG
goto bo
aS:dK=dJ
goto aT
O:bq=dN
goto P
R:bs=dU
goto S
U:jH=int32(*_u8(a,uint32(l6)+uint32(_consts[42])))
if i==jH{B=bu
goto d
}
d0=0
bv=c
d1=bq
bp:jI=int32(*_u8(a,uint32(bv)))
d2=d0|jI
d3=1
d4=d1-d3
if d4!=0{d0=d2
bv=bv+d3
d1=d4
goto bp
}
bw=b
d5=0
d6=bs
bq:jJ=int32(*_u8(a,uint32(bw)))
d7=d5|jJ
d8=1
d9=d6-d8
if d9!=0{bw=bw+d8
d5=d7
d6=d9
goto bq
}
ea=4
eb=d2&7
if uint32(ea)<=uint32(eb){goto br
}
ec=eb
bs:ed=4
ee=d7&7
if uint32(ed)<=uint32(ee){goto bt
}
ef=ee
bu:jK=int32(*_u8(a,uint32(ec*5+ef)+uint32(_consts[62])))
j=bu
k=jK
goto b
br:ec=ea
goto bs
bt:ef=ed
goto bu
aj:j2= *_i32(a,uint32(b))
nc= *_i64(a,uint32(c)+8)
nd= *_i64(a,uint32(c))
d=base.B2i32(nc|nd!=0)
e=base.B2i32(j2!=0)
goto a
ai:j1= *_i32(a,uint32(c))
na= *_i64(a,uint32(b)+8)
nb= *_i64(a,uint32(b))
d=base.B2i32(j1!=0)
e=base.B2i32(na|nb!=0)
goto a
ah:j0=int32(*_u16(a,uint32(b)))
m9= *_i64(a,uint32(c))
d=base.B2i32(m9!=0)
e=base.B2i32(j0!=0)
goto a
ag:m8= *_i64(a,uint32(b))
jZ=int32(*_u16(a,uint32(c)))
d=base.B2i32(jZ!=0)
e=base.B2i32(m8!=0)
goto a
af:jX=int32(*_u8(a,uint32(b)))
em=0
jY= *_i32(a,uint32(c))
d=base.B2i32(jY!=em)
e=base.B2i32(jX!=em)
goto a
ae:jV= *_i32(a,uint32(b))
el=0
jW=int32(*_u8(a,uint32(c)))
d=base.B2i32(jW!=el)
e=base.B2i32(jV!=el)
goto a
ad:m5= *_i64(a,uint32(b))
iV=0
m6= *_i64(a,uint32(c)+8)
m7= *_i64(a,uint32(c))
d=base.B2i32(m6|m7!=iV)
e=base.B2i32(m5!=iV)
goto a
ac:m2= *_i64(a,uint32(c))
iU=0
m3= *_i64(a,uint32(b)+8)
m4= *_i64(a,uint32(b))
d=base.B2i32(m2!=iU)
e=base.B2i32(m3|m4!=iU)
goto a
V:mY= *_i64(a,uint32(b)+8)
mZ= *_i64(a,uint32(b))
iT=0
m0= *_i64(a,uint32(c)+8)
m1= *_i64(a,uint32(c))
d=base.B2i32(m0|m1!=iT)
e=base.B2i32(mY|mZ!=iT)
goto a
ab:jU= *_i32(a,uint32(b))
mX= *_i64(a,uint32(c))
d=base.B2i32(mX!=0)
e=base.B2i32(jU!=0)
goto a
aa:mW= *_i64(a,uint32(b))
jT= *_i32(a,uint32(c))
d=base.B2i32(jT!=0)
e=base.B2i32(mW!=0)
goto a
Z:jR=int32(*_u16(a,uint32(b)))
ek=0
jS= *_i32(a,uint32(c))
d=base.B2i32(jS!=ek)
e=base.B2i32(jR!=ek)
goto a
Y:jP= *_i32(a,uint32(b))
ej=0
jQ=int32(*_u16(a,uint32(c)))
d=base.B2i32(jQ!=ej)
e=base.B2i32(jP!=ej)
goto a
X:jN=int32(*_u8(a,uint32(b)))
ei=0
jO=int32(*_u16(a,uint32(c)))
d=base.B2i32(jO!=ei)
e=base.B2i32(jN!=ei)
goto a
W:jL=int32(*_u16(a,uint32(b)))
eh=0
jM=int32(*_u8(a,uint32(c)))
d=base.B2i32(jM!=eh)
e=base.B2i32(jL!=eh)
goto a
ak:en=10
goto al
an:D=9
goto e
ao:D=10
goto e
ap:by=4
bz=bx+by
eu=int32(*_u16(a,uint32(bz)))
ev=int32(uint32(eu)>>(uint(by)%32))+by
W=bx
bA=0
bv:X=int32(*_u16(a,uint32(W)))
if bA<base.I32_extend8_s(et){goto bw
}
ew=X-int32(uint32(X)>>(uint(ev)%32))
bx: *_u16(a,uint32(W))=uint16(ew)
ex=bA+1
if 1!=ex{W=W+2
bA=ex
goto bv
}
kd=int32(*_u16(a,uint32(bz)))
ke=kd+base.B2i32(uint32(eu)<32)
*_u16(a,uint32(bz))=uint16(ke)
goto aq
bw:ew=X+(32768-X)>>(uint(ev)%32)
goto bx
l:mr= *_i32(a,uint32(er)+76)
cH=mr+l4
ms= *_i32(a,uint32(er)+72)
a8=ms+l5
iA=l6<<2
R= *_i32(a,uint32(iA)+uint32(_consts[63]))
u= *_i32(a,uint32(iA)+uint32(_consts[64]))
if t==0{goto by
}
iB= *_i32(a,uint32(l1)+4084)
if iB<0{goto bz
}
if u==0{goto m
}
base.MemoryFill(m,a8,t,u)
m:iE= *_i32(a,uint32(l1)+4092)
if 0<=iE{goto n
}
mv=int32(*_u8(a,uint32(i)+uint32(_consts[65])))
mw= *_i32(a,uint32(l1+l3*1336+24))
iF=(mv+iE>>(uint(mw+3)%32))>>2-l4
if R<iF{goto bA
}
T=iF
bB:if T!=0{goto bC
}
bD:iG=R-T
if iG==0{goto o
}
base.MemoryFill(m,T+cH,int32(0),iG)
o:mx=int32(*_u8(a,uint32(V)+155))
if mx&128==0{goto bE
}
bF:mz=int32(*_u8(a,uint32(l0)+449))
cI=0
mA= *_i32(a,uint32(l1)+4048)
a9= *_i32(a,uint32(mA))
iH=int32(*_u16(a,uint32(a9)+155))
mB= *_i32(a,uint32(l1+iH&7<<2)+uint32(_consts[54]))
if mB!=0{bb=cI
goto p
}
iI=int32(1)<<(uint(l6)%32)
if iI&399376!=0{bb=cI
goto p
}
if es==0{goto bG
}
iJ=iH&128
if iJ!=0{goto x
}
mF=int32(*_i8(a,uint32(a9)+16))
if 0<mF{goto x
}
mG=int32(*_u8(a,uint32(a9)+3))
mH=int32(*_u8(a,uint32(mG)+uint32(_consts[55])))
mI=int32(*_u8(a,uint32(mH)+uint32(_consts[56])))
ba=mI
U=cI
y:if iI&99848!=0{cJ=U
goto z
}
if mz!=0{goto bH
}
iM=1
mO=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l6)%32))&iM|U<<(uint(iM)%32))+uint32(_consts[57])))
cJ=mO
z:iN=255
mP= *_i32(a,uint32(cJ&iN<<6+ba&iN<<2)+uint32(_consts[58]))
if mP!=0{goto bI
}
iO=0
bJ:bb=iO
p:mQ=bb&255
if l3!=0{goto f
}
if int32(1)<<(uint(l6)%32)&399376==0{goto f
}
iP=2
iQ=l6<<(uint(iP)%32)
mR= *_i32(a,uint32(iQ)+uint32(_consts[37]))
mS= *_i32(a,uint32(iQ)+uint32(_consts[38]))
iR= *_i32(a,uint32(l1)+4076)
cK=l5+l4*iR
cL=0
bK:if mR<=cL{goto f
}
bc=0
bL:if bc<mS{goto bM
}
cK=cK+iR<<(uint(iP)%32)
cL=cL+4
goto bK
ar:ey=0
if l3!=0{t=ey
goto l
}
kh= *_i32(a,uint32(l1)+4072)
ki= *_i32(a,uint32(l1)+4076)
kj=0
*_u8(a,uint32(kh+ki*l4+l5))=uint8(kj)
t=ey
goto l
as:kl= *_i32(a,uint32(l1)+4048)
w= *_i32(a,uint32(kl))
km= *_i32(a,uint32(l1)+4072)
kn= *_i32(a,uint32(l1)+4076)
eA=km+kn*l4+l5
ko=0
*_u8(a,uint32(eA))=uint8(ko)
kp=int32(*_u8(a,uint32(w)+132))
if kp!=0{goto g
}
eB=int32(*_u16(a,uint32(w)+155))
eC=eB&7
kq=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
if kq!=0{goto bN
}
bO:ks= *_i32(a,uint32(l1+eC<<2)+uint32(_consts[67]))
if ks==0{goto g
}
if eB&128==0{goto bP
}
x=1
bQ:ku=int32(*_u8(a,uint32(l0)+449))
eD=int32(1)<<(uint(l6)%32)
if eD&399376!=0{Y=0
goto q
}
if eD&99848!=0{Y=x
goto q
}
if x!=0{goto bR
}
eE=2
bS:if ku!=0{Y=eE
goto q
}
eF=1
kv=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l6)%32))&eF|x<<(uint(eF)%32))+uint32(_consts[68])))
Y=kv
q:bC=Y&255
if bC==0{goto g
}
eG=bC<<2
Z= *_i32(a,uint32(eG)+uint32(_consts[69]))
eH= *_i32(a,uint32(x*24+eG)+uint32(_consts[70]))
eI= *_i32(a,uint32(l1)+uint32(_consts[48]))
eJ=int32(*_u8(a,uint32(l6)+uint32(_consts[71])))
if x!=0{goto bT
}
kw=int32(*_u8(a,uint32(w)+79))
if kw!=0{goto bU
}
eK=w+2
bV:ky=int32(*_u8(a,uint32(eK)))
eL=ky
eM=eI+eH*1768+eJ*442+15170
bW:bD=eM+eL&255*34
eN=Fn27039(m,l2+8,bD,Z)
a=m.M
kz=int32(*_u8(a,uint32(l2)+32))
if kz!=0{goto bX
}
bY:kC= *_i32(a,uint32(bC<<6+eN<<2)+uint32(_consts[72]))
*_u8(a,uint32(eA))=uint8(kC)
g:goto at
bN:kr=int32(*_u8(a,uint32(l0+eC<<2)+uint32(_consts[73])))
if kr&64!=0{goto g
}
goto bO
bP:kt=int32(*_i8(a,uint32(w)+16))
x=base.B2i32(0<kt)
goto bQ
bR:eE=1
goto bS
bT:eL=eJ
eM=eI+eH*136+20474
goto bW
bU:kx=int32(*_u8(a,uint32(w)+78))
eK=kx+25283256
goto bV
bX:bE=1
eO=Z-bE
if eO<=bE{goto bZ
}
eP=eO
b0:bF=bD+Z<<1
eQ=int32(*_u16(a,uint32(bF)))
eR=4
eS=int32(uint32(eQ)>>(uint(eR)%32))+base.B2i32(3<Z)+eR
aa=bD
bG=0
b1:ab=int32(*_u16(a,uint32(aa)))
if bG<base.I32_extend8_s(eN){goto b2
}
eT=ab-int32(uint32(ab)>>(uint(eS)%32))
b3: *_u16(a,uint32(aa))=uint16(eT)
eU=bG+1
if eP!=eU{aa=aa+2
bG=eU
goto b1
}
kA=int32(*_u16(a,uint32(bF)))
kB=kA+base.B2i32(uint32(eQ)<32)
*_u16(a,uint32(bF))=uint16(kB)
goto bY
bZ:eP=bE
goto b0
b2:eT=ab+(32768-ab)>>(uint(eS)%32)
goto b3
au:kG= *_i32(a,uint32(l1)+4072)
kH= *_i32(a,uint32(l1)+4076)
kI=int32(*_u8(a,uint32(kG+kH*l4+l5)))
ae=kI
goto k
t:kN= *_i32(a,uint32(l1)+4072)
kO= *_i32(a,uint32(l1)+4076)
kP= *_i32(a,uint32(l1)+1360)
kQ= *_i32(a,uint32(l1)+1356)
eY=int32(*_u8(a,uint32(int32(int64(kN+kO*(l4<<(uint(kP)%32)))+int64(l5<<(uint(kQ)%32))))))
if eX!=0{ad=eY
E=1
goto u
}
kR=int32(*_i8(a,uint32(ac)+16))
ad=eY
E=base.B2i32(0<kR)
goto u
av:if E!=0{goto b4
}
eZ=2
b5:bI=eZ
goto v
b4:eZ=1
goto b5
aw:e2=ad
goto ax
ay:kV= *_i32(a,uint32(l1)+4048)
kW= *_i32(a,uint32(kV))
kX=int32(*_u16(a,uint32(kW)+155))
e3=l1+l3*1336+kX&7*76+136
goto az
aF:fG=f+h*44+s*22
fH=fG+1286
fI=Fn27039(m,l2+8,fH,10)
a=m.M
le=int32(*_u8(a,uint32(l2)+32))
if le!=0{goto b6
}
b7:r=fI
goto c
aE:fz=f+h*40+s*20
fA=fz+1206
fB=Fn27039(m,l2+8,fA,9)
a=m.M
lb=int32(*_u8(a,uint32(l2)+32))
if lb!=0{goto b8
}
b9:r=fB
goto c
aD:fr=f+h*36+s*18
fs=fr+1134
ft=8
fu=Fn27039(m,l2+ft,fs,ft)
a=m.M
k8=int32(*_u8(a,uint32(l2)+32))
if k8!=0{goto ca
}
cb:r=fu
goto c
aC:fk=f+h<<5+s<<4
fl=fk+1070
fm=Fn27039(m,l2+8,fl,7)
a=m.M
k5=int32(*_u8(a,uint32(l2)+32))
if k5!=0{goto cc
}
cd:r=fm
goto c
aB:fd=f+h*28+s*14
fe=fd+1014
ff=Fn27039(m,l2+8,fe,6)
a=m.M
k2=int32(*_u8(a,uint32(l2)+32))
if k2!=0{goto ce
}
cf:r=ff
goto c
aA:e5=f+h*24+s*12
e6=e5+966
e7=Fn27039(m,l2+8,e6,5)
a=m.M
kZ=int32(*_u8(a,uint32(l2)+32))
if kZ!=0{goto cg
}
ch:r=e7
goto c
cg:bJ=e5+976
e8=int32(*_u16(a,uint32(bJ)))
e9=4
fa=int32(uint32(e8)>>(uint(e9)%32))+5
ah=e6
bK=0
ci:ai=int32(*_u16(a,uint32(ah)))
if bK<base.I32_extend8_s(e7){goto cj
}
fb=ai-int32(uint32(ai)>>(uint(fa)%32))
ck: *_u16(a,uint32(ah))=uint16(fb)
fc=bK+1
if e9!=fc{ah=ah+2
bK=fc
goto ci
}
k0=int32(*_u16(a,uint32(bJ)))
k1=k0+base.B2i32(uint32(e8)<32)
*_u16(a,uint32(bJ))=uint16(k1)
goto ch
cj:fb=ai+(32768-ai)>>(uint(fa)%32)
goto ck
ce:bL=fd+1026
fg=int32(*_u16(a,uint32(bL)))
iS=5
fh=int32(uint32(fg)>>4)+iS
aj=fe
bM=0
cl:ak=int32(*_u16(a,uint32(aj)))
if bM<base.I32_extend8_s(ff){goto cm
}
fi=ak-int32(uint32(ak)>>(uint(fh)%32))
cn: *_u16(a,uint32(aj))=uint16(fi)
fj=bM+1
if iS!=fj{aj=aj+2
bM=fj
goto cl
}
k3=int32(*_u16(a,uint32(bL)))
k4=k3+base.B2i32(uint32(fg)<32)
*_u16(a,uint32(bL))=uint16(k4)
goto cf
cm:fi=ak+(32768-ak)>>(uint(fh)%32)
goto cn
cc:bN=fk+1084
fn=int32(*_u16(a,uint32(bN)))
fo=int32(uint32(fn)>>4)+5
al=fl
bO=0
co:am=int32(*_u16(a,uint32(al)))
if bO<base.I32_extend8_s(fm){goto cp
}
fp=am-int32(uint32(am)>>(uint(fo)%32))
cq: *_u16(a,uint32(al))=uint16(fp)
fq=bO+1
if 6!=fq{al=al+2
bO=fq
goto co
}
k6=int32(*_u16(a,uint32(bN)))
k7=k6+base.B2i32(uint32(fn)<32)
*_u16(a,uint32(bN))=uint16(k7)
goto cd
cp:fp=am+(32768-am)>>(uint(fo)%32)
goto cq
ca:bP=fr+1150
fv=int32(*_u16(a,uint32(bP)))
fw=int32(uint32(fv)>>4)+5
an=fs
bQ=0
cr:ao=int32(*_u16(a,uint32(an)))
if bQ<base.I32_extend8_s(fu){goto cs
}
fx=ao-int32(uint32(ao)>>(uint(fw)%32))
ct: *_u16(a,uint32(an))=uint16(fx)
fy=bQ+1
if 7!=fy{an=an+2
bQ=fy
goto cr
}
k9=int32(*_u16(a,uint32(bP)))
la=k9+base.B2i32(uint32(fv)<32)
*_u16(a,uint32(bP))=uint16(la)
goto cb
cs:fx=ao+(32768-ao)>>(uint(fw)%32)
goto ct
b8:bR=fz+1224
fC=int32(*_u16(a,uint32(bR)))
fD=int32(uint32(fC)>>4)+5
ap=fA
bS=0
cu:aq=int32(*_u16(a,uint32(ap)))
if bS<base.I32_extend8_s(fB){goto cv
}
fE=aq-int32(uint32(aq)>>(uint(fD)%32))
cw: *_u16(a,uint32(ap))=uint16(fE)
fF=bS+1
if 8!=fF{ap=ap+2
bS=fF
goto cu
}
lc=int32(*_u16(a,uint32(bR)))
ld=lc+base.B2i32(uint32(fC)<32)
*_u16(a,uint32(bR))=uint16(ld)
goto b9
cv:fE=aq+(32768-aq)>>(uint(fD)%32)
goto cw
b6:bT=fG+1306
fJ=int32(*_u16(a,uint32(bT)))
fK=int32(uint32(fJ)>>4)+5
ar=fH
bU=0
cx:as=int32(*_u16(a,uint32(ar)))
if bU<base.I32_extend8_s(fI){goto cy
}
fL=as-int32(uint32(as)>>(uint(fK)%32))
cz: *_u16(a,uint32(ar))=uint16(fL)
fM=bU+1
if 9!=fM{ar=ar+2
bU=fM
goto cx
}
lf=int32(*_u16(a,uint32(bT)))
lg=lf+base.B2i32(uint32(fJ)<32)
*_u16(a,uint32(bT))=uint16(lg)
goto b7
cy:fL=as+(32768-as)>>(uint(fK)%32)
goto cz
aG:bV=fN+1396
fQ=int32(*_u16(a,uint32(bV)))
fR=int32(uint32(fQ)>>4)+5
at=fO
bW=0
cA:au=int32(*_u16(a,uint32(at)))
if bW<base.I32_extend8_s(fP){goto cB
}
fS=au-int32(uint32(au)>>(uint(fR)%32))
cC: *_u16(a,uint32(at))=uint16(fS)
fT=bW+1
if 10!=fT{at=at+2
bW=fT
goto cA
}
li=int32(*_u16(a,uint32(bV)))
lj=li+base.B2i32(uint32(fQ)<32)
*_u16(a,uint32(bV))=uint16(lj)
goto aH
cB:fS=au+(32768-au)>>(uint(fR)%32)
goto cC
w:f9=int32(*_i16(a,uint32(fW)+uint32(_consts[74])))
if 2<f9{goto cD
}
ga=0
cE:b1=ga+f9&65535
*_u16(a,uint32(v))=uint16(b1)
if b1&65534==0{goto A
}
gb=4
gc=(kk+gb)*(ez+gb)+16
if gc==0{goto A
}
base.MemoryFill(m,n,int32(0),gc)
A:gd=7
ge=1
ay=b1&65535-ge
F=int32(*_i16(a,uint32(ag+ay<<(uint(ge)%32))))
gf=0
if ay==gf{b2=gf
goto B
}
gg=ez<<(uint(g)%32)
lo=base.I32_div_s(gg,int32(8))
if ay<=lo{b2=1
goto B
}
lp=base.I32_div_s(gg,int32(4))
if lp<ay{goto cF
}
gh=2
cG:b2=gh
B:gi=3
gj=f+p<<6+h<<5+b2<<(uint(gi)%32)
gk=gj+1470
b3=Fn27039(m,l2+8,gk,gi)
a=m.M
lq=int32(*_u8(a,uint32(l2)+32))
if lq!=0{goto cH
}
cI:gr=b3+1
aB=F>>(uint(g)%32)
if b3<2{b9=gr
goto C
}
if F==0{goto cJ
}
gs=aB<<(uint(g)%32)
gt=7
if 9<uint32(q){goto D
}
if 1<F-gs{goto D
}
if aB<2{aC=gt
goto r
}
D:if base.B2i32(aB==0)&(int32(base.Ui32(int32(43008))>>(uint(q)%32))&1)!=0{aC=gt
goto r
}
if gs==F{goto cK
}
gu=14
cL:if int32(base.Ui32(int32(21504))>>(uint(q)%32))&1!=0{goto cM
}
gv=14
cN:aC=gv
r:gw=3
if uint32(gw)<=uint32(p){goto cO
}
gx=p
cP:aD=f+gx*420+h*210+aC*10
gy=aD+5990
b6=gr
gz= -3
cQ:gA=gz+3
if 11<uint32(gA){b9=b6
goto C
}
b7=Fn27039(m,l2+8,gy,4)
a=m.M
lt=int32(*_u8(a,uint32(l2)+32))
if lt!=0{goto cR
}
cS:gF=b7+b6
if 2<b7{b6=gF
gz=gA
goto cQ
}
b9=gF
C:ca=2
gG=int32(1)<<(uint(kb+gd)%32)
*_u8(a,uint32(n+aB<<(uint(ca)%32)+F))=uint8(b9)
gH=int32(*_u16(a,uint32(v)))
if uint32(gH)<uint32(ca){goto E
}
gI=f+p*840+h*420+1790
gJ=3
if uint32(gJ)<=uint32(p){goto cT
}
gK=p
cU:gL=f+gK*420+h*210+5990
gM=2
cb=gM<<(uint(g)%32)
aG=int32(1)<<(uint(g)%32)
gN=gH-gM
if 10<=uint32(q){goto cV
}
aH=int32(int64(aG)+int64(int32(4)))
aI=gN
cW:if aI<=0{goto cX
}
gO=3
aJ=int32(*_i16(a,uint32(ag+aI<<1)))
aK=aJ>>(uint(g)%32)
G=n+aK<<2+aJ
gP=int32(*_u8(a,uint32(G)+2))
if uint32(gO)<=uint32(gP){goto cY
}
gQ=gP
cZ:gR=3
gS=int32(int64(G)+int64(aG))
gT=int32(*_u8(a,uint32(gS+4)))
if uint32(gR)<=uint32(gT){goto c0
}
gU=gT
c1:gV=3
gW=int32(*_u8(a,uint32(G)+1))
if uint32(gV)<=uint32(gW){goto c2
}
gX=gW
c3:gY=3
gZ=int32(*_u8(a,uint32(gS+5)))
if uint32(gY)<=uint32(gZ){goto c4
}
g0=gZ
c5:g1=3
g2=int32(*_u8(a,uint32(int32(int64(G)+int64(cb))+8)))
if uint32(g1)<=uint32(g2){goto c6
}
g3=g2
c7:g4=1
g5=int32(uint32(gQ+(gU+gX+g0+g3)+g4)>>(uint(g4)%32))
if 4<=uint32(g5){goto c8
}
g6=g5
c9:g7=10
lw= *_i32(a,uint32(l6<<2)+uint32(_consts[75]))
lx=int32(*_i8(a,uint32(lw+aJ)))
cc=gI+g6*g7+lx*g7
aL=Fn27039(m,l2+8,cc,4)
a=m.M
ly=int32(*_u8(a,uint32(l2)+32))
if ly!=0{goto da
}
db:if aL<3{ck=aL
goto F
}
hc=aJ-aK<<(uint(g)%32)
if hc|aK<2{goto dc
}
hd=140
dd:he=15
hf=n+aK*aH+hc
hg=hf+1
hh=int32(*_u8(a,uint32(hg+aH)))
if uint32(he)<=uint32(hh){goto de
}
hi=hh
df:hj=15
hk=int32(*_u8(a,uint32(hg)))
if uint32(hj)<=uint32(hk){goto dg
}
hl=hk
dh:hm=15
hn=int32(*_u8(a,uint32(hf+aH)))
if uint32(hm)<=uint32(hn){goto di
}
ho=hn
dj:hp=1
hq=int32(uint32(hi+(hl+ho)+hp)>>(uint(hp)%32))
if 6<=uint32(hq){goto dk
}
hr=hq
dl:cf=gL+hd+hr*10
cg=aL
hs= -3
dm:ht=hs+3
if 11<uint32(ht){ck=cg
goto F
}
ch=Fn27039(m,l2+8,cf,4)
a=m.M
lB=int32(*_u8(a,uint32(l2)+32))
if lB!=0{goto dn
}
do:hy=ch+cg
if 2<ch{cg=hy
hs=ht
goto dm
}
ck=hy
F: *_u8(a,uint32(G))=uint8(ck)
aI=aI-1
goto cW
aI:f1=4
bY=fY+382
f2=int32(*_u16(a,uint32(bY)))
f3=int32(uint32(f2)>>(uint(f1)%32))+f1
av=fZ
bZ=0
dp:aw=int32(*_u16(a,uint32(av)))
if bZ<base.I32_extend8_s(f0){goto dq
}
f4=aw-int32(uint32(aw)>>(uint(f3)%32))
dr: *_u16(a,uint32(av))=uint16(f4)
f5=bZ+1
if 1!=f5{av=av+2
bZ=f5
goto dp
}
ll=int32(*_u16(a,uint32(bY)))
lm=ll+base.B2i32(uint32(f2)<32)
*_u16(a,uint32(bY))=uint16(lm)
goto aJ
dq:f4=aw+(32768-aw)>>(uint(f3)%32)
goto dr
aK:f6=fX<<(uint(bX-fX)%32)
goto aL
aN:f7=int32(1)<<(uint(ax)%32)
goto aO
cD:ga=f8
goto cE
cF:gh=3
goto cG
cH:b4=gj+1476
gl=int32(*_u16(a,uint32(b4)))
gm=4
gn=int32(uint32(gl)>>(uint(gm)%32))+gm
az=gk
b5=0
ds:aA=int32(*_u16(a,uint32(az)))
if b5<base.I32_extend8_s(b3){goto dt
}
gp=aA-int32(uint32(aA)>>(uint(gn)%32))
du: *_u16(a,uint32(az))=uint16(gp)
gq=b5+1
if 2!=gq{az=az+2
b5=gq
goto ds
}
lr=int32(*_u16(a,uint32(b4)))
ls=lr+base.B2i32(uint32(gl)<32)
*_u16(a,uint32(b4))=uint16(ls)
goto cI
dt:gp=aA+(32768-aA)>>(uint(gn)%32)
goto du
cJ:aC=0
goto r
cK:gu=7
goto cL
cM:gv=gu
goto cN
cO:gx=gw
goto cP
cR:gB=int32(*_u16(a,uint32(aD)+uint32(_consts[76])))
gC=int32(uint32(gB)>>4)+5
aE=gy
b8=0
dv:aF=int32(*_u16(a,uint32(aE)))
if b8<base.I32_extend8_s(b7){goto dw
}
gD=aF-int32(uint32(aF)>>(uint(gC)%32))
dx: *_u16(a,uint32(aE))=uint16(gD)
gE=b8+1
if 3!=gE{aE=aE+2
b8=gE
goto dv
}
lu=int32(*_u16(a,uint32(aD)+uint32(_consts[76])))
lv=lu+base.B2i32(uint32(gB)<32)
*_u16(a,uint32(aD)+uint32(_consts[76]))=uint16(lv)
goto cS
dw:gD=aF+(32768-aF)>>(uint(gC)%32)
goto dx
E:a1=0
h3=a1-gG
h4=gG-1
h5=f+h*18+base.I32_extend8_s(j)*6
h6=h5+930
y=a1
N=a1
O=a1
dy:mi=int32(*_u16(a,uint32(v)))
if uint32(mi)<=uint32(y){goto dz
}
ia=ag+y<<1
P=int32(*_i16(a,uint32(ia)))
a3=int32(*_u8(a,uint32(n+P>>(uint(g)%32)<<2+P)))
if a3!=0{goto dA
}
iy=N
iz=O
dB:y=y+1
N=iy
O=iz
goto dy
cT:gK=gJ
goto cU
G:hA= -1
aR=hz
dC:if aR<0{goto E
}
o=int32(*_i16(a,uint32(ag+aR<<1)))
H=o>>(uint(g)%32)
hB=H<<2
l=n+hB+o
lE=int32(*_u8(a,uint32(l)+1))
lF=int32(*_u8(a,uint32(lE)+uint32(_consts[77])))
hC=int32(int64(l)+int64(aG))
lG=int32(*_u8(a,uint32(hC+4)))
lH=int32(*_u8(a,uint32(lG)+uint32(_consts[77])))
cl=lF+lH
switch af{case 0:goto dD
default:case 2:goto dE
}
lQ=int32(*_u8(a,uint32(int32(int64(l)+int64(int32(3)<<(uint(g)%32)))+12)))
lR=int32(*_u8(a,uint32(lQ)+uint32(_consts[77])))
lS=int32(*_u8(a,uint32(int32(int64(l)+int64(cb))+8)))
lT=int32(*_u8(a,uint32(lS)+uint32(_consts[77])))
cm=int32(int64(l)+int64(int32(4)<<(uint(g)%32)))+16
cn=lR+(cl+lT)
H:co=0
if o|af==co{I=co
goto h
}
hD=4
lU=int32(*_u8(a,uint32(cm)))
lV=int32(*_u8(a,uint32(lU)+uint32(_consts[77])))
hE=1
hF=int32(uint32(cn+lV+hE)>>(uint(hE)%32))
if uint32(hD)<=uint32(hF){goto dF
}
aS=hF
dG:switch af{case 0:goto dH
case 1:goto dI
case 2:goto dJ
default:I=co
}
h:cp=gI+I*10
aT=Fn27039(m,l2+8,cp,4)
a=m.M
l7=int32(*_u8(a,uint32(l2)+32))
if l7!=0{goto dK
}
dL:if aT<3{cA=aT
goto I
}
hK=H<<(uint(g)%32)
hL=o-hK
hM=hL+H*aQ
hN=aQ+n+hM
ma=int32(*_u8(a,uint32(hN)))
cs=hM+n
mb=int32(*_u8(a,uint32(cs+1)))
aW=ma+mb
switch af{case 0:goto dM
case 1:goto dN
case 2:goto dO
default:K=aW
}
i:L=K+14
j:cv=gL+L*10
cw=aT
hW= -3
dP:hX=hW+3
if 11<uint32(hX){cA=cw
goto I
}
cx=Fn27039(m,l2+8,cv,4)
a=m.M
mf=int32(*_u8(a,uint32(l2)+32))
if mf!=0{goto dQ
}
dR:h2=cx+cw
if 2<cx{cw=h2
hW=hX
goto dP
}
cA=h2
I: *_u8(a,uint32(l))=uint8(cA)
aR=aR-1
goto dC
cV:hz=gN
aQ=int32(int64(aG)+int64(int32(4)))
goto G
cX:hz=0
aQ=aH
goto G
cY:gQ=gO
goto cZ
c0:gU=gR
goto c1
c2:gX=gV
goto c3
c4:g0=gY
goto c5
c6:g3=g1
goto c7
c8:g6=4
goto c9
da:cd=cc+8
g8=int32(*_u16(a,uint32(cd)))
g9=int32(uint32(g8)>>4)+5
aM=cc
ce=0
dS:aN=int32(*_u16(a,uint32(aM)))
if ce<base.I32_extend8_s(aL){goto dT
}
ha=aN-int32(uint32(aN)>>(uint(g9)%32))
dU: *_u16(a,uint32(aM))=uint16(ha)
hb=ce+1
if 3!=hb{aM=aM+2
ce=hb
goto dS
}
lz=int32(*_u16(a,uint32(cd)))
lA=lz+base.B2i32(uint32(g8)<32)
*_u16(a,uint32(cd))=uint16(lA)
goto db
dT:ha=aN+(32768-aN)>>(uint(g9)%32)
goto dU
dc:hd=70
goto dd
de:hi=he
goto df
dg:hl=hj
goto dh
di:ho=hm
goto dj
dk:hr=6
goto dl
dn:ci=cf+8
hu=int32(*_u16(a,uint32(ci)))
hv=int32(uint32(hu)>>4)+5
aO=cf
cj=0
dV:aP=int32(*_u16(a,uint32(aO)))
if cj<base.I32_extend8_s(ch){goto dW
}
hw=aP-int32(uint32(aP)>>(uint(hv)%32))
dX: *_u16(a,uint32(aO))=uint16(hw)
hx=cj+1
if 3!=hx{aO=aO+2
cj=hx
goto dV
}
lC=int32(*_u16(a,uint32(ci)))
lD=lC+base.B2i32(uint32(hu)<32)
*_u16(a,uint32(ci))=uint16(lD)
goto do
dW:hw=aP+(32768-aP)>>(uint(hv)%32)
goto dX
dE:lM=int32(*_u8(a,uint32(l)+3))
lN=int32(*_u8(a,uint32(lM)+uint32(_consts[77])))
lO=int32(*_u8(a,uint32(l)+2))
lP=int32(*_u8(a,uint32(lO)+uint32(_consts[77])))
cm=l+4
cn=lN+(cl+lP)
goto H
dD:lI=int32(*_u8(a,uint32(int32(int64(l)+int64(cb))+8)))
lJ=int32(*_u8(a,uint32(lI)+uint32(_consts[77])))
lK=int32(*_u8(a,uint32(hC+5)))
lL=int32(*_u8(a,uint32(lK)+uint32(_consts[77])))
cm=l+2
cn=lJ+(cl+lL)
goto H
dF:aS=hD
goto dG
dJ:lZ= *_i32(a,uint32(o&int32(int64(hA<<(uint(g)%32))^int64(hA))<<2)+uint32(_consts[78]))
I=lZ+aS
goto h
dI:lY= *_i32(a,uint32(hB)+uint32(_consts[78]))
I=lY+aS
goto h
dH:lW= *_i32(a,uint32(l6<<2)+uint32(_consts[75]))
lX=int32(*_i8(a,uint32(lW+o)))
I=aS+lX
goto h
dK:cq=cp+8
hG=int32(*_u16(a,uint32(cq)))
hH=int32(uint32(hG)>>4)+5
aU=cp
cr=0
dY:aV=int32(*_u16(a,uint32(aU)))
if cr<base.I32_extend8_s(aT){goto dZ
}
hI=aV-int32(uint32(aV)>>(uint(hH)%32))
d0: *_u16(a,uint32(aU))=uint16(hI)
hJ=cr+1
if 3!=hJ{aU=aU+2
cr=hJ
goto dY
}
l8=int32(*_u16(a,uint32(cq)))
l9=l8+base.B2i32(uint32(hG)<32)
*_u16(a,uint32(cq))=uint16(l9)
goto dL
dZ:hI=aV+(32768-aV)>>(uint(hH)%32)
goto d0
s:L=cu+7
goto j
dO:hT=6
me=int32(*_u8(a,uint32(cs+2)))
hU=1
hV=int32(uint32(aW+me+hU)>>(uint(hU)%32))
if uint32(hT)<=uint32(hV){goto d1
}
aY=hV
d2:if o==0{L=aY
goto j
}
if o==hK{cu=aY
goto s
}
K=aY
goto i
dN:hQ=6
md=int32(*_u8(a,uint32(cs+aQ<<1)))
hR=1
hS=int32(uint32(aW+md+hR)>>(uint(hR)%32))
if uint32(hQ)<=uint32(hS){goto d3
}
aX=hS
d4:if o==0{L=aX
goto j
}
if H==0{cu=aX
goto s
}
K=aX
goto i
dM:hO=6
ct=1
mc=int32(*_u8(a,uint32(hN+ct)))
hP=int32(uint32(aW+mc+ct)>>(uint(ct)%32))
if uint32(hO)<=uint32(hP){goto d5
}
J=hP
d6:if o==0{L=J
goto j
}
if 1<H{K=J
goto i
}
if 1<hL{K=J
goto i
}
cu=J
goto s
d5:J=hO
goto d6
d3:aX=hQ
goto d4
d1:aY=hT
goto d2
dQ:cy=cv+8
hY=int32(*_u16(a,uint32(cy)))
hZ=int32(uint32(hY)>>4)+5
aZ=cv
cz=0
d7:a0=int32(*_u16(a,uint32(aZ)))
if cz<base.I32_extend8_s(cx){goto d8
}
h0=a0-int32(uint32(a0)>>(uint(hZ)%32))
d9: *_u16(a,uint32(aZ))=uint16(h0)
h1=cz+1
if 3!=h1{aZ=aZ+2
cz=h1
goto d7
}
mg=int32(*_u16(a,uint32(cy)))
mh=mg+base.B2i32(uint32(hY)<32)
*_u16(a,uint32(cy))=uint16(mh)
goto dR
d8:h0=a0+(32768-a0)>>(uint(hZ)%32)
goto d9
dz:h7=7
if h7<=O{goto ea
}
a2=O
eb:if N!=0{goto ec
}
h8=a2
ed:if N<0{goto ee
}
h9=h8
ef:t=h9&255
goto l
ea:a2=h7
goto eb
ec:h8=a2+16
goto ed
ee:h9=a2|8
goto ef
dA:ib=int32(*_u16(a,uint32(v)+2))
if P<ib{goto eg
}
ic=P
eh: *_u16(a,uint32(v)+2)=uint16(ic)
if y==0{goto ei
}
mm=Fn27037(m,l2+8)
a=m.M
ik=mm
ej:if 15<=uint32(a3){goto ek
}
a6=a3
el:io=ik&255
if io!=0{goto em
}
ip=a6
en:iq=a6&1048575
ir=int32(*_i16(a,uint32(ia)))
is=int32(*_i16(a,uint32(j6&gd<<2+(l3*1336+l1)+96+base.B2i32(ir!=0)<<1)))
if y!=0{goto eo
}
it=ip
ep:if e4!=0{goto eq
}
iu=is
er:iv=int32(uint32(iu*iq&16777215)>>(uint(int32(base.Ui32(int32(400920))>>(uint(l6)%32))&C+int32(base.Ui32(int32(6160))>>(uint(l6)%32))&C)%32))
if io!=0{goto es
}
a7=iv
et:if a7<h4{goto eu
}
iw=h4
ev:if a7<h3{goto ew
}
ix=iw
ex: *_i32(a,uint32(j8+j7<<(uint(ca)%32)+P<<2))=ix
iy=it
iz=iq+O
goto dB
eg:ic=ib
goto eh
ei:id=Fn27039(m,l2+8,h6,2)
a=m.M
mj=int32(*_u8(a,uint32(l2)+32))
if mj!=0{goto ey
}
ez:ik=id
goto ej
ey:ie=4
cB=h5+934
ig=int32(*_u16(a,uint32(cB)))
ih=int32(uint32(ig)>>(uint(ie)%32))+ie
a4=h6
cC=0
eA:a5=int32(*_u16(a,uint32(a4)))
if cC<base.I32_extend8_s(id){goto eB
}
ii=a5-int32(uint32(a5)>>(uint(ih)%32))
eC: *_u16(a,uint32(a4))=uint16(ii)
ij=cC+1
if 1!=ij{a4=a4+2
cC=ij
goto eA
}
mk=int32(*_u16(a,uint32(cB)))
ml=mk+base.B2i32(uint32(ig)<32)
*_u16(a,uint32(cB))=uint16(ml)
goto ez
eB:ii=a5+(32768-a5)>>(uint(ih)%32)
goto eC
ek:Q= -1
cD=0
J:if cD!=0{goto eD
}
in=Fn27037(m,l2+8)
a=m.M
cG=Q+1
if uint32(cG)<20{Q=cG
cD=in
goto J
}
mo= *_i32(a,uint32(l1)+uint32(_consts[79]))
Fn26098(m,mo,7,9138327,0)
a=m.M
mp=m.ExcPending
if mp!=0{goto eE
}
Q=cG
cD=in
goto J
eF:a6=cF+a3-1
goto el
eD:il=0
if il<Q{goto eG
}
im=il
eH:cE=im
cF=1
eI:if cE==0{goto eF
}
mn=Fn27037(m,l2+8)
a=m.M
cE=cE-1
cF=mn+cF<<1
goto eI
eG:im=Q
goto eH
eE:return
em:ip=0-a6
goto en
eo:it=N
goto ep
eq:mq=int32(*_u8(a,uint32(ir+e4)))
iu=(mq*is+16)>>5
goto er
es:a7=0-iv
goto et
eu:iw=a7
goto ev
ew:ix=h3
goto ex
n:if R==0{goto o
}
base.MemoryFill(m,cH,t,R)
goto o
by:if u==0{goto n
}
base.MemoryFill(m,a8,int32(0),u)
goto n
bz:mt=int32(*_u8(a,uint32(i)+uint32(_consts[80])))
mu= *_i32(a,uint32(l1+l3*1336+20))
iC=(mt+iB>>(uint(mu+3)%32))>>2-l5
if u<iC{goto eJ
}
S=iC
eK:if S!=0{goto eL
}
eM:iD=u-S
if iD==0{goto m
}
base.MemoryFill(m,S+a8,int32(0),iD)
goto m
eJ:S=u
goto eK
eL:base.MemoryFill(m,a8,t,S)
goto eM
bA:T=R
goto bB
bC:base.MemoryFill(m,cH,t,T)
goto bD
f:m.G0=n+1312
return
bE:my=int32(*_i8(a,uint32(V)+16))
if my<=0{goto f
}
goto bF
bG:mC= *_i32(a,uint32(l1)+4072)
mD= *_i32(a,uint32(l1)+4076)
mE=int32(*_u8(a,uint32(mC+mD*l4+l5)))
bb=mE
goto p
x:mJ= *_i32(a,uint32(l1)+4072)
mK= *_i32(a,uint32(l1)+4076)
mL= *_i32(a,uint32(l1)+1360)
mM= *_i32(a,uint32(l1)+1356)
iK=int32(*_u8(a,uint32(int32(int64(mJ+mK*(l4<<(uint(mL)%32)))+int64(l5<<(uint(mM)%32))))))
if iJ!=0{ba=iK
U=1
goto y
}
mN=int32(*_i8(a,uint32(a9)+16))
ba=iK
U=base.B2i32(0<mN)
goto y
bH:if U!=0{goto eN
}
iL=2
eO:cJ=iL
goto z
eN:iL=1
goto eO
bI:iO=ba
goto bJ
bM:mT= *_i32(a,uint32(l1)+4072)
*_u8(a,uint32(mT+cK+bc))=uint8(mQ)
bc=bc+4
goto bL
}
func Fn32002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var R,bm,b,bn,bo,S,bp,G,H,T,f,U,bq,c,br,V int32
var k,W,X,Y,e,I,bs,u,J,bt,Z,aa,l,ab,ac,v int32
var K,ad,bu,ae,bv,af,ag,w,ah,q,ai,aj,ak,al,bw,L int32
var n,am,an,bx,o,r,ao,ap,by,bz,aq,ar,as,at,bA,bB int32
var au,av,bC,aw,bD,bE,bF,ax,bG,bH,s,t,ay,h,x,az int32
var bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX int32
var bY,bZ,aA,b0,b1,b2,b3,b4,b5,b6,b7,b8,i,y,aB,b9 int32
var ca,cb,cc,d,cd,aC,ce,aD,cf,aE,cg,aF,ch,aG,ci,aH int32
var cj,aI,ck,aJ,cl,aK,cm,aL,cn,aM,co,aN,cp,aO,cq,aP int32
var cr,aQ,cs,aR,aS,aT,ct,cu,cv,cw,z,cx,aU,aV,cy,aW int32
var aX,aY,aZ,a0,a1,a2,a3,g,A,a4,a5,cz,cA,cB,cC,a6 int32
var a7,a8,a9,cD,cE,B,cF,p,cG,cH,cI,N,cJ,C,ba,bb int32
var cK,cL,bc,bd,be,bf,D,cM,cN,bg,O,bh,cO,bi,cP,P int32
var cQ,cR,Q,cS,cT,cU,cV,j,E,bj,cW,cX,cY,cZ,F,bk int32
var bl,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=by,bA,bD,bG,bM,b5,b7,cH,cM,cQ,cU,c4,c6,c8,da,dc
R=0
bm=m.G0
b=bm-464
m.G0=b
bn= *_i32(a,uint32(l3))
if R<bn{goto r
}
S= *_i32(a,uint32(l1)+uint32(_consts[81]))
if 0<S{goto s
}
G=2
*_u16(a,uint32(b)+268)=uint16(G)
H=26254004
*_i32(a,uint32(b)+264)=H
*_u16(a,uint32(b)+204)=uint16(G)
*_i32(a,uint32(b)+200)=H
T=0
*_i32(a,uint32(b)+196)=T
f=b+132
U=b+196
bq=m.G0
c=bq-80
m.G0=c
*_u16(a,uint32(c)+16)=uint16(G)
*_i32(a,uint32(c)+12)=H
br= *_i32(a,uint32(l2)+8)
V=int32(*_i16(a,uint32(l2)+4))
if V<T{goto t
}
k=V>>5
u:if 0<k{goto v
}
w:h=c+12
*_i32(a,uint32(f))=26254004
x=int32(*_i16(a,uint32(h)+4))
*_u16(a,uint32(f)+4)=uint16(x)
if x&2!=0{goto x
}
bI= *_i32(a,uint32(h)+16)
*_i32(a,uint32(f)+16)=bI
bJ= *_i32(a,uint32(h)+12)
*_i32(a,uint32(f)+12)=bJ
if x<0{goto y
}
z:bL=1
*_u16(a,uint32(h)+4)=uint16(bL)
*_i64(a,uint32(h)+12)=0
d:bM=Fn35521(m,c+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
m.G0=c+80
bO= *_i32(a,uint32(l3))
if 0<bO{goto A
}
bQ=2
*_u16(a,uint32(b)+204)=uint16(bQ)
bR= *_i32(a,uint32(l1)+44)
bS= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+328)=25840716
base.MemoryFill(m,b+396,int32(0),int32(65))
Fn31995(m,bR,b+132,bS,b+328)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(b)+128)=0
bU= *_i32(a,uint32(l1)+44)
bV= *_i32(a,uint32(l1)+48)
bW=Fn32003(m,l1,bU,-1,bV,l3,b+128)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l3))
if 0<bY{goto B
}
aA= *_i32(a,uint32(l1)+48)
b0= *_i32(a,uint32(aA)+4)
if b0!=0{goto i
}
b1= *_i32(a,uint32(aA)+8)
if b1!=0{goto i
}
b2= *_i32(a,uint32(b)+128)
b3= *_i32(a,uint32(b)+196)
Fn32004(m,b+328,l1,bW,b2,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn35529(m,b+200,b+328)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn35521(m,b+328)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
i=b+200
*_i32(a,uint32(l0))=26254004
y=int32(*_i16(a,uint32(i)+4))
*_u16(a,uint32(l0)+4)=uint16(y)
if y&2!=0{goto C
}
b9= *_i32(a,uint32(i)+16)
*_i32(a,uint32(l0)+16)=b9
ca= *_i32(a,uint32(i)+12)
*_i32(a,uint32(l0)+12)=ca
if y<0{goto D
}
E:cc=1
*_u16(a,uint32(i)+4)=uint16(cc)
*_i64(a,uint32(i)+12)=0
b:c8=Fn35521(m,b+132)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da=Fn35521(m,b+200)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc=Fn35521(m,b+264)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
j:m.G0=b+464
return
r:bo=2
*_u16(a,uint32(l0)+4)=uint16(bo)
*_i32(a,uint32(l0))=26254004
goto j
s:bp=2
*_u16(a,uint32(l0)+4)=uint16(bp)
*_i32(a,uint32(l3))=S
*_i32(a,uint32(l0))=26254004
goto j
t:k=br
goto u
v:W=1
X=k-W
Y=l2+6
e=0
I=R
F:bs= *_i32(a,uint32(l2)+8)
u=int32(*_i16(a,uint32(l2)+4))
if u<0{goto G
}
J=u>>5
H:if uint32(J)<=uint32(e){l=65535
goto k
}
bt= *_i32(a,uint32(l2)+16)
if u&2!=0{goto I
}
Z=bt
J:aa=int32(*_u16(a,uint32(e<<1+Z)))
if aa!=39{l=aa
goto k
}
s=e
t=base.B2i32(I&255==0)
e:ay=s+1
if ay<k{e=ay
I=t
goto F
}
goto w
k:if I&255!=0{s=e
t=1
goto e
}
switch l-67{case 0:goto K
case 1,2,3,4,5,6:goto l
case 7:goto L
default:}
if l!=106{goto l
}
K:ab=1
if k<=e+ab{goto M
}
ac=2
v=0
K=e<<1+ac
N:ad=e+v
if uint32(ad+1)<uint32(J){goto O
}
af=65535
P:if af&65535!=l{w=v
ah=ad
goto Q
}
ag=v+1
if e+(W-k)+ag!=0{v=ag
K=K+2
goto N
}
w=X-e
ah=X
Q:q=1
if uint32(w)<=uint32(q){goto R
}
ai=int32(uint32(w)>>(uint(q)%32))+3
S:aj=ah
ak=w&q+q
al=ai
T:if l==106{goto U
}
L= *_i32(a,uint32(l1)+uint32(_consts[82]))
switch L+1{case 0:goto V
default:case 2,9,10:n=72
goto m
case 3,7,8:goto W
case 4:an=107
goto X
}
n=104
m:if 9<uint32(L){goto Y
}
am=int32(1)<<(uint(L)%32)
if am&336!=0{goto Z
}
if am&672!=0{o=n
r=66
goto f
}
an=n
X:o=an
r=97
f:ao=o&65535
if ao==72{goto n
}
if ao==107{goto n
}
ap=al+1
aa: *_u16(a,uint32(c)+78)=uint16(r)
by=Fn35502(m,c+12,c+78,0,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
aq=1
ar=ap-aq
if uint32(aq)<uint32(ar){ap=ar
goto aa
}
n:as=ak+1
ab: *_u16(a,uint32(c)+78)=uint16(o)
at=0
bA=Fn35502(m,c+12,c+78,at,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
au=1
av=as-au
if uint32(au)<uint32(av){as=av
goto ab
}
s=aj
t=at
goto e
G:J=bs
goto H
I:Z=Y
goto J
l: *_u16(a,uint32(c)+78)=uint16(l)
ax=0
bG=Fn35502(m,c+12,c+78,ax,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
s=e
t=ax
goto e
L:bC=72
*_u16(a,uint32(c)+78)=uint16(bC)
aw=0
bD=Fn35502(m,c+12,c+78,aw,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(U))
*_i32(a,uint32(U))=bF|2
s=e
t=aw
goto e
M:aj=e
ak=ab
al=1
goto T
O:bu= *_i32(a,uint32(l2)+16)
if u&ac!=0{goto ac
}
ae=bu
ad:bv=int32(*_u16(a,uint32(ae+K)))
af=bv
goto P
ac:ae=Y
goto ad
R:ai=q
goto S
U:bw=int32(*_u16(a,uint32(l1)+uint32(_consts[83])))
o=bw
r=97
goto f
Z:o=n
r=98
goto f
V:bx=2
*_u16(a,uint32(f)+4)=uint16(bx)
*_i32(a,uint32(l3))=3
*_i32(a,uint32(f))=26254004
goto d
W:n=75
goto m
Y:o=n
r=97
goto f
a:return
x:if f==h{goto d
}
az=x>>5<<1
if az==0{goto d
}
base.MemoryCopy(m,b+138,c+18,az)
goto d
y:bK= *_i32(a,uint32(h)+8)
*_i32(a,uint32(f)+8)=bK
goto z
A:bP=2
*_u16(a,uint32(l0)+4)=uint16(bP)
*_i32(a,uint32(l0))=26254004
goto b
B:bZ=2
*_u16(a,uint32(l0)+4)=uint16(bZ)
*_i32(a,uint32(l0))=26254004
goto b
i:d= *_i32(a,uint32(l1)+44)
cd= *_i32(a,uint32(d)+8)
aC=0
ce= *_i32(a,uint32(d)+12)
if ce!=0{goto ae
}
aD=aC
af:cf= *_i32(a,uint32(d)+16)
if cf!=0{goto ag
}
aE=0
ah:cg= *_i32(a,uint32(d)+20)
if cg!=0{goto ai
}
aF=0
aj:ch= *_i32(a,uint32(d)+24)
if ch!=0{goto ak
}
aG=0
al:ci= *_i32(a,uint32(d)+28)
if ci!=0{goto am
}
aH=0
an:cj= *_i32(a,uint32(d)+32)
if cj!=0{goto ao
}
aI=0
ap:ck= *_i32(a,uint32(d)+36)
if ck!=0{goto aq
}
aJ=0
ar:cl= *_i32(a,uint32(d)+40)
if cl!=0{goto as
}
aK=0
at:cm= *_i32(a,uint32(d)+44)
if cm!=0{goto au
}
aL=0
av:cn= *_i32(a,uint32(d)+48)
if cn!=0{goto aw
}
aM=0
ax:co= *_i32(a,uint32(d)+52)
if co!=0{goto ay
}
aN=0
az:cp= *_i32(a,uint32(d)+56)
if cp!=0{goto aA
}
aO=0
aB:cq= *_i32(a,uint32(d)+60)
if cq!=0{goto aC
}
aP=0
aD:cr= *_i32(a,uint32(d)+64)
if cr!=0{goto aE
}
aQ=0
aF:cs= *_i32(a,uint32(d)+68)
if cs!=0{goto aG
}
aR=0
aH:aS=base.B2i32(cd!=aC)|aD|aE|aF|aG|aH|aI|aJ|aK|aL|aM|aN|aO|aP|aQ|aR
aT= *_i32(a,uint32(b)+196)
Fn32005(m,b- -64,l1,aS&1023,aT,l3)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn32005(m,b,l1,aS&64512,aT,l3)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(l3))
if 0<cv{goto aI
}
z=int32(*_i16(a,uint32(b)+4))
cx= *_i32(a,uint32(b)+72)
aU=int32(*_i16(a,uint32(b)+68))
if aU<0{goto aJ
}
aV=aU>>5
aK:if aV!=0{goto aL
}
aW= *_i32(a,uint32(b)+8)
aX=z>>5
if z<0{goto aM
}
aY=aX
aN:if aY!=0{goto aO
}
aZ=int32(*_u16(a,uint32(b)+204))
if aZ&1!=0{goto aP
}
a0=aZ&30
aQ: *_u16(a,uint32(b)+204)=uint16(a0)
a1=aW
a2=aX
aR:if z<0{goto aS
}
a3=a2
aT:if a3==0{goto aU
}
*_i32(a,uint32(l3))=0
a6=int32(*_u16(a,uint32(b)+204))
if a6&1!=0{goto aV
}
a7=a6&30
aW: *_u16(a,uint32(b)+204)=uint16(a7)
a8=3
a9= *_i32(a,uint32(l1)+44)
cD=int32(*_u8(a,uint32(a9)+123))
switch cD-a8{case 0:goto aX
case 1:goto aY
default:B=a8
}
o:cF=m.G0
p=cF-16
m.G0=p
cG=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if cG==0{goto aZ
}
a0:bi=28247040
cP= *_i32(a,uint32(l3))
if 0<cP{P=bi
goto p
}
if 4<=uint32(B){goto a1
}
P=l1+B<<6+4152
p:m.G0=p+16
cQ=Fn35527(m,b+264,P)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Q=2
*_u16(a,uint32(b)+336)=uint16(Q)
*_i32(a,uint32(b)+332)=26254004
Fn34828(m,b+328,b+264,Q,Q,l3)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
Fn34831(m,b+328,b,b- -64,b+200,l3)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU=Fn34827(m,b+328)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
j=b+200
*_i32(a,uint32(l0))=26254004
E=int32(*_i16(a,uint32(j)+4))
*_u16(a,uint32(l0)+4)=uint16(E)
if E&2!=0{goto a2
}
cW= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l0)+16)=cW
cX= *_i32(a,uint32(j)+12)
*_i32(a,uint32(l0)+12)=cX
if E<0{goto a3
}
a4:cZ=1
*_u16(a,uint32(j)+4)=uint16(cZ)
*_i64(a,uint32(j)+12)=0
c:c4=Fn35521(m,b)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=Fn35521(m,b- -64)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto b
C:if l0==i{goto b
}
aB=y>>5<<1
if aB==0{goto b
}
base.MemoryCopy(m,l0+6,b+206,aB)
goto b
D:cb= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l0)+8)=cb
goto E
ae:aD=2
goto af
ag:aE=4
goto ah
ai:aF=8
goto aj
ak:aG=16
goto al
am:aH=32
goto an
ao:aI=64
goto ap
aq:aJ=128
goto ar
as:aK=256
goto at
au:aL=512
goto av
aw:aM=1024
goto ax
ay:aN=2048
goto az
aA:aO=4096
goto aB
aC:aP=8192
goto aD
aE:aQ=16384
goto aF
aG:aR=32768
goto aH
aI:cw=2
*_u16(a,uint32(l0)+4)=uint16(cw)
*_i32(a,uint32(l0))=26254004
goto c
aO: *_i32(a,uint32(l0))=26254004
F=int32(*_i16(a,uint32(b)+4))
*_u16(a,uint32(l0)+4)=uint16(F)
if F&2!=0{goto a5
}
c0= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+16)=c0
c1= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+12)=c1
if F<0{goto a6
}
a7:c3=1
*_u16(a,uint32(b)+4)=uint16(c3)
*_i64(a,uint32(b)+12)=0
g:goto c
aJ:aV=cx
goto aK
aL:cy= *_i32(a,uint32(b)+8)
a1=cy
a2=z>>5
goto aR
aM:aY=aW
goto aN
aP:a0=2
goto aQ
aS:a3=a1
goto aT
aU:g=b- -64
*_i32(a,uint32(l0))=26254004
A=int32(*_i16(a,uint32(g)+4))
*_u16(a,uint32(l0)+4)=uint16(A)
if A&2!=0{goto a8
}
cz= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l0)+16)=cz
cA= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0)+12)=cA
if A<0{goto a9
}
ba:cC=1
*_u16(a,uint32(g)+4)=uint16(cC)
*_i64(a,uint32(g)+12)=0
h:goto c
a8:if l0==g{goto h
}
a4=A>>5<<1
if a4==0{goto h
}
a5=6
base.MemoryCopy(m,l0+a5,g+a5,a4)
goto h
a9:cB= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l0)+8)=cB
goto ba
aV:a7=2
goto aW
aX:B=2
goto o
aY:cE=int32(*_i8(a,uint32(a9)+126))
B=base.B2i32(cE<=0)
goto o
aZ: *_i32(a,uint32(p)+12)=25839218
cH=28247040
cI=8
*(*uint16)(unsafe.Add(a,_consts[85]))=uint16(cI)
*(*int32)(unsafe.Add(a,_consts[86]))=26254004
N= *_i32(a,uint32(p+12))
if N==0{goto bb
}
C=Fn35766(m,N)
a=m.M
ba=int32(*(*uint16)(unsafe.Add(a,_consts[85])))
if C<=1023{goto bc
}
*(*int32)(unsafe.Add(a,_consts[87]))=C
bb=ba| -32
bd: *(*int32)(unsafe.Add(a,_consts[88]))=N
*(*uint16)(unsafe.Add(a,_consts[85]))=uint16(bb)
*(*int32)(unsafe.Add(a,_consts[89]))=C+1
be:cK= *_i32(a,uint32(p)+12)
*_i32(a,uint32(p)+8)=cK
cL=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if cL!=0{goto q
}
bc= *(*int32)(unsafe.Add(a,_consts[91]))
if bc==0{goto bf
}
be=bc
bg:bf= *(*int32)(unsafe.Add(a,_consts[92]))
if bf==32{goto bh
}
bg=be
O=bf
bi: *(*int32)(unsafe.Add(a,_consts[92]))=O+1
bh=bg+O<<2
*_i32(a,uint32(bh+132))=0
*_i32(a,uint32(bh+4))=20639
q:cO=1
*(*uint8)(unsafe.Add(a,_consts[84]))=uint8(cO)
goto a0
bb:cJ=2
*(*uint16)(unsafe.Add(a,_consts[85]))=uint16(cJ)
goto be
bc:bb=ba&31|C<<5
goto bd
bf:bd=28254756
*(*int32)(unsafe.Add(a,_consts[91]))=bd
be=bd
goto bg
bh:D=Fn38024(m,260,1)
a=m.M
if D==0{goto q
}
cM=28254744
cN= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(D))=cN
*(*int32)(unsafe.Add(a,_consts[91]))=D
bg=D
O=0
goto bi
a1: *_i32(a,uint32(l3))=1
P=bi
goto p
a2:if l0==j{goto c
}
bj=E>>5<<1
if bj==0{goto c
}
base.MemoryCopy(m,l0+6,b+206,bj)
goto c
a3:cY= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l0)+8)=cY
goto a4
a5:if l0==b{goto g
}
bk=F>>5<<1
if bk==0{goto g
}
bl=6
base.MemoryCopy(m,l0+bl,b+bl,bk)
goto g
a6:c2= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+8)=c2
goto a7
}
func Fn33165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bZ,iQ,fd,b,iR,fe,ff,d,c,b0,b1,aB,b2,b3,K,bA int32
var fg,fh,iS,fi,fj,fk,fl,iT,cX,fm,fn,fo,cY,iU,fp,fq int32
var b4,aC,h,bB,cZ,c0,iV,aD,iW,b5,L,N,aE,fr,fs,aF int32
var c1,iX,ft,iY,iZ,fu,aG,bC,i0,fv,fw,c2,fx,fy,c3,c4 int32
var c5,i1,fz,fA,fB,i2,n,O,c6,fC,b6,i,aH,b7,b8,P int32
var bD,fD,fE,i3,fF,fG,fH,fI,i4,c7,fJ,fK,fL,c8,i5,fM int32
var fN,b9,aI,j,bE,c9,i6,aJ,i7,ca,Q,R,aK,fO,fP,aL int32
var da,i8,fQ,i9,ja,fR,aM,bF,jb,fS,fT,db,fU,fV,dc,dd int32
var de,jc,fW,fX,fY,jd,o,S,df,fZ,cb,B,dg,f0,f1,f2 int32
var f3,f4,bG,cc,cd,ce,bH,je,dh,aN,jf,f5,di,dj,f6,dk int32
var f7,T,f8,dl,dm,jg,aO,jh,cf,U,V,aP,f9,ga,aQ,dn int32
var ji,gb,jj,jk,gc,aR,bI,jl,gd,ge,do,gf,gg,dp,dq,dr int32
var jm,gh,gi,gj,jn,p,q,ds,gk,dt,gl,du,f,bJ,jo,dv int32
var aS,jp,gm,dw,dx,gn,dy,gp,W,gq,dz,jq,aT,jr,cg,X int32
var Y,aU,gr,gs,aV,dA,js,gt,jt,ju,gu,aW,bK,jv,gv,gw int32
var dB,gx,gy,dC,dD,dE,jw,gz,gA,gB,jx,r,s,dF,gC,dG int32
var gD,dH,k,dI,gE,gF,gG,gH,gI,ch,ci,cj,ck,cl,jy,Z int32
var dJ,cm,aX,gJ,jz,dK,gK,dL,dM,dN,aY,dO,dP,jA,aZ,jB int32
var cn,aa,ab,a0,gL,gM,a1,dQ,jC,gN,jD,jE,gO,a2,bL,jF int32
var gP,gQ,dR,gR,gS,dS,dT,dU,jG,gT,gU,gV,jH,t,F,co int32
var bM,ac,cp,gW,dV,gX,gY,dW,bN,bO,cq,G,l,jI,ad,dX int32
var cr,a3,gZ,jJ,dY,g0,dZ,d0,d1,a4,d2,jK,a5,jL,cs,ae int32
var af,a6,g1,g2,a7,d3,jM,g3,jN,jO,g4,a8,bP,jP,g5,g6 int32
var d4,g7,g8,d5,d6,d7,jQ,g9,ha,hb,jR,u,H,ct,bQ,ag int32
var cu,hc,d8,hd,he,d9,bR,bS,cv,I,C,ea,hf,eb,ec,hg int32
var hh,hi,a9,jS,ed,ee,ef,cw,cx,cy,cz,cA,jT,ah,eg,cB int32
var ba,hj,jU,eh,hk,ei,ej,ek,bb,el,em,jV,bc,jW,cC,ai int32
var aj,bd,hl,hm,be,en,jX,hn,jY,jZ,ho,bf,bT,j0,hp,hq int32
var eo,hr,hs,ep,eq,er,j1,ht,hu,hv,j2,v,ak,hw,cD,al int32
var cE,hx,cF,es,hy,hz,hA,hB,hC,et,hD,eu,D,g,j3,am int32
var ev,cG,bg,hE,j4,ew,hF,ex,ey,ez,bh,eA,j5,bi,j6,cH int32
var an,ao,bj,hG,hH,bk,eB,j7,hI,j8,j9,hJ,bl,bU,ka,hK int32
var hL,eC,hM,hN,eD,eE,eF,kb,hO,hP,hQ,kc,w,ap,hR,cI int32
var aq,cJ,hS,cK,eG,hT,hU,hV,hW,hX,eH,hY,eI,E,x,eJ int32
var hZ,bV,bW,h0,h1,h2,h3,h4,h5,cL,cM,cN,cO,cP,kd,ar int32
var eK,cQ,bm,h6,ke,eL,h7,eM,eN,eO,bn,eP,eQ,kf,bo,kg int32
var cR,as,at,bp,h8,h9,bq,eR,kh,ia,ki,kj,ib,br,bX,kk int32
var ic,id,eS,ie,ig,eT,eU,eV,kl,ih,ii,ij,km,y,bs,ik int32
var eW,au,cS,il,im,in,io,ip,eX,iq,eY,av,z,kn,aw,eZ int32
var cT,bt,ir,ko,e0,is,e1,e2,e3,bu,e4,kp,bv,kq,cU,ax int32
var ay,bw,it,iu,bx,e5,kr,iv,ks,kt,iw,by,bY,ku,ix,iy int32
var e6,iz,iA,e7,e8,e9,kv,iB,iC,iD,kw,A,bz,iE,fa,az int32
var cV,iF,iG,iH,iI,iJ,fb,iK,fc,J,aA,cW,iL,iM,iN,iO int32
var iP,e int32
_=jS
bZ=0
iQ=m.G0
fd=16
b=iQ-fd
m.G0=b
*_i32(a,uint32(b)+8)=l6
*_i32(a,uint32(b)+12)=l4
iR=int32(*_u8(a,uint32(l0)))
*_i32(a,uint32(b)+4)=bZ
*_i32(a,uint32(b))=bZ
fe=l2&2
ff=l2&65535
d=int32(uint32(l2)>>(uint(fd)%32))
c=l0+iR<<1
b0=bZ
b1=bZ
ab:if b0!=0{i=b0
goto p
}
bh:aB= *_i32(a,uint32(b)+4)
b2= *_i32(a,uint32(b)+12)
if aB==b2{goto bi
}
b3=aB+1
*_i32(a,uint32(b)+4)=b3
K=int32(*_u8(a,uint32(l3+aB)))
bA=base.I32_extend8_s(K)
if 0<=bA{goto bj
}
if uint32((bA+58)&255)<252{goto J
}
if b2==b3{goto J
}
fi=int32(*_i8(a,uint32(l3+b3)))
if-65<fi{goto J
}
*_i32(a,uint32(b)+4)=aB+2
fj=fi&255+K<<6-12416
fk=fj<<1
fl=int32(*_u16(a,uint32(l1+fk)))
if fl!=0{i=fl
goto p
}
iT=int32(*_u16(a,uint32(c+fk)))
b4=fj
aC=iT
K:if uint32(aC)<4096{h=aC
bB=b4
goto t
}
i=aC&64512
p:if b1!=0{B=b1
goto q
}
bk:aH= *_i32(a,uint32(b))
b7= *_i32(a,uint32(b)+8)
if aH==b7{goto bl
}
b8=aH+1
*_i32(a,uint32(b))=b8
P=int32(*_u8(a,uint32(l5+aH)))
bD=base.I32_extend8_s(P)
if 0<=bD{goto bm
}
if uint32((bD+58)&255)<252{goto L
}
if b7==b8{goto L
}
fF=int32(*_i8(a,uint32(l5+b8)))
if-65<fF{goto L
}
*_i32(a,uint32(b))=aH+2
fG=fF&255+P<<6-12416
fH=fG<<1
fI=int32(*_u16(a,uint32(l1+fH)))
if fI!=0{B=fI
goto q
}
i4=int32(*_u16(a,uint32(c+fH)))
b9=fG
aI=i4
M:if uint32(aI)<4096{j=aI
bE=b9
goto u
}
B=aI&64512
q:if i==B{goto bn
}
f0=65535
f1=i&f0
f2=B&f0
if f1!=f2{goto bo
}
if i==2{goto ac
}
f4=16
b0=int32(uint32(i)>>(uint(f4)%32))
b1=int32(uint32(B)>>(uint(f4)%32))
goto ab
a:m.G0=b+16
return e
bp:bG=l2&61440
if bG==0{goto N
}
cc=0
*_i32(a,uint32(b)+4)=cc
*_i32(a,uint32(b))=cc
cd=cc
ce=cc
ad:if cd!=0{f=cd
goto l
}
ae:bH= *_i32(a,uint32(b)+4)
je= *_i32(a,uint32(b)+12)
if bH==je{goto bq
}
dh=bH+1
*_i32(a,uint32(b)+4)=dh
aN=int32(*_u8(a,uint32(l3+bH)))
if 0<=base.I32_extend8_s(aN){goto br
}
if uint32(aN)<=197{goto bs
}
*_i32(a,uint32(b)+4)=bH+3
f5=int32(*_u8(a,uint32(l3+dh+1)))
if aN!=226{goto bt
}
di=c+f5<<1+512
af:dj=int32(*_u16(a,uint32(di)))
if 4096<=uint32(dj){f6=dj
goto ag
}
T=dj
bu:f8=192
if uint32(d)<uint32(T){f=f8
goto l
}
dl=b+4
dm=b+12
if uint32(T-3072)<4294965248{p=T
goto b
}
if 2048<=uint32(T){goto bv
}
aO= *_i32(a,uint32(dm))
if aN!=0{goto ah
}
if 0<=aO{goto ah
}
jh= *_i32(a,uint32(dl))
*_i32(a,uint32(dm))=jh-1
q=2
ai:if uint32(q)<=65535{goto bw
}
gl=q&65535
if uint32(gl)<=4095{goto bx
}
f=q&65012704+2097184
l:if ce!=0{k=ce
goto m
}
aj:bJ= *_i32(a,uint32(b))
jo= *_i32(a,uint32(b)+8)
if bJ==jo{goto by
}
dv=bJ+1
*_i32(a,uint32(b))=dv
aS=int32(*_u8(a,uint32(l5+bJ)))
if 0<=base.I32_extend8_s(aS){goto bz
}
if uint32(aS)<=197{goto bA
}
*_i32(a,uint32(b))=bJ+3
gm=int32(*_u8(a,uint32(l5+dv+1)))
if aS!=226{goto bB
}
dw=c+gm<<1+512
ak:dx=int32(*_u16(a,uint32(dw)))
if 4096<=uint32(dx){gn=dx
goto al
}
W=dx
bC:gq=192
if uint32(d)<uint32(W){k=gq
goto m
}
dz=b+8
if uint32(W-3072)<4294965248{r=W
goto c
}
if 2048<=uint32(W){goto bD
}
aT= *_i32(a,uint32(dz))
if aS!=0{goto am
}
if 0<=aT{goto am
}
jr= *_i32(a,uint32(b))
*_i32(a,uint32(dz))=jr-1
s=2
an:if uint32(s)<=65535{goto bE
}
gD=s&65535
if uint32(gD)<=4095{goto bF
}
k=s&65012704+2097184
m:if f==k{goto bG
}
gE=65535
gF=f&gE
gG=k&gE
if gF!=gG{goto bH
}
if f==2{goto N
}
gH=16
cd=int32(uint32(f)>>(uint(gH)%32))
ce=int32(uint32(k)>>(uint(gH)%32))
goto ad
bI:i=b6
goto p
bi:i=2
goto p
t:if uint32(d)<uint32(h){goto bJ
}
cZ=b+4
c0=b+12
if uint32(h-3072)<4294965248{n=h
goto d
}
if 2048<=uint32(h){goto bK
}
aD= *_i32(a,uint32(c0))
if bB!=0{goto ao
}
if 0<=aD{goto ao
}
iW= *_i32(a,uint32(cZ))
*_i32(a,uint32(c0))=iW-1
O=2
ap:if O==1{goto bL
}
c6=O&65535
if 4096<=uint32(c6){b6=O& -67044352
goto aq
}
if uint32(d)<uint32(c6){b6=O& -458760
goto aq
}
if uint32(c6)<=3071{goto bM
}
fC=0
bN:b6=fC
aq:if b6==0{goto bh
}
goto bI
bj:fg=K<<1
fh=int32(*_u16(a,uint32(l1+fg)))
if fh!=0{i=fh
goto p
}
if fe==0{goto bO
}
if!(uint32((bA-58)&255)<=245){e= -2
goto a
}
bO:iS=int32(*_u16(a,uint32(c+fg)))
b4=K
aC=iS
goto K
J:cX=1
fm=aB+2
if base.B2i32(0<=b2)&base.B2i32(b2<=fm)!=0{h=cX
bB=K
goto t
}
*_i32(a,uint32(b)+4)=aB+3
fn=int32(*_u8(a,uint32(l3+b3)))
fo=int32(*_u8(a,uint32(l3+fm)))
cY=base.I32_extend8_s(fo)
if bA!= -30{goto ar
}
if fn&255!=128{goto ar
}
if!(-65<cY){iU=int32(*_u16(a,uint32(c+fo<<1)+512))
b4=226
aC=iU
goto K
}
ar:if bA!= -17{h=cX
bB=K
goto t
}
if fn&255!=191{h=cX
bB=K
goto t
}
fp=239
if cY== -66{h=3
bB=fp
goto t
}
if cY== -65{goto bP
}
fq=1
bQ:b4=fp
aC=fq
goto K
bP:fq=64680
goto bQ
bJ:i=h&4088
goto p
d:O=n
goto ap
bK:iV= *_i32(a,uint32(c+h&1023<<1+896))
O=iV
goto ap
ao:b5=h&1023+448
L= *_i32(a,uint32(cZ))
if L==aD{c3=b5
goto as
}
N=L+1
aE=int32(*_u8(a,uint32(l3+L)))
fr=base.I32_extend8_s(aE)
if 0<=fr{goto bR
}
if uint32((fr+58)&255)<252{goto O
}
if N==aD{goto O
}
fs=int32(*_i8(a,uint32(l3+N)))
if-65<fs{goto O
}
aG=fs&255+aE<<6-12416
bC=L+2
x:i0=int32(*_u16(a,uint32(c+b5<<1)))
fv=b5
fw=i0
bS:c2=int32(uint32(fw)>>9)+fv
fx=int32(*_u16(a,uint32(c+c2<<1)))
fy=fx&511
if fy<aG{fv=c2
fw=fx
goto bS
}
if aG!=fy{c3=b5
goto as
}
*_i32(a,uint32(cZ))=bC
c3=c2
as:c4=1
c5=c+c3<<(uint(c4)%32)
i1=int32(*_u16(a,uint32(c5)))
fz=int32(uint32(i1)>>9)
if fz==c4{n=c4
goto d
}
fA=2
fB=int32(*_u16(a,uint32(c5+fA)))
if fz==fA{n=fB
goto d
}
i2=int32(*_u16(a,uint32(c5+4)))
n=i2<<16|fB
goto d
bR:if aE!=0{goto bT
}
if 0<=aD{goto bU
}
*_i32(a,uint32(c0))=L
aG= -1
bC=N
goto x
O:aF=1
c1=L+2
if base.B2i32(aD<=c1)&base.B2i32(0<=aD)!=0{n=aF
goto d
}
switch aE-226{case 0:goto bV
default:n=aF
goto d
case 13:goto bW
}
at:aG=fu
bC=L+3
goto x
bW:iY=int32(*_u8(a,uint32(l3+N)))
if iY!=191{n=aF
goto d
}
iZ=int32(*_u8(a,uint32(l3+c1)))
if iZ&254!=190{n=aF
goto d
}
fu= -1
goto at
bV:iX=int32(*_u8(a,uint32(l3+N)))
if iX!=128{n=aF
goto d
}
ft=int32(*_i8(a,uint32(l3+c1)))
if-65<ft{n=aF
goto d
}
fu=ft&255|256
goto at
bT:aG=aE
bC=N
goto x
bU:aG=aE
bC=N
goto x
bL:e= -2
goto a
bM:fC=O
goto bN
bX:B=cb
goto q
bl:B=2
goto q
u:if uint32(d)<uint32(j){goto bY
}
c9=b+8
if uint32(j-3072)<4294965248{o=j
goto e
}
if 2048<=uint32(j){goto bZ
}
aJ= *_i32(a,uint32(c9))
if bE!=0{goto au
}
if 0<=aJ{goto au
}
i7= *_i32(a,uint32(b))
*_i32(a,uint32(c9))=i7-1
S=2
av:if S==1{goto b0
}
df=S&65535
if 4096<=uint32(df){cb=S& -67044352
goto aw
}
if uint32(d)<uint32(df){cb=S& -458760
goto aw
}
if uint32(df)<=3071{goto b1
}
fZ=0
b2:cb=fZ
aw:if cb==0{goto bk
}
goto bX
bm:fD=P<<1
fE=int32(*_u16(a,uint32(l1+fD)))
if fE!=0{B=fE
goto q
}
if fe==0{goto b3
}
if!(uint32((bD-58)&255)<=245){e= -2
goto a
}
b3:i3=int32(*_u16(a,uint32(c+fD)))
b9=P
aI=i3
goto M
L:c7=1
fJ=aH+2
if base.B2i32(0<=b7)&base.B2i32(b7<=fJ)!=0{j=c7
bE=P
goto u
}
*_i32(a,uint32(b))=aH+3
fK=int32(*_u8(a,uint32(l5+b8)))
fL=int32(*_u8(a,uint32(l5+fJ)))
c8=base.I32_extend8_s(fL)
if bD!= -30{goto ax
}
if fK&255!=128{goto ax
}
if!(-65<c8){i5=int32(*_u16(a,uint32(c+fL<<1)+512))
b9=226
aI=i5
goto M
}
ax:if bD!= -17{j=c7
bE=P
goto u
}
if fK&255!=191{j=c7
bE=P
goto u
}
fM=239
if c8== -66{j=3
bE=fM
goto u
}
if c8== -65{goto b4
}
fN=1
b5:b9=fM
aI=fN
goto M
b4:fN=64680
goto b5
bY:B=j&4088
goto q
e:S=o
goto av
bZ:i6= *_i32(a,uint32(c+j&1023<<1+896))
S=i6
goto av
au:ca=j&1023+448
Q= *_i32(a,uint32(b))
if Q==aJ{dc=ca
goto ay
}
R=Q+1
aK=int32(*_u8(a,uint32(l5+Q)))
fO=base.I32_extend8_s(aK)
if 0<=fO{goto b6
}
if uint32((fO+58)&255)<252{goto P
}
if R==aJ{goto P
}
fP=int32(*_i8(a,uint32(l5+R)))
if-65<fP{goto P
}
aM=fP&255+aK<<6-12416
bF=Q+2
y:jb=int32(*_u16(a,uint32(c+ca<<1)))
fS=ca
fT=jb
b7:db=int32(uint32(fT)>>9)+fS
fU=int32(*_u16(a,uint32(c+db<<1)))
fV=fU&511
if fV<aM{fS=db
fT=fU
goto b7
}
if aM!=fV{dc=ca
goto ay
}
*_i32(a,uint32(b))=bF
dc=db
ay:dd=1
de=c+dc<<(uint(dd)%32)
jc=int32(*_u16(a,uint32(de)))
fW=int32(uint32(jc)>>9)
if fW==dd{o=dd
goto e
}
fX=2
fY=int32(*_u16(a,uint32(de+fX)))
if fW==fX{o=fY
goto e
}
jd=int32(*_u16(a,uint32(de+4)))
o=jd<<16|fY
goto e
b6:if aK!=0{goto b8
}
if 0<=aJ{goto b9
}
*_i32(a,uint32(c9))=Q
aM= -1
bF=R
goto y
P:aL=1
da=Q+2
if base.B2i32(aJ<=da)&base.B2i32(0<=aJ)!=0{o=aL
goto e
}
switch aK-226{case 0:goto ca
default:o=aL
goto e
case 13:goto cb
}
az:aM=fR
bF=Q+3
goto y
cb:i9=int32(*_u8(a,uint32(l5+R)))
if i9!=191{o=aL
goto e
}
ja=int32(*_u8(a,uint32(l5+da)))
if ja&254!=190{o=aL
goto e
}
fR= -1
goto az
ca:i8=int32(*_u8(a,uint32(l5+R)))
if i8!=128{o=aL
goto e
}
fQ=int32(*_i8(a,uint32(l5+da)))
if-65<fQ{o=aL
goto e
}
fR=fQ&255|256
goto az
b8:aM=aK
bF=R
goto y
b9:aM=aK
bF=R
goto y
b0:e= -2
goto a
b1:fZ=S
goto b2
ac:goto bp
bn:dg=0
if base.B2i32(i==2)==dg{b0=dg
b1=dg
goto ab
}
goto ac
bo:if uint32(f1)<uint32(f2){goto cc
}
f3=1
cd:e=f3
goto a
cc:f3= -1
goto cd
N:if l2&1024==0{goto Q
}
ch=0
ci=ch
cj=ch
ck=ch
cl=ch
aA:if ck!=0{G=cj
l=ck
goto r
}
jy= *_i32(a,uint32(b)+12)
Z=cj
dJ=jy
ce:if Z==dJ{goto cf
}
cm=Z+1
*_i32(a,uint32(b)+4)=cm
aX=int32(*_u8(a,uint32(l3+Z)))
if 0<=base.I32_extend8_s(aX){goto cg
}
if uint32(aX)<=197{goto ch
}
dK=Z+3
*_i32(a,uint32(b)+4)=dK
gK=int32(*_u8(a,uint32(l3+cm+1)))
if aX!=226{goto ci
}
dL=c+gK<<1+512
dM=dK
aB:dN=int32(*_u16(a,uint32(dL)))
if 3071<uint32(dN){ac=dN
cp=dM
gW=dJ
goto cj
}
aY=dN
ck:dO=b+4
dP=b+12
if uint32(aY-3072)<4294965248{t=aY
goto f
}
if 2048<=uint32(aY){goto cl
}
aZ= *_i32(a,uint32(dP))
if aX!=0{goto aC
}
if 0<=aZ{goto aC
}
jB= *_i32(a,uint32(dO))
*_i32(a,uint32(dP))=jB-1
F=2
aD:co= *_i32(a,uint32(b)+12)
bM= *_i32(a,uint32(b)+4)
if 65535<uint32(F){goto cm
}
ac=F
cp=bM
gW=co
cj:if 4096<=uint32(ac){goto cn
}
if uint32(ac)<=uint32(d){goto co
}
G=cp
l=8
r:if cl!=0{I=ci
C=cl
goto s
}
jI= *_i32(a,uint32(b)+8)
ad=ci
dX=jI
cp:if ad==dX{goto cq
}
cr=ad+1
*_i32(a,uint32(b))=cr
a3=int32(*_u8(a,uint32(l5+ad)))
if 0<=base.I32_extend8_s(a3){goto cr
}
if uint32(a3)<=197{goto cs
}
dY=ad+3
*_i32(a,uint32(b))=dY
g0=int32(*_u8(a,uint32(l5+cr+1)))
if a3!=226{goto ct
}
dZ=c+g0<<1+512
d0=dY
aE:d1=int32(*_u16(a,uint32(dZ)))
if 3071<uint32(d1){ag=d1
cu=d0
hc=dX
goto cu
}
a4=d1
cv:d2=b+8
if uint32(a4-3072)<4294965248{u=a4
goto g
}
if 2048<=uint32(a4){goto cw
}
a5= *_i32(a,uint32(d2))
if a3!=0{goto aF
}
if 0<=a5{goto aF
}
jL= *_i32(a,uint32(b))
*_i32(a,uint32(d2))=jL-1
H=2
aG:ct= *_i32(a,uint32(b)+8)
bQ= *_i32(a,uint32(b))
if 65535<uint32(H){goto cx
}
ag=H
cu=bQ
hc=ct
cu:if 4096<=uint32(ag){goto cy
}
if uint32(ag)<=uint32(d){goto cz
}
I=cu
C=8
s:if l==C{goto cA
}
hf=65535
eb=l&hf
ec=C&hf
if eb!=ec{goto cB
}
if l==2{goto Q
}
hi=16
ci=I
cj=G
ck=int32(uint32(l)>>(uint(hi)%32))
cl=int32(uint32(C)>>(uint(hi)%32))
goto aA
cC:if uint32(gF)<uint32(gG){goto cD
}
gI=1
cE:e=gI
goto a
bq:f=2
goto l
ag:dk=f6&992
if uint32(dk)<384{goto cF
}
f7=dk<<16+2097344
cG:f=f7
goto l
bt:if f5==190{T=3
goto bu
}
f6=64680
goto ag
br:di=c+aN<<1
goto af
bs: *_i32(a,uint32(b)+4)=bH+2
jf=int32(*_u8(a,uint32(l3+dh)))
di=c+aN<<7+jf<<1-24832
goto af
cF:f7=dk+32
goto cG
b:q=p
goto ai
bv:jg= *_i32(a,uint32(c+T&1023<<1+896))
q=jg
goto ai
ah:cf=T&1023+448
U= *_i32(a,uint32(dl))
if U==aO{dp=cf
goto aH
}
V=U+1
aP=int32(*_u8(a,uint32(l3+U)))
f9=base.I32_extend8_s(aP)
if 0<=f9{goto cH
}
if uint32((f9+58)&255)<252{goto R
}
if V==aO{goto R
}
ga=int32(*_i8(a,uint32(l3+V)))
if-65<ga{goto R
}
aR=ga&255+aP<<6-12416
bI=U+2
z:jl=int32(*_u16(a,uint32(c+cf<<1)))
gd=cf
ge=jl
cI:do=int32(uint32(ge)>>9)+gd
gf=int32(*_u16(a,uint32(c+do<<1)))
gg=gf&511
if gg<aR{gd=do
ge=gf
goto cI
}
if aR!=gg{dp=cf
goto aH
}
*_i32(a,uint32(dl))=bI
dp=do
aH:dq=1
dr=c+dp<<(uint(dq)%32)
jm=int32(*_u16(a,uint32(dr)))
gh=int32(uint32(jm)>>9)
if gh==dq{p=dq
goto b
}
gi=2
gj=int32(*_u16(a,uint32(dr+gi)))
if gh==gi{p=gj
goto b
}
jn=int32(*_u16(a,uint32(dr+4)))
p=jn<<16|gj
goto b
cH:if aP!=0{goto cJ
}
if 0<=aO{goto cK
}
*_i32(a,uint32(dm))=U
aR= -1
bI=V
goto z
R:aQ=1
dn=U+2
if base.B2i32(aO<=dn)&base.B2i32(0<=aO)!=0{p=aQ
goto b
}
switch aP-226{case 0:goto cL
default:p=aQ
goto b
case 13:goto cM
}
aI:aR=gc
bI=U+3
goto z
cM:jj=int32(*_u8(a,uint32(l3+V)))
if jj!=191{p=aQ
goto b
}
jk=int32(*_u8(a,uint32(l3+dn)))
if jk&254!=190{p=aQ
goto b
}
gc= -1
goto aI
cL:ji=int32(*_u8(a,uint32(l3+V)))
if ji!=128{p=aQ
goto b
}
gb=int32(*_i8(a,uint32(l3+dn)))
if-65<gb{p=aQ
goto b
}
gc=gb&255|256
goto aI
cJ:aR=aP
bI=V
goto z
cK:aR=aP
bI=V
goto z
bw:if 4096<=uint32(q){goto cN
}
if uint32(d)<uint32(q){f=f8
goto l
}
if uint32(q)<=3071{goto cO
}
dt=0
cP:if dt==0{goto ae
}
f=dt
goto l
cN:ds=q&992
if uint32(ds)<384{goto cQ
}
gk=ds<<16+2097344
cR:f=gk
goto l
cQ:gk=ds+32
goto cR
cO:dt=q
goto cP
bx:if uint32(d)<uint32(gl){goto cS
}
du=0
cT:if du==0{goto ae
}
f=du
goto l
cS:du=12583104
goto cT
by:k=2
goto m
al:dy=gn&992
if uint32(dy)<384{goto cU
}
gp=dy<<16+2097344
cV:k=gp
goto m
bB:if gm==190{W=3
goto bC
}
gn=64680
goto al
bz:dw=c+aS<<1
goto ak
bA: *_i32(a,uint32(b))=bJ+2
jp=int32(*_u8(a,uint32(l5+dv)))
dw=c+aS<<7+jp<<1-24832
goto ak
cU:gp=dy+32
goto cV
c:s=r
goto an
bD:jq= *_i32(a,uint32(c+W&1023<<1+896))
s=jq
goto an
am:cg=W&1023+448
X= *_i32(a,uint32(b))
if X==aT{dC=cg
goto aJ
}
Y=X+1
aU=int32(*_u8(a,uint32(l5+X)))
gr=base.I32_extend8_s(aU)
if 0<=gr{goto cW
}
if uint32((gr+58)&255)<252{goto S
}
if Y==aT{goto S
}
gs=int32(*_i8(a,uint32(l5+Y)))
if-65<gs{goto S
}
aW=gs&255+aU<<6-12416
bK=X+2
A:jv=int32(*_u16(a,uint32(c+cg<<1)))
gv=cg
gw=jv
cX:dB=int32(uint32(gw)>>9)+gv
gx=int32(*_u16(a,uint32(c+dB<<1)))
gy=gx&511
if gy<aW{gv=dB
gw=gx
goto cX
}
if aW!=gy{dC=cg
goto aJ
}
*_i32(a,uint32(b))=bK
dC=dB
aJ:dD=1
dE=c+dC<<(uint(dD)%32)
jw=int32(*_u16(a,uint32(dE)))
gz=int32(uint32(jw)>>9)
if gz==dD{r=dD
goto c
}
gA=2
gB=int32(*_u16(a,uint32(dE+gA)))
if gz==gA{r=gB
goto c
}
jx=int32(*_u16(a,uint32(dE+4)))
r=jx<<16|gB
goto c
cW:if aU!=0{goto cY
}
if 0<=aT{goto cZ
}
*_i32(a,uint32(dz))=X
aW= -1
bK=Y
goto A
S:aV=1
dA=X+2
if base.B2i32(aT<=dA)&base.B2i32(0<=aT)!=0{r=aV
goto c
}
switch aU-226{case 0:goto c0
default:r=aV
goto c
case 13:goto c1
}
aK:aW=gu
bK=X+3
goto A
c1:jt=int32(*_u8(a,uint32(l5+Y)))
if jt!=191{r=aV
goto c
}
ju=int32(*_u8(a,uint32(l5+dA)))
if ju&254!=190{r=aV
goto c
}
gu= -1
goto aK
c0:js=int32(*_u8(a,uint32(l5+Y)))
if js!=128{r=aV
goto c
}
gt=int32(*_i8(a,uint32(l5+dA)))
if-65<gt{r=aV
goto c
}
gu=gt&255|256
goto aK
cY:aW=aU
bK=Y
goto A
cZ:aW=aU
bK=Y
goto A
bE:if 4096<=uint32(s){goto c2
}
if uint32(d)<uint32(s){k=gq
goto m
}
if uint32(s)<=3071{goto c3
}
dG=0
c4:if dG==0{goto aj
}
k=dG
goto m
c2:dF=s&992
if uint32(dF)<384{goto c5
}
gC=dF<<16+2097344
c6:k=gC
goto m
c5:gC=dF+32
goto c6
c3:dG=s
goto c4
bF:if uint32(d)<uint32(gD){goto c7
}
dH=0
c8:if dH==0{goto aj
}
k=dH
goto m
c7:dH=12583104
goto c8
bG:dI=0
if base.B2i32(f==2)==dI{cd=dI
ce=dI
goto ad
}
goto N
bH:if l2&2048==0{goto cC
}
e= -2
goto a
cD:gI= -1
goto cE
Q:if uint32(ff)<8192{goto c9
}
a9=l2&1536
jS=base.B2i32(a9==512)
if a9==512{goto da
}
ed=32
db:if a9==512{goto dc
}
ee=458759
dd:if a9==512{goto de
}
ef=2097184
df:cw=0
cx=cw
cy=cw
cz=cw
cA=cw
aL:if cz!=0{D=cy
g=cz
goto n
}
jT= *_i32(a,uint32(b)+12)
ah=cy
eg=jT
dg:if ah==eg{goto dh
}
cB=ah+1
*_i32(a,uint32(b)+4)=cB
ba=int32(*_u8(a,uint32(l3+ah)))
if 0<=base.I32_extend8_s(ba){goto di
}
if uint32(ba)<=197{goto dj
}
eh=ah+3
*_i32(a,uint32(b)+4)=eh
hk=int32(*_u8(a,uint32(l3+cB+1)))
if ba!=226{goto dk
}
ei=c+hk<<1+512
ej=eh
aM:ek=int32(*_u16(a,uint32(ei)))
if 3071<uint32(ek){al=ek
cE=ej
hx=eg
goto dl
}
bb=ek
dm:el=b+4
em=b+12
if uint32(bb-3072)<4294965248{v=bb
goto h
}
if 2048<=uint32(bb){goto dn
}
bc= *_i32(a,uint32(em))
if ba!=0{goto aN
}
if 0<=bc{goto aN
}
jW= *_i32(a,uint32(el))
*_i32(a,uint32(em))=jW-1
ak=2
aO:hw= *_i32(a,uint32(b)+12)
cD= *_i32(a,uint32(b)+4)
if 65535<uint32(ak){goto do
}
al=ak
cE=cD
hx=hw
dl:if uint32(al)<4096{goto dp
}
cF=al
es=cE
dq:hy=cF&896
if a9==512{goto dr
}
if 383<uint32(hy){goto ds
}
hA=32
dt:D=es
g=cF&7|hA
n:if cA!=0{E=cx
x=cA
goto o
}
j3= *_i32(a,uint32(b)+8)
am=cx
ev=j3
du:if am==ev{goto dv
}
cG=am+1
*_i32(a,uint32(b))=cG
bg=int32(*_u8(a,uint32(l5+am)))
if 0<=base.I32_extend8_s(bg){goto dw
}
if uint32(bg)<=197{goto dx
}
ew=am+3
*_i32(a,uint32(b))=ew
hF=int32(*_u8(a,uint32(l5+cG+1)))
if bg!=226{goto dy
}
ex=c+hF<<1+512
ey=ew
aP:ez=int32(*_u16(a,uint32(ex)))
if 3071<uint32(ez){aq=ez
cJ=ey
hS=ev
goto dz
}
bh=ez
dA:eA=b+8
if uint32(bh-3072)<4294965248{w=bh
goto i
}
if 2048<=uint32(bh){goto dB
}
bi= *_i32(a,uint32(eA))
if bg!=0{goto aQ
}
if 0<=bi{goto aQ
}
j6= *_i32(a,uint32(b))
*_i32(a,uint32(eA))=j6-1
ap=2
aR:hR= *_i32(a,uint32(b)+8)
cI= *_i32(a,uint32(b))
if 65535<uint32(ap){goto dC
}
aq=ap
cJ=cI
hS=hR
dz:if uint32(aq)<4096{goto dD
}
cK=aq
eG=cJ
dE:hT=cK&896
if a9==512{goto dF
}
if 383<uint32(hT){goto dG
}
hV=32
dH:E=eG
x=cK&7|hV
o:if g==x{goto dI
}
hZ=65535
bV=g&hZ
bW=x&hZ
if bV!=bW{goto dJ
}
if g==2{goto aS
}
h5=16
cx=E
cy=D
cz=int32(uint32(g)>>(uint(h5)%32))
cA=int32(uint32(x)>>(uint(h5)%32))
goto aL
dK:G=bN
l=bO
goto r
cf:G=Z
l=2
goto r
B:if bO==0{Z=bN
dJ=cq
goto ce
}
goto dK
T:bN=cp
bO=dW
cq=gW
goto B
co:if uint32(ac)<=3071{goto dL
}
gY=0
dM:dW=gY
goto T
cm:gX=F&65535
if 4096<=uint32(gX){goto dN
}
if uint32(gX)<=uint32(d){bN=bM
bO=0
cq=co
goto B
}
G=bM
l=524296
goto r
ci:if gK==190{aY=3
goto ck
}
G=dK
l=8
goto r
cg:dL=c+aX<<1
dM=cm
goto aB
ch:gJ=Z+2
*_i32(a,uint32(b)+4)=gJ
jz=int32(*_u8(a,uint32(l3+cm)))
dL=c+aX<<7+jz<<1-24832
dM=gJ
goto aB
f:F=t
goto aD
cl:jA= *_i32(a,uint32(c+aY&1023<<1+896))
F=jA
goto aD
aC:cn=aY&1023+448
aa= *_i32(a,uint32(dO))
if aa==aZ{dS=cn
goto aT
}
ab=aa+1
a0=int32(*_u8(a,uint32(l3+aa)))
gL=base.I32_extend8_s(a0)
if 0<=gL{goto dO
}
if uint32((gL+58)&255)<252{goto U
}
if ab==aZ{goto U
}
gM=int32(*_i8(a,uint32(l3+ab)))
if-65<gM{goto U
}
a2=gM&255+a0<<6-12416
bL=aa+2
C:jF=int32(*_u16(a,uint32(c+cn<<1)))
gP=cn
gQ=jF
dP:dR=int32(uint32(gQ)>>9)+gP
gR=int32(*_u16(a,uint32(c+dR<<1)))
gS=gR&511
if gS<a2{gP=dR
gQ=gR
goto dP
}
if a2!=gS{dS=cn
goto aT
}
*_i32(a,uint32(dO))=bL
dS=dR
aT:dT=1
dU=c+dS<<(uint(dT)%32)
jG=int32(*_u16(a,uint32(dU)))
gT=int32(uint32(jG)>>9)
if gT==dT{t=dT
goto f
}
gU=2
gV=int32(*_u16(a,uint32(dU+gU)))
if gT==gU{t=gV
goto f
}
jH=int32(*_u16(a,uint32(dU+4)))
t=jH<<16|gV
goto f
dO:if a0!=0{goto dQ
}
if 0<=aZ{goto dR
}
*_i32(a,uint32(dP))=aa
a2= -1
bL=ab
goto C
U:a1=1
dQ=aa+2
if base.B2i32(aZ<=dQ)&base.B2i32(0<=aZ)!=0{t=a1
goto f
}
switch a0-226{case 0:goto dS
default:t=a1
goto f
case 13:goto dT
}
aU:a2=gO
bL=aa+3
goto C
dT:jD=int32(*_u8(a,uint32(l3+ab)))
if jD!=191{t=a1
goto f
}
jE=int32(*_u8(a,uint32(l3+dQ)))
if jE&254!=190{t=a1
goto f
}
gO= -1
goto aU
dS:jC=int32(*_u8(a,uint32(l3+ab)))
if jC!=128{t=a1
goto f
}
gN=int32(*_i8(a,uint32(l3+dQ)))
if-65<gN{t=a1
goto f
}
gO=gN&255|256
goto aU
dQ:a2=a0
bL=ab
goto C
dR:a2=a0
bL=ab
goto C
cn:dV=ac&24
if bG==0{dW=dV
goto T
}
if uint32(ac&896)<384{dW=dV
goto T
}
G=cp
l=dV|524288
goto r
dN:if bG!=0{goto dU
}
if!(67108863<uint32(F)){bN=bM
bO=F&24
cq=co
goto B
}
dU:bN=bM
bO=F&1572888
cq=co
goto B
dL:gY=ac
goto dM
dV:I=bR
C=bS
goto s
cq:I=ad
C=2
goto s
D:if bS==0{ad=bR
dX=cv
goto cp
}
goto dV
V:bR=cu
bS=d9
cv=hc
goto D
cz:if uint32(ag)<=3071{goto dW
}
he=0
dX:d9=he
goto V
cx:hd=H&65535
if 4096<=uint32(hd){goto dY
}
if uint32(hd)<=uint32(d){bR=bQ
bS=0
cv=ct
goto D
}
I=bQ
C=524296
goto s
ct:if g0==190{a4=3
goto cv
}
I=dY
C=8
goto s
cr:dZ=c+a3<<1
d0=cr
goto aE
cs:gZ=ad+2
*_i32(a,uint32(b))=gZ
jJ=int32(*_u8(a,uint32(l5+cr)))
dZ=c+a3<<7+jJ<<1-24832
d0=gZ
goto aE
g:H=u
goto aG
cw:jK= *_i32(a,uint32(c+a4&1023<<1+896))
H=jK
goto aG
aF:cs=a4&1023+448
ae= *_i32(a,uint32(b))
if ae==a5{d5=cs
goto aV
}
af=ae+1
a6=int32(*_u8(a,uint32(l5+ae)))
g1=base.I32_extend8_s(a6)
if 0<=g1{goto dZ
}
if uint32((g1+58)&255)<252{goto W
}
if af==a5{goto W
}
g2=int32(*_i8(a,uint32(l5+af)))
if-65<g2{goto W
}
a8=g2&255+a6<<6-12416
bP=ae+2
E:jP=int32(*_u16(a,uint32(c+cs<<1)))
g5=cs
g6=jP
d0:d4=int32(uint32(g6)>>9)+g5
g7=int32(*_u16(a,uint32(c+d4<<1)))
g8=g7&511
if g8<a8{g5=d4
g6=g7
goto d0
}
if a8!=g8{d5=cs
goto aV
}
*_i32(a,uint32(b))=bP
d5=d4
aV:d6=1
d7=c+d5<<(uint(d6)%32)
jQ=int32(*_u16(a,uint32(d7)))
g9=int32(uint32(jQ)>>9)
if g9==d6{u=d6
goto g
}
ha=2
hb=int32(*_u16(a,uint32(d7+ha)))
if g9==ha{u=hb
goto g
}
jR=int32(*_u16(a,uint32(d7+4)))
u=jR<<16|hb
goto g
dZ:if a6!=0{goto d1
}
if 0<=a5{goto d2
}
*_i32(a,uint32(d2))=ae
a8= -1
bP=af
goto E
W:a7=1
d3=ae+2
if base.B2i32(a5<=d3)&base.B2i32(0<=a5)!=0{u=a7
goto g
}
switch a6-226{case 0:goto d3
default:u=a7
goto g
case 13:goto d4
}
aW:a8=g4
bP=ae+3
goto E
d4:jN=int32(*_u8(a,uint32(l5+af)))
if jN!=191{u=a7
goto g
}
jO=int32(*_u8(a,uint32(l5+d3)))
if jO&254!=190{u=a7
goto g
}
g4= -1
goto aW
d3:jM=int32(*_u8(a,uint32(l5+af)))
if jM!=128{u=a7
goto g
}
g3=int32(*_i8(a,uint32(l5+d3)))
if-65<g3{u=a7
goto g
}
g4=g3&255|256
goto aW
d1:a8=a6
bP=af
goto E
d2:a8=a6
bP=af
goto E
cy:d8=ag&24
if bG==0{d9=d8
goto V
}
if uint32(ag&896)<384{d9=d8
goto V
}
I=cu
C=d8|524288
goto s
dY:if bG!=0{goto d5
}
if!(67108863<uint32(H)){bR=bQ
bS=H&24
cv=ct
goto D
}
d5:bR=bQ
bS=H&1572888
cv=ct
goto D
dW:he=ag
goto dX
cA:ea=0
if base.B2i32(l==2)==ea{ci=I
cj=G
ck=ea
cl=ea
goto aA
}
goto Q
cB:if l2&256==0{goto d6
}
if uint32(eb)<uint32(ec){goto d7
}
hh= -1
d8:e=hh
goto a
d6:if uint32(eb)<uint32(ec){goto d9
}
hg=1
ea:e=hg
goto a
d9:hg= -1
goto ea
d7:hh=1
goto d8
c9:e=0
goto a
da:ed=40
goto db
dc:ee=2031647
goto dd
de:ef=2621480
goto df
eb:if uint32(ff)<12288{goto ec
}
cL=0
cM=cL
cN=cL
cO=cL
cP=cL
aX:if cP!=0{av=cO
z=cP
goto v
}
kd= *_i32(a,uint32(b)+12)
ar=cO
eK=kd
ed:if ar==eK{goto ee
}
cQ=ar+1
*_i32(a,uint32(b)+4)=cQ
bm=int32(*_u8(a,uint32(l3+ar)))
if 0<=base.I32_extend8_s(bm){goto ef
}
if uint32(bm)<=197{goto eg
}
eL=ar+3
*_i32(a,uint32(b)+4)=eL
h7=int32(*_u8(a,uint32(l3+cQ+1)))
if bm!=226{goto eh
}
eM=c+h7<<1+512
eN=eL
aY:eO=int32(*_u16(a,uint32(eM)))
if 3071<uint32(eO){au=eO
cS=eN
il=eK
goto ei
}
bn=eO
ej:eP=b+4
eQ=b+12
if uint32(bn-3072)<4294965248{y=bn
goto j
}
if 2048<=uint32(bn){goto ek
}
bo= *_i32(a,uint32(eQ))
if bm!=0{goto aZ
}
if 0<=bo{goto aZ
}
kg= *_i32(a,uint32(eP))
*_i32(a,uint32(eQ))=kg-1
bs=2
a0:ik= *_i32(a,uint32(b)+12)
eW= *_i32(a,uint32(b)+4)
if 65535<uint32(bs){goto el
}
au=bs
cS=eW
il=ik
ei:if uint32(au)<4096{goto em
}
im=au
in=cS
en:if 383<uint32(im&896){goto eo
}
io=64512
ep:av=in
z=io
v:if cM!=0{J=cM
aA=cN
goto w
}
kn= *_i32(a,uint32(b)+8)
aw=cN
eZ=kn
eq:if aw==eZ{goto er
}
cT=aw+1
*_i32(a,uint32(b))=cT
bt=int32(*_u8(a,uint32(l5+aw)))
if 0<=base.I32_extend8_s(bt){goto es
}
if uint32(bt)<=197{goto et
}
e0=aw+3
*_i32(a,uint32(b))=e0
is=int32(*_u8(a,uint32(l5+cT+1)))
if bt!=226{goto eu
}
e1=c+is<<1+512
e2=e0
a1:e3=int32(*_u16(a,uint32(e1)))
if 3071<uint32(e3){az=e3
cV=e2
iF=eZ
goto ev
}
bu=e3
ew:e4=b+8
if uint32(bu-3072)<4294965248{A=bu
goto k
}
if 2048<=uint32(bu){goto ex
}
bv= *_i32(a,uint32(e4))
if bt!=0{goto a2
}
if 0<=bv{goto a2
}
kq= *_i32(a,uint32(b))
*_i32(a,uint32(e4))=kq-1
bz=2
a3:iE= *_i32(a,uint32(b)+8)
fa= *_i32(a,uint32(b))
if 65535<uint32(bz){goto ey
}
az=bz
cV=fa
iF=iE
ev:if uint32(az)<4096{goto ez
}
iG=az
iH=cV
eA:if 383<uint32(iG&896){goto eB
}
iI=64512
eC:J=iI
aA=iH
w:if J==z{goto eD
}
iL=65535
iM=z&iL
iN=J&iL
if iM!=iN{goto eE
}
if z==2{goto a4
}
iP=16
cM=int32(uint32(J)>>(uint(iP)%32))
cN=aA
cO=av
cP=int32(uint32(z)>>(uint(iP)%32))
goto aX
eF:D=et
g=eu
goto n
dh:D=ah
g=2
goto n
a5:if eu==0{ah=et
eg=hD
goto dg
}
goto eF
eG:if uint32(al)<=3071{goto eH
}
hC=0
eI:et=cE
hD=hx
eu=hC
goto a5
do:hB=ak&65535
if 4096<=uint32(hB){goto eJ
}
if uint32(hB)<=uint32(d){et=cD
hD=hw
eu=0
goto a5
}
D=cD
g=ak&458759|ef
goto n
dp:if uint32(al)<=uint32(d){goto eG
}
D=cE
g=al&7|ed
goto n
dk:if hk==190{bb=3
goto dm
}
cF=64680
es=eh
goto dq
di:ei=c+ba<<1
ej=cB
goto aM
dj:hj=ah+2
*_i32(a,uint32(b)+4)=hj
jU=int32(*_u8(a,uint32(l3+cB)))
ei=c+ba<<7+jU<<1-24832
ej=hj
goto aM
h:ak=v
goto aO
dn:jV= *_i32(a,uint32(c+bb&1023<<1+896))
ak=jV
goto aO
aN:cC=bb&1023+448
ai= *_i32(a,uint32(el))
if ai==bc{ep=cC
goto a6
}
aj=ai+1
bd=int32(*_u8(a,uint32(l3+ai)))
hl=base.I32_extend8_s(bd)
if 0<=hl{goto eK
}
if uint32((hl+58)&255)<252{goto X
}
if aj==bc{goto X
}
hm=int32(*_i8(a,uint32(l3+aj)))
if-65<hm{goto X
}
bf=hm&255+bd<<6-12416
bT=ai+2
F:j0=int32(*_u16(a,uint32(c+cC<<1)))
hp=cC
hq=j0
eL:eo=int32(uint32(hq)>>9)+hp
hr=int32(*_u16(a,uint32(c+eo<<1)))
hs=hr&511
if hs<bf{hp=eo
hq=hr
goto eL
}
if bf!=hs{ep=cC
goto a6
}
*_i32(a,uint32(el))=bT
ep=eo
a6:eq=1
er=c+ep<<(uint(eq)%32)
j1=int32(*_u16(a,uint32(er)))
ht=int32(uint32(j1)>>9)
if ht==eq{v=eq
goto h
}
hu=2
hv=int32(*_u16(a,uint32(er+hu)))
if ht==hu{v=hv
goto h
}
j2=int32(*_u16(a,uint32(er+4)))
v=j2<<16|hv
goto h
eK:if bd!=0{goto eM
}
if 0<=bc{goto eN
}
*_i32(a,uint32(em))=ai
bf= -1
bT=aj
goto F
X:be=1
en=ai+2
if base.B2i32(bc<=en)&base.B2i32(0<=bc)!=0{v=be
goto h
}
switch bd-226{case 0:goto eO
default:v=be
goto h
case 13:goto eP
}
a7:bf=ho
bT=ai+3
goto F
eP:jY=int32(*_u8(a,uint32(l3+aj)))
if jY!=191{v=be
goto h
}
jZ=int32(*_u8(a,uint32(l3+en)))
if jZ&254!=190{v=be
goto h
}
ho= -1
goto a7
eO:jX=int32(*_u8(a,uint32(l3+aj)))
if jX!=128{v=be
goto h
}
hn=int32(*_i8(a,uint32(l3+en)))
if-65<hn{v=be
goto h
}
ho=hn&255|256
goto a7
eM:bf=bd
bT=aj
goto F
eN:bf=bd
bT=aj
goto F
dr:if 383<uint32(hy){goto eQ
}
hz=32
eR:D=es
g=cF&31|hz
goto n
eQ:hz=2621472
goto eR
ds:hA=2097184
goto dt
eJ:D=cD
g=ak&ee|2097184
goto n
eH:hC=al
goto eI
eS:E=eH
x=eI
goto o
dv:E=am
x=2
goto o
a8:if eI==0{am=eH
ev=hY
goto du
}
goto eS
eT:if uint32(aq)<=3071{goto eU
}
hX=0
eV:eH=cJ
hY=hS
eI=hX
goto a8
dC:hW=ap&65535
if 4096<=uint32(hW){goto eW
}
if uint32(hW)<=uint32(d){eH=cI
hY=hR
eI=0
goto a8
}
E=cI
x=ap&458759|ef
goto o
dD:if uint32(aq)<=uint32(d){goto eT
}
E=cJ
x=aq&7|ed
goto o
dy:if hF==190{bh=3
goto dA
}
cK=64680
eG=ew
goto dE
dw:ex=c+bg<<1
ey=cG
goto aP
dx:hE=am+2
*_i32(a,uint32(b))=hE
j4=int32(*_u8(a,uint32(l5+cG)))
ex=c+bg<<7+j4<<1-24832
ey=hE
goto aP
i:ap=w
goto aR
dB:j5= *_i32(a,uint32(c+bh&1023<<1+896))
ap=j5
goto aR
aQ:cH=bh&1023+448
an= *_i32(a,uint32(b))
if an==bi{eD=cH
goto a9
}
ao=an+1
bj=int32(*_u8(a,uint32(l5+an)))
hG=base.I32_extend8_s(bj)
if 0<=hG{goto eX
}
if uint32((hG+58)&255)<252{goto Y
}
if ao==bi{goto Y
}
hH=int32(*_i8(a,uint32(l5+ao)))
if-65<hH{goto Y
}
bl=hH&255+bj<<6-12416
bU=an+2
G:ka=int32(*_u16(a,uint32(c+cH<<1)))
hK=cH
hL=ka
eY:eC=int32(uint32(hL)>>9)+hK
hM=int32(*_u16(a,uint32(c+eC<<1)))
hN=hM&511
if hN<bl{hK=eC
hL=hM
goto eY
}
if bl!=hN{eD=cH
goto a9
}
*_i32(a,uint32(b))=bU
eD=eC
a9:eE=1
eF=c+eD<<(uint(eE)%32)
kb=int32(*_u16(a,uint32(eF)))
hO=int32(uint32(kb)>>9)
if hO==eE{w=eE
goto i
}
hP=2
hQ=int32(*_u16(a,uint32(eF+hP)))
if hO==hP{w=hQ
goto i
}
kc=int32(*_u16(a,uint32(eF+4)))
w=kc<<16|hQ
goto i
eX:if bj!=0{goto eZ
}
if 0<=bi{goto e0
}
*_i32(a,uint32(eA))=an
bl= -1
bU=ao
goto G
Y:bk=1
eB=an+2
if base.B2i32(bi<=eB)&base.B2i32(0<=bi)!=0{w=bk
goto i
}
switch bj-226{case 0:goto e1
default:w=bk
goto i
case 13:goto e2
}
ba:bl=hJ
bU=an+3
goto G
e2:j8=int32(*_u8(a,uint32(l5+ao)))
if j8!=191{w=bk
goto i
}
j9=int32(*_u8(a,uint32(l5+eB)))
if j9&254!=190{w=bk
goto i
}
hJ= -1
goto ba
e1:j7=int32(*_u8(a,uint32(l5+ao)))
if j7!=128{w=bk
goto i
}
hI=int32(*_i8(a,uint32(l5+eB)))
if-65<hI{w=bk
goto i
}
hJ=hI&255|256
goto ba
eZ:bl=bj
bU=ao
goto G
e0:bl=bj
bU=ao
goto G
dF:if 383<uint32(hT){goto e3
}
hU=32
e4:E=eG
x=cK&31|hU
goto o
e3:hU=2621472
goto e4
dG:hV=2097184
goto dH
eW:E=cI
x=ap&ee|2097184
goto o
eU:hX=aq
goto eV
aS:goto eb
dI:eJ=0
if base.B2i32(g==2)==eJ{cx=E
cy=D
cz=eJ
cA=eJ
goto aL
}
goto aS
dJ:if l2&1792==768{goto e5
}
h2=bW
h3=bV
e6:if uint32(h3)<uint32(h2){goto e7
}
h4=1
e8:e=h4
goto a
e5:if 3<uint32(bW){goto e9
}
h0=bW
fa:if 3<uint32(bV){goto fb
}
h1=bV
fc:h2=h0
h3=h1
goto e6
e9:h0=bW^24
goto fa
fb:h1=bV^24
goto fc
e7:h4= -1
goto e8
ec:e=0
goto a
a4:e=0
goto a
fd:av=eX
z=eY
goto v
ee:av=ar
z=2
goto v
bb:if eY==0{ar=eX
eK=iq
goto ed
}
goto fd
fe:if 3071<uint32(au){goto ff
}
ip=au
fg:eX=cS
iq=il
eY=ip
goto bb
el:if uint32(bs&65535)<=uint32(d){eX=eW
iq=ik
eY=bs& -458760
goto bb
}
av=eW
z= -67044352
goto v
em:if uint32(au)<=uint32(d){goto fe
}
av=cS
z=64512
goto v
eh:if h7==190{bn=3
goto ej
}
im=64680
in=eL
goto en
ef:eM=c+bm<<1
eN=cQ
goto aY
eg:h6=ar+2
*_i32(a,uint32(b)+4)=h6
ke=int32(*_u8(a,uint32(l3+cQ)))
eM=c+bm<<7+ke<<1-24832
eN=h6
goto aY
j:bs=y
goto a0
ek:kf= *_i32(a,uint32(c+bn&1023<<1+896))
bs=kf
goto a0
aZ:cR=bn&1023+448
as= *_i32(a,uint32(eP))
if as==bo{eT=cR
goto bc
}
at=as+1
bp=int32(*_u8(a,uint32(l3+as)))
h8=base.I32_extend8_s(bp)
if 0<=h8{goto fh
}
if uint32((h8+58)&255)<252{goto Z
}
if at==bo{goto Z
}
h9=int32(*_i8(a,uint32(l3+at)))
if-65<h9{goto Z
}
br=h9&255+bp<<6-12416
bX=as+2
H:kk=int32(*_u16(a,uint32(c+cR<<1)))
ic=cR
id=kk
fi:eS=int32(uint32(id)>>9)+ic
ie=int32(*_u16(a,uint32(c+eS<<1)))
ig=ie&511
if ig<br{ic=eS
id=ie
goto fi
}
if br!=ig{eT=cR
goto bc
}
*_i32(a,uint32(eP))=bX
eT=eS
bc:eU=1
eV=c+eT<<(uint(eU)%32)
kl=int32(*_u16(a,uint32(eV)))
ih=int32(uint32(kl)>>9)
if ih==eU{y=eU
goto j
}
ii=2
ij=int32(*_u16(a,uint32(eV+ii)))
if ih==ii{y=ij
goto j
}
km=int32(*_u16(a,uint32(eV+4)))
y=km<<16|ij
goto j
fh:if bp!=0{goto fj
}
if 0<=bo{goto fk
}
*_i32(a,uint32(eQ))=as
br= -1
bX=at
goto H
Z:bq=1
eR=as+2
if base.B2i32(bo<=eR)&base.B2i32(0<=bo)!=0{y=bq
goto j
}
switch bp-226{case 0:goto fl
default:y=bq
goto j
case 13:goto fm
}
bd:br=ib
bX=as+3
goto H
fm:ki=int32(*_u8(a,uint32(l3+at)))
if ki!=191{y=bq
goto j
}
kj=int32(*_u8(a,uint32(l3+eR)))
if kj&254!=190{y=bq
goto j
}
ib= -1
goto bd
fl:kh=int32(*_u8(a,uint32(l3+at)))
if kh!=128{y=bq
goto j
}
ia=int32(*_i8(a,uint32(l3+eR)))
if-65<ia{y=bq
goto j
}
ib=ia&255|256
goto bd
fj:br=bp
bX=at
goto H
fk:br=bp
bX=at
goto H
eo:io= -67044352
goto ep
ff:ip=au&4088
goto fg
fn:J=fc
aA=fb
goto w
er:J=2
aA=aw
goto w
be:if fc==0{aw=fb
eZ=iK
goto eq
}
goto fn
fo:if 3071<uint32(az){goto fp
}
iJ=az
fq:fb=cV
iK=iF
fc=iJ
goto be
ey:if uint32(bz&65535)<=uint32(d){fb=fa
iK=iE
fc=bz& -458760
goto be
}
J= -67044352
aA=fa
goto w
ez:if uint32(az)<=uint32(d){goto fo
}
J=64512
aA=cV
goto w
eu:if is==190{bu=3
goto ew
}
iG=64680
iH=e0
goto eA
es:e1=c+bt<<1
e2=cT
goto a1
et:ir=aw+2
*_i32(a,uint32(b))=ir
ko=int32(*_u8(a,uint32(l5+cT)))
e1=c+bt<<7+ko<<1-24832
e2=ir
goto a1
k:bz=A
goto a3
ex:kp= *_i32(a,uint32(c+bu&1023<<1+896))
bz=kp
goto a3
a2:cU=bu&1023+448
ax= *_i32(a,uint32(b))
if ax==bv{e7=cU
goto bf
}
ay=ax+1
bw=int32(*_u8(a,uint32(l5+ax)))
it=base.I32_extend8_s(bw)
if 0<=it{goto fr
}
if uint32((it+58)&255)<252{goto aa
}
if ay==bv{goto aa
}
iu=int32(*_i8(a,uint32(l5+ay)))
if-65<iu{goto aa
}
by=iu&255+bw<<6-12416
bY=ax+2
I:ku=int32(*_u16(a,uint32(c+cU<<1)))
ix=cU
iy=ku
fs:e6=int32(uint32(iy)>>9)+ix
iz=int32(*_u16(a,uint32(c+e6<<1)))
iA=iz&511
if iA<by{ix=e6
iy=iz
goto fs
}
if by!=iA{e7=cU
goto bf
}
*_i32(a,uint32(b))=bY
e7=e6
bf:e8=1
e9=c+e7<<(uint(e8)%32)
kv=int32(*_u16(a,uint32(e9)))
iB=int32(uint32(kv)>>9)
if iB==e8{A=e8
goto k
}
iC=2
iD=int32(*_u16(a,uint32(e9+iC)))
if iB==iC{A=iD
goto k
}
kw=int32(*_u16(a,uint32(e9+4)))
A=kw<<16|iD
goto k
fr:if bw!=0{goto ft
}
if 0<=bv{goto fu
}
*_i32(a,uint32(e4))=ax
by= -1
bY=ay
goto I
aa:bx=1
e5=ax+2
if base.B2i32(bv<=e5)&base.B2i32(0<=bv)!=0{A=bx
goto k
}
switch bw-226{case 0:goto fv
default:A=bx
goto k
case 13:goto fw
}
bg:by=iw
bY=ax+3
goto I
fw:ks=int32(*_u8(a,uint32(l5+ay)))
if ks!=191{A=bx
goto k
}
kt=int32(*_u8(a,uint32(l5+e5)))
if kt&254!=190{A=bx
goto k
}
iw= -1
goto bg
fv:kr=int32(*_u8(a,uint32(l5+ay)))
if kr!=128{A=bx
goto k
}
iv=int32(*_i8(a,uint32(l5+e5)))
if-65<iv{A=bx
goto k
}
iw=iv&255|256
goto bg
ft:by=bw
bY=ay
goto I
fu:by=bw
bY=ay
goto I
eB:iI= -67044352
goto eC
fp:iJ=az&4088
goto fq
eD:cW=0
if base.B2i32(z==2)==cW{cM=cW
cN=aA
cO=av
cP=cW
goto aX
}
e=cW
goto a
eE:if uint32(iM)<uint32(iN){goto fx
}
iO=1
fy:e=iO
goto a
fx:iO= -1
goto fy
goto a4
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
