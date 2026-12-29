//go:build !arm64 && !amd64

package p98
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p97"
"unsafe"
)
func Fn1396(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var at,bU,c,bV,bW,bX,bY,bZ,aU,au,b0,b1,b2,b3,b4,av int32
var aw,b5,ax,b6,ay,b7,az,b8,v,aA,L,b9,ca,aV,cb,aW int32
var cc,cd,ce,aB,cf,i,cg,N,ch,ci,O,cj,P,ck,cl,cm int32
var cn,co,aC,aD,w,x,aX,A,aY,aZ,j,cp,cq,cr,a0,cs int32
var aE,a1,ct,f,b,cu,cv,a2,cw,cx,cy,o,aF,cz,p,cA int32
var q,cB,r,cC,s,a3,Q,R,a4,a5,B,a6,C,a7,a8,a9 int32
var cD,ba,cE,bb,bc,aG,cF,bd,S,cG,be,aH,cH,cI,e,bf int32
var bg,T,cJ,bh,U,cK,cL,bi,cM,bj,cN,D,cO,bk,cP,cQ int32
var cR,cS,k,cT,cU,aI,bl,bm,V,cV,bn,aJ,bo,cW,cX,bp int32
var cY,bq,cZ,aK,y,c0,br,c1,c2,W,g,l,bs,c3,bt,c4 int32
var aL,c5,c6,h,c7,c8,bu,c9,da,bv,t,bw,db,bx,dc,dd int32
var by,de,df,dg,dh,di,dj,dk,dl,dm,aM,dn,do,bz,E,dp int32
var dq,dr,ds,dt,bA,du,dv,dw,bB,dx,bC,dy,dz,dA,dB,dC int32
var dD,dE,aN,dF,bD,dG,bE,F,dH,dI,dJ,dK,dL,dM,dN,aO int32
var dO,bF,dP,bG,G,dQ,dR,dS,X,bH,Y,bI,bJ,aP,z,dT int32
var dU,dV,dW,dX,dY,dZ,aQ,d0,bK,d1,bL,H,d2,d3,d4,bM int32
var d5,d6,d7,d8,d9,aR,ea,bN,eb,bO,I,ec,ed,ee,bP,ef int32
var eg,eh,ei,bQ,ej,ek,aS,el,em,en,eo,ep,aT,eq,bR,er int32
var bS,J,es,et,eu,d,ev,ew,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,u,an,ao,ap,aq,ar,as,K,ex,ey int32
var ez,eA,eB,bT,n int32
_,_,_,_,_,_,_,_,_,_=b4,b5,b6,b7,b8,cy,cz,cA,cB,cC
at=0
bU=m.G0
c=bU-4224
m.G0=c
*_i32(a,uint32(c)+uint32(_consts[0]))=at
*_i32(a,uint32(c)+uint32(_consts[1]))=at
*_i64(a,uint32(c)+uint32(_consts[2]))=0
bV= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+24)=c+4208
*_i32(a,uint32(c)+20)=c+4216
*_i32(a,uint32(c)+16)=c+4220
bW=Fn11538(m,bV,8784306,c+16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW== -1{n=c
goto c
}
bY= *_i32(a,uint32(c)+uint32(_consts[1]))
if bY==0{goto D
}
aU= *_i32(a,uint32(l0)+16)
au=aU-16
b0= *_i32(a,uint32(au))
if b0==0{goto E
}
b4=28160004
av= *(*int32)(unsafe.Add(a,_consts[3]))
aw=0
*(*int32)(unsafe.Add(a,_consts[3]))=aw
b5=28159992
ax= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=aw
b6=28160008
ay= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=aw
b7=28160012
az= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=0
b8=28160000
v= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=1
aA= *_i32(a,uint32(c)+uint32(_consts[1]))
L= *_i32(a,uint32(c)+uint32(_consts[0]))
if l2==1{goto F
}
aB=0
if L==aB{aC=aB
goto k
}
if aA<=0{aC=aB
goto k
}
cf= *(*int32)(unsafe.Add(a,_consts[8]))
i=m.T0[cf].(func(*base.Module,int32)int32)(m,140)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if i==0{goto G
}
base.MemoryFill(m,i+4,int32(0),int32(136))
*_i32(a,uint32(i))=1
ci= *(*int32)(unsafe.Add(a,_consts[8]))
O=m.T0[ci].(func(*base.Module,int32)int32)(m,12)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if O==0{goto H
}
*_i32(a,uint32(O)+8)=0
*_i64(a,uint32(O))=0
*_i32(a,uint32(i)+60)=aA
*_i32(a,uint32(i)+56)=L
*_i32(a,uint32(i)+128)=O
cn=Fn15095(m)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(i)+80)=cn
aC=i
k:aD=aC
l:w=aD
I:x=w
J:if x==0{goto m
}
aX=172
*_i32(a,uint32(x)+12)=aX
*_i32(a,uint32(x)+8)=aX
*_i32(a,uint32(x)+4)=w
A= *_i32(a,uint32(x)+92)
if A==0{goto m
}
aY=172
*_i32(a,uint32(A)+12)=aY
*_i32(a,uint32(A)+8)=aY
*_i32(a,uint32(A)+4)=w
aZ= *_i32(a,uint32(A)+88)
if aZ!=0{x=aZ
goto J
}
m:j=Fn15904(m,w)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn15885(m,w)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=av
*(*int32)(unsafe.Add(a,_consts[4]))=ax
*(*int32)(unsafe.Add(a,_consts[5]))=ay
*(*int32)(unsafe.Add(a,_consts[6]))=az
*(*int32)(unsafe.Add(a,_consts[7]))=v
if v==0{goto K
}
L:if j==0{goto M
}
aE=0
if au==aE{f=aE
goto n
}
a1= *_i32(a,uint32(au))
if a1==0{f=aE
goto n
}
ct= *_i32(a,uint32(a1))
f=ct
n:b=Fn15952(m,j)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if b==0{goto N
}
cx= *_i32(a,uint32(c)+uint32(_consts[2]))
cy=28160004
o= *(*int32)(unsafe.Add(a,_consts[3]))
aF=0
*(*int32)(unsafe.Add(a,_consts[3]))=aF
cz=28159992
p= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=aF
cA=28160008
q= *(*int32)(unsafe.Add(a,_consts[5]))
*(*int32)(unsafe.Add(a,_consts[5]))=aF
cB=28160012
r= *(*int32)(unsafe.Add(a,_consts[6]))
*(*int32)(unsafe.Add(a,_consts[6]))=0
cC=28160000
s= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=1
a3=cx&1
if b==0{goto d
}
Q=1
O:R=int32(uint32(a3)>>(uint(Q)%32))
if R&1!=0{goto d
}
if R&2!=0{goto d
}
if R&4!=0{goto d
}
if Q!=29{goto P
}
*_i32(a,uint32(b)+80)=a3
d:if b==0{goto e
}
a4=172
*_i32(a,uint32(b)+12)=a4
*_i32(a,uint32(b)+8)=a4
*_i32(a,uint32(b)+4)=b
a5= *_i32(a,uint32(b)+88)
if a5==0{goto e
}
B=a5
Q:a6=172
*_i32(a,uint32(B)+12)=a6
*_i32(a,uint32(B)+8)=a6
*_i32(a,uint32(B)+4)=b
C= *_i32(a,uint32(B)+92)
if C==0{goto e
}
a7=172
*_i32(a,uint32(C)+12)=a7
*_i32(a,uint32(C)+8)=a7
*_i32(a,uint32(C)+4)=b
a8= *_i32(a,uint32(C)+88)
if a8!=0{B=a8
goto Q
}
e:a9= *_i32(a,uint32(f))
if a9!=0{goto R
}
S:cE=0
*_u8(a,uint32(c)+88)=uint8(cE)
f:cI=m.G0
e=cI-16
m.G0=e
bf= -1
if b==0{ak=b
al=l1
am=bf
u=c
an=e
ao=j
ap=o
aq=p
ar=q
as=r
K=s
goto g
}
if f==0{ak=b
al=l1
am=bf
u=c
an=e
ao=j
ap=o
aq=p
ar=q
as=r
K=s
goto g
}
*_i32(a,uint32(b)+24)=f
if f==0{goto o
}
bg= *_i32(a,uint32(f)+12)
if bg==0{goto o
}
T=bg
T:cJ= *_i32(a,uint32(T)+4)
if cJ==1{goto U
}
bh= *_i32(a,uint32(T)+24)
if bh!=0{T=bh
goto T
}
o:U=0
V: *_i32(a,uint32(b)+60)=U
if U==0{goto W
}
*_i32(a,uint32(b)+84)=U
cS=m.G0
k=cS-16
m.G0=k
cT=Fn15955(m,b)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT<0{goto X
}
aI= *_i32(a,uint32(b)+24)
if aI!=0{goto Y
}
eg= *_i32(a,uint32(b)+160)
if eg!=0{goto Z
}
ei= *_i32(a,uint32(b)+36)
if ei==0{goto p
}
bQ= *_i32(a,uint32(b)+40)
if bQ==0{goto p
}
ej=Fn15249(m,bQ)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
aS=ej
aa:Fn15961(m,b)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if aS==0{goto q
}
Z=b
aa=l1
ab=c
ac=e
ad=aS
ae=j
af=o
ag=p
ah=q
ai=r
aj=s
h:m.G0=k+16
ak=Z
al=aa
am=ad
u=ab
an=ac
ao=ae
ap=af
aq=ag
ar=ah
as=ai
K=aj
g:m.G0=an+16
ex=int32(*_u8(a,uint32(u)+88))
if ex==1{goto ab
}
ac:Fn15880(m,ao)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
Fn15886(m,ak)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[3]))=ap
*(*int32)(unsafe.Add(a,_consts[4]))=aq
*(*int32)(unsafe.Add(a,_consts[5]))=ar
*(*int32)(unsafe.Add(a,_consts[6]))=as
*(*int32)(unsafe.Add(a,_consts[7]))=K
if K==0{goto ad
}
ae:if am!=0{goto af
}
bT=3
ag: *_i32(a,uint32(al)+8)=bT
n=u
c:m.G0=n+4224
return
a:return
D:Fn11516(m,1)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
n=c
goto c
E:b1= *_i32(a,uint32(aU)+16)
b2= *_i32(a,uint32(b1)+4)
*_i32(a,uint32(c))=b2
Fn13876(m,0,9202913,c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
n=c
goto c
F:b9=Fn37997(m,L)
a=m.M
if b9!=aA{goto ah
}
aV=Fn1381(m,L,c+96)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aV==0{goto ai
}
cd=Fn15884(m,aV)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
w=cd
goto I
ah: *(*int32)(unsafe.Add(a,_consts[3]))=av
*(*int32)(unsafe.Add(a,_consts[4]))=ax
*(*int32)(unsafe.Add(a,_consts[5]))=ay
*(*int32)(unsafe.Add(a,_consts[6]))=az
*(*int32)(unsafe.Add(a,_consts[7]))=v
if v==0{goto aj
}
ak:Fn11511(m,1,8582139,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
n=c
goto c
aj: *(*int32)(unsafe.Add(a,_consts[9]))=1
goto ak
ai: *(*int32)(unsafe.Add(a,_consts[3]))=av
*(*int32)(unsafe.Add(a,_consts[4]))=ax
*(*int32)(unsafe.Add(a,_consts[5]))=ay
*(*int32)(unsafe.Add(a,_consts[6]))=az
*(*int32)(unsafe.Add(a,_consts[7]))=v
if v==0{goto al
}
am:aW=0
Fn10898(m,aW,2,8987546,aW)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
n=c
goto c
al: *(*int32)(unsafe.Add(a,_consts[9]))=1
goto am
G:N=0
Fn15147(m,N,N,N,16,N)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aD=0
goto l
H:P=0
Fn15147(m,P,P,P,16,P)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(i)+128)=0
cl= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[cl].(func(*base.Module,int32))(m,i)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aD=0
goto l
K: *(*int32)(unsafe.Add(a,_consts[9]))=1
goto L
M:cr= *(*int32)(unsafe.Add(a,_consts[11]))
if cr==0{goto an
}
ao: *_i32(a,uint32(l1)+8)=2
n=c
goto c
an:a0=0
Fn10898(m,a0,2,9152029,a0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto ao
N:Fn15880(m,j)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
a2=0
Fn13876(m,a2,8450245,a2)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
n=c
goto c
P:if R&8!=0{goto d
}
Q=Q+4
goto O
ap:bb=int32(*_u8(a,uint32(ba)+24))
bc=2
*_u8(a,uint32(c)+88)=uint8(base.B2i32(bb==bc))
if bb!=bc{goto f
}
aG=0
Fn13253(m,c+32,aG,aG,aG)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if f==0{goto r
}
bd= *_i32(a,uint32(f)+12)
if bd==0{goto r
}
S=bd
aq:cG= *_i32(a,uint32(S)+4)
if cG==1{goto ar
}
be= *_i32(a,uint32(S)+24)
if be!=0{S=be
goto aq
}
r:aH=0
as:if aH==0{goto f
}
Fn1586(m,c+32,aH)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto f
R:cD= *_i32(a,uint32(a9)+8)
ba= *_i32(a,uint32(cD)+4)
if ba!=0{goto ap
}
goto S
ar:aH=S
goto as
U:U=T
goto V
W: *_i32(a,uint32(e)+12)=0
Fn15903(m,e+12,b,f)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(e)+12)
bi=Fn15592(m,cL,8492114)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
*_i32(a,uint32(e)+12)=bi
bj=Fn15592(m,bi,9822789)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(e)+12)=bj
D=0
Fn15894(m,b,2,1872,f,D,bj,D,D,D,D)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
bk= *_i32(a,uint32(e)+12)
if bk!=0{goto at
}
au:cR= *_i32(a,uint32(b)+52)
ak=b
al=l1
am=cR
u=c
an=e
ao=j
ap=o
aq=p
ar=q
as=r
K=s
goto g
at:cP= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[cP].(func(*base.Module,int32))(m,bk)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto au
X:Z=b
aa=l1
ab=c
ac=e
ad= -1
ae=j
af=o
ag=p
ah=q
ai=r
aj=s
goto h
q:ew= *_i32(a,uint32(b)+52)
Z=b
aa=l1
ab=c
ac=e
ad=ew
ae=j
af=o
ag=p
ah=q
ai=r
aj=s
goto h
b:Fn15961(m,b)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
Z=b
aa=l1
ab=c
ac=e
ad=d
ae=j
af=o
ag=p
ah=q
ai=r
aj=s
goto h
p:em=Fn15578(m,9716496)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo=Fn15592(m,em,8896754)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
aT=Fn15592(m,eo,9822789)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bR= -1
er= *_i32(a,uint32(b))
switch er-1{case 0:goto av
case 1:bS=1818
goto s
default:}
aw:if aT==0{d=bR
goto b
}
et= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[et].(func(*base.Module,int32))(m,aT)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
d=bR
goto b
Y:bl= *_i32(a,uint32(b)+84)
if bl!=0{W=bl
goto t
}
if aI==0{goto u
}
bm= *_i32(a,uint32(aI)+12)
if bm==0{goto u
}
V=bm
ax:cV= *_i32(a,uint32(V)+4)
if cV==1{goto ay
}
bn= *_i32(a,uint32(V)+24)
if bn!=0{V=bn
goto ax
}
u:aJ=0
az:if aJ!=0{W=aJ
goto t
}
bo=0
*_i32(a,uint32(k)+12)=bo
Fn15903(m,k+12,b,bo)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(k)+12)
bp=Fn15592(m,cX,8492114)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(k)+12)=bp
bq=Fn15592(m,bp,9822789)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(k)+12)=bq
aK=1
y=0
Fn15894(m,b,2,aK,y,y,bq,y,y,y,y)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
br= *_i32(a,uint32(k)+12)
if br==0{d=aK
goto b
}
c1= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[c1].(func(*base.Module,int32))(m,br)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
d=aK
goto b
t: *_i32(a,uint32(b)+84)=W
*_i32(a,uint32(b)+96)= -1
g=W
l=at
v:bs= *_i32(a,uint32(b)+176)
if bs!= -1{goto aA
}
aB:bt= *_i32(a,uint32(g)+4)
switch bt-1{case 0:goto aC
default:Y=l
case 2,3:goto aD
case 4,5:goto aE
}
i:bI=Y
bJ=0
aF:aP=bJ
z=g
w:if aP==0{goto aG
}
bP= *_i32(a,uint32(z)+24)
if bP!=0{g=bP
l=bI
goto v
}
ef= *_i32(a,uint32(z)+20)
aP=0
z=ef
goto w
ay:aJ=V
goto az
j:bH= *_i32(a,uint32(g)+12)
if bH!=0{g=bH
l=X
goto v
}
Y=X
goto i
aH:bI=l
bJ=1
goto aF
aA:c3= *_i32(a,uint32(b)+96)
if bs<=c3{goto aH
}
goto aB
aE:dK=Fn15578(m,9716496)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM=Fn15592(m,dK,9458623)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
aO=Fn15592(m,dM,9822789)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
bF= -1
dP= *_i32(a,uint32(b))
switch dP-1{case 0:goto aI
case 1:bG=1818
goto x
default:}
aJ:if aO==0{d=bF
goto b
}
dR= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[dR].(func(*base.Module,int32))(m,aO)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
d=bF
goto b
aD:if l==0{goto y
}
bC= *_i32(a,uint32(l)+32)
if bC&32==0{goto y
}
*_i32(a,uint32(l)+32)=bC& -33
y:dy= *_i32(a,uint32(g)+40)
dz=Fn15959(m,b,bt,dy,-1,1)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if 0<=dz{X=l
goto j
}
dB=Fn15578(m,9716496)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD=Fn15592(m,dB,9551394)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
aN=Fn15592(m,dD,9822789)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
bD= -1
dG= *_i32(a,uint32(b))
switch dG-1{case 0:goto aK
case 1:bE=1818
goto z
default:}
aL:if aN==0{d=bD
goto b
}
dI= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[dI].(func(*base.Module,int32))(m,aN)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
d=bD
goto b
aC:c4= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+96)=c4+1
aL= -1
c5=Fn15956(m,b)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5== -1{d=aL
goto b
}
h= *_i32(a,uint32(b)+108)
*_i32(a,uint32(h)+4)=g
c7=int32(*_u16(a,uint32(g)+56))
*_i32(a,uint32(h)+8)=c7
c8= *_i32(a,uint32(g)+8)
*_i32(a,uint32(h)+12)=c8
bu= *_i32(a,uint32(g)+36)
if bu!=0{goto aM
}
aN: *_i32(a,uint32(b)+168)=0
da= *_i32(a,uint32(h)+32)
*_i32(a,uint32(h)+32)=da|32
bv= *_i32(a,uint32(g)+44)
if bv!=0{goto aO
}
aP:du=Fn15958(m,b)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
switch du+1{case 0:goto aQ
case 1:goto aR
default:Y=h
goto i
}
aM:c9= *_i32(a,uint32(bu)+8)
*_i32(a,uint32(h)+16)=c9
goto aN
aO:t=bv
aS:bw= *_i32(a,uint32(t)+36)
if bw!=0{goto aT
}
bx=0
aU:dc= *_i32(a,uint32(t)+32)
dd= *_i32(a,uint32(t)+12)
by=Fn15371(m,dc,dd,1)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(h)+8)
dg= *_i32(a,uint32(t)+8)
dh=Fn15957(m,b,t,df,dg,bx,by)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh== -1{goto aV
}
bA= *_i32(a,uint32(t)+24)
if bA!=0{t=bA
goto aS
}
goto aP
aT:db= *_i32(a,uint32(bw)+8)
bx=db
goto aU
aV:dj=Fn15578(m,9716496)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=Fn15592(m,dj,9556107)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
aM=Fn15592(m,dl,9822789)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *_i32(a,uint32(b))
switch do-1{case 0:goto aW
case 1:bz=1818
goto A
default:}
aX:if aM!=0{goto aY
}
aZ:ds= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ds].(func(*base.Module,int32))(m,by)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
d=aL
goto b
A:E=0
Fn15894(m,b,2,bz,E,E,aM,8808356,E,E,E)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto aX
aW:bz=3069
goto A
aY:dq= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[dq].(func(*base.Module,int32))(m,aM)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto aZ
aR:bB= *_i32(a,uint32(b)+176)
if bB== -1{X=h
goto j
}
dx= *_i32(a,uint32(b)+96)
if bB<=dx{Y=h
goto i
}
X=h
goto j
aQ:Fn15891(m,b,8808356,9555036)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
d=aL
goto b
z:F=0
Fn15894(m,b,2,bE,F,F,aN,8808373,F,F,F)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto aL
aK:bE=3069
goto z
x:G=0
Fn15894(m,b,2,bG,G,G,aO,8808373,G,G,G)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto aJ
aI:bG=3069
goto x
aG:dT= *_i32(a,uint32(z)+4)
if dT==1{goto a0
}
a1:aP=1
goto w
a0:dU= *_i32(a,uint32(b)+108)
dV= *_i32(a,uint32(dU)+4)
if dV!=z{goto a2
}
bM=Fn15960(m,b)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if bM<0{goto a3
}
if W==z{aS=bM
goto aa
}
goto a1
a2:dW=Fn15578(m,9716496)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=Fn15592(m,dW,8831929)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
aQ=Fn15592(m,dY,9822789)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
bK= -1
d1= *_i32(a,uint32(b))
switch d1-1{case 0:goto a4
case 1:bL=1818
goto B
default:}
a5:if aQ==0{d=bK
goto b
}
d3= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[d3].(func(*base.Module,int32))(m,aQ)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d=bK
goto b
B:H=0
Fn15894(m,b,2,bL,H,H,aQ,8808373,H,H,H)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto a5
a4:bL=3069
goto B
a3:d6=Fn15578(m,9716496)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8=Fn15592(m,d6,9554963)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
aR=Fn15592(m,d8,9822789)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
bN= -1
eb= *_i32(a,uint32(b))
switch eb-1{case 0:goto a6
case 1:bO=1818
goto C
default:}
a7:if aR==0{d=bN
goto b
}
ed= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ed].(func(*base.Module,int32))(m,aR)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
d=bN
goto b
C:I=0
Fn15894(m,b,2,bO,I,I,aR,8808373,I,I,I)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto a7
a6:bO=3069
goto C
Z:Fn15961(m,b)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto q
s:J=0
Fn15894(m,b,2,bS,J,J,aT,8471748,J,J,J)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto aw
av:bS=3069
goto s
ab:Fn1588(m,u+32)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn13313(m,u+32)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto ac
ad: *(*int32)(unsafe.Add(a,_consts[9]))=1
goto ae
af:bT=2
goto ag
}
func Fn2294(m*base.Module,l0 int32){a:=m.M
var bQ,b,bR,bS,bT,bU,aL,c,bV,bW,aM,aN,aO,bX,aP,bY int32
var bZ,aQ,b0,b1,b2,aR,b3,b4,b5,b6,b7,aS,aT,aU,b8,aV int32
var b9,ca,cb,cc,cd,ce,cf,cg,ch,aW,ci,cj,ck,G,cl,cm int32
var cn,H,co,cp,cq,I,cr,cs,ct,J,cu,cv,cw,K,cx,cy int32
var cz,L,cA,cB,cC,N,cD,cE,cF,O,cG,cH,cI,P,cJ,cK int32
var cL,Q,cM,cN,cO,R,cP,cQ,cR,aX,cS,cT,aY,cU,cV,cW int32
var cX,cY,cZ,c0,c1,c2,c3,c4,c5,S,c6,c7,c8,c9,da,db int32
var dc,q,dd,T,d,de,df,dg,e,U,dh,di,V,W,aZ,dj int32
var a0,a1,a2,X,Y,dk,Z,a3,r,dl,dm,a4,dn,do,aa,a5 int32
var dp,ab,f,dq,dr,ds,g,ac,dt,du,ad,ae,a6,dv,a7,a8 int32
var a9,af,ag,dw,ah,ba,s,dx,dy,bb,dz,dA,t,dB,ai,h int32
var dC,dD,dE,i,aj,dF,dG,ak,al,bc,dH,bd,be,bf,am,an int32
var dI,ao,bg,u,dJ,dK,bh,dL,dM,ap,bi,dN,aq,j,dO,dP int32
var dQ,k,ar,dR,dS,as,at,bj,dT,bk,bl,bm,au,av,dU,aw int32
var bn,v,dV,dW,bo,dX,dY,w,dZ,ax,l,d0,d1,d2,n,ay int32
var d3,d4,az,aA,bp,d5,bq,br,bs,aB,aC,d6,aD,bt,x,d7 int32
var d8,bu,d9,ea,eb,ec,ed,ee,bv,ef,y,o,aE,bw,eg,bx int32
var aF,by,bz,aG,bA,bB,bC,eh,ei,ej,ek,aH,bD,bE,el,em int32
var en,eo,aI,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB int32
var eC,eD,eE,eF,eG,eH,eI int32
var bF,eJ,eK,eL,z,eM,eN,eO,bG,eP,A,eQ,eR,bH,eS,B int64
var eT,eU,bI,bJ,eV,C,eW,eX,eY,bK,eZ,D,e0,e1,E,bL int64
var e2,bM,bN,bO,bP,aJ,aK,p,e3,e4,F,e5,e6 int64
var e7 float32
var e8 float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bV,bY,b0,b5,b9,cc,cg,ci,cl,co,cr,cu,cx,cA,cD,cG
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cJ,cM,cP,cS,cU,cY,c0,c3,c7,c9,df,dn,dr,dz,dD,dL
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dP,dX,d1,d9,eb,ed,eh,ej,en,er,ev,ex,eA,eD,eF,eH
bQ=m.G0
b=bQ-672
m.G0=b
bR=int32(*_u8(a,uint32(l0)+2))
bS=int32(*_u8(a,uint32(l0)+160))
bT= *_i32(a,uint32(l0)+20)
bU= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b+336))=bU
*_i32(a,uint32(b)+332)=9357770
*_i32(a,uint32(b)+324)=bT
if bS!=0{goto q
}
aL=l0+161
r: *_i32(a,uint32(b)+320)=aL
*_i32(a,uint32(b)+328)=bR&7+1
c= *(*int32)(unsafe.Add(a,_consts[12]))
bV=Fn37939(m,c,9097356,b+320)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[13]))
aN=int32(*_u16(a,uint32(l0)))
if aN&1!=0{goto s
}
aS=aN
t:if aS&8!=0{goto u
}
aT=9844351
v:aU=int32(*_u8(a,uint32(l0)+6))
if uint32(aU)<uint32(aM){goto w
}
aV=8922453
x: *_i32(a,uint32(b)+276)=aV
*_i32(a,uint32(b)+272)=aT
b9=Fn37939(m,c,8606820,b+272)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=int32(*_u8(a,uint32(l0)+9))
if cb&64!=0{goto y
}
z:ce=int32(*_u8(a,uint32(l0)+6))
switch ce-5{case 0,8,12,13,14,15,36,40,41,56:goto A
default:}
cW=int32(*_u8(a,uint32(l0)+9))
cX=int32(*_i8(a,uint32(cW&7)+uint32(_consts[14])))
cY=Fn37942(m,cX,c)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
bF= *_i64(a,uint32(l0)+24)
if bF==0{goto c
}
*_i64(a,uint32(b)+240)=bF
c0=Fn37939(m,c,8426573,b+240)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c:c2=int32(*_u8(a,uint32(l0)+4))
*_i32(a,uint32(b)+224)=c2
c3=Fn37939(m,c,9135942,b+224)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5=int32(*_u8(a,uint32(l0)+4))
if c5==120{goto b
}
S=int32(*_u8(a,uint32(l0)+6))
switch S-1{case 0,1,3,6,7,9,10,22,40:goto B
case 2:goto b
case 4,12,16,17,18,19:goto C
case 5,8,11,20:goto D
case 13,14,15,21:goto E
case 23,24,25,51:goto F
case 26,27,28:goto G
case 29,30,31:goto H
case 32,33,34:goto I
case 35,36,37:goto J
default:case 41,42,43:goto K
case 44,45,47:goto L
case 48,49:goto M
case 50:goto N
case 52,53:goto O
case 54,55,56:goto P
case 57,58,59:goto Q
case 60:goto R
}
*_i32(a,uint32(b)+16)=S
eF=Fn37939(m,c,9511093,b+16)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
b: *_i32(a,uint32(b))=l0+160
eH=Fn37939(m,c,9774484,b)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
m.G0=b+672
return
q:aL=9510977
goto r
a:return
s:aO=int32(*_u8(a,uint32(l0)+7))
if uint32(aO)<uint32(aM){goto S
}
aP=9511018
T: *_i32(a,uint32(b)+304)=aP
bY=Fn37939(m,c,9510613,b+304)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aQ=int32(*_u8(a,uint32(l0)+8))
if aQ&64!=0{goto U
}
aR=aQ
V:b3= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+292)=b3
b4=int32(*_i8(a,uint32(aR&7)+uint32(_consts[14])))
*_i32(a,uint32(b)+288)=b4
b5=Fn37939(m,c,9510889,b+288)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=int32(*_u16(a,uint32(l0)))
aS=b7
goto t
S:bX= *_i32(a,uint32(aO<<2)+uint32(_consts[15]))
aP=bX
goto T
U:b0=Fn37942(m,126,c)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=int32(*_u8(a,uint32(l0)+8))
aR=b2
goto V
u:aT=8447545
goto v
w:b8= *_i32(a,uint32(aU<<2)+uint32(_consts[15]))
aV=b8
goto x
y:cc=Fn37942(m,126,c)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto z
A:cf= *_i32(a,uint32(l0)+28)
if cf==0{goto l
}
cg=Fn37942(m,47,c)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aW= *_i32(a,uint32(l0)+28)
if aW&1!=0{goto W
}
G=aW
X:if G&2!=0{goto Y
}
H=G
Z:if H&4!=0{goto aa
}
I=H
ab:if I&8!=0{goto ac
}
J=I
ad:if J&16!=0{goto ae
}
K=J
af:if K&32!=0{goto ag
}
L=K
ah:if L&64!=0{goto ai
}
N=L
aj:if N&128!=0{goto ak
}
O=N
al:if O&256!=0{goto am
}
P=O
an:if P&512!=0{goto ao
}
Q=P
ap:if Q&1024!=0{goto aq
}
R=Q
ar:if R&2048!=0{goto as
}
aX=R
at:if aX&4096==0{goto l
}
cS=Fn37942(m,74,c)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
l:aY= *_i32(a,uint32(l0)+24)
if aY==0{goto c
}
*_i32(a,uint32(b)+256)=aY
cU=Fn37939(m,c,8444724,b+256)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto c
W:ci=Fn37942(m,87,c)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(l0)+28)
G=ck
goto X
Y:cl=Fn37942(m,119,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+28)
H=cn
goto Z
aa:co=Fn37942(m,99,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(l0)+28)
I=cq
goto ab
ac:cr=Fn37942(m,67,c)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(l0)+28)
J=ct
goto ad
ae:cu=Fn37942(m,115,c)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(l0)+28)
K=cw
goto af
ag:cx=Fn37942(m,116,c)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(l0)+28)
L=cz
goto ah
ai:cA=Fn37942(m,98,c)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(l0)+28)
N=cC
goto aj
ak:cD=Fn37942(m,66,c)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(l0)+28)
O=cF
goto al
am:cG=Fn37942(m,72,c)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(l0)+28)
P=cI
goto an
ao:cJ=Fn37942(m,104,c)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(l0)+28)
Q=cL
goto ap
aq:cM=Fn37942(m,76,c)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(l0)+28)
R=cO
goto ar
as:cP=Fn37942(m,108,c)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(l0)+28)
aX=cR
goto at
N:Fn2283(m,b+352,256,l0+32)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD=Fn37943(m,b+352,c)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto b
M:Fn2282(m,b+352,256,l0+32)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA=Fn37943(m,b+352,c)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
goto b
L: *_i32(a,uint32(b)+208)=l0+32
ex=Fn37939(m,c,9571804,b+208)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
goto b
R:et=Fn2295(m,b+352,256,l0+32)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev=Fn37943(m,et,c)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
goto b
Q:aI=int32(*_u16(a,uint32(l0)+32))
*_i32(a,uint32(b)+668)=0
F=0
*_i64(a,uint32(b)+660)=F
*_i64(a,uint32(b)+652)=F
*_i64(a,uint32(b)+644)=F
*_i64(a,uint32(b)+636)=F
*_i32(a,uint32(b)+632)=int32(uint32(aI)>>11)
*_i32(a,uint32(b)+628)=int32(uint32(aI)>>5)&63
*_i32(a,uint32(b)+624)=aI<<1&62
ep=Fn37822(m,b+352,256,9198324,b+624)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep==0{goto au
}
av: *_i32(a,uint32(b)+192)=b+352
er=Fn37939(m,c,9510691,b+192)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto b
P:aH=int32(*_u16(a,uint32(l0)+32))
p=0
*_i64(a,uint32(b)+640)=p
*_i64(a,uint32(b)+632)=p
*_i64(a,uint32(b)+664)=p
*_i64(a,uint32(b)+656)=p
*_i64(a,uint32(b)+648)=p
*_i64(a,uint32(b)+624)=p
*_i32(a,uint32(b)+644)=int32(uint32(aH)>>9)+80
*_i32(a,uint32(b)+636)=aH&31
bD=int32(uint32(aH)>>5)&15
if 4294967284<=uint32(bD-13){goto aw
}
bE=0
ax: *_i32(a,uint32(b)+640)=bE
el=Fn37822(m,b+352,256,9173500,b+624)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el==0{goto ay
}
az: *_i32(a,uint32(b)+176)=b+352
en=Fn37939(m,c,9510691,b+176)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto b
O:bv=b+352
ef=m.G0
y=ef-16
m.G0=y
o=l0+32
E=0
if S==54{goto aA
}
bz=int32(*_u8(a,uint32(o)))
if bz==0{aJ=E
goto m
}
aG=bz
bN=E
bA=o
aB:bO=bN|base.I64_extend_i32_u(aG)&127
if 0<=base.I32_extend8_s(aG){aJ=bO
goto m
}
bP=bO<<7
bB=bA+1
bC=int32(*_u8(a,uint32(bB)))
if bC!=0{aG=bC
bN=bP
bA=bB
goto aB
}
aJ=bP
m:aK=aJ
n: *_i64(a,uint32(y))=aK
eh=Fn11088(m,bv,256,9016445,y)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
m.G0=y+16
ej=Fn37943(m,bv,c)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto b
J:e8= *_f64(a,uint32(l0)+32)
*_f64(a,uint32(b)+160)=e8
ed=Fn37939(m,c,9284436,b+160)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto b
I:e7= *_f32(a,uint32(l0)+32)
*_f64(a,uint32(b)+144)=base.F64_promote_f32(e7)
eb=Fn37939(m,c,9284436,b+144)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto b
K:eY= *_i64(a,uint32(l0)+32)
Fn2261(m,b+352,eY)
a=m.M
bK= *_i64(a,uint32(b)+352)
*_i64(a,uint32(b)+616)=bK
if 253402318799<bK{goto d
}
w=b+624
eZ= *_i64(a,uint32(b+616))
dZ=Fn37813(m,eZ,w)
a=m.M
if dZ<0{goto aC
}
*_i32(a,uint32(w)+40)=26783640
*_i64(a,uint32(w)+32)=0
ax=w
aD:if ax==0{goto d
}
l=Fn37810(m,ax,b+352)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if l==0{goto d
}
d1=9843598
d2=m.G0
n=d2-32
m.G0=n
ay=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if ay!=0{goto aE
}
aF:d4=Fn37989(m,l,base.I32_extend8_s(ay))
a=m.M
x=d4
e:m.G0=n+32
d7=0
*_u8(a,uint32(x-l+l))=uint8(d7)
bu=l
aG: *_i32(a,uint32(b)+128)=bu
d9=Fn37939(m,c,9510691,b+128)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto b
H:bI= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+616)=bI
if 253402318799<bI{goto f
}
ap=b+624
bJ= *_i64(a,uint32(b+616))
if 18310926899920143615<=uint64(bJ-67908586878892801){goto aH
}
aI: *(*int32)(unsafe.Add(a,_consts[17]))=61
aq=0
aJ:if aq==0{goto f
}
j=Fn37810(m,aq,b+352)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if j==0{goto f
}
dP=9843598
dQ=m.G0
k=dQ-32
m.G0=k
ar=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if ar!=0{goto aK
}
aL:dS=Fn37989(m,j,base.I32_extend8_s(ar))
a=m.M
v=dS
g:m.G0=k+32
dV=0
*_u8(a,uint32(v-j+j))=uint8(dV)
bo=j
aM: *_i32(a,uint32(b)+112)=bo
dX=Fn37939(m,c,9510691,b+112)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto b
G:bH= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+616)=bH
if 253402318799<bH{goto h
}
t=b+624
eS= *_i64(a,uint32(b+616))
dB=Fn37813(m,eS,t)
a=m.M
if dB<0{goto aN
}
*_i32(a,uint32(t)+40)=26783640
*_i64(a,uint32(t)+32)=0
ai=t
aO:if ai==0{goto h
}
h=Fn37810(m,ai,b+352)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if h==0{goto h
}
dD=9843598
dE=m.G0
i=dE-32
m.G0=i
aj=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if aj!=0{goto aP
}
aQ:dG=Fn37989(m,h,base.I32_extend8_s(aj))
a=m.M
u=dG
i:m.G0=i+32
dJ=0
*_u8(a,uint32(u-h+h))=uint8(dJ)
bh=h
aR: *_i32(a,uint32(b)+96)=bh
dL=Fn37939(m,c,9510691,b+96)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto b
E:eO=int64(*_u32(a,uint32(l0)+32))
*_i64(a,uint32(b)+616)=eO
aa=b+624
bG= *_i64(a,uint32(b+616))
if 18310926899920143615<=uint64(bG-67908586878892801){goto aS
}
aT: *(*int32)(unsafe.Add(a,_consts[17]))=61
ab=0
aU:if ab==0{goto o
}
f=Fn37810(m,ab,b+352)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if f==0{goto o
}
dr=9843598
ds=m.G0
g=ds-32
m.G0=g
ac=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if ac!=0{goto aV
}
aW:du=Fn37989(m,f,base.I32_extend8_s(ac))
a=m.M
s=du
j:m.G0=g+32
dx=0
*_u8(a,uint32(s-f+f))=uint8(dx)
bb=f
aX: *_i32(a,uint32(b)+80)=bb
dz=Fn37939(m,c,9510691,b+80)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto b
D:eK=int64(*_u32(a,uint32(l0)+32))
*_i64(a,uint32(b)+616)=eK
q=b+624
eL= *_i64(a,uint32(b+616))
dd=Fn37813(m,eL,q)
a=m.M
if dd<0{goto aY
}
*_i32(a,uint32(q)+40)=26783640
*_i64(a,uint32(q)+32)=0
T=q
aZ:if T==0{goto p
}
d=Fn37810(m,T,b+352)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if d==0{goto p
}
df=9843598
dg=m.G0
e=dg-32
m.G0=e
U=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if U!=0{goto a0
}
a1:di=Fn37989(m,d,base.I32_extend8_s(U))
a=m.M
r=di
k:m.G0=e+32
dl=0
*_u8(a,uint32(r-d+d))=uint8(dl)
a4=d
a2: *_i32(a,uint32(b)+64)=a4
dn=Fn37939(m,c,9510691,b- -64)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto b
C:db=int32(*_u8(a,uint32(l0)+5))
Fn2249(m,c,l0+32,db)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto b
F:eJ= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+48)=eJ
c9=Fn37939(m,c,9012999,b+48)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto b
B:c6= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=c6
c7=Fn37939(m,c,9106399,b+32)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto b
p:dm= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+367)=dm
eM= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(b)+360)=eM
eN= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+352)=eN
a4=b+352
goto a2
aY: *(*int32)(unsafe.Add(a,_consts[17]))=61
T=0
goto aZ
a3:z=0
*_i64(a,uint32(e)+24)=z
*_i64(a,uint32(e)+16)=z
*_i64(a,uint32(e)+8)=z
*_i64(a,uint32(e))=z
V=9843599
W=U
a4:aZ=e+int32(uint32(W)>>3)&28
dj= *_i32(a,uint32(aZ))
a0=1
*_i32(a,uint32(aZ))=int32(int64(dj)|int64(a0<<(uint(W)%32)))
a1=int32(*_u8(a,uint32(V)))
if a1!=0{V=V+a0
W=a1
goto a4
}
a2=int32(*_u8(a,uint32(d)))
if a2==0{r=d
goto k
}
X=d
Y=a2
a5:dk= *_i32(a,uint32(e+int32(uint32(Y)>>3)&28))
if int32(uint32(dk)>>(uint(Y)%32))&1!=0{r=X
goto k
}
Z=X+1
a3=int32(*_u8(a,uint32(Z)))
if a3!=0{X=Z
Y=a3
goto a5
}
r=Z
goto k
a0:dh=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if dh!=0{goto a3
}
goto a1
o:dy= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+367)=dy
eQ= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(b)+360)=eQ
eR= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+352)=eR
bb=b+352
goto aX
aS:a5=0
Fn37816(m,b+656,b+660,a5,b+664)
a=m.M
eP=int64(*_i32(a,uint32(aa)+36))
dp=Fn37813(m,bG+eP,aa)
a=m.M
if a5<=dp{ab=aa
goto aU
}
goto aT
a6:A=0
*_i64(a,uint32(g)+24)=A
*_i64(a,uint32(g)+16)=A
*_i64(a,uint32(g)+8)=A
*_i64(a,uint32(g))=A
ad=9843599
ae=ac
a7:a6=g+int32(uint32(ae)>>3)&28
dv= *_i32(a,uint32(a6))
a7=1
*_i32(a,uint32(a6))=int32(int64(dv)|int64(a7<<(uint(ae)%32)))
a8=int32(*_u8(a,uint32(ad)))
if a8!=0{ad=ad+a7
ae=a8
goto a7
}
a9=int32(*_u8(a,uint32(f)))
if a9==0{s=f
goto j
}
af=f
ag=a9
a8:dw= *_i32(a,uint32(g+int32(uint32(ag)>>3)&28))
if int32(uint32(dw)>>(uint(ag)%32))&1!=0{s=af
goto j
}
ah=af+1
ba=int32(*_u8(a,uint32(ah)))
if ba!=0{af=ah
ag=ba
goto a8
}
s=ah
goto j
aV:dt=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if dt!=0{goto a6
}
goto aW
h:dK= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+367)=dK
eT= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(b)+360)=eT
eU= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+352)=eU
bh=b+352
goto aR
aN: *(*int32)(unsafe.Add(a,_consts[17]))=61
ai=0
goto aO
a9:B=0
*_i64(a,uint32(i)+24)=B
*_i64(a,uint32(i)+16)=B
*_i64(a,uint32(i)+8)=B
*_i64(a,uint32(i))=B
ak=9843599
al=aj
ba:bc=i+int32(uint32(al)>>3)&28
dH= *_i32(a,uint32(bc))
bd=1
*_i32(a,uint32(bc))=int32(int64(dH)|int64(bd<<(uint(al)%32)))
be=int32(*_u8(a,uint32(ak)))
if be!=0{ak=ak+bd
al=be
goto ba
}
bf=int32(*_u8(a,uint32(h)))
if bf==0{u=h
goto i
}
am=h
an=bf
bb:dI= *_i32(a,uint32(i+int32(uint32(an)>>3)&28))
if int32(uint32(dI)>>(uint(an)%32))&1!=0{u=am
goto i
}
ao=am+1
bg=int32(*_u8(a,uint32(ao)))
if bg!=0{am=ao
an=bg
goto bb
}
u=ao
goto i
aP:dF=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if dF!=0{goto a9
}
goto aQ
f:dW= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+367)=dW
eW= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(b)+360)=eW
eX= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+352)=eX
bo=b+352
goto aM
aH:bi=0
Fn37816(m,b+656,b+660,bi,b+664)
a=m.M
eV=int64(*_i32(a,uint32(ap)+36))
dN=Fn37813(m,bJ+eV,ap)
a=m.M
if bi<=dN{aq=ap
goto aJ
}
goto aI
bc:C=0
*_i64(a,uint32(k)+24)=C
*_i64(a,uint32(k)+16)=C
*_i64(a,uint32(k)+8)=C
*_i64(a,uint32(k))=C
as=9843599
at=ar
bd:bj=k+int32(uint32(at)>>3)&28
dT= *_i32(a,uint32(bj))
bk=1
*_i32(a,uint32(bj))=int32(int64(dT)|int64(bk<<(uint(at)%32)))
bl=int32(*_u8(a,uint32(as)))
if bl!=0{as=as+bk
at=bl
goto bd
}
bm=int32(*_u8(a,uint32(j)))
if bm==0{v=j
goto g
}
au=j
av=bm
be:dU= *_i32(a,uint32(k+int32(uint32(av)>>3)&28))
if int32(uint32(dU)>>(uint(av)%32))&1!=0{v=au
goto g
}
aw=au+1
bn=int32(*_u8(a,uint32(aw)))
if bn!=0{au=aw
av=bn
goto be
}
v=aw
goto g
aK:dR=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if dR!=0{goto bc
}
goto aL
d:d8= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+367)=d8
e0= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(b)+360)=e0
e1= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+352)=e1
bu=b+352
goto aG
aC: *(*int32)(unsafe.Add(a,_consts[17]))=61
ax=0
goto aD
bf:D=0
*_i64(a,uint32(n)+24)=D
*_i64(a,uint32(n)+16)=D
*_i64(a,uint32(n)+8)=D
*_i64(a,uint32(n))=D
az=9843599
aA=ay
bg:bp=n+int32(uint32(aA)>>3)&28
d5= *_i32(a,uint32(bp))
bq=1
*_i32(a,uint32(bp))=int32(int64(d5)|int64(bq<<(uint(aA)%32)))
br=int32(*_u8(a,uint32(az)))
if br!=0{az=az+bq
aA=br
goto bg
}
bs=int32(*_u8(a,uint32(l)))
if bs==0{x=l
goto e
}
aB=l
aC=bs
bh:d6= *_i32(a,uint32(n+int32(uint32(aC)>>3)&28))
if int32(uint32(d6)>>(uint(aC)%32))&1!=0{x=aB
goto e
}
aD=aB+1
bt=int32(*_u8(a,uint32(aD)))
if bt!=0{aB=aD
aC=bt
goto bh
}
x=aD
goto e
aE:d3=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if d3!=0{goto bf
}
goto aF
aA:aE=0
bi:bw=aE+1
eg=int32(*_i8(a,uint32(aE+o)))
if eg<0{aE=bw
goto bi
}
bx=bw+o-1
if uint32(bx)<uint32(o){aK=E
goto n
}
aF=bx
bL=E
bj:e2=int64(*_u8(a,uint32(aF)))
bM=(bL|e2&127)<<7
by=aF-1
if uint32(o)<=uint32(by){aF=by
bL=bM
goto bj
}
aK=bM
goto n
aw:bE=bD-1
goto ax
ay:e3= *(*int64)(unsafe.Add(a,_consts[22]))
*_i64(a,uint32(b)+359)=e3
e4= *(*int64)(unsafe.Add(a,_consts[23]))
*_i64(a,uint32(b)+352)=e4
goto az
au:e5= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(b)+359)=e5
e6= *(*int64)(unsafe.Add(a,_consts[25]))
*_i64(a,uint32(b)+352)=e6
goto av
}
func Fn4431(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,bX,bY,bZ,e,R,b0,S,b1,b2,az,aA,b3,T,b4,U int32
var b5,aB,b6,b7,V,aC,aD,aE,b8,b9,r,W,aF,aG,aH,ca int32
var x,y,z,A,cb,cc,B,C,D,cd,h,E,ce,aI,aJ,cf int32
var cg,aK,ch,aL,aM,aN,l,F,ci,aO,cj,ck,cl,cm,J,cn int32
var aP,K,X,aQ,aR,Y,co,aS,Z,aa,aT,aU,aV,aW,aX,i int32
var aY,aZ,ab,cp,a0,ac,ad,a1,a2,ae,s,G,cq,a3,cr,cs int32
var ct,cu,L,cv,a4,N,a5,cw,b,n,a6,t,a7,d,cx,cy int32
var c,cz,cA,O,a8,a9,af,cB,cC,ba,P,ag,ah,cD,cE,cF int32
var cG,ai,cH,o,bb,cI,j,cJ,cK,bc,aj,bd,k,ak,cL,cM int32
var cN,cO,al,cP,be,bf,cQ,cR,bg,cS,bh,cT,cU,cV,bi,am int32
var cW,cX,cY,cZ,c0,c1,c2,bj,c3,bk,c4,c5,c6,bl,c7,bm int32
var c8,c9,da,bn,bo,db,bp,dc,dd,de,bq,df,br,dg,dh,di int32
var bs,H,an,ao,dj,dk,dl,dm,dn,do,bt,dp,dq,dr,ds,dt int32
var du,dv,dw,bu,dx,bv,dy,dz,bw,dA,bx,dB,by,dC,dD,bz int32
var bA,dE,bB,dF,dG,dH,bC,bD,dI,bE,dJ,bF,dK,bG,dL,dM int32
var dN,ap,bH,dO,bI,bJ,dP,dQ,dR,dS,dT,dU,bK,dV,bL,dW int32
var f,aq,ar,dX,bM,dY,as,dZ,d0,bN,bO,d1,d2,d3,d4,p int32
var d5,I,u,d6,d7,bP,d8,bQ,bR,d9,ea int32
var eb,ec,at,bS,bT,au,v,w,av,bU,bV,aw,Q,q,ax,ay int64
var bW,ed int64
_,_,_=c0,du,dT
g=0
bX=m.G0
bY=m.G4
if bX-bY<65536{goto p
}
bZ=m.G0
e=bZ-48
m.G0=e
R= *_i32(a,uint32(l0)+28)
if uint32(R-5)<=4294967292{goto q
}
S=l0+48
b1=int32(*_u8(a,uint32(l0)+56))
if b1==6{goto r
}
az=1
aA=Fn11520(m,S,az)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if aA!=0{T=aA
goto j
}
x=4
y=S
z=az
A=9
d:Fn11503(m,A,z,0,x,y)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
b:m.G0=e+48
return
p:base.Wasm_trap_unreachable()
for{}
c:D=Fn4414(m,B,4)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if D==0{goto b
}
*_i32(a,uint32(e)+20)=D
h=T+20
*_i32(a,uint32(e)+24)=h
E= *_i32(a,uint32(e)+28)
if C!=0{goto s
}
t:at= *_i64(a,uint32(e)+40)
if at<0{goto u
}
v=at
v:w=base.I64_extend_i32_u(E)
av= *_i64(a,uint32(e)+32)
if av<0{goto w
}
Q=av
x:if base.B2i32(Q!=0)&base.B2i32(uint64(v)<=uint64(w))==0{goto y
}
if uint64(w)<uint64(Q){goto z
}
q=Q
A:aI= *_i32(a,uint32(D)+44)
if aI!=0{goto B
}
ch= *_i32(a,uint32(D)+20)
aL=ch&7
if aL!=0{goto C
}
K=base.I32_wrap_i64(v)
X= *_i32(a,uint32(D)+16)
if X!=0{goto D
}
N=base.I32_wrap_i64(q)
a5=0
cw=m.G0
b=cw-272
m.G0=b
n=e+20
a6= *_i32(a,uint32(n)+8)
t=e+8
*_i64(a,uint32(t)+4)=0
*_i32(a,uint32(t))=23254548
a7= *_i32(a,uint32(n))
*_i32(a,uint32(t))=a7
d=Fn4749(m,23254624,a7,3543,b+256)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if d==0{p=a5
goto g
}
cy= *_i32(a,uint32(n))
c=Fn4749(m,cy,23254624,3544,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if c==0{goto E
}
O=b+256
a8= *_i32(a,uint32(n)+8)
if uint32(a8)<uint32(N){goto F
}
a9=N
G:af=a9+8
if af!=0{goto H
}
ba=g
I: *_i32(a,uint32(O)+8)=0
*_i32(a,uint32(O)+4)=af
*_i32(a,uint32(O))=ba
*_i32(a,uint32(O)+12)=64
P= *_i32(a,uint32(n)+4)
if uint32(K)<uint32(a6){goto J
}
ag=a6
K:if ag!=0{goto L
}
o=P
bb=P
M: *_i32(a,uint32(c)+24)=d
ed= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+16)=ed
cI= *_i32(a,uint32(n)+8)
j=b+60
Fn4751(m,d,j)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn4751(m,c,b)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
bc= *_i32(a,uint32(b)+264)
*_i32(a,uint32(b)+124)=bc
*_i32(a,uint32(b)+120)=o
aj=bb+cI
bd=aj-o
if uint32(N)<uint32(bd){goto N
}
k=bd
O:if 20<=uint32(k){goto P
}
bs=128
base.MemoryCopy(m,b+bs,b,bs)
H=o
h:if uint32(aj)<=uint32(H){goto i
}
an=b+188
ao=H
Q:dj=int32(*_u8(a,uint32(ao)))
dk= *_i32(a,uint32(c)+8)
dl=m.T0[dk].(func(*base.Module,int32,int32)int32)(m,dj,c)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if 0<=dl{goto R
}
bD= *_i32(a,uint32(b)+188)
if bD!=0{goto S
}
T:bE= *_i32(a,uint32(b)+128)
if bE==0{goto e
}
m.T0[bE].(func(*base.Module,int32))(m,b+128)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
e:Fn4750(m,c)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
Fn4750(m,d)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
ap=b+256
bH= *_i32(a,uint32(ap))
if bH!=0{goto U
}
V:bI=0
*_i32(a,uint32(ap)+8)=bI
*_i64(a,uint32(ap))=0
p=bI
g:m.G0=b+272
if p==0{goto b
}
d5= *_i32(a,uint32(p)+4)
I= *_i32(a,uint32(p)+8)
u=Fn11476(m,I,1,24)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if u==0{goto W
}
*_i32(a,uint32(u)+16)=I
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
bP=u+20
if I!=0{goto X
}
Y:d8=0
*_u8(a,uint32(I+bP))=uint8(d8)
bQ=u
bR=262
Z: *_i32(a,uint32(l1)+8)=bR
*_i32(a,uint32(l1))=bQ
d9= *_i32(a,uint32(p)+4)
Fn11415(m,d9)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto b
aa:cc= *_i32(a,uint32(W))
B=cc
C=r
goto c
q:Fn11502(m,2,4)
a=m.M
b0=m.ExcPending
if b0==0{x=g
y=g
z=g
A=1
goto d
}
a:return
j:b4= *_i32(a,uint32(T)+16)
*_i32(a,uint32(e)+28)=b4
U=l0- -64
b5=int32(*_u8(a,uint32(l0)+72))
if b5==4{goto ab
}
aB=2
b6=Fn11526(m,U,e+40,aB)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{goto k
}
x=g
y=U
z=aB
A=9
goto d
r:b2= *_i32(a,uint32(S))
T=b2
goto j
k:if R==2{goto ac
}
V=l0+80
aC=int32(*_u8(a,uint32(l0)+88))
if aC!=4{goto ad
}
ec= *_i64(a,uint32(V))
*_i64(a,uint32(e)+32)=ec
r=0
l:if R!=4{B=g
C=r
goto c
}
W=l0+96
aF=int32(*_u8(a,uint32(l0)+104))
if aF==6{goto aa
}
if aF==1{B=g
C=r
goto c
}
aG=4
aH=Fn11520(m,W,aG)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aH!=0{B=aH
C=r
goto c
}
x=5
y=W
z=aG
A=9
goto d
ab:eb= *_i64(a,uint32(U))
*_i64(a,uint32(e)+40)=eb
goto k
ac:B=g
C=1
goto c
ae:aE=3
b8=Fn11526(m,V,e+32,aE)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8==0{x=aD
y=V
z=aE
A=9
goto d
}
r=0
goto l
ad:aD=1
if aC!=aD{goto ae
}
*_i64(a,uint32(e)+32)=0
r=1
goto l
s: *_i64(a,uint32(e)+32)=base.I64_extend_i32_u(E)
goto t
u:bS=at+base.I64_extend_i32_u(E)
bT=0
if bT<bS{goto af
}
au=bT
ag: *_i64(a,uint32(e)+40)=au
v=au
goto v
af:au=bS
goto ag
w:bU=av-v+w
bV=0
if bV<bU{goto ah
}
aw=bV
ai: *_i64(a,uint32(e)+32)=aw
Q=aw
goto x
ah:aw=bU
goto ai
y: *_i32(a,uint32(l1)+8)=6
ce= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(l1))=ce
goto b
z: *_i64(a,uint32(e)+32)=w
q=w
goto A
B:aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,base.I32_wrap_i64(v),base.I32_wrap_i64(q),E+h)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l1))=aJ
cg= *_i32(a,uint32(aJ)+4)
if cg&64!=0{goto aj
}
aK=262
ak: *_i32(a,uint32(l1)+8)=aK
goto b
aj:aK=6
goto ak
C:aM=0-aL
ax=v&base.I64_extend_i32_u(aM)
*_i64(a,uint32(e)+40)=ax
aN=h+base.I32_wrap_i64(ax)
ay=w-ax
if ay<q{goto al
}
bW=q
am:l=base.I32_wrap_i64(bW)&aM
if 2<=uint32(l){goto an
}
if l==0{goto ao
}
cl=int32(*_u8(a,uint32(aN)))
cm= *_i32(a,uint32(cl<<2)+uint32(_consts[27]))
J=cm
m: *_i32(a,uint32(l1))=J
cn= *_i32(a,uint32(J)+4)
if cn&64!=0{goto ap
}
aP=262
aq: *_i32(a,uint32(l1)+8)=aP
goto b
al: *_i64(a,uint32(e)+32)=ay
bW=ay
goto am
an:F=Fn11465(m,l,1,24)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(F)+16)=l
*_i64(a,uint32(F)+8)=0
*_i64(a,uint32(F))=94489280513
aO=F+20
if l!=0{goto ar
}
as:cj=0
*_u8(a,uint32(l+aO))=uint8(cj)
J=F
goto m
ar:base.MemoryCopy(m,aO,aN,l)
goto as
ao:ck= *(*int32)(unsafe.Add(a,_consts[26]))
J=ck
goto m
ap:aP=6
goto aq
D:aQ=h+K
aR=0
if aR<K{goto at
}
aa=h
aT=aR
au:aU=E+h
aV=0
aW=aV-aT
if uint32(aQ)<uint32(aa){goto av
}
aX=aV
aw:i=aa+aX
if uint64(q)<uint64(base.I64_extend_i32_u(aU-i)){goto ax
}
ae=aU
ay:s=ae-i
if 2<=uint32(s){goto az
}
if ae==i{goto aA
}
ct=int32(*_u8(a,uint32(i)))
cu= *_i32(a,uint32(ct<<2)+uint32(_consts[27]))
L=cu
n: *_i32(a,uint32(l1))=L
cv= *_i32(a,uint32(L)+4)
if cv&64!=0{goto aB
}
a4=262
aC: *_i32(a,uint32(l1)+8)=a4
goto b
at:Y=h
aD:co=int32(*_u8(a,uint32(Y)))
aS=int32(*_u8(a,uint32(X+co)))
Z=Y+aS
if uint32(Z)<uint32(aQ){Y=Z
goto aD
}
aa=Z
aT=aS
goto au
av:aX=aW
goto aw
ax:aY=base.I32_wrap_i64(q)
aZ=i+aY
if 0<aY{goto aE
}
ad=i
a1=aW
aF:if uint32(aZ)<uint32(ad){goto aG
}
a2=0
aH:ae=a2+ad
goto ay
aE:ab=i
aI:cp=int32(*_u8(a,uint32(ab)))
a0=int32(*_u8(a,uint32(X+cp)))
ac=ab+a0
if uint32(ac)<uint32(aZ){ab=ac
goto aI
}
ad=ac
a1=0-a0
goto aF
aG:a2=a1
goto aH
az:G=Fn11465(m,s,1,24)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(G)+16)=s
*_i64(a,uint32(G)+8)=0
*_i64(a,uint32(G))=94489280513
a3=G+20
if s!=0{goto aJ
}
aK:cr=0
*_u8(a,uint32(s+a3))=uint8(cr)
L=G
goto n
aJ:base.MemoryCopy(m,a3,i,s)
goto aK
aA:cs= *(*int32)(unsafe.Add(a,_consts[26]))
L=cs
goto n
aB:a4=6
goto aC
E:Fn4750(m,d)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
p=a5
goto g
F:a9=a8
goto G
H:cB=Fn11462(m,af)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
ba=cB
goto I
i: *_i32(a,uint32(d)+44)=0
dS= *_i32(a,uint32(c)+12)
dT=m.T0[dS].(func(*base.Module,int32)int32)(m,c)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bK= *_i32(a,uint32(b)+188)
if bK!=0{goto aL
}
aM:bL= *_i32(a,uint32(b)+128)
if bL!=0{goto aN
}
aO:f=b+256
aq= *_i32(a,uint32(f)+8)
*_i32(a,uint32(t)+8)=aq
ar= *_i32(a,uint32(f)+4)
if uint32(aq)<uint32(ar){goto aP
}
bM= *_i32(a,uint32(f)+12)
if uint32(bM^-1)<uint32(ar){goto o
}
dY= *_i32(a,uint32(f))
as=Fn11479(m,dY,1,ar+bM,0)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if as==0{goto o
}
*_i32(a,uint32(f))=as
d0= *_i32(a,uint32(f)+8)
bN=as
bO=d0
aQ:d1=0
*_u8(a,uint32(bN+bO))=uint8(d1)
o: *_i64(a,uint32(f)+4)=0
d2= *_i32(a,uint32(f))
*_i32(a,uint32(t)+4)=d2
*_i32(a,uint32(f))=0
Fn4750(m,c)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn4750(m,d)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
p=t
goto g
f:bJ= *_i32(a,uint32(c))
if bJ!=0{goto aR
}
aS:Fn4751(m,an,d)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
Fn4751(m,b+128,c)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto i
J:ag=K
goto K
L:ah=P
aT:cD=int32(*_u8(a,uint32(ah)))
cE= *_i32(a,uint32(c)+8)
cF=m.T0[cE].(func(*base.Module,int32,int32)int32)(m,cD,c)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF<0{goto e
}
ai=ah+1
if uint32(ai)<uint32(P+ag){ah=ai
goto aT
}
cH= *_i32(a,uint32(n)+4)
o=ai
bb=cH
goto M
aU:bF= *_i32(a,uint32(b)+60)
if bF!=0{goto aV
}
aW:bG= *_i32(a,uint32(b))
if bG==0{goto e
}
m.T0[bG].(func(*base.Module,int32))(m,b)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto e
N:k=N
goto O
P:if 21<=k{goto aX
}
be=o
bf=bc
aY:if uint32(k)<uint32(bf){goto aZ
}
am=b+188
Fn4751(m,d,am)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn4751(m,c,b+128)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i32(a,uint32(b)+248)=be
cY= *_i32(a,uint32(b)+264)
*_i32(a,uint32(b)+252)=cY
cZ= *_i32(a,uint32(c)+12)
c0=m.T0[cZ].(func(*base.Module,int32)int32)(m,c)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(b)+264)
if uint32(k)<uint32(c2){goto a0
}
bo= *_i32(a,uint32(b)+60)
if bo!=0{goto a1
}
a2:bp= *_i32(a,uint32(b))
if bp!=0{goto a3
}
a4:dd= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+264)=dd
de= *_i32(a,uint32(b)+248)
bq= *_i32(a,uint32(d))
if bq!=0{goto a5
}
a6:br= *_i32(a,uint32(c))
if br!=0{goto a7
}
a8:Fn4751(m,am,d)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn4751(m,b+128,c)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
H=de
goto h
aX:ak=o
a9:cL=int32(*_u8(a,uint32(ak)))
cM= *_i32(a,uint32(c)+8)
cN=m.T0[cM].(func(*base.Module,int32,int32)int32)(m,cL,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN<0{goto aU
}
al=ak+1
if uint32(al)<uint32(o+k-20){ak=al
goto a9
}
cP= *_i32(a,uint32(b)+264)
be=al
bf=cP
goto aY
aZ:cQ= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+264)=cQ
cR= *_i32(a,uint32(b)+120)
bg= *_i32(a,uint32(d))
if bg!=0{goto ba
}
bb:bh= *_i32(a,uint32(c))
if bh!=0{goto bc
}
bd:Fn4751(m,j,d)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn4751(m,b,c)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
bi=128
base.MemoryCopy(m,b+bi,b,bi)
H=cR
goto h
ba:m.T0[bg].(func(*base.Module,int32))(m,d)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto bb
bc:m.T0[bh].(func(*base.Module,int32))(m,c)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto bd
a0:bj= *_i32(a,uint32(b)+188)
if bj!=0{goto be
}
bf:bk= *_i32(a,uint32(b)+128)
if bk!=0{goto bg
}
bh:c5= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+264)=c5
c6= *_i32(a,uint32(b)+120)
bl= *_i32(a,uint32(d))
if bl!=0{goto bi
}
bj:bm= *_i32(a,uint32(c))
if bm!=0{goto bk
}
bl:Fn4751(m,j,d)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn4751(m,b,c)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bn=128
base.MemoryCopy(m,b+bn,b,bn)
H=c6
goto h
be:m.T0[bj].(func(*base.Module,int32))(m,am)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto bf
bg:m.T0[bk].(func(*base.Module,int32))(m,b+128)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto bh
bi:m.T0[bl].(func(*base.Module,int32))(m,d)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto bj
bk:m.T0[bm].(func(*base.Module,int32))(m,c)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto bl
a1:m.T0[bo].(func(*base.Module,int32))(m,j)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto a2
a3:m.T0[bp].(func(*base.Module,int32))(m,b)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto a4
a5:m.T0[bq].(func(*base.Module,int32))(m,d)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto a6
a7:m.T0[br].(func(*base.Module,int32))(m,c)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto a8
R:dn= *_i32(a,uint32(b)+264)
if uint32(k)<uint32(dn){goto bm
}
Fn4751(m,d,j)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
Fn4751(m,c,b)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
*_i32(a,uint32(b)+120)=ao+1
ds= *_i32(a,uint32(b)+264)
*_i32(a,uint32(b)+124)=ds
dt= *_i32(a,uint32(c)+12)
du=m.T0[dt].(func(*base.Module,int32)int32)(m,c)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *_i32(a,uint32(b)+264)
if uint32(k)<uint32(dw){goto bn
}
bx= *_i32(a,uint32(b)+188)
if bx!=0{goto bo
}
bp:by= *_i32(a,uint32(b)+128)
if by!=0{goto bq
}
br:dD= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+264)=dD
bz= *_i32(a,uint32(b)+120)
bA= *_i32(a,uint32(d))
if bA!=0{goto bs
}
bt:bB= *_i32(a,uint32(c))
if bB!=0{goto bu
}
bv:Fn4751(m,j,d)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn4751(m,b,c)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bC=128
base.MemoryCopy(m,b+bC,b,bC)
if uint32(bz)<uint32(aj){ao=bz
goto Q
}
goto i
bm:do= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+264)=do
bt= *_i32(a,uint32(d))
if bt==0{goto f
}
m.T0[bt].(func(*base.Module,int32))(m,d)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto f
bn:bu= *_i32(a,uint32(b)+60)
if bu!=0{goto bw
}
bx:bv= *_i32(a,uint32(b))
if bv!=0{goto by
}
bz:dz= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+264)=dz
bw= *_i32(a,uint32(d))
if bw==0{goto f
}
m.T0[bw].(func(*base.Module,int32))(m,d)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto f
bw:m.T0[bu].(func(*base.Module,int32))(m,j)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto bx
by:m.T0[bv].(func(*base.Module,int32))(m,b)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto bz
bo:m.T0[bx].(func(*base.Module,int32))(m,an)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
goto bp
bq:m.T0[by].(func(*base.Module,int32))(m,b+128)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto br
bs:m.T0[bA].(func(*base.Module,int32))(m,d)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto bt
bu:m.T0[bB].(func(*base.Module,int32))(m,c)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto bv
S:m.T0[bD].(func(*base.Module,int32))(m,an)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto T
aV:m.T0[bF].(func(*base.Module,int32))(m,j)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto aW
U:Fn11415(m,bH)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto V
aR:m.T0[bJ].(func(*base.Module,int32))(m,c)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto aS
aL:m.T0[bK].(func(*base.Module,int32))(m,b+188)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto aM
aN:m.T0[bL].(func(*base.Module,int32))(m,b+128)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto aO
aP:dX= *_i32(a,uint32(f))
bN=dX
bO=aq
goto aQ
W:d7= *(*int32)(unsafe.Add(a,_consts[26]))
bQ=d7
bR=6
goto Z
X:base.MemoryCopy(m,bP,d5,I)
goto Y
}
func Fn4884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,cM,l,aX,aY,aZ,a0,a1,S,au,av,y,c,G,r,k int32
var x,P,a2,a3,cN,ah,a4,Q,a5,cO,a6,cP,a7,cQ,a8,a9 int32
var ba,aw,bb,bc,ai,bd,cR,cS,cT,be,aj,bf,cU,cV,bg,cW int32
var H,I,bh,bi,bj,bk,C,ax,ay,ad,d,az,bl,aA,b,ae int32
var bm,aB,bn,e,p,J,bo,aC,bp,bq,cX,br,bs,cY,aD,cZ int32
var bt,c0,bu,bv,bw,bx,c1,by,aE,bz,bA,c2,bB,bC,c3,bD int32
var c4,bE,c5,bF,bG,bH,bI,c6,bJ,aF,bK,bL,c7,bM,bN,c8 int32
var aG,aH,c9,aI,bO,aJ,aK,bP,aL,bQ,bR,ak,bS,aM,al,bT int32
var aN,bU,aO,bV,aP,bW,am,bX,da,aQ,aR,bY,bZ,an,b0,db int32
var aS,ao,b1,b2,ap,b3,dc,aT,aU,b4,b5,aq,b6,dd,b7,aV int32
var ar,b8,b9,as,ca,de,cb,u,v,w,T,U,V,W,X,Y int32
var df,Z,aa,af,R,ab,cc,dg,at,ac,cd,dh,ce,cf,di,q int32
var s,t,n,o,aW,K,z,cg,dj,dk,ch,dl,dm,ci,dn,do int32
var dp,cj,dq,dr,ck,cl,cm,ds,cn,co,D,A,E,B,F,cp int32
var cq,f,g,h,i,j int32
var L,cr,cs,ct,cu,cv,cw,cx,N,cy,cz,cA,cB,cC,cD,cE int64
var O,cF,cG,cH,cI,cJ,cK,cL int64
ag=0
cM=m.G0
l=cM-16
m.G0=l
aX= *_i32(a,uint32(l0)+uint32(_consts[28]))
aY= *_i32(a,uint32(l0)+uint32(_consts[29]))
aZ= *_i32(a,uint32(l0)+uint32(_consts[30]))
a0= *_i32(a,uint32(l3))
*_i32(a,uint32(l)+12)=ag
a1=l1+a0
if l2==a0{goto o
}
S=l0+8252
au=l1+l2
av=aY
y=ag
c=aX
G=ag
r=aZ
k=a1
p:if av!=0{goto q
}
x=int32(*_u8(a,uint32(k)))
P=base.I32_extend8_s(x)
switch x-128{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto r
case 16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto s
case 32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63:goto t
case 64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95:goto u
case 96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127:goto v
default:}
if 0<=P{goto w
}
f= -1
g=0
h=c
i=r
j=k
a: *_i32(a,uint32(l0)+uint32(_consts[28]))=h
*_i32(a,uint32(l0)+uint32(_consts[30]))=i
*_i32(a,uint32(l0)+uint32(_consts[29]))=g
*_i32(a,uint32(l3))=j-l1
m.G0=l+16
return f
o:f=ag
g=aY
h=aX
i=aZ
j=a1
goto a
x:cq=0
f=cq
g=cq
h=A
i=B
j=au
goto a
e:cp=F+1
if cp!=au{av=0
y=D
c=A
G=E
r=B
k=cp
goto p
}
goto x
c:if c!=0{goto y
}
ds= *_i32(a,uint32(l)+12)
cn=ds
z: *_i32(a,uint32(l0)+uint32(_consts[31]))=cn
co=1
f=co
g=q
h=0
i=n
j=o+co
goto a
w:ce=0
cf=Fn4900(m,l0,P&255,l+12)
a=m.M
di=m.ExcPending
if di!=0{goto b
}
if cf<0{f=cf
g=ce
h=c
i=r
j=k
goto a
}
q=ce
s=y
t=G
n=r
o=k
goto c
k:f= -2
g=0
h=c
i=r
j=k
goto a
i:cd=Fn4909(m,l0,d,ac,l+12)
a=m.M
dh=m.ExcPending
if dh!=0{goto b
}
if 0<=cd{q=C
s=d
t=at
n=ac
o=e
goto c
}
f=cd
g=C
h=c
i=ac
j=e
goto a
h:cc=Fn4909(m,l0,aa,R,l+12)
a=m.M
dg=m.ExcPending
if dg!=0{goto b
}
if 0<=cc{q=Z
s=aa
t=af
n=R
o=ab
goto c
}
f=cc
g=Z
h=c
i=R
j=ab
goto a
g:df= *_i32(a,uint32(T))
*_i32(a,uint32(l)+12)=df
q=U
s=V
t=W
n=X
o=Y
goto c
l:ax=bh
ad=bk
az=bi
aA=bj
ae=r
aB=k
C=ax
ay=ad
d=az
bl=aA
b=ae
bm=aB
m:if ay==0{goto A
}
if uint32(au-d)<uint32(b){goto B
}
e=d+b-1
p=2
J=34
switch C-4{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8:goto K
case 9:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 13:goto P
case 14:goto Q
case 15:goto R
case 16:u=J
v=p
w=b
goto d
case 17:goto S
case 18:goto T
case 19:goto U
case 20:goto V
case 21:goto W
case 22:goto X
case 23:goto Y
case 24:goto Z
case 25:goto aa
case 26:goto ab
case 27:goto ac
case 28:Z=C
aa=d
af=p
R=b
ab=e
goto h
case 29:at=p
ac=b
goto i
case 30:bW=p
am=b
goto n
default:f= -1
g=C
h=c
i=b
j=e
goto a
}
q:bh=av
bi=k
bj=G
bk=1
goto l
f:bh=H
bi=y
bj=I
bk=0
goto l
ad:H=x&31
I=int32(1)<<(uint(x&3)%32)
goto f
r:if 1023<uint32(c){goto k
}
be=0
aj=S+c<<4
bf=Fn4914(m,l0,P&15,aj)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
if bf<0{f=bf
g=be
h=c
i=r
j=k
goto a
}
cV=int32(*_u8(a,uint32(k)))
if cV&15==0{goto ae
}
bg=1
*_i32(a,uint32(aj)+8)=bg
cW=int32(*_u8(a,uint32(k)))
*_i32(a,uint32(aj)+4)=cW&15
D=y
A=c+bg
E=G
B=r
F=k
goto e
s:if 1023<uint32(c){goto k
}
bc=0
ai=S+c<<4
bd=Fn4911(m,l0,P&15,ai)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
if bd<0{f=bd
g=bc
h=c
i=r
j=k
goto a
}
cS=int32(*_u8(a,uint32(k)))
if cS&15==0{goto af
}
*_i32(a,uint32(ai)+8)=0
cT=int32(*_u8(a,uint32(k)))
*_i32(a,uint32(ai)+4)=cT&15
D=y
A=c+1
E=G
B=r
F=k
goto e
t:aw=P&31
if aw==0{goto ag
}
H=32
I=aw
goto f
u:ah=17
a4=34
Q=0
switch x-192{case 0:goto ah
default:f= -1
g=Q
h=c
i=r
j=k
goto a
case 2:goto ai
case 3:goto aj
case 4,5,6:goto ad
case 7,8,9:goto ak
case 10,11,12,13,14,15,16,17,18,19:goto al
case 20,21,22,23:goto am
case 24:H=a4
I=ah
goto f
case 25,26,27:goto an
case 28,29,30,31:goto ao
}
v:a2=0
a3=Fn4902(m,l0,P,l+12)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
if 0<=a3{q=a2
s=y
t=G
n=r
o=k
goto c
}
f=a3
g=a2
h=c
i=r
j=k
goto a
b:return 0
ao:H=x&31
I=int32(2)<<(uint(x&1)%32)
goto f
an:ba=1
H=x&31
I=ba<<(uint(x&3-ba)%32)
goto f
am:a9=1
H=a4
I=int32(int64(a9<<(uint(P&3)%32))+int64(a9))
goto f
al:H=x&31
I=int32(1)<<(uint(x&3)%32)
goto f
ak:a8=1
H=x&31
I=a8<<(uint((x+a8)&3)%32)
goto f
aj:a7=Fn4907(m,l0,l+12)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
if 0<=a7{q=Q
s=y
t=ah
n=r
o=k
goto c
}
f=a7
g=Q
h=c
i=r
j=k
goto a
ai:a6=Fn4908(m,l0,l+12)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
if 0<=a6{q=Q
s=y
t=ah
n=r
o=k
goto c
}
f=a6
g=Q
h=c
i=r
j=k
goto a
ah:a5=Fn4906(m,l0,l+12)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
if 0<=a5{q=Q
s=y
t=ah
n=r
o=k
goto c
}
f=a5
g=Q
h=c
i=r
j=k
goto a
ag:bb=0
Z=bb
aa=y
af=aw
R=bb
ab=k
goto h
af:T=ai
U=bc
V=y
W=G
X=r
Y=k
goto g
ae:T=aj
U=be
V=y
W=G
X=r
Y=k
goto g
A:bn=1
ad=bn
az=bm+bn
ae=bl
ay=ad
d=az
b=ae
goto m
B:f=0
g=C
h=c
i=b
j=d
goto a
d:ax=u
ad=0
aA=v
ae=w
aB=e
C=ax
ay=ad
bl=aA
b=ae
bm=aB
goto m
ac:aV=31
if 1023<uint32(c){goto ap
}
ar= *_i32(a,uint32(d))
b8=8
b9=int32(uint32((ar^base.I32_rotr(ar,int32(16)))&-16711936)>>(uint(b8)%32))^base.I32_rotr(ar,b8)
as=S+c<<4
ca=Fn4914(m,l0,b9,as)
a=m.M
de=m.ExcPending
if de!=0{goto b
}
if ca<0{f=ca
g=aV
h=c
i=b
j=e
goto a
}
if ar==0{goto aq
}
*_i32(a,uint32(as)+4)=b9
cb=1
*_i32(a,uint32(as)+8)=cb
D=d
A=c+cb
E=p
B=b
F=e
goto e
ab:aT=30
if 1023<uint32(c){goto ar
}
aU=int32(*_u16(a,uint32(d)))
b4=8
b5=(aU<<(uint(b4)%32)|int32(uint32(aU)>>(uint(b4)%32)))&65535
aq=S+c<<4
b6=Fn4914(m,l0,b5,aq)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
if b6<0{f=b6
g=aT
h=c
i=b
j=e
goto a
}
if aU==0{goto as
}
*_i32(a,uint32(aq)+4)=b5
b7=1
*_i32(a,uint32(aq)+8)=b7
D=d
A=c+b7
E=p
B=b
F=e
goto e
aa:aS=29
if 1023<uint32(c){goto at
}
ao= *_i32(a,uint32(d))
b1=8
b2=int32(uint32((ao^base.I32_rotr(ao,int32(16)))&-16711936)>>(uint(b1)%32))^base.I32_rotr(ao,b1)
ap=S+c<<4
b3=Fn4911(m,l0,b2,ap)
a=m.M
dc=m.ExcPending
if dc!=0{goto b
}
if b3<0{f=b3
g=aS
h=c
i=b
j=e
goto a
}
if ao==0{goto au
}
*_i32(a,uint32(ap)+4)=b2
*_i32(a,uint32(ap)+8)=0
D=d
A=c+1
E=p
B=b
F=e
goto e
Z:aQ=28
if 1023<uint32(c){goto av
}
aR=int32(*_u16(a,uint32(d)))
bY=8
bZ=(aR<<(uint(bY)%32)|int32(uint32(aR)>>(uint(bY)%32)))&65535
an=S+c<<4
b0=Fn4911(m,l0,bZ,an)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
if b0<0{f=b0
g=aQ
h=c
i=b
j=e
goto a
}
if aR==0{goto aw
}
*_i32(a,uint32(an)+4)=bZ
*_i32(a,uint32(an)+8)=0
D=d
A=c+1
E=p
B=b
F=e
goto e
ax:Z=26
aa=d
af=p
R=aJ
ab=e
goto h
n:bX=Fn4910(m,l0,d,am,l+12)
a=m.M
da=m.ExcPending
if da!=0{goto b
}
if 0<=bX{q=C
s=d
t=bW
n=am
o=e
goto c
}
f=bX
g=C
h=c
i=am
j=e
goto a
H:bU=0
aO= *_i32(a,uint32(d))
bV=8
aP=int32(uint32((aO^base.I32_rotr(aO,int32(16)))&-16711936)>>(uint(bV)%32))^base.I32_rotr(aO,bV)+1
if aP!=0{u=J
v=aP
w=bU
goto d
}
bW=aP
am=bU
goto n
E:al= *_i32(a,uint32(d))
bT=8
aN=int32(uint32((al^base.I32_rotr(al,int32(16)))&-16711936)>>(uint(bT)%32))^base.I32_rotr(al,bT)
if al!=0{u=33
v=aN
w=b
goto d
}
at=aN
ac=aN
goto i
Y:ak= *_i32(a,uint32(d))
bS=8
aM=int32(uint32((ak^base.I32_rotr(ak,int32(16)))&-16711936)>>(uint(bS)%32))^base.I32_rotr(ak,bS)
if ak!=0{goto ay
}
Z=27
aa=d
af=p
R=aM
ab=e
goto h
G:bQ=int32(*_u16(a,uint32(d)))
bR=8
u=J
v=(bQ<<(uint(bR)%32)|int32(uint32(bQ)>>(uint(bR)%32)))&65535+1
w=b
goto d
D:aK=int32(*_u16(a,uint32(d)))
bP=8
aL=(aK<<(uint(bP)%32)|int32(uint32(aK)>>(uint(bP)%32)))&65535
if aK!=0{u=33
v=aL
w=b
goto d
}
at=aL
ac=aL
goto i
X:aI=int32(*_u16(a,uint32(d)))
bO=8
aJ=(aI<<(uint(bO)%32)|int32(uint32(aI)>>(uint(bO)%32)))&65535
if aI==0{goto ax
}
u=32
v=aJ
w=aJ
goto d
F:c9=int32(*_u8(a,uint32(d)))
u=J
v=c9+1
w=b
goto d
C:aH=int32(*_u8(a,uint32(d)))
if aH==0{goto az
}
u=33
v=aH
w=b
goto d
W:aG=int32(*_u8(a,uint32(d)))
if aG==0{goto aA
}
u=32
v=aG
w=b
goto d
V:u=J
v=17
w=b
goto d
U:u=J
v=9
w=b
goto d
T:u=J
v=5
w=b
goto d
S:u=J
v=3
w=b
goto d
R:bM=19
O= *_i64(a,uint32(d))
cF=56
cG=65280
cH=40
cI=16711680
cJ=24
cK=4278190080
cL=8
bN=Fn4903(m,l0,O<<(uint(cF)%64)|O&cG<<(uint(cH)%64)|(O&cI<<(uint(cJ)%64)|O&cK<<(uint(cL)%64))|(int64(uint64(O)>>(uint(cL)%64))&cK|int64(uint64(O)>>(uint(cJ)%64))&cI|(int64(uint64(O)>>(uint(cH)%64))&cG|int64(uint64(O)>>(uint(cF)%64)))),l+12)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
if 0<=bN{q=bM
s=d
t=p
n=b
o=e
goto c
}
f=bN
g=bM
h=c
i=b
j=e
goto a
Q:bJ=18
aF= *_i32(a,uint32(d))
bK=8
bL=Fn4902(m,l0,int32(uint32((aF^base.I32_rotr(aF,int32(16)))&-16711936)>>(uint(bK)%32))^base.I32_rotr(aF,bK),l+12)
a=m.M
c7=m.ExcPending
if c7!=0{goto b
}
if 0<=bL{q=bJ
s=d
t=p
n=b
o=e
goto c
}
f=bL
g=bJ
h=c
i=b
j=e
goto a
P:bF=17
bG=int32(*_u16(a,uint32(d)))
bH=8
bI=Fn4902(m,l0,base.I32_extend16_s(bG<<(uint(bH)%32)|int32(uint32(bG)>>(uint(bH)%32))),l+12)
a=m.M
c6=m.ExcPending
if c6!=0{goto b
}
if 0<=bI{q=bF
s=d
t=p
n=b
o=e
goto c
}
f=bI
g=bF
h=c
i=b
j=e
goto a
O:bD=16
c4=int32(*_i8(a,uint32(d)))
bE=Fn4902(m,l0,c4,l+12)
a=m.M
c5=m.ExcPending
if c5!=0{goto b
}
if 0<=bE{q=bD
s=d
t=p
n=b
o=e
goto c
}
f=bE
g=bD
h=c
i=b
j=e
goto a
N:bB=15
N= *_i64(a,uint32(d))
cy=56
cz=65280
cA=40
cB=16711680
cC=24
cD=4278190080
cE=8
bC=Fn4901(m,l0,N<<(uint(cy)%64)|N&cz<<(uint(cA)%64)|(N&cB<<(uint(cC)%64)|N&cD<<(uint(cE)%64))|(int64(uint64(N)>>(uint(cE)%64))&cD|int64(uint64(N)>>(uint(cC)%64))&cB|(int64(uint64(N)>>(uint(cA)%64))&cz|int64(uint64(N)>>(uint(cy)%64)))),l+12)
a=m.M
c3=m.ExcPending
if c3!=0{goto b
}
if 0<=bC{q=bB
s=d
t=p
n=b
o=e
goto c
}
f=bC
g=bB
h=c
i=b
j=e
goto a
M:by=14
aE= *_i32(a,uint32(d))
bz=8
bA=Fn4900(m,l0,int32(uint32((aE^base.I32_rotr(aE,int32(16)))&-16711936)>>(uint(bz)%32))^base.I32_rotr(aE,bz),l+12)
a=m.M
c2=m.ExcPending
if c2!=0{goto b
}
if 0<=bA{q=by
s=d
t=p
n=b
o=e
goto c
}
f=bA
g=by
h=c
i=b
j=e
goto a
L:bu=13
bv=int32(*_u16(a,uint32(d)))
bw=8
bx=Fn4900(m,l0,(bv<<(uint(bw)%32)|int32(uint32(bv)>>(uint(bw)%32)))&65535,l+12)
a=m.M
c1=m.ExcPending
if c1!=0{goto b
}
if 0<=bx{q=bu
s=d
t=p
n=b
o=e
goto c
}
f=bx
g=bu
h=c
i=b
j=e
goto a
K:aD=12
cZ=int32(*_u8(a,uint32(d)))
bt=Fn4900(m,l0,cZ,l+aD)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
if 0<=bt{q=aD
s=d
t=p
n=b
o=e
goto c
}
f=bt
g=aD
h=c
i=b
j=e
goto a
J:br=11
L= *_i64(a,uint32(d))
cr=56
cs=65280
ct=40
cu=16711680
cv=24
cw=4278190080
cx=8
bs=Fn4905(m,l0,base.F64_reinterpret_i64(L<<(uint(cr)%64)|L&cs<<(uint(ct)%64)|(L&cu<<(uint(cv)%64)|L&cw<<(uint(cx)%64))|(int64(uint64(L)>>(uint(cx)%64))&cw|int64(uint64(L)>>(uint(cv)%64))&cu|(int64(uint64(L)>>(uint(ct)%64))&cs|int64(uint64(L)>>(uint(cr)%64))))),l+12)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
if 0<=bs{q=br
s=d
t=p
n=b
o=e
goto c
}
f=bs
g=br
h=c
i=b
j=e
goto a
I:bo=10
aC= *_i32(a,uint32(d))
bp=8
bq=Fn4904(m,l0,base.F32_reinterpret_i32(int32(uint32((aC^base.I32_rotr(aC,int32(16)))&-16711936)>>(uint(bp)%32))^base.I32_rotr(aC,bp)),l+12)
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
if 0<=bq{q=bo
s=d
t=p
n=b
o=e
goto c
}
f=bq
g=bo
h=c
i=b
j=e
goto a
aA:Z=25
aa=d
af=aG
R=0
ab=e
goto h
az:at=aH
ac=0
goto i
ay:u=32
v=aM
w=aM
goto d
av:f= -2
g=aQ
h=c
i=b
j=e
goto a
aw:T=an
U=aQ
V=d
W=p
X=b
Y=e
goto g
at:f= -2
g=aS
h=c
i=b
j=e
goto a
au:T=ap
U=aS
V=d
W=p
X=b
Y=e
goto g
ar:f= -2
g=aT
h=c
i=b
j=e
goto a
as:T=aq
U=aT
V=d
W=p
X=b
Y=e
goto g
ap:f= -2
g=aV
h=c
i=b
j=e
goto a
aq:T=as
U=aV
V=d
W=p
X=b
Y=e
goto g
y:aW=c<<4
K=c
aB:z=l0+aW
cg=z+8236
dj= *_i32(a,uint32(z)+uint32(_consts[30]))
switch dj{case 0:goto aC
case 1:goto aD
case 2:goto aE
default:f= -1
g=q
h=K
i=n
j=o
goto a
}
aF:cn=cl
goto z
j:cl= *_i32(a,uint32(z)+uint32(_consts[32]))
*_i32(a,uint32(l)+12)=cl
cm=K-1
if cm!=0{aW=aW-16
K=cm
goto aB
}
goto aF
aE:do= *_i32(a,uint32(z)+uint32(_consts[28]))
dp= *_i32(a,uint32(l)+12)
cj=Fn4915(m,l0,cg,do,dp)
a=m.M
dq=m.ExcPending
if dq!=0{goto b
}
if cj<0{f=cj
g=q
h=K
i=n
j=o
goto a
}
dr= *_i32(a,uint32(z)+uint32(_consts[29]))
ck=dr-1
*_i32(a,uint32(z)+uint32(_consts[29]))=ck
if ck==0{goto j
}
*_i32(a,uint32(z)+uint32(_consts[30]))=1
D=s
A=K
E=t
B=n
F=o
goto e
aD:dn= *_i32(a,uint32(l)+12)
*_i32(a,uint32(z)+uint32(_consts[28]))=dn
*_i32(a,uint32(z)+uint32(_consts[30]))=2
D=s
A=K
E=t
B=n
F=o
goto e
aC:dk= *_i32(a,uint32(l)+12)
ch=Fn4912(m,l0,cg,dk)
a=m.M
dl=m.ExcPending
if dl!=0{goto b
}
if ch<0{f=ch
g=q
h=K
i=n
j=o
goto a
}
dm= *_i32(a,uint32(z)+uint32(_consts[29]))
ci=dm-1
*_i32(a,uint32(z)+uint32(_consts[29]))=ci
if ci!=0{D=s
A=K
E=t
B=n
F=o
goto e
}
goto j
goto j
}
func Fn6045(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bq,o,br,b,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,d int32
var aH,aI,aJ,x,c,i,e,f,g,h,aK,y,aL,bs,z,bt int32
var A,bu,B,bv,bw,bx,by,C,aM,bz,bA,D,bB,E,bC,F int32
var bD,bE,bF,bG,G,aN,bH,bI,H,bJ,I,bK,J,bL,bM,bN int32
var bO,K,aO,bP,bQ,L,bR,N,bS,O,bT,bU,bV,bW,P,aP int32
var bX,bY,Q,aQ,R,bZ,S,b0,b1,b2,aR,b3,aS,aT,aU,aV int32
var b4,b5,b6,aW,u,T,aX,U,b7,V,b8,b9,aY,ca,aZ,a0 int32
var a1,cb,W,cc,X,cd,Y,ce,cf,cg,ch,Z,a2,ci,aa,cj int32
var ab,ck,ac,cl,cm,cn,co,ad,a3,cp,cq,ae,cr,af,cs,ag int32
var ct,cu,cv,cw,a4,ah,cx,cy,a5,a6,a7,a8,a9,cz,q,ai int32
var cA,cB,cC,cD,ba,bb,cE,cF,cG,cH,cI,aj,cJ,ak,cK,al int32
var cL,cM,cN,cO,am,bc,cP,an,cQ,ao,cR,ap,cS,aq,cT,cU int32
var cV,ar,bd,cW,cX,v,w,be,bf,bg,as,at,cY,j,p,cZ int32
var c0,c1,bh,c2,t,c3,c4,c5,r,c6,c7,bi,bj,au,bk,bl int32
var c8,av,c9,da,db,dc,dd,de,df,k,l,n,dg,bm,bn,bo int32
var bp,dh,di,s int32
var dj int64
_,_,_,_,_,_,_,_,_,_,_,_,_=bw,bE,bM,bU,b1,b8,cf,cm,cu,cC,cF,cM,cT
bq=l1
o=0
br=m.G0
b=br-224
m.G0=b
aw= -1
ax=o
ay=o
az=o
aA=o
aB=o
aC=o
aD=o
aE=o
i:if aw!=1{goto j
}
d=ax
aH=az
aI=aA
aJ=1
k:x=aJ
c=ay
i=aH
e=aI
f=aB
g=aC
h=aD
aK=aE
e:if x==0{goto l
}
if aK==0{goto m
}
n: *(*int32)(unsafe.Add(a,_consts[33]))=g
*(*int32)(unsafe.Add(a,_consts[34]))=0
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
cH=e&1
*_u8(a,uint32(b)+219)=uint8(cH)
Fn11415(m,f)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
be=c
bf=e
bg=c
o:k=be
l=bg+1
n=bf
b:x=0
c=k
i=l
e=n
goto e
c:m.G0=b+224
return s
p: *_i32(a,uint32(r)+16)=p
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
bm= *_i32(a,uint32(j)+16)
if uint32(p)<uint32(bm){goto q
}
bn=bm
r:bo=bn+1
if bo!=0{goto s
}
t:dh=int32(*_u8(a,uint32(j)+4))
if dh&64!=0{s=r
goto c
}
di= *_i32(a,uint32(j))
*_i32(a,uint32(j))=di-1
s=r
goto c
u:dg= *(*int32)(unsafe.Add(a,_consts[26]))
s=dg
goto c
j: *_i64(a,uint32(b)+192)=0
aF= *(*int32)(unsafe.Add(a,_consts[35]))
if aF!=0{goto v
}
aG=9610939
w:d=b+192|4
aH=aG
aI=0
aJ=0
goto k
v:aG=aF
goto w
a:c7=int32(m.ExcTag)
dj=int64(m.ExcVals[0])
m.ExcPending=0
if c7==0{goto x
}
m.ExcPending=1
y:return 0
z:as= *_i32(a,uint32(b)+192)
if as==0{goto u
}
at=0
cY= *_i32(a,uint32(as)+16)
*_u8(a,uint32(as+cY)+20)=uint8(at)
j= *_i32(a,uint32(b)+192)
if j==at{s=at
goto c
}
p= *_i32(a,uint32(j)+16)
cZ= *_i32(a,uint32(d))
if uint32(cZ)<=uint32(p){goto A
}
c0=int32(*_u8(a,uint32(j)+4))
if c0&64!=0{goto f
}
c1= *_i32(a,uint32(j))
if c1!=1{goto f
}
*_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
bh=1
c2=e&bh
*_u8(a,uint32(b)+219)=uint8(c2)
t=Fn11467(m,j,bh,p,24)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i64(a,uint32(t)+8)=0
*_i32(a,uint32(t)+16)=p
c4= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=c4& -513
s=t
goto c
d:be=v
bf=w
bg=i
goto o
g:if 0<=aL{goto B
}
an=e&1
if an==0{goto C
}
D:ao= *_i32(a,uint32(b)+192)
if ao!=0{goto E
}
aq=1
F: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
*_u8(a,uint32(b)+219)=uint8(an)
cT=Fn13743(m,b+192,aq,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *_i32(a,uint32(b)+192)
ar=aq
bd=cV
G:cW=63
*_u8(a,uint32(ar+bd+19))=uint8(cW)
cX= *_i32(a,uint32(b)+192)
*_i32(a,uint32(cX)+16)=ar
v=c
w=1
goto d
H:if y==0{goto z
}
goto g
l:y=int32(*_u8(a,uint32(i)))
aL=base.I32_extend8_s(y)
switch y-92{case 0:goto I
case 1,2,3:goto g
case 4:default:goto H
}
*_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
a5=1
a6=e&a5
*_u8(a,uint32(b)+219)=uint8(a6)
a7=i+a5
a8=96
a9=Fn37989(m,a7,a8)
a=m.M
cz=int32(*_u8(a,uint32(a9)))
if cz==a8{goto J
}
q=0
K:if q==0{v=q
w=e
goto d
}
*_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+220)=d
*_u8(a,uint32(b)+219)=uint8(a6)
*_i32(a,uint32(b)+212)=q
ai=q+(i^ -1)
*_i32(a,uint32(b)+208)=ai
cA=Fn11472(m,a7,ai)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=b+192
cC=28089328
cD= *(*int32)(unsafe.Add(a,_consts[33]))
*(*int32)(unsafe.Add(a,_consts[33]))=b+16
ba=b+16
bb=b+12
if bb==0{goto L
}
*_i32(a,uint32(ba)+4)=1
*_i32(a,uint32(ba))=bb
x=1
c=q
f=cA
g=cD
h=ai
aK=0
goto e
I:bs=int32(*_u8(a,uint32(i)+1))
switch bs-62{case 0:goto M
default:case 30:goto N
case 34:goto O
case 36:goto P
case 39:goto Q
case 48:goto R
case 54:goto S
case 56:goto T
}
ae= *_i32(a,uint32(b)+192)
if ae!=0{goto U
}
ag=1
V: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
ct=e&1
*_u8(a,uint32(b)+219)=uint8(ct)
cu=Fn13743(m,b+192,ag,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(b)+192)
a4=cw
ah=ag
W:cx=92
*_u8(a,uint32(a4+ah+19))=uint8(cx)
cy= *_i32(a,uint32(b)+192)
*_i32(a,uint32(cy)+16)=ah
v=c
w=e
goto d
O:aa= *_i32(a,uint32(b)+192)
if aa!=0{goto X
}
ac=1
Y: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
cl=e&1
*_u8(a,uint32(b)+219)=uint8(cl)
cm=Fn13743(m,b+192,ac,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(b)+192)
ad=ac
a3=co
Z:cp=96
*_u8(a,uint32(ad+a3+19))=uint8(cp)
cq= *_i32(a,uint32(b)+192)
*_i32(a,uint32(cq)+16)=ad
k=c
l=i+2
n=e
goto b
M:W= *_i32(a,uint32(b)+192)
if W!=0{goto aa
}
Y=1
ab: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
ce=e&1
*_u8(a,uint32(b)+219)=uint8(ce)
cf=Fn13743(m,b+192,Y,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(b)+192)
Z=Y
a2=ch
ac: *_u8(a,uint32(Z+a2+19))=uint8(bq)
ci= *_i32(a,uint32(b)+192)
*_i32(a,uint32(ci)+16)=Z
k=c
l=i+2
n=e
goto b
P: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
aW=e&1
*_u8(a,uint32(b)+219)=uint8(aW)
u=Fn37997(m,l0)
a=m.M
T= *_i32(a,uint32(b)+192)
if T!=0{goto ad
}
V=u
ae: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
*_u8(a,uint32(b)+219)=uint8(aW)
b8=Fn13743(m,b+192,V,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aY= *_i32(a,uint32(b)+192)
ca= *_i32(a,uint32(aY)+16)
aZ=V
a0=aY
a1=ca
af:if u!=0{goto ag
}
ah:cb= *_i32(a,uint32(b)+192)
*_i32(a,uint32(cb)+16)=aZ
k=c
l=i+2
n=e
goto b
T:Q= *_i32(a,uint32(b)+192)
if Q!=0{goto ai
}
S=5
aj: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
b0=e&1
*_u8(a,uint32(b)+219)=uint8(b0)
b1=Fn13743(m,b+192,S,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aR= *_i32(a,uint32(b)+192)
b3= *_i32(a,uint32(aR)+16)
aS=S
aT=aR
aU=b3
ak:aV=aT+aU
b4=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
*_u8(a,uint32(aV)+24)=uint8(b4)
b5= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(aV)+20)=b5
b6= *_i32(a,uint32(b)+192)
*_i32(a,uint32(b6)+16)=aS
k=c
l=i+2
n=e
goto b
Q:L= *_i32(a,uint32(b)+192)
if L!=0{goto al
}
O=1
am: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
bT=e&1
*_u8(a,uint32(b)+219)=uint8(bT)
bU=Fn13743(m,b+192,O,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+192)
P=O
aP=bW
an:bX=27
*_u8(a,uint32(P+aP+19))=uint8(bX)
bY= *_i32(a,uint32(b)+192)
*_i32(a,uint32(bY)+16)=P
k=c
l=i+2
n=e
goto b
S:H= *_i32(a,uint32(b)+192)
if H!=0{goto ao
}
J=1
ap: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
bL=e&1
*_u8(a,uint32(b)+219)=uint8(bL)
bM=Fn13743(m,b+192,J,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(b)+192)
K=J
aO=bO
aq:bP=9
*_u8(a,uint32(K+aO+19))=uint8(bP)
bQ= *_i32(a,uint32(b)+192)
*_i32(a,uint32(bQ)+16)=K
k=c
l=i+2
n=e
goto b
R:D= *_i32(a,uint32(b)+192)
if D!=0{goto ar
}
F=1
as: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
bD=e&1
*_u8(a,uint32(b)+219)=uint8(bD)
bE=Fn13743(m,b+192,F,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(b)+192)
G=F
aN=bG
at:bH=10
*_u8(a,uint32(G+aN+19))=uint8(bH)
bI= *_i32(a,uint32(b)+192)
*_i32(a,uint32(bI)+16)=G
k=c
l=i+2
n=e
goto b
N:z= *_i32(a,uint32(b)+192)
if z!=0{goto au
}
B=1
av: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
bv=e&1
*_u8(a,uint32(b)+219)=uint8(bv)
bw=Fn13743(m,b+192,B,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(b)+192)
C=B
aM=by
aw:bz=92
*_u8(a,uint32(C+aM+19))=uint8(bz)
bA= *_i32(a,uint32(b)+192)
*_i32(a,uint32(bA)+16)=C
k=c
l=i+2
n=e
goto b
au:bt= *_i32(a,uint32(z)+16)
A=bt+1
bu= *_i32(a,uint32(d))
if uint32(A)<uint32(bu){C=A
aM=z
goto aw
}
B=A
goto av
ar:bB= *_i32(a,uint32(D)+16)
E=bB+1
bC= *_i32(a,uint32(d))
if uint32(E)<uint32(bC){G=E
aN=D
goto at
}
F=E
goto as
ao:bJ= *_i32(a,uint32(H)+16)
I=bJ+1
bK= *_i32(a,uint32(d))
if uint32(I)<uint32(bK){K=I
aO=H
goto aq
}
J=I
goto ap
al:bR= *_i32(a,uint32(L)+16)
N=bR+1
bS= *_i32(a,uint32(d))
if uint32(N)<uint32(bS){P=N
aP=L
goto an
}
O=N
goto am
ai:aQ= *_i32(a,uint32(Q)+16)
R=aQ+5
bZ= *_i32(a,uint32(d))
if uint32(R)<uint32(bZ){aS=R
aT=Q
aU=aQ
goto ak
}
S=R
goto aj
ad:aX= *_i32(a,uint32(T)+16)
U=aX+u
b7= *_i32(a,uint32(d))
if uint32(U)<uint32(b7){aZ=U
a0=T
a1=aX
goto af
}
V=U
goto ae
ag:base.MemoryCopy(m,a0+a1+20,l0,u)
goto ah
aa:cc= *_i32(a,uint32(W)+16)
X=cc+1
cd= *_i32(a,uint32(d))
if uint32(X)<uint32(cd){Z=X
a2=W
goto ac
}
Y=X
goto ab
X:cj= *_i32(a,uint32(aa)+16)
ab=cj+1
ck= *_i32(a,uint32(d))
if uint32(ab)<uint32(ck){ad=ab
a3=aa
goto Z
}
ac=ab
goto Y
U:cr= *_i32(a,uint32(ae)+16)
af=cr+1
cs= *_i32(a,uint32(d))
if uint32(af)<uint32(cs){a4=ae
ah=af
goto W
}
ag=af
goto V
J:q=a9
goto K
L:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
cE=e&1
*_u8(a,uint32(b)+219)=uint8(cE)
cF=Fn12031(m,f,h,0,8984197)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto n
B:aj= *_i32(a,uint32(b)+192)
if aj!=0{goto ax
}
al=1
ay: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
cL=e&1
*_u8(a,uint32(b)+219)=uint8(cL)
cM=Fn13743(m,b+192,al,0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(b)+192)
am=al
bc=cO
az: *_u8(a,uint32(am+bc+19))=uint8(aL)
cP= *_i32(a,uint32(b)+192)
*_i32(a,uint32(cP)+16)=am
v=c
w=e
goto d
ax:cJ= *_i32(a,uint32(aj)+16)
ak=cJ+1
cK= *_i32(a,uint32(d))
if uint32(ak)<uint32(cK){am=ak
bc=aj
goto az
}
al=ak
goto ay
C: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
*_u8(a,uint32(b)+219)=uint8(an)
Fn13870(m,2,8553504,0)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto D
E:cR= *_i32(a,uint32(ao)+16)
ap=cR+1
cS= *_i32(a,uint32(d))
if uint32(ap)<uint32(cS){ar=ap
bd=ao
goto G
}
aq=ap
goto F
A:s=j
goto c
f: *_i32(a,uint32(b)+204)=f
*_i32(a,uint32(b)+200)=g
*_i32(a,uint32(b)+208)=h
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+220)=d
c5=e&1
*_u8(a,uint32(b)+219)=uint8(c5)
r=Fn11462(m,(p+28)&-8)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto p
x:bi=int32(dj)
m.G0=b
bj= *_i32(a,uint32(bi+4))
au= *_i32(a,uint32(bi))
bk=b+12
bl= *_i32(a,uint32(au)+4)
if bl==0{goto h
}
if bk==0{goto h
}
c8= *_i32(a,uint32(au))
if c8==bk{goto aA
}
av=0
aB:if av!=0{goto aC
}
Fn14365(m,au,bj)
a=m.M
df=m.ExcPending
if df!=0{goto y
}
base.Wasm_trap_unreachable()
for{}
h:base.Wasm_trap_unreachable()
for{}
aA:av=bl
goto aB
aC:c9= *_i32(a,uint32(b)+220)
da=int32(*_u8(a,uint32(b)+219))
db= *_i32(a,uint32(b)+212)
dc= *_i32(a,uint32(b)+208)
dd= *_i32(a,uint32(b)+204)
de= *_i32(a,uint32(b)+200)
aw=av
ax=c9
ay=db
az=i
aA=da
aB=dd
aC=de
aD=dc
aE=bj
goto i
q:bn=p
goto r
s:bp=20
base.MemoryCopy(m,r+bp,j+bp,bo)
goto t
}
func Fn7372(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,cF,O,Y,aY,cG,ah,aZ,a0,cH,cI,cJ,Z,aa,ap,a1 int32
var a2,a3,cK,cL,N,a4,aq,a5,a6,a7,cM,cN,P,cO,ar,a8 int32
var a9,ba,cP,ab,ac,bb,bc,bd,be,cQ,bf,bg,Q,R,S,T int32
var U,V,cR,bh,cS,cT,cU,cV,cW,cX,cY,cZ,c0,bi,c1,as int32
var at,bj,f,x,y,bk,z,A,r,s,W,t,u,v,w,c2 int32
var c3,c,bl,bm,c4,d,bn,bo,bp,au,av,bq,c5,br,c6,bs int32
var aw,bt,ax,c7,ad,c8,c9,bu,da,db,bv,dc,ay,bw,bx,az int32
var aA,by,dd,bz,de,bA,aB,bB,aC,df,aD,ai,bC,aE,aF,bD int32
var dg,bE,dh,bF,aG,bG,aH,di,ae,dj,dk,bH,dl,af,dm,dn int32
var bI,do,dp,bJ,dq,dr,bK,bL,bM,aI,aJ,bN,ds,bO,dt,bP int32
var aK,bQ,aL,du,dv,dw,aj,bR,bS,aM,aN,bT,dx,bU,dy,bV int32
var aO,bW,aP,dz,dA,dB,bX,ak,bY,aQ,aR,bZ,dC,b0,dD,b1 int32
var aS,b2,aT,dE,dF,dG,b3,aU,aV,b4,dH,b5,dI,b6,aW,b7 int32
var aX,dJ,ag,dK,dL,b8,dM,dN,b9,dO,ca,dP,e,g,h,i int32
var j,k,l,n,o,p,q,cb,dQ,dR,dS,cc,I,J,K,L int32
var cd,ce,cf,cg,ch,ci,dT,C,dU,dV,dW,dX,dY,dZ,cj,d0 int32
var D,d1,d2,d3,d4,d5,d6,d7,ck,d8,E,d9,ea,eb,ec,ed int32
var ee,cl,ef,F,eg,eh,cm,ei,ej,ek,el,em,cn,en,B,eo int32
var ep,eq,co,er,es,et,eu,ev,cp,ew,G,ex,ey,cq,ez,eA int32
var eB,eC,eD,cr,eE,H,eF,eG,eH,eI,eJ,eK,cs,eL,X,ct int32
var eM,cu,eN,cv,eO,cw,eP,cx,eQ,cy,eR,cz,eS,cA,eT,cB int32
var cC,cD,cE,al,am,an,ao,eU int32
var eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa int64
var fb,fc,fd,fe,ff,fg int64
b=0
cF=m.G0
O=cF-16
m.G0=O
Y= *_i32(a,uint32(l0)+28)
if uint32(Y-6)<=4294967290{goto K
}
ah=l0+48
aZ=int32(*_u8(a,uint32(l0)+56))
if aZ!=7{goto L
}
cJ= *_i32(a,uint32(ah))
Z=cJ
M:aa=1
if Y!=aa{goto N
}
a4=b
O:Q=a4
R=b
S=aa
T=1
U=b
V=b
e:cR=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if cR==0{goto P
}
cT= *(*int32)(unsafe.Add(a,_consts[39]))
if cT==2{goto Q
}
cV=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if cV==1{goto R
}
if Z!=0{goto S
}
eW= *_i64(a,uint32(O)+8)
dR=Fn13647(m,eW)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
cc=b
I=Q
J=R
K=dR
L=b
cd=S
ce=T
cf=U
cg=1
ch=V
ci=b
T:dT= *(*int32)(unsafe.Add(a,_consts[11]))
if dT==0{goto U
}
V:if K==0{goto f
}
W:ct= *_i32(a,uint32(K)+4)
if ct&64!=0{goto f
}
eM= *_i32(a,uint32(K))
cu=eM-1
*_i32(a,uint32(K))=cu
if cu!=0{goto f
}
if ct&128!=0{goto X
}
Fn11415(m,K)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
f:if cc<=0{goto b
}
if I==0{goto g
}
cv= *_i32(a,uint32(I)+4)
if cv&64!=0{goto g
}
eO= *_i32(a,uint32(I))
cw=eO-1
*_i32(a,uint32(I))=cw
if cw!=0{goto g
}
if cv&128!=0{goto Y
}
Fn11415(m,I)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
g:if J==0{goto h
}
cx= *_i32(a,uint32(J)+4)
if cx&64!=0{goto h
}
eQ= *_i32(a,uint32(J))
cy=eQ-1
*_i32(a,uint32(J))=cy
if cy!=0{goto h
}
if cx&128!=0{goto Z
}
Fn11415(m,J)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
h:if L==0{goto b
}
cz= *_i32(a,uint32(L)+4)
if cz&64!=0{goto b
}
eS= *_i32(a,uint32(L))
cA=eS-1
*_i32(a,uint32(L))=cA
if cA!=0{goto b
}
if cz&128!=0{goto aa
}
Fn11415(m,L)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
b:m.G0=O+16
return
i:Fn11503(m,al,an,0,ao,am)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
goto b
K:aY=1
Fn11502(m,aY,5)
a=m.M
cG=m.ExcPending
if cG==0{al=aY
am=b
an=b
ao=0
goto i
}
a:return
l:Z=0
goto M
L:if aZ==4{goto ab
}
a0=1
cH=Fn11526(m,ah,O+8,a0)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto l
}
al=9
am=ah
an=a0
ao=8
goto i
ab:eV= *_i64(a,uint32(ah))
*_i64(a,uint32(O)+8)=eV
goto l
m:al=9
am=cD
an=cE
ao=5
goto i
n:al=9
am=cB
an=cC
ao=3
goto i
ac:aq=l0+80
a5=int32(*_u8(a,uint32(l0)+88))
if a5!=6{goto ad
}
cN= *_i32(a,uint32(aq))
P=cN
o:if Y==3{goto ae
}
cO=int32(*_u8(a,uint32(l0)+104))
ar=(cO-1)&255
if 3<=uint32(ar){goto af
}
ab=base.B2i32(ar==0)
ac=base.B2i32(ar==2)
ag:if Y!=5{Q=N
R=P
S=aa
T=ab
U=b
V=ac
goto e
}
bb=int32(*_u8(a,uint32(l0)+120))
if bb==3{goto ah
}
switch bb-1{case 0:bg=aa
goto p
case 1:goto ai
default:}
bc=5
bd=l0+112
be=Fn11523(m,bd,bc)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if be==2{cB=bd
cC=bc
goto n
}
bf=0
Q=N
R=P
S=bf
T=ab
U=base.B2i32(be!=bf)
V=ac
goto e
N:ap=l0- -64
a1=int32(*_u8(a,uint32(l0)+72))
if a1!=6{goto aj
}
cL= *_i32(a,uint32(ap))
N=cL
q:if 3<=uint32(Y){goto ac
}
a4=N
goto O
aj:if a1==1{N=b
goto q
}
a2=2
a3=Fn11520(m,ap,a2)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if a3!=0{N=a3
goto q
}
cD=ap
cE=a2
goto m
ad:if a5==1{P=b
goto o
}
a6=3
a7=Fn11520(m,aq,a6)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if a7==0{cD=aq
cE=a6
goto m
}
P=a7
goto o
ae:Q=N
R=P
S=aa
T=1
U=b
V=b
goto e
af:a8=4
a9=l0+96
ba=Fn11523(m,a9,a8)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if ba==2{cB=a9
cC=a8
goto n
}
ab=b
ac=base.B2i32(ba!=0)
goto ag
ah:Q=N
R=P
S=0
T=ab
U=1
V=ac
goto e
p:Q=N
R=P
S=bg
T=ab
U=b
V=ac
goto e
ai:bg=0
goto p
P:bh=0
Fn10898(m,bh,2,9065594,bh)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
Q:Fn7367(m,2,8875476)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
R:Fn7365(m,8485110)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
S:if Q!=0{goto ak
}
if R!=0{goto al
}
if T==0{goto am
}
if S==0{goto an
}
bi= *_i32(a,uint32(Z)+20)
if bi!=0{goto ao
}
ap:Fn11511(m,1,8416162,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto b
ak:Fn11511(m,2,8422827,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto b
al:Fn11511(m,3,8422827,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto b
am:Fn11511(m,4,8422827,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
an:Fn11511(m,5,8422827,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto b
ao:c1= *_i32(a,uint32(Z)+16)
as=1
at=0
bj=at
f=b
x=at
y=at
bk=bi
z=b
A=b
r=as
s=as
W=c1
t=U
u=as
v=V
w=b
aq:c2=int32(*_u8(a,uint32(Z)+8))
if c2&4!=0{goto ar
}
c3= *_i32(a,uint32(W)+24)
c=c3
bl=W+32
as:bm=int32(*_u8(a,uint32(W)+8))
if bm==0{e=f
g=x
h=y
i=z
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
}
if c!=0{goto at
}
ca=0
Fn10898(m,ca,2,8528397,ca)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
e=f
g=x
h=y
i=z
j=A
k=r
l=s
n=t
o=u
p=v
q=w
c:cb=bk-1
if cb!=0{bj=c
f=e
x=g
y=h
bk=cb
z=i
A=j
r=k
s=l
W=bl
t=n
u=o
v=p
w=q
goto aq
}
if e!=0{cc=e
I=g
J=h
K=i
L=j
cd=k
ce=l
cf=n
cg=o
ch=p
ci=q
goto T
}
goto ap
ar:c=bj
bl=W+16
goto as
at:if bm==10{goto au
}
d=W
av:bn= *_i32(a,uint32(c)+16)
if bn==8{goto aw
}
ay=bn
ax:if ay==4{goto ay
}
aD=ay
az:if aD!=6{aj=aD
goto j
}
ai=c+20
bC=8749076
if ai==bC{goto aA
}
aE=ai
aF=bC
bD=6
aB:dg=int32(*_u8(a,uint32(aE)))
bE=int32(*_u8(a,uint32(dg)+uint32(_consts[41])))
dh=int32(*_u8(a,uint32(aF)))
bF=int32(*_u8(a,uint32(dh)+uint32(_consts[41])))
if bE==bF{goto aC
}
aH=bE-bF
r:if aH!=0{goto aD
}
di=int32(*_u8(a,uint32(d)+8))
if di!=6{goto aE
}
ae= *_i32(a,uint32(d))
dj=int32(*_u8(a,uint32(ae)+4))
if dj&64!=0{bK=ae
goto s
}
dk= *_i32(a,uint32(ae))
bH=1
*_i32(a,uint32(ae))=dk+bH
e=f+bH
g=x
h=ae
i=z
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
au:c4= *_i32(a,uint32(W))
d=c4+8
goto av
aw:bo=c+20
bp=8929860
if bo==bp{goto aF
}
au=bo
av=bp
bq=8
aG:c5=int32(*_u8(a,uint32(au)))
br=int32(*_u8(a,uint32(c5)+uint32(_consts[41])))
c6=int32(*_u8(a,uint32(av)))
bs=int32(*_u8(a,uint32(c6)+uint32(_consts[41])))
if br==bs{goto aH
}
ax=br-bs
t:if ax==0{goto aI
}
dc= *_i32(a,uint32(c)+16)
ay=dc
goto ax
aF:ax=0
goto t
aJ:ax=0
goto t
aH:aw=1
bt=bq-aw
if bt!=0{au=au+aw
av=av+aw
bq=bt
goto aG
}
goto aJ
aI:c7=int32(*_u8(a,uint32(d)+8))
if c7==6{goto aK
}
da=Fn13655(m,d)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
bv=da
aL:e=f+1
g=x
h=y
i=bv
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
aK:ad= *_i32(a,uint32(d))
c8=int32(*_u8(a,uint32(ad)+4))
if c8&64!=0{bv=ad
goto aL
}
c9= *_i32(a,uint32(ad))
bu=1
*_i32(a,uint32(ad))=c9+bu
e=f+bu
g=x
h=y
i=ad
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
j:if aj==11{goto aM
}
bX=aj
aN:if bX!=8{goto k
}
ak=c+20
bY=8407086
if ak==bY{goto aO
}
aQ=ak
aR=bY
bZ=8
aP:dC=int32(*_u8(a,uint32(aQ)))
b0=int32(*_u8(a,uint32(dC)+uint32(_consts[41])))
dD=int32(*_u8(a,uint32(aR)))
b1=int32(*_u8(a,uint32(dD)+uint32(_consts[41])))
if b0==b1{goto aQ
}
aT=b0-b1
u:if aT==0{goto aR
}
dG= *_i32(a,uint32(c)+16)
if dG!=8{goto k
}
b3=8889609
if ak==b3{goto aS
}
aU=ak
aV=b3
b4=8
aT:dH=int32(*_u8(a,uint32(aU)))
b5=int32(*_u8(a,uint32(dH)+uint32(_consts[41])))
dI=int32(*_u8(a,uint32(aV)))
b6=int32(*_u8(a,uint32(dI)+uint32(_consts[41])))
if b5==b6{goto aU
}
aX=b5-b6
v:if aX!=0{goto k
}
dJ=int32(*_u8(a,uint32(d)+8))
if dJ==6{goto aV
}
dM=Fn13655(m,d)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
b9=dM
aW:e=f+1
g=x
h=y
i=z
j=b9
k=r
l=s
n=t
o=u
p=v
q=w
goto c
aD:bL= *_i32(a,uint32(c)+16)
if bL!=6{aj=bL
goto j
}
bM=8912103
if ai==bM{goto aX
}
aI=ai
aJ=bM
bN=6
aY:ds=int32(*_u8(a,uint32(aI)))
bO=int32(*_u8(a,uint32(ds)+uint32(_consts[41])))
dt=int32(*_u8(a,uint32(aJ)))
bP=int32(*_u8(a,uint32(dt)+uint32(_consts[41])))
if bO==bP{goto aZ
}
aL=bO-bP
w:if aL==0{goto a0
}
dw= *_i32(a,uint32(c)+16)
aj=dw
goto j
s:e=f+1
g=x
h=bK
i=z
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
aE:dq=Fn13655(m,d)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bK=dq
goto s
a1:dl=int32(*_u8(a,uint32(d)+8))
if dl==6{goto a2
}
do=Fn13655(m,d)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bJ=do
a3:e=f+1
g=bJ
h=y
i=z
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
ay:bw=c+20
bx=8827907
if bw==bx{goto a4
}
az=bw
aA=bx
by=4
a5:dd=int32(*_u8(a,uint32(az)))
bz=int32(*_u8(a,uint32(dd)+uint32(_consts[41])))
de=int32(*_u8(a,uint32(aA)))
bA=int32(*_u8(a,uint32(de)+uint32(_consts[41])))
if bz==bA{goto a6
}
aC=bz-bA
x:if aC==0{goto a1
}
df= *_i32(a,uint32(c)+16)
aD=df
goto az
a4:aC=0
goto x
a7:aC=0
goto x
a6:aB=1
bB=by-aB
if bB!=0{az=az+aB
aA=aA+aB
by=bB
goto a5
}
goto a7
aA:aH=0
goto r
a8:aH=0
goto r
aC:aG=1
bG=bD-aG
if bG!=0{aE=aE+aG
aF=aF+aG
bD=bG
goto aB
}
goto a8
a2:af= *_i32(a,uint32(d))
dm=int32(*_u8(a,uint32(af)+4))
if dm&64!=0{bJ=af
goto a3
}
dn= *_i32(a,uint32(af))
bI=1
*_i32(a,uint32(af))=dn+bI
e=f+bI
g=af
h=y
i=z
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
aX:aL=0
goto w
a9:aL=0
goto w
aZ:aK=1
bQ=bN-aK
if bQ!=0{aI=aI+aK
aJ=aJ+aK
bN=bQ
goto aY
}
goto a9
a0:du=Fn13668(m,d)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
e=f+1
g=x
h=y
i=z
j=A
k=r
l=0
n=t
o=u
p=du
q=w
goto c
k: *_i32(a,uint32(O))=c
Fn10898(m,0,2,9595740,O)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
e=f
g=x
h=y
i=z
j=A
k=r
l=s
n=t
o=u
p=v
q=w
goto c
aM:bR=c+20
bS=9055115
if bR==bS{goto ba
}
aM=bR
aN=bS
bT=11
bb:dx=int32(*_u8(a,uint32(aM)))
bU=int32(*_u8(a,uint32(dx)+uint32(_consts[41])))
dy=int32(*_u8(a,uint32(aN)))
bV=int32(*_u8(a,uint32(dy)+uint32(_consts[41])))
if bU==bV{goto bc
}
aP=bU-bV
y:if aP==0{goto bd
}
dB= *_i32(a,uint32(c)+16)
bX=dB
goto aN
ba:aP=0
goto y
be:aP=0
goto y
bc:aO=1
bW=bT-aO
if bW!=0{aM=aM+aO
aN=aN+aO
bT=bW
goto bb
}
goto be
bd:dz=Fn13668(m,d)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
e=f+1
g=x
h=y
i=z
j=A
k=r
l=s
n=t
o=0
p=v
q=dz
goto c
aO:aT=0
goto u
bf:aT=0
goto u
aQ:aS=1
b2=bZ-aS
if b2!=0{aQ=aQ+aS
aR=aR+aS
bZ=b2
goto aP
}
goto bf
aR:dE=Fn13668(m,d)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
e=f+1
g=x
h=y
i=z
j=A
k=0
l=s
n=dE
o=u
p=v
q=w
goto c
aS:aX=0
goto v
bg:aX=0
goto v
aU:aW=1
b7=b4-aW
if b7!=0{aU=aU+aW
aV=aV+aW
b4=b7
goto aT
}
goto bg
aV:ag= *_i32(a,uint32(d))
dK=int32(*_u8(a,uint32(ag)+4))
if dK&64!=0{b9=ag
goto aW
}
dL= *_i32(a,uint32(ag))
b8=1
*_i32(a,uint32(ag))=dL+b8
e=f+b8
g=x
h=y
i=z
j=ag
k=r
l=s
n=t
o=u
p=v
q=w
goto c
U:if K==0{goto bh
}
C=Fn11439(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
*_i32(a,uint32(C)+16)=23
*_i64(a,uint32(C)+8)=0
*_i64(a,uint32(C))=94489280513
dV=0
*_u8(a,uint32(C)+43)=uint8(dV)
eX= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(C)+20)=eX
eY= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(C)+28)=eY
eZ= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(C)+35)=eZ
dW=Fn13409(m,C,K,1,16)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=int32(*_u8(a,uint32(C)+4))
if dY&64!=0{goto z
}
dZ= *_i32(a,uint32(C))
cj=dZ-1
*_i32(a,uint32(C))=cj
if cj!=0{goto z
}
Fn11415(m,C)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
z:if dW== -1{*_i32(a,uint32(l1)+8)=2
goto W
}
bh:if I==0{goto A
}
D=Fn11438(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*_i32(a,uint32(D)+16)=19
*_i64(a,uint32(D)+8)=0
*_i64(a,uint32(D))=94489280513
d2=0
*_u8(a,uint32(D)+39)=uint8(d2)
e0= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(D)+20)=e0
e1= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(D)+28)=e1
d3= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(D)+35)=d3
d4=Fn13409(m,D,I,1,16)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6=int32(*_u8(a,uint32(D)+4))
if d6&64!=0{goto B
}
d7= *_i32(a,uint32(D))
ck=d7-1
*_i32(a,uint32(D))=ck
if ck!=0{goto B
}
Fn11415(m,D)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
B:if d4!= -1{goto A
}
X=2
d: *_i32(a,uint32(l1)+8)=X
goto V
A:if J==0{goto bi
}
E=Fn11439(m)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(E)+16)=21
*_i64(a,uint32(E)+8)=0
*_i64(a,uint32(E))=94489280513
ea=0
*_u8(a,uint32(E)+41)=uint8(ea)
e2= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(E)+20)=e2
e3= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(E)+28)=e3
e4= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(E)+33)=e4
eb=Fn13409(m,E,J,1,16)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed=int32(*_u8(a,uint32(E)+4))
if ed&64!=0{goto C
}
ee= *_i32(a,uint32(E))
cl=ee-1
*_i32(a,uint32(E))=cl
if cl!=0{goto C
}
Fn11415(m,E)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
C:if eb== -1{X=2
goto d
}
bi:if ce!=0{goto bj
}
F=Fn11439(m)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
*_i32(a,uint32(F)+16)=21
*_i64(a,uint32(F)+8)=0
*_i64(a,uint32(F))=94489280513
eh=0
*_u8(a,uint32(F)+41)=uint8(eh)
e5= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(F)+20)=e5
e6= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(F)+28)=e6
e7= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(F)+33)=e7
if ch&1!=0{goto bk
}
cm=192
bl:ei= *_i32(a,uint32(cm)+uint32(_consts[27]))
ej=Fn13409(m,F,ei,1,16)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
el=int32(*_u8(a,uint32(F)+4))
if el&64!=0{goto D
}
em= *_i32(a,uint32(F))
cn=em-1
*_i32(a,uint32(F))=cn
if cn!=0{goto D
}
Fn11415(m,F)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
D:if ej== -1{X=2
goto d
}
bj:if cg!=0{goto E
}
B=Fn11439(m)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
*_i32(a,uint32(B)+16)=26
*_i64(a,uint32(B)+8)=0
*_i64(a,uint32(B))=94489280513
ep=0
*_u8(a,uint32(B)+46)=uint8(ep)
e8= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(B)+20)=e8
e9= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(B)+28)=e9
fa= *(*int64)(unsafe.Add(a,_consts[56]))
*_i64(a,uint32(B)+36)=fa
eq=int32(*(*uint16)(unsafe.Add(a,_consts[57])))
*_u16(a,uint32(B)+44)=uint16(eq)
if ci&1!=0{goto bm
}
co=192
bn:er= *_i32(a,uint32(co)+uint32(_consts[27]))
es=Fn13409(m,B,er,1,16)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu=int32(*_u8(a,uint32(B)+4))
if eu&64!=0{goto F
}
ev= *_i32(a,uint32(B))
cp=ev-1
*_i32(a,uint32(B))=cp
if cp!=0{goto F
}
Fn11415(m,B)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
F:if es!= -1{goto E
}
X=2
goto d
bk:cm=196
goto bl
E:if cd!=0{goto G
}
G=Fn11439(m)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
*_i32(a,uint32(G)+16)=23
*_i64(a,uint32(G)+8)=0
*_i64(a,uint32(G))=94489280513
ey=0
*_u8(a,uint32(G)+43)=uint8(ey)
fb= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(G)+20)=fb
fc= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(G)+28)=fc
fd= *(*int64)(unsafe.Add(a,_consts[60]))
*_i64(a,uint32(G)+35)=fd
if cf&1!=0{goto bo
}
cq=192
bp:ez= *_i32(a,uint32(cq)+uint32(_consts[27]))
eA=Fn13409(m,G,ez,1,16)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC=int32(*_u8(a,uint32(G)+4))
if eC&64!=0{goto H
}
eD= *_i32(a,uint32(G))
cr=eD-1
*_i32(a,uint32(G))=cr
if cr!=0{goto H
}
Fn11415(m,G)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
H:if eA!= -1{goto G
}
X=2
goto d
bm:co=196
goto bn
G:if L==0{goto I
}
H=Fn11439(m)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
*_i32(a,uint32(H)+16)=23
*_i64(a,uint32(H)+8)=0
*_i64(a,uint32(H))=94489280513
eG=0
*_u8(a,uint32(H)+43)=uint8(eG)
fe= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(H)+20)=fe
ff= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(H)+28)=ff
fg= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(H)+35)=fg
eH=Fn13409(m,H,L,1,16)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ=int32(*_u8(a,uint32(H)+4))
if eJ&64!=0{goto J
}
eK= *_i32(a,uint32(H))
cs=eK-1
*_i32(a,uint32(H))=cs
if cs!=0{goto J
}
Fn11415(m,H)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
J:if eH!= -1{goto I
}
X=2
goto d
bo:cq=196
goto bp
I:X=3
goto d
X:Fn38023(m,K)
a=m.M
goto f
Y:Fn38023(m,I)
a=m.M
goto g
Z:Fn38023(m,J)
a=m.M
goto h
aa:Fn38023(m,L)
a=m.M
goto b
}
func Fn8653(m*base.Module,l0 int32,l1 int32){a:=m.M
var aN,v,bL,eA,eB,bM,aO,eC,bN,i,eD,w,eE,bO,bP,eF int32
var x,bQ,bR,aP,R,eG,eH,eI,eJ,eK,aQ,aR,S,y,T,U int32
var j,aS,aT,bS,bT,eL,z,bU,V,eM,eN,eO,eP,eQ,bV,bW int32
var bX,bY,bZ,b0,b1,r,b2,b3,aU,b4,al,am,an,aV,aW,b5 int32
var o,ao,c,eR,eS,d,b6,eT,b7,eU,b8,eV,aX,b9,eW,eX int32
var eY,ca,eZ,e0,e1,cb,e2,e3,cc,cd,ce,cf,cg,ch,ci,s int32
var cj,e,e4,ck,aY,e5,cl,A,B,cm,cn,aZ,a0,co,a1,a2 int32
var cp,cq,a3,C,e6,ap,aq,cr,e7,a4,e8,cs,ct,e9,a5,fa int32
var cu,a6,cv,cw,fb,a7,fc,W,D,ar,fd,fe,as,cx,at,cy int32
var ff,fg,au,fh,fi,a8,cz,fj,cA,t,cB,cC,av,fk,fl,aw int32
var fm,a9,cD,cE,cF,cG,cH,ax,E,F,fn,cI,ay,cJ,fo,cK int32
var fp,cL,fq,cM,ba,bb,bc,bd,cN,fr,cO,cP,cQ,fs,ft,cR int32
var G,b,cS,fu,cT,cU,X,cV,az,aA,be,fv,aB,fw,aC,cW int32
var fx,cX,fy,cY,fz,cZ,bf,fA,fB,c0,fC,c1,c2,fD,c3,fE int32
var c4,bg,bh,c5,c6,fF,c7,aD,c8,fG,c9,da,db,dc,g,fH int32
var fI,fJ,fK,dd,fL,de,df,fM,Y,Z,fN,dg,aE,dh,di,fO int32
var fP,dj,fQ,fR,fS,dk,fT,fU,aF,dl,bi,fV,fW,dm,fX,fY int32
var fZ,bj,bk,dn,f0,f,h,aa,f1,do,H,bl,dp,I,p,dq int32
var f2,f3,dr,f4,f5,f6,ds,f7,bm,bn,dt,du,dv,ab,bo,dw int32
var dx,f8,f9,bp,dy,dz,dA,dB,bq,J,ac,ga,br,dC,dD,ad int32
var gb,bs,dE,dF,bt,dG,bu,dH,q,ae,dI,af,k,K,dJ,gc int32
var gd,dK,ge,gf,gg,dL,gh,l,aG,ag,bv,dM,dN,bw,gi,dO int32
var ah,gj,gk,gl,aH,L,gm,dP,gn,gp,dQ,gq,dR,n,bx,gr int32
var by,dS,dT,bz,aI,ai,N,gs,bA,dU,dV,aj,gt,bB,dW,dX int32
var bC,dY,dZ,aJ,O,d0,d1,d2,bD,d3,bE,d4,ak,aK,gu,d5 int32
var P,bF,d6,d7,gv,gw,gx,d8,Q,gy,d9,gz,gA,ea,gB,eb int32
var ec,aL,aM,ed,ee,gC,ef,gD,eg,eh,gE,gF,ei,gG,ej,gH int32
var bG,bH,gI,ek,gJ,el,gK,em,bI,en,u,gL,eo,gM,ep,gN int32
var eq,gO,er,es,gP,et,gQ,gR,gS,gT,gU,eu,gV,gW,gX int32
var gY,ev,bJ,ew,bK,gZ,ex,g0,g1,g2,g3,g4,g5,g6,g7,g8 int64
var ey,g9,ez,ha,hb,hc int64
_=e2
aN=0
v= *_i32(a,uint32(l0)+28)
if v==aN{goto E
}
eB=int32(*_u8(a,uint32(l0)+27))
if eB&8==0{goto F
}
bM=10
G:aO=0
Fn11503(m,bM,v,aO,aO,aO)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
return
F:bN=l0+48
i=Fn11470(m,v,4)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
w=Fn11470(m,v,4)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
bO=int32(*_u8(a,uint32(l0)+56))
if bO==10{goto H
}
x=bN
bQ=bO
I:bR=bQ&255
if bR!=7{goto J
}
R= *_i32(a,uint32(x))
eG= *_i32(a,uint32(R))
if uint32(eG)<2{goto m
}
eH=Fn13279(m,R)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
*_i32(a,uint32(x)+8)=775
*_i32(a,uint32(x))=eH
eJ=int32(*_u8(a,uint32(R)+4))
if eJ&64!=0{goto m
}
eK= *_i32(a,uint32(R))
*_i32(a,uint32(R))=eK-1
m: *_i32(a,uint32(i))=x
aQ=1
if v==aQ{goto K
}
aR=1
S=l0- -64
y=aQ
T=aN
U=aR
j=4
aS=aR
aT=aR
L:bS=int32(*_u8(a,uint32(S+8)))
if bS==10{goto M
}
z=S
bU=bS
N:switch bU&255-4{case 0:goto O
default:case 3:goto P
}
b8=y+1
Q:Fn11510(m,b8,8862361,0)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
e:Fn11415(m,w)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
Fn11415(m,i)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
return
E:bL=1
Fn11502(m,bL,-1)
a=m.M
eA=m.ExcPending
if eA==0{bM=bL
goto G
}
a:return
n:Fn11510(m,eu,9069643,0)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
goto e
o:if d==0{goto R
}
cb=0
e2=28000400
e3= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=w
switch ao&-9-1{case 0:goto S
case 1:goto T
default:case 4:goto U
case 5:goto V
}
if o!=0{goto W
}
ci=6639
X:s=ci
c: *_i32(a,uint32(w+c<<2-4))=s
cj=d&3
e=Fn11465(m,d,4,0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
ck=c+1
aY=Fn11465(m,d,ck<<5,0)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if 4<=uint32(d){goto Y
}
a0=cb
Z:co=5
a1=e+a0<<2
a2=aY+a0*ck<<(uint(co)%32)
cp=cj
aa: *_i32(a,uint32(a1))=a2
cq=cp-1
if cq!=0{a1=a1+4
a2=a2+(c<<(uint(co)%32)+32)
cp=cq
goto aa
}
ab:a3=0
C=Fn11465(m,c,4,a3)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if c!=0{goto ac
}
ad:cG=d&3
cH=0
if 4<=uint32(d){goto ae
}
bb=cH
af:bc=bb
bd=e+bb<<2
cN=cG
ag:fr= *_i32(a,uint32(bd))
cO=fr+c<<5
*_i32(a,uint32(cO)+12)=bc
*_i32(a,uint32(cO)+8)=0
cP=1
cQ=cN-cP
if cQ!=0{bc=bc+cP
bd=bd+4
cN=cQ
goto ag
}
ah:Fn13751(m,e,d,4,6640,6641)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft= *(*int32)(unsafe.Add(a,_consts[11]))
if ft==0{goto ai
}
aj:if c!=0{goto ak
}
al:Fn11415(m,C)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
Fn11415(m,aY)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
Fn11415(m,e)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
Fn11415(m,w)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
Fn11415(m,i)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[64]))=e3
return
am:aX=i+4
b9=c-1
an:eW= *_i32(a,uint32(aX))
eX= *_i32(a,uint32(eW))
eY= *_i32(a,uint32(eX)+24)
if d==eY{goto ao
}
Fn13880(m,8482645,0)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
goto e
p:Fn11511(m,b7,8862335,0)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
goto e
ap:b7=y+1
goto p
q:Fn11510(m,b6,9069643,0)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
goto e
H:bP= *_i32(a,uint32(bN))
eF=int32(*_u8(a,uint32(bP)+16))
x=bP+8
bQ=eF
goto I
J:if bR!=4{b8=1
goto Q
}
aP=1
gY= *_i64(a,uint32(x))
ev=gY& -9
if 6<uint64(ev){b7=aP
goto p
}
if int64(1)<<(uint(ev)%64)&103==0{eu=aP
goto n
}
b6=aP
goto q
aq:b6=y+1
goto q
r:eR= *_i32(a,uint32(i))
eS= *_i32(a,uint32(eR))
d= *_i32(a,uint32(eS)+24)
if uint32(c)<2{goto o
}
goto am
K:o=aQ
ao=aN
c=1
goto r
ar:o=base.B2i32(an==4)
ao=al
c=am
goto r
f:b5=y+1
if v!=b5{S=S+16
y=b5
T=al
U=am
j=an
aS=aV
aT=aW
goto L
}
goto ar
O:bJ= *_i64(a,uint32(z))
ew=bJ& -9
if 6<uint64(ew){goto ap
}
if int64(1)<<(uint(ew)%64)&103==0{goto as
}
if aS!=1{goto aq
}
al=base.I32_wrap_i64(bJ)
am=U
an=j
aV=0
aW=aT
goto f
P:V= *_i32(a,uint32(z))
eM= *_i32(a,uint32(V))
if uint32(eM)<2{goto s
}
eN=Fn13279(m,V)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
*_i32(a,uint32(z)+8)=775
*_i32(a,uint32(z))=eN
eP=int32(*_u8(a,uint32(V)+4))
if eP&64!=0{goto s
}
eQ= *_i32(a,uint32(V))
*_i32(a,uint32(V))=eQ-1
s:switch T&-9-1{case 0:goto at
case 1:goto au
default:case 4:goto av
case 5:goto aw
}
if j==4{goto ax
}
b1=6639
ay:r=b1
d:b2=U<<2
*_i32(a,uint32(i+b2))=z
b3=4
*_i32(a,uint32(b2+w-b3))=r
aU=1
al=0
am=U+aU
an=b3
aV=aU
aW=aU
goto f
M:bT= *_i32(a,uint32(S))
eL=int32(*_u8(a,uint32(bT)+16))
z=bT+8
bU=eL
goto N
av:if j==4{goto az
}
b0=6638
aA:r=b0
goto d
aw:if j==4{goto aB
}
bY=6636
aC:if T&8!=0{r=bY
goto d
}
if j==4{goto aD
}
bZ=6637
aE:r=bZ
goto d
au:if j==4{goto aF
}
bW=6634
aG:if T&8!=0{r=bW
goto d
}
if j==4{goto aH
}
bX=6635
aI:r=bX
goto d
at:if j==4{goto aJ
}
bV=6633
aK:r=bV
goto d
aJ:bV=6619
goto aK
aF:bW=6621
goto aG
aH:bX=6620
goto aI
aB:bY=6623
goto aC
aD:bZ=6622
goto aE
az:b0=6624
goto aA
ax:b1=6625
goto ay
as:if aT!=1{eu=y+1
goto n
}
if bJ==3{goto aL
}
b4=4
aM:al=T
am=U
an=b4
aV=aS
aW=0
goto f
aL:b4=3
goto aM
ao:ca=b9-1
if ca!=0{aX=aX+4
b9=ca
goto an
}
goto o
R:Fn11415(m,w)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
Fn11415(m,i)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
return
U:if o!=0{goto aN
}
ch=6638
aO:s=ch
goto c
V:if o!=0{goto aP
}
cf=6636
aQ:if ao&8!=0{s=cf
goto c
}
if o!=0{goto aR
}
cg=6637
aS:s=cg
goto c
T:if o!=0{goto aT
}
cd=6634
aU:if ao&8!=0{s=cd
goto c
}
if o!=0{goto aV
}
ce=6635
aW:s=ce
goto c
S:if o!=0{goto aX
}
cc=6633
aY:s=cc
goto c
aX:cc=6619
goto aY
aT:cd=6621
goto aU
aV:ce=6620
goto aW
aP:cf=6623
goto aQ
aR:cg=6622
goto aS
aN:ch=6624
goto aO
W:ci=6625
goto X
Y:cl=96
A=e
B=aY
cm=cb
aZ: *_i32(a,uint32(A))=B
*_i32(a,uint32(A+12))=B+(c*cl+cl)
*_i32(a,uint32(A+8))=B+(c<<6- -64)
cn=4
*_i32(a,uint32(A+cn))=B+(c<<5+32)
aZ=cm+cn
if d&-4!=aZ{A=A+16
B=B+(c<<7+128)
cm=aZ
goto aZ
}
if cj==0{goto ab
}
a0=aZ
goto Z
ac:if c!=1{goto a0
}
cv=a3
a1:cw=cv<<2
fb= *_i32(a,uint32(cw+i))
a7= *_i32(a,uint32(fb))
*_i32(a,uint32(C+cw))=a7
fc= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=fc+1
a2:W=0
a3:D= *_i32(a,uint32(C+W<<2))
ar= *_i32(a,uint32(D)+20)
fd=int32(*_u8(a,uint32(D)+8))
if fd&4!=0{goto a4
}
if ar==0{goto g
}
fj= *_i32(a,uint32(D)+16)
cA=0
t=fj
cB=ar
cC=cA
av=cA
a5:fk=int32(*_u8(a,uint32(t+8)))
if fk!=0{goto a6
}
a9=cB
cD=av
a7:cE=cC+1
if uint32(cE)<uint32(a9){t=t+32
cB=a9
cC=cE
av=cD
goto a5
}
g:cF=W+1
if cF!=c{W=cF
goto a3
}
goto ad
a0:ap=C
aq=i
cr=a3
a8:e7= *_i32(a,uint32(aq))
a4= *_i32(a,uint32(e7))
*_i32(a,uint32(ap))=a4
e8= *_i32(a,uint32(a4))
cs=1
*_i32(a,uint32(a4))=e8+cs
ct=4
e9= *_i32(a,uint32(aq+ct))
a5= *_i32(a,uint32(e9))
*_i32(a,uint32(ap+ct))=a5
fa= *_i32(a,uint32(a5))
*_i32(a,uint32(a5))=fa+cs
cu=8
a6=cr+2
if c&-2!=a6{ap=ap+cu
aq=aq+cu
cr=a6
goto a8
}
if c&1==0{goto a2
}
cv=a6
goto a1
a4:if ar==0{goto g
}
fe= *_i32(a,uint32(D)+16)
as=fe
cx=ar
at=0
bK=0
a9:cy=as+8
ff=int32(*_u8(a,uint32(cy)))
if ff!=0{goto ba
}
a8=cx
cz=at
bb:ex=bK+1
if uint64(ex)<uint64(base.I64_extend_i32_u(a8)){as=as+16
cx=a8
at=cz
bK=ex
goto a9
}
goto g
ba:gZ= *_i64(a,uint32(as))
fg= *_i32(a,uint32(e+at<<2))
au=fg+W<<5
fh= *_i32(a,uint32(cy))
*_i32(a,uint32(au)+8)=fh
*_i64(a,uint32(au))=gZ
*_i64(a,uint32(au)+16)=bK
*_i32(a,uint32(au)+24)=0
fi= *_i32(a,uint32(D)+20)
a8=fi
cz=at+1
goto bb
a6:fl= *_i32(a,uint32(e+av<<2))
aw=fl+W<<5
g0= *_i64(a,uint32(t)+24)
*_i64(a,uint32(aw)+24)=g0
g1= *_i64(a,uint32(t)+16)
*_i64(a,uint32(aw)+16)=g1
g2= *_i64(a,uint32(t)+8)
*_i64(a,uint32(aw)+8)=g2
g3= *_i64(a,uint32(t))
*_i64(a,uint32(aw))=g3
fm= *_i32(a,uint32(D)+20)
a9=fm
cD=av+1
goto a7
ae:ax=c<<5
E=cH
F=e
bc:fn= *_i32(a,uint32(F))
cI=fn+ax
*_i32(a,uint32(cI)+12)=E
ay=0
*_i32(a,uint32(cI)+8)=ay
cJ=4
fo= *_i32(a,uint32(F+cJ))
cK=fo+ax
*_i32(a,uint32(cK)+12)=E+1
*_i32(a,uint32(cK)+8)=ay
fp= *_i32(a,uint32(F+8))
cL=fp+ax
*_i32(a,uint32(cL)+12)=E+2
*_i32(a,uint32(cL)+8)=ay
fq= *_i32(a,uint32(F+12))
cM=fq+ax
*_i32(a,uint32(cM)+12)=E+3
*_i32(a,uint32(cM)+8)=ay
ba=E+cJ
if ba!=d&-4{E=ba
F=F+16
goto bc
}
if cG==0{goto ah
}
bb=ba
goto af
ai:if c!=0{goto bd
}
be: *_i32(a,uint32(l1)+8)=3
goto aj
bd:cR=1
G=0
bf:b= *_i32(a,uint32(C+G<<2))
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(d)
*_i32(a,uint32(b)+20)=d
cS=0
*_i32(a,uint32(b)+32)=cS
fu=int32(*_u8(a,uint32(b)+8))
if fu&4==cS{goto bg
}
ec=0
if d!=1{goto bh
}
bH=ec
bi:gI= *_i32(a,uint32(e+bH<<2))
ek=gI+G<<5
hc= *_i64(a,uint32(ek))
gJ= *_i32(a,uint32(b)+16)
el=gJ+bH<<4
gK= *_i32(a,uint32(ek)+8)
*_i32(a,uint32(el)+8)=gK
*_i64(a,uint32(el))=hc
h:em=G+1
if em!=c{G=em
goto bf
}
goto be
bg:cT=0
cU=cT
X=cT
cV=1
bj:az=X<<5
aA=0
be=e+X<<2
bk:fv= *_i32(a,uint32(b)+16)
aB=fv+az
fw= *_i32(a,uint32(be))
aC=fw+G<<5
g4= *_i64(a,uint32(aC)+24)
*_i64(a,uint32(aB)+24)=g4
g5= *_i64(a,uint32(aC)+16)
*_i64(a,uint32(aB)+16)=g5
g6= *_i64(a,uint32(aC)+8)
*_i64(a,uint32(aB)+8)=g6
g7= *_i64(a,uint32(aC))
*_i64(a,uint32(aB))=g7
cW=aA+cU
fx= *_i32(a,uint32(b)+16)
cX=fx+az
fy= *_i32(a,uint32(cX+24))
if fy!=0{goto bl
}
*_i64(a,uint32(cX+16))=base.I64_extend_i32_u(cW)
cY=aA+1
if d-X!=cY{az=az+32
aA=cY
be=be+4
goto bk
}
if cV==0{goto t
}
Fn13269(m,b)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
goto h
bm:bf=0
fA= *_i32(a,uint32(b)+24)
if fA==bf{goto bn
}
fL= *_i32(a,uint32(b)+12)
de=fL<<2
df=0-de
if df!=0{goto bo
}
bp:Y= *_i32(a,uint32(b)+16)
Z= *_i32(a,uint32(b)+20)
fN= *_i32(a,uint32(b)+24)
if Z==fN{goto bq
}
fU=int32(*_u8(a,uint32(Y)+8))
if fU==0{goto br
}
aF=0
dl=bf
bs:bi=aF+Y
fV= *_i32(a,uint32(b)+12)
fW= *_i32(a,uint32(bi+16))
dm=(fV|fW)<<2
fX= *_i32(a,uint32(b)+16)
fY= *_i32(a,uint32(dm+fX))
*_i32(a,uint32(bi+12))=fY
fZ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(fZ+dm))=aF
bj=dl+1
bk= *_i32(a,uint32(b)+20)
if uint32(bk)<=uint32(bj){goto bt
}
dn=aF+32
f0=int32(*_u8(a,uint32(bi+40)))
if f0!=0{aF=dn
dl=bj
goto bs
}
f=bk
h=bj
aa=dn+Y
bu:f1=int32(*_u8(a,uint32(b)+10))
if f1==0{goto bv
}
dv= *(*int32)(unsafe.Add(a,_consts[65]))
if dv==0{bu=f
goto u
}
ab= *(*int32)(unsafe.Add(a,_consts[66]))
bo=12
dw=dv*bo
dx=dw-bo
f8=base.I32_div_u_s(dx,bo)
if f8&1==0{goto bw
}
dB=ab
bq=f
bx:if uint32(dx)<12{bu=bq
goto u
}
J=dB
ac=bq
by:ga= *_i32(a,uint32(J))
if b==ga{goto bz
}
ad=ac
bA:gb= *_i32(a,uint32(J+12))
if b==gb{goto bB
}
bt=ad
bC:dG=J+24
if dG!=ab+dw{J=dG
ac=bt
goto by
}
bu=bt
u:dH=h+1
if uint32(f)<=uint32(dH){ak=h
goto i
}
q=aa
ae=dH
dI=f
af=bu
k=h
K=aa
bD:dJ= *_i32(a,uint32(K)+40)
if dJ!=0{goto bE
}
d2=q
bD=dI
d3=af
bE=k
bF:d4=ae+1
if uint32(d4)<uint32(bD){q=d2
ae=d4
dI=bD
af=d3
k=bE
K=K+32
goto bD
}
ak=bE
i: *_i32(a,uint32(b)+20)=ak
aK=ak
bG:gu=int32(*_u8(a,uint32(b)+10))
if gu==0{goto b
}
d5= *(*int32)(unsafe.Add(a,_consts[65]))
if d5==0{goto b
}
P= *(*int32)(unsafe.Add(a,_consts[66]))
bF=12
d6=d5*bF
d7=d6-bF
gv=base.I32_div_u_s(d7,bF)
if gv&1==0{goto bH
}
d8=P
bI:if uint32(d7)<12{goto b
}
Q=d8
bJ:gy= *_i32(a,uint32(Q))
if gy!=b{goto v
}
d9=Q+4
gz= *_i32(a,uint32(d9))
if gz!=Z{goto v
}
*_i32(a,uint32(d9))=aK
v:gA= *_i32(a,uint32(Q+12))
if gA!=b{goto w
}
ea=Q+16
gB= *_i32(a,uint32(ea))
if gB!=Z{goto w
}
*_i32(a,uint32(ea))=aK
w:eb=Q+24
if eb!=P+d6{Q=eb
goto bJ
}
b:goto h
t:goto bm
bl:cZ=aA+X
if cZ+(cR-d)!=0{cU=cW
X=cZ+1
cV=0
goto bj
}
goto t
bn:fB=int32(*_u8(a,uint32(b)+8))
if fB&8!=0{goto b
}
c0=0
*_i32(a,uint32(b)+20)=c0
fC= *_i32(a,uint32(b)+12)
c1=fC<<2
c2=c0-c1
if c2!=0{goto bK
}
bL:c3=0
*_i32(a,uint32(b)+32)=c3
fE=int32(*_u8(a,uint32(b)+10))
if fE==c3{goto b
}
c4= *(*int32)(unsafe.Add(a,_consts[65]))
if c4==0{goto b
}
bg= *(*int32)(unsafe.Add(a,_consts[66]))
bh=12
c5=c4*bh
c6=c5-bh
fF=base.I32_div_u_s(c6,bh)
c7=(fF+1)&3
if c7!=0{goto bM
}
dc=bg
bN:if uint32(c6)<36{goto b
}
g=dc
bO:fH= *_i32(a,uint32(g))
if b==fH{goto bP
}
bQ:fI= *_i32(a,uint32(g+12))
if b==fI{goto bR
}
bS:fJ= *_i32(a,uint32(g+24))
if b==fJ{goto bT
}
bU:fK= *_i32(a,uint32(g+36))
if b==fK{goto bV
}
bW:dd=g+48
if dd!=c5+bg{g=dd
goto bO
}
goto b
bK:fD= *_i32(a,uint32(b)+16)
base.MemoryFill(m,fD+c1,int32(255),c2)
goto bL
bM:aD=bg
c8=c7*12
bX:fG= *_i32(a,uint32(aD))
if b==fG{goto bY
}
bZ:c9=12
da=aD+c9
db=c8-c9
if db!=0{aD=da
c8=db
goto bX
}
dc=da
goto bN
bY: *_i32(a,uint32(aD+4))=0
goto bZ
bP: *_i32(a,uint32(g+4))=0
goto bQ
bR: *_i32(a,uint32(g+16))=0
goto bS
bT: *_i32(a,uint32(g+28))=0
goto bU
bV: *_i32(a,uint32(g+40))=0
goto bW
bo:fM= *_i32(a,uint32(b)+16)
base.MemoryFill(m,fM+de,int32(255),df)
goto bp
bq:dg=0
aE=dg
dh=dg
b0:di=aE+Y
fO= *_i32(a,uint32(b)+12)
fP= *_i32(a,uint32(di+16))
dj=(fO|fP)<<2
fQ= *_i32(a,uint32(b)+16)
fR= *_i32(a,uint32(dj+fQ))
*_i32(a,uint32(di+12))=fR
fS= *_i32(a,uint32(b)+16)
*_i32(a,uint32(fS+dj))=aE
dk=dh+1
fT= *_i32(a,uint32(b)+20)
if uint32(dk)<uint32(fT){aE=aE+32
dh=dk
goto b0
}
goto b
bt:aK=bk
goto bG
br:f=Z
h=bf
aa=Y
goto bu
bv:do=h+1
if uint32(f)<=uint32(do){ak=h
goto i
}
H=aa+32
bl=do
dp=f
I=h
p=aa
b1:dq= *_i32(a,uint32(H+8))
if dq!=0{goto b2
}
bm=dp
bn=I
dt=p
b3:du=bl+1
if uint32(du)<uint32(bm){H=H+32
bl=du
dp=bm
I=bn
p=dt
goto b1
}
ak=bn
goto i
b2:g8= *_i64(a,uint32(H))
*_i32(a,uint32(p)+8)=dq
*_i64(a,uint32(p))=g8
ey= *_i64(a,uint32(H+16))
*_i64(a,uint32(p)+16)=ey
f2= *_i32(a,uint32(H+24))
*_i32(a,uint32(p)+24)=f2
f3= *_i32(a,uint32(b)+12)
dr=(f3|base.I32_wrap_i64(ey))<<2
f4= *_i32(a,uint32(b)+16)
f5= *_i32(a,uint32(dr+f4))
*_i32(a,uint32(p)+12)=f5
f6= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f6+dr))=I<<5
ds= *_i32(a,uint32(b)+32)
if uint32(ds)<=uint32(I){goto x
}
if uint32(bl)<uint32(ds){goto x
}
*_i32(a,uint32(b)+32)=I
x:f7= *_i32(a,uint32(b)+20)
bm=f7
bn=I+1
dt=p+32
goto b3
bw:f9= *_i32(a,uint32(ab))
if b==f9{goto b4
}
dA=f
b5:dB=ab+12
bq=dA
goto bx
b4:bp= *_i32(a,uint32(ab)+4)
if uint32(bp)<uint32(f){goto b6
}
dy=f
b7:if uint32(h)<uint32(bp){goto b8
}
dz=f
b9:dA=dz
goto b5
b6:dy=bp
goto b7
b8:dz=dy
goto b9
bz:br= *_i32(a,uint32(J+4))
if uint32(br)<uint32(ac){goto ca
}
dC=ac
cb:if uint32(h)<uint32(br){goto cc
}
dD=ac
cd:ad=dD
goto bA
ca:dC=br
goto cb
cc:dD=dC
goto cd
bB:bs= *_i32(a,uint32(J+16))
if uint32(bs)<uint32(ad){goto ce
}
dE=ad
cf:if uint32(h)<uint32(bs){goto cg
}
dF=ad
ch:bt=dF
goto bC
ce:dE=bs
goto cf
cg:dF=dE
goto ch
bE:g9= *_i64(a,uint32(K)+32)
*_i32(a,uint32(q)+8)=dJ
*_i64(a,uint32(q))=g9
ez= *_i64(a,uint32(K)+48)
*_i64(a,uint32(q)+16)=ez
gc= *_i32(a,uint32(K)+56)
*_i32(a,uint32(q)+24)=gc
gd= *_i32(a,uint32(b)+12)
dK=(gd|base.I32_wrap_i64(ez))<<2
ge= *_i32(a,uint32(b)+16)
gf= *_i32(a,uint32(dK+ge))
*_i32(a,uint32(q)+12)=gf
gg= *_i32(a,uint32(b)+16)
*_i32(a,uint32(gg+dK))=k<<5
dL= *_i32(a,uint32(b)+32)
if uint32(dL)<=uint32(k){goto y
}
if uint32(ae)<uint32(dL){goto y
}
*_i32(a,uint32(b)+32)=k
y:if uint32(ae)<uint32(af){goto ci
}
l= *(*int32)(unsafe.Add(a,_consts[66]))
aG=12
ag=l+aG
bv= *(*int32)(unsafe.Add(a,_consts[65]))
dM=bv*aG
dN=l+dM
bw=dM-aG
gi=base.I32_div_u_s(bw,aG)
dO=gi&1
ah=af
cj:gj=int32(*_u8(a,uint32(b)+10))
if gj==0{goto z
}
if bv==0{goto ck
}
if dO!=0{aH=l
goto j
}
gk= *_i32(a,uint32(l))
if gk!=b{aH=ag
goto j
}
gl= *_i32(a,uint32(l)+4)
if gl!=ah{aH=ag
goto j
}
*_i32(a,uint32(l)+4)=k
aH=ag
j:if uint32(bw)<12{goto z
}
L=aH
cl:gm= *_i32(a,uint32(L))
if gm!=b{goto A
}
dP=L+4
gn= *_i32(a,uint32(dP))
if gn!=ah{goto A
}
*_i32(a,uint32(dP))=k
A:gp= *_i32(a,uint32(L+12))
if gp!=b{goto B
}
dQ=L+16
gq= *_i32(a,uint32(dQ))
if gq!=ah{goto B
}
*_i32(a,uint32(dQ))=k
B:dR=L+24
if dR!=dN{L=dR
goto cl
}
z:n= *_i32(a,uint32(b)+20)
if bv==0{goto cm
}
bx=ah+1
if dO!=0{bz=l
aI=n
goto C
}
gr= *_i32(a,uint32(l))
if gr!=b{bz=ag
aI=n
goto C
}
by= *_i32(a,uint32(l)+4)
if uint32(by)<uint32(n){goto cn
}
dS=n
co:if uint32(by)<uint32(bx){goto cp
}
dT=dS
cq:bz=ag
aI=dT
C:if uint32(bw)<12{aJ=n
O=aI
goto k
}
ai=aI
N=bz
cr:gs= *_i32(a,uint32(N))
if b==gs{goto cs
}
aj=ai
ct:gt= *_i32(a,uint32(N+12))
if b==gt{goto cu
}
bC=aj
cv:dY=N+24
if dY!=dN{ai=bC
N=dY
goto cr
}
aJ=n
O=bC
k:if uint32(O)<=uint32(ae){ah=O
goto cj
}
d0=aJ
d1=O
cw:d2=q+32
bD=d0
d3=d1
bE=k+1
goto bF
ci:gh= *_i32(a,uint32(b)+20)
d0=gh
d1=af
goto cw
ck:dZ= *_i32(a,uint32(b)+20)
aJ=dZ
O=dZ
goto k
cm:aJ=n
O=n
goto k
cn:dS=by
goto co
cp:dT=n
goto cq
cs:bA= *_i32(a,uint32(N+4))
if uint32(bA)<uint32(ai){goto cx
}
dU=ai
cy:if uint32(bA)<uint32(bx){goto cz
}
dV=dU
cA:aj=dV
goto ct
cx:dU=bA
goto cy
cz:dV=ai
goto cA
cu:bB= *_i32(a,uint32(N+16))
if uint32(bB)<uint32(aj){goto cB
}
dW=aj
cC:if uint32(bB)<uint32(bx){goto cD
}
dX=dW
cE:bC=dX
goto cv
cB:dW=bB
goto cC
cD:dX=aj
goto cE
bH:gw= *_i32(a,uint32(P))
if gw!=b{goto D
}
gx= *_i32(a,uint32(P)+4)
if gx!=Z{goto D
}
*_i32(a,uint32(P)+4)=aK
D:d8=P+12
goto bI
bh:aL=0
aM=e
ed=ec
cF:ee=G<<5
gC= *_i32(a,uint32(aM))
ef=ee+gC
ha= *_i64(a,uint32(ef))
gD= *_i32(a,uint32(b)+16)
eg=gD+aL
eh=8
gE= *_i32(a,uint32(ef)+8)
*_i32(a,uint32(eg+eh))=gE
*_i64(a,uint32(eg))=ha
gF= *_i32(a,uint32(aM+4))
ei=gF+ee
hb= *_i64(a,uint32(ei))
gG= *_i32(a,uint32(b)+16)
ej=gG+aL
gH= *_i32(a,uint32(ei)+8)
*_i32(a,uint32(ej+24))=gH
*_i64(a,uint32(ej+16))=hb
bG=ed+2
if d&-2!=bG{aL=aL+32
aM=aM+eh
ed=bG
goto cF
}
if d&cR==0{goto h
}
bH=bG
goto bi
ak:bI=C
en=c
cG:u= *_i32(a,uint32(bI))
gL= *_i32(a,uint32(u))
eo=gL-1
*_i32(a,uint32(u))=eo
if eo==0{goto cH
}
ep= *_i32(a,uint32(u)+4)
if ep==26{goto cI
}
er=u
es=ep
cJ:if es&-1008!=0{goto l
}
Fn13207(m,er)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
l:et=en-1
if et!=0{bI=bI+4
en=et
goto cG
}
goto al
cH:Fn13315(m,u)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
goto l
cI:gN=int32(*_u8(a,uint32(u)+17))
if gN&2==0{goto l
}
eq= *_i32(a,uint32(u)+8)
gO= *_i32(a,uint32(eq)+4)
er=eq
es=gO
goto cJ
}
func Fn9302(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,dd,b,bl,de,ab,bm,df,bn,bo,dg,dh,bp,q,ac,ad int32
var bq,di,br,bs,dj,dk,bt,D,g,ae,bu,bv,dl,dm,dn,r int32
var af,bw,bx,by,do,dp,dq,R,bz,E,bA,bB,dr,bC,ds,ag int32
var dt,F,d,G,e,f,bD,H,ah,bE,s,du,dv,t,bF,bG int32
var bH,dw,dx,bI,dy,I,h,k,dz,bJ,bK,aS,ai,dA,bL,bM int32
var bN,aT,aj,dB,bO,A,l,dC,dD,aU,aV,S,T,n,dE,bP int32
var bQ,ak,aW,dF,bR,bS,bT,al,aX,dG,bU,o,B,dH,dI,am int32
var an,aY,ao,ap,bV,aZ,a0,a1,aq,ar,p,dJ,bW,bX,as,a2 int32
var dK,bY,bZ,b0,at,a3,dL,b1,i,J,dM,dN,b2,dO,K,U int32
var dP,b3,u,dQ,b4,b5,b6,au,b7,b8,dR,b9,dS,av,dT,dU int32
var ca,dV,dW,cb,L,dX,cc,cd,ce,aw,cf,cg,dY,ch,dZ,ax int32
var ay,N,d0,ci,cj,ck,az,d1,cl,v,j,w,d2,d3,cm,a4 int32
var aA,d4,a5,a6,V,cn,a7,co,cp,cq,a8,d5,cr,cs,ct,d6 int32
var O,d7,d8,d9,ea,eb,ec,ed,cu,ee,cv,cw,cx,cy,cz,cA int32
var cB,ef,aB,aC,W,eg,eh,aD,a9,ei,cC,ej,aE,ba,ek,cD int32
var aF,cE,el,em,cF,en,eo,ep,x,aG,C,eq,cG,cH,P,er int32
var cI,cJ,aH,X,bb,es,cK,et,cL,eu,cM,ev,ew,cN,ex,cO int32
var cP,aI,aJ,aK,aL,ey int32
var ez,eA,eB,cQ,eC,cR,bc,aM,cS,cT,cU,cV,eD,eE,Y,bd int64
var cW,cX,cY,cZ,be,c,eF,eG,eH,Z,bf,c0,c1,c2,c3,aN int64
var aO,aa,c4,bg,c5,bh,aP,eI,eJ,aQ,y,aR,c6,c7,c8,c9 int64
var Q,da,db,dc,bi,bj,bk int64
_,_=d7,d9
z=0
dd=m.G0
b=dd-48
m.G0=b
bl= *_i32(a,uint32(l0)+28)
if uint32(bl-5)<=4294967293{goto B
}
ab=l0+48
bm=int32(*_u8(a,uint32(l0)+56))
if bm!=6{goto C
}
dh= *_i32(a,uint32(ab))
bp=dh
D:q=bp
ac=0
E:ad=l0- -64
bq=int32(*_u8(a,uint32(l0)+72))
if bq!=6{goto F
}
dk= *_i32(a,uint32(ad))
bt=dk
G:D=bt
g=0
H:ae=l0+80
bu=int32(*_u8(a,uint32(l0)+88))
if bu!=7{goto I
}
dn= *_i32(a,uint32(ae))
r=dn
J:if bl==3{goto q
}
af=l0+96
bw=int32(*_u8(a,uint32(l0)+104))
if bw!=7{goto K
}
dq= *_i32(a,uint32(af))
R=dq
r:bz=0
if q==bz{E=R
bA=bz
goto s
}
if r!=0{goto t
}
if R!=0{goto L
}
eB= *_i64(a,uint32(b)+24)
if R!=0{goto M
}
cQ=eB
N:aQ=cQ
O:aB= *_i32(a,uint32(q)+16)
y=base.I64_extend_i32_u(aB)
aR= *_i64(a,uint32(b)+32)
if aR<0{goto P
}
if uint64(aR)<uint64(y){goto Q
}
c9=y
R:Q=c9
S:da=aQ-Q+y
db=0
if db<da{goto T
}
dc=db
U:if aQ<0{goto V
}
bi=aQ
W:if uint64(bi)<uint64(y){goto X
}
bj=y
Y:if uint64(y)<uint64(Q+bj){goto Z
}
bk=bj
aa:aC=0
if g==aC{x=aC
aG=aB
C=D
goto m
}
W= *_i32(a,uint32(g)+20)
eg=int32(*_u8(a,uint32(g)+8))
if eg&4!=0{goto ab
}
if W==0{goto e
}
ej= *_i32(a,uint32(g)+16)
aE=ej
ba=0
ac:ek=int32(*_u8(a,uint32(aE+8)))
if ek!=0{aF=aE
cE=ba
goto u
}
cD=ba+1
if cD!=W{aE=aE+32
ba=cD
goto ac
}
e:ep= *(*int32)(unsafe.Add(a,_consts[26]))
x=aC
aG=aB
C=ep
m:eq= *_i32(a,uint32(C)+16)
cG=base.I32_wrap_i64(bk)
cH=eq+(aG-cG)
P=Fn11465(m,1,cH,24)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
*_i32(a,uint32(P)+16)=cH
*_i64(a,uint32(P)+8)=0
*_i64(a,uint32(P))=94489280513
cI=20
cJ=q+cI
aH=P+cI
X=base.I32_wrap_i64(Q)
if X!=0{goto ad
}
ae:bb= *_i32(a,uint32(C)+16)
if bb!=0{goto af
}
cK=0
ag:et= *_i32(a,uint32(q)+16)
cL=et-base.I32_wrap_i64(bk+Q)
if cL!=0{goto ah
}
ai:eu= *_i32(a,uint32(P)+16)
cM=0
*_u8(a,uint32(aH+eu))=uint8(cM)
if x==cM{goto n
}
ev=int32(*_u8(a,uint32(x)+4))
if ev&64!=0{goto n
}
ew= *_i32(a,uint32(x))
cN=ew-1
*_i32(a,uint32(x))=cN
if cN!=0{goto n
}
Fn11415(m,x)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=P
c:m.G0=b+48
return
f:Fn11503(m,aI,aL,0,aJ,aK)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
goto c
B:Fn11502(m,3,4)
a=m.M
de=m.ExcPending
if de==0{aI=1
aJ=0
aK=z
aL=z
goto f
}
a:return
v:aI=9
aJ=26
aK=cO
aL=cP
goto f
C:if bm==7{goto aj
}
bn=1
bo=Fn11520(m,ab,bn)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if bo!=0{bp=bo
goto D
}
cO=ab
cP=bn
goto v
aj:df= *_i32(a,uint32(ab))
q=0
ac=df
goto E
F:if bq==7{goto ak
}
br=2
bs=Fn11520(m,ad,br)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if bs==0{cO=ad
cP=br
goto v
}
bt=bs
goto G
ak:di= *_i32(a,uint32(ad))
D=z
g=di
goto H
w:r=0
goto J
I:if bu==4{goto al
}
bv=3
dl=Fn11526(m,ae,b+32,bv)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl!=0{goto w
}
aI=9
aJ=8
aK=ae
aL=bv
goto f
al:ez= *_i64(a,uint32(ae))
*_i64(a,uint32(b)+32)=ez
goto w
t:Fn11510(m,3,8849254,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto c
am:if r!=0{goto t
}
eJ=int64(*_u32(a,uint32(q)+16))
aQ=eJ
goto O
an:F=bB
d=ag
G=ag
e=ag
f=ag
bD=z
H=z
ah=z
bE=bC
s=ds
ao:du=int32(*_u8(a,uint32(ac)+8))
if du&4!=0{goto ap
}
dv= *_i32(a,uint32(s)+24)
eC= *_i64(a,uint32(s)+16)
t=dv
cR=eC
bF=ah
bG=s+32
aq:bH=int32(*_u8(a,uint32(s)+8))
if bH!=0{goto ar
}
cv=F
cw=d
cx=G
cy=e
cz=f
cA=H
as:cB=bE-1
if cB!=0{F=cv
d=cw
G=cx
e=cy
f=cz
bD=t
H=cA
ah=bF
bE=cB
s=bG
goto ao
}
goto c
L:Fn11510(m,4,8849254,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto c
s:bB=Fn13254(m)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bB
bC= *_i32(a,uint32(ac)+20)
if bC==0{goto c
}
ds= *_i32(a,uint32(ac)+16)
ag=0
goto an
q:if q!=0{goto am
}
E=z
bA=1
goto s
K:switch bw-1{case 0:goto q
default:case 3:goto at
}
bx=9
by=4
do=Fn11526(m,af,b+24,by)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if do==0{aI=bx
aJ=bx
aK=af
aL=by
goto f
}
R=0
goto r
at:eA= *_i64(a,uint32(af))
*_i64(a,uint32(b)+24)=eA
R=0
goto r
M:cQ=0
goto N
ap:t=bD
cR=base.I64_extend_i32_u(ah)
bF=ah+1
bG=s+16
goto aq
ar:dw= *(*int32)(unsafe.Add(a,_consts[67]))
if dw!=0{goto c
}
if bH==6{goto au
}
bI=Fn13655(m,s)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
I=bI
h=bI
av:if r!=0{goto aw
}
bc=int64(*_u32(a,uint32(h)+16))
aM= *_i64(a,uint32(b)+32)
if aM<0{goto ax
}
if uint64(aM)<uint64(bc){goto ay
}
cV=bc
az:aU=d
be=cV
aV=H
x:c=be
S=aU
T=aV
g:if E!=0{goto aA
}
if bA!=0{ao=G
ap=f
goto h
}
eH= *_i64(a,uint32(b)+24)
am=G
Z=eH
an=f
y:aY= *_i32(a,uint32(h)+16)
bf=base.I64_extend_i32_u(aY)
if 0<=Z{aZ=aY
a0=am
aN=Z
a1=an
aO=bf
goto z
}
c0=Z-c+bf
c1=0
if c1<c0{goto aB
}
c2=c1
aC:aZ=aY
a0=am
aN=c2
a1=an
aO=bf
z:if uint64(aO)<uint64(c+aN){goto aD
}
aa=aN
aE:aq=base.I32_wrap_i64(aa)
ar=aZ-aq
if g!=0{goto aF
}
dW= *_i32(a,uint32(D)+16)
cb=dW+ar
L=Fn11465(m,1,cb,24)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(L)+16)=cb
*_i64(a,uint32(L)+8)=0
*_i64(a,uint32(L))=94489280513
cc=20
cd=h+cc
ce=L+cc
aw=base.I32_wrap_i64(c)
if aw!=0{goto aG
}
aH:cf=aw+ce
cg= *_i32(a,uint32(D)+16)
if cg!=0{goto aI
}
aJ:dY= *_i32(a,uint32(h)+16)
ch=dY-base.I32_wrap_i64(c+aa)
if ch==0{v=F
j=L
w=e
goto b
}
dZ= *_i32(a,uint32(D)+16)
base.MemoryCopy(m,cf+dZ,aw+cd+aq,ch)
v=F
j=L
w=e
b:d2= *_i32(a,uint32(j)+16)
d3=0
*_u8(a,uint32(j+d2)+20)=uint8(d3)
if t!=0{goto aK
}
Fn11562(m,l1,cR,j)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
A:if I==0{goto o
}
ec=int32(*_u8(a,uint32(I)+4))
if ec&64!=0{goto o
}
ed= *_i32(a,uint32(I))
cu=ed-1
*_i32(a,uint32(I))=cu
if cu!=0{goto o
}
Fn11415(m,I)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
o:cv=v
cw=S
cx=a0
cy=w
cz=a1
cA=T
goto as
au:dx= *_i32(a,uint32(s))
I=0
h=dx
goto av
i:if uint32(k)<=uint32(A){goto aL
}
dC=int32(*_u8(a,uint32(l)+8))
if dC==4{goto aM
}
eE=Fn13641(m,l,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Y=eE
aN:bd=int64(*_u32(a,uint32(h)+16))
if Y<0{goto aO
}
if uint64(Y)<uint64(bd){goto aP
}
cZ=bd
aQ:c=cZ
S=A+1
T=l
goto g
aR:if uint32(k)<=uint32(d){A=d
l=H
goto i
}
bM= *_i32(a,uint32(r)+16)
bN=5
aT=d
aj=bM+d<<(uint(bN)%32)
aS:dB=int32(*_u8(a,uint32(aj+8)))
if dB!=0{goto aT
}
bO=aT+1
if k!=bO{aT=bO
aj=aj+32
goto aS
}
c=0
S=k
T=bM+k<<(uint(bN)%32)-32
goto g
aw:k= *_i32(a,uint32(r)+20)
dz=int32(*_u8(a,uint32(r)+8))
if dz&4==0{goto aR
}
if uint32(k)<=uint32(d){A=d
l=H
goto i
}
bJ= *_i32(a,uint32(r)+16)
bK=4
aS=d
ai=bJ+d<<(uint(bK)%32)
aU:dA=int32(*_u8(a,uint32(ai+8)))
if dA!=0{goto aV
}
bL=aS+1
if k!=bL{aS=bL
ai=ai+16
goto aU
}
c=0
S=k
T=bJ+k<<(uint(bK)%32)-16
goto g
aV:A=aS
l=ai
goto i
ax:cS=bc+aM
cT=0
if cT<cS{goto aW
}
cU=cT
aX:aU=d
be=cU
aV=H
goto x
aW:cU=cS
goto aX
ay:cV=aM
goto az
aT:A=aT
l=aj
goto i
aL:aU=A
be=0
aV=l
goto x
aM:eD= *_i64(a,uint32(l))
Y=eD
goto aN
aO:cW=Y+bd
cX=0
if cX<cW{goto aY
}
cY=cX
aZ:c=cY
S=A+1
T=l
goto g
aY:cY=cW
goto aZ
aP:cZ=Y
goto aQ
h:bV= *_i32(a,uint32(h)+16)
c3=base.I64_extend_i32_u(bV)
aZ=bV
a0=ao
aN=c3
a1=ap
aO=c3
goto z
aA:n= *_i32(a,uint32(E)+20)
dE=int32(*_u8(a,uint32(E)+8))
if dE&4!=0{goto a0
}
if uint32(n)<=uint32(f){o=G
B=f
goto j
}
bS= *_i32(a,uint32(E)+16)
bT=5
al=bS+f<<(uint(bT)%32)
aX=f
a1:dG=int32(*_u8(a,uint32(al+8)))
if dG!=0{o=al
B=aX
goto j
}
bU=aX+1
if n!=bU{al=al+32
aX=bU
goto a1
}
ao=bS+n<<(uint(bT)%32)-32
ap=n
goto h
j:if uint32(n)<=uint32(B){ao=o
ap=B
goto h
}
dH=int32(*_u8(a,uint32(o)+8))
if dH==4{goto a2
}
eG=Fn13641(m,o,0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
am=o
Z=eG
an=B+1
goto y
a0:if uint32(n)<=uint32(f){o=G
B=f
goto j
}
bP= *_i32(a,uint32(E)+16)
bQ=4
ak=bP+f<<(uint(bQ)%32)
aW=f
a3:dF=int32(*_u8(a,uint32(ak+8)))
if dF!=0{o=ak
B=aW
goto j
}
bR=aW+1
if n!=bR{ak=ak+16
aW=bR
goto a3
}
ao=bP+n<<(uint(bQ)%32)-16
ap=n
goto h
a2:eF= *_i64(a,uint32(o))
am=o
Z=eF
an=B+1
goto y
aB:c2=c0
goto aC
aD:aa=aO-c
goto aE
p:N=Fn11465(m,1,ar,24)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
*_i32(a,uint32(N)+16)=ar
*_i64(a,uint32(N)+8)=0
*_i64(a,uint32(N))=94489280513
ci=20
cj=N+ci
ck=h+ci
az=base.I32_wrap_i64(c)
if az!=0{goto a4
}
a5:d1= *_i32(a,uint32(h)+16)
cl=d1-base.I32_wrap_i64(c+aa)
if cl==0{v=ax
j=N
w=ay
goto b
}
base.MemoryCopy(m,az+cj,az+ck+aq,cl)
v=ax
j=N
w=ay
goto b
aF:p= *_i32(a,uint32(g)+20)
dJ=int32(*_u8(a,uint32(g)+8))
if dJ&4!=0{goto a6
}
if uint32(p)<=uint32(e){i=F
J=e
goto k
}
bZ= *_i32(a,uint32(g)+16)
b0=5
at=bZ+e<<(uint(b0)%32)
a3=e
a7:dL=int32(*_u8(a,uint32(at+8)))
if dL!=0{i=at
J=a3
goto k
}
b1=a3+1
if p!=b1{at=at+32
a3=b1
goto a7
}
ax=bZ+p<<(uint(b0)%32)-32
ay=p
goto p
k:if uint32(p)<=uint32(J){ax=i
ay=J
goto p
}
dM=int32(*_u8(a,uint32(i)+8))
if dM==6{goto a8
}
b2=Fn13655(m,i)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
K=b2
U=b2
a9:dP= *_i32(a,uint32(U)+16)
b3=dP+ar
u=Fn11465(m,1,b3,24)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i32(a,uint32(u)+16)=b3
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
b4=20
b5=h+b4
b6=u+b4
au=base.I32_wrap_i64(c)
if au!=0{goto ba
}
bb:b7=au+b6
b8= *_i32(a,uint32(U)+16)
if b8!=0{goto bc
}
bd:dR= *_i32(a,uint32(h)+16)
b9=dR-base.I32_wrap_i64(c+aa)
if b9!=0{goto be
}
bf:av=J+1
if K==0{v=i
j=u
w=av
goto b
}
dT=int32(*_u8(a,uint32(K)+4))
if dT&64!=0{v=i
j=u
w=av
goto b
}
dU= *_i32(a,uint32(K))
ca=dU-1
*_i32(a,uint32(K))=ca
if ca!=0{v=i
j=u
w=av
goto b
}
Fn11415(m,K)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
v=i
j=u
w=av
goto b
a6:if uint32(p)<=uint32(e){i=F
J=e
goto k
}
bW= *_i32(a,uint32(g)+16)
bX=4
as=bW+e<<(uint(bX)%32)
a2=e
bg:dK=int32(*_u8(a,uint32(as+8)))
if dK!=0{i=as
J=a2
goto k
}
bY=a2+1
if p!=bY{as=as+16
a2=bY
goto bg
}
ax=bW+p<<(uint(bX)%32)-16
ay=p
goto p
a8:dN= *_i32(a,uint32(i))
K=0
U=dN
goto a9
ba:base.MemoryCopy(m,b6,b5,au)
goto bb
bc:base.MemoryCopy(m,b7,U+20,b8)
goto bd
be:dS= *_i32(a,uint32(U)+16)
base.MemoryCopy(m,b7+dS,au+b5+aq,b9)
goto bf
aG:base.MemoryCopy(m,ce,cd,aw)
goto aH
aI:base.MemoryCopy(m,cf,D+20,cg)
goto aJ
a4:base.MemoryCopy(m,cj,ck,az)
goto a5
aK: *_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=j
cm= *_i32(a,uint32(l1))
a4=int32(*_i8(a,uint32(t)+20))
if 57<a4{goto l
}
aA= *_i32(a,uint32(t)+16)
if a4<=47{goto bh
}
bi:a5=t+20
a6=b+40
V=0
cn=int32(*_u8(a,uint32(a5)))
a7=base.B2i32(cn==45)
co=a5+a7
c4=int64(*_i8(a,uint32(co)))
if base.B2i32(1<uint32(aA))&base.B2i32(c4==48)!=0{O=V
goto d
}
if 19<aA-a7{O=V
goto d
}
bg=c4-48
*_i64(a,uint32(a6))=bg
if cn==45{goto bj
}
cp=1
bk:if aA!=cp{goto bl
}
aP=bg
bm:d6=int32(*_u8(a,uint32(a5)))
if d6==45{goto bn
}
if aP<0{O=V
goto d
}
bo:O=1
d:if O==0{goto l
}
eI= *_i64(a,uint32(b)+40)
d7=Fn13303(m,cm,eI,b+8)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto A
l:d9=Fn13286(m,cm,t,b+8)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto A
bh:if a4!=45{goto l
}
d4=int32(*_u8(a,uint32(t)+21))
if uint32((d4-58)&255)<246{goto l
}
goto bi
bj:cp=2
goto bk
bl:cq=a7^ -1+aA
c5=bg
a8=co+1
bp:d5=int32(*_u8(a,uint32(a8)))
cr=d5-48
if 9<uint32(cr&255){O=V
goto d
}
bh=c5*10+base.I64_extend_i32_u(cr)&255
*_i64(a,uint32(a6))=bh
cs=1
ct=cq-cs
if ct!=0{cq=ct
c5=bh
a8=a8+cs
goto bp
}
aP=bh
goto bm
bn:if aP-1<0{O=V
goto d
}
*_i64(a,uint32(a6))=0-aP
goto bo
P:c6=y+aR
c7=0
if c7<c6{goto bq
}
c8=c7
br:Q=c8
goto S
bq:c8=c6
goto br
Q:c9=aR
goto R
T:dc=da
goto U
V:bi=dc
goto W
X:bj=bi
goto Y
Z:bk=y-Q
goto aa
u:if uint32(W)<=uint32(cE){goto e
}
el=int32(*_u8(a,uint32(aF)+8))
if el==6{goto bs
}
cF=Fn13655(m,aF)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo= *_i32(a,uint32(q)+16)
x=cF
aG=eo
C=cF
goto m
ab:if W==0{goto e
}
eh= *_i32(a,uint32(g)+16)
aD=eh
a9=0
bt:ei=int32(*_u8(a,uint32(aD+8)))
if ei!=0{aF=aD
cE=a9
goto u
}
cC=a9+1
if W!=cC{aD=aD+16
a9=cC
goto bt
}
goto e
bs:em= *_i32(a,uint32(aF))
x=aC
aG=aB
C=em
goto m
ad:base.MemoryCopy(m,aH,cJ,X)
goto ae
af:if bb!=0{goto bu
}
bv:es= *_i32(a,uint32(C)+16)
cK=es
goto ag
bu:base.MemoryCopy(m,X+aH,C+20,bb)
goto bv
ah:base.MemoryCopy(m,X+aH+cK,X+cJ+cG,cL)
goto ai
}
func Fn9782(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,ba,bb,bc,aj,bd,be,bf,A,G,ak,al,am,bg,bh,p int32
var bi,t,B,bj,an,o,bk,ao,bl,bm,bn,bo,ap,bp,aq,bq int32
var br,c,q,ar,as,at,H,bs,bt,au,b,d,h,I,i,g int32
var av,bu,bv,bw,bx,by,bz,j,aw,u,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,ax,bK,bL,bM,C,k,bN,bO,ay,v,bP,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,az,bZ,b0,b1,D,aA,J,r int32
var K,b2,b3,b4,b5,aB,L,b6,b7,aC,aD,b8,b9,ca,cb,cc int32
var cd,ce,cf,cg,ch,ci,N,cj,ck,cl,aE,cm,cn,aF,aG,co int32
var cp,cq,l,aH,w,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,aI int32
var cB,cC,cD,E,n,cE,x,cF,cG,cH,cI,cJ,cK,cL,cM,cN int32
var cO,aJ,cP,cQ,cR,F,O,P,cS,cT,cU,cV,cW,Q,R,cX int32
var aK,aL,cY,aM,cZ,c0,c1,aN,aO,S,T,c2,U,V,W,X int32
var Y,Z,aP,c3,c4,aQ,y,e,s,f,aa,aR,aS,c5,c6,c7 int32
var c8,aT,c9,da,ab,db,dc,dd,aU,de,df,aV,ac,ad,dg,aW int32
var aX,dh,aY,di,dj,dk,ae,dl,dm,dn,aZ,do,dp,a0,a1,af int32
var dq,ag,ah,dr,a2,a3,ds,a4,dt,du,dv,dw,dx,a5,a6,a7 int32
var dy,dz,ai,dA,dB,dC,dD,a8,a9 int32
z=0
if uint32(l2)<=uint32(l1){goto x
}
bc=int32(*_u8(a,uint32(l1)))
switch bc-48{case 0,1,2,3,4,5,6,7,8,9,10,17,18,19,20,21,22,45,49,50,51,52,53,54:goto y
default:case 38,70:goto z
}
dA= *_i32(a,uint32(l0))
Fn9780(m,dA,l3)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l1
c:a9=0
A:return a9
x:ba= *_i32(a,uint32(l0))
Fn9780(m,ba,l3)
a=m.M
bb=m.ExcPending
if bb==0{*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
goto c
}
a:return 0
B:dC= *_i32(a,uint32(l0))
Fn9780(m,dC,l3)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
a8=1
*_i32(a,uint32(l0)+4)=a8
*_i32(a,uint32(l0)+8)=l1+a8
goto c
y:bo= *_i32(a,uint32(l3))
ap=m.T0[bo].(func(*base.Module,int32,int32)int32)(m,l3,16)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aq= *_i32(a,uint32(l0))
*_i32(a,uint32(aq)+28)=ap
if ap==0{goto C
}
br=m.G0
c=br-32
m.G0=c
q=l1
ar=0
as=z
at=z
H=z
D:if uint32(l2)<=uint32(q){goto E
}
if ar&1!=0{goto F
}
au=0
b=q
d=au
h=as
I=au
i=at
g=H
G:av=int32(*_u8(a,uint32(b)))
switch av-46{case 0:goto H
default:case 2,3,4,5,6,7,8,9,10,11:goto I
case 12:goto J
case 19,20,21,22,23,24:goto K
case 47:goto L
case 51,52,53,54,55,56:goto M
}
cV= *_i32(a,uint32(l0))
Fn9780(m,cV,l3)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
b:ai=0
l:m.G0=c+32
return ai
z:aj=l2-l1
if aj<=1{goto N
}
bf=int32(*_u8(a,uint32(l1)+1))
switch bf-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto O
default:goto B
}
N:bd= *_i32(a,uint32(l0))
Fn9780(m,bd,l3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
goto c
O:if uint32(l2)<=uint32(l1+2){goto m
}
A=z
P:G=l1+A
ak=int32(*_u8(a,uint32(G+2)))
switch ak-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto Q
default:}
am=G+2
if uint32(am)<uint32(l2){goto R
}
m:bg= *_i32(a,uint32(l0))
Fn9780(m,bg,l3)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
goto c
R:p= *_i32(a,uint32(l0))
if ak!=46{goto S
}
*_i32(a,uint32(p)+32)=l1
*_i32(a,uint32(p)+16)=l1
t=G+3
if uint32(t)<uint32(l2){goto T
}
U:Fn9780(m,p,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=t
goto c
Q:al=A+1
if l1+al+2!=l2{A=al
goto P
}
goto m
S:Fn9780(m,p,l3)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=am
goto c
V:ao=0
if o==ao{a9=ao
goto A
}
*_i32(a,uint32(p)+36)=o
*_i32(a,uint32(p)+20)=o
if uint32(l2)<=uint32(o){goto W
}
bm=int32(*_u8(a,uint32(o)))
if bm!=93{goto X
}
return o+1
T:B=t
Y:bj=int32(*_u8(a,uint32(B)))
switch bj-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto Z
default:o=B
}
aa:if t!=o{goto V
}
goto U
ab:o=aj-A+t-3
goto aa
Z:an=B+1
if an!=l2{B=an
goto Y
}
goto ab
W:Fn9780(m,p,l3)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
return 0
X:Fn9780(m,p,l3)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=o
return 0
C:Fn9780(m,aq,l3)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
goto c
d: *_i32(a,uint32(l0)+8)=l2
goto b
F:aQ=0
y=aQ
e=aQ
s=1
ac:f=q+y
aa=int32(*_u8(a,uint32(f)))
aR=aa-48
if 10<=uint32(aR){goto ad
}
if e!=4{goto ae
}
c7= *_i32(a,uint32(l0))
Fn9780(m,c7,l3)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f
goto b
af:c3= *_i32(a,uint32(l0))
Fn9780(m,c3,l3)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
goto d
E:bs= *_i32(a,uint32(l0))
Fn9780(m,bs,l3)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
goto d
n:goto af
i:aP=U+1
if uint32(aP)<uint32(l2){b=aP
d=V
h=W
I=X
i=Y
g=Z
goto G
}
goto n
j:c2=av+S
*_u8(a,uint32(c+28+d))=uint8(c2)
U=b
V=d+1
W=h
X=T
Y=i
Z=g
goto i
o:Q=c+28
R=int32(*_u8(a,uint32(Q)))
switch d-1{case 0:aM=R
goto ag
case 1:goto ah
default:}
cX=int32(*_u8(a,uint32(Q)+1))
aK=cX*10+R*100
aL=2
ai:cY=int32(*_u8(a,uint32(aL+Q)))
aM=cY+aK
ag:cZ=aM&255
c0= *_i32(a,uint32(l0))
c1= *_i32(a,uint32(c0)+28)
*_u8(a,uint32(c1)+12)=uint8(cZ)
aN=1
aO=b+aN
if uint32(aO)<uint32(l2){q=aO
ar=aN
as=h
at=i
H=g
goto D
}
goto n
L:if i==0{goto aj
}
if d<=0{O=g
goto p
}
if 7<=h{goto ak
}
l=c+28
aH=1
w=c+14+g<<(uint(aH)%32)
switch d-aH{case 0:goto al
case 1:goto am
case 2:goto an
case 3:goto ao
default:}
ap:O=g+1
p:P=O<<1
if P!=0{goto aq
}
ar:cU= *_i32(a,uint32(l0))
*_i32(a,uint32(cU)+20)=b
ai=b+1
goto l
H:if 6<h+i{goto k
}
if base.B2i32(i==0)&base.B2i32(h<6)!=0{goto k
}
if I!=0{goto k
}
if d&-5!=0{goto as
}
k:ch= *_i32(a,uint32(l0))
Fn9780(m,ch,l3)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
J:if 0<d{goto at
}
J=d
r=h
K=g
au:if 8-i<=r{goto av
}
if l2-b<=1{goto aw
}
aB=int32(*_u8(a,uint32(b)+1))
if aB==58{goto ax
}
if r==0{goto q
}
if aB==93{goto q
}
U=b
V=J
W=r
X=0
Y=i
Z=K
goto i
I:if d!=4{goto ay
}
by= *_i32(a,uint32(l0))
Fn9780(m,by,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
K:if d!=4{goto az
}
bw= *_i32(a,uint32(l0))
Fn9780(m,bw,l3)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
M:if d!=4{goto aA
}
bu= *_i32(a,uint32(l0))
Fn9780(m,bu,l3)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
aA:S=169
T=1
goto j
az:S=201
T=1
goto j
ay:S=208
T=I
goto j
at:if i!=0{goto aB
}
k=c+28
bN= *_i32(a,uint32(l0))
bO= *_i32(a,uint32(bN)+28)
ay=1
v=bO+h<<(uint(ay)%32)
switch d-ay{case 0:goto aC
case 1:goto aD
case 2:goto aE
case 3:goto aF
default:}
aG:aA=g
aH:J=0
r=h+1
K=aA
goto au
aB:j=c+28
aw=1
u=c+14+g<<(uint(aw)%32)
switch d-aw{case 0:goto aI
case 1:goto aJ
case 2:goto aK
case 3:goto aL
default:}
aM:aA=g+1
goto aH
e: *_u8(a,uint32(u)+1)=uint8(C)
goto aM
aL:bI=int32(*_u8(a,uint32(j)+1))
bJ=int32(*_u8(a,uint32(j)))
ax=4
bK=bI+bJ<<(uint(ax)%32)
*_u8(a,uint32(u))=uint8(bK)
bL=int32(*_u8(a,uint32(j)+3))
bM=int32(*_u8(a,uint32(j)+2))
C=bL+bM<<(uint(ax)%32)
goto e
aK:bF=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(u))=uint8(bF)
bG=int32(*_u8(a,uint32(j)+2))
bH=int32(*_u8(a,uint32(j)+1))
C=bG+bH<<4
goto e
aJ:bC=0
*_u8(a,uint32(u))=uint8(bC)
bD=int32(*_u8(a,uint32(j)+1))
bE=int32(*_u8(a,uint32(j)))
C=bD+bE<<4
goto e
aI:bA=0
*_u8(a,uint32(u))=uint8(bA)
bB=int32(*_u8(a,uint32(j)))
C=bB
goto e
f: *_u8(a,uint32(v)+1)=uint8(D)
goto aG
aF:bX=int32(*_u8(a,uint32(k)+1))
bY=int32(*_u8(a,uint32(k)))
az=4
bZ=bX+bY<<(uint(az)%32)
*_u8(a,uint32(v))=uint8(bZ)
b0=int32(*_u8(a,uint32(k)+3))
b1=int32(*_u8(a,uint32(k)+2))
D=b0+b1<<(uint(az)%32)
goto f
aE:bU=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(v))=uint8(bU)
bV=int32(*_u8(a,uint32(k)+2))
bW=int32(*_u8(a,uint32(k)+1))
D=bV+bW<<4
goto f
aD:bR=0
*_u8(a,uint32(v))=uint8(bR)
bS=int32(*_u8(a,uint32(k)+1))
bT=int32(*_u8(a,uint32(k)))
D=bS+bT<<4
goto f
aC:bP=0
*_u8(a,uint32(v))=uint8(bP)
bQ=int32(*_u8(a,uint32(k)))
D=bQ
goto f
av:b2= *_i32(a,uint32(l0))
Fn9780(m,b2,l3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
aw:b4= *_i32(a,uint32(l0))
Fn9780(m,b4,l3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
goto d
ax:L=b+1
if i!=0{goto aN
}
aC=r<<1
aD=16-aC
if aD!=0{goto aO
}
aP:if l2-L<=1{goto aQ
}
cc=int32(*_u8(a,uint32(b)+2))
if cc!=58{goto aR
}
cd= *_i32(a,uint32(l0))
Fn9780(m,cd,l3)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b+2
goto b
aN:b6= *_i32(a,uint32(l0))
Fn9780(m,b6,l3)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=L
goto b
aO:b8= *_i32(a,uint32(l0))
b9= *_i32(a,uint32(b8)+28)
base.MemoryFill(m,b9+aC,int32(0),aD)
goto aP
aQ:ca= *_i32(a,uint32(l0))
Fn9780(m,ca,l3)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
goto d
aR:U=L
V=J
W=r
X=0
Y=1
Z=K
goto i
q:cf= *_i32(a,uint32(l0))
Fn9780(m,cf,l3)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
as:N=int32(*_u8(a,uint32(c)+28))
if d<2{goto r
}
if N!=0{goto r
}
cj= *_i32(a,uint32(l0))
Fn9780(m,cj,l3)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b-d
goto b
r:if d!=3{goto o
}
cl=int32(*_u8(a,uint32(c)+30))
aE=int32(*_u8(a,uint32(c)+29))
if uint32(cl+(aE*10+N*100))<256{goto o
}
cm= *_i32(a,uint32(l0))
Fn9780(m,cm,l3)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if 3<=uint32(N){goto aS
}
if 6<=uint32(aE){goto aT
}
aF=1
*_i32(a,uint32(l0)+4)=aF
*_i32(a,uint32(l0)+8)=b-aF
goto b
aS: *_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b-3
goto b
aT: *_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b-2
goto b
aU:n=c+28
cE= *_i32(a,uint32(aG)+28)
x=cE+14
switch d-1{case 0:goto aV
case 1:goto aW
case 2:goto aX
case 3:goto aY
default:}
aZ:O=g
goto p
aj:aG= *_i32(a,uint32(l0))
if base.B2i32(h==7)&base.B2i32(0<d)!=0{goto aU
}
Fn9780(m,aG,l3)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
ak:cp= *_i32(a,uint32(l0))
Fn9780(m,cp,l3)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=b
goto b
g: *_u8(a,uint32(w)+1)=uint8(E)
goto ap
ao:cz=int32(*_u8(a,uint32(l)+1))
cA=int32(*_u8(a,uint32(l)))
aI=4
cB=cz+cA<<(uint(aI)%32)
*_u8(a,uint32(w))=uint8(cB)
cC=int32(*_u8(a,uint32(l)+3))
cD=int32(*_u8(a,uint32(l)+2))
E=cC+cD<<(uint(aI)%32)
goto g
an:cw=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(w))=uint8(cw)
cx=int32(*_u8(a,uint32(l)+2))
cy=int32(*_u8(a,uint32(l)+1))
E=cx+cy<<4
goto g
am:ct=0
*_u8(a,uint32(w))=uint8(ct)
cu=int32(*_u8(a,uint32(l)+1))
cv=int32(*_u8(a,uint32(l)))
E=cu+cv<<4
goto g
al:cr=0
*_u8(a,uint32(w))=uint8(cr)
cs=int32(*_u8(a,uint32(l)))
E=cs
goto g
h: *_u8(a,uint32(x)+1)=uint8(F)
goto aZ
aY:cN=int32(*_u8(a,uint32(n)+1))
cO=int32(*_u8(a,uint32(n)))
aJ=4
cP=cN+cO<<(uint(aJ)%32)
*_u8(a,uint32(x))=uint8(cP)
cQ=int32(*_u8(a,uint32(n)+3))
cR=int32(*_u8(a,uint32(n)+2))
F=cQ+cR<<(uint(aJ)%32)
goto h
aX:cK=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(x))=uint8(cK)
cL=int32(*_u8(a,uint32(n)+2))
cM=int32(*_u8(a,uint32(n)+1))
F=cL+cM<<4
goto h
aW:cH=0
*_u8(a,uint32(x))=uint8(cH)
cI=int32(*_u8(a,uint32(n)+1))
cJ=int32(*_u8(a,uint32(n)))
F=cI+cJ<<4
goto h
aV:cF=0
*_u8(a,uint32(x))=uint8(cF)
cG=int32(*_u8(a,uint32(n)))
F=cG
goto h
aq:cS= *_i32(a,uint32(l0))
cT= *_i32(a,uint32(cS)+28)
base.MemoryCopy(m,cT-P+16,c+14,P)
goto ar
ah:aK=R*10
aL=1
goto ai
a0:dy= *_i32(a,uint32(l0))
Fn9780(m,dy,l3)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
goto d
s:a7=y+1
if l2-q!=a7{y=a7
e=a6
s=a5
goto ac
}
goto a0
ae: *_u8(a,uint32(c+28+e))=uint8(aR)
a5=s
a6=e+1
goto s
a1:dw= *_i32(a,uint32(l0))
Fn9780(m,dw,l3)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f
goto b
a2:ae=int32(*_u8(a,uint32(c)+28))
if e<2{goto t
}
if ae!=0{goto t
}
dl= *_i32(a,uint32(l0))
Fn9780(m,dl,l3)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=q-e+y
goto b
a3:if e&-5!=0{goto a4
}
aT=0
a5:if aT==0{goto a6
}
ab=int32(*_u8(a,uint32(c)+28))
if e<2{goto u
}
if ab!=0{goto u
}
db= *_i32(a,uint32(l0))
Fn9780(m,db,l3)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=q-e+y
goto b
ad:if aa==46{goto a3
}
if aa!=93{goto a1
}
if e&-5!=0{goto a7
}
aS=0
a8:if aS!=0{goto a2
}
c5= *_i32(a,uint32(l0))
Fn9780(m,c5,l3)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f
goto b
a7:aS=base.B2i32(s==3)
goto a8
a4:aT=base.B2i32(s!=4)
goto a5
a6:c9= *_i32(a,uint32(l0))
Fn9780(m,c9,l3)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f
goto b
u:if e!=3{goto v
}
dd=int32(*_u8(a,uint32(c)+30))
aU=int32(*_u8(a,uint32(c)+29))
if uint32(dd+(aU*10+ab*100))<256{goto v
}
de= *_i32(a,uint32(l0))
Fn9780(m,de,l3)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if 3<=uint32(ab){goto a9
}
if 6<=uint32(aU){goto ba
}
aV=1
*_i32(a,uint32(l0)+4)=aV
*_i32(a,uint32(l0)+8)=f-aV
goto b
v:ac=c+28
ad=int32(*_u8(a,uint32(ac)))
switch e-1{case 0:aY=ad
goto bb
case 1:goto bc
default:}
dg=int32(*_u8(a,uint32(ac)+1))
aW=dg*10+ad*100
aX=2
bd:dh=int32(*_u8(a,uint32(aX+ac)))
aY=dh+aW
bb:di=aY&255
dj= *_i32(a,uint32(l0))
dk= *_i32(a,uint32(dj)+28)
*_u8(a,uint32(dk+s+12))=uint8(di)
a5=s+1
a6=0
goto s
a9: *_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f-3
goto b
ba: *_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f-2
goto b
bc:aW=ad*10
aX=1
goto bd
t:if e!=3{goto w
}
dn=int32(*_u8(a,uint32(c)+30))
aZ=int32(*_u8(a,uint32(c)+29))
if uint32(dn+(aZ*10+ae*100))<256{goto w
}
do= *_i32(a,uint32(l0))
Fn9780(m,do,l3)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if 3<=uint32(ae){goto be
}
if 6<=uint32(aZ){goto bf
}
a0=1
*_i32(a,uint32(l0)+4)=a0
*_i32(a,uint32(l0)+8)=f-a0
goto b
w:a1= *_i32(a,uint32(l0))
*_i32(a,uint32(a1)+20)=f
af=H<<1
if af!=0{goto bg
}
bh:ag=c+28
ah=int32(*_u8(a,uint32(ag)))
switch e-1{case 0:a4=ah
goto bi
case 1:goto bj
default:}
dr=int32(*_u8(a,uint32(ag)+1))
a2=dr*10+ah*100
a3=2
bk:ds=int32(*_u8(a,uint32(a3+ag)))
a4=ds+a2
bi:dt=a4&255
du= *_i32(a,uint32(l0))
dv= *_i32(a,uint32(du)+28)
*_u8(a,uint32(dv)+15)=uint8(dt)
ai=f+1
goto l
be: *_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f-3
goto b
bf: *_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=f-2
goto b
bg:dq= *_i32(a,uint32(a1)+28)
base.MemoryCopy(m,dq-af+12,c+14,af)
goto bh
bj:a2=ah*10
a3=1
goto bk
}
func Fn10418(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b3,b4,b5,w,b6,b7,at,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,b,ch,ci,V,z,cj,ck,cl,cm,cn,A,k,co,cp,cq int32
var G,e,cr,au,W,cs,H,av,aw,ax,ct,cu,X,ay,az,aA int32
var aB,aC,aD,aE,I,f,cv,aF,Y,cw,J,aG,aH,aI,cx,cy int32
var Z,aJ,aK,aL,aM,aN,aO,aP,K,cz,cA,cB,aQ,cC,aR,cD int32
var aS,cE,aT,cF,aa,aU,aV,cG,ab,ac,cH,cI,cJ,cK,ad,aW int32
var cL,cM,L,aX,cN,cO,cP,cQ,cR,cS,cT,aY,cU,aZ,cV,cW int32
var ae,a0,cX,B,a1,a2,cY,cZ,c0,c1,a3,c2,c3,c4,c5,c6 int32
var a4,a5,c7,a6,a7,c8,c9,da,a8,l,db,dc,a9,dd,de,g int32
var df,ba,af,dg,N,bb,bc,bd,dh,di,ag,be,bf,bg,bh,bi int32
var bj,bk,O,dj,dk,dl,dm,bl,dn,do,h,dp,bm,ah,dq,P int32
var bn,bo,bp,dr,ds,ai,bq,br,bs,bt,bu,bv,bw,Q,dt,c int32
var du,dv,aj,C,dw,dx,dy,dz,dA,bx,dB,dC,dD,dE,dF,dG int32
var dH,dI,by,dJ,dK,dL,i,dM,bz,ak,dN,R,bA,bB,bC,dO int32
var dP,al,bD,bE,bF,bG,bH,bI,bJ,S,bK,n,dQ,dR,dS,am int32
var dT,x,dU,dV,dW,bL,dX,bM,bN,dY,dZ,d0,y,an,D,d int32
var d1,bO,d2,bP,ao,d3,bQ,ap,bR,T,U,bS,d4,d5,bT,aq int32
var bU,ar,p,d6,d7,bV,d8,bW,d9,bX,ea,bY,eb,bZ,ec,ed int32
var b0,ee,ef,E,eg,eh,b1,ei int32
var j,ej,ek,el,em,en,eo,ep,eq,er,q,es,et,eu,ev,ew int64
var ex,r,s,t,ey,ez,eA,eB,eC,eD,eE,u,eF,o,eG,eH int64
var eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,v,eU,eV,eW int64
var eX,eY,eZ,e0,e1,b2,e2,e3,as,e4,e5 int64
_,_,_,_,_=cE,cZ,c5,dE,e2
F=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto J
}
b5=m.G0
w=b5-16
m.G0=w
b6=Fn10417(m,l0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{goto K
}
at= *_i32(a,uint32(l0)+248)
switch at-2{case 0,2,6,8:goto c
case 1:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 7:goto P
default:}
eg= *_i32(a,uint32(l0)+116)
eh= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(w))=at
b1=1
*_i32(a,uint32(w)+8)=eh+b1
*_i32(a,uint32(w)+4)=eg+b1
Fn10898(m,0,2,9531173,w)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
c:m.G0=w+16
return
J:base.Wasm_trap_unreachable()
for{}
a:return
K: *_i32(a,uint32(l1)+8)=0
goto c
M:d0=m.G0
y=d0-16
m.G0=y
an= *_i32(a,uint32(l0)+252)
D=Fn37997(m,an)
a=m.M
d=Fn11462(m,(D+28)&-8)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*_i32(a,uint32(d)+16)=D
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
bO=d+20
if D!=0{goto Q
}
R:d2=0
*_u8(a,uint32(D+bO))=uint8(d2)
bP= *_i32(a,uint32(l0)+312)
b2= *_i64(a,uint32(d)+8)
if b2==0{goto S
}
as=b2
T:ao= *_i32(a,uint32(bP)+16)
d3= *_i32(a,uint32(bP)+12)
bQ= *_i32(a,uint32(ao+(d3|base.I32_wrap_i64(as))<<2))
if bQ== -1{goto U
}
ap=bQ+ao
bR= *_i32(a,uint32(ap)+24)
if bR==d{ar=ap
goto x
}
T=ap
U=bR
V:e4= *_i64(a,uint32(T)+16)
if e4!=as{goto v
}
if U==0{goto v
}
bS= *_i32(a,uint32(U)+16)
d4= *_i32(a,uint32(d)+16)
if bS!=d4{goto v
}
d5=Fn37983(m,U+20,d+20,bS)
a=m.M
if d5==0{ar=T
goto x
}
v:bT= *_i32(a,uint32(T)+12)
if bT== -1{goto W
}
aq=bT+ao
bU= *_i32(a,uint32(aq)+24)
if bU!=d{T=aq
U=bU
goto V
}
ar=aq
x:p=ar
y:if p==0{goto X
}
bY= *_i32(a,uint32(d)+4)
if bY&64!=0{goto w
}
eb= *_i32(a,uint32(d))
bZ=eb-1
*_i32(a,uint32(d))=bZ
if bZ!=0{goto w
}
if bY&128!=0{goto Y
}
Fn11415(m,d)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
w:ed=int32(*_u8(a,uint32(p)+9))
if ed!=0{goto Z
}
aa:ef= *_i32(a,uint32(p)+8)
e5= *_i64(a,uint32(p))
*_i64(a,uint32(l1))=e5
E=ef
j: *_i32(a,uint32(l1)+8)=E
m.G0=y+16
goto c
N:bK=m.G0
n=bK+ -64
m.G0=n
dQ= *_i32(a,uint32(l0)+332)
dR= *_i32(a,uint32(l0)+328)
eU= *_i64(a,uint32(l0)+296)
*_i64(a,uint32(n)+56)=eU
eV= *_i64(a,uint32(l0)+288)
*_i64(a,uint32(n)+48)=eV
eW= *_i64(a,uint32(l0)+280)
*_i64(a,uint32(n)+40)=eW
eX= *_i64(a,uint32(l0)+272)
*_i64(a,uint32(n)+32)=eX
eY= *_i64(a,uint32(l0)+264)
*_i64(a,uint32(n)+24)=eY
eZ= *_i64(a,uint32(l0)+256)
*_i64(a,uint32(n)+16)=eZ
e0= *_i64(a,uint32(l0)+248)
*_i64(a,uint32(n)+8)=e0
m.T0[dR].(func(*base.Module,int32,int32,int32))(m,bK+-56,dQ,l1)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if l1==0{goto z
}
am= *_i32(a,uint32(l0)+252)
if am==0{goto z
}
dT=int32(*_u8(a,uint32(l1)+8))
if dT!=10{goto ab
}
dW=int32(*_u8(a,uint32(l1)+9))
if dW==0{goto ac
}
bL= *_i32(a,uint32(l1))
dX= *_i32(a,uint32(bL))
bM=bL
bN=dX+1
ad: *_i32(a,uint32(bM))=bN
ac:dY=Fn37997(m,am)
a=m.M
Fn11557(m,l0+312,am,dY,l1)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
z:m.G0=n- -64
goto c
O:dt=m.G0
c=dt-128
m.G0=c
*_i32(a,uint32(l0)+304)=0
eF= *_i64(a,uint32(l0)+248)
o=0
*_i64(a,uint32(l0)+248)=o
eG= *_i64(a,uint32(l0)+256)
*_i64(a,uint32(l0)+256)=o
eH= *_i64(a,uint32(l0)+264)
*_i64(a,uint32(l0)+264)=o
eI= *_i64(a,uint32(l0)+272)
*_i64(a,uint32(l0)+272)=o
eJ= *_i64(a,uint32(l0)+280)
*_i64(a,uint32(l0)+280)=o
eK= *_i64(a,uint32(l0)+288)
*_i64(a,uint32(l0)+288)=o
eL= *_i64(a,uint32(l0)+296)
*_i64(a,uint32(l0)+296)=o
*_i64(a,uint32(c)+64)=o
*_i64(a,uint32(c)+56)=o
*_i64(a,uint32(c)+72)=eF
*_i64(a,uint32(c)+80)=eG
*_i64(a,uint32(c)+88)=eH
*_i64(a,uint32(c)+96)=eI
*_i64(a,uint32(c)+104)=eJ
*_i64(a,uint32(c)+112)=eK
*_i64(a,uint32(c)+120)=eL
du=Fn13254(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=du
aj= *_i32(a,uint32(c)+76)
if aj!=0{goto ae
}
bx=l1
af:Fn10418(m,l0,c+56)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC=int32(*_u8(a,uint32(c)+64))
if dC!=0{goto A
}
ag:dI= *_i32(a,uint32(l0+248))
if dI==8{goto ah
}
ai:Fn13803(m,l1)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
B:i=c+72
dM= *_i32(a,uint32(i))
switch dM-3{case 0:goto aj
default:case 2:goto ak
case 3:goto al
case 4:goto am
case 6:goto an
}
e:v=0
*_i64(a,uint32(i)+48)=v
*_i64(a,uint32(i)+40)=v
*_i64(a,uint32(i)+32)=v
*_i64(a,uint32(i)+24)=v
*_i64(a,uint32(i)+16)=v
*_i64(a,uint32(i)+8)=v
*_i64(a,uint32(i))=v
m.G0=c+128
goto c
P:cg=m.G0
b=cg-240
m.G0=b
j=0
*_i64(a,uint32(b)+176)=j
*_i64(a,uint32(b)+168)=j
*_i64(a,uint32(b)+160)=j
*_i64(a,uint32(b)+152)=j
*_i64(a,uint32(b)+144)=j
*_i64(a,uint32(b)+136)=j
*_i64(a,uint32(b)+128)=j
*_i64(a,uint32(b)+120)=j
*_i64(a,uint32(b)+112)=j
*_i32(a,uint32(l0)+304)=0
ej= *_i64(a,uint32(l0)+248)
*_i64(a,uint32(l0)+248)=j
ek= *_i64(a,uint32(l0)+256)
*_i64(a,uint32(l0)+256)=j
el= *_i64(a,uint32(l0)+264)
*_i64(a,uint32(l0)+264)=j
em= *_i64(a,uint32(l0)+272)
*_i64(a,uint32(l0)+272)=j
en= *_i64(a,uint32(l0)+280)
*_i64(a,uint32(l0)+280)=j
eo= *_i64(a,uint32(l0)+288)
*_i64(a,uint32(l0)+288)=j
ep= *_i64(a,uint32(l0)+296)
*_i64(a,uint32(l0)+296)=j
*_i64(a,uint32(b)+104)=j
*_i64(a,uint32(b)+96)=j
*_i64(a,uint32(b)+184)=ej
*_i64(a,uint32(b)+192)=ek
*_i64(a,uint32(b)+200)=el
*_i64(a,uint32(b)+208)=em
*_i64(a,uint32(b)+216)=en
*_i64(a,uint32(b)+224)=eo
*_i64(a,uint32(b)+232)=ep
ch=Fn13254(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ch
V= *_i32(a,uint32(b)+188)
if V!=0{goto ao
}
A=l1
ap:k=l0+248
Fn10418(m,l0,b+112)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=int32(*_u8(a,uint32(b)+120))
if cp!=0{goto C
}
aq:dm= *_i32(a,uint32(k))
if dm!=10{goto ar
}
as:bl= *_i32(a,uint32(l0)+332)
if bl==0{goto D
}
ey= *_i64(a,uint32(b)+232)
*_i64(a,uint32(b)+56)=ey
ez= *_i64(a,uint32(b)+224)
*_i64(a,uint32(b)+48)=ez
eA= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+40)=eA
eB= *_i64(a,uint32(b)+208)
*_i64(a,uint32(b)+32)=eB
eC= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+24)=eC
eD= *_i64(a,uint32(b)+192)
*_i64(a,uint32(b)+16)=eD
eE= *_i64(a,uint32(b)+184)
*_i64(a,uint32(b)+8)=eE
dn=Fn10420(m,l1,b+8,bl)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn!= -1{goto D
}
*_i32(a,uint32(l1)+8)=0
D:h=b+184
dp= *_i32(a,uint32(h))
switch dp-3{case 0:goto at
default:case 2:goto au
case 3:goto av
case 4:goto aw
case 6:goto ax
}
f:u=0
*_i64(a,uint32(h)+48)=u
*_i64(a,uint32(h)+40)=u
*_i64(a,uint32(h)+32)=u
*_i64(a,uint32(h)+24)=u
*_i64(a,uint32(h)+16)=u
*_i64(a,uint32(h)+8)=u
*_i64(a,uint32(h))=u
ay:m.G0=b+240
goto c
L:b8=Fn13254(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(l0)+320)=775
*_i32(a,uint32(l0)+312)=b8
Fn10418(m,l0,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn13803(m,l0+312)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if l1==0{goto c
}
cc=Fn10417(m,l0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc==0{goto c
}
ce= *_i32(a,uint32(l0)+248)
if ce==4{goto c
}
Fn13803(m,l1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
goto c
ao:z=Fn11437(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i64(a,uint32(z))=111669149698
*_i32(a,uint32(z)+24)=0
ck= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=778
eq= *_i64(a,uint32(l1))
*_i32(a,uint32(l1))=z
*_i32(a,uint32(z)+16)=ck
*_i64(a,uint32(z)+8)=eq
cl=Fn37997(m,V)
a=m.M
Fn11557(m,l0+312,V,cl,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l1))
A=cn+8
goto ap
C: *_i32(a,uint32(k)+56)=0
er= *_i64(a,uint32(k))
q=0
*_i64(a,uint32(k))=q
es= *_i64(a,uint32(k)+8)
*_i64(a,uint32(k)+8)=q
et= *_i64(a,uint32(k)+16)
*_i64(a,uint32(k)+16)=q
eu= *_i64(a,uint32(k)+24)
*_i64(a,uint32(k)+24)=q
ev= *_i64(a,uint32(k)+32)
*_i64(a,uint32(k)+32)=q
ew= *_i64(a,uint32(k)+40)
*_i64(a,uint32(k)+40)=q
ex= *_i64(a,uint32(k)+48)
*_i64(a,uint32(k)+48)=q
*_i64(a,uint32(b)+176)=ex
*_i64(a,uint32(b)+168)=ew
*_i64(a,uint32(b)+160)=ev
*_i64(a,uint32(b)+152)=eu
*_i64(a,uint32(b)+144)=et
*_i64(a,uint32(b)+136)=es
*_i64(a,uint32(b)+128)=er
Fn10418(m,l0,b+96)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
G=int32(*_u8(a,uint32(b)+104))
if G==0{goto az
}
cA= *_i32(a,uint32(b)+128)
if cA!=6{goto d
}
cB= *_i32(a,uint32(b)+156)
if 1<uint32(cB){goto d
}
aQ= *_i32(a,uint32(b)+96)
cC= *_i32(a,uint32(b)+148)
if cC==0{goto aA
}
aB:aS=int32(*_u8(a,uint32(b)+120))
if aS!=6{ae=aS
goto E
}
cE=base.B2i32(G==10)
if G==10{goto aC
}
aT=b+104
aD:cF=int32(*_u8(a,uint32(aT)))
if cF!=7{goto d
}
aa= *_i32(a,uint32(b)+112)
aU=int32(*_u8(a,uint32(aa)+20))
if aU!=60{goto aE
}
aV=int32(*_u8(a,uint32(aa)+21))
if aV!=60{goto aF
}
cG=int32(*_u8(a,uint32(aa)+22))
ab=cG
F:if ab!=0{goto d
}
if G==10{goto aG
}
ac=b+96
aH:cH= *_i32(a,uint32(k))
if cH==5{goto aI
}
ad= *_i32(a,uint32(ac))
aW= *_i32(a,uint32(ad)+20)
if aW==0{goto G
}
cL= *_i32(a,uint32(ad)+8)
cM= *_i32(a,uint32(ad)+16)
L=cM
aX=aW
aJ:cN=int32(*_u8(a,uint32(L+8)))
switch cN{case 0:goto H
default:case 10:goto aK
}
cS= *_i32(a,uint32(l0)+116)
cT= *_i32(a,uint32(l0)+120)
aY=1
*_i32(a,uint32(b)+84)=cT+aY
*_i32(a,uint32(b)+80)=cS+aY
Fn10898(m,0,2,9530990,b+80)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
H:aZ=aX-1
if aZ!=0{L=L+(32-cL<<2&16)
aX=aZ
goto aJ
}
G:Fn13803(m,b+96)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
k:g=b+128
df= *_i32(a,uint32(g))
switch df-3{case 0:goto aL
default:case 2:goto aM
case 3:goto aN
case 4:goto aO
case 6:goto aP
}
g:t=0
*_i64(a,uint32(g)+48)=t
*_i64(a,uint32(g)+40)=t
*_i64(a,uint32(g)+32)=t
*_i64(a,uint32(g)+24)=t
*_i64(a,uint32(g)+16)=t
*_i64(a,uint32(g)+8)=t
*_i64(a,uint32(g))=t
Fn13803(m,b+112)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(b)+120)=0
Fn10418(m,l0,b+112)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=int32(*_u8(a,uint32(b)+120))
if dl!=0{goto C
}
goto aq
az:e=b+184
cr= *_i32(a,uint32(e))
switch cr-3{case 0:goto aQ
default:case 2:goto aR
case 3:goto aS
case 4:goto aT
case 6:goto aU
}
h:r=0
*_i64(a,uint32(e)+48)=r
*_i64(a,uint32(e)+40)=r
*_i64(a,uint32(e)+32)=r
*_i64(a,uint32(e)+24)=r
*_i64(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=r
*_i64(a,uint32(e))=r
f=b+128
cv= *_i32(a,uint32(f))
switch cv-3{case 0:goto aV
default:case 2:goto aW
case 3:goto aX
case 4:goto aY
case 6:goto aZ
}
i:s=0
*_i64(a,uint32(f)+48)=s
*_i64(a,uint32(f)+40)=s
*_i64(a,uint32(f)+32)=s
*_i64(a,uint32(f)+24)=s
*_i64(a,uint32(f)+16)=s
*_i64(a,uint32(f)+8)=s
*_i64(a,uint32(f))=s
Fn13803(m,b+112)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto ay
l:Fn38023(m,I)
a=m.M
goto h
m:aE= *_i32(a,uint32(e)+8)
if aE==0{goto h
}
I=aE
goto l
aU:aD= *_i32(a,uint32(e)+4)
if aD==0{goto m
}
Fn38023(m,aD)
a=m.M
goto m
aT:aC= *_i32(a,uint32(e)+4)
if aC==0{goto m
}
Fn38023(m,aC)
a=m.M
goto m
aS:az= *_i32(a,uint32(e)+4)
if az!=0{goto a0
}
a1:aA= *_i32(a,uint32(e)+8)
if aA!=0{goto a2
}
a3:aB= *_i32(a,uint32(e)+12)
if aB!=0{I=aB
goto l
}
goto h
aR:ay= *_i32(a,uint32(e)+4)
if ay!=0{I=ay
goto l
}
goto h
aQ:au= *_i32(a,uint32(e)+4)
if au!=0{goto a4
}
a5:W= *_i32(a,uint32(e)+8)
cs= *_i32(a,uint32(e)+12)
if W!=cs{goto a6
}
X=W
a7:if X!=0{I=X
goto l
}
goto h
a4:Fn38023(m,au)
a=m.M
goto a5
a6:H=W
a8:av= *_i32(a,uint32(H))
if av!=0{goto a9
}
ba:aw= *_i32(a,uint32(H+4))
if aw!=0{goto bb
}
bc:ax=H+8
ct= *_i32(a,uint32(e)+12)
if ax!=ct{H=ax
goto a8
}
cu= *_i32(a,uint32(e)+8)
X=cu
goto a7
a9:Fn38023(m,av)
a=m.M
goto ba
bb:Fn38023(m,aw)
a=m.M
goto bc
a0:Fn38023(m,az)
a=m.M
goto a1
a2:Fn38023(m,aA)
a=m.M
goto a3
n:Fn38023(m,K)
a=m.M
goto i
o:aP= *_i32(a,uint32(f)+8)
if aP==0{goto i
}
K=aP
goto n
aZ:aO= *_i32(a,uint32(f)+4)
if aO==0{goto o
}
Fn38023(m,aO)
a=m.M
goto o
aY:aN= *_i32(a,uint32(f)+4)
if aN==0{goto o
}
Fn38023(m,aN)
a=m.M
goto o
aX:aK= *_i32(a,uint32(f)+4)
if aK!=0{goto bd
}
be:aL= *_i32(a,uint32(f)+8)
if aL!=0{goto bf
}
bg:aM= *_i32(a,uint32(f)+12)
if aM!=0{K=aM
goto n
}
goto i
aW:aJ= *_i32(a,uint32(f)+4)
if aJ!=0{K=aJ
goto n
}
goto i
aV:aF= *_i32(a,uint32(f)+4)
if aF!=0{goto bh
}
bi:Y= *_i32(a,uint32(f)+8)
cw= *_i32(a,uint32(f)+12)
if Y!=cw{goto bj
}
Z=Y
bk:if Z!=0{K=Z
goto n
}
goto i
bh:Fn38023(m,aF)
a=m.M
goto bi
bj:J=Y
bl:aG= *_i32(a,uint32(J))
if aG!=0{goto bm
}
bn:aH= *_i32(a,uint32(J+4))
if aH!=0{goto bo
}
bp:aI=J+8
cx= *_i32(a,uint32(f)+12)
if aI!=cx{J=aI
goto bl
}
cy= *_i32(a,uint32(f)+8)
Z=cy
goto bk
bm:Fn38023(m,aG)
a=m.M
goto bn
bo:Fn38023(m,aH)
a=m.M
goto bp
bd:Fn38023(m,aK)
a=m.M
goto be
bf:Fn38023(m,aL)
a=m.M
goto bg
E:if ae&255==10{goto bq
}
B=b+112
a1=ae
br:a2=a1&255
if uint32(a2-1)<6{goto I
}
switch a2{case 0:goto bs
default:case 9:goto I
}
a4=int32(*_u8(a,uint32(B)+8))
if a4==10{goto bt
}
a6=B
a7=a4
bu:switch a7&255-2{case 0,1,16:goto bv
case 2:goto bw
case 3:goto bx
case 4:goto by
case 5:goto bz
case 6:goto bA
case 7:goto bB
case 8,9,13,15:goto bC
case 10:goto bD
case 11:goto bE
case 12:goto bF
case 14:goto bG
case 17:goto bH
default:a8=8793884
}
bI:l=a8
b:db= *_i32(a,uint32(l0)+116)
dc= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(b)+64)=l
a9=1
*_i32(a,uint32(b)+72)=dc+a9
*_i32(a,uint32(b)+68)=db+a9
Fn10898(m,0,2,9530881,b- -64)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn13803(m,b+96)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto k
d:cW=int32(*_u8(a,uint32(b)+120))
ae=cW
goto E
aA:aR= *_i32(a,uint32(b)+136)
if aR==0{goto d
}
cD=Fn37990(m,8958938,aR)
a=m.M
if cD!=0{goto d
}
goto aB
aC:aT=aQ+16
goto aD
aE:ab=60-aU
goto F
aF:ab=60-aV
goto F
aG:ac=aQ+8
goto aH
aI:cI= *_i32(a,uint32(A))
cJ= *_i32(a,uint32(ac))
Fn13324(m,cI,cJ,1836,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto G
aK:cO= *_i32(a,uint32(A))
cP= *_i32(a,uint32(L))
cQ= *_i32(a,uint32(cP)+8)
Fn13324(m,cO,cQ,1836,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto H
bs:c3= *_i32(a,uint32(A))
c4= *(*int32)(unsafe.Add(a,_consts[26]))
c5=Fn13286(m,c3,c4,b+96)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto k
I:cY= *_i32(a,uint32(A))
cZ=Fn11573(m,cY,B,b+96)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1=int32(*_u8(a,uint32(b)+105))
if c1==0{goto k
}
a3= *_i32(a,uint32(b)+96)
c2= *_i32(a,uint32(a3))
*_i32(a,uint32(a3))=c2-1
goto k
bq:a0= *_i32(a,uint32(b)+112)
cX=int32(*_u8(a,uint32(a0)+16))
B=a0+8
a1=cX
goto br
bv:a8=8787396
goto bI
bC:base.Wasm_trap_unreachable()
for{}
bH:l=8524527
goto b
bG:l=9023364
goto b
bF:l=9017202
goto b
bz:l=8423666
goto b
bE:l=8952703
goto b
bD:l=8952984
goto b
bB:l=8987399
goto b
by:l=8850815
goto b
bx:l=8524692
goto b
bw:l=8482294
goto b
bA:c8= *_i32(a,uint32(a6))
c9= *_i32(a,uint32(c8)+16)
da= *_i32(a,uint32(c9)+4)
l=da+20
goto b
bt:a5= *_i32(a,uint32(B))
c7=int32(*_u8(a,uint32(a5)+16))
a6=a5+8
a7=c7
goto bu
p:Fn38023(m,O)
a=m.M
goto g
q:bk= *_i32(a,uint32(g)+8)
if bk==0{goto g
}
O=bk
goto p
aP:bj= *_i32(a,uint32(g)+4)
if bj==0{goto q
}
Fn38023(m,bj)
a=m.M
goto q
aO:bi= *_i32(a,uint32(g)+4)
if bi==0{goto q
}
Fn38023(m,bi)
a=m.M
goto q
aN:bf= *_i32(a,uint32(g)+4)
if bf!=0{goto bJ
}
bK:bg= *_i32(a,uint32(g)+8)
if bg!=0{goto bL
}
bM:bh= *_i32(a,uint32(g)+12)
if bh!=0{O=bh
goto p
}
goto g
aM:be= *_i32(a,uint32(g)+4)
if be!=0{O=be
goto p
}
goto g
aL:ba= *_i32(a,uint32(g)+4)
if ba!=0{goto bN
}
bO:af= *_i32(a,uint32(g)+8)
dg= *_i32(a,uint32(g)+12)
if af!=dg{goto bP
}
ag=af
bQ:if ag!=0{O=ag
goto p
}
goto g
bN:Fn38023(m,ba)
a=m.M
goto bO
bP:N=af
bR:bb= *_i32(a,uint32(N))
if bb!=0{goto bS
}
bT:bc= *_i32(a,uint32(N+4))
if bc!=0{goto bU
}
bV:bd=N+8
dh= *_i32(a,uint32(g)+12)
if bd!=dh{N=bd
goto bR
}
di= *_i32(a,uint32(g)+8)
ag=di
goto bQ
bS:Fn38023(m,bb)
a=m.M
goto bT
bU:Fn38023(m,bc)
a=m.M
goto bV
bJ:Fn38023(m,bf)
a=m.M
goto bK
bL:Fn38023(m,bg)
a=m.M
goto bM
ar: *_i32(a,uint32(l1)+8)=0
goto as
r:Fn38023(m,Q)
a=m.M
goto f
s:bw= *_i32(a,uint32(h)+8)
if bw==0{goto f
}
Q=bw
goto r
ax:bv= *_i32(a,uint32(h)+4)
if bv==0{goto s
}
Fn38023(m,bv)
a=m.M
goto s
aw:bu= *_i32(a,uint32(h)+4)
if bu==0{goto s
}
Fn38023(m,bu)
a=m.M
goto s
av:br= *_i32(a,uint32(h)+4)
if br!=0{goto bW
}
bX:bs= *_i32(a,uint32(h)+8)
if bs!=0{goto bY
}
bZ:bt= *_i32(a,uint32(h)+12)
if bt!=0{Q=bt
goto r
}
goto f
au:bq= *_i32(a,uint32(h)+4)
if bq!=0{Q=bq
goto r
}
goto f
at:bm= *_i32(a,uint32(h)+4)
if bm!=0{goto b0
}
b1:ah= *_i32(a,uint32(h)+8)
dq= *_i32(a,uint32(h)+12)
if ah!=dq{goto b2
}
ai=ah
b3:if ai!=0{Q=ai
goto r
}
goto f
b0:Fn38023(m,bm)
a=m.M
goto b1
b2:P=ah
b4:bn= *_i32(a,uint32(P))
if bn!=0{goto b5
}
b6:bo= *_i32(a,uint32(P+4))
if bo!=0{goto b7
}
b8:bp=P+8
dr= *_i32(a,uint32(h)+12)
if bp!=dr{P=bp
goto b4
}
ds= *_i32(a,uint32(h)+8)
ai=ds
goto b3
b5:Fn38023(m,bn)
a=m.M
goto b6
b7:Fn38023(m,bo)
a=m.M
goto b8
bW:Fn38023(m,br)
a=m.M
goto bX
bY:Fn38023(m,bs)
a=m.M
goto bZ
ae:C=Fn11437(m)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
*_i64(a,uint32(C))=111669149698
*_i32(a,uint32(C)+24)=0
dx= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=778
eM= *_i64(a,uint32(l1))
*_i32(a,uint32(l1))=C
*_i32(a,uint32(C)+16)=dx
*_i64(a,uint32(C)+8)=eM
dy=Fn37997(m,aj)
a=m.M
Fn11557(m,l0+312,aj,dy,l1)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA= *_i32(a,uint32(l1))
bx=dA+8
goto af
A:dD= *_i32(a,uint32(bx))
dE=Fn13301(m,dD,c+56)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
*_i32(a,uint32(c)+64)=0
Fn10418(m,l0,c+56)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH=int32(*_u8(a,uint32(c)+64))
if dH!=0{goto A
}
goto ag
ah:by= *_i32(a,uint32(l0)+332)
if by==0{goto B
}
eN= *_i64(a,uint32(c)+120)
*_i64(a,uint32(c)+48)=eN
eO= *_i64(a,uint32(c)+112)
*_i64(a,uint32(c)+40)=eO
eP= *_i64(a,uint32(c)+104)
*_i64(a,uint32(c)+32)=eP
eQ= *_i64(a,uint32(c)+96)
*_i64(a,uint32(c)+24)=eQ
eR= *_i64(a,uint32(c)+88)
*_i64(a,uint32(c)+16)=eR
eS= *_i64(a,uint32(c)+80)
*_i64(a,uint32(c)+8)=eS
eT= *_i64(a,uint32(c)+72)
*_i64(a,uint32(c))=eT
dJ=Fn10420(m,l1,c,by)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ!= -1{goto B
}
goto ai
t:Fn38023(m,S)
a=m.M
goto e
u:bJ= *_i32(a,uint32(i)+8)
if bJ==0{goto e
}
S=bJ
goto t
an:bI= *_i32(a,uint32(i)+4)
if bI==0{goto u
}
Fn38023(m,bI)
a=m.M
goto u
am:bH= *_i32(a,uint32(i)+4)
if bH==0{goto u
}
Fn38023(m,bH)
a=m.M
goto u
al:bE= *_i32(a,uint32(i)+4)
if bE!=0{goto b9
}
ca:bF= *_i32(a,uint32(i)+8)
if bF!=0{goto cb
}
cc:bG= *_i32(a,uint32(i)+12)
if bG!=0{S=bG
goto t
}
goto e
ak:bD= *_i32(a,uint32(i)+4)
if bD!=0{S=bD
goto t
}
goto e
aj:bz= *_i32(a,uint32(i)+4)
if bz!=0{goto cd
}
ce:ak= *_i32(a,uint32(i)+8)
dN= *_i32(a,uint32(i)+12)
if ak!=dN{goto cf
}
al=ak
cg:if al!=0{S=al
goto t
}
goto e
cd:Fn38023(m,bz)
a=m.M
goto ce
cf:R=ak
ch:bA= *_i32(a,uint32(R))
if bA!=0{goto ci
}
cj:bB= *_i32(a,uint32(R+4))
if bB!=0{goto ck
}
cl:bC=R+8
dO= *_i32(a,uint32(i)+12)
if bC!=dO{R=bC
goto ch
}
dP= *_i32(a,uint32(i)+8)
al=dP
goto cg
ci:Fn38023(m,bA)
a=m.M
goto cj
ck:Fn38023(m,bB)
a=m.M
goto cl
b9:Fn38023(m,bE)
a=m.M
goto ca
cb:Fn38023(m,bF)
a=m.M
goto cc
ab:x=Fn11437(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
*_i64(a,uint32(x))=111669149697
*_i32(a,uint32(x)+24)=0
dV= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=778
e1= *_i64(a,uint32(l1))
*_i32(a,uint32(l1))=x
*_i32(a,uint32(x)+16)=dV
*_i64(a,uint32(x)+8)=e1
bM=x
bN=2
goto ad
Q:base.MemoryCopy(m,bO,an,D)
goto R
S:e2=Fn13772(m,d)
a=m.M
e3= *_i64(a,uint32(d)+8)
as=e3
goto T
U:p=0
goto y
W:p=0
goto y
X:d6= *_i32(a,uint32(l0)+116)
d7= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(y))=an
bV=1
*_i32(a,uint32(y)+8)=d7+bV
*_i32(a,uint32(y)+4)=d6+bV
Fn10898(m,0,2,9531062,y)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
bW= *_i32(a,uint32(d)+4)
if bW&64!=0{E=F
goto j
}
d9= *_i32(a,uint32(d))
bX=d9-1
*_i32(a,uint32(d))=bX
if bX!=0{E=F
goto j
}
if bW&128!=0{goto cm
}
Fn11415(m,d)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
E=F
goto j
cm:Fn38023(m,d)
a=m.M
E=F
goto j
Y:Fn38023(m,d)
a=m.M
goto w
Z:b0= *_i32(a,uint32(p))
ee= *_i32(a,uint32(b0))
*_i32(a,uint32(b0))=ee+1
goto aa
}
func Fn10905(m*base.Module)int32{a:=m.M
var K,bB,bC,bD,b,al,am,L,d,bE,bF,bG,an,ao,ap,c int32
var bH,N,bI,bJ,bK,x,bL,e,bM,O,bN,y,bO,aq,h,bP int32
var P,bQ,bR,bS,z,bT,Q,A,bU,ar,i,bV,as,at,au,bW int32
var bX,av,bY,aw,bZ,n,b0,b1,b2,ax,b3,ay,b4,f,az,b5 int32
var b6,b7,b8,b9,ca,R,cb,B,cc,cd,ce,cf,cg,aA,ch,ci int32
var cj,aB,aC,aD,ck,cl,aE,aF,C,aG,cm,aH,cn,co,cp,aI int32
var cq,cr,o,aJ,p,j,cs,aK,ct,aL,D,aM,aN,cu,cv,aO int32
var aP,cw,cx,cy,cz,k,S,cA,T,aQ,q,U,aR,aS,cB,V int32
var cC,cD,aT,aU,l,cE,W,cF,cG,aV,cH,X,cI,cJ,aW,aX int32
var cK,E,aY,cL,r,cM,cN,cO,cP,cQ,cR,aZ,a0,cS,F,a1 int32
var a2,s,Y,cT,cU,cV,cW,cX,a3,cY,cZ,c0,c1,a4,G,c2 int32
var H,I,a5,Z,c3,aa,a6,ab,ac,c4,a7,c5,a8,t,ad,J int32
var u,ae,a9,ba,bb,c6,bc,bd,be,bf,af,bg,c7,bh,c8,c9 int32
var da,bi,bj,ag,bk,bl,db,ah,dc,dd,de int32
var v,w,bm,bn,bo,bp,df,dg,dh,g,bq,di,br,ai,bs,bt int64
var bu,dj,bv,bw,aj,bx,by,bz,ak,bA,dk int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=bF,bI,bJ,bQ,bR,bS,b0,b1,b2,cf,ch,ci,cq,cy
K=0
bB=m.G0
bC=m.G4
if bB-bC<65536{goto m
}
bD=m.G0
b=bD-208
m.G0=b
al= -1
am=K
L=K
d=K
n:if al!=1{goto o
}
ap=am
c=L
p:if ap==0{goto q
}
a4= -1
G=d
r: *(*int32)(unsafe.Add(a,_consts[33]))=c
c2=1
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(c2)
*_i32(a,uint32(b)+200)=G
*_i32(a,uint32(b)+204)=c
H=9221910
I=0
Fn37763(m)
a=m.M
a5=Fn37989(m,H,61)
a=m.M
if H==a5{goto s
}
Z=a5-H
c3=int32(*_u8(a,uint32(Z)+uint32(_consts[69])))
if c3!=0{t=I
goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[70]))
if aa==0{t=I
goto b
}
a6= *_i32(a,uint32(aa))
if a6==0{t=I
goto b
}
ab=a6
ac=aa+4
t:c4=Fn38000(m,H,ab,Z)
a=m.M
if c4==0{goto u
}
v:a8= *_i32(a,uint32(ac))
if a8!=0{ab=a8
ac=ac+4
goto t
}
t=I
b:ad=t
w:if ad==0{goto x
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=G
bx=0
J=ad
e:u=J+1
ae=int32(*_i8(a,uint32(J)))
a9=ae&255
if a9==32{J=u
goto e
}
if 4294967290<uint32(ae-14){J=u
goto e
}
ba=1
switch a9-43{case 0:bb=ba
goto f
default:case 2:goto y
}
bc=u-1
bd=ae
be=ba
z:bf=bd-48
if uint32(bf)<=9{goto A
}
ak=bx
B:if be!=0{goto C
}
bA=ak
D: *_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=G
c8=0
*(*uint8)(unsafe.Add(a,_consts[71]))=uint8(c8)
c9= *(*int32)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(c9)+248)=bA
x:m.G0=b+208
return a4
m:base.Wasm_trap_unreachable()
for{}
a:da=int32(m.ExcTag)
dk=int64(m.ExcVals[0])
m.ExcPending=0
if da==0{goto E
}
m.ExcPending=1
F:return 0
o: *_i32(a,uint32(b)+204)=L
*_i32(a,uint32(b)+200)=d
Fn13253(m,28088824,1024,9943,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=28089328
bG= *(*int32)(unsafe.Add(a,_consts[33]))
*(*int32)(unsafe.Add(a,_consts[33]))=b+32
an=b+32
ao=b+12
if ao!=0{*_i32(a,uint32(an)+4)=1
*_i32(a,uint32(an))=ao
ap=0
c=bG
goto p
}
base.Wasm_trap_unreachable()
for{}
q:bH=1
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(bH)
N=0
*(*uint8)(unsafe.Add(a,_consts[74]))=uint8(N)
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+204)=c
*(*int32)(unsafe.Add(a,_consts[75]))=N
v=0
*(*int64)(unsafe.Add(a,_consts[76]))=v
*(*int64)(unsafe.Add(a,_consts[77]))=v
*(*int64)(unsafe.Add(a,_consts[78]))=v
bI=28086616
*(*int64)(unsafe.Add(a,_consts[79]))=v
*(*int32)(unsafe.Add(a,_consts[80]))=N
*(*int64)(unsafe.Add(a,_consts[81]))=v
*(*int32)(unsafe.Add(a,_consts[79]))=4
bJ=28086648
bK= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=bK|1048576
x=0
*(*uint8)(unsafe.Add(a,_consts[82]))=uint8(x)
*(*uint8)(unsafe.Add(a,_consts[83]))=uint8(x)
*(*uint8)(unsafe.Add(a,_consts[84]))=uint8(x)
*(*uint16)(unsafe.Add(a,_consts[85]))=uint16(x)
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+204)=c
bL=m.G0
e=bL-16
m.G0=e
bM= *(*int32)(unsafe.Add(a,_consts[86]))
if bM!=0{goto G
}
H:bm=0
*_i64(a,uint32(e)+8)=bm
*_i64(a,uint32(e))=bm
bN=m.G0
y=bN-16
m.G0=y
bO= *(*int32)(unsafe.Add(a,_consts[87]))
aq=Fn37745(m,bO,1,y+8)
a=m.M
if aq!=0{goto I
}
*_i32(a,uint32(e)+12)=0
bn= *_i64(a,uint32(y)+8)
bo=1000000000
bp=base.I64_div_u_s(bn,bo)
*_i64(a,uint32(e))=bp
df=bn-bp*bo
*_u32(a,uint32(e)+8)=uint32(df)
J:m.G0=y+16
dg=int64(*_i32(a,uint32(e)+8))
dh= *_i64(a,uint32(e))
*(*int64)(unsafe.Add(a,_consts[88]))=dg+dh*1000000000
m.G0=e+16
h=Fn11454(m,65536)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
P=0
*_i32(a,uint32(h)+8)=P
*(*int32)(unsafe.Add(a,_consts[89]))=h
g=0
*(*int64)(unsafe.Add(a,_consts[90]))=g
*(*int32)(unsafe.Add(a,_consts[91]))=P
*(*int64)(unsafe.Add(a,_consts[92]))=g
*(*int64)(unsafe.Add(a,_consts[93]))=g
*(*int64)(unsafe.Add(a,_consts[94]))=g
*(*int64)(unsafe.Add(a,_consts[95]))=g
*(*int64)(unsafe.Add(a,_consts[96]))=g
*(*int64)(unsafe.Add(a,_consts[97]))=g
*_i32(a,uint32(h)+4)=h+65536
*_i32(a,uint32(h))=h+16
bQ=28088568
*(*int32)(unsafe.Add(a,_consts[98]))=P
*(*int64)(unsafe.Add(a,_consts[99]))=g
*(*int32)(unsafe.Add(a,_consts[100]))=12
bR=28088900
*(*int32)(unsafe.Add(a,_consts[101]))=0
*(*int64)(unsafe.Add(a,_consts[102]))=0
*(*int32)(unsafe.Add(a,_consts[103]))=28
bS=28088968
*(*int32)(unsafe.Add(a,_consts[104]))=0
*(*int64)(unsafe.Add(a,_consts[105]))=0
*(*int32)(unsafe.Add(a,_consts[106]))=4
*(*int64)(unsafe.Add(a,_consts[107]))=0
z=0
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(z)
*(*uint8)(unsafe.Add(a,_consts[109]))=uint8(z)
*(*uint8)(unsafe.Add(a,_consts[110]))=uint8(z)
*(*int32)(unsafe.Add(a,_consts[111]))=z
Fn13509(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn13515(m,28088620,40,9939,0)
a=m.M
bq=0
*(*int64)(unsafe.Add(a,_consts[112]))=bq
Q=0
*(*uint8)(unsafe.Add(a,_consts[113]))=uint8(Q)
*(*uint8)(unsafe.Add(a,_consts[114]))=uint8(Q)
*(*int64)(unsafe.Add(a,_consts[115]))=bq
*(*int32)(unsafe.Add(a,_consts[116]))=Q
A=0
*(*int32)(unsafe.Add(a,_consts[117]))=A
*(*int32)(unsafe.Add(a,_consts[118]))=15
*(*int32)(unsafe.Add(a,_consts[119]))=1
*(*uint8)(unsafe.Add(a,_consts[120]))=uint8(A)
*(*uint8)(unsafe.Add(a,_consts[121]))=uint8(A)
*(*int32)(unsafe.Add(a,_consts[122]))=A
*(*int32)(unsafe.Add(a,_consts[123]))=28089080
bU=28089208
*(*int32)(unsafe.Add(a,_consts[124]))=bU
di= *(*int64)(unsafe.Add(a,_consts[125]))
*(*int64)(unsafe.Add(a,_consts[126]))=di
br=0
*(*int64)(unsafe.Add(a,_consts[127]))=br
ar=262144
*(*int32)(unsafe.Add(a,_consts[128]))=ar
*(*int64)(unsafe.Add(a,_consts[129]))=br
i=Fn11454(m,ar)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
as=0
*_i32(a,uint32(i)+8)=as
*(*int32)(unsafe.Add(a,_consts[130]))=i
at=i+262144
*_i32(a,uint32(i)+4)=at
au=i+16
*_i32(a,uint32(i))=au
*(*int32)(unsafe.Add(a,_consts[131]))=at
*(*int32)(unsafe.Add(a,_consts[132]))=au
Fn13253(m,28089216,64,501,as)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn13521(m,28093036,8782)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
av=0
Fn13253(m,28089272,8,av,av)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aw=0
Fn13253(m,28089440,8,aw,aw)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
n=0
*(*int32)(unsafe.Add(a,_consts[133]))=n
*(*int32)(unsafe.Add(a,_consts[134]))=n
*(*int32)(unsafe.Add(a,_consts[135]))=n
*(*int32)(unsafe.Add(a,_consts[136]))=n
b0=28089664
*(*int32)(unsafe.Add(a,_consts[137]))=n
*(*int64)(unsafe.Add(a,_consts[138]))=0
*(*int32)(unsafe.Add(a,_consts[139]))=4
b1=28089680
*(*int32)(unsafe.Add(a,_consts[140]))=0
*(*int64)(unsafe.Add(a,_consts[141]))=0
*(*int32)(unsafe.Add(a,_consts[142]))=16
b2=28089696
*(*int32)(unsafe.Add(a,_consts[143]))=0
*(*int64)(unsafe.Add(a,_consts[144]))=0
*(*int32)(unsafe.Add(a,_consts[145]))=16
ax=Fn11462(m,4096)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[146]))= -1
*(*int32)(unsafe.Add(a,_consts[147]))=1024
*(*int32)(unsafe.Add(a,_consts[148]))=1
*(*int32)(unsafe.Add(a,_consts[149]))=ax
ay=0
*_i32(a,uint32(ax))=ay
Fn13253(m,28089768,8,9880,ay)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
f=0
*(*int32)(unsafe.Add(a,_consts[11]))=f
*(*uint8)(unsafe.Add(a,_consts[150]))=uint8(f)
*(*uint16)(unsafe.Add(a,_consts[151]))=uint16(f)
*(*int32)(unsafe.Add(a,_consts[152]))=f
*(*int32)(unsafe.Add(a,_consts[153]))=f
az=28089948
*(*int32)(unsafe.Add(a,_consts[66]))=az
*(*int64)(unsafe.Add(a,_consts[154]))=16
base.MemoryFill(m,az,f,int32(192))
*(*uint8)(unsafe.Add(a,_consts[155]))=uint8(f)
*(*int32)(unsafe.Add(a,_consts[156]))=f
ai=0
*(*int64)(unsafe.Add(a,_consts[157]))=ai
*(*int64)(unsafe.Add(a,_consts[158]))= -1
b5= *(*int32)(unsafe.Add(a,_consts[159]))
b6= *_i32(a,uint32(b5)+20)
*(*int32)(unsafe.Add(a,_consts[160]))=b6
b7= *(*int32)(unsafe.Add(a,_consts[161]))
b8= *_i32(a,uint32(b7)+20)
b9= *(*int32)(unsafe.Add(a,_consts[126]))
ca= *_i32(a,uint32(b9)+20)
*(*int64)(unsafe.Add(a,_consts[162]))=ai
*(*int64)(unsafe.Add(a,_consts[163]))=ai
*(*int32)(unsafe.Add(a,_consts[164]))=ca
*(*int32)(unsafe.Add(a,_consts[165]))=b8
R=Fn11470(m,1,56)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
B=0
*(*int32)(unsafe.Add(a,_consts[166]))=B
*(*int32)(unsafe.Add(a,_consts[167]))=R
*(*int32)(unsafe.Add(a,_consts[168]))=R
*_i32(a,uint32(R)+20)=1
*(*int32)(unsafe.Add(a,_consts[169]))=B
Fn13253(m,28090328,8,B,B)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn13253(m,28090512,8,501,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn13253(m,28090568,8,8783,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=28090624
*(*int32)(unsafe.Add(a,_consts[170]))=0
*(*int64)(unsafe.Add(a,_consts[171]))=0
*(*int32)(unsafe.Add(a,_consts[172]))=4
cg=1
*(*uint8)(unsafe.Add(a,_consts[173]))=uint8(cg)
bs=0
*(*int64)(unsafe.Add(a,_consts[174]))=bs
aA=0
*(*uint8)(unsafe.Add(a,_consts[175]))=uint8(aA)
ch=28094044
*(*int32)(unsafe.Add(a,_consts[176]))=aA
*(*int64)(unsafe.Add(a,_consts[177]))=bs
*(*int32)(unsafe.Add(a,_consts[178]))=4
ci=28094080
*(*int32)(unsafe.Add(a,_consts[179]))=0
*(*int64)(unsafe.Add(a,_consts[180]))=0
*(*int32)(unsafe.Add(a,_consts[181]))=8
cj=0
*(*uint8)(unsafe.Add(a,_consts[182]))=uint8(cj)
bt=0
*(*int64)(unsafe.Add(a,_consts[183]))=bt
*(*int64)(unsafe.Add(a,_consts[184]))=bt
aB=0
*(*uint8)(unsafe.Add(a,_consts[185]))=uint8(aB)
aC= *(*int32)(unsafe.Add(a,_consts[186]))
if aC==aB{goto g
}
aD=aC<<2
if aD==0{goto g
}
ck= *(*int32)(unsafe.Add(a,_consts[187]))
cl= *(*int32)(unsafe.Add(a,_consts[188]))
base.MemoryFill(m,ck+cl<<2,int32(0),aD)
g:aE= *(*int32)(unsafe.Add(a,_consts[189]))
if aE==0{goto h
}
aF= *(*int32)(unsafe.Add(a,_consts[190]))
if aF==0{goto h
}
base.MemoryFill(m,aE,int32(0),aF)
h:C=0
*(*int32)(unsafe.Add(a,_consts[191]))=C
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
*(*int32)(unsafe.Add(a,_consts[192]))=C
bu=0
*(*int64)(unsafe.Add(a,_consts[193]))=bu
*(*int64)(unsafe.Add(a,_consts[194]))=bu
aG=88
base.MemoryFill(m,int32(28001248),C,aG)
base.MemoryFill(m,int32(28001400),C,aG)
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
Fn11069(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+204)=c
dj= *(*int64)(unsafe.Add(a,_consts[195]))
bv= *(*int64)(unsafe.Add(a,_consts[196]))
if bv== -1{goto K
}
bw=bv
L:Fn12033(m,bw)
a=m.M
aH= *(*int32)(unsafe.Add(a,_consts[197]))
if aH==0{goto i
}
cn=int32(*_u8(a,uint32(aH)))
if cn==0{goto i
}
*(*int64)(unsafe.Add(a,_consts[198]))=0
i:co=int32(*(*uint8)(unsafe.Add(a,_consts[199])))
if co!=1{goto j
}
cp=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if cp&1!=0{goto j
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
aI=1
cq=Fn11072(m,9432932,23,aI,aI)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
j:o= *(*int32)(unsafe.Add(a,_consts[200]))
if o!=0{goto M
}
aj= *(*int64)(unsafe.Add(a,_consts[201]))
if aj!=0{goto N
}
cx=int32(*(*uint8)(unsafe.Add(a,_consts[202])))
if cx!=1{k=d
goto c
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
cy=28086648
cz= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=cz&-2|1
k=d
c: *_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=k
S=0
base.MemoryFill(m,int32(28086360),S,int32(96))
Fn11042(m,S,S)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[203]))
aQ= *_i32(a,uint32(T)+20)
if aQ!=0{goto O
}
P: *_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=k
cS=m.G0
F=cS-16
m.G0=F
a1= *(*int32)(unsafe.Add(a,_consts[204]))
a2= *_i32(a,uint32(a1))
if a2==0{goto k
}
s=a2
Y=a1+4
Q:cT=int32(*_u8(a,uint32(s)+76))
cU= *_i32(a,uint32(s)+84)
cV= *_i32(a,uint32(s)+36)
cW=m.T0[cV].(func(*base.Module,int32,int32)int32)(m,cT,cU)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW!= -1{goto R
}
cY= *_i32(a,uint32(s)+20)
*_i32(a,uint32(F))=cY
Fn13870(m,2,9062785,F)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn37793(m,1)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
G:w=0
*(*int64)(unsafe.Add(a,_consts[205]))=w
*(*int64)(unsafe.Add(a,_consts[206]))=w
*(*int64)(unsafe.Add(a,_consts[207]))=4294967296
*(*int64)(unsafe.Add(a,_consts[208]))=w
*(*int64)(unsafe.Add(a,_consts[209]))=w
*(*int64)(unsafe.Add(a,_consts[210]))=w
*(*int32)(unsafe.Add(a,_consts[211]))=1
O=0
*(*int32)(unsafe.Add(a,_consts[212]))=O
*(*int32)(unsafe.Add(a,_consts[213]))=O
*(*uint8)(unsafe.Add(a,_consts[214]))=uint8(O)
goto H
I: *(*int32)(unsafe.Add(a,_consts[17]))=aq
goto J
K:bw=dj
goto L
M:aJ= *_i32(a,uint32(o)+4)
if aJ&64!=0{goto S
}
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+204)=c
p= *_i32(a,uint32(o)+16)
j=Fn11462(m,(p+28)&-8)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(j)+16)=p
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
aK=j+20
if p!=0{goto T
}
U:ct=0
*_u8(a,uint32(p+aK))=uint8(ct)
aL=22
D=j
aM=j
V: *_i32(a,uint32(b)+16)=aM
*_i32(a,uint32(b)+200)=D
*_i32(a,uint32(b)+204)=c
if aL&64!=0{goto W
}
aN=262
X: *_i32(a,uint32(b)+24)=aN
Fn10976(m,b+16,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=D
Fn13803(m,b+16)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
k=D
goto c
S:aL=aJ
D=d
aM=o
goto V
T:base.MemoryCopy(m,aK,o+20,p)
goto U
W:aN=6
goto X
N: *_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
aO=0
if 1<aj{goto Y
}
aP=aO
Z:Fn10976(m,aO,aP)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
k=d
goto c
Y:aP=base.I32_wrap_i64(aj)
goto Z
O:q= *_i32(a,uint32(T)+16)
U=aQ<<5
aR=32
aS=U-aR
if aS&aR==0{goto aa
}
aU=q
ab:if aS!=0{goto ac
}
ad:cK= *_i32(a,uint32(T)+16)
E=cK
aY=U
ae:cL=int32(*_u8(a,uint32(E+8)))
if cL==0{goto d
}
r= *_i32(a,uint32(E))
cM=int32(*_u8(a,uint32(r)+9))
if cM!=1{goto d
}
cN=int32(*_u8(a,uint32(r)+8))
if cN!=0{goto d
}
cO= *_i32(a,uint32(r))
cP= *_i32(a,uint32(r)+4)
cQ=m.T0[cP].(func(*base.Module,int32)int32)(m,cO)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_u8(a,uint32(r)+9)=uint8(cQ)
d:aZ=32
a0=aY-aZ
if a0!=0{E=E+aZ
aY=a0
goto ae
}
goto P
aa:cB=int32(*_u8(a,uint32(q)+8))
if cB!=0{goto af
}
ag:aU=q+32
goto ab
af:V= *_i32(a,uint32(q))
cC=int32(*_u8(a,uint32(V)+8))
if cC==0{goto ah
}
aT=1
ai: *_u8(a,uint32(V)+9)=uint8(aT)
goto ag
ah:cD= *_i32(a,uint32(V)+4)
aT=base.B2i32(cD!=0)
goto ai
ac:l=aU
aj:cE=int32(*_u8(a,uint32(l+8)))
if cE!=0{goto ak
}
al:cH=int32(*_u8(a,uint32(l+40)))
if cH!=0{goto am
}
an:aX=l- -64
if aX!=q+U{l=aX
goto aj
}
goto ad
ak:W= *_i32(a,uint32(l))
cF=int32(*_u8(a,uint32(W)+8))
if cF==0{goto ao
}
aV=1
ap: *_u8(a,uint32(W)+9)=uint8(aV)
goto al
ao:cG= *_i32(a,uint32(W)+4)
aV=base.B2i32(cG!=0)
goto ap
am:X= *_i32(a,uint32(l+32))
cI=int32(*_u8(a,uint32(X)+8))
if cI==0{goto aq
}
aW=1
ar: *_u8(a,uint32(X)+9)=uint8(aW)
goto an
aq:cJ= *_i32(a,uint32(X)+4)
aW=base.B2i32(cJ!=0)
goto ar
k:m.G0=F+16
c1=1
*(*uint8)(unsafe.Add(a,_consts[83]))=uint8(c1)
a4=0
G=k
goto r
R:a3= *_i32(a,uint32(Y))
if a3!=0{s=a3
Y=Y+4
goto Q
}
goto k
s:ad=0
goto w
as:t=a7+1
goto b
u:a7=ab+Z
c5=int32(*_u8(a,uint32(a7)))
if c5==61{goto as
}
goto v
f:c6=int32(*_i8(a,uint32(u)))
bc=u
bd=c6
be=bb
goto z
y:bb=0
goto f
A:af=bc+1
bg=bf
by=bx
at:bz=by*10-base.I64_extend_i32_u(bg)
c7=int32(*_i8(a,uint32(af)))
bh=c7-48
if uint32(bh)<10{af=af+1
bg=bh
by=bz
goto at
}
ak=bz
goto B
C:bA=0-ak
goto D
E:bi=int32(dk)
m.G0=b
bj= *_i32(a,uint32(bi+4))
ag= *_i32(a,uint32(bi))
bk=b+12
bl= *_i32(a,uint32(ag)+4)
if bl==0{goto l
}
if bk==0{goto l
}
db= *_i32(a,uint32(ag))
if db==bk{goto au
}
ah=0
av:if ah!=0{goto aw
}
Fn14365(m,ag,bj)
a=m.M
de=m.ExcPending
if de!=0{goto F
}
base.Wasm_trap_unreachable()
for{}
l:base.Wasm_trap_unreachable()
for{}
au:ah=bl
goto av
aw:dc= *_i32(a,uint32(b)+204)
dd= *_i32(a,uint32(b)+200)
al=ah
am=bj
L=dc
d=dd
goto n
}
func Fn11307(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ao,dA,e,N,aQ,dB,aR,b,aS,aT,f,O,P,aU,aV,aW int32
var ap,aq,aX,ar,as,at,aY,au,aZ,a0,d,a1,g,dC,a2,dD int32
var dE,dF,av,Q,a3,a4,a5,aw,i,a6,R,a7,a8,a9,ax,j int32
var ba,S,bb,bc,bd,be,bf,bg,bh,bi,bj,dG,dH,ay,dI,bk int32
var dJ,c,k,bl,l,bm,n,T,bn,bo,bp,az,o,bq,br,bs int32
var aA,p,bt,U,bu,bv,bw,aB,q,bx,V,by,bz,bA,bB,bC int32
var bD,bE,bF,W,bG,bH,bI,aC,r,bJ,X,bK,bL,bM,bN,bO int32
var bP,bQ,bR,s,t,bS,bT,bU,aD,u,bV,Y,bW,bX,bY,aE int32
var v,bZ,Z,b0,b1,b2,b3,b4,b5,b6,b7,w,b8,x,b9,ca int32
var cb,aF,y,cc,aa,cd,ce,cf,aG,z,cg,ab,ch,ci,cj,ck int32
var cl,cm,cn,co,A,ac,cp,B,ad,cq,cr,cs,aH,C,ct,cu int32
var cv,aI,D,cw,ae,cx,cy,cz,aJ,E,cA,af,cB,cC,cD,cE int32
var cF,cG,cH,cI,F,ag,cJ,cK,cL,aK,G,cM,ah,cN,cO,cP int32
var aL,H,cQ,ai,cR,cS,cT,cU,cV,cW,cX,cY,aj,cZ,c0,c1 int32
var aM,I,c2,ak,c3,c4,c5,c6,c7,c8,c9,da,dK,al,db,dc int32
var dd,aN,J,de,am,df,dg,dh,aO,K,di,an,dj,dk,dl,dm int32
var dn,do,dp,dq,dr,h,ds,dt,du,dv,aP,L,dw,dx,dy,dL int32
var dz int64
ao=m.G0
dA= *_i32(a,uint32(l2)+40)
e= *_i32(a,uint32(l2)+24)
N=e<<2
if 32769<=uint32(N){goto m
}
aR=ao-(N+15)&-16
m.G0=aR
b=aR
n:if 0<e{goto o
}
p:if 32769<=uint32(N){goto q
}
f:m.G0=ao
return 0
m:aQ=Fn11462(m,N)
a=m.M
dB=m.ExcPending
if dB!=0{goto g
}
if aQ!=0{b=aQ
goto n
}
m.G0=ao
return-1
g:return 0
o:aS=e&3
aT=0
if 4<=uint32(e){goto r
}
aq=aT
s:aX=aq<<2
ar=aq
as=l0+aX
at=aX+b
aY=aS
t:au=1
*_i32(a,uint32(at))=au
*_i32(a,uint32(as))=ar
aZ=4
a0=aY-au
if a0!=0{ar=ar+au
as=as+aZ
at=at+aZ
aY=a0
goto t
}
u:d=0
v:a1=dA+d<<5
g= *_i32(a,uint32(a1)+16)
if g!=0{goto w
}
ay= *_i32(a,uint32(a1)+8)
if ay<0{goto a
}
dI= *_i32(a,uint32(l1)+68)
bk=dI+ay*28
dJ= *_i32(a,uint32(l2)+36)
c=dJ+ay*36
k= *_i32(a,uint32(c)+12)
if k<0{goto b
}
bl=int32(*_u8(a,uint32(bk)+24))
l= *_i32(a,uint32(c))
if 0<=l{goto x
}
if bl&255!=22{goto b
}
y:n= *_i32(a,uint32(c)+4)
if n<0{goto b
}
T= *_i32(a,uint32(c)+12)
bn= *_i32(a,uint32(l0+T<<2))
if T!=bn{goto z
}
U=T
A:bu= *_i32(a,uint32(l0+n<<2))
if bu!=n{goto B
}
V=n
C:if V==U{goto b
}
by=2
bz=V<<(uint(by)%32)
bA=b+bz
bB= *_i32(a,uint32(bA))
bC=U<<(uint(by)%32)
bD=b+bC
bE= *_i32(a,uint32(bD))
bF=bB+bE
if bE<bB{goto D
}
*_i32(a,uint32(bD))=bF
*_i32(a,uint32(l0+bz))=U
b:s= *_i32(a,uint32(c)+16)
if s<0{goto c
}
t= *_i32(a,uint32(c)+4)
if t<0{goto c
}
bS= *_i32(a,uint32(l0+s<<2))
if bS!=s{goto E
}
Y=s
F:bW= *_i32(a,uint32(l0+t<<2))
if bW!=t{goto G
}
Z=t
H:if Y==Z{goto c
}
b0=2
b1=Z<<(uint(b0)%32)
b2=b+b1
b3= *_i32(a,uint32(b2))
b4=Y<<(uint(b0)%32)
b5=b+b4
b6= *_i32(a,uint32(b5))
b7=b3+b6
if b6<b3{goto I
}
*_i32(a,uint32(b5))=b7
*_i32(a,uint32(l0+b1))=Y
c:w= *_i32(a,uint32(c)+20)
if w<0{goto a
}
b8=int32(*_u8(a,uint32(bk)+24))
x= *_i32(a,uint32(c)+8)
if x<0{goto e
}
if b8==31{goto h
}
b9= *_i32(a,uint32(l0+w<<2))
if b9!=w{goto J
}
aa=w
K:cd= *_i32(a,uint32(l0+x<<2))
if cd!=x{goto L
}
ab=x
M:if aa==ab{goto e
}
ch=2
ci=ab<<(uint(ch)%32)
cj=b+ci
ck= *_i32(a,uint32(cj))
cl=aa<<(uint(ch)%32)
cm=b+cl
cn= *_i32(a,uint32(cm))
co=ck+cn
if cn<ck{goto N
}
*_i32(a,uint32(cm))=co
*_i32(a,uint32(l0+ci))=aa
e:switch b8-22{case 0:goto O
default:case 9:goto h
}
a:dr=d+1
if dr!=e{d=dr
goto v
}
h=0
P:ds=l0+h<<2
dt= *_i32(a,uint32(ds))
if h!=dt{goto Q
}
dx=h
R: *_i32(a,uint32(ds))=dx
dy=h+1
if dy!=e{h=dy
goto P
}
goto p
r:f=aT
O=0
S:P=l0+O
*_i32(a,uint32(P))=f
aU=O+b
dz=4294967297
*_i64(a,uint32(aU))=dz
aV=4
*_i32(a,uint32(P+aV))=f+1
aW=8
*_i32(a,uint32(P+aW))=f+2
*_i32(a,uint32(P+12))=f+3
*_i64(a,uint32(aU+aW))=dz
ap=f+aV
if ap!=e&2147483644{f=ap
O=O+16
goto S
}
if aS==0{goto u
}
aq=ap
goto s
T:dK= *_i32(a,uint32(g)+80)
al= *_i32(a,uint32(dK))
db= *_i32(a,uint32(l0+d<<2))
if d!=db{goto U
}
am=d
V:df= *_i32(a,uint32(l0+al<<2))
if df!=al{goto W
}
an=al
X:if an==am{goto a
}
dj=2
dk=an<<(uint(dj)%32)
dl=b+dk
dm= *_i32(a,uint32(dl))
dn=am<<(uint(dj)%32)
do=b+dn
dp= *_i32(a,uint32(do))
dq=dm+dp
if dp<dm{goto Y
}
*_i32(a,uint32(do))=dq
*_i32(a,uint32(l0+dk))=am
goto a
w:dC= *_i32(a,uint32(g)+4)
if 0<=dC{goto T
}
a2= *_i32(a,uint32(l2)+8)
dD= *_i32(a,uint32(g)+64)
dE= *_i32(a,uint32(a2+dD*56)+20)
if dE==0{goto a
}
dF= *_i32(a,uint32(g)+80)
av=0
Z:Q= *_i32(a,uint32(dF+av<<2))
a3= *_i32(a,uint32(l0+d<<2))
if d!=a3{goto aa
}
R=d
ab:a7= *_i32(a,uint32(l0+Q<<2))
if a7!=Q{goto ac
}
S=Q
ad:if S==R{goto i
}
bb=2
bc=S<<(uint(bb)%32)
bd=b+bc
be= *_i32(a,uint32(bd))
bf=R<<(uint(bb)%32)
bg=b+bf
bh= *_i32(a,uint32(bg))
bi=be+bh
if bh<be{goto ae
}
*_i32(a,uint32(bg))=bi
*_i32(a,uint32(l0+bc))=R
i:bj=av+1
dG= *_i32(a,uint32(g)+64)
dH= *_i32(a,uint32(a2+dG*56)+20)
if uint32(bj)<uint32(dH){av=bj
goto Z
}
goto a
aa:a4=d
a5=a3
af:aw=2
i= *_i32(a,uint32(l0+a5<<(uint(aw)%32)))
*_i32(a,uint32(l0+a4<<(uint(aw)%32)))=i
a6= *_i32(a,uint32(l0+i<<(uint(aw)%32)))
if i!=a6{a4=i
a5=a6
goto af
}
R=i
goto ab
ac:a8=Q
a9=a7
ag:ax=2
j= *_i32(a,uint32(l0+a9<<(uint(ax)%32)))
*_i32(a,uint32(l0+a8<<(uint(ax)%32)))=j
ba= *_i32(a,uint32(l0+j<<(uint(ax)%32)))
if j!=ba{a8=j
a9=ba
goto ag
}
S=j
goto ad
ae: *_i32(a,uint32(bd))=bi
*_i32(a,uint32(l0+bf))=S
goto i
j:bG= *_i32(a,uint32(l0+l<<2))
if bG!=l{goto ah
}
X=l
ai:if W==X{goto b
}
bK=2
bL=X<<(uint(bK)%32)
bM=b+bL
bN= *_i32(a,uint32(bM))
bO=W<<(uint(bK)%32)
bP=b+bO
bQ= *_i32(a,uint32(bP))
bR=bN+bQ
if bQ<bN{goto aj
}
*_i32(a,uint32(bP))=bR
*_i32(a,uint32(l0+bL))=W
goto b
z:br=T
bs=bn
ak:aA=2
p= *_i32(a,uint32(l0+bs<<(uint(aA)%32)))
*_i32(a,uint32(l0+br<<(uint(aA)%32)))=p
bt= *_i32(a,uint32(l0+p<<(uint(aA)%32)))
if p!=bt{br=p
bs=bt
goto ak
}
U=p
goto A
al:bo=k
bp=bm
am:az=2
o= *_i32(a,uint32(l0+bp<<(uint(az)%32)))
*_i32(a,uint32(l0+bo<<(uint(az)%32)))=o
bq= *_i32(a,uint32(l0+o<<(uint(az)%32)))
if o!=bq{bo=o
bp=bq
goto am
}
W=o
goto j
x:if bl&255==22{goto y
}
bm= *_i32(a,uint32(l0+k<<2))
if k!=bm{goto al
}
W=k
goto j
B:bv=n
bw=bu
an:aB=2
q= *_i32(a,uint32(l0+bw<<(uint(aB)%32)))
*_i32(a,uint32(l0+bv<<(uint(aB)%32)))=q
bx= *_i32(a,uint32(l0+q<<(uint(aB)%32)))
if q!=bx{bv=q
bw=bx
goto an
}
V=q
goto C
D: *_i32(a,uint32(bA))=bF
*_i32(a,uint32(l0+bC))=V
goto b
ah:bH=l
bI=bG
ao:aC=2
r= *_i32(a,uint32(l0+bI<<(uint(aC)%32)))
*_i32(a,uint32(l0+bH<<(uint(aC)%32)))=r
bJ= *_i32(a,uint32(l0+r<<(uint(aC)%32)))
if r!=bJ{bH=r
bI=bJ
goto ao
}
X=r
goto ai
aj: *_i32(a,uint32(bM))=bR
*_i32(a,uint32(l0+bO))=X
goto b
E:bT=s
bU=bS
ap:aD=2
u= *_i32(a,uint32(l0+bU<<(uint(aD)%32)))
*_i32(a,uint32(l0+bT<<(uint(aD)%32)))=u
bV= *_i32(a,uint32(l0+u<<(uint(aD)%32)))
if u!=bV{bT=u
bU=bV
goto ap
}
Y=u
goto F
G:bX=t
bY=bW
aq:aE=2
v= *_i32(a,uint32(l0+bY<<(uint(aE)%32)))
*_i32(a,uint32(l0+bX<<(uint(aE)%32)))=v
bZ= *_i32(a,uint32(l0+v<<(uint(aE)%32)))
if v!=bZ{bX=v
bY=bZ
goto aq
}
Z=v
goto H
I: *_i32(a,uint32(b2))=b7
*_i32(a,uint32(l0+b4))=Z
goto c
k:cZ= *_i32(a,uint32(l0+A<<2))
if cZ!=A{goto ar
}
ak=A
as:if ak==aj{goto a
}
c3=2
c4=ak<<(uint(c3)%32)
c5=b+c4
c6= *_i32(a,uint32(c5))
c7=aj<<(uint(c3)%32)
c8=b+c7
c9= *_i32(a,uint32(c8))
da=c6+c9
if c9<c6{goto at
}
*_i32(a,uint32(c8))=da
*_i32(a,uint32(l0+c4))=aj
goto a
d:F= *_i32(a,uint32(c)+12)
if F<0{goto a
}
ag= *_i32(a,uint32(c)+20)
cJ= *_i32(a,uint32(l0+ag<<2))
if ag!=cJ{goto au
}
ah=ag
av:cN= *_i32(a,uint32(l0+F<<2))
if cN!=F{goto aw
}
ai=F
ax:if ai==ah{goto a
}
cR=2
cS=ai<<(uint(cR)%32)
cT=b+cS
cU= *_i32(a,uint32(cT))
cV=ah<<(uint(cR)%32)
cW=b+cV
cX= *_i32(a,uint32(cW))
cY=cU+cX
if cX<cU{goto ay
}
*_i32(a,uint32(cW))=cY
*_i32(a,uint32(l0+cS))=ah
goto a
l:cx= *_i32(a,uint32(l0+B<<2))
if cx!=B{goto az
}
af=B
aA:if af==ae{goto d
}
cB=2
cC=af<<(uint(cB)%32)
cD=b+cC
cE= *_i32(a,uint32(cD))
cF=ae<<(uint(cB)%32)
cG=b+cF
cH= *_i32(a,uint32(cG))
cI=cE+cH
if cH<cE{goto aB
}
*_i32(a,uint32(cG))=cI
*_i32(a,uint32(l0+cC))=ae
goto d
aC:cu=ad
cv=cq
aD:aI=2
D= *_i32(a,uint32(l0+cv<<(uint(aI)%32)))
*_i32(a,uint32(l0+cu<<(uint(aI)%32)))=D
cw= *_i32(a,uint32(l0+D<<(uint(aI)%32)))
if D!=cw{cu=D
cv=cw
goto aD
}
ae=D
goto l
aE:cr=ac
cs=cp
aF:aH=2
C= *_i32(a,uint32(l0+cs<<(uint(aH)%32)))
*_i32(a,uint32(l0+cr<<(uint(aH)%32)))=C
ct= *_i32(a,uint32(l0+C<<(uint(aH)%32)))
if C!=ct{cr=C
cs=ct
goto aF
}
aj=C
goto k
O:B= *_i32(a,uint32(c)+4)
if B<0{goto d
}
ad= *_i32(a,uint32(c)+20)
cq= *_i32(a,uint32(l0+ad<<2))
if ad!=cq{goto aC
}
ae=ad
goto l
h:A= *_i32(a,uint32(c))
if A<0{goto a
}
ac= *_i32(a,uint32(c)+20)
cp= *_i32(a,uint32(l0+ac<<2))
if ac!=cp{goto aE
}
aj=ac
goto k
J:ca=w
cb=b9
aG:aF=2
y= *_i32(a,uint32(l0+cb<<(uint(aF)%32)))
*_i32(a,uint32(l0+ca<<(uint(aF)%32)))=y
cc= *_i32(a,uint32(l0+y<<(uint(aF)%32)))
if y!=cc{ca=y
cb=cc
goto aG
}
aa=y
goto K
L:ce=x
cf=cd
aH:aG=2
z= *_i32(a,uint32(l0+cf<<(uint(aG)%32)))
*_i32(a,uint32(l0+ce<<(uint(aG)%32)))=z
cg= *_i32(a,uint32(l0+z<<(uint(aG)%32)))
if z!=cg{ce=z
cf=cg
goto aH
}
ab=z
goto M
N: *_i32(a,uint32(cj))=co
*_i32(a,uint32(l0+cl))=ab
goto e
az:cy=B
cz=cx
aI:aJ=2
E= *_i32(a,uint32(l0+cz<<(uint(aJ)%32)))
*_i32(a,uint32(l0+cy<<(uint(aJ)%32)))=E
cA= *_i32(a,uint32(l0+E<<(uint(aJ)%32)))
if E!=cA{cy=E
cz=cA
goto aI
}
af=E
goto aA
aB: *_i32(a,uint32(cD))=cI
*_i32(a,uint32(l0+cF))=af
goto d
au:cK=ag
cL=cJ
aJ:aK=2
G= *_i32(a,uint32(l0+cL<<(uint(aK)%32)))
*_i32(a,uint32(l0+cK<<(uint(aK)%32)))=G
cM= *_i32(a,uint32(l0+G<<(uint(aK)%32)))
if G!=cM{cK=G
cL=cM
goto aJ
}
ah=G
goto av
aw:cO=F
cP=cN
aK:aL=2
H= *_i32(a,uint32(l0+cP<<(uint(aL)%32)))
*_i32(a,uint32(l0+cO<<(uint(aL)%32)))=H
cQ= *_i32(a,uint32(l0+H<<(uint(aL)%32)))
if H!=cQ{cO=H
cP=cQ
goto aK
}
ai=H
goto ax
ay: *_i32(a,uint32(cT))=cY
*_i32(a,uint32(l0+cV))=ai
goto a
ar:c0=A
c1=cZ
aL:aM=2
I= *_i32(a,uint32(l0+c1<<(uint(aM)%32)))
*_i32(a,uint32(l0+c0<<(uint(aM)%32)))=I
c2= *_i32(a,uint32(l0+I<<(uint(aM)%32)))
if I!=c2{c0=I
c1=c2
goto aL
}
ak=I
goto as
at: *_i32(a,uint32(c5))=da
*_i32(a,uint32(l0+c7))=ak
goto a
U:dc=d
dd=db
aM:aN=2
J= *_i32(a,uint32(l0+dd<<(uint(aN)%32)))
*_i32(a,uint32(l0+dc<<(uint(aN)%32)))=J
de= *_i32(a,uint32(l0+J<<(uint(aN)%32)))
if J!=de{dc=J
dd=de
goto aM
}
am=J
goto V
W:dg=al
dh=df
aN:aO=2
K= *_i32(a,uint32(l0+dh<<(uint(aO)%32)))
*_i32(a,uint32(l0+dg<<(uint(aO)%32)))=K
di= *_i32(a,uint32(l0+K<<(uint(aO)%32)))
if K!=di{dg=K
dh=di
goto aN
}
an=K
goto X
Y: *_i32(a,uint32(dl))=dq
*_i32(a,uint32(l0+dn))=an
goto a
Q:du=h
dv=dt
aO:aP=2
L= *_i32(a,uint32(l0+dv<<(uint(aP)%32)))
*_i32(a,uint32(l0+du<<(uint(aP)%32)))=L
dw= *_i32(a,uint32(l0+L<<(uint(aP)%32)))
if L!=dw{du=L
dv=dw
goto aO
}
dx=L
goto R
q:Fn11415(m,b)
a=m.M
dL=m.ExcPending
if dL!=0{goto g
}
goto f
goto f
}
func Fn11421(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,n,g,o,h,i,A,p,B,c,q,r,d,j int32
var C,s,e,D,E,F,G,H,t,I,J,k,f,K,L,N int32
var l,u,O,P,v,w,Q,R,S,T int32
var x int64
_=S
y=m.G0
b=y-16
m.G0=b
z= *(*int32)(unsafe.Add(a,_consts[136]))
if z!=0{goto e
}
K=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if K==0{goto f
}
L= *(*int32)(unsafe.Add(a,_consts[215]))
N= *(*int32)(unsafe.Add(a,_consts[216]))
l=L
u=N
g:if l!=0{v=l
w=u
goto h
}
f:O= *(*int32)(unsafe.Add(a,_consts[217]))
P= *_i32(a,uint32(O)+44)
v=P
w=0
h:Q= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(b)+12)=w
*_i32(a,uint32(b)+8)=v+20
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=Q
R= *(*int32)(unsafe.Add(a,_consts[12]))
S=Fn37939(m,R,9771848,b)
a=m.M
T=m.ExcPending
if T!=0{goto i
}
Fn37753(m,137)
a=m.M
base.Wasm_trap_unreachable()
for{}
e:n= *(*int32)(unsafe.Add(a,_consts[218]))
if n!=0{c=n
goto b
}
g=0
o= *(*int32)(unsafe.Add(a,_consts[136]))
if o==g{c=g
goto b
}
h=o
j:i= *_i32(a,uint32(h)+12)
if i!=0{goto k
}
l:p= *_i32(a,uint32(h)+32)
if p!=0{h=p
goto j
}
c=g
b:q=0
x= *(*int64)(unsafe.Add(a,_consts[158]))
if x== -1{goto m
}
f=base.I32_wrap_i64(x)
c:l=c
u=f
goto g
n:B= *_i32(a,uint32(i)+104)
c=B
goto b
k:A=int32(*_u8(a,uint32(i)))
if A!=1{goto n
}
goto l
m:r= *(*int32)(unsafe.Add(a,_consts[136]))
if r==0{k=q
goto d
}
d=r
o:j= *_i32(a,uint32(d)+12)
if j!=0{goto p
}
q:s= *_i32(a,uint32(d)+32)
if s!=0{d=s
goto o
}
k=q
d:f=k
goto c
r:e= *_i32(a,uint32(d))
if e==0{goto s
}
F= *(*int32)(unsafe.Add(a,_consts[11]))
if F==0{goto a
}
G=int32(*_u8(a,uint32(e)+24))
if G!=149{goto a
}
H= *_i32(a,uint32(e)+20)
if H!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[219]))
if t==0{goto a
}
I= *_i32(a,uint32(t)+20)
f=I
goto c
p:C=int32(*_u8(a,uint32(j)))
if C!=1{goto r
}
goto q
s:D= *_i32(a,uint32(j)+68)
E= *_i32(a,uint32(D)+20)
f=E
goto c
a:J= *_i32(a,uint32(e)+20)
k=J
goto d
i:return
}
func Fn14897(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ef,c,bO,bP,bQ,a1,bR,aF,a2,i,e,g,a3,aG,eg,bS int32
var I,bT,aH,bU,b,bV,bW,bX,bY,J,a4,bZ,aI,b0,a5,eh int32
var a6,b1,b2,w,b3,ak,b4,b5,f,d,al,a7,b6,b7,b8,a8 int32
var p,ei,aJ,ej,ek,r,am,a9,b9,aK,ca,cb,cc,K,cd,ce int32
var cf,cg,ch,an,L,el,em,ci,ba,N,en,eo,cj,x,aL,ck int32
var cl,cm,cn,co,O,cp,cq,cr,cs,ct,ao,P,ep,eq,cu,bb int32
var Q,er,es,cv,bc,cw,y,cx,et,eu,ev,ew,ex,ey,ez,eA int32
var eB,h,eC,aM,bd,eD,be,s,R,ap,S,bf,cy,j,eE,cz int32
var bg,eF,eG,t,aq,bh,cA,aN,cB,cC,cD,T,cE,cF,cG,cH int32
var cI,ar,U,eH,eI,cJ,bi,V,eJ,eK,cK,z,aO,cL,cM,cN int32
var cO,cP,W,cQ,cR,cS,cT,cU,as,X,eL,eM,cV,bj,Y,eN int32
var eO,cW,bk,bl,cX,cY,A,Z,B,eP,eQ,eR,eS,eT,eU,eV int32
var eW,eX,k,bm,cZ,bn,C,q,D,c0,aP,eY,bo,bp,at,aQ int32
var bq,eZ,e0,c1,c2,c3,aR,aS,br,bs,u,bt,E,F,aT,au int32
var aa,c4,c5,c6,c7,c8,c9,av,ab,da,db,dc,dd,ac,bu,de int32
var bv,bw,df,e1,bx,dg,dh,di,dj,dk,n,o,e2,dl,e3,dm int32
var e4,dn,e5,do,e6,dp,e7,dq,e8,dr,e9,ds,dt,fa,by,fb int32
var du,fc,fd,G,dv,fe,dw,aU,ff,aV,dx,dy,dz,dA,bz,dB int32
var aW,dC,bA,fg,bB,dD,dE,l,bC,aX,bD,dF,bE,aw,bF,ax int32
var fh,dG,bG,fi,fj,dH,v,ay,bH,dI,aY,dJ,dK,dL,ad,dM int32
var dN,dO,dP,dQ,az,ae,fk,fl,dR,bI,af,fm,fn,dS,H,aZ int32
var dT,dU,dV,dW,dX,ag,dY,dZ,d0,d1,d2,aA,ah,fo,fp,d3 int32
var bJ,ai,fq,fr,d4,bK,bL,d5,fs,aj,d6,ft,d7,fu,d8,a0 int32
var aB,aC,aD,aE,d9,ea,eb,ec int32
var ed,bM,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI int64
var fJ,fK,ee,bN,fL,fM,fN,fO int64
_,_,_,_,_=ei,eC,eE,eY,fh
ef=m.G0
c=ef-16
m.G0=c
bO= *_i32(a,uint32(l2)+4)
bP= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
bQ= *_i32(a,uint32(l0)+196)
a1=4
bR= *_i32(a,uint32(l0)+200)
if uint32(bR)<=uint32(a1){goto C
}
aF=bR
D:if 6<=uint32(aF){goto E
}
a2=aF
F:i= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+12)
g=i+e
a3= *_i32(a,uint32(l0)+180)
aG= *_i32(a,uint32(a3)+4)
eg= *_i32(a,uint32(a3)+12)
bS=aG+eg
I= *_i32(a,uint32(a3))
bT=base.B2i32(l3-g==bS-I)
aH= *_i32(a,uint32(l0)+28)
bU=8
b=l3+l4
bV=b-15
bW=aH+i
bX=bV-bW
if uint32(bU)<=uint32(bX){goto G
}
bY=bX
H:J=b-16
if uint32(bW)<=uint32(J){goto I
}
a4=0
J:if uint32(aH)<uint32(aH+a4){goto K
}
L:if bT<l4-16{goto M
}
d9=l3
ea=bP
eb=bO
N: *_i32(a,uint32(l2)+4)=eb
*_i32(a,uint32(l2))=ea
m.G0=c+16
return b-d9
C:aF=a1
goto D
E:a2=6
goto F
G:bY=bU
goto H
I:a4=bY
goto J
K:bZ= *_i32(a,uint32(l0)+36)
ed=base.I64_extend_i32_u(56-bZ)
bM= *_i64(a,uint32(l0)+80)
aI=aH
b0=a4
O:a5=aI+i
switch a2-5{case 0:goto P
case 1:goto Q
default:}
eh= *_i32(a,uint32(a5))
a6=int32(uint32(eh*-1640531535^base.I32_wrap_i64(bM))>>(uint(24-bZ)%32))
l: *_i32(a,uint32(l0+44+aI&7<<2))=a6
b1=1
b2=b0-b1
if b2!=0{aI=aI+b1
b0=b2
goto O
}
goto L
Q:fw= *_i64(a,uint32(a5))
a6=base.I32_wrap_i64(int64(uint64(fw*-3523014627193847808^bM)>>(uint(ed)%64)))
goto l
P:fv= *_i64(a,uint32(a5))
a6=base.I32_wrap_i64(int64(uint64(fv*-3523014627271114752^bM)>>(uint(ed)%64)))
goto l
M:if uint32(a1)<uint32(bQ){goto R
}
w=4
S:b3=1
ak=b-32
b4=aG-I+e
b5=aG-b4
f=l3
d=l3+bT
al=bP
a7=bO
T:b6=1
b7=d+b6
b8=al+i
a8=d-b8
p=a8+b6
if 4294967292<uint32(p-e){y=0
goto m
}
ei=base.B2i32(uint32(p)<uint32(e))
if uint32(p)<uint32(e){goto U
}
aJ=i+p
V:ej= *_i32(a,uint32(aJ))
ek= *_i32(a,uint32(b7))
if ej!=ek{y=0
goto m
}
r=d+5
am=aJ+4
if uint32(p)<uint32(e){goto W
}
a9=b
X:b9=r+(a9-am)
if uint32(b9)<uint32(b){goto Y
}
aK=b
Z:ca=aK-3
if uint32(r)<uint32(ca){goto aa
}
an=am
L=r
ab:if uint32(aK-1)<=uint32(L){ba=an
N=L
goto n
}
el=int32(*_u16(a,uint32(an)))
em=int32(*_u16(a,uint32(L)))
if el!=em{ba=an
N=L
goto n
}
ci=2
ba=an+ci
N=L+ci
n:if uint32(N)<uint32(aK){goto ac
}
cj=N
ad:x=cj-r
o:if a9==x+am{goto ae
}
cw=x
af:y=cw+4
m: *_i32(a,uint32(c)+12)=999999999
cx=aF-4
switch cx{case 0:goto ag
case 1:goto ah
default:}
switch w-4{case 0:goto ai
case 1:goto aj
default:}
eB=Fn14882(m,l0,d,b,c+12)
a=m.M
h=eB
a:eC=base.B2i32(uint32(y)<uint32(h))
if uint32(y)<uint32(h){goto ak
}
aM=y
al:if 4<=uint32(aM){goto am
}
du=d-f
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(du))
aB=f
aC=d+int32(uint32(du)>>8)+1
aD=al
aE=a7
d:if uint32(aC)<uint32(J){f=aB
d=aC
al=aD
a7=aE
goto T
}
d9=aB
ea=aD
eb=aE
goto N
R:w=bQ
goto S
U:aJ=aG+(p-b4)
goto V
W:a9=I
goto X
an:x=int32(uint32(base.I32_ctz(cb^cc))>>3)
goto o
Y:aK=b9
goto Z
aa:cb= *_i32(a,uint32(am))
cc= *_i32(a,uint32(r))
if cb!=cc{goto an
}
K=0
ao:cd=K+(d+9)
if uint32(ca)<=uint32(cd){goto ap
}
ce=K+4
cf= *_i32(a,uint32(K+(aJ+8)))
cg= *_i32(a,uint32(cd))
if cf==cg{K=ce
goto ao
}
x=int32(uint32(base.I32_ctz(cg^cf))>>3)+ce
goto o
ap:ch=4
an=am+K+ch
L=r+K+ch
goto ab
ac:en=int32(*_u8(a,uint32(ba)))
eo=int32(*_u8(a,uint32(N)))
cj=N+base.B2i32(en==eo)
goto ad
ae:aL=r+x
ck=b-3
if uint32(ck)<=uint32(aL){goto aq
}
cl= *_i32(a,uint32(g))
cm= *_i32(a,uint32(aL))
if cl!=cm{goto ar
}
cn=4
co=r+x
O=0
as:cp=co+cn+O
if uint32(ck)<=uint32(cp){goto at
}
cq=O+4
cr= *_i32(a,uint32(O+(g+cn)))
cs= *_i32(a,uint32(cp))
if cr==cs{O=cq
goto as
}
bc=int32(uint32(base.I32_ctz(cr^cs))>>3)+cq
p:cw=bc+x
goto af
ar:bc=int32(uint32(base.I32_ctz(cl^cm))>>3)
goto p
e:if uint32(Q)<uint32(b){goto au
}
cv=Q
av:bc=cv-aL
goto p
q:if uint32(b-1)<=uint32(P){bb=ao
Q=P
goto e
}
ep=int32(*_u16(a,uint32(ao)))
eq=int32(*_u16(a,uint32(P)))
if ep!=eq{bb=ao
Q=P
goto e
}
cu=2
bb=ao+cu
Q=P+cu
goto e
aq:ao=g
P=aL
goto q
at:ct=4
ao=g+O+ct
P=co+O+ct
goto q
au:er=int32(*_u8(a,uint32(bb)))
es=int32(*_u8(a,uint32(Q)))
cv=Q+base.B2i32(er==es)
goto av
f: *_i32(a,uint32(G))=D
*_u16(a,uint32(G)+4)=uint16(E)
dv=bs-3
if 65536<=uint32(dv){goto aw
}
ax: *_u16(a,uint32(G)+6)=uint16(dv)
dw=G+8
*_i32(a,uint32(l1)+4)=dw
aU=bs+u
ff= *_i32(a,uint32(l0)+220)
if ff!=0{goto ay
}
az:if uint32(J)<uint32(aU){goto aA
}
bC=aU
bD=br
bE=dw
bF=bt
l=bC
aX=bD
dF=bE
aw=bF
aB:ax=l-(aw+i)
if 4294967292<uint32(ax-e){goto r
}
fh=base.B2i32(uint32(ax)<uint32(e))
if uint32(ax)<uint32(e){goto aC
}
dG=i
aD:bG=dG+ax
fi= *_i32(a,uint32(bG))
fj= *_i32(a,uint32(l))
if fi!=fj{goto r
}
dH=4
v=l+dH
ay=bG+dH
if uint32(ax)<uint32(e){goto aE
}
bH=b
aF:dI=v+(bH-ay)
if uint32(dI)<uint32(b){goto aG
}
aY=b
aH:dJ=aY-3
if uint32(v)<uint32(dJ){goto aI
}
az=ay
ae=v
aJ:if uint32(aY-1)<=uint32(ae){bI=az
af=ae
goto s
}
fk=int32(*_u16(a,uint32(az)))
fl=int32(*_u16(a,uint32(ae)))
if fk!=fl{bI=az
af=ae
goto s
}
dR=2
bI=az+dR
af=ae+dR
s:if uint32(af)<uint32(aY){goto aK
}
dS=af
aL:H=dS-v
t:if bH==H+ay{goto aM
}
bL=H
aN:if uint32(l)<=uint32(ak){goto aO
}
aj=dF
aP:d6=1
*_i32(a,uint32(aj))=d6
ft=0
*_u16(a,uint32(aj)+4)=uint16(ft)
d7=bL+d6
if 65536<=uint32(d7){goto aQ
}
aR: *_u16(a,uint32(aj)+6)=uint16(d7)
d8=aj+8
*_i32(a,uint32(l1)+4)=d8
a0=l+bL+4
if uint32(a0)<=uint32(J){bC=a0
bD=aw
bE=d8
bF=aX
l=bC
aX=bD
dF=bE
aw=bF
goto aB
}
aB=a0
aC=a0
aD=aw
aE=aX
goto d
u:fc= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fc+E
fd= *_i32(a,uint32(l1)+4)
G=fd
goto f
ah:switch w-4{case 0:goto aS
case 1:goto aT
default:}
ey=Fn14879(m,l0,d,b,c+12)
a=m.M
h=ey
goto a
ag:switch w-4{case 0:goto aU
case 1:goto aV
default:}
ev=Fn14876(m,l0,d,b,c+12)
a=m.M
h=ev
goto a
aV:eu=Fn14875(m,l0,d,b,c+12)
a=m.M
h=eu
goto a
aU:et=Fn14874(m,l0,d,b,c+12)
a=m.M
h=et
goto a
aT:ex=Fn14878(m,l0,d,b,c+12)
a=m.M
h=ex
goto a
aS:ew=Fn14877(m,l0,d,b,c+12)
a=m.M
h=ew
goto a
aj:eA=Fn14881(m,l0,d,b,c+12)
a=m.M
h=eA
goto a
ai:ez=Fn14880(m,l0,d,b,c+12)
a=m.M
h=ez
goto a
ak:aM=h
goto al
am:if uint32(y)<uint32(h){goto aW
}
bd=b7
aX:eD= *_i32(a,uint32(c)+12)
if uint32(y)<uint32(h){goto aY
}
be=1
aZ:if uint32(J)<=uint32(d){C=aM
q=bd
D=be
goto g
}
s=0
R=aM
ap=bd
S=be
a0:bf=s+d
cy=1
j=bf+cy
if 4294967292<uint32(s+(d+(0-e)-b8)+cy){A=R
Z=ap
B=S
goto c
}
eE=base.B2i32(uint32(s+p)<uint32(e))
if uint32(s+p)<uint32(e){goto a1
}
cz=a8+(i+b3)
a2:bg=cz+s
eF= *_i32(a,uint32(bg))
eG= *_i32(a,uint32(j))
if eF!=eG{A=R
Z=ap
B=S
goto c
}
t=bf+5
aq=bg+4
if uint32(s+p)<uint32(e){goto a3
}
bh=b
a4:cA=t+(bh-aq)
if uint32(cA)<uint32(b){goto a5
}
aN=b
a6:cB=aN-3
if uint32(t)<uint32(cB){goto a7
}
ar=aq
U=t
a8:if uint32(aN-1)<=uint32(U){bi=ar
V=U
goto v
}
eH=int32(*_u16(a,uint32(ar)))
eI=int32(*_u16(a,uint32(U)))
if eH!=eI{bi=ar
V=U
goto v
}
cJ=2
bi=ar+cJ
V=U+cJ
v:if uint32(V)<uint32(aN){goto a9
}
cK=V
ba:z=cK-t
w:if bh==z+aq{goto bb
}
bl=z
bc:if 4294967291<uint32(bl){A=R
Z=ap
B=S
goto c
}
cX=3
cY=bl+4
if cY*cX<=base.I32_clz(S)+R*cX-30{A=R
Z=ap
B=S
goto c
}
A=cY
Z=j
B=1
c: *_i32(a,uint32(c)+8)=999999999
switch cx{case 0:goto bd
case 1:goto be
default:}
switch w-4{case 0:goto bf
case 1:goto bg
default:}
eX=Fn14882(m,l0,j,b,c+8)
a=m.M
k=eX
b:if uint32(k)<4{C=A
q=Z
D=B
goto g
}
bm= *_i32(a,uint32(c)+8)
cZ=2
if base.I32_clz(bm)+k<<(uint(cZ)%32)-31<=base.I32_clz(B)+A<<(uint(cZ)%32)-27{C=A
q=Z
D=B
goto g
}
bn=s+1
if b-16-d!=bn{s=bn
R=k
ap=j
S=bm
goto a0
}
C=k
q=bn+d
D=bm
g:if uint32(D)<4{goto bh
}
if uint32(q)<=uint32(f){aR=C
aS=q
goto h
}
c0=q-(D+i)
aP=c0+3
eY=base.B2i32(uint32(aP)<uint32(e))
if uint32(aP)<uint32(e){goto bi
}
bo=i
bj:if uint32(aP)<uint32(e){goto bk
}
bp=g
bl:if uint32(bo+aP)<=uint32(bp){aR=C
aS=q
goto h
}
at=q-1
aQ=c0+bo+2
bq=C
bm:eZ=int32(*_u8(a,uint32(at)))
e0=int32(*_u8(a,uint32(aQ)))
if eZ!=e0{goto bn
}
c1=1
c2=at-c1
c3=bq+c1
if uint32(f)<uint32(at){goto bo
}
bp:aR=c3
aS=c2+1
h:br=D-3
bs=aR
u=aS
bt=al
bq:E=u-f
F= *_i32(a,uint32(l1)+12)
if uint32(u)<=uint32(ak){goto br
}
if uint32(f)<=uint32(ak){goto bs
}
ac=f
bu=F
bt:if uint32(u)<=uint32(ac){goto i
}
de=(u-ac)&7
if de==0{goto bu
}
bv=bu
bw=ac
df=de
bv:e1=int32(*_u8(a,uint32(bw)))
*_u8(a,uint32(bv))=uint8(e1)
bx=1
dg=bv+bx
dh=bw+bx
di=df-bx
if di!=0{bv=dg
bw=dh
df=di
goto bv
}
dj=dg
dk=dh
bw:if 4294967288<uint32(ac-u){goto i
}
n=dj
o=dk
bx:e2=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(n))=uint8(e2)
dl=1
e3=int32(*_u8(a,uint32(o+dl)))
*_u8(a,uint32(n+dl))=uint8(e3)
dm=2
e4=int32(*_u8(a,uint32(o+dm)))
*_u8(a,uint32(n+dm))=uint8(e4)
dn=3
e5=int32(*_u8(a,uint32(o+dn)))
*_u8(a,uint32(n+dn))=uint8(e5)
do=4
e6=int32(*_u8(a,uint32(o+do)))
*_u8(a,uint32(n+do))=uint8(e6)
dp=5
e7=int32(*_u8(a,uint32(o+dp)))
*_u8(a,uint32(n+dp))=uint8(e7)
dq=6
e8=int32(*_u8(a,uint32(o+dq)))
*_u8(a,uint32(n+dq))=uint8(e8)
dr=7
e9=int32(*_u8(a,uint32(o+dr)))
*_u8(a,uint32(n+dr))=uint8(e9)
ds=8
dt=o+ds
if dt!=u{n=n+ds
o=dt
goto bx
}
i:fa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fa+E
by= *_i32(a,uint32(l1)+4)
if uint32(E)<65536{G=by
goto f
}
*_i32(a,uint32(l1)+36)=1
fb= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(by-fb)>>3
G=by
goto f
aW:bd=d
goto aX
aY:be=eD
goto aZ
a1:cz=a8+(I-e+b3)
goto a2
a3:bh=I
goto a4
by:z=int32(uint32(base.I32_ctz(cC^cD))>>3)
goto w
a5:aN=cA
goto a6
a7:cC= *_i32(a,uint32(aq))
cD= *_i32(a,uint32(t))
if cC!=cD{goto by
}
T=0
bz:cE=T+(bf+9)
if uint32(cB)<=uint32(cE){goto bA
}
cF=T+4
cG= *_i32(a,uint32(T+(bg+8)))
cH= *_i32(a,uint32(cE))
if cG==cH{T=cF
goto bz
}
z=int32(uint32(base.I32_ctz(cH^cG))>>3)+cF
goto w
bA:cI=4
ar=aq+T+cI
U=t+T+cI
goto a8
a9:eJ=int32(*_u8(a,uint32(bi)))
eK=int32(*_u8(a,uint32(V)))
cK=V+base.B2i32(eJ==eK)
goto ba
bb:aO=t+z
cL=b-3
if uint32(cL)<=uint32(aO){goto bB
}
cM= *_i32(a,uint32(g))
cN= *_i32(a,uint32(aO))
if cM!=cN{goto bC
}
cO=4
cP=t+z
W=0
bD:cQ=cP+cO+W
if uint32(cL)<=uint32(cQ){goto bE
}
cR=W+4
cS= *_i32(a,uint32(W+(g+cO)))
cT= *_i32(a,uint32(cQ))
if cS==cT{W=cR
goto bD
}
bk=int32(uint32(base.I32_ctz(cS^cT))>>3)+cR
x:bl=bk+z
goto bc
bC:bk=int32(uint32(base.I32_ctz(cM^cN))>>3)
goto x
j:if uint32(Y)<uint32(b){goto bF
}
cW=Y
bG:bk=cW-aO
goto x
y:if uint32(b-1)<=uint32(X){bj=as
Y=X
goto j
}
eL=int32(*_u16(a,uint32(as)))
eM=int32(*_u16(a,uint32(X)))
if eL!=eM{bj=as
Y=X
goto j
}
cV=2
bj=as+cV
Y=X+cV
goto j
bB:as=g
X=aO
goto y
bE:cU=4
as=g+W+cU
X=cP+W+cU
goto y
bF:eN=int32(*_u8(a,uint32(bj)))
eO=int32(*_u8(a,uint32(Y)))
cW=Y+base.B2i32(eN==eO)
goto bG
be:switch w-4{case 0:goto bH
case 1:goto bI
default:}
eU=Fn14879(m,l0,j,b,c+8)
a=m.M
k=eU
goto b
bd:switch w-4{case 0:goto bJ
case 1:goto bK
default:}
eR=Fn14876(m,l0,j,b,c+8)
a=m.M
k=eR
goto b
bK:eQ=Fn14875(m,l0,j,b,c+8)
a=m.M
k=eQ
goto b
bJ:eP=Fn14874(m,l0,j,b,c+8)
a=m.M
k=eP
goto b
bI:eT=Fn14878(m,l0,j,b,c+8)
a=m.M
k=eT
goto b
bH:eS=Fn14877(m,l0,j,b,c+8)
a=m.M
k=eS
goto b
bg:eW=Fn14881(m,l0,j,b,c+8)
a=m.M
k=eW
goto b
bf:eV=Fn14880(m,l0,j,b,c+8)
a=m.M
k=eV
goto b
bh:br=al
bs=C
u=q
bt=a7
goto bq
bi:bo=b5
goto bj
bk:bp=bS
goto bl
bn:aR=bq
aS=at+1
goto h
bo:if uint32(bp)<uint32(aQ){at=c2
aQ=aQ-1
bq=c3
goto bm
}
goto bp
br:fx= *_i64(a,uint32(f))
fy= *_i64(a,uint32(f)+8)
*_i64(a,uint32(F)+8)=fy
*_i64(a,uint32(F))=fx
if uint32(E)<17{goto u
}
fz= *_i64(a,uint32(f)+16)
aT= *_i32(a,uint32(l1)+12)
fA= *_i64(a,uint32(f)+24)
*_i64(a,uint32(aT)+24)=fA
*_i64(a,uint32(aT)+16)=fz
if uint32(E)<33{goto u
}
au=f+48
aa=aT+32
bL:c4=16
c5=au-c4
fB= *_i64(a,uint32(c5))
fC= *_i64(a,uint32(c5)+8)
*_i64(a,uint32(aa)+8)=fC
*_i64(a,uint32(aa))=fB
fD= *_i64(a,uint32(au))
fE= *_i64(a,uint32(au)+8)
*_i64(a,uint32(aa+24))=fE
*_i64(a,uint32(aa+c4))=fD
c6=32
c7=aa+c6
if uint32(c7)<uint32(aT+E){au=au+c6
aa=c7
goto bL
}
goto i
bs:fF= *_i64(a,uint32(f))
fG= *_i64(a,uint32(f)+8)
*_i64(a,uint32(F)+8)=fG
*_i64(a,uint32(F))=fF
c8=ak-f
c9=F+c8
if 17<=uint32(c8){goto bM
}
bN:ac=ak
bu=c9
goto bt
bM:av=f+32
ab=F+16
bO:da=16
db=av-da
fH= *_i64(a,uint32(db))
fI= *_i64(a,uint32(db)+8)
*_i64(a,uint32(ab)+8)=fI
*_i64(a,uint32(ab))=fH
fJ= *_i64(a,uint32(av))
fK= *_i64(a,uint32(av)+8)
*_i64(a,uint32(ab+24))=fK
*_i64(a,uint32(ab+da))=fJ
dc=32
dd=ab+dc
if uint32(dd)<uint32(c9){av=av+dc
ab=dd
goto bO
}
goto bN
bu:dj=bu
dk=ac
goto bw
aw: *_i32(a,uint32(l1)+36)=2
fe= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(G-fe)>>3
goto ax
ay:aV= *_i32(a,uint32(l0)+28)
dx=8
dy=aV+i
dz=bV-dy
if uint32(dx)<=uint32(dz){goto bP
}
dA=dz
bQ:if uint32(dy)<=uint32(J){goto bR
}
bz=0
bS:if uint32(aV)<uint32(aV+bz){goto bT
}
bU: *_i32(a,uint32(l0)+220)=0
goto az
bP:dA=dx
goto bQ
bR:bz=dA
goto bS
bT:dB= *_i32(a,uint32(l0)+36)
ee=base.I64_extend_i32_u(56-dB)
bN= *_i64(a,uint32(l0)+80)
aW=aV
dC=bz
bV:bA=aW+i
switch a2-5{case 0:goto bW
case 1:goto bX
default:}
fg= *_i32(a,uint32(bA))
bB=int32(uint32(fg*-1640531535^base.I32_wrap_i64(bN))>>(uint(24-dB)%32))
z: *_i32(a,uint32(l0+44+aW&7<<2))=bB
dD=1
dE=dC-dD
if dE!=0{aW=aW+dD
dC=dE
goto bV
}
goto bU
bX:fM= *_i64(a,uint32(bA))
bB=base.I32_wrap_i64(int64(uint64(fM*-3523014627193847808^bN)>>(uint(ee)%64)))
goto z
bW:fL= *_i64(a,uint32(bA))
bB=base.I32_wrap_i64(int64(uint64(fL*-3523014627271114752^bN)>>(uint(ee)%64)))
goto z
aA:aB=aU
aC=aU
aD=br
aE=bt
goto d
bY:aB=l
aC=l
aD=aX
aE=aw
goto d
r:goto bY
aC:dG=b5
goto aD
aE:bH=I
goto aF
bZ:H=int32(uint32(base.I32_ctz(dK^dL))>>3)
goto t
aG:aY=dI
goto aH
aI:dK= *_i32(a,uint32(ay))
dL= *_i32(a,uint32(v))
if dK!=dL{goto bZ
}
ec=8
ad=0
b0:dM=ad+(l+ec)
if uint32(dJ)<=uint32(dM){goto b1
}
dN=ad+4
dO= *_i32(a,uint32(ad+(bG+ec)))
dP= *_i32(a,uint32(dM))
if dO==dP{ad=dN
goto b0
}
H=int32(uint32(base.I32_ctz(dP^dO))>>3)+dN
goto t
b1:dQ=4
az=ay+ad+dQ
ae=v+ad+dQ
goto aJ
aK:fm=int32(*_u8(a,uint32(bI)))
fn=int32(*_u8(a,uint32(af)))
dS=af+base.B2i32(fm==fn)
goto aL
aM:aZ=v+H
dT=b-3
if uint32(dT)<=uint32(aZ){goto b2
}
dU= *_i32(a,uint32(g))
dV= *_i32(a,uint32(aZ))
if dU!=dV{goto b3
}
dW=4
dX=v+H
ag=0
b4:dY=dX+dW+ag
if uint32(dT)<=uint32(dY){goto b5
}
dZ=ag+4
d0= *_i32(a,uint32(ag+(g+dW)))
d1= *_i32(a,uint32(dY))
if d0==d1{ag=dZ
goto b4
}
bK=int32(uint32(base.I32_ctz(d0^d1))>>3)+dZ
A:bL=bK+H
goto aN
b3:bK=int32(uint32(base.I32_ctz(dU^dV))>>3)
goto A
k:if uint32(ai)<uint32(b){goto b6
}
d4=ai
b7:bK=d4-aZ
goto A
B:if uint32(b-1)<=uint32(ah){bJ=aA
ai=ah
goto k
}
fo=int32(*_u16(a,uint32(aA)))
fp=int32(*_u16(a,uint32(ah)))
if fo!=fp{bJ=aA
ai=ah
goto k
}
d3=2
bJ=aA+d3
ai=ah+d3
goto k
b2:aA=g
ah=aZ
goto B
b5:d2=4
aA=g+ag+d2
ah=dX+ag+d2
goto B
b6:fq=int32(*_u8(a,uint32(bJ)))
fr=int32(*_u8(a,uint32(ai)))
d4=ai+base.B2i32(fq==fr)
goto b7
aO:fN= *_i64(a,uint32(l))
d5= *_i32(a,uint32(l1)+12)
fO= *_i64(a,uint32(l)+8)
*_i64(a,uint32(d5)+8)=fO
*_i64(a,uint32(d5))=fN
fs= *_i32(a,uint32(l1)+4)
aj=fs
goto aP
aQ: *_i32(a,uint32(l1)+36)=2
fu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aj-fu)>>3
goto aR
}
func Fn14898(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ef,c,bO,bP,bQ,a1,bR,aF,a2,i,e,g,a3,aG,eg,bS int32
var I,bT,aH,bU,b,bV,bW,bX,bY,J,a4,bZ,aI,b0,a5,eh int32
var a6,b1,b2,w,b3,ak,b4,b5,f,d,al,a7,b6,b7,b8,a8 int32
var p,ei,aJ,ej,ek,r,am,a9,b9,aK,ca,cb,cc,K,cd,ce int32
var cf,cg,ch,an,L,el,em,ci,ba,N,en,eo,cj,x,aL,ck int32
var cl,cm,cn,co,O,cp,cq,cr,cs,ct,ao,P,ep,eq,cu,bb int32
var Q,er,es,cv,bc,cw,y,cx,et,eu,ev,ew,ex,ey,ez,eA int32
var eB,h,eC,aM,bd,eD,be,s,R,ap,S,bf,cy,j,eE,cz int32
var bg,eF,eG,t,aq,bh,cA,aN,cB,cC,cD,T,cE,cF,cG,cH int32
var cI,ar,U,eH,eI,cJ,bi,V,eJ,eK,cK,z,aO,cL,cM,cN int32
var cO,cP,W,cQ,cR,cS,cT,cU,as,X,eL,eM,cV,bj,Y,eN int32
var eO,cW,bk,bl,cX,cY,A,Z,B,eP,eQ,eR,eS,eT,eU,eV int32
var eW,eX,k,bm,cZ,bn,C,q,D,c0,aP,eY,bo,bp,at,aQ int32
var bq,eZ,e0,c1,c2,c3,aR,aS,br,bs,u,bt,E,F,aT,au int32
var aa,c4,c5,c6,c7,c8,c9,av,ab,da,db,dc,dd,ac,bu,de int32
var bv,bw,df,e1,bx,dg,dh,di,dj,dk,n,o,e2,dl,e3,dm int32
var e4,dn,e5,do,e6,dp,e7,dq,e8,dr,e9,ds,dt,fa,by,fb int32
var du,fc,fd,G,dv,fe,dw,aU,ff,aV,dx,dy,dz,dA,bz,dB int32
var aW,dC,bA,fg,bB,dD,dE,l,bC,aX,bD,dF,bE,aw,bF,ax int32
var fh,dG,bG,fi,fj,dH,v,ay,bH,dI,aY,dJ,dK,dL,ad,dM int32
var dN,dO,dP,dQ,az,ae,fk,fl,dR,bI,af,fm,fn,dS,H,aZ int32
var dT,dU,dV,dW,dX,ag,dY,dZ,d0,d1,d2,aA,ah,fo,fp,d3 int32
var bJ,ai,fq,fr,d4,bK,bL,d5,fs,aj,d6,ft,d7,fu,d8,a0 int32
var aB,aC,aD,aE,d9,ea,eb,ec int32
var ed,bM,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI int64
var fJ,fK,ee,bN,fL,fM,fN,fO int64
_,_,_,_,_=ei,eC,eE,eY,fh
ef=m.G0
c=ef-16
m.G0=c
bO= *_i32(a,uint32(l2)+4)
bP= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
bQ= *_i32(a,uint32(l0)+196)
a1=4
bR= *_i32(a,uint32(l0)+200)
if uint32(bR)<=uint32(a1){goto C
}
aF=bR
D:if 6<=uint32(aF){goto E
}
a2=aF
F:i= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+12)
g=i+e
a3= *_i32(a,uint32(l0)+180)
aG= *_i32(a,uint32(a3)+4)
eg= *_i32(a,uint32(a3)+12)
bS=aG+eg
I= *_i32(a,uint32(a3))
bT=base.B2i32(l3-g==bS-I)
aH= *_i32(a,uint32(l0)+28)
bU=8
b=l3+l4
bV=b-15
bW=aH+i
bX=bV-bW
if uint32(bU)<=uint32(bX){goto G
}
bY=bX
H:J=b-16
if uint32(bW)<=uint32(J){goto I
}
a4=0
J:if uint32(aH)<uint32(aH+a4){goto K
}
L:if bT<l4-16{goto M
}
d9=l3
ea=bP
eb=bO
N: *_i32(a,uint32(l2)+4)=eb
*_i32(a,uint32(l2))=ea
m.G0=c+16
return b-d9
C:aF=a1
goto D
E:a2=6
goto F
G:bY=bU
goto H
I:a4=bY
goto J
K:bZ= *_i32(a,uint32(l0)+36)
ed=base.I64_extend_i32_u(56-bZ)
bM= *_i64(a,uint32(l0)+80)
aI=aH
b0=a4
O:a5=aI+i
switch a2-5{case 0:goto P
case 1:goto Q
default:}
eh= *_i32(a,uint32(a5))
a6=int32(uint32(eh*-1640531535^base.I32_wrap_i64(bM))>>(uint(24-bZ)%32))
l: *_i32(a,uint32(l0+44+aI&7<<2))=a6
b1=1
b2=b0-b1
if b2!=0{aI=aI+b1
b0=b2
goto O
}
goto L
Q:fw= *_i64(a,uint32(a5))
a6=base.I32_wrap_i64(int64(uint64(fw*-3523014627193847808^bM)>>(uint(ed)%64)))
goto l
P:fv= *_i64(a,uint32(a5))
a6=base.I32_wrap_i64(int64(uint64(fv*-3523014627271114752^bM)>>(uint(ed)%64)))
goto l
M:if uint32(a1)<uint32(bQ){goto R
}
w=4
S:b3=1
ak=b-32
b4=aG-I+e
b5=aG-b4
f=l3
d=l3+bT
al=bP
a7=bO
T:b6=1
b7=d+b6
b8=al+i
a8=d-b8
p=a8+b6
if 4294967292<uint32(p-e){y=0
goto m
}
ei=base.B2i32(uint32(p)<uint32(e))
if uint32(p)<uint32(e){goto U
}
aJ=i+p
V:ej= *_i32(a,uint32(aJ))
ek= *_i32(a,uint32(b7))
if ej!=ek{y=0
goto m
}
r=d+5
am=aJ+4
if uint32(p)<uint32(e){goto W
}
a9=b
X:b9=r+(a9-am)
if uint32(b9)<uint32(b){goto Y
}
aK=b
Z:ca=aK-3
if uint32(r)<uint32(ca){goto aa
}
an=am
L=r
ab:if uint32(aK-1)<=uint32(L){ba=an
N=L
goto n
}
el=int32(*_u16(a,uint32(an)))
em=int32(*_u16(a,uint32(L)))
if el!=em{ba=an
N=L
goto n
}
ci=2
ba=an+ci
N=L+ci
n:if uint32(N)<uint32(aK){goto ac
}
cj=N
ad:x=cj-r
o:if a9==x+am{goto ae
}
cw=x
af:y=cw+4
m: *_i32(a,uint32(c)+12)=999999999
cx=aF-4
switch cx{case 0:goto ag
case 1:goto ah
default:}
switch w-4{case 0:goto ai
case 1:goto aj
default:}
eB=Fn14892(m,l0,d,b,c+12)
a=m.M
h=eB
a:eC=base.B2i32(uint32(y)<uint32(h))
if uint32(y)<uint32(h){goto ak
}
aM=y
al:if 4<=uint32(aM){goto am
}
du=d-f
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(du))
aB=f
aC=d+int32(uint32(du)>>8)+1
aD=al
aE=a7
d:if uint32(aC)<uint32(J){f=aB
d=aC
al=aD
a7=aE
goto T
}
d9=aB
ea=aD
eb=aE
goto N
R:w=bQ
goto S
U:aJ=aG+(p-b4)
goto V
W:a9=I
goto X
an:x=int32(uint32(base.I32_ctz(cb^cc))>>3)
goto o
Y:aK=b9
goto Z
aa:cb= *_i32(a,uint32(am))
cc= *_i32(a,uint32(r))
if cb!=cc{goto an
}
K=0
ao:cd=K+(d+9)
if uint32(ca)<=uint32(cd){goto ap
}
ce=K+4
cf= *_i32(a,uint32(K+(aJ+8)))
cg= *_i32(a,uint32(cd))
if cf==cg{K=ce
goto ao
}
x=int32(uint32(base.I32_ctz(cg^cf))>>3)+ce
goto o
ap:ch=4
an=am+K+ch
L=r+K+ch
goto ab
ac:en=int32(*_u8(a,uint32(ba)))
eo=int32(*_u8(a,uint32(N)))
cj=N+base.B2i32(en==eo)
goto ad
ae:aL=r+x
ck=b-3
if uint32(ck)<=uint32(aL){goto aq
}
cl= *_i32(a,uint32(g))
cm= *_i32(a,uint32(aL))
if cl!=cm{goto ar
}
cn=4
co=r+x
O=0
as:cp=co+cn+O
if uint32(ck)<=uint32(cp){goto at
}
cq=O+4
cr= *_i32(a,uint32(O+(g+cn)))
cs= *_i32(a,uint32(cp))
if cr==cs{O=cq
goto as
}
bc=int32(uint32(base.I32_ctz(cr^cs))>>3)+cq
p:cw=bc+x
goto af
ar:bc=int32(uint32(base.I32_ctz(cl^cm))>>3)
goto p
e:if uint32(Q)<uint32(b){goto au
}
cv=Q
av:bc=cv-aL
goto p
q:if uint32(b-1)<=uint32(P){bb=ao
Q=P
goto e
}
ep=int32(*_u16(a,uint32(ao)))
eq=int32(*_u16(a,uint32(P)))
if ep!=eq{bb=ao
Q=P
goto e
}
cu=2
bb=ao+cu
Q=P+cu
goto e
aq:ao=g
P=aL
goto q
at:ct=4
ao=g+O+ct
P=co+O+ct
goto q
au:er=int32(*_u8(a,uint32(bb)))
es=int32(*_u8(a,uint32(Q)))
cv=Q+base.B2i32(er==es)
goto av
f: *_i32(a,uint32(G))=D
*_u16(a,uint32(G)+4)=uint16(E)
dv=bs-3
if 65536<=uint32(dv){goto aw
}
ax: *_u16(a,uint32(G)+6)=uint16(dv)
dw=G+8
*_i32(a,uint32(l1)+4)=dw
aU=bs+u
ff= *_i32(a,uint32(l0)+220)
if ff!=0{goto ay
}
az:if uint32(J)<uint32(aU){goto aA
}
bC=aU
bD=br
bE=dw
bF=bt
l=bC
aX=bD
dF=bE
aw=bF
aB:ax=l-(aw+i)
if 4294967292<uint32(ax-e){goto r
}
fh=base.B2i32(uint32(ax)<uint32(e))
if uint32(ax)<uint32(e){goto aC
}
dG=i
aD:bG=dG+ax
fi= *_i32(a,uint32(bG))
fj= *_i32(a,uint32(l))
if fi!=fj{goto r
}
dH=4
v=l+dH
ay=bG+dH
if uint32(ax)<uint32(e){goto aE
}
bH=b
aF:dI=v+(bH-ay)
if uint32(dI)<uint32(b){goto aG
}
aY=b
aH:dJ=aY-3
if uint32(v)<uint32(dJ){goto aI
}
az=ay
ae=v
aJ:if uint32(aY-1)<=uint32(ae){bI=az
af=ae
goto s
}
fk=int32(*_u16(a,uint32(az)))
fl=int32(*_u16(a,uint32(ae)))
if fk!=fl{bI=az
af=ae
goto s
}
dR=2
bI=az+dR
af=ae+dR
s:if uint32(af)<uint32(aY){goto aK
}
dS=af
aL:H=dS-v
t:if bH==H+ay{goto aM
}
bL=H
aN:if uint32(l)<=uint32(ak){goto aO
}
aj=dF
aP:d6=1
*_i32(a,uint32(aj))=d6
ft=0
*_u16(a,uint32(aj)+4)=uint16(ft)
d7=bL+d6
if 65536<=uint32(d7){goto aQ
}
aR: *_u16(a,uint32(aj)+6)=uint16(d7)
d8=aj+8
*_i32(a,uint32(l1)+4)=d8
a0=l+bL+4
if uint32(a0)<=uint32(J){bC=a0
bD=aw
bE=d8
bF=aX
l=bC
aX=bD
dF=bE
aw=bF
goto aB
}
aB=a0
aC=a0
aD=aw
aE=aX
goto d
u:fc= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fc+E
fd= *_i32(a,uint32(l1)+4)
G=fd
goto f
ah:switch w-4{case 0:goto aS
case 1:goto aT
default:}
ey=Fn14889(m,l0,d,b,c+12)
a=m.M
h=ey
goto a
ag:switch w-4{case 0:goto aU
case 1:goto aV
default:}
ev=Fn14886(m,l0,d,b,c+12)
a=m.M
h=ev
goto a
aV:eu=Fn14885(m,l0,d,b,c+12)
a=m.M
h=eu
goto a
aU:et=Fn14884(m,l0,d,b,c+12)
a=m.M
h=et
goto a
aT:ex=Fn14888(m,l0,d,b,c+12)
a=m.M
h=ex
goto a
aS:ew=Fn14887(m,l0,d,b,c+12)
a=m.M
h=ew
goto a
aj:eA=Fn14891(m,l0,d,b,c+12)
a=m.M
h=eA
goto a
ai:ez=Fn14890(m,l0,d,b,c+12)
a=m.M
h=ez
goto a
ak:aM=h
goto al
am:if uint32(y)<uint32(h){goto aW
}
bd=b7
aX:eD= *_i32(a,uint32(c)+12)
if uint32(y)<uint32(h){goto aY
}
be=1
aZ:if uint32(J)<=uint32(d){C=aM
q=bd
D=be
goto g
}
s=0
R=aM
ap=bd
S=be
a0:bf=s+d
cy=1
j=bf+cy
if 4294967292<uint32(s+(d+(0-e)-b8)+cy){A=R
Z=ap
B=S
goto c
}
eE=base.B2i32(uint32(s+p)<uint32(e))
if uint32(s+p)<uint32(e){goto a1
}
cz=a8+(i+b3)
a2:bg=cz+s
eF= *_i32(a,uint32(bg))
eG= *_i32(a,uint32(j))
if eF!=eG{A=R
Z=ap
B=S
goto c
}
t=bf+5
aq=bg+4
if uint32(s+p)<uint32(e){goto a3
}
bh=b
a4:cA=t+(bh-aq)
if uint32(cA)<uint32(b){goto a5
}
aN=b
a6:cB=aN-3
if uint32(t)<uint32(cB){goto a7
}
ar=aq
U=t
a8:if uint32(aN-1)<=uint32(U){bi=ar
V=U
goto v
}
eH=int32(*_u16(a,uint32(ar)))
eI=int32(*_u16(a,uint32(U)))
if eH!=eI{bi=ar
V=U
goto v
}
cJ=2
bi=ar+cJ
V=U+cJ
v:if uint32(V)<uint32(aN){goto a9
}
cK=V
ba:z=cK-t
w:if bh==z+aq{goto bb
}
bl=z
bc:if 4294967291<uint32(bl){A=R
Z=ap
B=S
goto c
}
cX=3
cY=bl+4
if cY*cX<=base.I32_clz(S)+R*cX-30{A=R
Z=ap
B=S
goto c
}
A=cY
Z=j
B=1
c: *_i32(a,uint32(c)+8)=999999999
switch cx{case 0:goto bd
case 1:goto be
default:}
switch w-4{case 0:goto bf
case 1:goto bg
default:}
eX=Fn14892(m,l0,j,b,c+8)
a=m.M
k=eX
b:if uint32(k)<4{C=A
q=Z
D=B
goto g
}
bm= *_i32(a,uint32(c)+8)
cZ=2
if base.I32_clz(bm)+k<<(uint(cZ)%32)-31<=base.I32_clz(B)+A<<(uint(cZ)%32)-27{C=A
q=Z
D=B
goto g
}
bn=s+1
if b-16-d!=bn{s=bn
R=k
ap=j
S=bm
goto a0
}
C=k
q=bn+d
D=bm
g:if uint32(D)<4{goto bh
}
if uint32(q)<=uint32(f){aR=C
aS=q
goto h
}
c0=q-(D+i)
aP=c0+3
eY=base.B2i32(uint32(aP)<uint32(e))
if uint32(aP)<uint32(e){goto bi
}
bo=i
bj:if uint32(aP)<uint32(e){goto bk
}
bp=g
bl:if uint32(bo+aP)<=uint32(bp){aR=C
aS=q
goto h
}
at=q-1
aQ=c0+bo+2
bq=C
bm:eZ=int32(*_u8(a,uint32(at)))
e0=int32(*_u8(a,uint32(aQ)))
if eZ!=e0{goto bn
}
c1=1
c2=at-c1
c3=bq+c1
if uint32(f)<uint32(at){goto bo
}
bp:aR=c3
aS=c2+1
h:br=D-3
bs=aR
u=aS
bt=al
bq:E=u-f
F= *_i32(a,uint32(l1)+12)
if uint32(u)<=uint32(ak){goto br
}
if uint32(f)<=uint32(ak){goto bs
}
ac=f
bu=F
bt:if uint32(u)<=uint32(ac){goto i
}
de=(u-ac)&7
if de==0{goto bu
}
bv=bu
bw=ac
df=de
bv:e1=int32(*_u8(a,uint32(bw)))
*_u8(a,uint32(bv))=uint8(e1)
bx=1
dg=bv+bx
dh=bw+bx
di=df-bx
if di!=0{bv=dg
bw=dh
df=di
goto bv
}
dj=dg
dk=dh
bw:if 4294967288<uint32(ac-u){goto i
}
n=dj
o=dk
bx:e2=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(n))=uint8(e2)
dl=1
e3=int32(*_u8(a,uint32(o+dl)))
*_u8(a,uint32(n+dl))=uint8(e3)
dm=2
e4=int32(*_u8(a,uint32(o+dm)))
*_u8(a,uint32(n+dm))=uint8(e4)
dn=3
e5=int32(*_u8(a,uint32(o+dn)))
*_u8(a,uint32(n+dn))=uint8(e5)
do=4
e6=int32(*_u8(a,uint32(o+do)))
*_u8(a,uint32(n+do))=uint8(e6)
dp=5
e7=int32(*_u8(a,uint32(o+dp)))
*_u8(a,uint32(n+dp))=uint8(e7)
dq=6
e8=int32(*_u8(a,uint32(o+dq)))
*_u8(a,uint32(n+dq))=uint8(e8)
dr=7
e9=int32(*_u8(a,uint32(o+dr)))
*_u8(a,uint32(n+dr))=uint8(e9)
ds=8
dt=o+ds
if dt!=u{n=n+ds
o=dt
goto bx
}
i:fa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fa+E
by= *_i32(a,uint32(l1)+4)
if uint32(E)<65536{G=by
goto f
}
*_i32(a,uint32(l1)+36)=1
fb= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(by-fb)>>3
G=by
goto f
aW:bd=d
goto aX
aY:be=eD
goto aZ
a1:cz=a8+(I-e+b3)
goto a2
a3:bh=I
goto a4
by:z=int32(uint32(base.I32_ctz(cC^cD))>>3)
goto w
a5:aN=cA
goto a6
a7:cC= *_i32(a,uint32(aq))
cD= *_i32(a,uint32(t))
if cC!=cD{goto by
}
T=0
bz:cE=T+(bf+9)
if uint32(cB)<=uint32(cE){goto bA
}
cF=T+4
cG= *_i32(a,uint32(T+(bg+8)))
cH= *_i32(a,uint32(cE))
if cG==cH{T=cF
goto bz
}
z=int32(uint32(base.I32_ctz(cH^cG))>>3)+cF
goto w
bA:cI=4
ar=aq+T+cI
U=t+T+cI
goto a8
a9:eJ=int32(*_u8(a,uint32(bi)))
eK=int32(*_u8(a,uint32(V)))
cK=V+base.B2i32(eJ==eK)
goto ba
bb:aO=t+z
cL=b-3
if uint32(cL)<=uint32(aO){goto bB
}
cM= *_i32(a,uint32(g))
cN= *_i32(a,uint32(aO))
if cM!=cN{goto bC
}
cO=4
cP=t+z
W=0
bD:cQ=cP+cO+W
if uint32(cL)<=uint32(cQ){goto bE
}
cR=W+4
cS= *_i32(a,uint32(W+(g+cO)))
cT= *_i32(a,uint32(cQ))
if cS==cT{W=cR
goto bD
}
bk=int32(uint32(base.I32_ctz(cS^cT))>>3)+cR
x:bl=bk+z
goto bc
bC:bk=int32(uint32(base.I32_ctz(cM^cN))>>3)
goto x
j:if uint32(Y)<uint32(b){goto bF
}
cW=Y
bG:bk=cW-aO
goto x
y:if uint32(b-1)<=uint32(X){bj=as
Y=X
goto j
}
eL=int32(*_u16(a,uint32(as)))
eM=int32(*_u16(a,uint32(X)))
if eL!=eM{bj=as
Y=X
goto j
}
cV=2
bj=as+cV
Y=X+cV
goto j
bB:as=g
X=aO
goto y
bE:cU=4
as=g+W+cU
X=cP+W+cU
goto y
bF:eN=int32(*_u8(a,uint32(bj)))
eO=int32(*_u8(a,uint32(Y)))
cW=Y+base.B2i32(eN==eO)
goto bG
be:switch w-4{case 0:goto bH
case 1:goto bI
default:}
eU=Fn14889(m,l0,j,b,c+8)
a=m.M
k=eU
goto b
bd:switch w-4{case 0:goto bJ
case 1:goto bK
default:}
eR=Fn14886(m,l0,j,b,c+8)
a=m.M
k=eR
goto b
bK:eQ=Fn14885(m,l0,j,b,c+8)
a=m.M
k=eQ
goto b
bJ:eP=Fn14884(m,l0,j,b,c+8)
a=m.M
k=eP
goto b
bI:eT=Fn14888(m,l0,j,b,c+8)
a=m.M
k=eT
goto b
bH:eS=Fn14887(m,l0,j,b,c+8)
a=m.M
k=eS
goto b
bg:eW=Fn14891(m,l0,j,b,c+8)
a=m.M
k=eW
goto b
bf:eV=Fn14890(m,l0,j,b,c+8)
a=m.M
k=eV
goto b
bh:br=al
bs=C
u=q
bt=a7
goto bq
bi:bo=b5
goto bj
bk:bp=bS
goto bl
bn:aR=bq
aS=at+1
goto h
bo:if uint32(bp)<uint32(aQ){at=c2
aQ=aQ-1
bq=c3
goto bm
}
goto bp
br:fx= *_i64(a,uint32(f))
fy= *_i64(a,uint32(f)+8)
*_i64(a,uint32(F)+8)=fy
*_i64(a,uint32(F))=fx
if uint32(E)<17{goto u
}
fz= *_i64(a,uint32(f)+16)
aT= *_i32(a,uint32(l1)+12)
fA= *_i64(a,uint32(f)+24)
*_i64(a,uint32(aT)+24)=fA
*_i64(a,uint32(aT)+16)=fz
if uint32(E)<33{goto u
}
au=f+48
aa=aT+32
bL:c4=16
c5=au-c4
fB= *_i64(a,uint32(c5))
fC= *_i64(a,uint32(c5)+8)
*_i64(a,uint32(aa)+8)=fC
*_i64(a,uint32(aa))=fB
fD= *_i64(a,uint32(au))
fE= *_i64(a,uint32(au)+8)
*_i64(a,uint32(aa+24))=fE
*_i64(a,uint32(aa+c4))=fD
c6=32
c7=aa+c6
if uint32(c7)<uint32(aT+E){au=au+c6
aa=c7
goto bL
}
goto i
bs:fF= *_i64(a,uint32(f))
fG= *_i64(a,uint32(f)+8)
*_i64(a,uint32(F)+8)=fG
*_i64(a,uint32(F))=fF
c8=ak-f
c9=F+c8
if 17<=uint32(c8){goto bM
}
bN:ac=ak
bu=c9
goto bt
bM:av=f+32
ab=F+16
bO:da=16
db=av-da
fH= *_i64(a,uint32(db))
fI= *_i64(a,uint32(db)+8)
*_i64(a,uint32(ab)+8)=fI
*_i64(a,uint32(ab))=fH
fJ= *_i64(a,uint32(av))
fK= *_i64(a,uint32(av)+8)
*_i64(a,uint32(ab+24))=fK
*_i64(a,uint32(ab+da))=fJ
dc=32
dd=ab+dc
if uint32(dd)<uint32(c9){av=av+dc
ab=dd
goto bO
}
goto bN
bu:dj=bu
dk=ac
goto bw
aw: *_i32(a,uint32(l1)+36)=2
fe= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(G-fe)>>3
goto ax
ay:aV= *_i32(a,uint32(l0)+28)
dx=8
dy=aV+i
dz=bV-dy
if uint32(dx)<=uint32(dz){goto bP
}
dA=dz
bQ:if uint32(dy)<=uint32(J){goto bR
}
bz=0
bS:if uint32(aV)<uint32(aV+bz){goto bT
}
bU: *_i32(a,uint32(l0)+220)=0
goto az
bP:dA=dx
goto bQ
bR:bz=dA
goto bS
bT:dB= *_i32(a,uint32(l0)+36)
ee=base.I64_extend_i32_u(56-dB)
bN= *_i64(a,uint32(l0)+80)
aW=aV
dC=bz
bV:bA=aW+i
switch a2-5{case 0:goto bW
case 1:goto bX
default:}
fg= *_i32(a,uint32(bA))
bB=int32(uint32(fg*-1640531535^base.I32_wrap_i64(bN))>>(uint(24-dB)%32))
z: *_i32(a,uint32(l0+44+aW&7<<2))=bB
dD=1
dE=dC-dD
if dE!=0{aW=aW+dD
dC=dE
goto bV
}
goto bU
bX:fM= *_i64(a,uint32(bA))
bB=base.I32_wrap_i64(int64(uint64(fM*-3523014627193847808^bN)>>(uint(ee)%64)))
goto z
bW:fL= *_i64(a,uint32(bA))
bB=base.I32_wrap_i64(int64(uint64(fL*-3523014627271114752^bN)>>(uint(ee)%64)))
goto z
aA:aB=aU
aC=aU
aD=br
aE=bt
goto d
bY:aB=l
aC=l
aD=aX
aE=aw
goto d
r:goto bY
aC:dG=b5
goto aD
aE:bH=I
goto aF
bZ:H=int32(uint32(base.I32_ctz(dK^dL))>>3)
goto t
aG:aY=dI
goto aH
aI:dK= *_i32(a,uint32(ay))
dL= *_i32(a,uint32(v))
if dK!=dL{goto bZ
}
ec=8
ad=0
b0:dM=ad+(l+ec)
if uint32(dJ)<=uint32(dM){goto b1
}
dN=ad+4
dO= *_i32(a,uint32(ad+(bG+ec)))
dP= *_i32(a,uint32(dM))
if dO==dP{ad=dN
goto b0
}
H=int32(uint32(base.I32_ctz(dP^dO))>>3)+dN
goto t
b1:dQ=4
az=ay+ad+dQ
ae=v+ad+dQ
goto aJ
aK:fm=int32(*_u8(a,uint32(bI)))
fn=int32(*_u8(a,uint32(af)))
dS=af+base.B2i32(fm==fn)
goto aL
aM:aZ=v+H
dT=b-3
if uint32(dT)<=uint32(aZ){goto b2
}
dU= *_i32(a,uint32(g))
dV= *_i32(a,uint32(aZ))
if dU!=dV{goto b3
}
dW=4
dX=v+H
ag=0
b4:dY=dX+dW+ag
if uint32(dT)<=uint32(dY){goto b5
}
dZ=ag+4
d0= *_i32(a,uint32(ag+(g+dW)))
d1= *_i32(a,uint32(dY))
if d0==d1{ag=dZ
goto b4
}
bK=int32(uint32(base.I32_ctz(d0^d1))>>3)+dZ
A:bL=bK+H
goto aN
b3:bK=int32(uint32(base.I32_ctz(dU^dV))>>3)
goto A
k:if uint32(ai)<uint32(b){goto b6
}
d4=ai
b7:bK=d4-aZ
goto A
B:if uint32(b-1)<=uint32(ah){bJ=aA
ai=ah
goto k
}
fo=int32(*_u16(a,uint32(aA)))
fp=int32(*_u16(a,uint32(ah)))
if fo!=fp{bJ=aA
ai=ah
goto k
}
d3=2
bJ=aA+d3
ai=ah+d3
goto k
b2:aA=g
ah=aZ
goto B
b5:d2=4
aA=g+ag+d2
ah=dX+ag+d2
goto B
b6:fq=int32(*_u8(a,uint32(bJ)))
fr=int32(*_u8(a,uint32(ai)))
d4=ai+base.B2i32(fq==fr)
goto b7
aO:fN= *_i64(a,uint32(l))
d5= *_i32(a,uint32(l1)+12)
fO= *_i64(a,uint32(l)+8)
*_i64(a,uint32(d5)+8)=fO
*_i64(a,uint32(d5))=fN
fs= *_i32(a,uint32(l1)+4)
aj=fs
goto aP
aQ: *_i32(a,uint32(l1)+36)=2
fu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aj-fu)>>3
goto aR
}
func Fn15109(m*base.Module,l0 int32){a:=m.M
var h,u,e,f,v,w,b,i,c,j,d,x,k,l,g,n int32
var y,o,z,A,p,B,C,q,D,E,r,F,G,s,H,I int32
var t,J,K,L,N int32
if l0!=0{goto f
}
g:return
f:h= *_i32(a,uint32(l0)+32)
if h!=0{goto h
}
e=0
i:f= *_i32(a,uint32(l0)+12)
if f==0{goto b
}
v= *_i32(a,uint32(f)+20)
if l0!=v{goto b
}
Fn15364(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b:b= *_i32(a,uint32(l0)+8)
if b==0{goto c
}
if e!=0{goto j
}
o=b
k:z= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[z].(func(*base.Module,int32))(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c:p= *_i32(a,uint32(l0)+52)
if p!=0{goto l
}
m:q= *_i32(a,uint32(l0)+56)
if q!=0{goto n
}
o:r= *_i32(a,uint32(l0)+64)
if r!=0{goto p
}
q:s= *_i32(a,uint32(l0)+40)
if s!=0{goto r
}
s:t= *_i32(a,uint32(l0)+36)
if t!=0{goto t
}
d:L= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[L].(func(*base.Module,int32))(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto g
h:u= *_i32(a,uint32(h)+80)
e=u
goto i
a:return
j:i= -1
if b==0{g=i
goto e
}
c=e
u:if c==0{g=i
goto e
}
j= *_i32(a,uint32(c)+16)
if j!=0{goto v
}
w:l= *_i32(a,uint32(c)+20)
if l!=0{c=l
goto u
}
g=0
e:n=g
x:if n!=0{goto c
}
y= *_i32(a,uint32(l0)+8)
o=y
goto k
v:d=j
y:if uint32(b)<uint32(d+20){goto z
}
x= *_i32(a,uint32(d)+4)
if!(uint32(x)<uint32(b)){n=1
goto x
}
z:k= *_i32(a,uint32(d))
if k!=0{d=k
goto y
}
goto w
l:B= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[B].(func(*base.Module,int32))(m,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto m
n:D= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[D].(func(*base.Module,int32))(m,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto o
p:F= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[F].(func(*base.Module,int32))(m,r)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto q
r:H= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[H].(func(*base.Module,int32))(m,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto s
t:J= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[J].(func(*base.Module,int32))(m,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
goto d
}
func Fn15150(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32)int32{a:=m.M
var aS,cf,cg,ch,r,ci,aT,aU,aV,c,at,cj,A,ck,B,cl int32
var C,cm,D,cn,E,co,F,cp,G,cq,H,cr,I,cs,aW,aX int32
var d,aY,ct,J,cu,aZ,cv,ab,ac,ad,au,cw,cx,cy,cz,cA int32
var cB,cC,cD,cE,cF,cG,cH,cI,cJ,a0,a1,cK,cL,cM,cN,cO int32
var cP,cQ,ae,e,f,k,cR,b,av,aw,i,a2,cS,o,cT,cU int32
var K,a3,L,a4,s,t,a5,a6,cV,ax,a7,ay,a8,a9,cW,cX int32
var cY,af,cZ,az,N,ag,c0,c1,g,h,c2,aA,c3,c4,c5,c6 int32
var ba,bb,bc,aB,c7,c8,c9,da,bd,db,dc,dd,de,be,df,dg int32
var dh,di,bf,dj,dk,dl,dm,bg,dn,do,dp,dq,bh,dr,ds,dt int32
var du,dv,bi,dw,O,ah,p,P,ai,dx,bj,l,Q,aj,dy,bk int32
var aC,aD,bl,bm,ak,dz,aE,u,al,dA,bn,v,R,w,bo,bp int32
var dB,dC,bq,br,bs,bt,bu,bv,aF,dD,bw,bx,dE,S,by,bz int32
var aG,T,dF,dG,bA,dH,dI,bB,dJ,dK,bC,dL,dM,aH,bD,am int32
var bE,dN,dO,bF,bG,aI,bH,dP,dQ,bI,dR,dS,dT,dU,dV,bJ int32
var dW,U,an,q,V,ao,dX,bK,n,W,ap,dY,bL,aJ,aK,bM int32
var bN,aq,dZ,aL,x,ar,d0,bO,y,X,z,bP,bQ,d1,d2,bR int32
var bS,bT,bU,bV,bW,aM,d3,bX,bY,d4,Y,bZ,b0,aN,Z,d5 int32
var d6,b1,d7,d8,b2,d9,ea,b3,eb,ec,aO,b4,as,b5,ed,ee int32
var b6,b7,aP,b8,ef,eg,aQ,b9,ca,cb,cc,cd,eh,ei,aa,aR int32
var ce,ej,ek,el,em,j int32
aS=0
cf=m.G0
cg=m.G4
if cf-cg<65536{goto I
}
ch=m.G0
r=ch-32
m.G0=r
if l6==0{j=aS
goto c
}
if l7==1{goto J
}
K:aT=28159940
if 23<uint32(l5){c=aT
at=0
goto r
}
aU=0
if int32(1)<<(uint(l5)%32)&8388922==aU{c=aT
at=aU
goto r
}
if l3!=0{goto L
}
aV=28159940
M:c=aV
at=l3
r:if l4==0{goto N
}
cj= *_i32(a,uint32(l4)+4)
if cj==1{d=l4
goto b
}
A= *_i32(a,uint32(l4)+20)
if A==0{d=l4
goto b
}
ck= *_i32(a,uint32(A)+4)
if ck==1{goto O
}
B= *_i32(a,uint32(A)+20)
if B==0{d=A
goto b
}
cl= *_i32(a,uint32(B)+4)
if cl==1{goto P
}
C= *_i32(a,uint32(B)+20)
if C==0{d=B
goto b
}
cm= *_i32(a,uint32(C)+4)
if cm==1{goto Q
}
D= *_i32(a,uint32(C)+20)
if D==0{d=C
goto b
}
cn= *_i32(a,uint32(D)+4)
if cn==1{goto R
}
E= *_i32(a,uint32(D)+20)
if E==0{d=D
goto b
}
co= *_i32(a,uint32(E)+4)
if co==1{goto S
}
F= *_i32(a,uint32(E)+20)
if F==0{d=E
goto b
}
cp= *_i32(a,uint32(F)+4)
if cp==1{goto T
}
G= *_i32(a,uint32(F)+20)
if G==0{d=F
goto b
}
cq= *_i32(a,uint32(G)+4)
if cq==1{goto U
}
H= *_i32(a,uint32(G)+20)
if H==0{d=G
goto b
}
cr= *_i32(a,uint32(H)+4)
if cr==1{goto V
}
I= *_i32(a,uint32(H)+20)
if I==0{d=H
goto b
}
cs= *_i32(a,uint32(I)+4)
if cs==1{goto W
}
aW= *_i32(a,uint32(I)+20)
if aW!=0{goto X
}
aX=I
Y:d=aX
b:if l8!=0{J=l8
goto s
}
aY= *_i32(a,uint32(d)+32)
if aY==0{goto Z
}
ct= *_i32(a,uint32(aY)+72)
J=ct
s:if l9!=0{ab=d
ac=J
ad=l9
goto i
}
cu= *_i32(a,uint32(d)+4)
if cu==1{goto aa
}
ab:cv=Fn15417(m,d,0)
a=m.M
ab=d
ac=J
ad=cv
i:au= -1
cw=Fn15151(m,c,at,ab,l5,l6,l7,ac,ad,l10,l11,l12,l13,l14,l15,l16)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw!=0{j=au
goto c
}
if c!=28159940{goto ac
}
ad:if l0!=0{goto ae
}
cN= *(*int32)(unsafe.Add(a,_consts[220]))
if cN!=0{goto af
}
ae=0
if l1==ae{j=ae
goto c
}
switch l1-10313{case 0,1,2,3:goto ag
default:}
if l1!=10317{goto ah
}
ag:e= *(*int32)(unsafe.Add(a,_consts[221]))
f= *(*int32)(unsafe.Add(a,_consts[222]))
k=0
cR=m.G0
b=cR-496
m.G0=b
if c==k{goto d
}
if e==0{goto d
}
av= *_i32(a,uint32(c)+4)
if av==0{goto d
}
aw= *_i32(a,uint32(c)+48)
i= *_i32(a,uint32(c))
if 23<uint32(i){o=0
goto t
}
a2=0
if int32(1)<<(uint(i)%32)&8388922==a2{o=a2
goto t
}
cS= *_i32(a,uint32(c)+44)
o=cS
t:if aw==0{K=k
goto j
}
cT= *_i32(a,uint32(aw)+4)
if cT!=1{K=k
goto j
}
if i==17{K=k
goto j
}
cU= *_i32(a,uint32(aw)+8)
K=cU
j:a3= *_i32(a,uint32(c)+12)
L= *_i32(a,uint32(c)+20)
a4= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(c)+8)
if o==0{goto u
}
t= *_i32(a,uint32(o)+36)
if t==0{goto u
}
a5= *_i32(a,uint32(t)+4)
if a5!=0{goto ai
}
a6= *_i32(a,uint32(o)+40)
if a6<2{goto aj
}
cV= *_i32(a,uint32(o)+48)
ax= *_i32(a,uint32(cV+a6<<2-8))
a7= *_i32(a,uint32(ax)+4)
if a7==0{N=ax
ag=t
goto v
}
ay=ax
a8=t
a9=a7
ak:cW= *_i32(a,uint32(ay)+28)
*_i32(a,uint32(b)+308)=cW
*_i32(a,uint32(b)+304)=a9
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9614456,b+304)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
g=ay
h=a8
e:if K!=0{goto al
}
am:aA=i-1
if 29<uint32(aA){goto w
}
if int32(base.Ui32(int32(1048558845))>>(uint(aA)%32))&1==0{goto w
}
c3= *_i32(a,uint32(aA<<2)+uint32(_consts[223]))
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,c3,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
w:if uint32(a3)<=3{goto an
}
ao:if s!=0{goto ap
}
*_i32(a,uint32(b)+192)=9074080
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b+192)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
x:if o==0{goto f
}
if g==0{goto k
}
bd= *_i32(a,uint32(g))
if bd!=0{goto aq
}
if av!=81{goto g
}
ar:dc= *_i32(a,uint32(g)+16)
dd= *_i32(a,uint32(g)+20)
if uint32(dd)<=uint32(dc){goto g
}
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9361083,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
be= *_i32(a,uint32(g)+16)
df= *_i32(a,uint32(g)+20)
if uint32(df)<=uint32(be){goto h
}
dg=int32(*_u8(a,uint32(be)))
*_i32(a,uint32(b)+176)=dg
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9176466,b+176)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *_i32(a,uint32(g)+16)
bf=di+1
dj= *_i32(a,uint32(g)+20)
if uint32(dj)<=uint32(bf){goto h
}
dk=int32(*_u8(a,uint32(bf)))
*_i32(a,uint32(b)+160)=dk
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9176466,b+160)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(g)+16)
bg=dm+2
dn= *_i32(a,uint32(g)+20)
if uint32(dn)<=uint32(bg){goto h
}
do=int32(*_u8(a,uint32(bg)))
*_i32(a,uint32(b)+144)=do
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9176466,b+144)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(g)+16)
bh=dq+3
dr= *_i32(a,uint32(g)+20)
if uint32(dr)<=uint32(bh){goto h
}
ds=int32(*_u8(a,uint32(bh)))
*_i32(a,uint32(b)+128)=ds
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9176466,b+128)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
h:m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9843598,0)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
g:dv= *_i32(a,uint32(g)+16)
if dv==0{goto k
}
*_i32(a,uint32(b)+488)=80
bi=b+488
dw=m.G0
O=dw-16
m.G0=O
ah= *_i32(a,uint32(bi))
p= *_i32(a,uint32(g)+16)
P= *_i32(a,uint32(g)+12)
if uint32(p)<=uint32(P){l=p
goto y
}
ai=p
as:dx=int32(*_u8(a,uint32(ai)))
switch dx-10{case 0,3:goto at
default:l=ai
}
y:if ah<=0{goto z
}
if uint32(l)<=uint32(P){goto z
}
Q=l
aj=0
au:dy=int32(*_u8(a,uint32(Q)))
switch dy-10{case 0,3:goto av
default:}
bk=1
aC=aj+bk
aD=Q-bk
if base.B2i32(aC<ah)&base.B2i32(uint32(P)<uint32(aD))!=0{Q=aD
aj=aC
goto au
}
bm=l-aC
ak=aD
aw:dz=int32(*_u8(a,uint32(ak)))
switch dz-10{case 0,3:goto ax
default:aE=bm
u=ak
}
A:if uint32(p)<=uint32(u){v=u
goto l
}
al=u
ay:dA=int32(*_i8(a,uint32(al)))
if-65<dA{v=al
goto l
}
bn=al+1
if bn!=p{al=bn
goto ay
}
v=u+(p-aE)
l:R=v
w=0
az:bo=int32(*_u8(a,uint32(R)))
if int32(1)<<(uint(bo)%32)&9217!=0{goto aA
}
bp=0
aB:if bp!=0{goto m
}
dB= *_i32(a,uint32(g)+20)
*_i32(a,uint32(O)+12)=dB-R
dC=Fn15595(m,R,O+12)
a=m.M
if dC<0{goto m
}
bq= *_i32(a,uint32(O)+12)
br=bq+w
if ah<br{goto m
}
R=R+bq
w=br
goto az
I:base.Wasm_trap_unreachable()
for{}
c:m.G0=r+32
return j
J:ci= *(*int32)(unsafe.Add(a,_consts[224]))
if ci==0{j=aS
goto c
}
goto K
L:aV=l3+384
goto M
N:ab=0
ac=l8
ad=l9
goto i
O:d=A
goto b
P:d=B
goto b
Q:d=C
goto b
R:d=D
goto b
S:d=E
goto b
T:d=F
goto b
U:d=G
goto b
V:d=H
goto b
W:d=I
goto b
X:aX=aW
goto Y
Z:J=0
goto s
aa:aZ=int32(*_u16(a,uint32(d)+56))
if uint32((aZ-1)&65535)<65534{ab=d
ac=J
ad=aZ
goto i
}
goto ab
a:return 0
ac:if c==0{j=au
goto c
}
cy= *_i32(a,uint32(c)+40)
cz= *_i32(a,uint32(c)+36)
cA= *_i32(a,uint32(c)+32)
cB= *_i32(a,uint32(c)+28)
cC= *_i32(a,uint32(c)+24)
cD= *_i32(a,uint32(c)+20)
cE= *_i32(a,uint32(c)+16)
cF= *_i32(a,uint32(c)+12)
cG= *_i32(a,uint32(c)+4)
cH= *_i32(a,uint32(c))
cI= *_i32(a,uint32(c)+48)
cJ= *_i32(a,uint32(c)+44)
a0= *_i32(a,uint32(c)+8)
*_i32(a,uint32(r)+16)=a0
if a0!=0{goto aC
}
a1=0
aD:cK=Fn15152(m,28159940,cJ,cI,cH,cG,cF,cE,cD,cC,cB,cA,cz,cy,a1,r+16)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK<0{j=au
goto c
}
goto ad
aC:a1=8635152
goto aD
ae:m.T0[l0].(func(*base.Module,int32,int32))(m,l2,c)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
j=0
goto c
af:cO= *(*int32)(unsafe.Add(a,_consts[225]))
cP= *(*int32)(unsafe.Add(a,_consts[220]))
m.T0[cP].(func(*base.Module,int32,int32))(m,cO,c)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
j=0
goto c
ah:el= *_i32(a,uint32(c)+8)
*_i32(a,uint32(r))=el
m.T0[l1].(func(*base.Module,int32,int32,int32))(m,l2,8635152,r)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
j=ae
goto c
d:m.G0=b+496
j=ae
goto c
v:if L==0{g=N
h=ag
goto e
}
if i!=1{g=N
h=ag
goto e
}
c0= *_i32(a,uint32(N)+28)
*_i32(a,uint32(b)+288)=c0
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9614507,b+288)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
g=N
h=ag
goto e
u:if a4!=0{goto aE
}
af=0
if L==af{az=af
goto n
}
if i&-4==16{goto B
}
switch i-1{case 0,3:goto B
default:g=af
h=k
goto e
}
ai:ay=t
a8=k
a9=a5
goto ak
aj:N=t
ag=k
goto v
n:g=az
h=k
goto e
aE: *_i32(a,uint32(b)+276)=L
*_i32(a,uint32(b)+272)=a4
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9614456,b+272)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
az=0
goto n
B: *_i32(a,uint32(b)+256)=L
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9614507,b+256)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
az=af
goto n
al: *_i32(a,uint32(b)+240)=K
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9612754,b+240)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto am
an:c5= *_i32(a,uint32(a3<<2)+uint32(_consts[226]))
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,c5,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto ao
ap:if s==0{goto aF
}
ba=Fn37997(m,s)
a=m.M
bb=0
if bb<ba{goto aG
}
bc=bb
aH:aB=bc
aI:if aB<=0{goto C
}
c7=int32(*_u8(a,uint32(s+aB-1)))
if c7==10{goto C
}
*_i32(a,uint32(b)+224)=s
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b+224)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto x
C: *_i32(a,uint32(b)+208)=s
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,8635152,b+208)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto x
aF:aB=0
goto aI
aG:bc=ba
goto aH
f:if i!=12{goto d
}
aQ= *_i32(a,uint32(c)+24)
if aQ==0{goto d
}
b9= *_i32(a,uint32(c)+36)
if 99<b9{goto d
}
if aQ==0{goto aJ
}
ca=Fn37997(m,aQ)
a=m.M
cb=0
if cb<ca{goto aK
}
cc=cb
aL:cd=cc
aM:if cd<=b9{goto d
}
eh= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+16)=eh
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b+16)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
aa= *_i32(a,uint32(c)+36)
if aa<=0{goto aN
}
if aa==0{aR=aa
goto D
}
base.MemoryFill(m,b+320,int32(32),aa)
aR=aa
D:ce=b+320
ej=94
*_u16(a,uint32(ce+aR))=uint16(ej)
*_i32(a,uint32(b))=ce
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto d
k:if h==0{goto f
}
bI= *_i32(a,uint32(h)+4)
if bI!=0{goto aO
}
if L==0{goto o
}
if i&-4==16{goto E
}
switch i-1{case 0,3:goto E
default:}
o:dV= *_i32(a,uint32(h)+16)
if dV==0{goto f
}
*_i32(a,uint32(b)+488)=80
bJ=b+488
dW=m.G0
U=dW-16
m.G0=U
an= *_i32(a,uint32(bJ))
q= *_i32(a,uint32(h)+16)
V= *_i32(a,uint32(h)+12)
if uint32(q)<=uint32(V){n=q
goto F
}
ao=q
aP:dX=int32(*_u8(a,uint32(ao)))
switch dX-10{case 0,3:goto aQ
default:n=ao
}
F:if an<=0{goto G
}
if uint32(n)<=uint32(V){goto G
}
W=n
ap=0
aR:dY=int32(*_u8(a,uint32(W)))
switch dY-10{case 0,3:goto aS
default:}
bL=1
aJ=ap+bL
aK=W-bL
if base.B2i32(aJ<an)&base.B2i32(uint32(V)<uint32(aK))!=0{W=aK
ap=aJ
goto aR
}
bN=n-aJ
aq=aK
aT:dZ=int32(*_u8(a,uint32(aq)))
switch dZ-10{case 0,3:goto aU
default:aL=bN
x=aq
}
H:if uint32(q)<=uint32(x){y=x
goto p
}
ar=x
aV:d0=int32(*_i8(a,uint32(ar)))
if-65<d0{y=ar
goto p
}
bO=ar+1
if bO!=q{ar=bO
goto aV
}
y=x+(q-aL)
p:X=y
z=0
aW:bP=int32(*_u8(a,uint32(X)))
if int32(1)<<(uint(bP)%32)&9217!=0{goto aX
}
bQ=0
aY:if bQ!=0{goto q
}
d1= *_i32(a,uint32(h)+20)
*_i32(a,uint32(U)+12)=d1-X
d2=Fn15595(m,X,U+12)
a=m.M
if d2<0{goto q
}
bR= *_i32(a,uint32(U)+12)
bS=bR+z
if an<bS{goto q
}
X=X+bR
z=bS
goto aW
aq:if av!=81{goto g
}
db= *_i32(a,uint32(bd)+12)
if db==0{goto ar
}
goto g
aZ:aF= *_i32(a,uint32(b)+488)
if aF!=0{goto a0
}
a1:bw=0
bx=b+320
*_u8(a,uint32(bx+aF))=uint8(bw)
*_i32(a,uint32(b)+112)=bx
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b+112)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
S= *_i32(a,uint32(b)+484)
if 0<S{goto a2
}
aI=bw
a3:bH=b+320
dP=94
*_u16(a,uint32(bH+aI))=uint16(dP)
*_i32(a,uint32(b)+488)=aI+1
*_i32(a,uint32(b)+96)=bH
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b+96)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto k
a4:l=P
goto y
at:bj=ai-1
if uint32(P)<uint32(bj){ai=bj
goto as
}
goto a4
z:aE=l
u=l
goto A
av:bl=l-aj
if aj==0{aE=bl
u=Q
goto A
}
bm=bl
ak=Q
goto aw
ax:v=ak+1
goto l
a5: *_i32(a,uint32(bi))=w
*_i32(a,uint32(b+492))=v
bs=p-v
bt=ah-1
if w<bt{goto a6
}
bu=bt
a7:if bs<w{goto a8
}
bv=bu
a9: *_i32(a,uint32(b+484))=bv
m.G0=O+16
goto aZ
m:goto a5
aA:bp=base.B2i32(uint32(bo)<=13)
goto aB
a6:bu=w
goto a7
a8:bv=bs
goto a9
a0:dD= *_i32(a,uint32(b)+492)
base.MemoryCopy(m,b+320,dD,aF)
goto a1
a2:by=S&3
bz=0
if 4<=uint32(S){goto ba
}
bD=bz
bb:am=b+320+bD
bE=by
bc:dN=int32(*_u8(a,uint32(am)))
if dN!=9{goto bd
}
be:bF=1
bG=bE-bF
if bG!=0{am=am+bF
bE=bG
goto bc
}
bf:aI=S
goto a3
ba:aG=bz
bg:T=b+320+aG
dF=int32(*_u8(a,uint32(T)))
if dF!=9{goto bh
}
bi:bA=T+1
dH=int32(*_u8(a,uint32(bA)))
if dH!=9{goto bj
}
bk:bB=T+2
dJ=int32(*_u8(a,uint32(bB)))
if dJ!=9{goto bl
}
bm:bC=T+3
dL=int32(*_u8(a,uint32(bC)))
if dL!=9{goto bn
}
bo:aH=aG+4
if S&2147483644!=aH{aG=aH
goto bg
}
if by==0{goto bf
}
bD=aH
goto bb
bh:dG=32
*_u8(a,uint32(T))=uint8(dG)
goto bi
bj:dI=32
*_u8(a,uint32(bA))=uint8(dI)
goto bk
bl:dK=32
*_u8(a,uint32(bB))=uint8(dK)
goto bm
bn:dM=32
*_u8(a,uint32(bC))=uint8(dM)
goto bo
bd:dO=32
*_u8(a,uint32(am))=uint8(dO)
goto be
aO:dR= *_i32(a,uint32(h)+28)
*_i32(a,uint32(b)+84)=dR
*_i32(a,uint32(b)+80)=bI
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9834444,b+80)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto o
E:dT= *_i32(a,uint32(h)+28)
*_i32(a,uint32(b)+64)=dT
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9834453,b- -64)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto o
bp:aM= *_i32(a,uint32(b)+488)
if aM!=0{goto bq
}
br:bX=0
bY=b+320
*_u8(a,uint32(bY+aM))=uint8(bX)
*_i32(a,uint32(b)+48)=bY
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b+48)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Y= *_i32(a,uint32(b)+484)
if 0<Y{goto bs
}
aP=bX
bt:b8=b+320
ef=94
*_u16(a,uint32(b8+aP))=uint16(ef)
*_i32(a,uint32(b)+488)=aP+1
*_i32(a,uint32(b)+32)=b8
m.T0[e].(func(*base.Module,int32,int32,int32))(m,f,9742251,b+32)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto f
bu:n=V
goto F
aQ:bK=ao-1
if uint32(V)<uint32(bK){ao=bK
goto aP
}
goto bu
G:aL=n
x=n
goto H
aS:bM=n-ap
if ap==0{aL=bM
x=W
goto H
}
bN=bM
aq=W
goto aT
aU:y=aq+1
goto p
bv: *_i32(a,uint32(bJ))=z
*_i32(a,uint32(b+492))=y
bT=q-y
bU=an-1
if z<bU{goto bw
}
bV=bU
bx:if bT<z{goto by
}
bW=bV
bz: *_i32(a,uint32(b+484))=bW
m.G0=U+16
goto bp
q:goto bv
aX:bQ=base.B2i32(uint32(bP)<=13)
goto aY
bw:bV=z
goto bx
by:bW=bT
goto bz
bq:d3= *_i32(a,uint32(b)+492)
base.MemoryCopy(m,b+320,d3,aM)
goto br
bs:bZ=Y&3
b0=0
if 4<=uint32(Y){goto bA
}
b4=b0
bB:as=b+320+b4
b5=bZ
bC:ed=int32(*_u8(a,uint32(as)))
if ed!=9{goto bD
}
bE:b6=1
b7=b5-b6
if b7!=0{as=as+b6
b5=b7
goto bC
}
bF:aP=Y
goto bt
bA:aN=b0
bG:Z=b+320+aN
d5=int32(*_u8(a,uint32(Z)))
if d5!=9{goto bH
}
bI:b1=Z+1
d7=int32(*_u8(a,uint32(b1)))
if d7!=9{goto bJ
}
bK:b2=Z+2
d9=int32(*_u8(a,uint32(b2)))
if d9!=9{goto bL
}
bM:b3=Z+3
eb=int32(*_u8(a,uint32(b3)))
if eb!=9{goto bN
}
bO:aO=aN+4
if Y&2147483644!=aO{aN=aO
goto bG
}
if bZ==0{goto bF
}
b4=aO
goto bB
bH:d6=32
*_u8(a,uint32(Z))=uint8(d6)
goto bI
bJ:d8=32
*_u8(a,uint32(b1))=uint8(d8)
goto bK
bL:ea=32
*_u8(a,uint32(b2))=uint8(ea)
goto bM
bN:ec=32
*_u8(a,uint32(b3))=uint8(ec)
goto bO
bD:ee=32
*_u8(a,uint32(as))=uint8(ee)
goto bE
aJ:cd=0
goto aM
aK:cc=ca
goto aL
aN:aR=0
goto D
}
func Fn15358(m*base.Module,l0 int32){a:=m.M
var B,C,D,k,E,h,F,G,H,I,l,b,c,n,d,J int32
var K,L,N,i,O,e,o,f,p,g,P,q,r,j,s,Q int32
var t,R,S,u,T,U,v,V,W,w,X,x,Y,y,Z,z int32
var aa,A,ab,ac,ad,ae int32
B=m.G0
C=m.G4
if B-C<65536{goto g
}
D=m.G0
m.G0=D-32
if l0!=0{goto h
}
i:ae=m.G0
m.G0=ae+32
return
g:base.Wasm_trap_unreachable()
for{}
h:k= *_i32(a,uint32(l0)+32)
if k!=0{goto j
}
h=0
k:F= *(*int32)(unsafe.Add(a,_consts[227]))
if F==0{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[228]))
if G==0{goto c
}
H= *(*int32)(unsafe.Add(a,_consts[228]))
m.T0[H].(func(*base.Module,int32))(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:l= *_i32(a,uint32(l0)+12)
if l!=0{goto l
}
m:e= *_i32(a,uint32(l0)+8)
if e==0{goto d
}
if h!=0{goto n
}
t=e
o:R= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[R].(func(*base.Module,int32))(m,t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d:u= *_i32(a,uint32(l0)+56)
if u!=0{goto p
}
q:v= *_i32(a,uint32(l0)+52)
if v!=0{goto r
}
s:w= *_i32(a,uint32(l0)+36)
if w!=0{goto t
}
u:x= *_i32(a,uint32(l0)+40)
if x!=0{goto v
}
w:y= *_i32(a,uint32(l0)+44)
if y!=0{goto x
}
y:z= *_i32(a,uint32(l0)+48)
if z!=0{goto z
}
A:A= *_i32(a,uint32(l0)+60)
if A!=0{goto B
}
e:ac= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ac].(func(*base.Module,int32))(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto i
j:E= *_i32(a,uint32(k)+80)
h=E
goto k
a:return
l:b=l
C:c= *_i32(a,uint32(b)+24)
n= *_i32(a,uint32(b)+4)
if 3<=uint32(n-15){goto D
}
E:if c!=0{b=c
goto C
}
goto m
D:d= *_i32(a,uint32(b)+20)
if d!=0{goto F
}
G:i= *_i32(a,uint32(b)+28)
if c!=0{goto H
}
I:if i!=0{goto J
}
K: *_i64(a,uint32(b)+24)=0
Fn15359(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto E
F:if n==2{goto L
}
K= *_i32(a,uint32(d)+12)
if b==K{goto M
}
N:L= *_i32(a,uint32(d)+16)
if L!=b{goto b
}
N= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+16)=N
b: *_i32(a,uint32(b)+20)=0
goto G
L:J= *_i32(a,uint32(d)+44)
if J!=b{goto b
}
*_i32(a,uint32(d)+44)=c
goto b
M: *_i32(a,uint32(d)+12)=c
goto N
H: *_i32(a,uint32(c)+28)=i
goto I
J: *_i32(a,uint32(i)+24)=c
goto K
n:o= -1
if e==0{j=o
goto f
}
f=h
O:if f==0{j=o
goto f
}
p= *_i32(a,uint32(f)+16)
if p!=0{goto P
}
Q:r= *_i32(a,uint32(f)+20)
if r!=0{f=r
goto O
}
j=0
f:s=j
R:if s!=0{goto d
}
Q= *_i32(a,uint32(l0)+8)
t=Q
goto o
P:g=p
S:if uint32(e)<uint32(g+20){goto T
}
P= *_i32(a,uint32(g)+4)
if!(uint32(P)<uint32(e)){s=1
goto R
}
T:q= *_i32(a,uint32(g))
if q!=0{g=q
goto S
}
goto Q
p:T= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[T].(func(*base.Module,int32))(m,u)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto q
r:V= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[V].(func(*base.Module,int32))(m,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto s
t:Fn15165(m,w,10359)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto u
v:Fn15165(m,x,10355)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto w
x:Fn15165(m,y,10357)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto y
z:Fn15113(m,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto A
B:Fn15113(m,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
goto e
}
func Fn15359(m*base.Module,l0 int32){a:=m.M
var L,N,O,P,Q,o,R,S,p,T,U,V,W,X,Y,Z int32
var aa,ab,ac,q,ad,c,r,s,ae,af,f,t,k,u,ag,v int32
var d,w,x,ah,ai,y,aj,ak,al,am,b,z,g,A,h,an int32
var B,C,l,D,ao,E,ap,aq,e,ar,F,i,G,j,as,H int32
var I,n,J,at,K,au,av,aw,ax,ay int32
L=m.G0
N=m.G4
if L-N<65536{goto j
}
O=m.G0
m.G0=O-32
if l0!=0{goto k
}
c:ay=m.G0
m.G0=ay+32
return
j:base.Wasm_trap_unreachable()
for{}
k:P= *_i32(a,uint32(l0)+4)
switch P-2{case 0:goto l
default:case 12:goto m
case 15:goto n
case 16:goto o
}
Z= *(*int32)(unsafe.Add(a,_consts[227]))
if Z==0{goto e
}
aa= *(*int32)(unsafe.Add(a,_consts[228]))
if aa==0{goto e
}
ab= *(*int32)(unsafe.Add(a,_consts[228]))
m.T0[ab].(func(*base.Module,int32))(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
e:q= *_i32(a,uint32(l0)+32)
if q!=0{goto p
}
c=0
q:r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(l0)+12)
if s!=0{goto r
}
f=r
s:if 20<uint32(f){goto f
}
if int32(1)<<(uint(f)%32)&1572866==0{goto f
}
t= *_i32(a,uint32(l0)+44)
if t!=0{goto t
}
u:v= *_i32(a,uint32(l0)+48)
if v==0{goto b
}
d=v
v:w= *_i32(a,uint32(d))
x= *_i32(a,uint32(d)+8)
if x!=0{goto w
}
x:y= *_i32(a,uint32(d)+12)
if y!=0{goto y
}
z:al= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[al].(func(*base.Module,int32))(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if w!=0{d=w
goto v
}
b:e= *_i32(a,uint32(l0)+8)
if e==0{goto d
}
ar= *_i32(a,uint32(l0)+4)
switch ar-3{case 0,5:goto d
default:}
if c!=0{goto A
}
K=e
B:au= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[au].(func(*base.Module,int32))(m,K)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d:aw= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aw].(func(*base.Module,int32))(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto c
n:Fn15109(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
l:Fn15363(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
o:o= *_i32(a,uint32(l0)+8)
if o!=0{goto C
}
D:p= *_i32(a,uint32(l0)+12)
if p!=0{goto E
}
F:V= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[V].(func(*base.Module,int32))(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
m:Fn15358(m,l0)
a=m.M
Q=m.ExcPending
if Q==0{goto c
}
a:return
C:R= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[R].(func(*base.Module,int32))(m,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto D
E:T= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[T].(func(*base.Module,int32))(m,p)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto F
p:ad= *_i32(a,uint32(q)+80)
c=ad
goto q
r:if r==5{goto b
}
Fn15364(m,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+4)
f=af
goto s
f:if f==5{goto b
}
b= *_i32(a,uint32(l0)+40)
if b==0{goto b
}
if b==l0+44{goto b
}
if c!=0{goto G
}
E=b
H:ap= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ap].(func(*base.Module,int32))(m,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
t:k=t
I:u= *_i32(a,uint32(k)+24)
Fn15363(m,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if u!=0{k=u
goto I
}
goto u
w:ah= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ah].(func(*base.Module,int32))(m,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto x
y:aj= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aj].(func(*base.Module,int32))(m,y)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto z
G:z= -1
if b==0{l=z
goto g
}
g=c
J:if g==0{l=z
goto g
}
A= *_i32(a,uint32(g)+16)
if A!=0{goto K
}
L:C= *_i32(a,uint32(g)+20)
if C!=0{g=C
goto J
}
l=0
g:D=l
M:if D!=0{goto b
}
ao= *_i32(a,uint32(l0)+40)
E=ao
goto H
K:h=A
N:if uint32(b)<uint32(h+20){goto O
}
an= *_i32(a,uint32(h)+4)
if!(uint32(an)<uint32(b)){D=1
goto M
}
O:B= *_i32(a,uint32(h))
if B!=0{h=B
goto N
}
goto L
A:F= -1
if e==0{n=F
goto h
}
i=c
P:if i==0{n=F
goto h
}
G= *_i32(a,uint32(i)+16)
if G!=0{goto Q
}
i:I= *_i32(a,uint32(i)+20)
if I!=0{i=I
goto P
}
n=0
h:J=n
R:if J!=0{goto d
}
at= *_i32(a,uint32(l0)+8)
K=at
goto B
Q:j=G
S:if uint32(e)<uint32(j+20){goto T
}
as= *_i32(a,uint32(j)+4)
if!(uint32(as)<uint32(e)){J=1
goto R
}
T:H= *_i32(a,uint32(j))
if H!=0{j=H
goto S
}
goto i
goto i
}
func Fn15363(m*base.Module,l0 int32){a:=m.M
var g,q,e,r,s,t,u,h,v,w,i,x,b,j,c,k int32
var d,y,l,n,f,o,z,p,A,B,C,D int32
if l0!=0{goto g
}
h:return
g:g= *_i32(a,uint32(l0)+32)
if g!=0{goto i
}
e=0
j:r= *(*int32)(unsafe.Add(a,_consts[227]))
if r==0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[228]))
if s==0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[228]))
m.T0[t].(func(*base.Module,int32))(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:h= *_i32(a,uint32(l0)+32)
if h==0{goto c
}
v= *_i32(a,uint32(l0)+48)
if v==0{goto c
}
Fn15509(m,h,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:i= *_i32(a,uint32(l0)+12)
if i!=0{goto k
}
l:b= *_i32(a,uint32(l0)+8)
if b==0{goto d
}
if e!=0{goto m
}
p=b
n:A= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[A].(func(*base.Module,int32))(m,p)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:C= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[C].(func(*base.Module,int32))(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:q= *_i32(a,uint32(g)+80)
e=q
goto j
a:return
k:Fn15364(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto l
m:j= -1
if b==0{f=j
goto e
}
c=e
o:if c==0{f=j
goto e
}
k= *_i32(a,uint32(c)+16)
if k!=0{goto p
}
f:n= *_i32(a,uint32(c)+20)
if n!=0{c=n
goto o
}
f=0
e:o=f
q:if o!=0{goto d
}
z= *_i32(a,uint32(l0)+8)
p=z
goto n
p:d=k
r:if uint32(b)<uint32(d+20){goto s
}
y= *_i32(a,uint32(d)+4)
if!(uint32(y)<uint32(b)){o=1
goto q
}
s:l= *_i32(a,uint32(d))
if l!=0{d=l
goto r
}
goto f
goto f
}
func Fn15364(m*base.Module,l0 int32){a:=m.M
var D,al,am,an,ao,e,E,F,ap,aq,G,ar,as,at,au,H int32
var av,f,g,j,I,s,t,k,u,v,w,J,K,L,N,O int32
var P,b,l,x,Q,R,aw,ax,ay,az,aA,aB,c,S,y,T int32
var aC,aD,n,U,z,d,V,o,W,p,aE,X,Y,A,Z,aF int32
var aa,aG,aH,aI,aJ,B,ab,h,ac,ad,aK,aL,ae,aM,aN,aO int32
var aP,i,aQ,af,q,ag,r,aR,ah,ai,C,aj,aS,ak,aT,aU int32
var aV,aW,aX int32
D=0
al=m.G0
am=m.G4
if al-am<65536{goto m
}
an=m.G0
m.G0=an-32
if l0==0{goto b
}
ao= *_i32(a,uint32(l0)+4)
if ao==18{goto n
}
H= *_i32(a,uint32(l0)+32)
if H!=0{goto o
}
f=D
p:g=l0
j=D
g:I= *_i32(a,uint32(g)+12)
if I==0{O=g
P=j
goto h
}
t=g
u=I
w=j
s=t
k=u
v=w
q:J= *_i32(a,uint32(s)+4)
if int32(1)<<(uint(J)%32)&25120!=0{goto r
}
K=0
s:if K!=0{O=s
P=v
goto h
}
L=v+1
N= *_i32(a,uint32(k)+12)
if N!=0{t=k
u=N
w=L
s=t
k=u
v=w
goto q
}
b=k
l=L
t:x= *_i32(a,uint32(b)+20)
Q= *_i32(a,uint32(b)+24)
R= *_i32(a,uint32(b)+4)
switch R-9{case 0,4:goto u
default:case 5:goto v
}
ax= *(*int32)(unsafe.Add(a,_consts[227]))
if ax!=0{goto w
}
c=R
x:if 20<uint32(c){n=c
goto c
}
if int32(1)<<(uint(c)%32)&1572866==0{n=c
goto c
}
S= *_i32(a,uint32(b)+44)
if S==0{n=c
goto c
}
y=S
y:T= *_i32(a,uint32(y)+24)
Fn15363(m,y)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if T!=0{y=T
goto y
}
aD= *_i32(a,uint32(b)+4)
n=aD
c:U=1
z=n-U
if base.B2i32(uint32(z)<=19)&(int32(base.Ui32(int32(786449))>>(uint(z)%32))&U)==0{goto z
}
aJ=int32(*_u8(a,uint32(z)+uint32(_consts[229])))
B=aJ
A:if 20<uint32(B){goto d
}
if int32(1)<<(uint(B)%32)&1572866==0{goto d
}
ab= *_i32(a,uint32(b)+48)
if ab==0{goto d
}
h=ab
B:ac= *_i32(a,uint32(h))
ad= *_i32(a,uint32(h)+8)
if ad!=0{goto C
}
D:ae= *_i32(a,uint32(h)+12)
if ae!=0{goto E
}
F:aO= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aO].(func(*base.Module,int32))(m,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if ac!=0{h=ac
goto B
}
d:i= *_i32(a,uint32(b)+8)
if i==0{goto e
}
aQ= *_i32(a,uint32(b)+4)
switch aQ-3{case 0,5:goto e
default:}
if f!=0{goto G
}
ak=i
H:aT= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aT].(func(*base.Module,int32))(m,ak)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
e:aV= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aV].(func(*base.Module,int32))(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
i:if Q!=0{g=Q
j=l
goto g
}
if l==0{goto b
}
if x==0{goto b
}
*_i32(a,uint32(x)+12)=0
g=x
j=l-1
goto g
m:base.Wasm_trap_unreachable()
for{}
I:aX=m.G0
m.G0=aX+32
return
b:goto I
n:e=l0
J:E= *_i32(a,uint32(e))
F= *_i32(a,uint32(e)+8)
if F!=0{goto K
}
L:G= *_i32(a,uint32(e)+12)
if G!=0{goto M
}
N:at= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[at].(func(*base.Module,int32))(m,e)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if E!=0{e=E
goto J
}
goto b
K:ap= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ap].(func(*base.Module,int32))(m,F)
a=m.M
aq=m.ExcPending
if aq==0{goto L
}
a:return
M:ar= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ar].(func(*base.Module,int32))(m,G)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto N
o:av= *_i32(a,uint32(H)+80)
f=av
goto p
h:b=O
l=P
goto t
r:K=base.B2i32(uint32(J)<=14)
goto s
v: *_i64(a,uint32(b)+24)=0
goto i
u:Fn15366(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto i
w:ay= *(*int32)(unsafe.Add(a,_consts[228]))
if ay!=0{goto O
}
P:aB= *_i32(a,uint32(b)+4)
c=aB
goto x
O:az= *(*int32)(unsafe.Add(a,_consts[228]))
m.T0[az].(func(*base.Module,int32))(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto P
z:d= *_i32(a,uint32(b)+40)
if d==b+44{goto f
}
if d==0{goto f
}
if f!=0{goto Q
}
aa=d
R:aG= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aG].(func(*base.Module,int32))(m,aa)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f:aI= *_i32(a,uint32(b)+4)
B=aI
goto A
Q:V= -1
if d==0{A=V
goto j
}
o=f
S:if o==0{A=V
goto j
}
W= *_i32(a,uint32(o)+16)
if W!=0{goto T
}
U:Y= *_i32(a,uint32(o)+20)
if Y!=0{o=Y
goto S
}
A=0
j:Z=A
V:if Z!=0{goto f
}
aF= *_i32(a,uint32(b)+40)
aa=aF
goto R
T:p=W
W:if uint32(d)<uint32(p+20){goto X
}
aE= *_i32(a,uint32(p)+4)
if!(uint32(aE)<uint32(d)){Z=1
goto V
}
X:X= *_i32(a,uint32(p))
if X!=0{p=X
goto W
}
goto U
C:aK= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aK].(func(*base.Module,int32))(m,ad)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto D
E:aM= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aM].(func(*base.Module,int32))(m,ae)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto F
G:af= -1
if i==0{C=af
goto k
}
q=f
Y:if q==0{C=af
goto k
}
ag= *_i32(a,uint32(q)+16)
if ag!=0{goto Z
}
l:ai= *_i32(a,uint32(q)+20)
if ai!=0{q=ai
goto Y
}
C=0
k:aj=C
aa:if aj!=0{goto e
}
aS= *_i32(a,uint32(b)+8)
ak=aS
goto H
Z:r=ag
ab:if uint32(i)<uint32(r+20){goto ac
}
aR= *_i32(a,uint32(r)+4)
if!(uint32(aR)<uint32(i)){aj=1
goto aa
}
ac:ah= *_i32(a,uint32(r))
if ah!=0{r=ah
goto ab
}
goto l
goto l
}
func Fn15366(m*base.Module,l0 int32){a:=m.M
var I,J,K,h,L,N,O,P,r,Q,s,R,t,k,b,d int32
var S,T,U,V,W,X,Y,l,n,Z,c,e,aa,ab,ac,ad int32
var ae,af,ag,o,p,ah,u,ai,v,f,w,x,aj,ak,y,al int32
var am,an,ao,g,z,i,A,j,ap,B,C,q,D,aq,E,ar int32
var as,F,at,au,G,av,aw,H,ax,ay,az,aA,aB,aC int32
I=m.G0
J=m.G4
if I-J<65536{goto j
}
K=m.G0
m.G0=K-32
if l0==0{goto d
}
h= *_i32(a,uint32(l0)+80)
L= *(*int32)(unsafe.Add(a,_consts[227]))
if L==0{goto e
}
N= *(*int32)(unsafe.Add(a,_consts[228]))
if N==0{goto e
}
O= *(*int32)(unsafe.Add(a,_consts[228]))
m.T0[O].(func(*base.Module,int32))(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e:r= *_i32(a,uint32(l0)+64)
if r!=0{goto k
}
l: *_i32(a,uint32(l0)+64)=0
s= *_i32(a,uint32(l0)+68)
if s!=0{goto m
}
n:t=0
*_i32(a,uint32(l0)+68)=t
k= *_i32(a,uint32(l0)+44)
b= *_i32(a,uint32(l0)+48)
if b==t{goto f
}
if b==k{goto f
}
d= *_i32(a,uint32(b)+20)
if d!=0{goto o
}
p:l= *_i32(a,uint32(b)+28)
n= *_i32(a,uint32(b)+24)
if n!=0{goto q
}
r:if l!=0{goto s
}
t: *_i32(a,uint32(l0)+48)=0
*_i64(a,uint32(b)+24)=0
Fn15358(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f:if k!=0{goto u
}
v:u= *_i32(a,uint32(l0)+12)
if u!=0{goto w
}
x:v= *_i32(a,uint32(l0)+52)
if v!=0{goto y
}
z:g= *_i32(a,uint32(l0)+8)
if g==0{goto g
}
if h!=0{goto A
}
E=g
B:ar= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ar].(func(*base.Module,int32))(m,E)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g:F= *_i32(a,uint32(l0)+56)
if F!=0{goto C
}
D:G= *_i32(a,uint32(l0)+60)
if G!=0{goto E
}
F:H= *_i32(a,uint32(l0)+72)
if H!=0{goto G
}
h:az= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[az].(func(*base.Module,int32))(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if h==0{goto d
}
Fn15097(m,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d:aC=m.G0
m.G0=aC+32
return
j:base.Wasm_trap_unreachable()
for{}
a:return
k:Fn15506(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto l
m:Fn15513(m,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto n
o:S= *_i32(a,uint32(b)+4)
if S==2{goto H
}
V= *_i32(a,uint32(d)+12)
if b==V{goto I
}
J:X= *_i32(a,uint32(d)+16)
if X!=b{goto b
}
Y= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+16)=Y
b: *_i32(a,uint32(b)+20)=0
goto p
H:T= *_i32(a,uint32(d)+44)
if T!=b{goto b
}
U= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+44)=U
goto b
I:W= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+12)=W
goto J
q: *_i32(a,uint32(n)+28)=l
goto r
s: *_i32(a,uint32(l)+24)=n
goto t
u:c= *_i32(a,uint32(l0)+44)
e= *_i32(a,uint32(c)+20)
if e!=0{goto K
}
L:o= *_i32(a,uint32(c)+28)
p= *_i32(a,uint32(c)+24)
if p!=0{goto M
}
N:if o!=0{goto O
}
P: *_i32(a,uint32(l0)+44)=0
*_i64(a,uint32(c)+24)=0
Fn15358(m,k)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto v
K:aa= *_i32(a,uint32(c)+4)
if aa==2{goto Q
}
ad= *_i32(a,uint32(e)+12)
if c==ad{goto R
}
S:af= *_i32(a,uint32(e)+16)
if af!=c{goto c
}
ag= *_i32(a,uint32(c)+28)
*_i32(a,uint32(e)+16)=ag
c: *_i32(a,uint32(c)+20)=0
goto L
Q:ab= *_i32(a,uint32(e)+44)
if ab!=c{goto c
}
ac= *_i32(a,uint32(c)+24)
*_i32(a,uint32(e)+44)=ac
goto c
R:ae= *_i32(a,uint32(c)+24)
*_i32(a,uint32(e)+12)=ae
goto S
M: *_i32(a,uint32(p)+28)=o
goto N
O: *_i32(a,uint32(o)+24)=p
goto P
w:Fn15364(m,u)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto x
y:f=v
T:w= *_i32(a,uint32(f))
x= *_i32(a,uint32(f)+8)
if x!=0{goto U
}
V:y= *_i32(a,uint32(f)+12)
if y!=0{goto W
}
X:an= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[an].(func(*base.Module,int32))(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if w!=0{f=w
goto T
}
goto z
U:aj= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[aj].(func(*base.Module,int32))(m,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto V
W:al= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[al].(func(*base.Module,int32))(m,y)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto X
A:z= -1
if g==0{q=z
goto i
}
i=h
Y:if i==0{q=z
goto i
}
A= *_i32(a,uint32(i)+16)
if A!=0{goto Z
}
aa:C= *_i32(a,uint32(i)+20)
if C!=0{i=C
goto Y
}
q=0
i:D=q
ab:if D!=0{goto g
}
aq= *_i32(a,uint32(l0)+8)
E=aq
goto B
Z:j=A
ac:if uint32(g)<uint32(j+20){goto ad
}
ap= *_i32(a,uint32(j)+4)
if!(uint32(ap)<uint32(g)){D=1
goto ab
}
ad:B= *_i32(a,uint32(j))
if B!=0{j=B
goto ac
}
goto aa
C:at= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[at].(func(*base.Module,int32))(m,F)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto D
E:av= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[av].(func(*base.Module,int32))(m,G)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto F
G:ax= *(*int32)(unsafe.Add(a,_consts[10]))
m.T0[ax].(func(*base.Module,int32))(m,H)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto h
goto h
}
func Fn16675(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ah,bm,bn,bo,q,bp,b,ai,bq,br,aj,h,bs,bt,ak,bu int32
var bv,B,r,p,al,bw,bx,am,C,D,an,ao,s,by,ap,bz int32
var E,bA,bB,F,bC,bD,G,bE,H,bF,bG,aq,ar,I,as,bH int32
var at,J,bI,i,bJ,bK,bL,bM,au,bN,bO,bP,bQ,bR,bS,bT int32
var av,bU,K,c,L,aw,ax,bV,bW,ay,bX,bY,az,bZ,aA,t int32
var N,b0,aB,b1,b2,u,v,j,aC,aD,w,aE,O,b3,b4,P int32
var b5,b6,b7,b8,b9,aF,ca,cb,cc,cd,ce,aG,cf,cg,ch,ci int32
var cj,ck,Q,e,R,aH,aI,aJ,g,cl,cm,cn,co,cp,cq,cr int32
var aK,x,aL,aM,aN,aO,cs,aP,aQ,ct,cu,aR,cv,cw,cx,cy int32
var cz,cA,aS,cB,S,cC,cD,aT,cE,cF,cG,T,k,f,aU,cH int32
var cI,cJ,aV,cK,aW,U,V,cL,W,cM,aX,aY,cN,cO,cP,aZ int32
var cQ,cR,a0,cS,a1,cT,cU,cV,a2,cW,cX,cY,a3,cZ,a4,c0 int32
var c1,a5,a6,c2,c3,c4,X,c5,c6,l,c7,c8,c9,da,db,dc int32
var a7,a8,dd,Y,Z,a9,n,de,df,dg,dh,di,dj,aa,dk,ab int32
var ba,dl,dm,bb,dn,do,dp,bc,bd,dq,dr,be,ds,dt,du,dv int32
var ac,dw,ad,dx,dy,dz,dA,dB,dC,ae,dD,dE,o,dF,dG,dH int32
var dI,bf,dJ,y,dK,dL,dM,af,dN,z,bg,ag,dO,dP,dQ,dR int32
var A,bh,dS,dT,dU,dV,dW,dX,dY,bi,dZ,d0,d1,bj,d2,bk int32
var d3,d4,d5,d6,d7,d8,d9,ea,eb,bl,ec,d int32
_,_=b5,d8
ah=0
bm=m.G0
bn=m.G4
if bm-bn<65536{goto C
}
bo=m.G0
q=bo-16
m.G0=q
bp= *_i32(a,uint32(l0))
if bp!=0{goto D
}
b=l0
E:ai= *_i32(a,uint32(b)+12)
bq= *_i32(a,uint32(ai)+116)
br=int32(*_u8(a,uint32(bq)+40))
if br&8==0{goto F
}
h=ah
G:if 23<uint32(l1){goto j
}
if int32(1)<<(uint(l1)%32)&12582913==0{goto j
}
if l1==23{goto k
}
if l5==0{goto k
}
j:Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9135179,644,8581090)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ak=0
Fn16899(m,l0,80,786691,ak,ak)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b:d= -1
c:m.G0=q+16
return d
C:base.Wasm_trap_unreachable()
for{}
D:b=0
goto E
F:aj= *_i32(a,uint32(ai))
h=base.B2i32(771<aj)&base.B2i32(aj!=65536)
goto G
k:if l1!=22{goto l
}
bv= *_i32(a,uint32(b)+2756)
if bv==0{goto l
}
B=0
r=b+2752
if l4!=0{goto H
}
an=B
ao=r
I:s=B
J:by=int32(*_u8(a,uint32(ao+s)))
*_u8(a,uint32(r+s))=uint8(by)
ap=s+1
bz= *_i32(a,uint32(b)+2756)
if uint32(ap)<uint32(bz){s=ap
goto J
}
E=an
m:if l2!=0{goto K
}
L: *_i32(a,uint32(l6))=E
d=1
goto c
a:return 0
l:bB= *_i32(a,uint32(l0)+136)
if bB!=0{goto n
}
F=0
if l0==F{G=F
goto o
}
bC= *_i32(a,uint32(l0))
if bC!=0{G=F
goto o
}
bD= *_i32(a,uint32(l0)+128)
G=bD
o:if G==0{goto n
}
bE= *_i32(a,uint32(l0)+56)
H=m.T0[bE].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if H<0{d=H
goto c
}
if H==0{goto b
}
n:bG=base.B2i32(l1!=22)
aq=b+2804
ar=l3
I=ah
d: *_i32(a,uint32(l0+52))=1
as= *_i32(a,uint32(b)+2800)
bH= *_i32(a,uint32(b)+2796)
if uint32(bH)<=uint32(as){goto M
}
K=as
N:c=aq+K*40
L=int32(*_u8(a,uint32(c)+8))
aw= *_i32(a,uint32(b)+2756)
if aw==0{goto e
}
if L&255==22{goto O
}
ax= *_i32(a,uint32(b)+12)
bV= *_i32(a,uint32(ax)+116)
bW=int32(*_u8(a,uint32(bV)+40))
if bW&8!=0{goto e
}
ay= *_i32(a,uint32(ax))
if ay<772{goto e
}
if ay==65536{goto e
}
Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9135179,724,8581090)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
az=0
Fn16899(m,l0,10,293,az,az)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
H:p=B
al=1
P:if al==0{E=p
goto m
}
bw=int32(*_u8(a,uint32(p+r)))
*_u8(a,uint32(p+l3))=uint8(bw)
bx= *_i32(a,uint32(b)+2756)
am=1
C=bx-am
*_i32(a,uint32(b)+2756)=C
D=p+am
if l4!=D{p=D
al=C
goto P
}
if C!=0{an=l4
ao=D+r
goto I
}
E=l4
goto m
K:bA=22
*_u8(a,uint32(l2))=uint8(bA)
goto L
p:Fn17928(m)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn17929(m,9135179,741,8581090)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bl=0
Fn16899(m,l0,10,145,bl,bl)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto b
q: *_i32(a,uint32(l0)+308)=f
*_i32(a,uint32(l0+52))=1
Fn17928(m)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
Fn17929(m,9135179,923,8581090)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*_i32(a,uint32(q))=f
bj= -1
Fn16899(m,l0,bj,f+1000,9098101,q)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
bk=b+72
d3= *_i32(a,uint32(bk))
*_i32(a,uint32(bk))=d3|2
d4=Fn16665(m,l0,c,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4==0{d=bj
goto c
}
d6= *_i32(a,uint32(l0)+2596)
d7= *_i32(a,uint32(l0)+1896)
d8=Fn16565(m,d6,d7)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
d=0
goto c
Q:Fn17928(m)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn17929(m,9135179,1124,8581090)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
bi=0
Fn16899(m,l0,10,245,bi,bi)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto b
M: *_i64(a,uint32(b)+2796)=0
at=0
R:J=0
bI= *_i32(a,uint32(b)+2728)
i=aq+at*40
bJ= *_i32(a,uint32(b)+2720)
bK= *_i32(a,uint32(bJ)+32)
bL=m.T0[bK].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bI,i,i+4,i+8,i+12,i+20,J,J)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
au=Fn16666(m,l0,J,bL,9135179,708)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if au<=0{d=au
goto c
}
*_i32(a,uint32(i)+24)=0
bO= *_i32(a,uint32(b)+2796)
*_i32(a,uint32(b)+2796)=bO+1
bP= *_i32(a,uint32(b)+2728)
bQ= *_i32(a,uint32(b)+2720)
bR= *_i32(a,uint32(bQ)+12)
bS=m.T0[bR].(func(*base.Module,int32)int32)(m,bP)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{goto S
}
T:bU= *_i32(a,uint32(b)+2800)
K=bU
goto N
S:av= *_i32(a,uint32(b)+2796)
if uint32(av)<32{at=av
goto R
}
goto T
g:aC= *_i32(a,uint32(l0)+72)
if aC&2!=0{goto U
}
w=u&255
if base.B2i32(w!=20)|(bG|(h|base.B2i32(l2==0)))!=0{goto V
}
aE=0
W:if aE==0{goto X
}
aQ= *_i32(a,uint32(c)+4)
if aQ==2{goto Y
}
cw= *_i32(a,uint32(l0)+12)
cx= *_i32(a,uint32(cw))
if cx==65536{goto Z
}
if v==0{goto aa
}
ab:S= *_i32(a,uint32(c)+20)
if S<=0{goto r
}
if S==1{goto r
}
if S==2{goto ac
}
r:Fn17928(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn17929(m,9135179,878,8581090)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aT=0
Fn16899(m,l0,10,205,aT,aT)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto b
ad:b2= *_i32(a,uint32(l0)+300)
if b2!=0{goto p
}
u=21
v=1
j=aA
goto g
s:b0= *_i32(a,uint32(c)+20)
if b0!=0{goto ae
}
af:aB=0
if t&255==22{u=t
v=aB
j=N
goto g
}
b1= *_i32(a,uint32(l0)+300)
if b1==0{u=t
v=aB
j=N
goto g
}
goto p
e:aA=c+8
if L&255==21{goto ad
}
t=L
N=aA
goto s
O:t=22
N=c+8
goto s
ae: *_i32(a,uint32(l0)+2772)=0
goto af
U:aD=1
*_i32(a,uint32(l0+52))=aD
*_i32(a,uint32(b)+2800)=K+aD
d=0
goto c
V:aE=base.B2i32(w!=l1)
goto W
X:O=0
if l0==O{P=O
goto t
}
b3= *_i32(a,uint32(l0))
if b3!=0{P=O
goto t
}
b4= *_i32(a,uint32(l0)+128)
P=b4
t:b5=base.B2i32(l1!=23)
if l1!=23{goto u
}
if P==0{goto u
}
b6= *_i32(a,uint32(l0)+464)
if b6!=0{goto ag
}
ah:Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9135179,770,8581090)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aF=0
Fn16899(m,l0,10,100,aF,aF)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto b
f:if l2!=0{goto ai
}
aj:if l4==0{goto ak
}
ck= *_i32(a,uint32(b)+2800)
Q=ar
e=c
R=0
aH=ck
al:aI=l4-R
aJ= *_i32(a,uint32(e)+20)
if uint32(aI)<uint32(aJ){goto am
}
g=aJ
an:if g!=0{goto ao
}
ap:if l5!=0{goto aq
}
cq=Fn16665(m,l0,e,g)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq==0{goto b
}
v:aK=Q+g
x=g+R
if l1!=23{goto w
}
aL= *_i32(a,uint32(e)+20)
aM=0
aN=base.B2i32(aL==aM)|base.B2i32(g==aL)&base.B2i32(l5!=aM)
aO=aH+aN
cs= *_i32(a,uint32(b)+2796)
if uint32(cs)<=uint32(aO){goto w
}
if aN!=0{goto ar
}
aP=0
as:if uint32(x)<uint32(l4){Q=aK
e=e+aP
R=x
aH=aO
goto al
}
w:if x==0{ar=aK
goto d
}
*_i32(a,uint32(l6))=x
d=1
goto c
u:if l1!=22{goto f
}
cb=int32(*_u8(a,uint32(j)))
if cb!=20{goto f
}
cc= *_i32(a,uint32(b)+2756)
if cc==0{goto f
}
Fn17928(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17929(m,9135179,777,8581090)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aG=0
Fn16899(m,l0,10,133,aG,aG)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
ag:b7= *_i32(a,uint32(l0)+596)
if b7!=0{goto f
}
goto ah
ai:cg=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(l2))=uint8(cg)
goto aj
ak:ch= *_i32(a,uint32(c)+20)
if ch==0{goto at
}
au:d=0
goto c
at:ci=Fn16665(m,l0,c,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto b
}
goto au
am:g=aI
goto an
ao:cl= *_i32(a,uint32(e)+12)
cm= *_i32(a,uint32(e)+24)
base.MemoryCopy(m,Q,cl+cm,g)
goto ap
aq:cn= *_i32(a,uint32(e)+20)
if cn!=0{goto v
}
co=Fn16665(m,l0,e,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co!=0{goto v
}
goto b
ar:aP=40
goto as
Y:Fn17928(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn17929(m,9135179,847,8581090)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aR=0
Fn16899(m,l0,80,786691,aR,aR)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
aa:if aC&1!=0{goto av
}
if w!=22{ab=u
ba=aw
goto aw
}
ax:Y= *_i32(a,uint32(c)+20)
Z= *_i32(a,uint32(b)+2756)
a9=4-Z
if uint32(Y)<uint32(a9){goto ay
}
n=a9
az:if n!=0{goto aA
}
if Y!=0{aa=Z
goto aB
}
aC:dh=Fn16665(m,l0,c,n)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{goto b
}
dj= *_i32(a,uint32(b)+2756)
aa=dj
aB:if uint32(aa)<4{goto d
}
dk=int32(*_u8(a,uint32(j)))
ab=dk
ba=aa
aw:if ab&255==20{goto aD
}
if 4<=uint32(ba){goto aE
}
bc=ab
aF:bd=bc&255
if bd==23{goto aG
}
if uint32(bd-20)<3{goto aH
}
Fn17928(m)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
Fn17929(m,9135179,1082,8581090)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
be=0
Fn16899(m,l0,10,245,be,be)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto b
Z:cy= *_i32(a,uint32(l0)+60)
if v&base.B2i32(cy==0)!=0{goto ab
}
*_i32(a,uint32(l0)+36)=aQ
Fn17928(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn17929(m,9135179,860,8581090)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aS=0
Fn16899(m,l0,10,244,aS,aS)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto b
ac:cF= *_i32(a,uint32(c)+12)
cG= *_i32(a,uint32(c)+24)
T=cF+cG
k=int32(*_u8(a,uint32(T)))
f=int32(*_u8(a,uint32(T)+1))
aU= *_i32(a,uint32(l0)+944)
if aU!=0{goto aI
}
aJ:aV= *_i32(a,uint32(l0)+1960)
if aV!=0{V=aV
goto x
}
cK= *_i32(a,uint32(l0)+4)
aW= *_i32(a,uint32(cK)+176)
if aW!=0{goto aK
}
U=I
aL:if U!=0{V=U
goto x
}
W=0
aM:cM=base.B2i32(k==1)
if h!=0{goto aN
}
aX=cM
aO:if aX!=1{goto y
}
*_i32(a,uint32(l0)+304)=f
aY= -1
cN=Fn16665(m,l0,c,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{d=aY
goto c
}
cP= *_i32(a,uint32(b)+2772)
aZ=cP+1
*_i32(a,uint32(b)+2772)=aZ
if aZ!=5{goto y
}
Fn17928(m)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn17929(m,9135179,905,8581090)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
a0=0
Fn16899(m,l0,10,409,a0,a0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
d=aY
goto c
aI:cH= *_i32(a,uint32(l0)+36)
cI= *_i32(a,uint32(l0)+948)
m.T0[aU].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,0,cH,21,T,2,l0,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto aJ
x:m.T0[V].(func(*base.Module,int32,int32,int32))(m,l0,16388,k<<8|f)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
W=V
goto aM
aK:U=aW
goto aL
y:if h&base.B2i32(f&255==90)!=0{I=W
goto d
}
if f==0{goto aP
}
if h|base.B2i32(k==2)!=0{goto q
}
if f==100{goto aQ
}
if k==1{I=W
goto d
}
aR:Fn17928(m)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn17929(m,9135179,947,8581090)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
a3=0
Fn16899(m,l0,47,246,a3,a3)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
aN:aX=base.B2i32(f==90)
goto aO
aP:if base.B2i32(k&255==1)|h!=0{goto aS
}
if k!=2{goto aR
}
goto q
aS:a1=b+72
cT= *_i32(a,uint32(a1))
*_i32(a,uint32(a1))=cT|2
d=0
goto c
aQ:Fn17928(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn17929(m,9135179,940,8581090)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
a2=0
Fn16899(m,l0,40,339,a2,a2)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto b
av:if w==22{goto aT
}
c9=Fn16665(m,l0,c,0)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9==0{goto b
}
Fn17928(m)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn17929(m,9135179,986,8581090)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
a7= -1
a8=0
Fn16899(m,l0,a7,291,a8,a8)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
d=a7
goto c
aT:a4= *_i32(a,uint32(b)+12)
c0= *_i32(a,uint32(a4)+116)
c1=int32(*_u8(a,uint32(c0)+40))
if c1&8!=0{goto z
}
a5= *_i32(a,uint32(a4))
if a5<772{goto z
}
if a5!=65536{goto ax
}
z:a6= -1
c2=Fn16665(m,l0,c,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2==0{d=a6
goto c
}
c4=int32(*_u8(a,uint32(l0)+2016))
if c4&4!=0{goto d
}
*_i32(a,uint32(l0+52))=3
X=0
if l0==X{l=X
goto A
}
c5= *_i32(a,uint32(l0))
if c5!=0{l=X
goto A
}
c6= *_i32(a,uint32(l0)+40)
l=c6
A:c7= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l)+28)=c7& -16
c8= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l)+28)=c8|9
d=a6
goto c
ay:n=Y
goto az
aA:if n!=0{goto aU
}
aV:dg= *_i32(a,uint32(b)+2756)
*_i32(a,uint32(b)+2756)=dg+n
goto aC
aU:de= *_i32(a,uint32(c)+12)
df= *_i32(a,uint32(c)+24)
base.MemoryCopy(m,Z+(l0+2752),de+df,n)
goto aV
aD:Fn17928(m)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
Fn17929(m,9135179,1023,8581090)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
bb=0
Fn16899(m,l0,10,133,bb,bb)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto b
aG:y=0
dK= *_i32(a,uint32(l0)+96)
if dK==y{z=y
goto h
}
dL= *_i32(a,uint32(l0)+332)
if dL==0{z=y
goto h
}
dM= *_i32(a,uint32(l0)+324)
if dM==0{z=y
goto h
}
af= *_i32(a,uint32(l0)+116)
dN= *_i32(a,uint32(l0)+60)
if dN!=0{goto aW
}
z=base.B2i32(af==13)
h:bg=z
aX:if bg!=0{goto aY
}
ag=0
dO= *_i32(a,uint32(l0)+2232)
if dO!=1{A=ag
goto i
}
dP= *_i32(a,uint32(l0)+60)
if dP==0{A=ag
goto i
}
dQ= *_i32(a,uint32(l0)+116)
if dQ!=50{A=ag
goto i
}
dR= *_i32(a,uint32(l0)+1856)
A=base.B2i32(dR!=2)
i:if A!=0{goto aZ
}
goto Q
aH:Fn17928(m)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn17929(m,9135179,1092,8581090)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
bf=0
Fn16899(m,l0,10,786691,bf,bf)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto b
a0:dt= *_i32(a,uint32(l0)+168)
Fn16896(m,l0,1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv= *_i32(a,uint32(l0)+56)
ac=m.T0[dv].(func(*base.Module,int32)int32)(m,l0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if ac<0{goto a1
}
ad= -1
if ac==0{d=ad
goto c
}
if dt==11{d=ad
goto c
}
dx=int32(*_u8(a,uint32(l0)+2016))
if dx&4!=0{goto d
}
dy= *_i32(a,uint32(l0)+2728)
dz= *_i32(a,uint32(l0)+2720)
dA= *_i32(a,uint32(dz)+8)
dB=m.T0[dA].(func(*base.Module,int32)int32)(m,dy)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if dB!=0{goto d
}
*_i32(a,uint32(l0+52))=3
ae=0
if l0==ae{o=ae
goto B
}
dD= *_i32(a,uint32(l0))
if dD!=0{o=ae
goto B
}
dE= *_i32(a,uint32(l0)+40)
o=dE
B:dF= *_i32(a,uint32(o)+28)
*_i32(a,uint32(o)+28)=dF& -16
dG= *_i32(a,uint32(o)+28)
*_i32(a,uint32(o)+28)=dG|9
d=ad
goto c
aE:do= *_i32(a,uint32(l0)+136)
if do==0{goto a0
}
dp=int32(*_u8(a,uint32(j)))
bc=dp
goto aF
a1:d=ac
goto c
aW:bg=base.B2i32(af==0)|base.B2i32(af==22)
goto aX
aY: *_i32(a,uint32(l0)+332)=2
goto b
aZ:bh= -1
dS= *_i32(a,uint32(c)+20)
dT=Fn16674(m,l0,dS,104,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if dT==0{d=bh
goto c
}
dV=Fn16665(m,l0,c,0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV!=0{goto d
}
d=bh
goto c
}
func Fn23726(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var au,j,bo,Y,av,k,f,aw,d,ax,bp,g,b,bq,ay,az int32
var aA,br,aB,aC,Z,bs,bt,bu,bv,l,aD,aE,n,bw,aa,bx int32
var by,bz,o,ab,bA,D,p,aF,ac,bB,bC,bD,bE,aG,aH,ad int32
var bF,bG,bH,bI,q,aI,aJ,aK,E,bJ,aL,bK,bL,bM,F,aM int32
var G,bN,aN,bO,bP,bQ,H,I,J,aO,ae,bR,bS,bT,bU,r int32
var bV,bW,bX,bY,K,bZ,b0,c,aP,b1,aQ,b2,b3,b4,aR,e int32
var b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck int32
var cl,cm,cn,af,aS,co,cp,cq,cr,aT,aU,aV,cs,ct,L,cu int32
var ag,N,ah,cv,aW,cw,cx,cy,aX,cz,cA,aY,O,s,cB,cC int32
var cD,cE,t,aZ,cF,a0,P,cG,Q,ai,cH,cI,cJ,cK,u,a1 int32
var a2,aj,cL,a3,cM,cN,cO,R,a4,ak,cP,cQ,cR,cS,v,a5 int32
var cT,cU,cV,cW,a6,a7,w,cX,al,cY,cZ,c0,x,c1,c2,c3 int32
var c4,a8,am,S,a9,i,c5,c6,c7,c8,y,ba,an,c9,bb,da int32
var db,dc,T,bc,bd,U,dd,de,df,dg,z,ao,ap,dh,be,di int32
var dj,dk,V,W,dl,A,B,bf,aq,dm,dn,do,dp,bg,bh,ar int32
var dq,dr,ds,dt,C,X,du,as,bi,bj,bk,at,dv,dw,dx,dy int32
var h,dz,dA,bl,dB,bm,dC,dD,dE,bn int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bt,bx,bG,bS,cg,ci,cC,cI,cM,cQ,cY,c6,da,di,dr,dw
au= *_i32(a,uint32(l1))
j= *_i32(a,uint32(au))
bo=int32(*_u8(a,uint32(l1)+32))
Y=bo&1
av=base.B2i32(Y==0)
k=j+(l5+av)
f= *_i32(a,uint32(l1)+4)
if l6!=0{goto k
}
aw= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=aw+k
d=aw+1
l:ax= *_i32(a,uint32(l2)+12)
if ax!=0{goto m
}
bp= *_i32(a,uint32(l2)+8)
g=bp
n:b= *_i32(a,uint32(l0)+8)
bq= *_i32(a,uint32(l0)+64)
ay=1
az=bq-ay
*_i32(a,uint32(l1)+24)=az
*_i32(a,uint32(l0)+64)=az
if l4!=0{goto o
}
aA=ay
p:Fn23550(m,l0,au,d,l4,aA)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if Y!=0{goto e
}
aB=d+j
aC= *_i32(a,uint32(l1)+8)
Z= *_i32(a,uint32(b)+108)
bs= *_i32(a,uint32(b)+112)
if bs<=Z{goto q
}
*_i32(a,uint32(b)+108)=Z+1
bv= *_i32(a,uint32(b)+104)
l=bv+Z*20
aD=0
*_i32(a,uint32(l)+16)=aD
*_i32(a,uint32(l)+12)=aD
*_i32(a,uint32(l)+8)=aB
*_i32(a,uint32(l)+4)=aC
*_i32(a,uint32(l))=128
e:if l5<=0{goto c
}
if l6!=0{goto c
}
aE=av+j+d
n= *_i32(a,uint32(l0)+8)
bw= *_i32(a,uint32(n)+112)
aa= *_i32(a,uint32(n)+108)
if bw<=aa{goto r
}
*_i32(a,uint32(n)+108)=aa+1
bz= *_i32(a,uint32(n)+104)
o=bz+aa*20
*_i32(a,uint32(o)+16)=0
*_i32(a,uint32(o)+12)=l5
*_i32(a,uint32(o)+8)=aE
*_i32(a,uint32(o)+4)=l3
*_i32(a,uint32(o))=81
c:ab=0
if ab<f{goto s
}
am=ab
t:if g==0{W=ab
goto f
}
S= *_i32(a,uint32(b)+108)
a9=S+4
i= *_i32(a,uint32(l1)+8)
c5= *_i32(a,uint32(b)+112)
if c5<=S{goto u
}
*_i32(a,uint32(b)+108)=S+1
c8= *_i32(a,uint32(b)+104)
y=c8+S*20
ba=0
*_i32(a,uint32(y)+16)=ba
*_i32(a,uint32(y)+12)=ba
*_i32(a,uint32(y)+8)=a9
*_i32(a,uint32(y)+4)=g
*_i32(a,uint32(y))=62
v:an= *_i32(a,uint32(b)+108)
c9= *_i32(a,uint32(b)+112)
if c9<=an{goto w
}
*_i32(a,uint32(b)+108)=an+1
dc= *_i32(a,uint32(b)+104)
T=dc+an*20
*_i32(a,uint32(T)+16)=0
*_i64(a,uint32(T)+8)=0
*_i32(a,uint32(T)+4)=i
*_i32(a,uint32(T))=32
x:bc=j-f
bd=d+f
U= *_i32(a,uint32(b)+108)
dd= *_i32(a,uint32(b)+112)
if dd<=U{goto y
}
*_i32(a,uint32(b)+108)=U+1
dg= *_i32(a,uint32(b)+104)
z=dg+U*20
*_i32(a,uint32(z)+16)=bc
*_i32(a,uint32(z)+12)=bd
*_i32(a,uint32(z)+8)=0
*_i32(a,uint32(z)+4)=i
*_i32(a,uint32(z))=64809
ao=U
z:ap= *_i32(a,uint32(b)+108)
dh= *_i32(a,uint32(b)+112)
if dh<=ap{goto A
}
*_i32(a,uint32(b)+108)=ap+1
dk= *_i32(a,uint32(b)+104)
V=dk+ap*20
*_i32(a,uint32(V)+16)=0
*_i64(a,uint32(V)+8)=0
*_i32(a,uint32(V)+4)=i
*_i32(a,uint32(V))=132
W=ao
f:if am!=0{X=am
goto g
}
dl= *_i32(a,uint32(l0)+48)
A=dl+1
*_i32(a,uint32(l0)+48)=A
B= *_i32(a,uint32(l0)+8)
bf= *_i32(a,uint32(l1)+4)
aq= *_i32(a,uint32(l1)+36)
if aq!=0{goto B
}
C:bg=k-bf
bh=bf+d
ar= *_i32(a,uint32(B)+108)
dq= *_i32(a,uint32(B)+112)
if dq<=ar{goto D
}
*_i32(a,uint32(B)+108)=ar+1
dt= *_i32(a,uint32(B)+104)
C=dt+ar*20
*_i32(a,uint32(C)+16)=0
*_i32(a,uint32(C)+12)=A
*_i32(a,uint32(C)+8)=bg
*_i32(a,uint32(C)+4)=bh
*_i32(a,uint32(C))=99
X=A
g:du=int32(*_u8(a,uint32(l1)+32))
if du&1!=0{goto E
}
as=140
F:bi=k-f
bj=d+f
bk= *_i32(a,uint32(l1)+8)
at= *_i32(a,uint32(b)+108)
dv= *_i32(a,uint32(b)+112)
if dv<=at{goto G
}
*_i32(a,uint32(b)+108)=at+1
dy= *_i32(a,uint32(b)+104)
h=dy+at*20
*_i32(a,uint32(h)+16)=bi
*_i32(a,uint32(h)+12)=bj
*_i32(a,uint32(h)+8)=X
*_i32(a,uint32(h)+4)=bk
dz=0
*_u16(a,uint32(h)+2)=uint16(dz)
*_u8(a,uint32(h))=uint8(as)
dA=253
*_u8(a,uint32(h)+1)=uint8(dA)
H:if W==0{goto h
}
bl= *_i32(a,uint32(l1)+28)
if bl==0{goto I
}
bm=bl
J:dC= *_i32(a,uint32(b))
dD=int32(*_u8(a,uint32(dC)+87))
if dD!=0{goto K
}
dE= *_i32(a,uint32(b)+104)
bn=dE+W*20
L: *_i32(a,uint32(bn)+8)=bm
h:return
k:d=l3-l6
goto l
m:g=ax+1
goto n
o:aA=5
goto p
a:return
q:bt=Fn23055(m,b,128,aC,aB,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto e
r:bx=Fn23055(m,n,81,l3,aE,l5)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto c
s:bA= *_i32(a,uint32(l0)+48)
D=bA+1
*_i32(a,uint32(l0)+48)=D
p= *_i32(a,uint32(l0)+8)
aF= *_i32(a,uint32(l1)+4)
ac= *_i32(a,uint32(l1)+36)
if ac!=0{goto M
}
N:aG=k-aF
aH=aF+d
ad= *_i32(a,uint32(p)+108)
bF= *_i32(a,uint32(p)+112)
if bF<=ad{goto O
}
*_i32(a,uint32(p)+108)=ad+1
bI= *_i32(a,uint32(p)+104)
q=bI+ad*20
*_i32(a,uint32(q)+16)=0
*_i32(a,uint32(q)+12)=D
*_i32(a,uint32(q)+8)=aG
*_i32(a,uint32(q)+4)=aH
*_i32(a,uint32(q))=99
P:aI= *_i32(a,uint32(l1)+4)
aJ= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=aI+aJ
if Y==0{goto Q
}
aM= *_i32(a,uint32(l1)+8)
G= *_i32(a,uint32(b)+108)
bN= *_i32(a,uint32(b)+112)
if bN<=G{goto R
}
*_i32(a,uint32(b)+108)=G+1
bQ= *_i32(a,uint32(b)+104)
H=bQ+G*20
*_i32(a,uint32(H)+16)=0
*_i64(a,uint32(H)+8)=0
*_i32(a,uint32(H)+4)=aM
*_i32(a,uint32(H))=122
I=G
d:J=aJ+1
aO= *_i32(a,uint32(l1)+4)
ae= *_i32(a,uint32(b)+108)
bR= *_i32(a,uint32(b)+112)
if bR<=ae{goto S
}
*_i32(a,uint32(b)+108)=ae+1
bU= *_i32(a,uint32(b)+104)
r=bU+ae*20
*_i32(a,uint32(r)+16)=0
*_i32(a,uint32(r)+12)=aO
*_i32(a,uint32(r)+8)=d
*_i32(a,uint32(r)+4)=J
*_i32(a,uint32(r))=92
T:bV= *_i32(a,uint32(b))
bW=int32(*_u8(a,uint32(bV)+87))
if bW==0{goto U
}
K=28167352
V:bZ= *_i32(a,uint32(l0))
b0=int32(*_u8(a,uint32(bZ)+87))
if b0!=0{goto h
}
*_i32(a,uint32(K)+8)=k-aI
c= *_i32(a,uint32(K)+16)
aP=int32(*_u16(a,uint32(c)+6))
if aP!=0{goto W
}
X:aQ= *_i32(a,uint32(b))
b2=int32(*_u8(a,uint32(aQ)+87))
if b2!=0{goto Y
}
cm= *_i32(a,uint32(b)+104)
cn= *_i32(a,uint32(b)+108)
af=cm+cn*20
aS=af-19
co=int32(*_u8(a,uint32(aS)))
if co!=0{goto Z
}
cq=247
*_u8(a,uint32(aS))=uint8(cq)
*_i32(a,uint32(af-4))=c
b:cr= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(l1))
aU= *_i32(a,uint32(aT))
aV=aU-f
cs=int32(*_u16(a,uint32(c)+8))
ct=int32(*_u16(a,uint32(c)+6))
L=Fn23568(m,cr,aV,cs-ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if aU<=f{goto i
}
if L==0{goto i
}
ag=0
N=aT+f<<4+8
ah=L+20
aa:cv= *_i32(a,uint32(N))
aW=Fn23081(m,l0,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if aW!=0{goto ab
}
cx= *_i32(a,uint32(l0))
cy= *_i32(a,uint32(cx)+8)
aX=cy
ac: *_i32(a,uint32(ah))=aX
cz= *_i32(a,uint32(L)+16)
cA=int32(*_u8(a,uint32(N+8)))
*_u8(a,uint32(cz+ag))=uint8(cA)
aY=ag+1
if aV!=aY{ag=aY
N=N+16
ah=ah+4
goto aa
}
i: *_i32(a,uint32(K)+16)=L
O= *_i32(a,uint32(b)+108)
s=O+1
cB= *_i32(a,uint32(b)+112)
if cB<=O{goto ad
}
*_i32(a,uint32(b)+108)=s
cE= *_i32(a,uint32(b)+104)
t=cE+O*20
aZ=0
*_i32(a,uint32(t)+16)=aZ
*_i32(a,uint32(t)+12)=s
*_i32(a,uint32(t)+8)=aZ
*_i32(a,uint32(t)+4)=s
*_i32(a,uint32(t))=14
ae:cF= *_i32(a,uint32(l0)+64)
a0=1
P=cF-a0
*_i32(a,uint32(l1)+16)=P
*_i32(a,uint32(l0)+64)=P
cG= *_i32(a,uint32(l0)+48)
Q=cG+a0
*_i32(a,uint32(l0)+48)=Q
*_i32(a,uint32(l1)+12)=Q
ai= *_i32(a,uint32(b)+108)
cH= *_i32(a,uint32(b)+112)
if cH<=ai{goto af
}
*_i32(a,uint32(b)+108)=ai+1
cK= *_i32(a,uint32(b)+104)
u=cK+ai*20
a1=0
*_i32(a,uint32(u)+16)=a1
*_i32(a,uint32(u)+12)=a1
*_i32(a,uint32(u)+8)=P
*_i32(a,uint32(u)+4)=Q
*_i32(a,uint32(u))=10
ag:a2= *_i32(a,uint32(l1)+8)
aj= *_i32(a,uint32(b)+108)
cL= *_i32(a,uint32(b)+112)
if cL<=aj{goto ah
}
*_i32(a,uint32(b)+108)=aj+1
cO= *_i32(a,uint32(b)+104)
R=cO+aj*20
*_i32(a,uint32(R)+16)=0
*_i64(a,uint32(R)+8)=0
*_i32(a,uint32(R)+4)=a2
*_i32(a,uint32(R))=148
ai:if g==0{goto j
}
a4= *_i32(a,uint32(l1)+24)
ak= *_i32(a,uint32(b)+108)
cP= *_i32(a,uint32(b)+112)
if cP<=ak{goto aj
}
*_i32(a,uint32(b)+108)=ak+1
cS= *_i32(a,uint32(b)+104)
v=cS+ak*20
a5=0
*_i32(a,uint32(v)+16)=a5
*_i32(a,uint32(v)+12)=a5
*_i32(a,uint32(v)+8)=a4
*_i32(a,uint32(v)+4)=g
*_i32(a,uint32(v))=17
j:cT= *_i32(a,uint32(b)+108)
cU= *_i32(a,uint32(b))
cV=int32(*_u8(a,uint32(cU)+87))
if cV!=0{goto ak
}
cW= *_i32(a,uint32(b)+104)
a6=cW+I*20
al: *_i32(a,uint32(a6)+8)=cT
a7= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(l0)+8)
cX= *_i32(a,uint32(w)+112)
al= *_i32(a,uint32(w)+108)
if cX<=al{goto am
}
*_i32(a,uint32(w)+108)=al+1
c0= *_i32(a,uint32(w)+104)
x=c0+al*20
*_i32(a,uint32(x)+16)=0
*_i32(a,uint32(x)+12)=a7
*_i32(a,uint32(x)+8)=J
*_i32(a,uint32(x)+4)=d
*_i32(a,uint32(x))=81
an:c1= *_i32(a,uint32(b)+108)
c2= *_i32(a,uint32(b))
c3=int32(*_u8(a,uint32(c2)+87))
if c3!=0{goto ao
}
c4= *_i32(a,uint32(b)+104)
a8=c4+O*20
ap: *_i32(a,uint32(a8)+8)=c1
am=D
goto t
M:bB= *_i32(a,uint32(l2)+20)
bC= *_i32(a,uint32(ac))
bD=int32(*_u8(a,uint32(ac)+4))
Fn23550(m,l0,bB,bC,0,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto N
O:bG=Fn23055(m,p,99,aH,aG,D)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto P
Q:aK=d+j
E= *_i32(a,uint32(b)+108)
bJ= *_i32(a,uint32(b)+112)
if!(bJ<=E){*_i32(a,uint32(b)+108)=E+1
bM= *_i32(a,uint32(b)+104)
F=bM+E*20
*_i32(a,uint32(F)+16)=0
*_i64(a,uint32(F)+8)=0
*_i32(a,uint32(F)+4)=aK
*_i32(a,uint32(F))=17
I=E
goto d
}
aL=0
bK=Fn23055(m,b,17,aK,aL,aL)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
I=bK
goto d
R:aN=0
bO=Fn23055(m,b,122,aM,aN,aN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
I=bO
goto d
S:bS=Fn23055(m,b,92,J,d,aO)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto T
U:bX= *_i32(a,uint32(b)+104)
bY= *_i32(a,uint32(l1)+20)
K=bX+bY*20
goto V
W:b1= *_i32(a,uint32(c)+16)
base.MemoryFill(m,b1,int32(0),aP)
goto X
Y:b3= *_i32(a,uint32(aQ)+528)
if b3!=0{goto b
}
b4= *_i32(a,uint32(c))
aR=b4-1
*_i32(a,uint32(c))=aR
if aR!=0{goto b
}
e= *_i32(a,uint32(c)+12)
b5= *_i32(a,uint32(e)+356)
if uint32(b5)<=uint32(c){goto aq
}
b6= *_i32(a,uint32(e)+348)
if uint32(b6)<=uint32(c){goto ar
}
b8= *_i32(a,uint32(e)+352)
if!(uint32(c)<uint32(b8)){b9= *_i32(a,uint32(e)+336)
*_i32(a,uint32(c))=b9
*_i32(a,uint32(e)+336)=c
goto b
}
aq:ca= *_i32(a,uint32(e)+528)
if ca!=0{goto as
}
cc= *(*int32)(unsafe.Add(a,_consts[230]))
if cc!=0{goto at
}
au:ck= *(*int32)(unsafe.Add(a,_consts[231]))
m.T0[ck].(func(*base.Module,int32))(m,c)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto b
ar:b7= *_i32(a,uint32(e)+344)
*_i32(a,uint32(c))=b7
*_i32(a,uint32(e)+344)=c
goto b
as:Fn22852(m,e,c)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
at:cd= *(*int32)(unsafe.Add(a,_consts[232]))
ce=m.T0[cd].(func(*base.Module,int32)int32)(m,c)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=28166848
ch= *(*int32)(unsafe.Add(a,_consts[233]))
*(*int32)(unsafe.Add(a,_consts[233]))=ch-ce
ci=28166884
cj= *(*int32)(unsafe.Add(a,_consts[234]))
*(*int32)(unsafe.Add(a,_consts[234]))=cj-1
goto au
Z:Fn23046(m,b,af-20,c,-9)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
ab:aX=aW
goto ac
ad:cC=Fn23055(m,b,14,s,0,s)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto ae
af:cI=Fn23055(m,b,10,Q,P,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto ag
ah:a3=0
cM=Fn23055(m,b,148,a2,a3,a3)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto ai
aj:cQ=Fn23055(m,b,17,g,a4,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto j
ak:a6=28167352
goto al
am:cY=Fn23055(m,w,81,d,J,a7)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto an
ao:a8=28167352
goto ap
u:c6=Fn23055(m,b,62,g,a9,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto v
w:bb=0
da=Fn23055(m,b,32,i,bb,bb)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto x
y:de=Fn23044(m,b,41,i,0,bd,bc)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
ao=de
goto z
A:be=0
di=Fn23055(m,b,132,i,be,be)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
W=ao
goto f
B:dm= *_i32(a,uint32(l2)+20)
dn= *_i32(a,uint32(aq))
do=int32(*_u8(a,uint32(aq)+4))
Fn23550(m,l0,dm,dn,0,do)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto C
D:dr=Fn23055(m,B,99,bh,bg,A)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
X=A
goto g
E:as=141
goto F
G:dw=Fn23044(m,b,as,bk,X,bj,bi)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto H
I:dB= *_i32(a,uint32(b)+108)
bm=dB
goto J
K:bn=28167352
goto L
}
func Fn29729(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64){a:=m.M
var c,dt,b,aT,aU,du,dv,dw,aV,l,z,dx,dy,f,n,o int32
var A,B,aW,aX,dz,aY,aZ,ah,a0,a1,ai,a2,a3,a4,dA,a5 int32
var a6,aj,a7,a8,a9,ba,bb,ak,dB,dC,dD,dE,bc,bd,C,dF int32
var dG,dH,dI,be,dJ,dK,bf,bg,dL,bh,bi,bj,dM,bk,dN,dO int32
var dP,bl,dQ,dR,dS,dT,g,dU,D,dV,dW,dX,dY,dZ,bm,p int32
var bn,bo,bp,E,d0,bq,d1,al,d2,am,q,d3,d4,h,br,d5 int32
var d6,d7,d8,d9,i,ea,an,eb,bs,ec,r,ed,ee,ef,ao,eg int32
var bt,bu,bv,eh,ei,ej,ek,bw,el,em,en,ap,F,eo,bx,ep int32
var by,d,bz,bA,eq,bB,e,bC,bD,er,j,bE,es,G,et,bF int32
var eu,H,bG,bH,bI,ev,bJ,ew,bK,ex,bL,bM,aq,ar,bN,bO int32
var bP,s,bQ,bR,t,I,bS,bT,ey,bU,J,K,L,bV,bW,bX int32
var ez,bY,eA,eB,eC,u,bZ,b0,eD,eE,eF,eG,eH,eI,b1,as int32
var eJ,eK,eL,eM,eN,v,eO,eP,eQ,b2,eR,N,eS,b3,eT,b4 int32
var eU,eV,b5,at,b6,b7,b8,au,b9,O,P,Q,eW,eX,ca,w int32
var cb,cc,eY,eZ,e0,e1,e2,e3,e4,cd,ce,cf,e5,cg,e6,ch int32
var ci,cj,e7,e8,ck,cl,e9,fa,av,aw,fb,fc,fd,fe,ff,ax int32
var ay,fg,fh,cm,k,fi,az,fj,fk,fl int32
var R,S,T,aA,cn,x,U,V,aB,co,cp,aC,aD,fm,fn,fo int64
var fp,cq,cr,cs,ct,cu,cv,W,X,cw,Y,cx,cy,aE,aF,Z int64
var aa,ab,ac,cz,cA,cB,cC,cD,aG,cE,cF,cG,fq,fr,cH,cI int64
var cJ,cK,cL,cM,cN,cO,aH,y,cP,ad,ae,aI,cQ,cR,cS,fs int64
var ft,cT,cU,fu,cV,cW,cX,cY,cZ,fv,fw,c0,c1,aJ,c2,fx int64
var c3,c4,af,c5,c6,c7,c8,c9,da,aK,ag,aL,fy,db,aM,dc int64
var dd,aN,aO,fz,fA,aP int64
var aQ,aR,de,df,dg,dh,aS,di,dj,dk,dl,dm,fB,fC,dn,fD float64
var do,dp,dq,fE,dr,ds float64
_=dM
c=0
R=0
dt=m.G0
b=dt-320
m.G0=b
*_u8(a,uint32(l2)+32)=uint8(c)
S=9223372036854775807
*_i64(a,uint32(l2)+24)=S
*_i64(a,uint32(l2)+16)=S
*_i64(a,uint32(l2)+8)=S
*_i64(a,uint32(l2))=2147483647
if l4==S{goto f
}
aT= *_i32(a,uint32(l0)+uint32(_consts[235]))
if aT==0{goto f
}
aU=2
du= *_i32(a,uint32(l1)+uint32(_consts[236]))
dv= *_i32(a,uint32(du))
dw=int32(*_i8(a,uint32(dv)+16))
aV=1
T=R
aA=R
l=c
s:if aV&1!=0{goto t
}
if T==0{goto f
}
fm=int64(*_i32(a,uint32(aT<<2)+uint32(_consts[237])))
fn=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
if l4<fm*(aA<<7+(fn*base.I64_extend32_s(T)+256)>>9)>>3{goto c
}
f:bk= *_i32(a,uint32(l1)+224)
dN= *_i32(a,uint32(l1)+uint32(_consts[239]))
if bk<dN{g=c
goto d
}
dO= *_i32(a,uint32(l1)+uint32(_consts[240]))
dP=int32(*_u8(a,uint32(l3)+uint32(_consts[241])))
if dO<=bk+dP{g=c
goto d
}
bl= *_i32(a,uint32(l1)+228)
dQ= *_i32(a,uint32(l1)+uint32(_consts[242]))
if bl<dQ{g=c
goto d
}
dR= *_i32(a,uint32(l1)+uint32(_consts[243]))
dS=int32(*_u8(a,uint32(l3)+uint32(_consts[244])))
if dR<=bl+dS{g=c
goto d
}
dT= *_i32(a,uint32(l0)+uint32(_consts[245]))
g=base.B2i32(dT!=0)
d:dU=int32(*_u8(a,uint32(l3)+uint32(_consts[246])))
D=int32(1)<<(uint(dU-4)%32)
if g==0{h=c
br=c
goto k
}
dV= *_i32(a,uint32(l1)+uint32(_consts[247]))
dW= *_i32(a,uint32(l1))
dX=int32(*_u8(a,uint32(l3)+uint32(_consts[248])))
dY=int32(*_u8(a,uint32(l3)+uint32(_consts[249])))
dZ=Fn29215(m,dV+16968,dW,dX*dY<<1)
a=m.M
bm=dZ<<5+l3
p= *_i32(a,uint32(l1)+uint32(_consts[247]))
if l4==9223372036854775807{goto l
}
bn= *_i32(a,uint32(p)+uint32(_consts[250]))
bo=0
if bo<bn{goto u
}
bp=bo
v:E=0
w:if E==bp{goto l
}
d0= *_i32(a,uint32(p)+uint32(_consts[251]))
bq=base.I32_rem_s(E+d0,int32(8))
d1= *_i32(a,uint32(p+bq*2120)+2112)
if d1!=bm{E=E+1
goto w
}
al=bq
x:if al== -1{h=p
br=bm
goto k
}
d2= *_i32(a,uint32(l1)+uint32(_consts[236]))
am= *_i32(a,uint32(d2))
q=p+al*2120
d3=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(am)+133)=uint8(d3)
fo= *_i64(a,uint32(q)+1)
*_i64(a,uint32(am)+134)=fo
fp= *_i64(a,uint32(q)+9)
*_i64(a,uint32(am)+142)=fp
if D!=0{goto y
}
z:base.MemoryCopy(m,l2,q+2072,int32(40))
c:m.G0=b+320
return
t:z=l1+240+l*1336
dx= *_i32(a,uint32(z)+4)
dy= *_i32(a,uint32(z)+8)
f=int32(*_u8(a,uint32(l3<<(uint(aU)%32)+24791040+dx<<1+dy)))
n=int32(*_u8(a,uint32(f)+uint32(_consts[249])))
o=int32(*_u8(a,uint32(f)+uint32(_consts[248])))
A=b+288
B=b+256
aW= *_i32(a,uint32(l1)+uint32(_consts[252]))
if 0<=aW{goto A
}
dz=int32(*_u8(a,uint32(f)+uint32(_consts[248])))
aY=1
aZ= *_i32(a,uint32(l1+l*1336+248))
ah=dz-(0+(aY<<(uint(aZ)%32)>>(uint(aY)%32)-aW)>>(uint(aZ)%32))
if ah<o{goto B
}
a0=o
C:a1=0
if a1<=ah{goto D
}
ai=a1
E:a2= *_i32(a,uint32(l1)+uint32(_consts[253]))
if 0<=a2{ba=ai
bb=n
goto F
}
a3=ai
a4=a2
G:dA=int32(*_u8(a,uint32(f)+uint32(_consts[249])))
a5=1
a6= *_i32(a,uint32(l1+l*1336+244))
aj=dA-(0+(a5<<(uint(a6)%32)>>(uint(a5)%32)-a4)>>(uint(a6)%32))
if aj<n{goto H
}
a7=n
I:a8=0
if a8<=aj{goto J
}
a9=a8
K:ba=a3
bb=a9
F:if A==0{goto b
}
if B==0{goto b
}
*_i32(a,uint32(A))=bb
*_i32(a,uint32(B))=ba
b:ak=l1+l*72
dB= *_i32(a,uint32(ak)+24)
dC= *_i32(a,uint32(ak)+40)
dD= *_i32(a,uint32(z)+12)
dE= *_i32(a,uint32(z)+28)
bc= *_i32(a,uint32(b)+256)
bd= *_i32(a,uint32(b)+288)
C=Fn29554(m,l0,l1,dB,dC,dD,dE,f,o,n,bc,bd)
a=m.M
dF=m.ExcPending
if dF!=0{goto e
}
dG= *_i32(a,uint32(l1)+uint32(_consts[254]))
dH=int32(*_u8(a,uint32(dG)+140))
if dH&8!=0{goto L
}
be=3
M:if C==0{goto N
}
x=base.I64_extend_i32_u(C)
aQ=base.F64_convert_i32_s(bc*bd)
aR=base.F64_div(base.F64_convert_i32_u(C),aQ)
dJ= *_i32(a,uint32(ak)+68)
dK=int32(*_i16(a,uint32(dJ)+2))
bf=dK>>(uint(be)%32)
de=base.F64_convert_i32_u(bf)
if 1<bf{goto O
}
df=float64(1)
P:dg=Fn37884(m,base.F64_div(aR,df))
a=m.M
bg=b+144
dL=int32(*_u8(a,uint32(f)+uint32(_consts[255])))
dh=float64(-14.999999)
if base.F64_gt(dg,dh)!=0{goto Q
}
aS=dh
R:di=float64(15.999999)
if base.F64_lt(aS,di)!=0{goto S
}
dj=di
T:dk=base.F64_add(dj,float64(15.5))
dl=base.F64_add(dk,dk)
bh=base.I32_trunc_sat_f64_s(base.F64_floor(dl))
bi=bh<<3-8
dm=base.F64_sub(dl,base.F64_convert_i32_s(bh))
fB=Fn29534(m,dL*520+bi+25559136,dm)
a=m.M
*_f64(a,uint32(bg))=fB
fC=Fn29534(m,base.F64_gt(aR,float64(16))*520+bi+25561216,dm)
a=m.M
*_f64(a,uint32(bg)+8)=fC
dn=float64(0)
fD= *_f64(a,uint32(b)+144)
do=base.F64_mul(fD,aQ)
if base.F64_lt(do,dn)!=0{goto U
}
dp=do
V:bj=base.I32_trunc_sat_f64_s(base.F64_add(dp,float64(0.5)))
if bj==0{goto W
}
dq=float64(0)
fE= *_f64(a,uint32(b)+152)
dr=base.F64_mul(base.F64_mul(aR,fE),aQ)
if base.F64_lt(dr,dq)!=0{goto X
}
ds=dr
Y:U=base.I64_trunc_sat_f64_s(base.F64_add(ds,float64(0.5)))
V=base.I64_extend_i32_s(bj)
aB=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
dM=base.B2i32(U<<7+(V*aB+256)>>9<x<<11)
if U<<7+(V*aB+256)>>9<x<<11{goto Z
}
co=x<<4
aa:if U<<7+(V*aB+256)>>9<x<<11{goto ab
}
cp=0
ac:aC=co
aD=cp
m: *_i32(a,uint32(l1+dw<<(uint(aU)%32))+uint32(_consts[256]))=C
aV=0
T=T+aD
aA=aA+aC
l=1
goto s
A:aX= *_i32(a,uint32(l1)+uint32(_consts[253]))
if aX<0{a3=o
a4=aX
goto G
}
if A==0{goto b
}
if B==0{goto b
}
*_i32(a,uint32(B))=o
*_i32(a,uint32(A))=n
goto b
B:a0=ah
goto C
D:ai=a0
goto E
H:a7=aj
goto I
J:a9=a7
goto K
e:return
L:dI= *_i32(a,uint32(l1)+uint32(_consts[257]))
be=dI-5
goto M
N:cn=0
aC=cn
aD=cn
goto m
O:df=base.F64_mul(de,de)
goto P
Q:aS=dg
goto R
S:dj=aS
goto T
U:dp=dn
goto V
W:aC=x<<4
aD=0
goto m
X:ds=dq
goto Y
Z:co=U
goto aa
ab:cp=V
goto ac
k:d5= *_i32(a,uint32(l1)+uint32(_consts[258]))
if d5==0{goto n
}
d6=int32(*_u8(a,uint32(l0)+uint32(_consts[259])))
d7=Fn29732(m,l1,l3,b+8,d6)
a=m.M
d8=m.ExcPending
if d8!=0{goto e
}
if d7==0{goto n
}
cq= *_i64(a,uint32(b)+8)
d9=m.G0
i=d9-80
m.G0=i
ea= *_i32(a,uint32(l1)+uint32(_consts[236]))
an= *_i32(a,uint32(ea))
eb=int32(*_u8(a,uint32(l3)+uint32(_consts[246])))
bs=int32(1)<<(uint(eb-4)%32)
if bs!=0{goto ad
}
ae:r=int32(*_u8(a,uint32(l3)+uint32(_consts[260])))
*_u8(a,uint32(an)+149)=uint8(r)
cr=base.I64_extend_i32_u(r)*72340172838076673
*_i64(a,uint32(an)+141)=cr
*_i64(a,uint32(an)+133)=cr
ed=1
*_u8(a,uint32(l2)+32)=uint8(ed)
ee= *_i32(a,uint32(l1)+uint32(_consts[254]))
ef=int32(*_u8(a,uint32(ee)+140))
if ef&8!=0{goto af
}
cs=cq
ag:ct=cs<<4
*_i64(a,uint32(l2)+8)=ct
*_i64(a,uint32(l2)+24)=ct
bu=i+48
bv=i+16
Fn29536(m,l3,l1+240,bu,bv)
a=m.M
eh=Fn29739(m,r)
a=m.M
Fn29725(m,l3,r,0,bu,bv,i+8)
a=m.M
ei= *_i32(a,uint32(i)+8)
ej= *_i32(a,uint32(l1+eh*7552+ei<<3)+uint32(_consts[261]))
ek=int32(*_u8(a,uint32(l3)+uint32(_consts[249])))
bw=r<<2
el= *_i32(a,uint32(bw)+uint32(_consts[262]))
em=int32(*_u8(a,uint32(l3)+uint32(_consts[248])))
en= *_i32(a,uint32(bw)+uint32(_consts[263]))
*_i32(a,uint32(l2))=ej*int32(uint32(ek)>>(uint(el)%32))*int32(uint32(em)>>(uint(en)%32))
m.G0=i+80
ah:if g==0{goto c
}
ax= *_i32(a,uint32(h)+uint32(_consts[251]))
ay= *_i32(a,uint32(h)+uint32(_consts[250]))
if ay<=7{goto ai
}
fh=base.I32_rem_s(ax+1,int32(8))
*_i32(a,uint32(h)+uint32(_consts[251]))=fh
cm=ax
aj:k=h+cm*2120
*_i32(a,uint32(k)+2112)=br
fi= *_i32(a,uint32(l1)+uint32(_consts[236]))
az= *_i32(a,uint32(fi))
fj=int32(*_u8(a,uint32(az)+133))
*_u8(a,uint32(k))=uint8(fj)
fz= *_i64(a,uint32(az)+142)
*_i64(a,uint32(k)+9)=fz
fA= *_i64(a,uint32(az)+134)
*_i64(a,uint32(k)+1)=fA
if D!=0{goto ak
}
al:base.MemoryCopy(m,k+2072,l2,int32(40))
goto c
l:al= -1
goto x
u:bp=bn
goto v
y:d4= *_i32(a,uint32(l1)+uint32(_consts[264]))
base.MemoryCopy(m,d4,q+1041,D)
goto z
a:fl=0
*_u8(a,uint32(l2)+32)=uint8(fl)
aP=9223372036854775807
*_i64(a,uint32(l2)+24)=aP
*_i64(a,uint32(l2)+16)=aP
*_i64(a,uint32(l2)+8)=aP
*_i64(a,uint32(l2))=2147483647
goto c
n:if l4==0{goto a
}
ap=int32(*_u8(a,uint32(l1)+uint32(_consts[265])))
if l4==9223372036854775807{W=l4
goto o
}
if ap==0{W=l4
goto o
}
cu=l4>>3
if cu<l4^9223372036854775807{goto am
}
cv=0
an:W=cv+l4
o:F=l1+240
eo= *_i32(a,uint32(F)+76)
bx=int32(*_u8(a,uint32(l3)+uint32(_consts[266])))
if bx!=0{goto ao
}
ap:by=int32(*_u8(a,uint32(l3)+uint32(_consts[267])))
if by!=0{goto aq
}
ar:d=int32(*_u8(a,uint32(l3)+uint32(_consts[244])))
bz=0
bA=base.B2i32(d==bz)
if bA==bz{goto as
}
at:bB=l1+224
e=int32(*_u8(a,uint32(l3)+uint32(_consts[241])))
bC=0
bD=base.B2i32(e==bC)
if bD==bC{goto au
}
av:j=l2+8
bE=l0+384152
es=int32(*_u8(a,uint32(l1)+uint32(_consts[265])))
G=2
if es==G{H=G
goto g
}
et= *_i32(a,uint32(l0)+uint32(_consts[268]))
if et!=0{goto aw
}
ax:if d==e{goto ay
}
bF=844
az:eu= *_i32(a,uint32(bE+bF))
H=eu
g:bG=0
bH= *_i32(a,uint32(l1)+uint32(_consts[269]))
bI= *_i32(a,uint32(l1)+uint32(_consts[270]))
if bI!=0{goto aA
}
bJ=bG
aB:if bH!=0{goto aC
}
bK=bG
aD:ex=1
*_u8(a,uint32(l2)+32)=uint8(ex)
bL=l1+31800
bM=bL+(bK+bJ)<<3
aq= *_i32(a,uint32(bM))
X=int64(*_i32(a,uint32(bM)+4))
cw=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
Y=0
*_i64(a,uint32(j))=Y
*_i64(a,uint32(j)+8)=Y
*_i64(a,uint32(j)+16)=Y
*_i64(a,uint32(l2))=Y
ar=int32(*_u8(a,uint32(l3)+uint32(_consts[260])))
bN=ar<<2
bO= *_i32(a,uint32(bN)+uint32(_consts[271]))
bP= *_i32(a,uint32(bN)+uint32(_consts[272]))
cx=256
cy=9
s=0
aE=(cw*X+cx)>>(uint(cy)%64)
aF=(cw*base.I64_extend_i32_s(aq)+cx)>>(uint(cy)%64)
bQ=s
bR=s
t=s
I=s
Z=R
aa=R
aE:bS=int32(*_u8(a,uint32(l3)+uint32(_consts[248])))
bT= *_i32(a,uint32(l1)+uint32(_consts[273]))
if bT<0{goto aF
}
bU=bS
aG:if I<bU>>2{goto aH
}
if t==2147483647{goto a
}
as=base.B2i32(aE<=aF)
*_u8(a,uint32(l2)+32)=uint8(as)
if ap==0{av=as
aw=t
ag=Z
aL=aa
goto h
}
eJ= *_i32(a,uint32(l0)+uint32(_consts[274]))
if eJ==0{av=as
aw=t
ag=Z
aL=aa
goto h
}
if l4<0{goto aI
}
y=0
*_i64(a,uint32(j))=y
*_i64(a,uint32(l2))=y
*_i64(a,uint32(j)+8)=y
*_i64(a,uint32(j)+16)=y
eK=1
*_u8(a,uint32(l2)+32)=uint8(eK)
eL= *_i32(a,uint32(l1)+uint32(_consts[236]))
eM= *_i32(a,uint32(eL))
eN=int32(*_u16(a,uint32(eM)+155))
v=2
eO= *_i32(a,uint32(l1+eN&7<<(uint(v)%32))+uint32(_consts[275]))
eP=int32(*_u8(a,uint32(l1)+uint32(_consts[265])))
if eP==v{N=v
goto i
}
eQ= *_i32(a,uint32(l0)+uint32(_consts[268]))
if eQ!=0{goto aJ
}
aK:if d==e{goto aL
}
b2=844
aM:eR= *_i32(a,uint32(bE+b2))
N=eR
i:eS= *_i32(a,uint32(F)+76)
b3=int32(*_u8(a,uint32(l3)+uint32(_consts[266])))
if b3!=0{goto aN
}
aO:b4=int32(*_u8(a,uint32(l3)+uint32(_consts[267])))
if b4!=0{goto aP
}
aQ:if bA==0{goto aR
}
aS:if bD==0{goto aT
}
aU:b5=0
if eO!=0{goto aV
}
at=ar
aW:b6=at<<2
b7= *_i32(a,uint32(b6)+uint32(_consts[271]))
b8= *_i32(a,uint32(b6)+uint32(_consts[272]))
au=b+152
cP=y
b9=b5
O=0
aX:if e<=O{goto aY
}
P=0
ad=cP
Q=b9
aZ:if P<d{goto a0
}
cP=ad
b9=Q
O=O+b8
goto aX
ad:ec= *_i32(a,uint32(l1)+uint32(_consts[264]))
base.MemoryFill(m,ec,int32(0),bs)
goto ae
af:ao=1
eg= *_i32(a,uint32(l1)+uint32(_consts[257]))
bt=eg<<(uint(ao)%32)-16
cs=(cq+base.I64_extend_i32_u(int32(uint32(ao<<(uint(bt)%32))>>(uint(ao)%32))))>>(uint(base.I64_extend_i32_u(bt))%64)
goto ag
am:cv=cu
goto an
ao:ep= *_i32(a,uint32(F)+72)
base.MemoryCopy(m,b+112,ep,bx)
goto ap
aq:base.MemoryCopy(m,b+80,eo,by)
goto ar
as:eq= *_i32(a,uint32(l1)+uint32(_consts[276]))
base.MemoryCopy(m,b+48,eq,d)
goto at
au:er= *_i32(a,uint32(l1)+uint32(_consts[277]))
base.MemoryCopy(m,b+16,er,e)
goto av
aw:if 16<uint32(d){H=G
goto g
}
if 16<uint32(e){H=G
goto g
}
goto ax
ay:bF=840
goto az
aA:ev=int32(*_u8(a,uint32(bI)+132))
bJ=ev
goto aB
aC:ew=int32(*_u8(a,uint32(bH)+132))
bK=ew
goto aD
j:if aO==9223372036854775807{goto a
}
goto ah
p:ff=0
*_u8(a,uint32(l2)+32)=uint8(ff)
aN=9223372036854775807
*_i64(a,uint32(l2)+24)=aN
*_i64(a,uint32(l2)+16)=aN
*_i64(a,uint32(l2)+8)=aN
*_i64(a,uint32(l2))=2147483647
goto a
aF:ey= *_i32(a,uint32(bB)+24)
bU=bT>>(uint(ey+3)%32)+bS
goto aG
aH:J=0
ab=aE
ac=aF
K=bQ
L=bR
bV=t
cz=Z
cA=aa
a1:bW=int32(*_u8(a,uint32(l3)+uint32(_consts[249])))
bX= *_i32(a,uint32(l1)+uint32(_consts[278]))
if bX<0{goto a2
}
bY=bW
a3:if J<bY>>2{goto a4
}
aE=ab
aF=ac
bQ=K
bR=L
t=bV
I=I+bP
Z=cz
aa=cA
goto aE
a2:ez= *_i32(a,uint32(bB)+20)
bY=bX>>(uint(ez+3)%32)+bW
goto a3
a4: *_i32(a,uint32(b)+288)=1
cB=9223372036854775807
if ab<ac{goto a5
}
cC=ac
a6:if W==9223372036854775807{goto a7
}
cD=W-cC
a8:Fn29735(m,l0,l1,I,J,K,ar,H,l3,b+112,b+80,b+48,b+16,b+144,cB,cD,b+288,base.B2i32(ap!=s),L)
a=m.M
eA=m.ExcPending
if eA!=0{goto e
}
eB= *_i32(a,uint32(b)+288)
if eB==0{goto p
}
eC= *_i32(a,uint32(b)+144)
if eC==2147483647{goto p
}
u=b+144
bZ= *_i32(a,uint32(l2))
if bZ!=2147483647{goto a9
}
ba:eD=0
*_u8(a,uint32(l2)+32)=uint8(eD)
aG=9223372036854775807
*_i64(a,uint32(l2)+24)=aG
*_i64(a,uint32(l2)+16)=aG
*_i64(a,uint32(l2)+8)=aG
*_i64(a,uint32(l2))=2147483647
bb:cJ= *_i64(a,uint32(l2)+24)
cK=7
cL=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
cM=256
cN=9
cO= *_i64(a,uint32(l2)+8)
b1= *_i32(a,uint32(l2))
J=J+bO
ab=cJ<<(uint(cK)%64)+(cL*X+cM)>>(uint(cN)%64)
ac=cO<<(uint(cK)%64)+(base.I64_extend_i32_s(b1+aq)*cL+cM)>>(uint(cN)%64)
K=K+bO*bP
L=L+1
bV=b1
cz=cJ
cA=cO
goto a1
a5:cC=ab
goto a6
a7:cD=cB
goto a8
bc:cE=2147483647
cF=base.I64_extend_i32_s(b0)+base.I64_extend_i32_s(bZ)
if cE<=cF{goto bd
}
cG=cF
be: *_u32(a,uint32(l2))=uint32(cG)
eE= *_i32(a,uint32(l2)+4)
if eE==0{goto bf
}
bg:fq= *_i64(a,uint32(l2)+8)
fr= *_i64(a,uint32(u)+8)
*_i64(a,uint32(l2)+8)=fq+fr
cH= *_i64(a,uint32(l2)+24)
if cH==9223372036854775807{goto q
}
cI= *_i64(a,uint32(u)+24)
if cI==9223372036854775807{goto q
}
*_i64(a,uint32(l2)+24)=cH+cI
q:eG=int32(*_u8(a,uint32(l2)+32))
eH=int32(*_u8(a,uint32(u)+32))
eI=eG&eH
*_u8(a,uint32(l2)+32)=uint8(eI)
goto bb
a9:b0= *_i32(a,uint32(u))
if b0!=2147483647{goto bc
}
goto ba
bd:cG=cE
goto be
bf:eF= *_i32(a,uint32(u)+4)
*_i32(a,uint32(l2)+4)=eF
goto bg
h:if av&255!=0{goto bh
}
db=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
aM=aL<<7+(db*base.I64_extend_i32_s(aw+aq)+256)>>9
fb= *_i32(a,uint32(l1)+uint32(_consts[236]))
fc= *_i32(a,uint32(fb))
fd=int32(*_u16(a,uint32(fc)+155))
fe= *_i32(a,uint32(l1+fd&7<<2)+uint32(_consts[275]))
if fe!=0{aO=aM
goto j
}
dc=ag<<7+(db*X+256)>>9
if aM<dc{goto bi
}
dd=dc
bj:aO=dd
goto j
aI:aH=9223372036854775807
*_i64(a,uint32(l2)+24)=aH
*_i64(a,uint32(l2)+16)=aH
*_i64(a,uint32(l2)+8)=aH
*_i32(a,uint32(l2))=2147483647
goto a
aJ:if 16<uint32(d){N=v
goto i
}
if 16<uint32(e){N=v
goto i
}
goto aK
aL:b2=840
goto aM
aN:eT= *_i32(a,uint32(F)+72)
base.MemoryCopy(m,b+288,eT,b3)
goto aO
aP:base.MemoryCopy(m,b+256,eS,b4)
goto aQ
aR:eU= *_i32(a,uint32(l1)+uint32(_consts[276]))
base.MemoryCopy(m,b+224,eU,d)
goto aS
aT:eV= *_i32(a,uint32(l1)+uint32(_consts[277]))
base.MemoryCopy(m,b+192,eV,e)
goto aU
aV:at=b5
goto aW
aY:c2=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
cd=0
ce= *_i32(a,uint32(l1)+uint32(_consts[269]))
cf= *_i32(a,uint32(l1)+uint32(_consts[270]))
if cf!=0{goto bk
}
cg=cd
bl:if ce!=0{goto bm
}
ch=cd
bn:ci=bL+(ch+cg)<<3
fx=int64(*_i32(a,uint32(ci)+4))
c3=256
c4=9
af= *_i64(a,uint32(l2)+24)
c5=7
c6=(c2*fx+c3)>>(uint(c4)%64)+af<<(uint(c5)%64)
c7= *_i64(a,uint32(l2)+8)
cj= *_i32(a,uint32(l2))
e7= *_i32(a,uint32(ci))
c8=c7<<(uint(c5)%64)+(base.I64_extend_i32_s(cj+e7)*c2+c3)>>(uint(c4)%64)
if c6<c8{goto bo
}
cl=cj
c9=c7
da=c8
bp:if da<=l4{goto bq
}
fa=int32(*_u8(a,uint32(l2)+32))
av=fa
aw=cl
ag=af
aL=c9
goto h
br:e4=0
*_u8(a,uint32(l2)+32)=uint8(e4)
aJ=9223372036854775807
*_i64(a,uint32(l2)+24)=aJ
*_i64(a,uint32(l2)+16)=aJ
*_i64(a,uint32(l2)+8)=aJ
*_i64(a,uint32(l2))=2147483647
goto a
a0:ae=0
*_i64(a,uint32(au))=ae
*_i64(a,uint32(au)+8)=ae
*_i64(a,uint32(au)+16)=ae
*_i64(a,uint32(b)+144)=ae
eW=1
*_u8(a,uint32(b)+176)=uint8(eW)
Fn29736(m,l0,l1,O,P,Q,at,l3,N,b+288,b+256,b+224,b+192,l4-ad,b+144)
a=m.M
eX=m.ExcPending
if eX!=0{goto e
}
ca= *_i32(a,uint32(b)+144)
if ca==2147483647{goto br
}
w=b+144
cb= *_i32(a,uint32(l2))
if cb!=2147483647{goto bs
}
bt:eY=0
*_u8(a,uint32(l2)+32)=uint8(eY)
aI=9223372036854775807
*_i64(a,uint32(l2)+24)=aI
*_i64(a,uint32(l2)+16)=aI
*_i64(a,uint32(l2)+8)=aI
*_i64(a,uint32(l2))=2147483647
bu:fu= *_i64(a,uint32(b)+152)
cV=7
cW=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
cX=256
cY=9
cZ=fu<<(uint(cV)%64)+(cW*base.I64_extend_i32_s(ca)+cX)>>(uint(cY)%64)
fv= *_i64(a,uint32(b)+168)
fw=int64(*_i32(a,uint32(b)+148))
c0=fv<<(uint(cV)%64)+(fw*cW+cX)>>(uint(cY)%64)
if cZ<c0{goto bv
}
c1=c0
bw:P=P+b7
ad=c1+ad
Q=Q+b7*b8
goto aZ
bx:cQ=2147483647
cR=base.I64_extend_i32_s(cc)+base.I64_extend_i32_s(cb)
if cQ<=cR{goto by
}
cS=cR
bz: *_u32(a,uint32(l2))=uint32(cS)
eZ= *_i32(a,uint32(l2)+4)
if eZ==0{goto bA
}
bB:fs= *_i64(a,uint32(l2)+8)
ft= *_i64(a,uint32(w)+8)
*_i64(a,uint32(l2)+8)=fs+ft
cT= *_i64(a,uint32(l2)+24)
if cT==9223372036854775807{goto r
}
cU= *_i64(a,uint32(w)+24)
if cU==9223372036854775807{goto r
}
*_i64(a,uint32(l2)+24)=cT+cU
r:e1=int32(*_u8(a,uint32(l2)+32))
e2=int32(*_u8(a,uint32(w)+32))
e3=e1&e2
*_u8(a,uint32(l2)+32)=uint8(e3)
goto bu
bs:cc= *_i32(a,uint32(w))
if cc!=2147483647{goto bx
}
goto bt
by:cS=cQ
goto bz
bA:e0= *_i32(a,uint32(w)+4)
*_i32(a,uint32(l2)+4)=e0
goto bB
bv:c1=cZ
goto bw
bk:e5=int32(*_u8(a,uint32(cf)+132))
cg=e5
goto bl
bm:e6=int32(*_u8(a,uint32(ce)+132))
ch=e6
goto bn
bo:e8=1
*_u8(a,uint32(l2)+32)=uint8(e8)
*_i64(a,uint32(l2)+8)=af
ck=0
*_i32(a,uint32(l2))=ck
cl=ck
c9=af
da=c6
goto bp
bq:e9=0
*_u8(a,uint32(l2)+32)=uint8(e9)
aK=9223372036854775807
*_i64(a,uint32(l2)+24)=aK
*_i64(a,uint32(l2)+16)=aK
*_i64(a,uint32(l2)+8)=aK
*_i64(a,uint32(l2))=2147483647
goto a
bh:fy=int64(*_i32(a,uint32(l1)+uint32(_consts[238])))
aO=ag<<7+(fy*X+256)>>9
goto j
bi:dd=aM
goto bj
ai: *_i32(a,uint32(h)+uint32(_consts[250]))=ay+1
fg=base.I32_rem_s(ax+ay,int32(8))
cm=fg
goto aj
ak:fk= *_i32(a,uint32(l1)+uint32(_consts[264]))
base.MemoryCopy(m,k+1041,fk,D)
goto al
}
func Fn31734(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c0,c1,c2,b,c3,c4,c5,c6,c7,aY,c8,aZ,o,d,G,a0 int32
var H,I,J,K,a1,L,a2,N,a3,a4,a5,a6,x,a7,a8,a9 int32
var ba,c9,bb,O,bc,p,da,P,c,db,dc,dd,de,df,dg,dh int32
var di,bd,dj,be,q,e,Q,bf,R,S,T,U,bg,V,bh,W int32
var bi,bj,bk,bl,y,bm,bn,bo,bp,dk,bq,X,dl,dm,dn,do int32
var dp,dq,dr,ds,dt,du,br,dv,bs,r,f,Y,bt,Z,aa,ab int32
var ac,bu,ad,bv,ae,bw,bx,by,bz,z,bA,bB,bC,bD,dw,bE int32
var af,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,bF,dI,bG,s int32
var g,ag,bH,ah,ai,aj,ak,bI,al,bJ,am,bK,bL,bM,bN,A int32
var bO,bP,bQ,bR,dJ,bS,an,dK,dL,dM,bT,t,h,ao,bU,ap int32
var aq,ar,as,bV,at,bW,au,bX,bY,bZ,b0,B,b1,b2,b3,b4 int32
var dN,b5,dO,av,aw,dP,b6,dQ,dR,dS,dT,ax,b7,dU,b8,b9 int32
var ay,ca,dV,dW,dX,dY,cb,cc,dZ,az,cd,d0,ce,d1,i,j int32
var d2,d3,d4,cf,d5,cg,u,k,aA,ch,aB,aC,aD,aE,ci,aF int32
var cj,aG,ck,cl,cm,cn,C,co,cp,cq,cr,d6,cs,aH,d7,d8 int32
var d9,ct,cu,cv,cw,cx,ea,cy,v,l,aI,cz,aJ,aK,aL,aM int32
var cA,aN,cB,aO,cC,cD,cE,cF,D,cG,cH,cI,cJ,eb,cK,ec int32
var cL,aP,ed,E,ee,ef,eg,eh,ei,ej,ek,el,cM,em,cN,w int32
var n,aQ,cO,aR,aS,aT,aU,cP,aV,cQ,aW,cR,cS,cT,cU,F int32
var cV,cW,cX,cY,en,cZ,aX,eo,ep,eq int32
c0=m.G0
c1=m.G4
if c0-c1<65536{goto f
}
c2=m.G0
b=c2-16
m.G0=b
c3= *_i32(a,uint32(l3))
if 0<c3{goto d
}
if 24<=uint32(l1){goto g
}
c4=int32(*_u8(a,uint32(l0)+140))
if c4&8!=0{goto h
}
i: *_i32(a,uint32(l0)+88)=0
aY=int32(*_u8(a,uint32(l0)+124))
if aY==127{goto j
}
O=aY
k: *_u8(a,uint32(l0)+121)=uint8(O)
bc=1
p=O+bc
*_u8(a,uint32(l0)+124)=uint8(p)
da=int32(*_u8(a,uint32(l0)+140))
P=da& -12
*_u8(a,uint32(l0)+140)=uint8(P)
c=l0+100
switch l1-bc{case 0,18:goto l
case 1:goto e
case 2,3:goto m
default:case 7:goto n
case 16:goto o
}
p:ee= *_i32(a,uint32(l0))
ef= *_i32(a,uint32(ee)+72)
eg=m.T0[ef].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=int32(*_u8(a,uint32(l0)+140))
if ei&8!=0{goto q
}
r: *_i32(a,uint32(l0+4+l1<<2))=eg
cM=int32(*_u8(a,uint32(l0)+124))
if cM==127{goto s
}
aX=cM
t:eo=aX+1
*_u8(a,uint32(l0)+124)=uint8(eo)
*_u8(a,uint32(l1+c))=uint8(aX)
ep=int32(*_u8(a,uint32(l0)+140))
eq=ep&244
*_u8(a,uint32(l0)+140)=uint8(eq)
d:m.G0=b+16
return
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l3))=1
goto d
h: *_i32(a,uint32(b)+12)=0
c5= *_i32(a,uint32(l0))
c6= *_i32(a,uint32(c5)+128)
m.T0[c6].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
c7=m.ExcPending
if c7==0{goto i
}
a:return
j:c8=1
*_u8(a,uint32(l0)+124)=uint8(c8)
aZ=0
u:o=int32(*_i8(a,uint32(l0)+124))
d=0
G=127
a0= -1
v:H=l0+d
I=int32(*_i8(a,uint32(H+102)))
J=int32(*_i8(a,uint32(H+101)))
K=int32(*_i8(a,uint32(H+100)))
a1=base.B2i32(o<K)&base.B2i32(K<G)
if a1!=0{goto w
}
L=G
x:a2=base.B2i32(o<J)&base.B2i32(J<L)
if a2!=0{goto y
}
N=L
z:a3=base.B2i32(o<I)&base.B2i32(I<N)
if a3!=0{goto A
}
a4=N
B:if a1!=0{goto C
}
a5=a0
D:if a2!=0{goto E
}
a6=a5
F:if a3!=0{goto G
}
x=a6
H:a7=d+3
if a7!=24{d=a7
G=a4
a0=x
goto v
}
if x<0{bb=o
goto I
}
a8=1
a9=o+a8
*_u8(a,uint32(l0)+124)=uint8(a9)
*_u8(a,uint32(x+(l0+100)))=uint8(a9)
ba=aZ+a8
if ba!=24{aZ=ba
goto u
}
c9=int32(*_u8(a,uint32(l0)+124))
bb=c9
I:O=bb+1
goto k
w:L=K
goto x
y:N=J
goto z
A:a4=I
goto B
C:a5=d
goto D
E:a6=d+1
goto F
G:x=d+2
goto H
c: *_u8(a,uint32(l0)+140)=uint8(E)
goto p
m:d9=int32(*_u16(a,uint32(l0)+141))
ct=int32(uint32(d9)>>3)&15
if l2!=0{goto J
}
cx=ct
K: *_i32(a,uint32(l0)+32)=cx
if p&255==127{goto L
}
cL=P
aP=p
M: *_u8(a,uint32(l0)+107)=uint8(aP)
ed=aP+1
*_u8(a,uint32(l0)+124)=uint8(ed)
E=cL
goto c
n: *_i32(a,uint32(l0)+24)=1
if p&255==127{goto N
}
av=P
aw=p
O: *_u8(a,uint32(l0)+140)=uint8(av)
*_u8(a,uint32(l0)+105)=uint8(aw)
dP=aw+1
*_u8(a,uint32(l0)+124)=uint8(dP)
b6=0
dQ= *_i32(a,uint32(l3))
if b6<dQ{i=av
j=b6
goto b
}
dR= *_i32(a,uint32(l0))
dS= *_i32(a,uint32(dR)+124)
m.T0[dS].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
ax=int32(*_u8(a,uint32(l0)+140))
b7=0
dU= *_i32(a,uint32(l3))
if b7<dU{i=ax
j=b7
goto b
}
if ax&20==4{goto P
}
b8= -12
Q:b9=b8&ax
ay=b9|1
*_u8(a,uint32(l0)+140)=uint8(ay)
ca=0
dV= *_i32(a,uint32(l3))
if ca<dV{i=ay
j=ca
goto b
}
if b9&2==0{goto R
}
ce=ay
S:d1= *_i32(a,uint32(l0)+32)
i=ce
j=d1
b:if i&8!=0{goto T
}
U: *_i32(a,uint32(l0)+32)=j
cf=int32(*_u8(a,uint32(l0)+124))
if cf==127{goto V
}
aH=cf
W: *_u8(a,uint32(l0)+107)=uint8(aH)
d7=aH+1
*_u8(a,uint32(l0)+124)=uint8(d7)
d8=int32(*_u8(a,uint32(l0)+140))
E=d8& -12
goto c
e:dA= *_i32(a,uint32(l0))
dB= *_i32(a,uint32(dA)+72)
dC=m.T0[dB].(func(*base.Module,int32,int32)int32)(m,l0,5)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE=int32(*_u8(a,uint32(l0)+140))
if dE&8!=0{goto X
}
Y: *_i32(a,uint32(l0)+24)=dC
bF=int32(*_u8(a,uint32(l0)+124))
if bF==127{goto Z
}
an=bF
aa: *_u8(a,uint32(l0)+105)=uint8(an)
dK=an+1
*_u8(a,uint32(l0)+124)=uint8(dK)
dL=int32(*_u8(a,uint32(l0)+140))
E=dL& -12
goto c
o:dn= *_i32(a,uint32(l0))
do= *_i32(a,uint32(dn)+72)
dp=m.T0[do].(func(*base.Module,int32,int32)int32)(m,l0,3)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr=int32(*_u8(a,uint32(l0)+140))
if dr&8!=0{goto ab
}
ac: *_i32(a,uint32(l0)+16)=dp
br=int32(*_u8(a,uint32(l0)+124))
if br==127{goto ad
}
af=br
ae: *_u8(a,uint32(l0)+103)=uint8(af)
dx=af+1
*_u8(a,uint32(l0)+124)=uint8(dx)
dy=int32(*_u8(a,uint32(l0)+140))
dz=dy&244
*_u8(a,uint32(l0)+140)=uint8(dz)
goto e
l:db= *_i32(a,uint32(l0))
dc= *_i32(a,uint32(db)+72)
dd=m.T0[dc].(func(*base.Module,int32,int32)int32)(m,l0,6)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df=int32(*_u8(a,uint32(l0)+140))
if df&8!=0{goto af
}
ag: *_i32(a,uint32(l0)+28)=dd
bd=int32(*_u8(a,uint32(l0)+124))
if bd==127{goto ah
}
X=bd
ai: *_u8(a,uint32(l0)+106)=uint8(X)
dl=X+1
*_u8(a,uint32(l0)+124)=uint8(dl)
dm=int32(*_u8(a,uint32(l0)+140))
E=dm& -12
goto c
af: *_i32(a,uint32(b)+12)=0
dg= *_i32(a,uint32(l0))
dh= *_i32(a,uint32(dg)+128)
m.T0[dh].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto ag
ah:dj=1
*_u8(a,uint32(l0)+124)=uint8(dj)
be=0
aj:q=int32(*_i8(a,uint32(l0)+124))
e=0
Q=127
bf= -1
ak:R=l0+e
S=int32(*_i8(a,uint32(R+102)))
T=int32(*_i8(a,uint32(R+101)))
U=int32(*_i8(a,uint32(R+100)))
bg=base.B2i32(q<U)&base.B2i32(U<Q)
if bg!=0{goto al
}
V=Q
am:bh=base.B2i32(q<T)&base.B2i32(T<V)
if bh!=0{goto an
}
W=V
ao:bi=base.B2i32(q<S)&base.B2i32(S<W)
if bi!=0{goto ap
}
bj=W
aq:if bg!=0{goto ar
}
bk=bf
as:if bh!=0{goto at
}
bl=bk
au:if bi!=0{goto av
}
y=bl
aw:bm=e+3
if bm!=24{e=bm
Q=bj
bf=y
goto ak
}
if y<0{bq=q
goto ax
}
bn=1
bo=q+bn
*_u8(a,uint32(l0)+124)=uint8(bo)
*_u8(a,uint32(y+c))=uint8(bo)
bp=be+bn
if bp!=24{be=bp
goto aj
}
dk=int32(*_u8(a,uint32(l0)+124))
bq=dk
ax:X=bq+1
goto ai
al:V=U
goto am
an:W=T
goto ao
ap:bj=S
goto aq
ar:bk=e
goto as
at:bl=e+1
goto au
av:y=e+2
goto aw
ab: *_i32(a,uint32(b)+12)=0
ds= *_i32(a,uint32(l0))
dt= *_i32(a,uint32(ds)+128)
m.T0[dt].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
goto ac
ad:dv=1
*_u8(a,uint32(l0)+124)=uint8(dv)
bs=0
ay:r=int32(*_i8(a,uint32(l0)+124))
f=0
Y=127
bt= -1
az:Z=l0+f
aa=int32(*_i8(a,uint32(Z+102)))
ab=int32(*_i8(a,uint32(Z+101)))
ac=int32(*_i8(a,uint32(Z+100)))
bu=base.B2i32(r<ac)&base.B2i32(ac<Y)
if bu!=0{goto aA
}
ad=Y
aB:bv=base.B2i32(r<ab)&base.B2i32(ab<ad)
if bv!=0{goto aC
}
ae=ad
aD:bw=base.B2i32(r<aa)&base.B2i32(aa<ae)
if bw!=0{goto aE
}
bx=ae
aF:if bu!=0{goto aG
}
by=bt
aH:if bv!=0{goto aI
}
bz=by
aJ:if bw!=0{goto aK
}
z=bz
aL:bA=f+3
if bA!=24{f=bA
Y=bx
bt=z
goto az
}
if z<0{bE=r
goto aM
}
bB=1
bC=r+bB
*_u8(a,uint32(l0)+124)=uint8(bC)
*_u8(a,uint32(z+c))=uint8(bC)
bD=bs+bB
if bD!=24{bs=bD
goto ay
}
dw=int32(*_u8(a,uint32(l0)+124))
bE=dw
aM:af=bE+1
goto ae
aA:ad=ac
goto aB
aC:ae=ab
goto aD
aE:bx=aa
goto aF
aG:by=f
goto aH
aI:bz=f+1
goto aJ
aK:z=f+2
goto aL
X: *_i32(a,uint32(b)+12)=0
dF= *_i32(a,uint32(l0))
dG= *_i32(a,uint32(dF)+128)
m.T0[dG].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto Y
Z:dI=1
*_u8(a,uint32(l0)+124)=uint8(dI)
bG=0
aN:s=int32(*_i8(a,uint32(l0)+124))
g=0
ag=127
bH= -1
aO:ah=l0+g
ai=int32(*_i8(a,uint32(ah+102)))
aj=int32(*_i8(a,uint32(ah+101)))
ak=int32(*_i8(a,uint32(ah+100)))
bI=base.B2i32(s<ak)&base.B2i32(ak<ag)
if bI!=0{goto aP
}
al=ag
aQ:bJ=base.B2i32(s<aj)&base.B2i32(aj<al)
if bJ!=0{goto aR
}
am=al
aS:bK=base.B2i32(s<ai)&base.B2i32(ai<am)
if bK!=0{goto aT
}
bL=am
aU:if bI!=0{goto aV
}
bM=bH
aW:if bJ!=0{goto aX
}
bN=bM
aY:if bK!=0{goto aZ
}
A=bN
a0:bO=g+3
if bO!=24{g=bO
ag=bL
bH=A
goto aO
}
if A<0{bS=s
goto a1
}
bP=1
bQ=s+bP
*_u8(a,uint32(l0)+124)=uint8(bQ)
*_u8(a,uint32(A+c))=uint8(bQ)
bR=bG+bP
if bR!=24{bG=bR
goto aN
}
dJ=int32(*_u8(a,uint32(l0)+124))
bS=dJ
a1:an=bS+1
goto aa
aP:al=ak
goto aQ
aR:am=aj
goto aS
aT:bL=ai
goto aU
aV:bM=g
goto aW
aX:bN=g+1
goto aY
aZ:A=g+2
goto a0
N:dM=1
*_u8(a,uint32(l0)+124)=uint8(dM)
bT=0
a2:t=int32(*_i8(a,uint32(l0)+124))
h=0
ao=127
bU= -1
a3:ap=l0+h
aq=int32(*_i8(a,uint32(ap+102)))
ar=int32(*_i8(a,uint32(ap+101)))
as=int32(*_i8(a,uint32(ap+100)))
bV=base.B2i32(t<as)&base.B2i32(as<ao)
if bV!=0{goto a4
}
at=ao
a5:bW=base.B2i32(t<ar)&base.B2i32(ar<at)
if bW!=0{goto a6
}
au=at
a7:bX=base.B2i32(t<aq)&base.B2i32(aq<au)
if bX!=0{goto a8
}
bY=au
a9:if bV!=0{goto ba
}
bZ=bU
bb:if bW!=0{goto bc
}
b0=bZ
bd:if bX!=0{goto be
}
B=b0
bf:b1=h+3
if b1!=24{h=b1
ao=bY
bU=B
goto a3
}
if B<0{b5=t
goto bg
}
b2=1
b3=t+b2
*_u8(a,uint32(l0)+124)=uint8(b3)
*_u8(a,uint32(B+c))=uint8(b3)
b4=bT+b2
if b4!=24{bT=b4
goto a2
}
dN=int32(*_u8(a,uint32(l0)+124))
b5=dN
bg:dO=int32(*_u8(a,uint32(l0)+140))
av=dO& -12
aw=b5+1
goto O
a4:at=as
goto a5
a6:au=ar
goto a7
a8:bY=aq
goto a9
ba:bZ=h
goto bb
bc:b0=h+1
goto bd
be:B=h+2
goto bf
P:b8= -10
goto Q
R:dW= *_i32(a,uint32(l0))
dX= *_i32(a,uint32(dW)+128)
m.T0[dX].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
cb=int32(*_u8(a,uint32(l0)+140))
cc=0
dZ= *_i32(a,uint32(l3))
if cc<dZ{i=cb
j=cc
goto b
}
az=cb|6
*_u8(a,uint32(l0)+140)=uint8(az)
cd=0
d0= *_i32(a,uint32(l3))
if cd<d0{i=az
j=cd
goto b
}
ce=az
goto S
T: *_i32(a,uint32(b)+12)=0
d2= *_i32(a,uint32(l0))
d3= *_i32(a,uint32(d2)+128)
m.T0[d3].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto U
V:d5=1
*_u8(a,uint32(l0)+124)=uint8(d5)
cg=0
bh:u=int32(*_i8(a,uint32(l0)+124))
k=0
aA=127
ch= -1
bi:aB=l0+k
aC=int32(*_i8(a,uint32(aB+102)))
aD=int32(*_i8(a,uint32(aB+101)))
aE=int32(*_i8(a,uint32(aB+100)))
ci=base.B2i32(u<aE)&base.B2i32(aE<aA)
if ci!=0{goto bj
}
aF=aA
bk:cj=base.B2i32(u<aD)&base.B2i32(aD<aF)
if cj!=0{goto bl
}
aG=aF
bm:ck=base.B2i32(u<aC)&base.B2i32(aC<aG)
if ck!=0{goto bn
}
cl=aG
bo:if ci!=0{goto bp
}
cm=ch
bq:if cj!=0{goto br
}
cn=cm
bs:if ck!=0{goto bt
}
C=cn
bu:co=k+3
if co!=24{k=co
aA=cl
ch=C
goto bi
}
if C<0{cs=u
goto bv
}
cp=1
cq=u+cp
*_u8(a,uint32(l0)+124)=uint8(cq)
*_u8(a,uint32(C+c))=uint8(cq)
cr=cg+cp
if cr!=24{cg=cr
goto bh
}
d6=int32(*_u8(a,uint32(l0)+124))
cs=d6
bv:aH=cs+1
goto W
bj:aF=aE
goto bk
bl:aG=aD
goto bm
bn:cl=aC
goto bo
bp:cm=k
goto bq
br:cn=k+1
goto bs
bt:C=k+2
goto bu
J:cu=7
cv=base.I32_rem_u_s(ct+6,cu)
if cv!=0{goto bw
}
cw=cu
bx:cx=cw
goto K
bw:cw=cv
goto bx
L:ea=1
*_u8(a,uint32(l0)+124)=uint8(ea)
cy=0
by:v=int32(*_i8(a,uint32(l0)+124))
l=0
aI=127
cz= -1
bz:aJ=l0+l
aK=int32(*_i8(a,uint32(aJ+102)))
aL=int32(*_i8(a,uint32(aJ+101)))
aM=int32(*_i8(a,uint32(aJ+100)))
cA=base.B2i32(v<aM)&base.B2i32(aM<aI)
if cA!=0{goto bA
}
aN=aI
bB:cB=base.B2i32(v<aL)&base.B2i32(aL<aN)
if cB!=0{goto bC
}
aO=aN
bD:cC=base.B2i32(v<aK)&base.B2i32(aK<aO)
if cC!=0{goto bE
}
cD=aO
bF:if cA!=0{goto bG
}
cE=cz
bH:if cB!=0{goto bI
}
cF=cE
bJ:if cC!=0{goto bK
}
D=cF
bL:cG=l+3
if cG!=24{l=cG
aI=cD
cz=D
goto bz
}
if D<0{cK=v
goto bM
}
cH=1
cI=v+cH
*_u8(a,uint32(l0)+124)=uint8(cI)
*_u8(a,uint32(D+c))=uint8(cI)
cJ=cy+cH
if cJ!=24{cy=cJ
goto by
}
eb=int32(*_u8(a,uint32(l0)+124))
cK=eb
bM:ec=int32(*_u8(a,uint32(l0)+140))
cL=ec& -12
aP=cK+1
goto M
bA:aN=aM
goto bB
bC:aO=aL
goto bD
bE:cD=aK
goto bF
bG:cE=l
goto bH
bI:cF=l+1
goto bJ
bK:D=l+2
goto bL
q: *_i32(a,uint32(b)+12)=0
ej= *_i32(a,uint32(l0))
ek= *_i32(a,uint32(ej)+128)
m.T0[ek].(func(*base.Module,int32,int32))(m,l0,b+12)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto r
s:em=1
*_u8(a,uint32(l0)+124)=uint8(em)
cN=0
bN:w=int32(*_i8(a,uint32(l0)+124))
n=0
aQ=127
cO= -1
bO:aR=l0+n
aS=int32(*_i8(a,uint32(aR+102)))
aT=int32(*_i8(a,uint32(aR+101)))
aU=int32(*_i8(a,uint32(aR+100)))
cP=base.B2i32(w<aU)&base.B2i32(aU<aQ)
if cP!=0{goto bP
}
aV=aQ
bQ:cQ=base.B2i32(w<aT)&base.B2i32(aT<aV)
if cQ!=0{goto bR
}
aW=aV
bS:cR=base.B2i32(w<aS)&base.B2i32(aS<aW)
if cR!=0{goto bT
}
cS=aW
bU:if cP!=0{goto bV
}
cT=cO
bW:if cQ!=0{goto bX
}
cU=cT
bY:if cR!=0{goto bZ
}
F=cU
b0:cV=n+3
if cV!=24{n=cV
aQ=cS
cO=F
goto bO
}
if F<0{cZ=w
goto b1
}
cW=1
cX=w+cW
*_u8(a,uint32(l0)+124)=uint8(cX)
*_u8(a,uint32(F+c))=uint8(cX)
cY=cN+cW
if cY!=24{cN=cY
goto bN
}
en=int32(*_u8(a,uint32(l0)+124))
cZ=en
b1:aX=cZ+1
goto t
bP:aV=aU
goto bQ
bR:aW=aT
goto bS
bT:cS=aS
goto bU
bV:cT=n
goto bW
bX:cU=n+1
goto bY
bZ:F=n+2
goto b0
}
func Fn32407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var n,P,B,as,Q,at,c,R,S,bi,bj,bk,b,bl,C,au int32
var o,T,bm,bn,l,bo,av,aw,ax,D,U,bp,bq,ay,az,h int32
var aA,aB,i,V,W,br,p,X,bs,bt,bu,aC,bv,q,Y,Z int32
var aD,bw,bx,by,aE,aF,aa,bz,r,ab,bA,bB,bC,aG,u,E int32
var bD,s,ac,aH,bE,bF,bG,aI,ad,ae,aJ,aK,aL,F,G,aM int32
var d,e,f,bH,bI,af,v,t,aN,aO,H,aP,aQ,w,x,j int32
var bJ,I,aR,g,aS,aT,bK,bL,bM,J,ag,bN,aU,bO,K,ah int32
var ai,bP,bQ,aV,aW,aj,bR,aX,bS,y,bT,L,bU,aY,aZ,bV int32
var a0,bW,bX,bY,bZ,b0,b1,a1,a2,k,b2,b3,a3,a4,b4,a5 int32
var ak,b5,a6,b6,al,a7,am,an,ao,b7,b8,a8,a9,b9,ap,ca int32
var cb,cc,cd,ce,ba,z,cf,N,cg,bb,bc,ch,bd,ci,cj,ck int32
var cl,cm,be,aq,A,cn,co,cp,cq,cr,bf,cs,ct,bg,O,ar int64
var cu,cv,cw,bh int64
n=base.B2i32(3<uint32(l2))
H:P= *_i32(a,uint32(l0)+8)
B=l1-P
if l1<B{goto I
}
as=B
J:if 0<P{goto K
}
Q=B
L:if B<l1{goto M
}
at=Q
N:if P<0{goto O
}
c=Q
P:R=int32(*_u8(a,uint32(l0)+56))
if R==1{goto Q
}
if 15<uint32(c){b=0
goto g
}
cl= *_i64(a,uint32(l0)+48)
b=base.I32_wrap_i64(int64(uint64(cl)>>(uint(base.I64_extend_i32_u(c<<2))%64)))&15
g:if 0<c{goto s
}
bl=int32(*_u8(a,uint32(l0)+17))
if bl!=0{goto s
}
if l3==0{goto d
}
switch b{case 0,5:goto d
default:}
s:C= *_i32(a,uint32(l0)+12)
if C==0{goto d
}
au=c-1
if c<=au{goto R
}
o=au
S:if R!=0{goto T
}
if 15<uint32(o){l=0
goto h
}
cm= *_i64(a,uint32(l0)+48)
l=base.I32_wrap_i64(int64(uint64(cm)>>(uint(base.I64_extend_i32_u(o<<2))%64)))&15
h:bo=int32(*_u8(a,uint32(l0)+17))
if bo==0{goto U
}
az=c-2
if c<=az{goto V
}
h=az
W:aA=0
aB=C-14
if aB<aA{goto X
}
i=aB
Y:switch l&255{case 0:goto Z
default:case 4:goto aa
case 5:goto ab
case 9:goto ac
}
if l3==0{goto i
}
switch b-2{case 0,5:goto i
default:}
j:ad=1
ae=0
if base.I32_extend8_s(b)<2{goto ad
}
if uint32(b)<5{goto ae
}
if uint32(b)<7{goto af
}
aJ=3
ag:d=aJ
e=ad
f=ae
a:if e==0{goto t
}
if f!=0{goto t
}
bH= *_i32(a,uint32(l0)+12)
if bH-14<=o{goto ah
}
t:Fn32430(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto c
}
goto H
d:return
k:bJ= *_i32(a,uint32(l4))
if 0<bJ{goto d
}
I=int32(*_u8(a,uint32(l0)+16))
aR=0
switch l2{case 0:goto ai
case 1:goto aj
case 2:goto l
case 3:g=aR
goto b
case 4:goto ak
case 5:goto al
case 6:goto am
default:case 8:goto an
case 9:goto ao
case 10:goto ap
}
*_i32(a,uint32(l4))=65809
return
u:w=aP
x=b
j=aQ
goto k
q:w=base.B2i32(b==7)&base.B2i32(H==3)
x=b
j=H
goto k
r:aN=1
if uint32((b-8)&255)<250{aP=aN
aQ=t
goto u
}
aO=2
if b!=aO{H=t
goto q
}
if t!=3{w=aN
x=aO
j=t
goto k
}
H=t
goto q
e:if l3!=0{t=v
goto r
}
aP=base.B2i32(b&1==0)
aQ=v
goto u
v:v=2
goto e
ah:af=0
*_i32(a,uint32(l0)+32)=af
*_i64(a,uint32(l0)+24)=0
*_u8(a,uint32(l0)+17)=uint8(af)
if af<c{v=d
goto e
}
if l3==0{goto d
}
switch b{case 0,5:goto d
default:t=d
goto r
}
I:as= -2147483648
goto J
K:Q=as
goto L
M:at=2147483647
goto N
O:c=at
goto P
Q:S=0
if c<S{b=S
goto g
}
bi= *_i32(a,uint32(l0)+12)
if bi<=c{b=S
goto g
}
bj= *_i32(a,uint32(l0)+48)
bk=int32(*_u8(a,uint32(bj+c)))
b=bk
goto g
R:o= -2147483648
goto S
T:T=0
if o<T{l=T
goto h
}
if C<=o{l=T
goto h
}
bm= *_i32(a,uint32(l0)+48)
bn=int32(*_u8(a,uint32(bm+o)))
l=bn
goto h
U:if l3==0{goto w
}
switch b-2{case 0,5:goto w
default:}
if base.I32_extend8_s(b)<2{goto aq
}
if uint32(b)<5{H=3
goto q
}
if uint32(b)<7{goto ar
}
av=3
as:t=av
goto r
w:if base.I32_extend8_s(l)<5{v=1
goto e
}
aw=3
if l&255!=5{v=aw
goto e
}
ax=c-2
if c<=ax{goto at
}
D=ax
au:if D<0{goto v
}
be=base.I64_extend_i32_u(D)
U=D
aq=be<<2
A=be
av:if R!=0{goto aw
}
if 15<uint64(A){goto x
}
cn= *_i64(a,uint32(l0)+48)
ay=base.I32_wrap_i64(int64(uint64(cn)>>(uint(aq)%64)))&15
ax:if ay&255!=0{v=aw
goto e
}
x:if 0<A{U=U-1
aq=aq-4
A=A-1
goto av
}
goto v
aq:w=1
x=b
j=1
goto k
ar:av=1
goto as
at:D= -2147483648
goto au
aw:if base.I64_extend_i32_s(C)<=A{goto x
}
bp= *_i32(a,uint32(l0)+48)
bq=int32(*_u8(a,uint32(bp+U)))
ay=bq
goto ax
V:h= -2147483648
goto W
X:i=aA
goto Y
y:d=2
e=1
f=n
goto a
z:aM=1
d=aM
e=aM
f=0
goto a
m:d=F
e=G
f=0
goto a
i:aK=1
if base.I32_extend8_s(l)<5{goto ay
}
aL=3
az:F=aL
G=aK
goto m
ac:if l3==0{goto A
}
switch b-2{case 0,5:goto i
default:goto j
case 2,7:goto A
}
ab:if l3==0{goto B
}
switch b-2{case 0,5:goto B
default:goto j
}
aa:if l3==0{goto C
}
switch b-2{case 0,5:goto C
default:goto j
}
Z:if l3==0{goto aA
}
switch b{case 0,5:default:goto j
case 2,7:goto i
}
aA:V=1
W=0
if h<i{goto aB
}
br=int32(*_u8(a,uint32(l0)+56))
p=h
X=h<<2
aC:if br&1!=0{goto aD
}
if 15<uint32(p){goto n
}
co= *_i64(a,uint32(l0)+48)
aC=base.I32_wrap_i64(int64(uint64(co)>>(uint(base.I64_extend_i32_u(X))%64)))&15
aE:if aC&255==0{goto n
}
d=V
e=1
f=W
goto a
aB:d=V
e=n
f=W
goto a
aF:d=V
e=n
f=W
goto a
n:if i<p{p=p-1
X=X-4
goto aC
}
goto aF
aD:if p<0{goto n
}
bs= *_i32(a,uint32(l0)+12)
if bs<=p{goto n
}
bt= *_i32(a,uint32(l0)+48)
bu=int32(*_u8(a,uint32(bt+p)))
aC=bu
goto aE
C:if h<i{goto y
}
bv=int32(*_u8(a,uint32(l0)+56))
q=h
Y=h<<2
aG:if bv&1!=0{goto aH
}
if 15<uint32(q){goto z
}
cp= *_i64(a,uint32(l0)+48)
aE=base.I32_wrap_i64(int64(uint64(cp)>>(uint(base.I64_extend_i32_u(Y))%64)))&15
aI:if aE&255!=9{goto z
}
if base.B2i32(q<=i)==0{q=q-1
Y=Y-4
goto aG
}
goto y
aH:Z=0
aD=1
if q<Z{goto aJ
}
bw= *_i32(a,uint32(l0)+12)
if bw<=q{d=1
e=aD
f=Z
goto a
}
bx= *_i32(a,uint32(l0)+48)
by=int32(*_u8(a,uint32(bx+q)))
aE=by
goto aI
aJ:d=1
e=aD
f=Z
goto a
B:aF=2
aa=1
if h<i{goto aK
}
bz=int32(*_u8(a,uint32(l0)+56))
r=h
ab=h<<2
aL:if bz&1!=0{goto aM
}
if 15<uint32(r){goto o
}
cq= *_i64(a,uint32(l0)+48)
aG=base.I32_wrap_i64(int64(uint64(cq)>>(uint(base.I64_extend_i32_u(ab))%64)))&15
aN:if aG&255==0{goto o
}
F=3
G=aa
goto m
aK:d=aF
e=aa
f=n
goto a
aO:d=aF
e=aa
f=n
goto a
o:if i<r{r=r-1
ab=ab-4
goto aL
}
goto aO
aM:if r<0{goto o
}
bA= *_i32(a,uint32(l0)+12)
if bA<=r{goto o
}
bB= *_i32(a,uint32(l0)+48)
bC=int32(*_u8(a,uint32(bB+r)))
aG=bC
goto aN
A:u=3
E=0
if h<i{goto aP
}
bD=int32(*_u8(a,uint32(l0)+56))
s=h
ac=h<<2
aQ:if bD&1!=0{goto aR
}
if 15<uint32(s){goto aS
}
cr= *_i64(a,uint32(l0)+48)
aI=base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u(ac))%64)))&15
aT:if aI&255!=9{goto aU
}
if base.B2i32(s<=i)==0{s=s-1
ac=ac-4
goto aQ
}
d=u
e=n
f=E
goto a
aP:d=u
e=n
f=E
goto a
aU:d=u
e=1
f=E
goto a
aR:aH=1
if s<0{F=u
G=aH
goto m
}
bE= *_i32(a,uint32(l0)+12)
if bE<=s{F=u
G=aH
goto m
}
bF= *_i32(a,uint32(l0)+48)
bG=int32(*_u8(a,uint32(bF+s)))
aI=bG
goto aT
aS:d=u
e=1
f=E
goto a
ad:d=1
e=ad
f=ae
goto a
ae:d=3
e=ad
f=ae
goto a
af:aJ=1
goto ag
ay:aL=aK
goto az
c:return
b:aS=int32(*_u8(a,uint32(l0)+56))
aT= *_i32(a,uint32(l0)+12)
if aT<=c{goto aV
}
if aS&1!=0{goto aW
}
cs= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=int64(uint64(cs)>>(uint(base.I64_extend_i32_u(c<<2))%64))
aj=aT
D: *_i32(a,uint32(l0)+12)=aj-c
bR= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=bR+c
aX:if l3!=0{goto aY
}
if g&1!=0{goto p
}
a1=int32(*_u8(a,uint32(l0)+56))
if x&255!=9{goto aZ
}
a2=a1
a0:bg=0
k=0
O=bg
ar=bg
a1:if a2&1!=0{goto a2
}
if 15<uint64(O){goto E
}
cv= *_i64(a,uint32(l0)+48)
a3=base.I32_wrap_i64(int64(uint64(cv)>>(uint(ar)%64)))&15
a3:if a3&255==9{k=k+1
O=O+1
ar=ar+4
goto a1
}
E:a4=0
b4=int32(*_u8(a,uint32(l0)+56))
if b4==1{goto a4
}
cw= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=int64(uint64(cw)>>(uint(base.I64_extend_i32_u(k<<2))%64))
b9= *_i32(a,uint32(l0)+12)
ap=b9
F: *_i32(a,uint32(l0)+12)=ap-k
ca= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ca+k
cb=int32(*_u8(a,uint32(l0)+56))
if cb!=0{goto G
}
a5:bh= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=bh&15+1|bh&-16
a6:cj= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=cj+1
p:Fn32402(m,l0)
a=m.M
ck=m.ExcPending
if ck!=0{goto c
}
goto d
ai:g=I
goto b
f:g=0
goto b
ap:switch j-2{case 0:goto a7
case 1:goto f
default:g=1
goto b
}
l:g=1
goto b
am:if j!=1{g=aR
goto b
}
goto l
ao:switch j-2{case 0:g=I
goto b
case 1:goto f
default:goto l
}
an:switch j-2{case 0:goto a8
case 1:goto f
default:g=1
goto b
}
ak:switch j-2{case 0:g=w
goto b
case 1:goto f
default:goto l
}
al:if j==3{goto f
}
g=1
goto b
aj:g=I^1
goto b
a8:g=w^1
goto b
a7:g=I^1
goto b
aV:if aS&1!=0{goto a9
}
ba:J=0
*_i32(a,uint32(l0)+44)=J
*_i32(a,uint32(l0)+32)=J
bf=0
*_i64(a,uint32(l0)+24)=bf
*_u8(a,uint32(l0)+17)=uint8(J)
*_i32(a,uint32(l0)+12)=J
*_i64(a,uint32(l0)+48)=bf
*_i32(a,uint32(l0)+8)=l1
goto aX
a9:bK= *_i32(a,uint32(l0)+48)
Fn34280(m,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
bM=0
*_u8(a,uint32(l0)+56)=uint8(bM)
goto ba
aW:ag=0
bb:bN= *_i32(a,uint32(l0)+48)
aU=bN+ag
bO=int32(*_u8(a,uint32(aU+c)))
*_u8(a,uint32(aU))=uint8(bO)
K=ag+1
ah= *_i32(a,uint32(l0)+12)
if K<ah-c{ag=K
goto bb
}
if ah<=K{aj=ah
goto D
}
ai=K
bc:bP= *_i32(a,uint32(l0)+48)
bQ=0
*_u8(a,uint32(bP+ai))=uint8(bQ)
aV=ai+1
aW= *_i32(a,uint32(l0)+12)
if aV<aW{ai=aV
goto bc
}
aj=aW
goto D
G:cc= *_i32(a,uint32(l0)+12)
if 0<cc{goto bd
}
ba=1
be:z= *_i32(a,uint32(l0)+52)
if 0<z{goto bf
}
N=Fn34278(m,2)
a=m.M
cg=m.ExcPending
if cg!=0{goto c
}
bb= *_i32(a,uint32(l0)+48)
if z!=0{goto bg
}
bh:bc=1-z
if bc!=0{goto bi
}
bj:Fn34280(m,bb)
a=m.M
ch=m.ExcPending
if ch!=0{goto c
}
*_i32(a,uint32(l0)+52)=2
*_i32(a,uint32(l0)+48)=N
bd=N
bk:ci=1
*_u8(a,uint32(l0)+56)=uint8(ci)
*_u8(a,uint32(bd))=uint8(ba)
goto a6
aZ:if a1&1==0{goto a5
}
goto G
aY:aX=base.B2i32(4<base.I32_extend8_s(x))
if(aX|(g^-1))&1==0{goto bl
}
if aX&(g^1)==0{goto bm
}
Fn32433(m,l0,9)
a=m.M
b0=m.ExcPending
if b0!=0{goto c
}
if g&1!=0{goto p
}
b1=int32(*_u8(a,uint32(l0)+56))
a2=b1
goto a0
bl:bS=int32(*_u8(a,uint32(l0)+56))
if bS!=1{ct= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=ct& -16
goto p
}
y= *_i32(a,uint32(l0)+52)
if 0<y{goto bn
}
L=Fn34278(m,2)
a=m.M
bU=m.ExcPending
if bU!=0{goto c
}
aY= *_i32(a,uint32(l0)+48)
if y!=0{goto bo
}
bp:aZ=1-y
if aZ!=0{goto bq
}
br:Fn34280(m,aY)
a=m.M
bV=m.ExcPending
if bV!=0{goto c
}
*_i32(a,uint32(l0)+52)=2
*_i32(a,uint32(l0)+48)=L
a0=L
bs:bW=1
*_u8(a,uint32(l0)+56)=uint8(bW)
bX=0
*_u8(a,uint32(a0))=uint8(bX)
goto p
bn:bT= *_i32(a,uint32(l0)+48)
a0=bT
goto bs
bo:base.MemoryCopy(m,L,aY,y)
goto bp
bq:base.MemoryFill(m,L+y,int32(0),aZ)
goto br
bm:Fn32433(m,l0,5)
a=m.M
bY=m.ExcPending
if bY!=0{goto c
}
bZ= *_i32(a,uint32(l0)+12)
if bZ!=0{goto d
}
*_i32(a,uint32(l0)+12)=1
return
a2:cu=int64(*_i32(a,uint32(l0)+12))
if cu<=O{goto E
}
b2= *_i32(a,uint32(l0)+48)
b3=int32(*_u8(a,uint32(b2+k)))
a3=b3
goto a3
a4:a5= *_i32(a,uint32(l0)+12)
if k<a5{goto bt
}
am=a4
an=a5
bu:if an<=am{ap=an
goto F
}
ao=am
bv:b7= *_i32(a,uint32(l0)+48)
b8=0
*_u8(a,uint32(b7+ao))=uint8(b8)
a8=ao+1
a9= *_i32(a,uint32(l0)+12)
if a8<a9{ao=a8
goto bv
}
ap=a9
goto F
bt:ak=a4
bw:b5= *_i32(a,uint32(l0)+48)
a6=b5+ak
b6=int32(*_u8(a,uint32(a6+k)))
*_u8(a,uint32(a6))=uint8(b6)
al=ak+1
a7= *_i32(a,uint32(l0)+12)
if al<a7-k{ak=al
goto bw
}
am=al
an=a7
goto bu
bd:cd= *_i32(a,uint32(l0)+48)
ce=int32(*_u8(a,uint32(cd)))
ba=ce+1
goto be
bf:cf= *_i32(a,uint32(l0)+48)
bd=cf
goto bk
bg:base.MemoryCopy(m,N,bb,z)
goto bh
bi:base.MemoryFill(m,N+z,int32(0),bc)
goto bj
}
func Fn33454(m*base.Module,l0 int32)int32{a:=m.M
var b,aE,aF,P,b1,b2,b3,c,aG,aH,Q,b4,b5,b6,d,aI int32
var aJ,R,b7,b8,b9,e,aK,aL,S,ca,cb,cc,f,aM,aN,T int32
var cd,ce,cf,g,aO,aP,U,cg,ch,ci,h,aQ,aR,V,cj,ck int32
var cl,i,aS,aT,W,cm,cn,co,j,aU,aV,X,cp,cq,cr,k int32
var aW,aX,Y,cs,ct,cu,l,aY,aZ,Z,cv,cw,cx,n,a0,a1 int32
var aa,cy,cz,cA,o,a2,a3,ab,cB,cC,cD,p,a4,a5,ac,cE int32
var cF,cG,q,a6,a7,ad,cH,cI,cJ,r,a8,a9,ae,cK,cL,cM int32
var s,ba,bb,af,cN,cO,cP,t,bc,bd,ag,cQ,cR,cS,u,be int32
var bf,ah,cT,cU,cV,v,bg,bh,ai,cW,cX,cY,w,bi,bj,aj int32
var cZ,c0,c1,x,bk,bl,ak,c2,c3,c4,y,bm,bn,al,c5,c6 int32
var c7,z,bo,bp,am,c8,c9,da,A,bq,br,an,db,dc,dd,B int32
var bs,bt,ao,de,df,dg,C,bu,bv,ap,dh,di,dj,D,bw,bx int32
var aq,dk,dl,dm,E,by,bz,ar,dn,do,dp,F,bA,bB,as,dq int32
var dr,ds,G,bC,bD,at,dt,du,dv,H,bE,bF,au,dw,dx,dy int32
var I,bG,bH,av,dz,dA,dB,J,bI,bJ,aw,dC,dD,dE,K,bK int32
var bL,ax,dF,dG,dH,dI,dJ,dK,dL,dM,dN,L,bM,bN,bO,ay int32
var dO,N,bP,bQ,az,dP,dQ,dR,dS,aA,bR,dT,bS,dU,bT,bU int32
var bV,aB,dV,O,bW,bX,aC,dW,dX,dY,dZ,aD,bY,d0,bZ,d1 int32
var d2,d3,d4,d5,d6,d7,d8,d9,ea,eb int32
var b0 int64
_,_,_,_,_=d2,d4,d6,d8,ea
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:c= *_i32(a,uint32(l0)+12)
if c!=0{goto e
}
f:d= *_i32(a,uint32(l0)+20)
if d!=0{goto g
}
h:e= *_i32(a,uint32(l0)+28)
if e!=0{goto i
}
j:f= *_i32(a,uint32(l0)+36)
if f!=0{goto k
}
l:g= *_i32(a,uint32(l0)+44)
if g!=0{goto m
}
n:h= *_i32(a,uint32(l0)+52)
if h!=0{goto o
}
p:i= *_i32(a,uint32(l0)+60)
if i!=0{goto q
}
r:j= *_i32(a,uint32(l0)+68)
if j!=0{goto s
}
t:k= *_i32(a,uint32(l0)+76)
if k!=0{goto u
}
v:l= *_i32(a,uint32(l0)+84)
if l!=0{goto w
}
x:n= *_i32(a,uint32(l0)+92)
if n!=0{goto y
}
z:o= *_i32(a,uint32(l0)+100)
if o!=0{goto A
}
B:p= *_i32(a,uint32(l0)+108)
if p!=0{goto C
}
D:q= *_i32(a,uint32(l0)+116)
if q!=0{goto E
}
F:r= *_i32(a,uint32(l0)+124)
if r!=0{goto G
}
H:s= *_i32(a,uint32(l0)+132)
if s!=0{goto I
}
J:t= *_i32(a,uint32(l0)+140)
if t!=0{goto K
}
L:u= *_i32(a,uint32(l0)+148)
if u!=0{goto M
}
N:v= *_i32(a,uint32(l0)+156)
if v!=0{goto O
}
P:w= *_i32(a,uint32(l0)+228)
if w!=0{goto Q
}
R:x= *_i32(a,uint32(l0)+236)
if x!=0{goto S
}
T:y= *_i32(a,uint32(l0)+244)
if y!=0{goto U
}
V:z= *_i32(a,uint32(l0)+252)
if z!=0{goto W
}
X:A= *_i32(a,uint32(l0)+260)
if A!=0{goto Y
}
Z:B= *_i32(a,uint32(l0)+268)
if B!=0{goto aa
}
ab:C= *_i32(a,uint32(l0)+276)
if C!=0{goto ac
}
ad:D= *_i32(a,uint32(l0)+284)
if D!=0{goto ae
}
af:E= *_i32(a,uint32(l0)+292)
if E!=0{goto ag
}
ah:F= *_i32(a,uint32(l0)+444)
if F!=0{goto ai
}
aj:G= *_i32(a,uint32(l0)+452)
if G!=0{goto ak
}
al:H= *_i32(a,uint32(l0)+460)
if H!=0{goto am
}
an:I= *_i32(a,uint32(l0)+468)
if I!=0{goto ao
}
ap:J= *_i32(a,uint32(l0)+476)
if J!=0{goto aq
}
ar:K= *_i32(a,uint32(l0)+484)
if K!=0{goto as
}
at:dI=Fn34415(m)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
Fn34404(m,l0+528,dI)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL=Fn34415(m)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
Fn34404(m,l0+492,dL)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
L=l0+300
bM= *_i32(a,uint32(l0)+300)
if bM!=0{goto au
}
av:bT= *_i32(a,uint32(l0)+304)
if bT!=0{goto aw
}
ax:b0=0
*_i64(a,uint32(L)+8)=b0
*_i64(a,uint32(L))=b0
d2=Fn34397(m,l0+528)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4=Fn34397(m,l0+492)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6=Fn35521(m,l0+352)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8=Fn34397(m,l0+316)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=Fn35521(m,l0+164)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
return l0
c:aE=b-4
aF= *_i32(a,uint32(aE))
if aF!=0{goto ay
}
az:Fn33742(m,aE)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto d
ay:P=aF<<6+b+ -64
aA:b1=Fn35521(m,P)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b!=b1{P=P+ -64
goto aA
}
goto az
a:return 0
e:aG=c-4
aH= *_i32(a,uint32(aG))
if aH!=0{goto aB
}
aC:Fn33742(m,aG)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto f
aB:Q=aH<<6+c+ -64
aD:b4=Fn35521(m,Q)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if c!=b4{Q=Q+ -64
goto aD
}
goto aC
g:aI=d-4
aJ= *_i32(a,uint32(aI))
if aJ!=0{goto aE
}
aF:Fn33742(m,aI)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto h
aE:R=aJ<<6+d+ -64
aG:b7=Fn35521(m,R)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if d!=b7{R=R+ -64
goto aG
}
goto aF
i:aK=e-4
aL= *_i32(a,uint32(aK))
if aL!=0{goto aH
}
aI:Fn33742(m,aK)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto j
aH:S=aL<<6+e+ -64
aJ:ca=Fn35521(m,S)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if e!=ca{S=S+ -64
goto aJ
}
goto aI
k:aM=f-4
aN= *_i32(a,uint32(aM))
if aN!=0{goto aK
}
aL:Fn33742(m,aM)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto l
aK:T=aN<<6+f+ -64
aM:cd=Fn35521(m,T)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if f!=cd{T=T+ -64
goto aM
}
goto aL
m:aO=g-4
aP= *_i32(a,uint32(aO))
if aP!=0{goto aN
}
aO:Fn33742(m,aO)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto n
aN:U=aP<<6+g+ -64
aP:cg=Fn35521(m,U)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if g!=cg{U=U+ -64
goto aP
}
goto aO
o:aQ=h-4
aR= *_i32(a,uint32(aQ))
if aR!=0{goto aQ
}
aR:Fn33742(m,aQ)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto p
aQ:V=aR<<6+h+ -64
aS:cj=Fn35521(m,V)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if h!=cj{V=V+ -64
goto aS
}
goto aR
q:aS=i-4
aT= *_i32(a,uint32(aS))
if aT!=0{goto aT
}
aU:Fn33742(m,aS)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto r
aT:W=aT<<6+i+ -64
aV:cm=Fn35521(m,W)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if i!=cm{W=W+ -64
goto aV
}
goto aU
s:aU=j-4
aV= *_i32(a,uint32(aU))
if aV!=0{goto aW
}
aX:Fn33742(m,aU)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto t
aW:X=aV<<6+j+ -64
aY:cp=Fn35521(m,X)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if j!=cp{X=X+ -64
goto aY
}
goto aX
u:aW=k-4
aX= *_i32(a,uint32(aW))
if aX!=0{goto aZ
}
a0:Fn33742(m,aW)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto v
aZ:Y=aX<<6+k+ -64
a1:cs=Fn35521(m,Y)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if k!=cs{Y=Y+ -64
goto a1
}
goto a0
w:aY=l-4
aZ= *_i32(a,uint32(aY))
if aZ!=0{goto a2
}
a3:Fn33742(m,aY)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto x
a2:Z=aZ<<6+l+ -64
a4:cv=Fn35521(m,Z)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if l!=cv{Z=Z+ -64
goto a4
}
goto a3
y:a0=n-4
a1= *_i32(a,uint32(a0))
if a1!=0{goto a5
}
a6:Fn33742(m,a0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto z
a5:aa=a1<<6+n+ -64
a7:cy=Fn35521(m,aa)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if n!=cy{aa=aa+ -64
goto a7
}
goto a6
A:a2=o-4
a3= *_i32(a,uint32(a2))
if a3!=0{goto a8
}
a9:Fn33742(m,a2)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto B
a8:ab=a3<<6+o+ -64
ba:cB=Fn35521(m,ab)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if o!=cB{ab=ab+ -64
goto ba
}
goto a9
C:a4=p-4
a5= *_i32(a,uint32(a4))
if a5!=0{goto bb
}
bc:Fn33742(m,a4)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto D
bb:ac=a5<<6+p+ -64
bd:cE=Fn35521(m,ac)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if p!=cE{ac=ac+ -64
goto bd
}
goto bc
E:a6=q-4
a7= *_i32(a,uint32(a6))
if a7!=0{goto be
}
bf:Fn33742(m,a6)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto F
be:ad=a7<<6+q+ -64
bg:cH=Fn35521(m,ad)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if q!=cH{ad=ad+ -64
goto bg
}
goto bf
G:a8=r-4
a9= *_i32(a,uint32(a8))
if a9!=0{goto bh
}
bi:Fn33742(m,a8)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto H
bh:ae=a9<<6+r+ -64
bj:cK=Fn35521(m,ae)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if r!=cK{ae=ae+ -64
goto bj
}
goto bi
I:ba=s-4
bb= *_i32(a,uint32(ba))
if bb!=0{goto bk
}
bl:Fn33742(m,ba)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto J
bk:af=bb<<6+s+ -64
bm:cN=Fn35521(m,af)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if s!=cN{af=af+ -64
goto bm
}
goto bl
K:bc=t-4
bd= *_i32(a,uint32(bc))
if bd!=0{goto bn
}
bo:Fn33742(m,bc)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto L
bn:ag=bd<<6+t+ -64
bp:cQ=Fn35521(m,ag)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if t!=cQ{ag=ag+ -64
goto bp
}
goto bo
M:be=u-4
bf= *_i32(a,uint32(be))
if bf!=0{goto bq
}
br:Fn33742(m,be)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto N
bq:ah=bf<<6+u+ -64
bs:cT=Fn35521(m,ah)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if u!=cT{ah=ah+ -64
goto bs
}
goto br
O:bg=v-4
bh= *_i32(a,uint32(bg))
if bh!=0{goto bt
}
bu:Fn33742(m,bg)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto P
bt:ai=bh<<6+v+ -64
bv:cW=Fn35521(m,ai)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if v!=cW{ai=ai+ -64
goto bv
}
goto bu
Q:bi=w-4
bj= *_i32(a,uint32(bi))
if bj!=0{goto bw
}
bx:Fn33742(m,bi)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto R
bw:aj=bj<<6+w+ -64
by:cZ=Fn35521(m,aj)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if w!=cZ{aj=aj+ -64
goto by
}
goto bx
S:bk=x-4
bl= *_i32(a,uint32(bk))
if bl!=0{goto bz
}
bA:Fn33742(m,bk)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto T
bz:ak=bl<<6+x+ -64
bB:c2=Fn35521(m,ak)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if x!=c2{ak=ak+ -64
goto bB
}
goto bA
U:bm=y-4
bn= *_i32(a,uint32(bm))
if bn!=0{goto bC
}
bD:Fn33742(m,bm)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto V
bC:al=bn<<6+y+ -64
bE:c5=Fn35521(m,al)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if y!=c5{al=al+ -64
goto bE
}
goto bD
W:bo=z-4
bp= *_i32(a,uint32(bo))
if bp!=0{goto bF
}
bG:Fn33742(m,bo)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto X
bF:am=bp<<6+z+ -64
bH:c8=Fn35521(m,am)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if z!=c8{am=am+ -64
goto bH
}
goto bG
Y:bq=A-4
br= *_i32(a,uint32(bq))
if br!=0{goto bI
}
bJ:Fn33742(m,bq)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto Z
bI:an=br<<6+A+ -64
bK:db=Fn35521(m,an)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if A!=db{an=an+ -64
goto bK
}
goto bJ
aa:bs=B-4
bt= *_i32(a,uint32(bs))
if bt!=0{goto bL
}
bM:Fn33742(m,bs)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto ab
bL:ao=bt<<6+B+ -64
bN:de=Fn35521(m,ao)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if B!=de{ao=ao+ -64
goto bN
}
goto bM
ac:bu=C-4
bv= *_i32(a,uint32(bu))
if bv!=0{goto bO
}
bP:Fn33742(m,bu)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto ad
bO:ap=bv<<6+C+ -64
bQ:dh=Fn35521(m,ap)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if C!=dh{ap=ap+ -64
goto bQ
}
goto bP
ae:bw=D-4
bx= *_i32(a,uint32(bw))
if bx!=0{goto bR
}
bS:Fn33742(m,bw)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto af
bR:aq=bx<<6+D+ -64
bT:dk=Fn35521(m,aq)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if D!=dk{aq=aq+ -64
goto bT
}
goto bS
ag:by=E-4
bz= *_i32(a,uint32(by))
if bz!=0{goto bU
}
bV:Fn33742(m,by)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto ah
bU:ar=bz<<6+E+ -64
bW:dn=Fn35521(m,ar)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if E!=dn{ar=ar+ -64
goto bW
}
goto bV
ai:bA=F-4
bB= *_i32(a,uint32(bA))
if bB!=0{goto bX
}
bY:Fn33742(m,bA)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto aj
bX:as=bB<<6+F+ -64
bZ:dq=Fn35521(m,as)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if F!=dq{as=as+ -64
goto bZ
}
goto bY
ak:bC=G-4
bD= *_i32(a,uint32(bC))
if bD!=0{goto b0
}
b1:Fn33742(m,bC)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto al
b0:at=bD<<6+G+ -64
b2:dt=Fn35521(m,at)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if G!=dt{at=at+ -64
goto b2
}
goto b1
am:bE=H-4
bF= *_i32(a,uint32(bE))
if bF!=0{goto b3
}
b4:Fn33742(m,bE)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto an
b3:au=bF<<6+H+ -64
b5:dw=Fn35521(m,au)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if H!=dw{au=au+ -64
goto b5
}
goto b4
ao:bG=I-4
bH= *_i32(a,uint32(bG))
if bH!=0{goto b6
}
b7:Fn33742(m,bG)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
goto ap
b6:av=bH<<6+I+ -64
b8:dz=Fn35521(m,av)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if I!=dz{av=av+ -64
goto b8
}
goto b7
aq:bI=J-4
bJ= *_i32(a,uint32(bI))
if bJ!=0{goto b9
}
ca:Fn33742(m,bI)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto ar
b9:aw=bJ<<6+J+ -64
cb:dC=Fn35521(m,aw)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if J!=dC{aw=aw+ -64
goto cb
}
goto ca
as:bK=K-4
bL= *_i32(a,uint32(bK))
if bL!=0{goto cc
}
cd:Fn33742(m,bK)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto at
cc:ax=bL<<6+K+ -64
ce:dF=Fn35521(m,ax)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if K!=dF{ax=ax+ -64
goto ce
}
goto cd
au:bN= *_i32(a,uint32(l0)+308)
if 0<bN{goto cf
}
bS=bM
cg:Fn34280(m,bS)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto av
cf:bO=bN
ay=0
ch:dO= *_i32(a,uint32(L))
N= *_i32(a,uint32(dO+ay<<2))
if N!=0{goto ci
}
aA=bO
cj:bR=ay+1
if bR<aA{bO=aA
ay=bR
goto ch
}
dT= *_i32(a,uint32(L))
bS=dT
goto cg
ci:bP=N-4
bQ= *_i32(a,uint32(bP))
if bQ!=0{goto ck
}
cl:Fn33742(m,bP)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(l0)+308)
aA=dS
goto cj
ck:az=N+bQ<<6+ -64
cm:dP=Fn35521(m,az)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if N!=dP{az=az+ -64
goto cm
}
goto cl
aw:bU= *_i32(a,uint32(l0)+308)
if 0<bU{goto cn
}
bZ=bT
co:Fn34280(m,bZ)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
goto ax
cn:bV=bU
aB=0
cp:dV= *_i32(a,uint32(l0)+304)
O= *_i32(a,uint32(dV+aB<<2))
if O!=0{goto cq
}
aD=bV
cr:bY=aB+1
if bY<aD{bV=aD
aB=bY
goto cp
}
d0= *_i32(a,uint32(l0)+304)
bZ=d0
goto co
cq:bW=O-4
bX= *_i32(a,uint32(bW))
if bX!=0{goto cs
}
b:Fn33742(m,bW)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(l0)+308)
aD=dZ
goto cr
cs:aC=O+bX<<6+ -64
ct:dW=Fn35521(m,aC)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if O!=dW{aC=aC+ -64
goto ct
}
goto b
goto b
}
func Fn36885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var dG,d9,b,I,dH,J,z,A,B,C,D,K,L,ea,eb,ec int32
var ed,N,O,P,ee,Q,R,f,ef,S,T,eg,U,V,eh,W int32
var X,Y,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev int32
var ew,ex,Z,aa,ab,ey,ac,ad,g,ez,ae,af,eA,ag,ah,eB int32
var ai,aj,ak,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO int32
var eP,eQ,eR,al,am,an,eS,ao,ap,h,eT,aq,ar,eU,as,at int32
var eV,au,av,aw,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7 int32
var e8,e9,fa,fb,ax,ay,az,fc,aA,aB,i,fd,aC,aD,fe,aE int32
var aF,ff,aG,aH,aI,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq int32
var fr,fs,ft,fu,fv,aJ,aK,aL,fw,aM,aN,j,fx,aO,aP,fy int32
var aQ,aR,fz,aS,aT,aU,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ int32
var fK,fL,fM,fN,fO,fP,aV,aW,aX,fQ,aY,aZ,k,fR,a0,a1 int32
var fS,a2,a3,fT,a4,a5,a6,fU,fV,fW,fX,fY,fZ,f0,f1,f2 int32
var f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,gd,dI,dJ,F,dK,ge int32
var gf,gg,gh,a7,a8,a9,gi,ba,bb,l,gj,bc,bd,gk,be,bf int32
var gl,bg,bh,bi,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy int32
var gz,gA,gB,gC,bj,bk,bl,gD,bm,bn,n,gE,bo,bp,gF,bq int32
var br,gG,bs,bt,bu,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR int32
var gS,gT,gU,gV,gW,bv,bw,bx,gX,by,bz,o,gY,bA,bB,gZ int32
var bC,bD,g0,bE,bF,bG,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha int32
var hb,hc,hd,he,hf,hg,bH,bI,bJ,hh,bK,bL,p,hi,bM,bN int32
var hj,bO,bP,hk,bQ,bR,bS,hl,hm,hn,ho,hp,hq,hr,hs,ht int32
var hu,hv,hw,hx,hy,hz,hA,bT,bU,bV,hB,bW,bX,q,hC,bY int32
var bZ,hD,b0,b1,hE,b2,b3,b4,hF,hG,hH,hI,hJ,hK,hL,hM int32
var hN,hO,hP,hQ,hR,hS,hT,hU,b5,b6,hV,b7,b8,r,hW,b9 int32
var ca,hX,cb,cc,hY,cd,ce,cf,hZ,h0,h1,h2,h3,h4,h5,h6 int32
var h7,h8,h9,ia,ib,ic,id,ie,ig,ih,ii,ij,dL,G,dM,dN int32
var cg,dO,H,E,dP,y,ik,c,dQ,dE,dR,dS,dT,dU,ch,il int32
var ci,im,cj,in,ck,io,cl,ip,iq,ir,is,it,iu,cm,iv,cn int32
var iw,co,ix,cp,iy,cq,iz,iA,iB,iC,iD,iE,iF,iG,iH,iI int32
var iJ,iK,iL,iM,cr,cs,ct,iN,cu,cv,s,iO,cw,cx,iP,cy int32
var cz,iQ,cA,cB,cC,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0,i1 int32
var i2,i3,i4,i5,i6,cD,cE,cF,i7,cG,cH,t,i8,cI,cJ,i9 int32
var cK,cL,ja,cM,cN,cO,jb,jc,jd,je,jf,jg,jh,ji,jj,jk int32
var jl,jm,jn,jo,jp,jq,cP,cQ,cR,jr,cS,cT,u,js,cU,cV int32
var jt,cW,cX,ju,cY,cZ,c0,jv,jw,jx,jy,jz,jA,jB,jC,jD int32
var jE,jF,jG,jH,jI,jJ,jK,c1,c2,c3,jL,c4,c5,v,jM,c6 int32
var c7,jN,c8,c9,jO,da,db,dc,jP,jQ,jR,jS,jT,jU,jV,jW int32
var jX,jY,jZ,j0,j1,j2,j3,j4,dd,de,df,j5,dg,dh,w,j6 int32
var di,dj,j7,dk,dl,j8,dm,dn,do,j9,ka,kb,kc,kd,ke,kf int32
var kg,kh,ki,kj,kk,kl,km,kn,ko,dp,dq,kp,dr,ds,x,kq int32
var dt,du,kr,dv,dw,ks,dx,dy,dz,kt,ku,kv,kw,kx,ky,kz int32
var kA,kB,kC,kD,kE,kF,kG,kH,kI,kJ,kK,kL,kM,dV,kN,d int32
var dA,kO,kP,dW,kQ,kR,dX,kS,kT,kU,dY,kV,kW,kX,dZ,kY int32
var kZ,d0,k0,k1,k2,k3,k4,d1,k5,e,dB,k6,k7,d2,k8,k9 int32
var d3,la,lb,lc,d4,ld,le,lf,d5,lg,lh,d6,li,lj,lk,ll int32
var lm,dF,dC,dD int32
var ln,lo,lp,lq,lr,ls,lt,lu,lv,lw,lx,ly,lz,lA,lB,lC int64
var lD,lE,lF,lG,lH,lI,lJ,lK,lL,lM,lN,lO,lP,lQ,lR,lS int64
var lT,lU,lV,lW,d7,d8,lX,lY,lZ,l9,ma,mb,mc,md,me,mf int64
var mg,mh,mi,mj,mk,ml,mm,mn,mo,mp,mq,mr,ms,mt,mu,mv int64
var mw,mx,my,mz,mA,mB,mC,mD,mE,mF,mG,mH,mI,mJ,mK,mL int64
var mM,mN,mO,mP,mQ,mR,mS,mT,mU,mV,mW,mX,mY,mZ,m0,m1 int64
var m2,m3,m4,m5,m6,m7,m8,m9,na,nb int64
dG=0
d9=m.G0
b=d9-544
m.G0=b
Fn36881(m,l8,l7,b+432)
a=m.M
if 32<=uint32(l6){goto d
}
J=dG
e:if uint32(J|16)<=uint32(l6){goto f
}
dJ=J
g:F=l6&15
if F!=0{goto h
}
i:if l0!=0{goto j
}
dN=0
if uint32(l2)<16{H=dN
goto a
}
cg=dN
k:Fn36886(m,b+528,l1+cg,b+432)
a=m.M
dO=cg+16
if uint32(cg+32)<=uint32(l2){cg=dO
goto k
}
H=dO
a:E=l2&15
if E!=0{goto l
}
m:Fn36884(m,b+384,l4,base.I64_extend_i32_u(l6),base.I64_extend_i32_u(l2),b+432)
a=m.M
switch l4-16{case 0:goto n
default:dC= -1
case 16:goto o
}
p:if l0==0{dD=dC
goto b
}
if l2==0{dD=dC
goto b
}
base.MemoryFill(m,l0,int32(0),l2)
dD=dC
b:m.G0=b+544
return dD
d:I=dG
q:Fn36882(m,l5+I,b+432)
a=m.M
dH=I+32
if uint32(I- -64)<=uint32(l6){I=dH
goto q
}
J=dH
goto e
f:z=b+448
A=b+464
B=b+480
C=b+496
D=b+512
K=J
r:L=l5+K
ea= *_i32(a,uint32(L))
eb= *_i32(a,uint32(L+4))
ec= *_i32(a,uint32(L+8))
ed= *_i32(a,uint32(L+12))
ln= *_i64(a,uint32(D)+8)
*_i64(a,uint32(b)+392)=ln
lo= *_i64(a,uint32(D))
*_i64(a,uint32(b)+384)=lo
lp= *_i64(a,uint32(C))
*_i64(a,uint32(b)+368)=lp
lq= *_i64(a,uint32(C)+8)
*_i64(a,uint32(b)+376)=lq
lr= *_i64(a,uint32(D))
*_i64(a,uint32(b)+352)=lr
ls= *_i64(a,uint32(D)+8)
*_i64(a,uint32(b)+360)=ls
N=b+528
O=b+368
P=b+352
ee= *_i32(a,uint32(P))
Q= *_i32(a,uint32(O)+12)
R=22
f=1020
ef= *_i32(a,uint32(int32(uint32(Q)>>(uint(R)%32))&f)+uint32(_consts[279]))
S= *_i32(a,uint32(O)+8)
T=14
eg= *_i32(a,uint32(int32(uint32(S)>>(uint(T)%32))&f)+uint32(_consts[280]))
U= *_i32(a,uint32(O)+4)
V=6
eh= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&f)+uint32(_consts[281]))
W= *_i32(a,uint32(O))
X=255
Y=2
ei= *_i32(a,uint32(W&X<<(uint(Y)%32))+uint32(_consts[282]))
*_i32(a,uint32(N))=ee^(ef^(eg^(eh^ei)))
ej= *_i32(a,uint32(P)+4)
ek= *_i32(a,uint32(int32(uint32(W)>>(uint(R)%32))&f)+uint32(_consts[279]))
el= *_i32(a,uint32(int32(uint32(Q)>>(uint(T)%32))&f)+uint32(_consts[280]))
em= *_i32(a,uint32(int32(uint32(S)>>(uint(V)%32))&f)+uint32(_consts[281]))
en= *_i32(a,uint32(U&X<<(uint(Y)%32))+uint32(_consts[282]))
*_i32(a,uint32(N)+4)=ej^(ek^(el^(em^en)))
eo= *_i32(a,uint32(P)+8)
ep= *_i32(a,uint32(int32(uint32(U)>>(uint(R)%32))&f)+uint32(_consts[279]))
eq= *_i32(a,uint32(int32(uint32(W)>>(uint(T)%32))&f)+uint32(_consts[280]))
er= *_i32(a,uint32(int32(uint32(Q)>>(uint(V)%32))&f)+uint32(_consts[281]))
es= *_i32(a,uint32(S&X<<(uint(Y)%32))+uint32(_consts[282]))
*_i32(a,uint32(N)+8)=eo^(ep^(eq^(er^es)))
et= *_i32(a,uint32(P)+12)
eu= *_i32(a,uint32(int32(uint32(S)>>(uint(R)%32))&f)+uint32(_consts[279]))
ev= *_i32(a,uint32(int32(uint32(U)>>(uint(T)%32))&f)+uint32(_consts[280]))
ew= *_i32(a,uint32(int32(uint32(W)>>(uint(V)%32))&f)+uint32(_consts[281]))
ex= *_i32(a,uint32(Q&X<<(uint(Y)%32))+uint32(_consts[282]))
*_i32(a,uint32(N)+12)=et^(eu^(ev^(ew^ex)))
lt= *_i64(a,uint32(b)+536)
*_i64(a,uint32(D)+8)=lt
lu= *_i64(a,uint32(b)+528)
*_i64(a,uint32(D))=lu
lv= *_i64(a,uint32(B))
*_i64(a,uint32(b)+336)=lv
lw= *_i64(a,uint32(B)+8)
*_i64(a,uint32(b)+344)=lw
lx= *_i64(a,uint32(C))
*_i64(a,uint32(b)+320)=lx
ly= *_i64(a,uint32(C)+8)
*_i64(a,uint32(b)+328)=ly
Z=b+528
aa=b+336
ab=b+320
ey= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(aa)+12)
ad=22
g=1020
ez= *_i32(a,uint32(int32(uint32(ac)>>(uint(ad)%32))&g)+uint32(_consts[279]))
ae= *_i32(a,uint32(aa)+8)
af=14
eA= *_i32(a,uint32(int32(uint32(ae)>>(uint(af)%32))&g)+uint32(_consts[280]))
ag= *_i32(a,uint32(aa)+4)
ah=6
eB= *_i32(a,uint32(int32(uint32(ag)>>(uint(ah)%32))&g)+uint32(_consts[281]))
ai= *_i32(a,uint32(aa))
aj=255
ak=2
eC= *_i32(a,uint32(ai&aj<<(uint(ak)%32))+uint32(_consts[282]))
*_i32(a,uint32(Z))=ey^(ez^(eA^(eB^eC)))
eD= *_i32(a,uint32(ab)+4)
eE= *_i32(a,uint32(int32(uint32(ai)>>(uint(ad)%32))&g)+uint32(_consts[279]))
eF= *_i32(a,uint32(int32(uint32(ac)>>(uint(af)%32))&g)+uint32(_consts[280]))
eG= *_i32(a,uint32(int32(uint32(ae)>>(uint(ah)%32))&g)+uint32(_consts[281]))
eH= *_i32(a,uint32(ag&aj<<(uint(ak)%32))+uint32(_consts[282]))
*_i32(a,uint32(Z)+4)=eD^(eE^(eF^(eG^eH)))
eI= *_i32(a,uint32(ab)+8)
eJ= *_i32(a,uint32(int32(uint32(ag)>>(uint(ad)%32))&g)+uint32(_consts[279]))
eK= *_i32(a,uint32(int32(uint32(ai)>>(uint(af)%32))&g)+uint32(_consts[280]))
eL= *_i32(a,uint32(int32(uint32(ac)>>(uint(ah)%32))&g)+uint32(_consts[281]))
eM= *_i32(a,uint32(ae&aj<<(uint(ak)%32))+uint32(_consts[282]))
*_i32(a,uint32(Z)+8)=eI^(eJ^(eK^(eL^eM)))
eN= *_i32(a,uint32(ab)+12)
eO= *_i32(a,uint32(int32(uint32(ae)>>(uint(ad)%32))&g)+uint32(_consts[279]))
eP= *_i32(a,uint32(int32(uint32(ag)>>(uint(af)%32))&g)+uint32(_consts[280]))
eQ= *_i32(a,uint32(int32(uint32(ai)>>(uint(ah)%32))&g)+uint32(_consts[281]))
eR= *_i32(a,uint32(ac&aj<<(uint(ak)%32))+uint32(_consts[282]))
*_i32(a,uint32(Z)+12)=eN^(eO^(eP^(eQ^eR)))
lz= *_i64(a,uint32(b)+536)
*_i64(a,uint32(C)+8)=lz
lA= *_i64(a,uint32(b)+528)
*_i64(a,uint32(C))=lA
lB= *_i64(a,uint32(A))
*_i64(a,uint32(b)+304)=lB
lC= *_i64(a,uint32(A)+8)
*_i64(a,uint32(b)+312)=lC
lD= *_i64(a,uint32(B))
*_i64(a,uint32(b)+288)=lD
lE= *_i64(a,uint32(B)+8)
*_i64(a,uint32(b)+296)=lE
al=b+528
am=b+304
an=b+288
eS= *_i32(a,uint32(an))
ao= *_i32(a,uint32(am)+12)
ap=22
h=1020
eT= *_i32(a,uint32(int32(uint32(ao)>>(uint(ap)%32))&h)+uint32(_consts[279]))
aq= *_i32(a,uint32(am)+8)
ar=14
eU= *_i32(a,uint32(int32(uint32(aq)>>(uint(ar)%32))&h)+uint32(_consts[280]))
as= *_i32(a,uint32(am)+4)
at=6
eV= *_i32(a,uint32(int32(uint32(as)>>(uint(at)%32))&h)+uint32(_consts[281]))
au= *_i32(a,uint32(am))
av=255
aw=2
eW= *_i32(a,uint32(au&av<<(uint(aw)%32))+uint32(_consts[282]))
*_i32(a,uint32(al))=eS^(eT^(eU^(eV^eW)))
eX= *_i32(a,uint32(an)+4)
eY= *_i32(a,uint32(int32(uint32(au)>>(uint(ap)%32))&h)+uint32(_consts[279]))
eZ= *_i32(a,uint32(int32(uint32(ao)>>(uint(ar)%32))&h)+uint32(_consts[280]))
e0= *_i32(a,uint32(int32(uint32(aq)>>(uint(at)%32))&h)+uint32(_consts[281]))
e1= *_i32(a,uint32(as&av<<(uint(aw)%32))+uint32(_consts[282]))
*_i32(a,uint32(al)+4)=eX^(eY^(eZ^(e0^e1)))
e2= *_i32(a,uint32(an)+8)
e3= *_i32(a,uint32(int32(uint32(as)>>(uint(ap)%32))&h)+uint32(_consts[279]))
e4= *_i32(a,uint32(int32(uint32(au)>>(uint(ar)%32))&h)+uint32(_consts[280]))
e5= *_i32(a,uint32(int32(uint32(ao)>>(uint(at)%32))&h)+uint32(_consts[281]))
e6= *_i32(a,uint32(aq&av<<(uint(aw)%32))+uint32(_consts[282]))
*_i32(a,uint32(al)+8)=e2^(e3^(e4^(e5^e6)))
e7= *_i32(a,uint32(an)+12)
e8= *_i32(a,uint32(int32(uint32(aq)>>(uint(ap)%32))&h)+uint32(_consts[279]))
e9= *_i32(a,uint32(int32(uint32(as)>>(uint(ar)%32))&h)+uint32(_consts[280]))
fa= *_i32(a,uint32(int32(uint32(au)>>(uint(at)%32))&h)+uint32(_consts[281]))
fb= *_i32(a,uint32(ao&av<<(uint(aw)%32))+uint32(_consts[282]))
*_i32(a,uint32(al)+12)=e7^(e8^(e9^(fa^fb)))
lF= *_i64(a,uint32(b)+536)
*_i64(a,uint32(B)+8)=lF
lG= *_i64(a,uint32(b)+528)
*_i64(a,uint32(B))=lG
lH= *_i64(a,uint32(z))
*_i64(a,uint32(b)+272)=lH
lI= *_i64(a,uint32(z)+8)
*_i64(a,uint32(b)+280)=lI
lJ= *_i64(a,uint32(A))
*_i64(a,uint32(b)+256)=lJ
lK= *_i64(a,uint32(A)+8)
*_i64(a,uint32(b)+264)=lK
ax=b+528
ay=b+272
az=b+256
fc= *_i32(a,uint32(az))
aA= *_i32(a,uint32(ay)+12)
aB=22
i=1020
fd= *_i32(a,uint32(int32(uint32(aA)>>(uint(aB)%32))&i)+uint32(_consts[279]))
aC= *_i32(a,uint32(ay)+8)
aD=14
fe= *_i32(a,uint32(int32(uint32(aC)>>(uint(aD)%32))&i)+uint32(_consts[280]))
aE= *_i32(a,uint32(ay)+4)
aF=6
ff= *_i32(a,uint32(int32(uint32(aE)>>(uint(aF)%32))&i)+uint32(_consts[281]))
aG= *_i32(a,uint32(ay))
aH=255
aI=2
fg= *_i32(a,uint32(aG&aH<<(uint(aI)%32))+uint32(_consts[282]))
*_i32(a,uint32(ax))=fc^(fd^(fe^(ff^fg)))
fh= *_i32(a,uint32(az)+4)
fi= *_i32(a,uint32(int32(uint32(aG)>>(uint(aB)%32))&i)+uint32(_consts[279]))
fj= *_i32(a,uint32(int32(uint32(aA)>>(uint(aD)%32))&i)+uint32(_consts[280]))
fk= *_i32(a,uint32(int32(uint32(aC)>>(uint(aF)%32))&i)+uint32(_consts[281]))
fl= *_i32(a,uint32(aE&aH<<(uint(aI)%32))+uint32(_consts[282]))
*_i32(a,uint32(ax)+4)=fh^(fi^(fj^(fk^fl)))
fm= *_i32(a,uint32(az)+8)
fn= *_i32(a,uint32(int32(uint32(aE)>>(uint(aB)%32))&i)+uint32(_consts[279]))
fo= *_i32(a,uint32(int32(uint32(aG)>>(uint(aD)%32))&i)+uint32(_consts[280]))
fp= *_i32(a,uint32(int32(uint32(aA)>>(uint(aF)%32))&i)+uint32(_consts[281]))
fq= *_i32(a,uint32(aC&aH<<(uint(aI)%32))+uint32(_consts[282]))
*_i32(a,uint32(ax)+8)=fm^(fn^(fo^(fp^fq)))
fr= *_i32(a,uint32(az)+12)
fs= *_i32(a,uint32(int32(uint32(aC)>>(uint(aB)%32))&i)+uint32(_consts[279]))
ft= *_i32(a,uint32(int32(uint32(aE)>>(uint(aD)%32))&i)+uint32(_consts[280]))
fu= *_i32(a,uint32(int32(uint32(aG)>>(uint(aF)%32))&i)+uint32(_consts[281]))
fv= *_i32(a,uint32(aA&aH<<(uint(aI)%32))+uint32(_consts[282]))
*_i32(a,uint32(ax)+12)=fr^(fs^(ft^(fu^fv)))
lL= *_i64(a,uint32(b)+528)
*_i64(a,uint32(A))=lL
lM= *_i64(a,uint32(b)+536)
*_i64(a,uint32(A)+8)=lM
lN= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+240)=lN
lO= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+248)=lO
lP= *_i64(a,uint32(z))
*_i64(a,uint32(b)+224)=lP
lQ= *_i64(a,uint32(z)+8)
*_i64(a,uint32(b)+232)=lQ
aJ=b+528
aK=b+240
aL=b+224
fw= *_i32(a,uint32(aL))
aM= *_i32(a,uint32(aK)+12)
aN=22
j=1020
fx= *_i32(a,uint32(int32(uint32(aM)>>(uint(aN)%32))&j)+uint32(_consts[279]))
aO= *_i32(a,uint32(aK)+8)
aP=14
fy= *_i32(a,uint32(int32(uint32(aO)>>(uint(aP)%32))&j)+uint32(_consts[280]))
aQ= *_i32(a,uint32(aK)+4)
aR=6
fz= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aR)%32))&j)+uint32(_consts[281]))
aS= *_i32(a,uint32(aK))
aT=255
aU=2
fA= *_i32(a,uint32(aS&aT<<(uint(aU)%32))+uint32(_consts[282]))
*_i32(a,uint32(aJ))=fw^(fx^(fy^(fz^fA)))
fB= *_i32(a,uint32(aL)+4)
fC= *_i32(a,uint32(int32(uint32(aS)>>(uint(aN)%32))&j)+uint32(_consts[279]))
fD= *_i32(a,uint32(int32(uint32(aM)>>(uint(aP)%32))&j)+uint32(_consts[280]))
fE= *_i32(a,uint32(int32(uint32(aO)>>(uint(aR)%32))&j)+uint32(_consts[281]))
fF= *_i32(a,uint32(aQ&aT<<(uint(aU)%32))+uint32(_consts[282]))
*_i32(a,uint32(aJ)+4)=fB^(fC^(fD^(fE^fF)))
fG= *_i32(a,uint32(aL)+8)
fH= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aN)%32))&j)+uint32(_consts[279]))
fI= *_i32(a,uint32(int32(uint32(aS)>>(uint(aP)%32))&j)+uint32(_consts[280]))
fJ= *_i32(a,uint32(int32(uint32(aM)>>(uint(aR)%32))&j)+uint32(_consts[281]))
fK= *_i32(a,uint32(aO&aT<<(uint(aU)%32))+uint32(_consts[282]))
*_i32(a,uint32(aJ)+8)=fG^(fH^(fI^(fJ^fK)))
fL= *_i32(a,uint32(aL)+12)
fM= *_i32(a,uint32(int32(uint32(aO)>>(uint(aN)%32))&j)+uint32(_consts[279]))
fN= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aP)%32))&j)+uint32(_consts[280]))
fO= *_i32(a,uint32(int32(uint32(aS)>>(uint(aR)%32))&j)+uint32(_consts[281]))
fP= *_i32(a,uint32(aM&aT<<(uint(aU)%32))+uint32(_consts[282]))
*_i32(a,uint32(aJ)+12)=fL^(fM^(fN^(fO^fP)))
lR= *_i64(a,uint32(b)+536)
*_i64(a,uint32(z)+8)=lR
lS= *_i64(a,uint32(b)+528)
*_i64(a,uint32(z))=lS
lT= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+208)=lT
lU= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+216)=lU
lV= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+192)=lV
lW= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+200)=lW
aV=b+528
aW=b+208
aX=b+192
fQ= *_i32(a,uint32(aX))
aY= *_i32(a,uint32(aW)+12)
aZ=22
k=1020
fR= *_i32(a,uint32(int32(uint32(aY)>>(uint(aZ)%32))&k)+uint32(_consts[279]))
a0= *_i32(a,uint32(aW)+8)
a1=14
fS= *_i32(a,uint32(int32(uint32(a0)>>(uint(a1)%32))&k)+uint32(_consts[280]))
a2= *_i32(a,uint32(aW)+4)
a3=6
fT= *_i32(a,uint32(int32(uint32(a2)>>(uint(a3)%32))&k)+uint32(_consts[281]))
a4= *_i32(a,uint32(aW))
a5=255
a6=2
fU= *_i32(a,uint32(a4&a5<<(uint(a6)%32))+uint32(_consts[282]))
*_i32(a,uint32(aV))=fQ^(fR^(fS^(fT^fU)))
fV= *_i32(a,uint32(aX)+4)
fW= *_i32(a,uint32(int32(uint32(a4)>>(uint(aZ)%32))&k)+uint32(_consts[279]))
fX= *_i32(a,uint32(int32(uint32(aY)>>(uint(a1)%32))&k)+uint32(_consts[280]))
fY= *_i32(a,uint32(int32(uint32(a0)>>(uint(a3)%32))&k)+uint32(_consts[281]))
fZ= *_i32(a,uint32(a2&a5<<(uint(a6)%32))+uint32(_consts[282]))
*_i32(a,uint32(aV)+4)=fV^(fW^(fX^(fY^fZ)))
f0= *_i32(a,uint32(aX)+8)
f1= *_i32(a,uint32(int32(uint32(a2)>>(uint(aZ)%32))&k)+uint32(_consts[279]))
f2= *_i32(a,uint32(int32(uint32(a4)>>(uint(a1)%32))&k)+uint32(_consts[280]))
f3= *_i32(a,uint32(int32(uint32(aY)>>(uint(a3)%32))&k)+uint32(_consts[281]))
f4= *_i32(a,uint32(a0&a5<<(uint(a6)%32))+uint32(_consts[282]))
*_i32(a,uint32(aV)+8)=f0^(f1^(f2^(f3^f4)))
f5= *_i32(a,uint32(aX)+12)
f6= *_i32(a,uint32(int32(uint32(a0)>>(uint(aZ)%32))&k)+uint32(_consts[279]))
f7= *_i32(a,uint32(int32(uint32(a2)>>(uint(a1)%32))&k)+uint32(_consts[280]))
f8= *_i32(a,uint32(int32(uint32(a4)>>(uint(a3)%32))&k)+uint32(_consts[281]))
f9= *_i32(a,uint32(aY&a5<<(uint(a6)%32))+uint32(_consts[282]))
*_i32(a,uint32(aV)+12)=f5^(f6^(f7^(f8^f9)))
ga= *_i32(a,uint32(b)+540)
*_i32(a,uint32(b)+444)=ed^ga
gb= *_i32(a,uint32(b)+536)
*_i32(a,uint32(b)+440)=ec^gb
gc= *_i32(a,uint32(b)+532)
*_i32(a,uint32(b)+436)=eb^gc
gd= *_i32(a,uint32(b)+528)
*_i32(a,uint32(b)+432)=ea^gd
dI=K+16
if uint32(K+32)<=uint32(l6){K=dI
goto r
}
dJ=dI
goto g
h:dK=16-F
if dK!=0{goto s
}
t:if F!=0{goto u
}
v:ge= *_i32(a,uint32(b)+416)
gf= *_i32(a,uint32(b)+420)
gg= *_i32(a,uint32(b)+424)
gh= *_i32(a,uint32(b)+428)
d7= *_i64(a,uint32(b)+520)
*_i64(a,uint32(b)+392)=d7
d8= *_i64(a,uint32(b)+512)
*_i64(a,uint32(b)+384)=d8
lX= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+176)=lX
lY= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+184)=lY
*_i64(a,uint32(b)+160)=d8
*_i64(a,uint32(b)+168)=d7
a7=b+528
a8=b+176
a9=b+160
gi= *_i32(a,uint32(a9))
ba= *_i32(a,uint32(a8)+12)
bb=22
l=1020
gj= *_i32(a,uint32(int32(uint32(ba)>>(uint(bb)%32))&l)+uint32(_consts[279]))
bc= *_i32(a,uint32(a8)+8)
bd=14
gk= *_i32(a,uint32(int32(uint32(bc)>>(uint(bd)%32))&l)+uint32(_consts[280]))
be= *_i32(a,uint32(a8)+4)
bf=6
gl= *_i32(a,uint32(int32(uint32(be)>>(uint(bf)%32))&l)+uint32(_consts[281]))
bg= *_i32(a,uint32(a8))
bh=255
bi=2
gm= *_i32(a,uint32(bg&bh<<(uint(bi)%32))+uint32(_consts[282]))
*_i32(a,uint32(a7))=gi^(gj^(gk^(gl^gm)))
gn= *_i32(a,uint32(a9)+4)
gp= *_i32(a,uint32(int32(uint32(bg)>>(uint(bb)%32))&l)+uint32(_consts[279]))
gq= *_i32(a,uint32(int32(uint32(ba)>>(uint(bd)%32))&l)+uint32(_consts[280]))
gr= *_i32(a,uint32(int32(uint32(bc)>>(uint(bf)%32))&l)+uint32(_consts[281]))
gs= *_i32(a,uint32(be&bh<<(uint(bi)%32))+uint32(_consts[282]))
*_i32(a,uint32(a7)+4)=gn^(gp^(gq^(gr^gs)))
gt= *_i32(a,uint32(a9)+8)
gu= *_i32(a,uint32(int32(uint32(be)>>(uint(bb)%32))&l)+uint32(_consts[279]))
gv= *_i32(a,uint32(int32(uint32(bg)>>(uint(bd)%32))&l)+uint32(_consts[280]))
gw= *_i32(a,uint32(int32(uint32(ba)>>(uint(bf)%32))&l)+uint32(_consts[281]))
gx= *_i32(a,uint32(bc&bh<<(uint(bi)%32))+uint32(_consts[282]))
*_i32(a,uint32(a7)+8)=gt^(gu^(gv^(gw^gx)))
gy= *_i32(a,uint32(a9)+12)
gz= *_i32(a,uint32(int32(uint32(bc)>>(uint(bb)%32))&l)+uint32(_consts[279]))
gA= *_i32(a,uint32(int32(uint32(be)>>(uint(bd)%32))&l)+uint32(_consts[280]))
gB= *_i32(a,uint32(int32(uint32(bg)>>(uint(bf)%32))&l)+uint32(_consts[281]))
gC= *_i32(a,uint32(ba&bh<<(uint(bi)%32))+uint32(_consts[282]))
*_i32(a,uint32(a7)+12)=gy^(gz^(gA^(gB^gC)))
lZ= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+520)=lZ
l9= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+512)=l9
ma= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b)+144)=ma
mb= *_i64(a,uint32(b)+488)
*_i64(a,uint32(b)+152)=mb
mc= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+128)=mc
md= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+136)=md
bj=b+528
bk=b+144
bl=b+128
gD= *_i32(a,uint32(bl))
bm= *_i32(a,uint32(bk)+12)
bn=22
n=1020
gE= *_i32(a,uint32(int32(uint32(bm)>>(uint(bn)%32))&n)+uint32(_consts[279]))
bo= *_i32(a,uint32(bk)+8)
bp=14
gF= *_i32(a,uint32(int32(uint32(bo)>>(uint(bp)%32))&n)+uint32(_consts[280]))
bq= *_i32(a,uint32(bk)+4)
br=6
gG= *_i32(a,uint32(int32(uint32(bq)>>(uint(br)%32))&n)+uint32(_consts[281]))
bs= *_i32(a,uint32(bk))
bt=255
bu=2
gH= *_i32(a,uint32(bs&bt<<(uint(bu)%32))+uint32(_consts[282]))
*_i32(a,uint32(bj))=gD^(gE^(gF^(gG^gH)))
gI= *_i32(a,uint32(bl)+4)
gJ= *_i32(a,uint32(int32(uint32(bs)>>(uint(bn)%32))&n)+uint32(_consts[279]))
gK= *_i32(a,uint32(int32(uint32(bm)>>(uint(bp)%32))&n)+uint32(_consts[280]))
gL= *_i32(a,uint32(int32(uint32(bo)>>(uint(br)%32))&n)+uint32(_consts[281]))
gM= *_i32(a,uint32(bq&bt<<(uint(bu)%32))+uint32(_consts[282]))
*_i32(a,uint32(bj)+4)=gI^(gJ^(gK^(gL^gM)))
gN= *_i32(a,uint32(bl)+8)
gO= *_i32(a,uint32(int32(uint32(bq)>>(uint(bn)%32))&n)+uint32(_consts[279]))
gP= *_i32(a,uint32(int32(uint32(bs)>>(uint(bp)%32))&n)+uint32(_consts[280]))
gQ= *_i32(a,uint32(int32(uint32(bm)>>(uint(br)%32))&n)+uint32(_consts[281]))
gR= *_i32(a,uint32(bo&bt<<(uint(bu)%32))+uint32(_consts[282]))
*_i32(a,uint32(bj)+8)=gN^(gO^(gP^(gQ^gR)))
gS= *_i32(a,uint32(bl)+12)
gT= *_i32(a,uint32(int32(uint32(bo)>>(uint(bn)%32))&n)+uint32(_consts[279]))
gU= *_i32(a,uint32(int32(uint32(bq)>>(uint(bp)%32))&n)+uint32(_consts[280]))
gV= *_i32(a,uint32(int32(uint32(bs)>>(uint(br)%32))&n)+uint32(_consts[281]))
gW= *_i32(a,uint32(bm&bt<<(uint(bu)%32))+uint32(_consts[282]))
*_i32(a,uint32(bj)+12)=gS^(gT^(gU^(gV^gW)))
me= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+504)=me
mf= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+496)=mf
mg= *_i64(a,uint32(b)+464)
*_i64(a,uint32(b)+112)=mg
mh= *_i64(a,uint32(b)+472)
*_i64(a,uint32(b)+120)=mh
mi= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b)+96)=mi
mj= *_i64(a,uint32(b)+488)
*_i64(a,uint32(b)+104)=mj
bv=b+528
bw=b+112
bx=b+96
gX= *_i32(a,uint32(bx))
by= *_i32(a,uint32(bw)+12)
bz=22
o=1020
gY= *_i32(a,uint32(int32(uint32(by)>>(uint(bz)%32))&o)+uint32(_consts[279]))
bA= *_i32(a,uint32(bw)+8)
bB=14
gZ= *_i32(a,uint32(int32(uint32(bA)>>(uint(bB)%32))&o)+uint32(_consts[280]))
bC= *_i32(a,uint32(bw)+4)
bD=6
g0= *_i32(a,uint32(int32(uint32(bC)>>(uint(bD)%32))&o)+uint32(_consts[281]))
bE= *_i32(a,uint32(bw))
bF=255
bG=2
g1= *_i32(a,uint32(bE&bF<<(uint(bG)%32))+uint32(_consts[282]))
*_i32(a,uint32(bv))=gX^(gY^(gZ^(g0^g1)))
g2= *_i32(a,uint32(bx)+4)
g3= *_i32(a,uint32(int32(uint32(bE)>>(uint(bz)%32))&o)+uint32(_consts[279]))
g4= *_i32(a,uint32(int32(uint32(by)>>(uint(bB)%32))&o)+uint32(_consts[280]))
g5= *_i32(a,uint32(int32(uint32(bA)>>(uint(bD)%32))&o)+uint32(_consts[281]))
g6= *_i32(a,uint32(bC&bF<<(uint(bG)%32))+uint32(_consts[282]))
*_i32(a,uint32(bv)+4)=g2^(g3^(g4^(g5^g6)))
g7= *_i32(a,uint32(bx)+8)
g8= *_i32(a,uint32(int32(uint32(bC)>>(uint(bz)%32))&o)+uint32(_consts[279]))
g9= *_i32(a,uint32(int32(uint32(bE)>>(uint(bB)%32))&o)+uint32(_consts[280]))
ha= *_i32(a,uint32(int32(uint32(by)>>(uint(bD)%32))&o)+uint32(_consts[281]))
hb= *_i32(a,uint32(bA&bF<<(uint(bG)%32))+uint32(_consts[282]))
*_i32(a,uint32(bv)+8)=g7^(g8^(g9^(ha^hb)))
hc= *_i32(a,uint32(bx)+12)
hd= *_i32(a,uint32(int32(uint32(bA)>>(uint(bz)%32))&o)+uint32(_consts[279]))
he= *_i32(a,uint32(int32(uint32(bC)>>(uint(bB)%32))&o)+uint32(_consts[280]))
hf= *_i32(a,uint32(int32(uint32(bE)>>(uint(bD)%32))&o)+uint32(_consts[281]))
hg= *_i32(a,uint32(by&bF<<(uint(bG)%32))+uint32(_consts[282]))
*_i32(a,uint32(bv)+12)=hc^(hd^(he^(hf^hg)))
mk= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+488)=mk
ml= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+480)=ml
mm= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+80)=mm
mn= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+88)=mn
mo= *_i64(a,uint32(b)+464)
*_i64(a,uint32(b)+64)=mo
mp= *_i64(a,uint32(b)+472)
*_i64(a,uint32(b)+72)=mp
bH=b+528
bI=b+80
bJ=b- -64
hh= *_i32(a,uint32(bJ))
bK= *_i32(a,uint32(bI)+12)
bL=22
p=1020
hi= *_i32(a,uint32(int32(uint32(bK)>>(uint(bL)%32))&p)+uint32(_consts[279]))
bM= *_i32(a,uint32(bI)+8)
bN=14
hj= *_i32(a,uint32(int32(uint32(bM)>>(uint(bN)%32))&p)+uint32(_consts[280]))
bO= *_i32(a,uint32(bI)+4)
bP=6
hk= *_i32(a,uint32(int32(uint32(bO)>>(uint(bP)%32))&p)+uint32(_consts[281]))
bQ= *_i32(a,uint32(bI))
bR=255
bS=2
hl= *_i32(a,uint32(bQ&bR<<(uint(bS)%32))+uint32(_consts[282]))
*_i32(a,uint32(bH))=hh^(hi^(hj^(hk^hl)))
hm= *_i32(a,uint32(bJ)+4)
hn= *_i32(a,uint32(int32(uint32(bQ)>>(uint(bL)%32))&p)+uint32(_consts[279]))
ho= *_i32(a,uint32(int32(uint32(bK)>>(uint(bN)%32))&p)+uint32(_consts[280]))
hp= *_i32(a,uint32(int32(uint32(bM)>>(uint(bP)%32))&p)+uint32(_consts[281]))
hq= *_i32(a,uint32(bO&bR<<(uint(bS)%32))+uint32(_consts[282]))
*_i32(a,uint32(bH)+4)=hm^(hn^(ho^(hp^hq)))
hr= *_i32(a,uint32(bJ)+8)
hs= *_i32(a,uint32(int32(uint32(bO)>>(uint(bL)%32))&p)+uint32(_consts[279]))
ht= *_i32(a,uint32(int32(uint32(bQ)>>(uint(bN)%32))&p)+uint32(_consts[280]))
hu= *_i32(a,uint32(int32(uint32(bK)>>(uint(bP)%32))&p)+uint32(_consts[281]))
hv= *_i32(a,uint32(bM&bR<<(uint(bS)%32))+uint32(_consts[282]))
*_i32(a,uint32(bH)+8)=hr^(hs^(ht^(hu^hv)))
hw= *_i32(a,uint32(bJ)+12)
hx= *_i32(a,uint32(int32(uint32(bM)>>(uint(bL)%32))&p)+uint32(_consts[279]))
hy= *_i32(a,uint32(int32(uint32(bO)>>(uint(bN)%32))&p)+uint32(_consts[280]))
hz= *_i32(a,uint32(int32(uint32(bQ)>>(uint(bP)%32))&p)+uint32(_consts[281]))
hA= *_i32(a,uint32(bK&bR<<(uint(bS)%32))+uint32(_consts[282]))
*_i32(a,uint32(bH)+12)=hw^(hx^(hy^(hz^hA)))
mq= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+472)=mq
mr= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+464)=mr
ms= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+48)=ms
mt= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+56)=mt
mu= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+32)=mu
mv= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+40)=mv
bT=b+528
bU=b+48
bV=b+32
hB= *_i32(a,uint32(bV))
bW= *_i32(a,uint32(bU)+12)
bX=22
q=1020
hC= *_i32(a,uint32(int32(uint32(bW)>>(uint(bX)%32))&q)+uint32(_consts[279]))
bY= *_i32(a,uint32(bU)+8)
bZ=14
hD= *_i32(a,uint32(int32(uint32(bY)>>(uint(bZ)%32))&q)+uint32(_consts[280]))
b0= *_i32(a,uint32(bU)+4)
b1=6
hE= *_i32(a,uint32(int32(uint32(b0)>>(uint(b1)%32))&q)+uint32(_consts[281]))
b2= *_i32(a,uint32(bU))
b3=255
b4=2
hF= *_i32(a,uint32(b2&b3<<(uint(b4)%32))+uint32(_consts[282]))
*_i32(a,uint32(bT))=hB^(hC^(hD^(hE^hF)))
hG= *_i32(a,uint32(bV)+4)
hH= *_i32(a,uint32(int32(uint32(b2)>>(uint(bX)%32))&q)+uint32(_consts[279]))
hI= *_i32(a,uint32(int32(uint32(bW)>>(uint(bZ)%32))&q)+uint32(_consts[280]))
hJ= *_i32(a,uint32(int32(uint32(bY)>>(uint(b1)%32))&q)+uint32(_consts[281]))
hK= *_i32(a,uint32(b0&b3<<(uint(b4)%32))+uint32(_consts[282]))
*_i32(a,uint32(bT)+4)=hG^(hH^(hI^(hJ^hK)))
hL= *_i32(a,uint32(bV)+8)
hM= *_i32(a,uint32(int32(uint32(b0)>>(uint(bX)%32))&q)+uint32(_consts[279]))
hN= *_i32(a,uint32(int32(uint32(b2)>>(uint(bZ)%32))&q)+uint32(_consts[280]))
hO= *_i32(a,uint32(int32(uint32(bW)>>(uint(b1)%32))&q)+uint32(_consts[281]))
hP= *_i32(a,uint32(bY&b3<<(uint(b4)%32))+uint32(_consts[282]))
*_i32(a,uint32(bT)+8)=hL^(hM^(hN^(hO^hP)))
hQ= *_i32(a,uint32(bV)+12)
hR= *_i32(a,uint32(int32(uint32(bY)>>(uint(bX)%32))&q)+uint32(_consts[279]))
hS= *_i32(a,uint32(int32(uint32(b0)>>(uint(bZ)%32))&q)+uint32(_consts[280]))
hT= *_i32(a,uint32(int32(uint32(b2)>>(uint(b1)%32))&q)+uint32(_consts[281]))
hU= *_i32(a,uint32(bW&b3<<(uint(b4)%32))+uint32(_consts[282]))
*_i32(a,uint32(bT)+12)=hQ^(hR^(hS^(hT^hU)))
mw= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+456)=mw
mx= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+448)=mx
my= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+16)=my
mz= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+24)=mz
mA= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b))=mA
mB= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+8)=mB
b5=b+528
b6=b+16
hV= *_i32(a,uint32(b))
b7= *_i32(a,uint32(b6)+12)
b8=22
r=1020
hW= *_i32(a,uint32(int32(uint32(b7)>>(uint(b8)%32))&r)+uint32(_consts[279]))
b9= *_i32(a,uint32(b6)+8)
ca=14
hX= *_i32(a,uint32(int32(uint32(b9)>>(uint(ca)%32))&r)+uint32(_consts[280]))
cb= *_i32(a,uint32(b6)+4)
cc=6
hY= *_i32(a,uint32(int32(uint32(cb)>>(uint(cc)%32))&r)+uint32(_consts[281]))
cd= *_i32(a,uint32(b6))
ce=255
cf=2
hZ= *_i32(a,uint32(cd&ce<<(uint(cf)%32))+uint32(_consts[282]))
*_i32(a,uint32(b5))=hV^(hW^(hX^(hY^hZ)))
h0= *_i32(a,uint32(b)+4)
h1= *_i32(a,uint32(int32(uint32(cd)>>(uint(b8)%32))&r)+uint32(_consts[279]))
h2= *_i32(a,uint32(int32(uint32(b7)>>(uint(ca)%32))&r)+uint32(_consts[280]))
h3= *_i32(a,uint32(int32(uint32(b9)>>(uint(cc)%32))&r)+uint32(_consts[281]))
h4= *_i32(a,uint32(cb&ce<<(uint(cf)%32))+uint32(_consts[282]))
*_i32(a,uint32(b5)+4)=h0^(h1^(h2^(h3^h4)))
h5= *_i32(a,uint32(b)+8)
h6= *_i32(a,uint32(int32(uint32(cb)>>(uint(b8)%32))&r)+uint32(_consts[279]))
h7= *_i32(a,uint32(int32(uint32(cd)>>(uint(ca)%32))&r)+uint32(_consts[280]))
h8= *_i32(a,uint32(int32(uint32(b7)>>(uint(cc)%32))&r)+uint32(_consts[281]))
h9= *_i32(a,uint32(b9&ce<<(uint(cf)%32))+uint32(_consts[282]))
*_i32(a,uint32(b5)+8)=h5^(h6^(h7^(h8^h9)))
ia= *_i32(a,uint32(b)+12)
ib= *_i32(a,uint32(int32(uint32(b9)>>(uint(b8)%32))&r)+uint32(_consts[279]))
ic= *_i32(a,uint32(int32(uint32(cb)>>(uint(ca)%32))&r)+uint32(_consts[280]))
id= *_i32(a,uint32(int32(uint32(cd)>>(uint(cc)%32))&r)+uint32(_consts[281]))
ie= *_i32(a,uint32(b7&ce<<(uint(cf)%32))+uint32(_consts[282]))
*_i32(a,uint32(b5)+12)=ia^(ib^(ic^(id^ie)))
ig= *_i32(a,uint32(b)+540)
*_i32(a,uint32(b)+444)=gh^ig
ih= *_i32(a,uint32(b)+536)
*_i32(a,uint32(b)+440)=gg^ih
ii= *_i32(a,uint32(b)+532)
*_i32(a,uint32(b)+436)=gf^ii
ij= *_i32(a,uint32(b)+528)
*_i32(a,uint32(b)+432)=ge^ij
goto i
s:base.MemoryFill(m,b+416|F,int32(0),dK)
goto t
u:base.MemoryCopy(m,b+416,l5+dJ,F)
goto v
j:dL=0
if uint32(l2)<16{H=dL
goto a
}
G=dL
w:Fn36886(m,l0+G,l1+G,b+432)
a=m.M
dM=G+16
if uint32(G+32)<=uint32(l2){G=dM
goto w
}
H=dM
goto a
l:if l0!=0{goto x
}
dP=b+528
y:y=b+432
ik=m.G0
c=ik-240
m.G0=c
dQ=c+192+E
dE=16-E
dR=0
dS=base.B2i32(dE==dR)
if dS==dR{goto z
}
A:dT=0
dU=base.B2i32(E==dT)
if dU==dT{goto B
}
C:ch=b+448
il= *_i32(a,uint32(ch))
ci=y- -64
im= *_i32(a,uint32(ci))
cj=b+512
in= *_i32(a,uint32(cj))
ck=b+464
io= *_i32(a,uint32(ck))
cl=b+480
ip= *_i32(a,uint32(cl))
iq= *_i32(a,uint32(b+452))
ir= *_i32(a,uint32(b+500))
is= *_i32(a,uint32(b+516))
it= *_i32(a,uint32(b+468))
iu= *_i32(a,uint32(b+484))
cm=b+456
iv= *_i32(a,uint32(cm))
cn=b+504
iw= *_i32(a,uint32(cn))
co=b+520
ix= *_i32(a,uint32(co))
cp=b+472
iy= *_i32(a,uint32(cp))
cq=b+488
iz= *_i32(a,uint32(cq))
iA= *_i32(a,uint32(c)+192)
iB= *_i32(a,uint32(c)+196)
iC= *_i32(a,uint32(c)+200)
iD= *_i32(a,uint32(b+476))
iE= *_i32(a,uint32(b+492))
iF= *_i32(a,uint32(b+460))
iG= *_i32(a,uint32(b+508))
iH= *_i32(a,uint32(b+524))
iI= *_i32(a,uint32(c)+204)
*_i32(a,uint32(c)+204)=iD&iE^(iF^(iG^(iH^iI)))
*_i32(a,uint32(c)+200)=iy&iz^(iv^(iw^(ix^iC)))
*_i32(a,uint32(c)+196)=it&iu^(iq^(ir^(is^iB)))
*_i32(a,uint32(c)+192)=io&ip^(il^(im^(in^iA)))
if dS==0{goto D
}
E:if dU==0{goto F
}
G:iJ= *_i32(a,uint32(c)+192)
iK= *_i32(a,uint32(c)+196)
iL= *_i32(a,uint32(c)+200)
iM= *_i32(a,uint32(c)+204)
mC= *_i64(a,uint32(co))
*_i64(a,uint32(c)+232)=mC
mD= *_i64(a,uint32(cj))
*_i64(a,uint32(c)+224)=mD
mE= *_i64(a,uint32(ci))
*_i64(a,uint32(c)+176)=mE
mF= *_i64(a,uint32(cn))
*_i64(a,uint32(c)+184)=mF
mG= *_i64(a,uint32(cj))
*_i64(a,uint32(c)+160)=mG
mH= *_i64(a,uint32(co))
*_i64(a,uint32(c)+168)=mH
cr=c+208
cs=c+176
ct=c+160
iN= *_i32(a,uint32(ct))
cu= *_i32(a,uint32(cs)+12)
cv=22
s=1020
iO= *_i32(a,uint32(int32(uint32(cu)>>(uint(cv)%32))&s)+uint32(_consts[279]))
cw= *_i32(a,uint32(cs)+8)
cx=14
iP= *_i32(a,uint32(int32(uint32(cw)>>(uint(cx)%32))&s)+uint32(_consts[280]))
cy= *_i32(a,uint32(cs)+4)
cz=6
iQ= *_i32(a,uint32(int32(uint32(cy)>>(uint(cz)%32))&s)+uint32(_consts[281]))
cA= *_i32(a,uint32(cs))
cB=255
cC=2
iR= *_i32(a,uint32(cA&cB<<(uint(cC)%32))+uint32(_consts[282]))
*_i32(a,uint32(cr))=iN^(iO^(iP^(iQ^iR)))
iS= *_i32(a,uint32(ct)+4)
iT= *_i32(a,uint32(int32(uint32(cA)>>(uint(cv)%32))&s)+uint32(_consts[279]))
iU= *_i32(a,uint32(int32(uint32(cu)>>(uint(cx)%32))&s)+uint32(_consts[280]))
iV= *_i32(a,uint32(int32(uint32(cw)>>(uint(cz)%32))&s)+uint32(_consts[281]))
iW= *_i32(a,uint32(cy&cB<<(uint(cC)%32))+uint32(_consts[282]))
*_i32(a,uint32(cr)+4)=iS^(iT^(iU^(iV^iW)))
iX= *_i32(a,uint32(ct)+8)
iY= *_i32(a,uint32(int32(uint32(cy)>>(uint(cv)%32))&s)+uint32(_consts[279]))
iZ= *_i32(a,uint32(int32(uint32(cA)>>(uint(cx)%32))&s)+uint32(_consts[280]))
i0= *_i32(a,uint32(int32(uint32(cu)>>(uint(cz)%32))&s)+uint32(_consts[281]))
i1= *_i32(a,uint32(cw&cB<<(uint(cC)%32))+uint32(_consts[282]))
*_i32(a,uint32(cr)+8)=iX^(iY^(iZ^(i0^i1)))
i2= *_i32(a,uint32(ct)+12)
i3= *_i32(a,uint32(int32(uint32(cw)>>(uint(cv)%32))&s)+uint32(_consts[279]))
i4= *_i32(a,uint32(int32(uint32(cy)>>(uint(cx)%32))&s)+uint32(_consts[280]))
i5= *_i32(a,uint32(int32(uint32(cA)>>(uint(cz)%32))&s)+uint32(_consts[281]))
i6= *_i32(a,uint32(cu&cB<<(uint(cC)%32))+uint32(_consts[282]))
*_i32(a,uint32(cr)+12)=i2^(i3^(i4^(i5^i6)))
mI= *_i64(a,uint32(c)+216)
*_i64(a,uint32(co))=mI
mJ= *_i64(a,uint32(c)+208)
*_i64(a,uint32(cj))=mJ
mK= *_i64(a,uint32(cl))
*_i64(a,uint32(c)+144)=mK
mL= *_i64(a,uint32(cq))
*_i64(a,uint32(c)+152)=mL
mM= *_i64(a,uint32(ci))
*_i64(a,uint32(c)+128)=mM
mN= *_i64(a,uint32(cn))
*_i64(a,uint32(c)+136)=mN
cD=c+208
cE=c+144
cF=c+128
i7= *_i32(a,uint32(cF))
cG= *_i32(a,uint32(cE)+12)
cH=22
t=1020
i8= *_i32(a,uint32(int32(uint32(cG)>>(uint(cH)%32))&t)+uint32(_consts[279]))
cI= *_i32(a,uint32(cE)+8)
cJ=14
i9= *_i32(a,uint32(int32(uint32(cI)>>(uint(cJ)%32))&t)+uint32(_consts[280]))
cK= *_i32(a,uint32(cE)+4)
cL=6
ja= *_i32(a,uint32(int32(uint32(cK)>>(uint(cL)%32))&t)+uint32(_consts[281]))
cM= *_i32(a,uint32(cE))
cN=255
cO=2
jb= *_i32(a,uint32(cM&cN<<(uint(cO)%32))+uint32(_consts[282]))
*_i32(a,uint32(cD))=i7^(i8^(i9^(ja^jb)))
jc= *_i32(a,uint32(cF)+4)
jd= *_i32(a,uint32(int32(uint32(cM)>>(uint(cH)%32))&t)+uint32(_consts[279]))
je= *_i32(a,uint32(int32(uint32(cG)>>(uint(cJ)%32))&t)+uint32(_consts[280]))
jf= *_i32(a,uint32(int32(uint32(cI)>>(uint(cL)%32))&t)+uint32(_consts[281]))
jg= *_i32(a,uint32(cK&cN<<(uint(cO)%32))+uint32(_consts[282]))
*_i32(a,uint32(cD)+4)=jc^(jd^(je^(jf^jg)))
jh= *_i32(a,uint32(cF)+8)
ji= *_i32(a,uint32(int32(uint32(cK)>>(uint(cH)%32))&t)+uint32(_consts[279]))
jj= *_i32(a,uint32(int32(uint32(cM)>>(uint(cJ)%32))&t)+uint32(_consts[280]))
jk= *_i32(a,uint32(int32(uint32(cG)>>(uint(cL)%32))&t)+uint32(_consts[281]))
jl= *_i32(a,uint32(cI&cN<<(uint(cO)%32))+uint32(_consts[282]))
*_i32(a,uint32(cD)+8)=jh^(ji^(jj^(jk^jl)))
jm= *_i32(a,uint32(cF)+12)
jn= *_i32(a,uint32(int32(uint32(cI)>>(uint(cH)%32))&t)+uint32(_consts[279]))
jo= *_i32(a,uint32(int32(uint32(cK)>>(uint(cJ)%32))&t)+uint32(_consts[280]))
jp= *_i32(a,uint32(int32(uint32(cM)>>(uint(cL)%32))&t)+uint32(_consts[281]))
jq= *_i32(a,uint32(cG&cN<<(uint(cO)%32))+uint32(_consts[282]))
*_i32(a,uint32(cD)+12)=jm^(jn^(jo^(jp^jq)))
mO= *_i64(a,uint32(c)+216)
*_i64(a,uint32(cn))=mO
mP= *_i64(a,uint32(c)+208)
*_i64(a,uint32(ci))=mP
mQ= *_i64(a,uint32(ck))
*_i64(a,uint32(c)+112)=mQ
mR= *_i64(a,uint32(cp))
*_i64(a,uint32(c)+120)=mR
mS= *_i64(a,uint32(cl))
*_i64(a,uint32(c)+96)=mS
mT= *_i64(a,uint32(cq))
*_i64(a,uint32(c)+104)=mT
cP=c+208
cQ=c+112
cR=c+96
jr= *_i32(a,uint32(cR))
cS= *_i32(a,uint32(cQ)+12)
cT=22
u=1020
js= *_i32(a,uint32(int32(uint32(cS)>>(uint(cT)%32))&u)+uint32(_consts[279]))
cU= *_i32(a,uint32(cQ)+8)
cV=14
jt= *_i32(a,uint32(int32(uint32(cU)>>(uint(cV)%32))&u)+uint32(_consts[280]))
cW= *_i32(a,uint32(cQ)+4)
cX=6
ju= *_i32(a,uint32(int32(uint32(cW)>>(uint(cX)%32))&u)+uint32(_consts[281]))
cY= *_i32(a,uint32(cQ))
cZ=255
c0=2
jv= *_i32(a,uint32(cY&cZ<<(uint(c0)%32))+uint32(_consts[282]))
*_i32(a,uint32(cP))=jr^(js^(jt^(ju^jv)))
jw= *_i32(a,uint32(cR)+4)
jx= *_i32(a,uint32(int32(uint32(cY)>>(uint(cT)%32))&u)+uint32(_consts[279]))
jy= *_i32(a,uint32(int32(uint32(cS)>>(uint(cV)%32))&u)+uint32(_consts[280]))
jz= *_i32(a,uint32(int32(uint32(cU)>>(uint(cX)%32))&u)+uint32(_consts[281]))
jA= *_i32(a,uint32(cW&cZ<<(uint(c0)%32))+uint32(_consts[282]))
*_i32(a,uint32(cP)+4)=jw^(jx^(jy^(jz^jA)))
jB= *_i32(a,uint32(cR)+8)
jC= *_i32(a,uint32(int32(uint32(cW)>>(uint(cT)%32))&u)+uint32(_consts[279]))
jD= *_i32(a,uint32(int32(uint32(cY)>>(uint(cV)%32))&u)+uint32(_consts[280]))
jE= *_i32(a,uint32(int32(uint32(cS)>>(uint(cX)%32))&u)+uint32(_consts[281]))
jF= *_i32(a,uint32(cU&cZ<<(uint(c0)%32))+uint32(_consts[282]))
*_i32(a,uint32(cP)+8)=jB^(jC^(jD^(jE^jF)))
jG= *_i32(a,uint32(cR)+12)
jH= *_i32(a,uint32(int32(uint32(cU)>>(uint(cT)%32))&u)+uint32(_consts[279]))
jI= *_i32(a,uint32(int32(uint32(cW)>>(uint(cV)%32))&u)+uint32(_consts[280]))
jJ= *_i32(a,uint32(int32(uint32(cY)>>(uint(cX)%32))&u)+uint32(_consts[281]))
jK= *_i32(a,uint32(cS&cZ<<(uint(c0)%32))+uint32(_consts[282]))
*_i32(a,uint32(cP)+12)=jG^(jH^(jI^(jJ^jK)))
mU= *_i64(a,uint32(c)+216)
*_i64(a,uint32(cq))=mU
mV= *_i64(a,uint32(c)+208)
*_i64(a,uint32(cl))=mV
mW= *_i64(a,uint32(ch))
*_i64(a,uint32(c)+80)=mW
mX= *_i64(a,uint32(cm))
*_i64(a,uint32(c)+88)=mX
mY= *_i64(a,uint32(ck))
*_i64(a,uint32(c)+64)=mY
mZ= *_i64(a,uint32(cp))
*_i64(a,uint32(c)+72)=mZ
c1=c+208
c2=c+80
c3=c- -64
jL= *_i32(a,uint32(c3))
c4= *_i32(a,uint32(c2)+12)
c5=22
v=1020
jM= *_i32(a,uint32(int32(uint32(c4)>>(uint(c5)%32))&v)+uint32(_consts[279]))
c6= *_i32(a,uint32(c2)+8)
c7=14
jN= *_i32(a,uint32(int32(uint32(c6)>>(uint(c7)%32))&v)+uint32(_consts[280]))
c8= *_i32(a,uint32(c2)+4)
c9=6
jO= *_i32(a,uint32(int32(uint32(c8)>>(uint(c9)%32))&v)+uint32(_consts[281]))
da= *_i32(a,uint32(c2))
db=255
dc=2
jP= *_i32(a,uint32(da&db<<(uint(dc)%32))+uint32(_consts[282]))
*_i32(a,uint32(c1))=jL^(jM^(jN^(jO^jP)))
jQ= *_i32(a,uint32(c3)+4)
jR= *_i32(a,uint32(int32(uint32(da)>>(uint(c5)%32))&v)+uint32(_consts[279]))
jS= *_i32(a,uint32(int32(uint32(c4)>>(uint(c7)%32))&v)+uint32(_consts[280]))
jT= *_i32(a,uint32(int32(uint32(c6)>>(uint(c9)%32))&v)+uint32(_consts[281]))
jU= *_i32(a,uint32(c8&db<<(uint(dc)%32))+uint32(_consts[282]))
*_i32(a,uint32(c1)+4)=jQ^(jR^(jS^(jT^jU)))
jV= *_i32(a,uint32(c3)+8)
jW= *_i32(a,uint32(int32(uint32(c8)>>(uint(c5)%32))&v)+uint32(_consts[279]))
jX= *_i32(a,uint32(int32(uint32(da)>>(uint(c7)%32))&v)+uint32(_consts[280]))
jY= *_i32(a,uint32(int32(uint32(c4)>>(uint(c9)%32))&v)+uint32(_consts[281]))
jZ= *_i32(a,uint32(c6&db<<(uint(dc)%32))+uint32(_consts[282]))
*_i32(a,uint32(c1)+8)=jV^(jW^(jX^(jY^jZ)))
j0= *_i32(a,uint32(c3)+12)
j1= *_i32(a,uint32(int32(uint32(c6)>>(uint(c5)%32))&v)+uint32(_consts[279]))
j2= *_i32(a,uint32(int32(uint32(c8)>>(uint(c7)%32))&v)+uint32(_consts[280]))
j3= *_i32(a,uint32(int32(uint32(da)>>(uint(c9)%32))&v)+uint32(_consts[281]))
j4= *_i32(a,uint32(c4&db<<(uint(dc)%32))+uint32(_consts[282]))
*_i32(a,uint32(c1)+12)=j0^(j1^(j2^(j3^j4)))
m0= *_i64(a,uint32(c)+216)
*_i64(a,uint32(cp))=m0
m1= *_i64(a,uint32(c)+208)
*_i64(a,uint32(ck))=m1
m2= *_i64(a,uint32(y))
*_i64(a,uint32(c)+48)=m2
m3= *_i64(a,uint32(y)+8)
*_i64(a,uint32(c)+56)=m3
m4= *_i64(a,uint32(ch))
*_i64(a,uint32(c)+32)=m4
m5= *_i64(a,uint32(cm))
*_i64(a,uint32(c)+40)=m5
dd=c+208
de=c+48
df=c+32
j5= *_i32(a,uint32(df))
dg= *_i32(a,uint32(de)+12)
dh=22
w=1020
j6= *_i32(a,uint32(int32(uint32(dg)>>(uint(dh)%32))&w)+uint32(_consts[279]))
di= *_i32(a,uint32(de)+8)
dj=14
j7= *_i32(a,uint32(int32(uint32(di)>>(uint(dj)%32))&w)+uint32(_consts[280]))
dk= *_i32(a,uint32(de)+4)
dl=6
j8= *_i32(a,uint32(int32(uint32(dk)>>(uint(dl)%32))&w)+uint32(_consts[281]))
dm= *_i32(a,uint32(de))
dn=255
do=2
j9= *_i32(a,uint32(dm&dn<<(uint(do)%32))+uint32(_consts[282]))
*_i32(a,uint32(dd))=j5^(j6^(j7^(j8^j9)))
ka= *_i32(a,uint32(df)+4)
kb= *_i32(a,uint32(int32(uint32(dm)>>(uint(dh)%32))&w)+uint32(_consts[279]))
kc= *_i32(a,uint32(int32(uint32(dg)>>(uint(dj)%32))&w)+uint32(_consts[280]))
kd= *_i32(a,uint32(int32(uint32(di)>>(uint(dl)%32))&w)+uint32(_consts[281]))
ke= *_i32(a,uint32(dk&dn<<(uint(do)%32))+uint32(_consts[282]))
*_i32(a,uint32(dd)+4)=ka^(kb^(kc^(kd^ke)))
kf= *_i32(a,uint32(df)+8)
kg= *_i32(a,uint32(int32(uint32(dk)>>(uint(dh)%32))&w)+uint32(_consts[279]))
kh= *_i32(a,uint32(int32(uint32(dm)>>(uint(dj)%32))&w)+uint32(_consts[280]))
ki= *_i32(a,uint32(int32(uint32(dg)>>(uint(dl)%32))&w)+uint32(_consts[281]))
kj= *_i32(a,uint32(di&dn<<(uint(do)%32))+uint32(_consts[282]))
*_i32(a,uint32(dd)+8)=kf^(kg^(kh^(ki^kj)))
kk= *_i32(a,uint32(df)+12)
kl= *_i32(a,uint32(int32(uint32(di)>>(uint(dh)%32))&w)+uint32(_consts[279]))
km= *_i32(a,uint32(int32(uint32(dk)>>(uint(dj)%32))&w)+uint32(_consts[280]))
kn= *_i32(a,uint32(int32(uint32(dm)>>(uint(dl)%32))&w)+uint32(_consts[281]))
ko= *_i32(a,uint32(dg&dn<<(uint(do)%32))+uint32(_consts[282]))
*_i32(a,uint32(dd)+12)=kk^(kl^(km^(kn^ko)))
m6= *_i64(a,uint32(c)+216)
*_i64(a,uint32(cm))=m6
m7= *_i64(a,uint32(c)+208)
*_i64(a,uint32(ch))=m7
m8= *_i64(a,uint32(c)+224)
*_i64(a,uint32(c)+16)=m8
m9= *_i64(a,uint32(c)+232)
*_i64(a,uint32(c)+24)=m9
na= *_i64(a,uint32(y))
*_i64(a,uint32(c))=na
nb= *_i64(a,uint32(y)+8)
*_i64(a,uint32(c)+8)=nb
dp=c+208
dq=c+16
kp= *_i32(a,uint32(c))
dr= *_i32(a,uint32(dq)+12)
ds=22
x=1020
kq= *_i32(a,uint32(int32(uint32(dr)>>(uint(ds)%32))&x)+uint32(_consts[279]))
dt= *_i32(a,uint32(dq)+8)
du=14
kr= *_i32(a,uint32(int32(uint32(dt)>>(uint(du)%32))&x)+uint32(_consts[280]))
dv= *_i32(a,uint32(dq)+4)
dw=6
ks= *_i32(a,uint32(int32(uint32(dv)>>(uint(dw)%32))&x)+uint32(_consts[281]))
dx= *_i32(a,uint32(dq))
dy=255
dz=2
kt= *_i32(a,uint32(dx&dy<<(uint(dz)%32))+uint32(_consts[282]))
*_i32(a,uint32(dp))=kp^(kq^(kr^(ks^kt)))
ku= *_i32(a,uint32(c)+4)
kv= *_i32(a,uint32(int32(uint32(dx)>>(uint(ds)%32))&x)+uint32(_consts[279]))
kw= *_i32(a,uint32(int32(uint32(dr)>>(uint(du)%32))&x)+uint32(_consts[280]))
kx= *_i32(a,uint32(int32(uint32(dt)>>(uint(dw)%32))&x)+uint32(_consts[281]))
ky= *_i32(a,uint32(dv&dy<<(uint(dz)%32))+uint32(_consts[282]))
*_i32(a,uint32(dp)+4)=ku^(kv^(kw^(kx^ky)))
kz= *_i32(a,uint32(c)+8)
kA= *_i32(a,uint32(int32(uint32(dv)>>(uint(ds)%32))&x)+uint32(_consts[279]))
kB= *_i32(a,uint32(int32(uint32(dx)>>(uint(du)%32))&x)+uint32(_consts[280]))
kC= *_i32(a,uint32(int32(uint32(dr)>>(uint(dw)%32))&x)+uint32(_consts[281]))
kD= *_i32(a,uint32(dt&dy<<(uint(dz)%32))+uint32(_consts[282]))
*_i32(a,uint32(dp)+8)=kz^(kA^(kB^(kC^kD)))
kE= *_i32(a,uint32(c)+12)
kF= *_i32(a,uint32(int32(uint32(dt)>>(uint(ds)%32))&x)+uint32(_consts[279]))
kG= *_i32(a,uint32(int32(uint32(dv)>>(uint(du)%32))&x)+uint32(_consts[280]))
kH= *_i32(a,uint32(int32(uint32(dx)>>(uint(dw)%32))&x)+uint32(_consts[281]))
kI= *_i32(a,uint32(dr&dy<<(uint(dz)%32))+uint32(_consts[282]))
*_i32(a,uint32(dp)+12)=kE^(kF^(kG^(kH^kI)))
kJ= *_i32(a,uint32(c)+220)
*_i32(a,uint32(y)+12)=iM^kJ
kK= *_i32(a,uint32(c)+216)
*_i32(a,uint32(y)+8)=iL^kK
kL= *_i32(a,uint32(c)+212)
*_i32(a,uint32(y)+4)=iK^kL
kM= *_i32(a,uint32(c)+208)
*_i32(a,uint32(y))=iJ^kM
m.G0=c+240
goto m
x:dP=l0+H
goto y
z:base.MemoryFill(m,dQ,int32(0),dE)
goto A
B:base.MemoryCopy(m,c+192,l1+H,E)
goto C
D:base.MemoryFill(m,dQ,int32(0),dE)
goto E
F:base.MemoryCopy(m,dP,c+192,E)
goto G
H:dD=0
goto b
c:if dF==0{goto H
}
dC=dF
goto p
o:d1=0
k5=m.G0
e=k5-16
*_i32(a,uint32(e)+12)=b+384
*_i32(a,uint32(e)+8)=l3
*_u16(a,uint32(e)+6)=uint16(d1)
dB=d1
I:k6=int32(*_u16(a,uint32(e)+6))
k7= *_i32(a,uint32(e)+12)
d2=k7+dB
k8=int32(*_u8(a,uint32(d2)))
k9= *_i32(a,uint32(e)+8)
d3=k9+dB
la=int32(*_u8(a,uint32(d3)))
lb=k6|(k8^la)
*_u16(a,uint32(e)+6)=uint16(lb)
lc=int32(*_u16(a,uint32(e)+6))
d4=1
ld=int32(*_u8(a,uint32(d2+d4)))
le=int32(*_u8(a,uint32(d3+d4)))
lf=lc|(ld^le)
*_u16(a,uint32(e)+6)=uint16(lf)
d5=dB+2
if d5!=32{dB=d5
goto I
}
lg=int32(*_u16(a,uint32(e)+6))
*_u16(a,uint32(e)+6)=uint16(lg)
lh=int32(*_u16(a,uint32(e)+6))
d6=1
li=lh-d6
*_u16(a,uint32(e)+6)=uint16(li)
lj=int32(*(*uint16)(unsafe.Add(a,_consts[283])))
lk=int32(*_u16(a,uint32(e)+6))
ll=int32(uint32(lj)>>2)^int32(uint32(lk)>>15)
*_u16(a,uint32(e)+6)=uint16(ll)
lm=int32(*_u16(a,uint32(e)+6))
dF=lm-d6
goto c
n:dV=0
kN=m.G0
d=kN-16
*_i32(a,uint32(d)+12)=b+384
*_i32(a,uint32(d)+8)=l3
*_u16(a,uint32(d)+6)=uint16(dV)
dA=dV
J:kO=int32(*_u16(a,uint32(d)+6))
kP= *_i32(a,uint32(d)+12)
dW=kP+dA
kQ=int32(*_u8(a,uint32(dW)))
kR= *_i32(a,uint32(d)+8)
dX=kR+dA
kS=int32(*_u8(a,uint32(dX)))
kT=kO|(kQ^kS)
*_u16(a,uint32(d)+6)=uint16(kT)
kU=int32(*_u16(a,uint32(d)+6))
dY=1
kV=int32(*_u8(a,uint32(dW+dY)))
kW=int32(*_u8(a,uint32(dX+dY)))
kX=kU|(kV^kW)
*_u16(a,uint32(d)+6)=uint16(kX)
dZ=dA+2
if dZ!=16{dA=dZ
goto J
}
kY=int32(*_u16(a,uint32(d)+6))
*_u16(a,uint32(d)+6)=uint16(kY)
kZ=int32(*_u16(a,uint32(d)+6))
d0=1
k0=kZ-d0
*_u16(a,uint32(d)+6)=uint16(k0)
k1=int32(*(*uint16)(unsafe.Add(a,_consts[283])))
k2=int32(*_u16(a,uint32(d)+6))
k3=int32(uint32(k1)>>2)^int32(uint32(k2)>>15)
*_u16(a,uint32(d)+6)=uint16(k3)
k4=int32(*_u16(a,uint32(d)+6))
dF=k4-d0
goto c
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
