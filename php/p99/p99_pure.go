//go:build !arm64 && !amd64

package p99
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p98"
"math"
"unsafe"
)
func Fn3508(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,aP,f,e,aQ,A,J,K,Z,L,t,u,N,aR,aS,aa int32
var ab,ac,B,C,aT,aU,aV,ad,aW,v,aX,ae,aY,aZ,af,ag int32
var w,a0,ah,a1,p,ai,aj,ak,D,al,am,an,ao,a2,a3,a4 int32
var d,g,b,a5,a6,x,a7,a8,q,a9,ap,aq,ar,as,ba,bb int32
var E,bc,c,bd,at,i,O,be,j,bf,bg,P,bh,k,Q,au int32
var bi,F,bj,bk,r,bl,bm,av,bn,aw,ax,R,ay,az,bo,bp int32
var bq,aA,br,bs,bt,aB,bu,aC,l,S,bv,n,bw,bx,T,by int32
var o,U,aD,bz,G,bA,bB,s,bC,bD,aE,bE,aF,aG,V,aH int32
var aI,bF,bG,bH,W,aJ,y,bI,bJ,aK,bK,X,bL,bM,bN,aL int32
var bO,bP,bQ,h int32
var aM,aN,Y,aO,z,H,bR,bS int64
I=0
aP=m.G0
f=aP-16
m.G0=f
*_i32(a,uint32(f)+12)=I
e=Fn37997(m,l0)
a=m.M
if 156<uint32(e){h=I
goto b
}
aQ=Fn37990(m,l1,8872902)
a=m.M
if aQ==0{goto d
}
A=I
J=8767749
x:K=0
Z=int32(*_u8(a,uint32(l0)))
if Z==K{B=J
C=K
goto i
}
L=l0+1
t=J
u=Z
y:N=int32(*_u8(a,uint32(t)))
if N==0{goto z
}
if u==N{goto l
}
aR=Fn37838(m,u)
a=m.M
aS=Fn37838(m,N)
a=m.M
if aR==aS{goto l
}
B=t
C=u
i:aT=Fn37838(m,C)
a=m.M
aU=int32(*_u8(a,uint32(B)))
aV=Fn37838(m,aU)
a=m.M
if aT-aV!=0{goto A
}
if A&131072!=0{goto m
}
aW=Fn37990(m,l1,8963489)
a=m.M
if aW!=0{goto B
}
v=Fn11462(m,(e+28)&504)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(v)+16)=e
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
ae=v+20
if e!=0{goto C
}
D:aY=0
*_u8(a,uint32(ae+e))=uint8(aY)
h=v
b:m.G0=f+16
return h
n:g=0
b=512
E:if g!=0{goto F
}
E=Fn11462(m,(b+28)&-8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(E)+16)=b
*_i64(a,uint32(E)+8)=0
*_i64(a,uint32(E))=94489280513
c=E
j:bd=Fn37990(m,l1,8475327)
a=m.M
if bd==0{goto G
}
az=b
H:bo=Fn37990(m,l1,8963489)
a=m.M
if bo==0{goto I
}
aA=az
J:br=Fn37990(m,l1,8745670)
a=m.M
if br==0{goto K
}
aB=aA
L:bu=Fn37990(m,l1,8495110)
a=m.M
if bu==0{goto M
}
aI=aB
N:bF=Fn37990(m,l1,8872902)
a=m.M
if bF==0{goto O
}
W=aI
P:aJ= *_i32(a,uint32(f)+12)
if 0<aJ{goto Q
}
y=W
R:if b<y{g=c
b=y
goto E
}
if y!=0{goto S
}
*_i32(a,uint32(l2))= -1
bI=int32(*_u8(a,uint32(c)+4))
if bI&64!=0{goto o
}
bJ= *_i32(a,uint32(c))
aK=bJ-1
*_i32(a,uint32(c))=aK
if aK!=0{goto o
}
Fn11415(m,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
o:X=0
if d==X{h=X
goto b
}
Fn11415(m,d)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
h=X
goto b
d:a3=Fn11471(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d=a3
goto n
m:if l3==0{goto d
}
aZ=Fn37990(m,l1,8963489)
a=m.M
if uint32(e)<2{goto e
}
if aZ!=0{goto e
}
af=int32(*_u8(a,uint32(l0)))
switch af-73{case 0,15:goto p
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto e
default:}
switch af-105{case 0,15:goto p
default:}
e:if l0==0{goto c
}
p=Fn37997(m,l0)
a=m.M
if p==0{goto c
}
ai=int32(*_u8(a,uint32(l0)))
if base.B2i32(ai!=95)&base.B2i32(ai!=45)!=0{goto q
}
if uint32(p)<3{goto q
}
aM=1
aj=int32(*_u8(a,uint32(l0)+2))
if aj==45{z=aM
goto f
}
if aj!=95{goto r
}
z=aM
f:H=z
T:if H==0{goto U
}
if H<=0{goto d
}
ao=Fn11472(m,l0,base.I32_wrap_i64(H)-1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if ao!=0{d=ao
goto n
}
goto d
V:B=ab
C=K
goto i
z:B=t
C=u
goto i
l:aa=1
ab=t+aa
ac=int32(*_u8(a,uint32(L)))
if ac!=0{L=L+aa
t=ab
u=ac
goto y
}
goto V
A:ad= *_i32(a,uint32(A)+uint32(_consts[0]))
if ad!=0{A=A+4
J=ad
goto x
}
goto m
B:h=0
goto b
a:return 0
C:base.MemoryCopy(m,ae,l0,e)
goto D
p:ag=int32(*_u8(a,uint32(l0)+1))
if base.B2i32(ag!=95)&base.B2i32(ag!=45)!=0{goto e
}
w=Fn11462(m,(e+28)&504)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(w)+16)=e
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
ah=w+20
if e!=0{goto W
}
X:a1=0
*_u8(a,uint32(ah+e))=uint8(a1)
h=w
goto b
W:base.MemoryCopy(m,ah,l0,e)
goto X
c:z= -1
goto f
r:aN=0
ak=int32(*_u8(a,uint32(l0)+1))
if ak==45{z=aN
goto f
}
if ak==95{z=aN
goto f
}
if p==2{goto c
}
D=4
Y=2
Y:al=l0+D
am=int32(*_u8(a,uint32(al-2)))
if base.B2i32(am!=95)&base.B2i32(am!=45)!=0{goto k
}
if uint32(p)<=uint32(D){goto k
}
an=int32(*_u8(a,uint32(al)))
if base.B2i32(an!=95)&base.B2i32(an!=45)!=0{goto k
}
H=Y+1
goto T
q:if p==1{goto c
}
goto r
k:aO=Y+1
if base.I64_extend_i32_u(p)!=aO{D=D+1
Y=aO
goto Y
}
goto c
U:h=0
goto b
S: *_i32(a,uint32(l2))=1
if d!=0{goto Z
}
s: *_i32(a,uint32(c)+16)=y
h=c
goto b
aa: *_i32(a,uint32(l2))=0
bM=int32(*_u8(a,uint32(c)+4))
if bM&64!=0{goto t
}
bN= *_i32(a,uint32(c))
aL=bN-1
*_i32(a,uint32(c))=aL
if aL!=0{goto t
}
Fn11415(m,c)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
t:if d==0{goto ab
}
Fn11415(m,d)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
h=0
goto b
F:a5=int32(*_u8(a,uint32(g)+4))
if a5&64!=0{goto u
}
a6= *_i32(a,uint32(g))
if a6!=1{goto u
}
x=Fn11467(m,g,1,b,24)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i64(a,uint32(x)+8)=0
*_i32(a,uint32(x)+16)=b
a8= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=a8& -513
c=x
goto j
u:q=Fn11462(m,(b+28)&-8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(q)+16)=b
*_i64(a,uint32(q))=94489280513
*_i64(a,uint32(q)+8)=0
ap= *_i32(a,uint32(g)+16)
if uint32(b)<uint32(ap){goto ac
}
aq=ap
ad:ar=aq+1
if ar!=0{goto ae
}
af:ba=int32(*_u8(a,uint32(g)+4))
if ba&64!=0{goto ag
}
bb= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bb-1
c=q
goto j
ac:aq=b
goto ad
ae:as=20
base.MemoryCopy(m,q+as,g+as,ar)
goto af
ag:c=q
goto j
G:at=c+20
i=f+12
O=0
be=m.G0
j=be-48
m.G0=j
if d==O{goto ah
}
P=d
ai:bh= *_i32(a,uint32(i))
if bh<=0{goto aj
}
ay=O
ak:m.G0=j+48
az=ay
goto H
ah:bf=Fn34392(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
P=bf
goto ai
aj:k=j+16
*_i64(a,uint32(k)+12)=0
*_i32(a,uint32(k)+4)=at
Q=0
*_u8(a,uint32(k)+20)=uint8(Q)
*_i32(a,uint32(k))=25895356
if Q<b{goto al
}
au=Q
am: *_i32(a,uint32(k)+8)=au
*_i32(a,uint32(j)+40)=P
bi=Fn37997(m,P)
a=m.M
*_i32(a,uint32(j)+44)=bi
bR= *_i64(a,uint32(j)+40)
*_i64(a,uint32(j)+8)=bR
F=0
Fn35303(m,j+8,F,k,F,F,F,i)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(i))
if 0<bk{R=O
goto v
}
r= *_i32(a,uint32(k)+16)
bl=int32(*_u8(a,uint32(k)+20))
if bl!=0{goto an
}
if i==0{goto g
}
if r<0{goto g
}
bm= *_i32(a,uint32(i))
if 0<bm{goto g
}
if r<b{goto ao
}
if b==r{goto ap
}
aw=15
aq:ax=aw
ar: *_i32(a,uint32(i))=ax
g:R=r
v:ay=R
goto ak
al:au=b
goto am
an: *_i32(a,uint32(i))=15
R=r
goto v
ao:av=0
*_u8(a,uint32(at+r))=uint8(av)
bn= *_i32(a,uint32(i))
if bn== -124{ax=av
goto ar
}
goto g
ap:aw= -124
goto aq
I:bp=Fn35312(m,d,c+20,b,f+12)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
aA=bp
goto J
K:bs=Fn35313(m,d,c+20,b,f+12)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aB=bs
goto L
M:aC=c+20
l=f+12
S=0
bv=m.G0
n=bv-48
m.G0=n
if d==S{goto as
}
T=d
at:by= *_i32(a,uint32(l))
if by<=0{goto au
}
aH=S
av:m.G0=n+48
aI=aH
goto N
as:bw=Fn34392(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
T=bw
goto at
au:o=n+16
*_i64(a,uint32(o)+12)=0
*_i32(a,uint32(o)+4)=aC
U=0
*_u8(a,uint32(o)+20)=uint8(U)
*_i32(a,uint32(o))=25895356
if U<b{goto aw
}
aD=U
ax: *_i32(a,uint32(o)+8)=aD
*_i32(a,uint32(n)+40)=T
bz=Fn37997(m,T)
a=m.M
*_i32(a,uint32(n)+44)=bz
bS= *_i64(a,uint32(n)+40)
*_i64(a,uint32(n)+8)=bS
G=0
Fn35303(m,n+8,G,G,G,o,G,l)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(l))
if 0<bB{V=S
goto w
}
s= *_i32(a,uint32(o)+16)
bC=int32(*_u8(a,uint32(o)+20))
if bC!=0{goto ay
}
if l==0{goto h
}
if s<0{goto h
}
bD= *_i32(a,uint32(l))
if 0<bD{goto h
}
if s<b{goto az
}
if b==s{goto aA
}
aF=15
aB:aG=aF
aC: *_i32(a,uint32(l))=aG
h:V=s
w:aH=V
goto av
aw:aD=b
goto ax
ay: *_i32(a,uint32(l))=15
V=s
goto w
az:aE=0
*_u8(a,uint32(aC+s))=uint8(aE)
bE= *_i32(a,uint32(l))
if bE== -124{aG=aE
goto aC
}
goto h
aA:aF= -124
goto aB
O:bG=Fn35318(m,d,c+20,b,f+12)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
W=bG
goto P
Q:if aJ!=15{goto aa
}
*_i32(a,uint32(f)+12)=0
y=W+1
goto R
ab:h=0
goto b
Z:Fn11415(m,d)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto s
goto s
}
func Fn5248(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,cD,b,cE,cF,cG,cH,N,O,cI,cJ,cK,cL,cM,cN,cO int32
var cP,ar,cQ,cR,as,at,au,av,aw,cS,cT,cU,cV,cW,cX,ax int32
var cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,t,c8,c9,da,u,db int32
var dc,dd,de,df,P,dg,dh,di,dj,ay,dk,j,az,aA,aB,dl int32
var dm,dn,aC,do,k,aD,aE,aF,aG,dp,dq,dr,ds,dt,aH,du int32
var l,aI,aJ,aK,dv,dw,dx,aL,dy,n,aM,aN,aO,aP,Q,R int32
var aQ,dz,dA,dB,dC,dD,S,aR,dE,aS,aT,aU,aV,dF,dG,dH int32
var dI,dJ,v,dK,dL,dM,dN,dO,aW,dP,T,dQ,aX,aY,dR,dS int32
var dT,aZ,a0,a1,a2,a3,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3 int32
var a4,w,d,d4,d5,E,d6,a5,d7,d8,d9,a6,ea,a7,a8,x int32
var U,V,a9,ba,c,bb,y,bc,eb,ec,ed,ee,bd,ef,eg,be int32
var eh,bf,bg,bh,W,e,F,bi,bj,bk,G,bl,H,ei,I,ej int32
var X,ek,el,bm,em,en,bn,eo,ep,Y,bo,bp,Z,aa,bq,eq int32
var er,br,bs,bt,es,bu,et,bv,f,J,o,eu,bw,bx,ab,g int32
var ac,by,ev,ew,ex,ey,bz,ad,ez,p,eA,eB,eC,ae,bA,z int32
var af,eD,h,q,eE,bB,bC,ag,i,ah,bD,eF,eG,eH,eI,bE int32
var ai,eJ,r,eK,eL,bF,eM,s,eN,eO,eP,eQ,eR,bG,bH,bI int32
var bJ,bK,eS,eT,eU,eV,eW,bL,bM,bN,bO,bP,bQ,eX,eY,eZ int32
var e0,e1,e2,e3,bR,bS,e4,e5,e6,aj,bT,bU,ak,bV,bW,bX int32
var e7,A,bY,e8,bZ,b0,al,b1,e9,am,b2,b3,b4,fa,b5,b6 int32
var fb,b7,b8,fc,b9,ca,fd,B,cb,fe,cc,cd,an,ce,ff,ao int32
var cf,cg,ch,fg,ci,cj,fh,ck,cl,K,fi,cm,fj,fk,C,fl int32
var fm,fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy int32
var fz float64
var fA,cn,co,cp,cq,fB,fC,cr,fD,fE,fF,cs,fG,fH,fI,ct int64
var cu,fJ,fK,fL,L,cv,fM,cw,fN,ap,fO,fP,cx,fQ,cy,fR int64
var aq,fS,fT,cz,fU,cA,cB,cC,fV int64
_,_,_,_,_,_,_,_,_=c8,db,dK,dZ,d2,fn,fr,fv,fx
D=0
cD=m.G0
b=cD-416
m.G0=b
cE=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if cE==1{goto B
}
C:cG=0
*(*uint8)(unsafe.Add(a,_consts[2]))=uint8(cG)
c:m.G0=b+416
return 0
D: *(*int32)(unsafe.Add(a,_consts[3]))=0
fz=Fn11081(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[4]))=0
N=1
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(N)
*(*uint8)(unsafe.Add(a,_consts[6]))=uint8(N)
*(*int64)(unsafe.Add(a,_consts[7]))=base.I64_trunc_sat_f64_s(fz)
O=0
*(*int32)(unsafe.Add(a,_consts[8]))=O
*(*int32)(unsafe.Add(a,_consts[9]))=O
*(*int32)(unsafe.Add(a,_consts[10]))=O
cI=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if cI==N{goto E
}
cK=int32(*(*uint8)(unsafe.Add(a,_consts[12])))
if cK==1{goto F
}
co=0
G: *(*int64)(unsafe.Add(a,_consts[13]))=co
cN=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if cN==1{goto H
}
I:ax= *(*int32)(unsafe.Add(a,_consts[15]))
cY=int32(*_u8(a,uint32(ax)+105))
if cY==1{goto J
}
bR=ax
K:bS=int32(*_u8(a,uint32(bR)+104))
*(*uint8)(unsafe.Add(a,_consts[2]))=uint8(bS)
e4=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if e4==1{goto L
}
if bS&1==0{goto l
}
M:e6= *(*int32)(unsafe.Add(a,_consts[15]))
cC= *_i64(a,uint32(e6)+88)
fV= *(*int64)(unsafe.Add(a,_consts[17]))
if cC==fV{goto m
}
*(*int64)(unsafe.Add(a,_consts[17]))=cC
aj=0
N:bT=aj<<2
bU= *_i32(a,uint32(bT)+uint32(_consts[18]))
if bU!=0{goto O
}
P: *_i32(a,uint32(bT)+uint32(_consts[18]))=0
bW=aj+1
if bW!=1024{aj=bW
goto N
}
*(*int64)(unsafe.Add(a,_consts[19]))=0
bX= *(*int32)(unsafe.Add(a,_consts[20]))
if bX==0{K=D
goto d
}
e7= *(*int32)(unsafe.Add(a,_consts[21]))
A=e7
bY=bX<<5
Q:e8=int32(*_u8(a,uint32(A+8)))
if e8==0{goto n
}
bZ=A+24
b0= *_i32(a,uint32(bZ))
al= *(*int32)(unsafe.Add(a,_consts[22]))
if al==0{goto e
}
b1= *_i32(a,uint32(al)+4)
if b1<=0{goto e
}
e9= *_i32(a,uint32(al))
am=e9
b2=b1
R:b3= *_i32(a,uint32(am))
b4= *_i32(a,uint32(b3)+12)
if uint32(b0)<uint32(b4){goto o
}
fa= *_i32(a,uint32(b3)+4)
if uint32(b4+fa)<=uint32(b0){goto o
}
b6=1
S:if b6==0{goto n
}
*_i32(a,uint32(bZ))=0
Fn13308(m,27968928,A)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
n:b7=32
b8=bY-b7
if b8!=0{A=A+b7
bY=b8
goto Q
}
K=D
d: *(*uint8)(unsafe.Add(a,_consts[23]))=uint8(K)
m:fi= *(*int32)(unsafe.Add(a,_consts[15]))
cm= *_i32(a,uint32(fi)+116)
if cm==0{goto c
}
fj= *_i32(a,uint32(cm)+280)
fk= *(*int32)(unsafe.Add(a,_consts[3]))
C=fj&(fk^ -1)
if C==0{goto c
}
if C&1!=0{goto T
}
U:if C&2!=0{goto V
}
W:if C&4!=0{goto X
}
p:fx=27990256
fy= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=fy|C
goto c
B:cF=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if cF&1!=0{goto D
}
goto C
a:return 0
E:cJ=0
*(*uint8)(unsafe.Add(a,_consts[2]))=uint8(cJ)
goto c
F:cL=Fn14104(m,9440401,b+272)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
fA= *_i64(a,uint32(b)+280)
if cL!=0{goto Y
}
cn=fA
Z:co=cn
goto G
Y:cn=0
goto Z
H:cO=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+256)=cO
Fn5134(m,2,9102229,b+256)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
ar= *(*int32)(unsafe.Add(a,_consts[25]))
if ar== -1{goto q
}
cp=0
*_i64(a,uint32(b)+280)=cp
*_i32(a,uint32(b)+272)=2
*_i64(a,uint32(b)+288)=cp
*_i32(a,uint32(b)+240)=b+272
cQ=Fn14043(m,ar,8,b+240)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ!= -1{goto q
}
as= *(*int32)(unsafe.Add(a,_consts[26]))
at= *(*int32)(unsafe.Add(a,_consts[27]))
if at==0{goto aa
}
av=at
ab:if uint32(as)<=76{goto ac
}
aw=0
ad:cS=int32(*_u16(a,uint32(aw<<1)+uint32(_consts[28])))
cT= *_i32(a,uint32(av)+20)
cU=Fn37851(m,cS+26781896,cT)
a=m.M
*_i32(a,uint32(b)+224)=cU
cV= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+228)=cV
Fn5134(m,4,9536913,b+224)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
q:cX=0
*(*uint8)(unsafe.Add(a,_consts[14]))=uint8(cX)
goto I
aa:au=28255024
*(*int32)(unsafe.Add(a,_consts[27]))=au
av=au
goto ab
ac:aw=as
goto ad
J:Fn5224(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *(*int32)(unsafe.Add(a,_consts[15]))
c1=int32(*_u8(a,uint32(c0)+105))
if c1!=1{goto b
}
cq=1
*_i64(a,uint32(b)+288)=cq
*_i64(a,uint32(b)+280)=cq
*_i32(a,uint32(b)+272)=1
*_i32(a,uint32(b)+208)=b+272
*_i32(a,uint32(b)+296)= -1
c2= *(*int32)(unsafe.Add(a,_consts[25]))
c3=Fn14043(m,c2,7,b+208)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3== -1{goto ae
}
c5=int32(*_u16(a,uint32(b)+272))
if c5!=2{goto af
}
Fn5134(m,4,9600873,0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[15]))
dQ=0
*_u8(a,uint32(T)+105)=uint8(dQ)
aX= *_i32(a,uint32(T)+108)
if uint32(aX)<=2{goto ag
}
ah: *_i64(a,uint32(b)+288)=1
*_i64(a,uint32(b)+280)=2
*_i32(a,uint32(b)+272)=1
*_i32(a,uint32(b)+64)=b+272
dR= *(*int32)(unsafe.Add(a,_consts[25]))
dS=Fn14043(m,dR,8,b- -64)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS== -1{goto ai
}
aj:dZ=27989996
d0= *(*int32)(unsafe.Add(a,_consts[15]))
d1=1
*_u8(a,uint32(d0)+113)=uint8(d1)
d2=28088936
d3= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[30]))=d3
a4= *(*int32)(unsafe.Add(a,_consts[22]))
w=0
*_u8(a,uint32(a4)+16)=uint8(w)
d= *(*int32)(unsafe.Add(a,_consts[15]))
L=0
*_i64(a,uint32(d))=L
*_i64(a,uint32(d)+8)=L
*_i64(a,uint32(d)+16)=L
*_u8(a,uint32(d)+105)=uint8(w)
*_i64(a,uint32(d)+96)=L
*_i32(a,uint32(a4)+12)=w
d4= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(d)+68)=d4
d5= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(d)+72)=d5
E=d+48
*_i32(a,uint32(E)+16)=w
*_i32(a,uint32(E)+8)=w
d6= *_i32(a,uint32(E)+12)
a5=d6<<2
if a5!=0{goto ak
}
al:d8= *(*int32)(unsafe.Add(a,_consts[15]))
d9= *_i32(a,uint32(d8)+164)
if d9!=0{goto am
}
an:W=0
e= *(*int32)(unsafe.Add(a,_consts[22]))
F= *_i32(a,uint32(e)+4)
if F<=W{goto r
}
bi=F&3
bj= *_i32(a,uint32(e))
bk= *_i32(a,uint32(e)+20)
if 4<=uint32(F){goto ao
}
bo=W
ap:bp=bo<<2
Z=bk+bp
aa=bp+bj
bq=bi
aq:eq= *_i32(a,uint32(aa))
er= *_i32(a,uint32(Z))
*_i32(a,uint32(eq)+8)=er
br=4
bs=bq-1
if bs!=0{Z=Z+br
aa=aa+br
bq=bs
goto aq
}
r:bt=0
*_u8(a,uint32(e)+16)=uint8(bt)
*_i32(a,uint32(e)+12)=bt
es= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+8)=es
bu= *(*int32)(unsafe.Add(a,_consts[15]))
et= *_i32(a,uint32(bu)+116)
if et!=0{goto ar
}
s=bu
as:eN=int32(*_u8(a,uint32(s)+112))
*_u8(a,uint32(s)+104)=uint8(eN)
cz= *(*int64)(unsafe.Add(a,_consts[7]))
fU= *_i64(a,uint32(s)+88)
cA=fU+1
if cA<cz{goto at
}
cB=cA
au: *_i64(a,uint32(s)+88)=cB
eO=0
*_u8(a,uint32(s)+113)=uint8(eO)
*_i64(a,uint32(b)+288)=1
*_i64(a,uint32(b)+280)=2
*_i32(a,uint32(b)+272)=2
*_i32(a,uint32(b)+32)=b+272
eP= *(*int32)(unsafe.Add(a,_consts[25]))
eQ=Fn14043(m,eP,8,b+32)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if eQ!= -1{goto b
}
bG= *(*int32)(unsafe.Add(a,_consts[26]))
bH= *(*int32)(unsafe.Add(a,_consts[27]))
if bH==0{goto av
}
bJ=bH
aw:if uint32(bG)<=76{goto ax
}
bK=0
ay:eS=int32(*_u16(a,uint32(bK<<1)+uint32(_consts[28])))
eT= *_i32(a,uint32(bJ)+20)
eU=Fn37851(m,eS+26781896,eT)
a=m.M
*_i32(a,uint32(b)+16)=eU
eV= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+20)=eV
Fn5134(m,4,9536970,b+16)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
b:Fn5223(m)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3= *(*int32)(unsafe.Add(a,_consts[15]))
bR=e3
goto K
s:bM= *(*int32)(unsafe.Add(a,_consts[26]))
bN= *(*int32)(unsafe.Add(a,_consts[27]))
if bN==0{goto az
}
bP=bN
aA:if uint32(bM)<=76{goto aB
}
bQ=0
aC:eX=int32(*_u16(a,uint32(bQ<<1)+uint32(_consts[28])))
eY= *_i32(a,uint32(bP)+20)
eZ=Fn37851(m,eX+26781896,eY)
a=m.M
e0= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+4)=e0
*_i32(a,uint32(b))=eZ
Fn5134(m,4,bL,b)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
goto b
ae:bL=9536952
goto s
af:fB= *(*int64)(unsafe.Add(a,_consts[32]))
if fB==0{goto b
}
c6= *(*int32)(unsafe.Add(a,_consts[15]))
fC= *_i64(a,uint32(c6)+96)
if fC==0{goto b
}
c7=m.G0
t=c7-16
m.G0=t
*_i64(a,uint32(t)+8)=0
cr=1000000000
c8=Fn37745(m,0,cr,t+8)
a=m.M
fD= *_i64(a,uint32(t)+8)
fE=base.I64_div_u_s(fD,cr)
m.G0=t+16
c9= *(*int32)(unsafe.Add(a,_consts[15]))
fF= *_i64(a,uint32(c9)+96)
if fE<fF{goto b
}
da=m.G0
u=da-16
m.G0=u
*_i64(a,uint32(u)+8)=0
cs=1000000000
db=Fn37745(m,0,cs,u+8)
a=m.M
fG= *_i64(a,uint32(u)+8)
fH=base.I64_div_u_s(fG,cs)
m.G0=u+16
dc= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b+192))=dc
*_u32(a,uint32(b)+176)=uint32(fH)
fI= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(b)+184)=fI
Fn5134(m,2,9096246,b+176)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *(*int32)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(de)+96)=0
df= *_i32(a,uint32(b)+296)
P=df
aD:if P<=0{goto b
}
*_i32(a,uint32(b)+160)=P
*(*int32)(unsafe.Add(a,_consts[26]))=0
Fn5134(m,2,9097984,b+160)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(b)+296)
di=Fn14081(m,dh,15)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di!=0{goto t
}
ay=20000
dk=m.G0
j=dk-16
m.G0=j
*_i32(a,uint32(j)+12)=0
az=1000000
aA=base.I32_div_u_s(ay,az)
*_i64(a,uint32(j))=base.I64_extend_i32_u(aA)
*_i32(a,uint32(j)+8)=(ay-aA*az)*1000
aB=Fn37735(m,j)
a=m.M
if aB!=0{goto aE
}
aF:m.G0=j+16
dl= *_i32(a,uint32(b)+296)
dm=Fn14081(m,dl,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm!=0{goto u
}
aC=10000
do=m.G0
k=do-16
m.G0=k
*_i32(a,uint32(k)+12)=0
aD=1000000
aE=base.I32_div_u_s(aC,aD)
*_i64(a,uint32(k))=base.I64_extend_i32_u(aE)
*_i32(a,uint32(k)+8)=(aC-aE*aD)*1000
aF=Fn37735(m,k)
a=m.M
if aF!=0{goto aG
}
aH:m.G0=k+16
aG= -9
aI:dp= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b)+144)=dp
Fn5134(m,2,9097984,b+144)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(b)+296)
ds=Fn14081(m,dr,9)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds!=0{goto t
}
aH=20000
du=m.G0
l=du-16
m.G0=l
*_i32(a,uint32(l)+12)=0
aI=1000000
aJ=base.I32_div_u_s(aH,aI)
*_i64(a,uint32(l))=base.I64_extend_i32_u(aJ)
*_i32(a,uint32(l)+8)=(aH-aJ*aI)*1000
aK=Fn37735(m,l)
a=m.M
if aK!=0{goto aJ
}
aK:m.G0=l+16
dv= *_i32(a,uint32(b)+296)
dw=Fn14081(m,dv,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if dw!=0{goto u
}
aL=10000
dy=m.G0
n=dy-16
m.G0=n
*_i32(a,uint32(n)+12)=0
aM=1000000
aN=base.I32_div_u_s(aL,aM)
*_i64(a,uint32(n))=base.I64_extend_i32_u(aN)
*_i32(a,uint32(n)+8)=(aL-aN*aM)*1000
aO=Fn37735(m,n)
a=m.M
if aO!=0{goto aL
}
aM:m.G0=n+16
aP=aG+1
if aP!=0{aG=aP
goto aI
}
f:dJ=m.G0
v=dJ-16
m.G0=v
*_i64(a,uint32(v)+8)=0
cu=1000000000
dK=Fn37745(m,0,cu,v+8)
a=m.M
fJ= *_i64(a,uint32(v)+8)
fK=base.I64_div_u_s(fJ,cu)
m.G0=v+16
dL= *(*int32)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(dL)+96)=fK
dM= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b)+80)=dM
Fn5136(m,1,9602736,b+80)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aN:goto b
aO:dO=int32(*_u16(a,uint32(b)+272))
if dO==2{goto b
}
aW= *_i32(a,uint32(b)+296)
if 0<aW{P=aW
goto aD
}
goto aN
v:dE= *_i32(a,uint32(b)+296)
aS= *(*int32)(unsafe.Add(a,_consts[27]))
if aS==0{goto aP
}
aU=aS
aQ:if uint32(S)<=76{goto aR
}
aV=0
aS:dF=int32(*_u16(a,uint32(aV<<1)+uint32(_consts[28])))
dG= *_i32(a,uint32(aU)+20)
dH=Fn37851(m,dF+26781896,dG)
a=m.M
*_i32(a,uint32(b)+100)=dH
*_i32(a,uint32(b)+96)=dE
Fn5134(m,2,aR,b+96)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto f
aT:if R==0{goto f
}
S=R
aR=8631006
goto v
w:dz= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b)+128)=dz
Fn5134(m,2,aQ,b+128)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
ct=1
*_i64(a,uint32(b)+288)=ct
*_i64(a,uint32(b)+280)=ct
*_i32(a,uint32(b)+272)=1
*_i32(a,uint32(b)+112)=b+272
*_i32(a,uint32(b)+296)= -1
dB= *(*int32)(unsafe.Add(a,_consts[25]))
dC=Fn14043(m,dB,7,b+112)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if dC!= -1{goto aO
}
bL=9536894
goto s
t:R= *(*int32)(unsafe.Add(a,_consts[26]))
if R!=71{goto aT
}
aQ=8484767
goto w
aE: *(*int32)(unsafe.Add(a,_consts[26]))=aB
goto aF
u:Q= *(*int32)(unsafe.Add(a,_consts[26]))
if Q==71{aQ=9098013
goto w
}
if Q!=0{S=Q
aR=8631046
goto v
}
goto f
aG: *(*int32)(unsafe.Add(a,_consts[26]))=aF
goto aH
aJ: *(*int32)(unsafe.Add(a,_consts[26]))=aK
goto aK
aL: *(*int32)(unsafe.Add(a,_consts[26]))=aO
goto aM
aP:aT=28255024
*(*int32)(unsafe.Add(a,_consts[27]))=aT
aU=aT
goto aQ
aR:aV=S
goto aS
ag:aY=T+aX<<3
fL= *_i64(a,uint32(aY)+24)
*_i64(a,uint32(aY)+24)=fL+1
goto ah
ai:aZ= *(*int32)(unsafe.Add(a,_consts[26]))
a0= *(*int32)(unsafe.Add(a,_consts[27]))
if a0==0{goto aU
}
a2=a0
aV:if uint32(aZ)<=76{goto aW
}
a3=0
aX:dU=int32(*_u16(a,uint32(a3<<1)+uint32(_consts[28])))
dV= *_i32(a,uint32(a2)+20)
dW=Fn37851(m,dU+26781896,dV)
a=m.M
*_i32(a,uint32(b)+48)=dW
dX= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+52)=dX
Fn5134(m,4,9537015,b+48)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto aj
aU:a1=28255024
*(*int32)(unsafe.Add(a,_consts[27]))=a1
a2=a1
goto aV
aW:a3=aZ
goto aX
ak:d7= *_i32(a,uint32(E))
base.MemoryFill(m,d7,int32(0),a5)
goto al
am:a6= *(*int32)(unsafe.Add(a,_consts[15]))
ea= *_i32(a,uint32(a6)+156)
a7= *_i32(a,uint32(a6)+164)
a8=ea-a7
if a8!=0{goto aY
}
aZ:x= *(*int32)(unsafe.Add(a,_consts[15]))
U= *_i32(a,uint32(x)+164)
*_i32(a,uint32(x)+156)=U
V= *_i32(a,uint32(x)+152)
a9=x+168
ba=V-a9
if ba!=0{goto a0
}
a1:if uint32(V)<uint32(U){goto a2
}
bg=x
bh=D
a3: *_i32(a,uint32(bg)+148)=bh
goto an
aY:base.MemoryFill(m,a7,int32(0),a8)
goto aZ
a0:base.MemoryFill(m,a9,int32(0),ba)
goto a1
a2:c=V
bb=D
a4:y= *(*int32)(unsafe.Add(a,_consts[15]))
bc= *_i32(a,uint32(c)+4)
if bc&32==0{goto x
}
eb= *_i32(a,uint32(y)+68)
ec= *_i32(a,uint32(c))
if uint32(int32(uint32(ec-1)>>2))<uint32(eb){goto x
}
*_i32(a,uint32(c))=2
*_i32(a,uint32(c)+4)=bc& -33
x:ed= *_i32(a,uint32(y)+144)
ee= *_i32(a,uint32(c)+8)
bd=y+ed&ee
ef= *_i32(a,uint32(bd)+168)
*_i32(a,uint32(c-4))=ef
eg=base.I32_div_s(c-(y+144),int32(8))
*_i32(a,uint32(bd)+168)=eg
be=bb+1
eh= *_i32(a,uint32(c)+16)
bf=c+eh&-8+32
if uint32(bf)<uint32(U){c=bf
bb=be
goto a4
}
bg=y
bh=be
goto a3
ao:G=0
bl=W
a5:H=G+bj
ei= *_i32(a,uint32(H))
I=G+bk
ej= *_i32(a,uint32(I))
*_i32(a,uint32(ei)+8)=ej
X=4
ek= *_i32(a,uint32(H+X))
el= *_i32(a,uint32(I+X))
*_i32(a,uint32(ek)+8)=el
bm=8
em= *_i32(a,uint32(H+bm))
en= *_i32(a,uint32(I+bm))
*_i32(a,uint32(em)+8)=en
bn=12
eo= *_i32(a,uint32(H+bn))
ep= *_i32(a,uint32(I+bn))
*_i32(a,uint32(eo)+8)=ep
Y=bl+X
if F&2147483644!=Y{G=G+16
bl=Y
goto a5
}
if bi==0{goto r
}
bo=Y
goto ap
ar:bv= *(*int32)(unsafe.Add(a,_consts[15]))
f=bv+48
J= *_i32(a,uint32(bv)+116)
o= *_i32(a,uint32(J))
cv= *_i64(a,uint32(o)+8)
if cv==0{goto a6
}
cw=cv
a7:eu= *_i32(a,uint32(f))
fN= *(*int64)(unsafe.Add(a,_consts[13]))
ap=fN^cw
bw= *_i32(a,uint32(f)+12)
fO=base.I64_rem_u_s(ap,base.I64_extend_i32_u(bw))
bx=eu+base.I32_wrap_i64(fO)<<2
ab= *_i32(a,uint32(bx))
if ab!=0{goto a8
}
a9:ad= *_i32(a,uint32(f)+8)
if bw!=ad{goto ba
}
g:eC= *(*int32)(unsafe.Add(a,_consts[15]))
ae= *_i32(a,uint32(eC)+120)
if ae==0{goto y
}
bA= *_i32(a,uint32(ae))
if bA==0{goto y
}
z=bA
af=ae+4
bb:eD= *(*int32)(unsafe.Add(a,_consts[15]))
h=eD+48
q= *_i32(a,uint32(z))
cx= *_i64(a,uint32(q)+8)
if cx==0{goto bc
}
cy=cx
bd:eE= *_i32(a,uint32(h))
fR= *(*int64)(unsafe.Add(a,_consts[13]))
aq=fR^cy
bB= *_i32(a,uint32(h)+12)
fS=base.I64_rem_u_s(aq,base.I64_extend_i32_u(bB))
bC=eE+base.I32_wrap_i64(fS)<<2
ag= *_i32(a,uint32(bC))
if ag!=0{goto be
}
bf:ai= *_i32(a,uint32(h)+8)
if bB!=ai{goto bg
}
h:bF= *_i32(a,uint32(af))
if bF!=0{z=bF
af=af+4
goto bb
}
y:eM= *(*int32)(unsafe.Add(a,_consts[15]))
s=eM
goto as
a6:fM=Fn13772(m,o)
a=m.M
cw=fM
goto a7
a8:g=ab
bh:fP= *_i64(a,uint32(g))
if fP!=ap{goto i
}
ac= *_i32(a,uint32(g)+8)
if o!=ac{goto bi
}
bj:ex=int32(*_u8(a,uint32(g)+20))
if ex==1{goto bk
}
*_i32(a,uint32(g)+16)=J
goto g
i:bz= *_i32(a,uint32(g)+12)
if bz!=0{g=bz
goto bh
}
goto a9
bi:by= *_i32(a,uint32(ac)+16)
ev= *_i32(a,uint32(o)+16)
if by!=ev{goto i
}
ew=Fn37983(m,ac+20,o+20,by)
a=m.M
if ew!=0{goto i
}
goto bj
bk:ey= *_i32(a,uint32(g)+16)
*_i32(a,uint32(ey)+16)=J
goto g
ba: *_i32(a,uint32(f)+8)=ad+1
ez= *_i32(a,uint32(f)+4)
p=ez+ad*24
eA= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=eA+1
eB=0
*_i32(a,uint32(p)+12)=ab
*_u8(a,uint32(p)+20)=uint8(eB)
*_i32(a,uint32(p)+16)=J
*_i32(a,uint32(p)+8)=o
*_i64(a,uint32(p))=ap
*_i32(a,uint32(bx))=p
goto g
bc:fQ=Fn13772(m,q)
a=m.M
cy=fQ
goto bd
be:i=ag
bl:fT= *_i64(a,uint32(i))
if fT!=aq{goto j
}
ah= *_i32(a,uint32(i)+8)
if q!=ah{goto bm
}
bn:eH=int32(*_u8(a,uint32(i)+20))
if eH==1{goto bo
}
*_i32(a,uint32(i)+16)=z
goto h
j:bE= *_i32(a,uint32(i)+12)
if bE!=0{i=bE
goto bl
}
goto bf
bm:bD= *_i32(a,uint32(ah)+16)
eF= *_i32(a,uint32(q)+16)
if bD!=eF{goto j
}
eG=Fn37983(m,ah+20,q+20,bD)
a=m.M
if eG!=0{goto j
}
goto bn
bo:eI= *_i32(a,uint32(i)+16)
*_i32(a,uint32(eI)+16)=z
goto h
bg: *_i32(a,uint32(h)+8)=ai+1
eJ= *_i32(a,uint32(h)+4)
r=eJ+ai*24
eK= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=eK+1
eL=0
*_i32(a,uint32(r)+12)=ag
*_u8(a,uint32(r)+20)=uint8(eL)
*_i32(a,uint32(r)+16)=z
*_i32(a,uint32(r)+8)=q
*_i64(a,uint32(r))=aq
*_i32(a,uint32(bC))=r
goto h
at:cB=cz
goto au
av:bI=28255024
*(*int32)(unsafe.Add(a,_consts[27]))=bI
bJ=bI
goto aw
ax:bK=bG
goto ay
az:bO=28255024
*(*int32)(unsafe.Add(a,_consts[27]))=bO
bP=bO
goto aA
aB:bQ=bM
goto aC
l:fc=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if fc!=0{goto m
}
b9=1
ca= *(*int32)(unsafe.Add(a,_consts[20]))
if ca==0{K=b9
goto d
}
fd= *(*int32)(unsafe.Add(a,_consts[21]))
B=fd
cb=ca<<5
bp:fe=int32(*_u8(a,uint32(B+8)))
if fe==0{goto z
}
cc=B+24
cd= *_i32(a,uint32(cc))
an= *(*int32)(unsafe.Add(a,_consts[22]))
if an==0{goto k
}
ce= *_i32(a,uint32(an)+4)
if ce<=0{goto k
}
ff= *_i32(a,uint32(an))
ao=ff
cf=ce
bq:cg= *_i32(a,uint32(ao))
ch= *_i32(a,uint32(cg)+12)
if uint32(cd)<uint32(ch){goto A
}
fg= *_i32(a,uint32(cg)+4)
if uint32(ch+fg)<=uint32(cd){goto A
}
cj=1
br:if cj==0{goto z
}
*_i32(a,uint32(cc))=0
Fn13308(m,27968928,B)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
z:ck=32
cl=cb-ck
if cl!=0{B=B+ck
cb=cl
goto bp
}
K=b9
goto d
L:e5=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if e5!=0{goto M
}
goto l
O:ak=bU
bs:bV= *_i32(a,uint32(ak)+16)
Fn38023(m,ak)
a=m.M
if bV!=0{ak=bV
goto bs
}
goto P
e:b6=0
goto S
o:b5=b2-1
if b5!=0{am=am+4
b2=b5
goto R
}
goto e
k:cj=0
goto br
A:ci=cf-1
if ci!=0{ao=ao+4
cf=ci
goto bq
}
goto k
T:fl= *(*int32)(unsafe.Add(a,_consts[33]))
fm= *_i32(a,uint32(fl)+292)
fn=Fn11840(m,fm)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
goto U
V:fp= *(*int32)(unsafe.Add(a,_consts[33]))
fq= *_i32(a,uint32(fp)+296)
fr=Fn11840(m,fq)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto W
X:ft= *(*int32)(unsafe.Add(a,_consts[33]))
fu= *_i32(a,uint32(ft)+300)
fv=Fn11840(m,fu)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
goto p
goto p
}
func Fn5344(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,dd,b,K,a6,de,as,df,dg,a7,a8,dh,a9,at,ba,bb int32
var bc,di,bd,be,q,bf,au,bg,bh,bi,dj,bj,bk,A,bl,bm int32
var bn,bo,bp,h,f,c,av,bq,br,dk,aw,dl,dm,bs,bt,dn int32
var bu,do,bv,dp,dq,bw,bx,by,dr,ax,ds,dt,du,B,bz,bA int32
var bB,ay,r,az,C,bC,aA,bD,bE,L,N,bF,bG,dv,dw,dx int32
var bH,aB,dy,aC,dz,dA,dB,dC,dD,bI,bJ,dE,aD,dF,dG,D int32
var O,bK,dH,l,dI,dJ,dK,dL,dM,bL,dN,g,bM,bN,dO,P int32
var E,bO,dP,s,dQ,bP,dR,aE,aF,bQ,bR,bS,Q,bT,R,bU int32
var bV,S,bW,bX,bY,dS,bZ,dT,aG,aH,b0,b1,b2,T,b3,U int32
var b4,dU,dV,dW,V,b5,dX,dY,dZ,d0,aI,d1,d2,d3,W,b6 int32
var d4,d5,d6,X,b7,d7,d8,d9,b8,b9,ea,eb,ec,Y,Z,F int32
var G,ca,ed,ee,cb,ef,cc,eg,cd,ce,aa,eh,cf,aJ,t,cg int32
var ch,ei,u,aK,ab,ej,ek,H,el,em,en,aL,eo,ci,cj,ep int32
var eq,er,ck,es,cl,cm,cn,co,et,cp,eu,d,ev,aM,ew,cq int32
var aN,cr,ac,ad,cs,ex,ey,ct,aO,cu,aP,ae,ez,aQ,eA,cv int32
var v,eB,cw,eC,eD,cx,eE,eF,eG,p,eH,eI,aR,eJ,eK,cy int32
var eL,eM,cz,eN,eO,w,aS,eP,eQ,cA,eR,cB,i,x,aT,af int32
var eS,eT,cC,eU,aU,eV,cD,j,eW,eX,aV,eY,eZ,e0,e1,e2 int32
var e3,aW,e4,e5,aX,e6,e7,e8,aY,e9,cE,n,ag,ah,I,cF int32
var fa,fb,cG,fc,cH,fd,cI,cJ,ai,fe,cK,aZ,y,ff,fg,fh int32
var cL,fi,fj,fk,J,cM,fl,fm,cN,fn,cO,fo,cP,cQ,aj,fp int32
var cR,a0,z,fq,fr,fs,ft,cS,cT,e,a1,fu,fv,fw,cU,fx int32
var fy,cV,fz,fA,fB,fC,fD,fE,fF,fG,cW,fH,a2,cX,fI,cY int32
var cZ,o,c0,ak,fJ,fK,a3,c1,c2,c3,fL,c4,fM,fN,c5,fO int32
var fP,fQ,fR,fS,c6,c7,al,am,an,ao,fT int32
var ap,fU,fV,fW,fX,c8,c9,fY,fZ,a4,f0,aq,f1,f2,f3,f4 int64
var da,ar,f5,f6,f7,f8,a5,db,f9,ga,dc,gb,gc int64
_,_,_,_,_,_,_,_,_,_,_,_,_=dl,dt,dA,dJ,dY,d2,d8,ea,ev,eF,fM,fR,fY
k=0
dd=m.G0
b=dd-656
m.G0=b
K= *_i32(a,uint32(l0)+28)
if uint32(K-5)<=4294967291{goto Z
}
as=l0+48
df=int32(*_u8(a,uint32(l0)+56))
if df==6{goto aa
}
a7=1
a8=Fn11520(m,as,a7)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if a8!=0{a9=a8
goto r
}
al=9
am=4
an=as
ao=a7
c:Fn11503(m,al,ao,0,am,an)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
b:m.G0=b+656
return
Z:a6=1
Fn11502(m,a6,4)
a=m.M
de=m.ExcPending
if de==0{al=a6
am=0
an=k
ao=k
goto c
}
a:return
r:if K!=1{goto ab
}
bf=k
ac:h=0
f=bf
c=k
d:av=a9+20
bq=58
br=Fn37989(m,av,bq)
a=m.M
dk=int32(*_u8(a,uint32(br)))
if dk==bq{goto ad
}
aw=0
ae:if aw!=0{B=av
bz=aw
goto s
}
*_i32(a,uint32(b)+128)=av
*_i32(a,uint32(b)+136)=0
dl=Fn11088(m,b+144,512,8610128,b+128)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
bs=b+136
bt=b+144
dn=Fn37997(m,bt)
a=m.M
bu=Fn13251(m,28086840,bt,dn)
a=m.M
if bu==0{goto af
}
do= *_i32(a,uint32(bu))
*_i32(a,uint32(bs))=do+20
bv=0
ag:if bv== -1{goto ah
}
bw= *_i32(a,uint32(b)+136)
bx=58
by=Fn37989(m,bw,bx)
a=m.M
dr=int32(*_u8(a,uint32(by)))
if dr==bx{goto ai
}
ax=0
aj:if ax!=0{B=bw
bz=ax
goto s
}
ds= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b))=b+144
dt=Fn11991(m,ds,0,9523103,b)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
goto b
aa:dg= *_i32(a,uint32(as))
a9=dg
goto r
t:al=9
am=5
an=c6
ao=c7
goto c
ak:au=l0+80
bg=int32(*_u8(a,uint32(l0)+88))
if bg!=6{goto al
}
bj= *_i32(a,uint32(au))
if bj==0{A=k
goto u
}
bk=bj
am:A=bk+20
u:bl=4
bm=0
if K!=bl{h=bm
f=q
c=A
goto d
}
bn=l0+96
bo=7
bp=int32(*_u8(a,uint32(l0)+104))
if bp==bo{goto an
}
if bp==1{h=bm
f=q
c=A
goto d
}
al=9
am=bo
an=bn
ao=bl
goto c
ab:at=l0- -64
ba=int32(*_u8(a,uint32(l0)+72))
if ba!=6{goto ao
}
bd= *_i32(a,uint32(at))
if bd==0{q=k
goto v
}
be=bd
ap:q=be+20
v:if 3<=uint32(K){goto ak
}
bf=q
goto ac
ao:if ba==1{q=k
goto v
}
bb=2
bc=Fn11520(m,at,bb)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if bc!=0{be=bc
goto ap
}
c6=at
c7=bb
goto t
al:if bg==1{A=k
goto u
}
bh=3
bi=Fn11520(m,au,bh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if bi==0{c6=au
c7=bh
goto t
}
bk=bi
goto am
an:h=bn
f=q
c=A
goto d
s:bA=9361521
bB=int32(*_u8(a,uint32(B)))
if bB==0{goto aq
}
ay=B+1
r=bA
az=3
C=bB
ar:bC=int32(*_u8(a,uint32(r)))
if C!=bC{L=r
N=C
goto e
}
if bC==0{L=r
N=C
goto e
}
if az==0{L=r
N=C
goto e
}
aA=1
bD=r+aA
bE=int32(*_u8(a,uint32(ay)))
if bE!=0{ay=ay+aA
r=bD
az=az-aA
C=bE
goto ar
}
L=bD
N=0
e:bF=L
bG=N
as:dv=int32(*_u8(a,uint32(bF)))
if bG-dv!=0{D=B
O=bz
goto w
}
Fn13870(m,8192,8603768,0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx= *(*int32)(unsafe.Add(a,_consts[35]))
if dx!=0{goto b
}
bH=0
aB=Fn11241(m,B+4,9137603,8,bH,bH)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if aB!=0{goto at
}
au:dC= *(*int32)(unsafe.Add(a,_consts[34]))
Fn11514(m,dC,1,9271053,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto b
ad:aw=br
goto ae
af: *_i32(a,uint32(bs))=0
bv= -1
goto ag
ah:dp= *(*int32)(unsafe.Add(a,_consts[34]))
Fn11514(m,dp,1,8939022,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto b
ai:ax=by
goto aj
w:bK=Fn13251(m,27991232,D,O-D)
a=m.M
if bK!=0{goto av
}
l=0
aw:if l==0{goto ax
}
dL= *_i32(a,uint32(l))
dM= *_i32(a,uint32(l)+4)
bL=Fn13251(m,27991288,dL,dM)
a=m.M
if bL!=0{goto ay
}
g=k
az:bM= *(*int32)(unsafe.Add(a,_consts[36]))
bN= *(*int32)(unsafe.Add(a,_consts[37]))
if bN==0{W=bM
goto x
}
dO= *(*int32)(unsafe.Add(a,_consts[38]))
P=dO
E=bM
bO=bN<<5
aA:dP=int32(*_u8(a,uint32(P+8)))
if dP==0{S=E
goto y
}
if l2==E{S=E
goto y
}
s= *_i32(a,uint32(P))
if l2==s{bY=E
goto z
}
dQ=int32(*_u8(a,uint32(s)+16))
if dQ&1!=0{goto aB
}
bS=l2
aC:Q= *_i32(a,uint32(bS)+8)
bT=base.B2i32(Q==s)
if Q==s{R=bT
goto f
}
if Q!=0{bS=Q
goto aC
}
R=bT
f:bU=R
aD:bV= *(*int32)(unsafe.Add(a,_consts[36]))
if bU!=0{bY=bV
goto z
}
S=bV
y:bW=32
bX=bO-bW
if bX!=0{P=P+bW
E=S
bO=bX
goto aA
}
W=S
x:b6=1
if l3!=0{goto A
}
if l2==W{goto A
}
Y=b6
Z=l1
g:F= *_i32(a,uint32(Z-8))
if h==0{goto B
}
G= *_i32(a,uint32(h))
ap=12
ca=0
ed=int32(*_u8(a,uint32(G)+8))
if ed&4!=0{goto aE
}
cc= *_i32(a,uint32(G)+16)
eg= *_i32(a,uint32(G)+12)
cd= *_i32(a,uint32(cc+(eg|base.I32_wrap_i64(ap))<<2))
if cd== -1{aJ=ca
goto h
}
ce=cd
aF:aa=ce+cc
fV= *_i64(a,uint32(aa)+16)
if fV!=ap{goto C
}
eh= *_i32(a,uint32(aa)+24)
if eh!=0{goto C
}
t=aa
D:if t==0{goto B
}
cg=int32(*_u8(a,uint32(t)+8))
if cg==10{goto aG
}
u=t
aK=cg
aH:if aK&255==6{goto aI
}
ck=aK
aJ:if ck&255==4{goto aK
}
fX=Fn13641(m,u,0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
c8=fX
aL: *_i32(a,uint32(b)+16)=D
if c!=0{goto aM
}
cl=9844351
aN: *_i32(a,uint32(b)+24)=cl
if f!=0{goto aO
}
cm=9844351
aP: *_i32(a,uint32(b)+20)=cm
cn=0
co=Fn13852(m,cn,8608425,b+16)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if c8!=0{d=co
goto E
}
i=F
x=co
aT=cn
af=0
aQ:if x==0{goto i
}
eS=int32(*_u8(a,uint32(x)+4))
if eS&64!=0{goto i
}
eT= *_i32(a,uint32(x))
cC=eT-1
*_i32(a,uint32(x))=cC
if cC!=0{goto i
}
Fn11415(m,x)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if aT==0{goto F
}
n=i
ag=af
ah=1
j:I= *_i32(a,uint32(h))
aq=0
cF=0
fa=int32(*_u8(a,uint32(I)+8))
if fa&4!=0{goto aR
}
cH= *_i32(a,uint32(I)+16)
fd= *_i32(a,uint32(I)+12)
cI= *_i32(a,uint32(cH+(fd|base.I32_wrap_i64(aq))<<2))
if cI== -1{aZ=cF
goto k
}
cJ=cI
aS:ai=cJ+cH
f2= *_i64(a,uint32(ai)+16)
if f2!=aq{goto G
}
fe= *_i32(a,uint32(ai)+24)
if fe!=0{goto G
}
y=ai
H:if y!=0{goto aT
}
fj=int32(*_u8(a,uint32(n)+16))
fk=fj|2
*_u8(a,uint32(n)+16)=uint8(fk)
aU:J= *_i32(a,uint32(h))
ar=3
cM=0
fl=int32(*_u8(a,uint32(J)+8))
if fl&4!=0{goto aV
}
cO= *_i32(a,uint32(J)+16)
fo= *_i32(a,uint32(J)+12)
cP= *_i32(a,uint32(cO+(fo|base.I32_wrap_i64(ar))<<2))
if cP== -1{a0=cM
goto l
}
cQ=cP
aW:aj=cQ+cO
f6= *_i64(a,uint32(aj)+16)
if f6!=ar{goto I
}
fp= *_i32(a,uint32(aj)+24)
if fp!=0{goto I
}
z=aj
J:if z==0{a5=2
goto K
}
fq=int32(*_u8(a,uint32(z)+8))
if fq==4{goto aX
}
f8=Fn13641(m,z,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
a5=f8
K:cT=ah
e=n
a1=ag
db=a5
aY: *_u8(a,uint32(e)+18)=uint8(db)
fu= *_i32(a,uint32(e)+24)
if fu==0{goto L
}
if f!=0{goto aZ
}
a0:if c==0{goto M
}
fw= *_i32(a,uint32(e)+12)
if fw!=0{goto M
}
L:cU=0
Fn10898(m,cU,1,8402354,cU)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
M:fy= *(*int32)(unsafe.Add(a,_consts[34]))
cV=b+136
if cV!=0{goto a1
}
a2: *(*int32)(unsafe.Add(a,_consts[39]))=fy
*(*int32)(unsafe.Add(a,_consts[40]))=1
if cT==0{goto a3
}
a4:if h==0{goto N
}
a2= *_i32(a,uint32(h))
cX= *_i32(a,uint32(a2)+20)
if cX==0{goto N
}
fI= *_i32(a,uint32(a2)+16)
cY=0
cZ=cX
o=fI
c0=cY
ak=cY
a5:fJ=int32(*_u8(a,uint32(a2)+8))
if fJ&4!=0{goto a6
}
fK= *_i32(a,uint32(o)+24)
ga= *_i64(a,uint32(o)+16)
a3=fK
c1=ak
dc=ga
c2=o+32
a7:c3=int32(*_u8(a,uint32(o)+8))
if c3==0{goto O
}
if a3!=0{goto O
}
if c3==10{goto a8
}
c4=o
a9:fM=Fn5345(m,e,dc,c4,4)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
O:c5=cZ-1
if c5!=0{cZ=c5
o=c2
c0=a3
ak=c1
goto a5
}
N:gb= *_i64(a,uint32(b+136))
*(*int64)(unsafe.Add(a,_consts[39]))=base.I64_rotl(gb,int64(32))
goto b
aq:bF=bA
bG=0
goto as
ba:bI=58
bJ=Fn37989(m,aC,bI)
a=m.M
dE=int32(*_u8(a,uint32(bJ)))
if dE==bI{goto bb
}
aD=0
bc:if aD!=0{D=aC
O=aD
goto w
}
dF= *(*int32)(unsafe.Add(a,_consts[34]))
Fn11514(m,dF,1,9542357,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto b
at:aC=Fn11221(m,aB,b+144,512,0)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=Fn11207(m,aB,3)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if aC!=0{goto ba
}
goto au
bb:aD=bJ
goto bc
av:dH= *_i32(a,uint32(bK))
l=dH
goto aw
ax:dI= *(*int32)(unsafe.Add(a,_consts[34]))
dJ=Fn11991(m,dI,0,8655116,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto b
ay:dN= *_i32(a,uint32(bL))
g=dN
goto az
P:ea=Fn11547(m,l3,b9)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec= *_i32(a,uint32(l3))
Y=0
Z=ec
goto g
bd:if l2==0{W=bY
goto x
}
if g!=0{goto be
}
d0= *_i32(a,uint32(l2)+4)
if l3!=0{goto bf
}
aI=8517445
bg: *_i32(a,uint32(b)+84)=aI
*_i32(a,uint32(b)+88)=aI
*_i32(a,uint32(b)+80)=d0+20
d1= *(*int32)(unsafe.Add(a,_consts[34]))
d2=Fn11991(m,d1,0,9086772,b+80)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
goto b
z:goto bd
aB:bP= *_i32(a,uint32(l2)+312)
if bP==0{goto bh
}
dR= *_i32(a,uint32(l2)+328)
aE=dR
aF=bP-1
bi:bQ= *_i32(a,uint32(aE))
bR=base.B2i32(bQ==s)
if bQ==s{R=bR
goto f
}
if aF!=0{aE=aE+4
aF=aF-1
goto bi
}
R=bR
goto f
bh:bU=0
goto aD
be:if l2==g{goto Q
}
dS=int32(*_u8(a,uint32(g)+16))
if dS&1!=0{goto bj
}
b2=l2
bk:T= *_i32(a,uint32(b2)+8)
b3=base.B2i32(T==g)
if T==g{U=b3
goto m
}
if T!=0{b2=T
goto bk
}
U=b3
m:b4=U
bl:if b4!=0{goto Q
}
dU= *_i32(a,uint32(g)+4)
dV= *_i32(a,uint32(l2)+4)
dW= *_i32(a,uint32(l))
if l3!=0{goto bm
}
V=8517445
bn: *_i32(a,uint32(b+112))=V
*_i32(a,uint32(b+116))=V
*_i32(a,uint32(b)+100)=V
*_i32(a,uint32(b)+104)=dW
b5=20
*_i32(a,uint32(b)+96)=dV+b5
*_i32(a,uint32(b)+108)=dU+b5
dX= *(*int32)(unsafe.Add(a,_consts[34]))
dY=Fn11991(m,dX,0,9086671,b+96)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto b
Q:if l3!=0{b9=l2
goto P
}
Y=1
Z=l1
goto g
bj:bZ= *_i32(a,uint32(l2)+312)
if bZ==0{goto bo
}
dT= *_i32(a,uint32(l2)+328)
aG=dT
aH=bZ-1
bp:b0= *_i32(a,uint32(aG))
b1=base.B2i32(b0==g)
if b0==g{U=b1
goto m
}
if aH!=0{aG=aG+4
aH=aH-1
goto bp
}
U=b1
goto m
bo:b4=0
goto bl
bm:V=8519623
goto bn
bf:aI=8519623
goto bg
A:if g!=0{goto bq
}
b8=l2
br:if l3==0{Y=b6
Z=l1
goto g
}
b9=b8
goto P
bq:if l2==W{b8=g
goto br
}
d4= *_i32(a,uint32(g)+4)
d5= *_i32(a,uint32(l2)+4)
d6= *_i32(a,uint32(l))
if l3!=0{goto bs
}
X=8517445
bt: *_i32(a,uint32(b- -64))=X
*_i32(a,uint32(b+68))=X
*_i32(a,uint32(b)+52)=X
*_i32(a,uint32(b)+56)=d6
b7=20
*_i32(a,uint32(b)+48)=d5+b7
*_i32(a,uint32(b)+60)=d4+b7
d7= *(*int32)(unsafe.Add(a,_consts[34]))
d8=Fn11991(m,d7,0,9086671,b+48)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto b
bs:X=8519623
goto bt
bu:fs=int32(*_u8(a,uint32(j)+16))
ft=fs|2
*_u8(a,uint32(j)+16)=uint8(ft)
cS=0
cT=cS
e=j
a1=cS
db=2
goto aY
n:e9=4
*_u16(a,uint32(j)+38)=uint16(e9)
*_i32(a,uint32(j)+12)=aY
if h==0{goto bu
}
cE=0
n=j
ag=cE
ah=cE
goto j
R:e7=Fn11471(m,c)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
aY=e7
goto n
o:e6=4
*_u16(a,uint32(i)+38)=uint16(e6)
*_i32(a,uint32(i)+12)=aX
n=i
ag=1
ah=0
goto j
S:e4=Fn11493(m,c)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
aX=e4
goto o
bv:aW=0
*_i32(a,uint32(i)+8)=aW
if c==aW{aX=aW
goto o
}
goto S
bw:e2=Fn11471(m,f)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
*_i32(a,uint32(j)+8)=e2
if c!=0{goto R
}
aY=0
goto n
bx:eY=Fn11493(m,aU)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
*_i32(a,uint32(i)+24)=eY
if f==0{goto bv
}
e0=Fn11493(m,f)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
*_i32(a,uint32(i)+8)=e0
if c!=0{goto S
}
aX=0
goto o
T:eW=Fn11471(m,cD)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
*_i32(a,uint32(j)+24)=eW
if f!=0{goto bw
}
aV=0
*_i32(a,uint32(j)+8)=aV
if c==aV{aY=aV
goto n
}
goto R
E:ev=28089568
c9= *_i64(a,uint32(d)+8)
if c9==0{goto by
}
a4=c9
bz:aM= *(*int32)(unsafe.Add(a,_consts[41]))
ew= *(*int32)(unsafe.Add(a,_consts[42]))
cq= *_i32(a,uint32(aM+(ew|base.I32_wrap_i64(a4))<<2))
if cq== -1{goto bA
}
aN=cq+aM
cr= *_i32(a,uint32(aN)+24)
if cr==d{aP=aN
goto U
}
ac=aN
ad=cr
bB:f0= *_i64(a,uint32(ac)+16)
if f0!=a4{goto p
}
if ad==0{goto p
}
cs= *_i32(a,uint32(ad)+16)
ex= *_i32(a,uint32(d)+16)
if cs!=ex{goto p
}
ey=Fn37983(m,ad+20,d+20,cs)
a=m.M
if ey==0{aP=ac
goto U
}
p:ct= *_i32(a,uint32(ac)+12)
if ct== -1{goto bC
}
aO=ct+aM
cu= *_i32(a,uint32(aO)+24)
if cu!=d{ac=aO
ad=cu
goto bB
}
aP=aO
U:ae=aP
V:if ae==0{goto q
}
ez= *(*int32)(unsafe.Add(a,_consts[43]))
aQ= *_i32(a,uint32(ae))
eA= *_i32(a,uint32(aQ)+16)
if ez!=eA{goto q
}
cv=1
v= *_i32(a,uint32(aQ)+20)
eB= *_i32(a,uint32(v))
cw= *_i32(a,uint32(eB)+44)
if cw==0{w=v
aS=cv
goto W
}
eC=m.T0[cw].(func(*base.Module,int32)int32)(m,v)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if eC!= -1{w=v
aS=cv
goto W
}
cx= *_i32(a,uint32(v)+48)
if 2<=uint32(cx){goto bD
}
eF=Fn13309(m,28089568,d)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
q:p=Fn11492(m,1,96)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
eI=int32(*_u8(a,uint32(p)+16))
aR=1
eJ=eI|aR
*_u8(a,uint32(p)+16)=uint8(eJ)
*_i32(a,uint32(p)+48)=aR
eK= *_i32(a,uint32(d)+16)
cy=Fn11413(m,eK+aR)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
*_i32(a,uint32(p)+40)=cy
eM= *_i32(a,uint32(d)+16)
cz=eM+1
if cz!=0{goto bE
}
bF:eN= *_i32(a,uint32(d)+16)
*_i32(a,uint32(p)+44)=eN
eO= *_i32(a,uint32(F)+64)
*_i32(a,uint32(p)+64)=eO
w=p
aS=0
W:Fn11415(m,F)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if Y!=0{goto bG
}
eQ= *_i32(a,uint32(l3))
cA=eQ
bH: *_i32(a,uint32(cA-8))=w
eR= *_i32(a,uint32(w)+48)
cB=1
*_i32(a,uint32(w)+48)=eR+cB
i=w
x=d
aT=aS
af=cB
goto aQ
B:cp=O+1
eu=Fn37997(m,cp)
a=m.M
*_i32(a,uint32(F)+28)=eu
cD=cp
j=F
goto T
h:t=aJ
goto D
aE:fU=int64(*_u32(a,uint32(G)+20))
if uint64(ap)<uint64(fU){goto bI
}
bJ:t=0
goto D
bI:ee= *_i32(a,uint32(G)+16)
cb=ee+base.I32_wrap_i64(ap)<<4
ef=int32(*_u8(a,uint32(cb)+8))
if ef!=0{aJ=cb
goto h
}
goto bJ
bK:aJ=ca
goto h
C:cf= *_i32(a,uint32(aa)+12)
if cf!= -1{ce=cf
goto aF
}
goto bK
aG:ch= *_i32(a,uint32(t))
ei=int32(*_u8(a,uint32(ch)+16))
u=ch+8
aK=ei
goto aH
aI:ab= *_i32(a,uint32(u))
ej=int32(*_i8(a,uint32(ab)+20))
if ej<=57{goto bL
}
aL=ab
bM:eo= *_i32(a,uint32(aL)+16)
if eo==0{goto X
}
*_i32(a,uint32(b)+32)=D
*_i32(a,uint32(b)+44)=aL+20
if c!=0{goto bN
}
ci=9844351
bO: *_i32(a,uint32(b)+40)=ci
if f!=0{goto bP
}
cj=9844351
bQ: *_i32(a,uint32(b)+36)=cj
ep=Fn13852(m,0,8608466,b+32)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
d=ep
goto E
X:er=int32(*_u8(a,uint32(u)+8))
ck=er
goto aJ
bL:ek= *_i32(a,uint32(ab)+16)
H=0
el=Fn13637(m,ab+20,ek,H,H,H,H,H)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el!=0{goto X
}
en= *_i32(a,uint32(u))
aL=en
goto bM
bN:ci=c
goto bO
bP:cj=f
goto bQ
aK:fW= *_i64(a,uint32(u))
c8=fW
goto aL
aM:cl=c
goto aN
aO:cm=f
goto aP
by:fY=Fn13772(m,d)
a=m.M
fZ= *_i64(a,uint32(d)+8)
a4=fZ
goto bz
bA:ae=0
goto V
bC:ae=0
goto V
bD: *_i32(a,uint32(v)+48)=cx-1
Fn13501(m,aQ)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto q
bE:base.MemoryCopy(m,cy,d+20,cz)
goto bF
bG:cA=l1
goto bH
F:aU=O+1
eV=Fn37997(m,aU)
a=m.M
*_i32(a,uint32(i)+28)=eV
if af!=0{goto bx
}
cD=aU
j=i
goto T
i:if aT==0{goto F
}
n=i
ag=af
ah=1
goto j
k:y=aZ
goto H
aR:f1=int64(*_u32(a,uint32(I)+20))
if uint64(aq)<uint64(f1){goto bR
}
bS:y=0
goto H
bR:fb= *_i32(a,uint32(I)+16)
cG=fb+base.I32_wrap_i64(aq)<<4
fc=int32(*_u8(a,uint32(cG)+8))
if fc!=0{aZ=cG
goto k
}
goto bS
bT:aZ=cF
goto k
G:cK= *_i32(a,uint32(ai)+12)
if cK!= -1{cJ=cK
goto aS
}
goto bT
aT:ff=int32(*_u8(a,uint32(y)+8))
if ff==4{goto bU
}
f4=Fn13641(m,y,0)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
da=f4
bV:fh=int32(*_u8(a,uint32(n)+16))
if da==0{goto bW
}
cL=2
bX:fi=fh&253|cL
*_u8(a,uint32(n)+16)=uint8(fi)
goto aU
bU:f3= *_i64(a,uint32(y))
da=f3
goto bV
bW:cL=0
goto bX
l:z=a0
goto J
aV:f5=int64(*_u32(a,uint32(J)+20))
if uint64(ar)<uint64(f5){goto bY
}
bZ:z=0
goto J
bY:fm= *_i32(a,uint32(J)+16)
cN=fm+base.I32_wrap_i64(ar)<<4
fn=int32(*_u8(a,uint32(cN)+8))
if fn!=0{a0=cN
goto l
}
goto bZ
b0:a0=cM
goto l
I:cR= *_i32(a,uint32(aj)+12)
if cR!= -1{cQ=cR
goto aW
}
goto b0
aX:f7= *_i64(a,uint32(z))
a5=f7
goto K
aZ:fv= *_i32(a,uint32(e)+8)
if fv==0{goto L
}
goto a0
a1:f9= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(cV))=base.I64_rotl(f9,int64(32))
goto a2
b1:if a1!=0{goto b2
}
b3:gc= *_i64(a,uint32(b+136))
*(*int64)(unsafe.Add(a,_consts[39]))=base.I64_rotl(gc,int64(32))
fP= *(*int32)(unsafe.Add(a,_consts[35]))
if fP!=0{goto b
}
fQ= *(*int32)(unsafe.Add(a,_consts[34]))
fR=Fn11970(m,fQ,9059657,0)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
goto b
a3:fz= *_i32(a,uint32(l)+16)
fA=m.T0[fz].(func(*base.Module,int32,int32)int32)(m,e,h)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA==0{goto b1
}
if a1==0{goto Y
}
fC= *_i32(a,uint32(e)+40)
fD= *_i32(a,uint32(e)+44)
fE= *(*int32)(unsafe.Add(a,_consts[43]))
fF=Fn13514(m,fC,fD,e,fE)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if fF!=0{goto Y
}
cW=0
Fn10898(m,cW,1,8399201,cW)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
Y: *_i32(a,uint32(e)+60)=l
goto a4
a6:a3=c0
c1=ak+1
dc=base.I64_extend_i32_u(ak)
c2=o+16
goto a7
a8:fL= *_i32(a,uint32(o))
c4=fL+8
goto a9
b2:fO= *_i32(a,uint32(e)+48)
*_i32(a,uint32(e)+48)=fO-1
goto b3
}
func Fn5873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dO,i0,b,dP,f,i1,i2,dQ,i3,bH,dR,i4,i5,i6,i7,dS int32
var i8,g,i9,ja,jb,dT,jc,bI,dU,jd,je,jf,jg,jh,dV,ji int32
var be,bf,bJ,jj,dW,bK,bL,bM,dX,dY,dZ,bN,d0,bO,jk,jl int32
var jm,bP,jn,jo,jp,jq,jr,js,jt,ju,jv,jw,d1,d2,bQ,bR int32
var d3,jx,d4,jy,d5,bS,d6,bT,jz,jA,jB,d7,jC,d8,d9,bU int32
var bV,ea,jD,eb,jE,ec,bW,ed,bX,jF,jG,jH,bg,ee,jI,bh int32
var jJ,jK,jL,jM,jN,jO,jP,jQ,jR,jS,jT,ef,eg,jU,bY,t int32
var eh,jV,jW,jX,bZ,b0,b1,jY,ei,b2,b3,b4,ej,ek,el,b5 int32
var em,b6,en,jZ,au,eo,ep,j0,j1,j2,j3,j4,j5,b7,j6,j7 int32
var av,eq,er,aw,j8,bi,es,et,j9,ka,kb,kc,kd,ke,kf,kg int32
var kh,ki,kj,kk,kl,eu,km,kn,ko,kp,kq,ev,kr,ew,ks,kt int32
var ex,b8,ku,kv,h,b9,ey,kw,L,ez,N,kx,ax,ky,eA,O int32
var eB,eC,kz,ca,cb,cc,eD,eE,eF,cd,eG,ce,eH,kA,kB,u int32
var kC,kD,kE,ay,eI,kF,eJ,kG,kH,kI,kJ,kK,eK,kL,kM,K int32
var eL,eM,kN,eN,eO,c,cf,kO,kP,eP,kQ,eQ,eR,kR,eS,kS int32
var eT,cg,ch,eU,eV,kT,eW,bj,eX,kU,eY,eZ,e0,e1,n,kV int32
var kW,kX,kY,e2,kZ,e3,e4,k0,az,aA,k1,e5,bk,e6,e7,k2 int32
var k3,e8,k4,k5,k6,e9,k7,k8,bl,fa,ci,k9,la,fb,lb,lc int32
var ld,cj,ck,fc,le,j,o,aB,lf,fd,P,cl,fe,Q,E,ff int32
var lg,lh,fg,li,lj,lk,fh,ll,cm,cn,fi,fj,fk,aC,co,fl int32
var fm,lm,ln,cp,fn,fo,fp,fq,cq,R,aD,lo,cr,fr,fs,aE int32
var lp,cs,ft,fu,ct,fv,cu,fw,F,aF,fx,aG,v,S,fy,lq int32
var lr,fz,ls,lt,lu,fA,lv,w,bm,aH,cv,fB,fC,cw,lw,fD int32
var aI,lx,ly,lz,bn,T,lA,fE,lB,lC,fF,lD,fG,x,cx,lE int32
var cy,fH,fI,cz,bo,aJ,U,lF,cA,fJ,fK,aK,lG,cB,fL,fM int32
var cC,fN,fO,bp,V,fP,fQ,fR,cD,fS,cE,fT,aL,bq,lH,fU int32
var W,cF,fV,fW,lI,lJ,lK,fX,X,lL,fY,lM,lN,fZ,lO,f0 int32
var cG,f1,lP,Y,f2,lQ,Z,cH,cI,lR,cJ,cK,cL,f3,f4,f5 int32
var cM,f6,cN,lS,lT,aM,lU,lV,lW,f7,lX,lY,f8,f9,lZ,ga int32
var d,cO,l5,l6,gb,l7,gc,gd,l8,ge,l9,gf,cP,cQ,gg,gh int32
var ma,gi,br,gj,mb,gk,gl,gm,gn,p,mc,md,me,mf,gp,mg int32
var gq,gr,mh,aN,aO,mi,gs,bs,gt,gu,mj,mk,gv,ml,mm,mn int32
var gw,mo,mp,bt,gx,cR,mq,mr,gy,ms,mt,mu,cS,cT,gz,mv int32
var k,q,aP,mw,gA,aa,cU,gB,ab,G,gC,mx,my,gD,mz,mA int32
var mB,gE,mC,cV,cW,gF,gG,gH,aQ,cX,gI,gJ,mD,mE,cY,gK int32
var gL,gM,gN,cZ,ac,aR,mF,c0,gO,gP,aS,mG,c1,gQ,gR,c2 int32
var gS,c3,gT,H,aT,gU,aU,y,ad,gV,mH,mI,gW,mJ,mK,mL int32
var gX,mM,z,bu,aV,c4,gY,gZ,c5,mN,g0,aW,mO,mP,mQ,bv int32
var ae,mR,g1,mS,mT,g2,mU,g3,A,c6,mV,c7,g4,g5,c8,bw int32
var aX,af,mW,c9,g6,g7,aY,mX,da,g8,g9,db,ha,hb,bx,ag int32
var hc,hd,he,dc,hf,dd,hg,aZ,by,mY,hh,ah,de,hi,hj,mZ int32
var m0,m1,hk,ai,m2,hl,m3,m4,hm,m5,hn,df,ho,m6,aj,hp int32
var m7,ak,dg,dh,m8,di,dj,dk,hq,hr,hs,dl,ht,dm,m9,na int32
var a0,nb,nc,nd,hu,ne,nf,hv,hw,ng,hx,e,dn,nh,ni,hy int32
var nj,hz,hA,nk,hB,nl,hC,do,dp,hD,hE,nm,hF,bz,hG,nn int32
var hH,hI,hJ,hK,r,no,np,nq,nr,hL,ns,hM,hN,nt,a1,a2 int32
var nu,hO,bA,hP,hQ,nv,nw,hR,nx,ny,nz,hS,nA,nB,bB,hT int32
var dq,nC,nD,hU,nE,nF,nG,dr,ds,hV,nH,l,s,a3,nI,hW int32
var al,dt,hX,am,I,hY,nJ,nK,hZ,nL,nM,nN,h0,nO,du,dv int32
var h1,h2,h3,a4,dw,h4,h5,nP,nQ,dx,h6,h7,h8,h9,dy,an int32
var a5,nR,dz,ia,ib,a6,nS,dA,ic,id,dB,ie,dC,ig,J,a7 int32
var ih,a8,B,ao,ii,nT,nU,ij,nV,nW,nX,ik,nY,C,bC,a9 int32
var dD,il,im,dE,nZ,in,ba,n0,n1,n2,bD,ap,n3,io,n4,n5 int32
var ip,n6,iq,D,dF,n7,dG,ir,is,dH,bE,bb,aq,n8,dI,it int32
var iu,bc,n9,dJ,iv,iw,dK,ix,iy,bF,ar,iz,iA,iB,dL,iC int32
var dM,iD,bd,bG,oa,iE,as,dN,iF,iG,ob,oc,od,iH,at,oe int32
var iI,of,og,iJ,oh,iK,oi,oj,ok,ol,om,on,oo,op,oq,or int32
var os,ot,ou,ov,ow,i int32
var iL,iM,iN,ox,iO,oy,iP,iQ,iR,iS,oz,iT,oA,iU,iV,iW int64
var iX,oB,iY,oC,iZ int64
_,_=kj,oj
dO=0
i0=m.G0
b=i0-352
m.G0=b
*_i32(a,uint32(b)+332)=dO
dP=l3|2
f=Fn5868(m,l0,l4,l1,9136329,dP)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
if f==0{goto ao
}
dQ= *_i32(a,uint32(f)+12)
i3= *_i32(a,uint32(dQ)+16)
bH=0
dR=Fn5892(m,dQ+20,i3,bH,bH,bH)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
i5=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if i5!=1{goto t
}
if dR!=0{goto ap
}
aq:Fn9400(m,f)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
dS=0
Fn11192(m,l0,l4,l3,2,1,37,8407206,dS)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
i=dS
b:m.G0=b+352
return i
a:return 0
ao: *_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
Fn11192(m,l0,l4,l3,2,1,61,9590723,b)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
i=dO
goto b
t:g=Fn5868(m,l0,l4,l2,9136329,dP)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
if g==0{goto ar
}
dT= *_i32(a,uint32(g)+12)
jc= *_i32(a,uint32(dT)+16)
bI=0
dU=Fn5892(m,dT+20,jc,bI,bI,bI)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
je=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if je!=1{goto u
}
if dU!=0{goto as
}
at:Fn9400(m,f)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
Fn9400(m,g)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
dV=0
Fn11192(m,l0,l4,l3,2,1,37,8407206,dV)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
i=dV
goto b
ap:i6=int32(*_u8(a,uint32(dR)+268))
if i6&128!=0{goto t
}
goto aq
ar:Fn9400(m,f)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=l1
Fn11192(m,l0,l4,l3,2,1,61,9590723,b+16)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
i=0
goto b
u:be= *_i32(a,uint32(f)+12)
bf= *_i32(a,uint32(g)+12)
if be==bf{goto v
}
bJ= *_i32(a,uint32(be)+16)
jj= *_i32(a,uint32(bf)+16)
if bJ==jj{goto au
}
av:Fn9400(m,f)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
Fn9400(m,g)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
*_i32(a,uint32(b)+196)=l2
*_i32(a,uint32(b)+192)=l1
Fn11192(m,l0,l4,l3,2,1,25,8878587,b+192)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
i=0
goto b
as:jf=int32(*_u8(a,uint32(dU)+268))
if jf&128!=0{goto u
}
goto at
v:if be==0{goto w
}
bP= *_i32(a,uint32(f))
if bP==0{goto w
}
jn= *_i32(a,uint32(f)+20)
if jn!=0{goto aw
}
w:Fn9400(m,f)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
Fn9400(m,g)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
*_i32(a,uint32(b)+40)=l1
*_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+32)=l1
Fn11192(m,l0,l4,l3,2,1,61,9590825,b+32)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
i=0
goto b
au:dW=20
bK=0
if bJ==bK{bO=bK
goto x
}
bL=be+dW
bM=bf+dW
dX=bJ
ax:dY=int32(*_u8(a,uint32(bL)))
dZ=int32(*_u8(a,uint32(bM)))
if dY==dZ{goto ay
}
bO=dY-dZ
x:if bO==0{goto v
}
goto av
ay:bN=1
d0=dX-bN
if d0!=0{bL=bL+bN
bM=bM+bN
dX=d0
goto ax
}
bO=bK
goto x
aw:if bf==0{goto y
}
jr= *_i32(a,uint32(g))
if jr==0{goto y
}
js= *_i32(a,uint32(g)+20)
if js!=0{goto az
}
y:Fn9400(m,f)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
Fn9400(m,g)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
*_i32(a,uint32(b)+56)=l2
*_i32(a,uint32(b)+52)=l2
*_i32(a,uint32(b)+48)=l1
Fn11192(m,l0,l4,l3,2,1,61,9590825,b+48)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
i=0
goto b
az:jw= *_i32(a,uint32(bP)+16)
if jw==4{goto aA
}
aB:Fn9400(m,f)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
Fn9400(m,g)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
*_i32(a,uint32(b)+184)=l1
*_i32(a,uint32(b)+180)=l2
*_i32(a,uint32(b)+176)=l1
Fn11192(m,l0,l4,l3,2,1,44,9590656,b+176)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
i=0
goto b
aC:d7= *_i32(a,uint32(g))
jC= *_i32(a,uint32(d7)+16)
if jC==4{goto aD
}
aE:Fn9400(m,f)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
Fn9400(m,g)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
*_i32(a,uint32(b)+168)=l2
*_i32(a,uint32(b)+164)=l2
*_i32(a,uint32(b)+160)=l1
Fn11192(m,l0,l4,l3,2,1,44,9590656,b+160)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
i=0
goto b
aA:d1=bP+20
d2=8683553
if d1==d2{goto aF
}
bQ=d1
bR=d2
d3=4
aG:jx=int32(*_u8(a,uint32(bQ)))
d4=int32(*_u8(a,uint32(jx)+uint32(_consts[45])))
jy=int32(*_u8(a,uint32(bR)))
d5=int32(*_u8(a,uint32(jy)+uint32(_consts[45])))
if d4==d5{goto aH
}
bT=d4-d5
z:if bT==0{goto aC
}
goto aB
aF:bT=0
goto z
aI:bT=0
goto z
aH:bS=1
d6=d3-bS
if d6!=0{bQ=bQ+bS
bR=bR+bS
d3=d6
goto aG
}
goto aI
aJ:bg=0
ee= *_i32(a,uint32(f)+12)
jI= *_i32(a,uint32(ee)+16)
bh=Fn5892(m,ee+20,jI,bg,bg,b+332)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
*_i32(a,uint32(b)+328)=bh
if bh==0{goto aK
}
jQ=int32(*_u8(a,uint32(bh)+269))
if jQ&1!=0{goto aL
}
ef=bh
aM:eg= *_i32(a,uint32(f)+20)
jU= *_i32(a,uint32(eg)+16)
bY=Fn13251(m,ef+40,eg+21,jU-1)
a=m.M
if bY!=0{goto aN
}
kl= *_i32(a,uint32(b)+328)
eu= *_i32(a,uint32(f)+20)
km= *_i32(a,uint32(eu)+16)
kn=Fn13251(m,kl+96,eu+21,km-1)
a=m.M
if kn!=0{goto A
}
Fn9400(m,f)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
Fn9400(m,g)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
*_i32(a,uint32(b)+132)=l2
*_i32(a,uint32(b)+128)=l1
Fn11192(m,l0,l4,l3,2,1,16,8456569,b+128)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
i=0
goto b
aD:d8=d7+20
d9=8683553
if d8==d9{goto aO
}
bU=d8
bV=d9
ea=4
aP:jD=int32(*_u8(a,uint32(bU)))
eb=int32(*_u8(a,uint32(jD)+uint32(_consts[45])))
jE=int32(*_u8(a,uint32(bV)))
ec=int32(*_u8(a,uint32(jE)+uint32(_consts[45])))
if eb==ec{goto aQ
}
bX=eb-ec
B:if bX==0{goto aJ
}
goto aE
aO:bX=0
goto B
aR:bX=0
goto B
aQ:bW=1
ed=ea-bW
if ed!=0{bU=bU+bW
bV=bV+bW
ea=ed
goto aP
}
goto aR
aK:Fn9400(m,f)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
Fn9400(m,g)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
*_i32(a,uint32(b)+64)=l1
*_i32(a,uint32(b)+68)=l2
jM= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+72)=jM
Fn11192(m,l0,l4,l3,2,1,25,8632771,b- -64)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
jO= *_i32(a,uint32(b)+332)
Fn11415(m,jO)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
i=bg
goto b
aS:Fn9400(m,f)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
Fn9400(m,g)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
*_i32(a,uint32(b)+148)=l2
*_i32(a,uint32(b)+144)=l1
Fn11192(m,l0,l4,l3,2,1,25,8955551,b+144)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
i=bg
goto b
g:Fn9400(m,f)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
Fn9400(m,g)
a=m.M
ot=m.ExcPending
if ot!=0{goto a
}
i=1
goto b
C:oi= *_i32(a,uint32(b)+328)
oj=Fn5833(m,oi,b+332)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
ol= *_i32(a,uint32(b)+332)
if ol==0{goto g
}
Fn9400(m,f)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
Fn9400(m,g)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
*_i32(a,uint32(b)+96)=l1
*_i32(a,uint32(b)+100)=l2
oo= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+104)=oo
Fn11192(m,l0,l4,l3,2,1,25,8632771,b+96)
a=m.M
op=m.ExcPending
if op!=0{goto a
}
oq= *_i32(a,uint32(b)+332)
Fn11415(m,oq)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
i=0
goto b
A:ew=base.B2i32(bY!=0)
ks= *_i32(a,uint32(g)+20)
kt= *_i32(a,uint32(ks)+16)
ex=1
b8=kt-ex
ku= *_i32(a,uint32(f)+20)
kv= *_i32(a,uint32(ku)+16)
h=kv-ex
b9= *_i32(a,uint32(b)+328)
ey= *_i32(a,uint32(b9)+60)
if ey!=0{goto aT
}
eN=ew
eO=b9
aU:c=eO+40
cf=0
kO= *_i32(a,uint32(c)+24)
if kO==cf{goto aV
}
kZ= *_i32(a,uint32(c)+12)
e3=kZ<<2
e4=0-e3
if e4!=0{goto aW
}
aX:az= *_i32(a,uint32(c)+16)
aA= *_i32(a,uint32(c)+20)
k1= *_i32(a,uint32(c)+24)
if aA==k1{goto aY
}
k8=int32(*_u8(a,uint32(az)+8))
if k8==0{goto aZ
}
bl=0
fa=cf
a0:ci=bl+az
k9= *_i32(a,uint32(c)+12)
la= *_i32(a,uint32(ci+16))
fb=(k9|la)<<2
lb= *_i32(a,uint32(c)+16)
lc= *_i32(a,uint32(fb+lb))
*_i32(a,uint32(ci+12))=lc
ld= *_i32(a,uint32(c)+16)
*_i32(a,uint32(ld+fb))=bl
cj=fa+1
ck= *_i32(a,uint32(c)+20)
if uint32(ck)<=uint32(cj){goto a1
}
fc=bl+32
le=int32(*_u8(a,uint32(ci+40)))
if le!=0{bl=fc
fa=cj
goto a0
}
j=ck
o=cj
aB=fc+az
a2:lf=int32(*_u8(a,uint32(c)+10))
if lf==0{goto a3
}
fk= *(*int32)(unsafe.Add(a,_consts[46]))
if fk==0{cu=j
goto D
}
aC= *(*int32)(unsafe.Add(a,_consts[47]))
co=12
fl=fk*co
fm=fl-co
lm=base.I32_div_u_s(fm,co)
if lm&1==0{goto a4
}
fq=aC
cq=j
a5:if uint32(fm)<12{cu=cq
goto D
}
R=fq
aD=cq
a6:lo= *_i32(a,uint32(R))
if c==lo{goto a7
}
aE=aD
a8:lp= *_i32(a,uint32(R+12))
if c==lp{goto a9
}
ct=aE
ba:fv=R+24
if fv!=aC+fl{R=fv
aD=ct
goto a6
}
cu=ct
D:fw=o+1
if uint32(j)<=uint32(fw){aL=o
goto j
}
F=aB
aF=fw
fx=j
aG=cu
v=o
S=aB
bb:fy= *_i32(a,uint32(S)+40)
if fy!=0{goto bc
}
fR=F
cD=fx
fS=aG
cE=v
bd:fT=aF+1
if uint32(fT)<uint32(cD){F=fR
aF=fT
fx=cD
aG=fS
v=cE
S=S+32
goto bb
}
aL=cE
j: *_i32(a,uint32(c)+20)=aL
bq=aL
be:lH=int32(*_u8(a,uint32(c)+10))
if lH==0{goto c
}
fU= *(*int32)(unsafe.Add(a,_consts[46]))
if fU==0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[47]))
cF=12
fV=fU*cF
fW=fV-cF
lI=base.I32_div_u_s(fW,cF)
if lI&1==0{goto bf
}
fX=W
bg:if uint32(fW)<12{goto c
}
X=fX
bh:lL= *_i32(a,uint32(X))
if lL!=c{goto E
}
fY=X+4
lM= *_i32(a,uint32(fY))
if lM!=aA{goto E
}
*_i32(a,uint32(fY))=bq
E:lN= *_i32(a,uint32(X+12))
if lN!=c{goto F
}
fZ=X+16
lO= *_i32(a,uint32(fZ))
if lO!=aA{goto F
}
*_i32(a,uint32(fZ))=bq
F:f0=X+24
if f0!=W+fV{X=f0
goto bh
}
c:cG= *_i32(a,uint32(b)+328)
f1= *_i32(a,uint32(cG)+116)
if f1!=0{goto bi
}
ga=cG
bj:d=ga+96
cO=0
l5= *_i32(a,uint32(d)+24)
if l5==cO{goto bk
}
mg= *_i32(a,uint32(d)+12)
gq=mg<<2
gr=0-gq
if gr!=0{goto bl
}
bm:aN= *_i32(a,uint32(d)+16)
aO= *_i32(a,uint32(d)+20)
mi= *_i32(a,uint32(d)+24)
if aO==mi{goto bn
}
mp=int32(*_u8(a,uint32(aN)+8))
if mp==0{goto bo
}
bt=0
gx=cO
bp:cR=bt+aN
mq= *_i32(a,uint32(d)+12)
mr= *_i32(a,uint32(cR+16))
gy=(mq|mr)<<2
ms= *_i32(a,uint32(d)+16)
mt= *_i32(a,uint32(gy+ms))
*_i32(a,uint32(cR+12))=mt
mu= *_i32(a,uint32(d)+16)
*_i32(a,uint32(mu+gy))=bt
cS=gx+1
cT= *_i32(a,uint32(d)+20)
if uint32(cT)<=uint32(cS){goto bq
}
gz=bt+32
mv=int32(*_u8(a,uint32(cR+40)))
if mv!=0{bt=gz
gx=cS
goto bp
}
k=cT
q=cS
aP=gz+aN
br:mw=int32(*_u8(a,uint32(d)+10))
if mw==0{goto bs
}
gH= *(*int32)(unsafe.Add(a,_consts[46]))
if gH==0{c3=k
goto G
}
aQ= *(*int32)(unsafe.Add(a,_consts[47]))
cX=12
gI=gH*cX
gJ=gI-cX
mD=base.I32_div_u_s(gJ,cX)
if mD&1==0{goto bt
}
gN=aQ
cZ=k
bu:if uint32(gJ)<12{c3=cZ
goto G
}
ac=gN
aR=cZ
bv:mF= *_i32(a,uint32(ac))
if d==mF{goto bw
}
aS=aR
bx:mG= *_i32(a,uint32(ac+12))
if d==mG{goto by
}
c2=aS
bz:gS=ac+24
if gS!=aQ+gI{ac=gS
aR=c2
goto bv
}
c3=c2
G:gT=q+1
if uint32(k)<=uint32(gT){aZ=q
goto k
}
H=aP
aT=gT
gU=k
aU=c3
y=q
ad=aP
bA:gV= *_i32(a,uint32(ad)+40)
if gV!=0{goto bB
}
he=H
dc=gU
hf=aU
dd=y
bC:hg=aT+1
if uint32(hg)<uint32(dc){H=he
aT=hg
gU=dc
aU=hf
y=dd
ad=ad+32
goto bA
}
aZ=dd
k: *_i32(a,uint32(d)+20)=aZ
by=aZ
bD:mY=int32(*_u8(a,uint32(d)+10))
if mY==0{goto d
}
hh= *(*int32)(unsafe.Add(a,_consts[46]))
if hh==0{goto d
}
ah= *(*int32)(unsafe.Add(a,_consts[47]))
de=12
hi=hh*de
hj=hi-de
mZ=base.I32_div_u_s(hj,de)
if mZ&1==0{goto bE
}
hk=ah
bF:if uint32(hj)<12{goto d
}
ai=hk
bG:m2= *_i32(a,uint32(ai))
if m2!=d{goto H
}
hl=ai+4
m3= *_i32(a,uint32(hl))
if m3!=aO{goto H
}
*_i32(a,uint32(hl))=by
H:m4= *_i32(a,uint32(ai+12))
if m4!=d{goto I
}
hm=ai+16
m5= *_i32(a,uint32(hm))
if m5!=aO{goto I
}
*_i32(a,uint32(hm))=by
I:hn=ai+24
if hn!=ah+hi{ai=hn
goto bG
}
d:df= *_i32(a,uint32(b)+328)
ho= *_i32(a,uint32(df)+172)
if ho!=0{goto bH
}
hx=df
bI:e=hx+152
dn=0
nh= *_i32(a,uint32(e)+24)
if nh==dn{goto bJ
}
ns= *_i32(a,uint32(e)+12)
hM=ns<<2
hN=0-hM
if hN!=0{goto bK
}
bL:a1= *_i32(a,uint32(e)+16)
a2= *_i32(a,uint32(e)+20)
nu= *_i32(a,uint32(e)+24)
if a2==nu{goto bM
}
nB=int32(*_u8(a,uint32(a1)+8))
if nB==0{goto bN
}
bB=0
hT=dn
bO:dq=bB+a1
nC= *_i32(a,uint32(e)+12)
nD= *_i32(a,uint32(dq+16))
hU=(nC|nD)<<2
nE= *_i32(a,uint32(e)+16)
nF= *_i32(a,uint32(hU+nE))
*_i32(a,uint32(dq+12))=nF
nG= *_i32(a,uint32(e)+16)
*_i32(a,uint32(nG+hU))=bB
dr=hT+1
ds= *_i32(a,uint32(e)+20)
if uint32(ds)<=uint32(dr){goto bP
}
hV=bB+32
nH=int32(*_u8(a,uint32(dq+40)))
if nH!=0{bB=hV
hT=dr
goto bO
}
l=ds
s=dr
a3=hV+a1
bQ:nI=int32(*_u8(a,uint32(e)+10))
if nI==0{goto bR
}
h3= *(*int32)(unsafe.Add(a,_consts[46]))
if h3==0{dC=l
goto J
}
a4= *(*int32)(unsafe.Add(a,_consts[47]))
dw=12
h4=h3*dw
h5=h4-dw
nP=base.I32_div_u_s(h5,dw)
if nP&1==0{goto bS
}
h9=a4
dy=l
bT:if uint32(h5)<12{dC=dy
goto J
}
an=h9
a5=dy
bU:nR= *_i32(a,uint32(an))
if e==nR{goto bV
}
a6=a5
bW:nS= *_i32(a,uint32(an+12))
if e==nS{goto bX
}
dB=a6
bY:ie=an+24
if ie!=a4+h4{an=ie
a5=dB
goto bU
}
dC=dB
J:ig=s+1
if uint32(l)<=uint32(ig){bd=s
goto l
}
J=a3
a7=ig
ih=l
a8=dC
B=s
ao=a3
bZ:ii= *_i32(a,uint32(ao)+40)
if ii!=0{goto b0
}
iB=J
dL=ih
iC=a8
dM=B
b1:iD=a7+1
if uint32(iD)<uint32(dL){J=iB
a7=iD
ih=dL
a8=iC
B=dM
ao=ao+32
goto bZ
}
bd=dM
l: *_i32(a,uint32(e)+20)=bd
bG=bd
b2:oa=int32(*_u8(a,uint32(e)+10))
if oa==0{goto e
}
iE= *(*int32)(unsafe.Add(a,_consts[46]))
if iE==0{goto e
}
as= *(*int32)(unsafe.Add(a,_consts[47]))
dN=12
iF=iE*dN
iG=iF-dN
ob=base.I32_div_u_s(iG,dN)
if ob&1==0{goto b3
}
iH=as
b4:if uint32(iG)<12{goto e
}
at=iH
b5:oe= *_i32(a,uint32(at))
if oe!=e{goto K
}
iI=at+4
of= *_i32(a,uint32(iI))
if of!=a2{goto K
}
*_i32(a,uint32(iI))=bG
K:og= *_i32(a,uint32(at+12))
if og!=e{goto L
}
iJ=at+16
oh= *_i32(a,uint32(iJ))
if oh!=a2{goto L
}
*_i32(a,uint32(iJ))=bG
L:iK=at+24
if iK!=as+iF{at=iK
goto b5
}
e:if eN&1==0{goto g
}
goto C
b6:ev=int32(*_u16(a,uint32(av)+122))
kr=ev|2
*_u16(a,uint32(av)+122)=uint16(kr)
if ev&8==0{goto C
}
goto A
aL:jR=Fn5895(m,b+328)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
if jR== -1{goto aS
}
jT= *_i32(a,uint32(b)+328)
ef=jT
goto aM
aN:t= *_i32(a,uint32(bY))
eh=int32(*_u16(a,uint32(t)+122))
if eh&4!=0{goto b7
}
bZ= *_i32(a,uint32(f)+20)
b0= *_i32(a,uint32(g)+20)
if bZ==b0{goto g
}
b1= *_i32(a,uint32(bZ)+16)
jY= *_i32(a,uint32(b0)+16)
if b1==jY{goto b8
}
b9:en=128
base.MemoryCopy(m,b+200,t,en)
jZ=eh|4
*_u16(a,uint32(t)+122)=uint16(jZ)
au=0
*_i32(a,uint32(t)+32)=au
*_i32(a,uint32(t)+80)=au
*_i32(a,uint32(t)+108)=au
*_i32(a,uint32(t)+100)=au
*_i32(a,uint32(t)+40)=au
eo= *_i32(a,uint32(b)+328)
ep= *_i32(a,uint32(g)+20)
j0= *_i32(a,uint32(ep)+16)
j1=int32(*_u8(a,uint32(eo)+44))
if j1&en!=0{goto ca
}
j4=Fn11445(m)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
b7=j4
cb:base.MemoryCopy(m,b7,b+200,int32(128))
*_i32(a,uint32(b)+344)=13
*_i32(a,uint32(b)+336)=b7
j6=Fn13293(m,eo+40,ep+21,j0-1,b+336)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
av= *_i32(a,uint32(j6))
eq= *_i32(a,uint32(g)+20)
er= *_i32(a,uint32(eq)+16)
aw=Fn11462(m,(er+27)&-8)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
bi=er-1
*_i32(a,uint32(aw)+16)=bi
*_i64(a,uint32(aw)+8)=0
*_i64(a,uint32(aw))=94489280513
es=aw+20
if bi!=0{goto cc
}
cd:et=0
*_u8(a,uint32(bi+es))=uint8(et)
*_i32(a,uint32(av)+48)=aw
j9=Fn5903(m,t,av,b+332)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
if j9!= -1{goto b6
}
Fn9400(m,f)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
Fn9400(m,g)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
*_i32(a,uint32(b)+80)=l1
*_i32(a,uint32(b)+84)=l2
kd= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+88)=kd
Fn11192(m,l0,l4,l3,2,1,25,8632771,b+80)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
kf= *_i32(a,uint32(b)+332)
Fn11415(m,kf)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
kh= *_i32(a,uint32(b)+328)
ki= *_i32(a,uint32(av)+48)
kj=Fn13309(m,kh+40,ki)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
i=et
goto b
b7:Fn9400(m,f)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
Fn9400(m,g)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
*_i32(a,uint32(b)+116)=l2
*_i32(a,uint32(b)+112)=l1
Fn11192(m,l0,l4,l3,2,1,16,9036196,b+112)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
i=0
goto b
b8:ei=20
b2=0
if b1==b2{b6=b2
goto M
}
b3=bZ+ei
b4=b0+ei
ej=b1
ce:ek=int32(*_u8(a,uint32(b3)))
el=int32(*_u8(a,uint32(b4)))
if ek==el{goto cf
}
b6=ek-el
M:if b6==0{goto g
}
goto b9
cf:b5=1
em=ej-b5
if em!=0{b3=b3+b5
b4=b4+b5
ej=em
goto ce
}
b6=b2
goto M
ca:j2=Fn11413(m,128)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
b7=j2
goto cb
cc:base.MemoryCopy(m,es,eq+21,bi)
goto cd
aT:kw= *_i32(a,uint32(b9)+56)
L=kw
ez=ey<<5
N=ew
cg:kx=int32(*_u8(a,uint32(L+8)))
if kx==0{K=N
goto f
}
ax= *_i32(a,uint32(L))
ky=int32(*_u8(a,uint32(ax)+122))
if ky&4!=0{K=N
goto f
}
eA=L+24
O= *_i32(a,uint32(eA))
eB= *_i32(a,uint32(O)+16)
if uint32(eB)<=uint32(h){K=N
goto f
}
eC=O+20
kz= *_i32(a,uint32(f)+20)
ca=0
if h==ca{ce=ca
goto N
}
cb=eC
cc=kz+21
eD=h
ch:eE=int32(*_u8(a,uint32(cb)))
eF=int32(*_u8(a,uint32(cc)))
if eE==eF{goto ci
}
ce=eE-eF
N:if ce!=0{K=N
goto f
}
eH=h+eC
kA=int32(*_u8(a,uint32(eH)))
if kA!=47{K=N
goto f
}
kB= *_i32(a,uint32(g)+20)
u=Fn13785(m,kB+21,b8,eH,eB-h)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
kD=int32(*_u16(a,uint32(ax)+122))
kE=kD|2
*_u16(a,uint32(ax)+122)=uint16(kE)
ay= *_i32(a,uint32(ax)+48)
eI= *_i32(a,uint32(ay)+4)
if eI&64!=0{goto m
}
kF= *_i32(a,uint32(ay))
eJ=kF-1
*_i32(a,uint32(ay))=eJ
if eJ!=0{goto m
}
if eI&128!=0{goto cj
}
Fn11415(m,ay)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
m:kH=int32(*_u8(a,uint32(u)+4))
if kH&64==0{goto ck
}
cl: *_i32(a,uint32(ax)+48)=u
kJ=int32(*_u8(a,uint32(O)+4))
if kJ&64!=0{goto O
}
kK= *_i32(a,uint32(O))
eK=kK-1
*_i32(a,uint32(O))=eK
if eK!=0{goto O
}
Fn11415(m,O)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
O:iL= *_i64(a,uint32(u)+8)
if iL==0{goto cm
}
iN=iL
cn: *_i32(a,uint32(eA))=u
*_i64(a,uint32(L+16))=iN
K=1
f:eL=32
eM=ez-eL
if eM!=0{L=L+eL
ez=eM
N=K
goto cg
}
kN= *_i32(a,uint32(b)+328)
eN=K
eO=kN
goto aU
ci:cd=1
eG=eD-cd
if eG!=0{cb=cb+cd
cc=cc+cd
eD=eG
goto ch
}
ce=ca
goto N
cj:Fn38023(m,ay)
a=m.M
goto m
ck:kI= *_i32(a,uint32(u))
*_i32(a,uint32(u))=kI+1
goto cl
cm:kM= *_i32(a,uint32(u)+16)
iM=Fn13773(m,u+20,kM)
a=m.M
*_i64(a,uint32(u)+8)=iM
iN=iM
goto cn
aV:kP=int32(*_u8(a,uint32(c)+8))
if kP&8!=0{goto c
}
eP=0
*_i32(a,uint32(c)+20)=eP
kQ= *_i32(a,uint32(c)+12)
eQ=kQ<<2
eR=eP-eQ
if eR!=0{goto co
}
cp:eS=0
*_i32(a,uint32(c)+32)=eS
kS=int32(*_u8(a,uint32(c)+10))
if kS==eS{goto c
}
eT= *(*int32)(unsafe.Add(a,_consts[46]))
if eT==0{goto c
}
cg= *(*int32)(unsafe.Add(a,_consts[47]))
ch=12
eU=eT*ch
eV=eU-ch
kT=base.I32_div_u_s(eV,ch)
eW=(kT+1)&3
if eW!=0{goto cq
}
e1=cg
cr:if uint32(eV)<36{goto c
}
n=e1
cs:kV= *_i32(a,uint32(n))
if c==kV{goto ct
}
cu:kW= *_i32(a,uint32(n+12))
if c==kW{goto cv
}
cw:kX= *_i32(a,uint32(n+24))
if c==kX{goto cx
}
cy:kY= *_i32(a,uint32(n+36))
if c==kY{goto cz
}
cA:e2=n+48
if e2!=eU+cg{n=e2
goto cs
}
goto c
co:kR= *_i32(a,uint32(c)+16)
base.MemoryFill(m,kR+eQ,int32(255),eR)
goto cp
cq:bj=cg
eX=eW*12
cB:kU= *_i32(a,uint32(bj))
if c==kU{goto cC
}
cD:eY=12
eZ=bj+eY
e0=eX-eY
if e0!=0{bj=eZ
eX=e0
goto cB
}
e1=eZ
goto cr
cC: *_i32(a,uint32(bj+4))=0
goto cD
ct: *_i32(a,uint32(n+4))=0
goto cu
cv: *_i32(a,uint32(n+16))=0
goto cw
cx: *_i32(a,uint32(n+28))=0
goto cy
cz: *_i32(a,uint32(n+40))=0
goto cA
aW:k0= *_i32(a,uint32(c)+16)
base.MemoryFill(m,k0+e3,int32(255),e4)
goto aX
aY:e5=0
bk=e5
e6=e5
cE:e7=bk+az
k2= *_i32(a,uint32(c)+12)
k3= *_i32(a,uint32(e7+16))
e8=(k2|k3)<<2
k4= *_i32(a,uint32(c)+16)
k5= *_i32(a,uint32(e8+k4))
*_i32(a,uint32(e7+12))=k5
k6= *_i32(a,uint32(c)+16)
*_i32(a,uint32(k6+e8))=bk
e9=e6+1
k7= *_i32(a,uint32(c)+20)
if uint32(e9)<uint32(k7){bk=bk+32
e6=e9
goto cE
}
goto c
a1:bq=ck
goto be
aZ:j=aA
o=cf
aB=az
goto a2
a3:fd=o+1
if uint32(j)<=uint32(fd){aL=o
goto j
}
P=aB+32
cl=fd
fe=j
Q=o
E=aB
cF:ff= *_i32(a,uint32(P+8))
if ff!=0{goto cG
}
cm=fe
cn=Q
fi=E
cH:fj=cl+1
if uint32(fj)<uint32(cm){P=P+32
cl=fj
fe=cm
Q=cn
E=fi
goto cF
}
aL=cn
goto j
cG:ox= *_i64(a,uint32(P))
*_i32(a,uint32(E)+8)=ff
*_i64(a,uint32(E))=ox
iO= *_i64(a,uint32(P+16))
*_i64(a,uint32(E)+16)=iO
lg= *_i32(a,uint32(P+24))
*_i32(a,uint32(E)+24)=lg
lh= *_i32(a,uint32(c)+12)
fg=(lh|base.I32_wrap_i64(iO))<<2
li= *_i32(a,uint32(c)+16)
lj= *_i32(a,uint32(fg+li))
*_i32(a,uint32(E)+12)=lj
lk= *_i32(a,uint32(c)+16)
*_i32(a,uint32(lk+fg))=Q<<5
fh= *_i32(a,uint32(c)+32)
if uint32(fh)<=uint32(Q){goto P
}
if uint32(cl)<uint32(fh){goto P
}
*_i32(a,uint32(c)+32)=Q
P:ll= *_i32(a,uint32(c)+20)
cm=ll
cn=Q+1
fi=E+32
goto cH
a4:ln= *_i32(a,uint32(aC))
if c==ln{goto cI
}
fp=j
cJ:fq=aC+12
cq=fp
goto a5
cI:cp= *_i32(a,uint32(aC)+4)
if uint32(cp)<uint32(j){goto cK
}
fn=j
cL:if uint32(o)<uint32(cp){goto cM
}
fo=j
cN:fp=fo
goto cJ
cK:fn=cp
goto cL
cM:fo=fn
goto cN
a7:cr= *_i32(a,uint32(R+4))
if uint32(cr)<uint32(aD){goto cO
}
fr=aD
cP:if uint32(o)<uint32(cr){goto cQ
}
fs=aD
cR:aE=fs
goto a8
cO:fr=cr
goto cP
cQ:fs=fr
goto cR
a9:cs= *_i32(a,uint32(R+16))
if uint32(cs)<uint32(aE){goto cS
}
ft=aE
cT:if uint32(o)<uint32(cs){goto cU
}
fu=aE
cV:ct=fu
goto ba
cS:ft=cs
goto cT
cU:fu=ft
goto cV
bc:oy= *_i64(a,uint32(S)+32)
*_i32(a,uint32(F)+8)=fy
*_i64(a,uint32(F))=oy
iP= *_i64(a,uint32(S)+48)
*_i64(a,uint32(F)+16)=iP
lq= *_i32(a,uint32(S)+56)
*_i32(a,uint32(F)+24)=lq
lr= *_i32(a,uint32(c)+12)
fz=(lr|base.I32_wrap_i64(iP))<<2
ls= *_i32(a,uint32(c)+16)
lt= *_i32(a,uint32(fz+ls))
*_i32(a,uint32(F)+12)=lt
lu= *_i32(a,uint32(c)+16)
*_i32(a,uint32(lu+fz))=v<<5
fA= *_i32(a,uint32(c)+32)
if uint32(fA)<=uint32(v){goto Q
}
if uint32(aF)<uint32(fA){goto Q
}
*_i32(a,uint32(c)+32)=v
Q:if uint32(aF)<uint32(aG){goto cW
}
w= *(*int32)(unsafe.Add(a,_consts[47]))
bm=12
aH=w+bm
cv= *(*int32)(unsafe.Add(a,_consts[46]))
fB=cv*bm
fC=w+fB
cw=fB-bm
lw=base.I32_div_u_s(cw,bm)
fD=lw&1
aI=aG
cX:lx=int32(*_u8(a,uint32(c)+10))
if lx==0{goto R
}
if cv==0{goto cY
}
if fD!=0{bn=w
goto n
}
ly= *_i32(a,uint32(w))
if ly!=c{bn=aH
goto n
}
lz= *_i32(a,uint32(w)+4)
if lz!=aI{bn=aH
goto n
}
*_i32(a,uint32(w)+4)=v
bn=aH
n:if uint32(cw)<12{goto R
}
T=bn
cZ:lA= *_i32(a,uint32(T))
if lA!=c{goto S
}
fE=T+4
lB= *_i32(a,uint32(fE))
if lB!=aI{goto S
}
*_i32(a,uint32(fE))=v
S:lC= *_i32(a,uint32(T+12))
if lC!=c{goto T
}
fF=T+16
lD= *_i32(a,uint32(fF))
if lD!=aI{goto T
}
*_i32(a,uint32(fF))=v
T:fG=T+24
if fG!=fC{T=fG
goto cZ
}
R:x= *_i32(a,uint32(c)+20)
if cv==0{goto c0
}
cx=aI+1
if fD!=0{cz=w
bo=x
goto U
}
lE= *_i32(a,uint32(w))
if lE!=c{cz=aH
bo=x
goto U
}
cy= *_i32(a,uint32(w)+4)
if uint32(cy)<uint32(x){goto c1
}
fH=x
c2:if uint32(cy)<uint32(cx){goto c3
}
fI=fH
c4:cz=aH
bo=fI
U:if uint32(cw)<12{bp=x
V=bo
goto o
}
aJ=bo
U=cz
c5:lF= *_i32(a,uint32(U))
if c==lF{goto c6
}
aK=aJ
c7:lG= *_i32(a,uint32(U+12))
if c==lG{goto c8
}
cC=aK
c9:fN=U+24
if fN!=fC{aJ=cC
U=fN
goto c5
}
bp=x
V=cC
o:if uint32(V)<=uint32(aF){aI=V
goto cX
}
fP=bp
fQ=V
da:fR=F+32
cD=fP
fS=fQ
cE=v+1
goto bd
cW:lv= *_i32(a,uint32(c)+20)
fP=lv
fQ=aG
goto da
cY:fO= *_i32(a,uint32(c)+20)
bp=fO
V=fO
goto o
c0:bp=x
V=x
goto o
c1:fH=cy
goto c2
c3:fI=x
goto c4
c6:cA= *_i32(a,uint32(U+4))
if uint32(cA)<uint32(aJ){goto db
}
fJ=aJ
dc:if uint32(cA)<uint32(cx){goto dd
}
fK=fJ
de:aK=fK
goto c7
db:fJ=cA
goto dc
dd:fK=aJ
goto de
c8:cB= *_i32(a,uint32(U+16))
if uint32(cB)<uint32(aK){goto df
}
fL=aK
dg:if uint32(cB)<uint32(cx){goto dh
}
fM=fL
di:cC=fM
goto c9
df:fL=cB
goto dg
dh:fM=aK
goto di
bf:lJ= *_i32(a,uint32(W))
if lJ!=c{goto V
}
lK= *_i32(a,uint32(W)+4)
if lK!=aA{goto V
}
*_i32(a,uint32(W)+4)=bq
V:fX=W+12
goto bg
bi:lP= *_i32(a,uint32(cG)+112)
Y=lP+24
f2=f1<<5
dj:lQ=int32(*_u8(a,uint32(Y-16)))
if lQ==0{goto h
}
Z= *_i32(a,uint32(Y))
cH= *_i32(a,uint32(Z)+16)
if uint32(cH)<uint32(h){goto h
}
cI=Z+20
lR= *_i32(a,uint32(f)+20)
cJ=0
if h==cJ{cN=cJ
goto W
}
cK=cI
cL=lR+21
f3=h
dk:f4=int32(*_u8(a,uint32(cK)))
f5=int32(*_u8(a,uint32(cL)))
if f4==f5{goto dl
}
cN=f4-f5
W:if cN!=0{goto h
}
if h!=cH{goto dm
}
dn:lT= *_i32(a,uint32(g)+20)
aM=Fn13785(m,lT+21,b8,h+cI,cH-h)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
lV=int32(*_u8(a,uint32(Z)+4))
if lV&64!=0{goto X
}
lW= *_i32(a,uint32(Z))
f7=lW-1
*_i32(a,uint32(Z))=f7
if f7!=0{goto X
}
Fn11415(m,Z)
a=m.M
lX=m.ExcPending
if lX!=0{goto a
}
X:iQ= *_i64(a,uint32(aM)+8)
if iQ==0{goto do
}
iS=iQ
dp: *_i32(a,uint32(Y))=aM
*_i64(a,uint32(Y-8))=iS
h:f8=32
f9=f2-f8
if f9!=0{Y=Y+f8
f2=f9
goto dj
}
lZ= *_i32(a,uint32(b)+328)
ga=lZ
goto bj
dl:cM=1
f6=f3-cM
if f6!=0{cK=cK+cM
cL=cL+cM
f3=f6
goto dk
}
cN=cJ
goto W
dm:lS=int32(*_u8(a,uint32(h+cI)))
if lS!=47{goto h
}
goto dn
do:lY= *_i32(a,uint32(aM)+16)
iR=Fn13773(m,aM+20,lY)
a=m.M
*_i64(a,uint32(aM)+8)=iR
iS=iR
goto dp
bk:l6=int32(*_u8(a,uint32(d)+8))
if l6&8!=0{goto d
}
gb=0
*_i32(a,uint32(d)+20)=gb
l7= *_i32(a,uint32(d)+12)
gc=l7<<2
gd=gb-gc
if gd!=0{goto dq
}
dr:ge=0
*_i32(a,uint32(d)+32)=ge
l9=int32(*_u8(a,uint32(d)+10))
if l9==ge{goto d
}
gf= *(*int32)(unsafe.Add(a,_consts[46]))
if gf==0{goto d
}
cP= *(*int32)(unsafe.Add(a,_consts[47]))
cQ=12
gg=gf*cQ
gh=gg-cQ
ma=base.I32_div_u_s(gh,cQ)
gi=(ma+1)&3
if gi!=0{goto ds
}
gn=cP
dt:if uint32(gh)<36{goto d
}
p=gn
du:mc= *_i32(a,uint32(p))
if d==mc{goto dv
}
dw:md= *_i32(a,uint32(p+12))
if d==md{goto dx
}
dy:me= *_i32(a,uint32(p+24))
if d==me{goto dz
}
dA:mf= *_i32(a,uint32(p+36))
if d==mf{goto dB
}
dC:gp=p+48
if gp!=gg+cP{p=gp
goto du
}
goto d
dq:l8= *_i32(a,uint32(d)+16)
base.MemoryFill(m,l8+gc,int32(255),gd)
goto dr
ds:br=cP
gj=gi*12
dD:mb= *_i32(a,uint32(br))
if d==mb{goto dE
}
dF:gk=12
gl=br+gk
gm=gj-gk
if gm!=0{br=gl
gj=gm
goto dD
}
gn=gl
goto dt
dE: *_i32(a,uint32(br+4))=0
goto dF
dv: *_i32(a,uint32(p+4))=0
goto dw
dx: *_i32(a,uint32(p+16))=0
goto dy
dz: *_i32(a,uint32(p+28))=0
goto dA
dB: *_i32(a,uint32(p+40))=0
goto dC
bl:mh= *_i32(a,uint32(d)+16)
base.MemoryFill(m,mh+gq,int32(255),gr)
goto bm
bn:gs=0
bs=gs
gt=gs
dG:gu=bs+aN
mj= *_i32(a,uint32(d)+12)
mk= *_i32(a,uint32(gu+16))
gv=(mj|mk)<<2
ml= *_i32(a,uint32(d)+16)
mm= *_i32(a,uint32(gv+ml))
*_i32(a,uint32(gu+12))=mm
mn= *_i32(a,uint32(d)+16)
*_i32(a,uint32(mn+gv))=bs
gw=gt+1
mo= *_i32(a,uint32(d)+20)
if uint32(gw)<uint32(mo){bs=bs+32
gt=gw
goto dG
}
goto d
bq:by=cT
goto bD
bo:k=aO
q=cO
aP=aN
goto br
bs:gA=q+1
if uint32(k)<=uint32(gA){aZ=q
goto k
}
aa=aP+32
cU=gA
gB=k
ab=q
G=aP
dH:gC= *_i32(a,uint32(aa+8))
if gC!=0{goto dI
}
cV=gB
cW=ab
gF=G
dJ:gG=cU+1
if uint32(gG)<uint32(cV){aa=aa+32
cU=gG
gB=cV
ab=cW
G=gF
goto dH
}
aZ=cW
goto k
dI:oz= *_i64(a,uint32(aa))
*_i32(a,uint32(G)+8)=gC
*_i64(a,uint32(G))=oz
iT= *_i64(a,uint32(aa+16))
*_i64(a,uint32(G)+16)=iT
mx= *_i32(a,uint32(aa+24))
*_i32(a,uint32(G)+24)=mx
my= *_i32(a,uint32(d)+12)
gD=(my|base.I32_wrap_i64(iT))<<2
mz= *_i32(a,uint32(d)+16)
mA= *_i32(a,uint32(gD+mz))
*_i32(a,uint32(G)+12)=mA
mB= *_i32(a,uint32(d)+16)
*_i32(a,uint32(mB+gD))=ab<<5
gE= *_i32(a,uint32(d)+32)
if uint32(gE)<=uint32(ab){goto Y
}
if uint32(cU)<uint32(gE){goto Y
}
*_i32(a,uint32(d)+32)=ab
Y:mC= *_i32(a,uint32(d)+20)
cV=mC
cW=ab+1
gF=G+32
goto dJ
bt:mE= *_i32(a,uint32(aQ))
if d==mE{goto dK
}
gM=k
dL:gN=aQ+12
cZ=gM
goto bu
dK:cY= *_i32(a,uint32(aQ)+4)
if uint32(cY)<uint32(k){goto dM
}
gK=k
dN:if uint32(q)<uint32(cY){goto dO
}
gL=k
dP:gM=gL
goto dL
dM:gK=cY
goto dN
dO:gL=gK
goto dP
bw:c0= *_i32(a,uint32(ac+4))
if uint32(c0)<uint32(aR){goto dQ
}
gO=aR
dR:if uint32(q)<uint32(c0){goto dS
}
gP=aR
dT:aS=gP
goto bx
dQ:gO=c0
goto dR
dS:gP=gO
goto dT
by:c1= *_i32(a,uint32(ac+16))
if uint32(c1)<uint32(aS){goto dU
}
gQ=aS
dV:if uint32(q)<uint32(c1){goto dW
}
gR=aS
dX:c2=gR
goto bz
dU:gQ=c1
goto dV
dW:gR=gQ
goto dX
bB:oA= *_i64(a,uint32(ad)+32)
*_i32(a,uint32(H)+8)=gV
*_i64(a,uint32(H))=oA
iU= *_i64(a,uint32(ad)+48)
*_i64(a,uint32(H)+16)=iU
mH= *_i32(a,uint32(ad)+56)
*_i32(a,uint32(H)+24)=mH
mI= *_i32(a,uint32(d)+12)
gW=(mI|base.I32_wrap_i64(iU))<<2
mJ= *_i32(a,uint32(d)+16)
mK= *_i32(a,uint32(gW+mJ))
*_i32(a,uint32(H)+12)=mK
mL= *_i32(a,uint32(d)+16)
*_i32(a,uint32(mL+gW))=y<<5
gX= *_i32(a,uint32(d)+32)
if uint32(gX)<=uint32(y){goto Z
}
if uint32(aT)<uint32(gX){goto Z
}
*_i32(a,uint32(d)+32)=y
Z:if uint32(aT)<uint32(aU){goto dY
}
z= *(*int32)(unsafe.Add(a,_consts[47]))
bu=12
aV=z+bu
c4= *(*int32)(unsafe.Add(a,_consts[46]))
gY=c4*bu
gZ=z+gY
c5=gY-bu
mN=base.I32_div_u_s(c5,bu)
g0=mN&1
aW=aU
dZ:mO=int32(*_u8(a,uint32(d)+10))
if mO==0{goto aa
}
if c4==0{goto d0
}
if g0!=0{bv=z
goto p
}
mP= *_i32(a,uint32(z))
if mP!=d{bv=aV
goto p
}
mQ= *_i32(a,uint32(z)+4)
if mQ!=aW{bv=aV
goto p
}
*_i32(a,uint32(z)+4)=y
bv=aV
p:if uint32(c5)<12{goto aa
}
ae=bv
d1:mR= *_i32(a,uint32(ae))
if mR!=d{goto ab
}
g1=ae+4
mS= *_i32(a,uint32(g1))
if mS!=aW{goto ab
}
*_i32(a,uint32(g1))=y
ab:mT= *_i32(a,uint32(ae+12))
if mT!=d{goto ac
}
g2=ae+16
mU= *_i32(a,uint32(g2))
if mU!=aW{goto ac
}
*_i32(a,uint32(g2))=y
ac:g3=ae+24
if g3!=gZ{ae=g3
goto d1
}
aa:A= *_i32(a,uint32(d)+20)
if c4==0{goto d2
}
c6=aW+1
if g0!=0{c8=z
bw=A
goto ad
}
mV= *_i32(a,uint32(z))
if mV!=d{c8=aV
bw=A
goto ad
}
c7= *_i32(a,uint32(z)+4)
if uint32(c7)<uint32(A){goto d3
}
g4=A
d4:if uint32(c7)<uint32(c6){goto d5
}
g5=g4
d6:c8=aV
bw=g5
ad:if uint32(c5)<12{bx=A
ag=bw
goto q
}
aX=bw
af=c8
d7:mW= *_i32(a,uint32(af))
if d==mW{goto d8
}
aY=aX
d9:mX= *_i32(a,uint32(af+12))
if d==mX{goto ea
}
db=aY
eb:ha=af+24
if ha!=gZ{aX=db
af=ha
goto d7
}
bx=A
ag=db
q:if uint32(ag)<=uint32(aT){aW=ag
goto dZ
}
hc=bx
hd=ag
ec:he=H+32
dc=hc
hf=hd
dd=y+1
goto bC
dY:mM= *_i32(a,uint32(d)+20)
hc=mM
hd=aU
goto ec
d0:hb= *_i32(a,uint32(d)+20)
bx=hb
ag=hb
goto q
d2:bx=A
ag=A
goto q
d3:g4=c7
goto d4
d5:g5=A
goto d6
d8:c9= *_i32(a,uint32(af+4))
if uint32(c9)<uint32(aX){goto ed
}
g6=aX
ee:if uint32(c9)<uint32(c6){goto ef
}
g7=g6
eg:aY=g7
goto d9
ed:g6=c9
goto ee
ef:g7=aX
goto eg
ea:da= *_i32(a,uint32(af+16))
if uint32(da)<uint32(aY){goto eh
}
g8=aY
ei:if uint32(da)<uint32(c6){goto ej
}
g9=g8
ek:db=g9
goto eb
eh:g8=da
goto ei
ej:g9=aY
goto ek
bE:m0= *_i32(a,uint32(ah))
if m0!=d{goto ae
}
m1= *_i32(a,uint32(ah)+4)
if m1!=aO{goto ae
}
*_i32(a,uint32(ah)+4)=by
ae:hk=ah+12
goto bF
bH:m6= *_i32(a,uint32(df)+168)
aj=m6+24
hp=ho<<5
el:m7=int32(*_u8(a,uint32(aj-16)))
if m7==0{goto i
}
ak= *_i32(a,uint32(aj))
dg= *_i32(a,uint32(ak)+16)
if uint32(dg)<uint32(h){goto i
}
dh=ak+20
m8= *_i32(a,uint32(f)+20)
di=0
if h==di{dm=di
goto af
}
dj=dh
dk=m8+21
hq=h
em:hr=int32(*_u8(a,uint32(dj)))
hs=int32(*_u8(a,uint32(dk)))
if hr==hs{goto en
}
dm=hr-hs
af:if dm!=0{goto i
}
if h!=dg{goto eo
}
ep:na= *_i32(a,uint32(g)+20)
a0=Fn13785(m,na+21,b8,h+dh,dg-h)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
nc=int32(*_u8(a,uint32(ak)+4))
if nc&64!=0{goto ag
}
nd= *_i32(a,uint32(ak))
hu=nd-1
*_i32(a,uint32(ak))=hu
if hu!=0{goto ag
}
Fn11415(m,ak)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
ag:iV= *_i64(a,uint32(a0)+8)
if iV==0{goto eq
}
iX=iV
er: *_i32(a,uint32(aj))=a0
*_i64(a,uint32(aj-8))=iX
i:hv=32
hw=hp-hv
if hw!=0{aj=aj+hv
hp=hw
goto el
}
ng= *_i32(a,uint32(b)+328)
hx=ng
goto bI
en:dl=1
ht=hq-dl
if ht!=0{dj=dj+dl
dk=dk+dl
hq=ht
goto em
}
dm=di
goto af
eo:m9=int32(*_u8(a,uint32(h+dh)))
if m9!=47{goto i
}
goto ep
eq:nf= *_i32(a,uint32(a0)+16)
iW=Fn13773(m,a0+20,nf)
a=m.M
*_i64(a,uint32(a0)+8)=iW
iX=iW
goto er
bJ:ni=int32(*_u8(a,uint32(e)+8))
if ni&8!=0{goto e
}
hy=0
*_i32(a,uint32(e)+20)=hy
nj= *_i32(a,uint32(e)+12)
hz=nj<<2
hA=hy-hz
if hA!=0{goto es
}
et:hB=0
*_i32(a,uint32(e)+32)=hB
nl=int32(*_u8(a,uint32(e)+10))
if nl==hB{goto e
}
hC= *(*int32)(unsafe.Add(a,_consts[46]))
if hC==0{goto e
}
do= *(*int32)(unsafe.Add(a,_consts[47]))
dp=12
hD=hC*dp
hE=hD-dp
nm=base.I32_div_u_s(hE,dp)
hF=(nm+1)&3
if hF!=0{goto eu
}
hK=do
ev:if uint32(hE)<36{goto e
}
r=hK
ew:no= *_i32(a,uint32(r))
if e==no{goto ex
}
ey:np= *_i32(a,uint32(r+12))
if e==np{goto ez
}
eA:nq= *_i32(a,uint32(r+24))
if e==nq{goto eB
}
eC:nr= *_i32(a,uint32(r+36))
if e==nr{goto eD
}
eE:hL=r+48
if hL!=hD+do{r=hL
goto ew
}
goto e
es:nk= *_i32(a,uint32(e)+16)
base.MemoryFill(m,nk+hz,int32(255),hA)
goto et
eu:bz=do
hG=hF*12
eF:nn= *_i32(a,uint32(bz))
if e==nn{goto eG
}
eH:hH=12
hI=bz+hH
hJ=hG-hH
if hJ!=0{bz=hI
hG=hJ
goto eF
}
hK=hI
goto ev
eG: *_i32(a,uint32(bz+4))=0
goto eH
ex: *_i32(a,uint32(r+4))=0
goto ey
ez: *_i32(a,uint32(r+16))=0
goto eA
eB: *_i32(a,uint32(r+28))=0
goto eC
eD: *_i32(a,uint32(r+40))=0
goto eE
bK:nt= *_i32(a,uint32(e)+16)
base.MemoryFill(m,nt+hM,int32(255),hN)
goto bL
bM:hO=0
bA=hO
hP=hO
eI:hQ=bA+a1
nv= *_i32(a,uint32(e)+12)
nw= *_i32(a,uint32(hQ+16))
hR=(nv|nw)<<2
nx= *_i32(a,uint32(e)+16)
ny= *_i32(a,uint32(hR+nx))
*_i32(a,uint32(hQ+12))=ny
nz= *_i32(a,uint32(e)+16)
*_i32(a,uint32(nz+hR))=bA
hS=hP+1
nA= *_i32(a,uint32(e)+20)
if uint32(hS)<uint32(nA){bA=bA+32
hP=hS
goto eI
}
goto e
bP:bG=ds
goto b2
bN:l=a2
s=dn
a3=a1
goto bQ
bR:hW=s+1
if uint32(l)<=uint32(hW){bd=s
goto l
}
al=a3+32
dt=hW
hX=l
am=s
I=a3
eJ:hY= *_i32(a,uint32(al+8))
if hY!=0{goto eK
}
du=hX
dv=am
h1=I
eL:h2=dt+1
if uint32(h2)<uint32(du){al=al+32
dt=h2
hX=du
am=dv
I=h1
goto eJ
}
bd=dv
goto l
eK:oB= *_i64(a,uint32(al))
*_i32(a,uint32(I)+8)=hY
*_i64(a,uint32(I))=oB
iY= *_i64(a,uint32(al+16))
*_i64(a,uint32(I)+16)=iY
nJ= *_i32(a,uint32(al+24))
*_i32(a,uint32(I)+24)=nJ
nK= *_i32(a,uint32(e)+12)
hZ=(nK|base.I32_wrap_i64(iY))<<2
nL= *_i32(a,uint32(e)+16)
nM= *_i32(a,uint32(hZ+nL))
*_i32(a,uint32(I)+12)=nM
nN= *_i32(a,uint32(e)+16)
*_i32(a,uint32(nN+hZ))=am<<5
h0= *_i32(a,uint32(e)+32)
if uint32(h0)<=uint32(am){goto ah
}
if uint32(dt)<uint32(h0){goto ah
}
*_i32(a,uint32(e)+32)=am
ah:nO= *_i32(a,uint32(e)+20)
du=nO
dv=am+1
h1=I+32
goto eL
bS:nQ= *_i32(a,uint32(a4))
if e==nQ{goto eM
}
h8=l
eN:h9=a4+12
dy=h8
goto bT
eM:dx= *_i32(a,uint32(a4)+4)
if uint32(dx)<uint32(l){goto eO
}
h6=l
eP:if uint32(s)<uint32(dx){goto eQ
}
h7=l
eR:h8=h7
goto eN
eO:h6=dx
goto eP
eQ:h7=h6
goto eR
bV:dz= *_i32(a,uint32(an+4))
if uint32(dz)<uint32(a5){goto eS
}
ia=a5
eT:if uint32(s)<uint32(dz){goto eU
}
ib=a5
eV:a6=ib
goto bW
eS:ia=dz
goto eT
eU:ib=ia
goto eV
bX:dA= *_i32(a,uint32(an+16))
if uint32(dA)<uint32(a6){goto eW
}
ic=a6
eX:if uint32(s)<uint32(dA){goto eY
}
id=a6
eZ:dB=id
goto bY
eW:ic=dA
goto eX
eY:id=ic
goto eZ
b0:oC= *_i64(a,uint32(ao)+32)
*_i32(a,uint32(J)+8)=ii
*_i64(a,uint32(J))=oC
iZ= *_i64(a,uint32(ao)+48)
*_i64(a,uint32(J)+16)=iZ
nT= *_i32(a,uint32(ao)+56)
*_i32(a,uint32(J)+24)=nT
nU= *_i32(a,uint32(e)+12)
ij=(nU|base.I32_wrap_i64(iZ))<<2
nV= *_i32(a,uint32(e)+16)
nW= *_i32(a,uint32(ij+nV))
*_i32(a,uint32(J)+12)=nW
nX= *_i32(a,uint32(e)+16)
*_i32(a,uint32(nX+ij))=B<<5
ik= *_i32(a,uint32(e)+32)
if uint32(ik)<=uint32(B){goto ai
}
if uint32(a7)<uint32(ik){goto ai
}
*_i32(a,uint32(e)+32)=B
ai:if uint32(a7)<uint32(a8){goto e0
}
C= *(*int32)(unsafe.Add(a,_consts[47]))
bC=12
a9=C+bC
dD= *(*int32)(unsafe.Add(a,_consts[46]))
il=dD*bC
im=C+il
dE=il-bC
nZ=base.I32_div_u_s(dE,bC)
in=nZ&1
ba=a8
e1:n0=int32(*_u8(a,uint32(e)+10))
if n0==0{goto aj
}
if dD==0{goto e2
}
if in!=0{bD=C
goto r
}
n1= *_i32(a,uint32(C))
if n1!=e{bD=a9
goto r
}
n2= *_i32(a,uint32(C)+4)
if n2!=ba{bD=a9
goto r
}
*_i32(a,uint32(C)+4)=B
bD=a9
r:if uint32(dE)<12{goto aj
}
ap=bD
e3:n3= *_i32(a,uint32(ap))
if n3!=e{goto ak
}
io=ap+4
n4= *_i32(a,uint32(io))
if n4!=ba{goto ak
}
*_i32(a,uint32(io))=B
ak:n5= *_i32(a,uint32(ap+12))
if n5!=e{goto al
}
ip=ap+16
n6= *_i32(a,uint32(ip))
if n6!=ba{goto al
}
*_i32(a,uint32(ip))=B
al:iq=ap+24
if iq!=im{ap=iq
goto e3
}
aj:D= *_i32(a,uint32(e)+20)
if dD==0{goto e4
}
dF=ba+1
if in!=0{dH=C
bE=D
goto am
}
n7= *_i32(a,uint32(C))
if n7!=e{dH=a9
bE=D
goto am
}
dG= *_i32(a,uint32(C)+4)
if uint32(dG)<uint32(D){goto e5
}
ir=D
e6:if uint32(dG)<uint32(dF){goto e7
}
is=ir
e8:dH=a9
bE=is
am:if uint32(dE)<12{bF=D
ar=bE
goto s
}
bb=bE
aq=dH
e9:n8= *_i32(a,uint32(aq))
if e==n8{goto fa
}
bc=bb
fb:n9= *_i32(a,uint32(aq+12))
if e==n9{goto fc
}
dK=bc
fd:ix=aq+24
if ix!=im{bb=dK
aq=ix
goto e9
}
bF=D
ar=dK
s:if uint32(ar)<=uint32(a7){ba=ar
goto e1
}
iz=bF
iA=ar
fe:iB=J+32
dL=iz
iC=iA
dM=B+1
goto b1
e0:nY= *_i32(a,uint32(e)+20)
iz=nY
iA=a8
goto fe
e2:iy= *_i32(a,uint32(e)+20)
bF=iy
ar=iy
goto s
e4:bF=D
ar=D
goto s
e5:ir=dG
goto e6
e7:is=D
goto e8
fa:dI= *_i32(a,uint32(aq+4))
if uint32(dI)<uint32(bb){goto ff
}
it=bb
fg:if uint32(dI)<uint32(dF){goto fh
}
iu=it
fi:bc=iu
goto fb
ff:it=dI
goto fg
fh:iu=bb
goto fi
fc:dJ= *_i32(a,uint32(aq+16))
if uint32(dJ)<uint32(bc){goto fj
}
iv=bc
fk:if uint32(dJ)<uint32(dF){goto fl
}
iw=iv
fm:dK=iw
goto fd
fj:iv=dJ
goto fk
fl:iw=bc
goto fm
b3:oc= *_i32(a,uint32(as))
if oc!=e{goto an
}
od= *_i32(a,uint32(as)+4)
if od!=a2{goto an
}
*_i32(a,uint32(as)+4)=bG
an:iH=as+12
goto b4
}
func Fn9401(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bY,i,f,bZ,aR,c,b,an,T,aS,aT,ao,aU,aV,b0,b1 int32
var k,t,u,b2,ap,aW,b3,U,aX,b4,aY,b5,aZ,V,a0,b6 int32
var a1,a2,v,b7,w,x,b8,aq,a3,b9,W,a4,ca,a5,y,q int32
var cb,z,a6,cc,X,a7,cd,a8,a9,ce,l,cf,ba,ar,as,bb int32
var cg,bc,ch,bd,at,be,au,ci,A,cj,av,Y,ck,aw,Z,cl int32
var ax,aa,cm,ay,ab,cn,bf,az,aA,co,bg,bh,g,h,cp,aB int32
var bi,bj,bk,cq,cr,cs,ct,cu,bl,cv,cw,cx,cy,bm,bn,bo int32
var cz,cA,d,bp,aC,bq,aD,br,j,bs,aE,ac,cB,bt,n,r int32
var ad,B,C,cC,aF,bu,cD,ae,bv,cE,bw,aG,D,E,cF,aH int32
var bx,cG,af,by,cH,bz,F,cI,aI,bA,cJ,ag,bB,cK,bC,o int32
var cL,cM,bD,aJ,ah,cN,bE,p,cO,bF,G,bG,bH,bI,cP,cQ int32
var cR,H,bJ,s,cS,I,cT,aK,bK,cU,ai,bL,cV,bM,e,aL int32
var aM,J,K,cW,aN,bN,cX,aj,bO,cY,bP,cZ,L,ak,aO,N int32
var O,c0,aP,bQ,c1,al,bR,c2,bS,c3,P,Q,R,c4,aQ,bT int32
var c5,am,bU,c6,bV,c7,c8,S int32
var bW,bX int64
_=co
bY=m.G0
i=bY-16
m.G0=i
f=Fn11470(m,1,32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aR=0
*_u8(a,uint32(l2))=uint8(aR)
c=l0+l1
b=Fn37982(m,l0,58,l1)
a=m.M
if b==aR{goto m
}
if l0==b{goto m
}
if uint32(b)<=uint32(l0){goto x
}
an=l0
y:T=int32(*_u8(a,uint32(an)))
if uint32((T-45)&255)<2{goto i
}
if T&255==43{goto i
}
if uint32((T-48)&255)<10{goto i
}
if 26<=uint32((T|32-97)&255){goto z
}
i:aS=an+1
if b!=aS{an=aS
goto y
}
x:k=b+1
if c==k{goto A
}
b5=int32(*_u8(a,uint32(k)))
if b5!=47{goto B
}
y=b-l0
q=Fn11462(m,(y+28)&-8)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(q)+16)=y
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
z=q+20
if y!=0{goto C
}
D: *_i32(a,uint32(f))=q
a6=y+z
cc=0
*_u8(a,uint32(a6))=uint8(cc)
X=z
E:a7=int32(*_u8(a,uint32(X)))
if base.B2i32(a7==127)|base.B2i32(uint32(a7)<32)!=0{goto F
}
G:a8=X+1
if uint32(a8)<uint32(a6){X=a8
goto E
}
a9=b+2
if uint32(c)<=uint32(a9){e=k
goto b
}
ce=int32(*_u8(a,uint32(a9)))
if ce!=47{e=k
goto b
}
l=b+3
cf= *_i32(a,uint32(q)+16)
if cf!=4{d=l
goto c
}
ba=8947381
if z==ba{goto H
}
ar=z
as=ba
bb=4
I:cg=int32(*_u8(a,uint32(ar)))
bc=int32(*_u8(a,uint32(cg)+uint32(_consts[45])))
ch=int32(*_u8(a,uint32(as)))
bd=int32(*_u8(a,uint32(ch)+uint32(_consts[45])))
if bc==bd{goto J
}
au=bc-bd
n:if au!=0{d=l
goto c
}
if uint32(c)<=uint32(l){d=l
goto c
}
ci=int32(*_u8(a,uint32(l)))
if ci!=47{d=l
goto c
}
if uint32(b+5)<uint32(c){goto K
}
e=l
b:aL=Fn37982(m,e,35,c-e)
a=m.M
if aL!=0{goto L
}
L=c
M:ak=Fn37982(m,e,63,L-e)
a=m.M
if ak==0{goto N
}
aO=ak+1
if uint32(aO)<uint32(L){goto O
}
c3= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(f)+24)=c3
P=ak
o:if base.B2i32(e!=c)&base.B2i32(uint32(P)<=uint32(e))!=0{goto e
}
Q=P-e
R=Fn11462(m,(Q+28)&-8)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(R)+16)=Q
*_i64(a,uint32(R)+8)=0
*_i64(a,uint32(R))=94489280513
aQ=R+20
if Q!=0{goto P
}
Q: *_i32(a,uint32(f)+20)=R
bT=aQ+Q
c5=0
*_u8(a,uint32(bT))=uint8(c5)
if P==e{goto e
}
am=aQ
R:bU=int32(*_u8(a,uint32(am)))
if base.B2i32(bU==127)|base.B2i32(uint32(bU)<32)!=0{goto S
}
T:bV=am+1
if uint32(bV)<uint32(bT){am=bV
goto R
}
e:S=f
f:m.G0=i+16
return S
a:return 0
p:Fn9400(m,f)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
S=0
goto f
q:Fn9400(m,f)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
S=bG
goto f
c:bp=Fn37982(m,d,47,c-d)
a=m.M
if bp!=0{goto U
}
aC=c
V:bq=Fn37982(m,d,63,aC-d)
a=m.M
if bq!=0{goto W
}
aD=aC
X:br=Fn37982(m,d,35,aD-d)
a=m.M
if br!=0{goto Y
}
j=aD
Z:bs=j-d
aE=0
if bs==aE{n=aE
goto r
}
ac=bs
aa:cB=int32(*_u8(a,uint32(ac+(d-1))))
if 64!=cB{goto ab
}
n=d+ac-1
r:if n!=0{goto ac
}
o=d
ad:if uint32(c)<=uint32(o){goto j
}
cL=int32(*_u8(a,uint32(o)))
if cL!=91{goto j
}
cM=int32(*_u8(a,uint32(j-1)))
if cM!=93{goto j
}
H=j
g:bJ=0
s=H-o
if s<=bJ{goto ae
}
I=Fn11462(m,(s+28)&-8)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(I)+16)=s
*_i64(a,uint32(I)+8)=0
*_i64(a,uint32(I))=94489280513
aK=I+20
if s!=0{goto af
}
ag: *_i32(a,uint32(f)+12)=I
bK=aK+s
cU=0
*_u8(a,uint32(bK))=uint8(cU)
ai=aK
ah:bL=int32(*_u8(a,uint32(ai)))
if base.B2i32(bL==127)|base.B2i32(uint32(bL)<32)!=0{goto ai
}
aj:bM=ai+1
if uint32(bM)<uint32(bK){ai=bM
goto ah
}
if j==c{goto e
}
e=j
goto b
k:if uint32(l1)<2{goto ak
}
cz=int32(*_u8(a,uint32(l0)))
if cz!=47{goto al
}
cA=int32(*_u8(a,uint32(l0)+1))
if cA!=47{goto am
}
d=l0+2
goto c
s:if bo!=1{goto k
}
if bn==c{goto p
}
goto k
K:cy=int32(*_u8(a,uint32(b)+5))
if cy==58{goto an
}
bm=l
ao:e=bm
goto b
ap:if uint32(l1)<2{goto aq
}
cw=int32(*_u8(a,uint32(l0)))
if cw!=47{goto ar
}
cx=int32(*_u8(a,uint32(l0)+1))
if cx!=47{goto as
}
d=l0+2
goto c
h:A=b+1
if uint32(c)<=uint32(A){goto at
}
cj=int32(*_u8(a,uint32(A)))
if 9<uint32((cj-48)&255){g=1
h=A
goto d
}
av=2
Y=b+av
if uint32(c)<=uint32(Y){g=av
h=Y
goto d
}
ck=int32(*_u8(a,uint32(Y)))
if 9<uint32((ck-48)&255){g=av
h=Y
goto d
}
aw=3
Z=b+aw
if uint32(c)<=uint32(Z){g=aw
h=Z
goto d
}
cl=int32(*_u8(a,uint32(Z)))
if 9<uint32((cl-48)&255){g=aw
h=Z
goto d
}
ax=4
aa=b+ax
if uint32(c)<=uint32(aa){g=ax
h=aa
goto d
}
cm=int32(*_u8(a,uint32(aa)))
if 9<uint32((cm-48)&255){g=ax
h=aa
goto d
}
ay=5
ab=b+ay
if uint32(c)<=uint32(ab){g=ay
h=ab
goto d
}
cn=int32(*_u8(a,uint32(ab)))
if 9<uint32((cn-48)&255){g=ay
h=ab
goto d
}
bf=6
az=b+bf
if uint32(c)<=uint32(az){g=bf
h=az
goto d
}
aA=int32(*_u8(a,uint32(b)+6))
co=base.B2i32(uint32((aA-48)&255)<10)
if uint32((aA-48)&255)<10{goto au
}
bg=az
av:if uint32((aA-48)&255)<10{goto aw
}
bh=6
ax:g=bh
h=bg
d:if 4<uint32(g-2){goto ay
}
if h!=c{goto az
}
aA:aB=g-1
if aB!=0{goto aB
}
aC:bi=0
bj=10
bk=i+bj
*_u8(a,uint32(bk+aB))=uint8(bi)
bW=Fn37979(m,bk,i+4,bj)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if 65535<uint64(bW){goto t
}
cr= *_i32(a,uint32(i)+4)
if cr==i+10{goto t
}
*_u16(a,uint32(f)+16)=uint16(bW)
cs=1
*_u8(a,uint32(l2))=uint8(cs)
if uint32(l1)<2{d=l0
goto c
}
ct=int32(*_u8(a,uint32(l0)))
if ct!=47{d=l0
goto c
}
cu=int32(*_u8(a,uint32(l0)+1))
if cu==47{goto aD
}
bl=0
aE:d=l0+bl
goto c
m:if b==0{goto ap
}
goto h
z:if uint32(b+1)<uint32(c){goto aF
}
aG:if uint32(l1)<2{goto aH
}
b0=int32(*_u8(a,uint32(l0)))
if b0!=47{goto aI
}
b1=int32(*_u8(a,uint32(l0)+1))
if b1!=47{goto aJ
}
d=l0+2
goto c
aF:aT=Fn37982(m,l0,63,l1)
a=m.M
if aT!=0{goto aK
}
ao=c
aL:aU=Fn37982(m,l0,35,ao-l0)
a=m.M
if aU!=0{goto aM
}
aV=ao
aN:if uint32(b)<uint32(aV){goto h
}
goto aG
aK:ao=aT
goto aL
aM:aV=aU
goto aN
aH:e=l0
goto b
aI:e=l0
goto b
aJ:e=l0
goto b
A:t=b-l0
u=Fn11462(m,(t+28)&-8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
ap=u+20
if t!=0{goto aO
}
aP: *_i32(a,uint32(f))=u
aW=ap+t
b3=0
*_u8(a,uint32(aW))=uint8(b3)
U=ap
aQ:aX=int32(*_u8(a,uint32(U)))
if base.B2i32(aX==127)|base.B2i32(uint32(aX)<32)!=0{goto aR
}
aS:aY=U+1
if uint32(aY)<uint32(aW){U=aY
goto aQ
}
goto e
aO:base.MemoryCopy(m,ap,l0,t)
goto aP
aR:b4=95
*_u8(a,uint32(U))=uint8(b4)
goto aS
B:if uint32(c)<=uint32(k){v=k
goto u
}
aZ=l0+l1
V=k
a0=aZ+(b^ -1)
aT:b6=int32(*_u8(a,uint32(V)))
if 9<uint32((b6-48)&255){v=V
goto u
}
a1=1
a2=a0-a1
if a2!=0{V=V+a1
a0=a2
goto aT
}
v=aZ
u:if v!=c{goto aU
}
if c-b<7{goto h
}
v:w=b-l0
x=Fn11462(m,(w+28)&-8)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(x)+16)=w
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
aq=x+20
if w!=0{goto aV
}
aW: *_i32(a,uint32(f))=x
a3=w+aq
b9=0
*_u8(a,uint32(a3))=uint8(b9)
W=aq
aX:a4=int32(*_u8(a,uint32(W)))
if base.B2i32(a4==127)|base.B2i32(uint32(a4)<32)!=0{goto aY
}
aZ:a5=W+1
if uint32(a5)<uint32(a3){W=a5
goto aX
}
e=k
goto b
aU:if 6<v-b{goto v
}
b7=int32(*_u8(a,uint32(v)))
if b7!=47{goto v
}
goto h
aV:base.MemoryCopy(m,aq,l0,w)
goto aW
aY:ca=95
*_u8(a,uint32(W))=uint8(ca)
goto aZ
C:base.MemoryCopy(m,z,l0,y)
goto D
F:cd=95
*_u8(a,uint32(X))=uint8(cd)
goto G
H:au=0
goto n
a0:au=0
goto n
J:at=1
be=bb-at
if be!=0{ar=ar+at
as=as+at
bb=be
goto I
}
goto a0
at:bn=A
bo=1
goto s
au:bg=b+7
goto av
aw:bh=7
goto ax
ay:bn=h
bo=g
goto s
az:cp=int32(*_u8(a,uint32(h)))
if cp!=47{goto k
}
goto aA
aB:base.MemoryCopy(m,i+10,A,aB)
goto aC
t:Fn9400(m,f)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
S=bi
goto f
aD:bl=2
goto aE
aq:e=l0
goto b
ar:e=l0
goto b
as:e=l0
goto b
an:bm=b+4
goto ao
ak:e=l0
goto b
al:e=l0
goto b
am:e=l0
goto b
U:aC=bp
goto V
W:aD=bq
goto X
Y:j=br
goto Z
ab:bt=ac-1
if bt!=0{ac=bt
goto aa
}
n=aE
goto r
ac:r=n-d
ad=Fn37982(m,d,58,r)
a=m.M
if ad!=0{goto a1
}
F=Fn11462(m,(r+28)&-8)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
*_i32(a,uint32(F)+16)=r
*_i64(a,uint32(F)+8)=0
*_i64(a,uint32(F))=94489280513
aI=F+20
if r!=0{goto a2
}
a3: *_i32(a,uint32(f)+4)=F
bA=aI+r
cJ=0
*_u8(a,uint32(bA))=uint8(cJ)
if d==n{goto l
}
ag=aI
a4:bB=int32(*_u8(a,uint32(ag)))
if base.B2i32(bB==127)|base.B2i32(uint32(bB)<32)!=0{goto a5
}
a6:bC=ag+1
if uint32(bC)<uint32(bA){ag=bC
goto a4
}
l:o=n+1
goto ad
a1:B=ad-d
C=Fn11462(m,(B+28)&-8)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(C)+16)=B
*_i64(a,uint32(C)+8)=0
*_i64(a,uint32(C))=94489280513
aF=C+20
if B!=0{goto a7
}
a8: *_i32(a,uint32(f)+4)=C
bu=aF+B
cD=0
*_u8(a,uint32(bu))=uint8(cD)
if d!=ad{goto a9
}
ba:aG=ad+1
D=n-aG
E=Fn11462(m,(D+28)&-8)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(E)+16)=D
*_i64(a,uint32(E)+8)=0
*_i64(a,uint32(E))=94489280513
aH=E+20
if D!=0{goto bb
}
bc: *_i32(a,uint32(f)+8)=E
bx=D+aH
cG=0
*_u8(a,uint32(bx))=uint8(cG)
if n==aG{goto l
}
af=aH
bd:by=int32(*_u8(a,uint32(af)))
if base.B2i32(by==127)|base.B2i32(uint32(by)<32)!=0{goto be
}
bf:bz=af+1
if uint32(bz)<uint32(bx){af=bz
goto bd
}
goto l
a7:base.MemoryCopy(m,aF,d,B)
goto a8
a9:ae=aF
bg:bv=int32(*_u8(a,uint32(ae)))
if base.B2i32(bv==127)|base.B2i32(uint32(bv)<32)!=0{goto bh
}
bi:bw=ae+1
if uint32(bw)<uint32(bu){ae=bw
goto bg
}
goto ba
bh:cE=95
*_u8(a,uint32(ae))=uint8(cE)
goto bi
bb:base.MemoryCopy(m,aH,aG,D)
goto bc
be:cH=95
*_u8(a,uint32(af))=uint8(cH)
goto bf
a2:base.MemoryCopy(m,aI,d,r)
goto a3
a5:cK=95
*_u8(a,uint32(ag))=uint8(cK)
goto a6
j:bD=j-o
aJ=0
if bD==aJ{p=aJ
goto w
}
ah=bD
bj:cN=int32(*_u8(a,uint32(ah+(o-1))))
if 58!=cN{goto bk
}
p=o+ah-1
w:if p==0{goto bl
}
cO=int32(*_u16(a,uint32(f)+16))
if cO!=0{H=p
goto g
}
bF=p+1
G=j-bF
if 6<=G{goto p
}
if G<=0{H=p
goto g
}
if G!=0{goto bm
}
bn:bG=0
bH=10
bI=i+bH
*_u8(a,uint32(bI+G))=uint8(bG)
bX=Fn37979(m,bI,i,bH)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if 65535<uint64(bX){goto q
}
cQ= *_i32(a,uint32(i))
if cQ==i+10{goto q
}
*_u16(a,uint32(f)+16)=uint16(bX)
cR=1
*_u8(a,uint32(l2))=uint8(cR)
H=p
goto g
bk:bE=ah-1
if bE!=0{ah=bE
goto bj
}
p=aJ
goto w
bl:H=j
goto g
bm:base.MemoryCopy(m,i+10,bF,G)
goto bn
ae:Fn9400(m,f)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
S=bJ
goto f
af:base.MemoryCopy(m,aK,o,s)
goto ag
ai:cV=95
*_u8(a,uint32(ai))=uint8(cV)
goto aj
L:aM=aL+1
if uint32(aM)<uint32(c){goto bo
}
cZ= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(f)+28)=cZ
bp:L=aL
goto M
bo:J=c-aM
K=Fn11462(m,(J+28)&-8)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(K)+16)=J
*_i64(a,uint32(K)+8)=0
*_i64(a,uint32(K))=94489280513
aN=K+20
if J!=0{goto bq
}
br: *_i32(a,uint32(f)+28)=K
bN=J+aN
cX=0
*_u8(a,uint32(bN))=uint8(cX)
aj=aN
bs:bO=int32(*_u8(a,uint32(aj)))
if base.B2i32(bO==127)|base.B2i32(uint32(bO)<32)!=0{goto bt
}
bu:bP=aj+1
if uint32(bP)<uint32(bN){aj=bP
goto bs
}
goto bp
bq:base.MemoryCopy(m,aN,aM,J)
goto br
bt:cY=95
*_u8(a,uint32(aj))=uint8(cY)
goto bu
N:P=L
goto o
O:N=L-aO
O=Fn11462(m,(N+28)&-8)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(O)+16)=N
*_i64(a,uint32(O)+8)=0
*_i64(a,uint32(O))=94489280513
aP=O+20
if N!=0{goto bv
}
bw: *_i32(a,uint32(f)+24)=O
bQ=N+aP
c1=0
*_u8(a,uint32(bQ))=uint8(c1)
al=aP
bx:bR=int32(*_u8(a,uint32(al)))
if base.B2i32(bR==127)|base.B2i32(uint32(bR)<32)!=0{goto by
}
bz:bS=al+1
if uint32(bS)<uint32(bQ){al=bS
goto bx
}
P=ak
goto o
bv:base.MemoryCopy(m,aP,aO,N)
goto bw
by:c2=95
*_u8(a,uint32(al))=uint8(c2)
goto bz
P:base.MemoryCopy(m,aQ,e,Q)
goto Q
S:c6=95
*_u8(a,uint32(am))=uint8(c6)
goto T
}
func Fn9811(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var eI,ab,ac,cd,aQ,eJ,aR,ce,aS,aT,eK,cf,eL,cg,B,aU int32
var f,eM,aV,ch,eN,c,ci,cj,eO,p,eP,ck,eQ,cl,aW,cm int32
var aX,C,D,aY,eR,eS,cn,co,cp,ad,ae,eT,eU,eV,cq,aZ int32
var cr,a0,E,F,a1,eW,eX,cs,ct,cu,af,ag,eY,eZ,e0,cv int32
var a2,cw,a3,G,H,a4,e1,e2,cx,cy,cz,ah,ai,e3,e4,e5 int32
var cA,a5,cB,a6,I,J,a7,e6,e7,cC,cD,cE,aj,ak,e8,e9 int32
var fa,cF,a8,cG,a9,K,L,ba,fb,fc,cH,cI,cJ,al,am,fd int32
var fe,ff,cK,bb,cL,bc,N,O,bd,fg,fh,cM,cN,cO,an,ao int32
var fi,fj,fk,cP,be,cQ,bf,P,Q,bg,fl,fm,cR,cS,cT,ap int32
var aq,fn,fo,fp,cU,bh,cV,bi,R,S,bj,fq,fr,cW,cX,cY int32
var ar,as,fs,ft,fu,cZ,bk,c0,bl,T,U,bm,fv,fw,c1,c2 int32
var c3,at,au,fx,fy,fz,c4,bn,c5,bo,V,W,bp,fA,fB,c6 int32
var c7,c8,av,aw,fC,fD,fE,e,c9,X,g,fF,da,fG,Y,h int32
var fH,db,fI,dc,fJ,fK,dd,fL,de,fM,df,fN,dg,fO,dh,fP int32
var bq,fQ,br,di,fR,fS,dj,fT,dk,fU,k,fV,ax,fW,i,bs int32
var dl,fX,dm,dn,fY,bt,fZ,f0,d,q,bu,bv,f1,f2,do,ay int32
var f3,dp,dq,bw,bx,f4,f5,f6,f7,f8,dr,f9,ds,ga,gb,gc int32
var az,by,dt,r,du,dv,bz,gd,dw,ge,bA,s,gf,dx,dy,t int32
var dz,dA,bB,gg,dB,dC,dD,u,dE,dF,bC,gh,dG,dH,gi,dI int32
var bD,dJ,gj,gk,dK,bE,gl,gm,dL,gn,aA,gp,bF,dM,v,dN int32
var dO,bG,gq,dP,gr,gs,dQ,bH,w,dR,dS,bI,gt,dT,gu,l int32
var gv,dU,dV,x,dW,dX,bJ,gw,dY,aB,dZ,gx,gy,gz,gA,d0 int32
var gB,d1,gC,gD,bK,gE,bL,gF,aC,aD,d2,bM,gG,bN,d3,bO int32
var bP,gH,d4,gI,d5,Z,aE,gJ,bQ,gK,bR,bS,d6,b,gL,gM int32
var gN,d7,bT,gO,d8,bU,d9,aF,aG,ea,gP,gQ,eb,bV,ec,bW int32
var bX,ed,bY,gR,ee,bZ,ef,aH,aI,eg,gS,gT,eh,b0,ei,b1 int32
var b2,gU,gV,gW,ej,gX,ek,gY,gZ,g0,g1,g2,b3,g3,el,y int32
var em,en,b4,g4,eo,ep,g5,g6,g7,eq,g8,b5,aJ,b6,aK,j int32
var g9,b7,ha,hb,b8,hc,er,hd,es,he,hf,hg,hh,hi,hj,hk int32
var hl,hm,hn,ho,hp,z,hq,hr,hs,ht,hu,n,hv,et,eu,o int32
var ev,ew,b9,hw,ex,ey,aa,ez,hx,hy,hz,eA,hA,eB,hB,ca int32
var hC,hD,hE,hF,aL,aM,aN,eC,hG,hH int32
var hI,hJ,hK,cb,eD,hL,hM,hN,hO,eE,hP,eF,hQ,hR,cc,hS int64
var A,aO,eG,eH,hT,aP int64
_,_,_,_,_,_,_,_,_=fJ,gz,g1,g6,hc,hn,hy,hO,hQ
eI= *(*int32)(unsafe.Add(a,_consts[49]))
if eI!=0{goto U
}
V:return 0
W:Fn13860(m)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
U:ab=9283098
ac=0
Fn37763(m)
a=m.M
cd=Fn37989(m,ab,61)
a=m.M
if ab==cd{goto X
}
aQ=cd-ab
eJ=int32(*_u8(a,uint32(aQ)+uint32(_consts[50])))
if eJ!=0{B=ac
goto d
}
aR= *(*int32)(unsafe.Add(a,_consts[51]))
if aR==0{B=ac
goto d
}
ce= *_i32(a,uint32(aR))
if ce==0{B=ac
goto d
}
aS=ce
aT=aR+4
Y:eK=Fn38000(m,ab,aS,aQ)
a=m.M
if eK==0{goto Z
}
aa:cg= *_i32(a,uint32(aT))
if cg!=0{aS=cg
aT=aT+4
goto Y
}
B=ac
d:aU=B
ab:if aU!=0{goto ac
}
ad:fU=m.G0
k=fU-4112
m.G0=k
fV=0
ax=Fn38022(m,20)
a=m.M
*_u8(a,uint32(ax)+16)=uint8(fV)
*_i64(a,uint32(ax)+8)=4294967296
*_i64(a,uint32(ax))=0
*(*int32)(unsafe.Add(a,_consts[52]))=ax
fW=m.G0
i=fW-32
m.G0=i
bs=0
*(*int32)(unsafe.Add(a,_consts[53]))=bs
*(*uint8)(unsafe.Add(a,_consts[54]))=uint8(bs)
*(*int32)(unsafe.Add(a,_consts[55]))=bs
dl= *(*int32)(unsafe.Add(a,_consts[56]))
fX=int32(*_u8(a,uint32(dl)))
if fX!=0{goto ae
}
af:bt= *(*int32)(unsafe.Add(a,_consts[56]))
fZ=int32(*_u8(a,uint32(bt)))
if fZ==0{goto f
}
f0= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(i)+24)=f0
hI= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(i)+16)=hI
hJ= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(i)+8)=hJ
d=i+8
q=Fn37997(m,bt)
a=m.M
bu= *_i32(a,uint32(d)+4)
if bu==0{goto g
}
bv= *_i32(a,uint32(d))
if bv==0{goto g
}
if uint32(bu-1)<uint32(q+bv){goto g
}
f1= *_i32(a,uint32(d)+8)
bw=f1
bx=bv
A:if q!=0{goto ag
}
ah:f4= *_i32(a,uint32(d)+8)
f5= *_i32(a,uint32(d))
f6=0
*_u8(a,uint32(f4+f5+q))=uint8(f6)
f7= *_i32(a,uint32(d))
*_i32(a,uint32(d))=f7+q
f8= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i))=f8
dr=1
Fn9927(m,dr,dr,9250337,9478205,i)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ds= *_i32(a,uint32(i+8)+8)
if ds!=0{goto ai
}
f:m.G0=i+32
az=Fn38022(m,16)
a=m.M
*_i32(a,uint32(az)+8)=7669
*_i32(a,uint32(az)+12)=0
*_i64(a,uint32(az))=0
by=0
*(*uint16)(unsafe.Add(a,_consts[60]))=uint16(by)
*(*int32)(unsafe.Add(a,_consts[61]))=az
dt=256
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+16)=by
*_i32(a,uint32(r)+8)=by
*_i32(a,uint32(r)+4)=7677
*_i32(a,uint32(r)+12)=dt
du=Fn38022(m,1024)
a=m.M
*_i32(a,uint32(r))=du
dv=dt
bz=du
aj:gd=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(bz))=gd
dw=dv-1
if dw!=0{dv=dw
bz=bz+4
goto aj
}
*(*int32)(unsafe.Add(a,_consts[62]))=0
*(*int32)(unsafe.Add(a,_consts[63]))=r
ge=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if ge!=1{goto h
}
bA=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(8)))
s=Fn38022(m,bA)
a=m.M
if s==0{goto i
}
gf=int32(*_u8(a,uint32(s-4)))
if gf&3==0{goto i
}
if bA==0{goto i
}
base.MemoryFill(m,s,int32(0),bA)
i:dx=128
dy=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+16)=dy
*_i32(a,uint32(t)+8)=dy
*_i32(a,uint32(t)+4)=7683
*_i32(a,uint32(t)+12)=dx
dz=Fn38022(m,512)
a=m.M
*_i32(a,uint32(t))=dz
dA=dx
bB=dz
ak:gg=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(bB))=gg
dB=dA-1
if dB!=0{dA=dB
bB=bB+4
goto ak
}
*_i32(a,uint32(s))=t
dC=128
dD=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+16)=dD
*_i32(a,uint32(u)+8)=dD
*_i32(a,uint32(u)+4)=7683
*_i32(a,uint32(u)+12)=dC
dE=Fn38022(m,512)
a=m.M
*_i32(a,uint32(u))=dE
dF=dC
bC=dE
al:gh=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(bC))=gh
dG=dF-1
if dG!=0{dF=dG
bC=bC+4
goto al
}
*_i32(a,uint32(s)+4)=u
*(*int32)(unsafe.Add(a,_consts[62]))=s
dH= *(*int32)(unsafe.Add(a,_consts[65]))
if dH!=0{goto am
}
dI=k+16
bD= *(*int32)(unsafe.Add(a,_consts[66]))
if dI==0{goto an
}
gj=Fn37997(m,bD)
a=m.M
if 4096<uint32(gj+1){goto ao
}
gk=Fn37991(m,dI,bD)
a=m.M
dK=gk
ap:bE=dK
B:if bE==0{goto h
}
*_i32(a,uint32(k))=k+16
Fn9927(m,8,10,9315863,9520157,k)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
Fn9999(m,k+16)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
h:m.G0=k+4112
dL= *(*int32)(unsafe.Add(a,_consts[49]))
if dL&2!=0{goto aq
}
bK=dL
ar:if bK&4!=0{goto as
}
b5=bK
at:if b5&1!=0{goto au
}
b7=b5
av:if b7&8!=0{goto aw
}
b8=b7
ax:if b8&16!=0{goto ay
}
es=b8
az:if es&32!=0{goto aA
}
aB:Fn11839(m,9178821,4)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
Fn11839(m,9195895,4)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
Fn11839(m,9182097,5)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
Fn11839(m,9304530,7)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
Fn11839(m,9183299,8)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
Fn11839(m,9220544,6)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
Fn11839(m,9230287,7)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
Fn11839(m,9247156,8)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
hn=28088664
ho= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=ho|1
hp=m.G0
z=hp-32
m.G0=z
hq=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if hq&5==0{goto C
}
hr= *(*int32)(unsafe.Add(a,_consts[68]))
hs=Fn13251(m,hr,9245919,15)
a=m.M
if hs!=0{goto C
}
*(*int32)(unsafe.Add(a,_consts[69]))=7666
ht= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[71]))=ht
C:hu= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(z)+16)=hu
n=Fn13852(m,0,8390370,z+16)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
et=64
eu=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+16)=eu
*_i32(a,uint32(o)+8)=eu
*_i32(a,uint32(o)+4)=7667
*_i32(a,uint32(o)+12)=et
ev=Fn38022(m,256)
a=m.M
*_i32(a,uint32(o))=ev
ew=et
b9=ev
aC:hw=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(b9))=hw
ex=ew-1
if ex!=0{ew=ex
b9=b9+4
goto aC
}
*(*int32)(unsafe.Add(a,_consts[73]))=o
ey=20
aa=Fn38022(m,ey)
a=m.M
*_i32(a,uint32(aa)+16)=7664
*_i64(a,uint32(aa))=0
*_i64(a,uint32(aa)+8)=160
ez=Fn38022(m,4)
a=m.M
*_i32(a,uint32(ez))=aa
hx= *_i32(a,uint32(n)+16)
hy=Fn9887(m,o,n+ey,hx,ez)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[74]))=aa
eA= *_i32(a,uint32(n)+4)
if eA&64!=0{goto j
}
hA= *_i32(a,uint32(n))
eB=hA-1
*_i32(a,uint32(n))=eB
if eB!=0{goto j
}
if eA&128!=0{goto aD
}
Fn11415(m,n)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
j: *(*int64)(unsafe.Add(a,_consts[75]))=0
*(*int32)(unsafe.Add(a,_consts[76]))= -1
ca=0
*(*int32)(unsafe.Add(a,_consts[77]))=ca
*(*uint8)(unsafe.Add(a,_consts[78]))=uint8(ca)
hC= *(*int32)(unsafe.Add(a,_consts[49]))
*(*uint8)(unsafe.Add(a,_consts[79]))=uint8(base.B2i32(hC&6!=ca))
hT=Fn9959(m)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[80]))=hT
aP=0
*(*int64)(unsafe.Add(a,_consts[81]))=aP
hE=1
*(*uint16)(unsafe.Add(a,_consts[82]))=uint16(hE)
*(*int64)(unsafe.Add(a,_consts[83]))=aP
*(*int64)(unsafe.Add(a,_consts[84]))=aP
hF= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(hF)+304)=7668
aL=Fn38022(m,16)
a=m.M
*_i32(a,uint32(aL)+8)=7669
*_i32(a,uint32(aL)+12)=0
*_i64(a,uint32(aL))=aP
*(*int32)(unsafe.Add(a,_consts[86]))=aL
aM=Fn38022(m,16)
a=m.M
*_i32(a,uint32(aM)+8)=7669
*_i32(a,uint32(aM)+12)=0
*_i64(a,uint32(aM))=0
*(*int32)(unsafe.Add(a,_consts[87]))=aM
aN=Fn38022(m,16)
a=m.M
*_i32(a,uint32(aN)+8)=7669
*_i32(a,uint32(aN)+12)=0
*_i64(a,uint32(aN))=0
*(*int32)(unsafe.Add(a,_consts[88]))=aN
eC= *(*int32)(unsafe.Add(a,_consts[89]))
if eC!=0{goto aE
}
D:m.G0=z+32
goto V
X:aU=0
goto ab
aF:B=cf+1
goto d
Z:cf=aS+aQ
eL=int32(*_u8(a,uint32(cf)))
if eL==61{goto aF
}
goto aa
ac:f=Fn38022(m,8)
a=m.M
*_i64(a,uint32(f))=0
Fn9870(m,9718121,aU,f,-1)
a=m.M
eM= *_i32(a,uint32(f))
if 0<eM{goto aG
}
aH:bq=0
fQ= *_i32(a,uint32(f))
if bq<fQ{goto aI
}
aJ:dk= *_i32(a,uint32(f)+4)
if dk!=0{goto aK
}
aL:Fn38023(m,f)
a=m.M
goto ad
aG:aV=0
ch=0
aM:eN= *_i32(a,uint32(f)+4)
c= *_i32(a,uint32(eN+aV))
ci=61
cj=Fn37989(m,c,ci)
a=m.M
eO=int32(*_u8(a,uint32(cj)))
if eO==ci{goto aN
}
p=0
aO:if p==0{goto c
}
eP=int32(*_u8(a,uint32(p)))
if eP==0{goto c
}
ck=0
*_u8(a,uint32(p))=uint8(ck)
eQ=int32(*_u8(a,uint32(p)+1))
if eQ==ck{goto c
}
cl=8455038
aW=0
cm=int32(*_u8(a,uint32(c)))
if cm==aW{ad=cl
ae=aW
goto k
}
aX=c+1
C=cl
D=cm
aP:aY=int32(*_u8(a,uint32(C)))
if aY==0{goto aQ
}
if D==aY{goto E
}
eR=Fn37838(m,D)
a=m.M
eS=Fn37838(m,aY)
a=m.M
if eR==eS{goto E
}
ad=C
ae=D
k:eT=Fn37838(m,ae)
a=m.M
eU=int32(*_u8(a,uint32(ad)))
eV=Fn37838(m,eU)
a=m.M
if eT-eV==0{e=8455031
goto b
}
cq=8468164
aZ=0
cr=int32(*_u8(a,uint32(c)))
if cr==aZ{af=cq
ag=aZ
goto l
}
a0=c+1
E=cq
F=cr
aR:a1=int32(*_u8(a,uint32(E)))
if a1==0{goto aS
}
if F==a1{goto F
}
eW=Fn37838(m,F)
a=m.M
eX=Fn37838(m,a1)
a=m.M
if eW==eX{goto F
}
af=E
ag=F
l:eY=Fn37838(m,ag)
a=m.M
eZ=int32(*_u8(a,uint32(af)))
e0=Fn37838(m,eZ)
a=m.M
if eY-e0==0{e=8468157
goto b
}
cv=8455066
a2=0
cw=int32(*_u8(a,uint32(c)))
if cw==a2{ah=cv
ai=a2
goto m
}
a3=c+1
G=cv
H=cw
aT:a4=int32(*_u8(a,uint32(G)))
if a4==0{goto aU
}
if H==a4{goto G
}
e1=Fn37838(m,H)
a=m.M
e2=Fn37838(m,a4)
a=m.M
if e1==e2{goto G
}
ah=G
ai=H
m:e3=Fn37838(m,ai)
a=m.M
e4=int32(*_u8(a,uint32(ah)))
e5=Fn37838(m,e4)
a=m.M
if e3-e5==0{e=8455059
goto b
}
cA=9020931
a5=0
cB=int32(*_u8(a,uint32(c)))
if cB==a5{aj=cA
ak=a5
goto n
}
a6=c+1
I=cA
J=cB
aV:a7=int32(*_u8(a,uint32(I)))
if a7==0{goto aW
}
if J==a7{goto H
}
e6=Fn37838(m,J)
a=m.M
e7=Fn37838(m,a7)
a=m.M
if e6==e7{goto H
}
aj=I
ak=J
n:e8=Fn37838(m,ak)
a=m.M
e9=int32(*_u8(a,uint32(aj)))
fa=Fn37838(m,e9)
a=m.M
if e8-fa==0{e=9020924
goto b
}
cF=8412599
a8=0
cG=int32(*_u8(a,uint32(c)))
if cG==a8{al=cF
am=a8
goto o
}
a9=c+1
K=cF
L=cG
aX:ba=int32(*_u8(a,uint32(K)))
if ba==0{goto aY
}
if L==ba{goto I
}
fb=Fn37838(m,L)
a=m.M
fc=Fn37838(m,ba)
a=m.M
if fb==fc{goto I
}
al=K
am=L
o:fd=Fn37838(m,am)
a=m.M
fe=int32(*_u8(a,uint32(al)))
ff=Fn37838(m,fe)
a=m.M
if fd-ff==0{e=8412592
goto b
}
cK=8651645
bb=0
cL=int32(*_u8(a,uint32(c)))
if cL==bb{an=cK
ao=bb
goto p
}
bc=c+1
N=cK
O=cL
aZ:bd=int32(*_u8(a,uint32(N)))
if bd==0{goto a0
}
if O==bd{goto J
}
fg=Fn37838(m,O)
a=m.M
fh=Fn37838(m,bd)
a=m.M
if fg==fh{goto J
}
an=N
ao=O
p:fi=Fn37838(m,ao)
a=m.M
fj=int32(*_u8(a,uint32(an)))
fk=Fn37838(m,fj)
a=m.M
if fi-fk==0{e=8651638
goto b
}
cP=8935293
be=0
cQ=int32(*_u8(a,uint32(c)))
if cQ==be{ap=cP
aq=be
goto q
}
bf=c+1
P=cP
Q=cQ
a1:bg=int32(*_u8(a,uint32(P)))
if bg==0{goto a2
}
if Q==bg{goto K
}
fl=Fn37838(m,Q)
a=m.M
fm=Fn37838(m,bg)
a=m.M
if fl==fm{goto K
}
ap=P
aq=Q
q:fn=Fn37838(m,aq)
a=m.M
fo=int32(*_u8(a,uint32(ap)))
fp=Fn37838(m,fo)
a=m.M
if fn-fp==0{e=8935286
goto b
}
cU=8836899
bh=0
cV=int32(*_u8(a,uint32(c)))
if cV==bh{ar=cU
as=bh
goto r
}
bi=c+1
R=cU
S=cV
a3:bj=int32(*_u8(a,uint32(R)))
if bj==0{goto a4
}
if S==bj{goto L
}
fq=Fn37838(m,S)
a=m.M
fr=Fn37838(m,bj)
a=m.M
if fq==fr{goto L
}
ar=R
as=S
r:fs=Fn37838(m,as)
a=m.M
ft=int32(*_u8(a,uint32(ar)))
fu=Fn37838(m,ft)
a=m.M
if fs-fu==0{e=8836876
goto b
}
cZ=8798044
bk=0
c0=int32(*_u8(a,uint32(c)))
if c0==bk{at=cZ
au=bk
goto s
}
bl=c+1
T=cZ
U=c0
a5:bm=int32(*_u8(a,uint32(T)))
if bm==0{goto a6
}
if U==bm{goto M
}
fv=Fn37838(m,U)
a=m.M
fw=Fn37838(m,bm)
a=m.M
if fv==fw{goto M
}
at=T
au=U
s:fx=Fn37838(m,au)
a=m.M
fy=int32(*_u8(a,uint32(at)))
fz=Fn37838(m,fy)
a=m.M
if fx-fz==0{e=8798037
goto b
}
c4=8650717
bn=0
c5=int32(*_u8(a,uint32(c)))
if c5==bn{av=c4
aw=bn
goto t
}
bo=c+1
V=c4
W=c5
a7:bp=int32(*_u8(a,uint32(V)))
if bp==0{goto a8
}
if W==bp{goto N
}
fA=Fn37838(m,W)
a=m.M
fB=Fn37838(m,bp)
a=m.M
if fA==fB{goto N
}
av=V
aw=W
t:fC=Fn37838(m,aw)
a=m.M
fD=int32(*_u8(a,uint32(av)))
fE=Fn37838(m,fD)
a=m.M
if fC-fE!=0{goto c
}
e=8650710
b:c9=p+1
X=Fn37997(m,e)
a=m.M
g=Fn11462(m,(X+28)&-8)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
*_i32(a,uint32(g)+16)=X
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
da=g+20
if X!=0{goto a9
}
ba:fG=0
*_u8(a,uint32(X+da))=uint8(fG)
Y=Fn37997(m,c9)
a=m.M
h=Fn11462(m,(Y+28)&-8)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
*_i32(a,uint32(h)+16)=Y
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
db=h+20
if Y!=0{goto bb
}
bc:fI=0
*_u8(a,uint32(Y+db))=uint8(fI)
dc=4
fJ=Fn13409(m,g,h,dc,dc)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
dd= *_i32(a,uint32(h)+4)
if dd&64!=0{goto u
}
fL= *_i32(a,uint32(h))
de=fL-1
*_i32(a,uint32(h))=de
if de!=0{goto u
}
if dd&128!=0{goto bd
}
Fn11415(m,h)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
u:df= *_i32(a,uint32(g)+4)
if df&64!=0{goto c
}
fN= *_i32(a,uint32(g))
dg=fN-1
*_i32(a,uint32(g))=dg
if dg!=0{goto c
}
if df&128!=0{goto be
}
Fn11415(m,g)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
c:dh=ch+1
fP= *_i32(a,uint32(f))
if dh<fP{aV=aV+4
ch=dh
goto aM
}
goto aH
aN:p=cj
goto aO
bf:ad=co
ae=aW
goto k
aQ:ad=C
ae=D
goto k
E:cn=1
co=C+cn
cp=int32(*_u8(a,uint32(aX)))
if cp!=0{aX=aX+cn
C=co
D=cp
goto aP
}
goto bf
bg:af=ct
ag=aZ
goto l
aS:af=E
ag=F
goto l
F:cs=1
ct=E+cs
cu=int32(*_u8(a,uint32(a0)))
if cu!=0{a0=a0+cs
E=ct
F=cu
goto aR
}
goto bg
bh:ah=cy
ai=a2
goto m
aU:ah=G
ai=H
goto m
G:cx=1
cy=G+cx
cz=int32(*_u8(a,uint32(a3)))
if cz!=0{a3=a3+cx
G=cy
H=cz
goto aT
}
goto bh
bi:aj=cD
ak=a5
goto n
aW:aj=I
ak=J
goto n
H:cC=1
cD=I+cC
cE=int32(*_u8(a,uint32(a6)))
if cE!=0{a6=a6+cC
I=cD
J=cE
goto aV
}
goto bi
bj:al=cI
am=a8
goto o
aY:al=K
am=L
goto o
I:cH=1
cI=K+cH
cJ=int32(*_u8(a,uint32(a9)))
if cJ!=0{a9=a9+cH
K=cI
L=cJ
goto aX
}
goto bj
bk:an=cN
ao=bb
goto p
a0:an=N
ao=O
goto p
J:cM=1
cN=N+cM
cO=int32(*_u8(a,uint32(bc)))
if cO!=0{bc=bc+cM
N=cN
O=cO
goto aZ
}
goto bk
bl:ap=cS
aq=be
goto q
a2:ap=P
aq=Q
goto q
K:cR=1
cS=P+cR
cT=int32(*_u8(a,uint32(bf)))
if cT!=0{bf=bf+cR
P=cS
Q=cT
goto a1
}
goto bl
bm:ar=cX
as=bh
goto r
a4:ar=R
as=S
goto r
L:cW=1
cX=R+cW
cY=int32(*_u8(a,uint32(bi)))
if cY!=0{bi=bi+cW
R=cX
S=cY
goto a3
}
goto bm
bn:at=c2
au=bk
goto s
a6:at=T
au=U
goto s
M:c1=1
c2=T+c1
c3=int32(*_u8(a,uint32(bl)))
if c3!=0{bl=bl+c1
T=c2
U=c3
goto a5
}
goto bn
bo:av=c7
aw=bn
goto t
a8:av=V
aw=W
goto t
N:c6=1
c7=V+c6
c8=int32(*_u8(a,uint32(bo)))
if c8!=0{bo=bo+c6
V=c7
W=c8
goto a7
}
goto bo
a:return 0
a9:base.MemoryCopy(m,da,e,X)
goto ba
bb:base.MemoryCopy(m,db,c9,Y)
goto bc
bd:Fn38023(m,h)
a=m.M
goto u
be:Fn38023(m,g)
a=m.M
goto c
aI:br=bq
di=bq
bp:fR= *_i32(a,uint32(f)+4)
fS= *_i32(a,uint32(fR+br))
Fn38023(m,fS)
a=m.M
dj=di+1
fT= *_i32(a,uint32(f))
if dj<fT{br=br+4
di=dj
goto bp
}
goto aJ
aK:Fn38023(m,dk)
a=m.M
goto aL
bq:hK=Fn9959(m)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
gb=Fn9960(m,hK)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[53]))=gb
goto f
ae:dm=0
dn=Fn9863(m,dl,9154951,dm,dm)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[55]))=dn
if dn!=0{goto bq
}
goto af
g:f2= *_i32(a,uint32(d)+8)
do=q+1024
ay=Fn38025(m,f2,bu+do)
a=m.M
*_i32(a,uint32(d)+8)=ay
f3= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=f3+do
dp= *_i32(a,uint32(d))
if dp!=0{bw=ay
bx=dp
goto A
}
dq=0
*_u8(a,uint32(ay))=uint8(dq)
bw=ay
bx=dq
goto A
ag:base.MemoryCopy(m,bw+bx,bt,q)
goto ah
ai:Fn38023(m,ds)
a=m.M
goto f
am:Fn9999(m,dH)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
goto h
an:dJ=Fn37993(m,bD)
a=m.M
if dJ!=0{dK=dJ
goto ap
}
*(*int32)(unsafe.Add(a,_consts[26]))=48
bE=0
goto B
ao: *(*int32)(unsafe.Add(a,_consts[26]))=68
bE=0
goto B
aq:gn=m.G0
aA=gn-16
m.G0=aA
Fn9900(m)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
bF=0
*(*uint8)(unsafe.Add(a,_consts[90]))=uint8(bF)
dM=128
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+16)=bF
*_i32(a,uint32(v)+8)=bF
*_i32(a,uint32(v)+4)=7698
*_i32(a,uint32(v)+12)=dM
dN=Fn38022(m,512)
a=m.M
*_i32(a,uint32(v))=dN
dO=dM
bG=dN
br:gq=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(bG))=gq
dP=dO-1
if dP!=0{dO=dP
bG=bG+4
goto br
}
*(*int32)(unsafe.Add(a,_consts[91]))=v
cb=0
*(*int64)(unsafe.Add(a,_consts[92]))=cb
*(*int64)(unsafe.Add(a,_consts[93]))=cb
*(*int64)(unsafe.Add(a,_consts[94]))=cb
gr= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[96]))=gr
gs= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[98]))=gs
dQ=2048
bH=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+16)=bH
*_i32(a,uint32(w)+8)=bH
*_i32(a,uint32(w)+4)=bH
*_i32(a,uint32(w)+12)=dQ
dR=Fn38022(m,8192)
a=m.M
*_i32(a,uint32(w))=dR
dS=dQ
bI=dR
bs:gt=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(bI))=gt
dT=dS-1
if dT!=0{dS=dT
bI=bI+4
goto bs
}
*(*int32)(unsafe.Add(a,_consts[99]))=w
gu= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(aA))=gu
l=Fn13852(m,0,8390383,aA)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
dU=64
dV=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+16)=dV
*_i32(a,uint32(x)+8)=dV
*_i32(a,uint32(x)+4)=7699
*_i32(a,uint32(x)+12)=dU
dW=Fn38022(m,256)
a=m.M
*_i32(a,uint32(x))=dW
dX=dU
bJ=dW
bt:gw=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(bJ))=gw
dY=dX-1
if dY!=0{dX=dY
bJ=bJ+4
goto bt
}
*(*int32)(unsafe.Add(a,_consts[100]))=x
aB=Fn38022(m,16)
a=m.M
eD=0
*_i64(a,uint32(aB)+8)=eD
*_i64(a,uint32(aB))=eD
dZ=Fn38022(m,4)
a=m.M
*_i32(a,uint32(dZ))=aB
gx= *(*int32)(unsafe.Add(a,_consts[100]))
gy= *_i32(a,uint32(l)+16)
gz=Fn9887(m,gx,l+20,gy,dZ)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[101]))=aB
d0= *_i32(a,uint32(l)+4)
if d0&64!=0{goto v
}
gB= *_i32(a,uint32(l))
d1=gB-1
*_i32(a,uint32(l))=d1
if d1!=0{goto v
}
if d0&128!=0{goto bu
}
Fn11415(m,l)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
v: *(*int64)(unsafe.Add(a,_consts[102]))=0
m.G0=aA+16
gD= *(*int32)(unsafe.Add(a,_consts[49]))
bK=gD
goto ar
bu:Fn38023(m,l)
a=m.M
goto v
as: *(*int32)(unsafe.Add(a,_consts[103]))=0
Fn9900(m)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[104]))=0
bL= *(*int32)(unsafe.Add(a,_consts[105]))
if bL!=0{goto bv
}
bw:aC=9170728
aD=0
Fn37763(m)
a=m.M
d2=Fn37989(m,aC,61)
a=m.M
if aC==d2{goto bx
}
bM=d2-aC
gG=int32(*_u8(a,uint32(bM)+uint32(_consts[106])))
if gG!=0{Z=aD
goto e
}
bN= *(*int32)(unsafe.Add(a,_consts[51]))
if bN==0{Z=aD
goto e
}
d3= *_i32(a,uint32(bN))
if d3==0{Z=aD
goto e
}
bO=d3
bP=bN+4
by:gH=Fn38000(m,aC,bO,bM)
a=m.M
if gH==0{goto bz
}
bA:d5= *_i32(a,uint32(bP))
if d5!=0{bO=d5
bP=bP+4
goto by
}
Z=aD
e:aE=Z
bB:if aE==0{goto O
}
gJ=int32(*_u8(a,uint32(aE)))
if gJ==0{goto O
}
bQ=aE
bC:gK=Fn37997(m,bQ)
a=m.M
bR=gK+1
bS=Fn38022(m,bR)
a=m.M
if bS==0{goto P
}
if bR==0{goto P
}
base.MemoryCopy(m,bS,bQ,bR)
P: *(*int32)(unsafe.Add(a,_consts[104]))=bS
O:d6=0
*(*int32)(unsafe.Add(a,_consts[107]))=d6
*(*int32)(unsafe.Add(a,_consts[108]))=d6
b=Fn11439(m)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
*_i32(a,uint32(b)+16)=27
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
gM=0
*_u8(a,uint32(b)+47)=uint8(gM)
hL= *(*int64)(unsafe.Add(a,_consts[109]))
*_i64(a,uint32(b)+20)=hL
hM= *(*int64)(unsafe.Add(a,_consts[110]))
*_i64(a,uint32(b)+28)=hM
hN= *(*int64)(unsafe.Add(a,_consts[111]))
*_i64(a,uint32(b)+36)=hN
gN= *(*int32)(unsafe.Add(a,_consts[112]))
*_i32(a,uint32(b)+43)=gN
d7= *(*int32)(unsafe.Add(a,_consts[113]))
hO=Fn13772(m,b)
a=m.M
eE= *_i64(a,uint32(b)+8)
bT= *_i32(a,uint32(d7)+16)
gO= *_i32(a,uint32(d7)+12)
d8= *_i32(a,uint32(bT+(gO|base.I32_wrap_i64(eE))<<2))
if d8== -1{goto bD
}
bU=d8+bT
d9= *_i32(a,uint32(bU)+24)
if d9==b{bW=bU
goto Q
}
aF=bU
aG=d9
bE:hP= *_i64(a,uint32(aF)+16)
if hP!=eE{goto w
}
if aG==0{goto w
}
ea= *_i32(a,uint32(aG)+16)
gP= *_i32(a,uint32(b)+16)
if ea!=gP{goto w
}
gQ=Fn37983(m,aG+20,b+20,ea)
a=m.M
if gQ==0{bW=aF
goto Q
}
w:eb= *_i32(a,uint32(aF)+12)
if eb== -1{goto bF
}
bV=eb+bT
ec= *_i32(a,uint32(bV)+24)
if ec!=b{aF=bV
aG=ec
goto bE
}
bW=bV
Q:bX=bW
R:if bX==0{goto bG
}
gV=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
if gV!=0{goto x
}
bH:Fn9873(m,9844351,0)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[107]))=1
x:ej= *_i32(a,uint32(b)+4)
if ej&64!=0{goto y
}
gX= *_i32(a,uint32(b))
ek=gX-1
*_i32(a,uint32(b))=ek
if ek!=0{goto y
}
if ej&128!=0{goto bI
}
Fn11415(m,b)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
y:gZ=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if gZ==1{goto bJ
}
bK: *(*int64)(unsafe.Add(a,_consts[116]))=0
g2=0
*(*uint8)(unsafe.Add(a,_consts[115]))=uint8(g2)
b3=0
*(*uint8)(unsafe.Add(a,_consts[117]))=uint8(b3)
g3=1
*(*uint16)(unsafe.Add(a,_consts[118]))=uint16(g3)
el=2048
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+16)=b3
*_i32(a,uint32(y)+8)=b3
*_i32(a,uint32(y)+4)=7701
*_i32(a,uint32(y)+12)=el
em=Fn38022(m,8192)
a=m.M
*_i32(a,uint32(y))=em
en=el
b4=em
bL:g4=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(b4))=g4
eo=en-1
if eo!=0{en=eo
b4=b4+4
goto bL
}
A=0
*(*int64)(unsafe.Add(a,_consts[119]))=A
*(*int32)(unsafe.Add(a,_consts[120]))=y
ep=0
*(*int32)(unsafe.Add(a,_consts[121]))=ep
*(*int64)(unsafe.Add(a,_consts[122]))=A
*(*int64)(unsafe.Add(a,_consts[123]))=A
*(*int64)(unsafe.Add(a,_consts[124]))=A
*(*int32)(unsafe.Add(a,_consts[125]))=ep
*(*int64)(unsafe.Add(a,_consts[126]))=A
*(*int64)(unsafe.Add(a,_consts[127]))=A
g5= *(*int32)(unsafe.Add(a,_consts[107]))
if g5==1{goto bM
}
eq=0
bN:if eq!=0{goto W
}
g8= *(*int32)(unsafe.Add(a,_consts[49]))
b5=g8
goto at
bv:gF=int32(*_u8(a,uint32(bL)))
if gF!=0{bQ=bL
goto bC
}
goto bw
bx:aE=0
goto bB
bO:Z=d4+1
goto e
bz:d4=bO+bM
gI=int32(*_u8(a,uint32(d4)))
if gI==61{goto bO
}
goto bA
bD:bX=0
goto R
bF:bX=0
goto R
bG:ed= *(*int32)(unsafe.Add(a,_consts[128]))
eF= *_i64(a,uint32(b)+8)
if eF==0{goto bP
}
cc=eF
bQ:bY= *_i32(a,uint32(ed)+16)
gR= *_i32(a,uint32(ed)+12)
ee= *_i32(a,uint32(bY+(gR|base.I32_wrap_i64(cc))<<2))
if ee== -1{goto bR
}
bZ=ee+bY
ef= *_i32(a,uint32(bZ)+24)
if ef==b{b1=bZ
goto S
}
aH=bZ
aI=ef
bS:hS= *_i64(a,uint32(aH)+16)
if hS!=cc{goto z
}
if aI==0{goto z
}
eg= *_i32(a,uint32(aI)+16)
gS= *_i32(a,uint32(b)+16)
if eg!=gS{goto z
}
gT=Fn37983(m,aI+20,b+20,eg)
a=m.M
if gT==0{b1=aH
goto S
}
z:eh= *_i32(a,uint32(aH)+12)
if eh== -1{goto bT
}
b0=eh+bY
ei= *_i32(a,uint32(b0)+24)
if ei!=b{aH=b0
aI=ei
goto bS
}
b1=b0
S:b2=b1
T:if b2==0{goto x
}
gU=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
if gU&1==0{goto bH
}
goto x
bP:hQ=Fn13772(m,b)
a=m.M
hR= *_i64(a,uint32(b)+8)
cc=hR
goto bQ
bR:b2=0
goto T
bT:b2=0
goto T
bI:Fn38023(m,b)
a=m.M
goto y
bJ:g0= *(*int32)(unsafe.Add(a,_consts[129]))
g1=Fn14042(m,g0)
a=m.M
goto bK
bM:g6=Fn10895(m,9318654,0)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
eq=1
goto bN
au:aJ=Fn38022(m,16)
a=m.M
*_i32(a,uint32(aJ)+8)=7669
*_i32(a,uint32(aJ)+12)=0
*_i64(a,uint32(aJ))=0
b6=0
*(*int32)(unsafe.Add(a,_consts[130]))=b6
*(*uint8)(unsafe.Add(a,_consts[131]))=uint8(b6)
*(*int32)(unsafe.Add(a,_consts[132]))=aJ
aK=Fn38022(m,16)
a=m.M
*_i32(a,uint32(aK)+8)=7756
*_i32(a,uint32(aK)+12)=b6
*_i64(a,uint32(aK))=0
j=0
*(*int32)(unsafe.Add(a,_consts[133]))=j
*(*int32)(unsafe.Add(a,_consts[134]))=j
*(*int32)(unsafe.Add(a,_consts[135]))=j
*(*int32)(unsafe.Add(a,_consts[136]))=j
*(*int32)(unsafe.Add(a,_consts[137]))=j
*(*int32)(unsafe.Add(a,_consts[138]))=j
*(*int32)(unsafe.Add(a,_consts[139]))=j
*(*int32)(unsafe.Add(a,_consts[140]))=j
*(*int32)(unsafe.Add(a,_consts[141]))=aK
aO=0
*(*int64)(unsafe.Add(a,_consts[142]))=aO
*(*int64)(unsafe.Add(a,_consts[143]))=aO
*(*int64)(unsafe.Add(a,_consts[144]))=aO
*(*int64)(unsafe.Add(a,_consts[145]))=aO
*(*int32)(unsafe.Add(a,_consts[146]))=j
g9= *(*int32)(unsafe.Add(a,_consts[49]))
b7=g9
goto av
aw:ha=0
*(*uint8)(unsafe.Add(a,_consts[147]))=uint8(ha)
*(*int64)(unsafe.Add(a,_consts[148]))=0
hb= *(*int32)(unsafe.Add(a,_consts[49]))
b8=hb
goto ax
ay:hc=28084640
eG=0
*(*int64)(unsafe.Add(a,_consts[149]))=eG
*(*int64)(unsafe.Add(a,_consts[150]))=eG
eH=0
*(*int64)(unsafe.Add(a,_consts[151]))=eH
er=0
*(*uint8)(unsafe.Add(a,_consts[152]))=uint8(er)
*(*int64)(unsafe.Add(a,_consts[153]))=eH
*(*int32)(unsafe.Add(a,_consts[154]))=er
hd= *(*int32)(unsafe.Add(a,_consts[49]))
es=hd
goto az
aA: *(*int64)(unsafe.Add(a,_consts[155]))=0
Fn9900(m)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto aB
aD:Fn38023(m,n)
a=m.M
goto j
aE: *_i32(a,uint32(z))=eC
Fn9927(m,0,7,9238430,9521698,z)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
goto D
goto D
}
func Fn10541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int64,l10 int32,l11 int32)int32{a:=m.M
var av,bM,bN,bO,bP,bQ int64
var bR,aw,bS,d,ax,z,bT,A,bU,bV,ay,az,bW,aA,bX,q int32
var h,i,J,bY,bZ,f,b0,b1,b2,b3,b4,b5,j,B,aB,b6 int32
var b7,b8,b9,ca,aC,cb,cc,cd,ce,cf,cg,r,ch,ci,K,aD int32
var aE,Z,L,cj,b,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu int32
var cv,cw,aF,cx,cy,cz,cA,cB,aG,cC,cD,aH,cE,cF,cG,cH int32
var aI,cI,aa,N,cJ,cK,aJ,cL,ab,cM,ac,cN,cO,cP,cQ,cR int32
var cS,cT,cU,cV,aK,cW,cX,ad,aL,aM,aN,aO,cY,aP,cZ,aQ int32
var c0,c1,p,c2,c3,c4,c5,aR,aS,aT,c6,c7,c8,c9,da,db int32
var dc,dd,de,aU,df,aV,dg,aW,dh,aX,di,C,D,s,ae,aY int32
var af,aZ,O,a0,ag,ah,P,a1,ai,a2,Q,a3,k,g,l,E int32
var dj,R,S,aj,ak,a4,al,a5,a6,am,F,G,H,t,u,v int32
var T,U,a7,a8,an,a9,ba,bb,V,W,dk,dl,ao,bc,bd,dm int32
var dn,do,dp,be,bf,bg,dq,dr,bh,ds,dt,du,e,dv,bi,dw int32
var bj,bk,ap,X,dx,c,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH int32
var dI,dJ,dK,dL,bl,dM,dN,dO,dP,dQ,bm,dR,dS,bn,dT,dU int32
var dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea int32
var eb,ec,bo,ed,ee,ef,eg,eh,bp,ei,ej,bq,ek,br,el,em int32
var en,eo,ep,eq,bs,bt,er,es,et,bu,eu,ev,ew,ex,bv,bw int32
var ey,ez,eA,eB,eC,eD,eE,eF,eG,bx,eH,by,eI,bz,eJ,bA int32
var aq,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY int32
var eZ,bB,e0,e1,e2,e3,bC,e4,e5,bD,e6,e7,e8,e9,fa,fb int32
var fc,fd,fe,ff,fg,ar,fh,bE,fi,fj,fk,n,fl,bF,fm,Y int32
var fn,fo,fp,fq,o,fr,fs,I,ft,fu,fv,fw,bG,fx,fy,fz int32
var fA,fB,fC,bH,fD,fE,fF,fG,fH,fI,bI,w,x,y,bJ,bK int32
var bL,fJ,fK,as,at,fL,fM,au int32
_,_,_,_,_=bP,dl,eX,fv,fB
av=l9
bR=l10
aw=0
bS=m.G0
d=bS-32
m.G0=d
*_i32(a,uint32(d)+28)=aw
*_i32(a,uint32(d)+24)=aw
ax=1
z= *_i32(a,uint32(l6)+4)
bT= *(*int32)(unsafe.Add(a,_consts[156]))
A=m.T0[bT].(func(*base.Module,int32)int32)(m,z+ax)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if A==0{au=ax
goto m
}
if z!=0{goto s
}
t:ay=0
*_u8(a,uint32(z+A))=uint8(ay)
if l7!=0{goto u
}
az=8998447
v:bW= *(*int32)(unsafe.Add(a,_consts[157]))
aA=m.T0[bW].(func(*base.Module,int32,int32)int32)(m,az,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if aA==0{goto w
}
q=aA
h=z
i=A
J=1
x:bY= *_i32(a,uint32(l0)+864)
bZ= *_i32(a,uint32(bY)+236)
f=m.T0[bZ].(func(*base.Module,int32)int32)(m,q)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if f==0{goto y
}
j=q
z:B=0
*_i32(a,uint32(d)+20)=B
*_i32(a,uint32(d)+16)=B
*_i32(a,uint32(d)+28)=B
*_i32(a,uint32(d)+24)=B
*_i32(a,uint32(d)+12)=B
aB= *_i32(a,uint32(l0)+40)
if aB!=0{goto A
}
B: *_i32(a,uint32(l0)+44)=h
b9=int32(*_u8(a,uint32(l0)+868))
ca= *(*int32)(unsafe.Add(a,_consts[158]))
aC=m.T0[ca].(func(*base.Module,int32,int32)int32)(m,h,b9)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(l0)+40)=aC
if h!=0{goto C
}
D:if f!=0{goto E
}
r=0
F:ch= *_i32(a,uint32(l0)+136)
ci= *_i32(a,uint32(ch)+520)
if ci!=0{bI=j
goto n
}
K= *_i32(a,uint32(d)+12)
if l11==0{goto G
}
bj=d+28
bk=d+24
ap=d+20
X=d+16
dx=m.G0
c=dx-1168
m.G0=c
dy= *_i32(a,uint32(l0)+48)
dz= *_i32(a,uint32(l0)+8)
dA= *_i32(a,uint32(dz)+56)
m.T0[dA].(func(*base.Module,int32))(m,c+568)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if J==0{goto H
}
dU= *_i32(a,uint32(l0)+8)
dV= *_i32(a,uint32(dU)+12)
m.T0[dV].(func(*base.Module,int32))(m,c)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
*_i32(a,uint32(c)+48)=l5
*_i32(a,uint32(c)+24)=l4
*_i32(a,uint32(c)+12)=l1
dX=1
*_u8(a,uint32(c)+42)=uint8(dX)
*_u8(a,uint32(c)+43)=uint8(bR)
*_i32(a,uint32(c)+28)=j
*_i32(a,uint32(c)+20)=K
*_i32(a,uint32(c)+16)=r
dY=int32(*_u8(a,uint32(l0)+82))
if dY&16!=0{goto I
}
J:d1= *_i32(a,uint32(l0)+864)
d2= *_i32(a,uint32(d1)+88)
bM=m.T0[d2].(func(*base.Module,int32)int64)(m,l0)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if 50123<=uint64(bM){goto K
}
L:d6= *_i32(a,uint32(c)+8)
d7= *_i32(a,uint32(d6)+4)
d8=m.T0[d7].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if d8==0{goto M
}
ej= *_i32(a,uint32(c)+8)
bq= *_i32(a,uint32(ej)+8)
if bq==0{goto h
}
m.T0[bq].(func(*base.Module,int32))(m,c)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
h:if f==0{goto o
}
br= *_i32(a,uint32(f)+44)
if br==0{goto o
}
el=m.T0[br].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,f,l0,i,h,l2,l3,bj,bk,ap,X)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el==1{n=1
goto c
}
o:en= *_i32(a,uint32(c)+576)
eo= *_i32(a,uint32(en))
ep=m.T0[eo].(func(*base.Module,int32,int32)int32)(m,l0,c+568)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bs= *_i32(a,uint32(c)+1108)
if bs!=0{goto N
}
bu= *_i32(a,uint32(l0)+136)
eu= *_i32(a,uint32(bu)+556)
ev= *_i32(a,uint32(eu))
m.T0[ev].(func(*base.Module,int32))(m,bu)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
O:ex= *_i32(a,uint32(c)+580)
if ex==254{goto P
}
aq=ep
Q:eK= *_i32(a,uint32(l0)+136)
eL= *_i32(a,uint32(eK)+520)
if eL!=0{goto R
}
switch aq{case 0:goto S
case 1:goto e
default:n=aq
}
c:fl= *_i32(a,uint32(c)+576)
bF= *_i32(a,uint32(fl)+8)
if bF!=0{goto T
}
U:m.G0=c+1168
Y=n
V:Fn38023(m,r)
a=m.M
if j==0{o=j
goto p
}
fn= *_i32(a,uint32(d)+28)
if fn==0{o=j
goto p
}
fo= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[fo].(func(*base.Module,int32))(m,j)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq= *_i32(a,uint32(d)+28)
o=fq
p:if i!=0{goto W
}
X:I= *_i32(a,uint32(d)+20)
if Y!=1{goto Y
}
bG=1
fx= *_i32(a,uint32(l0)+136)
fy= *_i32(a,uint32(fx)+520)
if fy!=0{w=o
x=bG
y=I
goto f
}
fz= *_i32(a,uint32(d)+16)
fA= *_i32(a,uint32(d)+28)
if fA!=0{q=o
h=fz
i=I
J=0
goto x
}
w=o
x=bG
y=I
f:if y==0{as=w
at=x
goto Z
}
bJ=w
bK=x
bL=y
aa:fJ= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[fJ].(func(*base.Module,int32))(m,bL)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
as=bJ
at=bK
Z:if as==0{au=at
goto m
}
fL= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[fL].(func(*base.Module,int32))(m,as)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
au=at
m:m.G0=d+32
return au
a:return 0
s:bV= *_i32(a,uint32(l6))
base.MemoryCopy(m,A,bV,z)
goto t
u:az=l7
goto v
w:bJ=ay
bK=1
bL=A
goto aa
n:w=bI
x=1
y=i
goto f
ab: *_i32(a,uint32(d))=q
fB=Fn13850(m,d+20,0,9158658,d)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
bH= *_i32(a,uint32(l0)+136)
fD= *_i32(a,uint32(d)+20)
fE= *_i32(a,uint32(bH)+556)
fF= *_i32(a,uint32(fE)+4)
m.T0[fF].(func(*base.Module,int32,int32,int32,int32))(m,bH,2054,9431854,fD)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
fH= *_i32(a,uint32(d)+20)
Fn11415(m,fH)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
bI=q
goto n
y:if J==0{goto ab
}
b1= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[b1].(func(*base.Module,int32,int32))(m,q,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *(*int32)(unsafe.Add(a,_consts[157]))
b4=m.T0[b3].(func(*base.Module,int32,int32)int32)(m,8998447,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
j=b4
goto z
A:b6=int32(*_u8(a,uint32(l0)+868))
b7= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[b7].(func(*base.Module,int32,int32))(m,aB,b6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
goto B
C:base.MemoryCopy(m,aC,i,h)
goto D
E:cc= *_i32(a,uint32(l0))
cd= *_i32(a,uint32(cc)+8)
ce= *_i32(a,uint32(f)+40)
cf=m.T0[ce].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int64)int32)(m,0,d+12,l0,l1,l2,l3,i,h,cd,av)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
r=cf
goto F
G:aD=d+28
aE=d+24
Z=d+20
L=d+16
cj=m.G0
b=cj-640
m.G0=b
ck= *_i32(a,uint32(l0)+8)
cl= *_i32(a,uint32(ck)+16)
m.T0[cl].(func(*base.Module,int32))(m,b+56)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if J==0{goto ac
}
cF= *_i32(a,uint32(l0)+8)
cG= *_i32(a,uint32(cF)+12)
m.T0[cG].(func(*base.Module,int32))(m,b+4)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_u32(a,uint32(b)+36)=uint32(av)
aI= *_i32(a,uint32(l0)+724)
cI= *_i32(a,uint32(aI)+48)
*_i32(a,uint32(b)+40)=cI
aa= *_i32(a,uint32(aI)+44)
if aa==0{ac=l8
goto q
}
if aa!=0{goto ad
}
ae:ab=0
af:if ab==0{ac=l8
goto q
}
cM= *_i32(a,uint32(ab))
ac=cM
q:cN=1
*_u8(a,uint32(b)+45)=uint8(cN)
*_u8(a,uint32(b)+44)=uint8(ac)
*_i32(a,uint32(b)+52)=l5
*_i32(a,uint32(b)+28)=l4
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+24)=K
*_i32(a,uint32(b)+20)=r
cO=int32(*_u8(a,uint32(l0)+82))
if cO&16!=0{goto ag
}
ah:cR= *_i32(a,uint32(b)+12)
cS= *_i32(a,uint32(cR)+4)
cT=m.T0[cS].(func(*base.Module,int32,int32)int32)(m,l0,b+4)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT==0{goto ai
}
cX=int32(*_u8(a,uint32(b)+44))
ad=23656528
aL=1
aj:if cX==aL{aO=ad
goto ak
}
aM=ad+28
aN= *_i32(a,uint32(aM))
if aN!=0{ad=aM
aL=aN
goto aj
}
aO=0
ak: *_i32(a,uint32(l0)+48)=aO
cY= *_i32(a,uint32(b)+12)
aP= *_i32(a,uint32(cY)+8)
if aP==0{goto i
}
m.T0[aP].(func(*base.Module,int32))(m,b+4)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
i:if f==0{goto r
}
aQ= *_i32(a,uint32(f)+44)
if aQ==0{goto r
}
c0=m.T0[aQ].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,f,l0,i,h,l2,l3,aD,aE,Z,L)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if c0==1{e=1
goto b
}
r:p=1
c2= *_i32(a,uint32(b)+64)
c3= *_i32(a,uint32(c2))
c4=m.T0[c3].(func(*base.Module,int32,int32)int32)(m,l0,b+56)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
aR=int32(*_u8(a,uint32(b)+68))
if base.B2i32(c4!=1)&base.B2i32(uint32(aR)<254)==0{goto al
}
be= *_i32(a,uint32(b)+96)
bf= *_i32(a,uint32(b)+92)
bg= *_i32(a,uint32(l0)+128)
if bg!=0{goto am
}
an:if bf==0{goto ao
}
bh=0
ds= *(*int32)(unsafe.Add(a,_consts[161]))
dt=m.T0[ds].(func(*base.Module,int32,int32,int32)int32)(m,bf,be,bh)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(l0)+132)=be
*_i32(a,uint32(l0)+128)=dt
e=bh
b:dv= *_i32(a,uint32(b)+64)
bi= *_i32(a,uint32(dv)+8)
if bi!=0{goto ap
}
aq:m.G0=b+640
Y=e
goto V
ac:cn= *_i32(a,uint32(l0)+8)
co= *_i32(a,uint32(cn)+20)
m.T0[co].(func(*base.Module,int32))(m,b+4)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(b)+20)=K
*_i32(a,uint32(b)+16)=r
cq= *_i32(a,uint32(b)+12)
cr= *_i32(a,uint32(cq)+4)
cs=m.T0[cr].(func(*base.Module,int32,int32)int32)(m,l0,b+4)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{goto ar
}
cD= *_i32(a,uint32(b)+12)
aH= *_i32(a,uint32(cD)+8)
if aH==0{goto i
}
m.T0[aH].(func(*base.Module,int32))(m,b+4)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto i
ar:cu= *_i32(a,uint32(l0)+704)
cv= *_i32(a,uint32(cu)+4)
m.T0[cv].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aF= *_i32(a,uint32(l0)+136)
cx= *(*int32)(unsafe.Add(a,_consts[162]))
cy= *_i32(a,uint32(aF)+556)
cz= *_i32(a,uint32(cy)+4)
m.T0[cz].(func(*base.Module,int32,int32,int32,int32))(m,aF,2006,9431854,cx)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(b)+12)
aG= *_i32(a,uint32(cB)+8)
if aG!=0{goto as
}
at:e=1
goto b
as:m.T0[aG].(func(*base.Module,int32))(m,b+4)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto at
ad:N=23656528
au:cJ= *_i32(a,uint32(N+4))
cK=Fn37986(m,cJ,aa)
a=m.M
if cK==0{goto av
}
aJ=N+28
cL= *_i32(a,uint32(aJ))
if cL!=0{N=aJ
goto au
}
goto ae
av:ab=N
goto af
ag:cP= *_i32(a,uint32(l0)+724)
cQ= *_i32(a,uint32(cP)+24)
*_i32(a,uint32(b)+48)=cQ
goto ah
ai:cV= *_i32(a,uint32(b)+12)
aK= *_i32(a,uint32(cV)+8)
if aK!=0{goto aw
}
ax:e=1
goto b
aw:m.T0[aK].(func(*base.Module,int32))(m,b+4)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto ax
al:switch aR-254{case 0:goto ay
case 1:default:e=p
goto b
}
di=int32(*_u8(a,uint32(b)+613))
if di!=0{goto az
}
aA:ao= *_i32(a,uint32(l0)+136)
bc= *_i32(a,uint32(ao)+556)
bd= *_i32(a,uint32(b)+620)
if bd!=0{goto aB
}
do= *_i32(a,uint32(bc))
m.T0[do].(func(*base.Module,int32))(m,ao)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
e=p
goto b
ay:aS= *_i32(a,uint32(b)+624)
if aS==0{goto aC
}
c9= *_i32(a,uint32(b)+628)
da= *(*int32)(unsafe.Add(a,_consts[161]))
db=m.T0[da].(func(*base.Module,int32,int32,int32)int32)(m,aS,c9,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(aD))=db
dd= *_i32(a,uint32(b)+628)
*_i32(a,uint32(aE))=dd
de= *_i32(a,uint32(b)+632)
if de!=0{goto aD
}
aX=0
*_i32(a,uint32(L))=aX
*_i32(a,uint32(Z))=aX
e=p
goto b
aC:aT= *_i32(a,uint32(l0)+136)
c6= *_i32(a,uint32(aT)+556)
c7= *_i32(a,uint32(c6)+4)
m.T0[c7].(func(*base.Module,int32,int32,int32,int32))(m,aT,2000,9431854,8946041)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
e=p
goto b
aD:aU= *_i32(a,uint32(b)+636)
*_i32(a,uint32(L))=aU
df= *(*int32)(unsafe.Add(a,_consts[156]))
aV=m.T0[df].(func(*base.Module,int32)int32)(m,aU)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(Z))=aV
aW= *_i32(a,uint32(L))
if aW==0{e=p
goto b
}
dh= *_i32(a,uint32(b)+632)
base.MemoryCopy(m,aV,dh,aW)
e=p
goto b
az:C= *_i32(a,uint32(l0)+136)
D=C+513
s=b+613
ae=5
if(D^s)&3!=0{goto aE
}
if s&3==0{goto aF
}
aY=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(D))=uint8(aY)
if aY==0{goto aG
}
af=C+514
aZ=4
O=b+614
if O&3==0{k=af
g=O
l=aZ
E=1
goto g
}
a0=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(af))=uint8(a0)
if a0==0{t=af
u=O
v=aZ
goto d
}
ag=C+515
ah=3
P=b+615
if P&ah==0{k=ag
g=P
l=ah
E=1
goto g
}
a1=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(ag))=uint8(a1)
if a1==0{t=ag
u=P
v=ah
goto d
}
ai=C+516
a2=2
Q=b+616
if Q&3==0{k=ai
g=Q
l=a2
E=1
goto g
}
a3=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(ai))=uint8(a3)
if a3==0{t=ai
u=Q
v=a2
goto d
}
k=C+517
g=b+617
l=1
E=1
g:if E==0{V=k
W=g
goto j
}
dj=int32(*_u8(a,uint32(g)))
if dj==0{F=k
G=g
H=l
goto k
}
if uint32(l)<4{F=k
G=g
H=l
goto k
}
R=k
S=g
aj=l
aH:ak= *_i32(a,uint32(S))
a4= -2139062144
if(16843008-ak|ak)&a4!=a4{t=R
u=S
v=aj
goto d
}
*_i32(a,uint32(R))=ak
al=4
a5=R+al
a6=S+al
am=aj-al
if 3<uint32(am){R=a5
S=a6
aj=am
goto aH
}
F=a5
G=a6
H=am
k:if H==0{V=F
W=G
goto j
}
t=F
u=G
v=H
d:T=t
U=u
a7=v
aI:a8=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(T))=uint8(a8)
if a8==0{V=T
W=U
goto j
}
an=1
a9=T+an
ba=U+an
bb=a7-an
if bb!=0{T=a9
U=ba
a7=bb
goto aI
}
V=a9
W=ba
j:dk=0
*_u8(a,uint32(V))=uint8(dk)
dl=Fn37997(m,W)
a=m.M
goto aA
aE:F=D
G=s
H=ae
goto k
aF:k=D
g=s
l=ae
E=1
goto g
aG:t=D
u=s
v=ae
goto d
aB:dm= *_i32(a,uint32(bc)+4)
m.T0[dm].(func(*base.Module,int32,int32,int32,int32))(m,ao,bd,9431854,b+100)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
e=p
goto b
am:dq= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[dq].(func(*base.Module,int32))(m,bg)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
*_i64(a,uint32(l0)+128)=0
goto an
ao:e=0
goto b
ap:m.T0[bi].(func(*base.Module,int32))(m,b+56)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto aq
H:dC= *_i32(a,uint32(l0)+8)
dD= *_i32(a,uint32(dC)+20)
m.T0[dD].(func(*base.Module,int32))(m,c)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(c)+16)=K
*_i32(a,uint32(c)+12)=r
dF= *_i32(a,uint32(c)+8)
dG= *_i32(a,uint32(dF)+4)
dH=m.T0[dG].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH==0{goto aJ
}
dS= *_i32(a,uint32(c)+8)
bn= *_i32(a,uint32(dS)+8)
if bn==0{goto h
}
m.T0[bn].(func(*base.Module,int32))(m,c)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto h
aJ:dJ= *_i32(a,uint32(l0)+704)
dK= *_i32(a,uint32(dJ)+4)
m.T0[dK].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bl= *_i32(a,uint32(l0)+136)
dM= *(*int32)(unsafe.Add(a,_consts[162]))
dN= *_i32(a,uint32(bl)+556)
dO= *_i32(a,uint32(dN)+4)
m.T0[dO].(func(*base.Module,int32,int32,int32,int32))(m,bl,2006,9431854,dM)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ= *_i32(a,uint32(c)+8)
bm= *_i32(a,uint32(dQ)+8)
if bm!=0{goto aK
}
aL:n=1
goto c
aK:m.T0[bm].(func(*base.Module,int32))(m,c)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto aL
I:dZ= *_i32(a,uint32(l0)+724)
d0= *_i32(a,uint32(dZ)+24)
*_i32(a,uint32(c)+44)=d0
goto J
K:d4= *_i32(a,uint32(l0)+48)
d5= *_i32(a,uint32(d4))
*_u8(a,uint32(c)+40)=uint8(d5)
goto L
M:ea= *_i32(a,uint32(l0)+704)
eb= *_i32(a,uint32(ea)+4)
m.T0[eb].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
bo= *_i32(a,uint32(l0)+136)
ed= *(*int32)(unsafe.Add(a,_consts[162]))
ee= *_i32(a,uint32(bo)+556)
ef= *_i32(a,uint32(ee)+4)
m.T0[ef].(func(*base.Module,int32,int32,int32,int32))(m,bo,2006,9431854,ed)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh= *_i32(a,uint32(c)+8)
bp= *_i32(a,uint32(eh)+8)
if bp!=0{goto aM
}
aN:n=1
goto c
aM:m.T0[bp].(func(*base.Module,int32))(m,c)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
goto aN
N:bt= *_i32(a,uint32(l0)+136)
er= *_i32(a,uint32(bt)+556)
es= *_i32(a,uint32(er)+4)
m.T0[es].(func(*base.Module,int32,int32,int32,int32))(m,bt,bs,c+1101,c+588)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto O
P:bv= *_i32(a,uint32(c)+1152)
if bv==0{goto aO
}
eB= *_i32(a,uint32(c)+1156)
eC= *(*int32)(unsafe.Add(a,_consts[161]))
eD=m.T0[eC].(func(*base.Module,int32,int32,int32)int32)(m,bv,eB,0)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
*_i32(a,uint32(bj))=eD
eF= *_i32(a,uint32(c)+1156)
*_i32(a,uint32(bk))=eF
eG= *_i32(a,uint32(c)+1160)
if eG!=0{goto aP
}
bA=0
*_i32(a,uint32(X))=bA
*_i32(a,uint32(ap))=bA
l:aq=1
goto Q
aO:bw= *_i32(a,uint32(l0)+136)
ey= *_i32(a,uint32(bw)+556)
ez= *_i32(a,uint32(ey)+4)
m.T0[ez].(func(*base.Module,int32,int32,int32,int32))(m,bw,2000,9431854,8946041)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto l
aP:bx= *_i32(a,uint32(c)+1164)
*_i32(a,uint32(X))=bx
eH= *(*int32)(unsafe.Add(a,_consts[156]))
by=m.T0[eH].(func(*base.Module,int32)int32)(m,bx)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
*_i32(a,uint32(ap))=by
bz= *_i32(a,uint32(X))
if bz==0{goto l
}
eJ= *_i32(a,uint32(c)+1160)
base.MemoryCopy(m,by,eJ,bz)
goto l
e:ar=1
fh=int32(*_u8(a,uint32(c)+1148))
if fh!=ar{n=ar
goto c
}
bE= *_i32(a,uint32(l0)+136)
fi= *_i32(a,uint32(bE)+556)
fj= *_i32(a,uint32(fi)+4)
m.T0[fj].(func(*base.Module,int32,int32,int32,int32))(m,bE,2000,9431854,8946041)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
n=ar
goto c
R:eM= *_i32(a,uint32(l0)+864)
eN= *_i32(a,uint32(eM)+88)
bN=m.T0[eN].(func(*base.Module,int32)int64)(m,l0)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if uint64(bN)<50114{goto e
}
eP= *_i32(a,uint32(l0)+864)
eQ= *_i32(a,uint32(eP)+88)
bO=m.T0[eQ].(func(*base.Module,int32)int64)(m,l0)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if 50117<uint64(bO){goto e
}
eS= *_i32(a,uint32(l0)+8)
eT= *_i32(a,uint32(eS)+24)
m.T0[eT].(func(*base.Module,int32))(m,c)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV= *_i32(a,uint32(c)+8)
eW= *_i32(a,uint32(eV))
eX=m.T0[eW].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ= *_i32(a,uint32(c)+8)
bB= *_i32(a,uint32(eZ)+8)
if bB!=0{goto aQ
}
aR:e1= *_i32(a,uint32(l0)+864)
e2= *_i32(a,uint32(e1)+88)
bP=m.T0[e2].(func(*base.Module,int32)int64)(m,l0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
goto e
aQ:m.T0[bB].(func(*base.Module,int32))(m,c)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
goto aR
S:bC= *_i32(a,uint32(l0)+128)
if bC!=0{goto aS
}
aT:bD= *_i32(a,uint32(l0)+88)
e6= *_i32(a,uint32(bD)+24)
e7= *_i32(a,uint32(e6))
m.T0[e7].(func(*base.Module,int32))(m,bD)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9= *_i32(a,uint32(l0)+864)
fa= *_i32(a,uint32(e9)+88)
bQ=m.T0[fa].(func(*base.Module,int32)int64)(m,l0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if 50122<uint64(bQ){n=0
goto c
}
fc= *_i32(a,uint32(dy)+4)
fd= *_i32(a,uint32(l0)+864)
fe= *_i32(a,uint32(fd)+8)
ff=m.T0[fe].(func(*base.Module,int32,int32)int32)(m,l0,fc)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
n=ff
goto c
aS:e4= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[e4].(func(*base.Module,int32))(m,bC)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
*_i64(a,uint32(l0)+128)=0
goto aT
T:m.T0[bF].(func(*base.Module,int32))(m,c+568)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto U
W:fr= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[fr].(func(*base.Module,int32))(m,i)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto X
Y:if Y!=0{w=o
x=Y
y=I
goto f
}
ft= *_i32(a,uint32(l0)+864)
fu= *_i32(a,uint32(ft)+144)
fv=m.T0[fu].(func(*base.Module,int32,int32,int32)int32)(m,l0,211,o)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
w=o
x=0
y=I
goto f
}
func Fn10718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,cx,cy,cz,g,ba,f,ar,cA,as,cB,c,cC,N,bb,cD int32
var O,cE,cF,at,q,T,au,bc,av,U,y,bd,be,C,cG,V int32
var bf,bg,cH,z,bh,bi,bj,cI,bk,cJ,W,cK,bl,aw,ax,cL int32
var s,ay,bm,az,bn,bo,D,bp,cM,aA,cN,cO,cP,t,u,bq int32
var br,A,aB,bs,X,aC,bt,P,bu,cQ,Y,cR,cS,cT,cU,bv int32
var aD,aE,aF,bw,aG,Z,aH,bx,cV,aI,by,bz,cW,cX,aJ,aa int32
var bA,bB,bC,bD,ab,bE,cY,bF,bG,bH,aK,ac,ad,bI,bJ,ae int32
var r,i,aL,v,bK,bL,af,bM,cZ,c0,e,c1,c2,j,ag,bN int32
var c3,c4,c5,c6,bO,c7,ah,aM,c8,aN,bP,c9,bQ,d,da,bR int32
var bS,ai,db,dc,dd,de,bT,df,aj,aO,dg,aP,bU,dh,bV,bW int32
var di,bX,aQ,dj,dk,dl,dm,bY,dn,do,bZ,dp,ak,aR,dq,al int32
var aS,dr,ds,aT,E,aU,dt,du,aV,aW,dv,dw,k,l,n,aX int32
var b0,b1,b2,aY,b3,am,Q,B,b4,R,dx,an,dy,b5,b6,b7 int32
var b8,dz,dA,dB,dC,dD,dE,dF,b9,aZ,a0,ca,cb,ao,ap,b int32
var F,cc,a1,dG,dH,a2,dI,h,dJ,dK,cd,dL,dM,ce,cf,dN int32
var dO,dP,dQ,cg,ch,dR,aq,dS,dT,dU,S,dV,ci,dW,dX,o int32
var cj,dY,ck,a3,a4,a5,a6,cl,cm,cn,co,cp,a7,cq,cr,dZ int32
var a8,cs,d0,ct,d1,d2,d3,cu,d4,d5,d6,d7,cv,d8,d9,ea int32
var eb,cw,ec,ed,ee,ef,G,H,I,J,K,w,L,eg,eh int32
var ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex int64
var ey,ez,eA,eB,p,eC,eD,eE int64
var eF,eG,a9 float64
x=0
cx=m.G0
cy=m.G4
if cx-cy<65536{goto u
}
cz=m.G0
m.G0=cz-32
g= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(g)+704)
f= *_i32(a,uint32(g)+700)
ei= *_i64(a,uint32(g)+8)
*_u8(a,uint32(f))=uint8(ei)
ej= *_i64(a,uint32(g)+8)
ek=int64(uint64(ej)>>8)
*_u8(a,uint32(f)+1)=uint8(ek)
el= *_i64(a,uint32(g)+8)
em=int64(uint64(el)>>16)
*_u8(a,uint32(f)+2)=uint8(em)
en= *_i64(a,uint32(g)+8)
eo=int64(uint64(en)>>24)
*_u8(a,uint32(f)+3)=uint8(eo)
ep= *_i64(a,uint32(g)+16)
ar=0
*_u16(a,uint32(f)+6)=uint16(ar)
*_u8(a,uint32(f)+4)=uint8(ep)
*_u8(a,uint32(f)+8)=uint8(ar)
cA=1
*_u8(a,uint32(f)+5)=uint8(cA)
as=f+9
cB= *_i32(a,uint32(g)+36)
if cB==ar{goto v
}
c= *_i32(a,uint32(l0))
cC= *_i32(a,uint32(c)+36)
N=int32(uint32(cC+7)>>3)
if uint32(N+5)<=uint32(ba-9){goto w
}
bb=N+14
cD= *(*int32)(unsafe.Add(a,_consts[156]))
O=m.T0[cD].(func(*base.Module,int32)int32)(m,bb)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if O==0{goto x
}
cF=int32(*_u8(a,uint32(f)+8))
*_u8(a,uint32(O)+8)=uint8(cF)
eq= *_i64(a,uint32(f))
*_i64(a,uint32(O))=eq
at=O+9
q=O
T=bb
y:if N!=0{goto z
}
A:au=N+at
bc= *_i32(a,uint32(c)+36)
if bc==0{goto B
}
av=0
U=x
y=x
bd=x
be=bc
C=x
C:cG= *_i32(a,uint32(c)+44)
V=cG+av
bf=int32(*_u8(a,uint32(V+8)))
if bf==10{goto D
}
z=V
bh=bf
E:bi=bh&255
if bi==1{t=y
u=C
goto d
}
bj=int32(*_u8(a,uint32(V+16)))
if 8<uint32(bj){t=y
u=C
goto d
}
if int32(1)<<(uint(bj)%32)&266==0{t=y
u=C
goto d
}
if bi==4{s=y
goto l
}
if y==0{goto F
}
W=y
G:cK= *_i32(a,uint32(z)+4)
bl= *_i32(a,uint32(z)+8)
aw=U+W
ax= *_i32(a,uint32(z))
*_i32(a,uint32(aw))=ax
*_i32(a,uint32(aw+8))=bl
*_i32(a,uint32(aw+4))=cK
if bl&65280==0{s=W
goto l
}
cL= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=cL+1
s=W
l:ay=int32(*_u8(a,uint32(z)+8))
if ay==4{t=s
u=C
goto d
}
if s!=0{goto H
}
D=z
bp=ay
I:if bp==5{goto J
}
eG=Fn13654(m,D)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
a9=eG
K:if base.F64_ge(a9,float64(9.223372036854776e+18))|base.F64_lt(a9,float64(-9.223372036854776e+18))!=0{goto L
}
Fn13640(m,D)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
t=s
u=C
d:bq=bd+1
br= *_i32(a,uint32(c)+36)
if uint32(bq)<uint32(br){av=av+24
U=U+16
y=t
bd=bq
be=br
C=u
goto C
}
A=t
aB=u
M:bs=int32(*_u8(a,uint32(c)+40))
*_u8(a,uint32(au))=uint8(bs)
X=au+1
aC= *_i32(a,uint32(c)+36)
if bs!=0{goto N
}
aK=aC
ac=X
ad=q
bI=T
O: *_u8(a,uint32(c)+40)=uint8(aB)
if aK==0{goto P
}
bJ=0
ae=aK
r=A
i=bJ
aL=24
v=bJ
Q:bK= *_i32(a,uint32(c)+44)
bL=i*24
af=bK+bL
bM=int32(*_u8(a,uint32(af)+8))
cZ=base.B2i32(bM!=10)
if cZ==0{goto R
}
e=af
S:c1=int32(*_u8(a,uint32(af)+16))
if c1==251{goto m
}
c2=int32(*_u8(a,uint32(e)+8))
if c2!=1{goto m
}
k=r
l=i+1
n=v
b:aX= *_i32(a,uint32(c)+36)
if uint32(l)<uint32(aX){ae=aX
r=k
i=l
aL=aL+24
v=n
goto Q
}
b0=aX
b1=k
b2=n+5
T:aY=b2
b3=b0
am=ac
Q=b1
B=ad
b4=bI
U:R=am-B
if uint32(aY)<=uint32(b4-R){goto V
}
dx= *(*int32)(unsafe.Add(a,_consts[156]))
an=m.T0[dx].(func(*base.Module,int32)int32)(m,aY+R)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if an!=0{goto W
}
b5=am
b6=Q
b7=B
X:b8= *_i32(a,uint32(c)+88)
dz= *(*int32)(unsafe.Add(a,_consts[163]))
dA= *_i32(a,uint32(b8)+556)
dB= *_i32(a,uint32(dA)+4)
m.T0[dB].(func(*base.Module,int32,int32,int32,int32))(m,b8,2008,9431854,dz)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
a3=b5
a4=b6
a5=b7
a6=1
Y:if a4==0{G=l1
H=l2
I=l3
J=a6
K=a3
w=a5
L=g
goto e
}
cl=l1
cm=l2
cn=l3
co=a6
cp=a3
a7=a4
cq=a5
cr=g
Z:dZ= *_i32(a,uint32(c)+36)
if dZ!=0{goto aa
}
n:d2= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[d2].(func(*base.Module,int32))(m,a7)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
G=cl
H=cm
I=cn
J=co
K=cp
w=cq
L=cr
e: *_i32(a,uint32(H))=K-w
eg= *_i32(a,uint32(L)+700)
*_i32(a,uint32(G))=w
*_u8(a,uint32(I))=uint8(base.B2i32(eg!=w))
eh=m.G0
m.G0=eh+32
return J
u:base.Wasm_trap_unreachable()
for{}
v:G=l1
H=l2
I=l3
J=x
K=as
w=f
L=g
goto e
h:cw= *_i32(a,uint32(c)+88)
ec= *(*int32)(unsafe.Add(a,_consts[163]))
ed= *_i32(a,uint32(cw)+556)
ee= *_i32(a,uint32(ed)+4)
m.T0[ee].(func(*base.Module,int32,int32,int32,int32))(m,cw,2008,9431854,ec)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
G=l1
H=l2
I=l3
J=1
K=ac
w=ad
L=g
goto e
ab:cv= *_i32(a,uint32(c)+88)
d8= *(*int32)(unsafe.Add(a,_consts[163]))
d9= *_i32(a,uint32(cv)+556)
ea= *_i32(a,uint32(d9)+4)
m.T0[ea].(func(*base.Module,int32,int32,int32,int32))(m,cv,2008,9431854,d8)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
G=l1
H=l2
I=l3
J=1
K=au
w=q
L=g
goto e
x:cu= *_i32(a,uint32(c)+88)
d4= *(*int32)(unsafe.Add(a,_consts[163]))
d5= *_i32(a,uint32(cu)+556)
d6= *_i32(a,uint32(d5)+4)
m.T0[d6].(func(*base.Module,int32,int32,int32,int32))(m,cu,2008,9431854,d4)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
G=l1
H=l2
I=l3
J=1
K=as
w=f
L=g
goto e
w:at=as
q=f
T=ba
goto y
a:return 0
z:base.MemoryFill(m,at,int32(0),N)
goto A
B:A=x
aB=x
goto M
D:bg= *_i32(a,uint32(V))
cH=int32(*_u8(a,uint32(bg)+16))
z=bg+8
bh=cH
goto E
F:cI= *(*int32)(unsafe.Add(a,_consts[164]))
bk=m.T0[cI].(func(*base.Module,int32,int32)int32)(m,be,16)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if bk==0{goto ab
}
W=bk
goto G
H:bm=U+s
az=int32(*_u8(a,uint32(bm+8)))
if az!=0{goto ac
}
bn=z
ad:if az!=0{goto ae
}
bo=ay
af:D=bn
bp=bo
goto I
ac:bn=bm
goto ad
ae:bo=az
goto af
J:eF= *_f64(a,uint32(D))
a9=eF
goto K
L:aA=1
*_u8(a,uint32(c)+40)=uint8(aA)
cN=int32(*_u8(a,uint32(D)+8))
if cN==6{t=s
u=aA
goto d
}
Fn13646(m,D)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
t=s
u=aA
goto d
o:if b9!=0{goto ag
}
ck=aZ
ah:a3=ck
a4=Q
a5=a0
a6=0
goto Y
W:if R!=0{goto ai
}
aj:if B!=f{goto ak
}
al:dF= *_i32(a,uint32(c)+36)
b9=dF
aZ=R+an
a0=an
goto o
N:bt=aC<<1+5
P=X-q
if uint32(bt)<=uint32(T-P){goto am
}
bu=P+bt
cQ= *(*int32)(unsafe.Add(a,_consts[156]))
Y=m.T0[cQ].(func(*base.Module,int32)int32)(m,bu)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if Y==0{b5=X
b6=A
b7=q
goto X
}
if P!=0{goto an
}
ao:if q!=f{goto ap
}
aq:cU= *_i32(a,uint32(c)+36)
bv=cU
aD=P+Y
aE=Y
aF=bu
ar:if bv==0{goto as
}
bw=0
aG=bw
Z=aD
aH=A+8
bx=bw
at:cV= *_i32(a,uint32(c)+44)
aI=cV+aG
by=int32(*_u8(a,uint32(aI+16)))
bz=int32(*_u8(a,uint32(aI+8)))
if bz==10{goto au
}
aJ=bz
av:if by==3{goto aw
}
aa=by
ax:bA=aJ&255
if bA==1{ab=aa
goto i
}
if aa!=8{ab=aa
goto i
}
if bA==4{ab=8
goto i
}
if A!=0{goto ay
}
az:bC=aJ
aA:if bC&255==6{goto aB
}
bD=8
aC:ab=bD
i: *_u8(a,uint32(Z))=uint8(ab)
bE=1
cY=0
*_u8(a,uint32(Z+bE))=uint8(cY)
bF=Z+2
bG=bx+bE
bH= *_i32(a,uint32(c)+36)
if uint32(bG)<uint32(bH){aG=aG+24
Z=bF
aH=aH+16
bx=bG
goto at
}
aK=bH
ac=bF
ad=aE
bI=aF
goto O
am:bv=aC
aD=X
aE=q
aF=T
goto ar
an:base.MemoryCopy(m,Y,q,P)
goto ao
ap:cS= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[cS].(func(*base.Module,int32))(m,q)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto aq
as: *_u8(a,uint32(c)+40)=uint8(aB)
aY=5
b3=0
am=aD
Q=A
B=aE
b4=aF
goto U
au:cW= *_i32(a,uint32(aI))
cX=int32(*_u8(a,uint32(cW)+16))
aJ=cX
goto av
aw:aa=8
goto ax
ay:bB=int32(*_u8(a,uint32(aH)))
if bB!=0{bC=bB
goto aA
}
goto az
aB:bD= -3
goto aC
P:b0=0
b1=A
b2=5
goto T
R:c0= *_i32(a,uint32(af))
e=c0+8
goto S
m:j=i+1
if uint32(ae)<=uint32(j){d=r
goto f
}
if bM!=10{d=r
goto f
}
ag=aL+bK
bN=j
aD:c3=int32(*_u8(a,uint32(ag+8)))
if c3!=10{goto p
}
c4= *_i32(a,uint32(ag))
if c4+8!=e{goto p
}
if r!=0{goto aE
}
c6= *(*int32)(unsafe.Add(a,_consts[164]))
bO=m.T0[c6].(func(*base.Module,int32,int32)int32)(m,ae,16)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if bO==0{goto h
}
ah=bO
aF:aM= *_i32(a,uint32(e))
c8= *_i32(a,uint32(e)+4)
aN=ah+i<<4
bP= *_i32(a,uint32(e)+8)
*_i32(a,uint32(aN)+8)=bP
*_i32(a,uint32(aN)+4)=c8
*_i32(a,uint32(aN))=aM
if bP&65280==0{d=ah
goto f
}
c9= *_i32(a,uint32(aM))
*_i32(a,uint32(aM))=c9+1
d=ah
f:da= *_i32(a,uint32(c)+44)
bR=da+bL
bS=int32(*_u8(a,uint32(bR)+16))
switch bS-3{case 0:bV=4
goto q
case 1,3,4:k=d
l=j
n=v
goto b
case 2:goto aG
case 5:goto aH
default:}
switch bS-251{case 0:goto aI
default:k=d
l=j
n=v
goto b
case 2:goto r
}
aJ:d=r
goto f
p:bQ=bN+1
if ae!=bQ{ag=ag+24
bN=bQ
goto aD
}
goto aJ
aE:c5=int32(*_u8(a,uint32(r+i<<4)+8))
if c5==0{ah=r
goto aF
}
d=r
goto f
r:dm=int32(*_u8(a,uint32(e)+8))
if dm==6{aV=e
aW=d
goto j
}
if d!=0{goto aK
}
dn= *_i32(a,uint32(c)+36)
do= *(*int32)(unsafe.Add(a,_consts[164]))
bZ=m.T0[do].(func(*base.Module,int32,int32)int32)(m,dn,16)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if bZ==0{goto h
}
ak=bZ
aL:aR= *_i32(a,uint32(e))
dq= *_i32(a,uint32(e)+4)
al=ak+i<<4
aS= *_i32(a,uint32(e)+8)
*_i32(a,uint32(al)+8)=aS
*_i32(a,uint32(al)+4)=dq
*_i32(a,uint32(al))=aR
if aS&65280==0{aT=aS
E=ak
goto s
}
dr= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=dr+1
ds=int32(*_u8(a,uint32(al)+8))
aT=ds
E=ak
s:aU=E+i<<4
if aT&255==6{aV=aU
aW=E
goto j
}
dt=Fn13648(m,aU)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt!=0{aV=aU
aW=E
goto j
}
cl=l1
cm=l2
cn=l3
co=1
cp=ac
a7=E
cq=ad
cr=g
goto Z
aI:dl= *_i32(a,uint32(bR)+20)
k=d
l=j
n=(dl^-1)&1+v
goto b
q:if d!=0{goto aM
}
aQ=e
aN:dj=int32(*_u8(a,uint32(aQ)+8))
if dj==6{goto r
}
Fn13640(m,aQ)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
k=d
l=j
n=bV+v
goto b
aH:bV=8
goto q
aG:ai=v+8
db=int32(*_u8(a,uint32(e)+8))
if db==5{k=d
l=j
n=ai
goto b
}
if d!=0{goto aO
}
dd= *_i32(a,uint32(c)+36)
de= *(*int32)(unsafe.Add(a,_consts[164]))
bT=m.T0[de].(func(*base.Module,int32,int32)int32)(m,dd,16)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if bT==0{goto h
}
aj=bT
aP:aO= *_i32(a,uint32(e))
dg= *_i32(a,uint32(e)+4)
aP=aj+i<<4
bU= *_i32(a,uint32(e)+8)
*_i32(a,uint32(aP)+8)=bU
*_i32(a,uint32(aP)+4)=dg
*_i32(a,uint32(aP))=aO
if bU&65280==0{k=aj
l=j
n=ai
goto b
}
dh= *_i32(a,uint32(aO))
*_i32(a,uint32(aO))=dh+1
k=aj
l=j
n=ai
goto b
aO:dc=int32(*_u8(a,uint32(d+i<<4)+8))
if dc==0{aj=d
goto aP
}
k=d
l=j
n=ai
goto b
aM:bW=d+i<<4
di=int32(*_u8(a,uint32(bW)+8))
if di!=0{goto aQ
}
bX=e
aR:aQ=bX
goto aN
aQ:bX=bW
goto aR
j:dv= *_i32(a,uint32(aV))
dw= *_i32(a,uint32(dv)+16)
k=aW
l=j
n=dw+(v+8)
goto b
aK:bY=int32(*_u8(a,uint32(d+i<<4)+8))
if bY==0{ak=d
goto aL
}
aT=bY
E=d
goto s
V:b9=b3
aZ=am
a0=B
goto o
ai:base.MemoryCopy(m,an,B,R)
goto aj
ak:dD= *(*int32)(unsafe.Add(a,_consts[159]))
m.T0[dD].(func(*base.Module,int32))(m,B)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto al
ag:ca=a0+9
cb=0
ao=cb
ap=Q
b=aZ
F=cb
aS:cc= *_i32(a,uint32(c)+44)
a1=cc+ao
dG=int32(*_u8(a,uint32(a1+8)))
if dG==10{goto aT
}
a2=a1
aU:if Q!=0{goto aV
}
aW:h=a2
aX:dJ=int32(*_u8(a,uint32(a2)+8))
if dJ==0{goto t
}
dK=int32(*_u8(a,uint32(h)+8))
if dK!=1{goto t
}
cd=ca+int32(uint32(F)>>3)
dL=int32(*_u8(a,uint32(cd)))
dM=int32(int64(dL)|int64(int32(1)<<(uint(F&7)%32)))
*_u8(a,uint32(cd))=uint8(dM)
o=b
c:cj=F+1
dY= *_i32(a,uint32(c)+36)
if uint32(cj)<uint32(dY){ao=ao+24
ap=ap+16
b=o
F=cj
goto aS
}
ck=o
goto ah
aT:dH= *_i32(a,uint32(a1))
a2=dH+8
goto aU
aV:dI=int32(*_u8(a,uint32(ap+8)))
if dI!=0{h=ap
goto aX
}
goto aW
t:ce=ao+cc
cf=int32(*_u8(a,uint32(ce+16)))
switch cf-1{case 0:goto aY
case 1,3,5,6:goto aZ
case 2:goto a0
case 4:goto a1
case 7:goto a2
default:}
switch cf-251{case 0:goto a3
default:case 2:goto g
}
aZ:ci=ca+int32(uint32(F)>>3)
dW=int32(*_u8(a,uint32(ci)))
dX=int32(int64(dW)|int64(int32(1)<<(uint(F&7)%32)))
*_u8(a,uint32(ci))=uint8(dX)
o=b
goto c
g:dR= *_i32(a,uint32(h))
aq= *_i32(a,uint32(dR)+16)
p=base.I64_extend_i32_u(aq)
if uint64(p)<=250{goto a4
}
if uint64(p)<=65535{goto a5
}
if uint64(p)<=16777215{goto a6
}
*_i64(a,uint32(b)+1)=p
dU=254
*_u8(a,uint32(b))=uint8(dU)
S=b+9
k:if aq!=0{goto a7
}
a8:o=S+aq
goto c
a3:cg=ce+20
ch= *_i32(a,uint32(cg))
if ch&1!=0{goto a9
}
eB=0
*_u8(a,uint32(b))=uint8(eB)
o=b+1
goto c
aY:dQ=int32(*_u8(a,uint32(h)+8))
if dQ==6{goto g
}
eA= *_i64(a,uint32(h))
*_u8(a,uint32(b))=uint8(eA)
o=b+1
goto c
a0:dP=int32(*_u8(a,uint32(h)+8))
if dP==6{goto g
}
et= *_i64(a,uint32(h))
*_u8(a,uint32(b))=uint8(et)
eu= *_i64(a,uint32(h))
ev=int64(uint64(eu)>>8)
*_u8(a,uint32(b)+1)=uint8(ev)
ew= *_i64(a,uint32(h))
ex=int64(uint64(ew)>>16)
*_u8(a,uint32(b)+2)=uint8(ex)
ey= *_i64(a,uint32(h))
ez=int64(uint64(ey)>>24)
*_u8(a,uint32(b)+3)=uint8(ez)
o=b+4
goto c
a2:dO=int32(*_u8(a,uint32(h)+8))
if dO==6{goto g
}
es= *_i64(a,uint32(h))
*_i64(a,uint32(b))=es
o=b+8
goto c
a1:Fn13642(m,h)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
er= *_i64(a,uint32(h))
*_i64(a,uint32(b))=er
o=b+8
goto c
a9: *_i32(a,uint32(cg))=ch& -2
o=b
goto c
a4: *_u8(a,uint32(b))=uint8(p)
S=b+1
goto k
a5: *_u8(a,uint32(b)+1)=uint8(p)
dS=252
*_u8(a,uint32(b))=uint8(dS)
eC=int64(uint64(p)>>8)
*_u8(a,uint32(b)+2)=uint8(eC)
S=b+3
goto k
a6: *_u8(a,uint32(b)+1)=uint8(p)
dT=253
*_u8(a,uint32(b))=uint8(dT)
eD=int64(uint64(p)>>16)
*_u8(a,uint32(b)+3)=uint8(eD)
eE=int64(uint64(p)>>8)
*_u8(a,uint32(b)+2)=uint8(eE)
S=b+4
goto k
a7:dV= *_i32(a,uint32(h))
base.MemoryCopy(m,S,dV+20,aq)
goto a8
aa:a8=a7
cs=0
ba:Fn13803(m,a8)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
ct=cs+1
d1= *_i32(a,uint32(c)+36)
if uint32(ct)<uint32(d1){a8=a8+16
cs=ct
goto ba
}
goto n
goto n
}
func Fn16985(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aX,aY,aZ,b,F,G,a0,a1,H,l,a2,a3,I,a4,u,v int32
var a5,a6,a7,J,a8,a9,ba,bb,bc,w,bd,be,bf,K,bg,bh int32
var bi,L,bj,bk,bl,bm,bn,bo,bp,bq,N,br,O,bs,bt,bu int32
var P,bv,x,Q,bw,bx,by,bz,bA,R,bB,r,S,bC,bD,T int32
var bE,bF,U,bG,V,bH,bI,bJ,bK,bL,bM,y,bN,W,bO,bP int32
var X,bQ,bR,bS,bT,Y,bU,bV,bW,bX,bY,bZ,b0,z,b1,b2 int32
var k,p,Z,A,b3,q,b4,aa,b5,b6,ab,b7,d,b8,b9,ca int32
var ac,cb,c,cc,cd,ce,ad,cf,e,cg,ch,ci,B,cj,ck,cl int32
var cm,cn,co,ae,cp,cq,cr,n,cs,ct,cu,af,cv,s,cw,ag int32
var cx,cy,ah,cz,cA,cB,cC,cD,cE,ai,cF,cG,cH,aj,ak,cI int32
var cJ,cK,cL,cM,o,cN,cO,cP,t,cQ,cR,cS,cT,cU,cV,cW int32
var cX,cY,cZ,c0,c1,al,c2,c3,c4,c5,c6,C,am,c7,c8,an int32
var c9,da,db,dc,dd,de,ao,df,dg,dh,ap,di,aq,dj,dk,dl int32
var ar,dm,as,dn,do,at,dp,au,dq,dr,ds,dt,av,du,dv,dw int32
var dx,dy,dz,dA,dB,aw,dC,dD,dE,dF,dG,dH,dI,dJ,ax,dK int32
var dL,ay,dM,az,aA,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,aB int32
var dX,dY,dZ,d0,d1,d2,aC,d3,d4,d5,aD,d6,d7,d8,D,aE int32
var d9,ea,aF,E,eb,ec,aG,ed,aH,ee,ef,eg,aI,eh,ei,ej int32
var ek,el,aJ,aK,aL,g,h,i,em,en,eo,f int32
var j,aM,aN,aO,aP,aQ,aR,aS,ep,aT,eq,aU,aV,aW,er,es int64
var et,eu int64
aX=m.G0
aY=m.G4
if aX-aY<65536{goto o
}
aZ=m.G0
b=aZ-112
m.G0=b
F= *_i32(a,uint32(l0)+2596)
*_i32(a,uint32(b)+12)=0
G= *_i32(a,uint32(l0)+12)
a0= *_i32(a,uint32(G)+116)
a1=int32(*_u8(a,uint32(a0)+40))
if a1&8!=0{goto f
}
H= *_i32(a,uint32(G))
if H<772{goto f
}
if H==65536{goto f
}
l=0
a2= *_i32(a,uint32(l0)+4)
a3=Fn16340(m,l0)
a=m.M
I=a3&255
if uint32(I)<=14{goto p
}
u=l
q:v=Fn18082(m,u)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if v<=0{goto r
}
a9= *_i32(a,uint32(l0)+uint32(_consts[165]))
if a9!=0{goto h
}
ba= *_i32(a,uint32(l0)+952)
if ba!=0{goto h
}
bb= *_i32(a,uint32(l0)+1896)
L=bb
s:bj=Fn16559(m,l0,L)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{f=l
goto c
}
bl= *_i32(a,uint32(l0)+4)
bm= *_i32(a,uint32(bl))
bn=Fn19282(m,bm,b+12,4,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn<=0{goto t
}
O= *_i32(a,uint32(l0)+1896)
bs= *_i32(a,uint32(b)+12)
*_i32(a,uint32(O)+752)=bs
j= *_i64(a,uint32(l0)+uint32(_consts[166]))
aM=56
aN=65280
aO=40
aP=16711680
aQ=24
aR=4278190080
aS=8
*_i64(a,uint32(b)+16)=j<<(uint(aM)%64)|j&aN<<(uint(aO)%64)|(j&aP<<(uint(aQ)%64)|j&aR<<(uint(aS)%64))|(int64(uint64(j)>>(uint(aS)%64))&aR|int64(uint64(j)>>(uint(aQ)%64))&aP|(int64(uint64(j)>>(uint(aO)%64))&aN|int64(uint64(j)>>(uint(aM)%64))))
bt=Fn16643(m,l0,u,l0+1208,24124760,10,b+16,8,O+72,v)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{f=l
goto c
}
P= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(P)+4)=v
ep=Fn19039(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i64(a,uint32(P)+696)=ep
x= *_i32(a,uint32(l0)+1896)
aT= *_i64(a,uint32(x)+696)
eq= *_i64(a,uint32(x)+688)
aU=aT+eq
if uint64(aU)<uint64(aT){goto u
}
aV=aU
v: *_i64(a,uint32(x)+704)=aV
Q= *_i32(a,uint32(l0)+1896)
bw= *_i32(a,uint32(l0)+908)
if bw!=0{goto w
}
U=Q
x:bG= *_i32(a,uint32(l0)+uint32(_consts[167]))
*_i32(a,uint32(U)+756)=bG
f:V= *_i32(a,uint32(F)+636)
if V==0{goto i
}
bH= *_i32(a,uint32(l0)+32)
bI= *_i32(a,uint32(F)+644)
bJ=m.T0[V].(func(*base.Module,int32,int32)int32)(m,bH,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=0{goto i
}
Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9123781,4604,8512730)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
f=y
c:m.G0=b+112
return f
o:base.Wasm_trap_unreachable()
for{}
p:a4= *_i32(a,uint32(a2+I<<2)+840)
u=a4
goto q
a:return 0
r:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9123781,4536,8512730)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
J=0
Fn16899(m,l0,80,786691,J,J)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
f=l
goto c
h:bc= *_i32(a,uint32(l0)+1896)
w=Fn16557(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if w==0{goto y
}
bh= *_i32(a,uint32(l0)+1896)
Fn16556(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l0)+1896)=w
L=w
goto s
y:Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9123781,4550,8512730)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
K=0
Fn16899(m,l0,80,524308,K,K)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
f=l
goto c
t:Fn17928(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17929(m,9123781,4565,8512730)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
N=0
Fn16899(m,l0,80,786691,N,N)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
f=l
goto c
u:aV= -1
goto v
w:bx= *_i32(a,uint32(Q)+760)
Fn18829(m,bx,9123781,4591)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l0)+908)
bA= *_i32(a,uint32(l0)+912)
R=Fn18843(m,bz,bA,9123781,4592)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
r= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(r)+760)=R
if R!=0{bF= *_i32(a,uint32(l0)+912)
*_i32(a,uint32(r)+764)=bF
U=r
goto x
}
S=0
*_i32(a,uint32(r)+764)=S
Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9123781,4595,8512730)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
T=0
Fn16899(m,l0,80,524303,T,T)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
f=S
goto c
i:W= *_i32(a,uint32(l0)+12)
bO= *_i32(a,uint32(W)+116)
bP=int32(*_u8(a,uint32(bO)+40))
if bP&8!=0{goto e
}
X= *_i32(a,uint32(W))
if X<772{goto e
}
if X==65536{goto e
}
aW= *_i64(a,uint32(l0)+2008)
if aW&16384==0{goto z
}
A:bR= *_i32(a,uint32(b)+12)
bS=Fn16988(m,l0,l1,bR,b+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{goto B
}
Y= *_i32(a,uint32(l0)+1896)
bU= *_i32(a,uint32(Y)+584)
bV=Fn18872(m,l1,Y+588,bU)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!=0{goto C
}
D:Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9123781,4492,8512922)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
z=0
Fn16899(m,l0,80,786691,z,z)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
f=z
goto c
d:Fn18829(m,h,9123781,4474)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn18030(m,i)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
Fn16625(m,g)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
f=0
goto c
j:aL=0
g=A
h=aL
i=aL
goto d
E:Fn18829(m,d,9123781,4474)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
Fn18030(m,c)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
Fn16625(m,e)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
el= *_i32(a,uint32(l0)+uint32(_consts[165]))
*_i32(a,uint32(l0)+uint32(_consts[165]))=el+1
eu= *_i64(a,uint32(l0)+uint32(_consts[166]))
*_i64(a,uint32(l0)+uint32(_consts[166]))=eu+1
aJ=2
aK= *_i32(a,uint32(l0)+2136)
if aK<=0{f=aJ
goto c
}
*_i32(a,uint32(l0)+2136)=aK-1
f=aJ
goto c
F:Fn17928(m)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn17929(m,9123781,4468,8512693)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
aI=0
Fn16899(m,l0,80,786691,aI,aI)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
g=e
h=d
i=c
goto d
k:D=1
aE= *_i32(a,uint32(l0)+12)
d9= *_i32(a,uint32(aE)+116)
ea=int32(*_u8(a,uint32(d9)+40))
if ea&8!=0{f=D
goto c
}
aF= *_i32(a,uint32(aE))
if aF<772{f=D
goto c
}
if aF==65536{f=D
goto c
}
E=0
eb=Fn16753(m,l0,l1,8192,E,E)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if eb==0{f=E
goto c
}
aG=1
ed= *_i32(a,uint32(l0)+uint32(_consts[165]))
*_i32(a,uint32(l0)+uint32(_consts[165]))=ed+aG
et= *_i64(a,uint32(l0)+uint32(_consts[166]))
*_i64(a,uint32(l0)+uint32(_consts[166]))=et+1
aH= *_i32(a,uint32(l0)+2136)
if 0<aH{goto G
}
H:Fn16478(m,l0,2)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
f=aG
goto c
e:b2= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(l0)+2596)
p= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(l0)+32)
A=0
b3= *_i32(a,uint32(l0)+1896)
q=Fn16350(m,b3,A)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if q<65281{goto I
}
aa=0
J:if aa==0{goto K
}
d=Fn18826(m,q,9123781,4304)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if d==0{goto L
}
c=Fn18029(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if c==0{goto M
}
e=Fn16621(m,k)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if e==0{goto N
}
*_i32(a,uint32(b)+108)=d
ck= *_i32(a,uint32(l0)+1896)
cl=Fn16350(m,ck,b+108)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto O
}
*_i32(a,uint32(b)+88)=d
cq= *_i32(a,uint32(p))
cr= *_i32(a,uint32(p)+672)
n=Fn16352(m,0,b+88,q,cq,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if n==0{goto P
}
s=Fn16350(m,n,0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if s<=q{goto Q
}
ag=0
R:if ag==0{goto S
}
*_i32(a,uint32(b)+108)=d
cB=Fn16350(m,n,b+108)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB==0{goto T
}
Fn16556(m,n)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aj= *_i32(a,uint32(k)+368)
if aj==0{goto U
}
c4= *_i32(a,uint32(e))
c5=m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,Z,b+32,b+48,c,c4,1)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
C=c5
V:if C==0{goto W
}
if C<0{goto X
}
aq=Fn18070(m,c)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if 0<=aq{as=aq
goto l
}
Fn17928(m)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
Fn17929(m,9123781,4403,8512693)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
ar=0
Fn16899(m,l0,80,786691,ar,ar)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
g=e
h=d
i=c
goto d
z:if aW&16777216!=0{goto e
}
bQ= *_i32(a,uint32(l0)+uint32(_consts[167]))
if bQ==0{goto e
}
goto A
B:f=0
goto c
C:bX=Fn18860(m,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto k
}
goto D
I:aa=q
goto J
K:Fn17928(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn17929(m,9123781,4301,8512693)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
ab=0
Fn16899(m,l0,80,786691,ab,ab)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto j
L:Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9123781,4306,8512693)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
ac=0
Fn16899(m,l0,80,524303,ac,ac)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto j
M:Fn17928(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17929(m,9123781,4312,8512693)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
ad=0
Fn16899(m,l0,80,524294,ad,ad)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
g=A
h=d
i=0
goto d
N:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9123781,4317,8512693)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
B=0
Fn16899(m,l0,80,524308,B,B)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
g=B
h=d
i=c
goto d
O:Fn17928(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn17929(m,9123781,4323,8512693)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
ae=0
Fn16899(m,l0,80,786691,ae,ae)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
g=e
h=d
i=c
goto d
P:Fn17928(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn17929(m,9123781,4334,8512693)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
af=0
Fn16899(m,l0,80,786691,af,af)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
g=e
h=d
i=c
goto d
Q:ag=s
goto R
S:Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17929(m,9123781,4341,8512693)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
ah=0
Fn16899(m,l0,80,786691,ah,ah)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn16556(m,n)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
g=e
h=d
i=c
goto d
T:Fn17928(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17929(m,9123781,4347,8512693)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
ai=0
Fn16899(m,l0,80,786691,ai,ai)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn16556(m,n)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
g=e
h=d
i=c
goto d
m:Fn18829(m,d,9123781,aD)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn18030(m,c)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
Fn16625(m,e)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto k
l:dn=Fn16988(m,l0,l1,b2,b+16)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn==0{g=e
h=d
i=c
goto d
}
at=b+28
if at==0{goto Y
}
dp= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(at))=dp
au=1
Z:if au==0{goto b
}
dq=Fn18872(m,l1,b+32,16)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq==0{goto b
}
ds=Fn18872(m,l1,b+48,as)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds==0{goto b
}
av=s+32
du=Fn18856(m,l1,av,b+104)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du==0{goto b
}
dw= *_i32(a,uint32(b)+104)
dx=Fn18036(m,c,dw,b+84,d,s)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx==0{goto b
}
dz= *_i32(a,uint32(b)+84)
dA=Fn18855(m,l1,dz,b+100)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA==0{goto b
}
aw= *_i32(a,uint32(b)+104)
dC= *_i32(a,uint32(b)+100)
if aw!=dC{goto b
}
dD= *_i32(a,uint32(b)+84)
dE=Fn18039(m,c,aw+dD,b+80)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if dE==0{goto b
}
dG= *_i32(a,uint32(b)+80)
dH=Fn18855(m,l1,dG,b+100)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH==0{goto b
}
dJ= *_i32(a,uint32(b)+100)
ax= *_i32(a,uint32(b)+84)
dK= *_i32(a,uint32(b)+104)
if dJ!=ax+dK{goto b
}
dL= *_i32(a,uint32(b)+80)
if av<dL+ax{goto b
}
ay=b+24
if ay==0{goto aa
}
dM= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(ay))=dM
az=1
ab:if az==0{goto b
}
aA= *_i32(a,uint32(b)+28)
dN= *_i32(a,uint32(l0)+172)
dO= *_i32(a,uint32(dN)+4)
dP= *_i32(a,uint32(b)+24)
dQ=Fn16623(m,e,aA+dO,dP-aA)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if dQ==0{goto b
}
dS=Fn18856(m,l1,64,b+96)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS==0{goto b
}
dU= *_i32(a,uint32(b)+96)
dV=Fn16624(m,e,dU,b+76)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV==0{goto b
}
aB= *_i32(a,uint32(b)+76)
if 64<uint32(aB){goto b
}
dX=Fn18855(m,l1,aB,b+92)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX==0{goto b
}
dZ= *_i32(a,uint32(b)+96)
d0= *_i32(a,uint32(b)+92)
if dZ==d0{goto ac
}
b:Fn17928(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Fn17929(m,9123781,4462,8512693)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
aC=0
Fn16899(m,l0,80,786691,aC,aC)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
g=e
h=d
i=c
goto d
U:ak= *_i32(a,uint32(k)+364)
if ak!=0{goto ad
}
cL= *_i32(a,uint32(p))
cM= *_i32(a,uint32(p)+672)
o=Fn18049(m,cL,9323543,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if o==0{goto ae
}
if o==0{goto af
}
cP= *_i32(a,uint32(o)+12)
t=cP
ag:if t<0{goto g
}
cQ= *_i32(a,uint32(p))
cR=Fn19282(m,cQ,b+48,t,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR<=0{goto g
}
cT= *_i32(a,uint32(k)+360)
cU=Fn18041(m,c,o,cT+32,b+48)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU==0{goto g
}
cW= *_i32(a,uint32(k)+360)
cX=Fn16622(m,e,cW)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX!=0{goto ah
}
g:Fn18028(m,o)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17928(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn17929(m,9123781,4425,8512693)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
al=0
Fn16899(m,l0,80,786691,al,al)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
g=e
h=d
i=c
goto d
ad:cI= *_i32(a,uint32(e)+4)
cJ=m.T0[ak].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,Z,b+32,b+48,c,cI,1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
C=cJ
goto V
ae:Fn16898(m,l0,80)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
g=e
h=d
i=c
goto d
ah:Fn18028(m,o)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
er= *_i64(a,uint32(k)+352)
*_i64(a,uint32(b)+40)=er
es= *_i64(a,uint32(k)+344)
*_i64(a,uint32(b)+32)=es
as=t
goto l
af:t=0
goto ag
W:am= *_i32(a,uint32(l0)+12)
c7= *_i32(a,uint32(am)+116)
c8=int32(*_u8(a,uint32(c7)+40))
if c8&8!=0{goto n
}
an= *_i32(a,uint32(am))
if an<772{goto n
}
if an!=65536{goto E
}
n:c9=Fn18870(m,l1,0,4)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9==0{goto ai
}
db=Fn18870(m,l1,0,2)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db!=0{aD=4392
goto m
}
ai:Fn17928(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn17929(m,9123781,4389,8512693)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
ao=0
Fn16899(m,l0,80,786691,ao,ao)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
g=e
h=d
i=c
goto d
X:Fn17928(m)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn17929(m,9123781,4398,8512693)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
ap=0
Fn16899(m,l0,80,234,ap,ap)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
g=e
h=d
i=c
goto d
ac:d4=Fn18860(m,l1)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4==0{goto F
}
aD=4474
goto m
Y:au=0
goto Z
aa:az=0
goto ab
G: *_i32(a,uint32(l0)+2136)=aH-1
goto H
}
func Fn17057(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var u,bo,bp,bq,q,br,bs,K,az,c,d,L,N,aA,aB,k int32
var b,n,aC,aD,aE,bt,bu,v,bv,bw,bx,by,o,bz,aF,O int32
var p,bA,aG,bB,bC,bD,bE,P,Q,bF,bG,y,bH,aH,bI,r int32
var z,A,aI,aJ,R,bJ,bK,bL,bM,bN,S,aK,aL,aM,aN,bO int32
var bP,bQ,bR,bS,bT,aO,bU,bV,T,bW,t,bX,bY,B,U,C int32
var V,W,bZ,b0,b1,b2,b3,b4,e,X,b5,aP,b6,b7,Y,b8 int32
var b9,D,aQ,Z,aa,ab,ac,ca,cb,cc,E,cd,ce,cf,cg,ch int32
var ci,cj,ck,cl,aR,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw int32
var cx,cy,cz,cA,cB,cC,cD,aS,cE,cF,cG,cH,cI,f,cJ,aT int32
var aU,aV,ad,ae,aW,aX,aY,cK,cL,cM,cN,cO,cP,cQ,l,cR int32
var cS,cT,cU,cV,cW,aZ,a0,af,cX,cY,cZ,c0,a1,a2,a3,ag int32
var c1,c2,c3,c4,ah,c5,c6,s,c7,c8,c9,da,db,dc,a4,a5 int32
var ai,dd,de,df,dg,a6,a7,a8,aj,dh,di,dj,dk,ak,dl,al int32
var dm,dn,do,a9,dp,dq,dr,ds,am,ba,bb,dt,du,an,dv,dw int32
var dx,bc,dy,dz,dA,ao,dB,dC,dD,bd,ap,dE,dF,dG,dH,be int32
var dI,dJ,dK,dL,aq,bf,bg,dM,dN,dO,dP,dQ,dR,dS,dT,bh int32
var dU,dV,ar,dW,bi,dX,dY,as,at,w,dZ,bj,bk,d0,d1,bl int32
var g,h,i,j,F,G,H,I,J,au,x,av,aw,ax,ay,d2 int32
var d3,d4,d5,d6,d7,bm,bn int32
_,_,_,_,_,_,_,_,_,_,_,_,_=br,bw,bO,bQ,bS,bU,bZ,b1,b3,b8,cw,cG,d0
u=0
bo=m.G0
bp=m.G4
if bo-bp<65536{goto y
}
bq=m.G0
q=bq-368
m.G0=q
*_i32(a,uint32(q)+216)=0
if 129<=l4{goto z
}
K= *_i32(a,uint32(l1))
*_i32(a,uint32(q)+236)=K
if l2<=0{au=l1
x=q
av=1
aw=u
ax=u
ay=u
goto o
}
if l5!=0{goto A
}
az=0
B:c=l0
d=l1
L=l2
N=l3
aA=l4
aB=l5
k=l6
b=q
n=K
aC=u
aD=l2+K
aE=l4+1
bt=az
bu=q+208
C:v=Fn17043(m,b+236,b+228,b+224,b+220,L)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if v&128!=0{goto D
}
by= *_i32(a,uint32(b)+236)
o=by-n
bz= *_i32(a,uint32(d))
aF=n-bz+N
O= *_i32(a,uint32(b)+220)
p= *_i32(a,uint32(b)+224)
if v!=33{goto E
}
*_i32(a,uint32(b)+188)=9612513
*_i32(a,uint32(b)+184)=o
*_i32(a,uint32(b)+180)=aA
*_i32(a,uint32(b)+176)=aF
bD=Fn17239(m,b+240,128,8634841,b+176)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD<=0{goto i
}
F:if c==0{goto G
}
Q=0
bF=Fn17205(m,c,79,Q,b+240)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF<=0{goto H
}
r=c
z=Q
A=Q
I:aI=1
aJ=0
R=Fn17205(m,r,81,aJ,aJ)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn17205(m,r,79,0,b+240)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK<=0{B=r
U=z
C=R
V=aI
W=A
goto p
}
bM=Fn17205(m,r,80,bt,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM<=0{B=r
U=z
C=R
V=aI
W=A
goto p
}
S=r
aK=z
aL=R
aM=A
J:aN=192
if O&aN==aN{goto K
}
if O&128!=0{goto L
}
if O&64!=0{goto M
}
if 31<=p{goto N
}
if p&-9==258{goto O
}
T=p
P:if 30<uint32(T){t=9524458
goto e
}
bW= *_i32(a,uint32(T<<2)+uint32(_consts[168]))
t=bW
e: *_i32(a,uint32(b)+96)=t
bX=Fn17237(m,S,8604138,b+96)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
B=S
U=aK
C=aL
V=base.B2i32(bX<=0)
W=aM
p:if 0<=C{goto Q
}
R:if W!=0{goto S
}
T:b3=Fn17198(m,U)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
e=0
if V!=0{goto q
}
X=L-o
if v&32!=0{goto U
}
cd= *_i32(a,uint32(b)+220)
if cd!=0{goto V
}
cj= *_i32(a,uint32(b)+224)
switch cj-1{case 0:goto W
case 1:goto X
default:case 3:goto Y
case 5:goto Z
case 9:goto aa
case 11,17,18,19,21,22,23,25:goto ab
case 29:goto d
}
if k==0{goto d
}
dp= *_i32(a,uint32(b)+228)
if dp<=0{goto d
}
dq=Fn17210(m,c,9843598,1)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq<=0{goto b
}
ds= *_i32(a,uint32(b)+236)
am= *_i32(a,uint32(b)+228)
if k<am{goto ac
}
ba=am
ad:if k== -1{goto ae
}
bb=ba
af:dt=Fn17194(m,c,ds,bb,6)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if dt<=0{goto b
}
r:dS= *_i32(a,uint32(b)+236)
dT= *_i32(a,uint32(b)+228)
bh=dS+dT
*_i32(a,uint32(b)+236)=bh
dU= *_i32(a,uint32(b)+224)
dV= *_i32(a,uint32(b)+220)
if dU|dV!=0{w=bh
goto f
}
g=d
h=b
i=2
j=e
c:F=g
G=h
H=i
I=0
J=j
j:au=F
x=G
av=H
aw=I
ax=0
ay=J
o:d2= *_i32(a,uint32(x)+216)
Fn17014(m,d2)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn17052(m,ay)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Fn17052(m,aw)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn17052(m,ax)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
d7= *_i32(a,uint32(x)+236)
*_i32(a,uint32(au))=d7
bm=x
bn=av
ag:m.G0=bm+368
return bn
y:base.Wasm_trap_unreachable()
for{}
z:br=Fn17213(m,l0,9776508)
a=m.M
bs=m.ExcPending
if bs==0{bm=q
bn=u
goto ag
}
a:return 0
A:az=l4
goto B
s:d0=Fn17198(m,bk)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
bl=0
g=d
h=b
i=bl
j=bl
goto c
i:bk=0
goto s
q:g=d
h=b
i=0
j=e
goto c
b:g=d
h=b
i=0
j=e
goto c
ah:g=d
h=b
i=1
j=e
goto c
D:bw=Fn17213(m,c,9756769)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
g=d
h=b
i=0
j=aC
goto c
E:bA= *_i32(a,uint32(b)+228)
if v&32!=0{goto ai
}
aG=9613381
aj: *_i32(a,uint32(bu))=aG
*_i32(a,uint32(b)+204)=bA
*_i32(a,uint32(b)+200)=o
*_i32(a,uint32(b)+196)=aA
*_i32(a,uint32(b)+192)=aF
bB=Fn17239(m,b+240,128,8618969,b+192)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if 0<bB{goto F
}
goto i
ai:aG=9612513
goto aj
G:P=0
S=P
aK=P
aL= -1
aM=P
goto J
H:y=Fn17197(m,24127220)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if y==0{goto i
}
aH=Fn17220(m,y,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if aH==0{bk=y
goto s
}
r=aH
z=y
A=1
goto I
K: *_i32(a,uint32(b)+112)=p
bO=Fn17239(m,b+240,128,9607411,b+112)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
t=b+240
goto e
L: *_i32(a,uint32(b)+160)=p
bQ=Fn17239(m,b+240,128,9165780,b+160)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
t=b+240
goto e
M: *_i32(a,uint32(b)+144)=p
bS=Fn17239(m,b+240,128,9165792,b+144)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
t=b+240
goto e
N: *_i32(a,uint32(b)+128)=p
aO=128
bU=Fn17239(m,b+240,aO,9342873,b+aO)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
t=b+240
goto e
O:T=p&10
goto P
Q:bZ=Fn17205(m,B,80,C,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto R
S:b1=Fn17221(m,B)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto T
f:dZ= *_i32(a,uint32(b)+228)
bj=X-dZ
if 0<bj{L=bj
n=w
aC=e
goto C
}
goto ah
ak:ar=D
al:dW= *_i32(a,uint32(d))
bi=Fn17057(m,c,b+236,aD-ar,N+ar-dW,aE,aB,k)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
switch bi{case 0:g=d
h=b
i=bi
j=e
goto c
default:case 2:goto am
}
as= *_i32(a,uint32(b)+236)
if uint32(as)<uint32(aD){ar=as
goto al
}
at=as
an: *_i32(a,uint32(b)+228)=at-aP
w=at
goto f
U:b5= *_i32(a,uint32(b)+228)
aP= *_i32(a,uint32(b)+236)
b6=Fn17210(m,c,9843598,1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6<=0{goto q
}
Y= *_i32(a,uint32(b)+228)
if X<Y{goto ao
}
D= *_i32(a,uint32(b)+236)
if base.B2i32(Y==0)&base.B2i32(v==33)!=0{goto ak
}
aQ=b5+aP
if uint32(aQ)<=uint32(D){w=D
goto f
}
aa=Y
ac=D
Z=aa
ab=ac
ap:ca= *_i32(a,uint32(d))
cb=Fn17057(m,c,b+236,Z,N+ab-ca,aE,aB,k)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==0{goto b
}
E= *_i32(a,uint32(b)+236)
if uint32(E)<uint32(aQ){aa=Z+ab-E
ac=E
Z=aa
ab=ac
goto ap
}
w=E
goto f
ao: *_i32(a,uint32(b)+80)=X
b8=Fn17237(m,c,9764036,b+80)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
g=d
h=b
i=0
j=e
goto c
V:ce= *_i32(a,uint32(b)+236)
cf= *_i32(a,uint32(b)+228)
*_i32(a,uint32(b)+236)=ce+cf
cg=Fn17210(m,c,9843598,1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg<=0{goto b
}
ci= *_i32(a,uint32(b)+236)
w=ci
goto f
g:g=d
h=b
i=0
j=f
goto c
d:dQ=Fn17210(m,c,9843598,1)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if dQ<=0{goto b
}
goto r
h:Fn17052(m,f)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto d
k:if k==0{goto aq
}
dJ=Fn17210(m,c,9843598,1)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ<=0{goto g
}
dL= *_i32(a,uint32(b)+232)
aq= *_i32(a,uint32(f))
if k<aq{goto ar
}
bf=aq
as:if k== -1{goto at
}
bg=bf
au:dM=Fn17194(m,c,dL,bg,6)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM<=0{goto g
}
Fn17052(m,f)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto r
t:F=d
G=b
H=0
I=l
J=e
goto j
l:au=d
x=b
av=ao
aw=0
ax=s
ay=e
goto o
u:ao=0
goto l
v:dz=Fn17213(m,c,9165802)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz<=0{goto b
}
goto d
av:an=a9
aw:dv=int32(*_u8(a,uint32(n+o+an)))
*_i32(a,uint32(b))=dv
dw=Fn17237(m,c,9176511,b)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if dw<=0{goto ax
}
bc=an+1
dy= *_i32(a,uint32(b)+228)
if bc<dy{an=bc
goto aw
}
goto v
m:dm=Fn17213(m,c,9165893)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm<=0{goto b
}
do= *_i32(a,uint32(b)+228)
if do<=0{goto v
}
a9=0
goto av
n:if al==0{goto d
}
goto m
aa: *_i32(a,uint32(b)+232)=n
c6= *_i32(a,uint32(b)+228)
s=Fn17080(m,0,b+232,c6+o,24126152)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if s!=0{goto ay
}
dj=Fn17213(m,c,9315805)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj<=0{goto b
}
ak=1
w:Fn17052(m,s)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
al=ak
goto n
X: *_i32(a,uint32(b)+232)=n
cQ= *_i32(a,uint32(b)+228)
l=Fn17110(m,b+232,cQ+o)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if l!=0{goto az
}
c3=Fn17213(m,c,9232956)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3<=0{goto b
}
ah=1
x:Fn17052(m,l)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
al=ah
goto n
Y: *_i32(a,uint32(b)+232)=n
cI= *_i32(a,uint32(b)+228)
f=Fn17106(m,0,b+232,cI+o)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if f==0{goto h
}
aT= *_i32(a,uint32(f))
if aT<=0{goto h
}
aU= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+232)=aU
aV=aT
ad=aU
aA:ae=int32(*_u8(a,uint32(ad)))
if uint32(ae)<=31{goto aB
}
if 126<uint32(ae&255){goto k
}
aC:aX=1
aY=aV-aX
if aY!=0{aV=aY
ad=ad+aX
goto aA
}
cK=Fn17210(m,c,9362624,1)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK<=0{goto g
}
cM= *_i32(a,uint32(b)+232)
cN= *_i32(a,uint32(f))
cO=Fn17210(m,c,cM,cN)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO<=0{goto g
}
goto h
W:cA= *_i32(a,uint32(b)+228)
if cA!=1{goto aD
}
aS=0
aE:cE= *_i32(a,uint32(b)+236)
cF=int32(*_u8(a,uint32(cE)))
*_i32(a,uint32(b)+16)=cF
cG=Fn17237(m,c,8444654,b+16)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
al=aS
goto n
Z: *_i32(a,uint32(b)+232)=n
cq= *_i32(a,uint32(b)+228)
cr=Fn17012(m,b+216,b+232,cq+o)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr!=0{goto aF
}
cy=Fn17213(m,c,9197294)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy<=0{goto b
}
goto m
ab:ck=Fn17210(m,c,9362624,1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck<=0{goto b
}
aR= *_i32(a,uint32(b)+228)
if aR<=0{goto d
}
cm= *_i32(a,uint32(b)+236)
cn=Fn17210(m,c,cm,aR)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(b)+228)
if cn!=cp{goto b
}
goto d
aF:ct=Fn17210(m,c,9362624,1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct<=0{goto b
}
cv= *_i32(a,uint32(b)+216)
cw=Fn17011(m,c,cv)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto d
aD:cB=Fn17213(m,c,9252530)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB<=0{goto b
}
cD= *_i32(a,uint32(b)+228)
if cD<=0{goto m
}
aS=1
goto aE
aB:aW=ae&255
if 13<uint32(aW){goto k
}
if int32(1)<<(uint(aW)%32)&9728!=0{goto aC
}
goto k
az:cS=Fn17210(m,c,9362624,1)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if cS<=0{goto t
}
cU= *_i32(a,uint32(l)+4)
if cU==258{goto aG
}
aH:aZ= *_i32(a,uint32(l))
if 0<aZ{goto aI
}
a3=aZ
aJ:ag=0
if a3!=0{ah=ag
goto x
}
c1=Fn17210(m,c,9432390,2)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1<=0{F=d
G=b
H=ag
I=l
J=e
goto j
}
ah=ag
goto x
aG:cV=Fn17210(m,c,9510599,1)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV<=0{goto t
}
goto aH
aI:a0=0
af=a0
aK:cX= *_i32(a,uint32(l)+8)
cY=int32(*_u8(a,uint32(cX+af)))
*_i32(a,uint32(b)+48)=cY
cZ=Fn17237(m,c,9176511,b+48)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ<=0{F=d
G=b
H=a0
I=l
J=e
goto j
}
a1=af+1
a2= *_i32(a,uint32(l))
if a1<a2{af=a1
goto aK
}
a3=a2
goto aJ
ay:c8=Fn17210(m,c,9362624,1)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8<=0{goto u
}
da= *_i32(a,uint32(s)+4)
if da==266{goto aL
}
aM:a4= *_i32(a,uint32(s))
if 0<a4{goto aN
}
a8=a4
aO:aj=0
if a8!=0{ak=aj
goto w
}
dh=Fn17210(m,c,9432390,2)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh<=0{ao=aj
goto l
}
ak=aj
goto w
aL:db=Fn17210(m,c,9510599,1)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db<=0{goto u
}
goto aM
aN:a5=0
ai=a5
aP:dd= *_i32(a,uint32(s)+8)
de=int32(*_u8(a,uint32(dd+ai)))
*_i32(a,uint32(b)+64)=de
df=Fn17237(m,c,9176511,b- -64)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df<=0{ao=a5
goto l
}
a6=ai+1
a7= *_i32(a,uint32(s))
if a6<a7{ai=a6
goto aP
}
a8=a7
goto aO
ac:ba=k
goto ad
ae:bb=am
goto af
ax:g=d
h=b
i=a9
j=e
goto c
aq:dB=Fn17210(m,c,9362109,11)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if dB<=0{goto g
}
dD= *_i32(a,uint32(f))
if dD<=0{goto h
}
bd=0
ap=bd
aQ:dE= *_i32(a,uint32(b)+232)
dF=int32(*_u8(a,uint32(dE+ap)))
*_i32(a,uint32(b)+32)=dF
dG=Fn17237(m,c,9176511,b+32)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if dG<=0{goto aR
}
be=ap+1
dI= *_i32(a,uint32(f))
if be<dI{ap=be
goto aQ
}
goto h
aR:g=d
h=b
i=bd
j=f
goto c
ar:bf=k
goto as
at:bg=aq
goto au
am:dY= *_i32(a,uint32(b)+236)
at=dY
goto an
}
func Fn17528(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Y,bp,bq,br,J,K,bs,ax,bt,B,bu,bv,bw,Z,bx,by int32
var bz,bA,ay,bB,bC,bD,bE,bF,az,bG,aA,bH,aa,bI,ab,bJ int32
var t,bK,bL,bM,bN,bO,L,bP,C,bQ,bR,bS,bT,ac,bU,bV int32
var ad,bW,bX,bY,bZ,b0,aB,aC,b1,aD,u,b2,b,b3,b4,b5 int32
var b6,b7,aE,b8,aF,b9,f,ca,aG,D,N,cb,cc,cd,c,n int32
var ce,E,cf,cg,ae,ch,ci,cj,ck,af,cl,g,cm,cn,co,cp int32
var aH,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
var cF,aI,O,aJ,cG,cH,cI,ag,cJ,P,Q,cK,cL,cM,cN,R int32
var cO,cP,cQ,cR,ah,cS,S,cT,h,cU,cV,aK,cW,cX,cY,aL int32
var cZ,c0,d,c1,v,c2,c3,c4,ai,c5,c6,aM,T,c7,i,c8 int32
var c9,aN,da,db,dc,dd,aO,de,df,aP,dg,dh,k,di,dj,aQ int32
var dk,dl,dm,dn,aR,do,U,aS,aj,aT,dp,dq,dr,ds,dt,ak int32
var du,dv,dw,dx,dy,F,dz,dA,dB,l,dC,dD,aU,dE,dF,dG int32
var dH,aV,dI,V,aW,al,aX,dJ,dK,dL,dM,dN,dO,aY,am,dP int32
var dQ,dR,dS,dT,G,H,dU,dV,aZ,dW,dX,a0,dY,dZ,d0,a1 int32
var d1,a2,a3,a4,a5,d2,d3,an,ao,d4,d5,d6,d7,a6,d8,a7 int32
var d9,ea,o,p,q,r,eb,ec,ed,ee,ap,aq,ef,w,W,eg int32
var eh,ei,a8,ej,a9,ek,el,em,en,eo,ep,eq,er,es,X,et int32
var eu,ev,ar,ew,x,ex,y,ba,ey,ez,eA,eB,eC,eD,bb,eE int32
var as,eF,eG,bc,eH,eI,eJ,bd,eK,at,eL,be,bf,I,eM,eN int32
var eO,bg,eP,bh,eQ,eR,eS,eT,eU,bi,eV,e,eW,s,eX,eY int32
var au,eZ,e0,bj,e1,bk,e2,e3,e4,e5,av,e6,e7,e8,bl,e9 int32
var fa,fb,fc,fd,aw,fe,bm,ff,fg,fh,bn,fi,fj,bo,fk,fl int32
var fm,z,A,j int32
_,_,_=bB,bK,eI
Y=0
bp=m.G0
bq=m.G4
if bp-bq<65536{goto A
}
br=m.G0
J=br-16
m.G0=J
K=Fn17525(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if K==0{goto B
}
ax= *_i32(a,uint32(K))
if ax==0{goto p
}
bt=int32(*_u8(a,uint32(ax)+12))
if bt&32==0{goto p
}
B=Fn17222(m,l1,1025)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if B==0{goto C
}
by=Fn17205(m,B,3,0,J+12)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(B)+28)
*_i32(a,uint32(B)+28)=bA|512
ay=0
bB=Fn17205(m,B,130,ay,ay)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(K))
bE= *_i32(a,uint32(J)+12)
Fn17053(m,bD,bE,by)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
az= *_i32(a,uint32(K))
bG= *_i32(a,uint32(az)+12)
*_i32(a,uint32(az)+12)=bG& -33
p:aA=1
bH= *_i32(a,uint32(l0))
aa=Fn19065(m,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
switch aa-21{case 0,5:j=aA
goto b
case 1:goto D
case 2:goto E
case 3:goto q
case 4:goto F
default:}
if aa==786{j=aA
goto b
}
if aa!=1059{goto q
}
ab=0
bJ=m.G0
t=bJ-16
m.G0=t
bK=Fn17205(m,l1,129,ab,t+12)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(t)+12)
bN= *_i32(a,uint32(bM)+4)
if bN==0{goto G
}
bO= *_i32(a,uint32(t)+12)
L=Fn18077(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if L<=0{ac=ab
goto r
}
C=Fn18826(m,L,9120591,1379)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if C==0{ac=ab
goto r
}
bR= *_i32(a,uint32(t)+12)
bS=Fn18045(m,bR,16,L,C)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if 0<bS{goto H
}
ac=C
r:Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9120591,1383,8803226)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
ad=0
Fn17930(m,46,185,ad,ad)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aB=ad
aC=ac
I:Fn18829(m,aC,9120591,1392)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aD=aB
J:m.G0=t+16
j=aD
b:m.G0=J+16
return j
A:base.Wasm_trap_unreachable()
for{}
a:return 0
B:j=0
goto b
C:Fn17928(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn17929(m,9133598,226,8803580)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Z=0
Fn17930(m,46,105,Z,Z)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
j=Z
goto b
E:x=0
ex=m.G0
y=ex-16
m.G0=y
*_i32(a,uint32(y)+12)=x
ba=Fn17222(m,l1,522)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
ez= *_i32(a,uint32(l0))
eA=Fn19065(m,ez)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if eA!=23{goto K
}
as= *_i32(a,uint32(l0)+4)
if as==0{A=x
goto e
}
if ba==0{goto L
}
eI=Fn17205(m,ba,129,0,y+12)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
bd= *_i32(a,uint32(y)+12)
if bd==0{goto M
}
eK= *_i32(a,uint32(bd))
at=eK
N:if at==0{goto O
}
eL= *_i32(a,uint32(at)+16)
be=eL
P:if be&33554432==0{goto s
}
bf= *_i32(a,uint32(as)+16)
if bf!=0{bh=bf
goto t
}
I=Fn19435(m)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if I!=0{goto Q
}
R: *_i32(a,uint32(as)+16)=I
if I!=0{bh=I
goto t
}
Fn17928(m)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
Fn17929(m,9120591,1346,8803259)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
bg=0
Fn17930(m,46,524303,bg,bg)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
A=x
e:m.G0=y+16
j=A
goto b
q:Fn17928(m)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
Fn17929(m,9133598,259,8803580)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ar=0
Fn17930(m,46,156,ar,ar)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
j=ar
goto b
F:aq=0
ef=m.G0
w=ef-80
m.G0=w
W=Fn17984(m)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if W==0{goto S
}
a9= *_i32(a,uint32(l0)+4)
ek= *_i32(a,uint32(a9)+4)
el=Fn17532(m,W,l1,ek)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el==0{X=aq
goto j
}
en=Fn17994(m,W,w+16,w+12)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en<=0{X=aq
goto j
}
ep= *_i32(a,uint32(a9)+12)
eq= *_i32(a,uint32(w)+12)
er=Fn17049(m,ep,w+16,eq)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
X=base.B2i32(er!=0)
j:Fn17985(m,W)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
m.G0=w+80
j=X
goto b
D:u=0
b2=m.G0
b=b2-96
m.G0=b
b3= *_i32(a,uint32(l0))
b4=Fn19065(m,b3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=22{goto T
}
aF= *_i32(a,uint32(l0)+4)
if aF==0{f=Y
goto u
}
b9= *_i32(a,uint32(aF)+20)
f=b9
u:if f==0{goto U
}
ca= *_i32(a,uint32(f))
aG=ca
V:if 0<aG{goto W
}
X:d9= *_i32(a,uint32(l0)+4)
ea= *_i32(a,uint32(d9)+8)
*_i32(a,uint32(ea)+8)=0
ap=1
v:m.G0=b+96
j=ap
goto b
G:aD=1
goto J
H:bX= *_i32(a,uint32(l0)+4)
bY= *_i32(a,uint32(bX)+20)
bZ=Fn17049(m,bY,C,L)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aB=base.B2i32(bZ!=0)
aC=C
goto I
T:Fn17928(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn17929(m,9132289,30,9056823)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aE=0
Fn17930(m,46,108,aE,aE)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
f=Y
goto u
c:Fn18829(m,p,9132289,1174)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn17985(m,n)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
Fn18622(m,q)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
Fn18644(m,r)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ap=0
goto v
d:p=0
q=o
r=u
goto c
U:aG= -1
goto V
W:D=Y
Y:N=0
if f==N{c=N
goto k
}
if D<0{c=N
goto k
}
cb= *_i32(a,uint32(f))
if cb<=D{c=N
goto k
}
cc= *_i32(a,uint32(f)+4)
cd= *_i32(a,uint32(cc+D<<2))
c=cd
k: *_i32(a,uint32(b)+92)=0
n=Fn17984(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if l0!=0{goto Z
}
E=0
aa:if n==0{goto ab
}
ci= *_i32(a,uint32(c)+32)
if ci==0{goto ac
}
g=0
cm= *_i32(a,uint32(c)+8)
cn=Fn17532(m,n,l1,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{o=g
goto d
}
cp= *_i32(a,uint32(c)+40)
if cp!=0{goto ad
}
ae:cs= *_i32(a,uint32(c)+12)
ct=Fn19452(m,cs)
a=m.M
if 0<=ct{goto af
}
O= *_i32(a,uint32(c)+40)
if O!=0{goto ag
}
if E==0{goto ah
}
cR= *_i32(a,uint32(E))
ah=cR
ai:cS= *_i32(a,uint32(c)+32)
S=Fn18600(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(b)+16)=S
if S==0{o=g
goto d
}
h=Fn18826(m,S,9132289,1131)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if h==0{p=0
q=g
r=u
goto c
}
cV= *_i32(a,uint32(c)+32)
aK=Fn17562(m,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if aK!=0{goto aj
}
dU= *_i32(a,uint32(c)+32)
if E==0{goto ak
}
dV= *_i32(a,uint32(E)+4)
aZ=dV
al:dW=Fn18604(m,n,h,b+16,dU,ah,aZ)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW!=0{goto am
}
Fn17928(m)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
Fn17929(m,9132289,1163,8750296)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
a1=0
Fn17930(m,46,139,a1,a1)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
w:p=h
q=g
r=u
goto c
Z:E=l0+8
goto aa
ab:Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9132289,1067,8750296)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ae=0
Fn17930(m,46,524334,ae,ae)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ap=ae
goto v
ac:Fn17928(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn17929(m,9132289,1072,8750296)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
af=0
Fn17930(m,46,133,af,af)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
o=af
goto d
ad:aH=0
cq=Fn17556(m,c,aH)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq==0{p=aH
q=g
r=u
goto c
}
goto ae
l:Fn18829(m,0,9132289,1174)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Fn17985(m,n)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn18622(m,ao)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn18644(m,an)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
a6=D+1
if f==0{goto an
}
d8= *_i32(a,uint32(f))
a7=d8
ao:if a6<a7{D=a6
goto Y
}
goto X
af:cu=Fn17994(m,n,b+16,b+92)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu==0{o=g
goto d
}
cw= *_i32(a,uint32(b)+92)
cx=Fn17545(m,c,51,4,b+16,cw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{o=g
goto d
}
cz= *_i32(a,uint32(l0)+4)
cA= *_i32(a,uint32(cz)+8)
cB= *_i32(a,uint32(cA))
cC=Fn17545(m,c,50,6,cB,-1)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC<=0{o=g
goto d
}
cE=Fn17557(m,c)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE==0{o=g
goto d
}
aI=0
an=aI
ao=aI
goto l
ag: *_i32(a,uint32(c)+40)=0
aJ=b+16
cG=Fn17994(m,n,aJ,b+92)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG==0{goto ap
}
cI= *_i32(a,uint32(c)+32)
ag=Fn18600(m,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(b)+12)=ag
P=0
if ag==P{R=P
goto m
}
Q=Fn18826(m,ag,9132289,1114)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if Q==0{R=P
goto m
}
cL= *_i32(a,uint32(b)+92)
cM=Fn18650(m,O,Q,b+12,aJ,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if 0<cM{goto aq
}
R=Q
m:p=R
q=O
r=u
goto c
aq:cO= *_i32(a,uint32(c)+20)
cP= *_i32(a,uint32(b)+12)
Fn17053(m,cO,Q,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
an=P
ao=O
goto l
ap:R=0
goto m
ah:ah=0
goto ai
x:d2= *_i32(a,uint32(c)+20)
Fn17053(m,d2,h,a4)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
an=a3
ao=a5
goto l
ar:a2= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+16)=a2
a3=v
a4=a2
a5=d
goto x
aj:if l2==0{goto as
}
c0= *_i32(a,uint32(c)+32)
d=Fn18625(m,c0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if d==0{goto w
}
v=Fn18645(m,ah,aK,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if v==0{goto at
}
c3=Fn18649(m,d,v,16384)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==1{goto au
}
av:p=h
q=d
r=v
goto c
as:Fn17928(m)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn17929(m,9132289,1138,8750296)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
aL=0
Fn17930(m,46,127,aL,aL)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto w
at:p=h
q=d
r=u
goto c
au: *_i32(a,uint32(b)+12)=S
ai=b+12
c5= *_i32(a,uint32(v)+56)
if c5==0{goto aw
}
c6= *_i32(a,uint32(v)+36)
aM=base.B2i32(c6!=0)
ax:T=0
c7=m.G0
i=c7-1040
m.G0=i
if aM==T{goto ay
}
aO=0
de=Fn17205(m,l2,128,aO,aO)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de<0{H=T
goto g
}
az:aP=Fn17207(m,l2,i,1024)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if 0<aP{goto aA
}
aB:dB=m.G0
l=dB-32
m.G0=l
if d==0{goto aC
}
dF= *_i32(a,uint32(d))
if dF!=16384{goto aD
}
V= *_i32(a,uint32(d)+20)
aW= *_i32(a,uint32(V)+8)
if aW!=0{goto aE
}
al=9844351
aF:aX= *_i32(a,uint32(V)+40)
if aX==0{goto aG
}
dN= *_i32(a,uint32(d)+24)
if h!=0{goto aH
}
aY=0
aI:am=m.T0[aX].(func(*base.Module,int32,int32,int32,int32)int32)(m,dN,h,ai,aY)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if 0<am{G=am
goto h
}
Fn17928(m)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
Fn17929(m,9131334,963,8803184)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(V)+4)
*_i32(a,uint32(l)+20)=al
*_i32(a,uint32(l)+16)=dS
Fn17930(m,6,234,8608876,l+16)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
G=am
h:m.G0=l+32
H=G
g:m.G0=i+1040
if H==1{goto ar
}
goto av
aw:aM=0
goto ax
ay: *_i32(a,uint32(i)+1036)=0
c8=Fn17563(m,l2,i+1036,i)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8!=1{H=T
goto g
}
aN= *_i32(a,uint32(i)+1036)
da= *_i32(a,uint32(i))
db=Fn18650(m,d,h,ai,aN,da)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn18829(m,aN,9132289,998)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
H=db
goto g
aA:dh=m.G0
k=dh-32
m.G0=k
if d==0{goto aJ
}
dl= *_i32(a,uint32(d))
if dl!=16384{goto aK
}
U= *_i32(a,uint32(d)+20)
aS= *_i32(a,uint32(U)+8)
if aS!=0{goto aL
}
aj=9844351
aM:aT= *_i32(a,uint32(U)+36)
if aT==0{goto aN
}
dt= *_i32(a,uint32(d)+24)
ak=m.T0[aT].(func(*base.Module,int32,int32,int32)int32)(m,dt,i,aP)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if 0<ak{F=ak
goto i
}
Fn17928(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn17929(m,9131334,930,8896006)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx= *_i32(a,uint32(U)+4)
*_i32(a,uint32(k)+20)=aj
*_i32(a,uint32(k)+16)=dx
Fn17930(m,6,234,8608981,k+16)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
F=ak
i:m.G0=k+32
if F!=1{H=T
goto g
}
dz=Fn17216(m,l2)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz==0{goto az
}
goto aB
aJ:Fn17928(m)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn17929(m,9131334,911,8896006)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
aQ=0
Fn17930(m,6,786690,aQ,aQ)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
F= -1
goto i
aK:Fn17928(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn17929(m,9131334,916,8896006)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
aR=0
Fn17930(m,6,151,aR,aR)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
F= -1
goto i
aL:aj=aS
goto aM
aN:Fn17928(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn17929(m,9131334,923,8896006)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(U)+4)
*_i32(a,uint32(k)+4)=aj
*_i32(a,uint32(k))=dr
Fn17930(m,6,237,8608981,k)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
F= -2
goto i
aC:Fn17928(m)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
Fn17929(m,9131334,943,8803184)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
aU=0
Fn17930(m,6,786690,aU,aU)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
G= -1
goto h
aD:Fn17928(m)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn17929(m,9131334,948,8803184)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
aV=0
Fn17930(m,6,151,aV,aV)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
G= -1
goto h
aE:al=aW
goto aF
aG:Fn17928(m)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
Fn17929(m,9131334,955,8803184)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL= *_i32(a,uint32(V)+4)
*_i32(a,uint32(l)+4)=al
*_i32(a,uint32(l))=dL
Fn17930(m,6,237,8608876,l)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
G= -2
goto h
aH:dO= *_i32(a,uint32(ai))
aY=dO
goto aI
ak:aZ=0
goto al
am:a0=0
dY= *_i32(a,uint32(b)+16)
a3=a0
a4=dY
a5=a0
goto x
an:a7= -1
goto ao
S:Fn17928(m)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
Fn17929(m,9132876,72,8802913)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
a8=0
Fn17930(m,46,524294,a8,a8)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
X=aq
goto j
K:Fn17928(m)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
Fn17929(m,9120591,64,9053873)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
bb=0
Fn17930(m,46,107,bb,bb)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
A=x
goto e
L:Fn17928(m)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn17929(m,9120591,1329,8803259)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
bc=0
Fn17930(m,46,105,bc,bc)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
A=x
goto e
s:e= *_i32(a,uint32(l0)+4)
eW= *_i32(a,uint32(e))
if 3<eW{goto n
}
s= *_i32(a,uint32(e)+4)
if s==0{goto o
}
eX= *_i32(a,uint32(s))
eY=Fn19452(m,eX)
a=m.M
if 0<eY{goto aO
}
aP:e4= *_i32(a,uint32(s)+4)
e5=Fn19452(m,e4)
a=m.M
if e5<=0{goto o
}
av=0
aQ:e6= *_i32(a,uint32(s)+4)
e7=Fn19453(m,e6,av)
a=m.M
e8= *_i32(a,uint32(e7))
if e8!=1{goto aR
}
z=4
f: *_i32(a,uint32(e))=z
n:A=1
goto e
M:at=0
goto N
O:be=0
goto P
t:eQ= *_i32(a,uint32(y)+12)
eR=Fn18045(m,eQ,40,1,bh)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if 0<eR{goto s
}
Fn17928(m)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
Fn17929(m,9120591,1353,8803259)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
bi=0
Fn17930(m,46,111,bi,bi)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
A=x
goto e
Q: *_i32(a,uint32(I)+24)=11082
goto R
o:fb= *_i32(a,uint32(e))
if 2<fb{goto n
}
fc= *_i32(a,uint32(e)+8)
fd=Fn19452(m,fc)
a=m.M
if 0<fd{goto aS
}
aT:bo=2
fk= *_i32(a,uint32(e)+4)
if fk!=0{z=bo
goto f
}
fl= *_i32(a,uint32(e)+16)
if fl!=0{z=bo
goto f
}
fm= *_i32(a,uint32(e))
if fm==2{goto n
}
z=0
goto f
aO:au=0
aU:eZ= *_i32(a,uint32(s))
e0=Fn19453(m,eZ,au)
a=m.M
bj= *_i32(a,uint32(e0))
switch bj-3{case 0:goto aV
case 1:z=bj
goto f
default:}
y:bk=au+1
e2= *_i32(a,uint32(s))
e3=Fn19452(m,e2)
a=m.M
if bk<e3{au=bk
goto aU
}
goto aP
aV:e1= *_i32(a,uint32(e))
if 2<e1{goto y
}
*_i32(a,uint32(e))=3
goto y
aR:bl=av+1
e9= *_i32(a,uint32(s)+4)
fa=Fn19452(m,e9)
a=m.M
if bl<fa{av=bl
goto aQ
}
goto o
aW:z=3
goto f
aS:aw=0
aX:fe= *_i32(a,uint32(e)+8)
bm=Fn19453(m,fe,aw)
a=m.M
ff= *_i32(a,uint32(bm)+8)
switch ff{case 0:goto aY
default:case 3,4,5:goto aW
}
z: *_i32(a,uint32(e))=2
aZ:bn=aw+1
fi= *_i32(a,uint32(e)+8)
fj=Fn19452(m,fi)
a=m.M
if bn<fj{aw=bn
goto aX
}
goto aT
aY:fg= *_i32(a,uint32(bm)+4)
fh= *_i32(a,uint32(fg))
if fh==0{goto aZ
}
goto z
goto z
}
func Fn18323(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var a8,d,g,b,c,T,U,V,W,o,n,X,Y,Z,aa,ab int32
var ac,j,ad,ae,af,ag,ah int32
var a9,ba,bb,bc,bd,be,bf,bg,bh,k,ai,e,bi,aj,f,ak int64
var bj,al,am,bk,an,bl,ao,ap,bm,aq,ar,bn,as,at,au,av int64
var aw,bo,ax,ay,az,aA,aB,aC,aD,p,aE,i,aF,h,aG,aH int64
var q,r,aI,aJ,aK,s,t,aL,aM,aN,u,v,aO,aP,bp,aQ int64
var w,aR,x,aS,aT,aU,y,z,aV,aW,aX,A,B,aY,aZ,C int64
var D,E,l,F,a0,G,H,a1,I,J,a2,K,L,a3,N,O int64
var a4,P,Q,a5,R,S,bq,br,bs,bt,bu,bv,bw,bx,a6,a7 int64
a8=m.G0
d=a8-256
m.G0=d
g=d- -64
Fn18315(m,g,l1)
a=m.M
Fn18313(m,d,l1,g)
a=m.M
Fn18315(m,g,d)
a=m.M
Fn18313(m,d,l1,g)
a=m.M
Fn18315(m,g,d)
a=m.M
b=d+192
Fn18315(m,b,g)
a=m.M
Fn18315(m,g,b)
a=m.M
c=d+128
Fn18313(m,c,d,g)
a=m.M
Fn18315(m,g,c)
a=m.M
Fn18315(m,b,g)
a=m.M
Fn18315(m,g,b)
a=m.M
Fn18313(m,c,d,g)
a=m.M
Fn18315(m,d,c)
a=m.M
Fn18315(m,b,d)
a=m.M
Fn18315(m,d,b)
a=m.M
Fn18315(m,b,d)
a=m.M
Fn18315(m,d,b)
a=m.M
Fn18315(m,b,d)
a=m.M
Fn18315(m,d,b)
a=m.M
Fn18315(m,b,d)
a=m.M
Fn18315(m,d,b)
a=m.M
Fn18313(m,g,c,d)
a=m.M
Fn18315(m,c,g)
a=m.M
Fn18313(m,d,l1,c)
a=m.M
Fn18315(m,b,d)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18313(m,d,g,c)
a=m.M
Fn18315(m,c,d)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18313(m,g,d,c)
a=m.M
Fn18315(m,c,g)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18315(m,b,c)
a=m.M
Fn18315(m,c,b)
a=m.M
Fn18313(m,g,d,c)
a=m.M
Fn18315(m,c,g)
a=m.M
T= -110
for{U=d+192
V=d+128
Fn18315(m,U,V)
a=m.M
Fn18315(m,V,U)
a=m.M
W=T+2
if W!=0{T=W
continue
}
break
break
}
o=d- -64
n=d+128
Fn18313(m,d,o,n)
a=m.M
Fn18315(m,n,d)
a=m.M
Fn18313(m,o,l1,n)
a=m.M
Fn18315(m,n,o)
a=m.M
X= -222
for{Y=d+192
Z=d+128
Fn18315(m,Y,Z)
a=m.M
Fn18315(m,Z,Y)
a=m.M
aa=X+2
if aa!=0{X=aa
continue
}
break
break
}
ab=d- -64
ac=d+128
Fn18313(m,ab,d,ac)
a=m.M
Fn18315(m,d,ab)
a=m.M
Fn18313(m,ac,d,l1)
a=m.M
a9= *_i64(a,uint32(d)+120)
*_i64(a,uint32(l0)+56)=a9
ba= *_i64(a,uint32(d)+112)
*_i64(a,uint32(l0)+48)=ba
bb= *_i64(a,uint32(d)+104)
*_i64(a,uint32(l0)+40)=bb
bc= *_i64(a,uint32(d)+96)
*_i64(a,uint32(l0)+32)=bc
bd= *_i64(a,uint32(d)+88)
*_i64(a,uint32(l0)+24)=bd
be= *_i64(a,uint32(d)+80)
*_i64(a,uint32(l0)+16)=be
bf= *_i64(a,uint32(d)+72)
*_i64(a,uint32(l0)+8)=bf
bg= *_i64(a,uint32(d)+64)
*_i64(a,uint32(l0))=bg
bh= *_i64(a,uint32(d)+184)
k=144115188075855870
ai=bh+k
e=72057594037927935
bi= *_i64(a,uint32(d)+176)
aj=bi+k
f=56
ak=ai&e+int64(uint64(aj)>>(uint(f)%64))
bj= *_i64(a,uint32(d)+168)
al=bj+k
am=aj&e+int64(uint64(al)>>(uint(f)%64))
*_i64(a,uint32(d)+248)=ak&e+int64(uint64(am)>>(uint(f)%64))
bk= *_i64(a,uint32(d)+152)
an=bk+k
bl= *_i64(a,uint32(d)+144)
ao=bl+k
ap=an&e+int64(uint64(ao)>>(uint(f)%64))
bm= *_i64(a,uint32(d)+136)
aq=bm+k
ar=ao&e+int64(uint64(aq)>>(uint(f)%64))
*_i64(a,uint32(d)+216)=ap&e+int64(uint64(ar)>>(uint(f)%64))
bn= *_i64(a,uint32(d)+128)
as=bn+144115188075855869
at=aq&e+int64(uint64(as)>>(uint(f)%64))
*_i64(a,uint32(d)+208)=ar&e+int64(uint64(at)>>(uint(f)%64))
au=int64(uint64(ai)>>(uint(f)%64))
av=au+as&e
*_i64(a,uint32(d)+200)=at&e+int64(uint64(av)>>(uint(f)%64))
aw=int64(uint64(ak)>>(uint(f)%64))
*_i64(a,uint32(d)+192)=aw+av&e
bo= *_i64(a,uint32(d)+160)
ax=bo+au+144115188075855868
ay=al&e+int64(uint64(ax)>>(uint(f)%64))
*_i64(a,uint32(d)+240)=am&e+int64(uint64(ay)>>(uint(f)%64))
az=ax&e+int64(uint64(an)>>(uint(f)%64))+aw
*_i64(a,uint32(d)+232)=ay&e+int64(uint64(az)>>(uint(f)%64))
*_i64(a,uint32(d)+224)=az&e+int64(uint64(ap)>>(uint(f)%64))
j=d+192
aA= *_i64(a,uint32(j)+56)
aB=int64(uint64(aA)>>(uint(f)%64))
aC= *_i64(a,uint32(j))
aD=aB+aC&e
p=aD-e
aE=p&e
i=1
aF=base.I64_extend_i32_u(base.B2i32(uint64(p)<uint64(aD)))-i
h=8
aG=aF<<(uint(h)%64)|int64(uint64(p)>>(uint(f)%64))
ad=d+200
aH= *_i64(a,uint32(ad))
q=aG+(aH&e+int64(uint64(aC)>>(uint(f)%64)))
r=q-e
aI=aF+base.I64_extend_i32_u(base.B2i32(uint64(q)<uint64(aG)))+base.I64_extend_i32_u(base.B2i32(uint64(r)<uint64(q)))-i
aJ=aI<<(uint(h)%64)|int64(uint64(r)>>(uint(f)%64))
ae=d+208
aK= *_i64(a,uint32(ae))
s=aJ+(int64(uint64(aH)>>(uint(f)%64))+aK&e)
t=s-e
aL=aI>>(uint(f)%64)+base.I64_extend_i32_u(base.B2i32(uint64(s)<uint64(aJ)))+base.I64_extend_i32_u(base.B2i32(uint64(t)<uint64(s)))-i
aM=aL<<(uint(h)%64)|int64(uint64(t)>>(uint(f)%64))
af=d+216
aN= *_i64(a,uint32(af))
u=aM+(aN&e+int64(uint64(aK)>>(uint(f)%64)))
v=u-e
aO=aL>>(uint(f)%64)+base.I64_extend_i32_u(base.B2i32(uint64(u)<uint64(aM)))+base.I64_extend_i32_u(base.B2i32(uint64(v)<uint64(u)))-i
aP=aO<<(uint(h)%64)|int64(uint64(v)>>(uint(f)%64))
bp= *_i64(a,uint32(j)+32)
aQ=bp+aB
w=aP+(int64(uint64(aN)>>(uint(f)%64))+aQ&e)
aR=72057594037927934
x=w-aR
aS=aO>>(uint(f)%64)+base.I64_extend_i32_u(base.B2i32(uint64(w)<uint64(aP)))+base.I64_extend_i32_u(base.B2i32(uint64(x)<uint64(w)))-i
aT=aS<<(uint(h)%64)|int64(uint64(x)>>(uint(f)%64))
ag=d+232
aU= *_i64(a,uint32(ag))
y=aT+(int64(uint64(aQ)>>(uint(f)%64))+aU&e)
z=y-e
aV=aS>>(uint(f)%64)+base.I64_extend_i32_u(base.B2i32(uint64(y)<uint64(aT)))+base.I64_extend_i32_u(base.B2i32(uint64(z)<uint64(y)))-i
aW=aV<<(uint(h)%64)|int64(uint64(z)>>(uint(f)%64))
ah=d+240
aX= *_i64(a,uint32(ah))
A=aW+(aX&e+int64(uint64(aU)>>(uint(f)%64)))
B=A-e
aY=aV>>(uint(f)%64)+base.I64_extend_i32_u(base.B2i32(uint64(A)<uint64(aW)))+base.I64_extend_i32_u(base.B2i32(uint64(B)<uint64(A)))-i
aZ=aY<<(uint(h)%64)|int64(uint64(B)>>(uint(f)%64))
C=aZ+(aA&e+int64(uint64(aX)>>(uint(f)%64)))
D=C-e
E=(aY>>(uint(f)%64)+base.I64_extend_i32_u(base.B2i32(uint64(C)<uint64(aZ)))+base.I64_extend_i32_u(base.B2i32(uint64(D)<uint64(C))))<<(uint(h)%64)|int64(uint64(D)>>(uint(f)%64))-256
l=E&e
F=aE+l
*_i64(a,uint32(j))=F&e
a0=base.I64_extend_i32_u(base.B2i32(uint64(F)<uint64(aE)))<<(uint(h)%64)|int64(uint64(F)>>(uint(f)%64))
G=a0+r&e
H=G+l
*_i64(a,uint32(ad))=H&e
a1=(base.I64_extend_i32_u(base.B2i32(uint64(G)<uint64(a0)))+base.I64_extend_i32_u(base.B2i32(uint64(H)<uint64(G))))<<(uint(h)%64)|int64(uint64(H)>>(uint(f)%64))
I=a1+t&e
J=I+l
*_i64(a,uint32(ae))=J&e
a2=(base.I64_extend_i32_u(base.B2i32(uint64(I)<uint64(a1)))+base.I64_extend_i32_u(base.B2i32(uint64(J)<uint64(I))))<<(uint(h)%64)|int64(uint64(J)>>(uint(f)%64))
K=a2+v&e
L=K+l
*_i64(a,uint32(af))=L&e
a3=(base.I64_extend_i32_u(base.B2i32(uint64(K)<uint64(a2)))+base.I64_extend_i32_u(base.B2i32(uint64(L)<uint64(K))))<<(uint(h)%64)|int64(uint64(L)>>(uint(f)%64))
N=a3+x&e
O=N+E&aR
*_i64(a,uint32(j)+32)=O&e
a4=(base.I64_extend_i32_u(base.B2i32(uint64(N)<uint64(a3)))+base.I64_extend_i32_u(base.B2i32(uint64(O)<uint64(N))))<<(uint(h)%64)|int64(uint64(O)>>(uint(f)%64))
P=a4+z&e
Q=P+l
*_i64(a,uint32(ag))=Q&e
a5=(base.I64_extend_i32_u(base.B2i32(uint64(P)<uint64(a4)))+base.I64_extend_i32_u(base.B2i32(uint64(Q)<uint64(P))))<<(uint(h)%64)|int64(uint64(Q)>>(uint(f)%64))
R=a5+B&e
S=R+l
*_i64(a,uint32(ah))=S&e
*_i64(a,uint32(j)+56)=((base.I64_extend_i32_u(base.B2i32(uint64(R)<uint64(a5)))+base.I64_extend_i32_u(base.B2i32(uint64(S)<uint64(R))))<<(uint(h)%64)|int64(uint64(S)>>(uint(f)%64))+D+E)&e
bq= *_i64(a,uint32(d)+192)
br= *_i64(a,uint32(d)+200)
bs= *_i64(a,uint32(d)+208)
bt= *_i64(a,uint32(d)+216)
bu= *_i64(a,uint32(d)+224)
bv= *_i64(a,uint32(d)+232)
bw= *_i64(a,uint32(d)+240)
bx= *_i64(a,uint32(d)+248)
m.G0=d+256
a6=0
if bx|(bw|(bv|(bu|(bt|(bs|(bq|br))))))==a6{a7= -1
}else{a7=a6
}
return a7
}
func Fn19715(m*base.Module,l0 int32)int32{a:=m.M
var c,bM,bN,bO,b,bP,bQ,bR,bS,H,bT,bU,bV,bW,bX,bY int32
var bZ,X,b0,b1,s,I,b2,b3,J,aE,Y,b4,b5,b6,aF,b7 int32
var b8,b9,Z,aa,ca,aG,cb,aH,aI,o,ab,cc,cd,ce,cf,cg int32
var aJ,aK,ch,ci,aL,cj,ck,aM,aN,t,u,cl,aO,cm,aP,aQ int32
var cn,ac,co,cp,aR,cq,cr,ad,cs,ae,v,af,i,ct,aS,cu int32
var aT,e,ag,K,cv,cw,cx,L,ah,cy,f,cz,aU,cA,aV,aW int32
var cB,cC,aX,N,aY,O,cD,cE,cF,cG,aZ,cH,cI,a0,a1,P int32
var j,cJ,cK,l,cL,a2,a3,ai,cM,a4,Q,cN,cO,cP,cQ,aj int32
var R,ak,cR,a5,cS,cT,a6,cU,cV,al,cW,cX,cY,cZ,c0,c1 int32
var a7,p,q,S,c2,c3,T,c4,c5,g,c6,c7,a8,am,a9,an int32
var ba,c8,bb,ao,U,c9,da,db,h,dc,bc,dd,bd,ap,be,de int32
var bf,aq,df,ar,dg,dh,bg,di,dj,bh,dk,bi,w,V,dl,dm int32
var W,dn,do,bj,as,bk,at,bl,bm,bn,bo,bp,au,dp,dq,r int32
var dr,bq,ds,dt,x,du,br,dv,bs,bt,dw,dx,dy,dz,bu,bv int32
var bw,bx,by,bz,k,dA,n,dB,bA,dC,dD,dE,dF,dG,dH,av int32
var dI,dJ,bB,dK,y,bC,dL,bD,dM,dN,bE,dO,dP,dQ,bF,dR int32
var dS,dT,bG,dU,dV,dW,bH,dX,bI,dY,bJ,bK,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei int32
var ej,ek,el,bL,d,em,en,aw,eo,ax,ay,az,aA,aB,aC,aD int32
var z,A,B,C,D,E,F,G,ep,eq,er,es,et,eu,ev int32
var ew,ex,ey,ez int64
_,_=bW,d1
c=0
bM=m.G0
bN=m.G4
if bM-bN<65536{goto x
}
bO=m.G0
b=bO-48
m.G0=b
bP= *_i32(a,uint32(l0)+208)
if bP!=0{goto y
}
bR= *_i32(a,uint32(l0)+204)
bS= *_i32(a,uint32(bR))
if base.B2i32(bS==1)==0{z=c
A=c
B=c
C=c
D=c
E=c
F=c
G=c
goto c
}
H= *_i32(a,uint32(l0)+132)
if H&256!=0{goto z
}
bT= *_i32(a,uint32(l0)+144)
bU= *_i32(a,uint32(l0)+136)
bV= *_i32(a,uint32(l0)+128)
bW=Fn17932(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn19956(m,l0,24236220,b+16,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto A
}
X=H|1048576
B:b0=Fn19871(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!=0{goto C
}
s=X|64
D:I=Fn19842(m,l0,87,b+44)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if I!=0{goto E
}
aG= -1
cb= *_i32(a,uint32(b)+44)
if cb==aG{goto F
}
aH=s|128
G:aI=aG
o=aH
H:ab=Fn19842(m,l0,663,b+44)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if ab!=0{goto I
}
ck= *_i32(a,uint32(b)+44)
if ck== -1{goto J
}
aM=o|128
K:aN=bV
t=aM
L:u=Fn19842(m,l0,83,b+44)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if u!=0{goto M
}
cp= *_i32(a,uint32(b)+44)
if cp== -1{goto N
}
aR=t|128
O:ae=bU
v=aR
m:af=0
i=Fn19842(m,l0,126,b+44)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if i!=0{goto P
}
cC= *_i32(a,uint32(b)+44)
if cC== -1{goto Q
}
aX=v|128
R:N=aX
aY=af
S:O=Fn19842(m,l0,71,b+44)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if O!=0{goto T
}
cI= *_i32(a,uint32(b)+44)
if cI== -1{goto U
}
a0=N|128
V:a1=bT
P=a0
W:j=Fn19842(m,l0,82,b+44)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(b)+44)
l=Fn19842(m,l0,90,b+44)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
a2=P|128
if cK!= -1{goto X
}
a3=P
Y:if j!=0{goto Z
}
ai=a3
aa:cM= *_i32(a,uint32(b)+44)
if cM!= -1{goto ab
}
a4=ai
ac:if l!=0{goto ad
}
Q=a4
ae:cN= *_i32(a,uint32(l0)+40)
cO= *_i32(a,uint32(l0)+28)
cP=Fn19817(m,cN,cO)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!=0{p=Q
goto f
}
aj=Q|32
if l==0{goto d
}
if j==0{goto d
}
R= *_i32(a,uint32(l))
if R==0{goto d
}
ak= *_i32(a,uint32(R))
cR= *_i32(a,uint32(j))
a5=ak-cR
if a5!=0{al=a5
goto n
}
if ak!=0{goto af
}
ag:cU= *_i32(a,uint32(R)+4)
cV= *_i32(a,uint32(j)+4)
al=cU-cV
n:if al==0{goto d
}
p=aj
f:q=p|128
S=Fn19842(m,l0,85,b+44)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3= *_i32(a,uint32(b)+44)
T=Fn19842(m,l0,666,b+44)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5= *_i32(a,uint32(b)+44)
g=Fn19842(m,l0,103,b)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if g==0{goto ah
}
ai:if c3!= -1{goto aj
}
a8=p
ak:if S!=0{goto al
}
am=a8
am:if c5!= -1{goto an
}
a9=am
ao:if T!=0{goto ap
}
an=a9
aq:ba=0
*_i32(a,uint32(b))=ba
if g==ba{goto ar
}
c8= *_i32(a,uint32(g))
bb=c8
as:if bb<=0{w=an
goto g
}
at:ao= *_i32(a,uint32(b))
U=0
if g==U{h=U
goto h
}
if ao<0{h=U
goto h
}
c9= *_i32(a,uint32(g))
if c9<=ao{h=U
goto h
}
da= *_i32(a,uint32(g)+4)
db= *_i32(a,uint32(da+ao<<2))
h=db
h:dc= *_i32(a,uint32(h))
if dc==0{goto au
}
av:ap= *_i32(a,uint32(h)+4)
if ap==0{goto aw
}
be= *_i32(a,uint32(ap))
if be<=0{goto ax
}
bf= *_i32(a,uint32(ap)+8)
aq=int32(*_u8(a,uint32(bf)))
*_i32(a,uint32(h)+12)=aq
if be==1{ar=aq
goto o
}
df=int32(*_u8(a,uint32(bf)+1))
ar=df<<8|aq
o: *_i32(a,uint32(h)+12)=ar&32895
ay:dj= *_i32(a,uint32(b))
bh=dj+1
*_i32(a,uint32(b))=bh
if g==0{goto az
}
dk= *_i32(a,uint32(g))
bi=dk
aA:if bh<bi{goto at
}
w=an
g:V=Fn19842(m,l0,290,b+44)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(b)+44)
W=Fn19842(m,l0,291,b+44)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=0
if dm!= -1{goto aB
}
bj=w
aC:if V!=0{goto aD
}
as=bj
aE:if do!= -1{goto aF
}
bk=as
aG:if W!=0{goto aH
}
at=bk
aI:bl= *_i32(a,uint32(l0)+56)
if bl!=0{goto aJ
}
bp=0
aK:if bp<=0{k=at
goto i
}
au=at
aL:dp= *_i32(a,uint32(b)+44)
dq= *_i32(a,uint32(l0)+56)
r=Fn19877(m,dq,dp)
a=m.M
if r==0{goto aM
}
dr= *_i32(a,uint32(r))
bq=dr
aN:ds=Fn19065(m,bq)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds==857{goto aO
}
x=au
aP:if r==0{goto aQ
}
du= *_i32(a,uint32(r)+4)
br=base.B2i32(0<du)
aR:if br!=0{goto aS
}
aT:dz= *_i32(a,uint32(b)+44)
bu=dz+1
*_i32(a,uint32(b)+44)=bu
bv= *_i32(a,uint32(l0)+56)
if bv!=0{goto aU
}
bz=0
aV:if bu<bz{au=x
goto aL
}
k=x
i:dA=m.G0
n=dA-16
m.G0=n
dB= *_i32(a,uint32(l0)+44)
bA=Fn20001(m,dB)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i64(a,uint32(b)+8)=4294967295
*_i64(a,uint32(b))=0
dD= *_i32(a,uint32(l0)+72)
dE=Fn19065(m,dD)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=Fn19074(m,dE,n+8,n+12)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if dG!=0{goto aW
}
aX:Fn17928(m)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn17929(m,9122388,226,8499127)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
bB=0
Fn17930(m,11,144,bB,bB)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
e:m.G0=n+16
d1=Fn17933(m)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
d3= *_i32(a,uint32(l0)+204)
d4= *_i32(a,uint32(d3))
if base.B2i32(d4==1)==0{z=g
A=l
B=V
C=j
D=W
E=c
F=S
G=T
goto c
}
d5=int32(*_u8(a,uint32(l0)+133))
if d5&1!=0{goto aY
}
*_i32(a,uint32(l0)+128)=aN
*_i32(a,uint32(l0)+124)=aI
*_i32(a,uint32(l0)+132)=k|256
if k&1048576==0{goto aZ
}
a0:if k&2!=0{goto a1
}
a2: *_i32(a,uint32(l0)+140)=aY
if k&8!=0{goto a3
}
a4:d8= *_i32(a,uint32(l0)+148)
Fn17052(m,d8)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(l0)+148)=j
ea= *_i32(a,uint32(l0)+152)
Fn19566(m,ea)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
*_i32(a,uint32(l0)+152)=l
ec= *_i32(a,uint32(l0)+164)
Fn19451(m,ec,301)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(l0)+164)=S
ee= *_i32(a,uint32(l0)+168)
Fn19690(m,ee)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(l0)+168)=T
eg= *_i32(a,uint32(l0)+160)
Fn19451(m,eg,12009)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
*_i32(a,uint32(l0)+160)=g
ei= *_i32(a,uint32(l0)+172)
Fn19451(m,ei,12040)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
*_i32(a,uint32(l0)+172)=V
ek= *_i32(a,uint32(l0)+176)
Fn19620(m,ek)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
*_i32(a,uint32(l0)+176)=W
bL=1
*_i32(a,uint32(l0)+208)=bL
ey= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+96)=ey
ez= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+104)=ez
d=0
if k&128==d{z=d
A=d
B=d
C=d
D=d
E=bL
F=d
G=d
goto c
}
Fn17928(m)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn17929(m,9124769,742,8564532)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
aw=0
Fn17930(m,34,158,aw,aw)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ax=d
ay=d
az=d
aA=d
aB=aw
aC=d
aD=d
p:z=0
A=ax
B=ay
C=az
D=aA
E=aB
F=aC
G=aD
c:Fn17052(m,C)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
Fn19566(m,A)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
Fn19451(m,F,301)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn19690(m,G)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
Fn19451(m,z,12009)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
Fn19451(m,B,12040)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
Fn19620(m,D)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
m.G0=b+48
return E
x:base.Wasm_trap_unreachable()
for{}
y:bQ= *_i32(a,uint32(l0)+132)
ax=c
ay=c
az=c
aA=c
aB=int32(uint32(bQ^-1)>>7)&1
aC=c
aD=c
goto p
z:ax=c
ay=c
az=c
aA=c
aB=int32(uint32(H^-1)>>7)&1
aC=c
aD=c
goto p
a:return 0
A:X=H
goto B
C:s=X
goto D
E:b3= *_i32(a,uint32(I))
if b3!=0{goto a5
}
J=s
a6:aE= -1
Y= *_i32(a,uint32(I)+4)
if Y==0{Z=J
aa=aE
goto q
}
b4= *_i32(a,uint32(Y)+4)
if b4==258{goto a7
}
b8=Fn17001(m,Y)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Z=J
aa=b8
q:Fn17094(m,I,24350152)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aI=aa
o=Z|1
goto H
a5:J=s|16
goto a6
a7:Fn17928(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn17929(m,9124769,498,8564532)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aF=0
Fn17930(m,34,168,aF,aF)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Z=J|128
aa=aE
goto q
F:aH=s
goto G
I:if o&16!=0{goto r
}
cd=Fn19840(m,l0,85,-1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if 0<=cd{goto r
}
cf=Fn19840(m,l0,86,-1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf<0{aJ=o
goto a8
}
r:aJ=o|128
a8:aK= *_i32(a,uint32(ab))
if aK!=0{goto a9
}
aL= -1
ba:Fn19701(m,ab)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
aN=aL
t=aJ|1024
goto L
a9:ch=Fn17001(m,aK)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aL=ch
goto ba
J:aM=o
goto K
s:Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9124769,539,8564532)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
ad=0
Fn17930(m,34,169,ad,ad)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ae=ad
v=t|130
goto m
M:aO= *_i32(a,uint32(u))
if aO<=0{goto bb
}
aP= *_i32(a,uint32(u)+8)
aQ=int32(*_u8(a,uint32(aP)))
if aO!=1{goto bc
}
ac=aQ
bd:Fn17052(m,u)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if ac==0{goto s
}
ae=ac
v=t|2
goto m
bb:Fn17052(m,u)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto s
bc:cn=int32(*_u8(a,uint32(aP)+1))
ac=cn<<8|aQ
goto bd
N:aR=t
goto O
P:aS=0
*_i32(a,uint32(b)+44)=aS
if i==aS{goto be
}
cu= *_i32(a,uint32(i))
aT=cu
bf:if 0<aT{goto bg
}
aW=af
bh:Fn19451(m,i,12028)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
N=v|4
aY=aW
goto S
be:aT= -1
goto bf
bg:e=af
bi:ag= *_i32(a,uint32(b)+44)
K=0
if i==K{L=K
goto j
}
if ag<0{L=K
goto j
}
cv= *_i32(a,uint32(i))
if cv<=ag{L=K
goto j
}
cw= *_i32(a,uint32(i)+4)
cx= *_i32(a,uint32(cw+ag<<2))
L=cx
j:ah=Fn19065(m,L)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
switch ah-129{case 0:goto bj
case 1:goto bk
case 2:goto bl
case 3:goto bm
case 4:goto bn
case 5,6,7,9,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50:f=e
goto b
case 8,10:goto bo
case 51:goto bp
default:}
if ah==297{goto bq
}
if ah!=910{f=e
goto b
}
f=e|256
b:cz= *_i32(a,uint32(b)+44)
aU=cz+1
*_i32(a,uint32(b)+44)=aU
if i==0{goto br
}
cA= *_i32(a,uint32(i))
aV=cA
bs:if aU<aV{e=f
goto bi
}
aW=f
goto bh
bq:f=e|128
goto b
bn:f=e|64
goto b
bp:f=e|32
goto b
bo:f=e|16
goto b
bl:f=e|8
goto b
bm:f=e|4
goto b
bk:f=e|2
goto b
bj:f=e|1
goto b
br:aV= -1
goto bs
Q:aX=v
goto R
T:cE= *_i32(a,uint32(O))
if 0<cE{goto bt
}
aZ=c
bu:Fn17052(m,O)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
a1=aZ
P=N|8
goto W
bt:cF= *_i32(a,uint32(O)+8)
cG=int32(*_u8(a,uint32(cF)))
aZ=cG
goto bu
U:a0=N
goto V
X:a3=a2
goto Y
Z:ai=P
goto aa
ab:a4=a2
goto ac
ad:Q=ai
goto ae
d:cW=Fn19716(m,l0,l)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW!=0{goto bv
}
cY=Fn19828(m,l0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=Fn19717(m,cY,l0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if c0!=0{goto bw
}
a7=Q|8224
bx:p=a7
goto f
af:cS= *_i32(a,uint32(R)+8)
cT= *_i32(a,uint32(j)+8)
a6=Fn37983(m,cS,cT,ak)
a=m.M
if a6!=0{al=a6
goto n
}
goto ag
bv:p=aj
goto f
bw:a7=aj
goto bx
ah:c7= *_i32(a,uint32(b))
if c7!= -1{w=q
goto g
}
goto ai
aj:a8=q
goto ak
al:am=p
goto am
an:a9=q
goto ao
ap:an=am
goto aq
ar:bb= -1
goto as
aw: *_i32(a,uint32(h)+12)=32895
goto ay
by:Fn17928(m)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn17929(m,9124769,360,8694073)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
bg=0
Fn17930(m,11,143,bg,bg)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
w=q
goto g
au:bc= *_i32(a,uint32(h)+8)
if bc==0{goto bz
}
dd= *_i32(a,uint32(bc))
bd=dd
bA:if bd<=0{goto by
}
goto av
bz:bd= -1
goto bA
ax:de= *_i32(a,uint32(h)+12)
ar=de
goto o
az:bi= -1
goto aA
aB:bj=q
goto aC
aD:as=w
goto aE
aF:bk=q
goto aG
aH:at=as
goto aI
aJ:bm=Fn19452(m,bl)
a=m.M
bn=0
if bn<bm{goto bB
}
bo=bn
bC:bp=bo
goto aK
bB:bo=bm
goto bC
bD:k=x|512
goto i
aM:bq=0
goto aN
aO:x=au|4096
goto aP
aQ:br=0
goto aR
aS:if r==0{goto bE
}
dv= *_i32(a,uint32(r))
bs=dv
bF:bt=Fn19065(m,bs)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
*_i32(a,uint32(b))=bt
if bt==0{goto bG
}
dx=Fn19067(m,b,24357456,15,4,12153)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx==0{goto bD
}
goto aT
bE:bs=0
goto bF
bG:k=x|512
goto i
aU:bw=Fn19452(m,bv)
a=m.M
bx=0
if bx<bw{goto bH
}
by=bx
bI:bz=by
goto aV
bH:by=bw
goto bI
bJ: *_i32(a,uint32(b)+4)=av
y= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b))=y
switch y{case 0:goto bK
case 1,2,3:goto t
case 4:goto bL
default:}
if y==64{goto bM
}
if y!=809{goto t
}
*_i32(a,uint32(b)+8)=105
k:d0= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=d0|1
goto e
aW:av= *_i32(a,uint32(n)+12)
if av!=0{goto bJ
}
goto aX
l:dZ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=dZ|2
goto k
u:bK= *_i32(a,uint32(n)+8)
if uint32(bK-672)<3{goto l
}
if bK!=64{goto k
}
goto l
v: *_i32(a,uint32(b)+8)=bJ
goto u
t:dS=Fn19057(m,y)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bG=Fn18477(m,dS)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if bG==0{goto bN
}
bI=Fn18082(m,bG)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if bI<=0{goto e
}
bJ=bI<<2
goto v
bL: *_i32(a,uint32(b)+8)=39
goto k
bM: *_i32(a,uint32(b)+8)=63
goto l
bK:bC=Fn18383(m,av)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if bC==0{goto w
}
bD= *_i32(a,uint32(bC)+112)
if bD==0{goto w
}
dM=m.T0[bD].(func(*base.Module,int32,int32,int32)int32)(m,b,l0+72,l0+80)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM!=0{goto u
}
w:if bA!=0{goto bO
}
bP:Fn17928(m)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn17929(m,9122388,248,8499127)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bF=0
Fn17930(m,11,142,bF,bF)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto e
bO:bE=Fn18558(m,bA)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if bE!=0{bJ=bE
goto v
}
goto bP
bN:Fn17928(m)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
Fn17929(m,9122388,280,8499127)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
bH=0
Fn17930(m,11,141,bH,bH)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto e
aY:d6= *_i32(a,uint32(l0)+132)
z=g
A=l
B=V
C=j
D=W
E=int32(uint32(d6^-1)>>7)&1
F=S
G=T
goto c
aZ:d7= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+196)=d7
ew= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+188)=ew
ex= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+180)=ex
goto a0
a1: *_i32(a,uint32(l0)+136)=ae
goto a2
a3: *_i32(a,uint32(l0)+144)=a1
goto a4
}
func Fn23267(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dT,dU,dV,b,a9,Z,dW,ba,bb,bc,r,s,aq,bd,ar,be int32
var bf,P,bg,aa,bh,as,bi,bj,at,ab,bk,bl,bm,bn,bo,bp int32
var dX,bq,o,Q,au,br,bs,bt,av,bu,bv,bw,t,aw,bx,ax int32
var by,bz,R,bA,ac,bB,ay,bC,bD,az,ad,bE,bF,bG,bH,bI int32
var bJ,dY,bK,u,bL,aA,aB,bM,aC,bN,dZ,bO,bP,bQ,bR,bS int32
var bT,d0,bU,aD,bV,bW,bX,bY,bZ,aE,ae,j,g,J,S,T int32
var v,b0,U,y,b1,b2,b3,G,i,d1,d2,d3,d4,d5,aF,b4 int32
var d6,d7,h,b5,K,z,b6,b7,af,e,f,b8,d8,d9,ea,eb int32
var ec,ed,ee,ef,eg,eh,aG,ei,b9,ej,ek,el,ca,cb,cc,cd int32
var em,aH,en,k,ag,ce,cf,cg,w,aI,ch,aJ,ci,cj,V,ck int32
var ah,cl,aK,cm,cn,aL,ai,co,cp,cq,cr,cs,eo,ct,cu,p int32
var cv,cw,L,aj,ep,eq,er,W,es,cx,et,cy,eu,ev,ew,ex int32
var ey,ez,eA,eB,eC,eD,aM,aN,aO,aP,aQ,cz,cA,cB,aR,cC int32
var ak,l,X,aS,cD,cE,cF,x,aT,cG,aU,cH,cI,Y,cJ,al int32
var cK,aV,cL,cM,aW,am,cN,cO,cP,cQ,cR,eE,cS,cT,q,cU int32
var cV,N,eF,eG,aX,cW,eH,cX,cY,eI,eJ,aY,aZ,a0,a1,a2 int32
var cZ,c0,c1,a3,c2,an,c3,c4,A,B,C,c5,c6,c7,n,c8 int32
var eK,eL,eM,c9,da,db,ao,dc,eN,eO,eP,eQ,eR,eS,c,d int32
var O,ap,eT,eU,a4,dd,eV,de,D int32
var df,dg,eW,dh,eX,di,eY,eZ,dj,e0,e1,dk,e2,e3,a5,dl int64
var a6,dm,dn,e4,e5,e6,e7,e8,E,do,dp,dq,dr,ds,dt,du int64
var F,e9,dv,fa,dw,fb,fc,dx,fd,fe,dy,ff,fg,a7,dz,fh int64
var fi,fj,fk,fl,fm,fn,dA,fo,dB,fp,fq,dC,fr,fs,dD,ft int64
var dE,dF,a8,dG,dH,dI,fu,dJ,fv,dK,fw,fx,dL,fy,fz,dM int64
var fA,fB,dN,dO int64
var H,dP,dQ,dR,I,dS float64
_=eL
dT=m.G0
dU=m.G4
if dT-dU<65536{goto y
}
dV=m.G0
b=dV-112
m.G0=b
a9= *_i32(a,uint32(l2)+4)
if l3!=0{goto z
}
bt=int32(*_u8(a,uint32(l1)))
av=base.I32_extend8_s(bt)
if 0<=av{goto A
}
bu=int32(*_i8(a,uint32(l1)+1))
bv=bu&255
if 0<=bu{goto B
}
bw=int32(*_i8(a,uint32(l1)+2))
if 0<=bw{goto C
}
t=b- -64
aw=int32(*_u8(a,uint32(l1)))
bx=base.I32_extend8_s(aw)
if 0<=bx{goto D
}
ax=int32(*_i8(a,uint32(l1)+1))
if 0<=ax{goto E
}
by=ax&255
bz=int32(*_i8(a,uint32(l1)+2))
R=(bz&127|aw<<14)&2080895
if 0<=bz{goto F
}
bA=int32(*_i8(a,uint32(l1)+3))
ac=(bA&127|by<<14)&2080895
if 0<=bA{goto G
}
bB=int32(*_u8(a,uint32(l1)+4))
ay=bB|R<<14
bC=base.I32_extend8_s(bB)
if 0<=bC{goto H
}
bD=int32(*_i8(a,uint32(l1)+5))
az=bD&255|ac<<14
ad=ac|R<<7
if 0<=bD{goto I
}
bE=int32(*_i8(a,uint32(l1)+6))
bF=bE&255|ay<<14
if 0<=bE{goto J
}
bH=int32(*_i8(a,uint32(l1)+7))
bI=bH&255|az<<14
bJ=bF&2080895
if 0<=bH{goto K
}
dY=int32(*_u8(a,uint32(l1)+8))
bK=15
*_i64(a,uint32(t))=base.I64_extend_i32_u(bI<<8&532709120|(dY|bJ<<(uint(bK)%32)))|base.I64_extend_i32_u(int32(uint32(bC)>>3)&bK|ad<<4)<<32
u=9
c:dg= *_i64(a,uint32(b)+64)
if 4294967296<=uint64(dg){goto L
}
bL=base.I32_wrap_i64(dg)
M:aA=u
aB=bL
p:bM=aA
aC=aB
bN=0
N:bW=a9
bX=bM
bY=aC
bZ=bN
aE=aC
O:if uint32(aE)<=uint32(l0){goto P
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=92646
*_i32(a,uint32(b))=8713303
Fn22847(m,11,9158234,b)
a=m.M
eR=m.ExcPending
if eR!=0{goto i
}
eS=11
*_u8(a,uint32(l2)+23)=uint8(eS)
D=0
g:m.G0=b+112
return D
y:base.Wasm_trap_unreachable()
for{}
l:eT= *_i32(a,uint32(l2))
eU= *_i32(a,uint32(eT)+16)
a4=int32(*_u8(a,uint32(eU+S)))
if a4==0{D=O
goto g
}
if a4&2!=0{goto Q
}
R:D=0-O
goto g
a:O=d
ap=base.B2i32(c==0)
goto l
q:bW=a9+40
bX=bU
bY=aD
bZ=1
aE=bV+aD
goto O
r:d0=int32(*_u8(a,uint32(bR)+uint32(_consts[169])))
bU=bS
aD=bT
bV=d0
goto q
s:bU=bP
aD=bQ
bV=int32(uint32(bO-12)>>1)
goto q
S:dZ=int32(*_u8(a,uint32(l1)))
bO= -1
bP=o+1
bQ=dZ
goto s
z:Z=int32(*_i8(a,uint32(l1)+1))
if 0<=Z{goto T
}
ba=int32(*_i8(a,uint32(l1)+2))
bb=ba&255
if 0<=ba{goto U
}
bc=int32(*_i8(a,uint32(l1)+3))
if 0<=bc{goto V
}
r=l1+1
s=b- -64
aq=int32(*_u8(a,uint32(r)))
bd=base.I32_extend8_s(aq)
if 0<=bd{goto W
}
ar=int32(*_i8(a,uint32(r)+1))
if 0<=ar{goto X
}
be=ar&255
bf=int32(*_i8(a,uint32(r)+2))
P=(bf&127|aq<<14)&2080895
if 0<=bf{goto Y
}
bg=int32(*_i8(a,uint32(r)+3))
aa=(bg&127|be<<14)&2080895
if 0<=bg{goto Z
}
bh=int32(*_u8(a,uint32(r)+4))
as=bh|P<<14
bi=base.I32_extend8_s(bh)
if 0<=bi{goto aa
}
bj=int32(*_i8(a,uint32(r)+5))
at=bj&255|aa<<14
ab=aa|P<<7
if 0<=bj{goto ab
}
bk=int32(*_i8(a,uint32(r)+6))
bl=bk&255|as<<14
if 0<=bk{goto ac
}
bn=int32(*_i8(a,uint32(r)+7))
bo=bn&255|at<<14
bp=bl&2080895
if 0<=bn{goto ad
}
dX=int32(*_u8(a,uint32(r)+8))
bq=15
*_i64(a,uint32(s))=base.I64_extend_i32_u(bo<<8&532709120|(dX|bp<<(uint(bq)%32)))|base.I64_extend_i32_u(int32(uint32(bi)>>3)&bq|ab<<4)<<32
o=9
d:df= *_i64(a,uint32(b)+64)
if 4294967296<=uint64(df){goto S
}
Q=base.I32_wrap_i64(df)
au=o
t:br=au+1
bs=int32(*_u8(a,uint32(l1)))
if uint32(Q)<128{bR=Q
bS=br
bT=bs
goto r
}
bO=Q
bP=br
bQ=bs
goto s
T:dW=int32(*_u8(a,uint32(l1)))
bR=Z
bS=2
bT=dW
goto r
U:Q=Z&127<<7|bb
au=2
goto t
V:Q=bb<<7&16256|Z&127<<14|bc
au=3
goto t
W: *_i64(a,uint32(s))=base.I64_extend_i32_u(aq)
o=1
goto d
X: *_i64(a,uint32(s))=base.I64_extend_i32_u(ar)&255|base.I64_extend_i32_u(bd)&127<<7
o=2
goto d
Y: *_i64(a,uint32(s))=base.I64_extend_i32_u(P|be<<7&16256)
o=3
goto d
Z: *_i64(a,uint32(s))=base.I64_extend_i32_u(aa|P<<7)
o=4
goto d
aa: *_i64(a,uint32(s))=base.I64_extend_i32_u(as|aa<<7)|base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
o=5
goto d
ab: *_i64(a,uint32(s))=base.I64_extend_i32_u(at|as<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
o=6
goto d
ac:bm=7
*_i64(a,uint32(s))=base.I64_extend_i32_u(bl&-266354561|at<<(uint(bm)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ab)>>11))<<32
o=bm
goto d
ad: *_i64(a,uint32(s))=base.I64_extend_i32_u(bo&-266354561|bp<<7)|base.I64_extend_i32_u(int32(uint32(ab)>>4))<<32
o=8
goto d
A:bM=1
aC=bt
bN=0
goto N
B:aA=2
aB=av&127<<7|bv
goto p
C:aA=3
aB=bv<<7&16256|av&127<<14|bw
goto p
D: *_i64(a,uint32(t))=base.I64_extend_i32_u(aw)
u=1
goto c
E: *_i64(a,uint32(t))=base.I64_extend_i32_u(ax)&255|base.I64_extend_i32_u(bx)&127<<7
u=2
goto c
F: *_i64(a,uint32(t))=base.I64_extend_i32_u(R|by<<7&16256)
u=3
goto c
G: *_i64(a,uint32(t))=base.I64_extend_i32_u(ac|R<<7)
u=4
goto c
H: *_i64(a,uint32(t))=base.I64_extend_i32_u(ay|ac<<7)|base.I64_extend_i32_u(int32(uint32(R)>>18))<<32
u=5
goto c
I: *_i64(a,uint32(t))=base.I64_extend_i32_u(az|ay<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
u=6
goto c
J:bG=7
*_i64(a,uint32(t))=base.I64_extend_i32_u(bF&-266354561|az<<(uint(bG)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ad)>>11))<<32
u=bG
goto c
K: *_i64(a,uint32(t))=base.I64_extend_i32_u(bI&-266354561|bJ<<7)|base.I64_extend_i32_u(int32(uint32(ad)>>4))<<32
u=8
goto c
L:bL= -1
goto M
P:ae=l2+23
j=aE
g=bW
J=bX
S=bZ
ae:T=int32(*_u16(a,uint32(g)+16))
if T&36!=0{goto af
}
if T&8!=0{goto ag
}
if T&2!=0{goto ah
}
l=l1+J
X=int32(*_u8(a,uint32(l)))
if T&16!=0{goto ai
}
c3=1
switch X{case 0,10:n=X
goto k
default:c=X
d=c3
goto a
case 7:goto aj
}
u:eP=1
*_u8(a,uint32(l2)+26)=uint8(eP)
eQ=int32(*_i8(a,uint32(l2)+22))
D=eQ
goto g
ak: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=92808
*_i32(a,uint32(b)+16)=8713303
Fn22847(m,11,9158234,b+16)
a=m.M
eN=m.ExcPending
if eN!=0{goto i
}
eO=11
*_u8(a,uint32(ae))=uint8(eO)
D=0
goto g
k:c8=S+1
eK=int32(*_u16(a,uint32(l2)+20))
if c8==eK{goto u
}
eL=base.B2i32(uint32(n)<128)
if uint32(n)<128{goto al
}
c9=int32(uint32(n-12)>>1)
am:da=c9+j
if uint32(l0)<uint32(da){goto u
}
if uint32(n)<128{ao=1
goto m
}
if uint32(n)<16384{ao=2
goto m
}
if uint32(n)<2097152{ao=3
goto m
}
if uint32(n)<268435456{goto an
}
db=5
ao:ao=db
m:dc=ao+J
if uint32(dc)<uint32(bY){j=da
g=g+40
J=dc
S=c8
goto ae
}
goto ak
aj:C=l1+j
fu=int64(*_u8(a,uint32(C)+5))
dJ=16
fv=int64(*_u8(a,uint32(C)+4))
dK=24
fw=int64(*_u8(a,uint32(C)+1))
fx=int64(*_u8(a,uint32(C)))
dL=fw<<(uint(dJ)%64)|fx<<(uint(dK)%64)
fy=int64(*_u8(a,uint32(C)+3))
fz=int64(*_u8(a,uint32(C)+2))
dM=8
fA=int64(*_u8(a,uint32(C)+7))
fB=int64(*_u8(a,uint32(C)+6))
dN=fu<<(uint(dJ)%64)|fv<<(uint(dK)%64)|(dL|(fy|fz<<(uint(dM)%64)))<<32|fA|fB<<(uint(dM)%64)
*_i64(a,uint32(b)+64)=dN
dO=2146435072
c5=base.B2i32(dN&4503599627370495==0)|base.B2i32(dL&dO!=dO)
if c5!=0{goto ap
}
c6=1
aq: *_u16(a,uint32(b)+80)=uint16(c6)
c7=7
if c5!=0{c=c7
d=c3
goto a
}
n=c7
goto k
h:if B==0{n=A
goto k
}
c=A
d=B
goto a
ar:if base.F64_lt(H,dP)!=0{goto as
}
c4=0
at:A=G
B=c4
goto h
af:v=int32(*_u8(a,uint32(l1+J)))
if 10<=uint32(v){goto au
}
U= -1
switch v{case 0:c=v
d=U
goto a
default:case 7:goto av
}
i=l1+j
dn= *_i64(a,uint32(g))
switch v-1{case 0:goto aw
case 1:goto ax
case 2:goto ay
case 3:goto az
case 4:goto aA
case 5:goto aB
default:}
F=base.I64_extend_i32_u(v-8)
j:if F<dn{c=v
d=U
goto a
}
if F<=dn{n=v
goto k
}
c=v
d=1
goto a
au:if v==10{goto aC
}
b0=1
aD:O=b0
ap=0
goto l
aC:b0= -1
goto aD
av:y=l1+j
eW=int64(*_u8(a,uint32(y)+5))
dh=16
eX=int64(*_u8(a,uint32(y)+4))
di=24
eY=int64(*_u8(a,uint32(y)+1))
eZ=int64(*_u8(a,uint32(y)))
dj=eY<<(uint(dh)%64)|eZ<<(uint(di)%64)
e0=int64(*_u8(a,uint32(y)+3))
e1=int64(*_u8(a,uint32(y)+2))
dk=8
e2=int64(*_u8(a,uint32(y)+7))
e3=int64(*_u8(a,uint32(y)+6))
a5=eW<<(uint(dh)%64)|eX<<(uint(di)%64)|(dj|(e0|e1<<(uint(dk)%64)))<<32|e2|e3<<(uint(dk)%64)
*_i64(a,uint32(b)+64)=a5
b1=8
if a5&4503599627370495!=0{goto aE
}
b2=b1
aF:dl=2146435072
if dj&dl!=dl{goto aG
}
b3=b2
aH: *_u16(a,uint32(b)+80)=uint16(b3)
G=7
H=base.F64_reinterpret_i64(a5)
if base.F64_ne(H,H)!=0{c=G
d=U
goto a
}
if base.F64_lt(H,float64(-9.223372036854776e+18))!=0{c=G
d=U
goto a
}
if base.F64_ge(H,float64(9.223372036854776e+18))!=0{goto aI
}
a6= *_i64(a,uint32(g))
dm=base.I64_trunc_sat_f64_s(H)
if a6<dm{goto aJ
}
if dm<a6{c=G
d=U
goto a
}
dP=base.F64_convert_i64_s(a6)
if base.F64_gt(H,dP)==0{goto ar
}
c=G
d=1
goto a
aE:b2=1
goto aF
aG:b3=b1
goto aH
aI:c=G
d=1
goto a
aJ:c=G
d=1
goto a
aB:E= *_i64(a,uint32(i))
do=56
dp=65280
dq=40
dr=16711680
ds=24
dt=4278190080
du=8
F=E<<(uint(do)%64)|E&dp<<(uint(dq)%64)|(E&dr<<(uint(ds)%64)|E&dt<<(uint(du)%64))|(int64(uint64(E)>>(uint(du)%64))&dt|int64(uint64(E)>>(uint(ds)%64))&dr|(int64(uint64(E)>>(uint(dq)%64))&dp|int64(uint64(E)>>(uint(do)%64))))
goto j
aA:e5=int64(*_u8(a,uint32(i)+5))
e6=int64(*_u8(a,uint32(i)+3))
e7=int64(*_u8(a,uint32(i)+2))
e8=int64(*_u8(a,uint32(i)+4))
d6=int32(*_u8(a,uint32(i)+1))
d7=int32(*_i8(a,uint32(i)))
F=e5|(e6<<16|e7<<24|e8<<8)|base.I64_extend_i32_u(d6|d7<<8)<<32
goto j
az:aF= *_i32(a,uint32(i))
b4=8
F=base.I64_extend_i32_s(int32(uint32((aF^base.I32_rotr(aF,int32(16)))&-16711936)>>(uint(b4)%32))^base.I32_rotr(aF,b4))
goto j
ay:d3=int32(*_u8(a,uint32(i)+2))
d4=int32(*_u8(a,uint32(i)+1))
d5=int32(*_i8(a,uint32(i)))
F=base.I64_extend_i32_s(d3|(d4<<8|d5<<16))
goto j
ax:d1=int32(*_u8(a,uint32(i)+1))
d2=int32(*_i8(a,uint32(i)))
F=base.I64_extend_i32_s(d1|d2<<8)
goto j
aw:e4=int64(*_i8(a,uint32(i)))
F=e4
goto j
ag:h=int32(*_u8(a,uint32(l1+J)))
if 10<=uint32(h){goto aK
}
K= -1
switch h{case 0:c=h
d=K
goto a
default:case 7:goto aL
}
e=l1+j
f=b- -64
switch h{case 0,11:goto aM
case 1:goto aN
case 2:goto aO
case 3:goto aP
case 4:goto aQ
case 5:goto aR
case 6,7:goto aS
case 8,9:goto aT
case 10:goto aU
default:}
*_i32(a,uint32(f)+8)=e
aH=1
*_i32(a,uint32(f)+12)=int32(uint32(h-12)>>(uint(aH)%32))
en=int32(*_u16(a,uint32(h&aH<<(uint(aH)%32))+uint32(_consts[170])))
*_u16(a,uint32(f)+16)=uint16(en)
b:I= *_f64(a,uint32(g))
if base.F64_ne(I,I)!=0{goto aV
}
if base.F64_lt(I,float64(-9.223372036854776e+18))!=0{goto aW
}
if base.F64_ge(I,float64(9.223372036854776e+18))!=0{c=h
d=K
goto a
}
a8= *_i64(a,uint32(b)+64)
dG=base.I64_trunc_sat_f64_s(I)
if a8<dG{c=h
d=K
goto a
}
if dG<a8{goto aX
}
dS=base.F64_convert_i64_s(a8)
if base.F64_gt(I,dS)!=0{c=h
d=K
goto a
}
A=h
B=base.F64_lt(I,dS)
goto h
aK:if h==10{goto aY
}
b5=1
aZ:O=b5
ap=0
goto l
aY:b5= -1
goto aZ
aL:z=l1+j
e9=int64(*_u8(a,uint32(z)+5))
dv=16
fa=int64(*_u8(a,uint32(z)+4))
dw=24
fb=int64(*_u8(a,uint32(z)+1))
fc=int64(*_u8(a,uint32(z)))
dx=fb<<(uint(dv)%64)|fc<<(uint(dw)%64)
fd=int64(*_u8(a,uint32(z)+3))
fe=int64(*_u8(a,uint32(z)+2))
dy=8
ff=int64(*_u8(a,uint32(z)+7))
fg=int64(*_u8(a,uint32(z)+6))
a7=e9<<(uint(dv)%64)|fa<<(uint(dw)%64)|(dx|(fd|fe<<(uint(dy)%64)))<<32|ff|fg<<(uint(dy)%64)
*_i64(a,uint32(b)+64)=a7
dz=2146435072
b6=base.B2i32(a7&4503599627370495==0)|base.B2i32(dx&dz!=dz)
if b6!=0{goto a0
}
b7=1
a1: *_u16(a,uint32(b)+80)=uint16(b7)
af=7
if b6==0{c=af
d=K
goto a
}
dQ= *_f64(a,uint32(g))
dR=base.F64_reinterpret_i64(a7)
if base.F64_gt(dQ,dR)!=0{c=af
d=K
goto a
}
if base.F64_lt(dQ,dR)==0{n=af
goto k
}
c=af
d=1
goto a
a0:b7=8
goto a1
aT:em=4
*_u16(a,uint32(f)+16)=uint16(em)
*_i64(a,uint32(f))=base.I64_extend_i32_u(h-8)
goto b
aS:fm=int64(*_u8(a,uint32(e)+7))
fn=int64(*_u8(a,uint32(e)+5))
dA=16
fo=int64(*_u8(a,uint32(e)+4))
dB=24
fp=int64(*_u8(a,uint32(e)+1))
fq=int64(*_u8(a,uint32(e)))
dC=fp<<(uint(dA)%64)|fq<<(uint(dB)%64)
fr=int64(*_u8(a,uint32(e)+3))
fs=int64(*_u8(a,uint32(e)+2))
dD=8
ft=int64(*_u8(a,uint32(e)+6))
dE=fm|(fn<<(uint(dA)%64)|fo<<(uint(dB)%64)|(dC|(fr|fs<<(uint(dD)%64)))<<32)|ft<<(uint(dD)%64)
if h!=6{goto a2
}
cd=4
a3: *_u16(a,uint32(f)+16)=uint16(cd)
*_i64(a,uint32(f))=dE
goto b
aR:ej=int32(*_u8(a,uint32(e)+1))
ek=int32(*_i8(a,uint32(e)))
fi=int64(*_u8(a,uint32(e)+5))
fj=int64(*_u8(a,uint32(e)+4))
fk=int64(*_u8(a,uint32(e)+3))
fl=int64(*_u8(a,uint32(e)+2))
el=4
*_u16(a,uint32(f)+16)=uint16(el)
*_i64(a,uint32(f))=fi|(fk<<16|fl<<24|fj<<8)|base.I64_extend_i32_u(ej|ek<<8)<<32
goto b
aQ:aG= *_i32(a,uint32(e))
ei=4
*_u16(a,uint32(f)+16)=uint16(ei)
b9=8
*_i64(a,uint32(f))=base.I64_extend_i32_s(int32(uint32((aG^base.I32_rotr(aG,int32(16)))&-16711936)>>(uint(b9)%32))^base.I32_rotr(aG,b9))
goto b
aP:ee=int32(*_u8(a,uint32(e)+2))
ef=int32(*_u8(a,uint32(e)+1))
eg=int32(*_i8(a,uint32(e)))
eh=4
*_u16(a,uint32(f)+16)=uint16(eh)
*_i64(a,uint32(f))=base.I64_extend_i32_s(ee|(ef<<8|eg<<16))
goto b
aO:eb=int32(*_u8(a,uint32(e)+1))
ec=int32(*_i8(a,uint32(e)))
ed=4
*_u16(a,uint32(f)+16)=uint16(ed)
*_i64(a,uint32(f))=base.I64_extend_i32_s(eb|ec<<8)
goto b
aN:fh=int64(*_i8(a,uint32(e)))
ea=4
*_u16(a,uint32(f)+16)=uint16(ea)
*_i64(a,uint32(f))=fh
goto b
aM:d9=1
*_u16(a,uint32(f)+16)=uint16(d9)
goto b
aU:b8=0
*_i32(a,uint32(f)+12)=b8
d8=1025
*_u16(a,uint32(f)+16)=uint16(d8)
*_i32(a,uint32(f))=b8
goto b
a2:ca=8
if dE&4503599627370495!=0{goto a4
}
cb=ca
a5:dF=2146435072
if dC&dF!=dF{goto a6
}
cc=cb
a7:cd=cc
goto a3
a4:cb=1
goto a5
a6:cc=ca
goto a7
aV:c=h
d=1
goto a
aW:c=h
d=1
goto a
aX:c=h
d=1
goto a
ah:k=l1+J
ag=int32(*_i8(a,uint32(k)))
if 0<=ag{p=ag
goto n
}
ce=int32(*_i8(a,uint32(k)+1))
cf=ce&255
if 0<=ce{goto a8
}
cg=int32(*_i8(a,uint32(k)+2))
if 0<=cg{goto a9
}
w=b+104
aI=int32(*_u8(a,uint32(k)))
ch=base.I32_extend8_s(aI)
if 0<=ch{goto ba
}
aJ=int32(*_i8(a,uint32(k)+1))
if 0<=aJ{goto bb
}
ci=aJ&255
cj=int32(*_i8(a,uint32(k)+2))
V=(cj&127|aI<<14)&2080895
if 0<=cj{goto bc
}
ck=int32(*_i8(a,uint32(k)+3))
ah=(ck&127|ci<<14)&2080895
if 0<=ck{goto bd
}
cl=int32(*_u8(a,uint32(k)+4))
aK=cl|V<<14
cm=base.I32_extend8_s(cl)
if 0<=cm{goto be
}
cn=int32(*_i8(a,uint32(k)+5))
aL=cn&255|ah<<14
ai=ah|V<<7
if 0<=cn{goto bf
}
co=int32(*_i8(a,uint32(k)+6))
cp=co&255|aK<<14
if 0<=co{goto bg
}
cq=int32(*_i8(a,uint32(k)+7))
cr=cq&255|aL<<14
cs=cp&2080895
if 0<=cq{goto bh
}
eo=int32(*_u8(a,uint32(k)+8))
ct=15
*_i64(a,uint32(w))=base.I64_extend_i32_u(cr<<8&532709120|(eo|cs<<(uint(ct)%32)))|base.I64_extend_i32_u(int32(uint32(cm)>>3)&ct|ai<<4)<<32
e:dH= *_i64(a,uint32(b)+104)
if 4294967296<=uint64(dH){goto bi
}
cu=base.I32_wrap_i64(dH)
bj:p=cu
n:if uint32(p)<12{goto bk
}
cv=1
cw=7
if p&cv==0{c=cw
d=cv
goto a
}
L=int32(uint32(p-12)>>1)
*_i32(a,uint32(b)+76)=L
if uint32(j+L)<=uint32(l0){goto bl
}
bm: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=92727
*_i32(a,uint32(b)+48)=8713303
Fn22847(m,11,9158234,b+48)
a=m.M
eq=m.ExcPending
if eq!=0{goto i
}
er=11
*_u8(a,uint32(ae))=uint8(er)
D=0
goto g
a8:p=ag&127<<7|cf
goto n
a9:p=cf<<7&16256|ag&127<<14|cg
goto n
ba: *_i64(a,uint32(w))=base.I64_extend_i32_u(aI)
goto e
bb: *_i64(a,uint32(w))=base.I64_extend_i32_u(aJ)&255|base.I64_extend_i32_u(ch)&127<<7
goto e
bc: *_i64(a,uint32(w))=base.I64_extend_i32_u(V|ci<<7&16256)
goto e
bd: *_i64(a,uint32(w))=base.I64_extend_i32_u(ah|V<<7)
goto e
be: *_i64(a,uint32(w))=base.I64_extend_i32_u(aK|ah<<7)|base.I64_extend_i32_u(int32(uint32(V)>>18))<<32
goto e
bf: *_i64(a,uint32(w))=base.I64_extend_i32_u(aL|aK<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
goto e
bg: *_i64(a,uint32(w))=base.I64_extend_i32_u(cp&-266354561|aL<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ai)>>11))<<32
goto e
bh: *_i64(a,uint32(w))=base.I64_extend_i32_u(cr&-266354561|cs<<7)|base.I64_extend_i32_u(int32(uint32(ai)>>4))<<32
goto e
bi:cu= -1
goto bj
bk:c=p
d= -1
goto a
bn:W= *_i32(a,uint32(aj+S<<2)+20)
if W!=0{goto bo
}
eD= *_i32(a,uint32(g)+8)
aM= *_i32(a,uint32(g)+12)
if L<aM{goto bp
}
aN=aM
bq:aO=0
if aN==aO{ak=aO
goto v
}
aP=l1+j
aQ=eD
cz=aN
br:cA=int32(*_u8(a,uint32(aP)))
cB=int32(*_u8(a,uint32(aQ)))
if cA==cB{goto bs
}
ak=cA-cB
v:if ak!=0{c=cw
d=ak
goto a
}
A=p
B=L-aM
goto h
bl:aj= *_i32(a,uint32(l2))
ep=int32(*_u16(a,uint32(aj)+8))
if uint32(S)<uint32(ep){goto bn
}
goto bm
i:return 0
bo:es=2
*_u16(a,uint32(b)+80)=uint16(es)
cx=int32(*_u8(a,uint32(aj)+4))
*_u8(a,uint32(b)+82)=uint8(cx)
et= *_i32(a,uint32(aj)+12)
*_i32(a,uint32(b)+84)=et
cy=l1+j
*_i32(a,uint32(b)+72)=cy
eu=int32(*_u8(a,uint32(W)+4))
if eu==cx{goto bt
}
eB=Fn23308(m,b- -64,g,W,ae)
a=m.M
eC=m.ExcPending
if eC!=0{goto i
}
A=p
B=eB
goto h
bt:ev= *_i32(a,uint32(W)+8)
ew= *_i32(a,uint32(g)+12)
ex= *_i32(a,uint32(g)+8)
ey= *_i32(a,uint32(W)+12)
ez=m.T0[ey].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ev,L,cy,ew,ex)
a=m.M
eA=m.ExcPending
if eA!=0{goto i
}
A=p
B=ez
goto h
bp:aN=L
goto bq
bs:aR=1
cC=cz-aR
if cC!=0{aP=aP+aR
aQ=aQ+aR
cz=cC
goto br
}
ak=aO
goto v
ai:aS=base.I32_extend8_s(X)
if 0<=aS{q=X
goto o
}
cD=int32(*_i8(a,uint32(l)+1))
cE=cD&255
if 0<=cD{goto bu
}
cF=int32(*_i8(a,uint32(l)+2))
if 0<=cF{goto bv
}
x=b+104
aT=int32(*_u8(a,uint32(l)))
cG=base.I32_extend8_s(aT)
if 0<=cG{goto bw
}
aU=int32(*_i8(a,uint32(l)+1))
if 0<=aU{goto bx
}
cH=aU&255
cI=int32(*_i8(a,uint32(l)+2))
Y=(cI&127|aT<<14)&2080895
if 0<=cI{goto by
}
cJ=int32(*_i8(a,uint32(l)+3))
al=(cJ&127|cH<<14)&2080895
if 0<=cJ{goto bz
}
cK=int32(*_u8(a,uint32(l)+4))
aV=cK|Y<<14
cL=base.I32_extend8_s(cK)
if 0<=cL{goto bA
}
cM=int32(*_i8(a,uint32(l)+5))
aW=cM&255|al<<14
am=al|Y<<7
if 0<=cM{goto bB
}
cN=int32(*_i8(a,uint32(l)+6))
cO=cN&255|aV<<14
if 0<=cN{goto bC
}
cP=int32(*_i8(a,uint32(l)+7))
cQ=cP&255|aW<<14
cR=cO&2080895
if 0<=cP{goto bD
}
eE=int32(*_u8(a,uint32(l)+8))
cS=15
*_i64(a,uint32(x))=base.I64_extend_i32_u(cQ<<8&532709120|(eE|cR<<(uint(cS)%32)))|base.I64_extend_i32_u(int32(uint32(cL)>>3)&cS|am<<4)<<32
f:dI= *_i64(a,uint32(b)+104)
if 4294967296<=uint64(dI){goto bE
}
cT=base.I32_wrap_i64(dI)
bF:q=cT
o:cU= -1
if uint32(q)<12{c=q
d=cU
goto a
}
if q&1!=0{c=q
d=cU
goto a
}
cV=q-12
N=int32(uint32(cV)>>1)
if uint32(l0)<uint32(N+j){goto bG
}
if T&1024!=0{goto bH
}
eJ= *_i32(a,uint32(g)+8)
aY= *_i32(a,uint32(g)+12)
if N<aY{goto bI
}
aZ=aY
bJ:a0=0
if aZ==a0{an=a0
goto w
}
a1=l1+j
a2=eJ
cZ=aZ
bK:c0=int32(*_u8(a,uint32(a1)))
c1=int32(*_u8(a,uint32(a2)))
if c0==c1{goto bL
}
an=c0-c1
w:if an!=0{goto bM
}
A=q
B=N-aY
goto h
bu:q=aS&127<<7|cE
goto o
bv:q=cE<<7&16256|aS&127<<14|cF
goto o
bw: *_i64(a,uint32(x))=base.I64_extend_i32_u(aT)
goto f
bx: *_i64(a,uint32(x))=base.I64_extend_i32_u(aU)&255|base.I64_extend_i32_u(cG)&127<<7
goto f
by: *_i64(a,uint32(x))=base.I64_extend_i32_u(Y|cH<<7&16256)
goto f
bz: *_i64(a,uint32(x))=base.I64_extend_i32_u(al|Y<<7)
goto f
bA: *_i64(a,uint32(x))=base.I64_extend_i32_u(aV|al<<7)|base.I64_extend_i32_u(int32(uint32(Y)>>18))<<32
goto f
bB: *_i64(a,uint32(x))=base.I64_extend_i32_u(aW|aV<<7&266354560)|base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
goto f
bC: *_i64(a,uint32(x))=base.I64_extend_i32_u(cO&-266354561|aW<<7&266354560)|base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
goto f
bD: *_i64(a,uint32(x))=base.I64_extend_i32_u(cQ&-266354561|cR<<7)|base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
goto f
bE:cT= -1
goto bF
bG: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=92757
*_i32(a,uint32(b)+32)=8713303
Fn22847(m,11,9158234,b+32)
a=m.M
eF=m.ExcPending
if eF!=0{goto i
}
eG=11
*_u8(a,uint32(ae))=uint8(eG)
D=0
goto g
bH:if cV==0{goto x
}
aX=l1+j
cW=N
bN:eH=int32(*_u8(a,uint32(aX)))
if eH==0{goto bO
}
O=1
ap=0
goto l
x:eI= *_i32(a,uint32(g))
A=q
B=N-eI
goto h
bO:cX=1
cY=cW-cX
if cY!=0{aX=aX+cX
cW=cY
goto bN
}
goto x
bI:aZ=N
goto bJ
bL:a3=1
c2=cZ-a3
if c2!=0{a1=a1+a3
a2=a2+a3
cZ=c2
goto bK
}
an=a0
goto w
bM:c=7
d=an
goto a
as:c4= -1
goto at
ap:c6=8
goto aq
al:eM=int32(*_u8(a,uint32(n)+uint32(_consts[169])))
c9=eM
goto am
an:db=4
goto ao
Q:dd=1
if ap!=0{goto bP
}
eV=int32(*_u16(a,uint32(g)+16))
de=eV&1
bQ:if de==a4&dd{D=O
goto g
}
goto R
bP:de=dd
goto bQ
}
func Fn23419(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bP,s,d,c,bQ,bR,bS,bT,bU,E,aa,bV,bW,ab,aJ,bX int32
var bY,aK,aL,t,ac,u,aM,l,ad,ae,af,ag,ah,ai,v,w int32
var bZ,n,o,b0,b1,x,i,F,b2,aN,A,aO,f,aj,ak,al int32
var am,an,ao,ap,aq,j,k,b3,g,h,b4,b5,aP,aQ,G,b6 int32
var b7,aR,aS,B,ar,y,C,b8,b9,aT,as,ca,cb,aU,aV,D int32
var at,p,cc,aW,H,aX,au,aY,aZ,cd,a0,I,a1,ce,cf,a2 int32
var a3,a4,a5,cg,a6,a7,J,K,L,a8,q,a9,ba,N,ch,ci int32
var cj,ck,b,cl,cm,cn,bb,av,co,O,P,Q,bc,bd,cp,be int32
var bf,bg,cq,R,S,bh,bi,bj,aw,cr,bk,bl,T,cs,bm,bn int32
var bo,bp,ct,cu,ax,ay,az,bq,cv,cw,br,bs,bt,bu,U,bv int32
var cx,cy,aA,aB,aC,bw,cz,cA,bx,by,aD,cB,cC,cD,cE,cF int32
var cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,r,cT,cU int32
var cV,cW,cX,cY,cZ,aE,c0,V,aF,e,bz,c1,c2,c3,c4,c5 int32
var c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,bA,aG,bB,di int32
var bC,bD,bE,dj,bF,z,dk,bG,aH,dl,W,X,Y,bH,bI,dm int32
var bJ,bK,bL,dn,do,dp,dq,aI,dr,bM,ds,dt,du int32
var bN,bO,Z,dv int64
_,_,_,_=cN,cP,dc,de
bP=m.G0
s=bP-32
m.G0=s
d= *_i32(a,uint32(l0)+248)
if d==0{goto a
}
c= *_i32(a,uint32(l0))
bQ= *_i32(a,uint32(c)+128)
bR=int32(*_i16(a,uint32(d)+34))
if bQ<=bR{goto y
}
bU=int32(*_u8(a,uint32(l0)+220))
if 1<uint32(bU){goto g
}
E= *_i32(a,uint32(l1)+4)
if uint32(E)<2{goto g
}
aa= *_i32(a,uint32(l1))
bV=int32(*_u8(a,uint32(aa)))
bW=int32(*_i8(a,uint32(bV)+uint32(_consts[171])))
if 0<=bW{goto g
}
if 2<=uint32(E-1){goto z
}
A: *_i32(a,uint32(l1))=aa+1
*_i32(a,uint32(l1)+4)=E-2
g:t= *_i32(a,uint32(l2)+4)
if uint32(t)<16{B=t
goto h
}
ac= *_i32(a,uint32(l2))
u=ac+t
aM=u-6
if aM==0{ar=t
goto i
}
l=0
ad=int32(*_u8(a,uint32(aM)))
if ad==l{goto B
}
if ad&223!=65{goto C
}
ae=int32(*_u8(a,uint32(u-5)))
if ae==0{goto D
}
if ae&223!=76{goto E
}
af=int32(*_u8(a,uint32(u-4)))
if af==0{goto F
}
if af&223!=87{goto G
}
ag=int32(*_u8(a,uint32(u-3)))
if ag==0{goto H
}
if ag&223!=65{goto I
}
ah=int32(*_u8(a,uint32(u-2)))
if ah==0{goto J
}
if ah&223!=89{goto K
}
ai=int32(*_u8(a,uint32(u-1)))
if ai==0{goto L
}
if ai&223==83{goto M
}
v=ai+24560192
w=8528921
f:bZ=int32(*_u8(a,uint32(v)))
n=w
o=bZ
e:b0=int32(*_u8(a,uint32(n)))
b1=int32(*_u8(a,uint32(b0)+uint32(_consts[172])))
if o!=b1{ar=t
goto i
}
M:x=t-16
N:i=x+ac
F=int32(*_u8(a,uint32(i+9)))
b2=int32(*_u8(a,uint32(F)+uint32(_consts[171])))
if b2&1==0{goto O
}
aN=x-1
if aN!= -10{x=aN
goto N
}
aQ=65
P:J=1
K=0
L=aQ
j:a8=J
q=K
a9=L
ba=0
Q:N= *_i32(a,uint32(l1)+4)
bN=base.I64_extend_i32_u(base.B2i32(q!=0))+(base.I64_extend_i32_u(N)+base.I64_extend_i32_u(q))+1
if c!=0{goto R
}
cj=Fn22859(m,bN)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
b=cj
S:if b==0{goto a
}
cl=int32(*_u8(a,uint32(l0)+220))
if 2<=uint32(cl){goto T
}
U:if N!=0{goto V
}
W:bb=0
*_u8(a,uint32(N+b))=uint8(bb)
av=int32(*_u8(a,uint32(b)))
co=int32(*_i8(a,uint32(av)+uint32(_consts[171])))
if co<bb{goto X
}
Y:R=int32(*_u16(a,uint32(d)+34))
if R==0{goto o
}
S=0
if b==S{T=S
goto p
}
bh=int32(*_u8(a,uint32(b)))
if bh==0{T=S
goto p
}
bi=bh
bj=S
aw=b+1
Z:cr=int32(*_u8(a,uint32(bi&255)+uint32(_consts[172])))
bk=cr+bj
bl=int32(*_u8(a,uint32(aw)))
if bl!=0{bi=bl
bj=bk
aw=aw+1
goto Z
}
T=bk
p:cs=int32(*_u16(a,uint32(d)+34))
bm=T&255
bn= *_i32(a,uint32(d)+4)
bo=int32(*_u8(a,uint32(d+T&15)+64))
bp=bn+bo*12
ct=int32(*_u8(a,uint32(bp)+7))
if bm!=ct{goto q
}
cu= *_i32(a,uint32(bp))
ax=cu
ay=b
aa:az=int32(*_u8(a,uint32(ax)))
bq=int32(*_u8(a,uint32(ay)))
if az==bq{goto ab
}
cv=int32(*_u8(a,uint32(az)+uint32(_consts[172])))
cw=int32(*_u8(a,uint32(bq)+uint32(_consts[172])))
if cv!=cw{goto q
}
ac:br=1
ax=ax+br
ay=ay+br
goto aa
a:m.G0=s+32
return
y:bS= *_i32(a,uint32(d))
*_i32(a,uint32(s)+16)=bS
Fn22913(m,l0,8615596,s+16)
a=m.M
bT=m.ExcPending
if bT==0{goto a
}
b:return
z:ab=aa+1
aJ=E-2
ad:bX=int32(*_u8(a,uint32(ab)))
bY=int32(*_i8(a,uint32(bX)+uint32(_consts[171])))
if bY<0{goto g
}
aK=1
aL=aJ-aK
if aL!=0{ab=ab+aK
aJ=aL
goto ad
}
goto A
ae:J=1
K=B
L=65
goto j
k:C= *_i32(a,uint32(l2))
b8=int32(*_u8(a,uint32(C)))
b9=int32(*_i8(a,uint32(b8)+uint32(_consts[171])))
if 0<=b9{goto af
}
aT=2
as=aT
ag:ca=int32(*_u8(a,uint32(as+C-1)))
cb=int32(*_i8(a,uint32(ca)+uint32(_consts[171])))
if 0<=cb{goto ah
}
D=y
at=C
r:p=0
ai:cc=int32(*_u8(a,uint32(p)+uint32(_consts[173])))
if D!=cc{goto l
}
aW= *_i32(a,uint32(p<<2)+uint32(_consts[174]))
if aW==0{goto l
}
H=aW
aX=D+1
au=at
aj:aY=int32(*_u8(a,uint32(au)))
if aY!=0{goto ak
}
ce=int32(*_u8(a,uint32(H)))
cf=int32(*_u8(a,uint32(ce)+uint32(_consts[172])))
a2=cf
a3=0
al:if a3!=a2&255{goto l
}
am:a4=1
if p&3==a4{goto an
}
a5=a4
ao:cg=int32(*_u8(a,uint32(p)+uint32(_consts[175])))
a8=a5
q=0
a9=cg
ba=p<<4+16
goto Q
i:y=ar
goto k
h:if uint32(B)<3{goto ae
}
ar=B
goto i
B:n=8528916
o=l
goto e
C:v=ad+24560192
w=8528916
goto f
D:n=8528917
o=l
goto e
E:v=ae+24560192
w=8528917
goto f
F:n=8528918
o=l
goto e
G:v=af+24560192
w=8528918
goto f
H:n=8528919
o=l
goto e
I:v=ag+24560192
w=8528919
goto f
J:n=8528920
o=l
goto e
K:v=ah+24560192
w=8528920
goto f
L:n=8528921
o=l
goto e
ap:G=x
aq:b6=int32(*_u8(a,uint32(G+ac)))
b7=int32(*_u8(a,uint32(b6)+uint32(_consts[171])))
if b7&1!=0{goto ar
}
B=G+1
goto h
O:A=x+10
*_i32(a,uint32(l2)+4)=A
if uint32(A)<9{goto as
}
aO=i+1
if aO==0{y=A
goto k
}
f=0
aj=int32(*_u8(a,uint32(aO)))
if aj==f{goto at
}
if aj&223!=71{goto au
}
ak=int32(*_u8(a,uint32(i+2)))
if ak==0{goto av
}
if ak&223!=69{goto aw
}
al=int32(*_u8(a,uint32(i+3)))
if al==0{goto ax
}
if al&223!=78{goto ay
}
am=int32(*_u8(a,uint32(i+4)))
if am==0{goto az
}
if am&223!=69{goto aA
}
an=int32(*_u8(a,uint32(i+5)))
if an==0{goto aB
}
if an&223!=82{goto aC
}
ao=int32(*_u8(a,uint32(i+6)))
if ao==0{goto aD
}
if ao&223!=65{goto aE
}
ap=int32(*_u8(a,uint32(i+7)))
if ap==0{goto aF
}
if ap&223!=84{goto aG
}
aq=int32(*_u8(a,uint32(i+8)))
if aq==0{goto aH
}
if aq&223!=69{goto aI
}
if F==0{goto aJ
}
if F&223==68{goto aK
}
j=F+24560192
k=9039572
d:b3=int32(*_u8(a,uint32(j)))
g=k
h=b3
c:b4=int32(*_u8(a,uint32(g)))
b5=int32(*_u8(a,uint32(b4)+uint32(_consts[172])))
if h!=b5{y=A
goto k
}
aK:aP=65
if x!= -1{goto ap
}
aQ=aP
goto P
as:B=A
goto h
at:g=9039564
h=f
goto c
au:j=aj+24560192
k=9039564
goto d
av:g=9039565
h=f
goto c
aw:j=ak+24560192
k=9039565
goto d
ax:g=9039566
h=f
goto c
ay:j=al+24560192
k=9039566
goto d
az:g=9039567
h=f
goto c
aA:j=am+24560192
k=9039567
goto d
aB:g=9039568
h=f
goto c
aC:j=an+24560192
k=9039568
goto d
aD:g=9039569
h=f
goto c
aE:j=ao+24560192
k=9039569
goto d
aF:g=9039570
h=f
goto c
aG:j=ap+24560192
k=9039570
goto d
aH:g=9039571
h=f
goto c
aI:j=aq+24560192
k=9039571
goto d
aJ:g=9039572
h=f
goto c
ar:aR=1
aS=G-aR
if aS!= -1{G=aS
goto aq
}
J=aR
K=0
L=aP
goto j
af:D=y
at=C
goto r
aL:aV=C+1
*_i32(a,uint32(l2))=aV
D=y-aT
at=aV
goto r
ah:aU=as+1
if aU!=y{as=aU
goto ag
}
goto aL
aM:J=a6
K=D
L=65
goto j
l:a6=1
a7=p+a6
if a7!=6{p=a7
goto ai
}
goto aM
ak:aZ=int32(*_u8(a,uint32(aY)+uint32(_consts[172])))
cd=int32(*_u8(a,uint32(H)))
a0=int32(*_u8(a,uint32(cd)+uint32(_consts[172])))
if aZ!=a0{a2=a0
a3=aZ
goto al
}
I=1
a1=aX-I
if uint32(I)<uint32(a1){H=H+I
aX=a1
au=au+I
goto aj
}
goto am
an:a5=5
goto ao
R:ch=Fn22872(m,c,bN)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
b=ch
goto S
T:Fn23440(m,l0,b,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
goto U
V:cn= *_i32(a,uint32(l1))
base.MemoryCopy(m,b,cn,N)
goto W
X:if av==91{goto aN
}
O=av
aO:P=1
Q=b
aP:bc=int32(*_u8(a,uint32(P+b)))
if O==bc{goto aQ
}
be=P
bf=bc
aR: *_u8(a,uint32(Q))=uint8(bf)
bg=1
P=be+bg
Q=Q+bg
goto aP
aN:O=93
goto aO
aS:cq=0
*_u8(a,uint32(Q))=uint8(cq)
goto Y
aQ:bd=P+1
cp=int32(*_u8(a,uint32(b+bd)))
if cp!=O{goto aS
}
be=bd
bf=O
goto aR
o:bO=12
Z=base.I64_extend16_s(base.I64_extend_i32_u(R))*bO+bO
r= *_i32(a,uint32(d)+4)
if r==0{goto aT
}
cV= *_i32(a,uint32(c)+356)
if uint32(cV)<=uint32(r){goto m
}
cW= *_i32(a,uint32(c)+348)
if uint32(cW)<=uint32(r){goto aU
}
cX= *_i32(a,uint32(c)+352)
if uint32(r)<uint32(cX){goto m
}
dv=int64(*_u16(a,uint32(c)+310))
if uint64(Z)<=uint64(dv){V=r
aF=R
goto s
}
m:cY=Fn22873(m,c,r,Z)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto b
}
aE=cY
aV:if aE==0{goto aW
}
c0=int32(*_u16(a,uint32(d)+34))
V=aE
aF=c0
s: *_i32(a,uint32(d)+4)=V
e=V+base.I32_extend16_s(aF)*12
*_i32(a,uint32(e))=b
*_i64(a,uint32(e)+4)=0
bz=int32(*_u8(a,uint32(b)))
if bz!=0{goto aX
}
bE=0
aY: *_u8(a,uint32(e)+7)=uint8(bE)
if q==0{goto aZ
}
dj=Fn37997(m,b)
a=m.M
bF=b+dj&1073741823
z=bF+1
if q!=0{goto a0
}
a1:bG=0
*_u8(a,uint32(z+q))=uint8(bG)
aH=int32(*_u8(a,uint32(bF)+1))
dl=int32(*_i8(a,uint32(aH)+uint32(_consts[171])))
if dl<bG{goto a2
}
a3:do=Fn23415(m,z,e)
a=m.M
*_u8(a,uint32(e)+5)=uint8(do)
dp=int32(*_u16(a,uint32(e)+10))
dq=dp|4
*_u16(a,uint32(e)+10)=uint16(dq)
a4:aI=int32(*_i16(a,uint32(d)+34))
if aI<=255{goto a5
}
a6:bM=1
ds=aI+bM
*_u16(a,uint32(d)+34)=uint16(ds)
dt=int32(*_u16(a,uint32(d)+36))
du=dt+bM
*_u16(a,uint32(d)+36)=uint16(du)
*_i32(a,uint32(l0)+204)=0
goto a
a7:if aD<0{goto o
}
*_i32(a,uint32(s))=b
Fn22913(m,l0,8627140,s)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
if c==0{goto t
}
cC= *_i32(a,uint32(c)+356)
if uint32(cC)<=uint32(b){goto u
}
cD= *_i32(a,uint32(c)+348)
if uint32(cD)<=uint32(b){goto a8
}
cF= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(cF){goto u
}
cG= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=cG
*_i32(a,uint32(c)+336)=b
goto a
n:goto a7
q:bs=1
bt=base.I32_extend16_s(cs)
if bt<=bs{goto a9
}
bu=bt
ba:U=0
bb:bv=bn+U*12
cx=int32(*_u8(a,uint32(bv)+7))
if cx!=bm{goto v
}
cy= *_i32(a,uint32(bv))
aA=cy
aB=b
bc:aC=int32(*_u8(a,uint32(aA)))
bw=int32(*_u8(a,uint32(aB)))
if aC==bw{goto bd
}
cz=int32(*_u8(a,uint32(aC)+uint32(_consts[172])))
cA=int32(*_u8(a,uint32(bw)+uint32(_consts[172])))
if cz!=cA{goto v
}
be:bx=1
aA=aA+bx
aB=aB+bx
goto bc
ab:if az!=0{goto ac
}
aD=bo
goto n
a9:bu=bs
goto ba
bf:aD= -1
goto n
v:by=U+1
if by!=bu{U=by
goto bb
}
goto bf
bd:if aC!=0{goto be
}
aD=U
goto n
t:cJ= *(*int32)(unsafe.Add(a,_consts[176]))
if cJ!=0{goto bg
}
bh:cR= *(*int32)(unsafe.Add(a,_consts[177]))
m.T0[cR].(func(*base.Module,int32))(m,b)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
goto a
u:cH= *_i32(a,uint32(c)+528)
if cH==0{goto t
}
Fn22852(m,c,b)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
goto a
a8:cE= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=cE
*_i32(a,uint32(c)+344)=b
goto a
bg:cK= *(*int32)(unsafe.Add(a,_consts[178]))
cL=m.T0[cK].(func(*base.Module,int32)int32)(m,b)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
cN=28166848
cO= *(*int32)(unsafe.Add(a,_consts[179]))
*(*int32)(unsafe.Add(a,_consts[179]))=cO-cL
cP=28166884
cQ= *(*int32)(unsafe.Add(a,_consts[180]))
*(*int32)(unsafe.Add(a,_consts[180]))=cQ-1
goto bh
aX:bA=bz
aG=b+1
bB=0
bi:di=int32(*_u8(a,uint32(bA&255)+uint32(_consts[172])))
bC=di+bB
bD=int32(*_u8(a,uint32(aG)))
if bD!=0{bA=bD
aG=aG+1
bB=bC
goto bi
}
bE=bC
goto aY
aW:if c==0{goto w
}
c1= *_i32(a,uint32(c)+356)
if uint32(c1)<=uint32(b){goto x
}
c2= *_i32(a,uint32(c)+348)
if uint32(c2)<=uint32(b){goto bj
}
c4= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(c4){goto x
}
c5= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=c5
*_i32(a,uint32(c)+336)=b
goto a
aT:cT=Fn22872(m,c,Z)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
aE=cT
goto aV
aU:if 129<=uint64(Z){goto m
}
V=r
aF=R
goto s
w:c8= *(*int32)(unsafe.Add(a,_consts[176]))
if c8!=0{goto bk
}
bl:dg= *(*int32)(unsafe.Add(a,_consts[177]))
m.T0[dg].(func(*base.Module,int32))(m,b)
a=m.M
dh=m.ExcPending
if dh!=0{goto b
}
goto a
x:c6= *_i32(a,uint32(c)+528)
if c6==0{goto w
}
Fn22852(m,c,b)
a=m.M
c7=m.ExcPending
if c7!=0{goto b
}
goto a
bj:c3= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=c3
*_i32(a,uint32(c)+344)=b
goto a
bk:c9= *(*int32)(unsafe.Add(a,_consts[178]))
da=m.T0[c9].(func(*base.Module,int32)int32)(m,b)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
dc=28166848
dd= *(*int32)(unsafe.Add(a,_consts[179]))
*(*int32)(unsafe.Add(a,_consts[179]))=dd-da
de=28166884
df= *(*int32)(unsafe.Add(a,_consts[180]))
*(*int32)(unsafe.Add(a,_consts[180]))=df-1
goto bl
aZ: *_u8(a,uint32(e)+6)=uint8(a8)
*_u8(a,uint32(e)+4)=uint8(ba)
*_u8(a,uint32(e)+5)=uint8(a9)
goto a4
a0:dk= *_i32(a,uint32(l2))
base.MemoryCopy(m,z,dk,q)
goto a1
a2:if aH==91{goto bm
}
W=aH
bn:X=1
Y=z
bo:bH=int32(*_u8(a,uint32(X+z)))
if W==bH{goto bp
}
bJ=X
bK=bH
bq: *_u8(a,uint32(Y))=uint8(bK)
bL=1
X=bJ+bL
Y=Y+bL
goto bo
bm:W=93
goto bn
br:dn=0
*_u8(a,uint32(Y))=uint8(dn)
goto a3
bp:bI=X+1
dm=int32(*_u8(a,uint32(z+bI)))
if dm!=W{goto br
}
bJ=bI
bK=W
goto bq
a5:dr=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(d+dr&15)+64)=uint8(aI)
goto a6
}
func Fn23595(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var bC,d,b,bD,bE,bF,aq,H,I,ar,as,bG,n,at,au,av int32
var aw,c,J,K,ax,L,N,O,ay,bH,bI,az,aA,P,aB,aC int32
var bJ,bK,aD,aE,bL,bM,bN,bO,h,bP,bQ,bR,aF,bS,bT,bU int32
var bV,bW,bX,bY,g,aG,aH,aI,Q,u,o,R,bZ,S,aJ,T int32
var v,p,aK,aL,b0,w,x,y,b1,b2,b3,U,V,aM,aN,W int32
var aO,aP,b4,aQ,aR,aS,z,b5,b6,A,aT,X,b7,b8,b9,ca int32
var r,aU,aV,cb,cc,B,aW,cd,ce,cf,f,cg,C,ch,Y,aX int32
var D,Z,aY,aZ,ci,cj,ck,cl,cm,cn,a0,co,cp,cq,cr,aa int32
var a1,cs,ab,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,a2,a3,a4 int32
var a5,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR int32
var cS,cT,cU,cV,cW,cX,cY,cZ,c0,E,a6,c1,s,e,ac,a7 int32
var a8,ad,a9,ba,bb,ae,bc,c2,c3,bd,be,bf,bg,bh,bi,bj int32
var F,c4,c5,af,ag,ah,bk,c6,c7,bl,bm,ai,bn,i,aj,bo int32
var bp,ak,bq,t,c8,c9,da,br,db,al,am,an,bs,dc,dd,bt int32
var de,bu,bv,df,dg,dh,di,dj,dk,dl,dm,j,dn,bw,bx,ao int32
var by,G,do,bz,dp,dq,dr,ds,dt,du,dv,dw,dx,bA,ap,dy int32
var dz,dA,k,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN int32
var dO,dP,dQ,dR,bB,l int32
var q,dS int64
_,_,_,_,_,_=b8,ce,cU,cW,dM,dO
bC=m.G0
d=bC-16
m.G0=d
b= *_i32(a,uint32(l0))
bD=int32(*_u8(a,uint32(b)+33))
if bD&64==0{l=d
goto d
}
bE=int32(*_u8(a,uint32(l1)+43))
if bE!=0{l=d
goto d
}
bF=int32(*_u16(a,uint32(l0)+27))
aq= *_i32(a,uint32(b)+16)
H= *_i32(a,uint32(l1)+60)
if H==0{goto v
}
I=aq+12
ar= -1
w:as=ar+1
bG= *_i32(a,uint32(I))
if bG!=H{I=I+16
ar=as
goto w
}
n=as
x:at=bF&1
au= *_i32(a,uint32(l1)+48)
if au!=0{goto y
}
s=H
e=d
z:ac= *_i32(a,uint32(l1))
a7=int32(*_u8(a,uint32(ac)))
if a7==0{goto A
}
a8=a7
ad=ac+1
a9=0
B:ba=(a9+a8&223)* -1640531535
bb=int32(*_u8(a,uint32(ad)))
if bb!=0{a8=bb
ad=ad+1
a9=ba
goto B
}
ae=ba
C:bc= *_i32(a,uint32(s)+68)
if bc!=0{goto D
}
be=s+60
bf=s- -64
E:bg=28167332
bh= *_i32(a,uint32(be))
if bh==0{ai=bg
goto f
}
bi=bf
bj=bh
F:F= *_i32(a,uint32(bi))
c4= *_i32(a,uint32(F)+16)
if ae!=c4{goto n
}
c5= *_i32(a,uint32(F)+12)
af=c5
ag=ac
G:ah=int32(*_u8(a,uint32(af)))
bk=int32(*_u8(a,uint32(ag)))
if ah==bk{goto H
}
c6=int32(*_u8(a,uint32(ah)+uint32(_consts[172])))
c7=int32(*_u8(a,uint32(bk)+uint32(_consts[172])))
if c6!=c7{goto n
}
I:bl=1
af=af+bl
ag=ag+bl
goto G
d:m.G0=l+16
return
v:n= -32768
goto x
y:av=n<<4
aw= *_i32(a,uint32(aq+av))
c=au
J:J=0
*_i32(a,uint32(d)+12)=J
*_i32(a,uint32(d)+8)=J
if l4==J{goto e
}
K= *_i32(a,uint32(c)+8)
ax= *_i32(a,uint32(l1))
if ax==0{goto K
}
if K==0{goto g
}
L=K
N=ax
L:O=int32(*_u8(a,uint32(N)))
ay=int32(*_u8(a,uint32(L)))
if O==ay{goto M
}
bH=int32(*_u8(a,uint32(O)+uint32(_consts[172])))
bI=int32(*_u8(a,uint32(ay)+uint32(_consts[172])))
if bH!=bI{goto g
}
N:az=1
L=L+az
N=N+az
goto L
O:c1= *_i32(a,uint32(l1)+60)
s=c1
e=d
goto z
b:a6= *_i32(a,uint32(c)+4)
if a6!=0{c=a6
goto J
}
goto O
e:aE= *_i32(a,uint32(c)+8)
bL=int32(*_u8(a,uint32(l0)+27))
if bL&1!=0{goto P
}
bN=Fn23040(m,l0,0,aE,aw)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
h=bN
Q:if h!=0{goto R
}
S:if at==0{l=d
goto d
}
bR=int32(*_u8(a,uint32(b)+87))
if bR!=0{l=d
goto d
}
if h!=0{goto b
}
aF= *_i32(a,uint32(l0)+8)
if aF==0{goto T
}
g=aF
U:aG= *_i32(a,uint32(g)+108)
aH= *_i32(a,uint32(c)+20)
if 0<aH{goto V
}
B=aG
W:aW=int32(*_u8(a,uint32(c)+24))
cd= *_i32(a,uint32(g)+112)
if B<cd{goto X
}
ce=Fn23055(m,g,160,aW,-1,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
g:aA= *_i32(a,uint32(c)+20)
if aA<=0{goto b
}
P=c+36
aB=aA
Y:aC= *_i32(a,uint32(P))
bJ= *_i32(a,uint32(l4+aC<<2))
if 0<=bJ{goto e
}
if l5!=0{goto Z
}
aa:aD=aB-1
if aD!=0{P=P+8
aB=aD
goto Y
}
goto b
K:if K==0{goto e
}
goto g
M:if O!=0{goto N
}
goto e
Z:bK=int32(*_i16(a,uint32(l1)+32))
if aC==bK{goto e
}
goto aa
X: *_i32(a,uint32(g)+108)=B+1
c0= *_i32(a,uint32(g)+104)
E=c0+B*20
*_i32(a,uint32(E)+16)=0
*_i64(a,uint32(E)+8)=4294967295
*_i32(a,uint32(E)+4)=aW
*_i32(a,uint32(E))=160
goto b
ab:f= *_i32(a,uint32(d)+8)
if f==0{goto ac
}
C=f
ad:ch= *_i32(a,uint32(c)+20)
if ch<=0{goto ae
}
Y=0
aX= *_i32(a,uint32(d)+12)
D=C
Z=Y
aY=Y
aZ=Y
af:ci= *_i32(a,uint32(D))
cj=int32(*_i16(a,uint32(l1)+32))
if ci==cj{goto ag
}
ah:ck= *_i32(a,uint32(b)+364)
if ck!=0{goto ai
}
aa=aY
aj:a1=aZ+1
cs= *_i32(a,uint32(c)+20)
if a1<cs{D=D+4
Z=Z+2
aY=aa
aZ=a1
goto af
}
ab=aa
ak:if n==1{goto o
}
ct= *_i32(a,uint32(l0))
cu= *_i32(a,uint32(ct)+16)
cv= *_i32(a,uint32(cu+av)+4)
cw=int32(*_u8(a,uint32(cv)+9))
if cw==0{goto o
}
cx= *_i32(a,uint32(h)+20)
cy= *_i32(a,uint32(h))
Fn23638(m,l0,n,cx,0,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
o:cA= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=cA+1
if l2!=0{goto al
}
am:if l3==0{goto h
}
a2= *_i32(a,uint32(l0)+120)
if a2!=0{goto an
}
a3=l0
ao:a4= *_i32(a,uint32(a3)+128)
if a4==0{goto p
}
a5= *_i32(a,uint32(a4))
cD= *_i32(a,uint32(c)+28)
if a5==cD{goto ap
}
aq:cF= *_i32(a,uint32(c)+32)
if a5!=cF{goto p
}
cG=int32(*_u8(a,uint32(c)+26))
if cG==8{goto h
}
p:cH= *_i32(a,uint32(d)+12)
Fn23774(m,l0,n,h,cH,c,C,l3,1,ab)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
h:if f==0{goto b
}
cJ= *_i32(a,uint32(b)+356)
if uint32(cJ)<=uint32(f){goto q
}
cK= *_i32(a,uint32(b)+348)
if uint32(cK)<=uint32(f){goto ar
}
cM= *_i32(a,uint32(b)+352)
if uint32(f)<uint32(cM){goto q
}
cN= *_i32(a,uint32(b)+336)
*_i32(a,uint32(f))=cN
*_i32(a,uint32(b)+336)=f
goto b
P:bM=Fn23050(m,b,aE,aw)
a=m.M
h=bM
goto Q
a:return
R:bP=Fn23621(m,l0,h,c,d+12,d+8)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{goto ab
}
goto S
T:bS= *_i32(a,uint32(l0)+120)
if bS!=0{goto r
}
bT= *_i32(a,uint32(l0))
bU=int32(*_u8(a,uint32(bT)+80))
if bU&8!=0{goto r
}
bV=int32(*_u16(a,uint32(l0)+27))
bW=bV|128
*_u16(a,uint32(l0)+27)=uint16(bW)
r:bX=Fn23043(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
g=bX
goto U
V:aI=aG+aH+1
Q=0
as:u= *_i32(a,uint32(c+36+Q<<3))
o=base.I32_extend16_s(u)
if o<0{A=o
goto i
}
R= *_i32(a,uint32(c))
bZ= *_i32(a,uint32(R)+28)
if bZ&32==0{A=o
goto i
}
S= *_i32(a,uint32(R)+4)
if u&65535==0{goto at
}
aJ=3
T=u&aJ
v=0
if uint32(aJ)<=uint32(o-1){goto au
}
aM=v
aN=v
av:W=S+aN*12+10
aO=aM
aP=T
aw:b4=int32(*_u16(a,uint32(W)))
aQ=1
aR=int32(uint32(b4^-1)>>5)&aQ+aO
aS=aP-aQ
if aS!=0{W=W+12
aO=aR
aP=aS
goto aw
}
z=aR
s:b5=int32(*_u8(a,uint32(S+o*12)+10))
if b5&32==0{goto ax
}
b6=int32(*_u16(a,uint32(R)+36))
A=b6+(u-z)
i:aT=l2+1+base.I32_extend16_s(A)
X= *_i32(a,uint32(g)+108)
b7= *_i32(a,uint32(g)+112)
if b7<=X{goto ay
}
*_i32(a,uint32(g)+108)=X+1
ca= *_i32(a,uint32(g)+104)
r=ca+X*20
aU=0
*_i32(a,uint32(r)+16)=aU
*_i32(a,uint32(r)+12)=aU
*_i32(a,uint32(r)+8)=aI
*_i32(a,uint32(r)+4)=aT
*_i32(a,uint32(r))=51
az:aV=Q+1
cb= *_i32(a,uint32(c)+20)
if aV<cb{Q=aV
goto as
}
cc= *_i32(a,uint32(g)+108)
B=cc
goto W
at:z=0
goto s
au:p=S+46
aK=v
aL=v
aA:b0=int32(*_u16(a,uint32(p-36)))
w= -1
x=5
y=1
b1=int32(*_u16(a,uint32(p-24)))
b2=int32(*_u16(a,uint32(p-12)))
b3=int32(*_u16(a,uint32(p)))
U=int32(uint32(b0^w)>>(uint(x)%32))&y+aK+int32(uint32(b1^w)>>(uint(x)%32))&y+int32(uint32(b2^w)>>(uint(x)%32))&y+int32(uint32(b3^w)>>(uint(x)%32))&y
V=aL+4
if o-T!=V{p=p+48
aK=U
aL=V
goto aA
}
if T==0{z=U
goto s
}
aM=U
aN=V
goto av
ax:A=z
goto i
ay:b8=Fn23055(m,g,51,aT,aI,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto az
ac:cg= *_i32(a,uint32(c)+36)
*_i32(a,uint32(d)+4)=cg
C=d+4
goto ad
ae:ab=0
goto ak
ag: *_i32(a,uint32(D))= -1
goto ah
ai:cl= *_i32(a,uint32(h))
cm= *_i32(a,uint32(h)+4)
if aX!=0{goto aB
}
a0=h+32
aC:co=int32(*_i16(a,uint32(a0)))
cp= *_i32(a,uint32(cm+co*12))
cq=Fn23686(m,l0,cl,cp,n)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aa=base.B2i32(cq==2)
goto aj
aB:cn= *_i32(a,uint32(aX)+4)
a0=cn+Z
goto aC
al:cB= *_i32(a,uint32(d)+12)
Fn23774(m,l0,n,h,cB,c,C,l2,-1,ab)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto am
an:a3=a2
goto ao
ap:cE=int32(*_u8(a,uint32(c)+25))
if cE==8{goto h
}
goto aq
q:cO= *_i32(a,uint32(b)+528)
if cO!=0{goto aD
}
cQ= *(*int32)(unsafe.Add(a,_consts[176]))
if cQ!=0{goto aE
}
aF:cY= *(*int32)(unsafe.Add(a,_consts[177]))
m.T0[cY].(func(*base.Module,int32))(m,f)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
ar:cL= *_i32(a,uint32(b)+344)
*_i32(a,uint32(f))=cL
*_i32(a,uint32(b)+344)=f
goto b
aD:Fn22852(m,b,f)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto b
aE:cR= *(*int32)(unsafe.Add(a,_consts[178]))
cS=m.T0[cR].(func(*base.Module,int32)int32)(m,f)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU=28166848
cV= *(*int32)(unsafe.Add(a,_consts[179]))
*(*int32)(unsafe.Add(a,_consts[179]))=cV-cS
cW=28166884
cX= *(*int32)(unsafe.Add(a,_consts[180]))
*(*int32)(unsafe.Add(a,_consts[180]))=cX-1
goto aF
A:ae=0
goto C
D:c2= *_i32(a,uint32(s)+56)
c3=base.I32_rem_u_s(ae,c2)
bd=bc+c3<<3
be=bd
bf=bd+4
goto E
f:bn= *_i32(a,uint32(ai)+8)
if bn==0{l=e
goto d
}
i=bn
aG:aj=0
*_i32(a,uint32(e)+12)=aj
*_i32(a,uint32(e)+8)=aj
if l4==aj{goto j
}
bo= *_i32(a,uint32(i)+20)
if bo<=0{goto c
}
bp=int32(*_i16(a,uint32(l1)+34))
if bp<=0{goto c
}
ak=0
aH:bq= *_i32(a,uint32(i+ak<<3)+40)
t=0
aI:c8= *_i32(a,uint32(l4+t<<2))
if c8<0{goto aJ
}
aK:da= *_i32(a,uint32(l1)+4)
br=da+t*12
if bq!=0{goto aL
}
de=int32(*_u8(a,uint32(br)+10))
if de&1!=0{goto j
}
k:bu=t+1
if bu!=bp{t=bu
goto aI
}
bv=ak+1
if bv!=bo{ak=bv
goto aH
}
c:bB= *_i32(a,uint32(i)+12)
if bB!=0{i=bB
goto aG
}
l=e
goto d
aM:ai=bg
goto f
n:bm=bj-1
if bm!=0{bi=F
bj=bm
goto F
}
goto aM
H:if ah!=0{goto I
}
ai=F
goto f
j:df=int32(*_u8(a,uint32(i)+24))
if df!=0{goto l
}
dg=int32(*_u8(a,uint32(b)+34))
if dg&8!=0{goto l
}
dh= *_i32(a,uint32(l0)+120)
if dh!=0{goto l
}
di=int32(*_u8(a,uint32(l0)+20))
if di==0{goto c
}
l:dj=Fn23621(m,l0,l1,i,e+12,e+8)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj!=0{goto aN
}
dm= *_i32(a,uint32(l0))
j=Fn22872(m,dm,56)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if j!=0{goto aO
}
aP:k= *_i32(a,uint32(e)+8)
if k==0{goto c
}
if b==0{goto t
}
dB= *_i32(a,uint32(b)+356)
if uint32(dB)<=uint32(k){goto u
}
dC= *_i32(a,uint32(b)+348)
if uint32(dC)<=uint32(k){goto aQ
}
dE= *_i32(a,uint32(b)+352)
if uint32(k)<uint32(dE){goto u
}
dF= *_i32(a,uint32(b)+336)
*_i32(a,uint32(k))=dF
*_i32(a,uint32(b)+336)=k
goto c
aJ:if l5==0{goto k
}
c9=int32(*_i16(a,uint32(l1)+32))
if t!=c9{goto k
}
goto aK
aL:db= *_i32(a,uint32(br))
al=db
am=bq
aR:an=int32(*_u8(a,uint32(al)))
bs=int32(*_u8(a,uint32(am)))
if an==bs{goto aS
}
dc=int32(*_u8(a,uint32(an)+uint32(_consts[172])))
dd=int32(*_u8(a,uint32(bs)+uint32(_consts[172])))
if dc!=dd{goto k
}
aT:bt=1
al=al+bt
am=am+bt
goto aR
aS:if an!=0{goto aT
}
goto j
aN:if at==0{l=e
goto d
}
dl=int32(*_u8(a,uint32(b)+87))
if dl==0{goto c
}
l=e
goto d
aO: *_i64(a,uint32(j))=4294967297
q=0
*_i64(a,uint32(j+32))=q
*_i64(a,uint32(j+40))=q
*_i64(a,uint32(j+48))=q
bw=j+24
*_i64(a,uint32(bw))=q
bx=j+16
*_i64(a,uint32(bx))=q
ao=j+8
*_i64(a,uint32(ao))=q
by= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(bw))=by
G= *_i32(a,uint32(i))
*_i32(a,uint32(bx))=G
do= *_i32(a,uint32(G))
*_i32(a,uint32(ao))=do
bz=1
*_i32(a,uint32(l0)+44)=by+bz
dp= *_i32(a,uint32(G)+24)
*_i32(a,uint32(G)+24)=dp+bz
if l3!=0{goto aU
}
aV:if l2==0{goto m
}
dt=int32(*_u8(a,uint32(i+base.B2i32(l4!=0))+25))
dS= *_i64(a,uint32(b)+32)
du= *_i32(a,uint32(e)+12)
dv= *_i32(a,uint32(e)+8)
Fn23775(m,l0,j,l1,du,i,dv,l2,1)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx=int32(*_u8(a,uint32(i)+24))
if dx!=0{goto m
}
if base.I32_wrap_i64(int64(uint64(dS&34359738368)>>35))|base.B2i32(dt&253!=8)==0{goto m
}
bA= *_i32(a,uint32(l0)+120)
if bA!=0{goto aW
}
ap=l0
aX:dy=int32(*_u16(a,uint32(ap)+27))
dz=dy|2
*_u16(a,uint32(ap)+27)=uint16(dz)
m: *_i32(a,uint32(ao))=0
Fn23321(m,b,j)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto aP
aU:dq= *_i32(a,uint32(e)+12)
dr= *_i32(a,uint32(e)+8)
Fn23775(m,l0,j,l1,dq,i,dr,l3,-1)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto aV
aW:ap=bA
goto aX
t:dI= *(*int32)(unsafe.Add(a,_consts[176]))
if dI!=0{goto aY
}
aZ:dQ= *(*int32)(unsafe.Add(a,_consts[177]))
m.T0[dQ].(func(*base.Module,int32))(m,k)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto c
u:dG= *_i32(a,uint32(b)+528)
if dG==0{goto t
}
Fn22852(m,b,k)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto c
aQ:dD= *_i32(a,uint32(b)+344)
*_i32(a,uint32(k))=dD
*_i32(a,uint32(b)+344)=k
goto c
aY:dJ= *(*int32)(unsafe.Add(a,_consts[178]))
dK=m.T0[dJ].(func(*base.Module,int32)int32)(m,k)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM=28166848
dN= *(*int32)(unsafe.Add(a,_consts[179]))
*(*int32)(unsafe.Add(a,_consts[179]))=dN-dK
dO=28166884
dP= *(*int32)(unsafe.Add(a,_consts[180]))
*(*int32)(unsafe.Add(a,_consts[180]))=dP-1
goto aZ
}
func Fn25234(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a1,a2,a3,f,a4,a5,e,a6,Q,R,a7,a8,a9,B,ba,bb int32
var bc,c,S,b,bd,be,bf,bg,bh,bi,bj,T,bk,bl,bm,bn int32
var bo,bp,bq,br,bs,bt,t,U,s,bu,bv,V,bw,bx,by,bz int32
var bA,bB,bC,W,bD,bE,X,bF,Y,bG,bH,bI,Z,bJ,i,aa int32
var ab,bK,bL,bM,bN,bO,j,bP,u,bQ,bR,C,D,bS,ac,ad int32
var ae,bT,af,bU,bV,ag,ah,v,bW,bX,bY,bZ,b0,g,l,b1 int32
var ai,b2,b3,b4,aj,ak,b5,al,am,b6,an,b7,ao,b8,b9,ca int32
var cb,cc,cd,ap,ce,cf,cg,aq,ch,ar,as,ci,cj,ck,n,cl int32
var at,cm,cn,co,au,cp,av,aw,cq,cr,cs,d,ax,ay,ct,cu int32
var cv,cw,cx,cy,cz,az,cA,cB,cC,aA,cD,cE,cF,h,o,aB int32
var cG,aC,cH,cI,cJ,aD,cK,aE,cL,cM,cN,E,aF,cO,cP,aG int32
var cQ,cR,cS,p,cT,aH,aI,cU,cV,F,cW,w,aJ,cX,cY,aK int32
var aL,cZ,c0,aM,c1,c2,c3,c4,c5,G,c6,c7,aN,c8,c9,da int32
var db,dc,dd,de,df,q,dg,dh,di,dj,aO,aP,r,dk,dl,dm int32
var aQ,dn,H,x,do,aR,y,dp,aS,dq,dr,ds,dt,aT,du,dv int32
var dw,aU,dx,aV,dy,dz,I,dA,J,dB,dC,dD,aW,dE,dF,dG int32
var dH,aX,dI,dJ,aY,z,dK,K,A,dL,aZ,L,dM,dN,k int32
var dO,dP,dQ,dR,dS,N,O,a0,P int64
a1=m.G0
a2=m.G4
if a1-a2<65536{goto x
}
a3=m.G0
f=a3-80
m.G0=f
a4=int32(*_u8(a,uint32(l0)+17))
if a4&1!=0{goto y
}
e= *_i32(a,uint32(l0)+8)
a6=int32(*_u8(a,uint32(e)+28))
Q=0
*_u8(a,uint32(l2))=uint8(Q)
R=int32(*_u8(a,uint32(e)+30))
if R&1==Q{goto z
}
A:B= *_i32(a,uint32(e)+8)
ba= *_i32(a,uint32(e))
if ba!=0{o=B
goto n
}
if B!=0{o=B
goto n
}
bb= *_i32(a,uint32(e)+24)
bc=m.G0
c=bc-112
m.G0=c
S=l1+1744
B:b= *_i32(a,uint32(S))
if b==0{goto C
}
bd= *_i32(a,uint32(b)+64)
if bd!=bb{S=b
goto B
}
be=int32(*_u8(a,uint32(b)+68))
bf= *_i32(a,uint32(b)+4)
bg=Fn25244(m,l1,be,bf,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(e))
if bi!=0{goto D
}
if bg!=0{goto E
}
bs= *_i32(a,uint32(b)+16)
if bs!=0{goto F
}
G:cb=Fn25261(m,l1,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
d=cb
b:ax= *_i32(a,uint32(e))
if ax!=0{goto H
}
if uint32(d-5)<=1{goto I
}
if d==0{goto J
}
aA= *_i32(a,uint32(b)+4)
cD= *_i32(a,uint32(aA)+4)
cE=int32(*_u16(a,uint32(aA)+20))
*_i32(a,uint32(c)+24)=cE
*_i32(a,uint32(c)+20)=cD
*_i32(a,uint32(c)+16)=d
Fn24486(m,l1,8444543,c+16)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
h=d
d:m.G0=c+112
*_i32(a,uint32(e)+8)=h
o=h
n:aB=a6&3
if o==0{goto o
}
if aB==0{goto o
}
if l1==0{k=o
goto e
}
cG=int32(*_u8(a,uint32(l1)+1075))
if cG&64==0{k=o
goto e
}
aC= *_i32(a,uint32(l1)+2064)
if aC!=0{goto K
}
L:cI= *_i32(a,uint32(l0))
cJ= *_i32(a,uint32(cI)+8)
if cJ<=0{k=o
goto e
}
aD=int32(*_u8(a,uint32(e)+28))
if uint32(aD)<=7{goto M
}
aE=9335120
N:cL= *_i32(a,uint32(e)+8)
*_i32(a,uint32(f)+4)=cL
*_i32(a,uint32(f))=aE
Fn24491(m,l1,l0,9105157,f)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(e)+8)
k=cN
e:m.G0=f+80
return k
x:base.Wasm_trap_unreachable()
for{}
j:k=0
goto e
y:a5=1
*_u8(a,uint32(l2))=uint8(a5)
goto j
z:a7=R|1
*_u8(a,uint32(e)+30)=uint8(a7)
a8=Fn25235(m,l0,l1,e)
a=m.M
a9=m.ExcPending
if a9==0{*_i32(a,uint32(e)+8)=a8
goto A
}
a:return 0
C:h=2
goto d
D:if l1==0{goto k
}
bj=int32(*_u8(a,uint32(l1)+1075))
if bj&64==0{goto k
}
T= *_i32(a,uint32(l1)+2064)
if T!=0{goto O
}
P:bl= *_i32(a,uint32(b)+4)
bm= *_i32(a,uint32(bl)+4)
*_i32(a,uint32(c)+96)=bm
Fn24489(m,l1,8958711,c+96)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
k:Fn25259(m,l1,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
h=0
goto d
O:bk= *_i32(a,uint32(T)+4)
if bk<=0{goto k
}
goto P
E:Fn25259(m,l1,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn25261(m,l1,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
h=bq
goto d
Q:if g!=0{goto R
}
n=0
if l1==n{d=n
goto b
}
cl=int32(*_u8(a,uint32(l1)+1075))
if cl&64==0{d=n
goto b
}
at= *_i32(a,uint32(l1)+2064)
if at!=0{goto S
}
co= *(*int32)(unsafe.Add(a,_consts[181]))
if co<=0{d=n
goto b
}
T:au=int32(*_u8(a,uint32(b)+68))
if uint32(au)<=7{goto U
}
av=9335120
V:aw= *_i32(a,uint32(b)+4)
cq= *_i32(a,uint32(aw)+4)
cr=int32(*_u16(a,uint32(aw)+20))
*_i32(a,uint32(c)+72)=cr
*_i32(a,uint32(c)+68)=cq
*_i32(a,uint32(c)+64)=av
Fn24497(m,l1,8444266,c- -64)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
d=n
goto b
F:bt=m.G0
t=bt-16
m.G0=t
U=0
*_i32(a,uint32(e))=U
s= *_i32(a,uint32(b)+16)
if s==U{goto W
}
bu=int32(*_u8(a,uint32(b)+72))
bv=bu&223
*_u8(a,uint32(b)+72)=uint8(bv)
V= *_i32(a,uint32(b)+56)
if V!=0{v=V
goto l
}
bw=int32(*_u8(a,uint32(b)+68))
if bw&3==0{goto m
}
bx= *_i32(a,uint32(s))
if bx!= -1{goto m
}
by= *_i32(a,uint32(s)+4)
if by!= -1{goto m
}
bz= *_i32(a,uint32(b)+4)
bA= *_i32(a,uint32(bz)+4)
*_i32(a,uint32(t))=bA
Fn24486(m,l1,8626365,t)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=int32(*_u8(a,uint32(b)+72))
if bC&4!=0{goto X
}
W=6
Y:g=W
g:m.G0=t+16
if g==81{goto Z
}
if 1<uint32(g-5){goto Q
}
goto G
W:g=27
goto g
l:bW= *_i32(a,uint32(b)+16)
if bW==0{g=v
goto g
}
Fn25252(m,l1,b)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(b)+16)
bZ= *(*int32)(unsafe.Add(a,_consts[182]))
m.T0[bZ].(func(*base.Module,int32))(m,bY)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(b)+16)=0
g=v
goto g
m:bD=int32(*_u8(a,uint32(b)+71))
if bD!=0{goto aa
}
Fn25252(m,l1,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
X= *_i32(a,uint32(s)+8)
bF= *_i32(a,uint32(s)+12)
switch bF{case 0,14:Y=base.B2i32(X==0)|base.B2i32(X==14)
goto ab
default:}
Y=0
ab:bG= *_i32(a,uint32(b)+8)
if bG==0{goto ac
}
ad:bI=int32(*_u8(a,uint32(b)+68))
Z= *_i32(a,uint32(b)+4)
bJ=m.G0
i=bJ-16
m.G0=i
aa=i+4
ab= *_i32(a,uint32(Z)+4)
bK=Fn37997(m,ab)
a=m.M
*_i32(a,uint32(aa)+4)=bK
*_i32(a,uint32(aa))=ab
bL=65
*_u8(a,uint32(i)+14)=uint8(bL)
bM=int32(*_u16(a,uint32(Z)+20))
*_u16(a,uint32(i)+12)=uint16(bM)
bN= *_i32(a,uint32(i)+8)
bO= *(*int32)(unsafe.Add(a,_consts[183]))
j=m.T0[bO].(func(*base.Module,int32,int32)int32)(m,1,bN+40)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if j!=0{goto ae
}
af:D=Fn25246(m,l1,j,bI,b+8,b+12)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
m.G0=i+16
if D!=0{goto ag
}
v=27
goto l
X:W=5
goto Y
aa:g=81
goto g
p: *_i32(a,uint32(e))=ag
v=ah
goto l
ag:bU=Fn25247(m,l1,D)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
ag=D
ah=bU
goto p
ah:ac=0
ad=int32(*_u8(a,uint32(b)+72))
if Y!=0{goto ai
}
ae=ac
aj:bT=ad&223|ae
*_u8(a,uint32(b)+72)=uint8(bT)
if ad&4!=0{goto ak
}
af=6
al:ag=ac
ah=af
goto p
ac:bH= *_i32(a,uint32(b)+12)
if bH==0{goto ah
}
goto ad
ae: *_i32(a,uint32(j)+28)=1
u= *_i32(a,uint32(i)+8)
*_i32(a,uint32(j)+24)=u
bQ=int32(*_u16(a,uint32(i)+12))
*_u16(a,uint32(j)+32)=uint16(bQ)
if u==0{goto q
}
if u==0{goto q
}
bR= *_i32(a,uint32(i)+4)
base.MemoryCopy(m,j+37,bR,u)
q:C=l1+1096
Fn25425(m,C)
a=m.M
dO= *_i64(a,uint32(C)+8)
*_i64(a,uint32(j)+16)=dO
dP= *_i64(a,uint32(C))
*_i64(a,uint32(j)+8)=dP
goto af
ai:ae=32
goto aj
ak:af=5
goto al
Z:l=0
if l1==l{d=l
goto b
}
b1=int32(*_u8(a,uint32(l1)+1075))
if b1&64==0{d=l
goto b
}
ai= *_i32(a,uint32(l1)+2064)
if ai!=0{goto am
}
b4= *(*int32)(unsafe.Add(a,_consts[181]))
if b4<=0{d=l
goto b
}
an:aj=9335120
ak=int32(*_u8(a,uint32(b)+68))
if uint32(ak)<=7{goto ao
}
al=aj
ap:am=int32(*_u8(a,uint32(b)+69))
if uint32(am)<=7{goto aq
}
an=aj
ar:b7=int32(*_u8(a,uint32(b)+71))
ao= *_i32(a,uint32(b)+4)
b8= *_i32(a,uint32(ao)+4)
b9=int32(*_u16(a,uint32(ao)+20))
*_i32(a,uint32(c+48))=b9
*_i32(a,uint32(c)+44)=b8
*_i32(a,uint32(c)+40)=b7
*_i32(a,uint32(c)+36)=an
*_i32(a,uint32(c)+32)=al
Fn24497(m,l1,9094667,c+32)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
d=l
goto b
am:b2= *_i32(a,uint32(ai)+4)
if b2<=0{d=l
goto b
}
b3= *(*int32)(unsafe.Add(a,_consts[181]))
if 0<b3{goto an
}
d=l
goto b
ao:b5= *_i32(a,uint32(ak<<2)+uint32(_consts[184]))
al=b5
goto ap
aq:b6= *_i32(a,uint32(am<<2)+uint32(_consts[184]))
an=b6
goto ar
R:if l1==0{d=g
goto b
}
cd=int32(*_u8(a,uint32(l1)+1075))
if cd&64==0{d=g
goto b
}
ap= *_i32(a,uint32(l1)+2064)
if ap!=0{goto as
}
cg= *(*int32)(unsafe.Add(a,_consts[181]))
if cg<=0{d=g
goto b
}
at:aq=int32(*_u8(a,uint32(b)+68))
if uint32(aq)<=7{goto au
}
ar=9335120
av:as= *_i32(a,uint32(b)+4)
ci= *_i32(a,uint32(as)+4)
cj=int32(*_u16(a,uint32(as)+20))
*_i32(a,uint32(c)+92)=cj
*_i32(a,uint32(c)+88)=ci
*_i32(a,uint32(c)+84)=g
*_i32(a,uint32(c)+80)=ar
Fn24497(m,l1,8444298,c+80)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
d=g
goto b
as:ce= *_i32(a,uint32(ap)+4)
if ce<=0{d=g
goto b
}
cf= *(*int32)(unsafe.Add(a,_consts[181]))
if 0<cf{goto at
}
d=g
goto b
au:ch= *_i32(a,uint32(aq<<2)+uint32(_consts[184]))
ar=ch
goto av
S:cm= *_i32(a,uint32(at)+4)
if cm<=0{d=n
goto b
}
cn= *(*int32)(unsafe.Add(a,_consts[181]))
if 0<cn{goto T
}
d=n
goto b
U:cp= *_i32(a,uint32(au<<2)+uint32(_consts[184]))
av=cp
goto V
H:ay=Fn25247(m,l1,ax)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if ay==0{goto aw
}
Fn25249(m,l1,e)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
h=ay
goto d
aw:h=0
goto d
I:cv=int32(*_u8(a,uint32(b)+72))
if cv&32!=0{goto ax
}
ay:cz=int32(*_u8(a,uint32(b)+68))
if cz&3==0{h=d
goto d
}
az= *_i32(a,uint32(b)+4)
cA= *_i32(a,uint32(az)+4)
cB=int32(*_u16(a,uint32(az)+20))
*_i32(a,uint32(c)+4)=cB
*_i32(a,uint32(c))=cA
Fn24486(m,l1,8444607,c)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
h=d
goto d
ax:cw=int32(*_u8(a,uint32(b)+68))
cx= *_i32(a,uint32(b)+4)
Fn25248(m,l1,cw,cx)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto ay
J:h=0
goto d
o:E= *_i32(a,uint32(e))
if E==0{goto c
}
aF=int32(*_u8(a,uint32(e)+30))
if aF&2!=0{goto c
}
cO=aF|2
*_u8(a,uint32(e)+30)=uint8(cO)
cP=int32(*_u8(a,uint32(l0)+16))
if cP!=0{p=E
goto r
}
if aB==0{p=E
goto r
}
aG= *_i32(a,uint32(l0)+12)
cQ= *_i32(a,uint32(aG)+440)
*_i32(a,uint32(aG)+440)=cQ|16777216
Fn24812(m,l1,4)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(e))
p=cS
r:if l1==0{goto c
}
cT=int32(*_u8(a,uint32(l1)+1075))
if cT&64==0{goto c
}
aH= *_i32(a,uint32(l0)+8)
aI= *_i32(a,uint32(l1)+2064)
if aI!=0{goto az
}
aA:cV=int32(*_u8(a,uint32(p)+37))
if cV==0{goto c
}
F=p+37
cW=m.G0
w=cW-32
m.G0=w
aJ=1
cX=Fn25401(m,aJ,F,w+28)
a=m.M
if cX<=0{goto aB
}
aK=aJ
aC:m.G0=w+32
if aK!=0{goto c
}
aL= *_i32(a,uint32(aH)+4)
cZ=int32(*_u8(a,uint32(aL)+22))
if cZ&1!=0{goto aD
}
G=f- -64
*_i32(a,uint32(G)+12)=1024
*_i32(a,uint32(G)+8)=0
*_i64(a,uint32(G))=0
c6=int32(*_u8(a,uint32(aH)+28))
if c6&3!=0{goto aE
}
aF:Fn25153(m,f- -64)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
c:q= *_i32(a,uint32(l0)+8)
dg= *_i32(a,uint32(q)+8)
if dg!=0{goto f
}
dh= *_i32(a,uint32(q))
if dh!=0{goto f
}
di=int32(*_u8(a,uint32(q)+28))
if di&3==0{goto f
}
dj= *_i32(a,uint32(q)+24)
aO=l1+1744
aG:aP=1
r= *_i32(a,uint32(aO))
if r==0{H=aP
goto s
}
dk= *_i32(a,uint32(r)+64)
if dk!=dj{aO=r
goto aG
}
dl=int32(*_u8(a,uint32(r)+72))
if dl&8!=0{H=aP
goto s
}
dm=int32(*_u8(a,uint32(r)+68))
aQ=dm&2
dn=int32(*_u8(a,uint32(r)+69))
H=base.B2i32(aQ&dn==aQ)
s:if H!=0{goto f
}
x=l1+1096
Fn25425(m,x)
a=m.M
dQ= *_i64(a,uint32(q)+16)
do= *_i32(a,uint32(q)+24)
aR=l1+1744
aH:y= *_i32(a,uint32(aR))
if y==0{a0=300000
goto aI
}
dp= *_i32(a,uint32(y)+64)
if dp!=do{aR=y
goto aH
}
aS=y+24
dR= *_i64(a,uint32(x))
dS= *_i64(a,uint32(aS))
N=dR-dS
if 9223372036854774<N{goto aJ
}
if N< -9223372036854774{goto aK
}
dq= *_i32(a,uint32(x)+8)
dr= *_i32(a,uint32(aS)+8)
ds=base.I32_div_s(dq-dr,int32(1000))
O=base.I64_extend_i32_s(ds)+N*1000
t:a0=O
aI:P=dQ-a0
if P<=0{goto f
}
if l1==0{goto h
}
dt=int32(*_u8(a,uint32(l1)+1075))
if dt&64==0{goto h
}
aT= *_i32(a,uint32(l1)+2064)
if aT!=0{goto aL
}
aM:dv= *_i32(a,uint32(l0))
dw= *_i32(a,uint32(dv)+8)
if dw<=0{goto h
}
aU=int32(*_u8(a,uint32(q)+28))
if uint32(aU)<=7{goto aN
}
aV=9335120
aO: *_i64(a,uint32(f)+24)=P
*_i32(a,uint32(f)+16)=aV
Fn24491(m,l1,l0,8496501,f+16)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
h:Fn24764(m,l1,3,P,x)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto j
K:cH= *_i32(a,uint32(aC)+4)
if cH<=0{k=o
goto e
}
goto L
M:cK= *_i32(a,uint32(aD<<2)+uint32(_consts[184]))
aE=cK
goto N
az:cU= *_i32(a,uint32(aI)+4)
if cU<=0{goto c
}
goto aA
aB:cY=Fn25401(m,2,F,w+12)
a=m.M
aK=base.B2i32(0<cY)
goto aC
aD:c0=int32(*_u8(a,uint32(l1)+1075))
if c0&64==0{goto c
}
aM= *_i32(a,uint32(l1)+2064)
if aM!=0{goto aP
}
aQ:c2= *_i32(a,uint32(l0))
c3= *_i32(a,uint32(c2)+8)
if c3<=0{goto c
}
c4= *_i32(a,uint32(aL)+4)
*_i32(a,uint32(f)+48)=c4
Fn24491(m,l1,l0,8609692,f+48)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto c
aP:c1= *_i32(a,uint32(aM)+4)
if c1<=0{goto c
}
goto aQ
aE:c7=int32(*_u8(a,uint32(l1)+1075))
if c7&64==0{goto u
}
aN= *_i32(a,uint32(l1)+2064)
if aN!=0{goto aR
}
aS:c9=int32(*_u16(a,uint32(p)+32))
*_i32(a,uint32(f)+36)=c9
*_i32(a,uint32(f)+32)=F
Fn24489(m,l1,9476823,f+32)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
u:db= *_i32(a,uint32(p))
Fn25236(m,l1,f- -64,9614711,2,db)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *_i32(a,uint32(p))
Fn25236(m,l1,f- -64,9614718,1,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto aF
aR:c8= *_i32(a,uint32(aN)+4)
if c8<=0{goto u
}
goto aS
f:I= *_i32(a,uint32(l0)+4)
if I==0{goto v
}
dA=int32(*_u8(a,uint32(I)+17))
if dA&1!=0{goto v
}
J=Fn24311(m,I,l1,f- -64)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if J!=0{k=J
goto e
}
dC=int32(*_u8(a,uint32(f)+64))
if dC&1==0{k=J
goto e
}
v:if l1==0{goto i
}
dD=int32(*_u8(a,uint32(l1)+1075))
if dD&64==0{goto i
}
aW= *_i32(a,uint32(l1)+2064)
if aW!=0{goto aT
}
aU:dF= *_i32(a,uint32(l0))
dG= *_i32(a,uint32(dF)+8)
if dG<=0{goto i
}
Fn24491(m,l1,l0,8435787,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
i:aX=1
*_u8(a,uint32(l2))=uint8(aX)
dI=int32(*_u8(a,uint32(l0)+17))
dJ=dI|aX
*_u8(a,uint32(l0)+17)=uint8(dJ)
aY= *_i32(a,uint32(e)+24)
z= *_i32(a,uint32(l1)+1744)
if z==0{goto w
}
dK= *_i32(a,uint32(z)+64)
if aY==dK{goto aV
}
K=z
aW:A= *_i32(a,uint32(K))
if A==0{goto w
}
dL= *_i32(a,uint32(A)+64)
if dL!=aY{K=A
goto aW
}
aZ=K
L=A
aX:dM= *_i32(a,uint32(L))
*_i32(a,uint32(aZ))=dM
Fn25260(m,l1,L)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
w:goto j
aJ:O=9223372036854775807
goto t
aK:O=int64(-9223372036854775807-1)
goto t
aL:du= *_i32(a,uint32(aT)+4)
if du<=0{goto h
}
goto aM
aN:dx= *_i32(a,uint32(aU<<2)+uint32(_consts[184]))
aV=dx
goto aO
aT:dE= *_i32(a,uint32(aW)+4)
if dE<=0{goto i
}
goto aU
aV:aZ=l1+1744
L=z
goto aX
}
func Fn25515(m*base.Module,l0 int32)int32{a:=m.M
var t,b,j,bI,bJ,bK,bL,bM,u,bN,S,T,U,bO,V,bP int32
var W,p,bQ,bR,X,Y,Z,bS,d,bT,aa,i,ab,bU,bV,bW int32
var bX,bY,ac,v,bZ,b0,b1,b2,b3,b4,ad,b5,b6,b7,b8,b9 int32
var ae,w,ca,cb,cc,af,cd,ag,ce,cf,cg,ch,ci,ah,x,cj int32
var ck,cl,ai,cm,aj,ak,al,cn,am,co,an,q,cp,cq,ao,ap int32
var aq,cr,y,cs,ar,ct,as,cu,at,cv,au,cw,cx,cy,cz,cA int32
var av,z,cB,cC,cD,aw,ax,cE,ay,cF,cG,cH,cI,az,cJ,aA int32
var A,cK,cL,cM,cN,aB,cO,cP,cQ,cR,B,cS,aC,cT,cU,cV int32
var C,aD,cW,cX,cY,aE,cZ,aF,c0,aG,aH,h,c,c1,c2,aI int32
var aJ,c3,c4,c5,c6,c7,aK,D,c8,c9,da,db,aL,dc,dd,de int32
var df,dg,aM,E,dh,di,dj,dk,aN,dl,aO,dm,dn,do,dp,dq int32
var aP,F,dr,ds,dt,du,dv,G,dw,aQ,dx,dy,dz,dA,dB,aR int32
var dC,dD,dE,aS,aT,dF,aU,dG,aV,aW,k,dH,g,aX,dI,aY int32
var dJ,aZ,dK,dL,a0,dM,dN,dO,dP,dQ,H,dR,dS,dT,a1,a2 int32
var dU,a3,dV,a4,a5,a6,dW,l,I,a7,dX,dY,dZ,d0,d1,a8 int32
var J,d2,d3,d4,d5,a9,d6,d7,d8,d9,ea,K,eb,ec,ed,ba int32
var ee,ef,eg,f,eh,n,ei,ej,r,bb,ek,el,bc,bd,em,en int32
var eo,ep,eq,be,L,er,bf,es,et,eu,ev,bg,bh,ew,bi,ex int32
var bj,bk,ey,bl,bm,ez,bn,eA,bo,bp,o,e int32
var bq,eB,br,N,bs,bt,eC,bu,eD,bv,O,bw,bx,eE,by,bz int64
var eF,eG,bA,s,P,Q,R,bB,eH,eI,bC,bD,eJ,bE,bF,bG int64
var bH int64
t= *_i32(a,uint32(l0)+436)
b=l0+368
j=l0+384
bI=int32(*_u8(a,uint32(b)+9))
if bI&32!=0{goto w
}
*_i32(a,uint32(j)+8)=0
*_i64(a,uint32(j))=68719476736
x: *_i64(a,uint32(b)+28)=0
bq=int64(*_i32(a,uint32(l0)+372))
bN= *_i32(a,uint32(l0)+24)
if bN==0{goto o
}
S= *_i32(a,uint32(l0)+4)
eB= *_i64(a,uint32(l0)+16)
br=eB^bq
N=33
bs=(int64(uint64(br)>>(uint(N)%64))^br)* -49064778989728563
bt=(int64(uint64(bs)>>(uint(N)%64))^bs)* -4265267296055464877
T= *_i32(a,uint32(l0)+28)
U=base.I32_wrap_i64(int64(uint64(int64(uint64(bt)>>(uint(N)%64))^bt)>>(uint(base.I64_extend_i32_u(64-T))%64)))
bO= *_i32(a,uint32(S+U<<2))
if bO==0{goto o
}
V= -1
bP= *_i32(a,uint32(l0))
W=1
p=U
y:eC= *_i64(a,uint32(bP+p<<3))
if bq==eC{goto z
}
X=1
Y=W+X
Z=(p+X)&int32(int64(V<<(uint(T)%32))^int64(V))
bS= *_i32(a,uint32(S+Z<<2))
if uint32(Y)<=uint32(bS){W=Y
p=Z
goto y
}
o:d=0
A:if d!=0{goto B
}
C:aa=0
*_i32(a,uint32(l0)+404)=aa
i= *_i32(a,uint32(b)+4)
if i==aa{goto D
}
b2=int32(*_u8(a,uint32(l0)+1623))
if b2==0{goto E
}
af=i&1
if af!=0{goto F
}
G:if af==0{goto H
}
ai= -103
bu=base.I64_extend_i32_s(i)
cm= *_i32(a,uint32(l0)+24)
if cm==0{goto p
}
aj= *_i32(a,uint32(l0)+4)
eD= *_i64(a,uint32(l0)+16)
bv=eD^bu
O=33
bw=(int64(uint64(bv)>>(uint(O)%64))^bv)* -49064778989728563
bx=(int64(uint64(bw)>>(uint(O)%64))^bw)* -4265267296055464877
ak= *_i32(a,uint32(l0)+28)
al=base.I32_wrap_i64(int64(uint64(int64(uint64(bx)>>(uint(O)%64))^bx)>>(uint(base.I64_extend_i32_u(64-ak))%64)))
cn= *_i32(a,uint32(aj+al<<2))
if cn==0{goto p
}
am= -1
co= *_i32(a,uint32(l0))
an=1
q=al
I:eE= *_i64(a,uint32(co+q<<3))
if bu==eE{goto J
}
ao=1
ap=an+ao
aq=(q+ao)&int32(int64(am<<(uint(ak)%32))^int64(am))
cr= *_i32(a,uint32(aj+aq<<2))
if uint32(ap)<=uint32(cr){an=ap
q=aq
goto I
}
p:y=0
K:if y==0{h=ai
goto e
}
cs=int32(*_u8(a,uint32(y)+93))
if cs&1==0{h=ai
goto e
}
ar=Fn25500(m,l0,b,-510,9049183)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if-901<ar{goto L
}
as=ar
M:c=as
b:return c
w:bJ= *_i32(a,uint32(t))
bK=Fn2322(m,bJ)
a=m.M
bL=int32(*_u8(a,uint32(t)+4))
bM=int32(*_u8(a,uint32(t)))
u=0
*_u16(a,uint32(j)+9)=uint16(u)
*_i32(a,uint32(j)+4)=bL+1
*_i32(a,uint32(j))=bK&2147483647
*_u8(a,uint32(j)+11)=uint8(u)
*_u8(a,uint32(j)+8)=uint8(base.B2i32(int32(uint32(bM)>>7)!=u))
goto x
N:c1= *_i32(a,uint32(d))
switch c1-1{case 0:goto O
default:case 3:goto P
}
q: *_i32(a,uint32(l0)+404)=3
I= *_i32(a,uint32(b)+4)
if I==0{goto Q
}
d5=int32(*_u8(a,uint32(d)+93))
if d5&1!=0{goto R
}
ba=int32(*_u8(a,uint32(l0)+1623))
ee=int32(*_u8(a,uint32(d)+88))
if ee&128==0{goto S
}
if ba!=0{goto r
}
ef= *_i32(a,uint32(d)+84)
if uint32(ef-200)<100{goto r
}
if I&1!=0{goto s
}
T:ey= *_i32(a,uint32(d))
if ey==3{e= -103
goto c
}
bl=0
bm= *_i32(a,uint32(l0)+1260)
if bm==bl{e=bl
goto c
}
ez= *_i32(a,uint32(l0)+1352)
bn=m.T0[bm].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,ez)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if bn!=0{goto U
}
bo=0
V:if bn== -521{goto W
}
bp=bo
X:o=bp
j:e=o
c:return e
z:bQ= *_i32(a,uint32(l0)+8)
bR= *_i32(a,uint32(bQ+p<<2))
d=bR
goto A
B:bT=int32(*_u8(a,uint32(d)+92))
if bT&2==0{goto N
}
goto C
e:c=h
goto b
Y:cN= *_i32(a,uint32(l0)+1608)
if uint32(cN)<=uint32(at){goto Z
}
aD=0
cW=Fn25484(m,l0,ax,1,aD)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW==0{c= -901
goto b
}
cY= *_i32(a,uint32(l0)+1496)
*_i32(a,uint32(l0)+1500)=cY
aE= *_i32(a,uint32(l0)+1260)
if aE==0{h=aD
goto e
}
cZ= *_i32(a,uint32(l0)+1352)
aF=m.T0[aE].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,cZ)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if aF!=0{goto aa
}
aG=0
ab:if aF== -521{goto ac
}
aH=aG
ad:h=aH
goto e
f:c= -103
goto b
D:ab= *_i32(a,uint32(l0)+1236)
if ab==0{goto ae
}
bU= *_i32(a,uint32(l0)+1352)
bV=m.T0[ab].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,bU)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!=0{c= -902
goto b
}
ae:bX=int32(*_u8(a,uint32(l0)+1624))
if bX&1!=0{goto f
}
*_i32(a,uint32(l0)+492)=15
bY= *_i32(a,uint32(l0)+1500)
ac=1
v=Fn25474(m,l0,bY,ac,9436254,31,ac)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if v==0{goto af
}
if-901<v{goto f
}
h=v
goto e
a:return 0
af:b0=int32(*_u8(a,uint32(l0)+1624))
b1=b0|1
*_u8(a,uint32(l0)+1624)=uint8(b1)
c= -103
goto b
E:if i&1==0{goto ag
}
b4= *_i32(a,uint32(l0)+1492)
if!(b4<i){c= -103
goto b
}
ah:ad= *_i32(a,uint32(l0)+1236)
if ad==0{goto t
}
b5= *_i32(a,uint32(l0)+1352)
b6=m.T0[ad].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{goto t
}
c= -902
goto b
ag:b3= *_i32(a,uint32(l0)+1496)
if b3<i{goto ah
}
c= -103
goto b
t:b8=int32(*_u8(a,uint32(l0)+1624))
if b8&1!=0{goto f
}
*_i32(a,uint32(l0)+492)=15
b9= *_i32(a,uint32(l0)+1500)
ae=1
w=Fn25474(m,l0,b9,ae,8463544,40,ae)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if w==0{goto ai
}
if-901<w{goto f
}
h=w
goto e
ai:cb=int32(*_u8(a,uint32(l0)+1624))
cc=cb|1
*_u8(a,uint32(l0)+1624)=uint8(cc)
c= -103
goto b
aj: *_i32(a,uint32(l0)+1496)=i
cu= *_i32(a,uint32(l0)+1580)
at= *_i32(a,uint32(l0)+1436)
cv= *_i32(a,uint32(l0)+1440)
if uint32(cu)<=uint32(at-cv){goto ak
}
aw=int32(*_u8(a,uint32(l0)+1624))
if aw&5!=0{c= -103
goto b
}
ax= *_i32(a,uint32(b)+4)
cE= *_i32(a,uint32(b)+16)
if ax!=cE{goto Y
}
ay= *_i32(a,uint32(l0)+1236)
if ay!=0{goto al
}
az=aw
am:if az&1!=0{goto f
}
*_i32(a,uint32(l0)+492)=15
cJ= *_i32(a,uint32(l0)+1500)
aA=1
A=Fn25474(m,l0,cJ,aA,8866208,33,aA)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if A==0{goto an
}
if A< -900{h=A
goto e
}
goto f
F:cd= *_i32(a,uint32(l0)+1496)
if cd<i{goto aj
}
goto G
H:ag= *_i32(a,uint32(l0)+1236)
if ag==0{goto ao
}
ce= *_i32(a,uint32(l0)+1352)
cf=m.T0[ag].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{c= -902
goto b
}
ao:ch=int32(*_u8(a,uint32(l0)+1624))
if ch&1!=0{goto f
}
*_i32(a,uint32(l0)+492)=15
ci= *_i32(a,uint32(l0)+1500)
ah=1
x=Fn25474(m,l0,ci,ah,9020553,34,ah)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if x==0{goto ap
}
if-901<x{goto f
}
h=x
goto e
ap:ck=int32(*_u8(a,uint32(l0)+1624))
cl=ck|1
*_u8(a,uint32(l0)+1624)=uint8(cl)
c= -103
goto b
J:cp= *_i32(a,uint32(l0)+8)
cq= *_i32(a,uint32(cp+q<<2))
y=cq
goto K
L:as= -103
goto M
ak:au= *_i32(a,uint32(l0)+1236)
if au==0{goto aq
}
cw= *_i32(a,uint32(l0)+1352)
cx=m.T0[au].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,cw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=0{c= -902
goto b
}
aq:cz=int32(*_u8(a,uint32(l0)+1624))
if cz&1!=0{goto f
}
*_i32(a,uint32(l0)+492)=15
cA= *_i32(a,uint32(l0)+1500)
av=1
z=Fn25474(m,l0,cA,av,9074801,48,av)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if z==0{goto ar
}
if-901<z{goto f
}
h=z
goto e
ar:cC=int32(*_u8(a,uint32(l0)+1624))
cD=cC|1
*_u8(a,uint32(l0)+1624)=uint8(cD)
c= -103
goto b
al:cF= *_i32(a,uint32(l0)+1352)
cG=m.T0[ay].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,cF)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG!=0{c= -902
goto b
}
cI=int32(*_u8(a,uint32(l0)+1624))
az=cI
goto am
an:cL=int32(*_u8(a,uint32(l0)+1624))
cM=cL|1
*_u8(a,uint32(l0)+1624)=uint8(cM)
c= -103
goto b
Z:aB=Fn25501(m,l0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if aB!=0{h=aB
goto e
}
cP= *_i32(a,uint32(l0)+492)
if cP==15{c=0
goto b
}
cQ= *_i32(a,uint32(b)+4)
cR=int32(*(*uint8)(unsafe.Add(a,_consts[185])))
B=Fn25485(m,l0,cQ,cR,1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if B==0{goto as
}
if B< -900{C=B
goto u
}
v:C= -103
u:c=C
goto b
as:aC= *_i32(a,uint32(l0)+1236)
if aC==0{goto v
}
cT= *_i32(a,uint32(l0)+1352)
cU=m.T0[aC].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-533,cT)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU==0{goto v
}
C= -902
goto u
aa:aG= -902
goto ab
ac:aH= -521
goto ad
O:aX= *_i32(a,uint32(l0)+372)
if aX==0{goto q
}
dI=int32(*_u8(a,uint32(l0)+1623))
if(base.B2i32(dI==0)^aX)&1!=0{goto q
}
aY=1
*_i32(a,uint32(l0)+404)=aY
dJ= *_i32(a,uint32(d))
if dJ!=aY{goto l
}
aZ= *_i32(a,uint32(b)+4)
if aZ==0{goto l
}
dK=int32(*_u8(a,uint32(l0)+1623))
if base.B2i32(dK==0)!=aZ&1{goto l
}
dL=int32(*_u8(a,uint32(d)+93))
if dL&1!=0{goto at
}
*_i32(a,uint32(d))=2
a1=0
a2= *_i32(a,uint32(l0)+1260)
if a2==a1{l=a1
goto k
}
dU= *_i32(a,uint32(l0)+1352)
a3=m.T0[a2].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,dU)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if a3!=0{goto au
}
a4=0
av:if a3== -521{goto aw
}
a5=a4
ax:a6=a5
ay:l=a6
k:return l
P: *_i32(a,uint32(l0)+404)=2
c2= *_i32(a,uint32(d))
if c2==4{goto az
}
Fn37790(m,9314771,9125777,4164,9026353)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:return g
az:aI= *_i32(a,uint32(b)+4)
if aI==0{goto aA
}
db=int32(*_u8(a,uint32(l0)+1623))
if db!=0{goto aB
}
dk= *_i32(a,uint32(l0)+1580)
aN= *_i32(a,uint32(l0)+1436)
dl= *_i32(a,uint32(l0)+1440)
if uint32(dk)<=uint32(aN-dl){goto aC
}
du=int32(*_u8(a,uint32(l0)+1624))
if du&5!=0{g= -103
goto d
}
dv= *_i32(a,uint32(l0)+1608)
if uint32(aN)<uint32(dv){goto aD
}
G=Fn25485(m,l0,aI,7,1)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if G==0{goto aE
}
if G< -900{k=G
goto i
}
g:g= -103
goto d
i:g=k
goto d
aD: *_i32(a,uint32(d))=2
dA=int32(*_u8(a,uint32(d)+92))
dB=dA&254
*_u8(a,uint32(d)+92)=uint8(dB)
aR= *_i32(a,uint32(d)+56)
if aR!=0{goto aF
}
aG:dD= *_i32(a,uint32(l0)+1444)
*_i32(a,uint32(l0)+1444)=dD-1
aH:dE= *_i32(a,uint32(l0)+1436)
*_i32(a,uint32(l0)+1436)=dE+1
aS=0
aT= *_i32(a,uint32(l0)+1260)
if aT==aS{g=aS
goto d
}
dF= *_i32(a,uint32(l0)+1352)
aU=m.T0[aT].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,dF)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if aU!=0{goto aI
}
aV=0
aJ:if aU== -521{goto aK
}
aW=aV
aL:k=aW
goto i
aA:aJ= *_i32(a,uint32(l0)+1236)
if aJ==0{goto aM
}
c3= *_i32(a,uint32(l0)+1352)
c4=m.T0[aJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,c3)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if c4!=0{g= -902
goto d
}
aM:c6=int32(*_u8(a,uint32(l0)+1624))
if c6&1!=0{goto g
}
*_i32(a,uint32(l0)+492)=15
c7= *_i32(a,uint32(l0)+1500)
aK=1
D=Fn25474(m,l0,c7,aK,9436286,37,aK)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if D==0{goto aN
}
if-901<D{goto g
}
k=D
goto i
aN:c9=int32(*_u8(a,uint32(l0)+1624))
da=c9|1
*_u8(a,uint32(l0)+1624)=uint8(da)
g= -103
goto d
aB:aL= *_i32(a,uint32(l0)+1236)
if aL==0{goto aO
}
dc= *_i32(a,uint32(l0)+1352)
dd=m.T0[aL].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,dc)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd!=0{g= -902
goto d
}
aO:df=int32(*_u8(a,uint32(l0)+1624))
if df&1!=0{goto g
}
*_i32(a,uint32(l0)+492)=15
dg= *_i32(a,uint32(l0)+1500)
aM=1
E=Fn25474(m,l0,dg,aM,8892510,57,aM)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if E==0{goto aP
}
if-901<E{goto g
}
k=E
goto i
aP:di=int32(*_u8(a,uint32(l0)+1624))
dj=di|1
*_u8(a,uint32(l0)+1624)=uint8(dj)
g= -103
goto d
aC:aO= *_i32(a,uint32(l0)+1236)
if aO==0{goto aQ
}
dm= *_i32(a,uint32(l0)+1352)
dn=m.T0[aO].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,dm)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn!=0{g= -902
goto d
}
aQ:dp=int32(*_u8(a,uint32(l0)+1624))
if dp&1!=0{goto g
}
*_i32(a,uint32(l0)+492)=15
dq= *_i32(a,uint32(l0)+1500)
aP=1
F=Fn25474(m,l0,dq,aP,9074850,54,aP)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if F==0{goto aR
}
if-901<F{goto g
}
k=F
goto i
aR:ds=int32(*_u8(a,uint32(l0)+1624))
dt=ds|1
*_u8(a,uint32(l0)+1624)=uint8(dt)
g= -103
goto d
aE:aQ= *_i32(a,uint32(l0)+1236)
if aQ==0{goto g
}
dx= *_i32(a,uint32(l0)+1352)
dy=m.T0[aQ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-533,dx)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if dy==0{goto g
}
g= -902
goto d
aF:dC=int32(*_u8(a,uint32(l0)+1623))
if base.B2i32(dC==0)==aR&1{goto aH
}
goto aG
aI:aV= -902
goto aJ
aK:aW= -521
goto aL
l:Fn37790(m,9532337,9125777,4135,9026308)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
at:a0= *_i32(a,uint32(l0)+1236)
if a0==0{goto aS
}
dM= *_i32(a,uint32(l0)+1352)
dN=m.T0[a0].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-510,dM)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{l= -902
goto k
}
aS:dP=int32(*_u8(a,uint32(l0)+1624))
if dP&1==0{goto aT
}
aU:l= -103
goto k
aT: *_i32(a,uint32(l0)+492)=15
dQ= *_i32(a,uint32(l0)+1500)
H=Fn25474(m,l0,dQ,5,9049183,22,1)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if H==0{goto aV
}
if H< -900{a6=H
goto ay
}
goto aU
aV:dS=int32(*_u8(a,uint32(l0)+1624))
dT=dS|1
*_u8(a,uint32(l0)+1624)=uint8(dT)
l= -103
goto k
au:a4= -902
goto av
aw:a5= -521
goto ax
s:ev= *_i32(a,uint32(d))
if ev!=2{e= -103
goto c
}
bg=0
bh= *_i32(a,uint32(l0)+1260)
if bh==bg{e=bg
goto c
}
ew= *_i32(a,uint32(l0)+1352)
bi=m.T0[bh].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,ew)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if bi!=0{goto aW
}
bj=0
aX:if bi== -521{goto aY
}
bk=bj
aZ:e=bk
goto c
S:if(base.B2i32(ba==0)^I)&1!=0{goto T
}
goto s
h:e= -103
goto c
Q:a7= *_i32(a,uint32(l0)+1236)
if a7==0{goto a0
}
dX= *_i32(a,uint32(l0)+1352)
dY=m.T0[a7].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,dX)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if dY!=0{e= -902
goto c
}
a0:d0=int32(*_u8(a,uint32(l0)+1624))
if d0&1!=0{goto h
}
*_i32(a,uint32(l0)+492)=15
d1= *_i32(a,uint32(l0)+1500)
a8=1
J=Fn25474(m,l0,d1,a8,9436300,23,a8)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if J==0{goto a1
}
if-901<J{goto h
}
o=J
goto j
a1:d3=int32(*_u8(a,uint32(l0)+1624))
d4=d3|1
*_u8(a,uint32(l0)+1624)=uint8(d4)
e= -103
goto c
R:a9= *_i32(a,uint32(l0)+1236)
if a9==0{goto a2
}
d6= *_i32(a,uint32(l0)+1352)
d7=m.T0[a9].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-510,d6)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if d7!=0{e= -902
goto c
}
a2:d9=int32(*_u8(a,uint32(l0)+1624))
if d9&1!=0{goto h
}
*_i32(a,uint32(l0)+492)=15
ea= *_i32(a,uint32(l0)+1500)
K=Fn25474(m,l0,ea,5,9049183,22,1)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if K==0{goto a3
}
if-901<K{goto h
}
o=K
goto j
a3:ec=int32(*_u8(a,uint32(l0)+1624))
ed=ec|1
*_u8(a,uint32(l0)+1624)=uint8(ed)
e= -103
goto c
r:eg=int32(*_u8(a,uint32(l0)+1624))
if eg&1!=0{goto m
}
f=l0+1392
eh=m.G0
n=eh-16
m.G0=n
ei=Fn37733(m,26781864,n)
a=m.M
if ei== -1{goto a4
}
eF=int64(*_i32(a,uint32(n)+8))
eG= *_i64(a,uint32(n))
bA=eF+eG*1000000000
a5:m.G0=n+16
s=base.I64_div_u_s(bA,int64(1000000000))
ej=m.G0
r=ej-16
m.G0=r
P= *_i64(a,uint32(f)+24)
if s==P{goto n
}
*_i64(a,uint32(f)+24)=s
if uint64(s)<=uint64(P){goto a6
}
Q=s-P
a7:R=0
bB= *_i64(a,uint32(f)+8)
Fn38032(m,r,Q,R,bB,R)
a=m.M
eH= *_i64(a,uint32(r)+8)
if eH!=R{goto a8
}
bC= *_i64(a,uint32(f)+16)
bD=Q*bB
if uint64(bD^-1)<uint64(bC){goto a9
}
bE=bD+bC
bF= *_i64(a,uint32(f))
if uint64(bE)<uint64(bF){goto ba
}
bG=bF
bb: *_i64(a,uint32(f)+16)=bG
n:m.G0=r+16
bH= *_i64(a,uint32(f)+16)
if bH!=0{goto bc
}
bb= -1
bd:if bb==0{goto m
}
ek=int32(*_u8(a,uint32(l0)+1624))
if ek&1!=0{goto m
}
*_i32(a,uint32(l0)+492)=15
el= *_i32(a,uint32(l0)+1500)
bc=0
bd=Fn25474(m,l0,el,11,bc,bc,1)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if bd!=0{o=bd
goto j
}
en=int32(*_u8(a,uint32(l0)+1624))
eo=en|1
*_u8(a,uint32(l0)+1624)=uint8(eo)
m:ep= *_i32(a,uint32(l0)+492)
if ep==15{e=0
goto c
}
eq= *_i32(a,uint32(b)+4)
be=1
L=Fn25485(m,l0,eq,be,be)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if L==0{goto be
}
if L< -900{o=L
goto j
}
goto h
a4:by=Fn37737(m,0)
a=m.M
if by!= -1{goto bf
}
bz=0
bg:bA=bz
goto a5
bf:bz=by*1000000000
goto bg
a6:Q=1
goto a7
a8:eI= *_i64(a,uint32(f))
*_i64(a,uint32(f)+16)=eI
goto n
a9:eJ= *_i64(a,uint32(f))
*_i64(a,uint32(f)+16)=eJ
goto n
ba:bG=bE
goto bb
bc: *_i64(a,uint32(f)+16)=bH-1
bb=0
goto bd
be:bf= *_i32(a,uint32(l0)+1236)
if bf==0{goto h
}
es= *_i32(a,uint32(l0)+1352)
et=m.T0[bf].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,-505,es)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if et==0{goto h
}
e= -902
goto c
aW:bj= -902
goto aX
aY:bk= -521
goto aZ
U:bo= -902
goto V
W:bp= -521
goto X
}
func Fn27439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var A,cU,b,a7,cV,n,a8,i,cW,f,d,a9,ba,L,bb,ag int32
var cX,cY,bc,k,l,bd,g,be,bf,N,t,cZ,bg,ah,c0,bh int32
var e,B,ai,c1,c2,bi,bj,c3,c4,u,o,bk,bl,c5,c6,bm int32
var bn,c7,bo,bp,c8,c9,bq,p,aj,br,bs,O,P,Q,ak,bt int32
var C,al,R,bu,am,an,da,db,dc,bv,dd,de,bw,df,dg,ao int32
var bx,dh,by,di,bz,dj,dk,dl,dm,dn,do,bA,S,T,bB,dp int32
var bC,bD,bE,dq,bF,bG,bH,bI,D,bJ,U,ap,v,bK,bL,bM int32
var bN,bO,E,dr,F,ds,dt,aq,w,du,dv,dw,q,dx,dy,bP int32
var ar,bQ,bR,bS,bT,bU,bV,bW,bX,V,W,bY,bZ,dz,dA,dB int32
var dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,b0,dN,dO,dP,dQ int32
var b1,b2,dR,b3,X,as,dS,dT,at,b4,Y,dU,dV,b5,dW,au int32
var dX,dY,dZ,b6,d0,c,av,b7,aw,b8,ax,ay,az,aA,aB,aC int32
var aD,aE,aF,aG,aH,d1,d2,d3,d4,d5,d6,r,s,b9,aI,ca int32
var aJ,aK,aL,cb,G,d7,H,d8,d9,aM,cc,aN,aO,x,cd,ce int32
var ea,cf,cg,eb,ec,ed,ee,aP,ef,eg,eh,ch,ci,ei,ej,cj int32
var ck,cl,cm,cn,I,ek,aQ,aR,co,el,em,cp,en,eo,cq,ep int32
var aS,cr,Z,aT,aU,cs,ct,cu,cv,cw,eq,er,cx int32
var es,J,cy,j,aa,ab,aV,aW,ac,ad,aX,aY,aZ,a0,a1,a2 int64
var cz,cA,cB,et,K,cC,cD,cE,cF,cG,cH,cI,cJ,eu,ev,ew int64
var cK,cL,cM,a3,ex,ey,ez int64
var h,a4,ae,cN,cO,cP,y,cQ,cR,a5,cS,a6,z,cT,af,eA float64
var eB float64
_=ea
A=0
cU=m.G0
b=cU-240
m.G0=b
a7= *_i32(a,uint32(l0)+uint32(_consts[186]))
cV= *_i32(a,uint32(a7)+40)
n= *_i32(a,uint32(a7)+32)
a8=b+80
base.MemoryFill(m,a8,A,int32(160))
*_i32(a,uint32(l2)+4048)=b+76
*_i32(a,uint32(b)+76)=a8
i=int32(*_u8(a,uint32(l0)+uint32(_consts[187])))
cW= *_i32(a,uint32(l2)+uint32(_consts[188]))
*_i32(a,uint32(b)+68)=cW
f=int32(*_u8(a,uint32(i)+uint32(_consts[189])))
d= *_i32(a,uint32(f<<2)+uint32(_consts[190]))
if A<d{goto p
}
a9=A
q:ba=1
L=d*d
if uint32(L)<=uint32(ba){goto r
}
bb=L
s:ag=1
cX= *_i32(a,uint32(l2)+uint32(_consts[167]))
cY= *_i32(a,uint32(cX)+140)
bc=int32(uint32(cY)>>3)&ag
*_i32(a,uint32(b)+72)=bc
if bc!=0{goto t
}
k=l10
u:l=1
bd=0
g=int32(*_u8(a,uint32(i)+uint32(_consts[191])))
be=2
bf=g<<(uint(be)%32)
N=base.I32_div_s(l3,g)
t=f<<7
cZ= *_i32(a,uint32(l0))
bg=cZ+80392
ah= *_i32(a,uint32(l0)+uint32(_consts[192]))
c0=base.I32_div_s(ah+8,int32(16))
bh=cV+l3*n<<(uint(be)%32)
e=A
B=A
ai=bh
v:if e<ah{goto w
}
*_i32(a,uint32(l2)+4048)=0
m.G0=b+240
return
p:a9=d
goto q
r:bb=ba
goto s
t:k=int32(uint32(l10)>>(uint(ag)%32))
goto u
x:eb=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if eb!=0{goto y
}
cK=aa
cL=aV
cM=aW
z:cr=0
*_i32(a,uint32(l6))=cr
*_i64(a,uint32(c)+40)=base.I64_extend_i32_s(v)
a3=base.I64_extend_i32_s(q)
ex=base.I64_div_s(ab*ab,a3)
*_i64(a,uint32(c)+32)=cK-ex
ey=base.I64_div_s(ad*ad,a3)
*_i64(a,uint32(c)+16)=cL-ey
ez=base.I64_div_s(ac*ac,a3)
*_i64(a,uint32(c)+8)=cM-ez
Z=cr
aT=bb-ag
aU=l6+4
A:if aT!=0{goto B
}
*_f64(a,uint32(c)+48)=base.F64_convert_i32_u(Z)
if o&15!=0{goto C
}
cw=0
D:if cw==0{goto E
}
cx=B
F:e=o
B=cx
ai=ai+bf
goto v
w:if e&15==0{goto G
}
H: *_i32(a,uint32(l2)+4088)=bd-l3<<5
bi= *_i32(a,uint32(l0)+uint32(_consts[194]))
*_i32(a,uint32(l2)+4076)=bi
*_i32(a,uint32(l2)+4080)=0-e<<5
bj=l3*bi+e
c3= *_i32(a,uint32(l0)+uint32(_consts[195]))
*_i32(a,uint32(l2)+4072)=bj+c3
c4= *_i32(a,uint32(l0)+uint32(_consts[196]))
u=c4+bj<<2
*_i32(a,uint32(l2)+4048)=u
o=e+g
bk= *_i32(a,uint32(l0)+uint32(_consts[192]))
if o<bk{goto I
}
bl=bk
J: *_i32(a,uint32(l2)+4084)=(bl-o)<<5
c5= *_i32(a,uint32(l0)+uint32(_consts[197]))
c6=int32(*_u8(a,uint32(l0)+uint32(_consts[198])))
bm=int32(*_u8(a,uint32(c6)+uint32(_consts[191])))
bn=base.I32_div_s(l3,bm)
c7= *_i32(a,uint32(l0)+uint32(_consts[199]))
bo=160
bp=base.I32_div_s(e,bm)
*_i32(a,uint32(u))=c5+bn*c7*bo+bp*bo
c8= *_i32(a,uint32(l0)+uint32(_consts[200]))
c9= *_i32(a,uint32(l0)+uint32(_consts[201]))
bq=84
*_i32(a,uint32(l1)+uint32(_consts[202]))=c8+c9*bn*bq+bp*bq
p=int32(*_u8(a,uint32(i)+uint32(_consts[203])))
aj=l3+p
br= *_i32(a,uint32(l0)+uint32(_consts[204]))
if aj<br{goto K
}
bs=br
L: *_i32(a,uint32(l2)+4092)=(bs-aj)<<5
*_i32(a,uint32(l2)+4)=e
*_i32(a,uint32(l2))=l3
O= *_i32(a,uint32(l2)+4024)
P=base.B2i32(O<l3)
*_u8(a,uint32(l2)+4052)=uint8(P)
*_u8(a,uint32(l2)+4054)=uint8(P)
Q= *_i32(a,uint32(l2)+4032)
ak=base.B2i32(Q<e)
*_u8(a,uint32(l2)+4053)=uint8(ak)
if int32(base.Ui32(int32(4128764))>>(uint(i)%32))&l!=0{goto M
}
bt=base.B2i32(Q<e-1)
N:C= *_i32(a,uint32(l2)+1356)
if C!=0{goto O
}
al=ak
P: *_u8(a,uint32(l2)+4055)=uint8(al)
R= *_i32(a,uint32(l2)+1360)
if R==0{am=P
goto d
}
if int32(base.Ui32(int32(131077))>>(uint(i)%32))&l==0{am=P
goto d
}
bu=base.B2i32(O<l3-l)
*_u8(a,uint32(l2)+4054)=uint8(bu)
am=bu
d:an=0
da=base.B2i32(l3<=O)
if l3<=O{goto Q
}
db= *_i32(a,uint32(l2)+8)
dc= *_i32(a,uint32(u-db<<2))
bv=dc
R: *_i32(a,uint32(l2)+4060)=bv
dd=base.B2i32(e<=Q)
if e<=Q{goto S
}
de= *_i32(a,uint32(u-4))
bw=de
T: *_i32(a,uint32(l2)+4056)=bw
if l3&l!=0{goto e
}
if p&1==0{goto e
}
if R!=0{goto U
}
e:if g&l==0{goto f
}
if e&1!=0{goto f
}
df=base.B2i32(C==0)
*_u8(a,uint32(l2)+12)=uint8(df)
if C==0{goto g
}
h:dk=0
*_u8(a,uint32(l2)+uint32(_consts[205]))=uint8(dk)
*_u8(a,uint32(l2)+uint32(_consts[206]))=uint8(g)
*_u8(a,uint32(l2)+uint32(_consts[207]))=uint8(p)
if uint32(p)<=uint32(g){goto i
}
if(p-1)&o!=0{goto i
}
dl=1
*_u8(a,uint32(l2)+uint32(_consts[205]))=uint8(dl)
i:dm=base.B2i32(uint32(p)<uint32(g))&base.B2i32((g-l)&l3==bd)
*_u8(a,uint32(l2)+uint32(_consts[208]))=uint8(dm)
dn= *_i32(a,uint32(l0)+uint32(_consts[209]))
do=int32(*_u8(a,uint32(dn)+77))
if do!=0{goto V
}
bA=4008
W:S=0
X:if base.B2i32(S==bA)==0{goto Y
}
bH= *_i32(a,uint32(u))
bI=0
*_u8(a,uint32(bH)+24)=uint8(bI)
*_u8(a,uint32(bH))=uint8(i)
if da==bI{goto Z
}
aa:if dd==0{goto ab
}
ac:D=bh+e<<2
bJ=0
U=bJ
ap=bJ
v=2147483647
ad:bK= *_i32(a,uint32(l0)+uint32(_consts[209]))
bL=int32(*_u8(a,uint32(bK)+61))
bM=int32(*_u8(a,uint32(bK)+28))
bN=U&255
if 13<=uint32(bN){goto ae
}
G=0
Fn26774(m,l2,bM&255,bL,d,d,f,bN,G,G,5,D,n,k,128,G,G,G)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
H=0
d8=int32(*_u8(a,uint32(l0)+uint32(_consts[210])))
Fn27598(m,l1,d,d,l4,d,D,n,k,128,H,i,H,H,H,d8)
a=m.M
et= *_i64(a,uint32(b)+68)
*_i64(a,uint32(b)+8)=et
Fn29239(m,H,f,b+8,l4,d,l5)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
aM=0
if aM<L{goto af
}
cc=aM
ag:aN=l5
aO=cc
x=aM
ah:if aO!=0{goto ai
}
ea=base.B2i32(x<v)
if x<v{goto aj
}
cf=v
ak:if x<v{goto al
}
cg=ap
am:U=U+1
ap=cg
v=cf
goto ad
G:c1= *_i32(a,uint32(l0)+uint32(_consts[211]))
m.T0[c1].(func(*base.Module,int32,int32,int32))(m,bg,N,B)
a=m.M
c2=m.ExcPending
if c2==0{goto H
}
a:return
I:bl=o
goto J
K:bs=aj
goto L
M:bt=ak
goto N
O:al=bt
goto P
Q:bv=an
goto R
S:bw=an
goto T
U:dj=0
*_u8(a,uint32(l2)+12)=uint8(dj)
goto h
g:ao= *_i32(a,uint32(l2)+8)
bx=u-(ao*(l3&R)+e&C)<<2
if am!=0{goto an
}
by=an
ao: *_i32(a,uint32(l2)+4068)=by
if al!=0{goto ap
}
bz=0
aq: *_i32(a,uint32(l2)+4064)=bz
goto h
f:dg=1
*_u8(a,uint32(l2)+12)=uint8(dg)
goto g
an:dh= *_i32(a,uint32(bx+(C-ao)<<2))
by=dh
goto ao
ap:di= *_i32(a,uint32(bx+ao*R<<2-4))
bz=di
goto aq
V:bA=1336
goto W
Y:T=l2+S
bB=4
dp= *_i32(a,uint32(T+24))
bC=int32(uint32(p<<2)>>(uint(dp)%32))&255
if uint32(bC)<=uint32(bB){goto ar
}
bD=bC
as: *_u8(a,uint32(T+133))=uint8(bD)
bE=4
dq= *_i32(a,uint32(T+20))
bF=int32(uint32(bf)>>(uint(dq)%32))&255
if uint32(bF)<=uint32(bE){goto at
}
bG=bF
au: *_u8(a,uint32(T+132))=uint8(bG)
S=S+1336
goto X
ar:bD=bB
goto as
at:bG=bE
goto au
Z: *_i32(a,uint32(l2)+4060)=0
goto aa
ab: *_i32(a,uint32(l2)+4056)=0
goto ac
ae:bO=255
E=0
Fn26774(m,l2,bM&bO,bL,d,d,f,ap&bO,E,E,5,D,n,k,128,E,E,E)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
F=0
ds=int32(*_u8(a,uint32(l0)+uint32(_consts[210])))
Fn27598(m,l1,d,d,l4,d,D,n,k,128,F,i,F,F,F,ds)
a=m.M
es= *_i64(a,uint32(b)+68)
*_i64(a,uint32(b)+16)=es
Fn29239(m,F,f,b+16,l4,d,l5)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
aq=0
w=b+36
du=Fn27060(m,f)
a=m.M
*_i32(a,uint32(w)+24)=aq
*_i32(a,uint32(w)+20)=aq
*_i32(a,uint32(w)+16)=aq
*_u8(a,uint32(w)+4)=uint8(f)
*_i32(a,uint32(w))=du
*_i64(a,uint32(w)+8)=0
dv=int32(*_u8(a,uint32(f)+uint32(_consts[212])))
dw=int32(*_u8(a,uint32(dv)+uint32(_consts[213])))
q=int32(1)<<(uint(dw)%32)
dx= *_i32(a,uint32(l2)+uint32(_consts[167]))
dy=int32(*_u8(a,uint32(dx)+140))
if dy&8!=0{goto av
}
V=b+66
W=b+36
bY= *_i32(a,uint32(W)+8)
if bY==0{goto j
}
bZ= *_i32(a,uint32(W)+12)
if bZ==0{goto j
}
dz= *_i32(a,uint32(l1)+48)
dA= *_i32(a,uint32(l1)+44)
dB= *_i32(a,uint32(l1)+68)
dC= *_i32(a,uint32(t)+uint32(_consts[214]))
dD= *_i32(a,uint32(W))
Fn27452(m,l5,q,dz,dA,l6,l7,dB,V,dC,bY,bZ,dD)
a=m.M
b:b2=int32(*_u16(a,uint32(b)+66))
dR= *_i32(a,uint32(l0)+uint32(_consts[215]))
if dR!=0{goto aw
}
ax:au=0
Fn27063(m,l2,l7,au,f,k,128,b2,au)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY= *_i32(a,uint32(l0)+uint32(_consts[216]))
dZ= *_i32(a,uint32(l0)+uint32(_consts[217]))
b6=56
d0=base.I32_div_u_s(e,g)
c=dY+dZ*N*b6+d0*b6
*_i32(a,uint32(c)+24)=65537
j=0
*_i64(a,uint32(c)+16)=j
*_i64(a,uint32(c)+32)=j
*_i64(a,uint32(c)+8)=j
av=1
aa=j
b7=av
ab=j
aw=au
b8=av
aV=j
aW=j
ac=j
ad=j
ax=D<<(uint(av)%32)
ay=k<<(uint(l)%32)
az=k
aA=ai
ay:if aw==a9{goto x
}
aB=d
aC=ax
aD=ay
aX=aa
aE=b7
aF=aA
aG=az
aY=ab
aH=b8
aZ=aV
a0=aW
a1=ac
a2=ad
az:if aB!=0{goto aA
}
aa=aX
b7=aE
ab=aY
aw=aw+1
b8=aH
aV=aZ
aW=a0
ac=a1
ad=a2
ax=ax+n<<(uint(l)%32)
ay=ay+256
az=az+128
aA=n+aA
goto ay
av:bP=b+66
ar=b+36
bQ= *_i32(a,uint32(ar))
bR= *_i32(a,uint32(t)+uint32(_consts[214]))
bS= *_i32(a,uint32(l1)+68)
bT= *_i32(a,uint32(l1)+44)
bU= *_i32(a,uint32(l1)+48)
bV= *_i32(a,uint32(ar)+8)
if bV==0{goto k
}
bW= *_i32(a,uint32(ar)+12)
if bW==0{goto k
}
Fn27458(m,l5,q,bU,bT,l6,l7,bS,bP,bR,bV,bW,bQ)
a=m.M
aB:goto b
k:bX=0
Fn27458(m,l5,q,bU,bT,l6,l7,bS,bP,bR,bX,bX,bQ)
a=m.M
goto aB
j:dE= *_i32(a,uint32(W))
switch dE{case 0:goto aC
case 1:goto aD
case 2:goto aE
default:}
aF:goto b
aE:dN= *_i32(a,uint32(l1)+48)
dO= *_i32(a,uint32(l1)+44)
dP= *_i32(a,uint32(l1)+68)
dQ= *_i32(a,uint32(t)+uint32(_consts[214]))
b1=0
Fn27452(m,l5,q,dN,dO,l6,l7,dP,V,dQ,b1,b1,2)
a=m.M
goto aF
aD:dJ= *_i32(a,uint32(l1)+48)
dK= *_i32(a,uint32(l1)+44)
dL= *_i32(a,uint32(l1)+68)
dM= *_i32(a,uint32(t)+uint32(_consts[214]))
b0=0
Fn27452(m,l5,q,dJ,dK,l6,l7,dL,V,dM,b0,b0,1)
a=m.M
goto b
aC:dF= *_i32(a,uint32(l1)+48)
dG= *_i32(a,uint32(l1)+44)
dH= *_i32(a,uint32(l1)+68)
dI= *_i32(a,uint32(t)+uint32(_consts[214]))
Fn27451(m,l5,q,dF,dG,l6,l7,dH,V,dI)
a=m.M
goto b
aw:b3=1
X=0
as=b3
aG:if X==b2<<(uint(b3)%32){dU= *_i32(a,uint32(l0)+uint32(_consts[218]))
dV= *_i32(a,uint32(l0)+uint32(_consts[217]))
b5=2
dW=base.I32_div_u_s(e,g)
*_i32(a,uint32(dU+dV*N<<(uint(b5)%32)+dW<<(uint(b5)%32)))=as<<9
goto ax
}
dS= *_i32(a,uint32(t)+uint32(_consts[214]))
dT=int32(*_i16(a,uint32(dS+X)))
at= *_i32(a,uint32(l6+dT<<2))
b4=at>>31
h=base.F64_convert_i32_u(at^b4-b4)
a4=float64(0)
J=base.I64_reinterpret_f64(h)
if J<=4601133429810003967{goto aH
}
if uint64(J)<=9218868437227405311{goto l
}
af=h
c:X=X+2
as=as+base.B2i32(at!=0)+base.I32_trunc_sat_f64_s(base.F64_div(af,float64(0.6931471805599453)))+1
goto aG
m:af=cT
goto c
n:a5=base.F64_div(y,base.F64_add(y,float64(2)))
cS=base.F64_mul(y,base.F64_mul(y,float64(0.5)))
a6=base.F64_mul(a5,a5)
z=base.F64_mul(a6,a6)
cT=base.F64_add(base.F64_mul(cQ,float64(0.6931471803691238)),base.F64_add(y,base.F64_sub(base.F64_add(base.F64_mul(a5,base.F64_add(cS,base.F64_add(base.F64_mul(z,base.F64_add(base.F64_mul(z,base.F64_add(base.F64_mul(z,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(a6,base.F64_add(base.F64_mul(z,base.F64_add(base.F64_mul(z,base.F64_add(base.F64_mul(z,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),cR),cS)))
goto m
l:ae=base.F64_add(h,float64(1))
cy=base.I64_reinterpret_f64(ae)
Y=base.I32_wrap_i64(int64(uint64(cy)>>32))+614242
if uint32(Y)<=1129316351{goto aI
}
cO=a4
aJ:cP=base.F64_convert_i32_s(int32(uint32(Y)>>20)-1023)
y=base.F64_add(base.F64_reinterpret_i64(cy&4294967295|base.I64_extend_i32_u(Y&1048575+1072079006)<<32),float64(-1))
cQ=cP
cR=base.F64_add(base.F64_mul(cP,float64(1.9082149292705877e-10)),cO)
goto n
aH:if 13830554455654793216<=uint64(J){goto aK
}
if uint32(base.I32_wrap_i64(int64(uint64(J)>>31)))<2034237440{goto aL
}
if 13822319959671308288<=uint64(J){goto l
}
y=h
cQ=a4
cR=a4
goto n
aK:if base.F64_eq(h,float64(-1))!=0{cT=math.Float64frombits(uint64(0xfff0000000000000))
goto m
}
af=base.F64_div(base.F64_sub(h,h),float64(0))
goto c
aL:af=h
goto c
aI:if 1074790399<uint32(Y){goto aM
}
cN=base.F64_sub(h,base.F64_add(ae,float64(-1)))
aN:cO=base.F64_div(cN,ae)
goto aJ
aM:cN=base.F64_add(base.F64_sub(h,ae),float64(1))
goto aN
aA:d1= *_i32(a,uint32(l2)+uint32(_consts[167]))
d2=int32(*_u8(a,uint32(d1)+140))
if d2&8!=0{goto aO
}
d5=int32(*_u8(a,uint32(aF)))
d6=int32(*_u8(a,uint32(aG)))
r=d5
s=d6
aP:b9=base.I32_extend16_s(aE)
if b9<s{goto aQ
}
aI=b9
aR: *_u16(a,uint32(c)+26)=uint16(aI)
ca=base.I32_extend16_s(aH)
if ca<r{goto aS
}
aJ=ca
aT: *_u16(a,uint32(c)+24)=uint16(aJ)
cz=aZ+base.I64_extend_i32_u(s*s)
*_i64(a,uint32(c)+16)=cz
cA=a0+base.I64_extend_i32_u(r*r)
*_i64(a,uint32(c)+8)=cA
aK=r-s
cB=aX+base.I64_extend_i32_u(aK*aK)
*_i64(a,uint32(c)+32)=cB
aL=1
cb=2
aB=aB-aL
aC=aC+cb
aD=aD+cb
aX=cB
aE=aI
aF=aF+aL
aG=aG+aL
aY=aY+base.I64_extend_i32_s(aK)
aH=aJ
aZ=cz
a0=cA
a1=a1+base.I64_extend_i32_u(r)
a2=a2+base.I64_extend_i32_u(s)
goto az
aO:d3=int32(*_u16(a,uint32(aC)))
d4=int32(*_u16(a,uint32(aD)))
r=d3
s=d4
goto aP
aQ:aI=s
goto aR
aS:aJ=r
goto aT
af:cc=L
goto ag
ai:cd= *_i32(a,uint32(aN))
ce=cd>>31
aN=aN+4
aO=aO-1
x=x+(cd^ce-ce)
goto ah
aj:cf=x
goto ak
al:cg=U
goto am
y:eA= *_f64(a,uint32(l8))
*_f64(a,uint32(l8))=base.F64_add(eA,base.F64_convert_i64_s(aa))
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+24)=0
ec= *_i32(a,uint32(l1)+uint32(_consts[219]))
ed=int32(*_u8(a,uint32(ec)+140))
if ed&8!=0{goto aU
}
aP=3
aV:K= *_i64(a,uint32(c)+32)
ef= *_i32(a,uint32(l0)+uint32(_consts[220]))
if ef!=0{goto aW
}
ci=int32(*_u8(a,uint32(i)+uint32(_consts[213])))
ei= *_i32(a,uint32(l1)+68)
ej=int32(*_i16(a,uint32(ei)+2))
if K==0{goto aX
}
cF=245727
cG=base.I64_extend_i32_u(ej>>(uint(aP)%32))
cH=base.I64_div_u_s(cG*cG<<(uint(base.I64_extend_i32_u(ci+10))%64)+K>>1,K)
if uint64(cF)<=uint64(cH){goto aY
}
cI=cH
aZ:cj=base.I32_wrap_i64(cI)
ck=2
cl=int32(uint32(cj)>>(uint(ck)%32))+8
cm=base.I32_clz(cl)
cn=28-cm
I=cn<<5|int32(uint32(cl)>>(uint(cn)%32))&7<<(uint(ck)%32)
ek= *_i32(a,uint32(I)+uint32(_consts[221]))
aQ=10
aR=(cj-ek)<<(uint(aQ)%32)>>(uint(30-cm)%32)
co=1024-aR
el= *_i32(a,uint32(I)+uint32(_consts[222]))
em= *_i32(a,uint32(I)+uint32(_consts[223]))
cp=1
en= *_i32(a,uint32(I)+uint32(_consts[224]))
eo= *_i32(a,uint32(I)+uint32(_consts[225]))
cq=int32(int64((co*el+aR*em)>>(uint(aQ)%32)<<(uint(ci)%32))+int64(cp))>>(uint(cp)%32)
cJ=(K*base.I64_extend_i32_s((co*en+aR*eo)>>(uint(aQ)%32))+512)>>10
a0: *_i64(a,uint32(b+24))=cJ
*_i32(a,uint32(b+32))=cq
ep= *_i32(a,uint32(b)+32)
aS=ep
o:eB= *_f64(a,uint32(l9))
*_f64(a,uint32(l9))=base.F64_add(eB,base.F64_convert_i32_s(aS))
eu= *_i64(a,uint32(c)+16)
ev= *_i64(a,uint32(c)+8)
ew= *_i64(a,uint32(c)+32)
cK=ew
cL=eu
cM=ev
goto z
aU:ee= *_i32(a,uint32(l1)+uint32(_consts[226]))
aP=ee-5
goto aV
aW:eg= *_i32(a,uint32(l1)+68)
eh=int32(*_i16(a,uint32(eg)+2))
ch=eh>>(uint(aP)%32)
if 119<ch{aS=0
goto o
}
cC=2147483647
cD=K*base.I64_extend_i32_u(280-ch)>>7
if cC<=cD{goto a1
}
cE=cD
a2:aS=base.I32_wrap_i64(cE)
goto o
a1:cE=cC
goto a2
aX:cq=0
cJ=0
goto a0
aY:cI=cF
goto aZ
B:cs= *_i32(a,uint32(aU))
ct=cs>>31
cu=cs^ct-ct
if uint32(cu)<uint32(Z){goto a3
}
cv=cu
a4:Z=cv
aT=aT-1
aU=aU+4
goto A
a3:cv=Z
goto a4
C:cw=base.B2i32(o<ah)
goto D
E:eq= *_i32(a,uint32(l0)+uint32(_consts[227]))
m.T0[eq].(func(*base.Module,int32,int32,int32,int32))(m,bg,N,B,c0)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
cx=B+1
goto F
}
func Fn29343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var aa,da,b,db,dc,dd,ab,aU,aV,aW,ac,ad,aX,aY,ae,aZ int32
var de,af,a0,a1,a2,ag,a3,df,ah,a4,a5,a6,a7,a8,r,a9 int32
var ba,bb,c,o,bc,bd,be,bf,dg,dh,s,di,ai,t,e,dj int32
var bg,bh,aj,ak,bi,bj,bk,bl,p,al,am,dk,an,dl,dm,bm int32
var dn,q,u,v,ao,do,bn,bo,ap,bp,w,x,dp,dq,dr,ds int32
var aq,dt,du,dv,bq,dw,dx,ar,br,as,dy,y,dz,dA,bs,bt int32
var bu,bv,bw,bx,by,dB,j,dC,bz,dD,dE,bA,bB,dF,dG,dH int32
var bC,dI,dJ,I,dK,bD,bE,bF,bG,bH,bI,at,bJ,bK,J,bL int32
var au,bM,bN,K,dL,av,bO,bP,dM,dN,dO,bQ,bR,aw,ax,ay int32
var dP,dQ,dR,dS,az,bS,dT,dU,bT,aA,aB,bU,bV,bW,L,dV int32
var bX,dW,dX,bY,dY,dZ,d0,d1,d2,d3,d4,d5,d6,bZ,d7,f int32
var b0,N,b1,z,b2,d,d8,k,b3,aC,b4,b5,b6,b7,aD,b8 int32
var b9,ca,d9,ea,eb,ec,ed,ee,h,ef,A,eg,eh,ei,ej,ek int32
var cb,O,el,em,P,en,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl int32
var cm,cn,co,cp,cq,B,eo,aE,aF,aG,C,Q,g,l,ep,aH int32
var eq,er,es,et,eu,ev,ew,cr,ex,ey,ez,eA,cs,eB,eC,ct int32
var eD,cu,aI,cv,eE,eF,cw,eG,eH,R,eI,eJ,cx,eK,cy,eL int32
var D,eM,eN,eO,eP,eQ,cz,S,eR,eS,T,eT,cA,cB,cC,cD int32
var cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,E,U,eU,cP,cQ int32
var V,W,cR,aJ,aK,aL,aM,eV,X,aN,aO,eW,F,G,aP,eX int32
var eY,eZ,e0,e1,cS,e2,cT,cU,e3,e4,cV,e5,e6,e7,e8,e9 int32
var cW,n,fa,fb,cX,cY,fc,cZ,c0,fd,fe,c1,ff,fg,fh,fi int32
var c2,c3,fj,fk,i,fl,c4,fm,fn,c5,Y,Z,fo,aQ,fp,fq int32
var c6,fr,fs,c7,H,ft,fu,fv,fw,fx,fy,fz,fA int32
var fB,fC,fD,fE,aR,aS,c8,aT,c9,fF,fG,fH,fI,fJ,fK,fL int64
var fM,fN,fO,fP,fQ,fR,fS,fT int64
_=eU
aa=0
da=m.G0
b=da-33456
m.G0=b
db= *_i32(a,uint32(l0)+uint32(_consts[209]))
dc=int32(*_u8(a,uint32(db)+77))
dd= *_i32(a,uint32(l1)+uint32(_consts[228]))
ab= *_i32(a,uint32(dd))
aU= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+uint32(_consts[229]))=aU
aV= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(b)+uint32(_consts[230]))=aV
aW= *_i32(a,uint32(l1)+uint32(_consts[231]))
ac=int32(*_i8(a,uint32(ab)+17))
ad=int32(*_i8(a,uint32(ab)+16))
aX= *_i32(a,uint32(l1)+224)
aY= *_i32(a,uint32(l1)+228)
*_i64(a,uint32(b)+uint32(_consts[232]))=9223372034707292159
ae= *_i32(a,uint32(l0+ad<<2)+uint32(_consts[233]))
if 7<uint32((ad-1)&255){af=aa
goto i
}
aZ= *_i32(a,uint32(l0+ad&255<<2)+uint32(_consts[234]))
if aZ== -1{af=0
goto i
}
de= *_i32(a,uint32(l0+aZ<<2)+uint32(_consts[235]))
af=de
i:if af!=ae{goto p
}
a0=aa
q:if ae!=0{goto r
}
a1=0
s: *_i32(a,uint32(b)+uint32(_consts[236]))=a1
a2=0
ag= *_i32(a,uint32(l0+ac<<2)+uint32(_consts[233]))
if 7<uint32((ac-1)&255){ah=a2
goto j
}
a3= *_i32(a,uint32(l0+ac&255<<2)+uint32(_consts[234]))
if a3== -1{ah=0
goto j
}
df= *_i32(a,uint32(l0+a3<<2)+uint32(_consts[235]))
ah=df
j:if ah!=ag{goto t
}
a4=a2
u:if ag!=0{goto v
}
a5=0
w: *_i32(a,uint32(b)+uint32(_consts[237]))=a5
a6=l8<<1
a7=0
if a7<a6{goto x
}
a8=a7
y:if dc!=0{goto z
}
r=3
A:a9=int32(1)<<(uint(l2)%32)
if a9&131077!=0{goto B
}
ba=25393280
C:if a9&65539!=0{goto D
}
bb=25393280
E:c=l1+272
o=l1+292
bc=l1+224
bd=l0+243744
be=2
bf=b+352
dg= *_i32(a,uint32(l1)+uint32(_consts[219]))
dh= *_i32(a,uint32(dg)+140)
if dh&8!=0{goto F
}
s=bf
G:di=int32(*_u8(a,uint32(l2)+uint32(_consts[238])))
ai=int32(*_u8(a,uint32(l2)+uint32(_consts[239])))
t=aa
H:if t==a8{goto d
}
e=t&1
if uint32(t)<2{goto k
}
dj= *_i32(a,uint32(l3+base.B2i32(e==0)<<2))
if e!=0{goto I
}
bg=aV
J:if dj!=bg{goto k
}
bh=e<<2
aj= *_i32(a,uint32(l3+bh))
ak= *_i32(a,uint32(b+33448+bh))
if aj==ak{goto d
}
bi=3
bj=65535
bk=19
bl=16
if int32(uint32(base.I32_extend16_s(aj))>>(uint(bi)%32))&bj|aj>>(uint(bk)%32)<<(uint(bl)%32)==int32(uint32(base.I32_extend16_s(ak))>>(uint(bi)%32))&bj|ak>>(uint(bk)%32)<<(uint(bl)%32){goto d
}
k:p=0
al=b+33136
am=c
K:if p!=2{goto L
}
ar=0
br=base.B2i32(e==ar)
as=c+br*20
fD= *_i64(a,uint32(as))
*_i64(a,uint32(b)+uint32(_consts[240]))=fD
fE= *_i64(a,uint32(as)+8)
*_i64(a,uint32(b)+uint32(_consts[241]))=fE
dy= *_i32(a,uint32(as)+16)
*_i32(a,uint32(b)+uint32(_consts[242]))=dy
*_i32(a,uint32(b)+uint32(_consts[243]))=ar
aR=0
*_i64(a,uint32(b)+uint32(_consts[244]))=aR
*_i32(a,uint32(b)+uint32(_consts[245]))=aY<<(uint(be)%32)
*_i32(a,uint32(b)+uint32(_consts[246]))=aX<<(uint(be)%32)
*_i32(a,uint32(b)+uint32(_consts[247]))=di
*_i32(a,uint32(b)+uint32(_consts[248]))=ai
*_i64(a,uint32(b)+uint32(_consts[249]))= -1249040914477056
*_i64(a,uint32(b)+uint32(_consts[250]))=aR
*_i32(a,uint32(b)+uint32(_consts[251]))=l0+243996
*_i32(a,uint32(b)+uint32(_consts[252]))=ba
*_i32(a,uint32(b)+uint32(_consts[253]))=bb
y= *_i32(a,uint32(l1)+uint32(_consts[226]))
*_i32(a,uint32(b)+uint32(_consts[254]))=y
dz= *_i32(a,uint32(l1)+uint32(_consts[219]))
dA= *_i32(a,uint32(dz)+140)
*_i32(a,uint32(b)+uint32(_consts[255]))=int32(uint32(dA)>>3)&1
*_i32(a,uint32(b)+uint32(_consts[256]))=ar
*_i64(a,uint32(b)+uint32(_consts[257]))=aR
bs=11
if y<bs{goto M
}
bt=21-y
N: *_i32(a,uint32(b)+uint32(_consts[258]))=bt
bu=10
if y<=bu{goto O
}
bv=y
P: *_i32(a,uint32(b)+uint32(_consts[259]))=bv-7
bw=0
*_i32(a,uint32(b)+uint32(_consts[260]))=bw
*_i64(a,uint32(b)+uint32(_consts[261]))=0
bx=l3+br<<2
by=b+33268
dB=m.G0
j=dB-32
m.G0=j
dC=int32(*_i16(a,uint32(bx)+2))
bz=1
dD= *_i32(a,uint32(b)+uint32(_consts[244]))
dE= *_i32(a,uint32(b)+uint32(_consts[245]))
bA=4
bB=int32(int64(dC<<(uint(bz-dD)%32))+int64(dE<<(uint(bA)%32)))
dF=int32(*_i16(a,uint32(bx)))
dG= *_i32(a,uint32(b)+uint32(_consts[262]))
dH= *_i32(a,uint32(b)+uint32(_consts[246]))
bC=int32(int64(dF<<(uint(bz-dG)%32))+int64(dH<<(uint(bA)%32)))
dI= *_i32(a,uint32(b)+uint32(_consts[263]))
dJ= *_i32(a,uint32(b)+uint32(_consts[241]))
I= *_i32(a,uint32(b)+uint32(_consts[251]))
dK=Fn26782(m,I)
a=m.M
if dK==bw{goto Q
}
bE= *_i32(a,uint32(I)+4)
aS=base.I64_extend_i32_s(bE)*base.I64_extend_i32_s(bC)+base.I64_extend_i32_s(bE<<3-131072)
if aS<0{goto R
}
c8=int64(uint64(aS+128)>>8)
S:bF= *_i32(a,uint32(I))
aT=base.I64_extend_i32_s(bF)*base.I64_extend_i32_s(bB)+base.I64_extend_i32_s(bF<<3-131072)
if aT<0{goto T
}
c9=int64(uint64(aT+128)>>8)
U:bG=base.I32_wrap_i64(c9)
bH=base.I32_wrap_i64(c8)
V:fF= *_i64(a,uint32(I)+8)
*_i64(a,uint32(j)+8)=fF
bI= *_i32(a,uint32(b)+uint32(_consts[249]))
at=bH+32
bJ=dI<<10+4096
if at<bJ{goto W
}
bK=bJ
X:if at<bI{goto Y
}
J=bK
Z: *_i32(a,uint32(j)+28)=J
*_i32(a,uint32(j)+20)=J&1023
bL= *_i32(a,uint32(b)+uint32(_consts[264]))
au=bG+32
bM=dJ<<10+4096
if au<bM{goto aa
}
bN=bM
ab:if au<bL{goto ac
}
K=bN
ad: *_i32(a,uint32(j)+24)=K
*_i32(a,uint32(j)+16)=K&1023
dL= *_i32(a,uint32(b)+uint32(_consts[265]))
av= *_i32(a,uint32(b)+uint32(_consts[242]))
bO=10
bP=dL+av*(J>>(uint(bO)%32))+K>>(uint(bO)%32)
dM= *_i32(a,uint32(b)+uint32(_consts[266]))
if uint32(dM)<=1{goto ae
}
Fn26788(m,bP,av,s,ai,by,j+8)
a=m.M
af:m.G0=j+32
if e!=0{goto ag
}
ah:bQ=int32(*_u8(a,uint32(l2)+uint32(_consts[239])))
bR=int32(*_u8(a,uint32(l2)+uint32(_consts[238])))
if uint32(bQ)<uint32(bR){goto ai
}
aw=bR
aj:ax=int32(*_u8(a,uint32(l0)+uint32(_consts[267])))
ay= *_i32(a,uint32(l0)+uint32(_consts[268]))
if uint32(ay-1)<=2{goto ak
}
if ay!=4{goto c
}
if uint32(aw)<16{goto c
}
dQ= *_i32(a,uint32(l1)+uint32(_consts[269]))
if 3<uint32(dQ){goto c
}
dR= *_i32(a,uint32(l1)+uint32(_consts[270]))
if 191<dR{goto c
}
al:if 8<uint32(ax){az=0
goto l
}
dS=int32(*_u8(a,uint32(ax)+uint32(_consts[271])))
az=dS
l:bS=az&255
dT=Fn29340(m,l0,l1,bS)
a=m.M
dU=m.ExcPending
if dU!=0{goto b
}
bT=b+160
aA=e<<2
aB=l3+aA
bU=int32(*_i16(a,uint32(aB)))
bV= -1
bW=31
L=3
dV=int32(uint32(bU+int32(uint32(bU^bV)>>(uint(bW)%32))+L)>>(uint(L)%32))
*_u16(a,uint32(bT))=uint16(dV)
bX=int32(*_i16(a,uint32(aB)+2))
dW=int32(uint32(bX+int32(uint32(bX^bV)>>(uint(bW)%32))+L)>>(uint(L)%32))
*_u16(a,uint32(bT)+2)=uint16(dW)
dX= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+24)=dX
bY=b+33440+aA
Fn29256(m,b+176,l0,l1,l2,bY,b+24,dT,bS,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto b
}
*_i32(a,uint32(b)+204)=e
*_i32(a,uint32(b)+200)=l5
*_i32(a,uint32(b)+196)=l4
*_i32(a,uint32(b)+192)=s
dZ= *_i32(a,uint32(l0)+uint32(_consts[272]))
if dZ!=0{goto m
}
d0=int32(*_u8(a,uint32(ab)+75))
if d0==2{goto m
}
d1= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+20)=d1
d2=Fn29272(m,b+20,b+176,5,0,b+348,b+164,b+344)
a=m.M
d3=m.ExcPending
if d3!=0{goto b
}
d4= *_i32(a,uint32(b)+348)
d5= *_i32(a,uint32(b)+344)
aK=d4
aL=d2
aM=d5
am:if e!=0{goto an
}
ao:X=0
aN=b+33136
aO=c
ap:if X!=2{goto aq
}
if e!=0{goto ar
}
cS=0
as:e2=int32(*_u8(a,uint32(l0)+uint32(_consts[273])))
if e2==0{goto at
}
*_i32(a,uint32(b)+348)=aK<<3& -458760
i=aL
a:if e!=0{goto au
}
av:c4=b+33128|aA
fm= *_i32(a,uint32(c4))
if fm<=i{goto d
}
fn= *_i32(a,uint32(b)+348)
*_i32(a,uint32(aB))=fn
*_i32(a,uint32(c4))=i
t=t+1
goto H
p:a0=ae+1228
goto q
r:a1=a0
goto s
t:a4=ag+1228
goto u
v:a5=a4
goto w
x:a8=a6
goto y
z:r=1
goto A
B:ba=25391872
goto C
D:bb=25391872
goto E
F:s=int32(uint32(bf)>>1)
goto G
aw:c5=0
*_i32(a,uint32(l6))=c5
Y=l3
Z=c5
ax:if Z!=2{goto ay
}
m.G0=b+33456
return
d:goto aw
I:bg=aU
goto J
L:dk= *_i32(a,uint32(l1)+uint32(_consts[228]))
an= *_i32(a,uint32(dk))
dl=int32(*_u16(a,uint32(an)+155))
dm=int32(*_u8(a,uint32(an)+2))
Fn27629(m,b+176,p,an+16,int32(uint32(dl)>>4)&3+base.B2i32(uint32((dm-21)&255)<2),l1+11376)
a=m.M
bm=p<<2
dn= *_i32(a,uint32(b)+176)
*_i32(a,uint32(bm+(b+33440)))=dn
q= *_i32(a,uint32(b+33120+bm))
if q!=0{goto az
}
aA:p=p+1
al=al+60
am=am+20
goto K
az:u=al
v=am
ao=r
aB:if ao!=0{goto aC
}
bn=0
if q==bn{goto n
}
bo=0
if bo<r{goto aD
}
ap=bo
aE:if 3<=ap{goto aF
}
bp=ap
aG:w=0
x=l1+248
aH:if w==bp<<2{goto n
}
dp= *_i32(a,uint32(l1)+uint32(_consts[228]))
dq= *_i32(a,uint32(dp))
dr=int32(*_u8(a,uint32(dq)))
ds= *_i32(a,uint32(w+(q+40)))
aq=base.B2i32(w!=0)<<2
dt= *_i32(a,uint32(q+16+aq))
du= *_i32(a,uint32(aq+(q+24)))
dv= *_i32(a,uint32(aq+(q+32)))
bq=4
dw= *_i32(a,uint32(x-bq))
dx= *_i32(a,uint32(x))
Fn26793(m,x+p*20+24,dr,ds,dt,du,dv,aX,aY,bn,dw,dx)
a=m.M
w=w+bq
x=x+1336
goto aH
aC:do= *_i32(a,uint32(v)+16)
*_i32(a,uint32(u)+16)=do
fB= *_i64(a,uint32(v)+8)
*_i64(a,uint32(u)+8)=fB
fC= *_i64(a,uint32(v))
*_i64(a,uint32(u))=fC
u=u+20
v=v+1336
ao=ao-1
goto aB
n:goto aA
aD:ap=r
goto aE
aF:bp=3
goto aG
M:bt=bs
goto N
O:bv=bu
goto P
Q:bD=6
bG=bB<<(uint(bD)%32)
bH=bC<<(uint(bD)%32)
goto V
R:c8=0-int64(uint64(128-aS)>>8)
goto S
T:c9=0-int64(uint64(128-aT)>>8)
goto U
W:bK=at
goto X
Y:J=bI
goto Z
aa:bN=au
goto ab
ac:K=bL
goto ad
ae:Fn26783(m,bP,av,s,ai,by,j+8)
a=m.M
goto af
ag:fG= *_i64(a,uint32(c))
fH= *_i64(a,uint32(o))
*_i64(a,uint32(c))=fH
fI= *_i64(a,uint32(c)+8)
fJ= *_i64(a,uint32(o)+8)
*_i64(a,uint32(c)+8)=fJ
dN= *_i32(a,uint32(c)+16)
dO= *_i32(a,uint32(o)+16)
*_i32(a,uint32(c)+16)=dO
*_i32(a,uint32(b)+336)=dN
*_i64(a,uint32(b)+328)=fI
*_i64(a,uint32(b)+320)=fG
goto ah
ai:aw=bQ
goto aj
c:az=ax
goto l
ak:dP= *_i32(a,uint32(ay<<2)+uint32(_consts[274]))
if aw<dP{goto c
}
goto al
b:return
m:d6= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+16)=d6
bZ=0
d7=m.G0
f=d7-80
m.G0=f
b0=16
base.MemoryFill(m,f+b0,bZ,int32(49))
N=b+176
b1= *_i32(a,uint32(N)+12)
z= *_i32(a,uint32(N)+8)
b2= *_i32(a,uint32(z)+16)
d=b+348
d8= *_i32(a,uint32(b+b0))
*_i32(a,uint32(d))=d8
k=b+224
b3= *_i32(a,uint32(k))
aC=int32(*_i16(a,uint32(d)+2))
b4= *_i32(a,uint32(k)+4)
if aC<b4{goto aI
}
b5=b4
aJ:if aC<b3{goto aK
}
b6=b5
aL: *_u16(a,uint32(d)+2)=uint16(b6)
b7= *_i32(a,uint32(k)+8)
aD=int32(*_i16(a,uint32(d)))
b8= *_i32(a,uint32(k)+12)
if aD<b8{goto aM
}
b9=b8
aN:if aD<b7{goto aO
}
ca=b9
aP: *_u16(a,uint32(d))=uint16(ca)
d9=int32(*_i16(a,uint32(d)+2))
ea= *_i32(a,uint32(z))
eb= *_i32(a,uint32(z)+16)
ec=int32(*_i16(a,uint32(d)))
ed=Fn29269(m,N,b1,d9+(ea+eb*ec),b2)
a=m.M
ee=m.ExcPending
if ee!=0{goto b
}
h=b+276
ef=m.G0
A=ef-16
m.G0=A
eg= *_i32(a,uint32(h)+28)
eh= *_i32(a,uint32(h)+12)
ei=int32(*_u8(a,uint32(h)+8))
ej=int32(*_u16(a,uint32(d)))
ek=int32(*_u16(a,uint32(h)+4))
cb=3
O=(ej-ek)<<(uint(cb)%32)
*_u16(a,uint32(A)+12)=uint16(O)
el=int32(*_u16(a,uint32(d)+2))
em=int32(*_u16(a,uint32(h)+6))
P=(el-em)<<(uint(cb)%32)
*_u16(a,uint32(A)+14)=uint16(P)
switch ei{case 0:goto aQ
case 1:goto aR
case 2:goto aS
case 3:goto aT
default:B=0
}
e:m.G0=A+16
eo=1
*_u8(a,uint32(f)+40)=uint8(eo)
aE=24
aF=bZ
aG=ed+B
aU:if aF==3{cR=aG
goto o
}
C=25386096
Q=0
g=aG
l= -1
aV:if Q==8{goto aW
}
ew= *_i32(a,uint32(C+4))
cr=f+16+aE+ew
ex=int32(*_u8(a,uint32(cr)))
if ex==1{V=g
W=l
goto g
}
ey=1
*_u8(a,uint32(cr))=uint8(ey)
ez=int32(*_u16(a,uint32(C)))
eA=int32(*_u16(a,uint32(d)))
cs=ez+eA
*_u16(a,uint32(f)+12)=uint16(cs)
eB=int32(*_u16(a,uint32(C+2)))
eC=int32(*_u16(a,uint32(d)+2))
ct=eB+eC
*_u16(a,uint32(f)+14)=uint16(ct)
eD= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+8)=eD
cu=f+8
aI=0
cv=int32(*_i16(a,uint32(cu)+2))
eE= *_i32(a,uint32(k))
if cv<eE{R=aI
goto h
}
eF= *_i32(a,uint32(k)+4)
if eF<cv{R=aI
goto h
}
cw=int32(*_i16(a,uint32(cu)))
eG= *_i32(a,uint32(k)+8)
if cw<eG{R=aI
goto h
}
eH= *_i32(a,uint32(k)+12)
R=base.B2i32(cw<=eH)
h:if R==0{V=g
W=l
goto g
}
eI= *_i32(a,uint32(z))
eJ= *_i32(a,uint32(z)+16)
cx=Fn29269(m,N,b1,base.I32_extend16_s(ct)+(eI+eJ*base.I32_extend16_s(cs)),b2)
a=m.M
eK=m.ExcPending
if eK!=0{goto b
}
if uint32(g)<=uint32(cx){V=g
W=l
goto g
}
cy=f+12
eL=m.G0
D=eL-16
m.G0=D
eM= *_i32(a,uint32(h)+28)
eN= *_i32(a,uint32(h)+12)
eO=int32(*_u8(a,uint32(h)+8))
eP=int32(*_u16(a,uint32(cy)))
eQ=int32(*_u16(a,uint32(h)+4))
cz=3
S=(eP-eQ)<<(uint(cz)%32)
*_u16(a,uint32(D)+12)=uint16(S)
eR=int32(*_u16(a,uint32(cy)+2))
eS=int32(*_u16(a,uint32(h)+6))
T=(eR-eS)<<(uint(cz)%32)
*_u16(a,uint32(D)+14)=uint16(T)
switch eO{case 0:goto aX
case 1:goto aY
case 2:goto aZ
case 3:goto a0
default:E=0
}
f:m.G0=D+16
U=E+cx
eU=base.B2i32(uint32(U)<uint32(g))
if uint32(U)<uint32(g){goto a1
}
cP=g
a2:if uint32(U)<uint32(g){goto a3
}
cQ=l
a4:V=cP
W=cQ
g:C=C+8
Q=Q+1
g=V
l=W
goto aV
aI:b5=aC
goto aJ
aK:b6=b3
goto aL
aM:b9=aD
goto aN
aO:ca=b7
goto aP
aT:cm=base.I32_extend16_s(P)
cn=31
co=cm>>(uint(cn)%32)
cp=base.I32_extend16_s(O)
cq=cp>>(uint(cn)%32)
B=cm^co-co+(cp^cq-cq)
goto e
aS:ch=base.I32_extend16_s(P)
ci=31
cj=ch>>(uint(ci)%32)
ck=base.I32_extend16_s(O)
cl=ck>>(uint(ci)%32)
B=int32(uint32((ch^cj-cj+(ck^cl-cl))*15)>>3)
goto e
aR:cc=base.I32_extend16_s(P)
cd=31
ce=cc>>(uint(cd)%32)
cf=base.I32_extend16_s(O)
cg=cf>>(uint(cd)%32)
B=(cc^ce-ce+(cf^cg-cg))<<2
goto e
aQ:en=Fn29264(m,A+12,eh,b+292)
a=m.M
B=int32(uint32(en*eg+256)>>9)
goto e
a5:m.G0=f+80
aJ= *_i32(a,uint32(b)+348)
*_i32(a,uint32(b)+344)=aJ
aK=aJ
aL=cR
aM=aJ
goto am
o:goto a5
aW:if l== -1{cR=g
goto o
}
ep=int32(*_u16(a,uint32(d)))
aH=l<<3
eq=int32(*_u16(a,uint32(aH)+uint32(_consts[275])))
er=ep+eq
*_u16(a,uint32(d))=uint16(er)
es=int32(*_u16(a,uint32(d)+2))
et=int32(*_u16(a,uint32(aH)+uint32(_consts[276])))
eu=es+et
*_u16(a,uint32(d)+2)=uint16(eu)
ev= *_i32(a,uint32(aH)+uint32(_consts[277]))
aE=ev+aE
aF=aF+1
aG=g
goto aU
a0:cK=base.I32_extend16_s(T)
cL=31
cM=cK>>(uint(cL)%32)
cN=base.I32_extend16_s(S)
cO=cN>>(uint(cL)%32)
E=cK^cM-cM+(cN^cO-cO)
goto f
aZ:cF=base.I32_extend16_s(T)
cG=31
cH=cF>>(uint(cG)%32)
cI=base.I32_extend16_s(S)
cJ=cI>>(uint(cG)%32)
E=int32(uint32((cF^cH-cH+(cI^cJ-cJ))*15)>>3)
goto f
aY:cA=base.I32_extend16_s(T)
cB=31
cC=cA>>(uint(cB)%32)
cD=base.I32_extend16_s(S)
cE=cD>>(uint(cB)%32)
E=(cA^cC-cC+(cD^cE-cE))<<2
goto f
aX:eT=Fn29264(m,D+12,eN,b+292)
a=m.M
E=int32(uint32(eT*eM+256)>>9)
goto f
a1:cP=U
goto a2
a3:cQ=Q
goto a4
an:eV= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c)+16)=eV
fK= *_i64(a,uint32(b)+328)
*_i64(a,uint32(c)+8)=fK
fL= *_i64(a,uint32(b)+320)
*_i64(a,uint32(c))=fL
goto ao
aq:eW= *_i32(a,uint32(b+33120+X<<2))
if eW==0{goto a6
}
F=aO
G=aN
aP=r
a7:if aP!=0{eX= *_i32(a,uint32(G)+16)
*_i32(a,uint32(F)+16)=eX
fM= *_i64(a,uint32(G)+8)
*_i64(a,uint32(F)+8)=fM
fN= *_i64(a,uint32(G))
*_i64(a,uint32(F))=fN
F=F+1336
G=G+20
aP=aP-1
goto a7
}
a6:X=X+1
aN=aN+60
aO=aO+20
goto ap
ar:fO= *_i64(a,uint32(c))
fP= *_i64(a,uint32(o))
*_i64(a,uint32(c))=fP
fQ= *_i64(a,uint32(c)+8)
fR= *_i64(a,uint32(o)+8)
*_i64(a,uint32(c)+8)=fR
eY= *_i32(a,uint32(c)+16)
eZ= *_i32(a,uint32(o)+16)
*_i32(a,uint32(c)+16)=eZ
e0= *_i32(a,uint32(l1)+uint32(_consts[278]))
e1= *_i32(a,uint32(l1)+uint32(_consts[279]))
*_i32(a,uint32(l1)+uint32(_consts[278]))=e1
*_i32(a,uint32(b)+336)=eY
*_i64(a,uint32(b)+328)=fQ
*_i64(a,uint32(b)+320)=fO
cS=e0
goto as
at:cT=2147483647
if aL==cT{i=cT
goto a
}
cU=0
Fn29261(m,b+40,l0,l1,l2,bY,cU)
a=m.M
*_i32(a,uint32(b)+132)=e
*_i32(a,uint32(b)+128)=l5
*_i32(a,uint32(b)+124)=l4
*_i32(a,uint32(b)+120)=s
*_u8(a,uint32(b)+48)=uint8(cU)
if l9!=0{goto a8
}
a9:e4=int32(*_u16(a,uint32(b)+348))
cV=3
e5=e4<<(uint(cV)%32)
*_u16(a,uint32(b)+36)=uint16(e5)
e6=int32(*_u16(a,uint32(b)+350))
e7=e6<<(uint(cV)%32)
*_u16(a,uint32(b)+38)=uint16(e7)
e8= *_i32(a,uint32(l0)+uint32(_consts[280]))
e9= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+12)=e9
cW=0
n=m.T0[e8].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bc,bd,b+40,b+12,cW,b+348,b+156,b+152,cW)
a=m.M
fa=m.ExcPending
if fa!=0{goto b
}
if base.B2i32(aM!= -2147450880)&base.B2i32(aM!=aK)&base.B2i32(l7!=0)==0{i=n
goto a
}
fb=int32(*_u16(a,uint32(b)+344))
cX=3
cY=fb<<(uint(cX)%32)
*_u16(a,uint32(b)+28)=uint16(cY)
fc=int32(*_u16(a,uint32(b)+346))
cZ=fc<<(uint(cX)%32)
*_u16(a,uint32(b)+30)=uint16(cZ)
c0=base.I32_extend16_s(cZ)
fd= *_i32(a,uint32(b)+56)
if c0<fd{i=n
goto a
}
fe= *_i32(a,uint32(b)+60)
if fe<c0{i=n
goto a
}
c1=base.I32_extend16_s(cY)
ff= *_i32(a,uint32(b)+64)
if c1<ff{i=n
goto a
}
fg= *_i32(a,uint32(b)+68)
if fg<c1{i=n
goto a
}
fh= *_i32(a,uint32(l0)+uint32(_consts[280]))
fi= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+8)=fi
c2=0
c3=m.T0[fh].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bc,bd,b+40,b+8,c2,b+32,b+156,b+152,c2)
a=m.M
fj=m.ExcPending
if fj!=0{goto b
}
if n<=c3{i=n
goto a
}
fk= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+348)=fk
i=c3
goto a
a8:e3=4
*_u8(a,uint32(b)+80)=uint8(e3)
goto a9
au:fl= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c)+16)=fl
fS= *_i64(a,uint32(b)+328)
*_i64(a,uint32(c)+8)=fS
fT= *_i64(a,uint32(b)+320)
*_i64(a,uint32(c))=fT
*_i32(a,uint32(l1)+uint32(_consts[278]))=cS
goto av
ay:fo= *_i32(a,uint32(l1)+uint32(_consts[228]))
aQ= *_i32(a,uint32(fo))
fp=int32(*_u16(a,uint32(aQ)+155))
fq=int32(*_u8(a,uint32(aQ)+2))
Fn27629(m,b+176,Z,aQ+16,int32(uint32(fp)>>4)&3+base.B2i32(uint32((fq-21)&255)<2),l1+11376)
a=m.M
c6=b+176
fr= *_i32(a,uint32(aW)+uint32(_consts[281]))
fs=m.G0
c7=16
H=fs-c7
m.G0=H
ft=int32(*_u16(a,uint32(Y)))
fu=int32(*_u16(a,uint32(c6)))
fv=ft-fu
*_u16(a,uint32(H)+12)=uint16(fv)
fw=int32(*_u16(a,uint32(Y)+2))
fx=int32(*_u16(a,uint32(c6)+2))
fy=fw-fx
*_u16(a,uint32(H)+14)=uint16(fy)
fz=Fn29264(m,H+12,aW,fr)
a=m.M
m.G0=H+c7
fA= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=(fz*108- -64)>>7+fA
Y=Y+4
Z=Z+1
goto ax
}
func Fn29516(m*base.Module,l0 int32,l1 int32){a:=m.M
var ct,o,H,cu,aY,aZ,g,b,a0,a1,cv,cw,a2,cx,cy,cz int32
var aa,a3,cA,a4,cB,a5,cC,a6,cD,p,cE,x,cF,a7,q,r int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,cG,bh,ab,ac,ad,I,bi int32
var cH,cI,J,bj,bk,s,cJ,cK,bl,bm,cL,cM,bn,cN,cO,cP int32
var ae,y,cQ,bo,cR,bp,cS,af,ag,ah,cT,cU,cV,cW,d,t int32
var bq,br,ai,bs,aj,bt,cX,bu,bv,K,z,ak,bw,bx,by,A int32
var L,N,al,am,cY,cZ,bz,bA,bB,an,ao,O,c0,c1,c2,c3 int32
var c4,bC,bD,h,bE,bF,bG,c5,c6,bH,bI,bJ,bK,c7,c8,c9 int32
var da,db,dc,bL,dd,de,df,ap,dg,dh,di,dj,dk,dl,dm,dn int32
var do,dp,dq,dr,P,Q,ds,dt,du,bM,e,f,dv,dw,bN,bO int32
var B,bP,R,S,aq,bQ,bR,ar,u,as,bS,bT,at,v,dx,C int32
var bU,dy,D,dz,dA,dB,E,bV,bW,bX,au,i,bY,av,j,k int32
var l,dC,dD,dE,dF,dG,dH,aw,bZ,ax,T,b0,ay,az,aA,aB int32
var dI,b1,dJ,b2,aC,b3,aD,U,b4,aE,V,b5,dK,dL,b6,aF int32
var W,b7,aG,aH,aI,aJ,dM,b8,dN,b9,ca,aK,X,cb,aL,Y int32
var cc,dO,dP,cd,ce,dQ,dR,F,G,dS,dT,dU,dV,dW,cf,cg int32
var aM,ch,aN,ci,cj,aO,dX,aP,ck,aQ,aR,aS,cl,cm,aT,aU int32
var dY,dZ,cn,d0,co,d1,d2,n,aV,d3,d4 int32
var d5,cp,cq,Z,aW,w,d6,d7,c,cr,cs,aX,d8,d9,ea,eb int64
var ec,ed float64
_,_,_=cu,dr,dW
ct=m.G0
o=ct-16
m.G0=o
H= *_i32(a,uint32(l0)+uint32(_consts[282]))
cu=base.B2i32(1<H)
if 1<H{goto s
}
aY=243796
t:aZ= *_i32(a,uint32(l0+aY))
g= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1))
if 1<H{goto u
}
a0=243792
v:a1= *_i32(a,uint32(l0+a0))
cv= *_i32(a,uint32(l0)+uint32(_consts[283]))
if a1!=cv{goto b
}
cw= *_i32(a,uint32(l0)+uint32(_consts[284]))
if aZ!=cw{goto b
}
if 1<H{goto b
}
if b==0{goto b
}
if g==0{goto b
}
a2=0
cx= *_i32(a,uint32(l0)+uint32(_consts[285]))
if cx!=0{aa=a2
goto i
}
cy= *_i32(a,uint32(l0)+uint32(_consts[286]))
if cy<=0{aa=a2
goto i
}
cz=int32(*_u8(a,uint32(l0)+uint32(_consts[287])))
aa=base.B2i32(cz==1)
i:if aa==0{goto w
}
b:a3= *_i32(a,uint32(l0)+uint32(_consts[288]))
if a3!=0{goto x
}
y: *_i64(a,uint32(l0)+uint32(_consts[288]))=0
w:if b==0{goto d
}
if g==0{goto d
}
a4= *_i32(a,uint32(b))
cB= *_i32(a,uint32(g))
if a4==cB{goto z
}
A:a6= *_i32(a,uint32(l0)+uint32(_consts[288]))
if a6!=0{goto B
}
C: *_i64(a,uint32(l0)+uint32(_consts[288]))=0
d:m.G0=o+16
return
s:aY=259804
goto t
u:a0=259800
goto v
x:cA= *_i32(a,uint32(a3-4))
Fn38023(m,cA)
a=m.M
goto y
D:p= *_i32(a,uint32(g)+32)
cE= *_i32(a,uint32(g)+40)
x= *_i32(a,uint32(b)+32)
cF= *_i32(a,uint32(b)+40)
*_i64(a,uint32(l0)+uint32(_consts[289]))=0
a7=0
*_i32(a,uint32(l0)+uint32(_consts[290]))=a7
*_i32(a,uint32(l0)+uint32(_consts[291]))=a7
d5= *_i64(a,uint32(l0)+uint32(_consts[292]))
*_i64(a,uint32(l0)+uint32(_consts[293]))=d5
q= *_i32(a,uint32(l0)+uint32(_consts[204]))
r= *_i32(a,uint32(l0)+uint32(_consts[192]))
a8= *_i32(a,uint32(l0)+uint32(_consts[282]))
if 2<=a8{goto E
}
bc=q
bd=r
F:be= *_i32(a,uint32(l0)+uint32(_consts[294]))
bf= *_i32(a,uint32(l0)+uint32(_consts[295]))
bg= *_i32(a,uint32(l0)+uint32(_consts[296]))
cG= *_i32(a,uint32(l0)+uint32(_consts[297]))
if cG!=0{goto G
}
if bg==1{goto H
}
ab=10000
I:if 76800<be*bf{ad=ab
goto j
}
ac=ab
J:ed= *_f64(a,uint32(l0)+uint32(_consts[298]))
if base.F64_lt(ed,float64(10))!=0{I=ac
cq=5
goto K
}
ad=ac
j:if bg==1{goto L
}
cp=6
M:I=ad
cq=cp
K:bi= *_i32(a,uint32(l0)+uint32(_consts[209]))
cH= *_i32(a,uint32(bi)+32)
cI=int32(*_u8(a,uint32(bi)+28))
J=cH>>(uint(base.B2i32(cI==15))%32)
bj=1
bk=base.I32_div_s(bc+J-bj,J)
s=base.I32_div_s(J+bd-bj,J)
cJ= *_i32(a,uint32(l0)+uint32(_consts[299]))
if cJ==0{goto N
}
bm= -1
O:cL= *_i32(a,uint32(l0)+uint32(_consts[283]))
if a1!=cL{d=r
t=q
goto c
}
if a8!=1{d=r
t=q
goto c
}
cM= *_i32(a,uint32(l0)+uint32(_consts[284]))
if aZ!=cM{d=r
t=q
goto c
}
bn=0
cN= *_i32(a,uint32(l0)+uint32(_consts[285]))
if cN!=0{ae=bn
goto k
}
cO= *_i32(a,uint32(l0)+uint32(_consts[286]))
if cO<=0{ae=bn
goto k
}
cP=int32(*_u8(a,uint32(l0)+uint32(_consts[287])))
ae=base.B2i32(cP==1)
k:if ae!=0{d=r
t=q
goto c
}
y=bk*s
cQ= *_i32(a,uint32(l0)+uint32(_consts[300]))
if y==cQ{d=r
t=q
goto c
}
bo= *_i32(a,uint32(l0)+uint32(_consts[288]))
if bo!=0{goto P
}
Q:bp=8
if y!=0{goto R
}
S:af=y*bp
ag=Fn26112(m,af)
a=m.M
if ag==0{goto l
}
if af!=0{goto T
}
U:ah=ag
V: *_i32(a,uint32(l0)+uint32(_consts[288]))=ah
if ah==0{goto W
}
X: *_i32(a,uint32(l0)+uint32(_consts[300]))=y
cV= *_i32(a,uint32(l0)+uint32(_consts[204]))
cW= *_i32(a,uint32(l0)+uint32(_consts[192]))
d=cW
t=cV
c:bq=bm+bk
br=0
if br<bq{goto Y
}
ai=br
Z:bs=0
if bs<s{goto aa
}
aj=bs
ab:bt=6
cX= *_i32(a,uint32(l0)+uint32(_consts[301]))
bu=cE
bv=cF
K=0
Z=0
z=0
ak=cX
ac:if z!=ai{goto ad
}
h=aj*ai
if 0<h{goto ae
}
c=Z
af:cr= *_i64(a,uint32(l0)+uint32(_consts[292]))
bE=base.I32_wrap_i64(cr*cq)
if uint32(bE)<uint32(I){goto ag
}
bF=bE
ah:if uint64(c)<=uint64(base.I64_extend_i32_u(bF)){goto m
}
bG=1
c5= *_i32(a,uint32(l0)+uint32(_consts[302]))
c6= *_i32(a,uint32(l0)+uint32(_consts[282]))
if c5<=c6+bG{goto m
}
bH=3
if uint64(base.I64_extend_i32_u(I<<(uint(bH)%32)))<uint64(c){goto ai
}
bI=h>>1
aj:if K<bI{bJ=bG
bK=0
goto ak
}
m:bJ=0
bK=1
ak: *_i64(a,uint32(l0)+uint32(_consts[303]))=c
*_i32(a,uint32(l0)+uint32(_consts[291]))=bJ
cs=int64(uint64(cr*3+c)>>2)
*_i64(a,uint32(l0)+uint32(_consts[292]))=cs
if 0<h{goto al
}
am:if c!=0{goto an
}
ao:if bK==0{goto ap
}
aq:c8= *_i32(a,uint32(l0)+uint32(_consts[304]))
if c8!=0{goto e
}
c9= *_i32(a,uint32(l0)+uint32(_consts[305]))
if 2<c9{goto e
}
da= *_i32(a,uint32(b))
db= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[306]))=0
dc= *_i32(a,uint32(l0)+uint32(_consts[307]))
if dc<11{goto a
}
bL=0
dd= *_i32(a,uint32(l0)+uint32(_consts[285]))
if dd!=0{ap=bL
goto n
}
de= *_i32(a,uint32(l0)+uint32(_consts[286]))
if de<=0{ap=bL
goto n
}
df=int32(*_u8(a,uint32(l0)+uint32(_consts[287])))
ap=base.B2i32(df==1)
n:if ap!=0{goto a
}
dg= *_i32(a,uint32(l0)+uint32(_consts[296]))
if dg!=1{goto a
}
dh= *_i32(a,uint32(l0)+uint32(_consts[308]))
if 4<dh{goto a
}
di= *_i32(a,uint32(l0)+uint32(_consts[309]))
if 4<di{goto a
}
dj= *_i32(a,uint32(l0)+uint32(_consts[290]))
if dj<41{goto a
}
if 2073600<da*db{goto ar
}
aX=40960
as:d8= *_i64(a,uint32(l0)+uint32(_consts[293]))
if uint64(d8)<=uint64(aX){goto a
}
if uint64(cs)<=uint64(aX){goto a
}
dk= *_i32(a,uint32(l0)+uint32(_consts[310]))
dl= *_i32(a,uint32(l0)+uint32(_consts[311]))
if uint32(dk-dl)<13{goto a
}
dm= *_i32(a,uint32(l0)+uint32(_consts[312]))
if 59<dm{goto a
}
dn= *_i32(a,uint32(b))
if dn<1280{goto a
}
do= *_i32(a,uint32(b)+8)
if do<720{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[306]))=1
dp= *_i32(a,uint32(l0)+uint32(_consts[209]))
dq= *_i32(a,uint32(dp)+72)
if dq!=8{goto a
}
dr=base.B2i32(20000<uint64(c))
if 20000<uint64(c){goto at
}
P=160
au:if 20000<uint64(c){goto av
}
Q=192
aw:ds= *_i32(a,uint32(l0)+uint32(_consts[294]))
dt= *_i32(a,uint32(l0)+uint32(_consts[295]))
if ds*dt<8294400{e=P
f=Q
goto o
}
du= *_i32(a,uint32(l0)+uint32(_consts[313]))
if du<2{e=P
f=Q
goto o
}
bM=1
e=P<<(uint(bM)%32)
f=Q<<(uint(bM)%32)
o:dv= *_i32(a,uint32(b)+8)
dw= *_i32(a,uint32(b))
if 2073599<dv*dw{goto ax
}
bN=1
ay:bO= -1
B=0
az:if B==bN{goto a
}
switch B-1{case 0:goto aA
case 1:goto aB
default:}
bP=1
R=bP
S=bP
p:aq= *_i32(a,uint32(b))
bQ=aq+(e^bO)
bR=aq*R>>(uint(S)%32)+ -64
if bQ<bR{goto aC
}
ar=bR
aD:if ar<e{goto aE
}
u=ar
aF:if aq+-64<=u{goto f
}
as= *_i32(a,uint32(b)+8)
bS=as+(f^bO)
bT=R*as>>(uint(S)%32)+ -64
if bS<bT{goto aG
}
at=bT
aH:if at<f{goto aI
}
v=at
aJ:if as+-64<=v{goto f
}
dx= *_i32(a,uint32(l0)+uint32(_consts[314]))
C=dx& -16
bU=0-C
if bU<=u-e{goto aK
}
aL:D=C
aM:dz= *_i32(a,uint32(g)+40)
dA= *_i32(a,uint32(b)+40)
if bU<=v-f{goto aN
}
aO:E=C
aP:bV=dz+v*p+u
bW=u+(dA+v*x)
bX=1
au=D<<(uint(bX)%32)+128
i=Fn26111(m,8,au<<(uint(bX)%32))
a=m.M
bY=1
av=E<<(uint(bY)%32)+128
j=Fn26111(m,8,av<<(uint(bY)%32))
a=m.M
k=Fn26111(m,8,256)
a=m.M
l=Fn26111(m,8,256)
a=m.M
if i==0{goto g
}
if j==0{goto g
}
if k==0{goto g
}
if l!=0{goto aQ
}
g:if i!=0{goto aR
}
aS:if j!=0{goto aT
}
aU:if k!=0{goto aV
}
aW:if l!=0{goto aX
}
aY:dG= *_i32(a,uint32(l0)+uint32(_consts[315]))
Fn26098(m,dG,2,8863412,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto q
}
aQ:aw=0
if aw<au{goto aZ
}
bZ=aw
a0:ax=bV-D
T=aw
a1:if T!=bZ{goto a2
}
aC=0
if aC<av{goto a3
}
b3=aC
a4:aD=bV-E*p
U=aC
a5:if U!=b3{goto a6
}
b6=128
aF=bW
W=0
a7:if W!=b6{goto a8
}
ca=128
aK=bW
X=0
a9:if X!=ca{goto ba
}
cd=5
ce=1
dQ=Fn29281(m,i,k,cd,D,D,ce,o+12)
a=m.M
dR=Fn29281(m,j,l,cd,E,E,ce,o+8)
a=m.M
F= *_i32(a,uint32(o)+8)
G= *_i32(a,uint32(o)+12)
if i!=0{goto bb
}
bc:if j!=0{goto bd
}
be:if k!=0{goto bf
}
bg:if l!=0{goto bh
}
bi:dW=base.B2i32(G<F)
if G<F{goto bj
}
cf=F
bk:cg=300
if G<F{goto bl
}
aM=dR
bm:if uint32(aM-151)<4294966995{goto bn
}
ch=150
bo:if G<F{goto bp
}
aN=0
bq:if uint32(aN-151)<4294966995{goto br
}
ci=ch
bs:if uint32(ci)<=uint32(cf){goto f
}
cj=17
if base.B2i32(4294967262<uint32(aM-cj))&base.B2i32(4294967263<=uint32(aN-cj))!=0{goto f
}
*_i32(a,uint32(l0)+uint32(_consts[306]))=0
a:aO= *_i32(a,uint32(l0)+uint32(_consts[282]))
if aO<=1{goto bt
}
bu:aP=0
if aP<aO{goto bv
}
ck=aP
bw:aQ=0
aR=aP
bx:if aQ==ck{goto e
}
aS= *_i32(a,uint32(l0)+uint32(_consts[313]))
cl=1
if aS<=cl{goto by
}
cm=aS
bz:aT=cm-1
aU=aS*aR+13764
bA:if aT!=0{goto bB
}
aQ=aQ+1
aR=aR+13568
goto bx
z:a5= *_i32(a,uint32(b)+8)
cC= *_i32(a,uint32(g)+8)
if a5==cC{goto D
}
goto A
B:cD= *_i32(a,uint32(a6-4))
Fn38023(m,cD)
a=m.M
goto C
E:a9=7
ba=2
bb= -2
bc=(a5+a9)>>(uint(ba)%32)&bb
bd=(a4+a9)>>(uint(ba)%32)&bb
goto F
G:if 76800<be*bf{ad=100000
goto j
}
ec= *_f64(a,uint32(l0)+uint32(_consts[298]))
if base.F64_lt(ec,float64(10))!=0{goto bC
}
bh=100000
bD:ac=bh
goto J
bC:bh=50000
goto bD
H:ab=8000
goto I
L:cp=5
goto M
N:cK= *_i32(a,uint32(l0)+uint32(_consts[313]))
if 1<cK{goto bE
}
bl=0
bF:bm=bl
goto O
bE:bl= -1
goto bF
P:cR= *_i32(a,uint32(bo-4))
Fn38023(m,cR)
a=m.M
goto Q
l:ah=0
goto V
R:cS=base.I32_div_u_s(int32(2147418101),y)
if uint32(cS)<uint32(bp){goto l
}
goto S
T:base.MemoryFill(m,ag,int32(0),af)
goto U
W:cT= *_i32(a,uint32(l0)+uint32(_consts[315]))
Fn26098(m,cT,2,9392797,0)
a=m.M
cU=m.ExcPending
if cU==0{goto X
}
q:return
Y:ai=bq
goto Z
aa:aj=s
goto ab
ad:bw=16
bx=t-z<<4
if bw<=bx{goto bG
}
by=bx
bH:A=0
L=bu
N=bv
al=ak
am=K
aW=Z
bI:if A==aj{goto bJ
}
cY= *_i32(a,uint32(l0)+uint32(_consts[316]))
if cY==0{goto h
}
cZ= *_i32(a,uint32(l0)+uint32(_consts[317]))
if cZ<=0{goto h
}
bz=16
bA=d-A<<4
if bz<=bA{goto bK
}
bB=bA
bL:an=al
ao=0
bM:if by<=ao{w=0
goto r
}
O=0
bN:if O<bB{goto bO
}
an=an+d<<2
ao=ao+4
goto bM
bG:by=bw
goto bH
bJ:bu=L+(p-s)<<(uint(bt)%32)
bv=N+(x-s)<<(uint(bt)%32)
K=am
Z=aW
z=z+1
ak=ak+d<<4
goto ac
r:bC= *_i32(a,uint32(l0)+uint32(_consts[288]))
if bC!=0{goto bP
}
bQ:d6= *_i64(a,uint32(l0)+uint32(_consts[289]))
if uint64(d6)<uint64(w){goto bR
}
bS:bD= -64
A=A+1
L=L-bD
N=N-bD
al=al+16
am=base.B2i32(w==0)+am
aW=aW+w
goto bI
h:c1= *_i32(a,uint32(l0))
c2= *_i32(a,uint32(c1)+uint32(_consts[318]))
c3=m.T0[c2].(func(*base.Module,int32,int32,int32,int32)int32)(m,N,x,L,p)
a=m.M
c4=m.ExcPending
if c4!=0{goto q
}
w=base.I64_extend_i32_u(c3)
goto r
bK:bB=bz
goto bL
bO:c0=int32(*_u8(a,uint32(O+an)))
if c0!=0{O=O+4
goto bN
}
goto h
bP: *_i64(a,uint32(bC+A<<3+z*s<<3))=w
goto bQ
bR: *_i64(a,uint32(l0)+uint32(_consts[289]))=w
goto bS
ae:d7=base.I64_div_u_s(Z,base.I64_extend_i32_u(h))
c=d7
goto af
ag:bF=I
goto ah
ai:bI=h>>2*bH
goto aj
al:c7=base.I32_div_s((h-K)*100,h)
*_i32(a,uint32(l0)+uint32(_consts[290]))=c7
goto am
an: *_i32(a,uint32(l0)+uint32(_consts[319]))=0
goto ao
ap: *_i32(a,uint32(l0)+uint32(_consts[319]))=1
*_i32(a,uint32(l0)+uint32(_consts[320]))=0
goto aq
e:cn= *_i32(a,uint32(l0)+uint32(_consts[282]))
if cn<2{goto d
}
d0= *_i32(a,uint32(l0)+uint32(_consts[313]))
co=13568
d1= *_i32(a,uint32(l0)+uint32(_consts[321]))
d2= *_i32(a,uint32(l0)+uint32(_consts[304]))
n=d1+d2*co
aV=cn
bT:if aV==0{goto d
}
d3= *_i32(a,uint32(l0)+uint32(_consts[291]))
*_i32(a,uint32(n- -64))=d3
d9= *_i64(a,uint32(l0)+uint32(_consts[303]))
*_i64(a,uint32(n+216))=d9
ea= *_i64(a,uint32(l0)+uint32(_consts[292]))
*_i64(a,uint32(n+200))=ea
d4= *_i32(a,uint32(l0)+uint32(_consts[290]))
*_i32(a,uint32(n+616))=d4
eb= *_i64(a,uint32(l0)+uint32(_consts[289]))
*_i64(a,uint32(n+624))=eb
n=n+d0*co
aV=aV-1
goto bT
ar:aX=122880
goto as
at:P=512
goto au
av:Q=512
goto aw
ax:bN=3
goto ay
aB:R=3
S=2
goto p
aA:R=B
S=2
goto p
f:B=B+1
goto az
aC:ar=bQ
goto aD
aE:u=e
goto aF
aG:at=bS
goto aH
aI:v=f
goto aJ
aK:dy= *_i32(a,uint32(l0)+uint32(_consts[295]))
if e+u<=dy+C{D=e
goto aM
}
goto aL
aN:dB= *_i32(a,uint32(l0)+uint32(_consts[294]))
if v+f<=dB+C{E=f
goto aP
}
goto aO
aR:dC= *_i32(a,uint32(i-4))
Fn38023(m,dC)
a=m.M
goto aS
aT:dD= *_i32(a,uint32(j-4))
Fn38023(m,dD)
a=m.M
goto aU
aV:dE= *_i32(a,uint32(k-4))
Fn38023(m,dE)
a=m.M
goto aW
aX:dF= *_i32(a,uint32(l-4))
Fn38023(m,dF)
a=m.M
goto aY
aZ:bZ=au
goto a0
a2:b0=0
ay=i+T<<1
*_u16(a,uint32(ay))=uint16(b0)
az=128
aA=ax
aB=b0
bU:if az==0{dJ=base.I32_extend16_s(aB)>>6
*_u16(a,uint32(ay))=uint16(dJ)
b2=1
ax=ax+b2
T=T+b2
goto a1
}
dI=int32(*_u8(a,uint32(aA)))
b1=aB+dI
*_u16(a,uint32(ay))=uint16(b1)
az=az-1
aA=p+aA
aB=b1
goto bU
a3:b3=av
goto a4
a6:b4=0
aE=b4
V=b4
bV:if V!=128{dL=int32(*_u8(a,uint32(aD+V)))
aE=aE+dL
V=V+1
goto bV
}
b5=1
dK=base.I32_extend16_s(aE)>>7
*_u16(a,uint32(j+U<<(uint(b5)%32)))=uint16(dK)
aD=aD+p
U=U+b5
goto a5
a8:b7=0
aG=k+W<<1
*_u16(a,uint32(aG))=uint16(b7)
aH=b6
aI=aF
aJ=b7
bW:if aH==0{dN=base.I32_extend16_s(aJ)>>6
*_u16(a,uint32(aG))=uint16(dN)
b9=1
aF=aF+b9
W=W+b9
goto a7
}
dM=int32(*_u8(a,uint32(aI)))
b8=aJ+dM
*_u16(a,uint32(aG))=uint16(b8)
aH=aH-1
aI=x+aI
aJ=b8
goto bW
ba:cb=0
aL=cb
Y=cb
bX:if Y!=ca{dP=int32(*_u8(a,uint32(aK+Y)))
aL=aL+dP
Y=Y+1
goto bX
}
cc=1
dO=base.I32_extend16_s(aL)>>7
*_u16(a,uint32(l+X<<(uint(cc)%32)))=uint16(dO)
aK=aK+x
X=X+cc
goto a9
bb:dS= *_i32(a,uint32(i-4))
Fn38023(m,dS)
a=m.M
goto bc
bd:dT= *_i32(a,uint32(j-4))
Fn38023(m,dT)
a=m.M
goto be
bf:dU= *_i32(a,uint32(k-4))
Fn38023(m,dU)
a=m.M
goto bg
bh:dV= *_i32(a,uint32(l-4))
Fn38023(m,dV)
a=m.M
goto bi
bj:cf=G
goto bk
bl:aM=0
goto bm
bn:ch=cg
goto bo
bp:aN=dQ
goto bq
br:ci=cg
goto bs
bt:dX= *_i32(a,uint32(l0)+uint32(_consts[313]))
if dX<2{goto e
}
goto bu
bv:ck=aO
goto bw
by:cm=cl
goto bz
bB:dY= *_i32(a,uint32(l0)+uint32(_consts[321]))
dZ= *_i32(a,uint32(l0)+uint32(_consts[306]))
*_i32(a,uint32(dY+aU))=dZ
aT=aT-1
aU=aU+13568
goto bA
}
func Fn29820(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var P,x,t,b,bo,bp,ay,az,bq,dT,br,aA,bs,bt,Q,dU int32
var aB,dV,dW,bu,dX,bv,y,f,d,c,bw,aC,dY,dZ,bx,d0 int32
var d1,by,d2,aD,d3,d4,bz,d5,bA,e,d6,d7,d8,R,o,d9 int32
var ea,bB,aE,S,T,eb,aF,aG,bC,bD,bE,bF,ec,bG,ed,bH int32
var bI,bJ,bK,bL,aH,ee,ef,eg,eh,ei,aI,U,aJ,ej,bM,bN int32
var bO,bP,bQ,ek,bR,bS,bT,el,em,i,en,eo,ep,eq,er,es int32
var aK,V,aL,et,bU,bV,bW,bX,bY,eu,bZ,b0,b1,aM,ev,W int32
var p,ew,ex,b2,aN,X,Y,ey,aO,aP,b3,b4,b5,b6,ez,b7 int32
var eA,Z,eB,aa,aQ,eC,b8,b9,ca,cb,cc,eD,cd,ce,cf,eE int32
var eF,cg,aR,ab,aS,eG,ch,ci,cj,ck,cl,eH,cm,cn,co,cp int32
var eI,eJ,eK,eL,ac,cq,eM,cr,aT,eN,z,A,aU,cs,ad,ae int32
var ct,eO,cu,cv,aV,B,cw,eP,aW,af,aX,eQ,cx,cy,cz,cA int32
var cB,eR,cC,cD,cE,cF,ag,ah,q,eS,eT,cG,aY,ai,aj,eU int32
var aZ,a0,cH,cI,cJ,cK,eV,cL,ak,cM,eW,cN,a1,eX,C,D int32
var a2,cO,al,am,cP,eY,cQ,cR,a3,E,an,cS,cT,cU,cV,n int32
var eZ,e0,e1,e2,g,ao,F,cW,cX,cY,ap,aq,cZ,c0,a4,c1 int32
var c2,k,c3,c4,a5,c5,a6,c6,c7,c8,e3,c9,r,da,ar,e4 int32
var a7,e5,db,e6,dc,e7,a8,dd,de,as,df,e8,dg,dh,a9,di int32
var ba,at,e9,bb,u,G,fa,bc,fb,fc,dj,fd,dk,au,H,fe int32
var bd,dl,ff,be,dm,bf,dn,fg,bg,do,fh,av,aw,v,bh,dp int32
var bi,fi,dq,fj,ax,dr,fk,ds,bj,I,J,w,s,K,j,h int32
var fl,fm,fn,fo,L,dt,fp,fq,fr,du,fs,ft,dv,dw,dx,fu int32
var dy,fv,bk int32
var fw,fx,fy,fz,fA,dz,dA,fB,fC,dB,fD,dC,bl,N,fE,dD int64
var dE,fF,fG,dF,fH,fI,O,dG,dH,dI,fJ,dJ,fK,bm,fL,dK int64
var dL,fM,fN,dM,fO,dN,dO,dP,fP,dQ,dR,dS,bn,l,fQ,fR int64
var fS,fT int64
P= *_i32(a,uint32(l0)+112)
x=base.I32_div_s(P,l2)
t=l0+124
b=l0+24
bo=l2*l4
bp=2
ay=l1+bo<<(uint(bp)%32)
az=l1+P<<(uint(bp)%32)
if bo<=P{j=x
h=az
goto a
}
bq=P-l2*x
dT= *_i32(a,uint32(l0)+56)
if dT!=0{goto u
}
br=16777216
v:aA= *_i32(a,uint32(l0)+120)
bs= *_i32(a,uint32(l0)+148)
bt=l0+136
Q=l0- -64
dU= *_i32(a,uint32(l0)+168)
aB= *_i32(a,uint32(l0)+152)
if aB!=0{goto w
}
bv=0
x:y=bq
f=az
d=x
c=az
bw=dU+bv*548
aC=br
y:if aC<=d{goto z
}
by=aC
A:if y&bs==0{goto B
}
e=bw
C:d6= *_i32(a,uint32(e)+28)
if d6!=0{goto D
}
d8= *_i32(a,uint32(l0)+44)
if 32<=d8{goto E
}
F:ed= *_i32(a,uint32(e)+32)
if ed!=0{goto G
}
ei= *_i32(a,uint32(e))
bl= *_i64(a,uint32(l0)+24)
aI= *_i32(a,uint32(l0)+44)
U=ei+base.I32_wrap_i64(int64(uint64(bl)>>(uint(base.I64_extend_i32_u(aI))%64)))&255<<2
aJ=int32(*_u8(a,uint32(U)))
if 9<=uint32(aJ){goto H
}
bR=U
bS=aI
bT=aJ
I: *_i32(a,uint32(l0)+44)=bT&255+bS
el= *_i32(a,uint32(l0)+48)
if el!=0{j=d
h=c
goto a
}
em=int32(*_u16(a,uint32(bR)+2))
i=em
N=bl
J:en= *_i32(a,uint32(l0)+40)
eo= *_i32(a,uint32(l0)+36)
if en==eo{goto K
}
L:if i<=255{goto M
}
if uint32(i)<=279{goto N
}
if aA+280<=i{goto c
}
dm= *_i32(a,uint32(t))
if uint32(f)<uint32(c){goto O
}
do=f
P:fh= *_i32(a,uint32(dm+i<<2-1120))
av=do
aw=fh
g: *_i32(a,uint32(c))=aw
v=av
Q:bh=c+4
dp=y+1
if dp<l2{goto R
}
bi=d+1
if l5==0{goto h
}
if l4<=d{goto h
}
if bi&15!=0{goto h
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l0,bi)
a=m.M
fi=m.ExcPending
if fi!=0{goto i
}
h:dq=0
if aA<=dq{bj=v
goto n
}
if uint32(bh)<=uint32(v){bj=v
goto n
}
fj= *_i32(a,uint32(t))
ax=v
S:dr= *_i32(a,uint32(ax))
fk= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(fj+int32(uint32(dr*506832829)>>(uint(fk)%32))<<2))=dr
ds=ax+4
if uint32(ax)<uint32(c){ax=ds
goto S
}
bj=ds
n:I=dq
J=bj
w=bi
s=bh
K=e
d:if uint32(s)<uint32(ay){y=I
f=J
d=w
c=s
bw=K
aC=by
goto y
}
j=w
h=s
a:fl= *_i32(a,uint32(l0)+48)
if fl!=0{L=1
goto o
}
fm= *_i32(a,uint32(l0)+40)
fn= *_i32(a,uint32(l0)+36)
if fm!=fn{L=0
goto o
}
fo= *_i32(a,uint32(l0)+44)
L=base.B2i32(64<fo)
o: *_i32(a,uint32(l0)+48)=L
dt= *_i32(a,uint32(l0)+56)
if dt==0{goto j
}
if L==0{goto j
}
if uint32(ay)<=uint32(h){goto j
}
*_i32(a,uint32(l0))=5
fQ= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b))=fQ
fR= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+8)=fR
fS= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+16)=fS
fT= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+24)=fT
fp= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(l0)+112)=fp
fq= *_i32(a,uint32(l0)+120)
if fq<=0{bk=1
goto k
}
fr= *_i32(a,uint32(t)+8)
du=int32(4)<<(uint(fr)%32)
if du!=0{goto T
}
U:return 1
k:return bk
c:dy=0
fv= *_i32(a,uint32(l0))
switch fv{case 0,5:goto V
default:bk=dy
goto k
}
u:br=x
goto v
w:dV= *_i32(a,uint32(l0)+160)
dW= *_i32(a,uint32(l0)+156)
bu=2
dX= *_i32(a,uint32(dV+dW*(x>>(uint(aB)%32))<<(uint(bu)%32)+bq>>(uint(aB)%32)<<(uint(bu)%32)))
bv=dX
goto x
z:fw= *_i64(a,uint32(b)+24)
*_i64(a,uint32(Q)+24)=fw
fx= *_i64(a,uint32(b)+16)
*_i64(a,uint32(Q)+16)=fx
fy= *_i64(a,uint32(b)+8)
*_i64(a,uint32(Q)+8)=fy
fz= *_i64(a,uint32(b))
*_i64(a,uint32(Q))=fz
*_i32(a,uint32(l0)+96)=(c-l1)>>2
dY= *_i32(a,uint32(l0)+120)
if 0<dY{goto W
}
X:by=d+8
goto A
W:dZ= *_i32(a,uint32(bt)+8)
bx=int32(4)<<(uint(dZ)%32)
if bx!=0{goto Y
}
Z:goto X
Y:d0= *_i32(a,uint32(bt))
d1= *_i32(a,uint32(t))
base.MemoryCopy(m,d0,d1,bx)
goto Z
B:d2= *_i32(a,uint32(l0)+168)
aD= *_i32(a,uint32(l0)+152)
if aD!=0{goto aa
}
bA=0
ab:e=d2+bA*548
goto C
aa:d3= *_i32(a,uint32(l0)+160)
d4= *_i32(a,uint32(l0)+156)
bz=2
d5= *_i32(a,uint32(d3+d4*(d>>(uint(aD)%32))<<(uint(bz)%32)+y>>(uint(aD)%32)<<(uint(bz)%32)))
bA=d5
goto ab
D:d7= *_i32(a,uint32(e)+24)
av=f
aw=d7
goto g
E:R= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(b)+16)
if uint32(o+8)<uint32(R){goto ac
}
bB= *_i32(a,uint32(b)+20)
if 8<=bB{goto ad
}
bE=o
bF=1
ae:ec= *_i32(a,uint32(b)+24)
if bF|base.B2i32(bE!=R)!=0{goto af
}
bG=1
ag:if bG!=0{goto ah
}
p:goto F
ac:fA= *_i64(a,uint32(b))
dz=32
dA=int64(uint64(fA)>>(uint(dz)%64))
*_i64(a,uint32(b))=dA
d9= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=d9-32
ea= *_i32(a,uint32(b)+8)
fB=int64(*_u32(a,uint32(ea+o)))
*_i32(a,uint32(b)+16)=o+4
*_i64(a,uint32(b))=fB<<(uint(dz)%64)|dA
goto p
ad:if uint32(R)<uint32(o){goto ai
}
aE=R
aj:S=o
T=bB
ak:if S==aE{goto al
}
fC= *_i64(a,uint32(b))
dB=int64(uint64(fC)>>8)
*_i64(a,uint32(b))=dB
eb= *_i32(a,uint32(b)+8)
fD=int64(*_u8(a,uint32(eb+S)))
aF=T-8
*_i32(a,uint32(b)+20)=aF
aG=S+1
*_i32(a,uint32(b)+16)=aG
*_i64(a,uint32(b))=fD<<56|dB
if 15<T{S=aG
T=aF
goto ak
}
bC=aG
bD=aF
am:bE=bC
bF=base.B2i32(bD<65)
goto ae
ai:aE=o
goto aj
al:bC=aE
bD=T
goto am
af:bG=ec
goto ag
ah: *_i64(a,uint32(b)+20)=4294967296
goto p
G:dC= *_i64(a,uint32(l0)+24)
bH= *_i32(a,uint32(l0)+44)
bI=e+base.I32_wrap_i64(int64(uint64(dC)>>(uint(base.I64_extend_i32_u(bH))%64)))&63<<3
bJ= *_i32(a,uint32(bI)+36)
bK=bJ+bH
bL= *_i32(a,uint32(bI)+40)
if bJ<=255{goto an
}
*_i32(a,uint32(l0)+44)=bK-256
aH=bL
ao:ee= *_i32(a,uint32(l0)+48)
if ee!=0{j=d
h=c
goto a
}
ef= *_i32(a,uint32(l0)+40)
eg= *_i32(a,uint32(l0)+36)
if ef==eg{goto ap
}
aq:if aH!=0{i=aH
N=dC
goto J
}
v=f
goto Q
an: *_i32(a,uint32(l0)+44)=bK
*_i32(a,uint32(c))=bL
aH=0
goto ao
ap:eh= *_i32(a,uint32(l0)+44)
if 64<eh{j=d
h=c
goto a
}
goto aq
H:ej=int32(*_u16(a,uint32(U)+2))
bM=2
bN=8
bO=aI+bN
bP= -1
bQ=U+ej<<(uint(bM)%32)+base.I32_wrap_i64(int64(uint64(bl)>>(uint(base.I64_extend_i32_u(bO))%64)))&int32(int64(bP<<(uint(aJ-bN)%32))^int64(bP))<<(uint(bM)%32)
ek=int32(*_u8(a,uint32(bQ)))
bR=bQ
bS=bO
bT=ek
goto I
K:ep= *_i32(a,uint32(l0)+44)
if 64<ep{j=d
h=c
goto a
}
goto L
M:eq= *_i32(a,uint32(e)+20)
if eq!=0{goto ar
}
es= *_i32(a,uint32(e)+4)
aK= *_i32(a,uint32(l0)+44)
V=es+base.I32_wrap_i64(int64(uint64(N)>>(uint(base.I64_extend_i32_u(aK))%64)))&255<<2
aL=int32(*_u8(a,uint32(V)))
if 9<=uint32(aL){goto as
}
bZ=aK
b0=V
b1=aL
at:aM=b1&255+bZ
*_i32(a,uint32(l0)+44)=aM
ev=int32(*_u16(a,uint32(b0)+2))
if 32<=aM{goto au
}
Z=aM
O=N
av:eB= *_i32(a,uint32(e)+8)
aa=eB+base.I32_wrap_i64(int64(uint64(O)>>(uint(base.I64_extend_i32_u(Z))%64)))&255<<2
aQ=int32(*_u8(a,uint32(aa)))
if 9<=uint32(aQ){goto aw
}
cd=Z
ce=aa
cf=aQ
ax:eE=int32(*_u16(a,uint32(ce)+2))
eF= *_i32(a,uint32(e)+12)
cg=255
aR=cd+cf&cg
ab=eF+base.I32_wrap_i64(int64(uint64(O)>>(uint(base.I64_extend_i32_u(aR))%64)))&cg<<2
aS=int32(*_u8(a,uint32(ab)))
if 9<=uint32(aS){goto ay
}
cm=ab
cn=aR
co=aS
az:cp=co&255+cn
*_i32(a,uint32(l0)+44)=cp
eI= *_i32(a,uint32(l0)+48)
if eI!=0{j=d
h=c
goto a
}
eJ=int32(*_u16(a,uint32(cm)+2))
eK= *_i32(a,uint32(l0)+40)
eL= *_i32(a,uint32(l0)+36)
if base.B2i32(eK==eL)&base.B2i32(64<cp)!=0{j=d
h=c
goto a
}
av=f
aw=ev<<16|i<<8|eE|eJ<<24
goto g
ar:er= *_i32(a,uint32(e)+24)
av=f
aw=er|i<<8
goto g
as:et=int32(*_u16(a,uint32(V)+2))
bU=2
bV=8
bW=aK+bV
bX= -1
bY=V+et<<(uint(bU)%32)+base.I32_wrap_i64(int64(uint64(N)>>(uint(base.I64_extend_i32_u(bW))%64)))&int32(int64(bX<<(uint(aL-bV)%32))^int64(bX))<<(uint(bU)%32)
eu=int32(*_u8(a,uint32(bY)))
bZ=bW
b0=bY
b1=eu
goto at
au:W= *_i32(a,uint32(b)+12)
p= *_i32(a,uint32(b)+16)
if uint32(p+8)<uint32(W){goto aA
}
b2= *_i32(a,uint32(b)+20)
if 8<=b2{goto aB
}
b5=p
b6=1
aC:ez= *_i32(a,uint32(b)+24)
if b6|base.B2i32(b5!=W)!=0{goto aD
}
b7=1
aE:if b7!=0{goto aF
}
q:fI= *_i64(a,uint32(l0)+24)
eA= *_i32(a,uint32(l0)+44)
Z=eA
O=fI
goto av
aA:fE= *_i64(a,uint32(b))
dD=32
dE=int64(uint64(fE)>>(uint(dD)%64))
*_i64(a,uint32(b))=dE
ew= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ew-32
ex= *_i32(a,uint32(b)+8)
fF=int64(*_u32(a,uint32(ex+p)))
*_i32(a,uint32(b)+16)=p+4
*_i64(a,uint32(b))=fF<<(uint(dD)%64)|dE
goto q
aB:if uint32(W)<uint32(p){goto aG
}
aN=W
aH:X=p
Y=b2
aI:if X==aN{goto aJ
}
fG= *_i64(a,uint32(b))
dF=int64(uint64(fG)>>8)
*_i64(a,uint32(b))=dF
ey= *_i32(a,uint32(b)+8)
fH=int64(*_u8(a,uint32(ey+X)))
aO=Y-8
*_i32(a,uint32(b)+20)=aO
aP=X+1
*_i32(a,uint32(b)+16)=aP
*_i64(a,uint32(b))=fH<<56|dF
if 15<Y{X=aP
Y=aO
goto aI
}
b3=aP
b4=aO
aK:b5=b3
b6=base.B2i32(b4<65)
goto aC
aG:aN=p
goto aH
aJ:b3=aN
b4=Y
goto aK
aD:b7=ez
goto aE
aF: *_i64(a,uint32(b)+20)=4294967296
goto q
aw:eC=int32(*_u16(a,uint32(aa)+2))
b8=2
b9=8
ca=Z+b9
cb= -1
cc=aa+eC<<(uint(b8)%32)+base.I32_wrap_i64(int64(uint64(O)>>(uint(base.I64_extend_i32_u(ca))%64)))&int32(int64(cb<<(uint(aQ-b9)%32))^int64(cb))<<(uint(b8)%32)
eD=int32(*_u8(a,uint32(cc)))
cd=ca
ce=cc
cf=eD
goto ax
ay:eG=int32(*_u16(a,uint32(ab)+2))
ch=2
ci=8
cj=aR+ci
ck= -1
cl=ab+eG<<(uint(ch)%32)+base.I32_wrap_i64(int64(uint64(O)>>(uint(base.I64_extend_i32_u(cj))%64)))&int32(int64(ck<<(uint(aS-ci)%32))^int64(ck))<<(uint(ch)%32)
eH=int32(*_u8(a,uint32(cl)))
cm=cl
cn=cj
co=eH
goto az
N:if uint32(i)<260{goto aL
}
ac=int32(uint32(i-258)>>1)
cq=0
if 24<ac{aV=cq
goto r
}
eM= *_i32(a,uint32(b)+24)
if eM!=0{aV=cq
goto r
}
cr= *_i32(a,uint32(b)+20)
aT=cr+ac
*_i32(a,uint32(b)+20)=aT
eN= *_i32(a,uint32(ac<<2)+uint32(_consts[322]))
dG= *_i64(a,uint32(b))
z=eN&base.I32_wrap_i64(int64(uint64(dG)>>(uint(base.I64_extend_i32_u(cr))%64)))
if aT<8{B=z
goto e
}
A= *_i32(a,uint32(b)+16)
aU= *_i32(a,uint32(b)+12)
if uint32(aU)<uint32(A){goto aM
}
cs=aU
aN:ad=0
ae=aT
dH=dG
aO:if ad+(A-cs)!=0{goto aP
}
if uint32(ae)<65{B=z
goto e
}
if uint32(aU)<uint32(A){B=z
goto e
}
aV=z
r: *_i64(a,uint32(b)+20)=4294967296
B=aV
e:fK= *_i64(a,uint32(b))
bm=fK
cw=int32(int64(B)+int64((i&1|2)<<(uint(ac)%32)))
aQ:eP= *_i32(a,uint32(e)+16)
aW= *_i32(a,uint32(l0)+44)
af=eP+base.I32_wrap_i64(int64(uint64(bm)>>(uint(base.I64_extend_i32_u(aW))%64)))&255<<2
aX=int32(*_u8(a,uint32(af)))
if 9<=uint32(aX){goto aR
}
cC=af
cD=aW
cE=aX
aS:cF=cE&255+cD
*_i32(a,uint32(l0)+44)=cF
ag=int32(*_u16(a,uint32(cC)+2))
if 32<=cF{goto aT
}
aU:if 4<=uint32(ag){goto aV
}
an=ag
aW:if 121<=an+1{n=an-119
goto aX
}
cS=1
cT=int32(*_u8(a,uint32(an)+uint32(_consts[323])))
cU=int32(uint32(cT)>>4)*l2-cT&15+8
if cU<=cS{goto aY
}
cV=cU
aZ:n=cV
aX:eZ= *_i32(a,uint32(l0)+48)
if eZ!=0{j=d
h=c
goto a
}
e0= *_i32(a,uint32(l0)+40)
e1= *_i32(a,uint32(l0)+36)
if e0==e1{goto a0
}
a1:if(c-l1)>>2<n{goto c
}
g=cw+1
if(l1+l2*l3<<2-c)>>2<g{goto c
}
ao=0
F=c-n<<2
if c&3!=0{goto l
}
if 2<n{goto l
}
if g<4{goto l
}
if n==1{goto a2
}
dS= *_i64(a,uint32(F))
cX=base.I32_wrap_i64(dS)
bn=dS
a3:if c&4!=0{goto a4
}
ap=c
l=bn
aq=g
cZ=F
a5:c0=1
a4=int32(uint32(aq)>>(uint(c0)%32))
c1=7
c2=a4&c1
if uint32(c1)<=uint32(a4-c0){goto a6
}
c5=ao
a7:a6=ap+c5<<3
c6=c2
a8: *_i64(a,uint32(a6))=l
c7=c6-1
if c7!=0{a6=a6+8
c6=c7
goto a8
}
a9:if aq&1==0{goto b
}
c8=aq<<2& -8
e3= *_i32(a,uint32(c8+cZ))
*_i32(a,uint32(ap+c8))=e3
b:a9=y+g
if l2<=a9{goto ba
}
u=a9
G=d
bb:if u&bs!=0{goto bc
}
au=e
bd:H=g<<2+c
if aA<=0{I=u
J=f
w=G
s=H
K=au
goto d
}
if uint32(H)<=uint32(f){I=u
J=f
w=G
s=H
K=au
goto d
}
fe= *_i32(a,uint32(t))
bd=f
be:dl= *_i32(a,uint32(bd))
ff= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(fe+int32(uint32(dl*506832829)>>(uint(ff)%32))<<2))=dl
be=bd+4
if uint32(be)<uint32(H){bd=be
goto be
}
I=u
J=be
w=G
s=H
K=au
goto d
aL:bm=N
cw=i-256
goto aQ
aM:cs=A
goto aN
aP:dI=int64(uint64(dH)>>8)
*_i64(a,uint32(b))=dI
ct=ad+A
eO= *_i32(a,uint32(b)+8)
fJ=int64(*_u8(a,uint32(ct+eO)))
cu=ae-8
*_i32(a,uint32(b)+20)=cu
cv=1
*_i32(a,uint32(b)+16)=ct+cv
dJ=fJ<<56|dI
*_i64(a,uint32(b))=dJ
if 15<ae{ad=ad+cv
ae=cu
dH=dJ
goto aO
}
B=z
goto e
aR:eQ=int32(*_u16(a,uint32(af)+2))
cx=2
cy=8
cz=aW+cy
cA= -1
cB=af+eQ<<(uint(cx)%32)+base.I32_wrap_i64(int64(uint64(bm)>>(uint(base.I64_extend_i32_u(cz))%64)))&int32(int64(cA<<(uint(aX-cy)%32))^int64(cA))<<(uint(cx)%32)
eR=int32(*_u8(a,uint32(cB)))
cC=cB
cD=cz
cE=eR
goto aS
aT:ah= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(b)+16)
if uint32(q+8)<uint32(ah){goto bf
}
cG= *_i32(a,uint32(b)+20)
if 8<=cG{goto bg
}
cJ=q
cK=1
bh:eV= *_i32(a,uint32(b)+24)
if cK|base.B2i32(cJ!=ah)!=0{goto bi
}
cL=1
bj:if cL!=0{goto bk
}
s:goto aU
bf:fL= *_i64(a,uint32(b))
dK=32
dL=int64(uint64(fL)>>(uint(dK)%64))
*_i64(a,uint32(b))=dL
eS= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=eS-32
eT= *_i32(a,uint32(b)+8)
fM=int64(*_u32(a,uint32(eT+q)))
*_i32(a,uint32(b)+16)=q+4
*_i64(a,uint32(b))=fM<<(uint(dK)%64)|dL
goto s
bg:if uint32(ah)<uint32(q){goto bl
}
aY=ah
bm:ai=q
aj=cG
bn:if ai==aY{goto bo
}
fN= *_i64(a,uint32(b))
dM=int64(uint64(fN)>>8)
*_i64(a,uint32(b))=dM
eU= *_i32(a,uint32(b)+8)
fO=int64(*_u8(a,uint32(eU+ai)))
aZ=aj-8
*_i32(a,uint32(b)+20)=aZ
a0=ai+1
*_i32(a,uint32(b)+16)=a0
*_i64(a,uint32(b))=fO<<56|dM
if 15<aj{ai=a0
aj=aZ
goto bn
}
cH=a0
cI=aZ
bp:cJ=cH
cK=base.B2i32(cI<65)
goto bh
bl:aY=q
goto bm
bo:cH=aY
cI=aj
goto bp
bi:cL=eV
goto bj
bk: *_i64(a,uint32(b)+20)=4294967296
goto s
aV:ak=int32(uint32(ag-2)>>1)
cM=0
if 24<ak{a3=cM
goto t
}
eW= *_i32(a,uint32(b)+24)
if eW!=0{a3=cM
goto t
}
cN= *_i32(a,uint32(b)+20)
a1=cN+ak
*_i32(a,uint32(b)+20)=a1
eX= *_i32(a,uint32(ak<<2)+uint32(_consts[322]))
dN= *_i64(a,uint32(b))
C=eX&base.I32_wrap_i64(int64(uint64(dN)>>(uint(base.I64_extend_i32_u(cN))%64)))
if a1<8{E=C
goto f
}
D= *_i32(a,uint32(b)+16)
a2= *_i32(a,uint32(b)+12)
if uint32(a2)<uint32(D){goto bq
}
cO=a2
br:al=0
am=a1
dO=dN
bs:if al+(D-cO)!=0{goto bt
}
if uint32(am)<65{E=C
goto f
}
if uint32(a2)<uint32(D){E=C
goto f
}
a3=C
t: *_i64(a,uint32(b)+20)=4294967296
E=a3
f:an=int32(int64(E)+int64((ag&1|2)<<(uint(ak)%32)))
goto aW
bq:cO=D
goto br
bt:dP=int64(uint64(dO)>>8)
*_i64(a,uint32(b))=dP
cP=al+D
eY= *_i32(a,uint32(b)+8)
fP=int64(*_u8(a,uint32(cP+eY)))
cQ=am-8
*_i32(a,uint32(b)+20)=cQ
cR=1
*_i32(a,uint32(b)+16)=cP+cR
dQ=fP<<56|dP
*_i64(a,uint32(b))=dQ
if 15<am{al=al+cR
am=cQ
dO=dQ
goto bs
}
E=C
goto f
aY:cV=cS
goto aZ
a0:e2= *_i32(a,uint32(l0)+44)
if 64<e2{j=d
h=c
goto a
}
goto a1
l:if n<g{goto bu
}
dh=g<<2
if dh==0{goto b
}
base.MemoryCopy(m,c,F,dh)
goto b
a2:cW= *_i32(a,uint32(F))
dR=base.I64_extend_i32_u(cW)
cX=cW
bn=dR<<32|dR
goto a3
a4: *_i32(a,uint32(c))=cX
cY=4
ap=c+cY
l=base.I64_rotl(bn,int64(32))
aq=g-1
cZ=F+cY
goto a5
a6:k=ap
c3=ao
bv: *_i64(a,uint32(k))=l
*_i64(a,uint32(k+56))=l
*_i64(a,uint32(k+48))=l
*_i64(a,uint32(k+40))=l
*_i64(a,uint32(k+32))=l
*_i64(a,uint32(k+24))=l
*_i64(a,uint32(k+16))=l
c4=8
*_i64(a,uint32(k+c4))=l
a5=c3+c4
if a4&2147483640!=a5{k=k- -64
c3=a5
goto bv
}
if c2==0{goto a9
}
c5=a5
goto a7
bu:if g<=0{goto b
}
c9=g&3
if 4<=uint32(g){goto bw
}
dd=ao
bx:de=2
as=c+dd<<(uint(de)%32)
df=c9
by:e8= *_i32(a,uint32(as+(0-n<<(uint(de)%32))))
*_i32(a,uint32(as))=e8
dg=df-1
if dg!=0{as=as+4
df=dg
goto by
}
goto b
bw:r=c
da=ao
bz:ar=r+(0-n<<2)
e4= *_i32(a,uint32(ar))
*_i32(a,uint32(r))=e4
a7=4
e5= *_i32(a,uint32(ar+a7))
*_i32(a,uint32(r+a7))=e5
db=8
e6= *_i32(a,uint32(ar+db))
*_i32(a,uint32(r+db))=e6
dc=12
e7= *_i32(a,uint32(ar+dc))
*_i32(a,uint32(r+dc))=e7
a8=da+a7
if g&2147483644!=a8{r=r+16
da=a8
goto bz
}
if c9==0{goto b
}
dd=a8
goto bx
ba:di=a9
ba=d
bA:at=ba+1
if l5==0{goto m
}
if l4<=ba{goto m
}
if at&15!=0{goto m
}
m.T0[l5].(func(*base.Module,int32,int32))(m,l0,at)
a=m.M
e9=m.ExcPending
if e9!=0{goto i
}
m:bb=di-l2
if l2<=bb{di=bb
ba=at
goto bA
}
u=bb
G=at
goto bb
i:return 0
bc:fa= *_i32(a,uint32(l0)+168)
bc= *_i32(a,uint32(l0)+152)
if bc!=0{goto bB
}
dk=0
bC:au=fa+dk*548
goto bd
bB:fb= *_i32(a,uint32(l0)+160)
fc= *_i32(a,uint32(l0)+156)
dj=2
fd= *_i32(a,uint32(fb+fc*(G>>(uint(bc)%32))<<(uint(dj)%32)+u>>(uint(bc)%32)<<(uint(dj)%32)))
dk=fd
goto bC
O:bf=f
bD:dn= *_i32(a,uint32(bf))
fg= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(dm+int32(uint32(dn*506832829)>>(uint(fg)%32))<<2))=dn
bg=bf+4
if uint32(bg)<uint32(c){bf=bg
goto bD
}
do=bg
goto P
R:I=dp
J=v
w=d
s=bh
K=e
goto d
j:dv=0
if L!=0{goto bE
}
dw=dv
bF:if dw!=0{goto c
}
if l5!=0{goto bG
}
bH: *_i32(a,uint32(l0))=0
*_i32(a,uint32(l0)+112)=(h-l1)>>2
return 1
T:fs= *_i32(a,uint32(t))
ft= *_i32(a,uint32(l0+136))
base.MemoryCopy(m,fs,ft,du)
goto U
bE:dw=base.B2i32(dt==dv)|base.B2i32(uint32(h)<uint32(ay))
goto bF
bG:if j<l4{goto bI
}
dx=l4
bJ:m.T0[l5].(func(*base.Module,int32,int32))(m,l0,dx)
a=m.M
fu=m.ExcPending
if fu!=0{goto i
}
goto bH
bI:dx=j
goto bJ
V: *_i32(a,uint32(l0))=3
bk=dy
goto k
}
func Fn31154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,bX,b,h,c,aa,i,bY,bZ,b0,b1,b2,b3,ab,b4,ac int32
var b5,b6,b7,b8,ad,b9,ca,cb,ae,cc,cd,q,ce,r,af,cf int32
var s,cg,H,ag,ah,ai,ch,t,ci,I,aj,cj,ck,cl,cm,J int32
var K,cn,co,L,ak,al,j,u,cp,N,cq,cr,cs,ct,am,cu int32
var an,cv,cw,v,cx,ao,ap,cy,cz,w,cA,aq,ar,cB,cC,cD int32
var cE,as,cF,cG,at,cH,au,cI,cJ,cK,cL,cM,O,cN,av,aw int32
var cO,cP,cQ,cR,ax,cS,ay,cT,az,cU,aA,aB,aC,aD,aE,aF int32
var cV,aG,cW,aH,aI,cX,aJ,aK,cY,aL,cZ,aM,aN,aO,aP,aQ int32
var aR,c0,aS,c1,aT,aU,c2,aV,aW,c3,aX,c4,aY,aZ,a0,a1 int32
var a2,a3,c5,a4,c6,c7,c8,c9,a5,da,a6,db,a7,x,dc,dd int32
var de,df,dg,dh,a8,di,dj,a9,ba,bb,dk,dl,bc,bd,dm,dn int32
var be,bf,do,dp,P,bg,y,k,bh,dq,dr,ds,dt,du,dv,dw int32
var n,bi,z,dx,bj,bk,dy,Q,dz,R,d,dA,bl,dB,dC,dD int32
var dE,dF,dG,e,dH,dI,dJ,dK,dL,dM,dN,A,bm,bn,g,S int32
var bo,bp,bq,br,bs,B,dO,o,dP,C,dQ,T,bt,bu,U,D int32
var V,bv,bw,bx,by,dR,dS,bz,bA,dT,bB,bC,bD,bE,E,bF int32
var bG,dU,dV,dW,dX,dY,dZ,bH,bI,d0,bJ,d1,d2,bK,bL,W int32
var F,X,l,d3,d4,d5,d6,d7,d8,d9,ea,eb,f int32
var Y,bM,bN,bO,bP,ec,bQ,G,bR,bS,ed,Z,bT,bU,bV,bW int64
var ee int64
_=dQ
p=0
bX=m.G0
b=bX-144
m.G0=b
h= *_i32(a,uint32(l1)+100)
c= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l1)+132)=p
aa=l2>>31
i=(l2^aa-aa)&65535
bY=Fn30803(m,c,p)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY==0{goto m
}
n: *_i32(a,uint32(b)+140)=2
b:n= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+88)=n
if l2<0{goto o
}
p:if n&255==2{goto q
}
if n!=0{goto r
}
s:R=3
d= *_i32(a,uint32(l1)+132)
dA=int32(*_u16(a,uint32(d)+96))
if dA==0{F=R
goto g
}
*_i32(a,uint32(l1)+4)=i
bl= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=bl|18
dB=int32(*_u16(a,uint32(d)+100))
dC=int32(*_u16(a,uint32(d)+102))
if dB==dC{goto t
}
u:dD=int32(*_u8(a,uint32(d)+86))
if dD!=0{goto v
}
w:dF=int32(*_u16(a,uint32(d)+90))
if 800<=uint32(dF){goto x
}
y:e=Fn30775(m,h,16,b+88)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*_i32(a,uint32(l1)+32)=e
dI= *_i32(a,uint32(b)+88)
if dI!=0{goto e
}
*_i32(a,uint32(l1)+28)=1
dJ=int32(*_u16(a,uint32(d)+100))
*_u16(a,uint32(e)+2)=uint16(dJ)
dK=int32(*_u16(a,uint32(d)+84))
dL=int32(*_u16(a,uint32(d)+96))
dM=dK+dL
*_u16(a,uint32(e))=uint16(dM)
dN=int32(*_u16(a,uint32(d)+74))
A=dN<<6
*_i32(a,uint32(e)+4)=A
bm=int32(*_u16(a,uint32(d)+78))
bn=int32(*_u16(a,uint32(d)+76))
if bn!=0{goto z
}
g=72
A:Y=base.I64_extend_i32_s(int32(72))
if Y==0{goto B
}
bM=base.I64_extend_i32_s(g)
if g<0{goto C
}
bN=bM
D:bO=base.I64_extend_i32_s(A)
if A<0{goto E
}
bP=bO
F:ec=base.I64_div_u_s(bN*bP+int64(uint64(Y)>>1),Y)
S=base.I32_wrap_i64(ec)
G:bo=0
bp=A>>31|1
if g<bo{goto H
}
bq=bp
I:if bq<0{goto J
}
br=S
K:bs=(br+32)& -64
*_i32(a,uint32(e)+12)=bs
if bm!=0{goto L
}
B=72
M:dO=int32(*_u16(a,uint32(d)+96))
o=dO<<6
if bs<=o{goto N
}
*_i32(a,uint32(e)+12)=o
C=0
bQ=base.I64_extend_i32_s(g)
dQ=base.B2i32(g<C)
if g<C{goto O
}
G=bQ
P:if G==0{goto Q
}
bR=base.I64_extend_i32_s(o)
if o<0{goto R
}
bS=bR
S:ed=base.I64_div_u_s(base.I64_extend_i32_s(int32(72))*bS+int64(uint64(G)>>1),G)
T=base.I32_wrap_i64(ed)
T:bt=o>>31|1
if g<C{goto U
}
bu=bt
V:if bu<0{goto W
}
U=T
X: *_i32(a,uint32(e)+4)=U
D=U
Y:Z=base.I64_extend_i32_s(int32(72))
if Z==0{goto Z
}
bT=base.I64_extend_i32_s(B)
if B<0{goto aa
}
bU=bT
ab:bV=base.I64_extend_i32_s(D)
if D<0{goto ac
}
bW=bV
ad:ee=base.I64_div_u_s(bU*bW+int64(uint64(Z)>>1),Z)
V=base.I32_wrap_i64(ee)
ae:bv=0
bw=D>>31|1
if B<bv{goto af
}
bx=bw
ag:if bx<0{goto ah
}
by=V
ai: *_i32(a,uint32(e)+8)=(by+32)& -64
*_i32(a,uint32(b)+108)=l1
*_i64(a,uint32(b)+112)=0
dR=int32(*_u8(a,uint32(d)+92))
if dR==77{goto aj
}
ak:bz=0
bA=Fn30787(m,25736876,bz,b+108,bz)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
*_i32(a,uint32(b)+88)=bA
if bA!=0{goto e
}
bB=int32(*_u8(a,uint32(d)+105))
bC=int32(*_u8(a,uint32(d)+104))
if uint32(bB)<uint32(bC){F=R
goto g
}
*_i32(a,uint32(l1)+16)=(bB-bC)&255+2
bD= *_i32(a,uint32(d)+8)
bE= *_i32(a,uint32(d)+116)
if uint32(bD)<=uint32(bE){F=R
goto g
}
E=bD-bE
bF=E+1
bG=Fn30775(m,h,bF,b+88)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
*_i32(a,uint32(d)+168)=bG
dV= *_i32(a,uint32(b)+88)
if dV!=0{goto e
}
if E!=0{goto al
}
am:dY= *_i32(a,uint32(d)+168)
dZ=0
*_u8(a,uint32(dY+E))=uint8(dZ)
bH=1
bI= *_i32(a,uint32(d)+168)
d0=Fn37997(m,bI)
a=m.M
bJ=Fn30786(m,h,bH,bF,d0+bH,bI,b+88)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*_i32(a,uint32(d)+168)=bJ
d2= *_i32(a,uint32(b)+88)
if d2!=0{goto e
}
*_i32(a,uint32(l1)+24)=8682731
*_i32(a,uint32(l1)+20)=bJ
bK= *_i32(a,uint32(l1)+12)
bL=bK&1
if bK&2!=0{goto an
}
W=0
if bL==W{f=W
goto d
}
*_i32(a,uint32(l1)+24)=9114464
f=W
d:m.G0=b+144
return f
ao: *_i32(a,uint32(b)+140)=2
b2=int32(*_u16(a,uint32(b)+136))
if b2!=23117{goto f
}
b3=int32(*_u16(a,uint32(b)+138))
ab=Fn30803(m,c,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(b)+140)=ab
if ab!=0{goto b
}
ac=Fn30831(m,c,25736960,b+130)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(b)+140)=ac
if ac!=0{goto b
}
b6=int32(*_u16(a,uint32(b)+130))
*_i32(a,uint32(b)+140)=2
switch b6-17742{case 0:goto ap
default:P=p
case 2:goto aq
}
i:bg= *_i32(a,uint32(l1))
if bg==0{goto ar
}
if i<bg{goto as
}
*_i32(a,uint32(b)+140)=6
goto b
a:return 0
m:b0=Fn30831(m,c,25736928,b+136)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0==0{goto ao
}
goto n
at: *_i32(a,uint32(b)+140)=3
Fn30821(m,c)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto b
f:k= *_i32(a,uint32(l1)+132)
if k==0{goto b
}
bh= *_i32(a,uint32(l1)+100)
dq= *_i32(a,uint32(k)+160)
if dq!=0{goto au
}
av:dt= *_i32(a,uint32(k)+168)
Fn30730(m,bh,dt)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(k)+168)=0
Fn30730(m,bh,k)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(l1)+132)=0
goto b
as:if P!=0{goto b
}
goto f
c: *_i32(a,uint32(b)+140)=3
goto b
h: *_i32(a,uint32(b)+140)=y
goto b
aq:cG=int32(*_u16(a,uint32(b)+138))
at=Fn30803(m,c,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(b)+140)=at
if at!=0{goto b
}
au=Fn30831(m,c,25736992,b+108)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
*_i32(a,uint32(b)+140)=au
if au!=0{goto b
}
cJ= *_i32(a,uint32(b)+108)
if cJ!=17744{goto c
}
cK=int32(*_u16(a,uint32(b)+112))
if cK!=332{goto c
}
cL=int32(*_u16(a,uint32(b)+116))
if cL!=224{goto c
}
cM=int32(*_u16(a,uint32(b)+118))
if cM!=267{goto c
}
O=0
*_i32(a,uint32(l1))=O
cN=int32(*_u16(a,uint32(b)+114))
if cN==O{goto c
}
av=O
aw:aw=Fn30831(m,c,25737056,b+88)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(b)+140)=aw
if aw!=0{goto b
}
cP= *_i32(a,uint32(b)+120)
cQ= *_i32(a,uint32(b)+96)
if cP!=cQ{goto ax
}
cS= *_i32(a,uint32(b)+104)
ay=Fn30803(m,c,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(b)+140)=ay
if ay!=0{goto b
}
az=Fn30831(m,c,25737088,b+72)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(b)+140)=az
if az!=0{goto b
}
aA=int32(*_u16(a,uint32(b)+86))
aB=int32(*_u16(a,uint32(b)+84))
if uint32((aB^-1)&65535)<uint32(aA){goto c
}
if(aA|aB)&65535!=0{goto ay
}
az:P=1
goto i
ap:b7=int32(*_u16(a,uint32(b)+132))
b8=int32(*_u16(a,uint32(b)+138))
ad=Fn30803(m,c,b7+b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(b)+140)=ad
if ad!=0{goto b
}
ca=int32(*_u16(a,uint32(b)+134))
cb=int32(*_u16(a,uint32(b)+132))
ae=Fn30819(m,c,ca-cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(b)+140)=ae
if ae!=0{goto b
}
cd= *_i32(a,uint32(c)+36)
q= *_i32(a,uint32(c)+32)
if uint32(cd)<=uint32(q+1){goto aA
}
ce=int32(*_u16(a,uint32(q)))
r=ce
af=q+2
aB: *_i32(a,uint32(c)+32)=af
if 16<uint32(r){goto at
}
cf= *_i32(a,uint32(c)+36)
s= *_i32(a,uint32(c)+32)
if uint32(cf)<=uint32(s+1){goto aC
}
cg=int32(*_u16(a,uint32(s)))
H=cg
ag=s+2
aD: *_i32(a,uint32(c)+32)=ag
if H==0{goto aE
}
ai=H
aF:ch= *_i32(a,uint32(c)+36)
t= *_i32(a,uint32(c)+32)
if uint32(ch)<=uint32(t+1){goto aG
}
ci=int32(*_u16(a,uint32(t)))
I=ci
aj=t+2
aH: *_i32(a,uint32(c)+32)=aj
if ai&65535==32776{goto aI
}
cm= *_i32(a,uint32(c)+32)
J=cm+I*12
K=J+4
*_i32(a,uint32(c)+32)=K
cn= *_i32(a,uint32(c)+36)
if uint32(cn)<=uint32(J+5){goto aJ
}
co=int32(*_u16(a,uint32(K)))
L=co
ak=J+6
aK: *_i32(a,uint32(c)+32)=ak
if L!=0{ai=L
goto aF
}
al=0
j=al
u=al
j:Fn30821(m,c)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
N=3
if j==0{y=N
goto h
}
if u==0{y=N
goto h
}
cq= *_i32(a,uint32(c)+4)
if uint32(cq)<uint32(j*118){y=N
goto h
}
*_i32(a,uint32(l1))=j
if l2<0{goto b
}
if uint32(j)<=uint32(i){y=6
goto h
}
cr=Fn30728(m,h,172,b+140)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(l1)+132)=cr
ct= *_i32(a,uint32(b)+140)
if ct!=0{goto b
}
am=Fn30803(m,c,u+i*12)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(b)+140)=am
if am!=0{goto f
}
an=Fn30819(m,c,12)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(b)+140)=an
if an!=0{goto f
}
cw= *_i32(a,uint32(c)+36)
v= *_i32(a,uint32(c)+32)
if uint32(cw)<=uint32(v+1){goto aL
}
cx=int32(*_u16(a,uint32(v)))
ao=cx
ap=v+2
aM: *_i32(a,uint32(c)+32)=ap
cy= *_i32(a,uint32(l1)+132)
*_i32(a,uint32(cy))=ao<<(uint(r)%32)
cz= *_i32(a,uint32(c)+36)
w= *_i32(a,uint32(c)+32)
if uint32(cz)<=uint32(w+1){goto aN
}
cA=int32(*_u16(a,uint32(w)))
aq=cA
ar=w+2
aO: *_i32(a,uint32(c)+32)=ar
cB= *_i32(a,uint32(l1)+132)
*_i32(a,uint32(cB)+164)=aq<<(uint(r)%32)
cC= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=cC+8
Fn30821(m,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *_i32(a,uint32(l1)+132)
as=Fn31155(m,cE,c)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(b)+140)=as
P=base.B2i32(as==0)
goto i
aA:r=0
af=q
goto aB
aC:H=0
ag=s
goto aD
aE:ah=0
j=ah
u=ah
goto j
aG:I=0
aj=t
goto aH
aI:cj= *_i32(a,uint32(c)+32)
ck= *_i32(a,uint32(c)+8)
cl= *_i32(a,uint32(c)+36)
j=I
u=cj+(ck-cl)+4
goto j
aJ:L=0
ak=K
goto aK
aL:ao=0
ap=v
goto aM
aN:aq=0
ar=w
goto aO
ax:cR=int32(*_u16(a,uint32(b)+114))
ax=av+1
if uint32(cR)<=uint32(ax&65535){goto c
}
av=ax
goto aw
ay:aC= *_i32(a,uint32(b)+104)
aD=0
aE=p
aP:aF=Fn30803(m,c,aC+16+aD<<3)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(b)+140)=aF
if aF!=0{goto b
}
aG=Fn30831(m,c,25737120,b+32)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(b)+140)=aG
if aG!=0{goto b
}
aH= *_i32(a,uint32(b)+36)
if 0<=aH{goto c
}
aI=aH&2147483647
*_i32(a,uint32(b)+36)=aI
cX= *_i32(a,uint32(b)+104)
aJ=cX+aI
aK=Fn30803(m,c,aJ)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(b)+140)=aK
if aK!=0{goto b
}
aL=Fn30831(m,c,25737088,b+56)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(b)+140)=aL
if aL!=0{goto b
}
aM=int32(*_u16(a,uint32(b)+70))
aN=int32(*_u16(a,uint32(b)+68))
if uint32((aN^-1)&65535)<uint32(aM){goto c
}
if(aM|aN)&65535!=0{goto aQ
}
aR:be=aE+1
bf=be&65535
do=int32(*_u16(a,uint32(b)+86))
dp=int32(*_u16(a,uint32(b)+84))
if uint32(bf)<uint32(do+dp){aD=bf
aE=be
goto aP
}
goto az
aQ:aO=0
aP=aO
aQ=aO
aS:aR=Fn30803(m,c,aJ+16+aP<<3)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(b)+140)=aR
if aR!=0{goto b
}
aS=Fn30831(m,c,25737120,b+24)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(b)+140)=aS
if aS!=0{goto b
}
aT= *_i32(a,uint32(b)+28)
if 0<=aT{goto c
}
aU=aT&2147483647
*_i32(a,uint32(b)+28)=aU
c2= *_i32(a,uint32(b)+104)
aV=c2+aU
aW=Fn30803(m,c,aV)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(b)+140)=aW
if aW!=0{goto b
}
aX=Fn30831(m,c,25737088,b+40)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(b)+140)=aX
if aX!=0{goto b
}
aY=int32(*_u16(a,uint32(b)+54))
aZ=int32(*_u16(a,uint32(b)+52))
if uint32((aZ^-1)&65535)<uint32(aY){goto c
}
if(aY|aZ)&65535!=0{goto aT
}
aU:bc=aQ+1
bd=bc&65535
dm=int32(*_u16(a,uint32(b)+70))
dn=int32(*_u16(a,uint32(b)+68))
if uint32(bd)<uint32(dm+dn){aP=bd
aQ=bc
goto aS
}
goto aR
aT:a0=0
a1=a0
a2=a0
aV:a3=Fn30803(m,c,aV+16+a1<<3)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(b)+140)=a3
if a3!=0{goto b
}
a4=Fn30831(m,c,25737120,b+16)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*_i32(a,uint32(b)+140)=a4
if a4!=0{goto b
}
c7= *_i32(a,uint32(b)+28)
if c7<0{goto c
}
c8= *_i32(a,uint32(b)+32)
if c8==8{goto aW
}
aX:ba=a2+1
bb=ba&65535
dk=int32(*_u16(a,uint32(b)+54))
dl=int32(*_u16(a,uint32(b)+52))
if uint32(bb)<uint32(dk+dl){a1=bb
a2=ba
goto aV
}
goto aU
aW:c9= *_i32(a,uint32(b)+20)
a5=Fn30803(m,c,c9+aC)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i32(a,uint32(b)+140)=a5
if a5!=0{goto b
}
a6=Fn30831(m,c,25737136,b)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(b)+140)=a6
if a6!=0{goto b
}
a7= *_i32(a,uint32(l1))
if a7==i{goto aY
}
a9=a7
aZ: *_i32(a,uint32(l1))=a9+1
goto aX
aY:x=Fn30728(m,h,172,b+140)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(l1)+132)=x
dd= *_i32(a,uint32(b)+140)
if dd!=0{goto b
}
de= *_i32(a,uint32(b)+4)
*_i32(a,uint32(x)+164)=de
df= *_i32(a,uint32(b))
dg= *_i32(a,uint32(b)+104)
dh= *_i32(a,uint32(b)+96)
*_i32(a,uint32(x))=df+dg-dh
a8=Fn31155(m,x,c)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
*_i32(a,uint32(b)+140)=a8
if a8!=0{goto f
}
dj= *_i32(a,uint32(l1))
a9=dj
goto aZ
ar: *_i32(a,uint32(b)+140)=3
goto b
au:dr= *_i32(a,uint32(l1)+104)
Fn30820(m,dr,k+160)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto av
o:bi=0
if n==bi{f=bi
goto d
}
goto p
e:X= *_i32(a,uint32(l1)+100)
l= *_i32(a,uint32(l1)+132)
if l!=0{goto a0
}
a1:d9= *_i32(a,uint32(l1)+32)
Fn30730(m,X,d9)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
*_i64(a,uint32(l1)+28)=0
eb= *_i32(a,uint32(b)+88)
f=eb
goto d
g: *_i32(a,uint32(b)+88)=F
goto e
r:if l1==0{f=n
goto d
}
goto e
q:z=Fn30728(m,h,172,b+88)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(l1)+132)=z
bj= *_i32(a,uint32(b)+88)
if bj!=0{f=bj
goto d
}
bk=0
*_i32(a,uint32(z))=bk
*_i32(a,uint32(l1))=1
dy= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z)+164)=dy
Q=Fn31155(m,z,l0)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
*_i32(a,uint32(b)+88)=Q
if l2<0{goto k
}
if Q!=0{goto k
}
if i==0{goto s
}
F=6
goto g
k:if Q!=0{goto e
}
f=bk
goto d
t: *_i32(a,uint32(l1)+8)=bl|22
goto u
v:dE= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dE|1
goto w
x:dG= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dG|2
goto y
z:g=bn
goto A
B:S=2147483647
goto G
C:bN=0-bM
goto D
E:bP=0-bO
goto F
H:bq=bo-bp
goto I
J:br=0-S
goto K
L:B=bm
goto M
N:dP= *_i32(a,uint32(e)+4)
D=dP
goto Y
O:G=0-bQ
goto P
Q:T=2147483647
goto T
R:bS=0-bR
goto S
U:bu=0-bt
goto V
W:U=C-T
goto X
Z:V=2147483647
goto ae
aa:bU=0-bT
goto ab
ac:bW=0-bV
goto ad
af:bx=bv-bw
goto ag
ah:by=0-V
goto ai
aj:dS=1
*_u16(a,uint32(b)+116)=uint16(dS)
*_i32(a,uint32(b)+112)=1634889070
goto ak
al:dW= *_i32(a,uint32(d)+160)
dX= *_i32(a,uint32(d)+116)
base.MemoryCopy(m,bG,dW+dX,E)
goto am
an:if bL==0{*_i32(a,uint32(l1)+24)=9010400
f=0
goto d
}
*_i32(a,uint32(l1)+24)=9114459
f=0
goto d
a0:d3= *_i32(a,uint32(l)+160)
if d3!=0{goto a2
}
l:d6= *_i32(a,uint32(l)+168)
Fn30730(m,X,d6)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
*_i32(a,uint32(l)+168)=0
Fn30730(m,X,l)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
*_i32(a,uint32(l1)+132)=0
goto a1
a2:d4= *_i32(a,uint32(l1)+104)
Fn30820(m,d4,l+160)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
goto l
goto l
}
func Fn33885(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,c6,d,c7,al,c8,c9,da,aX,db,dc,aY,dd,am,de,aZ int32
var a0,a1,df,e,dg,dh,di,dj,dk,dl,dm,dn,do,b,dp,dq int32
var a2,j,W,an,t,a3,a4,a5,ao,a6,dr,ds,a7,dt,a8,du int32
var a9,ba,ap,aq,ar,bb,bc,f,X,g,Y,bd,be,dv,as,dw int32
var bf,dx,dy,bg,bh,dz,bi,at,dA,D,bj,bk,bl,bm,bn,bo int32
var au,av,bp,bq,br,bs,r,k,bt,bu,bv,Z,bw,bx,l,by int32
var bz,aw,dB,dC,dD,bA,bB,dE,bC,bD,aa,E,n,s,dF,dG int32
var bE,F,ab,ax,bF,bG,ay,dH,bH,dI,dJ,bI,bJ,dK,bK,bL int32
var o,bM,u,G,dL,ac,bN,dM,bO,bP,az,dN,bQ,dO,dP,bR int32
var bS,dQ,dR,bT,w,aA,dS,p,h,c,dT,bU,bV,bW,H,aB int32
var dU,dV,dW,dX,dY,ad,dZ,bX,d0,bY,aC,bZ,b0,b1,b2,d1 int32
var d2,b3,d3,d4,d5,aD,d6,d7,aE,d8,d9,x,I,ea,eb,ec int32
var ed,ee,b4,b5,b6,J,b7,b8,K,ef,eg,eh,ei,b9,ej,ek int32
var ca,cb,L,cc,ae,cd,el,em,en,eo,q,y,aF,ep,ce,cf int32
var cg,N,aG,eq,er,es,et,eu,af,ev,ch,ew,ci,aH,cj,ck int32
var cl,cm,ex,ey,cn,ez,eA,eB,aI,eC,eD,co,aJ,cp,cq,cr int32
var O,aK,eE,eF,eG,eH,eI,ag,eJ,cs,eK,ct,aL,cu,cv,cw int32
var cx,eL,eM,cy,eN,eO,cz,aM,eP,eQ,eR,aN,z,cA,cB,eS int32
var cC,aO,i,aP,cD,cE,cF,P,aQ,eT,eU,eV,eW,eX,ah,eY int32
var cG,eZ,cH,aR,cI,cJ,cK,cL,e0,e1,cM,e2,e3,e4,aS,e5 int32
var e6,aT,e7,cN,e8,e9,cO,cP,cQ,cR,A,B,Q,R,S,cS int32
var fa,cT,cU,cV,T,cW,cX,ai,cY,fb,aj,cZ,c0,fc,aU,fd int32
var fe,ff,c1,fg,fh,c2 int32
var fi,ak,fj,c3,U,c4,V,fk,aV,fl,c5,v,aW,fm,fn,fo int64
C=0
c6=m.G0
d=c6-16
m.G0=d
c7= *_i32(a,uint32(l1))
if C<c7{goto K
}
dd= *_i32(a,uint32(l0)+3120)
am=Fn33060(m,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
aZ= -1
*_i32(a,uint32(d)+8)=aZ
*_i32(a,uint32(d)+4)=aZ
a0=d+8
a1=d+4
df=m.G0
e=df-1568
m.G0=e
dg= *_i32(a,uint32(l1))
if 0<dg{aj=C
goto k
}
if am<0{goto l
}
dh= *_i32(a,uint32(l0)+16)
if dh==0{goto l
}
di= *_i32(a,uint32(l0))
dj= *_i32(a,uint32(di)+4)
if dj<am{goto l
}
dk= *_i32(a,uint32(l0)+20)
if dk!=0{goto L
}
l: *_i32(a,uint32(l1))=1
aj=C
k:m.G0=e+1568
if aj!=0{goto M
}
aU= *_i32(a,uint32(l0))
*_i64(a,uint32(aU)+20)=4294967295
*_i32(a,uint32(d)+12)=0
fd= *_i32(a,uint32(l0)+3120)
fe=int32(*_u8(a,uint32(aU)+28))
if fe!=0{goto N
}
c1=0
O:Fn33879(m,fd,c1,d+12)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
fh= *_i32(a,uint32(l1))
if 0<fh{goto f
}
c2= *_i32(a,uint32(d)+12)
if c2<=0{goto f
}
*_i32(a,uint32(l1))=c2
f:m.G0=d+16
return
K:al= *_i32(a,uint32(l0))
*_i64(a,uint32(al)+20)=4294967295
*_i32(a,uint32(d)+12)=0
c8= *_i32(a,uint32(l0)+3120)
c9=int32(*_u8(a,uint32(al)+28))
if c9!=0{goto P
}
aX=0
Q:Fn33879(m,c8,aX,d+12)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *_i32(a,uint32(l1))
if 0<dc{goto f
}
aY= *_i32(a,uint32(d)+12)
if aY<=0{goto f
}
*_i32(a,uint32(l1))=aY
goto f
P:da= *_i32(a,uint32(al)+4)
aX=da
goto Q
a:return
L:dl= *_i32(a,uint32(l0)+1052)
if dl==0{goto R
}
S:dn= *_i32(a,uint32(l0)+3120)
Fn33879(m,dn,am,l1)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
b=Fn33888(m,e,l0,l1)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(l1))
if 0<dq{ai=C
goto m
}
a2= -1
j=C
W=a2
an=1
t=a2
T:a3= *_i32(a,uint32(b)+1540)
a4=base.I32_rem_s(j,a3)
a5= *_i32(a,uint32(b)+1548)
ao= *_i32(a,uint32(b)+1544)
if base.B2i32(j<a5)&base.B2i32(ao<=j)==0{goto U
}
ap= *_i32(a,uint32(b)+1536)
if ap==0{goto w
}
aq=ap
ar=ap+a4<<4
V:bb= *_i32(a,uint32(l0)+1048)
if 0<bb{goto W
}
bv=bb
Z=aq
bw=0
V=0
X:bx=bv+bw
l=bx+j
by= *_i32(a,uint32(b)+1540)
bz=base.I32_rem_s(l-1,by)
aw= *_i32(a,uint32(b)+1544)
if l<=aw{goto x
}
dB= *_i32(a,uint32(b)+1548)
if dB<l{goto x
}
aa=Z
E=Z+bz<<4
Y:n= *_i32(a,uint32(E)+8)
s= *_i32(a,uint32(ar)+8)
dF= *_i32(a,uint32(l0))
dG=int32(*_u16(a,uint32(dF)+10))
if dG!=0{goto Z
}
bO= *_i32(a,uint32(b)+1540)
bP=base.I32_rem_s(l,bO)
az= *_i32(a,uint32(b)+1544)
if l<az{goto y
}
dN= *_i32(a,uint32(b)+1548)
if dN<=l{goto y
}
w=aa+bP<<4
aa:aA= *_i32(a,uint32(w)+8)
dS= *_i32(a,uint32(w)+12)
if aA!=dS{p=w
h=1
c=aA
goto b
}
fn= *_i64(a,uint32(w))
p=w
h=base.B2i32(fn==9223372036854775807)
c=aA
b:dT= *_i32(a,uint32(l1))
if 0<dT{Q=h
R=s
S=t
goto h
}
bU= *_i32(a,uint32(l0))
bV= *_i32(a,uint32(bU)+16)
if bV!=0{aD=bV
goto z
}
bW= *_i32(a,uint32(bU)+12)
if bW!=0{aD=bW
goto z
}
H= *_i32(a,uint32(l0)+3112)
aB=0
dU= *_i32(a,uint32(l1))
if dU<=aB{goto ab
}
b0=0
ac:b1=b0
ad:b2= *_i32(a,uint32(l0))
d1= *_i32(a,uint32(b2))
d2= *_i32(a,uint32(b2)+4)
b3=Fn34893(m,b1,d1,d2,l1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(l0))
*_i32(a,uint32(d4)+12)=b3
d5= *_i32(a,uint32(l1))
if 0<d5{Q=h
R=s
S=t
goto h
}
aD=b3
z:d6=Fn34901(m,aD,s)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6&255!=0{goto ae
}
aE=0
af:d8= *_i32(a,uint32(l1))
if 0<d8{Q=aE
R=s
S=t
goto h
}
d9= *_i32(a,uint32(ar)+12)
x=1
I= *_i32(a,uint32(l0))
ea= *_i32(a,uint32(I))
if ea==0{q=x
goto c
}
eb= *_i32(a,uint32(I)+4)
if eb<=c{q=x
goto c
}
ec= *_i32(a,uint32(I)+16)
if ec!=0{q=x
goto c
}
fo= *_i64(a,uint32(p))
if uint64(fo)<281474976710656{q=x
goto c
}
ed= *_i32(a,uint32(E)+12)
if c<ed{q=x
goto c
}
ee= *_i32(a,uint32(p)+12)
if ee<=c{q=x
goto c
}
b4= *_i32(a,uint32(l0)+3116)
b5= *_i32(a,uint32(I)+4)
if b5<=c{K= -1
goto j
}
b6= *_i32(a,uint32(I))
J=int32(*_u16(a,uint32(b6+c<<1)))
if J&64512!=55296{K=J
goto j
}
b7=c+1
if b7==b5{K=J
goto j
}
b8=int32(*_u16(a,uint32(b6+b7<<1)))
if b8&64512!=56320{K=J
goto j
}
K=J<<10+b8-56613888
j:ef= *_i32(a,uint32(b4))
eg= *_i32(a,uint32(ef)+60)
eh=m.T0[eg].(func(*base.Module,int32,int32)int32)(m,b4,K)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if eh!=0{q=0
goto c
}
b9= *_i32(a,uint32(l0)+3116)
ej= *_i32(a,uint32(l0))
if c<=0{goto ag
}
ek= *_i32(a,uint32(ej))
ca=1
cb=ek+c<<(uint(ca)%32)
L=int32(*_u16(a,uint32(cb-2)))
if c==ca{ae=L
goto n
}
if L&64512!=56320{ae=L
goto n
}
cc=int32(*_u16(a,uint32(cb-4)))
if cc&64512!=55296{ae=L
goto n
}
ae=L+cc<<10-56613888
n:cd=ae
ah:el= *_i32(a,uint32(b9))
em= *_i32(a,uint32(el)+64)
en=m.T0[em].(func(*base.Module,int32,int32)int32)(m,b9,cd)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
q=base.B2i32(en==0)
c:if s==d9{goto ai
}
y=aE
aj:aF= *_i32(a,uint32(l1))
if c<=n{goto ak
}
ep= *_i32(a,uint32(E)+12)
if ep==n{goto al
}
aJ=aF
am:if 0<aJ{aN=aJ
z=n
goto A
}
cp= *_i32(a,uint32(l0))
cq= *_i32(a,uint32(cp)+16)
if cq!=0{aM=cq
goto B
}
cr= *_i32(a,uint32(cp)+12)
if cr!=0{aM=cr
goto B
}
O= *_i32(a,uint32(l0)+3112)
aK=0
eE= *_i32(a,uint32(l1))
if eE<=aK{goto an
}
cv=0
ao:cw=cv
ap:cx= *_i32(a,uint32(l0))
eL= *_i32(a,uint32(cx))
eM= *_i32(a,uint32(cx)+4)
cy=Fn34893(m,cw,eL,eM,l1)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO= *_i32(a,uint32(l0))
*_i32(a,uint32(eO)+12)=cy
cz= *_i32(a,uint32(l1))
if 0<cz{aN=cz
z=n
goto A
}
aM=cy
B:eP=Fn34900(m,aM,n)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR= *_i32(a,uint32(l1))
aN=eR
z=eP
A:if z<c{goto aq
}
cA=c
ar:if q&1!=0{goto as
}
cB=cA
at:eS= *_i32(a,uint32(E)+12)
if eS<=z{goto au
}
cC=c
av:aO=aN
i=cC
C:if 0<aO{A=y
B=i
goto g
}
if q!=0{goto aw
}
cN=y
ax:e8=Fn33891(m,l0,s,i)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if cN!=0{goto ay
}
cO=0
az:if cO!=0{goto aA
}
cP=s
cQ=i
aB:cR=1
j=j+cR
W=cP
an=an+cR
t=cQ
goto T
R:Fn33887(m,l0,l1)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto S
m:cY= *_i32(a,uint32(b)+1536)
if cY==b{aj=ai
goto k
}
Fn34280(m,cY)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
aj=ai
goto k
D:if a0!=0{goto aC
}
aD:if a1==0{ai=T
goto m
}
if T!=0{goto aE
}
cX= -1
aF: *_i32(a,uint32(a1))=cX
ai=T
goto m
h:cS=0
fa= *_i32(a,uint32(l1))
if fa<=cS{goto aG
}
cT=cS
aH:cU=R
cV=S
T=cT
goto D
g:Q=A
R=s
S=B
goto h
aA:A=1
B=i
goto g
W:bc=0
f=bc
X=aq
g=bc
aI:Y=g+j+f
bd= *_i32(a,uint32(b)+1540)
be=base.I32_rem_s(Y,bd)
dv= *_i32(a,uint32(l0)+1052)
ak= *_i64(a,uint32(dv+f<<3))
as= *_i32(a,uint32(b)+1544)
if Y<as{goto E
}
dw= *_i32(a,uint32(b)+1548)
if dw<=Y{goto E
}
fj= *_i64(a,uint32(X+be<<4))
at=X
U=fj
aJ:if U==ak{r=f
k=g
goto d
}
dA= *_i32(a,uint32(l0))
D=int32(*_u16(a,uint32(dA)+10))
if D==0{goto i
}
c4=32
bj=base.I32_wrap_i64(int64(uint64(U)>>(uint(c4)%64)))
bk= -65536
bl=bj&bk
bm=base.I32_wrap_i64(int64(uint64(ak)>>(uint(c4)%64)))
bn=bm&bk
if bl!=bn{goto aK
}
bo=65535
au=bj&bo
av=bm&bo
if au!=av{goto aL
}
bp= -65536
bq=base.I32_wrap_i64(U)&bp
br=base.I32_wrap_i64(ak)&bp
if bq==br{r=f
k=g
goto d
}
if br==327680{r=f
k=g
goto d
}
if base.B2i32(D==4)&base.B2i32(bq==327680)==0{goto i
}
r=f
k=g
d:bt=r+1
bu= *_i32(a,uint32(l0)+1048)
if bt<bu{f=bt
X=at
g=k
goto aI
}
bv=bu
Z=at
bw=k
V=ak
goto X
w: *_i32(a,uint32(l1))=5
cU=W
cV=t
T=0
goto D
U:if a5!=j{goto w
}
a6=j+1
*_i32(a,uint32(b)+1548)=a6
if a3<=a6-ao{goto aM
}
aN: *_i32(a,uint32(e)+1564)=0
dr= *_i32(a,uint32(b)+1556)
ds= *_i32(a,uint32(dr)+3124)
a7=a4<<4
dt= *_i32(a,uint32(b)+1536)
a8=a7+dt
fi=Fn33876(m,ds,a8+8,a8+12,e+1564)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
a9= *_i32(a,uint32(b)+1536)
ba=a9+a7
*_i64(a,uint32(ba))=fi
aq=a9
ar=ba
goto V
aM: *_i32(a,uint32(b)+1544)=ao+1
goto aN
E:bf=Y+1
*_i32(a,uint32(b)+1548)=bf
if bd<=bf-as{goto aO
}
aP: *_i32(a,uint32(e)+1564)=0
dx= *_i32(a,uint32(b)+1556)
dy= *_i32(a,uint32(dx)+3124)
bg=be<<4
bh=X+bg
c3=Fn33876(m,dy,bh+8,bh+12,e+1564)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
bi= *_i32(a,uint32(b)+1536)
*_i64(a,uint32(bi+bg))=c3
at=bi
U=c3
goto aJ
aO: *_i32(a,uint32(b)+1544)=as+1
goto aP
F:r=f
k=g-1
goto d
i:if U!=9223372036854775807{cP=W
cQ=t
goto aB
}
Q=0
R=W
S=t
goto h
G:bs=1
r=f-bs
k=g+bs
goto d
aK:if bl==0{goto G
}
if bn!=0{goto i
}
if D!=4{goto i
}
goto F
aL:if au==0{goto G
}
if base.B2i32(av==0)&base.B2i32(D==4)!=0{goto F
}
if av==5{r=f
k=g
goto d
}
if base.B2i32(D==4)&base.B2i32(au==5)!=0{r=f
k=g
goto d
}
goto i
x: *_i32(a,uint32(b)+1548)=l
if by<=l-aw{goto aQ
}
aR: *_i32(a,uint32(e)+1564)=0
dC= *_i32(a,uint32(b)+1556)
dD= *_i32(a,uint32(dC)+3124)
bA=bz<<4
bB=Z+bA
fk=Fn33876(m,dD,bB+8,bB+12,e+1564)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
bC= *_i32(a,uint32(b)+1536)
bD=bC+bA
*_i64(a,uint32(bD))=fk
aa=bC
E=bD
goto Y
aQ: *_i32(a,uint32(b)+1544)=aw+1
goto aR
Z:aV=int64(uint64(V)>>32)
bE=base.I32_wrap_i64(V)& -65536
F=bx+an
ab=aa
aS:ax=F-1
bF= *_i32(a,uint32(b)+1540)
bG=base.I32_rem_s(ax,bF)
ay= *_i32(a,uint32(b)+1544)
if ax<ay{goto H
}
dH= *_i32(a,uint32(b)+1548)
if dH<=ax{goto H
}
bH=ab+bG<<4
fl= *_i64(a,uint32(bH))
o=bH
bM=ab
v=fl
aT:u= *_i32(a,uint32(o)+8)
G=base.B2i32(v==9223372036854775807)
if v==9223372036854775807{p=o
h=G
c=u
goto b
}
if uint64(v)<=281474976710655{goto aU
}
dM= *_i32(a,uint32(o)+12)
p=o
h=base.B2i32(u!=dM)
c=u
goto b
H: *_i32(a,uint32(b)+1548)=F
if bF<=F-ay{goto aV
}
aW: *_i32(a,uint32(e)+1564)=0
dI= *_i32(a,uint32(b)+1556)
dJ= *_i32(a,uint32(dI)+3124)
bI=bG<<4
bJ=ab+bI
c5=Fn33876(m,dJ,bJ+8,bJ+12,e+1564)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
bK= *_i32(a,uint32(b)+1536)
bL=bK+bI
*_i64(a,uint32(bL))=c5
o=bL
bM=bK
v=c5
goto aT
aV: *_i32(a,uint32(b)+1544)=ay+1
goto aW
aU:if v==V{goto e
}
dL= *_i32(a,uint32(l0))
ac=int32(*_u16(a,uint32(dL)+10))
if ac==0{p=o
h=G
c=u
goto b
}
if 281474976710655<uint64(V){goto e
}
aW=int64(uint64(v)>>32)
if aV!=aW{goto aX
}
bN=base.I32_wrap_i64(v)& -65536
if bN==bE{goto e
}
if bE==327680{goto e
}
if base.B2i32(bN==327680)&base.B2i32(ac==4)==0{p=o
h=G
c=u
goto b
}
e:F=F+1
ab=bM
goto aS
aX:if aW==0{goto e
}
if base.B2i32(aV==0)&base.B2i32(ac==4)!=0{p=o
h=G
c=u
goto b
}
if aV==5{goto e
}
if base.B2i32(ac==4)&base.B2i32(aW==5)!=0{goto e
}
p=o
h=G
c=u
goto b
y:bQ=l+1
*_i32(a,uint32(b)+1548)=bQ
if bO<=bQ-az{goto aY
}
aZ: *_i32(a,uint32(e)+1564)=0
dO= *_i32(a,uint32(b)+1556)
dP= *_i32(a,uint32(dO)+3124)
bR=bP<<4
bS=aa+bR
fm=Fn33876(m,dP,bS+8,bS+12,e+1564)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
dR= *_i32(a,uint32(b)+1536)
bT=dR+bR
*_i64(a,uint32(bT))=fm
w=bT
goto aa
aY: *_i32(a,uint32(b)+1544)=az+1
goto aZ
ab:dV= *_i32(a,uint32(H))
if dV!=25880872{goto a0
}
dW= *_i32(a,uint32(l1))
if 0<dW{aC=aB
goto o
}
switch int32(1){case 0:goto a1
case 1:goto a2
default:}
*_i32(a,uint32(l1))=1
bZ=0
a3:b0=bZ
goto ac
a0: *_i32(a,uint32(l1))=16
b1=0
goto ad
o:bZ=aC
goto a3
p:dZ=int32(*_u8(a,uint32(ad)+4))
if dZ==0{aC=aB
goto o
}
bX=Fn34391(m,ad)
a=m.M
d0=int32(*_u8(a,uint32(bX)))
if d0!=0{goto a4
}
bY=8476035
a5:aC=bY
goto o
a6:dY= *_i32(a,uint32(H)+12)
ad=dY+88
goto p
a2:ad=H+20
goto p
a1:dX=int32(*_u8(a,uint32(H)+60))
if dX==0{goto a6
}
ad=H+20
goto p
a4:bY=bX
goto a5
ae:aE=h
goto af
ag:cd= -1
goto ah
ai:y=0
goto aj
ak:aO=aF
i=c
goto C
al:if 0<aF{A=y
B=n
goto g
}
ce= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(ce)+16)
if cf!=0{aI=cf
goto I
}
cg= *_i32(a,uint32(ce)+12)
if cg!=0{aI=cg
goto I
}
N= *_i32(a,uint32(l0)+3112)
aG=0
eq= *_i32(a,uint32(l1))
if eq<=aG{goto a7
}
ck=0
a8:cl=ck
a9:cm= *_i32(a,uint32(l0))
ex= *_i32(a,uint32(cm))
ey= *_i32(a,uint32(cm)+4)
cn=Fn34893(m,cl,ex,ey,l1)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA= *_i32(a,uint32(l0))
*_i32(a,uint32(eA)+12)=cn
eB= *_i32(a,uint32(l1))
if 0<eB{A=y
B=n
goto g
}
aI=cn
I:eC=Fn34901(m,aI,n)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
co= *_i32(a,uint32(l1))
if eC!=0{aO=co
i=n
goto C
}
aJ=co
goto am
a7:er= *_i32(a,uint32(N))
if er!=25880872{goto ba
}
es= *_i32(a,uint32(l1))
if 0<es{aH=aG
goto q
}
switch int32(1){case 0:goto bb
case 1:goto bc
default:}
*_i32(a,uint32(l1))=1
cj=0
bd:ck=cj
goto a8
ba: *_i32(a,uint32(l1))=16
cl=0
goto a9
q:cj=aH
goto bd
r:ev=int32(*_u8(a,uint32(af)+4))
if ev==0{aH=aG
goto q
}
ch=Fn34391(m,af)
a=m.M
ew=int32(*_u8(a,uint32(ch)))
if ew!=0{goto be
}
ci=8476035
bf:aH=ci
goto q
bg:eu= *_i32(a,uint32(N)+12)
af=eu+88
goto r
bc:af=N+20
goto r
bb:et=int32(*_u8(a,uint32(N)+60))
if et==0{goto bg
}
af=N+20
goto r
be:ci=ch
goto bf
an:eF= *_i32(a,uint32(O))
if eF!=25880872{goto bh
}
eG= *_i32(a,uint32(l1))
if 0<eG{aL=aK
goto s
}
switch int32(1){case 0:goto bi
case 1:goto bj
default:}
*_i32(a,uint32(l1))=1
cu=0
bk:cv=cu
goto ao
bh: *_i32(a,uint32(l1))=16
cw=0
goto ap
s:cu=aL
goto bk
t:eJ=int32(*_u8(a,uint32(ag)+4))
if eJ==0{aL=aK
goto s
}
cs=Fn34391(m,ag)
a=m.M
eK=int32(*_u8(a,uint32(cs)))
if eK!=0{goto bl
}
ct=8476035
bm:aL=ct
goto s
bn:eI= *_i32(a,uint32(O)+12)
ag=eI+88
goto t
bj:ag=O+20
goto t
bi:eH=int32(*_u8(a,uint32(O)+60))
if eH==0{goto bn
}
ag=O+20
goto t
bl:ct=cs
goto bm
aq:cA=z
goto ar
as:cB=z
goto at
au:cC=cB
goto av
aw:if i<=c{goto bo
}
aP=0
bp:cD= *_i32(a,uint32(l0))
cE= *_i32(a,uint32(cD)+16)
if cE!=0{aS=cE
goto J
}
cF= *_i32(a,uint32(cD)+12)
if cF!=0{aS=cF
goto J
}
P= *_i32(a,uint32(l0)+3112)
aQ=0
eT= *_i32(a,uint32(l1))
if eT<=aQ{goto bq
}
cJ=0
br:cK=cJ
bs:cL= *_i32(a,uint32(l0))
e0= *_i32(a,uint32(cL))
e1= *_i32(a,uint32(cL)+4)
cM=Fn34893(m,cK,e0,e1,l1)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3= *_i32(a,uint32(l0))
*_i32(a,uint32(e3)+12)=cM
e4= *_i32(a,uint32(l1))
if 0<e4{A=aP
B=i
goto g
}
aS=cM
J:e5=Fn34901(m,aS,i)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e5&255!=0{goto bt
}
aT=0
bu:e7= *_i32(a,uint32(l1))
if 0<e7{A=aT
B=i
goto g
}
cN=aT
goto ax
bo:aP=y
goto bp
bq:eU= *_i32(a,uint32(P))
if eU!=25880872{goto bv
}
eV= *_i32(a,uint32(l1))
if 0<eV{aR=aQ
goto u
}
switch int32(1){case 0:goto bw
case 1:goto bx
default:}
*_i32(a,uint32(l1))=1
cI=0
by:cJ=cI
goto br
bv: *_i32(a,uint32(l1))=16
cK=0
goto bs
u:cI=aR
goto by
v:eY=int32(*_u8(a,uint32(ah)+4))
if eY==0{aR=aQ
goto u
}
cG=Fn34391(m,ah)
a=m.M
eZ=int32(*_u8(a,uint32(cG)))
if eZ!=0{goto bz
}
cH=8476035
bA:aR=cH
goto u
bB:eX= *_i32(a,uint32(P)+12)
ah=eX+88
goto v
bx:ah=P+20
goto v
bw:eW=int32(*_u8(a,uint32(P)+60))
if eW==0{goto bB
}
ah=P+20
goto v
bz:cH=cG
goto bA
bt:aT=aP
goto bu
ay:cO=e8
goto az
aG:cT=Q
goto aH
aC:if T!=0{goto bC
}
cW= -1
bD: *_i32(a,uint32(a0))=cW
goto aD
bC:cW=cU
goto bD
aE:cX=cV
goto aF
M:cZ= *_i32(a,uint32(l0))
c0= *_i32(a,uint32(d)+8)
*_i32(a,uint32(cZ)+20)=c0
fc= *_i32(a,uint32(d)+4)
*_i32(a,uint32(cZ)+24)=fc-c0
goto f
N:ff= *_i32(a,uint32(aU)+4)
c1=ff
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
