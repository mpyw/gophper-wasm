//go:build !arm64 && !amd64

package p92
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p91"
"math"
"unsafe"
)
func Fn528(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b6,b,b7,b8,b9,aR,ca,aS,cb,f,cc,k,cd,ce,cf int32
var p,cg,aT,d,ch,aU,ci,aV,aW,cj,I,aX,ck,Z,cl,cm int32
var aY,cn,aZ,co,a0,cp,D,a1,cq,a2,cr,T,U,y,cs,q int32
var a3,ct,cu,a4,cv,cw,cx,cy,cz,cA,a5,cB,cC,cD,cE,cF int32
var ao,cG,cH,cI,cJ,cK,ap,cL,l,cM,cN,a6,cO,cP,aq,cQ int32
var g,cR,V,cS,a7,cT,a8,E,cU,cV,cW,cX,cY,a9,cZ,c0 int32
var c1,ba,W,aa,c2,c3,c4,ab,c5,c6,c7,c8,c9,ar,da,db int32
var dc,dd,de,df,dg,bb,dh,bc,bd,di,dj,dk,be,dl,h,dm int32
var bf,as,dn,do,dp,at,dq,bg,bh,dr,ds,n,r,dt,bi,bj int32
var du,bk,dv,dw,bl,dx,dy,dz,dA,dB,au,dC,av,dD,bm,z int32
var ac,dE,dF,dG,J,ad,dH,dI,dJ,ae,af,dK,e,X,dL,aw int32
var dM,ax,F,dN,dO,dP,bn,dQ,dR,dS,dT,dU,dV,dW,dX,dY int32
var bo,dZ,d0,d1,ay,d2,bp,ag,d3,d4,d5,az,d6,d7,aA,d8 int32
var d9,bq,ea,br,eb,bs,ec,ed,aB,ee,ef,eg,aC,K,eh,bt int32
var ei,ej,bu,bv,bw,bx,ek,el,em,aD,en,eo,ah,aE,ai,by int32
var bz,aF,ep,eq,aG,aH,aI,bA,bB,bC,aJ,bD,aK,er,es,G int32
var et,eu,ev,bE,bF,bG,ew,bH,ex,ey,Y,bI,bJ,bK,ez,eA int32
var eB,eC,eD,eE,eF,bL,eG,L,N,O,P,eH,eI,bM,eJ,bN int32
var eK,eL,aL,eM,i,j,eN,eO,eP,eQ,bO,eR,bP,eS,eT,aM int32
var eU,bQ,aN,o,A,B,C,eV,eW,eX,eY,aO,aP,eZ,e0,e1 int32
var e2,e3,e4,H,bR,e5,aj,e6,e7,s,e8,e9,bS,Q,ak,fa int32
var fb,fc,al,fd,fe,bT,ff,bU,bV,fg,R,bW,fh,am,fi,fj int32
var bX,fk,fl,bY,fm,bZ,fn,fo,fp,fq,fr,fs,ft,fu,aQ,fv int32
var fw,b0,fx,fy,b1,fz,b2,b3,fA,S,b4,fB,an,fC,fD,b5 int32
var fE,fF,fG,t,u,v,w,x,fH,fI,fJ,fK,fL,fM,fN,fO int32
var fP,fQ int32
var fR int64
_,_,_,_,_,_,_,_,_,_,_=dr,dv,d4,eV,e0,fo,fr,fF,fJ,fL,fN
c=0
b6=m.G0
b=b6-144
m.G0=b
*_i32(a,uint32(b)+140)=c
*_i32(a,uint32(b)+136)=c
*_i64(a,uint32(b)+128)=0
*_i32(a,uint32(b)+116)=c
*_i32(a,uint32(b)+112)=c
*_i32(a,uint32(b)+108)=c
*_i32(a,uint32(b)+104)=c
*_i32(a,uint32(b)+100)=c
*_i32(a,uint32(b)+96)=c
*_i32(a,uint32(b)+92)=c
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
*_i32(a,uint32(b)+88)=c
b7= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+76))=b+88
*_i32(a,uint32(b+72))=b+92
*_i32(a,uint32(b+68))=b+96
*_i32(a,uint32(b- -64))=b+100
*_i32(a,uint32(b+60))=b+112
*_i32(a,uint32(b+56))=b+116
*_i32(a,uint32(b+52))=b+140
*_i32(a,uint32(b+48))=b+104
*_i32(a,uint32(b)+44)=b+108
*_i32(a,uint32(b)+40)=b+128
*_i32(a,uint32(b)+36)=b+120
*_i32(a,uint32(b)+32)=b+124
b8=Fn11538(m,b7,9600550,b+32)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!= -1{goto B
}
C:m.G0=b+144
return
a:return
B:aR= *_i32(a,uint32(b)+116)
if aR==0{f=c
goto r
}
ca= *_i32(a,uint32(b)+112)
aS=Fn570(m,aR,ca,5)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aS!=0{f=aS
goto r
}
t=c
u=0
v=c
w=c
x=c
c:Fn19852(m,v)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
fI= *_i32(a,uint32(b)+136)
fJ=Fn17198(m,fI)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
fL=Fn17198(m,w)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN=Fn17198(m,x)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
Fn19175(m,t)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
Fn19451(m,u,219)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
goto C
r:fR= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+128)=fR& -65
cc= *_i32(a,uint32(b)+140)
k=Fn572(m,cc,4)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if k==0{goto D
}
ce= *_i32(a,uint32(b)+124)
cf= *_i32(a,uint32(b)+120)
p=Fn582(m,ce,cf,1,8685424)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if p!=0{goto E
}
aT=k
F:t=c
u=f
v=aT
w=0
x=c
goto c
E:d=Fn19206(m,p,b+136)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if d==0{goto G
}
aZ= *_i32(a,uint32(b)+100)
if aZ==0{D=c
goto s
}
co= *_i32(a,uint32(b)+96)
a0=Fn582(m,aZ,co,6,8437053)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if a0!=0{D=a0
goto s
}
t=d
u=f
v=k
w=p
x=0
goto c
D:aT=0
goto F
G:aU=Fn17917(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if aU==0{goto H
}
aV= *(*int32)(unsafe.Add(a,_consts[0]))
if aV==0{goto I
}
I=aV
J:aX=aU
K:ck= *_i32(a,uint32(I)+64)
Z=base.I32_rem_s(ck+1,int32(16))
*_i32(a,uint32(I)+64)=Z
cl= *_i32(a,uint32(I)+68)
if cl==Z{goto L
}
M: *_i32(a,uint32(I+Z<<2))=aX
aY=Fn17917(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if aY!=0{aX=aY
goto K
}
t=0
u=f
v=k
w=p
x=c
goto c
H:t=0
u=f
v=k
w=p
x=c
goto c
I:aW=Fn11492(m,1,72)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=aW
I=aW
goto J
L:cm=base.I32_rem_s(base.I32_extend8_s(Z+1),int32(16))
*_i32(a,uint32(I)+68)=cm
goto M
s:a1= *_i32(a,uint32(b)+92)
if a1!=0{goto N
}
T=c
O:U= *_i32(a,uint32(b)+136)
y= *_i32(a,uint32(b)+128)
cs=m.G0
q=cs-16
m.G0=q
a3=0
*_i32(a,uint32(q)+12)=a3
if d==a3{goto P
}
cw= *_i32(a,uint32(d)+16)
cx=Fn19065(m,cw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=22{goto Q
}
cC=Fn19198(m,d,2,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if U!=0{goto t
}
if cC==0{goto t
}
Fn17928(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn17929(m,9131698,239,8411007)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
ao=0
Fn17930(m,33,122,ao,ao)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
H=ao
e:m.G0=q+16
if H!=0{goto R
}
b1=Fn17917(m)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
if b1!=0{goto S
}
T: *_i32(a,uint32(l1)+8)=2
U:if T==0{t=d
u=f
v=k
w=p
x=D
goto c
}
u:fF=Fn17198(m,T)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
t=d
u=f
v=k
w=p
x=D
goto c
N:cq= *_i32(a,uint32(b)+88)
a2=Fn582(m,a1,cq,7,8437053)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if a2==0{t=d
u=f
v=k
w=p
x=D
goto c
}
T=a2
goto O
P:Fn17928(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn17929(m,9131698,228,8411007)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
a4=0
Fn17930(m,33,143,a4,a4)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
H=c
goto e
Q:Fn17928(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn17929(m,9131698,233,8411007)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
a5=0
Fn17930(m,33,113,a5,a5)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
H=c
goto e
t:if y&65536==0{goto h
}
cH=Fn19198(m,d,2,0)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if U==0{goto h
}
if cH!=0{goto h
}
Fn17928(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn17929(m,9131698,252,8411007)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
ap=0
Fn17930(m,33,118,ap,ap)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
H=ap
goto e
h:l=Fn19204(m,d)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if l!=0{goto V
}
W:Fn17928(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn17929(m,9131698,260,8411007)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
aq=0
Fn17930(m,33,123,aq,aq)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
H=aq
goto e
X:g=Fn19210(m,d,f,y)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if g==0{goto Y
}
if d!=0{goto Z
}
V=0
aa:if V==0{goto ab
}
cS= *_i32(a,uint32(V))
a7=cS
ac:if V==0{goto ad
}
cT= *_i32(a,uint32(V)+4)
a8=cT
ae:E=Fn19918(m,a7,a8)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if E==0{goto g
}
if y&32!=0{goto i
}
cV=Fn19826(m,q+12,f,4)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{goto g
}
cX=Fn19202(m,d)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
a9=y&8
if a9==0{goto af
}
ag:if g==0{goto ah
}
c1= *_i32(a,uint32(g))
ba=c1
ai:if ba<=0{goto i
}
W=0
aj:aa=0
if g==aa{ab=aa
goto j
}
if W<0{ab=aa
goto j
}
c2= *_i32(a,uint32(g))
if c2<=W{ab=aa
goto j
}
c3= *_i32(a,uint32(g)+4)
c4= *_i32(a,uint32(c3+W<<2))
ab=c4
j:c5= *_i32(a,uint32(q)+12)
c6=Fn19921(m,E,k,ab,c5)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6==0{goto ak
}
if a9==0{goto al
}
am:if y&8192==0{goto an
}
ao:df=Fn19905(m,E)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if 0<df{goto ap
}
bd= *_i32(a,uint32(E)+100)
Fn17928(m)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn17929(m,9131698,297,8411007)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if uint32(bd)<=103{goto aq
}
be=8646597
ar: *_i32(a,uint32(q))=be
Fn17930(m,33,117,8623306,q)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
g:bQ=0
as:aN=0
o=aN
A=aN
B=aN
C=bQ
d:if y&1!=0{goto at
}
au:Fn19920(m,E)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
Fn18829(m,C,9131698,354)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if o==0{goto k
}
if o==U{goto k
}
aO=o
av:aP=Fn17221(m,aO)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e0=Fn17198(m,aO)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if aP==0{goto k
}
if aP!=U{aO=aP
goto av
}
k:Fn19439(m,g)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3= *_i32(a,uint32(q)+12)
Fn19439(m,e3)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
H=A
goto e
V:if l==0{goto aw
}
cN= *_i32(a,uint32(l))
a6=cN
ax:if a6!=0{goto X
}
goto W
aw:a6= -1
goto ax
Y:H=0
goto e
Z:V=d+24
goto aa
ab:a7=0
goto ac
ad:a8=0
goto ae
i:h=Fn19191(m,d,U)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if h==0{goto g
}
bf=y&1
if bf!=0{goto ay
}
n=D
az:r=Fn18826(m,4096,9131698,319)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if r==0{goto aA
}
bj=Fn17207(m,h,r,4096)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if 0<bj{goto aB
}
aC:if bf==0{goto v
}
dy=Fn17476(m,n,D)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if dy!=0{goto v
}
Fn17928(m)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
Fn17929(m,9131698,331,8411007)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
au=0
Fn17930(m,33,129,au,au)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
o=h
A=au
B=n
C=r
goto d
af:cZ=Fn19826(m,q+12,cX,4)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ==0{goto g
}
goto ag
ah:ba= -1
goto ai
ak:Fn17928(m)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn17929(m,9131698,286,8411007)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
ar=0
Fn17930(m,33,524299,ar,ar)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bQ=ar
goto as
al:db=Fn19930(m,E,8750460)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db==0{goto g
}
goto am
an:dd= *_i32(a,uint32(d)+20)
de= *_i32(a,uint32(dd)+12)
*_i32(a,uint32(E)+12)=de
goto ao
ap:bb=W+1
if g==0{goto aD
}
dh= *_i32(a,uint32(g))
bc=dh
aE:if bc<=bb{goto i
}
W=bb
goto aj
aD:bc= -1
goto aE
aq:dk= *_i32(a,uint32(bd<<2)+uint32(_consts[1]))
be=dk
goto ar
ay:as=Fn17197(m,24127388)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if as==0{goto aF
}
bh=0
dr=Fn17205(m,as,130,bh,bh)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
n=as
goto az
aF:Fn17928(m)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn17929(m,9131698,311,8411007)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
at=0
Fn17930(m,33,524320,at,at)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
bg=0
o=h
A=bg
B=bg
C=at
goto d
aA:bi=0
o=h
A=bi
B=n
C=bi
goto d
aB:bk=bj
aG:if n!=0{goto aH
}
aI:bl=Fn17207(m,h,r,4096)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if 0<bl{bk=bl
goto aG
}
goto aC
aH:dv=Fn17210(m,n,r,bk)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto aI
v:av=1
if y&4!=0{o=h
A=av
B=n
C=r
goto d
}
if l==0{goto aJ
}
dD= *_i32(a,uint32(l))
bm=dD
aK:if bm<=0{o=h
A=av
B=n
C=r
goto d
}
z=0
aL:ac=0
if l==ac{J=ac
goto l
}
if z<0{J=ac
goto l
}
dE= *_i32(a,uint32(l))
if dE<=z{J=ac
goto l
}
dF= *_i32(a,uint32(l)+4)
dG= *_i32(a,uint32(dF+z<<2))
J=dG
l:ad=0
if g==ad{ae=ad
goto m
}
if z<0{ae=ad
goto m
}
dH= *_i32(a,uint32(g))
if dH<=z{ae=ad
goto m
}
dI= *_i32(a,uint32(g)+4)
dJ= *_i32(a,uint32(dI+z<<2))
ae=dJ
m:af=0
dK=m.G0
e=dK-96
m.G0=e
*_i32(a,uint32(e)+88)=af
if d!=0{goto aM
}
X=af
aN:if X==0{goto aO
}
dL= *_i32(a,uint32(X))
aw=dL
aP:if X==0{goto aQ
}
dM= *_i32(a,uint32(X)+4)
ax=dM
aR:F=Fn17984(m)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if F==0{goto aS
}
dR= *_i32(a,uint32(d)+16)
dS=Fn19065(m,dR)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS==22{goto w
}
dU= *_i32(a,uint32(d)+16)
dV=Fn19065(m,dU)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV==24{goto w
}
Fn17928(m)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn17929(m,9122206,1060,8411249)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
bo=0
Fn17930(m,33,114,bo,bo)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
i=0
j=af
b:eN= *_i32(a,uint32(e)+88)
Fn18829(m,eN,9122206,1147)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
Fn17985(m,F)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn17981(m,i)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
m.G0=e+96
if 0<j{goto aT
}
Fn17928(m)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
Fn17929(m,9131698,343,8411007)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
aM=0
Fn17930(m,33,105,aM,aM)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
o=h
A=aM
B=n
C=r
goto d
aJ:bm= -1
goto aK
aM:X=d+24
goto aN
aO:aw=0
goto aP
aQ:ax=0
goto aR
aS:Fn17928(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn17929(m,9122206,1055,8411249)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
bn=0
Fn17930(m,33,524294,bn,bn)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
i=0
j=af
goto b
w:d0= *_i32(a,uint32(J)+8)
d1= *_i32(a,uint32(d0))
ay=Fn19065(m,d1)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if h==0{goto x
}
bp=h
aU:ag=Fn17222(m,bp,520)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if ag==0{goto x
}
d4=Fn17205(m,ag,120,0,e+92)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
az= *_i32(a,uint32(e)+92)
if az==0{goto aV
}
if az==0{goto aW
}
d9= *_i32(a,uint32(az))
bq=d9
aX:ea= *_i32(a,uint32(bq))
if ay==ea{goto y
}
br= *_i32(a,uint32(e)+92)
if br==0{goto aY
}
eb= *_i32(a,uint32(br))
bs=eb
aZ:ec= *_i32(a,uint32(bs)+4)
if ay==ec{goto y
}
if ag==0{goto a0
}
ed= *_i32(a,uint32(ag)+44)
aB=ed
a1:if aB!=0{bp=aB
goto aU
}
x:Fn17928(m)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
Fn17929(m,9122206,1069,8411249)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
aL=0
Fn17930(m,33,108,aL,aL)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
i=0
j=aL
goto b
a2:ee= *_i32(a,uint32(e)+92)
ef=Fn17999(m,F,ee)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if ef==0{goto n
}
aC=0
K= *_i32(a,uint32(J)+12)
if K==aC{Y=aC
goto o
}
if K==0{goto a3
}
eh= *_i32(a,uint32(K))
bt=eh
a4:if bt==0{Y=aC
goto o
}
ei=Fn17994(m,F,e+16,e+12)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei==0{goto n
}
bu=108
bv=1106
bw=0
bx=Fn19807(m,K,51,-1)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if bx<0{goto p
}
el=Fn19808(m,K,bx)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
aD=Fn19816(m,el,0)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if aD==0{goto p
}
eo= *_i32(a,uint32(aD))
if eo!=4{goto p
}
ah=0
aE= *_i32(a,uint32(aD)+4)
if aE==ah{L=ah
N=bw
O=bu
P=bv
goto f
}
ai= -1
by=101
bz=1110
aF= *_i32(a,uint32(aE))
ep= *_i32(a,uint32(e)+12)
if aF!=ep{L=ah
N=ai
O=by
P=bz
goto f
}
eq= *_i32(a,uint32(aE)+8)
aG=0
if aF==aG{aK=aG
goto z
}
aH=eq
aI=e+16
bA=aF
a5:bB=int32(*_u8(a,uint32(aH)))
bC=int32(*_u8(a,uint32(aI)))
if bB==bC{goto a6
}
aK=bB-bC
z:if aK!=0{L=ah
N=ai
O=by
P=bz
goto f
}
er=Fn19057(m,ay)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
G=Fn18003(m,aw,er,ax)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if G==0{goto n
}
eu=Fn17991(m,F,G)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if eu==0{goto a7
}
bE=524301
bF=1124
bG=Fn17089(m,K,e+88,24340608)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if bG<=0{L=G
N=ai
O=bE
P=bF
goto f
}
bH= *_i32(a,uint32(e)+88)
if bH==0{L=G
N=ai
O=bE
P=bF
goto f
}
ex=Fn17992(m,F,bH,bG)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if ex!=0{Y=G
goto o
}
i=G
j=0
goto b
aV:Fn17928(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn17929(m,9122206,1074,8411249)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
aA=0
Fn17930(m,33,786691,aA,aA)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
i=0
j=aA
goto b
y:goto a2
aW:bq=0
goto aX
aY:bs=0
goto aZ
a0:aB=0
goto a1
n:bN=0
i=bN
j=bN
goto b
f:Fn17928(m)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
Fn17929(m,9122206,P,8411249)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
bM=0
Fn17930(m,33,O,bM,bM)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
i=L
j=N
goto b
p:L=0
N=bw
O=bu
P=bv
goto f
o:bI= *_i32(a,uint32(J)+20)
bJ= -1
bK=Fn19828(m,ae)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if bK==0{i=Y
j=bJ
goto b
}
eA= *_i32(a,uint32(bI)+8)
eB= *_i32(a,uint32(bI))
eC=Fn18605(m,F,eA,eB,bK,aw,ax)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if 0<eC{goto a8
}
Fn17928(m)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
Fn17929(m,9122206,1141,8411249)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
bL=0
Fn17930(m,33,105,bL,bL)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
i=Y
j=bJ
goto b
a3:bt= -1
goto a4
a6:aJ=1
bD=bA-aJ
if bD!=0{aH=aH+aJ
aI=aI+aJ
bA=bD
goto a5
}
aK=aG
goto z
a7:i=G
j=0
goto b
a8:i=Y
j=1
goto b
aT:bO=z+1
if l==0{goto a9
}
eR= *_i32(a,uint32(l))
bP=eR
ba:if bO<bP{z=bO
goto aL
}
o=h
A=av
B=n
C=r
goto d
a9:bP= -1
goto ba
at:eV=Fn17198(m,B)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto au
R: *_i32(a,uint32(l1)+8)=3
bR= *_i32(a,uint32(b)+108)
if bR==0{goto U
}
e5= *_i32(a,uint32(b)+104)
aj=Fn582(m,bR,e5,3,8437053)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if aj!=0{goto bb
}
ft= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b))=ft
Fn10898(m,0,2,8843764,b)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
A:if T==0{t=d
u=f
v=k
w=p
x=D
goto c
}
aQ=0
fv=Fn19121(m,11774,9371544,T,d,aQ,aQ,aQ)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
if fv!=0{goto u
}
b0=0
Fn10898(m,b0,2,8945123,b0)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
Fn492(m)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto u
bb:e7= *_i32(a,uint32(b)+128)
s=Fn19210(m,d,f,e7)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if s!=0{goto bc
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
Fn492(m)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
fr=Fn17198(m,aj)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto A
bc:if s==0{goto bd
}
e9= *_i32(a,uint32(s))
bS=e9
be:if 0<bS{goto bf
}
bg:Fn19439(m,s)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo=Fn17198(m,aj)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
goto A
bd:bS= -1
goto be
bf:Q=c
bh:ak=0
if s==ak{al=ak
goto q
}
if Q<0{al=ak
goto q
}
fa= *_i32(a,uint32(s))
if fa<=Q{al=ak
goto q
}
fb= *_i32(a,uint32(s)+4)
fc= *_i32(a,uint32(fb+Q<<2))
al=fc
q:fd=Fn19141(m,aj,al)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if fd==0{goto bi
}
bj:bY=Q+1
if s==0{goto bk
}
fm= *_i32(a,uint32(s))
bZ=fm
bl:if bY<bZ{Q=bY
goto bh
}
goto bg
bi:bT=Fn17917(m)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if bT!=0{goto bm
}
bn: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
*_i32(a,uint32(b)+16)=Q
Fn10898(m,0,2,9097958,b+16)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
goto bj
bm:bU= *(*int32)(unsafe.Add(a,_consts[0]))
if bU==0{goto bo
}
R=bU
bp:bW=bT
bq:fh= *_i32(a,uint32(R)+64)
am=base.I32_rem_s(fh+1,int32(16))
*_i32(a,uint32(R)+64)=am
fi= *_i32(a,uint32(R)+68)
if fi==am{goto br
}
bs: *_i32(a,uint32(R+am<<2))=bW
bX=Fn17917(m)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if bX!=0{bW=bX
goto bq
}
goto bn
bo:bV=Fn11492(m,1,72)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=bV
R=bV
goto bp
br:fj=base.I32_rem_s(base.I32_extend8_s(am+1),int32(16))
*_i32(a,uint32(R)+68)=fj
goto bs
bk:bZ= -1
goto bl
S:b2= *(*int32)(unsafe.Add(a,_consts[0]))
if b2==0{goto bt
}
S=b2
bu:b4=b1
bv:fB= *_i32(a,uint32(S)+64)
an=base.I32_rem_s(fB+1,int32(16))
*_i32(a,uint32(S)+64)=an
fC= *_i32(a,uint32(S)+68)
if fC==an{goto bw
}
bx: *_i32(a,uint32(S+an<<2))=b4
b5=Fn17917(m)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if b5!=0{b4=b5
goto bv
}
goto T
bt:b3=Fn11492(m,1,72)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=b3
S=b3
goto bu
bw:fD=base.I32_rem_s(base.I32_extend8_s(an+1),int32(16))
*_i32(a,uint32(S)+68)=fD
goto bx
}
func Fn2990(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej int64
var ek,el,em,en,eo,ep,eq,aB,aC,aD,aE,aF,aG,aH,aI,aJ int64
var aK,er,aL,k,l,aM,aN,K,es,aO,L,aP,aQ,et,aR,aS int64
var aT,N,eu,aU,O,aV,aW,ev,aX,aY,aZ,P,ew,a0,Q,a1 int64
var a2,ex,a3,a4,a5,R,ey,a6,S,T,U,V,W,X,Y,Z int64
var aa,ez,n,o,a7,eA,a8,eB,a9,eC,ba,eD,bb,eE,bc,eF int64
var eG,bd,be,bf,bg,bh,bi,eH,eI,bj,bk,bl,bm,bn,bo,bp int64
var bq,br,bs,eJ,bt,p,q,bu,bv,bw,eK,bx,by,bz,bA,eL int64
var bB,bC,bD,bE,eM,bF,bG,bH,bI,eN,bJ,bK,bL,bM,eO,bN int64
var bO,bP,bQ,eP,bR,bS,bT,bU,eQ,bV,bW,eR,eS,eT,eU,eV int64
var eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,bX,bY,bZ,b0,b1 int64
var b2,b3,b4,b5,b6,e7,b7,r,s,b8,b9,ab,e8,ca,ac,cb int64
var cc,e9,cd,ce,cf,ad,fa,cg,ae,ch,ci,fb,cj,ck,cl,af int64
var fc,cm,ag,cn,co,fd,cp,cq,cr,ah,fe,cs,ai,aj,ak,al int64
var am,an,ao,ap,aq,ff,t,u,fg,fh,fi,fj,fk,fl,fm,fn int64
var fo,fp,fq,fr,fs,ft,fu,ct,cu,cv,cw,cx,cy,cz,cA,cB int64
var cC,fv,cD,v,w,cE,cF,cG,fw,cH,cI,cJ,cK,fx,cL,cM int64
var cN,cO,fy,cP,cQ,cR,cS,fz,cT,cU,cV,cW,fA,cX,cY,cZ int64
var c0,fB,c1,c2,c3,c4,fC,c5,c6,fD,fE,fF,fG,fH,fI,fJ int64
var fK int64
var F,G,fL,ar,c7,f,as,c8,c9,at,da,fM,x,db,au,B int32
var dc,g,dd,b,de,df,dg,dh,di,dj,dk,dl,dm,dn,H,do int32
var dp,dq,av,h,dr,c,ds,dt,du,dv,dw,dx,dy,dz,dA,fN int32
var A,dB,dC,dD,aw,ax,dE,fO,y,dF,ay,C,dG,i,dH,d int32
var dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,az,I,dS,D,dT,e int32
var j,dU,dV,dW,dX,dY,dZ,d0,d1,d2,fP,J,z,E,d3,aA int32
if l1!=0{goto b
}
c:return
b:d4= *_i64(a,uint32(l0)+528)
*_i64(a,uint32(l0)+528)=d4+base.I64_extend_i32_u(l2)
F= *_i32(a,uint32(l0)+512)
G=256-F
if uint32(l2)<=uint32(G){goto d
}
ar=l2+l1
c7= *_i32(a,uint32(l0)+560)
if c7!=0{goto e
}
f=l0- -64
f:if F!=0{goto g
}
A=l1
h:dB=ar-A
if 257<=dB{goto i
}
E=dB
d3=A
j:if E==0{aA=E
goto a
}
base.MemoryCopy(m,l0+256,d3,E)
aA=E
a: *_i32(a,uint32(l0)+512)=aA
goto c
d:if l2!=0{goto k
}
l:fL= *_i32(a,uint32(l0)+512)
aA=fL+l2
goto a
k:base.MemoryCopy(m,F+l0+256,l1,l2)
goto l
e:f=c7
goto f
g:as=l0+256
if G!=0{goto m
}
n:c8= *_i32(a,uint32(l0)+520)
c9=f+c8<<3
at= *_i32(a,uint32(l0)+536)
da=at-c8
if 5<=uint32(da){goto o
}
fM= *_i32(a,uint32(l0)+540)
x=f+fM
db=c9
au=as
B=da
dc=4
p:if B==0{goto q
}
ej= *_i64(a,uint32(l0)+48)
ek= *_i64(a,uint32(l0)+56)
el= *_i64(a,uint32(l0))
em= *_i64(a,uint32(l0)+8)
en= *_i64(a,uint32(l0)+32)
eo= *_i64(a,uint32(l0)+40)
ep= *_i64(a,uint32(l0)+16)
eq= *_i64(a,uint32(l0)+24)
g=db
dd=B
b=au
aB=el
aC=em
aD=en
aE=eo
aF=ep
aG=eq
aH=ek
aI=ej
r:aJ= *_i64(a,uint32(b))
aK=aC+aJ
*_i64(a,uint32(l0)+8)=aK
er= *_i64(a,uint32(g))
aL=aJ^er
k=4294967295
l=32
aM=aL&k*int64(uint64(aL)>>(uint(l)%64))+aB
*_i64(a,uint32(l0))=aM
de=8
aN= *_i64(a,uint32(b+de))
K=aM+aN
*_i64(a,uint32(l0))=K
df=g+de
es= *_i64(a,uint32(df))
aO=aN^es
L=aO&k*int64(uint64(aO)>>(uint(l)%64))+aK
*_i64(a,uint32(l0)+8)=L
dg=16
aP= *_i64(a,uint32(b+dg))
aQ=aG+aP
*_i64(a,uint32(l0)+24)=aQ
et= *_i64(a,uint32(g+dg))
aR=aP^et
aS=aR&k*int64(uint64(aR)>>(uint(l)%64))+aF
*_i64(a,uint32(l0)+16)=aS
dh=24
aT= *_i64(a,uint32(b+dh))
N=aS+aT
*_i64(a,uint32(l0)+16)=N
eu= *_i64(a,uint32(g+dh))
aU=aT^eu
O=aU&k*int64(uint64(aU)>>(uint(l)%64))+aQ
*_i64(a,uint32(l0)+24)=O
di=32
aV= *_i64(a,uint32(b+di))
aW=aE+aV
*_i64(a,uint32(l0)+40)=aW
ev= *_i64(a,uint32(g+di))
aX=aV^ev
aY=aX&k*int64(uint64(aX)>>(uint(l)%64))+aD
*_i64(a,uint32(l0)+32)=aY
dj=40
aZ= *_i64(a,uint32(b+dj))
P=aY+aZ
*_i64(a,uint32(l0)+32)=P
ew= *_i64(a,uint32(g+dj))
a0=aZ^ew
Q=a0&k*int64(uint64(a0)>>(uint(l)%64))+aW
*_i64(a,uint32(l0)+40)=Q
dk=48
a1= *_i64(a,uint32(b+dk))
a2=aH+a1
*_i64(a,uint32(l0)+56)=a2
ex= *_i64(a,uint32(g+dk))
a3=a1^ex
a4=a3&k*int64(uint64(a3)>>(uint(l)%64))+aI
*_i64(a,uint32(l0)+48)=a4
dl=56
a5= *_i64(a,uint32(b+dl))
R=a4+a5
*_i64(a,uint32(l0)+48)=R
ey= *_i64(a,uint32(g+dl))
a6=a5^ey
S=a6&k*int64(uint64(a6)>>(uint(l)%64))+a2
*_i64(a,uint32(l0)+56)=S
dm=dd-1
if dm!=0{g=df
dd=dm
b=b- -64
aB=K
aC=L
aD=P
aE=Q
aF=N
aG=O
aH=S
aI=R
goto r
}
T=K
U=L
V=P
W=Q
X=N
Y=O
Z=S
aa=R
s:ez= *_i64(a,uint32(x))
n=47
o=2654435761
a7=(ez^int64(uint64(T)>>(uint(n)%64))^T)*o
*_i64(a,uint32(l0))=a7
eA= *_i64(a,uint32(x)+8)
a8=(eA^int64(uint64(U)>>(uint(n)%64))^U)*o
*_i64(a,uint32(l0)+8)=a8
eB= *_i64(a,uint32(x)+16)
a9=(eB^int64(uint64(X)>>(uint(n)%64))^X)*o
*_i64(a,uint32(l0)+16)=a9
eC= *_i64(a,uint32(x)+24)
ba=(eC^int64(uint64(Y)>>(uint(n)%64))^Y)*o
*_i64(a,uint32(l0)+24)=ba
eD= *_i64(a,uint32(x)+32)
bb=(eD^int64(uint64(V)>>(uint(n)%64))^V)*o
*_i64(a,uint32(l0)+32)=bb
eE= *_i64(a,uint32(x)+40)
bc=(eE^int64(uint64(W)>>(uint(n)%64))^W)*o
*_i64(a,uint32(l0)+40)=bc
eF= *_i64(a,uint32(x)+48)
*_i64(a,uint32(l0)+48)=(eF^int64(uint64(aa)>>(uint(n)%64))^aa)*o
eG= *_i64(a,uint32(x)+56)
*_i64(a,uint32(l0)+56)=(eG^int64(uint64(Z)>>(uint(n)%64))^Z)*o
dn=au+B<<6
H=dc-B
if uint32(at)<=uint32(H){db=f
au=dn
B=at
dc=H
goto p
}
do=0
*_i32(a,uint32(l0)+520)=do
if H==do{goto t
}
dp=f
bd=a7
be=a8
bf=bb
bg=bc
bh=a9
bi=ba
dq=dn
av=H
u:eH= *_i64(a,uint32(l0)+48)
eI= *_i64(a,uint32(l0)+56)
h=dp
dr=av
bj=bd
bk=be
bl=bf
bm=bg
bn=bh
bo=bi
bp=eH
bq=eI
c=dq
v:br= *_i64(a,uint32(c))
bs=bk+br
*_i64(a,uint32(l0)+8)=bs
eJ= *_i64(a,uint32(h))
bt=br^eJ
p=4294967295
q=32
bu=bt&p*int64(uint64(bt)>>(uint(q)%64))+bj
*_i64(a,uint32(l0))=bu
ds=8
bv= *_i64(a,uint32(c+ds))
bw=bu+bv
*_i64(a,uint32(l0))=bw
dt=h+ds
eK= *_i64(a,uint32(dt))
bx=bv^eK
by=bx&p*int64(uint64(bx)>>(uint(q)%64))+bs
*_i64(a,uint32(l0)+8)=by
du=16
bz= *_i64(a,uint32(c+du))
bA=bo+bz
*_i64(a,uint32(l0)+24)=bA
eL= *_i64(a,uint32(h+du))
bB=bz^eL
bC=bB&p*int64(uint64(bB)>>(uint(q)%64))+bn
*_i64(a,uint32(l0)+16)=bC
dv=24
bD= *_i64(a,uint32(c+dv))
bE=bC+bD
*_i64(a,uint32(l0)+16)=bE
eM= *_i64(a,uint32(h+dv))
bF=bD^eM
bG=bF&p*int64(uint64(bF)>>(uint(q)%64))+bA
*_i64(a,uint32(l0)+24)=bG
dw=32
bH= *_i64(a,uint32(c+dw))
bI=bm+bH
*_i64(a,uint32(l0)+40)=bI
eN= *_i64(a,uint32(h+dw))
bJ=bH^eN
bK=bJ&p*int64(uint64(bJ)>>(uint(q)%64))+bl
*_i64(a,uint32(l0)+32)=bK
dx=40
bL= *_i64(a,uint32(c+dx))
bM=bK+bL
*_i64(a,uint32(l0)+32)=bM
eO= *_i64(a,uint32(h+dx))
bN=bL^eO
bO=bN&p*int64(uint64(bN)>>(uint(q)%64))+bI
*_i64(a,uint32(l0)+40)=bO
dy=48
bP= *_i64(a,uint32(c+dy))
bQ=bq+bP
*_i64(a,uint32(l0)+56)=bQ
eP= *_i64(a,uint32(h+dy))
bR=bP^eP
bS=bR&p*int64(uint64(bR)>>(uint(q)%64))+bp
*_i64(a,uint32(l0)+48)=bS
dz=56
bT= *_i64(a,uint32(c+dz))
bU=bS+bT
*_i64(a,uint32(l0)+48)=bU
eQ= *_i64(a,uint32(h+dz))
bV=bT^eQ
bW=bV&p*int64(uint64(bV)>>(uint(q)%64))+bQ
*_i64(a,uint32(l0)+56)=bW
dA=dr-1
if dA!=0{h=dt
dr=dA
bj=bw
bk=by
bl=bM
bm=bO
bn=bE
bo=bG
bp=bU
bq=bW
c=c- -64
goto v
}
fN= *_i32(a,uint32(l0)+520)
*_i32(a,uint32(l0)+520)=fN+av
t: *_i32(a,uint32(l0)+512)=0
A=l1+G
goto h
m:base.MemoryCopy(m,F+as,l1,G)
goto n
o:d5= *_i64(a,uint32(l0))
d6= *_i64(a,uint32(l0)+8)
d7= *_i64(a,uint32(l0)+32)
d8= *_i64(a,uint32(l0)+40)
d9= *_i64(a,uint32(l0)+16)
ea= *_i64(a,uint32(l0)+24)
dp=c9
bd=d5
be=d6
bf=d7
bg=d8
bh=d9
bi=ea
dq=as
av=4
goto u
q:eb= *_i64(a,uint32(l0)+56)
ec= *_i64(a,uint32(l0)+48)
ed= *_i64(a,uint32(l0)+40)
ee= *_i64(a,uint32(l0)+32)
ef= *_i64(a,uint32(l0)+24)
eg= *_i64(a,uint32(l0)+16)
eh= *_i64(a,uint32(l0)+8)
ei= *_i64(a,uint32(l0))
T=ei
U=eh
V=ee
W=ed
X=eg
Y=ef
Z=eb
aa=ec
goto s
i:dC= *_i32(a,uint32(l0)+520)
dD=f+dC<<3
aw=int32(uint32(A^-1+ar)>>6)
ax= *_i32(a,uint32(l0)+536)
dE=ax-dC
if uint32(aw)<uint32(dE){goto w
}
fO= *_i32(a,uint32(l0)+540)
y=f+fO
dF=dD
ay=A
C=dE
dG=aw
x:if C==0{goto y
}
eZ= *_i64(a,uint32(l0)+48)
e0= *_i64(a,uint32(l0)+56)
e1= *_i64(a,uint32(l0))
e2= *_i64(a,uint32(l0)+8)
e3= *_i64(a,uint32(l0)+32)
e4= *_i64(a,uint32(l0)+40)
e5= *_i64(a,uint32(l0)+16)
e6= *_i64(a,uint32(l0)+24)
i=dF
dH=C
d=ay
bX=e2
bY=e5
bZ=e4
b0=eZ
b1=e6
b2=e3
b3=e1
b4=e0
z:b5= *_i64(a,uint32(d))
b6=bX+b5
*_i64(a,uint32(l0)+8)=b6
e7= *_i64(a,uint32(i))
b7=b5^e7
r=4294967295
s=32
b8=b7&r*int64(uint64(b7)>>(uint(s)%64))+b3
*_i64(a,uint32(l0))=b8
dI=8
b9= *_i64(a,uint32(d+dI))
ab=b8+b9
*_i64(a,uint32(l0))=ab
dJ=i+dI
e8= *_i64(a,uint32(dJ))
ca=b9^e8
ac=ca&r*int64(uint64(ca)>>(uint(s)%64))+b6
*_i64(a,uint32(l0)+8)=ac
dK=16
cb= *_i64(a,uint32(d+dK))
cc=b1+cb
*_i64(a,uint32(l0)+24)=cc
e9= *_i64(a,uint32(i+dK))
cd=cb^e9
ce=cd&r*int64(uint64(cd)>>(uint(s)%64))+bY
*_i64(a,uint32(l0)+16)=ce
dL=24
cf= *_i64(a,uint32(d+dL))
ad=ce+cf
*_i64(a,uint32(l0)+16)=ad
fa= *_i64(a,uint32(i+dL))
cg=cf^fa
ae=cg&r*int64(uint64(cg)>>(uint(s)%64))+cc
*_i64(a,uint32(l0)+24)=ae
dM=32
ch= *_i64(a,uint32(d+dM))
ci=bZ+ch
*_i64(a,uint32(l0)+40)=ci
fb= *_i64(a,uint32(i+dM))
cj=ch^fb
ck=cj&r*int64(uint64(cj)>>(uint(s)%64))+b2
*_i64(a,uint32(l0)+32)=ck
dN=40
cl= *_i64(a,uint32(d+dN))
af=ck+cl
*_i64(a,uint32(l0)+32)=af
fc= *_i64(a,uint32(i+dN))
cm=cl^fc
ag=cm&r*int64(uint64(cm)>>(uint(s)%64))+ci
*_i64(a,uint32(l0)+40)=ag
dO=48
cn= *_i64(a,uint32(d+dO))
co=b4+cn
*_i64(a,uint32(l0)+56)=co
fd= *_i64(a,uint32(i+dO))
cp=cn^fd
cq=cp&r*int64(uint64(cp)>>(uint(s)%64))+b0
*_i64(a,uint32(l0)+48)=cq
dP=56
cr= *_i64(a,uint32(d+dP))
ah=cq+cr
*_i64(a,uint32(l0)+48)=ah
fe= *_i64(a,uint32(i+dP))
cs=cr^fe
ai=cs&r*int64(uint64(cs)>>(uint(s)%64))+co
*_i64(a,uint32(l0)+56)=ai
dQ=dH-1
if dQ!=0{i=dJ
dH=dQ
d=d- -64
bX=ac
bY=ad
bZ=ag
b0=ah
b1=ae
b2=af
b3=ab
b4=ai
goto z
}
aj=ac
ak=ad
al=ag
am=ah
an=ae
ao=af
ap=ab
aq=ai
A:ff= *_i64(a,uint32(y))
t=47
u=2654435761
*_i64(a,uint32(l0))=(ff^int64(uint64(ap)>>(uint(t)%64))^ap)*u
fg= *_i64(a,uint32(y)+8)
*_i64(a,uint32(l0)+8)=(fg^int64(uint64(aj)>>(uint(t)%64))^aj)*u
fh= *_i64(a,uint32(y)+16)
*_i64(a,uint32(l0)+16)=(fh^int64(uint64(ak)>>(uint(t)%64))^ak)*u
fi= *_i64(a,uint32(y)+24)
*_i64(a,uint32(l0)+24)=(fi^int64(uint64(an)>>(uint(t)%64))^an)*u
fj= *_i64(a,uint32(y)+32)
*_i64(a,uint32(l0)+32)=(fj^int64(uint64(ao)>>(uint(t)%64))^ao)*u
fk= *_i64(a,uint32(y)+40)
*_i64(a,uint32(l0)+40)=(fk^int64(uint64(al)>>(uint(t)%64))^al)*u
fl= *_i64(a,uint32(y)+48)
*_i64(a,uint32(l0)+48)=(fl^int64(uint64(am)>>(uint(t)%64))^am)*u
fm= *_i64(a,uint32(y)+56)
*_i64(a,uint32(l0)+56)=(fm^int64(uint64(aq)>>(uint(t)%64))^aq)*u
dR=ay+C<<6
az=dG-C
if uint32(ax)<=uint32(az){dF=f
ay=dR
C=ax
dG=az
goto x
}
*_i32(a,uint32(l0)+520)=0
I=dR
dS=f
D=az
B:if D!=0{goto C
}
J=I
D:z=J+ -64
fD= *_i64(a,uint32(z)+56)
*_i64(a,uint32(l0)+504)=fD
fE= *_i64(a,uint32(z)+48)
*_i64(a,uint32(l0)+496)=fE
fF= *_i64(a,uint32(z)+40)
*_i64(a,uint32(l0)+488)=fF
fG= *_i64(a,uint32(z)+32)
*_i64(a,uint32(l0)+480)=fG
fH= *_i64(a,uint32(z)+24)
*_i64(a,uint32(l0)+472)=fH
fI= *_i64(a,uint32(z)+16)
*_i64(a,uint32(l0)+464)=fI
fJ= *_i64(a,uint32(z)+8)
*_i64(a,uint32(l0)+456)=fJ
fK= *_i64(a,uint32(z))
*_i64(a,uint32(l0)+448)=fK
E=ar-J
d3=J
goto j
w:I=A
dS=dD
D=aw
goto B
y:eR= *_i64(a,uint32(l0))
eS= *_i64(a,uint32(l0)+56)
eT= *_i64(a,uint32(l0)+48)
eU= *_i64(a,uint32(l0)+40)
eV= *_i64(a,uint32(l0)+32)
eW= *_i64(a,uint32(l0)+24)
eX= *_i64(a,uint32(l0)+16)
eY= *_i64(a,uint32(l0)+8)
aj=eY
ak=eX
al=eU
am=eT
an=eW
ao=eV
ap=eR
aq=eS
goto A
C:fn= *_i64(a,uint32(l0)+48)
fo= *_i64(a,uint32(l0)+56)
fp= *_i64(a,uint32(l0))
fq= *_i64(a,uint32(l0)+8)
fr= *_i64(a,uint32(l0)+32)
fs= *_i64(a,uint32(l0)+40)
ft= *_i64(a,uint32(l0)+16)
fu= *_i64(a,uint32(l0)+24)
dT=D
e=I
ct=fu
cu=ft
cv=fq
cw=fp
cx=fs
cy=fr
cz=fn
cA=fo
j=dS
E:cB= *_i64(a,uint32(e))
cC=cv+cB
*_i64(a,uint32(l0)+8)=cC
fv= *_i64(a,uint32(j))
cD=cB^fv
v=4294967295
w=32
cE=cD&v*int64(uint64(cD)>>(uint(w)%64))+cw
*_i64(a,uint32(l0))=cE
dU=8
cF= *_i64(a,uint32(e+dU))
cG=cE+cF
*_i64(a,uint32(l0))=cG
dV=j+dU
fw= *_i64(a,uint32(dV))
cH=cF^fw
cI=cH&v*int64(uint64(cH)>>(uint(w)%64))+cC
*_i64(a,uint32(l0)+8)=cI
dW=16
cJ= *_i64(a,uint32(e+dW))
cK=ct+cJ
*_i64(a,uint32(l0)+24)=cK
fx= *_i64(a,uint32(j+dW))
cL=cJ^fx
cM=cL&v*int64(uint64(cL)>>(uint(w)%64))+cu
*_i64(a,uint32(l0)+16)=cM
dX=24
cN= *_i64(a,uint32(e+dX))
cO=cM+cN
*_i64(a,uint32(l0)+16)=cO
fy= *_i64(a,uint32(j+dX))
cP=cN^fy
cQ=cP&v*int64(uint64(cP)>>(uint(w)%64))+cK
*_i64(a,uint32(l0)+24)=cQ
dY=32
cR= *_i64(a,uint32(e+dY))
cS=cx+cR
*_i64(a,uint32(l0)+40)=cS
fz= *_i64(a,uint32(j+dY))
cT=cR^fz
cU=cT&v*int64(uint64(cT)>>(uint(w)%64))+cy
*_i64(a,uint32(l0)+32)=cU
dZ=40
cV= *_i64(a,uint32(e+dZ))
cW=cU+cV
*_i64(a,uint32(l0)+32)=cW
fA= *_i64(a,uint32(j+dZ))
cX=cV^fA
cY=cX&v*int64(uint64(cX)>>(uint(w)%64))+cS
*_i64(a,uint32(l0)+40)=cY
d0=48
cZ= *_i64(a,uint32(e+d0))
c0=cA+cZ
*_i64(a,uint32(l0)+56)=c0
fB= *_i64(a,uint32(j+d0))
c1=cZ^fB
c2=c1&v*int64(uint64(c1)>>(uint(w)%64))+cz
*_i64(a,uint32(l0)+48)=c2
d1=56
c3= *_i64(a,uint32(e+d1))
c4=c2+c3
*_i64(a,uint32(l0)+48)=c4
fC= *_i64(a,uint32(j+d1))
c5=c3^fC
c6=c5&v*int64(uint64(c5)>>(uint(w)%64))+c0
*_i64(a,uint32(l0)+56)=c6
d2=dT-1
if d2!=0{dT=d2
e=e- -64
ct=cQ
cu=cO
cv=cI
cw=cG
cx=cY
cy=cW
cz=c4
cA=c6
j=dV
goto E
}
fP= *_i32(a,uint32(l0)+520)
*_i32(a,uint32(l0)+520)=fP+D
J=I+D<<6
goto D
}
func Fn3263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var v,by,c,bz,al,bA,am,bB,an,bC,ao,ap,L,aq,bD,ar int32
var d,bE,as,bF,at,bG,bH,bI,au,bJ,N,av,bK,aw,bL,O int32
var ax,bM,bN,bO,bP,bQ,ay,P,x,az,e,bR,p,bS,bT,bU int32
var bV,bW,bX,bY,bZ,b0,b1,Q,aA,b2,y,R,aB,b3,S,T int32
var f,b4,U,b5,aC,aD,b6,b7,b8,b9,ca,cb,cc,r,cd,V int32
var ce,cf,aE,aF,cg,ch,aG,ci,cj,aH,ck,cl,cm,cn,co,o int32
var cp,cq,cr,b,aI,cs,ct,aJ,cu,aK,cv,s,cw,aL,cx,aM int32
var aN,aO,W,cy,X,cz,aP,Y,cA,aQ,cB,cC,cD,aR,cE,aS int32
var cF,aT,cG,cH,cI,cJ,aU,cK,cL,cM,Z,cN,z,cO,cP,aV int32
var aW,cQ,aX,cR,aY,cS,cT,cU,aa,cV,aZ,l,j,cW,F,a0 int32
var a1,cX,cY,cZ,a2,a3,c0,c1,A,c2,k,c3,c4,c5,a4,c6 int32
var c7,ab,c8,c9,da,a5,ac,B,db,dc,a6,ad,dd,de,df,a7 int32
var dg,dh,a8,di,dj,t,dk,C,ae,dl,dm,dn,a9,do,dp,ba int32
var D,bb,dq,dr,bc,G,ds,dt,du,dv,dw,dx,dy,dz,q,H int32
var af,bd,E,be,dA,dB,bf,ag,dC,dD,n,bg,bh,ah,dE,dF int32
var dG,bi,dH,I,u,bj,J,bk,bl,bm,bn,dI,bo,ai,bp,K int32
var aj,bq,dJ,dK,br,bs,bt,bu,w,bv,dL,g,h,i,bw,dM int32
var bx,dN,dO,dP,ak int32
v=0
by=m.G0
c=by-32
m.G0=c
*_i32(a,uint32(c)+28)=v
*_i32(a,uint32(c)+24)=v
*_i32(a,uint32(c)+20)=v
*_i32(a,uint32(c)+16)=v
if l5!=0{goto x
}
y:if l1==0{goto z
}
A: *_i32(a,uint32(c)+12)=0
Fn3088(m,c+28,c+20,l0,l1,c+12)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
al= *_i32(a,uint32(c)+12)
if 0<al{goto B
}
am=0
*_i32(a,uint32(c)+12)=am
Fn3088(m,c+24,c+16,l2,l3,c+12)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
an= *_i32(a,uint32(c)+12)
if 0<an{goto C
}
ao=0
*_i32(a,uint32(c)+12)=ao
ap= *(*int32)(unsafe.Add(a,_consts[2]))
if ap==ao{goto D
}
ar=ap
E:d=Fn33843(m,ar,c+12)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
as= *_i32(a,uint32(c)+12)
if 0<as{goto F
}
at=0
*_i32(a,uint32(c)+12)=at
bG= *_i32(a,uint32(c)+28)
bH= *_i32(a,uint32(c)+20)
Fn34894(m,d,bG,bH,c+12)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
au= *_i32(a,uint32(c)+12)
if 0<au{goto G
}
N= *_i32(a,uint32(c)+16)
if N==0{goto H
}
ay=0
*_i32(a,uint32(c)+12)=ay
P= *_i32(a,uint32(c)+24)
x= *_i32(a,uint32(c)+28)
az= *_i32(a,uint32(c)+20)
e=c+12
bR= *_i32(a,uint32(e))
if ay<bR{goto l
}
if l8!=0{goto I
}
*_i32(a,uint32(e))=1
l:b=0
m:aI= *_i32(a,uint32(c)+12)
if 0<aI{goto J
}
if l6!=0{goto K
}
L:if l4!=0{goto M
}
aY=0
if l7==aY{goto n
}
aZ=aY
N:l= -1
j=c+12
if b==0{H=l
goto h
}
cW= *_i32(a,uint32(j))
if 0<cW{H=l
goto h
}
F= *_i32(a,uint32(b))
a0=0
*_u8(a,uint32(F)+28)=uint8(a0)
a1= *_i32(a,uint32(F)+4)
if a1<a0{goto O
}
cY= *_i32(a,uint32(b)+3120)
Fn33879(m,cY,a1,j)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
a2= *_i32(a,uint32(b))
a3=0
*_u8(a,uint32(a2)+29)=uint8(a3)
*_i64(a,uint32(a2)+20)=4294967295
c0= *_i32(a,uint32(j))
if a3<c0{H=l
goto h
}
c1=m.G0
A=c1-16
m.G0=A
if b==0{q=l
goto c
}
c2= *_i32(a,uint32(j))
if 0<c2{q=l
goto c
}
k= *_i32(a,uint32(b))
c3=int32(*_u8(a,uint32(k)+29))
if c3!=0{goto P
}
c7= *_i32(a,uint32(b)+3120)
ab=Fn33060(m,c7)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9= *_i32(a,uint32(b))
da= *_i32(a,uint32(c9)+4)
if da<ab{goto Q
}
a5=ab|ab>>31
R:ac=a5
S:B= *_i32(a,uint32(k)+20)
db=int32(*_u8(a,uint32(k)+28))
if db!=0{goto T
}
if B!=0{goto U
}
a6=0
V:if a6!=0{goto o
}
ad= *_i32(a,uint32(b))
*_i64(a,uint32(ad)+20)=4294967295
*_i32(a,uint32(A)+12)=0
dd= *_i32(a,uint32(b)+3120)
de=int32(*_u8(a,uint32(ad)+28))
if de!=0{goto W
}
a7=0
X:Fn33879(m,dd,a7,A+12)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(j))
if 0<dh{q=l
goto c
}
a8= *_i32(a,uint32(A)+12)
if a8<=0{q=l
goto c
}
*_i32(a,uint32(j))=a8
q=l
c:m.G0=A+16
H=q
h:af=H
Y:if af<aZ{goto Z
}
bd=af
aa:n=bd
f:bg= *_i32(a,uint32(c)+12)
if bg<=0{goto ab
}
bv=bg
ac: *(*int32)(unsafe.Add(a,_consts[3]))=bv
Fn3097(m,0,8848319)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
g=b
h= -1
i=d
b:bw= *_i32(a,uint32(c)+28)
if bw!=0{goto ad
}
ae:bx= *_i32(a,uint32(c)+24)
if bx!=0{goto af
}
ag:if i!=0{goto ah
}
p:if g==0{ak=h
goto q
}
Fn33881(m,g)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
ak=h
q:m.G0=c+32
return ak
x: *_i32(a,uint32(l5))= -1
goto y
z:if l3!=0{ak= -1
goto q
}
goto A
a:return 0
B: *(*int32)(unsafe.Add(a,_consts[3]))=al
Fn3097(m,0,9382815)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
g=0
h= -1
i=v
goto b
C: *(*int32)(unsafe.Add(a,_consts[3]))=an
Fn3097(m,0,9382890)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
g=am
h= -1
i=v
goto b
D:L=0
aq=Fn34893(m,L,L,L,c+12)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=aq
ar=aq
goto E
F: *(*int32)(unsafe.Add(a,_consts[3]))=as
Fn3097(m,0,8640493)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
g=0
h= -1
i=d
goto b
G: *(*int32)(unsafe.Add(a,_consts[3]))=au
Fn3097(m,0,8640516)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
g=at
h= -1
i=d
goto b
H:av=Fn3264(m,d,l4)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if av== -1{goto ai
}
O=0
ax= *_i32(a,uint32(c)+28)
if l4<O{goto r
}
if l7==0{goto r
}
bM= *_i32(a,uint32(c)+20)
bN=Fn3265(m,d,ax,bM)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
g=O
h=bN
i=d
goto b
ai:aw=0
Fn11511(m,3,9526658,aw)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
g=aw
h= -1
i=d
goto b
r:bP=Fn3265(m,d,ax,av)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
g=O
h=bP
i=d
goto b
I:p=Fn33809(m,l8,e)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(e))
if 0<bT{goto g
}
if P==0{goto s
}
if x==0{goto s
}
if p!=0{goto aj
}
s: *_i32(a,uint32(e))=1
o=0
d:if o!=0{goto ak
}
al:if p==0{goto l
}
Fn32794(m,p)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
b=0
goto m
am:cr=1
*_u8(a,uint32(o)+3132)=uint8(cr)
b=o
goto m
t:Fn34280(m,f)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
o=0
goto d
g:o=0
goto d
aj:bU=Fn33798(m,p,7,e)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==17{goto an
}
bW= *_i32(a,uint32(e))
if 0<bW{goto g
}
bX= *(*int32)(unsafe.Add(a,_consts[4]))
if bX==0{goto ao
}
ap:if az== -1{goto aq
}
y=az
ar:if N== -1{goto as
}
S=N
at:T=0
if base.B2i32(T<y)&base.B2i32(T<S)==T{goto au
}
f=Fn34278(m,3152)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if f==0{goto av
}
*_i32(a,uint32(f)+3112)=p
U=Fn33799(m,p)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(f)+3136)=U
if U==1{goto aw
}
aC= -1
ax:if U!=0{goto ay
}
aD= -65536
az: *_i32(a,uint32(f)+3140)=aD
b6=Fn33798(m,p,1,e)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_u8(a,uint32(f)+3148)=uint8(base.B2i32(b6==20))
b8=Fn33796(m,p,e)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(f)+3144)=b8
ca=Fn34497(m,e)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(f)+3116)=ca
cc= *_i32(a,uint32(e))
if 0<cc{goto t
}
r=Fn34278(m,32)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(f))=r
if r==0{goto aA
}
*_i32(a,uint32(r)+4)=y
*_i32(a,uint32(r))=x
V=0
*_i32(a,uint32(f)+1052)=V
*_i32(a,uint32(f)+20)=V
*_i32(a,uint32(f)+12)=S
*_i32(a,uint32(f)+8)=P
*_i32(a,uint32(r)+16)=d
*_i32(a,uint32(r)+12)=V
if d!=0{goto aB
}
aE=r
aC:aF=0
*_u8(a,uint32(f)+3132)=uint8(aF)
*_i64(a,uint32(aE)+20)=4294967295
*_i32(a,uint32(f)+3128)=aF
cg=Fn33873(m,p,x,y,e)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aG=0
*_i32(a,uint32(f)+3124)=aG
*_i32(a,uint32(f)+3120)=cg
ci= *_i32(a,uint32(e))
if aG<ci{goto aD
}
aH= *_i32(a,uint32(f))
ck=257
*_u16(a,uint32(aH)+28)=uint16(ck)
*_i32(a,uint32(aH)+8)=0
Fn33882(m,f,e)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(e))
if cm<=0{o=f
goto d
}
Fn33881(m,f)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto g
an: *_i32(a,uint32(e))=16
o=0
goto d
ao:bY=Fn34499(m,e)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[4]))=bY
Fn33793(m,27,21953)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(e))
if 0<b1{goto g
}
goto ap
aq:Q=0
aE:aA=Q+2
b2=int32(*_u16(a,uint32(x+Q)))
if b2!=0{Q=aA
goto aE
}
y=(aA-2)>>1
goto ar
as:R=0
aF:aB=R+2
b3=int32(*_u16(a,uint32(P+R)))
if b3!=0{R=aB
goto aF
}
S=(aB-2)>>1
goto at
au: *_i32(a,uint32(e))=1
o=0
goto d
av: *_i32(a,uint32(e))=7
o=0
goto d
aw:aC= -256
goto ax
ay:aD=aC
goto az
aA: *_i32(a,uint32(e))=7
goto t
aB:Fn34894(m,d,x,y,e)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(f))
aE=cf
goto aC
aD:Fn33881(m,f)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
o=0
goto d
ak:cp= *_i32(a,uint32(e))
if cp<=0{goto am
}
goto al
J: *(*int32)(unsafe.Add(a,_consts[3]))=aI
Fn3097(m,0,8521872)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
g=b
h= -1
i=d
goto b
ab:ah= -1
if n==ah{g=b
h=ah
i=d
goto b
}
dE=Fn34901(m,d,n)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if dE==0{g=b
h=ah
i=d
goto b
}
dG= *_i32(a,uint32(c)+28)
bi=Fn3265(m,d,dG,n)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if l5==0{g=b
h=bi
i=d
goto b
}
I= *_i32(a,uint32(c)+28)
u=0
if I==u{w=u
goto e
}
if n< -1{w=u
goto e
}
if n<0{goto aG
}
if n==0{w=u
goto e
}
K=I
aj=n
bq=u
aH:if aj==1{goto i
}
dJ=int32(*_u16(a,uint32(K)))
if dJ&-1024!=55296{goto i
}
dK=int32(*_u16(a,uint32(K)+2))
if dK&64512!=56320{goto i
}
br=4
bs= -2
aI:bt=bq+1
bu=aj+bs
if bu!=0{K=K+br
aj=bu
bq=bt
goto aH
}
w=bt
e: *_i32(a,uint32(l5))=w
g=b
h=bi
i=d
goto b
u:bh= *_i32(a,uint32(c)+12)
if 0<bh{bv=bh
goto ac
}
g=b
h= -1
i=d
goto b
aJ:E=aa
aK:be=Fn34900(m,d,E)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if be== -1{n=E
goto f
}
Fn33883(m,b,be,c+12)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
bf= *_i32(a,uint32(c)+12)
if bf<=0{goto aL
}
*(*int32)(unsafe.Add(a,_consts[3]))=bf
Fn3097(m,0,8506927)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
g=b
h= -1
i=d
goto b
aM:if 0<=l4{aZ=z
goto N
}
aa=Fn33884(m,b,c+12)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if aa== -1{goto u
}
if z<aa{goto u
}
goto aJ
aN: *(*int32)(unsafe.Add(a,_consts[3]))=aK
Fn3097(m,0,8823387)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
g=b
h= -1
i=d
goto b
K:if b!=0{goto aO
}
aJ=0
aP: *_i32(a,uint32(c)+12)=0
Fn33797(m,aJ,5,1,c+12)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aK= *_i32(a,uint32(c)+12)
if 0<aK{goto aN
}
cv=m.G0
s=cv-16
m.G0=s
if b!=0{goto aQ
}
aR:m.G0=s+16
goto L
aO:ct= *_i32(a,uint32(b)+3112)
aJ=ct
goto aP
aQ: *_i32(a,uint32(s)+12)=0
cw= *_i32(a,uint32(b)+3112)
aL=Fn33799(m,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aM= *_i32(a,uint32(b)+3136)
aN=2
if base.B2i32(aM<=aN)&base.B2i32(aN<aL)==0{goto aS
}
aT:W=0
v:cy= *_i32(a,uint32(b)+3112)
X=Fn33799(m,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(b)+3136)=X
if X==1{goto aU
}
aP= -1
aV:if X!=0{goto aW
}
Y= -65536
aX:cA= *_i32(a,uint32(b)+3140)
if Y!=cA{goto aY
}
aQ=W
aZ:cB= *_i32(a,uint32(b)+3112)
cC=Fn33798(m,cB,1,s+12)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aR=base.B2i32(cC==20)
cE=int32(*_i8(a,uint32(b)+3148))
if aR!=cE{goto a0
}
aS=aQ
a1:cF= *_i32(a,uint32(b)+3112)
aT=Fn33796(m,cF,s+12)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(b)+3144)
if aT!=cH{goto a2
}
if aS!=0{goto a3
}
a4:Fn33882(m,b,s+12)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
a3:cJ= *_i32(a,uint32(b)+3120)
aU= *_i32(a,uint32(b))
cK= *_i32(a,uint32(aU))
cL= *_i32(a,uint32(aU)+4)
Fn33878(m,cJ,cK,cL,s+12)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Z= *_i32(a,uint32(b))
*_i64(a,uint32(Z)+20)=4294967295
cN=257
*_u16(a,uint32(Z)+28)=uint16(cN)
*_i32(a,uint32(Z)+8)=0
goto aR
aS:aO=1
if aM<3{W=aO
goto v
}
if 2<aL{W=aO
goto v
}
goto aT
aU:aP= -256
goto aV
aW:Y=aP
goto aX
aY: *_i32(a,uint32(b)+3140)=Y
aQ=0
goto aZ
a0: *_u8(a,uint32(b)+3148)=uint8(aR)
aS=0
goto a1
a2: *_i32(a,uint32(b)+3144)=aT
goto a4
n:cS=Fn33884(m,b,c+12)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
n=cS
goto f
a5:if l7!=0{goto aM
}
goto n
M:z=Fn3264(m,d,l4)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if z== -1{goto a6
}
aV=0
*_i32(a,uint32(c)+12)=aV
if l7!=0{goto a7
}
aW=z
a8:Fn33883(m,b,aW,c+12)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
aX= *_i32(a,uint32(c)+12)
if aX<=0{goto a5
}
*(*int32)(unsafe.Add(a,_consts[3]))=aX
Fn3097(m,0,8506927)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
g=b
h= -1
i=d
goto b
a6:Fn11511(m,3,9526658,0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
g=b
h= -1
i=d
goto b
a7:aW=aV
goto a8
O:cX=0
*_u8(a,uint32(F)+29)=uint8(cX)
*_i64(a,uint32(F)+20)=4294967295
*_i32(a,uint32(j))=8
af= -1
goto Y
P:c4=0
*_u16(a,uint32(k)+28)=uint16(c4)
c5= *_i32(a,uint32(b)+3120)
a4= *_i32(a,uint32(k)+4)
Fn33879(m,c5,a4,j)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
ac=a4
goto S
Q:a5= -1
goto R
o:di= *_i32(a,uint32(j))
if 0<di{q=l
goto c
}
dj= *_i32(a,uint32(b)+16)
if dj==0{goto a9
}
du= *_i32(a,uint32(b))
dv=int32(*_u8(a,uint32(du)+9))
if dv!=0{goto ba
}
Fn33886(m,b,j)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
j:dy= *_i32(a,uint32(j))
if 0<dy{q=l
goto c
}
dz= *_i32(a,uint32(k)+20)
q=dz
goto c
T:dc=0
*_u8(a,uint32(k)+28)=uint8(dc)
if B== -1{goto o
}
q=B
goto c
U:a6=ac
goto V
W:df= *_i32(a,uint32(ad)+4)
a7=df
goto X
a9:if B== -1{goto bb
}
t=B
bc: *_i32(a,uint32(k)+20)=t
if t==0{goto bd
}
D=t-1
*_i32(a,uint32(k)+20)=D
if t<2{G=D
goto k
}
bb= *_i32(a,uint32(k))
dq=int32(*_u16(a,uint32(bb+D<<1)))
if dq&-1024!=56320{G=D
goto k
}
dr=int32(*_u16(a,uint32(bb+t<<1-4)))
if dr&64512!=55296{G=D
goto k
}
bc=t-2
*_i32(a,uint32(k)+20)=bc
G=bc
k:ds= *_i32(a,uint32(b)+3120)
Fn33879(m,ds,G,j)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
*_i32(a,uint32(k)+24)=0
goto j
bb:t=ac
goto bc
bd:dk=m.G0
C=dk-16
m.G0=C
ae= *_i32(a,uint32(b))
*_i64(a,uint32(ae)+20)=4294967295
*_i32(a,uint32(C)+12)=0
dl= *_i32(a,uint32(b)+3120)
dm=int32(*_u8(a,uint32(ae)+28))
if dm!=0{goto be
}
a9=0
bf:Fn33879(m,dl,a9,C+12)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(j))
if 0<dp{goto w
}
ba= *_i32(a,uint32(C)+12)
if ba<=0{goto w
}
*_i32(a,uint32(j))=ba
w:m.G0=C+16
goto j
be:dn= *_i32(a,uint32(ae)+4)
a9=dn
goto bf
ba:Fn33886(m,b,j)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto j
Z:bd=l
goto aa
aL:ag=Fn33884(m,b,c+12)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if ag== -1{n=E
goto f
}
if z<ag{n=E
goto f
}
E=ag
goto aK
aG:bj=int32(*_u16(a,uint32(I)))
if bj==0{w=u
goto e
}
J=I
bk=bj
bl=u
bg:bm=J+2
bn=bl+1
if bk&64512!=55296{goto bh
}
dI=int32(*_u16(a,uint32(J)+2))
if dI&64512==56320{goto bi
}
bo=bm
bj:ai=bo
bk:bp=int32(*_u16(a,uint32(ai)))
if bp!=0{J=ai
bk=bp
bl=bn
goto bg
}
w=bn
goto e
bh:ai=bm
goto bk
bi:bo=J+4
goto bj
i:br=2
bs= -1
goto aI
ad:Fn11415(m,bw)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto ae
af:Fn11415(m,bx)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto ag
ah:Fn32794(m,i)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto p
goto p
}
func Fn4930(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,cK,f,cL,cM,cN,r,cO,cP,cQ,aC,aD,aE,aF,cR,cS int32
var aG,cT,cU,Y,Z,U,bc,cV,aH,bd,cW,cX,aI,an,l,cY int32
var be,bf,bg,bh,bi,bj,bk,bl,V,aJ,c,B,L,v,n,A int32
var W,bm,cZ,c0,ao,bn,C,c1,c2,c3,c4,c5,c6,bo,bp,bq int32
var aK,br,ap,c7,c8,c9,da,aq,db,dc,dd,bs,de,N,O,bt int32
var bu,bv,bw,H,aL,aM,ak,d,aN,bx,aO,b,al,by,aP,bz int32
var w,e,q,P,bA,aQ,bB,df,dg,bC,dh,di,bD,dj,dk,dl int32
var bE,bF,bG,dm,dn,bH,aR,bI,do,dp,bJ,dq,dr,bK,ds,dt int32
var du,bL,bM,bN,dv,dw,bO,aS,bP,dx,dy,bQ,dz,dA,aT,aU int32
var dB,aV,bR,aW,aX,bS,aY,bT,bU,ar,bV,aZ,as,bW,a0,bX int32
var a1,bY,a2,bZ,at,dC,dD,a3,a4,b0,b1,au,dE,dF,a5,av int32
var b2,b3,aw,dG,dH,a6,a7,b4,b5,ax,dI,dJ,b6,a8,ay,b7 int32
var b8,az,dK,dL,b9,x,y,z,aa,ab,ac,ad,ae,af,dM,ag int32
var ah,am,X,ai,dN,dO,aA,aj,dP,dQ,ca,cb,dR,dS,s,t int32
var u,o,p,D,Q,a9,ba,dT,dU,dV,dW,cc,dX,cd,dY,dZ int32
var d0,d1,d2,ce,d3,cf,cg,ch,d4,ci,cj,E,I,J,F,K int32
var ck,cl,g,h,i,j,k,cm,d5,bb,d6,cn,co int32
var aB,d7,R,cp,cq,cr,cs,ct,cu,cv,S,cw,cx,cy,cz,cA int64
var cB,cC,T,cD,cE,cF,cG,cH,cI,cJ int64
G=0
cK=m.G0
f=cK-32
m.G0=f
*_i32(a,uint32(f)+24)=G
cL=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
cM=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
cN=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
*_i32(a,uint32(f)+20)=G
r= *_i32(a,uint32(l0)+16)
cO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f)+4)=f+20
*_i32(a,uint32(f))=f+24
cP=Fn11538(m,cO,9436754,f)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
if cP!= -1{goto q
}
r:m.G0=f+32
return
b:return
q:aC= *_i32(a,uint32(f)+24)
if aC!=0{goto s
}
aG= *_i32(a,uint32(r-24688))
if aG==0{goto t
}
cT= *_i32(a,uint32(r-24664))
cU= *_i32(a,uint32(aG)+16)
Y=cT
Z=cU
U=aG+20
i:bc=r-7
cV=int32(*_u8(a,uint32(bc)))
if cV==1{goto u
}
v:an=Z+U
*_i32(a,uint32(r-24652))=an
l=r-24656
*_i32(a,uint32(l))=r-24680
cY=int32(*_u8(a,uint32(r-8)))
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(cY)
d7= *_i64(a,uint32(r-16))
*(*uint8)(unsafe.Add(a,_consts[6]))=uint8(base.B2i32(d7!=0))
be=0
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(be)
bf=r-16412
bg= *_i32(a,uint32(bf))
bh=r-16416
bi= *_i32(a,uint32(bh))
bj=r-16408
bk= *_i32(a,uint32(bj))
*_i32(a,uint32(f)+28)=be
bl=Y+U
if Y==Z{goto w
}
V=r-16404
aJ=bi
c=bk
B=G
L=G
v=bg
n=bl
x:if aJ!=0{goto y
}
A=int32(*_u8(a,uint32(n)))
W=base.I32_extend8_s(A)
switch A-128{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto z
case 16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto A
case 32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63:goto B
case 64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95:goto C
case 96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127:goto D
default:}
if 0<=W{goto E
}
k:ca=0
g=ca
h=ca
i=c
j=v
k=n
a: *_i32(a,uint32(bf))=j
*_i32(a,uint32(bh))=h
*_i32(a,uint32(bj))=i
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(cN)
*(*uint8)(unsafe.Add(a,_consts[6]))=uint8(cM)
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(cL)
cm=k-U
d5= *_i32(a,uint32(f)+24)
if d5!=0{goto F
}
*_i64(a,uint32(r-24664))=base.I64_extend_i32_u(cm)
l:if g==0{goto G
}
d6=1
*_u8(a,uint32(bc))=uint8(d6)
cn=0
co=3
H: *_i32(a,uint32(r-4))=cn
*_i32(a,uint32(l1)+8)=co
goto r
s:aD=aC+20
aE= *_i32(a,uint32(aC)+16)
aF= *_i32(a,uint32(f)+20)
if aF==0{Y=G
Z=aE
U=aD
goto i
}
cR=int32(*_u8(a,uint32(aF)+8))
if cR&254!=4{Y=G
Z=aE
U=aD
goto i
}
cS= *_i32(a,uint32(aF))
Y=cS
Z=aE
U=aD
goto i
t:Y=G
Z=G
U=G
goto i
u:aH=r-16440
bd=r-4
cW= *_i32(a,uint32(bd))
Fn4899(m,aH,base.B2i32(cW!=0))
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
aI=0
*_i32(a,uint32(r-16408))=aI
aB=0
*_i64(a,uint32(r-16416))=aB
*_i32(a,uint32(bd))=aI
*_i64(a,uint32(r-24640))=aB
*_i32(a,uint32(r-24648))=aI
*_i64(a,uint32(aH)+8)=aB
*_i64(a,uint32(aH))=aB
*_i32(a,uint32(r-16404))=0
goto v
w:g=0
h=bi
i=bk
j=bg
k=bl
goto a
I:cl=0
g=cl
h=cl
i=E
j=F
k=an
goto a
e:ck=K+1
if ck!=an{aJ=0
c=E
B=I
L=J
v=F
n=ck
goto x
}
goto I
c:if c!=0{goto J
}
d4= *_i32(a,uint32(f)+28)
ci=d4
K: *_i32(a,uint32(V))=ci
cj=1
g=cj
h=s
i=0
j=o
k=p+cj
goto a
E:cb=0
dR=Fn4900(m,l,W&255,f+28)
a=m.M
dS=m.ExcPending
if dS!=0{goto b
}
if 0<=dR{s=cb
t=B
u=L
o=v
p=n
goto c
}
g=0
h=cb
i=c
j=v
k=n
goto a
j:dP=Fn4909(m,l,d,aj,f+28)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto b
}
if 0<=dP{s=H
t=d
u=aA
o=aj
p=e
goto c
}
g=0
h=H
i=c
j=aj
k=e
goto a
h:dN=Fn4909(m,l,ah,X,f+28)
a=m.M
dO=m.ExcPending
if dO!=0{goto b
}
if 0<=dN{s=ag
t=ah
u=am
o=X
p=ai
goto c
}
g=0
h=ag
i=c
j=X
k=ai
goto a
g:dM= *_i32(a,uint32(aa))
*_i32(a,uint32(f)+28)=dM
s=ab
t=ac
u=ad
o=ae
p=af
goto c
m:aL=bt
ak=bw
aN=bu
aO=bv
al=v
aP=n
H=aL
aM=ak
d=aN
bx=aO
b=al
by=aP
n:if aM==0{goto L
}
w=0
if uint32(an-d)<uint32(b){goto M
}
e=d+b-1
q=2
P=34
switch H-4{case 0:goto N
case 1:goto O
case 2:goto P
case 3:goto Q
case 4:goto R
case 5:goto S
case 6:goto T
case 7:goto U
case 8:goto V
case 9:goto W
case 10:goto X
case 11:goto Y
case 12:goto Z
case 13:goto aa
case 14:goto ab
case 15:goto ac
case 16:x=P
y=q
z=b
goto d
case 17:goto ad
case 18:goto ae
case 19:goto af
case 20:goto ag
case 21:goto ah
case 22:goto ai
case 23:goto aj
case 24:goto ak
case 25:goto al
case 26:goto am
case 27:goto an
case 28:ag=H
ah=d
am=q
X=b
ai=e
goto h
case 29:aA=q
aj=b
goto j
case 30:bZ=q
at=b
goto o
default:g=w
h=H
i=c
j=b
k=e
goto a
}
y:bt=aJ
bu=n
bv=L
bw=1
goto m
f:bt=N
bu=B
bv=O
bw=0
goto m
ao:N=A&31
O=int32(1)<<(uint(A&3)%32)
goto f
z:if 1023<uint32(c){goto k
}
aq=V+c<<4
db=Fn4914(m,l,W&15,aq)
a=m.M
dc=m.ExcPending
if dc!=0{goto b
}
if db<0{goto ap
}
dd=int32(*_u8(a,uint32(n)))
if dd&15==0{goto aq
}
bs=1
*_i32(a,uint32(aq)+8)=bs
de=int32(*_u8(a,uint32(n)))
*_i32(a,uint32(aq)+4)=de&15
E=c+bs
I=B
J=L
F=v
K=n
goto e
A:if 1023<uint32(c){goto k
}
ap=V+c<<4
c7=Fn4911(m,l,W&15,ap)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
if c7<0{goto ar
}
c9=int32(*_u8(a,uint32(n)))
if c9&15==0{goto as
}
*_i32(a,uint32(ap)+8)=0
da=int32(*_u8(a,uint32(n)))
*_i32(a,uint32(ap)+4)=da&15
E=c+1
I=B
J=L
F=v
K=n
goto e
B:aK=W&31
if aK==0{goto at
}
N=32
O=aK
goto f
C:ao=17
bn=34
C=0
switch A-192{case 0:goto au
default:g=C
h=C
i=c
j=v
k=n
goto a
case 2:goto av
case 3:goto aw
case 4,5,6:goto ao
case 7,8,9:goto ax
case 10,11,12,13,14,15,16,17,18,19:goto ay
case 20,21,22,23:goto az
case 24:N=bn
O=ao
goto f
case 25,26,27:goto aA
case 28,29,30,31:goto aB
}
D:bm=0
cZ=Fn4902(m,l,W,f+28)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
if 0<=cZ{s=bm
t=B
u=L
o=v
p=n
goto c
}
g=0
h=bm
i=c
j=v
k=n
goto a
aB:N=A&31
O=int32(2)<<(uint(A&1)%32)
goto f
aA:bq=1
N=A&31
O=bq<<(uint(A&3-bq)%32)
goto f
az:bp=1
N=bn
O=int32(int64(bp<<(uint(W&3)%32))+int64(bp))
goto f
ay:N=A&31
O=int32(1)<<(uint(A&3)%32)
goto f
ax:bo=1
N=A&31
O=bo<<(uint((A+bo)&3)%32)
goto f
aw:c5=Fn4907(m,l,f+28)
a=m.M
c6=m.ExcPending
if c6!=0{goto b
}
if 0<=c5{s=C
t=B
u=ao
o=v
p=n
goto c
}
g=C
h=C
i=c
j=v
k=n
goto a
av:c3=Fn4908(m,l,f+28)
a=m.M
c4=m.ExcPending
if c4!=0{goto b
}
if 0<=c3{s=C
t=B
u=ao
o=v
p=n
goto c
}
g=C
h=C
i=c
j=v
k=n
goto a
au:c1=Fn4906(m,l,f+28)
a=m.M
c2=m.ExcPending
if c2!=0{goto b
}
if 0<=c1{s=C
t=B
u=ao
o=v
p=n
goto c
}
g=C
h=C
i=c
j=v
k=n
goto a
at:br=0
ag=br
ah=B
am=aK
X=br
ai=n
goto h
ar:g=0
h=0
i=c
j=v
k=n
goto a
as:aa=ap
ab=0
ac=B
ad=L
ae=v
af=n
goto g
ap:g=0
h=0
i=c
j=v
k=n
goto a
aq:aa=aq
ab=0
ac=B
ad=L
ae=v
af=n
goto g
L:bz=1
ak=bz
aN=by+bz
al=bx
aM=ak
d=aN
b=al
goto n
M:g=w
h=H
i=c
j=b
k=d
goto a
d:aL=x
ak=0
aO=y
al=z
aP=e
H=aL
aM=ak
bx=aO
b=al
by=aP
goto n
an:a8=31
if 1023<uint32(c){g=w
h=a8
i=c
j=b
k=e
goto a
}
ay= *_i32(a,uint32(d))
b7=8
b8=int32(uint32((ay^base.I32_rotr(ay,int32(16)))&-16711936)>>(uint(b7)%32))^base.I32_rotr(ay,b7)
az=V+c<<4
dK=Fn4914(m,l,b8,az)
a=m.M
dL=m.ExcPending
if dL!=0{goto b
}
if dK<0{g=w
h=a8
i=c
j=b
k=e
goto a
}
if ay==0{goto aC
}
*_i32(a,uint32(az)+4)=b8
b9=1
*_i32(a,uint32(az)+8)=b9
E=c+b9
I=d
J=q
F=b
K=e
goto e
am:a6=30
if 1023<uint32(c){g=w
h=a6
i=c
j=b
k=e
goto a
}
a7=int32(*_u16(a,uint32(d)))
b4=8
b5=(a7<<(uint(b4)%32)|int32(uint32(a7)>>(uint(b4)%32)))&65535
ax=V+c<<4
dI=Fn4914(m,l,b5,ax)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto b
}
if dI<0{g=w
h=a6
i=c
j=b
k=e
goto a
}
if a7==0{goto aD
}
*_i32(a,uint32(ax)+4)=b5
b6=1
*_i32(a,uint32(ax)+8)=b6
E=c+b6
I=d
J=q
F=b
K=e
goto e
al:a5=29
if 1023<uint32(c){g=w
h=a5
i=c
j=b
k=e
goto a
}
av= *_i32(a,uint32(d))
b2=8
b3=int32(uint32((av^base.I32_rotr(av,int32(16)))&-16711936)>>(uint(b2)%32))^base.I32_rotr(av,b2)
aw=V+c<<4
dG=Fn4911(m,l,b3,aw)
a=m.M
dH=m.ExcPending
if dH!=0{goto b
}
if dG<0{g=w
h=a5
i=c
j=b
k=e
goto a
}
if av==0{goto aE
}
*_i32(a,uint32(aw)+4)=b3
*_i32(a,uint32(aw)+8)=0
E=c+1
I=d
J=q
F=b
K=e
goto e
ak:a3=28
if 1023<uint32(c){g=w
h=a3
i=c
j=b
k=e
goto a
}
a4=int32(*_u16(a,uint32(d)))
b0=8
b1=(a4<<(uint(b0)%32)|int32(uint32(a4)>>(uint(b0)%32)))&65535
au=V+c<<4
dE=Fn4911(m,l,b1,au)
a=m.M
dF=m.ExcPending
if dF!=0{goto b
}
if dE<0{g=w
h=a3
i=c
j=b
k=e
goto a
}
if a4==0{goto aF
}
*_i32(a,uint32(au)+4)=b1
*_i32(a,uint32(au)+8)=0
E=c+1
I=d
J=q
F=b
K=e
goto e
aG:ag=26
ah=d
am=q
X=aW
ai=e
goto h
o:dC=Fn4910(m,l,d,at,f+28)
a=m.M
dD=m.ExcPending
if dD!=0{goto b
}
if 0<=dC{s=H
t=d
u=bZ
o=at
p=e
goto c
}
g=0
h=H
i=c
j=at
k=e
goto a
S:bX=0
a1= *_i32(a,uint32(d))
bY=8
a2=int32(uint32((a1^base.I32_rotr(a1,int32(16)))&-16711936)>>(uint(bY)%32))^base.I32_rotr(a1,bY)+1
if a2!=0{x=P
y=a2
z=bX
goto d
}
bZ=a2
at=bX
goto o
P:as= *_i32(a,uint32(d))
bW=8
a0=int32(uint32((as^base.I32_rotr(as,int32(16)))&-16711936)>>(uint(bW)%32))^base.I32_rotr(as,bW)
if as!=0{x=33
y=a0
z=b
goto d
}
aA=a0
aj=a0
goto j
aj:ar= *_i32(a,uint32(d))
bV=8
aZ=int32(uint32((ar^base.I32_rotr(ar,int32(16)))&-16711936)>>(uint(bV)%32))^base.I32_rotr(ar,bV)
if ar!=0{goto aH
}
ag=27
ah=d
am=q
X=aZ
ai=e
goto h
R:bT=int32(*_u16(a,uint32(d)))
bU=8
x=P
y=(bT<<(uint(bU)%32)|int32(uint32(bT)>>(uint(bU)%32)))&65535+1
z=b
goto d
O:aX=int32(*_u16(a,uint32(d)))
bS=8
aY=(aX<<(uint(bS)%32)|int32(uint32(aX)>>(uint(bS)%32)))&65535
if aX!=0{x=33
y=aY
z=b
goto d
}
aA=aY
aj=aY
goto j
ai:aV=int32(*_u16(a,uint32(d)))
bR=8
aW=(aV<<(uint(bR)%32)|int32(uint32(aV)>>(uint(bR)%32)))&65535
if aV==0{goto aG
}
x=32
y=aW
z=aW
goto d
Q:dB=int32(*_u8(a,uint32(d)))
x=P
y=dB+1
z=b
goto d
N:aU=int32(*_u8(a,uint32(d)))
if aU==0{goto aI
}
x=33
y=aU
z=b
goto d
ah:aT=int32(*_u8(a,uint32(d)))
if aT==0{goto aJ
}
x=32
y=aT
z=b
goto d
ag:x=P
y=17
z=b
goto d
af:x=P
y=9
z=b
goto d
ae:x=P
y=5
z=b
goto d
ad:x=P
y=3
z=b
goto d
ac:bQ=19
T= *_i64(a,uint32(d))
cD=56
cE=65280
cF=40
cG=16711680
cH=24
cI=4278190080
cJ=8
dz=Fn4903(m,l,T<<(uint(cD)%64)|T&cE<<(uint(cF)%64)|(T&cG<<(uint(cH)%64)|T&cI<<(uint(cJ)%64))|(int64(uint64(T)>>(uint(cJ)%64))&cI|int64(uint64(T)>>(uint(cH)%64))&cG|(int64(uint64(T)>>(uint(cF)%64))&cE|int64(uint64(T)>>(uint(cD)%64)))),f+28)
a=m.M
dA=m.ExcPending
if dA!=0{goto b
}
if 0<=dz{s=bQ
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bQ
i=c
j=b
k=e
goto a
ab:bO=18
aS= *_i32(a,uint32(d))
bP=8
dx=Fn4902(m,l,int32(uint32((aS^base.I32_rotr(aS,int32(16)))&-16711936)>>(uint(bP)%32))^base.I32_rotr(aS,bP),f+28)
a=m.M
dy=m.ExcPending
if dy!=0{goto b
}
if 0<=dx{s=bO
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bO
i=c
j=b
k=e
goto a
aa:bL=17
bM=int32(*_u16(a,uint32(d)))
bN=8
dv=Fn4902(m,l,base.I32_extend16_s(bM<<(uint(bN)%32)|int32(uint32(bM)>>(uint(bN)%32))),f+28)
a=m.M
dw=m.ExcPending
if dw!=0{goto b
}
if 0<=dv{s=bL
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bL
i=c
j=b
k=e
goto a
Z:bK=16
ds=int32(*_i8(a,uint32(d)))
dt=Fn4902(m,l,ds,f+28)
a=m.M
du=m.ExcPending
if du!=0{goto b
}
if 0<=dt{s=bK
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bK
i=c
j=b
k=e
goto a
Y:bJ=15
S= *_i64(a,uint32(d))
cw=56
cx=65280
cy=40
cz=16711680
cA=24
cB=4278190080
cC=8
dq=Fn4901(m,l,S<<(uint(cw)%64)|S&cx<<(uint(cy)%64)|(S&cz<<(uint(cA)%64)|S&cB<<(uint(cC)%64))|(int64(uint64(S)>>(uint(cC)%64))&cB|int64(uint64(S)>>(uint(cA)%64))&cz|(int64(uint64(S)>>(uint(cy)%64))&cx|int64(uint64(S)>>(uint(cw)%64)))),f+28)
a=m.M
dr=m.ExcPending
if dr!=0{goto b
}
if 0<=dq{s=bJ
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bJ
i=c
j=b
k=e
goto a
X:bH=14
aR= *_i32(a,uint32(d))
bI=8
do=Fn4900(m,l,int32(uint32((aR^base.I32_rotr(aR,int32(16)))&-16711936)>>(uint(bI)%32))^base.I32_rotr(aR,bI),f+28)
a=m.M
dp=m.ExcPending
if dp!=0{goto b
}
if 0<=do{s=bH
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bH
i=c
j=b
k=e
goto a
W:bE=13
bF=int32(*_u16(a,uint32(d)))
bG=8
dm=Fn4900(m,l,(bF<<(uint(bG)%32)|int32(uint32(bF)>>(uint(bG)%32)))&65535,f+28)
a=m.M
dn=m.ExcPending
if dn!=0{goto b
}
if 0<=dm{s=bE
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bE
i=c
j=b
k=e
goto a
V:bD=12
dj=int32(*_u8(a,uint32(d)))
dk=Fn4900(m,l,dj,f+28)
a=m.M
dl=m.ExcPending
if dl!=0{goto b
}
if 0<=dk{s=bD
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bD
i=c
j=b
k=e
goto a
U:bC=11
R= *_i64(a,uint32(d))
cp=56
cq=65280
cr=40
cs=16711680
ct=24
cu=4278190080
cv=8
dh=Fn4905(m,l,base.F64_reinterpret_i64(R<<(uint(cp)%64)|R&cq<<(uint(cr)%64)|(R&cs<<(uint(ct)%64)|R&cu<<(uint(cv)%64))|(int64(uint64(R)>>(uint(cv)%64))&cu|int64(uint64(R)>>(uint(ct)%64))&cs|(int64(uint64(R)>>(uint(cr)%64))&cq|int64(uint64(R)>>(uint(cp)%64))))),f+28)
a=m.M
di=m.ExcPending
if di!=0{goto b
}
if 0<=dh{s=bC
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bC
i=c
j=b
k=e
goto a
T:bA=10
aQ= *_i32(a,uint32(d))
bB=8
df=Fn4904(m,l,base.F32_reinterpret_i32(int32(uint32((aQ^base.I32_rotr(aQ,int32(16)))&-16711936)>>(uint(bB)%32))^base.I32_rotr(aQ,bB)),f+28)
a=m.M
dg=m.ExcPending
if dg!=0{goto b
}
if 0<=df{s=bA
t=d
u=q
o=b
p=e
goto c
}
g=w
h=bA
i=c
j=b
k=e
goto a
aJ:ag=25
ah=d
am=aT
X=0
ai=e
goto h
aI:aA=aU
aj=0
goto j
aH:x=32
y=aZ
z=aZ
goto d
aF:aa=au
ab=a3
ac=d
ad=q
ae=b
af=e
goto g
aE:aa=aw
ab=a5
ac=d
ad=q
ae=b
af=e
goto g
aD:aa=ax
ab=a6
ac=d
ad=q
ae=b
af=e
goto g
aC:aa=az
ab=a8
ac=d
ad=q
ae=b
af=e
goto g
J:D=r-16420+c<<4
Q=c
aK:a9=0
ba=D+8
dT= *_i32(a,uint32(ba))
switch dT{case 0:goto aL
case 1:goto aM
case 2:goto aN
default:g=a9
h=s
i=Q
j=o
k=p
goto a
}
aO:ci=cg
goto K
p:cg= *_i32(a,uint32(D))
*_i32(a,uint32(f)+28)=cg
ch=Q-1
if ch!=0{D=D-16
Q=ch
goto aK
}
goto aO
aN:dZ= *_i32(a,uint32(D+12))
d0= *_i32(a,uint32(f)+28)
d1=Fn4915(m,l,D,dZ,d0)
a=m.M
d2=m.ExcPending
if d2!=0{goto b
}
if d1<0{g=a9
h=s
i=Q
j=o
k=p
goto a
}
ce=D+4
d3= *_i32(a,uint32(ce))
cf=d3-1
*_i32(a,uint32(ce))=cf
if cf==0{goto p
}
*_i32(a,uint32(ba))=1
E=Q
I=t
J=u
F=o
K=p
goto e
aM: *_i32(a,uint32(ba))=2
dY= *_i32(a,uint32(f)+28)
*_i32(a,uint32(D+12))=dY
E=Q
I=t
J=u
F=o
K=p
goto e
aL:dU= *_i32(a,uint32(f)+28)
dV=Fn4912(m,l,D,dU)
a=m.M
dW=m.ExcPending
if dW!=0{goto b
}
if dV<0{g=a9
h=s
i=Q
j=o
k=p
goto a
}
cc=D+4
dX= *_i32(a,uint32(cc))
cd=dX-1
*_i32(a,uint32(cc))=cd
if cd!=0{E=Q
I=t
J=u
F=o
K=p
goto e
}
goto p
F:bb= *_i32(a,uint32(f)+20)
if bb==0{goto l
}
*_i32(a,uint32(bb)+8)=4
*_i64(a,uint32(bb))=base.I64_extend_i32_u(cm)
goto l
G:cn=1
co=2
goto H
}
func Fn5910(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,a2,b,A,a3,a4,a5,B,a6,a7,a8,C,g,D,E,F int32
var a9,G,H,I,ba,J,K,n,L,bb,e,N,bc,O,bd,be int32
var bf,bg,o,p,q,bh,bi,P,Q,bj,bk,bl,bm,bn,bo,bp int32
var bq,br,bs,bt,r,R,bu,k,bv,s,S,bw,bx,by,bz,T int32
var bA,bB,bC,bD,bE,bF,bG,U,bH,bI,V,W,X,bJ,bK,bL int32
var bM,bN,bO,Y,bP,bQ,t,bR,bS,bT,bU,bV,h,bW,bX,Z int32
var aa,ab,ac,f,bY,bZ,ad,ae,b0,b1,af,ag,b2,b3,b4,b5 int32
var b6,ah,b7,b8,b9,ca,cb,cc,ai,cd,ce,cf,cg,aj,ch,ci int32
var cj,ck,cl,cm,cn,ak,co,cp,cq,cr,cs,ct,cu,cv,cw,cx int32
var cy,cz,cA,al,cB,cC,am,an,ao,ap,cD,cE,cF,cG,cH,cI int32
var aq,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,u,ar,cV int32
var cW,cX,cY,cZ,c0,l,as,i,v,c1,c2,at,c3,au,c4,av int32
var c5,c6,c7,c8,c9,da,db,dc,dd,aw,de,df,dg,dh,di,dj int32
var dk,dl,dm,ax,dn,do,dp,dq,ay,w,az,dr,ds,dt,du,dv int32
var aA,dw,dx,dy,dz,dA,dB,dC,dD,dE,aB,dF,dG,aC,aD,dH int32
var dI,dJ,dK,dL,dM,dN,aE,dO,dP,dQ,dR,dS,dT,dU,dV,dW int32
var aF,dX,dY,dZ,d0,d1,d2,aG,d3,d4,aH,aI,d5,d6,d7,d8 int32
var d9,ea,eb,aJ,ec,ed,ee,ef,eg,eh,ei,ej,ek,aK,el,em int32
var en,eo,ep,eq,er,es,et,aL,eu,ev,aM,aN,aO,ew,ex,ey int32
var ez,eA,eB,eC,eD,aP,eE,eF,aQ,eG,eH,eI,aR,eJ,eK,eL int32
var eM,eN,eO,eP,eQ,eR,eS,eT,eU,aS,eV,eW,eX,eY,eZ,e0 int32
var x,aT,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb,fc,fd,aU int32
var aV,fe,ff,fg,fh,fi,fj,fk,aW,fl,fm,j,y,fn,aX,fo int32
var fp,fq,fr,fs,ft,aY,fu,fv,d int32
var c,fw,aZ,fx,fy,fz,fA,a0,fB,fC,a1 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=by,bH,bP,bT,b3,b5,cd,cf,co,cB,cJ,cL,cO,cS,cW,de
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dn,dw,dF,dO,dX,d3,ec,el,eu,eE,eJ,eV,eY,e4,fl,fu
z=0
a2=m.G0
b=a2-496
m.G0=b
A=int32(*_u16(a,uint32(l0)+122))
if A&16!=0{d=z
goto c
}
if A&4!=0{goto m
}
a5= *_i32(a,uint32(l0)+104)
B= *_i32(a,uint32(l0)+48)
a6= *_i32(a,uint32(B)+16)
Fn5902(m,a5,B+20,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=0
*_i64(a,uint32(b)+372)=c
*_i64(a,uint32(b)+428)=c
*_i64(a,uint32(b)+420)=c
*_i64(a,uint32(b)+412)=c
*_i64(a,uint32(b)+348)=c
*_i64(a,uint32(b)+356)=c
*_i64(a,uint32(b)+364)=c
*_i64(a,uint32(b)+380)=c
a8=0
*_u16(a,uint32(b)+388)=uint16(a8)
*_i64(a,uint32(b)+400)=c
*_i32(a,uint32(b)+408)=67324752
*_i32(a,uint32(b)+344)=33639248
C=18
*_u16(a,uint32(b)+436)=uint16(C)
*_i32(a,uint32(b)+390)=947566
*_u8(a,uint32(b)+374)=uint8(C)
g= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(b)+398)=uint8(g)
D= -1
E=255
F=2
a9= *_i32(a,uint32((g^D)&E<<(uint(F)%32))+uint32(_consts[8]))
G=8
H=int32(uint32(g)>>(uint(G)%32))&1
*_u8(a,uint32(b)+399)=uint8(H)
I=a9^16777215
ba= *_i32(a,uint32((H^I)&E<<(uint(F)%32))+uint32(_consts[8]))
*_i32(a,uint32(b)+394)=ba^int32(uint32(I)>>(uint(G)%32))^D
if g&4096!=0{goto n
}
o:if g&8192!=0{goto p
}
q:fw=int64(*_u32(a,uint32(l0)+4))
*_i64(a,uint32(b)+488)=fw
n=b+440
aZ= *_i64(a,uint32(b+488))
if 18310926899920143615<=uint64(aZ-67908586878892801){goto r
}
s: *(*int32)(unsafe.Add(a,_consts[9]))=61
e=0
t:N= *_i32(a,uint32(e)+20)
if N<80{goto u
}
bc= *_i32(a,uint32(e)+4)
O=5
bd= *_i32(a,uint32(e)+8)
be= *_i32(a,uint32(e))
bf= *_i32(a,uint32(e)+12)
bg= *_i32(a,uint32(e)+16)
o=bc<<(uint(O)%32)+bd<<11+int32(uint32(be)>>1)
p=bf+(N<<9+bg<<(uint(O)%32))+24608
v: *_u16(a,uint32(b)+418)=uint16(o)
*_u8(a,uint32(b)+420)=uint8(p)
q=8
bh=int32(uint32(p)>>(uint(q)%32))
*_u8(a,uint32(b)+421)=uint8(bh)
bi=int32(*_u16(a,uint32(l0)+122))
P=int32(uint32(bi)>>3)&1
Q= *_i32(a,uint32(l0)+48)
bj=int32(*_u16(a,uint32(Q)+16))
bk=P+bj
*_u16(a,uint32(b)+372)=uint16(bk)
*_u16(a,uint32(b)+356)=uint16(o)
bl=int32(*_u8(a,uint32(b)+353))
bm=bl|q
*_u8(a,uint32(b)+353)=uint8(bm)
bn=int32(*_u16(a,uint32(b)+420))
*_u16(a,uint32(b)+358)=uint16(bn)
bo=int32(*_u16(a,uint32(Q)+16))
bp=P+bo
*_u16(a,uint32(b)+434)=uint16(bp)
bq=int32(*_u8(a,uint32(b)+414))
br=int32(*_u8(a,uint32(b)+415))
bs=br|q
*_u8(a,uint32(b)+415)=uint8(bs)
*_u8(a,uint32(b)+414)=uint8(bq)
bt= *_i32(a,uint32(l1))
fy= *_i64(a,uint32(bt)+120)
*_u32(a,uint32(b)+386)=uint32(fy)
r=int32(*_u16(a,uint32(l0)+122))
R=r&2
if R==0{goto h
}
if r&8!=0{goto w
}
bA= *_i32(a,uint32(l1)+12)
bB=Fn5897(m,l0,bA,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB== -1{goto x
}
V= *_i32(a,uint32(l0)+16)
if V&61440!=0{goto y
}
z:X=0
bJ=Fn5888(m,l0,X,X)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ== -1{goto A
}
t=Fn5886(m,l0,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(b)+440)= -1
bS= *_i32(a,uint32(l0))
bT=Fn8764(m,b+440,t,bS)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(b)+440)
*_i32(a,uint32(l0)+12)=bV^ -1
h= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+430)=h
bW=int32(*_u8(a,uint32(l0)+17))
if bW&240==0{goto B
}
bX=int32(*_u16(a,uint32(l0)+16))
Z=bX&61440
if Z==8192{goto C
}
aa=0
D:if Z==4096{goto E
}
ab=aa
F:ac=0
f=Fn11126(m,ab,ac,ac)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if f==0{goto G
}
ah=Fn11160(m,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l0)+84)=ah
if ah==0{goto H
}
cf=Fn11223(m,t)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aj=0
ch=Fn5888(m,l0,aj,aj)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch== -1{goto I
}
cq= *_i32(a,uint32(l0)+84)
Fn11132(m,cq+32,f)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(l0)+84)
ct= *_i32(a,uint32(l0))
cu=Fn11230(m,t,cs,ct,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu==0{goto J
}
Fn11134(m,f)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *_i32(a,uint32(l1)+12)
cy= *_i32(a,uint32(l0)+104)
cz= *_i32(a,uint32(cy))
cA= *_i32(a,uint32(l0)+48)
al=20
*_i32(a,uint32(b)+320)=cA+al
*_i32(a,uint32(b)+324)=cz+al
cB=Fn13850(m,cx,0,9586454,b+320)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
b:d=2
c:m.G0=b+496
return d
m:a3= *_i32(a,uint32(l0)+92)
if a3!=0{d=z
goto c
}
a4= *_i32(a,uint32(l0)+96)
d=base.B2i32(a4==0)
goto c
a:return 0
n:J=8
*_u8(a,uint32(b)+416)=uint8(J)
*_u8(a,uint32(b)+354)=uint8(J)
goto o
p:K=12
*_u16(a,uint32(b)+354)=uint16(K)
*_u16(a,uint32(b)+416)=uint16(K)
goto q
r:L=0
Fn37816(m,b+472,b+476,L,b+480)
a=m.M
fx=int64(*_i32(a,uint32(n)+36))
bb=Fn37813(m,aZ+fx,n)
a=m.M
if L<=bb{e=n
goto t
}
goto s
u:o=0
p=33
goto v
d:v=l0+24
c1=int32(*_u8(a,uint32(v)+8))
if c1!=0{goto K
}
c2= *_i32(a,uint32(v)+16)
at=base.B2i32(c2!=0)
L:if at!=0{goto M
}
N:c5= *_i32(a,uint32(l1))
a0= *_i64(a,uint32(c5)+120)
*_i64(a,uint32(l0)+72)=a0
fB=int64(*_u16(a,uint32(l0)+122))
c6= *_i32(a,uint32(l0)+48)
fC=int64(*_u32(a,uint32(c6)+16))
c7= *_i32(a,uint32(l1))
c8=Fn11217(m,c7,b+408,30)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8!=30{goto O
}
dg= *_i32(a,uint32(l1)+4)
dh=Fn11217(m,dg,b+344,46)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh!=46{goto P
}
dp=int32(*_u16(a,uint32(l0)+122))
dq= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(l0)+48)
w= *_i32(a,uint32(ay)+16)
az=Fn11217(m,dq,ay+20,w)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dp&8!=0{goto Q
}
if w!=az{goto R
}
aH= *_i32(a,uint32(l0)+48)
aI= *_i32(a,uint32(aH)+16)
d5= *_i32(a,uint32(l1)+4)
d6=Fn11217(m,d5,aH+20,aI)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6==aI{goto j
}
d8= *_i32(a,uint32(l1)+12)
d9= *_i32(a,uint32(l0)+104)
ea= *_i32(a,uint32(d9))
eb= *_i32(a,uint32(l0)+48)
aJ=20
*_i32(a,uint32(b)+128)=eb+aJ
*_i32(a,uint32(b)+132)=ea+aJ
ec=Fn13850(m,d8,0,9589244,b+128)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto b
e:as= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+360)=as
*_i32(a,uint32(b)+422)=as
i=l
goto d
J:cL=Fn11133(m,f)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(l0)+84)
cO=Fn11223(m,cN)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn11134(m,f)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(l0)+84)
cS=Fn11225(m,cR,0,2)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(l0)+84)
fA= *_i64(a,uint32(cU)+120)
u=base.I32_wrap_i64(fA)
*_i32(a,uint32(l0)+8)=u
*_i32(a,uint32(b)+364)=u
*_i32(a,uint32(b)+426)=u
ar=0
cV= *_i32(a,uint32(l0)+84)
cW=Fn11225(m,cV,0,ar)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=cY
cZ=int32(*_u16(a,uint32(l0)+122))
c0=cZ|2
*_u16(a,uint32(l0)+122)=uint16(c0)
l=ar
goto e
h:am=int32(uint32(R)>>1)
an= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+368)=an
*_i32(a,uint32(b)+430)=an
ao= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+364)=ao
*_i32(a,uint32(b)+426)=ao
ap= *_i32(a,uint32(l1)+8)
if ap==0{l=am
goto e
}
fz= *_i64(a,uint32(l0)+56)
cD=Fn11225(m,ap,fz,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!= -1{l=am
goto e
}
cF= *_i32(a,uint32(l1)+12)
cG= *_i32(a,uint32(l0)+104)
cH= *_i32(a,uint32(cG))
cI= *_i32(a,uint32(l0)+48)
aq=20
*_i32(a,uint32(b)+336)=cI+aq
*_i32(a,uint32(b)+340)=cH+aq
cJ=Fn13850(m,cF,0,9589704,b+336)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
w:bu=r&65533
*_u16(a,uint32(l0)+122)=uint16(bu)
k=0
bv= *_i32(a,uint32(l0)+88)
if bv!=2{i=k
goto d
}
s= *_i32(a,uint32(l0)+80)
S= *_i32(a,uint32(l0)+104)
bw= *_i32(a,uint32(S)+220)
if s==bw{i=k
goto d
}
bx= *_i32(a,uint32(S)+224)
if s==bx{i=k
goto d
}
by=Fn11207(m,s,3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
T=0
*_i32(a,uint32(l0)+88)=T
*_i32(a,uint32(l0)+80)=T
i=k
goto d
x:bD= *_i32(a,uint32(l1)+12)
bE= *_i32(a,uint32(l0)+104)
bF= *_i32(a,uint32(bE))
bG= *_i32(a,uint32(l0)+48)
U=20
*_i32(a,uint32(b))=bG+U
*_i32(a,uint32(b)+4)=bF+U
bH=Fn13850(m,bD,0,9588897,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
y:W= *_i32(a,uint32(l0)+20)
if W==V{goto h
}
if W==0{goto h
}
goto z
A:bL= *_i32(a,uint32(l1)+12)
bM= *_i32(a,uint32(l0)+104)
bN= *_i32(a,uint32(bM))
bO= *_i32(a,uint32(l0)+48)
Y=20
*_i32(a,uint32(b)+16)=bO+Y
*_i32(a,uint32(b)+20)=bN+Y
bP=Fn13850(m,bL,0,9589704,b+16)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto b
B: *_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(b)+364)=h
*_i32(a,uint32(b)+426)=h
l=0
goto e
C:aa=8544340
goto D
E:ab=8894536
goto F
G:bZ= *_i32(a,uint32(l0)+48)
ad=20
ae=bZ+ad
b0= *_i32(a,uint32(l0)+104)
b1= *_i32(a,uint32(b0))
af=b1+ad
ag= *_i32(a,uint32(l1)+12)
b2=int32(*_u8(a,uint32(l0)+17))
if b2&16!=0{goto S
}
*_i32(a,uint32(b)+260)=af
*_i32(a,uint32(b)+256)=ae
b5=Fn13850(m,ag,0,9587812,b+256)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
S: *_i32(a,uint32(b)+276)=af
*_i32(a,uint32(b)+272)=ae
b3=Fn13850(m,ag,0,9587755,b+272)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
H:Fn11129(m,f)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(l1)+12)
ca= *_i32(a,uint32(l0)+104)
cb= *_i32(a,uint32(ca))
cc= *_i32(a,uint32(l0)+48)
ai=20
*_i32(a,uint32(b)+288)=cc+ai
*_i32(a,uint32(b)+292)=cb+ai
cd=Fn13850(m,b9,0,9589623,b+288)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto b
I:Fn11129(m,f)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(l1)+12)
cl= *_i32(a,uint32(l0)+104)
cm= *_i32(a,uint32(cl))
cn= *_i32(a,uint32(l0)+48)
ak=20
*_i32(a,uint32(b)+304)=cn+ak
*_i32(a,uint32(b)+308)=cm+ak
co=Fn13850(m,ck,0,9589704,b+304)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
K:at=1
goto L
M:Fn5834(m,v)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
au= *_i32(a,uint32(l0)+40)
if au!=0{goto T
}
av=0
U: *_u16(a,uint32(b)+376)=uint16(av)
goto N
T:c4= *_i32(a,uint32(au)+16)
av=c4
goto U
O:da= *_i32(a,uint32(l1)+12)
db= *_i32(a,uint32(l0)+104)
dc= *_i32(a,uint32(db))
dd= *_i32(a,uint32(l0)+48)
aw=20
*_i32(a,uint32(b)+240)=dd+aw
*_i32(a,uint32(b)+244)=dc+aw
de=Fn13850(m,da,0,9588048,b+240)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto b
P:dj= *_i32(a,uint32(l1)+12)
dk= *_i32(a,uint32(l0)+104)
dl= *_i32(a,uint32(dk))
dm= *_i32(a,uint32(l0)+48)
ax=20
*_i32(a,uint32(b)+224)=dm+ax
*_i32(a,uint32(b)+228)=dl+ax
dn=Fn13850(m,dj,0,9589345,b+224)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto b
j:ee= *_i32(a,uint32(l1))
ef=Fn11217(m,ee,b+390,18)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if ef!=18{goto V
}
en= *_i32(a,uint32(l1)+4)
eo=Fn11217(m,en,b+390,18)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if eo!=18{goto W
}
aM=int32(*_u16(a,uint32(l0)+122))
aN=0
if i|base.B2i32(aM&2==aN)==aN{goto X
}
e8=aM&65533
*_u16(a,uint32(l0)+122)=uint16(e8)
e9= *_i32(a,uint32(l0)+92)
if e9==0{goto i
}
fa= *_i32(a,uint32(l0)+88)
switch fa{case 0:goto Y
case 1:goto Z
default:}
i:fd=int32(*_u8(a,uint32(l0)+122))
if fd&8!=0{goto f
}
aU= *_i32(a,uint32(l0)+8)
if aU==0{goto f
}
aV= *_i32(a,uint32(l1)+8)
if aV!=0{goto aa
}
k:fh= *_i32(a,uint32(l1)+12)
fi= *_i32(a,uint32(l0)+104)
fj= *_i32(a,uint32(fi))
fk= *_i32(a,uint32(l0)+48)
aW=20
*_i32(a,uint32(b)+48)=fk+aW
*_i32(a,uint32(b)+52)=fj+aW
fl=Fn13850(m,fh,0,9589776,b+48)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto b
Q:if w!=az{goto ab
}
dy= *_i32(a,uint32(l1))
dz=Fn11217(m,dy,9440401,1)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz!=1{goto ac
}
aC= *_i32(a,uint32(l0)+48)
aD= *_i32(a,uint32(aC)+16)
dH= *_i32(a,uint32(l1)+4)
dI=Fn11217(m,dH,aC+20,aD)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI!=aD{goto ad
}
dQ= *_i32(a,uint32(l1)+4)
dR=Fn11217(m,dQ,9440401,1)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR==1{goto j
}
dT= *_i32(a,uint32(l1)+12)
dU= *_i32(a,uint32(l0)+104)
dV= *_i32(a,uint32(dU))
dW= *_i32(a,uint32(l0)+48)
aF=20
*_i32(a,uint32(b)+160)=dW+aF
*_i32(a,uint32(b)+164)=dV+aF
dX=Fn13850(m,dT,0,9589034,b+160)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto b
ab:ds= *_i32(a,uint32(l1)+12)
dt= *_i32(a,uint32(l0)+104)
du= *_i32(a,uint32(dt))
dv= *_i32(a,uint32(l0)+48)
aA=20
*_i32(a,uint32(b)+208)=dv+aA
*_i32(a,uint32(b)+212)=du+aA
dw=Fn13850(m,ds,0,9589140,b+208)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto b
ac:dB= *_i32(a,uint32(l1)+12)
dC= *_i32(a,uint32(l0)+104)
dD= *_i32(a,uint32(dC))
dE= *_i32(a,uint32(l0)+48)
aB=20
*_i32(a,uint32(b)+192)=dE+aB
*_i32(a,uint32(b)+196)=dD+aB
dF=Fn13850(m,dB,0,9589140,b+192)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto b
ad:dK= *_i32(a,uint32(l1)+12)
dL= *_i32(a,uint32(l0)+104)
dM= *_i32(a,uint32(dL))
dN= *_i32(a,uint32(l0)+48)
aE=20
*_i32(a,uint32(b)+176)=dN+aE
*_i32(a,uint32(b)+180)=dM+aE
dO=Fn13850(m,dK,0,9589034,b+176)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto b
R:dZ= *_i32(a,uint32(l1)+12)
d0= *_i32(a,uint32(l0)+104)
d1= *_i32(a,uint32(d0))
d2= *_i32(a,uint32(l0)+48)
aG=20
*_i32(a,uint32(b)+144)=d2+aG
*_i32(a,uint32(b)+148)=d1+aG
d3=Fn13850(m,dZ,0,9589434,b+144)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto b
V:eh= *_i32(a,uint32(l1)+12)
ei= *_i32(a,uint32(l0)+104)
ej= *_i32(a,uint32(ei))
ek= *_i32(a,uint32(l0)+48)
aK=20
*_i32(a,uint32(b)+112)=ek+aK
*_i32(a,uint32(b)+116)=ej+aK
el=Fn13850(m,eh,0,9587960,b+112)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto b
W:eq= *_i32(a,uint32(l1)+12)
er= *_i32(a,uint32(l0)+104)
es= *_i32(a,uint32(er))
et= *_i32(a,uint32(l0)+48)
aL=20
*_i32(a,uint32(b)+96)=et+aL
*_i32(a,uint32(b)+100)=es+aL
eu=Fn13850(m,eq,0,9587870,b+96)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto b
f:j=0
*_i32(a,uint32(l0)+88)=j
a1=a0+fC+int64(uint64(fB)>>3)&1+48
*_i64(a,uint32(l0)+64)=a1
*_i64(a,uint32(l0)+56)=a1
*_i32(a,uint32(l0)+80)=j
y= *_i32(a,uint32(l0)+40)
if y==j{d=j
goto c
}
fn= *_i32(a,uint32(l1)+4)
aX= *_i32(a,uint32(y)+16)
fo=Fn11217(m,fn,y+20,aX)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if fo==aX{d=j
goto c
}
fq= *_i32(a,uint32(l1)+12)
fr= *_i32(a,uint32(l0)+104)
fs= *_i32(a,uint32(fr))
ft= *_i32(a,uint32(l0)+48)
aY=20
*_i32(a,uint32(b)+32)=ft+aY
*_i32(a,uint32(b)+36)=fs+aY
fu=Fn13850(m,fq,0,9589533,b+32)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto b
X:aO= *_i32(a,uint32(l0)+84)
if aO!=0{goto ae
}
aQ=2
eG= *_i32(a,uint32(l1)+12)
eH=Fn5897(m,l0,eG,0)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if eH== -1{d=aQ
goto c
}
aR=0
eJ=Fn5888(m,l0,aR,aR)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL=Fn5886(m,l0,0)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN= *_i32(a,uint32(l1))
eO= *_i32(a,uint32(l0))
eP=Fn11230(m,eL,eN,eO,0)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if eP==0{goto l
}
eR= *_i32(a,uint32(l1)+12)
eS= *_i32(a,uint32(l0)+104)
eT= *_i32(a,uint32(eS))
eU= *_i32(a,uint32(l0)+48)
aS=20
*_i32(a,uint32(b)+64)=eU+aS
*_i32(a,uint32(b)+68)=eT+aS
eV=Fn13850(m,eR,0,9588836,b- -64)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
d=aQ
goto c
l:e0= *_i32(a,uint32(l0)+88)
if e0!=2{goto g
}
x= *_i32(a,uint32(l0)+80)
aT= *_i32(a,uint32(l0)+104)
e1= *_i32(a,uint32(aT)+220)
if x==e1{goto g
}
e2= *_i32(a,uint32(aT)+224)
if x==e2{goto g
}
e3= *_i32(a,uint32(l0)+92)
if e3!=0{goto g
}
e4=Fn11207(m,x,3)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
g:e6=int32(*_u16(a,uint32(l0)+122))
e7=e6&65533
*_u16(a,uint32(l0)+122)=uint16(e7)
goto f
af:eX= *_i32(a,uint32(l0)+84)
eY=Fn11207(m,eX,3)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
goto l
ae:ew= *_i32(a,uint32(l1))
ex= *_i32(a,uint32(l0)+8)
ey=Fn11230(m,aO,ew,ex,0)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if ey==0{goto af
}
eA= *_i32(a,uint32(l1)+12)
eB= *_i32(a,uint32(l0)+104)
eC= *_i32(a,uint32(eB))
eD= *_i32(a,uint32(l0)+48)
aP=20
*_i32(a,uint32(b)+80)=eD+aP
*_i32(a,uint32(b)+84)=eC+aP
eE=Fn13850(m,eA,0,9588962,b+80)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
goto b
Z:fc=0
*_u8(a,uint32(l1)+17)=uint8(fc)
goto i
Y:fb=0
*_u8(a,uint32(l1)+16)=uint8(fb)
goto i
aa:fe= *_i32(a,uint32(l1))
ff=Fn11230(m,aV,fe,aU,0)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if ff==0{goto f
}
goto k
goto k
}
func Fn8593(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,b0,b,aG,b1,ad,b2,aH,b3,b4,ae,aI,b5,b6,b7,J int32
var b8,aJ,b9,ca,aK,K,cb,cc,cd,aL,ce,aM,aN,cf,af,L int32
var cg,d,ch,ci,e,cj,aO,aP,aQ,aR,aS,ck,N,O,cl,aT int32
var aU,aV,cm,aW,aX,cn,co,cp,cq,cr,j,cs,ct,r,aY,cu int32
var cv,k,P,cw,ag,Q,aZ,cx,a0,a1,cy,R,a2,cz,a3,cA int32
var cB,l,cC,a4,ah,S,a5,cD,T,a6,cE,cF,a7,cG,cH,cI int32
var cJ,cK,ai,a8,cL,cM,cN,n,s,cO,U,a9,V,cP,D,aj int32
var cQ,cR,cS,ak,ba,cT,cU,cV,o,t,cW,W,bb,X,cX,E int32
var al,cY,bc,cZ,c0,c1,bd,c2,c3,c4,p,c5,am,be,f,bf int32
var F,an,bg,bh,bi,Y,bj,bk,Z,c6,c7,c8,bl,c9,da,db int32
var q,dc,ao,bm,g,bn,G,ap,bo,bp,bq,aa,br,bs,ab,dd int32
var de,bt,df,dg,dh,di,dj,bu,bv,aq,ar,as,at,dk int32
var u,h,bw,au,bx,av,i,v,w,by,aw,dl,bz,dm,bA,dn float64
var bB,do,bC,ax,dp,bD,dq,bE,dr,bF,ds,dt float64
var ay,H,az,bG,c,x,y,bH,z,bI,du,bJ,dv,bK,bL,bM int64
var ac,A,bN,dw,aA,aB,bO,aC,bP,dx,bQ,bR,B,bS,bT,bU int64
var bV,C,bW,dy,aD,aE,bX,aF,bY,dz,bZ,dA int64
_,_,_=cI,c0,dg
I=0
b0=m.G0
b=b0-272
m.G0=b
*_i32(a,uint32(b)+260)=I
aG= *_i32(a,uint32(l0)+28)
if aG&-2!=2{goto n
}
ad=l0+48
b2=int32(*_u8(a,uint32(l0)+56))
if uint32((b2-4)&255)<=2{goto o
}
aH=1
b3=Fn11531(m,ad,b+268,aH)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{bu=ad
bv=aH
goto g
}
p:ae=l0- -64
aI=2
b5=int32(*_u8(a,uint32(l0)+72))
if uint32((b5-4)&255)<=uint32(aI){goto q
}
b6=Fn11531(m,ae,b+264,2)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{bu=ae
bv=aI
goto g
}
r:if aG==2{goto h
}
J=l0+80
b8=int32(*_u8(a,uint32(l0)+88))
if b8&254==4{goto s
}
aJ=3
b9=Fn11530(m,J,b+260,aJ)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!=0{goto h
}
aq=J
ar=aJ
as=22
at=9
i:Fn11503(m,at,ar,0,as,aq)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
b:m.G0=b+272
return
n:Fn11502(m,2,3)
a=m.M
b1=m.ExcPending
if b1==0{aq=I
ar=I
as=0
at=1
goto i
}
a:return
g:aq=bu
ar=bv
as=24
at=9
goto i
o: *_i32(a,uint32(b)+268)=ad
goto p
q: *_i32(a,uint32(b)+264)=ae
goto r
j:cg= *_i32(a,uint32(b)+268)
d=Fn8594(m,cg,1,b+224,b+232)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if d==0{goto b
}
ci= *_i32(a,uint32(b)+264)
e=Fn8594(m,ci,2,b+208,b+216)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if e==0{goto b
}
if base.B2i32(uint32(e)<6)&base.B2i32(uint32(d)<=5)==0{goto t
}
aT=d
aU=e
u:aV=5
if af|(base.B2i32(aU==aV)|base.B2i32(aT==aV))==1{goto d
}
x= *_i64(a,uint32(b)+224)
y= *_i64(a,uint32(b)+208)
if x<=y{goto v
}
bH=x-y
if uint64(bH)<uint64(c){goto c
}
z=base.I64_div_u_s(bH,c)
if uint64(z)<33554431{goto w
}
*_i64(a,uint32(b+136))=33554432
*_i64(a,uint32(b+128))=z
*_i64(a,uint32(b+120))=c
*_i64(a,uint32(b+112))=x
*_i64(a,uint32(b)+104)=y
*_i64(a,uint32(b)+96)=z-33554431
Fn13880(m,9442143,b+96)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
k:cb=int32(*_u8(a,uint32(K)+8))
if cb==5{goto x
}
H= *_i64(a,uint32(K))
if H<0{goto y
}
az=H
z:bG=az
av=base.F64_convert_i64_u(az)
aM=base.I32_wrap_i64(int64(uint64(H)>>63))
aN=0
A:if base.F64_ne(av,float64(0))!=0{af=aN
c=bG
i=av
L=aM
goto j
}
Fn11511(m,3,9435669,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
h:aK= *_i32(a,uint32(b)+260)
if aK!=0{K=aK
goto k
}
af=0
c=1
i=float64(1)
L=I
goto j
s: *_i32(a,uint32(b)+260)=J
K=J
goto k
x:u= *_f64(a,uint32(K))
if base.F64_eq(base.F64_abs(u),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto B
}
if base.F64_ne(u,u)!=0{goto C
}
aL=base.F64_lt(u,float64(0))
if aL!=0{goto D
}
h=u
E:if base.F64_ge(h,float64(9.223372036854776e+18))|base.F64_lt(h,float64(-9.223372036854776e+18))!=0{goto F
}
ay=base.I64_trunc_sat_f64_s(h)
G:bG=ay
av=h
aM=aL
aN=base.F64_ne(base.F64_convert_i64_s(ay),h)
goto A
B:Fn11511(m,3,9074277,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
C:Fn11511(m,3,9074239,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto b
D:h=base.F64_neg(u)
goto E
F:bw=float64(1.8446744073709552e+19)
au=base.F64_copysign(base.F64_sub(h,base.F64_mul(base.F64_trunc(base.F64_mul(h,float64(5.421010862427522e-20))),bw)),h)
if base.F64_lt(au,float64(0))!=0{goto H
}
bx=au
I:ay=base.I64_trunc_sat_f64_u(bx)
goto G
H:bx=base.F64_add(au,bw)
goto I
y:if H!=int64(-9223372036854775807-1){az=0-H
goto z
}
*_i64(a,uint32(b)+192)=int64(-9223372036854775807-1)
Fn11511(m,3,9012132,b+192)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto b
c:Fn11511(m,3,9531440,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto b
e:Fn11511(m,3,8596475,0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto b
v:if x<y{goto J
}
bt=Fn13254(m)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bt
*_i32(a,uint32(b)+248)=4
dA= *_i64(a,uint32(b)+224)
*_i64(a,uint32(b)+240)=dA
dg=Fn13302(m,bt,b+240)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto b
w:bd=Fn13257(m,base.I32_wrap_i64(z)+1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bd
c3=Fn13264(m,bd)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3== -1{goto b
}
bK=z+1
bL=3
bM=bK&bL
p= *_i32(a,uint32(l1))
c5= *_i32(a,uint32(p)+16)
am= *_i32(a,uint32(p)+20)
be=c5+am<<4
if uint64(z)<uint64(bL){goto K
}
ac=0
f=be
bf=am
A=ac
bN=ac
L:dw= *_i64(a,uint32(b)+224)
F=4
*_i32(a,uint32(f+8))=F
*_i64(a,uint32(f))=A+dw
aA= *_i64(a,uint32(b)+224)
*_i32(a,uint32(f+56))=F
*_i32(a,uint32(f+40))=F
*_i32(a,uint32(f+24))=F
*_i64(a,uint32(f+48))=aA+(A+c*-3)
*_i64(a,uint32(f+32))=aA+(A+(ac-c<<1))
*_i64(a,uint32(f+16))=aA+(A+(ac-c))
an=bf+F
bg=f- -64
aB=bN+4
if bK&67108860!=aB{f=bg
bf=an
A=A-c<<2
bN=aB
goto L
}
if bM==0{Z=an
goto M
}
bh=bg
bi=an
bO=aB
N:Y=bh
bj=bi
aC=0-c*bO
bP=bM
O:dx= *_i64(a,uint32(b)+224)
*_i32(a,uint32(Y+8))=4
*_i64(a,uint32(Y))=aC+dx
bk=bj+1
bQ=bP-1
if bQ!=0{Y=Y+16
bj=bk
aC=aC-c
bP=bQ
goto O
}
Z=bk
M: *_i32(a,uint32(p)+32)=0
*_i64(a,uint32(p)+40)=base.I64_extend_i32_u(Z)
c6= *_i32(a,uint32(p)+20)
*_i32(a,uint32(p)+20)=Z
c7= *_i32(a,uint32(p)+24)
*_i32(a,uint32(p)+24)=c7+(Z-c6)
goto b
P:if base.F64_lt(v,w)!=0{goto Q
}
bc=Fn13254(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bc
*_i32(a,uint32(b)+248)=5
dt= *_f64(a,uint32(b)+232)
*_f64(a,uint32(b)+240)=dt
c0=Fn13302(m,bc,b+240)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto b
R:dl=Fn9082(m,aw,0,1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
ai=base.I32_trunc_sat_f64_u(dl)
a8=Fn13257(m,ai)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a8
cM=Fn13264(m,a8)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM== -1{goto b
}
n= *_i32(a,uint32(l1))
s= *_i32(a,uint32(n)+20)
if ai==0{goto S
}
bz= *_f64(a,uint32(b)+232)
dm= *_f64(a,uint32(b)+216)
if base.F64_ge(bz,dm)==0{goto T
}
cO= *_i32(a,uint32(n)+16)
U=cO+s<<4
a9=0
bA=bz
U: *_f64(a,uint32(U))=bA
*_i32(a,uint32(U+8))=5
V=a9+1
if uint32(ai)<=uint32(V){goto V
}
dn= *_f64(a,uint32(b)+232)
bB=base.F64_sub(dn,base.F64_mul(i,base.F64_convert_i32_u(V)))
do= *_f64(a,uint32(b)+216)
if base.F64_ge(bB,do)!=0{U=U+16
a9=V
bA=bB
goto U
}
V:cP= *_i32(a,uint32(n)+20)
D=s+V
aj=cP
l: *_i32(a,uint32(n)+20)=D
*_i32(a,uint32(n)+32)=0
*_i64(a,uint32(n)+40)=base.I64_extend_i32_u(D)
cQ= *_i32(a,uint32(n)+24)
*_i32(a,uint32(n)+24)=cQ+(D-aj)
goto b
W:cq= *_i32(a,uint32(b)+268)
cr= *_i32(a,uint32(cq))
j=int32(*_u8(a,uint32(cr)+20))
cs= *_i32(a,uint32(b)+264)
ct= *_i32(a,uint32(cs))
r=int32(*_u8(a,uint32(ct)+20))
if uint32(r)<uint32(j){goto X
}
if uint32(j)<uint32(r){goto Y
}
a7=Fn13254(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a7
*_i32(a,uint32(b)+248)=6
cH= *_i32(a,uint32(j<<2)+uint32(_consts[10]))
*_i32(a,uint32(b)+240)=cH
cI=Fn13302(m,a7,b+240)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
d:v= *_f64(a,uint32(b)+232)
w= *_f64(a,uint32(b)+216)
if base.F64_gt(v,w)==0{goto P
}
by=base.F64_sub(v,w)
if base.F64_lt(by,i)!=0{goto c
}
aw=base.F64_add(base.F64_div(by,i),float64(1))
if base.F64_ge(aw,float64(3.3554432e+07))==0{goto R
}
*_i64(a,uint32(b+32))=4719772409484279808
*_f64(a,uint32(b+24))=i
*_f64(a,uint32(b+16))=v
*_f64(a,uint32(b)+8)=w
*_f64(a,uint32(b))=base.F64_add(aw,float64(-3.3554432e+07))
Fn13880(m,8869084,b)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
Z:if af==0{goto W
}
aW=6
if base.B2i32(d!=aW)&base.B2i32(e!=aW)!=0{goto d
}
aX=0
Fn10898(m,aX,2,9434796,aX)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *(*int32)(unsafe.Add(a,_consts[11]))
if co!=0{goto b
}
goto d
t:if base.B2i32(5<uint32(e))&base.B2i32(6<=uint32(d))!=0{goto Z
}
if uint32(d)<=5{goto aa
}
if 5<uint32(e){N=d
O=e
goto f
}
aP=4
if d==7{N=aP
O=e
goto f
}
aQ=aP
aR=e
aS=9434898
ab:Fn10898(m,0,2,aS,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
N=aQ
O=aR
f:cl= *(*int32)(unsafe.Add(a,_consts[11]))
if cl!=0{goto b
}
aT=N
aU=O
goto u
aa:aO=4
if e==7{N=d
O=aO
goto f
}
aQ=d
aR=aO
aS=9435031
goto ab
X:bI=base.I64_extend_i32_s(j-r)
if bI<c{goto c
}
du=base.I64_div_s(bI,c)
aY=Fn13257(m,base.I32_wrap_i64(du)+1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aY
Fn13263(m,aY)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
k= *_i32(a,uint32(l1))
P= *_i32(a,uint32(k)+20)
if uint32(j)<uint32(r){goto ac
}
cw= *_i32(a,uint32(k)+16)
ag=j
Q=cw+P<<4
aZ=P
ad:cx= *_i32(a,uint32(ag&255<<2)+uint32(_consts[10]))
*_i32(a,uint32(Q+8))=6
*_i32(a,uint32(Q))=cx
a0=aZ+1
a1=ag-base.I32_wrap_i64(c)
if r<=a1{ag=a1
Q=Q+16
aZ=a0
goto ad
}
cy= *_i32(a,uint32(k)+20)
R=a0
a2=cy
ae: *_i32(a,uint32(k)+20)=R
*_i32(a,uint32(k)+32)=0
*_i64(a,uint32(k)+40)=base.I64_extend_i32_u(R)
cz= *_i32(a,uint32(k)+24)
*_i32(a,uint32(k)+24)=cz+(R-a2)
goto b
ac:R=P
a2=P
goto ae
Y:if L!=0{goto e
}
bJ=base.I64_extend_i32_s(r-j)
if bJ<c{goto c
}
dv=base.I64_div_s(bJ,c)
a3=Fn13257(m,base.I32_wrap_i64(dv)+1)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a3
Fn13263(m,a3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
l= *_i32(a,uint32(l1))
cC= *_i32(a,uint32(l)+16)
a4= *_i32(a,uint32(l)+20)
ah=j
S=cC+a4<<4
a5=a4
af:cD= *_i32(a,uint32(ah&255<<2)+uint32(_consts[10]))
*_i32(a,uint32(S+8))=6
*_i32(a,uint32(S))=cD
T=a5+1
a6=ah+base.I32_wrap_i64(c)
if a6<=r{ah=a6
S=S+16
a5=T
goto af
}
*_i32(a,uint32(l)+32)=0
*_i64(a,uint32(l)+40)=base.I64_extend_i32_u(T)
cE= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=T
cF= *_i32(a,uint32(l)+24)
*_i32(a,uint32(l)+24)=cF-cE+T
goto b
S:D=s
aj=s
goto l
T:D=s
aj=s
goto l
Q:if L!=0{goto e
}
bC=base.F64_sub(w,v)
if base.F64_lt(bC,i)!=0{goto c
}
ax=base.F64_add(base.F64_div(bC,i),float64(1))
if base.F64_ge(ax,float64(3.3554432e+07))!=0{goto ag
}
dp=Fn9082(m,ax,0,1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
ak=base.I32_trunc_sat_f64_u(dp)
ba=Fn13257(m,ak)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ba
cU=Fn13264(m,ba)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU== -1{goto b
}
o= *_i32(a,uint32(l1))
t= *_i32(a,uint32(o)+20)
if ak==0{goto ah
}
bD= *_f64(a,uint32(b)+232)
dq= *_f64(a,uint32(b)+216)
if base.F64_le(bD,dq)==0{goto ai
}
cW= *_i32(a,uint32(o)+16)
W=cW+t<<4
bb=0
bE=bD
aj: *_f64(a,uint32(W))=bE
*_i32(a,uint32(W+8))=5
X=bb+1
if uint32(ak)<=uint32(X){goto ak
}
dr= *_f64(a,uint32(b)+232)
bF=base.F64_add(base.F64_mul(i,base.F64_convert_i32_u(X)),dr)
ds= *_f64(a,uint32(b)+216)
if base.F64_le(bF,ds)!=0{W=W+16
bb=X
bE=bF
goto aj
}
ak:cX= *_i32(a,uint32(o)+20)
E=t+X
al=cX
m: *_i32(a,uint32(o)+20)=E
*_i32(a,uint32(o)+32)=0
*_i64(a,uint32(o)+40)=base.I64_extend_i32_u(E)
cY= *_i32(a,uint32(o)+24)
*_i32(a,uint32(o)+24)=cY+(E-al)
goto b
ag: *_i64(a,uint32(b+80))=4719772409484279808
*_f64(a,uint32(b+72))=i
*_f64(a,uint32(b- -64))=w
*_f64(a,uint32(b)+56)=v
*_f64(a,uint32(b)+48)=base.F64_add(ax,float64(-3.3554432e+07))
Fn13880(m,8869084,b+48)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto b
ah:E=t
al=t
goto m
ai:E=t
al=t
goto m
K:bh=be
bi=am
bO=0
goto N
J:if L!=0{goto e
}
bR=y-x
if uint64(bR)<uint64(c){goto c
}
B=base.I64_div_u_s(bR,c)
if 33554431<=uint64(B){goto al
}
bl=Fn13257(m,base.I32_wrap_i64(B)+1)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bl
da=Fn13264(m,bl)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da== -1{goto b
}
bS=B+1
bT=3
bU=bS&bT
q= *_i32(a,uint32(l1))
dc= *_i32(a,uint32(q)+16)
ao= *_i32(a,uint32(q)+20)
bm=dc+ao<<4
if uint64(B)<uint64(bT){goto am
}
bV=0
g=bm
bn=ao
C=bV
bW=bV
an:dy= *_i64(a,uint32(b)+224)
G=4
*_i32(a,uint32(g+8))=G
*_i64(a,uint32(g))=C+dy
aD= *_i64(a,uint32(b)+224)
*_i32(a,uint32(g+56))=G
*_i32(a,uint32(g+40))=G
*_i32(a,uint32(g+24))=G
*_i64(a,uint32(g+48))=aD+(C+c*3)
*_i64(a,uint32(g+32))=aD+(C+c<<1)
*_i64(a,uint32(g+16))=aD+(C+c)
ap=bn+G
bo=g- -64
aE=bW+4
if bS&67108860!=aE{g=bo
bn=ap
C=C+c<<2
bW=aE
goto an
}
if bU==0{ab=ap
goto ao
}
bp=bo
bq=ap
bX=aE
ap:aa=bp
br=bq
aF=c*bX
bY=bU
aq:dz= *_i64(a,uint32(b)+224)
*_i32(a,uint32(aa+8))=4
*_i64(a,uint32(aa))=aF+dz
bs=br+1
bZ=bY-1
if bZ!=0{aa=aa+16
br=bs
aF=aF+c
bY=bZ
goto aq
}
ab=bs
ao: *_i32(a,uint32(q)+32)=0
*_i64(a,uint32(q)+40)=base.I64_extend_i32_u(ab)
dd= *_i32(a,uint32(q)+20)
*_i32(a,uint32(q)+20)=ab
de= *_i32(a,uint32(q)+24)
*_i32(a,uint32(q)+24)=de+(ab-dd)
goto b
al: *_i64(a,uint32(b+184))=33554432
*_i64(a,uint32(b+176))=B
*_i64(a,uint32(b+168))=c
*_i64(a,uint32(b+160))=y
*_i64(a,uint32(b)+152)=x
*_i64(a,uint32(b)+144)=B-33554431
Fn13880(m,9442143,b+144)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto b
am:bp=bm
bq=ao
bX=0
goto ap
}
func Fn13213(m*base.Module,l0 int32,l1 int32){a:=m.M
var dm,b,k,c,d,a5,dn,x,as,bY,do,bZ,dp,R,a6,b0 int32
var S,b1,dq,a7,b2,dr,ds,a8,a9,at,au,b3,E,F,dt,du int32
var G,dv,ba,av,b4,dw,dx,aw,bb,b5,T,ax,b6,U,dy,bc int32
var b7,dz,dA,bd,be,ay,az,b8,H,y,z,bf,dB,dC,I,aA int32
var aB,J,aC,bg,aD,dD,aE,b9,V,ca,aF,W,dE,bh,cb,dF int32
var dG,bi,bj,aG,aH,cc,cd,ce,cf,dH,X,cg,bk,dI,ch,Y int32
var bl,aI,dJ,dK,bm,dL,aJ,ci,Z,aa,cj,ab,dM,dN,bn,dO int32
var bo,ck,dP,dQ,bp,bq,aK,aL,cl,cm,cn,co,br,cp,cq,dR int32
var dS,dT,bs,cr,A,e,f,dU,l,aM,cs,dV,ct,dW,aN,cu int32
var n,o,bt,bu,aO,cv,bv,dX,cw,dY,bw,dZ,d0,bx,d1,K int32
var d2,d3,cx,cy,d4,d5,ac,d6,cz,d7,d8,by,bz,r,s,cA int32
var t,u,d9,cB,cC,ea,cD,eb,ad,cE,ec,ed,cF,ee,ef,eg int32
var bA,eh,bB,ei,ej,ek,cG,el,em,cH,cI,cJ,en,cK,eo,aP int32
var cL,p,q,bC,bD,aQ,cM,bE,ep,cN,eq,bF,er,es,bG,et int32
var L,eu,ev,cO,cP,ew,ex,ae,ey,cQ,ez,eA,bH,bI,v,w int32
var cR,B,eB,bJ,aR,eC,cS,aS,cT,af,ag,eD,ah,eE,cU,eF int32
var eG,bK,bL,aT,aU,cV,ai,C,D,bM,bN,eH,aV,aW,N,O int32
var aX,bO,aY,eI,P,eJ,cW,cX,aZ,aj,ak,eK,al,eL,cY,eM int32
var eN,bP,bQ,a0,a1,cZ,c0,c1,c2,eO,am,eP,c3,c4,an,bR int32
var a2,eQ,eR,bS,eS,Q,eT,c5,ao,ap,c6,aq,eU,eV,bT,eW int32
var ar,eX,c7,eY,eZ,bU,bV,a3,a4,c8,c9,da,db,i,g,bW int32
var dc,dd,de,df,dg,e0,h,j,bX,dh,di,dj,dk,dl int32
_,_,_=dR,d4,ew
dm=m.G0
b=dm-16
m.G0=b
k=l0
c=l1
d=0
f:a5= *_i32(a,uint32(k)+4)
if a5&-1073741824!=1073741824{h=c
j=d
goto b
}
dn= *_i32(a,uint32(k))
if dn!=0{br=k
cp=a5
goto A
}
x=k
as=a5
B:bY=as&15
if bY!=10{goto C
}
dH=int32(*_u8(a,uint32(x)+17))
if dH&2==0{h=c
j=d
goto b
}
X= *_i32(a,uint32(x)+8)
cg= *_i32(a,uint32(X)+4)
if-1073741825<cg{h=c
j=d
goto b
}
bk=cg&1073741823|1073741824
*_i32(a,uint32(X)+4)=bk
dI= *_i32(a,uint32(X))
if dI==0{x=X
as=bk
goto B
}
br=X
cp=bk
A: *_i32(a,uint32(br)+4)=cp&1073741823
cq= *_i32(a,uint32(c)+4)
if cq==0{goto D
}
bs=cq
E:cr=0
*_i32(a,uint32(bs))=cr
A=br
e=cr
f=bs
g:dU= *_i32(a,uint32(A)+4)
l=A
aM=dU
F:cs=aM&15
if cs!=10{goto G
}
eO=int32(*_u8(a,uint32(l)+17))
if eO&2==0{i=e
g=f
goto c
}
am= *_i32(a,uint32(l)+8)
eP= *_i32(a,uint32(am))
*_i32(a,uint32(am))=eP+1
c3= *_i32(a,uint32(am)+4)
if uint32(c3)<1073741824{i=e
g=f
goto c
}
c4=c3&1073741823
*_i32(a,uint32(am)+4)=c4
l=am
aM=c4
goto F
H:m.G0=b+16
return
b:if j==0{goto I
}
dh=j-1
di=h
dj=dh
dk=h+dh<<2+8
J:dl= *_i32(a,uint32(dk))
if dl!=0{k=dl
c=di
d=dj
goto f
}
K:goto H
L:if bf==0{h=y
j=z
goto b
}
ch= *_i32(a,uint32(H)+16)
Y=ch
bl=ch+32
aI=1-bf
M:dJ=int32(*_u8(a,uint32(Y+8)))
if dJ==12{goto N
}
bm=Y
O:dL=int32(*_u8(a,uint32(bm)+9))
if dL&2==0{goto l
}
aJ= *_i32(a,uint32(bm))
ci= *_i32(a,uint32(aJ)+4)
if-1073741825<ci{goto l
}
*_i32(a,uint32(aJ)+4)=ci&1073741823|1073741824
if aI==0{k=aJ
c=y
d=z
goto f
}
Z=y
aa=bl
cj=0
ab=z
P:dM=int32(*_u8(a,uint32(aa+8)))
if dM==12{goto Q
}
bn=aa
R:dO=int32(*_u8(a,uint32(bn)+9))
if dO&2==0{aK=Z
aL=ab
goto m
}
bo= *_i32(a,uint32(bn))
ck= *_i32(a,uint32(bo)+4)
if-1073741825<ck{aK=Z
aL=ab
goto m
}
*_i32(a,uint32(bo)+4)=ck&1073741823|1073741824
if ab==1022{goto S
}
bp=Z
bq=ab
T: *_i32(a,uint32(bp+bq<<2)+8)=bo
aK=bp
aL=bq+1
m:cl=cj-1
if cl!=aI{Z=aK
aa=aa+32
cj=cl
ab=aL
goto P
}
k=aJ
c=aK
d=aL
goto f
C:switch bY-7{case 0:H=x
y=c
z=d
goto h
case 1:goto U
default:h=c
j=d
goto b
}
i:if aB==0{h=I
j=J
goto b
}
aC=aA
bg=aA+16
aD=1-aB
V:dD=int32(*_u8(a,uint32(aC+9)))
if dD&2==0{goto n
}
aE= *_i32(a,uint32(aC))
b9= *_i32(a,uint32(aE)+4)
if-1073741825<b9{goto n
}
*_i32(a,uint32(aE)+4)=b9&1073741823|1073741824
if aD==0{k=aE
c=I
d=J
goto f
}
V=I
ca=0
aF=bg
W=J
W:dE=int32(*_u8(a,uint32(aF+9)))
if dE&2==0{aG=V
aH=W
goto o
}
bh= *_i32(a,uint32(aF))
cb= *_i32(a,uint32(bh)+4)
if-1073741825<cb{aG=V
aH=W
goto o
}
*_i32(a,uint32(bh)+4)=cb&1073741823|1073741824
if W==1022{goto X
}
bi=V
bj=W
Y: *_i32(a,uint32(bi+bj<<2)+8)=bh
aG=bi
aH=bj+1
o:cc=ca-1
if cc!=aD{V=aG
ca=cc
aF=aF+16
W=aH
goto W
}
k=aE
c=aG
d=aH
goto f
h:bf= *_i32(a,uint32(H)+20)
dB=int32(*_u8(a,uint32(H)+8))
if dB&4==0{goto L
}
dC= *_i32(a,uint32(H)+16)
I=y
aA=dC
aB=bf
J=z
goto i
U:if as&512!=0{h=c
j=d
goto b
}
if as&128==0{E=c
F=d
goto p
}
Fn13824(m,x,b+4,b)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bZ= *_i32(a,uint32(b))
if bZ==0{E=c
F=d
goto p
}
dp= *_i32(a,uint32(b)+4)
R=c
a6=dp
b0=bZ
S=d
Z:b1= *_i32(a,uint32(a6))
dq=int32(*_u8(a,uint32(b1)+9))
if dq&2==0{at=R
au=S
goto q
}
a7= *_i32(a,uint32(b1))
b2= *_i32(a,uint32(a7)+4)
if-1073741825<b2{at=R
au=S
goto q
}
*_i32(a,uint32(a7)+4)=b2&1073741823|1073741824
if S==1022{goto aa
}
a8=R
a9=S
ab: *_i32(a,uint32(a8+a9<<2)+8)=a7
at=a8
au=a9+1
q:b3=b0-1
if b3!=0{R=at
a6=a6+16
b0=b3
S=au
goto Z
}
E=at
F=au
p:dt= *_i32(a,uint32(x)+20)
du= *_i32(a,uint32(dt)+88)
G=m.T0[du].(func(*base.Module,int32,int32,int32)int32)(m,x,b+4,b)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
ba= *_i32(a,uint32(b)+4)
av= *_i32(a,uint32(b))
if G==0{I=E
aA=ba
aB=av
J=F
goto i
}
b4= *_i32(a,uint32(G)+4)
if-1073741825<b4{I=E
aA=ba
aB=av
J=F
goto i
}
*_i32(a,uint32(G)+4)=b4&1073741823|1073741824
if F==1022{goto ac
}
aw=E
bb=F
ad: *_i32(a,uint32(aw+bb<<2)+8)=G
b5=bb+1
if av==0{H=G
y=aw
z=b5
goto h
}
T=aw
ax=ba
b6=av
U=b5
ae:dy=int32(*_u8(a,uint32(ax+9)))
if dy&2==0{ay=T
az=U
goto r
}
bc= *_i32(a,uint32(ax))
b7= *_i32(a,uint32(bc)+4)
if-1073741825<b7{ay=T
az=U
goto r
}
*_i32(a,uint32(bc)+4)=b7&1073741823|1073741824
if U==1022{goto af
}
bd=T
be=U
ag: *_i32(a,uint32(bd+be<<2)+8)=bc
ay=bd
az=be+1
r:b8=b6-1
if b8!=0{T=ay
ax=ax+16
b6=b8
U=az
goto ae
}
H=G
y=ay
z=az
goto h
a:return
aa:dr=Fn13212(m,R)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
a8=dr
a9=0
goto ab
ac:dw=Fn13212(m,E)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
aw=dw
bb=0
goto ad
af:dz=Fn13212(m,T)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
bd=dz
be=0
goto ag
ah:h=I
j=J
goto b
n:cd=16
ce=1
cf=aD+ce
if cf!=ce{aC=aC+cd
bg=bg+cd
aD=cf
goto V
}
goto ah
X:dF=Fn13212(m,V)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
bi=dF
bj=0
goto Y
ai:h=y
j=z
goto b
N:dK= *_i32(a,uint32(Y))
bm=dK
goto O
l:cm=32
cn=1
co=aI+cn
if co!=cn{Y=Y+cm
bl=bl+cm
aI=co
goto M
}
goto ai
Q:dN= *_i32(a,uint32(aa))
bn=dN
goto R
S:dP=Fn13212(m,Z)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bp=dP
bq=0
goto T
D:dR=Fn13212(m,c)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT= *_i32(a,uint32(c)+4)
bs=dT
goto E
aj:e0= *_i32(a,uint32(c)+4)
*_i32(a,uint32(e0))=c
h=c
j=d
goto b
c:if i==0{goto ak
}
dc=i-1
dd=dc
de=g
df=g+dc<<2+8
al:dg= *_i32(a,uint32(df))
if dg!=0{A=dg
e=dd
f=de
goto g
}
am:goto aj
an:if bN==0{i=C
g=D
goto c
}
an=bM
bR=bM+32
a2=1-bN
ao:eQ=int32(*_u8(a,uint32(an+8)))
if eQ==12{goto ap
}
bS=an
aq:eS=int32(*_u8(a,uint32(bS)+9))
if eS&2==0{goto s
}
Q= *_i32(a,uint32(bS))
eT= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=eT+1
c5= *_i32(a,uint32(Q)+4)
if uint32(c5)<1073741824{goto s
}
*_i32(a,uint32(Q)+4)=c5&1073741823
if a2==0{A=Q
e=C
f=D
goto g
}
ao=bR
ap=C
c6=0
aq=D
ar:eU=int32(*_u8(a,uint32(ao+8)))
if eU==12{goto as
}
bT=ao
at:eW=int32(*_u8(a,uint32(bT)+9))
if eW&2==0{a3=ap
a4=aq
goto t
}
ar= *_i32(a,uint32(bT))
eX= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=eX+1
c7= *_i32(a,uint32(ar)+4)
if uint32(c7)<1073741824{a3=ap
a4=aq
goto t
}
*_i32(a,uint32(ar)+4)=c7&1073741823
if ap==1022{goto au
}
bU=ap
bV=aq
av: *_i32(a,uint32(bV+bU<<2)+8)=ar
a3=bU+1
a4=bV
t:c8=c6-1
if c8!=a2{ao=ao+32
ap=a3
c6=c8
aq=a4
goto ar
}
A=Q
e=a3
f=a4
goto g
G:switch cs-7{case 0:ai=l
C=e
D=f
goto j
case 1:goto aw
default:i=e
g=f
goto c
}
k:if aW==0{i=N
g=O
goto c
}
aX=aV
bO=aV+25
aY=1-aW
ax:eI=int32(*_u8(a,uint32(aX+9)))
if eI&2==0{goto u
}
P= *_i32(a,uint32(aX))
eJ= *_i32(a,uint32(P))
*_i32(a,uint32(P))=eJ+1
cW= *_i32(a,uint32(P)+4)
if uint32(cW)<1073741824{goto u
}
*_i32(a,uint32(P)+4)=cW&1073741823
if aY==0{A=P
e=N
f=O
goto g
}
cX=0
aZ=bO
aj=N
ak=O
ay:eK=int32(*_u8(a,uint32(aZ)))
if eK&2==0{a0=aj
a1=ak
goto v
}
al= *_i32(a,uint32(aZ-9))
eL= *_i32(a,uint32(al))
*_i32(a,uint32(al))=eL+1
cY= *_i32(a,uint32(al)+4)
if uint32(cY)<1073741824{a0=aj
a1=ak
goto v
}
*_i32(a,uint32(al)+4)=cY&1073741823
if aj==1022{goto az
}
bP=aj
bQ=ak
aA: *_i32(a,uint32(bQ+bP<<2)+8)=al
a0=bP+1
a1=bQ
v:cZ=cX-1
if cZ!=aY{cX=cZ
aZ=aZ+16
aj=a0
ak=a1
goto ay
}
A=P
e=a0
f=a1
goto g
j:bM= *_i32(a,uint32(ai)+16)
bN= *_i32(a,uint32(ai)+20)
eH=int32(*_u8(a,uint32(ai)+8))
if eH&4==0{goto an
}
aV=bM
aW=bN
N=C
O=D
goto k
aw:if aM&512!=0{i=e
g=f
goto c
}
if aM&128==0{t=e
u=f
goto w
}
Fn13823(m,l,b+12,b+8)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
ct= *_i32(a,uint32(b)+8)
if ct==0{t=e
u=f
goto w
}
dW= *_i32(a,uint32(b)+12)
aN=dW
cu=ct
n=e
o=f
aB:bt= *_i32(a,uint32(aN))
bu= *_i32(a,uint32(bt)+8)
if bu&512==0{r=n
s=o
goto d
}
*_i32(a,uint32(bt)+8)=bu& -65537
aO= *_i32(a,uint32(aN+16))
cv= *_i32(a,uint32(aO)+4)
if cv<= -1073741825{goto aC
}
if bu&131072!=0{r=n
s=o
goto d
}
ac= *_i32(a,uint32(bt))
d6= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=d6+1
cz= *_i32(a,uint32(ac)+4)
if uint32(cz)<1073741824{r=n
s=o
goto d
}
*_i32(a,uint32(ac)+4)=cz&1073741823
if n==1022{goto aD
}
by=n
bz=o
aE: *_i32(a,uint32(bz+by<<2)+8)=ac
r=by+1
s=bz
d:cA=cu-2
if cA!=0{aN=aN+32
cu=cA
n=r
o=s
goto aB
}
t=r
u=s
w:d9= *_i32(a,uint32(l)+20)
cB= *_i32(a,uint32(d9)+88)
if cB==9815{goto aF
}
B=m.T0[cB].(func(*base.Module,int32,int32,int32)int32)(m,l,b+12,b+8)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
bJ= *_i32(a,uint32(b)+12)
aR= *_i32(a,uint32(b)+8)
if B==0{aV=bJ
aW=aR
N=t
O=u
goto k
}
eC= *_i32(a,uint32(B))
*_i32(a,uint32(B))=eC+1
cS= *_i32(a,uint32(B)+4)
if uint32(cS)<1073741824{aV=bJ
aW=aR
N=t
O=u
goto k
}
*_i32(a,uint32(B)+4)=cS&1073741823
if aR==0{ai=B
C=t
D=u
goto j
}
aS=bJ
cT=aR
af=t
ag=u
aG:eD=int32(*_u8(a,uint32(aS+9)))
if eD&2==0{aT=af
aU=ag
goto x
}
ah= *_i32(a,uint32(aS))
eE= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=eE+1
cU= *_i32(a,uint32(ah)+4)
if uint32(cU)<1073741824{aT=af
aU=ag
goto x
}
*_i32(a,uint32(ah)+4)=cU&1073741823
if af==1022{goto aH
}
bK=af
bL=ag
aI: *_i32(a,uint32(bL+bK<<2)+8)=ah
aT=bK+1
aU=bL
x:cV=cT-1
if cV!=0{aS=aS+16
cT=cV
af=aT
ag=aU
goto aG
}
ai=B
C=aT
D=aU
goto j
aC:if cv&1073740800!=0{r=n
s=o
goto d
}
bv= *(*int32)(unsafe.Add(a,_consts[12]))
if bv!=0{goto aJ
}
bw= *(*int32)(unsafe.Add(a,_consts[13]))
dZ= *(*int32)(unsafe.Add(a,_consts[14]))
if bw!=dZ{goto aK
}
Fn13208(m)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
bx= *(*int32)(unsafe.Add(a,_consts[13]))
d1= *(*int32)(unsafe.Add(a,_consts[14]))
if bx==d1{r=n
s=o
goto d
}
*(*int32)(unsafe.Add(a,_consts[13]))=bx+1
K=bx
y:d2= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(d2+K<<2))=aO
d3= *_i32(a,uint32(aO)+4)
cx=524288
if uint32(cx)<=uint32(K){goto aL
}
cy=K
aM: *_i32(a,uint32(aO)+4)=d3&-1073740801+cy<<10
d4=28093232
d5= *(*int32)(unsafe.Add(a,_consts[16]))
*(*int32)(unsafe.Add(a,_consts[16]))=d5+1
r=n
s=o
goto d
aJ:dX= *(*int32)(unsafe.Add(a,_consts[15]))
cw=2
dY= *_i32(a,uint32(dX+bv<<(uint(cw)%32)))
*(*int32)(unsafe.Add(a,_consts[12]))=int32(uint32(dY)>>(uint(cw)%32))
K=bv
goto y
aK: *(*int32)(unsafe.Add(a,_consts[13]))=bw+1
K=bw
goto y
aL:cy=K&524287|cx
goto aM
aD:d7=Fn13212(m,o)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
by=0
bz=d7
goto aE
aF:cC=28090392
ea= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[18]))=ea
cD= *_i32(a,uint32(l-36))
if cD!=0{goto aN
}
aO:cJ= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b+12))=cJ
en= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b+8))=(en-cJ)>>4
cK= *_i32(a,uint32(b)+8)
if cK==0{i=t
g=u
goto c
}
eo= *_i32(a,uint32(b)+12)
aP=eo
cL=cK
p=t
q=u
aP:bC= *_i32(a,uint32(aP+16))
bD= *_i32(a,uint32(bC)+8)
if bD&512==0{v=p
w=q
goto e
}
*_i32(a,uint32(bC)+8)=bD& -131073
aQ= *_i32(a,uint32(aP))
cM= *_i32(a,uint32(aQ)+4)
if cM<= -1073741825{goto aQ
}
if bD&65536!=0{v=p
w=q
goto e
}
ae= *_i32(a,uint32(bC))
ey= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=ey+1
cQ= *_i32(a,uint32(ae)+4)
if uint32(cQ)<1073741824{v=p
w=q
goto e
}
*_i32(a,uint32(ae)+4)=cQ&1073741823
if p==1022{goto aR
}
bH=p
bI=q
aS: *_i32(a,uint32(bI+bH<<2)+8)=ae
v=bH+1
w=bI
e:cR=cL-2
if cR!=0{aP=aP+32
cL=cR
p=v
q=w
goto aP
}
i=v
g=w
goto c
aN:eb= *_i32(a,uint32(l-40))
ad=eb
cE=cD<<5
aT:ec=int32(*_u8(a,uint32(ad+8)))
if ec!=0{goto aU
}
aV:cH=32
cI=cE-cH
if cI!=0{ad=ad+cH
cE=cI
goto aT
}
goto aO
aU:ed= *_i32(a,uint32(ad+16))
cF= *(*int32)(unsafe.Add(a,_consts[18]))
ee= *(*int32)(unsafe.Add(a,_consts[19]))
if cF==ee{goto aW
}
bA=cF
aX: *_i32(a,uint32(bA)+8)=776
*_i32(a,uint32(bA))=ed<<3
eh= *(*int32)(unsafe.Add(a,_consts[18]))
bB=eh+16
*(*int32)(unsafe.Add(a,_consts[18]))=bB
ei= *(*int32)(unsafe.Add(a,_consts[19]))
if ei==bB{goto aY
}
cG=bB
aZ: *_i32(a,uint32(cG))=ad
el= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(el)+8)=13
em= *(*int32)(unsafe.Add(a,_consts[18]))
*(*int32)(unsafe.Add(a,_consts[18]))=em+16
goto aV
aW:Fn13218(m,cC)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
eg= *(*int32)(unsafe.Add(a,_consts[18]))
bA=eg
goto aX
aY:Fn13218(m,cC)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek= *(*int32)(unsafe.Add(a,_consts[18]))
cG=ek
goto aZ
aQ:if cM&1073740800!=0{v=p
w=q
goto e
}
bE= *(*int32)(unsafe.Add(a,_consts[12]))
if bE!=0{goto a0
}
bF= *(*int32)(unsafe.Add(a,_consts[13]))
er= *(*int32)(unsafe.Add(a,_consts[14]))
if bF!=er{goto a1
}
Fn13208(m)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
bG= *(*int32)(unsafe.Add(a,_consts[13]))
et= *(*int32)(unsafe.Add(a,_consts[14]))
if bG==et{v=p
w=q
goto e
}
*(*int32)(unsafe.Add(a,_consts[13]))=bG+1
L=bG
z:eu= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(eu+L<<2))=aQ
ev= *_i32(a,uint32(aQ)+4)
cO=524288
if uint32(cO)<=uint32(L){goto a2
}
cP=L
a3: *_i32(a,uint32(aQ)+4)=ev&-1073740801+cP<<10
ew=28093232
ex= *(*int32)(unsafe.Add(a,_consts[16]))
*(*int32)(unsafe.Add(a,_consts[16]))=ex+1
v=p
w=q
goto e
a0:ep= *(*int32)(unsafe.Add(a,_consts[15]))
cN=2
eq= *_i32(a,uint32(ep+bE<<(uint(cN)%32)))
*(*int32)(unsafe.Add(a,_consts[12]))=int32(uint32(eq)>>(uint(cN)%32))
L=bE
goto z
a1: *(*int32)(unsafe.Add(a,_consts[13]))=bF+1
L=bF
goto z
a2:cP=L&524287|cO
goto a3
aR:ez=Fn13212(m,q)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
bH=0
bI=ez
goto aS
aH:eF=Fn13212(m,ag)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
bK=0
bL=eF
goto aI
a4:i=N
g=O
goto c
u:c0=16
c1=1
c2=aY+c1
if c2!=c1{aX=aX+c0
bO=bO+c0
aY=c2
goto ax
}
goto a4
az:eM=Fn13212(m,ak)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
bP=0
bQ=eM
goto aA
a5:i=C
g=D
goto c
ap:eR= *_i32(a,uint32(an))
bS=eR
goto aq
s:c9=32
da=1
db=a2+da
if db!=da{an=an+c9
bR=bR+c9
a2=db
goto ao
}
goto a5
as:eV= *_i32(a,uint32(ao))
bT=eV
goto at
au:eY=Fn13212(m,aq)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
bU=0
bV=eY
goto av
ak:bW= *_i32(a,uint32(g))
if bW==0{goto am
}
dd=1021
de=bW
df=bW+4092
goto al
I:bX= *_i32(a,uint32(h))
if bX==0{goto K
}
di=bX
dj=1021
dk=bX+4092
goto J
}
func Fn14930(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var fn,c,cn,co,cp,bq,cq,a1,br,j,d,f,cr,a2,cs,b int32
var ct,cu,cv,cw,z,bs,cx,a3,cy,bt,fo,bu,cz,cA,s,N int32
var fp,a4,aA,fq,A,bv,g,e,t,bw,cB,cC,cD,a5,bx,cE int32
var fr,cF,aB,fs,ft,cG,by,fu,B,aC,bz,cH,a6,cI,cJ,cK int32
var X,cL,cM,cN,cO,cP,aD,Y,fv,fw,cQ,bA,Z,fx,fy,cR int32
var O,a7,cS,cT,cU,cV,cW,aa,cX,cY,cZ,c0,c1,aE,ab,fz int32
var fA,c2,bB,ac,fB,fC,c3,bC,c4,C,fD,fE,fF,fG,fH,fI int32
var fJ,fK,fL,k,fM,a8,bD,fN,bE,P,Q,bF,D,E,c5,aF int32
var l,bG,c6,fO,c7,aG,fP,fQ,c8,bH,fR,F,aH,bI,c9,a9 int32
var da,db,dc,ad,dd,de,df,dg,dh,aI,ae,fS,fT,di,bJ,af int32
var fU,fV,dj,R,ba,dk,dl,dm,dn,do,ag,dp,dq,dr,ds,dt int32
var aJ,ah,fW,fX,du,bK,ai,fY,fZ,dv,bL,bM,dw,dx,n,h int32
var i,f0,f1,f2,f3,f4,f5,f6,f7,f8,p,dy,dz,dA,aK,o int32
var bN,dB,f9,dC,aL,ga,gb,dD,bO,gc,G,aM,bP,dE,bb,dF int32
var dG,dH,aj,dI,dJ,dK,dL,dM,aN,ak,gd,ge,dN,bQ,al,gf int32
var gg,dO,S,bc,dP,dQ,dR,dS,dT,am,dU,dV,dW,dX,dY,aO int32
var an,gh,gi,dZ,bR,ao,gj,gk,d0,bS,bT,d1,d2,H,x,y int32
var gl,gm,gn,gp,gq,gr,gs,gt,gu,q,d3,d4,d5,bU,bV,aP int32
var u,I,J,d6,bd,gv,bW,bX,aQ,be,bY,gw,gx,d7,d8,d9 int32
var bf,bg,K,bZ,b0,b1,T,U,bh,aR,ap,ea,eb,ec,ed,ee int32
var ef,aS,aq,eg,eh,ei,ej,ar,b2,ek,b3,b4,el,gy,b5,em int32
var en,eo,ep,eq,v,w,gz,er,gA,es,gB,et,gC,eu,gD,ev int32
var gE,ew,gF,ex,gG,ey,ez,gH,b6,gI,gJ,gK,eA,V,eB,gL int32
var eC,bi,gM,bj,eD,eE,eF,eG,b7,eH,bk,eI,b8,gN,b9,eJ int32
var eK,r,ca,as,cb,eL,cc,bl,cd,bm,ce,eM,gO,eN,aT,gP int32
var gQ,eO,cf,gR,eP,L,aU,cg,eQ,bn,eR,eS,eT,at,eU,eV int32
var eW,eX,eY,aV,au,gS,gT,eZ,ch,av,gU,gV,e0,W,bo,e1 int32
var e2,e3,e4,e5,aw,e6,e7,e8,e9,fa,aW,ax,gW,gX,fb,ci int32
var ay,gY,gZ,fc,cj,ck,fd,g0,az,fe,g1,ff,g2,fg,bp,aX int32
var aY,aZ,a0,fh,fi,fj,fk int32
var fl,cl,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd,he,hf,hg int64
var hh,hi,fm,cm,hj,hk,hl,hm int64
_,_,_,_,_,_=ft,fM,fQ,gb,gv,gQ
fn=m.G0
c=fn-16
m.G0=c
cn= *_i32(a,uint32(l2)+4)
co= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
cp= *_i32(a,uint32(l0)+196)
bq=4
cq= *_i32(a,uint32(l0)+200)
if uint32(cq)<=uint32(bq){goto K
}
a1=cq
L:if 6<=uint32(a1){goto M
}
br=a1
N:j= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
f=j+d
cr=base.B2i32(l3==f)
a2= *_i32(a,uint32(l0)+28)
cs=8
b=l3+l4
ct=b-15
cu=a2+j
cv=ct-cu
if uint32(cs)<=uint32(cv){goto O
}
cw=cv
P:z=b-16
if uint32(cu)<=uint32(z){goto Q
}
bs=0
R:if uint32(a2)<uint32(a2+bs){goto S
}
T:if cr<l4-16{goto U
}
fh=l3
fi=co
fj=cn
V: *_i32(a,uint32(l2)+4)=fj
*_i32(a,uint32(l2))=fi
m.G0=c+16
return b-fh
K:a1=bq
goto L
M:br=6
goto N
O:cw=cs
goto P
Q:bs=cw
goto R
S:cx= *_i32(a,uint32(l0)+36)
fl=base.I64_extend_i32_u(56-cx)
cl= *_i64(a,uint32(l0)+80)
a3=a2
cy=bs
W:bt=a3+j
switch br-5{case 0:goto X
case 1:goto Y
default:}
fo= *_i32(a,uint32(bt))
bu=int32(uint32(fo*-1640531535^base.I32_wrap_i64(cl))>>(uint(24-cx)%32))
q: *_i32(a,uint32(l0+44+a3&7<<2))=bu
cz=1
cA=cy-cz
if cA!=0{a3=a3+cz
cy=cA
goto W
}
goto T
Y:g4= *_i64(a,uint32(bt))
bu=base.I32_wrap_i64(int64(uint64(g4*-3523014627193847808^cl)>>(uint(fl)%64)))
goto q
X:g3= *_i64(a,uint32(bt))
bu=base.I32_wrap_i64(int64(uint64(g3*-3523014627271114752^cl)>>(uint(fl)%64)))
goto q
U:if uint32(bq)<uint32(cp){goto Z
}
s=4
aa:N= *_i32(a,uint32(l0)+8)
fp= *_i32(a,uint32(l0)+16)
a4=d+N
aA=b-32
fq= *_i32(a,uint32(l0)+184)
A=int32(1)<<(uint(fq)%32)
bv=a1-4
g=l3
e=l3+cr
t=co
bw=cn
ab:cB=1
cC=e+cB
cD=e-j
a5=cD+cB
bx= *_i32(a,uint32(l0)+16)
if uint32(A)<uint32(a5-bx){goto ac
}
cE=bx
ad:fr= *_i32(a,uint32(l0)+24)
if fr!=0{goto ae
}
cF=cE
af:if uint32(a5-cF)<uint32(t){C=0
goto g
}
aB=a5-t
if 4294967292<uint32(aB-d){C=0
goto g
}
fs= *_i32(a,uint32(cC))
ft=base.B2i32(uint32(aB)<uint32(d))
if uint32(aB)<uint32(d){goto ag
}
cG=j
ah:by=cG+aB
fu= *_i32(a,uint32(by))
if fs!=fu{C=0
goto g
}
B=e+5
aC=by+4
if uint32(aB)<uint32(d){goto ai
}
bz=b
aj:cH=B+(bz-aC)
if uint32(cH)<uint32(b){goto ak
}
a6=b
al:cI=a6-3
if uint32(B)<uint32(cI){goto am
}
aD=aC
Y=B
an:if uint32(a6-1)<=uint32(Y){bA=aD
Z=Y
goto r
}
fv=int32(*_u16(a,uint32(aD)))
fw=int32(*_u16(a,uint32(Y)))
if fv!=fw{bA=aD
Z=Y
goto r
}
cQ=2
bA=aD+cQ
Z=Y+cQ
r:if uint32(Z)<uint32(a6){goto ao
}
cR=Z
ap:O=cR-B
s:if bz==O+aC{goto aq
}
c4=O
ar:C=c4+4
g: *_i32(a,uint32(c)+12)=999999999
switch bv{case 0:goto as
case 1:goto at
default:}
switch s-4{case 0:goto au
case 1:goto av
default:}
fL=Fn14926(m,l0,e,b,c+12)
a=m.M
k=fL
a:fM=base.B2i32(uint32(C)<uint32(k))
if uint32(C)<uint32(k){goto aw
}
a8=C
ax:if 4<=uint32(a8){goto ay
}
eA=e-g
*_i32(a,uint32(l0)+220)=base.B2i32(2303<uint32(eA))
aX=g
aY=e+int32(uint32(eA)>>8)+1
aZ=t
a0=bw
h:if uint32(aY)<uint32(z){g=aX
e=aY
t=aZ
bw=a0
goto ab
}
fh=aX
fi=aZ
fj=a0
goto V
Z:s=cp
goto aa
ac:cE=a5-A
goto ad
ae:cF=bx
goto af
ag:cG=N
goto ah
ai:bz=a4
goto aj
az:O=int32(uint32(base.I32_ctz(cJ^cK))>>3)
goto s
ak:a6=cH
goto al
am:cJ= *_i32(a,uint32(aC))
cK= *_i32(a,uint32(B))
if cJ!=cK{goto az
}
X=0
aA:cL=X+(e+9)
if uint32(cI)<=uint32(cL){goto aB
}
cM=X+4
cN= *_i32(a,uint32(X+(by+8)))
cO= *_i32(a,uint32(cL))
if cN==cO{X=cM
goto aA
}
O=int32(uint32(base.I32_ctz(cO^cN))>>3)+cM
goto s
aB:cP=4
aD=aC+X+cP
Y=B+X+cP
goto an
ao:fx=int32(*_u8(a,uint32(bA)))
fy=int32(*_u8(a,uint32(Z)))
cR=Z+base.B2i32(fx==fy)
goto ap
aq:a7=B+O
cS=b-3
if uint32(cS)<=uint32(a7){goto aC
}
cT= *_i32(a,uint32(f))
cU= *_i32(a,uint32(a7))
if cT!=cU{goto aD
}
cV=4
cW=B+O
aa=0
aE:cX=cW+cV+aa
if uint32(cS)<=uint32(cX){goto aF
}
cY=aa+4
cZ= *_i32(a,uint32(aa+(f+cV)))
c0= *_i32(a,uint32(cX))
if cZ==c0{aa=cY
goto aE
}
bC=int32(uint32(base.I32_ctz(cZ^c0))>>3)+cY
t:c4=bC+O
goto ar
aD:bC=int32(uint32(base.I32_ctz(cT^cU))>>3)
goto t
i:if uint32(ac)<uint32(b){goto aG
}
c3=ac
aH:bC=c3-a7
goto t
u:if uint32(b-1)<=uint32(ab){bB=aE
ac=ab
goto i
}
fz=int32(*_u16(a,uint32(aE)))
fA=int32(*_u16(a,uint32(ab)))
if fz!=fA{bB=aE
ac=ab
goto i
}
c2=2
bB=aE+c2
ac=ab+c2
goto i
aC:aE=f
ab=a7
goto u
aF:c1=4
aE=f+aa+c1
ab=cW+aa+c1
goto u
aG:fB=int32(*_u8(a,uint32(bB)))
fC=int32(*_u8(a,uint32(ac)))
c3=ac+base.B2i32(fB==fC)
goto aH
j: *_i32(a,uint32(V))=I
*_u16(a,uint32(V)+4)=uint16(T)
eB=b0-3
if 65536<=uint32(eB){goto aI
}
aJ: *_u16(a,uint32(V)+6)=uint16(eB)
eC=V+8
*_i32(a,uint32(l1)+4)=eC
bi=K+b0
gM= *_i32(a,uint32(l0)+220)
if gM!=0{goto aK
}
aL:if uint32(z)<uint32(bi){goto aM
}
ca=bi
cb=b1
cc=eC
cd=bZ
r=ca
as=cb
eL=cc
bl=cd
aN:bm=r-j
ce= *_i32(a,uint32(l0)+16)
if uint32(A)<uint32(bm-ce){goto aO
}
eM=ce
aP:gO= *_i32(a,uint32(l0)+24)
if gO!=0{goto aQ
}
eN=eM
aR:if uint32(bm-eN)<uint32(as){goto k
}
aT=bm-as
if 4294967292<uint32(aT-d){goto k
}
gP= *_i32(a,uint32(r))
gQ=base.B2i32(uint32(aT)<uint32(d))
if uint32(aT)<uint32(d){goto aS
}
eO=j
aT:cf=eO+aT
gR= *_i32(a,uint32(cf))
if gP!=gR{goto k
}
eP=4
L=r+eP
aU=cf+eP
if uint32(aT)<uint32(d){goto aU
}
cg=b
aV:eQ=L+(cg-aU)
if uint32(eQ)<uint32(b){goto aW
}
bn=b
aX:eR=bn-3
if uint32(L)<uint32(eR){goto aY
}
aV=aU
au=L
aZ:if uint32(bn-1)<=uint32(au){ch=aV
av=au
goto v
}
gS=int32(*_u16(a,uint32(aV)))
gT=int32(*_u16(a,uint32(au)))
if gS!=gT{ch=aV
av=au
goto v
}
eZ=2
ch=aV+eZ
av=au+eZ
v:if uint32(av)<uint32(bn){goto a0
}
e0=av
a1:W=e0-L
w:if cg==W+aU{goto a2
}
ck=W
a3:if uint32(r)<=uint32(aA){goto a4
}
az=eL
a5:fe=1
*_i32(a,uint32(az))=fe
g1=0
*_u16(a,uint32(az)+4)=uint16(g1)
ff=ck+fe
if 65536<=uint32(ff){goto a6
}
a7: *_u16(a,uint32(az)+6)=uint16(ff)
fg=az+8
*_i32(a,uint32(l1)+4)=fg
bp=r+ck+4
if uint32(bp)<=uint32(z){ca=bp
cb=bl
cc=fg
cd=as
r=ca
as=cb
eL=cc
bl=cd
goto aN
}
aX=bp
aY=bp
aZ=as
a0=bl
goto h
at:switch s-4{case 0:goto a8
case 1:goto a9
default:}
fI=Fn14923(m,l0,e,b,c+12)
a=m.M
k=fI
goto a
as:switch s-4{case 0:goto ba
case 1:goto bb
default:}
fF=Fn14920(m,l0,e,b,c+12)
a=m.M
k=fF
goto a
bb:fE=Fn14919(m,l0,e,b,c+12)
a=m.M
k=fE
goto a
ba:fD=Fn14918(m,l0,e,b,c+12)
a=m.M
k=fD
goto a
a9:fH=Fn14922(m,l0,e,b,c+12)
a=m.M
k=fH
goto a
a8:fG=Fn14921(m,l0,e,b,c+12)
a=m.M
k=fG
goto a
av:fK=Fn14925(m,l0,e,b,c+12)
a=m.M
k=fK
goto a
au:fJ=Fn14924(m,l0,e,b,c+12)
a=m.M
k=fJ
goto a
aw:a8=k
goto ax
ay:if uint32(C)<uint32(k){goto bc
}
bD=cC
bd:fN= *_i32(a,uint32(c)+12)
if uint32(C)<uint32(k){goto be
}
bE=1
bf:if uint32(z)<=uint32(e){u=bD
I=bE
J=a8
goto f
}
P=bD
Q=e
bF=cD
D=bE
E=a8
bg:c5=1
aF=bF+c5
l=Q+c5
if D==0{goto bh
}
bG= *_i32(a,uint32(l0)+16)
if uint32(A)<uint32(aF-bG){goto bi
}
c6=bG
bj:fO= *_i32(a,uint32(l0)+24)
if fO!=0{goto bk
}
c7=c6
bl:if uint32(aF-c7)<uint32(t){n=P
h=D
i=E
goto d
}
aG=aF-t
if 4294967292<uint32(aG-d){n=P
h=D
i=E
goto d
}
fP= *_i32(a,uint32(l))
fQ=base.B2i32(uint32(aG)<uint32(d))
if uint32(aG)<uint32(d){goto bm
}
c8=j
bn:bH=c8+aG
fR= *_i32(a,uint32(bH))
if fP!=fR{n=P
h=D
i=E
goto d
}
F=Q+5
aH=bH+4
if uint32(aG)<uint32(d){goto bo
}
bI=b
bp:c9=F+(bI-aH)
if uint32(c9)<uint32(b){goto bq
}
a9=b
br:da=a9-3
if uint32(F)<uint32(da){goto bs
}
aI=aH
ae=F
bt:if uint32(a9-1)<=uint32(ae){bJ=aI
af=ae
goto x
}
fS=int32(*_u16(a,uint32(aI)))
fT=int32(*_u16(a,uint32(ae)))
if fS!=fT{bJ=aI
af=ae
goto x
}
di=2
bJ=aI+di
af=ae+di
x:if uint32(af)<uint32(a9){goto bu
}
dj=af
bv:R=dj-F
y:if bI==R+aH{goto bw
}
bM=R
bx:if 4294967291<uint32(bM){n=P
h=D
i=E
goto d
}
dw=3
dx=bM+4
if dx*dw<=base.I32_clz(D)+E*dw-30{n=P
h=D
i=E
goto d
}
n=l
h=1
i=dx
d: *_i32(a,uint32(c)+8)=999999999
switch bv{case 0:goto by
case 1:goto bz
default:}
switch s-4{case 0:goto bA
case 1:goto bB
default:}
f8=Fn14926(m,l0,l,b,c+8)
a=m.M
p=f8
b:if uint32(p)<4{goto z
}
dy= *_i32(a,uint32(c)+8)
dz=2
if base.I32_clz(dy)+p<<(uint(dz)%32)-31<=base.I32_clz(h)+i<<(uint(dz)%32)-27{goto z
}
d5=aF
bU=dy
bV=p
aP=l
bC:if uint32(aP)<uint32(z){P=aP
Q=aP
bF=d5
D=bU
E=bV
goto bg
}
u=aP
I=bU
J=bV
f:if uint32(I)<4{goto bD
}
if uint32(u)<=uint32(g){bf=u
bg=J
goto l
}
d6=u-(I+j)
bd=d6+3
gv=base.B2i32(uint32(bd)<uint32(d))
if uint32(bd)<uint32(d){goto bE
}
bW=j
bF:if uint32(bd)<uint32(d){goto bG
}
bX=f
bH:if uint32(bW+bd)<=uint32(bX){bf=u
bg=J
goto l
}
aQ=u-1
be=d6+bW+2
bY=J
bI:gw=int32(*_u8(a,uint32(aQ)))
gx=int32(*_u8(a,uint32(be)))
if gw!=gx{goto bJ
}
d7=1
d8=aQ-d7
d9=bY+d7
if uint32(g)<uint32(aQ){goto bK
}
bL:bf=d8+1
bg=d9
l:K=bf
bZ=I-3
b0=bg
b1=t
bM:T=K-g
U= *_i32(a,uint32(l1)+12)
if uint32(K)<=uint32(aA){goto bN
}
if uint32(g)<=uint32(aA){goto bO
}
ar=g
b2=U
bP:if uint32(K)<=uint32(ar){goto m
}
ek=(K-ar)&7
if ek==0{goto bQ
}
b3=b2
b4=ar
el=ek
bR:gy=int32(*_u8(a,uint32(b4)))
*_u8(a,uint32(b3))=uint8(gy)
b5=1
em=b3+b5
en=b4+b5
eo=el-b5
if eo!=0{b3=em
b4=en
el=eo
goto bR
}
ep=em
eq=en
bS:if 4294967288<uint32(ar-K){goto m
}
v=ep
w=eq
bT:gz=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(gz)
er=1
gA=int32(*_u8(a,uint32(w+er)))
*_u8(a,uint32(v+er))=uint8(gA)
es=2
gB=int32(*_u8(a,uint32(w+es)))
*_u8(a,uint32(v+es))=uint8(gB)
et=3
gC=int32(*_u8(a,uint32(w+et)))
*_u8(a,uint32(v+et))=uint8(gC)
eu=4
gD=int32(*_u8(a,uint32(w+eu)))
*_u8(a,uint32(v+eu))=uint8(gD)
ev=5
gE=int32(*_u8(a,uint32(w+ev)))
*_u8(a,uint32(v+ev))=uint8(gE)
ew=6
gF=int32(*_u8(a,uint32(w+ew)))
*_u8(a,uint32(v+ew))=uint8(gF)
ex=7
gG=int32(*_u8(a,uint32(w+ex)))
*_u8(a,uint32(v+ex))=uint8(gG)
ey=8
ez=w+ey
if ez!=K{v=v+ey
w=ez
goto bT
}
m:gH= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=gH+T
b6= *_i32(a,uint32(l1)+4)
if uint32(T)<65536{V=b6
goto j
}
*_i32(a,uint32(l1)+36)=1
gI= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(b6-gI)>>3
V=b6
goto j
bc:bD=e
goto bd
be:bE=fN
goto bf
bh:n=P
h=0
i=E
goto d
bi:c6=aF-A
goto bj
bk:c7=bG
goto bl
bm:c8=N
goto bn
bo:bI=a4
goto bp
bU:R=int32(uint32(base.I32_ctz(db^dc))>>3)
goto y
bq:a9=c9
goto br
bs:db= *_i32(a,uint32(aH))
dc= *_i32(a,uint32(F))
if db!=dc{goto bU
}
ad=0
bV:dd=ad+(Q+9)
if uint32(da)<=uint32(dd){goto bW
}
de=ad+4
df= *_i32(a,uint32(ad+(bH+8)))
dg= *_i32(a,uint32(dd))
if df==dg{ad=de
goto bV
}
R=int32(uint32(base.I32_ctz(dg^df))>>3)+de
goto y
bW:dh=4
aI=aH+ad+dh
ae=F+ad+dh
goto bt
bu:fU=int32(*_u8(a,uint32(bJ)))
fV=int32(*_u8(a,uint32(af)))
dj=af+base.B2i32(fU==fV)
goto bv
bw:ba=F+R
dk=b-3
if uint32(dk)<=uint32(ba){goto bX
}
dl= *_i32(a,uint32(f))
dm= *_i32(a,uint32(ba))
if dl!=dm{goto bY
}
dn=4
do=F+R
ag=0
bZ:dp=do+dn+ag
if uint32(dk)<=uint32(dp){goto b0
}
dq=ag+4
dr= *_i32(a,uint32(ag+(f+dn)))
ds= *_i32(a,uint32(dp))
if dr==ds{ag=dq
goto bZ
}
bL=int32(uint32(base.I32_ctz(dr^ds))>>3)+dq
A:bM=bL+R
goto bx
bY:bL=int32(uint32(base.I32_ctz(dl^dm))>>3)
goto A
n:if uint32(ai)<uint32(b){goto b1
}
dv=ai
b2:bL=dv-ba
goto A
B:if uint32(b-1)<=uint32(ah){bK=aJ
ai=ah
goto n
}
fW=int32(*_u16(a,uint32(aJ)))
fX=int32(*_u16(a,uint32(ah)))
if fW!=fX{bK=aJ
ai=ah
goto n
}
du=2
bK=aJ+du
ai=ah+du
goto n
bX:aJ=f
ah=ba
goto B
b0:dt=4
aJ=f+ag+dt
ah=do+ag+dt
goto B
b1:fY=int32(*_u8(a,uint32(bK)))
fZ=int32(*_u8(a,uint32(ai)))
dv=ai+base.B2i32(fY==fZ)
goto b2
z:if uint32(z)<=uint32(l){u=n
I=h
J=i
goto f
}
dA=2
aK=bF+dA
o=Q+dA
if h==0{goto b3
}
bN= *_i32(a,uint32(l0)+16)
if uint32(A)<uint32(aK-bN){goto b4
}
dB=bN
b5:f9= *_i32(a,uint32(l0)+24)
if f9!=0{goto b6
}
dC=dB
b7:if uint32(aK-dC)<uint32(t){H=n
x=h
y=i
goto e
}
aL=aK-t
if 4294967292<uint32(aL-d){H=n
x=h
y=i
goto e
}
ga= *_i32(a,uint32(o))
gb=base.B2i32(uint32(aL)<uint32(d))
if uint32(aL)<uint32(d){goto b8
}
dD=j
b9:bO=dD+aL
gc= *_i32(a,uint32(bO))
if ga!=gc{H=n
x=h
y=i
goto e
}
G=Q+6
aM=bO+4
if uint32(aL)<uint32(d){goto ca
}
bP=b
cb:dE=G+(bP-aM)
if uint32(dE)<uint32(b){goto cc
}
bb=b
cd:dF=bb-3
if uint32(G)<uint32(dF){goto ce
}
aN=aM
ak=G
cf:if uint32(bb-1)<=uint32(ak){bQ=aN
al=ak
goto C
}
gd=int32(*_u16(a,uint32(aN)))
ge=int32(*_u16(a,uint32(ak)))
if gd!=ge{bQ=aN
al=ak
goto C
}
dN=2
bQ=aN+dN
al=ak+dN
C:if uint32(al)<uint32(bb){goto cg
}
dO=al
ch:S=dO-G
D:if bP==S+aM{goto ci
}
bT=S
cj:if 4294967291<uint32(bT){H=n
x=h
y=i
goto e
}
d1=2
d2=bT+4
if d2<<(uint(d1)%32)<=base.I32_clz(h)+i<<(uint(d1)%32)-30{H=n
x=h
y=i
goto e
}
H=o
x=1
y=d2
e: *_i32(a,uint32(c)+4)=999999999
switch bv{case 0:goto ck
case 1:goto cl
default:}
switch s-4{case 0:goto cm
case 1:goto cn
default:}
gu=Fn14926(m,l0,o,b,c+4)
a=m.M
q=gu
c:if uint32(q)<4{u=H
I=x
J=y
goto f
}
d3= *_i32(a,uint32(c)+4)
d4=2
if base.I32_clz(d3)+q<<(uint(d4)%32)-31<=base.I32_clz(x)+y<<(uint(d4)%32)-24{u=H
I=x
J=y
goto f
}
d5=aK
bU=d3
bV=q
aP=o
goto bC
bz:switch s-4{case 0:goto co
case 1:goto cp
default:}
f5=Fn14923(m,l0,l,b,c+8)
a=m.M
p=f5
goto b
by:switch s-4{case 0:goto cq
case 1:goto cr
default:}
f2=Fn14920(m,l0,l,b,c+8)
a=m.M
p=f2
goto b
cr:f1=Fn14919(m,l0,l,b,c+8)
a=m.M
p=f1
goto b
cq:f0=Fn14918(m,l0,l,b,c+8)
a=m.M
p=f0
goto b
cp:f4=Fn14922(m,l0,l,b,c+8)
a=m.M
p=f4
goto b
co:f3=Fn14921(m,l0,l,b,c+8)
a=m.M
p=f3
goto b
bB:f7=Fn14925(m,l0,l,b,c+8)
a=m.M
p=f7
goto b
bA:f6=Fn14924(m,l0,l,b,c+8)
a=m.M
p=f6
goto b
b3:H=n
x=0
y=i
goto e
b4:dB=aK-A
goto b5
b6:dC=bN
goto b7
b8:dD=N
goto b9
ca:bP=a4
goto cb
cs:S=int32(uint32(base.I32_ctz(dG^dH))>>3)
goto D
cc:bb=dE
goto cd
ce:dG= *_i32(a,uint32(aM))
dH= *_i32(a,uint32(G))
if dG!=dH{goto cs
}
aj=0
ct:dI=aj+(Q+10)
if uint32(dF)<=uint32(dI){goto cu
}
dJ=aj+4
dK= *_i32(a,uint32(aj+(bO+8)))
dL= *_i32(a,uint32(dI))
if dK==dL{aj=dJ
goto ct
}
S=int32(uint32(base.I32_ctz(dL^dK))>>3)+dJ
goto D
cu:dM=4
aN=aM+aj+dM
ak=G+aj+dM
goto cf
cg:gf=int32(*_u8(a,uint32(bQ)))
gg=int32(*_u8(a,uint32(al)))
dO=al+base.B2i32(gf==gg)
goto ch
ci:bc=G+S
dP=b-3
if uint32(dP)<=uint32(bc){goto cv
}
dQ= *_i32(a,uint32(f))
dR= *_i32(a,uint32(bc))
if dQ!=dR{goto cw
}
dS=4
dT=G+S
am=0
cx:dU=dT+dS+am
if uint32(dP)<=uint32(dU){goto cy
}
dV=am+4
dW= *_i32(a,uint32(am+(f+dS)))
dX= *_i32(a,uint32(dU))
if dW==dX{am=dV
goto cx
}
bS=int32(uint32(base.I32_ctz(dW^dX))>>3)+dV
E:bT=bS+S
goto cj
cw:bS=int32(uint32(base.I32_ctz(dQ^dR))>>3)
goto E
o:if uint32(ao)<uint32(b){goto cz
}
d0=ao
cA:bS=d0-bc
goto E
F:if uint32(b-1)<=uint32(an){bR=aO
ao=an
goto o
}
gh=int32(*_u16(a,uint32(aO)))
gi=int32(*_u16(a,uint32(an)))
if gh!=gi{bR=aO
ao=an
goto o
}
dZ=2
bR=aO+dZ
ao=an+dZ
goto o
cv:aO=f
an=bc
goto F
cy:dY=4
aO=f+am+dY
an=dT+am+dY
goto F
cz:gj=int32(*_u8(a,uint32(bR)))
gk=int32(*_u8(a,uint32(ao)))
d0=ao+base.B2i32(gj==gk)
goto cA
cl:switch s-4{case 0:goto cB
case 1:goto cC
default:}
gr=Fn14923(m,l0,o,b,c+4)
a=m.M
q=gr
goto c
ck:switch s-4{case 0:goto cD
case 1:goto cE
default:}
gn=Fn14920(m,l0,o,b,c+4)
a=m.M
q=gn
goto c
cE:gm=Fn14919(m,l0,o,b,c+4)
a=m.M
q=gm
goto c
cD:gl=Fn14918(m,l0,o,b,c+4)
a=m.M
q=gl
goto c
cC:gq=Fn14922(m,l0,o,b,c+4)
a=m.M
q=gq
goto c
cB:gp=Fn14921(m,l0,o,b,c+4)
a=m.M
q=gp
goto c
cn:gt=Fn14925(m,l0,o,b,c+4)
a=m.M
q=gt
goto c
cm:gs=Fn14924(m,l0,o,b,c+4)
a=m.M
q=gs
goto c
bD:K=u
bZ=t
b0=J
b1=bw
goto bM
bE:bW=N
goto bF
bG:bX=N+fp
goto bH
bJ:bf=aQ+1
bg=bY
goto l
bK:if uint32(bX)<uint32(be){aQ=d8
be=be-1
bY=d9
goto bI
}
goto bL
G:gJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=gJ+T
gK= *_i32(a,uint32(l1)+4)
V=gK
goto j
bN:g5= *_i64(a,uint32(g))
g6= *_i64(a,uint32(g)+8)
*_i64(a,uint32(U)+8)=g6
*_i64(a,uint32(U))=g5
if uint32(T)<17{goto G
}
g7= *_i64(a,uint32(g)+16)
bh= *_i32(a,uint32(l1)+12)
g8= *_i64(a,uint32(g)+24)
*_i64(a,uint32(bh)+24)=g8
*_i64(a,uint32(bh)+16)=g7
if uint32(T)<33{goto G
}
aR=g+48
ap=bh+32
cF:ea=16
eb=aR-ea
g9= *_i64(a,uint32(eb))
ha= *_i64(a,uint32(eb)+8)
*_i64(a,uint32(ap)+8)=ha
*_i64(a,uint32(ap))=g9
hb= *_i64(a,uint32(aR))
hc= *_i64(a,uint32(aR)+8)
*_i64(a,uint32(ap+24))=hc
*_i64(a,uint32(ap+ea))=hb
ec=32
ed=ap+ec
if uint32(ed)<uint32(bh+T){aR=aR+ec
ap=ed
goto cF
}
goto m
bO:hd= *_i64(a,uint32(g))
he= *_i64(a,uint32(g)+8)
*_i64(a,uint32(U)+8)=he
*_i64(a,uint32(U))=hd
ee=aA-g
ef=U+ee
if 17<=uint32(ee){goto cG
}
cH:ar=aA
b2=ef
goto bP
cG:aS=g+32
aq=U+16
cI:eg=16
eh=aS-eg
hf= *_i64(a,uint32(eh))
hg= *_i64(a,uint32(eh)+8)
*_i64(a,uint32(aq)+8)=hg
*_i64(a,uint32(aq))=hf
hh= *_i64(a,uint32(aS))
hi= *_i64(a,uint32(aS)+8)
*_i64(a,uint32(aq+24))=hi
*_i64(a,uint32(aq+eg))=hh
ei=32
ej=aq+ei
if uint32(ej)<uint32(ef){aS=aS+ei
aq=ej
goto cI
}
goto cH
bQ:ep=b2
eq=ar
goto bS
aI: *_i32(a,uint32(l1)+36)=2
gL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(V-gL)>>3
goto aJ
aK:bj= *_i32(a,uint32(l0)+28)
eD=8
eE=bj+j
eF=ct-eE
if uint32(eD)<=uint32(eF){goto cJ
}
eG=eF
cK:if uint32(eE)<=uint32(z){goto cL
}
b7=0
cM:if uint32(bj)<uint32(bj+b7){goto cN
}
cO: *_i32(a,uint32(l0)+220)=0
goto aL
cJ:eG=eD
goto cK
cL:b7=eG
goto cM
cN:eH= *_i32(a,uint32(l0)+36)
fm=base.I64_extend_i32_u(56-eH)
cm= *_i64(a,uint32(l0)+80)
bk=bj
eI=b7
cP:b8=bk+j
switch br-5{case 0:goto cQ
case 1:goto cR
default:}
gN= *_i32(a,uint32(b8))
b9=int32(uint32(gN*-1640531535^base.I32_wrap_i64(cm))>>(uint(24-eH)%32))
H: *_i32(a,uint32(l0+44+bk&7<<2))=b9
eJ=1
eK=eI-eJ
if eK!=0{bk=bk+eJ
eI=eK
goto cP
}
goto cO
cR:hk= *_i64(a,uint32(b8))
b9=base.I32_wrap_i64(int64(uint64(hk*-3523014627193847808^cm)>>(uint(fm)%64)))
goto H
cQ:hj= *_i64(a,uint32(b8))
b9=base.I32_wrap_i64(int64(uint64(hj*-3523014627271114752^cm)>>(uint(fm)%64)))
goto H
aM:aX=bi
aY=bi
aZ=bZ
a0=b1
goto h
cS:aX=r
aY=r
aZ=bl
a0=as
goto h
k:goto cS
aO:eM=bm-A
goto aP
aQ:eN=ce
goto aR
aS:eO=N
goto aT
aU:cg=a4
goto aV
cT:W=int32(uint32(base.I32_ctz(eS^eT))>>3)
goto w
aW:bn=eQ
goto aX
aY:eS= *_i32(a,uint32(aU))
eT= *_i32(a,uint32(L))
if eS!=eT{goto cT
}
fk=8
at=0
cU:eU=at+(r+fk)
if uint32(eR)<=uint32(eU){goto cV
}
eV=at+4
eW= *_i32(a,uint32(at+(cf+fk)))
eX= *_i32(a,uint32(eU))
if eW==eX{at=eV
goto cU
}
W=int32(uint32(base.I32_ctz(eX^eW))>>3)+eV
goto w
cV:eY=4
aV=aU+at+eY
au=L+at+eY
goto aZ
a0:gU=int32(*_u8(a,uint32(ch)))
gV=int32(*_u8(a,uint32(av)))
e0=av+base.B2i32(gU==gV)
goto a1
a2:bo=L+W
e1=b-3
if uint32(e1)<=uint32(bo){goto cW
}
e2= *_i32(a,uint32(f))
e3= *_i32(a,uint32(bo))
if e2!=e3{goto cX
}
e4=4
e5=L+W
aw=0
cY:e6=e5+e4+aw
if uint32(e1)<=uint32(e6){goto cZ
}
e7=aw+4
e8= *_i32(a,uint32(aw+(f+e4)))
e9= *_i32(a,uint32(e6))
if e8==e9{aw=e7
goto cY
}
cj=int32(uint32(base.I32_ctz(e8^e9))>>3)+e7
I:ck=cj+W
goto a3
cX:cj=int32(uint32(base.I32_ctz(e2^e3))>>3)
goto I
p:if uint32(ay)<uint32(b){goto c0
}
fc=ay
c1:cj=fc-bo
goto I
J:if uint32(b-1)<=uint32(ax){ci=aW
ay=ax
goto p
}
gW=int32(*_u16(a,uint32(aW)))
gX=int32(*_u16(a,uint32(ax)))
if gW!=gX{ci=aW
ay=ax
goto p
}
fb=2
ci=aW+fb
ay=ax+fb
goto p
cW:aW=f
ax=bo
goto J
cZ:fa=4
aW=f+aw+fa
ax=e5+aw+fa
goto J
c0:gY=int32(*_u8(a,uint32(ci)))
gZ=int32(*_u8(a,uint32(ay)))
fc=ay+base.B2i32(gY==gZ)
goto c1
a4:hl= *_i64(a,uint32(r))
fd= *_i32(a,uint32(l1)+12)
hm= *_i64(a,uint32(r)+8)
*_i64(a,uint32(fd)+8)=hm
*_i64(a,uint32(fd))=hl
g0= *_i32(a,uint32(l1)+4)
az=g0
goto a5
a6: *_i32(a,uint32(l1)+36)=2
g2= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(az-g2)>>3
goto a7
}
func Fn15906(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var C,cp,cq,cr,b,D,a7,at,a8,cs,au,a9,E,ct,ba,cu int32
var cv,cw,bb,cx,bc,cy,F,cz,bd,cA,cB,d,cC,e,cD,T int32
var cE,cF,be,bf,av,bg,cG,aw,ax,ay,bh,cH,bi,G,U,cI int32
var cJ,t,az,aA,aB,bj,cK,bk,H,V,cL,cM,bl,bm,cN,aC int32
var bn,I,cO,cP,cQ,cR,bo,h,W,aD,aE,bp,cS,bq,J,cT int32
var cU,aF,cV,cW,cX,br,bs,cY,aG,bt,X,cZ,c0,c1,bu,aH int32
var c2,c3,K,L,q,i,Y,bv,f,c4,bw,c5,bx,c6,c7,by int32
var c8,Z,c9,aI,da,bz,db,aa,bA,bB,dc,dd,de,bC,df,bD int32
var dg,ab,dh,bE,di,dj,dk,dl,ac,dm,ad,dn,bF,do,dp,bG int32
var bH,dq,dr,ds,dt,du,bI,ae,u,bJ,af,dv,bK,o,v,j int32
var dw,dx,bL,dy,bM,aJ,dz,dA,dB,bN,w,ag,bO,x,aK,bP int32
var aL,bQ,dC,dD,dE,aM,bR,aN,aO,bS,dF,bT,ah,dG,aP,bU int32
var aQ,aR,bV,dH,bW,ai,dI,dJ,bX,dK,bY,dL,aj,dM,bZ,dN int32
var dO,aS,dP,dQ,dR,dS,dT,dU,r,dV,s,dW,dX,dY,dZ,aT int32
var d0,d1,b0,N,d2,d3,d4,d5,c,d6,ak,d7,d8,al,d9,am int32
var ea,eb,an,ec,ao,ed,aU,b1,ee,ef,eg,eh,ei,aV,ej,ek int32
var b2,O,el,em,en,aW,eo,y,ep,eq,er,es,et,b3,b4,b5 int32
var eu,b6,ap,ev,b7,b8,ew,ex,aX,ey,b9,ca,ez,eA,eB,eC int32
var eD,eE,aY,eF,eG,cb,P,eH,eI,eJ,aZ,eK,eL,cc,cd,a0 int32
var eM,k,Q,ce,eN,cf,a1,eO,eP,a2,eQ,eR,cg,a3,eS,p int32
var R,ch,eT,ci,a4,eU,eV,a5,eW,eX,cj,a6,l,eY,aq,eZ int32
var ar,e0,e1,ck,e2,z,e3,A,S,g,e4,e5,cl,e6,cm,e7 int32
var as,e8,cn,e9,fa,fb,fc,n int32
var co,B int64
C=0
cp=m.G0
cq=m.G4
if cp-cq<65536{goto N
}
cr=m.G0
b=cr-16
m.G0=b
*_i32(a,uint32(l9))=0
switch l1-1{case 0:goto O
case 1:D=3050
goto l
case 2:goto P
default:q=l2
i=C
Y=C
}
s:if l3!=0{goto Q
}
if q|l4!=0{goto R
}
*_i64(a,uint32(b))=0
ad=0
Fn15910(m,l0,ad,1758,2,ad,ad,ad,9794491,b)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
n= -1
d:m.G0=b+16
return n
N:base.Wasm_trap_unreachable()
for{}
h:if l3!=0{goto t
}
Fn15366(m,u)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if i==0{goto t
}
*_i32(a,uint32(i)+20)=0
t:fc= *_i32(a,uint32(l0)+16)
n=fc
goto d
S: *_i32(a,uint32(b)+12)=0
Fn15903(m,b+12,l0,l6)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5= *_i32(a,uint32(b)+12)
cl=Fn15592(m,e5,8492151)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
*_i32(a,uint32(b)+12)=cl
cm=Fn15592(m,cl,9822789)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
*_i32(a,uint32(b)+12)=cm
as=0
Fn15894(m,l0,2,1759,l6,as,cm,ae,as,as,as)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
cn= *_i32(a,uint32(b)+12)
if cn==0{goto h
}
e9= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[e9].(func(*base.Module,int32))(m,cn)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto h
b: *_i32(a,uint32(l9))=g
n=0
goto d
e: *_i32(a,uint32(S)+12)=A
g=A
goto b
l:a7= *_i32(a,uint32(l0)+28)
at= *_i32(a,uint32(a7)+12)
if at==0{K=l2
L=C
goto f
}
a8= *_i32(a,uint32(at)+4)
if a8<=0{K=l2
L=C
goto f
}
if l2==0{d=C
goto u
}
cs= *_i32(a,uint32(at))
au=cs
a9=a8
T:E= *_i32(a,uint32(au))
ct= *_i32(a,uint32(E)+8)
if ct==l2{goto U
}
ba=a9-1
if ba!=0{au=au+4
a9=ba
goto T
}
d=0
u:cC= *(*int32)(unsafe.Add(a,_consts[21]))
e=m.T0[cC].(func(*base.Module,int32)int32)(m,16)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if e==0{goto V
}
co=0
*_i64(a,uint32(e)+8)=co
*_i64(a,uint32(e))=co
cF= *_i32(a,uint32(l0)+28)
be= *_i32(a,uint32(cF)+16)
bf= *_i32(a,uint32(be)+24)
if bf==0{goto W
}
av=bf
X:bg= *_i32(a,uint32(av))
if bg!=0{av=bg
goto X
}
*_i32(a,uint32(av))=e
Y: *_i32(a,uint32(e)+4)=l1
if l1==1{goto Z
}
if d==0{K=l2
L=e
goto f
}
cJ= *_i32(a,uint32(d)+36)
if cJ==0{aF=l2
goto v
}
if l2!=0{goto aa
}
t=8669354
ab:az= *_i32(a,uint32(d)+8)
if t==az{goto ac
}
if t==0{goto ad
}
if az==0{goto ae
}
aA=t
aB=az
af:bj=int32(*_u8(a,uint32(aA)))
cK=int32(*_u8(a,uint32(aB)))
if bj!=cK{goto ag
}
bk=1
if bj!=0{aA=aA+bk
aB=aB+bk
goto af
}
H=1
i:if H!=0{aF=t
goto v
}
V=0
Fn15893(m,l0,D,l6,V,9033311,t,V,V,V)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
g=d
goto b
O:D=3082
goto l
P:D=3081
goto l
f:q=K
i=0
Y=L
goto s
U:cu= *_i32(a,uint32(a7)+16)
if cu!=E{d=E
goto u
}
*_i32(a,uint32(b)+12)=0
Fn15903(m,b+12,l0,l6)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(b)+12)
bb=Fn15592(m,cw,8866299)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(b)+12)=bb
bc=Fn15592(m,bb,9822789)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(b)+12)=bc
F=0
Fn15894(m,l0,2,D,l6,F,bc,F,F,F,F)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
bd= *_i32(a,uint32(b)+12)
if bd==0{g=E
goto b
}
cA= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[cA].(func(*base.Module,int32))(m,bd)
a=m.M
cB=m.ExcPending
if cB==0{g=E
goto b
}
a:return 0
V:T=0
Fn15147(m,T,T,T,16,T)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
n= -1
goto d
W: *_i32(a,uint32(be)+24)=e
goto Y
ah: *_i32(a,uint32(h)+8)=l2
c2= *_i32(a,uint32(h)+20)
if c2==0{q=l2
i=h
Y=e
goto s
}
Fn15891(m,l0,9108346,8511113)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
n= -1
goto d
v:cV= *_i32(a,uint32(d)+12)
if cV!=0{A=d
S=e
goto e
}
cW= *_i32(a,uint32(d)+16)
if cW==l7{A=d
S=e
goto e
}
cX= *_i32(a,uint32(l0)+28)
br= *_i32(a,uint32(cX)+12)
bs= *_i32(a,uint32(br)+4)
if 0<bs{goto ai
}
aj:aH=0
ak:if aH==0{K=aF
L=e
goto f
}
*_i32(a,uint32(e)+12)=aH
g=d
goto b
al:cM= *_i32(a,uint32(l0)+28)
bl= *_i32(a,uint32(cM)+12)
bm= *_i32(a,uint32(bl)+4)
if 0<bm{goto am
}
an:h=0
ao:if h==0{K=l2
L=e
goto f
}
*_i32(a,uint32(e)+12)=h
W= *_i32(a,uint32(h)+8)
if W==0{goto ah
}
if l2==W{goto ap
}
if l2==0{goto aq
}
if W==0{goto ar
}
aD=l2
aE=W
as:bp=int32(*_u8(a,uint32(aD)))
cS=int32(*_u8(a,uint32(aE)))
if bp!=cS{goto at
}
bq=1
if bp!=0{aD=aD+bq
aE=aE+bq
goto as
}
J=1
j:if J!=0{g=h
goto b
}
cT= *_i32(a,uint32(h)+8)
Fn15909(m,l0,3083,l6,9564574,l2,l8,cT)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
g=h
goto b
Z: *_i32(a,uint32(e)+8)=l8
if l2==0{g=d
goto b
}
if d==0{goto al
}
cG= *_i32(a,uint32(d)+36)
if cG!=0{A=d
S=e
goto e
}
aw= *_i32(a,uint32(d)+8)
if l2==aw{goto au
}
if l2==0{goto av
}
if aw==0{goto aw
}
ax=l2
ay=aw
ax:bh=int32(*_u8(a,uint32(ax)))
cH=int32(*_u8(a,uint32(ay)))
if bh!=cH{goto ay
}
bi=1
if bh!=0{ax=ax+bi
ay=ay+bi
goto ax
}
G=1
k:if G!=0{A=d
S=e
goto e
}
U=0
Fn15893(m,l0,D,l6,U,9055285,l2,U,U,U)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
g=d
goto b
au:G=1
goto k
av:G=0
goto k
aw:G=0
goto k
ay:G=0
goto k
aa:t=l2
goto ab
ac:H=1
goto i
ad:H=0
goto i
ae:H=0
goto i
ag:H=0
goto i
am:cN= *_i32(a,uint32(bl))
aC=cN
bn=bm
az:I= *_i32(a,uint32(aC))
cO= *_i32(a,uint32(I)+20)
if cO==0{goto aA
}
aB:cQ= *_i32(a,uint32(I)+12)
if cQ!=l8{goto w
}
cR= *_i32(a,uint32(I)+36)
if cR!=0{h=I
goto ao
}
w:bo=bn-1
if bo!=0{aC=aC+4
bn=bo
goto az
}
goto an
aA:cP= *_i32(a,uint32(I)+8)
if cP!=0{goto w
}
goto aB
ap:J=1
goto j
aq:J=0
goto j
ar:J=0
goto j
at:J=0
goto j
ai:cY= *_i32(a,uint32(br))
aG=cY
bt=bs
aC:X= *_i32(a,uint32(aG))
cZ= *_i32(a,uint32(X)+12)
if cZ!=0{goto x
}
c0= *_i32(a,uint32(X)+8)
if c0!=aF{goto x
}
c1= *_i32(a,uint32(X)+16)
if c1==l7{aH=X
goto ak
}
x:bu=bt-1
if bu!=0{aG=aG+4
bt=bu
goto aC
}
goto aj
m:if uint32(l1)<=1{goto aD
}
aE:if Y==0{g=z
goto b
}
A=z
S=Y
goto e
g:ck= -1
if l3!=0{n=ck
goto d
}
Fn15366(m,u)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
n=ck
goto d
c:Fn15882(m,c)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
goto g
aF: *_i32(a,uint32(i)+28)=0
*_i32(a,uint32(i)+8)=aa
z=i
goto m
y:if u==0{goto z
}
bJ= *_i32(a,uint32(u)+12)
if bJ==0{goto z
}
af=bJ
aG:dv= *_i32(a,uint32(af)+4)
if dv==1{goto aH
}
bK= *_i32(a,uint32(af)+24)
if bK!=0{af=bK
goto aG
}
z:o=0
aI:if o==0{goto S
}
v=0
j=o
n:if v!=0{goto aJ
}
aK:bL=0
dy= *_i32(a,uint32(j)+4)
switch dy-1{case 0,3:w=bL
goto o
default:x=j
case 2:goto aL
}
A:aK=j
aM:bP= *_i32(a,uint32(aK)+24)
if bP!=0{v=x
j=bP
goto n
}
aL= *_i32(a,uint32(aK)+20)
if aL!=o{goto aN
}
bQ=0
aO:if bQ!=0{aK=aL
goto aM
}
if x!=0{goto aP
}
aQ:dE= *_i32(a,uint32(o)+36)
if dE==0{goto B
}
aM= *_i32(a,uint32(o)+8)
bR=9151881
if aM==bR{goto aR
}
if aM==0{goto aS
}
aN=aM
aO=bR
aT:bS=int32(*_u8(a,uint32(aN)))
dF=int32(*_u8(a,uint32(aO)))
if bS!=dF{goto aU
}
bT=1
if bS!=0{aN=aN+bT
aO=aO+bT
goto aT
}
ah=1
p:if ah==0{goto B
}
dG= *_i32(a,uint32(o)+36)
aP= *_i32(a,uint32(dG)+8)
bU=9151943
if aP==bU{goto aV
}
if aP==0{goto aW
}
aQ=aP
aR=bU
aX:bV=int32(*_u8(a,uint32(aQ)))
dH=int32(*_u8(a,uint32(aR)))
if bV!=dH{goto aY
}
bW=1
if bV!=0{aQ=aQ+bW
aR=aR+bW
goto aX
}
ai=1
q:if ai!=0{goto aZ
}
B: *_i32(a,uint32(b)+12)=0
Fn15903(m,b+12,l0,l6)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(b)+12)
bX=Fn15592(m,dJ,8488074)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
*_i32(a,uint32(b)+12)=bX
bY=Fn15592(m,bX,9822789)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
*_i32(a,uint32(b)+12)=bY
aj=0
Fn15894(m,l0,2,1772,l6,aj,bY,ae,aj,aj,aj)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bZ= *_i32(a,uint32(b)+12)
if bZ==0{goto h
}
dN= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[dN].(func(*base.Module,int32))(m,bZ)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto h
C:ae=bI
u=l3
goto y
a0:ds= *_i32(a,uint32(l0)+80)
dt=Fn15102(m,ds,bv,-1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bI=dt
goto C
Q:bv= *_i32(a,uint32(l3)+72)
if bv!=0{goto a0
}
bI=8669354
goto C
a1:Fn15304(m,f)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if i!=0{goto aF
}
g=0
goto b
D:Fn15304(m,f)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
ae=bG
u=bH
goto y
a2:bF=8669354
do=Fn15578(m,bF)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(aI)+72)=do
bG=bF
bH=aI
goto D
R:f=Fn15305(m)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if f!=0{goto a3
}
ac=0
Fn15147(m,ac,ac,ac,16,ac)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
n= -1
goto d
a3:bw= *_i32(a,uint32(l0)+24)
if bw!=0{goto a4
}
a5:bx= *_i32(a,uint32(l0)+132)
if bx!=0{goto a6
}
a7:c7= *_i32(a,uint32(l0)+80)
if c7==0{goto r
}
by= *_i32(a,uint32(f)+296)
if by==0{goto r
}
Fn15097(m,by)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Z= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(f)+296)=Z
if Z==0{goto r
}
c9= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=c9+1
r:if q==0{goto a8
}
bz=Fn15268(m,f,q,2)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if bz!=0{bG=q
bH=bz
goto D
}
aa=q
E:bA= *(*int32)(unsafe.Add(a,_consts[22]))
if bA!=0{goto a9
}
bB=0
ba:if bA!=0{goto bb
}
bc: *_i32(a,uint32(b)+12)=0
Fn15903(m,b+12,l0,l6)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *_i32(a,uint32(b)+12)
bC=Fn15592(m,de,9569999)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
*_i32(a,uint32(b)+12)=bC
bD=Fn15592(m,bC,9822789)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+12)=bD
ab=0
Fn15894(m,l0,2,3067,l6,ab,bD,aa,ab,ab,ab)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
bE= *_i32(a,uint32(b)+12)
if bE!=0{goto bd
}
be:Fn15304(m,f)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl= *_i32(a,uint32(l0)+16)
n=dl
goto d
a4:c5= *_i32(a,uint32(l0)+4)
if f!=0{goto bf
}
bg:goto a5
bf: *_i32(a,uint32(f)+500)=c5
*_i32(a,uint32(f)+496)=bw
goto bg
a6:c6= *_i32(a,uint32(l0)+136)
if f!=0{goto bh
}
bi:goto a7
bh: *_i32(a,uint32(f)+508)=c6
*_i32(a,uint32(f)+504)=bx
goto bi
a8:if l4==0{goto bj
}
aI=Fn15269(m,f,l4,l5,2)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if aI!=0{goto a2
}
aa=8669354
goto E
bj:aa=0
goto E
a9:bB=28159940
goto ba
bb:dc= *_i32(a,uint32(bB))
if dc==8{goto a1
}
goto bc
bd:di= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[di].(func(*base.Module,int32))(m,bE)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto be
aH:o=af
goto aI
aJ:Fn15401(m,v)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn15359(m,v)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto aK
o:ag= *_i32(a,uint32(j)+12)
if ag==0{goto bk
}
bO= *_i32(a,uint32(ag)+4)
if 17<uint32(bO){v=w
j=ag
goto n
}
if int32(1)<<(uint(bO)%32)&131168==0{v=w
j=ag
goto n
}
x=w
goto A
aL:bM= *_i32(a,uint32(j)+40)
if bM==0{goto bl
}
aJ=bM
bm:dz=int32(*_u8(a,uint32(aJ)))
switch dz{case 0:default:w=bL
goto o
case 9,10,13,32:goto bn
}
bl:dA=Fn15423(m,j)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA!=1{goto bo
}
bN=0
bp:w=bN
goto o
bn:aJ=aJ+1
goto bm
bo:bN=j
goto bp
bk:x=w
goto A
aN:bQ=aL
goto aO
aP:Fn15401(m,x)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
Fn15359(m,x)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto aQ
aZ:aS=Fn15439(m,o,8994394)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if aS==0{goto bq
}
dQ= *_i32(a,uint32(l0)+80)
dR=Fn15102(m,dQ,aS,-1)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[dT].(func(*base.Module,int32))(m,aS)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
r=dR
br:if i==0{goto bs
}
l=i
bt: *_i32(a,uint32(l)+28)=1
*_i32(a,uint32(l)+8)=ae
*_i32(a,uint32(l)+20)=u
*_i32(a,uint32(l)+16)=r
*_i32(a,uint32(l)+12)=r
if l3==0{z=l
goto m
}
*_i32(a,uint32(l)+40)=1
z=l
goto m
aR:ah=1
goto p
aS:ah=0
goto p
aU:ah=0
goto p
aV:ai=1
goto q
aW:ai=0
goto q
aY:ai=0
goto q
bq:r=0
goto br
F:ar=0
Fn15147(m,ar,ar,ar,16,ar)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
goto g
G:aq=0
Fn15147(m,aq,aq,aq,16,aq)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
goto c
bu:Fn15891(m,l0,8895374,8927370)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
goto c
bs:dV= *_i32(a,uint32(l0)+28)
s= *_i32(a,uint32(dV))
if s==0{goto bv
}
d5= *(*int32)(unsafe.Add(a,_consts[21]))
c=m.T0[d5].(func(*base.Module,int32)int32)(m,56)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if c==0{goto bw
}
B=0
*_i64(a,uint32(c)+12)=B
*_i32(a,uint32(c)+52)=0
*_i64(a,uint32(c)+44)=B
*_i64(a,uint32(c)+36)=B
*_i64(a,uint32(c)+28)=B
*_i64(a,uint32(c)+20)=B
*_i64(a,uint32(c)+4)=B
*_i32(a,uint32(c))=l1
*_i32(a,uint32(c)+16)=r
d8= *(*int32)(unsafe.Add(a,_consts[21]))
al=m.T0[d8].(func(*base.Module,int32)int32)(m,12)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if al==0{goto bx
}
*_i32(a,uint32(al)+8)=0
*_i64(a,uint32(al))=0
*_i32(a,uint32(c)+44)=al
eb= *(*int32)(unsafe.Add(a,_consts[21]))
an=m.T0[eb].(func(*base.Module,int32)int32)(m,12)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if an==0{goto by
}
*_i32(a,uint32(an)+8)=0
*_i64(a,uint32(an))=0
*_i32(a,uint32(c)+48)=an
aU= *_i32(a,uint32(l0)+28)
b1= *_i32(a,uint32(aU)+12)
if b1!=0{goto bz
}
bA:if uint32(l1)<2{goto bB
}
ef=Fn15578(m,9716496)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh=Fn15592(m,ef,8928816)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
aV=Fn15592(m,eh,9822789)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek= *_i32(a,uint32(l0))
switch ek-1{case 0:goto bC
case 1:b2=1818
goto H
default:}
bD:if aV==0{goto c
}
em= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[em].(func(*base.Module,int32))(m,aV)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto c
bv:dW=Fn15578(m,9716496)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=Fn15592(m,dW,8639066)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
aT=Fn15592(m,dY,9822789)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1= *_i32(a,uint32(l0))
switch d1-1{case 0:goto bE
case 1:b0=1818
goto I
default:}
bF:if aT==0{goto g
}
d3= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[d3].(func(*base.Module,int32))(m,aT)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto g
I:N=0
Fn15894(m,l0,2,b0,N,N,aT,8895374,N,N,N)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto bF
bE:b0=3069
goto I
bw:ak=0
Fn15147(m,ak,ak,ak,16,ak)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto g
bx:am=0
Fn15147(m,am,am,am,16,am)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
*_i32(a,uint32(c)+44)=0
goto c
by:ao=0
Fn15147(m,ao,ao,ao,16,ao)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(c)+48)=0
goto c
J:eS= *_i32(a,uint32(l0)+28)
p= *_i32(a,uint32(eS)+12)
R= *_i32(a,uint32(p)+8)
ch= *_i32(a,uint32(p)+4)
if ch<R{goto bG
}
if R<=0{goto bH
}
if 536870911<uint32(R){goto F
}
ci=1
a4=int32(uint32(R+ci)>>(uint(ci)%32))+R
bI:eU= *_i32(a,uint32(p))
eV= *(*int32)(unsafe.Add(a,_consts[23]))
a5=m.T0[eV].(func(*base.Module,int32,int32)int32)(m,eU,a4<<2)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if a5==0{goto F
}
*_i32(a,uint32(p)+8)=a4
*_i32(a,uint32(p))=a5
eX= *_i32(a,uint32(p)+4)
cj=a5
a6=eX
bJ: *_i32(a,uint32(p)+4)=a6+1
*_i32(a,uint32(cj+a6<<2))=c
l=c
goto bt
bK:aZ= *_i32(a,uint32(aU)+16)
eK= *_i32(a,uint32(aZ))
if 2<=uint32(eK){goto bL
}
cc=aZ
bM: *_i32(a,uint32(c)+52)=cc
cd= *_i32(a,uint32(s)+64)
if cd==0{goto bN
}
k=cd
bO:Q= *_i32(a,uint32(k)+8)
ce= *_i32(a,uint32(k)+4)
if ce<Q{goto bP
}
if Q<=0{goto bQ
}
if 536870911<uint32(Q){goto G
}
cf=1
a1=int32(uint32(Q+cf)>>(uint(cf)%32))+Q
bR:eO= *_i32(a,uint32(k))
eP= *(*int32)(unsafe.Add(a,_consts[23]))
a2=m.T0[eP].(func(*base.Module,int32,int32)int32)(m,eO,a1<<2)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if a2==0{goto G
}
*_i32(a,uint32(k)+8)=a1
*_i32(a,uint32(k))=a2
eR= *_i32(a,uint32(k)+4)
cg=a2
a3=eR
bS: *_i32(a,uint32(k)+4)=a3+1
*_i32(a,uint32(cg+a3<<2))=c
goto J
K: *_i32(a,uint32(b7)+4)=r
b8= *_i32(a,uint32(s)+48)
if b8==0{goto bT
}
b9=b8
bU:if r!=0{goto bV
}
ca=9582942
bW:ez=Fn15172(m,b9,ca,c)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if ez==0{goto J
}
eB=Fn15578(m,9716496)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD=Fn15592(m,eB,8830102)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
aY=Fn15592(m,eD,9822789)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(l0))
switch eG-1{case 0:goto bX
case 1:cb=1818
goto L
default:}
bY:if aY==0{goto c
}
eI= *(*int32)(unsafe.Add(a,_consts[20]))
m.T0[eI].(func(*base.Module,int32))(m,aY)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
goto c
bB: *_i32(a,uint32(aU)+4)=c
*_i32(a,uint32(c))=0
*_i32(a,uint32(c)+52)=s
b7=s
goto K
bZ:switch l1{case 0:goto bu
case 1:goto b0
default:goto bK
}
bz:ee= *_i32(a,uint32(b1)+4)
if 0<ee{goto bZ
}
goto bA
H:O=0
Fn15894(m,l0,2,b2,O,O,aV,8895374,O,O,O)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto bD
bC:b2=3069
goto H
b0:aW=0
eo= *(*int32)(unsafe.Add(a,_consts[21]))
y=m.T0[eo].(func(*base.Module,int32)int32)(m,84)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if y==0{goto b1
}
b6=0
base.MemoryFill(m,y,b6,int32(84))
ap= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(y)+60)=ap
if ap==b6{goto M
}
ev= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=ev+1
M: *_i32(a,uint32(c)+52)=y
if y!=0{b7=y
goto K
}
goto c
b1:if l0!=0{goto b2
}
b3=aW
b4=aW
b5=aW
b3:Fn15147(m,b4,b5,b3,16,0)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto M
b2: *_i32(a,uint32(l0)+16)=2
eq= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=eq+1
er= *_i32(a,uint32(l0)+24)
es= *_i32(a,uint32(l0)+8)
et= *_i32(a,uint32(l0)+4)
b3=et
b4=er
b5=es
goto b3
bT:ew= *_i32(a,uint32(l0)+28)
ex= *_i32(a,uint32(ew)+8)
aX=Fn15164(m,5,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(s)+48)=aX
if aX==0{goto c
}
b9=aX
goto bU
bV:ca=r
goto bW
L:P=0
Fn15894(m,l0,2,cb,P,P,aY,8895374,P,P,P)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto bY
bX:cb=3069
goto L
bL:eL= *_i32(a,uint32(aZ)+52)
cc=eL
goto bM
bN:a0=Fn15911(m)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
*_i32(a,uint32(s)+64)=a0
if a0==0{goto c
}
k=a0
goto bO
bP:eN= *_i32(a,uint32(k))
cg=eN
a3=ce
goto bS
bQ:a1=20
goto bR
bG:eT= *_i32(a,uint32(p))
cj=eT
a6=ch
goto bJ
bH:a4=20
goto bI
aD:e3= *_i32(a,uint32(z)+36)
*_i32(a,uint32(z)+36)=e3+1
goto aE
}
func Fn18495(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var dS,dT,dU,b,bF,dV,B,dW,dX,dY,dZ,bG,d0,d1,d2,d3 int32
var d4,o,t,d5,d6,d7,d8,d9,ea,eb,ec,bH,ed,bI,ee,ae int32
var L,ef,eg,u,af,ag,ah,eh,bJ,ei,ai,N,bK,bL,bM,aj int32
var bN,bO,ak,al,bP,bQ,am,an,bR,ao,ap,bS,aq,ar,bT,bU int32
var bV,bW,bX,bY,bZ,b0,ej,as,b1,b2,at,b3,au,av,b4,aw int32
var ax,b5,ay,az,b6,b7,aA,b8,aB,ek,el,b9,ca,em,cb,en int32
var eo,cc,aC,C,ep,eq,er,es,et,eu,ev,ew,aD,O,ex,ey int32
var aE,D,ez,aF,aG,eA,aH,eB,aI,eC,eD,eE,E,eF,aJ,F int32
var eG,eH,eI,eJ,aK,G,eK,eL,eM,eN,eO,eP,eQ,eR,eS,cd int32
var aL,eT,eU,eV,eW,eX,v,eY,aM,aN,aO,p,ce,eZ,cf,cg int32
var ch,H,ci,cj,ck,P,aP,aQ,aR,e0,cl,cm,cn,e1,e2,e3 int32
var co,e4,I,aS,e5,e6,e7,e8,e9,cp,cq,fa,fb,fc,fd,fe int32
var ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,fu int32
var fv,fw,cr,cs,ct,fx,fy,fz,aT,fA,fB,fC,cu,fD,fE,fF int32
var cv,cw,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT int32
var fU,fV,fW,fX,fY,fZ,f0,f1,f2,w,f3,Q,f4,J,e,f5 int32
var cx,x,f6,g,cy,f7,f8,cz,f9,cA,aU,y,cB,cC,aV,cD int32
var ga,cE,cF,h,gb,gc,gd,aW,ge,R,gf,gg,gh,gi,gj,gk int32
var gl,cG,gm,aX,cH,aY,cI,gn,gp,gq,cJ,gr,gs,gt,aZ,cK int32
var gu,cL,gv,gw,gx,q,a0,a1,a2,gy,cM,gz,a3,S,cN,cO int32
var cP,a4,cQ,cR,a5,a6,cS,cT,a7,a8,cU,a9,ba,cV,bb,bc int32
var cW,cX,cY,cZ,c0,c1,c2,c3,gA,bd,c4,c5,be,c6,bf,bg int32
var c7,bh,bi,c8,bj,bk,c9,da,z,db,gB,bl,bm,gC,gD,dc int32
var gE,gF,gG,dd,gH,de,gI,d,df,dg,f,gJ,gK,dh,di,gL int32
var gM,gN,dj,T,dk,gO,gP,dl,dm,dn,do,dp,r,dq,gQ,U int32
var gR,dr,gS,gT,ds,gU,gV,dt,gW,gX,du,dv,dw,dx,dy,bn int32
var bo,V,dz,bp,dA,bq,br,W,dB,bs,dC,X,bt,Y,dD,bu int32
var dE,bv,dF,j,k,l,A,gY,bw,Z,aa,bx,dG,by,dH,dI int32
var bz,ab,ac,bA,dJ,dK,dL,bB,ad,bC,dM,bD,dN,dO,bE,n int32
var s,dP,gZ,g0,g1,g2,g3,i,g4,g5,g6,g7,dQ,g8,g9,ha int32
var K,hb,hc,hd,he,hf,dR,hg,hh,c int32
var hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,hs,ht,hu,hv,hw int64
_=gL
dS=m.G0
dT=m.G4
if dS-dT<65536{goto D
}
dU=m.G0
b=dU-128
m.G0=b
bF=Fn18496(m,l0,l1)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if bF<=0{c=bF
goto b
}
B=1
switch l0{case 0,8:goto E
case 1:goto F
case 2:goto G
default:case 4:goto H
case 5:c=B
goto b
case 7:aS=B
goto m
}
Fn17928(m)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn17929(m,9131175,407,8575114)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=dY
Fn17930(m,6,786689,9161034,b)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
c=0
b:m.G0=b+128
return c
D:base.Wasm_trap_unreachable()
for{}
a:return 0
j:f3= *_i32(a,uint32(l2))
Q=Fn18631(m,f3)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
J= *_i32(a,uint32(l2)+32)
e= *_i32(a,uint32(l2)+24)
f5=Fn37997(m,e)
a=m.M
cx=b+108
x=0
f6=m.G0
g=f6-16
m.G0=g
*_i32(a,uint32(g)+8)=x
if J==x{K=x
goto i
}
if Q==0{K=x
goto i
}
cy=1
f7=int32(*_u8(a,uint32(w)))
if f7!=104{aU=x
y=cy
goto n
}
f8=int32(*_u8(a,uint32(w)+1))
if f8!=101{aU=x
y=cy
goto n
}
cz=int32(*_u8(a,uint32(w)+2))
f9=base.B2i32(cz!=120)
if cz!=120{goto I
}
cA=3
J:aU=cA
y=f9
n:cB=aU+w
if Q==0{goto k
}
if cB==0{goto k
}
cC= *_i32(a,uint32(Q))
if cC==0{goto k
}
aV=Q
cD=cC
K:ga=Fn37990(m,cB,cD)
a=m.M
if ga==0{goto L
}
cE=aV+20
cF= *_i32(a,uint32(cE))
if cF!=0{aV=cE
cD=cF
goto K
}
k:h=0
M:if cx!=0{goto N
}
O:if h==0{goto c
}
gb= *_i32(a,uint32(h)+4)
switch gb-1{case 0,1:goto P
default:d=0
case 3:goto Q
case 4:goto R
}
f:df=1
if uint32(d)<=uint32(df){goto S
}
dg=d
T:f=Fn18827(m,dg,9120799,327)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if f==0{goto c
}
if d==0{goto U
}
gK= *_i32(a,uint32(h)+4)
switch gK-1{case 0,1:goto V
default:i=d
case 3:goto W
case 4:goto X
}
d:hw= *_i64(a,uint32(h))
*_i32(a,uint32(J)+16)= -1
*_i32(a,uint32(J)+12)=i
*_i32(a,uint32(J)+8)=f
*_i64(a,uint32(J))=hw
g4= *_i32(a,uint32(g)+8)
Fn17307(m,g4)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
K=1
i:m.G0=g+16
if K==0{goto Y
}
dR= *_i32(a,uint32(l2)+32)
hg= *_i32(a,uint32(dR)+8)
*_i32(a,uint32(l2)+92)=hg
hh= *_i32(a,uint32(dR)+12)
*_i32(a,uint32(l2)+100)=hh
c=1
goto b
Z:f2= *_i32(a,uint32(l1)+32)
if f2==7{goto aa
}
ab:c=aS
goto b
ac:switch l0{case 0,8:goto ad
default:c=I
goto b
}
m:e5= *_i32(a,uint32(l2)+4)
switch e5-1{case 0:goto Z
case 1:goto ae
default:c=aS
goto b
}
E:I= *_i32(a,uint32(l2)+20)
if l0!=7{goto ac
}
aS=I
goto m
H:eS= *_i32(a,uint32(l2)+24)
cd= *_i32(a,uint32(l2)+12)
aL=0
*_i32(a,uint32(b)+108)=aL
eT= *_i32(a,uint32(l2)+4)
if eT!=2{goto af
}
if l1==0{w=cd
goto j
}
v= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l2)+12)=v
eY= *_i32(a,uint32(l2)+16)
if eY==0{goto ag
}
*_i32(a,uint32(l2)+40)=7890280
aM=l2+40
aN=50
aO=0
p=aO
ah:ce=aM+p
eZ=int32(*_u8(a,uint32(ce)))
if eZ==0{goto ai
}
cf=p+1
if aN!=cf{p=cf
goto ah
}
cl=v
cm=aN
cn=aO
aj:e1=Fn37997(m,cl)
a=m.M
if 3<uint32(e1+(cm+cn)){w=aM
goto j
}
Fn17928(m)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
Fn17929(m,9131175,573,8575114)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
co=0
Fn17930(m,6,786691,co,co)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
c= -1
goto b
G:eO= *_i32(a,uint32(l2)+4)
if eO!=1{c=B
goto b
}
eP= *_i32(a,uint32(l1)+32)
if eP&-4!=4{c=B
goto b
}
eQ= *_i32(a,uint32(l2)+32)
eR= *_i32(a,uint32(eQ)+16)
*_i32(a,uint32(l2)+20)=eR
c=B
goto b
F:bG= *_i32(a,uint32(l2)+4)
if bG==0{goto ak
}
d4= *_i32(a,uint32(l1)+12)
if d4==0{goto l
}
o= *_i32(a,uint32(l2))
t= *_i32(a,uint32(o))
if t&49648!=0{goto al
}
am:if t&2048!=0{goto an
}
ao:if t&1536!=0{goto ap
}
aq:if t&12288!=0{goto ar
}
as:if t&6!=0{goto at
}
au:if t&8==0{goto l
}
ea= *_i32(a,uint32(o)+20)
if ea!=0{goto l
}
g:Fn17928(m)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn17929(m,9131175,446,8575114)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
bH=0
Fn17930(m,6,147,bH,bH)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
c= -2
goto b
ak:Fn17928(m)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
Fn17929(m,9131175,424,8575114)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+20)=1
*_i32(a,uint32(b)+16)=d2
Fn17930(m,6,524556,9161034,b+16)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
c=0
goto b
l:bI=1
ee= *_i32(a,uint32(l1)+32)
switch ee-bI{case 0:goto av
case 1:goto aw
default:c=bI
goto b
case 3:goto ax
case 4:goto ay
case 5:goto az
case 6:goto aA
}
al:d5= *_i32(a,uint32(o)+24)
if d5==0{goto g
}
goto am
an:d6= *_i32(a,uint32(o)+24)
if d6==0{goto g
}
goto ao
ap:d7= *_i32(a,uint32(o)+24)
if d7==0{goto g
}
goto aq
ar:d8= *_i32(a,uint32(o)+24)
if d8==0{goto g
}
goto as
at:d9= *_i32(a,uint32(o)+20)
if d9==0{goto g
}
goto au
aA:aK= *_i32(a,uint32(l2)+32)
G=b+108
eK= *_i32(a,uint32(l1)+28)
eL= *_i32(a,uint32(l2)+24)
eM= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(G)+16)= -1
*_i32(a,uint32(G)+12)=eM
*_i32(a,uint32(G)+8)=eL
*_i32(a,uint32(G)+4)=7
*_i32(a,uint32(G))=eK
eN= *_i32(a,uint32(b)+124)
*_i32(a,uint32(aK)+16)=eN
hu= *_i64(a,uint32(b)+116)
*_i64(a,uint32(aK)+8)=hu
hv= *_i64(a,uint32(b)+108)
*_i64(a,uint32(aK))=hv
c=1
goto b
ay:aJ= *_i32(a,uint32(l2)+32)
F=b+108
eG= *_i32(a,uint32(l1)+28)
eH= *_i32(a,uint32(l2)+24)
eI= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(F)+16)= -1
*_i32(a,uint32(F)+12)=eI
*_i32(a,uint32(F)+8)=eH
*_i32(a,uint32(F)+4)=5
*_i32(a,uint32(F))=eG
eJ= *_i32(a,uint32(b)+124)
*_i32(a,uint32(aJ)+16)=eJ
hs= *_i64(a,uint32(b)+116)
*_i64(a,uint32(aJ)+8)=hs
ht= *_i64(a,uint32(b)+108)
*_i64(a,uint32(aJ))=ht
c=1
goto b
az:aI= *_i32(a,uint32(l2)+32)
eC= *_i32(a,uint32(l1)+28)
eD= *_i32(a,uint32(l2)+24)
eE= *_i32(a,uint32(l2)+20)
E=b+108
*_i32(a,uint32(E)+16)= -1
*_i32(a,uint32(E)+12)=eE
*_i32(a,uint32(E)+8)=eD
*_i32(a,uint32(E)+4)=6
*_i32(a,uint32(E))=eC
eF= *_i32(a,uint32(b)+124)
*_i32(a,uint32(aI)+16)=eF
hq= *_i64(a,uint32(b)+116)
*_i64(a,uint32(aI)+8)=hq
hr= *_i64(a,uint32(b)+108)
*_i64(a,uint32(aI))=hr
c=1
goto b
ax:aE= *_i32(a,uint32(l2)+32)
D=b+108
ez= *_i32(a,uint32(l1)+28)
aF= *_i32(a,uint32(l2)+24)
aG= *_i32(a,uint32(l2)+20)
if aF==0{aH=aG
goto o
}
if aG!=0{aH=aG
goto o
}
eA=Fn37997(m,aF)
a=m.M
aH=eA
o: *_i32(a,uint32(D)+16)= -1
*_i32(a,uint32(D)+12)=aH
*_i32(a,uint32(D)+8)=aF
*_i32(a,uint32(D)+4)=4
*_i32(a,uint32(D))=ez
eB= *_i32(a,uint32(b)+124)
*_i32(a,uint32(aE)+16)=eB
ho= *_i64(a,uint32(b)+116)
*_i64(a,uint32(aE)+8)=ho
hp= *_i64(a,uint32(b)+108)
*_i64(a,uint32(aE))=hp
c=1
goto b
aw:u= *_i32(a,uint32(l2)+24)
if u!=0{goto aB
}
aD= *_i32(a,uint32(l2)+32)
O=b+108
ex= *_i32(a,uint32(l1)+28)
*_i64(a,uint32(O)+12)= -4294967292
*_i32(a,uint32(O)+8)=l2+20
*_i32(a,uint32(O)+4)=2
*_i32(a,uint32(O))=ex
ey= *_i32(a,uint32(b)+124)
*_i32(a,uint32(aD)+16)=ey
hm= *_i64(a,uint32(b)+116)
*_i64(a,uint32(aD)+8)=hm
hn= *_i64(a,uint32(b)+108)
*_i64(a,uint32(aD))=hn
c=1
goto b
av:ae= *_i32(a,uint32(l2)+32)
L=b+108
ef= *_i32(a,uint32(l1)+28)
*_i64(a,uint32(L)+12)= -4294967292
*_i32(a,uint32(L)+8)=l2+20
*_i32(a,uint32(L)+4)=1
*_i32(a,uint32(L))=ef
eg= *_i32(a,uint32(b)+124)
*_i32(a,uint32(ae)+16)=eg
hi= *_i64(a,uint32(b)+116)
*_i64(a,uint32(ae)+8)=hi
hj= *_i64(a,uint32(b)+108)
*_i64(a,uint32(ae))=hj
c=1
goto b
aB:if bG==2{goto aC
}
Fn17928(m)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
Fn17929(m,9131175,492,8575114)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+36)=1
*_i32(a,uint32(b)+32)=ev
Fn17930(m,6,524556,8796140,b+32)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
c=0
goto b
aC:af=0
ag= *_i32(a,uint32(u)+4)
ah=ag-1
eh=int32(*_u8(a,uint32(u)+16))
if eh&4!=0{goto aD
}
if ag==0{goto aE
}
ej= *_i32(a,uint32(u))
as= *_i32(a,uint32(ej+ah<<2))
b1=0
b2=16
at=int32(uint32(as)>>(uint(b2)%32))
if at!=0{goto aF
}
b3=b1
aG:if at!=0{goto aH
}
au=as
aI:av=int32(uint32(au)>>8)
if av!=0{goto aJ
}
b4=0
aK:if av!=0{goto aL
}
aw=au
aM:ax=int32(uint32(aw)>>4)
if ax!=0{goto aN
}
b5=0
aO:if ax!=0{goto aP
}
ay=aw
aQ:az=int32(uint32(ay)>>2)
if az!=0{goto aR
}
b6=0
aS:if az!=0{goto aT
}
b7=ay
aU:aA=ah<<5|base.B2i32(as!=b1)|b3|b4|b5|b6+base.B2i32(1<uint32(b7))
p:b8=base.I32_div_s(aA+7,int32(8))
*_i32(a,uint32(l2)+100)=b8
aB=Fn18826(m,b8,9131175,473)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
*_i32(a,uint32(l2)+92)=aB
if aB==0{goto aV
}
el= *_i32(a,uint32(l2)+24)
b9= *_i32(a,uint32(l2)+100)
if b9<0{goto aW
}
ca=1
em=Fn17320(m,el,aB,b9,ca,ca)
a=m.M
cb=em
aX:if cb<0{goto aY
}
aC= *_i32(a,uint32(l2)+32)
C=b+108
ep= *_i32(a,uint32(l1)+28)
eq= *_i32(a,uint32(l2)+92)
er= *_i32(a,uint32(l2)+100)
*_i32(a,uint32(C)+16)= -1
*_i32(a,uint32(C)+12)=er
*_i32(a,uint32(C)+8)=eq
*_i32(a,uint32(C)+4)=2
*_i32(a,uint32(C))=ep
es= *_i32(a,uint32(b)+124)
*_i32(a,uint32(aC)+16)=es
hk= *_i64(a,uint32(b)+116)
*_i64(a,uint32(aC)+8)=hk
hl= *_i64(a,uint32(b)+108)
*_i64(a,uint32(aC))=hl
c=1
goto b
aD:bJ= *_i32(a,uint32(u)+8)
if 0<bJ{goto aZ
}
bZ=af
a0:if ag!=0{goto a1
}
b0=0
a2:aA=b0
goto p
aZ:ei= *_i32(a,uint32(u))
ai=ei
N=ah
bK=af
bL=bJ
bM=af
a3:if N!=0{goto a4
}
aj= -1
a5:bN=0
bO=16
ak= *_i32(a,uint32(ai))
al=int32(uint32(ak)>>(uint(bO)%32))
if al!=0{goto a6
}
bP=bN
a7:bQ=0
if al!=0{goto a8
}
am=ak
a9:an=int32(uint32(am)>>8)
if an!=0{goto ba
}
bR=bQ
bb:if an!=0{goto bc
}
ao=am
bd:ap=int32(uint32(ao)>>4)
if ap!=0{goto be
}
bS=0
bf:if ap!=0{goto bg
}
aq=ao
bh:ar=int32(uint32(aq)>>2)
if ar!=0{goto bi
}
bT=0
bj:if ar!=0{goto bk
}
bU=aq
bl:if N!=0{goto bm
}
bV=bP|base.B2i32(ak!=bQ)|bR|bS|bT+base.B2i32(1<uint32(bU))
bn:bW=(aj^-1)&32+bK+bV
bX=1
bY=bL-bX
if bY!=0{ai=ai+4
N=N-bX
bK=bW
bL=bY
bM=aj
goto a3
}
bZ=bW
goto a0
a4:aj=bM
goto a5
a6:bP=bO
goto a7
a8:am=al
goto a9
ba:bR=8
goto bb
bc:ao=an
goto bd
be:bS=4
goto bf
bg:aq=ap
goto bh
bi:bT=2
goto bj
bk:bU=ar
goto bl
bm:bV=bN
goto bn
a1:b0=bZ
goto a2
aE:aA=0
goto p
aF:b3=b2
goto aG
aH:au=at
goto aI
aJ:b4=8
goto aK
aL:aw=av
goto aM
aN:b5=4
goto aO
aP:ay=ax
goto aQ
aR:b6=2
goto aS
aT:b7=az
goto aU
aV:c=0
goto b
aW:cb= -1
goto aX
aY:en= *_i32(a,uint32(l2)+92)
Fn18829(m,en,9131175,480)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
cc=0
*_i32(a,uint32(l2)+92)=cc
c=cc
goto b
af:Fn17928(m)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
Fn17929(m,9131175,555,8575114)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+68)=4
*_i32(a,uint32(b)+64)=eW
Fn17930(m,6,147,9025208,b- -64)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
c=aL
goto b
ag:w=v
goto j
ai:if p==49{goto bo
}
cg=aM+p
ch=p^ -1+aN
H=0
bp:ci=H+cg
cj=v+H
ck=int32(*_u8(a,uint32(cj)))
if ck==0{goto bq
}
*_u8(a,uint32(ci))=uint8(ck)
P=H+1
if ch!=P{H=P
goto bp
}
aP=v+P
aQ=ch
aR=P+cg
q:e0=0
*_u8(a,uint32(aR))=uint8(e0)
cl=aP
cm=p
cn=aQ
goto aj
bo:aP=v
aQ=aO
aR=ce
goto q
bq:aP=cj
aQ=H
aR=ci
goto q
ae:e6= *_i32(a,uint32(l1)+32)
switch e6-1{case 0:goto br
case 1:goto bs
default:case 3:goto bt
case 4:goto bu
case 6:goto bv
}
Fn17928(m)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
Fn17929(m,9131175,649,8575114)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft= *_i32(a,uint32(l2)+4)
fu= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+88)=fu
*_i32(a,uint32(b)+84)=7
*_i32(a,uint32(b)+80)=ft
Fn17930(m,6,524556,9100577,b+80)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
c=0
goto b
bv:fn= *_i32(a,uint32(l2)+32)
fo= *_i32(a,uint32(l2)+24)
fp=Fn18922(m,fn,fo,l2+28)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
c=fp
goto b
bu:fj= *_i32(a,uint32(l2)+32)
fk= *_i32(a,uint32(l2)+28)
fl=Fn18914(m,fj,l2+24,fk,l2+20)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
c=fl
goto b
bt:fe= *_i32(a,uint32(l2)+32)
ff= *_i32(a,uint32(l2)+24)
fg= *_i32(a,uint32(l2)+28)
fh=Fn18912(m,fe,ff,fg)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
c=fh
goto b
bs:cp= *_i32(a,uint32(l2)+32)
cq= *_i32(a,uint32(l2)+24)
if cq!=0{goto bw
}
fc=Fn18900(m,cp,l2+20)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc!=0{goto r
}
c=0
goto b
br:e7= *_i32(a,uint32(l2)+32)
e8=Fn18895(m,e7,l2+20)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
c=e8
goto b
r:c=1
goto b
bw:fa=Fn18909(m,cp,cq)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa!=0{goto r
}
c=0
goto b
ad:fw= *_i32(a,uint32(l2)+4)
if fw!=1{c=I
goto b
}
if l0!=0{goto bx
}
cr=28
by:cs= *_i32(a,uint32(l2+cr))
ct= *_i32(a,uint32(l1)+32)
if ct!=0{goto bz
}
fx= *_i32(a,uint32(l1)+36)
if fx==0{goto bA
}
fB= *_i32(a,uint32(l2)+32)
fC= *_i32(a,uint32(fB)+4)
cu=fC
bB:switch cu-1{case 0:goto bC
case 1:goto bD
default:case 3:goto bE
case 4:goto bF
case 6:goto bG
}
Fn17928(m)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
Fn17929(m,9131175,695,8575114)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
fZ= *_i32(a,uint32(l2)+4)
f0= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+104)=f0
*_i32(a,uint32(b)+100)=l0
*_i32(a,uint32(b)+96)=fZ
Fn17930(m,6,524556,9100631,b+96)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
c=0
goto b
bx:cr=20
goto by
bG:fS= *_i32(a,uint32(l2)+32)
fT= *_i32(a,uint32(l2)+24)
fU= *_i32(a,uint32(fT))
fV=Fn18924(m,fS,fU,cs)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
c=fV
goto b
bF:fO= *_i32(a,uint32(l2)+32)
fP= *_i32(a,uint32(l2)+24)
fQ=Fn18917(m,fO,fP,cs)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
c=fQ
goto b
bE:fK= *_i32(a,uint32(l2)+32)
fL= *_i32(a,uint32(l2)+24)
fM=Fn18915(m,fK,fL)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
c=fM
goto b
bD:cv= *_i32(a,uint32(l2)+32)
cw= *_i32(a,uint32(l2)+24)
if cw!=0{goto bH
}
fI=Fn18902(m,cv,I)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
c=fI
goto b
bC:fD= *_i32(a,uint32(l2)+32)
fE=Fn18897(m,fD,I)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
c=fE
goto b
bz:cu=ct
goto bB
bA:Fn17928(m)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
Fn17929(m,9131175,667,8575114)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
aT=0
Fn17930(m,6,786691,aT,aT)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
c=aT
goto b
bH:fG=Fn18910(m,cv,cw)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
c=fG
goto b
aa: *_i32(a,uint32(l2)+24)=l2+96
goto ab
I:cA=0
goto J
L:h=aV
goto M
N: *_i32(a,uint32(cx))=base.B2i32(h!=0)
goto O
c:g9= *_i32(a,uint32(g)+8)
Fn17307(m,g9)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
K=0
goto i
bI:Fn17928(m)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
Fn17929(m,9120799,122,8450591)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
dQ=0
Fn17930(m,15,103,dQ,dQ)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
goto c
bJ:gI=Fn37997(m,e)
a=m.M
d=gI+1
goto f
R:if y!=0{d=f5
goto f
}
de=Fn37997(m,e)
a=m.M
if de&1!=0{goto bI
}
d=int32(uint32(de)>>1)
goto f
Q:if y!=0{goto bJ
}
Fn17928(m)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
Fn17929(m,9120799,112,8450591)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
dd=0
Fn17930(m,15,524550,dd,dd)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto c
P:if y==0{goto bK
}
aW=g+8
ge=int32(*_u8(a,uint32(e)))
R=base.B2i32(ge==45)+e
gf=int32(*_u8(a,uint32(R)))
if gf!=48{goto s
}
gg=int32(*_u8(a,uint32(R)+1))
if gg|32!=120{goto s
}
gh=Fn17279(m,aW,R+2)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if gh!=0{goto t
}
aX=0
u:cH=aX
bL:if cH==0{goto c
}
aY= *_i32(a,uint32(g)+8)
if aY==0{goto c
}
cI= *_i32(a,uint32(h)+4)
if cI==2{goto bM
}
aZ=aY
cK=cI
bN:if cK!=1{q=aZ
goto v
}
gu= *_i32(a,uint32(aZ)+12)
cL= *_i32(a,uint32(g)+8)
if base.B2i32(gu!=0)==0{q=cL
goto v
}
gv=Fn17397(m,cL,1)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
if gv==0{goto c
}
gx= *_i32(a,uint32(g)+8)
q=gx
v:a0=0
a1= *_i32(a,uint32(q)+4)
a2=a1-1
gy=int32(*_u8(a,uint32(q)+16))
if gy&4!=0{goto bO
}
if a1==0{goto bP
}
gA= *_i32(a,uint32(q))
bd= *_i32(a,uint32(gA+a2<<2))
c4=0
c5=16
be=int32(uint32(bd)>>(uint(c5)%32))
if be!=0{goto bQ
}
c6=c4
bR:if be!=0{goto bS
}
bf=bd
bT:bg=int32(uint32(bf)>>8)
if bg!=0{goto bU
}
c7=0
bV:if bg!=0{goto bW
}
bh=bf
bX:bi=int32(uint32(bh)>>4)
if bi!=0{goto bY
}
c8=0
bZ:if bi!=0{goto b0
}
bj=bh
b1:bk=int32(uint32(bj)>>2)
if bk!=0{goto b2
}
c9=0
b3:if bk!=0{goto b4
}
da=bj
b5:z=a2<<5|base.B2i32(bd!=c4)|c6|c7|c8|c9+base.B2i32(1<uint32(da))
w:if z&7!=0{goto b6
}
db=z+8
b7:gB= *_i32(a,uint32(h)+4)
if gB==1{goto b8
}
bl=z
b9:bm= *_i32(a,uint32(h)+12)
if bm==0{goto ca
}
if uint32(bl)<=uint32(bm<<3){d=bm
goto f
}
Fn17928(m)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
Fn17929(m,9120799,102,8450591)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
dc=0
Fn17930(m,15,116,dc,dc)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto c
bK:gc=Fn17279(m,g+8,e)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
cH=gc
goto bL
t:gl=int32(*_u8(a,uint32(e)))
if gl!=45{goto x
}
cG= *_i32(a,uint32(aW))
gm= *_i32(a,uint32(cG)+4)
if gm==0{goto x
}
*_i32(a,uint32(cG)+12)=1
x:aX=1
goto u
s:gj=Fn17280(m,aW,R)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if gj!=0{goto t
}
aX=0
goto u
bM:gn= *_i32(a,uint32(aY)+12)
if gn==0{gs= *_i32(a,uint32(g)+8)
gt= *_i32(a,uint32(h)+4)
aZ=gs
cK=gt
goto bN
}
Fn17928(m)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
Fn17929(m,9120799,60,8450591)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
cJ=0
Fn17930(m,15,122,cJ,cJ)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
goto c
bO:cM= *_i32(a,uint32(q)+8)
if 0<cM{goto cb
}
c2=a0
cc:if a1!=0{goto cd
}
c3=0
ce:z=c3
goto w
cb:gz= *_i32(a,uint32(q))
a3=gz
S=a2
cN=a0
cO=cM
cP=a0
cf:if S!=0{goto cg
}
a4= -1
ch:cQ=0
cR=16
a5= *_i32(a,uint32(a3))
a6=int32(uint32(a5)>>(uint(cR)%32))
if a6!=0{goto ci
}
cS=cQ
cj:cT=0
if a6!=0{goto ck
}
a7=a5
cl:a8=int32(uint32(a7)>>8)
if a8!=0{goto cm
}
cU=cT
cn:if a8!=0{goto co
}
a9=a7
cp:ba=int32(uint32(a9)>>4)
if ba!=0{goto cq
}
cV=0
cr:if ba!=0{goto cs
}
bb=a9
ct:bc=int32(uint32(bb)>>2)
if bc!=0{goto cu
}
cW=0
cv:if bc!=0{goto cw
}
cX=bb
cx:if S!=0{goto cy
}
cY=cS|base.B2i32(a5!=cT)|cU|cV|cW+base.B2i32(1<uint32(cX))
cz:cZ=(a4^-1)&32+cN+cY
c0=1
c1=cO-c0
if c1!=0{a3=a3+4
S=S-c0
cN=cZ
cO=c1
cP=a4
goto cf
}
c2=cZ
goto cc
cg:a4=cP
goto ch
ci:cS=cR
goto cj
ck:a7=a6
goto cl
cm:cU=8
goto cn
co:a9=a8
goto cp
cq:cV=4
goto cr
cs:bb=ba
goto ct
cu:cW=2
goto cv
cw:cX=bc
goto cx
cy:cY=cQ
goto cz
cd:c3=c2
goto ce
bP:z=0
goto w
bQ:c6=c5
goto bR
bS:bf=be
goto bT
bU:c7=8
goto bV
bW:bh=bg
goto bX
bY:c8=4
goto bZ
b0:bj=bi
goto b1
b2:c9=2
goto b3
b4:da=bk
goto b5
b6:db=z
goto b7
b8:bl=db
goto b9
ca:d=int32(uint32(bl+7)>>3)
goto f
S:dg=df
goto T
U:i=0
goto d
X:if y==0{goto cA
}
if d==0{i=d
goto d
}
base.MemoryCopy(m,f,e,d)
i=d
goto d
W:if(f^e)&3!=0{goto cB
}
dw=0
dx=base.B2i32(d!=dw)
if e&3==dw{goto cC
}
if d==0{goto cD
}
dy=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(f))=uint8(dy)
if dy==0{goto cE
}
bn=1
bo=f+bn
V=d-bn
dz=0
bp=e+bn
if bp&3==dz{goto y
}
if V==0{goto y
}
dA=int32(*_u8(a,uint32(bp)))
*_u8(a,uint32(bo))=uint8(dA)
if dA==0{n=V
s=bo
goto e
}
bq=2
br=f+bq
W=d-bq
dB=0
bs=e+bq
if bs&3==dB{goto z
}
if W==0{goto z
}
dC=int32(*_u8(a,uint32(bs)))
*_u8(a,uint32(br))=uint8(dC)
if dC==0{n=W
s=br
goto e
}
X=3
bt=f+X
Y=d-X
dD=0
bu=e+X
if bu&X==dD{goto A
}
if Y==0{goto A
}
dE=int32(*_u8(a,uint32(bu)))
*_u8(a,uint32(bt))=uint8(dE)
if dE==0{n=Y
s=bt
goto e
}
bv=4
dF=d-bv
j=dF
k=f+bv
l=e+bv
A=base.B2i32(dF!=0)
h:if A==0{bE=k
goto B
}
gY=int32(*_u8(a,uint32(l)))
if gY==0{goto cF
}
if uint32(j)<4{ab=j
ac=k
bA=l
goto C
}
bw=j
Z=k
aa=l
cG:bx= *_i32(a,uint32(aa))
dG= -2139062144
if(16843008-bx|bx)&dG!=dG{dJ=bw
dK=Z
dL=aa
goto cH
}
*_i32(a,uint32(Z))=bx
by=4
dH=Z+by
dI=aa+by
bz=bw-by
if 3<uint32(bz){bw=bz
Z=dH
aa=dI
goto cG
}
ab=bz
ac=dH
bA=dI
C:if ab==0{bE=ac
goto B
}
dJ=ab
dK=ac
dL=bA
cH:bB=dJ
ad=dK
bC=dL
cI:dM=int32(*_u8(a,uint32(bC)))
*_u8(a,uint32(ad))=uint8(dM)
if dM==0{goto cJ
}
bD=1
dN=ad+bD
dO=bB-bD
if dO!=0{bB=dO
ad=dN
bC=bC+bD
goto cI
}
bE=dN
B:n=0
s=bE
e:if n!=0{goto cK
}
cL:i=d-1
goto d
V:dh= *_i32(a,uint32(g)+8)
if d<0{goto cM
}
di=1
gL=Fn17320(m,dh,f,d,di,di)
a=m.M
cM:gM= *_i32(a,uint32(h)+4)
if gM!=1{i=d
goto d
}
gN= *_i32(a,uint32(dh)+12)
if base.B2i32(gN!=0)==0{i=d
goto d
}
dj=d&3
if dj!=0{goto cN
}
do=f
dp=d
cO:if uint32(d)<4{i=d
goto d
}
r=do
dq=dp
cP:gQ=int32(*_u8(a,uint32(r)))
U= -1
gR=gQ^U
*_u8(a,uint32(r))=uint8(gR)
dr=r+1
gS=int32(*_u8(a,uint32(dr)))
gT=gS^U
*_u8(a,uint32(dr))=uint8(gT)
ds=r+2
gU=int32(*_u8(a,uint32(ds)))
gV=gU^U
*_u8(a,uint32(ds))=uint8(gV)
dt=r+3
gW=int32(*_u8(a,uint32(dt)))
gX=gW^U
*_u8(a,uint32(dt))=uint8(gX)
du=4
dv=dq-du
if dv!=0{r=r+du
dq=dv
goto cP
}
i=d
goto d
cN:T=f
dk=dj
cQ:gO=int32(*_u8(a,uint32(T)))
gP=gO^ -1
*_u8(a,uint32(T))=uint8(gP)
dl=1
dm=T+dl
dn=dk-dl
if dn!=0{T=dm
dk=dn
goto cQ
}
do=dm
dp=d& -4
goto cO
cB:ab=d
ac=f
bA=e
goto C
cC:j=d
k=f
l=e
A=dx
goto h
cD:j=d
k=f
l=e
A=dx
goto h
cE:n=d
s=f
goto e
y:j=V
k=bo
l=bp
A=base.B2i32(V!=dz)
goto h
z:j=W
k=br
l=bs
A=base.B2i32(W!=dB)
goto h
A:j=Y
k=bt
l=bu
A=base.B2i32(Y!=dD)
goto h
cF:n=j
s=k
goto e
cJ:n=bB
s=ad
goto e
cK:base.MemoryFill(m,s,int32(0),n)
goto cL
cA:dP=0
*_i32(a,uint32(g)+12)=dP
gZ=Fn18848(m,f,d,g+12,e)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
if gZ!=0{i=d
goto d
}
g1= *_i32(a,uint32(g)+8)
Fn17307(m,g1)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
Fn18829(m,f,9120799,334)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
K=dP
goto i
Y:hb= *_i32(a,uint32(b)+108)
if hb!=0{c=aL
goto b
}
Fn17928(m)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
Fn17929(m,9131175,586,8575114)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
he= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+60)=eS
*_i32(a,uint32(b)+56)=cd
*_i32(a,uint32(b)+52)=4
*_i32(a,uint32(b)+48)=he
Fn17930(m,6,147,8607694,b+48)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
c= -2
goto b
}
func Fn22162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var cr,c,b,aS,cs,ab,ct,e,ac,cu,ad,cv,ae,cw,af,cx int32
var ag,cy,ah,cz,ai,cA,aj,cB,ak,cC,al,cD,am,cE,an,cF int32
var ao,cG,ap,cH,aT,t,cI,f,aU,g,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,a7,a8,cJ,aq,a9,cK,cL,cM,cN,ar int32
var d,ba,cO,as,cP,cQ,u,i,v,w,bb,cR,x,cS,cT,bc int32
var cU,cV,cW,bd,cX,cY,cZ,be,c0,c1,c2,bf,c3,c4,c5,c6 int32
var at,c7,c8,au,av,aw,y,c9,da,db,dc,dd,de,df,dg,dh int32
var di,dj,ax,o,bg,dk,z,A,B,bh,dl,C,dm,dn,bi,do int32
var dp,dq,bj,dr,ds,dt,bk,du,dv,dw,bl,dx,dy,dz,dA,dB int32
var bm,dC,dD,dE,dF,dG,dH,dI,dJ,bn,dK,dL,dM,dN,dO,dP int32
var dQ,dR,p,k,q,bo,bp,ay,j,bq,dS,dT,dU,br,dV,dW int32
var dX,bs,dY,dZ,d0,bt,d1,d2,d3,az,bu,D,bv,bw,d4,d5 int32
var d6,bx,by,bz,bA,E,bB,bC,bD,F,G,bE,d7,H,d8,d9 int32
var bF,ea,eb,ec,bG,ed,ee,ef,bH,eg,eh,ei,aA,bI,r,bJ int32
var ej,ek,el,bK,bL,l,bM,bN,I,J,bO,em,K,en,eo,bP int32
var ep,eq,er,bQ,es,et,eu,bR,ev,ew,ex,aB,aC,L,aD,bS int32
var ey,ez,eA,aE,bT,bU,bV,N,bW,bX,bY,O,P,bZ,eB,Q int32
var eC,eD,b0,eE,eF,eG,b1,eH,eI,eJ,b2,eK,eL,eM,aF,aG int32
var R,aH,b3,eN,eO,eP,aI,b4,n,b5,b6,S,T,b7,eQ,U int32
var eR,eS,b8,eT,eU,eV,b9,eW,eX,eY,ca,eZ,e0,e1,aJ,aK int32
var V,aL,cb,e2,e3,e4,aM,cc,cd,ce,W,cf,cg,ch,X,Y int32
var ci,e5,Z,e6,e7,cj,e8,e9,fa,ck,fb,fc,fd,cl,fe,ff int32
var fg,aN,aO,aa,aP,cm,fh,fi,fj,aQ,cn,aR,fk,fl,fm,fn int32
var co,fo,fp,s int32
var fq,fr,fs,ft,fu,fv,fw,fx,h,cp,cq,fy,fz int64
cr=m.G0
c=cr-176
m.G0=c
b= *_i32(a,uint32(l0)+140)
aS=16
*_i32(a,uint32(c)+104)=aS
fq= *_i64(a,uint32(b)+68)
cs=int32(*_u8(a,uint32(b)+75))
ab=cs+1
*_u8(a,uint32(b)+75)=uint8(ab)
ct=int32(*_u8(a,uint32(b)+74))
e=8
ac=ct+int32(uint32(ab)>>(uint(e)%32))
*_u8(a,uint32(b)+74)=uint8(ac)
cu=int32(*_u8(a,uint32(b)+73))
ad=cu+int32(uint32(ac)>>(uint(e)%32))
*_u8(a,uint32(b)+73)=uint8(ad)
cv=int32(*_u8(a,uint32(b)+72))
ae=cv+int32(uint32(ad)>>(uint(e)%32))
*_u8(a,uint32(b)+72)=uint8(ae)
cw=int32(*_u8(a,uint32(b)+71))
af=cw+int32(uint32(ae)>>(uint(e)%32))
*_u8(a,uint32(b)+71)=uint8(af)
cx=int32(*_u8(a,uint32(b)+70))
ag=cx+int32(uint32(af)>>(uint(e)%32))
*_u8(a,uint32(b)+70)=uint8(ag)
cy=int32(*_u8(a,uint32(b)+69))
ah=cy+int32(uint32(ag)>>(uint(e)%32))
*_u8(a,uint32(b)+69)=uint8(ah)
fr= *_i64(a,uint32(b)+60)
*_i64(a,uint32(c)+48)=fr
*_i64(a,uint32(c)+56)=fq
cz=int32(*_u8(a,uint32(b)+68))
ai=cz+int32(uint32(ah)>>(uint(e)%32))
*_u8(a,uint32(b)+68)=uint8(ai)
cA=int32(*_u8(a,uint32(b)+67))
aj=cA+int32(uint32(ai)>>(uint(e)%32))
*_u8(a,uint32(b)+67)=uint8(aj)
cB=int32(*_u8(a,uint32(b)+66))
ak=cB+int32(uint32(aj)>>(uint(e)%32))
*_u8(a,uint32(b)+66)=uint8(ak)
cC=int32(*_u8(a,uint32(b)+65))
al=cC+int32(uint32(ak)>>(uint(e)%32))
*_u8(a,uint32(b)+65)=uint8(al)
cD=int32(*_u8(a,uint32(b)+64))
am=cD+int32(uint32(al)>>(uint(e)%32))
*_u8(a,uint32(b)+64)=uint8(am)
cE=int32(*_u8(a,uint32(b)+63))
an=cE+int32(uint32(am)>>(uint(e)%32))
*_u8(a,uint32(b)+63)=uint8(an)
cF=int32(*_u8(a,uint32(b)+62))
ao=cF+int32(uint32(an)>>(uint(e)%32))
*_u8(a,uint32(b)+62)=uint8(ao)
cG=int32(*_u8(a,uint32(b)+61))
ap=cG+int32(uint32(ao)>>(uint(e)%32))
*_u8(a,uint32(b)+61)=uint8(ap)
cH=int32(*_u8(a,uint32(b)+60))
aT=cH+int32(uint32(ap)>>(uint(e)%32))
*_u8(a,uint32(b)+60)=uint8(aT)
fs= *_i64(a,uint32(b)+68)
*_i64(a,uint32(c)+72)=fs
ft= *_i64(a,uint32(b)+60)
*_i64(a,uint32(c)+64)=ft
t=b+60
cI= *_i32(a,uint32(b)+20)
if cI!=aS{goto k
}
aq=32
l:a9=0
cK= *_i32(a,uint32(b))
cL=Fn18035(m,cK,c,c+104,c+48,aq)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
if cL==0{s=a9
goto e
}
cN= *_i32(a,uint32(c)+104)
if cN!=aq{s=a9
goto e
}
ar=b+28
d= *_i32(a,uint32(b)+20)
if d!=0{goto m
}
n:ba=c+d
fw= *_i64(a,uint32(ba)+8)
*_i64(a,uint32(t)+8)=fw
fx= *_i64(a,uint32(ba))
*_i64(a,uint32(t))=fx
cO= *_i32(a,uint32(b)+24)
if cO!=0{goto o
}
if l1==0{goto d
}
if l2==0{goto d
}
if uint32(l2)<uint32(d){goto p
}
l=d
q:if 32<uint32(l){goto d
}
if l==0{goto g
}
bM=l&3
bN=0
if 4<=uint32(l){goto r
}
aC=bN
s:L=aC+b+28
aD=l1+aC
bS=bM
t:ey=int32(*_u8(a,uint32(L)))
ez=int32(*_u8(a,uint32(aD)))
eA=ey^ez
*_u8(a,uint32(L))=uint8(eA)
aE=1
bT=bS-aE
if bT!=0{L=L+aE
aD=aD+aE
bS=bT
goto t
}
g:if uint32(l2)<=uint32(d){goto d
}
bU=16
bV=l2-d
if uint32(bU)<=uint32(bV){goto u
}
N=bV
v:bW=3
bX=N&bW
bY=0
if uint32(bW)<=uint32(N-1){goto w
}
aG=bY
x:R=aG+b+60
aH=l1+(aG+d)
b3=bX
y:eN=int32(*_u8(a,uint32(R)))
eO=int32(*_u8(a,uint32(aH)))
eP=eN^eO
*_u8(a,uint32(R))=uint8(eP)
aI=1
b4=b3-aI
if b4!=0{R=R+aI
aH=aH+aI
b3=b4
goto y
}
d:if l3==0{goto c
}
if l4==0{goto c
}
if uint32(l4)<uint32(d){goto z
}
n=d
A:if 32<uint32(n){goto c
}
if n==0{goto h
}
b5=n&3
b6=0
if 4<=uint32(n){goto B
}
aK=b6
C:V=aK+b+28
aL=l3+aK
cb=b5
D:e2=int32(*_u8(a,uint32(V)))
e3=int32(*_u8(a,uint32(aL)))
e4=e2^e3
*_u8(a,uint32(V))=uint8(e4)
aM=1
cc=cb-aM
if cc!=0{V=V+aM
aL=aL+aM
cb=cc
goto D
}
h:if uint32(l4)<=uint32(d){goto c
}
cd=16
ce=l4-d
if uint32(cd)<=uint32(ce){goto E
}
W=ce
F:cf=3
cg=W&cf
ch=0
if uint32(cf)<=uint32(W-1){goto G
}
aO=ch
H:aa=aO+b+60
aP=l3+(aO+d)
cm=cg
I:fh=int32(*_u8(a,uint32(aa)))
fi=int32(*_u8(a,uint32(aP)))
fj=fh^fi
*_u8(a,uint32(aa))=uint8(fj)
aQ=1
cn=cm-aQ
if cn!=0{aa=aa+aQ
aP=aP+aQ
cm=cn
goto I
}
c:aR=0
fk= *_i32(a,uint32(b))
fl=Fn18031(m,fk,aR,ar,aR,-1)
a=m.M
fm=m.ExcPending
if fm!=0{goto b
}
if fl==0{s=aR
goto e
}
fn= *_i32(a,uint32(b)+4)
co=0
fo=Fn18031(m,fn,co,ar,co,-1)
a=m.M
fp=m.ExcPending
if fp!=0{goto b
}
s=base.B2i32(fo!=0)
e:m.G0=c+176
return s
k:f=255
aU=ab&f+1
g=8
aV=ac&f+int32(uint32(aU)>>(uint(g)%32))
aW=ad&f+int32(uint32(aV)>>(uint(g)%32))
aX=ae&f+int32(uint32(aW)>>(uint(g)%32))
aY=af&f+int32(uint32(aX)>>(uint(g)%32))
aZ=ag&f+int32(uint32(aY)>>(uint(g)%32))
a0=ah&f+int32(uint32(aZ)>>(uint(g)%32))
a1=ai&f+int32(uint32(a0)>>(uint(g)%32))
a2=aj&f+int32(uint32(a1)>>(uint(g)%32))
*_u8(a,uint32(b)+67)=uint8(a2)
a3=ak&f+int32(uint32(a2)>>(uint(g)%32))
*_u8(a,uint32(b)+66)=uint8(a3)
a4=al&f+int32(uint32(a3)>>(uint(g)%32))
*_u8(a,uint32(b)+65)=uint8(a4)
a5=am&f+int32(uint32(a4)>>(uint(g)%32))
*_u8(a,uint32(b)+64)=uint8(a5)
a6=an&f+int32(uint32(a5)>>(uint(g)%32))
*_u8(a,uint32(b)+63)=uint8(a6)
a7=ao&f+int32(uint32(a6)>>(uint(g)%32))
*_u8(a,uint32(b)+62)=uint8(a7)
a8=ap&f+int32(uint32(a7)>>(uint(g)%32))
*_u8(a,uint32(b)+61)=uint8(a8)
cJ=aT+int32(uint32(a8)>>(uint(g)%32))
*_u8(a,uint32(b)+60)=uint8(cJ)
*_u8(a,uint32(b)+75)=uint8(aU)
*_u8(a,uint32(b)+74)=uint8(aV)
*_u8(a,uint32(b)+73)=uint8(aW)
*_u8(a,uint32(b)+72)=uint8(aX)
*_u8(a,uint32(b)+71)=uint8(aY)
*_u8(a,uint32(b)+70)=uint8(aZ)
*_u8(a,uint32(b)+69)=uint8(a0)
*_u8(a,uint32(b)+68)=uint8(a1)
fu= *_i64(a,uint32(t))
*_i64(a,uint32(c)+80)=fu
fv= *_i64(a,uint32(t)+8)
*_i64(a,uint32(c)+88)=fv
aq=48
goto l
b:return 0
m:base.MemoryCopy(m,ar,c,d)
goto n
o:if l3!=0{goto i
}
if l1!=0{goto i
}
if l5==0{goto f
}
i:as=16
*_i32(a,uint32(c)+108)=as
h=0
*_i64(a,uint32(b)+96)=h
*_i64(a,uint32(b)+104)=h
*_i64(a,uint32(b)+112)=h
*_i64(a,uint32(b)+120)=h
*_i64(a,uint32(b)+128)=h
*_i64(a,uint32(b)+136)=h
*_i64(a,uint32(c)+144)=h
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(c)+152)=h
*_i64(a,uint32(c)+136)=h
*_i64(a,uint32(c)+120)=h
*_i64(a,uint32(c)+112)=h
cP=2
*_u8(a,uint32(c)+147)=uint8(cP)
cQ=1
*_u8(a,uint32(c)+131)=uint8(cQ)
*_i32(a,uint32(c)+172)=as
if d==as{goto J
}
u=48
K:i=b+96
v=0
L:w=v+b
bb=w+96
cR=int32(*_u8(a,uint32(bb)))
x=c+112+v
cS=int32(*_u8(a,uint32(x)))
cT=cR^cS
*_u8(a,uint32(bb))=uint8(cT)
bc=w+97
cU=int32(*_u8(a,uint32(bc)))
cV=int32(*_u8(a,uint32(x+1)))
cW=cU^cV
*_u8(a,uint32(bc))=uint8(cW)
bd=w+98
cX=int32(*_u8(a,uint32(bd)))
cY=int32(*_u8(a,uint32(x+2)))
cZ=cX^cY
*_u8(a,uint32(bd))=uint8(cZ)
be=w+99
c0=int32(*_u8(a,uint32(be)))
c1=int32(*_u8(a,uint32(x+3)))
c2=c0^c1
*_u8(a,uint32(be))=uint8(c2)
bf=v+4
if u!=bf{v=bf
goto L
}
c3= *_i32(a,uint32(b)+8)
c4=Fn18035(m,c3,i,c+172,i,u)
a=m.M
c5=m.ExcPending
if c5!=0{goto b
}
if c4==0{goto a
}
c6= *_i32(a,uint32(c)+172)
if c6!=u{goto a
}
at=0
*_u8(a,uint32(b)+82)=uint8(at)
*_u16(a,uint32(b)+80)=uint16(at)
*_i32(a,uint32(b)+92)=8
c7=int32(*_u8(a,uint32(b)+20))
c8=c7+16
*_u8(a,uint32(b)+83)=uint8(c8)
if l5!=0{goto M
}
au=at
N:if l3!=0{goto O
}
av=0
P:if l1!=0{goto Q
}
aw=0
R:y=au+(av+aw)
*_u8(a,uint32(b)+79)=uint8(y)
c9=int32(uint32(y)>>8)
*_u8(a,uint32(b)+78)=uint8(c9)
da=int32(uint32(y)>>16)
*_u8(a,uint32(b)+77)=uint8(da)
db=int32(uint32(y)>>24)
*_u8(a,uint32(b)+76)=uint8(db)
dc=Fn22163(m,b,l1,aw)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
if dc==0{goto a
}
de=Fn22163(m,b,l5,au)
a=m.M
df=m.ExcPending
if df!=0{goto b
}
if de==0{goto a
}
dg=Fn22163(m,b,l3,av)
a=m.M
dh=m.ExcPending
if dh!=0{goto b
}
if dg==0{goto a
}
di=Fn22163(m,b,27912184,1)
a=m.M
dj=m.ExcPending
if dj!=0{goto b
}
if di==0{goto a
}
ax= *_i32(a,uint32(b)+92)
if ax!=0{goto S
}
T:dB= *_i32(a,uint32(b))
bm=0
dC=Fn18031(m,dB,bm,i,bm,-1)
a=m.M
dD=m.ExcPending
if dD!=0{goto b
}
if dC==0{goto a
}
dE= *_i32(a,uint32(b))
dF= *_i32(a,uint32(b)+20)
dG=Fn18035(m,dE,i,c+108,i+dF,16)
a=m.M
dH=m.ExcPending
if dH!=0{goto b
}
if dG==0{goto a
}
dI= *_i32(a,uint32(c)+108)
if dI!=16{goto a
}
dJ= *_i32(a,uint32(b))
bn=b+112
dK=Fn18035(m,dJ,bn,c+108,i,16)
a=m.M
dL=m.ExcPending
if dL!=0{goto b
}
if dK==0{goto a
}
dM= *_i32(a,uint32(c)+108)
if dM!=16{goto a
}
dN= *_i32(a,uint32(b)+20)
if dN==16{goto f
}
dO= *_i32(a,uint32(b))
dP=Fn18035(m,dO,b+128,c+108,bn,16)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto b
}
if dP==0{goto a
}
dR= *_i32(a,uint32(c)+108)
if dR==16{goto f
}
a:s=0
goto e
f:if l2==0{goto c
}
p= *_i32(a,uint32(l0)+132)
if p==0{goto c
}
k= *_i32(a,uint32(b)+20)
if uint32(p)<uint32(k){goto U
}
q=k
V:if 32<uint32(q){goto c
}
if k==0{goto j
}
bo=q&3
bp=0
if 4<=uint32(q){goto W
}
bu=bp
X:D=b+bu+96
bv=bo
Y:bw=D-68
d4=int32(*_u8(a,uint32(bw)))
d5=int32(*_u8(a,uint32(D)))
d6=d4^d5
*_u8(a,uint32(bw))=uint8(d6)
bx=1
by=bv-bx
if by!=0{D=D+bx
bv=by
goto Y
}
j:if uint32(p)<=uint32(k){goto c
}
bz=16
bA=p-k
if uint32(bz)<=uint32(bA){goto Z
}
E=bA
aa:bB=3
bC=E&bB
bD=0
if uint32(bB)<=uint32(E-1){goto ab
}
bI=bD
ac:r=bI+b+60
bJ=bC
ad:ej=int32(*_u8(a,uint32(r)))
ek=int32(*_u8(a,uint32(r+k+36)))
el=ej^ek
*_u8(a,uint32(r))=uint8(el)
bK=1
bL=bJ-bK
if bL!=0{r=r+bK
bJ=bL
goto ad
}
goto c
J:u=32
goto K
M:au=l6
goto N
O:av=l4
goto P
Q:aw=l2
goto R
S:o=b+76
bg=16-ax
if bg!=0{goto ae
}
af:cp= *_i64(a,uint32(o)+8)
*_i64(a,uint32(c)+120)=cp
cq= *_i64(a,uint32(o))
*_i64(a,uint32(c)+112)=cq
*_i64(a,uint32(c)+128)=cq
*_i64(a,uint32(c)+136)=cp
dk= *_i32(a,uint32(b)+20)
if dk!=16{goto ag
}
z=32
ah: *_i32(a,uint32(c)+172)=16
A=0
ai:B=A+b
bh=B+96
dl=int32(*_u8(a,uint32(bh)))
C=c+112+A
dm=int32(*_u8(a,uint32(C)))
dn=dl^dm
*_u8(a,uint32(bh))=uint8(dn)
bi=B+97
do=int32(*_u8(a,uint32(bi)))
dp=int32(*_u8(a,uint32(C+1)))
dq=do^dp
*_u8(a,uint32(bi))=uint8(dq)
bj=B+98
dr=int32(*_u8(a,uint32(bj)))
ds=int32(*_u8(a,uint32(C+2)))
dt=dr^ds
*_u8(a,uint32(bj))=uint8(dt)
bk=B+99
du=int32(*_u8(a,uint32(bk)))
dv=int32(*_u8(a,uint32(C+3)))
dw=du^dv
*_u8(a,uint32(bk))=uint8(dw)
bl=A+4
if z!=bl{A=bl
goto ai
}
dx= *_i32(a,uint32(b)+8)
dy=Fn18035(m,dx,i,c+172,i,z)
a=m.M
dz=m.ExcPending
if dz!=0{goto b
}
if dy==0{goto a
}
dA= *_i32(a,uint32(c)+172)
if dA!=z{goto a
}
goto T
ae:base.MemoryFill(m,o+ax,int32(0),bg)
goto af
ag:fy= *_i64(a,uint32(o)+8)
*_i64(a,uint32(c)+152)=fy
fz= *_i64(a,uint32(o))
*_i64(a,uint32(c)+144)=fz
z=48
goto ah
U:q=p
goto V
W:ay=bp
aj:j=b+ay
bq=j+28
dS=int32(*_u8(a,uint32(bq)))
dT=int32(*_u8(a,uint32(j+96)))
dU=dS^dT
*_u8(a,uint32(bq))=uint8(dU)
br=j+29
dV=int32(*_u8(a,uint32(br)))
dW=int32(*_u8(a,uint32(j+97)))
dX=dV^dW
*_u8(a,uint32(br))=uint8(dX)
bs=j+30
dY=int32(*_u8(a,uint32(bs)))
dZ=int32(*_u8(a,uint32(j+98)))
d0=dY^dZ
*_u8(a,uint32(bs))=uint8(d0)
bt=j+31
d1=int32(*_u8(a,uint32(bt)))
d2=int32(*_u8(a,uint32(j+99)))
d3=d1^d2
*_u8(a,uint32(bt))=uint8(d3)
az=ay+4
if q&60!=az{ay=az
goto aj
}
if bo==0{goto j
}
bu=az
goto X
Z:E=bz
goto aa
ab:F=bD
ak:G=F+b
bE=G+60
d7=int32(*_u8(a,uint32(bE)))
H=b+k+F
d8=int32(*_u8(a,uint32(H+96)))
d9=d7^d8
*_u8(a,uint32(bE))=uint8(d9)
bF=G+61
ea=int32(*_u8(a,uint32(bF)))
eb=int32(*_u8(a,uint32(H+97)))
ec=ea^eb
*_u8(a,uint32(bF))=uint8(ec)
bG=G+62
ed=int32(*_u8(a,uint32(bG)))
ee=int32(*_u8(a,uint32(H+98)))
ef=ed^ee
*_u8(a,uint32(bG))=uint8(ef)
bH=G+63
eg=int32(*_u8(a,uint32(bH)))
eh=int32(*_u8(a,uint32(H+99)))
ei=eg^eh
*_u8(a,uint32(bH))=uint8(ei)
aA=F+4
if E&28!=aA{F=aA
goto ak
}
if bC==0{goto c
}
bI=aA
goto ac
p:l=l2
goto q
r:I=bN
al:J=I+b
bO=J+28
em=int32(*_u8(a,uint32(bO)))
K=l1+I
en=int32(*_u8(a,uint32(K)))
eo=em^en
*_u8(a,uint32(bO))=uint8(eo)
bP=J+29
ep=int32(*_u8(a,uint32(bP)))
eq=int32(*_u8(a,uint32(K+1)))
er=ep^eq
*_u8(a,uint32(bP))=uint8(er)
bQ=J+30
es=int32(*_u8(a,uint32(bQ)))
et=int32(*_u8(a,uint32(K+2)))
eu=es^et
*_u8(a,uint32(bQ))=uint8(eu)
bR=J+31
ev=int32(*_u8(a,uint32(bR)))
ew=int32(*_u8(a,uint32(K+3)))
ex=ev^ew
*_u8(a,uint32(bR))=uint8(ex)
aB=I+4
if l&60!=aB{I=aB
goto al
}
if bM==0{goto g
}
aC=aB
goto s
u:N=bU
goto v
w:O=bY
am:P=O+b
bZ=P+60
eB=int32(*_u8(a,uint32(bZ)))
Q=O+(l1+d)
eC=int32(*_u8(a,uint32(Q)))
eD=eB^eC
*_u8(a,uint32(bZ))=uint8(eD)
b0=P+61
eE=int32(*_u8(a,uint32(b0)))
eF=int32(*_u8(a,uint32(Q+1)))
eG=eE^eF
*_u8(a,uint32(b0))=uint8(eG)
b1=P+62
eH=int32(*_u8(a,uint32(b1)))
eI=int32(*_u8(a,uint32(Q+2)))
eJ=eH^eI
*_u8(a,uint32(b1))=uint8(eJ)
b2=P+63
eK=int32(*_u8(a,uint32(b2)))
eL=int32(*_u8(a,uint32(Q+3)))
eM=eK^eL
*_u8(a,uint32(b2))=uint8(eM)
aF=O+4
if N&28!=aF{O=aF
goto am
}
if bX==0{goto d
}
aG=aF
goto x
z:n=l4
goto A
B:S=b6
an:T=S+b
b7=T+28
eQ=int32(*_u8(a,uint32(b7)))
U=l3+S
eR=int32(*_u8(a,uint32(U)))
eS=eQ^eR
*_u8(a,uint32(b7))=uint8(eS)
b8=T+29
eT=int32(*_u8(a,uint32(b8)))
eU=int32(*_u8(a,uint32(U+1)))
eV=eT^eU
*_u8(a,uint32(b8))=uint8(eV)
b9=T+30
eW=int32(*_u8(a,uint32(b9)))
eX=int32(*_u8(a,uint32(U+2)))
eY=eW^eX
*_u8(a,uint32(b9))=uint8(eY)
ca=T+31
eZ=int32(*_u8(a,uint32(ca)))
e0=int32(*_u8(a,uint32(U+3)))
e1=eZ^e0
*_u8(a,uint32(ca))=uint8(e1)
aJ=S+4
if n&60!=aJ{S=aJ
goto an
}
if b5==0{goto h
}
aK=aJ
goto C
E:W=cd
goto F
G:X=ch
ao:Y=X+b
ci=Y+60
e5=int32(*_u8(a,uint32(ci)))
Z=X+(l3+d)
e6=int32(*_u8(a,uint32(Z)))
e7=e5^e6
*_u8(a,uint32(ci))=uint8(e7)
cj=Y+61
e8=int32(*_u8(a,uint32(cj)))
e9=int32(*_u8(a,uint32(Z+1)))
fa=e8^e9
*_u8(a,uint32(cj))=uint8(fa)
ck=Y+62
fb=int32(*_u8(a,uint32(ck)))
fc=int32(*_u8(a,uint32(Z+2)))
fd=fb^fc
*_u8(a,uint32(ck))=uint8(fd)
cl=Y+63
fe=int32(*_u8(a,uint32(cl)))
ff=int32(*_u8(a,uint32(Z+3)))
fg=fe^ff
*_u8(a,uint32(cl))=uint8(fg)
aN=X+4
if W&28!=aN{X=aN
goto ao
}
if cg==0{goto c
}
aO=aN
goto H
}
func Fn23444(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,o,d,g,cL,a3,cM,a4,a5,ac,a6,a7,cN,a8,a9,t int32
var cO,cP,c,cQ,P,ba,cR,cS,bb,cT,cU,cV,cW,cX,bc,bd int32
var Q,cY,ad,ae,af,be,cZ,c0,bf,bg,c1,c2,c3,c4,c5,c6 int32
var bh,c7,bi,c8,bj,bk,bl,bm,c9,ag,bn,bo,bp,bq,da,db int32
var R,ah,br,bs,bt,ai,bu,bv,aj,bw,dc,dd,bx,by,bz,bA int32
var bB,bC,bD,S,de,df,ak,al,am,bE,dg,dh,bF,bG,an,di int32
var dj,bH,bI,bJ,T,ao,D,E,dk,dl,dm,dn,do,bK,bL,ap int32
var bM,bN,dp,l,aq,ar,bO,dq,dr,ds,dt,du,dv,as,dw,bP int32
var bQ,dx,U,h,at,bR,bS,bT,au,bU,av,dy,dz,aw,bV,bW int32
var dA,dB,dC,dD,dE,bX,dF,b,dG,dH,dI,bY,p,bZ,ax,dJ int32
var dK,dL,dM,dN,dO,V,dP,dQ,F,dR,dS,dT,dU,dV,ay,dW int32
var dX,i,dY,dZ,d0,d1,d2,d3,b0,d4,d5,d6,b1,b2,G,d7 int32
var d8,d9,ea,eb,b3,az,ec,ed,ee,ef,H,b4,b5,b6,b7,b8 int32
var eg,b9,eh,ei,aA,ca,ej,ek,cb,cc,W,el,cd,I,ce,aB int32
var aC,em,en,eo,u,q,w,aD,aE,J,aF,v,ep,x,cf,cg int32
var eq,er,es,et,eu,ev,ch,aG,aH,ci,ew,ex,ey,cj,ck,cl int32
var ez,K,eA,X,k,eB,eC,cm,aI,cn,eD,eE,eF,eG,Y,aJ int32
var eH,eI,eJ,co,eK,Z,cp,eL,eM,eN,cq,eO,eP,eQ,eR,eS int32
var eT,L,cr,eU,eV,eW,cs,eX,aK,eY,ct,eZ,e0,e1,e2,e3 int32
var cu,e4,e5,cv,e6,cw,e7,e8,e9,fa,fb,cx,fc,fd,aL,aM int32
var aN,aO,aP,aQ,aR,aS,cy,fe,aa,cz,aT,aU,aV,aW,cA,ab int32
var ff,cB,aX,fg,cC,aY,fh,fi,fj,fk,fl,fm,fn,fo,cD,fp int32
var fq,fr,fs,ft,fu,aZ,cE,cF,cG,cH,cI,fv,fw,a0,N,fx int32
var fy,fz,fA,fB,fC,cJ,fD,fE,fF,fG,fH,cK,O,fI,fJ,fK int32
var fL,fM,y,z,A,B,C,r,n,e,s,f,fN,fO,fP,fQ int32
var fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5 int32
var f6,a1,a2 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dJ,dW,d5,ea,ed,ej,es,eu,eI,eO,eQ,eS,eV,eZ,e4,e8
_,_,_,_,_,_=fa,fj,fn,fx,f0,f2
j=0
o=m.G0
d=o+ -64
m.G0=d
*_i32(a,uint32(d)+60)=j
*_i32(a,uint32(d)+56)=j
g= *_i32(a,uint32(l0))
cL= *_i32(a,uint32(l0)+40)
if cL!=0{r=l1
n=l2
e=j
s=d
f=g
goto b
}
a3=l1+52
cM=int32(*_u8(a,uint32(l1)+23))
if cM&1!=0{goto G
}
a9=a3
H:t=0
cO= *_i32(a,uint32(l1)+8)
cP= *_i32(a,uint32(a9))
c=Fn23040(m,l0,t,cO,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
P= *_i32(a,uint32(l1)+16)
if P==0{goto m
}
ba= *_i32(a,uint32(l0))
cR= *_i32(a,uint32(ba)+528)
if cR==0{goto I
}
J:Fn22849(m,ba,P)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
m: *_i32(a,uint32(l1)+16)=c
cU=int32(*_u16(a,uint32(l1)+21))
cV=cU|1024
*_u16(a,uint32(l1)+21)=uint16(cV)
if c==0{r=l1
n=l2
e=t
s=d
f=g
goto b
}
cW= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=cW+1
cX=int32(*_u8(a,uint32(l1)+21))
if cX&2==0{goto n
}
bc= *_i32(a,uint32(l1)+40)
bd= *_i32(a,uint32(c)+8)
if bd!=0{goto K
}
L: *_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d))=bc
Fn22913(m,l0,8621073,d)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=int32(*_u16(a,uint32(l0)+27))
c3=c2|256
*_u16(a,uint32(l0)+27)=uint16(c3)
r=l1
n=l2
e=t
s=d
f=g
b:Fn23321(m,f,r)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if n!=0{goto M
}
N:if e==0{goto c
}
fP= *_i32(a,uint32(f)+356)
if uint32(fP)<=uint32(e){goto o
}
fQ= *_i32(a,uint32(f)+348)
if uint32(fQ)<=uint32(e){goto O
}
fS= *_i32(a,uint32(f)+352)
if uint32(e)<uint32(fS){goto o
}
fT= *_i32(a,uint32(f)+336)
*_i32(a,uint32(e))=fT
*_i32(a,uint32(f)+336)=e
c:m.G0=s- -64
return
G:a4= *_i32(a,uint32(g)+16)
a5= *_i32(a,uint32(a3))
if a5==0{goto P
}
ac=a4+12
a6= -1
Q:a7=a6+1
cN= *_i32(a,uint32(ac))
if cN!=a5{ac=ac+16
a6=a7
goto Q
}
a8=a7
R:a9=a4+a8<<4
goto H
P:a8= -32768
goto R
a:return
I:cS= *_i32(a,uint32(P)+24)
bb=cS-1
*_i32(a,uint32(P)+24)=bb
if bb!=0{goto m
}
goto J
n:c4= *_i32(a,uint32(c)+56)
if c4==0{goto S
}
T:bi=1
c8=int32(*_u8(a,uint32(l0)+27))
if c8&bi==0{goto U
}
p:bj=int32(*_u8(a,uint32(c)+43))
bo=bj
bp=c+43
bq=base.B2i32(bj==2)
V:da= *_i32(a,uint32(l0))
f6= *_i64(a,uint32(da)+32)
if f6&16384==0{goto h
}
db=int32(*_u8(a,uint32(c)+43))
if db!=0{goto h
}
R= *_i32(a,uint32(c)+60)
ah= *_i32(a,uint32(c))
br=int32(*_u8(a,uint32(ah)))
if br==0{goto W
}
bs=br
bt=0
ai=ah+1
X:bu=(bt+bs&223)* -1640531535
bv=int32(*_u8(a,uint32(ai)))
if bv!=0{bs=bv
bt=bu
ai=ai+1
goto X
}
aj=bu
Y:bw= *_i32(a,uint32(R)+68)
if bw!=0{goto Z
}
by=R+60
bz=R- -64
aa:bA=28167332
bB= *_i32(a,uint32(by))
if bB==0{an=bA
goto i
}
bC=bz
bD=bB
ab:S= *_i32(a,uint32(bC))
de= *_i32(a,uint32(S)+16)
if aj!=de{goto q
}
df= *_i32(a,uint32(S)+12)
ak=df
al=ah
ac:am=int32(*_u8(a,uint32(ak)))
bE=int32(*_u8(a,uint32(al)))
if am==bE{goto ad
}
dg=int32(*_u8(a,uint32(am)+uint32(_consts[24])))
dh=int32(*_u8(a,uint32(bE)+uint32(_consts[24])))
if dg!=dh{goto q
}
ae:bF=1
ak=ak+bF
al=al+bF
goto ac
K:Q=bd
af:cY= *_i32(a,uint32(Q))
ad=cY
ae=bc
ag:af=int32(*_u8(a,uint32(ad)))
be=int32(*_u8(a,uint32(ae)))
if af==be{goto ah
}
cZ=int32(*_u8(a,uint32(af)+uint32(_consts[24])))
c0=int32(*_u8(a,uint32(be)+uint32(_consts[24])))
if cZ!=c0{goto ai
}
aj:bf=1
ad=ad+bf
ae=ae+bf
goto ag
ai:bg= *_i32(a,uint32(Q)+20)
if bg!=0{Q=bg
goto af
}
goto L
ah:if af!=0{goto aj
}
*_i32(a,uint32(l1)+44)=Q
goto n
r:if bJ!=1{goto ak
}
al:dl=Fn23511(m,l0,c)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl!=0{r=l1
n=l2
e=t
s=d
f=g
goto b
}
am:dn=Fn23576(m,l0,c,ao)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn!=0{r=l1
n=l2
e=t
s=d
f=g
goto b
}
bK= *_i32(a,uint32(g)+16)
bL= *_i32(a,uint32(c)+60)
if bL==0{goto an
}
ap=bK+12
bM= -1
ao:bN=bM+1
dp= *_i32(a,uint32(ap))
if dp!=bL{ap=ap+16
bM=bN
goto ao
}
l=bN
ap:aq=0
ar= *_i32(a,uint32(l0))
bO= *_i32(a,uint32(ar)+364)
if bO==aq{U=j
goto d
}
dq=int32(*_u8(a,uint32(ar)+181))
if dq!=0{U=j
goto d
}
dr=int32(*_u8(a,uint32(l0)+220))
if dr!=0{U=j
goto d
}
ds= *_i32(a,uint32(ar)+368)
dt= *_i32(a,uint32(c))
du= *_i32(a,uint32(bK+l<<4))
dv= *_i32(a,uint32(l0)+260)
as=m.T0[bO].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,ds,9,dt,0,du,dv)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if as==1{goto aq
}
if as&-3==0{U=as
goto d
}
bP=1
bQ=8720278
ar:Fn22913(m,l0,bQ,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(l0)+12)=bP
r=l1
n=l2
e=t
s=d
f=g
goto b
U:bk=c+43
bl=0
bm=Fn23574(m,l0,c,129,bl,bl)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
ag=int32(*_u8(a,uint32(c)+43))
bn=base.B2i32(ag==2)
if bm!=0{bJ=ag
T=bi
ao=bm
D=bk
E=bn
goto r
}
bo=ag
bp=bk
bq=bn
goto V
S:c5= *_i32(a,uint32(l0))
c6= *_i32(a,uint32(c5)+16)
bh= *_i32(a,uint32(c6)+28)
if bh==0{goto p
}
c7= *_i32(a,uint32(bh)+48)
if c7==0{goto p
}
goto T
s:bJ=bo
T=base.B2i32(bI!=0)
ao=0
D=bp
E=bq
goto r
t:bI=bH
goto s
h:bH=0
goto t
as:if dj!=0{bH=1
goto t
}
goto h
W:aj=0
goto Y
Z:dc= *_i32(a,uint32(R)+56)
dd=base.I32_rem_u_s(aj,dc)
bx=bw+dd<<3
by=bx
bz=bx+4
goto aa
i:di= *_i32(a,uint32(an)+8)
if di!=0{goto at
}
dj= *_i32(a,uint32(c)+48)
goto as
au:an=bA
goto i
q:bG=bD-1
if bG!=0{bC=S
bD=bG
goto ab
}
goto au
ad:if am!=0{goto ae
}
an=S
goto i
at:bI=1
goto s
ak:dk=int32(*_i16(a,uint32(c)+34))
if 0<dk{goto am
}
goto al
an:l= -32768
goto ap
d:h= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+24)=h
at=h+1
*_i32(a,uint32(l0)+44)=at
bR= *_i32(a,uint32(c)+8)
if bR!=0{goto av
}
av=aq
aw:if E!=0{goto ax
}
aw=0
bV=j
ay:bW= *_i32(a,uint32(l0)+8)
if bW!=0{b=bW
goto u
}
dA= *_i32(a,uint32(l0)+120)
if dA!=0{goto v
}
dB= *_i32(a,uint32(l0))
dC=int32(*_u8(a,uint32(dB)+80))
if dC&8!=0{goto v
}
dD=int32(*_u16(a,uint32(l0)+27))
dE=dD|128
*_u16(a,uint32(l0)+27)=uint16(dE)
v:bX=Fn23043(m,l0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if bX!=0{b=bX
goto u
}
y=l1
z=l2
A=t
B=d
C=g
e:if aw==0{r=y
n=z
e=A
s=B
f=C
goto b
}
*_i32(a,uint32(aw)+260)=bV
r=y
n=z
e=A
s=B
f=C
goto b
aq:bP=23
bQ=9021922
goto ar
av:bS=aq
bT=bR
az:au=bS+1
bU= *_i32(a,uint32(bT)+20)
if bU!=0{bS=au
bT=bU
goto az
}
*_i32(a,uint32(l0)+44)=au+at
av=au
goto aw
ax:dy= *_i32(a,uint32(l0)+260)
dz= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+260)=dz
aw=l0
bV=dy
goto ay
u:dG=int32(*_u8(a,uint32(l0)+18))
if dG==0{goto aA
}
aB:bY= *_i32(a,uint32(l0)+120)
if bY!=0{goto aC
}
p=l0
aD:bZ= *_i32(a,uint32(p)+92)
ax=int32(1)<<(uint(l)%32)
if bZ&ax!=0{goto w
}
*_i32(a,uint32(p)+92)=int32(int64(ax)|int64(bZ))
if l!=1{goto w
}
dJ=Fn22931(m,p)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
w:dL= *_i32(a,uint32(p)+88)
*_i32(a,uint32(p)+88)=int32(int64(dL)|int64(ax))
dM=int32(*_u8(a,uint32(p)+20))
dN=dM|T
*_u8(a,uint32(p)+20)=uint8(dN)
if E!=0{goto aE
}
aF:V=0
*_i32(a,uint32(d)+52)=V
a1=0
*_i64(a,uint32(d)+44)=a1
*_i64(a,uint32(d)+36)=a1
*_i64(a,uint32(d)+28)=a1
*_i32(a,uint32(d)+24)=l1
*_i32(a,uint32(d)+20)=l0
dP=Fn23490(m,o+-44,l2)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP!=0{y=l1
z=l2
A=V
B=d
C=g
goto e
}
F=0
dR=int32(*_u8(a,uint32(g)+36))
if dR&1==F{i=F
goto f
}
dS=int32(*_u8(a,uint32(l0)+18))
if dS!=0{i=F
goto f
}
dT= *_i32(a,uint32(l0)+124)
if dT!=0{i=F
goto f
}
dU=int32(*_u8(a,uint32(l0)+27))
if dU&8!=0{i=F
goto f
}
dV= *_i32(a,uint32(l0)+48)
ay=dV+1
*_i32(a,uint32(l0)+48)=ay
dW=Fn23355(m,b,73,0,ay)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
i=ay
f:if(base.B2i32(l2|U!=0)|T)&1!=0{goto x
}
dY=int32(*_u8(a,uint32(D)))
if dY==1{goto x
}
dZ= *_i32(a,uint32(c)+20)
d0= *_i32(a,uint32(c))
Fn23558(m,l0,l,dZ,1,d0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2=int32(*_u8(a,uint32(c)+28))
if d2&128==0{goto aG
}
aH:b1= *_i32(a,uint32(c)+8)
if b1==0{goto aI
}
if i!=0{goto aJ
}
b2= -1
aK:G=b1
aL:d7=int32(*_u16(a,uint32(G)+55))
if d7&3!=2{goto y
}
d8=int32(*_u8(a,uint32(c)+28))
if d8&128==0{goto y
}
d9= *_i32(a,uint32(G)+44)
ea=Fn23356(m,b,147,d9,l,b2)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
z:b5= *_i32(a,uint32(G)+20)
if b5!=0{G=b5
goto aL
}
O=0
g:fI=int32(*_u8(a,uint32(l0)+18))
if fI!=0{goto j
}
fJ= *_i32(a,uint32(l0)+124)
if fJ!=0{goto j
}
fK= *_i32(a,uint32(l0)+116)
if fK==0{goto j
}
Fn23584(m,l0)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
j:if i!=0{goto aM
}
aN:y=l1
z=l2
A=O
B=d
C=g
goto e
aA:dH=int32(*_u16(a,uint32(b)+152))
dI=dH|16
*_u16(a,uint32(b)+152)=uint16(dI)
goto aB
aC:p=bY
goto aD
aE:Fn23577(m,l0,c,l2,h)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*_i32(a,uint32(d)+60)=h
*_i32(a,uint32(d)+56)=h
goto aF
x:b6=1
b7=20
if T&b6!=0{goto aO
}
b8=28
aP:eg=int32(*_u8(a,uint32(d)+44))
if int32(uint32(eg&64)>>6)!=0{goto aQ
}
b9=b8
aR:eh=int32(*_u8(a,uint32(c)+28))
if eh&128==0{goto aS
}
cb=0
cc= *_i32(a,uint32(c)+8)
if cc==cb{I=cb
goto A
}
W=cc
aT:el=int32(*_u16(a,uint32(W)+55))
if el&3==2{I=W
goto A
}
cd= *_i32(a,uint32(W)+20)
if cd!=0{W=cd
goto aT
}
I=0
A:ce= *_i32(a,uint32(l0)+48)
aB=int32(*_i16(a,uint32(I)+50))
*_i32(a,uint32(l0)+48)=ce+aB
aC= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=aC+1
em=Fn23355(m,b,120,aC,aB)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
Fn23578(m,l0,I)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
u=I
q=aB
w=aC
aD=j
aE=em
J=ce+1
aU:aF=0
v=Fn23540(m,l0,l1,l2,aF,aF,aF,b9,at)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if v==0{y=l1
z=l2
A=V
B=d
C=g
goto e
}
a2= *_i64(a,uint32(v)+20)
x=int32(*_u8(a,uint32(v)+46))
if x!=1{goto aV
}
aW:er=int32(*_u8(a,uint32(v)+48))
if er&1!=0{goto aX
}
aY:if i!=0{goto aZ
}
a0:ch=base.I32_wrap_i64(int64(uint64(a2)>>32))
if u!=0{goto a1
}
cl=1
ez= *_i32(a,uint32(l0)+48)
K=ez+cl
*_i32(a,uint32(l0)+48)=K
Fn23579(m,b,c,h,-1,K)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if x==0{goto a2
}
X=K
a3:k=Fn22872(m,g,base.I64_extend_i32_u(av+2))
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if k==0{goto a4
}
cm=base.I32_wrap_i64(a2)
aI=av+1
if aI!=0{goto a5
}
a6:cn=0
*_u8(a,uint32(aI+k))=uint8(cn)
if cn<=cm{goto a7
}
a8:if 0<=a2{goto a9
}
ba:if aE!=0{goto bb
}
bc:eG= *_i32(a,uint32(l0)+64)
Y=eG-1
*_i32(a,uint32(l0)+64)=Y
if E!=0{goto k
}
if x!=2{goto bd
}
aJ=Fn23486(m,b,15)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
eI=Fn23580(m,l0,c,116,8,h,k,o+-4,o+-8)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
co= *_i32(a,uint32(b)+108)
if aJ!=co-1{goto be
}
*_i32(a,uint32(b)+108)=aJ
k:cv=0
e6=int32(*_u8(a,uint32(D)))
if e6==1{goto bf
}
cw= *_i32(a,uint32(d)+60)
e7=int32(*_u8(a,uint32(k+(cw-h))))
if e7==0{goto bg
}
e8=Fn23056(m,b,28,cw,Y,X,q)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
bg:aO=k
aP=X
aQ=0
aR=cv
aS=Y
cy=q
bh:fe=int32(*_u8(a,uint32(D)))
if fe!=1{goto bi
}
aa=aO
cz=aP
aT=aQ
aU=aR
aV=aS
bj:aW=0
cA= *_i32(a,uint32(c)+52)
if cA==aW{aX=aW
goto B
}
ab=cA
bk:ff= *_i32(a,uint32(ab))
if g==ff{goto bl
}
cB= *_i32(a,uint32(ab)+24)
if cB!=0{ab=cB
goto bk
}
aX=aW
B:Fn23582(m,l0,c)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
cC= *_i32(a,uint32(l0)+120)
if cC!=0{goto bm
}
aY=l0
bn:fh=int32(*_u16(a,uint32(aY)+27))
fi=fh|2
*_u16(a,uint32(aY)+27)=uint16(fi)
if x!=1{goto C
}
fj=Fn23487(m,b,124,h)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
fl= *_i32(a,uint32(l0)+120)
if fl!=0{goto C
}
fm=0
*_u8(a,uint32(l0)+20)=uint8(fm)
C:fn=Fn23478(m,b,7,0,1,cz,aX,-12)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
cD= *_i32(a,uint32(b)+108)
if cD<=0{aZ=aa
cE=aT
cF=aU
cG=aV
goto D
}
fp= *_i32(a,uint32(b)+104)
fq=2
*_u16(a,uint32(fp+cD*20-18))=uint16(fq)
if aT==0{cH=aa
cI=aV
goto E
}
a0=aa
N=aU
bo:if u!=0{goto bp
}
Fn23495(m,b,N)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
fE= *_i32(a,uint32(b)+108)
fF= *_i32(a,uint32(b))
fG=int32(*_u8(a,uint32(fF)+87))
if fG!=0{goto bq
}
fH= *_i32(a,uint32(b)+104)
cK=fH+N*20
br: *_i32(a,uint32(cK)+8)=fE
O=a0
goto g
aG:d3= *_i32(a,uint32(c)+20)
if i!=0{goto bs
}
b0= -1
bt:d4= *_i32(a,uint32(c))
d5=Fn23478(m,b,147,d3,l,b0,d4,-1)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto aH
bs:b0=i
goto bt
aI:O=0
goto g
aJ:b2=i
goto aK
y:b3= *_i32(a,uint32(G)+44)
az= *_i32(a,uint32(b)+108)
ec= *_i32(a,uint32(b)+112)
if!(ec<=az){*_i32(a,uint32(b)+108)=az+1
ef= *_i32(a,uint32(b)+104)
H=ef+az*20
b4=0
*_i32(a,uint32(H)+16)=b4
*_i32(a,uint32(H)+12)=b4
*_i32(a,uint32(H)+8)=l
*_i32(a,uint32(H)+4)=b3
*_i32(a,uint32(H))=147
goto z
}
ed=Fn23055(m,b,147,b3,l,0)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto z
aO:b8=b7
goto aP
aQ:b9=b7
goto aR
aS:ei= *_i32(a,uint32(l0)+48)
aA=ei+1
*_i32(a,uint32(l0)+48)=aA
ca=0
ej=Fn23355(m,b,77,ca,aA)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
u=ca
q=b6
w=j
aD=aA
aE=j
J=0
goto aU
aV:cf= *_i32(a,uint32(l0)+120)
if cf!=0{goto bu
}
cg=l0
bv:eq=1
*_u8(a,uint32(cg)+20)=uint8(eq)
goto aW
bu:cg=cf
goto bv
aX:es=Fn23487(m,b,145,h)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto aY
aZ:eu=Fn23355(m,b,88,i,1)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto a0
E:Fn23542(m,b,cI)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
Fn23551(m,v)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
O=cH
goto g
D:if cE!=0{a0=aZ
N=cF
goto bo
}
cH=aZ
cI=cG
goto E
bi:fr= *_i32(a,uint32(d)+60)
fs= *_i32(a,uint32(d)+56)
ft=int32(*_u8(a,uint32(l0)+18))
Fn23583(m,l0,c,ao,fr,fs,aP,cy,base.B2i32(ft==0),11,x,ch)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
aZ=aO
cE=aQ
cF=aR
cG=aS
goto D
l:aO=aL
aP=L
aQ=aM
aR=aN
aS=0
cy=cr
goto bh
bw:cx=0
fc=Fn23356(m,b,48,aD,cx,L)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
aL=cx
aM=1
aN=fc
goto l
bx:fa=Fn23355(m,b,136,w,L)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
aL=0
aM=aK
aN=cs
goto l
bd:e4=Fn23580(m,l0,c,116,8,h,k,o+-4,o+-8)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto k
be:e1= *_i32(a,uint32(b))
e2=int32(*_u8(a,uint32(e1)+87))
if e2!=0{goto by
}
e3= *_i32(a,uint32(b)+104)
cu=e3+aJ*20
bz: *_i32(a,uint32(cu)+8)=co
goto k
F:Fn23551(m,v)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if E==0{goto bA
}
bB:if u==0{goto bw
}
cs=Fn23487(m,b,36,w)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
aK=1
eY=int32(*_u8(a,uint32(D)))
if eY!=aK{goto bx
}
ct=0
eZ=Fn23356(m,b,96,w,ct,L)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
aL=ct
aM=aK
aN=cs
goto l
a2:eS=Fn23355(m,b,158,aD,K)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
L=K
cr=cl
goto F
bC:eK= *_i32(a,uint32(l0)+48)
Z=eK+1
*_i32(a,uint32(l0)+48)=Z
cp= *_i32(a,uint32(u)+16)
if cp!=0{goto bD
}
eL= *_i32(a,uint32(l0))
eM=Fn23581(m,eL,u)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
cq=eM
bE:eO=Fn23478(m,b,99,J,q,Z,cq,q)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ=Fn23056(m,b,140,w,Z,J,q)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
L=Z
cr=0
goto F
a1:if 0<q{goto bF
}
bG:if x==0{goto bC
}
X=J
goto a3
bF:aG=0
aH=J
ci=q
bH:ew= *_i32(a,uint32(u)+4)
ex=int32(*_i16(a,uint32(ew+aG)))
Fn23579(m,b,c,h,ex,aH)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
cj=1
ck=ci-cj
if ck!=0{aG=aG+2
aH=aH+cj
ci=ck
goto bH
}
goto bG
a4:Fn23551(m,v)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
y=l1
z=l2
A=V
B=d
C=g
goto e
a5:base.MemoryFill(m,k,int32(1),aI)
goto a6
a7:eD=0
*_u8(a,uint32(k+(cm-h)))=uint8(eD)
goto a8
a9:eE=0
*_u8(a,uint32(k+(ch-h)))=uint8(eE)
goto ba
bb:Fn23541(m,b,aE)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
goto bc
bD:cq=cp
goto bE
bA:eV=Fn23580(m,l0,c,116,8,h,0,o+-4,o+-8)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto bB
by:cu=28167352
goto bz
bf:aa=k
cz=X
aT=0
aU=cv
aV=Y
goto bj
bl:aX=ab
goto B
bm:aY=cC
goto bn
bp:fx=Fn23355(m,b,40,w,N+1)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
fz= *_i32(a,uint32(b)+108)
fA= *_i32(a,uint32(b))
fB=int32(*_u8(a,uint32(fA)+87))
if fB!=0{goto bI
}
fC= *_i32(a,uint32(b)+104)
cJ=fC+N*20
bJ: *_i32(a,uint32(cJ)+8)=fz
O=a0
goto g
bI:cJ=28167352
goto bJ
bq:cK=28167352
goto br
aM:Fn23585(m,b,i,9036160)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
goto aN
M:Fn22853(m,f,n)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
goto N
o:fU= *_i32(a,uint32(f)+528)
if fU!=0{goto bK
}
fW= *(*int32)(unsafe.Add(a,_consts[25]))
if fW!=0{goto bL
}
bM:f4= *(*int32)(unsafe.Add(a,_consts[26]))
m.T0[f4].(func(*base.Module,int32))(m,e)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
goto c
O:fR= *_i32(a,uint32(f)+344)
*_i32(a,uint32(e))=fR
*_i32(a,uint32(f)+344)=e
goto c
bK:Fn22852(m,f,e)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
goto c
bL:fX= *(*int32)(unsafe.Add(a,_consts[27]))
fY=m.T0[fX].(func(*base.Module,int32)int32)(m,e)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
f0=28166848
f1= *(*int32)(unsafe.Add(a,_consts[28]))
*(*int32)(unsafe.Add(a,_consts[28]))=f1-fY
f2=28166884
f3= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=f3-1
goto bM
}
func Fn23738(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var x,C,y,D,aZ,o,c,aa,E,a0,F,a1,ab,ac,G,a2 int64
var g,ad,b,H,ae,af,I,a3,h,ag,p,ah,ai,J,a4,i int64
var aj,K,L,a5,j,N int64
var a6,a7,a8,a9,ak,ba,al,O,am,bb,an,q,ao,bc,ap,bd int32
var aq,P,ar,be,as,r,at,bf,au,bg,av,Q,aw,bh,ax,ay int32
var bi,z,az,R,k,s,aA,bj,aB,bk,aC,S,aD,bl,aE,bm int32
var d,aF,bn,bo,T,A,aG,U,l,t,aH,bp,aI,bq,aJ,V int32
var aK,br,aL,bs,e,aM,bt,u,B,aN,W,n,v,aO,bu,aP int32
var bv,aQ,X,aR,bw,aS,bx,f,aT,by,Y,w,aU,bz,aV,bA int32
var aW,Z,aX,bB,aY,bC int32
x=0
a6=m.G0
a7=m.G4
if a6-a7<65536{goto s
}
a8=m.G0
m.G0=a8-32
a9=int32(*_u8(a,uint32(l1)))
if a9!=179{goto g
}
ak= *_i32(a,uint32(l1)+28)
ba= *_i32(a,uint32(l0)+8)
if ak==ba{y=1
goto h
}
al= *_i32(a,uint32(l0)+4)
if al<2{goto g
}
O=l0+12
C=1
am=al-1
t:bb= *_i32(a,uint32(O))
if ak==bb{y=int64(1)<<(uint(C)%64)
goto h
}
an=am-1
if an!=0{O=O+4
C=C+1
am=an
goto t
}
g:y=0
h:q= *_i32(a,uint32(l1)+12)
if q!=0{goto u
}
c=y
v:r= *_i32(a,uint32(l1)+16)
if r!=0{goto w
}
ay= *_i32(a,uint32(l1)+4)
if ay&4096!=0{goto x
}
z= *_i32(a,uint32(l1)+20)
if z==0{b=c
goto a
}
az= *_i32(a,uint32(z))
if az<=0{b=c
goto a
}
R=0
ab=0
k=az
y:s= *_i32(a,uint32(z+8+R<<4))
if s==0{goto z
}
aA= *_i32(a,uint32(s)+4)
bj=int32(*_u8(a,uint32(s)))
if bj!=168{goto i
}
if aA&32!=0{goto i
}
ac=1
aB= *_i32(a,uint32(s)+28)
bk= *_i32(a,uint32(l0)+8)
if aB==bk{g=ac
d=k
goto b
}
aC= *_i32(a,uint32(l0)+4)
if aC<2{goto A
}
S=l0+12
G=ac
aD=aC-1
B:bl= *_i32(a,uint32(S))
if aB==bl{goto C
}
aE=aD-1
if aE!=0{S=S+4
G=G+1
aD=aE
goto B
}
g=0
d=k
b:ad=g|ab
aF=R+1
if aF<d{R=aF
ab=ad
k=d
goto y
}
b=ad|c
a:bn=int32(*_u8(a,uint32(l1)))
switch bn-169{case 0,3:goto D
default:N=b
}
j:bC=m.G0
m.G0=bC+32
return N
s:base.Wasm_trap_unreachable()
for{}
u:ao= *_i32(a,uint32(q)+4)
bc=int32(*_u8(a,uint32(q)))
if bc!=168{goto k
}
if ao&32!=0{goto k
}
ap= *_i32(a,uint32(q)+28)
bd= *_i32(a,uint32(l0)+8)
if ap==bd{goto E
}
aq= *_i32(a,uint32(l0)+4)
if aq<2{o=x
goto f
}
P=l0+12
D=1
ar=aq-1
F:be= *_i32(a,uint32(P))
if ap==be{goto G
}
as=ar-1
if as!=0{P=P+4
D=D+1
ar=as
goto F
}
o=x
f:c=o|y
goto v
k:if ao&8454144!=0{goto H
}
aZ=Fn23738(m,l0,q)
a=m.M
o=aZ
goto f
E:o=1
goto f
G:o=int64(1)<<(uint(D)%64)
goto f
H:o=x
goto f
w:at= *_i32(a,uint32(r)+4)
bf=int32(*_u8(a,uint32(r)))
if bf!=168{goto l
}
if at&32!=0{goto l
}
au= *_i32(a,uint32(r)+28)
bg= *_i32(a,uint32(l0)+8)
if au==bg{goto I
}
aa=0
av= *_i32(a,uint32(l0)+4)
if av<2{F=aa
goto m
}
Q=l0+12
E=1
aw=av-1
J:bh= *_i32(a,uint32(Q))
if au==bh{goto K
}
ax=aw-1
if ax!=0{Q=Q+4
E=E+1
aw=ax
goto J
}
F=aa
m:b=F|c
goto a
l:if at&8454144!=0{b=c
goto a
}
a0=Fn23738(m,l0,r)
a=m.M
F=a0
goto m
I:b=c|1
goto a
K:b=int64(1)<<(uint(E)%64)|c
goto a
x:if ay&64!=0{goto L
}
M:bi= *_i32(a,uint32(l1)+20)
a1=Fn23752(m,l0,bi)
a=m.M
b=a1|c
goto a
L: *_i32(a,uint32(l0))=1
goto M
z:g=0
d=k
goto b
i:if aA&8454144!=0{g=0
d=k
goto b
}
a2=Fn23738(m,l0,s)
a=m.M
bm= *_i32(a,uint32(z))
g=a2
d=bm
goto b
A:g=0
d=k
goto b
C:g=int64(1)<<(uint(G)%64)
d=k
goto b
D:bo=int32(*_u8(a,uint32(l1)+7))
if bo&1==0{N=b
goto j
}
H=0
T= *_i32(a,uint32(l1)+44)
A= *_i32(a,uint32(T)+8)
if A==0{u=T
p=H
goto n
}
aG= *_i32(a,uint32(A))
if aG<=0{u=T
p=H
goto n
}
U=0
ae=H
l=aG
N:t= *_i32(a,uint32(A+8+U<<4))
if t==0{goto O
}
aH= *_i32(a,uint32(t)+4)
bp=int32(*_u8(a,uint32(t)))
if bp!=168{goto o
}
if aH&32!=0{goto o
}
af=1
aI= *_i32(a,uint32(t)+28)
bq= *_i32(a,uint32(l0)+8)
if aI==bq{h=af
e=l
goto c
}
aJ= *_i32(a,uint32(l0)+4)
if aJ<2{goto P
}
V=l0+12
I=af
aK=aJ-1
Q:br= *_i32(a,uint32(V))
if aI==br{goto R
}
aL=aK-1
if aL!=0{V=V+4
I=I+1
aK=aL
goto Q
}
h=0
e=l
c:ag=h|ae
aM=U+1
if aM<e{U=aM
ae=ag
l=e
goto N
}
bt= *_i32(a,uint32(l1)+44)
u=bt
p=ag
n:B= *_i32(a,uint32(u)+12)
if B==0{Y=u
K=p
goto p
}
aN= *_i32(a,uint32(B))
if aN<=0{Y=u
K=p
goto p
}
W=0
n=aN
ah=x
S:v= *_i32(a,uint32(B+8+W<<4))
if v==0{goto T
}
aO= *_i32(a,uint32(v)+4)
bu=int32(*_u8(a,uint32(v)))
if bu!=168{goto q
}
if aO&32!=0{goto q
}
ai=1
aP= *_i32(a,uint32(v)+28)
bv= *_i32(a,uint32(l0)+8)
if aP==bv{i=ai
f=n
goto d
}
aQ= *_i32(a,uint32(l0)+4)
if aQ<2{goto U
}
X=l0+12
J=ai
aR=aQ-1
V:bw= *_i32(a,uint32(X))
if aP==bw{goto W
}
aS=aR-1
if aS!=0{X=X+4
J=J+1
aR=aS
goto V
}
i=0
f=n
d:aj=i|ah
aT=W+1
if aT<f{W=aT
n=f
ah=aj
goto S
}
by= *_i32(a,uint32(l1)+44)
Y=by
K=p|aj
p:w= *_i32(a,uint32(Y)+40)
if w==0{j=0
goto e
}
aU= *_i32(a,uint32(w)+4)
bz=int32(*_u8(a,uint32(w)))
if bz!=168{goto r
}
if aU&32!=0{goto r
}
aV= *_i32(a,uint32(w)+28)
bA= *_i32(a,uint32(l0)+8)
if aV==bA{j=1
goto e
}
aW= *_i32(a,uint32(l0)+4)
if aW<2{j=0
goto e
}
Z=l0+12
L=1
aX=aW-1
X:bB= *_i32(a,uint32(Z))
if aV==bB{j=int64(1)<<(uint(L)%64)
goto e
}
aY=aX-1
if aY!=0{Z=Z+4
L=L+1
aX=aY
goto X
}
j=0
e:N=j|K|b
goto j
O:h=0
e=l
goto c
o:if aH&8454144!=0{h=0
e=l
goto c
}
a3=Fn23738(m,l0,t)
a=m.M
bs= *_i32(a,uint32(A))
h=a3
e=bs
goto c
P:h=0
e=l
goto c
R:h=int64(1)<<(uint(I)%64)
e=l
goto c
T:i=0
f=n
goto d
q:if aO&8454144!=0{i=0
f=n
goto d
}
a4=Fn23738(m,l0,v)
a=m.M
bx= *_i32(a,uint32(B))
i=a4
f=bx
goto d
U:i=0
f=n
goto d
W:i=int64(1)<<(uint(J)%64)
f=n
goto d
r:if aU&8454144!=0{j=0
goto e
}
a5=Fn23738(m,l0,w)
a=m.M
j=a5
goto e
}
func Fn23752(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var bl,bm,bn,h,c,H,I,an,Q,i,w,ao,bo,ap,bp,aq int32
var R,ar,bq,as,br,d,at,J,au,S,j,x,av,bs,aw,bt int32
var ax,T,ay,bu,az,bv,e,aA,K,aB,U,k,y,aC,bw,aD int32
var bx,aE,V,aF,by,aG,bz,f,aH,z,aI,bA,aJ,bB,aK,W int32
var aL,bC,aM,A,aN,bD,aO,bE,aP,X,aQ,bF,aR,bG,Y,v int32
var aS,bH,bI,bJ,b,B,aT,bK,aU,bL,aV,Z,aW,bM,aX,bN int32
var l,aY,L,aZ,aa,n,C,a0,bO,a1,bP,a2,ab,a3,bQ,a4 int32
var bR,g,a5,a6,bS,a7,bT int32
var N,a8,a9,ac,bU,o,ba,D,bb,bc,ad,bV,p,bd,E,be int64
var bf,ae,bW,q,bg,af,ag,bX,r,ah,bY,s,ai,aj,bZ,ak int64
var O,al,b0,t,F,bh,bi,am,b1,u,bj,G,P,bk int64
bl=m.G0
bm=m.G4
if bl-bm<65536{goto t
}
bn=m.G0
m.G0=bn-32
if l1==0{goto u
}
h=l0+12
c=l1
N=0
v:H= *_i32(a,uint32(c)+24)
I= *_i32(a,uint32(c)+20)
if I==0{D=N
goto i
}
an= *_i32(a,uint32(I))
if an<=0{D=N
goto i
}
Q=0
a8=0
i=an
w:w= *_i32(a,uint32(I+8+Q<<4))
if w==0{goto x
}
ao= *_i32(a,uint32(w)+4)
bo=int32(*_u8(a,uint32(w)))
if bo!=168{goto j
}
if ao&32!=0{goto j
}
a9=1
ap= *_i32(a,uint32(w)+28)
bp= *_i32(a,uint32(l0)+8)
if ap==bp{o=a9
d=i
goto a
}
aq= *_i32(a,uint32(l0)+4)
if aq<2{goto y
}
R=h
ac=a9
ar=aq-1
z:bq= *_i32(a,uint32(R))
if ap==bq{goto A
}
as=ar-1
if as!=0{R=R+4
ac=ac+1
ar=as
goto z
}
o=0
d=i
a:ba=o|a8
at=Q+1
if at<d{Q=at
a8=ba
i=d
goto w
}
D=ba|N
i:J= *_i32(a,uint32(c)+32)
if J==0{E=D
goto k
}
au= *_i32(a,uint32(J))
if au<=0{E=D
goto k
}
S=0
bb=0
j=au
B:x= *_i32(a,uint32(J+8+S<<4))
if x==0{goto C
}
av= *_i32(a,uint32(x)+4)
bs=int32(*_u8(a,uint32(x)))
if bs!=168{goto l
}
if av&32!=0{goto l
}
bc=1
aw= *_i32(a,uint32(x)+28)
bt= *_i32(a,uint32(l0)+8)
if aw==bt{p=bc
e=j
goto b
}
ax= *_i32(a,uint32(l0)+4)
if ax<2{goto D
}
T=h
ad=bc
ay=ax-1
E:bu= *_i32(a,uint32(T))
if aw==bu{goto F
}
az=ay-1
if az!=0{T=T+4
ad=ad+1
ay=az
goto E
}
p=0
e=j
b:bd=p|bb
aA=S+1
if aA<e{S=aA
bb=bd
j=e
goto B
}
E=bd|D
k:K= *_i32(a,uint32(c)+40)
if K==0{af=E
goto m
}
aB= *_i32(a,uint32(K))
if aB<=0{af=E
goto m
}
U=0
be=0
k=aB
G:y= *_i32(a,uint32(K+8+U<<4))
if y==0{goto H
}
aC= *_i32(a,uint32(y)+4)
bw=int32(*_u8(a,uint32(y)))
if bw!=168{goto n
}
if aC&32!=0{goto n
}
bf=1
aD= *_i32(a,uint32(y)+28)
bx= *_i32(a,uint32(l0)+8)
if aD==bx{q=bf
f=k
goto c
}
aE= *_i32(a,uint32(l0)+4)
if aE<2{goto I
}
V=h
ae=bf
aF=aE-1
J:by= *_i32(a,uint32(V))
if aD==by{goto K
}
aG=aF-1
if aG!=0{V=V+4
ae=ae+1
aF=aG
goto J
}
q=0
f=k
c:bg=q|be
aH=U+1
if aH<f{U=aH
be=bg
k=f
goto G
}
af=bg|E
m:z= *_i32(a,uint32(c)+28)
if z==0{r=0
goto d
}
aI= *_i32(a,uint32(z)+4)
bA=int32(*_u8(a,uint32(z)))
if bA!=168{goto o
}
if aI&32!=0{goto o
}
aJ= *_i32(a,uint32(z)+28)
bB= *_i32(a,uint32(l0)+8)
if aJ==bB{r=1
goto d
}
aK= *_i32(a,uint32(l0)+4)
if aK<2{r=0
goto d
}
W=h
ag=1
aL=aK-1
L:bC= *_i32(a,uint32(W))
if aJ==bC{r=int64(1)<<(uint(ag)%64)
goto d
}
aM=aL-1
if aM!=0{W=W+4
ag=ag+1
aL=aM
goto L
}
r=0
d:A= *_i32(a,uint32(c)+36)
if A==0{s=0
goto e
}
aN= *_i32(a,uint32(A)+4)
bD=int32(*_u8(a,uint32(A)))
if bD!=168{goto p
}
if aN&32!=0{goto p
}
aO= *_i32(a,uint32(A)+28)
bE= *_i32(a,uint32(l0)+8)
if aO==bE{s=1
goto e
}
aP= *_i32(a,uint32(l0)+4)
if aP<2{s=0
goto e
}
X=h
aQ=aP-1
ah=1
M:bF= *_i32(a,uint32(X))
if aO==bF{s=int64(1)<<(uint(ah)%64)
goto e
}
aR=aQ-1
if aR!=0{X=X+4
aQ=aR
ah=ah+1
goto M
}
s=0
e:ai=s|(r|af)
if H==0{P=ai
goto q
}
bG= *_i32(a,uint32(H))
if bG<=0{P=ai
goto q
}
aj=ai
Y=0
N:v=H+8+Y*48
aS=int32(*_u16(a,uint32(v)+13))
if aS&4!=0{goto O
}
b=aS
ak=aj
P:if b&2048==0{goto Q
}
aY=b
F=ak
R:if aY&8==0{G=F
goto h
}
L= *_i32(a,uint32(v)+32)
if L==0{G=F
goto h
}
aZ= *_i32(a,uint32(L))
if aZ<=0{G=F
goto h
}
aa=0
bh=0
n=aZ
S:C= *_i32(a,uint32(L+8+aa<<4))
if C==0{goto T
}
a0= *_i32(a,uint32(C)+4)
bO=int32(*_u8(a,uint32(C)))
if bO!=168{goto r
}
if a0&32!=0{goto r
}
bi=1
a1= *_i32(a,uint32(C)+28)
bP= *_i32(a,uint32(l0)+8)
if a1==bP{u=bi
g=n
goto f
}
a2= *_i32(a,uint32(l0)+4)
if a2<2{goto U
}
ab=h
am=bi
a3=a2-1
V:bQ= *_i32(a,uint32(ab))
if a1==bQ{goto W
}
a4=a3-1
if a4!=0{ab=ab+4
am=am+1
a3=a4
goto V
}
u=0
g=n
f:bj=u|bh
a5=aa+1
if a5<g{aa=a5
bh=bj
n=g
goto S
}
G=bj|F
h:a6=Y+1
bS= *_i32(a,uint32(H))
if a6<bS{aj=G
Y=a6
goto N
}
P=G
q:a7= *_i32(a,uint32(c)+44)
if a7!=0{c=a7
N=P
goto v
}
bk=P
X:bT=m.G0
m.G0=bT+32
return bk
t:base.Wasm_trap_unreachable()
for{}
u:bk=0
goto X
x:o=0
d=i
goto a
j:if ao&8454144!=0{o=0
d=i
goto a
}
bU=Fn23738(m,l0,w)
a=m.M
br= *_i32(a,uint32(I))
o=bU
d=br
goto a
y:o=0
d=i
goto a
A:o=int64(1)<<(uint(ac)%64)
d=i
goto a
C:p=0
e=j
goto b
l:if av&8454144!=0{p=0
e=j
goto b
}
bV=Fn23738(m,l0,x)
a=m.M
bv= *_i32(a,uint32(J))
p=bV
e=bv
goto b
D:p=0
e=j
goto b
F:p=int64(1)<<(uint(ad)%64)
e=j
goto b
H:q=0
f=k
goto c
n:if aC&8454144!=0{q=0
f=k
goto c
}
bW=Fn23738(m,l0,y)
a=m.M
bz= *_i32(a,uint32(K))
q=bW
f=bz
goto c
I:q=0
f=k
goto c
K:q=int64(1)<<(uint(ae)%64)
f=k
goto c
o:if aI&8454144!=0{r=0
goto d
}
bX=Fn23738(m,l0,z)
a=m.M
r=bX
goto d
p:if aN&8454144!=0{s=0
goto e
}
bY=Fn23738(m,l0,A)
a=m.M
s=bY
goto e
O:bH= *_i32(a,uint32(v)+44)
bI= *_i32(a,uint32(bH))
bZ=Fn23752(m,l0,bI)
a=m.M
bJ=int32(*_u16(a,uint32(v)+13))
b=bJ
ak=bZ|aj
goto P
Q:O=0
B= *_i32(a,uint32(v)+40)
if B==0{l=b
t=O
goto g
}
aT= *_i32(a,uint32(B)+4)
bK=int32(*_u8(a,uint32(B)))
if bK!=168{goto s
}
if aT&32!=0{goto s
}
aU= *_i32(a,uint32(B)+28)
bL= *_i32(a,uint32(l0)+8)
if aU==bL{goto Y
}
aV= *_i32(a,uint32(l0)+4)
if aV<2{l=b
t=O
goto g
}
al=1
Z=h
aW=aV-1
Z:bM= *_i32(a,uint32(Z))
if aU==bM{goto aa
}
aX=aW-1
if aX!=0{al=al+1
Z=Z+4
aW=aX
goto Z
}
l=b
t=O
g:aY=l
F=t|ak
goto R
s:if aT&8454144!=0{l=b
t=O
goto g
}
b0=Fn23738(m,l0,B)
a=m.M
bN=int32(*_u16(a,uint32(v)+13))
l=bN
t=b0
goto g
Y:l=b
t=1
goto g
aa:l=b
t=int64(1)<<(uint(al)%64)
goto g
T:u=0
g=n
goto f
r:if a0&8454144!=0{u=0
g=n
goto f
}
b1=Fn23738(m,l0,C)
a=m.M
bR= *_i32(a,uint32(L))
u=b1
g=bR
goto f
U:u=0
g=n
goto f
W:u=int64(1)<<(uint(am)%64)
g=n
goto f
}
func Fn23785(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var K,bG,bH,g,c,bI,b,y,z,ay,az,bJ,bK,bL,bM,A int32
var B,aA,aB,bN,bO,bP,bQ,C,ac,bR,aC,bS,bT,D,ad,bU int32
var bV,bW,bX,bY,bZ,aD,E,b0,b1,aE,aF,b2,L,aG,b3,b4 int32
var N,aH,r,j,O,b5,P,ae,aI,b6,b7,Q,af,aJ,b8,b9 int32
var aK,s,ca,R,cb,cc,cd,ce,cf,cg,ch,ag,F,ci,t,cj int32
var ck,cl,cm,cn,co,cp,cq,cr,aL,cs,aM,ct,aN,aO,G,cu int32
var aP,aQ,cv,S,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH int32
var cI,aR,aS,aT,aU,cJ,cK,aV,aW,cL,cM,aX,cN,ah,ai,cO int32
var cP,cQ,cR,cS,cT,aY,H,T,cU,aj,aZ,cV,cW,cX,a0,cY int32
var cZ,U,V,a1,c0,W,h,a2,c1,a3,c2,a4,c3,ak,a5,c4 int32
var c5,a6,c6,c7,al,am,X,a7,a8,a9,ba,bb,an,c8,c9,da int32
var db,bc,dc,dd,bd,de,Y,be,k,df,dg,dh,di,dj,dk,dl int32
var dm,dn,do,dp,dq,dr,ds,I,bf,bg,Z,bh,ao,dt,du,ap int32
var dv,dw,aq,bi,ar,dx,dy,dz,bj,dA,dB,bk,dC,dD,bl,bm int32
var dE,dF,aa,bn,as,at,dG,dH,dI,bo,dJ,bp,dK,p,dL,dM int32
var bq,br,dN,bs,dO,dP,bt,bu,dQ,dR,dS,dT,dU,bv,dV,bw int32
var dW,bx,by,J,dX,bz,e,dY,dZ,d0,d1,d2,d3,d4,d5,d6 int32
var d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,bA,eh,ei,au,ej,ek int32
var el,em,av,aw,en,u,v,l,bB,w,q,bC,eo,ep,eq,f int32
var er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG int32
var eH,n,i,o,eI,eJ,bD,ax,eK,x,eL,d int32
var eM,eN,eO,eP,ab,eQ,bE,bF int64
_,_,_,_,_,_,_,_,_,_=cw,cC,cE,dn,dp,d9,eb,ep,eC,eE
K=0
bG=m.G0
bH=m.G4
if bG-bH<65536{goto F
}
g=m.G0
c=g+ -64
m.G0=c
bI= *_i32(a,uint32(l0))
b= *_i32(a,uint32(bI)+20)
y=0
*_i32(a,uint32(c)+60)=y
*_i32(a,uint32(c)+56)=y
*_i32(a,uint32(c)+48)=y
z= *_i32(a,uint32(l2))
if z==y{A=y
goto i
}
ay=int32(*_u16(a,uint32(z)+16))
az=514
if ay&az!=az{goto s
}
bJ=int32(*_u8(a,uint32(z)+18))
if bJ!=1{goto s
}
bK= *_i32(a,uint32(z)+8)
A=bK
i:B= *_i32(a,uint32(l2)+4)
if B==0{C=K
goto j
}
aA=int32(*_u16(a,uint32(B)+16))
aB=514
if aA&aB!=aB{goto t
}
bN=int32(*_u8(a,uint32(B)+18))
if bN!=1{goto t
}
bO= *_i32(a,uint32(B)+8)
C=bO
j:if A!=0{goto G
}
ac=9844351
H:bR=int32(*_u8(a,uint32(b)+182))
if bR&8!=0{goto I
}
N= *_i32(a,uint32(b)+20)
aH= *_i32(a,uint32(b)+148)
if aH+2<=N{goto J
}
if C!=0{goto K
}
r=9844351
L:j= *_i32(a,uint32(b)+16)
if 0<N{goto M
}
N:if b+460==j{goto O
}
ab=base.I64_extend_i32_s(N)<<4+16
if j==0{goto P
}
cd= *_i32(a,uint32(b)+356)
if uint32(cd)<=uint32(j){goto k
}
ce= *_i32(a,uint32(b)+348)
if uint32(ce)<=uint32(j){goto Q
}
cf= *_i32(a,uint32(b)+352)
if uint32(j)<uint32(cf){goto k
}
eQ=int64(*_u16(a,uint32(b)+310))
if uint64(ab)<=uint64(eQ){F=j
goto l
}
k:cg=Fn22873(m,b,j,ab)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ag=cg
R:if ag==0{d=c
goto b
}
F=ag
l: *_i32(a,uint32(b)+16)=F
ci= *_i32(a,uint32(b)+20)
t=F+ci<<4
bE=0
*_i64(a,uint32(t)+8)=bE
*_i64(a,uint32(t))=bE
cj= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+52)=cj
ck= *_i32(a,uint32(b))
cl= *_i32(a,uint32(ck)+16)
cm=Fn23104(m,cl,ac,g+-12,g+-20,g+-4,g+-8)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
switch cm{case 0:goto S
default:case 7:goto T
}
d:aQ=1
*_i32(a,uint32(l0)+20)=aQ
cv= *_i32(a,uint32(l0))
S= *_i32(a,uint32(c)+56)
cw=Fn22917(m,cv,S,-1,aQ,-1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if S==0{d=c
goto b
}
cy= *(*int32)(unsafe.Add(a,_consts[25]))
if cy!=0{goto U
}
V:cG= *(*int32)(unsafe.Add(a,_consts[26]))
m.T0[cG].(func(*base.Module,int32))(m,S)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
d=c
b:m.G0=d- -64
return
F:base.Wasm_trap_unreachable()
for{}
s:if ay&1!=0{A=0
goto i
}
bL=Fn22866(m,z,1)
a=m.M
bM=m.ExcPending
if bM==0{A=bL
goto i
}
a:return
t:if aA&1!=0{C=K
goto j
}
bP=Fn22866(m,B,1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
C=bP
goto j
G:ac=A
goto H
c:if i==0{d=o
goto b
}
*_i32(a,uint32(n)+20)=i
eI= *_i32(a,uint32(n))
eJ=int32(*_u8(a,uint32(eI)+16))
if eJ&1==0{d=o
goto b
}
switch i-100{case 0:goto W
case 1:goto X
default:}
if i==516{x=9269090
goto e
}
bD=8646069
ax=i&255
if 28<uint32(ax){x=bD
goto e
}
if int32(1)<<(uint(ax)%32)&21037060!=0{x=bD
goto e
}
eK= *_i32(a,uint32(ax<<2)+uint32(_consts[30]))
x=eK
e:Fn22991(m,n,x,-1,1,0)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
d=o
goto b
u:bC=1
*_i32(a,uint32(l)+20)=bC
eo= *_i32(a,uint32(l))
ep=Fn22917(m,eo,bB,-1,bC,-1)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
f= *_i32(a,uint32(q)+48)
if f==0{n=l
i=w
o=q
goto c
}
if b==0{goto v
}
er= *_i32(a,uint32(b)+356)
if uint32(er)<=uint32(f){goto w
}
es= *_i32(a,uint32(b)+348)
if uint32(es)<=uint32(f){goto Y
}
eu= *_i32(a,uint32(b)+352)
if uint32(f)<uint32(eu){goto w
}
ev= *_i32(a,uint32(b)+336)
*_i32(a,uint32(f))=ev
*_i32(a,uint32(b)+336)=f
n=l
i=w
o=q
goto c
f:if u==0{n=l0
i=v
o=c
goto c
}
l=l0
bB=u
w=v
q=c
goto u
m:en= *_i32(a,uint32(c)+48)
u=en
v=aw
goto f
x: *_i32(a,uint32(c)+48)=av
u=av
v=0
goto f
y: *_i32(a,uint32(c))=r
el=Fn23042(m,b,8901495,c)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
av=el
goto x
J: *_i32(a,uint32(c)+32)=aH
ej=Fn23042(m,b,9096360,g+-32)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
av=ej
goto x
n:be= *_i32(a,uint32(c)+60)
if be!=0{goto Z
}
aa:if Y!=0{p=Y
goto o
}
I= *_i32(a,uint32(b)+20)
if I<=0{goto p
}
bf= *_i32(a,uint32(b)+16)
bg=0
if I!=1{goto ab
}
bi=bg
ac:ar= *_i32(a,uint32(bf+bi<<4)+4)
if ar==0{goto p
}
dx= *_i32(a,uint32(ar)+4)
dy= *_i32(a,uint32(ar))
*_i32(a,uint32(dx)+4)=dy
p:dz=0
*_u8(a,uint32(b)+180)=uint8(dz)
bj= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bj& -17
dA=int32(*_u8(a,uint32(b)+182))
if dA&8!=0{d=c
goto b
}
dB= *_i32(a,uint32(b)+16)
bk= *_i32(a,uint32(dB)+12)
dC=int32(*_u8(a,uint32(bk)+77))
*_u8(a,uint32(b)+84)=uint8(dC)
dD=int32(*_u8(a,uint32(bk)+78))
if dD&1==0{goto ad
}
aa=I
ae:if 2<=aa{goto af
}
ag:if bj&1!=0{d=c
goto b
}
dK= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=dK& -2
d=c
goto b
z:de=3
*_u8(a,uint32(t)+8)=uint8(de)
Y=bd
goto n
ah:dc=Fn23042(m,b,9071166,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(c)+48)=dc
bd=1
goto z
A:T=Fn23105(m,b,aY)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(H)+12)=T
if T==0{goto ai
}
aj=0
aZ=1
cV=int32(*_u8(a,uint32(T)+76))
if cV==aj{U=aj
V=aZ
goto q
}
cW=int32(*_u8(a,uint32(T)+77))
cX=int32(*_u8(a,uint32(b)+84))
if cW==cX{U=aj
V=aZ
goto q
}
a0=0
cY=Fn23042(m,b,8907438,a0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(c)+48)=cY
U=1
V=a0
q:a1= *_i32(a,uint32(H)+4)
c0= *_i32(a,uint32(a1))
W= *_i32(a,uint32(a1)+4)
h= *_i32(a,uint32(W))
a2=int32(*_u8(a,uint32(h)+12))
if a2!=0{goto B
}
c1=int32(*_u8(a,uint32(b)+89))
a3= *_i32(a,uint32(h)+232)
if a3!=0{goto aj
}
ak: *_u8(a,uint32(h)+4)=uint8(c1)
B:a4=0
c3= *_i32(a,uint32(b)+16)
ak= *_i32(a,uint32(c3)+4)
if ak!=0{goto al
}
a6=a4
am: *_i32(a,uint32(W)+4)=c0
c6=int32(*_u16(a,uint32(W)+24))
c7=c6&65523|a6
*_u16(a,uint32(W)+24)=uint16(c7)
al= *_i32(a,uint32(b)+32)
am=0
if a2==am{goto an
}
a8=am
a9=a4
ba=1
bb=am
ao: *_u8(a,uint32(h)+11)=uint8(bb)
*_u8(a,uint32(h)+10)=uint8(a8)
an=0
*_u8(a,uint32(h)+9)=uint8(an)
*_u8(a,uint32(h)+8)=uint8(a9)
*_u8(a,uint32(h)+7)=uint8(ba)
c8=3
*_u8(a,uint32(H)+8)=uint8(c8)
c9=int32(*_u8(a,uint32(h)+21))
da=base.B2i32(al&32==an)|c9&254
*_u8(a,uint32(h)+21)=uint8(da)
if V==an{Y=U
goto n
}
db= *_i32(a,uint32(H))
if db!=0{goto ap
}
bc=7
aq:Y=bc
goto n
ar:cR= *_i32(a,uint32(D)+4)
Fn22973(m,cR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(D)+12)=aG
*_i32(a,uint32(D)+4)=L
cT=0
*_u8(a,uint32(b)+95)=uint8(cT)
aY=L
H=D
goto A
I:aC=0
*_i32(a,uint32(c)+52)=aC
bS= *_i32(a,uint32(b)+16)
bT=int32(*_u8(a,uint32(b)+180))
D=bS+bT<<4
ad= *_i32(a,uint32(D)+4)
if ad==aC{goto as
}
bU=int32(*_u8(a,uint32(ad)+8))
if bU!=0{bV= *_i32(a,uint32(c)+48)
u=bV
v=5
goto f
}
as:bW= *_i32(a,uint32(ad)+16)
if bW!=0{goto at
}
bY=Fn22857(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{d=c
goto b
}
aD= *(*int32)(unsafe.Add(a,_consts[31]))
if aD==0{d=c
goto b
}
E=aD
au:b0= *_i32(a,uint32(E)+16)
b1=Fn37990(m,9139566,b0)
a=m.M
if b1!=0{goto av
}
*_i32(a,uint32(c)+44)=E
aF=Fn23053(m,E,24582988,b,g+-12,0,256)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if aF!=0{aw=aF
goto m
}
L= *_i32(a,uint32(c)+52)
aG=Fn23105(m,b,L)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if aG!=0{goto ar
}
Fn22973(m,L)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aw=7
goto m
at:bX= *_i32(a,uint32(c)+48)
u=bX
v=5
goto f
av:aE= *_i32(a,uint32(E)+12)
if aE!=0{E=aE
goto au
}
d=c
goto b
K:r=C
goto L
M:O=K
aw:b5= *_i32(a,uint32(j+O<<4))
P=0
ax:ae=int32(*_u8(a,uint32(P+b5)))
aI=int32(*_u8(a,uint32(P+r)))
if ae==aI{goto ay
}
b6=int32(*_u8(a,uint32(ae)+uint32(_consts[24])))
b7=int32(*_u8(a,uint32(aI)+uint32(_consts[24])))
if b6!=b7{goto az
}
aA:P=P+1
goto ax
az:if O!=0{goto C
}
Q=0
aB:af=int32(*_u8(a,uint32(Q)+uint32(_consts[32])))
aJ=int32(*_u8(a,uint32(Q+r)))
if af==aJ{goto aC
}
b8=int32(*_u8(a,uint32(af)+uint32(_consts[24])))
b9=int32(*_u8(a,uint32(aJ)+uint32(_consts[24])))
if b8!=b9{goto C
}
aD:Q=Q+1
goto aB
ay:if ae!=0{goto aA
}
goto y
C:aK=O+1
if aK!=N{O=aK
goto aw
}
goto N
aC:if af!=0{goto aD
}
goto y
O:s=Fn22872(m,b,48)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if s==0{d=c
goto b
}
R= *_i32(a,uint32(b)+16)
eM= *_i64(a,uint32(R)+24)
*_i64(a,uint32(s)+24)=eM
eN= *_i64(a,uint32(R)+16)
*_i64(a,uint32(s)+16)=eN
eO= *_i64(a,uint32(R)+8)
*_i64(a,uint32(s)+8)=eO
eP= *_i64(a,uint32(R))
*_i64(a,uint32(s))=eP
F=s
goto l
P:cb=Fn22872(m,b,ab)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
ag=cb
goto R
Q:if 129<=uint64(ab){goto k
}
F=j
goto l
S:bF= *_i64(a,uint32(b)+32)
if bF&137438953472==0{goto aE
}
aR= *_i32(a,uint32(c)+52)
if bF&68719476736==0{goto aF
}
aS=aR
aG:aT=aS
aH:aU=aT|256
*_i32(a,uint32(c)+52)=aU
cJ= *_i32(a,uint32(c)+44)
cK= *_i32(a,uint32(c)+60)
aV=t+4
aW=Fn23053(m,cJ,cK,b,aV,0,aU)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(b)+20)
aX=1
*_i32(a,uint32(b)+20)=cM+aX
cN=Fn37997(m,r)
a=m.M
ah=cN+aX
ai=Fn22872(m,b,base.I64_extend_i32_u(ah))
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if ai==0{goto D
}
if ah==0{goto D
}
base.MemoryCopy(m,ai,r,ah)
D:cP=0
*_u8(a,uint32(b)+95)=uint8(cP)
*_i32(a,uint32(t))=ai
switch aW{case 0:goto aI
default:bd=aW
goto z
case 19:goto ah
}
T:co=int32(*_u8(a,uint32(b)+87))
if co!=0{goto d
}
cp=int32(*_u8(a,uint32(b)+88))
if cp!=0{goto d
}
cq=1
*_u8(a,uint32(b)+87)=uint8(cq)
cr= *_i32(a,uint32(b)+200)
if 0<cr{goto aJ
}
aK:aL=0
*_u16(a,uint32(b)+308)=uint16(aL)
cs= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=cs+1
aM= *_i32(a,uint32(b)+268)
if aM==aL{goto d
}
Fn22913(m,aM,8402340,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
aN= *_i32(a,uint32(b)+268)
*_i32(a,uint32(aN)+12)=7
aO= *_i32(a,uint32(aN)+168)
if aO==0{goto d
}
G=aO
aL: *_i32(a,uint32(G)+12)=7
cu= *_i32(a,uint32(G)+40)
*_i32(a,uint32(G)+40)=cu+1
aP= *_i32(a,uint32(G)+168)
if aP!=0{G=aP
goto aL
}
goto d
aJ: *_i32(a,uint32(b)+296)=1
goto aK
U:cz= *(*int32)(unsafe.Add(a,_consts[27]))
cA=m.T0[cz].(func(*base.Module,int32)int32)(m,S)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=28166848
cD= *(*int32)(unsafe.Add(a,_consts[28]))
*(*int32)(unsafe.Add(a,_consts[28]))=cD-cA
cE=28166884
cF= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=cF-1
goto V
aE:cI= *_i32(a,uint32(c)+52)
aT=cI&-8|1
goto aH
aF:aS=aR& -5
goto aG
aI:cQ= *_i32(a,uint32(aV))
aY=cQ
H=t
goto A
ai:U=7
V=K
goto q
aj:c2=int32(*_u8(a,uint32(a3)+43))
if c2==2{goto B
}
goto ak
al:a5= *_i32(a,uint32(ak)+4)
c4= *_i32(a,uint32(ak))
*_i32(a,uint32(a5)+4)=c4
c5=int32(*_u16(a,uint32(a5)+24))
a6=c5&12
goto am
an:if al&8!=0{goto aM
}
X=2
aN:if al&16!=0{goto aO
}
a7=X<<2
aP:a8=X
a9=1
ba=0
bb=a7|X
goto ao
aM:X=3
goto aN
aO:a7=12
goto aP
ap:bc=0
goto aq
Z:k=be-4
aQ:df=int32(*_u8(a,uint32(k+3)))
if df!=0{goto r
}
dg=int32(*_u8(a,uint32(k+2)))
if dg!=0{goto r
}
dh=int32(*_u8(a,uint32(k+1)))
if dh!=0{goto r
}
di=int32(*_u8(a,uint32(k)))
if di==0{goto aR
}
r:k=k-1
goto aQ
aR:dj= *(*int32)(unsafe.Add(a,_consts[25]))
if dj!=0{goto aS
}
aT:dr= *(*int32)(unsafe.Add(a,_consts[26]))
m.T0[dr].(func(*base.Module,int32))(m,k)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto aa
aS:dk= *(*int32)(unsafe.Add(a,_consts[27]))
dl=m.T0[dk].(func(*base.Module,int32)int32)(m,k)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=28166848
do= *(*int32)(unsafe.Add(a,_consts[28]))
*(*int32)(unsafe.Add(a,_consts[28]))=do-dl
dp=28166884
dq= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=dq-1
goto aT
o:dL=int32(*_u8(a,uint32(b)+182))
if dL&8!=0{aw=p
goto m
}
dM= *_i32(a,uint32(b)+20)
bq=dM-1
br=bq<<4
dN= *_i32(a,uint32(b)+16)
bs= *_i32(a,uint32(br+dN)+4)
if bs!=0{goto aU
}
aV:Fn22940(m,b)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i32(a,uint32(b)+20)=bq
if base.B2i32(p!=3082)&base.B2i32(p!=7)==0{goto aW
}
bA= *_i32(a,uint32(c)+48)
if bA!=0{l=l0
bB=bA
w=p
q=c
goto u
}
*_i32(a,uint32(c)+16)=ac
eh=Fn23042(m,b,8626769,g+-48)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
au=eh
aX: *_i32(a,uint32(c)+48)=au
u=au
v=p
goto f
ab:Z=bf+20
bh=bg
aY:ao= *_i32(a,uint32(Z-16))
if ao!=0{goto aZ
}
a0:ap= *_i32(a,uint32(Z))
if ap!=0{goto a1
}
a2:aq=bh+2
if I&2147483646!=aq{Z=Z+32
bh=aq
goto aY
}
if I&1==0{goto p
}
bi=aq
goto ac
aZ:dt= *_i32(a,uint32(ao)+4)
du= *_i32(a,uint32(ao))
*_i32(a,uint32(dt)+4)=du
goto a0
a1:dv= *_i32(a,uint32(ap)+4)
dw= *_i32(a,uint32(ap))
*_i32(a,uint32(dv)+4)=dw
goto a2
ad:bl=0
bm=Fn23049(m,b,bl,g+-16,bl)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if bm!=0{p=bm
goto o
}
dF= *_i32(a,uint32(b)+20)
aa=dF
goto ae
af:bn=4
as=aa<<(uint(bn)%32)-bn
at=aa+1
a3:dG= *_i32(a,uint32(b)+16)
dH= *_i32(a,uint32(dG+as))
dI=int32(*_u8(a,uint32(dH)+78))
if dI&1==0{goto a4
}
a5:bp=at-1
if 2<uint32(bp){as=as-16
at=bp
goto a3
}
goto ag
a4:bo=Fn23049(m,b,at-2,g+-16,0)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if bo!=0{p=bo
goto o
}
goto a5
aU:Fn22973(m,bs)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP= *_i32(a,uint32(b)+16)
bt=dP+br
bu=0
*_i32(a,uint32(bt)+12)=bu
*_i32(a,uint32(bt)+4)=bu
goto aV
aW:dR=int32(*_u8(a,uint32(b)+87))
if dR!=0{goto g
}
dS=int32(*_u8(a,uint32(b)+88))
if dS!=0{goto g
}
dT=1
*_u8(a,uint32(b)+87)=uint8(dT)
dU= *_i32(a,uint32(b)+200)
if 0<dU{goto a6
}
a7:bv=0
*_u16(a,uint32(b)+308)=uint16(bv)
dV= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=dV+1
bw= *_i32(a,uint32(b)+268)
if bw==bv{goto g
}
Fn22913(m,bw,8402340,0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
bx= *_i32(a,uint32(b)+268)
*_i32(a,uint32(bx)+12)=7
by= *_i32(a,uint32(bx)+168)
if by==0{goto g
}
J=by
a8: *_i32(a,uint32(J)+12)=7
dX= *_i32(a,uint32(J)+40)
*_i32(a,uint32(J)+40)=dX+1
bz= *_i32(a,uint32(J)+168)
if bz!=0{J=bz
goto a8
}
g:e= *_i32(a,uint32(c)+48)
if e==0{goto h
}
dY= *_i32(a,uint32(b)+356)
if uint32(dY)<=uint32(e){goto E
}
dZ= *_i32(a,uint32(b)+348)
if uint32(dZ)<=uint32(e){goto a9
}
d1= *_i32(a,uint32(b)+352)
if uint32(e)<uint32(d1){goto E
}
d2= *_i32(a,uint32(b)+336)
*_i32(a,uint32(e))=d2
*_i32(a,uint32(b)+336)=e
h:ef=Fn23042(m,b,8402340,0)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
au=ef
goto aX
a6: *_i32(a,uint32(b)+296)=1
goto a7
E:d3= *_i32(a,uint32(b)+528)
if d3!=0{goto ba
}
d5= *(*int32)(unsafe.Add(a,_consts[25]))
if d5!=0{goto bb
}
bc:ed= *(*int32)(unsafe.Add(a,_consts[26]))
m.T0[ed].(func(*base.Module,int32))(m,e)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto h
a9:d0= *_i32(a,uint32(b)+344)
*_i32(a,uint32(e))=d0
*_i32(a,uint32(b)+344)=e
goto h
ba:Fn22852(m,b,e)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto h
bb:d6= *(*int32)(unsafe.Add(a,_consts[27]))
d7=m.T0[d6].(func(*base.Module,int32)int32)(m,e)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9=28166848
ea= *(*int32)(unsafe.Add(a,_consts[28]))
*(*int32)(unsafe.Add(a,_consts[28]))=ea-d7
eb=28166884
ec= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=ec-1
goto bc
v:ey= *(*int32)(unsafe.Add(a,_consts[25]))
if ey!=0{goto bd
}
be:eG= *(*int32)(unsafe.Add(a,_consts[26]))
m.T0[eG].(func(*base.Module,int32))(m,f)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
n=l
i=w
o=q
goto c
w:ew= *_i32(a,uint32(b)+528)
if ew==0{goto v
}
Fn22852(m,b,f)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
n=l
i=w
o=q
goto c
Y:et= *_i32(a,uint32(b)+344)
*_i32(a,uint32(f))=et
*_i32(a,uint32(b)+344)=f
n=l
i=w
o=q
goto c
bd:ez= *(*int32)(unsafe.Add(a,_consts[27]))
eA=m.T0[ez].(func(*base.Module,int32)int32)(m,f)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC=28166848
eD= *(*int32)(unsafe.Add(a,_consts[28]))
*(*int32)(unsafe.Add(a,_consts[28]))=eD-eA
eE=28166884
eF= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=eF-1
goto be
X:x=8953956
goto e
W:x=8953370
goto e
}
func Fn24846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,H,I,J,b,k,K,l,e,g,n,h,o,f,L,N int32
var O,p,P,Q,q,R,S,T,U,r,V,W,X,Y,Z,s int32
var aa,ab,t,ac,ad,ae,af,ag,u,ah,v,ai,aj,ak,al,am int32
var w,an,ao,ap,aq,ar,as,at,au,av,x,aw,ax,ay,y,az int32
var aA,aB,aC,z,aD,A,aE,aF,aG,aH,aI,aJ,aK,aL,i,B int32
var aM,C,D,aN,E,aO,F,aP,aQ,aR,G,aS,aT,aU,c int32
var j,aV int64
d=l4
H=m.G0
I=m.G4
if H-I<65536{goto i
}
J=m.G0
b=J-128
m.G0=b
k=(d-13)&255
if uint32(k)<=3{goto j
}
l=768
k:e= *_i32(a,uint32(l+l0))
if l3==0{goto l
}
*_i32(a,uint32(l1)+136)=0
if e!=0{i=e
goto f
}
h:switch d-13{case 0:goto m
case 1:goto n
case 2:goto o
case 3:c=0
goto a
default:}
L=int32(*_u8(a,uint32(l1)+155))
if L&8!=0{goto p
}
p=0
*_i32(a,uint32(l1)+140)=p
P= *_i32(a,uint32(l0)+16)
Q=int32(*_u8(a,uint32(P)+440))
if Q&8==p{goto g
}
q= *_i32(a,uint32(l1)+96)
if q==0{goto g
}
R=int32(*_u16(a,uint32(l1)+148))
if R!=0{goto q
}
r:U=0
*_u16(a,uint32(l1)+150)=uint16(U)
*_i32(a,uint32(b)+16)=q
r=Fn24833(m,l0,l1,8620428,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if r!=0{c=r
goto a
}
Fn24864(m,l0,l1,17)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
c=0
a:m.G0=b+128
return c
i:base.Wasm_trap_unreachable()
for{}
j:K=int32(*_u16(a,uint32(k<<1)+uint32(_consts[33])))
l=K
goto k
f:B= *_i32(a,uint32(i))
aM=int32(*_u8(a,uint32(B)))
C=base.B2i32(aM==42)
*_i32(a,uint32(l1)+140)=C
*_i32(a,uint32(b)+112)=C+B
D=Fn24833(m,l0,l1,8635152,b+112)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if D!=0{c=D
goto a
}
if l0==0{goto c
}
E=int32(*_u8(a,uint32(l1)+152))
if E==d{goto c
}
aO=int32(*_u8(a,uint32(l0)+1075))
if aO&64==0{goto c
}
F= *_i32(a,uint32(l0)+2064)
if F!=0{goto s
}
aR= *(*int32)(unsafe.Add(a,_consts[34]))
if aR<=0{goto c
}
t:G=2
aS= *_i32(a,uint32(d<<(uint(G)%32))+uint32(_consts[35]))
*_i32(a,uint32(b)+100)=aS
aT= *_i32(a,uint32(E<<(uint(G)%32))+uint32(_consts[35]))
*_i32(a,uint32(b)+96)=aT
Fn24498(m,l0,9158798,b+96)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
c: *_u8(a,uint32(l1)+152)=uint8(d)
c=0
goto a
l:g= *_i32(a,uint32(l1)+136)
*_i32(a,uint32(l1)+136)=g+1
if e==0{goto h
}
n=0
if g<n{i=e
goto f
}
h=n
o=e
u:f= *_i32(a,uint32(o)+4)
if g<=h{goto v
}
if f!=0{h=h+1
o=f
goto u
}
v:if f==0{goto h
}
i=f
goto f
o:if l0==0{goto d
}
z=int32(*_u8(a,uint32(l1)+152))
if z==21{goto d
}
aD=int32(*_u8(a,uint32(l0)+1075))
if aD&64==0{goto d
}
A= *_i32(a,uint32(l0)+2064)
if A!=0{goto w
}
aG= *(*int32)(unsafe.Add(a,_consts[34]))
if aG<=0{goto d
}
x: *_i32(a,uint32(b)+36)=9295996
aH= *_i32(a,uint32(z<<2)+uint32(_consts[35]))
*_i32(a,uint32(b)+32)=aH
Fn24498(m,l0,9158798,b+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
d:aJ=21
*_u8(a,uint32(l1)+152)=uint8(aJ)
aK=Fn24867(m,l0,l1,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
c=aK
goto a
n:aB=Fn24866(m,l0,l1,l2,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
c=aB
goto a
m:ag= *_i32(a,uint32(l2)+8)
if ag!=0{goto y
}
j= *_i64(a,uint32(l1)+128)
if j!= -1{goto z
}
at=int32(*_u8(a,uint32(l0)+1076))
if at&8==0{goto A
}
B:av= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(b)+64)=av
x=Fn24833(m,l0,l1,8620172,b- -64)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if x!=0{c=x
goto a
}
Fn24864(m,l0,l1,34)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
c=0
goto a
p:N=Fn24863(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O==0{c=N
goto a
}
b:return 0
g:X=int32(*_u16(a,uint32(l1)+148))
if X!=0{goto C
}
ae=Fn24863(m,l0,l1,l2)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
c=ae
goto a
q:S= *_i32(a,uint32(l1)+104)
T=int32(*_u8(a,uint32(S)))
if T==47{goto g
}
goto r
C:Y=1
*_u16(a,uint32(l1)+150)=uint16(Y)
Z= *_i32(a,uint32(l1)+104)
s= *_i32(a,uint32(l1)+108)
aa= *_i32(a,uint32(s))
ab= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=ab
*_i32(a,uint32(b)+4)=Z+aa
t=Fn24833(m,l0,l1,8604817,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if t!=0{c=t
goto a
}
Fn24864(m,l0,l1,17)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
c=0
goto a
y:if l0==0{goto e
}
u=int32(*_u8(a,uint32(l1)+152))
if u==0{goto e
}
ah=int32(*_u8(a,uint32(l0)+1075))
if ah&64==0{goto e
}
v= *_i32(a,uint32(l0)+2064)
if v!=0{goto D
}
ak= *(*int32)(unsafe.Add(a,_consts[34]))
if ak<=0{goto e
}
E: *_i32(a,uint32(b)+84)=9237888
al= *_i32(a,uint32(u<<2)+uint32(_consts[35]))
*_i32(a,uint32(b)+80)=al
Fn24498(m,l0,9158798,b+80)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
e:w=0
*_u8(a,uint32(l1)+152)=uint8(w)
c=w
goto a
D:ai= *_i32(a,uint32(v)+4)
if ai<=0{goto e
}
aj= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<aj{goto E
}
goto e
z:if 0<=j{goto F
}
*_i64(a,uint32(l0)+1232)=0
ap=int32(*_u8(a,uint32(l0)+1564))
aq=ap& -5
*_u8(a,uint32(l0)+1564)=uint8(aq)
G:aV= *_i64(a,uint32(l1)+128)
ar=Fn24865(m,l0,l1,l2,aV)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
c=ar
goto a
F: *_i64(a,uint32(l0)+1232)=j
an=int32(*_u8(a,uint32(l0)+1564))
ao=an|4
*_u8(a,uint32(l0)+1564)=uint8(ao)
goto G
H:ay= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(b)+48)=ay
y=Fn24833(m,l0,l1,8620396,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if y!=0{c=y
goto a
}
Fn24864(m,l0,l1,26)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
c=0
goto a
A:au=int32(*_u8(a,uint32(l0)+2165))
if au&32==0{goto H
}
goto B
w:aE= *_i32(a,uint32(A)+4)
if aE<=0{goto d
}
aF= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<aF{goto x
}
goto d
s:aP= *_i32(a,uint32(F)+4)
if aP<=0{goto c
}
aQ= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<aQ{goto t
}
goto c
goto c
}
func Fn24853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,n,b,d,o,f,p,g,q,r,s,h,t,u,v,w int32
var x,i,y,j,z,k,A,B,C,l,D,E,F,e int32
c=l4
n=m.G0
b=n-48
m.G0=b
if l3!=0{goto e
}
d=73
f:o=int32(*_u8(a,uint32(l1)+116))
if d==o{goto g
}
*_i32(a,uint32(b)+32)=d
i=Fn24833(m,l0,l1,9136068,b+32)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if i!=0{e=i
goto d
}
if l0==0{goto a
}
j=int32(*_u8(a,uint32(l1)+152))
if j==c{goto a
}
z=int32(*_u8(a,uint32(l0)+1075))
if z&64==0{goto a
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto h
}
C= *(*int32)(unsafe.Add(a,_consts[34]))
if C<=0{goto a
}
i:l=2
D= *_i32(a,uint32(c<<(uint(l)%32))+uint32(_consts[35]))
*_i32(a,uint32(b)+20)=D
E= *_i32(a,uint32(j<<(uint(l)%32))+uint32(_consts[35]))
*_i32(a,uint32(b)+16)=E
Fn24498(m,l0,9158798,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
a: *_u8(a,uint32(l1)+116)=uint8(d)
*_u8(a,uint32(l1)+152)=uint8(c)
e=0
d:m.G0=b+48
return e
e:d=65
goto f
g:if l0==0{goto b
}
f=int32(*_u8(a,uint32(l1)+152))
if f==c{goto b
}
p=int32(*_u8(a,uint32(l0)+1075))
if p&64==0{goto b
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto j
}
s= *(*int32)(unsafe.Add(a,_consts[34]))
if s<=0{goto b
}
k:h=2
t= *_i32(a,uint32(c<<(uint(h)%32))+uint32(_consts[35]))
*_i32(a,uint32(b)+4)=t
u= *_i32(a,uint32(f<<(uint(h)%32))+uint32(_consts[35]))
*_i32(a,uint32(b))=u
Fn24498(m,l0,9158798,b)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b: *_u8(a,uint32(l1)+152)=uint8(c)
w=Fn24869(m,l0,l1,l2,200,c)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
e=w
goto d
j:q= *_i32(a,uint32(g)+4)
if q<=0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<r{goto k
}
goto b
c:return 0
h:A= *_i32(a,uint32(k)+4)
if A<=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<B{goto i
}
goto a
goto a
}
func Fn24863(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,j,k,d,e,l,f,n,g,o,p,q,r,s,t int32
var u,v,w,x,h,y,z,A,B,C,c int32
i=m.G0
b=i-32
m.G0=b
j=int32(*_u8(a,uint32(l0)+1073))
if j&8==0{goto f
}
g:d= *_i32(a,uint32(l1)+100)
if d==0{goto e
}
*_i32(a,uint32(b)+16)=d
e=Fn24833(m,l0,l1,8620317,b+16)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if e!=0{c=e
goto c
}
f=int32(*_u8(a,uint32(l1)+152))
if f==19{goto a
}
n=int32(*_u8(a,uint32(l0)+1075))
if n&64==0{goto a
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto h
}
q= *(*int32)(unsafe.Add(a,_consts[34]))
if q<=0{goto a
}
i: *_i32(a,uint32(b)+4)=9253313
r= *_i32(a,uint32(f<<2)+uint32(_consts[35]))
*_i32(a,uint32(b))=r
Fn24498(m,l0,9158798,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
a:t=19
*_u8(a,uint32(l1)+152)=uint8(t)
c=0
c:m.G0=b+32
return c
e:u=int32(*_u8(a,uint32(l0)+279))
if u&1==0{goto d
}
v= *_i32(a,uint32(l1)+100)
if v==0{goto d
}
w=int32(*_i8(a,uint32(l1)+116))
x=int32(*_u8(a,uint32(l0)+2165))
if x&32!=0{goto j
}
h=73
k:if w==h{goto d
}
*_i32(a,uint32(l2)+8)=1
y= *_i32(a,uint32(l0)+2164)
z=Fn24853(m,l0,l1,l2,int32(uint32(y&8192)>>13),20)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c=z
goto c
f:k=int32(*_u8(a,uint32(l0)+1066))
if k==0{goto e
}
goto g
b:return 0
h:o= *_i32(a,uint32(g)+4)
if o<=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<p{goto i
}
goto a
d:B=Fn24868(m,l0,l1,l2)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=B
goto c
j:h=65
goto k
}
func Fn24868(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,l,e,f,n,g,o,h,p,q,r,s,t,u,v int32
var i,w,j,x,k,y,z,A,B,C,D,E,F,c int32
d=m.G0
b=d+ -64
m.G0=b
l= *_i32(a,uint32(l2)+8)
switch l{case 0:goto e
case 1:goto f
default:}
v= *_i32(a,uint32(l1)+100)
if v==0{goto e
}
*_i32(a,uint32(b)+16)=0
i=Fn24833(m,l0,l1,9102624,d+-48)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if i!=0{c=i
goto d
}
if l0==0{goto a
}
j=int32(*_u8(a,uint32(l1)+152))
if j==28{goto a
}
x=int32(*_u8(a,uint32(l0)+1075))
if x&64==0{goto a
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto g
}
A= *(*int32)(unsafe.Add(a,_consts[34]))
if A<=0{goto a
}
h: *_i32(a,uint32(b)+4)=9183509
B= *_i32(a,uint32(j<<2)+uint32(_consts[35]))
*_i32(a,uint32(b))=B
Fn24498(m,l0,9158798,b)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
a:D=28
*_u8(a,uint32(l1)+152)=uint8(D)
c=0
d:m.G0=b- -64
return c
e:E=Fn24870(m,l0,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
c=E
goto d
f:e= *_i32(a,uint32(l1)+100)
if e==0{goto e
}
*_i32(a,uint32(b)+48)=e
f=Fn24833(m,l0,l1,8620396,d+-16)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if f!=0{c=f
goto d
}
if l0==0{goto b
}
g=int32(*_u8(a,uint32(l1)+152))
if g==25{goto b
}
o=int32(*_u8(a,uint32(l0)+1075))
if o&64==0{goto b
}
h= *_i32(a,uint32(l0)+2064)
if h!=0{goto i
}
r= *(*int32)(unsafe.Add(a,_consts[34]))
if r<=0{goto b
}
j: *_i32(a,uint32(b)+36)=9288040
s= *_i32(a,uint32(g<<2)+uint32(_consts[35]))
*_i32(a,uint32(b)+32)=s
Fn24498(m,l0,9158798,d+-32)
a=m.M
t=m.ExcPending
if t!=0{goto c
}
b:u=25
*_u8(a,uint32(l1)+152)=uint8(u)
c=0
goto d
c:return 0
i:p= *_i32(a,uint32(h)+4)
if p<=0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<q{goto j
}
goto b
g:y= *_i32(a,uint32(k)+4)
if y<=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<z{goto h
}
goto a
goto a
}
func Fn24869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,c,h,i,d,j,k,l,e,f,n,o,p,q,r,s int32
var t,u,v,w,x,y,b int32
g=m.G0
c=g-32
m.G0=c
if 100<=uint32(l3-200){goto e
}
if l0==0{goto c
}
if l3==200{goto c
}
i=int32(*_u8(a,uint32(l0)+1075))
if i&64==0{goto c
}
d= *_i32(a,uint32(l0)+2064)
if d!=0{goto f
}
g: *_i32(a,uint32(c)+16)=l3
Fn24489(m,l0,9431581,c+16)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
c:switch l4-20{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
default:b=0
}
b:m.G0=c+32
return b
e:Fn24486(m,l0,8971929,0)
a=m.M
h=m.ExcPending
if h==0{b=17
goto b
}
a:return 0
f:j= *_i32(a,uint32(d)+4)
if j<=0{goto c
}
goto g
j:x=Fn24846(m,l0,l1,l2,1,15)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=x
goto b
l:v=Fn24846(m,l0,l1,l2,1,14)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
goto b
k:t=Fn24846(m,l0,l1,l2,1,13)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
goto b
i:r=Fn24867(m,l0,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=r
goto b
h:l= *_i32(a,uint32(l2)+8)
if l!=1{goto d
}
e= *_i32(a,uint32(l1)+100)
if e==0{goto d
}
*_i32(a,uint32(c))=e
f=Fn24833(m,l0,l1,8620396,c)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if f!=0{b=f
goto b
}
Fn24864(m,l0,l1,25)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
b=0
goto b
d:p=Fn24871(m,l0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
goto b
}
func Fn24870(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var U,b,V,p,W,q,X,Y,Z,aa,ab,r,ac,ad,s,ae int32
var af,f,c,t,u,v,ag,w,x,y,ah,ai,g,z,A,aj int32
var h,i,B,ak,C,j,D,E,F,G,al,H,I,J,am,an int32
var k,K,L,ao,l,n,N,ap,O,o,P,aq,Q,R,ar,as int32
var at,au,av,aw,ax,e,S,ay,T,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,d int32
U=m.G0
b=U-80
m.G0=b
V= *_i32(a,uint32(l2)+8)
if V!=0{goto h
}
s= *_i32(a,uint32(l0)+1072)
if s&65536!=0{goto i
}
if s&524288!=0{goto j
}
aF= *_i32(a,uint32(l0)+16)
aG=Fn24873(m,l0,l1,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d=aG
d:m.G0=b+80
return d
h:p=int32(*_u8(a,uint32(l1)+152))
if p==13{goto c
}
W=int32(*_u8(a,uint32(l0)+1075))
if W&64==0{goto c
}
q= *_i32(a,uint32(l0)+2064)
if q!=0{goto k
}
Z= *(*int32)(unsafe.Add(a,_consts[34]))
if Z<=0{goto c
}
l: *_i32(a,uint32(b)+68)=9291340
aa= *_i32(a,uint32(p<<2)+uint32(_consts[35]))
*_i32(a,uint32(b)+64)=aa
Fn24498(m,l0,9158798,b- -64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:r=13
*_u8(a,uint32(l1)+152)=uint8(r)
ac=Fn24846(m,l0,l1,l2,1,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=ac
goto d
k:X= *_i32(a,uint32(q)+4)
if X<=0{goto c
}
Y= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<Y{goto l
}
goto c
a:return 0
i:ae=Fn24872(m,l0,l1,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=ae
goto d
j:f= *_i32(a,uint32(l1)+100)
if f==0{goto m
}
at=int32(*_u8(a,uint32(l0)+2166))
if at&1!=0{goto n
}
*_i32(a,uint32(b)+32)=f
aw=Fn24833(m,l0,l1,8620167,b+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=aw
e:if e!=0{d=e
goto d
}
S=int32(*_u8(a,uint32(l1)+152))
if S==31{goto b
}
ay=int32(*_u8(a,uint32(l0)+1075))
if ay&64==0{goto b
}
T= *_i32(a,uint32(l0)+2064)
if T!=0{goto o
}
aB= *(*int32)(unsafe.Add(a,_consts[34]))
if aB<=0{goto b
}
p: *_i32(a,uint32(b)+4)=9194961
aC= *_i32(a,uint32(S<<2)+uint32(_consts[35]))
*_i32(a,uint32(b))=aC
Fn24498(m,l0,9158798,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b:aE=31
*_u8(a,uint32(l1)+152)=uint8(aE)
d=0
goto d
m:c=l0+804
t=28
u=0
v= *_i32(a,uint32(c))
ag=int32(*_u8(a,uint32(c)+62))
w=int32(*_u8(a,uint32(ag)+uint32(_consts[36])))
x=w&t
y= *_i32(a,uint32(v+x<<2))
if y==u{goto q
}
ah= *_i32(a,uint32(c)+4)
ai= *_i32(a,uint32(c)+8)
g=x
z=y
A=u
r:aj=int32(*_u8(a,uint32(g+ah)))
if aj==t{j=z
goto f
}
h=0
i=(g+1)&w
B= *_i32(a,uint32(v+i<<2))
if B==h{j=h
goto f
}
ak=int32(*_u8(a,uint32(i+ai)))
C=A+1
if uint32(C&255)<=uint32(ak){g=i
z=B
A=C
goto r
}
j=h
f:D=j
s:if D!=0{goto t
}
aq=int32(*_u8(a,uint32(l0)+2165))
if aq&64!=0{goto u
}
Q=9183177
v:R=Q
w: *_i32(a,uint32(b)+16)=R
ar=Fn24833(m,l0,l1,8620076,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e=ar
goto e
q:D=0
goto s
t:E=28
F=0
G= *_i32(a,uint32(c))
al=int32(*_u8(a,uint32(c)+62))
H=int32(*_u8(a,uint32(al)+uint32(_consts[36])))
I=H&E
J= *_i32(a,uint32(G+I<<2))
if J==F{goto x
}
am= *_i32(a,uint32(c)+4)
an= *_i32(a,uint32(c)+8)
k=I
K=J
L=F
y:ao=int32(*_u8(a,uint32(k+am)))
if ao==E{o=K
goto g
}
l=0
n=(k+1)&H
N= *_i32(a,uint32(G+n<<2))
if N==l{o=l
goto g
}
ap=int32(*_u8(a,uint32(n+an)))
O=L+1
if uint32(O&255)<=uint32(ap){k=n
K=N
L=O
goto y
}
o=l
g:P=o
z:R=P
goto w
x:P=0
goto z
u:Q=9182649
goto v
n: *_i32(a,uint32(b)+48)=f
au=Fn24833(m,l0,l1,8620180,b+48)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=au
goto e
o:az= *_i32(a,uint32(T)+4)
if az<=0{goto b
}
aA= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<aA{goto p
}
goto b
goto b
}
func Fn24871(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,b,h,i,d,j,e,k,f,l,n,o,p,q,r,s int32
var t,c int32
g=m.G0
b=g-32
m.G0=b
h= *_i32(a,uint32(l2)+8)
if h==0{goto b
}
i= *_i32(a,uint32(l1)+100)
if i==0{goto b
}
*_i32(a,uint32(b)+16)=0
d=Fn24833(m,l0,l1,9102624,b+16)
a=m.M
j=m.ExcPending
if j!=0{goto c
}
if d!=0{c=d
goto d
}
if l0==0{goto a
}
e=int32(*_u8(a,uint32(l1)+152))
if e==28{goto a
}
k=int32(*_u8(a,uint32(l0)+1075))
if k&64==0{goto a
}
f= *_i32(a,uint32(l0)+2064)
if f!=0{goto e
}
o= *(*int32)(unsafe.Add(a,_consts[34]))
if o<=0{goto a
}
f: *_i32(a,uint32(b)+4)=9183509
p= *_i32(a,uint32(e<<2)+uint32(_consts[35]))
*_i32(a,uint32(b))=p
Fn24498(m,l0,9158798,b)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
a:r=28
*_u8(a,uint32(l1)+152)=uint8(r)
c=0
d:m.G0=b+32
return c
b:s=Fn24870(m,l0,l1,l2)
a=m.M
t=m.ExcPending
if t==0{c=s
goto d
}
c:return 0
e:l= *_i32(a,uint32(f)+4)
if l<=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<n{goto f
}
goto a
goto a
}
func Fn24872(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,eD,eE,eF,b,e,ag,ca,cb,cc,eG,cd,ce,cf,eH,eI int32
var aY,cg,ch,eJ,aZ,a0,ci,eK,cj,a1,f,ck,cl,cm,cn,co int32
var eL,a2,cp,a3,F,eM,h,a4,cq,ah,cr,a5,ai,G,H,V int32
var cs,ct,aj,cu,a6,a7,a8,a9,ak,ba,cv,eN,al,eO,cw,d int32
var bb,r,i,cx,cy,l,j,eP,bc,am,cz,eQ,bd,an,cA,eR int32
var be,ao,cB,eS,cC,bf,bg,cD,ap,W,eT,bh,aq,eU,bi,ar int32
var eV,bj,as,eW,cE,bk,cF,at,au,I,J,K,eX,cG,cH,o int32
var p,s,X,eY,bl,cI,bm,cJ,L,N,av,aw,ax,cK,ay,cL int32
var az,bn,bo,aA,bp,bq,cM,eZ,v,aB,O,Y,e0,B,P,br int32
var cN,bs,aC,aD,aE,cO,cP,e1,aF,cQ,e2,cR,e3,cS,e4,bt int32
var bu,bv,cT,aG,e5,e6,bw,cU,c,e7,cV,cW,cX,e8,bx,by int32
var bz,Q,cY,R,bA,cZ,c0,e9,bB,c1,c2,c3,c4,c5,c6,c7 int32
var aH,c8,c9,bC,da,Z,db,dc,fa,dd,de,df,dg,dh,di,dj int32
var dk,aI,dl,dm,bD,dn,fb,w,S,x,C,T,fc,bE,bF,bG int32
var bH,bI,D,do,dp,bJ,fd,dq,dr,aa,fe,g,ff,ds,dt,bK int32
var fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,ab,aJ int32
var fu,fv,fw,fx,du,dv,dw,dx,dy,aK,aL,fy,fz,fA,fB,fC int32
var fD,fE,dz,dA,fF,fG,dB,bL,bM,bN,aM,bO,aN,bP,ac,bQ int32
var dC,dD,fH,fI,dE,dF,dG,fJ,fK,dH,fL,fM,fN,dI,y,aO int32
var fO,fP,z,fQ,bR,dJ,dK,dL,dM,dN,aP,fR,fS,fT,aQ,dO int32
var fU,dP,fV,fW,fX,fY,dQ,fZ,f0,f1,f2,f3,f4,dR,dS,f5 int32
var f6,dT,bS,dU,ad,dV,aR,dW,f7,f8,f9,ga,bT,gb,dX,gc int32
var gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,bU,bV int32
var gs,gt,gu,gv,gw,gx,gy,dY,gz,gA,gB,gC,gD,gE,gF,gG int32
var dZ,gH,gI,gJ,gK,gL,gM,gN,gO,bW,d0,d1,bX,bY,ae,d2 int32
var d3,d4,aS,gP,gQ,d5,gR,d6,d7,d8,d9,aT,bZ,b0,ea,eb int32
var gS,gT,aU,gU,gV,ec,gW,ed,ee,aV,ef,gX,eg,gY,gZ,g0 int32
var g1,g2,g3,eh,ei,g4,n,g5,g6,k,g7,g8,g9,ha,hb,ej int32
var hc,ek,hd,b1,he,hf,hg,E,hh,el,hi,b2,hj,hk,hl,hm int32
var hn,em,en,ho,hp,hq,hr,A,hs,ht,hu,hv,t,u,hw,hx int32
var eo,hy,ep,hz,hA,hB,hC,hD,hE,aW,hF,hG,b3,eq,b4,hH int32
var b5,b6,er,af,hI,hJ,hK,aX,hL,hM,es,b7,et,hN,hO int32
var eu,hP,hQ,ev,b8,ew,hR,ex,ey,b9,ez,hS,eA,U,hT,hU int64
var eB,eC int64
_,_,_=fc,gS,hO
q=0
eD=m.G0
eE=m.G4
if eD-eE<65536{goto U
}
eF=m.G0
b=eF-976
m.G0=b
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+664)= -1
ag=l0+804
ca=36
cb=0
cc= *_i32(a,uint32(ag))
eG=int32(*_u8(a,uint32(ag)+62))
cd=int32(*_u8(a,uint32(eG)+uint32(_consts[36])))
ce=cd&ca
cf= *_i32(a,uint32(cc+ce<<2))
if cf==cb{goto V
}
eH= *_i32(a,uint32(ag)+4)
eI= *_i32(a,uint32(ag)+8)
aY=ce
cg=cf
ch=cb
W:eJ=int32(*_u8(a,uint32(aY+eH)))
if eJ==ca{a1=cg
goto B
}
aZ=0
a0=(aY+1)&cd
ci= *_i32(a,uint32(cc+a0<<2))
if ci==aZ{a1=aZ
goto B
}
eK=int32(*_u8(a,uint32(a0+eI)))
cj=ch+1
if uint32(cj&255)<=uint32(eK){aY=a0
cg=ci
ch=cj
goto W
}
a1=aZ
B:f=a1
X: *_i32(a,uint32(b)+268)=0
if f!=0{goto Y
}
dy=q
Z:aK=dy
aL=0
w: *_i32(a,uint32(b)+668)=128
fy= *_i32(a,uint32(e)+216)
fz=Fn14026(m,fy,b+528,b+668)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
if fz!=0{goto aa
}
dz=int32(*_u16(a,uint32(b)+528))
if dz==2{goto ab
}
dA=4
ac:fF=Fn25400(m,dz,b+528|dA,b+272,255)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if fF!=0{goto ad
}
dB=0
bL=dB
bM=b+272
bN=dB
C:aM=bN
bO=bL
aN=bM
bP=aL
ac=aK
D:if aM!=0{goto ae
}
bQ=0
dC=int32(*_u8(a,uint32(e)+459))
if 2<=uint32((dC-1)&255){goto af
}
dF=dC
ag:dG=dF
ah:fJ=Fn24324(m,l0,e)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
dH=Fn25267(m,l0,dG,aN,0,fJ,b+268)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
if dH!=0{goto ai
}
fN= *_i32(a,uint32(b)+268)
dI= *_i32(a,uint32(fN))
if dI!=0{goto aj
}
dP=0
ak:fV=Fn25408(m,dP,b+672,256)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
*_i32(a,uint32(b)+16)=fV
Fn24486(m,l0,8626972,b+16)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
t=30
u=bQ
d:hw= *_i32(a,uint32(b)+268)
if hw!=0{goto al
}
am:if u==0{goto an
}
aW=0
hF=int32(*_u8(a,uint32(e)+441))
if hF&8==aW{aX=aW
goto x
}
hG=int32(*_u8(a,uint32(l0)+1074))
if hG&1==0{aX=aW
goto x
}
b3=0
if e==b3{af=b3
goto o
}
eq= *_i32(a,uint32(e+4)+192)
if eq==0{af=b3
goto o
}
b4=eq
ao:hH= *_i32(a,uint32(b4))
b5= *_i32(a,uint32(hH)+4)
b6=base.B2i32(b5&10==2)
if b5&10==2{af=b6
goto o
}
if b5&1!=0{af=b6
goto o
}
er= *_i32(a,uint32(b4)+4)
if er!=0{b4=er
goto ao
}
af=b6
o:if af!=0{aX=aW
goto x
}
hI= *_i32(a,uint32(e+12))
hJ=Fn25323(m,l0,hI,e,1)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
aX=hJ
x:hL= *_i32(a,uint32(e)+440)
*_i32(a,uint32(e)+440)=hL& -65
eB= *_i64(a,uint32(l0)+760)
if eB<=0{goto ap
}
eC=eB
aq:Fn24766(m,l0,eC,9)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
es=aX
ar:b7= *_i32(a,uint32(b)+664)
et=base.B2i32(b7!= -1)
if et&et!=0{goto as
}
at:m.G0=b+976
return es
U:base.Wasm_trap_unreachable()
for{}
V:f=0
goto X
E:aM=do
bO=1
aN=dp
bP=q
ac=q
goto D
Y:ck=Fn37997(m,f)
a=m.M
if uint32(ck)<2{aK=q
aL=q
goto w
}
cl=int32(*_u8(a,uint32(f)))
if cl==58{goto au
}
if cl!=91{goto av
}
cV=f+1
cW=93
cX=Fn37989(m,cV,cW)
a=m.M
e8=int32(*_u8(a,uint32(cX)))
if e8==cW{goto aw
}
bx=0
ax:if bx==0{goto ay
}
by=cV
bz=bx
az:Q=by
cY=bz
R=bz-by
aA:bA=0
cZ=58
c0=Fn37989(m,cY,cZ)
a=m.M
e9=int32(*_u8(a,uint32(c0)))
if e9==cZ{goto aB
}
bB=bA
aC:if bB==0{w=q
S=Q
x=bA
C=R
goto i
}
*_i32(a,uint32(b)+668)=bB+1
c1=b+668
c2=b+272
ev=0
*_i64(a,uint32(c2))=ev
c3=8
c4= *_i32(a,uint32(c1))
c5=int32(*_u8(a,uint32(c4)))
if uint32((c5-58)&255)<246{bC=c3
goto F
}
c6=int32(*_u8(a,uint32(c5)+uint32(_consts[37])))
if c6==0{bC=c3
goto F
}
c7=c6
aH=c4+1
b8=ev
aD:ew=base.I64_extend_i32_u(c7)&15
hR=base.I64_div_s(65535-ew,int64(10))
if hR<b8{goto aE
}
ex=b8*10+ew
c8=int32(*_u8(a,uint32(aH)))
if uint32((c8-58)&255)<246{goto aF
}
c9=int32(*_u8(a,uint32(c8)+uint32(_consts[37])))
if c9!=0{c7=c9
aH=aH+1
b8=ex
goto aD
}
aF: *_i32(a,uint32(c1))=aH
*_i64(a,uint32(c2))=ex
bC=0
F:da=bC
aG:if da!=0{w=q
S=Q
x=bA
C=R
goto i
}
Z=int32(*_u16(a,uint32(b)+272))
db=b+668
dc= *_i32(a,uint32(db))
fa=int32(*_u8(a,uint32(dc)))
if fa==45{goto aH
}
dd=5
aI:if dd!=0{goto aJ
}
de=b+668
df=b+928
ey=0
*_i64(a,uint32(df))=ey
dg=8
dh= *_i32(a,uint32(de))
di=int32(*_u8(a,uint32(dh)))
if uint32((di-58)&255)<246{bD=dg
goto G
}
dj=int32(*_u8(a,uint32(di)+uint32(_consts[37])))
if dj==0{bD=dg
goto G
}
dk=dj
aI=dh+1
b9=ey
aK:ez=base.I64_extend_i32_u(dk)&15
hS=base.I64_div_s(65535-ez,int64(10))
if hS<b9{goto aL
}
eA=b9*10+ez
dl=int32(*_u8(a,uint32(aI)))
if uint32((dl-58)&255)<246{goto aM
}
dm=int32(*_u8(a,uint32(dl)+uint32(_consts[37])))
if dm!=0{dk=dm
aI=aI+1
b9=eA
goto aK
}
aM: *_i32(a,uint32(de))=aI
*_i64(a,uint32(df))=eA
bD=0
G:dn=bD
aN:if dn!=0{goto aO
}
fb=int32(*_u16(a,uint32(b)+928))
w=Z
S=Q
x=fb
C=R
i:T=65535
fc=base.B2i32(uint32(x&T)<uint32(w&T))
if uint32(x&T)<uint32(w&T){goto aP
}
bE=x
aQ:if uint32(x&T)<uint32(w&T){goto aR
}
bF=w
aS:if C==0{aK=bF
aL=bE
goto w
}
bG=S
bH=bF
bI=bE
D=C
aT:do=30
dp=0
bJ=Fn24335(m,l0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if 49<uint32(D){goto E
}
if bJ==0{goto E
}
dq=0
dr=base.B2i32(D==dq)
if dr==dq{goto aU
}
aV:aa=0
*_u8(a,uint32(b+672+D))=uint8(aa)
fe= *_i32(a,uint32(bJ))
g=bJ+16
ff=int32(*_u16(a,uint32(g)))
if ff!=2{ab=aa
goto p
}
ds=int32(*_u8(a,uint32(g)+8))
if ds&254==252{goto aW
}
dt=int32(*_u8(a,uint32(g)+9))
bK=dt&192|ds<<8
if bK!=0{goto aX
}
fg=int32(*_u8(a,uint32(g)+22))
fh=int32(*_u8(a,uint32(g)+21))
fi=int32(*_u8(a,uint32(g)+20))
fj=int32(*_u8(a,uint32(g)+19))
fk=int32(*_u8(a,uint32(g)+18))
fl=int32(*_u8(a,uint32(g)+17))
fm=int32(*_u8(a,uint32(g)+16))
fn=int32(*_u8(a,uint32(g)+15))
fo=int32(*_u8(a,uint32(g)+14))
fp=int32(*_u8(a,uint32(g)+13))
fq=int32(*_u8(a,uint32(g)+12))
fr=int32(*_u8(a,uint32(g)+10))
fs=int32(*_u8(a,uint32(g)+11))
if fg|(fh|(fi|(fj|(fk|(fl|(fm|(fn|(fo|(fp|(fq|(fr|fs)))))))))))|dt!=0{ab=aa
goto p
}
ft=int32(*_u8(a,uint32(g)+23))
if ft!=1{ab=aa
goto p
}
ab=4
p:aJ=ab
y:fu= *_i32(a,uint32(e)+448)
fv=Fn24675(m,fe,aJ,fu,b+672,b+272,255)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
switch fv{case 0:goto aY
case 1:du=do
dv=dp
dw=q
dx=q
goto H
case 2:goto I
default:aK=bH
aL=bI
goto w
}
ay:dy=0
goto Z
au:cm=0
Q=cm
cY=f
R=cm
goto aA
av:cn=58
co=Fn37989(m,f,cn)
a=m.M
eL=int32(*_u8(a,uint32(co)))
if eL==cn{goto aZ
}
a2=0
a0:if a2==0{goto a1
}
a3=b+528|8
F=0
eM=m.G0
h=eM-16
m.G0=h
switch int32(1){case 0:goto a2
case 1:goto a3
default:c= -1
}
b:m.G0=h+16
if c!=1{by=f
bz=a2
goto az
}
e7=Fn37997(m,f)
a=m.M
w=q
S=f
x=0
C=e7
goto i
aZ:a2=co
goto a0
a1:cp=0
bG=f
bH=cp
bI=cp
D=ck
goto aT
a3:eu=0
*_i64(a,uint32(h)+8)=eu
*_i64(a,uint32(h))=eu
al=int32(*_u8(a,uint32(f)))
if al==0{c=al
goto b
}
if al==58{goto a4
}
cw=f
a5:d=cw
bb=al
r=F
i=F
a6:cx=255
cy=bb&cx
l=r+h
if uint32((bb-48)&cx)<10{goto J
}
j=0
switch cy-46{case 0:o=j
p=d
s=i
goto c
default:c=j
goto b
case 12:goto a7
case 19,20,21,22,23,24,51,52,53,54,55,56:goto J
}
a2:a4=0
*_u8(a,uint32(h))=uint8(a4)
cq=int32(*_u8(a,uint32(f)))
if cq==a4{c=a4
goto b
}
ah=cq
cr=F
a5=f+1
ai=F
G=h
H=F
a8:if uint32((ah-48)&255)<=9{goto a9
}
a6=0
if ah&255!=46{c=a6
goto b
}
if ai==0{c=a6
goto b
}
if H==4{c=a6
goto b
}
a7=0
*_u8(a,uint32(G)+1)=uint8(a7)
a8=a7
a9=G+1
ak=H
ba=a7
K:cv=int32(*_u8(a,uint32(a5)))
if cv!=0{ah=cv
cr=a8
a5=a5+1
ai=ba
G=a9
H=ak
goto a8
}
if ak<4{c=0
goto b
}
eN= *_i32(a,uint32(h))
*_i32(a,uint32(a3))=eN
c=1
goto b
a9:V=0
cs=cr&255
if base.B2i32(cs==V)&base.B2i32(ai!=V)!=0{c=V
goto b
}
ct=255
aj=cs*10+ah&ct-48
if uint32(ct)<uint32(aj){c=V
goto b
}
*_u8(a,uint32(G))=uint8(aj)
if ai!=0{a8=aj
a9=G
ak=H
ba=1
goto K
}
if 3<H{c=V
goto b
}
cu=1
a8=aj
a9=G
ak=H+cu
ba=cu
goto K
q:hP= *_i64(a,uint32(h)+8)
*_i64(a,uint32(a3)+8)=hP
hQ= *_i64(a,uint32(h))
*_i64(a,uint32(a3))=hQ
c=1
goto b
j:c=0
goto b
a4:eO=int32(*_u8(a,uint32(f)+1))
if eO!=58{goto j
}
cw=f+1
goto a5
r:if P!=0{goto ba
}
if B==16{goto q
}
goto j
bb:B=r
P=r+h
goto r
k:if 14<uint32(r){goto j
}
e0=int32(uint32(O)>>8)
*_u8(a,uint32(l))=uint8(e0)
*_u8(a,uint32(l+1))=uint8(O)
B=r+2
P=Y
goto r
s:O=aB
Y=l
goto k
c:if 12<uint32(r){c=o
goto b
}
X=0
eY=m.G0
bl=eY-16
*_u8(a,uint32(bl)+12)=uint8(X)
cI=int32(*_u8(a,uint32(p)))
if cI==X{v=X
goto e
}
bm=p+1
cJ=X
L=X
N=bl+12
av=F
aw=cI
bc:if uint32((aw-48)&255)<=9{goto bd
}
az=0
if av==az{v=az
goto e
}
if aw!=46{v=az
goto e
}
if L==4{v=az
goto e
}
bn=0
*_u8(a,uint32(N)+1)=uint8(bn)
bo=bn
aA=L
bp=N+1
bq=bn
L:cM=int32(*_u8(a,uint32(bm)))
if cM!=0{bm=bm+1
cJ=bo
L=aA
N=bp
av=bq
aw=cM
goto bc
}
if aA<4{v=0
goto e
}
eZ= *_i32(a,uint32(bl)+12)
*_i32(a,uint32(l))=eZ
v=1
e:if v==0{c=o
goto b
}
B=r+4
P=s
goto r
be:if cF!=46{c=j
goto b
}
o=j
p=W
s=l
goto c
l:if 14<uint32(r){goto j
}
eX=int32(uint32(I)>>8)
*_u8(a,uint32(l))=uint8(eX)
*_u8(a,uint32(l+1))=uint8(I)
cG=r+2
cH=int32(*_u8(a,uint32(J)))
if cH!=0{d=J
bb=cH
r=cG
i=K
goto a6
}
B=cG
P=K
goto r
a7:if i!=0{c=j
goto b
}
ap=int32(*_u8(a,uint32(d)+1))
if ap==0{goto bb
}
W=d+1
if uint32((ap-48)&255)<10{goto M
}
switch ap&255-46{case 0:o=j
p=W
s=l
goto c
default:c=j
goto b
case 19,20,21,22,23,24,51,52,53,54,55,56:goto M
}
J:eP=int32(*_u8(a,uint32(cy)+uint32(_consts[37])))
bc=eP&15
am=int32(*_u8(a,uint32(d)+1))
if am==0{O=bc
Y=i
goto k
}
if uint32((am-48)&255)<10{goto bf
}
cz=0
switch am&255-46{case 0:o=cz
p=d
s=i
goto c
default:c=cz
goto b
case 12:I=bc
J=d+2
K=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
bf:eQ=int32(*_u8(a,uint32(am)+uint32(_consts[37])))
bd=eQ&15|bc<<4
an=int32(*_u8(a,uint32(d)+2))
if an==0{O=bd
Y=i
goto k
}
if uint32((an-48)&255)<10{goto bg
}
cA=0
switch an&255-46{case 0:o=cA
p=d
s=i
goto c
default:c=cA
goto b
case 12:I=bd
J=d+3
K=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
bg:eR=int32(*_u8(a,uint32(an)+uint32(_consts[37])))
be=eR&15|bd<<4
ao=int32(*_u8(a,uint32(d)+3))
if ao==0{O=be
Y=i
goto k
}
if uint32((ao-48)&255)<10{goto bh
}
cB=0
switch ao&255-46{case 0:o=cB
p=d
s=i
goto c
default:c=cB
goto b
case 12:I=be
J=d+4
K=i
goto l
case 19,20,21,22,23,24,51,52,53,54,55,56:}
bh:eS=int32(*_u8(a,uint32(ao)+uint32(_consts[37])))
cC=eS&15|be<<4
bf=int32(*_u8(a,uint32(d)+4))
if bf==0{O=cC
Y=i
goto k
}
bg=0
if uint32((bf-48)&255)<10{c=bg
goto b
}
cD=bf&255
if cD==58{goto bi
}
if cD==46{o=bg
p=d
s=i
goto c
}
c=bg
goto b
bi:I=cC
J=d+5
K=i
goto l
M:eT=int32(*_u8(a,uint32(ap)+uint32(_consts[37])))
bh=eT&15
aq=int32(*_u8(a,uint32(d)+2))
if aq==0{aB=bh
goto s
}
if uint32((aq-48)&255)<10{goto N
}
switch aq&255-46{case 0:o=j
p=W
s=l
goto c
default:c=j
goto b
case 12:goto bj
case 19,20,21,22,23,24,51,52,53,54,55,56:goto N
}
t:I=at
J=au
K=l
goto l
bj:at=bh
au=d+3
goto t
N:eU=int32(*_u8(a,uint32(aq)+uint32(_consts[37])))
bi=eU&15|bh<<4
ar=int32(*_u8(a,uint32(d)+3))
if ar==0{aB=bi
goto s
}
if uint32((ar-48)&255)<10{goto bk
}
switch ar&255-46{case 0:o=j
p=W
s=l
goto c
default:c=j
goto b
case 12:goto bl
case 19,20,21,22,23,24,51,52,53,54,55,56:}
bk:eV=int32(*_u8(a,uint32(ar)+uint32(_consts[37])))
bj=eV&15|bi<<4
as=int32(*_u8(a,uint32(d)+4))
if as==0{aB=bj
goto s
}
if uint32((as-48)&255)<10{goto O
}
switch as&255-46{case 0:o=j
p=W
s=l
goto c
default:c=j
goto b
case 12:goto bm
case 19,20,21,22,23,24,51,52,53,54,55,56:goto O
}
bl:at=bi
au=d+4
goto t
O:eW=int32(*_u8(a,uint32(as)+uint32(_consts[37])))
cE=eW&15|bj<<4
bk=int32(*_u8(a,uint32(d)+5))
if bk==0{aB=cE
goto s
}
if uint32((bk-48)&255)<10{c=j
goto b
}
cF=bk&255
if cF!=58{goto be
}
at=cE
au=d+6
goto t
bm:at=bj
au=d+5
goto t
bd:ax=0
cK=cJ&255
if av&base.B2i32(cK==ax)!=0{v=ax
goto e
}
ay=aw+cK*10-48
if 255<uint32(ay){v=ax
goto e
}
*_u8(a,uint32(N))=uint8(ay)
if av!=0{bo=ay
aA=L
bp=N
bq=1
goto L
}
if 3<L{v=ax
goto e
}
cL=1
bo=ay
aA=L+cL
bp=N
bq=cL
goto L
ba:if B==16{goto j
}
br=B+h-P
if br<=0{goto q
}
cN=br&3
bs=B+h
if uint32(P-bs)<=4294967292{goto bn
}
bu=1
bo:bv=h-bu+16
cT=cN
aG=bs-bu
bp:e5=int32(*_u8(a,uint32(aG)))
*_u8(a,uint32(bv))=uint8(e5)
e6=0
*_u8(a,uint32(aG))=uint8(e6)
bw=1
cU=cT-bw
if cU!=0{bv=bv-bw
cT=cU
aG=aG-bw
goto bp
}
goto q
bn:aC= -1
bq:aD=aC+h
aE=aC+(bs-4)
cO=4
cP=aE+cO
e1=int32(*_u8(a,uint32(cP)))
*_u8(a,uint32(aD+16))=uint8(e1)
aF=0
*_u8(a,uint32(cP))=uint8(aF)
cQ=aE+3
e2=int32(*_u8(a,uint32(cQ)))
*_u8(a,uint32(aD+15))=uint8(e2)
*_u8(a,uint32(cQ))=uint8(aF)
cR=aE+2
e3=int32(*_u8(a,uint32(cR)))
*_u8(a,uint32(aD+14))=uint8(e3)
*_u8(a,uint32(cR))=uint8(aF)
cS=aE+1
e4=int32(*_u8(a,uint32(cS)))
*_u8(a,uint32(aD+13))=uint8(e4)
*_u8(a,uint32(cS))=uint8(aF)
bt=aC-cO
if br&2147483644+bt!= -1{aC=bt
goto bq
}
if cN==0{goto q
}
bu=0-bt
goto bo
aw:bx=cX
goto ax
aB:bB=c0
goto aC
aE:da=7
goto aG
aH: *_i32(a,uint32(db))=dc+1
dd=0
goto aI
aJ:w=Z
S=Q
x=Z
C=R
goto i
aL:dn=7
goto aN
aO:w=Z
S=Q
x=Z
C=R
goto i
aP:bE=0
goto aQ
aR:bF=0
goto aS
a:return 0
aU:base.MemoryCopy(m,b+672,bG,D)
goto aV
H:aM=du
bO=1
aN=dv
bP=dw
ac=dx
goto D
I:du=0
dv=b+272
dw=bI
dx=bH
goto H
aY:if dr==0{goto br
}
bs:fx=0
*_u8(a,uint32(b+272+D))=uint8(fx)
goto I
aW:aJ=3
goto y
aX:if bK==65152{goto bt
}
if bK!=65216{ab=aa
goto p
}
aJ=2
goto y
bt:aJ=1
goto y
br:base.MemoryCopy(m,b+272,bG,D)
goto bs
aa:fB= *(*int32)(unsafe.Add(a,_consts[9]))
fC=Fn25408(m,fB,b+672,256)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
*_i32(a,uint32(b)+256)=fC
Fn24486(m,l0,8629793,b+256)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
bL=1
bM=0
bN=30
goto C
ab:dA=8
goto ac
ad:bL=1
bM=0
bN=30
goto C
ae:t=aM
u=0
goto d
af:if l0==0{goto bu
}
dD=1
fH= *_i32(a,uint32(l0)+20)
fI=int32(*_u16(a,uint32(fH)+488))
if fI&dD!=0{goto bv
}
dE=dD
bw:dF=dE
goto ag
bu:dG=1
goto ah
bv:dE=3
goto bw
ai: *_i32(a,uint32(b)+240)=aN
Fn24486(m,l0,8631861,b+240)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
t=dH
u=bQ
goto d
bx:if l0==0{goto m
}
fY=int32(*_u8(a,uint32(l0)+1075))
if fY&64==0{goto m
}
dQ= *_i32(a,uint32(l0)+2064)
if dQ!=0{goto by
}
f1= *(*int32)(unsafe.Add(a,_consts[34]))
if f1<=0{goto m
}
bz:f2=int32(*_u8(a,uint32(l1)+152))
f3= *_i32(a,uint32(f2<<2)+uint32(_consts[35]))
*_i32(a,uint32(b)+224)=f3
Fn24498(m,l0,8512364,b+224)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
m:dR= *_i32(a,uint32(b)+664)
dS= *_i32(a,uint32(y)+16)
if dS!=0{goto bA
}
bB:f6= *_i32(a,uint32(y)+16)
*_i32(a,uint32(b)+668)=f6
dT=65535
bS=bP&dT
if uint32(bS)<uint32(ac&dT){goto bC
}
dU=bO
bD:ad=ac
bE:dV=65535
aR=ad&dV
dW=8
f7=(aR<<(uint(dW)%32)|int32(uint32(aR)>>(uint(dW)%32)))&dV
*_u16(a,uint32(b)+530)=uint16(f7)
f8= *_i32(a,uint32(b)+668)
f9=Fn14020(m,dR,b+528,f8)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if f9==0{bV=ad
goto P
}
bT= *(*int32)(unsafe.Add(a,_consts[9]))
if base.B2i32(bT==4)&dU!=0{goto bF
}
if uint32(bT-4)<=4294967293{goto bG
}
if bS==aR{goto bH
}
bU=ad+1
if uint32(bU&65535)<=uint32(bS){ad=bU
goto bE
}
bV=bU
P: *_i32(a,uint32(b)+668)=128
gs=Fn14026(m,dR,b+528,b+668)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if gs!=0{goto bI
}
if l0!=0{goto bJ
}
gL= *_i32(a,uint32(b)+664)
gM=Fn14021(m,gL,1)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
if gM!=0{goto Q
}
n:U=0
*_i64(a,uint32(b)+967)=U
*_i64(a,uint32(b)+960)=U
*_i64(a,uint32(b)+952)=U
*_i64(a,uint32(b)+944)=U
*_i64(a,uint32(b)+936)=U
*_i64(a,uint32(b)+928)=U
Fn25264(m,y,b+928,47)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
bW= *_i32(a,uint32(e)+440)
if bW&1056==32{goto bK
}
d1=bW
bL:bX=int32(*_u16(a,uint32(b)+528))
bY=int32(*_u16(a,uint32(b)+530))
ae=l2
bM:if ae|d1&1024==0{goto R
}
if ae==1{goto bN
}
switch bX-1{case 0,1:goto bO
default:}
R:ed=2
ee=ae+1
if ee!=ed{ae=ee
goto bM
}
aV=ed
z: *_i32(a,uint32(l1)+136)=aV
if l0==0{goto f
}
ef=int32(*_u8(a,uint32(l1)+152))
if ef==30{goto f
}
gX=int32(*_u8(a,uint32(l0)+1075))
if gX&64==0{goto f
}
eg= *_i32(a,uint32(l0)+2064)
if eg!=0{goto bP
}
g0= *(*int32)(unsafe.Add(a,_consts[34]))
if g0<=0{goto f
}
bQ: *_i32(a,uint32(b)+36)=9184657
g1= *_i32(a,uint32(ef<<2)+uint32(_consts[35]))
*_i32(a,uint32(b)+32)=g1
Fn24498(m,l0,9158798,b+32)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
f:g3=30
*_u8(a,uint32(l1)+152)=uint8(g3)
eh=1
ei=0
g4=m.G0
n=g4-16
m.G0=n
*_i32(a,uint32(n)+12)=ei
Fn24300(m,l0,e,eh)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6= *(*int32)(unsafe.Add(a,_consts[38]))
k=m.T0[g6].(func(*base.Module,int32,int32)int32)(m,1,320)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if k==0{goto bR
}
g8=3
*_u8(a,uint32(k)+316)=uint8(g8)
g9= *_i32(a,uint32(b+664))
*_i32(a,uint32(k)+160)=g9
ha=int32(*_u8(a,uint32(k)+317))
hb=ha&249|2
*_u8(a,uint32(k)+317)=uint8(hb)
ej=Fn24308(m,n+12,27920784,k)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
ek= *_i32(a,uint32(n)+12)
if ej!=0{em=ej
en=ek
goto S
}
Fn24309(m,l0,e,1,ek)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
b1=l0+1096
Fn25425(m,b1)
a=m.M
hT= *_i64(a,uint32(b1)+8)
*_i64(a,uint32(k)+272)=hT
hU= *_i64(a,uint32(b1))
*_i64(a,uint32(k)+264)=hU
he= *_i32(a,uint32(k)+160)
*_i32(a,uint32(e+220))=he
hf= *_i32(a,uint32(n)+12)
Fn24352(m,hf,l0)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
E=0
if l0==E{A=E
goto g
}
hh=int32(*_u8(a,uint32(l0)+1075))
if hh&64==0{A=E
goto g
}
el= *_i32(a,uint32(l0)+2064)
if el!=0{goto bS
}
bT:b2= *_i32(a,uint32(n)+12)
if b2==0{A=E
goto g
}
hj= *_i32(a,uint32(b2))
hk= *_i32(a,uint32(hj)+8)
if hk<=0{A=E
goto g
}
hl= *_i32(a,uint32(k)+160)
hm=int32(*_u16(a,uint32(k)+258))
*_i32(a,uint32(n)+8)=hm
*_i32(a,uint32(n)+4)=k+210
*_i32(a,uint32(n))=hl
Fn24491(m,l0,b2,9094528,n)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
A=E
g:m.G0=n+16
if A!=0{goto bU
}
*_i32(a,uint32(b)+664)= -1
t=0
u=eh
goto d
aj:y=dI
bV:aO=Fn24324(m,l0,e)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP=m.G0
z=fP-144
m.G0=z
fQ= *_i32(a,uint32(y)+4)
*_i32(a,uint32(z))=fQ
bR=6
if aO==bR{goto bW
}
dJ=5
bX:if aO==3{goto bY
}
dK=dJ
bZ: *_i32(a,uint32(z)+4)=dK
dL=6
if aO!=dL{goto b0
}
dM=0
b1:if aO==3{goto b2
}
dN=dM
b3: *_i32(a,uint32(z)+8)=dN
aP= *_i32(a,uint32(y)+16)
*_i32(a,uint32(z)+12)=aP
if uint32(aP)<=128{goto b4
}
aQ=100
b5:m.G0=z+144
if aQ==0{goto bx
}
if aQ==27{t=aQ
u=bQ
goto d
}
dO= *_i32(a,uint32(y)+28)
if dO!=0{y=dO
goto bV
}
fU= *(*int32)(unsafe.Add(a,_consts[9]))
dP=fU
goto ak
bW:dJ=bR
goto bX
bY:dK=bR
goto bZ
b0:dM=17
goto b1
b2:dN=dL
goto b3
b4:if aP!=0{goto b6
}
b7:fS=Fn24348(m,l0,z,b+664)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
aQ=fS
goto b5
b6:fR= *_i32(a,uint32(y)+24)
base.MemoryCopy(m,z+16,fR,aP)
goto b7
by:fZ= *_i32(a,uint32(dQ)+4)
if fZ<=0{goto m
}
f0= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<f0{goto bz
}
goto m
bA:f5= *_i32(a,uint32(y)+24)
base.MemoryCopy(m,b+528,f5,dS)
goto bB
u:t=30
u=0
goto d
bC:bV=ac
goto P
bF:if l0==0{goto A
}
gb=int32(*_u8(a,uint32(l0)+1075))
if gb&64==0{goto A
}
dX= *_i32(a,uint32(l0)+2064)
if dX!=0{goto b8
}
b9:gd=Fn25408(m,4,b+672,256)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
*_i32(a,uint32(b)+196)=gd
*_i32(a,uint32(b)+192)=aR
Fn24489(m,l0,8629112,b+192)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
A: *_i32(a,uint32(b)+668)=128
gg= *_i32(a,uint32(e)+216)
gh=Fn14026(m,gg,b+528,b+668)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if gh==0{dU=0
goto bD
}
gj= *(*int32)(unsafe.Add(a,_consts[9]))
gk=Fn25408(m,gj,b+672,256)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
*_i32(a,uint32(b)+176)=gk
Fn24486(m,l0,8629793,b+176)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
goto u
b8:gc= *_i32(a,uint32(dX)+4)
if gc<=0{goto A
}
goto b9
bG:gn=Fn25408(m,bT,b+672,256)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
*_i32(a,uint32(b)+212)=gn
*_i32(a,uint32(b)+208)=ad&65535
Fn24486(m,l0,8629578,b+208)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
goto u
bH:Fn24486(m,l0,8533811,0)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
goto u
bI:gu= *(*int32)(unsafe.Add(a,_consts[9]))
gv=Fn25408(m,gu,b+672,256)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
*_i32(a,uint32(b)+160)=gv
Fn24486(m,l0,8629793,b+160)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto u
Q:hs= *(*int32)(unsafe.Add(a,_consts[9]))
ht=Fn25408(m,hs,b+672,256)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
*_i32(a,uint32(b)+128)=ht
Fn24486(m,l0,8626972,b+128)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
t=30
u=0
goto d
bJ:gy=int32(*_u8(a,uint32(l0)+1075))
if gy&64==0{goto v
}
dY= *_i32(a,uint32(l0)+2064)
if dY!=0{goto ca
}
gB= *(*int32)(unsafe.Add(a,_consts[34]))
if gB<=0{goto v
}
cb: *_i32(a,uint32(b)+144)=bV&65535
Fn24498(m,l0,9096526,b+144)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
v:gD= *_i32(a,uint32(b)+664)
gE=Fn14021(m,gD,1)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if gE!=0{goto Q
}
gG=int32(*_u8(a,uint32(l0)+1075))
if gG&64==0{goto n
}
dZ= *_i32(a,uint32(l0)+2064)
if dZ!=0{goto cc
}
gJ= *(*int32)(unsafe.Add(a,_consts[34]))
if gJ<=0{goto n
}
cd:Fn24498(m,l0,8468333,0)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
goto n
ca:gz= *_i32(a,uint32(dY)+4)
if gz<=0{goto v
}
gA= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<gA{goto cb
}
goto v
cc:gH= *_i32(a,uint32(dZ)+4)
if gH<=0{goto n
}
gI= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<gI{goto cd
}
goto n
bK:d0=bW|1024
*_i32(a,uint32(e)+440)=d0
d1=d0
goto bL
ce:aV=1
goto z
cf:d6=65535
d7=bY&d6
d8=8
d9=(d7<<(uint(d8)%32)|int32(uint32(d7)>>(uint(d8)%32)))&d6
aT=0
cg:bZ=b+672+aT
b0=int32(*_u8(a,uint32(b+928+aT)))
if b0!=46{goto ch
}
ea=44
ci: *_u8(a,uint32(bZ))=uint8(ea)
aT=aT+1
goto cg
bN:if bX==1{goto cf
}
aV=2
goto z
bO:d2=8
if ae!=0{goto R
}
*_i32(a,uint32(b)+124)=(bY<<(uint(d2)%32)|int32(uint32(bY)>>(uint(d2)%32)))&65535
*_i32(a,uint32(b)+112)=24602709
d3=1
if bX==d3{goto cj
}
d4=2
ck: *_i32(a,uint32(b)+116)=d4
*_i32(a,uint32(b)+120)=b+928
aS=Fn24833(m,l0,l1,8390776,b+112)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
if aS==0{goto cl
}
if uint32(aS)<=101{goto cm
}
d5=8646096
cn: *_i32(a,uint32(b)+96)=d5
Fn24486(m,l0,8628273,b+96)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
t=aS
u=0
goto d
cj:d4=d3
goto ck
cl:aV=0
goto z
cm:gQ= *_i32(a,uint32(aS<<2)+uint32(_consts[39]))
d5=gQ
goto cn
co:eb=0
*_u8(a,uint32(bZ))=uint8(eb)
*_i32(a,uint32(b)+80)=int32(uint32(d9)>>8)
*_i32(a,uint32(b)+84)=d9&255
gS=Fn24725(m,bZ,20,9095480,b+80)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
*_i32(a,uint32(b)+64)=24602714
*_i32(a,uint32(b)+68)=b+672
aU=Fn24833(m,l0,l1,8612938,b- -64)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if aU==0{goto ce
}
if uint32(aU)<=101{goto cp
}
ec=8646096
cq: *_i32(a,uint32(b)+48)=ec
Fn24486(m,l0,8628306,b+48)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
t=aU
u=eb
goto d
ch:if b0==0{goto co
}
ea=b0
goto ci
cp:gV= *_i32(a,uint32(aU<<2)+uint32(_consts[39]))
ec=gV
goto cq
bP:gY= *_i32(a,uint32(eg)+4)
if gY<=0{goto f
}
gZ= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<gZ{goto bQ
}
goto f
S:ho= *(*int32)(unsafe.Add(a,_consts[40]))
m.T0[ho].(func(*base.Module,int32))(m,en)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
*_i32(a,uint32(n)+12)=0
hq= *(*int32)(unsafe.Add(a,_consts[40]))
m.T0[hq].(func(*base.Module,int32))(m,k)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
A=em
goto g
bR:em=27
en=ei
goto S
bS:hi= *_i32(a,uint32(el)+4)
if hi<=0{A=E
goto g
}
goto bT
bU:t=A
u=0
goto d
al:Fn25249(m,l0,b+268)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
goto am
an:if l0==0{goto h
}
eo=int32(*_u8(a,uint32(l1)+152))
if eo==0{goto h
}
hy=int32(*_u8(a,uint32(l0)+1075))
if hy&64==0{goto h
}
ep= *_i32(a,uint32(l0)+2064)
if ep!=0{goto cr
}
hB= *(*int32)(unsafe.Add(a,_consts[34]))
if hB<=0{goto h
}
cs: *_i32(a,uint32(b)+4)=9237888
hC= *_i32(a,uint32(eo<<2)+uint32(_consts[35]))
*_i32(a,uint32(b))=hC
Fn24498(m,l0,9158798,b)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
h:hE=0
*_u8(a,uint32(l1)+152)=uint8(hE)
es=t
goto ar
cr:hz= *_i32(a,uint32(ep)+4)
if hz<=0{goto h
}
hA= *(*int32)(unsafe.Add(a,_consts[34]))
if 0<hA{goto cs
}
goto h
ap:eC=60000
goto aq
as:if e!=0{goto ct
}
T:hO=Fn14042(m,b7)
a=m.M
goto at
ct:Fn24762(m,l0,b7)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
goto T
goto T
}
func Fn29285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{b:=m.M
var aI,a,t,I,J,aJ,g,d,e,aK,aL,aM,aN,K,X,Y int32
var Z,c,aO,aa,aP,aQ,aR,L,aS,N,O,ab,P,aT,aU,aV int32
var aW,aX,Q,ac,f,h,u,C,D,E,F,ad,G,ae,aY,aZ int32
var af,ag,H,ah,a0,a1,ai,aj,ak,a2,a3,a4,a5,al,a6,a7 int32
var am,a8,a9,an,ba,bb,ao,bc,bd,v,be,w,bf,bg,bh,n int32
var o,ap,bi,bj,bk,bl,bm,bn,aq,bo,bp,bq,br,bs,bt,bu int32
var ar,bv,bw,bx,by,bz,bA,bB,bC,R,as,S,bD,bE,bF,bG int32
var bH,T,i,j,at,bI,bJ,au,bK,bL,av,bM,bN,aw,bO,bP int32
var x,bQ,y,bR,bS,bT,p,q,ax,bU,bV,bW,bX,bY,bZ,ay int32
var b0,b1,b2,b3,b4,b5,b6,az,b7,b8,b9,ca,cb,cc,cd,ce int32
var U,aA,V,cf,cg,ch,ci,cj,W,k,l,aB,ck,cl,aC,cm int32
var cn,aD,co,cp,aE,cq,cr,z,cs,A,ct,cu,cv,r,s,aF int32
var cw,cx,cy,cz,cA,cB,aG,cC,cD,cE,cF,cG,cH,cI,aH,cJ int32
var cK,cL,cM,cN,cO,cP,cQ,B int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a4,bg,bk,bm,bo,bq,bt,bv,bx,bA,bS,bW,bY,b0,b2,b5
_,_,_,_,_,_,_,_,_,_,_,_=b7,b9,cc,cu,cy,cA,cC,cE,cH,cJ,cL,cO
aI=m.G0
a=aI-48
m.G0=a
t= *(*int32)(unsafe.Add(b,uint32(l2)+4))
I= *(*int32)(unsafe.Add(b,uint32(l2)+12))
J=int32(*(*uint8)(unsafe.Add(b,uint32(l2)+8)))
aJ= *(*int32)(unsafe.Add(b,uint32(l2)))
g= *(*int32)(unsafe.Add(b,uint32(l3)))
*(*int32)(unsafe.Add(b,uint32(l5)))=g
d=l2- -64
e=l2+32
aK= *(*int32)(unsafe.Add(b,uint32(l0)+4048))
aL= *(*int32)(unsafe.Add(b,uint32(aK)))
aM=int32(*(*uint8)(unsafe.Add(b,uint32(aL)+155)))
if aM&128!=0{goto r
}
aN= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[41])))
K=aN
s:X=0
Y= *(*int32)(unsafe.Add(b,uint32(K)))
if Y== -1{c=X
goto g
}
Z= *(*int32)(unsafe.Add(b,uint32(K)+4))
if Z== -1{c=X
goto g
}
if Y!=16384{c=1
goto g
}
c=base.B2i32(Z!=16384)
g:if l4==0{goto h
}
if c!=0{goto h
}
aO= *(*int32)(unsafe.Add(b,uint32(l4)))
aa= *(*int32)(unsafe.Add(b,uint32(l4)+4))
*(*int32)(unsafe.Add(b,uint32(l6)))=aa
aP= *(*int32)(unsafe.Add(b,uint32(l4)+8))
*(*int32)(unsafe.Add(b,uint32(l7)))=aP
L=aa+aO
t: *(*int32)(unsafe.Add(b,uint32(a)+20))=L
if J&255==3{B=L
goto f
}
aS= *(*int32)(unsafe.Add(b,uint32(l5)))
*(*int32)(unsafe.Add(b,uint32(a)+16))=aS
N=2147483647
O=a+16
ab=0
if l8==ab{Q=ab
goto i
}
P=l8+0
aT=int32(*(*uint16)(unsafe.Add(b,uint32(P))))
aU=int32(*(*uint16)(unsafe.Add(b,uint32(O))))
if aT==aU{goto u
}
v:aX= *(*int32)(unsafe.Add(b,uint32(O)))
*(*int32)(unsafe.Add(b,uint32(P)))=aX
Q=0
i:if Q!=0{B=N
goto f
}
ac=16
f=l2+ac
h=int32(uint32(g)>>(uint(ac)%32))
if t==0{goto b
}
u= *(*int32)(unsafe.Add(b,uint32(t)))
if u==2147483647{goto b
}
C= *(*int32)(unsafe.Add(b,uint32(t)+4))
if C==2147483647{goto b
}
D= *(*int32)(unsafe.Add(b,uint32(t)+8))
if D==2147483647{goto b
}
E= *(*int32)(unsafe.Add(b,uint32(t)+12))
if E==2147483647{goto b
}
F= *(*int32)(unsafe.Add(b,uint32(t)+16))
if F<=u{goto b
}
if E<=u{goto b
}
if D<=u{goto b
}
if C<=u{goto b
}
if F==2147483647{goto b
}
ad=u<<1
G=E+(C-ad)
ae=C-E
if G^ae<0{goto w
}
aZ=base.I32_div_s(G,int32(2))
af=aZ
x:ag=base.I32_div_s(ae+af,G)
H=F-ad+D
ah=F-D
if H^ah<0{goto y
}
a1=base.I32_div_s(H,int32(2))
ai=a1
z:aj=base.I32_div_s(ah+ai,H)
if aj|ag==0{goto d
}
ak=2
a2=ag<<(uint(ak)%32)+h
*(*uint16)(unsafe.Add(b,uint32(a)+46))=uint16(a2)
a3=aj<<(uint(ak)%32)+g
*(*uint16)(unsafe.Add(b,uint32(a)+44))=uint16(a3)
*(*int32)(unsafe.Add(b,uint32(a)+40))=0
a4=Fn29288(m,l0,l1,a+44,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d:if 1<uint32(J&255){goto c
}
bC= *(*int32)(unsafe.Add(b,uint32(l5)))
*(*int32)(unsafe.Add(b,uint32(a)+12))=bC
R=a+12
as=0
if l8==as{T=as
goto j
}
S=l8+4
bD=int32(*(*uint16)(unsafe.Add(b,uint32(S))))
bE=int32(*(*uint16)(unsafe.Add(b,uint32(R))))
if bD==bE{goto A
}
B:bH= *(*int32)(unsafe.Add(b,uint32(R)))
*(*int32)(unsafe.Add(b,uint32(S)))=bH
T=0
j:if T!=0{B=N
goto f
}
i= *(*int32)(unsafe.Add(b,uint32(l5)))
*(*int32)(unsafe.Add(b,uint32(l3)))=i
j=int32(uint32(i)>>16)
at=j-2
*(*uint16)(unsafe.Add(b,uint32(a)+46))=uint16(at)
*(*uint16)(unsafe.Add(b,uint32(a)+44))=uint16(i)
*(*int32)(unsafe.Add(b,uint32(a)+40))=0
bI=Fn29288(m,l0,l1,a+44,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
au=j+2
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(au)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(i)
bK=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(j)
av=i-2
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(av)
bM=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+30))=uint16(j)
aw=i+2
*(*uint16)(unsafe.Add(b,uint32(a)+28))=uint16(aw)
bO=Fn29288(m,l0,l1,a+28,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if uint32(bK)<uint32(bI){goto C
}
x= -2
D:bQ=x+j
*(*uint16)(unsafe.Add(b,uint32(a)+26))=uint16(bQ)
if uint32(bO)<uint32(bM){goto E
}
y= -2
F:bR=i+y
*(*uint16)(unsafe.Add(b,uint32(a)+24))=uint16(bR)
bS=Fn29288(m,l0,l1,a+24,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if I<2{goto e
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(l5)+2)))
q=int32(*(*uint16)(unsafe.Add(b,uint32(l5))))
*(*int32)(unsafe.Add(b,uint32(a)+44))=0
ax=i&65535
if q==ax{goto k
}
if p&65535==j{goto k
}
bU=p+x
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(bU)
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(q)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(p)
bV=q+y
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(bV)
bW=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
e:if aJ==0{goto c
}
if J&255!=0{goto c
}
ce= *(*int32)(unsafe.Add(b,uint32(l5)))
*(*int32)(unsafe.Add(b,uint32(a)+8))=ce
U=a+8
aA=0
if l8==aA{W=aA
goto l
}
V=l8+8
cf=int32(*(*uint16)(unsafe.Add(b,uint32(V))))
cg=int32(*(*uint16)(unsafe.Add(b,uint32(U))))
if cf==cg{goto G
}
H:cj= *(*int32)(unsafe.Add(b,uint32(U)))
*(*int32)(unsafe.Add(b,uint32(V)))=cj
W=0
l:if W!=0{B=N
goto f
}
k= *(*int32)(unsafe.Add(b,uint32(l5)))
*(*uint16)(unsafe.Add(b,uint32(a)+44))=uint16(k)
l=int32(uint32(k)>>16)
aB=l-1
*(*uint16)(unsafe.Add(b,uint32(a)+46))=uint16(aB)
*(*int32)(unsafe.Add(b,uint32(a)+40))=0
ck=Fn29288(m,l0,l1,a+44,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aC=l+1
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(aC)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(k)
cm=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(l)
aD=k-1
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(aD)
co=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+30))=uint16(l)
aE=k+1
*(*uint16)(unsafe.Add(b,uint32(a)+28))=uint16(aE)
cq=Fn29288(m,l0,l1,a+28,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if uint32(cm)<uint32(ck){goto I
}
z= -1
J:cs=z+l
*(*uint16)(unsafe.Add(b,uint32(a)+26))=uint16(cs)
if uint32(cq)<uint32(co){goto K
}
A= -1
L:ct=k+A
*(*uint16)(unsafe.Add(b,uint32(a)+24))=uint16(ct)
cu=Fn29288(m,l0,l1,a+24,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if I<2{goto c
}
r=int32(*(*uint16)(unsafe.Add(b,uint32(l5)+2)))
s=int32(*(*uint16)(unsafe.Add(b,uint32(l5))))
*(*int32)(unsafe.Add(b,uint32(a)+44))=0
aF=k&65535
if s==aF{goto m
}
if r&65535==l{goto m
}
cw=r+z
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(cw)
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(s)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(r)
cx=A+s
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(cx)
cy=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cB=m.ExcPending
if cB!=0{goto a
}
c:cQ= *(*int32)(unsafe.Add(b,uint32(a)+20))
B=cQ
f:m.G0=a+48
return B
r:K=l1+252
goto s
h:aQ=Fn29286(m,l0,l1,l5,d,e,l7,l6,c)
b=m.M
aR=m.ExcPending
if aR==0{L=aQ
goto t
}
a:return 0
u:aV=int32(*(*uint16)(unsafe.Add(b,uint32(P)+2)))
aW=int32(*(*uint16)(unsafe.Add(b,uint32(O)+2)))
if aV==aW{Q=1
goto i
}
goto v
b: *(*uint16)(unsafe.Add(b,uint32(a)+44))=uint16(g)
al=h-4
*(*uint16)(unsafe.Add(b,uint32(a)+46))=uint16(al)
*(*int32)(unsafe.Add(b,uint32(a)+40))=0
a6=Fn29288(m,l0,l1,a+44,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
a7=m.ExcPending
if a7!=0{goto a
}
am=h+4
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(am)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(g)
a8=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(h)
an=g-4
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(an)
ba=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+30))=uint16(h)
ao=g+4
*(*uint16)(unsafe.Add(b,uint32(a)+28))=uint16(ao)
bc=Fn29288(m,l0,l1,a+28,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if uint32(a8)<uint32(a6){goto M
}
v= -4
N:be=v+h
*(*uint16)(unsafe.Add(b,uint32(a)+26))=uint16(be)
if uint32(bc)<uint32(ba){goto O
}
w= -4
P:bf=w+g
*(*uint16)(unsafe.Add(b,uint32(a)+24))=uint16(bf)
bg=Fn29288(m,l0,l1,a+24,l5,f,d,e,a+20,l7,l6,a+40,c)
b=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if I<2{goto d
}
n=int32(*(*uint16)(unsafe.Add(b,uint32(l5)+2)))
o=int32(*(*uint16)(unsafe.Add(b,uint32(l5))))
*(*int32)(unsafe.Add(b,uint32(a)+44))=0
ap=g&65535
if o==ap{goto n
}
if n&65535==h{goto n
}
bi=n+v
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(bi)
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(o)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(n)
bj=o+w
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(bj)
bk=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto d
w:aY=base.I32_div_s(G,int32(-2))
af=aY
goto x
y:a0=base.I32_div_s(H,int32(-2))
ai=a0
goto z
M:v=4
goto N
O:w=4
goto P
n:if o!=ap{goto o
}
if n&65535==h{goto o
}
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(ao)
aq=n+v
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(aq)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(aq)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(an)
bo=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
br=m.ExcPending
if br!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(n)
bs=g-w
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(bs)
bt=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto d
o:if o==g&65535{goto d
}
if n&65535!=h{goto d
}
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(am)
ar=o+w
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(ar)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(al)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(ar)
bv=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=h-v
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(bz)
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(o)
bA=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto d
A:bF=int32(*(*uint16)(unsafe.Add(b,uint32(S)+2)))
bG=int32(*(*uint16)(unsafe.Add(b,uint32(R)+2)))
if bF==bG{T=1
goto j
}
goto B
C:x=2
goto D
E:y=2
goto F
k:if q!=ax{goto p
}
if p&65535==j{goto p
}
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(aw)
ay=p+x
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(ay)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(ay)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(av)
b0=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(p)
b4=i-y
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(b4)
b5=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto e
p:if q==i&65535{goto e
}
if p&65535!=j{goto e
}
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(au)
az=q+y
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(az)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(at)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(az)
b7=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=j-x
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(cb)
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(q)
cc=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto e
G:ch=int32(*(*uint16)(unsafe.Add(b,uint32(V)+2)))
ci=int32(*(*uint16)(unsafe.Add(b,uint32(U)+2)))
if ch==ci{W=1
goto l
}
goto H
I:z=1
goto J
K:A=1
goto L
m:if aF!=s{goto q
}
if r&65535==l{goto q
}
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(aE)
aG=r+z
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(aG)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(aG)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(aD)
cC=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(r)
cG=k-A
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(cG)
cH=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto c
q:if s==k&65535{goto c
}
if r&65535!=l{goto c
}
*(*uint16)(unsafe.Add(b,uint32(a)+42))=uint16(aC)
aH=A+s
*(*uint16)(unsafe.Add(b,uint32(a)+40))=uint16(aH)
*(*uint16)(unsafe.Add(b,uint32(a)+38))=uint16(aB)
*(*uint16)(unsafe.Add(b,uint32(a)+36))=uint16(aH)
cJ=Fn29288(m,l0,l1,a+40,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL=Fn29288(m,l0,l1,a+36,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=l-z
*(*uint16)(unsafe.Add(b,uint32(a)+34))=uint16(cN)
*(*uint16)(unsafe.Add(b,uint32(a)+32))=uint16(s)
cO=Fn29288(m,l0,l1,a+32,l5,f,d,e,a+20,l7,l6,a+44,c)
b=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto c
goto c
}
func Fn33483(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ep,eq,er,r,es,et,eu,ev,Q,b1,ew,b2,R,b3,a5,ex int32
var ey,av,ez,b4,a6,eA,eB,S,aw,b5,a7,b6,eC,b7,eD,eE int32
var b8,b9,i,b,d,e,ca,cb,eF,eG,eH,eI,eJ,T,cc,eK int32
var cd,U,ce,a8,eL,eM,ax,eN,cf,a9,eO,eP,V,ay,cg,ba int32
var ch,eQ,ci,eR,eS,cj,ck,s,eT,eU,eV,eW,k,y,eX,az int32
var eY,eZ,e0,e1,e2,I,aA,cl,e3,bb,t,cm,e4,e5,J,e6 int32
var e7,e8,e9,cn,co,bc,bd,be,cp,bf,fa,fb,fc,fd,fe,ff int32
var fg,fh,W,bg,fi,cq,X,cr,bh,fj,fk,aB,fl,bi,fm,fn int32
var Y,aC,cs,bj,ct,fo,cu,fp,fq,cv,bk,fr,fs,cw,bl,cx int32
var Z,ft,cy,cz,fu,cA,aD,cB,fv,cC,cD,cE,h,u,v,w int32
var cF,fw,fx,fy,fz,q,fA,cG,fB,c,fC,cH,fD,cI,aa,cJ int32
var bm,fE,fF,aE,fG,cK,bn,fH,fI,ab,aF,cL,bo,cM,fJ,cN int32
var fK,fL,cO,cP,bp,cQ,cR,cS,fM,ac,fN,fO,fP,cT,cU,bq int32
var br,bs,cV,bt,fQ,fR,fS,fT,ad,cW,fU,cX,ae,cY,bu,fV int32
var fW,aG,fX,cZ,bv,fY,fZ,af,aH,c0,bw,c1,f0,c2,f1,f2 int32
var c3,c4,c5,c6,j,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,aI int32
var gd,ge,gf,c7,gg,c8,aJ,l,gh,gi,gj,gk,ag,c9,gl,da int32
var ah,db,bx,gm,gn,aK,gp,dc,by,gq,gr,ai,aL,dd,bz,de int32
var gs,df,gt,gu,dg,dh,di,gv,gw,gx,gy,n,dj,gz,gA,dk int32
var gB,gC,gD,dl,z,gE,gF,gG,gH,o,A,gI,aM,gJ,gK,gL int32
var gM,gN,K,aN,dm,gO,gP,gQ,bA,aO,dn,do,aP,dp,gR,dq int32
var gS,gT,dr,ds,dt,du,dv,dw,dx,gU,gV,gW,gX,gY,gZ,dy int32
var g0,g1,g2,dz,L,g3,g4,g5,g6,dA,N,bB,g7,dB,bC,dC int32
var dD,g8,dE,g9,ha,dF,dG,hb,hc,hd,he,p,B,hf,aQ,hg int32
var hh,hi,hj,hk,O,aR,dH,hl,hm,hn,bD,aS,dI,dJ,aT,dK int32
var ho,dL,hp,hq,dM,dN,dO,dP,dQ,dR,dS,hr,hs,ht,hu,dT int32
var aj,C,bE,hv,dU,ak,dV,bF,hw,hx,aU,hy,bG,hz,hA,al int32
var aV,dW,bH,dX,hB,dY,hC,hD,dZ,bI,d0,d1,hE,hF,hG,bJ int32
var x,d2,hH,hI,hJ,hK,d3,bK,am,hL,hM,bL,bM,d4,d5,aW int32
var an,D,hN,d6,ao,d7,bN,hO,hP,aX,hQ,bO,hR,hS,ap,aY int32
var d8,bP,d9,hT,ea,hU,hV,eb,bQ,hW,hX,hY,f,hZ,g,h0 int32
var h1,h2,h3,h4,h5,h6,h7,h8,h9,ia,ib,ic,id,ie,ig,ih int32
var ii,ij,ik,il,im,in,E,bR,io,ec,aq,ed,bS,ip,iq,aZ int32
var ir,bT,is,it,ar,a0,ee,bU,ef,iu,eg,iv,iw,eh,bV,ix int32
var a1,F,a2,G,as,H,bW,iy,ei,at,ej,bX,iz,iA,a3,iB int32
var bY,iC,iD,au,a4,ek,bZ,el,iE,em,iF,iG,en,b0,iH,P int32
var eo int64
_,_,_,_=e4,fg,gV,hs
ep=m.G0
eq=m.G4
if ep-eq<65536{goto X
}
er=m.G0
r=er-128
m.G0=r
*_i32(a,uint32(r)+116)=l1
es= *_i32(a,uint32(l2))
et= *_i32(a,uint32(es)+44)
m.T0[et].(func(*base.Module,int32,int32,int32))(m,r+92,l2,l4)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(l4))
if 0<ev{P=r
goto f
}
Q=r+92
b1=0
ew= *_i32(a,uint32(Q)+16)
if ew<=b1{b9=b1
goto Y
}
b2= *_i32(a,uint32(Q))
if b2!=0{goto Z
}
av= *_i32(a,uint32(l2)+4)
ez= *_i32(a,uint32(Q)+4)
b4=0
a6= *_i32(a,uint32(ez+b4))
if b4<=a6{goto aa
}
eB= *_i32(a,uint32(av)+12)
S=av
aw=eB+a6&2147483647
k: *_i32(a,uint32(r+116))=aw
b5= *_i32(a,uint32(Q)+8)
if b5!=0{goto ab
}
eD= *_i32(a,uint32(Q)+12)
eE= *_i32(a,uint32(eD+0))
b8=eE
ac: *_i32(a,uint32(l2)+12)=b8
b9=1
Y:if b9==0{P=r
goto f
}
i=l0
b=l2
d=l4
e=r
ca=0
ad:cb= *_i32(a,uint32(e)+116)
eF=Fn37990(m,cb,8593434)
a=m.M
if eF==0{goto ae
}
fr=Fn37990(m,cb,8591349)
a=m.M
if fr!=0{a1=i
F=b
a2=d
G=e
goto l
}
fs= *(*int32)(unsafe.Add(a,_consts[42]))
cw= *_i32(a,uint32(fs)+8)
bl=cw+1
eo=base.I64_extend_i32_u(bl)*100
if base.I32_wrap_i64(int64(uint64(eo)>>32))!=0{goto af
}
cx=base.I32_wrap_i64(eo)
ag:Z=Fn34278(m,cx)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
if Z==0{goto ah
}
if bl==0{goto D
}
cy=100
cz=cw*cy
fu=base.I32_div_u_s(cz,cy)
cA=(fu+1)&7
if cA!=0{goto ai
}
cE=Z
aj:if uint32(cz)<700{goto D
}
h=cE
ak:u=0
*_u16(a,uint32(h))=uint16(u)
v=255
w=96
base.MemoryFill(m,h+4,v,w)
*_u16(a,uint32(h+100))=uint16(u)
base.MemoryFill(m,h+104,v,w)
*_u16(a,uint32(h+200))=uint16(u)
base.MemoryFill(m,h+204,v,w)
*_u16(a,uint32(h+300))=uint16(u)
base.MemoryFill(m,h+304,v,w)
*_u16(a,uint32(h+400))=uint16(u)
base.MemoryFill(m,h+404,v,w)
*_u16(a,uint32(h+500))=uint16(u)
base.MemoryFill(m,h+504,v,w)
*_u16(a,uint32(h+600))=uint16(u)
base.MemoryFill(m,h+604,v,w)
*_u16(a,uint32(h+700))=uint16(u)
base.MemoryFill(m,h+704,v,w)
cF=h+800
if cF!=Z+bl*100{h=cF
goto ak
}
D:fw= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(fw)+4)=Z
fx= *_i32(a,uint32(b))
fy= *_i32(a,uint32(fx)+44)
m.T0[fy].(func(*base.Module,int32,int32,int32))(m,e+4,b,d)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
q=e+4
fA= *_i32(a,uint32(e)+116)
cG=0
fB=m.G0
c=fB-160
m.G0=c
*_i32(a,uint32(c)+148)=fA
fC= *_i32(a,uint32(d))
if cG<fC{goto c
}
cH=0
fD= *_i32(a,uint32(q)+16)
if fD<=cH{cP=cH
goto al
}
cI= *_i32(a,uint32(q))
if cI!=0{goto am
}
aE= *_i32(a,uint32(b)+4)
fG= *_i32(a,uint32(q)+4)
cK=0
bn= *_i32(a,uint32(fG+cK))
if cK<=bn{goto an
}
fI= *_i32(a,uint32(aE)+12)
ab=aE
aF=fI+bn&2147483647
m: *_i32(a,uint32(c+148))=aF
cL= *_i32(a,uint32(q)+8)
if cL!=0{goto ao
}
fK= *_i32(a,uint32(q)+12)
fL= *_i32(a,uint32(fK+0))
cO=fL
ap: *_i32(a,uint32(b)+12)=cO
cP=1
al:if cP==0{goto c
}
bp=i+4
cQ=c+42
cR=c+44
cS=cG
aq:fM= *_i32(a,uint32(d))
if 0<fM{bt= -1
goto E
}
ac= *_i32(a,uint32(c)+148)
fN=int32(*_u8(a,uint32(ac)))
if fN!=115{goto g
}
fO=int32(*_u8(a,uint32(ac)+1))
if fO!=101{goto g
}
fP=int32(*_u8(a,uint32(ac)+2))
if fP!=116{goto g
}
cT=int32(*_u8(a,uint32(ac)+3))
if cT==0{goto g
}
cU=0
bq=cT
br=ac+4
ar:if 9<uint32((bq-48)&255){goto g
}
bs=cU*10+bq&255-48
cV=int32(*_u8(a,uint32(br)))
if cV!=0{cU=bs
bq=cV
br=br+1
goto ar
}
if bs!=0{bt=bs
goto E
}
g: *_i32(a,uint32(d))=3
bt= -1
E: *_i32(a,uint32(i)+104)=bt
fQ= *_i32(a,uint32(b))
fR= *_i32(a,uint32(fQ)+44)
m.T0[fR].(func(*base.Module,int32,int32,int32))(m,c+124,b,d)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
fT= *_i32(a,uint32(d))
if 0<fT{goto c
}
ad=c+124
cW=0
fU= *_i32(a,uint32(ad)+16)
if fU<=cW{c4=cW
goto as
}
cX= *_i32(a,uint32(ad))
if cX!=0{goto at
}
aG= *_i32(a,uint32(b)+4)
fX= *_i32(a,uint32(ad)+4)
cZ=0
bv= *_i32(a,uint32(fX+cZ))
if cZ<=bv{goto au
}
fZ= *_i32(a,uint32(aG)+12)
af=aG
aH=fZ+bv&2147483647
n: *_i32(a,uint32(c+148))=aH
c0= *_i32(a,uint32(ad)+8)
if c0!=0{goto av
}
f1= *_i32(a,uint32(ad)+12)
f2= *_i32(a,uint32(f1+0))
c3=f2
aw: *_i32(a,uint32(b)+12)=c3
c4=1
as:if c4!=0{goto ax
}
ay:hW= *(*int32)(unsafe.Add(a,_consts[42]))
hX= *_i32(a,uint32(hW)+4)
hY= *_i32(a,uint32(i)+104)
f=hX+hY*100
hZ= *_i32(a,uint32(f)+4)
g= -1
h0= *_i32(a,uint32(f)+8)
h1= *_i32(a,uint32(f)+12)
h2= *_i32(a,uint32(f)+16)
h3= *_i32(a,uint32(f)+20)
h4= *_i32(a,uint32(f)+24)
h5= *_i32(a,uint32(f)+28)
h6= *_i32(a,uint32(f)+32)
h7= *_i32(a,uint32(f)+36)
h8= *_i32(a,uint32(f)+40)
h9= *_i32(a,uint32(f)+44)
ia= *_i32(a,uint32(f)+48)
ib= *_i32(a,uint32(f)+52)
ic= *_i32(a,uint32(f)+56)
id= *_i32(a,uint32(f)+60)
ie= *_i32(a,uint32(f)+64)
ig= *_i32(a,uint32(f)+68)
ih= *_i32(a,uint32(f)+72)
ii= *_i32(a,uint32(f)+76)
ij= *_i32(a,uint32(f)+80)
ik= *_i32(a,uint32(f)+84)
il= *_i32(a,uint32(f)+88)
im= *_i32(a,uint32(f)+92)
in= *_i32(a,uint32(f)+96)
if base.B2i32(hZ!=g)&base.B2i32(h0!=g)&base.B2i32(h1!=g)&base.B2i32(h2!=g)&base.B2i32(h3!=g)&base.B2i32(h4!=g)&base.B2i32(h5!=g)&base.B2i32(h6!=g)&base.B2i32(h7!=g)&base.B2i32(h8!=g)&base.B2i32(h9!=g)&base.B2i32(ia!=g)&base.B2i32(ib!=g)&base.B2i32(ic!=g)&base.B2i32(id!=g)&base.B2i32(ie!=g)&base.B2i32(ig!=g)&base.B2i32(ih!=g)&base.B2i32(ii!=g)&base.B2i32(ij!=g)&base.B2i32(ik!=g)&base.B2i32(il!=g)&base.B2i32(im!=g)&base.B2i32(in!=g)==0{goto az
}
E=cS+1
bR=0
if E<bR{bV=bR
goto F
}
io= *_i32(a,uint32(q)+16)
if io<=E{bV=bR
goto F
}
ec= *_i32(a,uint32(q))
if ec!=0{goto aA
}
aZ= *_i32(a,uint32(b)+4)
ir= *_i32(a,uint32(q)+4)
bT= *_i32(a,uint32(ir+E<<2))
if 0<=bT{goto aB
}
it= *_i32(a,uint32(aZ)+12)
ar=aZ
a0=it+bT&2147483647
o: *_i32(a,uint32(c+148))=a0
ee= *_i32(a,uint32(q)+8)
if ee!=0{goto aC
}
iv= *_i32(a,uint32(q)+12)
iw= *_i32(a,uint32(iv+E<<2))
eh=iw
aD: *_i32(a,uint32(b)+12)=eh
bV=1
F:if bV!=0{cS=E
goto aq
}
c:m.G0=c+160
ix= *_i32(a,uint32(d))
if 0<ix{P=e
goto f
}
a1=i
F=b
a2=d
G=e
l:as=G+92
H=ca+1
bW=0
if H<bW{b0=bW
goto G
}
iy= *_i32(a,uint32(as)+16)
if iy<=H{b0=bW
goto G
}
ei= *_i32(a,uint32(as))
if ei!=0{goto aE
}
a3= *_i32(a,uint32(F)+4)
iB= *_i32(a,uint32(as)+4)
bY= *_i32(a,uint32(iB+H<<2))
if 0<=bY{goto aF
}
iD= *_i32(a,uint32(a3)+12)
au=a3
a4=iD+bY&2147483647
p: *_i32(a,uint32(G+116))=a4
ek= *_i32(a,uint32(as)+8)
if ek!=0{goto aG
}
iF= *_i32(a,uint32(as)+12)
iG= *_i32(a,uint32(iF+H<<2))
en=iG
aH: *_i32(a,uint32(F)+12)=en
b0=1
G:if b0!=0{i=a1
b=F
d=a2
e=G
ca=H
goto ad
}
P=G
f:m.G0=P+128
return
X:base.Wasm_trap_unreachable()
for{}
a:return
Z:R= *_i32(a,uint32(l2)+4)
b3= *_i32(a,uint32(R)+20)
a5=int32(*_u16(a,uint32(b2+0)))
if!(a5<b3){ey= *_i32(a,uint32(R)+12)
S=R
aw=ey+a5-b3
goto k
}
ex= *_i32(a,uint32(R)+4)
S=R
aw=ex+a5
goto k
aa:eA= *_i32(a,uint32(av)+4)
S=av
aw=eA+a6
goto k
ab:a7=int32(*_u16(a,uint32(b5+0)))
b6= *_i32(a,uint32(S)+32)
if b6<=a7{goto aI
}
b7=a7
aJ:b8=b7|1610612736
goto ac
aI:eC= *_i32(a,uint32(S)+28)
b7=eC+(a7-b6)
goto aJ
ah: *_i32(a,uint32(d))=7
iH= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(iH)+4)=0
P=e
goto f
ae:eG= *_i32(a,uint32(b))
eH= *_i32(a,uint32(eG)+44)
m.T0[eH].(func(*base.Module,int32,int32,int32))(m,e+68,b,d)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ= *_i32(a,uint32(d))
if 0<eJ{P=e
goto f
}
T=e+68
cc=0
eK= *_i32(a,uint32(T)+16)
if eK<=cc{ck=cc
goto aK
}
cd= *_i32(a,uint32(T))
if cd!=0{goto aL
}
ax= *_i32(a,uint32(b)+4)
eN= *_i32(a,uint32(T)+4)
cf=0
a9= *_i32(a,uint32(eN+cf))
if cf<=a9{goto aM
}
eP= *_i32(a,uint32(ax)+12)
V=ax
ay=eP+a9&2147483647
q: *_i32(a,uint32(e+116))=ay
cg= *_i32(a,uint32(T)+8)
if cg!=0{goto aN
}
eR= *_i32(a,uint32(T)+12)
eS= *_i32(a,uint32(eR+0))
cj=eS
aO: *_i32(a,uint32(b)+12)=cj
ck=1
aK:if ck==0{a1=i
F=b
a2=d
G=e
goto l
}
s=1
aP: *_i32(a,uint32(e)+124)=0
eT= *_i32(a,uint32(b))
eU= *_i32(a,uint32(eT)+16)
eV=m.T0[eU].(func(*base.Module,int32,int32,int32)int32)(m,b,e+124,d)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
*_i32(a,uint32(e)+120)=eV
k=e+4
y= *_i32(a,uint32(e)+124)
eX=8
*_u16(a,uint32(k)+4)=uint16(eX)
*_i32(a,uint32(k))=26254004
az= *_i32(a,uint32(e+120))
if az==0{goto aQ
}
if y< -1{goto r
}
if 0&base.B2i32(y== -1)!=0{goto r
}
if y== -1{goto aR
}
eZ=int32(*_u16(a,uint32(az+y<<1)))
if eZ!=0{goto r
}
I=y
aA=8
H:if I<=1023{goto aS
}
*_i32(a,uint32(k)+8)=I
cl=aA| -32
aT: *_i32(a,uint32(k)+16)=az
*_u16(a,uint32(k)+4)=uint16(cl)
*_i32(a,uint32(k)+12)=I+1
I:e3= *_i32(a,uint32(e)+120)
*_i32(a,uint32(e))=e3
bb=m.G0
t=bb+ -64
m.G0=t
cm=0
*_i32(a,uint32(t)+60)=cm
*_i32(a,uint32(t)+12)=40
*_u16(a,uint32(t)+16)=uint16(cm)
*_i32(a,uint32(t)+8)=bb+ -47
e4=Fn34276(m,bb+-56,k,d)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
J= *_i32(a,uint32(t)+8)
e6= *_i32(a,uint32(d))
if 0<e6{bf= -1
goto J
}
e7=int32(*_u8(a,uint32(J)))
if e7!=115{goto h
}
e8=int32(*_u8(a,uint32(J)+1))
if e8!=101{goto h
}
e9=int32(*_u8(a,uint32(J)+2))
if e9!=116{goto h
}
cn=int32(*_u8(a,uint32(J)+3))
if cn==0{goto h
}
co=0
bc=cn
bd=J+4
aU:if 9<uint32((bc-48)&255){goto h
}
be=bc+co*10-48
cp=int32(*_u8(a,uint32(bd)))
if cp!=0{co=be
bc=cp
bd=bd+1
goto aU
}
if be!=0{bf=be
goto J
}
h: *_i32(a,uint32(d))=3
bf= -1
J:fa=int32(*_u8(a,uint32(t)+16))
if fa!=0{goto aV
}
aW:m.G0=t- -64
fc= *(*int32)(unsafe.Add(a,_consts[42]))
fd= *_i32(a,uint32(fc))
fe= *_i32(a,uint32(e)+116)
Fn35256(m,fd,fe,bf,d)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg=Fn35521(m,k)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
W=e+68
bg=0
if s<bg{bk=bg
goto K
}
fi= *_i32(a,uint32(W)+16)
if fi<=s{bk=bg
goto K
}
cq= *_i32(a,uint32(W))
if cq!=0{goto aX
}
aB= *_i32(a,uint32(b)+4)
fl= *_i32(a,uint32(W)+4)
bi= *_i32(a,uint32(fl+s<<2))
if 0<=bi{goto aY
}
fn= *_i32(a,uint32(aB)+12)
Y=aB
aC=fn+bi&2147483647
s: *_i32(a,uint32(e+116))=aC
cs= *_i32(a,uint32(W)+8)
if cs!=0{goto aZ
}
fp= *_i32(a,uint32(W)+12)
fq= *_i32(a,uint32(fp+s<<2))
cv=fq
a0: *_i32(a,uint32(b)+12)=cv
bk=1
K:if bk!=0{s=s+1
goto aP
}
a1=i
F=b
a2=d
G=e
goto l
aL:U= *_i32(a,uint32(b)+4)
ce= *_i32(a,uint32(U)+20)
a8=int32(*_u16(a,uint32(cd+0)))
if!(a8<ce){eM= *_i32(a,uint32(U)+12)
V=U
ay=eM+a8-ce
goto q
}
eL= *_i32(a,uint32(U)+4)
V=U
ay=eL+a8
goto q
aM:eO= *_i32(a,uint32(ax)+4)
V=ax
ay=eO+a9
goto q
aN:ba=int32(*_u16(a,uint32(cg+0)))
ch= *_i32(a,uint32(V)+32)
if ch<=ba{goto a1
}
ci=ba
a2:cj=ci|1610612736
goto aO
a1:eQ= *_i32(a,uint32(V)+28)
ci=eQ+(ba-ch)
goto a2
aQ:eY=2
*_u16(a,uint32(k)+4)=uint16(eY)
goto I
aR:if y!= -1{I=y
aA=8
goto H
}
e1=Fn35766(m,az)
a=m.M
e2=int32(*_u16(a,uint32(k)+4))
I=e1
aA=e2
goto H
r:e0=1
*_u16(a,uint32(k)+4)=uint16(e0)
*_i64(a,uint32(k)+12)=0
goto I
aS:cl=aA&31|I<<5
goto aT
aV:Fn34280(m,J)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto aW
aX:X= *_i32(a,uint32(b)+4)
cr= *_i32(a,uint32(X)+20)
bh=int32(*_u16(a,uint32(cq+s<<1)))
if!(bh<cr){fk= *_i32(a,uint32(X)+12)
Y=X
aC=fk+bh-cr
goto s
}
fj= *_i32(a,uint32(X)+4)
Y=X
aC=fj+bh
goto s
aY:fm= *_i32(a,uint32(aB)+4)
Y=aB
aC=fm+bi
goto s
aZ:bj=int32(*_u16(a,uint32(cs+s<<1)))
ct= *_i32(a,uint32(Y)+32)
if ct<=bj{goto a3
}
cu=bj
a4:cv=cu|1610612736
goto a0
a3:fo= *_i32(a,uint32(Y)+28)
cu=fo+(bj-ct)
goto a4
af:cx= -1
goto ag
ai:aD=Z
cB=cA
a5:fv=0
*_u16(a,uint32(aD))=uint16(fv)
base.MemoryFill(m,aD+4,int32(255),int32(96))
cC=aD+100
cD=cB-1
if cD!=0{aD=cC
cB=cD
goto a5
}
cE=cC
goto aj
am:aa= *_i32(a,uint32(b)+4)
cJ= *_i32(a,uint32(aa)+20)
bm=int32(*_u16(a,uint32(cI+0)))
if!(bm<cJ){fF= *_i32(a,uint32(aa)+12)
ab=aa
aF=fF+bm-cJ
goto m
}
fE= *_i32(a,uint32(aa)+4)
ab=aa
aF=fE+bm
goto m
an:fH= *_i32(a,uint32(aE)+4)
ab=aE
aF=fH+bn
goto m
ao:bo=int32(*_u16(a,uint32(cL+0)))
cM= *_i32(a,uint32(ab)+32)
if cM<=bo{goto a6
}
cN=bo
a7:cO=cN|1610612736
goto ap
a6:fJ= *_i32(a,uint32(ab)+28)
cN=fJ+(bo-cM)
goto a7
at:ae= *_i32(a,uint32(b)+4)
cY= *_i32(a,uint32(ae)+20)
bu=int32(*_u16(a,uint32(cX+0)))
if!(bu<cY){fW= *_i32(a,uint32(ae)+12)
af=ae
aH=fW+bu-cY
goto n
}
fV= *_i32(a,uint32(ae)+4)
af=ae
aH=fV+bu
goto n
au:fY= *_i32(a,uint32(aG)+4)
af=aG
aH=fY+bv
goto n
av:bw=int32(*_u16(a,uint32(c0+0)))
c1= *_i32(a,uint32(af)+32)
if c1<=bw{goto a8
}
c2=bw
a9:c3=c2|1610612736
goto aw
a8:f0= *_i32(a,uint32(af)+28)
c2=f0+(bw-c1)
goto a9
ax:c5=0
ba:c6=0
j= *_i32(a,uint32(c)+148)
f3=Fn37990(m,j,8504042)
a=m.M
if f3==c6{l=c6
goto b
}
f4=Fn37990(m,j,8711788)
a=m.M
if f4==0{l=1
goto b
}
f5=Fn37990(m,j,9418180)
a=m.M
if f5==0{l=2
goto b
}
f6=Fn37990(m,j,9417961)
a=m.M
if f6==0{l=3
goto b
}
f7=Fn37990(m,j,9418189)
a=m.M
if f7==0{l=4
goto b
}
f8=Fn37990(m,j,9413745)
a=m.M
if f8==0{l=5
goto b
}
f9=Fn37990(m,j,9404237)
a=m.M
if f9==0{l=6
goto b
}
ga=Fn37990(m,j,9403916)
a=m.M
if ga==0{l=7
goto b
}
gb=Fn37990(m,j,9404246)
a=m.M
if gb==0{l=8
goto b
}
gc=Fn37990(m,j,9403319)
a=m.M
if gc==0{l=9
goto b
}
aI= -1
gd=int32(*_u8(a,uint32(j)))
switch gd-97{case 0:goto bb
default:aJ=aI
case 15:goto bc
}
t:l=aJ
b: *_i32(a,uint32(i)+108)=l
if l== -1{goto bd
}
gh= *_i32(a,uint32(b))
gi= *_i32(a,uint32(gh)+44)
m.T0[gi].(func(*base.Module,int32,int32,int32))(m,c+100,b,d)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk= *_i32(a,uint32(d))
if 0<gk{goto c
}
ag=c+100
c9=0
gl= *_i32(a,uint32(ag)+16)
if gl<=c9{dh=c9
goto be
}
da= *_i32(a,uint32(ag))
if da!=0{goto bf
}
aK= *_i32(a,uint32(b)+4)
gp= *_i32(a,uint32(ag)+4)
dc=0
by= *_i32(a,uint32(gp+dc))
if dc<=by{goto bg
}
gr= *_i32(a,uint32(aK)+12)
ai=aK
aL=gr+by&2147483647
u: *_i32(a,uint32(c+148))=aL
dd= *_i32(a,uint32(ag)+8)
if dd!=0{goto bh
}
gt= *_i32(a,uint32(ag)+12)
gu= *_i32(a,uint32(gt+0))
dg=gu
bi: *_i32(a,uint32(b)+12)=dg
dh=1
be:if dh!=0{goto bj
}
bk:d0=4
d1=i+d0
hE= *(*int32)(unsafe.Add(a,_consts[42]))
hF= *_i32(a,uint32(hE)+4)
hG= *_i32(a,uint32(i)+104)
bJ=hF+hG*100
x=0
bl:d2= *_i32(a,uint32(d1+x<<2))
if d2&8==0{goto v
}
switch x{case 0:goto bm
default:case 12:goto bn
}
w: *_i32(a,uint32(d))=3
bo:aW=0
base.MemoryFill(m,bp,aW,int32(100))
an=c+124
D=c5+1
if D<aW{bQ=aW
goto L
}
hN= *_i32(a,uint32(an)+16)
if hN<=D{bQ=aW
goto L
}
d6= *_i32(a,uint32(an))
if d6!=0{goto bp
}
aX= *_i32(a,uint32(b)+4)
hQ= *_i32(a,uint32(an)+4)
bO= *_i32(a,uint32(hQ+D<<2))
if 0<=bO{goto bq
}
hS= *_i32(a,uint32(aX)+12)
ap=aX
aY=hS+bO&2147483647
x: *_i32(a,uint32(c+148))=aY
d8= *_i32(a,uint32(an)+8)
if d8!=0{goto br
}
hU= *_i32(a,uint32(an)+12)
hV= *_i32(a,uint32(hU+D<<2))
eb=hV
bs: *_i32(a,uint32(b)+12)=eb
bQ=1
L:if bQ!=0{c5=D
goto ba
}
goto ay
M:gg=int32(*_u8(a,uint32(j)+2))
if gg!=0{goto bt
}
c8=c7
bu:aJ=c8
goto t
bc:gf=int32(*_u8(a,uint32(j)+1))
if gf!=109{aJ=aI
goto t
}
c7=11
goto M
bb:ge=int32(*_u8(a,uint32(j)+1))
if ge!=109{aJ=aI
goto t
}
c7=10
goto M
bt:c8=aI
goto bu
bd: *_i32(a,uint32(d))=3
goto c
bf:ah= *_i32(a,uint32(b)+4)
db= *_i32(a,uint32(ah)+20)
bx=int32(*_u16(a,uint32(da+0)))
if!(bx<db){gn= *_i32(a,uint32(ah)+12)
ai=ah
aL=gn+bx-db
goto u
}
gm= *_i32(a,uint32(ah)+4)
ai=ah
aL=gm+bx
goto u
bg:gq= *_i32(a,uint32(aK)+4)
ai=aK
aL=gq+by
goto u
bh:bz=int32(*_u16(a,uint32(dd+0)))
de= *_i32(a,uint32(ai)+32)
if de<=bz{goto bv
}
df=bz
bw:dg=df|1610612736
goto bi
bv:gs= *_i32(a,uint32(ai)+28)
df=gs+(bz-de)
goto bw
bj:di=0
bx:gv= *_i32(a,uint32(b))
gw= *_i32(a,uint32(gv)+12)
gx=m.T0[gw].(func(*base.Module,int32)int32)(m,b)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
n= *_i32(a,uint32(c)+148)
dj=Fn37990(m,n,8773476)
a=m.M
if gx==0{goto by
}
if dj==0{goto bz
}
gY=Fn37990(m,n,8913056)
a=m.M
if gY==0{goto bA
}
gZ=Fn37990(m,n,8658693)
a=m.M
if gZ==0{goto bB
}
dy= -1
g0=int32(*_u8(a,uint32(n)))
if g0!=97{L=dy
goto i
}
g1=int32(*_u8(a,uint32(n)+1))
if g1!=116{L=dy
goto i
}
g2=int32(*_u8(a,uint32(n)+2))
if g2!=0{goto bC
}
dz=3
bD:L=dz
i: *_i32(a,uint32(i)+112)=L
g3= *_i32(a,uint32(b))
g4= *_i32(a,uint32(g3)+40)
m.T0[g4].(func(*base.Module,int32,int32,int32))(m,c+20,b,d)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6= *_i32(a,uint32(d))
if 0<g6{goto c
}
dA= *_i32(a,uint32(c)+28)
if dA<=0{goto N
}
N=0
bE:bB=c+20
if N<0{goto O
}
g7= *_i32(a,uint32(bB)+8)
if g7<=N{goto O
}
dB= *_i32(a,uint32(bB))
if dB!=0{goto bF
}
g9= *_i32(a,uint32(bB)+4)
ha= *_i32(a,uint32(g9+N<<2))
dF=ha
bG: *_i32(a,uint32(b)+12)=dF
O:dG= *_i32(a,uint32(i)+112)
*_i32(a,uint32(c)+156)=0
hb= *_i32(a,uint32(b))
hc= *_i32(a,uint32(hb)+16)
hd=m.T0[hc].(func(*base.Module,int32,int32,int32)int32)(m,b,c+156,d)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
*_i32(a,uint32(c)+152)=hd
p=c+36
B= *_i32(a,uint32(c)+156)
hf=8
*_u16(a,uint32(p)+4)=uint16(hf)
*_i32(a,uint32(p))=26254004
aQ= *_i32(a,uint32(c+152))
if aQ==0{goto bH
}
if B< -1{goto y
}
if 0&base.B2i32(B== -1)!=0{goto y
}
if B== -1{goto bI
}
hh=int32(*_u16(a,uint32(aQ+B<<1)))
if hh!=0{goto y
}
O=B
aR=8
P:if O<=1023{goto bJ
}
*_i32(a,uint32(p)+8)=O
dH=aR| -32
bK: *_i32(a,uint32(p)+16)=aQ
*_u16(a,uint32(p)+4)=uint16(dH)
*_i32(a,uint32(p)+12)=O+1
Q:hl= *_i32(a,uint32(c)+152)
*_i32(a,uint32(c)+16)=hl
hm= *_i32(a,uint32(d))
if 0<hm{goto z
}
if dG== -1{goto bL
}
hn= *_i32(a,uint32(c)+44)
bD=int32(*_i16(a,uint32(c)+40))
if bD<0{goto bM
}
aS=bD>>5
bN:if aS&-2!=4{goto d
}
dI= *_i32(a,uint32(c)+52)
dJ=bD&2
if dJ!=0{goto bO
}
aT=dI
bP:dK=aS-3
ho=int32(*_u16(a,uint32(aT+dK<<1)))
if ho!=58{goto d
}
dL=aT+aS<<1
hp=int32(*_u16(a,uint32(dL-4)))
if hp!=48{goto d
}
hq=int32(*_u16(a,uint32(dL-2)))
if hq!=48{goto d
}
dM=int32(*_u16(a,uint32(aT)))
if uint32((dM-58)&65535)<65526{goto d
}
dN=dM-48
if dK!=2{dR=dN
goto R
}
if dJ!=0{goto bQ
}
dO=dI+2
bR:dP=int32(*_u16(a,uint32(dO)))
if uint32((dP-58)&65535)<65526{goto d
}
dQ=dN*10+dP-48
if uint32(dQ)<25{dR=dQ
goto R
}
d: *_i32(a,uint32(d))=3
z:hs=Fn35521(m,p)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
hu= *_i32(a,uint32(d))
if 0<hu{goto c
}
dT=N+1
if dA!=dT{N=dT
goto bE
}
N:aj=c+100
C=di+1
bE=0
if C<bE{bI=bE
goto S
}
hv= *_i32(a,uint32(aj)+16)
if hv<=C{bI=bE
goto S
}
dU= *_i32(a,uint32(aj))
if dU!=0{goto bS
}
aU= *_i32(a,uint32(b)+4)
hy= *_i32(a,uint32(aj)+4)
bG= *_i32(a,uint32(hy+C<<2))
if 0<=bG{goto bT
}
hA= *_i32(a,uint32(aU)+12)
al=aU
aV=hA+bG&2147483647
A: *_i32(a,uint32(c+148))=aV
dW= *_i32(a,uint32(aj)+8)
if dW!=0{goto bU
}
hC= *_i32(a,uint32(aj)+12)
hD= *_i32(a,uint32(hC+C<<2))
dZ=hD
bV: *_i32(a,uint32(b)+12)=dZ
bI=1
S:if bI!=0{di=C
goto bx
}
goto bk
by:if dj==0{goto bW
}
gz=Fn37990(m,n,8913056)
a=m.M
if gz==0{goto bX
}
gA=Fn37990(m,n,8658693)
a=m.M
if gA==0{goto bY
}
dk= -1
gB=int32(*_u8(a,uint32(n)))
if gB!=97{z=dk
goto j
}
gC=int32(*_u8(a,uint32(n)+1))
if gC!=116{z=dk
goto j
}
gD=int32(*_u8(a,uint32(n)+2))
if gD!=0{goto bZ
}
dl=3
b0:z=dl
j: *_i32(a,uint32(c)+20)=0
gE= *_i32(a,uint32(b))
gF= *_i32(a,uint32(gE)+16)
gG=m.T0[gF].(func(*base.Module,int32,int32,int32)int32)(m,b,c+20,d)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
*_i32(a,uint32(c)+156)=gG
o=c+36
A= *_i32(a,uint32(c)+20)
gI=8
*_u16(a,uint32(o)+4)=uint16(gI)
*_i32(a,uint32(o))=26254004
aM= *_i32(a,uint32(c+156))
if aM==0{goto b1
}
if A< -1{goto B
}
if 0&base.B2i32(A== -1)!=0{goto B
}
if A== -1{goto b2
}
gK=int32(*_u16(a,uint32(aM+A<<1)))
if gK!=0{goto B
}
K=A
aN=8
T:if K<=1023{goto b3
}
*_i32(a,uint32(o)+8)=K
dm=aN| -32
b4: *_i32(a,uint32(o)+16)=aM
*_u16(a,uint32(o)+4)=uint16(dm)
*_i32(a,uint32(o)+12)=K+1
U:gO= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+12)=gO
gP= *_i32(a,uint32(d))
if 0<gP{goto C
}
if z== -1{goto b5
}
gQ= *_i32(a,uint32(c)+44)
bA=int32(*_i16(a,uint32(c)+40))
if bA<0{goto b6
}
aO=bA>>5
b7:if aO&-2!=4{goto e
}
dn= *_i32(a,uint32(c)+52)
do=bA&2
if do!=0{goto b8
}
aP=dn
b9:dp=aO-3
gR=int32(*_u16(a,uint32(aP+dp<<1)))
if gR!=58{goto e
}
dq=aP+aO<<1
gS=int32(*_u16(a,uint32(dq-4)))
if gS!=48{goto e
}
gT=int32(*_u16(a,uint32(dq-2)))
if gT!=48{goto e
}
dr=int32(*_u16(a,uint32(aP)))
if uint32((dr-58)&65535)<65526{goto e
}
ds=dr-48
if dp!=2{dw=ds
goto V
}
if do!=0{goto ca
}
dt=dn+2
cb:du=int32(*_u16(a,uint32(dt)))
if uint32((du-58)&65535)<65526{goto e
}
dv=ds*10+du-48
if uint32(dv)<25{dw=dv
goto V
}
e: *_i32(a,uint32(d))=3
C:gV=Fn35521(m,o)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
gX= *_i32(a,uint32(d))
if 0<gX{goto c
}
goto N
bW:z=2
goto j
bX:z=0
goto j
bY:z=1
goto j
bZ:dl= -1
goto b0
b1:gJ=2
*_u16(a,uint32(o)+4)=uint16(gJ)
goto U
b2:if A!= -1{K=A
aN=8
goto T
}
gM=Fn35766(m,aM)
a=m.M
gN=int32(*_u16(a,uint32(o)+4))
K=gM
aN=gN
goto T
B:gL=1
*_u16(a,uint32(o)+4)=uint16(gL)
*_i64(a,uint32(o)+12)=0
goto U
b3:dm=aN&31|K<<5
goto b4
b5: *_i32(a,uint32(d))=3
goto C
V:dx=bp+dw<<2
gU= *_i32(a,uint32(dx))
*_i32(a,uint32(dx))=int32(int64(gU)|int64(int32(1)<<(uint(z)%32)))
goto C
b6:aO=gQ
goto b7
b8:aP=cQ
goto b9
ca:dt=cR
goto cb
bz:L=2
goto i
bA:L=0
goto i
bB:L=1
goto i
bC:dz= -1
goto bD
bF:bC=int32(*_u16(a,uint32(dB+N<<1)))
dC= *_i32(a,uint32(b)+4)
dD= *_i32(a,uint32(dC)+32)
if dD<=bC{goto cc
}
dE=bC
cd:dF=dE|1610612736
goto bG
cc:g8= *_i32(a,uint32(dC)+28)
dE=g8+(bC-dD)
goto cd
bH:hg=2
*_u16(a,uint32(p)+4)=uint16(hg)
goto Q
bI:if B!= -1{O=B
aR=8
goto P
}
hj=Fn35766(m,aQ)
a=m.M
hk=int32(*_u16(a,uint32(p)+4))
O=hj
aR=hk
goto P
y:hi=1
*_u16(a,uint32(p)+4)=uint16(hi)
*_i64(a,uint32(p)+12)=0
goto Q
bJ:dH=aR&31|O<<5
goto bK
bL: *_i32(a,uint32(d))=3
goto z
R:dS=bp+dR<<2
hr= *_i32(a,uint32(dS))
*_i32(a,uint32(dS))=int32(int64(hr)|int64(int32(1)<<(uint(dG)%32)))
goto z
bM:aS=hn
goto bN
bO:aT=cQ
goto bP
bQ:dO=cR
goto bR
bS:ak= *_i32(a,uint32(b)+4)
dV= *_i32(a,uint32(ak)+20)
bF=int32(*_u16(a,uint32(dU+C<<1)))
if!(bF<dV){hx= *_i32(a,uint32(ak)+12)
al=ak
aV=hx+bF-dV
goto A
}
hw= *_i32(a,uint32(ak)+4)
al=ak
aV=hw+bF
goto A
bT:hz= *_i32(a,uint32(aU)+4)
al=aU
aV=hz+bG
goto A
bU:bH=int32(*_u16(a,uint32(dW+C<<1)))
dX= *_i32(a,uint32(al)+32)
if dX<=bH{goto ce
}
dY=bH
cf:dZ=dY|1610612736
goto bV
ce:hB= *_i32(a,uint32(al)+28)
dY=hB+(bH-dX)
goto cf
v:if d2&6==0{goto W
}
d3=x
cg:bK=d3+1
if bK==x{goto w
}
if bK!=25{goto ch
}
am=0
ci:hL=int32(*_u8(a,uint32(d1+am<<2)))
if hL&1==0{d3=am
goto cg
}
if x==am{goto W
}
hM= *_i32(a,uint32(i)+108)
bL=x
cj:if bL!=24{goto ck
}
bM=0
cl: *_i32(a,uint32(bJ+d0+bM<<2))=hM
d4=bM+1
if d4!=am{bL=d4
goto cj
}
W:d5=x+1
if d5!=25{x=d5
goto bl
}
goto bo
bn:hJ= *_i32(a,uint32(i)+108)
if hJ!=1{goto w
}
hK=1
*_u8(a,uint32(bJ)+1)=uint8(hK)
goto v
bm:hH= *_i32(a,uint32(i)+108)
if hH!=0{goto w
}
hI=1
*_u8(a,uint32(bJ))=uint8(hI)
goto v
ch:am=bK
goto ci
ck:bM=bL
goto cl
bp:ao= *_i32(a,uint32(b)+4)
d7= *_i32(a,uint32(ao)+20)
bN=int32(*_u16(a,uint32(d6+D<<1)))
if!(bN<d7){hP= *_i32(a,uint32(ao)+12)
ap=ao
aY=hP+bN-d7
goto x
}
hO= *_i32(a,uint32(ao)+4)
ap=ao
aY=hO+bN
goto x
bq:hR= *_i32(a,uint32(aX)+4)
ap=aX
aY=hR+bO
goto x
br:bP=int32(*_u16(a,uint32(d8+D<<1)))
d9= *_i32(a,uint32(ap)+32)
if d9<=bP{goto cm
}
ea=bP
cn:eb=ea|1610612736
goto bs
cm:hT= *_i32(a,uint32(ap)+28)
ea=hT+(bP-d9)
goto cn
az: *_i32(a,uint32(d))=3
goto c
aA:aq= *_i32(a,uint32(b)+4)
ed= *_i32(a,uint32(aq)+20)
bS=int32(*_u16(a,uint32(ec+E<<1)))
if!(bS<ed){iq= *_i32(a,uint32(aq)+12)
ar=aq
a0=iq+bS-ed
goto o
}
ip= *_i32(a,uint32(aq)+4)
ar=aq
a0=ip+bS
goto o
aB:is= *_i32(a,uint32(aZ)+4)
ar=aZ
a0=is+bT
goto o
aC:bU=int32(*_u16(a,uint32(ee+E<<1)))
ef= *_i32(a,uint32(ar)+32)
if ef<=bU{goto co
}
eg=bU
cp:eh=eg|1610612736
goto aD
co:iu= *_i32(a,uint32(ar)+28)
eg=iu+(bU-ef)
goto cp
aE:at= *_i32(a,uint32(F)+4)
ej= *_i32(a,uint32(at)+20)
bX=int32(*_u16(a,uint32(ei+H<<1)))
if!(bX<ej){iA= *_i32(a,uint32(at)+12)
au=at
a4=iA+bX-ej
goto p
}
iz= *_i32(a,uint32(at)+4)
au=at
a4=iz+bX
goto p
aF:iC= *_i32(a,uint32(a3)+4)
au=a3
a4=iC+bY
goto p
aG:bZ=int32(*_u16(a,uint32(ek+H<<1)))
el= *_i32(a,uint32(au)+32)
if el<=bZ{goto cq
}
em=bZ
cr:en=em|1610612736
goto aH
cq:iE= *_i32(a,uint32(au)+28)
em=iE+(bZ-el)
goto cr
}
func Fn34422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bN,bO,bP,c,az,aA,bQ,bR,aB,aC,ac,d,aD,bS,bT,bU int32
var q,ad,x,h,bV,I,aE,aF,aG,r,aH,J,bW,bX,bY,ae int32
var af,f,g,aI,aJ,aK,bZ,b,aL,aM,b0,b1,b2,aN,aO,b3 int32
var ag,aP,K,aQ,aR,b4,b5,aS,aT,aU,b6,aV,b7,L,k,l int32
var b8,y,aW,b9,ca,ah,cb,cc,z,N,A,aX,i,O,cd,aY int32
var j,ai,P,ce,aZ,s,a0,B,cf,a1,cg,aj,a2,ch,ci,a3 int32
var ak,al,cj,a4,a5,a6,a7,C,a8,am,an,D,ck,Q,R,o int32
var E,ao,S,cl,a9,T,cm,cn,ba,bb,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ int32
var cK,cL,cM,cN,ap,aq,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX int32
var cY,bc,F,U,ar,bd,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8 int32
var c9,da,db,t,u,v,w,dc,dd,de,df,dg,dh,di,n,be int32
var dj,dk,as,dl,dm,dn,do,dp,dq,bf,dr,bg,G,ds,dt,V int32
var du,dv,dw,bh,bi,dx,dy,bj,dz,bk,dA,dB,dC,dD,dE,dF int32
var dG,dH,dI,dJ,dK,dL,dM,bl,dN,dO,dP,dQ,bm,at,dR,bn int32
var au,H,bo,av,bp,bq,dS,br,bs,dT,dU,dV,dW,dX,dY,dZ int32
var d0,bt,bu,W,bv,bw,bx,X,aw,ax,Y,by,d1,p,bz,d2 int32
var Z,d3,aa,bA,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,bB,bC int32
var bD,bE,ee,e,bF,ef,eg,eh,ei,ej,ek,bG,ab,el,em,en int32
var eo,ay,bH,ep,eq,er,bI,es,et,eu,ev,ew,ex,ey,ez int32
var bJ,eA,bK,bL,eB,bM,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL int64
var eM int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bS,b4,ch,cp,ct,cv,cz,cC,cG,cI,cM,cO,cS,cU,cX,c0
_,_,_,_=c4,c6,da,d3
bN=m.G0
bO=m.G4
if bN-bO<65536{goto w
}
bP=m.G0
c=bP-192
m.G0=c
az= *_i32(a,uint32(l3))
if 0<az{goto e
}
aA= *_i32(a,uint32(l1)+4)
if aA==0{goto x
}
if az== -124{goto y
}
z:bQ=int32(*_u8(a,uint32(l0)+4))
switch bQ{case 0:ac=9844351
goto h
case 1:goto A
case 2:goto B
default:}
base.Wasm_trap_unreachable()
for{}
w:base.Wasm_trap_unreachable()
for{}
e:m.G0=c+192
return
x: *_i32(a,uint32(l3))=1
goto e
y: *_i32(a,uint32(l3))=0
goto z
h:d=l0+4
aD=0
*_i32(a,uint32(c)+188)=aD
*_i32(a,uint32(c)+140)=40
*_u16(a,uint32(c)+144)=uint16(aD)
*_i32(a,uint32(c)+136)=c+145
bS=Fn34270(m,c+136,ac,-1,l3)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(c)+132)=aA
bU= *_i32(a,uint32(l1))
*_i32(a,uint32(c)+128)=bU
bJ= *_i64(a,uint32(l2))
*_i64(a,uint32(c)+40)=bJ
*_i64(a,uint32(c)+120)=bJ
eA= *_i64(a,uint32(c)+128)
*_i64(a,uint32(c)+48)=eA
q=c+136
ad=0
x=m.G0
h=x+ -64
m.G0=h
bV= *_i32(a,uint32(l3))
if bV<=ad{goto C
}
D:m.G0=h- -64
bl= *_i32(a,uint32(l3))
if 0<bl{goto E
}
dP= *_i32(a,uint32(c)+188)
*_i32(a,uint32(c)+116)=dP
dQ= *_i32(a,uint32(c)+136)
*_i32(a,uint32(c)+112)=dQ
eC= *_i64(a,uint32(c)+112)
*_i64(a,uint32(c)+32)=eC
bm=c+32
at= *_i32(a,uint32(bm))
dR= *_i32(a,uint32(bm)+4)
bn=Fn37982(m,at,64,dR)
a=m.M
if bn!=0{goto F
}
au= -1
G:if au!= -1{goto H
}
H=0
I:if H==0{goto J
}
av=int32(*_u8(a,uint32(d)))
bp=61
bq=Fn37989(m,H+1,bp)
a=m.M
dS=int32(*_u8(a,uint32(bq)))
if dS==bp{goto K
}
br=0
L:if br!=0{goto M
}
if av&255==1{goto b
}
bs=av
N:dT=Fn37997(m,l0+5)
a=m.M
dU=Fn37997(m,l0+17)
a=m.M
dV=Fn37997(m,l0+23)
a=m.M
dW= *_i32(a,uint32(c)+188)
if 16<dW{goto f
}
if 3<uint32(dT){goto f
}
if 4<uint32(dU){goto f
}
if 3<uint32(dV){goto f
}
dX= *_i32(a,uint32(l0)+28)
dY=int32(*_u8(a,uint32(dX)+12))
Fn34395(m,d)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0=1
*_u8(a,uint32(d))=uint8(d0)
bt=l0+9
bu=l0+17
W=Fn37997(m,bu)
a=m.M
if W==0{goto l
}
if W==0{goto l
}
base.MemoryCopy(m,bt,bu,W)
l:bv=0
*_u8(a,uint32(W+bt))=uint8(bv)
bw=l0+14
bx=l0+23
X=Fn37997(m,bx)
a=m.M
if X==bv{goto m
}
if X==0{goto m
}
base.MemoryCopy(m,bw,bx,X)
m:aw=0
*_u8(a,uint32(X+bw))=uint8(aw)
*_u8(a,uint32(d)+15)=uint8(aw)
*_u8(a,uint32(d)+14)=uint8(dY)
ax=c+136
Y=l0+19
by=17
d1= *_i32(a,uint32(l3))
if aw<d1{goto b
}
if Y!=0{goto O
}
*_i32(a,uint32(l3))=1
b:ex=int32(*_u8(a,uint32(c)+144))
if ex==0{goto e
}
ey= *_i32(a,uint32(c)+136)
Fn34280(m,ey)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto e
A:ac=l0+19
goto h
B:bR= *_i32(a,uint32(l0)+28)
aB= *_i32(a,uint32(bR)+4)
if aB!=0{goto P
}
aC=9844351
Q:ac=aC
goto h
P:aC=aB
goto Q
a:return
C:I= *_i32(a,uint32(q))
aE= *_i32(a,uint32(q)+52)
aF=Fn37982(m,I,64,aE)
a=m.M
aG=0
if I==aG{ae=ad
af=aG
goto n
}
if aF!=0{goto R
}
r= -1
S:if r== -1{ae=ad
af=0
goto n
}
aH=0
if aH<r{goto T
}
J=aH
U:bW= *_i32(a,uint32(q)+52)
if J<bW{goto V
}
W:ae=I+r
af=aE-r
n:f=x+ -8
*_i32(a,uint32(f)+4)=q
*_i32(a,uint32(f))=25895284
*_i32(a,uint32(h)+52)=af
*_i32(a,uint32(h)+48)=ae
bK= *_i64(a,uint32(c+40))
bL= *_i64(a,uint32(c+48))
*_i64(a,uint32(h)+16)=bL
*_i64(a,uint32(h)+8)=bK
*_i64(a,uint32(h)+40)=bL
*_i64(a,uint32(h)+32)=bK
eB= *_i64(a,uint32(h)+48)
*_i64(a,uint32(h)+24)=eB
g=x+ -40
aI=x+ -48
aJ=x+ -56
aK=0
bZ=m.G0
b=bZ-240
m.G0=b
aL= *_i32(a,uint32(l3))
if aK<aL{goto i
}
aM=0
*_i32(a,uint32(b)+236)=aM
*_i32(a,uint32(b)+188)=40
*_u16(a,uint32(b)+192)=uint16(aM)
*_i32(a,uint32(b)+184)=b+193
if aL== -124{goto X
}
Y:b0= *_i32(a,uint32(aI)+4)
if b0==0{goto Z
}
bM= *_i64(a,uint32(aI))
*_i64(a,uint32(b)+120)=bM
*_i64(a,uint32(b))=bM
Fn35301(m,b+128,b,l3)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(l3))
if 0<b2{goto o
}
aN=0
*_i32(a,uint32(b)+116)=aN
*_i32(a,uint32(b)+68)=40
*_u16(a,uint32(b)+72)=uint16(aN)
*_i32(a,uint32(b)+64)=b+73
aO= *_i32(a,uint32(aJ)+4)
if aO!=0{goto aa
}
aV=aK
ab:b7= *_i32(a,uint32(g)+4)
if 2<=uint32(b7){goto ac
}
bf= *_i32(a,uint32(b)+116)
if bf==0{goto c
}
dr= *_i32(a,uint32(b)+180)
bg=0
*_i32(a,uint32(b)+8)=bg
G=dr+bf+2
ds= *_i32(a,uint32(f))
dt= *_i32(a,uint32(ds)+12)
V=m.T0[dt].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,f,G,G,bg,G,b+8)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if V!=0{goto ad
}
ae: *_i32(a,uint32(l3))=15
c:dE=int32(*_u8(a,uint32(b)+72))
if dE==0{goto o
}
dF= *_i32(a,uint32(b)+64)
Fn34280(m,dF)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
o:dH=int32(*_u8(a,uint32(b)+136))
if dH!=0{goto af
}
ag:dK=int32(*_u8(a,uint32(b)+192))
if dK==0{goto i
}
dL= *_i32(a,uint32(b)+184)
Fn34280(m,dL)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
i:m.G0=b+240
goto D
R:r=aF-I
goto S
T:J=r
goto U
V: *_i32(a,uint32(q)+52)=J
bX= *_i32(a,uint32(q))
bY=0
*_u8(a,uint32(bX+J))=uint8(bY)
goto W
X: *_i32(a,uint32(l3))=0
goto Y
Z: *_i32(a,uint32(l3))=1
goto i
aa:b3= *_i32(a,uint32(aJ))
ag=b3
aP=aO
ah:K=int32(*_i8(a,uint32(ag)))
if uint32((K-48)&255)<10{goto g
}
if uint32((K&223-65)&255)<26{goto g
}
aQ=K-43
aR=(aQ<<7|int32(uint32(aQ&254)>>1))&255
if uint32(aR)<3{goto g
}
if aR==26{goto g
}
*_i32(a,uint32(l3))=1
goto c
ai:aU=0
b6= *_i32(a,uint32(l3))
if aU<b6{goto c
}
aV=aU
goto ab
g:b4=Fn34273(m,b- -64,K,l3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aS=1
aT=aP-aS
if aT!=0{ag=ag+aS
aP=aT
goto ah
}
goto ai
ac:L=aV
k=64
l=0
aj:if L== -1{goto ak
}
z= *_i32(a,uint32(g)+4)
if uint32(z)<=uint32(L){goto j
}
N= *_i32(a,uint32(g))
A=L+1
aX=Fn37982(m,N+A,61,z-A)
a=m.M
if aX==0{goto j
}
i=aX-N
if i== -1{goto j
}
if uint32(z)<=uint32(A){j=A
goto p
}
O=A
al:cd=int32(*_u8(a,uint32(O+N)))
if cd!=32{j=O
goto p
}
aY=O+1
if z!=aY{O=aY
goto al
}
j=z
p:if uint32(j)<uint32(i){goto am
}
ai=i
an:if uint32(i)<=uint32(j){s=ai
goto q
}
P=i
ao:ce=int32(*_u8(a,uint32(P+(N-1))))
if ce==32{goto ap
}
s=P
q:if s==j{goto aq
}
a0=0
*_i32(a,uint32(b)+60)=a0
*_i32(a,uint32(b)+12)=40
*_i32(a,uint32(b)+8)=b+17
*_u16(a,uint32(b)+16)=uint16(a0)
if uint32(j)<uint32(s){goto ar
}
ak=j
as:al=0
cj= *_i32(a,uint32(l3))
if al<cj{t=ak
u=k
v=l
w=al
goto d
}
a4= *_i32(a,uint32(g)+4)
if uint32(i)<=uint32(a4){goto at
}
C= -1
au:a8= *_i32(a,uint32(g))
am=i+1
an= *_i32(a,uint32(g)+4)
if uint32(am)<uint32(an){goto av
}
R=i+1
o=am
r:if C== -1{goto aw
}
E=C
ax:if uint32(E)<uint32(R){goto ay
}
ao=R
az:if uint32(E)<=uint32(o){T=ao
goto s
}
S=E
aA:cl=int32(*_u8(a,uint32(a8-1+S)))
if cl==32{goto aB
}
T=S
s:if o==T{goto aC
}
cm= *_i32(a,uint32(b)+128)
cn= *_i32(a,uint32(b)+8)
ba=Fn37990(m,cm,cn)
a=m.M
if ba==0{goto aD
}
if 0<=ba{ap=k
aq=l
goto t
}
cB= *_i32(a,uint32(b)+116)
if l|base.B2i32(cB==0)!=0{ap=k
aq=l
goto t
}
cC=Fn34273(m,b+184,base.I32_extend8_s(k),l3)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *_i32(a,uint32(b)+128)
cF= *_i32(a,uint32(b)+180)
cG=Fn34270(m,b+184,cE,cF,l3)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=Fn34273(m,b+184,61,l3)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(b)+64)
cL= *_i32(a,uint32(b)+116)
cM=Fn34270(m,b+184,cK,cL,l3)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
ap=59
aq=1
t:cO=Fn34273(m,b+184,base.I32_extend8_s(ap),l3)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(b)+8)
cR= *_i32(a,uint32(b)+60)
cS=Fn34270(m,b+184,cQ,cR,l3)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU=Fn34273(m,b+184,61,l3)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(g))
cX=Fn34270(m,b+184,cW+o,T-o,l3)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bc=aq
aE:F=59
U=bc
aF:ar=1
if C!= -1{goto aG
}
bd= -1
cZ= *_i32(a,uint32(b)+116)
if U|base.B2i32(cZ==0)!=0{t=bd
u=F
v=U
w=ar
goto d
}
c0=Fn34273(m,b+184,base.I32_extend8_s(F),l3)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(b)+128)
c3= *_i32(a,uint32(b)+180)
c4=Fn34270(m,b+184,c2,c3,l3)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=Fn34273(m,b+184,61,l3)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(b)+64)
c9= *_i32(a,uint32(b)+116)
da=Fn34270(m,b+184,c8,c9,l3)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
t=bd
u=F
v=1
w=ar
d:dc=int32(*_u8(a,uint32(b)+16))
if dc!=0{goto aH
}
aI:if w!=0{L=t
k=u
l=v
goto aj
}
goto c
j: *_i32(a,uint32(l3))=1
goto c
aJ:n= *_i32(a,uint32(b)+236)
if n<=0{goto c
}
be=0
*_i32(a,uint32(b)+8)=be
dj= *_i32(a,uint32(f))
dk= *_i32(a,uint32(dj)+12)
as=m.T0[dk].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,f,n,n,be,n,b+8)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if as==0{goto u
}
dm= *_i32(a,uint32(b)+8)
if dm<n{goto u
}
if n!=0{goto aK
}
aL:do= *_i32(a,uint32(f))
dp= *_i32(a,uint32(do)+8)
m.T0[dp].(func(*base.Module,int32,int32,int32))(m,f,as,n)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto c
aM:df=64
*_u8(a,uint32(ah))=uint8(df)
dg= *_i32(a,uint32(f))
dh= *_i32(a,uint32(dg)+8)
m.T0[dh].(func(*base.Module,int32,int32,int32))(m,f,ah,y)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto c
ak:if l!=0{goto aN
}
aO:y= *_i32(a,uint32(g)+4)
aW=0
*_i32(a,uint32(b)+8)=aW
b9= *_i32(a,uint32(f))
ca= *_i32(a,uint32(b9)+12)
ah=m.T0[ca].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,f,y,y,aW,y,b+8)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ah!=0{goto aP
}
aQ: *_i32(a,uint32(l3))=15
goto c
aN:b8= *_i32(a,uint32(l3))
if b8<=0{goto aJ
}
goto aO
aP:cc= *_i32(a,uint32(b)+8)
if y<=cc{goto aM
}
goto aQ
am:ai=j
goto an
ap:aZ=P-1
if uint32(j)<uint32(aZ){P=aZ
goto ao
}
s=ai
goto q
aq: *_i32(a,uint32(l3))=1
goto c
ar:B=j
aR:cf= *_i32(a,uint32(g))
a1=int32(*_i8(a,uint32(cf+B)))
if uint32((a1-48)&255)<10{goto v
}
if uint32((a1&223-65)&255)<26{goto v
}
*_i32(a,uint32(l3))=1
t=B
u=k
v=l
w=0
goto d
aS:ak=s
goto as
v:cg= *_i32(a,uint32(g))
aj=int32(*_i8(a,uint32(cg+B)))
if uint32((aj-65)&255)<26{goto aT
}
a2=aj
aU:ch=Fn34273(m,b+8,a2,l3)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
a3=B+1
if s!=a3{B=a3
goto aR
}
goto aS
aT:a2=aj|32
goto aU
at:a5= *_i32(a,uint32(g))
a6=Fn37982(m,a5+i,59,a4-i)
a=m.M
if a6!=0{goto aV
}
a7= -1
aW:C=a7
goto au
aV:a7=a6-a5
goto aW
av:D=am
aX:ck=int32(*_u8(a,uint32(D+a8)))
if ck!=32{R=D
o=D
goto r
}
Q=D+1
if uint32(Q)<uint32(an){D=Q
goto aX
}
R=Q
o=Q
goto r
aw:E=an
goto ax
ay:ao=E
goto az
aB:a9=S-1
if uint32(o)<uint32(a9){S=a9
goto aA
}
T=ao
goto s
aC: *_i32(a,uint32(l3))=1
t=ak
u=k
v=l
w=al
goto d
aD:bb=1
co= *_i32(a,uint32(b)+116)
if co==0{F=k
U=bb
goto aF
}
cp=Fn34273(m,b+184,base.I32_extend8_s(k),l3)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(b)+128)
cs= *_i32(a,uint32(b)+180)
ct=Fn34270(m,b+184,cr,cs,l3)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn34273(m,b+184,61,l3)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *_i32(a,uint32(b)+64)
cy= *_i32(a,uint32(b)+116)
cz=Fn34270(m,b+184,cx,cy,l3)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
bc=bb
goto aE
aG:t=C
u=F
v=U
w=ar
goto d
aH:dd= *_i32(a,uint32(b)+8)
Fn34280(m,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto aI
u: *_i32(a,uint32(l3))=15
goto c
aK:dn= *_i32(a,uint32(b)+184)
base.MemoryCopy(m,as,dn,n)
goto aL
aY:dw=64
*_u8(a,uint32(V))=uint8(dw)
bh=V+1
bi= *_i32(a,uint32(b)+180)
if bi!=0{goto aZ
}
a0:dy= *_i32(a,uint32(b)+180)
bj=bh+dy
dz=61
*_u8(a,uint32(bj))=uint8(dz)
bk= *_i32(a,uint32(b)+116)
if bk!=0{goto a1
}
a2:dB= *_i32(a,uint32(f))
dC= *_i32(a,uint32(dB)+8)
m.T0[dC].(func(*base.Module,int32,int32,int32))(m,f,V,G)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto c
ad:dv= *_i32(a,uint32(b)+8)
if G<=dv{goto aY
}
goto ae
aZ:dx= *_i32(a,uint32(b)+128)
base.MemoryCopy(m,bh,dx,bi)
goto a0
a1:dA= *_i32(a,uint32(b)+64)
base.MemoryCopy(m,bj+1,dA,bk)
goto a2
af:dI= *_i32(a,uint32(b)+128)
Fn34280(m,dI)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto ag
E:if bl!=7{goto b
}
Fn34395(m,d)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO=0
*_u8(a,uint32(d))=uint8(dO)
goto b
M:bB=av&255
if bB==1{goto a3
}
if bB==2{goto a4
}
bG=0
a5:ab=bG
a6:el= *_i32(a,uint32(c)+188)
*_i32(a,uint32(c)+68)=el
em= *_i32(a,uint32(c)+136)
*_i32(a,uint32(c)+64)=em
en= *_i32(a,uint32(ab)+24)
eL= *_i64(a,uint32(c)+64)
*_i64(a,uint32(c)+24)=eL
Fn33637(m,en+4,c+24)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ay= *_i32(a,uint32(ab)+24)
bH= *_i32(a,uint32(ay)+4)
if bH==0{goto a7
}
er= *_i32(a,uint32(ay)+8)
if er!=0{goto b
}
bI= *_i32(a,uint32(c)+136)
if H==bI{goto b
}
*_i32(a,uint32(c)+56)=bH
*_i32(a,uint32(c)+60)=H-bI
eM= *_i64(a,uint32(c)+56)
*_i64(a,uint32(c)+16)=eM
Fn33637(m,ay+8,c+16)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
et= *_i32(a,uint32(ab)+24)
eu= *_i32(a,uint32(et)+8)
if eu!=0{goto b
}
*_i32(a,uint32(l3))=7
Fn34395(m,d)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=0
*_u8(a,uint32(d))=uint8(ew)
goto b
F:au=bn-at
goto G
H:H=au+at
goto I
J:bo=int32(*_u8(a,uint32(d)))
if bo!=1{bs=bo
goto N
}
goto b
K:br=bq
goto L
f:if bs&255==2{goto a8
}
aa=0
a9:bA= *_i32(a,uint32(aa)+24)
d4= *_i32(a,uint32(bA)+8)
Fn33742(m,d4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(bA)+8)=0
d6= *_i32(a,uint32(c)+188)
*_i32(a,uint32(c)+108)=d6
d7= *_i32(a,uint32(c)+136)
*_i32(a,uint32(c)+104)=d7
d8= *_i32(a,uint32(aa)+24)
eD= *_i64(a,uint32(c)+104)
*_i64(a,uint32(c)+8)=eD
Fn33637(m,d8+4,c+8)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(aa)+24)
eb= *_i32(a,uint32(ea)+4)
if eb!=0{goto b
}
*_i32(a,uint32(l3))=7
Fn34395(m,d)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed=0
*_u8(a,uint32(d))=uint8(ed)
goto b
O:p= *_i32(a,uint32(ax)+52)
bz= *_i32(a,uint32(ax))
if bz==Y{Z=p
goto k
}
if p<=0{Z=p
goto k
}
if by<p{Z=p
goto k
}
if p!=0{goto ba
}
bb:d2= *_i32(a,uint32(ax)+52)
Z=d2
k:d3=Fn35781(m,Y,by,Z,l3)
a=m.M
goto b
ba:base.MemoryCopy(m,Y,bz,p)
goto bb
a8:aa=d
goto a9
a3:eE= *_i64(a,uint32(d)+24)
*_i64(a,uint32(c)+96)=eE
eF= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+88)=eF
eG= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+80)=eG
eH= *_i64(a,uint32(d))
*_i64(a,uint32(c)+72)=eH
bC=c+72
bD=bC|5
bE=c+82
ee=m.G0
e=ee-48
m.G0=e
bF=bC|1
*_i32(a,uint32(e)+40)=bF
ef=Fn37997(m,bF)
a=m.M
*_i32(a,uint32(e)+32)=bD
*_i32(a,uint32(e)+44)=ef
eg=Fn37997(m,bD)
a=m.M
*_i32(a,uint32(e)+24)=bE
*_i32(a,uint32(e)+36)=eg
eh=Fn37997(m,bE)
a=m.M
*_i32(a,uint32(e)+28)=eh
ei=int32(*_u8(a,uint32(c+86)))
eI= *_i64(a,uint32(e)+40)
*_i64(a,uint32(e)+16)=eI
eJ= *_i64(a,uint32(e)+32)
*_i64(a,uint32(e)+8)=eJ
eK= *_i64(a,uint32(e)+24)
*_i64(a,uint32(e))=eK
Fn34394(m,d,e+16,e+8,e,ei)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
m.G0=e+48
ek=int32(*_u8(a,uint32(d)))
if ek!=0{ab=d
goto a6
}
*_i32(a,uint32(l3))=7
goto b
a4:bG=d
goto a5
a7: *_i32(a,uint32(l3))=7
Fn34395(m,d)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=0
*_u8(a,uint32(d))=uint8(eq)
goto b
}
func Fn36025(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a0,cx,cy,cz,b,c,cA,aj,cB,w,ak,al,am,an,ao,x int32
var ap,aq,ar,as,at,cC,cD,i,cE,y,cF,cG,cH,cI,cJ,d int32
var z,s,a1,a2,cK,G,o,a3,a4,e,a5,a6,a7,a8,au,P int32
var a9,av,ba,bb,aw,Q,bc,ax,bd,ay,az,R,be,aA,bf,bg int32
var bh,j,k,p,A,cL,aB,S,T,aC,bi,aD,bj,bk,aE,U int32
var V,aF,bl,bm,bn,aG,W,aH,bo,aI,bp,bq,aJ,q,t,cM int32
var aK,cN,cO,cP,br,bs,bt,B,X,cQ,cR,cS,Y,Z,bu,r int32
var C,bv,bw,aL,D,aM,H,bx,aN,by,bz,aa,ab,bA,bB,cT int32
var bC,bD,aO,E,aP,I,bE,aQ,bF,bG,ac,ad,bH,bI,cU,cV int32
var cW,aR,cX,ae,bJ,aS,J,bK,bL,bM,cY,bN,F,u,cZ,c0 int32
var c1,c2,c3,c4,c5,af,c6,c7,c8,c9,da,db,dc,dd,de,df int32
var dg,dh,di,aT,dj,dk,bO,dl,bP,dm,dn,do,dp,dq,dr,K int32
var aU,bQ,bR,bS,ds,dt,du,bT,bU,l,dv,dw,dx,bV,bW,bX int32
var bY,dy,dz,dA,dB,dC,dD,dE,bZ,b0,aV,dF,dG,b1,dH,b2 int32
var b3,b4,L,v,dI,N,dJ,dK,dL,dM,aW,dN,dO,dP,dQ,dR int32
var dS,dT,dU,dV,b5,b6,b7,dW,dX,dY,dZ,d0,d1,d2,d3,d4 int32
var d5,d6,d7,d8,d9,ea,eb,b8,b9,O,ca,aX,ec,ed,ee,ef int32
var ag,eg,cb,cc,aY,eh,ei,cd,ce,ej,ek,el,em,en,eo,cf int32
var ep,cg,eq,er,es,et,eu,ch,ev,ci,ew,ex,ey,ez,eA,eB int32
var eC,eD,eE,eF,eG,eH,eI,cj,eJ,ck,eK,eL,eM,eN,eO,eP int32
var eQ,eR,eS,eT,eU,eV,eW,eX,eY,ah,eZ,e0,e1,e2,cl,e3 int32
var e4,e5,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj int32
var fk,cm,cn,co,n,g,fl,h,fm,fn,fo,fp,cp,fq,fr,fs int32
var ft,fu,fv,fw,fx,fy,fz,cq,fA,fB,fC,fD,fE,fF,fG,fH int32
var fI,fJ,ai,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW int32
var fX,fY,fZ,f0,f1,f2,f3,f4,cr,f5,f6,f7,f8,f9,ga,gb int32
var gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,cs,ct int32
var aZ,gr,cu,cv,gs,gt,gu,cw,gv,gw,gx,gy,gz,gA,gB,gC int32
var gD,gE,f int32
var gF,gG,gH,gI int64
_,_,_,_,_,_,_,_=cG,cI,dF,dX,es,e8,fa,fc
a0=0
cx=m.G0
cy=m.G4
if cx-cy<65536{goto P
}
cz=m.G0
b=cz-1472
m.G0=b
c= *_i32(a,uint32(l0)+164)
if l2!=0{goto Q
}
R:aj= *_i32(a,uint32(l0)+212)
if aj==0{goto S
}
if 513<=aj{goto T
}
w=aj
U:if 768<w{goto V
}
ak=0
W:if 769<w{goto X
}
al=ak
Y:if 770<w{goto Z
}
am=al
aa:if 771<w{goto ab
}
an=am
ac:if 772<w{goto ad
}
ao=an
ae:if ao!=0{gG= *_i64(a,uint32(c)+192)
*_i64(a,uint32(c)+192)=gG|base.I64_extend_i32_u(ao)
}
S:x= *_i32(a,uint32(l0)+216)
if x==0{goto af
}
if x<772{goto ag
}
ap=0
ah:if x<771{goto ai
}
aq=ap
aj:if x<770{goto ak
}
ar=aq
al:if x<769{goto am
}
as=ar
an:if x<768{goto ao
}
at=as
ap:if at!=0{gH= *_i64(a,uint32(c)+192)
*_i64(a,uint32(c)+192)=gH|base.I64_extend_i32_u(at)
}
af:cC= *_i32(a,uint32(l0)+196)
if cC==0{goto l
}
cD= *_i32(a,uint32(l1)+20)
i=Fn16426(m,c)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if i==0{af=a0
goto m
}
y=b+1472
cF=0
*_u8(a,uint32(b)+448)=uint8(cF)
cG=Fn16397(m,i,9844351)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=Fn16467(m,i,9331010)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
d=cD
z=b+448
s=a0
aq:a1=58
a2=Fn37989(m,d,a1)
a=m.M
cK=int32(*_u8(a,uint32(a2)))
if cK==a1{goto ar
}
G=0
as:if G!=0{goto at
}
aK=d
au:cN=Fn16397(m,i,aK)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{goto n
}
if i==0{goto o
}
cP= *_i32(a,uint32(i))
if cP!=0{goto o
}
br= *_i32(a,uint32(i)+1000)
if br!=0{B=br
goto v
}
bs= *_i32(a,uint32(i)+4)
if bs==0{goto o
}
bt= *_i32(a,uint32(bs)+8)
if bt!=0{B=bt
goto v
}
o:B=0
v:if B==0{F=z
u=s
goto i
}
X=0
if B==X{Y=X
goto w
}
cQ= *_i32(a,uint32(B))
if cQ<=X{Y=X
goto w
}
cR= *_i32(a,uint32(B)+4)
cS= *_i32(a,uint32(cR+0))
Y=cS
w:if Y==0{goto av
}
Z= *_i32(a,uint32(Y)+32)
if Z==769{goto aw
}
switch Z-768{case 0:goto ax
case 1:goto ay
case 2:goto az
case 3:goto aA
case 4:bu=9402257
goto aB
default:}
switch Z-65277{case 0:goto aC
case 1:goto aD
case 2:goto aE
default:}
if Z==256{goto aF
}
aD:bu=8707918
aB:r=bu
d:C=r
x:bv=8438710
bw=int32(*_u8(a,uint32(C)))
if bw==0{goto aG
}
aL=C+1
D=bv
aM=3
H=bw
aH:bx=int32(*_u8(a,uint32(D)))
if H!=bx{aa=D
ab=H
goto p
}
if bx==0{aa=D
ab=H
goto p
}
if aM==0{aa=D
ab=H
goto p
}
aN=1
by=D+aN
bz=int32(*_u8(a,uint32(aL)))
if bz!=0{aL=aL+aN
D=by
aM=aM-aN
H=bz
goto aH
}
aa=by
ab=0
p:bA=aa
bB=ab
aI:cT=int32(*_u8(a,uint32(bA)))
if bB-cT!=0{goto n
}
bC=9402498
bD=int32(*_u8(a,uint32(C+4)))
if bD==0{goto aJ
}
aO=C+5
E=bC
aP=2
I=bD
aK:bE=int32(*_u8(a,uint32(E)))
if I!=bE{ac=E
ad=I
goto q
}
if bE==0{ac=E
ad=I
goto q
}
if aP==0{ac=E
ad=I
goto q
}
aQ=1
bF=E+aQ
bG=int32(*_u8(a,uint32(aO)))
if bG!=0{aO=aO+aQ
E=bF
aP=aP-aQ
I=bG
goto aK
}
ac=bF
ad=0
q:bH=ac
bI=ad
aL:cU=int32(*_u8(a,uint32(bH)))
if bI-cU<0{goto n
}
cV=int32(*_u8(a,uint32(b)+448))
if cV!=0{goto aM
}
bJ=z
aN:aS=aK
J=bJ
aO:bK=int32(*_u8(a,uint32(aS)))
if bK==0{goto aP
}
*_u8(a,uint32(J))=uint8(bK)
bL=1
bM=J+bL
if bM!=y{aS=aS+bL
J=bM
goto aO
}
F=y
u=s
i:if G!=0{goto aQ
}
aR:Fn16430(m,i)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=int32(*_u8(a,uint32(b)+448))
if c0==0{af=u
goto m
}
c1=Fn16393(m,c,b+448)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1!=0{af=u
goto m
}
c3= *(*int32)(unsafe.Add(a,_consts[43]))
if c3==0{goto b
}
c4= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(b)+304)=c4
Fn36001(m,-1,9801691,b+304)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
b:Fn36026(m,l3)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
f= -1
c:m.G0=b+1472
return f
P:base.Wasm_trap_unreachable()
for{}
Q:Fn16432(m,c,9240564,8)
a=m.M
cA=m.ExcPending
if cA==0{goto R
}
a:return 0
T:gF= *_i64(a,uint32(c)+192)
*_i64(a,uint32(c)+192)=gF& -33554433
cB= *_i32(a,uint32(l0)+212)
w=cB
goto U
V:ak=33554432
goto W
X:al=ak|67108864
goto Y
Z:am=al|268435456
goto aa
ab:an=am|134217728
goto ac
ad:ao=an|536870912
goto ae
ag:ap=536870912
goto ah
ai:aq=ap|134217728
goto aj
ak:ar=aq|268435456
goto al
am:as=ar|67108864
goto an
ao:at=as|33554432
goto ap
l:db= *_i32(a,uint32(l0)+188)
if db!=0{goto j
}
dc= *_i32(a,uint32(l0)+192)
if dc!=0{goto j
}
dd= *_i32(a,uint32(l0)+224)
if dd!=0{goto j
}
de= *_i32(a,uint32(l0)+244)
if de!=0{goto j
}
df=Fn16488(m,c)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df!=0{goto k
}
dh= *(*int32)(unsafe.Add(a,_consts[43]))
if dh==0{goto b
}
Fn36001(m,-1,8574781,0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto b
m:if af==0{goto l
}
c6=Fn16466(m,c,af)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6!=0{goto l
}
c8= *(*int32)(unsafe.Add(a,_consts[43]))
if c8==0{goto b
}
c9= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(b)+288)=c9
Fn36001(m,-1,9801655,b+288)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto b
ar:G=a2
goto as
at:o=b+320
a3=63
a4=G-d
if a3<=a4{goto aS
}
e=a4
aT:if(o^d)&3!=0{goto aU
}
a5=0
a6=base.B2i32(e!=a5)
if d&3==a5{goto aV
}
if e==0{goto aW
}
a7=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(o))=uint8(a7)
if a7==0{goto aX
}
a8=1
au=b+321
P=e-a8
a9=0
av=d+a8
if av&3==a9{goto y
}
if P==0{goto y
}
ba=int32(*_u8(a,uint32(av)))
*_u8(a,uint32(au))=uint8(ba)
if ba==0{q=P
t=au
goto e
}
bb=2
aw=b+322
Q=e-bb
bc=0
ax=d+bb
if ax&3==bc{goto z
}
if Q==0{goto z
}
bd=int32(*_u8(a,uint32(ax)))
*_u8(a,uint32(aw))=uint8(bd)
if bd==0{q=Q
t=aw
goto e
}
ay=3
az=b+323
R=e-ay
be=0
aA=d+ay
if aA&ay==be{goto A
}
if R==0{goto A
}
bf=int32(*_u8(a,uint32(aA)))
*_u8(a,uint32(az))=uint8(bf)
if bf==0{q=R
t=az
goto e
}
bg=4
bh=e-bg
j=bh
k=b+324
p=d+bg
A=base.B2i32(bh!=0)
f:if A==0{aJ=k
goto B
}
cL=int32(*_u8(a,uint32(p)))
if cL==0{goto aY
}
if uint32(j)<4{U=j
V=k
aF=p
goto C
}
aB=j
S=k
T=p
aZ:aC= *_i32(a,uint32(T))
bi= -2139062144
if(16843008-aC|aC)&bi!=bi{bl=aB
bm=S
bn=T
goto a0
}
*_i32(a,uint32(S))=aC
aD=4
bj=S+aD
bk=T+aD
aE=aB-aD
if 3<uint32(aE){aB=aE
S=bj
T=bk
goto aZ
}
U=aE
V=bj
aF=bk
C:if U==0{aJ=V
goto B
}
bl=U
bm=V
bn=aF
a0:aG=bl
W=bm
aH=bn
a1:bo=int32(*_u8(a,uint32(aH)))
*_u8(a,uint32(W))=uint8(bo)
if bo==0{goto a2
}
aI=1
bp=W+aI
bq=aG-aI
if bq!=0{aG=bq
W=bp
aH=aH+aI
goto a1
}
aJ=bp
B:q=0
t=aJ
e:if q!=0{goto a3
}
a4:cM=0
*_u8(a,uint32(o+e))=uint8(cM)
aK=o
goto au
aS:e=a3
goto aT
aU:U=e
V=o
aF=d
goto C
aV:j=e
k=o
p=d
A=a6
goto f
aW:j=e
k=o
p=d
A=a6
goto f
aX:q=e
t=o
goto e
y:j=P
k=au
p=av
A=base.B2i32(P!=a9)
goto f
z:j=Q
k=aw
p=ax
A=base.B2i32(Q!=bc)
goto f
A:j=R
k=az
p=aA
A=base.B2i32(R!=be)
goto f
aY:q=j
t=k
goto e
a2:q=aG
t=W
goto e
a3:base.MemoryFill(m,t,int32(0),q)
goto a4
n:if s!=0{goto a5
}
bN=d
a6:F=z
u=bN
goto i
av:C=9542638
goto x
aw:C=9433096
goto x
aF:r=9364997
goto d
aC:r=9412259
goto d
aE:r=9413517
goto d
ax:r=9396827
goto d
ay:r=9413518
goto d
az:r=9425258
goto d
aA:r=9412260
goto d
aG:bA=bv
bB=0
goto aI
aJ:bH=bC
bI=0
goto aL
aM:cW=58
*_u8(a,uint32(z))=uint8(cW)
aR=z+1
if y!=aR{goto a7
}
ae=y
a8:if uint32(y)<=uint32(ae){F=ae
u=s
goto i
}
bJ=ae
goto aN
a7:cX=0
*_u8(a,uint32(aR))=uint8(cX)
ae=aR
goto a8
aP:cY=0
*_u8(a,uint32(J))=uint8(cY)
F=J
u=s
goto i
a5:bN=s
goto a6
aQ:if uint32(F)<uint32(y){d=G+1
z=F
s=u
goto aq
}
goto aR
a9:gA= *(*int32)(unsafe.Add(a,_consts[43]))
if gA==0{goto b
}
gB= *_i32(a,uint32(l0)+244)
gC= *_i32(a,uint32(gB+L<<2))
*_i32(a,uint32(b)+224)=gC
Fn36001(m,-1,9821282,b+224)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
goto b
k:ch= *_i32(a,uint32(l0)+232)
if ch!=0{goto ba
}
eB= *_i32(a,uint32(l0)+176)
if eB==0{goto r
}
eC= *_i32(a,uint32(l1))
eD=Fn16546(m,c,eC)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if eD!=0{goto r
}
eF= *(*int32)(unsafe.Add(a,_consts[43]))
if eF==0{goto b
}
eG= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(b)+176)=eG
Fn36001(m,-1,9821796,b+176)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto b
j:if l2!=0{goto bb
}
bc:bO= *_i32(a,uint32(l0)+224)
if bO==0{goto bd
}
*_i32(a,uint32(b)+448)=bO
dl= *_i32(a,uint32(l0)+220)
bP=Fn20022(m,0,b+448,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(c)+20)
do=Fn19857(m,dn,bP)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if do!=0{K=bP
goto D
}
dq= *(*int32)(unsafe.Add(a,_consts[43]))
if dq==0{goto b
}
Fn36001(m,-1,8899439,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto b
bb:aT=Fn19435(m)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if aT!=0{goto be
}
bf:Fn16368(m,c,aT)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto bc
be: *_i32(a,uint32(aT)+24)=23107
goto bf
D:aU= *_i32(a,uint32(l1)+16)
bQ= *_i32(a,uint32(l1)+12)
if bQ==0{goto bg
}
bR=0
*_i32(a,uint32(b)+448)=bR
if aU!=0{goto E
}
bT=bQ
bU=bR
l=b+448
bh:dv=Fn16489(m,c,bT,bU)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if dv==0{goto bi
}
if l==b+448{goto F
}
dB= *_i32(a,uint32(l)+4)
if dB==0{goto G
}
dC= *_i32(a,uint32(c)+20)
dD=Fn19854(m,dC,27911104)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
bZ= *_i32(a,uint32(l)+4)
if bZ==0{goto G
}
b0=bZ
aV=l+8
bj:dF=Fn19846(m,dD,2,b0,1)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
b1= *_i32(a,uint32(aV))
if b1!=0{b0=b1
aV=aV+4
goto bj
}
G:Fn36002(m,l)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
F:b2= *_i32(a,uint32(l0)+244)
if b2==0{goto s
}
b3= *_i32(a,uint32(b2))
if b3==0{goto s
}
b4=b3
L=0
bk:v=Fn19460(m,b4)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if v==0{goto a9
}
bl:N=Fn19461(m,v)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if N!=0{goto bm
}
d0=Fn19462(m,v)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0!=0{goto H
}
d2=Fn19463(m,v)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2==0{goto H
}
d4= *(*int32)(unsafe.Add(a,_consts[43]))
if d4!=0{goto bn
}
bo:Fn36026(m,l3)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
Fn19464(m,v)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
f= -1
goto c
bd:K=0
goto D
E:bS=Fn36004(m,aU,9360477)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
dt= *_i32(a,uint32(bS))
du= *_i32(a,uint32(l1)+12)
bT=du
bU=dt
l=bS
goto bh
bg:if aU==0{goto F
}
*_i32(a,uint32(b)+448)=0
goto E
bi:dx= *(*int32)(unsafe.Add(a,_consts[43]))
if dx!=0{goto bp
}
bq:Fn36026(m,l3)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if b+448!=l{goto br
}
bs:f= -1
goto c
bp:bV= *_i32(a,uint32(l0)+188)
bW= *_i32(a,uint32(l))
if bW!=0{goto bt
}
bX=9844351
bu: *_i32(a,uint32(b)+276)=bX
if bV!=0{goto bv
}
bY=9844351
bw: *_i32(a,uint32(b)+272)=bY
Fn36001(m,-1,9820435,b+272)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto bq
bt:bX=bW
goto bu
bv:bY=bV
goto bw
br:Fn36002(m,l)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto bs
s:if l2!=0{goto bx
}
if K==0{goto k
}
by:Fn20024(m,K)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto k
bm:dK= *_i32(a,uint32(N))
if dK!=5{goto g
}
dL= *_i32(a,uint32(N))
if dL==5{goto bz
}
aW=0
bA:dN= *_i32(a,uint32(c)+20)
dO=Fn19857(m,dN,aW)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if dO==0{goto bB
}
if l2==0{goto g
}
b5= *_i32(a,uint32(c)+184)
if b5==0{goto g
}
b6= *_i32(a,uint32(aW)+40)
if b6==0{goto g
}
b7=Fn19983(m,b6)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if b7==0{goto g
}
dX=Fn19448(m,b5,b7)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
g:Fn19459(m,N)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto bl
bz:dM= *_i32(a,uint32(N)+4)
aW=dM
goto bA
bB:dQ= *(*int32)(unsafe.Add(a,_consts[43]))
if dQ!=0{goto bC
}
bD:Fn36026(m,l3)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn19464(m,v)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
f= -1
goto c
bC:dR= *_i32(a,uint32(l0)+244)
dS= *_i32(a,uint32(dR+L<<2))
*_i32(a,uint32(b)+256)=dS
Fn36001(m,-1,9821553,b+256)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto bD
H:Fn19464(m,v)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb= *_i32(a,uint32(l0)+244)
b8=L+1
b9= *_i32(a,uint32(eb+b8<<2))
if b9!=0{b4=b9
L=b8
goto bk
}
goto s
bn:d5= *_i32(a,uint32(l0)+248)
d6= *_i32(a,uint32(d5+L<<2))
*_i32(a,uint32(b)+240)=d6
Fn36001(m,-1,9821600,b+240)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto bo
bx:O= *_i32(a,uint32(c)+184)
ca= *_i32(a,uint32(l1)+16)
aX= *_i32(a,uint32(l1)+12)
if aX==0{goto I
}
ec=Fn16375(m,O,aX)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if ec!=0{goto I
}
ee= *(*int32)(unsafe.Add(a,_consts[43]))
if ee==0{goto b
}
*_i32(a,uint32(b)+208)=aX
Fn36001(m,-1,9820543,b+208)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto b
I:if ca!=0{goto bE
}
bF:if K!=0{goto bG
}
if O==0{goto b
}
goto k
bE:ag=Fn36004(m,ca,9360477)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
cb= *_i32(a,uint32(ag))
if cb==0{goto J
}
cc=cb
aY=ag
bH:eh=Fn16377(m,O,cc)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if eh!=0{goto bI
}
ej= *(*int32)(unsafe.Add(a,_consts[43]))
if ej!=0{goto bJ
}
bK:Fn36002(m,ag)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto b
J:Fn36002(m,ag)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto bF
bI:cd=aY+4
ce= *_i32(a,uint32(cd))
if ce!=0{cc=ce
aY=cd
goto bH
}
goto J
bJ:ek= *_i32(a,uint32(aY))
*_i32(a,uint32(b)+192)=ek
Fn36001(m,-1,9820495,b+192)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto bK
bG:eo= *_i32(a,uint32(K)+40)
cf=Fn19983(m,eo)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if cf!=0{goto bL
}
cg=0
bM:if cg==0{goto bN
}
es=Fn19448(m,O,cf)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto by
bL:cg=O
goto bM
bN:eq= *(*int32)(unsafe.Add(a,_consts[43]))
if eq==0{goto b
}
Fn36001(m,-1,9755913,0)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
goto b
r:cj= *_i32(a,uint32(l0)+240)
if cj!=0{goto bO
}
eP= *_i32(a,uint32(l0)+180)
if eP==0{goto t
}
eQ= *_i32(a,uint32(l1)+4)
eR=Fn16545(m,c,eQ,1)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if eR!=0{goto t
}
eT= *(*int32)(unsafe.Add(a,_consts[43]))
if eT==0{goto b
}
eU= *_i32(a,uint32(l0)+180)
*_i32(a,uint32(b)+160)=eU
Fn36001(m,-1,9821670,b+160)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
goto b
bP:Fn20024(m,ci)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
goto r
ba: *_i32(a,uint32(b)+448)=ch
ev= *_i32(a,uint32(l0)+228)
ci=Fn20022(m,0,b+448,ev)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex=Fn16543(m,c,ci)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if ex!=0{goto bP
}
ez= *(*int32)(unsafe.Add(a,_consts[43]))
if ez==0{goto b
}
Fn36001(m,-1,9811145,0)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto b
t:if l2==0{goto K
}
eX= *_i32(a,uint32(l0)+184)
if eX==0{goto K
}
eY= *_i32(a,uint32(l1)+8)
ah=Fn17250(m,eY,8685424)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if ah==0{goto bQ
}
cl=Fn19139(m,ah)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if cl==0{goto bR
}
fa=Fn17198(m,ah)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc=Fn16510(m,c,cl)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
K:fe= *_i32(a,uint32(l0)+208)
if fe==0{goto L
}
ff= *_i32(a,uint32(l1)+32)
fg=Fn16463(m,c,92,0,ff)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if fg!=0{goto L
}
fi= *(*int32)(unsafe.Add(a,_consts[43]))
if fi==0{goto b
}
fj= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(b)+112)=fj
Fn36001(m,-1,9821636,b+112)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto b
bS:Fn18570(m,ck)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto t
bO: *_i32(a,uint32(b)+448)=cj
eJ= *_i32(a,uint32(l0)+236)
ck=Fn17066(m,0,b+448,eJ)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL=Fn16544(m,c,ck)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if eL!=0{goto bS
}
eN= *(*int32)(unsafe.Add(a,_consts[43]))
if eN==0{goto b
}
Fn36001(m,-1,9794237,0)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
goto b
bQ:e0= *(*int32)(unsafe.Add(a,_consts[43]))
if e0==0{goto b
}
e1= *_i32(a,uint32(l0)+184)
*_i32(a,uint32(b)+128)=e1
Fn36001(m,-1,9821705,b+128)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
goto b
bR:e4= *(*int32)(unsafe.Add(a,_consts[43]))
if e4!=0{goto bT
}
bU:Fn36026(m,l3)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8=Fn17198(m,ah)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
f= -1
goto c
bT:e5= *_i32(a,uint32(l0)+184)
*_i32(a,uint32(b)+144)=e5
Fn36001(m,-1,9821750,b+144)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
goto bU
L:cm= *_i32(a,uint32(l0)+248)
if cm==0{goto u
}
cn= *_i32(a,uint32(cm))
if cn==0{goto u
}
co=cn
n=0
bV:g=Fn19460(m,co)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if g==0{goto bW
}
bX:h=Fn19461(m,g)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if h!=0{goto bY
}
ge=Fn19462(m,g)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if ge!=0{goto M
}
gg=Fn19463(m,g)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if gg==0{goto M
}
gi= *(*int32)(unsafe.Add(a,_consts[43]))
if gi!=0{goto bZ
}
b0:Fn36026(m,l3)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
Fn19464(m,g)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
f= -1
goto c
bW:gw= *(*int32)(unsafe.Add(a,_consts[43]))
if gw==0{goto b
}
gx= *_i32(a,uint32(l0)+248)
gy= *_i32(a,uint32(gx+n<<2))
*_i32(a,uint32(b))=gy
Fn36001(m,-1,9821282,b)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
goto b
u: *_i32(a,uint32(c)+176)=23108
aZ= *_i32(a,uint32(l0)+256)
if uint32(aZ)<=2{goto b1
}
cu=1
b2:if aZ==3{goto b3
}
cv=23110
b4: *_i32(a,uint32(c)+276)=cv
*_i32(a,uint32(c)+236)=cu
gs= *_i32(a,uint32(l0)+264)
if gs==0{goto N
}
gt= *_i32(a,uint32(c)+20)
gu= *_i32(a,uint32(l0)+264)
switch gu-1{case 0:cw=4
goto O
case 1:goto b5
default:}
N:gI= *_i64(a,uint32(c)+192)
*_i64(a,uint32(c)+192)=gI|4194304
f=0
goto c
bY:fn= *_i32(a,uint32(h))
switch fn-2{case 0:goto b6
default:case 2:goto b7
case 3:goto b8
case 4:goto b9
}
h:Fn19459(m,h)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
goto bX
b9:f2= *_i32(a,uint32(c)+20)
f3= *_i32(a,uint32(h))
if f3==6{goto ca
}
cr=0
cb:f5=Fn19859(m,f2,cr)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
if f5!=0{goto h
}
f7= *(*int32)(unsafe.Add(a,_consts[43]))
if f7!=0{goto cc
}
cd:Fn36026(m,l3)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
Fn19464(m,g)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
f= -1
goto c
b8:fI= *_i32(a,uint32(h))
if fI==5{goto ce
}
ai=0
cf:fK=Fn19721(m,ai)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
if fK==0{goto cg
}
fU=Fn16463(m,c,14,0,ai)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if fU!=0{goto h
}
fW= *(*int32)(unsafe.Add(a,_consts[43]))
if fW!=0{goto ch
}
ci:Fn36026(m,l3)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
Fn19464(m,g)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
f= -1
goto c
b7:fy= *_i32(a,uint32(h))
if fy==4{goto cj
}
cq=0
ck:fA=Fn16544(m,c,cq)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA!=0{goto h
}
fC= *(*int32)(unsafe.Add(a,_consts[43]))
if fC!=0{goto cl
}
cm:Fn36026(m,l3)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
Fn19464(m,g)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
f= -1
goto c
b6:fo= *_i32(a,uint32(h))
if fo==2{goto cn
}
cp=0
co:fq=Fn16510(m,c,cp)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if fq!=0{goto h
}
fs= *(*int32)(unsafe.Add(a,_consts[43]))
if fs!=0{goto cp
}
cq:Fn36026(m,l3)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
Fn19464(m,g)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
f= -1
goto c
cn:fp= *_i32(a,uint32(h)+4)
cp=fp
goto co
cp:ft= *_i32(a,uint32(l0)+248)
fu= *_i32(a,uint32(ft+n<<2))
*_i32(a,uint32(b)+32)=fu
Fn36001(m,-1,9821360,b+32)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto cq
cj:fz= *_i32(a,uint32(h)+4)
cq=fz
goto ck
cl:fD= *_i32(a,uint32(l0)+248)
fE= *_i32(a,uint32(fD+n<<2))
*_i32(a,uint32(b)+48)=fE
Fn36001(m,-1,9821313,b+48)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
goto cm
ce:fJ= *_i32(a,uint32(h)+4)
ai=fJ
goto cf
cg:fM=Fn16543(m,c,ai)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if fM!=0{goto h
}
fO= *(*int32)(unsafe.Add(a,_consts[43]))
if fO!=0{goto cr
}
cs:Fn36026(m,l3)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
Fn19464(m,g)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
f= -1
goto c
cr:fP= *_i32(a,uint32(l0)+248)
fQ= *_i32(a,uint32(fP+n<<2))
*_i32(a,uint32(b)+64)=fQ
Fn36001(m,-1,9821441,b- -64)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
goto cs
ch:fX= *_i32(a,uint32(l0)+248)
fY= *_i32(a,uint32(fX+n<<2))
*_i32(a,uint32(b)+80)=fY
Fn36001(m,-1,9821493,b+80)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
goto ci
ca:f4= *_i32(a,uint32(h)+4)
cr=f4
goto cb
cc:f8= *_i32(a,uint32(l0)+248)
f9= *_i32(a,uint32(f8+n<<2))
*_i32(a,uint32(b)+96)=f9
Fn36001(m,-1,9821402,b+96)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
goto cd
M:Fn19464(m,g)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *_i32(a,uint32(l0)+248)
cs=n+1
ct= *_i32(a,uint32(gq+cs<<2))
if ct!=0{co=ct
n=cs
goto bV
}
goto u
bZ:gj= *_i32(a,uint32(l0)+248)
gk= *_i32(a,uint32(gj+n<<2))
*_i32(a,uint32(b)+16)=gk
Fn36001(m,-1,9821600,b+16)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
goto b0
b1:gr=int32(*_u8(a,uint32(aZ)+uint32(_consts[44])))
cu=gr
goto b2
b3:cv=23109
goto b4
O:gv= *_i32(a,uint32(gt)+16)
Fn19941(m,gv,cw)
a=m.M
goto N
b5:cw=12
goto O
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
