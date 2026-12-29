//go:build !arm64 && !amd64

package p95
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p94"
"unsafe"
)
func Fn533(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,cn,x,a3,co,aa,cp,a4,a5,cq,a6,cr,ab,a7,cs,a8 int32
var a9,ac,ct,ba,bb,cu,bc,cv,ad,bd,cw,be,bf,bg,cx,bh int32
var aD,bi,q,cy,aE,cz,bj,bk,i,cA,cB,aF,cC,r,cD,aG int32
var y,cE,bl,c,cF,bm,cG,bn,bo,cH,K,bp,cI,ae,cJ,cK int32
var bq,cL,cM,cN,br,cO,cP,cQ,cR,cS,cT,cU,cV,cW,bs,cX int32
var cY,cZ,c0,c1,bt,c2,S,L,b,c3,c4,bu,c5,z,c6,af int32
var c7,ag,c8,c9,da,bv,db,dc,dd,de,df,ah,dg,dh,di,dj int32
var dk,dl,dm,aH,dn,do,N,dp,dq,dr,ds,dt,du,dv,bw,dw int32
var aI,dx,dy,bx,dz,by,dA,dB,dC,bz,dD,dE,dF,aJ,dG,bA int32
var dH,bB,bC,bD,dI,dJ,dK,aK,dL,dM,dN,bE,dO,dP,dQ,bF int32
var dR,ai,bG,dS,dT,bH,p,aj,A,bI,ak,dU,bJ,B,T,al int32
var dV,dW,dX,am,O,dY,dZ,d0,aL,d1,d2,d3,d4,aM,d5,d6 int32
var d7,aN,d8,d9,ea,eb,ec,ed,aO,ee,ef,eg,aP,bK,eh,bL int32
var an,g,f,aQ,e,bM,h,ei,ej,ek,aR,el,em,aS,U,ao int32
var en,eo,ep,C,eq,er,es,et,eu,bN,ev,bO,ew,bP,aT,ex int32
var bQ,bR,bS,bT,bU,ey,bV,ez,eA,aU,eB,bW,V,ap,eC,eD int32
var eE,W,eF,eG,eH,eI,bX,eJ,bY,bZ,eK,eL,eM,D,eN,eO int32
var eP,aV,eQ,eR,eS,eT,eU,eV,eW,j,eX,P,eY,eZ,e0,e1 int32
var b0,e2,X,aq,ar,e3,e4,e5,e6,e7,e8,e9,as,at,fa,au int32
var fb,fc,fd,fe,ff,fg,fh,fi,Q,av,Y,aw,aW,b1,aX,fj int32
var b2,b3,fk,fl,b4,fm,b5,fn,b6,fo,fp,fq,k,l,n,o int32
var b7,b8,fr,fs,aY,ft,b9,ca,cb,cc,E,F,G,H,I,J int32
var fu,fv,fw,fx,fy,fz,fA,fB,cd,fC,s,fD,fE,ce,fF,ax int32
var fG,aZ,fH,fI,fJ,cf,fK,fL,fM,fN,a0,fO,fP,Z,cg,fQ int32
var ch,ci,fR,R,cj,fS,ay,fT,fU,ck,fV,a1,a2,t,u,v int32
var w,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,cl,cm,az,aA int32
var aB,aC,f7 int32
_,_,_,_,_,_,_,_,_,_,_=dB,dJ,d3,ef,eN,fh,fk,fo,fY,f0,f2
d=0
cn=m.G0
x=cn-16
m.G0=x
*_i32(a,uint32(x)+8)=d
a3= *_i32(a,uint32(l0)+28)
if uint32(a3-5)<=4294967293{goto D
}
aa=l0+48
cp=int32(*_u8(a,uint32(l0)+56))
if cp!=6{goto E
}
a6= *_i32(a,uint32(aa))
if a6!=0{ab=a6
goto o
}
cr= *_i32(a,16)
a8=0
a9=cr
F:ac=l0- -64
ct=int32(*_u8(a,uint32(l0)+72))
if ct!=6{goto G
}
bc= *_i32(a,uint32(ac))
if bc!=0{ad=bc
goto p
}
cv= *_i32(a,16)
be=cv
bf=0
H:bg=l0+80
if a3!=3{goto I
}
aD=0
J: *_i32(a,uint32(l1)+8)=2
bi=0
q=Fn568(m,bg,x+15,3,bi,bi)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if q==0{goto K
}
if aD!=0{goto L
}
bj=bg
M:bk=0
i=Fn577(m,bj,bk,9844351,bk,4)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if i==0{goto N
}
r=Fn582(m,a8+20,a9,1,8685424)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if r==0{goto O
}
y=Fn582(m,bf+20,be,2,8437053)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if y==0{goto P
}
c=Fn19206(m,r,x+8)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if c==0{goto Q
}
if c==0{goto R
}
cP= *_i32(a,uint32(c)+16)
cQ=Fn19065(m,cP)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ==23{goto q
}
cS= *_i32(a,uint32(c)+16)
cT=Fn19065(m,cS)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT==24{goto q
}
Fn17928(m)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn17929(m,9131698,485,8473991)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
bs=0
Fn17930(m,33,113,bs,bs)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Z=0
e:if Z!=0{goto S
}
cg=Fn17917(m)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if cg==0{t=c
u=i
v=y
w=r
goto c
}
ch= *(*int32)(unsafe.Add(a,_consts[0]))
if ch==0{goto T
}
R=ch
U:cj=cg
V:fS= *_i32(a,uint32(R)+64)
ay=base.I32_rem_s(fS+1,int32(16))
*_i32(a,uint32(R)+64)=ay
fT= *_i32(a,uint32(R)+68)
if fT==ay{goto W
}
X: *_i32(a,uint32(R+ay<<2))=cj
ck=Fn17917(m)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if ck!=0{cj=ck
goto V
}
t=c
u=i
v=y
w=r
c:Fn19175(m,t)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fX= *_i32(a,uint32(x)+8)
fY=Fn17198(m,fX)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
f0=Fn17198(m,w)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
f2=Fn17198(m,v)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if q==0{goto r
}
f4=int32(*_u8(a,uint32(x)+15))
if f4&1==0{goto r
}
Fn20024(m,q)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
r:Fn18570(m,u)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
Y:m.G0=x+16
return
f:Fn11503(m,aC,aB,0,aA,az)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
goto Y
D:Fn11502(m,3,4)
a=m.M
co=m.ExcPending
if co==0{az=d
aA=d
aB=d
aC=1
goto f
}
a:return
s:az=cl
aA=16
aB=cm
aC=9
goto f
o:a7= *_i32(a,uint32(ab)+16)
cs=Fn37997(m,ab+20)
a=m.M
if a7==cs{a8=ab
a9=a7
goto F
}
az=aa
aA=16
aB=1
aC=9
goto f
E:a4=1
a5=Fn11520(m,aa,a4)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if a5!=0{ab=a5
goto o
}
cl=aa
cm=a4
goto s
p:bd= *_i32(a,uint32(ad)+16)
cw=Fn37997(m,ad+20)
a=m.M
if bd==cw{be=bd
bf=ad
goto H
}
az=ac
aA=16
aB=2
aC=9
goto f
G:ba=2
bb=Fn11520(m,ac,ba)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if bb==0{cl=ac
cm=ba
goto s
}
ad=bb
goto p
I:cx=int32(*_u8(a,uint32(l0)+104))
if cx!=1{goto Z
}
bh=0
aa:aD=bh
goto J
Z:bh=l0+96
goto aa
h:a2=0
t=a1
u=a2
v=a2
w=a2
goto c
K:aE=0
Fn10898(m,aE,2,9027122,aE)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
a1=aE
goto h
L:bj=aD
goto M
N:cB= *(*int32)(unsafe.Add(a,_consts[1]))
if cB!=0{goto ab
}
aF=0
Fn10898(m,aF,2,8414972,aF)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
a1=aF
goto h
ab:a1=0
goto h
O:aG=0
t=aG
u=i
v=aG
w=aG
goto c
P:bl=0
t=bl
u=i
v=bl
w=r
goto c
Q:bm=Fn17917(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if bm==0{goto ac
}
bn= *(*int32)(unsafe.Add(a,_consts[0]))
if bn==0{goto ad
}
K=bn
ae:bp=bm
af:cI= *_i32(a,uint32(K)+64)
ae=base.I32_rem_s(cI+1,int32(16))
*_i32(a,uint32(K)+64)=ae
cJ= *_i32(a,uint32(K)+68)
if cJ==ae{goto ag
}
ah: *_i32(a,uint32(K+ae<<2))=bp
bq=Fn17917(m)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if bq!=0{bp=bq
goto af
}
t=0
u=i
v=y
w=r
goto c
ac:t=0
u=i
v=y
w=r
goto c
ad:bo=Fn11492(m,1,72)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=bo
K=bo
goto ae
ag:cK=base.I32_rem_s(base.I32_extend8_s(ae+1),int32(16))
*_i32(a,uint32(K)+68)=cK
goto ah
R:Fn17928(m)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Fn17929(m,9131698,479,8473991)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
br=0
Fn17930(m,33,143,br,br)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Z=0
goto e
q:if q==0{goto t
}
cY=Fn19830(m,q,i)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY!=0{goto t
}
Fn17928(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn17929(m,9131698,491,8473991)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
bt=0
Fn17930(m,33,127,bt,bt)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Z=0
goto e
t:S=0
L=m.G0
b=L+ -64
m.G0=b
*_i32(a,uint32(b)+60)=S
*_i32(a,uint32(b)+56)=S
*_i32(a,uint32(b)+52)=S
if c==S{goto ai
}
if c!=0{goto aj
}
z=0
ak:if z==0{goto al
}
c6= *_i32(a,uint32(z))
af=c6
am:if z==0{goto an
}
c7= *_i32(a,uint32(z)+4)
ag=c7
ao:c8= *_i32(a,uint32(c)+20)
if c8==0{goto ap
}
dc= *_i32(a,uint32(c)+16)
dd=Fn19065(m,dc)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(c)+8)=0
switch dd-22{case 0:goto aq
case 1:goto ar
case 2:goto as
default:}
Fn17928(m)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn17929(m,9122206,507,8983832)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bF=0
Fn17930(m,33,112,bF,bF)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
ai=d
i:bG=0
b9=ai
ca=bG
cb=bG
at:cc=0
E=cb
F=cc
G=cc
H=b9
I=ca
J=d
d:Fn18028(m,I)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv= *_i32(a,uint32(b)+56)
fw= *_i32(a,uint32(b)+52)
Fn18831(m,fv,fw,9122206,675)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
Fn18831(m,F,J,9122206,676)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
Fn17223(m,G)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
Fn17223(m,E)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
Fn17223(m,H)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
cd=0
Fn17223(m,cd)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
s=cd
j:m.G0=b- -64
if s==0{goto au
}
ax=Fn18826(m,4096,9131698,522)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if ax!=0{goto u
}
av:a0=0
v:Fn18829(m,ax,9131698,540)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
Fn17223(m,s)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
Z=a0
goto e
ai:Fn17928(m)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn17929(m,9122206,445,8983832)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
bu=0
Fn17930(m,33,143,bu,bu)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
s=d
goto j
aj:z=c+24
goto ak
al:af=0
goto am
an:ag=0
goto ao
ap:Fn17928(m)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn17929(m,9122206,454,8983832)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bv=0
Fn17930(m,33,122,bv,bv)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
s=d
goto j
w:Fn17928(m)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
Fn17929(m,9122206,513,8983832)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
aY=0
Fn17930(m,33,122,aY,aY)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
b9=aY
ca=b8
cb=0
goto at
b:b7=0
E=k
F=b7
G=l
H=n
I=o
J=b7
goto d
k:aW=0
b1= *_i32(a,uint32(av))
if b1<=aW{goto aw
}
b4=0
fm= *_i32(a,uint32(av)+8)
b5=Fn17258(m,fm,b1)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if b5==0{E=b4
F=b4
G=Q
H=aW
I=Y
J=aw
goto d
}
b6=b5
ax:fo=Fn17220(m,Q,b6)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
Fn18028(m,Y)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
s=Q
goto j
x:h=Fn17197(m,24169956)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if h==0{goto ay
}
if g==0{goto az
}
em= *_i32(a,uint32(g))
aS=em
aA:if q!=0{goto aB
}
if aS<=0{goto y
}
bW=0
V=bW
aC:ap=0
if g==ap{W=ap
goto l
}
if V<0{W=ap
goto l
}
eC= *_i32(a,uint32(g))
if eC<=V{W=ap
goto l
}
eD= *_i32(a,uint32(g)+4)
eE= *_i32(a,uint32(eD+V<<2))
W=eE
l: *_i32(a,uint32(W)+20)=z
eF= *_i32(a,uint32(e)+8)
eG=Fn19193(m,L+-8,L+-12,W,i,eF)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if eG<0{k=bW
l=f
n=h
o=e
goto b
}
Fn17914(m)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
bX=V+1
if g==0{goto aD
}
eJ= *_i32(a,uint32(g))
bY=eJ
aE:if bX<bY{V=bX
goto aC
}
y:D=0
*_i32(a,uint32(b)+60)=D
eN=Fn17205(m,h,129,D,L+-4)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
eP= *_i32(a,uint32(b)+60)
aV=0
eQ=Fn18031(m,eP,e,aV,aV,aV)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if eQ<=0{k=D
l=f
n=h
o=e
goto b
}
eS= *_i32(a,uint32(b)+60)
eT= *_i32(a,uint32(bM)+4)
eU=Fn18068(m,eS,eT)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eU<=0{k=D
l=f
n=h
o=e
goto b
}
eW= *_i32(a,uint32(b)+60)
j=Fn18078(m,eW)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if j<=0{k=D
l=f
n=h
o=e
goto b
}
P=Fn18826(m,j,9122206,613)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if P==0{goto aF
}
eZ= *_i32(a,uint32(b)+60)
e0=Fn18047(m,eZ,P)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if e0<=0{E=D
F=P
G=f
H=h
I=e
J=j
goto d
}
b0= *_i32(a,uint32(b)+56)
if b0!=0{goto aG
}
*_i32(a,uint32(b)+52)=j
*_i32(a,uint32(b)+56)=P
X=0
aq=P
ar=j
aH:e3= *_i32(a,uint32(b)+60)
e4=Fn18078(m,e3)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if e4==ar{goto aI
}
e6= *_i32(a,uint32(b)+60)
e7=Fn18043(m,e6,ar)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if 0<e7{goto aJ
}
Fn18831(m,aq,ar,9122206,632)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
*_i32(a,uint32(b)+52)=j
*_i32(a,uint32(b)+56)=X
as=0
at=X
z:Fn17914(m)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
au=0
fb= *_i32(a,uint32(b)+60)
fc=Fn18031(m,fb,au,at,au,au)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc<=0{goto aK
}
fe= *_i32(a,uint32(b)+52)
Fn18831(m,at,fe,9122206,643)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
*_i32(a,uint32(b)+56)=0
Fn18831(m,as,j,9122206,645)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if f==0{goto aL
}
fh=Fn17220(m,f,h)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
Q=f
av=aQ
Y=e
aw=j
goto k
aM:ak=0
if p==ak{an=ak
goto A
}
if p==0{goto aN
}
dU= *_i32(a,uint32(p))
bJ=dU
aO:if bJ<=0{an=ak
goto A
}
B=ak
T=d
aP:al=0
if p==al{am=al
goto m
}
if T<0{am=al
goto m
}
dV= *_i32(a,uint32(p))
if dV<=T{am=al
goto m
}
dW= *_i32(a,uint32(p)+4)
dX= *_i32(a,uint32(dW+T<<2))
am=dX
m:O=Fn17197(m,24170012)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if O==0{goto aQ
}
d2= *_i32(a,uint32(am))
d3=Fn19064(m,b,50,d2,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
aM=Fn18003(m,af,b,ag)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if aM==0{goto aR
}
d9=Fn17205(m,O,111,0,aM)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn17981(m,aM)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if d9<=0{goto aS
}
if B==0{goto aT
}
ef=Fn17220(m,B,O)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
aP=B
aU:bK=T+1
if p==0{goto aV
}
eh= *_i32(a,uint32(p))
bL=eh
aW:if bK<bL{B=aP
T=bK
goto aP
}
an=aP
A:if A!=0{g=bH
f=an
aQ=aj
e=A
bM=bI
goto x
}
Q=an
av=aj
Y=0
aw=d
goto k
aX:if bC==0{b8=aK
goto w
}
g=dH
f=0
aQ=bC
e=aK
bM=bD
goto x
B:if aj!=0{goto aM
}
b8=A
goto w
C:dS= *_i32(a,uint32(c)+20)
dT= *_i32(a,uint32(dS)+4)
bH=S
p=dT
aj=N
A=d
bI=d
goto B
ar:bA= *_i32(a,uint32(c)+20)
dH= *_i32(a,uint32(bA)+4)
bB= *_i32(a,uint32(bA)+8)
bC= *_i32(a,uint32(bB)+8)
bD= *_i32(a,uint32(bB)+4)
dI= *_i32(a,uint32(bD))
dJ=Fn19064(m,b,50,dI,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
aK=Fn18049(m,af,b,ag)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if aK!=0{goto aX
}
Fn17928(m)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
Fn17929(m,9122206,502,8983832)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
bE=0
Fn17930(m,33,111,bE,bE)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
ai=d
goto i
as:aI= *_i32(a,uint32(c)+20)
dx= *_i32(a,uint32(aI)+4)
dy= *_i32(a,uint32(aI)+24)
bx= *_i32(a,uint32(aI)+20)
dz= *_i32(a,uint32(bx)+8)
by= *_i32(a,uint32(bx)+4)
dA= *_i32(a,uint32(by))
dB=Fn19064(m,b,50,dA,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
bz=Fn18049(m,af,b,ag)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if bz!=0{bH=dy
p=dx
aj=dz
A=bz
bI=by
goto B
}
Fn17928(m)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn17929(m,9122206,488,8983832)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
aJ=0
Fn17930(m,33,111,aJ,aJ)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
ai=aJ
goto i
aq:df= *_i32(a,uint32(c)+20)
ah= *_i32(a,uint32(df)+20)
dg= *_i32(a,uint32(ah)+16)
dh=Fn19065(m,dg)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==21{goto aY
}
dk= *_i32(a,uint32(ah)+16)
dl=Fn19065(m,dk)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if uint32(dl-21)<6{N=d
goto g
}
aH= *_i32(a,uint32(ah)+20)
if aH==0{N=d
goto g
}
dn= *_i32(a,uint32(aH))
if dn!=4{N=d
goto g
}
do= *_i32(a,uint32(aH)+4)
N=do
g:dp= *_i32(a,uint32(c)+16)
dq=Fn19065(m,dp)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq==22{goto aZ
}
a0:if N!=0{goto C
}
Fn17928(m)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn17929(m,9122206,471,8983832)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
bw=0
Fn17930(m,33,155,bw,bw)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
ai=d
goto i
aY:dj= *_i32(a,uint32(ah)+20)
N=dj
goto g
aZ:ds=Fn19198(m,c,2,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds!=0{goto C
}
goto a0
aN:bJ= -1
goto aO
aQ:Fn17928(m)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
Fn17929(m,9122206,522,8983832)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
aL=0
Fn17930(m,33,524320,aL,aL)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
k=0
l=B
n=aL
o=A
goto b
aR:Fn17928(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn17929(m,9122206,531,8983832)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
aN=0
Fn17930(m,33,109,aN,aN)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
k=O
l=B
n=aN
o=A
goto b
aS:Fn17928(m)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
Fn17929(m,9122206,537,8983832)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
aO=0
Fn17930(m,33,524320,aO,aO)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
k=O
l=B
n=aO
o=A
goto b
aT:aP=O
goto aU
aV:bL= -1
goto aW
ay:Fn17928(m)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
Fn17929(m,9122206,551,8983832)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
aR=0
Fn17930(m,33,524320,aR,aR)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
k=0
l=f
n=aR
o=e
goto b
az:aS= -1
goto aA
a1: *_i32(a,uint32(C)+20)=z
bZ=0
eK=Fn19193(m,L+-8,L+-12,C,i,bZ)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
if eK<0{k=bZ
l=f
n=h
o=e
goto b
}
Fn17914(m)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
goto y
aB:if 0<aS{goto a2
}
a3:Fn17928(m)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
Fn17929(m,9122206,574,8983832)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
aU=0
Fn17930(m,33,115,aU,aU)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
k=aU
l=f
n=h
o=e
goto b
a2:U=0
a4:ao=0
if g==ao{C=ao
goto n
}
if U<0{C=ao
goto n
}
en= *_i32(a,uint32(g))
if en<=U{C=ao
goto n
}
eo= *_i32(a,uint32(g)+4)
ep= *_i32(a,uint32(eo+U<<2))
C=ep
n:eq= *_i32(a,uint32(C)+4)
er= *_i32(a,uint32(eq))
es= *_i32(a,uint32(q)+28)
et=Fn19817(m,er,es)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if et==0{goto a5
}
a6:bU=U+1
if g==0{goto a7
}
ey= *_i32(a,uint32(g))
bV=ey
a8:if bU<bV{U=bU
goto a4
}
goto a3
a5:bN=q+4
ev= *_i32(a,uint32(C)+4)
bO= *_i32(a,uint32(ev)+4)
ew= *_i32(a,uint32(bN)+4)
bP=256
aT=ew&bP
ex= *_i32(a,uint32(bO)+4)
if aT!=ex&bP{goto a9
}
bR=Fn17056(m,bN,bO)
a=m.M
if aT!=0{goto ba
}
bS=bR
bb:bT=bS
bc:if bT==0{goto a1
}
goto a6
a9:if aT!=0{goto bd
}
bQ=1
be:bT=bQ
goto bc
bd:bQ= -1
goto be
ba:bS=0-bR
goto bb
a7:bV= -1
goto a8
aD:bY= -1
goto aE
aF:E=D
F=0
G=f
H=h
I=e
J=j
goto d
aG:e2= *_i32(a,uint32(b)+52)
X=P
aq=b0
ar=e2
goto aH
aI:as=X
at=aq
goto z
aJ:as=X
at=aq
goto z
aK:E=au
F=as
G=f
H=h
I=e
J=j
goto d
aL:Q=h
av=aQ
Y=e
aw=j
goto k
aw:aX=Fn17197(m,24127388)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if aX==0{goto bf
}
b3=0
fk=Fn17205(m,aX,130,b3,b3)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
b6=aX
goto ax
bf:b2=0
E=b2
F=b2
G=Q
H=aW
I=Y
J=aw
goto d
au:Fn17928(m)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
Fn17929(m,9131698,496,8473991)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
ce=0
Fn17930(m,33,119,ce,ce)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
Z=0
goto e
u:aZ=Fn17207(m,s,ax,4096)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
if aZ<=0{goto bg
}
fM=Fn17210(m,y,ax,aZ)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if fM==aZ{goto u
}
goto av
bg:fI= *_i32(a,uint32(s)+4)
fJ= *_i32(a,uint32(fI))
if fJ!=522{a0=1
goto v
}
cf=0
fK=Fn17205(m,s,113,cf,cf)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
a0=base.B2i32(0<fK)
goto v
S: *_i32(a,uint32(l1)+8)=3
t=c
u=i
v=y
w=r
goto c
T:ci=Fn11492(m,1,72)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=ci
R=ci
goto U
W:fU=base.I32_rem_s(base.I32_extend8_s(ay+1),int32(16))
*_i32(a,uint32(R)+68)=fU
goto X
}
func Fn691(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var co,cp,cq,d,ac,aM,cr,cs,ct,cu,b,cv,ad,cw,aN,ae int32
var aO,S,T,aP,cx,cy,aQ,af,aR,ag,U,cz,cA,aS,cB,cC int32
var aT,V,ah,C,D,s,cD,cE,aU,cF,ai,cG,cH,cI,aV,cJ int32
var aj,cK,y,aW,ak,W,al,X,am,J,aX,aY,aZ,an,K,L int32
var ao,a0,a1,a2,a3,ap,t,E,F,cL,cM,a4,cN,a5,cO,a6 int32
var N,cP,Y,a7,aq,a8,i,j,a9,cQ,ba,cR,cS,Z,cT,cU int32
var bb,k,l,bc,bd,ar,be,cV,bf,cW,G,cX,cY,as,cZ,c0 int32
var c1,c2,c3,z,aa,bg,at,bh,au,q,n,bi,bj,av,bk,H int32
var bl,aw,bm,g,ax,ay,bn,c4,c5,I,bo,c6,c7,bp,bq,c8 int32
var c9,da,db,br,dc,dd,bs,de,bt,df,bu,bv,bw,dg,dh,di int32
var bx,by,dj,dk,bz,dl,dm,bA,u,az,aA,bB,aB,aC,aD,bC int32
var bD,bE,aE,bF,bG,dn,do,dp,bH,dq,dr,ds,bI,dt,du,dv int32
var aF,dw,dx,dy,dz,c,dA,dB,dC,bJ,dD,O,bK,aG,ab,bL int32
var bM,aH,bN,dE,aI,bO,bP,bQ,bR,bS,P,bT,bU,bV,aJ,dF int32
var bW,dG,bX,dH,dI,dJ,dK,dL,e,dM,o,dN,dO,dP,dQ,dR int32
var bY,dS,bZ,dT,b0,dU,b1,dV,b2,b3,dW,dX,dY,dZ,d0,d1 int32
var b4,v,f,d2,p,d3,d4,d5,d6,d7,b5,d8,b6,d9,b7,ea int32
var b8,eb,b9,ca,ec,ed,ee,ef,eg,eh,cb,w,cc,ei,ej,cd int32
var ek,el,em,ce,en,eo,Q,r,ep,cf,aK,cg,eq,er,es,et int32
var eu,ev,A,ew,R,ch,ex,ci,ey,cj,ck,ez,eA,eB,eC,eD int32
var eE,B,eF,x,eG,eH,cl,cm,eI,h int32
var cn,eJ,eK,aL,eL,eM,eN,eO,eP,eQ,eR int64
_,_,_,_,_=cv,cV,do,dw,eJ
co=m.G0
cp=m.G4
if co-cp<65536{goto E
}
cq=m.G0
d=cq-208
m.G0=d
if l1==0{b=l0
goto r
}
ac= *(*int32)(unsafe.Add(a,_consts[2]))
if ac==0{b=l0
goto r
}
aM=20
cr= *_i32(a,uint32(ac)+16)
cs= *_i32(a,uint32(l0)+16)
ct=Fn13785(m,ac+aM,cr,l0+aM,cs)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
b=ct
r:cv=27968928
cn= *_i64(a,uint32(b)+8)
if cn==0{goto F
}
aL=cn
G:ad= *(*int32)(unsafe.Add(a,_consts[3]))
cw= *(*int32)(unsafe.Add(a,_consts[4]))
aN= *_i32(a,uint32(ad+(cw|base.I32_wrap_i64(aL))<<2))
if aN== -1{goto H
}
ae=aN+ad
aO= *_i32(a,uint32(ae)+24)
if aO==b{ag=ae
goto s
}
S=ae
T=aO
I:eL= *_i64(a,uint32(S)+16)
if eL!=aL{goto j
}
if T==0{goto j
}
aP= *_i32(a,uint32(T)+16)
cx= *_i32(a,uint32(b)+16)
if aP!=cx{goto j
}
cy=Fn37983(m,T+20,b+20,aP)
a=m.M
if cy==0{ag=S
goto s
}
j:aQ= *_i32(a,uint32(S)+12)
if aQ== -1{goto J
}
af=aQ+ad
aR= *_i32(a,uint32(af)+24)
if aR!=b{S=af
T=aR
goto I
}
ag=af
s:U=ag
t:if U!=0{goto K
}
aT= *_i32(a,uint32(l0)+16)
V=0
L:ah=l0+V
C=int32(*_i8(a,uint32(ah+20)))
D=C&255
if base.B2i32(5<=uint32(D-9))&base.B2i32(D!=32)==0{goto M
}
s=l0+20+aT
if uint32(s)<=uint32(ah+20){goto N
}
if base.B2i32(uint32(D-48)<10)|base.B2i32(uint32(D|32-97)<26)!=0{goto u
}
if D==92{goto u
}
if D!=0{goto O
}
u:if l0==b{goto k
}
cH=int32(*_u8(a,uint32(b)+4))
if cH&64!=0{goto k
}
cI= *_i32(a,uint32(b))
aV=cI-1
*_i32(a,uint32(b))=aV
if aV!=0{goto k
}
Fn11415(m,b)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
k:aj=0
Fn10898(m,aj,2,8886149,aj)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=1
h=aj
d:m.G0=d+208
return h
E:base.Wasm_trap_unreachable()
for{}
a:return 0
F:eJ=Fn13772(m,b)
a=m.M
eK= *_i64(a,uint32(b)+8)
aL=eK
goto G
H:U=0
goto t
J:U=0
goto t
K:if l0==b{goto l
}
cz=int32(*_u8(a,uint32(b)+4))
if cz&64!=0{goto l
}
cA= *_i32(a,uint32(b))
aS=cA-1
*_i32(a,uint32(b))=aS
if aS!=0{goto l
}
Fn11415(m,b)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
l:cC= *_i32(a,uint32(U))
h=cC
goto d
M:V=V+1
goto L
N:if l0==b{goto m
}
cD=int32(*_u8(a,uint32(b)+4))
if cD&64!=0{goto m
}
cE= *_i32(a,uint32(b))
aU=cE-1
*_i32(a,uint32(b))=aU
if aU!=0{goto m
}
Fn11415(m,b)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
m:ai=0
Fn10898(m,ai,2,8738122,ai)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=1
h=ai
goto d
O:y=ah+21
aW=Fn37982(m,9335843,C,15)
a=m.M
if aW==0{X=C
goto v
}
ak=int32(*_u8(a,uint32(aW)+5))
W=base.I32_extend8_s(ak)
if C&255==ak{X=W
goto v
}
al=9005412
if uint32(y)<uint32(s){goto P
}
t=y
E=W
F=al
h:if uint32(s)<=uint32(t){goto Q
}
a6=t-l0-V-21
N=Fn11472(m,y,a6)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Y=0
a7=t+1
if uint32(a7)<uint32(s){goto R
}
ar=Y
be=Y
S:cV=base.B2i32(l0==b)
if l0==b{aF=0
goto w
}
bf= *(*int32)(unsafe.Add(a,_consts[2]))
cW= *_i32(a,uint32(bf)+16)
G=Fn13295(m,27969048,bf+20,cW)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY=int32(*_u8(a,uint32(G)+8))
if cY==1{goto T
}
dv= *_i32(a,uint32(G))
aF=dv
w:dw=27969108
dx= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(dx)+20)=aF
dy= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(dy)+40)=be
dz= *(*int32)(unsafe.Add(a,_consts[6]))
c=Fn645(m,N,a6,ar,d+56,d+60,dz)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if c==0{goto U
}
Fn11415(m,N)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK= *(*int32)(unsafe.Add(a,_consts[7]))
if dK==4096{goto V
}
W: *_i32(a,uint32(d)+84)=ar
*_i32(a,uint32(d)+64)=c
*_i64(a,uint32(d)+68)=0
*_i32(a,uint32(d)+88)=0
e=d+80
if e!=0{goto X
}
v=4
f:if 0<=v{goto Y
}
cc=v
Z:if l0==b{goto n
}
ei=int32(*_u8(a,uint32(b)+4))
if ei&64!=0{goto n
}
ej= *_i32(a,uint32(b))
cd=ej-1
*_i32(a,uint32(b))=cd
if cd!=0{goto n
}
Fn11415(m,b)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
n:el= *_i32(a,uint32(d)+64)
Fn641(m,el)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
*_i32(a,uint32(d)+32)=cc
ce=0
Fn10898(m,ce,2,9097829,d+32)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=1
h=ce
goto d
P:K=y
L=1
aa:ao=int32(*_u8(a,uint32(K)))
if ao!=92{goto x
}
a0=K+1
if uint32(s)<=uint32(a0){goto x
}
a2=a0
a3=L
ab:ap=a2+1
if uint32(ap)<uint32(s){K=ap
L=a3
goto aa
}
t=ap
E=W
F=al
goto h
v:am=9005452
if uint32(s)<=uint32(y){goto ac
}
J=y
ad:aX=int32(*_u8(a,uint32(J)))
if aX==92{goto ae
}
af:if aX==C&255{t=J
E=X
F=am
goto h
}
aZ=J
ag:an=aZ+1
if uint32(an)<uint32(s){J=an
goto ad
}
t=an
E=X
F=am
goto h
ac:t=y
E=X
F=am
goto h
ae:aY=J+1
if uint32(aY)<uint32(s){aZ=aY
goto ag
}
goto af
x:if ao==ak{goto ah
}
a1=L
ai:a2=K
a3=a1+base.B2i32(ao==C&255)
goto ab
ah:if L<2{t=K
E=W
F=al
goto h
}
a1=L-1
goto ai
Q:if l0==b{goto o
}
cL=int32(*_u8(a,uint32(b)+4))
if cL&64!=0{goto o
}
cM= *_i32(a,uint32(b))
a4=cM-1
*_i32(a,uint32(b))=a4
if a4!=0{goto o
}
Fn11415(m,b)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
o: *_i32(a,uint32(d)+48)=E
a5=0
Fn10898(m,a5,2,F,d+48)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=1
h=a5
goto d
y:Fn11415(m,b)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
h=cm
goto d
R:aq=a7
a8=l0+aT-t+19
i=Y
j=Y
aj:a9=int32(*_u8(a,uint32(aq)))
switch a9{case 0:goto ak
default:case 10,13,32,83,88:k=i
l=j
goto e
case 65:goto al
case 68:goto am
case 74:goto an
case 85:goto ao
case 105:goto ap
case 109:goto aq
case 110:goto ar
case 114:goto as
case 115:goto at
case 117:goto au
case 120:goto av
}
*_i32(a,uint32(d))=base.I32_extend8_s(a9)
Fn10898(m,0,2,9575367,d)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
aw: *(*int32)(unsafe.Add(a,_consts[5]))=1
Fn11415(m,N)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
Z=0
if l0==b{h=Z
goto d
}
cT=int32(*_u8(a,uint32(b)+4))
if cT&64!=0{h=Z
goto d
}
cU= *_i32(a,uint32(b))
bb=cU-1
*_i32(a,uint32(b))=bb
if bb==0{cm=Z
goto y
}
h=Z
goto d
ax:ar=k
be=l
goto S
e:bc=1
bd=a8-bc
if bd!=0{aq=aq+bc
a8=bd
i=k
j=l
goto aj
}
goto ax
ap:k=i|8
l=j
goto e
ak:ba=0
Fn10898(m,ba,2,8666652,ba)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto aw
an:k=i|64
l=j
goto e
au:k=i|1703936
l=j
goto e
ao:k=i|262144
l=j
goto e
as:k=i
l=j|128
goto e
am:k=i|16
l=j
goto e
al:k=i| -2147483648
l=j
goto e
av:k=i|128
l=j
goto e
at:k=i|32
l=j
goto e
ar:k=i|8192
l=j
goto e
aq:k=i|1024
l=j
goto e
T:as= *(*int32)(unsafe.Add(a,_consts[8]))
if as!=0{goto ay
}
c3=Fn38022(m,1088)
a=m.M
z=c3
az:if z!=0{goto aA
}
aB:if z==0{goto aC
}
*_i32(a,uint32(G)+8)=13
*_i32(a,uint32(G))=z
aF=z
goto w
ay:cZ= *_i32(a,uint32(as)+8)
c0= *_i32(a,uint32(as))
c1=m.T0[c0].(func(*base.Module,int32,int32)int32)(m,1088,cZ)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
z=c1
goto az
aA:aa= -256
aD:bg=256
at=aa+bg
if uint32(at-65)<26{goto aE
}
bh=at
aF: *_u8(a,uint32(aa+z+bg))=uint8(bh)
au=aa+1
if au!=0{aa=au
goto aD
}
q=au+z
n=0
aG:if uint32(n-97)<=25{goto aH
}
if uint32(n-65)<26{goto aI
}
bj=n
aJ:av=bj
aK:if av<256{goto aL
}
bk=n
aM: *_u8(a,uint32(q+n+256))=uint8(bk)
H=n+1
if H!=256{n=H
goto aG
}
bl=0
aw=q+H
base.MemoryFill(m,aw+256,bl,int32(320))
bm=aw+427
g=bl
aN:ax=int32(uint32(g)>>3)
if uint32(g-48)<10{ay=64
goto z
}
if uint32(g-65)<26{ay=96
goto z
}
if 25<uint32(g-97){goto aO
}
ay=128
z:bn=q+(ax+(ay+H))+256
c4=int32(*_u8(a,uint32(bn)))
c5=int32(int64(c4)|int64(int32(1)<<(uint(g&7)%32)))
*_u8(a,uint32(bn))=uint8(c5)
aO:I=H+ax
if base.B2i32(uint32(g-48)<10)|base.B2i32(uint32(g|32-97)<26)!=0{goto aP
}
aQ:bp=g-9
if 23<uint32(bp){goto A
}
if int32(1)<<(uint(bp)%32)&8388639==0{goto A
}
bq=q+I+256
c8=int32(*_u8(a,uint32(bq)))
c9=int32(int64(c8)|int64(int32(1)<<(uint(g&7)%32)))
*_u8(a,uint32(bq))=uint8(c9)
B:if base.B2i32(uint32(g-48)<10)|base.B2i32(uint32(g|32-97)<6)!=0{goto aR
}
aS:if uint32(g-33)<=93{goto aT
}
if 94<uint32(g-32){goto aU
}
bu=1
bv=4
aV:bw=q+(H+bv)+480
dg=int32(*_u8(a,uint32(bw)))
dh=dg|bu
*_u8(a,uint32(bw))=uint8(dh)
aU:if uint32(g-33)<=93{goto aW
}
bx=0
aX:if bx!=0{goto aY
}
aZ:if base.B2i32(g==127)|base.B2i32(uint32(g)<32)!=0{goto a0
}
a1:bA=g+1
if bA!=256{g=bA
goto aN
}
u=0
az=32
aA=aw+576
a2:bB=base.B2i32(az==0)|base.B2i32(uint32(u-9)<5)
if uint32(u|32-97)<26{goto a3
}
aB=bB
a4:if uint32(u-97)<26{goto a5
}
aC=aB
a6:if uint32(u-48)<10{goto a7
}
aD=aC
a8:bC=aD+16
if base.B2i32(uint32(u-48)<10)|base.B2i32(uint32(u|32-97)<26)!=0{goto a9
}
bD=aD
ba:if u==95{goto bb
}
bE=bD
bc: *_u8(a,uint32(aA))=uint8(bE)
aE=1
bF=u+aE
if bF!=256{u=bF
az=az-aE
aA=aA+aE
goto a2
}
goto aB
aE:bh=at|32
goto aF
aH:if uint32(n-97)<26{goto bd
}
bi=n
be:av=bi
goto aK
bd:bi=n&95
goto be
aI:bj=n|32
goto aJ
aL:bk=av
goto aM
aP:bo=q+I+416
c6=int32(*_u8(a,uint32(bo)))
c7=int32(int64(c6)|int64(int32(1)<<(uint(g&7)%32)))
*_u8(a,uint32(bo))=uint8(c7)
goto aQ
A:if g!=95{goto B
}
da=int32(*_u8(a,uint32(bm)))
db=da|128
*_u8(a,uint32(bm))=uint8(db)
goto B
aR:br=q+I+288
dc=int32(*_u8(a,uint32(br)))
dd=int32(int64(dc)|int64(int32(1)<<(uint(g&7)%32)))
*_u8(a,uint32(br))=uint8(dd)
goto aS
aT:bs=q+I+448
de=int32(*_u8(a,uint32(bs)))
bt=int32(1)<<(uint(g&7)%32)
df=int32(int64(de)|int64(bt))
*_u8(a,uint32(bs))=uint8(df)
bu=bt
bv=ax
goto aV
aW:di=Fn37826(m,g)
a=m.M
bx=base.B2i32(di==0)
goto aX
aY:by=q+I+512
dj=int32(*_u8(a,uint32(by)))
dk=int32(int64(dj)|int64(int32(1)<<(uint(g&7)%32)))
*_u8(a,uint32(by))=uint8(dk)
goto aZ
a0:bz=q+I+544
dl=int32(*_u8(a,uint32(bz)))
dm=int32(int64(dl)|int64(int32(1)<<(uint(g&7)%32)))
*_u8(a,uint32(bz))=uint8(dm)
goto a1
a3:aB=bB|2
goto a4
a5:aC=aB|4
goto a6
a7:aD=aC|8
goto a8
a9:bD=bC
goto ba
bb:bE=bC
goto bc
aC: *_i32(a,uint32(G)+8)=13
*_i32(a,uint32(G))=0
bG= *(*int32)(unsafe.Add(a,_consts[2]))
dn= *_i32(a,uint32(bG)+16)
do=Fn13311(m,27969048,bG+20,dn)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bH=0
Fn10898(m,bH,2,8592641,bH)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=1
dr=int32(*_u8(a,uint32(b)+4))
if dr&64!=0{goto C
}
ds= *_i32(a,uint32(b))
bI=ds-1
*_i32(a,uint32(b))=bI
if bI!=0{goto C
}
Fn11415(m,b)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
C:Fn11415(m,N)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
h=0
goto d
U:if l0==b{goto p
}
dB=int32(*_u8(a,uint32(b)+4))
if dB&64!=0{goto p
}
dC= *_i32(a,uint32(b))
bJ=dC-1
*_i32(a,uint32(b))=bJ
if bJ!=0{goto p
}
Fn11415(m,b)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
p:O= *_i32(a,uint32(d)+56)
if O!=183{goto bf
}
bW=8666685
bg: *_i32(a,uint32(d)+16)=bW
dG= *_i32(a,uint32(d)+60)
*_i32(a,uint32(d)+20)=dG
bX=0
Fn10898(m,bX,2,8439529,d+16)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=1
Fn11415(m,N)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
h=bX
goto d
bf:bK=d- -64
if 100<=O{goto bh
}
if 0<=O{goto bi
}
aG=0-O
ab=10253616
bj:if aG<=0{goto bk
}
bL=ab
bM=aG
bl:aH=bL
bN=bM+1
bm:dE=Fn37997(m,aH)
a=m.M
aI=dE+aH+1
bO=int32(*_u8(a,uint32(aI)))
if bO!=0{goto bn
}
bo:bW=d- -64
goto bg
q:dF=0
*_u8(a,uint32(bK+aJ))=uint8(dF)
goto bo
D:P=1
bT=bS
bp: *_u8(a,uint32(bK+P-1))=uint8(bT)
bU=int32(*_u8(a,uint32(bR+P)))
if bU==0{goto bq
}
bV=P+1
if bV!=128{P=bV
bT=bU
goto bp
}
aJ=127
goto q
bk:bQ=int32(*_u8(a,uint32(ab)))
if bQ!=0{bR=ab
bS=bQ
goto D
}
aJ=0
goto q
bh:aG=O-100
ab=10249072
goto bj
bi:bL=10256133
bM=1
goto bl
bn:bP=bN-1
if 2<=bP{aH=aI
bN=bP
goto bm
}
bR=aI
bS=bO
goto D
bq:aJ=P
goto q
V: *_i32(a,uint32(d)+64)=512
Fn13319(m,27968928,334,d- -64)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto W
br:eo=int32(*_u8(a,uint32(b)+5))
if eo&1==0{goto bs
}
*_i32(a,uint32(d)+200)=13
cj=0
*_i32(a,uint32(d)+192)=cj
ck=Fn13285(m,27968928,b,d+192)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if ck==0{x=cj
goto i
}
eA=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if eA&128!=0{goto bt
}
eD=Fn11437(m)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
B=eD
bu: *_i32(a,uint32(ck))=B
eF= *_i32(a,uint32(d)+88)
*_i32(a,uint32(B)+24)=eF
eP= *_i64(a,uint32(d)+80)
*_i64(a,uint32(B)+16)=eP
eQ= *_i64(a,uint32(d)+72)
*_i64(a,uint32(B)+8)=eQ
eR= *_i64(a,uint32(d)+64)
*_i64(a,uint32(B))=eR
x=B
i:if l0==b{h=x
goto d
}
eG=int32(*_u8(a,uint32(b)+4))
if eG&64!=0{h=x
goto d
}
eH= *_i32(a,uint32(b))
cl=eH-1
*_i32(a,uint32(b))=cl
if cl!=0{h=x
goto d
}
cm=x
goto y
X:if c==0{goto bv
}
dM= *_i32(a,uint32(c)+56)
if dM!=1346589253{goto bw
}
o= *_i32(a,uint32(c)+72)
if o&1==0{goto bx
}
switch int32(4){case 0:goto by
case 1:goto bz
case 2:goto bA
case 3:goto bB
case 4:goto bC
case 5:goto bD
case 6:goto bE
case 7:goto bF
case 8:goto bG
case 9:goto bH
case 10:goto bI
case 11:goto bJ
case 12:goto bK
case 13:goto bL
case 14:goto bM
case 15:goto bN
case 16:goto bO
case 17:goto bP
case 18:goto bQ
case 19:goto bR
case 20:goto bS
case 21:goto bT
case 22:goto bU
case 23:goto bV
case 24:goto bW
case 25:goto bX
case 26:goto bY
default:b4= -34
}
bZ:v=b4
goto f
bv:v= -51
goto f
bw:v= -31
goto f
bx:v= -32
goto f
b:b4=0
goto bZ
bU:d1= *_i32(a,uint32(c)+52)
*_i32(a,uint32(e))=d1
goto b
bS:d0=int32(*_u16(a,uint32(c)+98))
*_i32(a,uint32(e))=d0
goto b
bR: *_i32(a,uint32(e))=c+112
goto b
bP:dZ=int32(*_u16(a,uint32(c)+110))
*_i32(a,uint32(e))=dZ
goto b
bQ:dY=int32(*_u16(a,uint32(c)+108))
*_i32(a,uint32(e))=dY
goto b
bO:dX=int32(*_u16(a,uint32(c)+102))
*_i32(a,uint32(e))=dX
goto b
bN:dW=int32(*_u16(a,uint32(c)+100))
*_i32(a,uint32(e))=dW
goto b
bM:b3= *_i32(a,uint32(c)+80)
*_i32(a,uint32(e))=b3
if b3!= -1{goto b
}
v= -55
goto f
bL: *_i32(a,uint32(e))=int32(uint32(o)>>13)&1
goto b
bJ:if o&128!=0{goto b0
}
b2=0
b1: *_i32(a,uint32(e))=b2
goto b
bK: *_i32(a,uint32(e))=int32(uint32(o)>>7)&1
goto b
bI: *_i32(a,uint32(e))=0
goto b
bH: *_i32(a,uint32(e))=int32(uint32(o)>>10)&1
goto b
bX:b1= *_i32(a,uint32(c)+76)
*_i32(a,uint32(e))=b1
if b1!= -1{goto b
}
v= -55
goto f
bG: *_i32(a,uint32(e))=int32(uint32(o)>>11)&1
goto b
bV: *_i32(a,uint32(e))=int32(uint32(o)>>22)&1
goto b
bW:dU=int32(*_u16(a,uint32(c)+104))
*_i32(a,uint32(e))=dU<<3+88
goto b
bF: *_i32(a,uint32(e))=(c+20)&(o<<25>>31)
goto b
bD:if o&16!=0{goto b2
}
b0=0
b3: *_i32(a,uint32(e))=b0
goto b
bE:if o&16!=0{goto b4
}
bZ=int32(uint32(o)>>8)&2
b5: *_i32(a,uint32(e))=bZ
goto b
bY:dS= *_i32(a,uint32(c)+68)
*_i32(a,uint32(e))=dS
goto b
bT:bY= *_i32(a,uint32(c)+84)
*_i32(a,uint32(e))=bY
if bY!= -1{goto b
}
v= -55
goto f
bC:dR=int32(*_u16(a,uint32(c)+104))
*_i32(a,uint32(e))=dR
goto b
bB:dQ=int32(*_u16(a,uint32(c)+96))
*_i32(a,uint32(e))=dQ
goto b
bA:dP=int32(*_u16(a,uint32(c)+106))
*_i32(a,uint32(e))=dP
goto b
bz:dO= *_i32(a,uint32(c)+60)
*_i32(a,uint32(e))=dO
goto b
by:dN= *_i32(a,uint32(c)+64)
*_i32(a,uint32(e))=dN
goto b
b4:bZ=1
goto b5
b2:dT= *_i32(a,uint32(c)+88)
b0=dT
goto b3
b0:dV= *_i32(a,uint32(c)+92)
b2=dV
goto b1
Y:f=d+76
if f!=0{goto b6
}
w=4
g:if 0<=w{goto br
}
cc=w
goto Z
b6:if c==0{goto b7
}
d2= *_i32(a,uint32(c)+56)
if d2!=1346589253{goto b8
}
p= *_i32(a,uint32(c)+72)
if p&1==0{goto b9
}
switch int32(17){case 0:goto ca
case 1:goto cb
case 2:goto cc
case 3:goto cd
case 4:goto ce
case 5:goto cf
case 6:goto cg
case 7:goto ch
case 8:goto ci
case 9:goto cj
case 10:goto ck
case 11:goto cl
case 12:goto cm
case 13:goto cn
case 14:goto co
case 15:goto cp
case 16:goto cq
case 17:goto cr
case 18:goto cs
case 19:goto ct
case 20:goto cu
case 21:goto cv
case 22:goto cw
case 23:goto cx
case 24:goto cy
case 25:goto cz
case 26:goto cA
default:cb= -34
}
cB:w=cb
goto g
b7:w= -51
goto g
b8:w= -31
goto g
b9:w= -32
goto g
c:cb=0
goto cB
cw:eh= *_i32(a,uint32(c)+52)
*_i32(a,uint32(f))=eh
goto c
cu:eg=int32(*_u16(a,uint32(c)+98))
*_i32(a,uint32(f))=eg
goto c
ct: *_i32(a,uint32(f))=c+112
goto c
cr:ef=int32(*_u16(a,uint32(c)+110))
*_i32(a,uint32(f))=ef
goto c
cs:ee=int32(*_u16(a,uint32(c)+108))
*_i32(a,uint32(f))=ee
goto c
cq:ed=int32(*_u16(a,uint32(c)+102))
*_i32(a,uint32(f))=ed
goto c
cp:ec=int32(*_u16(a,uint32(c)+100))
*_i32(a,uint32(f))=ec
goto c
co:ca= *_i32(a,uint32(c)+80)
*_i32(a,uint32(f))=ca
if ca!= -1{goto c
}
w= -55
goto g
cn: *_i32(a,uint32(f))=int32(uint32(p)>>13)&1
goto c
cl:if p&128!=0{goto cC
}
b9=0
cD: *_i32(a,uint32(f))=b9
goto c
cm: *_i32(a,uint32(f))=int32(uint32(p)>>7)&1
goto c
ck: *_i32(a,uint32(f))=0
goto c
cj: *_i32(a,uint32(f))=int32(uint32(p)>>10)&1
goto c
cz:b8= *_i32(a,uint32(c)+76)
*_i32(a,uint32(f))=b8
if b8!= -1{goto c
}
w= -55
goto g
ci: *_i32(a,uint32(f))=int32(uint32(p)>>11)&1
goto c
cx: *_i32(a,uint32(f))=int32(uint32(p)>>22)&1
goto c
cy:ea=int32(*_u16(a,uint32(c)+104))
*_i32(a,uint32(f))=ea<<3+88
goto c
ch: *_i32(a,uint32(f))=(c+20)&(p<<25>>31)
goto c
cf:if p&16!=0{goto cE
}
b7=0
cF: *_i32(a,uint32(f))=b7
goto c
cg:if p&16!=0{goto cG
}
b6=int32(uint32(p)>>8)&2
cH: *_i32(a,uint32(f))=b6
goto c
cA:d8= *_i32(a,uint32(c)+68)
*_i32(a,uint32(f))=d8
goto c
cv:b5= *_i32(a,uint32(c)+84)
*_i32(a,uint32(f))=b5
if b5!= -1{goto c
}
w= -55
goto g
ce:d7=int32(*_u16(a,uint32(c)+104))
*_i32(a,uint32(f))=d7
goto c
cd:d6=int32(*_u16(a,uint32(c)+96))
*_i32(a,uint32(f))=d6
goto c
cc:d5=int32(*_u16(a,uint32(c)+106))
*_i32(a,uint32(f))=d5
goto c
cb:d4= *_i32(a,uint32(c)+60)
*_i32(a,uint32(f))=d4
goto c
ca:d3= *_i32(a,uint32(c)+64)
*_i32(a,uint32(f))=d3
goto c
cG:b6=1
goto cH
cE:d9= *_i32(a,uint32(c)+88)
b7=d9
goto cF
cC:eb= *_i32(a,uint32(c)+92)
b9=eb
goto cD
bs:Q= *_i32(a,uint32(b)+16)
r=Fn11413(m,(Q+28)&-8)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
*_i32(a,uint32(r)+16)=Q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=644245094401
cf=r+20
if Q!=0{goto cI
}
cJ:aK=0
*_u8(a,uint32(Q+cf))=uint8(aK)
*_i32(a,uint32(d)+200)=13
*_i32(a,uint32(d)+192)=aK
cg=Fn13285(m,27968928,r,d+192)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if cg!=0{goto cK
}
R=aK
cL:ch= *_i32(a,uint32(r)+4)
if ch&64!=0{x=R
goto i
}
ex= *_i32(a,uint32(r))
ci=ex-1
*_i32(a,uint32(r))=ci
if ci!=0{x=R
goto i
}
if ch&128!=0{goto cM
}
Fn11415(m,r)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
x=R
goto i
cI:base.MemoryCopy(m,cf,b+20,Q)
goto cJ
cK:er=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if er&128!=0{goto cN
}
eu=Fn11437(m)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
A=eu
cO: *_i32(a,uint32(cg))=A
ew= *_i32(a,uint32(d)+88)
*_i32(a,uint32(A)+24)=ew
eM= *_i64(a,uint32(d)+80)
*_i64(a,uint32(A)+16)=eM
eN= *_i64(a,uint32(d)+72)
*_i64(a,uint32(A)+8)=eN
eO= *_i64(a,uint32(d)+64)
*_i64(a,uint32(A))=eO
R=A
goto cL
cN:es=Fn11413(m,28)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
A=es
goto cO
cM:Fn38023(m,r)
a=m.M
x=R
goto i
bt:eB=Fn11413(m,28)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
B=eB
goto bu
}
func Fn2975(m*base.Module,l0 int32){a:=m.M
var aF,e,E,n,am,W,F,G,H,I,J,K,L,N,O,c int32
var b,P,f,d,Q,g,R,h,S,T,U,V,an int32
var aG,aH,aI,aJ,aK,aL,aM,aN,X,ao,Y,ap,Z,aq,aa,ar int64
var ab,as,ac,at,ad,au,av,aO,aw,o,p,q,r,s,t,u int64
var v,w,x,y,z,A,B,C,D,i,j,k,aP,aQ,aR,aS int64
var aT,aU,aV,l,aW,ax,aX,aY,aZ,a0,a1,a2,a3,a4,ae,a5 int64
var a6,a7,a8,a9,ba,bb,bc,ay,bd,be,bf,bg,bh,bi,bj,bk int64
var af,bl,bm,bn,bo,bp,bq,br,bs,az,bt,bu,bv,bw,bx,by int64
var bz,bA,ag,bB,bC,bD,bE,bF,bG,bH,bI,bJ,aA,bK,bL,bM int64
var bN,bO,bP,bQ,bR,ah,bS,bT,bU,bV,bW,bX,bY,bZ,aB,b0 int64
var b1,b2,b3,b4,b5,b6,b7,aC,b8,b9,ca,cb,cc,cd,ce,cf int64
var aD,cg,ch,ci,cj,ck,cl,cm,cn,aE,co,cp,cq,cr,cs,ct int64
var cu,cv,ai,cw,cx,cy,cz,cA,cB,cC,cD,aj,cE,cF,cG,cH int64
var cI,cJ,cK,cL,ak,cM,cN,cO,cP,cQ,cR,cS,cT,al int64
aF=m.G0
e=aF-128
m.G0=e
E=0
for{n=l0+E
aG=int64(*_u8(a,uint32(n+105)))
aH=int64(*_u8(a,uint32(n+104)))
aI=int64(*_u8(a,uint32(n+106)))
aJ=int64(*_u8(a,uint32(n+107)))
aK=int64(*_u8(a,uint32(n+108)))
aL=int64(*_u8(a,uint32(n+109)))
aM=int64(*_u8(a,uint32(n+110)))
aN=int64(*_u8(a,uint32(n+111)))
*_i64(a,uint32(e- -64+E))=aG<<48|aH<<56|aI<<40|aJ<<32|aK<<24|aL<<16|aM<<8^aN
am=E+8
if am!=64{E=am
continue
}
break
break
}
X= *_i64(a,uint32(l0)+56)
ao= *_i64(a,uint32(e)+120)
Y= *_i64(a,uint32(l0)+48)
ap= *_i64(a,uint32(e)+112)
Z= *_i64(a,uint32(l0)+40)
aq= *_i64(a,uint32(e)+104)
aa= *_i64(a,uint32(l0)+32)
ar= *_i64(a,uint32(e)+96)
ab= *_i64(a,uint32(l0)+24)
as= *_i64(a,uint32(e)+88)
ac= *_i64(a,uint32(l0)+16)
at= *_i64(a,uint32(e)+80)
ad= *_i64(a,uint32(l0))
au= *_i64(a,uint32(e)+64)
av= *_i64(a,uint32(l0)+8)
aO= *_i64(a,uint32(e)+72)
aw=av^aO
o=ab^as
p=ac^at
q=ad^au
r=aw
s=X
t=X^ao
u=Y^ap
v=Z^aq
w=aa^ar
x=Y
y=Z
z=aa
A=ab
B=ac
C=ad
D=av
W=8
for{F=base.I32_wrap_i64(A)
G=base.I32_wrap_i64(B)
H=base.I32_wrap_i64(D)
I=base.I32_wrap_i64(C)
J=base.I32_wrap_i64(o)
K=base.I32_wrap_i64(p)
L=base.I32_wrap_i64(r)
N=base.I32_wrap_i64(q)
i=32
j=40
k=48
O=base.I32_wrap_i64(z)
c=255
b=3
aP= *_i64(a,uint32(O&c<<(uint(b)%32))+uint32(_consts[10]))
P=base.I32_wrap_i64(y)
f=5
d=2040
aQ= *_i64(a,uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[11]))
Q=base.I32_wrap_i64(x)
g=13
aR= *_i64(a,uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[12]))
R=base.I32_wrap_i64(s)
h=21
aS= *_i64(a,uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[13]))
aT= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
aU= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
aV= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
l=56
aW= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
ax=aP^(aQ^(aR^(aS^(aT^(aU^(aV^aW))))))
S=base.I32_wrap_i64(w)
aX= *_i64(a,uint32(S&c<<(uint(b)%32))+uint32(_consts[10]))
T=base.I32_wrap_i64(v)
aY= *_i64(a,uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[11]))
U=base.I32_wrap_i64(u)
aZ= *_i64(a,uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[12]))
V=base.I32_wrap_i64(t)
a0= *_i64(a,uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[13]))
a1= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
a2= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
a3= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
a4= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
ae=ax^(aX^(aY^(aZ^(a0^(a1^(a2^(a3^a4)))))))
a5= *_i64(a,uint32(F&c<<(uint(b)%32))+uint32(_consts[10]))
a6= *_i64(a,uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[11]))
a7= *_i64(a,uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[12]))
a8= *_i64(a,uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[13]))
a9= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
ba= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
bb= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
bc= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
ay=a5^(a6^(a7^(a8^(a9^(ba^(bb^bc))))))
bd= *_i64(a,uint32(J&c<<(uint(b)%32))+uint32(_consts[10]))
be= *_i64(a,uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[11]))
bf= *_i64(a,uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[12]))
bg= *_i64(a,uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[13]))
bh= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
bi= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
bj= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
bk= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
af=ay^(bd^(be^(bf^(bg^(bh^(bi^(bj^bk)))))))
bl= *_i64(a,uint32(G&c<<(uint(b)%32))+uint32(_consts[10]))
bm= *_i64(a,uint32(int32(uint32(F)>>(uint(f)%32))&d)+uint32(_consts[11]))
bn= *_i64(a,uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[12]))
bo= *_i64(a,uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[13]))
bp= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
bq= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
br= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
bs= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
az=bl^(bm^(bn^(bo^(bp^(bq^(br^bs))))))
bt= *_i64(a,uint32(K&c<<(uint(b)%32))+uint32(_consts[10]))
bu= *_i64(a,uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[11]))
bv= *_i64(a,uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[12]))
bw= *_i64(a,uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[13]))
bx= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
by= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
bz= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
bA= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
ag=az^(bt^(bu^(bv^(bw^(bx^(by^(bz^bA)))))))
bB= *_i64(a,uint32(W)+uint32(_consts[18]))
bC= *_i64(a,uint32(H&c<<(uint(b)%32))+uint32(_consts[10]))
bD= *_i64(a,uint32(int32(uint32(G)>>(uint(f)%32))&d)+uint32(_consts[11]))
bE= *_i64(a,uint32(int32(uint32(F)>>(uint(g)%32))&d)+uint32(_consts[12]))
bF= *_i64(a,uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[13]))
bG= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
bH= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
bI= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
bJ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
aA=bB^(bC^(bD^(bE^(bF^(bG^(bH^(bI^bJ)))))))
bK= *_i64(a,uint32(L&c<<(uint(b)%32))+uint32(_consts[10]))
bL= *_i64(a,uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[11]))
bM= *_i64(a,uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[12]))
bN= *_i64(a,uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[13]))
bO= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
bP= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
bQ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
bR= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
ah=aA^(bK^(bL^(bM^(bN^(bO^(bP^(bQ^bR)))))))
bS= *_i64(a,uint32(I&c<<(uint(b)%32))+uint32(_consts[10]))
bT= *_i64(a,uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[11]))
bU= *_i64(a,uint32(int32(uint32(G)>>(uint(g)%32))&d)+uint32(_consts[12]))
bV= *_i64(a,uint32(int32(uint32(F)>>(uint(h)%32))&d)+uint32(_consts[13]))
bW= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
bX= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
bY= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
bZ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
aB=bS^(bT^(bU^(bV^(bW^(bX^(bY^bZ))))))
b0= *_i64(a,uint32(R&c<<(uint(b)%32))+uint32(_consts[10]))
b1= *_i64(a,uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[11]))
b2= *_i64(a,uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[12]))
b3= *_i64(a,uint32(int32(uint32(G)>>(uint(h)%32))&d)+uint32(_consts[13]))
b4= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
b5= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
b6= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
b7= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
aC=b0^(b1^(b2^(b3^(b4^(b5^(b6^b7))))))
b8= *_i64(a,uint32(Q&c<<(uint(b)%32))+uint32(_consts[10]))
b9= *_i64(a,uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[11]))
ca= *_i64(a,uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[12]))
cb= *_i64(a,uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[13]))
cc= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
cd= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
ce= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
cf= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
aD=b8^(b9^(ca^(cb^(cc^(cd^(ce^cf))))))
cg= *_i64(a,uint32(P&c<<(uint(b)%32))+uint32(_consts[10]))
ch= *_i64(a,uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[11]))
ci= *_i64(a,uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[12]))
cj= *_i64(a,uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[13]))
ck= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
cl= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
cm= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
cn= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
aE=cg^(ch^(ci^(cj^(ck^(cl^(cm^cn))))))
co= *_i64(a,uint32(N&c<<(uint(b)%32))+uint32(_consts[10]))
cp= *_i64(a,uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[11]))
cq= *_i64(a,uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[12]))
cr= *_i64(a,uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[13]))
cs= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
ct= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
cu= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
cv= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
ai=co^(cp^(cq^(cr^(cs^(ct^(cu^cv))))))^aB
cw= *_i64(a,uint32(V&c<<(uint(b)%32))+uint32(_consts[10]))
cx= *_i64(a,uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[11]))
cy= *_i64(a,uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[12]))
cz= *_i64(a,uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[13]))
cA= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
cB= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
cC= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
cD= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
aj=cw^(cx^(cy^(cz^(cA^(cB^(cC^cD))))))^aC
cE= *_i64(a,uint32(U&c<<(uint(b)%32))+uint32(_consts[10]))
cF= *_i64(a,uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[11]))
cG= *_i64(a,uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[12]))
cH= *_i64(a,uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[13]))
cI= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
cJ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
cK= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
cL= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
ak=cE^(cF^(cG^(cH^(cI^(cJ^(cK^cL))))))^aD
cM= *_i64(a,uint32(T&c<<(uint(b)%32))+uint32(_consts[10]))
cN= *_i64(a,uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[11]))
cO= *_i64(a,uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[12]))
cP= *_i64(a,uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[13]))
cQ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[14]))
cR= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[15]))
cS= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[17]))
cT= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(o)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[16]))
al=cM^(cN^(cO^(cP^(cQ^(cR^(cS^cT))))))^aE
an=W+8
if an!=88{o=ae
p=af
q=ah
r=ag
s=aB
t=ai
u=aj
v=ak
w=al
x=aC
y=aD
z=aE
A=ax
B=ay
C=aA
D=az
W=an
continue
}
break
break
}
*_i64(a,uint32(e)+8)=ag
*_i64(a,uint32(l0)+8)=ag^aw
*_i64(a,uint32(e)+56)=ai
*_i64(a,uint32(l0)+56)=ai^ao^X
*_i64(a,uint32(e)+48)=aj
*_i64(a,uint32(l0)+48)=aj^ap^Y
*_i64(a,uint32(e)+40)=ak
*_i64(a,uint32(l0)+40)=ak^aq^Z
*_i64(a,uint32(e)+32)=al
*_i64(a,uint32(l0)+32)=al^ar^aa
*_i64(a,uint32(e)+24)=ae
*_i64(a,uint32(l0)+24)=ae^as^ab
*_i64(a,uint32(e)+16)=af
*_i64(a,uint32(l0)+16)=af^at^ac
*_i64(a,uint32(e))=ah
*_i64(a,uint32(l0))=ah^au^ad
base.MemoryFill(m,e,int32(0),int32(64))
m.G0=e+128
return
}
func Fn3691(m*base.Module,l0 int32,l1 int32){a:=m.M
var bm,dL,q,dM,dN,dO,aC,dP,dQ,A,dR,dS,dT,bn,dU,dV int32
var J,bo,aD,bp,dW,aE,dX,bq,e,f,g,h,i,d,j,k int32
var c,F,dY,b,D,dZ,d0,br,bs,bt,Q,bu,aF,d1,bv,d2 int32
var bw,d3,d4,d5,bx,aG,by,bz,R,bA,aH,d6,bB,d7,bC,d8 int32
var d9,ea,bD,aI,bE,bF,bG,am,bH,an,bI,bJ,eb,bK,ec,ed int32
var ee,ef,bL,aJ,bM,aK,bN,S,bO,bP,bQ,eg,bR,bS,eh,aL int32
var aM,bT,bU,bV,aN,bW,aO,bX,bY,ei,bZ,b0,b1,ao,b2,b3 int32
var aP,ej,b4,b5,b6,T,ap,U,b7,b8,ek,el,aQ,b9,aq,ca int32
var aR,aS,cb,cc,aT,cd,ce,cf,cg,em,ch,en,V,z,eo,ci int32
var ep,eq,er,es,W,cj,ar,ck,B,aU,cl,aV,cm,et,eu,as int32
var ev,cn,aW,co,ew,ex,at,aX,cp,cq,cr,ey,ez,eA,eB,cs int32
var ct,cu,eC,cv,X,au,eD,aY,cw,eE,eF,eG,av,aZ,cx,cy int32
var cz,eH,cA,a0,cB,cC,cD,cE,eI,cF,Y,cG,C,aw,a1,cH int32
var cI,Z,ax,eJ,eK,eL,a2,ay,cJ,cK,cL,eM,eN,eO,eP,cM int32
var cN,cO,eQ,cP,K,aa,eR,cQ,cR,a3,cS,cT,eS,eT,a4,cU int32
var eU,L,H,eV,eW,a5,a6,a7,cV,a8,cW,az,cX,eX,eY,cY int32
var eZ,e0,a9,cZ,c0,c1,ba,bb,e1,e2,e3,c2,bc,c3,c4,c5 int32
var c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,ab,ac int32
var aA,ad,ae,af,ag,ah,ai,aj,ak,aB,e4,e5,e6,dk,dl,dm int32
var bd,dn,do,dp,dq,be,dr,ds,e7,dt,du,e8,r,s,v,w int32
var n,t,o,p,x,y,e9,fa,fb,dv,dw,dx,dy,bf,dz,dA int32
var dB,dC,fc,fd,fe,bg,ff,E,G,I,N,fg,fh,bh,dD,fi int32
var fj,bi,fk,fl,fm,bj int32
var O,l,dE,al,dF,u,dG,P,dH,bk,dI,bl,dJ,dK int64
bm=0
O=0
dL=m.G0
q=dL-32
m.G0=q
dM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(q)+8)=q+24
*_i32(a,uint32(q)+4)=q+16
*_i32(a,uint32(q))=q+20
dN=Fn11538(m,dM,8786687,q)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{bj=q
goto h
}
aC= *_i32(a,uint32(q)+20)
dP= *_i32(a,uint32(q)+24)
dQ=m.G0
A=dQ-16
m.G0=A
dR=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if dR&1!=0{goto u
}
v:if aC!=0{goto w
}
Fn37790(m,9260458,9126149,686,8765748)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:m.G0=bj+32
return
a:return
u:Fn36001(m,1,9746335,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto v
c:m.G0=N+16
if G==0{goto x
}
fg=Fn13254(m)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
*_i32(a,uint32(E)+8)=775
*_i32(a,uint32(E))=fg
bh=0
dH= -1
y:bk=dH+1
dD=bh+4
fi= *_i32(a,uint32(bh+G))
if fi!=0{bh=dD
dH=bk
goto y
}
Fn11550(m,E,8478461,5,bk)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if dD!=4{goto z
}
j:Fn35946(m,G)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
bj=I
goto h
A:bg=Fn36085(m,4,0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if bg==0{E=l1
G=bn
I=q
N=A
P=O
goto c
}
*_i32(a,uint32(bg))=0
E=l1
G=bg
I=q
N=A
P=O
goto c
B:Fn35949(m,J)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
E=l1
G=0
I=q
N=A
P=O
goto c
w:dT=Fn37997(m,aC)
a=m.M
*_i32(a,uint32(A)+12)=aC
*_i32(a,uint32(A)+8)=dT
bn=0
dU=Fn35948(m,A+8,A+4)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if dU!=0{E=l1
G=bn
I=q
N=A
P=O
goto c
}
J= *_i32(a,uint32(A)+4)
if J==0{goto A
}
if dP!=0{goto C
}
bo=16
D:aD=0
E:bp=aD+4
dW= *_i32(a,uint32(aD+J))
if dW!=0{aD=bp
goto E
}
aE=Fn36085(m,bp,0)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if aE==0{goto B
}
bq= *_i32(a,uint32(J))
if bq!=0{goto F
}
dy=l1
bf=aE
dz=q
dA=A
dB=J
dC=bm
dG=O
G:Fn35949(m,dB)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
*_i32(a,uint32(bf+dC<<2))=0
E=dy
G=bf
I=dz
N=dA
P=dG
goto c
C:bo=64
goto D
F:e=0
f=l1
g=bq
h=aE
i=q
d=A
j=J
k=bm
l=O
c=bo
H:F=0
dY=m.G0
b=dY-16
m.G0=b
D=d+8
if D!=0{goto I
}
Fn37790(m,9260270,9126149,2892,8431885)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:dy=s
bf=n
dz=t
dA=o
dB=p
dC=dv
dG=u
goto G
b:m.G0=w+16
e9= *_i32(a,uint32(o)+12)
*_i32(a,uint32(r+n))=e9
if v!=0{goto K
}
dv=x+1
dw=4
dx= *_i32(a,uint32(r+p+dw))
if dx!=0{e=r+dw
f=s
g=dx
h=n
i=t
d=o
j=p
k=dv
l=u
c=y
goto H
}
goto J
d:z=Fn36085(m,V+1,0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
*_i32(a,uint32(D)+4)=z
if z==0{goto L
}
ci= -1
switch bs-1{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
default:r=e
s=f
v=br
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
}
R:bZ=b+8
if g!=0{goto S
}
Fn37790(m,9260633,9126149,2786,8762762)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I: *_i64(a,uint32(D))=0
if g==0{goto T
}
br= -9
bs=int32(uint32(c)>>4)&15
switch bs-1{case 0:goto U
case 1:goto V
case 2:goto W
case 3:goto X
case 4:goto R
default:r=e
s=f
v=br
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
}
T:dZ=Fn36095(m,9844351)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
*_i32(a,uint32(D)+4)=dZ
r=e
s=f
v=F
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
W:bN= *_i32(a,uint32(g))
if bN==0{goto Y
}
S=bN
bO=F
bP=F
Z:bQ= *_i32(a,uint32(S)+8)
eg= *_i32(a,uint32(S))
bR= *_i32(a,uint32(S)+16)
if bR&2!=0{goto aa
}
if bQ==0{goto ab
}
if(bR|c)&4!=0{goto ac
}
eh= *_i32(a,uint32(S)+12)
aL=eh
aM=0
ad:bT=int32(*_u8(a,uint32(aL)))
bU=bT-44
if uint32(bU)<=17{goto ae
}
af:if bT==0{aN=aM
goto i
}
bV=1
ag:aL=aL+1
aM=aM+bV
goto ad
X:bF=0
*_i32(a,uint32(b)+8)=bF
bG= *_i32(a,uint32(g))
if bG==bF{goto ah
}
am=bG
bH=F
an=g+4
ai:bI= *_i32(a,uint32(an))
bJ= *_i32(a,uint32(am)+16)
if bJ&2!=0{goto aj
}
ec=Fn35950(m,am+8,c|bJ,b+12)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if ec!=0{goto ak
}
ee= *_i32(a,uint32(b)+12)
ef= *_i32(a,uint32(an))
bL=ee
aJ=ef
al:if bI!=0{goto am
}
bM=2
an:aK=bM+bH+bL
if aJ!=0{am=aJ
bH=aK
an=an+4
goto ai
}
*_i32(a,uint32(b)+8)=aK
V=aK
goto d
V:bz= *_i32(a,uint32(g))
if bz==0{goto ao
}
R=bz
bA=F
aH=g+4
ap:d6= *_i32(a,uint32(R))
bB= *_i32(a,uint32(R)+16)
if bB&2!=0{goto aq
}
d8=Fn35952(m,R+8,c|bB,b+12)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if d8!=0{goto ar
}
ea= *_i32(a,uint32(b)+12)
bD=ea
as:aI=bD+(d6+bA)+2
bE= *_i32(a,uint32(aH))
if bE!=0{R=bE
bA=aI
aH=aH+4
goto ap
}
*_i32(a,uint32(b)+8)=aI
V=aI
goto d
U:bt= *_i32(a,uint32(g))
if bt==0{goto at
}
Q=bt
bu=F
aF=g+4
au:d1= *_i32(a,uint32(Q))
bv= *_i32(a,uint32(Q)+16)
if bv&2!=0{goto av
}
d3=Fn35950(m,Q+8,c|bv,b+12)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3!=0{goto aw
}
d5= *_i32(a,uint32(b)+12)
bx=d5
ax:aG=bx+(d1+bu)+2
by= *_i32(a,uint32(aF))
if by!=0{Q=by
bu=aG
aF=aF+4
goto au
}
*_i32(a,uint32(b)+8)=aG
V=aG
goto d
at:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
av:d2= *_i32(a,uint32(Q)+8)
bw=1
bx=d2<<(uint(bw)%32)|bw
goto ax
aw:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
ao:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
aq:d7= *_i32(a,uint32(R)+8)
bC=1
bD=d7<<(uint(bC)%32)|bC
goto as
ar:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
ah:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
aj:eb= *_i32(a,uint32(am)+8)
bK=1
bL=eb<<(uint(bK)%32)|bK
aJ=bI
goto al
ak:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
am:bM=3
goto an
Y:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
ay: *_i32(a,uint32(b)+8)=aO
V=aO
goto d
i:bW=2
aO=bO+eg+aN+bW
bX=bP+1
bY= *_i32(a,uint32(g+bX<<(uint(bW)%32)))
if bY!=0{S=bY
bO=aO
bP=bX
goto Z
}
goto ay
aa:bS=1
aN=bQ<<(uint(bS)%32)|bS
goto i
ab:aN=0
goto i
ac:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
ae:if int32(1)<<(uint(bU)%32)&131081!=0{bV=2
goto ag
}
goto af
k:if ch!=0{goto az
}
en= *_i32(a,uint32(b)+8)
V=en
goto d
e:ch= -1
goto k
S:b0=0
*_i32(a,uint32(bZ))=b0
b1= *_i32(a,uint32(g))
if b1==b0{goto e
}
ao=b1
b2=F
b3=F
aA:aP= *_i32(a,uint32(ao)+8)
ej=int32(*_u8(a,uint32(ao)+16))
if ej&2!=0{goto aB
}
if aP==0{goto aC
}
b5= *_i32(a,uint32(ao)+12)
b6=b5+aP
T=b5
ap=0
aD:U=int32(*_u8(a,uint32(T)))
if U!=0{goto aE
}
cb=T
cc=ap
aF:if uint32(b6)<uint32(cb){goto e
}
aT=cc
l:cd=1
ce=b2+cd+aT
cf=b3+cd
cg= *_i32(a,uint32(g+cf<<2))
if cg!=0{ao=cg
b2=ce
b3=cf
goto aA
}
*_i32(a,uint32(bZ))=ce
ch=0
goto k
aB:b4=1
aT=aP<<(uint(b4)%32)|b4
goto l
aC:aT=0
goto l
aE:if 0<=base.I32_extend8_s(U){goto m
}
b7=int32(*_i8(a,uint32(U&127)+uint32(_consts[20])))
b8=b7&255
if 3<=uint32(b8){goto aG
}
aH:switch b8{case 0:goto e
case 1:goto m
default:aq=b7
}
n:ca=aq
aR=aq+ap
aI:aS=T+ca
if uint32(aS)<uint32(b6){T=aS
ap=aR
goto aD
}
cb=aS
cc=aR
goto aF
m:aQ=1
b9=U-44
if 17<uint32(b9){aq=aQ
goto n
}
if int32(1)<<(uint(b9)%32)&131081==0{aq=aQ
goto n
}
ca=aQ
aR=ap+2
goto aI
aG:ek=int32(*_u8(a,uint32(T)+1))
el=int32(*_u8(a,uint32(U&31)+uint32(_consts[21])))
if ek&el==0{goto e
}
goto aH
az:r=e
s=f
v= -4
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
L:r=e
s=f
v= -10
w=b
n=h
t=i
o=d
p=j
x=k
u=l
y=c
goto b
o:e7= *_i32(a,uint32(bd)+8)
dt=e7+dm
*_i32(a,uint32(be))=dt
du=0
e8= *_i32(a,uint32(be)+4)
*_u8(a,uint32(e8+dt))=uint8(du)
r=dk
s=dl
v=du
w=bd
n=dn
t=do
o=dp
p=dq
x=dr
u=dF
y=ds
goto b
P:Fn35955(m,g,z,c,b+8)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
dk=e
dl=f
dm= -2
bd=b
dn=h
do=i
dp=d
dq=j
be=D
dr=k
dF=l
ds=c
goto o
f:if aB==0{dk=ab
dl=ac
dm=aA
bd=ad
dn=ae
do=af
dp=ag
dq=ah
be=ai
dr=aj
dF=al
ds=ak
goto o
}
e4= *_i32(a,uint32(ai)+4)
Fn36083(m,e4,0)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
r=ab
s=ac
v= -1
w=ad
n=ae
t=af
o=ag
p=ah
x=aj
u=al
y=ak
goto b
Q:Y=0
cG= *_i32(a,uint32(g))
if cG!=0{goto aJ
}
c6=Y
aK: *_i32(a,uint32(b+8))=c6
c7=0
aL:c8=e
c9=f
da=Y
db=b
dc=h
dd=i
de=d
df=j
dg=D
dh=k
dE=l
di=c
dj=c7
aM:ab=c8
ac=c9
aA=da
ad=db
ae=dc
af=dd
ag=de
ah=df
ai=dg
aj=dh
al=dE
ak=di
aB=dj
goto f
O:W=0
cj= *_i32(a,uint32(g))
if cj!=0{goto aN
}
cE=W
aO: *_i32(a,uint32(b+8))=cE
cF=0
aP:ab=e
ac=f
aA=W
ad=b
ae=h
af=i
ag=d
ah=j
ai=D
aj=k
al=l
ak=c
aB=cF
goto f
N:er=Fn35953(m,g,z,c,b+8,23094)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
ab=e
ac=f
aA=ci
ad=b
ae=h
af=i
ag=d
ah=j
ai=D
aj=k
al=l
ak=c
aB=er
goto f
M:ep=Fn35953(m,g,z,c,b+8,23092)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
ab=e
ac=f
aA=ci
ad=b
ae=h
af=i
ag=d
ah=j
ai=D
aj=k
al=l
ak=c
aB=ep
goto f
aQ:Fn37790(m,9260736,9126149,2001,8652327)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aN:ar=W
ck=W
B=cj
aU=W
aR:if ck&1!=0{goto aS
}
aV=ar
aT:cm= *_i32(a,uint32(B))
if cm!=0{goto aU
}
aV:eu= *_i32(a,uint32(B))
as=eu+aV
ev=61
*_u8(a,uint32(z+as))=uint8(ev)
cn=as+1
aW=z+cn
co= *_i32(a,uint32(B)+16)
if co&2!=0{goto aW
}
eC= *_i32(a,uint32(B)+8)
if eC==0{goto aX
}
if(co|c)&4!=0{cF= -1
goto aP
}
cv=0
X=cv
au=cv
aY:eD= *_i32(a,uint32(B)+12)
aY=int32(*_u8(a,uint32(eD+au)))
cw=aY-44
if 17<uint32(cw){av=X
aZ=aY
goto p
}
if int32(1)<<(uint(cw)%32)&131081==0{av=X
aZ=aY
goto p
}
eE=92
*_u8(a,uint32(X+aW))=uint8(eE)
eF= *_i32(a,uint32(B)+12)
eG=int32(*_u8(a,uint32(eF+au)))
av=X+1
aZ=eG
p: *_u8(a,uint32(av+aW))=uint8(aZ)
cx=1
cy=av+cx
cz=au+cx
eH= *_i32(a,uint32(B)+8)
if uint32(cz)<uint32(eH){X=cy
au=cz
goto aY
}
cA=cy
aZ:a0=cA+cn
a0:cB=1
cC=aU+cB
cD= *_i32(a,uint32(g+cC<<2))
if cD!=0{ar=a0
ck=cB
B=cD
aU=cC
goto aR
}
cE=a0
goto aO
aS:if aU!=0{goto a1
}
cl=47
a2: *_u8(a,uint32(ar+z))=uint8(cl)
aV=ar+1
goto aT
a1:cl=44
goto a2
aU:et= *_i32(a,uint32(B)+4)
base.MemoryCopy(m,aV+z,et,cm)
goto aV
aW:ew=35
*_u8(a,uint32(aW))=uint8(ew)
ex= *_i32(a,uint32(B)+8)
if ex!=0{goto a3
}
cu=0
a4:a0=cu+(as+2)
goto a0
a3:at=as+(z+3)
aX=0
a5:cp= *_i32(a,uint32(B)+12)
if cp==0{goto aQ
}
cq=1
cr=aX+cp
ey=int32(*_u8(a,uint32(cr)))
ez=int32(*_u8(a,uint32(int32(uint32(ey)>>4))+uint32(_consts[22])))
*_u8(a,uint32(at-cq))=uint8(ez)
eA=int32(*_u8(a,uint32(cr)))
eB=int32(*_u8(a,uint32(eA&15)+uint32(_consts[22])))
*_u8(a,uint32(at))=uint8(eB)
cs=aX+cq
ct= *_i32(a,uint32(B)+8)
if uint32(cs)<uint32(ct){at=at+2
aX=cs
goto a5
}
cu=ct<<1
goto a4
aX:cA=0
goto aZ
aJ:C=cG
aw=Y
a1=Y
cH=F
a6:if cH&1!=0{goto a7
}
Z=aw
a8:ax=z+Z
eJ=int32(*_u8(a,uint32(C)+16))
if eJ&2!=0{goto a9
}
if z!=0{goto ba
}
Fn37790(m,9260458,9126149,2447,8636201)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bb:c6=bc
goto aK
a7:if a1!=0{goto bc
}
cI=47
bd: *_u8(a,uint32(z+aw))=uint8(cI)
Z=aw+1
goto a8
bc:cI=44
goto bd
q:c3=1
c4=a1+c3
c5= *_i32(a,uint32(g+c4<<2))
if c5!=0{C=c5
aw=bc
a1=c4
cH=c3
goto a6
}
goto bb
r:bc=c2+Z
goto q
be:Fn37790(m,9260736,9126149,2001,8652327)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a9:eK=35
*_u8(a,uint32(ax))=uint8(eK)
eL= *_i32(a,uint32(C)+8)
if eL!=0{goto bf
}
cO=0
bg:bc=cO+(Z+1)
goto q
bf:a2=0
ay=Z+(z+2)
bh:cJ= *_i32(a,uint32(C)+12)
if cJ==0{goto be
}
cK=1
cL=a2+cJ
eM=int32(*_u8(a,uint32(cL)))
eN=int32(*_u8(a,uint32(int32(uint32(eM)>>4))+uint32(_consts[22])))
*_u8(a,uint32(ay-cK))=uint8(eN)
eO=int32(*_u8(a,uint32(cL)))
eP=int32(*_u8(a,uint32(eO&15)+uint32(_consts[22])))
*_u8(a,uint32(ay))=uint8(eP)
cM=a2+cK
cN= *_i32(a,uint32(C)+8)
if uint32(cM)<uint32(cN){a2=cM
ay=ay+2
goto bh
}
cO=cN<<1
goto bg
ba:eQ= *_i32(a,uint32(C)+8)
if eQ==0{goto bi
}
cP=0
K=cP
aa=cP
bj:eR= *_i32(a,uint32(C)+12)
cQ=eR+aa
cR=int32(*_i8(a,uint32(cQ)))
a3=cR&255
if 0<=cR{goto s
}
cS=int32(*_i8(a,uint32(a3&127)+uint32(_consts[20])))
cT=cS&255
if uint32(cT)<3{goto t
}
eS=int32(*_u8(a,uint32(cQ)+1))
eT=int32(*_u8(a,uint32(a3&31)+uint32(_consts[21])))
if eS&eT!=0{goto t
}
c8=e
c9=f
da=Y
db=b
dc=h
dd=i
de=d
df=j
dg=D
dh=k
dE=l
di=c
dj= -1
goto aM
bi:c2=0
goto r
bk:c2=ba
goto r
g:if H&1!=0{goto bl
}
a6=L
a7=aa
cV=H
bm:if H!=1{goto bn
}
ba=a6
bb=a7
bo:e1= *_i32(a,uint32(C)+8)
if uint32(bb)<uint32(e1){K=ba
aa=bb
goto bj
}
goto bk
s:a4=1
cU=a3-44
if 17<uint32(cU){L=K
H=a4
goto g
}
if int32(1)<<(uint(cU)%32)&131081==0{L=K
H=a4
goto g
}
eU=92
*_u8(a,uint32(K+ax))=uint8(eU)
L=K+1
H=a4
goto g
t:switch cT{case 0:c7= -1
goto aL
case 1:goto s
default:L=K
H=cS
goto g
}
bl:eV= *_i32(a,uint32(C)+12)
eW=int32(*_u8(a,uint32(eV+aa)))
*_u8(a,uint32(L+ax))=uint8(eW)
a5=1
a6=L+a5
a7=aa+a5
cV=H-a5
goto bm
bn:a8=a6
cW=cV
az=a7
bp:cX=a8+ax
eX= *_i32(a,uint32(C)+12)
eY=int32(*_u8(a,uint32(eX+az)))
*_u8(a,uint32(cX))=uint8(eY)
cY=1
eZ= *_i32(a,uint32(C)+12)
e0=int32(*_u8(a,uint32(eZ+az+cY)))
*_u8(a,uint32(cX+cY))=uint8(e0)
a9=2
cZ=a8+a9
c0=az+a9
c1=cW-a9
if c1!=0{a8=cZ
cW=c1
az=c0
goto bp
}
ba=cZ
bb=c0
goto bo
K:Fn36084(m,n,0)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
Fn35949(m,p)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
E=s
G=0
I=t
N=o
P=u
goto c
x: *_i32(a,uint32(E)+8)=2
bj=I
goto h
z:bi=G
dI=bk
bl=P
bq:fk= *_i32(a,uint32(bi))
Fn11563(m,E,bl,fk)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
dJ=1
dK=dI-dJ
if dK!=0{bi=bi+4
dI=dK
bl=bl+dJ
goto bq
}
goto j
goto j
}
func Fn11347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var B,aw,c,ax,v,j,g,ay,k,az,i,h,b,aA,aB,w int32
var C,D,E,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk int32
var bl,bm,bn,bo,bp,bq,p,br,bs,bt,bu,bv,F,bw,bx,l int32
var by,q,bz,bA,f,bB,G,H,e,x,d,bC,bD,bE,bF,bG int32
var I,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,y,J,bR,bS,bT int32
var bU,bV,bW,K,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8 int32
var b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,L,N,ck,O,cl int32
var cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,P,Q,cz int32
var R,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,S,cL,cM,cN int32
var cO,cP,cQ,cR,cS,T,U,cT,cU,V,W,z,cV,X,Y,cW int32
var cX,cY,cZ,c0,Z,r,aa,c1,ab,c2,ac,c3,c4,c5,c6,c7 int32
var c8,c9,da,db,dc,dd,de,df,dg,ad,dh,di,dj,dk,dl,n int32
var ae,dm,dn,do,dp,dq,dr,ds,af,dt,du,dv,dw,dx,dy,dz int32
var ag,dA,dB,dC,dD,dE,dF,dG,ah,dH,dI,dJ,dK,dL,dM,ai int32
var dN,aj,ak,A,dO,al,dP,dQ,dR,dS,am,s,an,dT,ao,dU int32
var ap,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,aq int32
var d9,ea,eb,ec,ed,o,ar,ee,ef,eg,eh,ei,as,ej,ek,el int32
var em,en,at,eo,ep,eq,er,es,au,et,eu,ev,ew,av,ex int32
var ey,t,ez,u,eA,eB,eC int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aA,aC,aE,aG,aK,aO,aR,aT,aV,aX,aZ,a1,a3,a5,a7,a9
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bb,be,bg,bn,br,bu,bC,bH,bR,bZ,b5,ca,cd,cf,ci,cm
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=co,cq,cs,cu,cx,cB,cD,cF,cH,cJ,cM,cR,cY,c3,c7,c9
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=db,dd,df,dj,dq,dv,dx,dC,dE,dJ,dL,dQ,dV,dZ,d1,d3
_,_,_,_,_,_,_,_,_,_=d5,d7,eb,eg,ej,el,eo,eq,et,ev
B=0
aw=m.G0
c=aw-256
m.G0=c
if l1&12!=0{goto p
}
j=l3
g=B
q:ay= *(*int32)(unsafe.Add(a,_consts[23]))
k= *_i32(a,uint32(l0+ay<<2+132))
if k!=0{goto r
}
i=B
s:h=j&(l1<<28>>31)
b= *(*int32)(unsafe.Add(a,_consts[24]))
aA=Fn37942(m,10,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
w= *_i32(a,uint32(l0)+8)
if w!=0{goto t
}
aG=Fn37951(m,8749313,6,1,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
k:aI= *_i32(a,uint32(l0)+64)
aJ= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c)+228)=aJ
*_i32(a,uint32(c)+224)=aI
aK=Fn37939(m,b,9092839,c+224)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+60)
aN= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(c)+212)=aN
*_i32(a,uint32(c)+208)=aM
aO=Fn37939(m,b,9092382,c+208)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if h!=0{goto u
}
v:if i&1!=0{goto w
}
x:if i&128==0{goto l
}
aV=Fn37951(m,8877394,11,1,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if i&256!=0{goto y
}
z:if i&512==0{goto l
}
aZ=Fn37951(m,8406523,11,1,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
l:if i&16!=0{goto A
}
B:if i&8!=0{goto C
}
D:if i&2048!=0{goto E
}
F:if i&1024!=0{goto G
}
H:a9=Fn37951(m,9825777,2,1,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if l2!=0{goto I
}
J:bd= *_i32(a,uint32(l0)+104)
ey= *_i64(a,uint32(l0)+108)
*_i64(a,uint32(c)+164)=ey
*_i32(a,uint32(c)+160)=bd+20
be=Fn37939(m,b,9724177,c+160)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if k!=0{goto K
}
L:if h==0{goto f
}
bp= *_i32(a,uint32(j)+44)
if bp==0{goto f
}
bq= *_i32(a,uint32(l0)+60)
if bq==0{goto f
}
p=0
M:br=Fn37951(m,9612200,7,1,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn11342(m,l0,j,p,8,p,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn37942(m,10,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
F=p+1
bw= *_i32(a,uint32(l0)+60)
if uint32(F)<uint32(bw){p=F
goto M
}
f:if g!=0{goto N
}
aj= *_i32(a,uint32(l0)+64)
if aj!=0{goto O
}
P:if l1&16==0{goto g
}
dP= *_i32(a,uint32(l0)+88)
if dP==0{goto g
}
dQ=Fn37951(m,9792813,13,1,b)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(l0)+88)
if dS==0{goto g
}
am=0
s=am
an=am
Q:dT= *_i32(a,uint32(l0)+96)
ao=dT+s
dU= *_i32(a,uint32(ao))
ap=4
eC= *_i64(a,uint32(ao+ap))
*_i64(a,uint32(c)+68)=eC
*_i32(a,uint32(c)+64)=int32(uint32(dU)>>(uint(ap)%32))-3
dV=Fn37939(m,b,9603950,c- -64)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
dX= *_i32(a,uint32(l0)+96)
dY= *_i32(a,uint32(dX+s))
switch dY&7{case 0:goto R
case 1:goto S
case 2:goto T
case 3:goto U
case 4:goto V
default:}
c:aq=an+1
d9= *_i32(a,uint32(l0)+88)
if uint32(aq)<uint32(d9){s=s+12
an=aq
goto Q
}
g:ea= *_i32(a,uint32(l0)+92)
if ea==0{goto d
}
eb=Fn37951(m,9792827,17,1,b)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *_i32(a,uint32(l0)+92)
if ed==0{goto d
}
o=12
ar=0
W:ee= *_i32(a,uint32(l0)+100)
ef= *_i32(a,uint32(ee+o-12))
*_i32(a,uint32(c)+48)=ef
eg=Fn37939(m,b,8443189,c+48)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei= *_i32(a,uint32(l0)+100)
as= *_i32(a,uint32(ei+o-8))
if as!=0{goto X
}
el=Fn37951(m,9510597,3,1,b)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Y:en= *_i32(a,uint32(l0)+100)
at= *_i32(a,uint32(en+o-4))
if at!=0{goto Z
}
eq=Fn37951(m,9510597,3,1,b)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
aa:es= *_i32(a,uint32(l0)+100)
au= *_i32(a,uint32(es+o))
if au!=0{goto ab
}
ev=Fn37951(m,9823088,4,1,b)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
m:av=ar+1
ex= *_i32(a,uint32(l0)+92)
if uint32(av)<uint32(ex){o=o+16
ar=av
goto W
}
d:m.G0=c+256
return
p:ax= *_i32(a,uint32(l3)+8)
if ax!=0{goto ac
}
v=0
ad:j=v
g=v
goto q
ac:v=l3
goto ad
r:az= *_i32(a,uint32(k)+4)
i=az
goto s
a:return
t:C= *_i32(a,uint32(l0)+12)
if C==0{goto n
}
D= *_i32(a,uint32(C)+4)
if D==0{goto n
}
E=20
*_i32(a,uint32(c)+244)=w+E
*_i32(a,uint32(c)+240)=D+E
aC=Fn37939(m,b,8609520,c+240)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto k
n:aE=Fn37943(m,w+20,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto k
u:aQ= *_i32(a,uint32(j)+24)
*_i32(a,uint32(c)+192)=aQ
aR=Fn37939(m,b,9092368,c+192)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto v
w:aT=Fn37951(m,9114110,9,1,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto x
y:aX=Fn37951(m,8406632,9,1,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto z
A:a1=Fn37951(m,8950508,13,1,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto B
C:a3=Fn37951(m,8559563,10,1,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto D
E:a5=Fn37951(m,8495671,15,1,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto F
G:a7=Fn37951(m,8795925,16,1,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto H
I: *_i32(a,uint32(c)+176)=l2
bb=Fn37939(m,b,9824078,c+176)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto J
K:bg=Fn37951(m,9605232,14,1,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(k)+72)
bj= *_i32(a,uint32(k)+104)
bk=int32(*_u8(a,uint32(k)+76))
Fn11343(m,bi,bj,int32(uint32(bk&2)>>1),l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn11344(m,k+80)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn37942(m,10,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto L
N:bx= *_i32(a,uint32(g))
if bx!=0{goto ae
}
af:if l1&16==0{goto h
}
cX= *_i32(a,uint32(l0)+88)
if cX==0{goto h
}
cY=Fn37951(m,9792813,13,1,b)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(l0)+88)
if c0==0{goto h
}
Z=0
r=Z
aa=Z
ag:c1= *_i32(a,uint32(l0)+96)
ab=c1+r
c2= *_i32(a,uint32(ab))
ac=4
eB= *_i64(a,uint32(ab+ac))
*_i64(a,uint32(c)+148)=eB
*_i32(a,uint32(c)+144)=int32(uint32(c2)>>(uint(ac)%32))-3
c3=Fn37939(m,b,9603950,c+144)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5= *_i32(a,uint32(l0)+96)
c6= *_i32(a,uint32(c5+r))
switch c6&7{case 0:goto ah
case 1:goto ai
case 2:goto aj
case 3:goto ak
case 4:goto al
default:}
e:ad=aa+1
dh= *_i32(a,uint32(l0)+88)
if uint32(ad)<uint32(dh){r=r+12
aa=ad
goto ag
}
h:di= *_i32(a,uint32(l0)+92)
if di==0{goto d
}
dj=Fn37951(m,9792827,17,1,b)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl= *_i32(a,uint32(l0)+92)
if dl==0{goto d
}
n=12
ae=0
am:dm= *_i32(a,uint32(g)+16)
dn= *_i32(a,uint32(l0)+100)
do= *_i32(a,uint32(dn+n-12))
dp= *_i32(a,uint32(dm+do<<2))
*_i32(a,uint32(c)+128)=dp
dq=Fn37939(m,b,8443669,c+128)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *_i32(a,uint32(l0)+100)
af= *_i32(a,uint32(ds+n-8))
if af!=0{goto an
}
dx=Fn37951(m,9510597,3,1,b)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
ao:dz= *_i32(a,uint32(l0)+100)
ag= *_i32(a,uint32(dz+n-4))
if ag!=0{goto ap
}
dE=Fn37951(m,9510597,3,1,b)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
aq:dG= *_i32(a,uint32(l0)+100)
ah= *_i32(a,uint32(dG+n))
if ah!=0{goto ar
}
dL=Fn37951(m,9823088,4,1,b)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
as:ai=ae+1
dN= *_i32(a,uint32(l0)+92)
if uint32(ai)<uint32(dN){n=n+16
ae=ai
goto am
}
goto d
ae:l=0
at:by= *_i32(a,uint32(g)+8)
q=by+l*56
if l1&1!=0{goto au
}
av:bA=m.G0
f=bA-112
m.G0=f
Fn11348(m,g,l,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if h==0{goto i
}
G= *_i32(a,uint32(h)+32)
if G==0{goto i
}
H= *_i32(a,uint32(G+l<<2))
if H==0{goto i
}
e= *(*int32)(unsafe.Add(a,_consts[24]))
x=l*56
d=H
aw:bC=Fn37951(m,9718044,5,1,e)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(d)+60)
bF= *_i32(a,uint32(d)+56)
Fn11342(m,l0,h,bE,0,bF,l1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
I= *_i32(a,uint32(d)+4)
if I<0{goto ax
}
*_i32(a,uint32(f)+96)=I
bZ=Fn37939(m,e,9560611,f+96)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(d)+80)
b2= *_i32(a,uint32(b1))
b3= *_i32(a,uint32(d)+56)
Fn11342(m,l0,h,b2,0,b3,l1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn37951(m,9582292,2,1,e)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=int32(*_u8(a,uint32(d)+68))
if b7==1{goto ay
}
S=d+8
cL= *(*int32)(unsafe.Add(a,_consts[24]))
cM=Fn37951(m,9297060,5,1,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(S))
cP= *_i32(a,uint32(S)+4)
Fn11343(m,cO,cP,1,l1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
b:cR=Fn37951(m,9825777,2,1,e)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
T= *_i32(a,uint32(d))
if T!=0{d=T
goto aw
}
i:m.G0=f+112
U= *_i32(a,uint32(q)+12)
if U==0{goto o
}
cT= *_i32(a,uint32(l0)+68)
cU= *_i32(a,uint32(q)+8)
V=28
W=cT+cU*V
z=W
az:Fn11346(m,l0,q,z,l1,j)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
X=z+28
if uint32(X)<uint32(W+U*V){z=X
goto az
}
o:Y=l+1
cW= *_i32(a,uint32(g))
if uint32(Y)<uint32(cW){l=Y
goto at
}
goto af
au:bz= *_i32(a,uint32(q)+4)
if 0<=bz{goto o
}
goto av
ax:bH=Fn37951(m,9560543,7,1,e)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(g)+8)
bK= *_i32(a,uint32(bJ+x)+20)
if bK==0{goto b
}
bL= *_i32(a,uint32(d)+80)
bM= *_i32(a,uint32(bL))
bN= *_i32(a,uint32(d)+56)
Fn11342(m,l0,h,bM,0,bN,l1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(g)+8)
bQ= *_i32(a,uint32(bP+x)+20)
if uint32(bQ)<2{goto b
}
y=4
J=1
aA:bR=Fn37951(m,9716809,2,1,e)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(d)+80)
bU= *_i32(a,uint32(bT+y))
bV= *_i32(a,uint32(d)+56)
Fn11342(m,l0,h,bU,0,bV,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
K=J+1
bX= *_i32(a,uint32(g)+8)
bY= *_i32(a,uint32(bX+x)+20)
if uint32(K)<uint32(bY){y=y+4
J=K
goto aA
}
goto b
ay:b8=int32(*_u8(a,uint32(d)+24))
if b8==1{goto aB
}
aC:ca=Fn37951(m,9305585,6,1,e)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(d)+48)
if cc!=0{goto aD
}
aE:cf=Fn37942(m,91,e)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=int32(*_u8(a,uint32(d)+24))
if ch==1{goto aF
}
L= *_i32(a,uint32(d)+40)
if 0<=L{goto aG
}
ez= *_i64(a,uint32(d)+8)
*_i64(a,uint32(f)+80)=ez
cu=Fn37939(m,e,9711849,f+80)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
j:cw=int32(*_u8(a,uint32(d)+25))
if cw==1{goto aH
}
P= *_i32(a,uint32(d)+44)
if 0<=P{goto aI
}
eA= *_i64(a,uint32(d)+16)
*_i64(a,uint32(f)+32)=eA
cJ=Fn37939(m,e,9160578,f+32)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
aB:b9=int32(*_u8(a,uint32(d)+25))
if b9!=0{goto b
}
goto aC
aD:cd=Fn37942(m,126,e)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto aE
aF:ci=Fn37951(m,9711858,6,1,e)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto j
aG:N= *_i32(a,uint32(d)+32)
ck= *_i32(a,uint32(l0)+60)
if N<ck{goto aJ
}
O=0
aK:Fn11342(m,l0,h,L,O,N,l1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
t= *_i64(a,uint32(d)+8)
if 0<t{goto aL
}
if t<0{goto aM
}
aN:cs=Fn37951(m,9711860,4,1,e)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto j
aJ:O=8
goto aK
aL: *_i64(a,uint32(f)+48)=t
cm=Fn37939(m,e,9012996,f+48)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=Fn37951(m,9711860,4,1,e)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto j
aM: *_i64(a,uint32(f)+64)=0-t
cq=Fn37939(m,e,9012988,f- -64)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto aN
aH:cx=Fn37951(m,9165646,3,1,e)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
aI:Q= *_i32(a,uint32(d)+36)
cz= *_i32(a,uint32(l0)+60)
if Q<cz{goto aO
}
R=0
aP:Fn11342(m,l0,h,P,R,Q,l1)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
u= *_i64(a,uint32(d)+16)
if 0<u{goto aQ
}
if u<0{goto aR
}
aS:cH=Fn37942(m,93,e)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
aO:R=8
goto aP
aQ: *_i64(a,uint32(f))=u
cB=Fn37939(m,e,9012996,f)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn37942(m,93,e)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto b
aR: *_i64(a,uint32(f)+16)=0-u
cF=Fn37939(m,e,9012988,f+16)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto aS
al:df=Fn37951(m,9823376,6,1,b)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto e
ak:dd=Fn37951(m,9824739,7,1,b)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto e
aj:db=Fn37951(m,9824953,10,1,b)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto e
ai:c9=Fn37951(m,9824266,7,1,b)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto e
ah:c7=Fn37951(m,9824255,10,1,b)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto e
an:dt= *_i32(a,uint32(g)+16)
du= *_i32(a,uint32(dt+af<<2))
*_i32(a,uint32(c)+112)=du
dv=Fn37939(m,b,8443662,c+112)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto ao
ap:dA= *_i32(a,uint32(g)+16)
dB= *_i32(a,uint32(dA+ag<<2))
*_i32(a,uint32(c)+96)=dB
dC=Fn37939(m,b,8443662,c+96)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto aq
ar:dH= *_i32(a,uint32(g)+16)
dI= *_i32(a,uint32(dH+ah<<2))
*_i32(a,uint32(c)+80)=dI
dJ=Fn37939(m,b,9724137,c+80)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto as
O:ak= *_i32(a,uint32(l0)+68)
A=ak
aT:Fn11346(m,l0,0,A,l1,j)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
al=A+28
if uint32(al)<uint32(ak+aj*28){A=al
goto aT
}
goto P
V:d7=Fn37951(m,9823376,6,1,b)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto c
U:d5=Fn37951(m,9824739,7,1,b)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto c
T:d3=Fn37951(m,9824953,10,1,b)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto c
S:d1=Fn37951(m,9824266,7,1,b)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto c
R:dZ=Fn37951(m,9824255,10,1,b)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
goto c
X: *_i32(a,uint32(c)+32)=as
ej=Fn37939(m,b,8443182,c+32)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto Y
Z: *_i32(a,uint32(c)+16)=at
eo=Fn37939(m,b,8443182,c+16)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
goto aa
ab: *_i32(a,uint32(c))=au
et=Fn37939(m,b,9724129,c)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto m
goto m
}
func Fn16125(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,b,j,P,Q,R,S,T,U,t,V,W,X,Y,u,Z int32
var aa,ab,v,ac,ad,k,w,l,n,x,ae,y,g,af,ag,ah int32
var ai,z,h,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,o,p,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,A,aM,aN,aO,aP,aQ,aR,B,C,q,aS,D,E,F int32
var G,aT,aU,r,H,e,aV,I,d,f,aW,aX,aY,aZ,a0,a1 int32
var i,J,K,c,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,s,bc int32
var bd,be,bf,bg,bh,bi,L,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var N,bs,bt,bu,bv,bw,bx,by int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=S,X,ah,an,as,ax,aE,aJ,aQ,a4,a7,be,bh,bl,bo,bu
_=bx
O=m.G0
b=O-272
m.G0=b
j= *_i32(a,uint32(l1)+32)
P= *_i32(a,uint32(l1)+20)
if P!=0{goto o
}
Q= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=Q+1
R= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+260)=9726236
*_i32(a,uint32(b)+256)=5013
S=Fn37939(m,R,8631356,b+256)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l1)+32)
t=U
p:if t==0{goto q
}
u= *_i32(a,uint32(j)+80)
if u!=0{goto j
}
Z= *_i32(a,uint32(l0)+132)
if Z!=0{goto j
}
*_i32(a,uint32(l0)+132)=1
j:aa= *_i32(a,uint32(l0)+112)
if aa==0{goto r
}
s:ab= *_i32(a,uint32(l0)+120)
if ab!=0{goto k
}
*_i32(a,uint32(l0)+120)=u
k:v= *_i32(a,uint32(l1)+20)
if v==0{goto g
}
ac= *_i32(a,uint32(l1)+32)
ad= *_i32(a,uint32(v)+32)
if ac==ad{goto g
}
k= *_i32(a,uint32(l1)+8)
w=8475686
if k==w{goto t
}
if k==0{goto u
}
l=k
n=w
v:x=int32(*_u8(a,uint32(l)))
ae=int32(*_u8(a,uint32(n)))
if x!=ae{goto w
}
y=1
if x!=0{l=l+y
n=n+y
goto v
}
g=1
h:if g!=0{goto g
}
af= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=af+1
ag= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+228)=9760676
*_i32(a,uint32(b)+224)=5017
ah=Fn37939(m,ag,8631356,b+224)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g:z= *_i32(a,uint32(l1)+28)
if z==0{goto x
}
au= *_i32(a,uint32(z)+24)
if au==l1{goto d
}
av= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=av+1
aw= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+212)=9755743
*_i32(a,uint32(b)+208)=5019
ax=Fn37939(m,aw,8631356,b+208)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d:o= *_i32(a,uint32(l1)+24)
if o==0{goto y
}
aG= *_i32(a,uint32(o)+28)
if l1!=aG{goto z
}
A=o
A:aM= *_i32(a,uint32(A)+20)
aN= *_i32(a,uint32(l1)+20)
if aM==aN{goto e
}
aO= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=aO+1
aP= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+148)=9755778
*_i32(a,uint32(b)+144)=5029
aQ=Fn37939(m,aP,8631356,b+144)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e:B= *_i32(a,uint32(l1)+4)
switch B-1{case 0:goto B
case 1:goto C
default:r=B
}
D:if int32(1)<<(uint(r)%32)&123398!=0{goto E
}
H=0
F:if H!=0{goto f
}
e= *_i32(a,uint32(l1)+40)
if e==0{goto f
}
aV= *_i32(a,uint32(l0)+124)
if aV==0{goto f
}
if e==0{goto G
}
I=int32(*_u8(a,uint32(e)))
if I==0{goto H
}
d=e
f=I
I:if 0<=base.I32_extend8_s(f){i=1
goto i
}
if f&224==192{goto J
}
if f&240==224{goto K
}
if f&248!=240{goto L
}
aZ=int32(*_i8(a,uint32(d)+1))
if-65<aZ{goto M
}
a0=int32(*_i8(a,uint32(d)+2))
if-65<a0{goto N
}
a1=int32(*_i8(a,uint32(d)+3))
if-65<a1{goto O
}
i=4
i:J=i+d
K=int32(*_u8(a,uint32(J)))
if K!=0{d=J
f=K
goto I
}
c=1
b:if c!=0{goto f
}
a2= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=a2+1
a3= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+112)=5032
a4=Fn37939(m,a3,9614525,b+112)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+96)=e
a7=Fn37939(m,a6,8633384,b+96)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
f:a9= *_i32(a,uint32(l1)+4)
switch a9-1{case 0,1:goto l
case 2:goto P
case 3:goto Q
default:case 6:goto R
case 7:goto S
}
c:m.G0=b+272
return
o:t=j
goto p
a:return
q:V= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=V+1
W= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+244)=9773473
*_i32(a,uint32(b)+240)=5014
X=Fn37939(m,W,8631356,b+240)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto k
r: *_i32(a,uint32(l0)+112)=j
goto s
t:g=1
goto h
u:g=0
goto h
w:g=0
goto h
x:h= *_i32(a,uint32(l1)+20)
aj= *_i32(a,uint32(l1)+4)
if aj==2{goto T
}
if h==0{goto d
}
ap= *_i32(a,uint32(h)+12)
if ap==l1{goto d
}
aq= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=aq+1
ar= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+196)=9725233
*_i32(a,uint32(b)+192)=5018
as=Fn37939(m,ar,8631356,b+192)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
T:if h==0{goto d
}
ak= *_i32(a,uint32(h)+44)
if l1==ak{goto d
}
al= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=al+1
am= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+180)=9725326
*_i32(a,uint32(b)+176)=5018
an=Fn37939(m,am,8631356,b+176)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
y:p= *_i32(a,uint32(l1)+20)
if p==0{goto e
}
az= *_i32(a,uint32(l1)+4)
if az==2{goto e
}
aA= *_i32(a,uint32(p)+16)
if aA==l1{goto e
}
aB= *_i32(a,uint32(p)+4)
if aB!=1{goto e
}
aC= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=aC+1
aD= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+132)=9725280
*_i32(a,uint32(b)+128)=5020
aE=Fn37939(m,aD,8631356,b+128)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto e
z:aH= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=aH+1
aI= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+164)=9755778
*_i32(a,uint32(b)+160)=5021
aJ=Fn37939(m,aI,8631356,b+160)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(l1)+24)
A=aL
goto A
Q:N= *_i32(a,uint32(l1)+8)
if N==0{goto c
}
bs= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=bs+1
bt= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+80)=5037
bu=Fn37939(m,bt,9614525,b+80)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=N
bx=Fn37939(m,bw,9569080,b- -64)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto c
R:bq= *_i32(a,uint32(l1)+8)
Fn16130(m,l0,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
S:L= *_i32(a,uint32(l1)+8)
if L==24056031{goto c
}
bj= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=bj+1
bk= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=5036
bl=Fn37939(m,bk,9614525,b+48)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=L
bo=Fn37939(m,bn,9569047,b+32)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto c
P:s= *_i32(a,uint32(l1)+8)
if s==24056016{goto c
}
if s==24056021{goto c
}
bc= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=bc+1
bd= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=5036
be=Fn37939(m,bd,9614525,b+16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=s
bh=Fn37939(m,bg,9569017,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto c
l:ba= *_i32(a,uint32(l1)+8)
Fn16130(m,l0,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto c
m:aU= *_i32(a,uint32(l1)+4)
r=aU
goto D
n:Fn16129(m,l0,l1,G)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto m
C:F= *_i32(a,uint32(l1)+36)
if F==0{goto l
}
G=F
goto n
B:C= *_i32(a,uint32(l1)+48)
if C!=0{goto U
}
V:E= *_i32(a,uint32(l1)+36)
if E!=0{G=E
goto n
}
goto m
U:q=C
W:Fn16129(m,l0,l1,q)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
D= *_i32(a,uint32(q))
if D!=0{q=D
goto W
}
goto V
E:H=base.B2i32(uint32(r)<=16)
goto F
G:c=0
goto b
H:c=1
goto b
J:aW=int32(*_i8(a,uint32(d)+1))
if!(-64<=aW){i=2
goto i
}
c=0
goto b
K:aX=int32(*_i8(a,uint32(d)+1))
if-65<aX{goto X
}
aY=int32(*_i8(a,uint32(d)+2))
if-64<=aY{goto Y
}
i=3
goto i
X:c=0
goto b
Y:c=0
goto b
L:c=0
goto b
M:c=0
goto b
N:c=0
goto b
O:c=0
goto b
}
func Fn20342(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aG,bx,aH,by,K,aI,O,aJ,ao,bz,B,x,N,r,bA,P int32
var Q,s,bB,R,bC,S,bD,T,bE,aK,bF,aL,aM,ap,bG,y int32
var bH,U,bI,bJ,bK,bL,aN,aO,bM,aP,aQ,aq,bN,z,bO,V int32
var bP,bQ,bR,bS,aR,aS,aT,bT,aU,aV,ar,bU,A,bV,W,bW int32
var bX,bY,bZ,aW,as,aX,aY,aZ,at,a0,a1,au,av,aw,b0,ax int32
var a2,a3,X,a4,ay,a5,az,a6,a7,Y,aA,d,aB,e,aC,f int32
var c,g,h,i,j,k,l,b1,Z,C,b,b2,D,b3,E,b4 int32
var F,G,b5,a8,b6,aa,b7,b8,b9,ca,a9,ba,cb,ab,cc,cd int32
var ce,cf,bb,aD,ac,ad,H,cg,ae,ch,ci,cj,ck,bc,bd,be int32
var bf,bg,bh,n,bi,bj,bk,bl,o,p,q,cl,af,cm,cn,co int32
var cp,bm,cq,ag,cr,cs,ct,cu,bn,bo,cv,ah,cw,cx,cy,cz int32
var bp,bq,cA,ai,cB,cC,cD,cE,br,aE,bs,bt,bu,t,aj,aF int32
var bv,u,bw,v,w,I,J,ak,al,am,an,L int32
_=b0
aG=0
bx=base.I32_div_s(l1+256,int32(32))
aH= -1
if l0==aG{L=aH
goto a
}
if l2==0{L=aH
goto a
}
if l1==128{goto b
}
if l1==256{goto b
}
if l1!=192{L= -2
goto a
}
b: *_i32(a,uint32(l2)+272)=bx
by=int32(*_u8(a,uint32(l0)+13))
K=16
aI=int32(*_u8(a,uint32(l0)+12))
O=24
aJ=by<<(uint(K)%32)|aI<<(uint(O)%32)
ao=int32(*_u8(a,uint32(l0)+15))
bz=int32(*_u8(a,uint32(l0)+14))
B=8
x=aJ|(ao|bz<<(uint(B)%32))
N=2
r=int32(uint32(l1-128)>>(uint(N)%32))
bA= *_i32(a,uint32(r)+uint32(_consts[25]))
P=x^bA
Q=14
s=1020
bB= *_i32(a,uint32(int32(uint32(P)>>(uint(Q)%32))&s)+uint32(_consts[26]))
R=22
bC= *_i32(a,uint32(int32(uint32(P)>>(uint(R)%32))&s)+uint32(_consts[27]))
S=6
bD= *_i32(a,uint32(int32(uint32(P)>>(uint(S)%32))&s)+uint32(_consts[28]))
T=255
bE= *_i32(a,uint32(P&T<<(uint(N)%32))+uint32(_consts[29]))
aK=bB^bC^bD^bE
bF=int32(*_u8(a,uint32(l0)+9))
aL=int32(*_u8(a,uint32(l0)+8))
aM=bF<<(uint(K)%32)|aL<<(uint(O)%32)
ap=int32(*_u8(a,uint32(l0)+11))
bG=int32(*_u8(a,uint32(l0)+10))
y=aM|(ap|bG<<(uint(B)%32))
bH= *_i32(a,uint32(r)+uint32(_consts[30]))
U=y^bH
bI= *_i32(a,uint32(int32(uint32(U)>>(uint(Q)%32))&s)+uint32(_consts[26]))
bJ= *_i32(a,uint32(int32(uint32(U)>>(uint(R)%32))&s)+uint32(_consts[27]))
bK= *_i32(a,uint32(int32(uint32(U)>>(uint(S)%32))&s)+uint32(_consts[28]))
bL= *_i32(a,uint32(U&T<<(uint(N)%32))+uint32(_consts[29]))
aN=bI^bJ^bK^bL
aO=aK^aN
bM=int32(*_u8(a,uint32(l0)+1))
aP=int32(*_u8(a,uint32(l0)))
aQ=bM<<(uint(K)%32)|aP<<(uint(O)%32)
aq=int32(*_u8(a,uint32(l0)+3))
bN=int32(*_u8(a,uint32(l0)+2))
z=aQ|(aq|bN<<(uint(B)%32))
bO= *_i32(a,uint32(r)+uint32(_consts[31]))
V=z^bO
bP= *_i32(a,uint32(int32(uint32(V)>>(uint(Q)%32))&s)+uint32(_consts[26]))
bQ= *_i32(a,uint32(int32(uint32(V)>>(uint(R)%32))&s)+uint32(_consts[27]))
bR= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&s)+uint32(_consts[28]))
bS= *_i32(a,uint32(V&T<<(uint(N)%32))+uint32(_consts[29]))
aR=bP^bQ^bR^bS
aS=aO^aR
aT= -16711936
bT=int32(*_u8(a,uint32(l0)+5))
aU=int32(*_u8(a,uint32(l0)+4))
aV=bT<<(uint(K)%32)|aU<<(uint(O)%32)
ar=int32(*_u8(a,uint32(l0)+7))
bU=int32(*_u8(a,uint32(l0)+6))
A=aV|(ar|bU<<(uint(B)%32))
bV= *_i32(a,uint32(r)+uint32(_consts[32]))
W=A^bV
bW= *_i32(a,uint32(int32(uint32(W)>>(uint(Q)%32))&s)+uint32(_consts[26]))
bX= *_i32(a,uint32(int32(uint32(W)>>(uint(R)%32))&s)+uint32(_consts[27]))
bY= *_i32(a,uint32(int32(uint32(W)>>(uint(S)%32))&s)+uint32(_consts[28]))
bZ= *_i32(a,uint32(W&T<<(uint(N)%32))+uint32(_consts[29]))
aW=bW^bX^bY^bZ^aN
as=aW^aR
aX=base.I32_rotl(aO^as,K)
aY=aS<<(uint(B)%32)&aT|int32(uint32(aS)>>(uint(B)%32))&16711935^aX
aZ=aY^as
at=aW^aK
a0=int32(uint32((at^base.I32_rotr(at,K))&aT)>>(uint(B)%32))^base.I32_rotr(at,B)
a1=aX^a0
au=aZ^a1
av=aY^a0
aw=0
b0=base.B2i32(uint32(l1)<129)
if uint32(l1)<129{goto d
}
ax= *_i32(a,uint32(l0)+20)
a2=16
a3= -16711936
X=8
a4=int32(uint32((ax^base.I32_rotr(ax,a2))&a3)>>(uint(X)%32))^base.I32_rotr(ax,X)
ay= *_i32(a,uint32(l0)+16)
a5=int32(uint32((ay^base.I32_rotr(ay,a2))&a3)>>(uint(X)%32))^base.I32_rotr(ay,X)
if uint32(l1)<193{d=au
aB=a5
e=av
aC=a4
goto c
}
az= *_i32(a,uint32(l0)+28)
a6=16
a7= -16711936
Y=8
aA= *_i32(a,uint32(l0)+24)
d=int32(uint32((aA^base.I32_rotr(aA,a6))&a7)>>(uint(Y)%32))^base.I32_rotr(aA,Y)^au
aB=a5
e=int32(uint32((az^base.I32_rotr(az,a6))&a7)>>(uint(Y)%32))^base.I32_rotr(az,Y)^av
aC=a4
c:f=31
c=1
*_i32(a,uint32(l2)+200)=d<<(uint(f)%32)|int32(uint32(e)>>(uint(c)%32))^y
g=29
h=3
*_i32(a,uint32(l2)+132)=d<<(uint(g)%32)|int32(uint32(e)>>(uint(h)%32))^A
*_i32(a,uint32(l2)+76)=d<<(uint(c)%32)|int32(uint32(e)>>(uint(f)%32))^x
i=13
j=19
*_i32(a,uint32(l2)+12)=d<<(uint(i)%32)|int32(uint32(e)>>(uint(j)%32))^x
k=aB^aZ
*_i32(a,uint32(l2)+204)=e<<(uint(f)%32)|int32(uint32(k)>>(uint(c)%32))^x
*_i32(a,uint32(l2)+136)=e<<(uint(g)%32)|int32(uint32(k)>>(uint(h)%32))^y
*_i32(a,uint32(l2)+64)=e<<(uint(c)%32)|int32(uint32(k)>>(uint(f)%32))^z
*_i32(a,uint32(l2))=e<<(uint(i)%32)|int32(uint32(k)>>(uint(j)%32))^z
l=aC^as^a1
*_i32(a,uint32(l2)+196)=l<<(uint(f)%32)|int32(uint32(d)>>(uint(c)%32))^A
*_i32(a,uint32(l2)+192)=k<<(uint(f)%32)|int32(uint32(l)>>(uint(c)%32))^z
*_i32(a,uint32(l2)+140)=k<<(uint(g)%32)|int32(uint32(l)>>(uint(h)%32))^x
*_i32(a,uint32(l2)+128)=l<<(uint(g)%32)|int32(uint32(d)>>(uint(h)%32))^z
*_i32(a,uint32(l2)+72)=l<<(uint(c)%32)|int32(uint32(d)>>(uint(f)%32))^y
*_i32(a,uint32(l2)+68)=k<<(uint(c)%32)|int32(uint32(l)>>(uint(f)%32))^A
*_i32(a,uint32(l2)+8)=l<<(uint(i)%32)|int32(uint32(d)>>(uint(j)%32))^y
*_i32(a,uint32(l2)+4)=k<<(uint(i)%32)|int32(uint32(l)>>(uint(j)%32))^A
b1= *_i32(a,uint32(r)+uint32(_consts[33]))
Z=b1^e
C=14
b=1020
b2= *_i32(a,uint32(int32(uint32(Z)>>(uint(C)%32))&b)+uint32(_consts[29]))
D=22
b3= *_i32(a,uint32(int32(uint32(Z)>>(uint(D)%32))&b)+uint32(_consts[28]))
E=6
b4= *_i32(a,uint32(int32(uint32(Z)>>(uint(E)%32))&b)+uint32(_consts[27]))
F=255
G=2
b5= *_i32(a,uint32(Z&F<<(uint(G)%32))+uint32(_consts[26]))
a8=b2^b3^b4^b5
b6= *_i32(a,uint32(r)+uint32(_consts[34]))
aa=b6^d
b7= *_i32(a,uint32(int32(uint32(aa)>>(uint(C)%32))&b)+uint32(_consts[29]))
b8= *_i32(a,uint32(int32(uint32(aa)>>(uint(D)%32))&b)+uint32(_consts[28]))
b9= *_i32(a,uint32(int32(uint32(aa)>>(uint(E)%32))&b)+uint32(_consts[27]))
ca= *_i32(a,uint32(aa&F<<(uint(G)%32))+uint32(_consts[26]))
a9=b7^b8^b9^ca
ba=a8^a9
cb= *_i32(a,uint32(r)+uint32(_consts[35]))
ab=cb^k
cc= *_i32(a,uint32(int32(uint32(ab)>>(uint(C)%32))&b)+uint32(_consts[29]))
cd= *_i32(a,uint32(int32(uint32(ab)>>(uint(D)%32))&b)+uint32(_consts[28]))
ce= *_i32(a,uint32(int32(uint32(ab)>>(uint(E)%32))&b)+uint32(_consts[27]))
cf= *_i32(a,uint32(ab&F<<(uint(G)%32))+uint32(_consts[26]))
bb=cc^cd^ce^cf
aD=ba^bb
ac=16
ad= -16711936
H=8
cg= *_i32(a,uint32(r)+uint32(_consts[36]))
ae=cg^l
ch= *_i32(a,uint32(int32(uint32(ae)>>(uint(C)%32))&b)+uint32(_consts[29]))
ci= *_i32(a,uint32(int32(uint32(ae)>>(uint(D)%32))&b)+uint32(_consts[28]))
cj= *_i32(a,uint32(int32(uint32(ae)>>(uint(E)%32))&b)+uint32(_consts[27]))
ck= *_i32(a,uint32(ae&F<<(uint(G)%32))+uint32(_consts[26]))
bc=ch^ci^cj^ck^a9
bd=bc^bb
be=ba^bd
bf=int32(uint32((aD^base.I32_rotr(aD,ac))&ad)>>(uint(H)%32))^base.I32_rotr(aD,H)^be
bg=base.I32_rotl(bd,ac)
bh=bf^bg
n=bh^z
bi=a8^bc
bj=16711935
bk=bi<<(uint(H)%32)&ad|int32(uint32(bi)>>(uint(H)%32))&bj
bl=bk^be
o=bl^(bg^A)
*_i32(a,uint32(l2)+156)=n<<(uint(g)%32)|int32(uint32(o)>>(uint(h)%32))^e
p=bf^x^bk
*_i32(a,uint32(l2)+152)=p<<(uint(g)%32)|int32(uint32(n)>>(uint(h)%32))^d
*_i32(a,uint32(l2)+84)=n<<(uint(c)%32)|int32(uint32(o)>>(uint(f)%32))^l
*_i32(a,uint32(l2)+80)=p<<(uint(c)%32)|int32(uint32(n)>>(uint(f)%32))^k
*_i32(a,uint32(l2)+20)=n<<(uint(i)%32)|int32(uint32(o)>>(uint(j)%32))^l
*_i32(a,uint32(l2)+16)=p<<(uint(i)%32)|int32(uint32(n)>>(uint(j)%32))^k
q=y^bh^bl
*_i32(a,uint32(l2)+148)=q<<(uint(g)%32)|int32(uint32(p)>>(uint(h)%32))^l
*_i32(a,uint32(l2)+144)=o<<(uint(g)%32)|int32(uint32(q)>>(uint(h)%32))^k
*_i32(a,uint32(l2)+92)=q<<(uint(c)%32)|int32(uint32(p)>>(uint(f)%32))^e
*_i32(a,uint32(l2)+88)=o<<(uint(c)%32)|int32(uint32(q)>>(uint(f)%32))^d
*_i32(a,uint32(l2)+28)=q<<(uint(i)%32)|int32(uint32(p)>>(uint(j)%32))^e
*_i32(a,uint32(l2)+24)=o<<(uint(i)%32)|int32(uint32(q)>>(uint(j)%32))^d
cl= *_i32(a,uint32(r)+uint32(_consts[37]))
af=p^cl
cm= *_i32(a,uint32(int32(uint32(af)>>(uint(C)%32))&b)+uint32(_consts[26]))
cn= *_i32(a,uint32(int32(uint32(af)>>(uint(D)%32))&b)+uint32(_consts[27]))
co= *_i32(a,uint32(int32(uint32(af)>>(uint(E)%32))&b)+uint32(_consts[28]))
cp= *_i32(a,uint32(af&F<<(uint(G)%32))+uint32(_consts[29]))
bm=cm^cn^co^cp
cq= *_i32(a,uint32(r)+uint32(_consts[38]))
ag=q^cq
cr= *_i32(a,uint32(int32(uint32(ag)>>(uint(C)%32))&b)+uint32(_consts[26]))
cs= *_i32(a,uint32(int32(uint32(ag)>>(uint(D)%32))&b)+uint32(_consts[27]))
ct= *_i32(a,uint32(int32(uint32(ag)>>(uint(E)%32))&b)+uint32(_consts[28]))
cu= *_i32(a,uint32(ag&F<<(uint(G)%32))+uint32(_consts[29]))
bn=cr^cs^ct^cu
bo=bm^bn
cv= *_i32(a,uint32(r)+uint32(_consts[39]))
ah=n^cv
cw= *_i32(a,uint32(int32(uint32(ah)>>(uint(C)%32))&b)+uint32(_consts[26]))
cx= *_i32(a,uint32(int32(uint32(ah)>>(uint(D)%32))&b)+uint32(_consts[27]))
cy= *_i32(a,uint32(int32(uint32(ah)>>(uint(E)%32))&b)+uint32(_consts[28]))
cz= *_i32(a,uint32(ah&F<<(uint(G)%32))+uint32(_consts[29]))
bp=cw^cx^cy^cz
bq=bo^bp
cA= *_i32(a,uint32(r)+uint32(_consts[40]))
ai=o^cA
cB= *_i32(a,uint32(int32(uint32(ai)>>(uint(C)%32))&b)+uint32(_consts[26]))
cC= *_i32(a,uint32(int32(uint32(ai)>>(uint(D)%32))&b)+uint32(_consts[27]))
cD= *_i32(a,uint32(int32(uint32(ai)>>(uint(E)%32))&b)+uint32(_consts[28]))
cE= *_i32(a,uint32(ai&F<<(uint(G)%32))+uint32(_consts[29]))
br=cB^cC^cD^cE^bn
aE=br^bp
bs=base.I32_rotl(bo^aE,ac)
bt=bq<<(uint(H)%32)&ad|int32(uint32(bq)>>(uint(H)%32))&bj^bs
bu=bt^aE
t=bu^k
*_i32(a,uint32(l2)+176)=t^(ar<<(uint(g)%32)|int32(uint32(y)>>(uint(h)%32)))
aj=7
*_i32(a,uint32(l2)+112)=t^(x<<(uint(c)%32)|int32(uint32(aP)>>(uint(aj)%32)))
*_i32(a,uint32(l2)+48)=t^(x<<(uint(i)%32)|int32(uint32(aQ)>>(uint(j)%32)))
aF=bm^br
bv=int32(uint32((aF^base.I32_rotr(aF,ac))&ad)>>(uint(H)%32))^base.I32_rotr(aF,H)
u=bt^(bv^e)
*_i32(a,uint32(l2)+188)=u^(aq<<(uint(g)%32)|int32(uint32(A)>>(uint(h)%32)))
bw=bv^bs
v=bw^(l^aE)
*_i32(a,uint32(l2)+180)=v^(ap<<(uint(g)%32)|int32(uint32(x)>>(uint(h)%32)))
*_i32(a,uint32(l2)+124)=u^(y<<(uint(c)%32)|int32(uint32(aI)>>(uint(aj)%32)))
*_i32(a,uint32(l2)+116)=v^(z<<(uint(c)%32)|int32(uint32(aU)>>(uint(aj)%32)))
*_i32(a,uint32(l2)+60)=u^(y<<(uint(i)%32)|int32(uint32(aJ)>>(uint(j)%32)))
*_i32(a,uint32(l2)+52)=v^(z<<(uint(i)%32)|int32(uint32(aV)>>(uint(j)%32)))
w=d^bw^bu
*_i32(a,uint32(l2)+184)=w^(ao<<(uint(g)%32)|int32(uint32(z)>>(uint(h)%32)))
*_i32(a,uint32(l2)+120)=w^(A<<(uint(c)%32)|int32(uint32(aL)>>(uint(aj)%32)))
*_i32(a,uint32(l2)+56)=w^(A<<(uint(i)%32)|int32(uint32(aM)>>(uint(j)%32)))
*_i32(a,uint32(l2)+172)=t<<(uint(g)%32)|int32(uint32(v)>>(uint(h)%32))^p
*_i32(a,uint32(l2)+168)=u<<(uint(g)%32)|int32(uint32(t)>>(uint(h)%32))^q
*_i32(a,uint32(l2)+100)=t<<(uint(c)%32)|int32(uint32(v)>>(uint(f)%32))^o
*_i32(a,uint32(l2)+96)=u<<(uint(c)%32)|int32(uint32(t)>>(uint(f)%32))^n
*_i32(a,uint32(l2)+36)=t<<(uint(i)%32)|int32(uint32(v)>>(uint(j)%32))^o
*_i32(a,uint32(l2)+32)=u<<(uint(i)%32)|int32(uint32(t)>>(uint(j)%32))^n
*_i32(a,uint32(l2)+164)=w<<(uint(g)%32)|int32(uint32(u)>>(uint(h)%32))^o
*_i32(a,uint32(l2)+160)=v<<(uint(g)%32)|int32(uint32(w)>>(uint(h)%32))^n
*_i32(a,uint32(l2)+108)=w<<(uint(c)%32)|int32(uint32(u)>>(uint(f)%32))^p
*_i32(a,uint32(l2)+104)=v<<(uint(c)%32)|int32(uint32(w)>>(uint(f)%32))^q
*_i32(a,uint32(l2)+44)=w<<(uint(i)%32)|int32(uint32(u)>>(uint(j)%32))^p
*_i32(a,uint32(l2)+40)=v<<(uint(i)%32)|int32(uint32(w)>>(uint(j)%32))^q
if uint32(l1)<129{L=aw
goto a
}
I=31
J=1
*_i32(a,uint32(l2)+236)=u<<(uint(I)%32)|int32(uint32(t)>>(uint(J)%32))^p
*_i32(a,uint32(l2)+232)=w<<(uint(I)%32)|int32(uint32(u)>>(uint(J)%32))^q
*_i32(a,uint32(l2)+228)=v<<(uint(I)%32)|int32(uint32(w)>>(uint(J)%32))^o
*_i32(a,uint32(l2)+224)=t<<(uint(I)%32)|int32(uint32(v)>>(uint(J)%32))^n
*_i32(a,uint32(l2)+220)=p<<(uint(I)%32)|int32(uint32(n)>>(uint(J)%32))^e
*_i32(a,uint32(l2)+216)=q<<(uint(I)%32)|int32(uint32(p)>>(uint(J)%32))^d
*_i32(a,uint32(l2)+212)=o<<(uint(I)%32)|int32(uint32(q)>>(uint(J)%32))^l
*_i32(a,uint32(l2)+208)=n<<(uint(I)%32)|int32(uint32(o)>>(uint(J)%32))^k
if uint32(l1)<193{L=aw
goto a
}
ak=19
al=13
*_i32(a,uint32(l2)+268)=e<<(uint(ak)%32)|int32(uint32(k)>>(uint(al)%32))^x
*_i32(a,uint32(l2)+264)=d<<(uint(ak)%32)|int32(uint32(e)>>(uint(al)%32))^y
*_i32(a,uint32(l2)+260)=l<<(uint(ak)%32)|int32(uint32(d)>>(uint(al)%32))^A
*_i32(a,uint32(l2)+256)=k<<(uint(ak)%32)|int32(uint32(l)>>(uint(al)%32))^z
am=31
an=1
*_i32(a,uint32(l2)+252)=u^(ao<<(uint(am)%32)|int32(uint32(z)>>(uint(an)%32)))
*_i32(a,uint32(l2)+248)=w^(ap<<(uint(am)%32)|int32(uint32(x)>>(uint(an)%32)))
*_i32(a,uint32(l2)+244)=v^(ar<<(uint(am)%32)|int32(uint32(y)>>(uint(an)%32)))
*_i32(a,uint32(l2)+240)=t^(aq<<(uint(am)%32)|int32(uint32(A)>>(uint(an)%32)))
L=aw
a:return L
d:d=au
aB=0
e=av
aC=aG
goto c
}
func Fn20445(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aY,aZ,a0,aw,g,y,e,z,a1,ax,ay,a2,az,aA,aP,a3 int32
var A,c,a4,f,a5,a6,a7,o,d,k,l,aB,B,a8,a9,ba int32
var bb,p,aC,aQ,C,bc,bd,be,bf,q,D,bg,bh,E,bi,bj int32
var bk,bl,r,F,bm,G,h,b,bn,i,bo,j,bp,bq,aD,H int32
var br,bs,bt,bu,aE,aR,bv,bw,I,bx,by,bz,bA,J,K,bB int32
var bC,bD,bE,L,bF,bG,N,bH,bI,bJ,bK,aF,bL,O,bM,bN int32
var bO,bP,aG,aS,P,bQ,bR,bS,bT,Q,bU,bV,R,bW,bX,bY int32
var bZ,S,b0,T,b1,b2,b3,b4,aH,U,b5,b6,b7,b8,aI,aT int32
var b9,ca,V,cb,cc,cd,ce,W,X,cf,cg,ch,ci,Y,cj,ck int32
var Z,cl,cm,cn,co,aJ,cp,aa,cq,cr,cs,ct,aK,aU,ab,cu int32
var cv,cw,cx,ac,cy,cz,ad,cA,cB,cC,cD,ae,cE,af,cF,cG int32
var cH,cI,aL,ag,cJ,cK,cL,cM,aM,aV,cN,cO,ah,cP,cQ,cR int32
var cS,ai,aj,cT,cU,cV,cW,ak,cX,cY,al,cZ,c0,c1,c2,aN int32
var c3,am,c4,c5,c6,c7,aO,aW,an,c8,c9,da,db,ao,dc,dd int32
var ap,de,df,dg,dh,aq,ar,di,dj,dk,dl,s,n,dm,dn,do int32
var as,dp,dq,dr,ds,t,u,dt,du,dv,aX,at,dw,dx,dy,dz int32
var v,w,dA,dB,dC,au,dD,dE,dF,dG,x,av,dH,dI,dJ int32
aY= *_i32(a,uint32(l2)+124)
aZ= *_i32(a,uint32(l2)+120)
a0= *_i32(a,uint32(l2)+116)
aw= *_i32(a,uint32(l0)+12)
g=16
y= -16711936
e=8
z=int32(uint32((aw^base.I32_rotr(aw,g))&y)>>(uint(e)%32))^base.I32_rotr(aw,e)
a1= *_i32(a,uint32(l2)+8)
ax= *_i32(a,uint32(l0)+8)
ay=int32(uint32((ax^base.I32_rotr(ax,g))&y)>>(uint(e)%32))^base.I32_rotr(ax,e)
a2= *_i32(a,uint32(l2)+4)
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(l0)+4)
aP=int32(uint32((aA^base.I32_rotr(aA,g))&y)>>(uint(e)%32))^base.I32_rotr(aA,e)
a3= *_i32(a,uint32(l2))
A=aP^(ay^a3^z)
c=255
a4=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[41])))
f=24
a5=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(f)%32)))+uint32(_consts[41])))
a6=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(e)%32))&c)+uint32(_consts[41])))
a7=int32(*_u8(a,uint32(A&c)+uint32(_consts[41])))
o=a4<<(uint(g)%32)|a5<<(uint(f)%32)|a6<<(uint(e)%32)|a7
d=2
k=10
l=18
aB=int32(uint32((az^base.I32_rotr(az,g))&y)>>(uint(e)%32))^base.I32_rotr(az,e)^base.I32_rotl(o,d)^base.I32_rotl(o,k)^base.I32_rotl(o,l)^base.I32_rotl(o,f)^o
B=ay^a2^z^aB
a8=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[41])))
a9=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(f)%32)))+uint32(_consts[41])))
ba=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(e)%32))&c)+uint32(_consts[41])))
bb=int32(*_u8(a,uint32(B&c)+uint32(_consts[41])))
p=a8<<(uint(g)%32)|a9<<(uint(f)%32)|ba<<(uint(e)%32)|bb
aC=base.I32_rotl(p,d)^base.I32_rotl(p,k)^base.I32_rotl(p,l)^base.I32_rotl(p,f)^aP^p
aQ=aC^aB
C=z^a1^aQ
bc=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[41])))
bd=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(f)%32)))+uint32(_consts[41])))
be=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(e)%32))&c)+uint32(_consts[41])))
bf=int32(*_u8(a,uint32(C&c)+uint32(_consts[41])))
q=bc<<(uint(g)%32)|bd<<(uint(f)%32)|be<<(uint(e)%32)|bf
D=base.I32_rotl(q,d)^base.I32_rotl(q,k)^base.I32_rotl(q,l)^base.I32_rotl(q,f)^ay^q
bg= *_i32(a,uint32(l2)+20)
bh= *_i32(a,uint32(l2)+12)
E=aQ^bh^D
bi=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[41])))
bj=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(f)%32)))+uint32(_consts[41])))
bk=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(e)%32))&c)+uint32(_consts[41])))
bl=int32(*_u8(a,uint32(E&c)+uint32(_consts[41])))
r=bi<<(uint(g)%32)|bj<<(uint(f)%32)|bk<<(uint(e)%32)|bl
F=base.I32_rotl(r,d)^base.I32_rotl(r,k)^base.I32_rotl(r,l)^base.I32_rotl(r,f)^z^r
bm= *_i32(a,uint32(l2)+16)
G=D^bm^F^aC
h=22
b=1020
bn= *_i32(a,uint32(int32(uint32(G)>>(uint(h)%32))&b)+uint32(_consts[42]))
i=14
bo= *_i32(a,uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[43]))
j=6
bp= *_i32(a,uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[44]))
bq= *_i32(a,uint32(G&c<<(uint(d)%32))+uint32(_consts[45]))
aD=bn^bo^bp^bq^aB
H=D^bg^F^aD
br= *_i32(a,uint32(int32(uint32(H)>>(uint(h)%32))&b)+uint32(_consts[42]))
bs= *_i32(a,uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[43]))
bt= *_i32(a,uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[44]))
bu= *_i32(a,uint32(H&c<<(uint(d)%32))+uint32(_consts[45]))
aE=br^bs^bt^bu^aC
aR=aE^aD
bv= *_i32(a,uint32(l2)+28)
bw= *_i32(a,uint32(l2)+24)
I=bw^F^aR
bx= *_i32(a,uint32(int32(uint32(I)>>(uint(h)%32))&b)+uint32(_consts[42]))
by= *_i32(a,uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[43]))
bz= *_i32(a,uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[44]))
bA= *_i32(a,uint32(I&c<<(uint(d)%32))+uint32(_consts[45]))
J=bx^by^bz^bA^D
K=aR^bv^J
bB= *_i32(a,uint32(int32(uint32(K)>>(uint(h)%32))&b)+uint32(_consts[42]))
bC= *_i32(a,uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[43]))
bD= *_i32(a,uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[44]))
bE= *_i32(a,uint32(K&c<<(uint(d)%32))+uint32(_consts[45]))
L=bB^bC^bD^bE^F
bF= *_i32(a,uint32(l2)+40)
bG= *_i32(a,uint32(l2)+32)
N=J^bG^L^aE
bH= *_i32(a,uint32(int32(uint32(N)>>(uint(h)%32))&b)+uint32(_consts[42]))
bI= *_i32(a,uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[43]))
bJ= *_i32(a,uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[44]))
bK= *_i32(a,uint32(N&c<<(uint(d)%32))+uint32(_consts[45]))
aF=bH^bI^bJ^bK^aD
bL= *_i32(a,uint32(l2)+36)
O=aF^(J^bL^L)
bM= *_i32(a,uint32(int32(uint32(O)>>(uint(h)%32))&b)+uint32(_consts[42]))
bN= *_i32(a,uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[43]))
bO= *_i32(a,uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[44]))
bP= *_i32(a,uint32(O&c<<(uint(d)%32))+uint32(_consts[45]))
aG=bM^bN^bO^bP^aE
aS=aG^aF
P=L^bF^aS
bQ= *_i32(a,uint32(int32(uint32(P)>>(uint(h)%32))&b)+uint32(_consts[42]))
bR= *_i32(a,uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[43]))
bS= *_i32(a,uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[44]))
bT= *_i32(a,uint32(P&c<<(uint(d)%32))+uint32(_consts[45]))
Q=bQ^bR^bS^bT^J
bU= *_i32(a,uint32(l2)+52)
bV= *_i32(a,uint32(l2)+44)
R=bV^aS^Q
bW= *_i32(a,uint32(int32(uint32(R)>>(uint(h)%32))&b)+uint32(_consts[42]))
bX= *_i32(a,uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[43]))
bY= *_i32(a,uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[44]))
bZ= *_i32(a,uint32(R&c<<(uint(d)%32))+uint32(_consts[45]))
S=bW^bX^bY^bZ^L
b0= *_i32(a,uint32(l2)+48)
T=Q^b0^S^aG
b1= *_i32(a,uint32(int32(uint32(T)>>(uint(h)%32))&b)+uint32(_consts[42]))
b2= *_i32(a,uint32(int32(uint32(T)>>(uint(i)%32))&b)+uint32(_consts[43]))
b3= *_i32(a,uint32(int32(uint32(T)>>(uint(j)%32))&b)+uint32(_consts[44]))
b4= *_i32(a,uint32(T&c<<(uint(d)%32))+uint32(_consts[45]))
aH=b1^b2^b3^b4^aF
U=Q^bU^S^aH
b5= *_i32(a,uint32(int32(uint32(U)>>(uint(h)%32))&b)+uint32(_consts[42]))
b6= *_i32(a,uint32(int32(uint32(U)>>(uint(i)%32))&b)+uint32(_consts[43]))
b7= *_i32(a,uint32(int32(uint32(U)>>(uint(j)%32))&b)+uint32(_consts[44]))
b8= *_i32(a,uint32(U&c<<(uint(d)%32))+uint32(_consts[45]))
aI=b5^b6^b7^b8^aG
aT=aI^aH
b9= *_i32(a,uint32(l2)+60)
ca= *_i32(a,uint32(l2)+56)
V=ca^S^aT
cb= *_i32(a,uint32(int32(uint32(V)>>(uint(h)%32))&b)+uint32(_consts[42]))
cc= *_i32(a,uint32(int32(uint32(V)>>(uint(i)%32))&b)+uint32(_consts[43]))
cd= *_i32(a,uint32(int32(uint32(V)>>(uint(j)%32))&b)+uint32(_consts[44]))
ce= *_i32(a,uint32(V&c<<(uint(d)%32))+uint32(_consts[45]))
W=cb^cc^cd^ce^Q
X=aT^b9^W
cf= *_i32(a,uint32(int32(uint32(X)>>(uint(h)%32))&b)+uint32(_consts[42]))
cg= *_i32(a,uint32(int32(uint32(X)>>(uint(i)%32))&b)+uint32(_consts[43]))
ch= *_i32(a,uint32(int32(uint32(X)>>(uint(j)%32))&b)+uint32(_consts[44]))
ci= *_i32(a,uint32(X&c<<(uint(d)%32))+uint32(_consts[45]))
Y=cf^cg^ch^ci^S
cj= *_i32(a,uint32(l2)+72)
ck= *_i32(a,uint32(l2)+64)
Z=W^ck^Y^aI
cl= *_i32(a,uint32(int32(uint32(Z)>>(uint(h)%32))&b)+uint32(_consts[42]))
cm= *_i32(a,uint32(int32(uint32(Z)>>(uint(i)%32))&b)+uint32(_consts[43]))
cn= *_i32(a,uint32(int32(uint32(Z)>>(uint(j)%32))&b)+uint32(_consts[44]))
co= *_i32(a,uint32(Z&c<<(uint(d)%32))+uint32(_consts[45]))
aJ=cl^cm^cn^co^aH
cp= *_i32(a,uint32(l2)+68)
aa=aJ^(W^cp^Y)
cq= *_i32(a,uint32(int32(uint32(aa)>>(uint(h)%32))&b)+uint32(_consts[42]))
cr= *_i32(a,uint32(int32(uint32(aa)>>(uint(i)%32))&b)+uint32(_consts[43]))
cs= *_i32(a,uint32(int32(uint32(aa)>>(uint(j)%32))&b)+uint32(_consts[44]))
ct= *_i32(a,uint32(aa&c<<(uint(d)%32))+uint32(_consts[45]))
aK=cq^cr^cs^ct^aI
aU=aK^aJ
ab=Y^cj^aU
cu= *_i32(a,uint32(int32(uint32(ab)>>(uint(h)%32))&b)+uint32(_consts[42]))
cv= *_i32(a,uint32(int32(uint32(ab)>>(uint(i)%32))&b)+uint32(_consts[43]))
cw= *_i32(a,uint32(int32(uint32(ab)>>(uint(j)%32))&b)+uint32(_consts[44]))
cx= *_i32(a,uint32(ab&c<<(uint(d)%32))+uint32(_consts[45]))
ac=cu^cv^cw^cx^W
cy= *_i32(a,uint32(l2)+84)
cz= *_i32(a,uint32(l2)+76)
ad=cz^aU^ac
cA= *_i32(a,uint32(int32(uint32(ad)>>(uint(h)%32))&b)+uint32(_consts[42]))
cB= *_i32(a,uint32(int32(uint32(ad)>>(uint(i)%32))&b)+uint32(_consts[43]))
cC= *_i32(a,uint32(int32(uint32(ad)>>(uint(j)%32))&b)+uint32(_consts[44]))
cD= *_i32(a,uint32(ad&c<<(uint(d)%32))+uint32(_consts[45]))
ae=cA^cB^cC^cD^Y
cE= *_i32(a,uint32(l2)+80)
af=ac^cE^ae^aK
cF= *_i32(a,uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[42]))
cG= *_i32(a,uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[43]))
cH= *_i32(a,uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[44]))
cI= *_i32(a,uint32(af&c<<(uint(d)%32))+uint32(_consts[45]))
aL=cF^cG^cH^cI^aJ
ag=ac^cy^ae^aL
cJ= *_i32(a,uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[42]))
cK= *_i32(a,uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[43]))
cL= *_i32(a,uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[44]))
cM= *_i32(a,uint32(ag&c<<(uint(d)%32))+uint32(_consts[45]))
aM=cJ^cK^cL^cM^aK
aV=aM^aL
cN= *_i32(a,uint32(l2)+92)
cO= *_i32(a,uint32(l2)+88)
ah=cO^ae^aV
cP= *_i32(a,uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[42]))
cQ= *_i32(a,uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[43]))
cR= *_i32(a,uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[44]))
cS= *_i32(a,uint32(ah&c<<(uint(d)%32))+uint32(_consts[45]))
ai=cP^cQ^cR^cS^ac
aj=aV^cN^ai
cT= *_i32(a,uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[42]))
cU= *_i32(a,uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[43]))
cV= *_i32(a,uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[44]))
cW= *_i32(a,uint32(aj&c<<(uint(d)%32))+uint32(_consts[45]))
ak=cT^cU^cV^cW^ae
cX= *_i32(a,uint32(l2)+104)
cY= *_i32(a,uint32(l2)+96)
al=ai^cY^ak^aM
cZ= *_i32(a,uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[42]))
c0= *_i32(a,uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[43]))
c1= *_i32(a,uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[44]))
c2= *_i32(a,uint32(al&c<<(uint(d)%32))+uint32(_consts[45]))
aN=cZ^c0^c1^c2^aL
c3= *_i32(a,uint32(l2)+100)
am=aN^(ai^c3^ak)
c4= *_i32(a,uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[42]))
c5= *_i32(a,uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[43]))
c6= *_i32(a,uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[44]))
c7= *_i32(a,uint32(am&c<<(uint(d)%32))+uint32(_consts[45]))
aO=c4^c5^c6^c7^aM
aW=aO^aN
an=ak^cX^aW
c8= *_i32(a,uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[42]))
c9= *_i32(a,uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[43]))
da= *_i32(a,uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[44]))
db= *_i32(a,uint32(an&c<<(uint(d)%32))+uint32(_consts[45]))
ao=c8^c9^da^db^ai
dc= *_i32(a,uint32(l2)+112)
dd= *_i32(a,uint32(l2)+108)
ap=dd^aW^ao
de= *_i32(a,uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[42]))
df= *_i32(a,uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[43]))
dg= *_i32(a,uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[44]))
dh= *_i32(a,uint32(ap&c<<(uint(d)%32))+uint32(_consts[45]))
aq=de^df^dg^dh^ak
ar=ao^dc^aq^aO
di=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[41])))
dj=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(f)%32)))+uint32(_consts[41])))
dk=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(e)%32))&c)+uint32(_consts[41])))
dl=int32(*_u8(a,uint32(ar&c)+uint32(_consts[41])))
s=di<<(uint(g)%32)|dj<<(uint(f)%32)|dk<<(uint(e)%32)|dl
n=base.I32_rotl(s,d)^base.I32_rotl(s,k)^base.I32_rotl(s,l)^base.I32_rotl(s,f)^aN^s
*_u8(a,uint32(l1)+15)=uint8(n)
dm=int32(uint32(n)>>(uint(e)%32))
*_u8(a,uint32(l1)+14)=uint8(dm)
dn=int32(uint32(n)>>(uint(g)%32))
*_u8(a,uint32(l1)+13)=uint8(dn)
do=int32(uint32(n)>>(uint(f)%32))
*_u8(a,uint32(l1)+12)=uint8(do)
as=ao^a0^aq^n
dp=int32(*_u8(a,uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[41])))
dq=int32(*_u8(a,uint32(int32(uint32(as)>>(uint(f)%32)))+uint32(_consts[41])))
dr=int32(*_u8(a,uint32(int32(uint32(as)>>(uint(e)%32))&c)+uint32(_consts[41])))
ds=int32(*_u8(a,uint32(as&c)+uint32(_consts[41])))
t=dp<<(uint(g)%32)|dq<<(uint(f)%32)|dr<<(uint(e)%32)|ds
u=base.I32_rotl(t,d)^base.I32_rotl(t,k)^base.I32_rotl(t,l)^base.I32_rotl(t,f)^aO^t
*_u8(a,uint32(l1)+11)=uint8(u)
dt=int32(uint32(u)>>(uint(e)%32))
*_u8(a,uint32(l1)+10)=uint8(dt)
du=int32(uint32(u)>>(uint(g)%32))
*_u8(a,uint32(l1)+9)=uint8(du)
dv=int32(uint32(u)>>(uint(f)%32))
*_u8(a,uint32(l1)+8)=uint8(dv)
aX=u^n
at=aX^(aq^aZ)
dw=int32(*_u8(a,uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[41])))
dx=int32(*_u8(a,uint32(int32(uint32(at)>>(uint(f)%32)))+uint32(_consts[41])))
dy=int32(*_u8(a,uint32(int32(uint32(at)>>(uint(e)%32))&c)+uint32(_consts[41])))
dz=int32(*_u8(a,uint32(at&c)+uint32(_consts[41])))
v=dw<<(uint(g)%32)|dx<<(uint(f)%32)|dy<<(uint(e)%32)|dz
w=base.I32_rotl(v,d)^base.I32_rotl(v,k)^base.I32_rotl(v,l)^base.I32_rotl(v,f)^ao^v
*_u8(a,uint32(l1)+7)=uint8(w)
dA=int32(uint32(w)>>(uint(e)%32))
*_u8(a,uint32(l1)+6)=uint8(dA)
dB=int32(uint32(w)>>(uint(g)%32))
*_u8(a,uint32(l1)+5)=uint8(dB)
dC=int32(uint32(w)>>(uint(f)%32))
*_u8(a,uint32(l1)+4)=uint8(dC)
au=aX^aY^w
dD=int32(*_u8(a,uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[41])))
dE=int32(*_u8(a,uint32(int32(uint32(au)>>(uint(f)%32)))+uint32(_consts[41])))
dF=int32(*_u8(a,uint32(int32(uint32(au)>>(uint(e)%32))&c)+uint32(_consts[41])))
dG=int32(*_u8(a,uint32(au&c)+uint32(_consts[41])))
x=dD<<(uint(g)%32)|dE<<(uint(f)%32)|dF<<(uint(e)%32)|dG
av=base.I32_rotl(x,d)^base.I32_rotl(x,k)^base.I32_rotl(x,l)^base.I32_rotl(x,f)^aq^x
*_u8(a,uint32(l1)+3)=uint8(av)
dH=int32(uint32(av)>>(uint(e)%32))
*_u8(a,uint32(l1)+2)=uint8(dH)
dI=int32(uint32(av)>>(uint(g)%32))
*_u8(a,uint32(l1)+1)=uint8(dI)
dJ=int32(uint32(av)>>(uint(f)%32))
*_u8(a,uint32(l1))=uint8(dJ)
return
}
func Fn20446(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aY,aZ,a0,aw,g,y,e,z,a1,ax,ay,a2,az,aA,aP,a3 int32
var A,c,a4,f,a5,a6,a7,o,d,k,l,aB,B,a8,a9,ba int32
var bb,p,aC,aQ,C,bc,bd,be,bf,q,D,bg,bh,E,bi,bj int32
var bk,bl,r,F,bm,G,h,b,bn,i,bo,j,bp,bq,aD,H int32
var br,bs,bt,bu,aE,aR,bv,bw,I,bx,by,bz,bA,J,K,bB int32
var bC,bD,bE,L,bF,bG,N,bH,bI,bJ,bK,aF,bL,O,bM,bN int32
var bO,bP,aG,aS,P,bQ,bR,bS,bT,Q,bU,bV,R,bW,bX,bY int32
var bZ,S,b0,T,b1,b2,b3,b4,aH,U,b5,b6,b7,b8,aI,aT int32
var b9,ca,V,cb,cc,cd,ce,W,X,cf,cg,ch,ci,Y,cj,ck int32
var Z,cl,cm,cn,co,aJ,cp,aa,cq,cr,cs,ct,aK,aU,ab,cu int32
var cv,cw,cx,ac,cy,cz,ad,cA,cB,cC,cD,ae,cE,af,cF,cG int32
var cH,cI,aL,ag,cJ,cK,cL,cM,aM,aV,cN,cO,ah,cP,cQ,cR int32
var cS,ai,aj,cT,cU,cV,cW,ak,cX,cY,al,cZ,c0,c1,c2,aN int32
var c3,am,c4,c5,c6,c7,aO,aW,an,c8,c9,da,db,ao,dc,dd int32
var ap,de,df,dg,dh,aq,ar,di,dj,dk,dl,s,n,dm,dn,do int32
var as,dp,dq,dr,ds,t,u,dt,du,dv,aX,at,dw,dx,dy,dz int32
var v,w,dA,dB,dC,au,dD,dE,dF,dG,x,av,dH,dI,dJ int32
aY= *_i32(a,uint32(l2))
aZ= *_i32(a,uint32(l2)+4)
a0= *_i32(a,uint32(l2)+8)
aw= *_i32(a,uint32(l0)+12)
g=16
y= -16711936
e=8
z=int32(uint32((aw^base.I32_rotr(aw,g))&y)>>(uint(e)%32))^base.I32_rotr(aw,e)
a1= *_i32(a,uint32(l2)+116)
ax= *_i32(a,uint32(l0)+8)
ay=int32(uint32((ax^base.I32_rotr(ax,g))&y)>>(uint(e)%32))^base.I32_rotr(ax,e)
a2= *_i32(a,uint32(l2)+120)
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(l0)+4)
aP=int32(uint32((aA^base.I32_rotr(aA,g))&y)>>(uint(e)%32))^base.I32_rotr(aA,e)
a3= *_i32(a,uint32(l2)+124)
A=aP^(ay^a3^z)
c=255
a4=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(g)%32))&c)+uint32(_consts[41])))
f=24
a5=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(f)%32)))+uint32(_consts[41])))
a6=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(e)%32))&c)+uint32(_consts[41])))
a7=int32(*_u8(a,uint32(A&c)+uint32(_consts[41])))
o=a4<<(uint(g)%32)|a5<<(uint(f)%32)|a6<<(uint(e)%32)|a7
d=2
k=10
l=18
aB=int32(uint32((az^base.I32_rotr(az,g))&y)>>(uint(e)%32))^base.I32_rotr(az,e)^base.I32_rotl(o,d)^base.I32_rotl(o,k)^base.I32_rotl(o,l)^base.I32_rotl(o,f)^o
B=ay^a2^z^aB
a8=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(g)%32))&c)+uint32(_consts[41])))
a9=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(f)%32)))+uint32(_consts[41])))
ba=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(e)%32))&c)+uint32(_consts[41])))
bb=int32(*_u8(a,uint32(B&c)+uint32(_consts[41])))
p=a8<<(uint(g)%32)|a9<<(uint(f)%32)|ba<<(uint(e)%32)|bb
aC=base.I32_rotl(p,d)^base.I32_rotl(p,k)^base.I32_rotl(p,l)^base.I32_rotl(p,f)^aP^p
aQ=aC^aB
C=z^a1^aQ
bc=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(g)%32))&c)+uint32(_consts[41])))
bd=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(f)%32)))+uint32(_consts[41])))
be=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(e)%32))&c)+uint32(_consts[41])))
bf=int32(*_u8(a,uint32(C&c)+uint32(_consts[41])))
q=bc<<(uint(g)%32)|bd<<(uint(f)%32)|be<<(uint(e)%32)|bf
D=base.I32_rotl(q,d)^base.I32_rotl(q,k)^base.I32_rotl(q,l)^base.I32_rotl(q,f)^ay^q
bg= *_i32(a,uint32(l2)+104)
bh= *_i32(a,uint32(l2)+112)
E=aQ^bh^D
bi=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(g)%32))&c)+uint32(_consts[41])))
bj=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(f)%32)))+uint32(_consts[41])))
bk=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(e)%32))&c)+uint32(_consts[41])))
bl=int32(*_u8(a,uint32(E&c)+uint32(_consts[41])))
r=bi<<(uint(g)%32)|bj<<(uint(f)%32)|bk<<(uint(e)%32)|bl
F=base.I32_rotl(r,d)^base.I32_rotl(r,k)^base.I32_rotl(r,l)^base.I32_rotl(r,f)^z^r
bm= *_i32(a,uint32(l2)+108)
G=D^bm^F^aC
h=22
b=1020
bn= *_i32(a,uint32(int32(uint32(G)>>(uint(h)%32))&b)+uint32(_consts[42]))
i=14
bo= *_i32(a,uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[43]))
j=6
bp= *_i32(a,uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[44]))
bq= *_i32(a,uint32(G&c<<(uint(d)%32))+uint32(_consts[45]))
aD=bn^bo^bp^bq^aB
H=D^bg^F^aD
br= *_i32(a,uint32(int32(uint32(H)>>(uint(h)%32))&b)+uint32(_consts[42]))
bs= *_i32(a,uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[43]))
bt= *_i32(a,uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[44]))
bu= *_i32(a,uint32(H&c<<(uint(d)%32))+uint32(_consts[45]))
aE=br^bs^bt^bu^aC
aR=aE^aD
bv= *_i32(a,uint32(l2)+96)
bw= *_i32(a,uint32(l2)+100)
I=bw^F^aR
bx= *_i32(a,uint32(int32(uint32(I)>>(uint(h)%32))&b)+uint32(_consts[42]))
by= *_i32(a,uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[43]))
bz= *_i32(a,uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[44]))
bA= *_i32(a,uint32(I&c<<(uint(d)%32))+uint32(_consts[45]))
J=bx^by^bz^bA^D
K=aR^bv^J
bB= *_i32(a,uint32(int32(uint32(K)>>(uint(h)%32))&b)+uint32(_consts[42]))
bC= *_i32(a,uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[43]))
bD= *_i32(a,uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[44]))
bE= *_i32(a,uint32(K&c<<(uint(d)%32))+uint32(_consts[45]))
L=bB^bC^bD^bE^F
bF= *_i32(a,uint32(l2)+84)
bG= *_i32(a,uint32(l2)+92)
N=J^bG^L^aE
bH= *_i32(a,uint32(int32(uint32(N)>>(uint(h)%32))&b)+uint32(_consts[42]))
bI= *_i32(a,uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[43]))
bJ= *_i32(a,uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[44]))
bK= *_i32(a,uint32(N&c<<(uint(d)%32))+uint32(_consts[45]))
aF=bH^bI^bJ^bK^aD
bL= *_i32(a,uint32(l2)+88)
O=aF^(J^bL^L)
bM= *_i32(a,uint32(int32(uint32(O)>>(uint(h)%32))&b)+uint32(_consts[42]))
bN= *_i32(a,uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[43]))
bO= *_i32(a,uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[44]))
bP= *_i32(a,uint32(O&c<<(uint(d)%32))+uint32(_consts[45]))
aG=bM^bN^bO^bP^aE
aS=aG^aF
P=L^bF^aS
bQ= *_i32(a,uint32(int32(uint32(P)>>(uint(h)%32))&b)+uint32(_consts[42]))
bR= *_i32(a,uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[43]))
bS= *_i32(a,uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[44]))
bT= *_i32(a,uint32(P&c<<(uint(d)%32))+uint32(_consts[45]))
Q=bQ^bR^bS^bT^J
bU= *_i32(a,uint32(l2)+72)
bV= *_i32(a,uint32(l2)+80)
R=bV^aS^Q
bW= *_i32(a,uint32(int32(uint32(R)>>(uint(h)%32))&b)+uint32(_consts[42]))
bX= *_i32(a,uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[43]))
bY= *_i32(a,uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[44]))
bZ= *_i32(a,uint32(R&c<<(uint(d)%32))+uint32(_consts[45]))
S=bW^bX^bY^bZ^L
b0= *_i32(a,uint32(l2)+76)
T=Q^b0^S^aG
b1= *_i32(a,uint32(int32(uint32(T)>>(uint(h)%32))&b)+uint32(_consts[42]))
b2= *_i32(a,uint32(int32(uint32(T)>>(uint(i)%32))&b)+uint32(_consts[43]))
b3= *_i32(a,uint32(int32(uint32(T)>>(uint(j)%32))&b)+uint32(_consts[44]))
b4= *_i32(a,uint32(T&c<<(uint(d)%32))+uint32(_consts[45]))
aH=b1^b2^b3^b4^aF
U=Q^bU^S^aH
b5= *_i32(a,uint32(int32(uint32(U)>>(uint(h)%32))&b)+uint32(_consts[42]))
b6= *_i32(a,uint32(int32(uint32(U)>>(uint(i)%32))&b)+uint32(_consts[43]))
b7= *_i32(a,uint32(int32(uint32(U)>>(uint(j)%32))&b)+uint32(_consts[44]))
b8= *_i32(a,uint32(U&c<<(uint(d)%32))+uint32(_consts[45]))
aI=b5^b6^b7^b8^aG
aT=aI^aH
b9= *_i32(a,uint32(l2)+64)
ca= *_i32(a,uint32(l2)+68)
V=ca^S^aT
cb= *_i32(a,uint32(int32(uint32(V)>>(uint(h)%32))&b)+uint32(_consts[42]))
cc= *_i32(a,uint32(int32(uint32(V)>>(uint(i)%32))&b)+uint32(_consts[43]))
cd= *_i32(a,uint32(int32(uint32(V)>>(uint(j)%32))&b)+uint32(_consts[44]))
ce= *_i32(a,uint32(V&c<<(uint(d)%32))+uint32(_consts[45]))
W=cb^cc^cd^ce^Q
X=aT^b9^W
cf= *_i32(a,uint32(int32(uint32(X)>>(uint(h)%32))&b)+uint32(_consts[42]))
cg= *_i32(a,uint32(int32(uint32(X)>>(uint(i)%32))&b)+uint32(_consts[43]))
ch= *_i32(a,uint32(int32(uint32(X)>>(uint(j)%32))&b)+uint32(_consts[44]))
ci= *_i32(a,uint32(X&c<<(uint(d)%32))+uint32(_consts[45]))
Y=cf^cg^ch^ci^S
cj= *_i32(a,uint32(l2)+52)
ck= *_i32(a,uint32(l2)+60)
Z=W^ck^Y^aI
cl= *_i32(a,uint32(int32(uint32(Z)>>(uint(h)%32))&b)+uint32(_consts[42]))
cm= *_i32(a,uint32(int32(uint32(Z)>>(uint(i)%32))&b)+uint32(_consts[43]))
cn= *_i32(a,uint32(int32(uint32(Z)>>(uint(j)%32))&b)+uint32(_consts[44]))
co= *_i32(a,uint32(Z&c<<(uint(d)%32))+uint32(_consts[45]))
aJ=cl^cm^cn^co^aH
cp= *_i32(a,uint32(l2)+56)
aa=aJ^(W^cp^Y)
cq= *_i32(a,uint32(int32(uint32(aa)>>(uint(h)%32))&b)+uint32(_consts[42]))
cr= *_i32(a,uint32(int32(uint32(aa)>>(uint(i)%32))&b)+uint32(_consts[43]))
cs= *_i32(a,uint32(int32(uint32(aa)>>(uint(j)%32))&b)+uint32(_consts[44]))
ct= *_i32(a,uint32(aa&c<<(uint(d)%32))+uint32(_consts[45]))
aK=cq^cr^cs^ct^aI
aU=aK^aJ
ab=Y^cj^aU
cu= *_i32(a,uint32(int32(uint32(ab)>>(uint(h)%32))&b)+uint32(_consts[42]))
cv= *_i32(a,uint32(int32(uint32(ab)>>(uint(i)%32))&b)+uint32(_consts[43]))
cw= *_i32(a,uint32(int32(uint32(ab)>>(uint(j)%32))&b)+uint32(_consts[44]))
cx= *_i32(a,uint32(ab&c<<(uint(d)%32))+uint32(_consts[45]))
ac=cu^cv^cw^cx^W
cy= *_i32(a,uint32(l2)+40)
cz= *_i32(a,uint32(l2)+48)
ad=cz^aU^ac
cA= *_i32(a,uint32(int32(uint32(ad)>>(uint(h)%32))&b)+uint32(_consts[42]))
cB= *_i32(a,uint32(int32(uint32(ad)>>(uint(i)%32))&b)+uint32(_consts[43]))
cC= *_i32(a,uint32(int32(uint32(ad)>>(uint(j)%32))&b)+uint32(_consts[44]))
cD= *_i32(a,uint32(ad&c<<(uint(d)%32))+uint32(_consts[45]))
ae=cA^cB^cC^cD^Y
cE= *_i32(a,uint32(l2)+44)
af=ac^cE^ae^aK
cF= *_i32(a,uint32(int32(uint32(af)>>(uint(h)%32))&b)+uint32(_consts[42]))
cG= *_i32(a,uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[43]))
cH= *_i32(a,uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[44]))
cI= *_i32(a,uint32(af&c<<(uint(d)%32))+uint32(_consts[45]))
aL=cF^cG^cH^cI^aJ
ag=ac^cy^ae^aL
cJ= *_i32(a,uint32(int32(uint32(ag)>>(uint(h)%32))&b)+uint32(_consts[42]))
cK= *_i32(a,uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[43]))
cL= *_i32(a,uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[44]))
cM= *_i32(a,uint32(ag&c<<(uint(d)%32))+uint32(_consts[45]))
aM=cJ^cK^cL^cM^aK
aV=aM^aL
cN= *_i32(a,uint32(l2)+32)
cO= *_i32(a,uint32(l2)+36)
ah=cO^ae^aV
cP= *_i32(a,uint32(int32(uint32(ah)>>(uint(h)%32))&b)+uint32(_consts[42]))
cQ= *_i32(a,uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[43]))
cR= *_i32(a,uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[44]))
cS= *_i32(a,uint32(ah&c<<(uint(d)%32))+uint32(_consts[45]))
ai=cP^cQ^cR^cS^ac
aj=aV^cN^ai
cT= *_i32(a,uint32(int32(uint32(aj)>>(uint(h)%32))&b)+uint32(_consts[42]))
cU= *_i32(a,uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[43]))
cV= *_i32(a,uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[44]))
cW= *_i32(a,uint32(aj&c<<(uint(d)%32))+uint32(_consts[45]))
ak=cT^cU^cV^cW^ae
cX= *_i32(a,uint32(l2)+20)
cY= *_i32(a,uint32(l2)+28)
al=ai^cY^ak^aM
cZ= *_i32(a,uint32(int32(uint32(al)>>(uint(h)%32))&b)+uint32(_consts[42]))
c0= *_i32(a,uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[43]))
c1= *_i32(a,uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[44]))
c2= *_i32(a,uint32(al&c<<(uint(d)%32))+uint32(_consts[45]))
aN=cZ^c0^c1^c2^aL
c3= *_i32(a,uint32(l2)+24)
am=aN^(ai^c3^ak)
c4= *_i32(a,uint32(int32(uint32(am)>>(uint(h)%32))&b)+uint32(_consts[42]))
c5= *_i32(a,uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[43]))
c6= *_i32(a,uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[44]))
c7= *_i32(a,uint32(am&c<<(uint(d)%32))+uint32(_consts[45]))
aO=c4^c5^c6^c7^aM
aW=aO^aN
an=ak^cX^aW
c8= *_i32(a,uint32(int32(uint32(an)>>(uint(h)%32))&b)+uint32(_consts[42]))
c9= *_i32(a,uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[43]))
da= *_i32(a,uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[44]))
db= *_i32(a,uint32(an&c<<(uint(d)%32))+uint32(_consts[45]))
ao=c8^c9^da^db^ai
dc= *_i32(a,uint32(l2)+12)
dd= *_i32(a,uint32(l2)+16)
ap=dd^aW^ao
de= *_i32(a,uint32(int32(uint32(ap)>>(uint(h)%32))&b)+uint32(_consts[42]))
df= *_i32(a,uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[43]))
dg= *_i32(a,uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[44]))
dh= *_i32(a,uint32(ap&c<<(uint(d)%32))+uint32(_consts[45]))
aq=de^df^dg^dh^ak
ar=ao^dc^aq^aO
di=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[41])))
dj=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(f)%32)))+uint32(_consts[41])))
dk=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(e)%32))&c)+uint32(_consts[41])))
dl=int32(*_u8(a,uint32(ar&c)+uint32(_consts[41])))
s=di<<(uint(g)%32)|dj<<(uint(f)%32)|dk<<(uint(e)%32)|dl
n=base.I32_rotl(s,d)^base.I32_rotl(s,k)^base.I32_rotl(s,l)^base.I32_rotl(s,f)^aN^s
*_u8(a,uint32(l1)+15)=uint8(n)
dm=int32(uint32(n)>>(uint(e)%32))
*_u8(a,uint32(l1)+14)=uint8(dm)
dn=int32(uint32(n)>>(uint(g)%32))
*_u8(a,uint32(l1)+13)=uint8(dn)
do=int32(uint32(n)>>(uint(f)%32))
*_u8(a,uint32(l1)+12)=uint8(do)
as=ao^a0^aq^n
dp=int32(*_u8(a,uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[41])))
dq=int32(*_u8(a,uint32(int32(uint32(as)>>(uint(f)%32)))+uint32(_consts[41])))
dr=int32(*_u8(a,uint32(int32(uint32(as)>>(uint(e)%32))&c)+uint32(_consts[41])))
ds=int32(*_u8(a,uint32(as&c)+uint32(_consts[41])))
t=dp<<(uint(g)%32)|dq<<(uint(f)%32)|dr<<(uint(e)%32)|ds
u=base.I32_rotl(t,d)^base.I32_rotl(t,k)^base.I32_rotl(t,l)^base.I32_rotl(t,f)^aO^t
*_u8(a,uint32(l1)+11)=uint8(u)
dt=int32(uint32(u)>>(uint(e)%32))
*_u8(a,uint32(l1)+10)=uint8(dt)
du=int32(uint32(u)>>(uint(g)%32))
*_u8(a,uint32(l1)+9)=uint8(du)
dv=int32(uint32(u)>>(uint(f)%32))
*_u8(a,uint32(l1)+8)=uint8(dv)
aX=u^n
at=aX^(aq^aZ)
dw=int32(*_u8(a,uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[41])))
dx=int32(*_u8(a,uint32(int32(uint32(at)>>(uint(f)%32)))+uint32(_consts[41])))
dy=int32(*_u8(a,uint32(int32(uint32(at)>>(uint(e)%32))&c)+uint32(_consts[41])))
dz=int32(*_u8(a,uint32(at&c)+uint32(_consts[41])))
v=dw<<(uint(g)%32)|dx<<(uint(f)%32)|dy<<(uint(e)%32)|dz
w=base.I32_rotl(v,d)^base.I32_rotl(v,k)^base.I32_rotl(v,l)^base.I32_rotl(v,f)^ao^v
*_u8(a,uint32(l1)+7)=uint8(w)
dA=int32(uint32(w)>>(uint(e)%32))
*_u8(a,uint32(l1)+6)=uint8(dA)
dB=int32(uint32(w)>>(uint(g)%32))
*_u8(a,uint32(l1)+5)=uint8(dB)
dC=int32(uint32(w)>>(uint(f)%32))
*_u8(a,uint32(l1)+4)=uint8(dC)
au=aX^aY^w
dD=int32(*_u8(a,uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[41])))
dE=int32(*_u8(a,uint32(int32(uint32(au)>>(uint(f)%32)))+uint32(_consts[41])))
dF=int32(*_u8(a,uint32(int32(uint32(au)>>(uint(e)%32))&c)+uint32(_consts[41])))
dG=int32(*_u8(a,uint32(au&c)+uint32(_consts[41])))
x=dD<<(uint(g)%32)|dE<<(uint(f)%32)|dF<<(uint(e)%32)|dG
av=base.I32_rotl(x,d)^base.I32_rotl(x,k)^base.I32_rotl(x,l)^base.I32_rotl(x,f)^aq^x
*_u8(a,uint32(l1)+3)=uint8(av)
dH=int32(uint32(av)>>(uint(e)%32))
*_u8(a,uint32(l1)+2)=uint8(dH)
dI=int32(uint32(av)>>(uint(g)%32))
*_u8(a,uint32(l1)+1)=uint8(dI)
dJ=int32(uint32(av)>>(uint(f)%32))
*_u8(a,uint32(l1))=uint8(dJ)
return
}
func Fn22882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,bZ,b0,b1,b,x,aI,aJ,p,b2,b3,b4,b5,b6,b7,b8 int32
var b9,ca,aK,q,aL,K,aM,cb,ag,L,cc,N,aN,cd,ce,aO int32
var cf,aP,cg,O,ch,ci,cj,ck,aQ,cl,cm,cn,P,co,cp,cq int32
var cr,cs,ah,ct,cu,cv,ai,aR,cw,cx,aS,cy,Q,R,S,d int32
var aj,ak,aT,cz,al,k,cA,aU,aV,cB,cC,cD,cE,cF,cG,cH int32
var h,cI,cJ,cK,cL,cM,aW,cN,T,cO,cP,am,cQ,aX,cR,an int32
var cS,cT,cU,cV,cW,cX,r,y,z,A,s,U,V,aY,aZ,a0 int32
var a1,a2,cY,a3,cZ,c0,c1,c2,a4,ao,a5,B,c3,C,c4,c5 int32
var c6,c7,a6,t,a7,W,a8,c8,ap,X,c9,aq,a9,da,f,db int32
var dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,ar,u,ba,D int32
var E,do,dp,dq,dr,ds,dt,i,F,l,as,du,dv,dw,bb,bc int32
var at,au,av,Y,bd,j,dx,dy,dz,dA,dB,be,dC,Z,dD,dE int32
var aw,dF,bf,dG,v,dH,G,dI,dJ,dK,dL,ax,n,dM,dN,aa int32
var ay,bg,bh,bi,dO,bj,ab,bk,dP,dQ,bl,bm,dR,bn,az,bo int32
var bp,dS,dT,dU,dV,dW,aA,dX,dY,dZ,d0,d1,d2,bq,o,br int32
var ac,d3,d4,d5,d6,bs,d7,d8,d9,ad,ea,eb,ec,ed,ee,aB int32
var ef,eg,eh,aC,ei,ej,bt,ek,e,bu,el,aD,em,bv,en,eo int32
var ep,bw,bx,eq,er,es,ae,by,et,bz,eu,ev,ew,bA,aE,bB int32
var bC,bD,bE,ex,ey,ez,bF,eA,af,eB,aF,bG,bH,bI,bJ,eC int32
var eD,eE,bK,eF,H,eG,eH,eI,bL,aG,bM,bN,bO,bP,eJ,eK int32
var eL,bQ,eM,I,aH,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,g int32
var w,eX,eY,eZ,e0,bR,bS,bT,bU,e1,e2,e3,e4,e5,e6,e7 int64
var e8,e9,fa,bV,bW,bX,bY,fb,fc,J int64
_,_,_,_,_,_,_,_,_=cu,dg,di,ds,dv,dJ,eg,eR,eT
c=0
bZ=m.G0
b0=m.G4
if bZ-b0<65536{goto F
}
b1=m.G0
b=b1-1328
m.G0=b
x=l3&1048320
aI=0
aJ=l3&4
if aJ==aI{p=aI
goto h
}
if x==2048{p=1
goto h
}
if x==16384{p=1
goto h
}
if x==524288{p=1
goto h
}
p=0
h:b2= *(*int32)(unsafe.Add(a,_consts[46]))
b3=Fn14000(m)
a=m.M
if b2==b3{goto u
}
b4=Fn14000(m)
a=m.M
*(*int32)(unsafe.Add(a,_consts[46]))=b4
b5=Fn22857(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=0{goto u
}
*(*int32)(unsafe.Add(a,_consts[47]))=0
u: *_i32(a,uint32(l2)+48)=0
w=0
*_i64(a,uint32(l2)+40)=w
*_i64(a,uint32(l2)+32)=w
*_i64(a,uint32(l2)+24)=w
*_i64(a,uint32(l2)+16)=w
*_i64(a,uint32(l2)+8)=w
*_i64(a,uint32(l2))=w
if x==256{goto G
}
aO= -1
if l1!=0{S=aO
d=l1
goto v
}
cf= *_i32(a,uint32(l0)+8)
aP=Fn22883(m,cf,b+128)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if aP!=0{g=aP
goto b
}
S=aO
d=b+128
v:aj=l3&1
ak=l3&8
if 0<=S{goto H
}
aT=l3&526336
if aT!=0{goto I
}
if ak!=0{goto J
}
if l3&64==0{s=c
U=c
V=c
goto i
}
if d==0{goto m
}
h=d+1
K:cI=int32(*_u8(a,uint32(h-2)))
if cI!=0{goto n
}
cJ=int32(*_u8(a,uint32(h-3)))
if cJ!=0{goto n
}
cK=int32(*_u8(a,uint32(h-4)))
if cK!=0{goto n
}
cL=int32(*_u8(a,uint32(h-5)))
if cL==0{goto L
}
n:h=h-1
goto K
F:base.Wasm_trap_unreachable()
for{}
a:return 0
b:m.G0=b+1328
return g
j: *_i32(a,uint32(l2)+28)=R
S=Q
d=l1
goto v
c:O=7
ch=Fn22857(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch!=0{g=O
goto b
}
cj= *(*int32)(unsafe.Add(a,_consts[48]))
if cj!=0{goto M
}
cx= *(*int32)(unsafe.Add(a,_consts[49]))
aS=m.T0[cx].(func(*base.Module,int32)int32)(m,12)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if aS==0{g=O
goto b
}
Q= -1
R=aS
goto j
G:b7= *(*int32)(unsafe.Add(a,_consts[50]))
if b7==0{goto c
}
b8= *(*int32)(unsafe.Add(a,_consts[51]))
b9=m.T0[b8].(func(*base.Module,int32,int32)int32)(m,l1,b+128)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!=0{goto c
}
aK= *(*int32)(unsafe.Add(a,_consts[50]))
if aK==0{goto c
}
eX= *_i64(a,uint32(b)+136)
eY= *_i64(a,uint32(b)+128)
q=aK
N:eZ= *_i64(a,uint32(q))
if eY==eZ{goto O
}
P:aL= *_i32(a,uint32(q)+44)
if aL!=0{q=aL
goto N
}
goto c
Q:K= *_i32(a,uint32(q)+32)
if K==0{goto c
}
aM=l3&3
cb= *_i32(a,uint32(K)+4)
if aM==cb{goto R
}
ag=K
S:L= *_i32(a,uint32(ag)+8)
if L==0{goto c
}
cc= *_i32(a,uint32(L)+4)
if cc!=aM{ag=L
goto S
}
N=L
aN=ag+8
T:cd= *_i32(a,uint32(N)+8)
*_i32(a,uint32(aN))=cd
ce= *_i32(a,uint32(N))
Q=ce
R=N
goto j
O:e0= *_i64(a,uint32(q)+8)
if e0==eX{goto Q
}
goto P
R:N=K
aN=q+32
goto T
M:ck= *(*int32)(unsafe.Add(a,_consts[52]))
aQ=m.T0[ck].(func(*base.Module,int32)int32)(m,12)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *(*int32)(unsafe.Add(a,_consts[53]))
if uint32(cm)<=11{goto U
}
V:bR= *(*int64)(unsafe.Add(a,_consts[54]))
if bR<=0{goto o
}
bS=base.I64_extend_i32_s(aQ)
bT=int64(*(*uint32)(unsafe.Add(a,_consts[55])))
if bR-bS<=bT{goto W
}
*(*int32)(unsafe.Add(a,_consts[56]))=0
o:cn= *(*int32)(unsafe.Add(a,_consts[49]))
P=m.T0[cn].(func(*base.Module,int32)int32)(m,aQ)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if P==0{g=O
goto b
}
cp= *(*int32)(unsafe.Add(a,_consts[57]))
cq=m.T0[cp].(func(*base.Module,int32)int32)(m,P)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *(*int32)(unsafe.Add(a,_consts[55]))
ah=cq+cs
*(*int32)(unsafe.Add(a,_consts[55]))=ah
ct= *(*int32)(unsafe.Add(a,_consts[58]))
if uint32(ct)<uint32(ah){goto X
}
Y:cu=28166884
cv= *(*int32)(unsafe.Add(a,_consts[59]))
ai=cv+1
*(*int32)(unsafe.Add(a,_consts[59]))=ai
aR= -1
cw= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(ai)<=uint32(cw){Q=aR
R=P
goto j
}
*(*int32)(unsafe.Add(a,_consts[60]))=ai
Q=aR
R=P
goto j
U: *(*int32)(unsafe.Add(a,_consts[53]))=12
goto V
W: *(*int32)(unsafe.Add(a,_consts[56]))=1
bU= *(*int64)(unsafe.Add(a,_consts[61]))
if bU==0{goto o
}
if bT<bU-bS{goto o
}
g=O
goto b
X: *(*int32)(unsafe.Add(a,_consts[58]))=ah
goto Y
k:aH= *_i32(a,uint32(l2)+28)
if aH==0{g=I
goto b
}
eN= *(*int32)(unsafe.Add(a,_consts[48]))
if eN!=0{goto Z
}
aa:eV= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[eV].(func(*base.Module,int32))(m,aH)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
g=I
goto b
e:eG= *(*int32)(unsafe.Add(a,_consts[63]))
eH=m.T0[eG].(func(*base.Module,int32)int32)(m,i)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if eH!=0{goto ab
}
ac: *_i32(a,uint32(l2)+20)=0
I=H
goto k
l: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=46903
*_i32(a,uint32(b)+32)=8945188
Fn22847(m,14,9158234,b+32)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[64]))
bG= *(*int32)(unsafe.Add(a,_consts[65]))
if bG==0{goto ad
}
bI=bG
ae:if uint32(aF)<=76{goto af
}
bJ=0
ag:eC=int32(*_u16(a,uint32(bJ<<1)+uint32(_consts[66])))
eD= *_i32(a,uint32(bI)+20)
eE=Fn37851(m,eC+26781896,eD)
a=m.M
*_i32(a,uint32(b+16))=eE
if d!=0{goto ah
}
bK=9844351
ai: *_i32(a,uint32(b)+12)=bK
*_i32(a,uint32(b)+8)=8762152
*_i32(a,uint32(b)+4)=aF
*_i32(a,uint32(b))=46903
Fn22847(m,14,8633691,b)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
I=af
goto k
f:if l4!=0{goto aj
}
ak:as= *_i32(a,uint32(l2)+28)
if as!=0{goto al
}
am:if ak!=0{goto an
}
ao: *_i32(a,uint32(l2)+32)=l1
*_i32(a,uint32(l2)+4)=l0
*_i32(a,uint32(l2)+12)=i
bb=2
bc=ak<<(uint(bb)%32)
if F!=0{goto ap
}
at=bc
aq:if x==256{goto ar
}
au=at|128
as:if p!=0{goto at
}
av=au
au:Y=av|l&64
*_u16(a,uint32(l2)+18)=uint16(Y)
bd=Y<<25>>31&l1
if bd==0{goto p
}
j=bd+1
av:dx=int32(*_u8(a,uint32(j-2)))
if dx!=0{goto q
}
dy=int32(*_u8(a,uint32(j-3)))
if dy!=0{goto q
}
dz=int32(*_u8(a,uint32(j-4)))
if dz!=0{goto q
}
dA=int32(*_u8(a,uint32(j-5)))
if dA==0{goto aw
}
q:j=j-1
goto av
H:i=S
F=aj
l=l3
goto f
i:aY=10
aZ=l3&2
if aZ!=0{goto ax
}
a0=aj<<26
ay:a1=l3<<(uint(aY)%32)&16384|(aJ<<(uint(aY)%32)|a0)|16777216
a2=Fn22885(m,d,a1,s)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if 0<=a2{goto az
}
a3= *(*int32)(unsafe.Add(a,_consts[64]))
if base.B2i32(a3==2)&p!=0{goto aA
}
a4=a3
aB:ao=14
if aZ==0{af=ao
goto l
}
if a4==31{af=ao
goto l
}
a5=l3&-8|1
B=0
c3=m.G0
C=c3-144
m.G0=C
c4= *(*int32)(unsafe.Add(a,_consts[50]))
if c4==B{f=B
goto d
}
c5= *(*int32)(unsafe.Add(a,_consts[51]))
c6=m.T0[c5].(func(*base.Module,int32,int32)int32)(m,d,C)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6!=0{f=B
goto d
}
a6= *(*int32)(unsafe.Add(a,_consts[50]))
if a6==0{f=B
goto d
}
e1= *_i64(a,uint32(C)+8)
e2= *_i64(a,uint32(C))
t=a6
aC:e3= *_i64(a,uint32(t))
if e2==e3{goto aD
}
aE:a7= *_i32(a,uint32(t)+44)
if a7!=0{t=a7
goto aC
}
f=B
d:m.G0=C+144
if f!=0{goto aF
}
dm=Fn22885(m,d,a1&151011328|67108864,s)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
ar=dm
aG:if ar<0{af=ao
goto l
}
u=ar
ba=l3&526336
D=1
E=a5
aH:if s==0{i=u
F=D
l=E
goto f
}
if ba==0{i=u
F=D
l=E
goto f
}
do= *(*int32)(unsafe.Add(a,_consts[67]))
dp=m.T0[do].(func(*base.Module)int32)(m)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if dp!=0{i=u
F=D
l=E
goto f
}
dr= *(*int32)(unsafe.Add(a,_consts[68]))
ds=m.T0[dr].(func(*base.Module,int32,int32,int32)int32)(m,u,V,U)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
i=u
F=D
l=E
goto f
g:if r!=0{g=r
goto b
}
s=y
U=z
V=A
goto i
I:if d!=0{goto aI
}
al=0
aJ:if uint32(al)<2{goto w
}
k=al-1
aK:cA=int32(*_u8(a,uint32(k+d)))
switch cA-45{case 0:goto aL
case 1:goto w
default:}
aU=1
if 3<=k+aU{k=k-aU
goto aK
}
w:r=0
y=c
z=c
A=c
goto g
aI:cz=Fn37997(m,d)
a=m.M
al=cz&1073741823
goto aJ
aL:if k!=0{goto aM
}
aN:aV=b+656
cB=0
*_u8(a,uint32(aV+k))=uint8(cB)
cC= *(*int32)(unsafe.Add(a,_consts[51]))
cD=m.T0[cC].(func(*base.Module,int32,int32)int32)(m,aV,b+1184)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!=0{r=1802
y=c
z=c
A=c
goto g
}
cF= *_i32(a,uint32(b)+1208)
cG= *_i32(a,uint32(b)+1216)
cH= *_i32(a,uint32(b)+1212)
r=0
y=cF&511
z=cG
A=cH
goto g
aM:base.MemoryCopy(m,b+656,d,k)
goto aN
J:s=384
U=c
V=c
goto i
x:if an==0{s=c
U=c
V=c
goto i
}
cS= *(*int32)(unsafe.Add(a,_consts[51]))
cT=m.T0[cS].(func(*base.Module,int32,int32)int32)(m,an,b+656)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT!=0{r=1802
y=c
z=c
A=c
goto g
}
cV= *_i32(a,uint32(b)+680)
cW= *_i32(a,uint32(b)+688)
cX= *_i32(a,uint32(b)+684)
r=0
y=cV&511
z=cW
A=cX
goto g
m:an=0
goto x
L:cM=Fn37997(m,h-1)
a=m.M
aW=h+cM&1073741823
cN=int32(*_u8(a,uint32(aW)))
if cN==0{goto m
}
T=aW
aO:cO=Fn37990(m,T,8864769)
a=m.M
cP=Fn37997(m,T)
a=m.M
am=T+cP&1073741823+1
if cO==0{goto aP
}
cQ=Fn37997(m,am)
a=m.M
aX=am+cQ&1073741823
cR=int32(*_u8(a,uint32(aX)+1))
if cR!=0{T=aX+1
goto aO
}
goto m
aP:an=am
goto x
ax:a0=335544320
goto ay
az:u=a2
ba=aT
D=aj
E=l3
goto aH
aA:cZ= *(*int32)(unsafe.Add(a,_consts[69]))
c0=m.T0[cZ].(func(*base.Module,int32,int32)int32)(m,d,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if c0!=0{af=1544
goto l
}
c2= *(*int32)(unsafe.Add(a,_consts[64]))
a4=c2
goto aB
aQ:W= *_i32(a,uint32(t)+32)
if W==0{goto aR
}
a8=a5&3
c8= *_i32(a,uint32(W)+4)
if a8==c8{goto aS
}
ap=W
aT:X= *_i32(a,uint32(ap)+8)
if X!=0{goto aU
}
f=0
goto d
aD:e4= *_i64(a,uint32(t)+8)
if e4==e1{goto aQ
}
goto aE
aR:f=0
goto d
aS:aq=W
a9=t+32
aV:da= *_i32(a,uint32(aq)+8)
*_i32(a,uint32(a9))=da
f=aq
goto d
aW:aq=X
a9=ap+8
goto aV
aU:c9= *_i32(a,uint32(X)+4)
if a8!=c9{ap=X
goto aT
}
goto aW
aF:db= *_i32(a,uint32(f))
dc= *(*int32)(unsafe.Add(a,_consts[48]))
if dc!=0{goto aX
}
aY:dk= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[dk].(func(*base.Module,int32))(m,f)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
ar=db
goto aG
aX:dd= *(*int32)(unsafe.Add(a,_consts[57]))
de=m.T0[dd].(func(*base.Module,int32)int32)(m,f)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg=28166848
dh= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=dh-de
di=28166884
dj= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=dj-1
goto aY
aj: *_i32(a,uint32(l4))=l
goto ak
al: *_i32(a,uint32(as))=i
*_i32(a,uint32(as)+4)=l&3
goto am
an:du= *(*int32)(unsafe.Add(a,_consts[70]))
dv=m.T0[du].(func(*base.Module,int32)int32)(m,d)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto ao
ap:at=bc|bb
goto aq
ar:au=at
goto as
at:av=au|8
goto au
y:dS= *_i32(a,uint32(l0)+16)
dT=Fn37990(m,dS,8800222)
a=m.M
if dT==0{goto aZ
}
a0:if 127<uint32(av){ae=24563184
goto r
}
dV= *_i32(a,uint32(l0)+20)
dW= *_i32(a,uint32(dV))
aA=m.T0[dW].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if aA==24563108{goto a1
}
if aA!=24563260{ae=aA
goto r
}
en=Fn37997(m,l1)
a=m.M
eo=Fn22857(m)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if eo!=0{goto z
}
bw=en+6
bx=Fn22859(m,base.I64_extend_i32_s(bw))
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if bx==0{goto z
}
*_i32(a,uint32(b)+112)=l1
er=Fn22878(m,bw,bx,8809680,b+112)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(l2)+24)=er
ae=24563260
r: *_i32(a,uint32(l2))=ae
by=0
*_i32(a,uint32(l2)+20)=by
Fn22887(m,l2)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
g=by
goto b
A:if v!=0{goto a2
}
a3:bo=Y|16
*_u16(a,uint32(l2)+18)=uint16(bo)
bp=bo
goto y
p:v=0
goto A
aw:dB=Fn37997(m,j-1)
a=m.M
be=j+dB&1073741823
dC=int32(*_u8(a,uint32(be)))
if dC==0{goto p
}
Z=be
a4:dD=Fn37990(m,Z,8433263)
a=m.M
dE=Fn37997(m,Z)
a=m.M
aw=Z+dE&1073741823+1
if dD==0{goto a5
}
dF=Fn37997(m,aw)
a=m.M
bf=aw+dF&1073741823
dG=int32(*_u8(a,uint32(bf)+1))
if dG!=0{Z=bf+1
goto a4
}
goto p
a5:v=aw
goto A
a2:dH=m.G0
G=dH-16
m.G0=G
dI=int32(*_u8(a,uint32(v)))
if 246<=uint32((dI-58)&255){goto a6
}
dL=Fn37997(m,v)
a=m.M
ax=dL&1073741823
n=0
a7:dM=int32(*_u8(a,uint32(n)+uint32(_consts[71])))
if ax!=dM{goto s
}
if ax!=0{goto a8
}
a9:if uint32(n)<=5{goto B
}
s:bn=n+1
if bn!=8{n=bn
goto a7
}
az=1
C:m.G0=G+16
if az&255==0{bp=Y
goto y
}
goto a3
a6: *_i32(a,uint32(G)+12)=0
dJ=Fn23034(m,v,G+12)
a=m.M
dK= *_i32(a,uint32(G)+12)
az=dK
goto C
B:dR=int32(*_u8(a,uint32(n)+uint32(_consts[72])))
az=dR
goto C
D:if bl!=bm{goto s
}
if 0|base.B2i32(uint32(n)<6)==0{goto s
}
goto B
ba:dP=int32(*_u8(a,uint32(aa)))
dQ=int32(*_u8(a,uint32(dP)+uint32(_consts[73])))
bl=0
bm=dQ
goto D
a8:dN=int32(*_u8(a,uint32(n)+uint32(_consts[74])))
aa=v
ay=dN+24582864
bg=ax+1
bb:bh=int32(*_u8(a,uint32(ay)))
if bh==0{goto ba
}
bi=int32(*_u8(a,uint32(bh)+uint32(_consts[73])))
dO=int32(*_u8(a,uint32(aa)))
bj=int32(*_u8(a,uint32(dO)+uint32(_consts[73])))
if bi!=bj{bl=bi
bm=bj
goto D
}
ab=1
bk=bg-ab
if uint32(ab)<uint32(bk){aa=aa+ab
ay=ay+ab
bg=bk
goto bb
}
goto a9
aZ:dU=bp|1
*_u16(a,uint32(l2)+18)=uint16(dU)
goto a0
z: *_i64(a,uint32(l2)+20)=0
bz=7
eu= *(*int32)(unsafe.Add(a,_consts[63]))
ev=m.T0[eu].(func(*base.Module,int32)int32)(m,i)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if ev==0{I=bz
goto k
}
bA= *_i32(a,uint32(l2)+32)
aE= *(*int32)(unsafe.Add(a,_consts[64]))
bB= *(*int32)(unsafe.Add(a,_consts[65]))
if bB==0{goto bc
}
bD=bB
bd:if uint32(aE)<=76{goto be
}
bE=0
bf:ex=int32(*_u16(a,uint32(bE<<1)+uint32(_consts[66])))
ey= *_i32(a,uint32(bD)+20)
ez=Fn37851(m,ex+26781896,ey)
a=m.M
*_i32(a,uint32(b+96))=ez
if bA!=0{goto bg
}
bF=9844351
bh: *_i32(a,uint32(b)+92)=bF
*_i32(a,uint32(b)+88)=8903133
*_i32(a,uint32(b)+84)=aE
*_i32(a,uint32(b)+80)=46446
Fn22847(m,4106,8633691,b+80)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
I=bz
goto k
a1:dY= *_i32(a,uint32(l2)+12)
dZ= *(*int32)(unsafe.Add(a,_consts[75]))
d0=m.T0[dZ].(func(*base.Module,int32,int32)int32)(m,dY,b+656)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0!=0{goto bi
}
e5= *_i64(a,uint32(b)+656)
*_i64(a,uint32(b)+1184)=e5
e6= *_i64(a,uint32(b)+664)
*_i64(a,uint32(b)+1192)=e6
bq= *(*int32)(unsafe.Add(a,_consts[50]))
if bq!=0{goto bj
}
bk:ac=7
d3=Fn22857(m)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3!=0{H=ac
goto e
}
d5= *(*int32)(unsafe.Add(a,_consts[48]))
if d5!=0{goto bl
}
ej= *(*int32)(unsafe.Add(a,_consts[49]))
bt=m.T0[ej].(func(*base.Module,int32)int32)(m,56)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if bt==0{H=ac
goto e
}
e=bt
E:fb= *_i64(a,uint32(b)+1192)
*_i64(a,uint32(e)+8)=fb
fc= *_i64(a,uint32(b)+1184)
*_i64(a,uint32(e))=fc
J=0
*_i64(a,uint32(e+48))=J
*_i64(a,uint32(e+40))=J
*_i64(a,uint32(e+32))=J
*_i64(a,uint32(e+24))=J
bu=e+16
*_i64(a,uint32(bu))=J
el=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if el!=0{goto bm
}
bn: *_i32(a,uint32(e)+36)=1
*_i32(a,uint32(e)+48)=0
aD= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(e)+44)=aD
if aD!=0{goto bo
}
bp: *(*int32)(unsafe.Add(a,_consts[50]))=e
bv=e
bq: *_i32(a,uint32(l2)+8)=bv
ae=24563108
goto r
bi:d2= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(l2)+20)=d2
H=10
goto e
br:em= *_i32(a,uint32(o)+36)
*_i32(a,uint32(o)+36)=em+1
bv=o
goto bq
bj:e7= *_i64(a,uint32(b)+1184)
o=bq
bs:e8= *_i64(a,uint32(o))
e9= *_i64(a,uint32(b+1192))
fa= *_i64(a,uint32(o+8))
if e7^e8|(e9^fa)==0{goto br
}
br= *_i32(a,uint32(o)+44)
if br!=0{o=br
goto bs
}
goto bk
bl:d6= *(*int32)(unsafe.Add(a,_consts[52]))
bs=m.T0[d6].(func(*base.Module,int32)int32)(m,56)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *(*int32)(unsafe.Add(a,_consts[53]))
if uint32(d8)<=55{goto bt
}
bu:bV= *(*int64)(unsafe.Add(a,_consts[54]))
if bV<=0{goto t
}
bW=base.I64_extend_i32_s(bs)
bX=int64(*(*uint32)(unsafe.Add(a,_consts[55])))
if bV-bW<=bX{goto bv
}
*(*int32)(unsafe.Add(a,_consts[56]))=0
t:d9= *(*int32)(unsafe.Add(a,_consts[49]))
ad=m.T0[d9].(func(*base.Module,int32)int32)(m,bs)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if ad==0{H=ac
goto e
}
eb= *(*int32)(unsafe.Add(a,_consts[57]))
ec=m.T0[eb].(func(*base.Module,int32)int32)(m,ad)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee= *(*int32)(unsafe.Add(a,_consts[55]))
aB=ec+ee
*(*int32)(unsafe.Add(a,_consts[55]))=aB
ef= *(*int32)(unsafe.Add(a,_consts[58]))
if uint32(ef)<uint32(aB){goto bw
}
bx:eg=28166884
eh= *(*int32)(unsafe.Add(a,_consts[59]))
aC=eh+1
*(*int32)(unsafe.Add(a,_consts[59]))=aC
ei= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(aC)<=uint32(ei){e=ad
goto E
}
*(*int32)(unsafe.Add(a,_consts[60]))=aC
e=ad
goto E
bt: *(*int32)(unsafe.Add(a,_consts[53]))=56
goto bu
bv: *(*int32)(unsafe.Add(a,_consts[56]))=1
bY= *(*int64)(unsafe.Add(a,_consts[61]))
if bY==0{goto t
}
if bY-bW<=bX{H=ac
goto e
}
goto t
bw: *(*int32)(unsafe.Add(a,_consts[58]))=aB
goto bx
bm: *_i32(a,uint32(bu))=8
goto bn
bo: *_i32(a,uint32(aD)+48)=e
goto bp
bc:bC=28255024
*(*int32)(unsafe.Add(a,_consts[65]))=bC
bD=bC
goto bd
be:bE=aE
goto bf
bg:bF=bA
goto bh
ad:bH=28255024
*(*int32)(unsafe.Add(a,_consts[65]))=bH
bI=bH
goto ae
af:bJ=aF
goto ag
ah:bK=d
goto ai
ab:bL= *_i32(a,uint32(l2)+32)
aG= *(*int32)(unsafe.Add(a,_consts[64]))
bM= *(*int32)(unsafe.Add(a,_consts[65]))
if bM==0{goto by
}
bO=bM
bz:if uint32(aG)<=76{goto bA
}
bP=0
bB:eJ=int32(*_u16(a,uint32(bP<<1)+uint32(_consts[66])))
eK= *_i32(a,uint32(bO)+20)
eL=Fn37851(m,eJ+26781896,eK)
a=m.M
*_i32(a,uint32(b- -64))=eL
if bL!=0{goto bC
}
bQ=9844351
bD: *_i32(a,uint32(b)+60)=bQ
*_i32(a,uint32(b)+56)=8903133
*_i32(a,uint32(b)+52)=aG
*_i32(a,uint32(b)+48)=46354
Fn22847(m,4106,8633691,b+48)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
goto ac
by:bN=28255024
*(*int32)(unsafe.Add(a,_consts[65]))=bN
bO=bN
goto bz
bA:bP=aG
goto bB
bC:bQ=bL
goto bD
Z:eO= *(*int32)(unsafe.Add(a,_consts[57]))
eP=m.T0[eO].(func(*base.Module,int32)int32)(m,aH)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR=28166848
eS= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=eS-eP
eT=28166884
eU= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=eU-1
goto aa
}
func Fn23039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int32,l6 int32)int32{a:=m.M
var q,b0,b,b1,b2,b3,b4,aC,b5,b6,aD,b7,V,b8,b9,ca int32
var cb,cc,W,cd,ce,cf,X,cg,ch,ci,cj,Y,aE,r,e,y int32
var Z,aa,ab,aF,ck,cl,cm,i,cn,co,cp,cq,cr,cs,ct,cu int32
var cv,cw,cx,cy,cz,cA,cB,cC,cD,aG,z,aH,aI,A,aJ,ac int32
var cE,cF,ad,cG,cH,ae,aK,af,cI,cJ,f,cK,aL,aM,ag,ah int32
var aN,ai,aO,aj,cL,cM,cN,cO,aP,ak,n,al,aQ,cP,B,aR int32
var aS,aT,am,cQ,aU,aV,C,cR,aW,aX,aY,aZ,cS,cT,an,ao int32
var ap,a0,cU,cV,a1,a2,a3,a4,D,a5,cW,cX,aq,ar,as,a6 int32
var cY,cZ,a7,a8,g,c0,c1,E,c2,a9,F,u,G,ba,bb,bc int32
var s,bd,H,c3,be,c4,bf,c5,bg,c6,I,at,bh,bi,bj,au int32
var bk,c7,av,bl,J,bm,K,bn,L,N,O,bo,bp,bq,br,t int32
var bs,v,bt,bu,bv,bw,bx,by,bz,bA,P,aw,bB,bC,bD,ax int32
var bE,bF,bG,bH,ay,bI,Q,bJ,az,c8,c9,d,da,bK,bL,bM int32
var aA,db,dc,dd,de,w,R,df,dg,dh,di,dj,dk,bN,dl,c int32
var j,dm,dn,bO,do,dp,dq,dr,ds,k,bP,dt,du,dv,dw,dx int32
var dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN int32
var dO,aB,dP,dQ,x,bQ,dR,S,dS,bR,bS,l,T,dT,dU,dV int32
var dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb int32
var ec,ed,o,h,bT,bU,ee,ef,eg,eh,ei,ej,ek,el,em,en int32
var eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,bV int32
var bW,bX,bY,bZ,U,p int64
_,_,_,_,_,_,_,_,_=ce,cy,cA,dc,dU,d8,ea,eq,es
q=0
b0=m.G0
b=b0-352
m.G0=b
*_i32(a,uint32(b)+348)=q
*_i32(a,uint32(l6))=q
if l0!=0{goto F
}
b3= *(*int32)(unsafe.Add(a,_consts[48]))
if b3!=0{goto G
}
ch= *(*int32)(unsafe.Add(a,_consts[49]))
ci=m.T0[ch].(func(*base.Module,int32)int32)(m,32)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Y=ci
H:if Y!=0{r=Y
goto l
}
aE=0
I:e=aE
y=1
m:Z=base.B2i32(l5!=0)
aa=q
ab=q
J:aF=0
base.MemoryFill(m,b+68,aF,int32(132))
base.MemoryFill(m,b+272,aF,int32(76))
*_i32(a,uint32(b)+64)=l0
ck= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(b)+232)=ck
*_i32(a,uint32(l0)+268)=b- -64
cl=int32(*_u8(a,uint32(l0)+87))
if cl!=0{goto K
}
L:if y!=0{goto n
}
i= *_i32(a,uint32(b)+348)
if i==0{goto d
}
cn= *_i32(a,uint32(l0)+356)
if uint32(cn)<=uint32(i){goto o
}
co= *_i32(a,uint32(l0)+348)
if uint32(co)<=uint32(i){goto M
}
cq= *_i32(a,uint32(l0)+352)
if uint32(i)<uint32(cq){goto o
}
cr= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(i))=cr
*_i32(a,uint32(l0)+336)=i
d:aG=0
*_i32(a,uint32(b)+348)=aG
z= *_i32(a,uint32(l0)+20)
if z<=aG{goto h
}
aH= *_i32(a,uint32(l0)+16)
aI=0
if z!=1{goto N
}
aK=aI
O:af= *_i32(a,uint32(aH+aK<<4)+4)
if af==0{goto h
}
cI= *_i32(a,uint32(af)+4)
cJ= *_i32(a,uint32(af))
*_i32(a,uint32(cI)+4)=cJ
h:f=Fn23040(m,b- -64,0,l2,l1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if f==0{goto i
}
aL=int32(*_u8(a,uint32(f)+43))
if aL==1{goto P
}
aM= *_i32(a,uint32(f)+28)
if aM&128!=0{goto Q
}
if aM&96!=0{goto R
}
if aL==2{goto S
}
ag= *_i32(a,uint32(l0)+16)
ah=0
aN= *_i32(a,uint32(f)+60)
if aN==ah{goto T
}
ai=ag+12
aO= -1
U:aj=aO+1
cL= *_i32(a,uint32(ai))
if cL!=aN{ai=ai+16
aO=aj
goto U
}
if aj!=1{ak=ag
n=aj
al=ah
goto p
}
cM=Fn22931(m,b- -64)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM!=0{goto i
}
cO= *_i32(a,uint32(l0)+16)
aP=1
ak=cO
n=aP
al=aP
p: *_i32(a,uint32(e)+28)=f
aQ=n<<4
cP= *_i32(a,uint32(ak+aQ))
*_i32(a,uint32(e)+24)=cP
B=0
if l3==B{C=B
goto q
}
aR=int32(*_u8(a,uint32(l3)))
if aR==0{C=B
goto q
}
aS=aR
aT=B
am=l3+1
V:cQ=int32(*_u8(a,uint32(aS&255)+uint32(_consts[73])))
aU=cQ+aT
aV=int32(*_u8(a,uint32(am)))
if aV!=0{aS=aV
aT=aU
am=am+1
goto V
}
C=aU
q:cR=int32(*_u16(a,uint32(f)+34))
aW=C&255
aX= *_i32(a,uint32(f)+4)
aY=int32(*_u8(a,uint32(f+C&15)+64))
aZ=aX+aY*12
cS=int32(*_u8(a,uint32(aZ)+7))
if aW!=cS{goto r
}
cT= *_i32(a,uint32(aZ))
an=cT
ao=l3
W:ap=int32(*_u8(a,uint32(an)))
a0=int32(*_u8(a,uint32(ao)))
if ap==a0{goto X
}
cU=int32(*_u8(a,uint32(ap)+uint32(_consts[73])))
cV=int32(*_u8(a,uint32(a0)+uint32(_consts[73])))
if cU!=cV{goto r
}
Y:a1=1
an=an+a1
ao=ao+a1
goto W
l:U=0
*_i64(a,uint32(r)+24)=U
*_i64(a,uint32(r)+16)=U
*_i64(a,uint32(r)+8)=U
*_i64(a,uint32(r))=U
e=r
y=0
goto m
F:b1=Fn22872(m,l0,32)
a=m.M
b2=m.ExcPending
if b2==0{Y=b1
goto H
}
a:return 0
G:b4= *(*int32)(unsafe.Add(a,_consts[52]))
aC=m.T0[b4].(func(*base.Module,int32)int32)(m,32)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *(*int32)(unsafe.Add(a,_consts[53]))
if uint32(b6)<=31{goto Z
}
aa:bW= *(*int64)(unsafe.Add(a,_consts[54]))
if bW<=0{goto j
}
bX=base.I64_extend_i32_s(aC)
bY=int64(*(*uint32)(unsafe.Add(a,_consts[55])))
if bW-bX<=bY{goto ab
}
*(*int32)(unsafe.Add(a,_consts[56]))=0
j:b7= *(*int32)(unsafe.Add(a,_consts[49]))
V=m.T0[b7].(func(*base.Module,int32)int32)(m,aC)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if V==0{aE=q
goto I
}
b9= *(*int32)(unsafe.Add(a,_consts[57]))
ca=m.T0[b9].(func(*base.Module,int32)int32)(m,V)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *(*int32)(unsafe.Add(a,_consts[55]))
W=ca+cc
*(*int32)(unsafe.Add(a,_consts[55]))=W
cd= *(*int32)(unsafe.Add(a,_consts[58]))
if uint32(cd)<uint32(W){goto ac
}
ad:ce=28166884
cf= *(*int32)(unsafe.Add(a,_consts[59]))
X=cf+1
*(*int32)(unsafe.Add(a,_consts[59]))=X
cg= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(cg)<uint32(X){goto ae
}
af:r=V
goto l
Z: *(*int32)(unsafe.Add(a,_consts[53]))=32
goto aa
ab:aD=1
*(*int32)(unsafe.Add(a,_consts[56]))=aD
bZ= *(*int64)(unsafe.Add(a,_consts[61]))
if bZ==0{goto j
}
if bY<bZ-bX{goto j
}
e=q
y=aD
goto m
ac: *(*int32)(unsafe.Add(a,_consts[58]))=W
goto ad
ae: *(*int32)(unsafe.Add(a,_consts[60]))=X
goto af
b:h= *_i32(a,uint32(b)+348)
*_i32(a,uint32(b))=h
bT=0
if h!=0{goto ag
}
bU=bT
ah:Fn22926(m,l0,o,bU,b)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if h==0{goto e
}
if l0==0{goto s
}
ef= *_i32(a,uint32(l0)+356)
if uint32(ef)<=uint32(h){goto t
}
eg= *_i32(a,uint32(l0)+348)
if uint32(eg)<=uint32(h){goto ai
}
ei= *_i32(a,uint32(l0)+352)
if uint32(h)<uint32(ei){goto t
}
ej= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(h))=ej
*_i32(a,uint32(l0)+336)=h
e:Fn22932(m,b- -64)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if o==0{goto aj
}
u:ey=Fn22912(m,l0,o)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
bV=ey
ak:m.G0=b+352
return bV
c:if y!=0{o=l
goto b
}
T= *_i32(a,uint32(e)+16)
if T!=0{goto al
}
am:if l0==0{goto v
}
dX= *_i32(a,uint32(l0)+356)
if uint32(dX)<=uint32(e){goto w
}
dY= *_i32(a,uint32(l0)+348)
if uint32(dY)<=uint32(e){goto an
}
d0= *_i32(a,uint32(l0)+352)
if uint32(e)<uint32(d0){goto w
}
d1= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(e))=d1
*_i32(a,uint32(l0)+336)=e
o=l
goto b
i:bR=1
bS= *_i32(a,uint32(b)+68)
if bS==0{l=bR
goto c
}
*_i32(a,uint32(b)+68)=0
*_i32(a,uint32(b)+348)=bS
l=bR
goto c
f: *_i32(a,uint32(b)+16)=l2
Fn22913(m,b- -64,S,b+16)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto i
n:bQ=0
dR=int32(*_u8(a,uint32(l0)+87))
if dR!=0{l=bQ
goto c
}
*_i32(a,uint32(l6))=e
o=bQ
goto b
g:if x!=0{l=x
goto c
}
goto n
ao: *_i32(a,uint32(e)+20)=l0
*_u16(a,uint32(e)+8)=uint16(g)
x=aa
goto g
K:Fn22913(m,b- -64,8402340,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto L
o:cs= *_i32(a,uint32(l0)+528)
if cs!=0{goto ap
}
cu= *(*int32)(unsafe.Add(a,_consts[48]))
if cu!=0{goto aq
}
ar:cC= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[cC].(func(*base.Module,int32))(m,i)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto d
M:cp= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(i))=cp
*_i32(a,uint32(l0)+344)=i
goto d
ap:Fn22852(m,l0,i)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto d
aq:cv= *(*int32)(unsafe.Add(a,_consts[57]))
cw=m.T0[cv].(func(*base.Module,int32)int32)(m,i)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=28166848
cz= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=cz-cw
cA=28166884
cB= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=cB-1
goto ar
N:A=aH+20
aJ=aI
as:ac= *_i32(a,uint32(A-16))
if ac!=0{goto at
}
au:ad= *_i32(a,uint32(A))
if ad!=0{goto av
}
aw:ae=aJ+2
if z&2147483646!=ae{A=A+32
aJ=ae
goto as
}
if z&1==0{goto h
}
aK=ae
goto O
at:cE= *_i32(a,uint32(ac)+4)
cF= *_i32(a,uint32(ac))
*_i32(a,uint32(cE)+4)=cF
goto au
av:cG= *_i32(a,uint32(ad)+4)
cH= *_i32(a,uint32(ad))
*_i32(a,uint32(cG)+4)=cH
goto aw
P:S=8627648
goto f
Q:S=8628502
goto f
R:S=8622534
goto f
S:S=8621212
goto f
T:ak=ag
n= -32768
al=ah
goto p
x:d=Fn23043(m,b- -64)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i32(a,uint32(e)+16)=d
if d!=0{goto ax
}
ay: *_i32(a,uint32(e)+20)=l0
*_u16(a,uint32(e)+8)=uint16(g)
dO=int32(*_u8(a,uint32(l0)+87))
if dO!=0{x=aa
goto g
}
aB=Fn23048(m,e,l4,b+348)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if 48<uint32(ab){x=aB
goto g
}
if aB!=17{x=aB
goto g
}
Fn22932(m,b- -64)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
aa=17
ab=ab+1
goto J
y:l=1
goto c
az:if g<0{goto aA
}
if l5==0{goto x
}
E=0
c2=int32(*_u8(a,uint32(l0)+33))
if c2&64==E{K=E
goto z
}
a9= *_i32(a,uint32(f)+48)
if a9==0{K=E
goto z
}
F=E
u=a9
aB:G= *_i32(a,uint32(u)+20)
if G<=0{J=F
goto A
}
ba=G&3
bb=0
if 4<=uint32(G){goto aC
}
bh=F
bi=bb
aD:bj=bh
au=u+bi<<3+36
bk=ba
aE:c7= *_i32(a,uint32(au))
if c7==g{goto aF
}
av=bj
aG:bl=bk-1
if bl!=0{bj=av
au=au+8
bk=bl
goto aE
}
J=av
A:bm= *_i32(a,uint32(u)+4)
if bm!=0{F=J
u=bm
goto aB
}
K=J
z:bn= *_i32(a,uint32(f)+8)
if bn!=0{goto aH
}
az=K
aI:if az==0{goto x
}
*_i32(a,uint32(b)+48)=az
c8=Fn23042(m,l0,8843809,b+48)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+348)=c8
goto y
k:goto az
r:a2=1
a3=base.I32_extend16_s(cR)
if a3<=a2{goto aJ
}
a4=a3
aK:D=0
aL:a5=aX+D*12
cW=int32(*_u8(a,uint32(a5)+7))
if cW!=aW{goto B
}
cX= *_i32(a,uint32(a5))
aq=cX
ar=l3
aM:as=int32(*_u8(a,uint32(aq)))
a6=int32(*_u8(a,uint32(ar)))
if as==a6{goto aN
}
cY=int32(*_u8(a,uint32(as)+uint32(_consts[73])))
cZ=int32(*_u8(a,uint32(a6)+uint32(_consts[73])))
if cY!=cZ{goto B
}
aO:a7=1
aq=aq+a7
ar=ar+a7
goto aM
X:if ap!=0{goto Y
}
g=aY
goto k
aJ:a4=a2
goto aK
aP:g= -1
goto k
B:a8=D+1
if a8!=a4{D=a8
goto aL
}
goto aP
aN:if as!=0{goto aO
}
g=D
goto k
aA: *_i32(a,uint32(b)+32)=l3
c0=Fn23042(m,l0,9594026,b+32)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(b)+348)=c0
goto y
aC:bc=F
s=u+60
bd=bb
aQ:H=8414675
c3= *_i32(a,uint32(s-24))
if c3==g{goto aR
}
be=bc
aS:c4= *_i32(a,uint32(s-16))
if c4==g{goto aT
}
bf=be
aU:c5= *_i32(a,uint32(s-8))
if c5==g{goto aV
}
bg=bf
aW:c6= *_i32(a,uint32(s))
if c6==g{goto aX
}
I=bg
aY:at=bd+4
if G&2147483644!=at{bc=I
s=s+32
bd=at
goto aQ
}
if ba==0{J=I
goto A
}
bh=I
bi=at
goto aD
aR:be=H
goto aS
aT:bf=H
goto aU
aV:bg=H
goto aW
aX:I=H
goto aY
aF:av=8414675
goto aG
aH:L=K
N=bn
aZ:O=int32(*_u16(a,uint32(N)+50))
if O==0{Q=L
goto C
}
bo=O&3
bp= *_i32(a,uint32(N)+4)
bq=0
if 4<=uint32(O){goto a0
}
bB=L
bC=bq
a1:bD=bB
ax=bp+bC<<1
bE=bo
a2:bF=9023545
bG=int32(*_i16(a,uint32(ax)))
if g==bG{goto a3
}
bH=bD
a4:if bG== -2{goto a5
}
ay=bH
a6:bI=bE-1
if bI!=0{bD=ay
ax=ax+2
bE=bI
goto a2
}
Q=ay
C:bJ= *_i32(a,uint32(N)+20)
if bJ!=0{L=Q
N=bJ
goto aZ
}
az=Q
goto aI
a0:br=L
t=bp
bs=bq
a7:v=9023545
bt=int32(*_i16(a,uint32(t)))
if base.B2i32(bt== -2)|base.B2i32(g==bt)!=0{goto a8
}
bu=br
a9:bv=int32(*_i16(a,uint32(t+2)))
if base.B2i32(bv== -2)|base.B2i32(bv==g)!=0{goto ba
}
bw=bu
bb:bx=int32(*_i16(a,uint32(t+4)))
if base.B2i32(bx== -2)|base.B2i32(bx==g)!=0{goto bc
}
by=bw
bd:bz=int32(*_i16(a,uint32(t+6)))
if g==bz{goto be
}
bA=by
bf:if bz== -2{goto bg
}
P=bA
bh:aw=bs+4
if O&65532!=aw{br=P
t=t+8
bs=aw
goto a7
}
if bo==0{Q=P
goto C
}
bB=P
bC=aw
goto a1
a8:bu=v
goto a9
ba:bw=v
goto bb
bc:by=v
goto bd
be:bA=v
goto bf
bg:P=v
goto bh
a3:bH=bF
goto a4
a5:ay=bF
goto a6
D:goto ao
ax:bK= *_i32(a,uint32(f)+60)
bL= *_i32(a,uint32(bK)+4)
bM= *_i32(a,uint32(bK))
aA= *_i32(a,uint32(d)+108)
db= *_i32(a,uint32(d)+112)
if db<=aA{goto bi
}
*_i32(a,uint32(d)+108)=aA+1
de= *_i32(a,uint32(d)+104)
w=de+aA*20
*_i32(a,uint32(w)+16)=bL
*_i32(a,uint32(w)+12)=bM
*_i32(a,uint32(w)+8)=Z
*_i32(a,uint32(w)+4)=n
*_i32(a,uint32(w))=64770
bj:R= *_i32(a,uint32(d)+108)
if 0<R{goto bk
}
bl:dh= *_i32(a,uint32(d)+112)
if dh<R+6{goto bm
}
bN=R
bn:dl= *_i32(a,uint32(d)+104)
c=dl+bN*20
p=0
*_i64(a,uint32(c)+1)=p
*_i64(a,uint32(c)+9)=p
j=0
*_i32(a,uint32(c)+16)=j
*_i64(a,uint32(c)+21)=p
*_i64(a,uint32(c)+29)=p
*_i32(a,uint32(c)+36)=j
dm=171
*_u8(a,uint32(c))=uint8(dm)
dn=114
*_u8(a,uint32(c)+20)=uint8(dn)
bO=1
*_i32(a,uint32(c)+52)=bO
*_i32(a,uint32(c)+72)=bO
*_i64(a,uint32(c)+64)=p
do=96
*_u8(a,uint32(c)+60)=uint8(do)
*_i64(a,uint32(c)+40)=31
dp= *_i32(a,uint32(d)+108)
*_i32(a,uint32(c)+56)=j
*_i32(a,uint32(c)+48)=dp+5
*_i32(a,uint32(c)+76)=j
*_u8(a,uint32(c)+61)=uint8(j)
*_i64(a,uint32(c)+84)=1
*_i32(a,uint32(c)+92)=j
dq=86
*_u8(a,uint32(c)+80)=uint8(dq)
*_u16(a,uint32(c)+62)=uint16(j)
*_i32(a,uint32(c)+96)=j
*_u8(a,uint32(c)+81)=uint8(j)
dr=72
*_u8(a,uint32(c)+100)=uint8(dr)
*_u16(a,uint32(c)+82)=uint16(j)
*_i32(a,uint32(c)+116)=j
*_i64(a,uint32(c)+109)=p
*_i64(a,uint32(c)+101)=p
ds= *_i32(a,uint32(d)+108)
*_i32(a,uint32(d)+108)=ds+6
k=c
bo:bP=int32(1)<<(uint(n)%32)
dt= *_i32(a,uint32(d)+156)
*_i32(a,uint32(d)+156)=int32(int64(bP)|int64(dt))
if al!=0{goto E
}
du= *_i32(a,uint32(d))
dv= *_i32(a,uint32(du)+16)
dw= *_i32(a,uint32(dv+aQ)+4)
dx=int32(*_u8(a,uint32(dw)+9))
if dx==0{goto E
}
dy= *_i32(a,uint32(d)+160)
*_i32(a,uint32(d)+160)=int32(int64(dy)|int64(bP))
E:dz=int32(*_u8(a,uint32(l0)+87))
if dz!=0{goto D
}
*_i32(a,uint32(k)+4)=n
*_i32(a,uint32(k)+12)=Z
dA= *_i32(a,uint32(f)+20)
*_i32(a,uint32(k)+8)=dA
dB= *_i32(a,uint32(d))
dC=int32(*_u8(a,uint32(dB)+87))
if dC==0{goto bp
}
bq:if l5!=0{goto br
}
bs:dI= *_i32(a,uint32(f)+20)
dJ=int32(*_i16(a,uint32(f)+34))
*_i32(a,uint32(k)+36)=dJ+1
*_i32(a,uint32(k)+32)=n
dK=253
*_u8(a,uint32(k)+21)=uint8(dK)
*_i32(a,uint32(k)+28)=dI
dL=int32(*_i16(a,uint32(f)+34))
*_i32(a,uint32(k)+68)=dL
dM=0
*_u16(a,uint32(b)+280)=uint16(dM)
*_i64(a,uint32(b)+108)=4294967297
Fn23047(m,d,b- -64)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto ay
bi:dc=Fn23044(m,d,2,n,Z,bM,bL)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto bj
bk:df= *_i32(a,uint32(d)+104)
dg=1
*_u16(a,uint32(df+R*20-18))=uint16(dg)
goto bl
bm:di=Fn23045(m,d)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di!=0{k=0
goto bo
}
dk= *_i32(a,uint32(d)+108)
bN=dk
goto bn
bp:dD= *_i32(a,uint32(d)+104)
dE= *_i32(a,uint32(f))
Fn23046(m,d,dD+40,dE,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=int32(*_u8(a,uint32(l0)+87))
if dG!=0{goto D
}
goto bq
br:dH=116
*_u8(a,uint32(k)+20)=uint8(dH)
goto bs
al:dT=int32(*_u8(a,uint32(T)+151))
if dT!=0{goto bt
}
bu:Fn22850(m,T)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto am
bt:dU=Fn22911(m,T)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto bu
v:d4= *(*int32)(unsafe.Add(a,_consts[48]))
if d4!=0{goto bv
}
bw:ec= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[ec].(func(*base.Module,int32))(m,e)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
o=l
goto b
w:d2= *_i32(a,uint32(l0)+528)
if d2==0{goto v
}
Fn22852(m,l0,e)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
o=l
goto b
an:dZ= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(e))=dZ
*_i32(a,uint32(l0)+344)=e
o=l
goto b
bv:d5= *(*int32)(unsafe.Add(a,_consts[57]))
d6=m.T0[d5].(func(*base.Module,int32)int32)(m,e)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8=28166848
d9= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=d9-d6
ea=28166884
eb= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=eb-1
goto bw
ag:bU=8635152
goto ah
s:em= *(*int32)(unsafe.Add(a,_consts[48]))
if em!=0{goto bx
}
by:eu= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[eu].(func(*base.Module,int32))(m,h)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto e
t:ek= *_i32(a,uint32(l0)+528)
if ek==0{goto s
}
Fn22852(m,l0,h)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto e
ai:eh= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(h))=eh
*_i32(a,uint32(l0)+344)=h
goto e
bx:en= *(*int32)(unsafe.Add(a,_consts[57]))
eo=m.T0[en].(func(*base.Module,int32)int32)(m,h)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=28166848
er= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=er-eo
es=28166884
et= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=et-1
goto by
aj:ex=int32(*_u8(a,uint32(l0)+87))
if ex==0{bV=bT
goto ak
}
goto u
goto u
}
func Fn23737(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bG,ef,W,eg,bH,eh,E,bI,i,g,X,Y,v,b,bJ,j int32
var k,F,Z,G,H,ar,aa,ab,ac,ad,as,ei,bK,c,bL,bM int32
var ej,ek,el,em,I,bN,bO,l,bP,en,bQ,bR,bS,eo,bT,ep int32
var bU,bV,eq,bW,er,ae,at,bX,bY,J,bZ,es,b0,b1,et,a0 int32
var b2,eu,b3,b4,b5,ev,a1,ew,b6,ex,ey,ez,b7,eA,b8,eB int32
var eC,eD,a2,a3,a4,b9,eE,eF,ca,eG,au,eH,eI,x,cb,av int32
var aw,ax,cc,a5,cd,a6,eJ,eK,eL,eM,ce,eN,eO,cf,cg,eP int32
var a7,ay,ch,az,ci,cj,a8,eQ,eR,eS,ck,cl,cm,cn,co,n int32
var a9,cp,ba,K,eT,aA,eU,cq,cr,eV,cs,ct,y,cu,cv,cw int32
var aB,d,aC,aD,bb,bc,aE,af,ag,aF,eW,cx,cy,bd,cz,eX int32
var be,cA,eY,eZ,cB,L,N,e0,cC,cD,e1,cE,z,e2,e3,aG int32
var cF,e4,e5,o,A,O,ah,aH,cG,cH,p,cI,e6,e7,cJ,cK int32
var P,e8,e9,fa,fb,cL,aI,fc,cM,cN,bf,aJ,fd,cO,bg,fe int32
var ff,fg,cP,fh,cQ,fi,fj,fk,cR,fl,fm,fn,bh,bi,bj,cS int32
var fo,fp,cT,fq,fr,cU,cV,bk,bl,cW,cX,aK,aL,aM,fs,ft int32
var cY,w,cZ,c0,bm,bn,c1,c2,c3,c4,aN,aO,aP,c5,c6,c7 int32
var c8,q,bo,bp,c9,bq,da,db,dc,br,dd,de,df,dg,bs,Q int32
var dh,fu,di,fv,dj,bt,dk,fw,dl,fx,fy,fz,fA,dm,dn,do int32
var dp,dq,aQ,dr,aR,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC int32
var dD,R,h,B,dE,dF,dG,r,s int32
var ai,dH,bu,dI,S,t,u,bv,C,aj,bw,fB,ak,aS,e,dJ int64
var dK,f,dL,T,bx,dM,dN,aT,dO,dP,fC,fD,by,dQ,aU,dR int64
var dS,dT,dU,dV,dW,al,aV,dX,fE,dY,dZ,bz,am,bA,d0,bB int64
var d1,d2,d3,fF,d4,aW,an,d5,d6,bC,d7,ao,d8,d9,aX,ea int64
var bD,ap,bE,aY,eb,aq,bF,ec,D,U,V,aZ,ed,ee int64
_,_=fg,fy
bG=0
ai=0
ef=m.G0
W=ef-112
m.G0=W
eg= *_i32(a,uint32(l0))
bH= *_i32(a,uint32(eg))
if l4==bG{goto p
}
eh=int32(*_u8(a,uint32(bH)+80))
if eh&64==0{goto p
}
r=0
s=W
b:m.G0=s+112
return base.I32_extend8_s(r)
p:E=int32(*_u16(a,uint32(l1)))
if 63<uint32(E){goto E
}
dH= -1
bu=base.I64_extend_i32_u(E)
dI=dH<<(uint(bu)%64)^dH
if E==0{goto F
}
if l3&2051!=0{goto G
}
bI=386
H:i=l0
g=l1
X=l2
Y=l5
v=l6
b=W
S=ai
bJ=bG
j=E
t=ai
k=base.B2i32(E==0)
u=bu
F=l1+8
bv=ai
Z=bH
C=dI
G=bI
H=l0+80
aj=base.I64_extend_i32_u(l4)
bw=ai
ar=l0+496
aa=l3&64
ab=l3&128
ac=l3&192
ad=l3&2048
as=l0+508
I:if t!=0{goto J
}
ak=bv
K:if uint64(t)<uint64(aj){goto L
}
c=Y
M:bL= *_i32(a,uint32(c)+40)
if bL&1024!=0{goto N
}
el= *_i32(a,uint32(i)+4)
em=int32(*_u8(a,uint32(c)+16))
I= *_i32(a,uint32(el+em*48)+24)
if j!=0{goto O
}
au=bL
T=S
P: *_i64(a,uint32(b)+8)=T
if au&4096!=0{aP=i
c5=g
c6=X
c7=Y
c8=v
q=b
bA=T
bo=c
bp=j
d0=t
c9=k
bB=u
bq=F
d1=ak
da=Z
d2=C
db=G
dc=H
d3=aj
br=ar
dd=aa
de=ab
df=ac
dg=ad
bs=as
goto q
}
if au&256!=0{goto Q
}
ba=0
K= *_i32(a,uint32(c)+32)
if K==ba{r=ba
s=b
goto b
}
eT=int32(*_u8(a,uint32(K)+55))
if eT&4!=0{r=ba
s=b
goto b
}
aA=0
eU=int32(*_u8(a,uint32(K)+54))
cq=base.B2i32(au&32768==aA)&base.B2i32(eU!=aA)
cr=int32(*_u16(a,uint32(K)+52))
if cr==aA{am=T
aN=cq
aO=aA
goto m
}
eV=int32(*_u16(a,uint32(K)+50))
dW=T
y=K
cu=cq
cv=eV
cw=cr
R:aB=0
d=aB
al=dW
aC=cu
aD=aB
bb= -1
bc=4
aE=aB
af=aB
S:ag=1
aF=int32(*_u16(a,uint32(c)+24))
if uint32(aF)<=uint32(d){L=ag
N=k
goto g
}
eW=int32(*_u16(a,uint32(c)+46))
if uint32(d)<uint32(eW){L=ag
N=k
goto g
}
cx= *_i32(a,uint32(c)+52)
cy= *_i32(a,uint32(cx+d<<2))
bd=int32(*_u16(a,uint32(cy)+12))
if G&bd!=0{goto T
}
if bd&1==0{L=ag
N=k
goto g
}
if d==aF-1{L=ag
N=k
goto g
}
eX= *_i32(a,uint32(cy))
be=cx+bc
cA=aF+bb
U:eY= *_i32(a,uint32(be))
eZ= *_i32(a,uint32(eY))
if eZ==eX{goto V
}
cB=cA-1
if cB!=0{be=be+4
cA=cB
goto U
}
L=ag
N=k
g:if y!=0{goto W
}
cF=0
o= -1
A=cF
O=base.B2i32(aC&255!=cF)
i:if N!=0{goto j
}
aV=0
ah=L
X:dX=int64(1)<<(uint(aV)%64)
if al&dX!=0{w=ah
goto d
}
aH=base.I32_wrap_i64(aV)<<4
cG=F+aH
cH= *_i32(a,uint32(cG))
if cH==0{w=ah
goto d
}
p=cH
Y:cI= *_i32(a,uint32(p)+4)
if cI&532480==0{goto r
}
if cI&524288!=0{goto Z
}
e7=int32(*_u8(a,uint32(p)))
if e7!=114{goto r
}
cJ=p+12
aa:cK= *_i32(a,uint32(cJ))
if cK!=0{p=cK
goto Y
}
w=ah
d:if w&255==0{goto j
}
dZ=aV+1
if uint64(dZ)<uint64(u){aV=dZ
ah=1
goto X
}
j:if uint32(cv)<=uint32(d){goto ab
}
cZ=0
ac:if d!=0{goto ad
}
c0=0
ae:am=al
aN=c0
aO=aD
m:if(aN|aO)&255!=0{aP=i
c5=g
c6=X
c7=Y
c8=v
q=b
bA=am
bo=c
bp=j
d0=t
c9=k
bB=u
bq=F
d1=ak
da=Z
d2=C
db=G
dc=H
d3=aj
br=ar
dd=aa
de=ab
df=ac
dg=ad
bs=as
goto q
}
R=1
h=b
D=am
B=j
U=u
V=C
h:if D!=V{goto af
}
dE=h
dF=B
ag:r=dF
s=dE
goto b
E:r=0
s=W
goto b
af:if R==0{goto ah
}
dG=0
if uint32(B)<2{r=dG
s=h
goto b
}
aZ=U+1
ai:ed= -1
if ed<<(uint(aZ-2)%64)|D!=ed{goto aj
}
r=base.I32_wrap_i64(aZ)-2
s=h
goto b
F:R=0
h=W
D=ai
B=E
U=bu
V=dI
goto h
G:bI=387
goto H
ak:R=dD
h=aQ
D=ap
B=aR
U=aY
V=aq
goto h
J:fB= *_i64(a,uint32(bJ)+8)
ak=fB|bv
goto K
s:dD=0
if uint64(aq)<=uint64(ap){R=dD
h=aQ
D=ap
B=aR
U=aY
V=aq
goto h
}
if uint64(bE)<uint64(bF){i=dm
g=dn
X=do
Y=dp
v=dq
b=aQ
S=ap
bJ=dr
j=aR
t=bE+1
k=ds
u=aY
F=dt
bv=eb
Z=du
C=aq
G=dv
H=dw
aj=bF
bw=ec
ar=dx
aa=dy
ab=dz
ac=dA
ad=dB
as=dC
goto I
}
goto ak
L:ei= *_i32(a,uint32(X)+24)
bK= *_i32(a,uint32(ei+base.I32_wrap_i64(t)<<2))
if ad!=0{dm=i
dn=g
do=X
dp=Y
dq=v
aQ=b
ap=S
dr=bK
aR=j
bE=t
ds=k
aY=u
dt=F
eb=ak
du=Z
aq=C
dv=G
dw=H
bF=aj
ec=bw
dx=ar
dy=aa
dz=ab
dA=ac
dB=ad
dC=as
goto s
}
c=bK
goto M
N:bM=1
ej=int32(*_u8(a,uint32(c)+29))
if ej==0{R=bM
h=b
D=S
B=j
U=u
V=C
goto h
}
ek= *_i32(a,uint32(i)+8)
if ek!=g{R=bM
h=b
D=S
B=j
U=u
V=C
goto h
}
dE=b
dF=j
goto ag
O:aS=0
e=S
al:dJ=int64(1)<<(uint(aS)%64)
if e&dJ!=0{f=e
goto a
}
bN=F+base.I32_wrap_i64(aS)<<4
bO= *_i32(a,uint32(bN))
if bO==0{f=e
goto a
}
l=bO
am:bP= *_i32(a,uint32(l)+4)
if bP&532480!=0{goto an
}
eo=int32(*_u8(a,uint32(l)))
bT=eo
ao:switch bT&255-168{case 0,2:goto ap
default:f=e
}
a:dL=aS+1
if dL!=u{aS=dL
e=f
goto al
}
eG= *_i32(a,uint32(c)+40)
au=eG
T=f
goto P
an:if bP&524288!=0{goto aq
}
bQ=int32(*_u8(a,uint32(l)))
if bQ!=114{bT=bQ
goto ao
}
bR=l+12
ar:bS= *_i32(a,uint32(bR))
if bS!=0{l=bS
goto am
}
f=e
goto a
aq:en= *_i32(a,uint32(l)+20)
bR=en+8
goto ar
ap:ep= *_i32(a,uint32(l)+28)
if ep!=I{f=e
goto a
}
bU=int32(*_u16(a,uint32(l)+32))
bV=0
*_u8(a,uint32(b)+40)=uint8(bV)
*_i32(a,uint32(b)+20)=H
*_i32(a,uint32(b)+16)=H
*_i32(a,uint32(b)+36)=G
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+44)=I
*_i32(a,uint32(b)+32)=bV
eq=257
*_u16(a,uint32(b)+41)=uint16(eq)
if bU==65534{f=e
goto a
}
*_u16(a,uint32(b)+88)=uint16(bU)
bW=Fn23709(m,b+16)
a=m.M
er=m.ExcPending
if er!=0{goto e
}
if bW==0{f=e
goto a
}
ae=bW
at=0
as:dK= *_i64(a,uint32(ae)+32)
if dK&(ak^-1)==0{goto at
}
J=at
au:bZ=Fn23709(m,b+16)
a=m.M
es=m.ExcPending
if es!=0{goto e
}
if bZ!=0{ae=bZ
at=J
goto as
}
if J==0{f=e
goto a
}
b0=int32(*_u16(a,uint32(J)+12))
if b0!=1{goto t
}
b1=int32(*_u16(a,uint32(c)+44))
if b1==0{f=e
goto a
}
et= *_i32(a,uint32(c)+52)
a0=et
b2=b1
av:eu= *_i32(a,uint32(a0))
if J==eu{goto t
}
b3=b2-1
if b3!=0{a0=a0+4
b2=b3
goto av
}
f=e
goto a
e:return 0
u:if b5&130==0{goto n
}
ev=int32(*_i16(a,uint32(l)+32))
if ev<0{goto n
}
a1= *_i32(a,uint32(i))
ew= *_i32(a,uint32(bN))
b6=Fn23081(m,a1,ew)
a=m.M
ex=m.ExcPending
if ex!=0{goto e
}
if b6==0{goto aw
}
b7=b6
ax:eA= *_i32(a,uint32(b4))
b8=Fn23080(m,a1,eA)
a=m.M
eB=m.ExcPending
if eB!=0{goto e
}
if b8==0{f=e
goto a
}
eC= *_i32(a,uint32(b8))
eD= *_i32(a,uint32(b7))
a2=eD
a3=eC
ay:a4=int32(*_u8(a,uint32(a2)))
b9=int32(*_u8(a,uint32(a3)))
if a4==b9{goto az
}
eE=int32(*_u8(a,uint32(a4)+uint32(_consts[73])))
eF=int32(*_u8(a,uint32(b9)+uint32(_consts[73])))
if eE!=eF{f=e
goto a
}
aA:ca=1
a2=a2+ca
a3=a3+ca
goto ay
at:if dK==0{goto aB
}
aC:if at!=0{goto aD
}
bY=ae
aE:J=bY
goto au
aB:bX=int32(*_u16(a,uint32(ae)+12))
if bX&130!=0{b4=ae
b5=bX
goto u
}
goto aC
aD:bY=at
goto aE
t:b4=J
b5=b0
goto u
n:f=e|dJ
goto a
aw:ey= *_i32(a,uint32(a1))
ez= *_i32(a,uint32(ey)+8)
b7=ez
goto ax
az:if a4!=0{goto aA
}
goto n
q:fF= *_i64(a,uint32(bo)+8)
d4=fF|bw
if bp!=0{goto aF
}
bD=bA
aG: *_i64(a,uint32(q)+8)=bD
dm=aP
dn=c5
do=c6
dp=c7
dq=c8
aQ=q
ap=bD
dr=bo
aR=bp
bE=d0
ds=c9
aY=bB
dt=bq
eb=d1
du=da
aq=d2
dv=db
dw=dc
bF=d3
ec=d4
dx=br
dy=dd
dz=de
dA=df
dB=dg
dC=bs
goto s
v:ct=1
dW=dV
y=0
cu=ct
cv=cs
cw=ct
goto R
w:dV=T
cs=0
goto v
Q:eH= *_i32(a,uint32(c)+36)
if eH==0{goto w
}
eI=int32(*_u8(a,uint32(Z)+83))
if eI&16!=0{goto w
}
x=0
cb=8
av=b+cb
bx= *_i64(a,uint32(av))
aw= *_i32(a,uint32(c)+36)
dM= -1
ax=g-cb
aH:cc=ax+16
dN=1
aT=dM+dN
dO=dN<<(uint(aT)%64)
if dO&bx!=0{dM=aT
ax=cc
goto aH
}
a5= *_i32(a,uint32(aw))
if a5<=0{n=x
goto c
}
dP=int64(*_i32(a,uint32(g)))
if dP<=aT{n=x
goto c
}
cd=int32(*_u16(a,uint32(aw)+20))
if cd==0{n=x
goto c
}
a6= *_i32(a,uint32(cc))
eJ=int32(*_u8(a,uint32(a6)))
switch eJ-168{case 0,2:goto aI
default:n=x
}
c:a9=n
x:dU= *_i64(a,uint32(b)+8)
if a9==0{dV=dU
cs=x
goto v
}
cp=0
am=dU
aN=cp
aO=cp
goto m
aI:eK= *_i32(a,uint32(a6)+28)
if eK!=I{n=x
goto c
}
eL=int32(*_i16(a,uint32(a6)+32))
if eL!=cd-1{n=x
goto c
}
eM=int32(*_u16(a,uint32(i)+40))
ce=eM&64
if ce!=0{by=bx
a7=0
goto y
}
eN=int32(*_u8(a,uint32(aw)+16))
eO=int32(*_u8(a,uint32(ax+24)))
cf=eN^eO
if cf&2!=0{a9=0
goto x
}
cg=0
if cf&1==cg{by=bx
a7=cg
goto y
}
eP=int32(*_u8(a,uint32(c)+43))
if eP&2!=0{a9=0
goto x
}
fC= *_i64(a,uint32(v))
*_i64(a,uint32(v))=fC|int64(1)<<(uint(base.I64_extend_i32_u(base.I32_wrap_i64(t)))%64)
fD= *_i64(a,uint32(av))
by=fD
a7=1
y:dQ=by|dO
*_i64(a,uint32(av))=dQ
if a5==1{goto f
}
ay=ax+40
ch=a5-1
aU=aT+1
az=aw+32
dR=dQ
aJ:if dP<=aU{goto f
}
ci=int32(*_u16(a,uint32(az+4)))
if ci==0{goto f
}
cj=1
a8= *_i32(a,uint32(ay-8))
eQ=int32(*_u8(a,uint32(a8)))
switch eQ-168{case 0,2:goto aK
default:n=cj
goto c
}
f:n=1
goto c
aK:eR= *_i32(a,uint32(a8)+28)
if eR!=I{goto f
}
eS=int32(*_i16(a,uint32(a8)+32))
if eS!=ci-1{goto f
}
if ce==0{goto aL
}
aM:dS=1
dT=dR|dS<<(uint(aU)%64)
*_i64(a,uint32(av))=dT
cn=16
co=ch-1
if co!=0{ay=ay+cn
ch=co
aU=aU+dS
az=az+cn
dR=dT
goto aJ
}
goto f
aL:ck=int32(*_u8(a,uint32(az)))
cl=int32(*_u8(a,uint32(ay)))
if(ck^cl)&2!=0{goto f
}
cm=1
if cl&cm!=ck&cm^a7{n=cj
goto c
}
goto aM
aN:am=bz
aN=bm
aO=bn
goto m
z:c3=1
c4=d+c3
if c4!=cw{d=c4
al=bz
aC=bm
aD=bn
bb=bb-c3
bc=bc+4
aE=c1
af=c2
goto S
}
goto aN
T:if bd&384!=0{goto aO
}
cz=aC
aP:bz=al
bm=cz
bn=aD
c1=aE
c2=af
goto z
aO:cz=0
goto aP
V:L=0
N=1
goto g
aQ:if 0<=z{goto aR
}
o=z
A=aG
O=base.B2i32(z!= -2)
goto i
W:e0= *_i32(a,uint32(y)+4)
cC=int32(*_u16(a,uint32(e0+d<<1)))
cD= *_i32(a,uint32(y)+12)
e1=int32(*_u16(a,uint32(cD)+32))
if cC==e1{goto aS
}
cE=cC
aT:z=base.I32_extend16_s(cE)
e2= *_i32(a,uint32(y)+28)
e3=int32(*_u8(a,uint32(e2+d)))
aG=e3&1
if aC&255!=0{goto aQ
}
o=z
A=aG
O=0
goto i
aS:cE= -1
goto aT
aR:if uint32(d)<uint32(aF){o=z
A=aG
O=1
goto i
}
e4= *_i32(a,uint32(cD)+4)
e5=int32(*_u8(a,uint32(e4+z*12)+4))
o=z
A=aG
O=base.B2i32(e5&15!=0)
goto i
aU:if ac!=0{goto aV
}
P=0
aW:if-1<=o{goto aX
}
fb= *_i32(a,uint32(y)+40)
cL= *_i32(a,uint32(fb+d<<4)+8)
aI=p
aY:fc=int32(*_u8(a,uint32(aI)+5))
if fc&32==0{cN=aI
goto aZ
}
cM= *_i32(a,uint32(aI)+12)
if cM!=0{aI=cM
goto aY
}
cN=0
aZ:bf=0
if cL==bf{bg=bf
goto A
}
aJ=cL
a0:fd=int32(*_u8(a,uint32(aJ)+5))
if fd&32==0{goto a1
}
cO= *_i32(a,uint32(aJ)+12)
if cO!=0{aJ=cO
goto a0
}
bg=bf
A:fe=Fn23652(m,0,cN,bg,I)
a=m.M
ff=m.ExcPending
if ff!=0{goto e
}
if fe!=0{w=P
goto d
}
a2:fg=base.B2i32(o== -1)
if o== -1{goto B
}
cP= *_i32(a,uint32(i))
fh= *_i32(a,uint32(cG))
cQ=Fn23081(m,cP,fh)
a=m.M
fi=m.ExcPending
if fi!=0{goto e
}
if cQ==0{goto a3
}
cR=cQ
a4:fl= *_i32(a,uint32(y)+32)
fm= *_i32(a,uint32(fl+d<<2))
fn= *_i32(a,uint32(cR))
bh=fn
bi=fm
a5:bj=int32(*_u8(a,uint32(bh)))
cS=int32(*_u8(a,uint32(bi)))
if bj==cS{goto a6
}
fo=int32(*_u8(a,uint32(bj)+uint32(_consts[73])))
fp=int32(*_u8(a,uint32(cS)+uint32(_consts[73])))
if fo!=fp{w=P
goto d
}
a7:cT=1
bh=bh+cT
bi=bi+cT
goto a5
r:goto aU
Z:e6= *_i32(a,uint32(p)+20)
cJ=e6+8
goto aa
aV:P=ah
goto aW
aX:e8=int32(*_u8(a,uint32(p)))
switch e8-168{case 0,2:default:w=P
goto d
}
e9= *_i32(a,uint32(p)+28)
if e9!=I{w=P
goto d
}
fa=int32(*_i16(a,uint32(p)+32))
if o!=fa{w=P
goto d
}
goto a2
a1:bg=aJ
goto A
B:if ab!=0{goto a8
}
a9:if aa!=0{goto ba
}
if aE!=0{goto bb
}
bk=1
bl=int32(*_u8(a,uint32(g+aH)+16))
cW=bl&bk
cX=cW^A
if cW==A{aK=bl
aL=bk
aM=cX
goto o
}
fE= *_i64(a,uint32(v))
*_i64(a,uint32(v))=fE|int64(1)<<(uint(t)%64)
aK=bl
aL=bk
aM=cX
o:if aK&2!=0{goto bc
}
bd:dY=al|dX
*_i64(a,uint32(b)+8)=dY
if o== -1{goto be
}
cY=aD
bf:bz=dY
bm=O
bn=cY
c1=aL
c2=aM
goto z
a3:fj= *_i32(a,uint32(cP))
fk= *_i32(a,uint32(fj)+8)
cR=fk
goto a4
a6:if bj!=0{goto a7
}
goto B
a8:fq=d+1
*_u16(a,uint32(c)+30)=uint16(fq)
goto a9
ba:fr=int32(*_u8(a,uint32(g+aH)+16))
aK=fr
aL=aE
aM=af
goto o
bb:cU=1
cV=int32(*_u8(a,uint32(g+aH)+16))
if(A^af)&255==cV&cU{aK=cV
aL=cU
aM=af
goto o
}
goto j
bc:fs=int32(*_u16(a,uint32(c)+24))
if d!=fs{goto j
}
ft= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=ft|524288
goto bd
be:cY=1
goto bf
ab:cZ=O
goto ac
ad:c0=cZ
goto ae
aF:aW=0
an=bA
bg:d5=int64(1)<<(uint(aW)%64)
if an&d5!=0{aX=an
goto C
}
Q= *_i32(a,uint32(bq+base.I32_wrap_i64(aW)<<4))
if Q==0{ao=0
goto k
}
dh= *_i32(a,uint32(Q)+4)
fu=int32(*_u8(a,uint32(Q)))
if fu!=168{goto D
}
if dh&32!=0{goto D
}
d6=1
di= *_i32(a,uint32(Q)+28)
fv= *_i32(a,uint32(aP)+504)
if di==fv{ao=d6
goto k
}
dj= *_i32(a,uint32(aP)+500)
if dj<2{goto l
}
bt=bs
dk=dj-1
bC=d6
bh:fw= *_i32(a,uint32(bt))
if di!=fw{goto bi
}
ao=int64(1)<<(uint(bC)%64)
k:d8=0
if ao&(d4^-1)==d8{goto bj
}
d9=d8
bk:aX=an|d9
C:ea=aW+1
if ea!=bB{aW=ea
an=aX
goto bg
}
bD=aX
goto aG
l: *_i32(a,uint32(q)+24)=15580
*_i32(a,uint32(q)+20)=15581
*_i32(a,uint32(q)+16)=0
fx=1
*_u16(a,uint32(q)+36)=uint16(fx)
fy=Fn23462(m,q+16,Q)
a=m.M
fz=m.ExcPending
if fz!=0{goto e
}
fA=int32(*_u16(a,uint32(q)+36))
if fA==0{aX=an
goto C
}
ao=0
goto k
D:if dh&8454144!=0{goto l
}
d7=Fn23738(m,br,Q)
a=m.M
if d7!=0{ao=d7
goto k
}
goto l
bi:dl=dk-1
if dl!=0{bt=bt+4
dk=dl
bC=bC+1
goto bh
}
goto l
bj:d9=d5
goto bk
ah:r=255
s=h
goto b
aj:ee=aZ-1
if 3<=ee{aZ=ee
goto ai
}
r=dG
s=h
goto b
}
func Fn23743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var N,br,cV,cW,cX,cY,O,cZ,aH,bs,c0,c1,c2,ae,bt,c3 int32
var p,f,c4,bu,c5,c6,B,c,af,c7,aI,bv,bw,c8,bx,by int32
var c9,da,db,bz,dc,dd,P,de,bA,bB,aJ,Q,bC,df,dg,bD int32
var dh,bE,di,dj,R,dk,bF,bG,bH,aK,bI,bJ,bK,C,bL,bM int32
var bN,dl,dm,aL,dn,do,dp,dq,dr,ds,aM,bO,bP,bQ,bR,aN int32
var bS,bT,dt,du,bU,bV,y,dv,dw,dx,dy,bW,dz,dA,t,bX int32
var q,dB,bY,dC,bZ,u,dD,dE,dF,S,aO,ag,dG,b0,aP,b1 int32
var i,j,dH,b2,dI,b3,b4,aQ,ah,dJ,dK,dL,aR,dM,dN,dO int32
var dP,aS,aT,aU,b5,ai,dQ,b6,aV,b7,aW,dR,dS,dT,aX,dU int32
var dV,dW,dX,aY,aZ,T,U,b8,dY,D,g,dZ,d0,d1,d2,b9 int32
var d3,d4,ca,d5,a0,cb,a1,a2,cc,cd,a3,aj,d6,ce,d7,d8 int32
var d9,cf,a4,cg,a5,a6,ch,ci,a7,ak,ea,cj,eb,ec,ed,ck int32
var al,cl,cm,k,cn,v,a8,co,a9,cp,ee,cq,cr,ef,ba,am int32
var eg,eh,ei,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
var ej,w,d,h,r,e,b,bb,s,V,bc,x,E,W,ek,bd int32
var z,be,el,cs,em,en,eo,F,bf,bg,ep,eq,ct,cu,cv,bh int32
var er,bi,es,et,X,eu,ev,bj,cw,cx,cy,cz,bk,aA,l,cA int32
var A,ew,ex,ey,G,aB,ez,eA,eB,eC,Y,cB,eD,bl,bm,aC int32
var eE,eF,eG,eH,Z,aD,aE,bn,eI,cC,eJ,eK,eL,aF,eM,eN int32
var cD,bo,cE,cF,eO,cG,bp,eP,eQ,eR,eS,aa,cH,n,eT,eU int32
var eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,H int32
var I,J,K,o,L,aG,fa,fb,fc,cI,cJ,fd,fe,ff,cK,fg int32
var fh,ab,fi,cL,cM,bq,ac,cN,fj,fk,cO,fl,cP,fm,fn,ad int32
var fo,cQ,cR int32
var cS,fp,fq,cT,cU,fr,fs int64
_,_,_,_,_,_,_=c0,ek,em,eJ,eQ,e4,e6
N=0
br= *_i32(a,uint32(l1))
cV=int32(*_u8(a,uint32(br)))
switch cV-45{case 0,9:goto C
default:case 6:goto D
}
c3=m.G0
p=c3-16
m.G0=p
f= *_i32(a,uint32(l2)+84)
c4=int32(*_u8(a,uint32(f)+41))
if c4&4!=0{B=l4
goto j
}
bu= *_i32(a,uint32(f)+32)
if bu==0{B=l4
goto j
}
c5= *_i32(a,uint32(bu)+28)
c6=int32(*_u8(a,uint32(c5+l3)))
B=l4^base.B2i32(c6!=0)
j:c= *_i32(a,uint32(l1))
af= *_i32(a,uint32(l0)+8)
if 0<l3{goto E
}
F:aK=int32(*_u16(a,uint32(f)+44))
if aK<=l3{y=N
goto k
}
bI=aK-l3
bJ=bI&3
bK= *_i32(a,uint32(f)+52)
if uint32(l3-aK)<=4294967292{goto G
}
bQ=l3
bR=N
H:aN=bK+bQ<<2
bS=bJ
bT=bR
I:dt= *_i32(a,uint32(aN))
du= *_i32(a,uint32(dt))
bU=bT+base.B2i32(du==c)
bV=bS-1
if bV!=0{aN=aN+4
bS=bV
bT=bU
goto I
}
y=bU
k: *_i32(a,uint32(p)+12)=0
dv=int32(*_u8(a,uint32(c)+5))
if dv&16!=0{goto J
}
K:bW=0
dz=Fn23658(m,l0,c,4,bW,bW,p+12)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
w=l1
d=l2
h=l3
r=l5
e=N
b=af
bb=y
s=f
V=l0
bc=c
x=p
E=dz
W=B
l:ek=base.B2i32(W==base.B2i32(E==4))
if W==base.B2i32(E==4){goto L
}
bd=32
M:z= *_i32(a,uint32(x)+12)
be= *_i32(a,uint32(b)+108)
el= *_i32(a,uint32(b)+112)
if el<=be{goto N
}
*_i32(a,uint32(b)+108)=be+1
eo= *_i32(a,uint32(b)+104)
F=eo+be*20
bf=0
*_i32(a,uint32(F)+16)=bf
*_i64(a,uint32(F)+8)=0
*_i32(a,uint32(F)+4)=z
*_u16(a,uint32(F)+2)=uint16(bf)
*_u8(a,uint32(F))=uint8(bd)
*_u8(a,uint32(F)+1)=uint8(bf)
O:bg= *_i32(a,uint32(s)+40)
*_i32(a,uint32(s)+40)=bg|2048
ep= *_i32(a,uint32(d)+76)
if ep==0{goto P
}
Q:if h<=0{goto m
}
if bg&1048576!=0{goto m
}
*_i32(a,uint32(s)+40)=bg|264192
m:cu= *_i32(a,uint32(d)+76)
cv=cu+bb
*_i32(a,uint32(d)+76)=cv
bh= *_i32(a,uint32(d)+80)
er= *_i32(a,uint32(w)+4)
bi= *_i32(a,uint32(er))
es= *_i32(a,uint32(bi))
et= *_i32(a,uint32(es))
cT=base.I64_extend_i32_u(cv*20)
X=Fn22872(m,et,cT+16)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if X!=0{goto R
}
*_i64(a,uint32(d)+76)=0
e:if e==0{H=w
I=d
J=r
K=x
goto d
}
n= *_i32(a,uint32(V))
if n==0{goto n
}
eT= *_i32(a,uint32(n)+356)
if uint32(eT)<=uint32(e){goto o
}
eU= *_i32(a,uint32(n)+348)
if uint32(eU)<=uint32(e){goto S
}
eW= *_i32(a,uint32(n)+352)
if uint32(e)<uint32(eW){goto o
}
eX= *_i32(a,uint32(n)+336)
*_i32(a,uint32(e))=eX
*_i32(a,uint32(n)+336)=e
H=w
I=d
J=r
K=x
d:m.G0=K+16
o=H
L=I
aG=J
f:fa= *_i32(a,uint32(L)+84)
fb=int32(*_u8(a,uint32(fa)+42))
if fb&32!=0{goto T
}
U:cI=int32(*_u16(a,uint32(o)+10))
if cI&4!=0{goto b
}
cJ= *_i32(a,uint32(L))
if cJ!=0{goto V
}
W:cU= *_i64(a,uint32(L)+88)
fr= *_i64(a,uint32(o)+40)
if cU&fr!=0{goto b
}
ff=cI|4
*_u16(a,uint32(o)+10)=uint16(ff)
cK= *_i32(a,uint32(o)+16)
if cK<0{goto b
}
fg= *_i32(a,uint32(o)+4)
fh= *_i32(a,uint32(fg)+24)
ab=fh+cK*48
fi=int32(*_u8(a,uint32(ab)+14))
cL=fi-1
*_u8(a,uint32(ab)+14)=uint8(cL)
if cL&255!=0{goto b
}
cM=int32(*_u16(a,uint32(ab)+10))
if cM&4!=0{goto b
}
bq=cM
ac=ab
cN=ab+10
X:if cJ!=0{goto Y
}
Z:fs= *_i64(a,uint32(ac)+40)
if fs&cU!=0{goto b
}
if bq&1024!=0{goto aa
}
cO=4
ab:fl=cO|bq
*_u16(a,uint32(cN))=uint16(fl)
cP= *_i32(a,uint32(ac)+16)
if cP<0{goto b
}
fm= *_i32(a,uint32(ac)+4)
fn= *_i32(a,uint32(fm)+24)
ad=fn+cP*48
fo=int32(*_u8(a,uint32(ad)+14))
cQ=fo-1
*_u8(a,uint32(ad)+14)=uint8(cQ)
if cQ&255!=0{goto b
}
cR=int32(*_u16(a,uint32(ad)+10))
if cR&4==0{bq=cR
ac=ad
cN=ad+10
goto X
}
b:return aG
D:O= *_i32(a,uint32(l0)+8)
cZ= *_i32(a,uint32(O)+112)
aH= *_i32(a,uint32(O)+108)
if cZ<=aH{goto ac
}
*_i32(a,uint32(O)+108)=aH+1
c2= *_i32(a,uint32(O)+104)
ae=c2+aH*20
bt=0
*_i32(a,uint32(ae)+16)=bt
*_i32(a,uint32(ae)+12)=bt
*_i32(a,uint32(ae)+8)=l5
*_i64(a,uint32(ae))=77
o=l1
L=l2
aG=l5
goto f
C:cW= *_i32(a,uint32(br)+16)
cX=Fn23601(m,l0,cW,l5)
a=m.M
cY=m.ExcPending
if cY==0{o=l1
L=l2
aG=cX
goto f
}
a:return 0
ac:bs=0
c0=Fn23055(m,O,77,bs,l5,bs)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
o=l1
L=l2
aG=l5
goto f
E:c7= *_i32(a,uint32(f)+52)
aI=c7
bv=l3
ad:bw= *_i32(a,uint32(aI))
if bw==0{goto p
}
c8= *_i32(a,uint32(bw))
if c8!=c{goto p
}
bx=int32(*_u16(a,uint32(l1)+10))
if bx&4!=0{goto c
}
by= *_i32(a,uint32(l2))
if by!=0{goto ae
}
af:cS= *_i64(a,uint32(l2)+88)
fp= *_i64(a,uint32(l1)+40)
if cS&fp!=0{goto c
}
db=bx|4
*_u16(a,uint32(l1)+10)=uint16(db)
bz= *_i32(a,uint32(l1)+16)
if bz<0{goto c
}
dc= *_i32(a,uint32(l1)+4)
dd= *_i32(a,uint32(dc)+24)
P=dd+bz*48
de=int32(*_u8(a,uint32(P)+14))
bA=de-1
*_u8(a,uint32(P)+14)=uint8(bA)
if bA&255!=0{goto c
}
bB=int32(*_u16(a,uint32(P)+10))
if bB&4!=0{goto c
}
aJ=bB
Q=P
bC=P+10
ag:if by!=0{goto ah
}
ai:fq= *_i64(a,uint32(Q)+40)
if fq&cS!=0{goto c
}
if aJ&1024!=0{goto aj
}
bD=4
ak:dh=bD|aJ
*_u16(a,uint32(bC))=uint16(dh)
bE= *_i32(a,uint32(Q)+16)
if bE<0{goto c
}
di= *_i32(a,uint32(Q)+4)
dj= *_i32(a,uint32(di)+24)
R=dj+bE*48
dk=int32(*_u8(a,uint32(R)+14))
bF=dk-1
*_u8(a,uint32(R)+14)=uint8(bF)
if bF&255!=0{goto c
}
bG=int32(*_u16(a,uint32(R)+10))
if bG&4==0{aJ=bG
Q=R
bC=R+10
goto ag
}
c:H=l1
I=l2
J=l5
K=p
goto d
p:bH=bv-1
if bH!=0{aI=aI+4
bv=bH
goto ad
}
goto F
ae:c9= *_i32(a,uint32(l1))
da=int32(*_u8(a,uint32(c9)+4))
if da&1==0{goto c
}
goto af
ah:df= *_i32(a,uint32(Q))
dg=int32(*_u8(a,uint32(df)+4))
if dg&1==0{goto c
}
goto ai
aj:bD=512
goto ak
G:C=bK+l3<<2
bL=l3
bM=bI& -4
bN=N
al:dl= *_i32(a,uint32(C))
dm= *_i32(a,uint32(dl))
aL=4
dn= *_i32(a,uint32(C+aL))
do= *_i32(a,uint32(dn))
dp= *_i32(a,uint32(C+8))
dq= *_i32(a,uint32(dp))
dr= *_i32(a,uint32(C+12))
ds= *_i32(a,uint32(dr))
aM=bN+base.B2i32(dm==c)+base.B2i32(do==c)+base.B2i32(dq==c)+base.B2i32(ds==c)
bO=bL+aL
bP=bM-aL
if bP!=0{C=C+16
bL=bO
bM=bP
bN=aM
goto al
}
if bJ==0{y=aM
goto k
}
bQ=bO
bR=aM
goto H
am:t= *_i32(a,uint32(l0))
bX=0
q=Fn23499(m,t,c,bX,bX)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
bY=5
dC=int32(*_u8(a,uint32(t)+87))
if dC!=0{an=l1
ao=l2
ap=l3
aq=l5
ar=N
as=af
at=y
au=f
av=l0
aw=c
ax=p
ay=bY
az=B
goto q
}
bZ= *_i32(a,uint32(q)+20)
if bZ!=0{goto an
}
ao:ba=y<<2
am=Fn22872(m,t,base.I64_extend_i32_u(ba))
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if am==0{goto r
}
if ba==0{goto r
}
base.MemoryFill(m,am,int32(0),ba)
r:eh=Fn23658(m,l0,q,4,0,am,p+12)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
an=l1
ao=l2
ap=l3
aq=l5
ar=am
as=af
at=y
au=f
av=l0
aw=c
ax=p
ay=eh
az=B
q:if q==0{w=an
d=ao
h=ap
r=aq
e=ar
b=as
bb=at
s=au
V=av
bc=aw
x=ax
E=ay
W=az
goto l
}
Fn22853(m,t,q)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
w=an
d=ao
h=ap
r=aq
e=ar
b=as
bb=at
s=au
V=av
bc=aw
x=ax
E=ay
W=az
goto l
J:dw= *_i32(a,uint32(c)+20)
dx= *_i32(a,uint32(dw)+20)
dy= *_i32(a,uint32(dx))
if dy!=1{goto am
}
goto K
an:u=bZ
ap:dD= *_i32(a,uint32(q)+20)
if dD==u{goto aq
}
S=0
ar:aO= *_i32(a,uint32(u)+20)
ag=0
dG=int32(*_u16(a,uint32(f)+44))
if l3<dG{goto as
}
D=ag
g=ag
at:if aO!=0{goto au
}
av:if S!=0{goto aw
}
ax: *_i32(a,uint32(u)+20)=g
d2= *_i32(a,uint32(l0)+100)
b9=d2+1
*_i32(a,uint32(l0)+100)=b9
*_i32(a,uint32(u)+16)=b9
if D==0{goto s
}
d3= *_i32(a,uint32(D))
if d3!=1{goto s
}
d4= *_i32(a,uint32(D)+8)
*_i32(a,uint32(D)+8)=0
ca= *_i32(a,uint32(q)+12)
if ca!=0{goto ay
}
az: *_i32(a,uint32(q)+12)=d4
s:if g==0{goto g
}
a0= *_i32(a,uint32(u)+40)
if a0==0{goto t
}
cb= *_i32(a,uint32(a0))
if cb<=0{goto t
}
a1=0
aA:a2=a0+a1<<4
cc=int32(*_u16(a,uint32(a2)+20))
if cc==0{goto u
}
cd= *_i32(a,uint32(g))
if cd<=0{goto v
}
a3=g+20
aj=0
aB:d6=int32(*_u16(a,uint32(a3)))
if cc!=d6{goto aC
}
d7=aj+1
*_u16(a,uint32(a2)+20)=uint16(d7)
d8= *_i32(a,uint32(g))
if aj<d8{goto u
}
v:d9=0
*_u16(a,uint32(a2)+20)=uint16(d9)
u:cf=a1+1
if cf!=cb{a1=cf
goto aA
}
t:a4= *_i32(a,uint32(u)+32)
if a4==0{goto w
}
cg= *_i32(a,uint32(a4))
if cg<=0{goto w
}
a5=0
aD:a6=a4+a5<<4
ch=int32(*_u16(a,uint32(a6)+20))
if ch==0{goto x
}
ci= *_i32(a,uint32(g))
if ci<=0{goto y
}
a7=g+20
ak=0
aE:ea=int32(*_u16(a,uint32(a7)))
if ch!=ea{goto aF
}
eb=ak+1
*_u16(a,uint32(a6)+20)=uint16(eb)
ec= *_i32(a,uint32(g))
if ak<ec{goto x
}
y:ed=0
*_u16(a,uint32(a6)+20)=uint16(ed)
x:ck=a5+1
if ck!=cg{a5=ck
goto aD
}
w:al= *_i32(a,uint32(g))
if al<=0{goto g
}
cl=al&7
cm=0
if 8<=uint32(al){goto aG
}
co=cm
aH:a9=g+co<<4+20
cp=cl
aI:ee=0
*_u16(a,uint32(a9))=uint16(ee)
cq=cp-1
if cq!=0{a9=a9+16
cp=cq
goto aI
}
g:cr= *_i32(a,uint32(u)+44)
if cr!=0{u=cr
goto ap
}
ef=int32(*_u8(a,uint32(t)+87))
if ef!=0{an=l1
ao=l2
ap=l3
aq=l5
ar=0
as=af
at=y
au=f
av=l0
aw=c
ax=p
ay=bY
az=B
goto q
}
goto ao
aq:dE= *_i32(a,uint32(q)+12)
dF= *_i32(a,uint32(dE)+20)
S=dF
goto ar
as:b0=8
aP=l3<<2
b1=l3
i=ag
j=ag
aJ:dH= *_i32(a,uint32(f)+52)
b2= *_i32(a,uint32(dH+aP))
dI= *_i32(a,uint32(b2))
if dI!=c{T=i
U=j
goto h
}
b3= *_i32(a,uint32(b2)+28)
b4=(b3-1)<<4
aQ=aO+b0+b4
ah= *_i32(a,uint32(aQ))
if ah==0{T=i
U=j
goto h
}
if j==0{goto aK
}
aR= *_i32(a,uint32(j))
dM= *_i32(a,uint32(j)+4)
if aR<dM{goto aL
}
dN= *_i32(a,uint32(l0))
dO=Fn23509(m,dN,j,ah)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
aS=dO
aM:aT=0
*_i32(a,uint32(aQ))=aT
if aS==aT{aV=aT
goto aN
}
ai=aS
aO:dQ= *_i32(a,uint32(ai))
b6=4
*_u16(a,uint32(ai+dQ<<(uint(b6)%32)+b6))=uint16(b3)
aV=ai
aN:if S==0{T=i
U=aV
goto h
}
b7=b4+(S+b0)
aW= *_i32(a,uint32(b7))
if i==0{goto aP
}
aX= *_i32(a,uint32(i))
dU= *_i32(a,uint32(i)+4)
if dU<=aX{goto aQ
}
*_i32(a,uint32(i))=aX+1
aY=i+aX<<4
*_i32(a,uint32(aY+20))=0
*_i64(a,uint32(aY+12))=0
*_i32(a,uint32(aY+8))=aW
aZ=i
z: *_i32(a,uint32(b7))=0
T=aZ
U=aV
h:b8=b1+1
dY=int32(*_u16(a,uint32(f)+44))
if b8<dY{aP=aP+4
b1=b8
i=T
j=U
goto aJ
}
D=T
g=U
goto at
aL: *_i32(a,uint32(j))=aR+1
aU=j+aR<<4
b5=0
*_i32(a,uint32(aU+20))=b5
*_i64(a,uint32(aU+12))=0
*_i32(a,uint32(aU+8))=ah
*_i32(a,uint32(aQ))=b5
ai=j
goto aO
aK:dJ= *_i32(a,uint32(l0))
dK=Fn23443(m,dJ,ah)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
aS=dK
goto aM
aP:dR= *_i32(a,uint32(l0))
dS=Fn23443(m,dR,aW)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
aZ=dS
goto z
aQ:dV= *_i32(a,uint32(l0))
dW=Fn23509(m,dV,i,aW)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
aZ=dW
goto z
au:Fn23061(m,t,aO)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto av
aw:Fn23061(m,t,S)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1= *_i32(a,uint32(q)+12)
*_i32(a,uint32(d1)+20)=D
goto ax
ay:Fn22853(m,t,ca)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
goto az
aC:ce=aj+1
if cd!=ce{a3=a3+16
aj=ce
goto aB
}
goto v
aF:cj=ak+1
if ci!=cj{a7=a7+16
ak=cj
goto aE
}
goto y
aG:k=g
cn=cm
aR:v=0
*_u16(a,uint32(k+132))=uint16(v)
*_u16(a,uint32(k+116))=uint16(v)
*_u16(a,uint32(k+100))=uint16(v)
*_u16(a,uint32(k+84))=uint16(v)
*_u16(a,uint32(k+68))=uint16(v)
*_u16(a,uint32(k+52))=uint16(v)
*_u16(a,uint32(k+36))=uint16(v)
*_u16(a,uint32(k+20))=uint16(v)
a8=cn+8
if al&2147483640!=a8{k=k+128
cn=a8
goto aR
}
if cl==0{goto g
}
co=a8
goto aH
L:bd=36
goto M
N:cs=0
em=Fn23055(m,b,bd,z,cs,cs)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto O
P:eq= *_i32(a,uint32(V)+64)
ct=eq-1
*_i32(a,uint32(d)+20)=ct
*_i32(a,uint32(V)+64)=ct
goto Q
R:ev= *_i32(a,uint32(bi)+64)
*_i32(a,uint32(X))=ev
*_i64(a,uint32(X)+8)=cT
*_i32(a,uint32(bi)+64)=X
bj=X+16
if bh==0{goto A
}
cw= *_i32(a,uint32(bh-8))
if cw==0{goto A
}
base.MemoryCopy(m,bj,bh,cw)
A: *_i32(a,uint32(d)+80)=bj
cx=int32(*_u16(a,uint32(s)+44))
if h<cx{goto aS
}
aT:if h<=0{goto e
}
eO=int32(*_u16(a,uint32(s)+41))
if eO&4100!=0{goto e
}
cG= *_i32(a,uint32(d)+8)
bp= *_i32(a,uint32(b)+108)
eP= *_i32(a,uint32(b)+112)
if eP<=bp{goto aU
}
*_i32(a,uint32(b)+108)=bp+1
eS= *_i32(a,uint32(b)+104)
aa=eS+bp*20
cH=0
*_i32(a,uint32(aa)+16)=cH
*_i32(a,uint32(aa)+12)=h
*_i32(a,uint32(aa)+8)=cH
*_i32(a,uint32(aa)+4)=cG
*_i32(a,uint32(aa))=127
goto e
aS:if W==base.B2i32(E==4){goto aV
}
cy=39
aW:cz=0
bk=h<<2
aA=cz
l=bj+cu*20
cA=cx
A=cz
aX:ew= *_i32(a,uint32(s)+52)
ex= *_i32(a,uint32(ew+bk))
ey= *_i32(a,uint32(ex))
if bc==ey{goto aY
}
cD=l
bo=cA
cE=A
aZ:cF=aA+1
if h+cF<bo&65535{bk=bk+4
aA=cF
l=cD
cA=bo
A=cE
goto aX
}
goto aT
aV:cy=40
goto aW
aY:G=r+aA
if base.B2i32(E!=1)==0{goto a0
}
if e==0{goto a1
}
eD= *_i32(a,uint32(e+A<<2))
bl=A+1
bm=eD
a2:aC= *_i32(a,uint32(b)+108)
eE= *_i32(a,uint32(b)+112)
if eE<=aC{goto a3
}
*_i32(a,uint32(b)+108)=aC+1
eH= *_i32(a,uint32(b)+104)
Z=eH+aC*20
*_i32(a,uint32(Z)+16)=0
*_i32(a,uint32(Z)+12)=G
*_i32(a,uint32(Z)+8)=bm
*_i32(a,uint32(Z)+4)=z
*_i32(a,uint32(Z))=96
aD=aC
aE=bl
i: *_i32(a,uint32(l)+4)=aD
bn= *_i32(a,uint32(b)+108)
eI= *_i32(a,uint32(b)+112)
if eI<=bn{goto a4
}
*_i32(a,uint32(b)+108)=bn+1
eL= *_i32(a,uint32(b)+104)
aF=eL+bn*20
*_i32(a,uint32(aF)+16)=0
*_i64(a,uint32(aF)+8)=0
*_i32(a,uint32(aF)+4)=G
*_i32(a,uint32(aF))=51
a5:if aA==0{goto a6
}
eM=189
*_u8(a,uint32(l)+16)=uint8(eM)
B:eN=int32(*_u16(a,uint32(s)+44))
cD=l+20
bo=eN
cE=aE
goto aZ
a0:aB= *_i32(a,uint32(b)+108)
ez= *_i32(a,uint32(b)+112)
if!(ez<=aB){*_i32(a,uint32(b)+108)=aB+1
eC= *_i32(a,uint32(b)+104)
Y=eC+aB*20
cB=0
*_i32(a,uint32(Y)+16)=cB
*_i32(a,uint32(Y)+12)=cB
*_i32(a,uint32(Y)+8)=G
*_i32(a,uint32(Y)+4)=z
*_i32(a,uint32(Y))=137
aD=aB
aE=A
goto i
}
eA=Fn23055(m,b,137,z,G,0)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
aD=eA
aE=A
goto i
a1:bl=A
bm=0
goto a2
a3:eF=Fn23055(m,b,96,z,bm,G)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
aD=eF
aE=bl
goto i
a4:cC=0
eJ=Fn23055(m,b,51,G,cC,cC)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
goto a5
a6: *_u8(a,uint32(l)+16)=uint8(cy)
*_i32(a,uint32(l))=z
if!(0<h){*_i32(a,uint32(l)+12)=0
goto B
}
*_i32(a,uint32(l)+12)=h
*_i32(a,uint32(l)+8)=r-h
goto B
aU:eQ=Fn23055(m,b,127,cG,0,h)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
goto e
n:e0= *(*int32)(unsafe.Add(a,_consts[48]))
if e0!=0{goto a7
}
a8:e8= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[e8].(func(*base.Module,int32))(m,e)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
H=w
I=d
J=r
K=x
goto d
o:eY= *_i32(a,uint32(n)+528)
if eY==0{goto n
}
Fn22852(m,n,e)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
H=w
I=d
J=r
K=x
goto d
S:eV= *_i32(a,uint32(n)+344)
*_i32(a,uint32(e))=eV
*_i32(a,uint32(n)+344)=e
H=w
I=d
J=r
K=x
goto d
a7:e1= *(*int32)(unsafe.Add(a,_consts[57]))
e2=m.T0[e1].(func(*base.Module,int32)int32)(m,e)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4=28166848
e5= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=e5-e2
e6=28166884
e7= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=e7-1
goto a8
T:fc=int32(*_u8(a,uint32(o)+13))
if fc&8!=0{goto b
}
goto U
V:fd= *_i32(a,uint32(o))
fe=int32(*_u8(a,uint32(fd)+4))
if fe&1==0{goto b
}
goto W
Y:fj= *_i32(a,uint32(ac))
fk=int32(*_u8(a,uint32(fj)+4))
if fk&1==0{goto b
}
goto Z
aa:cO=512
goto ab
}
func Fn29480(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32){a:=m.M
var a9,cB,b,ba,bb,I,J,s,K,bc,bd,be,t,u,v,bf int32
var cC,cD,g,L,c,w,bg,cE,bh,bi,bj,bk,bl,N,O,P int32
var Q,R,S,T,U,V,W,cF,cG,bm,x,bn,cH,X,bo,bp int32
var bq,br,Y,Z,aa,ab,ac,ad,ae,af,cI,cJ,bs,ag,ah,bt int32
var bu,bv,bw,ai,aj,ak,al,am,an,ao,ap,cK,cL,bx,aq,ar int32
var d,as,by,cM,bz,bA,bB,bC,bD,bE,bF,bG,bH,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,cN,bI,y,bJ,cO,cP,bK,bL,bM int32
var bN,bO,bP,aD,aE,aF,aG,aH,aI,aJ,aK,cQ,bQ,aL,cR,bR int32
var bS,bT,bU,bV,z,aM,aN,aO,aP,aQ,aR,aS,aT,cS,bW,aU int32
var cT,bX,bY,bZ,aV,b0,b1,b2,b3,A,l,aW,aX,b4,b5,aY int32
var b6,aZ,f,i,cU,a0,h,cV,b7,cW,b8,cX,cY,cZ,b9,c0 int32
var j,c1,B,c2,C,c3,c4,ca,c5,c6,n,c7,c8,cb,c9,da int64
var db,dc,dd,de,df,a1,dg,dh,cc,di,dj,dk,dl,a2,dm,dn int64
var cd,do,dp,dq,dr,D,ds,E,dt,du,ce,dv,dw,o,dx,dy int64
var cf,dz,dA,dB,dC,dD,dE,dF,a3,dG,dH,cg,dI,dJ,dK,dL int64
var a4,dM,dN,ch,dO,dP,dQ,F,ci,dR,dS,cj,dT,k,ck,dU int64
var dV,cl,dW,cm,cn,co,cp,cq,e,cr,cs,p,dX,dY,dZ,ct int64
var d0,d1,d2,cu,d3,cv,q,d4,d5,d6,cw,d7,d8,d9,cx,ea int64
var cy,eb,a5,r,G,a6,a7,a8,H,cz,cA int64
a9=0
cB=m.G0
b=cB-48
m.G0=b
ba=2
bb=l9*l13<<(uint(ba)%32)
I=l12
J=l0
s=a9
K=l11
h:if s<l2{goto i
}
j=0
*_i64(a,uint32(b)+40)=j
*_i64(a,uint32(b)+32)=j
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
g=l10<<4
L=g+24787376
if l6==0{goto j
}
d=b+16
as=0
by= *_i32(a,uint32(g)+uint32(_consts[77]))
cM= *_i32(a,uint32(g)+uint32(_consts[78]))
if as<cM{goto k
}
if 0<by{goto l
}
a:bY= *_i32(a,uint32(g)+uint32(_consts[78]))
if bY==0{goto m
}
k= *_i64(a,uint32(b)+16)
b2= *_i32(a,uint32(g)+uint32(_consts[77]))
if b2==0{goto n
}
cm= *_i64(a,uint32(b)+40)
cn=cm*k
co= *_i64(a,uint32(b)+32)
cp= *_i64(a,uint32(b)+24)
cq=co*cp
if cn==cq{goto o
}
e=cn-cq
cr= *_i64(a,uint32(b))
cs= *_i64(a,uint32(b)+8)
p=cr*cm-cs*cp
if uint64(p-72057594037927936)<=18302628885633695743{goto p
}
if p<0{goto q
}
d2=base.I64_div_s(e,int64(2))
cu=d2
r:d3=base.I64_div_s(cu+p<<7,e)
cv=d3
s:q=k*cs-co*cr
if uint64(q-72057594037927936)<=18302628885633695743{goto t
}
if q<0{goto u
}
d9=base.I64_div_s(e,int64(2))
cx=d9
v:ea=base.I64_div_s(cx+q<<7,e)
cy=ea
w:A=128-base.I32_wrap_i64(cy)
l=base.I32_wrap_i64(cv)
b:if l<= -96{goto x
}
aW=l
y:if 31<=aW{goto z
}
aX=aW
A: *_i32(a,uint32(l14))=aX
if b2==0{goto B
}
b4= -32
b5=A-aX
if b5<=b4{goto C
}
aY=b5
D:if 95<=aY{goto E
}
b6=aY
F:aZ=b6
d: *_i32(a,uint32(l14)+4)=aZ
eb=Fn29483(m,l4,l1,l2,l5,l0,l3,l6,l11,l13,l12,l13,l14,L)
a=m.M
a5=eb
f=2
G:if f!=0{goto H
}
*_i64(a,uint32(l15))=a5
m.G0=b+48
return
i:bc=l2-s
if l9<bc{goto I
}
bd=bc
J:be=0
t=be
u=l1
v=be
K:if l1<=t{goto L
}
if l8<u{goto M
}
bf=u
N:cC=Fn26190(m,t+J,bf,bd,l3,v+K,I+v,l13,l10,l7,l6)
a=m.M
if cC!=0{goto O
}
P:t=l8+t
u=u-l8
v=l8<<(uint(ba)%32)+v
goto K
I:bd=l9
goto J
L:I=I+bb
J=J+l3*l9
s=l9+s
K=K+bb
goto h
M:bf=l8
goto N
O:Fn26098(m,l16,2,8730066,0)
a=m.M
cD=m.ExcPending
if cD==0{goto P
}
return
j:c=b+16
w=0
bg= *_i32(a,uint32(g)+uint32(_consts[77]))
cE= *_i32(a,uint32(g)+uint32(_consts[78]))
if w<cE{goto Q
}
if 0<bg{goto R
}
S:goto a
Q:if 0<bg{goto T
}
bo=0
if bo<l2{goto U
}
bp=bo
V:bq=0
if bq<l1{goto W
}
br=bq
X:Y=l4
Z=l11
aa=l0
ab=w
Y:if ab!=bp{goto Z
}
dh= *_i64(a,uint32(c))
cc=base.I64_extend_i32_s(l1*l2)
di=base.I64_div_s(dh,cc)
*_i64(a,uint32(c))=di
dj= *_i64(a,uint32(b))
dk=base.I64_div_s(dj,cc)
*_i64(a,uint32(b))=dk
goto a
T:bh=0
if bh<l2{goto aa
}
bi=bh
ab:bj=0
if bj<l1{goto ac
}
bk=bj
ad:bl=l13<<2
N=l4
O=l11
P=l0
Q=l12
R=w
ae:if R!=bi{goto af
}
c6= *_i64(a,uint32(c))
n=base.I64_extend_i32_s(l1*l2)
c7=base.I64_div_s(c6,n)
*_i64(a,uint32(c))=c7
c8= *_i64(a,uint32(c)+8)
cb=base.I64_div_s(c8,n)
*_i64(a,uint32(c)+8)=cb
c9= *_i64(a,uint32(c)+24)
da=base.I64_div_s(c9,n)
*_i64(a,uint32(c)+24)=da
*_i64(a,uint32(c)+16)=cb
db= *_i64(a,uint32(b))
dc=base.I64_div_s(db,n)
*_i64(a,uint32(b))=dc
dd= *_i64(a,uint32(b)+8)
de=base.I64_div_s(dd,n)
*_i64(a,uint32(b)+8)=de
goto a
aa:bi=l2
goto ab
ac:bk=l1
goto ad
af:S=N
T=O
U=bk
V=P
W=Q
ag:if U==0{N=l5+N
O=O+bl
P=l3+P
Q=Q+bl
R=R+1
goto ae
}
cF=int32(*_u8(a,uint32(S)))
c1= *_i64(a,uint32(c))
cG= *_i32(a,uint32(T))
bm=int32(*_u8(a,uint32(V)))
x=4
bn=bm<<(uint(x)%32)
B=base.I64_extend_i32_s(cG-bn)
*_i64(a,uint32(c))=c1+B*B
c2= *_i64(a,uint32(c)+24)
cH= *_i32(a,uint32(W))
C=base.I64_extend_i32_s(cH-bn)
*_i64(a,uint32(c)+24)=c2+C*C
c3= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+8)=c3+B*C
c4= *_i64(a,uint32(b)+8)
ca=base.I64_extend_i32_s((cF-bm)<<(uint(x)%32))
*_i64(a,uint32(b)+8)=c4+C*ca
c5= *_i64(a,uint32(b))
*_i64(a,uint32(b))=c5+B*ca
X=1
S=S+X
T=T+x
U=U-X
V=V+X
W=W+x
goto ag
U:bp=l2
goto V
W:br=l1
goto X
Z:ac=aa
ad=Y
ae=br
af=Z
ah:if ae==0{Y=l5+Y
Z=Z+l13<<2
aa=l3+aa
ab=ab+1
goto Y
}
cI=int32(*_u8(a,uint32(ad)))
df= *_i64(a,uint32(c))
cJ= *_i32(a,uint32(af))
bs=int32(*_u8(a,uint32(ac)))
ag=4
a1=base.I64_extend_i32_s(cJ-bs<<(uint(ag)%32))
*_i64(a,uint32(c))=df+a1*a1
dg= *_i64(a,uint32(b))
*_i64(a,uint32(b))=dg+base.I64_extend_i32_s((cI-bs)<<(uint(ag)%32))*a1
ah=1
ac=ac+ah
ad=ad+ah
ae=ae-ah
af=af+ag
goto ah
R:bt=0
if bt<l2{goto ai
}
bu=bt
aj:bv=0
if bv<l1{goto ak
}
bw=bv
al:ai=l4
aj=l0
ak=l12
al=w
am:if al!=bu{goto an
}
dn= *_i64(a,uint32(c)+24)
cd=base.I64_extend_i32_s(l1*l2)
do=base.I64_div_s(dn,cd)
*_i64(a,uint32(c)+24)=do
dp= *_i64(a,uint32(b)+8)
dq=base.I64_div_s(dp,cd)
*_i64(a,uint32(b)+8)=dq
goto S
ai:bu=l2
goto aj
ak:bw=l1
goto al
an:am=aj
an=ai
ao=bw
ap=ak
ao:if ao==0{ai=l5+ai
aj=l3+aj
ak=ak+l13<<2
al=al+1
goto am
}
cK=int32(*_u8(a,uint32(an)))
dl= *_i64(a,uint32(c)+24)
cL= *_i32(a,uint32(ap))
bx=int32(*_u8(a,uint32(am)))
aq=4
a2=base.I64_extend_i32_s(cL-bx<<(uint(aq)%32))
*_i64(a,uint32(c)+24)=dl+a2*a2
dm= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=dm+base.I64_extend_i32_s((cK-bx)<<(uint(aq)%32))*a2
ar=1
am=am+ar
an=an+ar
ao=ao-ar
ap=ap+aq
goto ao
k:bz=1
bA=l0<<(uint(bz)%32)
bB=l4<<(uint(bz)%32)
if 0<by{goto ap
}
bL=0
if bL<l2{goto aq
}
bM=bL
ar:bN=0
if bN<l1{goto as
}
bO=bN
at:bP=1
aD=l11
aE=bA
aF=bB
aG=as
au:if bM!=aG{goto av
}
dH= *_i64(a,uint32(d))
cg=base.I64_extend_i32_s(l1*l2)
dI=base.I64_div_s(dH,cg)
*_i64(a,uint32(d))=dI
dJ= *_i64(a,uint32(b))
dK=base.I64_div_s(dJ,cg)
*_i64(a,uint32(b))=dK
goto a
ap:bC=0
if bC<l2{goto aw
}
bD=bC
ax:bE=0
if bE<l1{goto ay
}
bF=bE
az:bG=l13<<2
bH=1
at=l11
au=l12
av=bA
aw=bB
ax=a9
aA:if ax!=bD{goto aB
}
dw= *_i64(a,uint32(d))
o=base.I64_extend_i32_s(l1*l2)
dx=base.I64_div_s(dw,o)
*_i64(a,uint32(d))=dx
dy= *_i64(a,uint32(d)+8)
cf=base.I64_div_s(dy,o)
*_i64(a,uint32(d)+8)=cf
dz= *_i64(a,uint32(d)+24)
dA=base.I64_div_s(dz,o)
*_i64(a,uint32(d)+24)=dA
*_i64(a,uint32(d)+16)=cf
dB= *_i64(a,uint32(b))
dC=base.I64_div_s(dB,o)
*_i64(a,uint32(b))=dC
dD= *_i64(a,uint32(b)+8)
dE=base.I64_div_s(dD,o)
*_i64(a,uint32(b)+8)=dE
goto a
aw:bD=l2
goto ax
ay:bF=l1
goto az
aB:ay=at
az=aw
aA=bF
aB=au
aC=av
aC:if aA==0{at=at+bG
au=au+bG
av=av+l3<<(uint(bH)%32)
aw=aw+l5<<(uint(bH)%32)
ax=ax+1
goto aA
}
dr= *_i64(a,uint32(d))
cN= *_i32(a,uint32(ay))
bI=int32(*_u16(a,uint32(aC)))
y=4
bJ=bI<<(uint(y)%32)
D=base.I64_extend_i32_s(cN-bJ)
*_i64(a,uint32(d))=dr+D*D
ds= *_i64(a,uint32(d)+24)
cO= *_i32(a,uint32(aB))
E=base.I64_extend_i32_s(cO-bJ)
*_i64(a,uint32(d)+24)=ds+E*E
dt= *_i64(a,uint32(d)+8)
*_i64(a,uint32(d)+8)=dt+D*E
du= *_i64(a,uint32(b)+8)
cP=int32(*_u16(a,uint32(az)))
ce=base.I64_extend_i32_s((cP-bI)<<(uint(y)%32))
*_i64(a,uint32(b)+8)=du+E*ce
dv= *_i64(a,uint32(b))
*_i64(a,uint32(b))=dv+D*ce
bK=2
ay=ay+y
az=az+bK
aA=aA-1
aB=aB+y
aC=aC+bK
goto aC
aq:bM=l2
goto ar
as:bO=l1
goto at
av:aH=aF
aI=aE
aJ=bO
aK=aD
aD:if aJ==0{aD=aD+l13<<2
aE=l3<<(uint(bP)%32)+aE
aF=aF+l5<<(uint(bP)%32)
aG=aG+1
goto au
}
dF= *_i64(a,uint32(d))
cQ= *_i32(a,uint32(aK))
bQ=int32(*_u16(a,uint32(aI)))
aL=4
a3=base.I64_extend_i32_s(cQ-bQ<<(uint(aL)%32))
*_i64(a,uint32(d))=dF+a3*a3
dG= *_i64(a,uint32(b))
cR=int32(*_u16(a,uint32(aH)))
*_i64(a,uint32(b))=dG+base.I64_extend_i32_s((cR-bQ)<<(uint(aL)%32))*a3
bR=2
aH=aH+bR
aI=aI+bR
aJ=aJ-1
aK=aK+aL
goto aD
l:bS=0
if bS<l2{goto aE
}
bT=bS
aF:bU=0
if bU<l1{goto aG
}
bV=bU
aH:z=1
aM=l4<<(uint(z)%32)
aN=l0<<(uint(z)%32)
aO=l12
aP=as
aI:if bT!=aP{goto aJ
}
dN= *_i64(a,uint32(d)+24)
ch=base.I64_extend_i32_s(l1*l2)
dO=base.I64_div_s(dN,ch)
*_i64(a,uint32(d)+24)=dO
dP= *_i64(a,uint32(b)+8)
dQ=base.I64_div_s(dP,ch)
*_i64(a,uint32(b)+8)=dQ
goto a
aE:bT=l2
goto aF
aG:bV=l1
goto aH
aJ:aQ=aM
aR=aN
aS=bV
aT=aO
aK:if aS==0{aM=aM+l5<<(uint(z)%32)
aN=aN+l3<<(uint(z)%32)
aO=aO+l13<<2
aP=aP+1
goto aI
}
dL= *_i64(a,uint32(d)+24)
cS= *_i32(a,uint32(aT))
bW=int32(*_u16(a,uint32(aR)))
aU=4
a4=base.I64_extend_i32_s(cS-bW<<(uint(aU)%32))
*_i64(a,uint32(d)+24)=dL+a4*a4
dM= *_i64(a,uint32(b)+8)
cT=int32(*_u16(a,uint32(aQ)))
*_i64(a,uint32(b)+8)=dM+base.I64_extend_i32_s((cT-bW)<<(uint(aU)%32))*a4
bX=2
aQ=aQ+bX
aR=aR+bX
aS=aS-1
aT=aT+aU
goto aK
m:F= *_i64(a,uint32(b)+40)
if F==0{goto aL
}
ci= *_i64(a,uint32(b)+8)
if ci<0{goto aM
}
dS=base.I64_div_s(F,int64(2))
cj=dS
aN:dT=base.I64_div_s(cj+ci<<7,F)
bZ=128-base.I32_wrap_i64(dT)
if bZ<= -32{goto aO
}
aV=bZ
aP:if 95<=aV{goto aQ
}
b0=aV
aR:b1=b0
aS: *_i32(a,uint32(l14))=0
aZ=b1
goto d
aL:b1=95
goto aS
aM:dR=base.I64_div_s(F,int64(-2))
cj=dR
goto aN
aO:aV= -32
goto aP
aQ:b0=95
goto aR
n:b3=128
if k==0{A=b3
l=0
goto b
}
ck= *_i64(a,uint32(b))
if ck<0{goto aT
}
dV=base.I64_div_s(k,int64(2))
cl=dV
aU:dW=base.I64_div_s(cl+ck<<7,k)
A=b3
l=base.I32_wrap_i64(dW)
goto b
aT:dU=base.I64_div_s(k,int64(-2))
cl=dU
goto aU
o:A=128
l=0
goto b
p:dX=base.I64_div_s(e,int64(128))
if p<0{goto aV
}
dZ=base.I64_div_s(e,int64(256))
ct=dZ
aW:d0=base.I64_div_s(ct+p,dX)
cv=d0
goto s
aV:dY=base.I64_div_s(e,int64(-256))
ct=dY
goto aW
q:d1=base.I64_div_s(e,int64(-2))
cu=d1
goto r
t:d4=base.I64_div_s(e,int64(128))
if q<0{goto aX
}
d6=base.I64_div_s(e,int64(256))
cw=d6
aY:d7=base.I64_div_s(cw+q,d4)
cy=d7
goto w
aX:d5=base.I64_div_s(e,int64(-256))
cw=d5
goto aY
u:d8=base.I64_div_s(e,int64(-2))
cx=d8
goto v
x:aW= -96
goto y
z:aX=31
goto A
B:aZ=95
goto d
C:aY=b4
goto D
E:b6=95
goto F
e:a5=cA
f=int32(uint32(f)>>1)
goto G
f:cA=cz
goto e
H:r=a5
i=0
aZ:if i==2{cz=r
goto f
}
if i|bY==0{H=r
goto c
}
if i==1{goto a0
}
a1:a0=i<<2
h=l14+a0
cV= *_i32(a,uint32(a0)+uint32(_consts[79]))
G=r
b7=1
a2:cW= *_i32(a,uint32(h))
b8=cW-f
if cV<=b8{goto a3
}
a4:if b7&1==0{cz=G
goto f
}
cY= *_i32(a,uint32(a0)+uint32(_consts[80]))
a7=G
a5:cZ= *_i32(a,uint32(h))
b9=cZ+f
if cY<b9{goto g
}
*_i32(a,uint32(h))=b9
a8=Fn29483(m,l4,l1,l2,l5,l0,l3,l6,l11,l13,l12,l13,l14,L)
a=m.M
if a7<a8{goto a6
}
if f==2{a7=a8
goto a5
}
H=a8
c:r=H
i=i+1
goto aZ
a0:cU= *_i32(a,uint32(g)+uint32(_consts[77]))
if cU==0{H=r
goto c
}
goto a1
a7:H=a7
goto c
g:goto a7
a8:if f==2{G=a6
b7=0
goto a2
}
cA=a6
goto e
a3: *_i32(a,uint32(h))=b8
a6=Fn29483(m,l4,l1,l2,l5,l0,l3,l6,l11,l13,l12,l13,l14,L)
a=m.M
if a6<=G{goto a8
}
cX= *_i32(a,uint32(h))
*_i32(a,uint32(h))=cX+f
goto a4
a6:c0= *_i32(a,uint32(h))
*_i32(a,uint32(h))=c0-f
goto g
}
func Fn29693(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var al,ff,E,b0,fg,am,an,fh,fi,b1,ao,fj,fk,fl,ap,fm int32
var fn,fo,t,fp,aq,ar,fq,fr,b2,b3,b4,fs,ft,as,fu,at int32
var fv,au,d,b5,fw,f,fx,b6,av,aw,F,ax,ay,b7,G,b8 int32
var fy,H,fz,g,b9,ca,cb,cc,cd,I,az,ce,J,aA,aB,K int32
var aC,aD,aE,aF,aG,cf,aH,cg,aI,ch,ci,cj,ck,cl,cm,cn int32
var co,cp,cq,cr,cs,fA,ct,cu,cv,L,aJ,fB,fC,h,aK,cw int32
var cx,cy,cz,cA,N,aL,aM,aN,O,aO,aP,aQ,aR,cB,cC,cD int32
var aS,aT,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,fD,cP,cQ int32
var cR,cS,P,aU,fE,cT,cU,cV,cW,aV,Q,cX,cY,cZ,c0,aW int32
var R,fF,c1,fG,fH,c2,fI,fJ,fK,c3,c4,c5,aX,c6,c7,c8 int32
var S,T,fL,fM,fN,b,aY,c9,U,V,fO,fP,fQ,c,da,db int32
var aZ,dc,dd,fR,u,de,z,df,dg,fS,a0,dh,di,a1,fT,fU int32
var dj,dk,a2,dl,W,X,dm,dn,do,dp,dq,k,l,dr,ds,dt int32
var du,v,n,a3,dv,dw,a4,o,a5,fV,w,fW,a6,a7,fX,fY int32
var dx,dy,dz,fZ,f0,a8,f1,a9,f2,ba,dA,dB,p,bb,f3,f4 int32
var bc,dC,dD,Y,A,bd,be,bf,bg,bh,f5,f6,dE,B,dF,dG int32
var dH,dI,dJ,f7,f8,bi,dK,x,C,dL,dM,bj,bk,dN,dO,dP int32
var dQ,q,r,dR,dS,f9,dT,dU,dV,dW,ga,dX,bl,bm,gb,gc int32
var dY,gd,bn,ge,gf,gg,Z,bo,dZ,gh,gi,d0,d1,d2,gj,gk int32
var gl,d3,gm,gn,d4,gp,gq,gr,d5,aa,gs,d6,bp,d7,d8,d9 int32
var ea,bq,eb,br,ab,ec,ed,bs,ee,bt,ef,eg,bu,eh,bv,ei int32
var ej,bw,ek,bx,by,gt,gu,gv,gw,gx,gy,el,D,em,en,eo int32
var i,ep,eq,y,bz,bA,gz,bB,gA,s,er,ac,bC,es,ad,j int32
var gB,et,bD,eu,ev,ew,ex,bE,ey,bF,ae,ez,eA,bG,eB,bH int32
var eC,eD,bI,eE,bJ,eF,eG,bK,eH,bL,bM,gC,gD,gE,gF,gG int32
var bN,eI,gH,gI,bO,bP,bQ,bR,gJ,e,gK,eJ,gL,eK,gM,eL int32
var gN,eM,gO,gP,gQ,bS,gR,gS,bT,af,bU,gT,gU,eN,gV,ag int32
var gW,bV,bW,bX,gX,gY,gZ,eO,g0,eP,g1,eQ,g2,eR,g3 int32
var bY,ah,eS,bZ,ai,eT,eU,eV,eW,g4,g5,g6,g7,g8,g9 int64
var eX,eY,eZ,ha,aj,hb,e0,ak,hc,e1,e2,e3,e4,e5,e6,e7 float64
var e8,hd,e9,fa,fb,fc,fd,fe float64
al=0
ff=m.G0
E=ff-16
m.G0=E
*_i32(a,uint32(l0)+uint32(_consts[81]))= -1
*_i32(a,uint32(l0)+uint32(_consts[82]))=al
*_i32(a,uint32(l0)+uint32(_consts[83]))=l4
*_i32(a,uint32(l0)+uint32(_consts[84]))=base.B2i32(l3!=al)
b0= *_i32(a,uint32(l0))
fg=int32(*_u8(a,uint32(b0+l2)+uint32(_consts[85])))
am=b0+256+l2
an=int32(*_u8(a,uint32(am)))
fh=int32(*_u8(a,uint32(am)+uint32(_consts[86])))
if fh!=0{goto x
}
fi=int32(*_u8(a,uint32(am)+uint32(_consts[87])))
b1=base.B2i32(fi==1)
y:ao= *_i32(a,uint32(l0)+uint32(_consts[88]))
fj= *_i32(a,uint32(l0))
fk= *_i32(a,uint32(fj)+236)
fl=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
ap= *_i32(a,uint32(fk+fl<<4)+8)
fm= *_i32(a,uint32(l0)+uint32(_consts[90]))
fn= *_i32(a,uint32(l0)+uint32(_consts[91]))
fo= *_i32(a,uint32(l0))
t= *_i32(a,uint32(fo)+236)
fp=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if t==0{goto z
}
aq=t+fp<<4+8
ar=0
if ar<=l1{goto A
}
fs=int32(*_u8(a,uint32(t)+48))
if uint32(fs)<uint32(0-l1){au=ar
goto g
}
ft= *_i32(a,uint32(aq)+4)
as=ft+l1
if 0<=as{at=as
goto h
}
fu= *_i32(a,uint32(t))
at=fu+as
h:fv= *_i32(a,uint32(t)+40)
au=fv+at*176
g:d=au
B:b5= *_i32(a,uint32(l0)+uint32(_consts[92]))
fw=int32(*_u8(a,uint32(b5)+77))
if fw!=0{goto C
}
f=3
D:fx= *_i32(a,uint32(b5)+72)
b6=50
av=l0+261616
aw=d+40
F=0
E:if F<=f-1{goto F
}
cT=l1^ -1
cU=ap+cT
cV=fn+cT
cW=0
if cW<cV{goto G
}
aV=cW
H:if cU<aV{goto I
}
Q=aV
J:cX=0
if cX<Q{goto K
}
cY=cX
L:cZ=l1+fm
c0=0
if c0<cZ{goto M
}
aW=c0
N:if l1<aW{goto O
}
R=aW
P:fF= *_i32(a,uint32(l0)+uint32(_consts[93]))
if fF==3{goto Q
}
c1= *_i32(a,uint32(l0))
fG=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
fH=int32(*_u8(a,uint32(c1+fG)+uint32(_consts[85])))
c2=c1+fH<<2+45132
R:fI= *_i32(a,uint32(c2))
fJ= *_i32(a,uint32(l0)+uint32(_consts[92]))
fK= *_i32(a,uint32(fJ)+72)
ha=Fn29485(m,fI,fK)
a=m.M
c3=l1*240
c4= *_i32(a,uint32(l0)+uint32(_consts[95]))
c5= *_i32(a,uint32(l0)+uint32(_consts[90]))
if c5!=0{goto S
}
aX= -240
T:c6=1
if ao<=c6{goto U
}
c7=ao
V:c8=l0+261392
S=aX+c3+c4+456
T=al
aj=float64(1)
W:if cY!=T{goto X
}
b=Q
Y:if 0<b{goto Z
}
e0=aj
aa:aY=0
if aY<R{goto ab
}
c9=aY
ac:U=c3+(c4+aX)
V=aY
ak=float64(1)
ad:if V!=c9{goto ae
}
c=R
af:if 0<c{goto ag
}
e1=ak
ah:da=0
if ao<2{u=da
goto a
}
db= *_i32(a,uint32(l0)+uint32(_consts[96]))
if base.B2i32(an==0)&base.B2i32(base.I32_trunc_sat_f64_s(ha)<11)!=0{u=da
goto a
}
aZ=6
if db<=0{u=aZ
goto a
}
if an==0{u=aZ
goto a
}
if c5<=0{u=aZ
goto a
}
e2= *_f64(a,uint32(l0)+uint32(_consts[97]))
if base.F64_lt(e2,float64(1))!=0{goto ai
}
dc= -1
aj:if base.F64_lt(e2,float64(0.5))!=0{goto ak
}
dd=dc
al:fR=int32(*_u8(a,uint32(db*3+dd)+uint32(_consts[98])))
u=fR
a:de=u+c7
if de<ap{goto am
}
z=ap
an:if fg==0{goto ao
}
di= *_i32(a,uint32(l0))
a1=0
fT=int32(*_u8(a,uint32(l0)+uint32(_consts[99])))
fU=Fn29419(m,di+24208,l0+590544,di+36544,l0+442808,l1,c,b,a1,a1,a1,base.B2i32(fT!=1))
a=m.M
dj=base.I32_div_s(fU,int32(150))
if z<dj{goto ap
}
dk=dj
aq:a2=dk|1
if 3<=a2{goto ar
}
dl=a2
as:if an==6{goto at
}
W=a2
au:X=base.I32_div_s(W,int32(2))
if b<c{goto av
}
dm=c
aw:if X<=dm{goto ax
}
if b<X{goto ay
}
dp=W+(c^ -1)
if dp<b{goto az
}
dq=b
aA:k=c
l=dq
aB:if b<=0{v=l
n=k
goto b
}
if c<=0{v=l
n=k
goto b
}
if l<k{goto aC
}
e6=base.F64_sub(float64(1),e1)
e7=float64(0.01)
if base.F64_gt(e6,e7)!=0{goto aD
}
e8=e7
aE:dt=k+base.I32_trunc_sat_f64_s(base.F64_div(float64(0.4),e8))
if l<dt{goto aF
}
du=dt
aG:v=du
n=k
b:a3=v+n+1
dv=0
if dv<a3{goto aH
}
dw=dv
aI:a4=dw
o=l1-n
a5=c8
aJ:if a4!=0{goto aK
}
*_i32(a,uint32(l0)+uint32(_consts[81]))=n
*_i32(a,uint32(l0)+uint32(_consts[82]))=a3
p=0
bb=l0+86064
f3= *_i32(a,uint32(l0)+uint32(_consts[92]))
f4=int32(*_u8(a,uint32(f3)+28))
*_i32(a,uint32(l0)+uint32(_consts[100]))=d
if p<f{goto aL
}
bc=p
aM:if 3<=bc{goto aN
}
dC=bc
aO:dD=int32(1)<<(uint(f4)%32)
Y=0
A=Y
bd=Y
be=d+40
aP:if A!=dC*72{goto aQ
}
dJ= *_i32(a,uint32(l0)+uint32(_consts[92]))
f7= *_i32(a,uint32(dJ)+96)
f8= *_i32(a,uint32(dJ)+100)
bi=0
if bi<f{goto aR
}
dK=bi
aS:x=bi
C=l0+86312
aT:if x==dK{goto aU
}
if x!=0{goto aV
}
dN=0
aW: *_i32(a,uint32(C))=dN
if x!=0{goto aX
}
dO=0
aY: *_i32(a,uint32(C-4))=dO
*_u8(a,uint32(C-8))=uint8(base.B2i32(x!=0))
x=x+1
C=C+1336
goto aT
x:b1=0
goto y
z:d=0
goto B
A:fq= *_i32(a,uint32(aq))
if fq<=l1{au=ar
goto g
}
fr= *_i32(a,uint32(aq)+4)
b2=fr+l1
b3= *_i32(a,uint32(t))
if b3<=b2{goto aZ
}
b4=0
a0:at=b2-b4
goto h
aZ:b4=b3
goto a0
C:f=1
goto D
F:ax=base.B2i32(F!=0)<<2
ay= *_i32(a,uint32(d+32+ax))
b7= *_i32(a,uint32(ax+(d+16)))
G= *_i32(a,uint32(ax+(d+24)))
b8= *_i32(a,uint32(aw))
fy=int32(*_u8(a,uint32(d)+140))
if fy&8!=0{goto a1
}
fC=m.G0
h=fC-48
aK=1
cw=b7-aK
if cw<=aK{goto a2
}
cx=cw
a3:cy=2
if G<=cy{goto a4
}
cz=G
a5:cA=1
N=0
aL=b8
bZ=0
aM=cA
a6:if aM!=cz-cA{goto a7
}
if 16<=N{goto a8
}
eY=float64(-1)
a9:eZ=eY
ba: *_f64(a,uint32(av))=eZ
av=av+8
aw=aw+4
F=F+1
goto E
a1:H=1
fz=m.G0
g=fz-48
b9=b7-H
if b9<=H{goto bb
}
ca=b9
bc:cb=ay<<1
cc=2
if G<=cc{goto bd
}
cd=G
be:I=1
az=fx-8
ce=I<<(uint(az)%32)>>(uint(I)%32)
J=0
bY=0
aA=I
aB=b8<<(uint(H)%32)
bf:if aA!=cd-I{goto bg
}
if 16<=J{goto bh
}
eX=float64(-1)
bi:eZ=eX
goto ba
bb:ca=H
goto bc
bd:cd=cc
goto be
bg:K=J
aC=1
aD=aB
ah=bY
bj:if aC==ca{goto bk
}
aE=g
aF=aD
aG= -1
bl:if aG!=2{goto bm
}
cf= *_i32(a,uint32(g))
aH= *_i32(a,uint32(g)+24)
cg= *_i32(a,uint32(g)+8)
aI= *_i32(a,uint32(g)+32)
ch= *_i32(a,uint32(g)+12)
ci= *_i32(a,uint32(g)+20)
cj=1
ck=cf+aH-(cg+aI)+(ch-ci)<<(uint(cj)%32)
cl=31
cm=ck>>(uint(cl)%32)
cn=cf+cg
co= *_i32(a,uint32(g)+4)
cp= *_i32(a,uint32(g)+28)
cq=cn-(aH+aI)+(co-cp)<<(uint(cj)%32)
cr=cq>>(uint(cl)%32)
if(ck^cm-cm+ce+(cq^cr-cr))>>(uint(az)%32)<b6{goto bn
}
cv=K
eS=ah
bo:K=cv
aC=aC+1
aD=aD+2
ah=eS
goto bj
bk:J=K
bY=ah
aA=aA+1
aB=aB+cb
goto bf
bm:L=0
aJ=aE
bp:if L!=6{goto bq
}
aE=aE+12
aF=aF+cb
aG=aG+1
goto bl
bn:cs=1
fA= *_i32(a,uint32(g)+16)
ct=aH+cn+aI-(ch+ci+co+cp)<<(uint(cs)%32)+fA<<2
cu=ct>>31
cv=K+cs
eS=ah+base.I64_extend_i32_s((ct^cu-cu+ce)>>(uint(az)%32))
goto bo
bq:fB=int32(*_u16(a,uint32(L+aF)))
*_i32(a,uint32(aJ))=fB
L=L+2
aJ=aJ+4
goto bp
bh:eX=base.F64_mul(base.F64_div(base.F64_convert_i64_s(bY),base.F64_convert_i32_u(J*6)),float64(1.25331413732))
goto bi
a2:cx=aK
goto a3
a4:cz=cy
goto a5
a7:aN=aL
O=N
ai=bZ
aO=1
br:if aO==cx{goto bs
}
aP=h
aQ=aN
aR= -1
bt:if aR!=2{goto bu
}
cB= *_i32(a,uint32(h)+8)
cC= *_i32(a,uint32(h))
cD=cB+cC
aS= *_i32(a,uint32(h)+24)
aT= *_i32(a,uint32(h)+32)
cE= *_i32(a,uint32(h)+4)
cF= *_i32(a,uint32(h)+28)
cG=1
cH=cD-(aS+aT)+(cE-cF)<<(uint(cG)%32)
cI=31
cJ=cH>>(uint(cI)%32)
cK= *_i32(a,uint32(h)+12)
cL= *_i32(a,uint32(h)+20)
cM=aS+cC-(aT+cB)+(cK-cL)<<(uint(cG)%32)
cN=cM>>(uint(cI)%32)
if cH^cJ-cJ+(cM^cN-cN)<b6{goto bv
}
cR=O
eT=ai
bw:cS=1
aN=aN+cS
O=cR
ai=eT
aO=aO+cS
goto br
bs:N=O
aL=aL+ay
bZ=ai
aM=aM+1
goto a6
bu:P=0
aU=aP
bx:if P!=3{goto by
}
aP=aP+12
aQ=aQ+ay
aR=aR+1
goto bt
bv:cO=1
fD= *_i32(a,uint32(h)+16)
cP=aS+cD+aT-(cL+cK+cE+cF)<<(uint(cO)%32)+fD<<2
cQ=cP>>31
cR=O+cO
eT=ai+base.I64_extend_i32_u(cP^cQ-cQ)
goto bw
by:fE=int32(*_u8(a,uint32(P+aQ)))
*_i32(a,uint32(aU))=fE
P=P+1
aU=aU+4
goto bx
a8:eY=base.F64_mul(base.F64_div(base.F64_convert_i64_s(bZ),base.F64_convert_i32_u(N*6)),float64(1.25331413732))
goto a9
G:aV=cV
goto H
I:Q=cU
goto J
K:cY=Q
goto L
M:aW=cZ
goto N
O:R=l1
goto P
Q:c2=l0+259968
goto R
S:aX=0
goto T
U:c7=c6
goto V
bz:fc= *_f64(a,uint32(S))
fd=float64(0.001)
if base.F64_gt(fc,fd)!=0{goto bA
}
fe=fd
bB:S=S+240
T=T+1
aj=base.F64_mul(aj,fe)
goto W
X:fL= *_i32(a,uint32(l0))
fM= *_i32(a,uint32(fL)+uint32(_consts[101]))
fN= *_i32(a,uint32(fM)+4)
if uint32(S-216)<uint32(fN){goto bz
}
b=T
goto Y
Z:hb=Fn37887(m,aj,base.F64_div(float64(1),base.F64_convert_i32_u(b)))
a=m.M
e0=hb
goto aa
ab:c9=R
goto ac
bC:e9= *_f64(a,uint32(U+216))
fa=float64(0.001)
if base.F64_gt(e9,fa)!=0{goto bD
}
fb=fa
bE:U=U-240
V=V+1
ak=base.F64_mul(ak,fb)
goto ad
ae:fO= *_i32(a,uint32(l0))
fP= *_i32(a,uint32(fO)+uint32(_consts[101]))
fQ= *_i32(a,uint32(fP))
if uint32(fQ)<uint32(U){goto bC
}
c=V
goto af
ag:hc=Fn37887(m,ak,base.F64_div(float64(1),base.F64_convert_i32_u(c)))
a=m.M
e1=hc
goto ah
ai:dc= -2
goto aj
ak:dd= -3
goto al
am:z=de
goto an
ao:df=z-1
if df<b{goto bF
}
dg=b
bG:fS=base.I32_div_s(z,int32(2))
if b1!=0{goto bH
}
a0=0
bI:if a0<c{goto bJ
}
dh=c
bK:v=dg
n=dh
goto b
bF:dg=df
goto bG
bH:a0=fS
goto bI
bJ:dh=a0
goto bK
ap:dk=z
goto aq
ar:dl=3
goto as
at:W=dl
goto au
av:dm=b
goto aw
ax:v=X
n=X
goto b
ay:dn=W+(b^ -1)
if dn<c{goto bL
}
do=c
bM:k=do
l=b
goto aB
bL:do=dn
goto bM
az:dq=dp
goto aA
aC:e3=base.F64_sub(float64(1),e0)
e4=float64(0.01)
if base.F64_gt(e3,e4)!=0{goto bN
}
e5=e4
bO:dr=l+base.I32_trunc_sat_f64_s(base.F64_div(float64(0.4),e5))
if k<dr{goto bP
}
ds=dr
bQ:v=l
n=ds
goto b
bN:e5=e3
goto bO
bP:ds=k
goto bQ
aD:e8=e6
goto aE
aF:du=l
goto aG
aH:dw=a3
goto aI
aK:fV= *_i32(a,uint32(l0))
w= *_i32(a,uint32(fV)+236)
fW=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if w==0{goto bR
}
a6=w+fW<<4+8
a7=0
if a7<=o{goto bS
}
fZ=int32(*_u8(a,uint32(w)+48))
if uint32(fZ)<uint32(0-o){ba=a7
goto i
}
f0= *_i32(a,uint32(a6)+4)
a8=f0+o
if 0<=a8{a9=a8
goto j
}
f1= *_i32(a,uint32(w))
a9=f1+a8
j:f2= *_i32(a,uint32(w)+40)
ba=f2+a9*176
i:dA=ba
bT: *_i32(a,uint32(a5))=dA
dB=1
a4=a4-dB
o=o+dB
a5=a5+4
goto aJ
bR:dA=0
goto bT
bS:fX= *_i32(a,uint32(a6))
if fX<=o{ba=a7
goto i
}
fY= *_i32(a,uint32(a6)+4)
dx=fY+o
dy= *_i32(a,uint32(w))
if dy<=dx{goto bU
}
dz=0
bV:a9=dx-dz
goto j
bU:dz=dy
goto bV
aL:bc=f
goto aM
aN:dC=3
goto aO
aQ:bf=0
bg=2
bh=base.B2i32(A!=bf)<<(uint(bg)%32)
f5= *_i32(a,uint32(d+16+bh))
f6= *_i32(a,uint32(bh+(d+24)))
dE= *_i32(a,uint32(be))
B=bb+A
dF= *_i32(a,uint32(bh+(d+32)))
*_i32(a,uint32(B+40))=dF
*_i32(a,uint32(B+36))=f6
*_i32(a,uint32(B+32))=f5
*_i32(a,uint32(B+28))=dE
dG=bb+bd
dH= *_i32(a,uint32(dG+248))
dI= *_i32(a,uint32(dG+244))
*_i32(a,uint32(B+24))=dE+dF*((p-base.B2i32(dH!=bf)&p&base.B2i32(dD&131077!=Y))<<(uint(bg)%32)>>(uint(dH)%32))+(p-base.B2i32(dI!=bf)&p&base.B2i32(dD&65539!=Y))<<(uint(bg)%32)>>(uint(dI)%32)
A=A+72
bd=bd+1336
be=be+4
goto aP
bW:dP=l0+261600
dQ= *_i32(a,uint32(l0)+uint32(_consts[102]))
q= *_i32(a,uint32(dQ)+16)
r= *_i32(a,uint32(dQ)+24)
dR= -1
if q<<1<q{goto f
}
if r<<1<r{goto f
}
if q<<4<q{goto f
}
if r<<4<r{bl= -1
bm=dR
goto k
}
dS=2
f9=base.I32_div_s(r,dS)
dT=14
dU=base.I32_div_s(f9+r<<(uint(dT)%32),r)
dV=8
dW=4
*_i32(a,uint32(l0)+uint32(_consts[103]))=(dU+dV)>>(uint(dW)%32)
ga=base.I32_div_s(q,dS)
dX=base.I32_div_s(ga+q<<(uint(dT)%32),q)
*_i32(a,uint32(l0)+uint32(_consts[104]))=(dX+dV)>>(uint(dW)%32)
bl=dU
bm=dX
k: *_i32(a,uint32(l0)+uint32(_consts[105]))=bl
*_i32(a,uint32(l0)+uint32(_consts[106]))=bm
gb= *_i32(a,uint32(l0)+uint32(_consts[92]))
gc=int32(*_u8(a,uint32(gb)+77))
if gc!=0{goto bX
}
dY=4008
bY:gd= *_i32(a,uint32(l0)+uint32(_consts[81]))
bn= *_i32(a,uint32(c8+gd<<2))
ge= *_i32(a,uint32(bn)+140)
gf= *_i32(a,uint32(bn)+16)
gg= *_i32(a,uint32(bn)+24)
Z=p
bo=0
bZ:if Z!=dY{goto b0
}
*_i32(a,uint32(l0)+uint32(_consts[107]))=bo
d0=3
*_i32(a,uint32(l0)+uint32(_consts[108]))=int32(uint32(ge)>>(uint(d0)%32))&1
d1=63
d2=64
gj=base.I32_div_s(gf+d1,d2)
*_i32(a,uint32(l0)+uint32(_consts[109]))=gj
gk=base.I32_div_s(gg+d1,d2)
*_i32(a,uint32(l0)+uint32(_consts[110]))=gk
gl= *_i32(a,uint32(l0)+uint32(_consts[93]))
if gl==d0{goto b1
}
d3= *_i32(a,uint32(l0))
gm=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
gn=int32(*_u8(a,uint32(d3+gm)+uint32(_consts[85])))
d4=d3+gn<<2+45132
b2:gp= *_i32(a,uint32(d4))
gq= *_i32(a,uint32(l0)+uint32(_consts[92]))
gr= *_i32(a,uint32(gq)+72)
hd=Fn29485(m,gp,gr)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[111]))=base.I32_trunc_sat_f64_s(hd)
d5= *_i32(a,uint32(l0)+uint32(_consts[108]))
aa= *_i32(a,uint32(l0)+uint32(_consts[107]))
gs=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(gs)<160{goto l
}
d6=160
bp=Fn26112(m,d6)
a=m.M
if bp==0{goto l
}
base.MemoryFill(m,bp,int32(0),d6)
d7=bp
b3: *_i32(a,uint32(l0)+uint32(_consts[112]))=d7
d8=aa<<2
d9=0
ea=19
if uint64(2147418112-base.I64_extend_i32_u(ea))<uint64(base.I64_extend_i32_u(d8)){br=d9
goto m
}
bq=Fn38022(m,d8+ea)
a=m.M
if bq==0{br=d9
goto m
}
eb=(bq+19)& -16
*_i32(a,uint32(eb-4))=bq
br=eb
m: *_i32(a,uint32(l0)+uint32(_consts[113]))=br
ab=aa<<1
ec=0
ed=19
if uint64(2147418112-base.I64_extend_i32_u(ed))<uint64(base.I64_extend_i32_u(ab)){bt=ec
goto n
}
bs=Fn38022(m,ab+ed)
a=m.M
if bs==0{bt=ec
goto n
}
ee=(bs+19)& -16
*_i32(a,uint32(ee-4))=bs
bt=ee
n: *_i32(a,uint32(l0)+uint32(_consts[114]))=bt
if d5!=0{goto b4
}
ei=0
ej=35
if uint64(2147418112-base.I64_extend_i32_u(ej))<uint64(base.I64_extend_i32_u(aa)){bx=ei
goto o
}
bw=Fn38022(m,aa+ej)
a=m.M
if bw==0{bx=ei
goto o
}
ek=(bw+35)& -32
*_i32(a,uint32(ek-4))=bw
bx=ek
o:by=bx
b5: *_i32(a,uint32(l0)+uint32(_consts[115]))=by
gt= *_i32(a,uint32(l0)+uint32(_consts[112]))
if gt==0{goto c
}
gu= *_i32(a,uint32(l0)+uint32(_consts[113]))
if gu==0{goto c
}
gv= *_i32(a,uint32(l0)+uint32(_consts[114]))
if gv==0{goto c
}
if by==0{goto c
}
eU=0
*_i64(a,uint32(l0)+uint32(_consts[116]))=eU
*_i64(a,uint32(l0)+uint32(_consts[117]))=eU
b6:gy= *_i32(a,uint32(l0)+uint32(_consts[118]))
if 2<=gy{goto b7
}
gR= *_i32(a,uint32(l0)+uint32(_consts[92]))
gS=int32(*_u8(a,uint32(gR)+77))
if gS!=0{goto b8
}
bT=3
b9:af=0
bU=E+4
ca:if af!=bT*1336{goto cb
}
*_i32(a,uint32(l0)+uint32(_consts[119]))=dP
*_i32(a,uint32(l0)+uint32(_consts[120]))=dP
gU= *_i32(a,uint32(l0)+uint32(_consts[121]))
*_i32(a,uint32(l0)+uint32(_consts[121]))=l0+239280
eN=0
gV= *_i32(a,uint32(l0)+uint32(_consts[112]))
*_u8(a,uint32(gV)+24)=uint8(eN)
ag=eN
cc:gW= *_i32(a,uint32(l0)+uint32(_consts[110]))
if gW<=ag{goto cd
}
Fn29686(m,l0,bb,ag)
a=m.M
gY=m.ExcPending
if gY!=0{goto d
}
ag=ag+1
goto cc
aR:dK=f
goto aS
aU:dL=3
if f<=dL{goto ce
}
dM=f
cf:bj=dM-f
bk=f*1336+(l0+86288)+24
cg:if bj!=0{goto ch
}
goto bW
ce:dM=dL
goto cf
ch: *_i64(a,uint32(bk-4))=4294967297
bj=bj-1
bk=bk+1336
goto cg
aV:dN=f8
goto aW
aX:dO=f7
goto aY
f:bl= -1
bm=dR
goto k
bX:dY=1336
goto bY
b0:dZ=l0+Z
gh= *_i32(a,uint32(dZ)+uint32(_consts[122]))
gi= *_i32(a,uint32(dZ)+uint32(_consts[123]))
Z=Z+1336
bo=int32(base.Ui32(int32(4096))>>(uint(gh+gi)%32))+bo
goto bZ
b1:d4=l0+259968
goto b2
l:d7=0
goto b3
b4:ef=0
eg=35
if uint64(2147418112-base.I64_extend_i32_u(eg))<uint64(base.I64_extend_i32_u(ab)){bv=ef
goto p
}
bu=Fn38022(m,ab+eg)
a=m.M
if bu==0{bv=ef
goto p
}
eh=(bu+35)& -32
*_i32(a,uint32(eh-4))=bu
bv=eh
p:by=int32(uint32(bv)>>1)
goto b5
c:gw= *_i32(a,uint32(l0)+uint32(_consts[124]))
Fn26098(m,gw,2,9145360,0)
a=m.M
gx=m.ExcPending
if gx==0{goto b6
}
d:return
q:if l3!=0{goto ci
}
cj:if d5!=0{goto ck
}
cl:eO= *_i32(a,uint32(l0)+uint32(_consts[112]))
if eO!=0{goto cm
}
cn: *_i32(a,uint32(l0)+uint32(_consts[112]))=0
eP= *_i32(a,uint32(l0)+uint32(_consts[113]))
if eP!=0{goto co
}
cp: *_i32(a,uint32(l0)+uint32(_consts[113]))=0
eQ= *_i32(a,uint32(l0)+uint32(_consts[114]))
if eQ!=0{goto cq
}
cr: *_i32(a,uint32(l0)+uint32(_consts[114]))=0
eR= *_i32(a,uint32(l0)+uint32(_consts[115]))
if eR!=0{goto cs
}
ct: *_i32(a,uint32(l0)+uint32(_consts[115]))=0
m.G0=E+16
return
b7:el=0
*_u8(a,uint32(l0)+uint32(_consts[125]))=uint8(el)
*_i32(a,uint32(l0)+uint32(_consts[126]))=el
D=l0+86064
em=l0+580904
en= *_i32(a,uint32(l0)+uint32(_consts[127]))
eo= *_i32(a,uint32(l0)+uint32(_consts[118]))
if en<eo{goto cu
}
i=eo
cv:ep=404
eq= *_i32(a,uint32(l0)+uint32(_consts[108]))
y=i-1
bz=i*28-16
bA=i*ep-ep
cw:if 0<y+1{goto cx
}
Fn29135(m,em,i)
a=m.M
gH=m.ExcPending
if gH!=0{goto d
}
Fn29136(m,em,l0+243744,i)
a=m.M
gI=m.ExcPending
if gI!=0{goto d
}
bO=i
bP=i*28-12
cy:if bO<=0{goto cz
}
gP= *_i32(a,uint32(l0)+uint32(_consts[128]))
gQ= *_i32(a,uint32(gP+bP))
bS= *_i32(a,uint32(gQ)+4)
if D!=bS{goto cA
}
cB:bO=bO-1
bP=bP-28
goto cy
cu:i=en
goto cv
cx:gz= *_i32(a,uint32(l0)+uint32(_consts[128]))
bB=gz+bz
*_i32(a,uint32(bB))=18718
gA= *_i32(a,uint32(l0)+uint32(_consts[129]))
s=gA+bA
*_i32(a,uint32(s))=l0
er=0
*_i32(a,uint32(bB+8))=er
*_i32(a,uint32(bB+4))=s
*_i32(a,uint32(s+400))=y
*_i32(a,uint32(s+396))=y
if y==er{goto cC
}
ac=s+4
bC= *_i32(a,uint32(s+8))
*_i32(a,uint32(ac))=bC
if bC==D{goto r
}
base.MemoryCopy(m,bC,D,int32(151584))
es= *_i32(a,uint32(ac))
eV=0
*_i64(a,uint32(es)+uint32(_consts[130]))=eV
*_i64(a,uint32(es)+uint32(_consts[131]))=eV
ad= *_i32(a,uint32(l0)+uint32(_consts[107]))
j= *_i32(a,uint32(ac))
gB=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(gB)<160{goto s
}
et=160
bD=Fn26112(m,et)
a=m.M
if bD==0{goto s
}
base.MemoryFill(m,bD,int32(0),et)
eu=bD
cD: *_i32(a,uint32(j)+uint32(_consts[132]))=eu
ev=ad<<2
ew=0
ex=19
if uint64(2147418112-base.I64_extend_i32_u(ex))<uint64(base.I64_extend_i32_u(ev)){bF=ew
goto t
}
bE=Fn38022(m,ev+ex)
a=m.M
if bE==0{bF=ew
goto t
}
ey=(bE+19)& -16
*_i32(a,uint32(ey-4))=bE
bF=ey
t: *_i32(a,uint32(j)+uint32(_consts[133]))=bF
ae=ad<<1
ez=0
eA=19
if uint64(2147418112-base.I64_extend_i32_u(eA))<uint64(base.I64_extend_i32_u(ae)){bH=ez
goto u
}
bG=Fn38022(m,ae+eA)
a=m.M
if bG==0{bH=ez
goto u
}
eB=(bG+19)& -16
*_i32(a,uint32(eB-4))=bG
bH=eB
u: *_i32(a,uint32(j)+uint32(_consts[134]))=bH
if eq!=0{goto cE
}
eF=0
eG=35
if uint64(2147418112-base.I64_extend_i32_u(eG))<uint64(base.I64_extend_i32_u(ad)){bL=eF
goto v
}
bK=Fn38022(m,ad+eG)
a=m.M
if bK==0{bL=eF
goto v
}
eH=(bK+35)& -32
*_i32(a,uint32(eH-4))=bK
bL=eH
v:bM=bL
cF: *_i32(a,uint32(j)+uint32(_consts[135]))=bM
gC= *_i32(a,uint32(j)+uint32(_consts[132]))
if gC==0{goto e
}
gD= *_i32(a,uint32(j)+uint32(_consts[133]))
if gD==0{goto e
}
gE= *_i32(a,uint32(j)+uint32(_consts[134]))
if gE==0{goto e
}
if bM==0{goto e
}
eW=0
*_i64(a,uint32(j)+uint32(_consts[136]))=eW
*_i64(a,uint32(j)+uint32(_consts[137]))=eW
cG:bN= *_i32(a,uint32(ac))
eI= *_i32(a,uint32(bN)+uint32(_consts[138]))
*_i32(a,uint32(bN)+uint32(_consts[139]))=eI
*_i32(a,uint32(bN)+uint32(_consts[140]))=eI
r:y=y-1
bz=bz-28
bA=bA-404
goto cw
cC: *_i32(a,uint32(s+4))=D
goto r
s:eu=0
goto cD
cE:eC=0
eD=35
if uint64(2147418112-base.I64_extend_i32_u(eD))<uint64(base.I64_extend_i32_u(ae)){bJ=eC
goto w
}
bI=Fn38022(m,ae+eD)
a=m.M
if bI==0{bJ=eC
goto w
}
eE=(bI+35)& -32
*_i32(a,uint32(eE-4))=bI
bJ=eE
w:bM=int32(uint32(bJ)>>1)
goto cF
e:gF= *_i32(a,uint32(l0)+uint32(_consts[124]))
Fn26098(m,gF,2,9145360,0)
a=m.M
gG=m.ExcPending
if gG!=0{goto d
}
goto cG
cz:bQ=i
bR=i*404-400
cH:if bQ<=0{goto q
}
gJ= *_i32(a,uint32(l0)+uint32(_consts[129]))
e= *_i32(a,uint32(gJ+bR))
if D!=e{goto cI
}
cJ:bQ=bQ-1
bR=bR-404
goto cH
cI:if eq!=0{goto cK
}
cL:eJ= *_i32(a,uint32(e)+uint32(_consts[132]))
if eJ!=0{goto cM
}
cN: *_i32(a,uint32(e)+uint32(_consts[132]))=0
eK= *_i32(a,uint32(e)+uint32(_consts[133]))
if eK!=0{goto cO
}
cP: *_i32(a,uint32(e)+uint32(_consts[133]))=0
eL= *_i32(a,uint32(e)+uint32(_consts[134]))
if eL!=0{goto cQ
}
cR: *_i32(a,uint32(e)+uint32(_consts[134]))=0
eM= *_i32(a,uint32(e)+uint32(_consts[135]))
if eM!=0{goto cS
}
cT: *_i32(a,uint32(e)+uint32(_consts[135]))=0
goto cJ
cK:gK= *_i32(a,uint32(e)+uint32(_consts[135]))
*_i32(a,uint32(e)+uint32(_consts[135]))=gK<<1
goto cL
cM:gL= *_i32(a,uint32(eJ-4))
Fn38023(m,gL)
a=m.M
goto cN
cO:gM= *_i32(a,uint32(eK-4))
Fn38023(m,gM)
a=m.M
goto cP
cQ:gN= *_i32(a,uint32(eL-4))
Fn38023(m,gN)
a=m.M
goto cR
cS:gO= *_i32(a,uint32(eM-4))
Fn38023(m,gO)
a=m.M
goto cT
cA:g4= *_i64(a,uint32(l0)+uint32(_consts[116]))
g5= *_i64(a,uint32(bS)+uint32(_consts[136]))
*_i64(a,uint32(l0)+uint32(_consts[116]))=g4+g5
g6= *_i64(a,uint32(l0)+uint32(_consts[117]))
g7= *_i64(a,uint32(bS)+uint32(_consts[137]))
*_i64(a,uint32(l0)+uint32(_consts[117]))=g6+g7
goto cB
b8:bT=1
goto b9
cb:gT= *_i32(a,uint32(l0+af)+uint32(_consts[141]))
*_i32(a,uint32(bU))=gT
af=af+1336
bU=bU+4
goto ca
cU: *_i32(a,uint32(l0)+uint32(_consts[121]))=gU
goto q
cd:bV=l0+86336
bW=bT
bX=E+4
cV:if bW==0{goto cU
}
gX= *_i32(a,uint32(bX))
*_i32(a,uint32(bV))=gX
bV=bV+1336
bW=bW-1
bX=bX+4
goto cV
ci:g8= *_i64(a,uint32(l0)+uint32(_consts[116]))
*_i64(a,uint32(l3)+8)=g8
g9= *_i64(a,uint32(l0)+uint32(_consts[117]))
*_i64(a,uint32(l3))=g9
goto cj
ck:gZ= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(l0)+uint32(_consts[115]))=gZ<<1
goto cl
cm:g0= *_i32(a,uint32(eO-4))
Fn38023(m,g0)
a=m.M
goto cn
co:g1= *_i32(a,uint32(eP-4))
Fn38023(m,g1)
a=m.M
goto cp
cq:g2= *_i32(a,uint32(eQ-4))
Fn38023(m,g2)
a=m.M
goto cr
cs:g3= *_i32(a,uint32(eR-4))
Fn38023(m,g3)
a=m.M
goto ct
bD:fb=e9
goto bE
bA:fe=fc
goto bB
}
func Fn29819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var fN,fO,fP,c,f,b,bf,fQ,ca,bg,fR,K,L,bh,cb,az int32
var aA,cc,fS,cd,ce,cf,N,fT,fU,cg,bi,fV,O,P,bj,ch int32
var aB,aC,ci,fW,cj,ck,cl,r,cm,cn,h,fX,Q,co,fY,cp int32
var bk,fZ,R,S,bl,cq,aD,aE,cr,f0,cs,ct,cu,T,C,cv int32
var cw,U,f1,f2,f3,f4,cx,cy,cz,f5,s,bm,f6,cA,cB,D int32
var V,aF,cC,f7,cD,f8,f9,cE,ga,gb,gc,cF,bn,cG,gd,ge int32
var gf,W,cH,cI,gg,cJ,gh,cK,bo,gi,X,Y,bp,cL,aG,aH int32
var cM,gj,cN,cO,cP,Z,aI,cQ,cR,gk,gl,gm,gn,v,E,F int32
var gp,cS,bq,gq,aa,ab,br,cT,aJ,aK,cU,gr,cV,cW,cX,ac int32
var gs,cY,bs,gt,ad,ae,bt,cZ,aL,aM,c0,gu,c1,c2,c3,G int32
var gv,i,bu,d,c4,gw,c5,bv,gx,af,ag,bw,c6,aN,aO,c7 int32
var gy,c8,c9,da,ah,gz,db,bx,gA,ai,aj,by,dc,aP,aQ,dd int32
var gB,de,df,dg,ak,aR,dh,di,dj,dk,gC,gD,t,dl,dm,H int32
var dn,bz,do,dp,dq,bA,dr,aS,bB,ds,bC,dt,du,dv,dw,j int32
var dx,dy,gE,l,dz,gF,dA,aT,dB,al,am,dC,gG,dD,dE,dF int32
var an,dG,gH,dH,dI,dJ,aU,bD,ao,dK,dL,dM,gI,dN,dO,dP int32
var dQ,k,p,n,gJ,aV,bE,dR,gK,dS,bF,dT,dU,dV,gL,e int32
var dW,dX,gM,aW,dY,dZ,bG,d0,d1,gN,d2,aX,d3,d4,gO,d5 int32
var gP,d6,gQ,d7,gR,gS,d8,gT,g,bH,w,d9,aY,ea,gU,eb int32
var ec,aZ,ed,gV,bI,gW,bJ,bK,ap,ee,gX,ef,bL,eg,eh,ei int32
var bM,I,bN,ej,ek,el,em,bO,bP,bQ,a0,en,eo,ep,bR,bS int32
var eq,er,bT,es,bU,et,gY,gZ,g0,g1,g2,g3,eu,g4,ev,g5 int32
var u,bV,bW,aq,a1,ew,ex,bX,g6,ey,bY,ez,g7,eA,eB,eC int32
var g8,eD,eE,g9,eF,eG,eH,ha,eI,hb,hc,eJ,eK,hd,o,eL int32
var he,bZ,a2,eM,hf,eN,eO,eP,ar,as,x,at,hg,eQ,hh,b0 int32
var a3,eR,hi,eS,au,a4,a5,hj,b1,eT,b2,b3,hk,hl,eU,b4 int32
var eV,eW,hm,b5,a6,eX,eY,eZ,e0,hn,y,ho,hp,hq,hr,J int32
var av,aw,ax,q,z,A,B,hs,ay,e1,ht,b6,a7,e2,hu,e3 int32
var hv,e4,hw,b7,a8,e5,hx,a9,e6,e7,e8,e9,b8,hy,b9,hz int32
var fa,fb int32
var fc,fd,fe,hA,ff,fg,fh,fi,hB,fj,fk,fl,fm,hC,fn,ba int64
var hD,fo,fp,fq,fr,hE,fs,ft,fu,fv,hF,fw,fx,fy,fz,hG int64
var fA,fB,fC,fD,hH,fE,fF,fG,fH,hI,fI,bb,hJ,fJ,bc,hK int64
var fK,bd,hL,fL,be,hM,fM int64
_=gN
fN=m.G0
fO=m.G4
if fN-fO<65536{goto O
}
fP=m.G0
c=fP-16
m.G0=c
f=l3+120
b=l3+24
if l2==0{v=l0
goto t
}
bf=l0
p:fQ= *_i32(a,uint32(b)+24)
if fQ!=0{cf=0
goto P
}
ca= *_i32(a,uint32(b)+20)
bg=ca+1
*_i32(a,uint32(b)+20)=bg
fR= *(*int32)(unsafe.Add(a,_consts[142]))
fc= *_i64(a,uint32(b))
K=fR&base.I32_wrap_i64(int64(uint64(fc)>>(uint(base.I64_extend_i32_u(ca))%64)))
if bg<8{N=K
goto e
}
L= *_i32(a,uint32(b)+16)
bh= *_i32(a,uint32(b)+12)
if uint32(bh)<uint32(L){goto Q
}
cb=bh
R:az=0
aA=bg
fd=fc
S:if az+(L-cb)!=0{goto T
}
if uint32(aA)<65{N=K
goto e
}
if uint32(bh)<uint32(L){N=K
goto e
}
cf=K
P: *_i64(a,uint32(b)+20)=4294967296
N=cf
e:if N==0{v=bf
goto t
}
fT= *_i32(a,uint32(l3)+192)
fU= *_i32(a,uint32(b)+24)
if fU!=0{cl=0
goto U
}
cg= *_i32(a,uint32(b)+20)
bi=cg+2
*_i32(a,uint32(b)+20)=bi
fV= *(*int32)(unsafe.Add(a,_consts[143]))
fg= *_i64(a,uint32(b))
O=fV&base.I32_wrap_i64(int64(uint64(fg)>>(uint(base.I64_extend_i32_u(cg))%64)))
if bi<8{r=O
goto f
}
P= *_i32(a,uint32(b)+16)
bj= *_i32(a,uint32(b)+12)
if uint32(bj)<uint32(P){goto V
}
ch=bj
W:aB=0
aC=bi
fh=fg
X:if aB+(P-ch)!=0{goto Y
}
if uint32(aC)<65{r=O
goto f
}
if uint32(bj)<uint32(P){r=O
goto f
}
cl=O
U: *_i64(a,uint32(b)+20)=4294967296
r=cl
f:cm= *_i32(a,uint32(l3)+276)
cn=int32(1)<<(uint(r)%32)
if cm&cn!=0{au=l3
a4=c
a5=f
goto q
}
h=l3+196+fT*20
*_i32(a,uint32(h)+16)=0
*_i32(a,uint32(h)+12)=l1
*_i32(a,uint32(h)+8)=bf
*_i32(a,uint32(h))=r
*_i32(a,uint32(l3)+276)=int32(int64(cm)|int64(cn))
fX= *_i32(a,uint32(l3)+192)
*_i32(a,uint32(l3)+192)=fX+1
Q=h+16
if 2<=uint32(r){goto Z
}
gh= *_i32(a,uint32(b)+24)
if gh!=0{cP=0
goto aa
}
cK= *_i32(a,uint32(b)+20)
bo=cK+3
*_i32(a,uint32(b)+20)=bo
gi= *(*int32)(unsafe.Add(a,_consts[144]))
fp= *_i64(a,uint32(b))
X=gi&base.I32_wrap_i64(int64(uint64(fp)>>(uint(base.I64_extend_i32_u(cK))%64)))
if bo<8{Z=X
goto g
}
Y= *_i32(a,uint32(b)+16)
bp= *_i32(a,uint32(b)+12)
if uint32(bp)<uint32(Y){goto ab
}
cL=bp
ac:aG=0
aH=bo
fq=fp
ad:if aG+(Y-cL)!=0{goto ae
}
if uint32(aH)<65{Z=X
goto g
}
if uint32(bp)<uint32(Y){Z=X
goto g
}
cP=X
aa: *_i64(a,uint32(b)+20)=4294967296
Z=cP
g:aI=Z+2
*_i32(a,uint32(h)+4)=aI
cQ= -1
cR=int32(int64(cQ<<(uint(aI)%32))^int64(cQ))
gk= *_i32(a,uint32(h)+8)
gl= *_i32(a,uint32(h)+12)
gm=Fn29819(m,int32(uint32(cR+gk)>>(uint(aI)%32)),int32(uint32(gl+cR)>>(uint(aI)%32)),0,l3,Q)
a=m.M
gn=m.ExcPending
if gn!=0{goto h
}
if gm!=0{goto p
}
au=l3
a4=c
a5=f
q:hj= *_i32(a,uint32(au))
b1=au
eT=hj
b2=a4
b3=a5
af:switch eT{case 0,5:J=b1
av=3
aw=b2
ax=b3
goto c
default:q=b1
z=0
A=b2
B=b3
}
b:Fn38023(m,z)
a=m.M
hs= *_i32(a,uint32(q)+160)
Fn38023(m,hs)
a=m.M
ay=q+172
if ay==0{goto u
}
e1= *_i32(a,uint32(ay)+8)
ht= *_i32(a,uint32(ay))
Fn38023(m,ht)
a=m.M
b6=0
*_i32(a,uint32(ay)+8)=b6
*_i32(a,uint32(ay))=b6
if e1==b6{goto u
}
a7=e1
ag:e2= *_i32(a,uint32(a7)+8)
hu= *_i32(a,uint32(a7))
Fn38023(m,hu)
a=m.M
Fn38023(m,a7)
a=m.M
if e2!=0{a7=e2
goto ag
}
u:a9=q
e6=A
e7=B
e8=0
ah:e9= *_i32(a,uint32(a9)+168)
if e9!=0{goto ai
}
aj:b8=a9+124
if b8!=0{goto ak
}
al:b9=a9+136
if b9!=0{goto am
}
an:base.MemoryFill(m,e7,int32(0),int32(72))
fa=e8
fb=e6
ao:m.G0=fb+16
return fa
O:base.Wasm_trap_unreachable()
for{}
v:if l4!=0{goto ap
}
aq: *_i32(a,uint32(l3)+112)=0
if l2!=0{fa=1
fb=c
goto ao
}
hv= *_i32(a,uint32(l3)+160)
Fn38023(m,hv)
a=m.M
if d==0{goto w
}
e4= *_i32(a,uint32(d)+8)
hw= *_i32(a,uint32(d))
Fn38023(m,hw)
a=m.M
b7=0
*_i32(a,uint32(d)+8)=b7
*_i32(a,uint32(d))=b7
if e4==b7{goto w
}
a8=e4
ar:e5= *_i32(a,uint32(a8)+8)
hx= *_i32(a,uint32(a8))
Fn38023(m,hx)
a=m.M
Fn38023(m,a8)
a=m.M
if e5!=0{a8=e5
goto ar
}
w:a9=l3
e6=c
e7=f
e8=1
goto ah
c: *_i32(a,uint32(J))=av
q=J
z=0
A=aw
B=ax
goto b
as: *_i32(a,uint32(l3)+164)=n
hk= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l3)+160)=hk
hl= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l3)+168)=hl
Fn38023(m,k)
a=m.M
if 0<i{goto at
}
*_i32(a,uint32(f))=0
au: *_i32(a,uint32(l3)+104)=l1
*_i32(a,uint32(l3)+100)=v
b5= -1
a6= *_i32(a,uint32(l3)+152)
if a6!=0{goto av
}
eX=b5
aw: *_i32(a,uint32(l3)+148)=eX
eY=1
*_i32(a,uint32(l3)+156)=int32(uint32(int32(int64(v)+int64(eY<<(uint(a6)%32)))-eY)>>(uint(a6)%32))
if l2!=0{goto ax
}
be=base.I64_extend_i32_s(v)*base.I64_extend_i32_s(l1)
eZ=4
e0=0
if be!=0{goto ay
}
az:hn=Fn38022(m,eZ*base.I32_wrap_i64(be))
a=m.M
y=hn
x:if y==0{goto aA
}
hp=Fn29820(m,l3,y,v,l1,l1,0)
a=m.M
hq=m.ExcPending
if hq!=0{goto h
}
if hp==0{q=l3
z=y
A=c
B=f
goto b
}
hr= *_i32(a,uint32(l3)+48)
if hr==0{e3=y
goto v
}
q=l3
z=y
A=c
B=f
goto b
t:E=0
F=1
gp= *_i32(a,uint32(b)+24)
if gp!=0{cX=E
goto aB
}
cS= *_i32(a,uint32(b)+20)
bq=cS+F
*_i32(a,uint32(b)+20)=bq
gq= *(*int32)(unsafe.Add(a,_consts[142]))
ft= *_i64(a,uint32(b))
aa=gq&base.I32_wrap_i64(int64(uint64(ft)>>(uint(base.I64_extend_i32_u(cS))%64)))
if bq<8{ac=aa
goto i
}
ab= *_i32(a,uint32(b)+16)
br= *_i32(a,uint32(b)+12)
if uint32(br)<uint32(ab){goto aC
}
cT=br
aD:aJ=0
aK=bq
fu=ft
aE:if aJ+(ab-cT)!=0{goto aF
}
if uint32(aK)<65{ac=aa
goto i
}
if uint32(br)<uint32(ab){ac=aa
goto i
}
cX=aa
aB: *_i64(a,uint32(b)+20)=4294967296
ac=cX
i:if ac==0{i=E
goto y
}
gs= *_i32(a,uint32(b)+24)
if gs!=0{c3=0
goto aG
}
cY= *_i32(a,uint32(b)+20)
bs=cY+4
*_i32(a,uint32(b)+20)=bs
gt= *(*int32)(unsafe.Add(a,_consts[145]))
fx= *_i64(a,uint32(b))
ad=gt&base.I32_wrap_i64(int64(uint64(fx)>>(uint(base.I64_extend_i32_u(cY))%64)))
if bs<8{G=ad
goto j
}
ae= *_i32(a,uint32(b)+16)
bt= *_i32(a,uint32(b)+12)
if uint32(bt)<uint32(ae){goto aH
}
cZ=bt
aI:aL=0
aM=bs
fy=fx
aJ:if aL+(ae-cZ)!=0{goto aK
}
if uint32(aM)<65{G=ad
goto j
}
if uint32(bt)<uint32(ae){G=ad
goto j
}
c3=ad
aG: *_i64(a,uint32(b)+20)=4294967296
G=c3
j:if uint32(G-1)<11{i=G
goto y
}
gv= *_i32(a,uint32(l3))
switch gv{case 0,5:J=l3
av=3
aw=c
ax=f
goto c
default:q=l3
z=E
A=c
B=f
goto b
}
Q:cb=L
goto R
T:fe=int64(uint64(fd)>>8)
*_i64(a,uint32(b))=fe
cc=az+L
fS= *_i32(a,uint32(b)+8)
hA=int64(*_u8(a,uint32(cc+fS)))
cd=aA-8
*_i32(a,uint32(b)+20)=cd
ce=1
*_i32(a,uint32(b)+16)=cc+ce
ff=hA<<56|fe
*_i64(a,uint32(b))=ff
if 15<aA{az=az+ce
aA=cd
fd=ff
goto S
}
N=K
goto e
V:ch=P
goto W
Y:fi=int64(uint64(fh)>>8)
*_i64(a,uint32(b))=fi
ci=aB+P
fW= *_i32(a,uint32(b)+8)
hB=int64(*_u8(a,uint32(ci+fW)))
cj=aC-8
*_i32(a,uint32(b)+20)=cj
ck=1
*_i32(a,uint32(b)+16)=ci+ck
fj=hB<<56|fi
*_i64(a,uint32(b))=fj
if 15<aC{aB=aB+ck
aC=cj
fh=fj
goto X
}
r=O
goto f
Z:if r!=3{goto p
}
co=0
fY= *_i32(a,uint32(b)+24)
if fY!=0{cu=co
goto aL
}
cp= *_i32(a,uint32(b)+20)
bk=cp+8
*_i32(a,uint32(b)+20)=bk
fZ= *(*int32)(unsafe.Add(a,_consts[146]))
fk= *_i64(a,uint32(b))
R=fZ&base.I32_wrap_i64(int64(uint64(fk)>>(uint(base.I64_extend_i32_u(cp))%64)))
if bk<8{T=R
goto k
}
S= *_i32(a,uint32(b)+16)
bl= *_i32(a,uint32(b)+12)
if uint32(bl)<uint32(S){goto aM
}
cq=bl
aN:aD=0
aE=bk
fl=fk
aO:if aD+(S-cq)!=0{goto aP
}
if uint32(aE)<65{T=R
goto k
}
if uint32(bl)<uint32(S){T=R
goto k
}
cu=R
aL: *_i64(a,uint32(b)+20)=4294967296
T=cu
k:C=T+1
if 16<C{U=co
goto z
}
if 4<C{U=1
goto z
}
cv=2
if cv<C{goto aQ
}
cw=3
aR:U=cw
z: *_i32(a,uint32(h)+4)=U
f1= *_i32(a,uint32(h)+8)
f2=Fn29819(m,C,1,0,l3,Q)
a=m.M
f3=m.ExcPending
if f3!=0{goto h
}
if f2==0{au=l3
a4=c
a5=f
goto q
}
f4= *_i32(a,uint32(h)+4)
cx=int32(base.Ui32(int32(8))>>(uint(f4)%32))
ba=base.I64_extend_i32_u(int32(1)<<(uint(cx)%32))
cy=4
cz=0
if ba!=0{goto aS
}
aT:f5=Fn38022(m,cy*base.I32_wrap_i64(ba))
a=m.M
s=f5
A:if s!=0{goto aU
}
cJ= *_i32(a,uint32(l3))
switch cJ{case 0,5:J=l3
av=1
aw=c
ax=f
goto c
default:b1=l3
eT=cJ
b2=c
b3=f
goto af
}
aM:cq=S
goto aN
aP:fm=int64(uint64(fl)>>8)
*_i64(a,uint32(b))=fm
cr=aD+S
f0= *_i32(a,uint32(b)+8)
hC=int64(*_u8(a,uint32(cr+f0)))
cs=aE-8
*_i32(a,uint32(b)+20)=cs
ct=1
*_i32(a,uint32(b)+16)=cr+ct
fn=hC<<56|fm
*_i64(a,uint32(b))=fn
if 15<aE{aD=aD+ct
aE=cs
fl=fn
goto aO
}
T=R
goto k
aQ:cw=cv
goto aR
h:return 0
aS:hD=base.I64_div_u_s(int64(2147418112),ba)
fo=base.I64_extend_i32_u(cy)
if 4294967295<uint64(ba*fo){s=cz
goto A
}
if uint64(hD)<uint64(fo){s=cz
goto A
}
goto aT
aU:bm= *_i32(a,uint32(Q))
f6= *_i32(a,uint32(bm))
*_i32(a,uint32(s))=f6
if C<2{W=4
goto B
}
cA=5
cB=C<<2
if cB<=cA{goto aV
}
D=cB
aW:if D!=5{goto aX
}
bn=4
aY:cG=bn+s
gd=int32(*_u8(a,uint32(cG-4)))
ge=int32(*_u8(a,uint32(bm+bn)))
gf=gd+ge
*_u8(a,uint32(cG))=uint8(gf)
W=D
B:cH=int32(4)<<(uint(cx)%32)
if uint32(cH)<=uint32(W){goto C
}
cI=cH-W
if cI==0{goto C
}
base.MemoryFill(m,W+s,int32(0),cI)
C:gg= *_i32(a,uint32(Q))
Fn38023(m,gg)
a=m.M
*_i32(a,uint32(Q))=s
bf=int32(uint32(int32(int64(f1)+int64(int32(1)<<(uint(U)%32)))-1)>>(uint(U)%32))
goto p
aV:D=cA
goto aW
aX:V=0
aZ:aF=V+s
cC=4
f7=int32(*_u8(a,uint32(aF)))
cD=bm+V
f8=int32(*_u8(a,uint32(cD+cC)))
f9=f7+f8
*_u8(a,uint32(aF+cC))=uint8(f9)
cE=5
ga=int32(*_u8(a,uint32(aF+1)))
gb=int32(*_u8(a,uint32(cD+cE)))
gc=ga+gb
*_u8(a,uint32(aF+cE))=uint8(gc)
cF=V+2
if D&2147483644-4!=cF{V=cF
goto aZ
}
if D&1==0{W=D
goto B
}
bn=V+6
goto aY
ab:cL=Y
goto ac
ae:fr=int64(uint64(fq)>>8)
*_i64(a,uint32(b))=fr
cM=aG+Y
gj= *_i32(a,uint32(b)+8)
hE=int64(*_u8(a,uint32(cM+gj)))
cN=aH-8
*_i32(a,uint32(b)+20)=cN
cO=1
*_i32(a,uint32(b)+16)=cM+cO
fs=hE<<56|fr
*_i64(a,uint32(b))=fs
if 15<aH{aG=aG+cO
aH=cN
fq=fs
goto ad
}
Z=X
goto g
y:bu=0
*_i32(a,uint32(c)+12)=bu
*_i32(a,uint32(c)+8)=bu
d=l3+172
if l2==bu{goto a0
}
c4=1
gw= *_i32(a,uint32(b)+24)
if gw!=0{da=0
goto a1
}
c5= *_i32(a,uint32(b)+20)
bv=c5+c4
*_i32(a,uint32(b)+20)=bv
gx= *(*int32)(unsafe.Add(a,_consts[142]))
fB= *_i64(a,uint32(b))
af=gx&base.I32_wrap_i64(int64(uint64(fB)>>(uint(base.I64_extend_i32_u(c5))%64)))
if bv<8{ah=af
goto l
}
ag= *_i32(a,uint32(b)+16)
bw= *_i32(a,uint32(b)+12)
if uint32(bw)<uint32(ag){goto a2
}
c6=bw
a3:aN=0
aO=bv
fC=fB
a4:if aN+(ag-c6)!=0{goto a5
}
if uint32(aO)<65{ah=af
goto l
}
if uint32(bw)<uint32(ag){ah=af
goto l
}
da=af
a1: *_i64(a,uint32(b)+20)=4294967296
ah=da
l:if ah==0{k=E
p=F
n=c4
goto d
}
gz= *_i32(a,uint32(b)+24)
if gz!=0{dg=0
goto a6
}
db= *_i32(a,uint32(b)+20)
bx=db+3
*_i32(a,uint32(b)+20)=bx
gA= *(*int32)(unsafe.Add(a,_consts[144]))
fF= *_i64(a,uint32(b))
ai=gA&base.I32_wrap_i64(int64(uint64(fF)>>(uint(base.I64_extend_i32_u(db))%64)))
if bx<8{ak=ai
goto m
}
aj= *_i32(a,uint32(b)+16)
by= *_i32(a,uint32(b)+12)
if uint32(by)<uint32(aj){goto a7
}
dc=by
a8:aP=0
aQ=bx
fG=fF
a9:if aP+(aj-dc)!=0{goto ba
}
if uint32(aQ)<65{ak=ai
goto m
}
if uint32(by)<uint32(aj){ak=ai
goto m
}
dg=ai
a6: *_i64(a,uint32(b)+20)=4294967296
ak=dg
m:aR=ak+2
dh=int32(1)<<(uint(aR)%32)
di=1
dj=int32(uint32(int32(int64(v)+int64(dh))-di)>>(uint(aR)%32))
dk=int32(uint32(int32(int64(l1)+int64(dh))-di)>>(uint(aR)%32))
gC=Fn29819(m,dj,dk,0,l3,c+12)
a=m.M
gD=m.ExcPending
if gD!=0{goto h
}
if gC==0{ar=l3
as=E
x=c
at=f
goto n
}
*_i32(a,uint32(l3)+152)=aR
t=dk*dj
if t<=0{j=F
goto D
}
dl=0
dm= *_i32(a,uint32(c)+12)
if t!=1{goto bb
}
ds=dl
bC=F
bc:dt=dm+ds<<2
du=int32(*_u16(a,uint32(dt)+1))
*_i32(a,uint32(dt))=du
dv=du+1
if dv<bC{goto bd
}
dw=dv
be:j=dw
D:if 1000<uint32(j){goto E
}
if v*l1<j{goto E
}
k=0
p=j
n=j
d:gJ= *_i32(a,uint32(l3)+48)
if gJ!=0{ar=l3
as=k
x=c
at=f
goto n
}
aV=c+8
bE=0
if p<n{o=bE
goto a
}
if base.B2i32(k==0)&base.B2i32(n!=p)!=0{o=bE
goto a
}
dR=1
gK=int32(*_u16(a,uint32(i<<(uint(dR)%32))+uint32(_consts[147])))
dS=280
bF=dR<<(uint(i)%32)
if i<=0{goto bf
}
dT=int32(int64(bF)+int64(dS))
bg:bc=base.I64_extend_i32_s(dT)
dU=4
dV=0
if bc!=0{goto bh
}
bi:gL=Fn38024(m,base.I32_wrap_i64(bc),dU)
a=m.M
e=gL
F:bd=base.I64_extend_i32_s(n)
dW=548
dX=0
if bd!=0{goto bj
}
bk:gM=Fn38022(m,dW*base.I32_wrap_i64(bd))
a=m.M
aW=gM
G: *_i32(a,uint32(aV))=aW
if aW==0{goto r
}
if e==0{goto r
}
dY=n*gK
dZ=0
*_i32(a,uint32(d)+8)=dZ
*_i32(a,uint32(d)+16)=d
bG=Fn30193(m,base.I64_extend_i32_s(dY),4)
a=m.M
*_i32(a,uint32(d))=bG
if bG!=0{goto bl
}
d0=dZ
bm:if d0==0{goto r
}
if 0<p{goto bn
}
bo:Fn38023(m,e)
a=m.M
eP=1
bp:if eP!=0{goto as
}
ar=l3
as=k
x=c
at=f
n:Fn38023(m,as)
a=m.M
hg= *_i32(a,uint32(x)+12)
Fn38023(m,hg)
a=m.M
if d==0{goto H
}
eQ= *_i32(a,uint32(d)+8)
hh= *_i32(a,uint32(d))
Fn38023(m,hh)
a=m.M
b0=0
*_i32(a,uint32(d)+8)=b0
*_i32(a,uint32(d))=b0
if eQ==b0{goto H
}
a3=eQ
bq:eR= *_i32(a,uint32(a3)+8)
hi= *_i32(a,uint32(a3))
Fn38023(m,hi)
a=m.M
Fn38023(m,a3)
a=m.M
if eR!=0{a3=eR
goto bq
}
H:eS= *_i32(a,uint32(x)+8)
if eS!=0{goto br
}
bs:au=ar
a4=x
a5=at
goto q
aC:cT=ab
goto aD
aF:fv=int64(uint64(fu)>>8)
*_i64(a,uint32(b))=fv
cU=aJ+ab
gr= *_i32(a,uint32(b)+8)
hF=int64(*_u8(a,uint32(cU+gr)))
cV=aK-8
*_i32(a,uint32(b)+20)=cV
cW=1
*_i32(a,uint32(b)+16)=cU+cW
fw=hF<<56|fv
*_i64(a,uint32(b))=fw
if 15<aK{aJ=aJ+cW
aK=cV
fu=fw
goto aE
}
ac=aa
goto i
aH:cZ=ae
goto aI
aK:fz=int64(uint64(fy)>>8)
*_i64(a,uint32(b))=fz
c0=aL+ae
gu= *_i32(a,uint32(b)+8)
hG=int64(*_u8(a,uint32(c0+gu)))
c1=aM-8
*_i32(a,uint32(b)+20)=c1
c2=1
*_i32(a,uint32(b)+16)=c0+c2
fA=hG<<56|fz
*_i64(a,uint32(b))=fA
if 15<aM{aL=aL+c2
aM=c1
fy=fA
goto aJ
}
G=ad
goto j
a0:k=E
p=F
n=1
goto d
a2:c6=ag
goto a3
a5:fD=int64(uint64(fC)>>8)
*_i64(a,uint32(b))=fD
c7=aN+ag
gy= *_i32(a,uint32(b)+8)
hH=int64(*_u8(a,uint32(c7+gy)))
c8=aO-8
*_i32(a,uint32(b)+20)=c8
c9=1
*_i32(a,uint32(b)+16)=c7+c9
fE=hH<<56|fD
*_i64(a,uint32(b))=fE
if 15<aO{aN=aN+c9
aO=c8
fC=fE
goto a4
}
ah=af
goto l
a7:dc=aj
goto a8
ba:fH=int64(uint64(fG)>>8)
*_i64(a,uint32(b))=fH
dd=aP+aj
gB= *_i32(a,uint32(b)+8)
hI=int64(*_u8(a,uint32(dd+gB)))
de=aQ-8
*_i32(a,uint32(b)+20)=de
df=1
*_i32(a,uint32(b)+16)=dd+df
fI=hI<<56|fH
*_i64(a,uint32(b))=fI
if 15<aQ{aP=aP+df
aQ=de
fG=fI
goto a9
}
ak=ai
goto m
bb:H=dm
dn=dl
bz=F
bt:do=int32(*_u16(a,uint32(H)+1))
*_i32(a,uint32(H))=do
dp=int32(*_u16(a,uint32(H+5)))
*_i32(a,uint32(H+4))=dp
dq=do+1
if dq<bz{goto bu
}
bA=dq
bv:dr=dp+1
if dr<bA{goto bw
}
aS=dr
bx:bB=dn+2
if t&2147483646!=bB{H=H+8
dn=bB
bz=aS
goto bt
}
if t&1==0{j=aS
goto D
}
ds=bB
bC=aS
goto bc
bu:bA=bz
goto bv
bw:aS=bA
goto bx
bd:dw=bC
goto be
E:bb=base.I64_extend_i32_u(j)
dx=4
dy=0
if bb!=0{goto by
}
bz:gE=Fn38022(m,dx*base.I32_wrap_i64(bb))
a=m.M
l=gE
I:if l==0{goto bA
}
dA=j<<2
if dA!=0{goto bB
}
bC:if t<=0{goto bD
}
aT=0
dB= *_i32(a,uint32(c)+12)
if t==1{ao=aT
dK=aT
goto J
}
al=aT
am=dB
dC=aT
bE:gG= *_i32(a,uint32(am))
dD=l+gG<<2
dE= *_i32(a,uint32(dD))
if dE!= -1{goto bF
}
*_i32(a,uint32(dD))=al
dF=al
an=al+1
bG: *_i32(a,uint32(am))=dF
dG=am+4
gH= *_i32(a,uint32(dG))
dH=l+gH<<2
dI= *_i32(a,uint32(dH))
if dI!= -1{goto bH
}
*_i32(a,uint32(dH))=an
dJ=an
aU=an+1
bI: *_i32(a,uint32(dG))=dJ
bD=dC+2
if t&2147483646!=bD{al=aU
am=am+8
dC=bD
goto bE
}
if t&1!=0{ao=aU
dK=bD
goto J
}
k=l
p=j
n=aU
goto d
by:hJ=base.I64_div_u_s(int64(2147418112),bb)
fJ=base.I64_extend_i32_u(dx)
if 4294967295<uint64(bb*fJ){l=dy
goto I
}
if uint64(hJ)<uint64(fJ){l=dy
goto I
}
goto bz
bA:dz=0
gF= *_i32(a,uint32(l3))
switch gF{case 0,5:default:ar=l3
as=dz
x=c
at=f
goto n
}
*_i32(a,uint32(l3))=1
ar=l3
as=dz
x=c
at=f
goto n
bB:base.MemoryFill(m,l,int32(255),dA)
goto bC
bD:k=l
p=j
n=0
goto d
J:dL=2
dM=dB+dK<<(uint(dL)%32)
gI= *_i32(a,uint32(dM))
dN=l+gI<<(uint(dL)%32)
dO= *_i32(a,uint32(dN))
if dO!= -1{goto bJ
}
*_i32(a,uint32(dN))=ao
dP=ao
dQ=ao+1
bK: *_i32(a,uint32(dM))=dP
k=l
p=j
n=dQ
goto d
bF:dF=dE
an=al
goto bG
bH:dJ=dI
aU=an
goto bI
bJ:dP=dO
dQ=ao
goto bK
a:Fn38023(m,o)
a=m.M
if d==0{goto K
}
eL= *_i32(a,uint32(d)+8)
he= *_i32(a,uint32(d))
Fn38023(m,he)
a=m.M
bZ=0
*_i32(a,uint32(d)+8)=bZ
*_i32(a,uint32(d))=bZ
if eL==bZ{goto K
}
a2=eL
bL:eM= *_i32(a,uint32(a2)+8)
hf= *_i32(a,uint32(a2))
Fn38023(m,hf)
a=m.M
Fn38023(m,a2)
a=m.M
if eM!=0{a2=eM
goto bL
}
K:eN= *_i32(a,uint32(aV))
if eN!=0{goto bM
}
bN:eO=0
*_i32(a,uint32(aV))=eO
eP=eO
goto bp
bf:dT=dS
goto bg
bh:hK=base.I64_div_u_s(int64(2147418112),bc)
fK=base.I64_extend_i32_u(dU)
if 4294967295<uint64(bc*fK){e=dV
goto F
}
if uint64(hK)<uint64(fK){e=dV
goto F
}
goto bi
bj:hL=base.I64_div_u_s(int64(2147418112),bd)
fL=base.I64_extend_i32_u(dW)
if 4294967295<uint64(bd*fL){aW=dX
goto G
}
if uint64(hL)<uint64(fL){aW=dX
goto G
}
goto bk
r:hd= *_i32(a,uint32(l3))
switch hd{case 0,5:goto bO
default:o=e
goto a
}
bl: *_i32(a,uint32(d)+12)=dY
*_i32(a,uint32(d)+4)=bG
d0=1
goto bm
bn:d1=280
gN=base.B2i32(0<i)
if 0<i{goto bP
}
d2=d1
bQ:aX=bE
bR:if k==0{d8=aX
goto L
}
d3= *_i32(a,uint32(k+aX<<2))
if d3!= -1{d8=d3
goto L
}
d4=0
gO=Fn29816(m,d2,l3,e,d4)
a=m.M
if gO==d4{o=e
goto a
}
d5=0
gP=Fn29816(m,256,l3,e,d5)
a=m.M
if gP==d5{o=e
goto a
}
d6=0
gQ=Fn29816(m,256,l3,e,d6)
a=m.M
if gQ==d6{o=e
goto a
}
d7=0
gR=Fn29816(m,256,l3,e,d7)
a=m.M
if gR==d7{o=e
goto a
}
gS=Fn29816(m,40,l3,e,0)
a=m.M
if gS!=0{goto o
}
o=e
goto a
bP:d2=int32(int64(bF)+int64(d1))
goto bQ
o:eK=aX+1
if eK!=p{aX=eK
goto bR
}
goto bo
L:gT= *_i32(a,uint32(aV))
g=gT+d8*548
bH=0
w=bH
d9=1
aY=bH
ea=bH
bS:gU=int32(*_u16(a,uint32(w<<1)+uint32(_consts[148])))
if w!=0{goto bT
}
eb=bF
bU:if 0<i{goto bV
}
ec=0
bW:aZ=gU+ec
ed=Fn29816(m,aZ,l3,e,d)
a=m.M
gV= *_i32(a,uint32(d)+16)
bI= *_i32(a,uint32(gV)+4)
*_i32(a,uint32(g+w<<2))=bI
if ed==0{o=e
goto a
}
if d9==0{goto bX
}
bJ=int32(*_u8(a,uint32(bI)))
if w&3==0{bK=bJ
ap=1
goto M
}
bK=bJ
ap=base.B2i32(bJ&255==0)
M:ee= *_i32(a,uint32(d)+16)
gX= *_i32(a,uint32(ee)+4)
*_i32(a,uint32(ee)+4)=gX+ed<<2
ef=ea+bK&255
if w!=4{goto bY
}
et=0
*_i32(a,uint32(g)+28)=et
*_i32(a,uint32(g)+20)=ap
if ap==et{goto s
}
gY= *_i32(a,uint32(g)+8)
gZ=int32(*_u16(a,uint32(gY)+2))
g0= *_i32(a,uint32(g)+4)
g1=int32(*_u16(a,uint32(g0)+2))
g2= *_i32(a,uint32(g)+12)
g3=int32(*_u16(a,uint32(g2)+2))
eu=gZ|g1<<16|g3<<24
*_i32(a,uint32(g)+24)=eu
if ef!=0{goto s
}
g4= *_i32(a,uint32(g))
ev=int32(*_u16(a,uint32(g4)+2))
if 255<uint32(ev){goto s
}
*_i64(a,uint32(g)+28)=1
*_i32(a,uint32(g)+24)=eu|ev<<8&65280
goto o
bT:eb=0
goto bU
bV:ec=eb
goto bW
bX:gW=int32(*_u8(a,uint32(bI)))
bK=gW
ap=0
goto M
bY:bL= *_i32(a,uint32(e))
if aZ<2{bU=bL
goto N
}
eg=aZ-1
eh=3
ei=eg&eh
if uint32(eh)<=uint32(aZ-2){goto bZ
}
eo=bL
ep=1
b0:bR=eo
bS=e+ep<<2
eq=ei
b1:er= *_i32(a,uint32(bS))
if bR<er{goto b2
}
bT=bR
b3:es=eq-1
if es!=0{bR=bT
bS=bS+4
eq=es
goto b1
}
bU=bT
N:w=w+1
d9=ap
aY=bU+aY
ea=ef
goto bS
bZ:bM=bL
I=e+16
bN=0
b4:ej= *_i32(a,uint32(I))
ek= *_i32(a,uint32(I-4))
el= *_i32(a,uint32(I-8))
em= *_i32(a,uint32(I-12))
if bM<em{goto b5
}
bO=bM
b6:if bO<el{goto b7
}
bP=bO
b8:if bP<ek{goto b9
}
bQ=bP
ca:if bQ<ej{goto cb
}
a0=bQ
cc:en=bN+4
if eg&-4!=en{bM=a0
I=I+16
bN=en
goto b4
}
if ei==0{bU=a0
goto N
}
eo=a0
ep=bN+5
goto b0
b5:bO=em
goto b6
b7:bP=el
goto b8
b9:bQ=ek
goto ca
cb:a0=ej
goto cc
b2:bT=er
goto b3
s: *_i32(a,uint32(g)+32)=base.B2i32(aY<6)
if 5<aY{goto o
}
g5= *_i32(a,uint32(g))
u=g+40
bV=g5
bW=0
cd:aq=u-4
a1= *_i32(a,uint32(bV))
ew=int32(uint32(a1)>>16)
if 16777216<=uint32(a1){goto ce
}
ex=ew<<8
*_i32(a,uint32(u))=ex
bX=a1&255
*_i32(a,uint32(aq))=bX
g6= *_i32(a,uint32(g)+4)
ey=int32(uint32(bW)>>(uint(bX)%32))
bY=2
ez=g6+ey<<(uint(bY)%32)
g7=int32(*_u16(a,uint32(ez)+2))
eA=int32(*_u8(a,uint32(ez)))
eB=bX+eA
*_i32(a,uint32(aq))=eB
eC=g7<<16|ex
*_i32(a,uint32(u))=eC
g8= *_i32(a,uint32(g)+8)
eD=int32(uint32(ey)>>(uint(eA)%32))
eE=g8+eD<<(uint(bY)%32)
g9=int32(*_u16(a,uint32(eE)+2))
eF=int32(*_u8(a,uint32(eE)))
eG=eB+eF
*_i32(a,uint32(aq))=eG
eH=eC|g9
*_i32(a,uint32(u))=eH
ha= *_i32(a,uint32(g)+12)
eI=ha+int32(uint32(eD)>>(uint(eF)%32))<<(uint(bY)%32)
hb=int32(*_u16(a,uint32(eI)+2))
hc=int32(*_u8(a,uint32(eI)))
*_i32(a,uint32(aq))=eG+hc
*_i32(a,uint32(u))=hb<<24|eH
cf:eJ=bW+1
if eJ!=64{u=u+8
bV=bV+4
bW=eJ
goto cd
}
goto o
ce: *_i32(a,uint32(u))=ew
*_i32(a,uint32(aq))=a1&255|256
goto cf
bO: *_i32(a,uint32(l3))=1
o=e
goto a
bM:Fn38023(m,eN)
a=m.M
goto bN
br:Fn38023(m,eS)
a=m.M
goto bs
at:eU=int32(1)<<(uint(i)%32)
*_i32(a,uint32(l3)+120)=eU
b4=l3+124
eV=Fn30194(m,base.I64_extend_i32_s(eU),4)
a=m.M
*_i32(a,uint32(b4))=eV
if eV==0{goto cg
}
*_i32(a,uint32(b4)+8)=i
*_i32(a,uint32(b4)+4)=32-i
eW=1
ch:if eW!=0{goto au
}
hm= *_i32(a,uint32(l3))
switch hm{case 0,5:J=l3
av=1
aw=c
ax=f
goto c
default:q=l3
z=0
A=c
B=f
goto b
}
cg:eW=0
goto ch
av:eX=int32(int64(b5<<(uint(a6)%32))^int64(b5))
goto aw
ax: *_i32(a,uint32(l3)+4)=1
e3=0
goto v
ay:hM=base.I64_div_u_s(int64(2147418112),be)
fM=base.I64_extend_i32_u(eZ)
if 4294967295<uint64(be*fM){y=e0
goto x
}
if uint64(hM)<uint64(fM){y=e0
goto x
}
goto az
aA:ho= *_i32(a,uint32(l3))
switch ho{case 0,5:J=l3
av=1
aw=c
ax=f
goto c
default:q=l3
z=0
A=c
B=f
goto b
}
ap: *_i32(a,uint32(l4))=e3
goto aq
ai:Fn38023(m,e9)
a=m.M
goto aj
ak:hy= *_i32(a,uint32(b8))
Fn38023(m,hy)
a=m.M
*_i32(a,uint32(b8))=0
goto al
am:hz= *_i32(a,uint32(b9))
Fn38023(m,hz)
a=m.M
*_i32(a,uint32(b9))=0
goto an
}
func Fn29847(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var be,dl,ah,ai,dm,aj,dn,do,dp,dq,dr,L,s,bf,ak,bg int32
var b,t,ds,al,dt,am,du,dv,dw,dx,dy,N,u,dz,an,bh int32
var O,ao,dA,ap,dB,aq,dC,dD,dE,dF,dG,P,Q,bi,ar,bj int32
var dH,as,dI,at,dJ,dK,dL,dM,dN,R,v,bk,au,bl,c,w int32
var dO,av,dP,aw,dQ,dR,dS,dT,dU,S,x,bm,ax,bn,d,y int32
var ay,dV,az,dW,dX,dY,dZ,d0,T,U,aA,bo,bp,aB,d1,aC int32
var d2,d3,d4,d5,d6,V,W,bq,aD,br,X,aE,aF,d7,aG,d8 int32
var d9,ea,eb,ec,Y,z,bs,aH,bt,ed,aI,ee,aJ,ef,eg,eh int32
var ei,ej,Z,q,aK,aL,bu,aa,aM,ek,el,aN,em,aO,en,eo int32
var ep,eq,er,ab,A,bv,aP,bw,bx,by,aQ,bz,bA,bB,bC,bD int32
var ac,aR,aS,bE,aT,es,aU,et,eu,ev,ew,ex,ad,B,bF,aV int32
var bG,bH,aW,bI,bJ,bK,bL,bM int32
var ey,bN,e,bO,bP,bQ,bR,bS,aX,ez,eA,eB,aY,bT,bU,C int64
var bV,f,bW,bX,bY,bZ,b0,aZ,b1,eC,eD,eE,eF,r,a0,b2 int64
var a1,b3,g,b4,b5,b6,b7,b8,a2,b9,eG,eH,eI,eJ,ae,ca int64
var cb,h,cc,cd,ce,cf,cg,a3,ch,eK,eL,eM,eN,D,ci,cj int64
var E,ck,i,cl,cm,cn,co,cp,a4,cq,eO,eP,eQ,eR,F,cr int64
var cs,G,ct,j,cu,cv,cw,cx,cy,a5,cz,eS,eT,eU,eV,af int64
var cA,cB,k,cC,cD,cE,cF,cG,a6,cH,eW,eX,eY,eZ,H,cI int64
var cJ,a7,cK,l,cL,cM,cN,cO,cP,a8,cQ,e0,e1,e2,e3,ag int64
var cR,cS,n,cT,cU,cV,cW,cX,a9,cY,e4,e5,e6,e7,I,cZ int64
var c0,ba,c1,o,c2,c3,c4,c5,c6,bb,c7,e8,e9,fa,fb,J int64
var c8,c9,da,bc,db,p,dc,dd,de,df,dg,bd,dh,fc,fd,fe int64
var ff,K,di,dj,dk int64
be= *_i32(a,uint32(l0)+8)
dl=int32(*_u8(a,uint32(l1)+3))
ah= *_i32(a,uint32(l0)+12)
if 0<=ah{L=ah
goto a
}
ai= *_i32(a,uint32(l0)+16)
dm= *_i32(a,uint32(l0)+24)
if uint32(ai)<uint32(dm){goto w
}
aj= *_i32(a,uint32(l0)+16)
dn= *_i32(a,uint32(l0)+20)
if uint32(aj)<uint32(dn){goto x
}
dp= *_i32(a,uint32(l0)+28)
if dp==0{goto y
}
*_i32(a,uint32(l0)+12)=0
b:dr= *_i32(a,uint32(l0)+12)
L=dr
a:s=int32(uint32(dl*be)>>8)
aY= *_i64(a,uint32(l0))
bT=base.I64_extend_i32_u(L)
bf=base.I32_wrap_i64(int64(uint64(aY)>>(uint(bT)%64)))
if uint32(s)<uint32(bf){goto z
}
C=aY
ak=s+1
A:bg=base.I32_clz(ak)^24
b=L-bg
*_i32(a,uint32(l0)+12)=b
t=ak<<(uint(bg)%32)-1
*_i32(a,uint32(l0)+8)=t
if uint32(bf)<=uint32(s){goto B
}
dH=int32(*_u8(a,uint32(l1)+6))
if 0<=b{D=C
R=b
goto c
}
as= *_i32(a,uint32(l0)+16)
dI= *_i32(a,uint32(l0)+24)
if uint32(as)<uint32(dI){goto C
}
at= *_i32(a,uint32(l0)+16)
dJ= *_i32(a,uint32(l0)+20)
if uint32(at)<uint32(dJ){goto D
}
dL= *_i32(a,uint32(l0)+28)
if dL==0{goto E
}
*_i32(a,uint32(l0)+12)=0
d:eN= *_i64(a,uint32(l0))
dN= *_i32(a,uint32(l0)+12)
D=eN
R=dN
c:v=int32(uint32(dH*t)>>8)
ci=base.I64_extend_i32_u(R)
bk=base.I32_wrap_i64(int64(uint64(D)>>(uint(ci)%64)))
if uint32(v)<uint32(bk){goto F
}
E=D
au=v+1
G:bl=base.I32_clz(au)^24
c=R-bl
*_i32(a,uint32(l0)+12)=c
w=au<<(uint(bl)%32)-1
*_i32(a,uint32(l0)+8)=w
if uint32(bk)<=uint32(v){goto H
}
ed=int32(*_u8(a,uint32(l1)+8))
if 0<=c{I=E
Z=c
goto e
}
aI= *_i32(a,uint32(l0)+16)
ee= *_i32(a,uint32(l0)+24)
if uint32(aI)<uint32(ee){goto I
}
aJ= *_i32(a,uint32(l0)+16)
ef= *_i32(a,uint32(l0)+20)
if uint32(aJ)<uint32(ef){goto J
}
eh= *_i32(a,uint32(l0)+28)
if eh==0{goto K
}
*_i32(a,uint32(l0)+12)=0
f:e7= *_i64(a,uint32(l0))
ej= *_i32(a,uint32(l0)+12)
I=e7
Z=ej
e:q=int32(uint32(ed*w)>>8)
cZ=base.I64_extend_i32_u(Z)
aK=base.I32_wrap_i64(int64(uint64(I)>>(uint(cZ)%64)))
if uint32(q)<uint32(aK){goto L
}
ba=I
aL=q+1
M:bu=base.I32_clz(aL)^24
aa=Z-bu
*_i32(a,uint32(l0)+12)=aa
aM=aL<<(uint(bu)%32)-1
*_i32(a,uint32(l0)+8)=aM
ek=base.B2i32(uint32(q)<uint32(aK))
el=int32(*_u8(a,uint32(l1+ek)+9))
if 0<=aa{J=ba
ab=aa
goto g
}
aN= *_i32(a,uint32(l0)+16)
em= *_i32(a,uint32(l0)+24)
if uint32(aN)<uint32(em){goto N
}
aO= *_i32(a,uint32(l0)+16)
en= *_i32(a,uint32(l0)+20)
if uint32(aO)<uint32(en){goto O
}
ep= *_i32(a,uint32(l0)+28)
if ep==0{goto P
}
*_i32(a,uint32(l0)+12)=0
h:fb= *_i64(a,uint32(l0))
er= *_i32(a,uint32(l0)+12)
J=fb
ab=er
g:A=int32(uint32(el*aM)>>8)
c8=base.I64_extend_i32_u(ab)
bv=base.I32_wrap_i64(int64(uint64(J)>>(uint(c8)%64)))
if uint32(A)<uint32(bv){goto Q
}
da=J
aP=A+1
R:bw=base.I32_clz(aP)^24
bx=ab-bw
*_i32(a,uint32(l0)+12)=bx
by=aP<<(uint(bw)%32)-1
*_i32(a,uint32(l0)+8)=by
aQ=0
if uint32(q)<uint32(aK){goto S
}
bz=aQ
T:bA=base.B2i32(uint32(A)<uint32(bv))|bz
bB= *_i32(a,uint32(bA<<2)+uint32(_consts[149]))
bC=int32(*_u8(a,uint32(bB)))
if bC!=0{goto U
}
bL=aQ
V:bM=int32(int64(bL)+int64(int32(8)<<(uint(bA)%32)))+3
W:return bM
w: *_i32(a,uint32(l0)+16)=ai+7
ey= *_i64(a,uint32(l0))
bN=56
e= *_i64(a,uint32(ai))
bO=65280
bP=40
bQ=16711680
bR=24
bS=4278190080
aX=8
*_i64(a,uint32(l0))=ey<<(uint(bN)%64)|int64(uint64(e<<(uint(bN)%64)|e&bO<<(uint(bP)%64)|(e&bQ<<(uint(bR)%64)|e&bS<<(uint(aX)%64))|(int64(uint64(e)>>(uint(bP)%64))&bO|(int64(uint64(e)>>(uint(aX)%64))&bS|int64(uint64(e)>>(uint(bR)%64))&bQ)))>>(uint(aX)%64))
L=ah+56
goto a
x: *_i32(a,uint32(l0)+16)=aj+1
do= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=do+8
ez=int64(*_u8(a,uint32(aj)))
eA= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=ez|eA<<8
goto b
y: *_i32(a,uint32(l0)+28)=1
eB= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eB<<8
dq= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dq+8
goto b
z:bU=aY-base.I64_extend_i32_u(s+1)<<(uint(bT)%64)
*_i64(a,uint32(l0))=bU
C=bU
ak=be-s
goto A
B:ds=int32(*_u8(a,uint32(l1)+4))
if 0<=b{r=C
N=b
goto i
}
al= *_i32(a,uint32(l0)+16)
dt= *_i32(a,uint32(l0)+24)
if uint32(al)<uint32(dt){goto X
}
am= *_i32(a,uint32(l0)+16)
du= *_i32(a,uint32(l0)+20)
if uint32(am)<uint32(du){goto Y
}
dw= *_i32(a,uint32(l0)+28)
if dw==0{goto Z
}
*_i32(a,uint32(l0)+12)=0
j:eF= *_i64(a,uint32(l0))
dy= *_i32(a,uint32(l0)+12)
r=eF
N=dy
i:u=int32(uint32(ds*t)>>8)
a0=base.I64_extend_i32_u(N)
dz=base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(a0)%64))))<=uint32(u))
if dz==0{goto aa
}
a1=r
an=u+1
ab:bh=base.I32_clz(an)^24
O=N-bh
*_i32(a,uint32(l0)+12)=O
ao=an<<(uint(bh)%32)-1
*_i32(a,uint32(l0)+8)=ao
if uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(a0)%64))))<=uint32(u){bM=2
goto W
}
dA=int32(*_u8(a,uint32(l1)+5))
if 0<=O{ae=a1
P=O
goto k
}
ap= *_i32(a,uint32(l0)+16)
dB= *_i32(a,uint32(l0)+24)
if uint32(ap)<uint32(dB){goto ac
}
aq= *_i32(a,uint32(l0)+16)
dC= *_i32(a,uint32(l0)+20)
if uint32(aq)<uint32(dC){goto ad
}
dE= *_i32(a,uint32(l0)+28)
if dE==0{goto ae
}
*_i32(a,uint32(l0)+12)=0
l:eJ= *_i64(a,uint32(l0))
dG= *_i32(a,uint32(l0)+12)
ae=eJ
P=dG
k:Q=int32(uint32(dA*ao)>>8)
ca=base.I64_extend_i32_u(P)
if uint32(Q)<uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(ca)%64)))){goto af
}
bi=3
ar=Q+1
ag:bj=base.I32_clz(ar)^24
*_i32(a,uint32(l0)+12)=P-bj
*_i32(a,uint32(l0)+8)=ar<<(uint(bj)%32)-1
return bi
X: *_i32(a,uint32(l0)+16)=al+7
bV=56
f= *_i64(a,uint32(al))
bW=65280
bX=40
bY=16711680
bZ=24
b0=4278190080
aZ=8
b1=C<<(uint(bV)%64)|int64(uint64(f<<(uint(bV)%64)|f&bW<<(uint(bX)%64)|(f&bY<<(uint(bZ)%64)|f&b0<<(uint(aZ)%64))|(int64(uint64(f)>>(uint(bX)%64))&bW|(int64(uint64(f)>>(uint(aZ)%64))&b0|int64(uint64(f)>>(uint(bZ)%64))&bY)))>>(uint(aZ)%64))
*_i64(a,uint32(l0))=b1
r=b1
N=b+56
goto i
Y: *_i32(a,uint32(l0)+16)=am+1
dv= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dv+8
eC=int64(*_u8(a,uint32(am)))
eD= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eC|eD<<8
goto j
Z: *_i32(a,uint32(l0)+28)=1
eE= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eE<<8
dx= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dx+8
goto j
aa:b2=r-base.I64_extend_i32_u(u+1)<<(uint(a0)%64)
*_i64(a,uint32(l0))=b2
a1=b2
an=t-u
goto ab
ac: *_i32(a,uint32(l0)+16)=ap+7
b3=56
g= *_i64(a,uint32(ap))
b4=65280
b5=40
b6=16711680
b7=24
b8=4278190080
a2=8
b9=a1<<(uint(b3)%64)|int64(uint64(g<<(uint(b3)%64)|g&b4<<(uint(b5)%64)|(g&b6<<(uint(b7)%64)|g&b8<<(uint(a2)%64))|(int64(uint64(g)>>(uint(b5)%64))&b4|(int64(uint64(g)>>(uint(a2)%64))&b8|int64(uint64(g)>>(uint(b7)%64))&b6)))>>(uint(a2)%64))
*_i64(a,uint32(l0))=b9
ae=b9
P=O+56
goto k
ad: *_i32(a,uint32(l0)+16)=aq+1
dD= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dD+8
eG=int64(*_u8(a,uint32(aq)))
eH= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eG|eH<<8
goto l
ae: *_i32(a,uint32(l0)+28)=1
eI= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eI<<8
dF= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dF+8
goto l
af: *_i64(a,uint32(l0))=ae-base.I64_extend_i32_u(Q+1)<<(uint(ca)%64)
bi=4
ar=ao-Q
goto ag
C: *_i32(a,uint32(l0)+16)=as+7
cb=56
h= *_i64(a,uint32(as))
cc=65280
cd=40
ce=16711680
cf=24
cg=4278190080
a3=8
ch=C<<(uint(cb)%64)|int64(uint64(h<<(uint(cb)%64)|h&cc<<(uint(cd)%64)|(h&ce<<(uint(cf)%64)|h&cg<<(uint(a3)%64))|(int64(uint64(h)>>(uint(cd)%64))&cc|(int64(uint64(h)>>(uint(a3)%64))&cg|int64(uint64(h)>>(uint(cf)%64))&ce)))>>(uint(a3)%64))
*_i64(a,uint32(l0))=ch
D=ch
R=b+56
goto c
D: *_i32(a,uint32(l0)+16)=at+1
dK= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dK+8
eK=int64(*_u8(a,uint32(at)))
eL= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eK|eL<<8
goto d
E: *_i32(a,uint32(l0)+28)=1
eM= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eM<<8
dM= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dM+8
goto d
F:cj=D-base.I64_extend_i32_u(v+1)<<(uint(ci)%64)
*_i64(a,uint32(l0))=cj
E=cj
au=t-v
goto G
H:dO=int32(*_u8(a,uint32(l1)+7))
if 0<=c{F=E
S=c
goto m
}
av= *_i32(a,uint32(l0)+16)
dP= *_i32(a,uint32(l0)+24)
if uint32(av)<uint32(dP){goto ah
}
aw= *_i32(a,uint32(l0)+16)
dQ= *_i32(a,uint32(l0)+20)
if uint32(aw)<uint32(dQ){goto ai
}
dS= *_i32(a,uint32(l0)+28)
if dS==0{goto aj
}
*_i32(a,uint32(l0)+12)=0
n:eR= *_i64(a,uint32(l0))
dU= *_i32(a,uint32(l0)+12)
F=eR
S=dU
m:x=int32(uint32(dO*w)>>8)
cr=base.I64_extend_i32_u(S)
bm=base.I32_wrap_i64(int64(uint64(F)>>(uint(cr)%64)))
if uint32(x)<uint32(bm){goto ak
}
G=F
ax=x+1
al:bn=base.I32_clz(ax)^24
d=S-bn
*_i32(a,uint32(l0)+12)=d
y=ax<<(uint(bn)%32)-1
*_i32(a,uint32(l0)+8)=y
if uint32(bm)<=uint32(x){goto am
}
if 0<=d{H=G
V=d
goto o
}
aB= *_i32(a,uint32(l0)+16)
d1= *_i32(a,uint32(l0)+24)
if uint32(aB)<uint32(d1){goto an
}
aC= *_i32(a,uint32(l0)+16)
d2= *_i32(a,uint32(l0)+20)
if uint32(aC)<uint32(d2){goto ao
}
d4= *_i32(a,uint32(l0)+28)
if d4==0{goto ap
}
*_i32(a,uint32(l0)+12)=0
p:eZ= *_i64(a,uint32(l0))
d6= *_i32(a,uint32(l0)+12)
H=eZ
V=d6
o:W=int32(uint32(y*165)>>8)
cI=base.I64_extend_i32_u(V)
if uint32(W)<uint32(base.I32_wrap_i64(int64(uint64(H)>>(uint(cI)%64)))){goto aq
}
a7=H
bq=7
aD=W+1
ar:br=base.I32_clz(aD)^24
X=V-br
*_i32(a,uint32(l0)+12)=X
aE=aD<<(uint(br)%32)-1
*_i32(a,uint32(l0)+8)=aE
if 0<=X{ag=a7
Y=X
goto q
}
aF= *_i32(a,uint32(l0)+16)
d7= *_i32(a,uint32(l0)+24)
if uint32(aF)<uint32(d7){goto as
}
aG= *_i32(a,uint32(l0)+16)
d8= *_i32(a,uint32(l0)+20)
if uint32(aG)<uint32(d8){goto at
}
ea= *_i32(a,uint32(l0)+28)
if ea==0{goto au
}
*_i32(a,uint32(l0)+12)=0
r:e3= *_i64(a,uint32(l0))
ec= *_i32(a,uint32(l0)+12)
ag=e3
Y=ec
q:z=int32(uint32(aE*145)>>8)
cR=base.I64_extend_i32_u(Y)
bs=base.I32_wrap_i64(int64(uint64(ag)>>(uint(cR)%64)))
if uint32(z)<uint32(bs){goto av
}
aH=z+1
aw:bt=base.I32_clz(aH)^24
*_i32(a,uint32(l0)+12)=Y-bt
*_i32(a,uint32(l0)+8)=aH<<(uint(bt)%32)-1
return bq+base.B2i32(uint32(z)<uint32(bs))
ah: *_i32(a,uint32(l0)+16)=av+7
ck=56
i= *_i64(a,uint32(av))
cl=65280
cm=40
cn=16711680
co=24
cp=4278190080
a4=8
cq=E<<(uint(ck)%64)|int64(uint64(i<<(uint(ck)%64)|i&cl<<(uint(cm)%64)|(i&cn<<(uint(co)%64)|i&cp<<(uint(a4)%64))|(int64(uint64(i)>>(uint(cm)%64))&cl|(int64(uint64(i)>>(uint(a4)%64))&cp|int64(uint64(i)>>(uint(co)%64))&cn)))>>(uint(a4)%64))
*_i64(a,uint32(l0))=cq
F=cq
S=c+56
goto m
ai: *_i32(a,uint32(l0)+16)=aw+1
dR= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dR+8
eO=int64(*_u8(a,uint32(aw)))
eP= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eO|eP<<8
goto n
aj: *_i32(a,uint32(l0)+28)=1
eQ= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eQ<<8
dT= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dT+8
goto n
ak:cs=F-base.I64_extend_i32_u(x+1)<<(uint(cr)%64)
*_i64(a,uint32(l0))=cs
G=cs
ax=w-x
goto al
am:if 0<=d{af=G
T=d
goto s
}
ay= *_i32(a,uint32(l0)+16)
dV= *_i32(a,uint32(l0)+24)
if uint32(ay)<uint32(dV){goto ax
}
az= *_i32(a,uint32(l0)+16)
dW= *_i32(a,uint32(l0)+20)
if uint32(az)<uint32(dW){goto ay
}
dY= *_i32(a,uint32(l0)+28)
if dY==0{goto az
}
*_i32(a,uint32(l0)+12)=0
t:eV= *_i64(a,uint32(l0))
d0= *_i32(a,uint32(l0)+12)
af=eV
T=d0
s:U=int32(uint32(y*159)>>8)
cA=base.I64_extend_i32_u(T)
if uint32(U)<uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(cA)%64)))){goto aA
}
aA=U+1
bo=5
aB:bp=base.I32_clz(aA)^24
*_i32(a,uint32(l0)+12)=T-bp
*_i32(a,uint32(l0)+8)=aA<<(uint(bp)%32)-1
return bo
ax: *_i32(a,uint32(l0)+16)=ay+7
ct=56
j= *_i64(a,uint32(ay))
cu=65280
cv=40
cw=16711680
cx=24
cy=4278190080
a5=8
cz=G<<(uint(ct)%64)|int64(uint64(j<<(uint(ct)%64)|j&cu<<(uint(cv)%64)|(j&cw<<(uint(cx)%64)|j&cy<<(uint(a5)%64))|(int64(uint64(j)>>(uint(cv)%64))&cu|(int64(uint64(j)>>(uint(a5)%64))&cy|int64(uint64(j)>>(uint(cx)%64))&cw)))>>(uint(a5)%64))
*_i64(a,uint32(l0))=cz
af=cz
T=d+56
goto s
ay: *_i32(a,uint32(l0)+16)=az+1
dX= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dX+8
eS=int64(*_u8(a,uint32(az)))
eT= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eS|eT<<8
goto t
az: *_i32(a,uint32(l0)+28)=1
eU= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eU<<8
dZ= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=dZ+8
goto t
aA: *_i64(a,uint32(l0))=af-base.I64_extend_i32_u(U+1)<<(uint(cA)%64)
aA=y-U
bo=6
goto aB
an: *_i32(a,uint32(l0)+16)=aB+7
cB=56
k= *_i64(a,uint32(aB))
cC=65280
cD=40
cE=16711680
cF=24
cG=4278190080
a6=8
cH=G<<(uint(cB)%64)|int64(uint64(k<<(uint(cB)%64)|k&cC<<(uint(cD)%64)|(k&cE<<(uint(cF)%64)|k&cG<<(uint(a6)%64))|(int64(uint64(k)>>(uint(cD)%64))&cC|(int64(uint64(k)>>(uint(a6)%64))&cG|int64(uint64(k)>>(uint(cF)%64))&cE)))>>(uint(a6)%64))
*_i64(a,uint32(l0))=cH
H=cH
V=d+56
goto o
ao: *_i32(a,uint32(l0)+16)=aC+1
d3= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=d3+8
eW=int64(*_u8(a,uint32(aC)))
eX= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eW|eX<<8
goto p
ap: *_i32(a,uint32(l0)+28)=1
eY= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=eY<<8
d5= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=d5+8
goto p
aq:cJ=H-base.I64_extend_i32_u(W+1)<<(uint(cI)%64)
*_i64(a,uint32(l0))=cJ
a7=cJ
bq=9
aD=y-W
goto ar
as: *_i32(a,uint32(l0)+16)=aF+7
cK=56
l= *_i64(a,uint32(aF))
cL=65280
cM=40
cN=16711680
cO=24
cP=4278190080
a8=8
cQ=a7<<(uint(cK)%64)|int64(uint64(l<<(uint(cK)%64)|l&cL<<(uint(cM)%64)|(l&cN<<(uint(cO)%64)|l&cP<<(uint(a8)%64))|(int64(uint64(l)>>(uint(cM)%64))&cL|(int64(uint64(l)>>(uint(a8)%64))&cP|int64(uint64(l)>>(uint(cO)%64))&cN)))>>(uint(a8)%64))
*_i64(a,uint32(l0))=cQ
ag=cQ
Y=X+56
goto q
at: *_i32(a,uint32(l0)+16)=aG+1
d9= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=d9+8
e0=int64(*_u8(a,uint32(aG)))
e1= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=e0|e1<<8
goto r
au: *_i32(a,uint32(l0)+28)=1
e2= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=e2<<8
eb= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=eb+8
goto r
av: *_i64(a,uint32(l0))=ag-base.I64_extend_i32_u(z+1)<<(uint(cR)%64)
aH=aE-z
goto aw
I: *_i32(a,uint32(l0)+16)=aI+7
cS=56
n= *_i64(a,uint32(aI))
cT=65280
cU=40
cV=16711680
cW=24
cX=4278190080
a9=8
cY=E<<(uint(cS)%64)|int64(uint64(n<<(uint(cS)%64)|n&cT<<(uint(cU)%64)|(n&cV<<(uint(cW)%64)|n&cX<<(uint(a9)%64))|(int64(uint64(n)>>(uint(cU)%64))&cT|(int64(uint64(n)>>(uint(a9)%64))&cX|int64(uint64(n)>>(uint(cW)%64))&cV)))>>(uint(a9)%64))
*_i64(a,uint32(l0))=cY
I=cY
Z=c+56
goto e
J: *_i32(a,uint32(l0)+16)=aJ+1
eg= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=eg+8
e4=int64(*_u8(a,uint32(aJ)))
e5= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=e4|e5<<8
goto f
K: *_i32(a,uint32(l0)+28)=1
e6= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=e6<<8
ei= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=ei+8
goto f
L:c0=I-base.I64_extend_i32_u(q+1)<<(uint(cZ)%64)
*_i64(a,uint32(l0))=c0
ba=c0
aL=w-q
goto M
N: *_i32(a,uint32(l0)+16)=aN+7
c1=56
o= *_i64(a,uint32(aN))
c2=65280
c3=40
c4=16711680
c5=24
c6=4278190080
bb=8
c7=ba<<(uint(c1)%64)|int64(uint64(o<<(uint(c1)%64)|o&c2<<(uint(c3)%64)|(o&c4<<(uint(c5)%64)|o&c6<<(uint(bb)%64))|(int64(uint64(o)>>(uint(c3)%64))&c2|(int64(uint64(o)>>(uint(bb)%64))&c6|int64(uint64(o)>>(uint(c5)%64))&c4)))>>(uint(bb)%64))
*_i64(a,uint32(l0))=c7
J=c7
ab=aa+56
goto g
O: *_i32(a,uint32(l0)+16)=aO+1
eo= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=eo+8
e8=int64(*_u8(a,uint32(aO)))
e9= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=e8|e9<<8
goto h
P: *_i32(a,uint32(l0)+28)=1
fa= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=fa<<8
eq= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=eq+8
goto h
Q:c9=J-base.I64_extend_i32_u(A+1)<<(uint(c8)%64)
*_i64(a,uint32(l0))=c9
da=c9
aP=aM-A
goto R
S:bz=2
goto T
U:bD=bC
bc=da
ac=bx
aR=bB+1
aS=by
bE=aQ
aC:if 0<=ac{K=bc
ad=ac
goto u
}
aT= *_i32(a,uint32(l0)+16)
es= *_i32(a,uint32(l0)+24)
if uint32(aT)<uint32(es){goto aD
}
aU= *_i32(a,uint32(l0)+16)
et= *_i32(a,uint32(l0)+20)
if uint32(aU)<uint32(et){goto aE
}
ev= *_i32(a,uint32(l0)+28)
if ev==0{goto aF
}
*_i32(a,uint32(l0)+12)=0
v:ff= *_i64(a,uint32(l0))
ex= *_i32(a,uint32(l0)+12)
K=ff
ad=ex
u:B=int32(uint32(aS*(bD&255))>>8)
di=base.I64_extend_i32_u(ad)
bF=base.I32_wrap_i64(int64(uint64(K)>>(uint(di)%64)))
if uint32(B)<uint32(bF){goto aG
}
dk=K
aV=B+1
aH:bG=base.I32_clz(aV)^24
bH=ad-bG
*_i32(a,uint32(l0)+12)=bH
aW=1
bI=aV<<(uint(bG)%32)-aW
*_i32(a,uint32(l0)+8)=bI
bJ=bE<<(uint(aW)%32)|base.B2i32(uint32(B)<uint32(bF))
bK=int32(*_u8(a,uint32(aR)))
if bK!=0{bD=bK
bc=dk
ac=bH
aR=aR+aW
aS=bI
bE=bJ
goto aC
}
bL=bJ
goto V
aD: *_i32(a,uint32(l0)+16)=aT+7
db=56
p= *_i64(a,uint32(aT))
dc=65280
dd=40
de=16711680
df=24
dg=4278190080
bd=8
dh=bc<<(uint(db)%64)|int64(uint64(p<<(uint(db)%64)|p&dc<<(uint(dd)%64)|(p&de<<(uint(df)%64)|p&dg<<(uint(bd)%64))|(int64(uint64(p)>>(uint(dd)%64))&dc|(int64(uint64(p)>>(uint(bd)%64))&dg|int64(uint64(p)>>(uint(df)%64))&de)))>>(uint(bd)%64))
*_i64(a,uint32(l0))=dh
K=dh
ad=ac+56
goto u
aE: *_i32(a,uint32(l0)+16)=aU+1
eu= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=eu+8
fc=int64(*_u8(a,uint32(aU)))
fd= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=fc|fd<<8
goto v
aF: *_i32(a,uint32(l0)+28)=1
fe= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=fe<<8
ew= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=ew+8
goto v
aG:dj=K-base.I64_extend_i32_u(B+1)<<(uint(di)%64)
*_i64(a,uint32(l0))=dj
dk=dj
aV=aS-B
goto aH
}
func Fn31036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a8,dh,di,dj,b,c,a9,D,e,dk,ba,bb,dl,bc,dm,d int32
var bd,E,dn,do,dp,dq,dr,ds,dt,du,l,dv,be,bf,dw,bg int32
var bh,dx,bi,bj,bk,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI int32
var dJ,dK,dL,dM,dN,bl,dO,dP,ad,dQ,dR,dS,bm,dT,dU,dV int32
var dW,bn,bo,dX,ae,dY,dZ,d0,d1,d2,d3,bp,af,d4,d5,d6 int32
var d7,d8,d9,ag,r,s,ah,F,G,H,I,ai,aj,ak,al,J int32
var am,an,K,ao,ap,bq,aq,ar,as,at,br,bs,ea,eb,bt,ec int32
var bu,bv,ed,au,bw,av,bx,ee,ef,t,by,aw,ax,q,eg,eh int32
var ei,ej,ek,el,em,en,u,L,eo,ep,ay,bz,bA,n,bB,v int32
var bC,bD,o,j,N,eq,az,aA,bE,aB,bF,bG,aC,O,er,aD int32
var aE,bH,aF,bI,bJ,es,et,h,i,aG,eu,ev,ew,bK,ex,ey int32
var bL,ez,eA,aH,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,aI,eL int32
var eM,eN,P,eO,bM,eP,eQ,eR,eS,eT,eU,aJ,bN,bO,eV,aK int32
var eW,eX,bP,eY,eZ,bQ,bR,e0,e1,e2,aL,e3,bS,bT,e4,e5 int32
var bU,e6,e7,e8,e9,w,fa,fb,bV,fc,aM,fd,fe,ff,fg,fh int32
var fi,aN,fj,bW,fk,fl,bX,bY,fm,fn,fo,fp,bZ,fq,fr,fs int32
var ft,fu,aO,aP,b0,k,fv,fw,fx,fy,x,aQ,b1,y,b2,b3 int32
var b4,b5,Q,b6,b7,g,b8,fz,b9,ca,fA,cb,fB,cc,fC,cd int32
var fD,ce,fE,cf,fF,cg,fG,ch,ci,cj,z,ck,fH,cl,fI,cm int32
var fJ,fK,cn,co,cp,cq,cr,fL,cs,fM,ct,A,cu,cv,cw,B int32
var C,aR,R,S,T,U,aS,aT,aU,aV,V,aW,aX,W,aY,aZ int32
var cx,a0,a1,a2,a3,cy,a4,fN,fO,fP,fQ,p,cz,a5,X,cA int32
var a6,fR,a7,fS,fT,fU,fV,f int32
var fW,fX,cB,cC,cD,cE,fY,cF,fZ,f0,f1,cG,cH,cI,cJ,f2 int64
var cK,f3,f4,cL,Y,cM,cN,cO,cP,f5,cQ,Z,cR,cS,cT,cU int64
var f6,f7,f8,f9,ga,gb,gc,gd,ge,gf,gg,cV,cW,aa,ab,ac int64
var cX,cY,cZ,c0,gh,gi,c1,c2,c3,c4,gj,gk,gl,c5,gm,c6 int64
var c7,c8,c9,gn,gp,da,gq,db,dc,dd,de,gr,gs,df,gt,gu int64
var gv,dg,gw int64
_,_=eq,er
a8=0
dh=m.G0
di=m.G4
if dh-di<65536{goto v
}
dj=m.G0
b=dj-1488
m.G0=b
c= *_i32(a,uint32(l0)+4)
a9= *_i32(a,uint32(c)+608)
D= *_i32(a,uint32(a9)+40)
e= *_i32(a,uint32(c)+760)
dk= *_i32(a,uint32(e)+1500)
if dk==65535{goto l
}
ba= *_i32(a,uint32(e)+1192)
if ba==0{goto l
}
if l2==0{goto w
}
bb=6
dl= *_i32(a,uint32(e)+1196)
if uint32(dl)<uint32(l2){f=bb
goto b
}
bc=int32(*_u16(a,uint32(ba+l2<<1)))
if bc!=0{d=bc
goto h
}
f=bb
b:m.G0=b+1488
return f
v:base.Wasm_trap_unreachable()
for{}
h:if l3&8!=0{goto d
}
bd= *_i32(a,uint32(l1)+44)
if bd== -1{goto d
}
E= *_i32(a,uint32(l1))
dn=int32(*_u16(a,uint32(E)+6))
if dn&32767!=0{goto d
}
do=int32(*_u8(a,uint32(E)+9))
if do&128!=0{goto d
}
dp= *_i32(a,uint32(E)+104)
dq= *_i32(a,uint32(E)+580)
dr= *_i32(a,uint32(dq)+76)
ds=m.T0[dr].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,c,bd,d,l3,dp,l0+76,b+708)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds!=0{goto d
}
du=int32(*_u16(a,uint32(b)+710))
l=6
*_i32(a,uint32(l0)+24)=du<<(uint(l)%32)
dv=int32(*_u16(a,uint32(b)+708))
*_i32(a,uint32(l0)+28)=dv<<(uint(l)%32)
be=int32(*_i16(a,uint32(b)+712))
*_i32(a,uint32(l0)+32)=be<<(uint(l)%32)
bf=int32(*_i16(a,uint32(b)+714))
*_i32(a,uint32(l0)+36)=bf<<(uint(l)%32)
dw=int32(*_u16(a,uint32(b)+716))
*_i32(a,uint32(l0)+40)=dw<<(uint(l)%32)
bg=int32(*_i16(a,uint32(b)+718))
*_i32(a,uint32(l0)+44)=bg<<(uint(l)%32)
bh=int32(*_i16(a,uint32(b)+720))
*_i32(a,uint32(l0)+48)=bh<<(uint(l)%32)
*_i32(a,uint32(l0)+72)=1651078259
dx=int32(*_u16(a,uint32(b)+722))
*_i32(a,uint32(l0)+52)=dx<<(uint(l)%32)
bi=l3&16
if bi!=0{goto x
}
bj=bf
y: *_i32(a,uint32(l0)+104)=bj
if bi!=0{goto z
}
bk=be
A: *_i32(a,uint32(l0)+100)=bk
dy= *_i32(a,uint32(c)+580)
dz= *_i32(a,uint32(dy)+168)
m.T0[dz].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,0,d,b+32,b+52)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB=int32(*_u16(a,uint32(b)+52))
*_i32(a,uint32(l0)+56)=dB
dC=int32(*_u8(a,uint32(c)+305))
if dC==0{goto m
}
dD=int32(*_u16(a,uint32(c)+342))
if dD==0{goto m
}
dE= *_i32(a,uint32(c)+580)
dF= *_i32(a,uint32(dE)+168)
m.T0[dF].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,1,d,b+32,b+52)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH=int32(*_u16(a,uint32(b)+52))
*_i32(a,uint32(l0)+60)=dH
c:f=0
goto b
l:dm= *_i32(a,uint32(c)+16)
if uint32(dm)<=uint32(l2){f=6
goto b
}
d=l2
goto h
w:d=0
goto h
d:if l3&16384!=0{f=6
goto b
}
if l3&17825792!=1048576{goto i
}
dN= *_i32(a,uint32(c)+932)
if dN==0{goto i
}
bl=36
dO=int32(*_u16(a,uint32(l1)+12))
if dO==0{f=bl
goto b
}
dP=int32(*_u16(a,uint32(l1)+14))
if dP==0{f=bl
goto b
}
ad= *_i32(a,uint32(c)+580)
dQ= *_i32(a,uint32(ad)+188)
dR=m.T0[dQ].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR!=0{goto i
}
fW=int64(*_i32(a,uint32(l1)+16))
fX=int64(*_i32(a,uint32(l1)+20))
*_i32(a,uint32(l0)+72)=1398163232
bm=0
dT= *_i32(a,uint32(ad)+168)
m.T0[dT].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,bm,d,b+708,b+52)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
dV= *_i32(a,uint32(ad)+168)
m.T0[dV].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,1,d,b+708,b+32)
a=m.M
dW=m.ExcPending
if dW==0{bn=int32(*_u16(a,uint32(b)+52))
*_i32(a,uint32(l0)+56)=bn
bo=int32(*_u16(a,uint32(b)+32))
*_i32(a,uint32(l0)+60)=bo
cB=fX*base.I64_extend_i32_u(bo)
cC=63
cD=32768
cE=16
fY=int64(uint64(cB+cB>>(uint(cC)%64)+cD)>>(uint(cE)%64))
*_u32(a,uint32(l0)+52)=uint32(fY)
cF=fW*base.I64_extend_i32_u(bn)
fZ=int64(uint64(cF+cF>>(uint(cC)%64)+cD)>>(uint(cE)%64))
*_u32(a,uint32(l0)+40)=uint32(fZ)
f=bm
goto b
}
a:return 0
x:bj=bh
goto y
z:bk=bg
goto A
m:dI=int32(*_u16(a,uint32(c)+388))
if dI==65535{dL=int32(*_i16(a,uint32(c)+220))
dM=int32(*_i16(a,uint32(c)+222))
*_i32(a,uint32(l0)+60)=dL-dM
goto c
}
dJ=int32(*_i16(a,uint32(c)+458))
dK=int32(*_i16(a,uint32(c)+460))
*_i32(a,uint32(l0)+60)=dJ-dK
goto c
i:dX= *_i32(a,uint32(c)+936)
if dX==0{goto f
}
ae= *_i32(a,uint32(c)+604)
if ae==0{goto f
}
dY= *_i32(a,uint32(ae)+12)
dZ=m.T0[dY].(func(*base.Module,int32,int32)int32)(m,c,d)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{goto f
}
d1= *_i32(a,uint32(ae)+16)
d2=m.T0[d1].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,l0,d,l3)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2!=0{goto f
}
bp= *_i32(a,uint32(c)+580)
af=0
*_u16(a,uint32(b)+32)=uint16(af)
*_u16(a,uint32(b)+12)=uint16(af)
d4= *_i32(a,uint32(bp)+168)
m.T0[d4].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,af,d,b+52,b+32)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6= *_i32(a,uint32(bp)+168)
m.T0[d6].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,1,d,b+52,b+12)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8=int32(*_u16(a,uint32(b)+32))
*_i32(a,uint32(l0)+56)=d8
d9=int32(*_u16(a,uint32(b)+12))
*_i32(a,uint32(l0)+60)=d9
ag=l0+108
r=b+708
s=0
if ag==s{goto n
}
if r==0{goto n
}
ah=int32(*_u16(a,uint32(ag)+2))
if ah==0{goto B
}
F= *_i32(a,uint32(ag)+4)
G= *_i32(a,uint32(F)+4)
H= *_i32(a,uint32(F))
if ah==1{goto C
}
I=F+8
ai=G
aj=H
ak=G
al=H
D:J= *_i32(a,uint32(I+4))
if ak<J{goto E
}
am=ak
F:if J<ai{goto G
}
an=ai
H:K= *_i32(a,uint32(I))
if al<K{goto I
}
ao=al
J:if K<aj{goto K
}
ap=aj
L:bq=I+8
if uint32(bq)<uint32(F+ah<<3){I=bq
ai=an
aj=ap
ak=am
al=ao
goto D
}
aq=an
ar=ap
as=am
at=ao
o: *_i32(a,uint32(r)+8)=at
*_i32(a,uint32(r))=ar
*_i32(a,uint32(r)+12)=as
*_i32(a,uint32(r)+4)=aq
n:br= *_i32(a,uint32(b)+708)
*_i32(a,uint32(l0)+32)=br
bs= *_i32(a,uint32(b)+720)
*_i32(a,uint32(l0)+36)=bs
ea= *_i32(a,uint32(b)+716)
*_i32(a,uint32(l0)+24)=ea-br
eb= *_i32(a,uint32(b)+712)
*_i32(a,uint32(l0)+28)=bs-eb
bt=int32(*_u16(a,uint32(b)+32))
if l3&1!=0{goto M
}
f0=int64(*_i32(a,uint32(l1)+20))
f1=int64(*_u16(a,uint32(b)+12))
cG=f0*f1
cH=63
cI=32768
cJ=16
f2=int64(*_i32(a,uint32(l1)+16))
cK=f2*base.I64_extend_i32_u(bt)
bu=base.I32_wrap_i64(int64(uint64(cG+cG>>(uint(cH)%64)+cI)>>(uint(cJ)%64)))
bv=base.I32_wrap_i64(int64(uint64(cK+cK>>(uint(cH)%64)+cI)>>(uint(cJ)%64)))
N: *_i32(a,uint32(l0)+52)=bu
*_i32(a,uint32(l0)+40)=bv
goto c
f:ed= *_i32(a,uint32(e)+20)
if uint32(ed)<=uint32(d){f=6
goto b
}
au=l3&1
bw=0
*_u8(a,uint32(l0)+161)=uint8(base.B2i32(au==bw))
av=base.B2i32(l3&2==bw)
*_u8(a,uint32(l0)+160)=uint8(av)
bx=65536
if au!=0{goto O
}
ee= *_i32(a,uint32(l1)+16)
ef= *_i32(a,uint32(l1)+20)
t=ee
by=ef
P: *_i32(a,uint32(l0)+168)=by
*_i32(a,uint32(l0)+164)=t
aw= *_i32(a,uint32(e)+2020)
if aw!=0{goto Q
}
f7= *_i64(a,uint32(e)+1424)
*_i64(a,uint32(b)+40)=f7
f8= *_i64(a,uint32(e)+1416)
*_i64(a,uint32(b)+32)=f8
es= *_i32(a,uint32(e)+1444)
et= *_i32(a,uint32(e)+1440)
h=es
i=et
aG=a8
p:eu= *_i32(a,uint32(D))
m.T0[eu].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,b+708,c,l1,l0,av,int32(uint32(l3)>>16)&15,19784,19785)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if l3&256!=0{goto R
}
S:bK=l3&1024
ex=int32(uint32(bK)>>10)
*_u8(a,uint32(b)+774)=uint8(ex)
ey= *_i32(a,uint32(D)+4)
bL=m.T0[ey].(func(*base.Module,int32,int32,int32)int32)(m,b+708,l1,d)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if bL!=0{f=bL
goto b
}
eA= *_i32(a,uint32(c)+128)
aH= *_i32(a,uint32(eA)+52)
if aH!=0{goto T
}
eI= *_i32(a,uint32(c)+760)
eJ=Fn31039(m,eI+1204,d,b+12,b+28)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
aI=eJ
U:if aI!=0{f=aI
goto b
}
eL= *_i32(a,uint32(a9)+24)
m.T0[eL].(func(*base.Module,int32,int32,int32))(m,b+52,b+708,0)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN= *_i32(a,uint32(b)+12)
P= *_i32(a,uint32(b)+28)
eO= *_i32(a,uint32(D)+8)
bM=m.T0[eO].(func(*base.Module,int32,int32,int32)int32)(m,b+52,eN,P)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if bM&255==164{goto V
}
aJ=bM
bN=av
bO=aG
W:Fn31038(m,c,b+12,P)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if aJ!=0{f=aJ
goto b
}
aK=0
eW= *_i32(a,uint32(c)+128)
eX= *_i32(a,uint32(eW)+52)
if eX!=0{goto X
}
bP= *_i32(a,uint32(e)+1232)
if bP==0{goto Y
}
eY= *_i32(a,uint32(e)+1236)
eZ= *_i32(a,uint32(bP+d<<2))
bQ=eY+eZ-1
bR=P
Z: *_i32(a,uint32(l0)+140)=bR
*_i32(a,uint32(l0)+136)=bQ
Y:e0= *_i32(a,uint32(b)+788)
m.T0[e0].(func(*base.Module,int32))(m,b+708)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *_i32(a,uint32(c)+128)
aL= *_i32(a,uint32(e2)+52)
if aL==0{goto q
}
e3= *_i32(a,uint32(aL))
bS= *_i32(a,uint32(e3)+8)
if bS==0{goto q
}
bT=0
*_i32(a,uint32(b)+16)=bT
e4= *_i32(a,uint32(b)+740)
*_i32(a,uint32(b)+12)=e4
f9= *_i64(a,uint32(b)+748)
*_i64(a,uint32(b)+20)=f9
e5= *_i32(a,uint32(aL)+4)
bU=m.T0[bS].(func(*base.Module,int32,int32,int32,int32)int32)(m,e5,d,bT,b+12)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+740)=e7
ga= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+748)=ga
if bU!=0{f=bU
goto b
}
q:if bK!=0{goto aa
}
fb=int32(*_u16(a,uint32(l1)+14))
if uint32(fb)<24{goto ab
}
bV=4
ac: *_i32(a,uint32(l0)+124)=bV
*_i32(a,uint32(l0)+72)=1869968492
fc=int32(*_u16(a,uint32(c)+250))
if fc!=0{goto ad
}
fi= *_i32(a,uint32(b)+1292)
aN=fi
ae: *_i32(a,uint32(l0)+56)=aN
*_i32(a,uint32(l0)+40)=aN
fj= *_i32(a,uint32(l0)+156)
bW=0
*_u8(a,uint32(fj)+8)=uint8(bW)
fk=int32(*_u8(a,uint32(c)+305))
if fk==bW{goto r
}
fl=int32(*_u16(a,uint32(c)+342))
if fl==0{goto r
}
bX=0
*_u16(a,uint32(b)+12)=uint16(bX)
*_u16(a,uint32(b)+28)=uint16(bX)
bY=1
fm= *_i32(a,uint32(c)+580)
fn= *_i32(a,uint32(fm)+168)
m.T0[fn].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,bY,d,b+12,b+28)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
fp=int32(*_i16(a,uint32(b)+12))
*_i32(a,uint32(l0)+48)=fp
bZ=int32(*_u16(a,uint32(b)+28))
*_i32(a,uint32(l0)+52)=bZ
aP=bZ
b0=bY
af:k=l0+108
*_i32(a,uint32(l0)+60)=aP
fv= *_i32(a,uint32(b)+32)
if fv!=65536{goto j
}
fw= *_i32(a,uint32(b)+44)
if fw!=65536{goto j
}
fx= *_i32(a,uint32(b)+36)
if fx!=0{goto j
}
fy= *_i32(a,uint32(b)+40)
if fy==0{b5=aP
goto ag
}
j:x=b+32
if k==0{goto g
}
if x==0{goto g
}
aQ= *_i32(a,uint32(k)+4)
if aQ==0{goto g
}
b1=int32(*_u16(a,uint32(k)+2))
if b1==0{goto g
}
gd=int64(*_i32(a,uint32(x)+12))
ge=int64(*_i32(a,uint32(x)+8))
gf=int64(*_i32(a,uint32(x)+4))
gg=int64(*_i32(a,uint32(x)))
y=aQ
ah:b2=y+4
cV=int64(*_i32(a,uint32(b2)))
cW=gd*cV
aa=63
ab=32768
ac=16
cX=int64(*_i32(a,uint32(y)))
cY=ge*cX
*_i32(a,uint32(b2))=base.I32_wrap_i64(int64(uint64(cW+cW>>(uint(aa)%64)+ab)>>(uint(ac)%64)))+base.I32_wrap_i64(int64(uint64(cY+cY>>(uint(aa)%64)+ab)>>(uint(ac)%64)))
cZ=cV*gf
c0=cX*gg
*_i32(a,uint32(y))=base.I32_wrap_i64(int64(uint64(cZ+cZ>>(uint(aa)%64)+ab)>>(uint(ac)%64)))+base.I32_wrap_i64(int64(uint64(c0+c0>>(uint(aa)%64)+ab)>>(uint(ac)%64)))
b3=y+8
if uint32(b3)<uint32(aQ+b1<<3){y=b3
goto ah
}
g:gh=int64(*_i32(a,uint32(b)+32))
gi=int64(*_i32(a,uint32(l0)+40))
c1=gh*gi
c2=63
c3=32768
c4=16
gj=int64(uint64(c1+c1>>(uint(c2)%64)+c3)>>(uint(c4)%64))
*_u32(a,uint32(l0)+40)=uint32(gj)
gk=int64(*_i32(a,uint32(b)+44))
gl=int64(*_i32(a,uint32(l0)+52))
c5=gk*gl
b4=base.I32_wrap_i64(int64(uint64(c5+c5>>(uint(c2)%64)+c3)>>(uint(c4)%64)))
*_i32(a,uint32(l0)+52)=b4
b5=b4
ag:if h|i!=0{goto ai
}
co=b5
aj:cp=0
if base.B2i32(bO==cp)&au==cp{goto ak
}
al:B=b+12
C=0
if k==C{goto s
}
if B==0{goto s
}
aR=int32(*_u16(a,uint32(k)+2))
if aR==0{goto am
}
R= *_i32(a,uint32(k)+4)
S= *_i32(a,uint32(R)+4)
T= *_i32(a,uint32(R))
if aR==1{goto an
}
U=R+8
aS=S
aT=T
aU=S
aV=T
ao:V= *_i32(a,uint32(U+4))
if aU<V{goto ap
}
aW=aU
aq:if V<aS{goto ar
}
aX=aS
as:W= *_i32(a,uint32(U))
if aV<W{goto at
}
aY=aV
au:if W<aT{goto av
}
aZ=aT
aw:cx=U+8
if uint32(cx)<uint32(R+aR<<3){U=cx
aS=aX
aT=aZ
aU=aW
aV=aY
goto ao
}
a0=aX
a1=aZ
a2=aW
a3=aY
t: *_i32(a,uint32(B)+8)=a3
*_i32(a,uint32(B))=a1
*_i32(a,uint32(B)+12)=a2
*_i32(a,uint32(B)+4)=a0
s:cy= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+36)=cy
a4= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+32)=a4
fN= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+24)=fN-a4
fO= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+28)=cy-fO
if b0!=0{goto ax
}
if l3&16==0{goto c
}
p=l0+24
cz= *_i32(a,uint32(l0)+52)
a5= *_i32(a,uint32(p)+4)
X= *_i32(a,uint32(p)+12)
if X<a5{goto ay
}
cA=X
az:if X<0{goto aA
}
a6=a5-X
aB:if cz==0{goto aC
}
a7=cz
aD: *_i32(a,uint32(p)+28)=a7
fS=base.I32_div_s(a7-a6,int32(2))
*_i32(a,uint32(p)+24)=fS
fT= *_i32(a,uint32(p)+8)
fU= *_i32(a,uint32(p)+16)
fV=base.I32_div_s(fU,int32(-2))
*_i32(a,uint32(p)+20)=fT+fV
goto c
B:aq=s
ar=s
as=s
at=s
goto o
C:aq=G
ar=H
as=G
at=H
goto o
E:am=J
goto F
G:an=J
goto H
I:ao=K
goto J
K:ap=K
goto L
M:ec=int32(*_u16(a,uint32(b)+12))
bu=ec
bv=bt
goto N
O:t=bx
by=bx
goto P
Q:ax=0
q= *_i32(a,uint32(e)+3056)
if q==ax{n=ax
goto e
}
eg=int32(*_u8(a,uint32(e)+3048))
switch eg{case 0:goto aE
default:n=ax
case 3:goto aF
}
e:if uint32(n&255)<uint32(aw){goto aG
}
bB=aw-1
aH:v= *_i32(a,uint32(e+bB&255<<2)+2024)
f3= *_i64(a,uint32(v)+44)
*_i64(a,uint32(b)+32)=f3
f4= *_i64(a,uint32(v)+52)
*_i64(a,uint32(b)+40)=f4
bC= *_i32(a,uint32(v)+72)
bD= *_i32(a,uint32(v)+68)
o= *_i32(a,uint32(e)+1436)
j= *_i32(a,uint32(v)+64)
if o==j{h=bC
i=bD
aG=a8
goto p
}
N=0
cL=base.I64_extend_i32_s(j)
eq=base.B2i32(j<N)
if j<N{goto aI
}
Y=cL
aJ:if Y==0{goto aK
}
cM=base.I64_extend_i32_s(o)
if o<0{goto aL
}
cN=cM
aM:cO=base.I64_extend_i32_s(t)
if t<0{goto aN
}
cP=cO
aO:f5=base.I64_div_u_s(cN*cP+int64(uint64(Y)>>1),Y)
az=base.I32_wrap_i64(f5)
aP:aA=0
bE=t>>31|1
if o<aA{goto aQ
}
aB=bE
aR:if j<N{goto aS
}
bF=aB
aT:if bF<0{goto aU
}
bG=az
aV: *_i32(a,uint32(l0)+164)=bG
aC= *_i32(a,uint32(l0)+168)
O=0
cQ=base.I64_extend_i32_s(j)
er=base.B2i32(j<O)
if j<O{goto aW
}
Z=cQ
aX:if Z==0{goto aY
}
cR=base.I64_extend_i32_s(o)
if o<0{goto aZ
}
cS=cR
a0:cT=base.I64_extend_i32_s(aC)
if aC<0{goto a1
}
cU=cT
a2:f6=base.I64_div_u_s(cS*cU+int64(uint64(Z)>>1),Z)
aD=base.I32_wrap_i64(f6)
a3:aE=0
bH=aC>>31|1
if o<aE{goto a4
}
aF=bH
a5:if j<O{goto a6
}
bI=aF
a7:if bI<0{goto a8
}
bJ=aD
a9: *_i32(a,uint32(l0)+168)=bJ
h=bC
i=bD
aG=1
goto p
aF:ei= *_i32(a,uint32(e)+3068)
ej= *_i32(a,uint32(e)+3064)
if uint32(d-ej)<uint32(ei){goto ba
}
el= *_i32(a,uint32(e)+3060)
em=int32(*_u8(a,uint32(q)+1))
en=int32(*_u8(a,uint32(q)))
u=q+2
L=em|en<<8
bb:if uint32(L)<=uint32(d){goto bc
}
bd:n=0
goto e
aE:eh=int32(*_u8(a,uint32(d+q)))
n=eh
goto e
ba:ek=int32(*_u8(a,uint32(e)+3072))
n=ek
goto e
bc:eo=int32(*_u8(a,uint32(u+2)))
ep=int32(*_u8(a,uint32(u+1)))
ay=eo|ep<<8
if uint32(d)<uint32(ay){goto be
}
bA=u+3
if uint32(bA)<uint32(q+el){u=bA
L=ay
goto bb
}
goto bd
be:bz=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(e)+3072)=uint8(bz)
*_i32(a,uint32(e)+3068)=ay-L
*_i32(a,uint32(e)+3064)=L
n=bz
goto e
aG:bB=n
goto aH
aI:Y=0-cL
goto aJ
aK:az=2147483647
goto aP
aL:cN=0-cM
goto aM
aN:cP=0-cO
goto aO
aQ:aB=aA-bE
goto aR
aS:bF=aA-aB
goto aT
aU:bG=N-az
goto aV
aW:Z=0-cQ
goto aX
aY:aD=2147483647
goto a3
aZ:cS=0-cR
goto a0
a1:cU=0-cT
goto a2
a4:aF=aE-bH
goto a5
a6:bI=aE-aF
goto a7
a8:bJ=O-aD
goto a9
R:ew=1
*_u8(a,uint32(b)+1301)=uint8(ew)
goto S
T:eB= *_i32(a,uint32(aH)+4)
eC= *_i32(a,uint32(aH))
eD= *_i32(a,uint32(eC))
eE=m.T0[eD].(func(*base.Module,int32,int32,int32)int32)(m,eB,d,b+52)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+12)=eG
eH= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+28)=eH
aI=eE
goto U
V:eQ=0
*_u8(a,uint32(l0)+160)=uint8(eQ)
eR= *_i32(a,uint32(b)+12)
eS= *_i32(a,uint32(D)+8)
eT=m.T0[eS].(func(*base.Module,int32,int32,int32)int32)(m,b+52,eR,P)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
aJ=eT
bN=0
bO=1
goto W
X:bQ=aK
bR=aK
goto Z
aa:e8= *_i32(a,uint32(b)+740)
*_i32(a,uint32(l0)+32)=e8
e9= *_i32(a,uint32(b)+1292)
*_i32(a,uint32(l0)+40)=e9
w= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(w)+28)=i
*_i32(a,uint32(w)+32)=h
gb= *_i64(a,uint32(b)+40)
fa=1
*_u8(a,uint32(w)+8)=uint8(fa)
*_i64(a,uint32(w)+20)=gb
gc= *_i64(a,uint32(b)+32)
*_i64(a,uint32(w)+12)=gc
goto c
ab:bV=260
goto ac
ad:aM=0
*_u16(a,uint32(b)+12)=uint16(aM)
*_u16(a,uint32(b)+28)=uint16(aM)
fd= *_i32(a,uint32(c)+580)
fe= *_i32(a,uint32(fd)+168)
m.T0[fe].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,aM,d,b+12,b+28)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg=int32(*_i16(a,uint32(b)+12))
*_i32(a,uint32(l0)+32)=fg
fh=int32(*_u16(a,uint32(b)+28))
aN=fh
goto ae
r:fq=int32(*_u16(a,uint32(c)+388))
if fq!=65535{goto bf
}
ft=int32(*_i16(a,uint32(c)+220))
fu=int32(*_i16(a,uint32(c)+222))
aO=ft-fu
bg: *_i32(a,uint32(l0)+52)=aO
aP=aO
b0=aK
goto af
bf:fr=int32(*_i16(a,uint32(c)+458))
fs=int32(*_i16(a,uint32(c)+460))
aO=fr-fs
goto bg
ai:if k==0{goto k
}
Q=int32(*_u16(a,uint32(k)+2))
if Q==0{goto k
}
b6=Q&3
b7= *_i32(a,uint32(k)+4)
if 4<=uint32(Q){goto bh
}
cj=b7
bi:z=cj
ck=0
bj:fH= *_i32(a,uint32(z))
*_i32(a,uint32(z))=fH+i
cl=z+4
fI= *_i32(a,uint32(cl))
*_i32(a,uint32(cl))=fI+h
cm=ck+1
if cm&65535!=b6{z=z+8
ck=cm
goto bj
}
k:fJ= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=fJ+i
fK= *_i32(a,uint32(l0)+52)
cn=fK+h
*_i32(a,uint32(l0)+52)=cn
co=cn
goto aj
bh:g=b7
b8=0
bk:fz= *_i32(a,uint32(g))
*_i32(a,uint32(g))=fz+i
b9=4
ca=g+b9
fA= *_i32(a,uint32(ca))
*_i32(a,uint32(ca))=fA+h
cb=g+8
fB= *_i32(a,uint32(cb))
*_i32(a,uint32(cb))=fB+i
cc=g+12
fC= *_i32(a,uint32(cc))
*_i32(a,uint32(cc))=fC+h
cd=g+16
fD= *_i32(a,uint32(cd))
*_i32(a,uint32(cd))=fD+i
ce=g+20
fE= *_i32(a,uint32(ce))
*_i32(a,uint32(ce))=fE+h
cf=g+24
fF= *_i32(a,uint32(cf))
*_i32(a,uint32(cf))=fF+i
cg=g+28
fG= *_i32(a,uint32(cg))
*_i32(a,uint32(cg))=fG+h
ch=g+32
ci=b8+b9
if ci&65535!=Q&65532{g=ch
b8=ci
goto bk
}
if b6==0{goto k
}
cj=ch
goto bi
ak:cq= *_i32(a,uint32(l0)+168)
cr= *_i32(a,uint32(l0)+164)
fL= *_i32(a,uint32(b)+776)
if bN&base.B2i32(fL!=0)!=0{goto u
}
cs=int32(*_u16(a,uint32(l0)+110))
if cs==0{goto u
}
fM= *_i32(a,uint32(l0)+112)
ct=cs+1
A=fM
bl:gm=int64(*_i32(a,uint32(A)))
c6=gm*base.I64_extend_i32_s(cr)
c7=63
c8=32768
c9=16
gn=int64(uint64(c6+c6>>(uint(c7)%64)+c8)>>(uint(c9)%64))
*_u32(a,uint32(A))=uint32(gn)
cu=A+4
gp=int64(*_i32(a,uint32(cu)))
da=gp*base.I64_extend_i32_s(cq)
gq=int64(uint64(da+da>>(uint(c7)%64)+c8)>>(uint(c9)%64))
*_u32(a,uint32(cu))=uint32(gq)
cv=1
cw=ct-cv
if uint32(cv)<uint32(cw){ct=cw
A=A+8
goto bl
}
u:db=base.I64_extend_i32_s(cq)*base.I64_extend_i32_s(co)
dc=63
dd=32768
de=16
gr=int64(uint64(db+db>>(uint(dc)%64)+dd)>>(uint(de)%64))
*_u32(a,uint32(l0)+52)=uint32(gr)
gs=int64(*_i32(a,uint32(l0)+40))
df=gs*base.I64_extend_i32_s(cr)
gt=int64(uint64(df+df>>(uint(dc)%64)+dd)>>(uint(de)%64))
*_u32(a,uint32(l0)+40)=uint32(gt)
goto al
am:a0=C
a1=C
a2=C
a3=C
goto t
an:a0=S
a1=T
a2=S
a3=T
goto t
ap:aW=V
goto aq
ar:aX=V
goto as
at:aY=W
goto au
av:aZ=W
goto aw
ax:fP= *_i32(a,uint32(l0)+40)
fQ=base.I32_div_s(fP,int32(-2))
*_i32(a,uint32(l0)+44)=fQ+a4
gu=int64(*_i32(a,uint32(l0)+168))
gv=int64(*_i32(a,uint32(l0)+48))
dg=gu*gv
gw=int64(uint64(dg+dg>>63+32768)>>16)
*_u32(a,uint32(l0)+48)=uint32(gw)
goto c
ay:cA=a5
goto az
aA:a6=cA
goto aB
aC:fR=base.I32_div_s(a6*12,int32(10))
a7=fR
goto aD
}
func Fn36067(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aD,cg,ch,ci,b,cj,aE,aF,aG,s,aH,aI,aJ,h,aK,I int32
var J,j,f,K,t,ck,cl,cm,aL,cn,co,aM,aN,aO,cp,aP int32
var aQ,aR,L,N,O,aS,cq,cr,aT,aU,aV,aW,u,P,Q,cs int32
var aX,R,ct,aY,S,T,U,aZ,cu,cv,a0,a1,a2,a3,v,V int32
var W,cw,a4,X,cx,a5,Y,Z,aa,a6,cy,cz,a7,a8,a9,ab int32
var ac,ad,ba,cA,cB,w,cC,i,bb,bc,bd,be,k,cD,ae,bf int32
var af,bg,bh,bi,ag,bj,bk,bl,cE,cF,cG,bm,bn,bo,cH,cI int32
var cJ,bp,cK,cL,cM,cN,x,cO,bq,br,bs,bt,y,z,bu,bv int32
var bw,l,cP,ah,bx,ai,by,bz,bA,aj,bB,bC,ak,bD,cQ,cR int32
var cS,bE,bF,cT,bG,al,am,bH,bI,an,cU,bJ,cV,bK,bL,ao int32
var ap,bM,bN,aq,cW,bO,cX,bP,bQ,ar,as,cY,A,cZ,bR,c0 int32
var c1,c2,bS,c3,c4,at,bT,bU,au,av,n,bV,bW,c5,B,c6 int32
var bX,c7,c8,c9,C,da,bY,db,bZ,dc,dd,aw,b0,b1,ax,ay int32
var o,b2,b3,de,D,df,b4,dg,dh,di,E,dj,b5,dk,b6,az int32
var dl,dm,e,F,g,b7,dn,do,dp,dq,dr,ds,b8,b9,ca,dt int32
var cb,cc,cd,p,du,G,H,aA,dv,aB,dw,dx,ce,dy,q,c int32
var d,r,cf,aC,dz,dA,dB,dC,dD int32
aD=0
cg=m.G0
ch=m.G4
if cg-ch<65536{goto l
}
ci=m.G0
b=ci-32
m.G0=b
if l0!=0{goto m
}
Fn37790(m,9260470,9132107,511,8863916)
a=m.M
dz=m.ExcPending
if dz!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
l:base.Wasm_trap_unreachable()
for{}
n:Fn37790(m,9560245,9132107,378,8506197)
a=m.M
dD=m.ExcPending
if dD!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
o:Fn37790(m,9560245,9132107,378,8506197)
a=m.M
dC=m.ExcPending
if dC!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
p:Fn37790(m,9560245,9132107,513,8863916)
a=m.M
dB=m.ExcPending
if dB!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
q:Fn37790(m,9260377,9132107,512,8863916)
a=m.M
dA=m.ExcPending
if dA!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
m:if l1==0{goto q
}
cj=int32(*_u16(a,uint32(l0)))
if cj!=2{goto p
}
*_i32(a,uint32(b)+16)=l2
aE=int32(*_u8(a,uint32(l1)))
if aE==0{aC=aD
goto g
}
aF=24
aG=l0+aF
s=l0+32
aH=b+aF
aI=b+25
aJ=b+26
h=b+28
aK=b+27
I=l1
J=aE
j=aD
r:f= -1
K=0
switch J&255-33{case 0:goto s
default:case 33,55:goto t
case 45:c=f
d=K
goto a
case 46:goto u
case 53:goto v
case 54:goto w
case 58:goto x
case 60,92:goto y
case 65:goto z
case 68:goto A
case 72:goto B
case 77:goto C
case 78:goto D
case 82:goto E
case 83:goto F
case 85:goto G
case 90:goto H
}
ce= *_i32(a,uint32(l0)+4)
if ce==0{q=f
goto c
}
*_i32(a,uint32(b))=base.I32_extend8_s(J)
Fn36079(m,-1,ce,9773557,b)
a=m.M
dy=m.ExcPending
if dy!=0{goto b
}
q=f
c:c=q
d= -1
a: *_i32(a,uint32(l0)+8)=c
r=d
I:cf=int32(*_u8(a,uint32(I)+1))
if cf==0{aC=r
goto g
}
if r!= -1{I=I+1
J=cf
j=r
goto r
}
aC=r
g:m.G0=b+32
return aC
y:if l0!=0{goto J
}
Fn37790(m,9260470,9132107,442,8506180)
a=m.M
dw=m.ExcPending
if dw!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
x:db=int32(*_u16(a,uint32(l0)))
if db!=2{goto n
}
bZ= *_i32(a,uint32(l0)+8)
dc= *_i32(a,uint32(s))
if dc!=0{goto K
}
aw=aG
b0=K
L:if bZ== -1{goto M
}
b1=bZ
N: *_i32(a,uint32(b)+28)=b0
ax=0
ay=b1
O: *_u8(a,uint32(ax+b+26))=uint8(ay)
o=ax-1
b2=int32(uint32(ay)>>8)
if b2!=0{ax=o
ay=b2
goto O
}
b3=b+27
de=0-o
*_u8(a,uint32(b3))=uint8(de)
D=5-o
df= *_i32(a,uint32(l0)+28)
b4= *_i32(a,uint32(aw))
if uint32(df-b4)<uint32(D){goto P
}
E=b4
Q:if D!=0{goto R
}
S: *_i32(a,uint32(l0)+32)=E-o+5
dj= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=E-dj-o
b5=0
T:c= -1
d=b5
goto a
H:c2=int32(*_u16(a,uint32(l0)))
if c2!=2{goto o
}
bS= *_i32(a,uint32(l0)+8)
c3= *_i32(a,uint32(s))
if c3!=0{goto U
}
at=aG
bT=K
V:if bS== -1{goto W
}
bU=bS
X: *_i32(a,uint32(b)+28)=bT
au=0
av=bU
Y: *_u8(a,uint32(au+b+26))=uint8(av)
n=au-1
bV=int32(uint32(av)>>8)
if bV!=0{au=n
av=bV
goto Y
}
bW=b+27
c5=0-n
*_u8(a,uint32(bW))=uint8(c5)
B=5-n
c6= *_i32(a,uint32(l0)+28)
bX= *_i32(a,uint32(at))
if uint32(c6-bX)<uint32(B){goto Z
}
C=bX
aa:if B!=0{goto ab
}
ac: *_i32(a,uint32(l0)+32)=C-n+5
da= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=C-da-n
bY=0
ad:c= -1
d=bY
goto a
ae:as= -1
cY= *_i32(a,uint32(ar)+4)
if cY==0{c=as
d=j
goto a
}
A=ar
af:cZ= *_i32(a,uint32(l0)+8)
bR=Fn36065(m,l0,A,cZ)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
if bR== -1{q=as
goto c
}
c1= *_i32(a,uint32(A+12))
if c1!=0{A=A+8
goto af
}
c=as
d=bR
goto a
d:c= -1
d=j
goto a
w:bQ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bQ+4
ar= *_i32(a,uint32(bQ))
if ar!=0{goto ae
}
goto d
v:bL= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bL+4
ao= *_i32(a,uint32(bL))
if ao==0{goto d
}
ap= -1
bM= *_i32(a,uint32(ao))
if bM==0{c=ap
d=j
goto a
}
bN=bM
aq=ao+4
ag:cW= *_i32(a,uint32(l0)+8)
bO=Fn36065(m,l0,bN,cW)
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
if bO== -1{q=ap
goto c
}
bP= *_i32(a,uint32(aq))
if bP!=0{bN=bP
aq=aq+4
goto ag
}
c=ap
d=bO
goto a
G:bG= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bG+4
al= *_i32(a,uint32(bG))
if al==0{goto d
}
am= -1
bH= *_i32(a,uint32(al))
if bH==0{c=am
d=j
goto a
}
bI=bH
an=al+4
ah:cU= *_i32(a,uint32(l0)+8)
bJ=Fn36066(m,l0,bI,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto b
}
if bJ== -1{q=am
goto c
}
bK= *_i32(a,uint32(an))
if bK!=0{bI=bK
an=an+4
goto ah
}
c=am
d=bJ
goto a
F:bF= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bF+4
cT= *_i32(a,uint32(bF))
c=cT
d=j
goto a
t:x= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=x+4
cO= *_i32(a,uint32(x))
*_i32(a,uint32(b)+16)=x+8
bq= *_i32(a,uint32(l0)+8)
br=0
bs= *_i32(a,uint32(x)+4)
bt=(br-bs)&7
*_u8(a,uint32(b)+29)=uint8(bt)
y=int32(uint32(bs)>>3)+base.B2i32(bt!=br)
z=y+1
*_u8(a,uint32(b)+28)=uint8(z)
if 127<=uint32(y){goto ai
}
ah=h
aj:if bq== -1{goto ak
}
bx=bq
al:ai=bx
by=ah
bz=b+30-ah
am:bA=1
aj=by-bA
*_u8(a,uint32(aj))=uint8(ai)
bB=bz+bA
bC=int32(uint32(ai)>>8)
if bC!=0{ai=bC
by=aj
bz=bB
goto am
}
ak= -1
bD=Fn36068(m,l0,aj,bB)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
if bD<0{c=ak
d=ak
goto a
}
cR=Fn36068(m,l0,cO,y)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
if cR<0{goto an
}
bE=bD+y
ao:c=ak
d=bE
goto a
E:bp= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bp+4
cK= *_i32(a,uint32(bp))
cL= *_i32(a,uint32(l0)+8)
cM=Fn36066(m,l0,cK,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
c= -1
d=cM
goto a
u:bn= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bn+4
bo= *_i32(a,uint32(bn))
if bo==0{c=f
d=j
goto a
}
cH= *_i32(a,uint32(l0)+8)
cI=Fn36065(m,l0,bo,cH)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
c=f
d=cI
goto a
D:w= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=w+4
cC= *_i32(a,uint32(w))
*_i32(a,uint32(b)+16)=w+8
i= *_i32(a,uint32(w)+4)
if 2147483638<uint32(i){c=f
d= -1
goto a
}
bb= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(b)+28)=uint8(i)
if 128<=uint32(i){goto ap
}
ae=h
aq:if bb== -1{goto ar
}
bf=bb
as:af=bf
bg=ae
bh=b+29-ae
at:bi=1
ag=bg-bi
*_u8(a,uint32(ag))=uint8(af)
bj=bh+bi
bk=int32(uint32(af)>>8)
if bk!=0{af=bk
bg=ag
bh=bj
goto at
}
bl=Fn36068(m,l0,ag,bj)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
if bl<0{c=f
d= -1
goto a
}
cF=Fn36068(m,l0,cC,i)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
if cF<0{goto au
}
bm=bl+i
av:c=f
d=bm
goto a
C:a7= *_i32(a,uint32(l0)+8)
a8=0
*_u8(a,uint32(b)+24)=uint8(a8)
if a7== -1{goto aw
}
a9=a7
ax:ab=a8
ac=a9
ay: *_u8(a,uint32(ab+b+23))=uint8(ac)
ad=ab-1
ba=int32(uint32(ac)>>8)
if ba!=0{ab=ad
ac=ba
goto ay
}
cA=Fn36068(m,l0,ad+b+24,1-ad)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
c= -1
d=cA
goto a
A:a0= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=a0+4
a1= *_i32(a,uint32(a0))
a2=a1>>31
a3= *_i32(a,uint32(l0)+8)
v=a1^a2
V=0
W= -1
az:cw=v^a2&255
*_u8(a,uint32(V+h))=uint8(cw)
a4=1
X=V-a4
if 127<uint32(v){v=int32(uint32(v)>>8)
V=X
W=W-a4
goto az
}
cx=0-X
*_u8(a,uint32(X+h))=uint8(cx)
if a3== -1{goto aA
}
a5=a3
aB:Y=W
Z=a5
aC: *_u8(a,uint32(Y+b+27))=uint8(Z)
aa=Y-1
a6=int32(uint32(Z)>>8)
if a6!=0{Y=aa
Z=a6
goto aC
}
cy=Fn36068(m,l0,aa+b+28,1-aa)
a=m.M
cz=m.ExcPending
if cz!=0{goto b
}
c= -1
d=cy
goto a
B:aT= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aT+4
aU= *_i32(a,uint32(aT))
aV=aU>>31
aW= *_i32(a,uint32(l0)+8)
u=aU^aV
P=0
Q= -1
aD:cs=u^aV&255
*_u8(a,uint32(P+h))=uint8(cs)
aX=1
R=P-aX
if 127<uint32(u){u=int32(uint32(u)>>8)
P=R
Q=Q-aX
goto aD
}
ct=0-R
*_u8(a,uint32(R+h))=uint8(ct)
if aW== -1{goto aE
}
aY=aW
aF:S=Q
T=aY
aG: *_u8(a,uint32(S+b+27))=uint8(T)
U=S-1
aZ=int32(uint32(T)>>8)
if aZ!=0{S=U
T=aZ
goto aG
}
cu=Fn36068(m,l0,U+b+28,1-U)
a=m.M
cv=m.ExcPending
if cv!=0{goto b
}
c= -1
d=cu
goto a
z:aM= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aM+4
aN=0
aO= *_i32(a,uint32(l0)+8)
cp= *_i32(a,uint32(aM))
if cp!=0{goto aH
}
aP=aN
aI: *_u8(a,uint32(b)+25)=uint8(aP)
aQ=1
*_u8(a,uint32(b)+24)=uint8(aQ)
if aO== -1{goto aJ
}
aR=aO
aK:L=aN
N=aR
aL: *_u8(a,uint32(L+b+23))=uint8(N)
O=L-1
aS=int32(uint32(N)>>8)
if aS!=0{L=O
N=aS
goto aL
}
cq=Fn36068(m,l0,O+b+24,2-O)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
c= -1
d=cq
goto a
s: *_i32(a,uint32(l0)+16)=0
t= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=t+4
ck= *_i32(a,uint32(t))
*_i32(a,uint32(b)+16)=t+8
cl= *_i32(a,uint32(t)+4)
cm= *_i32(a,uint32(ck))
aL=m.T0[cm].(func(*base.Module,int32,int32)int32)(m,l0,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
co= *_i32(a,uint32(l0)+16)
if co==0{c= -1
d=aL
goto a
}
r=aL
goto I
b:return 0
aH:aP= -1
goto aI
aJ:aR=aQ
goto aK
aE:aY=2
goto aF
aA:a5=10
goto aB
aw:a9=5
goto ax
ap:bc=int32(uint32(i)>>8)
if bc==0{k=aK
goto e
}
*_u8(a,uint32(b)+27)=uint8(bc)
bd=int32(uint32(i)>>16)
if bd==0{k=aJ
goto e
}
*_u8(a,uint32(b)+26)=uint8(bd)
be=int32(uint32(i)>>24)
if be==0{k=aI
goto e
}
*_u8(a,uint32(b)+25)=uint8(be)
k=aH
e:cD=h-k^128
*_u8(a,uint32(k))=uint8(cD)
ae=k
goto aq
ar:bf=4
goto as
au:bm= -1
goto av
ai:bu=int32(uint32(z)>>8)
if bu==0{l=aK
goto f
}
*_u8(a,uint32(b)+27)=uint8(bu)
bv=int32(uint32(z)>>16)
if bv==0{l=aJ
goto f
}
*_u8(a,uint32(b)+26)=uint8(bv)
bw=int32(uint32(z)>>24)
if bw==0{l=aI
goto f
}
*_u8(a,uint32(b)+25)=uint8(bw)
l=aH
f:cP=h-l^128
*_u8(a,uint32(l))=uint8(cP)
ah=l
goto aj
ak:bx=3
goto al
an:bE= -1
goto ao
U:c4= *_i32(a,uint32(l0)+12)
at=s
bT=c4
goto V
W:bU=48
goto X
Z:c7=Fn36069(m,l0,B)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
if c7!=0{bY= -1
goto ad
}
c9= *_i32(a,uint32(at))
C=c9
goto aa
ab:base.MemoryCopy(m,C,n+bW,B)
goto ac
K:dd= *_i32(a,uint32(l0)+12)
aw=s
b0=dd
goto L
M:b1=49
goto N
P:dg=Fn36069(m,l0,D)
a=m.M
dh=m.ExcPending
if dh!=0{goto b
}
if dg!=0{b5= -1
goto T
}
di= *_i32(a,uint32(aw))
E=di
goto Q
R:base.MemoryCopy(m,E,o+b3,D)
goto S
aM:c=f
d=aB
goto a
aN:Fn37790(m,9560245,9132107,443,8506180)
a=m.M
dx=m.ExcPending
if dx!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
J:dk=int32(*_u16(a,uint32(l0)))
if dk!=2{goto aN
}
b6= -1
az= *_i32(a,uint32(l0)+32)
if az==0{aB=b6
goto h
}
dl= *_i32(a,uint32(l0)+20)
dm= *_i32(a,uint32(l0)+12)
e=dl+dm
F=az-e
if 2147483643<uint32(F){aB=b6
goto h
}
g=F-5
b7= *_i32(a,uint32(e)+1)
dn=int32(*_u8(a,uint32(e)))
do=int32(*_u8(a,uint32(l0)+2))
if do&1==0{goto aO
}
*_u8(a,uint32(e)+4)=uint8(g)
b8=e+4
if uint32(g)<128{goto aP
}
b9=int32(uint32(g)>>8)
if b9==0{goto aQ
}
*_u8(a,uint32(e)+3)=uint8(b9)
cb=int32(uint32(g)>>16)
if cb==0{p=e+2
goto i
}
*_u8(a,uint32(e)+2)=uint8(cb)
cc=e+1
cd=int32(uint32(g)>>24)
if cd==0{p=cc
goto i
}
*_u8(a,uint32(cc))=uint8(cd)
p=e
i:du=b8-p^128
*_u8(a,uint32(p))=uint8(du)
if e==p{aA=F
goto j
}
G=p
k:H=az-G
if H!=0{goto aR
}
aS: *_i32(a,uint32(l0)+32)=e+H
aA=H
j: *_i32(a,uint32(l0)+12)=b7
if b7==0{goto aT
}
aU:aB=aA+dn
h:goto aM
aO: *_u8(a,uint32(e)+4)=uint8(g)
dp=132
*_u8(a,uint32(e))=uint8(dp)
dq=int32(uint32(g)>>8)
*_u8(a,uint32(e)+3)=uint8(dq)
dr=int32(uint32(g)>>16)
*_u8(a,uint32(e)+2)=uint8(dr)
ds=int32(uint32(g)>>24)
*_u8(a,uint32(e)+1)=uint8(ds)
aA=F
goto j
aP:G=b8
goto k
aQ:ca=e+3
dt=129
*_u8(a,uint32(ca))=uint8(dt)
G=ca
goto k
aR:base.MemoryCopy(m,e,G,H)
goto aS
aT:dv= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=0
*_i32(a,uint32(l0)+24)=dv
goto aU
}
func Fn36183(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aE,bX,bY,bZ,b,d,e,aF,aG,aH,b0,b1,V,b2,W,b3 int32
var z,X,Y,aI,aJ,aK,A,Z,aa,aL,aM,aN,b4,aO,B,b5 int32
var aP,b6,b7,aQ,n,ab,ac,h,i,b8,ad,b9,C,aR,ca,D int32
var r,s,cb,ae,aS,cc,cd,aT,ce,cf,af,cg,ch,ci,cj,ck int32
var aU,aV,cl,aW,cm,aX,cn,E,co,aY,cp,cq,aZ,a0,cr,cs int32
var ct,a1,cu,F,ag,ah,a2,a3,a4,G,ai,aj,a5,a6,a7,cv int32
var a8,cw,cx,cy,cz,a9,cA,cB,cC,cD,ba,cE,bb,cF,cG,bc int32
var bd,ak,be,al,bf,am,H,bg,I,g,j,cH,an,cI,bh,J int32
var bi,cJ,K,t,L,bj,bk,cK,bl,bm,ao,N,cL,cM,bn,ap int32
var bo,O,aq,P,o,cN,k,ar,bp,u,p,cO,as,cP,cQ,cR int32
var cS,cT,bq,cU,br,bs,bt,cV,bu,at,bv,bw,bx,cW,by,bz int32
var cX,cY,cZ,c0,c1,c2,c3,c4,c5,Q,au,bA,c6,bB,c7,c8 int32
var c9,l,q,R,da,bC,bD,db,bE,av,bF,dc,v,dd,de,df int32
var aw,bG,dg,dh,di,dj,ax,dk,bH,w,dl,dm,dn,ay,bI,do int32
var dp,dq,dr,az,ds,bJ,bK,dt,S,aA,bL,du,dv,dw,bM,dx int32
var bN,bO,x,dy,dz,dA,bP,dB,aB,bQ,T,aC,y,dC,bR,bS int32
var aD,dD,bT,dE,dF,dG,bU,bV,U,bW,c int32
var f,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT int64
aE=0
bX=m.G0
bY=m.G4
if bX-bY<65536{goto A
}
bZ=m.G0
b=bZ-464
m.G0=b
d= *_i32(a,uint32(l2)+8)
e=0
*_u8(a,uint32(l1)+88)=uint8(e)
f=0
*_i64(a,uint32(l1)+80)=f
*_i64(a,uint32(l1)+72)=f
*_i64(a,uint32(l1)+64)=f
*_i64(a,uint32(l1)+112)=f
*_i64(a,uint32(l1)+120)=f
*_i64(a,uint32(l1)+128)=f
*_u8(a,uint32(l1)+136)=uint8(e)
aF=l1+160
base.MemoryFill(m,aF,e,int32(276))
*_u8(a,uint32(l1)+40)=uint8(e)
*_i64(a,uint32(l1)+32)=f
*_i64(a,uint32(l1)+24)=f
*_i64(a,uint32(l1)+16)=f
*_i64(a,uint32(l1)+8)=f
*_i64(a,uint32(l1))=f
aG= *_i32(a,uint32(l2))
*_i32(a,uint32(l1)+16)=aG
aH= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l1)+20)=aH
*_i32(a,uint32(l1)+116)=aH
*_i32(a,uint32(l1)+112)=aG
dH= *_i64(a,uint32(l2))
*_i64(a,uint32(l1)+160)=dH
b0= *_i32(a,uint32(l0))
switch b0{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
case 7:goto I
case 8:goto J
case 9:goto K
case 10:c=e
goto a
default:}
c= -6
a:m.G0=b+464
return c
A:base.Wasm_trap_unreachable()
for{}
C:dy= *_i32(a,uint32(l0)+48)
if dy!=0{goto h
}
dz=int32(*_u8(a,uint32(l0)+12))
if dz&1!=0{goto h
}
dA=int32(*_u8(a,uint32(l0)+16))
if dA&1==0{bQ=aE
goto L
}
bP=1
*_u8(a,uint32(l1)+180)=uint8(bP)
dB= *_i32(a,uint32(d)+12)
if bP<dB{goto M
}
aB=5
N: *_i32(a,uint32(l1)+176)=aB
bQ=aB
L:T=181
aC=26278866
y=bQ
O:dC= *_i32(a,uint32(l0)+12)
bR=1
bS=dC&bR
aD=T-180
dD= *_i32(a,uint32(l0+16+int32(uint32(aD)>>3)&536870908))
if int32(uint32(dD)>>(uint(aD)%32))&bR!=0{goto P
}
if bS==0{U=y
goto e
}
Q:bT=l1+T
dE=int32(*_u8(a,uint32(bT)))
if dE!=0{U=y
goto e
}
dF=1
*_u8(a,uint32(bT))=uint8(dF)
if uint32(aD)<=127{goto R
}
bU=4
S:bV=bU+y
*_i32(a,uint32(l1)+176)=bV
U=bV
e:bW=T+1
if bW!=436{T=bW
aC=aC+2
y=U
goto O
}
*_i64(a,uint32(l1))=4294967297
c=0
goto a
D:bC=1
bD= *_i32(a,uint32(d)+8)
if bD==bC{goto T
}
dt= *_i32(a,uint32(d)+12)
x=dt
c: *_i32(a,uint32(l1)+4)=bD
*_i32(a,uint32(l1))=x
c=0
goto a
H:Q= *_i32(a,uint32(l0)+16)
if base.I32_popcnt(Q)!=1{goto U
}
au=base.I32_ctz(Q)
if 9<uint32(au){goto V
}
bA=int32(1)<<(uint(au)%32)
if bA&116==0{goto W
}
*_i32(a,uint32(l1)+8)=Q
c=0
goto a
E:c1=int32(*_u8(a,uint32(l0)+6))
if c1&2!=0{goto X
}
c2= *_i32(a,uint32(l2)+16)
c3=Fn36214(m,l0,c2)
a=m.M
c4= *_i32(a,uint32(l2)+16)
c5=Fn36219(m,l0,c4)
a=m.M
*_i32(a,uint32(l1)+4)=c5
*_i32(a,uint32(l1))=c3
c=0
goto a
K:cX=int32(*_u8(a,uint32(l0)+4))
if cX&64!=0{goto Y
}
cY= *_i32(a,uint32(l0)+12)
cZ=Fn36183(m,cY,l1,l2)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
c=cZ
goto a
F:cC= *_i32(a,uint32(l0)+20)
if cC==0{goto Z
}
cD= *_i32(a,uint32(l0)+12)
ba=Fn36183(m,cD,b+28,l2)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
if ba!=0{c=ba
goto a
}
bb= *_i32(a,uint32(l0)+16)
if bb<=0{goto aa
}
base.MemoryCopy(m,l1,b+28,int32(436))
cG= *_i32(a,uint32(b)+64)
if cG<=0{goto i
}
bc= *_i32(a,uint32(b)+60)
if bc==0{goto i
}
bd=2
ak= *_i32(a,uint32(l0)+16)
if ak<bd{k=ak
goto f
}
be= *_i32(a,uint32(l1)+36)
if 23<be{P=bd
o=ak
goto g
}
al=b+68
bf=bc
am=be
H=2
ab:bg= *_i32(a,uint32(b)+64)
I=al+bg
if 0<bg{goto ac
}
bl=1
bm=al
ao=bf
N=am
ad:dM=int64(*_u32(a,uint32(l1)+24))
cL= *_i32(a,uint32(b)+56)
cM= *_i32(a,uint32(l1)+28)
bn=0
if bm==I{goto ae
}
ap=bn
af:if ap!=0{goto ag
}
bo=bn
ah: *_i64(a,uint32(l1)+24)=dM|base.I64_extend_i32_u(bo)<<32
*_i32(a,uint32(l1)+36)=N
*_i32(a,uint32(l1)+32)=ap
O= *_i32(a,uint32(l0)+16)
if bl==0{goto ai
}
aq=H+1
if O<=H{P=aq
o=O
goto g
}
if N<=23{bf=ao
am=N
H=aq
goto ab
}
P=aq
o=O
g:if o<=P{k=o
goto f
}
*_i32(a,uint32(l1)+32)=0
k=o
f:ar= *_i32(a,uint32(l0)+20)
if ar!=k{goto aj
}
ak:if k<2{u=k
p=ar
goto j
}
*_i32(a,uint32(l1)+80)=0
u=k
p=ar
j:switch p+1{case 0:goto al
case 1:at=p
goto k
default:}
bs= -1
bt= *_i32(a,uint32(b)+32)
cV=base.I32_div_u_s(bs,p)
if uint32(cV)<=uint32(bt){goto am
}
bu=bt*p
an:at=bu
k:bv=0
if u!=0{goto ao
}
bz=bv
ap: *_i32(a,uint32(l1)+4)=at
*_i32(a,uint32(l1))=bz
c=bv
goto a
G:ch= *_i32(a,uint32(l0)+16)
switch ch{case 0:goto aq
case 1,2:goto ar
case 3:goto as
default:c=e
goto a
}
B:n= *_i32(a,uint32(l0)+16)
ab= *_i32(a,uint32(l0)+12)
ac=n-ab
if uint32(ab)<uint32(n){goto at
}
au: *_i32(a,uint32(l1)+32)=1
l:if ac<=0{goto m
}
cb= *_i32(a,uint32(l0)+12)
ae=int32(*_u8(a,uint32(cb)))
aS=l1+ae
cc=int32(*_u8(a,uint32(aS)+180))
if cc!=0{goto m
}
cd=1
*_u8(a,uint32(aS+180))=uint8(cd)
aT=base.I32_extend8_s(ae)
if aT<0{af=4
goto n
}
if aT!=0{goto o
}
ce= *_i32(a,uint32(d)+12)
if ce<=1{goto o
}
af=20
n:cg= *_i32(a,uint32(l1)+176)
*_i32(a,uint32(l1)+176)=af+cg
m: *_i32(a,uint32(l1)+4)=ac
*_i32(a,uint32(l1))=ac
c=0
goto a
J:B=l0
av:b5= *_i32(a,uint32(B)+12)
aP=Fn36183(m,b5,b+28,l2)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if aP!=0{c=aP
goto a
}
if l0==B{goto aw
}
Fn36218(m,l1,b+28,l2)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
ax:aQ= *_i32(a,uint32(B)+16)
if aQ!=0{B=aQ
goto av
}
c=0
goto a
I:b1= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+24)=b1
dI= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+16)=dI
dJ= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+8)=dJ
V=l0
ay:b2= *_i32(a,uint32(V)+12)
W=Fn36183(m,b2,b+28,b+8)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
if W!=0{c=W
goto a
}
z= -1
X= *_i32(a,uint32(b)+28)
Y= *_i32(a,uint32(b)+8)
if X==z{goto az
}
aI=X+Y
aA:if Y== -1{goto aB
}
aJ=aI
aC:if uint32(X^-1)<uint32(Y){goto aD
}
aK=aJ
aE: *_i32(a,uint32(b)+8)=aK
A= -1
Z= *_i32(a,uint32(b)+32)
aa= *_i32(a,uint32(b)+12)
if Z==A{goto aF
}
aL=Z+aa
aG:if aa== -1{goto aH
}
aM=aL
aI:if uint32(Z^-1)<uint32(aa){goto aJ
}
aN=aM
aK: *_i32(a,uint32(b)+12)=aN
Fn36217(m,d,l1,b+28)
a=m.M
b4=m.ExcPending
if b4!=0{goto b
}
aO= *_i32(a,uint32(V)+16)
if aO!=0{V=aO
goto ay
}
c=W
goto a
b:return 0
az:aI=z
goto aA
aB:aJ=z
goto aC
aD:aK=z
goto aE
aF:aL=A
goto aG
aH:aM=A
goto aI
aJ:aN=A
goto aK
aw:base.MemoryCopy(m,l1,b+28,int32(436))
goto ax
at:h=ab
i=aE
aL:b8= *_i32(a,uint32(d))
ad=m.T0[b8].(func(*base.Module,int32)int32)(m,h)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
if 25<=ad+i{goto aM
}
if uint32(n)<=uint32(h){r=h
s=i
goto p
}
if ad<=0{r=h
s=i
goto p
}
C=0
aN:aR=C+h
ca=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(C+(i+(l1+40))))=uint8(ca)
D=C+1
if ad<=D{goto aO
}
if uint32(aR+1)<uint32(n){C=D
goto aN
}
aO:r=D+h
s=D+i
p:if base.B2i32(uint32(r)<uint32(n))&base.B2i32(s<=23)!=0{h=r
i=s
goto aL
}
*_i32(a,uint32(l1)+36)=s
if uint32(r)<uint32(n){goto l
}
goto au
aM: *_i32(a,uint32(l1)+36)=i
goto l
o:cf=int32(*_i16(a,uint32(ae<<1)+uint32(_consts[150])))
af=cf
goto n
as:cr= *_i32(a,uint32(l0)+24)
if cr==0{c=e
goto a
}
cs= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+24)=cs
dK= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+16)=dK
dL= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+8)=dL
ct= *_i32(a,uint32(l0)+12)
a1=Fn36183(m,ct,b+28,b+8)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
if a1!=0{c=a1
goto a
}
F= -1
ag= *_i32(a,uint32(b)+28)
ah= *_i32(a,uint32(b)+8)
if ag==F{goto aP
}
a2=ag+ah
aQ:if ah== -1{goto aR
}
a3=a2
aS:if uint32(ag^-1)<uint32(ah){goto aT
}
a4=a3
aU: *_i32(a,uint32(b)+8)=a4
G= -1
ai= *_i32(a,uint32(b)+32)
aj= *_i32(a,uint32(b)+12)
if ai==G{goto aV
}
a5=ai+aj
aW:if aj== -1{goto aX
}
a6=a5
aY:if uint32(ai^-1)<uint32(aj){goto aZ
}
a7=a6
a0: *_i32(a,uint32(b)+12)=a7
Fn36217(m,d,l1,b+28)
a=m.M
cv=m.ExcPending
if cv!=0{goto b
}
a8= *_i32(a,uint32(l0)+20)
if a8==0{goto q
}
cw=Fn36183(m,a8,b+28,b+8)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
if cw!=0{goto q
}
Fn36217(m,d,l1,b+28)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
q:cz= *_i32(a,uint32(l0)+24)
a9=Fn36183(m,cz,b+28,l2)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
if a9!=0{c=a9
goto a
}
Fn36218(m,l1,b+28,l2)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
c=0
goto a
aq:aU= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=aU+1
if 5<=aU{goto a1
}
cn= *_i32(a,uint32(l0)+12)
E=Fn36183(m,cn,l1,l2)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
aY= *_i32(a,uint32(l1)+8)
if aY&49152==0{goto a2
}
a3:cq= *_i32(a,uint32(l2)+16)
aZ= *_i32(a,uint32(cq)+24)
a0= *_i32(a,uint32(l0)+20)
if uint32(a0-1)<=30{goto a4
}
if aZ&1==0{c=E
goto a
}
a5: *_i32(a,uint32(l1)+8)=aY& -49153
c=E
goto a
ar:ci= *_i32(a,uint32(l0)+12)
cj=Fn36183(m,ci,l1,l2)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
c=cj
goto a
a1:aV= *_i32(a,uint32(l0)+4)
if aV&1!=0{goto a6
}
aW=0
a7:if aV&2!=0{goto a8
}
aX= -1
a9: *_i32(a,uint32(l1)+4)=aX
*_i32(a,uint32(l1))=aW
c=0
goto a
a6:cl= *_i32(a,uint32(l0)+36)
aW=cl
goto a7
a8:cm= *_i32(a,uint32(l0)+40)
aX=cm
goto a9
a2:cp=int32(*_u8(a,uint32(l1)+13))
if cp&192==0{c=E
goto a
}
goto a3
a4:if int32(uint32(aZ)>>(uint(a0)%32))&1!=0{goto a5
}
c=E
goto a
aP:a2=F
goto aQ
aR:a3=F
goto aS
aT:a4=F
goto aU
aV:a5=G
goto aW
aX:a6=G
goto aY
aZ:a7=G
goto a0
Z: *_i64(a,uint32(l1))=0
c=e
goto a
aa:cF= *_i32(a,uint32(l0)+20)
u=bb
p=cF
goto j
i:cN= *_i32(a,uint32(l0)+16)
k=cN
goto f
ac:g=al
j=am
ba:cH= *_i32(a,uint32(d))
an=m.T0[cH].(func(*base.Module,int32)int32)(m,g)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
bh=an+j
if bh<=24{goto bb
}
bj=g
bk=j
bc:cK= *_i32(a,uint32(b)+60)
bl=base.B2i32(bh<25)
bm=bj
ao=cK
N=bk
goto ad
bb:if an<=0{t=g
L=j
goto r
}
if uint32(I)<=uint32(g){t=g
L=j
goto r
}
J=0
bd:bi=J+g
cJ=int32(*_u8(a,uint32(bi)))
*_u8(a,uint32(J+(j+(l1+40))))=uint8(cJ)
K=J+1
if an<=K{goto be
}
if uint32(bi+1)<uint32(I){J=K
goto bd
}
be:t=K+g
L=K+j
r:if uint32(t)<uint32(I){g=t
j=L
goto ba
}
bj=t
bk=L
goto bc
ae:ap=ao
goto af
ag:bo=cL|cM&2
goto ah
ai:P=H
o=O
goto g
aj:bp=0
*_i32(a,uint32(l1)+80)=bp
*_i32(a,uint32(l1)+32)=bp
goto ak
al:cO= *_i32(a,uint32(l2)+4)
if cO!=0{goto d
}
as= *_i32(a,uint32(l0)+12)
cP= *_i32(a,uint32(as))
if cP!=2{goto d
}
cQ= *_i32(a,uint32(as)+12)
if cQ!= -1{goto d
}
cR= *_i32(a,uint32(l0)+24)
if cR==0{goto d
}
cS= *_i32(a,uint32(l1)+8)
cT= *_i32(a,uint32(as)+4)
if cT&4194304!=0{goto bf
}
bq=16384
bg: *_i32(a,uint32(l1)+8)=cS|bq
d:cU= *_i32(a,uint32(b)+32)
if cU!=0{goto bh
}
br=0
bi:at=br
goto k
bf:bq=32768
goto bg
bh:br= -1
goto bi
am:bu=bs
goto an
ao:bw= -1
bx= *_i32(a,uint32(b)+28)
cW=base.I32_div_u_s(bw,u)
if uint32(cW)<=uint32(bx){goto bj
}
by=bx*u
bk:bz=by
goto ap
bj:by=bw
goto bk
Y: *_i64(a,uint32(l1))= -4294967296
c=e
goto a
X:c=e
goto a
U:c=0
goto a
V:c=0
goto a
s:R=0
*_i32(a,uint32(l1)+128)=R
da= *_i32(a,uint32(b)+204)
if da<=R{c=R
goto a
}
base.MemoryCopy(m,aF,b+188,int32(276))
c=R
goto a
t:q=l1+112
dN= *_i64(a,uint32(l)+40)
*_i64(a,uint32(q)+40)=dN
dO= *_i64(a,uint32(l)+32)
*_i64(a,uint32(q)+32)=dO
dP= *_i64(a,uint32(l)+24)
*_i64(a,uint32(q)+24)=dP
dQ= *_i64(a,uint32(l)+16)
*_i64(a,uint32(q)+16)=dQ
dR= *_i64(a,uint32(l)+8)
*_i64(a,uint32(q)+8)=dR
dS= *_i64(a,uint32(l))
*_i64(a,uint32(q))=dS
goto s
bl:c9= *_i32(a,uint32(b)+112)
if c9<=0{goto s
}
l=b+92
goto t
bm: *_i32(a,uint32(l1)+12)=Q
c=0
goto a
W:if bA&898!=0{goto bm
}
if au!=0{c=0
goto a
}
c6= *_i32(a,uint32(l0)+12)
bB=Fn36183(m,c6,b+28,l2)
a=m.M
c7=m.ExcPending
if c7!=0{goto b
}
if bB!=0{c=bB
goto a
}
c8= *_i32(a,uint32(b)+64)
if c8<=0{goto bl
}
l=b+44
goto t
bn:if bE==0{goto bo
}
S=0
aA=26279120
bp:bL=S+(l1+308)
du=int32(*_u8(a,uint32(bL)))
if du==0{goto bq
}
br:bN=1
bO=S+bN
if bO!=128{S=bO
aA=aA+2
goto bp
}
x=bN
goto c
T:db= *_i32(a,uint32(l0)+12)
if db!=12{x=bC
goto c
}
bE= *_i32(a,uint32(l0)+20)
if bE!=0{goto bs
}
av=256
bt:bF=l1+180
dc= *_i32(a,uint32(l0)+16)
if dc!=0{goto bu
}
w=e
bv:dl= *_i32(a,uint32(d)+48)
dm=m.T0[dl].(func(*base.Module,int32,int32)int32)(m,w,12)
a=m.M
dn=m.ExcPending
if dn!=0{goto b
}
if dm==0{goto u
}
ay=w&255
bI=bF+ay
do=int32(*_u8(a,uint32(bI)))
if do!=0{goto u
}
dp=1
*_u8(a,uint32(bI))=uint8(dp)
if base.I32_extend8_s(w)<0{az=4
goto v
}
if ay!=0{goto w
}
dq= *_i32(a,uint32(d)+12)
if dq<=1{goto w
}
az=20
v:ds= *_i32(a,uint32(l1)+176)
*_i32(a,uint32(l1)+176)=az+ds
u:bJ=1
bK=w+bJ
if av!=bK{w=bK
goto bv
}
x=bJ
goto c
bs:av=128
goto bt
bu:v=e
bw:dd= *_i32(a,uint32(d)+48)
de=m.T0[dd].(func(*base.Module,int32,int32)int32)(m,v,12)
a=m.M
df=m.ExcPending
if df!=0{goto b
}
if de!=0{goto x
}
aw=v&255
bG=bF+aw
dg=int32(*_u8(a,uint32(bG)))
if dg!=0{goto x
}
dh=1
*_u8(a,uint32(bG))=uint8(dh)
if base.I32_extend8_s(v)<0{ax=4
goto y
}
if aw!=0{goto z
}
di= *_i32(a,uint32(d)+12)
if di<=1{goto z
}
ax=20
y:dk= *_i32(a,uint32(l1)+176)
*_i32(a,uint32(l1)+176)=ax+dk
x:bH=v+1
if bH!=av{v=bH
goto bw
}
goto bn
z:dj=int32(*_i16(a,uint32(aw<<1)+uint32(_consts[150])))
ax=dj
goto y
w:dr=int32(*_i16(a,uint32(ay<<1)+uint32(_consts[150])))
az=dr
goto v
bo:x=1
goto c
bq:dv=1
*_u8(a,uint32(bL))=uint8(dv)
if uint32(S+128)<=127{goto bx
}
bM=4
by:dx= *_i32(a,uint32(l1)+176)
*_i32(a,uint32(l1)+176)=bM+dx
goto br
bx:dw=int32(*_i16(a,uint32(aA)))
bM=dw
goto by
h:dT= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l1))=base.I64_rotl(dT,int64(32))
c=e
goto a
M:aB=20
goto N
P:if bS==0{goto Q
}
U=y
goto e
R:dG=int32(*_i16(a,uint32(aC)))
bU=dG
goto S
}
func Fn37080(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c8,j,bB,r,s,bC,bD,t,bE,bF,bG,bH,bI,bJ,bK,bL int32
var u,v,bM,bN,w,bO,bP,bQ,bR,bS,bT,bU,A,bV,h,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,B int32
var i,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq int32
var cr,cs,x,y,ct,cu,z,cv,cw,cx,cy,cz,cA,cB int32
var c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do int64
var C,cC,b,d,e,D,dp,k,E,cD,F,l,G,H,n,I int64
var J,cE,K,dq,L,cF,N,O,P,Q,R,S,T,cG,U,dr int64
var V,cH,W,X,Y,Z,aa,ab,cI,ac,ds,ad,cJ,ae,af,ag int64
var ah,ai,aj,ak,cK,al,cL,am,an,ao,ap,aq,ar,as,cM,at int64
var cN,au,av,aw,ax,ay,az,cO,aA,cP,aB,aC,aD,aE,aF,cQ int64
var aG,cR,aH,cS,c,f,g,aI,dt,o,aJ,cT,aK,p,aL,aM int64
var q,aN,aO,cU,aP,du,aQ,cV,aR,aS,aT,aU,aV,aW,aX,cW int64
var aY,dv,aZ,cX,a0,a1,a2,a3,a4,a5,cY,a6,dw,a7,cZ,a8 int64
var a9,ba,bb,bc,bd,be,c0,bf,c1,bg,bh,bi,bj,bk,bl,bm int64
var c2,bn,c3,bo,bp,bq,br,bs,bt,c4,bu,c5,bv,bw,bx,by int64
var bz,c6,bA,c7,dx,dy,dz,dA,dB,dC,dD,dE int64
c8=m.G0
j=c8-2048
m.G0=j
bB=1024
base.MemoryCopy(m,j+bB,l1,bB)
r= -1024
for{s=j+1024+r
bC=1024
bD=s+bC
c9= *_i64(a,uint32(bD))
t=l0+r
da= *_i64(a,uint32(t+bC))
*_i64(a,uint32(bD))=c9^da
bE=1032
bF=s+bE
db= *_i64(a,uint32(bF))
dc= *_i64(a,uint32(t+bE))
*_i64(a,uint32(bF))=db^dc
bG=1040
bH=s+bG
dd= *_i64(a,uint32(bH))
de= *_i64(a,uint32(t+bG))
*_i64(a,uint32(bH))=dd^de
bI=1048
bJ=s+bI
df= *_i64(a,uint32(bJ))
dg= *_i64(a,uint32(t+bI))
*_i64(a,uint32(bJ))=df^dg
bK=r+32
if bK!=0{r=bK
continue
}
break
break
}
bL=1024
base.MemoryCopy(m,j,j+bL,bL)
if l3!=0{u= -1024
for{v=j+u
bM=1024
bN=v+bM
dh= *_i64(a,uint32(bN))
w=l2+u
di= *_i64(a,uint32(w+bM))
*_i64(a,uint32(bN))=dh^di
bO=1032
bP=v+bO
dj= *_i64(a,uint32(bP))
dk= *_i64(a,uint32(w+bO))
*_i64(a,uint32(bP))=dj^dk
bQ=1040
bR=v+bQ
dl= *_i64(a,uint32(bR))
dm= *_i64(a,uint32(w+bQ))
*_i64(a,uint32(bR))=dl^dm
bS=1048
bT=v+bS
dn= *_i64(a,uint32(bT))
do= *_i64(a,uint32(w+bS))
*_i64(a,uint32(bT))=dn^do
bU=u+32
if bU!=0{u=bU
continue
}
break
break
}
}else{}
A=0
for{bV=1024
h=j+bV+A
bW=h+56
C= *_i64(a,uint32(bW))
bX=h+24
cC= *_i64(a,uint32(bX))
b=1
d=8589934590
e=4294967295
D=C+cC+cC<<(uint(b)%64)&d*(C&e)
bY=h+120
dp= *_i64(a,uint32(bY))
k=32
E=base.I64_rotl(D^dp,k)
bZ=h+88
cD= *_i64(a,uint32(bZ))
F=E+cD+cD<<(uint(b)%64)&d*(E&e)
l=40
G=base.I64_rotl(F^C,l)
H=G+D+G&e*(D<<(uint(b)%64)&d)
n=48
I=base.I64_rotl(H^E,n)
b0=h+40
J= *_i64(a,uint32(b0))
b1=h+8
cE= *_i64(a,uint32(b1))
K=J+cE+cE<<(uint(b)%64)&d*(J&e)
b2=h+104
dq= *_i64(a,uint32(b2))
L=base.I64_rotl(K^dq,k)
b3=h+72
cF= *_i64(a,uint32(b3))
N=L+cF+cF<<(uint(b)%64)&d*(L&e)
O=base.I64_rotl(N^J,l)
P=O+K+O&e*(K<<(uint(b)%64)&d)
Q=base.I64_rotl(P^L,n)
R=Q+N+Q&e*(N<<(uint(b)%64)&d)
S=base.I64_rotl(R^O,b)
b4=h+32
T= *_i64(a,uint32(b4))
cG= *_i64(a,uint32(h))
U=T+cG+cG<<(uint(b)%64)&d*(T&e)
b5=h+96
dr= *_i64(a,uint32(b5))
V=base.I64_rotl(U^dr,k)
b6=h- -64
cH= *_i64(a,uint32(b6))
W=V+cH+cH<<(uint(b)%64)&d*(V&e)
X=base.I64_rotl(W^T,l)
Y=X+U+X&e*(U<<(uint(b)%64)&d)
Z=S+Y+S&e*(Y<<(uint(b)%64)&d)
aa=base.I64_rotl(I^Z,k)
b7=h+48
ab= *_i64(a,uint32(b7))
b8=h+16
cI= *_i64(a,uint32(b8))
ac=ab+cI+cI<<(uint(b)%64)&d*(ab&e)
b9=h+112
ds= *_i64(a,uint32(b9))
ad=base.I64_rotl(ac^ds,k)
ca=h+80
cJ= *_i64(a,uint32(ca))
ae=ad+cJ+cJ<<(uint(b)%64)&d*(ad&e)
af=base.I64_rotl(ae^ab,l)
ag=af+ac+af&e*(ac<<(uint(b)%64)&d)
ah=base.I64_rotl(ag^ad,n)
ai=ah+ae+ah&e*(ae<<(uint(b)%64)&d)
aj=aa+ai+aa&e*(ai<<(uint(b)%64)&d)
ak=base.I64_rotl(aj^S,l)
cK=ak+Z+ak&e*(Z<<(uint(b)%64)&d)
*_i64(a,uint32(h))=cK
al=base.I64_rotl(cK^aa,n)
*_i64(a,uint32(bY))=al
cL=al+aj+al&e*(aj<<(uint(b)%64)&d)
*_i64(a,uint32(ca))=cL
*_i64(a,uint32(b0))=base.I64_rotl(ak^cL,b)
am=I+F+I&e*(F<<(uint(b)%64)&d)
an=base.I64_rotl(ai^af,b)
ao=an+P+an&e*(P<<(uint(b)%64)&d)
ap=base.I64_rotl(Y^V,n)
aq=base.I64_rotl(ao^ap,k)
ar=am+aq+am<<(uint(b)%64)&d*(aq&e)
as=base.I64_rotl(ar^an,l)
cM=as+ao+as&e*(ao<<(uint(b)%64)&d)
at=base.I64_rotl(cM^aq,n)
*_i64(a,uint32(b5))=at
*_i64(a,uint32(b1))=cM
cN=at+ar+at&e*(ar<<(uint(b)%64)&d)
*_i64(a,uint32(bZ))=cN
*_i64(a,uint32(b7))=base.I64_rotl(cN^as,b)
au=base.I64_rotl(am^G,b)
av=au+ag+au&e*(ag<<(uint(b)%64)&d)
aw=base.I64_rotl(av^Q,k)
ax=ap+W+ap&e*(W<<(uint(b)%64)&d)
ay=aw+ax+aw&e*(ax<<(uint(b)%64)&d)
az=base.I64_rotl(ay^au,l)
cO=az+av+az&e*(av<<(uint(b)%64)&d)
aA=base.I64_rotl(cO^aw,n)
*_i64(a,uint32(b2))=aA
*_i64(a,uint32(b8))=cO
cP=aA+ay+aA&e*(ay<<(uint(b)%64)&d)
*_i64(a,uint32(b6))=cP
*_i64(a,uint32(bW))=base.I64_rotl(cP^az,b)
aB=base.I64_rotl(ax^X,b)
aC=H+aB+H<<(uint(b)%64)&d*(aB&e)
aD=base.I64_rotl(aC^ah,k)
aE=aD+R+aD&e*(R<<(uint(b)%64)&d)
aF=base.I64_rotl(aE^aB,l)
cQ=aF+aC+aF&e*(aC<<(uint(b)%64)&d)
aG=base.I64_rotl(cQ^aD,n)
*_i64(a,uint32(b9))=aG
*_i64(a,uint32(bX))=cQ
cR=aE+aG+aG&e*(aE<<(uint(b)%64)&d)
*_i64(a,uint32(b3))=cR
*_i64(a,uint32(b4))=base.I64_rotl(aF^cR,b)
cb=A+128
if cb!=bV{A=cb
continue
}
break
break
}
B=0
for{i=j+1024+B
cc=i+392
aH= *_i64(a,uint32(cc))
cd=i+136
cS= *_i64(a,uint32(cd))
c=1
f=8589934590
g=4294967295
aI=aH+cS+cS<<(uint(c)%64)&f*(aH&g)
ce=i+904
dt= *_i64(a,uint32(ce))
o=32
aJ=base.I64_rotl(aI^dt,o)
cf=i+648
cT= *_i64(a,uint32(cf))
aK=aJ+cT+cT<<(uint(c)%64)&f*(aJ&g)
p=40
aL=base.I64_rotl(aK^aH,p)
aM=aL+aI+aL&g*(aI<<(uint(c)%64)&f)
q=48
aN=base.I64_rotl(aM^aJ,q)
cg=i+264
aO= *_i64(a,uint32(cg))
ch=i+8
cU= *_i64(a,uint32(ch))
aP=aO+cU+cU<<(uint(c)%64)&f*(aO&g)
ci=i+776
du= *_i64(a,uint32(ci))
aQ=base.I64_rotl(aP^du,o)
cj=i+520
cV= *_i64(a,uint32(cj))
aR=aQ+cV+cV<<(uint(c)%64)&f*(aQ&g)
aS=base.I64_rotl(aR^aO,p)
aT=aS+aP+aS&g*(aP<<(uint(c)%64)&f)
aU=base.I64_rotl(aT^aQ,q)
aV=aU+aR+aU&g*(aR<<(uint(c)%64)&f)
aW=base.I64_rotl(aV^aS,c)
ck=i+256
aX= *_i64(a,uint32(ck))
cW= *_i64(a,uint32(i))
aY=aX+cW+cW<<(uint(c)%64)&f*(aX&g)
cl=i+768
dv= *_i64(a,uint32(cl))
aZ=base.I64_rotl(aY^dv,o)
cm=i+512
cX= *_i64(a,uint32(cm))
a0=aZ+cX+cX<<(uint(c)%64)&f*(aZ&g)
a1=base.I64_rotl(a0^aX,p)
a2=a1+aY+a1&g*(aY<<(uint(c)%64)&f)
a3=aW+a2+aW&g*(a2<<(uint(c)%64)&f)
a4=base.I64_rotl(aN^a3,o)
cn=i+384
a5= *_i64(a,uint32(cn))
co=128
cp=i+co
cY= *_i64(a,uint32(cp))
a6=a5+cY+cY<<(uint(c)%64)&f*(a5&g)
cq=i+896
dw= *_i64(a,uint32(cq))
a7=base.I64_rotl(a6^dw,o)
cr=i+640
cZ= *_i64(a,uint32(cr))
a8=a7+cZ+cZ<<(uint(c)%64)&f*(a7&g)
a9=base.I64_rotl(a8^a5,p)
ba=a9+a6+a9&g*(a6<<(uint(c)%64)&f)
bb=base.I64_rotl(ba^a7,q)
bc=bb+a8+bb&g*(a8<<(uint(c)%64)&f)
bd=a4+bc+a4&g*(bc<<(uint(c)%64)&f)
be=base.I64_rotl(bd^aW,p)
c0=be+a3+be&g*(a3<<(uint(c)%64)&f)
*_i64(a,uint32(i))=c0
bf=base.I64_rotl(c0^a4,q)
*_i64(a,uint32(ce))=bf
c1=bf+bd+bf&g*(bd<<(uint(c)%64)&f)
*_i64(a,uint32(cr))=c1
*_i64(a,uint32(cg))=base.I64_rotl(be^c1,c)
bg=aN+aK+aN&g*(aK<<(uint(c)%64)&f)
bh=base.I64_rotl(bc^a9,c)
bi=bh+aT+bh&g*(aT<<(uint(c)%64)&f)
bj=base.I64_rotl(a2^aZ,q)
bk=base.I64_rotl(bi^bj,o)
bl=bg+bk+bg<<(uint(c)%64)&f*(bk&g)
bm=base.I64_rotl(bl^bh,p)
c2=bm+bi+bm&g*(bi<<(uint(c)%64)&f)
bn=base.I64_rotl(c2^bk,q)
*_i64(a,uint32(cl))=bn
*_i64(a,uint32(ch))=c2
c3=bn+bl+bn&g*(bl<<(uint(c)%64)&f)
*_i64(a,uint32(cf))=c3
*_i64(a,uint32(cn))=base.I64_rotl(c3^bm,c)
bo=base.I64_rotl(bg^aL,c)
bp=bo+ba+bo&g*(ba<<(uint(c)%64)&f)
bq=base.I64_rotl(bp^aU,o)
br=bj+a0+bj&g*(a0<<(uint(c)%64)&f)
bs=bq+br+bq&g*(br<<(uint(c)%64)&f)
bt=base.I64_rotl(bs^bo,p)
c4=bt+bp+bt&g*(bp<<(uint(c)%64)&f)
bu=base.I64_rotl(c4^bq,q)
*_i64(a,uint32(ci))=bu
*_i64(a,uint32(cp))=c4
c5=bu+bs+bu&g*(bs<<(uint(c)%64)&f)
*_i64(a,uint32(cm))=c5
*_i64(a,uint32(cc))=base.I64_rotl(c5^bt,c)
bv=base.I64_rotl(br^a1,c)
bw=aM+bv+aM<<(uint(c)%64)&f*(bv&g)
bx=base.I64_rotl(bw^bb,o)
by=bx+aV+bx&g*(aV<<(uint(c)%64)&f)
bz=base.I64_rotl(by^bv,p)
c6=bz+bw+bz&g*(bw<<(uint(c)%64)&f)
bA=base.I64_rotl(c6^bx,q)
*_i64(a,uint32(cq))=bA
*_i64(a,uint32(cd))=c6
c7=by+bA+bA&g*(by<<(uint(c)%64)&f)
*_i64(a,uint32(cj))=c7
*_i64(a,uint32(ck))=base.I64_rotl(bz^c7,c)
cs=B+16
if cs!=co{B=cs
continue
}
break
break
}
base.MemoryCopy(m,l2,j,int32(1024))
x= -1024
for{y=l2+x
ct=1024
cu=y+ct
dx= *_i64(a,uint32(cu))
z=j+1024+x
dy= *_i64(a,uint32(z+ct))
*_i64(a,uint32(cu))=dx^dy
cv=1032
cw=y+cv
dz= *_i64(a,uint32(cw))
dA= *_i64(a,uint32(z+cv))
*_i64(a,uint32(cw))=dz^dA
cx=1040
cy=y+cx
dB= *_i64(a,uint32(cy))
dC= *_i64(a,uint32(z+cx))
*_i64(a,uint32(cy))=dB^dC
cz=1048
cA=y+cz
dD= *_i64(a,uint32(cA))
dE= *_i64(a,uint32(z+cz))
*_i64(a,uint32(cA))=dD^dE
cB=x+32
if cB!=0{x=cB
continue
}
break
break
}
m.G0=j+2048
return
}
func Fn37126(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,b3,D,T,b4,b5,b,b6,E,b7,b8,d,aD,U,s,t int32
var aE,p,aF,aG,k,f,V,W,X,aH,Y,Z,aI,g,l,b9 int32
var aa,aJ,q,ab,ca,cb,c,cc,F,cd,ce,aK,cf,G,cg,ch int32
var ci,v,H,cj,ac,ck,aL,ad,aM,cl,aN,aO,w,ae,cm,aP int32
var aQ,af,cn,co,cp,I,cq,aR,cr,aS,cs,ct,cu,aT,ag,cv int32
var cw,cx,e,cy,cz,ah,cA,ai,aj,cB,cC,cD,cE,J,aU,cF int32
var cG,cH,cI,aV,cJ,aW,cK,aX,cL,cM,x,cN,aY,cO,aZ,cP int32
var cQ,a0,cR,a1,a2,a3,ak,al,a4,a5,a6,cS,a7,a8,a9,K int32
var am,ba,cT,bb,L,cU,h,cV,cW,cX,N,bc,bd,be,an,y int32
var bf,cY,bg,cZ,c0,z,c1,bh,c2,bi,c3,c4,bj,c5,bk,bl int32
var ao,ap,bm,bn,c6,bo,bp,bq,aq,O,c7,br,c8,c9,da,A int32
var ar,bs,bt,db,dc,dd,de,as,bu,bv,at,au,av,bw,i,bx int32
var by,df,n,bz,bA,dg,bB,bC,dh,bD,bE,di,bF,bG,dj,bH int32
var bI,dk,dl,aw,bJ,dm,bK,bL,dn,bM,do,bN,dp,bO,dq,bP int32
var dr,bQ,ds,bR,dt,bS,du,bT,bU,P,dv,dw,bV,dx,bW,Q int32
var dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,bX,j,ax,ay int32
var dK,dL,dM,dN,bY,dO,dP,dQ,dR,az,bZ,dS,aA,b0,dT,dU int32
var dV,dW,r,b1,dX,dY,aB,b2,dZ,B int32
var aC,u,R,S int64
var d0,C float32
_=dv
o=0
b3=m.G0
D=b3-16
m.G0=D
if l0==o{goto F
}
b5= *(*int32)(unsafe.Add(a,_consts[151]))
b=m.T0[b5].(func(*base.Module,int32)int32)(m,32)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b==0{goto G
}
aC=0
*_i64(a,uint32(b)+16)=aC
*_i64(a,uint32(b)+24)=aC
*_i64(a,uint32(b)+8)=aC
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=l3
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
b8=int32(*_u8(a,uint32(l0)))
if b8!=0{goto H
}
aA=o
I:b0=0
Fn37099(m,b0,l3,l2,9744223,b0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if l3==0{r=aA
goto g
}
dU= *_i32(a,uint32(l3)+148)
*_i32(a,uint32(l3)+148)=dU+1
r=aA
g:S= -1
*_i64(a,uint32(b)+24)=S
*_i64(a,uint32(b)+16)=S
*_i64(a,uint32(b)+8)=S
*_i64(a,uint32(b))=S
b1=0
dX= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[dX].(func(*base.Module,int32))(m,b)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if r==0{B=b1
goto h
}
aB=r
J:b2= *_i32(a,uint32(aB))
Fn37119(m,aB)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if b2!=0{aB=b2
goto J
}
B=b1
h:m.G0=D+16
return B
F:T=0
Fn37099(m,T,T,l2,9744223,T)
a=m.M
b4=m.ExcPending
if b4==0{B=o
goto h
}
a:return 0
G:E=0
Fn37099(m,E,E,E,9768037,E)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
B=o
goto h
K:R= -1
*_i64(a,uint32(b)+24)=R
*_i64(a,uint32(b)+16)=R
*_i64(a,uint32(b)+8)=R
*_i64(a,uint32(b))=R
dV= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[dV].(func(*base.Module,int32))(m,b)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
B=v
goto h
H:d=b+8
aD=l0+1
U=o
s=o
t=o
aE=l0
L:p=0
M:aF=int32(*_u8(a,uint32(p+(l0+s))))
switch aF{case 0:goto N
default:case 9,10,13,32:goto O
}
aG=aF
k=p+s
f=0
P:V=aG&255
if base.B2i32(f==0)&base.B2i32(V==124)!=0{q=k
goto k
}
switch V-34{case 0:goto Q
case 1,2,3,4:g=k
l=f
goto d
case 5:goto R
default:}
switch V-91{case 0:goto S
default:g=k
l=f
case 2:goto T
}
d:b9=int32(*_u8(a,uint32(l0+g)))
if b9==0{q=g
goto k
}
aa=g+1
aJ=int32(*_u8(a,uint32(l0+aa)))
if aJ!=0{aG=aJ
k=aa
f=l
goto P
}
q=aa
k:if s-q+p==0{goto U
}
cb= *(*int32)(unsafe.Add(a,_consts[151]))
c=m.T0[cb].(func(*base.Module,int32)int32)(m,52)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if c==0{goto V
}
u=0
*_i64(a,uint32(c)+32)=u
*_i32(a,uint32(c)+48)=0
*_i64(a,uint32(c)+40)=u
*_i64(a,uint32(c)+24)=u
*_i64(a,uint32(c)+16)=u
*_i64(a,uint32(c)+8)=u
*_i64(a,uint32(c))=u
*_i32(a,uint32(c)+36)=10
ce= *(*int32)(unsafe.Add(a,_consts[151]))
aK=m.T0[ce].(func(*base.Module,int32)int32)(m,320)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(c)+48)=aK
if aK==0{goto W
}
*_i64(a,uint32(c)+40)=0
*_i32(a,uint32(c)+28)=0
if t!=0{goto X
}
v=c
Y: *_i32(a,uint32(b)+28)=c
H=Fn15577(m,aE,q-s)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(b)+12)=H
if H==0{goto n
}
*_i32(a,uint32(c)+24)=l2
*_i32(a,uint32(c)+8)=H
*_i32(a,uint32(d))=H+p
ac=Fn15432(m,l2)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(c)+40)=ac
if ac==0{goto Z
}
aL= -1
ad=ac
aa:aM=aL+1
cl= *_i32(a,uint32(ad))
if cl!=0{aL=aM
ad=ad+4
goto aa
}
aN=aM
ab: *_i32(a,uint32(c)+4)=0
*_i32(a,uint32(c)+44)=aN
aO= *_i32(a,uint32(d))
w=aO
ae=aO+1
ac:cm=int32(*_u8(a,uint32(w)))
switch cm-9{case 0,1,4,23:goto ad
default:case 33,55:goto o
case 38:goto ae
}
e=Fn37128(m,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if e!=0{goto af
}
L=0
Fn37099(m,L,L,L,9765271,L)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(b)+24)=1
p:dc= *_i32(a,uint32(c)+8)
*_i32(a,uint32(D))=dc
Fn37099(m,0,l3,l2,9827313,D)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if l3==0{goto n
}
de= *_i32(a,uint32(l3)+148)
*_i32(a,uint32(l3)+148)=de+1
n:r=v
goto g
ag:if az!=0{goto K
}
aA=v
goto I
N:q=p+s
goto k
O:p=p+1
goto M
Q:Y=k
ah:Z=Y+1
aI=int32(*_u8(a,uint32(Y+aD)))
if aI==0{g=Z
l=f
goto d
}
if aI!=34{Y=Z
goto ah
}
g=Z
l=f
goto d
R:W=k
ai:X=W+1
aH=int32(*_u8(a,uint32(W+aD)))
if aH==0{goto aj
}
if aH!=39{W=X
goto ai
}
g=X
l=f
goto d
T:g=k
l=f-1
goto d
S:g=k
l=f+1
goto d
aj:g=X
l=f
goto d
U:ab=0
Fn37099(m,ab,ab,l2,9744223,ab)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
r=t
goto g
V:F=0
Fn37099(m,F,F,F,9742486,F)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
r=t
goto g
W:G=0
Fn37099(m,G,G,G,9742486,G)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[ch].(func(*base.Module,int32))(m,c)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
r=t
goto g
X:if U!=0{goto ak
}
al:v=t
goto Y
ak: *_i32(a,uint32(U))=c
goto al
am:as= *_i32(a,uint32(c)+32)
if 2<=as{goto an
}
ao:P=0
dv=Fn37127(m,b,c,P,P,P,P)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
bV= *_i32(a,uint32(c)+32)
if bV<2{goto l
}
dx= *_i32(a,uint32(c)+48)
bW=bV-1
Q=dx
ap:dy= *_i32(a,uint32(Q))
if dy!=14{goto q
}
dz= *_i32(a,uint32(Q+32))
if dz!=14{goto q
}
*_i32(a,uint32(c)+28)=1
dA= *_i32(a,uint32(c)+8)
dB=int32(*_u8(a,uint32(dA)))
if dB==47{goto l
}
dC=Fn15578(m,9440391)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(c)+8)
dF=Fn15592(m,dC,dE)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH= *_i32(a,uint32(c)+8)
dI= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[dI].(func(*base.Module,int32))(m,dH)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
*_i32(a,uint32(c)+8)=dF
l:d0= *_f32(a,uint32(c)+4)
if base.F32_ne(d0,float32(0))!=0{goto r
}
j= *_i32(a,uint32(c)+48)
ax= *_i32(a,uint32(j))
switch ax-2{case 0,1,8:goto aq
default:case 6:goto ar
}
as:if 4<uint32(ax-9){goto e
}
dQ= *_i32(a,uint32(j)+32)
if dQ!=0{goto e
}
C=float32(-0.5)
i: *_f32(a,uint32(c)+4)=C
r:dR=int32(*_u8(a,uint32(l0+q)))
az=q+base.B2i32(dR==124)
bZ=l0+az
dS=int32(*_u8(a,uint32(bZ)))
if dS!=0{U=c
s=az
t=v
aE=bZ
goto L
}
goto ag
Z:aN=0
goto ab
c:db= *_i32(a,uint32(b)+24)
if db==0{goto am
}
goto p
b:Fn37134(m,b,h,l4)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(b)+24)
if cW!=0{goto f
}
cX= *_i32(a,uint32(b)+8)
N=cX
at:bc=int32(*_u8(a,uint32(N)))
bd=bc-9
if 23<uint32(bd){goto s
}
if int32(1)<<(uint(bd)%32)&8388627==0{goto s
}
be=N+1
*_i32(a,uint32(b)+8)=be
N=be
goto at
au:I=ae
av: *_i32(a,uint32(d))=I
cq=int32(*_u8(a,uint32(I)))
aR=cq-9
if 23<uint32(aR){goto t
}
if int32(1)<<(uint(aR)%32)&8388627==0{goto t
}
I=I+1
goto av
o:h=0
goto b
ae:af=w+1
cn=int32(*_u8(a,uint32(af)))
if cn!=47{goto au
}
*_i32(a,uint32(d))=af
co=int32(*_u8(a,uint32(af)))
if co!=0{goto aw
}
ax:cp= *_i32(a,uint32(b)+28)
*_i32(a,uint32(cp)+4)=1056964608
goto o
ad:aP=1
aQ=w+aP
*_i32(a,uint32(d))=aQ
w=aQ
ae=ae+aP
goto ac
aw: *_i32(a,uint32(d))=w+2
goto ax
ay:cr= *_i32(a,uint32(b)+28)
aS=0
cs=Fn37127(m,b,cr,1,aS,aS,l4)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs!=0{goto c
}
cu= *_i32(a,uint32(d))
aT=int32(*_u8(a,uint32(cu)))
if aT==0{goto c
}
if aT==124{goto c
}
ag=0
cv= *_i32(a,uint32(b)+28)
cw=Fn37127(m,b,cv,4,ag,ag,l4)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw==0{h=ag
goto b
}
goto c
t:goto ay
af:cz= *_i32(a,uint32(d))
ah=cz
az:cA=int32(*_u8(a,uint32(ah)))
ai=cA-9
if 31<uint32(ai){h=e
goto b
}
if int32(1)<<(uint(ai)%32)&8388627==0{goto aA
}
a1=ah+1
*_i32(a,uint32(d))=a1
ah=a1
goto az
u:K=a8
am=a9
v:if am==0{goto aB
}
ba=0
cT=int32(*_u8(a,uint32(K)))
bb=cT-9
if 23<uint32(bb){h=ba
goto b
}
if int32(1)<<(uint(bb)%32)&8388627==0{h=ba
goto b
}
K=K+1
am=0
goto v
w:ak=a0
al=a3
x:if al==0{goto aC
}
a6=0
cS=int32(*_u8(a,uint32(ak)))
a7=cS-9
if 23<uint32(a7){h=a6
goto b
}
if int32(1)<<(uint(a7)%32)&8388627==0{h=a6
goto b
}
al=0
goto x
aD:a3=1
goto w
aE:a8=a2
a9=1
goto u
y:goto aE
aA:if ai!=31{h=e
goto b
}
if e==0{goto aF
}
aj=1
cB=Fn15581(m,e,8969035)
a=m.M
if cB!=0{J=aj
goto m
}
cC=Fn15581(m,e,8451051)
a=m.M
if cC!=0{J=aj
goto m
}
cD=Fn15581(m,e,8489593)
a=m.M
if cD!=0{J=aj
goto m
}
cE=Fn15581(m,e,8719974)
a=m.M
J=base.B2i32(cE!=0)
m:aU=J
aG:if aU!=0{h=e
goto b
}
Fn37129(m,b,e,1,l4,0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *(*int32)(unsafe.Add(a,_consts[152]))
m.T0[cG].(func(*base.Module,int32))(m,e)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(b)+24)
if cI!=0{goto p
}
aV= *_i32(a,uint32(d))
cJ=int32(*_u8(a,uint32(aV)))
if cJ!=47{goto c
}
aW= *_i32(a,uint32(b)+28)
cK=int32(*_u8(a,uint32(aV)+1))
if cK==47{goto aH
}
aZ=0
cP=Fn37127(m,b,aW,4,aZ,aZ,l4)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!=0{goto c
}
a0= *_i32(a,uint32(d))
cR=int32(*_u8(a,uint32(a0)))
if cR==0{goto aD
}
a3=0
goto w
aF:aU=0
goto aG
aH:aX=0
cL=Fn37127(m,b,aW,5,aX,aX,l4)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto c
}
x= *_i32(a,uint32(d))
cN=int32(*_u8(a,uint32(x)))
if cN==0{goto aI
}
aY=x+1
*_i32(a,uint32(d))=aY
cO=int32(*_u8(a,uint32(x)+1))
if cO==0{a2=aY
goto y
}
a8=x+2
a9=0
goto u
aI:a2=x
goto y
aC:a4=1
a5=ak+a4
*_i32(a,uint32(d))=a5
ak=a5
al=a4
goto x
aB: *_i32(a,uint32(d))=K
am=1
goto v
f:goto c
aJ:an=N
y=bc
z:if y!=47{goto aK
}
bf= *_i32(a,uint32(b)+28)
cY=int32(*_u8(a,uint32(an)+1))
if cY==47{goto aL
}
bi=0
c3=Fn37127(m,b,bf,4,bi,bi,l4)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3!=0{goto f
}
bj= *_i32(a,uint32(b)+8)
c5=int32(*_u8(a,uint32(bj)))
if c5==0{goto aM
}
bl=0
aN:ao=bl
ap=bj
A:if ao==0{goto aO
}
c6=int32(*_u8(a,uint32(ap)))
bo=c6-9
if 23<uint32(bo){goto j
}
if int32(1)<<(uint(bo)%32)&8388627==0{goto j
}
ao=0
goto A
s:goto aJ
aK:if y==0{goto f
}
if y==124{goto f
}
*_i32(a,uint32(b)+24)=1
goto f
j:Fn37134(m,b,0,l4)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9= *_i32(a,uint32(b)+24)
if c9!=0{goto f
}
da= *_i32(a,uint32(b)+8)
A=da
aP:ar=int32(*_u8(a,uint32(A)))
bs=ar-9
if 23<uint32(bs){an=A
y=ar
goto z
}
if int32(1)<<(uint(bs)%32)&8388627==0{an=A
y=ar
goto z
}
bt=A+1
*_i32(a,uint32(b)+8)=bt
A=bt
goto aP
B:aq=bp
O=bq
C:if aq==0{goto aQ
}
c7=int32(*_u8(a,uint32(O)))
br=c7-9
if 23<uint32(br){goto j
}
if int32(1)<<(uint(br)%32)&8388627==0{goto j
}
aq=0
O=O+1
goto C
aM:bl=1
goto aN
D:bp=1
bq=bk
goto B
aL:bg=0
cZ=Fn37127(m,b,bf,5,bg,bg,l4)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ!=0{goto f
}
z= *_i32(a,uint32(b)+8)
c1=int32(*_u8(a,uint32(z)))
if c1==0{goto aR
}
bh=z+1
*_i32(a,uint32(b)+8)=bh
c2=int32(*_u8(a,uint32(z)+1))
if c2==0{bk=bh
goto D
}
bp=0
bq=z+2
goto B
aR:bk=z
goto D
aO:bm=1
bn=ap+bm
*_i32(a,uint32(b)+8)=bn
ao=bm
ap=bn
goto A
aQ: *_i32(a,uint32(b)+8)=O
aq=1
goto C
an:bu=1
bv= *_i32(a,uint32(c)+48)
at=0
au=as<<5
av=bu
bw=as-bu
aS:i=at+bv
bx=4
by=i+bx
df= *_i32(a,uint32(by))
n=au+bv
bz=28
bA=n-bz
dg= *_i32(a,uint32(bA))
*_i32(a,uint32(by))=dg
bB=8
bC=i+bB
dh= *_i32(a,uint32(bC))
bD=24
bE=n-bD
di= *_i32(a,uint32(bE))
*_i32(a,uint32(bC))=di
bF=12
bG=i+bF
dj= *_i32(a,uint32(bG))
bH=20
bI=n-bH
dk= *_i32(a,uint32(bI))
*_i32(a,uint32(bG))=dk
dl= *_i32(a,uint32(i))
aw=32
bJ=n-aw
dm= *_i32(a,uint32(bJ))
*_i32(a,uint32(i))=dm
*_i32(a,uint32(bA))=df
*_i32(a,uint32(bE))=dh
*_i32(a,uint32(bI))=dj
*_i32(a,uint32(bJ))=dl
bK=16
bL=i+bK
dn= *_i32(a,uint32(bL))
bM=n-bK
do= *_i32(a,uint32(bM))
*_i32(a,uint32(bL))=do
*_i32(a,uint32(bM))=dn
bN=i+bH
dp= *_i32(a,uint32(bN))
bO=n-bF
dq= *_i32(a,uint32(bO))
*_i32(a,uint32(bN))=dq
*_i32(a,uint32(bO))=dp
bP=i+bD
dr= *_i32(a,uint32(bP))
bQ=n-bB
ds= *_i32(a,uint32(bQ))
*_i32(a,uint32(bP))=ds
*_i32(a,uint32(bQ))=dr
bR=i+bz
dt= *_i32(a,uint32(bR))
bS=n-bx
du= *_i32(a,uint32(bS))
*_i32(a,uint32(bR))=du
*_i32(a,uint32(bS))=dt
bT=1
bU=bw-bT
if av<bU{at=at+aw
au=au-aw
av=av+bT
bw=bU
goto aS
}
goto ao
q:bX=bW-1
if bX!=0{bW=bX
Q=Q+32
goto ap
}
goto l
e:C=float32(0.5)
goto i
aT:if ay!=0{goto e
}
dP= *_i32(a,uint32(j)+32)
if dP!=0{goto e
}
C=float32(-0.5)
goto i
E:if bY==0{goto e
}
dO= *_i32(a,uint32(j)+32)
if dO!=0{goto e
}
C=float32(-0.25)
goto i
ar:dN= *_i32(a,uint32(j)+4)
bY=dN
goto E
aq:ay= *_i32(a,uint32(j)+4)
if ay!=0{goto aU
}
aV:switch ax-3{case 0:goto aW
default:goto as
case 5:bY=ay
goto E
}
aU:dK= *_i32(a,uint32(j)+32)
if dK==0{goto r
}
goto aV
aW:dL= *_i32(a,uint32(j)+8)
if dL==0{goto aT
}
dM= *_i32(a,uint32(j)+32)
if dM!=0{goto e
}
C=float32(-0.25)
goto i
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
