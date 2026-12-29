//go:build !arm64 && !amd64

package p148
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p147"
"unsafe"
)
func Fn809(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return-1
}
func Fn2825(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,b7,c,b8,ak,b9,U,s,ca,cb,cc,al,am,cd,an,ao int32
var ce,cf,cg,ap,d,ch,V,t,ci,cj,ck,aq,ar,cl,as,at int32
var cm,cn,co,au,e,cp,A,B,av,cq,p,cr,cs,f,ct,W int32
var cu,aw,E,X,cv,ax,cw,cx,ay,F,az,cy,u,v,aA,cz int32
var Y,aB,aC,cA,aD,cB,aE,aF,aG,G,aH,H,aI,aJ,aK,aL int32
var aM,aN,g,h,aO,aP,aQ,aR,aS,aT,aU,aV,cC,q,cD,cE int32
var i,cF,Z,cG,aW,I,aa,cH,aX,cI,cJ,aY,J,aZ,cK,w int32
var x,a0,cL,ab,a1,a2,cM,a3,cN,a4,a5,a6,K,a7,L,a8 int32
var a9,ba,bb,bc,bd,j,k,be,bf,bg,bh,bi,bj,bk,bl,cO int32
var r,cP,cQ,l,cR,ac,cS,bm,N,ad,cT,bn,cU,cV,bo,O int32
var bp,cW,y,z,bq,cX,ae,br,bs,cY,bt,cZ,bu,bv,bw,P int32
var bx,Q,by,bz,bA,bB,bC,bD,n,o,bE,bF,bG,bH,bI,bJ int32
var bK,bL,c0,c1,c2,c3,c4,c5,af,ag,c6,b,bM,c7,c8,c9 int32
var da,db,bN,dc,dd,bO,bP,de,df,dg,dh,bQ,di,dj,bR,bS int32
var C,bT,bU,dk,dl,ah,ai,bV,bW,bX,bY,bZ,D,b0,dm,b1 int32
var dn,do,b2,dp,b3,dq,dr,ds,dt,du,R,S,T,dv,dw,dx int32
var dy,dz,dA int32
var b4,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,b5,dL,dM,dN,dO int64
var dP,dQ,dR,dS,dT,dU,b6,dV,dW,dX,dY,dZ,d0,d1,d2,d3 int64
var d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej int64
var ek,el,em int64
aj=0
b7=m.G0
c=b7-80
m.G0=c
b8= *_i32(a,uint32(l0)+28)
if b8!=2{goto p
}
U=1
s=l0+48
ca=Fn2785(m,s,c+76,U,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{goto q
}
V=2
t=l0- -64
ci=Fn2785(m,t,c+72,V,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci!=0{goto r
}
ck= *(*int32)(unsafe.Add(a,_consts[0]))
if ck!=0{A=V
B=t
goto d
}
aq=int32(*_u8(a,uint32(t)+8))
if aq==10{goto s
}
as=t
at=aq
t:switch at&255-2{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8,9,13,15:goto C
case 10:goto D
case 11:goto E
case 12:goto F
case 14:goto G
case 16:goto H
case 17:goto I
default:au=8793884
}
J:e=au
b: *_i32(a,uint32(c))=e
Fn11510(m,2,8752155,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
A=V
B=t
d:av=0
Fn11503(m,1,A,av,av,B)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
K:m.G0=c+80
return
r:p= *(*int32)(unsafe.Add(a,_consts[1]))
cr= *_i32(a,uint32(p)+24)
cs= *_i32(a,uint32(p)+16)
f=Fn11462(m,(cr-int32(uint32(cs^-1)>>30)&1)<<4- -64)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
b4=0
*_i64(a,uint32(f)+8)=b4
*_i64(a,uint32(f))=b4
W=f+16
Fn13598(m,W,p)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aw=0
*_i32(a,uint32(W)+24)=aw
E= *_i32(a,uint32(p)+24)
if E==aw{goto g
}
X=f+48
cv=int32(*_u8(a,uint32(p)+19))
if cv&2==0{goto j
}
ax= *_i32(a,uint32(p)+216)
if ax==0{goto j
}
cw= *(*int32)(unsafe.Add(a,_consts[2]))
cx= *_i32(a,uint32(cw+ax))
ay=cx
L:F= *_i32(a,uint32(ay))
az=F+E<<4
cy=int32(*_u8(a,uint32(p)))
if cy!=1{goto M
}
aG=E&3
if aG!=0{goto N
}
aM=X
aN=F
O:if uint32((E-1)&268435455)<3{goto g
}
g=aM
h=aN
P:dD= *_i64(a,uint32(h)+8)
*_i64(a,uint32(g)+8)=dD
dE= *_i64(a,uint32(h))
*_i64(a,uint32(g))=dE
aO=24
dF= *_i64(a,uint32(h+aO))
*_i64(a,uint32(g+aO))=dF
aP=16
dG= *_i64(a,uint32(h+aP))
*_i64(a,uint32(g+aP))=dG
aQ=40
dH= *_i64(a,uint32(h+aQ))
*_i64(a,uint32(g+aQ))=dH
aR=32
dI= *_i64(a,uint32(h+aR))
*_i64(a,uint32(g+aR))=dI
aS=48
dJ= *_i64(a,uint32(h+aS))
*_i64(a,uint32(g+aS))=dJ
aT=56
dK= *_i64(a,uint32(h+aT))
*_i64(a,uint32(g+aT))=dK
aU= -64
aV=h-aU
if aV!=az{g=g-aU
h=aV
goto P
}
g:Fn14160(m,f)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(c)+64)=776
*_i32(a,uint32(c)+56)=W
q= *(*int32)(unsafe.Add(a,_consts[1]))
cD= *_i32(a,uint32(q)+24)
cE= *_i32(a,uint32(q)+16)
i=Fn11462(m,(cD-int32(uint32(cE^-1)>>30)&1)<<4- -64)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
b5=0
*_i64(a,uint32(i)+8)=b5
*_i64(a,uint32(i))=b5
Z=i+16
Fn13598(m,Z,q)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
aW=0
*_i32(a,uint32(Z)+24)=aW
I= *_i32(a,uint32(q)+24)
if I==aW{goto h
}
aa=i+48
cH=int32(*_u8(a,uint32(q)+19))
if cH&2==0{goto k
}
aX= *_i32(a,uint32(q)+216)
if aX==0{goto k
}
cI= *(*int32)(unsafe.Add(a,_consts[2]))
cJ= *_i32(a,uint32(cI+aX))
aY=cJ
Q:J= *_i32(a,uint32(aY))
aZ=J+I<<4
cK=int32(*_u8(a,uint32(q)))
if cK!=1{goto R
}
a6=I&3
if a6!=0{goto S
}
bc=aa
bd=J
T:if uint32((I-1)&268435455)<3{goto h
}
j=bc
k=bd
U:dN= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=dN
dO= *_i64(a,uint32(k))
*_i64(a,uint32(j))=dO
be=24
dP= *_i64(a,uint32(k+be))
*_i64(a,uint32(j+be))=dP
bf=16
dQ= *_i64(a,uint32(k+bf))
*_i64(a,uint32(j+bf))=dQ
bg=40
dR= *_i64(a,uint32(k+bg))
*_i64(a,uint32(j+bg))=dR
bh=32
dS= *_i64(a,uint32(k+bh))
*_i64(a,uint32(j+bh))=dS
bi=48
dT= *_i64(a,uint32(k+bi))
*_i64(a,uint32(j+bi))=dT
bj=56
dU= *_i64(a,uint32(k+bj))
*_i64(a,uint32(j+bj))=dU
bk= -64
bl=k-bk
if bl!=aZ{j=j-bk
k=bl
goto U
}
h:Fn14160(m,i)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(c)+48)=776
*_i32(a,uint32(c)+40)=Z
r= *(*int32)(unsafe.Add(a,_consts[1]))
cP= *_i32(a,uint32(r)+24)
cQ= *_i32(a,uint32(r)+16)
l=Fn11462(m,(cP-int32(uint32(cQ^-1)>>30)&1)<<4- -64)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
b6=0
*_i64(a,uint32(l)+8)=b6
*_i64(a,uint32(l))=b6
ac=l+16
Fn13598(m,ac,r)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
bm=0
*_i32(a,uint32(ac)+24)=bm
N= *_i32(a,uint32(r)+24)
if N==bm{goto i
}
ad=l+48
cT=int32(*_u8(a,uint32(r)+19))
if cT&2==0{goto l
}
bn= *_i32(a,uint32(r)+216)
if bn==0{goto l
}
cU= *(*int32)(unsafe.Add(a,_consts[2]))
cV= *_i32(a,uint32(cU+bn))
bo=cV
V:O= *_i32(a,uint32(bo))
bp=O+N<<4
cW=int32(*_u8(a,uint32(r)))
if cW!=1{goto W
}
bw=N&3
if bw!=0{goto X
}
bC=ad
bD=O
Y:if uint32((N-1)&268435455)<3{goto i
}
n=bC
o=bD
Z:dX= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=dX
dY= *_i64(a,uint32(o))
*_i64(a,uint32(n))=dY
bE=24
dZ= *_i64(a,uint32(o+bE))
*_i64(a,uint32(n+bE))=dZ
bF=16
d0= *_i64(a,uint32(o+bF))
*_i64(a,uint32(n+bF))=d0
bG=40
d1= *_i64(a,uint32(o+bG))
*_i64(a,uint32(n+bG))=d1
bH=32
d2= *_i64(a,uint32(o+bH))
*_i64(a,uint32(n+bH))=d2
bI=48
d3= *_i64(a,uint32(o+bI))
*_i64(a,uint32(n+bI))=d3
bJ=56
d4= *_i64(a,uint32(o+bJ))
*_i64(a,uint32(n+bJ))=d4
bK= -64
bL=o-bK
if bL!=bp{n=n-bK
o=bL
goto Z
}
i:Fn14160(m,l)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(c)+32)=776
*_i32(a,uint32(c)+24)=ac
c1=Fn13254(m)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c1
Fn11557(m,l1,8863197,1,c+56)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn11557(m,l1,8635180,1,c+40)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn11557(m,l1,8527470,1,c+24)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
af= *_i32(a,uint32(c)+76)
ag= *_i32(a,uint32(c)+72)
c6=m.G0
b=c6-128
m.G0=b
d5= *_i64(a,uint32(af)+8)
*_i64(a,uint32(b)+24)=d5
d6= *_i64(a,uint32(af))
*_i64(a,uint32(b)+16)=d6
bM=0
*_i32(a,uint32(b)+24)=bM
d7= *_i64(a,uint32(ag)+8)
*_i64(a,uint32(b)+8)=d7
d8= *_i64(a,uint32(ag))
*_i64(a,uint32(b))=d8
*_i32(a,uint32(b)+8)=bM
c7= *_i32(a,uint32(af)+8)
c8= *_i32(a,uint32(ag)+8)
Fn14153(m,b+84,b+68)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn14153(m,b+52,b+36)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *_i32(a,uint32(b))
if db==0{goto aa
}
Fn14191(m,b+84,b+68,b+16,b)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn14154(m,b+36,0,b,b+84)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
bQ=b+68
Fn14159(m,bQ,bQ,b+36)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn14202(m,b+52,b+68,2)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bR=b+52
bS=b+36
C= *_i32(a,uint32(bR))
bT= *_i32(a,uint32(bS))
if bT<C{goto ab
}
if C<bT{goto ac
}
if 0<C{goto ad
}
ae:D=0
e:if D==1{goto af
}
ag:d9=int64(*_i32(a,uint32(b)+16))
ea=int64(*_i32(a,uint32(b)+68))
if 76695843<=d9+ea{goto f
}
b1=Fn31618(m,b+68,b+16,b+52)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if b1!=0{goto ah
}
b2=b+52
Fn14157(m,b2,b+84,b2)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
b3=b+52
Fn14154(m,b3,0,b3,b)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
ai:if c7!=1{goto m
}
dr= *_i32(a,uint32(b)+68)
if dr==0{goto m
}
ds= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=base.B2i32(ds!=1)
m:if c8!=1{goto n
}
dt= *_i32(a,uint32(b)+52)
if dt==0{goto n
}
du= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=base.B2i32(du!=1)
n:if l!=0{goto aj
}
ak:if i!=0{goto al
}
am:if f!=0{goto an
}
o:Fn31597(m,b+84)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn31597(m,b+68)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn31597(m,b+52)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
Fn31597(m,b+36)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
m.G0=b+128
goto K
p:ak=2
Fn11502(m,ak,ak)
a=m.M
b9=m.ExcPending
if b9==0{A=aj
B=aj
goto d
}
a:return
q:cc= *(*int32)(unsafe.Add(a,_consts[0]))
if cc!=0{A=U
B=s
goto d
}
al=int32(*_u8(a,uint32(s)+8))
if al==10{goto ao
}
an=s
ao=al
ap:switch ao&255-2{case 0:goto aq
case 1:goto ar
case 2:goto as
case 3:goto at
case 4:goto au
case 5:goto av
case 6:goto aw
case 7:goto ax
case 8,9,13,15:goto ay
case 10:goto az
case 11:goto aA
case 12:goto aB
case 14:goto aC
case 16:goto aD
case 17:goto aE
default:ap=8793884
}
aF:d=ap
c: *_i32(a,uint32(c)+16)=d
Fn11510(m,1,8752155,c+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
A=U
B=s
goto d
aD:ap=8787396
goto aF
ar:d=8879606
goto c
aq:d=8905609
goto c
ay:base.Wasm_trap_unreachable()
for{}
aE:d=8524527
goto c
aC:d=9023364
goto c
aB:d=9017202
goto c
av:d=8423666
goto c
aA:d=8952703
goto c
az:d=8952984
goto c
ax:d=8987399
goto c
au:d=8850815
goto c
at:d=8524692
goto c
as:d=8482294
goto c
aw:ce= *_i32(a,uint32(an))
cf= *_i32(a,uint32(ce)+16)
cg= *_i32(a,uint32(cf)+4)
d=cg+20
goto c
ao:am= *_i32(a,uint32(s))
cd=int32(*_u8(a,uint32(am)+16))
an=am+8
ao=cd
goto ap
H:au=8787396
goto J
v:e=8879606
goto b
u:e=8905609
goto b
C:base.Wasm_trap_unreachable()
for{}
I:e=8524527
goto b
G:e=9023364
goto b
F:e=9017202
goto b
z:e=8423666
goto b
E:e=8952703
goto b
D:e=8952984
goto b
B:e=8987399
goto b
y:e=8850815
goto b
x:e=8524692
goto b
w:e=8482294
goto b
A:cm= *_i32(a,uint32(as))
cn= *_i32(a,uint32(cm)+16)
co= *_i32(a,uint32(cn)+4)
e=co+20
goto b
s:ar= *_i32(a,uint32(t))
cl=int32(*_u8(a,uint32(ar)+16))
as=ar+8
at=cl
goto t
j:ay=p+32
goto L
M:u=X
v=F
aG:aA=4
cz= *_i32(a,uint32(v+aA))
Y= *_i32(a,uint32(v))
aB=8
aC= *_i32(a,uint32(v+aB))
*_i32(a,uint32(u+aB))=aC
*_i32(a,uint32(u+aA))=cz
*_i32(a,uint32(u))=Y
if aC&65280!=0{goto aH
}
aI:aD=12
cB= *_i32(a,uint32(v+aD))
*_i32(a,uint32(u+aD))=cB
aE=16
aF=v+aE
if aF!=az{u=u+aE
v=aF
goto aG
}
goto g
aH:cA= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=cA+1
goto aI
N:G=X
aH=aG
H=F
aJ:dB= *_i64(a,uint32(H)+8)
*_i64(a,uint32(G)+8)=dB
dC= *_i64(a,uint32(H))
*_i64(a,uint32(G))=dC
aI=16
aJ=G+aI
aK=H+aI
aL=aH-1
if aL!=0{G=aJ
aH=aL
H=aK
goto aJ
}
aM=aJ
aN=aK
goto O
k:aY=q+32
goto Q
R:w=aa
x=J
aK:a0=4
cL= *_i32(a,uint32(x+a0))
ab= *_i32(a,uint32(x))
a1=8
a2= *_i32(a,uint32(x+a1))
*_i32(a,uint32(w+a1))=a2
*_i32(a,uint32(w+a0))=cL
*_i32(a,uint32(w))=ab
if a2&65280!=0{goto aL
}
aM:a3=12
cN= *_i32(a,uint32(x+a3))
*_i32(a,uint32(w+a3))=cN
a4=16
a5=x+a4
if a5!=aZ{w=w+a4
x=a5
goto aK
}
goto h
aL:cM= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=cM+1
goto aM
S:K=aa
a7=a6
L=J
aN:dL= *_i64(a,uint32(L)+8)
*_i64(a,uint32(K)+8)=dL
dM= *_i64(a,uint32(L))
*_i64(a,uint32(K))=dM
a8=16
a9=K+a8
ba=L+a8
bb=a7-1
if bb!=0{K=a9
a7=bb
L=ba
goto aN
}
bc=a9
bd=ba
goto T
l:bo=r+32
goto V
W:y=ad
z=O
aO:bq=4
cX= *_i32(a,uint32(z+bq))
ae= *_i32(a,uint32(z))
br=8
bs= *_i32(a,uint32(z+br))
*_i32(a,uint32(y+br))=bs
*_i32(a,uint32(y+bq))=cX
*_i32(a,uint32(y))=ae
if bs&65280!=0{goto aP
}
aQ:bt=12
cZ= *_i32(a,uint32(z+bt))
*_i32(a,uint32(y+bt))=cZ
bu=16
bv=z+bu
if bv!=bp{y=y+bu
z=bv
goto aO
}
goto i
aP:cY= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=cY+1
goto aQ
X:P=ad
bx=bw
Q=O
aR:dV= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(P)+8)=dV
dW= *_i64(a,uint32(Q))
*_i64(a,uint32(P))=dW
by=16
bz=P+by
bA=Q+by
bB=bx-1
if bB!=0{P=bz
bx=bB
Q=bA
goto aR
}
bC=bz
bD=bA
goto Y
f:Fn14151(m)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aS:Fn14149(m,9722699)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aa:bN=Fn31601(m,b+16,b+84)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if bN!=0{goto aT
}
dd= *_i32(a,uint32(b)+16)
*_i64(a,uint32(b)+120)=0
bO=base.B2i32(dd!=0)
*_i32(a,uint32(b)+116)=bO
*_i64(a,uint32(b)+104)=3
*_i32(a,uint32(b)+100)=bO
*_i32(a,uint32(b)+112)=b+116
bP=Fn31601(m,b+100,b+68)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if bP==0{goto ai
}
if bP!= -2{goto f
}
Fn14149(m,9722699)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aT:if bN== -2{goto aS
}
goto f
ab:D=1
goto e
ac:D= -1
goto e
ad:bU=C<<2-4
dk= *_i32(a,uint32(bR)+12)
dl= *_i32(a,uint32(bS)+12)
ah=bU+dk
ai=dl+bU
bV=C
aU:bW= *_i32(a,uint32(ah))
bX= *_i32(a,uint32(ai))
if uint32(bX)<uint32(bW){goto aV
}
if uint32(bW)<uint32(bX){goto aW
}
bY=4
bZ=bV-1
if bZ!=0{ah=ah-bY
ai=ai-bY
bV=bZ
goto aU
}
goto ae
aV:D=1
goto e
aW:D= -1
goto e
af:b0=b+68
Fn14157(m,b0,b0,b+36)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto ag
ah:if b1!= -2{goto f
}
Fn14149(m,9722699)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aj:R=b+52
eb= *_i64(a,uint32(l)+8)
ec= *_i64(a,uint32(R)+8)
*_i64(a,uint32(l)+8)=ec
ed= *_i64(a,uint32(l))
ee= *_i64(a,uint32(R))
*_i64(a,uint32(l))=ee
*_i64(a,uint32(R))=ed
*_i64(a,uint32(R)+8)=eb
goto ak
al:S=b+68
ef= *_i64(a,uint32(i)+8)
eg= *_i64(a,uint32(S)+8)
*_i64(a,uint32(i)+8)=eg
eh= *_i64(a,uint32(i))
ei= *_i64(a,uint32(S))
*_i64(a,uint32(i))=ei
*_i64(a,uint32(S))=eh
*_i64(a,uint32(S)+8)=ef
goto am
an:T=b+84
ej= *_i64(a,uint32(f)+8)
ek= *_i64(a,uint32(T)+8)
*_i64(a,uint32(f)+8)=ek
el= *_i64(a,uint32(f))
em= *_i64(a,uint32(T))
*_i64(a,uint32(f))=em
*_i64(a,uint32(T))=el
*_i64(a,uint32(T)+8)=ej
goto o
goto o
}
func Fn2845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bd,b,Y,c,h,Z,be,i,n,o,aa,ab,p,ac,ad,ae int32
var q,af,ag,r,j,ah,ai,aj,ak,s,t,u,v,al,am,bf int32
var an,ao,ap,k,bg,w,aq,ar,as,x,at,au,av,y,aw,ax int32
var ay,z,az,aA,aB,aC,aD,A,B,C,D,aE,bh,aF,aG,d int32
var e,bi,E,aH,aI,aJ,F,aK,aL,aM,G,aN,aO,aP,H,aQ int32
var aR,aS,aT,aU,I,J,K,L,aV,bj,aW,l,f,N,aX,g int32
var O,aY,bk,P,aZ,a0,a1,Q,a2,a3,a4,R,a5,a6,S,T int32
var a7,a8,a9,ba,U,V,W,X,bb,bl,bc int32
bd=m.G0
b=bd-16
m.G0=b
if l2==0{Y=int32(uint32(l3)>>3)
if 0<=Y-1{c=l0
h=l1
Z=Y
for{be= *_i32(a,uint32(c))
i=4
n= *_i32(a,uint32(h+i))
o=1
aa=572662306
ab=3
p=(int32(uint32(n)>>(uint(o)%32))^n)&aa*ab^n
ac=2
ad=202116108
ae=5
q=(int32(uint32(p)>>(uint(ac)%32))^p)&ad*ae^p
af=15728880
ag=17
r=(int32(uint32(q)>>(uint(i)%32))^q)&af*ag^q
j=8
ah=65280
ai=257
aj=(int32(uint32(r)>>(uint(j)%32))^r)&ah*ai^r
ak=16
s= *_i32(a,uint32(h))
t=(int32(uint32(s)>>(uint(o)%32))^s)&aa*ab^s
u=(int32(uint32(t)>>(uint(ac)%32))^t)&ad*ae^t
v=(int32(uint32(u)>>(uint(i)%32))^u)&af*ag^u
al=(int32(uint32(v)>>(uint(j)%32))^v)&ah*ai^v
*_i32(a,uint32(c))=be^(aj<<(uint(ak)%32)|al&65535)
am=c+i
bf= *_i32(a,uint32(am))
*_i32(a,uint32(am))=bf^(aj&-65536|int32(uint32(al)>>(uint(ak)%32)))
an=Z-o
if an!=0{c=c+j
h=h+j
Z=an
continue
}
break
break
}
}else{}
*_i64(a,uint32(b)+8)=0
ao=l3& -8
ap=l3&7
if ap!=0{base.MemoryCopy(m,b+8,l1+ao,ap)
}else{}
k=l0+ao
bg= *_i32(a,uint32(k))
w= *_i32(a,uint32(b)+12)
aq=1
ar=572662306
as=3
x=(int32(uint32(w)>>(uint(aq)%32))^w)&ar*as^w
at=2
au=202116108
av=5
y=(int32(uint32(x)>>(uint(at)%32))^x)&au*av^x
aw=4
ax=15728880
ay=17
z=(int32(uint32(y)>>(uint(aw)%32))^y)&ax*ay^y
az=8
aA=65280
aB=257
aC=(int32(uint32(z)>>(uint(az)%32))^z)&aA*aB^z
aD=16
A= *_i32(a,uint32(b)+8)
B=(int32(uint32(A)>>(uint(aq)%32))^A)&ar*as^A
C=(int32(uint32(B)>>(uint(at)%32))^B)&au*av^B
D=(int32(uint32(C)>>(uint(aw)%32))^C)&ax*ay^C
aE=(int32(uint32(D)>>(uint(az)%32))^D)&aA*aB^D
*_i32(a,uint32(k))=bg^(aC<<(uint(aD)%32)|aE&65535)
bh= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=bh^(aC&-65536|int32(uint32(aE)>>(uint(aD)%32)))
}else{if l3==0{}else{*_i64(a,uint32(b)+8)=0
aF=l2&7
aG=8-aF
if uint32(aG)<uint32(l3){d=aG
}else{d=l3
}
if d!=0{base.MemoryCopy(m,b+8|aF,l1,d)
}else{}
e=l0+l2&-8
bi= *_i32(a,uint32(e))
E= *_i32(a,uint32(b)+12)
aH=1
aI=572662306
aJ=3
F=(int32(uint32(E)>>(uint(aH)%32))^E)&aI*aJ^E
aK=2
aL=202116108
aM=5
G=(int32(uint32(F)>>(uint(aK)%32))^F)&aL*aM^F
aN=4
aO=15728880
aP=17
H=(int32(uint32(G)>>(uint(aN)%32))^G)&aO*aP^G
aQ=8
aR=65280
aS=257
aT=(int32(uint32(H)>>(uint(aQ)%32))^H)&aR*aS^H
aU=16
I= *_i32(a,uint32(b)+8)
J=(int32(uint32(I)>>(uint(aH)%32))^I)&aI*aJ^I
K=(int32(uint32(J)>>(uint(aK)%32))^J)&aL*aM^J
L=(int32(uint32(K)>>(uint(aN)%32))^K)&aO*aP^K
aV=(int32(uint32(L)>>(uint(aQ)%32))^L)&aR*aS^L
*_i32(a,uint32(e))=bi^(aT<<(uint(aU)%32)|aV&65535)
bj= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bj^(aT&-65536|int32(uint32(aV)>>(uint(aU)%32)))
aW=l3-d
if aW==0{}else{l=aW
f=e+12
N=l1+d
for{*_i64(a,uint32(b)+8)=0
aX=8
if uint32(aX)<=uint32(l){g=aX
}else{g=l
}
if g!=0{base.MemoryCopy(m,b+8,N,g)
}else{}
O=4
aY=f-O
bk= *_i32(a,uint32(aY))
P= *_i32(a,uint32(b)+12)
aZ=1
a0=572662306
a1=3
Q=(int32(uint32(P)>>(uint(aZ)%32))^P)&a0*a1^P
a2=2
a3=202116108
a4=5
R=(int32(uint32(Q)>>(uint(a2)%32))^Q)&a3*a4^Q
a5=15728880
a6=17
S=(int32(uint32(R)>>(uint(O)%32))^R)&a5*a6^R
T=8
a7=65280
a8=257
a9=(int32(uint32(S)>>(uint(T)%32))^S)&a7*a8^S
ba=16
U= *_i32(a,uint32(b)+8)
V=(int32(uint32(U)>>(uint(aZ)%32))^U)&a0*a1^U
W=(int32(uint32(V)>>(uint(a2)%32))^V)&a3*a4^V
X=(int32(uint32(W)>>(uint(O)%32))^W)&a5*a6^W
bb=(int32(uint32(X)>>(uint(T)%32))^X)&a7*a8^X
*_i32(a,uint32(aY))=bk^(a9<<(uint(ba)%32)|bb&65535)
bl= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bl^(a9&-65536|int32(uint32(bb)>>(uint(ba)%32)))
bc=l-g
if bc!=0{l=bc
f=f+T
N=g+N
continue
}
break
break
}
}
}
}
m.G0=b+16
return
}
func Fn4231(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,b,c,al,u,v,e,j,k,am,I,an,w,J,K,L int32
var ao,N,O,ap,aq,P,ar,as,at,au,x,g,y,d,l,n int32
var av,Q,aw,h,R,S,T,U,z,V,o,ax,p,ay,az,W int32
var aA,aB,X,Y,Z,aC,A,B,aa,C,i,D,ab,q,aD,ac int32
var aE,ad,E,F,G,f,r,s,aF,ae,aG,H,af,ag,ah,aH int32
var ai,aj,aI,aJ,ak int32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto c
}
t=l1
b=0
d:c=l1+b
al=int32(*_u8(a,uint32(c)))
switch al{case 0:goto e
default:case 9,10,12,13,32,47,62:goto f
case 34,39,60:W=42
goto b
case 61:goto g
}
h:X=1
Y=b+X
Z=l1+Y
if Z!=l2{t=t+X
b=Y
goto d
}
aC= *_i32(a,uint32(l0)+76)
A=aC
B=Z
i:aa= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+68)
i=B-A
if uint32(aa)<uint32(C+i){goto j
}
ad=A
E=C
k:if i!=0{goto l
}
m: *_i32(a,uint32(l0)+68)=E+i
return B
n: *_i32(a,uint32(l0)+124)=2
return l2
o: *_i32(a,uint32(l0)+124)=2
return l2
p: *_i32(a,uint32(l0)+124)=2
return l2
q: *_i32(a,uint32(l0)+124)=2
return l2
r: *_i32(a,uint32(l0)+124)=2
return l2
g:F= *_i32(a,uint32(l0)+72)
G= *_i32(a,uint32(l0)+68)
f= *_i32(a,uint32(l0)+76)
if uint32(c+(G-f))<=uint32(F){goto s
}
r= *_i32(a,uint32(l0)+64)
s=Fn4328(m,r,l1+(F-f-r)+b+4096)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto o
}
ae=s+(G-r)
*_i32(a,uint32(l0)+68)=ae
*_i32(a,uint32(l0)+72)=s+(F-r-f)+l1+b+4096
aG= *_i32(a,uint32(l0)+76)
H=ae
af=aG
t:ag=c-f
if ag!=0{goto u
}
v:ah=H-f
*_i32(a,uint32(l0)+68)=ah+l1+b
aH= *_i32(a,uint32(l0)+20)
ai= *_i32(a,uint32(l0)+64)
aj=Fn3921(m,aH,ai,l1+(ah-ai)+b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aj==0{goto w
}
*_i32(a,uint32(l0))=3160
aJ= *_i32(a,uint32(l0)+32)
ak= *_i32(a,uint32(aJ)+28)
*_i32(a,uint32(ak)+16)=aj
*_i32(a,uint32(ak)+4)=c
return c+1
c:A=l1
B=l1
goto i
b:aA= *_i32(a,uint32(l0)+44)
Fn3912(m,aA,c,W)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto h
e:ar=int32(*_u8(a,uint32(l0)+128))
if ar==1{goto x
}
x= *_i32(a,uint32(l0)+72)
g=l1+b
y= *_i32(a,uint32(l0)+68)
d= *_i32(a,uint32(l0)+76)
if uint32(g+(y-d))<=uint32(x){goto y
}
l= *_i32(a,uint32(l0)+64)
n=Fn4328(m,l,g+(x-d-l)+4096)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l0)+64)=n
if n==0{goto q
}
Q=n+(y-l)
*_i32(a,uint32(l0)+68)=Q
*_i32(a,uint32(l0)+72)=n+(x-l-d)+l1+b+4096
aw= *_i32(a,uint32(l0)+76)
h=Q
R=aw
z:S=g-d
if S!=0{goto A
}
B: *_i32(a,uint32(l0)+76)=g+1
T=g+(h-d)
*_i32(a,uint32(l0)+68)=T
U= *_i32(a,uint32(l0)+72)
if uint32(T+3)<=uint32(U){goto C
}
z= *_i32(a,uint32(l0)+64)
V=U-z+4099
o=Fn4328(m,z,V)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l0)+64)=o
if o==0{goto p
}
*_i32(a,uint32(l0)+72)=o+V
p=o+(h-z-d)+l1+b
D:ay=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
*_u8(a,uint32(p)+2)=uint8(ay)
az=int32(*(*uint16)(unsafe.Add(a,_consts[4])))
*_u16(a,uint32(p))=uint16(az)
*_i32(a,uint32(l0)+68)=p+3
W=45
goto b
f:u= *_i32(a,uint32(l0)+72)
v= *_i32(a,uint32(l0)+68)
e= *_i32(a,uint32(l0)+76)
if uint32(c+(v-e))<=uint32(u){goto E
}
j= *_i32(a,uint32(l0)+64)
k=Fn4328(m,j,l1+(u-e-j)+b+4096)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+64)=k
if k==0{goto r
}
I=k+(v-j)
*_i32(a,uint32(l0)+68)=I
*_i32(a,uint32(l0)+72)=k+(u-j-e)+l1+b+4096
an= *_i32(a,uint32(l0)+76)
w=I
J=an
F:K=c-e
if K!=0{goto G
}
H:L=w-e
*_i32(a,uint32(l0)+68)=L+l1+b
ao= *_i32(a,uint32(l0)+20)
N= *_i32(a,uint32(l0)+64)
O=Fn3921(m,ao,N,l1+(L-N)+b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if O==0{goto I
}
*_i32(a,uint32(l0))=3159
aq= *_i32(a,uint32(l0)+32)
P= *_i32(a,uint32(aq)+28)
*_i32(a,uint32(P)+16)=O
*_i32(a,uint32(P)+4)=c
return c
E:w=v
J=e
goto F
a:return 0
G:base.MemoryCopy(m,w,J,K)
goto H
I: *_i32(a,uint32(l0)+124)=2
return l2
x: *_i32(a,uint32(l0))=3159
as= *_i32(a,uint32(l0)+32)
at= *_i32(a,uint32(as)+28)
au= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(at)+4)=au
return c
y:h=y
R=d
goto z
A:base.MemoryCopy(m,h,R,S)
goto B
C:p=h+(t-d)
goto D
j:D= *_i32(a,uint32(l0)+64)
ab=i+aa-D+4096
q=Fn4328(m,D,ab)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto n
}
*_i32(a,uint32(l0)+72)=q+ab
ac=q+(C-D)
*_i32(a,uint32(l0)+68)=ac
aE= *_i32(a,uint32(l0)+76)
ad=aE
E=ac
goto k
l:base.MemoryCopy(m,E,ad,i)
goto m
s:H=G
af=f
goto t
u:base.MemoryCopy(m,H,af,ag)
goto v
w: *_i32(a,uint32(l0)+124)=2
return l2
}
func Fn4236(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ay,az,aA,d,b,U,V,z,h,A,W,q,aB,X,aC,Y int32
var B,aD,r,f,i,j,C,Z,s,aE,aa,aF,ab,D,k,E int32
var ac,t,aG,ad,aH,ae,F,af,u,ag,G,aI,H,ah,aJ,aK int32
var aL,aM,v,ai,aN,aj,ak,l,I,al,w,aO,am,aP,an,J int32
var ao,ap,aQ,n,K,aq,aR,aS,aT,L,aU,aV,aW,ar,aX,aY int32
var N,aZ,a0,e,a1,as,at,o,x,O,P,Q,au,R,p,S int32
var av,y,a2,aw,a3,ax,T,c,a4 int32
var g int64
_=aI
ay=m.G0
az=m.G4
if ay-az<65536{goto f
}
aA=m.G0
m.G0=aA-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto g
}
d=l1
b=l1
h:U=int32(*_u8(a,uint32(b)))
switch U{case 0:goto i
case 1,2,3,4,5,6,7,8,9,10,11,12:o=d
x=b
goto c
case 13:goto j
default:}
if U!=93{o=d
x=b
goto c
}
V= *_i32(a,uint32(l0)+72)
z= *_i32(a,uint32(l0)+68)
h=b-d
if uint32(V)<uint32(z+h){goto k
}
Y=d
B=z
l:if h!=0{goto m
}
n: *_i32(a,uint32(l0)+68)=h+B
*_i32(a,uint32(l0))=3165
aD= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aD)+4)=b
c=b+1
a:a4=m.G0
m.G0=a4+32
return c
f:base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
d:au= *_i32(a,uint32(l0)+72)
R= *_i32(a,uint32(l0)+68)
p=Q-P
if uint32(au)<uint32(R+p){goto t
}
ax=P
T=R
u:if p!=0{goto v
}
w: *_i32(a,uint32(l0)+68)=p+T
c=Q
goto a
g:P=l1
Q=l1
goto d
x:P=o
Q=O
goto d
c:O=x+1
if O!=l2{d=o
b=O
goto h
}
goto x
i:aJ=int32(*_u8(a,uint32(l0)+128))
if aJ==1{goto y
}
as= *_i32(a,uint32(l0)+32)
at= *_i32(a,uint32(as)+36)
if at== -1{goto z
}
*_i32(a,uint32(as)+36)=at+1
o=d
x=b
goto c
j:r= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
i=b+1
if uint32(l2)<=uint32(i){goto A
}
k=i-d
if uint32(r)<uint32(f+k){goto B
}
ae=d
F=f
C:if k!=0{goto D
}
E:af=F+k
*_i32(a,uint32(l0)+68)=af
u=10
*_u8(a,uint32(af-1))=uint8(u)
ag=b+2
*_i32(a,uint32(l0)+76)=ag
G=int32(*_u8(a,uint32(b)+1))
aI=base.B2i32(G==u)
if G==u{goto F
}
H=i
G: *_i32(a,uint32(l0)+76)=H
if G==u{goto H
}
ah=b
I:o=H
x=ah
goto c
k:A= *_i32(a,uint32(l0)+64)
W=h+V-A+4096
q=Fn4328(m,A,W)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto s
}
*_i32(a,uint32(l0)+72)=q+W
X=q+(z-A)
*_i32(a,uint32(l0)+68)=X
aC= *_i32(a,uint32(l0)+76)
Y=aC
B=X
goto l
b:return 0
m:base.MemoryCopy(m,B,Y,h)
goto n
A:j=b-d
if uint32(r)<uint32(f+j){goto J
}
ab=d
D=f
K:if j!=0{goto L
}
M: *_i32(a,uint32(l0)+4)=3164
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=D+j
c=i
goto a
J:C= *_i32(a,uint32(l0)+64)
Z=j+r-C+4096
s=Fn4328(m,C,Z)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto r
}
*_i32(a,uint32(l0)+72)=s+Z
aa=s+(f-C)
*_i32(a,uint32(l0)+68)=aa
aF= *_i32(a,uint32(l0)+76)
ab=aF
D=aa
goto K
L:base.MemoryCopy(m,D,ab,j)
goto M
B:E= *_i32(a,uint32(l0)+64)
ac=k+r-E+4096
t=Fn4328(m,E,ac)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto q
}
*_i32(a,uint32(l0)+72)=t+ac
ad=t+(f-E)
*_i32(a,uint32(l0)+68)=ad
aH= *_i32(a,uint32(l0)+76)
ae=aH
F=ad
goto C
D:base.MemoryCopy(m,F,ae,k)
goto E
F:H=ag
goto G
H:ah=i
goto I
y:aK= *_i32(a,uint32(l0)+44)
aL= *_i32(a,uint32(l0)+80)
Fn3912(m,aK,aL,12)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
v= *_i32(a,uint32(l0)+68)
ai= *_i32(a,uint32(l0)+32)
aN= *_i32(a,uint32(ai))
if aN!=0{goto N
}
n=ai
K=v
O: *_i32(a,uint32(n)+20)=K
aq= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(n)+16)=aq
if K==aq{e=n
goto e
}
aR=int32(*_u8(a,uint32(l0)+120))
if aR&16==0{goto P
}
L=n
Q:aU=int32(*_u8(a,uint32(L)+44))
if aU&1!=0{goto R
}
ar=L
S:aX= *_i32(a,uint32(l0)+12)
aY= *_i32(a,uint32(l0)+8)
N=m.T0[aY].(func(*base.Module,int32,int32,int32)int32)(m,l0,ar,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
*_i32(a,uint32(l0)+32)=N
if N!=0{e=N
goto e
}
a0= *_i32(a,uint32(l0)+124)
if a0!=0{goto T
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
N:aj= *_i32(a,uint32(l0)+72)
ak= *_i32(a,uint32(l0)+76)
l=b-ak
if uint32(aj)<uint32(v+l){goto U
}
an=ak
J=v
V:if l!=0{goto W
}
X:ao=J+l
*_i32(a,uint32(l0)+68)=ao
ap= *_i32(a,uint32(l0)+32)
aQ= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(ap)+4)=aQ
n=ap
K=ao
goto O
U:I= *_i32(a,uint32(l0)+64)
al=l+aj-I+4096
w=Fn4328(m,I,al)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto p
}
*_i32(a,uint32(l0)+72)=w+al
am=w+(v-I)
*_i32(a,uint32(l0)+68)=am
aP= *_i32(a,uint32(l0)+76)
an=aP
J=am
goto V
W:base.MemoryCopy(m,J,an,l)
goto X
e:g=0
*_i64(a,uint32(e)+40)=g
*_i64(a,uint32(e)+32)=g
*_i64(a,uint32(e)+24)=g
*_i64(a,uint32(e)+16)=g
*_i64(a,uint32(e)+8)=g
*_i64(a,uint32(e))=g
a1= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=a1
c=l2
goto a
P:Fn4163(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
aT= *_i32(a,uint32(l0)+32)
L=aT
goto Q
R:Fn4164(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
aW= *_i32(a,uint32(l0)+32)
ar=aW
goto S
T:c=l2
goto a
z: *_i32(a,uint32(l0)+124)=13
c=l2
goto a
t:S= *_i32(a,uint32(l0)+64)
av=p+au-S+4096
y=Fn4328(m,S,av)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto o
}
*_i32(a,uint32(l0)+72)=y+av
aw=y+(R-S)
*_i32(a,uint32(l0)+68)=aw
a3= *_i32(a,uint32(l0)+76)
ax=a3
T=aw
goto u
v:base.MemoryCopy(m,T,ax,p)
goto w
}
func Fn4283(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aP,s,c,cm,aQ,cn,B,aR,aS,co,cp,Q,cq,cr,aT,R int32
var cs,S,aU,ct,aV,aW,aX,aY,aZ,a0,T,cu,U,a1,V,W int32
var g,cv,a2,a3,X,a4,Y,cw,Z,aa,cx,a5,a6,a7,C,a8 int32
var a9,ab,cy,cz,ba,ac,t,cA,ad,bb,ae,bc,bd,af,cB,ag int32
var be,cC,cD,bf,ah,cE,cF,cG,cH,cI,cJ,ai,aj,bg,D,bh int32
var bi,bj,cK,ak,E,al,bk,h,F,am,cL,an,ao,cM,ap,bl int32
var G,bm,u,bn,cN,bo,bp,bq,br,cO,cP,bs,H,b,o,bt int32
var p,aq,bu,ar,cQ,as,at,cR,bv,bw,bx,I,by,bz,J,au int32
var bA,K,bB,v,bC,cS,bD,bE,bF,bG,cT,bH,L,bI,w,bJ int32
var cU,bK,bL,bM,bN,cV,cW,i,cX,bO,cY,x,cZ,c0,c1,c2 int32
var av,aw,bP,ax,ay,az,c3,y,c4,c5,c6,c7,aA,aB,bQ,c8 int32
var l,bR,bS,bT,c9,da,j,db,dc,dd,bU,bV,N,de,df,dg int32
var bW,dh,di,dj,dk,dl,bX,bY,dm,dn,do,n,k,dp,dq,dr int32
var e,ds,aC,dt,aD,aE,aF,du,f,dv,bZ,d,b0,z,dw,dx int32
var dy,dz,aG,aH,aI,aJ,O,aK,aL,b1,b2,b3,dA,b4,b5,b6 int32
var b7,b8,dB,b9,P,ca,A,cb,dC,cc,cd,ce,cf,dD,aM,cg int32
var ch,dE,aN,aO,dF,ci,cj,ck,dG,dH,cl,dI int32
var q,r int64
aP=0
s=m.G0
c=s+ -64
m.G0=c
cm= *_i32(a,uint32(l0)+20)
aQ= *_i32(a,uint32(cm))
cn= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(cn))
aR= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l2))=aP
aS= *_i32(a,uint32(l0)+16)
co= *_i32(a,uint32(aS))
cp= *_i32(a,uint32(aS)+8)
Q= *_i32(a,uint32(co+cp<<2-4))
cq= *_i32(a,uint32(Q)+4)
if aR!=cq{goto f
}
cr= *_i32(a,uint32(Q)+12)
if cr!=2{goto f
}
aT= *_i32(a,uint32(l0)+20)
R= *_i32(a,uint32(aT)+8)
if R==0{goto h
}
cs= *_i32(a,uint32(aT))
S=cs+R<<2-4
aU=1-R
E:ct= *_i32(a,uint32(S))
if Q!=ct{goto F
}
aX=1
G:if aX!=0{goto f
}
aY= *_i32(a,uint32(l0)+16)
aZ= *_i32(a,uint32(aY)+8)
if aZ==0{goto a
}
*_i32(a,uint32(aY)+8)=aZ-1
a:m.G0=c- -64
return
f:a0=4
T=aP
H:cu= *_i32(a,uint32(l0)+20)
U= *_i32(a,uint32(cu)+8)
if U==0{goto a
}
a1=1
V=aQ-a0+U<<2
W=a1-U
I:g= *_i32(a,uint32(V))
if g==27983344{goto a
}
cv= *_i32(a,uint32(g)+4)
if aR!=cv{goto J
}
X=s+ -4
a4= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(a4)+8)
if Y==0{goto i
}
cw= *_i32(a,uint32(a4))
Z=cw+Y<<2-4
aa=1-Y
K:cx= *_i32(a,uint32(Z))
if g!=cx{goto L
}
a7=1
if X==0{ab=a7
goto j
}
a8=a7
a9=0-aa
M: *_i32(a,uint32(X))=a9
ab=a8
j:if ab==0{goto N
}
ba= *_i32(a,uint32(l0)+16)
ac= *_i32(a,uint32(ba)+8)
if ac==0{goto k
}
t=0-W
cA= *_i32(a,uint32(ba))
ad=cA+ac<<2-4
bb=ac
O:ae= *_i32(a,uint32(ad))
if ae==g{goto P
}
bc= *_i32(a,uint32(ae)+4)
bd= *_i32(a,uint32(ae)+12)
af=8
if 197<uint32(bc){ag=af
goto l
}
if 7<uint32(bd){ag=af
goto l
}
cB= *_i32(a,uint32(bc<<5+27810752+bd<<2))
ag=base.B2i32(cB&af!=0)
l:if ag&1!=0{goto k
}
be=bb-1
if be!=0{ad=ad-4
bb=be
goto O
}
k:cC= *_i32(a,uint32(l0)+36)
Fn4291(m,cC,l1,25)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
goto a
h:aX=0
goto G
F:aV=1
aW=aU+aV
if aW!=aV{S=S-4
aU=aW
goto E
}
goto h
Q: *_i32(a,uint32(l2))=2
goto a
J:a2=1
a3=W+a2
if a3==a2{goto a
}
V=V-4
W=a3
goto I
R:if E!=0{goto S
}
T:goto a
m:bl= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(bl)+8)
if G==0{goto n
}
bm= *_i32(a,uint32(bl))
u=0
bn=G
U:cN= *_i32(a,uint32(u+(bm+G<<2)-4))
if g!=cN{goto V
}
bp=0-u
if bp!=0{goto W
}
X:br= *_i32(a,uint32(l0)+20)
cO= *_i32(a,uint32(br)+8)
*_i32(a,uint32(br)+8)=cO-1
n:goto a
i:C=0
if X==C{ab=C
goto j
}
a8=C
a9=C
goto M
L:a5=1
a6=aa+a5
if a6!=a5{Z=Z-4
aa=a6
goto K
}
goto i
N:cy= *_i32(a,uint32(l0)+36)
Fn4291(m,cy,l1,23)
a=m.M
cz=m.ExcPending
if cz==0{goto m
}
b:return
P:bf= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(bf)+8)
if ah!=0{goto Y
}
Z:cG= *_i32(a,uint32(l0)+36)
Fn4291(m,cG,l1,22)
a=m.M
cH=m.ExcPending
if cH!=0{goto b
}
cI= *_i32(a,uint32(l0)+16)
cJ= *_i32(a,uint32(cI)+8)
ai=cJ
aa:aj= *_i32(a,uint32(c)+60)
*_i32(a,uint32(c)+56)=aj
if uint32(ai)<=uint32(aj){goto o
}
bg=aj
ab:D=2
bh= *_i32(a,uint32(B+bg<<(uint(D)%32)))
bi= *_i32(a,uint32(bh)+4)
bj= *_i32(a,uint32(bh)+12)
if 197<uint32(bi){ak=D
goto p
}
if 7<uint32(bj){ak=D
goto p
}
cK= *_i32(a,uint32(bi<<5+27810752+bj<<2))
ak=base.B2i32(cK&D!=0)
p:E= *_i32(a,uint32(c)+56)
if ak&1!=0{goto ac
}
al=E+1
*_i32(a,uint32(c)+56)=al
if uint32(al)<uint32(ai){bg=al
goto ab
}
o:F= *_i32(a,uint32(l0)+16)
am= *_i32(a,uint32(F)+8)
if am!=0{goto ad
}
q:goto m
Y:cE= *_i32(a,uint32(bf))
cF= *_i32(a,uint32(cE+ah<<2-4))
if g==cF{ai=ah
goto aa
}
goto Z
ac:bk=E<<2
h= *_i32(a,uint32(B+bk))
if h!=0{goto R
}
goto o
ad:cL= *_i32(a,uint32(F))
an=cL+am<<2-4
ao=am
ae:cM= *_i32(a,uint32(an))
if g!=cM{goto af
}
*_i32(a,uint32(F)+8)=ao-1
goto q
ag: *_i32(a,uint32(F)+8)=ap
goto q
af:ap=ao-1
if ap!=0{an=an-4
ao=ap
goto ae
}
goto ag
V:bo=bn-1
if bo!=0{u=u-4
bn=bo
goto U
}
goto n
W:bq=bm+G<<2+u
base.MemoryCopy(m,bq-4,bq,bp)
goto X
ah:c3= *_i32(a,uint32(b)+28)
if c3!=0{goto ai
}
aj:bQ=s+ -12
c8=m.G0
l=c8-16
m.G0=l
*_i32(a,uint32(bQ))=0
if bs!=0{j=bs
goto r
}
bR=0
bS= *_i32(a,uint32(l0)+16)
bT= *_i32(a,uint32(bS)+8)
if bT==bR{j=bR
goto r
}
c9= *_i32(a,uint32(bS))
da= *_i32(a,uint32(c9+bT<<2-4))
j=da
r:db=int32(*_u8(a,uint32(l0)+40))
if db!=1{n=j
goto c
}
dc= *_i32(a,uint32(j)+12)
if dc!=2{k=j
goto d
}
dd= *_i32(a,uint32(j)+4)
bU=dd-178
if 11<uint32(bU){k=j
goto d
}
if int32(1)<<(uint(bU)%32)&2371==0{k=j
goto d
}
bV=Fn4325(m,l0,181,l+12)
a=m.M
N=Fn4325(m,l0,178,l+8)
a=m.M
if bV!=0{goto ak
}
if N!=0{goto s
}
bW= *_i32(a,uint32(l0)+16)
dh= *_i32(a,uint32(bW)+8)
if dh==0{goto al
}
di= *_i32(a,uint32(bW))
dj= *_i32(a,uint32(di))
n=dj
c:if n!=0{k=n
goto d
}
e=0
e:m.G0=l+16
if e==0{goto a
}
ds= *_i32(a,uint32(c)+52)
if ds==1{goto am
}
aF= *_i32(a,uint32(e)+36)
if aF!=0{goto an
}
*_i32(a,uint32(e)+32)=b
ao: *_i32(a,uint32(b)+24)=aF
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(e)+36)=b
ap:r=0
*_i64(a,uint32(c)+32)=r
*_i64(a,uint32(c)+40)=r
*_i64(a,uint32(c)+24)=r
*_i64(a,uint32(c)+16)=r
*_i64(a,uint32(c)+8)=r
*_i64(a,uint32(c))=r
*_i32(a,uint32(c)+32)=g
du= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+40)=du
f=Fn4269(m,l0,c,2)
a=m.M
dv=m.ExcPending
if dv!=0{goto b
}
if f==0{goto aq
}
bZ= *_i32(a,uint32(h)+32)
if bZ!=0{goto ar
}
as:aJ= *_i32(a,uint32(h)+36)
if aJ!=0{goto at
}
*_i32(a,uint32(h)+32)=f
au: *_i32(a,uint32(f)+24)=aJ
*_i32(a,uint32(f)+20)=0
*_i32(a,uint32(f)+28)=h
*_i32(a,uint32(h)+36)=f
O= *_i32(a,uint32(l0)+20)
aK= *_i32(a,uint32(O)+8)
if uint32(t)<uint32(aK){goto av
}
aw:b5= *_i32(a,uint32(l0)+20)
b6= *_i32(a,uint32(b5)+8)
if uint32(o)<uint32(b6){goto ax
}
b7=b6
ay:b8=Fn3751(m,b5,b7,f)
a=m.M
dB=m.ExcPending
if dB!=0{goto b
}
*_i32(a,uint32(l2))=b8
if b8!=0{goto a
}
b9= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(b9)+8)
if P==0{goto t
}
ca= *_i32(a,uint32(b9))
A=0
cb=P
az:dC= *_i32(a,uint32(A+(ca+P<<2)-4))
if g!=dC{goto aA
}
cd=0-A
if cd!=0{goto aB
}
aC:cf= *_i32(a,uint32(l0)+16)
dD= *_i32(a,uint32(cf)+8)
*_i32(a,uint32(cf)+8)=dD-1
t:aM=s+ -8
cg= *_i32(a,uint32(l0)+16)
ch= *_i32(a,uint32(cg)+8)
if ch!=0{goto aD
}
aE:cj=0
if aM==cj{goto g
}
ck=cj
aF: *_i32(a,uint32(aM))=ck
g:dG= *_i32(a,uint32(l0)+16)
dH= *_i32(a,uint32(c)+56)
cl=Fn3751(m,dG,dH+1,f)
a=m.M
dI=m.ExcPending
if dI!=0{goto b
}
*_i32(a,uint32(l2))=cl
if cl!=0{goto a
}
if uint32(T&65535)<7{T=T+a1
goto H
}
goto a
S:cP= *_i32(a,uint32(c)+60)
bs= *_i32(a,uint32(B+cP<<2-4))
H=bk+(B-a0)
b=h
o=t
bt=0
aG:p= *_i32(a,uint32(H))
if p==g{goto ah
}
aq=s+ -12
bu= *_i32(a,uint32(l0)+20)
ar= *_i32(a,uint32(bu)+8)
if ar==0{goto u
}
cQ= *_i32(a,uint32(bu))
as=cQ+ar<<2-4
at=1-ar
aH:cR= *_i32(a,uint32(as))
if p!=cR{goto aI
}
bx=1
if aq==0{J=bx
goto v
}
by=bx
bz=0-at
aJ: *_i32(a,uint32(aq))=bz
J=by
v:au=bt+1
if uint32(au)<4{goto w
}
if J==0{goto w
}
bA= *_i32(a,uint32(l0)+20)
K= *_i32(a,uint32(bA)+8)
if K==0{goto x
}
bB= *_i32(a,uint32(bA))
v=0
bC=K
aK:cS= *_i32(a,uint32(v+(bB+K<<2)-4))
if p!=cS{goto aL
}
bE=0-v
if bE!=0{goto aM
}
aN:bG= *_i32(a,uint32(l0)+20)
cT= *_i32(a,uint32(bG)+8)
*_i32(a,uint32(bG)+8)=cT-1
x:ay=b
az=o
y:if E!=au{H=H-4
b=ay
o=az
bt=au
goto aG
}
goto T
u:I=0
if aq==I{J=I
goto v
}
by=I
bz=I
goto aJ
aI:bv=1
bw=at+bv
if bw!=bv{as=as-4
at=bw
goto aH
}
goto u
w:if J==0{goto aO
}
q=0
*_i64(a,uint32(c)+32)=q
*_i64(a,uint32(c)+40)=q
*_i64(a,uint32(c)+24)=q
*_i64(a,uint32(c)+16)=q
*_i64(a,uint32(c)+8)=q
*_i64(a,uint32(c))=q
*_i32(a,uint32(c)+32)=p
cW= *_i32(a,uint32(p)+4)
*_i32(a,uint32(c)+40)=cW
i=Fn4269(m,l0,c,2)
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
if i==0{goto Q
}
bO= *_i32(a,uint32(c)+52)
*_i32(a,uint32(aQ+bO<<2))=i
*_i32(a,uint32(H))=i
cY= *_i32(a,uint32(b)+28)
if cY!=0{goto aP
}
aQ:if b==h{goto aR
}
bP=o
aS:ax= *_i32(a,uint32(i)+36)
if ax!=0{goto aT
}
*_i32(a,uint32(i)+32)=b
aU: *_i32(a,uint32(b)+24)=ax
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=i
*_i32(a,uint32(i)+36)=b
ay=i
az=bP
goto y
aL:bD=bC-1
if bD!=0{v=v-4
bC=bD
goto aK
}
goto x
aM:bF=bB+K<<2+v
base.MemoryCopy(m,bF-4,bF,bE)
goto aN
aO:bH= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(bH)+8)
if L==0{goto z
}
bI= *_i32(a,uint32(bH))
w=0
bJ=L
aV:cU= *_i32(a,uint32(w+(bI+L<<2)-4))
if p!=cU{goto aW
}
bL=0-w
if bL!=0{goto aX
}
aY:bN= *_i32(a,uint32(l0)+16)
cV= *_i32(a,uint32(bN)+8)
*_i32(a,uint32(bN)+8)=cV-1
z:ay=b
az=o
goto y
aW:bK=bJ-1
if bK!=0{w=w-4
bJ=bK
goto aV
}
goto z
aX:bM=bI+L<<2+w
base.MemoryCopy(m,bM-4,bM,bL)
goto aY
aP:x= *_i32(a,uint32(b)+28)
if x==0{goto A
}
cZ= *_i32(a,uint32(x)+32)
if b==cZ{goto aZ
}
a0:c1= *_i32(a,uint32(x)+36)
if c1!=b{goto A
}
c2= *_i32(a,uint32(b)+24)
*_i32(a,uint32(x)+36)=c2
A:av= *_i32(a,uint32(b)+24)
aw= *_i32(a,uint32(b)+20)
if aw!=0{goto a1
}
a2:if av!=0{goto a3
}
a4: *_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=0
goto aQ
aZ:c0= *_i32(a,uint32(b)+20)
*_i32(a,uint32(x)+32)=c0
goto a0
a1: *_i32(a,uint32(aw)+24)=av
goto a2
a3: *_i32(a,uint32(av)+20)=aw
goto a4
aR:bP=bO+1
goto aS
aT: *_i32(a,uint32(ax)+20)=b
goto aU
ai:y= *_i32(a,uint32(b)+28)
if y==0{goto B
}
c4= *_i32(a,uint32(y)+32)
if b==c4{goto a5
}
a6:c6= *_i32(a,uint32(y)+36)
if c6!=b{goto B
}
c7= *_i32(a,uint32(b)+24)
*_i32(a,uint32(y)+36)=c7
B:aA= *_i32(a,uint32(b)+24)
aB= *_i32(a,uint32(b)+20)
if aB!=0{goto a7
}
a8:if aA!=0{goto a9
}
ba: *_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=0
goto aj
a5:c5= *_i32(a,uint32(b)+20)
*_i32(a,uint32(y)+32)=c5
goto a6
a7: *_i32(a,uint32(aB)+24)=aA
goto a8
a9: *_i32(a,uint32(aA)+20)=aB
goto ba
d:dp= *_i32(a,uint32(k)+4)
if dp!=181{e=k
goto e
}
dq= *_i32(a,uint32(k)+12)
if dq!=2{e=k
goto e
}
dr= *_i32(a,uint32(k)+92)
e=dr
goto e
s:dk= *_i32(a,uint32(N)+28)
if dk!=0{goto bb
}
dl= *_i32(a,uint32(l)+8)
bX=dl-1
bY= *_i32(a,uint32(l0)+16)
dm= *_i32(a,uint32(bY)+8)
if uint32(dm)<=uint32(bX){goto bc
}
dn= *_i32(a,uint32(bY))
do= *_i32(a,uint32(dn+bX<<2))
n=do
goto c
ak:if N!=0{goto bd
}
be:dg= *_i32(a,uint32(bV)+92)
e=dg
goto e
bd:de= *_i32(a,uint32(l)+12)
df= *_i32(a,uint32(l)+8)
if uint32(de)<=uint32(df){goto s
}
goto be
al:n=0
goto c
bb: *_i32(a,uint32(bQ))=1
n=N
goto c
bc:n=0
goto c
am:aC= *_i32(a,uint32(e)+24)
if aC!=0{goto bf
}
aD= *_i32(a,uint32(e)+28)
if aD==0{goto bg
}
*_i32(a,uint32(aD)+32)=b
aE=aD
C: *_i32(a,uint32(b)+24)=aC
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+28)=aE
*_i32(a,uint32(e)+24)=b
goto ap
bf: *_i32(a,uint32(aC)+20)=b
dt= *_i32(a,uint32(e)+28)
aE=dt
goto C
bg:aE=0
goto C
an: *_i32(a,uint32(aF)+20)=b
goto ao
aq: *_i32(a,uint32(l2))=2
goto a
ar:d=bZ
bh:b0= *_i32(a,uint32(d)+20)
z= *_i32(a,uint32(d)+28)
if z==0{goto D
}
dw= *_i32(a,uint32(z)+32)
if d==dw{goto bi
}
bj:dy= *_i32(a,uint32(z)+36)
if dy!=d{goto D
}
dz= *_i32(a,uint32(d)+24)
*_i32(a,uint32(z)+36)=dz
D:aG= *_i32(a,uint32(d)+24)
aH= *_i32(a,uint32(d)+20)
if aH!=0{goto bk
}
bl:if aG!=0{goto bm
}
bn: *_i64(a,uint32(d)+20)=0
*_i32(a,uint32(d)+28)=0
aI= *_i32(a,uint32(f)+36)
if aI!=0{goto bo
}
*_i32(a,uint32(f)+32)=d
bp: *_i32(a,uint32(d)+24)=aI
*_i32(a,uint32(d)+20)=0
*_i32(a,uint32(d)+28)=f
*_i32(a,uint32(f)+36)=d
if b0!=0{d=b0
goto bh
}
goto as
bi:dx= *_i32(a,uint32(d)+20)
*_i32(a,uint32(z)+32)=dx
goto bj
bk: *_i32(a,uint32(aH)+24)=aG
goto bl
bm: *_i32(a,uint32(aG)+20)=aH
goto bn
bo: *_i32(a,uint32(aI)+20)=d
goto bp
at: *_i32(a,uint32(aJ)+20)=f
goto au
av:aL=t+1
if uint32(aL)<uint32(aK){goto bq
}
b4=t
br: *_i32(a,uint32(O)+8)=b4
goto aw
bq:b1=(aK-aL)<<2
if b1!=0{goto bs
}
bt:dA= *_i32(a,uint32(O)+8)
b4=dA-1
goto br
bs:b2= *_i32(a,uint32(O))
b3=2
base.MemoryCopy(m,b2+t<<(uint(b3)%32),b2+aL<<(uint(b3)%32),b1)
goto bt
ax:b7=o
goto ay
aA:cc=cb-1
if cc!=0{A=A-4
cb=cc
goto az
}
goto t
aB:ce=ca+P<<2+A
base.MemoryCopy(m,ce-4,ce,cd)
goto aC
aD:dE= *_i32(a,uint32(cg))
aN=dE
aO=0
bu:dF= *_i32(a,uint32(aN))
if h==dF{goto bv
}
ci=aO+1
if ch!=ci{aN=aN+4
aO=ci
goto bu
}
goto aE
bv:if aM!=0{ck=aO
goto aF
}
goto g
goto g
}
func Fn6998(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a4,b,S,a5,T,a6,a7,D,a8,a9,ba,bb,bc,c,U,bd int32
var be,V,bf,W,bg,X,Y,n,bh,Z,E,o,aa,ab,F,ac int32
var G,e,f,H,bi,bj,ad,ae,af,p,q,bk,bl,bm,bn,ag int32
var bo,ah,bp,bq,br,bs,ai,bt,aj,bu,bv,bw,ak,bx,al,by int32
var bz,am,bA,bB,bC,bD,an,bE,bF,ao,ap,aq,I,bG,ar,bH int32
var as,J,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,d,at,bR,bS,au int32
var bT,av,bU,aw,ax,r,bV,ay,K,s,g,bW,bX,bY,bZ,az int32
var b0,aA,aB,h,aC,b1,b2,aD,b3,aE,b4,aF,aG,t,b5,aH int32
var L,u,N,v,i,aI,b6,b7,aJ,b8,aK,b9,aL,aM,w,ca int32
var aN,O,j,k,aO,cb,cc,aP,cd,aQ,ce,aR,aS,x,cf,aT int32
var P,l,Q,R,cg,ch,ci,cj,aU,ck,aV,cl,cm,cn,co,cp int32
var cq,aW,cr,aX,cs,ct,cu int32
var cv,aY,aZ,a0,y,cw,cx,cy,a1,a2,a3,z,cz,cA,cB,A int64
var cC,cD,B,cE,cF,C,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int64
_=bM
a4=m.G0
b=a4-128
m.G0=b
S= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=S-1
if S==0{goto k
}
*_i32(a,uint32(b)+96)=1
D:a5= *_i32(a,uint32(l2)+uint32(_consts[5]))
if a5!=42{goto c
}
cv= *_i64(a,uint32(l2)+uint32(_consts[6]))
if cv== -1{goto c
}
T=Fn13254(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=T
aY= *_i64(a,uint32(l2)+uint32(_consts[6]))
if aY!=0{goto E
}
c=T
F:y=0
U=0
bd=int32(*_u8(a,uint32(c)+8))
if bd&4!=0{goto G
}
W= *_i32(a,uint32(c)+16)
bg= *_i32(a,uint32(c)+12)
X= *_i32(a,uint32(W+(bg|base.I32_wrap_i64(y))<<2))
if X== -1{E=U
goto e
}
Y=X
H:n=Y+W
cx= *_i64(a,uint32(n)+16)
if cx!=y{goto l
}
bh= *_i32(a,uint32(n)+24)
if bh!=0{goto l
}
o=n
m:if o!=0{goto I
}
J:bn=int32(*_u8(a,uint32(b)+97))
if bn==0{goto n
}
ag= *_i32(a,uint32(b)+88)
bo= *_i32(a,uint32(ag))
ah=bo-1
*_i32(a,uint32(ag))=ah
if ah!=0{goto n
}
bp= *_i32(a,uint32(b)+88)
Fn13802(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
n:Fn11415(m,l3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
o:m.G0=b+128
return
k:bD=int32(*_u16(a,uint32(l2)+uint32(_consts[7])))
*_u16(a,uint32(l2)+uint32(_consts[8]))=uint16(bD)
*_i32(a,uint32(b)+96)=1
*_i32(a,uint32(l3)+36)=b
*_i32(a,uint32(l3)+32)=b+72
an=l2+83032
bE=Fn6959(m,l2,an)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE<0{goto b
}
ao=16
ap=l0+ao
aq=b+32
I=b+ao
K:bG= *_i32(a,uint32(l2)+uint32(_consts[5]))
if bG!=42{goto b
}
cy= *_i64(a,uint32(l2)+uint32(_consts[6]))
if cy== -1{goto b
}
ar=Fn13254(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=ar
a1= *_i64(a,uint32(l2)+uint32(_consts[6]))
if a1!=0{goto L
}
d=ar
M:z=0
at=0
bR=int32(*_u8(a,uint32(d)+8))
if bR&4!=0{goto N
}
av= *_i32(a,uint32(d)+16)
bU= *_i32(a,uint32(d)+12)
aw= *_i32(a,uint32(av+(bU|base.I32_wrap_i64(z))<<2))
if aw== -1{K=at
goto f
}
ax=aw
O:r=ax+av
cA= *_i64(a,uint32(r)+16)
if cA!=z{goto p
}
bV= *_i32(a,uint32(r)+24)
if bV!=0{goto p
}
s=r
q:if s==0{goto b
}
g= *_i32(a,uint32(s))
bW= *_i32(a,uint32(g)+16)
switch bW-7{case 0:goto P
case 1:goto Q
default:}
r:bZ=int32(*_u8(a,uint32(b)+97))
if bZ==0{goto d
}
az= *_i32(a,uint32(b)+88)
b0= *_i32(a,uint32(az))
aA=b0-1
*_i32(a,uint32(az))=aA
if aA==0{goto s
}
d: *_i32(a,uint32(b)+96)=1
cn=Fn6959(m,l2,an)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if 0<=cn{goto K
}
b:cp=65535
*_u16(a,uint32(l2)+uint32(_consts[8]))=uint16(cp)
cq=int32(*_u8(a,uint32(b)+97))
if cq==0{goto t
}
aW= *_i32(a,uint32(b)+88)
cr= *_i32(a,uint32(aW))
aX=cr-1
*_i32(a,uint32(aW))=aX
if aX!=0{goto t
}
cs= *_i32(a,uint32(b)+88)
Fn13802(m,cs)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
t:Fn11415(m,l3)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto o
R:Fn11415(m,l3)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto o
c:goto R
a:return
S:bw=int32(*_u8(a,uint32(b)+97))
if bw==0{goto u
}
ak= *_i32(a,uint32(b)+88)
bx= *_i32(a,uint32(ak))
al=bx-1
*_i32(a,uint32(ak))=al
if al!=0{goto u
}
by= *_i32(a,uint32(b)+88)
Fn13802(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
u:am= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=am-1
if am==0{goto k
}
*_i32(a,uint32(b)+96)=1
bA=Fn6959(m,l2,l2+83032)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if 0<=bA{goto D
}
goto c
T:bs=int32(*_u8(a,uint32(b)+97))
if bs==0{goto c
}
ai= *_i32(a,uint32(b)+88)
bt= *_i32(a,uint32(ai))
aj=bt-1
*_i32(a,uint32(ai))=aj
if aj!=0{goto c
}
bu= *_i32(a,uint32(b)+88)
Fn13802(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto c
E:a7= *_i32(a,uint32(l2)+uint32(_consts[9]))
aZ=aY
U:D=Fn6501(m,a7,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if D==0{goto T
}
a9= *_i32(a,uint32(b))
Fn11572(m,b+88,D,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn11415(m,D)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
a0=aZ-1
if a0!=0{aZ=a0
goto U
}
bc= *_i32(a,uint32(b)+88)
c=bc
goto F
e:o=E
goto m
G:cw=int64(*_u32(a,uint32(c)+20))
if uint64(y)<uint64(cw){goto V
}
W:o=0
goto m
V:be= *_i32(a,uint32(c)+16)
V=be+base.I32_wrap_i64(y)<<4
bf=int32(*_u8(a,uint32(V)+8))
if bf!=0{E=V
goto e
}
goto W
X:E=U
goto e
l:Z= *_i32(a,uint32(n)+12)
if Z!= -1{Y=Z
goto H
}
goto X
I:aa= *_i32(a,uint32(o))
ab= *_i32(a,uint32(l3))
F=0
ac=int32(*_u8(a,uint32(aa+20)))
if ac==F{p=ab
q=F
goto g
}
G=aa+21
e=ab
f=ac
Y:H=int32(*_u8(a,uint32(e)))
if H==0{goto Z
}
if f==H{goto v
}
bi=Fn37838(m,f)
a=m.M
bj=Fn37838(m,H)
a=m.M
if bi==bj{goto v
}
p=e
q=f
g:bk=Fn37838(m,q)
a=m.M
bl=int32(*_u8(a,uint32(p)))
bm=Fn37838(m,bl)
a=m.M
if bk-bm==0{goto S
}
goto J
aa:p=ae
q=F
goto g
Z:p=e
q=f
goto g
v:ad=1
ae=e+ad
af=int32(*_u8(a,uint32(G)))
if af!=0{G=G+ad
e=ae
f=af
goto Y
}
goto aa
L:as= *_i32(a,uint32(l2)+uint32(_consts[9]))
a2=a1
ab:J=Fn6501(m,as,b+124)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if J!=0{goto ac
}
Fn11567(m,b+88,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
ad:a3=a2-1
if a3!=0{a2=a3
goto ab
}
bQ= *_i32(a,uint32(b)+88)
d=bQ
goto M
ac:bJ= *_i32(a,uint32(b)+124)
Fn6502(m,as,J,bJ,b+104)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(b)+88)
bM=Fn13301(m,bL,b+104)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn11415(m,J)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto ad
f:s=K
goto q
N:cz=int64(*_u32(a,uint32(d)+20))
if uint64(z)<uint64(cz){goto ae
}
af:s=0
goto q
ae:bS= *_i32(a,uint32(d)+16)
au=bS+base.I32_wrap_i64(z)<<4
bT=int32(*_u8(a,uint32(au)+8))
if bT!=0{K=au
goto f
}
goto af
ag:K=at
goto f
p:ay= *_i32(a,uint32(r)+12)
if ay!= -1{ax=ay
goto O
}
goto ag
s:cl= *_i32(a,uint32(b)+88)
Fn13802(m,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto d
w:aB=int32(*_u8(a,uint32(g)+20))
if aB!=112{goto ah
}
h= *_i32(a,uint32(b)+88)
A=1
aC=0
b1=int32(*_u8(a,uint32(h)+8))
if b1&4!=0{goto ai
}
aE= *_i32(a,uint32(h)+16)
b4= *_i32(a,uint32(h)+12)
aF= *_i32(a,uint32(aE+(b4|base.I32_wrap_i64(A))<<2))
if aF== -1{L=aC
goto h
}
aG=aF
aj:t=aG+aE
cD= *_i64(a,uint32(t)+16)
if cD!=A{goto x
}
b5= *_i32(a,uint32(t)+24)
if b5!=0{goto x
}
u=t
y:if u==0{goto b
}
N=u
v=2
ak:i= *_i32(a,uint32(b)+88)
B=base.I64_extend_i32_u(v)
aI=0
b6=int32(*_u8(a,uint32(i)+8))
if b6&4!=0{goto al
}
aK= *_i32(a,uint32(i)+16)
b9= *_i32(a,uint32(i)+12)
aL= *_i32(a,uint32(aK+(b9|base.I32_wrap_i64(B))<<2))
if aL== -1{O=aI
goto i
}
aM=aL
am:w=aM+aK
cF= *_i64(a,uint32(w)+16)
if cF!=B{goto z
}
ca= *_i32(a,uint32(w)+24)
if ca!=0{goto z
}
j=w
A:if j==0{goto b
}
k= *_i32(a,uint32(b)+88)
C=base.I64_extend_i32_u(v+1)
aO=0
cb=int32(*_u8(a,uint32(k)+8))
if cb&4!=0{goto an
}
aQ= *_i32(a,uint32(k)+16)
ce= *_i32(a,uint32(k)+12)
aR= *_i32(a,uint32(aQ+(ce|base.I32_wrap_i64(C))<<2))
if aR== -1{P=aO
goto j
}
aS=aR
ao:x=aS+aQ
cH= *_i64(a,uint32(x)+16)
if cH!=C{goto B
}
cf= *_i32(a,uint32(x)+24)
if cf!=0{goto B
}
l=x
C:if l==0{goto b
}
cI= *_i64(a,uint32(ap)+8)
*_i64(a,uint32(b)+8)=cI
cJ= *_i64(a,uint32(ap))
*_i64(a,uint32(b))=cJ
if aB==112{goto ap
}
Q=I
R=aq
aq:cM= *_i64(a,uint32(j)+8)
*_i64(a,uint32(Q)+8)=cM
cN= *_i64(a,uint32(j))
*_i64(a,uint32(Q))=cN
cO= *_i64(a,uint32(l))
*_i64(a,uint32(R))=cO
cP= *_i64(a,uint32(l)+8)
*_i64(a,uint32(R)+8)=cP
*_i32(a,uint32(l3)+44)=v+2
cg=Fn12021(m,l3+8,l3+56)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg!=0{goto b
}
Fn13803(m,b+72)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=int32(*_u8(a,uint32(b)+97))
if cj==0{goto d
}
aU= *_i32(a,uint32(b)+88)
ck= *_i32(a,uint32(aU))
aV=ck-1
*_i32(a,uint32(aU))=aV
if aV!=0{goto d
}
goto s
P:bX= *_i32(a,uint32(g)+20)
bY= *_i32(a,uint32(g+23))
if bX^1936942445|(bY^1701273971)==0{goto w
}
goto r
Q:cB= *_i64(a,uint32(g)+20)
if cB!=7306916068917079408{goto r
}
goto w
ah:N=0
v=1
goto ak
h:u=L
goto y
ai:cC=int64(*_u32(a,uint32(h)+20))
if uint64(A)<uint64(cC){goto ar
}
as:u=0
goto y
ar:b2= *_i32(a,uint32(h)+16)
aD=b2+base.I32_wrap_i64(A)<<4
b3=int32(*_u8(a,uint32(aD)+8))
if b3!=0{L=aD
goto h
}
goto as
at:L=aC
goto h
x:aH= *_i32(a,uint32(t)+12)
if aH!= -1{aG=aH
goto aj
}
goto at
i:j=O
goto A
al:cE=int64(*_u32(a,uint32(i)+20))
if uint64(B)<uint64(cE){goto au
}
av:j=0
goto A
au:b7= *_i32(a,uint32(i)+16)
aJ=b7+base.I32_wrap_i64(B)<<4
b8=int32(*_u8(a,uint32(aJ)+8))
if b8!=0{O=aJ
goto i
}
goto av
aw:O=aI
goto i
z:aN= *_i32(a,uint32(w)+12)
if aN!= -1{aM=aN
goto am
}
goto aw
j:l=P
goto C
an:cG=int64(*_u32(a,uint32(k)+20))
if uint64(C)<uint64(cG){goto ax
}
ay:l=0
goto C
ax:cc= *_i32(a,uint32(k)+16)
aP=cc+base.I32_wrap_i64(C)<<4
cd=int32(*_u8(a,uint32(aP)+8))
if cd!=0{P=aP
goto j
}
goto ay
az:P=aO
goto j
B:aT= *_i32(a,uint32(x)+12)
if aT!= -1{aS=aT
goto ao
}
goto az
ap:cK= *_i64(a,uint32(N)+8)
*_i64(a,uint32(I)+8)=cK
cL= *_i64(a,uint32(N))
*_i64(a,uint32(I))=cL
Q=aq
R=b+48
goto aq
}
func Fn8581(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var X,bZ,b0,b1,b,b2,b3,aW,b4,b5,b6,b7,j,b8,b9,ca int32
var k,cb,aX,Y,D,cc,cd,Z,aa,ce,aY,cf,ab,ac,cg,aZ int32
var ad,ch,f,ci,ae,c,E,F,s,cj,a0,ck,af,ag,cl,a1 int32
var cm,ah,ai,cn,a2,Q,a3,t,G,co,e,cp,cq,u,cr,r int32
var aj,a4,cs,ct,a5,a6,ak,cu,cv,a7,cw,H,a8,cx,cy,a9 int32
var ba,cz,R,cA,cB,bb,bc,bd,cC,S,be,cD,bf,cE,bg,bh int32
var bi,al,am,cF,v,cG,cH,cI,d,cJ,I,cK,cL,J,w,cM int32
var bj,cN,an,ao,cO,bk,bl,cP,ap,aq,cQ,bm,bn,T,cR,bo int32
var K,cS,cT,ar,bp,h,x,cU,bq,cV,as,at,cW,br,cX,au int32
var av,cY,bs,l,bt,cZ,c0,aw,ax,c1,bu,ay,az,c2,bv,y int32
var c3,c4,aA,c5,c6,c7,c8,c9,z,A,da,bw,db,dc,dd,de int32
var n,df,bx,dg,by,dh,di,dj,bz,dk,dl,dm,dn,bA,do,dp int32
var dq,dr,ds,dt,U,du,bB,dv,bC,dw,dx,dy,dz,dA,dB,bD int32
var dC,dD,g,dE,bE,o,L,bF,bG,aB,dF,bH,dG,bI,dH,dI int32
var bJ,dJ,V,bK,dK,bL,dL,N,p,dM,dN,aC,aD,dO,bM,dP int32
var aE,aF,dQ,bN,O,dR,bO,dS,bP,i,B,dT,bQ,dU,aG,aH int32
var dV,bR,dW,aI,aJ,dX,bS,q,bT,dY,dZ,aK,aL,d0,bU,aM int32
var aN,d1,bV,C,W,aO,d2,P,d3,aP,aQ,bW,d4,d5,d6,aR int32
var d7,bX,aS,aT,d8,bY,aU,aV int32
var d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek int64
X=0
bZ=m.G0
b0=m.G4
if bZ-b0<65536{goto H
}
b1=m.G0
b=b1-144
m.G0=b
b2=int32(*_u8(a,uint32(l1)+8))
switch b2-7{case 0:goto I
case 1:goto J
default:j=X
}
o:d9= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+64)=d9
ea= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+56)=ea
eb= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+48)=eb
ec= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+40)=ec
ed= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+32)=ed
ee= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+24)=ee
b8= *(*int32)(unsafe.Add(a,_consts[10]))
if uint32(b)<=uint32(b8){goto K
}
ca= *_i32(a,uint32(j)+24)
if ca==0{goto L
}
*_i32(a,uint32(b)+120)=0
k=b+112
if l2!=0{goto M
}
aX=2
N: *_i32(a,uint32(b)+60)=aX
*_i32(a,uint32(b)+48)=b+80
*_i32(a,uint32(b)+52)=b+96
Y=b+76
D= *_i32(a,uint32(j)+20)
cc=int32(*_u8(a,uint32(j)+8))
if cc&4!=0{goto O
}
if D!=0{goto P
}
*_i32(a,uint32(Y))=0
p:ch= *_i32(a,uint32(b)+76)
f=Fn13275(m,j,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
ae=X
c=j
Q:E=0
F= *_i32(a,uint32(c)+20)
s= *_i32(a,uint32(b+76))
cj= *_i32(a,uint32(c)+8)
a0=cj&4
if a0!=0{goto R
}
if uint32(F)<=uint32(s){t=E
goto b
}
cm= *_i32(a,uint32(c)+16)
ah=s
ai=cm+s<<5+8
S:cn=int32(*_u8(a,uint32(ai)))
if cn!=0{Q=ah
goto q
}
a2=ah+1
if F!=a2{ah=a2
ai=ai+32
goto S
}
t=E
b:G=t
T:if G==0{P=ae
goto i
}
co=int32(*_u8(a,uint32(G)+8))
if co!=12{d=G
goto c
}
e= *_i32(a,uint32(G))
cp=int32(*_u8(a,uint32(e)+8))
switch cp{case 0:goto U
default:case 10:d=e
goto c
}
cq=int32(*_u8(a,uint32(l1)+8))
if cq!=8{d=e
goto c
}
u= *_i32(a,uint32(l1))
cr=int32(*_u8(a,uint32(u)+15))
if cr&64!=0{goto V
}
cA= *_i32(a,uint32(u)+16)
cB= *_i32(a,uint32(cA)+224)
bb= *_i32(a,uint32(cB+(e-u-32)>>2))
if bb!=0{am=bb
goto W
}
bc= *_i32(a,uint32(u)+16)
bd= *_i32(a,uint32(bc)+124)
if bd!=0{goto X
}
Y:bi=0
Z:al=bi
aa:if al==0{d=e
goto c
}
am=al
W:cF= *_i32(a,uint32(am)+28)
if cF&33554431==0{d=e
goto c
}
v=Fn11437(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_i64(a,uint32(v))=111669149697
eh= *_i64(a,uint32(e))
cH= *_i32(a,uint32(e)+8)
*_i32(a,uint32(v)+24)=0
*_i32(a,uint32(v)+16)=cH
*_i64(a,uint32(v)+8)=eh
*_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=v
Fn12096(m,v+24,am)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
d=e
c:cJ=int32(*_u8(a,uint32(d)+8))
if cJ!=10{goto ab
}
ac:J= *_i32(a,uint32(c)+20)
w= *_i32(a,uint32(b+76))
cM= *_i32(a,uint32(c)+8)
bj=cM&4
if bj!=0{goto ad
}
if uint32(w)<uint32(J){goto ae
}
*_i32(a,uint32(k)+8)=1
d:bp=b+76
h= *_i32(a,uint32(c)+20)
x= *_i32(a,uint32(bp))
cU= *_i32(a,uint32(c)+8)
bq=cU&4
if bq!=0{goto af
}
if uint32(h)<=uint32(x){goto e
}
cX= *_i32(a,uint32(c)+16)
au=x
av=cX+x<<5+8
ag:cY=int32(*_u8(a,uint32(av)))
if cY!=0{l=au
goto r
}
bs=au+1
if h!=bs{au=bs
av=av+32
goto ag
}
e:c3= *(*int32)(unsafe.Add(a,_consts[11]))
c4= *_i32(a,uint32(b)+76)
*_i32(a,uint32(c3+f*12)+4)=c4
aA= *_i32(a,uint32(d))
if l3==0{goto s
}
c5=int32(*_u8(a,uint32(aA)+16))
if c5!=7{goto s
}
c6= *_i32(a,uint32(d)+4)
c7= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+16)=c7
*_i32(a,uint32(b)+8)=aA
*_i32(a,uint32(b)+12)=c6
c8=int32(*_u8(a,uint32(d)+8))
if c8==10{goto ah
}
z=d
ai:A= *_i32(a,uint32(z))
da= *_i32(a,uint32(A))
if uint32(da)<2{goto aj
}
bw=Fn13279(m,A)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(z)+8)=775
*_i32(a,uint32(z))=bw
dc=int32(*_u8(a,uint32(A)+4))
if dc&64!=0{n=bw
goto t
}
dd= *_i32(a,uint32(A))
*_i32(a,uint32(A))=dd-1
de= *_i32(a,uint32(z))
n=de
t:df=int32(*_u8(a,uint32(n)+4))
if df&32==0{goto ak
}
bA=0
Fn13876(m,bA,9037408,bA)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
P= -1
i:d3= *(*int32)(unsafe.Add(a,_consts[11]))
aP=d3+f*12
aQ= *_i32(a,uint32(aP))
if 4294967293<uint32(aQ-1){goto u
}
bW=int32(*_u8(a,uint32(aQ)+10))
if bW==255{goto u
}
d4=bW-1
*_u8(a,uint32(aQ)+10)=uint8(d4)
u: *_i32(a,uint32(aP))=0
d5= *_i32(a,uint32(aP)+8)
if f!=d5{goto al
}
am:d6= *(*int32)(unsafe.Add(a,_consts[12]))
if d6-1==f{goto an
}
ao:aV=P
v:m.G0=b+144
return aV
H:base.Wasm_trap_unreachable()
for{}
J:aW= *_i32(a,uint32(l1))
b4= *_i32(a,uint32(aW)+20)
b5= *_i32(a,uint32(b4)+56)
b6=m.T0[b5].(func(*base.Module,int32)int32)(m,aW)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
j=b6
goto o
I:b3= *_i32(a,uint32(l1))
j=b3
goto o
a:return 0
K:Fn12081(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aV= -1
goto v
L:aV=X
goto v
M:cb= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+136)=cb
ef= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+128)=ef
aX=3
goto N
k: *_i32(a,uint32(Y))=ad
goto p
w:ad=D
goto k
P:cf= *_i32(a,uint32(j)+16)
ab=0
ac=cf+8
ap:cg=int32(*_u8(a,uint32(ac)))
if cg!=0{ad=ab
goto k
}
aZ=ab+1
if D!=aZ{ab=aZ
ac=ac+32
goto ap
}
goto w
aq:cd= *_i32(a,uint32(j)+16)
Z=0
aa=cd+8
ar:ce=int32(*_u8(a,uint32(aa)))
if ce!=0{ad=Z
goto k
}
aY=Z+1
if D!=aY{Z=aY
aa=aa+16
goto ar
}
goto w
O:if D!=0{goto aq
}
*_i32(a,uint32(Y))=0
goto p
q:if uint32(F)<=uint32(Q){t=E
goto b
}
a3= *_i32(a,uint32(c)+16)
if a0!=0{goto as
}
t=a3+Q<<5
goto b
R:if uint32(F)<=uint32(s){t=E
goto b
}
ck= *_i32(a,uint32(c)+16)
af=s
ag=ck+s<<4+8
at:cl=int32(*_u8(a,uint32(ag)))
if cl!=0{Q=af
goto q
}
a1=af+1
if F!=a1{af=a1
ag=ag+16
goto at
}
t=E
goto b
as:G=a3+Q<<4
goto T
l:d2= *(*int32)(unsafe.Add(a,_consts[0]))
if d2==0{ae=W
c=aO
goto Q
}
P=W
goto i
U:bP=b+76
i= *_i32(a,uint32(c)+20)
B= *_i32(a,uint32(bP))
dT= *_i32(a,uint32(c)+8)
bQ=dT&4
if bQ!=0{goto au
}
if uint32(i)<=uint32(B){goto f
}
dW= *_i32(a,uint32(c)+16)
aI=B
aJ=dW+B<<5+8
av:dX=int32(*_u8(a,uint32(aJ)))
if dX!=0{q=aI
goto x
}
bS=aI+1
if i!=bS{aI=bS
aJ=aJ+32
goto av
}
f:W=ae
aO=c
goto l
V:r=u
aw:aj=(e-r-32)>>4
if aj<0{goto y
}
a4= *_i32(a,uint32(r)+16)
cs= *_i32(a,uint32(a4)+24)
if cs<=aj{goto y
}
ct= *_i32(a,uint32(a4)+224)
a5= *_i32(a,uint32(ct+aj<<2))
if a5==0{ba=r
goto z
}
R=a5
m:al=R
goto aa
z:cz=Fn13597(m,ba,e)
a=m.M
R=cz
goto m
ax:cx= *_i32(a,uint32(H)+16)
cy= *_i32(a,uint32(cx)+224)
a9= *_i32(a,uint32(cy+(e-H-32)>>2))
if a9!=0{R=a9
goto m
}
ba=H
goto z
y:a6=0
ak= *_i32(a,uint32(r)+12)
if ak<a6{R=a6
goto m
}
if 1073741824<=uint32(ak){goto ay
}
H=r
a8=ak
az:if a8&1073741824!=0{r=H
goto aw
}
goto ax
ay:eg=int64(*_u32(a,uint32(r)+8))
cu=Fn13327(m,28089768,eg)
a=m.M
cv= *_i32(a,uint32(cu))
a7= *_i32(a,uint32(cv))
cw= *_i32(a,uint32(a7)+12)
H=a7
a8=cw
goto az
X:cC= *_i32(a,uint32(bc)+120)
S=cC
be=bd<<5
aA:cD=int32(*_u8(a,uint32(S+8)))
if cD!=0{goto aB
}
aC:bg=32
bh=be-bg
if bh!=0{S=S+bg
be=bh
goto aA
}
goto Y
aB:bf= *_i32(a,uint32(S))
cE= *_i32(a,uint32(bf))
if cE==e-u{bi=bf
goto Z
}
goto aC
ab:I=Fn11437(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i64(a,uint32(I))=111669149697
ei= *_i64(a,uint32(d))
cL= *_i32(a,uint32(d)+8)
*_i32(a,uint32(I)+24)=0
*_i32(a,uint32(I)+16)=cL
*_i64(a,uint32(I)+8)=ei
*_i32(a,uint32(d)+8)=778
*_i32(a,uint32(d))=I
goto ac
n: *_i32(a,uint32(k)+8)=ar
goto d
A:if uint32(J)<=uint32(T){goto aD
}
if bj!=0{goto aE
}
cR= *_i32(a,uint32(c)+16)
bo=cR+T<<5
K= *_i32(a,uint32(bo)+24)
if K!=0{goto aF
}
ej= *_i64(a,uint32(bo)+16)
*_i64(a,uint32(k))=ej
aG:ar=4
goto n
ae:cP= *_i32(a,uint32(c)+16)
ap=w
aq=cP+w<<5+8
aH:cQ=int32(*_u8(a,uint32(aq)))
if cQ!=0{T=ap
goto A
}
bm=1
bn=ap+bm
if J!=bn{ap=bn
aq=aq+32
goto aH
}
ar=bm
goto n
aI:cN= *_i32(a,uint32(c)+16)
an=w
ao=cN+w<<4+8
aJ:cO=int32(*_u8(a,uint32(ao)))
if cO!=0{T=an
goto A
}
bk=1
bl=an+bk
if J!=bl{an=bl
ao=ao+16
goto aJ
}
ar=bk
goto n
ad:if uint32(w)<uint32(J){goto aI
}
*_i32(a,uint32(k)+8)=1
goto d
aD: *_i32(a,uint32(k)+8)=1
goto d
aE: *_i64(a,uint32(k))=base.I64_extend_i32_u(T)
goto aG
aF: *_i32(a,uint32(k))=K
cS=int32(*_u8(a,uint32(K)+4))
if cS&64==0{cT= *_i32(a,uint32(K))
*_i32(a,uint32(K))=cT+1
*_i32(a,uint32(k)+8)=262
goto d
}
*_i32(a,uint32(k)+8)=6
goto d
r:if uint32(h)<=uint32(l){goto e
}
bt=h-1
if bq!=0{goto aK
}
if l==bt{y=h
goto g
}
c0= *_i32(a,uint32(c)+16)
ay=c0+l<<5+40
az=l+1
aL:c2=int32(*_u8(a,uint32(ay)))
if c2==0{goto aM
}
y=az
g: *_i32(a,uint32(bp))=y
goto e
af:if uint32(h)<=uint32(x){goto e
}
cV= *_i32(a,uint32(c)+16)
as=x
at=cV+x<<4+8
aN:cW=int32(*_u8(a,uint32(at)))
if cW!=0{l=as
goto r
}
br=as+1
if h!=br{as=br
at=at+16
goto aN
}
goto e
aO:aw=cZ+l<<4+24
ax=l+1
aP:c1=int32(*_u8(a,uint32(aw)))
if c1==0{goto aQ
}
y=ax
goto g
aK:if l==bt{y=h
goto g
}
cZ= *_i32(a,uint32(c)+16)
goto aO
aQ:bu=ax+1
if bu!=h{aw=aw+16
ax=bu
goto aP
}
y=h
goto g
aM:bv=az+1
if bv!=h{ay=ay+32
az=bv
goto aL
}
y=h
goto g
B:du=int32(*_u8(a,uint32(b)+121))
if du==0{goto C
}
bB= *_i32(a,uint32(b)+112)
dv= *_i32(a,uint32(bB))
bC=dv-1
*_i32(a,uint32(bB))=bC
if bC!=0{goto C
}
dw= *_i32(a,uint32(b)+112)
Fn11415(m,dw)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
C:if U== -1{goto aR
}
dy=int32(*_u8(a,uint32(l1)+8))
switch dy-7{case 0:goto aS
case 1:goto aT
default:}
Fn13878(m,8520608,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
P= -1
goto i
s: *_i32(a,uint32(b)+96)=aA
dp= *_i32(a,uint32(d)+4)
dq= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+104)=dq
*_i32(a,uint32(b)+100)=dp
dr=Fn12021(m,b+24,l0+48)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn13803(m,b+80)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
U=dr
goto B
ah:c9= *_i32(a,uint32(d))
z=c9+8
goto ai
aj:n=A
goto t
ak:bx= *_i32(a,uint32(b)+8)
dg= *_i32(a,uint32(bx))
by=1
*_i32(a,uint32(bx))=dg+by
dh= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=dh|32
di=Fn8581(m,l0,z,l2,by)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bz= *_i32(a,uint32(b)+8)
dk=int32(*_u8(a,uint32(bz)+16))
if dk!=7{goto D
}
dl= *_i32(a,uint32(bz)+8)
if n!=dl{goto D
}
dm= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=dm& -33
D:Fn13803(m,b+8)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
U=di
goto B
aR:P= -1
goto i
aT:bD= *_i32(a,uint32(l1))
dC= *_i32(a,uint32(bD)+20)
dD= *_i32(a,uint32(dC)+56)
g=m.T0[dD].(func(*base.Module,int32)int32)(m,bD)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
bE= *(*int32)(unsafe.Add(a,_consts[11]))
o=bE+f*12
L= *_i32(a,uint32(o))
if g!=L{goto aU
}
aV:dR= *_i32(a,uint32(o)+4)
bO=dR
aW: *_i32(a,uint32(b)+76)=bO
W=U
aO=g
goto l
aS:dz=Fn13278(m,f,l1)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
*_i32(a,uint32(b)+76)=dz
dB= *_i32(a,uint32(l1))
W=U
aO=dB
goto l
aU:bF= *_i32(a,uint32(o)+8)
if f!=bF{goto aX
}
V=L
aY:if 4294967293<uint32(V-1){goto E
}
bK=int32(*_u8(a,uint32(V)+10))
if bK==255{goto E
}
dK=bK-1
*_u8(a,uint32(V)+10)=uint8(dK)
E:bL=int32(*_u8(a,uint32(g)+10))
if bL!=255{goto aZ
}
a0: *_i32(a,uint32(o))=g
N= *_i32(a,uint32(g)+20)
p= *_i32(a,uint32(g)+32)
dM=int32(*_u8(a,uint32(g)+8))
if dM&4!=0{goto a1
}
if uint32(N)<=uint32(p){O=p
goto j
}
dP= *_i32(a,uint32(g)+16)
aE=p
aF=dP+p<<5+8
a2:dQ=int32(*_u8(a,uint32(aF)))
if dQ!=0{O=aE
goto j
}
bN=aE+1
if N!=bN{aE=bN
aF=aF+32
goto a2
}
a3:O=N
j: *_i32(a,uint32(o)+4)=O
goto aV
aX:bG=bF
a4:aB=bE+bG*12
dF= *_i32(a,uint32(aB))
if g==dF{goto a5
}
bJ= *_i32(a,uint32(aB)+8)
if bJ!=f{bG=bJ
goto a4
}
Fn13277(m,f)
a=m.M
dJ= *_i32(a,uint32(o))
V=dJ
goto aY
a5:if 4294967293<uint32(L-1){goto F
}
bH=int32(*_u8(a,uint32(L)+10))
if bH==255{goto F
}
dG=bH-1
*_u8(a,uint32(L)+10)=uint8(dG)
F:bI=int32(*_u8(a,uint32(g)+10))
if bI!=255{goto a6
}
a7:ek= *_i64(a,uint32(aB))
*_i64(a,uint32(o))=ek
Fn13277(m,f)
a=m.M
dI= *_i32(a,uint32(o)+4)
bO=dI
goto aW
a6:dH=bI+1
*_u8(a,uint32(g)+10)=uint8(dH)
goto a7
aZ:dL=bL+1
*_u8(a,uint32(g)+10)=uint8(dL)
goto a0
a1:if uint32(N)<=uint32(p){O=p
goto j
}
dN= *_i32(a,uint32(g)+16)
aC=p
aD=dN+p<<4+8
a8:dO=int32(*_u8(a,uint32(aD)))
if dO!=0{O=aC
goto j
}
bM=aC+1
if N!=bM{aC=bM
aD=aD+16
goto a8
}
goto a3
x:if uint32(i)<=uint32(q){goto f
}
bT=i-1
if bQ!=0{goto a9
}
if q==bT{C=i
goto h
}
dZ= *_i32(a,uint32(c)+16)
aM=dZ+q<<5+40
aN=q+1
ba:d1=int32(*_u8(a,uint32(aM)))
if d1==0{goto bb
}
C=aN
h: *_i32(a,uint32(bP))=C
goto f
au:if uint32(i)<=uint32(B){goto f
}
dU= *_i32(a,uint32(c)+16)
aG=B
aH=dU+B<<4+8
bc:dV=int32(*_u8(a,uint32(aH)))
if dV!=0{q=aG
goto x
}
bR=aG+1
if i!=bR{aG=bR
aH=aH+16
goto bc
}
goto f
bd:aK=dY+q<<4+24
aL=q+1
be:d0=int32(*_u8(a,uint32(aK)))
if d0==0{goto bf
}
C=aL
goto h
a9:if q==bT{C=i
goto h
}
dY= *_i32(a,uint32(c)+16)
goto bd
bf:bU=aL+1
if bU!=i{aK=aK+16
aL=bU
goto be
}
C=i
goto h
bb:bV=aN+1
if bV!=i{aM=aM+32
aN=bV
goto ba
}
C=i
goto h
al:Fn13277(m,f)
a=m.M
goto am
an:aR=0
if f==aR{aU=aR
goto G
}
d7= *(*int32)(unsafe.Add(a,_consts[11]))
bX=12
aS=f
aT=d7+f*bX-bX
bg:d8= *_i32(a,uint32(aT))
if d8!=0{goto bh
}
bY=aS-1
if bY!=0{aS=bY
aT=aT-12
goto bg
}
aU=aR
G: *(*int32)(unsafe.Add(a,_consts[12]))=aU
goto ao
bh:aU=aS
goto G
}
func Fn9263(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,E,az,Q,aA,aB,j,R,S,aC,aD,k,aE,aF,v,aG int32
var T,U,F,aH,aI,V,W,b,G,aJ,aK,aL,X,Y,aM,aN int32
var c,f,w,l,Z,aa,aO,ab,ac,ad,ae,aP,aQ,x,aR,aS int32
var n,o,p,af,y,H,ag,ah,ai,e,aT,q,r,aU,aV,aj int32
var aW,aX,ak,al,aY,am,an,g,d,h,I,J,s,z,aZ,a0 int32
var ao,a1,a2,ap,K,a3,L,a4,N,a5,aq,t,A,u,a6,a7 int32
var ar,a8,as,a9,ba int32
var B,at,O,bb,au,bc,bd,P,C,av,aw,D,ax,ay int64
i=m.G0
E= *_i32(a,uint32(l1)+24)
switch E{case 0:goto i
case 1:goto j
default:}
k:F=E<<4
if uint32(F)<32769{V=F
goto g
}
aH=Fn11462(m,F)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b=aH
G=1
l:aJ= *_i32(a,uint32(l0)+4)
aK=int32(*_u8(a,uint32(l1)+4))
if aK&64==0{goto m
}
n:X=aJ&512
Y= *_i32(a,uint32(l1)+20)
if Y==0{goto o
}
aM= *_i32(a,uint32(l1)+8)
aN= *_i32(a,uint32(l1)+16)
c=b
f=aN
w=0
l=X
Z=Y
p:aa=int32(*_u8(a,uint32(f)+8))
if aa!=6{goto q
}
aO= *_i32(a,uint32(f))
au=0
x=aO
r: *_i32(a,uint32(c))=x
*_i64(a,uint32(c)+8)=au
aR= *_i32(a,uint32(x)+16)
aS= *_i32(a,uint32(x)+4)
n=c+16
o=aR+w
p=l&aS&512
e:af=Z-1
if af!=0{c=n
f=f+(32-aM<<2&16)
w=o
l=p
Z=af
goto p
}
y=n
H=o
ag=p
s:ah=E-1
ai= *_i32(a,uint32(l0)+16)
e=Fn11476(m,ah,ai,(H+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if e==0{goto t
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=1
*_i32(a,uint32(e)+4)=ag|22
ak=ah*ai+H
*_i32(a,uint32(e)+16)=ak
al=ak+e
aY=0
*_u8(a,uint32(al)+20)=uint8(aY)
am=20
an=l0+am
g=y
d=al+am
f:h=g-16
I= *_i32(a,uint32(h))
if I!=0{goto u
}
a2=int32(*_u8(a,uint32(d)))
P= *_i64(a,uint32(g-8))
if 0<=P{goto v
}
D=0-P
L=d-1
w:ax=10
ay=base.I64_div_u_s(D,ax)
a4=base.I32_wrap_i64(D-ay*ax)|48
*_u8(a,uint32(L))=uint8(a4)
N=L-1
if 9<uint64(D){D=ay
L=N
goto w
}
a5=45
*_u8(a,uint32(N))=uint8(a5)
aq=N
x: *_u8(a,uint32(d))=uint8(a2)
t=aq
b:if h!=b{goto y
}
if G!=0{goto z
}
A:ar= *_i32(a,uint32(l1)+4)
if ar&64!=0{goto c
}
a8= *_i32(a,uint32(l1))
as=a8-1
*_i32(a,uint32(l1))=as
if as==0{goto B
}
if ar&-1008!=0{goto c
}
Fn13207(m,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=e
C:m.G0=i
return
g:W=i-(V+15)&-16
m.G0=W
b=W
G=0
goto l
j:Q= *_i32(a,uint32(l1)+20)
if Q==0{V=16
goto g
}
aA= *_i32(a,uint32(l1)+8)
aB= *_i32(a,uint32(l1)+16)
j=aB
R=Q
D:S=int32(*_u8(a,uint32(j+8)))
if S!=6{goto E
}
k= *_i32(a,uint32(j))
aE=int32(*_u8(a,uint32(k)+4))
if aE&64!=0{v=k
goto h
}
aF= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aF+1
v=k
h: *_i32(a,uint32(l2))=v
aG= *_i32(a,uint32(v)+4)
if aG&64!=0{goto F
}
T=262
G: *_i32(a,uint32(l2)+8)=T
m.G0=i
return
i: *_i32(a,uint32(l2)+8)=6
az= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(l2))=az
m.G0=i
return
H:U=R-1
if U!=0{j=j+(32-aA<<2&16)
R=U
goto D
}
goto k
E:if S==0{goto H
}
aC=Fn13655(m,j)
a=m.M
aD=m.ExcPending
if aD==0{v=aC
goto h
}
a:return
F:T=6
goto G
m:aL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aL+1
goto n
o:y=b
H=0
ag=X
goto s
I:aP=Fn13655(m,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
au=1
x=aP
goto r
J:B= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=B
*_i32(a,uint32(c))=0
ab=c+16
at=0
ac=w+base.B2i32(B<=at)
if B==at{n=ab
o=ac
p=l
goto e
}
ad=ac
O=B
K:ae=ad+1
bb=base.I64_div_s(O,int64(10))
if 19<=uint64(O+9){ad=ae
O=bb
goto K
}
n=ab
o=ae
p=l
goto e
q:switch aa{case 0:n=c
o=w
p=l
goto e
default:goto I
case 4:goto J
}
t:if uint32(b)<uint32(y){goto L
}
M:if G==0{goto C
}
Fn11415(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
m.G0=i
return
L:q=y-16
N:r= *_i32(a,uint32(q))
if r==0{goto d
}
bc= *_i64(a,uint32(q+8))
if bc==0{goto d
}
aU=int32(*_u8(a,uint32(r)+4))
if aU&64!=0{goto d
}
aV= *_i32(a,uint32(r))
aj=aV-1
*_i32(a,uint32(r))=aj
if aj!=0{goto d
}
Fn11415(m,r)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d:if uint32(b)<uint32(q){q=q-16
goto N
}
goto M
u:J= *_i32(a,uint32(I)+16)
s=d-J
if J!=0{goto O
}
P:bd= *_i64(a,uint32(g-8))
if bd==0{t=s
goto b
}
z= *_i32(a,uint32(h))
aZ=int32(*_u8(a,uint32(z)+4))
if aZ&64!=0{t=s
goto b
}
a0= *_i32(a,uint32(z))
ao=a0-1
*_i32(a,uint32(z))=ao
if ao!=0{t=s
goto b
}
Fn11415(m,z)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
t=s
goto b
O:base.MemoryCopy(m,s,I+20,J)
goto P
v:C=P
ap=d
Q:K=ap-1
av=10
aw=base.I64_div_u_s(C,av)
a3=base.I32_wrap_i64(C-aw*av)|48
*_u8(a,uint32(K))=uint8(a3)
if 9<uint64(C){C=aw
ap=K
goto Q
}
aq=K
goto x
y:A= *_i32(a,uint32(l0)+16)
u=t-A
if A==1{goto R
}
if A==0{g=h
d=u
goto f
}
base.MemoryCopy(m,u,an,A)
g=h
d=u
goto f
R:a6=int32(*_u8(a,uint32(an)))
*_u8(a,uint32(u))=uint8(a6)
g=h
d=u
goto f
z:Fn11415(m,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto A
B:Fn13802(m,l1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto c
goto c
}
func Fn9490(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,ab,b,x,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,e,ap,aq,ar,y,as,at,au,d,f,av,aw,ax,p,ay int32
var az,k,aA,z,A,B,C,aB,aC,u,D,aD,g,l,q,aE int32
var E,aF,aG,F,aH,r,aI,aJ,G,aK,j,aL,aM,aN,aO,aP int32
var H,I,aQ,J,K,aR,aS,aT,L,c,aU,N,aV,h,v,aW int32
var O,P,aX,aY,aZ,i,n,a0,a1,Q,a2,R,o,S,a3,a4 int32
var t,T,a5,a6,U,a7,V,W,X,Y,Z,a8,a9,ba,bb,aa int32
var s,bc,bd,be int32
var bf,bg,bh,bi int64
var bj float64
_,_=a3,a5
w=0
ab=m.G0
b=ab-144
m.G0=b
*_i32(a,uint32(b)+132)=w
x=1
*_u8(a,uint32(b)+119)=uint8(x)
*_u8(a,uint32(b)+118)=uint8(x)
ac= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+88))=b+132
*_i32(a,uint32(b+84))=b+118
*_i32(a,uint32(b+80))=b+119
ad= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+68)=ad
*_i32(a,uint32(b)+76)=b+140
*_i32(a,uint32(b)+72)=b+120
*_i32(a,uint32(b)+64)=b+136
ae=Fn11538(m,ac,8391905,b- -64)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{goto c
}
ag= *_i32(a,uint32(b)+136)
ah= *_i32(a,uint32(ag))
ai=int32(*_u8(a,uint32(b)+119))
if ai==1{goto j
}
j= *_i32(a,uint32(b)+140)
aL=int32(*_u8(a,uint32(j)+8))
switch aL-2{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
default:}
H=int32(*_u8(a,uint32(j)+8))
if H==10{goto p
}
J=j
K=H
q:switch K&255-2{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8,9,13,15:goto z
case 10:goto A
case 11:goto B
case 12:goto C
case 14:goto D
case 16:goto E
case 17:goto F
default:L=8793884
}
G:c=L
b: *_i32(a,uint32(b)+16)=c
Fn11510(m,3,8755486,b+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c:m.G0=b+144
return
a:return
d:bg= *_i64(a,uint32(b)+120)
*_i64(a,uint32(i))=bg
a0= *_i32(a,uint32(ah-8))
a1=int32(*_u8(a,uint32(b)+118))
if a1!=0{goto H
}
Q=2048
I:a2=m.G0
R=128
o=a2-R
m.G0=o
base.MemoryFill(m,o,int32(0),R)
S=0
a3=Fn14127(m,S,o,S)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
t=m.Gophper.Msg_send(m,a0,i,n,Q)
a=m.M
if t!=0{goto J
}
U=t
K:m.G0=o+128
Fn11415(m,i)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if U== -1{goto L
}
*_i32(a,uint32(l1)+8)=3
goto c
j: *_i64(a,uint32(b)+104)=0
aj=Fn9457(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+100)=aj
al= *_i32(a,uint32(b)+140)
Fn9452(m,b+104,al,b+100)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+100)
Fn9459(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e= *_i32(a,uint32(b)+104)
ap= *(*int32)(unsafe.Add(a,_consts[0]))
if ap!=0{goto M
}
if e!=0{goto N
}
aD= *(*int32)(unsafe.Add(a,_consts[13]))
g=aD
f:l= *_i32(a,uint32(g)+16)
q=Fn11465(m,l,1,16)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
E=l+1
if E!=0{goto O
}
P:aF=int32(*_u8(a,uint32(g)+4))
if aF&64!=0{goto g
}
aG= *_i32(a,uint32(g))
F=aG-1
*_i32(a,uint32(g))=F
if F!=0{goto g
}
Fn11415(m,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g:r= *_i32(a,uint32(b)+104)
if r==0{i=q
n=l
goto d
}
aI=int32(*_u8(a,uint32(r)+4))
if aI&64!=0{i=q
n=l
goto d
}
aJ= *_i32(a,uint32(r))
G=aJ-1
*_i32(a,uint32(r))=G
if G!=0{i=q
n=l
goto d
}
Fn11415(m,r)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
i=q
n=l
goto d
M:if e==0{goto c
}
aq=int32(*_u8(a,uint32(e)+4))
if aq&64!=0{goto c
}
ar= *_i32(a,uint32(e))
y=ar-1
*_i32(a,uint32(e))=y
if y!=0{goto c
}
Fn11415(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
N:at= *_i32(a,uint32(e)+16)
au=0
*_u8(a,uint32(e+at)+20)=uint8(au)
d= *_i32(a,uint32(b)+104)
if d!=0{goto Q
}
D=w
R: *_i32(a,uint32(b)+104)=0
g=D
goto f
Q:f= *_i32(a,uint32(d)+16)
av= *_i32(a,uint32(b)+108)
if uint32(av)<=uint32(f){goto S
}
aw=int32(*_u8(a,uint32(d)+4))
if aw&64!=0{goto h
}
ax= *_i32(a,uint32(d))
if ax!=1{goto h
}
p=Fn11467(m,d,1,f,24)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i64(a,uint32(p)+8)=0
*_i32(a,uint32(p)+16)=f
az= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=az& -513
u=p
i: *_i32(a,uint32(b)+108)=f
D=u
goto R
S: *_i32(a,uint32(b)+104)=0
g=d
goto f
h:k=Fn11462(m,(f+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(k)+16)=f
*_i64(a,uint32(k))=94489280513
*_i64(a,uint32(k)+8)=0
z= *_i32(a,uint32(d)+16)
if uint32(f)<uint32(z){goto T
}
A=z
U:B=A+1
if B!=0{goto V
}
W:aB=int32(*_u8(a,uint32(d)+4))
if aB&64!=0{u=k
goto i
}
aC= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aC-1
u=k
goto i
T:A=f
goto U
V:C=20
base.MemoryCopy(m,k+C,d+C,B)
goto W
O:base.MemoryCopy(m,q+8,g+20,E)
goto P
e:v=Fn11465(m,h,1,16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
O= *_i32(a,uint32(b)+104)
P=h+1
if P!=0{goto X
}
Y:aX= *_i32(a,uint32(b)+140)
aY=int32(*_u8(a,uint32(aX)+8))
if aY&254!=4{i=v
n=h
goto d
}
Fn11415(m,O)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
i=v
n=h
goto d
o:N= *_i32(a,uint32(j))
*_i32(a,uint32(b)+104)=N+20
aV= *_i32(a,uint32(N)+16)
h=aV
goto e
n:bj= *_f64(a,uint32(j))
*_f64(a,uint32(b)+48)=bj
aO=Fn13850(m,b+104,0,9286864,b+48)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
h=aO
goto e
l: *_i32(a,uint32(b)+104)=9426750
h=1
goto e
k: *_i32(a,uint32(b)+104)=9436744
h=1
goto e
m:bf= *_i64(a,uint32(j))
*_i64(a,uint32(b)+32)=bf
aM=Fn13850(m,b+104,0,9012999,b+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
h=aM
goto e
E:L=8787396
goto G
s:c=8879606
goto b
r:c=8905609
goto b
z:base.Wasm_trap_unreachable()
for{}
F:c=8524527
goto b
D:c=9023364
goto b
C:c=9017202
goto b
w:c=8423666
goto b
B:c=8952703
goto b
A:c=8952984
goto b
y:c=8987399
goto b
v:c=8850815
goto b
u:c=8524692
goto b
t:c=8482294
goto b
x:aR= *_i32(a,uint32(J))
aS= *_i32(a,uint32(aR)+16)
aT= *_i32(a,uint32(aS)+4)
c=aT+20
goto b
p:I= *_i32(a,uint32(j))
aQ=int32(*_u8(a,uint32(I)+16))
J=I+8
K=aQ
goto q
X:base.MemoryCopy(m,v+8,O,P)
goto Y
H:Q=0
goto I
J:if t==27{goto Z
}
aa: *(*int32)(unsafe.Add(a,_consts[15]))=t
U= -1
goto K
Z:base.MemoryFill(m,o,int32(0),int32(128))
T=0
a5=Fn14127(m,T,o,T)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto aa
L:V= *(*int32)(unsafe.Add(a,_consts[15]))
W= *(*int32)(unsafe.Add(a,_consts[16]))
if W==0{goto ab
}
Y=W
ac:if uint32(V)<=76{goto ad
}
Z=0
ae:a8=int32(*_u16(a,uint32(Z<<1)+uint32(_consts[17])))
a9= *_i32(a,uint32(Y)+20)
ba=Fn37851(m,a8+26781896,a9)
a=m.M
*_i32(a,uint32(b))=ba
Fn10898(m,0,2,8629465,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
aa= *_i32(a,uint32(b)+132)
if aa!=0{goto af
}
ag: *_i32(a,uint32(l1)+8)=2
goto c
ab:X=28255024
*(*int32)(unsafe.Add(a,_consts[16]))=X
Y=X
goto ac
ad:Z=V
goto ae
af:s= *_i32(a,uint32(aa))
bc= *_i32(a,uint32(s)+24)
if bc!=0{goto ah
}
Fn13804(m,s+8)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(s)+16)=4
bi=int64(*(*int32)(unsafe.Add(a,_consts[15])))
*_i64(a,uint32(s)+8)=bi
goto ag
ah:bh=int64(*(*int32)(unsafe.Add(a,_consts[15])))
Fn11616(m,s,bh)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn10111(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cP,c,aj,ak,a5,a6,cQ,z,cR,cS,g,h,cT,cU,a7,cV int32
var a8,l,cW,al,a9,cX,cY,ba,cZ,bb,n,c0,am,bc,an,c1 int32
var c2,bd,o,c3,ao,be,bf,c4,ap,A,c5,B,O,c6,bg,c7 int32
var aq,bh,c8,ar,bi,c9,C,D,da,bj,db,d,bk,dc,dd,de int32
var p,bl,df,dg,dh,E,di,bm,bn,as,q,at,F,bo,au,bp int32
var bq,P,Q,br,bs,dj,R,G,av,bt,bu,bv,dk,bw,bx,by int32
var bz,bA,aw,bB,bC,bD,bE,dl,bF,ax,bG,r,dm,bH,S,ay int32
var bI,az,dn,bJ,bK,bL,do,dp,dq,dr,ds,dt,aA,T,bM,aB int32
var du,bN,aC,H,bO,dv,dw,dx,bP,dy,dz,dA,bQ,aD,e,bR int32
var dB,dC,bS,aE,U,dD,bT,V,bU,W,bV,aF,dE,dF,bW,bX int32
var dG,dH,aG,dI,aH,bY,dJ,dK,bZ,dL,b0,dM,b,I,aI,b1 int32
var dN,b2,b3,dO,dP,dQ,dR,dS,dT,dU,b4,s,b5,X,t,Y int32
var b6,Z,dV,aa,dW,dX,aJ,dY,aK,b7,b8,b9,ca,dZ,cb,aL int32
var cc,cd,ce,cf,u,aM,d0,d1,d2,cg,ab,ch,ci,i,d3,ac int32
var d4,d5,d6,cj,ad,ae,af,d7,d8,d9,aN,ck,ea,aO,aP,J int32
var cl,v,aQ,aR,eb,ec,cm,ag,ed,cn,co,aS,aT,ee,ef,eg int32
var eh,ei,ej,ek,cp,aU,el,cq,em,aV,en,eo,f,ep,cr,eq int32
var cs,er,j,k,es,et,ct,eu,cu,w,ev,aW,cv,ew,ex,cw int32
var ey,cx,x,ez,aX,cy,aY,eA,eB,cz,y,eC,aZ,cA,cB,eD int32
var a0,K,eE,L,ah,eF,cC,eG,a1,cD,eH,a2,cE,cF,cG,eI int32
var a3,a4,eJ,cH,N,ai,eK,cI,eL,cJ,cK int32
var cL,cM,cN,cO int64
_=en
cP=m.G0
c=cP-192
m.G0=c
aj= *_i32(a,uint32(l2)+20)
if aj==0{goto A
}
c9= *_i32(a,uint32(aj)+8)
C= *_i32(a,uint32(aj))
D=Fn11462(m,(C+28)&-8)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i32(a,uint32(D)+16)=C
*_i64(a,uint32(D)+8)=0
*_i64(a,uint32(D))=94489280513
bj=D+20
if C!=0{goto B
}
C:db=0
*_u8(a,uint32(C+bj))=uint8(db)
d=D
k:bk= *_i32(a,uint32(l2)+4)
if bk!=0{goto D
}
p=0
E:bl= *_i32(a,uint32(l2)+16)
if bl!=0{goto F
}
E=999999
G:di=0
*(*uint8)(unsafe.Add(a,_consts[18]))=uint8(di)
bm=9439239
bn=int32(*_u8(a,uint32(d+20)))
if bn==0{goto H
}
as=d+21
q=bm
at=6
F=bn
I:bo=int32(*_u8(a,uint32(q)))
if F!=bo{P=q
Q=F
goto d
}
if bo==0{P=q
Q=F
goto d
}
if at==0{P=q
Q=F
goto d
}
au=1
bp=q+au
bq=int32(*_u8(a,uint32(as)))
if bq!=0{as=as+au
q=bp
at=at-au
F=bq
goto I
}
P=bp
Q=0
d:br=P
bs=Q
J:dj=int32(*_u8(a,uint32(br)))
if bs-dj==0{goto K
}
dM=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(dM)
*_i64(a,uint32(b)+8)=4294967296
*_i64(a,uint32(b))=0
I=0
base.MemoryFill(m,c+48,I,int32(144))
aI= *_i32(a,uint32(b)+4)
if aI==I{goto e
}
b1= *_i32(a,uint32(b))
if b1==0{goto e
}
if uint32(aI-1)<uint32(I+b1){goto e
}
l:dR= *_i32(a,uint32(b)+8)
dS= *_i32(a,uint32(b))
dT=0
*_u8(a,uint32(dR+dS+I))=uint8(dT)
dU= *_i32(a,uint32(b))
*_i32(a,uint32(b))=dU+I
b4=d+20
s=Fn37993(m,b4)
a=m.M
b5=Fn37997(m,s)
a=m.M
if b5!=0{goto L
}
ce=s
M:cf=0
*_u8(a,uint32(ce))=uint8(cf)
u=Fn38006(m,s,9439286)
a=m.M
if u==cf{ab=b4
goto f
}
aM=u+7
d0=int32(*_u8(a,uint32(u)+7))
if d0!=47{ab=aM
goto f
}
d1=int32(*_u8(a,uint32(u)+8))
if d1==0{ab=aM
goto f
}
d2=int32(*_u8(a,uint32(u)+9))
if d2==58{goto N
}
cg=aM
O:ab=cg
f:ch=Fn37993(m,ab)
a=m.M
Fn38023(m,s)
a=m.M
ci=0
i=Fn11241(m,ch,9137603,9,ci,ci)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn38023(m,ch)
a=m.M
if i==0{goto P
}
ac=0
d4=Fn11219(m,i,c+48)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4!=0{aV=ac
goto m
}
d6= *_i32(a,uint32(c)+72)
if d6&61440==16384{aV=ac
goto m
}
cj=0
if cj<p{goto Q
}
ad=cj
R:if p<=0{aO=ac
aP=ad
goto n
}
ae=ad
af=ac
S:d7=Fn11213(m,i)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if d7!=0{goto T
}
if af!=0{goto U
}
V:aN=0
ck=Fn11221(m,i,aN,1024,aN)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if 1<ae{ae=ae-1
af=ck
goto S
}
aO=ck
aP=aN
n:J=aO
cl=aP
W:if J!=0{goto X
}
Y:cp=0
aU=Fn11221(m,i,cp,1024,cp)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
cq=cl+1
if cq<E-ad+1{J=aU
cl=cq
goto W
}
if aU==0{goto o
}
Fn11415(m,aU)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
o:aV=b
m:en=Fn11207(m,i,3)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
f=aV
g:ep=1
*(*uint8)(unsafe.Add(a,_consts[18]))=uint8(ep)
cr= *_i32(a,uint32(d)+4)
if cr&64!=0{goto h
}
eq= *_i32(a,uint32(d))
cs=eq-1
*_i32(a,uint32(d))=cs
if cs!=0{goto h
}
if cr&128!=0{goto Z
}
Fn11415(m,d)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
h:if f==0{goto aa
}
cF= *_i32(a,uint32(l0))
cG= *_i32(a,uint32(f)+8)
eI=Fn37997(m,cG)
a=m.M
a3=eI+1
a4=Fn38022(m,a3)
a=m.M
if a4==0{goto p
}
if a3==0{goto p
}
base.MemoryCopy(m,a4,cG,a3)
p:eJ= *_i32(a,uint32(f))
cH=1
N=Fn38022(m,16)
a=m.M
*_i32(a,uint32(N)+8)=cH
*_i32(a,uint32(N)+4)=cH
ai= *_i32(a,uint32(cF)+4)
if ai!=0{goto ab
}
ac: *_i32(a,uint32(N)+12)=eJ
*_i32(a,uint32(N))=a4
*_i32(a,uint32(cF)+4)=N
eL= *_i32(a,uint32(f)+12)
cJ=eL-1
*_i32(a,uint32(f)+12)=cJ
if cJ==0{goto ad
}
i:m.G0=c+192
return
A:ak= *(*int32)(unsafe.Add(a,_consts[19]))
a5= *_i32(a,uint32(ak)+4)
if a5==0{goto q
}
a6= *_i32(a,uint32(ak)+12)
if a6==0{goto q
}
cQ= *_i32(a,uint32(ak)+8)
z= *_i32(a,uint32(a6+cQ*(a5-1))+72)
cR=int32(*_u8(a,uint32(z)+4))
if cR&64!=0{d=z
goto k
}
cS= *_i32(a,uint32(z))
*_i32(a,uint32(z))=cS+1
d=z
goto k
q:g=Fn38022(m,24)
a=m.M
cL=0
*_i64(a,uint32(g)+4)=cL
*_i32(a,uint32(g))=8649546
*_i64(a,uint32(g)+12)=cL
*_i32(a,uint32(g)+20)=0
h=Fn38022(m,24)
a=m.M
cM=0
*_i64(a,uint32(h)+4)=cM
*_i32(a,uint32(h))=8965495
*_i64(a,uint32(h)+12)=cM
*_i32(a,uint32(h)+20)=0
cT= *_i32(a,uint32(l0))
cU= *(*int32)(unsafe.Add(a,_consts[20]))
a7= *_i32(a,uint32(cU<<2)+uint32(_consts[21]))
cV=Fn37997(m,a7)
a=m.M
a8=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=6
*_i32(a,uint32(l))=8530283
cW=Fn9952(m,a7,cV)
a=m.M
*_i32(a,uint32(l)+16)=a8
*_i32(a,uint32(l)+12)=a8
*_i32(a,uint32(l)+8)=cW
al=cT+8
ae:a9= *_i32(a,uint32(al))
if a9!=0{al=a9+12
goto ae
}
*_i32(a,uint32(al))=l
cX= *_i32(a,uint32(l0))
cY= *(*int32)(unsafe.Add(a,_consts[22]))
ba= *_i32(a,uint32(cY<<2)+uint32(_consts[23]))
cZ=Fn37997(m,ba)
a=m.M
bb=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=6
*_i32(a,uint32(n))=8711517
c0=Fn9952(m,ba,cZ)
a=m.M
*_i32(a,uint32(n)+16)=bb
*_i32(a,uint32(n)+12)=bb
*_i32(a,uint32(n)+8)=c0
am=cX+8
af:bc= *_i32(a,uint32(am))
if bc!=0{am=bc+12
goto af
}
*_i32(a,uint32(am))=n
*_i32(a,uint32(c))=301
an=Fn9949(m,8447544,c)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn37997(m,an)
a=m.M
bd=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=4
*_i32(a,uint32(o))=8984818
c3=Fn9952(m,an,c2)
a=m.M
*_i32(a,uint32(o)+16)=bd
*_i32(a,uint32(o)+12)=bd
*_i32(a,uint32(o)+8)=c3
Fn38023(m,an)
a=m.M
ao=g+8
ag:be= *_i32(a,uint32(ao))
if be!=0{ao=be+12
goto ag
}
*_i32(a,uint32(ao))=o
bf=9018704
c4=Fn37997(m,bf)
a=m.M
ap=c4+1
A=Fn38022(m,ap)
a=m.M
if A==0{goto r
}
if ap==0{goto r
}
base.MemoryCopy(m,A,bf,ap)
r:c5=Fn37997(m,A)
a=m.M
B=Fn38022(m,16)
a=m.M
*_i64(a,uint32(B)+4)=1
O= *_i32(a,uint32(h)+4)
if O!=0{goto ah
}
ai: *_i32(a,uint32(B)+12)=c5
*_i32(a,uint32(B))=A
*_i32(a,uint32(h)+4)=B
c7=Fn38006(m,A,9357596)
a=m.M
if c7!=0{goto aj
}
ak:aq=g+12
al:bh= *_i32(a,uint32(aq))
if bh!=0{aq=bh+16
goto al
}
*_i32(a,uint32(aq))=h
c8= *_i32(a,uint32(l0))
ar=c8+12
am:bi= *_i32(a,uint32(ar))
if bi!=0{ar=bi+16
goto am
}
*_i32(a,uint32(ar))=g
goto i
a:return
ah:c6= *_i32(a,uint32(O)+4)
if c6==0{goto s
}
bg= *_i32(a,uint32(O))
if bg==0{goto s
}
Fn38023(m,bg)
a=m.M
s:Fn38023(m,O)
a=m.M
goto ai
aj: *_i32(a,uint32(B)+8)=1
goto ak
B:base.MemoryCopy(m,bj,c9,C)
goto C
D:dc= *_i32(a,uint32(bk)+8)
dd=Fn37981(m,dc,0,10)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
p=dd
goto E
F:df= *_i32(a,uint32(bl)+8)
dg=Fn37981(m,df,0,10)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
E=dg
goto G
H:br=bm
bs=0
goto J
K:R=d+27
t:G=R+1
av=int32(*_i8(a,uint32(R)))
bt=av&255
if bt==32{R=G
goto t
}
if 4294967290<uint32(av-14){R=G
goto t
}
bu=1
switch bt-43{case 0:bv=bu
goto u
default:case 2:goto an
}
bw=G-1
bx=av
by=bu
ao:bz=0
bA=bx-48
if uint32(bA)<=9{goto ap
}
ax=bz
aq:if by!=0{goto ar
}
bG=ax
as: *_i32(a,uint32(c)+32)=bG
r=Fn9949(m,8432137,c+32)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
bH=0
S= *(*int32)(unsafe.Add(a,_consts[24]))
ay=Fn37997(m,r)
a=m.M
if r!=0{goto at
}
dr= *_i32(a,uint32(S))
ds= *_i32(a,uint32(S)+12)
dt=base.I32_rem_u_s(int32(-1237862857),ds)
aA=0
T=bH
bM=dr+dt<<2
au:aB=0
du= *_i32(a,uint32(bM))
bN= *_i32(a,uint32(du))
if bN==aB{aD=aB
goto v
}
aC=bN
av:H= *_i32(a,uint32(aC))
bO= *_i32(a,uint32(H)+12)
if r==0{goto aw
}
if bO==1{goto b
}
dw= *_i32(a,uint32(H)+8)
if aA!=dw{goto b
}
dx=int32(*_u8(a,uint32(T)))
bP= *_i32(a,uint32(H)+4)
dy=int32(*_u8(a,uint32(bP)))
if dx!=dy{goto b
}
dz=Fn37983(m,T,bP,aA)
a=m.M
if dz!=0{goto b
}
ax:dA= *_i32(a,uint32(H))
*_i32(a,uint32(c+48))=dA
aD=1
v:if aD==0{f=bH
goto g
}
e=Fn38022(m,8)
a=m.M
*_i64(a,uint32(e))=0
bR=9843598
dB= *_i32(a,uint32(c)+48)
dC= *_i32(a,uint32(dB)+8)
Fn9870(m,bR,dC+20,e,E+2)
a=m.M
bS=0
if bS<p{goto ay
}
aE=bS
az:U=Fn9951(m)
a=m.M
dD= *_i32(a,uint32(e))
bT=dD-1
if E<bT{goto aA
}
V=bT
aB:bU=0
if bU<aE{goto aC
}
W=bU
aD:if W<V{goto aE
}
aF:dG= *_i32(a,uint32(e)+4)
dH= *_i32(a,uint32(dG+V<<2))
Fn9941(m,U,dH,0)
a=m.M
aG=0
dI= *_i32(a,uint32(e))
if aG<dI{goto aG
}
aH:b0= *_i32(a,uint32(e)+4)
if b0!=0{goto aI
}
aJ:Fn38023(m,e)
a=m.M
f=U
goto g
u:dk=int32(*_i8(a,uint32(G)))
bw=G
bx=dk
by=bv
goto ao
an:bv=0
goto u
ap:aw=bw+1
bB=bA
bC=bz
aK:bD=10
bE=bC*bD-bB
dl=int32(*_i8(a,uint32(aw)))
bF=dl-48
if uint32(bF)<uint32(bD){aw=aw+1
bB=bF
bC=bE
goto aK
}
ax=bE
goto aq
ar:bG=0-ax
goto as
at:if ay==0{goto aL
}
bI=5381
az=r
aM:dn=int32(*_i8(a,uint32(az)))
bJ=dn^bI*33
bK=az+1
if uint32(bK)<uint32(r+ay){bI=bJ
az=bK
goto aM
}
bL=bJ
aN:do= *_i32(a,uint32(S))
dp= *_i32(a,uint32(S)+12)
dq=base.I32_rem_u_s(bL,dp)
aA=ay
T=r
bM=do+dq<<2
goto au
aL:bL=5381
goto aN
aO:aD=aB
goto v
b:bQ= *_i32(a,uint32(aC)+8)
if bQ!=0{aC=bQ
goto av
}
goto aO
aw:if bO==0{goto b
}
dv= *_i32(a,uint32(H)+4)
if dv==T{goto ax
}
goto b
ay:aE=p
goto az
aA:V=E
goto aB
aC:W=aE
goto aD
aE:bV=V-W
aF=W<<2
aP:dE= *_i32(a,uint32(e)+4)
dF= *_i32(a,uint32(dE+aF))
bW=0
Fn9941(m,U,dF,bW)
a=m.M
Fn9941(m,U,bR,bW)
a=m.M
bX=bV-1
if bX!=0{bV=bX
aF=aF+4
goto aP
}
goto aF
aG:aH=aG
bY=aG
aQ:dJ= *_i32(a,uint32(e)+4)
dK= *_i32(a,uint32(dJ+aH))
Fn38023(m,dK)
a=m.M
bZ=bY+1
dL= *_i32(a,uint32(e))
if bZ<dL{aH=aH+4
bY=bZ
goto aQ
}
goto aH
aI:Fn38023(m,b0)
a=m.M
goto aJ
e:dN= *_i32(a,uint32(b)+8)
b2=1024
b3=Fn38025(m,dN,aI+b2)
a=m.M
*_i32(a,uint32(b)+8)=b3
dO= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=dO+b2
dP= *_i32(a,uint32(b))
if dP!=0{goto l
}
dQ=0
*_u8(a,uint32(b3))=uint8(dQ)
goto l
L:X=s
t=s
Y=b5
aR:b6=int32(*_u8(a,uint32(t)))
if Y<3{goto c
}
if b6&255!=37{goto c
}
Z=int32(*_i8(a,uint32(t)+1))
dV=Fn37837(m,Z)
a=m.M
if dV==0{goto c
}
aa=int32(*_i8(a,uint32(t)+2))
dW=Fn37837(m,aa)
a=m.M
if dW==0{goto c
}
if uint32(Z-65)<=25{goto aS
}
aJ=Z
aT:if uint32(aa-65)<=25{goto aU
}
aK=aa
aV:b7=aK-48
if uint32(b7)<10{goto aW
}
b8=aK+169
aX:b9=aJ-48
if uint32(b9)<10{goto aY
}
ca=aJ-87
aZ:dZ=b8+ca<<4
*_u8(a,uint32(X))=uint8(dZ)
cb=t+2
aL=Y-3
a0:cc=1
cd=X+cc
if aL!=0{X=cd
t=cb+cc
Y=aL
goto aR
}
ce=cd
goto M
c: *_u8(a,uint32(X))=uint8(b6)
cb=t
aL=Y-1
goto a0
aS:dX=Fn37838(m,Z)
a=m.M
aJ=dX
goto aT
aU:dY=Fn37838(m,aa)
a=m.M
aK=dY
goto aV
aW:b8=b7
goto aX
aY:ca=b9
goto aZ
N:cg=u+8
goto O
P:f=0
goto g
Q:ad=p
goto R
T:aO=af
aP=ae
goto n
U:Fn11415(m,af)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto V
X:v=Fn37997(m,J)
a=m.M
aQ= *_i32(a,uint32(b)+4)
if aQ==0{goto j
}
aR= *_i32(a,uint32(b))
if aR==0{goto j
}
if uint32(aQ-1)<uint32(v+aR){goto j
}
eb= *_i32(a,uint32(b)+8)
aS=eb
aT=aR
w:if v!=0{goto a1
}
a2:ee= *_i32(a,uint32(b)+8)
ef= *_i32(a,uint32(b))
eg=0
*_u8(a,uint32(ee+ef+v))=uint8(eg)
eh= *_i32(a,uint32(b))
*_i32(a,uint32(b))=eh+v
Fn11415(m,J)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej=Fn11213(m,i)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if ej!=0{goto o
}
goto Y
j:ec= *_i32(a,uint32(b)+8)
cm=v+1024
ag=Fn38025(m,ec,aQ+cm)
a=m.M
*_i32(a,uint32(b)+8)=ag
ed= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ed+cm
cn= *_i32(a,uint32(b))
if cn!=0{aS=ag
aT=cn
goto w
}
co=0
*_u8(a,uint32(ag))=uint8(co)
aS=ag
aT=co
goto w
a1:base.MemoryCopy(m,aS+aT,J,v)
goto a2
Z:Fn38023(m,d)
a=m.M
goto h
aa:j=Fn38022(m,24)
a=m.M
cN=0
*_i64(a,uint32(j)+4)=cN
*_i32(a,uint32(j))=8649546
*_i64(a,uint32(j)+12)=cN
*_i32(a,uint32(j)+20)=0
k=Fn38022(m,24)
a=m.M
cO=0
*_i64(a,uint32(k)+4)=cO
*_i32(a,uint32(k))=8965495
*_i64(a,uint32(k)+12)=cO
*_i32(a,uint32(k)+20)=0
es= *_i32(a,uint32(l0))
et= *(*int32)(unsafe.Add(a,_consts[20]))
ct= *_i32(a,uint32(et<<2)+uint32(_consts[21]))
eu=Fn37997(m,ct)
a=m.M
cu=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+4)=6
*_i32(a,uint32(w))=8530283
ev=Fn9952(m,ct,eu)
a=m.M
*_i32(a,uint32(w)+16)=cu
*_i32(a,uint32(w)+12)=cu
*_i32(a,uint32(w)+8)=ev
aW=es+8
a3:cv= *_i32(a,uint32(aW))
if cv!=0{aW=cv+12
goto a3
}
*_i32(a,uint32(aW))=w
ew= *_i32(a,uint32(l0))
ex= *(*int32)(unsafe.Add(a,_consts[22]))
cw= *_i32(a,uint32(ex<<2)+uint32(_consts[23]))
ey=Fn37997(m,cw)
a=m.M
cx=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+4)=6
*_i32(a,uint32(x))=8711517
ez=Fn9952(m,cw,ey)
a=m.M
*_i32(a,uint32(x)+16)=cx
*_i32(a,uint32(x)+12)=cx
*_i32(a,uint32(x)+8)=ez
aX=ew+8
a4:cy= *_i32(a,uint32(aX))
if cy!=0{aX=cy+12
goto a4
}
*_i32(a,uint32(aX))=x
*_i32(a,uint32(c)+16)=100
aY=Fn9949(m,8447544,c+16)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB=Fn37997(m,aY)
a=m.M
cz=0
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+4)=4
*_i32(a,uint32(y))=8984818
eC=Fn9952(m,aY,eB)
a=m.M
*_i32(a,uint32(y)+16)=cz
*_i32(a,uint32(y)+12)=cz
*_i32(a,uint32(y)+8)=eC
Fn38023(m,aY)
a=m.M
aZ=j+8
a5:cA= *_i32(a,uint32(aZ))
if cA!=0{aZ=cA+12
goto a5
}
*_i32(a,uint32(aZ))=y
cB=8945222
eD=Fn37997(m,cB)
a=m.M
a0=eD+1
K=Fn38022(m,a0)
a=m.M
if K==0{goto x
}
if a0==0{goto x
}
base.MemoryCopy(m,K,cB,a0)
x:eE=Fn37997(m,K)
a=m.M
L=Fn38022(m,16)
a=m.M
*_i64(a,uint32(L)+4)=1
ah= *_i32(a,uint32(k)+4)
if ah!=0{goto a6
}
a7: *_i32(a,uint32(L)+12)=eE
*_i32(a,uint32(L))=K
*_i32(a,uint32(k)+4)=L
eG=Fn38006(m,K,9357596)
a=m.M
if eG!=0{goto a8
}
a9:a1=j+12
ba:cD= *_i32(a,uint32(a1))
if cD!=0{a1=cD+16
goto ba
}
*_i32(a,uint32(a1))=k
eH= *_i32(a,uint32(l0))
a2=eH+12
bb:cE= *_i32(a,uint32(a2))
if cE!=0{a2=cE+16
goto bb
}
*_i32(a,uint32(a2))=j
goto i
a6:eF= *_i32(a,uint32(ah)+4)
if eF==0{goto y
}
cC= *_i32(a,uint32(ah))
if cC==0{goto y
}
Fn38023(m,cC)
a=m.M
y:Fn38023(m,ah)
a=m.M
goto a7
a8: *_i32(a,uint32(L)+8)=1
goto a9
ab:eK= *_i32(a,uint32(ai)+4)
if eK==0{goto z
}
cI= *_i32(a,uint32(ai))
if cI==0{goto z
}
Fn38023(m,cI)
a=m.M
z:Fn38023(m,ai)
a=m.M
goto ac
ad:cK= *_i32(a,uint32(f)+8)
if cK!=0{goto bc
}
bd:Fn38023(m,f)
a=m.M
goto i
bc:Fn38023(m,cK)
a=m.M
goto bd
}
func Fn10701(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var U,V,W,d,C,X,D,E,Y,Z,aa,ab,F,b,k,c int32
var s,i,p,j,ac,G,f,ad,ae,af,ag,H,g,ah,ai,aj int32
var ak,al,am,an,t,l,ao,ap,aq,ar,as,at,au,av,u,aw int32
var ax,I,ay,az,aA,aB,J,aC,aD,aE,K,q,aF,aG,aH,aI int32
var aJ,aK,aL,aM,v,aN,aO,h,L,aP,aQ,aR,aS,aT,aU,w int32
var n,aV,aW,aX,aY,aZ,a0,a1,a2,x,a3,a4,a5,a6,a7,a8 int32
var y,a9,ba,o,r,bb,bc,N,O,P,z,Q,e,A,B,bd int32
var be,bf,bg,bh,bi,R int32
var S,bj,bk,bl,bm,T,bn,bo,bp,bq int64
_=aL
U=m.G0
V=m.G4
if U-V<65536{goto j
}
W=m.G0
d=W-16
m.G0=d
C= *_i32(a,uint32(l0)+8)
X=int32(*_u8(a,uint32(C)+4))
if X==1{goto k
}
F=C
b=0
l:k=b+7
c=l2
s=F
i=l3
p=2
j=8
d:ac=int32(*_u8(a,uint32(s)+4))
G=16777215
if uint32(G)<=uint32(i){goto m
}
f=i
n: *_u8(a,uint32(c))=uint8(f)
ad=int32(uint32(f)>>16)
*_u8(a,uint32(c)+2)=uint8(ad)
ae=int32(uint32(f)>>8)
*_u8(a,uint32(c)+1)=uint8(ae)
af= *_i32(a,uint32(l0)+8)
ag=int32(*_u8(a,uint32(af)+24))
*_u8(a,uint32(c)+3)=uint8(ag)
if ac==1{goto o
}
a5= *_i32(a,uint32(l1))
a6= *_i32(a,uint32(a5)+116)
a7=m.T0[a6].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,c,f+4,l4,l5)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
y= *_i32(a,uint32(l0)+8)
a9=int32(*_u8(a,uint32(y)+25))
ba=a9+1
*_u8(a,uint32(y)+25)=uint8(ba)
o=y
r=a7
e:bb=int32(*_u8(a,uint32(o)+24))
bc=bb+1
*_u8(a,uint32(o)+24)=uint8(bc)
if 0<r{goto p
}
q:Q=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if Q!=1{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[26]))
if e==0{goto b
}
S=base.I64_extend_i32_u(j)
A= *_i32(a,uint32(e))
if A==0{goto r
}
bk= *_i64(a,uint32(e)+8)
*_i64(a,uint32(e)+8)=bk+base.I64_extend_i32_u(l3+j)
if A==5{goto f
}
bl= *_i64(a,uint32(e)+48)
*_i64(a,uint32(e)+48)=bl+S
if A==2{goto b
}
f:bm= *_i64(a,uint32(e)+24)
*_i64(a,uint32(e)+24)=bm+base.I64_extend_i32_u(p)
b:if l4==0{goto c
}
if Q==0{goto c
}
T=base.I64_extend_i32_u(j)
B= *_i32(a,uint32(l4))
if B==0{goto s
}
bo= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(l4)+8)=bo+base.I64_extend_i32_u(l3+j)
if B==5{goto g
}
bp= *_i64(a,uint32(l4)+48)
*_i64(a,uint32(l4)+48)=bp+T
if B==2{goto c
}
g:bq= *_i64(a,uint32(l4)+24)
*_i64(a,uint32(l4)+24)=bq+base.I64_extend_i32_u(p)
c:if b!=0{goto t
}
u:if r<=0{goto v
}
R=r
w:m.G0=d+16
return R
j:base.Wasm_trap_unreachable()
for{}
k:D=16777215
if uint32(D)<=uint32(l3){goto x
}
E=l3
y:Y= *(*int32)(unsafe.Add(a,_consts[27]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,E+11)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+8)
F=ab
b=Z
goto l
x:E=D
goto y
a:return 0
m:f=G
goto n
o:if uint32(i)<=16777211{goto z
}
I=8192
*_i32(a,uint32(d)+8)=I
ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(ay)+48)
aA=m.T0[az].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,d+8,c,I)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
J=0
*_u8(a,uint32(b)+4)=uint8(J)
if aA==J{goto A
}
aE=0
*_u16(a,uint32(b)+5)=uint16(aE)
K=8192
base.MemoryCopy(m,k,c,K)
q=K
B: *_u8(a,uint32(b))=uint8(q)
aF=int32(uint32(q)>>16)
*_u8(a,uint32(b)+2)=uint8(aF)
aG=int32(uint32(q)>>8)
*_u8(a,uint32(b)+1)=uint8(aG)
aH= *_i32(a,uint32(l0)+8)
aI=int32(*_u8(a,uint32(aH)+25))
*_u8(a,uint32(b)+3)=uint8(aI)
aJ= *_i32(a,uint32(l1))
aK= *_i32(a,uint32(aJ)+116)
aL=m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,b,q+7,l4,l5)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
v= *_i32(a,uint32(l0)+8)
aN=int32(*_u8(a,uint32(v)+25))
aO=aN+1
*_u8(a,uint32(v)+25)=uint8(aO)
h=f-8188
*_i32(a,uint32(d)+12)=h
L=c- -8192
aP= *_i32(a,uint32(v)+48)
aQ=m.T0[aP].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,d+12,L,h)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto C
}
w=0
*_u8(a,uint32(b)+6)=uint8(w)
*_u16(a,uint32(b)+4)=uint16(w)
if h==w{n=h
goto h
}
base.MemoryCopy(m,k,L,h)
n=h
h: *_u8(a,uint32(b))=uint8(n)
aV=int32(uint32(n)>>16)
*_u8(a,uint32(b)+2)=uint8(aV)
aW=int32(uint32(n)>>8)
*_u8(a,uint32(b)+1)=uint8(aW)
aX= *_i32(a,uint32(l0)+8)
aY=int32(*_u8(a,uint32(aX)+25))
*_u8(a,uint32(b)+3)=uint8(aY)
aZ= *_i32(a,uint32(l1))
a0= *_i32(a,uint32(aZ)+116)
a1=m.T0[a0].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,b,n+7,l4,l5)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
x= *_i32(a,uint32(l0)+8)
a3=int32(*_u8(a,uint32(x)+25))
a4=a3+1
*_u8(a,uint32(x)+25)=uint8(a4)
o=x
r=a1
goto e
z:H=4
g=f+H
*_i32(a,uint32(d)+4)=g
ah= *_i32(a,uint32(l0)+8)
ai= *_i32(a,uint32(ah)+48)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,d+H,c,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto D
}
t=0
*_u8(a,uint32(b)+6)=uint8(t)
*_u16(a,uint32(b)+4)=uint16(t)
if g==t{l=g
goto i
}
base.MemoryCopy(m,k,c,g)
l=g
i: *_u8(a,uint32(b))=uint8(l)
ao=int32(uint32(l)>>16)
*_u8(a,uint32(b)+2)=uint8(ao)
ap=int32(uint32(l)>>8)
*_u8(a,uint32(b)+1)=uint8(ap)
aq= *_i32(a,uint32(l0)+8)
ar=int32(*_u8(a,uint32(aq)+25))
*_u8(a,uint32(b)+3)=uint8(ar)
as= *_i32(a,uint32(l1))
at= *_i32(a,uint32(as)+116)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,b,l+7,l4,l5)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u= *_i32(a,uint32(l0)+8)
aw=int32(*_u8(a,uint32(u)+25))
ax=aw+1
*_u8(a,uint32(u)+25)=uint8(ax)
o=u
r=au
goto e
D: *_u8(a,uint32(b)+4)=uint8(g)
al=int32(uint32(g)>>16)
*_u8(a,uint32(b)+6)=uint8(al)
am=int32(uint32(g)>>8)
*_u8(a,uint32(b)+5)=uint8(am)
an= *_i32(a,uint32(d)+4)
l=an
goto i
A:aC=32
*_u16(a,uint32(b)+5)=uint16(aC)
aD= *_i32(a,uint32(d)+8)
q=aD
goto B
C: *_u8(a,uint32(b)+4)=uint8(h)
aS=int32(uint32(h)>>16)
*_u8(a,uint32(b)+6)=uint8(aS)
aT=int32(uint32(h)>>8)
*_u8(a,uint32(b)+5)=uint8(aT)
aU= *_i32(a,uint32(d)+12)
n=aU
goto h
p:N=p+1
O=j+4
P=c+f
z=i-f
if 16777214<uint32(i){c=P
s=o
i=z
p=N
j=O
goto d
}
if z!=0{c=P
s=o
i=z
p=N
j=O
goto d
}
goto q
r:bj= *_i64(a,uint32(e)+48)
*_i64(a,uint32(e)+48)=bj+S
goto f
s:bn= *_i64(a,uint32(l4)+48)
*_i64(a,uint32(l4)+48)=bn+T
goto g
t:bd= *(*int32)(unsafe.Add(a,_consts[28]))
m.T0[bd].(func(*base.Module,int32))(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto u
v:bf= *(*int32)(unsafe.Add(a,_consts[29]))
bg= *_i32(a,uint32(l5)+556)
bh= *_i32(a,uint32(bg)+4)
m.T0[bh].(func(*base.Module,int32,int32,int32,int32))(m,l5,2006,9431854,bf)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
R=0
goto w
}
func Fn10870(m*base.Module,l0 int32){a:=m.M
var r,U,V,W,b,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,al,am,s,an,ao,t,ap,u,v,aq,w,x,y int32
var c,ar,z,as,A,at,B,C,j,au,av,aw,k,D,ax,d int32
var ay,az,E,aA,F,aB,f,G,aC,aD,l,aE,g,aF,aG,aH int32
var aI,H,aJ,I,h,aK,J,i,K,n,aL,o,aM,aN,L,aO int32
var N,O,P,aP,Q,R,p,aQ,aR,aS,q,S,aT,e,aU,aV int32
var T,aW,aX int32
var aY,aZ,a0 int64
_,_,_,_,_=ad,ag,aj,aG,aM
r=0
U=m.G0
V=m.G4
if U-V<65536{goto f
}
W=m.G0
b=W-288
m.G0=b
Fn9005(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+244)=9066992
*_i32(a,uint32(b)+240)=9006008
Fn9007(m,2,b+240)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+228)=9432956
*_i32(a,uint32(b)+224)=8743810
Fn9007(m,2,b+224)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+212)=9033076
*_i32(a,uint32(b)+208)=8739654
Fn9007(m,2,b+208)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+196)=9033076
*_i32(a,uint32(b)+192)=9256429
Fn9007(m,2,b+192)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+180)=9033076
*_i32(a,uint32(b)+176)=9256438
Fn9007(m,2,b+176)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
aY= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(b)+160)=aY
ad=Fn11088(m,b+256,32,9012999,b+160)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+144)=8871517
*_i32(a,uint32(b)+148)=b+256
Fn9007(m,2,b+144)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
aZ= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(b)+128)=aZ
ag=Fn11088(m,b+256,32,9012999,b+128)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+112)=8871537
*_i32(a,uint32(b)+116)=b+256
Fn9007(m,2,b+112)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
a0= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(b)+96)=a0
aj=Fn11088(m,b+256,32,9012999,b+96)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+80)=8453537
*_i32(a,uint32(b)+84)=b+256
Fn9007(m,2,b+80)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+64)=8600826
am=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if am!=0{goto g
}
s=8707334
h: *_i32(a,uint32(b)+68)=s
Fn9007(m,2,b- -64)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+48)=8600797
ao=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if ao!=0{goto i
}
t=8707334
j: *_i32(a,uint32(b)+52)=t
Fn9007(m,2,b+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+32)=8859572
u= *(*int32)(unsafe.Add(a,_consts[34]))
if u!=0{goto k
}
v=9154897
l: *_i32(a,uint32(b)+36)=v
Fn9007(m,2,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i64(a,uint32(b)+248)=0
w= *(*int32)(unsafe.Add(a,_consts[35]))
if w==0{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[36]))
y=x+w<<5
c=x
d:ar=int32(*_u8(a,uint32(c)+8))
if ar!=0{goto m
}
C=c+32
if C!=y{c=C
goto d
}
b:j= *_i32(a,uint32(b)+248)
if j!=0{goto n
}
k=r
o: *_i32(a,uint32(b)+16)=8565618
if k!=0{goto p
}
D=9844351
q: *_i32(a,uint32(b)+20)=D
Fn9007(m,2,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d= *_i32(a,uint32(b)+248)
if d!=0{goto r
}
s: *_i32(a,uint32(b)+252)=0
F= *(*int32)(unsafe.Add(a,_consts[37]))
if F!=0{goto t
}
u:p= *_i32(a,uint32(b)+248)
if p!=0{goto v
}
q=r
w: *_i32(a,uint32(b))=8565095
if q!=0{goto x
}
S=9844351
y: *_i32(a,uint32(b)+4)=S
Fn9007(m,2,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e= *_i32(a,uint32(b)+248)
if e==0{goto c
}
aU=int32(*_u8(a,uint32(e)+4))
if aU&64!=0{goto c
}
aV= *_i32(a,uint32(e))
T=aV-1
*_i32(a,uint32(e))=T
if T!=0{goto c
}
Fn11415(m,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:Fn9008(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
m.G0=b+288
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:s=8598662
goto h
i:t=8598662
goto j
k:v=u
goto l
m:z=Fn10871(m,c,b+248)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if z&1!=0{goto z
}
A:if z&2!=0{goto b
}
B=c+32
if B!=y{c=B
goto d
}
goto b
z:A=0
Fn10898(m,A,2,8595031,A)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto A
n:au= *_i32(a,uint32(j)+16)
av=0
*_u8(a,uint32(j+au)+20)=uint8(av)
aw= *_i32(a,uint32(b)+248)
k=aw
goto o
p:D=k+20
goto q
r:ay=int32(*_u8(a,uint32(d)+4))
if ay&64!=0{goto e
}
az= *_i32(a,uint32(d))
E=az-1
*_i32(a,uint32(d))=E
if E!=0{goto e
}
Fn11415(m,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
e: *_i32(a,uint32(b)+248)=0
goto s
t:aB= *(*int32)(unsafe.Add(a,_consts[38]))
f=aB
G=F<<5
B:aC=int32(*_u8(a,uint32(f+8)))
if aC!=0{goto C
}
D:Q=32
R=G-Q
if R!=0{f=f+Q
G=R
goto B
}
goto u
C:aD= *_i32(a,uint32(f))
l= *_i32(a,uint32(b)+248)
if l==0{goto E
}
aE= *_i32(a,uint32(l)+16)
g=aE+1
aF= *_i32(a,uint32(b)+252)
if uint32(aF)<=uint32(g){goto F
}
H=l
G:aJ=44
*_u8(a,uint32(H+g+19))=uint8(aJ)
I= *_i32(a,uint32(b)+248)
*_i32(a,uint32(I)+16)=g
h=I
H:aK= *_i32(a,uint32(aD))
J= *_i32(a,uint32(aK)+20)
i=Fn37997(m,J)
a=m.M
if h!=0{goto I
}
o=i
J:aM=Fn13743(m,b+248,o,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
L= *_i32(a,uint32(b)+248)
aO= *_i32(a,uint32(L)+16)
N=L
O=o
P=aO
K:if i!=0{goto L
}
M:aP= *_i32(a,uint32(b)+248)
*_i32(a,uint32(aP)+16)=O
goto D
E:h=0
goto H
F:aG=Fn13743(m,b+248,g,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b)+248)
H=aI
goto G
I:K= *_i32(a,uint32(h)+16)
n=K+i
aL= *_i32(a,uint32(b)+252)
if uint32(n)<uint32(aL){N=h
O=n
P=K
goto K
}
o=n
goto J
L:base.MemoryCopy(m,N+P+20,J,i)
goto M
v:aQ= *_i32(a,uint32(p)+16)
aR=0
*_u8(a,uint32(p+aQ)+20)=uint8(aR)
aS= *_i32(a,uint32(b)+248)
q=aS
goto w
x:S=q+20
goto y
}
func Fn11158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ay,b,az,aA,n,o,aB,aC,c,j,p,X,aD,k,f,C int32
var Y,aE,D,aF,aG,aH,Z,aI,aJ,aK,E,F,v,aa,ab,g int32
var q,r,l,aL,aM,aN,ac,aO,w,G,ad,aP,ae,H,af,I int32
var aQ,ag,aR,aS,J,x,aT,aU,ah,aV,aW,aX,aY,K,ai,aZ int32
var aj,L,s,a0,N,t,h,O,P,a1,Q,a2,R,a3,ak,al int32
var a4,y,S,am,an,T,a5,u,U,ao,z,a6,ap,d,a7,a8 int32
var V,a9,ba,i,bb,bc,aq,bd,be,bf,bg,W,ar,bh,bi,bj int32
var bk,bl,bm,bn,A,as,at,au,B,bo,bp,bq,av,br,aw,bs int32
var bt,bu,ax,bv,e int32
var bw,bx,by int64
_,_=bf,bh
ay=m.G0
b=ay-16
m.G0=b
az= *_i32(a,uint32(l1))
aA=int32(*_u8(a,uint32(l1+4)))
if az^1635017060|(aA^58)!=0{e=0
goto b
}
n=l1+5
o=Fn37997(m,n)
a=m.M
if uint32(o)<2{c=n
j=o
goto d
}
aB=int32(*_u8(a,uint32(n)))
if aB!=47{c=n
j=o
goto d
}
aC=int32(*_u8(a,uint32(l1)+6))
if aC!=47{c=n
j=o
goto d
}
c=l1+7
j=o-2
d:p=Fn37982(m,c,44,j)
a=m.M
if p==0{goto k
}
if p!=c{goto l
}
aX=Fn13254(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aX
K=j
g:ai=0
Fn11552(m,b,9393127,6,ai)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
aj=1
L=K-aj
s=Fn11472(m,p+aj,L)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if L!=0{goto m
}
T=s
n:a5=0
*_u8(a,uint32(T))=uint8(a5)
u=ai
U=s
ao=T-s
o:z=Fn11470(m,1,40)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
ap=0
*_i32(a,uint32(z)+24)=ap
*_i64(a,uint32(z)+4)=4294967295
d=Fn11205(m,23672896,z,ap,9140521)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(d)+100)
*_i32(a,uint32(d)+100)=a8|2
V=Fn11435(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i64(a,uint32(V)+4)=0
ba= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(V))=ba
i=Fn11205(m,23672860,V,0,9140521)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(z))=i
bc= *_i32(a,uint32(i)+100)
aq=bc|2
*_i32(a,uint32(i)+100)=aq
*_i32(a,uint32(i)+156)=d
bd=int32(*_u16(a,uint32(i)+80))
be=bd|16
*_u16(a,uint32(i)+80)=uint16(be)
*_i32(a,uint32(i)+100)=aq|128
bf=Fn11148(m,d,U,ao)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
W= *_i32(a,uint32(d)+4)
ar= *_i32(a,uint32(W))
if ar!=0{goto p
}
A=W
q:as=d+82
at=15
au=Fn37997(m,l2)
a=m.M
if uint32(at)<=uint32(au){goto r
}
B=au
s:if B!=0{goto t
}
u: *_i32(a,uint32(d))=23672932
bo=0
*_u8(a,uint32(B+as))=uint8(bo)
bp=int32(*_u8(a,uint32(l2)))
if bp==114{goto v
}
av=0
w: *_i32(a,uint32(A)+8)=av
by= *_i64(a,uint32(b))
*_i64(a,uint32(A)+16)=by
br= *_i32(a,uint32(b)+8)
*_i32(a,uint32(A)+24)=br
if u!=0{goto x
}
Fn11415(m,U)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
e=d
b:m.G0=b+16
return e
k:X=0
Fn11194(m,l0,l5,l3,61,9256810,X)
a=m.M
aD=m.ExcPending
if aD==0{e=X
goto b
}
a:return 0
e:Fn13803(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ax=0
Fn11194(m,l0,l5,l3,61,8922621,ax)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
e=ax
goto b
l:k=p-c
f=Fn37982(m,c,59,k)
a=m.M
C=Fn37982(m,c,47,k)
a=m.M
if f|C==0{goto y
}
D=j-k
aF=Fn13254(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aF
if f==0{goto z
}
if C==0{goto h
}
if uint32(f)<=uint32(C){goto h
}
Z=f-c
Fn11556(m,b,8915459,9,c,Z)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
E=f
F=k-Z
A:if E!=f{I=F
goto f
}
v=E
aa=F
B:ab=1
g=v+ab
q=aa-ab
r=Fn37982(m,g,61,q)
a=m.M
l=Fn37982(m,g,59,q)
a=m.M
if r!=0{goto C
}
D:if q==6{goto E
}
F:Fn13803(m,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
ac=0
Fn11194(m,l0,l5,l3,64,8659604,ac)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=ac
goto b
y:Y=0
Fn11194(m,l0,l5,l3,61,8922621,Y)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
e=Y
goto b
z:Fn11556(m,b,8915459,9,c,k)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
K=D
goto g
h:if k!=7{goto e
}
if c!=f{goto e
}
aJ= *_i32(a,uint32(c))
aK= *_i32(a,uint32(c+3))
if aJ^1935761979|(aK^875980147)!=0{goto e
}
E=c
F=7
goto A
G:Fn11552(m,b,9393127,6,1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
J=1
x=Fn8686(m,p+J,D-J,J)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if x==0{goto H
}
aW= *_i32(a,uint32(x)+16)
u=x
U=x+20
ao=aW
goto o
f:if I==0{K=D
goto g
}
Fn13803(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
ag=0
Fn11194(m,l0,l5,l3,61,9256873,ag)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e=ag
goto b
I:I=H
goto f
i:w=r-g
if l!=0{goto J
}
G=q-w
K:if w==9{goto L
}
M:ad=1
Fn11556(m,b,g,w,r+ad,G-ad)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
N:ae=w+G
H=q-ae
if l==0{I=H
goto f
}
af=g+ae
if l==af{v=af
aa=H
goto B
}
goto I
C:if l==0{goto i
}
if uint32(r)<=uint32(l){goto i
}
goto D
E:aL= *_i32(a,uint32(g))
aM=int32(*_u16(a,uint32(v+5)))
if aL^1702060386|(aM^13366)==0{goto G
}
goto F
J:G=l-r
goto K
L:bw= *_i64(a,uint32(g))
bx=int64(*_u8(a,uint32(v+9)))
if bw^8104636966158755181|(bx^101)==0{goto N
}
goto M
H:Fn13803(m,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
ah=0
Fn11194(m,l0,l5,l3,70,8983788,ah)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e=ah
goto b
m:N=L
t=s
h=s
O:O=N-1
P=int32(*_u8(a,uint32(h)))
if P==43{goto P
}
if uint32(O)<2{goto c
}
if P!=37{goto c
}
Q=int32(*_u8(a,uint32(h)+1))
a2=Fn37837(m,Q)
a=m.M
if a2==0{goto c
}
R=int32(*_u8(a,uint32(h)+2))
a3=Fn37837(m,R)
a=m.M
if a3==0{goto c
}
ak=6
al=9
a4=int32(uint32(R)>>(uint(ak)%32))*al+(R&15|(int32(uint32(Q)>>(uint(ak)%32))*al+Q)<<4)
*_u8(a,uint32(t))=uint8(a4)
y=N-3
S=h+2
j:am=1
an=t+am
if y!=0{N=y
t=an
h=S+am
goto O
}
T=an
goto n
P:a1=32
*_u8(a,uint32(t))=uint8(a1)
y=O
S=h
goto j
c: *_u8(a,uint32(t))=uint8(P)
y=O
S=h
goto j
p:bh=Fn11225(m,ar,0,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(W))
bk=int32(*_u16(a,uint32(d)+80))
bl=int32(*_u16(a,uint32(bj)+80))
bm=bk&65527|bl&8
*_u16(a,uint32(d)+80)=uint16(bm)
bn= *_i32(a,uint32(d)+4)
A=bn
goto q
r:B=at
goto s
t:base.MemoryCopy(m,as,l2,B)
goto u
v:bq=int32(*_u8(a,uint32(l2)+1))
av=base.B2i32(bq!=43)
goto w
x:aw= *_i32(a,uint32(u)+4)
if aw&64!=0{e=d
goto b
}
if aw&128!=0{goto Q
}
Fn11415(m,u)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
e=d
goto b
Q:Fn38023(m,u)
a=m.M
e=d
goto b
}
func Fn11352(m*base.Module,l0 int64,l1 int64,l2 int64,l3 int64,l4 int32){i:=m.M
var y,c,z,A,B,p,C,D,E,F,v,w,x,G,j,H int64
var I,J,K,L,N,q,d,O,P,Q,R,r,e,S,T,U int64
var V,s,f,W,X,Y,Z,k,aa,ab,ac,ad,ae,af,ag,ah int64
var g,ai,t,aj,ak,al,l,am,an,ao,ap,h,aq,u,ar,as int64
var at,a,b,n,au,av,o int64
switch base.I32_wrap_i64(int64(uint64(l3)>>63))|(base.I32_wrap_i64(int64(uint64(l2)>>62))&2|(base.I32_wrap_i64(int64(uint64(l1)>>61))&4|base.I32_wrap_i64(int64(uint64(l0)>>60))&8)){case 0,3,12,15:goto o
default:case 2:goto p
case 8:goto q
case 10:goto r
case 11:goto s
case 14:goto t
}
u:return
b: *(*int64)(unsafe.Add(i,uint32(l4)+8))=o
goto u
f: *(*int64)(unsafe.Add(i,uint32(l4)))=au&l2
if l3<l1{goto v
}
av=l3
w:o=av
goto b
c:au=(0-n)&(l0|n)
goto f
a:o=a&b
goto b
g: *(*int64)(unsafe.Add(i,uint32(l4)))=am&l2
an= -1
ao=l3&(l1^an)
ap=l1&(l3^an)
h=int64(-9223372036854775807-1)
x:if h&ap!=0{at=h
goto h
}
if h&ao==0{goto i
}
aq=l3|(h^ -1)
if uint64(aq)<uint64(l2){goto i
}
a=l1
b=aq
goto a
d:am=(0-l)&(l0|l)
goto g
t:s=l0|l2^ -1
f=int64(-9223372036854775807-1)
y:if f&s!=0{goto z
}
W=int64(uint64(f)>>1)
if W&s!=0{k=W
goto e
}
X=int64(uint64(f)>>2)
if X&s!=0{k=X
goto e
}
Y=int64(uint64(f)>>3)
if Y&s!=0{k=Y
goto e
}
Z=int64(uint64(f)>>4)
if Z!=0{f=Z
goto y
}
ac=l2
A:ad=ac
ae=l0
B: *(*int64)(unsafe.Add(i,uint32(l4)))=ad&ae
af= -1
ag=l3&(l1^af)
ah=l1&(l3^af)
g=int64(-9223372036854775807-1)
C:if g&ah!=0{goto D
}
if g&ag==0{goto j
}
al=g
E:a=l1
b=l3|(al^ -1)
goto a
s:r=l0|l2^ -1
e=int64(-9223372036854775807-1)
F:if e&r!=0{goto G
}
S=int64(uint64(e)>>1)
if S&r!=0{l=S
goto d
}
T=int64(uint64(e)>>2)
if T&r!=0{l=T
goto d
}
U=int64(uint64(e)>>3)
if U&r!=0{l=U
goto d
}
V=int64(uint64(e)>>4)
if V!=0{e=V
goto F
}
am=l0
goto g
r:q=l0|l2^ -1
d=int64(-9223372036854775807-1)
H:if d&q!=0{goto I
}
O=int64(uint64(d)>>1)
if O&q!=0{n=O
goto c
}
P=int64(uint64(d)>>2)
if P&q!=0{n=P
goto c
}
Q=int64(uint64(d)>>3)
if Q&q!=0{n=Q
goto c
}
R=int64(uint64(d)>>4)
if R!=0{d=R
goto H
}
au=l0
goto f
q: *(*int64)(unsafe.Add(i,uint32(l4)))=0
o=l3
goto b
p: *(*int64)(unsafe.Add(i,uint32(l4)))=0
o=l1
goto b
o:y=l0|l2^ -1
c=int64(-9223372036854775807-1)
J:if c&y!=0{goto K
}
L:p=int64(uint64(c)>>1)
if p&y!=0{goto M
}
N:F=int64(uint64(c)>>2)
if F!=0{c=F
goto J
}
v=l2
k:w=v
x=l0
l: *(*int64)(unsafe.Add(i,uint32(l4)))=w&x
G= -1
j=int64(-9223372036854775807-1)
O:if j&(l1&(l3^G))!=0{goto P
}
if j&(l3&(l1^G))==0{goto m
}
I=l3|(j^ -1)
if uint64(l2)<=uint64(I){L=l1
N=I
goto Q
}
m:J=int64(uint64(j)>>1)
if J!=0{j=J
goto O
}
K=l1
R:L=K
N=l3
Q:o=L&N
goto b
K:z=0-c
A=z&(l0|c)
if uint64(A)<=uint64(l1){goto S
}
B=(l2|c)&z
if uint64(B)<=uint64(l3){v=B
goto k
}
goto L
S:w=l2
x=A
goto l
M:C=0-p
D=C&(l0|p)
if uint64(D)<=uint64(l1){goto T
}
E=(l2|p)&C
if uint64(E)<=uint64(l3){v=E
goto k
}
goto N
T:w=l2
x=D
goto l
P:H=l1|(j^ -1)
if uint64(H)<uint64(l0){goto m
}
K=H
goto R
I:n=d
goto c
G:l=e
goto d
U:aa=0-k
ab=aa&(l0|k)
if uint64(ab)<=uint64(l1){ad=l2
ae=ab
goto B
}
ac=(l2|k)&aa
goto A
e:goto U
z:k=f
goto e
j:t=int64(uint64(g)>>1)
if ah&t!=0{goto V
}
if t&ag!=0{al=t
goto E
}
W:ak=int64(uint64(g)>>2)
if ak!=0{g=ak
goto C
}
a=l1
b=l3
goto a
D:ai=l1|(g^ -1)
if uint64(ai)<uint64(l0){goto j
}
a=ai
b=l3
goto a
V:aj=l1|(t^ -1)
if uint64(aj)<uint64(l0){goto W
}
a=aj
b=l3
goto a
X:a=l1|(at^ -1)
b=l3
goto a
h:goto X
i:u=int64(uint64(h)>>1)
if ap&u!=0{goto Y
}
if u&ao==0{goto n
}
ar=l3|(u^ -1)
if uint64(ar)<uint64(l2){goto n
}
a=l1
b=ar
goto a
Y:at=u
goto h
n:as=int64(uint64(h)>>2)
if as!=0{h=as
goto x
}
a=l1
b=l3
goto a
v:av=l1
goto w
}
func Fn11353(m*base.Module,l0 int64,l1 int64,l2 int64,l3 int64,l4 int32){i:=m.M
var C,b,D,E,F,G,H,I,J,e,K,L,N,p,O,P int64
var Q,R,v,w,x,S,T,U,c,V,k,W,X,Y,q,f int64
var Z,aa,ab,ac,l,ad,ae,af,d,ag,n,ah,ai,y,r,s int64
var t,g,aj,ak,al,am,o,z,an,A,B,u,h,ao,ap,aq int64
var ar,j,as,at,a int64
switch base.I32_wrap_i64(int64(uint64(l3)>>63))|(base.I32_wrap_i64(int64(uint64(l2)>>62))&2|(base.I32_wrap_i64(int64(uint64(l1)>>61))&4|base.I32_wrap_i64(int64(uint64(l0)>>60))&8)){case 0,3,12,15:goto q
default:case 2:goto r
case 8:goto s
case 10:goto t
case 11:goto u
case 14:goto v
}
w:return
a: *(*int64)(unsafe.Add(i,uint32(l4)+8))=a
goto w
e: *(*int64)(unsafe.Add(i,uint32(l4)))=A|B
u=l1&l3
h=int64(-9223372036854775807-1)
x:if u&h!=0{goto y
}
ao=int64(uint64(h)>>1)
if u&ao!=0{j=ao
goto b
}
ap=int64(uint64(h)>>2)
if u&ap!=0{j=ap
goto b
}
aq=int64(uint64(h)>>3)
if u&aq!=0{j=aq
goto b
}
ar=int64(uint64(h)>>4)
if ar!=0{h=ar
goto x
}
a=l1|l3
goto a
g:A=an
B=l0
goto e
h:an=(0-z)&(l2|z)
goto g
s:ad= -1
ae=l0&(l2^ad)
af=l2&(l0^ad)
d=int64(-9223372036854775807-1)
z:if d&af!=0{y=d
goto i
}
if d&ae==0{goto j
}
ag=(0-d)&(l2|d)
if uint64(l3)<uint64(ag){goto j
}
r=l0
s=ag
f: *(*int64)(unsafe.Add(i,uint32(l4)))=r|s
t=l1&l3
g=int64(-9223372036854775807-1)
A:if t&g!=0{goto B
}
aj=int64(uint64(g)>>1)
if t&aj!=0{o=aj
goto c
}
ak=int64(uint64(g)>>2)
if t&ak!=0{o=ak
goto c
}
al=int64(uint64(g)>>3)
if t&al!=0{o=al
goto c
}
am=int64(uint64(g)>>4)
if am!=0{g=am
goto A
}
a=l1|l3
goto a
t:if l0<l2{goto C
}
Y=l2
D: *(*int64)(unsafe.Add(i,uint32(l4)))=Y
q=l1&l3
f=int64(-9223372036854775807-1)
E:if q&f!=0{goto F
}
Z=int64(uint64(f)>>1)
if q&Z!=0{l=Z
goto d
}
aa=int64(uint64(f)>>2)
if q&aa!=0{l=aa
goto d
}
ab=int64(uint64(f)>>3)
if q&ab!=0{l=ab
goto d
}
ac=int64(uint64(f)>>4)
if ac!=0{f=ac
goto E
}
a=l1|l3
goto a
k:a= -1
goto a
u: *(*int64)(unsafe.Add(i,uint32(l4)))=l2
goto k
v: *(*int64)(unsafe.Add(i,uint32(l4)))=l0
goto k
r:S= -1
T=l0&(l2^S)
U=l2&(l0^S)
c=int64(-9223372036854775807-1)
G:if c&U!=0{goto H
}
if c&T==0{goto l
}
z=c
goto h
q:C= -1
b=int64(-9223372036854775807-1)
I:if b&(l2&(l0^C))!=0{goto J
}
if b&(l0&(l2^C))==0{goto m
}
E=(0-b)&(l2|b)
if uint64(E)<=uint64(l3){G=E
goto K
}
m:F=int64(uint64(b)>>1)
if F!=0{b=F
goto I
}
G=l2
K:H=l0
I=G
L: *(*int64)(unsafe.Add(i,uint32(l4)))=H|I
J=l1&l3
e=int64(-9223372036854775807-1)
M:if e&J!=0{goto N
}
O:p=int64(uint64(e)>>1)
if J&p!=0{goto P
}
Q:R=int64(uint64(e)>>2)
if R!=0{e=R
goto M
}
v=l1
n:w=v
x=l3
o:a=w|x
goto a
J:D=(0-b)&(l0|b)
if uint64(l1)<uint64(D){goto m
}
H=D
I=l2
goto L
N:K=e-1
L=K|(l1-e)
if uint64(l0)<=uint64(L){goto R
}
N=l3-e|K
if uint64(l2)<=uint64(N){w=l1
x=N
goto o
}
goto O
R:v=L
goto n
P:O=p-1
P=O|(l1-p)
if uint64(l0)<=uint64(P){goto S
}
Q=l3-p|O
if uint64(l2)<=uint64(Q){w=l1
x=Q
goto o
}
goto Q
S:v=P
goto n
T:an=l2
goto g
l:k=int64(uint64(c)>>1)
if U&k!=0{goto U
}
if k&T!=0{z=k
goto h
}
V:X=int64(uint64(c)>>2)
if X!=0{c=X
goto G
}
goto T
H:V=(0-c)&(l0|c)
if uint64(V)<=uint64(l1){A=l2
B=V
goto e
}
goto l
U:W=(0-k)&(l0|k)
if uint64(l1)<uint64(W){goto V
}
A=l2
B=W
goto e
C:Y=l0
goto D
d:a=l-1|(l1-l)|l3
goto a
F:l=f
goto d
W:r=(0-y)&(l0|y)
s=l2
goto f
i:goto W
j:n=int64(uint64(d)>>1)
if af&n!=0{goto X
}
if n&ae==0{goto p
}
ah=(0-n)&(l2|n)
if uint64(l3)<uint64(ah){goto p
}
r=l0
s=ah
goto f
X:y=n
goto i
p:ai=int64(uint64(d)>>2)
if ai!=0{d=ai
goto z
}
r=l0
s=l2
goto f
c:a=o-1|(l1-o)|l3
goto a
B:o=g
goto c
b:as=j-1
at=as|(l1-j)
if uint64(l0)<=uint64(at){goto Y
}
a=l3-j|as|l1
goto a
y:j=h
goto b
Y:a=at|l3
goto a
}
func Fn12472(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aH,aI,aJ,b,aK,d,aL,aM,aN,aO,C,n,aP,D,aQ,aR int32
var aS,aT,aU,aV,aW,E,F,g,aX,o,p,i,aY,aZ,G,a0 int32
var a1,H,t,I,a2,J,K,L,N,h,O,P,q,Q,R,S int32
var T,u,U,V,W,X,v,Y,Z,aa,j,ab,ac,ad,a3,r int32
var ae,af,w,x,ag,ah,ai,aj,ak,c,al,f,am,an,y,a4 int32
var a5,ao,ap,a6,aq,a7,a8,a9,ba,ar,as,bb,at,bc,bd,be int32
var au,bf,bg,av,k,aw,bh,ax,bi,ay,bj,bk,az,bl,bm,bn int32
var s,z,bo,l,bp,aA,bq,br,bs,bt,bu,e,aB,bv,aC,aD int32
var bw,bx,by,aE,bz,bA,bB,bC,bD,A,bE,aF,aG,B,bF int32
var bG,bH,bI,bJ int64
_,_,_,_=bd,bu,bw,bA
aH=m.G0
aI=m.G4
if aH-aI<65536{goto n
}
aJ=m.G0
m.G0=aJ-32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
aK= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=aK
d= *_i32(a,uint32(b)+12)
aL=int32(*_u8(a,uint32(d)+5))
if aL&8==0{goto f
}
Fn12067(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *(*int32)(unsafe.Add(a,_consts[0]))
if aN==0{goto f
}
aO=int32(*_u8(a,uint32(b)+26))
if aO&64==0{goto c
}
C= *_i32(a,uint32(b)+12)
n=C-48
aP= *_i32(a,uint32(n))
D=aP-1
*_i32(a,uint32(n))=D
if D==0{goto o
}
aR= *_i32(a,uint32(C-44))
if aR&-1008!=0{goto c
}
Fn13207(m,n)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c:aT=int32(*_u8(a,uint32(l1)+27))
if aT&6==0{goto g
}
aU= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aU)+8)=0
g:av= *_i32(a,uint32(b)+28)
if av!=0{goto p
}
q:bl=int32(*_u8(a,uint32(b)+27))
if bl&8==0{s=l0
z=l1
goto h
}
bm= *_i32(a,uint32(b)+44)
Fn12107(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
s=l0
z=l1
h:bo=int32(*_u8(a,uint32(b)+26))
if bo&32==0{goto d
}
l= *_i32(a,uint32(b)+16)
bp= *_i32(a,uint32(l))
aA=bp-1
*_i32(a,uint32(l))=aA
if aA==0{goto r
}
br= *_i32(a,uint32(l)+4)
if br&-1008!=0{goto d
}
Fn13207(m,l)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
d:bt=int32(*_u8(a,uint32(b)+26))
if bt&4!=0{goto s
}
*(*int32)(unsafe.Add(a,_consts[39]))=b
b:bD= *(*int32)(unsafe.Add(a,_consts[0]))
if bD!=0{goto t
}
aG=z+28
u:B=aG
i:bF=m.G0
m.G0=bF+32
return B
n:base.Wasm_trap_unreachable()
for{}
f:aV=int32(*_u8(a,uint32(d)))
if aV==2{goto v
}
*(*int32)(unsafe.Add(a,_consts[40]))=b
*_i32(a,uint32(b)+32)=l0
ba= *_i32(a,uint32(l1)+12)
ar=l0+ba
*_i32(a,uint32(ar)+8)=1
as= *(*int32)(unsafe.Add(a,_consts[41]))
if as!=0{goto w
}
bb= *_i32(a,uint32(d)+56)
at=bb
x:m.T0[at].(func(*base.Module,int32,int32))(m,b,ar)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=27830836
be= *(*int32)(unsafe.Add(a,_consts[42]))
au=be-1
*(*int32)(unsafe.Add(a,_consts[42]))=au
if au==0{goto y
}
z:bf=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if bf==1{goto A
}
B: *(*int32)(unsafe.Add(a,_consts[40]))=l0
goto g
a:return 0
o:Fn13596(m,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto c
v:aW= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+4)=0
E= *_i32(a,uint32(d)+68)
*_i32(a,uint32(b))=E
*_i32(a,uint32(b)+8)=l0+aW
F= *_i32(a,uint32(d)+4)
g= *_i32(a,uint32(b)+28)
aX= *_i32(a,uint32(d)+20)
if uint32(aX)<uint32(g){goto C
}
if F&256!=0{goto e
}
*_i32(a,uint32(b))=E+g*28
e:r= *_i32(a,uint32(d)+60)
if uint32(r)<=uint32(g){goto j
}
ae=b+g<<4+48
af=r-g
w=af&7
if w!=0{goto D
}
aj=ae
ak=af
E:if 4294967288<uint32(g-r){goto j
}
c=aj
al=ak
F:f=0
*_i32(a,uint32(c+120))=f
*_i32(a,uint32(c+104))=f
*_i32(a,uint32(c+88))=f
*_i32(a,uint32(c+72))=f
*_i32(a,uint32(c+56))=f
*_i32(a,uint32(c+40))=f
*_i32(a,uint32(c+24))=f
am=8
*_i32(a,uint32(c+am))=f
an=al-am
if an!=0{c=c+128
al=an
goto F
}
j:y= *_i32(a,uint32(d)+36)
if y&1!=0{goto G
}
ao=y
H: *(*int32)(unsafe.Add(a,_consts[40]))=b
*_i32(a,uint32(b)+40)=ao
ap= *(*int32)(unsafe.Add(a,_consts[44]))
if ap==8755{goto I
}
aq= *_i32(a,uint32(b)+32)
a7= *_i32(a,uint32(aq))
a8= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=a8|131072
m.T0[ap].(func(*base.Module,int32))(m,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
s=aq
z=a7
goto h
C:if F&262144!=0{goto e
}
o= *_i32(a,uint32(b)+28)
p= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(p)+20)
aY=int32(*_u8(a,uint32(p)+5))
if aY&1==0{goto J
}
K:G=o<<4
a0= *_i32(a,uint32(p)+44)
a1= *_i32(a,uint32(p)+60)
H=a0+a1
if i==H{goto L
}
K=b+G
L=(H-i)<<4
if i+1==o{goto M
}
N=o-i
h=K
O=0
P=N& -2
N:q=h+L
Q=40
R=h+Q
S= *_i32(a,uint32(R))
*_i32(a,uint32(q+Q))=S
T=0
*_i32(a,uint32(R))=T
u=32
bG= *_i64(a,uint32(h+u))
*_i64(a,uint32(q+u))=bG
U=24
V=h+U
W= *_i32(a,uint32(V))
*_i32(a,uint32(q+U))=W
X=16
bH= *_i64(a,uint32(h+X))
*_i64(a,uint32(q+X))=bH
*_i32(a,uint32(V))=T
v=W|(O|S)
Y=h-u
Z=P-2
if Z!=0{h=Y
O=v
P=Z
goto N
}
if N&1==0{ad=v
goto O
}
aa=v
j=Y+32
P:ab=L+j
ac= *_i32(a,uint32(j)+8)
*_i32(a,uint32(ab)+8)=ac
bI= *_i64(a,uint32(j))
*_i64(a,uint32(ab))=bI
*_i32(a,uint32(j)+8)=0
ad=aa|ac
O:if ad&65280==0{goto k
}
Q:a3= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=a3|524288
k:goto e
J:aZ= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aZ+i*28
goto K
L:t=b+G+41
I=i-o
R:a2=int32(*_u8(a,uint32(t)))
if a2!=0{goto Q
}
J=I+1
if J!=0{t=t-16
I=J
goto R
}
goto k
M:aa=0
j=K+32
goto P
D:x=ae
ag=w
S: *_i32(a,uint32(x+8))=0
ah=x+16
ai=ag-1
if ai!=0{x=ah
ag=ai
goto S
}
aj=ah
ak=r-g-w
goto E
G:a4= *(*int32)(unsafe.Add(a,_consts[2]))
a5= *_i32(a,uint32(a4+y))
ao=a5
goto H
I:a6= *_i32(a,uint32(b))
B=a6|1
goto i
w:at=as
goto x
y: *(*int32)(unsafe.Add(a,_consts[42]))=65536
m.Gophper.Yield(m)
a=m.M
goto z
A:Fn12099(m,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto B
p:k=b+48
aw=av
T:bh=int32(*_u8(a,uint32(k+9)))
if bh==0{goto l
}
ax= *_i32(a,uint32(k))
bi= *_i32(a,uint32(ax))
ay=bi-1
*_i32(a,uint32(ax))=ay
if ay!=0{goto l
}
bj= *_i32(a,uint32(k))
Fn13802(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
l:az=aw-1
if az!=0{k=k+16
aw=az
goto T
}
goto q
r:Fn13596(m,l)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto d
s:bu=28089384
e= *(*int32)(unsafe.Add(a,_consts[45]))
aB= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[45]))=aB
bJ= *_i64(a,uint32(aB))
*(*int64)(unsafe.Add(a,_consts[39]))=bJ
bv= *_i32(a,uint32(e)+4)
aC=bv-e
if aC==16384{goto U
}
aE= *(*int32)(unsafe.Add(a,_consts[46]))
if 31<uint32(aE){goto m
}
bz= *(*int32)(unsafe.Add(a,_consts[47]))
if aC!=bz{goto m
}
bA=28090640
bB= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(e)+8)=bB
*(*int32)(unsafe.Add(a,_consts[46]))=aE+1
*(*int32)(unsafe.Add(a,_consts[48]))=e
goto b
U:aD= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(aD)<=31{goto V
}
Fn11415(m,e)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
V:bw=28090648
bx= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(e)+8)=bx
*(*int32)(unsafe.Add(a,_consts[49]))=aD+1
*(*int32)(unsafe.Add(a,_consts[50]))=e
goto b
m:Fn11415(m,e)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto b
t:A= *_i32(a,uint32(s))
bE=int32(*_u8(a,uint32(A)+24))
if bE==149{aG=A
goto u
}
*(*int32)(unsafe.Add(a,_consts[51]))=A
aF=28089832
*_i32(a,uint32(s))=aF
B=aF
goto i
}
func Fn12619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aB,aC,aD,c,aE,b,E,k,F,G,i,r,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,j,s,aP,aQ,aR,g,aS,aT,aU,aV int32
var ab,H,aW,aX,d,aY,aZ,a0,a1,ac,I,a2,J,a3,a4,w int32
var K,a5,a6,a7,x,a8,a9,ba,t,bb,ad,bc,bd,l,be,bf int32
var bg,bh,bi,ae,bj,bk,bl,bm,n,f,af,bn,bo,o,ag,h int32
var L,y,bp,N,O,u,ah,P,ai,aj,ak,Q,bq,al,am,an int32
var br,p,bs,bt,bu,bv,e,R,bw,ao,S,ap,z,A,aq,bx int32
var by,ar,T,as,U,B,bz,bA,bB,bC,at,bD,au,bE,av,aw int32
var C,bF,ax,V,bG,bH,W,v int32
var bI,bJ,bK,ay,X,az,Y,D,bL,aA,bM,bN,Z,bO,q,bP int64
var bQ,bR,aa int64
_,_=bI,bM
aB=m.G0
aC=m.G4
if aB-aC<65536{goto v
}
aD=m.G0
c=aD-48
m.G0=c
aE= *_i32(a,uint32(l3)+12)
b=l4+aE
E=int32(*_u8(a,uint32(l0)+8))
if E!=7{goto w
}
i=l0
x:r= *_i32(a,uint32(i))
aF= *_i32(a,uint32(r))
if uint32(aF)<2{n=i
goto c
}
aG=Fn13279(m,r)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=aG
aI=int32(*_u8(a,uint32(r)+4))
if aI&64!=0{n=i
goto c
}
aJ= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aJ-1
n=i
c:f= *_i32(a,uint32(n))
if l1==0{goto y
}
o=l1
z:ag=int32(*_u8(a,uint32(o)+8))
if ag!=4{goto A
}
bK= *_i64(a,uint32(o))
*_i64(a,uint32(c)+40)=bK
j:q= *_i64(a,uint32(c)+40)
bB=int32(*_u8(a,uint32(f)+8))
if bB&4!=0{goto B
}
au= *_i32(a,uint32(f)+16)
bE= *_i32(a,uint32(f)+12)
av= *_i32(a,uint32(au+(bE|base.I32_wrap_i64(q))<<2))
if av!= -1{goto C
}
k:V=0
D:if V!=0{v=V
goto d
}
bR= *_i64(a,uint32(c)+40)
aa=bR
l:bG=Fn12072(m,f,aa)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
W=bG
E:if W!=0{v=W
goto d
}
F: *_i32(a,uint32(b)+8)=1
b:m.G0=c+48
return
v:base.Wasm_trap_unreachable()
for{}
m:if s!=8{goto G
}
g= *_i32(a,uint32(j))
aS= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aS+1
if l1==0{goto n
}
aT=int32(*_u8(a,uint32(l1)+8))
if aT!=0{goto n
}
Fn12086(m,l4)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
H=28089048
o:aW= *_i32(a,uint32(g)+20)
aX= *_i32(a,uint32(aW)+28)
d=m.T0[aX].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,H,2,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if d==28089048{goto H
}
if d==0{goto p
}
ac=int32(*_u8(a,uint32(d)+8))
switch ac{case 0:goto p
default:case 10:goto I
}
if d==b{w=d
K=ac
goto q
}
I= *_i32(a,uint32(d))
a2= *_i32(a,uint32(d)+4)
J= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=J
*_i32(a,uint32(b)+4)=a2
*_i32(a,uint32(b))=I
if J&65280==0{w=b
K=J
goto q
}
a3= *_i32(a,uint32(I))
*_i32(a,uint32(I))=a3+1
a4=int32(*_u8(a,uint32(b)+8))
w=b
K=a4
q:if K&255==8{t=w
goto g
}
a5= *_i32(a,uint32(g)+16)
a6= *_i32(a,uint32(a5)+4)
*_i32(a,uint32(c)+16)=a6
Fn13870(m,8,8523155,c+16)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
t=w
g:if t==b{goto h
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=t
h:bb= *_i32(a,uint32(g))
ad=bb-1
*_i32(a,uint32(g))=ad
if ad!=0{goto b
}
Fn13596(m,g)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
J:if 2<uint32(G){j=F
s=G
goto m
}
aK= *_i32(a,uint32(k)+24)
if aK==0{goto r
}
aL=Fn12087(m,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto r
}
*_i32(a,uint32(b)+8)=0
goto b
w:if E!=10{j=l0
s=E
goto m
}
k= *_i32(a,uint32(l0))
F=k+8
G=int32(*_u8(a,uint32(k)+16))
if G!=7{goto J
}
i=F
goto x
a:return
r:aN=Fn13254(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(k)+16)=775
*_i32(a,uint32(k)+8)=aN
n=F
goto c
K:if uint32(s)<=2{goto L
}
Fn12279(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
G:if s!=6{goto K
}
if l1==0{goto M
}
bI=Fn13168(m,l1,2,l4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn12066(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
N: *_i32(a,uint32(b)+8)=0
goto b
M:Fn12288(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto N
n:if l2!=1{H=l1
goto o
}
aV= *_i32(a,uint32(l1)+12)
if aV==1{goto O
}
ab=0
P:H=l1+ab
goto o
O:ab=16
goto P
H:aZ= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+8)=1
a0= *_i32(a,uint32(aZ)+4)
*_i32(a,uint32(c))=a0
Fn13870(m,8,8523155,c)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto h
p: *_i32(a,uint32(b)+8)=0
goto h
I:x= *_i32(a,uint32(d))
a8= *_i32(a,uint32(x))
if a8!=1{t=d
goto g
}
bJ= *_i64(a,uint32(x)+8)
a9= *_i32(a,uint32(x)+16)
*_i32(a,uint32(d)+8)=a9
*_i64(a,uint32(d))=bJ
Fn11458(m,x)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
t=d
goto g
L:if s==0{goto Q
}
R:l=Fn13254(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(j))=l
bf=int32(*_u8(a,uint32(j)+8))
*_i32(a,uint32(j)+8)=775
if bf!=2{n=j
goto c
}
bg= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bg+1
Fn13870(m,8192,9041323,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(l))
ae=bi-1
*_i32(a,uint32(l))=ae
if ae!=0{n=j
goto c
}
Fn13315(m,l)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if l1==0{goto s
}
bk=int32(*_u8(a,uint32(l1)+8))
if bk!=0{goto s
}
Fn12086(m,l4)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
s: *_i32(a,uint32(b)+8)=1
goto b
Q:Fn12084(m,l4)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto R
d: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=v
goto b
y:af=Fn13301(m,f,28089048)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if af!=0{v=af
goto d
}
Fn12079(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
e:aA= *_i64(a,uint32(e)+8)
if aA==0{goto S
}
Z=aA
T:R= *_i32(a,uint32(f)+16)
bw= *_i32(a,uint32(f)+12)
ao= *_i32(a,uint32(R+(bw|base.I32_wrap_i64(Z))<<2))
if ao== -1{goto U
}
S=ao+R
ap= *_i32(a,uint32(S)+24)
if ap==e{U=S
goto t
}
z=S
A=ap
V:bO= *_i64(a,uint32(z)+16)
if bO!=Z{goto i
}
if A==0{goto i
}
aq= *_i32(a,uint32(A)+16)
bx= *_i32(a,uint32(e)+16)
if aq!=bx{goto i
}
by=Fn37983(m,A+20,e+20,aq)
a=m.M
if by==0{U=z
goto t
}
i:ar= *_i32(a,uint32(z)+12)
if ar== -1{goto W
}
T=ar+R
as= *_i32(a,uint32(T)+24)
if as!=e{z=T
A=as
goto V
}
U=T
t:B=U
u:if B!=0{v=B
goto d
}
bz=Fn12074(m,f,e)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
W=bz
goto E
X:bt=Fn12083(m,f,o,c+32,l4)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
switch bt-4{case 0:goto Y
default:goto F
case 2:goto Z
}
aa:goto X
ab:bs= *_i32(a,uint32(o))
o=bs+8
goto z
ac:h= *_i32(a,uint32(o))
L=int32(*_i8(a,uint32(h)+20))
if 57<L{e=h
goto e
}
y= *_i32(a,uint32(h)+16)
if L<=47{goto ad
}
ae:N=h+20
O=c+40
u=0
ah=int32(*_u8(a,uint32(N)))
P=base.B2i32(ah==45)
ai=N+P
ay=int64(*_i8(a,uint32(ai)))
if base.B2i32(1<uint32(y))&base.B2i32(ay==48)!=0{p=u
goto f
}
if 19<y-P{p=u
goto f
}
X=ay-48
*_i64(a,uint32(O))=X
if ah==45{goto af
}
aj=1
ag:if y!=aj{goto ah
}
D=X
ai:br=int32(*_u8(a,uint32(N)))
if br==45{goto aj
}
if D<0{p=u
goto f
}
ak:p=1
f:if p!=0{goto j
}
e=h
goto e
A:switch ag-6{case 0:goto ac
default:goto aa
case 4:goto ab
}
ad:if L!=45{e=h
goto e
}
bp=int32(*_u8(a,uint32(h)+21))
if uint32((bp-58)&255)<246{e=h
goto e
}
goto ae
af:aj=2
goto ag
ah:ak=P^ -1+y
az=X
Q=ai+1
al:bq=int32(*_u8(a,uint32(Q)))
al=bq-48
if 9<uint32(al&255){p=u
goto f
}
Y=az*10+base.I64_extend_i32_u(al)&255
*_i64(a,uint32(O))=Y
am=1
an=ak-am
if an!=0{ak=an
az=Y
Q=Q+am
goto al
}
D=Y
goto ai
aj:if D-1<0{p=u
goto f
}
*_i64(a,uint32(O))=0-D
goto ak
Y:bL= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+40)=bL
goto j
Z:bv= *_i32(a,uint32(c)+32)
e=bv
goto e
S:bM=Fn13772(m,e)
a=m.M
bN= *_i64(a,uint32(e)+8)
Z=bN
goto T
U:B=0
goto u
W:B=0
goto u
B:bP=int64(*_u32(a,uint32(f)+20))
if uint64(bP)<=uint64(q){aa=q
goto l
}
bC= *_i32(a,uint32(f)+16)
at=bC+base.I32_wrap_i64(q)<<4
bD=int32(*_u8(a,uint32(at)+8))
if bD==0{aa=q
goto l
}
v=at
goto d
C:aw=av
am:C=aw+au
bQ= *_i64(a,uint32(C)+16)
if bQ!=q{goto an
}
bF= *_i32(a,uint32(C)+24)
if bF==0{V=C
goto D
}
an:ax= *_i32(a,uint32(C)+12)
if ax!= -1{aw=ax
goto am
}
goto k
goto k
}
func Fn12791(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aY,l,aZ,i,a0,p,W,X,Y,a1,Z,b,aa,ab,a2,a3 int32
var ac,a4,ad,a5,ae,af,q,a6,ag,y,z,d,A,r,a7,B int32
var C,n,ah,D,ai,aj,ak,E,a8,al,am,an,a9,j,ao,ba int32
var bb,ap,bc,aq,bd,ar,as,s,be,at,F,G,bf,bg,bh,H int32
var bi,au,I,av,t,u,aw,bj,bk,ax,J,ay,K,L,g,az int32
var bl,N,aA,bm,bn,k,bo,O,bp,aB,bq,aC,br,bs,aD,bt int32
var aE,bu,bv,aF,aG,bw,bx,by,aH,aI,bz,e,aJ,bA,aK,aL int32
var P,bB,bC,bD,bE,bF,bG,bH,bI,bJ,f,bK,Q,bL,bM,bN int32
var bO,bP,h,bQ,R,bR,aM,bS,aN,bT,bU,bV,bW,aO,bX,aP int32
var bY,bZ,aQ,aR,b0,b1,b2,aS,aT,b3,v,b4,b5,c int32
var o,b6,b7,aU,S,aV,T,w,x,b8,b9,aW,ca,cb,U,cc int64
var cd,ce int64
var V,cf,aX float64
_,_,_,_,_=bu,bx,bY,b1,ca
aY=m.G0
l=aY-16
m.G0=l
*_i32(a,uint32(l0))=l1
aZ= *_i32(a,uint32(l1)+8)
i=l0+aZ
a0= *_i32(a,uint32(l1)+4)
p=l0+a0
W=int32(*_u8(a,uint32(p)+8))
if W!=7{goto w
}
Z=p
x:b= *_i32(a,uint32(Z))
aa=int32(*_u8(a,uint32(i)+8))
if aa!=6{goto y
}
d= *_i32(a,uint32(i))
A=int32(*_i8(a,uint32(d)+20))
if 57<A{goto f
}
r= *_i32(a,uint32(d)+16)
if A<=47{goto z
}
A:B=d+20
C=l+8
n=0
ah=int32(*_u8(a,uint32(B)))
D=base.B2i32(ah==45)
ai=B+D
aU=int64(*_i8(a,uint32(ai)))
if base.B2i32(1<uint32(r))&base.B2i32(aU==48)!=0{j=n
goto d
}
if 19<r-D{j=n
goto d
}
S=aU-48
*_i64(a,uint32(C))=S
if ah==45{goto B
}
aj=1
C:if r!=aj{goto D
}
w=S
E:a9=int32(*_u8(a,uint32(B)))
if a9==45{goto F
}
if w<0{j=n
goto d
}
G:j=1
d:if j==0{goto f
}
x= *_i64(a,uint32(l)+8)
ao=0
ba=int32(*_u8(a,uint32(b)+8))
if ba&4!=0{goto H
}
aq= *_i32(a,uint32(b)+16)
bd= *_i32(a,uint32(b)+12)
ar= *_i32(a,uint32(aq+(bd|base.I32_wrap_i64(x))<<2))
if ar== -1{F=ao
goto i
}
as=ar
I:s=as+aq
b9= *_i64(a,uint32(s)+16)
if b9!=x{goto n
}
be= *_i32(a,uint32(s)+24)
if be!=0{goto n
}
G=s
o:g=G
j:az=1
bl=int32(*_u8(a,uint32(l1)+16))
if bl&az==0{goto J
}
if g==0{h=az
goto e
}
e=g
K:aJ=int32(*_u8(a,uint32(e)+8))
if aJ!=10{goto L
}
bK= *_i32(a,uint32(e))
e=bK+8
goto K
a:m.G0=l+16
return c
g:b4=Fn12112(m,l0,v)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
c=b4
goto a
e:bQ= *_i32(a,uint32(l1)+8)
R=l0+bQ
bR=int32(*_u8(a,uint32(R)+9))
if bR==0{goto p
}
aM= *_i32(a,uint32(R))
bS= *_i32(a,uint32(aM))
aN=bS-1
*_i32(a,uint32(aM))=aN
if aN!=0{goto p
}
bT= *_i32(a,uint32(R))
Fn13802(m,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
p:bV= *(*int32)(unsafe.Add(a,_consts[0]))
if bV!=0{goto M
}
aO=int32(*_u8(a,uint32(l1)+27))
if aO!=18{goto N
}
if h!=0{goto O
}
bY=27830836
bZ= *(*int32)(unsafe.Add(a,_consts[42]))
aQ=bZ-1
*(*int32)(unsafe.Add(a,_consts[42]))=aQ
aR= *_i32(a,uint32(l1)+36)
if aQ==0{goto P
}
Q:b0=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if b0==1{v=aR
goto g
}
c=aR
goto a
q:bL=int32(*_u8(a,uint32(l1)+16))
if bL&1==0{goto R
}
bO=Fn12784(m,Q,i,l0)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
h=bO
goto e
w:if W!=10{Q=p
goto q
}
X= *_i32(a,uint32(p))
Y=X+8
a1=int32(*_u8(a,uint32(X)+16))
if a1!=7{Q=Y
goto q
}
Z=Y
goto x
f:aW= *_i64(a,uint32(d)+8)
if aW==0{goto S
}
U=aW
T:H= *_i32(a,uint32(b)+16)
bi= *_i32(a,uint32(b)+12)
au= *_i32(a,uint32(H+(bi|base.I32_wrap_i64(U))<<2))
if au== -1{goto U
}
I=au+H
av= *_i32(a,uint32(I)+24)
if av==d{K=I
goto r
}
t=I
u=av
V:cc= *_i64(a,uint32(t)+16)
if cc!=U{goto k
}
if u==0{goto k
}
aw= *_i32(a,uint32(u)+16)
bj= *_i32(a,uint32(d)+16)
if aw!=bj{goto k
}
bk=Fn37983(m,u+20,d+20,aw)
a=m.M
if bk==0{K=t
goto r
}
k:ax= *_i32(a,uint32(t)+12)
if ax== -1{goto W
}
J=ax+H
ay= *_i32(a,uint32(J)+24)
if ay!=d{t=J
u=ay
goto V
}
K=J
r:L=K
s:g=L
goto j
X:bf=Fn12782(m,b,i,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
bh= *(*int32)(unsafe.Add(a,_consts[0]))
if bh==0{g=bf
goto j
}
h=0
goto e
y:if aa!=4{goto X
}
o= *_i64(a,uint32(i))
*_i64(a,uint32(l)+8)=o
ab=0
a2=int32(*_u8(a,uint32(b)+8))
if a2&4!=0{goto Y
}
ad= *_i32(a,uint32(b)+16)
a5= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(ad+(a5|base.I32_wrap_i64(o))<<2))
if ae== -1{y=ab
goto l
}
af=ae
Z:q=af+ad
b7= *_i64(a,uint32(q)+16)
if b7!=o{goto t
}
a6= *_i32(a,uint32(q)+24)
if a6!=0{goto t
}
z=q
u:g=z
goto j
l:z=y
goto u
Y:b6=int64(*_u32(a,uint32(b)+20))
if uint64(o)<uint64(b6){goto aa
}
ab:z=0
goto u
aa:a3= *_i32(a,uint32(b)+16)
ac=a3+base.I32_wrap_i64(o)<<4
a4=int32(*_u8(a,uint32(ac)+8))
if a4!=0{y=ac
goto l
}
goto ab
ac:y=ab
goto l
t:ag= *_i32(a,uint32(q)+12)
if ag!= -1{af=ag
goto Z
}
goto ac
z:if A!=45{goto f
}
a7=int32(*_u8(a,uint32(d)+21))
if uint32((a7-58)&255)<246{goto f
}
goto A
B:aj=2
goto C
D:ak=D^ -1+r
aV=S
E=ai+1
ad:a8=int32(*_u8(a,uint32(E)))
al=a8-48
if 9<uint32(al&255){j=n
goto d
}
T=aV*10+base.I64_extend_i32_u(al)&255
*_i64(a,uint32(C))=T
am=1
an=ak-am
if an!=0{ak=an
aV=T
E=E+am
goto ad
}
w=T
goto E
F:if w-1<0{j=n
goto d
}
*_i64(a,uint32(C))=0-w
goto G
i:G=F
goto o
H:b8=int64(*_u32(a,uint32(b)+20))
if uint64(x)<uint64(b8){goto ae
}
af:G=0
goto o
ae:bb= *_i32(a,uint32(b)+16)
ap=bb+base.I32_wrap_i64(x)<<4
bc=int32(*_u8(a,uint32(ap)+8))
if bc!=0{F=ap
goto i
}
goto af
ag:F=ao
goto i
n:at= *_i32(a,uint32(s)+12)
if at!= -1{as=at
goto I
}
goto ag
b:return 0
S:ca=Fn13772(m,d)
a=m.M
cb= *_i64(a,uint32(d)+8)
U=cb
goto T
U:L=0
goto s
W:L=0
goto s
J:N=0
if g==N{k=N
goto m
}
aA=int32(*_u8(a,uint32(g)+8))
if uint32(aA)<2{k=N
goto m
}
if aA!=10{k=1
goto m
}
bm= *_i32(a,uint32(g))
bn=int32(*_u8(a,uint32(bm)+16))
k=base.B2i32(bn!=1)
m:bo= *_i32(a,uint32(l1)+8)
O=l0+bo
bp=int32(*_u8(a,uint32(O)+9))
if bp==0{goto v
}
aB= *_i32(a,uint32(O))
bq= *_i32(a,uint32(aB))
aC=bq-1
*_i32(a,uint32(aB))=aC
if aC!=0{goto v
}
br= *_i32(a,uint32(O))
Fn13802(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
v:aD=int32(*_u8(a,uint32(l1)+27))
if aD!=18{goto ah
}
if k!=0{goto ai
}
bu=27830836
bv= *(*int32)(unsafe.Add(a,_consts[42]))
aF=bv-1
*(*int32)(unsafe.Add(a,_consts[42]))=aF
aG= *_i32(a,uint32(l1)+36)
if aF==0{goto aj
}
ak:bw=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if bw==1{v=aG
goto g
}
c=aG
goto a
al:if k==0{goto am
}
bx=27830836
by= *(*int32)(unsafe.Add(a,_consts[42]))
aH=by-1
*(*int32)(unsafe.Add(a,_consts[42]))=aH
aI= *_i32(a,uint32(l1)+36)
if aH==0{goto an
}
ao:bz=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if bz==1{v=aI
goto g
}
c=aI
goto a
ah:if aD==34{goto al
}
bt= *_i32(a,uint32(l1)+12)
if k!=0{goto ap
}
aE=2
aq: *_i32(a,uint32(l0+bt)+8)=aE
c=l1+28
goto a
ap:aE=3
goto aq
ai:c=l1+56
goto a
aj: *(*int32)(unsafe.Add(a,_consts[42]))=65536
m.Gophper.Yield(m)
a=m.M
goto ak
am:c=l1+56
goto a
an: *(*int32)(unsafe.Add(a,_consts[42]))=65536
m.Gophper.Yield(m)
a=m.M
goto ao
L:switch aJ-3{case 0:goto h
case 1:goto ar
case 2:goto as
case 3:goto at
case 4:goto au
case 5:goto av
case 6:goto aw
default:}
ax:f=0
c:h=f^1
goto e
aw:bJ= *_i32(a,uint32(e))
ce= *_i64(a,uint32(bJ)+8)
f=base.B2i32(ce!=0)
goto c
av:bE= *_i32(a,uint32(e))
bF= *_i32(a,uint32(bE)+20)
bG= *_i32(a,uint32(bF)+72)
if bG==3658{goto ay
}
bH=Fn13669(m,e)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
f=bH
goto c
au:bC= *_i32(a,uint32(e))
bD= *_i32(a,uint32(bC)+24)
f=base.B2i32(bD!=0)
goto c
h:f=1
goto c
at:aK= *_i32(a,uint32(e))
aL= *_i32(a,uint32(aK)+16)
if 1<uint32(aL){goto h
}
P=0
if aL==P{f=P
goto c
}
bB=int32(*_u8(a,uint32(aK)+20))
if bB==48{f=P
goto c
}
goto h
as:V= *_f64(a,uint32(e))
if base.F64_ne(V,V)!=0{goto az
}
aX=V
aA:if base.F64_ne(aX,float64(0))!=0{goto h
}
goto ax
ar:cd= *_i64(a,uint32(e))
f=base.B2i32(cd!=0)
goto c
az:Fn13644(m,18)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
cf= *_f64(a,uint32(e))
aX=cf
goto aA
ay:f=1
goto c
R:bM=Fn12783(m,Q,i,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
h=bM
goto e
M:bW= *_i32(a,uint32(l0))
c=bW
goto a
aB:if h==0{goto aC
}
b1=27830836
b2= *(*int32)(unsafe.Add(a,_consts[42]))
aS=b2-1
*(*int32)(unsafe.Add(a,_consts[42]))=aS
aT= *_i32(a,uint32(l1)+36)
if aS==0{goto aD
}
aE:b3=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if b3!=1{c=aT
goto a
}
v=aT
goto g
N:if aO==34{goto aB
}
bX= *_i32(a,uint32(l1)+12)
if h!=0{goto aF
}
aP=2
aG: *_i32(a,uint32(l0+bX)+8)=aP
c=l1+28
goto a
aF:aP=3
goto aG
O:c=l1+56
goto a
P: *(*int32)(unsafe.Add(a,_consts[42]))=65536
m.Gophper.Yield(m)
a=m.M
goto Q
aC:c=l1+56
goto a
aD: *(*int32)(unsafe.Add(a,_consts[42]))=65536
m.Gophper.Yield(m)
a=m.M
goto aE
}
func Fn13964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,w,d,at,au,av,L,N,x,O,j,aw,ax,P,p,ay int32
var Q,b,c,R,S,T,U,f,V,y,q,W,z,az,aA,A int32
var B,aB,aC,X,C,Y,k,aD,aE,Z,r,aF,aa,ab,ac,ad int32
var D,ae,l,af,aG,ag,aH,aI,aJ,n,aK,ah,aL,ai,s,E int32
var aj,aM,e,i,ak,al,aN,F,am,an,aO,t,ao,u,aP,ap int32
var g,aQ,aq,G,ar,aR,aS,o,aT,H,aU,as,v,I,J,K int32
_=aP
h=l1
w=0
if l3<=w{goto h
}
d= *_i32(a,uint32(l0)+36)
if d==0{b=w
goto d
}
at=int32(*_u8(a,uint32(d)+1))
if at==h{goto i
}
au=0
*_u8(a,uint32(d)+7)=uint8(au)
av=1
*_u8(a,uint32(d))=uint8(av)
L= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(d)+3)=uint8(L)
N= *_i32(a,uint32(l0)+40)
x=8
O=d+x
j=N-O
*_u8(a,uint32(d)+5)=uint8(j)
aw=int32(uint32(L)>>(uint(x)%32))
*_u8(a,uint32(d)+2)=uint8(aw)
ax=int32(uint32(j)>>(uint(x)%32))
*_u8(a,uint32(d)+4)=uint8(ax)
P=(j+7)& -8
p=P-j
*_u8(a,uint32(d)+6)=uint8(p)
if j!=P{goto j
}
Q=N
k: *_i32(a,uint32(l0)+36)=0
*_i32(a,uint32(l0)+40)=p+Q
b=w
d:c= *_i32(a,uint32(l0)+40)
R=l0-c
S=R+8228
T=0
if T<S{goto l
}
U=T
m:if b!=0{goto n
}
f=U
o:if l3<f{goto p
}
q=l3-f
if q<=8183{goto q
}
if b!=0{goto r
}
ac=c
s:ad=0
if 65536<=uint32(l3){goto t
}
e=ac
i=l3
ak=ad
u:al=0
*_u8(a,uint32(e)+7)=uint8(al)
*_u8(a,uint32(e)+1)=uint8(h)
aN=1
*_u8(a,uint32(e))=uint8(aN)
F=8
am=e+F
*_i32(a,uint32(l0)+40)=am
an= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(e)+3)=uint8(an)
aO=int32(uint32(an)>>(uint(F)%32))
*_u8(a,uint32(e)+2)=uint8(aO)
t=(i+7)& -8
ao=i-t
u=ao+F
aP=base.B2i32(i==t)
if i==t{goto v
}
ap=u
w:g=i-ap
*_u8(a,uint32(e)+5)=uint8(g)
aQ=int32(uint32(g)>>8)
*_u8(a,uint32(e)+4)=uint8(aQ)
aq=(g+7)& -8
G=aq-g
*_u8(a,uint32(e)+6)=uint8(G)
if g==aq{goto e
}
if G==0{goto e
}
base.MemoryFill(m,g+am,int32(0),G)
e:ar=0
*_i32(a,uint32(l0)+36)=ar
aR=Fn13963(m,l0,ar)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto b
}
o=0
x: *(*int32)(unsafe.Add(a,_consts[15]))=0
aT= *_i32(a,uint32(l0)+8)
H=Fn14037(m,aT,o+(l2+ak),g-o)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if 0<H{goto y
}
as= *(*int32)(unsafe.Add(a,_consts[15]))
if as==27{v=o
goto f
}
if as!=0{goto z
}
v=o
f:if v!=g{o=v
goto x
}
A:if i==t{K=l3
goto c
}
I= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+36)=I
*_u8(a,uint32(I)+1)=uint8(h)
J=I+8
*_i32(a,uint32(l0)+40)=J
if u!=0{goto B
}
C: *_i32(a,uint32(l0)+40)=J+u
return l3
h:return 0
i:b=d
goto d
j:if p!=0{goto D
}
E:ay= *_i32(a,uint32(l0)+40)
Q=ay
goto k
D:base.MemoryFill(m,j+O,int32(0),p)
goto E
l:U=S
goto m
n:f=R+8236
goto o
p:if b==0{goto F
}
y=c
G:if l3!=0{goto H
}
I: *_i32(a,uint32(l0)+40)=l3+y
return l3
F: *_u8(a,uint32(c)+1)=uint8(h)
*_i32(a,uint32(l0)+36)=c
V=c+8
*_i32(a,uint32(l0)+40)=V
y=V
goto G
H:base.MemoryCopy(m,y,l2,l3)
goto I
c:return K
b:K= -1
goto c
q:if 0<f{goto J
}
K:az=Fn13963(m,l0,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto b
}
if l3<=f{K=l3
goto c
}
A= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+36)=A
*_u8(a,uint32(A)+1)=uint8(h)
B=A+8
*_i32(a,uint32(l0)+40)=B
if q!=0{goto L
}
M: *_i32(a,uint32(l0)+40)=B+q
return l3
J:if b==0{goto N
}
z=c
O:if f!=0{goto P
}
Q: *_i32(a,uint32(l0)+40)=z+f
goto K
N: *_u8(a,uint32(c)+1)=uint8(h)
*_i32(a,uint32(l0)+36)=c
W=c+8
*_i32(a,uint32(l0)+40)=W
z=W
goto O
P:base.MemoryCopy(m,z,l2,f)
goto Q
a:return 0
L:base.MemoryCopy(m,B,l2+f,q)
goto M
r:aB=0
*_u8(a,uint32(b)+7)=uint8(aB)
aC=1
*_u8(a,uint32(b))=uint8(aC)
X= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(b)+3)=uint8(X)
C=8
Y=b+C
k=c-Y
*_u8(a,uint32(b)+5)=uint8(k)
aD=int32(uint32(X)>>(uint(C)%32))
*_u8(a,uint32(b)+2)=uint8(aD)
aE=int32(uint32(k)>>(uint(C)%32))
*_u8(a,uint32(b)+4)=uint8(aE)
Z=(k+7)& -8
r=Z-k
*_u8(a,uint32(b)+6)=uint8(r)
if k!=Z{goto R
}
aa=c
S:ab=aa+r
*_i32(a,uint32(l0)+40)=ab
ac=ab
goto s
R:if r!=0{goto T
}
U:aF= *_i32(a,uint32(l0)+40)
aa=aF
goto S
T:base.MemoryFill(m,k+Y,int32(0),r)
goto U
V: *_i32(a,uint32(l0)+16)=0
goto b
t:D=ad
W:ae=0
*_i32(a,uint32(l0)+36)=ae
l= *_i32(a,uint32(l0)+40)
af= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(l)+3)=uint8(af)
*_i32(a,uint32(l)+4)=63743
*_u8(a,uint32(l)+1)=uint8(h)
aG=1
*_u8(a,uint32(l))=uint8(aG)
ag=8
*_i32(a,uint32(l0)+40)=l+ag
aH=int32(uint32(af)>>(uint(ag)%32))
*_u8(a,uint32(l)+2)=uint8(aH)
aI=Fn13963(m,l0,ae)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{goto b
}
n=0
X: *(*int32)(unsafe.Add(a,_consts[15]))=0
aK= *_i32(a,uint32(l0)+8)
ah=Fn14037(m,aK,n+(l2+D),65528-n)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if 0<ah{goto Y
}
ai= *(*int32)(unsafe.Add(a,_consts[15]))
if ai==27{s=n
goto g
}
if ai!=0{goto V
}
s=n
g:if s!=65528{n=s
goto X
}
E=D+65528
aj=l3-E
if 65535<aj{D=E
goto W
}
aM= *_i32(a,uint32(l0)+40)
e=aM
i=aj
ak=E
goto u
Y:s=n+ah
goto g
v:ap=al
goto w
z:if g==H{goto A
}
*_i32(a,uint32(l0)+16)=0
goto b
y:v=o+H
goto f
B:base.MemoryCopy(m,J,l2+l3-ao-8,u)
goto C
}
func Fn14421(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var as,L,b,c,at,au,av,q,aw,N,ax,ay,i,az,aA,aB int32
var aC,O,aD,aE,d,k,P,r,j,aF,aG,l,s,aH,t,Q int32
var u,aI,aJ,e,aK,R,v,aL,aM,aN,S,T,U,aO,f,w int32
var x,V,aP,W,aQ,y,X,aR,Y,aS,z,Z,aT,aa,aU,A int32
var ab,aV,ac,aW,B,aX,aY,ad,aZ,a0,a1,a2,n,C,a3,D int32
var ae,E,a4,a5,g,a6,af,F,a7,a8,a9,ag,ah,h,ai,G int32
var aj,ba,ak,bb,H,al,bc,am,bd,I,an,be,ao,bf,o,bg int32
var bh,bi,J,bj,bk,bl,p,bm,bn,bo,bp,ap,K,aq int32
var ar,bq,br,bs,bt int64
as=m.G0
L=16
b=as-L
m.G0=b
*_i64(a,uint32(b)+8)=0
c=Fn38022(m,L)
a=m.M
*_i32(a,uint32(b)+4)=c
if c!=0{goto h
}
*_i32(a,uint32(l0))=1
a:ap= *_i32(a,uint32(b)+4)
if ap!=0{goto i
}
j:aq=0
k:m.G0=b+16
return aq
b: *_i32(a,uint32(l3))=K
aq=1
goto k
l: *_i32(a,uint32(l0))=1
goto a
h:ar=0
*_i64(a,uint32(c)+8)=ar
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c+16
*_i64(a,uint32(c))=ar
at= *_i32(a,uint32(l0)+84)
if at==0{goto m
}
n:q= *_i32(a,uint32(l0)+76)
aw=int32(*_u8(a,uint32(q)))
if aw!=33{goto o
}
i=1
*_i32(a,uint32(l0)+76)=q+i
az=int32(*_u8(a,uint32(q)))
*_i32(a,uint32(b)+12)=c+i
*_u8(a,uint32(c))=uint8(az)
aA= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=aA+i
aB= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=aB+i
aC= *_i32(a,uint32(l0)+84)
O=aC-i
*_i32(a,uint32(l0)+84)=O
if O==0{goto p
}
q:d=b+8
k=b+12
P=l0+112
e:r= *_i32(a,uint32(l0)+76)
j=int32(*_u8(a,uint32(r)))
if uint32((j-48)&255)<10{goto c
}
if uint32((j&223-65)&255)<26{goto c
}
switch j-33{case 0:goto r
case 1,2,3,4,5,6,7,8,9,10,11:goto f
case 12:goto c
default:}
if j!=95{goto f
}
c:aF= *_i32(a,uint32(b)+8)
aG= *_i32(a,uint32(b)+12)
if uint32(aF)<=uint32(aG+5){goto s
}
f=r
w=j
t:if base.I32_extend8_s(w)<0{goto u
}
A=f
v:ab=1
*_i32(a,uint32(l0)+76)=A+ab
aV=int32(*_u8(a,uint32(A)))
ac= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ac+ab
*_u8(a,uint32(ac))=uint8(aV)
w:aW= *_i32(a,uint32(l0)+112)
B=1
*_i32(a,uint32(l0)+112)=aW+B
aX= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=aX+B
aY= *_i32(a,uint32(l0)+84)
ad=aY-B
*_i32(a,uint32(l0)+84)=ad
if ad!=0{goto e
}
aZ=Fn14412(m,l0,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto d
}
if aZ!=0{goto e
}
goto a
m:au=Fn14412(m,l0,1)
a=m.M
av=m.ExcPending
if av!=0{goto d
}
if au==0{goto a
}
goto n
d:return 0
o: *_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9581339
if l1!=0{goto x
}
N=8862236
y: *_i32(a,uint32(l0)+28)=N
bq= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+32)=bq
ax= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+40)=ax
br= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+16)=br
ay= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+24)=ay
goto a
x:N=8874694
goto y
p:aD=Fn14412(m,l0,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto d
}
if aD==0{goto a
}
goto q
f:p= *_i32(a,uint32(b)+4)
if l1==0{K=p
goto b
}
bm=int32(*_u8(a,uint32(p)))
if bm==33{goto z
}
A: *_i32(a,uint32(l0)+28)=8874664
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9581339
bs= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+32)=bs
bo= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+40)=bo
bt= *_i64(a,uint32(P))
*_i64(a,uint32(l0)+16)=bt
bp= *_i32(a,uint32(P)+8)
*_i32(a,uint32(l0)+24)=bp
goto a
r:a1= *_i32(a,uint32(b)+8)
a2= *_i32(a,uint32(b)+12)
if uint32(a2+5)<uint32(a1){o=r
goto g
}
n=b+4
C=1
a3= *_i32(a,uint32(d))
D= *_i32(a,uint32(n))
ae=(a3-D)<<(uint(C)%32)
if uint32(ae)<=uint32(C){goto B
}
E=ae
C:if D!=0{goto D
}
a5=Fn38022(m,E)
a=m.M
g=a5
E:if g==0{goto F
}
a6= *_i32(a,uint32(d))
af= *_i32(a,uint32(n))
F=a6-af
if F!=0{goto G
}
H:a7= *_i32(a,uint32(k))
*_i32(a,uint32(k))=g+(a7-af)
a8= *_i32(a,uint32(d))
a9= *_i32(a,uint32(n))
ag=1
*_i32(a,uint32(d))=g+(a8-a9)<<(uint(ag)%32)
*_i32(a,uint32(n))=g
ah=ag
I:if ah==0{goto J
}
h= *_i32(a,uint32(l0)+76)
ai=int32(*_i8(a,uint32(h)))
if 0<=ai{o=h
goto g
}
G=ai&255
if G&224!=192{goto K
}
I=h
L:an=1
*_i32(a,uint32(l0)+76)=I+an
be=int32(*_u8(a,uint32(I)))
ao= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ao+an
*_u8(a,uint32(ao))=uint8(be)
bf= *_i32(a,uint32(l0)+76)
o=bf
g: *_i32(a,uint32(l0)+76)=o+1
bg= *_i32(a,uint32(b)+12)
bh=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(bg))=uint8(bh)
M:bi= *_i32(a,uint32(l0)+112)
J=1
*_i32(a,uint32(l0)+112)=bi+J
bj= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=bj+J
bk= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=bk-J
bl= *_i32(a,uint32(b)+4)
K=bl
goto b
s:l=b+4
s=1
aH= *_i32(a,uint32(d))
t= *_i32(a,uint32(l))
Q=(aH-t)<<(uint(s)%32)
if uint32(Q)<=uint32(s){goto N
}
u=Q
O:if t!=0{goto P
}
aJ=Fn38022(m,u)
a=m.M
e=aJ
Q:if e==0{goto R
}
aK= *_i32(a,uint32(d))
R= *_i32(a,uint32(l))
v=aK-R
if v!=0{goto S
}
T:aL= *_i32(a,uint32(k))
*_i32(a,uint32(k))=e+(aL-R)
aM= *_i32(a,uint32(d))
aN= *_i32(a,uint32(l))
S=1
*_i32(a,uint32(d))=e+(aM-aN)<<(uint(S)%32)
*_i32(a,uint32(l))=e
T=S
U:if T==0{goto l
}
U= *_i32(a,uint32(l0)+76)
aO=int32(*_u8(a,uint32(U)))
f=U
w=aO
goto t
N:u=s
goto O
P:aI=Fn38025(m,t,u)
a=m.M
e=aI
goto Q
R:T=0
goto U
S:base.MemoryFill(m,e+v,int32(0),v)
goto T
u:x=w&255
if x&224!=192{goto V
}
z=f
W:Z=1
*_i32(a,uint32(l0)+76)=z+Z
aT=int32(*_u8(a,uint32(z)))
aa= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aa+Z
*_u8(a,uint32(aa))=uint8(aT)
aU= *_i32(a,uint32(l0)+76)
A=aU
goto v
V:if x&240!=224{goto X
}
y=f
Y:X=1
*_i32(a,uint32(l0)+76)=y+X
aR=int32(*_u8(a,uint32(y)))
Y= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=Y+X
*_u8(a,uint32(Y))=uint8(aR)
aS= *_i32(a,uint32(l0)+76)
z=aS
goto W
X:if x&248!=240{goto w
}
V=1
*_i32(a,uint32(l0)+76)=f+V
aP=int32(*_u8(a,uint32(f)))
W= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=W+V
*_u8(a,uint32(W))=uint8(aP)
aQ= *_i32(a,uint32(l0)+76)
y=aQ
goto Y
B:E=C
goto C
D:a4=Fn38025(m,D,E)
a=m.M
g=a4
goto E
F:ah=0
goto I
G:base.MemoryFill(m,g+F,int32(0),F)
goto H
J: *_i32(a,uint32(l0))=1
goto a
K:if G&240!=224{goto Z
}
H=h
aa:al=1
*_i32(a,uint32(l0)+76)=H+al
bc=int32(*_u8(a,uint32(H)))
am= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=am+al
*_u8(a,uint32(am))=uint8(bc)
bd= *_i32(a,uint32(l0)+76)
I=bd
goto L
Z:if G&248!=240{goto M
}
aj=1
*_i32(a,uint32(l0)+76)=h+aj
ba=int32(*_u8(a,uint32(h)))
ak= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ak+aj
*_u8(a,uint32(ak))=uint8(ba)
bb= *_i32(a,uint32(l0)+76)
H=bb
goto aa
z:bn=int32(*_u8(a,uint32(p)+1))
if bn==0{K=p
goto b
}
goto A
i:Fn38023(m,ap)
a=m.M
goto j
}
func Fn14488(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aq,i,ar,j,as,at,au,av,b,k,n,E,c,F,aw,ax int32
var ay,o,az,G,H,I,J,K,L,d,e,aA,aB,N,aC,aD int32
var p,q,r,s,O,aE,P,Q,t,R,u,l,S,T,aF,aG int32
var aH,aI,v,w,U,V,x,W,f,X,aJ,aK,aL,y,aM,Y int32
var Z,aN,aO,aa,ab,ac,aP,aQ,aR,aS,aT,ad,ae,z,af,g int32
var ag,aU,aV,aW,A,aX,ah,ai,aY,aZ,aj,B,ak,C,al,h int32
var am,a0,a1,a2,D,a3,an,ao,a4,a5,ap,a6,a7,a8,a9,ba int32
aq=m.G0
i=aq-16
m.G0=i
ar= *_i32(a,uint32(l0)+444)
j= *_i32(a,uint32(l0)+uint32(_consts[52]))
if uint32(j+l1)<uint32(ar){goto j
}
at= *_i32(a,uint32(l0)+uint32(_consts[53]))
if at!=0{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[53]))=1
*_i32(a,uint32(l0)+uint32(_consts[54]))=l1
c:au=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if au==0{b=0
goto k
}
av=Fn37997(m,9335457)
a=m.M
b=av+1
k:k=b+j
n= *_i32(a,uint32(l0)+uint32(_consts[56]))
if uint32(k)<uint32(n){goto d
}
if n!=0{goto l
}
E=256
m:c=E
n:if uint32(c)<=uint32(k){c=c<<1
goto n
}
F= *_i32(a,uint32(l0)+uint32(_consts[57]))
aw= *_i32(a,uint32(l0)+uint32(_consts[58]))
ax= *_i32(a,uint32(F))
ay= *_i32(a,uint32(ax)+4)
o=m.T0[ay].(func(*base.Module,int32,int32,int32)int32)(m,F,aw,c<<2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if o==0{goto d
}
G= *_i32(a,uint32(l0)+uint32(_consts[56]))
H=(c-G)<<2
if H!=0{goto o
}
p: *_i32(a,uint32(l0)+uint32(_consts[58]))=o
*_i32(a,uint32(l0)+uint32(_consts[56]))=c
d:if b==0{goto e
}
I=b&3
J=j<<2
K= *_i32(a,uint32(l0)+uint32(_consts[58]))
L=0
if 4<=uint32(b){goto q
}
q=L
r:r=q+9335456
s=K+(q<<2+J)
O=I
s:aE=int32(*_i8(a,uint32(r)))
*_i32(a,uint32(s))=aE
P=1
Q=O-P
if Q!=0{r=r+P
s=s+4
O=Q
goto s
}
e: *_i32(a,uint32(l0)+uint32(_consts[52]))=k
t= *_i32(a,uint32(l2)+32)
if t==0{goto f
}
R=int32(*_u8(a,uint32(t)))
if R==0{goto f
}
u=R
l=t
S=k
t:T=u&255
*_i32(a,uint32(i)+12)=T
if 0<=base.I32_extend8_s(u){goto u
}
aF=Fn14453(m,l,i+12)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0)+uint32(_consts[52]))
aI= *_i32(a,uint32(i)+12)
v=aF+l
w=aH
U=aI
v:V=w+1
x= *_i32(a,uint32(l0)+uint32(_consts[56]))
if uint32(V)<uint32(x){goto g
}
if x!=0{goto w
}
W=256
x:f=W
y:if uint32(f)<=uint32(V){f=f<<1
goto y
}
X= *_i32(a,uint32(l0)+uint32(_consts[57]))
aJ= *_i32(a,uint32(l0)+uint32(_consts[58]))
aK= *_i32(a,uint32(X))
aL= *_i32(a,uint32(aK)+4)
y=m.T0[aL].(func(*base.Module,int32,int32,int32)int32)(m,X,aJ,f<<2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if y==0{goto g
}
Y= *_i32(a,uint32(l0)+uint32(_consts[56]))
Z=(f-Y)<<2
if Z!=0{goto z
}
A: *_i32(a,uint32(l0)+uint32(_consts[58]))=y
*_i32(a,uint32(l0)+uint32(_consts[56]))=f
g:aN= *_i32(a,uint32(l0)+uint32(_consts[58]))
*_i32(a,uint32(aN+w<<2))=U
aO= *_i32(a,uint32(l0)+uint32(_consts[52]))
aa=1
ab=aO+aa
*_i32(a,uint32(l0)+uint32(_consts[52]))=ab
ac=int32(*_u8(a,uint32(v)+1))
if ac!=0{u=ac
l=v+aa
S=ab
goto t
}
f:Fn14485(m,l0,16,l1,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+472)
if aQ!=0{goto b
}
aR= *_i32(a,uint32(l0)+464)
if aR!=0{goto b
}
aS= *_i32(a,uint32(l2)+56)
if aS!=0{goto b
}
aT= *_i32(a,uint32(l0)+uint32(_consts[52]))
B=aT
B:ak=B+1
C= *_i32(a,uint32(l0)+uint32(_consts[56]))
if uint32(ak)<uint32(C){goto h
}
if C!=0{goto C
}
al=256
D:h=al
E:if uint32(h)<=uint32(ak){h=h<<1
goto E
}
am= *_i32(a,uint32(l0)+uint32(_consts[57]))
a0= *_i32(a,uint32(l0)+uint32(_consts[58]))
a1= *_i32(a,uint32(am))
a2= *_i32(a,uint32(a1)+4)
D=m.T0[a2].(func(*base.Module,int32,int32,int32)int32)(m,am,a0,h<<2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if D==0{goto h
}
an= *_i32(a,uint32(l0)+uint32(_consts[56]))
ao=(h-an)<<2
if ao!=0{goto F
}
G: *_i32(a,uint32(l0)+uint32(_consts[58]))=D
*_i32(a,uint32(l0)+uint32(_consts[56]))=h
h:a4= *_i32(a,uint32(l0)+uint32(_consts[58]))
*_i32(a,uint32(a4+B<<2))=62
a5= *_i32(a,uint32(l0)+uint32(_consts[52]))
ap=a5+1
*_i32(a,uint32(l0)+uint32(_consts[52]))=ap
if ap!=0{goto H
}
I:ba= *_i32(a,uint32(l0)+uint32(_consts[59]))
if l1!=ba{goto J
}
K:m.G0=i+16
return
j:as= *_i32(a,uint32(l0)+uint32(_consts[59]))
if as<0{goto L
}
M: *_i32(a,uint32(l0)+uint32(_consts[60]))=j
goto c
L: *_i32(a,uint32(l0)+uint32(_consts[59]))=l1
goto M
l:E=n
goto m
a:return
o:base.MemoryFill(m,o+G<<2,int32(0),H)
goto p
q:d=L
e=J+K
N:aA=int32(*_i8(a,uint32(d)+uint32(_consts[61])))
*_i32(a,uint32(e+12))=aA
aB=int32(*_i8(a,uint32(d)+uint32(_consts[62])))
*_i32(a,uint32(e+8))=aB
N=4
aC=int32(*_i8(a,uint32(d)+uint32(_consts[63])))
*_i32(a,uint32(e+N))=aC
aD=int32(*_i8(a,uint32(d)+uint32(_consts[55])))
*_i32(a,uint32(e))=aD
p=d+N
if b&-4!=p{d=p
e=e+16
goto N
}
if I==0{goto e
}
q=p
goto r
u:v=l
w=S
U=T
goto v
w:W=x
goto x
z:base.MemoryFill(m,y+Y<<2,int32(0),Z)
goto A
b:ad= *_i32(a,uint32(l0)+uint32(_consts[52]))
ae=ad+1
z= *_i32(a,uint32(l0)+uint32(_consts[56]))
if uint32(ae)<uint32(z){goto i
}
if z!=0{goto O
}
af=256
P:g=af
Q:if uint32(g)<=uint32(ae){g=g<<1
goto Q
}
ag= *_i32(a,uint32(l0)+uint32(_consts[57]))
aU= *_i32(a,uint32(l0)+uint32(_consts[58]))
aV= *_i32(a,uint32(ag))
aW= *_i32(a,uint32(aV)+4)
A=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,ag,aU,g<<2)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if A==0{goto i
}
ah= *_i32(a,uint32(l0)+uint32(_consts[56]))
ai=(g-ah)<<2
if ai!=0{goto R
}
S: *_i32(a,uint32(l0)+uint32(_consts[58]))=A
*_i32(a,uint32(l0)+uint32(_consts[56]))=g
i:aY= *_i32(a,uint32(l0)+uint32(_consts[58]))
*_i32(a,uint32(aY+ad<<2))=63
aZ= *_i32(a,uint32(l0)+uint32(_consts[52]))
aj=aZ+1
*_i32(a,uint32(l0)+uint32(_consts[52]))=aj
B=aj
goto B
O:af=z
goto P
R:base.MemoryFill(m,A+ah<<2,int32(0),ai)
goto S
C:al=C
goto D
F:base.MemoryFill(m,D+an<<2,int32(0),ao)
goto G
H:Fn14482(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l0)+uint32(_consts[64]))
Fn14471(m,10,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l0)+uint32(_consts[65]))
*_i32(a,uint32(l0)+uint32(_consts[65]))=a9+1
goto I
J: *_i32(a,uint32(l0)+uint32(_consts[59]))=l1
goto K
}
func Fn14860(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aA,ae,E,b,b7,aB,aC,b8,af,b9,F,ca,cb,cc,aD,cd int32
var aE,aF,aG,Q,aH,ce,aI,i,aJ,cf,aK,cg,aL,aM,ag,aN int32
var aO,aP,aQ,aR,aS,ah,aT,j,R,k,ai,aU,ch,ci,aV,aW int32
var S,aX,aj,aY,aZ,a0,l,G,cj,ck,a1,n,ak,cl,cm,a2 int32
var o,p,T,a3,q,c,d,H,al,a4,a5,cn,e,am,an,I int32
var a6,ao,ap,aq,co,J,a7,U,a8,a9,ba,r,bb,bc,bd,be int32
var bf,K,s,cp,cq,bg,ar,t,cr,cs,bh,g,V,bi,bj,bk int32
var bl,bm,u,bn,bo,bp,bq,br,L,v,ct,cu,bs,as,w,cv int32
var cw,bt,at,bu,W,X,bv,au,bw,bx,by,x,bz,bA,bB,bC int32
var bD,f,av,bE,Y,bF,aw,cx,N,bG,Z,bH,bI,bJ,y,bK int32
var bL,bM,bN,bO,O,z,cy,cz,bP,ax,A,cA,cB,bQ,h,aa int32
var bR,bS,bT,bU,bV,B,bW,bX,bY,bZ,b0,P,C,cC,cD,b1 int32
var ay,D,cE,cF,b2,az,b3,ab,ac,b4,ad,b5,b6 int32
aA= *_i32(a,uint32(l0)+188)
ae= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+4)
b=l1-E
b7= *_i32(a,uint32(l0)+184)
aB=int32(1)<<(uint(b7)%32)
if uint32(aB)<uint32(b-ae){goto t
}
aC=ae
u:b8= *_i32(a,uint32(l0)+24)
if b8!=0{goto v
}
af=aC
w:b9= *_i32(a,uint32(l1))
F= *_i32(a,uint32(l0)+180)
ca= *_i32(a,uint32(F)+192)
cb= *_i32(a,uint32(F)+92)
cc= *_i32(a,uint32(l0)+192)
aD=32-cc
cd= *_i32(a,uint32(l0)+196)
aE= *_i32(a,uint32(l0)+12)
aF= *_i32(a,uint32(l0)+92)
aG= *_i32(a,uint32(l0)+100)
Q= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(Q){goto f
}
aH= -1
ce= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(Q){goto x
}
aI=b
y:i=Q
z:aJ=2
cf= *_i32(a,uint32(i+E))
aK=aF+int32(uint32(cf*-1640531535)>>(uint(aD)%32))<<(uint(aJ)%32)
cg= *_i32(a,uint32(aK))
*_i32(a,uint32(aG+i&int32(int64(aH<<(uint(aA)%32))^int64(aH))<<(uint(aJ)%32)))=cg
*_i32(a,uint32(aK))=i
if ce!=0{goto f
}
if i!=aI-1{i=i+1
goto z
}
f:aL=int32(uint32(b9*-1640531535)>>(uint(34-ca)%32))<<4+cb
aM=int32(1)<<(uint(cd)%32)
*_i32(a,uint32(l0)+28)=b
ag= *_i32(a,uint32(l1))
aN= *_i32(a,uint32(aF+int32(uint32(ag*-1640531535)>>(uint(aD)%32))<<2))
if uint32(aN)<uint32(af){goto A
}
aO=int32(1)<<(uint(aA)%32)
aP=b-aO
if uint32(aP)<=uint32(b){goto B
}
aQ=0
C:aR=1
aS=4
ah=3
aT=l2-ah
j=ah
R=aM
k=aN
D:ai=k+E
aU=3
ch= *_i32(a,uint32(ai+j-aU))
ci= *_i32(a,uint32(l1+j-aU))
if ch!=ci{p=j
goto b
}
if uint32(aT)<=uint32(l1){goto E
}
aV= *_i32(a,uint32(ai))
aW= *_i32(a,uint32(l1))
if aV==aW{goto F
}
o=int32(uint32(base.I32_ctz(aV^aW))>>3)
g:if uint32(o)<=uint32(j){p=j
goto b
}
*_i32(a,uint32(l3))=b+ah-k
if l1+o!=l2{p=o
goto b
}
q=o
c=R
a:d=E+aE
H= *_i32(a,uint32(F))
al= *_i32(a,uint32(F)+4)
a4=H-(aE+al)
a5= *_i32(a,uint32(aL)+12)
cn= *_i32(a,uint32(F)+100)
if c==0{goto G
}
e=l1+4
am=3
if uint32(am)<=uint32(c){goto H
}
an=c
I:I=q
a6=an
ao=aL
J:ap= *_i32(a,uint32(ao))
if ap==0{goto K
}
aq=ap+al
co= *_i32(a,uint32(aq))
if co!=ag{X=I
goto h
}
J=aq+4
a7=e+(H-J)
if uint32(a7)<uint32(l2){goto L
}
U=l2
M:a8=U-3
if uint32(e)<uint32(a8){goto N
}
K=J
s=e
O:if uint32(U-1)<=uint32(s){ar=K
t=s
goto i
}
cp=int32(*_u16(a,uint32(K)))
cq=int32(*_u16(a,uint32(s)))
if cp!=cq{ar=K
t=s
goto i
}
bg=2
ar=K+bg
t=s+bg
i:if uint32(t)<uint32(U){goto P
}
bh=t
Q:g=bh-e
j:if H==g+J{goto R
}
bu=g
S:W=bu+4
if uint32(W)<=uint32(I){X=I
goto h
}
*_i32(a,uint32(l3))=b+a4+am-ap
if W+l1==l2{ad=W
goto c
}
X=W
h:bv=a6-1
if bv!=0{I=X
a6=bv
ao=ao+4
goto J
}
au=X
bw=an
T:bx=c-bw
by=a5&255
if uint32(bx)<uint32(by){goto U
}
x=by
V:if x==0{ad=au
goto c
}
bz=x&3
if 4<=uint32(x){goto W
}
X:bC=bz<<2
Y:bD=bC-4
if bD!=0{bC=bD
goto Y
}
Z:f=l1+4
av=cn+int32(uint32(a5)>>8)<<2
bE=x
Y=au
aa:bF= *_i32(a,uint32(av))
aw=al+bF
cx= *_i32(a,uint32(aw))
if cx!=ag{ac=Y
goto k
}
N=aw+4
bG=f+(H-N)
if uint32(bG)<uint32(l2){goto ab
}
Z=l2
ac:bH=Z-3
if uint32(f)<uint32(bH){goto ad
}
O=N
z=f
ae:if uint32(Z-1)<=uint32(z){ax=O
A=z
goto l
}
cy=int32(*_u16(a,uint32(O)))
cz=int32(*_u16(a,uint32(z)))
if cy!=cz{ax=O
A=z
goto l
}
bP=2
ax=O+bP
A=z+bP
l:if uint32(A)<uint32(Z){goto af
}
bQ=A
ag:h=bQ-f
m:if H==h+N{goto ah
}
b3=h
ai:ab=b3+4
if uint32(ab)<=uint32(Y){ac=Y
goto k
}
*_i32(a,uint32(l3))=b+a4+3-bF
if l1+ab==l2{ad=ab
goto c
}
ac=ab
k:b4=bE-1
if b4!=0{av=av+4
bE=b4
Y=ac
goto aa
}
ad=ac
c:return ad
t:aC=b-aB
goto u
v:af=ae
goto w
x:aI=Q
goto y
A:q=3
c=aM
goto a
B:aQ=aP
goto C
aj:q=p
c=T
goto a
b:if uint32(k)<=uint32(aQ){q=p
c=R
goto a
}
T=R-1
if T==0{q=p
c=T
goto a
}
a3= *_i32(a,uint32(aG+k&(aO-aR)<<2))
if uint32(af)<=uint32(a3){j=p
R=T
k=a3
goto D
}
goto aj
n:if uint32(l2-aR)<=uint32(l){n=l
ak=G
goto o
}
cj=int32(*_u16(a,uint32(G)))
ck=int32(*_u16(a,uint32(l)))
if cj!=ck{n=l
ak=G
goto o
}
a1=2
n=l+a1
ak=G+a1
o:if uint32(n)<uint32(l2){goto ak
}
a2=n
al:o=a2-l1
goto g
E:l=l1
G=ai
goto n
F:S=0
am:aX=S+(k+(E+aS))
aj=S+(l1+aS)
if uint32(aT)<=uint32(aj){l=aj
G=aX
goto n
}
aY=S+4
aZ= *_i32(a,uint32(aX))
a0= *_i32(a,uint32(aj))
if aZ==a0{S=aY
goto am
}
o=int32(uint32(base.I32_ctz(a0^aZ))>>3)+aY
goto g
ak:cl=int32(*_u8(a,uint32(ak)))
cm=int32(*_u8(a,uint32(n)))
a2=n+base.B2i32(cl==cm)
goto al
G:au=q
bw=0
goto T
H:an=am
goto I
K:return I
an:g=int32(uint32(base.I32_ctz(a9^ba))>>3)
goto j
L:U=a7
goto M
N:a9= *_i32(a,uint32(J))
ba= *_i32(a,uint32(e))
if a9!=ba{goto an
}
b5=8
r=0
ao:bb=r+(l1+b5)
if uint32(a8)<=uint32(bb){goto ap
}
bc=r+4
bd= *_i32(a,uint32(r+(aq+b5)))
be= *_i32(a,uint32(bb))
if bd==be{r=bc
goto ao
}
g=int32(uint32(base.I32_ctz(be^bd))>>3)+bc
goto j
ap:bf=4
K=J+r+bf
s=e+r+bf
goto O
P:cr=int32(*_u8(a,uint32(ar)))
cs=int32(*_u8(a,uint32(t)))
bh=t+base.B2i32(cr==cs)
goto Q
R:V=e+g
bi=l2-3
if uint32(bi)<=uint32(V){goto aq
}
bj= *_i32(a,uint32(d))
bk= *_i32(a,uint32(V))
if bj!=bk{goto ar
}
bl=4
bm=e+g
u=0
as:bn=bm+bl+u
if uint32(bi)<=uint32(bn){goto at
}
bo=u+4
bp= *_i32(a,uint32(u+(d+bl)))
bq= *_i32(a,uint32(bn))
if bp==bq{u=bo
goto as
}
at=int32(uint32(base.I32_ctz(bp^bq))>>3)+bo
p:bu=at+g
goto S
ar:at=int32(uint32(base.I32_ctz(bj^bk))>>3)
goto p
d:if uint32(w)<uint32(l2){goto au
}
bt=w
av:at=bt-V
goto p
q:if uint32(l2-1)<=uint32(v){as=L
w=v
goto d
}
ct=int32(*_u16(a,uint32(L)))
cu=int32(*_u16(a,uint32(v)))
if ct!=cu{as=L
w=v
goto d
}
bs=2
as=L+bs
w=v+bs
goto d
aq:L=d
v=V
goto q
at:br=4
L=d+u+br
v=bm+u+br
goto q
au:cv=int32(*_u8(a,uint32(as)))
cw=int32(*_u8(a,uint32(w)))
bt=w+base.B2i32(cv==cw)
goto av
U:x=bx
goto V
W:bA=0
aw:bB=bA+4
if x&252!=bB{bA=bB
goto aw
}
if bz==0{goto Z
}
goto X
ax:h=int32(uint32(base.I32_ctz(bI^bJ))>>3)
goto m
ab:Z=bG
goto ac
ad:bI= *_i32(a,uint32(N))
bJ= *_i32(a,uint32(f))
if bI!=bJ{goto ax
}
b6=8
y=0
ay:bK=y+(l1+b6)
if uint32(bH)<=uint32(bK){goto az
}
bL=y+4
bM= *_i32(a,uint32(y+(aw+b6)))
bN= *_i32(a,uint32(bK))
if bM==bN{y=bL
goto ay
}
h=int32(uint32(base.I32_ctz(bN^bM))>>3)+bL
goto m
az:bO=4
O=N+y+bO
z=f+y+bO
goto ae
af:cA=int32(*_u8(a,uint32(ax)))
cB=int32(*_u8(a,uint32(A)))
bQ=A+base.B2i32(cA==cB)
goto ag
ah:aa=f+h
bR=l2-3
if uint32(bR)<=uint32(aa){goto aA
}
bS= *_i32(a,uint32(d))
bT= *_i32(a,uint32(aa))
if bS!=bT{goto aB
}
bU=4
bV=f+h
B=0
aC:bW=bV+bU+B
if uint32(bR)<=uint32(bW){goto aD
}
bX=B+4
bY= *_i32(a,uint32(B+(d+bU)))
bZ= *_i32(a,uint32(bW))
if bY==bZ{B=bX
goto aC
}
az=int32(uint32(base.I32_ctz(bY^bZ))>>3)+bX
r:b3=az+h
goto ai
aB:az=int32(uint32(base.I32_ctz(bS^bT))>>3)
goto r
e:if uint32(D)<uint32(l2){goto aE
}
b2=D
aF:az=b2-aa
goto r
s:if uint32(l2-1)<=uint32(C){ay=P
D=C
goto e
}
cC=int32(*_u16(a,uint32(P)))
cD=int32(*_u16(a,uint32(C)))
if cC!=cD{ay=P
D=C
goto e
}
b1=2
ay=P+b1
D=C+b1
goto e
aA:P=d
C=aa
goto s
aD:b0=4
P=d+B+b0
C=bV+B+b0
goto s
aE:cE=int32(*_u8(a,uint32(ay)))
cF=int32(*_u8(a,uint32(D)))
b2=D+base.B2i32(cE==cF)
goto aF
}
func Fn15168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aE,b4,b5,b6,d,aF,aG,h,aH,aI,aJ,aK,R,aL,aM,aN int32
var S,aO,aP,aQ,aR,aS,y,T,aT,aU,U,aV,aW,aX,V,aY int32
var aZ,W,a0,X,Y,Z,z,aa,a1,a2,ab,a3,a4,a5,ac,a6 int32
var a7,ad,a8,ae,af,q,ag,ah,a9,A,r,B,ba,bb,b7,ai int32
var bc,aj,bd,ak,be,e,bf,b8,b9,ca,cb,al,cc,am,cd,bg int32
var s,an,bh,ao,ap,t,ce,cf,cg,ch,ci,bi,i,aq,cj,f int32
var ck,ar,bj,u,bk,cl,bl,bm,C,cm,bn,bo,j,bp,bq,as int32
var cn,br,bs,D,co,E,cp,bt,cq,bu,bv,cr,cs,ct,F,bw int32
var at,cu,au,bx,by,v,bz,bA,b,bB,bC,G,bD,H,cv,bE int32
var bF,av,bG,bH,cw,bI,cx,I,aw,cy,bJ,J,bK,K,cz,bL int32
var bM,ax,bN,bO,cA,bP,cB,w,cC,bQ,L,bR,N,cD,bS,bT int32
var ay,bU,bV,cE,bW,cF,cG,az,cH,g,cI,aA,cJ,aB,cK,O int32
var cL,cM,cN,k,cO,aC,cP,P,cQ,cR,cS,cT,cU,l,n,o int32
var cV,x,cW,bX,bY,bZ,p,cX,b0,aD,Q,cY,b1,b2,b3,cZ int32
var c int32
var c0,c1,c2,c3 int64
aE=0
b4=m.G0
b5=m.G4
if b4-b5<65536{goto t
}
b6=m.G0
d=b6-32
m.G0=d
aF=0
*_i32(a,uint32(d)+24)=aF
*_i64(a,uint32(d)+16)=0
if l0==aF{goto u
}
if l1==0{goto v
}
aG= *_i32(a,uint32(l0)+16)
h=d+16
aH=base.I32_rotl(aG,int32(15))
aI=aG^15104
aJ=int32(*_u8(a,uint32(l1)))
if aJ==0{goto w
}
aK=aI
R=0
aL=aH
aM=aJ
x:aN=R+1
S=(aK+aM)*9
aO=base.I32_rotl(S+aL,int32(7))*5
aP=int32(*_u8(a,uint32(l1+1+R)))
if aP!=0{aK=S
R=aN
aL=aO
aM=aP
goto x
}
aQ=S
aR=aN
aS=aO
y:if h!=0{goto z
}
A:y=aQ*9
T=base.I32_rotl(aS+y,int32(7))*5
if l2==0{Y=y
Z=T
goto h
}
aT=int32(*_u8(a,uint32(l2)))
if aT==0{goto B
}
aU=y
U=0
aV=T
aW=aT
C:aX=U+1
V=(aU+aW)*9
aY=base.I32_rotl(V+aV,int32(7))*5
aZ=int32(*_u8(a,uint32(l2+1+U)))
if aZ!=0{aU=V
U=aX
aV=aY
aW=aZ
goto C
}
W=V
a0=aX
X=aY
D:if h==0{Y=W
Z=X
goto h
}
*_i32(a,uint32(h)+4)=a0
Y=W
Z=X
h:z=Y*9
aa=base.I32_rotl(Z+z,int32(7))*5
if l3==0{af=z
q=aa
goto i
}
a1=int32(*_u8(a,uint32(l3)))
if a1==0{goto E
}
a2=z
ab=0
a3=aa
a4=a1
F:a5=ab+1
ac=(a2+a4)*9
a6=base.I32_rotl(ac+a3,int32(7))*5
a7=int32(*_u8(a,uint32(l3+1+ab)))
if a7!=0{a2=ac
ab=a5
a3=a6
a4=a7
goto F
}
ad=ac
a8=a5
ae=a6
G:if h==0{af=ad
q=ae
goto i
}
*_i32(a,uint32(h)+8)=a8
af=ad
q=ae
i:ag=af^q+base.I32_rotl(q,int32(14))
ah=ag^q+base.I32_rotl(ag,int32(26))
a9=ah^ag+base.I32_rotl(ah,int32(5))
A=a9^ah+base.I32_rotl(a9,int32(24))
r= *_i32(a,uint32(l0)+4)
if r!=0{goto H
}
i=8
I:aq=i*20
cj= *(*int32)(unsafe.Add(a,_consts[66]))
f=m.T0[cj].(func(*base.Module,int32)int32)(m,aq)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
if f==0{goto J
}
if aq!=0{goto K
}
L:ar= *_i32(a,uint32(l0)+4)
if ar==0{goto M
}
bj=20
u= *_i32(a,uint32(l0))
bk=u+ar*bj
cl= *_i32(a,uint32(u))
if cl==0{goto N
}
bl=u
O:bm=bl+20
if uint32(bm)<uint32(bk){goto P
}
C=u
Q:cm= *_i32(a,uint32(C))
if cm!=0{bl=C
goto O
}
bn=C
R:bo=i-1
j=bn
bp=0
S:bq= *_i32(a,uint32(j))
if bq!=0{goto T
}
U:bt=j+20
if uint32(bk)<=uint32(bt){goto V
}
bu=bt
W:bv=bp+1
if bv!=ar{j=bu
bp=bv
goto S
}
cr= *_i32(a,uint32(l0))
cs= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[cs].(func(*base.Module,int32))(m,cr)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
F=bo
X: *_i32(a,uint32(l0)+4)=i
*_i32(a,uint32(l0))=f
bw=F&A
at=f+bw*20
cu= *_i32(a,uint32(at))
if cu==0{b=at
goto e
}
au=0
bx=at
Y:by=au+(bw+1)
if by&F!=0{goto Z
}
v=f
aa:bz= *_i32(a,uint32(v))
if bz==0{b=v
goto e
}
bA=au+1
if uint32(bA)<=uint32((by-bz)&F){au=bA
bx=v
goto Y
}
b=v
e:bB= *_i32(a,uint32(l0)+12)
if bB!=0{goto ab
}
cG= *_i32(a,uint32(d)+16)
az=cG+1
cH= *(*int32)(unsafe.Add(a,_consts[66]))
g=m.T0[cH].(func(*base.Module,int32)int32)(m,az)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
if g==0{goto ac
}
if az!=0{goto ad
}
ae:aA=0
if l2==aA{k=aA
goto j
}
cJ= *_i32(a,uint32(d)+20)
aB=cJ+1
cK= *(*int32)(unsafe.Add(a,_consts[66]))
O=m.T0[cK].(func(*base.Module,int32)int32)(m,aB)
a=m.M
cL=m.ExcPending
if cL!=0{goto b
}
if O==0{goto af
}
if aB==0{k=O
goto j
}
base.MemoryCopy(m,O,l2,aB)
k=O
j:if l3==0{l=k
n=aA
o=g
goto c
}
cO= *_i32(a,uint32(d)+24)
aC=cO+1
cP= *(*int32)(unsafe.Add(a,_consts[66]))
P=m.T0[cP].(func(*base.Module,int32)int32)(m,aC)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
if P==0{goto ag
}
if aC==0{l=k
n=P
o=g
goto c
}
base.MemoryCopy(m,P,l3,aC)
l=k
n=P
o=g
c:cV= *_i32(a,uint32(b))
if cV==0{goto k
}
x= *_i32(a,uint32(l0))
cW= *_i32(a,uint32(l0)+4)
bX=x+cW*20
bY=b
ah:bZ=bY+20
if uint32(bZ)<uint32(bX){goto ai
}
p=x
aj:cX= *_i32(a,uint32(p))
if cX!=0{bY=p
goto ah
}
if uint32(p)<uint32(b){goto ak
}
b1=p
al:b2=b1-b
if b2==0{goto k
}
base.MemoryCopy(m,b+20,b,b2)
k: *_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=A| -2147483648
b3=1
cZ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=cZ+b3
c=b3
a:m.G0=d+32
return c
t:base.Wasm_trap_unreachable()
for{}
u:c= -1
goto a
v:c= -1
goto a
w:aQ=aI
aR=0
aS=aH
goto y
z: *_i32(a,uint32(h))=aR
goto A
B:W=y
a0=0
X=T
goto D
E:ad=z
a8=0
ae=aa
goto G
H:B=0
*_i32(a,uint32(d)+12)=B
ba=d+12
bb= *_i32(a,uint32(l0))
b7= *_i32(a,uint32(l0)+4)
ai=b7-1
bc=ai&A
aj=bb+bc*20
bd= *_i32(a,uint32(aj))
if bd==B{goto am
}
ak=0
be=bd
e=aj
an:if be!=A|-2147483648{goto d
}
bf= *_i32(a,uint32(e)+4)
b8= *_i32(a,uint32(l0)+12)
if b8==0{goto f
}
if l1!=bf{goto f
}
b9= *_i32(a,uint32(e)+8)
if b9!=l2{goto f
}
ca= *_i32(a,uint32(e)+12)
if ca==l3{goto g
}
f:cb=Fn37990(m,bf,l1)
a=m.M
if cb!=0{goto d
}
al= *_i32(a,uint32(e)+8)
if l2==0{goto l
}
if al==0{goto l
}
cc=Fn37990(m,al,l2)
a=m.M
if cc==0{goto m
}
d:bg=ak+(bc+1)
if bg&ai!=0{goto ao
}
s=bb
ap:an= *_i32(a,uint32(s))
if an==0{ao=s
ap=B
goto n
}
bh=ak+1
if uint32(bh)<=uint32((bg-an)&ai){ak=bh
be=an
e=s
goto an
}
ao=s
ap=B
n: *_i32(a,uint32(ba))=ap
t=ao
aq:ce= *_i32(a,uint32(d)+12)
if ce!=0{goto ar
}
ci= *_i32(a,uint32(l0)+8)
if uint32(ci+1)<=uint32(int32(uint32(r)>>3)*7){b=t
goto e
}
bi= -1
if r<0{c=bi
goto a
}
if 107374182<uint32(r){c=bi
goto a
}
i=r<<1
goto I
am: *_i32(a,uint32(ba))=0
t=aj
goto aq
g:ao=e
ap=1
goto n
m:am= *_i32(a,uint32(e)+12)
if l3==0{goto o
}
if am==0{goto o
}
cd=Fn37990(m,am,l3)
a=m.M
if cd!=0{goto d
}
goto g
l:if l2|al!=0{goto d
}
goto m
o:if l3|am!=0{goto d
}
goto g
ao:s=e+20
goto ap
ar:if l6==0{c=aE
goto a
}
if l5!=0{goto as
}
at: *_i32(a,uint32(t)+16)=l4
c=aE
goto a
as:cf= *_i32(a,uint32(t)+16)
cg= *_i32(a,uint32(t)+4)
m.T0[l5].(func(*base.Module,int32,int32))(m,cf,cg)
a=m.M
ch=m.ExcPending
if ch==0{goto at
}
b:return 0
J:c= -1
goto a
K:base.MemoryFill(m,f,int32(0),aq)
goto L
M:F=i-1
goto X
N:bn=u
goto R
P:C=bm
goto Q
T:as=f+bq&bo*20
cn= *_i32(a,uint32(as))
if cn!=0{goto au
}
E=as
av:cp= *_i32(a,uint32(j)+16)
*_i32(a,uint32(E)+16)=cp
c0= *_i64(a,uint32(j)+8)
*_i64(a,uint32(E)+8)=c0
c1= *_i64(a,uint32(j))
*_i64(a,uint32(E))=c1
goto U
au:br=as
aw:bs=br+20
if uint32(bs)<uint32(f+i*bj){goto ax
}
D=f
ay:co= *_i32(a,uint32(D))
if co!=0{br=D
goto aw
}
E=D
goto av
ax:D=bs
goto ay
V:cq= *_i32(a,uint32(l0))
bu=cq
goto W
Z:v=bx+20
goto aa
ab:bC= -1
if l1==0{av=bC
goto p
}
G=bB
az:if G==0{av=bC
goto p
}
bD= *_i32(a,uint32(G)+16)
if bD!=0{goto aA
}
aB:bF= *_i32(a,uint32(G)+20)
if bF!=0{G=bF
goto az
}
av=0
p:bG=av
aC:if bG!=0{goto aD
}
bH= -1
cw= *_i32(a,uint32(l0)+12)
bI=Fn15102(m,cw,l1,bH)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
if bI==0{c=bH
goto a
}
I=bI
aE:aw=0
if l2==aw{w=aw
goto q
}
cy= *_i32(a,uint32(l0)+12)
bJ= -1
if l2==0{ax=bJ
goto r
}
J=cy
aF:if J==0{ax=bJ
goto r
}
bK= *_i32(a,uint32(J)+16)
if bK!=0{goto aG
}
aH:bM= *_i32(a,uint32(J)+20)
if bM!=0{J=bM
goto aF
}
ax=0
r:bN=ax
aI:if bN!=0{goto aJ
}
bO= -1
cA= *_i32(a,uint32(l0)+12)
bP=Fn15102(m,cA,l2,bO)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
if bP==0{c=bO
goto a
}
w=bP
q:if l3==0{l=w
n=aw
o=I
goto c
}
cC= *_i32(a,uint32(l0)+12)
bQ= -1
if l3==0{ay=bQ
goto s
}
L=cC
aK:if L==0{ay=bQ
goto s
}
bR= *_i32(a,uint32(L)+16)
if bR!=0{goto aL
}
aM:bT= *_i32(a,uint32(L)+20)
if bT!=0{L=bT
goto aK
}
ay=0
s:bU=ay
aN:if bU!=0{goto aO
}
bV= -1
cE= *_i32(a,uint32(l0)+12)
bW=Fn15102(m,cE,l3,bV)
a=m.M
cF=m.ExcPending
if cF!=0{goto b
}
if bW!=0{l=w
n=bW
o=I
goto c
}
c=bV
goto a
aA:H=bD
aP:if uint32(l1)<uint32(H+20){goto aQ
}
cv= *_i32(a,uint32(H)+4)
if!(uint32(cv)<uint32(l1)){bG=1
goto aC
}
aQ:bE= *_i32(a,uint32(H))
if bE!=0{H=bE
goto aP
}
goto aB
aD:I=l1
goto aE
aG:K=bK
aR:if uint32(l2)<uint32(K+20){goto aS
}
cz= *_i32(a,uint32(K)+4)
if!(uint32(cz)<uint32(l2)){bN=1
goto aI
}
aS:bL= *_i32(a,uint32(K))
if bL!=0{K=bL
goto aR
}
goto aH
aJ:w=l2
goto q
aL:N=bR
aT:if uint32(l3)<uint32(N+20){goto aU
}
cD= *_i32(a,uint32(N)+4)
if!(uint32(cD)<uint32(l3)){bU=1
goto aN
}
aU:bS= *_i32(a,uint32(N))
if bS!=0{N=bS
goto aT
}
goto aM
aO:l=w
n=l3
o=I
goto c
ac:c= -1
goto a
ad:base.MemoryCopy(m,g,l1,az)
goto ae
af:cM= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[cM].(func(*base.Module,int32))(m,g)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
c= -1
goto a
ag:cR= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[cR].(func(*base.Module,int32))(m,g)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
cT= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[cT].(func(*base.Module,int32))(m,k)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
c= -1
goto a
ai:p=bZ
goto aj
ak:b0=p-x
if b0!=0{goto aV
}
aW:aD= *_i32(a,uint32(l0))
Q=bX-20
cY= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(aD)+16)=cY
c2= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(aD)+8)=c2
c3= *_i64(a,uint32(Q))
*_i64(a,uint32(aD))=c3
b1=Q
goto al
aV:base.MemoryCopy(m,x+20,x,b0)
goto aW
}
func Fn15930(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Z,aU,b,aa,i,aV,w,ab,x,y,ac,aW,ad,l,ae,af int32
var aX,aY,ag,ah,aZ,ai,a0,a1,a2,a3,a4,a5,z,aj,a6,c int32
var a7,a8,a9,ba,bb,bc,bd,be,bf,bg,d,bh,j,bi,bj,bk int32
var bl,bm,bn,bo,bp,bq,ak,br,bs,bt,bu,bv,bw,bx,by,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH,bI,al,h,am,A,an,B,C int32
var ao,bJ,ap,n,D,aq,E,F,ar,bK,as,o,G,at,H,I int32
var au,bL,av,p,bM,aw,ax,k,bN,J,ay,K,L,az,bO,aA int32
var q,aB,bP,bQ,f,bR,N,aC,O,P,aD,bS,aE,r,bT,Q int32
var aF,R,S,aG,bU,aH,s,bV,bW,bX,bY,bZ,b0,b1,e,b2 int32
var T,aI,U,V,aJ,b3,aK,t,b4,W,aL,X,Y,aM,b5,aN int32
var u,b6,b7,aO,v,aP,b8,b9,aQ,aR,ca,aS,cb,cc int32
var g,aT int64
_,_,_=aX,bP,b8
Z=0
aU=m.G0
b=aU-48
m.G0=b
*_i32(a,uint32(b)+36)=Z
*_i32(a,uint32(b)+32)=Z
aa= *_i32(a,uint32(l2)+44)
if aa!=0{goto r
}
s:af=0
*_i32(a,uint32(b)+44)=af
aX=Fn15902(m,b+44,af,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ag=8939413
*_i32(a,uint32(b)+4)=ag
ah= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b))=ah
Fn15910(m,l0,l2,3036,2,ah,ag,0,9808324,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
ai= *_i32(a,uint32(b)+44)
if ai==0{goto b
}
a0= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[a0].(func(*base.Module,int32))(m,ai)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
b:m.G0=b+48
return
t:a2=Fn16054(m,22)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn15913(m,l0,i,a2,b+40)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto b
}
z= *_i32(a,uint32(b)+40)
if z==0{goto b
}
aj= *_i32(a,uint32(l0)+112)
a6= *(*int32)(unsafe.Add(a,_consts[66]))
c=m.T0[a6].(func(*base.Module,int32)int32)(m,60)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if c==0{goto u
}
g=0
*_i64(a,uint32(c)+52)=g
*_i64(a,uint32(c)+4)=g
*_i64(a,uint32(c)+36)=g
*_i64(a,uint32(c)+28)=g
*_i64(a,uint32(c)+44)=g
*_i64(a,uint32(c)+20)=g
*_i64(a,uint32(c)+12)=g
*_i32(a,uint32(c))=16
*_i32(a,uint32(c)+52)=aj
*_i32(a,uint32(c)+8)=z
*_i32(a,uint32(c)+36)=2
*_i32(a,uint32(c)+32)=l2
bd= *_i32(a,uint32(l0)+100)
if bd==0{goto v
}
bf= *_i32(a,uint32(l0)+116)
bg= *(*int32)(unsafe.Add(a,_consts[66]))
d=m.T0[bg].(func(*base.Module,int32)int32)(m,28)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if d!=0{goto w
}
*_i32(a,uint32(l0)+16)=2
bj= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bj+1
bk= *_i32(a,uint32(l0)+24)
bl= *_i32(a,uint32(l0)+8)
bm= *_i32(a,uint32(l0)+4)
Fn15147(m,bk,bl,bm,16,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l0)+120)=0
bo= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[bo].(func(*base.Module,int32))(m,c)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
r:i=aa
x:aV= *_i32(a,uint32(i)+36)
if aV==0{goto y
}
z:ae= *_i32(a,uint32(i)+24)
if ae!=0{i=ae
goto x
}
goto s
y:w= *_i32(a,uint32(i)+8)
ab=8939413
if w==ab{goto A
}
if w==0{goto B
}
x=w
y=ab
C:ac=int32(*_u8(a,uint32(x)))
aW=int32(*_u8(a,uint32(y)))
if ac!=aW{goto D
}
ad=1
if ac!=0{x=x+ad
y=y+ad
goto C
}
l=1
d:if l!=0{goto t
}
goto z
A:l=1
goto d
B:l=0
goto d
D:l=0
goto d
a:return
u: *_i32(a,uint32(l0)+16)=2
a8= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=a8+1
a9= *_i32(a,uint32(l0)+24)
ba= *_i32(a,uint32(l0)+8)
bb= *_i32(a,uint32(l0)+4)
Fn15147(m,a9,ba,bb,16,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
p:br= *_i32(a,uint32(ak)+16)
bs=Fn15932(m,br+44,5,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs<0{goto E
}
bB= *_i32(a,uint32(l0)+28)
bC=Fn15932(m,bB+20,10,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC<0{goto F
}
G:al= *_i32(a,uint32(l2)+44)
if al==0{goto e
}
h=al
H:am= *_i32(a,uint32(h)+36)
if am==0{goto I
}
G= *_i32(a,uint32(am)+8)
at=9151943
if G==at{goto J
}
if G==0{goto K
}
H=G
I=at
L:au=int32(*_u8(a,uint32(H)))
bL=int32(*_u8(a,uint32(I)))
if au!=bL{goto M
}
av=1
if au!=0{H=H+av
I=I+av
goto L
}
p=1
f:if p==0{goto g
}
N:Fn15917(m,l0,h)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
g:aw= *_i32(a,uint32(h)+24)
if aw!=0{h=aw
goto H
}
ax= *_i32(a,uint32(l2)+44)
if ax==0{goto e
}
k=ax
O:bN= *_i32(a,uint32(k)+36)
if bN==0{goto P
}
Q:aB= *_i32(a,uint32(k)+24)
if aB!=0{k=aB
goto O
}
e:f= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(b)+36)=f
if f==0{goto c
}
bR= *_i32(a,uint32(f)+36)
if bR==0{goto c
}
N= *_i32(a,uint32(f)+8)
aC=8727185
if N==aC{goto R
}
if N==0{goto S
}
O=N
P=aC
T:aD=int32(*_u8(a,uint32(O)))
bS=int32(*_u8(a,uint32(P)))
if aD!=bS{goto U
}
aE=1
if aD!=0{O=O+aE
P=P+aE
goto T
}
r=1
h:if r==0{goto c
}
bT= *_i32(a,uint32(f)+36)
Q= *_i32(a,uint32(bT)+8)
aF=9151943
if Q==aF{goto V
}
if Q==0{goto W
}
R=Q
S=aF
X:aG=int32(*_u8(a,uint32(R)))
bU=int32(*_u8(a,uint32(S)))
if aG!=bU{goto Y
}
aH=1
if aG!=0{R=R+aH
S=S+aH
goto X
}
s=1
i:if s==0{goto c
}
bV=Fn15916(m,l0,f,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(c)+24)=bV
bX= *_i32(a,uint32(f)+24)
*_i32(a,uint32(b)+36)=bX
c:bY=Fn16004(m,l0,l1,b+36,c+56,16,b+32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(b)+32)
if b0!=0{goto Z
}
aa:if bY== -1{goto b
}
e= *_i32(a,uint32(b)+36)
if e==0{goto b
}
b2= *_i32(a,uint32(e)+36)
if b2==0{v=e
goto j
}
T= *_i32(a,uint32(e)+8)
aI=8888290
if T==aI{goto ab
}
if T==0{goto ac
}
U=T
V=aI
ad:aJ=int32(*_u8(a,uint32(U)))
b3=int32(*_u8(a,uint32(V)))
if aJ!=b3{goto ae
}
aK=1
if aJ!=0{U=U+aK
V=V+aK
goto ad
}
t=1
k:if t==0{v=e
goto j
}
b4= *_i32(a,uint32(e)+36)
W= *_i32(a,uint32(b4)+8)
aL=9151943
if W==aL{goto af
}
if W==0{goto ag
}
X=W
Y=aL
ah:aM=int32(*_u8(a,uint32(X)))
b5=int32(*_u8(a,uint32(Y)))
if aM!=b5{goto ai
}
aN=1
if aM!=0{X=X+aN
Y=Y+aN
goto ah
}
u=1
l:if u==0{v=e
goto j
}
b6=Fn16005(m,l0,l1,e)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(c)+40)=b6
aO= *_i32(a,uint32(e)+24)
if aO==0{goto b
}
v=aO
j:aP=0
*_i32(a,uint32(b)+44)=aP
b8=Fn15902(m,b+44,aP,l2)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aQ=9550121
*_i32(a,uint32(b)+20)=aQ
aR= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+16)=aR
Fn15910(m,l0,v,3033,2,aR,aQ,0,9801735,b+16)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aS= *_i32(a,uint32(b)+44)
if aS==0{goto b
}
cb= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[cb].(func(*base.Module,int32))(m,aS)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
v:be= *_i32(a,uint32(l0)+28)
ak=be
goto p
q: *_i32(a,uint32(l0)+124)=0
*_i32(a,uint32(l0)+120)=d
*_i32(a,uint32(j)+32)=d
ak=j
goto p
aj:bq= *_i32(a,uint32(j)+32)
*_i32(a,uint32(bq))=d
goto q
w:aT=0
*_i64(a,uint32(d))=aT
*_i64(a,uint32(d)+8)=aT
*_i32(a,uint32(d)+24)=bf
*_i32(a,uint32(d)+20)=aj
*_i32(a,uint32(d)+16)=z
*_i32(a,uint32(d)+4)=c
j= *_i32(a,uint32(l0)+28)
bi= *_i32(a,uint32(j)+28)
if bi!=0{goto aj
}
*_i32(a,uint32(j)+28)=d
goto q
E: *_i32(a,uint32(l0)+16)=2
bu= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bu+1
bv= *_i32(a,uint32(l0)+24)
bw= *_i32(a,uint32(l0)+8)
bx= *_i32(a,uint32(l0)+4)
Fn15147(m,bv,bw,bx,16,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[bz].(func(*base.Module,int32))(m,c)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
F: *_i32(a,uint32(l0)+16)=2
bE= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bE+1
bF= *_i32(a,uint32(l0)+24)
bG= *_i32(a,uint32(l0)+8)
bH= *_i32(a,uint32(l0)+4)
Fn15147(m,bF,bG,bH,16,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto G
I:A= *_i32(a,uint32(h)+8)
an=8939413
if A==an{goto ak
}
if A==0{goto al
}
B=A
C=an
am:ao=int32(*_u8(a,uint32(B)))
bJ=int32(*_u8(a,uint32(C)))
if ao!=bJ{goto an
}
ap=1
if ao!=0{B=B+ap
C=C+ap
goto am
}
n=1
m:if n!=0{goto g
}
D= *_i32(a,uint32(h)+8)
aq=9021539
if D==aq{goto ao
}
if D==0{goto ap
}
E=D
F=aq
aq:ar=int32(*_u8(a,uint32(E)))
bK=int32(*_u8(a,uint32(F)))
if ar!=bK{goto ar
}
as=1
if ar!=0{E=E+as
F=F+as
goto aq
}
o=1
n:if o==0{goto N
}
goto g
ak:n=1
goto m
al:n=0
goto m
an:n=0
goto m
ao:o=1
goto n
ap:o=0
goto n
ar:o=0
goto n
J:p=1
goto f
K:p=0
goto f
M:p=0
goto f
as:bP=Fn15912(m,l0,k)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto e
P:J= *_i32(a,uint32(k)+8)
ay=9021539
if J==ay{goto at
}
if J==0{goto au
}
K=J
L=ay
av:az=int32(*_u8(a,uint32(K)))
bO=int32(*_u8(a,uint32(L)))
if az!=bO{goto aw
}
aA=1
if az!=0{K=K+aA
L=L+aA
goto av
}
q=1
o:if q!=0{goto as
}
goto Q
at:q=1
goto o
au:q=0
goto o
aw:q=0
goto o
R:r=1
goto h
S:r=0
goto h
U:r=0
goto h
V:s=1
goto i
W:s=0
goto i
Y:s=0
goto i
Z:b1= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=b1|16
goto aa
ab:t=1
goto k
ac:t=0
goto k
ae:t=0
goto k
af:u=1
goto l
ag:u=0
goto l
ai:u=0
goto l
}
func Fn15931(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bo,c,aq,i,bp,z,ar,A,B,as,bq,at,l,au,av,br int32
var bs,aw,ax,bt,ay,bu,bv,bw,bx,by,bz,C,az,bA,d,bB int32
var bC,bD,bE,bF,bG,aA,bH,bI,bJ,bK,e,bL,j,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,aB,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,b6,b7,b8,b9,ca,cb,cc,aC,g,aD,D,aE,E,F int32
var aF,cd,aG,n,G,aH,H,I,aI,ce,aJ,o,J,aK,K,L int32
var aL,cf,aM,p,cg,aN,aO,k,ch,N,aP,O,P,aQ,ci,aR int32
var q,aS,cj,ck,f,cl,Q,aT,R,S,aU,cm,aV,r,cn,T int32
var aW,U,V,aX,co,aY,s,cp,cq,aZ,b,cr,W,a0,X,Y int32
var a1,cs,a2,t,ct,Z,a3,aa,ab,a4,cu,a5,u,cv,ac,a6 int32
var ad,ae,a7,cw,a8,v,cx,af,a9,ag,ah,ba,cy,bb,w,cz int32
var ai,bc,aj,ak,bd,cA,be,x,cB,al,bf,am,an,bg,cC,bh int32
var y,ao,cD,cE,bi,h,bj,cF,cG,bk,bl,cH,bm,cI,cJ int32
var ap,bn int64
_,_,_=br,cj,cF
bo=m.G0
c=bo-32
m.G0=c
aq= *_i32(a,uint32(l2)+44)
if aq!=0{goto y
}
z:av=0
*_i32(a,uint32(c)+28)=av
br=Fn15902(m,c+28,av,l2)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aw=8939413
*_i32(a,uint32(c)+4)=aw
ax= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c))=ax
Fn15910(m,l0,l2,3036,2,ax,aw,0,9808324,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ay= *_i32(a,uint32(c)+28)
if ay==0{goto b
}
bu= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[bu].(func(*base.Module,int32))(m,ay)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
b:m.G0=c+32
return
A:bw=Fn16054(m,22)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn15913(m,l0,i,bw,c+24)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{goto b
}
C= *_i32(a,uint32(c)+24)
if C==0{goto b
}
az= *_i32(a,uint32(l0)+112)
bA= *(*int32)(unsafe.Add(a,_consts[66]))
d=m.T0[bA].(func(*base.Module,int32)int32)(m,32)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if d==0{goto B
}
ap=0
*_i64(a,uint32(d)+12)=ap
*_i64(a,uint32(d)+20)=ap
aA=0
*_i32(a,uint32(d)+28)=aA
*_i64(a,uint32(d)+4)=ap
*_i32(a,uint32(d))=17
*_i32(a,uint32(d)+16)=C
*_i32(a,uint32(d)+24)=l2
*_i32(a,uint32(d)+20)=az
bH= *_i32(a,uint32(l0)+100)
if bH==aA{goto C
}
bJ= *_i32(a,uint32(l0)+116)
bK= *(*int32)(unsafe.Add(a,_consts[66]))
e=m.T0[bK].(func(*base.Module,int32)int32)(m,28)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if e!=0{goto D
}
*_i32(a,uint32(l0)+16)=2
bN= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bN+1
bO= *_i32(a,uint32(l0)+24)
bP= *_i32(a,uint32(l0)+8)
bQ= *_i32(a,uint32(l0)+4)
Fn15147(m,bO,bP,bQ,16,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l0)+120)=0
bS= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[bS].(func(*base.Module,int32))(m,d)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
y:i=aq
E:bp= *_i32(a,uint32(i)+36)
if bp==0{goto F
}
G:au= *_i32(a,uint32(i)+24)
if au!=0{i=au
goto E
}
goto z
F:z= *_i32(a,uint32(i)+8)
ar=8939413
if z==ar{goto H
}
if z==0{goto I
}
A=z
B=ar
J:as=int32(*_u8(a,uint32(A)))
bq=int32(*_u8(a,uint32(B)))
if as!=bq{goto K
}
at=1
if as!=0{A=A+at
B=B+at
goto J
}
l=1
d:if l!=0{goto A
}
goto G
H:l=1
goto d
I:l=0
goto d
K:l=0
goto d
a:return
B: *_i32(a,uint32(l0)+16)=2
bC= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bC+1
bD= *_i32(a,uint32(l0)+24)
bE= *_i32(a,uint32(l0)+8)
bF= *_i32(a,uint32(l0)+4)
Fn15147(m,bD,bE,bF,16,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
t:bV= *_i32(a,uint32(aB)+16)
bW=Fn15932(m,bV+44,5,d)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW<0{goto L
}
b5= *_i32(a,uint32(l0)+28)
b6=Fn15932(m,b5+20,10,d)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6<0{goto M
}
N:aC= *_i32(a,uint32(l2)+44)
if aC==0{goto e
}
g=aC
O:aD= *_i32(a,uint32(g)+36)
if aD==0{goto P
}
J= *_i32(a,uint32(aD)+8)
aK=9151943
if J==aK{goto Q
}
if J==0{goto R
}
K=J
L=aK
S:aL=int32(*_u8(a,uint32(K)))
cf=int32(*_u8(a,uint32(L)))
if aL!=cf{goto T
}
aM=1
if aL!=0{K=K+aM
L=L+aM
goto S
}
p=1
f:if p==0{goto g
}
U:Fn15917(m,l0,g)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
g:aN= *_i32(a,uint32(g)+24)
if aN!=0{g=aN
goto O
}
aO= *_i32(a,uint32(l2)+44)
if aO==0{goto e
}
k=aO
V:ch= *_i32(a,uint32(k)+36)
if ch==0{goto W
}
X:aS= *_i32(a,uint32(k)+24)
if aS!=0{k=aS
goto V
}
e:f= *_i32(a,uint32(l2)+12)
if f==0{goto b
}
cl= *_i32(a,uint32(f)+36)
if cl==0{b=f
goto h
}
Q= *_i32(a,uint32(f)+8)
aT=8727185
if Q==aT{goto Y
}
if Q==0{goto Z
}
R=Q
S=aT
aa:aU=int32(*_u8(a,uint32(R)))
cm=int32(*_u8(a,uint32(S)))
if aU!=cm{goto ab
}
aV=1
if aU!=0{R=R+aV
S=S+aV
goto aa
}
r=1
i:if r==0{b=f
goto h
}
cn= *_i32(a,uint32(f)+36)
T= *_i32(a,uint32(cn)+8)
aW=9151943
if T==aW{goto ac
}
if T==0{goto ad
}
U=T
V=aW
ae:aX=int32(*_u8(a,uint32(U)))
co=int32(*_u8(a,uint32(V)))
if aX!=co{goto af
}
aY=1
if aX!=0{U=U+aY
V=V+aY
goto ae
}
s=1
j:if s==0{b=f
goto h
}
cp=Fn15916(m,l0,f,1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(d+4))=cp
aZ= *_i32(a,uint32(f)+24)
if aZ==0{goto b
}
b=aZ
h:cr= *_i32(a,uint32(b)+36)
if cr==0{h=b
goto c
}
W= *_i32(a,uint32(b)+8)
a0=8796765
if W==a0{goto ag
}
if W==0{goto ah
}
X=W
Y=a0
ai:a1=int32(*_u8(a,uint32(X)))
cs=int32(*_u8(a,uint32(Y)))
if a1!=cs{goto aj
}
a2=1
if a1!=0{X=X+a2
Y=Y+a2
goto ai
}
t=1
k:if t==0{goto u
}
ct= *_i32(a,uint32(b)+36)
Z= *_i32(a,uint32(ct)+8)
a3=9151943
if Z==a3{goto ak
}
if Z==0{goto al
}
aa=Z
ab=a3
am:a4=int32(*_u8(a,uint32(aa)))
cu=int32(*_u8(a,uint32(ab)))
if a4!=cu{goto an
}
a5=1
if a4!=0{aa=aa+a5
ab=ab+a5
goto am
}
u=1
l:if u==0{goto u
}
ao=8
v:cD=Fn16003(m,l0,l1,b,ao,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(d)+12)=cD
bi= *_i32(a,uint32(b)+24)
if bi==0{goto b
}
h=bi
c:bj=0
*_i32(a,uint32(c)+28)=bj
cF=Fn15902(m,c+28,bj,l2)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
bk=9543595
*_i32(a,uint32(c)+20)=bk
bl= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+16)=bl
Fn15910(m,l0,h,3033,2,bl,bk,0,9801735,c+16)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
bm= *_i32(a,uint32(c)+28)
if bm==0{goto b
}
cI= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[cI].(func(*base.Module,int32))(m,bm)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
C:bI= *_i32(a,uint32(l0)+28)
aB=bI
goto t
w: *_i32(a,uint32(l0)+124)=0
*_i32(a,uint32(l0)+120)=e
*_i32(a,uint32(j)+32)=e
aB=j
goto t
ao:bU= *_i32(a,uint32(j)+32)
*_i32(a,uint32(bU))=e
goto w
D:bn=0
*_i64(a,uint32(e))=bn
*_i64(a,uint32(e)+8)=bn
*_i32(a,uint32(e)+24)=bJ
*_i32(a,uint32(e)+20)=az
*_i32(a,uint32(e)+16)=C
*_i32(a,uint32(e)+4)=d
j= *_i32(a,uint32(l0)+28)
bM= *_i32(a,uint32(j)+28)
if bM!=0{goto ao
}
*_i32(a,uint32(j)+28)=e
goto w
L: *_i32(a,uint32(l0)+16)=2
bY= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bY+1
bZ= *_i32(a,uint32(l0)+24)
b0= *_i32(a,uint32(l0)+8)
b1= *_i32(a,uint32(l0)+4)
Fn15147(m,bZ,b0,b1,16,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[b3].(func(*base.Module,int32))(m,d)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
M: *_i32(a,uint32(l0)+16)=2
b8= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=b8+1
b9= *_i32(a,uint32(l0)+24)
ca= *_i32(a,uint32(l0)+8)
cb= *_i32(a,uint32(l0)+4)
Fn15147(m,b9,ca,cb,16,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto N
P:D= *_i32(a,uint32(g)+8)
aE=8939413
if D==aE{goto ap
}
if D==0{goto aq
}
E=D
F=aE
ar:aF=int32(*_u8(a,uint32(E)))
cd=int32(*_u8(a,uint32(F)))
if aF!=cd{goto as
}
aG=1
if aF!=0{E=E+aG
F=F+aG
goto ar
}
n=1
m:if n!=0{goto g
}
G= *_i32(a,uint32(g)+8)
aH=9021539
if G==aH{goto at
}
if G==0{goto au
}
H=G
I=aH
av:aI=int32(*_u8(a,uint32(H)))
ce=int32(*_u8(a,uint32(I)))
if aI!=ce{goto aw
}
aJ=1
if aI!=0{H=H+aJ
I=I+aJ
goto av
}
o=1
n:if o==0{goto U
}
goto g
ap:n=1
goto m
aq:n=0
goto m
as:n=0
goto m
at:o=1
goto n
au:o=0
goto n
aw:o=0
goto n
Q:p=1
goto f
R:p=0
goto f
T:p=0
goto f
ax:cj=Fn15912(m,l0,k)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto e
W:N= *_i32(a,uint32(k)+8)
aP=9021539
if N==aP{goto ay
}
if N==0{goto az
}
O=N
P=aP
aA:aQ=int32(*_u8(a,uint32(O)))
ci=int32(*_u8(a,uint32(P)))
if aQ!=ci{goto aB
}
aR=1
if aQ!=0{O=O+aR
P=P+aR
goto aA
}
q=1
o:if q!=0{goto ax
}
goto X
ay:q=1
goto o
az:q=0
goto o
aB:q=0
goto o
Y:r=1
goto i
Z:r=0
goto i
ab:r=0
goto i
ac:s=1
goto j
ad:s=0
goto j
af:s=0
goto j
u:cv= *_i32(a,uint32(b)+36)
if cv==0{h=b
goto c
}
ac= *_i32(a,uint32(b)+8)
a6=8993268
if ac==a6{goto aC
}
if ac==0{goto aD
}
ad=ac
ae=a6
aE:a7=int32(*_u8(a,uint32(ad)))
cw=int32(*_u8(a,uint32(ae)))
if a7!=cw{goto aF
}
a8=1
if a7!=0{ad=ad+a8
ae=ae+a8
goto aE
}
v=1
p:if v==0{goto x
}
cx= *_i32(a,uint32(b)+36)
af= *_i32(a,uint32(cx)+8)
a9=9151943
if af==a9{goto aG
}
if af==0{goto aH
}
ag=af
ah=a9
aI:ba=int32(*_u8(a,uint32(ag)))
cy=int32(*_u8(a,uint32(ah)))
if ba!=cy{goto aJ
}
bb=1
if ba!=0{ag=ag+bb
ah=ah+bb
goto aI
}
w=1
q:if w==0{goto x
}
ao=7
goto v
ag:t=1
goto k
ah:t=0
goto k
aj:t=0
goto k
ak:u=1
goto l
al:u=0
goto l
an:u=0
goto l
x:cz= *_i32(a,uint32(b)+36)
if cz==0{h=b
goto c
}
ai= *_i32(a,uint32(b)+8)
bc=8988935
if ai==bc{goto aK
}
if ai==0{goto aL
}
aj=ai
ak=bc
aM:bd=int32(*_u8(a,uint32(aj)))
cA=int32(*_u8(a,uint32(ak)))
if bd!=cA{goto aN
}
be=1
if bd!=0{aj=aj+be
ak=ak+be
goto aM
}
x=1
r:if x==0{h=b
goto c
}
cB= *_i32(a,uint32(b)+36)
al= *_i32(a,uint32(cB)+8)
bf=9151943
if al==bf{goto aO
}
if al==0{goto aP
}
am=al
an=bf
aQ:bg=int32(*_u8(a,uint32(am)))
cC=int32(*_u8(a,uint32(an)))
if bg!=cC{goto aR
}
bh=1
if bg!=0{am=am+bh
an=an+bh
goto aQ
}
y=1
s:if y==0{h=b
goto c
}
ao=6
goto v
aC:v=1
goto p
aD:v=0
goto p
aF:v=0
goto p
aG:w=1
goto q
aH:w=0
goto q
aJ:w=0
goto q
aK:x=1
goto r
aL:x=0
goto r
aN:x=0
goto r
aO:y=1
goto s
aP:y=0
goto s
aR:y=0
goto s
}
func Fn16211(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,ai,aj,ak,c,al,n,am,E,F,G,an,H,I,d,J int32
var ao,ap,aq,e,ar,o,as,at,au,x,av,K,L,y,aw,ax int32
var p,ay,q,az,aA,aB,aC,N,aD,b,aE,r,aF,aG,aH,z int32
var aI,s,aJ,aK,aL,O,P,Q,A,R,j,aM,f,aN,S,aO int32
var T,aP,aQ,U,aR,aS,aT,aU,aV,g,V,aW,W,aX,aY,aZ int32
var a0,a1,a2,X,Y,a3,t,a4,a5,Z,k,h,aa,a6,a7,a8 int32
var ab,a9,u,ba,ac,bb,bc,bd,ad,be,B,bf,bg,bh,bi,bj int32
var bk,C,bl,bm,bn,bo,ae,l,i,af,bp,bq,ag,br,v,ah int32
var bs,bt,bu,w,bv int32
D=0
ai=m.G0
aj=m.G4
if ai-aj<65536{goto k
}
ak=m.G0
c=ak-48
m.G0=c
if l0==0{goto b
}
if l1!=1{goto l
}
n= *_i32(a,uint32(l0)+20)
if n<=0{goto m
}
E=1
F=n-E
*_i32(a,uint32(l0)+20)=F
G= *_i32(a,uint32(l0)+28)
if n!=E{goto n
}
H=D
o: *_i32(a,uint32(l0)+16)=H
I=G+F<<2
d= *_i32(a,uint32(I))
J=0
*_i32(a,uint32(I))=J
if d==J{goto p
}
ap= *_i32(a,uint32(d))
switch ap-1{case 0,8:goto q
default:}
B=Fn16151(m,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if B==0{goto r
}
s:bh= *_i32(a,uint32(l0)+12)
Fn16146(m,bh,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l0)+12)
bk= *_i32(a,uint32(bj))
C=Fn16212(m,bk,B)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if C==0{goto t
}
u:bn= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[bn].(func(*base.Module,int32))(m,B)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ae= *_i32(a,uint32(l0)+12)
if ae==0{goto d
}
l= *_i32(a,uint32(ae)+200)
if l==0{goto d
}
i= *_i32(a,uint32(l)+4)
if i==0{goto d
}
*_i32(a,uint32(i)+4)=C
af=1
*_i32(a,uint32(i))=af
bp= *_i32(a,uint32(i)+24)
*_i32(a,uint32(l)+4)=bp
*_i32(a,uint32(i)+24)=0
bq= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=bq-af
w=i
e:Fn16145(m,l0,w)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
b:m.G0=c+48
return
k:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(c)+32)=8536904
Fn16140(m,l0,12,9742251,c+32)
a=m.M
al=m.ExcPending
if al==0{goto b
}
a:return
m: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
n:an= *_i32(a,uint32(G+n<<2-8))
H=an
goto o
p: *_i32(a,uint32(c)+16)=9007568
Fn16140(m,l0,10,9742251,c+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
q:aq= *(*int32)(unsafe.Add(a,_consts[66]))
e=m.T0[aq].(func(*base.Module,int32)int32)(m,12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if e!=0{goto v
}
*_i32(a,uint32(l0)+8)=15
o= *_i32(a,uint32(l0)+12)
if o==0{goto g
}
as= *_i32(a,uint32(o)+132)
at= *_i32(a,uint32(o)+128)
Fn15147(m,as,0,at,12,o+136)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
g:x= *_i32(a,uint32(d)+4)
if x==0{t=e
goto h
}
av= *_i32(a,uint32(x))
if av<=0{t=e
goto h
}
K=x
L=e
y=D
w:aw= *_i32(a,uint32(K)+8)
ax= *_i32(a,uint32(aw+y<<2))
p=Fn15408(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
q= *_i32(a,uint32(l0)+12)
if p!=0{goto x
}
*_i32(a,uint32(l0)+8)=15
az= *_i32(a,uint32(q)+132)
aA= *_i32(a,uint32(q)+128)
Fn15147(m,az,0,aA,12,q+136)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+12)
N=aC
y:aD= *_i32(a,uint32(N))
b=Fn16212(m,aD,p)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if b!=0{goto i
}
*_i32(a,uint32(l0)+8)=15
r= *_i32(a,uint32(l0)+12)
if r==0{goto i
}
aF= *_i32(a,uint32(r)+132)
aG= *_i32(a,uint32(r)+128)
Fn15147(m,aF,0,aG,12,r+136)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
i:z=Fn16162(m,L,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if z!=0{goto j
}
*_i32(a,uint32(l0)+8)=15
s= *_i32(a,uint32(l0)+12)
if s==0{goto j
}
aJ= *_i32(a,uint32(s)+132)
aK= *_i32(a,uint32(s)+128)
Fn15147(m,aJ,0,aK,12,s+136)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
j:if b!=0{goto z
}
A:if p!=0{goto B
}
C:X=y+1
Y= *_i32(a,uint32(d)+4)
a3= *_i32(a,uint32(Y))
if X<a3{K=Y
L=z
y=X
goto w
}
t=z
h:a4= *_i32(a,uint32(l0)+12)
Fn16146(m,a4,d)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Z= *_i32(a,uint32(l0)+12)
if Z==0{goto f
}
k= *_i32(a,uint32(Z)+200)
if k==0{goto f
}
h= *_i32(a,uint32(k)+4)
if h==0{goto f
}
*_i32(a,uint32(h)+4)=t
aa=1
*_i32(a,uint32(h))=aa
a6= *_i32(a,uint32(h)+24)
*_i32(a,uint32(k)+4)=a6
*_i32(a,uint32(h)+24)=0
a7= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=a7-aa
Fn16145(m,l0,h)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
v: *_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
goto g
x:N=q
goto y
z:O= *_i32(a,uint32(b)+8)
if O!=0{goto D
}
E:aZ= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[aZ].(func(*base.Module,int32))(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto A
D:P= *_i32(a,uint32(b))
if 0<P{goto F
}
W=O
G:aX= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[aX].(func(*base.Module,int32))(m,W)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto E
F:Q=0
A=Q
R=Q
j=P
H:aM= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(aM+A))
if f==0{g=j
goto c
}
aN= *_i32(a,uint32(f)+4)
if aN!=18{g=j
goto c
}
S= *_i32(a,uint32(f))
if S==0{g=j
goto c
}
aO= *_i32(a,uint32(S)+4)
if aO==18{g=j
goto c
}
T= *_i32(a,uint32(f)+8)
if T!=0{goto I
}
J:U= *_i32(a,uint32(f)+12)
if U!=0{goto K
}
L:aT= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[aT].(func(*base.Module,int32))(m,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b))
g=aV
c:V=R+1
if V<g{A=A+4
R=V
j=g
goto H
}
aW= *_i32(a,uint32(b)+8)
W=aW
goto G
I:aP= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[aP].(func(*base.Module,int32))(m,T)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto J
K:aR= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[aR].(func(*base.Module,int32))(m,U)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto L
B:a1= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[a1].(func(*base.Module,int32))(m,p)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto C
f:ab=Fn16165(m,t)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if ab==0{goto M
}
ad=ab
N:Fn16145(m,l0,ad)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
M: *_i32(a,uint32(l0)+8)=15
u= *_i32(a,uint32(l0)+12)
if u==0{goto O
}
ac=0
bb= *_i32(a,uint32(u)+132)
bc= *_i32(a,uint32(u)+128)
Fn15147(m,bb,ac,bc,12,u+136)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ad=ac
goto N
O:Fn16145(m,l0,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
r:Fn16138(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto s
t:Fn16138(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto u
d:ag=Fn16165(m,C)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if ag!=0{w=ag
goto e
}
*_i32(a,uint32(l0)+8)=15
v= *_i32(a,uint32(l0)+12)
if v==0{goto P
}
ah=0
bs= *_i32(a,uint32(v)+132)
bt= *_i32(a,uint32(v)+128)
Fn15147(m,bs,ah,bt,12,v+136)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
w=ah
goto e
P:w=0
goto e
}
func Fn16724(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,am,an,ao,b,o,p,ap,I,aq,J,ar,as,at,au,i int32
var av,aw,ax,ay,az,aA,aB,aC,K,q,L,d,r,f,s,t int32
var e,N,O,aD,aE,aF,aG,P,Q,R,S,aH,aI,aJ,aK,u int32
var v,T,j,w,x,g,U,V,aL,W,y,aM,aN,aO,k,aP int32
var aQ,aR,aS,aT,aU,X,Y,aV,aW,aX,Z,aY,aZ,a0,aa,z int32
var ab,A,ac,a1,a2,a3,a4,a5,ad,B,a6,a7,a8,a9,ae,af int32
var C,l,n,D,E,ag,ba,bb,bc,bd,be,ah,ai,aj,bf,bg int32
var bh,bi,bj,bk,bl,bm,F,G,bn,bo,bp,c,bq,H,ak,br int32
var al,bs int32
h=0
am=m.G0
an=m.G4
if am-an<65536{goto h
}
ao=m.G0
b=ao-2416
m.G0=b
o=0
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(b)+24)=o
p= *_i32(a,uint32(l0)+2488)
if p==o{i=h
goto c
}
if p==0{goto i
}
ap= *_i32(a,uint32(p))
I=ap
j:if I==0{i=h
goto c
}
aq= *_i32(a,uint32(l0)+2488)
J=Fn18084(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=J{i=J
goto c
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9125522,1719,8496821)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=h
b:bq= *_i32(a,uint32(b)+28)
if bq!=0{goto k
}
e:m.G0=b+2416
return c
h:base.Wasm_trap_unreachable()
for{}
c:av= *_i32(a,uint32(l0)+2684)
aw= *_i32(a,uint32(av)+40)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,b+24)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{c=h
goto b
}
az= *_i32(a,uint32(l0)+2684)
aA= *_i32(a,uint32(az)+44)
aB=m.T0[aA].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,b+8,b+1488,l0+60,b+28)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{c=h
goto b
}
K=0
base.MemoryFill(m,b+32,K,int32(1452))
q= *_i32(a,uint32(b)+24)
L=K-l2
if q!=L{goto l
}
ab=q
m:if ab!=0{goto n
}
ad=0
o:B=1
a6= *_i32(a,uint32(l0)+2684)
a7= *_i32(a,uint32(a6)+4)
a8=m.T0[a7].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,b+32+ad*44,l2,B,0,i)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if 0<a8{goto p
}
aj=0
bf= *_i32(a,uint32(l0)+2460)
if bf!= -1{c=aj
goto b
}
Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9125522,1814,8496821)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
c=aj
goto b
i:I=0
goto j
a:return 0
d:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9125522,G,8496821)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn16699(m,l0,80,F)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c=0
goto b
l:d=b+32
r=q
f=b+1488
s=l1
t=h
q: *_i32(a,uint32(b)+4)=0
if uint32(t)<uint32(r){goto r
}
e=s-r<<4
s:N= *_i32(a,uint32(l0)+2684)
O= *_i32(a,uint32(N)+48)
if O!=0{goto t
}
aG=int32(*_u8(a,uint32(e)))
P=N
Q=aG
u:R=4
S=Q&255
*_i32(a,uint32(d+R))=S
aH= *_i32(a,uint32(e)+4)
*_i32(a,uint32(d))=aH
aI= *_i32(a,uint32(P)+52)
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,e,S,b+R)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto f
}
u=d+20
v= *_i32(a,uint32(b)+4)
*_i32(a,uint32(u))=v
T=d+8
j= *_i32(a,uint32(e)+12)
*_i32(a,uint32(T))=j
w=d+24
x= *_i32(a,uint32(e)+8)
*_i32(a,uint32(w))=x
g= *_i32(a,uint32(l0)+2492)
if g!=0{goto v
}
if v==0{goto g
}
aS=Fn18872(m,f,x,j)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto w
}
aU= *_i32(a,uint32(u))
*_i32(a,uint32(w))=aU
g:X= *_i32(a,uint32(l0)+2684)
Y= *_i32(a,uint32(X)+56)
if Y!=0{goto x
}
Z=X
y:aY= *_i32(a,uint32(Z)+60)
aZ=m.T0[aY].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,i,f,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto z
}
f:c=0
goto b
A:ab=z
goto m
r:e=b+8
goto s
t:aD=m.T0[O].(func(*base.Module,int32,int32)int32)(m,l0,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0)+2684)
P=aF
Q=aD
goto u
z:aa=t+1
z= *_i32(a,uint32(b)+24)
if uint32(aa)<uint32(z+l2){d=d+44
r=z
f=f+28
s=s+16
t=aa
goto q
}
goto A
v:U=141
V=1779
aL= *_i32(a,uint32(g))
W= *_i32(a,uint32(aL)+16)
if W==0{k= -1
goto B
}
y=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,g,v,j+1024,x,j)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if 0<y{goto C
}
D:k=y
B:if k<0{F=U
G=V
goto d
}
*_i32(a,uint32(T))=k
aP= *_i32(a,uint32(u))
*_i32(a,uint32(w))=aP
aQ=Fn18855(m,f,k,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto g
}
F=U
G=V
goto d
C:aN= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=aN+j
aO= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+8)=aO+y
goto D
w:F=786691
G=1784
goto d
x:aV=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,f,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto f
}
aX= *_i32(a,uint32(l0)+2684)
Z=aX
goto y
E:bj= *_i32(a,uint32(l0)+2460)
if bj!= -1{c=A
goto b
}
Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9125522,1806,8496821)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
c=A
goto b
n:A=0
ac=1
a1= *_i32(a,uint32(l0)+2684)
a2= *_i32(a,uint32(a1)+4)
a3=m.T0[a2].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,b+32,ac,ac,A,i)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3<=0{goto E
}
a5= *_i32(a,uint32(b)+24)
ad=a5
goto o
p:ae= *_i32(a,uint32(b)+24)
if ae==L{c=B
goto b
}
af=0
C=l1
l=b+32
n=af
D=ae
E=af
F:if uint32(E)<uint32(D){goto G
}
ag=C-D<<4
H:ba= *_i32(a,uint32(l0)+2684)
bb= *_i32(a,uint32(ba)+64)
bc=m.T0[bb].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,ag,b+1488+n,l)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto I
}
be= *_i32(a,uint32(l+8))
*_i32(a,uint32(l0+n+76))=be
ah=E+1
ai= *_i32(a,uint32(b)+24)
if uint32(ah)<uint32(ai+l2){C=C+16
l=l+44
n=n+28
D=ai
E=ah
goto F
}
c=B
goto b
G:ag=b+8
goto H
I:c=0
goto b
k:H=b+1488
ak=0
J:Fn18876(m,H)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
al=ak+1
bs= *_i32(a,uint32(b)+28)
if uint32(al)<uint32(bs){H=H+28
ak=al
goto J
}
goto e
goto e
}
func Fn17642(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,d4,b,d,O,d5,d6,bv,d7,h,P,Q,d8,d9,t,u int32
var k,aC,bw,aD,bx,A,B,by,bz,aE,bA,bB,aF,bC,bD,bE int32
var bF,bG,R,ea,bH,aG,bI,aH,bJ,aI,bK,bL,bM,bN,bO,S int32
var bP,eb,T,bQ,bR,aJ,aK,U,bS,bT,ec,V,bU,bV,ed,W int32
var bW,bX,bY,bZ,C,b0,ee,X,b1,aL,aM,Y,b2,b3,ef,Z int32
var b4,b5,eg,aa,b6,b7,b8,n,b9,eh,ei,ej,aN,ek,i,ca int32
var ab,ac,el,em,v,w,l,aO,cb,aP,cc,D,E,cd,ce,aQ int32
var cf,cg,aR,ch,ci,cj,ck,cl,ad,en,cm,aS,cn,aT,co,aU int32
var cp,cq,cr,cs,ct,ae,cu,eo,af,cv,cw,aV,aW,ag,cx,cy int32
var ep,ah,cz,cA,eq,ai,cB,cC,cD,cE,F,cF,er,aj,cG,aX int32
var aY,ak,cH,cI,es,al,cJ,cK,et,am,cL,cM,cN,o,aZ,cO int32
var eu,ev,ew,ex,e,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI int32
var eJ,eK,eL,eM,eN,eO,c,a0,cP,cQ,an,cR,ao,ap,eP,cS int32
var eQ,eR,eS,a1,cT,cU,a2,a3,cV,eT,cW,cX,cY,cZ,c0,c1 int32
var j,eU,g,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,eV,x,y,z,dh,G,a4,a5,a6,a7,a8,a9,H,I int32
var di,aq,ba,dj,dk,J,ar,as,at,au,bb,bc,dl,p,q,r int32
var dm,bd,dn,do,dp,dq,av,dr,be,ds,bf,dt,bg,du,bh,dv int32
var bi,dw,K,bj,bk,bl,bm,s,dx,dy,dz,dA,dB,dC,bn,dD int32
var aw,ax,ay,bo,dE,dF,dG,dH,bp,dI,dJ,dK,dL,dM,bq,dN int32
var br,f,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9 int32
var fa,fb,fc,dO,fd,az,bs,fe,dP,bt,L,bu int32
var dQ,ff,fg,dR,fh,fi,aA,dS,fj,fk,dT,fl,fm,dU,dV,dW int64
var fn,fo,dX,dY,dZ,fp,fq,d0,fr,fs,aB,d1,ft,fu,d2,fv int64
var fw,d3 int64
_=d6
N=0
d4=m.G0
b=d4-80
m.G0=b
d= *_i32(a,uint32(l1))
O= *_i32(a,uint32(l1)+4)
d5= *_i32(a,uint32(l1)+12)
if base.B2i32(d5!=N)==0{goto k
}
l:eh=Fn17352(m,l0,l1,24165728,l3)
a=m.M
ei=m.ExcPending
if ei!=0{goto d
}
L=eh
c:m.G0=b+80
return L
m:ej=24165728
aN=0
ek=m.G0
i=ek-16
if l1!=0{goto n
}
ca=aN
o:if ca==0{goto p
}
ab= *_i32(a,uint32(l1))
ac= *(*int32)(unsafe.Add(a,_consts[68]))
el=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if el&4==0{goto q
}
r:v= *(*int32)(unsafe.Add(a,_consts[70]))
w= *_i32(a,uint32(l1)+4)
if v<w{goto s
}
l=w
t:if l<=0{ae=aN
goto u
}
aO=ac
cb=aN
aP=ab
cc=l
v:D= *_i32(a,uint32(aO))
E= *_i32(a,uint32(aP))
cd=D^E
ce=31
aQ=(D-E^E|cd^D)>>(uint(ce)%32)
*_i32(a,uint32(i)+12)=aQ
cf= -1
cg=aQ^cf
*_i32(a,uint32(i)+12)=cg
aR=(E^(D^(E-D)|cd))>>(uint(ce)%32)
*_i32(a,uint32(i)+12)=aR
ch=aR^cf
*_i32(a,uint32(i)+12)=ch
ci=1
cj=ch&(aQ|cb&cg)|aR&ci
ck=4
cl=cc-ci
if cl!=0{aO=aO+ck
cb=cj
aP=aP+ck
cc=cl
goto v
}
ae=cj
u:if v<=w{F=ae
goto e
}
cu=v-l
if cu&1!=0{goto w
}
aV=ae
aW=l
x:if cu==1{F=aV
goto e
}
ag=ac+aW<<2
cx=v-aW
cy=aV
y:ep= *_i32(a,uint32(ag))
if ep!=0{goto z
}
ah= -1
A: *_i32(a,uint32(i)+12)=ah
cz= -1
cA=ah^cz
*_i32(a,uint32(i)+12)=cA
eq= *_i32(a,uint32(ag+4))
if eq!=0{goto B
}
ai=cz
C: *_i32(a,uint32(i)+12)=ai
cB=ai^ -1
*_i32(a,uint32(i)+12)=cB
cC=1
cD=cB&cC|ai&(cA&cC|cy&ah)
cE=cx-2
if cE!=0{ag=ag+8
cx=cE
cy=cD
goto y
}
F=cD
e:if w<=v{o=F
goto a
}
cF=w-l
if cF&1!=0{goto D
}
aX=F
aY=l
E:if cF==1{o=aX
goto a
}
ak=ab+aY<<2
cH=w-aY
cI=aX
F:es= *_i32(a,uint32(ak))
if es!=0{goto G
}
al= -1
H: *_i32(a,uint32(i)+12)=al
cJ= -1
cK=al^cJ
*_i32(a,uint32(i)+12)=cK
et= *_i32(a,uint32(ak+4))
if et!=0{goto I
}
am=cJ
J: *_i32(a,uint32(i)+12)=am
cL=am^ -1
*_i32(a,uint32(i)+12)=cL
cM=cL|am&(cK|cI&al)
cN=cH-2
if cN!=0{ak=ak+8
cH=cN
cI=cM
goto F
}
o=cM
a:aZ=o
K:if aZ==0{goto L
}
if 0<aZ{goto M
}
if l0!=l1{goto N
}
c=d
O:if 17<=O{goto P
}
cY=N
Q:cZ=cY<<2
c0=68-cZ
if c0==0{goto f
}
base.MemoryFill(m,cZ+b,int32(0),c0)
f:c1= *_i32(a,uint32(b)+4)
j=23
eU= *_i32(a,uint32(b))
g=9
*_i32(a,uint32(b))=c1<<(uint(j)%32)|int32(uint32(eU)>>(uint(g)%32))
c2= *_i32(a,uint32(b)+12)
c3= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=c2<<(uint(j)%32)|int32(uint32(c3)>>(uint(g)%32))
*_i32(a,uint32(b)+4)=c3<<(uint(j)%32)|int32(uint32(c1)>>(uint(g)%32))
c4= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=c4<<(uint(j)%32)|int32(uint32(c2)>>(uint(g)%32))
c5= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=c5<<(uint(j)%32)|int32(uint32(c4)>>(uint(g)%32))
c6= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+20)=c6<<(uint(j)%32)|int32(uint32(c5)>>(uint(g)%32))
c7= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=c7<<(uint(j)%32)|int32(uint32(c6)>>(uint(g)%32))
c8= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+28)=c8<<(uint(j)%32)|int32(uint32(c7)>>(uint(g)%32))
c9= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+32)=c9<<(uint(j)%32)|int32(uint32(c8)>>(uint(g)%32))
da= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+36)=da<<(uint(j)%32)|int32(uint32(c9)>>(uint(g)%32))
db= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+40)=db<<(uint(j)%32)|int32(uint32(da)>>(uint(g)%32))
dc= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+44)=dc<<(uint(j)%32)|int32(uint32(db)>>(uint(g)%32))
dd= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+48)=dd<<(uint(j)%32)|int32(uint32(dc)>>(uint(g)%32))
de= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+52)=de<<(uint(j)%32)|int32(uint32(dd)>>(uint(g)%32))
df= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+56)=df<<(uint(j)%32)|int32(uint32(de)>>(uint(g)%32))
dg= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=int32(uint32(dg)>>(uint(g)%32))
*_i32(a,uint32(b)+60)=dg<<(uint(j)%32)|int32(uint32(df)>>(uint(g)%32))
eV= *_i32(a,uint32(c)+64)
*_i32(a,uint32(c)+64)=eV&511
x=c
y=c
z=b
dh=17
dQ=0
R:ff=int64(*_u32(a,uint32(z)))
fg=int64(*_u32(a,uint32(y)))
dR=ff+(dQ+fg)
*_u32(a,uint32(x))=uint32(dR)
G=4
fh=int64(*_u32(a,uint32(z+G)))
fi=int64(*_u32(a,uint32(y+G)))
aA=32
dS=fh+fi+int64(uint64(dR)>>(uint(aA)%64))
*_u32(a,uint32(x+G))=uint32(dS)
a4=8
fj=int64(*_u32(a,uint32(z+a4)))
fk=int64(*_u32(a,uint32(y+a4)))
dT=fj+fk+int64(uint64(dS)>>(uint(aA)%64))
*_u32(a,uint32(x+a4))=uint32(dT)
a5=12
fl=int64(*_u32(a,uint32(z+a5)))
fm=int64(*_u32(a,uint32(y+a5)))
dU=fl+fm+int64(uint64(dT)>>(uint(aA)%64))
*_u32(a,uint32(x+a5))=uint32(dU)
dV=int64(uint64(dU)>>(uint(aA)%64))
a6=16
a7=x+a6
a8=z+a6
a9=y+a6
H=dh-G
if uint32(G)<=uint32(H){x=a7
y=a9
z=a8
dh=H
dQ=dV
goto R
}
if H==0{goto g
}
dW=dV
I=0
di=H
S:fn=int64(*_u32(a,uint32(a8+I)))
fo=int64(*_u32(a,uint32(a9+I)))
dX=fn+(dW+fo)
*_u32(a,uint32(a7+I))=uint32(dX)
dY=int64(uint64(dX)>>32)
aq=I+4
ba=di-1
if ba!=0{dW=dY
I=aq
di=ba
goto S
}
if uint32(H)<4{goto g
}
dj=0
dk=dj
dZ=dY
J=dj
T:ar=J+(a7+aq)
as=J+(a8+aq)
fp=int64(*_u32(a,uint32(as)))
at=J+(a9+aq)
fq=int64(*_u32(a,uint32(at)))
d0=fp+(dZ+fq)
*_u32(a,uint32(ar))=uint32(d0)
au=4
fr=int64(*_u32(a,uint32(as+au)))
fs=int64(*_u32(a,uint32(at+au)))
aB=32
d1=fr+(fs+int64(uint64(d0)>>(uint(aB)%64)))
*_u32(a,uint32(ar+au))=uint32(d1)
bb=8
ft=int64(*_u32(a,uint32(as+bb)))
fu=int64(*_u32(a,uint32(at+bb)))
d2=ft+(fu+int64(uint64(d1)>>(uint(aB)%64)))
*_u32(a,uint32(ar+bb))=uint32(d2)
bc=12
fv=int64(*_u32(a,uint32(as+bc)))
fw=int64(*_u32(a,uint32(at+bc)))
d3=fv+(fw+int64(uint64(d2)>>(uint(aB)%64)))
*_u32(a,uint32(ar+bc))=uint32(d3)
dl=dk+au
if ba!=dl{dk=dl
dZ=int64(uint64(d3)>>(uint(aB)%64))
J=J+16
goto T
}
g:p=b
q=c
r=24166832
dm=17
bd=0
U:dn= *_i32(a,uint32(q))
do=dn-bd
dp= *_i32(a,uint32(r))
*_i32(a,uint32(p))=do-dp
if uint32(dn)<uint32(bd){goto V
}
dq=0
W:av=4
dr= *_i32(a,uint32(q+av))
be=dq-base.B2i32(uint32(do)<uint32(dp))+dr
ds= *_i32(a,uint32(r+av))
*_i32(a,uint32(p+4))=be-ds
bf=8
dt= *_i32(a,uint32(q+bf))
bg=dt-base.B2i32(uint32(be)<uint32(ds))-base.B2i32(uint32(dr)<uint32(be))
du= *_i32(a,uint32(r+bf))
*_i32(a,uint32(p+bf))=bg-du
bh=12
dv= *_i32(a,uint32(q+bh))
bi=dv-base.B2i32(uint32(bg)<uint32(du))-base.B2i32(uint32(dt)<uint32(bg))
dw= *_i32(a,uint32(r+bh))
*_i32(a,uint32(p+bh))=bi-dw
K=base.B2i32(uint32(bi)<uint32(dw))+base.B2i32(uint32(dv)<uint32(bi))
bj=16
bk=p+bj
bl=r+bj
bm=q+bj
s=dm-av
if uint32(av)<=uint32(s){p=bk
q=bm
r=bl
dm=s
bd=K
goto U
}
if s==0{br=K
goto h
}
if s&1!=0{goto X
}
dA=bk
dB=bm
dC=bl
bn=K
dD=s
Y:if s==1{br=bn
goto h
}
aw=dA
ax=dB
ay=dC
bo=bn
dE=dD
Z:dF= *_i32(a,uint32(ax))
dG=dF-bo
dH= *_i32(a,uint32(ay))
*_i32(a,uint32(aw))=dG-dH
bp=4
dI= *_i32(a,uint32(ax+bp))
dJ=base.B2i32(uint32(dG)<uint32(dH))+base.B2i32(uint32(dF)<uint32(bo))
dK=dI-dJ
dL= *_i32(a,uint32(ay+bp))
*_i32(a,uint32(aw+bp))=dK-dL
dM=base.B2i32(uint32(dK)<uint32(dL))+base.B2i32(uint32(dI)<uint32(dJ))
bq=8
dN=dE-2
if dN!=0{aw=aw+bq
ax=ax+bq
ay=ay+bq
bo=dM
dE=dN
goto Z
}
br=dM
h:if br!=0{goto aa
}
f=b
ab:eW= *_i32(a,uint32(f))
*_i32(a,uint32(c))=eW
eX= *_i32(a,uint32(f)+4)
*_i32(a,uint32(c)+4)=eX
eY= *_i32(a,uint32(f)+8)
*_i32(a,uint32(c)+8)=eY
eZ= *_i32(a,uint32(f)+12)
*_i32(a,uint32(c)+12)=eZ
e0= *_i32(a,uint32(f)+16)
*_i32(a,uint32(c)+16)=e0
e1= *_i32(a,uint32(f)+20)
*_i32(a,uint32(c)+20)=e1
e2= *_i32(a,uint32(f)+24)
*_i32(a,uint32(c)+24)=e2
e3= *_i32(a,uint32(f)+28)
*_i32(a,uint32(c)+28)=e3
e4= *_i32(a,uint32(f)+32)
*_i32(a,uint32(c)+32)=e4
e5= *_i32(a,uint32(f)+36)
*_i32(a,uint32(c)+36)=e5
e6= *_i32(a,uint32(f)+40)
*_i32(a,uint32(c)+40)=e6
e7= *_i32(a,uint32(f)+44)
*_i32(a,uint32(c)+44)=e7
e8= *_i32(a,uint32(f)+48)
*_i32(a,uint32(c)+48)=e8
e9= *_i32(a,uint32(f)+52)
*_i32(a,uint32(c)+52)=e9
fa= *_i32(a,uint32(f)+56)
*_i32(a,uint32(c)+56)=fa
fb= *_i32(a,uint32(f)+60)
*_i32(a,uint32(c)+60)=fb
fc= *_i32(a,uint32(f)+64)
*_i32(a,uint32(c)+64)=fc
dO=17
*_i32(a,uint32(l0)+4)=dO
fd= *_i32(a,uint32(l0))
az=dO
bs=fd+68-4
ac:fe= *_i32(a,uint32(bs))
if fe!=0{bt=az
goto ad
}
dP=1
if dP<az{az=az-dP
bs=bs-4
goto ac
}
bt=0
ad: *_i32(a,uint32(l0)+4)=bt
if bt==0{goto ae
}
i:L=1
goto c
k:d6=24166656
bv=0
d7=m.G0
h=d7-16
if l1==0{goto af
}
P= *(*int32)(unsafe.Add(a,_consts[71]))
Q= *_i32(a,uint32(l1))
d8=int32(*_u8(a,uint32(l1)+16))
if d8&4==0{goto ag
}
ah:t= *_i32(a,uint32(l1)+4)
u= *(*int32)(unsafe.Add(a,_consts[72]))
if t<u{goto ai
}
k=u
aj:if k<=0{S=bv
goto ak
}
aC=Q
bw=bv
aD=P
bx=k
al:A= *_i32(a,uint32(aC))
B= *_i32(a,uint32(aD))
by=A^B
bz=31
aE=(A-B^B|by^A)>>(uint(bz)%32)
*_i32(a,uint32(h)+12)=aE
bA= -1
bB=aE^bA
*_i32(a,uint32(h)+12)=bB
aF=(B^(A^(B-A)|by))>>(uint(bz)%32)
*_i32(a,uint32(h)+12)=aF
bC=aF^bA
*_i32(a,uint32(h)+12)=bC
bD=1
bE=bC&(aE|bw&bB)|aF&bD
bF=4
bG=bx-bD
if bG!=0{aC=aC+bF
bw=bE
aD=aD+bF
bx=bG
goto al
}
S=bE
ak:if t<=u{C=S
goto j
}
bP=t-k
if bP&1!=0{goto am
}
aJ=S
aK=k
an:if bP==1{C=aJ
goto j
}
U=Q+aK<<2
bS=t-aK
bT=aJ
ao:ec= *_i32(a,uint32(U))
if ec!=0{goto ap
}
V= -1
aq: *_i32(a,uint32(h)+12)=V
bU= -1
bV=V^bU
*_i32(a,uint32(h)+12)=bV
ed= *_i32(a,uint32(U+4))
if ed!=0{goto ar
}
W=bU
as: *_i32(a,uint32(h)+12)=W
bW=W^ -1
*_i32(a,uint32(h)+12)=bW
bX=1
bY=bW&bX|W&(bV&bX|bT&V)
bZ=bS-2
if bZ!=0{U=U+8
bS=bZ
bT=bY
goto ao
}
C=bY
j:if u<=t{n=C
goto b
}
b0=u-k
if b0&1!=0{goto at
}
aL=C
aM=k
au:if b0==1{n=aL
goto b
}
Y=P+aM<<2
b2=u-aM
b3=aL
av:ef= *_i32(a,uint32(Y))
if ef!=0{goto aw
}
Z= -1
ax: *_i32(a,uint32(h)+12)=Z
b4= -1
b5=Z^b4
*_i32(a,uint32(h)+12)=b5
eg= *_i32(a,uint32(Y+4))
if eg!=0{goto ay
}
aa=b4
az: *_i32(a,uint32(h)+12)=aa
b6=aa^ -1
*_i32(a,uint32(h)+12)=b6
b7=b6|aa&(b5|b3&Z)
b8=b2-2
if b8!=0{Y=Y+8
b2=b8
b3=b7
goto av
}
n=b7
b:b9=n
aA:if b9<0{goto m
}
goto l
af:b9=0-base.B2i32(l1==0)
goto aA
aB:R= *_i32(a,uint32(l1)+4)
ea= *(*int32)(unsafe.Add(a,_consts[72]))
bH=R-ea
if bH!=0{n=bH
goto b
}
aG=0
if R<=aG{n=aG
goto b
}
bI=R<<2-4
aH=bI+P
bJ=R+1
aI=Q+bI
aC:bK= *_i32(a,uint32(aI))
bL= *_i32(a,uint32(aH))
if bK==bL{goto aD
}
if uint32(bL)<uint32(bK){goto aE
}
bO= -1
aF:n=bO
goto b
ag:d9=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if d9&4==0{goto aB
}
goto ah
ai:k=t
goto aj
aD:bM=4
bN=bJ-1
if 2<=bN{aH=aH-bM
bJ=bN
aI=aI-bM
goto aC
}
n=aG
goto b
aE:bO=1
goto aF
am:eb= *_i32(a,uint32(Q+k<<2))
if eb!=0{goto aG
}
T= -1
aH: *_i32(a,uint32(h)+12)=T
bQ=T^ -1
*_i32(a,uint32(h)+12)=bQ
bR=1
aJ=bQ&bR|T&S
aK=k+bR
goto an
aG:T=0
goto aH
ap:V=0
goto aq
ar:W=0
goto as
at:ee= *_i32(a,uint32(P+k<<2))
if ee!=0{goto aI
}
X= -1
aJ: *_i32(a,uint32(h)+12)=X
b1=X^ -1
*_i32(a,uint32(h)+12)=b1
aL=b1|X&C
aM=k+1
goto au
aI:X=0
goto aJ
aw:Z=0
goto ax
ay:aa=0
goto az
d:return 0
n:ca=ej
goto o
p:aZ=base.B2i32(l1==0)-0
goto K
aK:ad= *(*int32)(unsafe.Add(a,_consts[70]))
en= *_i32(a,uint32(l1)+4)
cm=ad-en
if cm!=0{o=cm
goto a
}
aS=0
if ad<=aS{o=aS
goto a
}
cn=ad<<2-4
aT=cn+ab
co=ad+1
aU=ac+cn
aL:cp= *_i32(a,uint32(aU))
cq= *_i32(a,uint32(aT))
if cp==cq{goto aM
}
if uint32(cq)<uint32(cp){goto aN
}
ct= -1
aO:o=ct
goto a
q:em=int32(*_u8(a,uint32(l1)+16))
if em&4==0{goto aK
}
goto r
s:l=v
goto t
aM:cr=4
cs=co-1
if 2<=cs{aT=aT-cr
co=cs
aU=aU-cr
goto aL
}
o=aS
goto a
aN:ct=1
goto aO
w:eo= *_i32(a,uint32(ac+l<<2))
if eo!=0{goto aP
}
af= -1
aQ: *_i32(a,uint32(i)+12)=af
cv=af^ -1
*_i32(a,uint32(i)+12)=cv
cw=1
aV=cv&cw|af&ae
aW=l+cw
goto x
aP:af=0
goto aQ
z:ah=0
goto A
B:ai=0
goto C
D:er= *_i32(a,uint32(ab+l<<2))
if er!=0{goto aR
}
aj= -1
aS: *_i32(a,uint32(i)+12)=aj
cG=aj^ -1
*_i32(a,uint32(i)+12)=cG
aX=cG|aj&F
aY=l+1
goto E
aR:aj=0
goto aS
G:al=0
goto H
I:am=0
goto J
L:cO=0
*_i32(a,uint32(l0)+4)=cO
*_i32(a,uint32(l0)+12)=cO
goto i
M:if l0==l1{L=1
goto c
}
eu=Fn17312(m,l0,l1)
a=m.M
ev=m.ExcPending
if ev!=0{goto d
}
L=base.B2i32(eu!=0)
goto c
N:ew=Fn17313(m,l0,17)
a=m.M
ex=m.ExcPending
if ex!=0{goto d
}
if ew!=0{e= *_i32(a,uint32(l0))
ey= *_i32(a,uint32(d))
*_i32(a,uint32(e))=ey
ez= *_i32(a,uint32(d)+4)
*_i32(a,uint32(e)+4)=ez
eA= *_i32(a,uint32(d)+8)
*_i32(a,uint32(e)+8)=eA
eB= *_i32(a,uint32(d)+12)
*_i32(a,uint32(e)+12)=eB
eC= *_i32(a,uint32(d)+16)
*_i32(a,uint32(e)+16)=eC
eD= *_i32(a,uint32(d)+20)
*_i32(a,uint32(e)+20)=eD
eE= *_i32(a,uint32(d)+24)
*_i32(a,uint32(e)+24)=eE
eF= *_i32(a,uint32(d)+28)
*_i32(a,uint32(e)+28)=eF
eG= *_i32(a,uint32(d)+32)
*_i32(a,uint32(e)+32)=eG
eH= *_i32(a,uint32(d)+36)
*_i32(a,uint32(e)+36)=eH
eI= *_i32(a,uint32(d)+40)
*_i32(a,uint32(e)+40)=eI
eJ= *_i32(a,uint32(d)+44)
*_i32(a,uint32(e)+44)=eJ
eK= *_i32(a,uint32(d)+48)
*_i32(a,uint32(e)+48)=eK
eL= *_i32(a,uint32(d)+52)
*_i32(a,uint32(e)+52)=eL
eM= *_i32(a,uint32(d)+56)
*_i32(a,uint32(e)+56)=eM
eN= *_i32(a,uint32(d)+60)
*_i32(a,uint32(e)+60)=eN
eO= *_i32(a,uint32(d)+64)
*_i32(a,uint32(e)+64)=eO
c=e
goto O
}
L=0
goto c
P:a0=O-16
cP=3
cQ=O&cP
if uint32(cP)<=uint32(O-17){goto aT
}
cT=N
aU:cU=cT<<2
a2=cU+d- -64
a3=cU+b
cV=cQ
aV:eT= *_i32(a,uint32(a2))
*_i32(a,uint32(a3))=eT
cW=4
cX=cV-1
if cX!=0{a2=a2+cW
a3=a3+cW
cV=cX
goto aV
}
aW:if 16<uint32(a0){goto f
}
cY=a0
goto Q
aT:an=0
cR=N
aX:ao=an+b
ap=an+d
eP= *_i32(a,uint32(ap- -64))
*_i32(a,uint32(ao))=eP
cS=4
eQ= *_i32(a,uint32(ap+68))
*_i32(a,uint32(ao+cS))=eQ
eR= *_i32(a,uint32(ap+72))
*_i32(a,uint32(ao+8))=eR
eS= *_i32(a,uint32(ap+76))
*_i32(a,uint32(ao+12))=eS
a1=cR+cS
if a0&-4!=a1{an=an+16
cR=a1
goto aX
}
if cQ==0{goto aW
}
cT=a1
goto aU
V:dq= -1
goto W
X:dx= *_i32(a,uint32(bm))
dy=dx-K
dz= *_i32(a,uint32(bl))
*_i32(a,uint32(bk))=dy-dz
bu=20
dA=p+bu
dB=q+bu
dC=r+bu
bn=base.B2i32(uint32(dy)<uint32(dz))+base.B2i32(uint32(dx)<uint32(K))
dD=s-1
goto Y
aa:f=c
goto ab
ae: *_i32(a,uint32(l0)+12)=0
goto i
}
func Fn20154(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var U,s,k,l,c,n,t,u,v,w,x,y,z,V,A,d int32
var av,i,B,aw,ax,W,ay,az,C,aA,X,aB,Y,Z,D,aa int32
var ab,o,E,ac,p,f,ad,ae,af,ag,F,e,aC,G,aD,aE int32
var aF,aG,H,I,J,K,aH,ah,ai,L,aj,ak,q,N,al,am int32
var r,g,an,ao,ap,aq,O,b,aI,P,aJ,aK,aL,aM,Q,R int32
var S,h,aN,aO,T,aP,aQ,aR,ar,aS,as,aT,at,au,j int32
U= -1
if l0==0{j=U
goto a
}
if l2==0{j=U
goto a
}
if l1==128{goto b
}
if l1==256{goto b
}
if l1==192{goto b
}
return-2
a:return j
b:if l1==128{goto e
}
if l1==192{goto f
}
*_i32(a,uint32(l2)+240)=14
c:s= *_i32(a,uint32(l0))
k=16
l= -16711936
c=8
n=int32(uint32((s^base.I32_rotr(s,k))&l)>>(uint(c)%32))^base.I32_rotr(s,c)
*_i32(a,uint32(l2))=n
t= *_i32(a,uint32(l0)+4)
u=int32(uint32((t^base.I32_rotr(t,k))&l)>>(uint(c)%32))^base.I32_rotr(t,c)
*_i32(a,uint32(l2)+4)=u
v= *_i32(a,uint32(l0)+8)
w=int32(uint32((v^base.I32_rotr(v,k))&l)>>(uint(c)%32))^base.I32_rotr(v,c)
*_i32(a,uint32(l2)+8)=w
x= *_i32(a,uint32(l0)+12)
y=int32(uint32((x^base.I32_rotr(x,k))&l)>>(uint(c)%32))^base.I32_rotr(x,c)
*_i32(a,uint32(l2)+12)=y
if l1==128{goto g
}
D= *_i32(a,uint32(l0)+16)
aa=16
ab= -16711936
o=8
*_i32(a,uint32(l2)+16)=int32(uint32((D^base.I32_rotr(D,aa))&ab)>>(uint(o)%32))^base.I32_rotr(D,o)
E= *_i32(a,uint32(l0)+20)
ac=int32(uint32((E^base.I32_rotr(E,aa))&ab)>>(uint(o)%32))^base.I32_rotr(E,o)
*_i32(a,uint32(l2)+20)=ac
if l1==192{goto h
}
L= *_i32(a,uint32(l0)+24)
aj=16
ak= -16711936
q=8
*_i32(a,uint32(l2)+24)=int32(uint32((L^base.I32_rotr(L,aj))&ak)>>(uint(q)%32))^base.I32_rotr(L,q)
N= *_i32(a,uint32(l0)+28)
al=int32(uint32((N^base.I32_rotr(N,aj))&ak)>>(uint(q)%32))^base.I32_rotr(N,q)
*_i32(a,uint32(l2)+28)=al
am=0
if l1!=256{j=am
goto a
}
r= -192
g=al
an=y
ao=n
ap=u
aq=w
O=24399120
i:b=r+l2
aI= *_i32(a,uint32(O))
P=1020
aJ=int32(*_u8(a,uint32(int32(uint32(g)>>22)&P)+uint32(_consts[74])))
aK=int32(*_u8(a,uint32(int32(uint32(g)>>14)&P)+uint32(_consts[75])))
aL=int32(*_u8(a,uint32(int32(uint32(g)>>6)&P)+uint32(_consts[76])))
aM=int32(*_u8(a,uint32(g&255<<2)+uint32(_consts[77])))
Q=aI^(aJ^(aK<<24^ao^aL<<16^aM<<8))
*_i32(a,uint32(b+224))=Q
R=Q^ap
*_i32(a,uint32(b+228))=R
S=R^aq
*_i32(a,uint32(b+232))=S
h=an^S
*_i32(a,uint32(b+236))=h
if r==0{j=am
goto a
}
aN=int32(*_u8(a,uint32(h&255<<2)+uint32(_consts[74])))
aO= *_i32(a,uint32(b+208))
T=1020
aP=int32(*_u8(a,uint32(int32(uint32(h)>>22)&T)+uint32(_consts[75])))
aQ=int32(*_u8(a,uint32(int32(uint32(h)>>14)&T)+uint32(_consts[76])))
aR=int32(*_u8(a,uint32(int32(uint32(h)>>6)&T)+uint32(_consts[77])))
ar=aN^(aO^aP<<24^aQ<<16^aR<<8)
*_i32(a,uint32(b+240))=ar
aS= *_i32(a,uint32(b+212))
as=aS^ar
*_i32(a,uint32(b+244))=as
aT= *_i32(a,uint32(b+216))
at=aT^as
*_i32(a,uint32(b+248))=at
au=g^at
*_i32(a,uint32(b+252))=au
r=r+32
g=au
an=h
ao=Q
ap=R
aq=S
O=O+4
goto i
e: *_i32(a,uint32(l2)+240)=10
goto c
f: *_i32(a,uint32(l2)+240)=12
goto c
d:j=0
goto a
g:z= -160
V=n
A=24399120
j:d=l2+z
av= *_i32(a,uint32(A))
i= *_i32(a,uint32(d+172))
B=1020
aw=int32(*_u8(a,uint32(int32(uint32(i)>>14)&B)+uint32(_consts[75])))
ax=int32(*_u8(a,uint32(int32(uint32(i)>>6)&B)+uint32(_consts[76])))
W=16
ay=int32(*_u8(a,uint32(i&255<<2)+uint32(_consts[77])))
az=int32(*_u8(a,uint32(int32(uint32(i)>>22)&B)+uint32(_consts[74])))
C=av^(aw<<24^V^ax<<(uint(W)%32)^ay<<8^az)
*_i32(a,uint32(d+176))=C
aA= *_i32(a,uint32(d+164))
X=aA^C
*_i32(a,uint32(d+180))=X
aB= *_i32(a,uint32(d+168))
Y=aB^X
*_i32(a,uint32(d+184))=Y
*_i32(a,uint32(d+188))=i^Y
Z=z+W
if Z!=0{z=Z
V=C
A=A+4
goto j
}
goto d
h:p= -168
f=ac
ad=y
ae=n
af=u
ag=w
F=24399120
k:e=p+l2
aC= *_i32(a,uint32(F))
G=1020
aD=int32(*_u8(a,uint32(int32(uint32(f)>>22)&G)+uint32(_consts[74])))
aE=int32(*_u8(a,uint32(int32(uint32(f)>>14)&G)+uint32(_consts[75])))
aF=int32(*_u8(a,uint32(int32(uint32(f)>>6)&G)+uint32(_consts[76])))
aG=int32(*_u8(a,uint32(f&255<<2)+uint32(_consts[77])))
H=aC^(aD^(aE<<24^ae^aF<<16^aG<<8))
*_i32(a,uint32(e+192))=H
I=H^af
*_i32(a,uint32(e+196))=I
J=I^ag
*_i32(a,uint32(e+200))=J
K=ad^J
*_i32(a,uint32(e+204))=K
if p==0{goto d
}
aH= *_i32(a,uint32(e+184))
ah=aH^K
*_i32(a,uint32(e+208))=ah
ai=f^ah
*_i32(a,uint32(e+212))=ai
p=p+24
f=ai
ad=K
ae=H
af=I
ag=J
F=F+4
goto k
}
func Fn20205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var an,b,P,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,L,c,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,Q,d,aU,p,R,S,aV,T,U,n,V int32
var W,aW,aX,X,Y,Z,aa,ab,ac,ad,aY,aZ,a0,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var f,q,r,s,t,u,v,w,g,h,x,y,z,A,B,C int64
var D,i,be,bf,N,O,bg,ae,e,bh,l,bi,o,bj,af,bk int64
var bl,ag,bm,ah,bn,ai,bo,aj,bp,ak,bq,al,br,am,bs,bt int64
var bu,bv,bw,bx,by,bz,j,E,F,G,H,I,J,K,k int64
an=m.G0
b=an-32
m.G0=b
P=l1&7
if P!=0{ao=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(b)+16)=uint8(ao)
ap=int32(*_u8(a,uint32(l1)+14))
*_u8(a,uint32(b)+17)=uint8(ap)
aq=int32(*_u8(a,uint32(l1)+13))
*_u8(a,uint32(b)+18)=uint8(aq)
ar=int32(*_u8(a,uint32(l1)+12))
*_u8(a,uint32(b)+19)=uint8(ar)
as=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(b)+20)=uint8(as)
at=int32(*_u8(a,uint32(l1)+10))
*_u8(a,uint32(b)+21)=uint8(at)
au=int32(*_u8(a,uint32(l1)+9))
*_u8(a,uint32(b)+22)=uint8(au)
av=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(b)+23)=uint8(av)
aw=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(b)+24)=uint8(aw)
ax=int32(*_u8(a,uint32(l1)+6))
*_u8(a,uint32(b)+25)=uint8(ax)
ay=int32(*_u8(a,uint32(l1)+5))
*_u8(a,uint32(b)+26)=uint8(ay)
az=int32(*_u8(a,uint32(l1)+4))
*_u8(a,uint32(b)+27)=uint8(az)
aA=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(b)+28)=uint8(aA)
aB=int32(*_u8(a,uint32(l1)+2))
*_u8(a,uint32(b)+29)=uint8(aB)
aC=int32(*_u8(a,uint32(l1)+1))
*_u8(a,uint32(b)+30)=uint8(aC)
aD=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(b)+31)=uint8(aD)
}else{f= *_i64(a,uint32(l1)+8)
q=56
r=65280
s=40
t=16711680
u=24
v=4278190080
w=8
*_i64(a,uint32(b)+16)=f<<(uint(q)%64)|f&r<<(uint(s)%64)|(f&t<<(uint(u)%64)|f&v<<(uint(w)%64))|(int64(uint64(f)>>(uint(w)%64))&v|int64(uint64(f)>>(uint(u)%64))&t|(int64(uint64(f)>>(uint(s)%64))&r|int64(uint64(f)>>(uint(q)%64))))
g= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=g<<(uint(q)%64)|g&r<<(uint(s)%64)|(g&t<<(uint(u)%64)|g&v<<(uint(w)%64))|(int64(uint64(g)>>(uint(w)%64))&v|int64(uint64(g)>>(uint(u)%64))&t|(int64(uint64(g)>>(uint(s)%64))&r|int64(uint64(g)>>(uint(q)%64))))
}
if l3!=0{L=0
for{c=l2+L
if l2&7!=0{aE=int32(*_u8(a,uint32(c+15)))
*_u8(a,uint32(b))=uint8(aE)
aF=int32(*_u8(a,uint32(c+14)))
*_u8(a,uint32(b)+1)=uint8(aF)
aG=int32(*_u8(a,uint32(c+13)))
*_u8(a,uint32(b)+2)=uint8(aG)
aH=int32(*_u8(a,uint32(c+12)))
*_u8(a,uint32(b)+3)=uint8(aH)
aI=int32(*_u8(a,uint32(c+11)))
*_u8(a,uint32(b)+4)=uint8(aI)
aJ=int32(*_u8(a,uint32(c+10)))
*_u8(a,uint32(b)+5)=uint8(aJ)
aK=int32(*_u8(a,uint32(c+9)))
*_u8(a,uint32(b)+6)=uint8(aK)
aL=int32(*_u8(a,uint32(c+8)))
*_u8(a,uint32(b)+7)=uint8(aL)
aM=int32(*_u8(a,uint32(c+7)))
*_u8(a,uint32(b)+8)=uint8(aM)
aN=int32(*_u8(a,uint32(c+6)))
*_u8(a,uint32(b)+9)=uint8(aN)
aO=int32(*_u8(a,uint32(c+5)))
*_u8(a,uint32(b)+10)=uint8(aO)
aP=int32(*_u8(a,uint32(c+4)))
*_u8(a,uint32(b)+11)=uint8(aP)
aQ=int32(*_u8(a,uint32(c+3)))
*_u8(a,uint32(b)+12)=uint8(aQ)
aR=int32(*_u8(a,uint32(c+2)))
*_u8(a,uint32(b)+13)=uint8(aR)
aS=int32(*_u8(a,uint32(c+1)))
*_u8(a,uint32(b)+14)=uint8(aS)
aT=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b)+15)=uint8(aT)
}else{h= *_i64(a,uint32(c))
x=56
y=65280
z=40
A=16711680
B=24
C=4278190080
D=8
*_i64(a,uint32(b)+8)=h<<(uint(x)%64)|h&y<<(uint(z)%64)|(h&A<<(uint(B)%64)|h&C<<(uint(D)%64))|(int64(uint64(h)>>(uint(D)%64))&C|int64(uint64(h)>>(uint(B)%64))&A|(int64(uint64(h)>>(uint(z)%64))&y|int64(uint64(h)>>(uint(x)%64))))
i= *_i64(a,uint32(c+8))
*_i64(a,uint32(b))=i<<(uint(x)%64)|i&y<<(uint(z)%64)|(i&A<<(uint(B)%64)|i&C<<(uint(D)%64))|(int64(uint64(i)>>(uint(D)%64))&C|int64(uint64(i)>>(uint(B)%64))&A|(int64(uint64(i)>>(uint(z)%64))&y|int64(uint64(i)>>(uint(x)%64))))
}
Q=16
d=b+Q
aU=int32(*_u8(a,uint32(d)+15))
p=b
R=Q
S=aU
for{aV=int32(*_u8(a,uint32(p)+15))
T=aV^S&255
U=l0+T&15<<4
be= *_i64(a,uint32(U)+8)
bf= *_i64(a,uint32(U))
n=14
N=bf
V=T
O=be
for{W=l0+V&-16
bg= *_i64(a,uint32(W)+8)
ae=4
e=bg^(N<<60|int64(uint64(O)>>(uint(ae)%64)))
bh= *_i64(a,uint32(W))
l=bh^int64(uint64(N)>>(uint(ae)%64))
bi=int64(*_u32(a,uint32(base.I32_wrap_i64(O)&15<<2)+uint32(_consts[78])))
o=l^bi<<32
if base.B2i32(n== -1)==0{aW=int32(*_u8(a,uint32(p+n)))
aX=int32(*_u8(a,uint32(d+n)))
X=aW^aX
Y=15
Z=l0+X&Y<<4
bj= *_i64(a,uint32(Z)+8)
af=4
bk= *_i64(a,uint32(Z))
bl=int64(*_u32(a,uint32(base.I32_wrap_i64(e)&Y<<2)+uint32(_consts[78])))
n=n-1
N=bk^int64(uint64(o)>>(uint(af)%64))^bl<<32
V=X
O=bj^(l<<60|int64(uint64(e)>>(uint(af)%64)))
continue
}
break
break
}
*_u8(a,uint32(d)+7)=uint8(l)
aa=base.I32_wrap_i64(e)
*_u8(a,uint32(d)+15)=uint8(aa)
ag=8
bm=int64(uint64(e)>>(uint(ag)%64))
*_u8(a,uint32(d)+14)=uint8(bm)
ah=16
bn=int64(uint64(e)>>(uint(ah)%64))
*_u8(a,uint32(d)+13)=uint8(bn)
ai=24
bo=int64(uint64(e)>>(uint(ai)%64))
*_u8(a,uint32(d)+12)=uint8(bo)
aj=32
bp=int64(uint64(e)>>(uint(aj)%64))
*_u8(a,uint32(d)+11)=uint8(bp)
ak=40
bq=int64(uint64(e)>>(uint(ak)%64))
*_u8(a,uint32(d)+10)=uint8(bq)
al=48
br=int64(uint64(e)>>(uint(al)%64))
*_u8(a,uint32(d)+9)=uint8(br)
am=56
bs=int64(uint64(e)>>(uint(am)%64))
*_u8(a,uint32(d)+8)=uint8(bs)
bt=int64(uint64(l)>>(uint(ag)%64))
*_u8(a,uint32(d)+6)=uint8(bt)
bu=int64(uint64(l)>>(uint(ah)%64))
*_u8(a,uint32(d)+5)=uint8(bu)
bv=int64(uint64(l)>>(uint(ai)%64))
*_u8(a,uint32(d)+4)=uint8(bv)
bw=int64(uint64(o)>>(uint(aj)%64))
*_u8(a,uint32(d)+3)=uint8(bw)
bx=int64(uint64(o)>>(uint(ak)%64))
*_u8(a,uint32(d)+2)=uint8(bx)
by=int64(uint64(o)>>(uint(al)%64))
*_u8(a,uint32(d)+1)=uint8(by)
bz=int64(uint64(o)>>(uint(am)%64))
*_u8(a,uint32(d))=uint8(bz)
ab=16
ac=R-ab
if ac!=0{p=p+ab
R=ac
S=aa
continue
}
break
break
}
ad=L+16
if uint32(ad)<uint32(l3){L=ad
continue
}
break
break
}
}else{}
if P!=0{aY=int32(*_u8(a,uint32(b)+31))
*_u8(a,uint32(l1))=uint8(aY)
aZ=int32(*_u8(a,uint32(b)+30))
*_u8(a,uint32(l1)+1)=uint8(aZ)
a0=int32(*_u8(a,uint32(b)+29))
*_u8(a,uint32(l1)+2)=uint8(a0)
a1=int32(*_u8(a,uint32(b)+28))
*_u8(a,uint32(l1)+3)=uint8(a1)
a2=int32(*_u8(a,uint32(b)+27))
*_u8(a,uint32(l1)+4)=uint8(a2)
a3=int32(*_u8(a,uint32(b)+26))
*_u8(a,uint32(l1)+5)=uint8(a3)
a4=int32(*_u8(a,uint32(b)+25))
*_u8(a,uint32(l1)+6)=uint8(a4)
a5=int32(*_u8(a,uint32(b)+24))
*_u8(a,uint32(l1)+7)=uint8(a5)
a6=int32(*_u8(a,uint32(b)+23))
*_u8(a,uint32(l1)+8)=uint8(a6)
a7=int32(*_u8(a,uint32(b)+22))
*_u8(a,uint32(l1)+9)=uint8(a7)
a8=int32(*_u8(a,uint32(b)+21))
*_u8(a,uint32(l1)+10)=uint8(a8)
a9=int32(*_u8(a,uint32(b)+20))
*_u8(a,uint32(l1)+11)=uint8(a9)
ba=int32(*_u8(a,uint32(b)+19))
*_u8(a,uint32(l1)+12)=uint8(ba)
bb=int32(*_u8(a,uint32(b)+18))
*_u8(a,uint32(l1)+13)=uint8(bb)
bc=int32(*_u8(a,uint32(b)+17))
*_u8(a,uint32(l1)+14)=uint8(bc)
bd=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(l1)+15)=uint8(bd)
}else{j= *_i64(a,uint32(b)+24)
E=56
F=65280
G=40
H=16711680
I=24
J=4278190080
K=8
*_i64(a,uint32(l1))=j<<(uint(E)%64)|j&F<<(uint(G)%64)|(j&H<<(uint(I)%64)|j&J<<(uint(K)%64))|(int64(uint64(j)>>(uint(K)%64))&J|int64(uint64(j)>>(uint(I)%64))&H|(int64(uint64(j)>>(uint(G)%64))&F|int64(uint64(j)>>(uint(E)%64))))
k= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1)+8)=k<<(uint(E)%64)|k&F<<(uint(G)%64)|(k&H<<(uint(I)%64)|k&J<<(uint(K)%64))|(int64(uint64(k)>>(uint(K)%64))&J|int64(uint64(k)>>(uint(I)%64))&H|(int64(uint64(k)>>(uint(G)%64))&F|int64(uint64(k)>>(uint(E)%64))))
}
m.G0=b+32
return
}
func Fn20228(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,ag,F,U,V,d,l,b,n,o,p,q,s,r,t,u int32
var v,w,x,ah,ai,W,X,Y,aj,G,ak,al,am,Z,aa,ab int32
var an,H,ao,E,ap,aq,ar,y,z,A,B,C,f,D,g,h int32
var i,j,k,ac,ad,as,at,au,av,aw,I,ax,ay,az,aA,aB int32
var aC,J,aD,aE,aF,aG,aH,aI,K,aJ,ae,aK,aL,aM,L,aN int32
var aO,aP,aQ,aR,N,aS,af,aT,aU,aV,O,aW,aX,aY,aZ,a0 int32
var P,a1,Q,a2,a3,a4,R,a5,a6,S,a7,a8,a9,T,ba,bb int32
var c int32
e=0
ag=m.G0
F=ag-16
m.G0=F
if l0==e{c=e
goto b
}
U=1
if l1==0{c=U
goto b
}
V= *_i32(a,uint32(l1))
if V==0{c=U
goto b
}
d=l1
l=0
b=V
n=e
o=e
p=e
q=e
s=e
r=e
t=e
u=e
v=e
w=e
x=e
n:ah=int32(*_u8(a,uint32(b)))
switch ah-105{case 0:goto o
default:y=l
z=n
A=o
B=p
C=q
f=s
D=r
g=t
h=u
i=v
j=w
k=x
case 2:goto p
case 11:goto q
case 12:goto r
}
d:ac=d+20
ad= *_i32(a,uint32(ac))
if ad!=0{d=ac
l=y
b=ad
n=z
o=A
p=B
q=C
s=f
r=D
t=g
u=h
v=i
w=j
x=k
goto n
}
if i==0{goto f
}
as= *_i32(a,uint32(l0)+64)
at=Fn18902(m,i,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto f
}
Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9134324,434,8568917)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
I=0
Fn17930(m,57,104,I,I)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c=I
b:m.G0=F+16
return c
e:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9112514,E,8675234)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(F))=b
Fn17930(m,57,252,9040380,F)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=0
goto b
s:if n==0{y=l
z=d
A=o
B=p
C=q
f=s
D=r
g=t
h=d
i=v
j=w
k=x
goto d
}
E=194
goto e
c:y=l
z=n
A=o
B=p
C=q
f=s
D=r
g=t
h=u
i=v
j=w
k=x
goto d
r:ao=Fn37990(m,8438283,b+1)
a=m.M
if ao==0{goto s
}
goto c
q:al=int32(*_u8(a,uint32(b)+1))
if al!=97{goto c
}
am=int32(*_u8(a,uint32(b)+2))
if am!=103{goto c
}
Z=int32(*_u8(a,uint32(b)+3))
if Z!=0{goto t
}
if o==0{y=l
z=n
A=d
B=p
C=q
f=d
D=r
g=t
h=u
i=v
j=w
k=x
goto d
}
E=181
goto e
p:ak=Fn37990(m,8762351,b+1)
a=m.M
if ak!=0{goto c
}
if p==0{y=l
z=n
A=o
B=d
C=q
f=s
D=r
g=t
h=u
i=v
j=d
k=x
goto d
}
E=149
goto e
o:ai=int32(*_u8(a,uint32(b)+1))
if ai!=118{goto c
}
W=int32(*_u8(a,uint32(b)+2))
if W!=0{goto u
}
if q==0{y=l
z=n
A=o
B=p
C=d
f=s
D=r
g=d
h=u
i=v
j=w
k=x
goto d
}
E=137
goto e
u:if W!=108{goto c
}
X=int32(*_u8(a,uint32(b)+3))
if X!=101{goto v
}
Y=int32(*_u8(a,uint32(b)+4))
if Y!=110{goto w
}
aj=int32(*_u8(a,uint32(b)+5))
G=aj
g:if G!=0{goto c
}
if l==0{y=d
z=n
A=o
B=p
C=q
f=s
D=r
g=t
h=u
i=d
j=w
k=x
goto d
}
E=128
goto e
v:G=101-X
goto g
w:G=110-Y
goto g
t:if Z!=108{goto c
}
aa=int32(*_u8(a,uint32(b)+4))
if aa!=101{goto x
}
ab=int32(*_u8(a,uint32(b)+5))
if ab!=110{goto y
}
an=int32(*_u8(a,uint32(b)+6))
H=an
h:if H!=0{goto c
}
if r==0{y=l
z=n
A=o
B=p
C=q
f=s
D=d
g=t
h=u
i=v
j=w
k=d
goto d
}
E=172
goto e
x:H=101-aa
goto h
y:H=110-ab
goto h
a:return 0
f:if j==0{goto i
}
ay= *_i32(a,uint32(l0)+60)
az=Fn18902(m,j,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto i
}
Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9134324,439,8568917)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
J=0
Fn17930(m,57,104,J,J)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=J
goto b
i:if k==0{goto j
}
aE= *_i32(a,uint32(l0)+784)
aF=Fn18902(m,k,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto j
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9134324,445,8568917)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
K=0
Fn17930(m,57,104,K,K)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=K
goto b
j:if g==0{goto k
}
ae= *_i32(a,uint32(l0)+64)
aK= *_i32(a,uint32(g)+12)
if uint32(aK)<uint32(ae){goto z
}
aO=Fn18932(m,g,l0,ae)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto k
}
Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9134324,457,8568917)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
N=0
Fn17930(m,57,104,N,N)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c=N
goto b
k:if h==0{goto l
}
af= *_i32(a,uint32(l0)+64)
aT= *_i32(a,uint32(h)+12)
if uint32(aT)<uint32(af){goto A
}
aX=Fn18932(m,h,l0+32,af)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto l
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9134324,469,8568917)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
P=0
Fn17930(m,57,104,P,P)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
c=P
goto b
z:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9134324,452,8568917)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
L=0
Fn17930(m,57,109,L,L)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c=L
goto b
l:Q=1
if f==0{c=Q
goto b
}
a2= *_i32(a,uint32(f)+4)
if a2!=5{goto B
}
a6=int32(*_u8(a,uint32(l0)+80))
if a6&2!=0{goto C
}
m:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9134324,480,8568917)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
T=0
Fn17930(m,57,118,T,T)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=T
goto b
A:Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9134324,464,8568917)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
O=0
Fn17930(m,57,109,O,O)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c=O
goto b
B:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9134324,476,8568917)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
R=0
Fn17930(m,57,103,R,R)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
c=R
goto b
D:if S==0{c=Q
goto b
}
bb= *_i32(a,uint32(f)+8)
base.MemoryCopy(m,bb,l0+796,S)
c=Q
goto b
C:S= *_i32(a,uint32(f)+12)
a7= *_i32(a,uint32(l0)+784)
if S==a7{goto D
}
goto m
goto m
}
func Fn21412(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,ap,b,J,aq,ar,K,as,d,at,au,L,av,aw,ax,ay int32
var N,az,O,aA,P,aB,Q,n,e,o,aC,aD,aE,u,aF,aG int32
var R,aH,S,aI,aJ,aK,aL,aM,aN,T,aO,aP,U,V,aQ,aR int32
var aS,aT,v,p,aU,aV,aW,aX,W,h,aY,q,aZ,a0,c,a1 int32
var a2,a3,a4,X,g,w,a5,Y,Z,a6,a7,a8,a9,aa,ba,ab int32
var bb,x,bc,bd,be,bf,bg,r,bh,bi,bj,bk,bl,bm,bn,ac int32
var l,y,bo,bp,bq,br,ad,bs,bt,bu,bv,bw,bx,ae,af,ag int32
var z,A,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,f,ah int32
var bK,ai,B,bL,s,aj,t,C,D,ak,al,bM,bN,E,F,G int32
var am,bO,bP,H,bQ,bR,an,ao,bS,i,j,bT,bU,bV,bW,I int32
k=0
ap=m.G0
b=ap-96
m.G0=b
*_i32(a,uint32(b)+88)=k
*_i32(a,uint32(b)+84)=k
if l1!=0{goto o
}
J=k
p:if J==0{goto q
}
d= *_i32(a,uint32(l1)+8)
if d==0{goto r
}
if l2&1==0{goto s
}
aw= *_i32(a,uint32(l1)+16)
if aw==0{goto t
}
O=Fn17750(m,l1,b+88)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if O!=0{n=k
e=O
o=8419125
goto e
}
i=k
j=0
d:bT= *_i32(a,uint32(b)+88)
Fn18831(m,bT,j,9120825,380)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(b)+84)
Fn18829(m,bV,9120825,381)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
I=i
h:m.G0=b+96
return I
o:J=l0
goto p
q:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9120825,324,8450548)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
K=0
Fn17930(m,57,786690,K,K)
a=m.M
as=m.ExcPending
if as==0{I=k
goto h
}
a:return 0
r:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9120825,329,8450548)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
L=0
Fn17930(m,57,158,L,L)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
I=k
goto h
e:if l2&3==0{S=k
goto i
}
aC= *_i32(a,uint32(l1)+12)
if aC==0{goto u
}
aG= *_i32(a,uint32(l1)+24)
R=Fn17746(m,l1,aG,b+84)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if R!=0{S=R
goto i
}
i=0
j=e
goto d
v:P= *_i32(a,uint32(d)+16)
aB=base.B2i32(P==1172)
if P==1172{goto w
}
Q=8553197
x:n=aB
e=k
o=Q
goto e
s:if l2&2!=0{n=k
e=k
o=8419140
goto e
}
if l2&4!=0{goto v
}
n=1
e=k
o=0
goto e
t:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9120825,345,8450548)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
N=0
Fn17930(m,57,221,N,N)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
i=k
j=k
goto d
w:Q=0
goto x
i:if n!=0{goto j
}
aI=Fn17770(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn17764(m,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+72)=aK
*_i32(a,uint32(b)+68)=aI
*_i32(a,uint32(b)+64)=o
aM=Fn17237(m,l0,9824359,b- -64)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if 0<aM{goto j
}
i=0
j=e
goto d
u:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9120825,356,8450548)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
u=0
Fn17930(m,57,220,u,u)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i=u
j=e
goto d
j:T= *_i32(a,uint32(b)+88)
if T==0{goto y
}
aO=Fn18104(m,l0,9360579,T,e)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{i=0
j=e
goto d
}
y:U= *_i32(a,uint32(b)+84)
if U!=0{goto z
}
if l2&4==0{i=0
j=e
goto d
}
A:aS= *_i32(a,uint32(l1)+44)
aT= *_i32(a,uint32(d)+20)
if aT&1!=0{goto B
}
c=Fn17281(m,aS)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if c==0{goto C
}
Fn17286(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(d))
a4= *_i32(a,uint32(a3)+4)
X= *_i32(a,uint32(d)+8)
if X==0{goto D
}
g=0
w= *_i32(a,uint32(d)+32)
if w!=0{goto E
}
Y=g
F:Z= *_i32(a,uint32(d)+12)
a6=Fn19057(m,a4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+16)=a6
a8=Fn17237(m,l0,9740684,b+16)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8<=0{f=g
goto b
}
aa=Fn17288(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ab=Fn17288(m,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
x=Fn17288(m,c)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if x==0{f=g
goto b
}
bd=Fn17769(m,d,aa,ab,x,c)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{f=g
goto b
}
bf= *_i32(a,uint32(d))
bg= *_i32(a,uint32(bf)+4)
if bg!=407{goto G
}
r=0
bh= *_i32(a,uint32(d))
bi= *_i32(a,uint32(bh)+4)
if bi!=407{l=r
goto f
}
bj= *_i32(a,uint32(d)+44)
if bj==0{l=r
goto f
}
bk= *_i32(a,uint32(d)+48)
if bk==0{l=r
goto f
}
bl= *_i32(a,uint32(d)+52)
if bl==0{goto H
}
bm= *_i32(a,uint32(d)+56)
if bm==0{l=r
goto f
}
bn= *_i32(a,uint32(d)+60)
if bn!=0{goto I
}
ac=683
J:l=ac
f:y=l
K:if y==0{f=g
goto b
}
bo=Fn19057(m,y)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b))=bo
bq=Fn17237(m,l0,9740668,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq<=0{f=g
goto b
}
ad=9361472
L:bs=Fn18103(m,l0,ad,aa)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{f=g
goto b
}
bu=Fn18103(m,l0,9717972,ab)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{f=g
goto b
}
bw=Fn18103(m,l0,9717966,x)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{f=g
goto b
}
ae=0
*_i32(a,uint32(b)+92)=ae
af= *_i32(a,uint32(d)+28)
ag= *_i32(a,uint32(d)+4)
if ag==ae{f=g
goto b
}
switch af-2{case 0:z=9362595
goto g
default:f=g
case 2:goto M
case 4:goto N
}
b:if c!=0{goto O
}
k:Fn17285(m,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
i=f
j=e
goto d
z:V=0
aQ=Fn18104(m,l0,9362091,U,S)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if l2&4==0{i=V
j=e
goto d
}
if aQ==0{i=V
j=e
goto d
}
goto A
B:v=0
p= *_i32(a,uint32(d)+16)
if p==v{i=v
j=e
goto d
}
aU=Fn19057(m,p)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+52)=aU
*_i32(a,uint32(b)+48)=9313372
aW=Fn17237(m,l0,9740193,b+48)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<=0{i=v
j=e
goto d
}
W=0
switch p-713{case 0:goto P
case 1,4,5,6,7,9,11,12,15:q=W
goto l
case 2:goto Q
case 3:goto R
case 8:goto S
case 10:h=24172224
goto c
case 13:goto T
case 14:goto U
case 16:goto V
case 17:goto W
case 18:goto X
case 19:goto Y
case 20:goto Z
case 21:goto aa
default:}
switch p-409{case 0:goto ab
default:q=W
case 6:goto ac
}
l:if q==0{goto ad
}
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=9288190
aZ=Fn17237(m,l0,9740193,b+32)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
i=base.B2i32(0<aZ)
j=e
goto d
c:aY= *_i32(a,uint32(h))
q=aY
goto l
R:h=24172336
goto c
Q:h=24172328
goto c
ac:h=24172320
goto c
P:h=24172312
goto c
ab:h=24172304
goto c
Z:h=24172296
goto c
X:h=24172288
goto c
V:h=24172280
goto c
T:h=24172272
goto c
S:h=24172264
goto c
aa:h=24172256
goto c
Y:h=24172248
goto c
W:h=24172240
goto c
U:h=24172232
goto c
ad:i=1
j=e
goto d
C:i=0
j=e
goto d
D:f=0
goto b
E:a5= *_i32(a,uint32(d)+36)
Y=a5
goto F
G:ad=9361835
goto L
H:y=682
goto K
I:ac=0
goto J
g:A=Fn17795(m,d,ag,af,b+92,c)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if A==0{f=g
goto b
}
bz= *_i32(a,uint32(b)+92)
bA=Fn18104(m,l0,z,bz,A)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(b)+92)
Fn18831(m,bC,A,9120825,246)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bA==0{f=g
goto b
}
bE=Fn18103(m,l0,9612980,X)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{f=g
goto b
}
if Z!=0{goto ae
}
af:if w!=0{goto ag
}
ah:f=1
goto b
N:z=9362549
goto g
M:z=9362569
goto g
ae:bG=Fn18103(m,l0,9612767,Z)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{f=g
goto b
}
goto af
ag:bI=Fn18104(m,l0,9362016,w,Y)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{f=g
goto b
}
goto ah
O:ah= *_i32(a,uint32(c)+36)
if ah!=0{goto ai
}
bK= *_i32(a,uint32(c)+24)
ai=bK-1
*_i32(a,uint32(c)+24)=ai
B= *_i32(a,uint32(c)+32)
bL= *_i32(a,uint32(c)+20)
s= *_i32(a,uint32(bL+ai<<2))
if uint32(B)<=uint32(s){goto m
}
aj= *_i32(a,uint32(c)+12)
t=B-s
*_i32(a,uint32(c)+12)=aj-t
C=1
D=(aj-C)&15
if t&C==0{E=t
F=D
goto n
}
ak=1
al=t-ak
if D!=0{E=al
F=D-ak
goto n
}
bM= *_i32(a,uint32(c)+4)
bN= *_i32(a,uint32(bM)+320)
*_i32(a,uint32(c)+4)=bN
E=al
F=15
n:if B==s+C{goto m
}
G=F
am=E
aj:if G==0{goto ak
}
H=G-1
al:if H!=0{goto am
}
bQ= *_i32(a,uint32(c)+4)
bR= *_i32(a,uint32(bQ)+320)
*_i32(a,uint32(c)+4)=bR
an=15
an:ao=am-2
if ao!=0{G=an
am=ao
goto aj
}
m: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=s
goto k
ai: *_i32(a,uint32(c)+36)=ah-1
goto k
ak:bO= *_i32(a,uint32(c)+4)
bP= *_i32(a,uint32(bO)+320)
*_i32(a,uint32(c)+4)=bP
H=15
goto al
am:an=H-1
goto an
}
func Fn21484(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,X,c,K,e,b,l,n,o,p,q,r,s,t,u,v int32
var w,x,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,L,ax,ay,az,N int32
var O,aA,I,F,aB,aC,aD,y,z,A,B,C,D,f,g,h int32
var i,j,k,P,Q,aE,aF,R,aG,aH,aI,S,G,T,aJ,aK int32
var aL,aM,aN,aO,aP,H,aQ,aR,U,V,aS,aT,W,aU,aV,aW int32
var aX,J,aY,aZ,a0,a1,a2,a3,E int32
var a4 int64
d=0
X=m.G0
c=X-192
m.G0=c
base.MemoryFill(m,c+112,d,int32(80))
*_i32(a,uint32(c)+108)=d
if l0==d{E=d
goto d
}
if l1==0{goto g
}
K= *_i32(a,uint32(l1))
if K==0{goto g
}
e=l1
b=K
l=d
n=d
o=d
p=d
q=d
r=d
s=d
t=d
u=d
v=d
w=d
x=d
j:Y=int32(*_u8(a,uint32(b)))
switch Y-101{case 0:goto k
default:y=l
z=n
A=o
B=p
C=q
D=r
f=s
g=t
h=u
i=v
j=w
k=x
case 6:goto l
}
c:P=e+20
Q= *_i32(a,uint32(P))
if Q!=0{e=P
b=Q
l=y
n=z
o=A
p=B
q=C
r=D
s=f
t=g
u=h
v=i
w=j
x=k
goto j
}
if f!=0{goto m
}
n:if j!=0{goto o
}
p:if h==0{goto h
}
G=0
T=80
base.MemoryFill(m,c+16,G,T)
*_i32(a,uint32(c)+108)=c+112
aJ=Fn18912(m,h,c+108,T)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ==0{E=G
goto d
}
*_i32(a,uint32(c)+108)=c+16
if g!=0{goto q
}
r:aN= *_i32(a,uint32(l0)+20)
Fn17981(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
aP= *_i32(a,uint32(l0))
H=Fn18003(m,aP,c+112,c+16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(l0)+20)=H
if H==0{E=G
goto d
}
if H==0{goto s
}
aR= *_i32(a,uint32(H)+12)
U=1
V=int32(uint32(aR)>>(uint(U)%32))&U
t:if V==0{goto h
}
Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
Fn17929(m,9129421,311,8568038)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
W=0
Fn17930(m,57,183,W,W)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
E=G
d:m.G0=c+192
return E
e:E=0
goto d
g:E=1
goto d
a:y=l
z=n
A=o
B=p
C=q
D=r
f=s
g=t
h=u
i=v
j=w
k=x
goto c
f:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
Fn17929(m,9111179,F,8673136)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(c))=b
Fn17930(m,57,252,9040380,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
goto e
l:ao=int32(*_u8(a,uint32(b)+1))
if ao!=100{goto a
}
ap=int32(*_u8(a,uint32(b)+2))
if ap!=102{goto a
}
aq=int32(*_u8(a,uint32(b)+3))
if aq!=45{goto a
}
ar=int32(*_u8(a,uint32(b)+4))
switch ar-100{case 0:goto u
default:y=l
z=n
A=o
B=p
C=q
D=r
f=s
g=t
h=u
i=v
j=w
k=x
goto c
case 11:goto v
case 16:goto w
case 17:goto x
}
k:Z=int32(*_u8(a,uint32(b)+1))
if Z!=99{goto a
}
aa=int32(*_u8(a,uint32(b)+2))
if aa!=100{goto a
}
ab=int32(*_u8(a,uint32(b)+3))
if ab!=104{goto a
}
ac=int32(*_u8(a,uint32(b)+4))
if ac!=45{goto a
}
ad=int32(*_u8(a,uint32(b)+5))
if ad!=99{goto a
}
ae=int32(*_u8(a,uint32(b)+6))
if ae!=111{goto a
}
af=int32(*_u8(a,uint32(b)+7))
if af!=102{goto a
}
ag=int32(*_u8(a,uint32(b)+8))
if ag!=97{goto a
}
ah=int32(*_u8(a,uint32(b)+9))
if ah!=99{goto a
}
ai=int32(*_u8(a,uint32(b)+10))
if ai!=116{goto a
}
aj=int32(*_u8(a,uint32(b)+11))
if aj!=111{goto a
}
ak=int32(*_u8(a,uint32(b)+12))
if ak!=114{goto a
}
al=int32(*_u8(a,uint32(b)+13))
if al!=45{goto a
}
am=int32(*_u8(a,uint32(b)+14))
if am!=109{goto a
}
an=Fn37990(m,8986118,b+15)
a=m.M
if an!=0{goto a
}
if n==0{y=l
z=e
A=o
B=p
C=q
D=r
f=e
g=t
h=u
i=v
j=w
k=x
goto c
}
F=152
goto f
x:N=int32(*_u8(a,uint32(b)+5))
if N!=107{goto y
}
O=int32(*_u8(a,uint32(b)+6))
if O!=109{goto z
}
aA=int32(*_u8(a,uint32(b)+7))
I=aA
i:if I!=0{goto a
}
if r==0{y=l
z=n
A=o
B=p
C=q
D=e
f=s
g=t
h=u
i=v
j=w
k=e
goto c
}
F=264
goto f
w:az=Fn37990(m,8924492,b+5)
a=m.M
if az!=0{goto a
}
if o==0{y=l
z=n
A=e
B=p
C=q
D=r
f=s
g=t
h=u
i=v
j=e
k=x
goto c
}
F=253
goto f
v:ay=Fn37990(m,8762439,b+5)
a=m.M
if ay!=0{goto a
}
if p==0{y=l
z=n
A=o
B=e
C=q
D=r
f=s
g=t
h=u
i=e
j=w
k=x
goto c
}
F=242
goto f
u:as=int32(*_u8(a,uint32(b)+5))
if as!=105{goto a
}
at=int32(*_u8(a,uint32(b)+6))
if at!=103{goto a
}
au=int32(*_u8(a,uint32(b)+7))
if au!=101{goto a
}
av=int32(*_u8(a,uint32(b)+8))
if av!=115{goto a
}
aw=int32(*_u8(a,uint32(b)+9))
if aw!=116{goto a
}
L=int32(*_u8(a,uint32(b)+10))
if L!=0{goto A
}
if q==0{y=l
z=n
A=o
B=p
C=e
D=r
f=s
g=t
h=e
i=v
j=w
k=x
goto c
}
F=226
goto f
A:if L!=45{goto a
}
ax=Fn37990(m,8559551,b+11)
a=m.M
if ax!=0{goto a
}
if l==0{y=e
z=n
A=o
B=p
C=q
D=r
f=s
g=e
h=u
i=v
j=w
k=x
goto c
}
F=217
goto f
y:I=107-N
goto i
z:I=109-O
goto i
b:return 0
m:aE=Fn18895(m,f,c+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE==0{goto e
}
R= *_i32(a,uint32(c)+16)
if uint32(R-2)<4294967293{goto e
}
*_i32(a,uint32(l0)+12)=R
goto n
o: *_i32(a,uint32(c)+108)=c+112
aG=Fn18912(m,j,c+108,80)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if aG==0{goto e
}
aI=int32(*_u8(a,uint32(c)+112))
if aI!=0{goto B
}
S=0
C: *_i32(a,uint32(l0)+16)=S
goto p
B:a4= *_i64(a,uint32(c)+112)
if a4!=19778338142173528{goto e
}
S=1
goto C
h:if i!=0{goto D
}
E:if k==0{goto g
}
J=0
*_i32(a,uint32(c)+16)=J
aY=Fn18914(m,k,c+16,J,c+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
if aY==0{E=J
goto d
}
a0= *_i32(a,uint32(l0)+24)
Fn18829(m,a0,9129421,339)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
a2= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+24)=a2
a3= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+28)=a3
goto g
q:aL=Fn18912(m,g,c+108,80)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if aL==0{E=G
goto d
}
goto r
s:V=0
goto t
D:aV=Fn18900(m,i,c+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aV==0{goto e
}
aX= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+32)=aX
goto E
}
func Fn22384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,a7,u,v,a8,a9,L,ba,C,bb,bc,N,bd,w,O,be int32
var bf,bg,bh,bi,P,bj,bk,Q,bl,bm,bn,R,bo,D,x,E int32
var y,S,F,T,U,V,G,n,bp,b,l,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,W,bC,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,e,X,Y,bM,bN,H,s,Z,bO,aa,ab,bP,ac,ad int32
var f,bQ,g,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,d int32
var aq,bR,bS,I,t,J,bT,ar,bU,as,at,h,bV,i,au,av int32
var aw,ax,ay,az,aA,aB,aC,aD,aE,aF,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,c,j,aG,cd,aH int32
var ce,cf,z,A,B,cg,ch,ci,cj,ck,aI,cl,cm,cn,o,co int32
var aJ,cp,cq,K,cr,p int32
var q,aK,cs,aL,ct,aM,aN,aO,aP,cu,aQ,cv,aR,aS,aT,cw int64
var cx,aU,cy,cz,k,aV,cA,cB,aW,cC,cD,aX,cE,cF,aY,cG int64
var cH,aZ,cI,cJ,a0,cK,cL,a1,cM,cN,a2,cO,cP,a3,cQ,cR int64
var a4,cS,cT,a5,cU,cV,a6,cW,cX,cY,cZ,c0,c1,c2 int64
r=0
a7=m.G0
u=a7+ -64
m.G0=u
v= *_i32(a,uint32(l0)+4)
if l1==r{goto f
}
if uint32(l3)<=113{goto g
}
C= *_i32(a,uint32(v)+68)
if C==0{goto h
}
w=int32(*_u8(a,uint32(l0)+272))
O=w&2
if w&8!=0{goto i
}
if O==0{D=w
x=l4
E=C
y=l5
goto d
}
Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9129973,582,8750612)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
R=0
Fn17930(m,57,243,R,R)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
p=r
b:m.G0=u- -64
return p
f: *_i32(a,uint32(l2))=114
p=1
goto b
g:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9129973,543,8750612)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
L=0
Fn17930(m,57,106,L,L)
a=m.M
ba=m.ExcPending
if ba==0{p=r
goto b
}
a:return 0
h:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9129973,547,8750612)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
N=0
Fn17930(m,57,221,N,N)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
p=r
goto b
d:S=1
F= *_i32(a,uint32(l0))
T=int32(uint32(D)>>3)&S
U=l0+273
V= *_i32(a,uint32(l0)+528)
G= *_i32(a,uint32(v)+4)
n=0
bp=m.G0
b=bp-512
m.G0=b
l=Fn17984(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=0
*_u8(a,uint32(b)+376)=uint8(br)
q=0
*_i64(a,uint32(b)+368)=q
*_i64(a,uint32(b)+360)=q
*_i64(a,uint32(b)+352)=q
*_i64(a,uint32(b)+344)=q
*_i64(a,uint32(b)+336)=q
*_i64(a,uint32(b)+328)=q
*_i64(a,uint32(b)+320)=q
if l!=0{goto j
}
aJ=n
k:m.G0=b+512
if aJ!= -1{goto l
}
*_i32(a,uint32(l2))=114
p=S
goto b
i:if O==0{goto m
}
P=64
if l5==P{D=w
x=l4
E=C
y=P
goto d
}
Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17929(m,9129973,576,8750612)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Q=0
Fn17930(m,57,166,Q,Q)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
p=r
goto b
m:be= *_i32(a,uint32(l0))
bf=Fn22385(m,be,l4,l5,u)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{p=r
goto b
}
bh=int32(*_u8(a,uint32(l0)+272))
bi= *_i32(a,uint32(v)+68)
D=bh
x=u
E=bi
y=64
goto d
j:bs=Fn18339(m,F,b,114,E,G)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto n
}
o:o=n
c:Fn17985(m,l)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aJ=o
goto k
p:Fn18832(m,b,114)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=Fn17995(m,l,b,114)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{o=n
goto c
}
Fn18328(m,b+384,b,114)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn18832(m,b,114)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
e=b+256
X=b+384
Y=0
bM=m.G0
bN= *_i32(a,uint32(X))
H=Y-bN&1
*_i32(a,uint32(bM-16)+12)=H
s=Y
aK=0
q:Z=e+s
bO= *_i32(a,uint32(s)+uint32(_consts[79]))
aa=X+s
cs=int64(*_u32(a,uint32(aa)))
aL=base.I64_extend_i32_u(bO&H)+(aK+cs)
*_u32(a,uint32(Z))=uint32(aL)
ab=4
bP= *_i32(a,uint32(s)+uint32(_consts[80]))
ct=int64(*_u32(a,uint32(aa+ab)))
aM=32
aN=base.I64_extend_i32_u(bP&H)+(ct+int64(uint64(aL)>>(uint(aM)%64)))
*_u32(a,uint32(Z+ab))=uint32(aN)
aO=int64(uint64(aN)>>(uint(aM)%64))
ac=s+8
if ac!=56{s=ac
aK=aO
goto q
}
ad= *_i32(a,uint32(e)+4)
f=31
bQ= *_i32(a,uint32(e))
g=1
*_i32(a,uint32(e))=ad<<(uint(f)%32)|int32(uint32(bQ)>>(uint(g)%32))
ae= *_i32(a,uint32(e)+12)
af= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=ae<<(uint(f)%32)|int32(uint32(af)>>(uint(g)%32))
*_i32(a,uint32(e)+4)=af<<(uint(f)%32)|int32(uint32(ad)>>(uint(g)%32))
ag= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+12)=ag<<(uint(f)%32)|int32(uint32(ae)>>(uint(g)%32))
ah= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+16)=ah<<(uint(f)%32)|int32(uint32(ag)>>(uint(g)%32))
ai= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+20)=ai<<(uint(f)%32)|int32(uint32(ah)>>(uint(g)%32))
aj= *_i32(a,uint32(e)+28)
*_i32(a,uint32(e)+24)=aj<<(uint(f)%32)|int32(uint32(ai)>>(uint(g)%32))
ak= *_i32(a,uint32(e)+32)
*_i32(a,uint32(e)+28)=ak<<(uint(f)%32)|int32(uint32(aj)>>(uint(g)%32))
al= *_i32(a,uint32(e)+36)
*_i32(a,uint32(e)+32)=al<<(uint(f)%32)|int32(uint32(ak)>>(uint(g)%32))
am= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+36)=am<<(uint(f)%32)|int32(uint32(al)>>(uint(g)%32))
an= *_i32(a,uint32(e)+44)
*_i32(a,uint32(e)+40)=an<<(uint(f)%32)|int32(uint32(am)>>(uint(g)%32))
ao= *_i32(a,uint32(e)+48)
*_i32(a,uint32(e)+44)=ao<<(uint(f)%32)|int32(uint32(an)>>(uint(g)%32))
ap= *_i32(a,uint32(e)+52)
*_i32(a,uint32(e)+52)=base.I32_wrap_i64(aO)<<(uint(f)%32)|int32(uint32(ap)>>(uint(g)%32))
*_i32(a,uint32(e)+48)=ap<<(uint(f)%32)|int32(uint32(ao)>>(uint(g)%32))
d=b+256
aq=0
bR=m.G0
bS= *_i32(a,uint32(d))
I=aq-bS&1
*_i32(a,uint32(bR-16)+12)=I
t=aq
aP=0
r:J=d+t
bT= *_i32(a,uint32(t)+uint32(_consts[79]))
cu=int64(*_u32(a,uint32(J)))
aQ=base.I64_extend_i32_u(bT&I)+(aP+cu)
*_u32(a,uint32(J))=uint32(aQ)
ar=J+4
bU= *_i32(a,uint32(t)+uint32(_consts[80]))
cv=int64(*_u32(a,uint32(ar)))
aR=32
aS=base.I64_extend_i32_u(bU&I)+(cv+int64(uint64(aQ)>>(uint(aR)%64)))
*_u32(a,uint32(ar))=uint32(aS)
aT=int64(uint64(aS)>>(uint(aR)%64))
as=t+8
if as!=56{t=as
aP=aT
goto r
}
at= *_i32(a,uint32(d)+4)
h=31
bV= *_i32(a,uint32(d))
i=1
*_i32(a,uint32(d))=at<<(uint(h)%32)|int32(uint32(bV)>>(uint(i)%32))
au= *_i32(a,uint32(d)+12)
av= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=au<<(uint(h)%32)|int32(uint32(av)>>(uint(i)%32))
*_i32(a,uint32(d)+4)=av<<(uint(h)%32)|int32(uint32(at)>>(uint(i)%32))
aw= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+12)=aw<<(uint(h)%32)|int32(uint32(au)>>(uint(i)%32))
ax= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+16)=ax<<(uint(h)%32)|int32(uint32(aw)>>(uint(i)%32))
ay= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+20)=ay<<(uint(h)%32)|int32(uint32(ax)>>(uint(i)%32))
az= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+24)=az<<(uint(h)%32)|int32(uint32(ay)>>(uint(i)%32))
aA= *_i32(a,uint32(d)+32)
*_i32(a,uint32(d)+28)=aA<<(uint(h)%32)|int32(uint32(az)>>(uint(i)%32))
aB= *_i32(a,uint32(d)+36)
*_i32(a,uint32(d)+32)=aB<<(uint(h)%32)|int32(uint32(aA)>>(uint(i)%32))
aC= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+36)=aC<<(uint(h)%32)|int32(uint32(aB)>>(uint(i)%32))
aD= *_i32(a,uint32(d)+44)
*_i32(a,uint32(d)+40)=aD<<(uint(h)%32)|int32(uint32(aC)>>(uint(i)%32))
aE= *_i32(a,uint32(d)+48)
*_i32(a,uint32(d)+44)=aE<<(uint(h)%32)|int32(uint32(aD)>>(uint(i)%32))
aF= *_i32(a,uint32(d)+52)
*_i32(a,uint32(d)+52)=base.I32_wrap_i64(aT)<<(uint(h)%32)|int32(uint32(aF)>>(uint(i)%32))
*_i32(a,uint32(d)+48)=aF<<(uint(h)%32)|int32(uint32(aE)>>(uint(i)%32))
bW= *(*int32)(unsafe.Add(a,_consts[81]))
Fn18331(m,b,bW,b+256)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn18333(m,b+320,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn18334(m,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn18327(m,b+256)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn18340(m,F,l,T,U,V,G)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{o=n
goto c
}
b3=Fn17992(m,l,b+320,57)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{o=n
goto c
}
b5=Fn17992(m,l,v+9,57)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5==0{o=n
goto c
}
b7=Fn17992(m,l,x,y)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{o=n
goto c
}
b9=Fn17995(m,l,b,114)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{o=n
goto c
}
Fn18328(m,b+256,b,114)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn18832(m,b,114)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
c=b+256
Fn18324(m,c,c,b+448)
a=m.M
Fn18324(m,c,c,24213360)
a=m.M
j=b+384
aG= *_i32(a,uint32(c))
cd= *_i32(a,uint32(j))
aH=aG+cd
*_i32(a,uint32(c))=aH
cw=int64(*_u32(a,uint32(j)+4))
cx=int64(*_u32(a,uint32(c)+4))
aU=cw+(cx+base.I64_extend_i32_u(base.B2i32(uint32(aH)<uint32(aG))))
*_u32(a,uint32(c)+4)=uint32(aU)
cy=int64(*_u32(a,uint32(j)+8))
cz=int64(*_u32(a,uint32(c)+8))
k=32
aV=cy+(cz+int64(uint64(aU)>>(uint(k)%64)))
*_u32(a,uint32(c)+8)=uint32(aV)
cA=int64(*_u32(a,uint32(j)+12))
cB=int64(*_u32(a,uint32(c)+12))
aW=cA+(cB+int64(uint64(aV)>>(uint(k)%64)))
*_u32(a,uint32(c)+12)=uint32(aW)
cC=int64(*_u32(a,uint32(j)+16))
cD=int64(*_u32(a,uint32(c)+16))
aX=cC+(cD+int64(uint64(aW)>>(uint(k)%64)))
*_u32(a,uint32(c)+16)=uint32(aX)
cE=int64(*_u32(a,uint32(j)+20))
cF=int64(*_u32(a,uint32(c)+20))
aY=cE+(cF+int64(uint64(aX)>>(uint(k)%64)))
*_u32(a,uint32(c)+20)=uint32(aY)
cG=int64(*_u32(a,uint32(j)+24))
cH=int64(*_u32(a,uint32(c)+24))
aZ=cG+(cH+int64(uint64(aY)>>(uint(k)%64)))
*_u32(a,uint32(c)+24)=uint32(aZ)
cI=int64(*_u32(a,uint32(j)+28))
cJ=int64(*_u32(a,uint32(c)+28))
a0=cI+(cJ+int64(uint64(aZ)>>(uint(k)%64)))
*_u32(a,uint32(c)+28)=uint32(a0)
cK=int64(*_u32(a,uint32(j)+32))
cL=int64(*_u32(a,uint32(c)+32))
a1=cK+(cL+int64(uint64(a0)>>(uint(k)%64)))
*_u32(a,uint32(c)+32)=uint32(a1)
cM=int64(*_u32(a,uint32(j)+36))
cN=int64(*_u32(a,uint32(c)+36))
a2=cM+(cN+int64(uint64(a1)>>(uint(k)%64)))
*_u32(a,uint32(c)+36)=uint32(a2)
cO=int64(*_u32(a,uint32(j)+40))
cP=int64(*_u32(a,uint32(c)+40))
a3=cO+(cP+int64(uint64(a2)>>(uint(k)%64)))
*_u32(a,uint32(c)+40)=uint32(a3)
cQ=int64(*_u32(a,uint32(j)+44))
cR=int64(*_u32(a,uint32(c)+44))
a4=cQ+(cR+int64(uint64(a3)>>(uint(k)%64)))
*_u32(a,uint32(c)+44)=uint32(a4)
cS=int64(*_u32(a,uint32(j)+48))
cT=int64(*_u32(a,uint32(c)+48))
a5=cS+(cT+int64(uint64(a4)>>(uint(k)%64)))
*_u32(a,uint32(c)+48)=uint32(a5)
cU=int64(*_u32(a,uint32(j)+52))
cV=int64(*_u32(a,uint32(c)+52))
a6=cU+(cV+int64(uint64(a5)>>(uint(k)%64)))
*_u32(a,uint32(c)+52)=uint32(a6)
Fn18325(m,c,c,24213424,base.I32_wrap_i64(int64(uint64(a6)>>(uint(k)%64))))
a=m.M
Fn18832(m,l1,114)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=int32(*_u8(a,uint32(b)+376))
*_u8(a,uint32(l1)+56)=uint8(cf)
cW= *_i64(a,uint32(b)+368)
*_i64(a,uint32(l1)+48)=cW
cX= *_i64(a,uint32(b)+360)
*_i64(a,uint32(l1)+40)=cX
cY= *_i64(a,uint32(b)+352)
*_i64(a,uint32(l1)+32)=cY
cZ= *_i64(a,uint32(b)+344)
*_i64(a,uint32(l1)+24)=cZ
c0= *_i64(a,uint32(b)+336)
*_i64(a,uint32(l1)+16)=c0
c1= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l1)+8)=c1
c2= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l1))=c2
z=0
s:A=z+(l1+57)
B=b+256+z
cg= *_i32(a,uint32(B))
*_u8(a,uint32(A))=uint8(cg)
ch= *_i32(a,uint32(B))
ci=int32(uint32(ch)>>8)
*_u8(a,uint32(A+1))=uint8(ci)
cj=int32(*_u16(a,uint32(B)+2))
*_u8(a,uint32(A+2))=uint8(cj)
ck=int32(*_u8(a,uint32(B)+3))
*_u8(a,uint32(A+3))=uint8(ck)
aI=z+4
if aI!=56{z=aI
goto s
}
Fn18327(m,b+448)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn18327(m,b+384)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn18327(m,b+256)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
o= -1
goto c
n:bu=0
*_u8(a,uint32(b)+56)=uint8(bu)
bv=int32(*_u8(a,uint32(b)))
bw=bv&252
*_u8(a,uint32(b))=uint8(bw)
bx=int32(*_u8(a,uint32(b)+55))
by=bx|128
*_u8(a,uint32(b)+55)=uint8(by)
Fn18328(m,b+448,b,57)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn18340(m,F,l,T,U,V,G)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{goto e
}
W=57
bC=Fn17992(m,l,b+W,W)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{goto e
}
bE=Fn17992(m,l,x,y)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE!=0{goto p
}
e:Fn18832(m,b,114)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto o
l:Fn17928(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn17929(m,9129973,591,8750612)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
K=0
Fn17930(m,57,175,K,K)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
p=K
goto b
}
func Fn22543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var S,T,a0,a1,U,a2,V,a3,v,W,X,a4,Y,Z,w,aa int64
var ab,ac,a5,a6,ad,a7,ae,a8,x,af,ag,a9,ah,ai,o,y int64
var ba,bb,l,bc,bd,be,b,n,bf,aj,d,bg,bh,bi,z,bj int32
var c,h,bk,p,bl,A,bm,bn,bo,bp,bq,ak,B,al,br,bs int32
var bt,am,an,ao,ap,aq,q,ar,i,as,r,C,at,au,j,av int32
var aw,ax,ay,az,D,aA,aB,E,aC,aD,aE,k,aF,aG,aH,aI int32
var aJ,F,aK,aL,G,aM,bu,bv,bw,bx,by,bz,bA,s,e,aN int32
var H,aO,aP,t,I,bB,bC,aQ,aR,J,K,aS,L,bD,bE,aT int32
var bF,bG,bH,aU,N,O,P,aV,aW,aX,Q,aY,R,aZ,bI,bJ int32
var f,bK,bL,g,bM,bN,u int32
S=0
ba=m.G0
bb=m.G4
if ba-bb<65536{goto f
}
l= *_i32(a,uint32(l0)+4)
bc= *_i32(a,uint32(l0)+264)
bd= *_i32(a,uint32(l0)+304)
be=m.G0
b=be-1168
m.G0=b
n=Fn22537(m,l3,l4,l0+8,bc,bd,b,b+1036)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if n==0{goto g
}
aj= *_i32(a,uint32(b)+1036)
d= *_i32(a,uint32(l))
bg= *_i32(a,uint32(d)+128)
if bg==0{goto h
}
c=0
if l2<c{g=c
goto c
}
h= *_i32(a,uint32(d)+144)
bk= *_i32(a,uint32(h)+48)
if l2!=bk{g=c
goto c
}
p= *_i32(a,uint32(d)+148)
bl= *_i32(a,uint32(d)+152)
A= *_i32(a,uint32(h)+12)
bm= *_i32(a,uint32(h)+32)
bn= *_i32(a,uint32(h)+28)
*_i32(a,uint32(b)+1128)=l1
if uint32(l2)<uint32(A){g=c
goto c
}
*_i32(a,uint32(b)+1132)=l2-A
*_i32(a,uint32(b)+1124)=l1+A
bo= *_i32(a,uint32(p)+36)
m.T0[bo].(func(*base.Module,int32))(m,b+1136)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(d)+144)
ak= *_i32(a,uint32(bq)+12)
B=d+ak<<1
al=d+ak*3
br= *_i32(a,uint32(bl)+8)
bs=m.T0[br].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l,l1,B,al,n,aj,b+1072,49)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{f=c
goto b
}
am=bn*bm+7
if 399<uint32(am){f=c
goto b
}
an=3
ao=int32(uint32(am)>>(uint(an)%32))
ap=49-ao
aq= *_i32(a,uint32(h)+16)
q= *_i32(a,uint32(h)+24)
ar=aq-q+7
i=int32(uint32(ar)>>(uint(an)%32))
if uint32(ap)<uint32(i){f=c
goto b
}
as=q+7
r=int32(uint32(as)>>3)
if uint32(ap-i)<uint32(r){f=c
goto b
}
C=b+1072+ao
if i!=0{goto i
}
w=0
j:E=0
if r!=0{goto k
}
G=E
l:aM=b+1136
bu= *_i32(a,uint32(p)+4)
m.T0[bu].(func(*base.Module,int32,int64))(m,aM,w)
a=m.M
bv= *_i32(a,uint32(p)+8)
m.T0[bv].(func(*base.Module,int32,int32))(m,aM,3)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(p)+12)
m.T0[bx].(func(*base.Module,int32,int32))(m,b+1136,G)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn22536(m,l,b+1124,b+1072,B,b+1136,b+1040)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{f=E
goto b
}
s=m.G0
e=s+ -64
m.G0=e
aN= *_i32(a,uint32(l))
H= *_i32(a,uint32(aN)+144)
aO= *_i32(a,uint32(H)+20)
aP= *_i32(a,uint32(H)+24)
t= *_i32(a,uint32(H)+12)
I= *_i32(a,uint32(aN)+148)
bB= *_i32(a,uint32(I)+36)
m.T0[bB].(func(*base.Module,int32))(m,s+-32)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if t!=0{goto m
}
n:if aO!=0{goto o
}
p:N=0
if t==N{R=N
goto e
}
O=e
P=al
aV=t
q:aW=int32(*_u8(a,uint32(O)))
aX=int32(*_u8(a,uint32(P)))
if aW==aX{goto r
}
R=aW-aX
e:aZ=base.B2i32(R==0)
s:Fn18832(m,e,32)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
m.G0=e- -64
if aZ==0{f=E
goto b
}
bJ= *_i32(a,uint32(b)+1132)
f=base.B2i32(bJ==0)
b:Fn18832(m,b+1072,49)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn18832(m,b+1040,32)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
g=f
c:if l3==n{u=g
goto d
}
if b!=n{goto t
}
Fn18832(m,b,1024)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
u=g
d:m.G0=b+1168
return u
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:u=0
goto d
h:Fn17928(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17929(m,9134450,177,8801874)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
z=0
Fn17930(m,57,128,z,z)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
g=z
goto c
i:at=i&3
if 32<=uint32(ar){goto u
}
ay=C
W=S
v:az=at
D=ay
X=W
w:a4=int64(*_u8(a,uint32(D)))
Y=a4|X<<8
aA=1
aB=az-aA
if aB!=0{az=aB
D=D+aA
X=Y
goto w
}
Z=Y
x:w=Z&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(q-aq- -64))%64))
goto j
u:au=i&536870908
j=C
T=S
y:a0=int64(*_u8(a,uint32(j+3)))
a1=int64(*_u8(a,uint32(j+1)))
U=16
a2=int64(*_u8(a,uint32(j)))
V=8
a3=int64(*_u8(a,uint32(j+2)))
v=a0|((a1|(T<<(uint(U)%64)|a2<<(uint(V)%64)))<<(uint(U)%64)|a3<<(uint(V)%64))
av=4
aw=j+av
ax=au-av
if ax!=0{au=ax
j=aw
T=v
goto y
}
if at==0{Z=v
goto x
}
ay=aw
W=v
goto v
k:aC=C+i
aa= -1
aD=r&3
ab=0
if 32<=uint32(as){goto z
}
aI=aC
af=ab
A:aJ=aD
F=aI
ag=af
B:a9=int64(*_u8(a,uint32(F)))
ah=a9|ag<<8
aK=1
aL=aJ-aK
if aL!=0{aJ=aL
F=F+aK
ag=ah
goto B
}
ai=ah
C:G=base.I32_wrap_i64(ai&(aa<<(uint(base.I64_extend_i32_u(q))%64)^aa))
goto l
z:aE=r&536870908
k=aC
ac=ab
D:a5=int64(*_u8(a,uint32(k+3)))
a6=int64(*_u8(a,uint32(k+1)))
ad=16
a7=int64(*_u8(a,uint32(k)))
ae=8
a8=int64(*_u8(a,uint32(k+2)))
x=a5|((a6|(ac<<(uint(ad)%64)|a7<<(uint(ae)%64)))<<(uint(ad)%64)|a8<<(uint(ae)%64))
aF=4
aG=k+aF
aH=aE-aF
if aH!=0{aE=aH
k=aG
ac=x
goto D
}
if aD==0{ai=x
goto C
}
aI=aG
af=x
goto A
m:base.MemoryCopy(m,e,b+1040,t)
goto n
o:aQ= -1
aR=0
K=aR
L=G
y=w
J=K
aS=L
o=y
E:bD= *_i32(a,uint32(I))
m.T0[bD].(func(*base.Module,int32,int32))(m,s+-32,J)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aT=s+ -32
bF= *_i32(a,uint32(I)+4)
m.T0[bF].(func(*base.Module,int32,int64))(m,aT,o)
a=m.M
bG=Fn20894(m,l,aS,b+1124,e,B,aT,e)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{aZ=aR
goto s
}
aU=J+1
if aO!=aU{K=aU
L=base.I32_wrap_i64(o)&int32(int64(aQ<<(uint(aP)%32))^int64(aQ))
y=int64(uint64(o)>>(uint(base.I64_extend_i32_u(aP))%64))
J=K
aS=L
o=y
goto E
}
goto p
r:Q=1
aY=aV-Q
if aY!=0{O=O+Q
P=P+Q
aV=aY
goto q
}
R=N
goto e
t:Fn18831(m,n,aj,9134450,339)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
u=g
goto d
}
func Fn23804(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,q,r,x,s,aD,aE,aa,aF,aG,aH,ab,aI,k,e,l int32
var aJ,aK,ac,ad,aL,aM,aN,t,ae,af,aO,aP,aQ,aR,aS,aT int32
var u,F,ag,ah,aU,aV,aW,aX,y,z,ai,aj,aY,aZ,a0,a1 int32
var A,B,ak,G,b,a2,a3,al,am,a4,a5,a6,a7,n,H,a8 int32
var a9,an,ba,bb,bc,f,bd,c,be,ao,ap,bf,bg,bh,bi,bj int32
var o,bk,I,bl,bm,aq,bn,bo,bp,J,ar,g,p,h,i,d int32
var j,bq,K,P,Q,br,R,S,T,as,at,au,U,av,V,W int32
var L,X,aw,ax,bs,ay,az,v,w,bt,Y,Z,N,bu,bv,bw int32
var C,D,bx,by int32
var aA,aB,aC,O int64
E=0
q= *_i32(a,uint32(l2))
r=int32(*_u16(a,uint32(q)+16))
if base.I32_wrap_i64(int64(base.Ui64(int64(-6148914691236517206))>>(uint(base.I64_extend_i32_u(r))%64)))&1!=0{goto j
}
x= *_i32(a,uint32(l2)+4)
s=int32(*_u16(a,uint32(x)+16))
if base.I32_wrap_i64(int64(base.Ui64(int64(-6148914691236517206))>>(uint(base.I64_extend_i32_u(s))%64)))&1!=0{goto j
}
if r&2==0{goto k
}
aD=int32(*_u8(a,uint32(q)+18))
if aD!=1{goto k
}
aE= *_i32(a,uint32(q)+12)
k=aE
e=x
l=s
d:if l&2==0{goto l
}
aJ=int32(*_u8(a,uint32(e)+18))
if aJ!=1{goto l
}
aK= *_i32(a,uint32(e)+12)
t=aK
g:if t<=0{goto m
}
aA=281474976776193
ae=63
aB=base.I64_extend_i32_u(r&ae)
aC=base.I64_extend_i32_u(s&ae)
af=base.I32_wrap_i64(int64(uint64(aA)>>(uint(aB)%64))&int64(uint64(aA)>>(uint(aC)%64)))
if af&1!=0{goto x
}
u= *_i32(a,uint32(l2))
if base.I32_wrap_i64(int64(base.Ui64(int64(-281474976776194))>>(uint(aB)%64)))&1==0{goto n
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-281474976776194))>>(uint(aC)%64)))&1==0{goto n
}
F=0
if u==F{y=F
goto h
}
ag=int32(*_u16(a,uint32(u)+16))
ah=514
if ag&ah!=ah{goto o
}
aU=int32(*_u8(a,uint32(u)+18))
if aU!=1{goto o
}
aV= *_i32(a,uint32(u)+8)
y=aV
h:z= *_i32(a,uint32(l2)+4)
if z==0{ak=F
goto y
}
ai=int32(*_u16(a,uint32(z)+16))
aj=514
if ai&aj!=aj{goto p
}
aY=int32(*_u8(a,uint32(z)+18))
if aY!=1{goto p
}
aZ= *_i32(a,uint32(z)+8)
A=y
B=aZ
q:if B!=0{goto z
}
ak=0
y:v=0
w=ak
c:Fn22993(m,l0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
C=v
D=w
e:Fn22976(m,D)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn22976(m,C)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
j:return
i:N= *_i32(a,uint32(l0))
bu=int32(*_u8(a,uint32(N)+17))
if bu&144!=0{goto A
}
bw=4
*_u16(a,uint32(N)+16)=uint16(bw)
*_i64(a,uint32(N))=O
r:C=Z
D=Y
goto e
m:Y=0
Z=E
O=1
goto i
l:ac=l&65535
if l&16!=0{goto B
}
if ac&1!=0{goto m
}
aM=Fn22983(m,e,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
t=aM
goto g
k:if r&16!=0{goto C
}
if r&1!=0{k=E
e=x
l=s
goto d
}
aG=Fn22983(m,q,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
ab= *_i32(a,uint32(l2)+4)
aI=int32(*_u16(a,uint32(ab)+16))
k=aG
e=ab
l=aI
goto d
C:aa= *_i32(a,uint32(q)+12)
if r&1024==0{k=aa
e=x
l=s
goto d
}
aF= *_i32(a,uint32(q))
k=aF+aa
e=x
l=s
goto d
a:return
B:ad= *_i32(a,uint32(e)+12)
if ac&1024==0{t=ad
goto g
}
aL= *_i32(a,uint32(e))
t=aL+ad
goto g
b:if i<d{Y=g
Z=h
O=0
goto i
}
bq=int32(*_u8(a,uint32(j)))
K=p
P=i
Q=1
D:br=int32(*_u8(a,uint32(K)))
if bq==br{goto E
}
F:W=1
L=K+W
X=P+W
G:if af&1!=0{goto H
}
aw=1
ax=X-aw
bs=int32(*_i8(a,uint32(L)))
if bs< -64{L=L+aw
X=ax
goto G
}
ay=ax
I:if d<ay{K=L
P=X-2
Q=Q+W
goto D
}
az=0
J:Y=g
Z=h
O=base.I64_extend_i32_u(az)
goto i
z:J=0
if k==J{goto K
}
ar=0
if A==ar{v=ar
w=J
goto c
}
g=J
p=A
h=E
i=k
d=t
j=B
goto b
n:G=0
b=Fn22988(m,u)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if b==0{goto L
}
al=int32(*_u16(a,uint32(b)+16))
am=514
if al&am!=am{goto s
}
a4=int32(*_u8(a,uint32(b)+18))
if a4!=1{goto s
}
a5= *_i32(a,uint32(b)+8)
n=a5
M:if n==0{v=G
w=b
goto c
}
H=int32(*_u16(a,uint32(b)+16))
if H&2==0{goto t
}
a8=int32(*_u8(a,uint32(b)+18))
if a8!=1{goto t
}
a9= *_i32(a,uint32(b)+12)
f=a9
f:bd= *_i32(a,uint32(l2)+4)
c=Fn22988(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if c==0{v=G
w=b
goto c
}
ao=int32(*_u16(a,uint32(c)+16))
ap=514
if ao&ap!=ap{goto u
}
bf=int32(*_u8(a,uint32(c)+18))
if bf!=1{goto u
}
bg= *_i32(a,uint32(c)+8)
o=bg
N:if o==0{goto O
}
I=int32(*_u16(a,uint32(c)+16))
if I&2==0{goto v
}
bl=int32(*_u8(a,uint32(c)+18))
if bl!=1{goto v
}
bm= *_i32(a,uint32(c)+12)
g=b
p=n
h=c
i=f
d=bm
j=o
goto b
x:aO= *_i32(a,uint32(l2))
aP=Fn22979(m,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(l2)+4)
aS=Fn22979(m,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
A=aP
B=aS
goto q
o:if ag&1!=0{y=0
goto h
}
aW=Fn22866(m,u,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
y=aW
goto h
p:if ai&1!=0{v=0
w=F
goto c
}
a0=Fn22866(m,z,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
A=y
B=a0
goto q
L:Fn22993(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
C=G
D=0
goto e
s:if al&1!=0{v=G
w=b
goto c
}
a6=Fn22866(m,b,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
n=a6
goto M
t:if H&16!=0{goto P
}
if H&1!=0{f=0
goto f
}
bb=Fn22983(m,b,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
f=bb
goto f
P:an= *_i32(a,uint32(b)+12)
if H&1024==0{f=an
goto f
}
ba= *_i32(a,uint32(b))
f=ba+an
goto f
u:if ao&1!=0{goto Q
}
bi=Fn22866(m,c,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
o=bi
goto N
Q:Fn22993(m,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
C=c
D=b
goto e
O:Fn22993(m,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
C=c
D=b
goto e
v:if I&16!=0{goto R
}
if I&1!=0{g=b
p=n
h=c
i=f
d=0
j=o
goto b
}
bo=Fn22983(m,c,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
g=b
p=n
h=c
i=f
d=bo
j=o
goto b
R:aq= *_i32(a,uint32(c)+12)
if I&1024==0{g=b
p=n
h=c
i=f
d=aq
j=o
goto b
}
bn= *_i32(a,uint32(c))
g=b
p=n
h=c
i=f
d=bn+aq
j=o
goto b
K:g=J
p=A
h=E
i=k
d=t
j=B
goto b
E:R=0
if d==R{V=R
goto w
}
S=K
T=j
as=d
S:at=int32(*_u8(a,uint32(S)))
au=int32(*_u8(a,uint32(T)))
if at==au{goto T
}
V=at-au
w:if V==0{az=Q
goto J
}
goto F
T:U=1
av=as-U
if av!=0{S=S+U
T=T+U
as=av
goto S
}
V=R
goto w
H:ay=P
goto I
A:Fn22916(m,N,O)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto r
goto r
}
func Fn23839(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,ai,E,aj,ak,al,am,b,F,an,ao,ap,G,aq,H,I int32
var J,w,ar,as,K,c,L,N,at,au,av,aw,ax,g,l,q int32
var ay,az,O,aA,aB,aC,d,x,P,Q,aD,aE,aF,r,y,aG int32
var s,aH,aI,aJ,j,aK,z,R,S,T,e,A,U,h,V,B int32
var W,C,X,Y,t,aL,aM,Z,aN,aO,aP,n,aa,aQ,aR,aS int32
var ab,aT,aU,aV,aW,o,u,ac,aX,k,ad,ae,aY,aZ,a0,a1 int32
var a2,i,p,v,a3,a4,af,a5,a6,a7,f,ag,ah,a8,a9,ba int32
var bb,bc,bd int64
D=0
ai= *_i32(a,uint32(l2))
bb=int64(*_u16(a,uint32(ai)+16))
if int64(1)<<(uint(bb)%64)&-6148914691236517206!=0{goto c
}
E= *_i32(a,uint32(l0)+8)
aj=int32(*_i16(a,uint32(E)+16))
if 0<=aj{goto s
}
am= *_i32(a,uint32(E)+8)
b=am
t:if b==0{goto c
}
F= *_i32(a,uint32(b)+12)
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+20)
ap= *_i32(a,uint32(ao)+120)
*_i32(a,uint32(b)+12)=ap
if l1==1{goto u
}
c= *_i32(a,uint32(l2)+4)
if F!=0{goto v
}
t=int32(*_u16(a,uint32(c)+16))
if t&2==0{goto i
}
aL=int32(*_u8(a,uint32(c)+18))
if aL!=1{goto i
}
aM= *_i32(a,uint32(c)+12)
n=aM
d: *_i32(a,uint32(b)+28)=n
b:aX= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aX+1
k= *_i32(a,uint32(l2))
ad=int32(*_u16(a,uint32(k)+16))
ae=514
if ad&ae!=ae{goto j
}
aY=int32(*_u8(a,uint32(k)+18))
if aY!=1{goto j
}
aZ= *_i32(a,uint32(k)+8)
i=k
p=aZ
k:v=int32(*_u16(a,uint32(i)+16))
if v&2==0{goto l
}
a3=int32(*_u8(a,uint32(i)+18))
if a3!=1{goto l
}
a4= *_i32(a,uint32(i)+12)
f=a4
e:if p==0{goto c
}
ag= *_i32(a,uint32(b)+16)
ah=ag+f
a8= *_i32(a,uint32(b)+8)
if uint32(a8)<=uint32(ah){goto w
}
if f==0{goto c
}
*_i32(a,uint32(b)+16)=ah
if f==0{goto c
}
ba= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,ba+ag,p,f)
c:return
s:ak=Fn23012(m,l0,36)
a=m.M
al=m.ExcPending
if al==0{b=ak
goto t
}
a:return
u:if F==0{*_i32(a,uint32(b)+28)=1
goto b
}
bc=int64(*_u32(a,uint32(b)+8))
bd=int64(*_u32(a,uint32(b)+16))
if uint64(bc)<=uint64(bd+1){goto x
}
H=1
y:I=H+1
z:J= *_i32(a,uint32(b)+16)
w=1
*_i32(a,uint32(b)+16)=J+w
ar= *_i32(a,uint32(b)+4)
as=44
*_u8(a,uint32(J+ar))=uint8(as)
K=I-w
if uint32(w)<uint32(K){I=K
goto z
}
goto b
x:G=Fn22867(m,b,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if G<=0{goto b
}
H=G
goto y
f:ac= *_i32(a,uint32(b)+24)
if 0<ac{goto A
}
B: *_i32(a,uint32(u))=o
goto b
g:aU=7
*_u8(a,uint32(b)+20)=uint8(aU)
aV= *_i32(a,uint32(b)+12)
if aV==0{goto b
}
Fn22869(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
m:aQ= *_i32(a,uint32(b)+24)
aR=Fn22857(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto g
}
ab=Fn22861(m,y,base.I64_extend_i32_u(aQ<<2))
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ab!=0{o=ab
u=aa
goto f
}
goto g
v:L=int32(*_u16(a,uint32(c)+16))
N=514
if L&N!=N{goto n
}
at=int32(*_u8(a,uint32(c)+18))
if at!=1{goto n
}
au= *_i32(a,uint32(c)+8)
g=c
l=au
o:q=int32(*_u16(a,uint32(g)+16))
if q&2==0{goto p
}
ay=int32(*_u8(a,uint32(g)+18))
if ay!=1{goto p
}
az= *_i32(a,uint32(g)+12)
d=az
h:x=0
if l==x{r=x
goto q
}
P= *_i32(a,uint32(b)+16)
Q=P+d
aD= *_i32(a,uint32(b)+8)
if uint32(aD)<=uint32(Q){goto C
}
if d==0{r=x
goto q
}
*_i32(a,uint32(b)+16)=Q
if d==0{goto r
}
aF= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,aF+P,l,d)
r:r=d
q:y= *_i32(a,uint32(b)+32)
aG= *_i32(a,uint32(b)+28)
if aG==r{goto D
}
s=b+32
if y!=0{aa=s
goto m
}
aH= *_i32(a,uint32(b)+24)
aI=Fn22857(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{goto g
}
j=Fn22859(m,base.I64_extend_i32_u(aH<<2+4))
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if j==0{goto g
}
z= *_i32(a,uint32(b)+24)
if z<2{o=j
u=s
goto f
}
R=z-1
S=7
T=R&S
e= *_i32(a,uint32(b)+28)
if uint32(S)<=uint32(z-2){goto E
}
W=D
F:C=j+W<<2
X=T
G: *_i32(a,uint32(C))=e
Y=X-1
if Y!=0{C=C+4
X=Y
goto G
}
o=j
u=s
goto f
n:if L&1!=0{g=c
l=0
goto o
}
av=Fn22866(m,c,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l2)+4)
g=ax
l=av
goto o
p:if q&16!=0{goto H
}
if q&1!=0{d=0
goto h
}
aB=Fn22983(m,g,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d=aB
goto h
H:O= *_i32(a,uint32(g)+12)
if q&1024==0{d=O
goto h
}
aA= *_i32(a,uint32(g))
d=aA+O
goto h
C:Fn22863(m,b,l,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto r
D:if y==0{goto b
}
aa=b+32
goto m
E:A=0
U=D
I:h=A+j
*_i32(a,uint32(h))=e
*_i32(a,uint32(h+28))=e
*_i32(a,uint32(h+24))=e
*_i32(a,uint32(h+20))=e
*_i32(a,uint32(h+16))=e
*_i32(a,uint32(h+12))=e
V=8
*_i32(a,uint32(h+V))=e
*_i32(a,uint32(h+4))=e
B=U+V
if R&-8!=B{A=A+32
U=B
goto I
}
if T==0{o=j
u=s
goto f
}
W=B
goto F
i:if t&16!=0{goto J
}
if t&1!=0{n=0
goto d
}
aO=Fn22983(m,c,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
n=aO
goto d
J:Z= *_i32(a,uint32(c)+12)
if t&1024==0{n=Z
goto d
}
aN= *_i32(a,uint32(c))
n=aN+Z
goto d
A: *_i32(a,uint32(o+ac<<2-4))=r
goto B
j:if ad&1!=0{i=k
p=0
goto k
}
a0=Fn22866(m,k,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l2))
i=a2
p=a0
goto k
l:if v&16!=0{goto K
}
if v&1!=0{f=0
goto e
}
a6=Fn22983(m,i,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
f=a6
goto e
K:af= *_i32(a,uint32(i)+12)
if v&1024==0{f=af
goto e
}
a5= *_i32(a,uint32(i))
f=a5+af
goto e
w:Fn22863(m,b,p,f)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
return
}
func Fn23866(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,ep,eq,er,h,es,l,n,aA,et,eu,b9,F,ev,ew,ex int32
var ey,G,ca,cb,ez,eA,eB,eC,o,cc,p,aB,eD,eE,cd,H int32
var eF,eG,eH,eI,eJ,eK,ce,cf,eL,W,aC,aD,cg,eM,X,eN int32
var eO,eP,eQ,ch,eR,eS,aE,i,ci,Y,eT,cj,Z,ck,eU,cl int32
var aF,eV,cm,eW,eX,cn,eY,co,aG,eZ,I,e0,aH,cp,aI,d int32
var b,J,e1,cq,aJ,e2,cr,e3,e4,aK,e5,e6,e7,cs,aa,ct int32
var e8,cu,e9,fa,fb,fc,fd,cv,fe,cw,ff,cx,cy,fg,fh,fi int32
var aL,aM,fj,aN,cz,aO,fk,cA,cB,aP,fl,aQ,ab,cC,fm,fn int32
var cD,fo,fp,aR,cE,fq,fr,fs,cF,cG,cH,ac,aS,ft,fu,fv int32
var aT,aU,fw,fx,cI,cJ,fy,fz,cK,aV,cL,fA,aW,aX,fB,fC int32
var aY,fD,fE,ad,ae,K,cM,cN,cO,fF,cP,aZ,L,a0,a1,cQ int32
var a2,a3,cR,a4,cS,N,cT,cU,cV,fG,a5,a6,O,fH,a7,fI int32
var fJ,a8,a9,ba,af,e,c,P,fK,cW,bb,fL,cX,fM,fN,bc int32
var fO,fP,fQ,cY,ag,cZ,fR,c0,fS,fT,fU,fV,fW,c1,fX,c2 int32
var fY,c3,c4,fZ,f0,f1,bd,be,f2,bf,c5,bg,f3,c6,c7,bh int32
var f4,bi,ah,c8,f5,f6,c9,f7,f8,bj,da,f9,ga,gb,db,dc int32
var dd,ai,bk,gc,gd,ge,bl,bm,gf,gg,de,df,gh,gi,dg,bn int32
var dh,gj,bo,bp,gk,gl,bq,gm,gn,aj,ak,Q,di,dj,dk,gp int32
var dl,br,R,bs,bt,dm,bu,bv,dn,bw,do,S,dp,dq,dr,gq int32
var bx,by,T,gr,bz,gs,gt,bA,al,ds,bB,am,bC,bD,gu,bE int32
var dt,gv,du,dv,an,gw,dw,gx,gy,gz,gA,gB,gC,gD,gE,gF int32
var gG,gH,gI int32
var dx,gJ,gK,q,gL,dy,gM,r,ao,U,dz,dA,bF,dB,ap,dC int64
var dD,bG,aq,dE,bH,dF,bI,bJ,dG,dH,dI,s,y,bK,dJ,dK int64
var dL,bL,bM,ar,bN,dM,dN,j,gN,gO,gP,gQ,dO,dP,dQ,as int64
var dR,bO,dS,dT,t,dU,dV,at,bP,bQ,dW,bR,z,bS,u,dX int64
var dY,A,f,au,V,dZ,d0,bT,d1,av,d2,d3,bU,aw,d4,bV int64
var d5,bW,bX,d6,d7,d8,v,B,bY,d9,ea,eb,bZ,b0,ax,b1 int64
var ec,ed,k,gR,gS,gT,gU,ee,ef,eg,ay,eh,b2,ei,ej,w int64
var ek,el,az,b3,b4,em,b5,C,b6,x,en,eo,D,g int64
var b7,b8 float64
_,_,_,_=ey,eI,gC,gE
E=0
dx=0
ep=m.G0
eq=m.G4
if ep-eq<65536{goto ac
}
er=m.G0
h=er-320
m.G0=h
es= *_i32(a,uint32(l0))
l= *_i32(a,uint32(es)+20)
n= *_i32(a,uint32(l2))
aA=int32(*_u16(a,uint32(n)+16))
if aA&36!=0{goto ad
}
if aA&8!=0{goto ae
}
if aA&18==0{q=dx
goto f
}
et= *_i32(a,uint32(n)+8)
if et==0{q=dx
goto f
}
eu=m.G0
b9=16
F=eu-b9
m.G0=F
*_i64(a,uint32(F)+8)=0
ev= *_i32(a,uint32(n)+8)
ew= *_i32(a,uint32(n)+12)
ex=int32(*_u8(a,uint32(n)+18))
ey=Fn23037(m,ev,F+8,ew,ex)
a=m.M
gK= *_i64(a,uint32(F)+8)
m.G0=F+b9
q=gK
f:G= *_i32(a,uint32(l2)+4)
if G==0{o=E
goto p
}
ca=int32(*_u16(a,uint32(G)+16))
cb=514
if ca&cb!=cb{goto w
}
ez=int32(*_u8(a,uint32(G)+18))
if ez!=1{goto w
}
eA= *_i32(a,uint32(G)+8)
o=eA
p:cc=base.I32_wrap_i64(q)
p= *_i32(a,uint32(l2)+8)
aB=int32(*_u16(a,uint32(p)+16))
if aB&36!=0{goto af
}
if aB&8!=0{goto ag
}
dy=0
if aB&18==0{r=dy
goto g
}
eD= *_i32(a,uint32(p)+8)
if eD==0{r=dy
goto g
}
eE=m.G0
cd=16
H=eE-cd
m.G0=H
*_i64(a,uint32(H)+8)=0
eF= *_i32(a,uint32(p)+8)
eG= *_i32(a,uint32(p)+12)
eH=int32(*_u8(a,uint32(p)+18))
eI=Fn23037(m,eF,H+8,eG,eH)
a=m.M
gM= *_i64(a,uint32(H)+8)
m.G0=H+cd
r=gM
g:eJ= *_i32(a,uint32(l)+16)
eK= *_i32(a,uint32(eJ+cc<<4))
ce= *_i32(a,uint32(l)+364)
*_i32(a,uint32(l)+364)=0
cf=Fn23854(m,h+32,eK,l,o,base.B2i32(cc==1))
a=m.M
eL=m.ExcPending
if eL!=0{goto e
}
if cf==0{goto ah
}
X=cf
ai:Fn23861(m,h+32)
a=m.M
eN=m.ExcPending
if eN!=0{goto e
}
*_i32(a,uint32(l0)+20)=X
*_i32(a,uint32(l)+364)=ce
eO= *_i32(a,uint32(l0))
eP=int32(*_u8(a,uint32(eO)+16))
if eP&1==0{goto x
}
if X!=2{goto aj
}
ch=8646069
ak:Fn22991(m,l0,ch,-1,1,0)
a=m.M
eR=m.ExcPending
if eR!=0{goto e
}
x:m.G0=h+320
return
ac:base.Wasm_trap_unreachable()
for{}
ad:gJ= *_i64(a,uint32(n))
q=gJ
goto f
ae:b7= *_f64(a,uint32(n))
if base.F64_lt(b7,float64(-9.223372036854775e+18))!=0{goto al
}
if base.F64_gt(b7,float64(9.223372036854775e+18))!=0{goto am
}
q=base.I64_trunc_sat_f64_s(b7)
goto f
al:q=int64(-9223372036854775807-1)
goto f
am:q=9223372036854775807
goto f
w:if ca&1!=0{o=E
goto p
}
eB=Fn22866(m,G,1)
a=m.M
eC=m.ExcPending
if eC==0{o=eB
goto p
}
e:return
af:gL= *_i64(a,uint32(p))
r=gL
goto g
ag:b8= *_f64(a,uint32(p))
if base.F64_lt(b8,float64(-9.223372036854775e+18))!=0{goto an
}
if base.F64_gt(b8,float64(9.223372036854775e+18))!=0{goto ao
}
r=base.I64_trunc_sat_f64_s(b8)
goto g
an:r=int64(-9223372036854775807-1)
goto g
ao:r=9223372036854775807
goto g
ap:eS= *_i32(a,uint32(W)+4)
aE=eS+aD*12
i= *_i32(a,uint32(h)+312)
if aD<aC-1{goto aq
}
cn= *_i32(a,uint32(aE-12))
eY= *_i32(a,uint32(i))
if cn!=eY{goto ar
}
I=i
as:e0= *_i32(a,uint32(I)+4)
aH=e0
at:cp=0
*_i32(a,uint32(h)+316)=cp
aI=cp
au:d=aI+aH
b=h+316
ao=0
U=1
J=int32(*_u8(a,uint32(d)))
e1=int32(*_u8(a,uint32(J)+uint32(_consts[82])))
switch e1{case 0:goto av
case 1:goto aw
case 2,27:t=U
goto h
case 3:goto y
case 4,5:goto ax
case 6:goto ay
case 7:goto az
case 8:goto aA
case 9:goto aB
case 10:goto aC
case 11:goto aD
case 12:goto aE
case 13:goto aF
case 14:goto aG
case 15:goto aH
case 16:goto aI
case 17:goto aJ
case 18:goto aK
case 19:goto aL
case 20:goto aM
case 21:goto aN
case 22:goto aO
case 23:goto aP
case 24:goto aQ
case 25:goto aR
case 26:goto aS
default:case 29:goto aT
case 30:goto aU
}
*_i32(a,uint32(b))=186
c:A=1
j:f=A
a:a8=aI+base.I32_wrap_i64(f)
a9= *_i32(a,uint32(h)+316)
if a9&-2==184{aI=a8
goto au
}
if a9!=22{bC=a8
bD=a9
goto z
}
ba=a8
af=1
aV:e=ba+aH
c=h+316
au=0
V=1
P=int32(*_u8(a,uint32(e)))
fK=int32(*_u8(a,uint32(P)+uint32(_consts[82])))
switch fK{case 0:goto aW
case 1:goto aX
case 2,27:w=V
goto i
case 3:goto A
case 4,5:goto aY
case 6:goto aZ
case 7:goto a0
case 8:goto a1
case 9:goto a2
case 10:goto a3
case 11:goto a4
case 12:goto a5
case 13:goto a6
case 14:goto a7
case 15:goto a8
case 16:goto a9
case 17:goto ba
case 18:goto bb
case 19:goto bc
case 20:goto bd
case 21:goto be
case 22:goto bf
case 23:goto bg
case 24:goto bh
case 25:goto bi
case 26:goto bj
default:case 29:goto bk
case 30:goto bl
}
*_i32(a,uint32(c))=186
d:D=1
k:g=D
b:bA=ba+base.I32_wrap_i64(g)
al= *_i32(a,uint32(h)+316)
switch al-22{case 0:goto bm
case 1:goto bn
default:}
if al!=186{bB=al
am=af
goto q
}
bC=bA
bD=al
z:gu= *_i32(a,uint32(I)+4)
bE=gu+bC
*_i32(a,uint32(I)+4)=bE
if bD!=25{aH=bE
goto at
}
dt=bE-1
*_i32(a,uint32(I)+4)=dt
gv= *_i32(a,uint32(W)+44)
du=dt
dv=o+gv
bo: *_i32(a,uint32(h)+24)=dv
*_i32(a,uint32(h)+20)=o
*_i32(a,uint32(h)+16)=du-o
an=Fn23042(m,l,8605471,h+16)
a=m.M
gw=m.ExcPending
if gw!=0{goto e
}
dw= -1
Fn22991(m,l0,an,dw,1,dw)
a=m.M
gx=m.ExcPending
if gx!=0{goto e
}
if an!=0{goto bp
}
bq:Fn23861(m,h+32)
a=m.M
gI=m.ExcPending
if gI!=0{goto e
}
*_i32(a,uint32(l)+364)=ce
goto x
ah:W= *_i32(a,uint32(h)+280)
if W==0{goto B
}
aC=int32(*_i16(a,uint32(W)+34))
if aC==1{goto B
}
aD=base.I32_wrap_i64(r)
if aD<aC{goto ap
}
B: *_i32(a,uint32(h)+8)=9116851
*_i32(a,uint32(h)+4)=122761
*_i32(a,uint32(h))=8713303
cg=11
Fn22847(m,cg,9158234,h)
a=m.M
eM=m.ExcPending
if eM!=0{goto e
}
X=cg
goto ai
aj:eQ= *_i32(a,uint32(X<<2)+uint32(_consts[83]))
ch=eQ
goto ak
aq:ci= *_i32(a,uint32(aE))
if ci==0{Z=E
goto r
}
if i==0{Z=E
goto r
}
Y=i
br:eT= *_i32(a,uint32(Y))
if ci==eT{goto bs
}
cj= *_i32(a,uint32(Y)+12)
if cj!=0{Y=cj
goto br
}
Z=E
r:ck= *_i32(a,uint32(aE+12))
eU= *_i32(a,uint32(i))
if ck!=eU{goto bt
}
cm=i
bu:eW= *_i32(a,uint32(Z)+4)
eX= *_i32(a,uint32(cm)+4)
du=eW
dv=eX
goto bo
bs:Z=Y
goto r
bt:cl=i
bv:aF= *_i32(a,uint32(cl)+12)
eV= *_i32(a,uint32(aF))
if eV!=ck{cl=aF
goto bv
}
cm=aF
goto bu
ar:co=i
bw:aG= *_i32(a,uint32(co)+12)
eZ= *_i32(a,uint32(aG))
if eZ!=cn{co=aG
goto bw
}
I=aG
goto as
l:fH=int32(*_u8(a,uint32(O&255)+uint32(_consts[84])))
if fH&70==0{A=u
goto j
}
*_i32(a,uint32(b))=186
a7=base.I32_wrap_i64(u)+d+1
dX=u
bx:dY=dX+1
fI=int32(*_u8(a,uint32(a7)))
fJ=int32(*_u8(a,uint32(fI)+uint32(_consts[84])))
if fJ&70!=0{a7=a7+1
dX=dY
goto bx
}
A=dY
goto j
s:ad=0
at=ao
ae=cy
K=cx
by:if uint32((ae-58)&255)<=245{goto bz
}
cO=K
bA:fF=int32(*_u8(a,uint32(ad+(d+1))))
ad=ad+1
at=at+1
ae=fF
K=cO
goto by
h:aY=d+base.I32_wrap_i64(t)
dU=t-1
bB:dV=dU+1
fD=int32(*_u8(a,uint32(aY)))
fE=int32(*_u8(a,uint32(fD)+uint32(_consts[84])))
if fE&70!=0{aY=aY+1
dU=dV
goto bB
}
*_i32(a,uint32(b))=60
f=dV
goto a
C: *_i32(a,uint32(b))=110
goto c
aT: *_i32(a,uint32(b))=186
f=0
goto a
aU:fB=int32(*_u8(a,uint32(d)+1))
if fB!=187{t=U
goto h
}
fC=int32(*_u8(a,uint32(d)+2))
if fC!=191{t=U
goto h
}
*_i32(a,uint32(b))=184
f=3
goto a
av:fz=int32(*_u8(a,uint32(d)+1))
if fz!=39{t=U
goto h
}
*_i32(a,uint32(b))=155
cK=d+1
dQ=1
bC:as=dQ+1
aV=cK+1
cL=int32(*_u8(a,uint32(aV)))
fA=int32(*_u8(a,uint32(cL)+uint32(_consts[84])))
if fA&8!=0{cK=aV
dQ=as
goto bC
}
if cL==39{goto bD
}
bE: *_i32(a,uint32(b))=186
aW=aV
bO=as
bF:aX=int32(*_u8(a,uint32(aW)))
if aX==0{goto D
}
if aX==39{goto D
}
aW=aW+1
bO=bO+1
goto bF
aw:fo=int32(*_u8(a,uint32(d)+1))
fp=int32(*_u8(a,uint32(fo)+uint32(_consts[82])))
if 2<uint32(fp){t=U
goto h
}
aR=d+2
dN=1
bG:j=dN+1
cE=int32(*_u8(a,uint32(aR)))
fq=int32(*_u8(a,uint32(cE)+uint32(_consts[82])))
if uint32(fq)<3{aR=aR+1
dN=j
goto bG
}
fr=int32(*_u8(a,uint32(cE)+uint32(_consts[84])))
if fr&70!=0{goto bH
}
*_i32(a,uint32(b))=60
fs=int32(*_u8(a,uint32(d+base.I32_wrap_i64(j)-1)))
gN=int64(*_u8(a,uint32(fs)+uint32(_consts[85])))
cF=int32(*_u8(a,uint32(d)))
gO=int64(*_u8(a,uint32(cF)+uint32(_consts[85])))
gP=base.I64_rem_s(j^(gN*3^gO<<2),int64(127))
cG=int32(*_u8(a,uint32(base.I32_wrap_i64(gP))+uint32(_consts[86])))
if cG!=0{goto bI
}
E:f=j
goto a
ax: *_i32(a,uint32(b))=157
cA=int32(*_u8(a,uint32(d)+1))
if cA==0{goto bJ
}
cB=cA
s=1
y=ao
bK:aP=cB&255
fl=int32(*_u8(a,uint32(aP)+uint32(_consts[84])))
if fl&70!=0{goto bL
}
if aP!=40{goto F
}
if y<=0{goto F
}
aQ=d+base.I32_wrap_i64(s)+1
bK=s+1
bM:ab=int32(*_u8(a,uint32(aQ)))
if ab==0{goto bN
}
dJ=bK+1
if ab!=41{goto bO
}
bP:if ab==41{A=dJ
goto j
}
bN: *_i32(a,uint32(b))=186
f=bK
goto a
ay: *_i32(a,uint32(b))=157
aO=d+1
dH=ao
bQ:dI=dH+1
fk=int32(*_u8(a,uint32(aO)))
if 246<=uint32((fk-58)&255){aO=aO+1
dH=dI
goto bQ
}
A=dI
goto j
bR:aN=d+1
bJ=1
bS:cz=int32(*_u8(a,uint32(aN)))
if cz==0{goto bT
}
dG=bJ+1
if cz!=93{aN=aN+1
bJ=dG
goto bS
}
*_i32(a,uint32(b))=60
f=dG
goto a
y:cx=156
*_i32(a,uint32(b))=cx
cy=int32(*_u8(a,uint32(d)))
if cy!=48{goto s
}
fg=int32(*_u8(a,uint32(d)+1))
if fg|32!=120{goto s
}
fh=int32(*_u8(a,uint32(d)+2))
fi=int32(*_u8(a,uint32(fh)+uint32(_consts[84])))
if fi&8==0{goto s
}
aL=d+3
bI=3
bU:aM=int32(*_u8(a,uint32(aL)))
fj=int32(*_u8(a,uint32(aM)+uint32(_consts[84])))
if fj&8==0{goto bV
}
bW:aL=aL+1
bI=bI+1
goto bU
aS:ff=int32(*_u8(a,uint32(d)+1))
if 245<uint32((ff-58)&255){goto y
}
*_i32(a,uint32(b))=142
goto c
bX:if J==39{goto bY
}
*_i32(a,uint32(b))=60
f=aq
goto a
G: *_i32(a,uint32(b))=186
f=dF
goto a
bZ:bG=1
cv=cq
b0:if J==cv&255{goto b1
}
dE=bG
b2:bH=dE+1
cw=int32(*_u8(a,uint32(d+base.I32_wrap_i64(bH))))
if cw!=0{bG=bH
cv=cw
goto b0
}
dF=bH
goto G
aR: *_i32(a,uint32(b))=115
goto c
aQ: *_i32(a,uint32(b))=103
goto c
aP: *_i32(a,uint32(b))=25
goto c
aC:fd=int32(*_u8(a,uint32(d)+1))
if fd!=124{goto b3
}
*_i32(a,uint32(b))=112
f=2
goto a
aH:fc=int32(*_u8(a,uint32(d)+1))
if fc!=61{goto b4
}
*_i32(a,uint32(b))=53
f=2
goto a
aF:fb=int32(*_u8(a,uint32(d)+1))
switch fb-61{case 0:goto b5
case 1:goto b6
default:}
*_i32(a,uint32(b))=55
goto c
aE:fa=int32(*_u8(a,uint32(d)+1))
switch fa-60{case 0:goto b7
case 1:goto b8
case 2:goto b9
default:}
*_i32(a,uint32(b))=57
goto c
aG: *_i32(a,uint32(b))=54
e9=int32(*_u8(a,uint32(d)+1))
if e9==61{goto ca
}
dD=1
cb:f=dD
goto a
aO: *_i32(a,uint32(b))=111
goto c
aI:e7=int32(*_u8(a,uint32(d)+1))
if e7!=42{goto C
}
cs=int32(*_u8(a,uint32(d)+2))
if cs==0{goto C
}
aa=d+3
ap=3
ct=cs
cc:if ct&255==42{goto cd
}
ce:cu=int32(*_u8(a,uint32(aa)))
if cu==0{dC=ap
goto H
}
aa=aa+1
ap=ap+1
ct=cu
goto cc
aN: *_i32(a,uint32(b))=109
goto c
aM: *_i32(a,uint32(b))=107
goto c
aL: *_i32(a,uint32(b))=1
goto c
aK: *_i32(a,uint32(b))=23
goto c
aJ: *_i32(a,uint32(b))=22
goto c
aD:e4=int32(*_u8(a,uint32(d)+1))
switch e4-45{case 0:goto cf
default:case 17:goto cg
}
*_i32(a,uint32(b))=108
goto c
az:aJ=d+1
dz=ao
ch:dA=dz+1
e2=int32(*_u8(a,uint32(aJ)))
cr=1
e3=int32(*_u8(a,uint32(e2)+uint32(_consts[84])))
if e3&cr!=0{aJ=aJ+cr
dz=dA
goto ch
}
*_i32(a,uint32(b))=184
f=dA
goto a
aA:cq=int32(*_u8(a,uint32(d)+1))
if cq!=0{goto bZ
}
dF=1
goto G
aB:if J!=93{goto bR
}
*_i32(a,uint32(b))=60
f=1
goto a
cg: *_i32(a,uint32(b))=113
e6=int32(*_u8(a,uint32(d)+2))
if e6==62{goto ci
}
dB=2
cj:f=dB
goto a
cf:aK=d+2
bF=2
ck:e5=int32(*_u8(a,uint32(aK)))
switch e5{case 0,10:goto cl
default:}
aK=aK+1
bF=bF+1
goto ck
cl: *_i32(a,uint32(b))=185
f=bF
goto a
ci:dB=3
goto cj
H: *_i32(a,uint32(b))=185
f=dC
goto a
cm:dC=ap+1
goto H
cd:e8=int32(*_u8(a,uint32(aa)))
if e8==47{goto cm
}
goto ce
ca:dD=2
goto cb
b7: *_i32(a,uint32(b))=105
f=2
goto a
b9: *_i32(a,uint32(b))=53
f=2
goto a
b8: *_i32(a,uint32(b))=56
f=2
goto a
b6: *_i32(a,uint32(b))=106
f=2
goto a
b5: *_i32(a,uint32(b))=58
f=2
goto a
b4: *_i32(a,uint32(b))=186
goto c
b3: *_i32(a,uint32(b))=104
goto c
b1:aq=bG+1
fe=int32(*_u8(a,uint32(d+base.I32_wrap_i64(aq))))
if fe!=J{goto bX
}
dE=aq
goto b2
bY: *_i32(a,uint32(b))=118
f=aq
goto a
bV:if aM!=95{u=bI
O=aM
goto l
}
*_i32(a,uint32(b))=183
goto bW
bT: *_i32(a,uint32(b))=186
f=bJ
goto a
I: *_i32(a,uint32(b))=186
f=dM
goto a
bJ:dM=1
goto I
cn:if bN!=0{A=ar
goto j
}
dM=ar
goto I
t:goto cn
J:bM=dL+1
cD=int32(*_u8(a,uint32(d+base.I32_wrap_i64(bM))))
if cD!=0{cB=cD
s=bM
y=bL
goto bK
}
ar=bM
bN=bL
goto t
bL:dL=s
bL=y+1
goto J
F:if aP!=58{ar=s
bN=y
goto t
}
dK=s+1
fn=int32(*_u8(a,uint32(d+base.I32_wrap_i64(dK))))
if fn!=58{ar=s
bN=y
goto t
}
dL=dK
bL=y
goto J
bO:cC=1
fm=int32(*_u8(a,uint32(ab)+uint32(_consts[84])))
if fm&cC==0{aQ=aQ+cC
bK=dJ
goto bM
}
goto bP
bH:t=j+1
goto h
K:fy=int32(*_u8(a,uint32(ac)+uint32(_consts[87])))
*_i32(a,uint32(b))=fy
goto E
bI:cH=cG
co:ac=cH&255
gQ=int64(*_u8(a,uint32(ac)+uint32(_consts[88])))
if j!=gQ{goto n
}
aS=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[89])))
ft=int32(*_u8(a,uint32(aS)+uint32(_consts[90])))
if cF&223!=ft{goto n
}
fu=int32(*_u8(a,uint32(aS)+uint32(_consts[91])))
fv=int32(*_u8(a,uint32(d)+1))
if fu!=fv&223{goto n
}
if j<3{goto K
}
dO=j-2
aT=d+2
aU=aS+24560834
cp:fw=int32(*_u8(a,uint32(aU)))
fx=int32(*_u8(a,uint32(aT)))
if fw!=fx&223{goto n
}
cI=1
dP=dO-1
if dP!=0{dO=dP
aT=aT+cI
aU=aU+cI
goto cp
}
goto K
n:cJ=int32(*_u8(a,uint32(ac)+uint32(_consts[92])))
if cJ!=0{cH=cJ
goto co
}
goto E
L:f=dT+dS
goto a
bD:dR=1
if as&dR==0{dS=as
dT=dR
goto L
}
goto bE
cq:dS=bO
dT=base.I64_extend_i32_u(base.B2i32(aX!=0))
goto L
D:goto cq
M:if(N|32)&255!=101{u=z
O=N
goto l
}
cU=d+cS
cV=int32(*_u8(a,uint32(cU+1)))
if uint32((cV-58)&255)<=245{goto cr
}
cs:if cT==156{goto ct
}
cu:a5=base.I32_wrap_i64(z)+d+2
bS=z+2
cv:a6=int32(*_u8(a,uint32(a5)))
if uint32((a6-58)&255)<=245{goto cw
}
cx:a5=a5+1
bS=bS+1
goto cv
N:L=cP
bQ=at
a1=154
a2=K
aZ=L
bP=bQ
a0=a1
cQ=a2
O:if aZ==0{goto cy
}
a3=base.I32_wrap_i64(bP)
dW=bP
cz:cR=a3+1
bR=dW+1
a4=int32(*_u8(a,uint32(a3+(d+1))))
if 245<uint32((a4-58)&255){a3=cR
dW=bR
goto cz
}
if a4&255!=95{cS=cR
z=bR
N=a4
cT=cQ
goto M
}
L=0
bQ=bR
a1=183
aZ=L
bP=bQ
a0=a1
goto O
cA:cP=1
goto N
bz:cM=ae&255
if cM==95{cN=183
*_i32(a,uint32(b))=cN
cO=cN
goto bA
}
if cM!=46{cS=ad
z=at
N=ae
cT=K
goto M
}
if K!=156{goto cA
}
cP=0
goto N
cy: *_i32(a,uint32(b))=a0
L=1
a2=a0
aZ=L
cQ=a2
goto O
cr:switch cV-43{case 0,2:default:u=z
O=N
goto l
}
fG=int32(*_u8(a,uint32(cU+2)))
if uint32((fG-58)&255)<246{u=z
O=N
goto l
}
goto cs
ct: *_i32(a,uint32(b))=154
goto cu
cw:if a6&255==95{*_i32(a,uint32(b))=183
goto cx
}
u=bS
O=a6
goto l
cB:bC=bA
bD=bB
goto z
m:gr=int32(*_u8(a,uint32(T&255)+uint32(_consts[84])))
if gr&70==0{D=x
goto k
}
*_i32(a,uint32(c))=186
bz=base.I32_wrap_i64(x)+e+1
en=x
cC:eo=en+1
gs=int32(*_u8(a,uint32(bz)))
gt=int32(*_u8(a,uint32(gs)+uint32(_consts[84])))
if gt&70!=0{bz=bz+1
en=eo
goto cC
}
D=eo
goto k
u:aj=0
az=au
ak=c4
Q=c3
cD:if uint32((ak-58)&255)<=245{goto cE
}
dk=Q
cF:gp=int32(*_u8(a,uint32(aj+(e+1))))
aj=aj+1
az=az+1
ak=gp
Q=dk
goto cD
i:bq=e+base.I32_wrap_i64(w)
ek=w-1
cG:el=ek+1
gm=int32(*_u8(a,uint32(bq)))
gn=int32(*_u8(a,uint32(gm)+uint32(_consts[84])))
if gn&70!=0{bq=bq+1
ek=el
goto cG
}
*_i32(a,uint32(c))=60
g=el
goto b
P: *_i32(a,uint32(c))=110
goto d
bk: *_i32(a,uint32(c))=186
g=0
goto b
bl:gk=int32(*_u8(a,uint32(e)+1))
if gk!=187{w=V
goto i
}
gl=int32(*_u8(a,uint32(e)+2))
if gl!=191{w=V
goto i
}
*_i32(a,uint32(c))=184
g=3
goto b
aW:gi=int32(*_u8(a,uint32(e)+1))
if gi!=39{w=V
goto i
}
*_i32(a,uint32(c))=155
dg=e+1
eg=1
cH:ay=eg+1
bn=dg+1
dh=int32(*_u8(a,uint32(bn)))
gj=int32(*_u8(a,uint32(dh)+uint32(_consts[84])))
if gj&8!=0{dg=bn
eg=ay
goto cH
}
if dh==39{goto cI
}
cJ: *_i32(a,uint32(c))=186
bo=bn
b2=ay
cK:bp=int32(*_u8(a,uint32(bo)))
if bp==0{goto Q
}
if bp==39{goto Q
}
bo=bo+1
b2=b2+1
goto cK
aX:f7=int32(*_u8(a,uint32(e)+1))
f8=int32(*_u8(a,uint32(f7)+uint32(_consts[82])))
if 2<uint32(f8){w=V
goto i
}
bj=e+2
ed=1
cL:k=ed+1
da=int32(*_u8(a,uint32(bj)))
f9=int32(*_u8(a,uint32(da)+uint32(_consts[82])))
if uint32(f9)<3{bj=bj+1
ed=k
goto cL
}
ga=int32(*_u8(a,uint32(da)+uint32(_consts[84])))
if ga&70!=0{goto cM
}
*_i32(a,uint32(c))=60
gb=int32(*_u8(a,uint32(e+base.I32_wrap_i64(k)-1)))
gR=int64(*_u8(a,uint32(gb)+uint32(_consts[85])))
db=int32(*_u8(a,uint32(e)))
gS=int64(*_u8(a,uint32(db)+uint32(_consts[85])))
gT=base.I64_rem_s(k^(gR*3^gS<<2),int64(127))
dc=int32(*_u8(a,uint32(base.I32_wrap_i64(gT))+uint32(_consts[86])))
if dc!=0{goto cN
}
R:g=k
goto b
aY: *_i32(a,uint32(c))=157
c6=int32(*_u8(a,uint32(e)+1))
if c6==0{goto cO
}
c7=c6
v=1
B=au
cP:bh=c7&255
f4=int32(*_u8(a,uint32(bh)+uint32(_consts[84])))
if f4&70!=0{goto cQ
}
if bh!=40{goto S
}
if B<=0{goto S
}
bi=e+base.I32_wrap_i64(v)+1
bY=v+1
cR:ah=int32(*_u8(a,uint32(bi)))
if ah==0{goto cS
}
d9=bY+1
if ah!=41{goto cT
}
cU:if ah==41{D=d9
goto k
}
cS: *_i32(a,uint32(c))=186
g=bY
goto b
aZ: *_i32(a,uint32(c))=157
bg=e+1
d7=au
cV:d8=d7+1
f3=int32(*_u8(a,uint32(bg)))
if 246<=uint32((f3-58)&255){bg=bg+1
d7=d8
goto cV
}
D=d8
goto k
cW:bf=e+1
bX=1
cX:c5=int32(*_u8(a,uint32(bf)))
if c5==0{goto cY
}
d6=bX+1
if c5!=93{bf=bf+1
bX=d6
goto cX
}
*_i32(a,uint32(c))=60
g=d6
goto b
A:c3=156
*_i32(a,uint32(c))=c3
c4=int32(*_u8(a,uint32(e)))
if c4!=48{goto u
}
fZ=int32(*_u8(a,uint32(e)+1))
if fZ|32!=120{goto u
}
f0=int32(*_u8(a,uint32(e)+2))
f1=int32(*_u8(a,uint32(f0)+uint32(_consts[84])))
if f1&8==0{goto u
}
bd=e+3
bW=3
cZ:be=int32(*_u8(a,uint32(bd)))
f2=int32(*_u8(a,uint32(be)+uint32(_consts[84])))
if f2&8==0{goto c0
}
c1:bd=bd+1
bW=bW+1
goto cZ
bj:fY=int32(*_u8(a,uint32(e)+1))
if 245<uint32((fY-58)&255){goto A
}
*_i32(a,uint32(c))=142
goto d
c2:if P==39{goto c3
}
*_i32(a,uint32(c))=60
g=aw
goto b
T: *_i32(a,uint32(c))=186
g=d5
goto b
c4:bU=1
c1=cW
c5:if P==c1&255{goto c6
}
d4=bU
c7:bV=d4+1
c2=int32(*_u8(a,uint32(e+base.I32_wrap_i64(bV))))
if c2!=0{bU=bV
c1=c2
goto c5
}
d5=bV
goto T
bi: *_i32(a,uint32(c))=115
goto d
bh: *_i32(a,uint32(c))=103
goto d
bg: *_i32(a,uint32(c))=25
goto d
a3:fW=int32(*_u8(a,uint32(e)+1))
if fW!=124{goto c8
}
*_i32(a,uint32(c))=112
g=2
goto b
a8:fV=int32(*_u8(a,uint32(e)+1))
if fV!=61{goto c9
}
*_i32(a,uint32(c))=53
g=2
goto b
a6:fU=int32(*_u8(a,uint32(e)+1))
switch fU-61{case 0:goto da
case 1:goto db
default:}
*_i32(a,uint32(c))=55
goto d
a5:fT=int32(*_u8(a,uint32(e)+1))
switch fT-60{case 0:goto dc
case 1:goto dd
case 2:goto de
default:}
*_i32(a,uint32(c))=57
goto d
a7: *_i32(a,uint32(c))=54
fS=int32(*_u8(a,uint32(e)+1))
if fS==61{goto df
}
d3=1
dg:g=d3
goto b
bf: *_i32(a,uint32(c))=111
goto d
a9:fQ=int32(*_u8(a,uint32(e)+1))
if fQ!=42{goto P
}
cY=int32(*_u8(a,uint32(e)+2))
if cY==0{goto P
}
ag=e+3
av=3
cZ=cY
dh:if cZ&255==42{goto di
}
dj:c0=int32(*_u8(a,uint32(ag)))
if c0==0{d2=av
goto U
}
ag=ag+1
av=av+1
cZ=c0
goto dh
be: *_i32(a,uint32(c))=109
goto d
bd: *_i32(a,uint32(c))=107
goto d
bc: *_i32(a,uint32(c))=1
goto d
bb: *_i32(a,uint32(c))=23
goto d
ba: *_i32(a,uint32(c))=22
goto d
a4:fN=int32(*_u8(a,uint32(e)+1))
switch fN-45{case 0:goto dk
default:case 17:goto dl
}
*_i32(a,uint32(c))=108
goto d
a0:bb=e+1
dZ=au
dm:d0=dZ+1
fL=int32(*_u8(a,uint32(bb)))
cX=1
fM=int32(*_u8(a,uint32(fL)+uint32(_consts[84])))
if fM&cX!=0{bb=bb+cX
dZ=d0
goto dm
}
*_i32(a,uint32(c))=184
g=d0
goto b
a1:cW=int32(*_u8(a,uint32(e)+1))
if cW!=0{goto c4
}
d5=1
goto T
a2:if P!=93{goto cW
}
*_i32(a,uint32(c))=60
g=1
goto b
dl: *_i32(a,uint32(c))=113
fP=int32(*_u8(a,uint32(e)+2))
if fP==62{goto dn
}
d1=2
do:g=d1
goto b
dk:bc=e+2
bT=2
dp:fO=int32(*_u8(a,uint32(bc)))
switch fO{case 0,10:goto dq
default:}
bc=bc+1
bT=bT+1
goto dp
dq: *_i32(a,uint32(c))=185
g=bT
goto b
dn:d1=3
goto do
U: *_i32(a,uint32(c))=185
g=d2
goto b
dr:d2=av+1
goto U
di:fR=int32(*_u8(a,uint32(ag)))
if fR==47{goto dr
}
goto dj
df:d3=2
goto dg
dc: *_i32(a,uint32(c))=105
g=2
goto b
de: *_i32(a,uint32(c))=53
g=2
goto b
dd: *_i32(a,uint32(c))=56
g=2
goto b
db: *_i32(a,uint32(c))=106
g=2
goto b
da: *_i32(a,uint32(c))=58
g=2
goto b
c9: *_i32(a,uint32(c))=186
goto d
c8: *_i32(a,uint32(c))=104
goto d
c6:aw=bU+1
fX=int32(*_u8(a,uint32(e+base.I32_wrap_i64(aw))))
if fX!=P{goto c2
}
d4=aw
goto c7
c3: *_i32(a,uint32(c))=118
g=aw
goto b
c0:if be!=95{x=bW
T=be
goto m
}
*_i32(a,uint32(c))=183
goto c1
cY: *_i32(a,uint32(c))=186
g=bX
goto b
V: *_i32(a,uint32(c))=186
g=ec
goto b
cO:ec=1
goto V
ds:if b1!=0{D=ax
goto k
}
ec=ax
goto V
v:goto ds
W:b0=eb+1
c9=int32(*_u8(a,uint32(e+base.I32_wrap_i64(b0))))
if c9!=0{c7=c9
v=b0
B=bZ
goto cP
}
ax=b0
b1=bZ
goto v
cQ:eb=v
bZ=B+1
goto W
S:if bh!=58{ax=v
b1=B
goto v
}
ea=v+1
f6=int32(*_u8(a,uint32(e+base.I32_wrap_i64(ea))))
if f6!=58{ax=v
b1=B
goto v
}
eb=ea
bZ=B
goto W
cT:c8=1
f5=int32(*_u8(a,uint32(ah)+uint32(_consts[84])))
if f5&c8==0{bi=bi+c8
bY=d9
goto cR
}
goto cU
cM:w=k+1
goto i
X:gh=int32(*_u8(a,uint32(ai)+uint32(_consts[87])))
*_i32(a,uint32(c))=gh
goto R
cN:dd=dc
dt:ai=dd&255
gU=int64(*_u8(a,uint32(ai)+uint32(_consts[88])))
if k!=gU{goto o
}
bk=int32(*_u16(a,uint32(ai<<1)+uint32(_consts[89])))
gc=int32(*_u8(a,uint32(bk)+uint32(_consts[90])))
if db&223!=gc{goto o
}
gd=int32(*_u8(a,uint32(bk)+uint32(_consts[91])))
ge=int32(*_u8(a,uint32(e)+1))
if gd!=ge&223{goto o
}
if k<3{goto X
}
ee=k-2
bl=e+2
bm=bk+24560834
du:gf=int32(*_u8(a,uint32(bm)))
gg=int32(*_u8(a,uint32(bl)))
if gf!=gg&223{goto o
}
de=1
ef=ee-1
if ef!=0{ee=ef
bl=bl+de
bm=bm+de
goto du
}
goto X
o:df=int32(*_u8(a,uint32(ai)+uint32(_consts[92])))
if df!=0{dd=df
goto dt
}
goto R
Y:g=ej+ei
goto b
cI:eh=1
if ay&eh==0{ei=ay
ej=eh
goto Y
}
goto cJ
dv:ei=b2
ej=base.I64_extend_i32_u(base.B2i32(bp!=0))
goto Y
Q:goto dv
Z:if(S|32)&255!=101{x=C
T=S
goto m
}
dq=e+do
dr=int32(*_u8(a,uint32(dq+1)))
if uint32((dr-58)&255)<=245{goto dw
}
dx:if dp==156{goto dy
}
dz:bx=base.I32_wrap_i64(C)+e+2
b6=C+2
dA:by=int32(*_u8(a,uint32(bx)))
if uint32((by-58)&255)<=245{goto dB
}
dC:bx=bx+1
b6=b6+1
goto dA
aa:R=dl
b4=az
bt=154
bu=Q
br=R
b3=b4
bs=bt
dm=bu
ab:if br==0{goto dD
}
bv=base.I32_wrap_i64(b3)
em=b3
dE:dn=bv+1
b5=em+1
bw=int32(*_u8(a,uint32(bv+(e+1))))
if 245<uint32((bw-58)&255){bv=dn
em=b5
goto dE
}
if bw&255!=95{do=dn
C=b5
S=bw
dp=dm
goto Z
}
R=0
b4=b5
bt=183
br=R
b3=b4
bs=bt
goto ab
dF:dl=1
goto aa
cE:di=ak&255
if di==95{dj=183
*_i32(a,uint32(c))=dj
dk=dj
goto cF
}
if di!=46{do=aj
C=az
S=ak
dp=Q
goto Z
}
if Q!=156{goto dF
}
dl=0
goto aa
dD: *_i32(a,uint32(c))=bs
R=1
bu=bs
br=R
dm=bu
goto ab
dw:switch dr-43{case 0,2:default:x=C
T=S
goto m
}
gq=int32(*_u8(a,uint32(dq+2)))
if uint32((gq-58)&255)<246{x=C
T=S
goto m
}
goto dx
dy: *_i32(a,uint32(c))=154
goto dz
dB:if by&255==95{*_i32(a,uint32(c))=183
goto dC
}
x=b6
T=by
goto m
q:if 0<am{ba=bA
af=am
goto aV
}
goto cB
bn:ds=22
*_i32(a,uint32(h)+316)=ds
bB=ds
am=af-1
goto q
bm:bB=22
am=af+1
goto q
bp:gy= *(*int32)(unsafe.Add(a,_consts[93]))
if gy!=0{goto dG
}
dH:gG= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[gG].(func(*base.Module,int32))(m,an)
a=m.M
gH=m.ExcPending
if gH!=0{goto e
}
goto bq
dG:gz= *(*int32)(unsafe.Add(a,_consts[95]))
gA=m.T0[gz].(func(*base.Module,int32)int32)(m,an)
a=m.M
gB=m.ExcPending
if gB!=0{goto e
}
gC=28166848
gD= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=gD-gA
gE=28166884
gF= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=gF-1
goto dH
}
func Fn24707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cG,cH,o,d,cI,cJ,cK,bl,ae,bm,z,A,af,bn,ag,ah int32
var ai,aj,bo,cL,cM,cN,bp,ak,al,B,bq,am,an,ao,cO,cP int32
var cQ,C,br,cR,bs,ap,cS,bt,p,aq,cT,ar,D,E,q,bu int32
var cU,cV,cW,bv,cX,cY,bw,cZ,c0,c1,bx,c2,c3,e,c4,v int32
var as,F,G,r,by,c5,c6,c7,bz,c8,c9,bA,da,db,dc,bB int32
var dd,de,f,df,w,dg,bC,at,H,I,s,bD,dh,di,dj,bE int32
var dk,dl,bF,dm,dn,do,bG,dp,dq,g,dr,J,b,ds,au,bH int32
var bI,bJ,K,dt,bK,L,du,N,c,O,x,av,bL,P,Q,aw int32
var bM,ax,ay,az,aA,bN,dv,dw,dx,bO,aB,aC,R,bP,aD,aE int32
var aF,dy,dz,dA,S,dB,dC,bQ,aG,dD,dE,bR,aH,bS,aI,aJ int32
var aK,aL,bT,dF,dG,dH,bU,aM,aN,T,bV,aO,aP,aQ,dI,dJ int32
var dK,U,i,aR,bW,aS,aT,bX,dL,dM,dN,bY,bZ,b0,b1,dO int32
var aU,dP,dQ,dR,l,dS,dT,j,aV,dU,dV,aW,aX,b2,dW,b3 int32
var b4,b5,aY,aZ,dX,a0,b6,V,dY,n,dZ,d0,k,a1,d1,d2 int32
var a2,a3,b7,d3,b8,b9,ca,a4,a5,d4,a6,cb,W,d5,cc,cd int32
var ce,d6,t,cf,cg,d7,u,ch,ci,cj,ck,cl,cm,d8,d9,cn int32
var a7,ea,eb,ec,ed,co,cp,cq,ee,a8,cr,X,Y,a9,cs,ba int32
var bb,bc,bd,ct,ef,eg,eh,cu,be,bf,Z,cv,bg,bh,bi,ei int32
var ej,ek,aa,el,em,cw,cx,en,cy,cz,cA,eo,ep,eq,bj,er int32
var y,cB,es,cC,ab,cD,cE,bk,cF,et,h int32
var ac,ad int64
_,_=dS,dZ
cG=m.G0
cH=m.G4
if cG-cH<65536{goto N
}
o=m.G0
d=o+ -64
m.G0=d
cI= *_i32(a,uint32(l1)+40)
Fn25070(m,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(l1)+40)=0
cK= *_i32(a,uint32(l1)+72)
if cK==1{goto O
}
P:bl= *_i32(a,uint32(l1)+48)
if bl!=0{p=bl
goto i
}
ae=0
bm= *_i32(a,uint32(l1)+44)
if bm==ae{p=ae
goto i
}
z=bm
Q:A= *_i32(a,uint32(z))
af=8924402
bn=12
if A==0{goto R
}
ag=int32(*_u8(a,uint32(A)))
if ag==0{goto S
}
ah=A+1
ai=af
aj=bn
bo=ag
T:cL=int32(*_u8(a,uint32(bo)+uint32(_consts[98])))
cM=int32(*_u8(a,uint32(ai)))
cN=int32(*_u8(a,uint32(cM)+uint32(_consts[98])))
if cL!=cN{goto U
}
bp=1
ak=ai+bp
al=aj-bp
B=int32(*_u8(a,uint32(ah)))
if B==0{am=ak
an=B
ao=al
goto y
}
bq=1
if aj!=bq{ah=ah+bq
ai=ak
aj=al
bo=B
goto T
}
am=ak
an=B
ao=al
y:if ao==0{goto V
}
cO=int32(*_u8(a,uint32(an)+uint32(_consts[98])))
cP=int32(*_u8(a,uint32(am)))
cQ=int32(*_u8(a,uint32(cP)+uint32(_consts[98])))
C=base.B2i32(cO==cQ)
j:if C==0{goto z
}
br= *_i32(a,uint32(z))
cR=int32(*_u8(a,uint32(br)+12))
if cR!=58{goto z
}
bs=br+12
W:ap=bs+1
cS=int32(*_u8(a,uint32(ap)))
if cS==32{bs=ap
goto W
}
p=ap
i:if p!=0{goto X
}
aq=l2
Y:if aq!=0{b=aq
goto f
}
cT= *_i32(a,uint32(l1)+8)
switch cT-2{case 0:goto Z
default:case 2:b=9023300
goto f
}
at= *_i32(a,uint32(l1)+52)
H=0
if at==H{J=H
goto k
}
I=Fn37997(m,at)
a=m.M
if uint32(I)<4{J=H
goto k
}
s=at+I
bD=s-4
dh=Fn25109(m,bD,8866644)
a=m.M
if dh!=0{g=24601184
goto b
}
di=Fn25109(m,bD,8836561)
a=m.M
if di!=0{g=24601192
goto b
}
if I==4{goto A
}
dj=Fn25109(m,s-5,8861516)
a=m.M
if dj==0{goto A
}
g=24601200
b:dr= *_i32(a,uint32(g)+4)
J=dr
k:b=J
f:ds= *_i32(a,uint32(l1)+8)
if ds==4{goto aa
}
bI=0
if p!=0{N=b
goto l
}
if b==0{N=b
goto l
}
bJ=10
K=0
if b==K{L=K
goto m
}
dt=Fn25110(m,b,8749369,bJ)
a=m.M
if dt==0{L=K
goto m
}
bK=int32(*_u8(a,uint32(b+bJ)))
if 59<uint32(bK){L=K
goto m
}
L=base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513))>>(uint(base.I64_extend_i32_u(bK))%64)))
m:if L&1==0{N=b
goto l
}
if l4!=0{goto ab
}
ac:N=0
l:c=N
O=bI
x=0
B:av=l1+40
bL= *_i32(a,uint32(l1)+44)
if bL!=0{goto ad
}
ae:if l3!=0{i=l3
goto n
}
aG=8489796
dD= *_i32(a,uint32(l1)+52)
if dD!=0{i=aG
goto n
}
dE= *_i32(a,uint32(l1)+56)
if dE!=0{i=aG
goto n
}
bR=0
if c==bR{a8=bR
goto o
}
aH=9436994
bS=10
if c==0{goto af
}
aI=int32(*_u8(a,uint32(c)))
if aI==0{goto ag
}
aJ=c+1
aK=aH
aL=bS
bT=aI
ah:dF=int32(*_u8(a,uint32(bT)+uint32(_consts[98])))
dG=int32(*_u8(a,uint32(aK)))
dH=int32(*_u8(a,uint32(dG)+uint32(_consts[98])))
if dF!=dH{goto ai
}
bU=1
aM=aK+bU
aN=aL-bU
T=int32(*_u8(a,uint32(aJ)))
if T==0{aO=aM
aP=T
aQ=aN
goto C
}
bV=1
if aL!=bV{aJ=aJ+bV
aK=aM
aL=aN
bT=T
goto ah
}
aO=aM
aP=T
aQ=aN
C:if aQ==0{goto aj
}
dI=int32(*_u8(a,uint32(aP)+uint32(_consts[98])))
dJ=int32(*_u8(a,uint32(aO)))
dK=int32(*_u8(a,uint32(dJ)+uint32(_consts[98])))
U=base.B2i32(dI==dK)
p:if U!=0{goto D
}
i=aG
n:aR=8489796
if i==0{goto ak
}
bW=int32(*_u8(a,uint32(i)))
if bW!=0{goto al
}
b1=aR
am:dO=int32(*_u8(a,uint32(b1)))
aU=base.B2i32(dO==0)
E:if aU==0{goto F
}
dP= *_i32(a,uint32(l1)+56)
if dP!=0{goto F
}
dQ= *_i32(a,uint32(l1)+52)
if dQ==0{goto q
}
F:if l4!=0{goto an
}
ao:l= *_i32(a,uint32(l1)+56)
if l==0{goto G
}
dS=9836296
dT=m.G0
j=dT-32
m.G0=j
aV=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
if aV!=0{goto ap
}
aq:dV=Fn37989(m,l,base.I32_extend8_s(aV))
a=m.M
V=dV
r:m.G0=j+32
dY=int32(*_u8(a,uint32(V-l+l)))
if dY==0{goto G
}
h=43
c:m.G0=d- -64
return h
N:base.Wasm_trap_unreachable()
for{}
a:return 0
O: *_i64(a,uint32(l1)+80)=0
*_i32(a,uint32(l1)+76)=0
goto P
ar:p=ae
goto i
z:bt= *_i32(a,uint32(z)+4)
if bt!=0{z=bt
goto Q
}
goto ar
R:C=base.B2i32(A|af==0)&1
goto j
S:am=af
an=ag
ao=bn
goto y
U:C=0
goto j
V:C=1
goto j
X:aq=p
goto Y
Z:ar= *_i32(a,uint32(l1)+52)
D=0
if ar==D{v=D
goto s
}
E=Fn37997(m,ar)
a=m.M
if uint32(E)<4{v=D
goto s
}
q=ar+E
bu=q-4
cU=Fn25109(m,bu,8866644)
a=m.M
if cU!=0{e=24601184
goto d
}
cV=Fn25109(m,bu,8836561)
a=m.M
if cV!=0{e=24601192
goto d
}
if E==4{goto H
}
cW=Fn25109(m,q-5,8861516)
a=m.M
if cW==0{goto H
}
e=24601200
d:c4= *_i32(a,uint32(e)+4)
v=c4
s:if v!=0{b=v
goto f
}
as= *_i32(a,uint32(l1)+16)
F=0
if as==F{w=F
goto t
}
G=Fn37997(m,as)
a=m.M
if uint32(G)<4{w=F
goto t
}
r=as+G
by=r-4
c5=Fn25109(m,by,8866644)
a=m.M
if c5!=0{f=24601184
goto e
}
c6=Fn25109(m,by,8836561)
a=m.M
if c6!=0{f=24601192
goto e
}
if G==4{goto I
}
c7=Fn25109(m,r-5,8861516)
a=m.M
if c7==0{goto I
}
f=24601200
e:df= *_i32(a,uint32(f)+4)
w=df
t:if w!=0{b=w
goto f
}
dg= *_i32(a,uint32(l1)+52)
if dg!=0{goto as
}
bC=0
at:b=bC
goto f
H:bv=q-4
cX=Fn25109(m,bv,8837055)
a=m.M
if cX!=0{e=24601208
goto d
}
cY=Fn25109(m,bv,8835562)
a=m.M
if cY!=0{e=24601216
goto d
}
bw=q-4
cZ=Fn25109(m,bw,8447892)
a=m.M
if cZ!=0{e=24601224
goto d
}
c0=Fn25109(m,bw,8772009)
a=m.M
if c0!=0{e=24601232
goto d
}
if E==4{goto au
}
c1=Fn25109(m,q-5,8792269)
a=m.M
if c1!=0{e=24601240
goto d
}
au:bx=q-4
c2=Fn25109(m,bx,8868146)
a=m.M
if c2!=0{e=24601248
goto d
}
c3=Fn25109(m,bx,8788661)
a=m.M
if c3==0{v=D
goto s
}
e=24601256
goto d
I:bz=r-4
c8=Fn25109(m,bz,8837055)
a=m.M
if c8!=0{f=24601208
goto e
}
c9=Fn25109(m,bz,8835562)
a=m.M
if c9!=0{f=24601216
goto e
}
bA=r-4
da=Fn25109(m,bA,8447892)
a=m.M
if da!=0{f=24601224
goto e
}
db=Fn25109(m,bA,8772009)
a=m.M
if db!=0{f=24601232
goto e
}
if G==4{goto av
}
dc=Fn25109(m,r-5,8792269)
a=m.M
if dc!=0{f=24601240
goto e
}
av:bB=r-4
dd=Fn25109(m,bB,8868146)
a=m.M
if dd!=0{f=24601248
goto e
}
de=Fn25109(m,bB,8788661)
a=m.M
if de==0{w=F
goto t
}
f=24601256
goto e
as:bC=8781707
goto at
A:bE=s-4
dk=Fn25109(m,bE,8837055)
a=m.M
if dk!=0{g=24601208
goto b
}
dl=Fn25109(m,bE,8835562)
a=m.M
if dl!=0{g=24601216
goto b
}
bF=s-4
dm=Fn25109(m,bF,8447892)
a=m.M
if dm!=0{g=24601224
goto b
}
dn=Fn25109(m,bF,8772009)
a=m.M
if dn!=0{g=24601232
goto b
}
if I==4{goto aw
}
do=Fn25109(m,s-5,8792269)
a=m.M
if do!=0{g=24601240
goto b
}
aw:bG=s-4
dp=Fn25109(m,bG,8868146)
a=m.M
if dp!=0{g=24601248
goto b
}
dq=Fn25109(m,bG,8788661)
a=m.M
if dq==0{J=H
goto k
}
g=24601256
goto b
aa:au= *_i32(a,uint32(l1)+32)
if au!=0{goto ax
}
bH=0
ay:c=b
O=au
x=bH
goto B
ax:bH=au+12
goto ay
ab:du= *_i32(a,uint32(l1)+52)
if du!=0{c=b
O=bI
x=0
goto B
}
goto ac
o:cr= *_i32(a,uint32(l1)+44)
if cr!=0{goto az
}
aA:cx= *_i32(a,uint32(l1)+88)
if cx==0{goto aB
}
cy= *_i32(a,uint32(cx))
if cy==0{goto g
}
cz=cy
aC: *_i32(a,uint32(d))=cz
cA=Fn24705(m,av,8626174,d)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if cA!=0{h=cA
goto c
}
g:ep= *_i32(a,uint32(l1)+72)
if ep==1{goto aD
}
aE:bj=0
if O==bj{h=bj
goto c
}
er= *_i32(a,uint32(l1)+8)
if er!=4{h=bj
goto c
}
y=0
cB=19
if c==y{ab=y
goto u
}
es=Fn25110(m,c,9144078,cB)
a=m.M
if es==0{ab=y
goto u
}
cC=int32(*_u8(a,uint32(c+cB)))
if 59<uint32(cC){ab=y
goto u
}
ab=base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513))>>(uint(base.I64_extend_i32_u(cC))%64)))
u:if ab&1!=0{goto aF
}
cD=y
aG:cE=O
aH:bk= *_i32(a,uint32(cE)+4)
if bk==0{goto aI
}
cF=Fn24707(m,l0,bk,0,cD,l4)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if cF==0{cE=bk
goto aH
}
h=cF
goto c
D: *_i32(a,uint32(d)+16)=c
if x!=0{goto aJ
}
co=9844351
aK: *_i32(a,uint32(d)+24)=co
if x!=0{goto aL
}
cp=9844351
aM: *_i32(a,uint32(d)+20)=cp
cq=Fn24705(m,av,8606004,o+-48)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if cq!=0{h=cq
goto c
}
a8=1
goto o
q:if c!=0{goto D
}
a8=0
goto o
ad:P=bL
aN:Q= *_i32(a,uint32(P))
aw=8717220
bM=19
if Q==0{goto aO
}
ax=int32(*_u8(a,uint32(Q)))
if ax==0{goto aP
}
ay=Q+1
az=aw
aA=bM
bN=ax
aQ:dv=int32(*_u8(a,uint32(bN)+uint32(_consts[98])))
dw=int32(*_u8(a,uint32(az)))
dx=int32(*_u8(a,uint32(dw)+uint32(_consts[98])))
if dv!=dx{goto aR
}
bO=1
aB=az+bO
aC=aA-bO
R=int32(*_u8(a,uint32(ay)))
if R==0{aD=aB
aE=R
aF=aC
goto J
}
bP=1
if aA!=bP{ay=ay+bP
az=aB
aA=aC
bN=R
goto aQ
}
aD=aB
aE=R
aF=aC
J:if aF==0{goto aS
}
dy=int32(*_u8(a,uint32(aE)+uint32(_consts[98])))
dz=int32(*_u8(a,uint32(aD)))
dA=int32(*_u8(a,uint32(dz)+uint32(_consts[98])))
S=base.B2i32(dy==dA)
v:if S!=0{goto aT
}
aU:bQ= *_i32(a,uint32(P)+4)
if bQ!=0{P=bQ
goto aN
}
goto ae
aO:S=base.B2i32(Q|aw==0)&1
goto v
aP:aD=aw
aE=ax
aF=bM
goto J
aR:S=0
goto v
aS:S=1
goto v
aT:dB= *_i32(a,uint32(P))
dC=int32(*_u8(a,uint32(dB)+19))
if dC==58{goto q
}
goto aU
af:U=base.B2i32(c|aH==0)&1
goto p
ag:aO=aH
aP=aI
aQ=bS
goto C
ai:U=0
goto p
aj:U=1
goto p
ak:aU=base.B2i32(i|aR==0)
goto E
al:aS=i+1
aT=aR
bX=bW
aV:dL=int32(*_u8(a,uint32(bX)+uint32(_consts[98])))
dM=int32(*_u8(a,uint32(aT)))
dN=int32(*_u8(a,uint32(dM)+uint32(_consts[98])))
if dL!=dN{goto aW
}
bY=1
bZ=aT+bY
b0=int32(*_u8(a,uint32(aS)))
if b0!=0{aS=aS+bY
aT=bZ
bX=b0
goto aV
}
b1=bZ
goto am
aW:aU=0
goto E
h:cc=0
cd= *_i32(a,uint32(l1)+56)
if cd==cc{t=0
goto K
}
ce=Fn24709(m,l0,cd,l4)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if ce!=0{t=ce
goto K
}
h=27
goto c
an:if l0==0{goto h
}
dR=int32(*_u8(a,uint32(l0)+1072))
if dR&8==0{goto h
}
goto ao
G:n= *_i32(a,uint32(l1)+52)
if n==0{goto h
}
dZ=9836296
d0=m.G0
k=d0-32
m.G0=k
a1=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
if a1!=0{goto aX
}
aY:d2=Fn37989(m,n,base.I32_extend8_s(a1))
a=m.M
W=d2
w:m.G0=k+32
d5=int32(*_u8(a,uint32(W-n+n)))
if d5==0{goto h
}
h=43
goto c
aZ:ac=0
*_i64(a,uint32(j)+24)=ac
*_i64(a,uint32(j)+16)=ac
*_i64(a,uint32(j)+8)=ac
*_i64(a,uint32(j))=ac
aW=9836297
aX=aV
a0:b2=j+int32(uint32(aX)>>3)&28
dW= *_i32(a,uint32(b2))
b3=1
*_i32(a,uint32(b2))=int32(int64(dW)|int64(b3<<(uint(aX)%32)))
b4=int32(*_u8(a,uint32(aW)))
if b4!=0{aW=aW+b3
aX=b4
goto a0
}
b5=int32(*_u8(a,uint32(l)))
if b5==0{V=l
goto r
}
aY=l
aZ=b5
a1:dX= *_i32(a,uint32(j+int32(uint32(aZ)>>3)&28))
if int32(uint32(dX)>>(uint(aZ)%32))&1!=0{V=aY
goto r
}
a0=aY+1
b6=int32(*_u8(a,uint32(a0)))
if b6!=0{aY=a0
aZ=b6
goto a1
}
V=a0
goto r
ap:dU=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if dU!=0{goto aZ
}
goto aq
a2:ad=0
*_i64(a,uint32(k)+24)=ad
*_i64(a,uint32(k)+16)=ad
*_i64(a,uint32(k)+8)=ad
*_i64(a,uint32(k))=ad
a2=9836297
a3=a1
a3:b7=k+int32(uint32(a3)>>3)&28
d3= *_i32(a,uint32(b7))
b8=1
*_i32(a,uint32(b7))=int32(int64(d3)|int64(b8<<(uint(a3)%32)))
b9=int32(*_u8(a,uint32(a2)))
if b9!=0{a2=a2+b8
a3=b9
goto a3
}
ca=int32(*_u8(a,uint32(n)))
if ca==0{W=n
goto w
}
a4=n
a5=ca
a4:d4= *_i32(a,uint32(k+int32(uint32(a5)>>3)&28))
if int32(uint32(d4)>>(uint(a5)%32))&1!=0{W=a4
goto w
}
a6=a4+1
cb=int32(*_u8(a,uint32(a6)))
if cb!=0{a4=a6
a5=cb
goto a4
}
W=a6
goto w
aX:d1=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if d1!=0{goto a2
}
goto aY
K:cf= *_i32(a,uint32(l1)+52)
if cf==0{u=cc
goto L
}
cg=Fn24709(m,l0,cf,l4)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if cg!=0{u=cg
goto L
}
cn=0
a7=27
a5:ea= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[ea].(func(*base.Module,int32))(m,t)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec= *(*int32)(unsafe.Add(a,_consts[101]))
m.T0[ec].(func(*base.Module,int32))(m,cn)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if a7!=0{h=a7
goto c
}
goto q
L:if u!=0{goto a6
}
ch=9844351
a7: *_i32(a,uint32(o+-8))=ch
if u!=0{goto a8
}
ci=9844351
a9: *_i32(a,uint32(o+-12))=ci
if u!=0{goto ba
}
cj=9844351
bb: *_i32(a,uint32(o+-16))=cj
*_i32(a,uint32(d)+32)=i
if t!=0{goto bc
}
ck=9844351
bd: *_i32(a,uint32(d)+44)=ck
if t!=0{goto be
}
cl=9844351
bf: *_i32(a,uint32(d)+40)=cl
if t!=0{goto bg
}
cm=9844351
bh: *_i32(a,uint32(d)+36)=cm
d8=Fn24705(m,av,8605616,o+-32)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
cn=u
a7=d8
goto a5
a6:ch=9599225
goto a7
a8:ci=u
goto a9
ba:cj=9596805
goto bb
bc:ck=9599225
goto bd
be:cl=t
goto bf
bg:cm=9596818
goto bh
aJ:co=x
goto aK
aL:cp=9358286
goto aM
az:X=cr
bi:Y= *_i32(a,uint32(X))
a9=8857762
cs=25
if Y==0{goto bj
}
ba=int32(*_u8(a,uint32(Y)))
if ba==0{goto bk
}
bb=Y+1
bc=a9
bd=cs
ct=ba
bl:ef=int32(*_u8(a,uint32(ct)+uint32(_consts[98])))
eg=int32(*_u8(a,uint32(bc)))
eh=int32(*_u8(a,uint32(eg)+uint32(_consts[98])))
if ef!=eh{goto bm
}
cu=1
be=bc+cu
bf=bd-cu
Z=int32(*_u8(a,uint32(bb)))
if Z==0{bg=be
bh=Z
bi=bf
goto M
}
cv=1
if bd!=cv{bb=bb+cv
bc=be
bd=bf
ct=Z
goto bl
}
bg=be
bh=Z
bi=bf
M:if bi==0{goto bn
}
ei=int32(*_u8(a,uint32(bh)+uint32(_consts[98])))
ej=int32(*_u8(a,uint32(bg)))
ek=int32(*_u8(a,uint32(ej)+uint32(_consts[98])))
aa=base.B2i32(ei==ek)
x:if aa!=0{goto bo
}
bp:cw= *_i32(a,uint32(X)+4)
if cw!=0{X=cw
goto bi
}
goto aA
bj:aa=base.B2i32(Y|a9==0)&1
goto x
bk:bg=a9
bh=ba
bi=cs
goto M
bm:aa=0
goto x
bn:aa=1
goto x
bo:el= *_i32(a,uint32(X))
em=int32(*_u8(a,uint32(el)+25))
if em==58{goto g
}
goto bp
aB:if l4|(a8^1)!=0{goto g
}
en= *_i32(a,uint32(l1)+8)
if en!=4{cz=8501868
goto aC
}
goto g
aD: *_i64(a,uint32(l1)+80)=0
eq= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l1)+76)=eq
goto aE
aF:cD=9144088
goto aG
aI:h=0
goto c
}
func Fn25880(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var am,an,ao,e,D,E,ap,aq,F,G,ar,H,as,at,j,au int32
var q,av,aw,l,ax,i,ay,I,J,az,K,aA,aB,n,aC,aD int32
var L,aE,N,O,P,aF,r,s,o,k,aG,aH,t,aI,c,Q int32
var b,aJ,aK,aL,aM,R,h,aN,S,aO,T,aP,U,V,u,v int32
var W,aQ,X,w,x,y,aR,aS,aT,d,f,z,Y,Z,aU,aV int32
var aW,aX,A,B,aY,aZ,C,aa,ab,a0,a1,a2,ac,a3,p,a4 int32
var a5,a6,a7,ad,ae,a8,af,a9,ag,ah,ai,aj,ak,ba,bb,bc int32
var al,bd,be,bf,bg,g int32
_,_,_=ap,as,bd
am=m.G0
an=m.G4
if am-an<65536{goto i
}
ao=m.G0
e=ao-16
m.G0=e
D= *_i32(a,uint32(l0)+788)
switch D{case 0:goto d
case 1:goto j
default:}
F=1
G=D-F
*_i32(a,uint32(l0)+788)=G
if G!=F{goto d
}
Fn25808(m,l0,9191664)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
H=0
as=Fn25846(m,l0,l2,H)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g=H
b:m.G0=e+16
return g
i:base.Wasm_trap_unreachable()
for{}
d:j=l2+1
au= *_i32(a,uint32(l0)+792)
if uint32(au)<uint32(j){goto e
}
q= *_i32(a,uint32(l0)+820)
if q!=0{goto k
}
l:l=Fn25827(m,l0,j)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if l==0{goto e
}
if j!=0{goto m
}
n: *_i32(a,uint32(l0)+824)=j
*_i32(a,uint32(l0)+820)=l
i=l
o:Fn25836(m,l0,i,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if l2==0{goto f
}
I= *_i32(a,uint32(l0)+220)
J=768
az=int32(*_u8(a,uint32(l0)+391))
if az&32!=0{goto p
}
K=base.B2i32(I&2048==0)
q:if K==0{goto f
}
aA= *_i32(a,uint32(l0)+416)
aB=Fn14991(m,aA,i,l2)
a=m.M
*_i32(a,uint32(l0)+416)=aB
f:n=0
aC=Fn25846(m,l0,n,n)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{g=n
goto b
}
L=l2+i
aE=0
*_u8(a,uint32(L))=uint8(aE)
N=Fn37997(m,i)
a=m.M
if 2<=uint32(l2){goto r
}
s:Fn25808(m,l0,8807453)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=n
goto b
j:E=0
ap=Fn25846(m,l0,l2,E)
a=m.M
aq=m.ExcPending
if aq==0{g=E
goto b
}
a:return 0
t:Fn25808(m,l0,8402122)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
g=0
goto b
e:al=0
bd=Fn25846(m,l0,l2,al)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn25816(m,l0,8402340)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
g=al
goto b
k:av= *_i32(a,uint32(l0)+824)
if uint32(j)<=uint32(av){i=q
goto o
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto l
m:base.MemoryFill(m,l,int32(0),j)
goto n
p:K=base.B2i32(I&J!=J)
goto q
u:r=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(e)+4)=uint8(r)
s=l2-N-2
if r==8{goto v
}
o=10
w:k=base.I32_div_u_s(s,o)
if s!=k*o{goto x
}
if 429496730<=uint32(k){goto y
}
*_i32(a,uint32(e)+12)=k
t=Fn25829(m,l0,k*10)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(e)+8)=t
if t==0{goto t
}
if uint32(o)<=uint32(s){goto z
}
A: *_i32(a,uint32(e))=i
if e==0{goto c
}
if l0==0{goto c
}
if l1==0{goto c
}
w= *_i32(a,uint32(l1)+212)
x= *_i32(a,uint32(l1)+216)
y=Fn25828(m,l0,w,x,1,16)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if y==0{goto B
}
*_i32(a,uint32(l1)+212)=y
aT= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=aT|32
d=e
f=y+x<<4
z=x
Y=1
C:Z= *_i32(a,uint32(d))
if Z!=0{goto D
}
E:Fn25815(m,l0,9191697)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
ah=d
ai=f
aj=z
F:ak=Y-1
if ak!=0{d=ah
f=ai
z=aj
Y=ak
goto C
}
Fn25824(m,l0,w)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c:bb= *_i32(a,uint32(e)+8)
Fn25824(m,l0,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g=3
goto b
r:O=N+i
P=O+1
if uint32(P)<=uint32(L-2){goto u
}
goto s
v:o=6
goto w
x:Fn25808(m,l0,8826160)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g=0
goto b
y:Fn25808(m,l0,8841879)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g=0
goto b
z:c=t
Q=k
b=O
G:if base.B2i32(r&255!=8)==0{goto H
}
R=int32(*_u16(a,uint32(b)+2))
h=8
aN=R<<(uint(h)%32)|int32(uint32(R)>>(uint(h)%32))
*_u16(a,uint32(c))=uint16(aN)
S=int32(*_u16(a,uint32(b)+4))
aO=S<<(uint(h)%32)|int32(uint32(S)>>(uint(h)%32))
*_u16(a,uint32(c+2))=uint16(aO)
T=int32(*_u16(a,uint32(b)+6))
aP=T<<(uint(h)%32)|int32(uint32(T)>>(uint(h)%32))
*_u16(a,uint32(c+4))=uint16(aP)
U=int32(*_u16(a,uint32(b)+8))
V=U<<(uint(h)%32)|int32(uint32(U)>>(uint(h)%32))
u=b+10
I: *_u16(a,uint32(c+6))=uint16(V)
v=8
W=int32(*_u16(a,uint32(u)))
aQ=W<<(uint(v)%32)|int32(uint32(W)>>(uint(v)%32))
*_u16(a,uint32(c+v))=uint16(aQ)
X=Q-1
if X!=0{c=c+10
Q=X
b=u
goto G
}
goto A
H:aJ=int32(*_u8(a,uint32(b)+2))
*_u16(a,uint32(c))=uint16(aJ)
aK=int32(*_u8(a,uint32(b)+3))
*_u16(a,uint32(c+2))=uint16(aK)
aL=int32(*_u8(a,uint32(b)+4))
*_u16(a,uint32(c+4))=uint16(aL)
aM=int32(*_u8(a,uint32(b)+5))
V=aM
u=b+6
goto I
B:Fn25817(m,l0,8572573)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto c
J:aW=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(f)+4)=uint8(aW)
aX=Fn37997(m,Z)
a=m.M
A=aX+1
B=Fn25827(m,l0,A)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(f))=B
if B!=0{goto K
}
L:Fn25824(m,l0,w)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn25817(m,l0,8402237)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto c
D:aU= *_i32(a,uint32(d)+8)
if aU!=0{goto J
}
goto E
M:ad= *_i32(a,uint32(d)+12)
*_i32(a,uint32(f)+12)=ad
ae=ad*10
if ae!=0{goto N
}
O:af=z+1
*_i32(a,uint32(l1)+216)=af
a9= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=a9|8192
ag=16
ah=d+ag
ai=f+ag
aj=af
goto F
K:if A!=0{goto P
}
Q:C= *_i32(a,uint32(d)+12)
if 0<C{goto R
}
Fn25806(m,l0,9108106)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
P:aZ= *_i32(a,uint32(d))
base.MemoryCopy(m,B,aZ,A)
goto Q
g: *_i32(a,uint32(f)+8)=p
if p!=0{goto M
}
a4= *_i32(a,uint32(f))
Fn25824(m,l0,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(f))=0
goto L
R:if int64(uint64(base.I64_extend_i32_u(C)*10)>>32)==0{goto S
}
ac=0
T:p=ac
goto g
S:aa=C*10
if l0==0{goto h
}
ab= *_i32(a,uint32(l0)+756)
if ab==0{goto h
}
a0=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,l0,aa)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
p=a0
goto g
h:a2=Fn38022(m,aa)
a=m.M
ac=a2
goto T
N:a8= *_i32(a,uint32(d)+8)
base.MemoryCopy(m,p,a8,ae)
goto O
}
func Fn28615(m*base.Module,l0 int32){a:=m.M
var bS,bT,bU,bV,bW,bX,bY,az,l,b,bZ,Z,b0,b1,b2,n int32
var aA,b3,aa,d,e,b4,o,b5,aB,x,b6,aC,aD,aE,aF,b7 int32
var b8,aG,i,aH,b9,ca,aI,cb,p,aJ,aK,aL,f,cc,q,ab int32
var cd,ce,c,g,cf,cg,j,ch,y,aM,aN,ci,aO,aP,cj,z int32
var ac,aQ,aR,ck,aS,ad,aT,cl,aU,aV,ae,aW,aX,h,cm,cn int32
var co,cp,cq,aY,aZ,a0,A,af,ag,a1,a2,cr,ah,ai,a3,a4 int32
var a5,r,B,C,a6,aj,a7,cs,D,E,F,ak,G,a8,a9,ba int32
var bb,bc,ct,bd,s,cu,al,H,be,bf,I,cv,bg,am,bh,J int32
var K,L,cw,bi,bj,an,cx,bk,ao,t,cy,ap,bl,bm,N,O int32
var u,P,cz,cA,Q,bn,bo,bp,bq,br,bs,bt,bu,bv,aq,cB int32
var bw,bx,ar,by,bz,bA,bB,k,cC,as,R,S,at,T,bC,bD int32
var bE,bF,bG,cD,bH,au,av,bI,bJ,bK,v,U,V,bL,aw,bM int32
var cE,w,cF,W,bN,ax,bO,bP,X,Y,ay,cG,bQ,bR,cH,cI int32
var cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV int64
bS= *_i32(a,uint32(l0)+uint32(_consts[102]))
bT= *_i32(a,uint32(l0)+uint32(_consts[103]))
bU=int32(*_u8(a,uint32(l0)+uint32(_consts[104])))
bV= *_i32(a,uint32(l0)+uint32(_consts[105]))
m.T0[bV].(func(*base.Module,int32,int32,int32,int32))(m,l0+244212,bS,bT,bU)
a=m.M
bW=m.ExcPending
if bW!=0{goto n
}
bX= *_i32(a,uint32(l0)+uint32(_consts[106]))
bY=int32(*_u8(a,uint32(bX)+77))
if bY!=0{goto o
}
az=4008
p:l=0
q:if base.B2i32(l==az)==0{goto r
}
b0= *_i32(a,uint32(l0)+uint32(_consts[124]))
*_i32(a,uint32(l0)+uint32(_consts[125]))=b0
b1= *_i32(a,uint32(l0)+uint32(_consts[126]))
*_i32(a,uint32(l0)+uint32(_consts[127]))=b1
b2= *_i32(a,uint32(l0)+uint32(_consts[106]))
n=0
base.MemoryFill(m,l0+93164,n,int32(4096))
*_i32(a,uint32(l0)+uint32(_consts[128]))=n
*_i32(a,uint32(l0)+uint32(_consts[129]))=n
*_u8(a,uint32(l0)+uint32(_consts[130]))=uint8(n)
*_u16(a,uint32(l0)+uint32(_consts[131]))=uint16(n)
cV= *_i64(a,uint32(b2)+96)
*_i64(a,uint32(l0)+uint32(_consts[132]))=cV
aA= *_i32(a,uint32(l0))
b3= *_i32(a,uint32(aA)+240)
if b3==0{goto s
}
t:j= *_i32(a,uint32(l0)+uint32(_consts[106]))
ch= *_i32(a,uint32(l0)+uint32(_consts[106]))
y= *_i32(a,uint32(ch)+36)
aM=y+2
aN=int32(base.Ui32(int32(4096))>>(uint(aM)%32))
*_i32(a,uint32(l0)+uint32(_consts[137]))=aN
ci= *_i32(a,uint32(l0)+uint32(_consts[138]))
aO= -1
aP=int32(int64(aO<<(uint(y)%32))^int64(aO))
cj= *_i32(a,uint32(l0)+uint32(_consts[139]))
z=(aP+cj)>>(uint(y)%32)
ac=Fn26147(m,aN,z)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[140]))=ac
aQ=64
if aQ<=z{goto u
}
aR=z
v:ck=Fn26147(m,1,aR)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[141]))=ck
aS=64
ad=(ci+aP)>>(uint(y)%32)
if aS<=ad{goto w
}
aT=ad
x:cl=Fn26147(m,1,aT)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[142]))=cl
aU=Fn26147(m,int32(base.Ui32(int32(9437184))>>(uint(aM<<1)%32)),ad*z)
a=m.M
if ac<aU{goto y
}
aV=ac
z: *_i32(a,uint32(l0)+uint32(_consts[143]))=aV
ae= *_i32(a,uint32(l0)+uint32(_consts[139]))
aW=1
aX= *_i32(a,uint32(j)+36)
h=(int32(int64(ae)+int64(aW<<(uint(aX)%32)))-aW)>>(uint(aX)%32)
cm= *_i32(a,uint32(l0)+uint32(_consts[144]))
if cm!=0{goto A
}
B: *_i32(a,uint32(l0)+uint32(_consts[145]))=1
co=int32(*_u8(a,uint32(l0)+uint32(_consts[146])))
cp=base.I32_div_s(h*co+4,int32(8))
cq= *_i32(a,uint32(l0)+uint32(_consts[137]))
aY= *_i32(a,uint32(l0)+uint32(_consts[140]))
aZ= *_i32(a,uint32(l0)+uint32(_consts[147]))
a0= -1
C:A=a0+1
if cq<<(uint(A)%32)<=cp{a0=A
goto C
}
if aY<aZ{goto D
}
af=aY
E:if A<af{goto F
}
ag=A
G:a1= *_i32(a,uint32(l0)+uint32(_consts[141]))
if ag<a1{goto H
}
a2=a1
I: *_i32(a,uint32(l0)+uint32(_consts[148]))=a2
s=ae
f:cu= *_i32(a,uint32(l0)+uint32(_consts[138]))
al= -1
*_i32(a,uint32(l0)+uint32(_consts[149]))=al
H= *_i32(a,uint32(j)+36)
be=int32(int64(al<<(uint(H)%32))^int64(al))
bf=(cu+be)>>(uint(H)%32)
I=(s+be)>>(uint(H)%32)
cv= *_i32(a,uint32(l0)+uint32(_consts[145]))
if cv!=0{goto J
}
t= *_i32(a,uint32(l0)+uint32(_consts[150]))
cy=Fn26147(m,1,t)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[148]))=cy
ap=0
if ap<t{goto K
}
bl=ap
L:bm=1
N=ap
O=bm
u=65536
P=l0+259060- -64
M:if base.B2i32(bl==N)==0{goto N
}
bq=1
br= *_i32(a,uint32(l0)+uint32(_consts[143]))
if br!=0{goto O
}
bs=0
P:bt=base.I32_div_s(I*bf>>(uint(bs)%32),O)
if bt<=1{goto Q
}
bu=bt
R: *_i32(a,uint32(l0)+uint32(_consts[151]))=bu
if t<2{goto g
}
bv=u<<(uint(H)%32)
S: *_i32(a,uint32(l0)+uint32(_consts[149]))=bv
g:aq= *_i32(a,uint32(l0)+uint32(_consts[138]))
cB= *_i32(a,uint32(l0)+uint32(_consts[145]))
if cB!=0{goto T
}
bA=1
bB= *_i32(a,uint32(j)+36)
k=(int32(int64(aq)+int64(bA<<(uint(bB)%32)))-bA)>>(uint(bB)%32)
cC= *_i32(a,uint32(l0)+uint32(_consts[152]))
if 0<=cC{goto U
}
au= *_i32(a,uint32(l0)+uint32(_consts[153]))
av=0
*_i32(a,uint32(l0)+uint32(_consts[145]))=av
bI=l0+259380
bJ=k>>(uint(au)%32)
bK= *_i32(a,uint32(l0)+uint32(_consts[151]))
v=0
U=av
V=av
bL=bJ
V:if k<=V{goto h
}
if 63<uint32(v){goto h
}
*_i32(a,uint32(U+bI))=V
aw=bL+base.B2i32(v==int32(int64(int32(1)<<(uint(au)%32)-k)+int64(bJ<<(uint(au)%32))))
if aw<bK{goto W
}
bM=bK
X:v=v+1
U=U+4
V=bM+V
bL=aw
goto V
n:return
o:az=1336
goto p
r:b=l0+l
bZ=int32(*_u8(a,uint32(b)+uint32(_consts[107])))
if bZ==0{goto Y
}
if l==1336{goto Z
}
cR= *_i64(a,uint32(l0)+uint32(_consts[120]))
*_i64(a,uint32(b)+uint32(_consts[109]))=cR
cS= *_i64(a,uint32(l0)+uint32(_consts[121]))
*_i64(a,uint32(b)+uint32(_consts[111]))=cS
cT= *_i64(a,uint32(l0)+uint32(_consts[122]))
*_i64(a,uint32(b)+uint32(_consts[113]))=cT
cU= *_i64(a,uint32(l0)+uint32(_consts[123]))
*_i64(a,uint32(b)+uint32(_consts[115]))=cU
Z=l0+252912
i:base.MemoryCopy(m,b+86424,Z,int32(608))
l=l+1336
goto q
Y:cJ= *_i64(a,uint32(l0)+uint32(_consts[108]))
*_i64(a,uint32(b)+uint32(_consts[109]))=cJ
cK= *_i64(a,uint32(l0)+uint32(_consts[110]))
*_i64(a,uint32(b)+uint32(_consts[111]))=cK
cL= *_i64(a,uint32(l0)+uint32(_consts[112]))
*_i64(a,uint32(b)+uint32(_consts[113]))=cL
cM= *_i64(a,uint32(l0)+uint32(_consts[114]))
*_i64(a,uint32(b)+uint32(_consts[115]))=cM
Z=l0+251696
goto i
Z:cN= *_i64(a,uint32(l0)+uint32(_consts[116]))
*_i64(a,uint32(b)+uint32(_consts[109]))=cN
cO= *_i64(a,uint32(l0)+uint32(_consts[117]))
*_i64(a,uint32(b)+uint32(_consts[111]))=cO
cP= *_i64(a,uint32(l0)+uint32(_consts[118]))
*_i64(a,uint32(b)+uint32(_consts[113]))=cP
cQ= *_i64(a,uint32(l0)+uint32(_consts[119]))
*_i64(a,uint32(b)+uint32(_consts[115]))=cQ
Z=l0+252304
goto i
s:aa= *_i32(a,uint32(l0)+uint32(_consts[106]))
d= *_i32(a,uint32(l0)+uint32(_consts[102]))
e= *_i32(a,uint32(l0)+uint32(_consts[103]))
b4= *_i32(a,uint32(aA)+uint32(_consts[133]))
o=12
b5= *_i32(a,uint32(l0)+uint32(_consts[134]))
switch b5{case 0:c=o
goto a
case 1:goto aa
default:}
aB=int32(*_u8(a,uint32(l0)+uint32(_consts[135])))
x=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if x==2{goto ab
}
ac:if 1<b4{c=o
goto a
}
if aB&255==6{c=o
goto a
}
b6=int32(*_u8(a,uint32(l0)+uint32(_consts[154])))
if b6!=0{goto ad
}
if x==1{goto ae
}
f=15
cc= *_i32(a,uint32(l0)+uint32(_consts[155]))
if cc!=0{c=f
goto a
}
if d<e{goto af
}
q=e
ag:ab= *_i32(a,uint32(l0)+uint32(_consts[156]))
if base.B2i32(q<=480)&base.B2i32(0<ab)!=0{goto d
}
if base.B2i32(q<481)==base.B2i32(q<1081){goto j
}
if x!=0{goto j
}
cd=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if cd!=1{c=f
goto a
}
if ab<5{c=f
goto a
}
ce= *_i32(a,uint32(l0)+uint32(_consts[158]))
if 1<ce{goto d
}
c=f
a:g=c
b: *_u8(a,uint32(aa)+28)=uint8(g)
cf=int32(*_u8(a,uint32(g)+uint32(_consts[159])))
*_i32(a,uint32(aa)+36)=cf
cg=int32(*_u8(a,uint32(g)+uint32(_consts[160])))
*_i32(a,uint32(aa)+32)=cg
goto t
aa:g=15
goto b
ab:if uint32((aB-3)&255)<2{c=o
goto a
}
goto ac
ad:aC= *_i32(a,uint32(l0)+uint32(_consts[161]))
aD= *_i32(a,uint32(l0)+uint32(_consts[162]))
if aC<aD{goto ah
}
aE=aD
ai:if 720<aE{goto aj
}
aF=12
ak:g=aF
goto b
ah:aE=aC
goto ai
aj:aF=15
goto ak
ae:b7= *_i32(a,uint32(l0)+uint32(_consts[163]))
if b7==1{goto al
}
if d<e{goto am
}
aK=e
an:if 720<aK{goto ao
}
aL=12
ap:g=aL
goto b
al:b8=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if b8==0{goto aq
}
if d<e{goto ar
}
i=e
as:if i<720{p=i
goto c
}
aH= *_i32(a,uint32(l0)+uint32(_consts[158]))
if aH<4{p=i
goto c
}
b9= *_i32(a,uint32(l0)+uint32(_consts[147]))
ca= *_i32(a,uint32(l0)+uint32(_consts[153]))
aI=int32(1)<<(uint(b9)%32)<<(uint(ca)%32)
if aH<aI{p=i
goto c
}
cb=base.I32_div_s(d*e,aI<<14)
if cb<40{c=o
goto a
}
p=i
c:if 719<p{goto at
}
aJ=12
au:g=aJ
goto b
aq:if d<e{goto av
}
aG=e
aw:p=aG
goto c
av:aG=d
goto aw
ar:i=d
goto as
at:aJ=15
goto au
am:aK=d
goto an
ao:aL=15
goto ap
d:c=12
goto a
af:q=d
goto ag
j:if x!=2{c=f
goto a
}
if 2159<q{c=f
goto a
}
if ab<9{c=f
goto a
}
goto d
u:aR=aQ
goto v
w:aT=aS
goto x
y:aV=aU
goto z
ax:cr= *_i32(a,uint32(l0)+uint32(_consts[164]))
if cr<0{goto ay
}
D=0
*_i32(a,uint32(l0)+uint32(_consts[145]))=D
E=D
F=D
ak=D
G=l0+259120
az:if h<=F{goto k
}
if 63<uint32(E){goto k
}
*_i32(a,uint32(G))=F
a8= *_i32(a,uint32(l0+260140+ak<<2))
a9= *_i32(a,uint32(l0)+uint32(_consts[137]))
if a8<a9{goto aA
}
ba=a9
aB:bb=1
bc=ak+bb
ct= *_i32(a,uint32(l0)+uint32(_consts[144]))
if bc<ct{goto aC
}
bd=0
aD:E=E+bb
F=ba+F
ak=bd
G=G+4
goto az
A:cn= *_i32(a,uint32(l0)+uint32(_consts[165]))
if cn!=0{goto ax
}
goto B
D:af=aZ
goto E
F:ag=af
goto G
H:a2=ag
goto I
ay:ah= *_i32(a,uint32(l0)+uint32(_consts[147]))
ai=0
*_i32(a,uint32(l0)+uint32(_consts[145]))=ai
a3=l0+259120
a4=h>>(uint(ah)%32)
a5= *_i32(a,uint32(l0)+uint32(_consts[137]))
r=0
B=ai
C=ai
a6=a4
aE:if h<=C{goto l
}
if 63<uint32(r){goto l
}
*_i32(a,uint32(B+a3))=C
aj=a6+base.B2i32(r==int32(int64(int32(1)<<(uint(ah)%32)-h)+int64(a4<<(uint(ah)%32))))
if aj<a5{goto aF
}
a7=a5
aG:r=r+1
B=B+4
C=a7+C
a6=aj
goto aE
aH:cs= *_i32(a,uint32(l0)+uint32(_consts[139]))
s=cs
goto f
aI: *_i32(a,uint32(l0)+uint32(_consts[150]))=r
*_i32(a,uint32(B+a3))=h
goto aH
l:goto aI
aF:a7=aj
goto aG
aJ: *_i32(a,uint32(l0)+uint32(_consts[150]))=E
*_i32(a,uint32(G))=h
s=ae
goto f
k:goto aJ
aA:ba=a8
goto aB
aC:bd=bc
goto aD
J:bg=1
am= *_i32(a,uint32(l0)+uint32(_consts[148]))
bh=(int32(int64(I)+int64(bg<<(uint(am)%32)))-bg)>>(uint(am)%32)
J=0
K=l0+259120
L=0
aK:if base.B2i32(I<=J)==0{goto aL
}
*_i32(a,uint32(l0)+uint32(_consts[150]))=L
*_i32(a,uint32(K))=I
cw= *_i32(a,uint32(l0)+uint32(_consts[143]))
bi=cw-am
bj=0
if bj<bi{goto aM
}
an=bj
aN: *_i32(a,uint32(l0)+uint32(_consts[166]))=an
cx= *_i32(a,uint32(j)+36)
bk=bh<<(uint(cx)%32)
if bk<s{goto aO
}
ao=s
aP: *_i32(a,uint32(l0)+uint32(_consts[167]))=ao
*_i32(a,uint32(l0)+uint32(_consts[151]))=bf>>(uint(an)%32)
if 1<uint32(L){bv=ao
goto S
}
goto g
aL: *_i32(a,uint32(K))=J
J=J+bh
K=K+4
L=L+1
goto aK
aM:an=bi
goto aN
aO:ao=bk
goto aP
K:bl=t
goto L
N:cz= *_i32(a,uint32(P))
cA= *_i32(a,uint32(P-4))
Q=cz-cA
if Q<O{goto aQ
}
bn=Q
aR:if u<Q{goto aS
}
bo=Q
aT:if N<t-bm{goto aU
}
bp=u
aV:N=N+1
O=bn
u=bp
P=P+4
goto M
aQ:bn=O
goto aR
aS:bo=u
goto aT
aU:bp=bo
goto aV
O:bs=br+bq
goto P
Q:bu=bq
goto R
e:cF= *_i32(a,uint32(l0)+uint32(_consts[145]))
if cF!=0{goto aW
}
cH= *_i32(a,uint32(l0)+uint32(_consts[168]))
cI=Fn26147(m,1,cH)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[169]))=cI
aX:return
T:bw= *_i32(a,uint32(l0)+uint32(_consts[153]))
bx= *_i32(a,uint32(l0)+uint32(_consts[166]))
if bx<bw{goto aY
}
ar=bx
aZ:by= *_i32(a,uint32(l0)+uint32(_consts[142]))
if ar<by{goto a0
}
bz=by
a1: *_i32(a,uint32(l0)+uint32(_consts[169]))=bz
w=aq
goto e
aY:ar=bw
goto aZ
a0:bz=ar
goto a1
U:as=0
R=as
S=as
at=as
T=l0+259380
a2:if k<=S{goto m
}
if 63<uint32(R){goto m
}
*_i32(a,uint32(T))=S
bC= *_i32(a,uint32(l0+260396+at<<2))
bD= *_i32(a,uint32(l0)+uint32(_consts[151]))
if bC<bD{goto a3
}
bE=bD
a4:bF=1
bG=at+bF
cD= *_i32(a,uint32(l0)+uint32(_consts[165]))
if bG<cD{goto a5
}
bH=0
a6:R=R+bF
S=bE+S
at=bH
T=T+4
goto a2
a7: *_i32(a,uint32(l0)+uint32(_consts[168]))=R
*_i32(a,uint32(T))=k
w=aq
goto e
m:goto a7
a3:bE=bC
goto a4
a5:bH=bG
goto a6
a8:cE= *_i32(a,uint32(l0)+uint32(_consts[138]))
w=cE
goto e
a9: *_i32(a,uint32(l0)+uint32(_consts[168]))=v
*_i32(a,uint32(U+bI))=k
goto a8
h:goto a9
W:bM=aw
goto X
aW:W=1
bN= *_i32(a,uint32(j)+36)
ax=(int32(int64(w)+int64(W<<(uint(bN)%32)))-W)>>(uint(bN)%32)
bO= *_i32(a,uint32(l0)+uint32(_consts[169]))
bP=(int32(int64(ax)+int64(W<<(uint(bO)%32)))-W)>>(uint(bO)%32)
X=0
Y=l0+259380
ay=0
ba:if base.B2i32(ax<=X)==0{goto bb
}
*_i32(a,uint32(l0)+uint32(_consts[168]))=ay
*_i32(a,uint32(Y))=ax
cG= *_i32(a,uint32(j)+36)
bQ=bP<<(uint(cG)%32)
if bQ<w{goto bc
}
bR=w
bd: *_i32(a,uint32(l0)+uint32(_consts[170]))=bR
goto aX
bb: *_i32(a,uint32(Y))=X
X=X+bP
Y=Y+4
ay=ay+1
goto ba
bc:bR=bQ
goto bd
}
func Fn29443(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,j,u,e,k,v,g,l,h,A,w,B,f,n,x,C int32
var D,E,F,o,y,ac,ad,c,p,q,G,H,d,r,s,I int32
var J int32
var K,L,i,t,ae,N,O,af,P,ag,ah,ai,Q,R,S,z float64
var T,aj,U,V,ak,W,al,X,Y,Z,aa float64
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB int64
var aC,aD,aE,ab,aF,aG,aH int64
b=l0
j:if uint32(l1)<=uint32(b+480){goto k
}
J=b+688
ab=0
*_i64(a,uint32(J))=ab
aF= *_i64(a,uint32(b+680))
if aF!=ab{goto a
}
aG= *_i64(a,uint32(b+440))
if aG!=0{goto a
}
aH= *_i64(a,uint32(b+200))
if aH!=0{goto a
}
z= *_f64(a,uint32(b+256))
T= *_f64(a,uint32(b+496))
aj= *_f64(a,uint32(b+512))
U=base.F64_mul(z,base.F64_sub(T,aj))
if base.F64_le(U,float64(0))!=0{goto a
}
V= *_f64(a,uint32(b+16))
ak= *_f64(a,uint32(b+272))
W=base.F64_mul(V,base.F64_sub(z,ak))
if base.F64_le(W,float64(0))!=0{goto a
}
al= *_f64(a,uint32(b+520))
X=base.F64_mul(V,base.F64_sub(T,al))
if base.F64_le(X,float64(0))!=0{goto a
}
Y=base.F64_sub(z,base.F64_div(base.F64_mul(base.F64_sqrt(U),base.F64_sqrt(W)),base.F64_sqrt(X)))
Z=float64(0.01)
if base.F64_gt(Y,Z)!=0{goto l
}
aa=Z
m: *_f64(a,uint32(J))=aa
a:b=b+240
goto j
n:return
k:j=480
u=l0
o:e=l0+j
if uint32(l1)<=uint32(e){goto p
}
aw= *_i64(a,uint32(e)+200)
if aw!=0{goto b
}
ax= *_i64(a,uint32(e-40))
if ax!=0{goto b
}
ay= *_i64(a,uint32(e-280))
if ay!=0{goto b
}
ai= *_f64(a,uint32(e)+208)
if base.F64_lt(ai,float64(1))==0{goto b
}
d=u
q:if uint32(l1)<=uint32(d+720){goto r
}
aC= *_i64(a,uint32(d+920))
if aC!=0{goto c
}
aD= *_i64(a,uint32(d+680))
if aD!=0{goto c
}
aE= *_i64(a,uint32(d+440))
if aE!=0{goto c
}
R= *_f64(a,uint32(d+928))
if base.F64_lt(R,float64(1))!=0{goto c
}
S=R
s: *_f64(a,uint32(e)+208)=S
b:I=240
j=j+I
u=u+I
goto o
p:k=480
v=l0+928
t:g=l0+k
if uint32(l1)<=uint32(g){goto u
}
an= *_i64(a,uint32(g)+200)
if an!=0{goto f
}
ao= *_i64(a,uint32(g-40))
if ao!=0{goto f
}
ap= *_i64(a,uint32(g-280))
if ap==0{goto g
}
f:c=v
v:if uint32(l1)<=uint32(c-208){goto w
}
at= *_i64(a,uint32(c-8))
if at!=0{goto d
}
au= *_i64(a,uint32(c-248))
if au!=0{goto d
}
av= *_i64(a,uint32(c-488))
if av!=0{goto d
}
G=c
x:ah= *_f64(a,uint32(G))
*_f64(a,uint32(g)+208)=ah
g:H=240
k=k+H
v=v+H
goto t
u:if uint32(l0+480)<uint32(l1){goto y
}
z:l=base.I32_div_s(l1-l0,int32(240))
h=Fn26111(m,8,l<<3)
a=m.M
if h!=0{goto A
}
Fn26098(m,l2,2,9556182,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto B
}
goto n
y:K= *_f64(a,uint32(l0)+688)
*_f64(a,uint32(l0)+448)=K
*_f64(a,uint32(l0)+208)=K
goto z
A:A=0
if A<l{goto C
}
w=A
D:B=l-1
f=0
E:if base.B2i32(f==w)==0{goto F
}
o=0
y=l0+208
G:if base.B2i32(w<<3==o)==0{goto H
}
if h!=0{goto I
}
J:return
C:w=l
goto D
F:L=float64(0)
n= -3
i=L
t=L
K:if n==4{goto L
}
x=n+f
if x<B{goto M
}
C=B
N:D=0
if D<=x{goto O
}
E=D
P:F=l0+E*240
am= *_i64(a,uint32(F)+200)
if am==0{goto Q
}
N=i
O=t
R:n=n+1
i=N
t=O
goto K
h: *_f64(a,uint32(h+f<<3))=P
f=f+1
goto E
S:af= *_f64(a,uint32(l0+f*240)+208)
P=af
goto h
L:if base.F64_gt(i,float64(0.01))==0{goto S
}
P=base.F64_div(t,i)
goto h
M:C=x
goto N
O:E=C
goto P
Q:ae= *_f64(a,uint32(F)+208)
N=base.F64_add(i,float64(1))
O=base.F64_add(t,ae)
goto R
H:ag= *_f64(a,uint32(o+h))
*_f64(a,uint32(y))=ag
o=o+8
y=y+240
goto G
I:ac= *_i32(a,uint32(h-4))
Fn38023(m,ac)
a=m.M
goto J
B:return
d:c=c+240
goto v
w:p=k
T:if p<720{goto g
}
q=l0+p
aq= *_i64(a,uint32(q-40))
if aq!=0{goto i
}
ar= *_i64(a,uint32(q-280))
if ar!=0{goto i
}
as= *_i64(a,uint32(q-520))
if as==0{G=q-32
goto x
}
i:p=p-240
goto T
c:d=d+240
goto q
r:r=j
U:if r<720{goto b
}
s=l0+r
az= *_i64(a,uint32(s-40))
if az!=0{goto e
}
aA= *_i64(a,uint32(s-280))
if aA!=0{goto e
}
aB= *_i64(a,uint32(s-520))
if aB!=0{goto e
}
Q= *_f64(a,uint32(s-32))
if base.F64_lt(Q,float64(1))==0{S=Q
goto s
}
e:r=r-240
goto U
l:aa=Y
goto m
}
func Fn29677(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,aC,b,aD,K,aE,aF,v,c,L,N,aG,O,P,Q,R int32
var aH,f,S,g,h,T,w,x,U,V,aI,i,j,W,k,X int32
var Y,Z,aa,l,n,ab,y,z,A,B,C,o,D,ac,aJ,aK int32
var aL,aM,p,q,ad,r,E,s,d,t,ae,af,aN,aO,aP,ag int32
var aQ,u,F,ah,ai,aj,ak,al,am,aR,aS,aT,G,an,ao int32
var aU,ap,aq,ar,as,aV,at,au,av,aw,ax,aW int64
var aX,aY,ay,H,I,J,az,aZ,aA,aB,a0 float64
e=0
aC=m.G0
b=aC-512
m.G0=b
aD= *_i32(a,uint32(l0))
K=aD+256
aE=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
aF=int32(*_u8(a,uint32(K+aE)))
switch aF{case 0,3:goto g
default:ao=8
}
h:m.G0=b+512
return ao&255
g:v= *_i32(a,uint32(l0)+uint32(_consts[172]))
c= *_i32(a,uint32(l0)+uint32(_consts[173]))
L= *_i32(a,uint32(c)+24)
N= *_i32(a,uint32(c)+16)
base.MemoryFill(m,b+384,int32(0),int32(128))
aG=int32(*_u8(a,uint32(c)+140))
if aG&8!=0{goto i
}
X=N-16
Y=0
if Y<X{goto j
}
Z=Y
k:aa=4
l=e
n=e
l:if L-aa<=n{E=l
goto b
}
ab=l+int32(uint32(Z+15)>>(uint(aa)%32))
y=l
z=0
m:if y!=ab{goto n
}
l=ab
n=n+4
goto l
b:if E==0{goto o
}
d=8
p:if d==128{goto q
}
aW= *_i64(a,uint32(b+384+d))
*_f64(a,uint32(d+b))=base.F64_div(base.F64_convert_i64_u(aW),base.F64_convert_i32_s(E))
d=d+8
goto p
i:O=N-16
P=0
if P<O{goto r
}
Q=P
s:R=4
aH= *_i32(a,uint32(c)+40)
f=1
S=v<<(uint(f)%32)-14
g=e
h=e
t:if L-R<=h{E=g
goto b
}
T=g+int32(uint32(Q+15)>>(uint(R)%32))
w=g
x=0
u:if w==T{goto v
}
U= *_i32(a,uint32(c)+32)
V=1
Fn29237(m,aH<<(uint(f)%32)+U*h<<(uint(V)%32)+x<<(uint(V)%32),b+128,U,11,v)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
i= -60
j=b+384|8
w:if i!=0{goto x
}
w=w+1
x=x+16
goto u
r:Q=O
goto s
v:g=T
h=h+4
goto t
c:return 0
x:aU= *_i64(a,uint32(j))
W=128
k=b+W+i
ap=int64(*_i32(a,uint32(k- -64)))
aq=int64(*_i32(a,uint32(k+W)))
ar=int64(*_i32(a,uint32(k+192)))
as=int64(*_i32(a,uint32(k+256)))
*_i64(a,uint32(j))=aU+int64(uint64(ap*ap+base.I64_extend_i32_u(int32(uint32(f<<(uint(S)%32))>>(uint(f)%32)))+aq*aq+ar*ar+as*as)>>(uint(base.I64_extend_i32_u(S))%64))
i=i+4
j=j+8
goto w
j:Z=X
goto k
n:A=n
B=0
C=b
y:if B!=4{goto z
}
Fn29237(m,b,b+128,16,11,v)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
p= -60
q=b+384|8
A:if p!=0{goto B
}
y=y+1
z=z+16
goto m
z:o=0
D=C
C:if o!=16{aJ= *_i32(a,uint32(c)+40)
aK= *_i32(a,uint32(c)+32)
aL=int32(*_u8(a,uint32(aJ+A*aK+z+o)))
*_u16(a,uint32(D))=uint16(aL)
o=o+1
D=D+2
goto C
}
ac=1
A=A+ac
B=B+ac
C=C+32
goto y
B:aV= *_i64(a,uint32(q))
ad=128
r=b+ad+p
at=int64(*_i32(a,uint32(r- -64)))
au=int64(*_i32(a,uint32(r+ad)))
av=int64(*_i32(a,uint32(r+192)))
aw=int64(*_i32(a,uint32(r+256)))
ax=2
*_i64(a,uint32(q))=aV+int64(uint64(at*at+au*au+av*av+aw*aw+ax)>>(uint(ax)%64))
p=p+4
q=q+8
goto A
d:aN=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
aO=int32(*_u8(a,uint32(K+aN)))
switch aO{case 0:goto D
default:case 3:H=float64(0.008)
goto e
}
H=float64(0)
e:ag=8
switch int32(0){case 0:I=float64(0.25)
goto a
default:J=float64(-1)
case 2:goto E
case 4:goto F
}
G:az=base.F64_mul(J,base.F64_mul(H,J))
aZ= *_f64(a,uint32(b)+8)
aA=base.F64_mul(aZ,float64(0.2))
if base.F64_lt(az,aA)!=0{goto H
}
aB=aA
I:u=16
F=b+120
J:ah=9
if uint32(ah)<=uint32(u){goto K
}
ai=ag
L:aj=24-ai
ak=aj&255
if uint32(ak)<=9{goto M
}
al=ak
N:am=0
aR= *_i32(a,uint32(l0)+uint32(_consts[155]))
if aR!=4{G=am
goto f
}
aS=int32(*_u8(a,uint32(l0)+uint32(_consts[174])))
if aS==2{G=am
goto f
}
aT= *_i32(a,uint32(l0)+uint32(_consts[175]))
G=base.B2i32(1<aT)
f:if G!=0{goto O
}
an=aj
P:ao=an
goto h
o:s=8
Q:if s==128{goto d
}
*_i64(a,uint32(s+b))=4906019910204099648
s=s+8
goto Q
q:t=0
R:if t== -112{goto d
}
ae=t+b
af=ae+112
aX= *_f64(a,uint32(ae+120))
aY= *_f64(a,uint32(af))
*_f64(a,uint32(af))=base.F64_add(aX,aY)
t=t-8
goto R
D:aP= *_i32(a,uint32(l0)+uint32(_consts[175]))
if aP<2{goto S
}
ay=float64(0.008)
T:H=ay
goto e
S:ay=float64(0.012)
goto T
a:aQ=Fn27029(m,l1,0,ag)
a=m.M
J=base.F64_mul(I,base.F64_convert_i32_s(aQ))
goto G
F:I=float64(0.015625)
goto a
E:I=float64(0.0625)
goto a
H:aB=az
goto I
U:u=u-1
F=F-8
goto J
K:a0= *_f64(a,uint32(F))
if base.F64_gt(a0,aB)==0{goto U
}
ai=u
goto L
M:al=ah
goto N
O:an=al
goto P
}
func Fn30651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,v,w,x,aq,ar,as,at,y,e,au,av,z,aw,ax,ay int32
var az,aA,aB,A,B,f,g,C,D,E,aC,aD,h,aE,aF,F int32
var aG,aH,aI,aJ,aK,aL,G,H,aM,aN,I,i,j,J,K,L int32
var aO,aP,k,aQ,aR,N,aS,aT,aU,aV,aW,aX,O,P,aY,aZ int32
var Q,l,n,R,S,T,a0,a1,o,a2,a3,U,a4,a5,a6,a7 int32
var a8,a9,V,W,ba,bb,X,p,q,bc,Y,Z,aa,bd,be,r int32
var bf,bg,ab,bh,bi,bj,bk,bl,bm,ac,ad,bn,bo,ae,s,t int32
var c,bp,u,af,ag,ah,ai,aj,bq,br,ak,bs,d,al,am,an int32
var ao,bt,bu,ap int32
b= *_i32(a,uint32(l1)+80)
v=int32(*_i16(a,uint32(l2)+16))
w=int32(*_u16(a,uint32(l2)+48))
if(v|w)&65535!=0{e=w
goto b
}
x=0
aq=int32(*_u16(a,uint32(l2)+80))
if aq!=0{e=x
goto b
}
ar=int32(*_u16(a,uint32(l2)+112))
if ar!=0{e=x
goto b
}
as=int32(*_i16(a,uint32(l2)))
at= *_i32(a,uint32(b))
y=as*at<<2
f=y
g=y
h:C=int32(*_i16(a,uint32(l2)+18))
D=int32(*_u16(a,uint32(l2)+50))
if(C|D)&65535!=0{h=D
goto d
}
E=0
aC=int32(*_u16(a,uint32(l2)+82))
if aC!=0{h=E
goto d
}
aD=int32(*_u16(a,uint32(l2)+114))
if aD==0{goto i
}
h=E
d:aE=int32(*_i16(a,uint32(l2)+2))
aF= *_i32(a,uint32(b)+4)
F=aE*aF<<15|4096
aG=int32(*_i16(a,uint32(l2)+82))
aH= *_i32(a,uint32(b)+164)
aI=int32(*_i16(a,uint32(l2)+114))
aJ= *_i32(a,uint32(b)+228)
aK= *_i32(a,uint32(b)+100)
aL= *_i32(a,uint32(b)+36)
G=aG*aH*6967+aI*aJ*-5906+aK*base.I32_extend16_s(h)*-10426+C*aL*29692
H=13
i=(F-G)>>(uint(H)%32)
j=(G+F)>>(uint(H)%32)
j:J=int32(*_i16(a,uint32(l2)+22))
K=int32(*_u16(a,uint32(l2)+54))
if(J|K)&65535!=0{k=K
goto e
}
L=0
aO=int32(*_u16(a,uint32(l2)+86))
if aO!=0{k=L
goto e
}
aP=int32(*_u16(a,uint32(l2)+118))
if aP==0{goto k
}
k=L
e:aQ=int32(*_i16(a,uint32(l2)+6))
aR= *_i32(a,uint32(b)+12)
N=aQ*aR<<15|4096
aS=int32(*_i16(a,uint32(l2)+86))
aT= *_i32(a,uint32(b)+172)
aU=int32(*_i16(a,uint32(l2)+118))
aV= *_i32(a,uint32(b)+236)
aW= *_i32(a,uint32(b)+108)
aX= *_i32(a,uint32(b)+44)
O=aS*aT*6967+aU*aV*-5906+aW*base.I32_extend16_s(k)*-10426+J*aX*29692
P=13
l=(N-O)>>(uint(P)%32)
n=(N+O)>>(uint(P)%32)
l:R=int32(*_i16(a,uint32(l2)+26))
S=int32(*_u16(a,uint32(l2)+58))
if(R|S)&65535!=0{o=S
goto f
}
T=0
a0=int32(*_u16(a,uint32(l2)+90))
if a0!=0{o=T
goto f
}
a1=int32(*_u16(a,uint32(l2)+122))
if a1==0{goto m
}
o=T
f:a2=int32(*_i16(a,uint32(l2)+10))
a3= *_i32(a,uint32(b)+20)
U=a2*a3<<15|4096
a4=int32(*_i16(a,uint32(l2)+90))
a5= *_i32(a,uint32(b)+180)
a6=int32(*_i16(a,uint32(l2)+122))
a7= *_i32(a,uint32(b)+244)
a8= *_i32(a,uint32(b)+116)
a9= *_i32(a,uint32(b)+52)
V=a4*a5*6967+a6*a7*-5906+a8*base.I32_extend16_s(o)*-10426+R*a9*29692
W=13
p=(U-V)>>(uint(W)%32)
q=(V+U)>>(uint(W)%32)
n:bc= *_i32(a,uint32(l0)+324)
Y=int32(*_i16(a,uint32(l2)+30))
Z=int32(*_u16(a,uint32(l2)+62))
if(Y|Z)&65535!=0{r=Z
goto g
}
aa=0
bd=int32(*_u16(a,uint32(l2)+94))
if bd!=0{r=aa
goto g
}
be=int32(*_u16(a,uint32(l2)+126))
if be==0{goto o
}
r=aa
g:bf=int32(*_i16(a,uint32(l2)+14))
bg= *_i32(a,uint32(b)+28)
ab=bf*bg<<15|4096
bh=int32(*_i16(a,uint32(l2)+94))
bi= *_i32(a,uint32(b)+188)
bj=int32(*_i16(a,uint32(l2)+126))
bk= *_i32(a,uint32(b)+252)
bl= *_i32(a,uint32(b)+124)
bm= *_i32(a,uint32(b)+60)
ac=bh*bi*6967+bj*bk*-5906+bl*base.I32_extend16_s(r)*-10426+Y*bm*29692
ad=13
s=(ab-ac)>>(uint(ad)%32)
t=(ac+ab)>>(uint(ad)%32)
p:c=bc+128
bp= *_i32(a,uint32(l3))
u=bp+l4
if j!=0{goto a
}
if n!=0{goto a
}
if q!=0{goto a
}
if t!=0{goto a
}
af=int32(*_u8(a,uint32(c+int32(uint32(g+16)>>5)&1023)))
*_u8(a,uint32(u))=uint8(af)
ak=af
q: *_u8(a,uint32(u)+1)=uint8(ak)
bs= *_i32(a,uint32(l3)+4)
d=bs+l4
if i!=0{goto c
}
if l!=0{goto c
}
if p!=0{goto c
}
if s==0{goto r
}
c:al=f<<15+524288
am=s*-5906+i*29692+p*6967+l*-10426
an=20
ao=1023
bt=int32(*_u8(a,uint32(c+int32(uint32(al+am)>>(uint(an)%32))&ao)))
*_u8(a,uint32(d))=uint8(bt)
bu=int32(*_u8(a,uint32(c+int32(uint32(al-am)>>(uint(an)%32))&ao)))
*_u8(a,uint32(d)+1)=uint8(bu)
return
b:au=int32(*_i16(a,uint32(l2)))
av= *_i32(a,uint32(b))
z=au*av<<15|4096
aw=int32(*_i16(a,uint32(l2)+80))
ax= *_i32(a,uint32(b)+160)
ay=int32(*_i16(a,uint32(l2)+112))
az= *_i32(a,uint32(b)+224)
aA= *_i32(a,uint32(b)+96)
aB= *_i32(a,uint32(b)+32)
A=aw*ax*6967+ay*az*-5906+aA*base.I32_extend16_s(e)*-10426+v*aB*29692
B=13
f=(z-A)>>(uint(B)%32)
g=(A+z)>>(uint(B)%32)
goto h
i:aM=int32(*_i16(a,uint32(l2)+2))
aN= *_i32(a,uint32(b)+4)
I=aM*aN<<2
i=I
j=I
goto j
k:aY=int32(*_i16(a,uint32(l2)+6))
aZ= *_i32(a,uint32(b)+12)
Q=aY*aZ<<2
l=Q
n=Q
goto l
m:ba=int32(*_i16(a,uint32(l2)+10))
bb= *_i32(a,uint32(b)+20)
X=ba*bb<<2
p=X
q=X
goto n
o:bn=int32(*_i16(a,uint32(l2)+14))
bo= *_i32(a,uint32(b)+28)
ae=bn*bo<<2
s=ae
t=ae
goto p
a:ag=g<<15+524288
ah=t*-5906+j*29692+q*6967+n*-10426
ai=20
aj=1023
bq=int32(*_u8(a,uint32(c+int32(uint32(ag+ah)>>(uint(ai)%32))&aj)))
*_u8(a,uint32(u))=uint8(bq)
br=int32(*_u8(a,uint32(c+int32(uint32(ag-ah)>>(uint(ai)%32))&aj)))
ak=br
goto q
r:ap=int32(*_u8(a,uint32(c+int32(uint32(f+16)>>5)&1023)))
*_u8(a,uint32(d))=uint8(ap)
*_u8(a,uint32(d)+1)=uint8(ap)
return
}
func Fn30914(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,by,c,y,N,O,bz,bA,l,s,z,P,Q,R,bB,bC int32
var t,b,S,T,n,h,U,V,bD,W,X,Y,Z,bE,aa,ab int32
var ac,ad,bF,ae,af,ag,ah,bG,u,ai,A,aj,ak,al,am,an int32
var B,v,ao,ap,aq,bH,C,ar,as,at,o,e,d,au,bI,av int32
var bJ,aw,ax,ay,D,w,az,aA,aB,bK,E,aC,aD,aE,aF,aG int32
var aH,aI,aJ,F,aK,p,i,aL,aM,aN,bL,aO,aP,aQ,aR,bM int32
var aS,aT,aU,aV,bN,aW,aX,aY,aZ,bO,G,a0,a1,bP,a2,a3 int32
var a4,H,x,a5,a6,a7,bQ,I,a8,a9,ba,bb,bc,bd,be,J int32
var bf,q,j,bg,bh,bi,bR,bj,bk,bl,bS,bm,bn,bo,bT,bp int32
var bq,br,bU,K,bs,r,bV,bt,f,bW,bX,bY,bZ,b0,b1,b2 int32
var b3,bu,b4,L,bv,b5,bw,k,b6,b7,bx int32
g=0
by=m.G0
c=by-16
m.G0=c
*_i32(a,uint32(c)+12)=g
y= *_i32(a,uint32(l0)+100)
N= *_i32(a,uint32(l0)+784)
if N==g{goto e
}
l=N
f:s= *_i32(a,uint32(l)+12)
z= *_i32(a,uint32(s))
P= *_i32(a,uint32(l)+4)
if P==0{goto g
}
t=P
h:if uint32(l1)<uint32(z){goto i
}
b=z
j:if b==0{goto k
}
S=b&3
if 4<=uint32(b){goto l
}
al=l2
am=t
an=g
m:B=al
v=am
ao=an
ap=S
n:aq= *_i32(a,uint32(B))
bH= *_i32(a,uint32(v))
if aq!=bH{goto o
}
C=ao
p:ar=4
as=v+ar
at=ap-1
if at!=0{B=B+ar
v=as
ao=C
ap=at
goto n
}
o=as
e=C
d:d= *_i32(a,uint32(s))
au= *_i32(a,uint32(l0)+4)
if au&2147418112!=0{goto q
}
if uint32(d)<=uint32(b){r=e
goto c
}
bP= *_i32(a,uint32(s)+12)
a2=bP+b*24
a3=(d-b)&3
if a3==0{goto r
}
a4=a3
H=a2
x=o
a5=e
a6=b
s:a7= *_i32(a,uint32(H+8))
bQ= *_i32(a,uint32(x))
if a7!=bQ{goto t
}
I=a5
u:a8=x+4
a9=H+24
ba=1
bb=a6+ba
bc=a4-ba
if bc!=0{a4=bc
H=a9
x=a8
a5=I
a6=bb
goto s
}
bd=a9
be=a8
J=I
bf=bb
v:if 4294967292<uint32(b-d){r=J
goto c
}
q=bd
j=be
bg=J
bh=d-bf
w:bi= *_i32(a,uint32(q+8))
bR= *_i32(a,uint32(j))
if bi!=bR{goto x
}
bj=bg
y:bk= *_i32(a,uint32(q+32))
bl=j+4
bS= *_i32(a,uint32(bl))
if bk!=bS{goto z
}
bm=bj
A:bn= *_i32(a,uint32(q+56))
bo=j+8
bT= *_i32(a,uint32(bo))
if bn!=bT{goto B
}
bp=bm
C:bq= *_i32(a,uint32(q+80))
br=j+12
bU= *_i32(a,uint32(br))
if bq!=bU{goto D
}
K=bp
E:bs=bh-4
if bs!=0{q=q+96
j=j+16
bg=K
bh=bs
goto w
}
r=K
c:bV= *_i32(a,uint32(l)+8)
if bV!=0{goto F
}
G:bt=0
f=Fn30732(m,y,4,bt,d,bt,c+12)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(c)+12)
if bX!=0{k=f
goto b
}
bY= *_i32(a,uint32(l0)+784)
bZ=int32(*_u8(a,uint32(bY)+24))
if bZ==0{goto H
}
I:b1= *_i32(a,uint32(l)+4)
Fn30913(m,l0,b,b1,f)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(s))
bu=Fn30909(m,l0,b3,f,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(c)+12)=bu
if bu!=0{k=f
goto b
}
if b==0{k=f
goto b
}
L=f
bv=b
J:b5= *_i32(a,uint32(L))
if b5==0{goto K
}
*_i32(a,uint32(c)+12)= -2
k=f
b:Fn30730(m,y,k)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(c)+12)
bx=b7
L:m.G0=c+16
return bx
e:O=Fn30911(m,l0,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(c)+12)=O
if O!=0{k=g
goto b
}
bA= *_i32(a,uint32(l0)+784)
l=bA
goto f
a:return 0
g:Q=0
R=Fn30732(m,y,4,Q,z,Q,c+12)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(l)+4)=R
bC= *_i32(a,uint32(c)+12)
if bC!=0{k=g
goto b
}
t=R
goto h
i:b=l1
goto j
k:o=t
e=g
goto d
l:T=b& -4
n=l2
h=t
U=g
M:V= *_i32(a,uint32(n))
bD= *_i32(a,uint32(h))
if V!=bD{goto N
}
W=U
O:X=4
Y= *_i32(a,uint32(n+X))
Z=h+X
bE= *_i32(a,uint32(Z))
if Y!=bE{goto P
}
aa=W
Q:ab=8
ac= *_i32(a,uint32(n+ab))
ad=h+ab
bF= *_i32(a,uint32(ad))
if ac!=bF{goto R
}
ae=aa
S:af=12
ag= *_i32(a,uint32(n+af))
ah=h+af
bG= *_i32(a,uint32(ah))
if ag!=bG{goto T
}
u=ae
U:ai=16
A=h+ai
aj=n+ai
ak=T-4
if ak!=0{T=ak
n=aj
h=A
U=u
goto M
}
if S==0{o=A
e=u
goto d
}
al=aj
am=A
an=u
goto m
N: *_i32(a,uint32(h))=V
W=1
goto O
P: *_i32(a,uint32(Z))=Y
aa=1
goto Q
R: *_i32(a,uint32(ad))=ac
ae=1
goto S
T: *_i32(a,uint32(ah))=ag
u=1
goto U
o: *_i32(a,uint32(v))=aq
C=1
goto p
q:if uint32(d)<=uint32(b){r=e
goto c
}
bI= *_i32(a,uint32(s)+16)
av=12
bJ= *_i32(a,uint32(bI+int32(uint32(au)>>16)*av-av))
aw=bJ+b<<2
ax=(d-b)&3
if ax==0{goto V
}
ay=ax
D=aw
w=o
az=e
aA=b
W:aB= *_i32(a,uint32(D))
bK= *_i32(a,uint32(w))
if aB!=bK{goto X
}
E=az
Y:aC=4
aD=w+aC
aE=D+aC
aF=1
aG=aA+aF
aH=ay-aF
if aH!=0{ay=aH
D=aE
w=aD
az=E
aA=aG
goto W
}
aI=aE
aJ=aD
F=E
aK=aG
Z:if 4294967292<uint32(b-d){r=F
goto c
}
p=aI
i=aJ
aL=F
aM=d-aK
aa:aN= *_i32(a,uint32(p))
bL= *_i32(a,uint32(i))
if aN!=bL{goto ab
}
aO=aL
ac:aP=4
aQ= *_i32(a,uint32(p+aP))
aR=i+aP
bM= *_i32(a,uint32(aR))
if aQ!=bM{goto ad
}
aS=aO
ae:aT=8
aU= *_i32(a,uint32(p+aT))
aV=i+aT
bN= *_i32(a,uint32(aV))
if aU!=bN{goto af
}
aW=aS
ag:aX=12
aY= *_i32(a,uint32(p+aX))
aZ=i+aX
bO= *_i32(a,uint32(aZ))
if aY!=bO{goto ah
}
G=aW
ai:a0=16
a1=aM-4
if a1!=0{p=p+a0
i=i+a0
aL=G
aM=a1
goto aa
}
r=G
goto c
V:aI=aw
aJ=o
F=e
aK=b
goto Z
X: *_i32(a,uint32(w))=aB
E=1
goto Y
ab: *_i32(a,uint32(i))=aN
aO=1
goto ac
ad: *_i32(a,uint32(aR))=aQ
aS=1
goto ae
af: *_i32(a,uint32(aV))=aU
aW=1
goto ag
ah: *_i32(a,uint32(aZ))=aY
G=1
goto ai
r:bd=a2
be=o
J=e
bf=b
goto v
t: *_i32(a,uint32(x))=a7
I=1
goto u
x: *_i32(a,uint32(j))=bi
bj=1
goto y
z: *_i32(a,uint32(bl))=bk
bm=1
goto A
B: *_i32(a,uint32(bo))=bn
bp=1
goto C
D: *_i32(a,uint32(br))=bq
K=1
goto E
F:if r&255==0{bx= -1
goto L
}
goto G
H:Fn30912(m,l0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto I
K:bw=bv-1
if bw!=0{L=L+4
bv=bw
goto J
}
k=f
goto b
}
func Fn31150(m*base.Module,l0 int32,l1 int32){a:=m.M
var aJ,aK,aL,g,aM,d,aN,aO,b,h,o,aP,T,aQ,U,V int32
var B,i,C,p,W,D,X,Y,t,u,Z,aa,aR,ab,ac,E int32
var j,F,q,ad,G,ae,af,v,w,ag,ah,aS,ai,aj,H,k int32
var I,r,ak,J,al,am,x,y,an,ao,aT,c,aU,aV,aW,f int32
var ap,aX,aY,aZ,aq,ar,a0,as,a1,a2,at,au,a3,a4,av,a5 int32
var a6,K,a7,aw,ax,l,a8,a9,ba,bb,bc,bd,be,bf,bg,bh int32
var bi,bj,L,ay,N,az,bk,bl,bm,aA,aB,bn,bo,aC,bp,e int32
var n,aD,O,bq,br,bs,bt,bu,bv,bw,bx,aE,by,bz,bA,s int32
var P,bB,z,bC,bD,aF,bE,aG,bF,aH,bG,bH,bI,bJ,Q,R int32
var bK,bL,aI,A,S int32
_,_,_,_,_=a9,bc,bf,bi,bl
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto r
}
aL=m.G0
g=aL-16
m.G0=g
aM= *_i32(a,uint32(l0)+492)
d= *_i32(a,uint32(l1)+8)
aN= *_i32(a,uint32(l1)+28)
m.T0[aN].(func(*base.Module,int32))(m,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
b= *_i32(a,uint32(l1))
if uint32(d)<=uint32(b){goto s
}
h=int32(*_u8(a,uint32(b)))
if h!=91{goto t
}
u:o= *_i32(a,uint32(l1)+16)
if h==91{goto v
}
aP= *_i32(a,uint32(l1)+36)
T=m.T0[aP].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if T<257{c=T
goto k
}
*_i32(a,uint32(l1)+12)=3
b:m.G0=g+16
return
r:base.Wasm_trap_unreachable()
for{}
a:return
s: *_i32(a,uint32(l1)+12)=3
goto b
k:aU= *_i32(a,uint32(l1)+28)
m.T0[aU].(func(*base.Module,int32))(m,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l1))
if uint32(d)<=uint32(aW){goto b
}
f=l1+92
ap= *_i32(a,uint32(l0)+384)
if ap==0{goto l
}
Fn30730(m,o,ap)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l0)+384)=0
aY= *_i32(a,uint32(l0)+388)
Fn30730(m,o,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
aq=0
*_i32(a,uint32(l0)+388)=aq
ar= *_i32(a,uint32(l1)+136)
if ar==aq{goto l
}
m.T0[ar].(func(*base.Module,int32))(m,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
l: *_i32(a,uint32(l1)+88)=c
*_i32(a,uint32(l0)+372)=c
as=0
a1=Fn30786(m,o,2,as,c,as,g+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l0)+384)=a1
at= *_i32(a,uint32(g)+12)
if at!=0{S=at
goto e
}
au=0
a3=Fn30786(m,o,4,au,c,au,g+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l0)+388)=a3
av= *_i32(a,uint32(g)+12)
if av!=0{S=av
goto e
}
a5= *_i32(a,uint32(aM))
a6= *_i32(a,uint32(a5))
K=m.T0[a6].(func(*base.Module,int32,int32,int32)int32)(m,f,c,o)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(g)+12)=K
if K!=0{S=K
goto e
}
if c<=0{goto m
}
aw=c&3
ax=0
if 4<=uint32(c){goto w
}
ay=ax
x:N=ay
az=aw
y:bk= *_i32(a,uint32(l1)+132)
bl=m.T0[bk].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,N,8867835,8)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
aA=1
aB=az-aA
if aB!=0{N=N+aA
az=aB
goto y
}
m:bn= *_i32(a,uint32(l1)+28)
m.T0[bn].(func(*base.Module,int32))(m,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
aC= *_i32(a,uint32(l1))
if uint32(d)<=uint32(aC){A=b
goto c
}
bp=base.B2i32(h==91)
e=aC
n=0
z:aD=int32(*_u8(a,uint32(e)))
switch aD-93{case 0:goto A
default:case 7:goto B
}
d:if bp==0{goto C
}
D:if h==91{goto E
}
bt= *_i32(a,uint32(l1)+36)
bu=m.T0[bt].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(l1)+28)
m.T0[bw].(func(*base.Module,int32))(m,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aE= *_i32(a,uint32(l1))
if e!=aE{s=aE
P=bu
goto n
}
*_i32(a,uint32(l1)+12)=2
goto b
F:if uint32(d)<=uint32(b+17){goto o
}
U=8857664
V=int32(*_u8(a,uint32(b)))
if V==0{goto G
}
B=b+1
i=U
C=15
p=V
H:W=int32(*_u8(a,uint32(i)))
if p!=W{t=i
u=p
goto f
}
if W==0{t=i
u=p
goto f
}
if C==0{t=i
u=p
goto f
}
D=1
X=i+D
Y=int32(*_u8(a,uint32(B)))
if Y!=0{B=B+D
i=X
C=C-D
p=Y
goto H
}
t=X
u=0
f:Z=t
aa=u
I:aR=int32(*_u8(a,uint32(Z)))
if aa-aR!=0{goto o
}
*_i32(a,uint32(l0)+368)=2
goto b
t:if 9<uint32((h-48)&255){goto F
}
goto u
v: *_i32(a,uint32(l1))=b+1
c=256
goto k
o:if uint32(d)<=uint32(b+15){goto p
}
ab=8857479
ac=int32(*_u8(a,uint32(b)))
if ac==0{goto J
}
E=b+1
j=ab
F=13
q=ac
K:ad=int32(*_u8(a,uint32(j)))
if q!=ad{v=j
w=q
goto g
}
if ad==0{v=j
w=q
goto g
}
if F==0{v=j
w=q
goto g
}
G=1
ae=j+G
af=int32(*_u8(a,uint32(E)))
if af!=0{E=E+G
j=ae
F=F-G
q=af
goto K
}
v=ae
w=0
g:ag=v
ah=w
L:aS=int32(*_u8(a,uint32(ag)))
if ah-aS!=0{goto p
}
*_i32(a,uint32(l0)+368)=4
goto b
G:Z=U
aa=0
goto I
p:if uint32(d)<=uint32(b+18){goto q
}
ai=8857681
aj=int32(*_u8(a,uint32(b)))
if aj==0{goto M
}
H=b+1
k=ai
I=16
r=aj
N:ak=int32(*_u8(a,uint32(k)))
if r!=ak{x=k
y=r
goto h
}
if ak==0{x=k
y=r
goto h
}
if I==0{x=k
y=r
goto h
}
J=1
al=k+J
am=int32(*_u8(a,uint32(H)))
if am!=0{H=H+J
k=al
I=I-J
r=am
goto N
}
x=al
y=0
h:an=x
ao=y
O:aT=int32(*_u8(a,uint32(an)))
if ao-aT!=0{goto q
}
*_i32(a,uint32(l0)+368)=3
goto b
J:ag=ab
ah=0
goto L
q: *_i32(a,uint32(l1)+12)=162
goto b
M:an=ai
ao=0
goto O
e: *_i32(a,uint32(l1)+12)=S
goto b
w:l=ax
P:a8= *_i32(a,uint32(l1)+132)
a9=m.T0[a8].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l,8867835,8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(l1)+132)
bc=m.T0[bb].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l+1,8867835,8)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l1)+132)
bf=m.T0[be].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l+2,8867835,8)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(l1)+132)
bi=m.T0[bh].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l+3,8867835,8)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
L=l+4
if L!=c&2147483644{l=L
goto P
}
if aw==0{goto m
}
ay=L
goto x
c: *_i32(a,uint32(l1))=A
*_i32(a,uint32(l0)+368)=1
goto b
Q:A=Q
goto c
A:A=e+1
goto c
B:O=e+3
if uint32(d)<=uint32(O){goto d
}
bq=int32(*_u8(a,uint32(e)+1))
if bq!=101{goto d
}
br=int32(*_u8(a,uint32(e)+2))
if br!=102{goto d
}
bs=int32(*_u8(a,uint32(O)))
switch bs{case 0,9,10,12,13,32:A=O
goto c
default:goto d
}
i:bK= *_i32(a,uint32(l1)+28)
m.T0[bK].(func(*base.Module,int32))(m,l1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aI= *_i32(a,uint32(l1))
if uint32(aI)<uint32(d){e=aI
n=R
goto z
}
goto Q
n:if uint32(d)<=uint32(s+2){goto j
}
bB=int32(*_u8(a,uint32(s)))
if bB!=47{goto j
}
if c<=n{goto j
}
z=s+1
*_i32(a,uint32(l1))=z
bC= *_i32(a,uint32(l1)+32)
m.T0[bC].(func(*base.Module,int32))(m,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aF= *_i32(a,uint32(l1))
if uint32(d)<=uint32(aF){goto b
}
bE= *_i32(a,uint32(l1)+12)
if bE!=0{goto b
}
aG=aF-z
bF= *_i32(a,uint32(l1)+132)
aH=m.T0[bF].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,P,z,aG+1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l1)+12)=aH
if aH!=0{goto b
}
bH= *_i32(a,uint32(l1)+112)
bI= *_i32(a,uint32(bH+P<<2))
bJ=0
*_u8(a,uint32(bI+aG))=uint8(bJ)
Q=z
R=n+1
goto i
R:by= *_i32(a,uint32(l1)+32)
m.T0[by].(func(*base.Module,int32))(m,l1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l1)+12)
if bA!=0{goto b
}
Q=e
R=n
goto i
C:if 9<uint32((aD-48)&255){goto R
}
goto D
E:s=e
P=n
goto n
j:if h!=91{Q=s
R=n
goto i
}
*_i32(a,uint32(l1)+12)=2
goto b
}
func Fn33958(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aT,s,l,t,Z,I,e,p,C,n,aa,aU,ab,ac,aV,ad int32
var u,aW,ae,af,ag,ah,J,D,E,aX,ai,K,v,F,aY,q int32
var w,r,G,h,L,aj,aZ,ak,al,a0,am,H,a1,an,ao,ap int32
var aq,N,O,ar,a2,as,x,a3,at,au,P,a4,Q,R,a5,S int32
var av,i,aw,ax,ay,o,T,az,a6,aA,a7,aB,aC,aD,b,f int32
var g,aE,a8,aF,y,U,j,k,z,V,aG,a9,aH,aI,ba,aJ int32
var W,bb,aK,aL,aM,aN,aO,aP,A,bc,aQ,d,aR,bd,X,Y int32
var aS,B,be,bf,c int32
f:aT= *_i32(a,uint32(l0)+388)
switch aT{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
default:}
p:aC= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(l0)+392)=aC
*_i32(a,uint32(l0)+380)=aC
aD=0
q: *_i32(a,uint32(l0)+388)=aD
goto f
r:return c
a:goto r
b:aE=int32(*_u8(a,uint32(int32(uint32(g)>>5))+uint32(_consts[176])))
if aE==0{c=b
goto a
}
a8= *_i32(a,uint32(aE<<2)+uint32(_consts[177]))
if int32(uint32(a8)>>(uint(g)%32))&1==0{c=b
goto a
}
if b&2096897==3841{goto h
}
if f==l{c=b
goto a
}
aF=0
y= *_i32(a,uint32(l0)+376)
U= *_i32(a,uint32(l0)+380)
j=int32(*_u8(a,uint32(y+U)))
if uint32(j)<204{X=aF
goto i
}
if j!=234{goto s
}
t:k=65533
z=U+1
V= *_i32(a,uint32(l0)+384)
if z==V{d=k
goto c
}
if 224<=uint32(j){goto u
}
aP=z
A=j&31
v:bc=int32(*_u8(a,uint32(aP+y)))
aQ=bc^ -128
if 63<uint32(aQ&255){d=k
goto c
}
if 1023<uint32(A){goto w
}
if uint32(A)<12{goto x
}
d=aQ&255|A<<6
c:aR=int32(*_u8(a,uint32(int32(uint32(d)>>5))+uint32(_consts[178])))
if aR==0{goto y
}
bd= *_i32(a,uint32(aR<<2)+uint32(_consts[179]))
X=int32(uint32(bd)>>(uint(d)%32))&1
i:Y=X
j:if Y==0{c=b
goto a
}
if uint32(b)<128{B= -1
goto e
}
if 2048<=uint32(b){goto h
}
B= -2
e: *_i32(a,uint32(l0)+380)=B+f
be=Fn33955(m,l0,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto z
}
if be!=0{goto f
}
c= -1
goto a
g:b=65533
f=l
g=n
goto b
m:aA= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+392)=aA
a7= *_i32(a,uint32(l0)+396)
if aA!=a7{goto A
}
aB=0
B: *_i32(a,uint32(l0)+388)=aB
goto f
o:x= *_i32(a,uint32(l0)+380)
a3= *_i32(a,uint32(l0)+412)
at=int32(*_i16(a,uint32(l0)+408))
if at<0{goto C
}
au=at>>5
D:if x==au{goto p
}
P=l0+404
a4= *_i32(a,uint32(P)+8)
Q=int32(*_i16(a,uint32(P)+4))
if Q<0{goto E
}
R=Q>>5
F:if uint32(R)<=uint32(x){o=65535
goto d
}
a5= *_i32(a,uint32(P)+16)
if Q&2!=0{goto G
}
S=a5
H:av=S+x<<1
i=int32(*_u16(a,uint32(av)))
if i&63488!=55296{o=i
goto d
}
if i&1024==0{goto I
}
if x<=0{o=i
goto d
}
ay=int32(*_u16(a,uint32(av-2)))
if ay&64512!=55296{o=i
goto d
}
o=i+ay<<10-56613888
d:T=o
J:if uint32(T)<65536{goto K
}
az=2
L:a6= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+380)=az+a6
return T
n:F= *_i32(a,uint32(l0)+380)
aY= *_i32(a,uint32(l0)+396)
if F==aY{aD=0
goto q
}
q=F+1
*_i32(a,uint32(l0)+380)=q
w= *_i32(a,uint32(l0)+376)
r=int32(*_i8(a,uint32(w+F)))
G=r&255
if 0<=r{goto M
}
h=65533
L= *_i32(a,uint32(l0)+384)
if q==L{c=h
goto a
}
if 4294967264<=uint32(r){goto N
}
if uint32(r)<4294967234{c=h
goto a
}
O=q
ar=G&31
O:a2=int32(*_u8(a,uint32(O+w)))
as=(a2^ -128)&255
if 63<uint32(as){c=h
goto a
}
*_i32(a,uint32(l0)+380)=O+1
return ar<<6|as
l:s= *_i32(a,uint32(l0)+380)
l= *_i32(a,uint32(l0)+384)
if s==l{goto P
}
t= *_i32(a,uint32(l0)+376)
Z=t+s
I=int32(*_i8(a,uint32(Z)))
if 0<=l{goto k
}
if I!=0{goto k
}
return-1
P:return-1
k:if 0<=I{goto Q
}
e=s+1
*_i32(a,uint32(l0)+380)=e
p=int32(*_i8(a,uint32(Z)))
C=p&255
if 0<=p{c=C
goto a
}
n=65533
if e==l{goto g
}
if 4294967264<=uint32(p){goto R
}
if uint32(p)<4294967234{goto S
}
D=e
E=C&31
T:aX=int32(*_u8(a,uint32(D+t)))
ai=(aX^ -128)&255
if 63<uint32(ai){goto U
}
K=D+1
*_i32(a,uint32(l0)+380)=K
v=E<<6|ai
if 1023<uint32(E){goto V
}
if uint32(v)<192{c=v
goto a
}
b=v
f=K
g=v
goto b
Q: *_i32(a,uint32(l0)+380)=s+1
return I
R:if uint32(p)<=4294967279{goto W
}
if 4294967284<uint32(p){goto X
}
ac=int32(*_u8(a,uint32(e+t)))
aV=int32(*_i8(a,uint32(int32(uint32(ac)>>4))+uint32(_consts[180])))
ad=C-240
if int32(uint32(aV)>>(uint(ad)%32))&1==0{goto Y
}
u=s+2
*_i32(a,uint32(l0)+380)=u
if u==l{goto g
}
aW=int32(*_u8(a,uint32(u+t)))
ae=aW^ -128
if 63<uint32(ae&255){goto Z
}
af=ae
ag=u
ah=ac&63|ad<<6
aa:J=ag+1
*_i32(a,uint32(l0)+380)=J
if J==l{goto g
}
D=J
E=af&255|ah<<6
goto T
W:aa=C&15
aU=int32(*_u8(a,uint32(aa)+uint32(_consts[181])))
ab=int32(*_u8(a,uint32(e+t)))
if int32(uint32(aU)>>(uint(int32(uint32(ab)>>5))%32))&1!=0{af=ab&63
ag=e
ah=aa
goto aa
}
b=65533
f=e
g=n
goto b
X:b=65533
f=e
g=n
goto b
Y:b=65533
f=e
g=n
goto b
Z:b=65533
f=u
g=n
goto b
S:b=65533
f=e
g=n
goto b
U:b=65533
f=D
g=n
goto b
V:b=v
f=K
g=int32(uint32(E)>>4)+55232
goto b
M:return G
N:if uint32(r)<=4294967279{goto ab
}
if 4294967284<uint32(r){c=h
goto a
}
al=int32(*_u8(a,uint32(q+w)))
a0=int32(*_i8(a,uint32(int32(uint32(al)>>4))+uint32(_consts[180])))
am=G-240
if int32(uint32(a0)>>(uint(am)%32))&1==0{c=h
goto a
}
H=F+2
*_i32(a,uint32(l0)+380)=H
if H==L{c=h
goto a
}
a1=int32(*_u8(a,uint32(H+w)))
an=a1^ -128
if 63<uint32(an&255){c=h
goto a
}
ao=an
ap=H
aq=al&63|am<<6
ac:N=ap+1
*_i32(a,uint32(l0)+380)=N
if N==L{c=h
goto a
}
O=N
ar=ao&255|aq<<6
goto O
ab:aj=G&15
aZ=int32(*_u8(a,uint32(aj)+uint32(_consts[181])))
ak=int32(*_u8(a,uint32(q+w)))
if int32(uint32(aZ)>>(uint(int32(uint32(ak)>>5))%32))&1==0{c=h
goto a
}
ao=ak&63
ap=q
aq=aj
goto ac
C:au=a3
goto D
E:R=a4
goto F
G:S=l0+410
goto H
I:aw=x+1
if aw==R{o=i
goto d
}
ax=int32(*_u16(a,uint32(S+aw<<1)))
if ax&64512!=56320{o=i
goto d
}
T=i<<10+ax-56613888
goto J
K:az=1
goto L
A:aB=2
goto B
h:if uint32(b)<55296{B= -3
goto e
}
if uint32(b-1114112)<4293910528{B=0
goto e
}
if uint32(b)<65536{goto ad
}
aS= -4
ae:B=aS
goto e
s:if uint32((j+28)&255)<10{X=aF
goto i
}
goto t
u:if uint32(j)<=239{goto af
}
if 244<uint32(j){d=k
goto c
}
aI=int32(*_u8(a,uint32(z+y)))
ba=int32(*_i8(a,uint32(int32(uint32(aI)>>4))+uint32(_consts[180])))
aJ=j-240
if int32(uint32(ba)>>(uint(aJ)%32))&1==0{d=k
goto c
}
W=U+2
if W==V{d=k
goto c
}
bb=int32(*_u8(a,uint32(W+y)))
aK=bb^ -128
if 63<uint32(aK&255){d=k
goto c
}
aL=aK
aM=W
aN=aI&63|aJ<<6
ag:aO=aM+1
if aO==V{d=k
goto c
}
aP=aO
A=aL&255|aN<<6
goto v
af:aG=j&15
a9=int32(*_u8(a,uint32(aG)+uint32(_consts[181])))
aH=int32(*_u8(a,uint32(z+y)))
if int32(uint32(a9)>>(uint(int32(uint32(aH)>>5))%32))&1==0{d=k
goto c
}
aL=aH&63
aM=z
aN=aG
goto ag
w:d=int32(uint32(A)>>4)+55232
goto c
x:Y=0
goto j
y:Y=0
goto j
ad:aS= -3
goto ae
z:return 0
}
func Fn35130(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,av,aw,F,b3,ax,ay,b4,az,aA,aB,aC,R,n,o,t int32
var g,p,aD,S,u,aE,v,w,h,aF,aG,T,aH,aI,U,aJ int32
var aK,x,G,H,I,b5,J,b6,aL,aM,aN,aO,aP,aQ,aR,aS int32
var V,b,e,f,k,q,r,y,z,K,j,L,W,aT,aU,aV int32
var c,l,b7,aW,aX,aY,aZ,a0,a1,X,a2,a3,Y,a4,a5,N int32
var a6,a7,b8,a8,a9,ba,bb,bc,Z,b9,bd,aa,be,bf,ab,ca int32
var bg,cb,ac,cc,bh,ad,bi,bj,ae,cd,bk,bl,af,ce,bm,cf int32
var bn,bo,bp,bq,br,bs,bt,bu,bv,ag,cg,bw,bx,ah,by,ai int32
var bz,bA,O,ch,bB,bC,bD,bE,bF,bG,bH,bI,aj,ci,bJ,bK int32
var ak,bL,al,bM,bN,P,cj,bO,bP,bQ,am,bR,an,Q,ck,bS int32
var cl,bT,d,bU,A,B,cm,cn,bV,bW,ao,co,ap,cp,bX,aq int32
var cq,ar,cr,as,bY,bZ,b0,b1,b2,at,au,C,s,D,E int32
_=b6
i= *_i32(a,uint32(l0)+4)
av= *_i32(a,uint32(i)+52)
if av!=0{goto q
}
aw=64
r:F= *_i32(a,uint32(l0)+12)
b3= *_i32(a,uint32(l0)+8)
ax= *_i32(a,uint32(i)+56)
ay=0
b4= *_i32(a,uint32(l0)+20)
az= *_i32(a,uint32(l0)+16)
aA=b4-az
if ay<aA{goto s
}
aB=ay
t:if aB!=0{goto u
}
aC=0
v:R=aC
n=az
o=ax
t=aA
g=b3
p=aw
e:if R==0{goto w
}
if uint32(g)<uint32(F){goto x
}
C=n
s=0-o
D=g
E=p
b: *_i32(a,uint32(i)+52)=E
*_i32(a,uint32(l0)+16)=C
*_i32(a,uint32(l0)+8)=D
*_i32(a,uint32(i)+56)=0-s&(s>>31)
return
q:aw=av
goto r
s:aB=ax
goto t
u:aC=1
goto v
f:V=aN
b=aO
e=aP
f=aQ
k=aR
q=aS
g:if V==0{goto y
}
c=e-q
if uint32(e-55204)<=4294924443{l=e&-128|64
goto c
}
if uint32(e)<12448{l=12400
goto c
}
if uint32(e-19968)<20902{l=30481
goto c
}
if 44031<uint32(e){l=49617
goto c
}
l=e&65408|64
c:if uint32(c- -64)<=127{goto z
}
if 21025<uint32(c+10513){goto h
}
if uint32(f)<2{goto h
}
if 0<=c{goto A
}
X=243
a2= -64-c
a3=base.I32_div_u_s(a2,X)
Y=a2-a3*X
if Y!=0{goto B
}
a4=0
C:a5=a4-a3+80
if Y==0{goto D
}
N=X-Y
a6=a5
E: *_u8(a,uint32(b))=uint8(a6)
if N<20{a7=N
goto i
}
a8=N+13
F: *_u8(a,uint32(b)+1)=uint8(a8)
a9=2
at=b+a9
au=f-a9
j:V=0
b=at
f=au
q=l
goto g
w:aD=(F-g)>>1
if t<aD{goto G
}
S=aD
H:if S<=0{x=n
G=o
H=g
I=p
goto d
}
u=n
aE=S+1
v=g
w=p
I:h=int32(*_u16(a,uint32(v)))
if 12287<uint32(h){x=u
G=h
H=v
I=w
goto d
}
if uint32(h)<=32{goto J
}
aG=h-w
if 127<uint32(aG- -64){x=u
G=h
H=v
I=w
goto d
}
T=h&16256|64
aH=aG-112
K: *_u8(a,uint32(u))=uint8(aH)
aI=v+2
U=1
aJ=u+U
aK=aE-U
if U<aK{u=aJ
aE=aK
v=aI
w=T
goto I
}
x=aJ
G=h
H=aI
I=T
d:b5= *_i32(a,uint32(l0)+20)
aN=0
aO=x
aP=G
aQ=b5-x
aR=H
aS=I
goto f
G:S=t
goto H
J:if h!=32{goto L
}
aF=w
M:T=aF
aH=h
goto K
L:aF=64
goto M
x:J=int32(*_u16(a,uint32(g)))
b6=base.B2i32(J&64512==56320)
if J&64512==56320{goto N
}
aL=o
O:if J&64512==56320{goto P
}
aM=0
Q:aN=1
aO=n
aP=aL
aQ=t
aR=g+aM
aS=p
goto f
N:aL=J+o<<10-56613888
goto O
P:aM=2
goto Q
R:V=1
b=r
e=j
f=y
k=aV
q=K
goto g
S:R=0
n=aY
o=e
t=aX
g=k
p=l
goto e
k: *_i32(a,uint32(l1))=15
C=bZ
s=b0
D=b1
E=b2
goto b
T:bZ=aU
b0=j
b1=W
b2=L
goto k
y:if uint32(F)<=uint32(k){C=b
s=e
D=k
E=q
goto b
}
if f<=0{bZ=b
b0=e
b1=k
b2=q
goto k
}
r=b
y=f
z=k
K=q
U:j=int32(*_u16(a,uint32(z)))
if 32<uint32(j){goto V
}
*_u8(a,uint32(r))=uint8(j)
if j!=32{goto W
}
L=K
X:W=z+2
if uint32(W)<uint32(F){goto Y
}
C=r+1
s=j
D=z+2
E=L
goto b
V:aV=z+2
if j&64512!=55296{goto R
}
R=1
n=r
o=j
t=y
g=aV
p=K
goto e
W:L=64
goto X
Y:aT=1
aU=r+aT
if y<2{goto T
}
r=aU
y=y-aT
z=W
K=L
goto U
z:b7=c-112
*_u8(a,uint32(b))=uint8(b7)
aW=1
aX=f-aW
aY=b+aW
if e<12288{goto S
}
at=aY
au=aX
goto j
h:if-64<=c{goto Z
}
if 4294956783<=uint32(c){goto aa
}
if 4294779636<=uint32(c){goto ab
}
bK= -187660-c
ak=243
bL=base.I32_div_u_s(bK,ak)
al=bK-bL*ak
bM=0
bN=bL+base.B2i32(al!=bM)
if al!=0{goto ac
}
P=bM
ad:if 20<=uint32(P){goto ae
}
cj=int32(*_i8(a,uint32(P)+uint32(_consts[182])))
bO=cj
af:bP=243
bQ=base.I32_div_u_s(bN,bP)
am=bN-bQ*bP
if am!=0{goto ag
}
bR=0
ah:an=bR-bQ
if am!=0{goto ai
}
Q=0
aj:if 20<=uint32(Q){goto ak
}
ck=int32(*_i8(a,uint32(Q)+uint32(_consts[182])))
bS=ck
al:if-223<=an{goto am
}
cl=int32(*_i8(a,uint32(an)+uint32(_consts[183])))
bT=cl
an:d=bO|bS<<8|bT<<16|553648128
a:bU=d>>24
if 67108864<=uint32(d){goto ao
}
A=bU
ap:if A<=f{goto aq
}
bW=i+76
ao=A-f
switch ao-1{case 0:bX=bW
goto l
case 1:ap=bW
goto m
case 2:goto ar
default:}
as: *_u8(a,uint32(i)+63)=uint8(ao)
aq=d>>(uint(ao<<3)%32)
switch f-1{case 0:as=b
goto n
case 1:ar=b
goto o
case 2:goto at
default:bY=b
}
au: *_i32(a,uint32(l1))=15
C=bY
s=e
D=k
E=l
goto b
i:b8=int32(*_u8(a,uint32(a7)+uint32(_consts[182])))
a8=b8
goto F
D: *_u8(a,uint32(b))=uint8(a5)
a7=0
goto i
A:aZ=c+ -64
a0=243
a1=base.I32_div_s(base.I32_extend16_s(aZ),a0)
N=base.I32_extend16_s(aZ-a1*a0)
a6=(a1+208)&65535
goto E
B:a4= -1
goto C
Z:if c<=10512{goto av
}
if uint32(c)<=187659{goto aw
}
ad=c-187660
bi=243
bj=base.I32_div_u_s(ad,bi)
ae=ad-bj*bi
if 20<=uint32(ae){goto ax
}
cd=int32(*_i8(a,uint32(ae)+uint32(_consts[182])))
bk=cd
ay:bl=base.I32_div_u_s(ad,int32(59049))
af=base.I32_rem_u_s(bj,int32(243))
if 20<=uint32(af){goto az
}
ce=int32(*_i8(a,uint32(af)+uint32(_consts[182])))
bm=ce
aA:if 1368640<=uint32(c){goto aB
}
cf=int32(*_i8(a,uint32(bl)+uint32(_consts[182])))
bn=cf
aC:d=bk|bm<<8|bn<<16| -33554432
goto a
av:ba=c+ -64
bb=243
bc=base.I32_div_s(base.I32_extend16_s(ba),bb)
Z=base.I32_extend16_s(ba-bc*bb)
if 20<=Z{goto aD
}
b9=int32(*_i8(a,uint32(Z)+uint32(_consts[182])))
bd=b9
aE:d=bd|(bc&65535<<8+53248)|33554432
goto a
aD:bd=Z+13
goto aE
aw:aa=c-10513
be=243
bf=base.I32_div_u_s(aa,be)
ab=aa-bf*be
if 20<=uint32(ab){goto aF
}
ca=int32(*_i8(a,uint32(ab)+uint32(_consts[182])))
bg=ca
aG:cb=base.I32_div_u_s(aa,int32(59049))
ac=base.I32_rem_u_s(bf&65535,int32(243))
if 20<=uint32(ac){goto aH
}
cc=int32(*_i8(a,uint32(ac)+uint32(_consts[182])))
bh=cc
aI:d=bg|(cb<<16+16449536)|bh<<8|50331648
goto a
aF:bg=ab+13
goto aG
aH:bh=ac+13
goto aI
ax:bk=ae+13
goto ay
az:bm=af+13
goto aA
aB:bn=bl+13
goto aC
aa:bo= -64-c
bp=65535
bq=243
br=base.I32_div_u_s(bo&bp,bq)
bs=bo-br*bq
bt=bs&bp
if bt!=0{goto aJ
}
bu=0
aK:if bt!=0{goto aL
}
bv=0
aM:ag=bv&65535
if 20<=uint32(ag){goto aN
}
cg=int32(*_i8(a,uint32(ag)+uint32(_consts[182])))
bw=cg
aO:d=bw|((bu-br)<<8+20480)|33554432
goto a
aJ:bu= -1
goto aK
aL:bv=243-bs
goto aM
aN:bw=ag+13
goto aO
ab:bx= -10513-c
ah=243
by=base.I32_div_u_s(bx,ah)
ai=bx-by*ah
bz=0
bA=by+base.B2i32(ai!=bz)
if ai!=0{goto aP
}
O=bz
aQ:if 20<=uint32(O){goto aR
}
ch=int32(*_i8(a,uint32(O)+uint32(_consts[182])))
bB=ch
aS:bC=65535
bD=243
bE=base.I32_div_u_s(bA&bC,bD)
bF=bA-bE*bD
bG=bF&bC
if bG!=0{goto aT
}
bH=0
aU:if bG!=0{goto aV
}
bI=0
aW:aj=bI&65535
if 20<=uint32(aj){goto aX
}
ci=int32(*_i8(a,uint32(aj)+uint32(_consts[182])))
bJ=ci
aY:d=bB|((bH-bE)<<16+2424832)|bJ<<8|50331648
goto a
aP:O=ah-ai
goto aQ
aR:bB=O+13
goto aS
aT:bH= -1
goto aU
aV:bI=243-bF
goto aW
aX:bJ=aj+13
goto aY
ac:P=ak-al
goto ad
ae:bO=P+13
goto af
ag:bR= -1
goto ah
ai:Q=243-am
goto aj
ak:bS=Q+13
goto al
am:bT=an+256
goto an
ao:A=4
goto ap
aq:switch A-3{case 0:B=b
goto p
case 1:goto aZ
default:bV=b
}
a0:at=bV
au=f-A
goto j
p: *_u8(a,uint32(B)+2)=uint8(d)
cm=int32(uint32(d)>>8)
*_u8(a,uint32(B)+1)=uint8(cm)
cn=int32(uint32(d)>>16)
*_u8(a,uint32(B))=uint8(cn)
bV=B+3
goto a0
aZ: *_u8(a,uint32(b))=uint8(bU)
B=b+1
goto p
l: *_u8(a,uint32(bX))=uint8(d)
goto as
m:cp=int32(uint32(d)>>8)
*_u8(a,uint32(ap))=uint8(cp)
bX=ap+1
goto l
ar:co=int32(uint32(d)>>16)
*_u8(a,uint32(i)+76)=uint8(co)
ap=i+77
goto m
n: *_u8(a,uint32(as))=uint8(aq)
bY=as+1
goto au
o:cr=int32(uint32(aq)>>8)
*_u8(a,uint32(ar))=uint8(cr)
as=ar+1
goto n
at:cq=int32(uint32(aq)>>16)
*_u8(a,uint32(b))=uint8(cq)
ar=b+1
goto o
}
func Fn35854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,aK,A,X,aL,d,Y,B,C,Z,D,aa,ab,k,aM,ac int32
var t,E,F,ad,ae,af,l,u,G,g,H,b,I,v,ag,ah int32
var n,w,J,K,L,h,N,x,aN,o,ai,aj,O,ak,aO,al int32
var am,an,aP,aQ,P,y,aR,Q,R,ao,ap,aq,S,ar,aS,T int32
var c,as,p,aT,U,V,at,f,au,aU,av,aw,q,aV,ax,z int32
var ay,az,e,i,aA,W,aB,aC,aW,aX,r,aD,aE,j,aF,aG int32
var aH,aI,aJ int32
s=0
if l4==s{goto j
}
aK= *_i32(a,uint32(l4))
if aK<=0{goto k
}
aJ=0
l:return aJ
j:return 0
k:if l0==0{goto d
}
if l1< -1{goto d
}
if l2!=0{goto e
}
if l3==0{goto e
}
d: *_i32(a,uint32(l4))=1
return 0
e:if l1== -1{goto m
}
d=l1
n:if 2001<=d{goto o
}
if d<=0{goto p
}
Y=d<<1-2
B=d
C=l0+Y
Z=l2+Y
q:D=2
aa=Z-D
ab=C-D
k=B-1
if uint32(B)<uint32(D){goto r
}
aM=int32(*_u16(a,uint32(C)))
if aM&65535!=45{B=k
C=ab
Z=aa
goto q
}
r:ac=k+1
if ac<2{l=k
u=s
goto f
}
t=k
E=ab
F=aa
s:ad=int32(*_u16(a,uint32(E)))
if 128<=uint32(ad){goto t
}
if t<=l3{goto u
}
v:ae=1
af=2
if uint32(ae)<uint32(t){t=t-ae
E=E-af
F=F-af
goto s
}
l=k
u=ac
f:if u<d{goto w
}
j=l
x:if l4==0{goto a
}
if j<0{goto a
}
aF= *_i32(a,uint32(l4))
if 0<aF{goto a
}
if j<l3{goto y
}
if l3==j{goto z
}
aH=15
A:aI=aH
B: *_i32(a,uint32(l4))=aI
a:aJ=j
goto l
m:A=0
C:X=A+2
aL=int32(*_u16(a,uint32(l0+A)))
if aL!=0{A=X
goto C
}
d=(X-2)>>1
goto n
o: *_i32(a,uint32(l4))=31
return 0
p:l=d
u=s
goto f
t: *_i32(a,uint32(l4))=10
return 0
u: *_u16(a,uint32(F))=uint16(ad)
goto v
w:G=72
g=l
H=128
b=1000000000
I=u
v=s
ag=l
D:ah=1
n=ah
w=36
J=v
K=l0+I<<(uint(ah)%32)
L=I
E:h=int32(*_u16(a,uint32(K)))
if uint32(h)<=90{goto F
}
if 122<uint32(h){goto g
}
N=h-97
G:if 0<=N{x=N
goto h
}
g: *_i32(a,uint32(l4))=10
return 0
H:j=V
goto x
I:am=o-v
an=0
if v!=0{goto J
}
aQ=base.I32_div_s(am,int32(700))
P=aQ
K:y=ag+1
aR=base.I32_div_s(P,y)
Q=P+aR
if 456<=Q{goto L
}
S=Q
ar=an
M:aS=base.I32_div_s(S*36,S+38)
T=base.I32_div_s(o,y)
if H^2147483647<T{goto N
}
c=T+H
if base.B2i32(c<=1114111)&base.B2i32(c&-2048!=55296)==0{goto O
}
as=T*y
p=o-as
aT=base.B2i32(65535<uint32(c))
if 65535<uint32(c){goto P
}
U=1
Q:V=U+g
if l2==0{r=b
goto b
}
if l3<V{r=b
goto b
}
if p<=b{goto R
}
if p-b<=0{goto S
}
f=b
au=o-as-b+1
T:if f<g{goto U
}
if 0<=g{e=f
i=b
goto c
}
av=int32(*_u16(a,uint32(l2+f<<1)))
if av==0{e=f
i=b
goto c
}
aw=av
V:q=f+1
if aw&64512!=55296{z=q
goto i
}
if q==g{z=q
goto i
}
aV=int32(*_u16(a,uint32(l2+q<<1)))
if aV&64512==56320{goto W
}
ax=q
X:z=ax
i:ay=1
az=au-ay
if ay<az{f=z
au=az
goto T
}
e=z
i=b
c:if e<g{goto Y
}
if aT==0{goto Z
}
aa:aC=l2+e<<1
aW=int32(uint32(c)>>10)-10304
*_u16(a,uint32(aC))=uint16(aW)
aX=c&1023|56320
*_u16(a,uint32(aC+2))=uint16(aX)
r=i
b:aD=1
aE=L+aD
if aE<d{G=ar+aS
g=V
H=c
b=r
I=aE
v=p+aD
ag=y
goto D
}
goto H
ab: *_i32(a,uint32(l4))=12
return 0
h:aN=base.I32_div_s(J^2147483647,n)
if aN<x{goto ac
}
o=n*x+J
ai=w+(0-G)
if G+26<=w{goto ad
}
aj=ai
ae:if ai<=0{goto af
}
O=aj
ag:if x<O{goto I
}
ak=36-O
aO=base.I32_div_u_s(int32(2147483647),ak)
if aO<n{goto ah
}
al=L+1
if al<d{n=n*ak
w=w+36
J=o
K=K+2
L=al
goto E
}
goto ab
F:if!(uint32(h)<=57){N=h-65
goto G
}
if uint32(h)<48{goto g
}
x=h-22
goto h
ac: *_i32(a,uint32(l4))=12
return 0
ad:aj=26
goto ae
af:O=1
goto ag
ah: *_i32(a,uint32(l4))=12
return 0
J:aP=base.I32_div_s(am,int32(2))
P=aP
goto K
L:R=Q
ao=an
ai:ap=ao+36
aq=base.I32_div_u_s(R,int32(35))
if 15959<uint32(R){R=aq
ao=ap
goto ai
}
S=aq
ar=ap
goto M
N: *_i32(a,uint32(l4))=12
return 0
O: *_i32(a,uint32(l4))=12
return 0
P:U=2
goto Q
R:if 65535<uint32(c){goto aj
}
at=b+1
ak:e=p
i=at
goto c
aj:at=p
goto ak
S:e=b
i=b
goto c
U:aU=int32(*_u16(a,uint32(l2+f<<1)))
aw=aU
goto V
W:ax=f+2
goto X
Z: *_u16(a,uint32(l2+e<<1))=uint16(c)
r=i
goto b
Y:aA=1
W=l2+e<<(uint(aA)%32)
aB=(g-e)<<(uint(aA)%32)
if aB!=0{goto al
}
am:if 65535<uint32(c){goto aa
}
*_u16(a,uint32(W))=uint16(c)
r=i
goto b
al:base.MemoryCopy(m,W+U<<1,W,aB)
goto am
y:aG=0
*_u16(a,uint32(l2+j<<1))=uint16(aG)
if aF== -124{aI=aG
goto B
}
goto a
z:aH= -124
goto A
}
func Fn35931(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var u,az,aA,aB,b,v,aC,aD,aE,aF,U,E,k,aG,V,W int32
var aH,X,aI,F,l,aJ,aK,aL,Y,e,G,f,aM,H,Z,w int32
var I,aN,aO,aP,J,aa,aQ,aR,aS,ab,K,n,aT,ac,ad,aU int32
var ae,aV,L,h,aW,aX,x,o,y,aY,aZ,a0,a1,i,a2,af int32
var a3,ag,a4,a5,a6,a7,a8,a9,ba,ah,bb,bc,ai,bd,be,bf int32
var p,bg,N,aj,ak,bh,al,O,z,P,am,bi,bj,c,q,j int32
var d,bk,r,bl,an,bm,Q,R,ao,A,ap,aq,ar,S,T,B int32
var s,t,C,as,at,bn,bo,au,bp,bq,g,D,av,aw,br,ax int32
var bs,ay,bt,bu,bv int32
u=0
az=m.G0
aA=m.G4
if az-aA<65536{goto r
}
aB=m.G0
b=aB-128
m.G0=b
base.MemoryFill(m,b+52,int32(0),int32(76))
*_i32(a,uint32(b)+48)=l1
if l2!=0{goto s
}
aF= *_i32(a,uint32(l0))
U= *_i32(a,uint32(aF)+12)
E=0
if U==E{goto t
}
k=U
u:aG= *_i32(a,uint32(k))
V=Fn15634(m,b+48,aG)
a=m.M
if V!=0{goto v
}
aI= *_i32(a,uint32(k))
F=aI
f:l=F
w:if l==0{goto x
}
aJ=int32(*(*uint8)(unsafe.Add(a,_consts[184])))
if aJ&1!=0{goto y
}
z:aL= *_i32(a,uint32(l)+60)
if aL!=0{ay= -9
goto g
}
Y= *_i32(a,uint32(l))
e=l
G=Y
f=Y
h: *_i32(a,uint32(b)+48)=G
aM= *_i32(a,uint32(e)+4)
if aM==1{goto A
}
H=0
B:Z= *_i32(a,uint32(e)+64)
if Z!=0{goto C
}
D:aQ=Fn35912(m,l0,f)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto c
}
aS= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(aS)+12)
K=0
if ab==K{goto E
}
n=ab
F:aT= *_i32(a,uint32(n))
ac=Fn15634(m,b+48,aT)
a=m.M
if ac!=0{goto G
}
aV= *_i32(a,uint32(n))
L=aV
i:h=L
H:if H!=0{x=f
o=h
goto j
}
if h!=0{goto I
}
c=f
q=u
b:j= *_i32(a,uint32(l0))
d= *_i32(a,uint32(j)+20)
if d==0{goto J
}
if c<0{goto K
}
r= *_i32(a,uint32(j)+24)
bl= *_i32(a,uint32(r))
if c<bl{s=0
t=r
goto k
}
an=d-1
bm= *_i32(a,uint32(r+an<<2))
if c<=bm{goto L
}
B=d
M:if B<0{goto N
}
if uint32(d)<uint32(B){goto O
}
s=B
t=r
k:C=d<<2+4
if t==0{goto P
}
if C==0{goto Q
}
au=Fn38025(m,t,C)
a=m.M
if au!=0{g=au
goto d
}
bp=Fn36077(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(bp))=2
l:g=0
d:if g==0{goto m
}
*_i32(a,uint32(j)+24)=g
if s<d{goto R
}
n: *_i32(a,uint32(g+s<<2))=c
bs= *_i32(a,uint32(j)+20)
*_i32(a,uint32(j)+20)=bs+1
m:if q==0{goto c
}
S:m.G0=b+128
return
r:base.Wasm_trap_unreachable()
for{}
O:Fn37790(m,8690290,9125825,404,8469976)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
N:Fn37790(m,9435990,9125825,403,8469976)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
K:Fn37790(m,9436163,9125825,343,9006079)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l0)+4)=ay
goto S
c:ay=0
goto g
o:if l1==z{goto T
}
*_i32(a,uint32(O)+16)=1
U:if am!=0{c=z
q=P
goto b
}
Fn35970(m,l0,al,0,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=z
q=P
goto b
p:bh= *_i32(a,uint32(N)+48)
al=bh
O=N
z=aj
P=ak
am=0
goto o
V:c=l1
q=u
goto b
I:bg= *_i32(a,uint32(h)+4)
if bg==4{N=h
aj=f
ak=u
goto p
}
al=e
O=h
z=f
P=u
am=1
goto o
j:y=1
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY))
a0=Fn36101(m,aZ,y,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0== -1{goto W
}
i=Fn35964(m,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if i==0{goto X
}
af= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(af)+8)
ag=a3+1
*_i32(a,uint32(af)+8)=ag
*_i32(a,uint32(b)+8)=x
*_i32(a,uint32(b)+4)=80
*_i32(a,uint32(b))=ag
a4=Fn36067(m,i,8814112,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!= -1{goto Y
}
Z: *_i32(a,uint32(l0)+4)= -3
aa:Fn36070(m,i,1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
p=y
e:if o==0{c=x
q=p
goto b
}
N=o
aj=x
ak=p
goto p
x:aW=Fn35912(m,l0,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto c
}
if l4==0{goto V
}
x=l1
o=0
goto j
s:v= *_i32(a,uint32(l2))
aC=int32(*(*uint8)(unsafe.Add(a,_consts[184])))
if aC&1==0{goto ab
}
*_i32(a,uint32(b)+36)=v
*_i32(a,uint32(b)+32)=l1
Fn36001(m,1,9772356,b+32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l2))
e=l2
G=aE
f=v
goto h
ab:e=l2
G=v
f=v
goto h
a:return
t:l=0
goto w
v:W=base.B2i32(0<V)
aH=int32(*_u8(a,uint32(k+W)+12))
if aH!=0{F=E
goto f
}
X= *_i32(a,uint32(k+W<<2)+4)
if X!=0{k=X
goto u
}
F=E
goto f
y: *_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=l1
Fn36001(m,1,9772356,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto z
A:H=l4
goto B
C:w=Z
I=e- -64
ac:aN= *_i32(a,uint32(e)+20)
Fn35931(m,l0,aN,w,l3,H)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(I))
if aP==w{goto ad
}
J=I
ae:aa= *_i32(a,uint32(J))
if aa!=0{w=aa
I=J
goto ac
}
goto D
ad:J=w+68
goto ae
E:h=0
goto H
G:ad=base.B2i32(0<ac)
aU=int32(*_u8(a,uint32(n+ad)+12))
if aU!=0{L=K
goto i
}
ae= *_i32(a,uint32(n+ad<<2)+4)
if ae!=0{n=ae
goto F
}
L=K
goto i
W: *_i32(a,uint32(l0)+4)= -1
p=y
goto e
q:p=y
goto e
X: *_i32(a,uint32(l0)+4)= -10
goto q
af:if o!=0{goto ag
}
bc= *_i32(a,uint32(l0))
ai=bc
ah:bd= *_i32(a,uint32(ai))
be=Fn36071(m,bd,i,3)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{goto ai
}
*_i32(a,uint32(l0)+4)= -1
goto q
Y:a6=Fn35917(m,l0,l3,i)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto aa
}
a8=Fn36067(m,i,8390571,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!= -1{goto af
}
goto Z
ag:ah= *_i32(a,uint32(o)+48)
if ah!=0{ai=ah
goto ah
}
Fn37790(m,9260573,9125825,262,8745895)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ai:p=0
goto e
T:Fn35971(m,l0,O)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto U
J:bk= *_i32(a,uint32(j)+24)
s=0
t=bk
goto k
L:Q=an
R=0
aj:ao=2
A=base.I32_div_s(Q+R,ao)
ap= *_i32(a,uint32(r+A<<(uint(ao)%32)))
if c<ap{goto ak
}
if c<=ap{goto m
}
aq=A+1
ar=aq
S=Q
T=aq
al:if T<=S{Q=S
R=T
goto aj
}
B=ar
goto M
ak:ar=A
S=A-1
T=R
goto al
P:as=0
if C==as{g=as
goto d
}
at=Fn38022(m,C)
a=m.M
if at!=0{g=at
goto d
}
bn=Fn36077(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(bn))=2
goto l
Q:Fn38023(m,t)
a=m.M
goto l
R:D=d<<2+g-4
av=d
am:aw=4
br= *_i32(a,uint32(D))
*_i32(a,uint32(D+aw))=br
ax=av-1
if uint32(s)<uint32(ax){D=D-aw
av=ax
goto am
}
goto n
goto n
}
func Fn36217(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aw,bZ,ax,b0,ah,b1,ay,az,ai,v,b2,b3,b4,aA,b5,b6 int32
var b7,b8,b9,ca,cb,cc,aB,d,b,aC,aD,w,cd,g,i,ce int32
var aj,cf,x,aE,cg,y,k,z,aF,aG,ch,ak,aH,A,ci,h int32
var j,cj,al,ck,B,aI,cl,C,l,D,aJ,aK,cm,am,aL,aM int32
var aN,aO,cn,co,aP,cp,n,o,aQ,aR,aS,cq,cr,E,aT,aU int32
var cs,ct,F,aV,aW,G,H,aX,aY,aZ,cu,a0,cv,I,a1,a2 int32
var cw,a3,cx,J,cy,cz,e,p,q,a4,a5,a6,cA,cB,K,a7 int32
var a8,cC,cD,L,a9,ba,N,O,bb,bc,bd,cE,be,cF,P,bf int32
var bg,cG,bh,cH,Q,cI,cJ,c,cK,cL,cM,f,r,s,bi,bj int32
var bk,cN,cO,R,bl,bm,cP,cQ,S,bn,bo,T,U,bp,bq,br int32
var cR,bs,cS,V,bt,bu,cT,bv,cU,W,cV,cW,t,u,bw,bx int32
var by,cX,cY,X,bz,bA,cZ,c0,Y,bB,bC,Z,aa,bD,bE,bF int32
var c1,bG,c2,ab,bH,bI,c3,bJ,c4,ac,c5,c6,c7,bK,bL,an int32
var ao,bM,bN,ap,aq,bO,bP,c8,bQ,c9,ad,bR,da,bS,db,ae int32
var dc,dd,af,ar,as,bT,bU,bV,ag,at,au,bW,bX,bY int32
var de,av,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds int64
var dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI int64
aw= *_i32(a,uint32(l1)+8)
bZ= *_i32(a,uint32(l2)+4)
ax= *_i32(a,uint32(l1)+4)
if ax==0{goto N
}
ah=aw
O:b1= *_i32(a,uint32(l2)+12)
ay= *_i32(a,uint32(l1)+12)
if bZ!=0{goto P
}
az=ay
Q:ai=b1|az
*_i64(a,uint32(l1)+8)=base.I64_extend_i32_u(ah)|base.I64_extend_i32_u(ai)<<32
v= *_i32(a,uint32(l2)+36)
if ax!=0{goto m
}
if v<=0{goto m
}
b2= *_i32(a,uint32(l2)+24)
b3= *_i32(a,uint32(l2)+28)
b4= *_i32(a,uint32(l2)+4)
if b4!=0{goto R
}
aA=ai
S: *_i64(a,uint32(l2)+24)=base.I64_extend_i32_u(b2|ah)|base.I64_extend_i32_u(b3|aA)<<32
m:b5= *_i32(a,uint32(l2)+176)
if b5<=0{goto g
}
b6= *_i32(a,uint32(l1)+4)
if b6!=0{goto g
}
b7= *_i32(a,uint32(l2)+164)
if b7!=0{goto g
}
b8= *_i32(a,uint32(l2)+168)
b9= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l2)+168)=b8|b9
g:ca= *_i32(a,uint32(l1)+80)
cb= *_i32(a,uint32(l1)+32)
cc= *_i32(a,uint32(l2)+4)
if cc!=0{goto T
}
U:d=l2+16
b=l1- -64
if v<=0{goto n
}
if cb!=0{goto V
}
if ca==0{goto n
}
aH=l2+40
A=aH+v
ci= *_i32(a,uint32(l1)+84)
h=aH
j=ci
W:cj= *_i32(a,uint32(l0))
al=m.T0[cj].(func(*base.Module,int32)int32)(m,h)
a=m.M
ck=m.ExcPending
if ck!=0{goto o
}
if al+j<=24{goto X
}
aJ=h
aK=j
Y: *_i32(a,uint32(l1)+84)=aK
if aJ==A{goto Z
}
am=0
aa: *_i32(a,uint32(l1)+80)=am
aL=am
aM=76
aN=72
ab:aO=aN+l1
de=int64(*_u32(a,uint32(aO)))
cn= *_i32(a,uint32(l2)+28)
co= *_i32(a,uint32(l1+aM))
if aL!=0{goto ac
}
aP=0
ad: *_i64(a,uint32(aO))=de|base.I64_extend_i32_u(aP)<<32
cp=0
*_u8(a,uint32(d)+24)=uint8(cp)
av=0
*_i64(a,uint32(d)+16)=av
*_i64(a,uint32(d)+8)=av
*_i64(a,uint32(d))=av
n:n= *_i32(a,uint32(d)+20)
if n==0{goto a
}
o= *_i32(a,uint32(b)+20)
if o==0{goto h
}
if 2<o{G=o
H=n
goto p
}
if 2<n{G=o
H=n
goto p
}
aQ=4
aR=int32(*_u8(a,uint32(b)+24))
aS=base.I32_extend8_s(aR)
if aS<0{E=aQ
goto q
}
if aS==0{goto ae
}
af:cr=int32(*_i16(a,uint32(aR<<1)+uint32(_consts[185])))
E=cr
q:aT=int32(*_u8(a,uint32(d)+24))
aU=base.I32_extend8_s(aT)
if aU<0{F=aQ
goto r
}
if aU==0{goto ag
}
ah:ct=int32(*_i16(a,uint32(aT<<1)+uint32(_consts[185])))
F=ct
r:if 1<n{goto ai
}
aV=E
aj:if 1<o{goto ak
}
aW=F
al:G=aW
H=aV
p:if H<=0{goto a
}
if G<=0{goto h
}
aX=0
aY= *_i32(a,uint32(b)+4)
if aY== -1{I=aX
goto s
}
aZ=G<<1
cu= *_i32(a,uint32(b))
a0=aY-cu
if 99<uint32(a0){I=aZ
goto s
}
cv=int32(*_i16(a,uint32(a0<<1)+uint32(_consts[186])))
I=aZ*cv
s:a1= *_i32(a,uint32(d)+4)
if a1== -1{J=aX
goto t
}
a2=H<<1
cw= *_i32(a,uint32(d))
a3=a1-cw
if 99<uint32(a3){J=a2
goto t
}
cx=int32(*_i16(a,uint32(a3<<1)+uint32(_consts[186])))
J=a2*cx
t:if I<J{goto h
}
if J<I{goto a
}
cy= *_i32(a,uint32(d))
cz= *_i32(a,uint32(b))
if uint32(cz)<=uint32(cy){goto a
}
h:df= *_i64(a,uint32(d)+40)
*_i64(a,uint32(b)+40)=df
dg= *_i64(a,uint32(d)+32)
*_i64(a,uint32(b)+32)=dg
dh= *_i64(a,uint32(d)+24)
*_i64(a,uint32(b)+24)=dh
di= *_i64(a,uint32(d)+16)
*_i64(a,uint32(b)+16)=di
dj= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+8)=dj
dk= *_i64(a,uint32(d))
*_i64(a,uint32(b))=dk
a:e=l2- -64
p= *_i32(a,uint32(e)+20)
if p==0{goto b
}
q= *_i32(a,uint32(b)+20)
if q==0{goto i
}
if 2<q{N=q
O=p
goto u
}
if 2<p{N=q
O=p
goto u
}
a4=4
a5=int32(*_u8(a,uint32(b)+24))
a6=base.I32_extend8_s(a5)
if a6<0{K=a4
goto v
}
if a6==0{goto am
}
an:cB=int32(*_i16(a,uint32(a5<<1)+uint32(_consts[185])))
K=cB
v:a7=int32(*_u8(a,uint32(e)+24))
a8=base.I32_extend8_s(a7)
if a8<0{L=a4
goto w
}
if a8==0{goto ao
}
ap:cD=int32(*_i16(a,uint32(a7<<1)+uint32(_consts[185])))
L=cD
w:if 1<p{goto aq
}
a9=K
ar:if 1<q{goto as
}
ba=L
at:N=ba
O=a9
u:if O<=0{goto b
}
if N<=0{goto i
}
bb=0
bc= *_i32(a,uint32(b)+4)
if bc== -1{P=bb
goto x
}
bd=N<<1
cE= *_i32(a,uint32(b))
be=bc-cE
if 99<uint32(be){P=bd
goto x
}
cF=int32(*_i16(a,uint32(be<<1)+uint32(_consts[186])))
P=bd*cF
x:bf= *_i32(a,uint32(e)+4)
if bf== -1{Q=bb
goto y
}
bg=O<<1
cG= *_i32(a,uint32(e))
bh=bf-cG
if 99<uint32(bh){Q=bg
goto y
}
cH=int32(*_i16(a,uint32(bh<<1)+uint32(_consts[186])))
Q=bg*cH
y:if P<Q{goto i
}
if Q<P{goto b
}
cI= *_i32(a,uint32(e))
cJ= *_i32(a,uint32(b))
if uint32(cJ)<=uint32(cI){goto b
}
i:dl= *_i64(a,uint32(e)+40)
*_i64(a,uint32(b)+40)=dl
dm= *_i64(a,uint32(e)+32)
*_i64(a,uint32(b)+32)=dm
dn= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+24)=dn
do= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+16)=do
dp= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=dp
dq= *_i64(a,uint32(e))
*_i64(a,uint32(b))=dq
b:c=l1+112
cK= *_i32(a,uint32(l1)+132)
if 0<cK{goto au
}
c7= *_i32(a,uint32(l2)+132)
if c7<=0{goto c
}
dD= *_i64(a,uint32(l2)+152)
*_i64(a,uint32(c)+40)=dD
dE= *_i64(a,uint32(l2)+144)
*_i64(a,uint32(c)+32)=dE
dF= *_i64(a,uint32(l2)+136)
*_i64(a,uint32(c)+24)=dF
dG= *_i64(a,uint32(l2)+128)
*_i64(a,uint32(c)+16)=dG
dH= *_i64(a,uint32(l2)+120)
*_i64(a,uint32(c)+8)=dH
dI= *_i64(a,uint32(l2)+112)
*_i64(a,uint32(c))=dI
c:bK= *_i32(a,uint32(l2)+176)
if bK==0{goto d
}
bL=160
an=l1+bL
ao=l2+bL
bM= *_i32(a,uint32(l1)+176)
if bM==0{goto j
}
bN=32768
ap=base.I32_div_s(bN,bM)
aq=base.I32_div_s(bN,bK)
if aq<=0{goto d
}
if ap<=0{goto j
}
bO=0
bP= *_i32(a,uint32(l1)+164)
if bP== -1{ad=bO
goto z
}
c8= *_i32(a,uint32(an))
bQ=bP-c8
if 99<uint32(bQ){ad=ap
goto z
}
c9=int32(*_i16(a,uint32(bQ<<1)+uint32(_consts[186])))
ad=ap*c9
z:bR= *_i32(a,uint32(l2)+164)
if bR== -1{ae=bO
goto A
}
da= *_i32(a,uint32(ao))
bS=bR-da
if 99<uint32(bS){goto av
}
db=int32(*_i16(a,uint32(bS<<1)+uint32(_consts[186])))
ae=aq*db
A:if ad<ae{goto j
}
if ae<ad{goto d
}
dc= *_i32(a,uint32(ao))
dd= *_i32(a,uint32(an))
if uint32(dd)<=uint32(dc){goto d
}
j:base.MemoryCopy(m,an,ao,int32(276))
d:af= -1
ar= *_i32(a,uint32(l2))
as= *_i32(a,uint32(l1))
if ar==af{goto aw
}
bT=ar+as
ax:if as== -1{goto ay
}
bU=bT
az:if uint32(ar^-1)<uint32(as){goto aA
}
bV=bU
aB: *_i32(a,uint32(l1))=bV
ag= -1
at= *_i32(a,uint32(l2)+4)
au= *_i32(a,uint32(l1)+4)
if at==ag{goto aC
}
bW=at+au
aD:if au== -1{goto aE
}
bX=bW
aF:if uint32(at^-1)<uint32(au){goto aG
}
bY=bX
aH: *_i32(a,uint32(l1)+4)=bY
return
N:b0= *_i32(a,uint32(l2)+8)
ah=b0|aw
goto O
P:az=ay&2
goto Q
R:aA=ai&2
goto S
T:aB=0
*_i32(a,uint32(l1)+32)=aB
*_i32(a,uint32(l1)+80)=aB
goto U
V:aC=40
aD=l2+aC
w=aD+v
cd= *_i32(a,uint32(l1)+36)
g=aD
i=cd
aI:ce= *_i32(a,uint32(l0))
aj=m.T0[ce].(func(*base.Module,int32)int32)(m,g)
a=m.M
cf=m.ExcPending
if cf!=0{goto o
}
if aj+i<=24{goto aJ
}
aF=g
aG=i
aK: *_i32(a,uint32(l1)+36)=aG
if aF==w{goto aL
}
ak=0
aM: *_i32(a,uint32(l1)+32)=ak
aL=ak
aM=28
aN=24
goto ab
o:return
aJ:if aj<=0{k=g
z=i
goto B
}
if uint32(w)<=uint32(g){k=g
z=i
goto B
}
x=0
aN:aE=x+g
cg=int32(*_u8(a,uint32(aE)))
*_u8(a,uint32(x+(i+(l1+aC))))=uint8(cg)
y=x+1
if aj<=y{goto aO
}
if uint32(aE+1)<uint32(w){x=y
goto aN
}
aO:k=y+g
z=y+i
B:if uint32(k)<uint32(w){g=k
i=z
goto aI
}
aF=k
aG=z
goto aK
aL:ch= *_i32(a,uint32(l2)+32)
ak=ch
goto aM
X:if al<=0{l=h
D=j
goto C
}
if uint32(A)<=uint32(h){l=h
D=j
goto C
}
B=0
aP:aI=B+h
cl=int32(*_u8(a,uint32(aI)))
*_u8(a,uint32(B+(j+(l1+88))))=uint8(cl)
C=B+1
if al<=C{goto aQ
}
if uint32(aI+1)<uint32(A){B=C
goto aP
}
aQ:l=C+h
D=C+j
C:if uint32(l)<uint32(A){h=l
j=D
goto W
}
aJ=l
aK=D
goto Y
Z:cm= *_i32(a,uint32(l2)+32)
am=cm
goto aa
ac:aP=cn|co&2
goto ad
ae:cq= *_i32(a,uint32(l0)+12)
if 1<cq{E=20
goto q
}
goto af
ag:cs= *_i32(a,uint32(l0)+12)
if 1<cs{F=20
goto r
}
goto ah
ai:aV=E+5
goto aj
ak:aW=F+5
goto al
am:cA= *_i32(a,uint32(l0)+12)
if 1<cA{K=20
goto v
}
goto an
ao:cC= *_i32(a,uint32(l0)+12)
if 1<cC{L=20
goto w
}
goto ap
aq:a9=K+5
goto ar
as:ba=L+5
goto at
au:cL= *_i32(a,uint32(l2)+4)
if cL==0{goto c
}
cM= *_i32(a,uint32(l1)+116)
if cM==0{goto aR
}
t= *_i32(a,uint32(c)+20)
if t==0{goto e
}
u= *_i32(a,uint32(b)+20)
if u==0{goto k
}
if 2<u{Z=u
aa=t
goto D
}
if 2<t{Z=u
aa=t
goto D
}
bw=4
bx=int32(*_u8(a,uint32(b)+24))
by=base.I32_extend8_s(bx)
if by<0{X=bw
goto E
}
if by==0{goto aS
}
aT:cY=int32(*_i16(a,uint32(bx<<1)+uint32(_consts[185])))
X=cY
E:bz=int32(*_u8(a,uint32(c)+24))
bA=base.I32_extend8_s(bz)
if bA<0{Y=bw
goto F
}
if bA==0{goto aU
}
aV:c0=int32(*_i16(a,uint32(bz<<1)+uint32(_consts[185])))
Y=c0
F:if 1<t{goto aW
}
bB=X
aX:if 1<u{goto aY
}
bC=Y
aZ:Z=bC
aa=bB
D:if aa<=0{goto e
}
if Z<=0{goto k
}
bD=0
bE= *_i32(a,uint32(b)+4)
if bE== -1{ab=bD
goto G
}
bF=Z<<1
c1= *_i32(a,uint32(b))
bG=bE-c1
if 99<uint32(bG){ab=bF
goto G
}
c2=int32(*_i16(a,uint32(bG<<1)+uint32(_consts[186])))
ab=bF*c2
G:bH= *_i32(a,uint32(c)+4)
if bH== -1{ac=bD
goto H
}
bI=aa<<1
c3= *_i32(a,uint32(c))
bJ=bH-c3
if 99<uint32(bJ){ac=bI
goto H
}
c4=int32(*_i16(a,uint32(bJ<<1)+uint32(_consts[186])))
ac=bI*c4
H:if ab<ac{goto k
}
if ac<ab{goto e
}
c5= *_i32(a,uint32(c))
c6= *_i32(a,uint32(b))
if uint32(c6)<=uint32(c5){goto e
}
k:dx= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+40)=dx
dy= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+32)=dy
dz= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=dz
dA= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=dA
dB= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=dB
dC= *_i64(a,uint32(c))
*_i64(a,uint32(b))=dC
e:goto c
aR:f=l1+16
r= *_i32(a,uint32(c)+20)
if r==0{goto f
}
s= *_i32(a,uint32(f)+20)
if s==0{goto l
}
if 2<s{T=s
U=r
goto I
}
if 2<r{T=s
U=r
goto I
}
bi=4
bj=int32(*_u8(a,uint32(f)+24))
bk=base.I32_extend8_s(bj)
if bk<0{R=bi
goto J
}
if bk==0{goto a0
}
a1:cO=int32(*_i16(a,uint32(bj<<1)+uint32(_consts[185])))
R=cO
J:bl=int32(*_u8(a,uint32(c)+24))
bm=base.I32_extend8_s(bl)
if bm<0{S=bi
goto K
}
if bm==0{goto a2
}
a3:cQ=int32(*_i16(a,uint32(bl<<1)+uint32(_consts[185])))
S=cQ
K:if 1<r{goto a4
}
bn=R
a5:if 1<s{goto a6
}
bo=S
a7:T=bo
U=bn
I:if U<=0{goto f
}
if T<=0{goto l
}
bp=0
bq= *_i32(a,uint32(f)+4)
if bq== -1{V=bp
goto L
}
br=T<<1
cR= *_i32(a,uint32(f))
bs=bq-cR
if 99<uint32(bs){V=br
goto L
}
cS=int32(*_i16(a,uint32(bs<<1)+uint32(_consts[186])))
V=br*cS
L:bt= *_i32(a,uint32(c)+4)
if bt== -1{W=bp
goto M
}
bu=U<<1
cT= *_i32(a,uint32(c))
bv=bt-cT
if 99<uint32(bv){W=bu
goto M
}
cU=int32(*_i16(a,uint32(bv<<1)+uint32(_consts[186])))
W=bu*cU
M:if V<W{goto l
}
if W<V{goto f
}
cV= *_i32(a,uint32(c))
cW= *_i32(a,uint32(f))
if uint32(cW)<=uint32(cV){goto f
}
l:dr= *_i64(a,uint32(c)+40)
*_i64(a,uint32(f)+40)=dr
ds= *_i64(a,uint32(c)+32)
*_i64(a,uint32(f)+32)=ds
dt= *_i64(a,uint32(c)+24)
*_i64(a,uint32(f)+24)=dt
du= *_i64(a,uint32(c)+16)
*_i64(a,uint32(f)+16)=du
dv= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f)+8)=dv
dw= *_i64(a,uint32(c))
*_i64(a,uint32(f))=dw
f:goto c
a0:cN= *_i32(a,uint32(l0)+12)
if 1<cN{R=20
goto J
}
goto a1
a2:cP= *_i32(a,uint32(l0)+12)
if 1<cP{S=20
goto K
}
goto a3
a4:bn=R+5
goto a5
a6:bo=S+5
goto a7
aS:cX= *_i32(a,uint32(l0)+12)
if 1<cX{X=20
goto E
}
goto aT
aU:cZ= *_i32(a,uint32(l0)+12)
if 1<cZ{Y=20
goto F
}
goto aV
aW:bB=X+5
goto aX
aY:bC=Y+5
goto aZ
av:ae=aq
goto A
aw:bT=af
goto ax
ay:bU=af
goto az
aA:bV=af
goto aB
aC:bW=ag
goto aD
aE:bX=ag
goto aF
aG:bY=ag
goto aH
}
func Fn36443(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var b,n,V,W,o,e,i,g,X,Y,Z,aa,p,q,r,ab int64
var ac,ad,ae,af,ag,ah,ai,s,t,aj,ak,u,al,am,v,an int32
var ao,w,ap,aq,x,ar,as,at,au,av,y,j,aw,ax,ay,z int32
var az,aA,aB,A,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,B,a1,a2 int32
var C,a3,a4,D,a5,a6,a7,a8,a9,ba,E,bb,F,bc,bd,G int32
var be,bf,bg,bh,f,bi,H,c,bj,I,J,K,L,h,N,O int32
var P,d,Q,k,R,l,S,T,bk,bl,U,bm,bn,bo,bp,bq int32
var br,bs,bt int32
_,_,_,_=ai,aO,aQ,bi
b=l2
if l0==0{goto e
}
switch l1{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
case 8:goto n
case 9:goto o
case 10:goto p
case 11:goto q
case 12:goto r
case 13:goto s
case 14:goto t
case 15:goto u
case 16:goto v
case 17:goto w
case 18:goto x
case 19:goto y
case 20:goto z
case 21:goto A
case 22:goto B
case 23:goto C
case 24:goto D
case 25:goto E
case 26:goto F
case 27:goto G
case 28:goto H
case 29:goto I
case 30:goto J
case 31:goto K
case 32:goto L
case 33:goto M
case 34:goto N
case 35:goto O
case 36:goto P
case 37:goto Q
default:}
br=Fn36456(m,l0,38,9372197,9551976,51)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
return br
e:return 38
b:Fn36531(m,l0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
return 0
N:bp=Fn36456(m,l0,38,9368176,9552028,78)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
return bp
K:bn=Fn36456(m,l0,45,9406493,9447369,71)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
return bn
J:bh=m.G0
f=bh-16
m.G0=f
*_i64(a,uint32(f)+8)=0
n=1000000000
bi=Fn37745(m,0,n,f+8)
a=m.M
V= *_i64(a,uint32(f)+8)
W=base.I64_div_u_s(V,n)
m.G0=f+16
H=base.I32_wrap_i64(W)
c= *(*int32)(unsafe.Add(a,_consts[187]))
if c==0{goto R
}
I=3
if c==7{goto S
}
J=1
T:if c==31{goto U
}
K=J
V: *(*int32)(unsafe.Add(a,_consts[188]))=K
L=0
*(*int32)(unsafe.Add(a,_consts[189]))=L
h= *(*int32)(unsafe.Add(a,_consts[190]))
if c<=L{goto c
}
N=c&3
o=base.I64_extend_i32_u(H)
O=0
if 4<=uint32(c){goto W
}
R=O
p=o
X:l=h+R<<2
q=p
S=N
Y:r=q*6364136223846793005+1
ab=int64(uint64(r)>>32)
*_u32(a,uint32(l))=uint32(ab)
T=S-1
if T!=0{l=l+4
q=r
S=T
goto Y
}
c:bk= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bk|1
Z:bl=int32(*_u16(a,uint32(l0)+1))
if b==0{goto aa
}
U=64
ab:bm=bl&65471|U
*_u16(a,uint32(l0)+1)=uint16(bm)
return 0
H:bf=int32(*_u16(a,uint32(l0)+1))
bg=bf&65534|base.B2i32(b!=0)
*_u16(a,uint32(l0)+1)=uint16(bg)
return 0
F:F=int32(*_u16(a,uint32(l0)+1))
if b!=0{goto d
}
if F&1024==0{goto d
}
bc=Fn36456(m,l0,38,9406986,9478750,90)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
return bc
E:ba=int32(*_u16(a,uint32(l0)+1))
if b==0{goto ac
}
E=8
ad:bb=ba&65527|E
*_u16(a,uint32(l0)+1)=uint16(bb)
return 0
q:a8=Fn36456(m,l0,45,9408058,9477650,40)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
return a8
M: *_u32(a,uint32(l0)+76)=uint32(b)
goto b
k: *_u32(a,uint32(l0)+100)=uint32(b)
goto b
j: *_u32(a,uint32(l0)+96)=uint32(b)
goto b
P: *_u32(a,uint32(l0)+92)=uint32(b)
return 0
u: *_u32(a,uint32(l0)+88)=uint32(b)
return 0
t: *_u32(a,uint32(l0)+84)=uint32(b)
return 0
n: *_u32(a,uint32(l0)+80)=uint32(b)
return 0
r:a4=int32(*_u16(a,uint32(l0)+1))
if b==0{goto ae
}
D=512
af:a5=a4&65023|D
*_u16(a,uint32(l0)+1)=uint16(a5)
a6=Fn36481(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
return a6
s:B=int32(*_u16(a,uint32(l0)+1))
if B&2!=0{goto ag
}
if b==0{goto ah
}
C=2048
ai:a3=B&63485|C
*_u16(a,uint32(l0)+1)=uint16(a3)
return 0
l:aZ=Fn36456(m,l0,45,9406125,9477596,53)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
return aZ
w:aX=Fn36446(m,l0,base.I32_wrap_i64(b))
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
return aX
h:aV=Fn36445(m,l0,base.I32_wrap_i64(b))
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
return aV
v:if b==0{goto aj
}
aO=Fn36445(m,l0,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn36446(m,l0,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l0)+4)=5
aS=1
*_u8(a,uint32(l0)+456)=uint8(aS)
aT=Fn36481(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
return aT
i:if b!=0{goto ak
}
*_i32(a,uint32(l0)+4)=0
aJ=Fn36481(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
return aJ
o:aE=Fn36444(m,l0,base.I32_wrap_i64(b))
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return aE
L:aB=int32(*_u16(a,uint32(l0)+1))
if b==0{goto al
}
A=4096
am:aC=aB&61439|A
*_u16(a,uint32(l0)+1)=uint16(aC)
Fn36531(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return 0
g:ay=int32(*_u16(a,uint32(l0)+1))
if b==0{goto an
}
z=256
ao:az=ay&65279|z
*_u16(a,uint32(l0)+1)=uint16(az)
Fn36531(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return 0
G:Fn36531(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u16(a,uint32(l0)+1))
av=base.B2i32(b==0)
if b==0{goto ap
}
y=1024
aq:j=au&-1025|y
*_u16(a,uint32(l0)+1)=uint16(j)
if av==0{goto ar
}
ax=j|32
*_u16(a,uint32(l0)+1)=uint16(ax)
return 0
p:w=int32(*_u16(a,uint32(l0)+1))
if w&1024!=0{goto as
}
if b==0{goto at
}
x=4
au:ar=w&64507|x
*_u16(a,uint32(l0)+1)=uint16(ar)
Fn36531(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
return 0
f:am=int32(*_u16(a,uint32(l0)+1))
if b==0{goto av
}
v=16
aw:an=am&65519|v
*_u16(a,uint32(l0)+1)=uint16(an)
Fn36531(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return 0
m:ak=int32(*_u16(a,uint32(l0)+1))
if b==0{goto ax
}
u=128
ay:al=ak&65407|u
*_u16(a,uint32(l0)+1)=uint16(al)
return 0
x:Fn36531(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u16(a,uint32(l0)+1))
ai=base.B2i32(b==0)
if b==0{goto az
}
s= -2051
aA:if b==0{goto aB
}
t=2
aC:aj=ah&s|t
*_u16(a,uint32(l0)+1)=uint16(aj)
return 0
Q: *_u32(a,uint32(l0)+60)=uint32(b)
return 0
A:if b==0{goto aD
}
*_u32(a,uint32(l0)+56)=uint32(b)
return 0
O:ac=int32(*_u16(a,uint32(l0)+1))
ad=ac&65534|base.B2i32(b!=0)
*_u16(a,uint32(l0)+1)=uint16(ad)
return 0
z: *_u32(a,uint32(l0)+52)=uint32(b)
return 0
y: *_u32(a,uint32(l0)+48)=uint32(b)
return 0
D: *_u32(a,uint32(l0)+72)=uint32(b)
return 0
C: *_u32(a,uint32(l0)+68)=uint32(b)
return 0
B: *_u32(a,uint32(l0)+64)=uint32(b)
return 0
I: *_u32(a,uint32(l0)+120)=uint32(b)
return 0
aD:ae=Fn36456(m,l0,38,9371765,9456686,75)
a=m.M
af=m.ExcPending
if af==0{return ae
}
a:return 0
az:s= -3
goto aA
aB:t=0
goto aC
ax:u=0
goto ay
av:v=0
goto aw
as:ap=Fn36456(m,l0,38,9364285,9478656,93)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return ap
at:x=0
goto au
ap:y=0
goto aq
ar:aw=j&65499
*_u16(a,uint32(l0)+1)=uint16(aw)
return 0
an:z=0
goto ao
al:A=0
goto am
ak: *_i32(a,uint32(l0)+4)=2
aG=0
*_u8(a,uint32(l0)+456)=uint8(aG)
aH=Fn36481(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
return aH
aj: *_i32(a,uint32(l0)+4)=2
aL=0
*_u8(a,uint32(l0)+456)=uint8(aL)
aM=Fn36481(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
return aM
ag:a1=Fn36456(m,l0,38,9367662,9478841,70)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
return a1
ah:C=0
goto ai
ae:D=0
goto af
ac:E=0
goto ad
d:if b==0{goto aE
}
G=0
aF:be=F&65503|G
*_u16(a,uint32(l0)+1)=uint16(be)
return 0
aE:G=32
goto aF
R:bj= *(*int32)(unsafe.Add(a,_consts[190]))
*_i32(a,uint32(bj))=H
goto Z
S:J=I
goto T
U:K=I
goto V
W:P=O
d=h
e=o
aG:i=e*-338549647893938671-3767834731638794740
g=32
X=int64(uint64(i)>>(uint(g)%64))
*_u32(a,uint32(d+12))=uint32(X)
Y=int64(uint64(e*793875393913628917-4561710125552423657)>>(uint(g)%64))
*_u32(a,uint32(d+8))=uint32(Y)
Q=4
Z=int64(uint64(e*7520897724310334953+6364136223846793006)>>(uint(g)%64))
*_u32(a,uint32(d+Q))=uint32(Z)
aa=int64(uint64(e*6364136223846793005+1)>>(uint(g)%64))
*_u32(a,uint32(d))=uint32(aa)
k=P+Q
if c&2147483644!=k{P=k
d=d+16
e=i
goto aG
}
if N==0{goto c
}
R=k
p=i
goto X
aa:U=0
goto ab
}
func Fn36648(m*base.Module,l0 int32)int32{a:=m.M
var V,W,X,h,Y,k,t,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var u,ai,aj,ak,v,al,am,an,ao,ap,l,d,i,aq,ar,as int32
var at,w,au,av,aw,ax,ay,az,aA,x,aB,aC,aD,y,aE,aF int32
var e,aG,aH,c,z,aI,A,B,aJ,aK,aL,aM,C,aN,n,aO int32
var aP,D,aQ,aR,aS,E,aT,F,aU,o,aV,aW,G,aX,aY,aZ int32
var H,a0,I,a1,p,a2,a3,J,a4,a5,a6,K,a7,L,a8,a9 int32
var ba,bb,N,bc,bd,be,O,bf,bg,q,b,bh,P,bi,f,Q int32
var R,j,S,bj,r,bk,T,bl,bm,bn,bo,bp,bq,br,s,U int32
var bs,g int32
V=m.G0
W=m.G4
if V-W<65536{goto k
}
X=m.G0
h=X-16
m.G0=h
if l0==0{goto b
}
Fn36719(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h:k= *_i32(a,uint32(l0)+260)
if k!=1{goto l
}
m:t=Fn36714(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if 0<t{goto n
}
if t!=0{goto f
}
ac=Fn36715(m,1,0,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto f
}
ae=Fn36711(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if 0<=ae{goto o
}
f:ag= *_i32(a,uint32(l0)+840)
Fn36628(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
u=0
*_u8(a,uint32(l0)+844)=uint8(u)
*_i32(a,uint32(l0)+840)=u
ai= *_i32(a,uint32(l0)+848)
Fn36628(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=1
*_u8(a,uint32(l0)+844)=uint8(ak)
v=0
*_i32(a,uint32(l0)+848)=v
*_i32(a,uint32(l0)+260)=v
al=Fn36634(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
g=al
e:m.G0=h+16
return g
k:base.Wasm_trap_unreachable()
for{}
b:g=0
goto e
a:return 0
p:Fn36643(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
c:bh= *_i32(a,uint32(b)+120)
if bh<=0{g=b
goto e
}
P=0
bi=m.G0
f=bi-16
m.G0=f
if b==P{goto i
}
Q= *_i32(a,uint32(b)+120)
if Q<=0{goto i
}
R=P
j=16
S=Q
q:bj= *_i32(a,uint32(b)+116)
r=bj+j
bk=int32(*_u8(a,uint32(r)))
if bk==0{goto r
}
s=S
s:U=R+1
if U<s{R=U
j=j+20
S=s
goto q
}
i:m.G0=f+16
g=b
goto e
t: *_i32(a,uint32(l0)+260)=1
b=e
goto c
j:if q!=0{b=q
goto c
}
goto b
d:bf=Fn36634(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
q=bf
goto j
u: *_i32(a,uint32(h))=k
Fn36713(m,l0,9104734,h)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l0)+840)
Fn36628(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
N=0
*_u8(a,uint32(l0)+844)=uint8(N)
*_i32(a,uint32(l0)+840)=N
bc= *_i32(a,uint32(l0)+848)
Fn36628(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=1
*_u8(a,uint32(l0)+844)=uint8(be)
O=0
*_i32(a,uint32(l0)+848)=O
*_i32(a,uint32(l0)+260)=O
goto d
v:p= *_i32(a,uint32(l0)+840)
a2= *_i32(a,uint32(l0)+256)
if a2!=0{goto w
}
if p!=0{goto x
}
y:L=Fn36625(m,l0,8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if L!=0{b=L
goto c
}
goto b
z:o= *_i32(a,uint32(l0)+840)
aV= *_i32(a,uint32(l0)+256)
if aV!=0{goto A
}
if o!=0{goto B
}
C:I=Fn36625(m,l0,3)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if I!=0{b=I
goto c
}
goto b
D:n= *_i32(a,uint32(l0)+840)
aO= *_i32(a,uint32(l0)+256)
if aO!=0{goto E
}
if n!=0{goto F
}
G:F=Fn36625(m,l0,4)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if F!=0{b=F
goto c
}
goto b
H:C=Fn36634(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+260)=1
if C!=0{b=C
goto c
}
goto b
I:e=Fn36634(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0)+840)
if aH!=0{q=e
goto j
}
c= *_i32(a,uint32(l0)+320)
if c==0{goto g
}
z= *_i32(a,uint32(c))
if z==0{goto g
}
aI= *_i32(a,uint32(e)+28)
if base.B2i32(aI==10)|base.B2i32(z!=4)==0{goto g
}
A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+320)=A
if A==0{goto J
}
K: *_i32(a,uint32(c)+8)=0
B= *_i32(a,uint32(c)+4)
if B!=0{goto L
}
M:aJ= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(c)+8)=aJ
*_i32(a,uint32(l0)+328)=c
g:aK= *_i32(a,uint32(l0)+276)
if aK==0{goto t
}
*_i32(a,uint32(l0)+260)=7
aL= *_i32(a,uint32(e)+28)
if aL!=10{b=e
goto c
}
Fn36643(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b=e
goto c
N:l= *_i32(a,uint32(l0)+640)
if l!=0{goto O
}
Fn36713(m,l0,9059708,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
P:az= *_i32(a,uint32(l0)+840)
Fn36628(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
x=0
*_u8(a,uint32(l0)+844)=uint8(x)
*_i32(a,uint32(l0)+840)=x
aB= *_i32(a,uint32(l0)+848)
Fn36628(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=1
*_u8(a,uint32(l0)+844)=uint8(aD)
y=0
*_i32(a,uint32(l0)+848)=y
*_i32(a,uint32(l0)+260)=y
aE=Fn36634(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=aE
goto e
l:switch k{case 0:goto b
default:goto u
case 2:goto I
case 3:goto H
case 4:goto D
case 5:goto z
case 6:goto v
case 7:goto p
}
o:Fn36719(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=int32(*_u8(a,uint32(l0)+638))
if ao!=1{goto h
}
ap= *_i32(a,uint32(l0)+260)
if ap!=1{goto h
}
goto N
n:aa=Fn36715(m,0,1,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto m
}
goto f
O:d=l0+884
i=Fn37997(m,l)
a=m.M
aq=Fn36743(m,d,i)
a=m.M
if aq!=0{goto Q
}
R:aw= *_i32(a,uint32(l0)+640)
ax=0
*_u8(a,uint32(aw))=uint8(ax)
goto P
Q:if i!=0{goto S
}
T:at= *_i32(a,uint32(d)+4)
w=at+i
*_i32(a,uint32(d)+4)=w
au= *_i32(a,uint32(d))
av=0
*_u8(a,uint32(au+w))=uint8(av)
goto R
S:ar= *_i32(a,uint32(d))
as= *_i32(a,uint32(d)+4)
base.MemoryCopy(m,ar+as,l,i)
goto T
J: *_i32(a,uint32(l0)+324)=0
goto K
L:Fn38023(m,B)
a=m.M
*_i32(a,uint32(c)+4)=0
goto M
E:Fn36628(m,n)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
D=0
*_u8(a,uint32(l0)+844)=uint8(D)
*_i32(a,uint32(l0)+840)=D
aQ= *_i32(a,uint32(l0)+848)
Fn36628(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=1
*_u8(a,uint32(l0)+844)=uint8(aS)
E=0
*_i32(a,uint32(l0)+848)=E
*_i32(a,uint32(l0)+260)=E
goto d
F:aT= *_i32(a,uint32(n)+28)
if aT==4{goto d
}
goto G
A:Fn36628(m,o)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
G=0
*_u8(a,uint32(l0)+844)=uint8(G)
*_i32(a,uint32(l0)+840)=G
aX= *_i32(a,uint32(l0)+848)
Fn36628(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=1
*_u8(a,uint32(l0)+844)=uint8(aZ)
H=0
*_i32(a,uint32(l0)+848)=H
*_i32(a,uint32(l0)+260)=H
goto d
B:a0= *_i32(a,uint32(o)+28)
if a0==3{goto d
}
goto C
w:Fn36628(m,p)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
J=0
*_u8(a,uint32(l0)+844)=uint8(J)
*_i32(a,uint32(l0)+840)=J
a4= *_i32(a,uint32(l0)+848)
Fn36628(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=1
*_u8(a,uint32(l0)+844)=uint8(a6)
K=0
*_i32(a,uint32(l0)+848)=K
*_i32(a,uint32(l0)+260)=K
goto d
x:a7= *_i32(a,uint32(p)+28)
if a7==8{goto d
}
goto y
r: *_i32(a,uint32(f)+12)=b
*_i32(a,uint32(f)+8)=l0
T=8
bl= *_i32(a,uint32(r-T))
bm= *_i32(a,uint32(r-16))
bn=m.T0[bm].(func(*base.Module,int32,int32,int32)int32)(m,3,f+T,bl)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!=0{goto U
}
V:br= *_i32(a,uint32(b)+120)
s=br
goto s
U:bp= *_i32(a,uint32(b)+116)
bq=1
*_u8(a,uint32(bp+j))=uint8(bq)
goto V
}
func Fn37222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var A,aS,l,Z,aT,aU,aV,aW,aX,aY,b,aZ,aa,ab,a0,ac int32
var ad,a1,a2,o,a3,a4,ae,a5,af,a6,a7,ag,a8,q,a9,ba int32
var ah,s,ai,bb,bc,aj,g,bd,ak,al,h,be,e,am,an,B int32
var ao,C,D,ap,bf,aq,t,E,ar,F,G,as,bg,at,u,H int32
var bh,p,I,au,J,K,av,bi,aw,v,bj,ax,c,ay,i,bk int32
var f,az,aA,L,aB,N,O,aC,bl,aD,w,P,aE,Q,R,aF int32
var bm,aG,x,S,bn,r,T,aH,U,V,aI,bo,aJ,y,bp,W int32
var aK,aL,aM,aN,j,k,bq,d,aO,aP,aQ,X,br,n,bs,aR int32
var Y,z,bt,bu,bv,bw,bx,by,bz,bA,bB int32
var bC,bD,bE int64
_=bb
A=0
aS=m.G0
l=aS-80
m.G0=l
if l3==A{goto r
}
if l0==0{goto e
}
if l1==0{goto e
}
if l2==0{goto e
}
aU= *_i32(a,uint32(l0)+60)
aV= *_i32(a,uint32(l0)+56)
bC= *_i64(a,uint32(l3)+84)
*_i64(a,uint32(l0)+56)=bC
aW= *_i32(a,uint32(l0)+76)
aX= *_i32(a,uint32(l0)+68)
aY= *_i32(a,uint32(l0)+72)
b= *_i32(a,uint32(l0)+88)
aZ= *_i32(a,uint32(b))
aa= *_i32(a,uint32(b)+72)
ab= *_i32(a,uint32(b)+68)
a0= *_i32(a,uint32(l3)+100)
if a0!=0{goto s
}
q=Fn16156(m,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if q==0{goto d
}
ba= *_i32(a,uint32(l1)+4)
if ba==18{g=q
goto f
}
ah= *_i32(a,uint32(l1)+12)
if ah==0{g=q
goto f
}
s=ah
t:ai= *_i32(a,uint32(s)+4)
if 13<uint32(ai){goto m
}
if int32(1)<<(uint(ai)%32)&9118==0{goto m
}
bb=Fn16161(m,q,s)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
m:aj= *_i32(a,uint32(s)+24)
if aj!=0{s=aj
goto t
}
g=q
f:bd= *_i32(a,uint32(g))
if bd==0{goto n
}
*_i32(a,uint32(l0)+76)=g
ak= *_i32(a,uint32(l2)+12)
if ak==0{goto u
}
al=ak
h=A
v:be= *_i32(a,uint32(l0)+92)
if be==2{d=h
goto c
}
e=al
w:am= *_i32(a,uint32(e)+4)
if am!=3{goto x
}
aM= *_i32(a,uint32(e)+24)
if aM!=0{e=aM
goto w
}
d=h
c:aO= *_i32(a,uint32(g))
*_i32(a,uint32(b)+68)=aO
if 0<aO{goto y
}
z:if d==0{goto n
}
Fn37144(m,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
n:Fn16157(m,g)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
d: *_i32(a,uint32(b)+72)=aa
*_i32(a,uint32(b)+68)=ab
*_i32(a,uint32(b))=aZ
*_i32(a,uint32(l0)+76)=aW
*_i32(a,uint32(l0)+68)=aX
*_i32(a,uint32(l0)+72)=aY
*_i32(a,uint32(l0)+60)=aU
*_i32(a,uint32(l0)+56)=aV
e:m.G0=l+80
return
r:Z=0
Fn37099(m,l0,Z,l2,9767702,Z)
a=m.M
aT=m.ExcPending
if aT==0{goto e
}
a:return
s:ac= *_i32(a,uint32(l3)+168)
if ac==0{goto A
}
a2= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l1
bD= *_i64(a,uint32(b)+56)
bE= *_i64(a,uint32(l3)+172)
*_i64(a,uint32(b)+56)=bE
o=Fn16244(m,ac,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+72)=aa
*_i32(a,uint32(b)+4)=a2
*_i32(a,uint32(b)+68)=ab
*_i64(a,uint32(b)+56)=bD
if o!=0{goto B
}
ag=0
Fn37099(m,l0,ag,l2,9805032,ag)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
goto d
A:ad=0
Fn37099(m,l0,ad,l2,9767702,ad)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto d
B:a4= *_i32(a,uint32(o))
if a4==1{goto C
}
af=0
Fn37099(m,l0,af,l2,9797221,af)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
Fn16142(m,o)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto d
C:ae= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=0
Fn16142(m,o)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ae!=0{g=ae
goto f
}
goto d
u:d=A
goto c
D: *_i32(a,uint32(l0)+224)=0
Fn37108(m,l0,l+16,j)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l0)+224)=bj
d=k
goto c
b:goto D
E:aN= *_i32(a,uint32(e)+24)
if aN!=0{al=aN
h=p
goto v
}
d=p
goto c
x:if am!=1{d=h
goto c
}
an= *_i32(a,uint32(e)+36)
if an==0{d=h
goto c
}
B= *_i32(a,uint32(an)+8)
ao=8772801
if B==ao{goto F
}
if B==0{goto G
}
C=B
D=ao
H:ap=int32(*_u8(a,uint32(C)))
bf=int32(*_u8(a,uint32(D)))
if ap!=bf{goto I
}
aq=1
if ap!=0{C=C+aq
D=D+aq
goto H
}
t=1
g:if t==0{d=h
goto c
}
E= *_i32(a,uint32(e)+8)
ar=8781034
if E==ar{goto J
}
if E==0{goto K
}
F=E
G=ar
L:as=int32(*_u8(a,uint32(F)))
bg=int32(*_u8(a,uint32(G)))
if as!=bg{goto M
}
at=1
if as!=0{F=F+at
G=G+at
goto L
}
u=1
h:if u==0{p=h
goto o
}
H=Fn37149(m,l0,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if H==0{p=h
goto o
}
*_i32(a,uint32(H))=h
p=H
o:I= *_i32(a,uint32(e)+8)
au=8465871
if I==au{goto N
}
if I==0{goto O
}
J=I
K=au
P:av=int32(*_u8(a,uint32(J)))
bi=int32(*_u8(a,uint32(K)))
if av!=bi{goto Q
}
aw=1
if av!=0{J=J+aw
K=K+aw
goto P
}
v=1
i:if v==0{goto E
}
bj= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l)+16)=e
ax= *_i32(a,uint32(e)+24)
if ax==0{goto R
}
c=1
ay=ax
i=p
S:bk= *_i32(a,uint32(l0)+92)
if bk==2{j=c
k=i
goto b
}
f=ay
T:az= *_i32(a,uint32(f)+4)
if az!=3{goto U
}
aL= *_i32(a,uint32(f)+24)
if aL!=0{f=aL
goto T
}
j=c
k=i
goto b
F:t=1
goto g
G:t=0
goto g
I:t=0
goto g
J:u=1
goto h
K:u=0
goto h
M:u=0
goto h
N:v=1
goto i
O:v=0
goto i
Q:v=0
goto i
R:j=1
k=p
goto b
U:if az!=1{j=c
k=i
goto b
}
aA= *_i32(a,uint32(f)+36)
if aA==0{j=c
k=i
goto b
}
L= *_i32(a,uint32(aA)+8)
aB=8772801
if L==aB{goto V
}
if L==0{goto W
}
N=L
O=aB
X:aC=int32(*_u8(a,uint32(N)))
bl=int32(*_u8(a,uint32(O)))
if aC!=bl{goto Y
}
aD=1
if aC!=0{N=N+aD
O=O+aD
goto X
}
w=1
j:if w==0{j=c
k=i
goto b
}
P= *_i32(a,uint32(f)+8)
aE=8781034
if P==aE{goto Z
}
if P==0{goto aa
}
Q=P
R=aE
ab:aF=int32(*_u8(a,uint32(Q)))
bm=int32(*_u8(a,uint32(R)))
if aF!=bm{goto ac
}
aG=1
if aF!=0{Q=Q+aG
R=R+aG
goto ab
}
x=1
k:if x==0{r=i
goto p
}
S=Fn37149(m,l0,f)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if S==0{r=i
goto p
}
*_i32(a,uint32(S))=i
r=S
p:T= *_i32(a,uint32(f)+8)
aH=8465871
if T==aH{goto ad
}
if T==0{goto ae
}
U=T
V=aH
af:aI=int32(*_u8(a,uint32(U)))
bo=int32(*_u8(a,uint32(V)))
if aI!=bo{goto ag
}
aJ=1
if aI!=0{U=U+aJ
V=V+aJ
goto af
}
y=1
l:if y!=0{goto ah
}
W=c
ai:aK= *_i32(a,uint32(f)+24)
if aK!=0{c=W
ay=aK
i=r
goto S
}
j=W
k=r
goto b
V:w=1
goto j
W:w=0
goto j
Y:w=0
goto j
Z:x=1
goto k
aa:x=0
goto k
ac:x=0
goto k
ad:y=1
goto l
ae:y=0
goto l
ag:y=0
goto l
ah:if!(15<=c){*_i32(a,uint32(l+16+c<<2))=f
W=c+1
goto ai
}
*_i32(a,uint32(l))=c
Fn37099(m,l0,0,f,9800165,l)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
j=c
k=r
goto b
y:aP=0
aQ=aP
X=aP
aj:br= *_i32(a,uint32(g)+8)
n= *_i32(a,uint32(br+X))
*_i32(a,uint32(l0)+72)=n
bs= *_i32(a,uint32(n)+4)
if bs==18{goto q
}
aR= *_i32(a,uint32(n)+32)
if aR==0{goto q
}
*_i32(a,uint32(b))=aR
q:Y=aQ+1
*_i32(a,uint32(b)+72)=Y
z=Fn37131(m,l0,n,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if z==0{goto ak
}
bw= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=z
bx= *_i32(a,uint32(z)+32)
Fn37241(m,l0,n,bx,z,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(l0)+224)=bw
al:bz= *_i32(a,uint32(g))
if Y<bz{aQ=Y
X=X+4
goto aj
}
goto z
ak:bu= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=n
Fn37240(m,l0,n,d)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l0)+72)=bu
goto al
}
func Fn37293(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,a0,a1,l,f,x,aa,a2,b,c,a3,a4,h,n,ab,o int32
var p,a5,q,a6,ac,ad,ae,af,y,ag,ah,ai,z,aj,ak,al int32
var am,r,A,an,B,ao,ap,aq,C,ar,as,D,E,F,at,au int32
var G,H,I,av,a7,a8,a9,d,ba,bb,bc,bd,aw,be,bf,bg int32
var bh,ax,ay,az,aA,aB,bi,bj,aC,bk,bl,bm,bn,aD,s,bo int32
var aE,J,aF,bp,K,bq,L,aG,t,u,aH,aI,aJ,br,aK,aL int32
var bs,N,aM,aN,i,aO,aP,O,P,aQ,aR,aS,v,j,Q,R int32
var e,bt,bu,bv,aT,S,bw,bx,aU,aV,by,bz,aW,T,bA,bB int32
var U,bC,V,bD,bE,aX,W,bF,bG,bH,bI,aY,bJ,aZ,w,X int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,Y,bX,bY int32
var bZ,Z,b0,b1,b2,b3,b4,b5,b6,g,b7,b8,b9,ca,cb,cc int32
var cd int32
var ce,cf,cg,ch int64
k=0
a0=m.G0
a1=m.G4
if a0-a1<65536{goto i
}
l=m.G0
f=l+ -64
m.G0=f
x=0
if l0==x{b=x
goto e
}
aa= *_i32(a,uint32(l0)+12)
if aa==0{b=x
goto e
}
a2= *_i32(a,uint32(aa)+100)
b=a2
e:c=Fn37166(m,b,8562254)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(c)+4)
h=0
*_i32(a,uint32(c)+4)=h
n= *_i32(a,uint32(c))
ab= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(ab)+108)
p= *_i32(a,uint32(ab)+104)
a5=m.G0
q=a5-16
m.G0=q
if n==h{d=h
goto c
}
if o==0{d=h
goto c
}
a6= *_i32(a,uint32(n)+4)
if a6==0{d=h
goto c
}
ac= *_i32(a,uint32(n)+16)
ad=base.I32_rotl(ac,int32(15))
ae=ac^15104
af=int32(*_u8(a,uint32(o)))
if af!=0{goto j
}
al=ad
am=ae
k:r=am*9
A=base.I32_rotl(al+r,int32(7))*5
if p==0{D=A
E=r
goto f
}
an=int32(*_u8(a,uint32(p)))
if an==0{D=A
E=r
goto f
}
B=p+1
ao=an
ap=A
aq=r
l:C=(aq+ao&255)*9
ar=base.I32_rotl(C+ap,int32(7))*5
as=int32(*_u8(a,uint32(B)))
if as!=0{B=B+1
ao=as
ap=ar
aq=C
goto l
}
D=ar
E=C
f:F=0
at=E*9
au=5
G=base.I32_rotl(D+at,int32(7))*au
H=G^at+base.I32_rotl(G,int32(14))
I=H^G+base.I32_rotl(H,int32(26))
av=I^H+base.I32_rotl(I,au)
a7=Fn15170(m,n,o,p,F,av^I+base.I32_rotl(av,int32(24)),q+12)
a=m.M
a8= *_i32(a,uint32(q)+12)
if a8==F{d=F
goto c
}
a9= *_i32(a,uint32(a7)+16)
d=a9
c:m.G0=q+16
if d==0{goto m
}
aw= *_i32(a,uint32(d))
if aw<l1{goto n
}
ax= *_i32(a,uint32(d)+4)
if ax==0{goto g
}
ay= *_i32(a,uint32(ax)+28)
if ay==0{goto g
}
az=ay
aA=0
o:aB= *_i32(a,uint32(b)+256)
bi= *_i32(a,uint32(b)+260)
if bi<=aB{goto p
}
*_i32(a,uint32(b)+256)=aB+1
bl= *_i32(a,uint32(b)+88)
bm= *_i32(a,uint32(bl)+4)
bn= *_i32(a,uint32(b)+80)
aD=0
s=Fn15378(m,bn,aD,8957216,aD)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if s==0{g=k
goto b
}
aE= *_i32(a,uint32(b)+28)
J=0
if aA==J{goto q
}
w=k
X=J
r:bK= *_i32(a,uint32(c)+8)
bL= *_i32(a,uint32(b)+240)
*_i32(a,uint32(c)+8)=bL
*_i32(a,uint32(b)+240)=0
bM= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=s
bN= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=aE
bO= *_i32(a,uint32(b)+72)
bP= *_i32(a,uint32(d)+4)
Fn37244(m,b,bO,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(b)+40)
Fn37219(m,b,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(b)+84)=bM
*_i32(a,uint32(b)+40)=bN
bT= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=bK
*_i32(a,uint32(b)+240)=bT
if X!=0{goto s
}
t:bV= *_i32(a,uint32(b)+88)
*_i32(a,uint32(bV)+4)=bm
bW= *_i32(a,uint32(c)+12)
if bW!=0{g=w
goto b
}
Y= *_i32(a,uint32(c)+4)
if Y!=0{goto u
}
bY=Fn16175(m,9844351)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Z=bY
v: *_i32(a,uint32(c)+4)=a4
b0= *_i32(a,uint32(s)+12)
if b0!=0{goto w
}
Fn16145(m,l0,Z)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
g=w
b:b7= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[b7].(func(*base.Module,int32))(m,g)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn15359(m,s)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(b)+256)
*_i32(a,uint32(b)+256)=ca-1
d:m.G0=f- -64
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:y=o+1
ag=af
ah=ad
ai=ae
x:z=(ai+ag&255)*9
aj=base.I32_rotl(z+ah,int32(7))*5
ak=int32(*_u8(a,uint32(y)))
if ak!=0{y=y+1
ag=ak
ah=aj
ai=z
goto x
}
al=aj
am=z
goto k
m:ba= *_i32(a,uint32(l0)+12)
ce= *_i64(a,uint32(ba)+104)
*_i64(a,uint32(f))=base.I64_rotl(ce,int64(32))
bb= *(*int32)(unsafe.Add(a,_consts[191]))
bc= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[bc].(func(*base.Module,int32,int32,int32))(m,bb,9763168,f)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0)+8)=9
goto d
n:be= *_i32(a,uint32(l0)+12)
cf= *_i64(a,uint32(be)+104)
*_i64(a,uint32(f)+16)=base.I64_rotl(cf,int64(32))
bf= *(*int32)(unsafe.Add(a,_consts[191]))
bg= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[bg].(func(*base.Module,int32,int32,int32))(m,bf,9729508,l+-48)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l0)+8)=12
goto d
y:cb= *(*int32)(unsafe.Add(a,_consts[191]))
cc= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[cc].(func(*base.Module,int32,int32,int32))(m,cb,9776061,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto d
g:if aw!=0{goto y
}
az=0
aA=1
goto o
p:bj= *_i32(a,uint32(l0)+12)
cg= *_i64(a,uint32(bj)+104)
*_i64(a,uint32(f)+48)=base.I64_rotl(cg,int64(32))
aC=0
Fn37099(m,b,aC,aC,9801567,l+-16)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(b)+92)=2
goto d
q:if 0<l1{goto z
}
i=k
A:aO= *_i32(a,uint32(d))
if 0<aO{goto B
}
aZ=J
C:w=i
X=aZ
goto r
z:aF=l1<<2
bp= *(*int32)(unsafe.Add(a,_consts[66]))
K=m.T0[bp].(func(*base.Module,int32)int32)(m,aF)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if K==0{g=k
goto b
}
L=aF+K-4
aG=l1+1
D:t=0
if l0==t{N=t
goto h
}
u= *_i32(a,uint32(l0)+20)
if u<=0{N=t
goto h
}
aH=1
aI=u-aH
*_i32(a,uint32(l0)+20)=aI
aJ= *_i32(a,uint32(l0)+28)
if u!=aH{goto E
}
aK=t
F: *_i32(a,uint32(l0)+16)=aK
aL=aJ+aI<<2
bs= *_i32(a,uint32(aL))
*_i32(a,uint32(aL))=0
N=bs
h: *_i32(a,uint32(L))=N
aM=1
aN=aG-aM
if uint32(aM)<uint32(aN){L=L-4
aG=aN
goto D
}
i=K
goto A
E:br= *_i32(a,uint32(aJ+u<<2-8))
aK=br
goto F
B:aP=aO
O=az
G:P= *_i32(a,uint32(O)+28)
if P!=0{goto H
}
aR=O
I:aS=0
v=i
j=aS
Q=aR
R=aS
J:e=Fn37149(m,b,Q)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if e==0{goto K
}
if j<l1{goto L
}
M:aW= *_i32(a,uint32(b)+28)
T= *_i32(a,uint32(b)+32)
if aW<T{goto N
}
bB= *_i32(a,uint32(b)+36)
if T!=0{goto O
}
U=10
P:bC= *(*int32)(unsafe.Add(a,_consts[193]))
V=m.T0[bC].(func(*base.Module,int32,int32)int32)(m,bB,U<<2)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if V==0{goto Q
}
*_i32(a,uint32(b)+32)=U
*_i32(a,uint32(b)+36)=V
bE= *_i32(a,uint32(b)+28)
aX=V
W=bE
R: *_i32(a,uint32(aX+W<<2))=e
*_i32(a,uint32(e)+36)= -1
*_i32(a,uint32(b)+28)=W+1
*_i32(a,uint32(b)+24)=e
S: *_i32(a,uint32(e))=R
bI= *_i32(a,uint32(Q)+24)
aY=j+1
bJ= *_i32(a,uint32(d))
if aY<bJ{v=v+4
j=aY
Q=bI
R=e
goto J
}
aZ=e
goto C
H:aQ=aP-1
if aQ!=0{aP=aQ
O=P
goto G
}
aR=P
goto I
K:Fn37219(m,b,aE)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn37144(m,R)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if l1<=j{goto T
}
aT=l1-j
S=v
U:bw= *_i32(a,uint32(S))
Fn16142(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aU=aT-1
if aU!=0{aT=aU
S=S+4
goto U
}
g=i
goto b
T:g=i
goto b
L: *_i32(a,uint32(e)+8)=1
aV= *_i32(a,uint32(e)+28)
if aV!=0{goto V
}
W:bz= *_i32(a,uint32(v))
*_i32(a,uint32(e)+28)=bz
goto M
V:Fn16142(m,aV)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto W
Q:bF= *(*int32)(unsafe.Add(a,_consts[194]))
bG= *(*int32)(unsafe.Add(a,_consts[195]))
m.T0[bG].(func(*base.Module,int32,int32,int32))(m,bF,9833828,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto S
N:bA= *_i32(a,uint32(b)+36)
aX=bA
W=aW
goto R
O:U=T<<1
goto P
s:Fn37144(m,X)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto t
u:Fn37142(m,b,Y,1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Z=Y
goto v
w:b1= *_i32(a,uint32(l0)+12)
ch= *_i64(a,uint32(b1)+104)
*_i64(a,uint32(f)+32)=base.I64_rotl(ch,int64(32))
b2= *(*int32)(unsafe.Add(a,_consts[191]))
b3= *(*int32)(unsafe.Add(a,_consts[192]))
m.T0[b3].(func(*base.Module,int32,int32,int32))(m,b2,9744622,l+-32)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn16142(m,Z)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
g=w
goto b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
