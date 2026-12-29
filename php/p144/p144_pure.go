//go:build !arm64 && !amd64

package p144
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p143"
"unsafe"
)
func Fn2420(m*base.Module,l0 int32)int32{a:=m.M
var ag,b,ah,ai,aj,c,ak,al,am,d,an,k,l,n,o,p int32
var ao,ap,aq,ar,as,at,q,au,r,av,g,h,aw,ax,s,t int32
var u,v,w,ay,az,aA,aB,aC,aD,e,aE,aF,aG,aH,i,x int32
var aI,y,aJ,j,aK,aL,z,A,B,C,D,aM,aN,aO,aP,aQ int32
var aR,aS,E,F,G,H,I,aT,aU,aV,aW,aX,aY,aZ,J,K int32
var L,N,O,a0,a1,a2,a3,a4,a5,a6,a7,P,Q,R,a8,a9 int32
var ba,bb,bc,S,T,U,V,bd,be,bf,W,X,bg,bh,bi,bj int32
var Y,Z,bk,bl,bm,bn,bo,aa,ab,ac,ad,bp,bq,br,ae,af int32
var bs,bt,f int32
var bu,bv,bw int64
_,_=a6,bs
ag=m.G0
b=ag-368
m.G0=b
ah= *_i32(a,uint32(l0)+uint32(_consts[0]))
if ah!=0{goto h
}
i:c=Fn11470(m,1,4116)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i64(a,uint32(c))= -1
al= *_i32(a,uint32(l0)+uint32(_consts[1]))
*_i32(a,uint32(c)+8)=al
am=int32(*_u16(a,uint32(l0)+16))
d=Fn14016(m,am,6,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if d== -1{goto j
}
at= *_i32(a,uint32(l0)+uint32(_consts[0]))
if at!=0{goto k
}
aD=int32(*_u16(a,uint32(l0)+16))
e=b+240
base.MemoryFill(m,e,int32(0),int32(128))
switch aD-1{case 0:goto l
case 1:goto m
default:}
f:aI=int32(*_u16(a,uint32(b+240)))
y=(aI-1)&65535
if uint32(y)<=2{goto n
}
j=0
o: *_i32(a,uint32(b)+236)=j
aK=Fn14020(m,d,b+240,j)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto p
}
aR=Fn14026(m,d,b+240,b+236)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto q
}
aY=Fn14021(m,d,5)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto r
}
*_i32(a,uint32(c))=d
a5=int32(*_u16(a,uint32(l0)+16))
if a5==2{goto s
}
bg=int32(*_u8(a,uint32(l0)+23))
bh=int32(*_u8(a,uint32(l0)+22))
bi=int32(*_u8(a,uint32(l0)+21))
bj=int32(*_u8(a,uint32(l0)+20))
Y=int32(*_u16(a,uint32(b)+242))
*_i32(a,uint32(b+48))=Y&255
*_i32(a,uint32(b+52))=int32(uint32(Y)>>8)
*_i32(a,uint32(b)+32)=bj
*_i32(a,uint32(b)+36)=bi
*_i32(a,uint32(b)+40)=bh
*_i32(a,uint32(b)+44)=bg
Z=Fn11088(m,b+176,29,8444857,b+32)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if Z<0{goto b
}
bl=Fn2415(m,l0,9184657,4,b+176,Z)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto b
}
*_i32(a,uint32(l0)+144)=0
bn=Fn2408(m,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto b
}
aa=l0+148
t:ab=int32(*_u8(a,uint32(aa)))
if 9<uint32((ab-48)&255){goto c
}
ac=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((ac-48)&255){goto c
}
ad=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((ad-48)&255){goto c
}
bp=int32(*_u8(a,uint32(l0)+151))
if bp==32{goto u
}
c:bq=Fn2408(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto t
}
b:bs=Fn14042(m,d)
a=m.M
v:Fn11415(m,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
f=0
d:m.G0=b+368
return f
h:ai=Fn2422(m,l0,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{f=0
goto d
}
goto i
a:return 0
j:k= *(*int32)(unsafe.Add(a,_consts[2]))
l= *(*int32)(unsafe.Add(a,_consts[3]))
if l==0{goto w
}
o=l
x:if uint32(k)<=76{goto y
}
p=0
z:ao=int32(*_u16(a,uint32(p<<1)+uint32(_consts[4])))
ap= *_i32(a,uint32(o)+20)
aq=Fn37851(m,ao+26781896,ap)
a=m.M
*_i32(a,uint32(b))=aq
ar= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+4)=ar
Fn10898(m,0,2,9536670,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto v
w:n=28255024
*(*int32)(unsafe.Add(a,_consts[3]))=n
o=n
goto x
y:p=k
goto z
k:q=1
*_i32(a,uint32(l0)+uint32(_consts[0]))=q
au=int32(*_u16(a,uint32(l0)+uint32(_consts[5])))
r=(au-q)&65535
if uint32(r)<=2{goto A
}
g=0
B: *_i32(a,uint32(b)+236)=g
*_i64(a,uint32(b)+248)=0
bu= *_i64(a,uint32(l0)+uint32(_consts[6]))
*_i64(a,uint32(b)+240)=bu
h=0
aw=Fn10943(m,d,l0+4272,g,h,b+240,h,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw== -1{goto C
}
*_i32(a,uint32(l0)+uint32(_consts[7]))=c
*_i32(a,uint32(c)+4)=d
f=c
goto d
A:av=int32(*_u8(a,uint32(r)+uint32(_consts[8])))
g=av
goto B
C:s= *(*int32)(unsafe.Add(a,_consts[2]))
t= *(*int32)(unsafe.Add(a,_consts[3]))
if t==0{goto D
}
v=t
E:if uint32(s)<=76{goto F
}
w=0
G:ay=int32(*_u16(a,uint32(w<<1)+uint32(_consts[4])))
az= *_i32(a,uint32(v)+20)
aA=Fn37851(m,ay+26781896,az)
a=m.M
*_i32(a,uint32(b)+112)=aA
aB= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+116)=aB
Fn10898(m,0,2,9536801,b+112)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
D:u=28255024
*(*int32)(unsafe.Add(a,_consts[3]))=u
v=u
goto E
F:w=s
goto G
l:aG=1
*_u16(a,uint32(e))=uint16(aG)
aH=0
*_u16(a,uint32(e)+2)=uint16(aH)
i=0
x=8
*_i32(a,uint32(e)+4)=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(i,x)
goto f
m:aE=2
*_u16(a,uint32(e))=uint16(aE)
aF=0
*_u16(a,uint32(e)+2)=uint16(aF)
bv= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(e)+8)=bv
bw= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(e)+16)=bw
goto f
n:aJ=int32(*_u8(a,uint32(y)+uint32(_consts[8])))
j=aJ
goto o
p:z= *(*int32)(unsafe.Add(a,_consts[2]))
A= *(*int32)(unsafe.Add(a,_consts[3]))
if A==0{goto H
}
C=A
I:if uint32(z)<=76{goto J
}
D=0
K:aM=int32(*_u16(a,uint32(D<<1)+uint32(_consts[4])))
aN= *_i32(a,uint32(C)+20)
aO=Fn37851(m,aM+26781896,aN)
a=m.M
*_i32(a,uint32(b)+96)=aO
aP= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+100)=aP
Fn10898(m,0,2,9536778,b+96)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
H:B=28255024
*(*int32)(unsafe.Add(a,_consts[3]))=B
C=B
goto I
J:D=z
goto K
q:E= *(*int32)(unsafe.Add(a,_consts[2]))
F= *(*int32)(unsafe.Add(a,_consts[3]))
if F==0{goto L
}
H=F
M:if uint32(E)<=76{goto N
}
I=0
O:aT=int32(*_u16(a,uint32(I<<1)+uint32(_consts[4])))
aU= *_i32(a,uint32(H)+20)
aV=Fn37851(m,aT+26781896,aU)
a=m.M
*_i32(a,uint32(b)+80)=aV
aW= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+84)=aW
Fn10898(m,0,2,9536748,b+80)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
L:G=28255024
*(*int32)(unsafe.Add(a,_consts[3]))=G
H=G
goto M
N:I=E
goto O
r:J= *(*int32)(unsafe.Add(a,_consts[2]))
K= *(*int32)(unsafe.Add(a,_consts[3]))
if K==0{goto P
}
N=K
Q:if uint32(J)<=76{goto R
}
O=0
S:a0=int32(*_u16(a,uint32(O<<1)+uint32(_consts[4])))
a1= *_i32(a,uint32(N)+20)
a2=Fn37851(m,a0+26781896,a1)
a=m.M
*_i32(a,uint32(b)+64)=a2
a3= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+68)=a3
Fn10898(m,0,2,9536695,b- -64)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
P:L=28255024
*(*int32)(unsafe.Add(a,_consts[3]))=L
N=L
goto Q
R:O=J
goto S
g: *_i32(a,uint32(l0)+uint32(_consts[7]))=c
f=c
goto d
s:a6=Fn14060(m,2,l0+24,b+128,46)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
P=int32(*_u16(a,uint32(b)+242))
Q=8
*_i32(a,uint32(b)+20)=(P<<(uint(Q)%32)|int32(uint32(P)>>(uint(Q)%32)))&65535
*_i32(a,uint32(b)+16)=b+128
R=Fn11088(m,b+176,57,8390791,b+16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if R<0{goto b
}
a9=Fn2415(m,l0,9184333,4,b+176,R)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto b
}
*_i32(a,uint32(l0)+144)=0
bb=Fn2408(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{goto b
}
S=l0+148
T:T=int32(*_u8(a,uint32(S)))
if 9<uint32((T-48)&255){goto e
}
U=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((U-48)&255){goto e
}
V=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((V-48)&255){goto e
}
bd=int32(*_u8(a,uint32(l0)+151))
if bd==32{goto U
}
e:be=Fn2408(m,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto T
}
goto b
U:W=T*100+U*10+V-5328
*_i32(a,uint32(l0)+144)=W
base.MemoryCopy(m,S,l0+152,int32(4092))
X= *_i32(a,uint32(l0)+uint32(_consts[11]))
if X!=0{goto V
}
W:if W!=200{goto b
}
goto g
V: *_i32(a,uint32(l0)+uint32(_consts[11]))=X-4
goto W
u:ae=ab*100+ac*10+ad-5328
*_i32(a,uint32(l0)+144)=ae
base.MemoryCopy(m,aa,l0+152,int32(4092))
af= *_i32(a,uint32(l0)+uint32(_consts[11]))
if af!=0{goto X
}
Y:if ae!=200{goto b
}
goto g
X: *_i32(a,uint32(l0)+uint32(_consts[11]))=af-4
goto Y
}
func Fn2589(m*base.Module,l0 int32)int32{a:=m.M
var d,a5,a6,a7,b,a8,a9,ab,ac,ba,bb,bc,bd,be,c,bf int32
var bg,bh,bi,bj,ad,bk,bl,bm,bn,bo,ae,bp,bq,br,bs,bt int32
var bu,bv,af,bw,bx,by,bz,p,ag,ah,ai,g,u,aj,ak,al int32
var am,an,v,w,x,q,y,ao,ap,z,A,aq,ar,B,as,at int32
var au,av,aw,ax,C,bA,ay,bB,bC,e,f,az,aA,bD,bE,aB int32
var D,E,F,G,aC,aD,r,H,I,aE,aF,bF,aG,aH,J,bG int32
var bH,bI,bJ,bK,bL,bM,bN,aI,K,L,aJ,N,h,i,s,j int32
var aK,aL,k,bO,aM,O,l,P,bP,bQ,bR,Q,aN,bS,bT,bU int32
var R,aO,S,T,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,aP int32
var n,aQ,U,aR,aS,aT,aU,b6,V,aV,aW,aX,aY,b7,b8,b9 int32
var ca,aZ,a0,cb,W,X,cc,cd,Y,o,t,a1,a2,a3,a4,ce int32
var Z,aa int32
_=bI
d=0
a5=m.G0
a6=m.G4
if a5-a6<65536{goto k
}
a7=m.G0
b=a7-48
m.G0=b
*_i32(a,uint32(b)+16)=0
a8=Fn2590(m,l0,b+44,b+40,b+28,b+24,b+20,b+36,b+32,b+16)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{Z=b
aa=d
goto f
}
ab= *_i32(a,uint32(b)+40)
ac= *_i32(a,uint32(b)+44)
ba= *_i32(a,uint32(b)+20)
if uint32(ba-3)<=1{goto l
}
bd=Fn2711(m,ac,ab)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c=bd
m:if c!=0{goto n
}
o:bj= *_i32(a,uint32(b)+16)
a2=bj
a3=b
a4=0
p:Fn11415(m,a2)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Z=a3
aa=a4
f:m.G0=Z+48
return aa
k:base.Wasm_trap_unreachable()
for{}
a:return 0
q:ad= *_i32(a,uint32(c)+uint32(_consts[12]))
bk= *_i32(a,uint32(b)+36)
bl= *_i32(a,uint32(b)+32)
bm=Fn2686(m,bk,bl)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!=0{goto b
}
bo= *_i32(a,uint32(b)+36)
ae= *_i32(a,uint32(b)+32)
bp= *_i32(a,uint32(b)+28)
bq=Fn2686(m,ae,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto b
}
bs= *_i32(a,uint32(b)+36)
bt= *_i32(a,uint32(b)+28)
bu=Fn2686(m,bs,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{goto b
}
if ad!=0{goto r
}
af=1
s:bw= *_i32(a,uint32(b)+28)
bx=Fn2686(m,af,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{goto b
}
bz= *_i32(a,uint32(b)+20)
switch bz-2{case 0,2:goto t
default:e=d
f=d
az=d
}
u:aA= *_i32(a,uint32(b)+32)
if 0<aA{goto v
}
w:if e!=0{goto x
}
g:if f==0{o=b
t=c
goto h
}
Fn11415(m,f)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
o=b
t=c
h:a1= *_i32(a,uint32(o)+16)
if a1==0{Z=o
aa=t
goto f
}
a2=a1
a3=o
a4=t
goto p
l:bb=Fn2712(m,ac,ab)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c=bb
goto m
n:bf= *_i32(a,uint32(b)+24)
bg=Fn2583(m,l0,c,base.B2i32(bf==2))
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto q
}
Fn2713(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto o
c:o=Y
t=0
goto h
b:Fn2713(m,c)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Y=b
goto c
r:af=4
goto s
i:if X==0{Y=W
goto c
}
Fn11415(m,X)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Y=W
goto c
j:Fn11415(m,aZ)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
W=b
X=a0
goto i
t:p=ae*bo
if 0<p{goto y
}
au=1
z:av= *_i32(a,uint32(b)+28)
if ad!=0{goto A
}
aw=0
B:ax=av<<(uint(aw)%32)*av
C=Fn11475(m,ax,1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if C==0{goto b
}
ay=Fn11475(m,au,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if ay!=0{e=C
f=ay
az=ax
goto u
}
Fn2713(m,c)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
aZ=C
a0=0
goto j
y:ag=p&3
ah= *_i32(a,uint32(b)+16)
ai=0
if 4<=uint32(p){goto C
}
ao=ai
ap=d
D:z=ap<<3+ah+4
A=ao
aq=ag
E:ar= *_i32(a,uint32(z))
if A<ar{goto F
}
B=A
G:as=aq-1
if as!=0{z=z+8
A=B
aq=as
goto E
}
at=B
H:au=at+1
goto z
C:g=ah+28
u=ai
aj=d
I:ak= *_i32(a,uint32(g))
al= *_i32(a,uint32(g-8))
am= *_i32(a,uint32(g-16))
an= *_i32(a,uint32(g-24))
if u<an{goto J
}
v=u
K:if v<am{goto L
}
w=v
M:if w<al{goto N
}
x=w
O:if x<ak{goto P
}
q=x
Q:y=aj+4
if p&2147483644!=y{g=g+32
u=q
aj=y
goto I
}
if ag==0{at=q
goto H
}
ao=q
ap=y
goto D
J:v=an
goto K
L:w=am
goto M
N:x=al
goto O
P:q=ak
goto Q
F:B=ar
goto G
A:aw=2
goto B
d:Fn2713(m,c)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if e==0{W=b
X=f
goto i
}
aZ=e
a0=f
goto j
R:Fn2708(m,9756888,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto d
v:bD= *_i32(a,uint32(b)+36)
bE= *_i32(a,uint32(b)+16)
aB=aA
D=0
E=bD
F=d
G=d
S:if 0<E{goto T
}
V=aB
aV=D
aW=E
aX=F
U:aY=G+1
if aY<V{aB=V
D=aV
E=aW
F=aX
G=aY
goto S
}
goto w
T:aC=0
aD=D
r=aC
H=aC
I=F
V:aE= *_i32(a,uint32(b)+28)
aF= *_i32(a,uint32(c)+8)
bF= *_i32(a,uint32(b)+20)
switch bF-2{case 0,2:goto W
default:K=aD
}
X:L=aE*G
aJ=aE+L
if aJ<aF{goto Y
}
N=aF
Z:if L<N{goto aa
}
U=K
ab:aR=1
aS=I+aR
aT=H+aR
aU= *_i32(a,uint32(b)+36)
if aT<aU{aD=U
r=r+4
H=aT
I=aS
goto V
}
b6= *_i32(a,uint32(b)+32)
V=b6
aV=U
aW=aU
aX=aS
goto U
W: *_i32(a,uint32(b)+12)=az
aG=bE+I<<3
aH= *_i32(a,uint32(aG))
J= *_i32(a,uint32(aG)+4)
bG=Fn2657(m,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=aH{goto ac
}
ad:bK=Fn2655(m,f,J,l0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==J{goto ae
}
aI=1
af:if aI!=0{goto d
}
K=0
goto X
ac:bI=Fn2656(m,l0,aH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto ad
ae:bM=Fn15024(m,e,b+12,f,J)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aI=bM
goto af
Y:N=aJ
goto Z
aa:h=K
i=L
ag:s= *_i32(a,uint32(b)+28)
j=s*H
aK=j+s
aL= *_i32(a,uint32(c)+4)
if aK<aL{goto ah
}
k=aL
ai:bO= *_i32(a,uint32(b)+20)
switch bO-2{case 0,2:goto aj
default:}
if k<=j{n=h
goto e
}
S=s*r
T=j
ak:bV= *_i32(a,uint32(c)+uint32(_consts[12]))
if bV!=0{goto al
}
b1=Fn2649(m,b+8,l0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{goto R
}
b3= *_i32(a,uint32(c))
b4= *_i32(a,uint32(b3+i<<2))
b5= *_i32(a,uint32(b)+8)
*_u8(a,uint32(b4+T))=uint8(b5)
am:aP=T+1
if aP<k{S=S+4
T=aP
goto ak
}
n=h
e:aQ=i+1
if aQ<N{h=n
i=aQ
goto ag
}
U=n
goto ab
ah:k=aK
goto ai
aj:if k<=j{n=h
goto e
}
aM=i<<2
O=s*r
l=h
P=j
an:bP= *_i32(a,uint32(c)+uint32(_consts[12]))
if bP!=0{goto ao
}
bS= *_i32(a,uint32(c))
bT= *_i32(a,uint32(bS+aM))
bU=int32(*_u8(a,uint32(l+e)))
*_u8(a,uint32(bT+P))=uint8(bU)
R=l+1
ap:aO=P+1
if aO<k{O=O+4
l=R
P=aO
goto an
}
n=R
goto e
ao:bQ= *_i32(a,uint32(c)+uint32(_consts[13]))
bR= *_i32(a,uint32(bQ+aM))
Q= *_i32(a,uint32(l+e))
aN=8
*_i32(a,uint32(bR+O))=int32(uint32((Q^base.I32_rotr(Q,int32(16)))&-16711936)>>(uint(aN)%32))^base.I32_rotr(Q,aN)
R=l+4
goto ap
al:bW= *_i32(a,uint32(c)+uint32(_consts[13]))
bX= *_i32(a,uint32(bW+i<<2))
bY=Fn2652(m,bX+S,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto am
}
Fn2708(m,9756888,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto d
x:Fn11415(m,e)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto g
goto g
}
func Fn2740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var V,bg,D,W,X,ay,az,aA,aB,aC,g,Y,p,aD,h,Z int32
var q,aE,E,F,i,bh,aF,aG,aH,aI,bi,aJ,G,H,aa,r int32
var I,bj,bk,aK,bl,bm,bn,bo,bp,bq,br,bs,bt,c,aL,bu int32
var bv,aM,ab,bw,bx,by,ac,aN,aO,aP,J,K,s,ad,L,bz int32
var bA,aQ,bB,bC,bD,bE,bF,bG,bH,bI,bJ,d,bK,N,bL,bM int32
var bN,bO,aR,aS,aT,j,ae,af,ag,t,O,bP,bQ,bR,bS,bT int32
var bU,bV,bW,bX,bY,bZ,b,b0,b1,ah,ai,aj,ak,al,aU,b2 int32
var u,aV,e,k,P,Q,v,b3,b4,b5,aW,b6,aX,b7,aY,b8 int32
var aZ,am,l,w,R,a0,an,x,a1,ao,y,a2,a3,ap,aq,ar int32
var as,a4,b9,z,a5,f,n,S,T,A,ca,cb,cc,a6,cd,a7 int32
var ce,a8,cf,a9,at,o,B,U,ba,au,C,bb,av,aw,ax,bc int32
var bd,be,bf int32
V=0
bg=m.G0
D=bg-1024
m.G0=D
if l6<=V{goto a
}
if l7<=0{goto a
}
W= *_i32(a,uint32(l0)+4)
if W<=l2{goto a
}
X= *_i32(a,uint32(l0)+8)
if X<=l3{goto a
}
ay=0
az=l2+l6
if(base.B2i32(l2<=ay)|base.B2i32(uint32(l6)<=uint32(l2^2147483647)))&base.B2i32(az<=ay)!=0{goto a
}
aA=0
aB=l3+l7
if(base.B2i32(l3<=aA)|base.B2i32(uint32(l7)<=uint32(l3^2147483647)))&base.B2i32(aB<=aA)!=0{goto a
}
aC=0
if aC<l2{goto l
}
g=aC
m:if l2<0{goto n
}
Y=l6
o:if W<Y+g{goto p
}
p=Y
q:if p<=0{goto a
}
aD=0
if aD<l3{goto r
}
h=aD
s:if l3<0{goto t
}
Z=l7
u:if X<Z+h{goto v
}
q=Z
w:if q<=0{goto a
}
aE=31
E=l5-l3&(l3>>(uint(aE)%32))
F=l2&(l2>>(uint(aE)%32))
i=l4-F
bh= *_i32(a,uint32(l0)+uint32(_consts[12]))
if bh!=0{goto x
}
base.MemoryFill(m,D,int32(255),int32(1024))
aT=2
j=E
ae=h
y:af=l4<<(uint(aT)%32)-F<<(uint(aT)%32)
ag=g
t=i
z:O=0
bP= *_i32(a,uint32(l1)+uint32(_consts[14]))
if j<bP{b=O
goto b
}
bQ= *_i32(a,uint32(l1)+uint32(_consts[15]))
if bQ<j{b=O
goto b
}
bR= *_i32(a,uint32(l1)+uint32(_consts[16]))
if t<bR{b=O
goto b
}
bS= *_i32(a,uint32(l1)+uint32(_consts[17]))
if bS<t{b=O
goto b
}
bT= *_i32(a,uint32(l1)+uint32(_consts[12]))
if bT!=0{goto A
}
bX= *_i32(a,uint32(l1))
bY= *_i32(a,uint32(bX+j<<2))
bZ=int32(*_u8(a,uint32(bY+t)))
b=bZ
b:b0= *_i32(a,uint32(l1)+uint32(_consts[18]))
if b!=b0{goto B
}
C:bc=1
bd=t+bc
if bd<p+i{af=af+4
ag=ag+bc
t=bd
goto z
}
be=1
bf=j+be
if bf<E+q{j=bf
ae=ae+be
goto y
}
a:m.G0=D+1024
return
l:g=l2
goto m
n:Y=az
goto o
p:p=W-g
goto q
r:h=l3
goto s
t:Z=aB
goto u
v:q=X-h
goto w
x:aF=l1+2064
aG=l1+1040
aH=l1+16
aI=l1+6200
bi= *_i32(a,uint32(l1)+uint32(_consts[12]))
if bi!=0{goto D
}
aP=2
J=V
E:K=E+J
s=0
ad=l4<<(uint(aP)%32)-F<<(uint(aP)%32)
F:L=0
bz= *_i32(a,uint32(l1)+uint32(_consts[14]))
if K<bz{d=L
goto c
}
bA= *_i32(a,uint32(l1)+uint32(_consts[15]))
if bA<K{d=L
goto c
}
aQ=s+i
bB= *_i32(a,uint32(l1)+uint32(_consts[16]))
if aQ<bB{d=L
goto c
}
bC= *_i32(a,uint32(l1)+uint32(_consts[17]))
if bC<aQ{d=L
goto c
}
bD= *_i32(a,uint32(l1)+uint32(_consts[12]))
if bD!=0{goto G
}
bH= *_i32(a,uint32(l1))
bI= *_i32(a,uint32(bH+K<<2))
bJ=int32(*_u8(a,uint32(bI+i+s)))
d=bJ
c:bK= *_i32(a,uint32(l1)+uint32(_consts[18]))
if bK!=d{goto H
}
I:aR=s+1
if aR<p{s=aR
ad=ad+4
goto F
}
aS=J+1
if aS<q{J=aS
goto E
}
goto a
D:aJ=2
G=V
J:H=E+G
aa=l4<<(uint(aJ)%32)-F<<(uint(aJ)%32)
r=0
K:I=0
bj= *_i32(a,uint32(l1)+uint32(_consts[14]))
if H<bj{c=I
goto d
}
bk= *_i32(a,uint32(l1)+uint32(_consts[15]))
if bk<H{c=I
goto d
}
aK=r+i
bl= *_i32(a,uint32(l1)+uint32(_consts[16]))
if aK<bl{c=I
goto d
}
bm= *_i32(a,uint32(l1)+uint32(_consts[17]))
if bm<aK{c=I
goto d
}
bn= *_i32(a,uint32(l1)+uint32(_consts[12]))
if bn!=0{goto L
}
br= *_i32(a,uint32(l1))
bs= *_i32(a,uint32(br+H<<2))
bt=int32(*_u8(a,uint32(bs+i+r)))
c=bt
d:aL= *_i32(a,uint32(l1)+uint32(_consts[18]))
bu= *_i32(a,uint32(l1)+uint32(_consts[12]))
if bu==0{goto M
}
ac=c
N:if ac!=aL{goto O
}
P:aN=r+1
if aN<p{aa=aa+4
r=aN
goto K
}
aO=G+1
if aO<q{G=aO
goto J
}
goto a
L:bo= *_i32(a,uint32(l1)+uint32(_consts[13]))
bp= *_i32(a,uint32(bo+H<<2))
bq= *_i32(a,uint32(bp+aa))
c=bq
goto d
M:if c!=aL{goto Q
}
aM=2130706432
R:ab=c<<2
bw= *_i32(a,uint32(aH+ab))
bx= *_i32(a,uint32(ab+aG))
by= *_i32(a,uint32(ab+aF))
ac=aM+bw<<16+bx<<8+by
goto N
Q:bv= *_i32(a,uint32(aI+c<<2))
aM=bv<<24
goto R
O:Fn2721(m,l0,r+g,G+h,ac)
a=m.M
goto P
G:bE= *_i32(a,uint32(l1)+uint32(_consts[13]))
bF= *_i32(a,uint32(bE+K<<2))
bG= *_i32(a,uint32(bF+ad))
d=bG
goto c
H:N=d<<2
bL= *_i32(a,uint32(aH+N))
bM= *_i32(a,uint32(N+aI))
bN= *_i32(a,uint32(N+aG))
bO= *_i32(a,uint32(N+aF))
Fn2721(m,l0,s+g,J+h,bL<<16+bM<<24+bN<<8+bO)
a=m.M
goto I
A:bU= *_i32(a,uint32(l1)+uint32(_consts[13]))
bV= *_i32(a,uint32(bU+j<<2))
bW= *_i32(a,uint32(bV+af))
b=bW
goto b
B:b1= *_i32(a,uint32(l1)+uint32(_consts[12]))
if b1!=0{goto S
}
y=b<<2
a2=D+y
a3= *_i32(a,uint32(a2))
if a3!= -1{ax=a3
goto g
}
if l0!=l1{goto T
}
aw=b
U: *_i32(a,uint32(a2))=aw
ax=aw
g:Fn2721(m,l0,ag,ae,ax)
a=m.M
goto C
S:ah=255
ai=int32(uint32(b)>>16)&ah
aj=int32(uint32(b)>>8)&ah
ak=b&ah
al=int32(uint32(b)>>24)&127
aU=0
b2= *_i32(a,uint32(l0)+uint32(_consts[12]))
if b2==aU{goto V
}
ao=aj<<8+ai<<16+ak+al<<24
h:ax=ao
goto g
V:u= *_i32(a,uint32(l0)+12)
if 0<u{goto W
}
X: *_i32(a,uint32(l0)+12)=u+1
an=u
Y:x=l0+an<<2
*_i32(a,uint32(x+1040))=aj
*_i32(a,uint32(x+16))=ai
*_i32(a,uint32(x+2064))=ak
*_i32(a,uint32(x)+uint32(_consts[19]))=al
*_i32(a,uint32(x+3088))=0
ao=an
goto h
i:ao=a1
goto h
W:aV= -1
e=l0+6200
k=aU
P=aV
Q=aV
v=260100
Z:b3= *_i32(a,uint32(e-3112))
if b3!=0{goto aa
}
b4= *_i32(a,uint32(l0)+uint32(_consts[18]))
if k==b4{l=P
w=Q
R=v
goto e
}
b5= *_i32(a,uint32(e-5160))
aW=b5-aj
b6= *_i32(a,uint32(e-6184))
aX=b6-ai
b7= *_i32(a,uint32(e-4136))
aY=b7-ak
b8= *_i32(a,uint32(e))
aZ=b8-al
am=aW*aW+aX*aX+aY*aY+aZ*aZ
if v<=am{l=P
w=Q
R=v
goto e
}
if am!=0{l=P
w=k
R=am
goto e
}
a1=k
goto i
ab:if l!= -1{an=l
goto Y
}
if u==256{a1=w
goto i
}
goto X
e:a0=k+1
if u!=a0{e=e+4
k=a0
P=l
Q=w
v=R
goto Z
}
goto ab
aa:l=k
w=Q
R=v
goto e
T:ap= *_i32(a,uint32(y+(l1+16)))
aq= *_i32(a,uint32(y+(l1+1040)))
ar= *_i32(a,uint32(y+(l1+2064)))
as= *_i32(a,uint32(y+(l1+6200)))
a4=0
b9= *_i32(a,uint32(l0)+uint32(_consts[12]))
if b9==a4{goto ac
}
av=aq<<8+ap<<16+ar+as<<24
j:aw=av
goto U
ac:z= *_i32(a,uint32(l0)+12)
if 0<z{goto ad
}
ae: *_i32(a,uint32(l0)+12)=z+1
au=z
af:C=l0+au<<2
*_i32(a,uint32(C+1040))=aq
*_i32(a,uint32(C+16))=ap
*_i32(a,uint32(C+2064))=ar
*_i32(a,uint32(C)+uint32(_consts[19]))=as
*_i32(a,uint32(C+3088))=0
av=au
goto j
k:av=bb
goto j
ad:a5= -1
f=l0+6200
n=a4
S=a5
T=a5
A=260100
ag:ca= *_i32(a,uint32(f-3112))
if ca!=0{goto ah
}
cb= *_i32(a,uint32(l0)+uint32(_consts[18]))
if n==cb{o=S
B=T
U=A
goto f
}
cc= *_i32(a,uint32(f-5160))
a6=cc-aq
cd= *_i32(a,uint32(f-6184))
a7=cd-ap
ce= *_i32(a,uint32(f-4136))
a8=ce-ar
cf= *_i32(a,uint32(f))
a9=cf-as
at=a6*a6+a7*a7+a8*a8+a9*a9
if A<=at{o=S
B=T
U=A
goto f
}
if at!=0{o=S
B=n
U=at
goto f
}
bb=n
goto k
ai:if o!= -1{au=o
goto af
}
if z==256{bb=B
goto k
}
goto ae
f:ba=n+1
if z!=ba{f=f+4
n=ba
S=o
T=B
A=U
goto ag
}
goto ai
ah:o=n
B=T
U=A
goto f
}
func Fn4078(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,s,t,E,F,G,ai,f,u,H,aj,c,g,i,j,I int32
var J,v,K,L,k,ak,N,al,O,P,Q,l,am,an,R,S int32
var T,U,ao,n,ap,aq,V,W,ar,as,X,w,x,o,p,Y int32
var at,au,y,Z,aa,e,z,q,r,ab,A,ac,B,ad,ae,af int32
var ag,av,ah,aw,h,C,D,d,ax int32
b=l3
s=0
t= *_i32(a,uint32(l0)+24)
switch t{case 0:goto n
case 1:goto o
case 2:goto p
default:}
c:f= *_i32(a,uint32(l1))
if uint32(l2)<uint32(f+2){h=f
goto b
}
if b==8722{goto q
}
u=b
r:H=u-65377
if uint32(H)<=62{goto s
}
c=u
t:g=0
if 65510<uint32(c){d=g
goto a
}
if 13262<=uint32(c){goto u
}
if uint32(c-167)<939{goto v
}
if uint32(c)<8208{d=g
goto a
}
i=27755376
j= -16416
d:I=int32(*_u16(a,uint32(j+(i+c<<1))))
if I==65535{d=g
goto a
}
J=2
if t==J{A=f
ac=J
B=I
goto g
}
v=3
if uint32(f+v)<=uint32(l2){goto w
}
h=f
b:C=h
D=0
h: *_i32(a,uint32(l0)+24)=t
*_i32(a,uint32(l1))=C-D
return-2
a:ax= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ax+d
return-1
g:ad=1
*_i32(a,uint32(l1))=A+ad
ae=94
af=base.I32_div_u_s(B&65535,ae)
ag=33
av=af+ag
*_u8(a,uint32(A))=uint8(av)
ah= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ah+ad
aw=B-af*ae+ag
*_u8(a,uint32(ah))=uint8(aw)
return base.I32_extend8_s(ac)
x:if uint32(l2)<uint32(X+5){goto y
}
if c==8722{goto z
}
y=c
A:Z=y-65377
if 62<uint32(Z){e=y
goto i
}
aa= *_i32(a,uint32(Z<<2)+uint32(_consts[20]))
if uint32(aa)<=65510{e=aa
goto i
}
d= -3
goto a
e:p= *_i32(a,uint32(l1))
if uint32(l2)<uint32(p+4){C=p
D=o
goto h
}
*_i32(a,uint32(l0)+24)=1
Y=o|4
if x==165{goto B
}
*_i32(a,uint32(p))=2118789147
au= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=au+4
return base.I32_extend8_s(Y)
w:ar=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
*_u8(a,uint32(f)+2)=uint8(ar)
as=int32(*(*uint16)(unsafe.Add(a,_consts[22])))
*_u16(a,uint32(f))=uint16(as)
*_i32(a,uint32(l0)+24)=2
X= *_i32(a,uint32(l1))
w=X+3
*_i32(a,uint32(l1))=w
if c!=8254{goto x
}
x=c
o=v
goto e
C:n= *_i32(a,uint32(l1))
if uint32(l2)<uint32(n+4){h=n
goto b
}
*_i32(a,uint32(l0)+24)=0
ap=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
*_u8(a,uint32(n)+2)=uint8(ap)
aq=int32(*(*uint16)(unsafe.Add(a,_consts[24])))
*_u16(a,uint32(n))=uint16(aq)
V= *_i32(a,uint32(l1))
W=4
*_i32(a,uint32(l1))=V+W
*_u8(a,uint32(V)+3)=uint8(b)
return W
D:T= *_i32(a,uint32(l1))
U=1
*_i32(a,uint32(l1))=T+U
ao=92
*_u8(a,uint32(T))=uint8(ao)
return U
E:if b==92{goto j
}
if b==126{goto j
}
P= *_i32(a,uint32(l1))
Q=1
*_i32(a,uint32(l1))=P+Q
*_u8(a,uint32(P))=uint8(b)
return Q
k:k= *_i32(a,uint32(l1))
if uint32(l2)<uint32(k+4){h=k
goto b
}
*_i32(a,uint32(l0)+24)=1
if b==165{goto F
}
*_i32(a,uint32(k))=2118789147
al= *_i32(a,uint32(l1))
O=4
*_i32(a,uint32(l1))=al+O
return O
G:K= *_i32(a,uint32(l1))
L=1
*_i32(a,uint32(l1))=K+L
*_u8(a,uint32(K))=uint8(b)
return L
l:if uint32(b)<128{goto G
}
if b==165{goto k
}
if b==8254{goto k
}
goto c
m:d=s
goto a
n:if 27<uint32(b){goto l
}
if int32(1)<<(uint(b)%32)&134266880==0{goto l
}
goto m
o:if int32(1)<<(uint(b)%32)&134266880!=0{goto H
}
E=0
I:if E!=0{goto m
}
if uint32(b)<128{goto E
}
if b==165{goto D
}
if b!=8254{goto c
}
F= *_i32(a,uint32(l1))
G=1
*_i32(a,uint32(l1))=F+G
ai=126
*_u8(a,uint32(F))=uint8(ai)
return G
p:if uint32(b)<128{goto C
}
if b==165{x=b
o=s
goto e
}
if b!=8254{goto c
}
x=b
o=s
goto e
H:E=base.B2i32(uint32(b)<=27)
goto I
q:u=65293
goto r
s:aj= *_i32(a,uint32(H<<2)+uint32(_consts[20]))
c=aj
goto t
u:if uint32(c)<19968{d=g
goto a
}
if uint32(c)<40865{goto J
}
if uint32(c)<63785{d=g
goto a
}
if c==65510{d=g
goto a
}
i=27807296
j= -127570
goto d
J:i=27765488
j= -39936
goto d
v:i=27753488
j= -334
goto d
F: *_i32(a,uint32(k))=1548363803
ak= *_i32(a,uint32(l1))
N=4
*_i32(a,uint32(l1))=ak+N
return N
j:l= *_i32(a,uint32(l1))
if uint32(l2)<uint32(l+4){h=l
goto b
}
*_i32(a,uint32(l0)+24)=0
am=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
*_u8(a,uint32(l)+2)=uint8(am)
an=int32(*(*uint16)(unsafe.Add(a,_consts[24])))
*_u16(a,uint32(l))=uint16(an)
R= *_i32(a,uint32(l1))
S=4
*_i32(a,uint32(l1))=R+S
*_u8(a,uint32(R)+3)=uint8(b)
return S
B: *_i32(a,uint32(p))=1548363803
at= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=at+4
return base.I32_extend8_s(Y)
y:C=w
D=v
goto h
i:if uint32(e)<=13261{goto K
}
z= -3
if uint32(e)<19968{d=z
goto a
}
if uint32(e)<40865{goto L
}
if uint32(e)<63785{d=z
goto a
}
if e==65510{d=z
goto a
}
q=27807296
r= -127570
f:ab=int32(*_u16(a,uint32(q+e<<1+r)))
if ab!=65535{A=w
ac=5
B=ab
goto g
}
d= -3
goto a
z:y=65293
goto A
K:if uint32(e-167)<939{goto M
}
if uint32(e)<=8207{goto N
}
q=27755376
r= -16416
goto f
M:q=27753488
r= -334
goto f
N:d= -3
goto a
L:q=27765488
r= -39936
goto f
}
func Fn4225(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Z,aa,ab,l,ac,s,F,n,ad,ae,af,t,ag,ah,ai,G int32
var aj,ak,c,al,am,an,H,I,J,K,o,ao,ap,aq,u,ar int32
var as,at,L,au,av,d,aw,ax,v,N,p,ay,az,aA,w,aB int32
var aC,aD,O,aE,aF,e,aG,aH,aI,P,Q,aJ,aK,aL,R,x int32
var y,S,q,aM,z,aN,A,k,T,U,aO,aP,aQ,B,aR,aS int32
var aT,V,aU,aV,f,aW,aX,aY,aZ,W,a0,a1,X,C,D,Y int32
var r,a2,E,a3,a4,a5,b,a6 int32
var g,a7,h,i,a8,j int64
Z=m.G0
aa=m.G4
if Z-aa<65536{goto d
}
ab=m.G0
m.G0=ab-32
l=int32(*_u8(a,uint32(l1)))
ac= *_i32(a,uint32(l<<2)+uint32(_consts[25]))
if ac!=255{goto e
}
switch l-47{case 0:goto f
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto c
case 16:goto g
default:}
if l==0{goto h
}
if l!=33{goto c
}
*_i32(a,uint32(l0))=3152
J= *_i32(a,uint32(l0)+64)
K= *_i32(a,uint32(l0)+68)
if J!=K{goto i
}
j:b=l1+1
b:a6=m.G0
m.G0=a6+32
return b
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l0))=3151
s= *_i32(a,uint32(l0)+64)
F= *_i32(a,uint32(l0)+68)
if s!=F{goto k
}
H=s
l: *_i32(a,uint32(l0)+68)=H
I= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(I))=l1
a7= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(I)+8)=a7
b=l1
goto b
k:n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(n)+40)=2
*_i32(a,uint32(n)+20)=F
*_i32(a,uint32(n)+16)=s
ad=int32(*_u8(a,uint32(l0)+120))
if ad&16==0{goto m
}
t=n
n:ag=int32(*_u8(a,uint32(t)+44))
if ag&1!=0{goto o
}
G=t
p:aj= *_i32(a,uint32(l0)+12)
ak= *_i32(a,uint32(l0)+8)
c=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l0,G,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto q
}
g=0
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=g
an= *_i32(a,uint32(l0)+64)
H=an
goto l
m:Fn4163(m,l0)
a=m.M
ae=m.ExcPending
if ae==0{af= *_i32(a,uint32(l0)+32)
t=af
goto n
}
a:return 0
o:Fn4164(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+32)
G=ai
goto p
q:am= *_i32(a,uint32(l0)+124)
if am==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
r: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
s: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
f: *_i32(a,uint32(l0))=3154
b=l1+1
goto b
c:X= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+68)
if uint32(X)<uint32(C+1){goto t
}
E=C
u:a3=60
*_u8(a,uint32(E))=uint8(a3)
*_i32(a,uint32(l0)+68)=E+1
a4= *_i32(a,uint32(l0)+44)
Fn3912(m,a4,l1,20)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l0))=3149
b=l1
goto b
h:aL=int32(*_u8(a,uint32(l0)+128))
if aL!=1{goto c
}
R= *_i32(a,uint32(l0)+72)
x= *_i32(a,uint32(l0)+68)
if uint32(R)<uint32(x+1){goto v
}
z=x
w:aN=60
*_u8(a,uint32(z))=uint8(aN)
A=z+1
*_i32(a,uint32(l0)+68)=A
k= *_i32(a,uint32(l0)+32)
T= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(k)+4)=T
U= *_i32(a,uint32(l0)+64)
if A!=U{goto x
}
W=T
y:a0= *_i32(a,uint32(l0)+44)
Fn3912(m,a0,W,11)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
b=l2
goto b
g: *_i32(a,uint32(l0))=3153
v= *_i32(a,uint32(l0)+64)
N= *_i32(a,uint32(l0)+68)
if v!=N{goto z
}
P=v
A: *_i32(a,uint32(l0)+68)=P
Q= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(Q))=l1
a8= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(Q)+8)=a8
aJ= *_i32(a,uint32(l0)+44)
Fn3912(m,aJ,l1,46)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=l1
goto b
i:o= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(o)+40)=2
*_i32(a,uint32(o)+20)=K
*_i32(a,uint32(o)+16)=J
ao=int32(*_u8(a,uint32(l0)+120))
if ao&16==0{goto B
}
u=o
C:ar=int32(*_u8(a,uint32(u)+44))
if ar&1!=0{goto D
}
L=u
E:au= *_i32(a,uint32(l0)+12)
av= *_i32(a,uint32(l0)+8)
d=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,l0,L,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto F
}
h=0
*_i64(a,uint32(d)+40)=h
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d))=h
goto j
B:Fn4163(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+32)
u=aq
goto C
D:Fn4164(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+32)
L=at
goto E
F:ax= *_i32(a,uint32(l0)+124)
if ax==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
z:p= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(p)+40)=2
*_i32(a,uint32(p)+20)=N
*_i32(a,uint32(p)+16)=v
ay=int32(*_u8(a,uint32(l0)+120))
if ay&16==0{goto G
}
w=p
H:aB=int32(*_u8(a,uint32(w)+44))
if aB&1!=0{goto I
}
O=w
J:aE= *_i32(a,uint32(l0)+12)
aF= *_i32(a,uint32(l0)+8)
e=m.T0[aF].(func(*base.Module,int32,int32,int32)int32)(m,l0,O,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto K
}
i=0
*_i64(a,uint32(e)+40)=i
*_i64(a,uint32(e)+32)=i
*_i64(a,uint32(e)+24)=i
*_i64(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
aI= *_i32(a,uint32(l0)+64)
P=aI
goto A
G:Fn4163(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+32)
w=aA
goto H
I:Fn4164(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+32)
O=aD
goto J
K:aH= *_i32(a,uint32(l0)+124)
if aH==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
v:y= *_i32(a,uint32(l0)+64)
S=R-y+4097
q=Fn4328(m,y,S)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto s
}
*_i32(a,uint32(l0)+72)=q+S
z=q+(x-y)
goto w
x: *_i32(a,uint32(k)+20)=A
*_i32(a,uint32(k)+16)=U
*_i32(a,uint32(k)+40)=2
aO=int32(*_u8(a,uint32(l0)+120))
if aO&16==0{goto L
}
B=k
M:aR=int32(*_u8(a,uint32(B)+44))
if aR&1!=0{goto N
}
V=B
O:aU= *_i32(a,uint32(l0)+12)
aV= *_i32(a,uint32(l0)+8)
f=m.T0[aV].(func(*base.Module,int32,int32,int32)int32)(m,l0,V,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+32)=f
if f==0{goto P
}
j=0
*_i64(a,uint32(f)+40)=j
*_i64(a,uint32(f)+32)=j
*_i64(a,uint32(f)+24)=j
*_i64(a,uint32(f)+16)=j
*_i64(a,uint32(f)+8)=j
*_i64(a,uint32(f))=j
aY= *_i32(a,uint32(l0)+32)
aZ= *_i32(a,uint32(aY)+4)
W=aZ
goto y
L:Fn4163(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+32)
B=aQ
goto M
N:Fn4164(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0)+32)
V=aT
goto O
P:aX= *_i32(a,uint32(l0)+124)
if aX==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
t:D= *_i32(a,uint32(l0)+64)
Y=X-D+4097
r=Fn4328(m,D,Y)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l0)+64)=r
if r==0{goto r
}
*_i32(a,uint32(l0)+72)=r+Y
E=r+(C-D)
goto u
}
func Fn4513(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,at,b,au,av,aw,A,B,t,C,d,u,D,ax,i,e int32
var f,E,F,G,ay,az,n,o,H,g,aA,I,J,K,L,N int32
var O,aB,P,aC,Q,j,aD,aE,v,R,S,p,w,k,T,aF int32
var c,U,aG,aH,aI,aJ,aK,V,aL,aM,aN,aO,aP,W,x,aQ int32
var X,aR,aS,Y,aT,Z,aU,aV,aW,aX,h,aY,aa,ab,ac,aZ int32
var a0,a1,a2,ad,a3,a4,a5,ae,a6,a7,a8,a9,af,ba,ag,q int32
var bb,ah,bc,r,bd,y,be,bf,bg,ai,bh,aj,bi,ak,z,bj int32
var al,bk,bl,bm,am,bn,bo,an,ao int32
var ap,aq,ar,s,as int64
l=0
at=m.G0
b=at-160
m.G0=b
*_i32(a,uint32(b)+156)=l
*_i32(a,uint32(b)+152)=l
au= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+44)=b+144
*_i32(a,uint32(b)+40)=b+152
*_i32(a,uint32(b)+36)=b+148
*_i32(a,uint32(b)+32)=b+156
av=Fn11538(m,au,9600334,b+32)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av== -1{goto d
}
A= *_i32(a,uint32(b)+152)
if A!=0{goto j
}
G= *(*int32)(unsafe.Add(a,_consts[26]))
ay= *_i32(a,uint32(G)+108)
az= *_i32(a,uint32(G)+104)
n=ay
o=az
e:H= *(*int32)(unsafe.Add(a,_consts[26]))
g= *_i32(a,uint32(H)+100)
if g!=0{goto k
}
N=H
l:O= *_i32(a,uint32(b)+156)
if O==0{j=N
goto h
}
aB= *_i32(a,uint32(b)+148)
P=Fn4502(m,O,aB,o,n)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(Q)+96)=P
if P!=0{j=Q
goto h
}
*_i32(a,uint32(l1)+8)=2
d:m.G0=b+160
return
a:return
j:B= *_i32(a,uint32(b)+144)
if B==0{goto m
}
t=A
C=B
d=l
u=27933704
n:D=int32(*_u8(a,uint32(t)))
switch D-98{case 0:goto o
case 1:goto p
case 2:goto q
default:case 5:goto r
case 7:goto s
case 8:e=27934020
f=d
goto b
case 10:goto t
case 11:goto u
case 12:goto v
case 14:goto w
case 16:goto x
case 17:goto y
case 19:goto z
case 22:goto A
case 24:goto B
}
*_i32(a,uint32(b)+16)=base.I32_extend8_s(D)
Fn13880(m,9030429,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
n=u
o=0
goto e
m:n=27933704
o=l
goto e
C:n=e
o=f
goto e
b:E=1
F=C-E
if F!=0{t=t+E
C=F
d=f
u=e
goto n
}
goto C
c:e=u
f=i
goto b
s:i=d|1
goto c
q:e=27933860
f=d
goto b
o:e=27933820
f=d
goto b
B:e=27934060
f=d
goto b
x:e=27933704
f=d
goto b
p:e=27933900
f=d
goto b
r:e=27933940
f=d
goto b
z:e=27933980
f=d
goto b
v:i=d|32
goto c
t:i=d|16
goto c
w:i=d|12
goto c
y:i=d|8
goto c
u:i=d|4
goto c
A:i=d|2
goto c
k:if g==0{goto D
}
aA= *_i32(a,uint32(g))
if 0<aA{goto E
}
F:K= *_i32(a,uint32(g)+16)
if K!=0{goto G
}
H:Fn38023(m,g)
a=m.M
D:L= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(L)+100)=0
N=L
goto l
E:I= *_i32(a,uint32(g)+8)
if I!=0{goto I
}
J:J= *_i32(a,uint32(g)+12)
if J!=0{goto K
}
L: *_i32(a,uint32(g))=0
goto F
I:Fn38023(m,I)
a=m.M
goto J
K:Fn38023(m,J)
a=m.M
goto L
G:Fn36221(m,K)
a=m.M
*_i32(a,uint32(g)+16)=0
goto H
h:aD=int32(*_u8(a,uint32(j)+80))
if aD==6{goto M
}
aS= *_i32(a,uint32(j)+96)
if aS!=0{goto N
}
O:Y=0
Fn13876(m,Y,9073827,Y)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto d
P:switch l2-1{case 0:goto Q
case 1:goto R
default:}
*_i32(a,uint32(l1)+8)=3
f:am= *(*int32)(unsafe.Add(a,_consts[26]))
bn= *_i32(a,uint32(am)+100)
bo= *_i32(a,uint32(bn)+12)
an= *_i32(a,uint32(bo))
if uint32(an)<uint32(v){goto S
}
ao=an
T: *_i32(a,uint32(am)+92)=ao
goto d
i:aX= *(*int32)(unsafe.Add(a,_consts[26]))
h= *_i32(a,uint32(aX)+100)
if h==0{goto U
}
aY= *_i32(a,uint32(h))
if 0<aY{goto V
}
W:ac= *_i32(a,uint32(h)+16)
if ac!=0{goto X
}
Y:Fn38023(m,h)
a=m.M
U:aZ= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(aZ)+100)=0
goto d
Z:if-2<x{goto P
}
Fn36266(m,b+48,x,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b))=b+48
Fn10898(m,0,2,8632518,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto i
N:Z=0
Fn13876(m,Z,9073851,Z)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto d
M:aE= *_i32(a,uint32(j)+96)
if aE==0{goto O
}
v= *_i32(a,uint32(j)+92)
R= *_i32(a,uint32(j)+72)
S=20
p=R+S
w= *_i32(a,uint32(R)+16)
k=Fn38022(m,S)
a=m.M
if k!=0{goto aa
}
ab:T= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(T)+100)=k
aF= *_i32(a,uint32(T)+96)
c=Fn38022(m,36)
a=m.M
if c!=0{goto ac
}
ad:V=0
*_i32(a,uint32(c)+12)=V
*_i32(a,uint32(c)+32)=V
*_i64(a,uint32(c)+24)=0
aL= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(c))=aL
aM= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(c)+4)=aM
aN= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(c)+8)=aN
aO= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(c)+16)=aO
aP= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(c)+20)=aP
aq= *(*int64)(unsafe.Add(a,_consts[32]))
if uint64(aq)<=4294967295{goto ae
}
af:W=w+p
ar= *(*int64)(unsafe.Add(a,_consts[33]))
if uint64(ar)<=4294967295{goto ag
}
ah:x=Fn36232(m,aF,p,W,p+v,W,k,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if c!=0{goto ai
}
aj:if x!= -1{goto Z
}
aR= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(aR)+92)=w
*_i32(a,uint32(l1)+8)=2
goto i
aa: *_i32(a,uint32(k)+16)=0
ap=0
*_i64(a,uint32(k)+8)=ap
*_i64(a,uint32(k))=ap
goto ab
ac:U=0
*_i32(a,uint32(c)+12)=U
*_i32(a,uint32(c)+32)=U
*_i64(a,uint32(c)+24)=0
aG= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(c))=aG
aH= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(c)+4)=aH
aI= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(c)+8)=aI
aJ= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(c)+16)=aJ
aK= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(c)+20)=aK
goto ad
ae: *_u32(a,uint32(c))=uint32(aq)
goto af
ag: *_u32(a,uint32(c)+4)=uint32(ar)
goto ah
ai:X= *_i32(a,uint32(c)+28)
if X!=0{goto ak
}
al:Fn38023(m,c)
a=m.M
goto aj
ak:Fn38023(m,X)
a=m.M
goto al
V:aa= *_i32(a,uint32(h)+8)
if aa!=0{goto am
}
an:ab= *_i32(a,uint32(h)+12)
if ab!=0{goto ao
}
ap: *_i32(a,uint32(h))=0
goto W
am:Fn38023(m,aa)
a=m.M
goto an
ao:Fn38023(m,ab)
a=m.M
goto ap
X:Fn36221(m,ac)
a=m.M
*_i32(a,uint32(h)+16)=0
goto Y
R:a8=Fn13254(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a8
af= *(*int32)(unsafe.Add(a,_consts[26]))
ba= *_i32(a,uint32(af)+100)
ag= *_i32(a,uint32(ba)+4)
if ag!=0{goto aq
}
ai=af
ar:bh= *_i32(a,uint32(ai)+96)
aj= *_i32(a,uint32(bh)+84)
if aj==0{goto as
}
bi= *_i32(a,uint32(aj)+8)
ak=bi
at:if ak<=0{goto f
}
*_i32(a,uint32(b)+48)=l1
z= *(*int32)(unsafe.Add(a,_consts[26]))
bj= *_i32(a,uint32(z)+100)
*_i32(a,uint32(b)+60)=bj
al= *_i32(a,uint32(z)+72)
*_i32(a,uint32(b)+52)=al+20
bk= *_i32(a,uint32(al)+16)
*_i32(a,uint32(b)+56)=bk
bl= *_i32(a,uint32(z)+96)
Fn36124(m,bl,b+48)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto f
Q:a0=Fn13254(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a0
a2= *(*int32)(unsafe.Add(a,_consts[26]))
ad= *_i32(a,uint32(a2)+100)
a3= *_i32(a,uint32(ad)+12)
a4= *_i32(a,uint32(a3))
a5= *_i32(a,uint32(ad)+8)
ae= *_i32(a,uint32(a5))
Fn11565(m,l1,base.I64_extend_i32_s(ae))
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn11565(m,l1,base.I64_extend_i32_s(a4-ae))
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto f
aq:q=0
s=0
au:bb= *(*int32)(unsafe.Add(a,_consts[26]))
ah= *_i32(a,uint32(bb)+100)
bc= *_i32(a,uint32(ah)+8)
r= *_i32(a,uint32(bc+q))
if r<0{goto g
}
bd= *_i32(a,uint32(ah)+12)
y= *_i32(a,uint32(bd+q))
if y<r{goto g
}
if uint32(w)<uint32(y){goto g
}
Fn11564(m,l1,s,r+p,y-r)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
av:as=s+1
if base.I64_extend_i32_u(ag)!=as{q=q+4
s=as
goto au
}
bg= *(*int32)(unsafe.Add(a,_consts[26]))
ai=bg
goto ar
g:Fn11560(m,l1,s,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto av
as:ak=0
goto at
S:ao=v+1
goto T
}
func Fn4596(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var k,l,A,B,C,D,E,F,s,al,am,G,H,I,J,t int32
var g,f,h,a,an,ao,ap,aq,ar,as,K,p,L,at,u,v int32
var N,O,P,Q,d,e,au,c,R,S,T,U,V,W,w,av int32
var aw,X,Y,Z,x,aa,ax,ay,y,q,r,ab,ac,ad,ae,af int32
var ag,z,az,aA,ah,ai,i,j,aj,ak,n,o int32
k= *(*int32)(unsafe.Add(b,uint32(l2)+4))
l= *(*int32)(unsafe.Add(b,uint32(l2)))
if uint32(k-l)<uint32(l1){goto i
}
if l1==0{n=k
o=l
goto e
}
I=k
J=l
j:t=l0
g=I
f=J
h=l1+1
k:a= *(*int32)(unsafe.Add(b,uint32(t)))
if uint32(a)<=1105{goto l
}
if uint32(a+-8192)<=1602{goto m
}
if uint32(a-12032)<=1237{goto n
}
if uint32(a-19712)<=21156{goto o
}
if uint32(a-64000)<=13{goto p
}
if uint32(a-65024)<=485{goto q
}
if 6216<uint32(a-57344){d=0
goto d
}
if uint32(a)<58129{p=0
goto h
}
if uint32(a)<61112{p=1
goto h
}
if uint32(a)<63153{p=2
goto h
}
if 63246<uint32(a){goto r
}
K=3
s:p=K
h:L=p<<3
at=int32(*(*uint16)(unsafe.Add(b,uint32(L)+uint32(_consts[34]))))
u=a-at
v=int32(*(*uint16)(unsafe.Add(b,uint32(L)+uint32(_consts[35]))))
if v&255==64{goto t
}
e=u+v
c:if e==0{goto u
}
if 128<uint32(e){c=e
goto a
}
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(e)
i=g
j=f+1
f:aj=1
ak=h-aj
if ak!=aj{t=t+4
g=i
f=j
h=ak
goto k
}
n=i
o=j
e: *(*int32)(unsafe.Add(b,uint32(l2)+4))=n
*(*int32)(unsafe.Add(b,uint32(l2)))=o
return
i:A= *(*int32)(unsafe.Add(b,uint32(l2)+24))
B=1
C=k-A-20
D=int32(uint32(C)>>(uint(B)%32))
if uint32(l1)<uint32(D){goto v
}
E=l1
w:F=E+C
s=Fn11479(m,A,B,F,21)
b=m.M
al=m.ExcPending
if al!=0{goto g
}
if s==0{n=k
o=l
goto e
}
am= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=s
G=20
H=s+G
I=F+H
J=l-am+H-G
goto j
v:E=D
goto w
g:return
b: *(*int32)(unsafe.Add(b,uint32(l2)+4))=g
*(*int32)(unsafe.Add(b,uint32(l2)))=f
Fn4757(m,a,3359,l2)
b=m.M
ay=m.ExcPending
if ay!=0{goto g
}
y=h-2
q= *(*int32)(unsafe.Add(b,uint32(l2)+4))
r= *(*int32)(unsafe.Add(b,uint32(l2)))
if uint32(y)<=uint32(q-r){i=q
j=r
goto f
}
ab= *(*int32)(unsafe.Add(b,uint32(l2)+24))
ac=1
ad=q-ab-20
ae=int32(uint32(ad)>>(uint(ac)%32))
if uint32(y)<uint32(ae){goto x
}
af=y
y:ag=af+ad
z=Fn11479(m,ab,ac,ag,21)
b=m.M
az=m.ExcPending
if az!=0{goto g
}
if z==0{n=q
o=r
goto e
}
aA= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=z
ah=20
ai=z+ah
i=ai+ag
j=ai+(r-aA)-ah
goto f
a:if uint32(g-f)<uint32(h){goto z
}
Z=g
x=f
A:aa=8
ax=c<<(uint(aa)%32)|int32(uint32(c&65280)>>(uint(aa)%32))
*(*uint16)(unsafe.Add(b,uint32(x)))=uint16(ax)
i=Z
j=x+2
goto f
B:c=41285
goto a
d:if uint32(a-162)<2{goto b
}
if a==1025{goto b
}
if uint32(a-1044)<9{goto b
}
if uint32(a-1059)<45{goto b
}
if a<=8253{goto C
}
if a==8254{goto b
}
if a==8764{goto b
}
D:if uint32(a-9312)<30{goto b
}
if a==9737{goto b
}
if a==9793{goto b
}
if a==12293{goto b
}
if a==65380{goto b
}
if uint32(a-12330)<214{goto b
}
if a<=65127{goto E
}
if a<=65373{goto F
}
switch a-65504{case 0:goto G
case 1:goto H
case 2:e=d
goto c
case 3:goto I
default:}
if a!=65374{e=d
goto c
}
c=41443
goto a
l:an=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[36]))))
d=an
goto d
m:ao=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[37]))))
d=ao
goto d
n:ap=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[38]))))
d=ap
goto d
o:aq=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[39]))))
d=aq
goto d
p:ar=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[40]))))
d=ar
goto d
q:as=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[41]))))
d=as
goto d
r:K=4
goto s
t:N=157
O=base.I32_div_s(u,N)
P=u-O*N
if 62<P{goto J
}
Q=64
K:e=(v+O<<8)&-256|(Q+P)
goto c
J:Q=98
goto K
C:if a==1105{goto b
}
if a==8226{goto b
}
goto D
L:c=41470
goto a
I:c=41411
goto a
H:c=41543
goto a
G:c=41542
goto a
M:c=41538
goto a
N:c=41306
goto a
O:c=41459
goto a
P:c=41458
goto a
E:if a<=8852{goto Q
}
switch a-8853{case 0:goto P
case 1,2,3:e=d
goto c
case 4:goto O
default:}
if a==9588{goto N
}
if a!=65105{e=d
goto c
}
c=41294
goto a
Q:if a<=8230{goto R
}
if a==8231{goto B
}
if a!=8725{e=d
goto c
}
c=41537
goto a
R:if a==175{c=41410
goto a
}
if a!=717{e=d
goto c
}
c=41413
goto a
F:if a==65128{goto M
}
if a==65295{goto L
}
if a!=65340{e=d
goto c
}
c=41536
goto a
u:if a!=0{goto b
}
au=0
*(*uint8)(unsafe.Add(b,uint32(f)))=uint8(au)
i=g
j=f+1
goto f
z:R= *(*int32)(unsafe.Add(b,uint32(l2)+24))
S=1
T=g-R-20
U=int32(uint32(T)>>(uint(S)%32))
if uint32(h)<uint32(U){goto S
}
V=h
T:W=V+T
w=Fn11479(m,R,S,W,21)
b=m.M
av=m.ExcPending
if av!=0{goto g
}
if w==0{n=g
o=f
goto e
}
aw= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=w
X=20
Y=w+X
Z=Y+W
x=Y+(f-aw)-X
goto A
S:V=U
goto T
x:af=ae
goto y
}
func Fn4726(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,T,U,h,n,V,W,X,Y,o,Z,p,aa,ab,ac,ad int32
var q,ae,af,ag,ah,b,r,s,ai,aj,t,ak,al,am,u,an int32
var i,v,f,j,w,x,ao,ap,aq,ar,y,as,at,au,av,z int32
var A,aw,ax,B,ay,az,aA,aB,k,C,g,l,D,E,aC,aD int32
var aE,aF,F,aG,aH,aI,aJ,G,H,aK,aL,I,aM,aN,aO,J int32
var e,K,L,aP,aQ,aR,aS,N,aT,aU,aV,aW,O,P,Q,aX int32
var aY,R,aZ,a0,c,d,a1 int32
S=m.G0
T=m.G4
if S-T<65536{goto h
}
U=m.G0
m.G0=U-32
h= *_i32(a,uint32(l1)+28)
if h!=0{goto i
}
if l0==38{goto j
}
r= *_i32(a,uint32(l1)+24)
s= *_i32(a,uint32(l1)+16)
if uint32(l0-32)<=94{goto k
}
t= -1
ak=m.T0[s].(func(*base.Module,int32,int32)int32)(m,t,r)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if 0<=ak{goto a
}
c=t
c:d=c
d:a1=m.G0
m.G0=a1+32
return d
h:base.Wasm_trap_unreachable()
for{}
a:c=0
goto c
l: *_i32(a,uint32(l1)+28)=2
J= *_i32(a,uint32(l1)+32)
e=J&65535|b
K=e& -1024
if K!=56320{goto m
}
L=J&268369920
if L!=0{goto n
}
N= -1
aT= *_i32(a,uint32(l1)+24)
aU= *_i32(a,uint32(l1)+16)
aV=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,N,aT)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if 0<=aV{goto a
}
c=N
goto c
o: *_i32(a,uint32(l1)+28)=9
aO= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=aO|b<<6
goto a
p: *_i32(a,uint32(l1)+28)=8
k= *_i32(a,uint32(l1)+32)
C=k&65535
g=C|int32(uint32(b)>>4)
l=b<<12&61440
D=k&64512
if D!=56320{goto q
}
E=k&268369920
if E!=0{goto r
}
F= -1
aG= *_i32(a,uint32(l1)+24)
aH= *_i32(a,uint32(l1)+16)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,F,aG)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if 0<=aI{goto a
}
c=F
goto c
s: *_i32(a,uint32(l1)+28)=7
aB= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=aB|b<<2
goto a
t: *_i32(a,uint32(l1)+28)=6
aA= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=aA|b<<8
goto a
u: *_i32(a,uint32(l1)+28)=5
i= *_i32(a,uint32(l1)+32)
v=i&65535
f=v|int32(uint32(b)>>2)
j=b<<14&49152
w=i&64512
if w!=56320{goto v
}
x=i&268369920
if x!=0{goto w
}
y= -1
as= *_i32(a,uint32(l1)+24)
at= *_i32(a,uint32(l1)+16)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,y,as)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if 0<=au{goto a
}
c=y
goto c
x:u=4
*_i32(a,uint32(l1)+28)=u
an= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=an|b<<(uint(u)%32)
goto a
y: *_i32(a,uint32(l1)+28)=3
am= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=am|b<<10
goto a
i:n=l0-65
if uint32(n)<26{b=n
goto e
}
if uint32(l0-97)<=25{goto z
}
if uint32(l0-48)<=9{goto A
}
switch l0-43{case 0:b=62
goto e
case 1:goto B
case 2:goto C
default:}
*_i64(a,uint32(l1)+28)=0
q= -1
ae= *_i32(a,uint32(l1)+24)
af= *_i32(a,uint32(l1)+16)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,q,ae)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if 0<=ag{goto a
}
c=q
goto c
e:switch h-3{case 0:goto x
case 1:goto u
case 2:goto t
case 3:goto s
case 4:goto p
case 5:goto o
case 6:goto l
default:goto y
}
z:b=l0-71
goto e
A:b=l0+4
goto e
B:b=63
goto e
C:if h==1{goto D
}
o=0
*_i32(a,uint32(l1)+28)=o
Z= *_i32(a,uint32(l1)+32)
if Z==o{goto a
}
*_i32(a,uint32(l1)+32)=0
p= -1
aa= *_i32(a,uint32(l1)+24)
ab= *_i32(a,uint32(l1)+16)
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,p,aa)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if 0<=ac{goto a
}
c=p
goto c
D: *_i64(a,uint32(l1)+28)=0
V= *_i32(a,uint32(l1)+24)
W= *_i32(a,uint32(l1)+16)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,38,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if 0<=X{goto a
}
d= -1
goto d
b:return 0
j: *_i32(a,uint32(l1)+28)=1
goto a
k:ai=m.T0[s].(func(*base.Module,int32,int32)int32)(m,l0,r)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if 0<=ai{goto a
}
d= -1
goto d
E: *_i32(a,uint32(l1)+32)=j
z= *_i32(a,uint32(l1)+24)
A= *_i32(a,uint32(l1)+16)
if f==38{goto f
}
if uint32(v)<32{goto f
}
if uint32(f)<127{goto F
}
f:aw=m.T0[A].(func(*base.Module,int32,int32)int32)(m,f,z)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if 0<=aw{goto a
}
d= -1
goto d
v:if w!=55296{goto E
}
*_i32(a,uint32(l1)+32)=f<<16&67043328|j+4194304
goto a
w: *_i32(a,uint32(l1)+32)=j
ao= *_i32(a,uint32(l1)+24)
ap= *_i32(a,uint32(l1)+16)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,f&1023|int32(uint32(x)>>6),ao)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if 0<=aq{goto a
}
d= -1
goto d
F:B= -1
ay=m.T0[A].(func(*base.Module,int32,int32)int32)(m,B,z)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if 0<=ay{goto a
}
c=B
goto c
G: *_i32(a,uint32(l1)+32)=l
G= *_i32(a,uint32(l1)+24)
H= *_i32(a,uint32(l1)+16)
if g==38{goto g
}
if uint32(C)<32{goto g
}
if uint32(g)<127{goto H
}
g:aK=m.T0[H].(func(*base.Module,int32,int32)int32)(m,g,G)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if 0<=aK{goto a
}
d= -1
goto d
q:if D!=55296{goto G
}
*_i32(a,uint32(l1)+32)=g<<16&67043328|l+4194304
goto a
r: *_i32(a,uint32(l1)+32)=l
aC= *_i32(a,uint32(l1)+24)
aD= *_i32(a,uint32(l1)+16)
aE=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,g&1023|int32(uint32(E)>>6),aC)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if 0<=aE{goto a
}
d= -1
goto d
H:I= -1
aM=m.T0[H].(func(*base.Module,int32,int32)int32)(m,I,G)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if 0<=aM{goto a
}
c=I
goto c
I:O=0
*_i32(a,uint32(l1)+32)=O
P= *_i32(a,uint32(l1)+24)
Q= *_i32(a,uint32(l1)+16)
if base.B2i32(e!=38)&base.B2i32(4294967200<uint32(e-127))==O{goto J
}
R= -1
aZ=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,R,P)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if aZ<0{c=R
goto c
}
goto a
m:if K!=55296{goto I
}
*_i32(a,uint32(l1)+32)=e<<16&67043328+4194304
goto a
n: *_i32(a,uint32(l1)+32)=0
aP= *_i32(a,uint32(l1)+24)
aQ= *_i32(a,uint32(l1)+16)
aR=m.T0[aQ].(func(*base.Module,int32,int32)int32)(m,e&1023|int32(uint32(L)>>6),aP)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if 0<=aR{goto a
}
d= -1
goto d
J:aX=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,e,P)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if 0<=aX{goto a
}
d= -1
goto d
}
func Fn7517(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,bQ,g,aR,C,bR,W,bS,aS,aT,h,aU,X,D,aV,c int32
var aW,aX,Y,bT,bU,aY,E,bV,aZ,a0,Z,bW,a1,a2,bX,bY int32
var bZ,n,o,aa,a3,a4,a5,a6,a7,ab,b0,b1,b2,b3,ac,b4 int32
var a8,a9,ad,ba,bb,ae,bc,b5,b6,bd,b7,b8,F,b9,be,p int32
var af,ag,bf,f,ah,ca,ai,aj,ak,bg,cb,bh,q,al,cc,am int32
var an,ao,bi,cd,bj,r,G,ce,ap,cf,bk,aq,H,ar,as,bl int32
var cg,bm,s,bn,ch,bo,bp,at,ci,bq,cj,au,j,ck,I,cl int32
var av,cm,br,aw,J,ax,ay,bs,cn,bt,t,az,aA,aB,bu,co int32
var bv,u,bw,cp,cq,cr,v,cs,i,ct,K,cu,aC,cv,bx,cw int32
var by,cx,cy,cz,cA,cB,bz,aD,L,bA,w,N,cC,cD,x,cE int32
var bB,aE,aF,bC,cF,bD,O,y,k,aG,cG,aH,aI,aJ,bE,cH int32
var bF,z,P,cI,aK,cJ,bG,aL,Q,aM,aN,bH,cK,bI,A,R int32
var bJ,S,aO,bK,B,cL,bL,aP,aQ,bM,cM,bN,T,b,cN,bO int32
var cO,U int32
var V,e,l,bP,cP,cQ int64
d=0
bQ=m.G0
g=bQ-16
m.G0=g
aR=int32(*_u8(a,uint32(l1)+8))
switch aR-4{case 0,2:h=l1
aU=aR
X=l1+8
D=d
aV=d
goto G
default:}
C=Fn13649(m,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
if C==0{goto H
}
*_i32(a,uint32(g))=C
W=6
bS= *_i32(a,uint32(C)+4)
aS=int32(uint32(bS&64)>>(uint(W)%32))
if aS!=0{goto I
}
aT=262
J: *_i32(a,uint32(g)+8)=aT
h=g
aU=W
X=g+8
D=C
aV=aS
G:c=l0-72
aW= *_i32(a,uint32(c))
if aW!=0{goto K
}
L:Y=0
Fn13876(m,Y,9022258,Y)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
bU=int32(*_u8(a,uint32(X)))
aY=bU
E=Y
M:if aY&255!=4{n=l3
o=E
goto m
}
bV= *_i32(a,uint32(l0-44))
switch bV-2{case 0:goto N
case 1:n=l3
o=E
goto m
default:a1=E
}
O:n=0
o=a1
m:aa=l0-56
a3=1
a4=l0-44
a5= *_i32(a,uint32(a4))
switch a5{case 0:F=o
goto v
default:case 2:a8=n
a9=0
ad=o
ba=a3
goto w
case 3:goto P
}
bb= *_i32(a,uint32(c))
if bb!=0{goto Q
}
R:bc=0
Fn13876(m,bc,9022258,bc)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
b=d
a:if aV|base.B2i32(h!=g)!=0{U=b
goto n
}
cN= *_i32(a,uint32(D))
bO=cN-1
*_i32(a,uint32(D))=bO
if bO!=0{U=b
goto n
}
Fn11415(m,D)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
U=b
n:m.G0=g+16
return U
b:return 0
H:U=d
goto n
I:aT=W
goto J
K:aX= *_i32(a,uint32(aW))
if aX!=0{aY=aU
E=aX
goto M
}
goto L
S:a2=0
bX= *_i32(a,uint32(a0)+12)
bY=Fn7461(m,c,bX,a2)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
n=a2
o=bY
goto m
N:aZ= *_i32(a,uint32(c))
if aZ!=0{goto T
}
U:Z=0
Fn13876(m,Z,9022258,Z)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
a1=Z
goto O
T:a0= *_i32(a,uint32(aZ))
if a0!=0{goto S
}
goto U
x:bf=int32(*_u8(a,uint32(X)))
if be==1{goto V
}
if bf&255==4{goto W
}
bq= *_i32(a,uint32(af)+12)
if bq==0{b=d
goto a
}
cj= *_i32(a,uint32(h))
au=cj+20
j=bq
X:ck= *_i32(a,uint32(j)+4)
if ck!=1{goto o
}
I= *_i32(a,uint32(j)+36)
cl= *_i32(a,uint32(l0-48))
av= *_i32(a,uint32(l0-52))
if av==0{goto Y
}
if I==0{goto o
}
Z:if cl!=0{goto aa
}
br=8
ab:aw= *_i32(a,uint32(I+br))
if av!=0{goto ac
}
J=0
ad:if aw==J{goto ae
}
if aw==0{goto af
}
if J==0{goto ag
}
ax=aw
ay=J
ah:bs=int32(*_u8(a,uint32(ax)))
cn=int32(*_u8(a,uint32(ay)))
if bs!=cn{goto ai
}
bt=1
if bs!=0{ax=ax+bt
ay=ay+bt
goto ah
}
t=1
e:if t==0{goto o
}
y:az= *_i32(a,uint32(j)+8)
if az==au{goto aj
}
if az==0{goto ak
}
if au==0{goto al
}
aA=az
aB=au
am:bu=int32(*_u8(a,uint32(aA)))
co=int32(*_u8(a,uint32(aB)))
if bu!=co{goto an
}
bv=1
if bu!=0{aA=aA+bv
aB=aB+bv
goto am
}
u=1
f:if u!=0{bA=j
goto z
}
o:bw= *_i32(a,uint32(j)+24)
if bw!=0{j=bw
goto X
}
b=0
goto a
v:if F==0{b=d
goto a
}
b9= *_i32(a,uint32(F)+44)
be=n
p=b9
af=F
ag=a3
goto x
w:if ad!=0{be=a8
p=a9
af=ad
ag=ba
goto x
}
b=d
goto a
P:a6= *_i32(a,uint32(c))
if a6!=0{goto ao
}
ap:ab=0
Fn13876(m,ab,9022258,ab)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
ac=ab
aq:b4= *_i32(a,uint32(aa))
a8=1
a9=ac
ad=ac
ba=base.B2i32(b4==0)
goto w
ar:b1= *_i32(a,uint32(a7)+44)
b2=Fn7461(m,c,b1,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
ac=b2
goto aq
ao:a7= *_i32(a,uint32(a6))
if a7!=0{goto ar
}
goto ap
as:if a5==1{goto at
}
bd=ae
au:b7=Fn7461(m,c,bd,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
F=b7
goto v
Q:ae= *_i32(a,uint32(bb))
if ae!=0{goto as
}
goto R
at:b6= *_i32(a,uint32(ae)+12)
bd=b6
goto au
c:b=0
goto a
g:aO=1
if l2!=aO{b=aO
goto a
}
bK= *_i32(a,uint32(S)+12)
if bK==0{goto c
}
B= *_i32(a,uint32(bK)+40)
if B==0{goto c
}
cL=int32(*_u8(a,uint32(B)))
if cL==0{goto c
}
bL=9436744
if B==bL{goto av
}
if B==0{goto aw
}
aP=B
aQ=bL
ax:bM=int32(*_u8(a,uint32(aP)))
cM=int32(*_u8(a,uint32(aQ)))
if bM!=cM{goto ay
}
bN=1
if bM!=0{aP=aP+bN
aQ=aQ+bN
goto ax
}
T=1
p:if T==0{b=aO
goto a
}
goto c
az:if p==0{b=d
goto a
}
y=p
k=0
aA:bP=base.I64_extend_i32_s(k)
cP= *_i64(a,uint32(h))
if cP<bP{b=d
goto a
}
if ag==0{goto aB
}
aC:P= *_i32(a,uint32(y)+36)
cI= *_i32(a,uint32(l0-48))
aK= *_i32(a,uint32(l0-52))
if aK==0{goto aD
}
if P==0{R=k
goto q
}
aE:if cI!=0{goto aF
}
bG=8
aG:aL= *_i32(a,uint32(P+bG))
if aK!=0{goto aH
}
Q=0
aI:if aL==Q{goto aJ
}
if aL==0{goto aK
}
if Q==0{goto aL
}
aM=aL
aN=Q
aM:bH=int32(*_u8(a,uint32(aM)))
cK=int32(*_u8(a,uint32(aN)))
if bH!=cK{goto aN
}
bI=1
if bH!=0{aM=aM+bI
aN=aN+bI
goto aM
}
A=1
h:if A==0{R=k
goto q
}
A:cQ= *_i64(a,uint32(h))
if cQ==bP{S=y
goto g
}
R=k+1
q:bJ= *_i32(a,uint32(y)+24)
if bJ!=0{y=bJ
k=R
goto aA
}
b=d
goto a
V:if bf&255==4{goto az
}
if p==0{b=d
goto a
}
f=p
aO:if ag==0{goto aP
}
aQ:al= *_i32(a,uint32(f)+8)
cc= *_i32(a,uint32(h))
am=cc+20
if al==am{goto aR
}
if al==0{goto aS
}
if am==0{goto aT
}
an=al
ao=am
aU:bi=int32(*_u8(a,uint32(an)))
cd=int32(*_u8(a,uint32(ao)))
if bi!=cd{goto aV
}
bj=1
if bi!=0{an=an+bj
ao=ao+bj
goto aU
}
r=1
i:if r==0{goto r
}
G= *_i32(a,uint32(f)+36)
ce= *_i32(a,uint32(l0-48))
ap= *_i32(a,uint32(l0-52))
if ap==0{goto aW
}
if G==0{goto r
}
aX:if ce!=0{goto aY
}
bk=8
aZ:aq= *_i32(a,uint32(G+bk))
if ap!=0{goto a0
}
H=0
a1:if aq==H{goto a2
}
if aq==0{goto a3
}
if H==0{goto a4
}
ar=aq
as=H
a5:bl=int32(*_u8(a,uint32(ar)))
cg=int32(*_u8(a,uint32(as)))
if bl!=cg{goto a6
}
bm=1
if bl!=0{ar=ar+bm
as=as+bm
goto a5
}
s=1
j:if s!=0{S=f
goto g
}
r:bn= *_i32(a,uint32(f)+24)
if bn!=0{f=bn
goto aO
}
b=0
goto a
aP:ah= *_i32(a,uint32(f)+8)
ca= *_i32(a,uint32(aa))
ai=ca+20
if ah==ai{goto a7
}
if ah==0{goto a8
}
if ai==0{goto a9
}
aj=ah
ak=ai
ba:bg=int32(*_u8(a,uint32(aj)))
cb=int32(*_u8(a,uint32(ak)))
if bg!=cb{goto bb
}
bh=1
if bg!=0{aj=aj+bh
ak=ak+bh
goto ba
}
q=1
k:if q==0{goto r
}
goto aQ
a7:q=1
goto k
a8:q=0
goto k
a9:q=0
goto k
bb:q=0
goto k
aR:r=1
goto i
aS:r=0
goto i
aT:r=0
goto i
aV:r=0
goto i
aW:if G==0{S=f
goto g
}
cf= *_i32(a,uint32(G)+12)
if cf!=0{goto aX
}
S=f
goto g
aY:bk=12
goto aZ
a0:H=ap+20
goto a1
a2:s=1
goto j
a3:s=0
goto j
a4:s=0
goto j
a6:s=0
goto j
z:w=1
if l2!=w{b=w
goto a
}
N= *_i32(a,uint32(bA)+12)
if N==0{goto c
}
cC= *_i32(a,uint32(N)+4)
if cC!=3{b=w
goto a
}
cD= *_i32(a,uint32(N)+24)
if cD!=0{b=w
goto a
}
x= *_i32(a,uint32(N)+40)
if x==0{goto c
}
cE=int32(*_u8(a,uint32(x)))
if cE==0{goto c
}
bB=9436744
if x==bB{goto bc
}
if x==0{goto bd
}
aE=x
aF=bB
be:bC=int32(*_u8(a,uint32(aE)))
cF=int32(*_u8(a,uint32(aF)))
if bC!=cF{goto bf
}
bD=1
if bC!=0{aE=aE+bD
aF=aF+bD
goto be
}
O=1
s:if O!=0{goto c
}
b=w
goto a
t:V= *_i64(a,uint32(h))
cs= *_i32(a,uint32(c)+28)
if cs!=0{goto bg
}
if V!=0{L=0
goto B
}
L=v
B:if L==0{b=d
goto a
}
bA=L
goto z
bh:cp= *_i32(a,uint32(bp)+12)
cq=Fn7461(m,c,cp,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
v=cq
goto t
W:ch= *_i32(a,uint32(a4))
if ch!=2{v=af
goto t
}
bo= *_i32(a,uint32(c))
if bo!=0{goto bi
}
bj:at=0
Fn13876(m,at,9022258,at)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
v=at
goto t
bi:bp= *_i32(a,uint32(bo))
if bp!=0{goto bh
}
goto bj
Y:if I==0{goto y
}
cm= *_i32(a,uint32(I)+12)
if cm!=0{goto Z
}
goto y
aa:br=12
goto ab
ac:J=av+20
goto ad
ae:t=1
goto e
af:t=0
goto e
ag:t=0
goto e
ai:t=0
goto e
aj:u=1
goto f
ak:u=0
goto f
al:u=0
goto f
an:u=0
goto f
u:L=aD
goto B
C:aD=0
goto u
bk:i=v
e=0
bl:if V<0{goto D
}
if e<=V{goto D
}
aD=i
goto u
bg:if v!=0{goto bk
}
goto C
D:ct= *_i32(a,uint32(i)+4)
if ct!=1{l=e
goto d
}
K= *_i32(a,uint32(i)+36)
cu= *_i32(a,uint32(c)+24)
aC= *_i32(a,uint32(c)+20)
if aC==0{goto bm
}
if K==0{l=e
goto d
}
bn:if cu!=0{goto bo
}
bx=8
bp:cw= *_i32(a,uint32(K+bx))
if aC!=0{goto bq
}
by=0
br:cx=Fn15581(m,cw,by)
a=m.M
if cx==0{l=e
goto d
}
E:cy= *_i32(a,uint32(c)+28)
switch cy-1{case 0:goto bs
case 1:goto F
default:l=e
}
d:bz= *_i32(a,uint32(i)+24)
if bz!=0{i=bz
e=l
goto bl
}
goto C
bm:if K==0{goto E
}
cv= *_i32(a,uint32(K)+12)
if cv!=0{goto bn
}
goto E
bo:bx=12
goto bp
bq:by=aC+20
goto br
F:if V==e{goto bt
}
l=e+1
goto d
bs:cz= *_i32(a,uint32(i)+8)
cA= *_i32(a,uint32(c)+16)
cB=Fn15581(m,cz,cA+20)
a=m.M
if cB==0{l=e
goto d
}
goto F
bt:aD=i
goto u
bc:O=1
goto s
bd:O=0
goto s
bf:O=0
goto s
aB:aG= *_i32(a,uint32(y)+8)
cG= *_i32(a,uint32(aa))
aH=cG+20
if aG==aH{goto bu
}
if aG==0{goto bv
}
if aH==0{goto bw
}
aI=aG
aJ=aH
bx:bE=int32(*_u8(a,uint32(aI)))
cH=int32(*_u8(a,uint32(aJ)))
if bE!=cH{goto by
}
bF=1
if bE!=0{aI=aI+bF
aJ=aJ+bF
goto bx
}
z=1
l:if z==0{R=k
goto q
}
goto aC
bu:z=1
goto l
bv:z=0
goto l
bw:z=0
goto l
by:z=0
goto l
aD:if P==0{goto A
}
cJ= *_i32(a,uint32(P)+12)
if cJ!=0{goto aE
}
goto A
aF:bG=12
goto aG
aH:Q=aK+20
goto aI
aJ:A=1
goto h
aK:A=0
goto h
aL:A=0
goto h
aN:A=0
goto h
av:T=1
goto p
aw:T=0
goto p
ay:T=0
goto p
}
func Fn7518(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aD,bz,f,aE,y,bA,N,bB,aF,aG,g,aH,O,z,aI,b int32
var aJ,aK,P,bC,bD,aL,A,bE,aM,aN,Q,bF,aO,aP,bG,bH int32
var bI,n,o,R,aQ,aR,aS,aT,aU,S,bJ,bK,bL,bM,T,bN int32
var aV,aW,U,aX,aY,V,aZ,bO,bP,a0,bQ,bR,B,bS,a1,p int32
var C,W,a2,a3,a4,X,bT,a5,a6,d,a7,Y,bU,Z,aa,ab int32
var a8,bV,a9,q,ac,bW,ad,ae,af,ba,bX,bb,r,D,bY,ag int32
var bZ,bc,ah,E,ai,aj,bd,b0,be,s,b1,b2,b3,b4,bf,bg int32
var ak,b5,b6,b7,b8,t,b9,h,ca,F,cb,al,cc,bh,cd,bi int32
var ce,cf,cg,ch,ci,bj,am,j,cj,ck,cl,bk,e,bl,cm,an int32
var cn,ao,ap,aq,bm,co,bn,u,G,cp,ar,cq,bo,as,H,at int32
var au,bp,cr,bq,v,cs,ct,cu,k,i,av,cv,aw,ax,ay,br int32
var cw,bs,w,I,cx,az,cy,bt,aA,J,aB,aC,bu,cz,bv,x int32
var cA,cB,cC,K,bw,cD,bx,cE int32
var L,c,l,by,cF,cG int64
aD=0
bz=m.G0
f=bz-16
m.G0=f
aE=int32(*_u8(a,uint32(l1)+8))
switch aE-4{case 0,2:g=l1
aH=aE
O=l1+8
z=aD
aI=aD
goto D
default:}
y=Fn13649(m,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if y==0{goto n
}
*_i32(a,uint32(f))=y
N=6
bB= *_i32(a,uint32(y)+4)
aF=int32(uint32(bB&64)>>(uint(N)%32))
if aF!=0{goto E
}
aG=262
F: *_i32(a,uint32(f)+8)=aG
g=f
aH=N
O=f+8
z=y
aI=aF
D:b=l0-72
aJ= *_i32(a,uint32(b))
if aJ!=0{goto G
}
H:P=0
Fn13876(m,P,9022258,P)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=int32(*_u8(a,uint32(O)))
aL=bD
A=P
I:if aL&255!=4{n=l2
o=A
goto o
}
bE= *_i32(a,uint32(l0-44))
switch bE-2{case 0:goto J
case 1:n=l2
o=A
goto o
default:aO=A
}
K:n=0
o=aO
o:R=l0-56
aQ=1
aR=l0-44
aS= *_i32(a,uint32(aR))
switch aS{case 0:B=o
goto r
default:case 2:aV=n
aW=0
U=o
aX=aQ
goto s
case 3:goto L
}
aY= *_i32(a,uint32(b))
if aY!=0{goto M
}
N:aZ=0
Fn13876(m,aZ,9022258,aZ)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
b:if aI|base.B2i32(g!=f)!=0{goto n
}
cD= *_i32(a,uint32(z))
bx=cD-1
*_i32(a,uint32(z))=bx
if bx!=0{goto n
}
Fn11415(m,z)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
n:m.G0=f+16
return
a:return
E:aG=N
goto F
G:aK= *_i32(a,uint32(aJ))
if aK!=0{aL=aH
A=aK
goto I
}
goto H
O:aP=0
bG= *_i32(a,uint32(aN)+12)
bH=Fn7461(m,b,bG,aP)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
n=aP
o=bH
goto o
J:aM= *_i32(a,uint32(b))
if aM!=0{goto P
}
Q:Q=0
Fn13876(m,Q,9022258,Q)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aO=Q
goto K
P:aN= *_i32(a,uint32(aM))
if aN!=0{goto O
}
goto Q
t:a2= *_i32(a,uint32(C)+32)
if a2==0{goto c
}
a3= *_i32(a,uint32(a2))
if a3==0{goto c
}
a4= *_i32(a,uint32(a3)+8)
if a4==0{goto c
}
X= *_i32(a,uint32(a4)+4)
if X==0{goto c
}
bT= *_i32(a,uint32(X)+8)
a5=bT+1
if a5==0{goto c
}
*_i32(a,uint32(X)+8)=a5
c:a6=int32(*_u8(a,uint32(O)))
if a1==1{goto R
}
if a6&255==4{goto S
}
bk= *_i32(a,uint32(C)+12)
if bk==0{goto b
}
e=bk
T:bl= *_i32(a,uint32(e)+24)
cm= *_i32(a,uint32(e)+4)
if cm==3{goto d
}
an= *_i32(a,uint32(e)+8)
cn= *_i32(a,uint32(g))
ao=cn+20
if an==ao{goto U
}
if an==0{goto V
}
if ao==0{goto W
}
ap=an
aq=ao
X:bm=int32(*_u8(a,uint32(ap)))
co=int32(*_u8(a,uint32(aq)))
if bm!=co{goto Y
}
bn=1
if bm!=0{ap=ap+bn
aq=aq+bn
goto X
}
u=1
f:if u==0{goto d
}
G= *_i32(a,uint32(e)+36)
cp= *_i32(a,uint32(l0-48))
ar= *_i32(a,uint32(l0-52))
if ar==0{goto Z
}
if G==0{goto d
}
aa:if cp!=0{goto ab
}
bo=8
ac:as= *_i32(a,uint32(G+bo))
if ar!=0{goto ad
}
H=0
ae:if as==H{goto af
}
if as==0{goto ag
}
if H==0{goto ah
}
at=as
au=H
ai:bp=int32(*_u8(a,uint32(at)))
cr=int32(*_u8(a,uint32(au)))
if bp!=cr{goto aj
}
bq=1
if bp!=0{at=at+bq
au=au+bq
goto ai
}
v=1
g:if v==0{goto d
}
u:Fn15401(m,e)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(e))
if ct!=0{goto d
}
Fn447(m,e)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
d:if bl!=0{e=bl
goto T
}
goto b
r:if B==0{goto b
}
bS= *_i32(a,uint32(B)+44)
a1=n
p=bS
C=B
W=aQ
goto t
s:if U!=0{a1=aV
p=aW
C=U
W=aX
goto t
}
goto b
L:aT= *_i32(a,uint32(b))
if aT!=0{goto ak
}
al:S=0
Fn13876(m,S,9022258,S)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
T=S
am:bN= *_i32(a,uint32(R))
aV=1
aW=T
U=T
aX=base.B2i32(bN==0)
goto s
an:bK= *_i32(a,uint32(aU)+44)
bL=Fn7461(m,b,bK,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
T=bL
goto am
ak:aU= *_i32(a,uint32(aT))
if aU!=0{goto an
}
goto al
ao:if aS==1{goto ap
}
a0=V
aq:bQ=Fn7461(m,b,a0,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
B=bQ
goto r
M:V= *_i32(a,uint32(aY))
if V!=0{goto ao
}
goto N
ap:bP= *_i32(a,uint32(V)+12)
a0=bP
goto aq
ar:if p==0{goto b
}
k=0
i=p
as:by=base.I64_extend_i32_s(k)
cF= *_i64(a,uint32(g))
if cF<by{goto b
}
if W==0{goto at
}
au:I= *_i32(a,uint32(i)+36)
cx= *_i32(a,uint32(l0-48))
az= *_i32(a,uint32(l0-52))
if az==0{goto av
}
if I==0{K=k
goto p
}
aw:if cx!=0{goto ax
}
bt=8
ay:aA= *_i32(a,uint32(I+bt))
if az!=0{goto az
}
J=0
aA:if aA==J{goto aB
}
if aA==0{goto aC
}
if J==0{goto aD
}
aB=aA
aC=J
aE:bu=int32(*_u8(a,uint32(aB)))
cz=int32(*_u8(a,uint32(aC)))
if bu!=cz{goto aF
}
bv=1
if bu!=0{aB=aB+bv
aC=aC+bv
goto aE
}
x=1
h:if x==0{K=k
goto p
}
v:cG= *_i64(a,uint32(g))
if by==cG{goto aG
}
K=k+1
p:bw= *_i32(a,uint32(i)+24)
if bw!=0{k=K
i=bw
goto as
}
goto b
R:if a6&255==4{goto ar
}
if p==0{goto b
}
d=p
aH:a7= *_i32(a,uint32(d)+24)
if W==0{goto aI
}
aJ:ac= *_i32(a,uint32(d)+8)
bW= *_i32(a,uint32(g))
ad=bW+20
if ac==ad{goto aK
}
if ac==0{goto aL
}
if ad==0{goto aM
}
ae=ac
af=ad
aN:ba=int32(*_u8(a,uint32(ae)))
bX=int32(*_u8(a,uint32(af)))
if ba!=bX{goto aO
}
bb=1
if ba!=0{ae=ae+bb
af=af+bb
goto aN
}
r=1
i:if r==0{goto j
}
D= *_i32(a,uint32(d)+36)
bY= *_i32(a,uint32(l0-48))
ag= *_i32(a,uint32(l0-52))
if ag==0{goto aP
}
if D==0{goto j
}
aQ:if bY!=0{goto aR
}
bc=8
aS:ah= *_i32(a,uint32(D+bc))
if ag!=0{goto aT
}
E=0
aU:if ah==E{goto aV
}
if ah==0{goto aW
}
if E==0{goto aX
}
ai=ah
aj=E
aY:bd=int32(*_u8(a,uint32(ai)))
b0=int32(*_u8(a,uint32(aj)))
if bd!=b0{goto aZ
}
be=1
if bd!=0{ai=ai+be
aj=aj+be
goto aY
}
s=1
k:if s==0{goto j
}
w:Fn15401(m,d)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(d))
if b2!=0{goto b
}
Fn447(m,d)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
j:if a7!=0{d=a7
goto aH
}
goto b
aI:Y= *_i32(a,uint32(d)+8)
bU= *_i32(a,uint32(R))
Z=bU+20
if Y==Z{goto a0
}
if Y==0{goto a1
}
if Z==0{goto a2
}
aa=Y
ab=Z
a3:a8=int32(*_u8(a,uint32(aa)))
bV=int32(*_u8(a,uint32(ab)))
if a8!=bV{goto a4
}
a9=1
if a8!=0{aa=aa+a9
ab=ab+a9
goto a3
}
q=1
l:if q==0{goto j
}
goto aJ
a0:q=1
goto l
a1:q=0
goto l
a2:q=0
goto l
a4:q=0
goto l
aK:r=1
goto i
aL:r=0
goto i
aM:r=0
goto i
aO:r=0
goto i
aP:if D==0{goto w
}
bZ= *_i32(a,uint32(D)+12)
if bZ!=0{goto aQ
}
goto w
aR:bc=12
goto aS
aT:E=ag+20
goto aU
aV:s=1
goto k
aW:s=0
goto k
aX:s=0
goto k
aZ:s=0
goto k
S:b4= *_i32(a,uint32(aR))
if b4!=2{t=C
goto x
}
bf= *_i32(a,uint32(b))
if bf!=0{goto a5
}
a6:ak=0
Fn13876(m,ak,9022258,ak)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
t=ak
x:L= *_i64(a,uint32(g))
b9= *_i32(a,uint32(b)+28)
if b9!=0{goto a7
}
if L!=0{j=0
goto y
}
j=t
y:if j==0{goto b
}
Fn15401(m,j)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(j))
if ck!=0{goto b
}
Fn447(m,j)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto b
a8:b6= *_i32(a,uint32(bg)+12)
b7=Fn7461(m,b,b6,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
t=b7
goto x
a5:bg= *_i32(a,uint32(bf))
if bg!=0{goto a8
}
goto a6
q:j=am
goto y
z:am=0
goto q
a9:h=t
c=0
ba:if L<0{goto A
}
if c<=L{goto A
}
am=h
goto q
a7:if t!=0{goto a9
}
goto z
A:ca= *_i32(a,uint32(h)+4)
if ca!=1{l=c
goto e
}
F= *_i32(a,uint32(h)+36)
cb= *_i32(a,uint32(b)+24)
al= *_i32(a,uint32(b)+20)
if al==0{goto bb
}
if F==0{l=c
goto e
}
bc:if cb!=0{goto bd
}
bh=8
be:cd= *_i32(a,uint32(F+bh))
if al!=0{goto bf
}
bi=0
bg:ce=Fn15581(m,cd,bi)
a=m.M
if ce==0{l=c
goto e
}
B:cf= *_i32(a,uint32(b)+28)
switch cf-1{case 0:goto bh
case 1:goto C
default:l=c
}
e:bj= *_i32(a,uint32(h)+24)
if bj!=0{h=bj
c=l
goto ba
}
goto z
bb:if F==0{goto B
}
cc= *_i32(a,uint32(F)+12)
if cc!=0{goto bc
}
goto B
bd:bh=12
goto be
bf:bi=al+20
goto bg
C:if L==c{goto bi
}
l=c+1
goto e
bh:cg= *_i32(a,uint32(h)+8)
ch= *_i32(a,uint32(b)+16)
ci=Fn15581(m,cg,ch+20)
a=m.M
if ci==0{l=c
goto e
}
goto C
bi:am=h
goto q
U:u=1
goto f
V:u=0
goto f
W:u=0
goto f
Y:u=0
goto f
Z:if G==0{goto u
}
cq= *_i32(a,uint32(G)+12)
if cq!=0{goto aa
}
goto u
ab:bo=12
goto ac
ad:H=ar+20
goto ae
af:v=1
goto g
ag:v=0
goto g
ah:v=0
goto g
aj:v=0
goto g
at:av= *_i32(a,uint32(i)+8)
cv= *_i32(a,uint32(R))
aw=cv+20
if av==aw{goto bj
}
if av==0{goto bk
}
if aw==0{goto bl
}
ax=av
ay=aw
bm:br=int32(*_u8(a,uint32(ax)))
cw=int32(*_u8(a,uint32(ay)))
if br!=cw{goto bn
}
bs=1
if br!=0{ax=ax+bs
ay=ay+bs
goto bm
}
w=1
m:if w==0{K=k
goto p
}
goto au
bj:w=1
goto m
bk:w=0
goto m
bl:w=0
goto m
bn:w=0
goto m
av:if I==0{goto v
}
cy= *_i32(a,uint32(I)+12)
if cy!=0{goto aw
}
goto v
ax:bt=12
goto ay
az:J=az+20
goto aA
aB:x=1
goto h
aC:x=0
goto h
aD:x=0
goto h
aF:x=0
goto h
aG:Fn15401(m,i)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(i))
if cB!=0{goto b
}
Fn447(m,i)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto b
goto b
}
func Fn7536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ax,ay,az,h,aA,H,i,aB,aC,aD,aE,aF,aG,aH,aI,I int32
var J,aJ,aK,aL,aM,aN,aO,aP,aQ,e,A,B,aR,d,aS,c int32
var aT,v,aU,b,C,D,K,L,N,O,aV,aW,aX,P,Q,aY int32
var R,w,S,aZ,a0,a1,a2,a3,a4,E,a5,F,T,o,U,V int32
var W,X,a6,a7,Y,a8,a9,Z,ba,bb,aa,ab,p,ac,bc,ad int32
var bd,ae,be,af,bf,bg,ag,ah,ai,bh,bi,x,l,n,aj,j int32
var s,bj,bk,bl,bm,bn,bo,y,ak,al,f,g,bp,am,an,z int32
var t,k,q,G,bq,br,bs,bt,bu,bv,r,ao,ap,bw,bx,aq int32
var ar,by,as,at,bz,bA,bB,bC,bD,bE,au,bF,av,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,bP,u,bQ,bR,aw,bS int32
_,_,_,_,_=aC,aH,aV,bD,bO
ax=m.G0
ay=m.G4
if ax-ay<65536{goto o
}
az=m.G0
h=az-16
m.G0=h
aA= *_i32(a,uint32(l3)+32)
H=0
i=Fn15378(m,aA,H,9205761,H)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn15399(m,l3,i)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if l1==0{goto k
}
aE=int32(*_u8(a,uint32(l1)+8))
switch aE-1{case 0:goto k
default:case 7:goto p
}
q:aP=Fn13655(m,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
e=aP
l:A=e+20
B= *_i32(a,uint32(e)+16)
aR= *(*int32)(unsafe.Add(a,_consts[42]))
if aR==0{goto r
}
d=Fn15089(m,A,B)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c=Fn15087(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[42]))
aU=m.G0
b=aU-16
m.G0=b
C= -1
if v==0{p=C
goto f
}
if c==0{p=C
goto f
}
if d==0{p=C
goto f
}
D= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+8)=D
if D==0{goto s
}
K= *_i32(a,uint32(c)+8)
L= *_i32(a,uint32(c)+4)
N=K+(L^ -1)
*_i32(a,uint32(b)+12)=N
O=D<<1
if N<=O{goto t
}
Q=L
u:aY= *_i32(a,uint32(c))
R=aY+Q
w= *_i32(a,uint32(v)+4)
S= *_i32(a,uint32(d))
aZ=int32(*_u8(a,uint32(v)+24))
if aZ&2!=0{goto v
}
if w==0{goto m
}
a0= *_i32(a,uint32(v)+12)
a1=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,a0,R,b+12,S,b+8,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
E=a1
w:a5= *_i32(a,uint32(b)+8)
T=E>>31&E
o=a5
x:if d==0{goto e
}
if o==0{goto e
}
U= *_i32(a,uint32(d)+4)
if uint32(U)<uint32(o){goto e
}
V=U-o
*_i32(a,uint32(d)+4)=V
W= *_i32(a,uint32(d))
X=W+o
a6= *_i32(a,uint32(d)+12)
if a6==3{goto y
}
Y=V+1
if Y==0{goto e
}
base.MemoryCopy(m,W,X,Y)
e:a8= *_i32(a,uint32(c)+4)
a9= *_i32(a,uint32(b)+12)
Z=a8+a9
*_i32(a,uint32(c)+4)=Z
ba= *_i32(a,uint32(c))
bb=0
*_u8(a,uint32(ba+Z))=uint8(bb)
aa= *_i32(a,uint32(b)+12)
if aa!=0{goto z
}
ab=T
A:p=ab
f:m.G0=b+16
if p<0{goto B
}
ac= *_i32(a,uint32(e)+4)
if ac&64!=0{goto h
}
bc= *_i32(a,uint32(e))
ad=bc-1
*_i32(a,uint32(e))=ad
if ad!=0{goto h
}
if ac&128!=0{goto C
}
Fn11415(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
h:ae=0
if c==ae{goto D
}
be= *_i32(a,uint32(c))
af=be
E:bf=Fn11471(m,af)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ag=p
ah=ae
ai=bf
F:Fn15092(m,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn15092(m,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
x=ag
l=ah
n=ai
G:if n==0{goto H
}
aj=int32(*_u8(a,uint32(n)))
if aj==0{goto I
}
j=n
s=aj
J:if 0<=base.I32_extend8_s(s){y=1
goto i
}
if s&224==192{goto K
}
if s&240==224{goto L
}
if s&248!=240{goto M
}
bm=int32(*_i8(a,uint32(j)+1))
if-65<bm{goto N
}
bn=int32(*_i8(a,uint32(j)+2))
if-65<bn{goto O
}
bo=int32(*_i8(a,uint32(j)+3))
if-65<bo{goto P
}
y=4
i:ak=y+j
al=int32(*_u8(a,uint32(ak)))
if al!=0{j=ak
s=al
goto J
}
f=1
b:if f==0{goto Q
}
R:bB=Fn15385(m,n,x)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn15399(m,i,bB)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if l!=0{goto S
}
Fn11415(m,n)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
g:if l2!=1{goto d
}
bI= *_i32(a,uint32(l0)+4)
bJ= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(h)+8)=0
Fn7537(m,i,bJ,bI,h+8)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(h)+8)
bM=Fn7534(m,i,8991167)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn15420(m,i,bM,8922776,bL+20)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
u= *_i32(a,uint32(h)+8)
if u==0{goto d
}
bQ=int32(*_u8(a,uint32(u)+4))
if bQ&64!=0{goto d
}
bR= *_i32(a,uint32(u))
aw=bR-1
*_i32(a,uint32(u))=aw
if aw!=0{goto d
}
Fn11415(m,u)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
d:m.G0=h+16
return i
o:base.Wasm_trap_unreachable()
for{}
a:return 0
p:I= *_i32(a,uint32(l1))
J= *_i32(a,uint32(I)+16)
aJ=int32(*_u8(a,uint32(J)+19))
if aJ&16==0{goto q
}
aK= *_i32(a,uint32(J)+348)
if aK==0{goto T
}
aN=Fn13655(m,I+48)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=aN
goto l
k:if l2!=1{goto d
}
aF=Fn7534(m,i,8991167)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn15420(m,i,aF,8796988,8879606)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto d
T:Fn13880(m,8726849,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[43]))
e=aM
goto l
r:x=B
l=e
n=A
goto G
s:p=0
goto f
t:aV=Fn15090(m,c,O+K)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(c)+8)
P= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+12)=aX+(P^ -1)
Q=P
goto u
m:F=0
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+12)=F
T= -1
o=F
goto x
U:a3=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,R,b+12,S,b+8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
E=a3
goto w
v:if w!=0{goto U
}
goto m
y: *_i32(a,uint32(d))=X
a7= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=a7-o
goto e
z:ab=aa
goto A
B:ag=B
ah=e
ai=A
goto F
C:Fn38023(m,e)
a=m.M
goto h
D:af=0
goto E
H:f=0
goto b
I:f=1
goto b
K:bj=int32(*_i8(a,uint32(j)+1))
if!(-64<=bj){y=2
goto i
}
f=0
goto b
L:bk=int32(*_i8(a,uint32(j)+1))
if-65<bk{goto V
}
bl=int32(*_i8(a,uint32(j)+2))
if-64<=bl{goto W
}
y=3
goto i
V:f=0
goto b
W:f=0
goto b
M:f=0
goto b
N:f=0
goto b
O:f=0
goto b
P:f=0
goto b
Q:g=Fn11462(m,x+8)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
am=x+1
if am!=0{goto X
}
Y:an=int32(*_u8(a,uint32(g)))
if an==0{goto n
}
z=0
t=an
k=g
q=1
Z:if 0<=base.I32_extend8_s(t){r=q
goto j
}
G=t&255
if G&224==192{goto aa
}
if G&240==224{goto ab
}
if G&248!=240{goto c
}
bt=int32(*_i8(a,uint32(g+q)))
if-65<bt{goto c
}
bu=int32(*_i8(a,uint32(k+2)))
if-65<bu{goto c
}
bv=int32(*_i8(a,uint32(k+3)))
if-65<bv{goto c
}
r=z+4
j:ao=r+g
ap=int32(*_u8(a,uint32(ao)))
if ap!=0{z=r
t=ap
k=ao
q=r+1
goto Z
}
n: *_i32(a,uint32(h))=g
Fn13870(m,1,8850394,h)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto R
X:base.MemoryCopy(m,g,n,am)
goto Y
ac:bw=92
*_u8(a,uint32(k))=uint8(bw)
bx=120
*_u8(a,uint32(g+q))=uint8(bx)
*_i32(a,uint32(k+4))=3026478
aq=t&15
if 9<uint32(aq){goto ad
}
ar=48
ae:by=ar+aq
*_u8(a,uint32(k+3))=uint8(by)
as=t&255
if 159<uint32(as){goto af
}
at=48
ag:bz=at+int32(uint32(as)>>4)
*_u8(a,uint32(k+2))=uint8(bz)
goto n
c:goto ac
aa:bq=int32(*_i8(a,uint32(g+q)))
if-65<bq{goto c
}
r=z+2
goto j
ab:br=int32(*_i8(a,uint32(g+q)))
if-65<br{goto c
}
bs=int32(*_i8(a,uint32(k+2)))
if-65<bs{goto c
}
r=z+3
goto j
ad:ar=87
goto ae
af:at=87
goto ag
S:au= *_i32(a,uint32(l)+4)
if au&64!=0{goto g
}
bF= *_i32(a,uint32(l))
av=bF-1
*_i32(a,uint32(l))=av
if av!=0{goto g
}
if au&128!=0{goto ah
}
Fn11415(m,l)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto g
ah:Fn38023(m,l)
a=m.M
goto g
}
func Fn8661(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var p,ar,k,c,d,as,q,r,I,at,au,av,J,aw,ax,i int32
var K,s,L,ay,N,f,O,az,aA,P,aB,Q,aC,aD,aE,aF int32
var aG,aH,A,aI,l,aJ,R,aK,S,aL,aM,aN,aO,t,u,aP int32
var aQ,T,n,B,aR,aS,aT,U,aU,aV,V,W,aW,aX,e,v int32
var X,aY,aZ,Y,w,g,j,x,Z,a0,a1,aa,h,ab,a2,a3 int32
var a4,C,ac,ad,ae,D,af,a5,y,ag,a6,ah,ai,a7,a8,a9 int32
var ba,bb,bc,bd,b int32
var be,z,bf,aj,ak,bg,bh,al,E,F,G,am,an,H,o,bi int64
var ao,bj,ap,aq int64
p=0
ar=m.G0
k=ar-16
m.G0=k
c= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+24)
if d==p{goto g
}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0))
if l2==1{goto h
}
if 0<l2{goto i
}
j:S=0
Fn11511(m,2,9512264,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
b=S
a:m.G0=k+16
return b
g:Fn11516(m,1)
a=m.M
as=m.ExcPending
if as==0{b=0
goto a
}
b:return 0
c:a8= *_i32(a,uint32(c)+20)
a9= *_i32(a,uint32(r)+8)
aq=m.T0[a9].(func(*base.Module,int32,int64,int64)int64)(m,q,0,base.I64_extend_i32_u(a8-1))
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
bb= *(*int32)(unsafe.Add(a,_consts[44]))
if bb!=0{goto k
}
bc= *_i32(a,uint32(c)+16)
bd=int32(*_u8(a,uint32(bc+base.I32_wrap_i64(aq)<<4)+8))
if bd==0{goto c
}
*_i32(a,uint32(l3)+8)=4
*_i64(a,uint32(l3))=aq
b=1
goto a
h:I= *_i32(a,uint32(c)+20)
if uint32(I-int32(uint32(I)>>1))<=uint32(d){goto d
}
at= *_i32(a,uint32(r)+8)
be=m.T0[at].(func(*base.Module,int32,int64,int64)int64)(m,q,0,base.I64_extend_i32_u(d-1))
a=m.M
au=m.ExcPending
if au!=0{goto b
}
av= *(*int32)(unsafe.Add(a,_consts[44]))
if av!=0{goto l
}
J= *_i32(a,uint32(c)+20)
if J==0{goto d
}
aw= *_i32(a,uint32(c)+8)
ax= *_i32(a,uint32(c)+16)
z=0
i=ax
K=J
s=p
L=p
m:if aw&4!=0{goto n
}
ay= *_i32(a,uint32(i)+24)
bf= *_i64(a,uint32(i)+16)
N=s
f=ay
aj=bf
O=i+32
o:az=int32(*_u8(a,uint32(i)+8))
if az!=0{goto p
}
ak=z
q:Q=K-1
if Q!=0{z=ak
i=O
K=Q
s=N
L=f
goto m
}
d:aC=int32(*_u8(a,uint32(c)+8))
if aC&4!=0{goto c
}
r:aD= *_i32(a,uint32(c)+20)
aE= *_i32(a,uint32(r)+8)
bg=m.T0[aE].(func(*base.Module,int32,int64,int64)int64)(m,q,0,base.I64_extend_i32_u(aD-1))
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
aG= *(*int32)(unsafe.Add(a,_consts[44]))
if aG!=0{goto s
}
aH= *_i32(a,uint32(c)+16)
A=aH+base.I32_wrap_i64(bg)<<5
aI=int32(*_u8(a,uint32(A)+8))
if aI==0{goto r
}
l= *_i32(a,uint32(A)+24)
if l!=0{goto t
}
bh= *_i64(a,uint32(A)+16)
*_i32(a,uint32(l3)+8)=4
*_i64(a,uint32(l3))=bh
b=1
goto a
l:b=0
goto a
n:N=s+1
f=L
aj=base.I64_extend_i32_u(s)
O=i+16
goto o
p:if z!=be{ak=z+1
goto q
}
if f==0{*_i32(a,uint32(l3)+8)=4
*_i64(a,uint32(l3))=aj
b=1
goto a
}
*_i32(a,uint32(l3))=f
aA=int32(*_u8(a,uint32(f)+4))
if aA&64==0{P=1
aB= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aB+P
*_i32(a,uint32(l3)+8)=262
b=P
goto a
}
*_i32(a,uint32(l3)+8)=6
b=1
goto a
s:b=0
goto a
t: *_i32(a,uint32(l3))=l
aJ=int32(*_u8(a,uint32(l)+4))
if aJ&64==0{R=1
aK= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aK+R
*_i32(a,uint32(l3)+8)=262
b=R
goto a
}
*_i32(a,uint32(l3)+8)=6
b=1
goto a
u:aM=Fn13257(m,base.I32_wrap_i64(l2))
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(l3)+8)=775
*_i32(a,uint32(l3))=aM
aO=base.B2i32(uint64(base.I64_extend_i32_u(int32(uint32(d)>>1)))<uint64(l2))
t=d+63
u=int32(uint32(t)>>3)&536870904
if 262208<=uint32(t){goto v
}
T=k-(u+15)&1073741808
m.G0=T
n=T
w:if uint64(base.I64_extend_i32_u(int32(uint32(d)>>1)))<uint64(l2){goto x
}
E=l2
y:if u!=0{goto z
}
A:if E!=0{goto B
}
C:aW= *_i32(a,uint32(l3))
Fn13263(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
e= *_i32(a,uint32(l3))
v= *_i32(a,uint32(e)+20)
X= *_i32(a,uint32(c)+20)
if X!=0{goto D
}
y=v
ag=v
E: *_i32(a,uint32(e)+20)=y
*_i32(a,uint32(e)+32)=0
*_i64(a,uint32(e)+40)=base.I64_extend_i32_u(y)
a6= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=a6+(y-ag)
ah=1
if uint32(t)<262208{b=ah
goto a
}
ai=ah
F:Fn11415(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
b=ai
goto a
i:al=base.I64_extend_i32_u(d)
if uint64(l2)<=uint64(al){goto u
}
goto j
v:aP=Fn11462(m,u)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
n=aP
goto w
x:E=al-l2
goto y
z:base.MemoryFill(m,n,int32(0),u)
goto A
B:B=0
F=E
G:aR= *_i32(a,uint32(r)+8)
G=m.T0[aR].(func(*base.Module,int32,int64,int64)int64)(m,q,0,base.I64_extend_i32_u(d-1))
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
aT= *(*int32)(unsafe.Add(a,_consts[44]))
if aT==0{goto H
}
I:V=0
if 262208<=uint32(t){ai=V
goto F
}
b=V
goto a
e:if H!=0{B=W
F=H
goto G
}
goto C
J:an=1
*_i64(a,uint32(U))=am|an<<(uint(G)%64)
H=F-an
W=0
goto e
H:U=n+int32(uint32(base.I32_wrap_i64(G))>>3)&536870904
am= *_i64(a,uint32(U))
if base.I32_wrap_i64(int64(uint64(am)>>(uint(G)%64)))&1==0{goto J
}
if B<50{H=F
W=B+1
goto e
}
*_i32(a,uint32(k))=50
aU= *(*int32)(unsafe.Add(a,_consts[45]))
Fn13876(m,aU,8534374,k)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
goto I
D:aY= *_i32(a,uint32(e)+16)
aZ= *_i32(a,uint32(c)+16)
Y=X
o=0
w=0
g=aY+v<<4
j=aZ
x=v
Z=p
K:a0=int32(*_u8(a,uint32(c)+8))
if a0&4!=0{goto L
}
a1= *_i32(a,uint32(j)+24)
bi= *_i64(a,uint32(j)+16)
aa=w
ao=bi
h=a1
ab=j+32
M:a2=int32(*_u8(a,uint32(j)+8))
if a2!=0{goto N
}
ap=o
ae=g
D=x
O:af=Y-1
if af!=0{Y=af
o=ap
w=aa
g=ae
j=ab
x=D
Z=h
goto K
}
a5= *_i32(a,uint32(e)+20)
y=D
ag=a5
goto E
L:aa=w+1
ao=base.I64_extend_i32_u(w)
h=Z
ab=j+16
goto M
N:bj= *_i64(a,uint32(n+int32(uint32(base.I32_wrap_i64(o))>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(bj)>>(uint(o)%64)))&1!=aO{goto P
}
ac=g
ad=x
Q:ap=o+1
ae=ac
D=ad
goto O
P:if h!=0{goto R
}
*_i64(a,uint32(g))=ao
C=4
f: *_i32(a,uint32(g)+8)=C
ac=g+16
ad=x+1
goto Q
R: *_i32(a,uint32(g))=h
a3=int32(*_u8(a,uint32(h)+4))
if a3&64!=0{C=6
goto f
}
a4= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a4+1
C=262
goto f
k:b=0
goto a
}
func Fn8931(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,ax,b,r,n,c,ay,j,B,C,az,D,E,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI,aJ,F,s,aK,aL,aM,G,aN,aO,aP int32
var aQ,aR,aS,aT,aU,aV,aW,H,I,aX,J,aY,aZ,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,o,k,t,K,L,N,a9,O,P,Q int32
var R,S,u,T,U,V,W,ba,X,v,Y,Z,aa,bb,ab,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,ac,w,x,bm,bn,bo,bp int32
var bq,l,br,p,bs,d,h,e,ad,ae,af,bt,ag,ah,bu,bv int32
var bw,bx,g,i,f,ai,aj,ak,by,al,am,bz,bA,bB,bC,bD int32
var bE,bF,bG,q int32
var an,ao,bH,bI,bJ,bK,bL,ap,aq,ar,bM,bN,bO,bP,bQ,bR int64
var bS,as,bT,at,au,av,bU,bV,bW,bX,bY,bZ,b0,aw,y,z int64
var b1,b2 int64
_,_,_,_=aL,br,bB,bF
A=0
ax=m.G0
b=ax-704
m.G0=b
*_i32(a,uint32(b)+700)=A
r= -1
if l3==A{q=r
goto d
}
n=0
c=Fn8927(m,l0,l1,n,l4,n,b+700,n,n)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
j= *_i32(a,uint32(b)+700)
if c==0{goto c
}
*_i32(a,uint32(l3)+24)=420
B= *_i32(a,uint32(j)+24)
if B!=0{goto n
}
C=9440401
o: *_i32(a,uint32(b)+64)=C
Fn11224(m,c,9834760,b- -64)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
D=0
*_u8(a,uint32(b)+176)=uint8(D)
E=32768
aA=Fn11221(m,c,b+176,511,D)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{s=E
goto i
}
p:aC=int32(*_u8(a,uint32(b)+176))
if 9<uint32((aC-48)&255){goto e
}
aD=int32(*_u8(a,uint32(b)+177))
if 9<uint32((aD-48)&255){goto e
}
aE=int32(*_u8(a,uint32(b)+178))
if 9<uint32((aE-48)&255){goto e
}
aF=int32(*_u8(a,uint32(b)+179))
if aF==32{goto q
}
e:aG=Fn11221(m,c,b+176,511,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto p
}
s=E
i:aK= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(l3)+24)=aK|s
aL=Fn11217(m,c,9835846,8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
G=0
*_u8(a,uint32(b)+176)=uint8(G)
aN=Fn11221(m,c,b+176,511,G)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto c
}
r:aP=int32(*_u8(a,uint32(b)+176))
if 9<uint32((aP-48)&255){goto f
}
aQ=int32(*_u8(a,uint32(b)+177))
if 9<uint32((aQ-48)&255){goto f
}
aR=int32(*_u8(a,uint32(b)+178))
if 9<uint32((aR-48)&255){goto f
}
aS=int32(*_u8(a,uint32(b)+179))
if aS==32{goto s
}
f:aT=Fn11221(m,c,b+176,511,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto r
}
c:if j!=0{goto t
}
j:if c==0{q=r
goto d
}
bF=Fn11207(m,c,3)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
q=r
d:m.G0=b+704
return q
a:return 0
n:C=B+20
goto o
q:aI=Fn37981(m,b+176,0,10)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if uint32(aI-300)<4294967196{goto u
}
F=16457
v:s=F
goto i
u:F=32768
goto v
s:aV=Fn37981(m,b+176,0,10)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if uint32(aV-300)<4294967196{goto c
}
H= *_i32(a,uint32(j)+24)
if H!=0{goto w
}
I=9440401
x: *_i32(a,uint32(b)+48)=I
Fn11224(m,c,9834750,b+48)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
J=0
*_u8(a,uint32(b)+176)=uint8(J)
aY=Fn11221(m,c,b+176,511,J)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto k
}
y:a0=int32(*_u8(a,uint32(b)+176))
if 9<uint32((a0-48)&255){goto g
}
a1=int32(*_u8(a,uint32(b)+177))
if 9<uint32((a1-48)&255){goto g
}
a2=int32(*_u8(a,uint32(b)+178))
if 9<uint32((a2-48)&255){goto g
}
a3=int32(*_u8(a,uint32(b)+179))
if a3==32{goto z
}
g:a4=Fn11221(m,c,b+176,511,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto y
}
k:a8=int32(*_u8(a,uint32(l3)+25))
if a8&64==0{goto c
}
an=0
A: *_i64(a,uint32(l3)+48)=an
Z= *_i32(a,uint32(j)+24)
if Z!=0{goto B
}
aa=9440401
C: *_i32(a,uint32(b)+32)=aa
Fn11224(m,c,9834740,b+32)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ab=0
*_u8(a,uint32(b)+176)=uint8(ab)
bc=Fn11221(m,c,b+176,511,ab)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto b
}
D:be=int32(*_u8(a,uint32(b)+176))
if 9<uint32((be-48)&255){goto h
}
bf=int32(*_u8(a,uint32(b)+177))
if 9<uint32((bf-48)&255){goto h
}
bg=int32(*_u8(a,uint32(b)+178))
if 9<uint32((bg-48)&255){goto h
}
bh=int32(*_u8(a,uint32(b)+179))
if bh==32{goto E
}
h:bi=Fn11221(m,c,b+176,511,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto D
}
b: *_i64(a,uint32(l3)+88)= -1
F:y=0
*_i64(a,uint32(l3))=y
*_i64(a,uint32(l3)+28)=y
*_i64(a,uint32(l3)+8)=y
z= -1
*_i64(a,uint32(l3)+104)=z
*_i64(a,uint32(l3)+72)=z
*_i32(a,uint32(l3)+56)=4096
*_i64(a,uint32(l3)+40)=z
*_i64(a,uint32(l3)+16)=1
b1= *_i64(a,uint32(l3)+48)
b2=base.I64_div_s(b1+4095,int64(4096))
*_i64(a,uint32(l3)+64)=base.I64_extend32_s(b2)
bB=Fn11207(m,c,3)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn9589(m,j)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
q=0
goto d
w:I=H+20
goto x
G:o=b+176|4
l:k=o+1
t=int32(*_i8(a,uint32(o)))
K=t&255
if K==32{o=k
goto l
}
if 4294967290<uint32(t-14){o=k
goto l
}
L=1
switch K-43{case 0:N=L
goto m
default:case 2:goto H
}
O=k-1
P=t
Q=L
I:R=0
S=P-48
if uint32(S)<=9{goto J
}
v=R
K:if Q!=0{goto L
}
Y=v
M:an=base.I64_extend_i32_s(Y)
goto A
z:a6=Fn37981(m,b+176,0,10)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if 4294967195<uint32(a6-300){goto G
}
goto k
m:a9=int32(*_i8(a,uint32(k)))
O=k
P=a9
Q=N
goto I
H:N=0
goto m
J:u=O+1
T=S
U=R
N:V=10
W=U*V-T
ba=int32(*_i8(a,uint32(u)))
X=ba-48
if uint32(X)<uint32(V){u=u+1
T=X
U=W
goto N
}
v=W
goto K
L:Y=0-v
goto M
B:aa=Z+20
goto C
E:bk=Fn37981(m,b+176,0,10)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=213{goto b
}
ac=b+176|3
O:w=ac+1
x=int32(*_u8(a,uint32(w)))
if x!=0{goto P
}
Q:if x==0{goto b
}
*_i32(a,uint32(b+16))=b+132
*_i32(a,uint32(b+20))=b+128
*_i32(a,uint32(b)+12)=b+136
*_i32(a,uint32(b)+8)=b+140
*_i32(a,uint32(b)+4)=b+144
*_i32(a,uint32(b))=b+148
bm=Fn37960(m,w,9091569,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!=6{goto b
}
bo= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=bo-1900
*_i32(a,uint32(b)+160)= -1
bp= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=bp-1
bq=m.G0
l=bq-16
m.G0=l
*_i64(a,uint32(l)+8)=0
ao=1000000000
br=Fn37745(m,0,ao,l+8)
a=m.M
bH= *_i64(a,uint32(l)+8)
bI=base.I64_div_u_s(bH,ao)
m.G0=l+16
*_i64(a,uint32(b)+72)=bI
p=b+80
bJ= *_i64(a,uint32(b+72))
bs=Fn37813(m,bJ,p)
a=m.M
if bs<0{goto R
}
*_i32(a,uint32(p)+40)=26783640
*_i64(a,uint32(p)+32)=0
d=p
S:if d==0{goto b
}
*_i32(a,uint32(d)+32)= -1
bK= *_i64(a,uint32(b)+72)
h=m.G0
e=h+ -64
m.G0=e
bL=Fn37818(m,d)
a=m.M
ad=h+ -16
ae=h+ -12
af=h+ -8
Fn37816(m,ad,ae,h+-52,af)
a=m.M
bt= *_i32(a,uint32(e)+12)
ag= *_i32(a,uint32(e)+52)
ah= *_i32(a,uint32(d)+32)
bu= *_i32(a,uint32(e)+48)
if ah!=bu{goto T
}
ap=0
U:if 0<=ah{goto V
}
aq=0
W:ar=bL-(aq+base.I64_extend_i32_s(ag))
Fn37816(m,ad,ae,h+-52,af)
a=m.M
bM=int64(*_i32(a,uint32(e)+52))
bv=Fn37813(m,ar+bM,h+-48)
a=m.M
if 0<=bv{goto X
}
*(*int32)(unsafe.Add(a,_consts[2]))=61
as= -1
Y:m.G0=e- -64
bw= *_i32(a,uint32(d)+32)
*_i32(a,uint32(b)+160)=bw
bx= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b)+128)=bx+base.I32_wrap_i64(bK-as)
g=b+128
i=m.G0
f=i+ -64
m.G0=f
bT=Fn37818(m,g)
a=m.M
ai=i+ -16
aj=i+ -12
ak=i+ -8
Fn37816(m,ai,aj,i+-52,ak)
a=m.M
by= *_i32(a,uint32(f)+12)
al= *_i32(a,uint32(f)+52)
am= *_i32(a,uint32(g)+32)
bz= *_i32(a,uint32(f)+48)
if am!=bz{goto Z
}
at=0
aa:if 0<=am{goto ab
}
au=0
ac:av=bT-(au+base.I64_extend_i32_s(al))
Fn37816(m,ai,aj,i+-52,ak)
a=m.M
bU=int64(*_i32(a,uint32(f)+52))
bA=Fn37813(m,av+bU,i+-48)
a=m.M
if 0<=bA{goto ad
}
*(*int32)(unsafe.Add(a,_consts[2]))=61
aw= -1
ae:m.G0=f- -64
*_i64(a,uint32(l3)+88)=aw
goto F
P:if uint32((x-58)&255)<246{ac=w
goto O
}
goto Q
R: *(*int32)(unsafe.Add(a,_consts[2]))=61
d=0
goto S
T:ap=base.I64_extend_i32_s(bt-ag)
goto U
V:aq=ap
goto W
X:bN= *_i64(a,uint32(e)+56)
*_i64(a,uint32(d)+40)=bN
bO= *_i64(a,uint32(e)+48)
*_i64(a,uint32(d)+32)=bO
bP= *_i64(a,uint32(e)+40)
*_i64(a,uint32(d)+24)=bP
bQ= *_i64(a,uint32(e)+32)
*_i64(a,uint32(d)+16)=bQ
bR= *_i64(a,uint32(e)+24)
*_i64(a,uint32(d)+8)=bR
bS= *_i64(a,uint32(e)+16)
*_i64(a,uint32(d))=bS
as=ar
goto Y
Z:at=base.I64_extend_i32_s(by-al)
goto aa
ab:au=at
goto ac
ad:bV= *_i64(a,uint32(f)+56)
*_i64(a,uint32(g)+40)=bV
bW= *_i64(a,uint32(f)+48)
*_i64(a,uint32(g)+32)=bW
bX= *_i64(a,uint32(f)+40)
*_i64(a,uint32(g)+24)=bX
bY= *_i64(a,uint32(f)+32)
*_i64(a,uint32(g)+16)=bY
bZ= *_i64(a,uint32(f)+24)
*_i64(a,uint32(g)+8)=bZ
b0= *_i64(a,uint32(f)+16)
*_i64(a,uint32(g))=b0
aw=av
goto ae
t:Fn9589(m,j)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto j
goto j
}
func Fn8963(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,l,ao,t,ap,I,aq,ar,u,as,J,at,au,v int32
var av,aw,K,L,ax,N,O,P,w,x,y,z,ay,n,d,az int32
var aA,A,aB,aC,B,aD,Q,R,S,C,h,D,e,aE,aF,T int32
var aG,aH,o,U,aI,aJ,V,p,W,aK,aL,X,i,Y,q,aM int32
var aN,Z,aO,aa,aP,ab,ac,ad,f,aQ,aR,ae,aS,af,E,aT int32
var aU,ag,aV,aW,ah,ai,aj,j,F,aX,r,ak,aY,aZ,s,G int32
var a0,a1,al,a2,a3,a4,a5,am,an int32
var a6,a7,a8,H,k int64
g=0
c=m.G0
b=c+ -64
m.G0=b
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=11
l= *_i32(a,uint32(l0)+28)
if 4<=uint32(l){goto n
}
if l==0{n=g
goto c
}
t=l0+48
ap=int32(*_u8(a,uint32(l0)+56))
if ap==4{goto o
}
I=1
aq=Fn11526(m,t,c+-56,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{O=t
P=I
goto g
}
p:if l==1{n=0
goto c
}
u=l0- -64
as=int32(*_u8(a,uint32(l0)+72))
if as==4{goto q
}
J=2
at=Fn11526(m,u,b,J)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{O=u
P=J
goto g
}
r:if l!=3{n=0
goto c
}
v=l0+80
av=int32(*_u8(a,uint32(l0)+88))
if av==6{goto s
}
K=3
L=Fn11520(m,v,K)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if L!=0{N=L
goto h
}
w=v
x=4
y=K
z=9
i:Fn11503(m,z,y,0,x,w)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d:m.G0=b- -64
return
c:d=Fn8953(m,n,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b))
A=aA&48
a8= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(base.B2i32(A!=16)&base.B2i32(a8!=0)&base.B2i32(uint32(d)<9))
aB=Fn13254(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aB
if A==48{goto t
}
B=23546656
u:H= *_i64(a,uint32(b)+8)
if H==0{goto j
}
if uint32(d)<2{goto j
}
aD= *_i32(a,uint32(d<<2)+uint32(_consts[46]))
ad=aD
v:f=0
w:switch f-34{case 0:goto x
default:case 5:goto y
}
k:ae=4
aS= *_i32(a,uint32(ad+int32(uint32(f)>>(uint(ae)%32))&268435452))
af=63
E=int32(*_u16(a,uint32(aS+f&af<<1)))
aT= *_i32(a,uint32(B+int32(uint32(E)>>10)&60))
aU= *_i32(a,uint32(aT+int32(uint32(E)>>(uint(ae)%32))&252))
ag=aU+E&af*12
aV= *_i32(a,uint32(ag)+4)
if aV==0{goto f
}
Fn8964(m,ag,f,d,l1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f:ah=f+1
if ah!=256{f=ah
goto w
}
goto d
n:Fn11502(m,0,3)
a=m.M
ao=m.ExcPending
if ao==0{w=g
x=0
y=g
z=1
goto i
}
a:return
g:w=O
x=0
y=P
z=9
goto i
o:a6= *_i64(a,uint32(t))
*_i64(a,uint32(b)+8)=a6
goto p
q:a7= *_i64(a,uint32(u))
*_i64(a,uint32(b))=a7
goto r
h:n=N+20
goto c
s:aw= *_i32(a,uint32(v))
N=aw
goto h
t:B=23546528
goto u
z:if Q!=0{goto A
}
ai=0
B:if d!=1{goto C
}
aj=4
D:j=g
E:F=ai+j<<2
aX= *_i32(a,uint32(F))
if aX!=23455184{goto F
}
G:if d==1{goto d
}
if uint32(j)<29{j=j+1
goto E
}
goto d
j:Q=base.I32_wrap_i64(H)
if H==0{goto H
}
if uint32(d)<2{goto z
}
ad=0
goto v
H:if A!=0{goto I
}
R=23607968
J:if Q!=0{goto K
}
S=R
L:C=c+ -48|1
h=g
M:D=S+h*12
e= *_i32(a,uint32(D)+4)
if e==0{goto b
}
switch h-34{case 0:goto N
default:case 5:goto O
}
l:k=0
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+16)=k
*_u8(a,uint32(b)+55)=uint8(h)
T=0
*_u8(a,uint32(b)+48)=uint8(T)
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+24)=k
aG=38
*_u8(a,uint32(b)+16)=uint8(aG)
aH=int32(*_u8(a,uint32(D)))
if aH==T{goto P
}
V= *_i32(a,uint32(e))
if V!=0{goto Q
}
R:X= *_i32(a,uint32(e)+4)
if X==0{goto b
}
i=e+12
Y=1
S:q=int32(*_u16(a,uint32(i+8)))
aM= *_i32(a,uint32(i+4))
*_u8(a,uint32(b)+56)=uint8(aM)
if q!=0{goto T
}
U:Z=c+ -48
aO=59
*_u8(a,uint32(Z+q)+1)=uint8(aO)
aa=2
Fn11556(m,l1,c+-9,aa,Z,q+aa)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ab=Y+1
if uint32(ab)<=uint32(X){i=i+12
Y=ab
goto S
}
b:ac=h+1
if ac!=64{h=ac
goto M
}
goto d
I:R=23543488
goto J
K:S=0
goto L
N:aF=int32(*_u8(a,uint32(b)))
if aF&2==0{goto b
}
goto l
O:aE=int32(*_u8(a,uint32(b)))
if aE&1!=0{goto l
}
goto b
P:o=int32(*_u16(a,uint32(D)+8))
if o!=0{goto V
}
W:U=c+ -48
aI=59
*_u8(a,uint32(U+o)+1)=uint8(aI)
Fn11556(m,l1,c+-9,1,U,o+2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
V:base.MemoryCopy(m,C,e,o)
goto W
Q:p=int32(*_u16(a,uint32(e)+8))
if p!=0{goto X
}
Y:W=c+ -48
aK=59
*_u8(a,uint32(W+p)+1)=uint8(aK)
Fn11556(m,l1,c+-9,1,W,p+2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto R
X:base.MemoryCopy(m,C,V,p)
goto Y
T:aN= *_i32(a,uint32(i))
base.MemoryCopy(m,C,aN,q)
goto U
x:aR=int32(*_u8(a,uint32(b)))
if aR&2==0{goto f
}
goto k
y:aQ=int32(*_u8(a,uint32(b)))
if aQ&1!=0{goto k
}
goto f
A:ai=B
goto B
C:aj=64
goto D
F:r=0
Z:ak=r<<2
aY= *_i32(a,uint32(F))
aZ= *_i32(a,uint32(ak+aY))
if aZ!=23455440{goto aa
}
ab:an=r+1
if an!=aj{r=an
goto Z
}
goto G
aa:s=r<<6|j<<12
G=4
ac:a0= *_i32(a,uint32(F))
a1= *_i32(a,uint32(a0+ak))
al=a1+G
a2= *_i32(a,uint32(al))
if a2==0{goto e
}
switch s-34{case 0:goto ad
default:case 5:goto ae
}
m:Fn8964(m,al-4,s,d,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
e:am=G+12
if am!=772{s=s+1
G=am
goto ac
}
goto ab
ad:a4=int32(*_u8(a,uint32(b)))
if a4&2==0{goto e
}
goto m
ae:a3=int32(*_u8(a,uint32(b)))
if a3&1!=0{goto m
}
goto e
goto e
}
func Fn9201(m*base.Module,l0 int32,l1 int32){a:=m.M
var a1,f2,j,a2,f3,b2,f4,f5,a3,f6,f7,f8,f9,b3,b4,b5 int32
var b6,a4,G,ga,gb,b7,b8,gc,a5,gd,a6,ge,b9,gf,gg,a7 int32
var gh,gi,ca,cb,gj,H,I,J,K,gk,af,a8,gl,a9,gm,cc int32
var u,k,ag,gn,cd,ce,ah,gp,ba,cf,bb,cg,gq,d,gr,e int32
var l,gs,r,ch,bc,ci,gt,cj,ai,L,ck,gu,bd,cl,cm,cn int32
var aj,gv,co,cp,be,cq,gw,cr,ak,N,cs,gx,bf,ct,cu,cv int32
var al,gy,cw,cx,bg,cy,gz,cz,am,O,cA,gA,bh,cB,cC,cD int32
var an,gB,cE,cF,bi,cG,gC,cH,ao,P,cI,gD,bj,cJ,cK,cL int32
var gE,cM,gF,cN,p,v,bk,y,cO,cP,cQ,cR,bl,cS,cT,cU int32
var bm,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9 int32
var ap,aq,bn,ar,bo,da,db,gG,bp,dc,dd,Q,as,at,bq,de int32
var br,df,dg,dh,di,dj,z,au,dk,f,gH,dl,gI,dm,gJ,dn int32
var gK,do,gL,dp,gM,dq,gN,dr,gO,gP,ds,dt,du,n,dv,bs int32
var dw,gQ,dx,av,R,dy,gR,bt,dz,dA,dB,aw,gS,dC,dD,bu int32
var dE,gT,dF,ax,S,dG,gU,bv,dH,dI,dJ,ay,gV,dK,dL,bw int32
var dM,gW,dN,az,T,dO,gX,bx,dP,dQ,dR,aA,gY,dS,dT,by int32
var dU,gZ,dV,aB,U,dW,g0,bz,dX,dY,dZ,g1,b,A,g2,d0 int32
var d1,g3,g,h,g4,s,d2,bA,d3,g5,d4,aC,V,d5,g6,bB int32
var d6,d7,d8,aD,g7,d9,ea,bC,eb,g8,ec,aE,W,ed,g9,bD int32
var ee,ef,eg,aF,ha,eh,ei,bE,ej,hb,ek,aG,X,el,hc,bF int32
var em,en,eo,aH,hd,ep,eq,bG,er,he,es,aI,Y,et,hf,bH int32
var eu,ev,ew,hg,ex,hh,ey,q,w,bI,B,ez,eA,eB,eC,bJ int32
var eD,eE,eF,bK,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR int32
var eS,eT,eU,aJ,aK,bL,aL,bM,eV,eW,hi,bN,eX,eY,Z,aM int32
var aN,bO,eZ,bP,e0,e1,e2,e3,e4,C,aO,e5,i,hj,e6,hk int32
var e7,hl,e8,hm,e9,hn,fa,ho,fb,hp,fc,hq,hr,fd,fe,ff int32
var o,fg,bQ,fh,hs,fi,aP,aa,fj,ht,bR,fk,fl,fm,aQ,hu int32
var fn,fo,bS,fp,hv,fq,aR,ab,fr,hw,bT,fs,ft,fu,aS,hx int32
var fv,fw,bU,fx,hy,fy,aT,ac,fz,hz,bV,fA,fB,fC,aU,hA int32
var fD,fE,bW,fF,hB,fG,aV,ad,fH,hC,bX,fI,fJ,fK,hD,c int32
var D,hE,fL,fM,hF,hG,hH,aW,F,hI,hJ,hK,fN,hL,aX,x int32
var hM,fO,fP,fQ,hN,bY,fR,fS,fT,bZ,fU,hO,fV,fW,hP,E int32
var hQ,ae,hR,hS,hT,hU,fX,aY,fY,fZ,hV,t,hW,f0,hX,b0 int32
var f1,hY,hZ,h0,b1,h1 int32
var h2,aZ,a0,h3,h4,h5,h6,h7,h8 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gu,gx,gA,gD,gR,gU,gX,g0,g6,g9,hc,hf,ht,hw,hz,hC
a1=0
f2=m.G0
j=f2-160
m.G0=j
*_i64(a,uint32(j)+152)=0
*_i32(a,uint32(j)+12)=a1
a2= *_i32(a,uint32(l0)+28)
if uint32(a2-5)<=4294967292{goto F
}
b2=l0+48
f4=int32(*_u8(a,uint32(l0)+56))
if f4==9{goto G
}
H:b3=1
b4= *(*int32)(unsafe.Add(a,_consts[44]))
if b4!=0{goto I
}
b5=9
J:if b4!=0{goto K
}
b6=14
L:H=b5
I=b2
J=b3
K=b6
g:Fn11503(m,H,J,0,K,I)
a=m.M
gk=m.ExcPending
if gk!=0{goto c
}
m:m.G0=j+160
return
n:fZ= *_i32(a,uint32(j)+152)
hV=m.G0
t=hV-80
m.G0=t
if aY|fZ&1==0{goto o
}
hW= *_i32(a,uint32(G)+32)
if hW==0{goto o
}
f0=0
Fn11193(m,G,f0,2,1,49,8783089,f0)
a=m.M
hX=m.ExcPending
if hX!=0{goto c
}
b1= -1
p:m.G0=t+80
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(b1)
Fn11188(m,G)
a=m.M
h1=m.ExcPending
if h1!=0{goto c
}
goto m
q:fX=0
aY=fX
fY=fX
goto n
r:Fn11185(m)
a=m.M
hU=m.ExcPending
if hU!=0{goto c
}
goto q
s:a8= *_i32(a,uint32(af)+16)
Fn11185(m)
a=m.M
gl=m.ExcPending
if gl!=0{goto c
}
if a8==0{goto q
}
a9=j+12
gm=m.G0
cc=16
u=gm-cc
m.G0=u
k=j+cc
aZ=0
*_i64(a,uint32(k))=aZ
*_i64(a,uint32(k)+8)=aZ
*_i64(a,uint32(k)+16)=aZ
*_i64(a,uint32(k)+24)=aZ
*_i32(a,uint32(u)+8)=0
ag=af+20
gn=int32(*_u8(a,uint32(ag)))
if gn==91{goto M
}
ba=Fn37982(m,ag,58,a8)
a=m.M
if ba==0{goto N
}
cf=ba
bb=ag
cg=ba+1
O:a0=Fn37979(m,cg,0,10)
a=m.M
gq=m.ExcPending
if gq!=0{goto c
}
if 65535<uint64(a0){goto P
}
d=Fn11472(m,bb,cf-bb)
a=m.M
gr=m.ExcPending
if gr!=0{goto c
}
e=j+24
l=0
gs=m.G0
r=gs-16
switch int32(1){case 0:goto Q
case 1:goto R
default:}
*(*int32)(unsafe.Add(a,_consts[2]))=5
A= -1
d:if 0<A{goto S
}
g=j+20
h=0
g4=m.G0
s=g4-16
switch h{case 0:goto T
case 1:goto U
default:}
*(*int32)(unsafe.Add(a,_consts[2]))=5
D= -1
e:if 0<D{goto V
}
hG=Fn10942(m,d,5,u+12,u+8)
a=m.M
hH=m.ExcPending
if hH!=0{goto c
}
if hG==0{goto W
}
aX= *_i32(a,uint32(u)+12)
x= *_i32(a,uint32(aX))
hM=int32(*_u16(a,uint32(x)))
switch hM-1{case 0:goto X
case 1:goto Y
default:fS=x
fT= -1
}
Z:bZ=aX+4
fU=fS
aa:Fn11415(m,fU)
a=m.M
hO=m.ExcPending
if hO!=0{goto c
}
fV= *_i32(a,uint32(bZ))
if fV!=0{bZ=bZ+4
fU=fV
goto aa
}
fW=fT
ab:Fn11415(m,aX)
a=m.M
hP=m.ExcPending
if hP!=0{goto c
}
E=fW
f:Fn11415(m,d)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto c
}
ae=E
h:m.G0=u+16
if ae!= -1{goto ac
}
Fn11188(m,G)
a=m.M
hS=m.ExcPending
if hS!=0{goto c
}
*_i32(a,uint32(j))=ag
Fn10898(m,0,2,8545290,j)
a=m.M
hT=m.ExcPending
if hT!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto m
F:Fn11502(m,2,4)
a=m.M
f3=m.ExcPending
if f3==0{H=1
I=a1
J=a1
K=0
goto g
}
c:return
t:a4=l0- -64
G= *_i32(a,uint32(a3)+20)
ga=int32(*_u8(a,uint32(l0)+72))
if ga==6{goto ad
}
b7=2
b8=Fn11520(m,a4,b7)
a=m.M
gc=m.ExcPending
if gc!=0{goto c
}
if b8!=0{a5=b8
goto u
}
H=9
I=a4
J=b7
K=4
goto g
G:f5= *(*int32)(unsafe.Add(a,_consts[47]))
a3= *_i32(a,uint32(b2))
f6= *_i32(a,uint32(a3)+16)
if f5==f6{goto t
}
f7= *(*int32)(unsafe.Add(a,_consts[48]))
f8= *_i32(a,uint32(a3)+16)
if f7==f8{goto t
}
Fn11510(m,1,8987137,0)
a=m.M
f9=m.ExcPending
if f9!=0{goto c
}
goto H
I:b5=b3
goto J
K:b6=0
goto L
u:gd= *_i32(a,uint32(a5)+16)
if a2==2{goto r
}
a6=l0+80
ge=int32(*_u8(a,uint32(l0)+88))
if ge==4{goto ae
}
b9=3
gf=Fn11526(m,a6,j+152,b9)
a=m.M
gg=m.ExcPending
if gg!=0{goto c
}
if gf!=0{goto v
}
H=9
I=a6
J=b9
K=0
goto g
ad:gb= *_i32(a,uint32(a4))
a5=gb
goto u
v:if a2!=4{goto r
}
a7=l0+96
gh=int32(*_u8(a,uint32(l0)+104))
if gh==6{goto af
}
ca=4
cb=Fn11520(m,a7,ca)
a=m.M
gj=m.ExcPending
if gj!=0{goto c
}
if cb!=0{af=cb
goto s
}
H=9
I=a7
J=ca
K=4
goto g
ae:h2= *_i64(a,uint32(a6))
*_i64(a,uint32(j)+152)=h2
goto v
af:gi= *_i32(a,uint32(a7))
af=gi
goto s
M:cd= -1
ce=af+21
ah=Fn37982(m,ce,93,a8-1)
a=m.M
if ah==0{ae=cd
goto h
}
gp=int32(*_u8(a,uint32(ah)+1))
if gp!=58{ae=cd
goto h
}
cf=ah
bb=ce
cg=ah+2
goto O
N:ae= -1
goto h
P:ae= -1
goto h
a:A=b
goto d
R:cM=int32(*_u8(a,uint32(d)))
if cM==58{goto ag
}
cN=d
ah:p=0
v=cN
bk=cM
y= -1
ai:cO=0
if base.B2i32(bk&255==58)&base.B2i32(y<cO)==cO{goto aj
}
bm=1
cV=0
*_u16(a,uint32(r|p&7<<(uint(bm)%32)))=uint16(cV)
cW=v+bm
cX=int32(*_u8(a,uint32(v)+1))
if cX==cV{goto ak
}
if p!=7{ds=cX
dt=cW
du=p
goto w
}
al:A=0
goto d
Q:ch=int32(*_i8(a,uint32(d)))
bc=ch-48
if 9<uint32(bc){b=l
goto a
}
ci=int32(*_i8(a,uint32(d)+1))
if 9<uint32(ci-48){goto am
}
if ch==48{b=l
goto a
}
gt=int32(*_i8(a,uint32(d)+2))
cj=48
ai=gt-cj
L=10
ck=bc*L+ci-cj
gu=base.B2i32(uint32(ai)<uint32(L))
if uint32(ai)<uint32(L){goto an
}
bd=ck
ao:if 255<uint32(bd){b=l
goto a
}
if uint32(ai)<uint32(L){goto ap
}
cl=2
aq:cm=bd
cn=cl
ar: *_u8(a,uint32(e))=uint8(cm)
aj=d+cn
gv=int32(*_u8(a,uint32(aj)))
if gv!=46{b=l
goto a
}
co=aj+1
cp=int32(*_i8(a,uint32(co)))
be=cp-48
if 9<uint32(be){b=l
goto a
}
cq=int32(*_i8(a,uint32(aj)+2))
if 9<uint32(cq-48){goto as
}
if cp==48{b=l
goto a
}
gw=int32(*_i8(a,uint32(aj)+3))
cr=48
ak=gw-cr
N=10
cs=be*N+cq-cr
gx=base.B2i32(uint32(ak)<uint32(N))
if uint32(ak)<uint32(N){goto at
}
bf=cs
au:if 255<uint32(bf){b=l
goto a
}
if uint32(ak)<uint32(N){goto av
}
ct=2
aw:cu=bf
cv=ct
ax: *_u8(a,uint32(e)+1)=uint8(cu)
al=cv+co
gy=int32(*_u8(a,uint32(al)))
if gy!=46{b=l
goto a
}
cw=al+1
cx=int32(*_i8(a,uint32(cw)))
bg=cx-48
if 9<uint32(bg){b=l
goto a
}
cy=int32(*_i8(a,uint32(al)+2))
if 9<uint32(cy-48){goto ay
}
if cx==48{b=l
goto a
}
gz=int32(*_i8(a,uint32(al)+3))
cz=48
am=gz-cz
O=10
cA=bg*O+cy-cz
gA=base.B2i32(uint32(am)<uint32(O))
if uint32(am)<uint32(O){goto az
}
bh=cA
aA:if 255<uint32(bh){b=l
goto a
}
if uint32(am)<uint32(O){goto aB
}
cB=2
aC:cC=bh
cD=cB
aD: *_u8(a,uint32(e)+2)=uint8(cC)
an=cD+cw
gB=int32(*_u8(a,uint32(an)))
if gB!=46{b=l
goto a
}
cE=an+1
cF=int32(*_i8(a,uint32(cE)))
bi=cF-48
if 9<uint32(bi){b=l
goto a
}
cG=int32(*_i8(a,uint32(an)+2))
if uint32(cG-48)<=9{goto aE
}
cK=bi
cL=1
aF: *_u8(a,uint32(e)+3)=uint8(cK)
gE=int32(*_u8(a,uint32(cE+cL)))
A=base.B2i32(gE==0)
goto d
am:cm=bc
cn=1
goto ar
an:bd=ai+ck*L
goto ao
ap:cl=3
goto aq
as:cu=be
cv=1
goto ax
at:bf=ak+cs*N
goto au
av:ct=3
goto aw
ay:cC=bg
cD=1
goto aD
az:bh=am+cA*O
goto aA
aB:cB=3
goto aC
aE:if cF==48{b=l
goto a
}
gC=int32(*_i8(a,uint32(an)+3))
cH=48
ao=gC-cH
P=10
cI=bi*P+cG-cH
gD=base.B2i32(uint32(ao)<uint32(P))
if uint32(ao)<uint32(P){goto aG
}
bj=cI
aH:if 255<uint32(bj){b=l
goto a
}
if uint32(ao)<uint32(P){goto aI
}
cJ=2
aJ:cK=bj
cL=cJ
goto aF
aG:bj=ao+cI*P
goto aH
aI:cJ=3
goto aJ
ag:gF=int32(*_u8(a,uint32(d)+1))
if gF==58{cN=d+1
goto ah
}
A=0
goto d
aK:n=0
dv=int32(*_i8(a,uint32(z)))
bs=dv-48
if 9<uint32(bs){b=n
goto a
}
dw=int32(*_i8(a,uint32(z)+1))
if 9<uint32(dw-48){goto aL
}
if dv==48{b=n
goto a
}
gQ=int32(*_i8(a,uint32(z)+2))
dx=48
av=gQ-dx
R=10
dy=bs*R+dw-dx
gR=base.B2i32(uint32(av)<uint32(R))
if uint32(av)<uint32(R){goto aM
}
bt=dy
aN:if 255<uint32(bt){b=n
goto a
}
if uint32(av)<uint32(R){goto aO
}
dz=2
aP:dA=bt
dB=dz
aQ: *_u8(a,uint32(e)+12)=uint8(dA)
aw=z+dB
gS=int32(*_u8(a,uint32(aw)))
if gS!=46{b=n
goto a
}
dC=aw+1
dD=int32(*_i8(a,uint32(dC)))
bu=dD-48
if 9<uint32(bu){b=n
goto a
}
dE=int32(*_i8(a,uint32(aw)+2))
if 9<uint32(dE-48){goto aR
}
if dD==48{b=n
goto a
}
gT=int32(*_i8(a,uint32(aw)+3))
dF=48
ax=gT-dF
S=10
dG=bu*S+dE-dF
gU=base.B2i32(uint32(ax)<uint32(S))
if uint32(ax)<uint32(S){goto aS
}
bv=dG
aT:if 255<uint32(bv){b=n
goto a
}
if uint32(ax)<uint32(S){goto aU
}
dH=2
aV:dI=bv
dJ=dH
aW: *_u8(a,uint32(e)+13)=uint8(dI)
ay=dJ+dC
gV=int32(*_u8(a,uint32(ay)))
if gV!=46{b=n
goto a
}
dK=ay+1
dL=int32(*_i8(a,uint32(dK)))
bw=dL-48
if 9<uint32(bw){b=n
goto a
}
dM=int32(*_i8(a,uint32(ay)+2))
if 9<uint32(dM-48){goto aX
}
if dL==48{b=n
goto a
}
gW=int32(*_i8(a,uint32(ay)+3))
dN=48
az=gW-dN
T=10
dO=bw*T+dM-dN
gX=base.B2i32(uint32(az)<uint32(T))
if uint32(az)<uint32(T){goto aY
}
bx=dO
aZ:if 255<uint32(bx){b=n
goto a
}
if uint32(az)<uint32(T){goto a0
}
dP=2
a1:dQ=bx
dR=dP
a2: *_u8(a,uint32(e)+14)=uint8(dQ)
aA=dR+dK
gY=int32(*_u8(a,uint32(aA)))
if gY!=46{b=n
goto a
}
dS=aA+1
dT=int32(*_i8(a,uint32(dS)))
by=dT-48
if 9<uint32(by){b=n
goto a
}
dU=int32(*_i8(a,uint32(aA)+2))
if uint32(dU-48)<=9{goto a3
}
dY=by
dZ=1
a4: *_u8(a,uint32(e)+15)=uint8(dY)
g1=int32(*_u8(a,uint32(dS+dZ)))
b=base.B2i32(g1==0)
goto a
w:p=p+1
v=dt
bk=ds
y=du
goto ai
a5:gP=int32(*_u8(a,uint32(bn)+1))
ds=gP
dt=bn+1
du=y
goto w
i:dk=int32(*_u16(a,uint32(r)))
f=8
gH=dk<<(uint(f)%32)|int32(uint32(dk)>>(uint(f)%32))
*_u16(a,uint32(e))=uint16(gH)
dl=int32(*_u16(a,uint32(r)+2))
gI=dl<<(uint(f)%32)|int32(uint32(dl)>>(uint(f)%32))
*_u16(a,uint32(e)+2)=uint16(gI)
dm=int32(*_u16(a,uint32(r)+4))
gJ=dm<<(uint(f)%32)|int32(uint32(dm)>>(uint(f)%32))
*_u16(a,uint32(e)+4)=uint16(gJ)
dn=int32(*_u16(a,uint32(r)+6))
gK=dn<<(uint(f)%32)|int32(uint32(dn)>>(uint(f)%32))
*_u16(a,uint32(e)+6)=uint16(gK)
do=int32(*_u16(a,uint32(r)+8))
gL=do<<(uint(f)%32)|int32(uint32(do)>>(uint(f)%32))
*_u16(a,uint32(e)+8)=uint16(gL)
dp=int32(*_u16(a,uint32(r)+10))
gM=dp<<(uint(f)%32)|int32(uint32(dp)>>(uint(f)%32))
*_u16(a,uint32(e)+10)=uint16(gM)
dq=int32(*_u16(a,uint32(r)+12))
gN=dq<<(uint(f)%32)|int32(uint32(dq)>>(uint(f)%32))
*_u16(a,uint32(e)+12)=uint16(gN)
dr=int32(*_u16(a,uint32(r)+14))
gO=dr<<(uint(f)%32)|int32(uint32(dr)>>(uint(f)%32))
*_u16(a,uint32(e)+14)=uint16(gO)
if au==0{goto aK
}
A=1
goto d
x:de=1
br=r+bq<<(uint(de)%32)
df=(Q-bq)<<(uint(de)%32)+2
if df!=0{goto a6
}
a7:if 6<Q{z=as
au=at
goto i
}
dg=1
dh=7-Q
if dh<=dg{goto a8
}
di=dh
a9:dj=di<<1
if dj==0{z=as
au=at
goto i
}
base.MemoryFill(m,br,int32(0),dj)
z=as
au=at
goto i
j: *_u16(a,uint32(r|p&7<<1))=uint16(ap)
bn=v+aq
ar=int32(*_u8(a,uint32(bn)))
if ar==0{goto ba
}
bo=0
if p==7{b=bo
goto a
}
if ar==58{goto a5
}
if ar!=46{b=bo
goto a
}
if base.B2i32(y<0)&base.B2i32(uint32(p)<=5)!=0{b=bo
goto a
}
da=1
db=p+da
gG=0
*_u16(a,uint32(r|db&7<<(uint(da)%32)))=uint16(gG)
bp=db
y:dc=0
dd=base.B2i32(ar==dc)
if y<dc{z=v
au=dd
goto i
}
Q=bp
as=v
at=dd
bq=y
goto x
z:cZ=4
c0=cY+bl<<(uint(cZ)%32)
c1=int32(*_i8(a,uint32(v)+2))
c2=c1-48
if 10<=uint32(c2){goto bb
}
c4=c2
bc:c5=c0<<(uint(cZ)%32)+c4
c6=int32(*_i8(a,uint32(v)+3))
c7=c6-48
if 10<=uint32(c7){goto bd
}
c9=c7
be:ap=c5<<4+c9
aq=4
goto j
bf:cY=cU-87
goto z
aj:cP=base.I32_extend8_s(bk)
cQ=cP-48
if 10<=uint32(cQ){goto bg
}
bl=cQ
bh:cS=int32(*_i8(a,uint32(v)+1))
cT=cS-48
if uint32(cT)<10{cY=cT
goto z
}
cU=cS|32
if uint32(cU-97)<=5{goto bf
}
ap=bl
aq=1
goto j
bg:cR=cP|32
if 5<uint32(cR-97){goto al
}
bl=cR-87
goto bh
ak:Q=p
as=cW
at=bm
bq=p
goto x
bi:ap=c5
aq=3
goto j
bj:ap=c0
aq=2
goto j
bb:c3=c1|32
if 5<uint32(c3-97){goto bj
}
c4=c3-87
goto bc
bd:c8=c6|32
if 5<uint32(c8-97){goto bi
}
c9=c8-87
goto be
ba:if 0<=y{bp=p
goto y
}
if p==7{bp=p
goto y
}
A=0
goto d
a6:base.MemoryCopy(m,br-Q<<1+14,br,df)
goto a7
a8:di=dg
goto a9
aL:dA=bs
dB=1
goto aQ
aM:bt=av+dy*R
goto aN
aO:dz=3
goto aP
aR:dI=bu
dJ=1
goto aW
aS:bv=ax+dG*S
goto aT
aU:dH=3
goto aV
aX:dQ=bw
dR=1
goto a2
aY:bx=az+dO*T
goto aZ
a0:dP=3
goto a1
a3:if dT==48{b=n
goto a
}
gZ=int32(*_i8(a,uint32(aA)+3))
dV=48
aB=gZ-dV
U=10
dW=by*U+dU-dV
g0=base.B2i32(uint32(aB)<uint32(U))
if uint32(aB)<uint32(U){goto bk
}
bz=dW
bl:if 255<uint32(bz){b=n
goto a
}
if uint32(aB)<uint32(U){goto bm
}
dX=2
bn:dY=bz
dZ=dX
goto a4
bk:bz=aB+dW*U
goto bl
bm:dX=3
goto bn
S:g2=2
*_u16(a,uint32(k))=uint16(g2)
d0=base.I32_wrap_i64(a0)
d1=8
g3=(d0<<(uint(d1)%32)|int32(uint32(d0)>>(uint(d1)%32)))&65535
*_u16(a,uint32(k)+2)=uint16(g3)
*_i32(a,uint32(a9))=32
E=0
goto f
b:D=c
goto e
U:ex=int32(*_u8(a,uint32(d)))
if ex==58{goto bo
}
ey=d
bp:q=0
w=ey
bI=ex
B= -1
bq:ez=0
if base.B2i32(bI&255==58)&base.B2i32(B<ez)==ez{goto br
}
bK=1
eG=0
*_u16(a,uint32(s|q&7<<(uint(bK)%32)))=uint16(eG)
eH=w+bK
eI=int32(*_u8(a,uint32(w)+1))
if eI==eG{goto bs
}
if q!=7{fd=eI
fe=eH
ff=q
goto A
}
bt:D=0
goto e
T:d2=int32(*_i8(a,uint32(d)))
bA=d2-48
if 9<uint32(bA){c=h
goto b
}
d3=int32(*_i8(a,uint32(d)+1))
if 9<uint32(d3-48){goto bu
}
if d2==48{c=h
goto b
}
g5=int32(*_i8(a,uint32(d)+2))
d4=48
aC=g5-d4
V=10
d5=bA*V+d3-d4
g6=base.B2i32(uint32(aC)<uint32(V))
if uint32(aC)<uint32(V){goto bv
}
bB=d5
bw:if 255<uint32(bB){c=h
goto b
}
if uint32(aC)<uint32(V){goto bx
}
d6=2
by:d7=bB
d8=d6
bz: *_u8(a,uint32(g))=uint8(d7)
aD=d+d8
g7=int32(*_u8(a,uint32(aD)))
if g7!=46{c=h
goto b
}
d9=aD+1
ea=int32(*_i8(a,uint32(d9)))
bC=ea-48
if 9<uint32(bC){c=h
goto b
}
eb=int32(*_i8(a,uint32(aD)+2))
if 9<uint32(eb-48){goto bA
}
if ea==48{c=h
goto b
}
g8=int32(*_i8(a,uint32(aD)+3))
ec=48
aE=g8-ec
W=10
ed=bC*W+eb-ec
g9=base.B2i32(uint32(aE)<uint32(W))
if uint32(aE)<uint32(W){goto bB
}
bD=ed
bC:if 255<uint32(bD){c=h
goto b
}
if uint32(aE)<uint32(W){goto bD
}
ee=2
bE:ef=bD
eg=ee
bF: *_u8(a,uint32(g)+1)=uint8(ef)
aF=eg+d9
ha=int32(*_u8(a,uint32(aF)))
if ha!=46{c=h
goto b
}
eh=aF+1
ei=int32(*_i8(a,uint32(eh)))
bE=ei-48
if 9<uint32(bE){c=h
goto b
}
ej=int32(*_i8(a,uint32(aF)+2))
if 9<uint32(ej-48){goto bG
}
if ei==48{c=h
goto b
}
hb=int32(*_i8(a,uint32(aF)+3))
ek=48
aG=hb-ek
X=10
el=bE*X+ej-ek
hc=base.B2i32(uint32(aG)<uint32(X))
if uint32(aG)<uint32(X){goto bH
}
bF=el
bI:if 255<uint32(bF){c=h
goto b
}
if uint32(aG)<uint32(X){goto bJ
}
em=2
bK:en=bF
eo=em
bL: *_u8(a,uint32(g)+2)=uint8(en)
aH=eo+eh
hd=int32(*_u8(a,uint32(aH)))
if hd!=46{c=h
goto b
}
ep=aH+1
eq=int32(*_i8(a,uint32(ep)))
bG=eq-48
if 9<uint32(bG){c=h
goto b
}
er=int32(*_i8(a,uint32(aH)+2))
if uint32(er-48)<=9{goto bM
}
ev=bG
ew=1
bN: *_u8(a,uint32(g)+3)=uint8(ev)
hg=int32(*_u8(a,uint32(ep+ew)))
D=base.B2i32(hg==0)
goto e
bu:d7=bA
d8=1
goto bz
bv:bB=aC+d5*V
goto bw
bx:d6=3
goto by
bA:ef=bC
eg=1
goto bF
bB:bD=aE+ed*W
goto bC
bD:ee=3
goto bE
bG:en=bE
eo=1
goto bL
bH:bF=aG+el*X
goto bI
bJ:em=3
goto bK
bM:if eq==48{c=h
goto b
}
he=int32(*_i8(a,uint32(aH)+3))
es=48
aI=he-es
Y=10
et=bG*Y+er-es
hf=base.B2i32(uint32(aI)<uint32(Y))
if uint32(aI)<uint32(Y){goto bO
}
bH=et
bP:if 255<uint32(bH){c=h
goto b
}
if uint32(aI)<uint32(Y){goto bQ
}
eu=2
bR:ev=bH
ew=eu
goto bN
bO:bH=aI+et*Y
goto bP
bQ:eu=3
goto bR
bo:hh=int32(*_u8(a,uint32(d)+1))
if hh==58{ey=d+1
goto bp
}
D=0
goto e
bS:o=0
fg=int32(*_i8(a,uint32(C)))
bQ=fg-48
if 9<uint32(bQ){c=o
goto b
}
fh=int32(*_i8(a,uint32(C)+1))
if 9<uint32(fh-48){goto bT
}
if fg==48{c=o
goto b
}
hs=int32(*_i8(a,uint32(C)+2))
fi=48
aP=hs-fi
aa=10
fj=bQ*aa+fh-fi
ht=base.B2i32(uint32(aP)<uint32(aa))
if uint32(aP)<uint32(aa){goto bU
}
bR=fj
bV:if 255<uint32(bR){c=o
goto b
}
if uint32(aP)<uint32(aa){goto bW
}
fk=2
bX:fl=bR
fm=fk
bY: *_u8(a,uint32(g)+12)=uint8(fl)
aQ=C+fm
hu=int32(*_u8(a,uint32(aQ)))
if hu!=46{c=o
goto b
}
fn=aQ+1
fo=int32(*_i8(a,uint32(fn)))
bS=fo-48
if 9<uint32(bS){c=o
goto b
}
fp=int32(*_i8(a,uint32(aQ)+2))
if 9<uint32(fp-48){goto bZ
}
if fo==48{c=o
goto b
}
hv=int32(*_i8(a,uint32(aQ)+3))
fq=48
aR=hv-fq
ab=10
fr=bS*ab+fp-fq
hw=base.B2i32(uint32(aR)<uint32(ab))
if uint32(aR)<uint32(ab){goto b0
}
bT=fr
b1:if 255<uint32(bT){c=o
goto b
}
if uint32(aR)<uint32(ab){goto b2
}
fs=2
b3:ft=bT
fu=fs
b4: *_u8(a,uint32(g)+13)=uint8(ft)
aS=fu+fn
hx=int32(*_u8(a,uint32(aS)))
if hx!=46{c=o
goto b
}
fv=aS+1
fw=int32(*_i8(a,uint32(fv)))
bU=fw-48
if 9<uint32(bU){c=o
goto b
}
fx=int32(*_i8(a,uint32(aS)+2))
if 9<uint32(fx-48){goto b5
}
if fw==48{c=o
goto b
}
hy=int32(*_i8(a,uint32(aS)+3))
fy=48
aT=hy-fy
ac=10
fz=bU*ac+fx-fy
hz=base.B2i32(uint32(aT)<uint32(ac))
if uint32(aT)<uint32(ac){goto b6
}
bV=fz
b7:if 255<uint32(bV){c=o
goto b
}
if uint32(aT)<uint32(ac){goto b8
}
fA=2
b9:fB=bV
fC=fA
ca: *_u8(a,uint32(g)+14)=uint8(fB)
aU=fC+fv
hA=int32(*_u8(a,uint32(aU)))
if hA!=46{c=o
goto b
}
fD=aU+1
fE=int32(*_i8(a,uint32(fD)))
bW=fE-48
if 9<uint32(bW){c=o
goto b
}
fF=int32(*_i8(a,uint32(aU)+2))
if uint32(fF-48)<=9{goto cb
}
fJ=bW
fK=1
cc: *_u8(a,uint32(g)+15)=uint8(fJ)
hD=int32(*_u8(a,uint32(fD+fK)))
c=base.B2i32(hD==0)
goto b
A:q=q+1
w=fe
bI=fd
B=ff
goto bq
cd:hr=int32(*_u8(a,uint32(bL)+1))
fd=hr
fe=bL+1
ff=B
goto A
k:e5=int32(*_u16(a,uint32(s)))
i=8
hj=e5<<(uint(i)%32)|int32(uint32(e5)>>(uint(i)%32))
*_u16(a,uint32(g))=uint16(hj)
e6=int32(*_u16(a,uint32(s)+2))
hk=e6<<(uint(i)%32)|int32(uint32(e6)>>(uint(i)%32))
*_u16(a,uint32(g)+2)=uint16(hk)
e7=int32(*_u16(a,uint32(s)+4))
hl=e7<<(uint(i)%32)|int32(uint32(e7)>>(uint(i)%32))
*_u16(a,uint32(g)+4)=uint16(hl)
e8=int32(*_u16(a,uint32(s)+6))
hm=e8<<(uint(i)%32)|int32(uint32(e8)>>(uint(i)%32))
*_u16(a,uint32(g)+6)=uint16(hm)
e9=int32(*_u16(a,uint32(s)+8))
hn=e9<<(uint(i)%32)|int32(uint32(e9)>>(uint(i)%32))
*_u16(a,uint32(g)+8)=uint16(hn)
fa=int32(*_u16(a,uint32(s)+10))
ho=fa<<(uint(i)%32)|int32(uint32(fa)>>(uint(i)%32))
*_u16(a,uint32(g)+10)=uint16(ho)
fb=int32(*_u16(a,uint32(s)+12))
hp=fb<<(uint(i)%32)|int32(uint32(fb)>>(uint(i)%32))
*_u16(a,uint32(g)+12)=uint16(hp)
fc=int32(*_u16(a,uint32(s)+14))
hq=fc<<(uint(i)%32)|int32(uint32(fc)>>(uint(i)%32))
*_u16(a,uint32(g)+14)=uint16(hq)
if aO==0{goto bS
}
D=1
goto e
B:eZ=1
bP=s+bO<<(uint(eZ)%32)
e0=(Z-bO)<<(uint(eZ)%32)+2
if e0!=0{goto ce
}
cf:if 6<Z{C=aM
aO=aN
goto k
}
e1=1
e2=7-Z
if e2<=e1{goto cg
}
e3=e2
ch:e4=e3<<1
if e4==0{C=aM
aO=aN
goto k
}
base.MemoryFill(m,bP,int32(0),e4)
C=aM
aO=aN
goto k
l: *_u16(a,uint32(s|q&7<<1))=uint16(aJ)
bL=w+aK
aL=int32(*_u8(a,uint32(bL)))
if aL==0{goto ci
}
bM=0
if q==7{c=bM
goto b
}
if aL==58{goto cd
}
if aL!=46{c=bM
goto b
}
if base.B2i32(B<0)&base.B2i32(uint32(q)<=5)!=0{c=bM
goto b
}
eV=1
eW=q+eV
hi=0
*_u16(a,uint32(s|eW&7<<(uint(eV)%32)))=uint16(hi)
bN=eW
C:eX=0
eY=base.B2i32(aL==eX)
if B<eX{C=w
aO=eY
goto k
}
Z=bN
aM=w
aN=eY
bO=B
goto B
D:eK=4
eL=eJ+bJ<<(uint(eK)%32)
eM=int32(*_i8(a,uint32(w)+2))
eN=eM-48
if 10<=uint32(eN){goto cj
}
eP=eN
ck:eQ=eL<<(uint(eK)%32)+eP
eR=int32(*_i8(a,uint32(w)+3))
eS=eR-48
if 10<=uint32(eS){goto cl
}
eU=eS
cm:aJ=eQ<<4+eU
aK=4
goto l
cn:eJ=eF-87
goto D
br:eA=base.I32_extend8_s(bI)
eB=eA-48
if 10<=uint32(eB){goto co
}
bJ=eB
cp:eD=int32(*_i8(a,uint32(w)+1))
eE=eD-48
if uint32(eE)<10{eJ=eE
goto D
}
eF=eD|32
if uint32(eF-97)<=5{goto cn
}
aJ=bJ
aK=1
goto l
co:eC=eA|32
if 5<uint32(eC-97){goto bt
}
bJ=eC-87
goto cp
bs:Z=q
aM=eH
aN=bK
bO=q
goto B
cq:aJ=eQ
aK=3
goto l
cr:aJ=eL
aK=2
goto l
cj:eO=eM|32
if 5<uint32(eO-97){goto cr
}
eP=eO-87
goto ck
cl:eT=eR|32
if 5<uint32(eT-97){goto cq
}
eU=eT-87
goto cm
ci:if 0<=B{bN=q
goto C
}
if q==7{bN=q
goto C
}
D=0
goto e
ce:base.MemoryCopy(m,bP-Z<<1+14,bP,e0)
goto cf
cg:e3=e1
goto ch
bT:fl=bQ
fm=1
goto bY
bU:bR=aP+fj*aa
goto bV
bW:fk=3
goto bX
bZ:ft=bS
fu=1
goto b4
b0:bT=aR+fr*ab
goto b1
b2:fs=3
goto b3
b5:fB=bU
fC=1
goto ca
b6:bV=aT+fz*ac
goto b7
b8:fA=3
goto b9
cb:if fE==48{c=o
goto b
}
hB=int32(*_i8(a,uint32(aU)+3))
fG=48
aV=hB-fG
ad=10
fH=bW*ad+fF-fG
hC=base.B2i32(uint32(aV)<uint32(ad))
if uint32(aV)<uint32(ad){goto cs
}
bX=fH
ct:if 255<uint32(bX){c=o
goto b
}
if uint32(aV)<uint32(ad){goto cu
}
fI=2
cv:fJ=bX
fK=fI
goto cc
cs:bX=aV+fH*ad
goto ct
cu:fI=3
goto cv
V:hE=1
*_u16(a,uint32(k))=uint16(hE)
fL=base.I32_wrap_i64(a0)
fM=8
hF=(fL<<(uint(fM)%32)|int32(uint32(fL)>>(uint(fM)%32)))&65535
*_u16(a,uint32(k)+2)=uint16(hF)
*_i32(a,uint32(a9))=16
E=0
goto f
W:aW= -1
F= *_i32(a,uint32(u)+8)
if F==0{E=aW
goto f
}
*_i32(a,uint32(u))=d
*_i32(a,uint32(u)+4)=F+20
Fn10898(m,0,2,8632635,u)
a=m.M
hI=m.ExcPending
if hI!=0{goto c
}
hJ=int32(*_u8(a,uint32(F)+4))
if hJ&64!=0{E=aW
goto f
}
hK= *_i32(a,uint32(F))
fN=hK-1
*_i32(a,uint32(F))=fN
if fN!=0{E=aW
goto f
}
Fn11415(m,F)
a=m.M
hL=m.ExcPending
if hL!=0{goto c
}
E=aW
goto f
E: *_i32(a,uint32(a9))=fO
fP=base.I32_wrap_i64(a0)
fQ=8
hN=(fP<<(uint(fQ)%32)|int32(uint32(fP)>>(uint(fQ)%32)))&65535
*_u16(a,uint32(k)+2)=uint16(hN)
bY=0
fR= *_i32(a,uint32(aX))
if fR==bY{fW=bY
goto ab
}
fS=fR
fT=bY
goto Z
X:h7= *_i64(a,uint32(x)+8)
*_i64(a,uint32(k)+8)=h7
h8= *_i64(a,uint32(x))
*_i64(a,uint32(k))=h8
fO=16
goto E
Y:h3= *_i64(a,uint32(x)+24)
*_i64(a,uint32(k)+24)=h3
h4= *_i64(a,uint32(x)+16)
*_i64(a,uint32(k)+16)=h4
h5= *_i64(a,uint32(x)+8)
*_i64(a,uint32(k)+8)=h5
h6= *_i64(a,uint32(x))
*_i64(a,uint32(k))=h6
fO=32
goto E
ac:hR= *_i32(a,uint32(j)+12)
aY=j+16
fY=hR
goto n
o:b0=0
base.MemoryFill(m,t+12,b0,int32(68))
*_i32(a,uint32(t)+48)=fZ
*_i32(a,uint32(t)+36)=gd
*_i32(a,uint32(t)+32)=a5+20
f1=8
*_i32(a,uint32(t)+8)=f1
*_i32(a,uint32(t)+40)=fY
*_i32(a,uint32(t)+28)=aY
*_u8(a,uint32(t)+12)=uint8(base.B2i32(aY!=b0))
hY=Fn11214(m,G,7,b0,t+f1)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto c
}
if hY!=0{b1= -1
goto p
}
h0= *_i32(a,uint32(t)+72)
b1=h0
goto p
}
func Fn9315(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var G,u,ac,ad,T,ae,p,e,H,bb,c,v,ck,cl,bc,bd int32
var cm,cn,af,I,co,ag,ah,ai,be,bf,bg,aj,bh,ak,bi,al int32
var cp,f,bj,i,am,j,bk,bl,bm,w,an,U,cq,x,bn,cr int32
var cs,bo,ct,bp,ao,ap,aq,ar,bq,cu,as,br,at,q,J,cv int32
var cw,bs,bt,cx,cy,bu,y,V,bv,au,av,aw,bw,bx,by,ax int32
var bz,ay,K,cz,bA,cA,cB,cC,cD,az,bB,W,cE,cF,bC,aA int32
var cG,bD,X,cH,r,aB,b,z,cI,cJ,bE,bF,cK,cL,aC,L int32
var cM,aD,aE,aF,bG,bH,bI,aG,bJ,aH,bK,aI,cN,g,bL,k int32
var aJ,l,bM,bN,bO,A,aK,Y,cO,B,bP,cP,cQ,bQ,cR,bR int32
var aL,aM,aN,aO,bS,cS,aP,bT,aQ,s,N,cT,cU,bU,bV,cV int32
var cW,bW,C,Z,aR,aS,bX,aT,bY,cX,O,d,cY,cZ,bZ,b0 int32
var c0,c1,aU,P,c2,aV,aW,aX,b1,b2,b3,aY,b4,aZ,b5,a0 int32
var c3,h,b6,n,a1,o,b7,b8,b9,D,a2,aa,c4,E,ca,c5 int32
var c6,cb,c7,cc,a3,a4,a5,a6,cd,c8,a7,ce,a8,t,Q,c9 int32
var da,cf,cg,db,dc,ch,F,ab,a9,R,S,dd,ci,de,ba,df int32
var dg,cj int32
var dh,di,dj int64
G= *_i32(a,uint32(l0)+16)
if uint32(l2)<uint32(G){goto p
}
if uint32(G)<uint32(l2){goto g
}
au=0
if G==au{ay=au
goto i
}
av=l0+20
aw=l1
bw=G
q:bx=int32(*_u8(a,uint32(av)))
by=int32(*_u8(a,uint32(aw)))
if bx==by{goto r
}
ay=bx-by
i:if ay!=0{goto g
}
dh= *_i64(a,uint32(l5))
*_i64(a,uint32(l5))=dh+1
if 2<=uint32(l4){goto s
}
if l4==0{goto t
}
cC=int32(*_u8(a,uint32(l3)))
cD= *_i32(a,uint32(cC<<2)+uint32(_consts[49]))
cj=cD
u:return cj
g:df=int32(*_u8(a,uint32(l0)+4))
if df&64!=0{goto v
}
dg= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=dg+1
return l0
w:O=0
d=p
x:switch l2{case 0:ab=d
goto j
case 1:goto y
default:}
bZ=e-d
if uint32(bZ)<uint32(l2){goto a
}
b0=0
if base.B2i32(base.B2i32(uint32(l2)<9)==b0)&base.B2i32(1023<uint32(bZ))==b0{goto z
}
a0=0
c3=m.G0
h=c3-1024
m.G0=h
b6=l2-1
if uint32(e-d)<=uint32(b6){goto A
}
n=l2+1
a1= -1024
B:o=h+a1
*_i32(a,uint32(o+1052))=n
*_i32(a,uint32(o+1048))=n
*_i32(a,uint32(o+1044))=n
*_i32(a,uint32(o+1040))=n
*_i32(a,uint32(o+1036))=n
*_i32(a,uint32(o+1032))=n
*_i32(a,uint32(o+1028))=n
*_i32(a,uint32(o+1024))=n
b7=a1+32
if b7!=0{a1=b7
goto B
}
b8=3
b9=l2&b8
if uint32(b8)<=uint32(b6){goto C
}
a4=a0
D:a5=l2-a4
a6=l1+a4
cd=b9
E:c8=int32(*_u8(a,uint32(a6)))
*_i32(a,uint32(h+c8<<2))=a5
a7=1
ce=cd-a7
if ce!=0{a5=a5-a7
a6=a6+a7
cd=ce
goto E
}
F:a8=e-l2
if uint32(a8)<uint32(d){goto G
}
t=d
H:Q=0
I:c9=int32(*_u8(a,uint32(l1+Q)))
da=int32(*_u8(a,uint32(t+Q)))
if c9!=da{goto J
}
cf=Q+1
if l2!=cf{Q=cf
goto I
}
F=t
b:m.G0=h+1024
ab=F
j:if ab==0{goto a
}
a9=ab
K:if O==0{goto L
}
ba=O
M:if l2!=0{goto N
}
O:dj= *_i64(a,uint32(l5))
*_i64(a,uint32(l5))=dj+1
O=ba
d=l2+a9
goto x
c:if v==0{goto g
}
az=l4-l2
if uint32(l2)<uint32(l4){goto P
}
cF= *_i32(a,uint32(l0)+16)
bC=cF+az*v
aA=Fn11462(m,(bC+28)&-8)
a=m.M
cG=m.ExcPending
if cG!=0{goto h
}
*_i64(a,uint32(aA)+8)=0
*_i64(a,uint32(aA))=94489280513
bD=bC
X=aA
Q: *_i32(a,uint32(X)+16)=bD
cH= *_i32(a,uint32(l0)+16)
r=p+cH
aB=r+(0-l2)
b=p
z=X+20
R:switch l2{case 0:Z=b
goto k
case 1:goto S
default:}
bE=r-b
if uint32(bE)<uint32(l2){goto d
}
bF=0
if base.B2i32(base.B2i32(uint32(l2)<9)==bF)&base.B2i32(1023<uint32(bE))==bF{goto T
}
aI=0
cN=m.G0
g=cN-1024
m.G0=g
bL=l2-1
if uint32(r-b)<=uint32(bL){goto U
}
k=l2+1
aJ= -1024
V:l=g+aJ
*_i32(a,uint32(l+1052))=k
*_i32(a,uint32(l+1048))=k
*_i32(a,uint32(l+1044))=k
*_i32(a,uint32(l+1040))=k
*_i32(a,uint32(l+1036))=k
*_i32(a,uint32(l+1032))=k
*_i32(a,uint32(l+1028))=k
*_i32(a,uint32(l+1024))=k
bM=aJ+32
if bM!=0{aJ=bM
goto V
}
bN=3
bO=l2&bN
if uint32(bN)<=uint32(bL){goto W
}
aM=aI
X:aN=l2-aM
aO=l1+aM
bS=bO
Y:cS=int32(*_u8(a,uint32(aO)))
*_i32(a,uint32(g+cS<<2))=aN
aP=1
bT=bS-aP
if bT!=0{aN=aN-aP
aO=aO+aP
bS=bT
goto Y
}
Z:aQ=r-l2
if uint32(aQ)<uint32(b){goto aa
}
s=b
ab:N=0
ac:cT=int32(*_u8(a,uint32(l1+N)))
cU=int32(*_u8(a,uint32(s+N)))
if cT!=cU{goto ad
}
bU=N+1
if l2!=bU{N=bU
goto ac
}
C=s
e:m.G0=g+1024
Z=C
k:if Z==0{goto d
}
aR=Z
ae:aS=aR-b
if aS!=0{goto af
}
ag:bX=z+aS
if l4!=0{goto ah
}
ai:di= *_i64(a,uint32(l5))
*_i64(a,uint32(l5))=di+1
b=l2+aR
z=l4+bX
goto R
p:u=l2-2
ac=1
ad=l1+ac
T=l2-ac
ae=l1+T
p=l0+20
e=p+G
H=e-l2
bb=H+ac
if l2==l4{goto w
}
c=p
v=0
aj:switch l2{case 0:V=c
goto l
case 1:goto ak
default:}
bc=e-c
if uint32(bc)<uint32(l2){goto c
}
bd=0
if base.B2i32(base.B2i32(uint32(l2)<9)==bd)&base.B2i32(1023<uint32(bc))==bd{goto al
}
al=0
cp=m.G0
f=cp-1024
m.G0=f
bj=l2-1
if uint32(e-c)<=uint32(bj){goto am
}
i=l2+1
am= -1024
an:j=f+am
*_i32(a,uint32(j+1052))=i
*_i32(a,uint32(j+1048))=i
*_i32(a,uint32(j+1044))=i
*_i32(a,uint32(j+1040))=i
*_i32(a,uint32(j+1036))=i
*_i32(a,uint32(j+1032))=i
*_i32(a,uint32(j+1028))=i
*_i32(a,uint32(j+1024))=i
bk=am+32
if bk!=0{am=bk
goto an
}
bl=3
bm=l2&bl
if uint32(bl)<=uint32(bj){goto ao
}
ap=al
ap:aq=l2-ap
ar=l1+ap
bq=bm
aq:cu=int32(*_u8(a,uint32(ar)))
*_i32(a,uint32(f+cu<<2))=aq
as=1
br=bq-as
if br!=0{aq=aq-as
ar=ar+as
bq=br
goto aq
}
ar:at=e-l2
if uint32(at)<uint32(c){goto as
}
q=c
at:J=0
au:cv=int32(*_u8(a,uint32(l1+J)))
cw=int32(*_u8(a,uint32(q+J)))
if cv!=cw{goto av
}
bs=J+1
if l2!=bs{J=bs
goto au
}
y=q
f:m.G0=f+1024
V=y
l:if V==0{goto c
}
bv=V
aw:c=l2+bv
v=v+1
goto aj
ak:ck=int32(*_i8(a,uint32(l1)))
cl=Fn37982(m,c,ck,e-c)
a=m.M
V=cl
goto l
al:if uint32(H)<uint32(c){goto c
}
cm=int32(*_i8(a,uint32(l1)))
cn=int32(*_u8(a,uint32(ae)))
af=c
ax:I=Fn37982(m,af,cm,bb-af)
a=m.M
if I==0{goto c
}
co=int32(*_u8(a,uint32(I+T)))
if co==cn{goto ay
}
az:bi=I+1
if uint32(bi)<=uint32(H){af=bi
goto ax
}
goto c
ay:ag=0
if u==ag{ak=ag
goto m
}
ah=ad
ai=I+1
be=u
aA:bf=int32(*_u8(a,uint32(ah)))
bg=int32(*_u8(a,uint32(ai)))
if bf==bg{goto aB
}
ak=bf-bg
m:if ak==0{bv=I
goto aw
}
goto az
aB:aj=1
bh=be-aj
if bh!=0{ah=ah+aj
ai=ai+aj
be=bh
goto aA
}
ak=ag
goto m
am:y=al
goto f
ao:w=l2
an=al
aC:U=l1+an
cq=int32(*_u8(a,uint32(U)))
x=2
*_i32(a,uint32(f+cq<<(uint(x)%32)))=w
bn=1
cr=int32(*_u8(a,uint32(U+bn)))
*_i32(a,uint32(f+cr<<(uint(x)%32)))=w-bn
cs=int32(*_u8(a,uint32(U+x)))
*_i32(a,uint32(f+cs<<(uint(x)%32)))=w-x
bo=3
ct=int32(*_u8(a,uint32(U+bo)))
*_i32(a,uint32(f+ct<<(uint(x)%32)))=w-bo
bp=4
ao=an+bp
if l2&-4!=ao{w=w-bp
an=ao
goto aC
}
if bm==0{goto ar
}
ap=ao
goto ap
as:y=0
goto f
aD:y=bt
goto f
av:if l2==J{goto aE
}
bt=0
if q==at{y=bt
goto f
}
cx=int32(*_u8(a,uint32(q+l2)))
cy= *_i32(a,uint32(f+cx<<2))
bu=q+cy
if uint32(bu)<=uint32(at){q=bu
goto at
}
goto aD
aE:y=q
goto f
r:ax=1
bz=bw-ax
if bz!=0{av=av+ax
aw=aw+ax
bw=bz
goto q
}
ay=au
goto i
s:K=Fn11465(m,l4,1,24)
a=m.M
cz=m.ExcPending
if cz!=0{goto h
}
*_i32(a,uint32(K)+16)=l4
*_i64(a,uint32(K)+8)=0
*_i64(a,uint32(K))=94489280513
bA=K+20
if l4!=0{goto aF
}
aG:cA=0
*_u8(a,uint32(bA+l4))=uint8(cA)
return K
h:return 0
aF:base.MemoryCopy(m,bA,l3,l4)
goto aG
t:cB= *(*int32)(unsafe.Add(a,_consts[43]))
return cB
P:bB= *_i32(a,uint32(l0)+16)
W=Fn11476(m,v,az,(bB+28)&-8)
a=m.M
cE=m.ExcPending
if cE!=0{goto h
}
if W!=0{*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
bD=bB+az*v
X=W
goto Q
}
return 0
aH:if uint32(b)<uint32(r){goto aI
}
bY=z
aJ:cX=0
*_u8(a,uint32(bY))=uint8(cX)
return X
d:goto aH
S:cI=int32(*_i8(a,uint32(l1)))
cJ=Fn37982(m,b,cI,r-b)
a=m.M
Z=cJ
goto k
T:if uint32(aB)<uint32(b){goto d
}
cK=int32(*_i8(a,uint32(l1)))
cL=int32(*_u8(a,uint32(ae)))
aC=b
aK:L=Fn37982(m,aC,cK,aB+1-aC)
a=m.M
if L==0{goto d
}
cM=int32(*_u8(a,uint32(L+T)))
if cM==cL{goto aL
}
aM:bK=L+1
if uint32(bK)<=uint32(aB){aC=bK
goto aK
}
goto d
aL:aD=0
if u==aD{aH=aD
goto n
}
aE=ad
aF=L+1
bG=u
aN:bH=int32(*_u8(a,uint32(aE)))
bI=int32(*_u8(a,uint32(aF)))
if bH==bI{goto aO
}
aH=bH-bI
n:if aH==0{aR=L
goto ae
}
goto aM
aO:aG=1
bJ=bG-aG
if bJ!=0{aE=aE+aG
aF=aF+aG
bG=bJ
goto aN
}
aH=aD
goto n
U:C=aI
goto e
W:A=l2
aK=aI
aP:Y=l1+aK
cO=int32(*_u8(a,uint32(Y)))
B=2
*_i32(a,uint32(g+cO<<(uint(B)%32)))=A
bP=1
cP=int32(*_u8(a,uint32(Y+bP)))
*_i32(a,uint32(g+cP<<(uint(B)%32)))=A-bP
cQ=int32(*_u8(a,uint32(Y+B)))
*_i32(a,uint32(g+cQ<<(uint(B)%32)))=A-B
bQ=3
cR=int32(*_u8(a,uint32(Y+bQ)))
*_i32(a,uint32(g+cR<<(uint(B)%32)))=A-bQ
bR=4
aL=aK+bR
if l2&-4!=aL{A=A-bR
aK=aL
goto aP
}
if bO==0{goto Z
}
aM=aL
goto X
aa:C=0
goto e
aQ:C=bV
goto e
ad:if l2==N{goto aR
}
bV=0
if s==aQ{C=bV
goto e
}
cV=int32(*_u8(a,uint32(s+l2)))
cW= *_i32(a,uint32(g+cV<<2))
bW=s+cW
if uint32(bW)<=uint32(aQ){s=bW
goto ab
}
goto aQ
aR:C=s
goto e
af:base.MemoryCopy(m,z,b,aS)
goto ag
ah:base.MemoryCopy(m,bX,l3,l4)
goto ai
aI:aT=r-b
if aT!=0{goto aS
}
aT:bY=aT+z
goto aJ
aS:base.MemoryCopy(m,z,b,aT)
goto aT
aU:if O!=0{cj=O
goto u
}
goto g
a:goto aU
y:cY=int32(*_i8(a,uint32(l1)))
cZ=Fn37982(m,d,cY,e-d)
a=m.M
ab=cZ
goto j
z:if uint32(H)<uint32(d){goto a
}
c0=int32(*_i8(a,uint32(l1)))
c1=int32(*_u8(a,uint32(ae)))
aU=d
aV:P=Fn37982(m,aU,c0,bb-aU)
a=m.M
if P==0{goto a
}
c2=int32(*_u8(a,uint32(P+T)))
if c2==c1{goto aW
}
aX:b5=P+1
if uint32(b5)<=uint32(H){aU=b5
goto aV
}
goto a
aW:aV=0
if u==aV{aZ=aV
goto o
}
aW=ad
aX=P+1
b1=u
aY:b2=int32(*_u8(a,uint32(aW)))
b3=int32(*_u8(a,uint32(aX)))
if b2==b3{goto aZ
}
aZ=b2-b3
o:if aZ==0{a9=P
goto K
}
goto aX
aZ:aY=1
b4=b1-aY
if b4!=0{aW=aW+aY
aX=aX+aY
b1=b4
goto aY
}
aZ=aV
goto o
A:F=a0
goto b
C:D=l2
a2=a0
a0:aa=l1+a2
c4=int32(*_u8(a,uint32(aa)))
E=2
*_i32(a,uint32(h+c4<<(uint(E)%32)))=D
ca=1
c5=int32(*_u8(a,uint32(aa+ca)))
*_i32(a,uint32(h+c5<<(uint(E)%32)))=D-ca
c6=int32(*_u8(a,uint32(aa+E)))
*_i32(a,uint32(h+c6<<(uint(E)%32)))=D-E
cb=3
c7=int32(*_u8(a,uint32(aa+cb)))
*_i32(a,uint32(h+c7<<(uint(E)%32)))=D-cb
cc=4
a3=a2+cc
if l2&-4!=a3{D=D-cc
a2=a3
goto a0
}
if b9==0{goto F
}
a4=a3
goto D
G:F=0
goto b
a1:F=cg
goto b
J:if l2==Q{goto a2
}
cg=0
if t==a8{F=cg
goto b
}
db=int32(*_u8(a,uint32(t+l2)))
dc= *_i32(a,uint32(h+db<<2))
ch=t+dc
if uint32(ch)<=uint32(a8){t=ch
goto H
}
goto a1
a2:F=t
goto b
L:R= *_i32(a,uint32(l0)+16)
S=Fn11462(m,(R+28)&-8)
a=m.M
dd=m.ExcPending
if dd!=0{goto h
}
*_i32(a,uint32(S)+16)=R
*_i64(a,uint32(S)+8)=0
*_i64(a,uint32(S))=94489280513
ci=S+20
if R!=0{goto a3
}
a4:de=0
*_u8(a,uint32(R+ci))=uint8(de)
ba=S
goto M
a3:base.MemoryCopy(m,ci,p,R)
goto a4
N:base.MemoryCopy(m,ba+(a9-p)+20,l3,l2)
goto O
v:return l0
}
func Fn9863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aP,b,aQ,aR,aS,aT,O,P,v,Q,aU,aV,ah,aW,aX,R int32
var l,aY,aZ,a0,S,T,a1,ai,a2,U,V,a3,a4,a5,aj,ak int32
var a6,w,a7,a8,a9,ba,bb,x,p,y,bc,bd,be,bf,bg,z int32
var q,A,bh,bi,bj,W,e,B,c,bk,bl,al,bm,bn,bo,bp int32
var r,C,bq,br,bs,bt,am,D,an,bu,bv,bw,bx,E,ao,s int32
var by,ap,bz,X,bA,Y,Z,aq,bB,bC,bD,bE,aa,d,ab,ar int32
var as,F,at,au,n,av,ac,aw,g,bF,o,ax,bG,bH,bI,bJ int32
var ay,bK,bL,bM,G,az,H,aA,bN,bO,bP,bQ,bR,f,bS,aB int32
var aC,aD,bT,aE,aF,bU,bV,bW,bX,bY,bZ,aG,aH,t,aI,b0 int32
var b1,b2,b3,ad,b4,b5,b6,aJ,b7,b8,b9,ca,u,I,cb,h int32
var i,j,ae,af,J,K,L,k,aK,cc,cd,ce,aL,N,aM,cf int32
var cg,aN,aO,ag int32
var ch,ci,cj,ck float64
var cl int64
_,_,_,_,_,_,_,_=by,bL,bN,bY,b0,b2,b4,cf
aP=m.G0
b=aP-304
m.G0=b
aQ=int32(*_u8(a,uint32(l1)))
switch aQ-97{case 0,17:goto v
default:}
if l0!=0{goto w
}
if l2!=0{aj=1
goto g
}
h:aX=Fn37997(m,l0)
a=m.M
R=aX+1
l=Fn38022(m,R)
a=m.M
if l==0{goto i
}
if R==0{goto i
}
base.MemoryCopy(m,l,l0,R)
i:aY=Fn14105(m,l,b+160)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY== -1{goto x
}
a1= *_i32(a,uint32(b)+184)
if a1&61440!=40960{goto y
}
ch=Fn5990(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=base.I32_trunc_sat_f64_s(base.F64_mul(ch,float64(1e+06)))
a4=Fn9949(m,8432096,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
z=l
q=a4
z:A=Fn37934(m,q,8437053)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if l3==0{h=q
i=A
j=z
goto b
}
if A!=0{J=q
K=A
L=z
goto d
}
h=q
i=A
j=z
b:Fn38023(m,h)
a=m.M
ae=i
af=j
A:if ae!=0{k=ae
aK=af
goto j
}
aN=0
aO=af
B:Fn38023(m,aO)
a=m.M
ag=aN
k:m.G0=b+304
return ag
v:if l2!=0{goto C
}
aT=Fn37997(m,l0)
a=m.M
O=aT+1
P=Fn38022(m,O)
a=m.M
if P==0{goto l
}
if O==0{goto l
}
base.MemoryCopy(m,P,l0,O)
l:v=P
D:Q=Fn37934(m,v,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if l3==0{goto m
}
if Q==0{goto m
}
*_i32(a,uint32(l3))=v
ag=Q
goto k
C: *_i32(a,uint32(b)+148)=l2
*_i32(a,uint32(b)+144)=l0
aR=Fn9949(m,8610122,b+144)
a=m.M
aS=m.ExcPending
if aS==0{v=aR
goto D
}
a:return 0
m:Fn38023(m,v)
a=m.M
ag=Q
goto k
j:cc= *_i32(a,uint32(k)+68)
if cc<0{goto E
}
ce=Fn37920(m,k)
a=m.M
aL= *_i32(a,uint32(k)+56)
if ce==0{N=aL
goto n
}
Fn37921(m,k)
a=m.M
N=aL
n:if N<0{goto F
}
aM=N
G:cf=Fn14094(m,aM,6)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aN=k
aO=aK
goto B
d: *_i32(a,uint32(l3))=J
k=K
aK=L
goto j
o:c=Fn37934(m,B,9510924)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if l3==0{goto p
}
if c==0{goto p
}
*_i32(a,uint32(l3))=B
H:br= *_i32(a,uint32(c)+68)
if br<0{goto I
}
bt=Fn37920(m,c)
a=m.M
am= *_i32(a,uint32(c)+56)
if bt==0{D=am
goto q
}
Fn37921(m,c)
a=m.M
D=am
q:if D<0{goto J
}
an=D
K:bu=Fn14094(m,an,6)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu== -1{goto L
}
M:bx=m.G0
E=bx-16
m.G0=E
ao=8437053
s=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
by=base.B2i32(s==114)
if s==114{goto N
}
ap=268435456
O:bz=Fn37988(m,ao,43)
a=m.M
if bz!=0{goto P
}
X=ap
Q:bA=Fn37988(m,ao,120)
a=m.M
if bA!=0{goto R
}
Y=X
S:if s==114{goto T
}
Z=Y|4096
U:if s==119{goto V
}
aq=Z
W:bB= *_i32(a,uint32(c)+68)
if bB<0{goto X
}
bC= *_i32(a,uint32(c)+68)
bD=28255056
bE= *(*int32)(unsafe.Add(a,_consts[51]))
if bE!=bD{goto Y
}
Z:aa= *(*int32)(unsafe.Add(a,_consts[52]))
if bC&-1073741825==aa{H=0
goto e
}
d=c+68
ab= *_i32(a,uint32(d))
if ab!=0{goto aa
}
ar=aa
ab: *_i32(a,uint32(d))=ar
as=1
if ab==0{H=as
goto e
}
F= *_i32(a,uint32(d))
at=aa|1073741824
if F!=0{goto ac
}
au=at
ad: *_i32(a,uint32(d))=au
if F==0{H=as
goto e
}
n=F
ae:if n&1073741824==0{goto af
}
g=n
ag:bF=m.G0
o=bF-16
m.G0=o
ax= -100
ah:bG= *_i32(a,uint32(d))
if bG!=g{goto c
}
*_i32(a,uint32(o)+12)=0
bH= *_i32(a,uint32(d))
if bH!=g{goto c
}
*_i32(a,uint32(o)+12)=0
bI= *_i32(a,uint32(d))
if bI!=g{goto c
}
*_i32(a,uint32(o)+12)=0
bJ= *_i32(a,uint32(d))
if bJ!=g{goto c
}
*_i32(a,uint32(o)+12)=0
ay=ax+4
if ay!=0{ax=ay
goto ah
}
bK= *_i32(a,uint32(d))
if bK!=g{goto c
}
ai:bL=Fn38010(m,d,g,0)
a=m.M
bM= *_i32(a,uint32(d))
if bM==g{goto ai
}
c:m.G0=o+16
aj:G= *_i32(a,uint32(d))
if G!=0{goto ak
}
az=at
al: *_i32(a,uint32(d))=az
if G!=0{n=G
goto ae
}
H=1
e:aA=H
am:bN=Fn37926(m,c)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if e==0{goto an
}
f=Fn37934(m,e,8437053)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if f==0{goto f
}
aB= *_i32(a,uint32(f)+56)
aC= *_i32(a,uint32(c)+56)
if aB!=aC{goto ao
}
ap: *_i32(a,uint32(f)+56)= -1
bU= *_i32(a,uint32(f)+28)
*_i32(a,uint32(c)+28)=bU
cl= *_i64(a,uint32(f)+32)
*_i64(a,uint32(c)+32)=cl
bV= *_i32(a,uint32(f)+12)
*_i32(a,uint32(c)+12)=bV
bW= *_i32(a,uint32(f))
bX= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bW|bX&1
bY=Fn37923(m,f)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aq:aG=0
*_i32(a,uint32(c)+120)=aG
*_i32(a,uint32(c)+64)=aG
if aA==0{ad=c
goto r
}
aH=c+68
ar:t= *_i32(a,uint32(aH))
if t!=t{goto as
}
aI=0
at: *_i32(a,uint32(aH))=aI
if t!=t{goto ar
}
ad=c
r:m.G0=E+16
ae=ad
af=e
goto A
au: *_i32(a,uint32(b)+116)=l2
*_i32(a,uint32(b)+112)=l0
bi=Fn9949(m,8610122,b+112)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
W=0
e=w
B=bi
goto o
av:bd= *_i32(a,uint32(b)+184)
if bd&61440!=40960{goto au
}
ci=Fn5990(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+104)=l2
*_i32(a,uint32(b)+96)=l0
*_i32(a,uint32(b)+100)=base.I32_trunc_sat_f64_s(base.F64_mul(ci,float64(1e+06)))
bf=Fn9949(m,8609778,b+96)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
z=w
q=bf
goto z
s:y=Fn37934(m,p,8437053)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if l3==0{h=p
i=y
j=x
goto b
}
if y==0{h=p
i=y
j=x
goto b
}
J=p
K=y
L=x
goto d
g:ak=Fn37997(m,l2)
a=m.M
if 248<=aj+ak{goto aw
}
ax: *_i32(a,uint32(b)+132)=l2
*_i32(a,uint32(b)+128)=l0
w=Fn9949(m,8610122,b+128)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn14105(m,w,b+160)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!= -1{goto av
}
*_i32(a,uint32(b)+84)=l2
*_i32(a,uint32(b)+80)=l0
ba=Fn9949(m,8610122,b+80)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
x=w
p=ba
goto s
w:aV=Fn37997(m,l0)
a=m.M
ah=aV+1
if l2!=0{aj=ah
goto g
}
if ah<248{goto h
}
aW=0
*_u8(a,uint32(l0)+255)=uint8(aW)
goto h
x:a0=Fn37997(m,l0)
a=m.M
S=a0+1
T=Fn38022(m,S)
a=m.M
if T==0{goto t
}
if S==0{goto t
}
base.MemoryCopy(m,T,l0,S)
t:x=l
p=T
goto s
y:ai=1
a2=Fn37997(m,l0)
a=m.M
U=a2+ai
V=Fn38022(m,U)
a=m.M
if V==0{goto u
}
if U==0{goto u
}
base.MemoryCopy(m,V,l0,U)
u:W=ai
e=l
B=V
goto o
aw:a6=0
*_u8(a,uint32(l0-ak+255))=uint8(a6)
goto ax
p:Fn38023(m,B)
a=m.M
if c!=0{goto H
}
cj=Fn5990(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
al=base.I32_trunc_sat_f64_s(base.F64_mul(cj,float64(1e+06)))
if W==0{goto ay
}
*_i32(a,uint32(b)+56)=0
*_i32(a,uint32(b)+52)=al
*_i32(a,uint32(b)+48)=l0
bo=Fn9949(m,8432096,b+48)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
r=bo
az:C=Fn37934(m,r,8437053)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if l3==0{h=r
i=C
j=e
goto b
}
if C!=0{J=r
K=C
L=e
goto d
}
h=r
i=C
j=e
goto b
ay: *_i32(a,uint32(b)+72)=l2
*_i32(a,uint32(b)+68)=al
*_i32(a,uint32(b)+64)=l0
bm=Fn9949(m,8609778,b- -64)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
r=bm
goto az
aA:b4=Fn37923(m,c)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
ck=Fn5990(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aJ=base.I32_trunc_sat_f64_s(base.F64_mul(ck,float64(1e+06)))
if W==0{goto aB
}
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=aJ
*_i32(a,uint32(b)+16)=l0
b9=Fn9949(m,8432096,b+16)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
u=b9
aC:I=Fn37934(m,u,8437053)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if l3==0{h=u
i=I
j=e
goto b
}
if I!=0{J=u
K=I
L=e
goto d
}
h=u
i=I
j=e
goto b
I:bs= *_i32(a,uint32(c)+56)
D=bs
goto q
J: *(*int32)(unsafe.Add(a,_consts[2]))=8
an= -1
goto K
L:bw= *(*int32)(unsafe.Add(a,_consts[2]))
if bw==6{goto aA
}
goto M
N:ap=67108864
goto O
P:X=335544320
goto Q
R:Y=X|16384
goto S
T:Z=Y
goto U
V:aq=Z|32768
goto W
X:aA=0
goto am
Y:Fn37797(m)
a=m.M
goto Z
aa:ar=ab
goto ab
ac:au=F
goto ad
af:av=n|1073741824
ac= *_i32(a,uint32(d))
if n==ac{goto aD
}
aw=ac
aE: *_i32(a,uint32(d))=aw
if n!=ac{goto aj
}
g=av
goto ag
aD:aw=av
goto aE
ak:az=G
goto al
f:b2=Fn37923(m,c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
ad=0
goto r
aF:b0=Fn37923(m,f)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto f
an:bP= *_i32(a,uint32(c)+56)
*_i32(a,uint32(E))=(aq|base.B2i32(s==97))& -20481
bQ=Fn14043(m,bP,4,E)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if 0<=bQ{goto aq
}
goto f
ao:Fn37780(m)
a=m.M
aD=0
bT=m.Wasi_snapshot_preview1.Fd_renumber(m,aB,aC)
a=m.M
aE=bT&65535
if aE==aD{aF=aD
goto aG
}
*(*int32)(unsafe.Add(a,_consts[2]))=aE
aF= -1
aG:if aF<0{goto aF
}
goto ap
as:aI=t
goto at
aB: *_i32(a,uint32(b)+40)=l2
*_i32(a,uint32(b)+36)=aJ
*_i32(a,uint32(b)+32)=l0
b7=Fn9949(m,8609778,b+32)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
u=b7
goto aC
E:cd= *_i32(a,uint32(k)+56)
N=cd
goto n
F: *(*int32)(unsafe.Add(a,_consts[2]))=8
aM= -1
goto G
}
func Fn10651(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,aA,g,aB,e,x,aC,y,aD,aE,z,aF,c,A,B,j int32
var C,D,f,aG,aH,Q,aI,R,aJ,p,q,aK,S,k,T,aL int32
var aM,aN,U,aO,E,aP,F,V,i,h,G,H,aQ,I,W,X int32
var l,Y,aR,aS,aT,Z,aa,ab,ac,ad,aU,ae,aV,J,r,aW int32
var af,aX,aY,aZ,a0,a1,s,t,a2,ag,n,ah,ai,a3,u,o int32
var K,aj,ak,al,a4,am,an,ao,ap,aq,L,ar,as,at,au,a5 int32
var av,N,aw,a6,v,a7,a8,a9,ba,bb,ax,bc,O,w,bd,ay int32
var be,b,d,az int32
P=0
aA=m.G0
g=aA-1088
m.G0=g
if l1!=0{goto m
}
e=0
n: *_i64(a,uint32(l0)+4)=0
x= *_i32(a,uint32(l0)+16)
if x==0{goto e
}
if x==8993572{goto e
}
Fn11415(m,x)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(l0)+16)=0
e:y=l0+56
aD= *_i32(a,uint32(l0)+80)
if aD!=0{goto o
}
p:if e!=0{goto q
}
r:m.G0=g+1088
return
m:aB=Fn37997(m,l1)
a=m.M
e=aB
goto n
b:return
o:Fn13313(m,y)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
z=0
Fn13253(m,y,z,z,z)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto p
q:c=0
A=P
B=P
s:j=l1+c
C=int32(*_u8(a,uint32(j)))
D=base.I32_extend8_s(C)
f=1
switch C-58{case 0:goto t
default:case 7,21:goto u
case 10,42,45,54:goto v
case 12:goto w
case 18:goto x
case 20,22,25,56:b=c
d=f
goto a
case 26:goto y
case 39,53:Q=C
goto f
case 44:goto z
case 47:goto A
case 51:goto B
case 52:goto C
case 58:goto D
case 62:goto E
}
if A==0{goto F
}
*_i32(a,uint32(g)+16)=D
Fn10898(m,0,2,9005483,g+16)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
b=c
d=f
a:az=b+1
if uint32(az)<uint32(e){c=az
A=d
B=b^ -1
goto s
}
goto r
g: *_i32(a,uint32(g)+48)=D
Fn10898(m,0,2,8926537,g+48)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
b=c
d=f
goto a
h:b=e
d=f
goto a
v:ax=c+1
if uint32(e)<=uint32(ax){b=c
d=f
goto a
}
bc=int32(*_u8(a,uint32(l1+ax)))
if bc!=44{b=c
d=f
goto a
}
O=c+2
if uint32(e)<=uint32(O){b=O
d=f
goto a
}
w=O
G:bd=int32(*_u8(a,uint32(l1+w)))
if bd==58{b=w
d=f
goto a
}
ay=w+1
if e!=ay{w=ay
goto G
}
goto h
w:bb= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bb|16
b=c
d=f
goto a
A:ba= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ba|4
b=c
d=f
goto a
x:a9= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a9|8
b=c
d=f
goto a
C:a8= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a8|32
b=c
d=f
goto a
D:a1=int32(*_u8(a,uint32(j+1)))
if a1==44{goto H
}
*_i32(a,uint32(l0)+8)=200
v=c
c:a7= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a7|2
b=v
d=1
goto a
y:a0= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a0|1
b=c
d=f
goto a
B:aZ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aZ|256
b=c
d=f
goto a
E:aY= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aY|512
b=c
d=f
goto a
z:E=c+1
if uint32(e)<=uint32(E){goto g
}
aP=int32(*_u8(a,uint32(l1+E)))
if aP!=44{goto g
}
F=c+2
if uint32(e)<=uint32(F){goto I
}
V=F
i=E
J:h=V
K:G=l1+h
H=int32(*_u8(a,uint32(G)))
if H!=58{goto L
}
if uint32(e)<=uint32(h+1){goto d
}
aQ=int32(*_u8(a,uint32(G+1)))
if aQ!=58{goto d
}
I=h+2
if uint32(I)<uint32(e){h=I
goto K
}
b=I
d=1
goto a
t:U=0
if A==1{b=c
d=U
goto a
}
*_i32(a,uint32(g)+32)=c
Fn10898(m,0,2,8445394,g+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
b=c
d=U
goto a
f:if(Q|32)&255==97{goto M
}
N:R=c+1
if uint32(e)<=uint32(R){goto i
}
aJ=int32(*_u8(a,uint32(l1+R)))
if aJ!=44{goto i
}
p=c+2
if uint32(e)<=uint32(p){goto O
}
q=p
P:aK=int32(*_u8(a,uint32(l1+q)))
if aK==58{k=q
goto Q
}
S=q+1
if e!=S{q=S
goto P
}
k=e
Q:if uint32(k)<=uint32(p){goto R
}
T=2
aL=Fn11472(m,j+T,k+B-T)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
*_i32(a,uint32(l0)+16)=aL
b=k
d=1
goto a
u:aG= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aG|128
aH=int32(*_u8(a,uint32(j)))
Q=aH
goto f
M:aI= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aI|64
goto N
i:aN= *_i32(a,uint32(l0)+16)
if aN!=0{goto S
}
*_i32(a,uint32(l0)+16)=8993572
b=c
d=1
goto a
O:b=p
d=1
goto a
R:b=k
d=1
goto a
S:b=c
d=1
goto a
I:b=F
d=f
goto a
T:ad=1
b=h+ad
d=ad
goto a
U:b=h
d=1
goto a
j:ac=h+1
if uint32(e)<=uint32(ac){goto T
}
V=ac
i=ab
goto J
d:if uint32(i+2)<uint32(h){goto V
}
Z=i
aa=H
W:if aa&255==58{goto U
}
ab=Z
goto j
L:if H!=44{ab=i
goto j
}
goto d
V:W=1023
X=i^ -1+h
if uint32(W)<=uint32(X){goto X
}
l=X
Y:if l!=0{goto Z
}
aa:Y=g- -64
aR=0
*_u8(a,uint32(Y+l))=uint8(aR)
Fn13299(m,y,Y,l)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
aT=int32(*_u8(a,uint32(G)))
Z=h
aa=aT
goto W
X:l=W
goto Y
Z:base.MemoryCopy(m,g- -64,l1+i+1,l)
goto aa
F: *_i32(a,uint32(g))=D
Fn10898(m,0,2,9575342,g)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
ae=c+1
if uint32(e)<=uint32(ae){b=c
d=f
goto a
}
aV=int32(*_u8(a,uint32(l1+ae)))
if aV!=44{b=c
d=f
goto a
}
J=c+2
if uint32(e)<=uint32(J){b=J
d=f
goto a
}
r=J
ab:aW=int32(*_u8(a,uint32(l1+r)))
if aW==58{b=r
d=f
goto a
}
af=r+1
if af!=e{r=af
goto ab
}
goto h
H:s=c+2
if uint32(e)<=uint32(s){goto ac
}
t=s
ad:a2=int32(*_u8(a,uint32(l1+t)))
if a2==58{n=t
goto ae
}
ag=t+1
if e!=ag{t=ag
goto ad
}
n=e
ae:if uint32(n)<=uint32(s){v=n
goto c
}
ah=2
ai=Fn11472(m,j+ah,n+B-ah)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
u=ai
k:o=u+1
K=int32(*_i8(a,uint32(u)))
aj=K&255
if aj==32{u=o
goto k
}
if 4294967290<uint32(K-14){u=o
goto k
}
ak=1
switch aj-43{case 0:al=ak
goto l
default:case 2:goto af
}
am=o-1
an=K
ao=ak
ag:ap=0
aq=an-48
if uint32(aq)<=9{goto ah
}
N=ap
ai:if ao!=0{goto aj
}
aw=N
ak: *_i32(a,uint32(l0)+8)=aw
Fn11415(m,ai)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
v=n
goto c
ac:v=s
goto c
l:a4=int32(*_i8(a,uint32(o)))
am=o
an=a4
ao=al
goto ag
af:al=0
goto l
ah:L=am+1
ar=aq
as=ap
al:at=10
au=as*at-ar
a5=int32(*_i8(a,uint32(L)))
av=a5-48
if uint32(av)<uint32(at){L=L+1
ar=av
as=au
goto al
}
N=au
goto ai
aj:aw=0-N
goto ak
}
func Fn10855(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,W,X,Y,k,A,Z,aa,ab,b,ac,ad,ae,e,t,af int32
var ag,I,B,ah,ai,J,aj,ak,C,K,D,L,l,n,N,al int32
var O,am,u,an,ao,f,i,v,w,E,d,x,y,F,c,P int32
var ap,aq,Q,z,G,o,R,S,ar,p,as,T,at,au,av,g int32
var aw,U,ax,h int32
var ay,az,aA,aB,q,aC,aD,aE,aF,r,aG,aH,aI,aJ,s,aK int64
var aL,aM,aN,j,V int64
H=0
W=m.G0
X=m.G4
if W-X<65536{goto i
}
Y=m.G0
k=Y-32
m.G0=k
A= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(l0)+788)
ab= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(A))
ac= *_i32(a,uint32(A)+4)
ad=Fn10846(m,l1,A,Z,aa,ab,l0+700,b,ac,7)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if ad!=0{h=1
goto b
}
e= *_i32(a,uint32(l1))
if e==0{goto j
}
t=int32(*_u8(a,uint32(b)))
if t==255{goto k
}
if uint32(t)<=250{goto l
}
switch t-251{case 0:goto m
case 1:goto n
case 2:goto o
default:}
if uint32(e)<9{goto p
}
aB=int64(*_u32(a,uint32(b)+1))
q=aB
f=b+9
g: *_i64(a,uint32(l1)+16)=q
i=0
if q!=0{h=i
goto b
}
v=1182
w=b-f+e
if w==0{g=v
goto a
}
E=int32(*_u8(a,uint32(f)))
if uint32(E)<=250{goto q
}
switch E-251{case 0:goto r
case 1:goto s
case 2:goto t
default:}
if uint32(w)<9{g=v
goto a
}
aF= *_i64(a,uint32(f)+1)
r=aF
d=f+9
d: *_i64(a,uint32(l1)+32)=r
x=1188
y=b-d+e
if y==0{g=x
goto a
}
F=int32(*_u8(a,uint32(d)))
if uint32(F)<=250{goto u
}
switch F-251{case 0:goto v
case 1:goto w
case 2:goto x
default:}
if uint32(y)<9{g=x
goto a
}
aJ= *_i64(a,uint32(d)+1)
s=aJ
c=d+9
e: *_i64(a,uint32(l1)+40)=s
P=c-b
if uint32(e)<uint32(P+4){goto y
}
ap=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(l1)+26)=uint16(ap)
aq=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(l1)+24)=uint16(aq)
Q=c+4
z=b-Q+e
if z==0{h=i
goto b
}
G=int32(*_u8(a,uint32(Q)))
if uint32(G)<=250{goto z
}
switch G-251{case 0:goto A
case 1:goto B
case 2:goto C
default:}
if uint32(z)<9{h=i
goto b
}
aN=int64(*_u32(a,uint32(c)+5))
j=aN
o=c+13
h:if j==0{h=i
goto b
}
R=o-b
if uint64(j)<=uint64(base.I64_extend_i32_u(e-R)){goto D
}
S=R
V=j
E: *_i32(a,uint32(k)+16)=base.I32_wrap_i64(V)+(S-e)
Fn10898(m,0,2,8871280,k+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
h=1
b:m.G0=k+32
return h
i:base.Wasm_trap_unreachable()
for{}
c:return 0
a: *_i32(a,uint32(k))=g
Fn10898(m,0,2,9514357,k)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
U=0
Fn10898(m,U,2,9038084,U)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
h=1
goto b
j:g=1138
goto a
k:if e==1{goto F
}
*_i32(a,uint32(l1)+576)=2000
af= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(l1)+569)=af
ag=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
*_u8(a,uint32(l1)+573)=uint8(ag)
I=l1+56
B=e-1
if uint32(B)<3{n=H
goto f
}
ah=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+576)=ah
ai=int32(*_u8(a,uint32(b)+3))
if ai!=35{goto G
}
if uint32(B)<8{n=H
goto f
}
J=l1+569
aj=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(J)+4)=uint8(aj)
ak= *_i32(a,uint32(b)+4)
*_i32(a,uint32(J))=ak
C=b+9
H:K=0
D=b+1-C+B
if D==K{n=K
goto f
}
L=512
if L<=D{goto I
}
l=D
J:if l==0{n=l
goto f
}
base.MemoryCopy(m,I,C,l)
n=l
f:N=0
*_u8(a,uint32(l1)+574)=uint8(N)
*_u8(a,uint32(n+I))=uint8(N)
h=0
goto b
F:g=1147
goto a
G:C=b+3
goto H
I:l=L
goto J
l:q=base.I64_extend_i32_u(t)
f=b+1
goto g
o:if uint32(e)<4{goto K
}
az=int64(*_u16(a,uint32(b)+1))
aA=int64(*_u8(a,uint32(b)+3))
q=az|aA<<16
f=b+4
goto g
n:if uint32(e)<3{goto L
}
ay=int64(*_u16(a,uint32(b)+1))
q=ay
f=b+3
goto g
m: *_i64(a,uint32(l1)+16)= -1
al= *(*int32)(unsafe.Add(a,_consts[55]))
O=m.T0[al].(func(*base.Module,int32)int32)(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
*_i32(a,uint32(l1)+48)=O
u=e-1
if u!=0{goto M
}
N:an= *_i32(a,uint32(l1)+48)
ao=0
*_u8(a,uint32(an+u))=uint8(ao)
*_i32(a,uint32(l1)+52)=u
h=0
goto b
M:base.MemoryCopy(m,O,b+1,u)
goto N
L:g=1157
goto a
K:g=1157
goto a
p:g=1157
goto a
q:r=base.I64_extend_i32_u(E)
d=f+1
goto d
t:if uint32(w)<4{g=v
goto a
}
aD=int64(*_u16(a,uint32(f)+1))
aE=int64(*_u8(a,uint32(f)+3))
r=aD|aE<<16
d=f+4
goto d
s:if uint32(w)<3{g=v
goto a
}
aC=int64(*_u16(a,uint32(f)+1))
r=aC
d=f+3
goto d
r:r= -1
d=f+1
goto d
u:s=base.I64_extend_i32_u(F)
c=d+1
goto e
x:if uint32(y)<4{g=x
goto a
}
aH=int64(*_u16(a,uint32(d)+1))
aI=int64(*_u8(a,uint32(d)+3))
s=aH|aI<<16
c=d+4
goto e
w:if uint32(y)<3{g=x
goto a
}
aG=int64(*_u16(a,uint32(d)+1))
s=aG
c=d+3
goto e
v:s= -1
c=d+1
goto e
y:g=1192
goto a
D:p=base.I32_wrap_i64(j)
as= *(*int32)(unsafe.Add(a,_consts[55]))
T=m.T0[as].(func(*base.Module,int32)int32)(m,p+1)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
*_i32(a,uint32(l1)+48)=T
if p!=0{goto O
}
P:au= *_i32(a,uint32(l1)+48)
av=0
*_u8(a,uint32(au+p))=uint8(av)
*_i32(a,uint32(l1)+52)=p
h=i
goto b
z:j=base.I64_extend_i32_u(G)
o=c+5
goto h
C:if uint32(z)<4{h=i
goto b
}
aL=int64(*_u16(a,uint32(c)+5))
aM=int64(*_u8(a,uint32(c)+7))
j=aL|aM<<16
o=c+8
goto h
B:if uint32(z)<3{h=i
goto b
}
aK=int64(*_u16(a,uint32(c)+5))
j=aK
o=c+7
goto h
A:S=P+5
V= -1
goto E
O:base.MemoryCopy(m,T,o,p)
goto P
}
func Fn11870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aZ,a0,Q,c,R,S,r,s,a1,t,i,T,a2,u,a3,a4 int32
var a5,b,a6,h,a7,j,U,a8,v,V,a9,W,ba,X,Y,bb int32
var Z,bc,bd,aa,be,bf,ab,bg,ac,bh,ad,bi,bj,ae,af,ag int32
var f,ah,w,x,bk,e,bl,bm,ai,y,aj,l,z,bn,A,B int32
var C,ak,al,am,D,an,E,ao,F,bo,ap,bp,bq,br,bs,aq int32
var bt,ar,bu,as,bv,bw,G,at,g,au,av,bx,n,aw,by,H int32
var bz,ax,bA,bB,ay,az,aA,aB,aC,bC,o,aD,bD,I,bE,aE int32
var bF,bG,aF,aG,aH,J,aI,aJ,bH,p,aK,bI,d,bJ,bK,aL int32
var bL,k,aM,aN,aO,aP,bM,q,aQ,bN,K,bO,bP,aR,L,N int32
var aS,bQ,aT,bR,aU,aV,O,aW,bS,P,bT,aX,aY,bU,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8 int32
_=br
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto t
}
Q=m.G0
c=Q+ -64
m.G0=c
R= *_i32(a,uint32(l1)+8)
if R!=0{goto u
}
v:g= *_i32(a,uint32(l0))
if g==0{goto j
}
if l3==32{goto w
}
aB=23
if g==0{goto k
}
aC= *_i32(a,uint32(g)+20)
if aC==0{goto k
}
bC= *_i32(a,uint32(g)+16)
o=bC
aD=aC<<4
x:bD=int32(*_u8(a,uint32(o+8)))
if bD==0{goto e
}
I= *_i32(a,uint32(o))
bE= *_i32(a,uint32(I)+20)
if bE!=0{goto e
}
aE= *_i32(a,uint32(I)+4)
bF= *_i32(a,uint32(aE)+16)
if bF!=aB{goto e
}
bG=Fn37983(m,aE+20,8734101,aB)
a=m.M
if bG==0{aH=I
goto y
}
e:aF=16
aG=aD-aF
if aG!=0{o=o+aF
aD=aG
goto x
}
k:aH=0
y:J=aH
z:aI= *_i32(a,uint32(l0))
aJ= *_i32(a,uint32(aI)+20)
if aJ==0{goto j
}
bH= *_i32(a,uint32(aI)+16)
p=bH
aK=aJ<<4
A:bI=int32(*_u8(a,uint32(p+8)))
if bI==0{goto c
}
d= *_i32(a,uint32(p))
bJ= *_i32(a,uint32(d)+20)
if bJ!=l2{goto c
}
bK= *_i32(a,uint32(d)+4)
aL=Fn13325(m,28088272,bK)
a=m.M
if aL==0{goto B
}
bL= *_i32(a,uint32(aL))
k=bL
C:if k==0{goto c
}
aM= *_i32(a,uint32(k)+4)
aN=l3&aM
if aN|J==0{goto D
}
if aM&128==0{goto E
}
F:if aN==0{goto c
}
aW= *_i32(a,uint32(k)+8)
if aW==0{goto c
}
bS= *(*int32)(unsafe.Add(a,_consts[56]))
P=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,d,l3,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if P==0{goto c
}
if J==0{goto G
}
*_i32(a,uint32(d)+8)=P
c:aX=16
aY=aK-aX
if aY!=0{p=p+aX
aK=aY
goto A
}
j:m.G0=c- -64
return
t:base.Wasm_trap_unreachable()
for{}
G: *_i32(a,uint32(c)+32)=P
Fn13872(m,64,9204975,c+32)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
H:b6= *_i32(a,uint32(d))
*_i32(a,uint32(c)+16)=b6
Fn13872(m,1,9040401,c+16)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:bZ=Fn11706(m,l3)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(k)+4)
b2=Fn11706(m,b1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(d))
*_i32(a,uint32(c)+8)=b2
*_i32(a,uint32(c)+4)=bZ
*_i32(a,uint32(c))=b4
Fn13872(m,1,9540247,c)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I:Fn13872(m,64,8487536,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(c)+48)=e
Fn13872(m,64,9200576,Q+-16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:Fn13872(m,64,8459784,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
K:Fn13872(m,64,8937478,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
L:Fn13872(m,64,8487271,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:S=R
r=0
M:s= *_i32(a,uint32(l1+12+r<<2))
a1= *_i32(a,uint32(s)+8)
if a1!=0{goto N
}
G=S
O:at=r+1
if uint32(at)<uint32(G){S=G
r=at
goto M
}
goto v
N:t=0
P:i= *_i32(a,uint32(s+12+t<<2))
T= *_i32(a,uint32(i)+12)
if T!=0{goto Q
}
R:u= *_i32(a,uint32(i)+8)
a3=int32(*_u8(a,uint32(u)+16))
if a3!=6{goto K
}
a4= *_i32(a,uint32(u)+8)
a5=int32(*_u16(a,uint32(u)+2))
b=Fn11865(m,a4,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
h=Fn13712(m,b,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
j= *_i32(a,uint32(i)+12)
U=Fn13325(m,28088272,h)
a=m.M
if U==0{goto S
}
a8= *_i32(a,uint32(U))
v=a8
T:V= *_i32(a,uint32(h)+4)
if V&64!=0{goto f
}
a9= *_i32(a,uint32(h))
W=a9-1
*_i32(a,uint32(h))=W
if W!=0{goto f
}
if V&128!=0{goto U
}
Fn11415(m,h)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
f:if v==0{goto g
}
X= *_i32(a,uint32(v)+4)
if X&l3!=0{goto g
}
if l4&X==0{goto g
}
Y= *_i32(a,uint32(b)+4)
if Y&64!=0{goto b
}
bb= *_i32(a,uint32(b))
Z=bb-1
*_i32(a,uint32(b))=Z
if Z!=0{goto b
}
if Y&128==0{goto m
}
Fn38023(m,b)
a=m.M
b:as=t+1
bv= *_i32(a,uint32(s)+8)
if uint32(as)<uint32(bv){t=as
goto P
}
bw= *_i32(a,uint32(l1)+8)
G=bw
goto O
Q:a2=int32(*_u16(a,uint32(T)))
if a2==3{goto L
}
goto R
a:return
S:v=0
goto T
U:Fn38023(m,h)
a=m.M
goto f
m:Fn11415(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
g:bc= *(*int32)(unsafe.Add(a,_consts[57]))
bd= *_i32(a,uint32(bc)+4)
aa=int32(uint32(bd)>>30)&2
if j!=0{goto V
}
bq= *_i32(a,uint32(i)+4)
br=Fn11708(m,l0,b,0,aa,l2,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aq= *_i32(a,uint32(b)+4)
if aq&64!=0{goto b
}
bt= *_i32(a,uint32(b))
ar=bt-1
*_i32(a,uint32(b))=ar
if ar!=0{goto b
}
if aq&128==0{goto m
}
Fn38023(m,b)
a=m.M
goto b
V:be= *_i32(a,uint32(j)+8)
bf= *_i32(a,uint32(i)+4)
ab=Fn11708(m,l0,b,be,aa,l2,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ac= *_i32(a,uint32(b)+4)
if ac&64!=0{goto h
}
bh= *_i32(a,uint32(b))
ad=bh-1
*_i32(a,uint32(b))=ad
if ad!=0{goto h
}
if ac&128!=0{goto W
}
Fn11415(m,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
h:bj= *_i32(a,uint32(j)+8)
if bj==0{goto b
}
ae=ab+32
af=0
ag=af
f=af
X:ah=j+12+f<<2
w= *_i32(a,uint32(ah))
x=int32(*_u16(a,uint32(w)))
if x==258{goto J
}
if x==549{goto Y
}
if ag&1!=0{goto I
}
F=ah
n:Fn11852(m,ab+f*24+40,F,1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ap=f+1
bp= *_i32(a,uint32(j)+8)
if uint32(ap)<uint32(bp){ag=base.B2i32(x==549)
f=ap
goto X
}
goto b
W:Fn38023(m,b)
a=m.M
goto h
Y:bk= *_i32(a,uint32(w)+8)
e= *_i32(a,uint32(bk)+8)
bl=int32(*_u8(a,uint32(e)+4))
if bl&64==0{goto Z
}
aa: *_i32(a,uint32(ae+f*24))=e
ai=w+12
if f==0{F=ai
goto n
}
y=ae
aj=f
ab:l= *_i32(a,uint32(y))
if l==0{goto o
}
if l==e{goto l
}
z= *_i32(a,uint32(l)+16)
bn= *_i32(a,uint32(e)+16)
if z!=bn{goto o
}
A=0
if z==A{E=A
goto p
}
B=l+20
C=e+20
ak=z
ac:al=int32(*_u8(a,uint32(B)))
am=int32(*_u8(a,uint32(C)))
if al==am{goto ad
}
E=al-am
p:if E==0{goto l
}
o:ao=aj-1
if ao!=0{y=y+24
aj=ao
goto ab
}
F=ai
goto n
Z:bm= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bm+1
goto aa
ad:D=1
an=ak-D
if an!=0{B=B+D
C=C+D
ak=an
goto ac
}
E=A
goto p
w:au=23
if g==0{goto q
}
av= *_i32(a,uint32(g)+20)
if av==0{goto q
}
bx= *_i32(a,uint32(g)+16)
n=bx
aw=av<<4
ae:by=int32(*_u8(a,uint32(n+8)))
if by==0{goto i
}
H= *_i32(a,uint32(n))
bz= *_i32(a,uint32(H)+20)
if bz!=l2-1+1{goto i
}
ax= *_i32(a,uint32(H)+4)
bA= *_i32(a,uint32(ax)+16)
if bA!=au{goto i
}
bB=Fn37983(m,ax+20,8734101,au)
a=m.M
if bB==0{aA=H
goto af
}
i:ay=16
az=aw-ay
if az!=0{n=n+ay
aw=az
goto ae
}
q:aA=0
af:J=aA
goto z
B:k=0
goto C
E:aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO)+20)
if aP!=0{goto ag
}
r:O=0
s:if O!=0{goto H
}
goto F
ag:bM= *_i32(a,uint32(aO)+16)
q=bM
aQ=aP<<4
ah:bN=int32(*_u8(a,uint32(q+8)))
if bN==0{goto d
}
K= *_i32(a,uint32(q))
if K==d{goto d
}
bO= *_i32(a,uint32(K)+20)
bP= *_i32(a,uint32(d)+20)
if bO!=bP{goto d
}
aR=1
L= *_i32(a,uint32(K)+4)
N= *_i32(a,uint32(d)+4)
if L==N{O=aR
goto s
}
aS= *_i32(a,uint32(L)+16)
bQ= *_i32(a,uint32(N)+16)
if aS!=bQ{goto d
}
aT=20
bR=Fn37983(m,L+aT,N+aT,aS)
a=m.M
if bR==0{O=aR
goto s
}
d:aU=16
aV=aQ-aU
if aV!=0{q=q+aU
aQ=aV
goto ah
}
goto r
goto r
}
func Fn12031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,ac,ad,ae,b,k,s,n,F,o,p,G,H,q,I,af int32
var l,ag,J,ah,t,u,r,ai,aj,ak,v,al,am,y,K,z int32
var A,B,an,L,w,ao,ap,N,O,d,e,c,f,g,x,P int32
var i,aq,ar,C,as,at,au,av,aw,ax,ay,az,aA,Q,j,R int32
var S,T,U,V,W,aB,X,aC,aD,aE,Y,Z,D,aa,ab,aF int32
var E,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO int64
_,_=ai,ao
h=0
ac=m.G0
ad=m.G4
if ac-ad<65536{goto g
}
ae=m.G0
b=ae-224
m.G0=b
k=h
s=h
n=h
F= -1
o=h
p=h
G=h
H=h
h:if F!=1{goto i
}
d=k
e=s
c=n
f=o
g=p
x=G
P=H
j:if P==0{goto k
}
*(*int32)(unsafe.Add(a,_consts[58]))=d
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
C=x&1
*_u8(a,uint32(b)+223)=uint8(C)
Fn13619(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
*_u8(a,uint32(b)+223)=uint8(C)
Fn11460(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
*_u8(a,uint32(b)+223)=uint8(C)
Fn13860(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
l:m.G0=b+224
return V
b:goto l
a:aE=int32(m.ExcTag)
aO=int64(m.ExcVals[0])
m.ExcPending=0
if aE==0{goto m
}
m.ExcPending=1
n:return 0
e:W= *_i32(a,uint32(j)+4)
if W&64!=0{goto b
}
aB= *_i32(a,uint32(j))
X=aB-1
*_i32(a,uint32(j))=X
if X!=0{goto b
}
if W&128!=0{goto o
}
*_i32(a,uint32(b)+204)=R
*_i32(a,uint32(b)+200)=Q
*_i32(a,uint32(b)+208)=j
*_i32(a,uint32(b)+212)=S
*_i32(a,uint32(b)+216)=T
aC=U&1
*_u8(a,uint32(b)+223)=uint8(aC)
Fn11415(m,j)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
i:q=base.B2i32(l2==0)
if l2!=0{goto p
}
*_i32(a,uint32(b)+204)=n
*_i32(a,uint32(b)+200)=k
*_i32(a,uint32(b)+208)=s
*_i32(a,uint32(b)+212)=o
*_i32(a,uint32(b)+216)=p
*_u8(a,uint32(b)+223)=uint8(q)
l=Fn11462(m,(l1+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l)+16)=l1
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
J=l+20
if l1!=0{goto q
}
r:ah=0
*_u8(a,uint32(l1+J))=uint8(ah)
t=l
u=p
r=l
s:ai=28088664
aj= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=0
*_i32(a,uint32(b)+200)=k
*_i32(a,uint32(b)+204)=n
*_i32(a,uint32(b)+208)=r
*_i32(a,uint32(b)+212)=t
*_i32(a,uint32(b)+216)=u
*_u8(a,uint32(b)+223)=uint8(q)
ak= *(*int32)(unsafe.Add(a,_consts[60]))
v=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,r,l3,2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[59]))=aj
if v==0{Q=k
j=r
R=v
S=t
T=u
U=q
V= -1
goto e
}
am=1
*(*uint8)(unsafe.Add(a,_consts[61]))=uint8(am)
y=0
K= *(*int32)(unsafe.Add(a,_consts[62]))
if K==y{w=y
goto d
}
z=K
t:A= *_i32(a,uint32(z)+12)
if A!=0{goto u
}
v:L= *_i32(a,uint32(z)+32)
if L!=0{z=L
goto t
}
w=0
d: *_i32(a,uint32(v)+12)=w
ao=28089328
ap= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=b+16
N=b+16
O=b+12
if O==0{goto w
}
*_i32(a,uint32(N)+4)=1
*_i32(a,uint32(N))=O
d=ap
e=r
c=v
f=t
g=u
x=q
P=y
goto j
p: *_i32(a,uint32(b)+204)=n
*_i32(a,uint32(b)+200)=k
*_i32(a,uint32(b)+208)=s
*_i32(a,uint32(b)+212)=o
*_i32(a,uint32(b)+216)=p
*_u8(a,uint32(b)+223)=uint8(q)
I=Fn13786(m,9605239,7,l0,l1,9360477,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=o
u=I
r=I
goto s
q:base.MemoryCopy(m,J,l0,l1)
goto r
u:B= *_i32(a,uint32(A)+12)
an=int32(*_u8(a,uint32(A)))
if an!=1{w=B
goto d
}
if B!=0{w=B
goto d
}
goto v
w:base.Wasm_trap_unreachable()
for{}
c:ax=0
*(*uint8)(unsafe.Add(a,_consts[61]))=uint8(ax)
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
*_u8(a,uint32(b)+223)=uint8(i)
Fn13624(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
*_u8(a,uint32(b)+223)=uint8(i)
Fn13619(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
*_u8(a,uint32(b)+223)=uint8(i)
Fn11460(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Q=d
j=e
R=c
S=f
T=g
U=x
V=0
goto e
x:if i==0{goto y
}
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
*_u8(a,uint32(b)+223)=uint8(i)
Fn13803(m,b+184)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
k: *_i32(a,uint32(b)+200)=d
*_i32(a,uint32(b)+192)=0
*_i32(a,uint32(b)+204)=c
*_i32(a,uint32(b)+208)=e
*_i32(a,uint32(b)+212)=f
*_i32(a,uint32(b)+216)=g
i=x&1
*_u8(a,uint32(b)+223)=uint8(i)
Fn12113(m,c,b+184)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[58]))=d
ar=int32(*_u8(a,uint32(b)+192))
if ar!=0{goto x
}
if i!=0{goto c
}
*_i32(a,uint32(l2)+8)=1
goto c
y:av= *_i32(a,uint32(b)+192)
*_i32(a,uint32(l2)+8)=av
aN= *_i64(a,uint32(b)+184)
*_i64(a,uint32(l2))=aN
goto c
o:Fn38023(m,j)
a=m.M
goto b
m:Y=int32(aO)
m.G0=b
Z= *_i32(a,uint32(Y+4))
D= *_i32(a,uint32(Y))
aa=b+12
ab= *_i32(a,uint32(D)+4)
if ab==0{goto f
}
if aa==0{goto f
}
aF= *_i32(a,uint32(D))
if aF==aa{goto z
}
E=0
A:if E!=0{goto B
}
Fn14365(m,D,Z)
a=m.M
aM=m.ExcPending
if aM!=0{goto n
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
z:E=ab
goto A
B:aG=int32(*_u8(a,uint32(b)+223))
aH= *_i32(a,uint32(b)+216)
aI= *_i32(a,uint32(b)+212)
aJ= *_i32(a,uint32(b)+208)
aK= *_i32(a,uint32(b)+204)
aL= *_i32(a,uint32(b)+200)
k=aL
s=aJ
n=aK
F=E
o=aI
p=aH
G=aG
H=Z
goto h
}
func Fn13167(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,i,c,Z,aa,w,ab,x,y,z,A,d,B,C,D int32
var j,k,E,ac,F,ad,G,l,H,n,ae,af,b,I,J,ag int32
var K,L,N,o,p,O,ah,P,ai,Q,q,R,r,aj,ak,al int32
var f,e,am,S,an,s,t,T,U,V,g,W,h,X,Y int32
u= *_i32(a,uint32(l1))
if u!=0{goto j
}
k:return 1
j:v=l1+4
i=v
l:c= *_i32(a,uint32(i))
Z=int32(*_u8(a,uint32(c)+4))
if Z&32!=0{goto m
}
y= *_i32(a,uint32(c)+16)
z= *(*int32)(unsafe.Add(a,_consts[63]))
A= *_i32(a,uint32(z)+260)
d= *_i32(a,uint32(A)+16)
if y==d{goto n
}
b=y
I=z
o:J= *_i32(a,uint32(I)+264)
ag= *_i32(a,uint32(J)+16)
if b!=ag{goto a
}
K=20
L=c+K
N=J+K
if L==N{goto p
}
if b==0{goto c
}
o=L
p=N
O=b
q:ah=int32(*_u8(a,uint32(o)))
P=int32(*_u8(a,uint32(ah)+uint32(_consts[64])))
ai=int32(*_u8(a,uint32(p)))
Q=int32(*_u8(a,uint32(ai)+uint32(_consts[64])))
if P==Q{goto r
}
r=P-Q
d:if r!=0{goto a
}
aj= *_i32(a,uint32(l0)+8)
f=aj
e:if f!=0{e=f
goto f
}
return 0
f:if e==l2{goto g
}
am=int32(*_u8(a,uint32(e)+16))
if am&1!=0{goto s
}
V=l2
t:g= *_i32(a,uint32(V)+8)
W=base.B2i32(g==e)
if g==e{h=W
goto b
}
if g!=0{V=g
goto t
}
h=W
b:X=h
u:if X!=0{goto g
}
return 0
a:ak=Fn12027(m,c,0,128)
a=m.M
al=m.ExcPending
if al!=0{goto v
}
f=ak
goto e
m:aa= *(*int32)(unsafe.Add(a,_consts[65]))
w= *_i32(a,uint32(c))
if uint32(aa)<=uint32(int32(uint32(w-1)>>2)){goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[66]))
x= *_i32(a,uint32(ab+w))
if x!=0{e=x
goto f
}
goto a
n:B=20
C=c+B
D=A+B
if C==D{goto w
}
if d==0{goto h
}
j=C
k=D
E=d
x:ac=int32(*_u8(a,uint32(j)))
F=int32(*_u8(a,uint32(ac)+uint32(_consts[64])))
ad=int32(*_u8(a,uint32(k)))
G=int32(*_u8(a,uint32(ad)+uint32(_consts[64])))
if F==G{goto y
}
n=F-G
i:if n==0{f=l0
goto e
}
ae= *(*int32)(unsafe.Add(a,_consts[63]))
af= *_i32(a,uint32(c)+16)
b=af
I=ae
goto o
w:n=0
goto i
h:n=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto i
y:l=1
H=E-l
if H!=0{j=j+l
k=k+l
E=H
goto x
}
goto h
p:r=0
goto d
c:r=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto d
r:q=1
R=O-q
if R!=0{o=o+q
p=p+q
O=R
goto q
}
goto c
v:return 0
g:Y=i+8
if uint32(Y)<uint32(v+u<<3){i=Y
goto l
}
goto k
s:S= *_i32(a,uint32(l2)+312)
if S==0{goto z
}
an= *_i32(a,uint32(l2)+328)
s=an
t=S-1
A:T= *_i32(a,uint32(s))
U=base.B2i32(T==e)
if T==e{h=U
goto b
}
if t!=0{s=s+4
t=t-1
goto A
}
h=U
goto b
z:X=0
goto u
}
func Fn13316(m*base.Module,l0 int32){a:=m.M
var an,ao,ap,b,t,c,u,v,aq,w,l,x,ar,as,at,y int32
var z,A,d,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,B int32
var C,p,D,aG,aH,E,F,G,e,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,H,I,q,J,K,n,L int32
var aY,aZ,a0,N,O,P,f,a1,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,bc,Q,R,r,S,bd,be,T,U,V,g,bf,bg,bh int32
var bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,W,k,X int32
var bv,bw,bx,h,Y,by,Z,bz,aa,ab,s,ac,i,ad,bA,ae int32
var bB,af,ag,o,bC,bD,j,ah,bE,ai,bF,aj,ak,bG,al,am int32
var bH,bI int32
an=m.G0
ao=m.G4
if an-ao<65536{goto g
}
ap=m.G0
m.G0=ap-32
b= *_i32(a,uint32(l0)+20)
if b==0{goto b
}
t= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+8)
if u&4!=0{goto h
}
I=u&16
if t!=0{goto i
}
if I!=0{goto c
}
s=c+24
ac=b<<5
j:i= *_i32(a,uint32(s))
if i==0{goto e
}
ad= *_i32(a,uint32(i)+4)
if ad&64!=0{goto e
}
bA= *_i32(a,uint32(i))
ae=bA-1
*_i32(a,uint32(i))=ae
if ae!=0{goto e
}
if ad&128!=0{goto k
}
Fn11415(m,i)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
e:af=32
ag=ac-af
if ag!=0{s=s+af
ac=ag
goto j
}
c:ak=0
bG= *_i32(a,uint32(l0)+12)
al=bG<<2
am=ak-al
if am==ak{goto b
}
bH= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,bH+al,int32(255),am)
b: *_i64(a,uint32(l0)+40)=int64(-9223372036854775807-1)
*_i64(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+32)=0
bI=m.G0
m.G0=bI+32
return
g:base.Wasm_trap_unreachable()
for{}
h:if t==0{goto b
}
v=c+b<<4
aq= *_i32(a,uint32(l0)+24)
if aq!=b{goto l
}
C=b&7
if C!=0{goto m
}
G=c
n:if uint32((b-1)&268435455)<7{goto b
}
e=G
o:aI= *_i32(a,uint32(l0)+48)
m.T0[aI].(func(*base.Module,int32))(m,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+48)
m.T0[aK].(func(*base.Module,int32))(m,e+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+48)
m.T0[aM].(func(*base.Module,int32))(m,e+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+48)
m.T0[aO].(func(*base.Module,int32))(m,e+48)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+48)
m.T0[aQ].(func(*base.Module,int32))(m,e- -64)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0)+48)
m.T0[aS].(func(*base.Module,int32))(m,e+80)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+48)
m.T0[aU].(func(*base.Module,int32))(m,e+96)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l0)+48)
m.T0[aW].(func(*base.Module,int32))(m,e+112)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
H=e+128
if H!=v{e=H
goto o
}
goto b
l:w=b&3
if w!=0{goto p
}
A=c
q:if uint32((b-1)&268435455)<3{goto b
}
d=A
r:au=int32(*_u8(a,uint32(d+8)))
if au!=0{goto s
}
t:ax=int32(*_u8(a,uint32(d+24)))
if ax!=0{goto u
}
v:aA=int32(*_u8(a,uint32(d+40)))
if aA!=0{goto w
}
x:aD=int32(*_u8(a,uint32(d+56)))
if aD!=0{goto y
}
z:B=d- -64
if B!=v{d=B
goto r
}
goto b
p:l=c
x=w
A:ar=int32(*_u8(a,uint32(l+8)))
if ar!=0{goto B
}
C:y=l+16
z=x-1
if z!=0{l=y
x=z
goto A
}
A=y
goto q
B:as= *_i32(a,uint32(l0)+48)
m.T0[as].(func(*base.Module,int32))(m,l)
a=m.M
at=m.ExcPending
if at==0{goto C
}
a:return
s:av= *_i32(a,uint32(l0)+48)
m.T0[av].(func(*base.Module,int32))(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto t
u:ay= *_i32(a,uint32(l0)+48)
m.T0[ay].(func(*base.Module,int32))(m,d+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto v
w:aB= *_i32(a,uint32(l0)+48)
m.T0[aB].(func(*base.Module,int32))(m,d+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto x
y:aE= *_i32(a,uint32(l0)+48)
m.T0[aE].(func(*base.Module,int32))(m,d+48)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto z
m:p=c
D=C
D:aG= *_i32(a,uint32(l0)+48)
m.T0[aG].(func(*base.Module,int32))(m,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
E=p+16
F=D-1
if F!=0{p=E
D=F
goto D
}
G=E
goto n
E:o=c
F:bC= *_i32(a,uint32(l0)+48)
m.T0[bC].(func(*base.Module,int32))(m,o)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
j= *_i32(a,uint32(o+24))
if j==0{goto f
}
ah= *_i32(a,uint32(j)+4)
if ah&64!=0{goto f
}
bE= *_i32(a,uint32(j))
ai=bE-1
*_i32(a,uint32(j))=ai
if ai!=0{goto f
}
if ah&128!=0{goto G
}
Fn11415(m,j)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
f:aj=o+32
if aj!=q{o=aj
goto F
}
goto c
i:q=c+b<<5
J= *_i32(a,uint32(l0)+24)
if I!=0{goto H
}
if J==b{goto E
}
k=c
X=b<<5
I:bv=int32(*_u8(a,uint32(k+8)))
if bv==0{goto d
}
bw= *_i32(a,uint32(l0)+48)
m.T0[bw].(func(*base.Module,int32))(m,k)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
h= *_i32(a,uint32(k+24))
if h==0{goto d
}
Y= *_i32(a,uint32(h)+4)
if Y&64!=0{goto d
}
by= *_i32(a,uint32(h))
Z=by-1
*_i32(a,uint32(h))=Z
if Z!=0{goto d
}
if Y&128!=0{goto J
}
Fn11415(m,h)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
d:aa=32
ab=X-aa
if ab!=0{k=k+aa
X=ab
goto I
}
goto c
H:if J!=b{goto K
}
R=b&7
if R!=0{goto L
}
V=c
M:if uint32((b-1)&134217727)<7{goto c
}
g=V
N:bf= *_i32(a,uint32(l0)+48)
m.T0[bf].(func(*base.Module,int32))(m,g)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(l0)+48)
m.T0[bh].(func(*base.Module,int32))(m,g+32)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l0)+48)
m.T0[bj].(func(*base.Module,int32))(m,g- -64)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l0)+48)
m.T0[bl].(func(*base.Module,int32))(m,g+96)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0)+48)
m.T0[bn].(func(*base.Module,int32))(m,g+128)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l0)+48)
m.T0[bp].(func(*base.Module,int32))(m,g+160)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l0)+48)
m.T0[br].(func(*base.Module,int32))(m,g+192)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(l0)+48)
m.T0[bt].(func(*base.Module,int32))(m,g+224)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
W=g+256
if W!=q{g=W
goto N
}
goto c
K:K=b&3
if K!=0{goto O
}
P=c
P:if uint32((b-1)&134217727)<3{goto c
}
f=P
Q:a1=int32(*_u8(a,uint32(f+8)))
if a1!=0{goto R
}
S:a4=int32(*_u8(a,uint32(f+40)))
if a4!=0{goto T
}
U:a7=int32(*_u8(a,uint32(f+72)))
if a7!=0{goto V
}
W:ba=int32(*_u8(a,uint32(f+104)))
if ba!=0{goto X
}
Y:Q=f+128
if Q!=q{f=Q
goto Q
}
goto c
O:n=c
L=K
Z:aY=int32(*_u8(a,uint32(n+8)))
if aY!=0{goto aa
}
ab:N=n+32
O=L-1
if O!=0{n=N
L=O
goto Z
}
P=N
goto P
aa:aZ= *_i32(a,uint32(l0)+48)
m.T0[aZ].(func(*base.Module,int32))(m,n)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto ab
R:a2= *_i32(a,uint32(l0)+48)
m.T0[a2].(func(*base.Module,int32))(m,f)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto S
T:a5= *_i32(a,uint32(l0)+48)
m.T0[a5].(func(*base.Module,int32))(m,f+32)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto U
V:a8= *_i32(a,uint32(l0)+48)
m.T0[a8].(func(*base.Module,int32))(m,f- -64)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto W
X:bb= *_i32(a,uint32(l0)+48)
m.T0[bb].(func(*base.Module,int32))(m,f+96)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto Y
L:r=c
S=R
ac:bd= *_i32(a,uint32(l0)+48)
m.T0[bd].(func(*base.Module,int32))(m,r)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
T=r+32
U=S-1
if U!=0{r=T
S=U
goto ac
}
V=T
goto M
J:Fn38023(m,h)
a=m.M
goto d
k:Fn38023(m,i)
a=m.M
goto e
G:Fn38023(m,j)
a=m.M
goto f
}
func Fn15334(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var T,aG,d,h,aH,aI,U,x,l,V,W,X,Y,Z,aa,y int32
var z,aJ,aK,r,aL,ab,A,ac,ad,ae,B,C,aM,aN,aO,f int32
var af,D,E,ag,aP,ah,s,aQ,aR,aS,aT,F,aU,aV,aW,ai int32
var aX,aY,b,aZ,aj,a0,a1,ak,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,t,bc,bd,be,bf,bg,bh,u,bi,bj,bk,bl,al,bm int32
var bn,G,bo,am,i,bp,bq,br,bs,bt,bu,bv,H,bw,bx,by int32
var bz,bA,bB,bC,n,bD,bE,bF,bG,an,bH,bI,bJ,bK,bL,bM int32
var o,bN,bO,bP,bQ,bR,I,bS,bT,bU,bV,bW,bX,bY,bZ,b0 int32
var b1,ao,J,ap,aq,b2,b3,b4,b5,v,b6,b7,g,b8,b9,ca int32
var cb,p,cc,ar,K,L,N,as,at,O,au,P,cd,ce,cf,cg int32
var ch,ci,av,cj,ck,cl,cm,cn,aw,Q,j,ax,q,R,co,cp int32
var ay,cq,S,az,cr,cs,aA,w,aB,aC,ct,cu,aD,aE,cv,e int32
var cw,cx,cy,aF,cz,cA,c int32
var k int64
_,_,_,_=aL,cf,cm,cx
T=0
aG=m.G0
d=aG-80
m.G0=d
*_i32(a,uint32(d)+76)=T
if l2==T{goto g
}
h=0
aH= *_i32(a,uint32(l0)+312)
if l2==aH{f=h
goto e
}
if l2!=0{goto x
}
ad= *_i32(a,uint32(l0)+484)
ae= *_i32(a,uint32(ad)+20)
if ae==2147483647{f=h
goto e
}
B=ad
C=ae
y:aM= *_i32(a,uint32(B)+24)
if C<aM{f=h
goto e
}
aN= *_i32(a,uint32(B))
aO= *_i32(a,uint32(aN+C*20))
f=aO
e: *_i32(a,uint32(d)+76)=f
if f!=0{goto g
}
af=8792038
if l2==af{goto z
}
if l2==0{goto A
}
D=l2
E=af
B:ag=int32(*_u8(a,uint32(D)))
aP=int32(*_u8(a,uint32(E)))
if ag!=aP{goto C
}
ah=1
if ag!=0{D=D+ah
E=E+ah
goto B
}
s=1
i:if s==0{goto g
}
aQ= *_i32(a,uint32(l0)+52)
aR=Fn15405(m,aQ,l2,d+76)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<=aR{goto g
}
Fn15273(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g:F= *_i32(a,uint32(l0)+380)
if F!=0{goto D
}
aW= *(*int32)(unsafe.Add(a,_consts[67]))
ai=m.T0[aW].(func(*base.Module,int32)int32)(m,52)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if ai!=0{b=ai
goto l
}
Fn15273(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c=0
b:m.G0=d+80
return c
x:aI= *_i32(a,uint32(l0)+296)
U=Fn15100(m,aI,l2)
a=m.M
x= *_i32(a,uint32(l0)+484)
l= *_i32(a,uint32(x)+4)
if l==0{f=h
goto e
}
V= *_i32(a,uint32(x)+12)
W=(l-1)&U
X=V+W<<3
Y= *_i32(a,uint32(X))
if Y==0{f=h
goto e
}
Z=W
aa=Y
y=X
E:z= *_i32(a,uint32(y)+4)
if z==2147483647{goto m
}
if aa!=U{goto m
}
aJ= *_i32(a,uint32(l0)+336)
aK= *_i32(a,uint32(aJ+z<<3))
if aK==l2{B=x
C=z
goto y
}
m:r=Z+1
aL=base.B2i32(r==l)
if r==l{goto F
}
ab=r
G:if r==l{goto H
}
A=y+8
I:ac= *_i32(a,uint32(A))
if ac!=0{Z=ab
aa=ac
y=A
goto E
}
f=h
goto e
F:ab=0
goto G
H:A=V
goto I
z:s=1
goto i
A:s=0
goto i
C:s=0
goto i
a:return 0
l:k=0
*_i64(a,uint32(b))=k
*_i64(a,uint32(b)+32)=k
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=2
aZ= *_i32(a,uint32(d)+76)
*_i32(a,uint32(b)+36)=aZ
aj= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+20)=aj
a0= *_i32(a,uint32(aj)+32)
*_i32(a,uint32(b)+32)=a0
a1= *_i32(a,uint32(l0)+364)
if a1!=0{goto J
}
ak=Fn15578(m,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+8)=ak
if ak!=0{goto n
}
Fn15273(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
n:a4= *(*int32)(unsafe.Add(a,_consts[68]))
if a4==0{goto o
}
a5= *(*int32)(unsafe.Add(a,_consts[69]))
if a5==0{goto o
}
a6= *(*int32)(unsafe.Add(a,_consts[69]))
m.T0[a6].(func(*base.Module,int32))(m,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
o:a8= *_i32(a,uint32(l0)+16)
if a8!=0{goto p
}
a9= *_i32(a,uint32(l0)+32)
if a9!=0{goto p
}
ba=int32(*_u8(a,uint32(l4)))
if ba!=0{goto K
}
if uint32(l4)<=uint32(l3){goto d
}
bd= *_i32(a,uint32(b)+32)
be=Fn15367(m,bd,b,l3,l4-l3)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<=be{goto d
}
Fn15273(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d:bj= *_i32(a,uint32(l0)+32)
if bj!=0{goto f
}
bk= *_i32(a,uint32(l0)+104)
if bk==0{goto f
}
bl= *_i32(a,uint32(l0)+12)
if bl==0{goto f
}
al= *_i32(a,uint32(l0)+8)
if al==0{goto f
}
bm= *_i32(a,uint32(al)+44)
if bm==0{goto f
}
bn= *_i32(a,uint32(l0)+16)
if bn==0{goto L
}
I=Fn15577(m,l3,l4-l3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if I==0{goto M
}
N:bU= *_i32(a,uint32(l0)+36)
bV= *_i32(a,uint32(bU)+64)
if bV!=0{goto O
}
P:bX= *_i32(a,uint32(l0)+8)
bY= *_i32(a,uint32(l0)+52)
bZ=Fn15521(m,l0+108,bX,bY,b,I)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=bZ&b1
ao=136
J=I
ap= -9
Q:aq=l0+ao
b2= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=b2&ap
if J!=0{aF=J
goto q
}
c=b
goto b
D:aU= *_i32(a,uint32(F)+24)
*_i32(a,uint32(l0)+380)=aU
aV= *_i32(a,uint32(l0)+376)
*_i32(a,uint32(l0)+376)=aV-1
b=F
goto l
J: *_i32(a,uint32(b)+8)=l1
goto n
p:if l3==0{goto d
}
bh= *_i32(a,uint32(b)+32)
u=Fn15335(m,l0,bh,l3,l4-l3)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+16)=u
*_i32(a,uint32(b)+12)=u
if u==0{goto d
}
*_i32(a,uint32(u)+20)=b
goto d
K:bb= *_i32(a,uint32(b)+32)
t=Fn15335(m,l0,bb,l3,l4-l3)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+16)=t
*_i32(a,uint32(b)+12)=t
if t==0{goto d
}
*_i32(a,uint32(t)+20)=b
goto d
q:cz= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[cz].(func(*base.Module,int32))(m,aF)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
c=b
goto b
f:b3=int32(*_u8(a,uint32(l0)+276))
if b3&8!=0{c=b
goto b
}
b4= *_i32(a,uint32(l0)+36)
b5= *_i32(a,uint32(b4)+64)
if b5!=0{c=b
goto b
}
v= *_i32(a,uint32(b)+12)
if v==0{c=b
goto b
}
b6= *_i32(a,uint32(v)+4)
if b6!=3{c=b
goto b
}
b7= *_i32(a,uint32(v)+24)
if b7!=0{c=b
goto b
}
g= *_i32(a,uint32(v)+40)
b8= *_i32(a,uint32(l0)+312)
if l2!=b8{goto h
}
b9=int32(*_u8(a,uint32(l1)))
if b9!=105{goto h
}
ca=int32(*_u8(a,uint32(l1)+1))
if ca!=100{goto h
}
cb=int32(*_u8(a,uint32(l1)+2))
if cb!=0{goto h
}
if g==0{goto R
}
p=g
S:cc=int32(*_u8(a,uint32(p)))
ar=cc-9
if 23<uint32(ar){goto r
}
if int32(1)<<(uint(ar)%32)&8388627==0{goto r
}
p=p+1
goto S
L:if uint32(l4)<=uint32(l3){goto s
}
G=l3
T:bo=int32(*_u8(a,uint32(G)))
if bo!=38{goto U
}
i=Fn15202(m,l0,l3)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if i!=0{goto V
}
s:bq=int32(*_u8(a,uint32(l4)))
if bq==0{goto W
}
H=Fn15577(m,l3,l4-l3)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if H==0{goto X
}
Y:by= *_i32(a,uint32(l0)+8)
bz= *_i32(a,uint32(l0)+52)
bA=Fn15521(m,l0+108,by,bz,b,H)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ao=100
J=H
ap=bA
goto Q
V:bC= *_i32(a,uint32(l0)+352)
if bC==0{o=i
goto j
}
n=Fn15346(m,l1,l2,d+16,50)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if n==0{goto Z
}
*_i32(a,uint32(l0)+144)=1
bF= *_i32(a,uint32(l0)+8)
bG= *_i32(a,uint32(l0)+52)
an=Fn15519(m,l0+108,bF,bG,n,i)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l0)+144)
if bI!=1{goto aa
}
ab:if n==d+16{goto t
}
if l1==n{goto t
}
bJ= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[bJ].(func(*base.Module,int32))(m,n)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
t:if an==0{o=i
goto j
}
bL= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[bL].(func(*base.Module,int32))(m,i)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
o=an
j:bN= *_i32(a,uint32(l0)+8)
bO= *_i32(a,uint32(l0)+52)
bP=Fn15521(m,l0+108,bN,bO,b,o)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=bP&bR
aF=o
goto q
U:am=G+1
if uint32(am)<uint32(l4){G=am
goto T
}
goto s
W:br= *_i32(a,uint32(l0)+8)
bs= *_i32(a,uint32(l0)+52)
bt=Fn15521(m,l0+108,br,bs,b,l3)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=bt&bv
c=b
goto b
X:Fn15273(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto Y
Z:Fn15273(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
o=i
goto j
aa: *_i32(a,uint32(l0)+100)=0
goto ab
M:Fn15273(m,l0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto N
O:bW= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=bW|8
goto P
h:ch= *_i32(a,uint32(l0)+8)
ci= *_i32(a,uint32(l0)+52)
av=Fn15507(m,ch,ci,b)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if av<0{goto ac
}
if av!=0{goto ad
}
aw= *_i32(a,uint32(l0)+8)
Q= *_i32(a,uint32(l0)+52)
j=0
if b==j{e=j
goto c
}
if aw==0{goto ae
}
q=aw
af:R= *_i32(a,uint32(q)+44)
if R==0{goto ag
}
ah:if Q==0{e=j
goto c
}
cp= *_i32(a,uint32(q)+4)
if cp==13{e=j
goto c
}
ay= *_i32(a,uint32(b)+36)
if ay!=0{goto ai
}
S=0
aj:if R==0{goto u
}
az= *_i32(a,uint32(R)+44)
if az==0{goto u
}
cr= *_i32(a,uint32(b)+8)
cs= *_i32(a,uint32(Q)+8)
aA=Fn15178(m,az,cr,S,cs)
a=m.M
if aA!=0{aE=aA
goto ak
}
u:w=0
aB= *_i32(a,uint32(q)+48)
if aB==w{e=w
goto c
}
aC= *_i32(a,uint32(aB)+44)
if aC==0{e=w
goto c
}
ct= *_i32(a,uint32(b)+8)
cu= *_i32(a,uint32(Q)+8)
aD=Fn15178(m,aC,ct,S,cu)
a=m.M
if aD==0{e=w
goto c
}
aE=aD
ak:cv= *_i32(a,uint32(aE)+40)
e=base.B2i32(uint32(cv-3)<2)
c:if e==0{c=b
goto b
}
cw= *_i32(a,uint32(l0)+8)
cx=Fn15511(m,l0+108,cw,g,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
c=b
goto b
v:if au!=0{goto al
}
am:ce= *_i32(a,uint32(l0)+8)
cf=Fn15505(m,l0+108,ce,g,b)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
c=b
goto b
R:au= -1
goto v
r:K=1
L=Fn15204(m,p,-1,K)
a=m.M
if L==0{O=K
goto k
}
if p==L{O=K
goto k
}
N=L
an:as=int32(*_u8(a,uint32(N)))
at=as-9
if 23<uint32(at){goto w
}
if int32(1)<<(uint(at)%32)&8388627==0{goto w
}
N=N+1
goto an
k:au=O
goto v
w:O=base.B2i32(as&255!=0)
goto k
al: *_i32(a,uint32(d))=g
P=0
Fn15275(m,l0,1,539,2,g,P,P,P,9761384,d)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto am
ac:Fn15273(m,l0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
c=b
goto b
ad:cl= *_i32(a,uint32(l0)+8)
cm=Fn15505(m,l0+108,cl,g,b)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
c=b
goto b
ae:ax= *_i32(a,uint32(b)+32)
if ax==0{e=j
goto c
}
q=ax
goto af
ag:co= *_i32(a,uint32(q)+48)
if co==0{e=j
goto c
}
goto ah
ai:cq= *_i32(a,uint32(ay)+12)
S=cq
goto aj
}
func Fn15453(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aE,e,i,f,Y,Z,q,l,D,aa,ab,aF,aG,c,y,ac int32
var aH,aI,ad,aJ,aK,aL,ae,af,ag,aM,aN,E,aO,aP,b,r int32
var F,ah,ai,G,aj,aQ,H,g,I,J,ak,aR,K,L,al,z int32
var j,N,O,aS,s,t,aT,aU,am,A,k,P,Q,aV,u,v int32
var h,R,an,w,n,S,ao,ap,aW,aX,d,T,aq,ar,as,at int32
var aY,x,aZ,au,a0,a1,av,a2,a3,B,aw,a4,a5,a6,a7,a8 int32
var U,p,a9,V,ax,ay,W,az,aA,aB,aC,C,aD,X,o int32
aE=m.G0
e=aE-16
m.G0=e
i= *_i32(a,uint32(l1))
f=i
x:Y=int32(*_u8(a,uint32(f)))
Z=0
if l0==Z{goto y
}
q=1
l=int32(*_u8(a,uint32(f)))
if uint32((l-48)&255)<10{c=q
goto b
}
if uint32((l&223-65)&255)<26{c=q
goto b
}
if uint32(l-45)<2{c=q
goto b
}
if l==95{c=q
goto b
}
if l==126{c=q
goto b
}
D=base.I32_extend8_s(l)
aa= *_i32(a,uint32(l0)+36)
if aa&1!=0{goto z
}
if aa&4==0{goto A
}
if D<33{c=1
goto b
}
if D==33{c=0
goto b
}
aG=int32(*_u8(a,uint32(l)+uint32(_consts[71])))
c=aG
b:if c&255!=0{goto i
}
y=Y-33
if 31<uint32(y){b=i
goto f
}
if int32(1)<<(uint(y)%32)&369102825!=0{goto i
}
if y!=4{goto B
}
ae=int32(*_u8(a,uint32(f)+1))
if uint32((ae-48)&255)<10{goto p
}
switch ae&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto p
default:b=i
}
f:r=int32(*_u8(a,uint32(b)))
if r==91{goto C
}
if 9<uint32((r-48)&255){goto a
}
G=int32(*_u8(a,uint32(b)+1))
if 9<uint32((G-48)&255){H=G
g=b+1
goto n
}
if r==48{goto a
}
aj=int32(*_u8(a,uint32(b)+2))
if 9<uint32((aj-48)&255){goto D
}
switch r-49{case 0:goto q
case 1:goto E
default:}
a:h=b
R=r
F:an=0
if l0==an{goto G
}
w=1
n=int32(*_u8(a,uint32(h)))
if uint32((n-48)&255)<10{d=w
goto c
}
if uint32((n&223-65)&255)<26{d=w
goto c
}
if uint32(n-45)<2{d=w
goto c
}
if n==95{d=w
goto c
}
if n==126{d=w
goto c
}
S=base.I32_extend8_s(n)
ao= *_i32(a,uint32(l0)+36)
if ao&1!=0{goto H
}
if ao&4==0{goto I
}
if S<33{d=1
goto c
}
if S==33{d=0
goto c
}
aX=int32(*_u8(a,uint32(n)+uint32(_consts[71])))
d=aX
c:if d&255!=0{goto j
}
T=R&255-33
if 28<uint32(T){x=h
goto k
}
if int32(1)<<(uint(T)%32)&335548393!=0{goto j
}
if T!=4{x=h
goto k
}
aq=int32(*_u8(a,uint32(h)+1))
if uint32((aq-48)&255)<10{goto r
}
switch aq&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto r
default:x=h
}
k: *_i32(a,uint32(e)+12)=x
J:if l0==0{goto K
}
au= *_i32(a,uint32(l0)+8)
if au!=0{goto L
}
M: *_i32(a,uint32(l0)+8)=0
av= *_i32(a,uint32(l0)+12)
if av!=0{goto N
}
O:B= *_i32(a,uint32(e)+12)
if b!=B{goto P
}
*_i32(a,uint32(l0)+12)=0
p=B
s:a9=int32(*_u8(a,uint32(p)))
if a9!=58{X=p
goto t
}
V=1
ax=int32(*_u8(a,uint32(p)+1))
if 9<uint32((ax-48)&255){o=V
goto d
}
ay=p+1
W=0
az=ax
Q:if 214748364<W{o=V
goto d
}
aA=W*10
aB=(az-48)&255
if aB^2147483647<aA{o=V
goto d
}
aC=aA+aB
C=ay+1
aD=int32(*_u8(a,uint32(C)))
if uint32((aD-48)&255)<10{ay=C
W=aC
az=aD
goto Q
}
if l0==0{X=C
goto t
}
*_i32(a,uint32(l0)+20)=aC
X=C
t: *_i32(a,uint32(l1))=X
o=0
d:m.G0=e+16
return o
u:b=f+1
goto f
v: *_i32(a,uint32(l0)+16)=E
if E==0{goto R
}
aO=int32(*_u8(a,uint32(f)))
if aO==64{goto u
}
aP= *_i32(a,uint32(l1))
b=aP
goto f
S:aM=Fn15458(m,i,ad)
a=m.M
aN=m.ExcPending
if aN!=0{goto e
}
E=aM
goto v
i:if Y==37{goto T
}
ag=1
U:f=f+ag
goto x
y:c=Z
goto b
z:ab=(D-91)&255
if 35<=uint32(ab){c=0
goto b
}
aF=int32(*_u8(a,uint32(ab)+uint32(_consts[72])))
c=aF
goto b
A:c=0
goto b
B:if y!=31{b=i
goto f
}
if l0==0{goto u
}
ac= *_i32(a,uint32(l0)+16)
if ac!=0{goto V
}
W:ad=f-i
aJ=int32(*_u8(a,uint32(l0)+36))
if aJ&2==0{goto S
}
aK=Fn15577(m,i,ad)
a=m.M
aL=m.ExcPending
if aL!=0{goto e
}
E=aK
goto v
V:aH= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[aH].(func(*base.Module,int32))(m,ac)
a=m.M
aI=m.ExcPending
if aI==0{goto W
}
e:return 0
p:af=int32(*_u8(a,uint32(f)+2))
if uint32((af-48)&255)<10{goto i
}
switch af&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto i
default:b=i
goto f
}
T:ag=3
goto U
R:o= -1
goto d
X:o=1
goto d
C:F=b+1
Y:ah=int32(*_u8(a,uint32(F)))
if ah==0{goto X
}
ai=F+1
if ah!=93{F=ai
goto Y
}
x=ai
goto k
n:if H&255!=46{goto a
}
I=int32(*_u8(a,uint32(g)+1))
if 9<uint32((I-48)&255){goto a
}
J=int32(*_u8(a,uint32(g)+2))
if 9<uint32((J-48)&255){K=J
L=g+2
goto o
}
if I==48{goto a
}
ak=int32(*_u8(a,uint32(g)+3))
if 9<uint32((ak-48)&255){goto Z
}
switch I-49{case 0:goto w
case 1:goto aa
default:goto a
}
D:H=aj
g=b+2
goto n
q:aQ=int32(*_u8(a,uint32(b)+3))
H=aQ
g=b+3
goto n
E:if 53<uint32(G&255){goto a
}
goto q
o: *_i32(a,uint32(e)+12)=L
if K&255!=46{goto a
}
al=e+12
z=1
j= *_i32(a,uint32(al))
N=int32(*_u8(a,uint32(j)))
if 9<uint32((N-48)&255){t=z
goto l
}
O=int32(*_u8(a,uint32(j)+1))
if 9<uint32((O-48)&255){s=j+1
goto g
}
if N==48{t=z
goto l
}
aS=int32(*_u8(a,uint32(j)+2))
if 9<uint32((aS-48)&255){s=j+2
goto g
}
switch N-49{case 0:goto ab
case 1:goto ac
default:t=z
}
l:if t!=0{goto a
}
aT= *_i32(a,uint32(e)+12)
aU=int32(*_u8(a,uint32(aT)))
if aU!=46{goto a
}
am=e+12
A=1
k= *_i32(a,uint32(am))
P=int32(*_u8(a,uint32(k)))
if 9<uint32((P-48)&255){v=A
goto m
}
Q=int32(*_u8(a,uint32(k)+1))
if 9<uint32((Q-48)&255){u=k+1
goto h
}
if P==48{v=A
goto m
}
aV=int32(*_u8(a,uint32(k)+2))
if 9<uint32((aV-48)&255){u=k+2
goto h
}
switch P-49{case 0:goto ad
case 1:goto ae
default:v=A
}
m:if v==0{goto J
}
goto a
Z:K=ak
L=g+3
goto o
w:aR=int32(*_u8(a,uint32(g)+4))
K=aR
L=g+4
goto o
aa:if 53<uint32(J&255){goto a
}
goto w
g: *_i32(a,uint32(al))=s
t=0
goto l
ac:if uint32(O)<=52{s=j+3
goto g
}
if O!=53{t=z
goto l
}
s=j+3
goto g
ab:s=j+3
goto g
h: *_i32(a,uint32(am))=u
v=0
goto m
ae:if uint32(Q)<=52{u=k+3
goto h
}
if Q!=53{v=A
goto m
}
u=k+3
goto h
ad:u=k+3
goto h
j:if R&255==37{goto af
}
as=1
ag:at=h+as
aY=int32(*_u8(a,uint32(at)))
h=at
R=aY
goto F
G:d=an
goto c
H:ap=(S-91)&255
if 35<=uint32(ap){d=0
goto c
}
aW=int32(*_u8(a,uint32(ap)+uint32(_consts[72])))
d=aW
goto c
I:d=0
goto c
r:ar=int32(*_u8(a,uint32(h)+2))
if uint32((ar-48)&255)<10{goto j
}
switch ar&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto j
default:x=h
goto k
}
af:as=3
goto ag
K:aZ= *_i32(a,uint32(e)+12)
p=aZ
goto s
L:a0= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[a0].(func(*base.Module,int32))(m,au)
a=m.M
a1=m.ExcPending
if a1!=0{goto e
}
goto M
N:a2= *(*int32)(unsafe.Add(a,_consts[70]))
m.T0[a2].(func(*base.Module,int32))(m,av)
a=m.M
a3=m.ExcPending
if a3!=0{goto e
}
goto O
P:aw=B-b
a4=int32(*_u8(a,uint32(l0)+36))
if a4&2!=0{goto ah
}
a7=Fn15458(m,b,aw)
a=m.M
a8=m.ExcPending
if a8!=0{goto e
}
U=a7
ai: *_i32(a,uint32(l0)+12)=U
if U!=0{p=B
goto s
}
o= -1
goto d
ah:a5=Fn15577(m,b,aw)
a=m.M
a6=m.ExcPending
if a6!=0{goto e
}
U=a5
goto ai
}
func Fn16134(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,aZ,a0,E,F,a1,a2,Z,r,a3,aa,ab,G,a4,H int32
var ac,a5,a6,ad,ae,u,v,w,b,x,l,y,z,a7,af,s int32
var a8,ag,ah,I,a9,J,ai,ba,t,i,p,K,aj,ak,A,bb int32
var al,am,L,an,N,e,bc,bd,O,P,be,bf,c,d,bg,bh int32
var B,ao,C,ap,aq,ar,f,as,at,D,au,av,aw,ax,n,ay int32
var az,aA,aB,aC,aD,aE,aF,aG,Q,aH,aI,bi,bj,bk,bl,bm int32
var bn,bo,aJ,aK,R,q,aL,aM,aN,aO,aP,aQ,aR,aS,aT,S int32
var aU,aV,bp,bq,br,bs,bt,bu,bv,aW,aX,T,j,k,U,V int32
var bw,bx,by,bz,W,X,bA,bB,aY,Y,o int32
g=0
if l0==g{goto n
}
if l1==0{goto o
}
if l0==l1{goto p
}
h=1
aZ= *_i32(a,uint32(l0)+4)
switch aZ-h{case 0:goto q
case 1:goto r
case 2,3,6,7:goto s
default:b=l0
x=g
l=g
y=h
case 17:o=h
goto a
}
g:z= *_i32(a,uint32(l1)+4)
if 18<uint32(z){t=g
goto d
}
if int32(1)<<(uint(z)%32)&408==0{goto t
}
af= *_i32(a,uint32(l1)+28)
if af!=0{goto u
}
ah=l1
v:I= *_i32(a,uint32(ah)+20)
if I==0{t=l1
goto d
}
a9= *_i32(a,uint32(I)+4)
if a9!=1{t=l1
goto d
}
J=I
ai=2
w:ba= *_i32(a,uint32(J)+40)
if 0<=ba{t=l1
goto d
}
i=J
p=ai
K=l1
j:if i==b{goto x
}
if l<2{goto h
}
if p!=3{goto h
}
am=b
y:L= *_i32(a,uint32(am)+20)
if L==0{goto h
}
if L!=i{am=L
goto y
}
return 1
n:return-2
o:return-2
p:return 0
a:return o
b:bg= *_i32(a,uint32(c)+28)
if bg==d{goto z
}
bh= *_i32(a,uint32(c)+24)
if bh==d{goto A
}
B=0
ao= *_i32(a,uint32(c)+20)
if ao!=0{goto B
}
f=B
as=c
C:at= *_i32(a,uint32(d)+20)
if at!=0{goto D
}
ax=d
n=B
E:if ax!=as{goto F
}
if n<=f{R=d
q=n
goto k
}
ay=(n-f)&7
if ay==0{goto G
}
az=n
aA=d
aB=ay
H:aC=1
aD=az-aC
aE= *_i32(a,uint32(aA)+20)
aF=aB-aC
if aF!=0{az=aD
aA=aE
aB=aF
goto H
}
aG=aD
Q=aE
I:if 4294967288<uint32(f-n){R=Q
q=f
goto k
}
aH=aG
aI=Q
J:bi= *_i32(a,uint32(aI)+20)
bj= *_i32(a,uint32(bi)+20)
bk= *_i32(a,uint32(bj)+20)
bl= *_i32(a,uint32(bk)+20)
bm= *_i32(a,uint32(bl)+20)
bn= *_i32(a,uint32(bm)+20)
bo= *_i32(a,uint32(bn)+20)
aJ= *_i32(a,uint32(bo)+20)
aK=aH-8
if f<aK{aH=aK
aI=aJ
goto J
}
R=aJ
q=f
k:if f<=q{T=c
goto l
}
aL=(f-q)&7
if aL==0{goto K
}
aM=f
aN=c
aO=aL
L:aP=1
aQ=aM-aP
aR= *_i32(a,uint32(aN)+20)
aS=aO-aP
if aS!=0{aM=aQ
aN=aR
aO=aS
goto L
}
aT=aQ
S=aR
M:if 4294967288<uint32(q-f){T=S
goto l
}
aU=aT
aV=S
N:bp= *_i32(a,uint32(aV)+20)
bq= *_i32(a,uint32(bp)+20)
br= *_i32(a,uint32(bq)+20)
bs= *_i32(a,uint32(br)+20)
bt= *_i32(a,uint32(bs)+20)
bu= *_i32(a,uint32(bt)+20)
bv= *_i32(a,uint32(bu)+20)
aW= *_i32(a,uint32(bv)+20)
aX=aU-8
if q<aX{aU=aX
aV=aW
goto N
}
T=aW
l:j=T
k=R
O:U= *_i32(a,uint32(k)+20)
V= *_i32(a,uint32(j)+20)
if U==V{goto P
}
if U==0{goto Q
}
if V!=0{j=V
k=U
goto O
}
return-2
i:c=l1
d=l0
goto b
e:b=u
x=l0
l=v
y=w
goto g
m:u=ad
v=ae
w=0
goto e
r:a6= *_i32(a,uint32(l0)+20)
ad=a6
ae=1
goto m
s:Z= *_i32(a,uint32(l0)+28)
if Z!=0{goto R
}
ab=l0
S:G= *_i32(a,uint32(ab)+20)
if G==0{goto T
}
a4= *_i32(a,uint32(G)+4)
if a4!=1{goto U
}
H=G
ac=2
V:a5= *_i32(a,uint32(H)+40)
if a5<0{ad=H
ae=ac
goto m
}
u=l0
v=0
w=h
goto e
q:a0= *_i32(a,uint32(l1)+4)
if a0!=1{goto W
}
E= *_i32(a,uint32(l0)+40)
if 0<=E{goto i
}
F= *_i32(a,uint32(l1)+40)
if 0<=F{goto i
}
a1= *_i32(a,uint32(l0)+32)
a2= *_i32(a,uint32(l1)+32)
if a1!=a2{goto i
}
if F<E{goto X
}
if F<=E{goto Y
}
return-1
W:b=l0
x=g
l=g
y=h
goto g
X:return 1
Y:b=l0
x=g
l=g
y=h
goto g
R:r=Z
Z:a3= *_i32(a,uint32(r)+4)
if a3==1{H=r
ac=3
goto V
}
aa= *_i32(a,uint32(r)+28)
if aa!=0{r=aa
goto Z
}
ab=r
goto S
T:u=l0
v=g
w=h
goto e
U:u=l0
v=g
w=h
goto e
f:bc= *_i32(a,uint32(b)+4)
if bc!=1{c=e
d=b
goto b
}
bd= *_i32(a,uint32(e)+4)
if bd!=1{c=e
d=b
goto b
}
O= *_i32(a,uint32(b)+40)
if 0<=O{c=e
d=b
goto b
}
P= *_i32(a,uint32(e)+40)
if 0<=P{c=e
d=b
goto b
}
be= *_i32(a,uint32(b)+32)
bf= *_i32(a,uint32(e)+32)
if be!=bf{c=e
d=b
goto b
}
if P<O{goto aa
}
if P<=O{c=e
d=b
goto b
}
return-1
d:if y!=0{e=l1
goto f
}
i=l1
p=0
K=t
goto j
t:if z==2{a7= *_i32(a,uint32(l1)+20)
i=a7
p=1
K=l1
goto j
}
if z!=18{t=g
goto d
}
return 1
u:s=af
ab:a8= *_i32(a,uint32(s)+4)
if a8==1{J=s
ai=3
goto w
}
ag= *_i32(a,uint32(s)+28)
if ag!=0{s=ag
goto ab
}
ah=s
goto v
x:if p==l{goto ac
}
if l<p{goto ad
}
al= -1
ae:return al
ac:aj=K
af:ak= -1
A= *_i32(a,uint32(aj)+28)
if A==0{o=ak
goto a
}
if A==x{goto ag
}
bb= *_i32(a,uint32(A)+4)
if bb!=1{aj=A
goto af
}
o=ak
goto a
ag:return 1
ad:al=1
goto ae
h:if l!=3{e=i
goto f
}
if p<2{e=i
goto f
}
an=i
ah:N= *_i32(a,uint32(an)+20)
if N==0{e=i
goto f
}
if N!=b{an=N
goto ah
}
o= -1
goto a
aa:return 1
z:return 1
A:return-1
B:C=ao
ap=B
ai:if C==d{o=1
goto a
}
aq=ap+1
ar= *_i32(a,uint32(C)+20)
if ar!=0{C=ar
ap=aq
goto ai
}
f=aq
as=C
goto C
D:D=at
au=B
aj:if c==D{goto ak
}
av=au+1
aw= *_i32(a,uint32(D)+20)
if aw!=0{D=aw
au=av
goto aj
}
ax=D
n=av
goto E
ak:return-1
F:return-2
G:aG=n
Q=d
goto I
K:aT=f
S=c
goto M
P:bw= *_i32(a,uint32(j)+28)
if k==bw{o=1
goto a
}
bx= *_i32(a,uint32(j)+24)
if bx==k{goto al
}
by= *_i32(a,uint32(k)+4)
if by!=1{goto c
}
bz= *_i32(a,uint32(j)+4)
if bz!=1{goto c
}
W= *_i32(a,uint32(k)+40)
if 0<=W{goto c
}
X= *_i32(a,uint32(j)+40)
if 0<=X{goto c
}
bA= *_i32(a,uint32(k)+32)
bB= *_i32(a,uint32(j)+32)
if bA!=bB{goto c
}
if X<W{goto am
}
if X<=W{goto c
}
return-1
Q:return-2
al:return-1
c:aY=k
an:Y= *_i32(a,uint32(aY)+24)
if Y==0{goto ao
}
if j!=Y{aY=Y
goto an
}
o=1
goto a
am:return 1
ao:return-1
}
func Fn16357(m*base.Module,l0 int32)int32{a:=m.M
var G,b,aA,H,q,aB,aC,aD,aE,r,I,aF,aG,k,J,aH int32
var f,aI,d,s,K,aJ,L,t,N,aK,O,P,aL,aM,aN,Q int32
var aO,R,S,aP,T,aQ,aR,U,aS,aT,aU,u,aV,V,W,aW int32
var aX,aY,v,aZ,X,Y,a0,Z,a1,aa,a2,a3,a4,w,ab,a5 int32
var x,ac,a6,a7,ad,c,y,ae,g,af,a8,ag,a9,z,h,i int32
var A,ah,ba,l,bb,bc,e,ai,aj,n,B,C,bd,ak,al,am int32
var be,bf,bg,bh,an,bi,bj,ao,bk,D,o,p,ap,aq,ar,j int32
var as,at,bl,bm,bn,bo,bp,bq,E,au,br,av,bs,F,aw,ax int32
var ay,bt,az,bu int32
var bv,bw,bx int64
G=0
b=Fn18827(m,96,9121103,97)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if b!=0{goto h
}
az=0
i:return az
b:Fn16358(m,b)
a=m.M
bu=m.ExcPending
if bu==0{return 0
}
a:return 0
h:H= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=H
q=Fn18721(m,H,20,9121103,107)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(b)+20)=q
if q==0{goto j
}
*_i32(a,uint32(b)+92)=1
aD= *_i32(a,uint32(l0))
aE= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=q+(aD-aE)
r= *_i32(a,uint32(l0)+4)
if r!=0{goto k
}
l:bv= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=bv
aG= *_i32(a,uint32(b)+24)
if aG!=0{goto m
}
n:aT= *_i32(a,uint32(l0)+36)
if aT!=0{goto o
}
*_i32(a,uint32(b)+36)=0
p:aX= *_i32(a,uint32(l0)+44)
if aX!=0{goto q
}
*_i32(a,uint32(b)+44)=0
r:Z= *_i32(a,uint32(l0)+28)
if Z!=0{goto s
}
t:a4= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=a4
bw= *_i64(a,uint32(l0)+52)
*_i64(a,uint32(b)+52)=bw
w= *_i32(a,uint32(l0)+64)
if w!=0{goto u
}
v:x= *_i32(a,uint32(l0)+60)
if x!=0{goto w
}
x:a7= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(b)+76)=a7
bx= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+80)=bx
ad=68
c=b+ad
y=0
ae=1
g=l0+ad
af= *_i32(a,uint32(g)+4)
if af==y{F=ae
goto c
}
a8= *_i32(a,uint32(g))
ag=Fn18843(m,a8,af*36,9120936,376)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(c))=ag
if ag!=0{goto y
}
z:F=0
c:aw=F
A:if aw==0{goto b
}
ax= *_i32(a,uint32(l0)+88)
if ax!=0{goto B
}
d:az=b
goto i
j:Fn18829(m,b,9121103,109)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
return 0
k:I= *_i32(a,uint32(r)+20)
*_i32(a,uint32(r)+20)=I+1
if base.B2i32(0<I)==0{goto b
}
aF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=aF
goto l
m:k=G
J=G
C:aH= *_i32(a,uint32(b)+20)
f=aH+k
aI= *_i32(a,uint32(l0)+20)
d=aI+k
s= *_i32(a,uint32(d))
if s!=0{goto D
}
E:L=d+4
t= *_i32(a,uint32(L))
if t!=0{goto F
}
G:O= *_i32(a,uint32(d+8))
if O==0{goto e
}
P=Fn19833(m,O)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(f+8))=P
if P!=0{goto e
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9121103,148,8688281)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Q=0
Fn17930(m,20,524299,Q,Q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
D:K= *_i32(a,uint32(s)+112)
*_i32(a,uint32(s)+112)=K+1
if base.B2i32(0<K)==0{goto b
}
aJ= *_i32(a,uint32(d))
*_i32(a,uint32(f))=aJ
goto E
F:N= *_i32(a,uint32(t)+20)
*_i32(a,uint32(t)+20)=N+1
if base.B2i32(0<N)==0{goto b
}
aK= *_i32(a,uint32(L))
*_i32(a,uint32(f+4))=aK
goto G
e:R= *_i32(a,uint32(d+12))
if R!=0{goto H
}
I:U=J+1
aS= *_i32(a,uint32(b)+24)
if uint32(U)<uint32(aS){k=k+20
J=U
goto C
}
goto n
H:S=d+16
aP= *_i32(a,uint32(S))
T=Fn18843(m,R,aP,9121103,154)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(f+12))=T
if T==0{goto b
}
aR= *_i32(a,uint32(S))
*_i32(a,uint32(f+16))=aR
goto I
o:aU= *_i32(a,uint32(l0)+40)
u=Fn18720(m,aU,2,9121103,173)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+36)=u
if u==0{goto b
}
V= *_i32(a,uint32(l0)+40)
W=V<<1
if W!=0{goto J
}
K: *_i32(a,uint32(b)+40)=V
goto p
J:aW= *_i32(a,uint32(l0)+36)
base.MemoryCopy(m,u,aW,W)
goto K
q:aY= *_i32(a,uint32(l0)+48)
v=Fn18720(m,aY,2,9121103,184)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(b)+44)=v
if v==0{goto b
}
X= *_i32(a,uint32(l0)+48)
Y=X<<1
if Y!=0{goto L
}
M: *_i32(a,uint32(b)+48)=X
goto r
L:a0= *_i32(a,uint32(l0)+44)
base.MemoryCopy(m,v,a0,Y)
goto M
s:a1= *_i32(a,uint32(l0)+32)
aa=Fn18843(m,Z,a1,9121103,194)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+28)=aa
if aa==0{goto b
}
a3= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=a3
goto t
u:ab= *_i32(a,uint32(w)+76)
*_i32(a,uint32(w)+76)=ab+1
if base.B2i32(0<ab)==0{goto b
}
a5= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+64)=a5
goto v
w:ac= *_i32(a,uint32(x)+76)
*_i32(a,uint32(x)+76)=ac+1
if base.B2i32(0<ac)==0{goto b
}
a6= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(b)+60)=a6
goto x
y:z= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+4)=z
if z==0{F=ae
goto c
}
h=y
i=z
A=y
N:ah=h*36
ba= *_i32(a,uint32(g))
l=ah+ba
bb= *_i32(a,uint32(l)+16)
if bb!=10861{D=h
o=i
p=A
goto f
}
bc= *_i32(a,uint32(c))
e=bc+ah
if A!=0{goto O
}
be= *_i32(a,uint32(l)+24)
bf=Fn18843(m,be,12,9120936,358)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(e)+24)=bf
bh= *_i32(a,uint32(l)+32)
an=Fn18843(m,bh,8,9120936,360)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(e)+32)=an
bj= *_i32(a,uint32(e)+24)
ao=0
bk= *_i32(a,uint32(g)+4)
D=h
o=bk
p=base.B2i32(bj==ao)|base.B2i32(an==ao)
f:ap=D+1
if uint32(ap)<uint32(o){h=ap
i=o
A=p
goto N
}
if p==0{aw=1
goto A
}
g:aq= *_i32(a,uint32(c))
ar= *_i32(a,uint32(c)+4)
if ar!=0{goto P
}
av=aq
Q:Fn18829(m,av,9120936,453)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i64(a,uint32(c))=0
goto z
O:ai=0
*_i32(a,uint32(e)+32)=ai
*_i32(a,uint32(e)+24)=ai
aj=h+1
if uint32(i)<=uint32(aj){goto g
}
n=e+68
B=l+52
C=aj
R:bd= *_i32(a,uint32(B))
if bd!=10861{goto S
}
ak=0
*_i32(a,uint32(n))=ak
*_i32(a,uint32(n-8))=ak
al=36
am=C+1
if uint32(am)<uint32(i){n=n+al
B=B+al
C=am
goto R
}
goto g
S:D=C
o=i
p=1
goto f
P:j=aq+32
as=0
at=ar
T:bl= *_i32(a,uint32(j-16))
if bl==10861{goto U
}
E=at
V:au=as+1
if uint32(au)<uint32(E){j=j+36
as=au
at=E
goto T
}
br= *_i32(a,uint32(c))
av=br
goto Q
U:bm= *_i32(a,uint32(j-8))
Fn18829(m,bm,9120936,450)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(j))
Fn18829(m,bo,9120936,451)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(c)+4)
E=bq
goto V
B:ay=Fn18840(m,ax,9121103,225)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(b)+88)=ay
if ay==0{goto b
}
goto d
goto d
}
func Fn16450(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,ar,c,as,R,i,at,S,au,T,av,A,d,aw,ax,U int32
var ay,V,az,aA,t,aB,aC,aD,aE,b,B,W,j,aF,aG,aH int32
var X,aI,Y,C,aJ,Z,aK,aL,aM,aN,aO,aP,aa,aQ,aR,aS int32
var ab,aT,D,aU,aV,ac,aW,aX,e,aY,k,aZ,a0,a1,ad,a2 int32
var a3,ae,af,a4,a5,a6,a7,ag,a8,h,E,F,ah,a9,ba,bb int32
var v,G,bc,bd,be,l,H,I,ai,bf,bg,bh,w,bi,bj,bk int32
var u,aj,bl,bm,x,n,J,K,ak,bn,bo,bp,o,al,bq,y int32
var br,bs,bt,bu,L,bv,N,bw,am,O,bx,by,P,Q,bz,bA int32
var an,bB,bC,bD,ao,f,p,g,q,bE,bF,ap,bG,bH,bI,bJ int32
var aq,bK,r,s int32
_=bx
z=0
ar=m.G0
c=ar-16
m.G0=c
if l0==z{r=z
s=c
goto b
}
as= *_i32(a,uint32(l0))
if as!=0{r=z
s=c
goto b
}
R= *_i32(a,uint32(l0)+uint32(_consts[73]))
if R!=0{A=R
goto h
}
i=Fn18827(m,24,9122269,17)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[73]))=i
S= -1
if i==0{r=S
s=c
goto b
}
au= *_i32(a,uint32(l0)+uint32(_consts[74]))
if au==0{A=i
goto h
}
if i!=0{goto o
}
T=0
p:if T==0{r=S
s=c
goto b
}
av= *_i32(a,uint32(l0)+uint32(_consts[73]))
A=av
h: *_i32(a,uint32(l0)+52)=1
d=l0+4092
aw=Fn18804(m,256)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto d
}
U=Fn19019(m,4,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if U!=0{b=U
goto i
}
V=0
az=Fn18825(m,V,V,10955)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto d
}
t=Fn18826(m,12,9133043,40)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if t!=0{goto q
}
r:Fn18829(m,t,9133043,53)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
f=l0
p=d
g=c
q=0
c:switch q{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:}
*_i32(a,uint32(f)+52)=1
Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9133944,2379,9138213)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
aq=0
Fn17930(m,20,786691,aq,aq)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
w: *_i32(a,uint32(f)+124)=1
j:r= -1
s=g
b:m.G0=s+16
return r
a:return 0
o: *_i32(a,uint32(i)+16)=l0
*_i32(a,uint32(i)+12)=10597
T=1
goto p
v: *_i32(a,uint32(p))=0
bH= *_i32(a,uint32(g)+12)
r=bH
s=g
goto b
t: *_i32(a,uint32(f)+52)=6
goto j
u: *_i32(a,uint32(f)+52)=5
goto j
s: *_i32(a,uint32(f)+52)=1
Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9133944,2365,9138213)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ap=0
Fn17930(m,20,405,ap,ap)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto w
d:f=l0
p=d
g=c
q=0
goto c
i:B= *_i32(a,uint32(d))
if B!=0{goto x
}
W= *_i32(a,uint32(b)+4)
if W==0{goto y
}
j=W
z:aF= *_i32(a,uint32(j)+16)
switch aF-1{case 0:goto A
case 1:goto B
case 2:goto C
default:}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9133043,247,9138179)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aa=0
Fn17930(m,51,786691,aa,aa)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+4)
Fn17175(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
D:ao=0
*_i32(a,uint32(b)+4)=ao
*_i32(a,uint32(d))=ao
goto d
q: *_i64(a,uint32(t)+4)=0
aC=Fn19022(m,4,1,t)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{b=t
goto i
}
goto r
f:Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9133043,P,9138179)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
an=0
Fn17930(m,51,Q,an,an)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(b)+4)
Fn17175(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto D
y:ab=Fn19019(m,5,1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ab==0{goto E
}
x=ab
F:n= *_i32(a,uint32(x))
J=0
if n==J{o=J
goto k
}
K= *_i32(a,uint32(n))
if K==0{o=J
goto k
}
ak=K-1
*_i32(a,uint32(n))=ak
bn= *_i32(a,uint32(n)+8)
*_i32(a,uint32(n)+8)=base.B2i32(bn!=0)|base.B2i32(K<3)
bo= *_i32(a,uint32(n)+4)
bp= *_i32(a,uint32(bo+ak<<2))
o=bp
k:if o!=0{goto G
}
al= *_i32(a,uint32(x)+8)
if al!=0{goto H
}
I:y=Fn18827(m,28,9133043,83)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if y==0{goto g
}
*_i32(a,uint32(y)+16)=0
bs= *_i32(a,uint32(y)+8)
Fn18829(m,bs,9133043,95)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn18829(m,y,9133043,97)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
g: *_i32(a,uint32(b)+4)=0
f=l0
p=d
g=c
q=1
goto c
x: *_i32(a,uint32(b)+4)=B
j=B
goto z
B:C= *_i32(a,uint32(d))
if C==0{goto d
}
*_i32(a,uint32(b)+4)=C
aJ= *_i32(a,uint32(C)+24)
Z=Fn18737(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if Z==0{goto J
}
aL=Fn18737(m,Z)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aN)+24)=aL
P=234
Q=102
goto f
A: *_i32(a,uint32(d))=j
aI= *_i32(a,uint32(b)+4)
Y=2
*_i32(a,uint32(aI)+16)=Y
*_i32(a,uint32(b)+4)=0
f=l0
p=d
g=c
q=Y
goto c
C: *_i32(a,uint32(j)+20)=0
aG= *_i32(a,uint32(j)+12)
*_i32(a,uint32(c+12))=aG
Fn17175(m,j)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
X=0
*_i32(a,uint32(b)+4)=X
*_i32(a,uint32(d))=X
f=l0
p=d
g=c
q=3
goto c
J:P=227
Q=786691
goto f
G: *_i32(a,uint32(b)+4)=o
if l1!=0{goto K
}
*_i32(a,uint32(o)+8)=0
O=o
L: *_i32(a,uint32(O)+20)=A
*_i32(a,uint32(O)+4)=l2
bx=Fn18732(m,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
P=276
Q=102
goto f
E:D=0
aU=Fn18804(m,256)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{u=D
goto e
}
ac=0
aW=Fn18825(m,ac,ac,10955)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{u=D
goto e
}
e=Fn18827(m,12,9133043,361)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if e==0{u=D
goto e
}
k=Fn19436(m,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if k!=0{goto M
}
N:if k!=0{goto O
}
P: *_i32(a,uint32(e))=k
if k==0{goto Q
}
ae=0
*_i32(a,uint32(e)+8)=ae
*_i32(a,uint32(e)+4)=ae
af=1
a4=Fn19022(m,5,af,e)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{u=af
goto e
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9133043,393,9089460)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ag=0
Fn17930(m,51,101,ag,ag)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
h= *_i32(a,uint32(e))
if h==0{goto l
}
E=0
if h==E{v=E
goto m
}
F= *_i32(a,uint32(h))
if F==0{v=E
goto m
}
ah=F-1
*_i32(a,uint32(h))=ah
a9= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+8)=base.B2i32(a9!=0)|base.B2i32(F<3)
ba= *_i32(a,uint32(h)+4)
bb= *_i32(a,uint32(ba+ah<<2))
v=bb
m:if v==0{goto l
}
G=v
R:bc= *_i32(a,uint32(G)+8)
Fn18829(m,bc,9133043,95)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn18829(m,G,9133043,97)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
l= *_i32(a,uint32(e))
H=0
if l==H{w=H
goto n
}
I= *_i32(a,uint32(l))
if I==0{w=H
goto n
}
ai=I-1
*_i32(a,uint32(l))=ai
bf= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l)+8)=base.B2i32(bf!=0)|base.B2i32(I<3)
bg= *_i32(a,uint32(l)+4)
bh= *_i32(a,uint32(bg+ai<<2))
w=bh
n:if w!=0{G=w
goto R
}
l:bi= *_i32(a,uint32(e))
Fn19439(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn18829(m,e,9133043,401)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
u=0
e:aj=u
S:if aj==0{goto g
}
bl=Fn19019(m,5,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
x=bl
goto F
M: *_i32(a,uint32(k)+20)=10956
goto N
O: *_i32(a,uint32(k)+24)=10957
goto P
Q:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9133043,367,9089460)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
ad=0
Fn17930(m,51,524303,ad,ad)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn18829(m,e,9133043,368)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
aj=0
goto S
H:bq= *_i32(a,uint32(x)+4)
if uint32(al)<=uint32(bq){goto g
}
goto I
K:L=Fn18826(m,20,9133043,260)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
N= *_i32(a,uint32(b)+4)
*_i32(a,uint32(N)+8)=L
if L!=0{base.MemoryCopy(m,L,l1,int32(20))
O=N
goto L
}
Fn17175(m,N)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
am=0
*_i32(a,uint32(b)+4)=am
f=l0
p=d
g=c
q=am
goto c
}
func Fn16919(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,f,w,X,Y,Z,x,aa,ab,ac,ad,ae,af,ag,ah,l int32
var ai,y,aj,ak,al,am,z,n,an,ao,ap,o,h,aq,ar,as int32
var at,A,au,B,av,aw,ax,ay,C,az,aA,aB,aC,aD,aE,aF int32
var D,aG,p,d,aH,aI,aJ,aK,E,aL,aM,aN,aO,F,aP,aQ int32
var q,r,aR,aS,aT,aU,aV,aW,G,aX,e,aY,b,c,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,H,a7,a8,a9,ba,I,J,bb,bc,bd int32
var be,K,bf,bg,bh,bi,bj,L,bk,bl,N,O,P,s,bm,bn int32
var bo,bp,bq,br,Q,bs,bt,bu,bv,bw,R,bx,by,bz,t,bA int32
var bB,bC,bD,bE,u,g,v,i,bF,bG,bH,j,bI,bJ,S,bK int32
var bL,T,bM,bN,bO,bP,bQ,bR,bS,U,bT,V,bU,bV,W int32
var bW,bX int64
k= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+1896)
w=Fn16963(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if w!=0{goto o
}
ab= *_i32(a,uint32(l0)+2284)
if ab==0{goto p
}
q:am= *_i32(a,uint32(l0)+2396)
if am==1{z=2540
goto r
}
s:z=260
r:n=z+l0
an= *_i32(a,uint32(l0)+12)
ao= *_i32(a,uint32(an)+116)
ap=int32(*_u8(a,uint32(ao)+40))
if ap&8!=0{goto t
}
au= *_i32(a,uint32(l0)+1856)
if au!=0{goto c
}
u:B=0
av=Fn16341(m,l0,B,n,B)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if 0<av{goto c
}
Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9121391,1458,8425004)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
C=0
Fn16899(m,l0,80,786691,C,C)
a=m.M
az=m.ExcPending
if az==0{return 0
}
a:return 0
o:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9121391,1413,8425004)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
x=0
Fn16899(m,l0,80,w,x,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return 0
g:return W
p:if f==0{goto h
}
ac= *_i32(a,uint32(f))
ad=Fn16960(m,l0,ac,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto h
}
af= *_i32(a,uint32(f)+664)
if af!=0{goto v
}
ag= *_i32(a,uint32(f)+584)
if ag!=0{goto w
}
ah= *_i32(a,uint32(f)+744)
l=base.B2i32(ah!=0)
i:if l!=0{goto j
}
h:ai= *_i32(a,uint32(l0)+1856)
if ai!=0{goto j
}
y=0
aj=Fn16561(m,l0,y)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{W=y
goto g
}
j:al= *_i32(a,uint32(l0)+2284)
if al==0{goto s
}
goto q
v:l=0
goto i
w:l=1
goto i
c:bW=int64(*_i32(a,uint32(l0)+2036))
aA=Fn18870(m,l1,bW,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto x
}
y:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9121391,1497,8425004)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
D=0
Fn16899(m,l0,80,786691,D,D)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
return 0
t:o=0
z:h=o+n
aq=int32(*_u8(a,uint32(h)))
if aq!=0{goto c
}
ar=int32(*_u8(a,uint32(h+1)))
if ar!=0{goto c
}
as=int32(*_u8(a,uint32(h+2)))
if as!=0{goto c
}
at=int32(*_u8(a,uint32(h+3)))
if at!=0{goto c
}
A=o+4
if A!=32{o=A
goto z
}
goto u
A:p= *_i32(a,uint32(l0)+1896)
d=p+588
aH= *_i32(a,uint32(l0)+2284)
if aH!=0{goto B
}
aN= *_i32(a,uint32(l0)+64)
if aN==0{goto C
}
D:F=0
aP= *_i32(a,uint32(l0)+36)
if aP!=772{b=F
c=d
goto b
}
aQ=int32(*_u8(a,uint32(l0)+2010))
if aQ&16==0{b=F
c=d
goto b
}
q=32
*_i32(a,uint32(l0)+1948)=q
r=l0+1916
aR= *_i32(a,uint32(l0)+1856)
if aR!=0{b=q
c=r
goto b
}
aS= *_i32(a,uint32(k))
aT=Fn19282(m,aS,r,32,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if 0<aT{b=q
c=r
goto b
}
Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9121391,1526,8425004)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
G=0
Fn16899(m,l0,80,786691,G,G)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
return 0
x:aC=Fn18872(m,l1,n,32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto A
}
goto y
b:aZ=Fn18859(m,l1,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto k
}
if b!=0{goto E
}
F:a3=Fn18860(m,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto G
}
k:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9121391,1547,8425004)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
H=0
Fn16899(m,l0,80,786691,H,H)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
return 0
B:aI= *_i32(a,uint32(l0)+36)
if aI==772{aM= *_i32(a,uint32(l0)+2008)
b=int32(uint32(aM)>>15)&32
c=d
goto b
}
Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9121391,1507,8425004)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
E=0
Fn16899(m,l0,70,259,E,E)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
return 0
H:e= *_i32(a,uint32(p)+584)
aY= *_i32(a,uint32(l0)+36)
if aY!=772{b=e
c=d
goto b
}
*_i32(a,uint32(l0)+1948)=e
if e==0{b=e
c=d
goto b
}
base.MemoryCopy(m,l0+1916,d,e)
b=e
c=d
goto b
C:aO= *_i32(a,uint32(p))
if aO!=772{goto H
}
goto D
G:a8= *_i32(a,uint32(l0)+12)
a9= *_i32(a,uint32(a8)+116)
ba=int32(*_u8(a,uint32(a9)+40))
if ba&8==0{goto l
}
I= *_i32(a,uint32(l0)+940)
J= *_i32(a,uint32(I)+256)
if uint32(J)<=255{goto I
}
J:Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9121391,1556,8425004)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
K=0
Fn16899(m,l0,80,786691,K,K)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
return 0
E:a1=Fn18872(m,l1,c,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto k
}
goto F
l:bg=Fn18859(m,l1,2)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto K
}
if l0==0{goto e
}
bl= *_i32(a,uint32(l0))
if bl!=0{goto e
}
N= *_i32(a,uint32(l0)+1000)
if N!=0{s=N
goto m
}
O= *_i32(a,uint32(l0)+4)
if O==0{goto e
}
P= *_i32(a,uint32(O)+8)
if P!=0{s=P
goto m
}
e:s=0
m:bm=Fn16408(m,l0,s,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto L
}
bo=Fn18860(m,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{goto M
}
bt=Fn18859(m,l1,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{goto N
}
by=Fn16959(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{goto d
}
t= *_i32(a,uint32(k)+172)
if t==0{goto d
}
bA= *_i32(a,uint32(l0)+12)
bB= *_i32(a,uint32(bA)+116)
bC=int32(*_u8(a,uint32(bB)+40))
if bC&8==0{goto O
}
P:if t==0{goto Q
}
bE= *_i32(a,uint32(t))
u=bE
R:if u<=0{goto d
}
g=0
S:v= *_i32(a,uint32(k)+172)
i=0
if v==i{j=i
goto f
}
if g<0{j=i
goto f
}
bF= *_i32(a,uint32(v))
if bF<=g{j=i
goto f
}
bG= *_i32(a,uint32(v)+4)
bH= *_i32(a,uint32(bG+g<<2))
j=bH
f:bX=int64(*_i32(a,uint32(j)))
bI=Fn18870(m,l1,bX,1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{goto T
}
Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9121391,1591,8425004)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
T=0
Fn16899(m,l0,80,786691,T,T)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
return 0
I:bb=Fn18873(m,l1,I,J,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto l
}
goto J
K:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9121391,1563,8425004)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
L=0
Fn16899(m,l0,80,786691,L,L)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
return 0
L:return 0
M:Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9121391,1573,8425004)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Q=0
Fn16899(m,l0,80,786691,Q,Q)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
return 0
N:Fn17928(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn17929(m,9121391,1579,8425004)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
R=0
Fn16899(m,l0,80,786691,R,R)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
return 0
d:bN=Fn18870(m,l1,0,1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto U
}
n:Fn17928(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17929(m,9121391,1599,8425004)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
U=0
Fn16899(m,l0,80,786691,U,U)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
return 0
O:bD= *_i32(a,uint32(l0)+760)
if 771<bD{goto d
}
goto P
Q:u= -1
goto R
T:S=g+1
if S!=u{g=S
goto S
}
goto d
V:V=0
bU=Fn16753(m,l0,l1,128,V,V)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
W=base.B2i32(bU!=0)
goto g
U:bP=Fn18860(m,l1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP!=0{goto V
}
goto n
goto n
}
func Fn17490(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,aG,c,W,X,Y,q,j,w,Z,aa,D,k,e,E,d int32
var F,ab,ac,n,aH,ad,aI,aJ,ae,g,G,x,H,af,aK,aL int32
var r,ag,I,ah,ai,aj,aM,aN,ak,aO,J,al,aP,am,K,aQ int32
var aR,an,ao,y,ap,aq,aS,ar,as,at,aT,aU,aV,h,i,au int32
var l,L,aW,z,N,o,aX,av,s,f,t,O,aw,aY,aZ,ax int32
var a0,a1,P,ay,a2,Q,a3,a4,az,a5,a6,aA,a7,a8,R,a9 int32
var aB,aC,ba,bb,S,aD,T,A,bc,B,bd,be,C,aE,b int32
var p,bf,u,aF,U,V,bg,bh,bi,bj,bk,bl int64
v=0
aG=m.G0
c=aG-48
m.G0=c
W= *_i32(a,uint32(l1)+4)
switch W-23{case 0:X=5
Y=13
q=6
goto e
case 1:goto k
default:b=v
}
a:m.G0=c+48
return b
e:p=0
*_i64(a,uint32(c))=p
*_i64(a,uint32(c)+8)=p
*_i64(a,uint32(c)+16)=p
*_i64(a,uint32(c)+24)=p
*_i64(a,uint32(c)+32)=p
*_i64(a,uint32(c)+40)=p
j= *_i32(a,uint32(l1))
if j<Y{b=v
goto a
}
w= *_i32(a,uint32(l1)+8)
Z=1
aa=0
D=aa
k=aa
e=v
E=W
d=v
l:F=k+w
ab=int32(*_i8(a,uint32(F)))
if k!=X<<(uint(Z)%32){goto f
}
ac=ab&255
switch ac-43{case 0,2:l=k
L=E
goto g
case 1:goto f
default:}
if ac==90{l=k
L=E
goto g
}
f:n=0
if base.B2i32(uint32(ab-48)<10)==0{b=n
goto a
}
if k==j-Z{b=n
goto a
}
aH=int32(*_i8(a,uint32(F)))
ad=F+1
aI=int32(*_i8(a,uint32(ad)))
if base.B2i32(uint32(aI-48)<10)==0{b=n
goto a
}
if k==j-2{b=n
goto a
}
aJ=int32(*_i8(a,uint32(ad)))
ae=aJ+aH*10
g=ae-528
G=D+1
x= *_i32(a,uint32(l1)+4)
if x==23{goto m
}
H=D
n:af=H<<2
aK= *_i32(a,uint32(af)+uint32(_consts[75]))
if g<aK{b=n
goto a
}
aL= *_i32(a,uint32(af)+uint32(_consts[76]))
if aL<g{b=n
goto a
}
r=ae-480
switch H{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
default:h=e
i=d
}
b:au=k+2
if G!=q{D=G
k=au
e=h
E=x
d=i
goto l
}
l=au
L=x
g:if L!=24{s=l
goto h
}
aW=int32(*_u8(a,uint32(l+w)))
if aW!=46{s=l
goto h
}
z=0
N=l|1
if j<=N{b=z
goto a
}
o=0
v:aX=int32(*_i8(a,uint32(o+(N+w))))
if uint32(aX-48)<10{goto w
}
if o==0{b=z
goto a
}
if l^-1+j==o{b=z
goto a
}
s=o+N
h:f=0
t=s+w
O=int32(*_u8(a,uint32(t)))
switch O-43{case 0,2:goto x
case 1:b=f
goto a
default:}
if O!=90{b=f
goto a
}
if s+1==j{goto c
}
b=f
goto a
k:X=6
Y=15
q=7
goto e
m:H=G
goto n
u: *_i32(a,uint32(c))=g
h=e
i=d
goto b
t: *_i32(a,uint32(c)+4)=g
h=e
i=d
goto b
s: *_i32(a,uint32(c)+8)=g
h=e
i=d
goto b
r:if d==1{goto y
}
aO= *_i32(a,uint32(d<<2)+uint32(_consts[77]))
J=aO
i:if J<g{b=n
goto a
}
*_i32(a,uint32(c)+12)=g
al=2
aP= *_i32(a,uint32(d<<(uint(al)%32))+uint32(_consts[78]))
am=r+aP-49
*_i32(a,uint32(c)+28)=am
if al<=d{goto z
}
y=e+1899
ap=d+14
A:aq=5
aS=base.I32_div_s(ap*13,aq)
ar=100
as=base.I32_div_s(y,ar)
at=y-as*ar
aT=base.I32_div_s(y,int32(400))
aU=base.I32_div_s(base.I32_extend8_s(at),int32(4))
aV=base.I32_rem_s(r+aS+at+aT+as*aq+base.I32_extend8_s(aU)-42,int32(7))
*_i32(a,uint32(c)+24)=aV
h=e
i=d
goto b
q:ai=r-49
*_i32(a,uint32(c)+16)=ai
h=e
i=ai
goto b
p:if x==23{goto B
}
ah=g+e
*_i32(a,uint32(c)+20)=ah
h=ah
i=d
goto b
o:ag=g*100-1900
*_i32(a,uint32(c)+20)=ag
h=ag
i=d
goto b
B:if r<98{goto C
}
I=g
D: *_i32(a,uint32(c)+20)=I
h=I
i=d
goto b
C:I=r+52
goto D
y:aj=e+1900
aM=base.I32_rem_s(aj,int32(400))
if aM==0{J=29
goto i
}
if e&3!=0{goto E
}
aN=base.I32_rem_s(aj,int32(100))
ak=base.B2i32(aN!=0)
F:J=ak|28
goto i
E:ak=0
goto F
z:K=e+1900
aQ=base.I32_rem_s(K,int32(400))
if aQ!=0{goto G
}
ao=1
H: *_i32(a,uint32(c)+28)=ao+am
y=K
ap=d+2
goto A
G:if e&3!=0{goto I
}
aR=base.I32_rem_s(K,int32(100))
an=base.B2i32(aR!=0)
J:ao=an
goto H
I:an=0
goto J
w:av=o+1
if l^-1+j!=av{o=av
goto v
}
b=z
goto a
c:aE=1
if l0==0{b=aE
goto a
}
bg= *_i64(a,uint32(c)+40)
*_i64(a,uint32(l0)+40)=bg
bh= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l0)+32)=bh
bi= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l0)+24)=bi
bj= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l0)+16)=bj
bk= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+8)=bk
bl= *_i64(a,uint32(c))
*_i64(a,uint32(l0))=bl
b=aE
goto a
x:if s+5!=j{b=f
goto a
}
aw=t+1
aY=int32(*_i8(a,uint32(aw)))
if base.B2i32(uint32(aY-48)<10)==0{b=f
goto a
}
aZ=int32(*_i8(a,uint32(aw)))
ax=t+2
a0=int32(*_i8(a,uint32(ax)))
if base.B2i32(uint32(a0-48)<10)==0{b=f
goto a
}
a1=int32(*_i8(a,uint32(ax)))
P=a1+aZ*10-528
ay=q+1
a2= *_i32(a,uint32(l1)+4)
if a2==23{goto K
}
Q=q
L:a3= *_i32(a,uint32(Q<<2)+uint32(_consts[75]))
if P<a3{b=f
goto a
}
a4= *_i32(a,uint32(Q<<2)+uint32(_consts[76]))
if a4<P{b=f
goto a
}
az=t+3
a5=int32(*_i8(a,uint32(az)))
if base.B2i32(uint32(a5-48)<10)==0{b=f
goto a
}
a6=int32(*_i8(a,uint32(az)))
aA=t+4
a7=int32(*_i8(a,uint32(aA)))
if base.B2i32(uint32(a7-48)<10)==0{b=f
goto a
}
a8=int32(*_i8(a,uint32(aA)))
R=a8+a6*10-528
a9= *_i32(a,uint32(l1)+4)
if a9==23{goto M
}
aB=ay
N:aC=aB<<2
ba= *_i32(a,uint32(aC)+uint32(_consts[75]))
if R<ba{b=f
goto a
}
bb= *_i32(a,uint32(aC)+uint32(_consts[76]))
if bb<R{b=f
goto a
}
if l0==0{goto c
}
S=R*60+P*3600
if S==0{goto c
}
aD=0
if O==45{goto O
}
T=aD-S
P:A=0
bc=m.G0
B=bc-16
m.G0=B
bd=Fn17481(m,c,B+8)
a=m.M
if bd==A{C=A
goto d
}
bf= *_i64(a,uint32(B)+8)
u=bf+base.I64_extend_i32_s(aD)*86400
if 0<u{goto Q
}
U=base.I64_extend_i32_s(T)
if u==0{V=U
goto j
}
if U<int64(-9223372036854775807-1)-u{C=A
goto d
}
V=U
j:be=Fn17482(m,u+V,c)
a=m.M
C=be
d:m.G0=B+16
if C==0{b=f
goto a
}
goto c
K:Q=ay
goto L
M:aB=q+2
goto N
O:T=S
goto P
Q:aF=base.I64_extend_i32_s(T)
if aF<=u^9223372036854775807{V=aF
goto j
}
C=A
goto d
}
func Fn18272(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,ap,o,n,aq,ar,S,as,at,au,T,av,F,U,aw,V int32
var ax,W,X,N,G,s,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,x,t,Y,H,c,aO,Z,aP,v,aQ int32
var aR,I,aS,aT,aU,aV,aW,aX,aa,q,aY,J,aZ,a0,a1,a2 int32
var a3,ab,d,a4,e,a5,f,a6,K,a7,a8,ac,ad,ae,O,p int32
var a9,P,ba,af,r,bb,bc,bd,be,bf,bg,L,bh,bi,bj,bk int32
var bl,bm,bn,ag,y,Q,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int32
var by,bz,bA,bB,ah,ai,aj,bC,bD,bE,bF,bG,bH,ak,bI,bJ int32
var w,g,h,i,j,k,l,bK,bL,al,bM,z,A,B,C,D int32
var E,bN,bO,bP,bQ,bR,bS,u,bT,bU,R,bV,am,an,bW,bX int32
var bY,bZ,ao int32
b=0
ap=m.G0
o=ap-48
m.G0=o
*_i32(a,uint32(o)+44)=b
*_i32(a,uint32(o)+40)=b
if l1!=0{goto l
}
m:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9128758,280,8479335)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
S=0
Fn17930(m,16,786690,S,S)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
ao=b
n:m.G0=o+48
return ao
o:if l3==2{W=b
goto i
}
at= *_i32(a,uint32(l1)+12)
if at!=0{goto p
}
F=b
q:if l3!=0{W=F
goto i
}
U=8419125
aw= *_i32(a,uint32(l1)+16)
if aw==0{N=U
G=F
s=b
goto h
}
V=Fn17750(m,l1,o+44)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if V!=0{N=U
G=F
s=V
goto h
}
u=0
d:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9128758,329,8479335)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
R=0
Fn17930(m,16,524304,R,R)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
am=R
an=u
r:bW= *_i32(a,uint32(o)+44)
Fn18831(m,bW,an,9128758,330)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(o)+40)
Fn18829(m,bY,9128758,331)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ao=am
goto n
l:n= *_i32(a,uint32(l1)+8)
if n!=0{goto o
}
goto m
a:return 0
h:ay=Fn17217(m,l0,l2,128)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{u=s
goto d
}
aA=Fn17763(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(o)+36)=aA
*_i32(a,uint32(o)+32)=N
aC=Fn17237(m,l0,9823661,o+32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC<=0{u=s
goto d
}
if s!=0{goto s
}
t:if G!=0{goto u
}
v:x=m.G0
t=x+ -64
m.G0=t
Y=0
*_i32(a,uint32(t)+60)=Y
if n==Y{goto w
}
H=524291
c=Fn17282(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if c!=0{goto x
}
Z=H
y:g=b
h=b
i=b
j=b
k=Z
l=0
b:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9125353,214,8479274)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
al=0
Fn17930(m,16,k,al,al)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
z=0
A=g
B=h
C=i
D=j
E=l
f:Fn17307(m,B)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn17307(m,C)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn17307(m,D)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(t)+60)
Fn18831(m,bQ,A,9125353,218)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17285(m,E)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
m.G0=t- -64
if z!=0{am=1
an=s
goto r
}
u=s
goto d
i:if l3==1{goto z
}
X=8553211
A:N=X
G=W
s=b
goto h
p:au= *_i32(a,uint32(l1)+24)
T=Fn17746(m,l1,au,o+40)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if T==0{u=b
goto d
}
F=T
goto q
z:X=8419140
goto A
s: *_i32(a,uint32(o)+20)=9844351
*_i32(a,uint32(o)+16)=l2
aE=Fn17237(m,l0,9791391,o+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE<=0{u=s
goto d
}
aG= *_i32(a,uint32(o)+44)
aH=Fn18162(m,l0,aG,s,l2+4)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{u=s
goto d
}
goto t
u: *_i32(a,uint32(o)+4)=9844351
*_i32(a,uint32(o))=l2
aJ=Fn17237(m,l0,9792793,o)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ<=0{u=s
goto d
}
aL= *_i32(a,uint32(o)+40)
aM=Fn18162(m,l0,aL,G,l2+4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{u=s
goto d
}
goto v
x:aP= *_i32(a,uint32(n)+20)
if aP!=0{goto B
}
a3= *_i32(a,uint32(n))
ab= *_i32(a,uint32(a3)+4)
d=Fn17308(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if d==0{w=H
goto e
}
e=Fn17308(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if e==0{goto C
}
f=Fn17308(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if f==0{goto D
}
K=524304
a7=Fn17769(m,n,d,e,f,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{g=b
h=d
i=e
j=f
k=K
l=c
goto b
}
ac= *_i32(a,uint32(n)+4)
if ac==0{goto E
}
ad= *_i32(a,uint32(n)+12)
ae= *_i32(a,uint32(n)+8)
if ae==0{goto F
}
O= *_i32(a,uint32(n)+28)
p=Fn17795(m,n,ac,O,x+-4,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if p==0{goto G
}
P= *_i32(a,uint32(n)+32)
if P!=0{goto H
}
af=0
I:r=524320
bb=Fn17217(m,l0,l2,128)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
bd=Fn19057(m,ab)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(t)+16)=bd
bf=Fn17237(m,l0,9740684,x+-48)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf<=0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
if ab==407{goto J
}
bw=Fn18163(m,l0,9361835,d,l2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
K:by=Fn18163(m,l0,9717972,e,l2)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
bA=Fn18163(m,l0,9717966,f,l2)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
ah= *_i32(a,uint32(t)+60)
if ah!=0{goto L
}
M:bE=Fn18163(m,l0,9612980,ae,l2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
if ad!=0{goto N
}
j:ak=1
if P==0{z=ak
A=p
B=d
C=e
D=f
E=c
goto f
}
bI=Fn18266(m,l0,9362016,P,af,l2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{z=ak
A=p
B=d
C=e
D=f
E=c
goto f
}
g=p
h=d
i=e
j=f
k=r
l=c
goto b
w:Z=786690
goto y
e:g=b
h=0
i=b
j=b
k=w
l=c
goto b
B:v=524320
aQ=Fn17217(m,l0,l2,128)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{w=v
goto e
}
I= *_i32(a,uint32(n)+16)
if I==0{w=v
goto e
}
aS=Fn19057(m,I)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(t)+48)=aS
aU=Fn17237(m,l0,8631964,x+-16)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<=0{w=v
goto e
}
aW=Fn17237(m,l0,9843598,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<=0{w=v
goto e
}
aa=0
switch I-713{case 0:goto O
case 1,4,5,6,7,9,11,12,15:J=aa
goto k
case 2:goto P
case 3:goto Q
case 8:goto R
case 10:q=24172224
goto c
case 13:goto S
case 14:goto T
case 16:goto U
case 17:goto V
case 18:goto W
case 19:goto X
case 20:goto Y
case 21:goto Z
default:}
switch I-409{case 0:goto aa
default:J=aa
case 6:goto ab
}
k:if J==0{goto ac
}
aZ=Fn17217(m,l0,l2,128)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{w=v
goto e
}
*_i32(a,uint32(t)+32)=J
a1=Fn17237(m,l0,9741225,x+-32)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1<=0{g=b
h=b
i=b
j=b
k=v
l=c
goto b
}
z=1
A=b
B=b
C=b
D=b
E=c
goto f
c:aY= *_i32(a,uint32(q))
J=aY
goto k
Q:q=24172336
goto c
P:q=24172328
goto c
ab:q=24172320
goto c
O:q=24172312
goto c
aa:q=24172304
goto c
Y:q=24172296
goto c
W:q=24172288
goto c
U:q=24172280
goto c
S:q=24172272
goto c
R:q=24172264
goto c
Z:q=24172256
goto c
X:q=24172248
goto c
V:q=24172240
goto c
T:q=24172232
goto c
ac:z=1
A=b
B=b
C=b
D=b
E=c
goto f
C:g=b
h=d
i=0
j=b
k=H
l=c
goto b
D:g=b
h=d
i=e
j=0
k=H
l=c
goto b
E:g=0
h=d
i=e
j=f
k=K
l=c
goto b
F:g=0
h=d
i=e
j=f
k=K
l=c
goto b
G:g=0
h=d
i=e
j=f
k=K
l=c
goto b
H:ba= *_i32(a,uint32(n)+36)
af=ba
goto I
J:L=0
bh= *_i32(a,uint32(n))
bi= *_i32(a,uint32(bh)+4)
if bi!=407{y=L
goto g
}
bj= *_i32(a,uint32(n)+44)
if bj==0{y=L
goto g
}
bk= *_i32(a,uint32(n)+48)
if bk==0{y=L
goto g
}
bl= *_i32(a,uint32(n)+52)
if bl==0{goto ad
}
bm= *_i32(a,uint32(n)+56)
if bm==0{y=L
goto g
}
bn= *_i32(a,uint32(n)+60)
if bn!=0{goto ae
}
ag=683
af:y=ag
g:Q=y
ag:if Q==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
bo=Fn17217(m,l0,l2,128)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
bq=Fn19057(m,Q)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(t))=bq
bs=Fn17237(m,l0,9740668,t)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs<=0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
bu=Fn18163(m,l0,9361472,d,l2)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{goto K
}
g=p
h=d
i=e
j=f
k=r
l=c
goto b
ad:Q=682
goto ag
ae:ag=0
goto af
L:if O==4{goto ah
}
ai=9362549
ai:if O==2{goto aj
}
aj=ai
ak:bC=Fn18266(m,l0,aj,ah,p,l2)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
goto M
ah:ai=9362569
goto ai
aj:aj=9362595
goto ak
N:bG=Fn18163(m,l0,9612767,ad,l2)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{g=p
h=d
i=e
j=f
k=r
l=c
goto b
}
goto j
goto j
}
func Fn18302(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var P,Q,t,R,S,T,U,V,W,X,Y,h,Z,aa,ab,ac int32
var i,u,b,c,k,d,n,v,r,e,w,x,K,f,o,y int64
var l,g,j,z,A,B,C,s,D,E,F,ad,p,ae,q,af int64
var G,ag,H,ah,ai,I,aE,N,L,aj,ak,al,am,an,ao,ap int64
var aF,O,aq,ar,J,aG,as,at,aH,au,av,aw,aI,ax,ay,az int64
var aJ,aK,aA,aB,aL,aC,aD,aM,aN int64
P= *_i32(a,uint32(l2)+4)
i=base.I64_extend_i32_s(P)
Q= *_i32(a,uint32(l1)+20)
t=1
u=base.I64_extend_i32_s(Q<<(uint(t)%32))
b=int64(*_i32(a,uint32(l2)))
c=int64(*_i32(a,uint32(l1)+24))
R= *_i32(a,uint32(l2)+8)
k=base.I64_extend_i32_s(R)
d=int64(*_i32(a,uint32(l1)+16))
S= *_i32(a,uint32(l2)+12)
n=base.I64_extend_i32_s(S)
T= *_i32(a,uint32(l1)+12)
v=base.I64_extend_i32_s(T<<(uint(t)%32))
U= *_i32(a,uint32(l2)+16)
r=base.I64_extend_i32_s(U)
e=int64(*_i32(a,uint32(l1)+8))
V= *_i32(a,uint32(l2)+20)
w=base.I64_extend_i32_s(V)
W= *_i32(a,uint32(l1)+4)
x=base.I64_extend_i32_s(W<<(uint(t)%32))
X= *_i32(a,uint32(l2)+24)
K=base.I64_extend_i32_s(X)
f=int64(*_i32(a,uint32(l1)))
Y= *_i32(a,uint32(l2)+28)
h=19
o=base.I64_extend_i32_s(Y*h)
Z= *_i32(a,uint32(l1)+36)
y=base.I64_extend_i32_s(Z<<(uint(t)%32))
aa= *_i32(a,uint32(l2)+32)
l=base.I64_extend_i32_s(aa*h)
g=int64(*_i32(a,uint32(l1)+32))
ab= *_i32(a,uint32(l2)+36)
j=base.I64_extend_i32_s(ab*h)
ac= *_i32(a,uint32(l1)+28)
z=base.I64_extend_i32_s(ac<<(uint(t)%32))
A=base.I64_extend_i32_s(Q)
B=base.I64_extend_i32_s(T)
C=base.I64_extend_i32_s(W)
s=base.I64_extend_i32_s(X*h)
D=base.I64_extend_i32_s(Z)
E=base.I64_extend_i32_s(ac)
F=base.I64_extend_i32_s(V*h)
ad=i*v+b*d+e*k+n*x+f*r+F*y+g*s+o*z+l*c+j*u
p=33554432
ae=ad+p
q=26
af=d*i+b*A+k*B+e*n+r*C+f*w+s*D+g*o+l*E+j*c+ae>>(uint(q)%64)
G=16777216
ag=af+G
H=25
ah=i*u+b*c+k*d+n*v+r*e+w*x+K*f+o*y+l*g+j*z+ag>>(uint(H)%64)
ai=ah+p
I=4227858432
aE=ah-ai&I
*_u32(a,uint32(l0)+24)=uint32(aE)
N=base.I64_extend_i32_s(S*h)
L=base.I64_extend_i32_s(U*h)
aj=base.I64_extend_i32_s(R*h)
ak=base.I64_extend_i32_s(P*h)*y+b*f+g*aj+N*z+c*L+u*F+d*s+o*v+l*e+j*x
al=ak+p
am=f*i+b*C+aj*D+g*N+L*E+c*F+s*A+d*o+l*B+j*e+al>>(uint(q)%64)
an=am+G
ao=i*x+b*e+f*k+N*y+g*L+z*F+c*s+o*u+l*d+j*v+an>>(uint(H)%64)
ap=ao+p
aF=ao-ap&I
*_u32(a,uint32(l0)+8)=uint32(aF)
O=base.I64_extend_i32_s(Y)
aq=c*i+b*E+k*A+d*n+r*B+e*w+C*K+f*O+l*D+j*g+ai>>(uint(q)%64)
ar=aq+G
J=4261412864
aG=aq-ar&J
*_u32(a,uint32(l0)+28)=uint32(aG)
as=e*i+b*B+k*C+f*n+L*D+g*F+s*E+c*o+l*A+j*d+ap>>(uint(q)%64)
at=as+G
aH=as-at&J
*_u32(a,uint32(l0)+12)=uint32(aH)
au=base.I64_extend_i32_s(aa)
av=i*z+b*g+c*k+n*u+d*r+v*w+e*K+O*x+f*au+j*y+ar>>(uint(H)%64)
aw=av+p
aI=av-aw&I
*_u32(a,uint32(l0)+32)=uint32(aI)
ax= -67108864
ay=ad-ae&ax+at>>(uint(H)%64)
az=ay+p
aJ=af-ag&J+int64(uint64(az)>>(uint(q)%64))
*_u32(a,uint32(l0)+20)=uint32(aJ)
aK=ay-az&I
*_u32(a,uint32(l0)+16)=uint32(aK)
aA=g*i+b*D+k*E+c*n+r*A+d*w+B*K+e*O+au*C+f*base.I64_extend_i32_s(ab)+aw>>(uint(q)%64)
aB=aA+G
aL=aA-aB&J
*_u32(a,uint32(l0)+36)=uint32(aL)
aC=ak-al&ax+aB>>(uint(H)%64)*19
aD=aC+p
aM=am-an&J+int64(uint64(aD)>>(uint(q)%64))
*_u32(a,uint32(l0)+4)=uint32(aM)
aN=aC-aD&I
*_u32(a,uint32(l0))=uint32(aN)
return
}
func Fn19134(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,aj,b,G,ak,q,al,H,am,I,an,ao,c,J,l,K int32
var ap,aq,L,ar,as,at,au,r,N,av,O,h,aw,ax,ay,az int32
var aA,aB,aC,aD,s,aE,aF,P,n,aG,aH,aI,Q,aJ,R,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,S,aU,aV,aW,aX,aY,aZ int32
var T,a0,a1,a2,a3,U,t,a4,a5,V,a6,a7,a8,a9,W,ba int32
var bb,bc,bd,be,o,bf,bg,u,bh,bi,bj,bk,bl,v,bm,i int32
var bn,w,bo,bp,e,X,Y,bq,br,bs,bt,Z,x,bu,bv,bw int32
var bx,by,bz,y,z,A,aa,bA,bB,f,ab,bC,B,C,D,bD int32
var ac,bE,bF,ad,p,bG,bH,bI,bJ,bK,bL,ae,bM,bN,d,af int32
var bO,bP,bQ,bR,ag,bS,bT,bU,ah,bV,bW,j,bX,bY,bZ,b0 int32
var b1,b2,b3,ai,b4,b5,b6,b7,b8,b9,k,ca,cb,cc,cd,ce int32
var E int32
var F int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=at,az,aH,aK,aM,aR,a1,a6,bc,b2,b4,b6,b8,cb,cd
g=0
aj=m.G0
b=aj-1072
m.G0=b
F=0
*_i64(a,uint32(b)+24)=F
*_i64(a,uint32(b)+16)=F
*_i64(a,uint32(b)+8)=F
G=Fn17205(m,l0,133,g,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if G<0{goto p
}
c=l0
J=G
l=g
q:if l1!=0{goto r
}
K=11779
s:ap=Fn18939(m,b+8,K,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{k=g
goto e
}
L=b+8
ar=int32(*_u8(a,uint32(L)+12))
as=ar|1
*_u8(a,uint32(L)+12)=uint8(as)
at=Fn17932(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
r=0
*_i32(a,uint32(b)+32)=r
N=Fn17205(m,c,133,r,r)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if N<0{goto h
}
O=0
h=Fn17903(m,b+32,9254522,O,O,l5,l3,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if h==0{goto h
}
ax=Fn17897(m,h,11782,b+8)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto c
}
az=Fn17932(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn17863(m,h,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto t
}
u:s=N
i:aE=Fn17216(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto j
}
P=0
n=Fn17205(m,c,133,P,P)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if n<0{goto j
}
if s<n{goto v
}
j:aH=Fn17935(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c:Fn17890(m,h)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
U= *_i32(a,uint32(b)+32)
if U!=0{ai=U
goto k
}
h:t=0
a4=Fn17205(m,c,128,J,t)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if 0<=a4{goto w
}
x:b2=Fn17935(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
k=t
e:Fn18937(m,b+8)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if l==0{E=k
goto l
}
cb=Fn17221(m,l)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn17198(m,l)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
E=k
l:m.G0=b+1072
return E
a:return 0
p:q=Fn17197(m,24168720)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if q==0{E=g
goto l
}
H=Fn17220(m,q,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
I=0
an=Fn17205(m,H,133,I,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=H
J=an
l=q
goto q
r:K=l1
goto s
m:b6=Fn17933(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=Fn17935(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
k=t
goto e
k:b4=Fn17933(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
k=ai
goto e
y:a1=Fn17935(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto c
n:aR=Fn17933(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(b)+32)
if l5&1!=0{goto z
}
S=l5
A:aU=Fn18426(m,aT,S)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto B
}
goto c
t:aD= *_i32(a,uint32(b)+32)
if aD!=0{goto n
}
goto u
v:Q=Fn17920(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if Q<0{goto C
}
R=8388607
D:if R&Q!=524556{goto y
}
aK=Fn17933(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn17932(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn17863(m,h,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{s=n
goto i
}
aQ= *_i32(a,uint32(b)+32)
if aQ==0{s=n
goto i
}
goto n
C:R=2147483647
goto D
z:S=133
goto A
B:aW= *_i32(a,uint32(b)+32)
Fn18570(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+32)=0
Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9118718,86,8671941)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
T=0
Fn17930(m,9,126,T,T)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto c
w:V=0
*_i32(a,uint32(b)+1068)=V
*_i32(a,uint32(b)+1060)=V
a6=Fn17932(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if l5&1!=0{goto E
}
if l5&2!=0{goto F
}
W=9209583
G:ba=Fn19115(m,b+1060,b+1056,b+1068,W,c,11782,b+8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto m
}
H:bc=Fn17935(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(b)+1060)
*_i32(a,uint32(b)+1064)=be
o= *_i32(a,uint32(b)+1068)
bf=Fn37990(m,o,9171829)
a=m.M
if bf==0{goto I
}
bl=Fn37990(m,o,9171546)
a=m.M
if bl==0{goto J
}
y=0
z=Fn37997(m,o)
a=m.M
A=Fn37997(m,9171829)
a=m.M
if z<=A+1{f=y
goto f
}
aa=o+z-A
bA=Fn37990(m,aa,9171829)
a=m.M
if bA!=0{f=y
goto f
}
bB=int32(*_u8(a,uint32(aa-1)))
if bB!=32{f=y
goto f
}
f=z+(A^ -1)
f:if 0<f{goto K
}
if l5&3!=2{goto d
}
bL= *_i32(a,uint32(b)+1056)
ae=0
bM=Fn20003(m,b+1064,bL,ae,ae,1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
d=bM
b:if d!=0{j=d
goto g
}
d:af=0
bO=Fn17921(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{j=af
goto g
}
Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9118718,208,8420819)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ag=0
Fn17930(m,9,524301,ag,ag)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
j=af
g:bX= *_i32(a,uint32(b)+1068)
Fn18829(m,bX,9118718,210)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(b)+1060)
b0= *_i32(a,uint32(b)+1056)
Fn18836(m,bZ,b0,9118718,211)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if j!=0{ai=j
goto k
}
goto x
E:a8=Fn19116(m,b+1060,b+1056,b+1068,9171489,c,11782,b+8,3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto H
}
goto m
F:W=9172482
goto G
L:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9118718,160,8420819)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
ah=0
Fn17930(m,9,104,ah,ah)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn19131(m,i)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
j=v
goto g
I:bg= *_i32(a,uint32(b)+1056)
u=Fn17069(m,b+1064,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if u==0{goto d
}
bi=Fn18386(m,u,l3,l4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17071(m,u)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
d=bi
goto b
J:v=0
bm= *_i32(a,uint32(b)+1056)
i=Fn19129(m,b+1064,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if i==0{d=v
goto b
}
w=Fn18943(m,b+32,1024,0,b+8)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if w<0{goto L
}
bp=m.G0
e=bp-16
m.G0=e
X=e+12
Y=e+8
if X!=0{goto M
}
N:if Y!=0{goto O
}
P:bs= *_i32(a,uint32(e)+12)
bt= *_i32(a,uint32(e)+8)
Z=0
x=Fn19158(m,bs,24125804,b+32,w,bt,Z,Z)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
m.G0=e+16
Fn19131(m,i)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn18832(m,b+32,w)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if x==0{d=v
goto b
}
bx=Fn18386(m,x,l3,l4)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17071(m,x)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
d=bx
goto b
M:bq= *_i32(a,uint32(i))
*_i32(a,uint32(X))=bq
goto N
O:br= *_i32(a,uint32(i)+4)
*_i32(a,uint32(Y))=br
goto P
K:ab= *_i32(a,uint32(b)+1068)
if f== -1{goto Q
}
B=f
R:C=56
S:D= *_i32(a,uint32(C)+uint32(_consts[79]))
bD=int32(*_u8(a,uint32(D)+8))
if bD&1!=0{goto o
}
ac= *_i32(a,uint32(D)+12)
bE=Fn37997(m,ac)
a=m.M
if bE!=B{goto o
}
bF=Fn18853(m,ac,ab,B)
a=m.M
if bF==0{p=D
goto T
}
o:ad=C-4
if ad!= -4{C=ad
goto S
}
p=0
T:if p==0{goto d
}
bG= *_i32(a,uint32(p)+96)
if bG==0{goto d
}
bH= *_i32(a,uint32(p))
bI= *_i32(a,uint32(b)+1056)
bJ=Fn17063(m,bH,0,b+1064,bI,l3,l4)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
d=bJ
goto b
Q:bC=Fn37997(m,ab)
a=m.M
B=bC
goto R
}
func Fn19684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var be,b,ah,bf,bg,f,u,ai,aj,bh,k,bi,J,ak,al,K int32
var h,L,l,am,N,an,ao,v,w,ap,aq,bj,bk,bl,ar,as int32
var x,at,i,au,av,d,aw,ax,ay,az,g,y,bm,aA,bn,aB int32
var bo,aC,bp,z,O,aD,aE,aF,A,aG,bq,P,aH,aI,j,aJ int32
var Q,R,aK,aL,B,C,D,aM,E,F,S,n,o,G,T,H int32
var aN,aO,p,q,br,r,aP,U,aQ,aR,bs,V,s,bt,W,aS int32
var X,aT,aU,aV,Y,Z,aa,aW,ab,aX,aY,bu,aZ,a0,a1,e int32
var a2,a3,ac,a4,a5,c,bv,bw,a6,a7,bx,by,bz,ad,ae,bA int32
var bB,bC,bD,t,a8,a9,bE,bF,af,ba,I,bG,bH,bb,bI,bJ int32
var bc,bd,bK,ag int32
be=m.G0
b=be-2096
m.G0=b
ah= -1
if l1==0{ag=ah
goto e
}
bf=Fn18862(m,b+20,l1,l2)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if bf==0{ag=ah
goto e
}
f=l0
u=1
j:ai=46
aj=Fn37989(m,f,ai)
a=m.M
bh=int32(*_u8(a,uint32(aj)))
if bh==ai{goto k
}
k=0
l:if k!=0{goto m
}
bi=Fn37997(m,f)
a=m.M
J=bi
n:ak=9510480
al=int32(*_u8(a,uint32(f)))
if al==0{goto o
}
K=f+1
h=ak
L=3
l=al
p:am=int32(*_u8(a,uint32(h)))
if l!=am{v=h
w=l
goto c
}
if am==0{v=h
w=l
goto c
}
if L==0{v=h
w=l
goto c
}
N=1
an=h+N
ao=int32(*_u8(a,uint32(K)))
if ao!=0{K=K+N
h=an
L=L-N
l=ao
goto p
}
v=an
w=0
c:ap=v
aq=w
q:bj=int32(*_u8(a,uint32(ap)))
if aq-bj!=0{goto r
}
*_i32(a,uint32(b)+16)=512
as=4
x=f+as
at=b+48
i=0
au=b+16
av= *_i32(a,uint32(au))
d=J-as
switch d+1{case 0:e=i
goto a
case 1:B=d
C=d
goto f
default:}
aw=3
ax=d&aw
ay=0
if uint32(aw)<=uint32(d-1){goto s
}
aD=ay
aE=i
t:aF=aD
A=aE
aG=ax
u:bq=int32(*_u8(a,uint32(A+x)))
if bq==45{goto v
}
P=aF
w:aH=1
aI=aG-aH
if aI!=0{aF=P
A=A+aH
aG=aI
goto u
}
j=P
x:if j==0{goto y
}
if uint32(av)<uint32(j){e=i
goto a
}
Q=at
R=0
z:aK=int32(*_i8(a,uint32(R+x)))
if aK<0{e=i
goto a
}
*_i32(a,uint32(Q))=aK
aL=R+1
if j!=aL{Q=Q+4
R=aL
goto z
}
B=j
C=j+1
f:if uint32(C)<uint32(d){goto A
}
a1=B
B: *_i32(a,uint32(au))=a1
e=1
a:a2=e
C:if a2==0{goto g
}
a3= *_i32(a,uint32(b)+16)
if a3==0{I=u
goto h
}
ac=b+48
a4=a3
a5=u
D:c= *_i32(a,uint32(ac))
if uint32(c)<=127{goto E
}
if uint32(c)<=2047{goto F
}
if uint32(c)<=65535{goto G
}
if 1114111<uint32(c){goto g
}
ad=63
ae=128
bA=c&ad|ae
*_u8(a,uint32(b)+13)=uint8(bA)
bB=int32(uint32(c)>>18)|240
*_u8(a,uint32(b)+10)=uint8(bB)
bC=int32(uint32(c)>>6)&ad|ae
*_u8(a,uint32(b)+12)=uint8(bC)
bD=int32(uint32(c)>>12)&ad|ae
*_u8(a,uint32(b)+11)=uint8(bD)
t=4
d:a8=b+10
a9=0
*_u8(a,uint32(t+a8))=uint8(a9)
bE=Fn18872(m,b+20,a8,t)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if bE!=0{goto H
}
af=a9
I:ba=a4-1
if ba!=0{ac=ac+4
a4=ba
a5=af
goto D
}
I=af
h:if k!=0{goto J
}
bI=Fn18870(m,b+20,0,1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
if bI!=0{goto K
}
bc=0
L:bd=bc
M:Fn18876(m,b+20)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
ag=bd
e:m.G0=b+2096
return ag
b:return 0
g:bd= -1
goto M
k:k=aj
goto l
m:J=k-f
goto n
o:ap=ak
aq=0
goto q
r:bk=Fn18872(m,b+20,f,J)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if bk!=0{goto N
}
ar=0
O:I=ar
goto h
N:ar=u
goto O
P:a2=0
goto C
s:az=ay
g=i
Q:y=g+x
bm=int32(*_u8(a,uint32(y)))
if bm==45{goto R
}
aA=az
S:bn=int32(*_u8(a,uint32(y+1)))
if bn==45{goto T
}
aB=aA
U:bo=int32(*_u8(a,uint32(y+2)))
if bo==45{goto V
}
aC=aB
W:bp=int32(*_u8(a,uint32(y+3)))
if bp==45{goto X
}
z=aC
Y:O=g+4
if O!=d&-4{az=z
g=O
goto Q
}
if ax==0{j=z
goto x
}
aD=z
aE=O
goto t
R:aA=g
goto S
T:aB=g+1
goto U
V:aC=g+2
goto W
X:z=g+3
goto Y
v:P=A
goto w
y:aJ=0
B=aJ
C=aJ
goto f
A:D=B
aM=C
E=72
F=i
S=128
Z:n=36
o=1
G=aM
T=F
aa:H=int32(*_u8(a,uint32(G+x)))
aN=H-65
if uint32(aN&255)<=25{p=aN
goto i
}
aO=H-97
if uint32(aO&255)<=25{p=aO
goto i
}
if uint32((H-58)&255)<246{goto P
}
p=H-22
i:q=0
br=base.I32_div_u_s(T^-1,o)
if uint32(br)<uint32(p){e=q
goto a
}
r=p*o+T
if uint32(E+26)<=uint32(n){goto ab
}
aP=n+(0-E)
ac:if uint32(n)<=uint32(E){goto ad
}
U=aP
ae:if uint32(U)<=uint32(p){goto af
}
if F!=0{goto ag
}
bs=base.I32_div_u_s(r,int32(700))
V=bs
ah:s=D+1
bt=base.I32_div_u_s(V,s)
W=V+bt
if uint32(W)<456{goto ai
}
aS=0
X=W
aj:aT=aS+36
aU=base.I32_div_u_s(X,int32(35))
if 15959<uint32(X){aS=aT
X=aU
goto aj
}
aV=aT
Y=aU
ak:Z=base.I32_div_u_s(r,s)
if uint32(S^-1)<uint32(Z){e=q
goto a
}
if uint32(av)<=uint32(D){e=q
goto a
}
aa=r-s*Z
aW=2
ab=at+aa<<(uint(aW)%32)
aX=(D-aa)<<(uint(aW)%32)
if aX!=0{goto al
}
am:aY=Z+S
*_i32(a,uint32(ab))=aY
bu=base.I32_div_u_s(Y*36&65532,(Y+38)&65535)
aZ=1
a0=G+aZ
if uint32(a0)<uint32(d){D=s
aM=a0
E=aV+bu
F=aa+aZ
S=aY
goto Z
}
a1=s
goto B
ab:aP=26
goto ac
ad:U=1
goto ae
af:aQ=36-U
if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aQ)*base.I64_extend_i32_u(o))>>32))!=0{e=q
goto a
}
aR=G+1
if uint32(aR)<uint32(d){n=n+36
o=aQ*o
G=aR
T=r
goto aa
}
e=q
goto a
ag:V=int32(uint32(r-F)>>1)
goto ah
ai:aV=0
Y=W
goto ak
al:base.MemoryCopy(m,ab+4,ab,aX)
goto am
E: *_u8(a,uint32(b)+10)=uint8(c)
t=1
goto d
F:bv=c&63|128
*_u8(a,uint32(b)+11)=uint8(bv)
bw=int32(uint32(c)>>6)|192
*_u8(a,uint32(b)+10)=uint8(bw)
t=2
goto d
G:a6=63
a7=128
bx=c&a6|a7
*_u8(a,uint32(b)+12)=uint8(bx)
by=int32(uint32(c)>>12)|224
*_u8(a,uint32(b)+10)=uint8(by)
bz=int32(uint32(c)>>6)&a6|a7
*_u8(a,uint32(b)+11)=uint8(bz)
t=3
goto d
H:af=a5
goto I
J:bG=Fn18870(m,b+20,46,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
if bG!=0{goto an
}
bb=0
ao:f=k+1
u=bb
goto j
an:bb=I
goto ao
K:bc=I
goto L
}
func Fn20255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,c,ae,af,e,ag,p,ah,ai,aj,A,ak,al,am,an,ao int32
var B,ap,aq,d,C,D,ar,as,at,E,au,av,aw,F,G,H int32
var ax,ay,az,aA,x,y,z,aB,b,I,t,J,K,aC,aD,aE int32
var L,q,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,N,r,s int32
var f,g,O,h,l,i,n,j,o,P,Q,R,S,T,k,U int64
var V,u,W,X,Y,Z,aa,ab,ac,v,by,bz,bA,bB,bC,bD int64
var ad,bE,bF,bG int64
w=0
c=l0+16
if l2==w{goto e
}
if l1==0{goto f
}
ap=int32(*_u8(a,uint32(l0)+4))
if ap&1!=0{goto g
}
aB=m.G0
b=aB-32
m.G0=b
I= *_i32(a,uint32(c)+48)
if I==0{goto h
}
t= -1
J=1
*_i32(a,uint32(c)+48)=I-J
ad= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+8)=ad
bE= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b))=bE
K=127
aC=base.I32_wrap_i64(ad)&K
*_u8(a,uint32(b)+8)=uint8(aC)
aD=int32(*_u8(a,uint32(b)+12))
aE=aD&K
*_u8(a,uint32(b)+12)=uint8(aE)
L= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+16)=l3
q=0
aF=Fn18031(m,L,q,q,b,J)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{r=q
s=t
goto b
}
aH=Fn18036(m,L,l1,b+16,l2,l3)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{r=q
s=t
goto b
}
aJ=Fn20253(m,c,b+16,l1,l3)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{r=q
s=t
goto b
}
aL=int32(*_u8(a,uint32(b)+16))
aM=int32(*_u8(a,uint32(c)+16))
aN=aL^aM
*_u8(a,uint32(b)+16)=uint8(aN)
aO=int32(*_u8(a,uint32(b)+17))
aP=int32(*_u8(a,uint32(c)+17))
aQ=aO^aP
*_u8(a,uint32(b)+17)=uint8(aQ)
aR=int32(*_u8(a,uint32(b)+18))
aS=int32(*_u8(a,uint32(c)+18))
aT=aR^aS
*_u8(a,uint32(b)+18)=uint8(aT)
aU=int32(*_u8(a,uint32(b)+19))
aV=int32(*_u8(a,uint32(c)+19))
aW=aU^aV
*_u8(a,uint32(b)+19)=uint8(aW)
aX=int32(*_u8(a,uint32(b)+20))
aY=int32(*_u8(a,uint32(c)+20))
aZ=aX^aY
*_u8(a,uint32(b)+20)=uint8(aZ)
a0=int32(*_u8(a,uint32(b)+21))
a1=int32(*_u8(a,uint32(c)+21))
a2=a0^a1
*_u8(a,uint32(b)+21)=uint8(a2)
a3=int32(*_u8(a,uint32(b)+22))
a4=int32(*_u8(a,uint32(c)+22))
a5=a3^a4
*_u8(a,uint32(b)+22)=uint8(a5)
a6=int32(*_u8(a,uint32(b)+23))
a7=int32(*_u8(a,uint32(c)+23))
a8=a6^a7
*_u8(a,uint32(b)+23)=uint8(a8)
a9=int32(*_u8(a,uint32(b)+24))
ba=int32(*_u8(a,uint32(c)+24))
bb=a9^ba
*_u8(a,uint32(b)+24)=uint8(bb)
bc=int32(*_u8(a,uint32(b)+25))
bd=int32(*_u8(a,uint32(c)+25))
be=bc^bd
*_u8(a,uint32(b)+25)=uint8(be)
bf=int32(*_u8(a,uint32(b)+26))
bg=int32(*_u8(a,uint32(c)+26))
bh=bf^bg
*_u8(a,uint32(b)+26)=uint8(bh)
bi=int32(*_u8(a,uint32(b)+27))
bj=int32(*_u8(a,uint32(c)+27))
bk=bi^bj
*_u8(a,uint32(b)+27)=uint8(bk)
bl=int32(*_u8(a,uint32(b)+28))
bm=int32(*_u8(a,uint32(c)+28))
bn=bl^bm
*_u8(a,uint32(b)+28)=uint8(bn)
bo=int32(*_u8(a,uint32(b)+29))
bp=int32(*_u8(a,uint32(c)+29))
bq=bo^bp
*_u8(a,uint32(b)+29)=uint8(bq)
br=int32(*_u8(a,uint32(b)+30))
bs=int32(*_u8(a,uint32(c)+30))
bt=br^bs
*_u8(a,uint32(b)+30)=uint8(bt)
bu=int32(*_u8(a,uint32(b)+31))
bv=int32(*_u8(a,uint32(c)+31))
bw=bu^bv
*_u8(a,uint32(b)+31)=uint8(bw)
bF= *_i64(a,uint32(b)+24)
bG= *_i64(a,uint32(b)+16)
if bF|bG==0{goto i
}
Fn18832(m,l1,l3)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
N=t
j:r=0
s=N
b: *_i32(a,uint32(c)+44)=s
m.G0=b+32
return base.B2i32(0<r)
e:ae= *_i32(a,uint32(c)+44)
return base.B2i32(ae==0)
f:af=m.G0
e=af-32
m.G0=e
f= *_i64(a,uint32(c))
g=56
O=f<<(uint(g)%64)
h=65280
l=40
i=16711680
n=24
j=4278190080
o=8
P=f&i<<(uint(n)%64)|f&j<<(uint(o)%64)
Q=O|f&h<<(uint(l)%64)|P
R=Q|(int64(uint64(f)>>(uint(o)%64))&j|int64(uint64(f)>>(uint(n)%64))&i|(int64(uint64(f)>>(uint(l)%64))&h|int64(uint64(f)>>(uint(g)%64))))
S=1
T=R<<(uint(S)%64)
k= *_i64(a,uint32(c)+8)
U=k<<(uint(g)%64)
V=63
u=T|int64(uint64(U)>>(uint(V)%64))
W=7
X=23
Y=39
*_i64(a,uint32(c))=u<<(uint(g)%64)|u&h<<(uint(l)%64)|(u&i<<(uint(n)%64)|u&j<<(uint(o)%64))|(int64(uint64(R)>>(uint(W)%64))&j|int64(uint64(P)>>(uint(X)%64))&i|(int64(uint64(Q)>>(uint(Y)%64))&h|int64(uint64(T)>>(uint(g)%64))))
Z=k&i<<(uint(n)%64)|k&j<<(uint(o)%64)
aa=Z|(U|k&h<<(uint(l)%64))
ab=aa|(int64(uint64(k)>>(uint(o)%64))&j|int64(uint64(k)>>(uint(n)%64))&i|(int64(uint64(k)>>(uint(l)%64))&h|int64(uint64(k)>>(uint(g)%64))))
ac=ab<<(uint(S)%64)
v=ac^O>>(uint(V)%64)&135
*_i64(a,uint32(c)+8)=v<<(uint(g)%64)|v&h<<(uint(l)%64)|(v&i<<(uint(n)%64)|v&j<<(uint(o)%64))|(int64(uint64(ab)>>(uint(W)%64))&j|int64(uint64(Z)>>(uint(X)%64))&i|(int64(uint64(aa)>>(uint(Y)%64))&h|int64(uint64(ac)>>(uint(g)%64))))
*_i32(a,uint32(e)+12)=16
ag= *_i32(a,uint32(c)+40)
p=Fn18460(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if p==0{goto c
}
ai=Fn18463(m,p,l2,l3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto c
}
A=16
ak=Fn18464(m,p,e+A,e+12,A)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto c
}
am= *_i32(a,uint32(e)+12)
if am==16{goto k
}
c:Fn18459(m,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
B=0
l:m.G0=e+32
return base.B2i32(B==1)
k:Fn18459(m,p)
a=m.M
ao=m.ExcPending
if ao==0{by= *_i64(a,uint32(c))
bz= *_i64(a,uint32(e)+16)
*_i64(a,uint32(c))=by^bz
bA= *_i64(a,uint32(c)+8)
bB= *_i64(a,uint32(e)+24)
*_i64(a,uint32(c)+8)=bA^bB
B=1
goto l
}
a:return 0
g:aq=m.G0
d=aq-32
m.G0=d
C= -1
D= *_i32(a,uint32(c)+48)
if D==0{y=w
z=C
goto d
}
*_i32(a,uint32(c)+48)=D-1
ar=Fn20253(m,c,d+8,l2,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{y=w
z=C
goto d
}
bC= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+24)=bC
bD= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+16)=bD
at=int32(*_u8(a,uint32(d)+16))
E=127
au=at&E
*_u8(a,uint32(d)+16)=uint8(au)
av=int32(*_u8(a,uint32(d)+20))
aw=av&E
*_u8(a,uint32(d)+20)=uint8(aw)
F= *_i32(a,uint32(c)+32)
*_i32(a,uint32(d)+28)=l3
G=1
H=0
ax=Fn18031(m,F,H,H,d+8,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto m
}
x=G
n:y=x^1
z=0-x
d: *_i32(a,uint32(c)+44)=z
m.G0=d+32
return base.B2i32(0<y)
m:az=Fn18036(m,F,l1,d+28,l2,l3)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
x=base.B2i32(az==0)
goto n
h:N= -1
goto j
i:r=1
s=0
goto b
}
func Fn22623(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,z,A,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var P,i,d,c,Q,e,R,f,S,g,h,T,U,V,j,W int32
var X,Y,Z,k,aa,ab,ac,ad,l,ae,af,ag,ah,n,ai,aj int32
var ak,al,o,am,an,ao,ap,p,aq,ar,as,at,q,au,av,aw int32
var ax,r,ay,az,aA,aB,s,aC,aD,aE,aF,t,aG,aH,aI,aJ int32
var u,aK,aL,aM,aN,v,aO,aP,aQ,aR,w,aS,aT,aU,aV,x int32
var aW,aX,aY,aZ,y,a0,a1,a2,a3,a4,a5 int32
b=l1+72
z= *_i32(a,uint32(l1)+60)
A= *_i32(a,uint32(l1)+56)
B= *_i32(a,uint32(l1)+52)
C= *_i32(a,uint32(l1)+48)
D= *_i32(a,uint32(l1)+44)
E= *_i32(a,uint32(l1)+40)
F= *_i32(a,uint32(l1)+36)
G= *_i32(a,uint32(l1)+32)
H= *_i32(a,uint32(l1)+28)
I= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(l1)+20)
K= *_i32(a,uint32(l1)+16)
L= *_i32(a,uint32(l1)+12)
N= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(l1))
P= *_i32(a,uint32(l0))
i=O^P
d=14
c=1020
Q= *_i32(a,uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024)
e=22
R= *_i32(a,uint32(b+int32(uint32(i)>>(uint(e)%32))&c))
f=6
S= *_i32(a,uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048)
g=255
h=2
T= *_i32(a,uint32(b+i&g<<(uint(h)%32))+3072)
U= *_i32(a,uint32(l1)+4)
V= *_i32(a,uint32(l0)+4)
j=Q+R^S+T^(U^V)
W= *_i32(a,uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024)
X= *_i32(a,uint32(b+int32(uint32(j)>>(uint(e)%32))&c))
Y= *_i32(a,uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048)
Z= *_i32(a,uint32(b+j&g<<(uint(h)%32))+3072)
k=N^(W+X^Y+Z)^i
aa= *_i32(a,uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024)
ab= *_i32(a,uint32(b+int32(uint32(k)>>(uint(e)%32))&c))
ac= *_i32(a,uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048)
ad= *_i32(a,uint32(b+k&g<<(uint(h)%32))+3072)
l=L^(aa+ab^ac+ad)^j
ae= *_i32(a,uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024)
af= *_i32(a,uint32(b+int32(uint32(l)>>(uint(e)%32))&c))
ag= *_i32(a,uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048)
ah= *_i32(a,uint32(b+l&g<<(uint(h)%32))+3072)
n=K^(ae+af^ag+ah)^k
ai= *_i32(a,uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024)
aj= *_i32(a,uint32(b+int32(uint32(n)>>(uint(e)%32))&c))
ak= *_i32(a,uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048)
al= *_i32(a,uint32(b+n&g<<(uint(h)%32))+3072)
o=J^(ai+aj^ak+al)^l
am= *_i32(a,uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024)
an= *_i32(a,uint32(b+int32(uint32(o)>>(uint(e)%32))&c))
ao= *_i32(a,uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048)
ap= *_i32(a,uint32(b+o&g<<(uint(h)%32))+3072)
p=I^(am+an^ao+ap)^n
aq= *_i32(a,uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024)
ar= *_i32(a,uint32(b+int32(uint32(p)>>(uint(e)%32))&c))
as= *_i32(a,uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048)
at= *_i32(a,uint32(b+p&g<<(uint(h)%32))+3072)
q=H^(aq+ar^as+at)^o
au= *_i32(a,uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024)
av= *_i32(a,uint32(b+int32(uint32(q)>>(uint(e)%32))&c))
aw= *_i32(a,uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048)
ax= *_i32(a,uint32(b+q&g<<(uint(h)%32))+3072)
r=G^(au+av^aw+ax)^p
ay= *_i32(a,uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024)
az= *_i32(a,uint32(b+int32(uint32(r)>>(uint(e)%32))&c))
aA= *_i32(a,uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048)
aB= *_i32(a,uint32(b+r&g<<(uint(h)%32))+3072)
s=F^(ay+az^aA+aB)^q
aC= *_i32(a,uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024)
aD= *_i32(a,uint32(b+int32(uint32(s)>>(uint(e)%32))&c))
aE= *_i32(a,uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048)
aF= *_i32(a,uint32(b+s&g<<(uint(h)%32))+3072)
t=E^(aC+aD^aE+aF)^r
aG= *_i32(a,uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024)
aH= *_i32(a,uint32(b+int32(uint32(t)>>(uint(e)%32))&c))
aI= *_i32(a,uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048)
aJ= *_i32(a,uint32(b+t&g<<(uint(h)%32))+3072)
u=D^(aG+aH^aI+aJ)^s
aK= *_i32(a,uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024)
aL= *_i32(a,uint32(b+int32(uint32(u)>>(uint(e)%32))&c))
aM= *_i32(a,uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048)
aN= *_i32(a,uint32(b+u&g<<(uint(h)%32))+3072)
v=C^(aK+aL^aM+aN)^t
aO= *_i32(a,uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024)
aP= *_i32(a,uint32(b+int32(uint32(v)>>(uint(e)%32))&c))
aQ= *_i32(a,uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048)
aR= *_i32(a,uint32(b+v&g<<(uint(h)%32))+3072)
w=B^(aO+aP^aQ+aR)^u
aS= *_i32(a,uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024)
aT= *_i32(a,uint32(b+int32(uint32(w)>>(uint(e)%32))&c))
aU= *_i32(a,uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048)
aV= *_i32(a,uint32(b+w&g<<(uint(h)%32))+3072)
x=A^(aS+aT^aU+aV)^v
aW= *_i32(a,uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024)
aX= *_i32(a,uint32(b+int32(uint32(x)>>(uint(e)%32))&c))
aY= *_i32(a,uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048)
aZ= *_i32(a,uint32(b+x&g<<(uint(h)%32))+3072)
y=z^(aW+aX^aY+aZ)^w
a0= *_i32(a,uint32(b+y&g<<(uint(h)%32))+3072)
a1= *_i32(a,uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048)
a2= *_i32(a,uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024)
a3= *_i32(a,uint32(b+int32(uint32(y)>>(uint(e)%32))&c))
a4= *_i32(a,uint32(l1)+64)
a5= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l0))=a5^y
*_i32(a,uint32(l0)+4)=a4^(a0+(a1^(a3+a2)))^x
return
}
func Fn22624(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,z,A,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var P,i,d,c,Q,e,R,f,S,g,h,T,U,V,j,W int32
var X,Y,Z,k,aa,ab,ac,ad,l,ae,af,ag,ah,n,ai,aj int32
var ak,al,o,am,an,ao,ap,p,aq,ar,as,at,q,au,av,aw int32
var ax,r,ay,az,aA,aB,s,aC,aD,aE,aF,t,aG,aH,aI,aJ int32
var u,aK,aL,aM,aN,v,aO,aP,aQ,aR,w,aS,aT,aU,aV,x int32
var aW,aX,aY,aZ,y,a0,a1,a2,a3,a4,a5 int32
b=l1+72
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+12)
B= *_i32(a,uint32(l1)+16)
C= *_i32(a,uint32(l1)+20)
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+28)
F= *_i32(a,uint32(l1)+32)
G= *_i32(a,uint32(l1)+36)
H= *_i32(a,uint32(l1)+40)
I= *_i32(a,uint32(l1)+44)
J= *_i32(a,uint32(l1)+48)
K= *_i32(a,uint32(l1)+52)
L= *_i32(a,uint32(l1)+56)
N= *_i32(a,uint32(l1)+60)
O= *_i32(a,uint32(l1)+68)
P= *_i32(a,uint32(l0))
i=O^P
d=14
c=1020
Q= *_i32(a,uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024)
e=22
R= *_i32(a,uint32(b+int32(uint32(i)>>(uint(e)%32))&c))
f=6
S= *_i32(a,uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048)
g=255
h=2
T= *_i32(a,uint32(b+i&g<<(uint(h)%32))+3072)
U= *_i32(a,uint32(l1)+64)
V= *_i32(a,uint32(l0)+4)
j=Q+R^S+T^(U^V)
W= *_i32(a,uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024)
X= *_i32(a,uint32(b+int32(uint32(j)>>(uint(e)%32))&c))
Y= *_i32(a,uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048)
Z= *_i32(a,uint32(b+j&g<<(uint(h)%32))+3072)
k=N^(W+X^Y+Z)^i
aa= *_i32(a,uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024)
ab= *_i32(a,uint32(b+int32(uint32(k)>>(uint(e)%32))&c))
ac= *_i32(a,uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048)
ad= *_i32(a,uint32(b+k&g<<(uint(h)%32))+3072)
l=L^(aa+ab^ac+ad)^j
ae= *_i32(a,uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024)
af= *_i32(a,uint32(b+int32(uint32(l)>>(uint(e)%32))&c))
ag= *_i32(a,uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048)
ah= *_i32(a,uint32(b+l&g<<(uint(h)%32))+3072)
n=K^(ae+af^ag+ah)^k
ai= *_i32(a,uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024)
aj= *_i32(a,uint32(b+int32(uint32(n)>>(uint(e)%32))&c))
ak= *_i32(a,uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048)
al= *_i32(a,uint32(b+n&g<<(uint(h)%32))+3072)
o=J^(ai+aj^ak+al)^l
am= *_i32(a,uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024)
an= *_i32(a,uint32(b+int32(uint32(o)>>(uint(e)%32))&c))
ao= *_i32(a,uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048)
ap= *_i32(a,uint32(b+o&g<<(uint(h)%32))+3072)
p=I^(am+an^ao+ap)^n
aq= *_i32(a,uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024)
ar= *_i32(a,uint32(b+int32(uint32(p)>>(uint(e)%32))&c))
as= *_i32(a,uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048)
at= *_i32(a,uint32(b+p&g<<(uint(h)%32))+3072)
q=H^(aq+ar^as+at)^o
au= *_i32(a,uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024)
av= *_i32(a,uint32(b+int32(uint32(q)>>(uint(e)%32))&c))
aw= *_i32(a,uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048)
ax= *_i32(a,uint32(b+q&g<<(uint(h)%32))+3072)
r=G^(au+av^aw+ax)^p
ay= *_i32(a,uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024)
az= *_i32(a,uint32(b+int32(uint32(r)>>(uint(e)%32))&c))
aA= *_i32(a,uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048)
aB= *_i32(a,uint32(b+r&g<<(uint(h)%32))+3072)
s=F^(ay+az^aA+aB)^q
aC= *_i32(a,uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024)
aD= *_i32(a,uint32(b+int32(uint32(s)>>(uint(e)%32))&c))
aE= *_i32(a,uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048)
aF= *_i32(a,uint32(b+s&g<<(uint(h)%32))+3072)
t=E^(aC+aD^aE+aF)^r
aG= *_i32(a,uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024)
aH= *_i32(a,uint32(b+int32(uint32(t)>>(uint(e)%32))&c))
aI= *_i32(a,uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048)
aJ= *_i32(a,uint32(b+t&g<<(uint(h)%32))+3072)
u=D^(aG+aH^aI+aJ)^s
aK= *_i32(a,uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024)
aL= *_i32(a,uint32(b+int32(uint32(u)>>(uint(e)%32))&c))
aM= *_i32(a,uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048)
aN= *_i32(a,uint32(b+u&g<<(uint(h)%32))+3072)
v=C^(aK+aL^aM+aN)^t
aO= *_i32(a,uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024)
aP= *_i32(a,uint32(b+int32(uint32(v)>>(uint(e)%32))&c))
aQ= *_i32(a,uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048)
aR= *_i32(a,uint32(b+v&g<<(uint(h)%32))+3072)
w=B^(aO+aP^aQ+aR)^u
aS= *_i32(a,uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024)
aT= *_i32(a,uint32(b+int32(uint32(w)>>(uint(e)%32))&c))
aU= *_i32(a,uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048)
aV= *_i32(a,uint32(b+w&g<<(uint(h)%32))+3072)
x=A^(aS+aT^aU+aV)^v
aW= *_i32(a,uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024)
aX= *_i32(a,uint32(b+int32(uint32(x)>>(uint(e)%32))&c))
aY= *_i32(a,uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048)
aZ= *_i32(a,uint32(b+x&g<<(uint(h)%32))+3072)
y=z^(aW+aX^aY+aZ)^w
a0= *_i32(a,uint32(b+y&g<<(uint(h)%32))+3072)
a1= *_i32(a,uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048)
a2= *_i32(a,uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024)
a3= *_i32(a,uint32(b+int32(uint32(y)>>(uint(e)%32))&c))
a4= *_i32(a,uint32(l1)+4)
a5= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=a5^y
*_i32(a,uint32(l0)+4)=a4^(a0+(a1^(a3+a2)))^x
return
}
func Fn22689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var qA,av,b,aw,ez,v,w,ax,x,y,z,ay,eA,eB,az,A int32
var eC,o,aA,B,eD,eE,eF,eG,aB,eH,eI,aC,qB,eJ,qC,eK int32
var eL,aD,eM,eN,aE,eO,eP,eQ,aF,eR,eS,aG,eT,eU,aH,eV int32
var eW,C,eX,eY,eZ,aI,e0,e1,aJ,qD,e2,qE,e3,e4,aK,e5 int32
var e6,aL,e7,e8,e9,aM,fa,fb,aN,fc,fd,aO,fe,ff,D,fg int32
var fh,fi,aP,fj,fk,aQ,qF,fl,qG,fm,fn,aR,fo,fp,aS,fq int32
var fr,fs,aT,ft,fu,aU,fv,fw,aV,fx,fy,E,fz,fA,fB,aW int32
var fC,fD,aX,qH,fE,qI,fF,fG,aY,fH,fI,aZ,fJ,fK,fL,a0 int32
var fM,fN,a1,fO,fP,a2,fQ,fR,F,fS,fT,fU,a3,fV,fW,a4 int32
var qJ,fX,qK,fY,fZ,a5,f0,f1,a6,f2,f3,f4,a7,f5,f6,a8 int32
var f7,f8,a9,f9,ga,G,gb,gc,gd,ba,ge,gf,bb,qL,gg,qM int32
var gh,gi,bc,gj,gk,bd,gl,gm,gn,be,gp,gq,bf,gr,gs,bg int32
var gt,gu,H,gv,gw,gx,bh,gy,gz,bi,qN,gA,qO,gB,gC,bj int32
var gD,gE,bk,gF,gG,gH,bl,gI,gJ,bm,gK,gL,bn,gM,gN,I int32
var gO,gP,gQ,bo,gR,gS,bp,qP,gT,qQ,gU,gV,bq,gW,gX,br int32
var gY,gZ,g0,bs,g1,g2,bt,g3,g4,bu,g5,g6,J,g7,g8,g9 int32
var bv,ha,hb,hc,qR,qS,hd,he,bw,hf,hg,hh,hi,hj,p,hk int32
var hl,e,q,hm,hn,ho,hp,bx,K,c,f,hq,hr,hs,g,r int32
var ht,qT,hu,hv,hw,qU,hx,hy,hz,qV,hA,hB,hC,qW,hD,hE int32
var hF,hG,qX,hH,hI,hJ,hK,qY,hL,hM,hN,qZ,hO,hP,L,hQ int32
var hR,hS,hT,hU,by,hV,hW,bz,q0,hX,q1,hY,hZ,bA,h0,h1 int32
var bB,h2,h3,h4,bC,h5,h6,bD,h7,h8,bE,h9,ia,N,ib,ic int32
var id,bF,ie,ig,bG,q2,ih,q3,ii,ij,bH,ik,il,bI,im,in int32
var io,bJ,ip,iq,bK,ir,is,bL,it,iu,O,iv,iw,ix,bM,iy int32
var iz,bN,q4,iA,q5,iB,iC,bO,iD,iE,bP,iF,iG,iH,bQ,iI int32
var iJ,bR,iK,iL,bS,iM,iN,P,iO,iP,iQ,bT,iR,iS,bU,q6 int32
var iT,q7,iU,iV,bV,iW,iX,bW,iY,iZ,i0,bX,i1,i2,bY,i3 int32
var i4,bZ,i5,i6,Q,i7,i8,i9,b0,ja,jb,b1,q8,jc,q9,jd int32
var je,b2,jf,jg,b3,jh,ji,jj,b4,jk,jl,b5,jm,jn,b6,jo int32
var jp,R,jq,jr,js,b7,jt,ju,b8,ra,jv,rb,jw,jx,b9,jy int32
var jz,ca,jA,jB,jC,cb,jD,jE,cc,jF,jG,cd,jH,jI,S,jJ int32
var jK,jL,ce,jM,jN,cf,rc,jO,rd,jP,jQ,cg,jR,jS,ch,jT int32
var jU,jV,ci,jW,jX,cj,jY,jZ,ck,j0,j1,T,j2,j3,j4,cl int32
var j5,j6,cm,re,j7,rf,j8,j9,cn,ka,kb,co,kc,kd,ke,cp int32
var kf,kg,cq,kh,ki,cr,kj,kk,U,kl,km,kn,cs,ko,kp,kq int32
var rg,rh,kr,ks,ct,kt,ku,kv,kw,kx,h,V,ky,k,i,kz int32
var kA,kB,kC,kD,kE,kF,kG,kH,W,d,cu,kI,kJ,cv,X,kK int32
var s,cw,cx,cy,Y,kL,kM,kN,kO,cz,kP,kQ,cA,ri,kR,rj int32
var kS,kT,cB,kU,kV,cC,kW,kX,kY,cD,kZ,k0,cE,k1,k2,cF int32
var k3,k4,Z,k5,k6,k7,cG,k8,k9,cH,rk,la,rl,lb,lc,cI int32
var ld,le,cJ,lf,lg,lh,cK,li,lj,cL,lk,ll,cM,lm,ln,aa int32
var lo,lp,lq,cN,lr,ls,cO,rm,lt,rn,lu,lv,cP,lw,lx,cQ int32
var ly,lz,lA,cR,lB,lC,cS,lD,lE,cT,lF,lG,ab,lH,lI,lJ int32
var cU,lK,lL,cV,ro,lM,rp,lN,lO,cW,lP,lQ,cX,lR,lS,lT int32
var cY,lU,lV,cZ,lW,lX,c0,lY,lZ,ac,l6,l7,l8,c1,l9,ma int32
var c2,rq,mb,rr,mc,md,c3,me,mf,c4,mg,mh,mi,c5,mj,mk int32
var c6,ml,mm,c7,mn,mo,ad,mp,mq,mr,c8,ms,mt,c9,rs,mu int32
var rt,mv,mw,da,mx,my,db,mz,mA,mB,dc,mC,mD,dd,mE,mF int32
var de,mG,mH,ae,mI,mJ,mK,df,mL,mM,dg,ru,mN,rv,mO,mP int32
var dh,mQ,mR,di,mS,mT,mU,dj,mV,mW,dk,mX,mY,dl,mZ,m0 int32
var af,m1,m2,m3,dm,m4,m5,dn,rw,m6,rx,m7,m8,do,m9,na int32
var dp,nb,nc,nd,dq,ne,nf,dr,ng,nh,ds,ni,nj,ag,nk,nl int32
var nm,dt,nn,no,np,ry,rz,nq,nr,du,ns,nt,nu,nv,nw,rA int32
var ah,rB,ai,t,rC,nx,rD,ny,rE,rF,rG,rH,nz,nA,nB,dv int32
var nC,aj,dw,dx,dy,ak,nD,u,dz,dA,dB,al,nE,nF,nG,nH int32
var dC,nI,nJ,dD,rI,nK,rJ,nL,nM,dE,nN,nO,dF,nP,nQ,nR int32
var dG,nS,nT,dH,nU,nV,dI,nW,nX,am,nY,nZ,n0,dJ,n1,n2 int32
var dK,rK,n3,rL,n4,n5,dL,n6,n7,dM,n8,n9,oa,dN,ob,oc int32
var dO,od,oe,dP,of,og,an,oh,oi,oj,dQ,ok,ol,dR,rM,om int32
var rN,on,oo,dS,op,oq,dT,or,os,ot,dU,ou,ov,dV,ow,ox int32
var dW,oy,oz,ao,oA,oB,oC,dX,oD,oE,dY,rO,oF,rP,oG,oH int32
var dZ,oI,oJ,d0,oK,oL,oM,d1,oN,oO,d2,oP,oQ,d3,oR,oS int32
var ap,oT,oU,oV,d4,oW,oX,d5,rQ,oY,rR,oZ,o0,d6,o1,o2 int32
var d7,o3,o4,o5,d8,o6,o7,d9,o8,o9,ea,pa,pb,aq,pc,pd int32
var pe,eb,pf,pg,ec,rS,ph,rT,pi,pj,ed,pk,pl,ee,pm,pn int32
var po,ef,pp,pq,eg,pr,ps,eh,pt,pu,ar,pv,pw,px,ei,py int32
var pz,ej,rU,pA,rV,pB,pC,ek,pD,pE,el,pF,pG,pH,em,pI int32
var pJ,en,pK,pL,eo,pM,pN,as,pO,pP,pQ,ep,pR,pS,eq,rW int32
var pT,rX,pU,pV,er,pW,pX,es,pY,pZ,p0,et,p1,p2,eu,p3 int32
var p4,ev,p5,p6,at,p7,p8,p9,ew,qa,qb,qc,rY,rZ,qd,qe int32
var ex,qf,qg,qh,qi,qj,j,r0,ey,r1,au,qk,r2,ql,qm,r3 int32
var qn,qo,r4,qp,qq,qr,qs,r5,qt,qu,r6,qv,r7,l,n,qw int32
var r8,qx,r9,qy,sa,sb,sc,sd,qz int32
qA=m.G0
av=16
b=qA-av
m.G0=b
aw= *_i32(a,uint32(l4)+4)
ez= -16711936
v=8
w=int32(uint32((aw^base.I32_rotr(aw,av))&ez)>>(uint(v)%32))^base.I32_rotr(aw,v)
ax= *_i32(a,uint32(l4))
x=int32(uint32((ax^base.I32_rotr(ax,av))&ez)>>(uint(v)%32))^base.I32_rotr(ax,v)
if l5!=0{goto n
}
if 8<=l2{goto o
}
dv=l0
nC=l1
aj=l2
dw=w
dx=x
p:if aj==0{goto q
}
dy= *_i32(a,uint32(dv))
ak=16
nD= -16711936
u=8
dz=int32(uint32((dy^base.I32_rotr(dy,ak))&nD)>>(uint(u)%32))^base.I32_rotr(dy,u)
*_i32(a,uint32(b)+8)=dz
dA= *_i32(a,uint32(dv)+4)
dB=int32(uint32((dA^base.I32_rotr(dA,ak))&nD)>>(uint(u)%32))^base.I32_rotr(dA,u)
*_i32(a,uint32(b)+12)=dB
al=b+u
nE= *_i32(a,uint32(al)+4)
nF= *_i32(a,uint32(l3))
nG= *_i32(a,uint32(al))
nH=int32(uint32(nG)>>(uint(ak)%32))
dC=nF*nH
if dC!=0{goto r
}
dD=1-(nH+nF)
s:rI= *_i32(a,uint32(l3)+8)
nK=rI+int32(uint32(nE)>>(uint(ak)%32))
rJ= *_i32(a,uint32(l3)+4)
nL= *_i32(a,uint32(l3)+12)
nM=nE&65535
dE=nL*nM
if dE!=0{goto t
}
dF=1-(nL+nM)
u:nP=rJ+nG
nQ= *_i32(a,uint32(l3)+16)
nR=(dD^nK)&65535
dG=nQ*nR
if dG!=0{goto v
}
dH=1-(nQ+nR)
w:nU=(dF^nP+dH)&65535
nV= *_i32(a,uint32(l3)+20)
dI=nU*nV
if dI!=0{goto x
}
am=1-(nU+nV)
y:nY=am+dH
nZ=(am^dD)&65535
n0= *_i32(a,uint32(l3)+24)
dJ=nZ*n0
if dJ!=0{goto z
}
dK=1-(nZ+n0)
A:rK= *_i32(a,uint32(l3)+32)
n3=rK+(nY^nP)
rL= *_i32(a,uint32(l3)+28)
n4= *_i32(a,uint32(l3)+36)
n5=(nY^dF)&65535
dL=n4*n5
if dL!=0{goto B
}
dM=1-(n4+n5)
C:n8=am^nK+rL
n9= *_i32(a,uint32(l3)+40)
oa=(dK^n3)&65535
dN=n9*oa
if dN!=0{goto D
}
dO=1-(n9+oa)
E:od=(dM^n8+dO)&65535
oe= *_i32(a,uint32(l3)+44)
dP=od*oe
if dP!=0{goto F
}
an=1-(od+oe)
G:oh=an+dO
oi=(an^dK)&65535
oj= *_i32(a,uint32(l3)+48)
dQ=oi*oj
if dQ!=0{goto H
}
dR=1-(oi+oj)
I:rM= *_i32(a,uint32(l3)+56)
om=rM+(oh^n8)
rN= *_i32(a,uint32(l3)+52)
on= *_i32(a,uint32(l3)+60)
oo=(oh^dM)&65535
dS=on*oo
if dS!=0{goto J
}
dT=1-(on+oo)
K:or=an^n3+rN
os= *_i32(a,uint32(l3)+64)
ot=(dR^om)&65535
dU=os*ot
if dU!=0{goto L
}
dV=1-(os+ot)
M:ow=(dT^or+dV)&65535
ox= *_i32(a,uint32(l3)+68)
dW=ow*ox
if dW!=0{goto N
}
ao=1-(ow+ox)
O:oA=ao+dV
oB=(ao^dR)&65535
oC= *_i32(a,uint32(l3)+72)
dX=oB*oC
if dX!=0{goto P
}
dY=1-(oB+oC)
Q:rO= *_i32(a,uint32(l3)+80)
oF=rO+(oA^or)
rP= *_i32(a,uint32(l3)+76)
oG= *_i32(a,uint32(l3)+84)
oH=(oA^dT)&65535
dZ=oG*oH
if dZ!=0{goto R
}
d0=1-(oG+oH)
S:oK=ao^om+rP
oL= *_i32(a,uint32(l3)+88)
oM=(dY^oF)&65535
d1=oL*oM
if d1!=0{goto T
}
d2=1-(oL+oM)
U:oP=(d0^oK+d2)&65535
oQ= *_i32(a,uint32(l3)+92)
d3=oP*oQ
if d3!=0{goto V
}
ap=1-(oP+oQ)
W:oT=ap+d2
oU=(ap^dY)&65535
oV= *_i32(a,uint32(l3)+96)
d4=oU*oV
if d4!=0{goto X
}
d5=1-(oU+oV)
Y:rQ= *_i32(a,uint32(l3)+104)
oY=rQ+(oT^oK)
rR= *_i32(a,uint32(l3)+100)
oZ= *_i32(a,uint32(l3)+108)
o0=(oT^d0)&65535
d6=oZ*o0
if d6!=0{goto Z
}
d7=1-(oZ+o0)
aa:o3=ap^oF+rR
o4= *_i32(a,uint32(l3)+112)
o5=(d5^oY)&65535
d8=o4*o5
if d8!=0{goto ab
}
d9=1-(o4+o5)
ac:o8=(d7^o3+d9)&65535
o9= *_i32(a,uint32(l3)+116)
ea=o8*o9
if ea!=0{goto ad
}
aq=1-(o8+o9)
ae:pc=aq+d9
pd=(aq^d5)&65535
pe= *_i32(a,uint32(l3)+120)
eb=pd*pe
if eb!=0{goto af
}
ec=1-(pd+pe)
ag:rS= *_i32(a,uint32(l3)+128)
ph=rS+(pc^o3)
rT= *_i32(a,uint32(l3)+124)
pi= *_i32(a,uint32(l3)+132)
pj=(pc^d7)&65535
ed=pi*pj
if ed!=0{goto ah
}
ee=1-(pi+pj)
ai:pm=aq^oY+rT
pn= *_i32(a,uint32(l3)+136)
po=(ec^ph)&65535
ef=pn*po
if ef!=0{goto aj
}
eg=1-(pn+po)
ak:pr=(ee^pm+eg)&65535
ps= *_i32(a,uint32(l3)+140)
eh=pr*ps
if eh!=0{goto al
}
ar=1-(pr+ps)
am:pv=ar+eg
pw=(ar^ec)&65535
px= *_i32(a,uint32(l3)+144)
ei=pw*px
if ei!=0{goto an
}
ej=1-(pw+px)
ao:rU= *_i32(a,uint32(l3)+152)
pA=rU+(pv^pm)
rV= *_i32(a,uint32(l3)+148)
pB= *_i32(a,uint32(l3)+156)
pC=(pv^ee)&65535
ek=pB*pC
if ek!=0{goto ap
}
el=1-(pB+pC)
aq:pF=ar^ph+rV
pG= *_i32(a,uint32(l3)+160)
pH=(ej^pA)&65535
em=pG*pH
if em!=0{goto ar
}
en=1-(pG+pH)
as:pK=(el^pF+en)&65535
pL= *_i32(a,uint32(l3)+164)
eo=pK*pL
if eo!=0{goto at
}
as=1-(pK+pL)
au:pO=as+en
pP=(as^ej)&65535
pQ= *_i32(a,uint32(l3)+168)
ep=pP*pQ
if ep!=0{goto av
}
eq=1-(pP+pQ)
aw:rW= *_i32(a,uint32(l3)+176)
pT=rW+(pO^pF)
rX= *_i32(a,uint32(l3)+172)
pU= *_i32(a,uint32(l3)+180)
pV=(pO^el)&65535
er=pU*pV
if er!=0{goto ax
}
es=1-(pU+pV)
ay:pY=as^pA+rX
pZ= *_i32(a,uint32(l3)+184)
p0=(eq^pT)&65535
et=pZ*p0
if et!=0{goto az
}
eu=1-(pZ+p0)
aA:p3=(es^pY+eu)&65535
p4= *_i32(a,uint32(l3)+188)
ev=p3*p4
if ev!=0{goto aB
}
at=1-(p3+p4)
aC:p7=at+eu
p8=(at^eq)&65535
p9= *_i32(a,uint32(l3)+192)
ew=p8*p9
if ew!=0{goto aD
}
qc=1-(p8+p9)
aE:rY= *_i32(a,uint32(l3)+200)
rZ= *_i32(a,uint32(l3)+196)
qd= *_i32(a,uint32(l3)+204)
qe=(p7^es)&65535
ex=qd*qe
if ex!=0{goto aF
}
qh=1-(qe+qd)
aG:qi=65535
qj=16
*_i32(a,uint32(al)+4)=qh&qi|(rY+(at^pT))<<(uint(qj)%32)
*_i32(a,uint32(al))=(rZ+(p7^pY))&qi|qc<<(uint(qj)%32)
j=nC+aj
r0= *_i32(a,uint32(b)+12)
ey=r0^dw
r1= *_i32(a,uint32(b)+8)
au=r1^dx
switch aj-1{case 0:qv=j
goto a
case 1:qt=j
goto b
case 2:qr=j
goto c
case 3:qp=j
goto d
case 4:qn=j
goto e
case 5:ql=j
goto f
case 6:goto aH
default:l=dz
n=dB
}
g: *_u8(a,uint32(l4)+3)=uint8(l)
qw=8
r8=int32(uint32(n)>>(uint(qw)%32))
*_u8(a,uint32(l4)+6)=uint8(r8)
qx=16
r9=int32(uint32(n)>>(uint(qx)%32))
*_u8(a,uint32(l4)+5)=uint8(r9)
qy=24
sa=int32(uint32(n)>>(uint(qy)%32))
*_u8(a,uint32(l4)+4)=uint8(sa)
sb=int32(uint32(l)>>(uint(qw)%32))
*_u8(a,uint32(l4)+2)=uint8(sb)
sc=int32(uint32(l)>>(uint(qx)%32))
*_u8(a,uint32(l4)+1)=uint8(sc)
sd=int32(uint32(l)>>(uint(qy)%32))
*_u8(a,uint32(l4))=uint8(sd)
qz=n
aI: *_u8(a,uint32(l4)+7)=uint8(qz)
m.G0=b+16
return
n:if 8<=l2{goto aJ
}
hp=l0
bx=l1
K=l2
c=w
f=x
aK:if K==0{goto aL
}
g=hp+K
r=0
switch K-1{case 0:hL=g
hM=r
hN=c
goto h
case 1:hH=g
hI=r
hJ=c
goto i
case 2:hD=g
hE=r
hF=c
goto j
case 3:hA=g
hB=c
goto k
case 4:hx=g
hy=r
goto l
case 5:hu=g
hv=r
goto m
case 6:goto aM
default:hO=c
hP=f
}
aN: *_i32(a,uint32(b)+12)=hO
*_i32(a,uint32(b)+8)=hP
L=b+8
hQ= *_i32(a,uint32(L)+4)
hR=16
hS= *_i32(a,uint32(l3))
hT= *_i32(a,uint32(L))
hU=int32(uint32(hT)>>(uint(hR)%32))
by=hS*hU
if by!=0{goto aO
}
bz=1-(hU+hS)
aP:q0= *_i32(a,uint32(l3)+8)
hX=q0+int32(uint32(hQ)>>(uint(hR)%32))
q1= *_i32(a,uint32(l3)+4)
hY= *_i32(a,uint32(l3)+12)
hZ=hQ&65535
bA=hY*hZ
if bA!=0{goto aQ
}
bB=1-(hY+hZ)
aR:h2=q1+hT
h3= *_i32(a,uint32(l3)+16)
h4=(bz^hX)&65535
bC=h3*h4
if bC!=0{goto aS
}
bD=1-(h3+h4)
aT:h7=(bB^h2+bD)&65535
h8= *_i32(a,uint32(l3)+20)
bE=h7*h8
if bE!=0{goto aU
}
N=1-(h7+h8)
aV:ib=N+bD
ic=(N^bz)&65535
id= *_i32(a,uint32(l3)+24)
bF=ic*id
if bF!=0{goto aW
}
bG=1-(ic+id)
aX:q2= *_i32(a,uint32(l3)+32)
ih=q2+(ib^h2)
q3= *_i32(a,uint32(l3)+28)
ii= *_i32(a,uint32(l3)+36)
ij=(ib^bB)&65535
bH=ii*ij
if bH!=0{goto aY
}
bI=1-(ii+ij)
aZ:im=N^hX+q3
in= *_i32(a,uint32(l3)+40)
io=(bG^ih)&65535
bJ=in*io
if bJ!=0{goto a0
}
bK=1-(in+io)
a1:ir=(bI^im+bK)&65535
is= *_i32(a,uint32(l3)+44)
bL=ir*is
if bL!=0{goto a2
}
O=1-(ir+is)
a3:iv=O+bK
iw=(O^bG)&65535
ix= *_i32(a,uint32(l3)+48)
bM=iw*ix
if bM!=0{goto a4
}
bN=1-(iw+ix)
a5:q4= *_i32(a,uint32(l3)+56)
iA=q4+(iv^im)
q5= *_i32(a,uint32(l3)+52)
iB= *_i32(a,uint32(l3)+60)
iC=(iv^bI)&65535
bO=iB*iC
if bO!=0{goto a6
}
bP=1-(iB+iC)
a7:iF=O^ih+q5
iG= *_i32(a,uint32(l3)+64)
iH=(bN^iA)&65535
bQ=iG*iH
if bQ!=0{goto a8
}
bR=1-(iG+iH)
a9:iK=(bP^iF+bR)&65535
iL= *_i32(a,uint32(l3)+68)
bS=iK*iL
if bS!=0{goto ba
}
P=1-(iK+iL)
bb:iO=P+bR
iP=(P^bN)&65535
iQ= *_i32(a,uint32(l3)+72)
bT=iP*iQ
if bT!=0{goto bc
}
bU=1-(iP+iQ)
bd:q6= *_i32(a,uint32(l3)+80)
iT=q6+(iO^iF)
q7= *_i32(a,uint32(l3)+76)
iU= *_i32(a,uint32(l3)+84)
iV=(iO^bP)&65535
bV=iU*iV
if bV!=0{goto be
}
bW=1-(iU+iV)
bf:iY=P^iA+q7
iZ= *_i32(a,uint32(l3)+88)
i0=(bU^iT)&65535
bX=iZ*i0
if bX!=0{goto bg
}
bY=1-(iZ+i0)
bh:i3=(bW^iY+bY)&65535
i4= *_i32(a,uint32(l3)+92)
bZ=i3*i4
if bZ!=0{goto bi
}
Q=1-(i3+i4)
bj:i7=Q+bY
i8=(Q^bU)&65535
i9= *_i32(a,uint32(l3)+96)
b0=i8*i9
if b0!=0{goto bk
}
b1=1-(i8+i9)
bl:q8= *_i32(a,uint32(l3)+104)
jc=q8+(i7^iY)
q9= *_i32(a,uint32(l3)+100)
jd= *_i32(a,uint32(l3)+108)
je=(i7^bW)&65535
b2=jd*je
if b2!=0{goto bm
}
b3=1-(jd+je)
bn:jh=Q^iT+q9
ji= *_i32(a,uint32(l3)+112)
jj=(b1^jc)&65535
b4=ji*jj
if b4!=0{goto bo
}
b5=1-(ji+jj)
bp:jm=(b3^jh+b5)&65535
jn= *_i32(a,uint32(l3)+116)
b6=jm*jn
if b6!=0{goto bq
}
R=1-(jm+jn)
br:jq=R+b5
jr=(R^b1)&65535
js= *_i32(a,uint32(l3)+120)
b7=jr*js
if b7!=0{goto bs
}
b8=1-(jr+js)
bt:ra= *_i32(a,uint32(l3)+128)
jv=ra+(jq^jh)
rb= *_i32(a,uint32(l3)+124)
jw= *_i32(a,uint32(l3)+132)
jx=(jq^b3)&65535
b9=jw*jx
if b9!=0{goto bu
}
ca=1-(jw+jx)
bv:jA=R^jc+rb
jB= *_i32(a,uint32(l3)+136)
jC=(b8^jv)&65535
cb=jB*jC
if cb!=0{goto bw
}
cc=1-(jB+jC)
bx:jF=(ca^jA+cc)&65535
jG= *_i32(a,uint32(l3)+140)
cd=jF*jG
if cd!=0{goto by
}
S=1-(jF+jG)
bz:jJ=S+cc
jK=(S^b8)&65535
jL= *_i32(a,uint32(l3)+144)
ce=jK*jL
if ce!=0{goto bA
}
cf=1-(jK+jL)
bB:rc= *_i32(a,uint32(l3)+152)
jO=rc+(jJ^jA)
rd= *_i32(a,uint32(l3)+148)
jP= *_i32(a,uint32(l3)+156)
jQ=(jJ^ca)&65535
cg=jP*jQ
if cg!=0{goto bC
}
ch=1-(jP+jQ)
bD:jT=S^jv+rd
jU= *_i32(a,uint32(l3)+160)
jV=(cf^jO)&65535
ci=jU*jV
if ci!=0{goto bE
}
cj=1-(jU+jV)
bF:jY=(ch^jT+cj)&65535
jZ= *_i32(a,uint32(l3)+164)
ck=jY*jZ
if ck!=0{goto bG
}
T=1-(jY+jZ)
bH:j2=T+cj
j3=(T^cf)&65535
j4= *_i32(a,uint32(l3)+168)
cl=j3*j4
if cl!=0{goto bI
}
cm=1-(j3+j4)
bJ:re= *_i32(a,uint32(l3)+176)
j7=re+(j2^jT)
rf= *_i32(a,uint32(l3)+172)
j8= *_i32(a,uint32(l3)+180)
j9=(j2^ch)&65535
cn=j8*j9
if cn!=0{goto bK
}
co=1-(j8+j9)
bL:kc=T^jO+rf
kd= *_i32(a,uint32(l3)+184)
ke=(cm^j7)&65535
cp=kd*ke
if cp!=0{goto bM
}
cq=1-(kd+ke)
bN:kh=(co^kc+cq)&65535
ki= *_i32(a,uint32(l3)+188)
cr=kh*ki
if cr!=0{goto bO
}
U=1-(kh+ki)
bP:kl=U+cq
km=(U^cm)&65535
kn= *_i32(a,uint32(l3)+192)
cs=km*kn
if cs!=0{goto bQ
}
kq=1-(km+kn)
bR:rg= *_i32(a,uint32(l3)+200)
rh= *_i32(a,uint32(l3)+196)
kr= *_i32(a,uint32(l3)+204)
ks=(kl^co)&65535
ct=kr*ks
if ct!=0{goto bS
}
kv=1-(ks+kr)
bT:kw=65535
kx=16
*_i32(a,uint32(L)+4)=kv&kw|(rg+(U^j7))<<(uint(kx)%32)
*_i32(a,uint32(L))=(rh+(kl^kc))&kw|kq<<(uint(kx)%32)
h= *_i32(a,uint32(b)+8)
V=16
ky= -16711936
k=8
*_i32(a,uint32(bx))=int32(uint32((h^base.I32_rotr(h,V))&ky)>>(uint(k)%32))^base.I32_rotr(h,k)
i= *_i32(a,uint32(b)+12)
*_i32(a,uint32(bx)+4)=int32(uint32((i^base.I32_rotr(i,V))&ky)>>(uint(k)%32))^base.I32_rotr(i,k)
kz=24
kA=int32(uint32(i)>>(uint(k)%32))
kB=int32(uint32(i)>>(uint(kz)%32))
kC=int32(uint32(h)>>(uint(kz)%32))
kD=int32(uint32(h)>>(uint(k)%32))
kE=i
kF=h
kG=int32(uint32(h)>>(uint(V)%32))
kH=int32(uint32(i)>>(uint(V)%32))
bU: *_u8(a,uint32(l4)+6)=uint8(kA)
*_u8(a,uint32(l4)+5)=uint8(kH)
*_u8(a,uint32(l4)+4)=uint8(kB)
*_u8(a,uint32(l4)+3)=uint8(kF)
*_u8(a,uint32(l4)+2)=uint8(kD)
*_u8(a,uint32(l4)+1)=uint8(kG)
*_u8(a,uint32(l4))=uint8(kC)
qz=kE
goto aI
aJ:y=l0
z=l1
ay=l2
eA=w
eB=x
bV:az= *_i32(a,uint32(y))
A=16
eC= -16711936
o=8
*_i32(a,uint32(b)+8)=int32(uint32((az^base.I32_rotr(az,A))&eC)>>(uint(o)%32))^base.I32_rotr(az,o)^eB
aA= *_i32(a,uint32(y+4))
*_i32(a,uint32(b)+12)=int32(uint32((aA^base.I32_rotr(aA,A))&eC)>>(uint(o)%32))^base.I32_rotr(aA,o)^eA
B=b+o
eD= *_i32(a,uint32(B)+4)
eE= *_i32(a,uint32(l3))
eF= *_i32(a,uint32(B))
eG=int32(uint32(eF)>>(uint(A)%32))
aB=eE*eG
if aB!=0{goto bW
}
aC=1-(eG+eE)
bX:qB= *_i32(a,uint32(l3)+8)
eJ=qB+int32(uint32(eD)>>(uint(A)%32))
qC= *_i32(a,uint32(l3)+4)
eK= *_i32(a,uint32(l3)+12)
eL=eD&65535
aD=eK*eL
if aD!=0{goto bY
}
aE=1-(eK+eL)
bZ:eO=qC+eF
eP= *_i32(a,uint32(l3)+16)
eQ=(aC^eJ)&65535
aF=eP*eQ
if aF!=0{goto b0
}
aG=1-(eP+eQ)
b1:eT=(aE^eO+aG)&65535
eU= *_i32(a,uint32(l3)+20)
aH=eT*eU
if aH!=0{goto b2
}
C=1-(eT+eU)
b3:eX=C+aG
eY=(C^aC)&65535
eZ= *_i32(a,uint32(l3)+24)
aI=eY*eZ
if aI!=0{goto b4
}
aJ=1-(eY+eZ)
b5:qD= *_i32(a,uint32(l3)+32)
e2=qD+(eX^eO)
qE= *_i32(a,uint32(l3)+28)
e3= *_i32(a,uint32(l3)+36)
e4=(eX^aE)&65535
aK=e3*e4
if aK!=0{goto b6
}
aL=1-(e3+e4)
b7:e7=C^eJ+qE
e8= *_i32(a,uint32(l3)+40)
e9=(aJ^e2)&65535
aM=e8*e9
if aM!=0{goto b8
}
aN=1-(e8+e9)
b9:fc=(aL^e7+aN)&65535
fd= *_i32(a,uint32(l3)+44)
aO=fc*fd
if aO!=0{goto ca
}
D=1-(fc+fd)
cb:fg=D+aN
fh=(D^aJ)&65535
fi= *_i32(a,uint32(l3)+48)
aP=fh*fi
if aP!=0{goto cc
}
aQ=1-(fh+fi)
cd:qF= *_i32(a,uint32(l3)+56)
fl=qF+(fg^e7)
qG= *_i32(a,uint32(l3)+52)
fm= *_i32(a,uint32(l3)+60)
fn=(fg^aL)&65535
aR=fm*fn
if aR!=0{goto ce
}
aS=1-(fm+fn)
cf:fq=D^e2+qG
fr= *_i32(a,uint32(l3)+64)
fs=(aQ^fl)&65535
aT=fr*fs
if aT!=0{goto cg
}
aU=1-(fr+fs)
ch:fv=(aS^fq+aU)&65535
fw= *_i32(a,uint32(l3)+68)
aV=fv*fw
if aV!=0{goto ci
}
E=1-(fv+fw)
cj:fz=E+aU
fA=(E^aQ)&65535
fB= *_i32(a,uint32(l3)+72)
aW=fA*fB
if aW!=0{goto ck
}
aX=1-(fA+fB)
cl:qH= *_i32(a,uint32(l3)+80)
fE=qH+(fz^fq)
qI= *_i32(a,uint32(l3)+76)
fF= *_i32(a,uint32(l3)+84)
fG=(fz^aS)&65535
aY=fF*fG
if aY!=0{goto cm
}
aZ=1-(fF+fG)
cn:fJ=E^fl+qI
fK= *_i32(a,uint32(l3)+88)
fL=(aX^fE)&65535
a0=fK*fL
if a0!=0{goto co
}
a1=1-(fK+fL)
cp:fO=(aZ^fJ+a1)&65535
fP= *_i32(a,uint32(l3)+92)
a2=fO*fP
if a2!=0{goto cq
}
F=1-(fO+fP)
cr:fS=F+a1
fT=(F^aX)&65535
fU= *_i32(a,uint32(l3)+96)
a3=fT*fU
if a3!=0{goto cs
}
a4=1-(fT+fU)
ct:qJ= *_i32(a,uint32(l3)+104)
fX=qJ+(fS^fJ)
qK= *_i32(a,uint32(l3)+100)
fY= *_i32(a,uint32(l3)+108)
fZ=(fS^aZ)&65535
a5=fY*fZ
if a5!=0{goto cu
}
a6=1-(fY+fZ)
cv:f2=F^fE+qK
f3= *_i32(a,uint32(l3)+112)
f4=(a4^fX)&65535
a7=f3*f4
if a7!=0{goto cw
}
a8=1-(f3+f4)
cx:f7=(a6^f2+a8)&65535
f8= *_i32(a,uint32(l3)+116)
a9=f7*f8
if a9!=0{goto cy
}
G=1-(f7+f8)
cz:gb=G+a8
gc=(G^a4)&65535
gd= *_i32(a,uint32(l3)+120)
ba=gc*gd
if ba!=0{goto cA
}
bb=1-(gc+gd)
cB:qL= *_i32(a,uint32(l3)+128)
gg=qL+(gb^f2)
qM= *_i32(a,uint32(l3)+124)
gh= *_i32(a,uint32(l3)+132)
gi=(gb^a6)&65535
bc=gh*gi
if bc!=0{goto cC
}
bd=1-(gh+gi)
cD:gl=G^fX+qM
gm= *_i32(a,uint32(l3)+136)
gn=(bb^gg)&65535
be=gm*gn
if be!=0{goto cE
}
bf=1-(gm+gn)
cF:gr=(bd^gl+bf)&65535
gs= *_i32(a,uint32(l3)+140)
bg=gr*gs
if bg!=0{goto cG
}
H=1-(gr+gs)
cH:gv=H+bf
gw=(H^bb)&65535
gx= *_i32(a,uint32(l3)+144)
bh=gw*gx
if bh!=0{goto cI
}
bi=1-(gw+gx)
cJ:qN= *_i32(a,uint32(l3)+152)
gA=qN+(gv^gl)
qO= *_i32(a,uint32(l3)+148)
gB= *_i32(a,uint32(l3)+156)
gC=(gv^bd)&65535
bj=gB*gC
if bj!=0{goto cK
}
bk=1-(gB+gC)
cL:gF=H^gg+qO
gG= *_i32(a,uint32(l3)+160)
gH=(bi^gA)&65535
bl=gG*gH
if bl!=0{goto cM
}
bm=1-(gG+gH)
cN:gK=(bk^gF+bm)&65535
gL= *_i32(a,uint32(l3)+164)
bn=gK*gL
if bn!=0{goto cO
}
I=1-(gK+gL)
cP:gO=I+bm
gP=(I^bi)&65535
gQ= *_i32(a,uint32(l3)+168)
bo=gP*gQ
if bo!=0{goto cQ
}
bp=1-(gP+gQ)
cR:qP= *_i32(a,uint32(l3)+176)
gT=qP+(gO^gF)
qQ= *_i32(a,uint32(l3)+172)
gU= *_i32(a,uint32(l3)+180)
gV=(gO^bk)&65535
bq=gU*gV
if bq!=0{goto cS
}
br=1-(gU+gV)
cT:gY=I^gA+qQ
gZ= *_i32(a,uint32(l3)+184)
g0=(bp^gT)&65535
bs=gZ*g0
if bs!=0{goto cU
}
bt=1-(gZ+g0)
cV:g3=(br^gY+bt)&65535
g4= *_i32(a,uint32(l3)+188)
bu=g3*g4
if bu!=0{goto cW
}
J=1-(g3+g4)
cX:g7=J+bt
g8=(J^bp)&65535
g9= *_i32(a,uint32(l3)+192)
bv=g8*g9
if bv!=0{goto cY
}
hc=1-(g8+g9)
cZ:qR= *_i32(a,uint32(l3)+200)
qS= *_i32(a,uint32(l3)+196)
hd= *_i32(a,uint32(l3)+204)
he=(g7^br)&65535
bw=hd*he
if bw!=0{goto c0
}
hh=1-(he+hd)
c1:hi=65535
hj=16
*_i32(a,uint32(B)+4)=hh&hi|(qR+(J^gT))<<(uint(hj)%32)
*_i32(a,uint32(B))=(qS+(g7^gY))&hi|hc<<(uint(hj)%32)
p= *_i32(a,uint32(b)+8)
hk=16
hl= -16711936
e=8
*_i32(a,uint32(z))=int32(uint32((p^base.I32_rotr(p,hk))&hl)>>(uint(e)%32))^base.I32_rotr(p,e)
q= *_i32(a,uint32(b)+12)
*_i32(a,uint32(z+4))=int32(uint32((q^base.I32_rotr(q,hk))&hl)>>(uint(e)%32))^base.I32_rotr(q,e)
hm=y+e
hn=z+e
ho=ay-e
if 15<uint32(ay){y=hm
z=hn
ay=ho
eA=q
eB=p
goto bV
}
hp=hm
bx=hn
K=ho
c=q
f=p
goto aK
bW:eH=16
eI=aB&65535-int32(uint32(aB)>>(uint(eH)%32))
aC=eI-int32(uint32(eI)>>(uint(eH)%32))
goto bX
bY:eM=16
eN=aD&65535-int32(uint32(aD)>>(uint(eM)%32))
aE=eN-int32(uint32(eN)>>(uint(eM)%32))
goto bZ
b0:eR=16
eS=aF&65535-int32(uint32(aF)>>(uint(eR)%32))
aG=eS-int32(uint32(eS)>>(uint(eR)%32))
goto b1
b2:eV=16
eW=aH&65535-int32(uint32(aH)>>(uint(eV)%32))
C=eW-int32(uint32(eW)>>(uint(eV)%32))
goto b3
b4:e0=16
e1=aI&65535-int32(uint32(aI)>>(uint(e0)%32))
aJ=e1-int32(uint32(e1)>>(uint(e0)%32))
goto b5
b6:e5=16
e6=aK&65535-int32(uint32(aK)>>(uint(e5)%32))
aL=e6-int32(uint32(e6)>>(uint(e5)%32))
goto b7
b8:fa=16
fb=aM&65535-int32(uint32(aM)>>(uint(fa)%32))
aN=fb-int32(uint32(fb)>>(uint(fa)%32))
goto b9
ca:fe=16
ff=aO&65535-int32(uint32(aO)>>(uint(fe)%32))
D=ff-int32(uint32(ff)>>(uint(fe)%32))
goto cb
cc:fj=16
fk=aP&65535-int32(uint32(aP)>>(uint(fj)%32))
aQ=fk-int32(uint32(fk)>>(uint(fj)%32))
goto cd
ce:fo=16
fp=aR&65535-int32(uint32(aR)>>(uint(fo)%32))
aS=fp-int32(uint32(fp)>>(uint(fo)%32))
goto cf
cg:ft=16
fu=aT&65535-int32(uint32(aT)>>(uint(ft)%32))
aU=fu-int32(uint32(fu)>>(uint(ft)%32))
goto ch
ci:fx=16
fy=aV&65535-int32(uint32(aV)>>(uint(fx)%32))
E=fy-int32(uint32(fy)>>(uint(fx)%32))
goto cj
ck:fC=16
fD=aW&65535-int32(uint32(aW)>>(uint(fC)%32))
aX=fD-int32(uint32(fD)>>(uint(fC)%32))
goto cl
cm:fH=16
fI=aY&65535-int32(uint32(aY)>>(uint(fH)%32))
aZ=fI-int32(uint32(fI)>>(uint(fH)%32))
goto cn
co:fM=16
fN=a0&65535-int32(uint32(a0)>>(uint(fM)%32))
a1=fN-int32(uint32(fN)>>(uint(fM)%32))
goto cp
cq:fQ=16
fR=a2&65535-int32(uint32(a2)>>(uint(fQ)%32))
F=fR-int32(uint32(fR)>>(uint(fQ)%32))
goto cr
cs:fV=16
fW=a3&65535-int32(uint32(a3)>>(uint(fV)%32))
a4=fW-int32(uint32(fW)>>(uint(fV)%32))
goto ct
cu:f0=16
f1=a5&65535-int32(uint32(a5)>>(uint(f0)%32))
a6=f1-int32(uint32(f1)>>(uint(f0)%32))
goto cv
cw:f5=16
f6=a7&65535-int32(uint32(a7)>>(uint(f5)%32))
a8=f6-int32(uint32(f6)>>(uint(f5)%32))
goto cx
cy:f9=16
ga=a9&65535-int32(uint32(a9)>>(uint(f9)%32))
G=ga-int32(uint32(ga)>>(uint(f9)%32))
goto cz
cA:ge=16
gf=ba&65535-int32(uint32(ba)>>(uint(ge)%32))
bb=gf-int32(uint32(gf)>>(uint(ge)%32))
goto cB
cC:gj=16
gk=bc&65535-int32(uint32(bc)>>(uint(gj)%32))
bd=gk-int32(uint32(gk)>>(uint(gj)%32))
goto cD
cE:gp=16
gq=be&65535-int32(uint32(be)>>(uint(gp)%32))
bf=gq-int32(uint32(gq)>>(uint(gp)%32))
goto cF
cG:gt=16
gu=bg&65535-int32(uint32(bg)>>(uint(gt)%32))
H=gu-int32(uint32(gu)>>(uint(gt)%32))
goto cH
cI:gy=16
gz=bh&65535-int32(uint32(bh)>>(uint(gy)%32))
bi=gz-int32(uint32(gz)>>(uint(gy)%32))
goto cJ
cK:gD=16
gE=bj&65535-int32(uint32(bj)>>(uint(gD)%32))
bk=gE-int32(uint32(gE)>>(uint(gD)%32))
goto cL
cM:gI=16
gJ=bl&65535-int32(uint32(bl)>>(uint(gI)%32))
bm=gJ-int32(uint32(gJ)>>(uint(gI)%32))
goto cN
cO:gM=16
gN=bn&65535-int32(uint32(bn)>>(uint(gM)%32))
I=gN-int32(uint32(gN)>>(uint(gM)%32))
goto cP
cQ:gR=16
gS=bo&65535-int32(uint32(bo)>>(uint(gR)%32))
bp=gS-int32(uint32(gS)>>(uint(gR)%32))
goto cR
cS:gW=16
gX=bq&65535-int32(uint32(bq)>>(uint(gW)%32))
br=gX-int32(uint32(gX)>>(uint(gW)%32))
goto cT
cU:g1=16
g2=bs&65535-int32(uint32(bs)>>(uint(g1)%32))
bt=g2-int32(uint32(g2)>>(uint(g1)%32))
goto cV
cW:g5=16
g6=bu&65535-int32(uint32(bu)>>(uint(g5)%32))
J=g6-int32(uint32(g6)>>(uint(g5)%32))
goto cX
cY:ha=16
hb=bv&65535-int32(uint32(bv)>>(uint(ha)%32))
hc=hb-int32(uint32(hb)>>(uint(ha)%32))
goto cZ
c0:hf=16
hg=bw&65535-int32(uint32(bw)>>(uint(hf)%32))
hh=hg-int32(uint32(hg)>>(uint(hf)%32))
goto c1
aL:hq=8
hr=24
hs=16
kA=int32(uint32(c)>>(uint(hq)%32))
kB=int32(uint32(c)>>(uint(hr)%32))
kC=int32(uint32(f)>>(uint(hr)%32))
kD=int32(uint32(f)>>(uint(hq)%32))
kE=c
kF=f
kG=int32(uint32(f)>>(uint(hs)%32))
kH=int32(uint32(c)>>(uint(hs)%32))
goto bU
h:qZ=int32(*_u8(a,uint32(hL-1)))
hO=hN
hP=qZ<<24|hM^f
goto aN
i:hK=hH-1
qY=int32(*_u8(a,uint32(hK)))
hL=hK
hM=qY<<16|hI
hN=hJ
goto h
j:hG=hD-1
qX=int32(*_u8(a,uint32(hG)))
hH=hG
hI=qX<<8|hE
hJ=hF
goto i
k:hC=hA-1
qW=int32(*_u8(a,uint32(hC)))
hD=hC
hE=qW
hF=hB
goto j
l:hz=hx-1
qV=int32(*_u8(a,uint32(hz)))
hA=hz
hB=qV<<24|hy^c
goto k
m:hw=hu-1
qU=int32(*_u8(a,uint32(hw)))
hx=hw
hy=qU<<16|hv
goto l
aM:ht=g-1
qT=int32(*_u8(a,uint32(ht)))
hu=ht
hv=qT<<8
goto m
aO:hV=16
hW=by&65535-int32(uint32(by)>>(uint(hV)%32))
bz=hW-int32(uint32(hW)>>(uint(hV)%32))
goto aP
aQ:h0=16
h1=bA&65535-int32(uint32(bA)>>(uint(h0)%32))
bB=h1-int32(uint32(h1)>>(uint(h0)%32))
goto aR
aS:h5=16
h6=bC&65535-int32(uint32(bC)>>(uint(h5)%32))
bD=h6-int32(uint32(h6)>>(uint(h5)%32))
goto aT
aU:h9=16
ia=bE&65535-int32(uint32(bE)>>(uint(h9)%32))
N=ia-int32(uint32(ia)>>(uint(h9)%32))
goto aV
aW:ie=16
ig=bF&65535-int32(uint32(bF)>>(uint(ie)%32))
bG=ig-int32(uint32(ig)>>(uint(ie)%32))
goto aX
aY:ik=16
il=bH&65535-int32(uint32(bH)>>(uint(ik)%32))
bI=il-int32(uint32(il)>>(uint(ik)%32))
goto aZ
a0:ip=16
iq=bJ&65535-int32(uint32(bJ)>>(uint(ip)%32))
bK=iq-int32(uint32(iq)>>(uint(ip)%32))
goto a1
a2:it=16
iu=bL&65535-int32(uint32(bL)>>(uint(it)%32))
O=iu-int32(uint32(iu)>>(uint(it)%32))
goto a3
a4:iy=16
iz=bM&65535-int32(uint32(bM)>>(uint(iy)%32))
bN=iz-int32(uint32(iz)>>(uint(iy)%32))
goto a5
a6:iD=16
iE=bO&65535-int32(uint32(bO)>>(uint(iD)%32))
bP=iE-int32(uint32(iE)>>(uint(iD)%32))
goto a7
a8:iI=16
iJ=bQ&65535-int32(uint32(bQ)>>(uint(iI)%32))
bR=iJ-int32(uint32(iJ)>>(uint(iI)%32))
goto a9
ba:iM=16
iN=bS&65535-int32(uint32(bS)>>(uint(iM)%32))
P=iN-int32(uint32(iN)>>(uint(iM)%32))
goto bb
bc:iR=16
iS=bT&65535-int32(uint32(bT)>>(uint(iR)%32))
bU=iS-int32(uint32(iS)>>(uint(iR)%32))
goto bd
be:iW=16
iX=bV&65535-int32(uint32(bV)>>(uint(iW)%32))
bW=iX-int32(uint32(iX)>>(uint(iW)%32))
goto bf
bg:i1=16
i2=bX&65535-int32(uint32(bX)>>(uint(i1)%32))
bY=i2-int32(uint32(i2)>>(uint(i1)%32))
goto bh
bi:i5=16
i6=bZ&65535-int32(uint32(bZ)>>(uint(i5)%32))
Q=i6-int32(uint32(i6)>>(uint(i5)%32))
goto bj
bk:ja=16
jb=b0&65535-int32(uint32(b0)>>(uint(ja)%32))
b1=jb-int32(uint32(jb)>>(uint(ja)%32))
goto bl
bm:jf=16
jg=b2&65535-int32(uint32(b2)>>(uint(jf)%32))
b3=jg-int32(uint32(jg)>>(uint(jf)%32))
goto bn
bo:jk=16
jl=b4&65535-int32(uint32(b4)>>(uint(jk)%32))
b5=jl-int32(uint32(jl)>>(uint(jk)%32))
goto bp
bq:jo=16
jp=b6&65535-int32(uint32(b6)>>(uint(jo)%32))
R=jp-int32(uint32(jp)>>(uint(jo)%32))
goto br
bs:jt=16
ju=b7&65535-int32(uint32(b7)>>(uint(jt)%32))
b8=ju-int32(uint32(ju)>>(uint(jt)%32))
goto bt
bu:jy=16
jz=b9&65535-int32(uint32(b9)>>(uint(jy)%32))
ca=jz-int32(uint32(jz)>>(uint(jy)%32))
goto bv
bw:jD=16
jE=cb&65535-int32(uint32(cb)>>(uint(jD)%32))
cc=jE-int32(uint32(jE)>>(uint(jD)%32))
goto bx
by:jH=16
jI=cd&65535-int32(uint32(cd)>>(uint(jH)%32))
S=jI-int32(uint32(jI)>>(uint(jH)%32))
goto bz
bA:jM=16
jN=ce&65535-int32(uint32(ce)>>(uint(jM)%32))
cf=jN-int32(uint32(jN)>>(uint(jM)%32))
goto bB
bC:jR=16
jS=cg&65535-int32(uint32(cg)>>(uint(jR)%32))
ch=jS-int32(uint32(jS)>>(uint(jR)%32))
goto bD
bE:jW=16
jX=ci&65535-int32(uint32(ci)>>(uint(jW)%32))
cj=jX-int32(uint32(jX)>>(uint(jW)%32))
goto bF
bG:j0=16
j1=ck&65535-int32(uint32(ck)>>(uint(j0)%32))
T=j1-int32(uint32(j1)>>(uint(j0)%32))
goto bH
bI:j5=16
j6=cl&65535-int32(uint32(cl)>>(uint(j5)%32))
cm=j6-int32(uint32(j6)>>(uint(j5)%32))
goto bJ
bK:ka=16
kb=cn&65535-int32(uint32(cn)>>(uint(ka)%32))
co=kb-int32(uint32(kb)>>(uint(ka)%32))
goto bL
bM:kf=16
kg=cp&65535-int32(uint32(cp)>>(uint(kf)%32))
cq=kg-int32(uint32(kg)>>(uint(kf)%32))
goto bN
bO:kj=16
kk=cr&65535-int32(uint32(cr)>>(uint(kj)%32))
U=kk-int32(uint32(kk)>>(uint(kj)%32))
goto bP
bQ:ko=16
kp=cs&65535-int32(uint32(cs)>>(uint(ko)%32))
kq=kp-int32(uint32(kp)>>(uint(ko)%32))
goto bR
bS:kt=16
ku=ct&65535-int32(uint32(ct)>>(uint(kt)%32))
kv=ku-int32(uint32(ku)>>(uint(kt)%32))
goto bT
o:W=l0
d=l1
cu=l2
kI=w
kJ=x
c2:cv= *_i32(a,uint32(W))
X=16
kK= -16711936
s=8
cw=int32(uint32((cv^base.I32_rotr(cv,X))&kK)>>(uint(s)%32))^base.I32_rotr(cv,s)
*_i32(a,uint32(b)+8)=cw
cx= *_i32(a,uint32(W+4))
cy=int32(uint32((cx^base.I32_rotr(cx,X))&kK)>>(uint(s)%32))^base.I32_rotr(cx,s)
*_i32(a,uint32(b)+12)=cy
Y=b+s
kL= *_i32(a,uint32(Y)+4)
kM= *_i32(a,uint32(l3))
kN= *_i32(a,uint32(Y))
kO=int32(uint32(kN)>>(uint(X)%32))
cz=kM*kO
if cz!=0{goto c3
}
cA=1-(kO+kM)
c4:ri= *_i32(a,uint32(l3)+8)
kR=ri+int32(uint32(kL)>>(uint(X)%32))
rj= *_i32(a,uint32(l3)+4)
kS= *_i32(a,uint32(l3)+12)
kT=kL&65535
cB=kS*kT
if cB!=0{goto c5
}
cC=1-(kS+kT)
c6:kW=rj+kN
kX= *_i32(a,uint32(l3)+16)
kY=(cA^kR)&65535
cD=kX*kY
if cD!=0{goto c7
}
cE=1-(kX+kY)
c8:k1=(cC^kW+cE)&65535
k2= *_i32(a,uint32(l3)+20)
cF=k1*k2
if cF!=0{goto c9
}
Z=1-(k1+k2)
da:k5=Z+cE
k6=(Z^cA)&65535
k7= *_i32(a,uint32(l3)+24)
cG=k6*k7
if cG!=0{goto db
}
cH=1-(k6+k7)
dc:rk= *_i32(a,uint32(l3)+32)
la=rk+(k5^kW)
rl= *_i32(a,uint32(l3)+28)
lb= *_i32(a,uint32(l3)+36)
lc=(k5^cC)&65535
cI=lb*lc
if cI!=0{goto dd
}
cJ=1-(lb+lc)
de:lf=Z^kR+rl
lg= *_i32(a,uint32(l3)+40)
lh=(cH^la)&65535
cK=lg*lh
if cK!=0{goto df
}
cL=1-(lg+lh)
dg:lk=(cJ^lf+cL)&65535
ll= *_i32(a,uint32(l3)+44)
cM=lk*ll
if cM!=0{goto dh
}
aa=1-(lk+ll)
di:lo=aa+cL
lp=(aa^cH)&65535
lq= *_i32(a,uint32(l3)+48)
cN=lp*lq
if cN!=0{goto dj
}
cO=1-(lp+lq)
dk:rm= *_i32(a,uint32(l3)+56)
lt=rm+(lo^lf)
rn= *_i32(a,uint32(l3)+52)
lu= *_i32(a,uint32(l3)+60)
lv=(lo^cJ)&65535
cP=lu*lv
if cP!=0{goto dl
}
cQ=1-(lu+lv)
dm:ly=aa^la+rn
lz= *_i32(a,uint32(l3)+64)
lA=(cO^lt)&65535
cR=lz*lA
if cR!=0{goto dn
}
cS=1-(lz+lA)
do:lD=(cQ^ly+cS)&65535
lE= *_i32(a,uint32(l3)+68)
cT=lD*lE
if cT!=0{goto dp
}
ab=1-(lD+lE)
dq:lH=ab+cS
lI=(ab^cO)&65535
lJ= *_i32(a,uint32(l3)+72)
cU=lI*lJ
if cU!=0{goto dr
}
cV=1-(lI+lJ)
ds:ro= *_i32(a,uint32(l3)+80)
lM=ro+(lH^ly)
rp= *_i32(a,uint32(l3)+76)
lN= *_i32(a,uint32(l3)+84)
lO=(lH^cQ)&65535
cW=lN*lO
if cW!=0{goto dt
}
cX=1-(lN+lO)
du:lR=ab^lt+rp
lS= *_i32(a,uint32(l3)+88)
lT=(cV^lM)&65535
cY=lS*lT
if cY!=0{goto dv
}
cZ=1-(lS+lT)
dw:lW=(cX^lR+cZ)&65535
lX= *_i32(a,uint32(l3)+92)
c0=lW*lX
if c0!=0{goto dx
}
ac=1-(lW+lX)
dy:l6=ac+cZ
l7=(ac^cV)&65535
l8= *_i32(a,uint32(l3)+96)
c1=l7*l8
if c1!=0{goto dz
}
c2=1-(l7+l8)
dA:rq= *_i32(a,uint32(l3)+104)
mb=rq+(l6^lR)
rr= *_i32(a,uint32(l3)+100)
mc= *_i32(a,uint32(l3)+108)
md=(l6^cX)&65535
c3=mc*md
if c3!=0{goto dB
}
c4=1-(mc+md)
dC:mg=ac^lM+rr
mh= *_i32(a,uint32(l3)+112)
mi=(c2^mb)&65535
c5=mh*mi
if c5!=0{goto dD
}
c6=1-(mh+mi)
dE:ml=(c4^mg+c6)&65535
mm= *_i32(a,uint32(l3)+116)
c7=ml*mm
if c7!=0{goto dF
}
ad=1-(ml+mm)
dG:mp=ad+c6
mq=(ad^c2)&65535
mr= *_i32(a,uint32(l3)+120)
c8=mq*mr
if c8!=0{goto dH
}
c9=1-(mq+mr)
dI:rs= *_i32(a,uint32(l3)+128)
mu=rs+(mp^mg)
rt= *_i32(a,uint32(l3)+124)
mv= *_i32(a,uint32(l3)+132)
mw=(mp^c4)&65535
da=mv*mw
if da!=0{goto dJ
}
db=1-(mv+mw)
dK:mz=ad^mb+rt
mA= *_i32(a,uint32(l3)+136)
mB=(c9^mu)&65535
dc=mA*mB
if dc!=0{goto dL
}
dd=1-(mA+mB)
dM:mE=(db^mz+dd)&65535
mF= *_i32(a,uint32(l3)+140)
de=mE*mF
if de!=0{goto dN
}
ae=1-(mE+mF)
dO:mI=ae+dd
mJ=(ae^c9)&65535
mK= *_i32(a,uint32(l3)+144)
df=mJ*mK
if df!=0{goto dP
}
dg=1-(mJ+mK)
dQ:ru= *_i32(a,uint32(l3)+152)
mN=ru+(mI^mz)
rv= *_i32(a,uint32(l3)+148)
mO= *_i32(a,uint32(l3)+156)
mP=(mI^db)&65535
dh=mO*mP
if dh!=0{goto dR
}
di=1-(mO+mP)
dS:mS=ae^mu+rv
mT= *_i32(a,uint32(l3)+160)
mU=(dg^mN)&65535
dj=mT*mU
if dj!=0{goto dT
}
dk=1-(mT+mU)
dU:mX=(di^mS+dk)&65535
mY= *_i32(a,uint32(l3)+164)
dl=mX*mY
if dl!=0{goto dV
}
af=1-(mX+mY)
dW:m1=af+dk
m2=(af^dg)&65535
m3= *_i32(a,uint32(l3)+168)
dm=m2*m3
if dm!=0{goto dX
}
dn=1-(m2+m3)
dY:rw= *_i32(a,uint32(l3)+176)
m6=rw+(m1^mS)
rx= *_i32(a,uint32(l3)+172)
m7= *_i32(a,uint32(l3)+180)
m8=(m1^di)&65535
do=m7*m8
if do!=0{goto dZ
}
dp=1-(m7+m8)
d0:nb=af^mN+rx
nc= *_i32(a,uint32(l3)+184)
nd=(dn^m6)&65535
dq=nc*nd
if dq!=0{goto d1
}
dr=1-(nc+nd)
d2:ng=(dp^nb+dr)&65535
nh= *_i32(a,uint32(l3)+188)
ds=ng*nh
if ds!=0{goto d3
}
ag=1-(ng+nh)
d4:nk=ag+dr
nl=(ag^dn)&65535
nm= *_i32(a,uint32(l3)+192)
dt=nl*nm
if dt!=0{goto d5
}
np=1-(nl+nm)
d6:ry= *_i32(a,uint32(l3)+200)
rz= *_i32(a,uint32(l3)+196)
nq= *_i32(a,uint32(l3)+204)
nr=(nk^dp)&65535
du=nq*nr
if du!=0{goto d7
}
nu=1-(nr+nq)
d8:nv=65535
nw=16
*_i32(a,uint32(Y)+4)=nu&nv|(ry+(ag^m6))<<(uint(nw)%32)
*_i32(a,uint32(Y))=(rz+(nk^nb))&nv|np<<(uint(nw)%32)
rA= *_i32(a,uint32(b)+12)
ah=kI^rA
*_u8(a,uint32(d+7))=uint8(ah)
rB= *_i32(a,uint32(b)+8)
ai=kJ^rB
*_u8(a,uint32(d+3))=uint8(ai)
t=8
rC=int32(uint32(ah)>>(uint(t)%32))
*_u8(a,uint32(d+6))=uint8(rC)
nx=16
rD=int32(uint32(ah)>>(uint(nx)%32))
*_u8(a,uint32(d+5))=uint8(rD)
ny=24
rE=int32(uint32(ah)>>(uint(ny)%32))
*_u8(a,uint32(d+4))=uint8(rE)
rF=int32(uint32(ai)>>(uint(t)%32))
*_u8(a,uint32(d+2))=uint8(rF)
rG=int32(uint32(ai)>>(uint(nx)%32))
*_u8(a,uint32(d+1))=uint8(rG)
rH=int32(uint32(ai)>>(uint(ny)%32))
*_u8(a,uint32(d))=uint8(rH)
nz=W+t
nA=d+t
nB=cu-t
if 15<uint32(cu){W=nz
d=nA
cu=nB
kI=cy
kJ=cw
goto c2
}
dv=nz
nC=nA
aj=nB
dw=cy
dx=cw
goto p
c3:kP=16
kQ=cz&65535-int32(uint32(cz)>>(uint(kP)%32))
cA=kQ-int32(uint32(kQ)>>(uint(kP)%32))
goto c4
c5:kU=16
kV=cB&65535-int32(uint32(cB)>>(uint(kU)%32))
cC=kV-int32(uint32(kV)>>(uint(kU)%32))
goto c6
c7:kZ=16
k0=cD&65535-int32(uint32(cD)>>(uint(kZ)%32))
cE=k0-int32(uint32(k0)>>(uint(kZ)%32))
goto c8
c9:k3=16
k4=cF&65535-int32(uint32(cF)>>(uint(k3)%32))
Z=k4-int32(uint32(k4)>>(uint(k3)%32))
goto da
db:k8=16
k9=cG&65535-int32(uint32(cG)>>(uint(k8)%32))
cH=k9-int32(uint32(k9)>>(uint(k8)%32))
goto dc
dd:ld=16
le=cI&65535-int32(uint32(cI)>>(uint(ld)%32))
cJ=le-int32(uint32(le)>>(uint(ld)%32))
goto de
df:li=16
lj=cK&65535-int32(uint32(cK)>>(uint(li)%32))
cL=lj-int32(uint32(lj)>>(uint(li)%32))
goto dg
dh:lm=16
ln=cM&65535-int32(uint32(cM)>>(uint(lm)%32))
aa=ln-int32(uint32(ln)>>(uint(lm)%32))
goto di
dj:lr=16
ls=cN&65535-int32(uint32(cN)>>(uint(lr)%32))
cO=ls-int32(uint32(ls)>>(uint(lr)%32))
goto dk
dl:lw=16
lx=cP&65535-int32(uint32(cP)>>(uint(lw)%32))
cQ=lx-int32(uint32(lx)>>(uint(lw)%32))
goto dm
dn:lB=16
lC=cR&65535-int32(uint32(cR)>>(uint(lB)%32))
cS=lC-int32(uint32(lC)>>(uint(lB)%32))
goto do
dp:lF=16
lG=cT&65535-int32(uint32(cT)>>(uint(lF)%32))
ab=lG-int32(uint32(lG)>>(uint(lF)%32))
goto dq
dr:lK=16
lL=cU&65535-int32(uint32(cU)>>(uint(lK)%32))
cV=lL-int32(uint32(lL)>>(uint(lK)%32))
goto ds
dt:lP=16
lQ=cW&65535-int32(uint32(cW)>>(uint(lP)%32))
cX=lQ-int32(uint32(lQ)>>(uint(lP)%32))
goto du
dv:lU=16
lV=cY&65535-int32(uint32(cY)>>(uint(lU)%32))
cZ=lV-int32(uint32(lV)>>(uint(lU)%32))
goto dw
dx:lY=16
lZ=c0&65535-int32(uint32(c0)>>(uint(lY)%32))
ac=lZ-int32(uint32(lZ)>>(uint(lY)%32))
goto dy
dz:l9=16
ma=c1&65535-int32(uint32(c1)>>(uint(l9)%32))
c2=ma-int32(uint32(ma)>>(uint(l9)%32))
goto dA
dB:me=16
mf=c3&65535-int32(uint32(c3)>>(uint(me)%32))
c4=mf-int32(uint32(mf)>>(uint(me)%32))
goto dC
dD:mj=16
mk=c5&65535-int32(uint32(c5)>>(uint(mj)%32))
c6=mk-int32(uint32(mk)>>(uint(mj)%32))
goto dE
dF:mn=16
mo=c7&65535-int32(uint32(c7)>>(uint(mn)%32))
ad=mo-int32(uint32(mo)>>(uint(mn)%32))
goto dG
dH:ms=16
mt=c8&65535-int32(uint32(c8)>>(uint(ms)%32))
c9=mt-int32(uint32(mt)>>(uint(ms)%32))
goto dI
dJ:mx=16
my=da&65535-int32(uint32(da)>>(uint(mx)%32))
db=my-int32(uint32(my)>>(uint(mx)%32))
goto dK
dL:mC=16
mD=dc&65535-int32(uint32(dc)>>(uint(mC)%32))
dd=mD-int32(uint32(mD)>>(uint(mC)%32))
goto dM
dN:mG=16
mH=de&65535-int32(uint32(de)>>(uint(mG)%32))
ae=mH-int32(uint32(mH)>>(uint(mG)%32))
goto dO
dP:mL=16
mM=df&65535-int32(uint32(df)>>(uint(mL)%32))
dg=mM-int32(uint32(mM)>>(uint(mL)%32))
goto dQ
dR:mQ=16
mR=dh&65535-int32(uint32(dh)>>(uint(mQ)%32))
di=mR-int32(uint32(mR)>>(uint(mQ)%32))
goto dS
dT:mV=16
mW=dj&65535-int32(uint32(dj)>>(uint(mV)%32))
dk=mW-int32(uint32(mW)>>(uint(mV)%32))
goto dU
dV:mZ=16
m0=dl&65535-int32(uint32(dl)>>(uint(mZ)%32))
af=m0-int32(uint32(m0)>>(uint(mZ)%32))
goto dW
dX:m4=16
m5=dm&65535-int32(uint32(dm)>>(uint(m4)%32))
dn=m5-int32(uint32(m5)>>(uint(m4)%32))
goto dY
dZ:m9=16
na=do&65535-int32(uint32(do)>>(uint(m9)%32))
dp=na-int32(uint32(na)>>(uint(m9)%32))
goto d0
d1:ne=16
nf=dq&65535-int32(uint32(dq)>>(uint(ne)%32))
dr=nf-int32(uint32(nf)>>(uint(ne)%32))
goto d2
d3:ni=16
nj=ds&65535-int32(uint32(ds)>>(uint(ni)%32))
ag=nj-int32(uint32(nj)>>(uint(ni)%32))
goto d4
d5:nn=16
no=dt&65535-int32(uint32(dt)>>(uint(nn)%32))
np=no-int32(uint32(no)>>(uint(nn)%32))
goto d6
d7:ns=16
nt=du&65535-int32(uint32(du)>>(uint(ns)%32))
nu=nt-int32(uint32(nt)>>(uint(ns)%32))
goto d8
q:l=dx
n=dw
goto g
r:nI=16
nJ=dC&65535-int32(uint32(dC)>>(uint(nI)%32))
dD=nJ-int32(uint32(nJ)>>(uint(nI)%32))
goto s
t:nN=16
nO=dE&65535-int32(uint32(dE)>>(uint(nN)%32))
dF=nO-int32(uint32(nO)>>(uint(nN)%32))
goto u
v:nS=16
nT=dG&65535-int32(uint32(dG)>>(uint(nS)%32))
dH=nT-int32(uint32(nT)>>(uint(nS)%32))
goto w
x:nW=16
nX=dI&65535-int32(uint32(dI)>>(uint(nW)%32))
am=nX-int32(uint32(nX)>>(uint(nW)%32))
goto y
z:n1=16
n2=dJ&65535-int32(uint32(dJ)>>(uint(n1)%32))
dK=n2-int32(uint32(n2)>>(uint(n1)%32))
goto A
B:n6=16
n7=dL&65535-int32(uint32(dL)>>(uint(n6)%32))
dM=n7-int32(uint32(n7)>>(uint(n6)%32))
goto C
D:ob=16
oc=dN&65535-int32(uint32(dN)>>(uint(ob)%32))
dO=oc-int32(uint32(oc)>>(uint(ob)%32))
goto E
F:of=16
og=dP&65535-int32(uint32(dP)>>(uint(of)%32))
an=og-int32(uint32(og)>>(uint(of)%32))
goto G
H:ok=16
ol=dQ&65535-int32(uint32(dQ)>>(uint(ok)%32))
dR=ol-int32(uint32(ol)>>(uint(ok)%32))
goto I
J:op=16
oq=dS&65535-int32(uint32(dS)>>(uint(op)%32))
dT=oq-int32(uint32(oq)>>(uint(op)%32))
goto K
L:ou=16
ov=dU&65535-int32(uint32(dU)>>(uint(ou)%32))
dV=ov-int32(uint32(ov)>>(uint(ou)%32))
goto M
N:oy=16
oz=dW&65535-int32(uint32(dW)>>(uint(oy)%32))
ao=oz-int32(uint32(oz)>>(uint(oy)%32))
goto O
P:oD=16
oE=dX&65535-int32(uint32(dX)>>(uint(oD)%32))
dY=oE-int32(uint32(oE)>>(uint(oD)%32))
goto Q
R:oI=16
oJ=dZ&65535-int32(uint32(dZ)>>(uint(oI)%32))
d0=oJ-int32(uint32(oJ)>>(uint(oI)%32))
goto S
T:oN=16
oO=d1&65535-int32(uint32(d1)>>(uint(oN)%32))
d2=oO-int32(uint32(oO)>>(uint(oN)%32))
goto U
V:oR=16
oS=d3&65535-int32(uint32(d3)>>(uint(oR)%32))
ap=oS-int32(uint32(oS)>>(uint(oR)%32))
goto W
X:oW=16
oX=d4&65535-int32(uint32(d4)>>(uint(oW)%32))
d5=oX-int32(uint32(oX)>>(uint(oW)%32))
goto Y
Z:o1=16
o2=d6&65535-int32(uint32(d6)>>(uint(o1)%32))
d7=o2-int32(uint32(o2)>>(uint(o1)%32))
goto aa
ab:o6=16
o7=d8&65535-int32(uint32(d8)>>(uint(o6)%32))
d9=o7-int32(uint32(o7)>>(uint(o6)%32))
goto ac
ad:pa=16
pb=ea&65535-int32(uint32(ea)>>(uint(pa)%32))
aq=pb-int32(uint32(pb)>>(uint(pa)%32))
goto ae
af:pf=16
pg=eb&65535-int32(uint32(eb)>>(uint(pf)%32))
ec=pg-int32(uint32(pg)>>(uint(pf)%32))
goto ag
ah:pk=16
pl=ed&65535-int32(uint32(ed)>>(uint(pk)%32))
ee=pl-int32(uint32(pl)>>(uint(pk)%32))
goto ai
aj:pp=16
pq=ef&65535-int32(uint32(ef)>>(uint(pp)%32))
eg=pq-int32(uint32(pq)>>(uint(pp)%32))
goto ak
al:pt=16
pu=eh&65535-int32(uint32(eh)>>(uint(pt)%32))
ar=pu-int32(uint32(pu)>>(uint(pt)%32))
goto am
an:py=16
pz=ei&65535-int32(uint32(ei)>>(uint(py)%32))
ej=pz-int32(uint32(pz)>>(uint(py)%32))
goto ao
ap:pD=16
pE=ek&65535-int32(uint32(ek)>>(uint(pD)%32))
el=pE-int32(uint32(pE)>>(uint(pD)%32))
goto aq
ar:pI=16
pJ=em&65535-int32(uint32(em)>>(uint(pI)%32))
en=pJ-int32(uint32(pJ)>>(uint(pI)%32))
goto as
at:pM=16
pN=eo&65535-int32(uint32(eo)>>(uint(pM)%32))
as=pN-int32(uint32(pN)>>(uint(pM)%32))
goto au
av:pR=16
pS=ep&65535-int32(uint32(ep)>>(uint(pR)%32))
eq=pS-int32(uint32(pS)>>(uint(pR)%32))
goto aw
ax:pW=16
pX=er&65535-int32(uint32(er)>>(uint(pW)%32))
es=pX-int32(uint32(pX)>>(uint(pW)%32))
goto ay
az:p1=16
p2=et&65535-int32(uint32(et)>>(uint(p1)%32))
eu=p2-int32(uint32(p2)>>(uint(p1)%32))
goto aA
aB:p5=16
p6=ev&65535-int32(uint32(ev)>>(uint(p5)%32))
at=p6-int32(uint32(p6)>>(uint(p5)%32))
goto aC
aD:qa=16
qb=ew&65535-int32(uint32(ew)>>(uint(qa)%32))
qc=qb-int32(uint32(qb)>>(uint(qa)%32))
goto aE
aF:qf=16
qg=ex&65535-int32(uint32(ex)>>(uint(qf)%32))
qh=qg-int32(uint32(qg)>>(uint(qf)%32))
goto aG
a:r7=int32(uint32(au)>>24)
*_u8(a,uint32(qv-1))=uint8(r7)
l=dz
n=dB
goto g
b:qu=qt-1
r6=int32(uint32(au)>>16)
*_u8(a,uint32(qu))=uint8(r6)
qv=qu
goto a
c:qs=qr-1
r5=int32(uint32(au)>>8)
*_u8(a,uint32(qs))=uint8(r5)
qt=qs
goto b
d:qq=qp-1
*_u8(a,uint32(qq))=uint8(au)
qr=qq
goto c
e:qo=qn-1
r4=int32(uint32(ey)>>24)
*_u8(a,uint32(qo))=uint8(r4)
qp=qo
goto d
f:qm=ql-1
r3=int32(uint32(ey)>>16)
*_u8(a,uint32(qm))=uint8(r3)
qn=qm
goto e
aH:qk=j-1
r2=int32(uint32(ey)>>8)
*_u8(a,uint32(qk))=uint8(r2)
ql=qk
goto f
}
func Fn24763(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bh,b,bi,bj,ag,bk,ah,bl,ai,bm,aj,bn,ak,bo,bp,bq int32
var al,br,am,bs,an,bt,ao,l,n,bu,ap,aq,o,p,bv,ar int32
var as,at,au,av,aw,t,j,k,bw,ax,q,bx,by,ay,bz,r int32
var bA,d,c,u,bB,bC,bD,bE,az,e,aA,aB,aC,v,w,aD int32
var x,y,z,aE,aF,A,aG,bF,f,aH,aI,aJ,B,C,aK,D int32
var E,F,aL,aM,G,aN,H,aO,aP,bG,aQ,g,aR,aS,aT,I int32
var J,aU,K,L,N,aV,aW,O,P,bH,h,aX,aY,aZ,Q,R int32
var a0,S,T,U,a1,a2,V,a3,W,X,a4,bI,bJ,bK,a5,i int32
var a6,a7,a8,Y,Z,a9,aa,ab,ac,ba,bb,ad,bL,bM,ae,bN int32
var bO,bc,bP,bd,bQ,be,bR,bS,bf,bT,bg,af,s,bU,bV,bW int32
var bX int32
_,_=bu,bv
bh=m.G0
b=bh-16
m.G0=b
*_i32(a,uint32(b)+4)=0
bi=Fn24345(m,b+8,l0,12,b+4)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
if l0==0{goto a
}
if bi==0{goto a
}
*_i32(a,uint32(b))=l2
if l1<=10001{goto q
}
switch l1-10002{case 0:goto r
case 1,2,4,5,6,7,8,11,12,14,15,16:goto e
case 3:goto s
case 9,10:goto a
case 13:goto t
case 17:goto u
default:}
switch l1-20001{case 0:goto v
case 1,2,4,5,6,7,8,9,10,11,12,14,15,16:goto e
case 3:goto w
case 13:goto x
case 17:goto y
default:}
if uint32(l1-30009)<2{goto a
}
e: *_i32(a,uint32(b)+4)=6
a:bg=b+8
af=int32(*_u16(a,uint32(bg)+4))
if af==0{goto c
}
s= *_i32(a,uint32(bg))
if s==0{goto c
}
bU= *_i32(a,uint32(s))
if bU!=764702{goto c
}
bV=int32(*_u16(a,uint32(s)+84))
if uint32(bV)<uint32(af){goto c
}
bW=af-1
*_u16(a,uint32(s)+84)=uint16(bW)
c:bX= *_i32(a,uint32(b)+4)
m.G0=b+16
return bX
b:return 0
z:be= *_i32(a,uint32(b))
*_i32(a,uint32(b))=be+4
bR=int32(*_u16(a,uint32(l0)+488))
bS= *_i32(a,uint32(be))
if bS!=0{goto A
}
bf=0
B:bT=bR&65279|bf
*_u16(a,uint32(l0)+488)=uint16(bT)
goto a
u:bd= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bd+4
bQ= *_i32(a,uint32(bd))
*_i32(a,uint32(l0)+284)=bQ
goto a
y:bc= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bc+4
bP= *_i32(a,uint32(bc))
*_i32(a,uint32(l0)+280)=bP
goto a
C:av= *_i32(a,uint32(b))
*_i32(a,uint32(b))=av+4
aw= *_i32(a,uint32(av))
if aw&1!=0{goto D
}
t=aw
E:if t&4!=0{goto F
}
G:if t&2==0{goto a
}
r= *_i32(a,uint32(l0)+144)
bA=m.G0
d=bA-16
m.G0=d
c=l0+368
if c==0{goto d
}
if r==0{goto d
}
u= *_i32(a,uint32(c)+64)
if u==0{goto g
}
bB=int32(*_u8(a,uint32(u)+4))
if bB&32==0{goto g
}
Fn24446(m,u,r)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
g:bD=int32(*_u8(a,uint32(c)+68))
bE=bD|1
*_u8(a,uint32(c)+68)=uint8(bE)
az=d+4
*_i64(a,uint32(az)+4)=0
*_i32(a,uint32(az))=c
e=d+4
aA= *_i32(a,uint32(e))
aB= *_i32(a,uint32(aA))
if aB==0{goto h
}
aC= *_i32(a,uint32(e)+8)
if aC!=0{goto H
}
I:w= *_i32(a,uint32(e)+4)
aD= *_i32(a,uint32(aA)+16)
if uint32(aD)<=uint32(w){goto h
}
x=aB+w<<2
y=w
J:z= *_i32(a,uint32(x))
if z!=0{goto K
}
aE=y+1
if aD!=aE{x=x+4
y=aE
goto J
}
h:aF=0
L:A=aF
M:if A!=0{goto N
}
O:aQ=d+4
*_i64(a,uint32(aQ)+4)=0
*_i32(a,uint32(aQ))=c
g=d+4
aR= *_i32(a,uint32(g))
aS= *_i32(a,uint32(aR))
if aS==0{goto i
}
aT= *_i32(a,uint32(g)+8)
if aT!=0{goto P
}
Q:J= *_i32(a,uint32(g)+4)
aU= *_i32(a,uint32(aR)+16)
if uint32(aU)<=uint32(J){goto i
}
K=aS+J<<2
L=J
R:N= *_i32(a,uint32(K))
if N!=0{goto S
}
aV=L+1
if aU!=aV{K=K+4
L=aV
goto R
}
i:aW=0
T:O=aW
U:if O==0{goto j
}
P=O
k:bH= *_i32(a,uint32(P)+4)
h=d+4
aX= *_i32(a,uint32(h))
aY= *_i32(a,uint32(aX))
if aY==0{goto l
}
aZ= *_i32(a,uint32(h)+8)
if aZ!=0{goto V
}
W:R= *_i32(a,uint32(h)+4)
a0= *_i32(a,uint32(aX)+16)
if uint32(a0)<=uint32(R){goto l
}
S=aY+R<<2
T=R
X:U= *_i32(a,uint32(S))
if U!=0{goto Y
}
a1=T+1
if a0!=a1{S=S+4
T=a1
goto X
}
l:a2=0
Z:V=a2
aa:a3= *_i32(a,uint32(bH))
if a3==0{goto ab
}
W=a3
ac:X= *_i32(a,uint32(W)+4)
a4= *_i32(a,uint32(W)+12)
bI= *_i32(a,uint32(X)+444)
if bI==0{goto ad
}
ae:if a4!=0{W=a4
goto ac
}
ab:if V!=0{P=V
goto k
}
j:bL=int32(*_u8(a,uint32(c)+68))
bM=bL&254
*_u8(a,uint32(c)+68)=uint8(bM)
ae= *_i32(a,uint32(c)+64)
if ae==0{goto d
}
bN=int32(*_u8(a,uint32(ae)+4))
if bN&32==0{goto d
}
Fn24448(m,ae,r)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
d:m.G0=d+16
goto a
af:as= *_i32(a,uint32(b))
*_i32(a,uint32(b))=as+4
at= *_i32(a,uint32(as))
if at<=0{goto ag
}
au=at
ah: *_i32(a,uint32(l0)+12)=au
goto a
ai:aq= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aq+4
o= *_i32(a,uint32(aq))
p=0
bv=base.B2i32(p<=o)
if p<=o{goto aj
}
ar=p
ak: *_i32(a,uint32(l0+452))=ar
if p<=o{goto a
}
*_i32(a,uint32(b)+4)=10
goto a
al:ao= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ao+4
l= *_i32(a,uint32(ao))
n=0
bu=base.B2i32(n<=l)
if n<=l{goto am
}
ap=n
an: *_i32(a,uint32(l0+448))=ap
if n<=l{goto a
}
*_i32(a,uint32(b)+4)=10
goto a
ao:an= *_i32(a,uint32(b))
*_i32(a,uint32(b))=an+4
bt= *_i32(a,uint32(an))
*_i32(a,uint32(l0)+476)=bt
goto a
s:am= *_i32(a,uint32(b))
*_i32(a,uint32(b))=am+4
bs= *_i32(a,uint32(am))
*_i32(a,uint32(l0)+460)=bs
goto a
w:al= *_i32(a,uint32(b))
*_i32(a,uint32(b))=al+4
br= *_i32(a,uint32(al))
*_i32(a,uint32(l0)+456)=br
goto a
ap:ak= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ak+4
bo=int32(*_u16(a,uint32(l0)+488))
bp=int32(*_u16(a,uint32(ak)))
bq=bo&65533|bp&2
*_u16(a,uint32(l0)+488)=uint16(bq)
goto a
q:switch l1-3{case 0:goto ap
default:goto e
case 3:goto ao
case 4:goto al
case 5,17:goto a
case 10:goto ai
case 13:goto af
case 14:goto C
case 18:goto z
}
t:aj= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aj+4
bn= *_i32(a,uint32(aj))
*_i32(a,uint32(l0)+160)=bn
goto a
x:ai= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ai+4
bm= *_i32(a,uint32(ai))
*_i32(a,uint32(l0)+156)=bm
goto a
r:ah= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ah+4
bl= *_i32(a,uint32(ah))
*_i32(a,uint32(l0)+152)=bl
goto a
v:ag= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ag+4
bk= *_i32(a,uint32(ag))
*_i32(a,uint32(l0)+148)=bk
goto a
am:ap=l
goto an
aj:ar=o
goto ak
ag:au=100
goto ah
D:t=6
goto E
F:j= *_i32(a,uint32(l0)+144)
k= *_i32(a,uint32(j)+40)
if k==0{goto m
}
bw=int32(*_u8(a,uint32(k)+4))
if bw&8==0{goto m
}
q=k+128
aq:if k==0{goto n
}
if q!=k+128{goto n
}
Fn24447(m,j,3)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
n:Fn24537(m,q)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
ay= *_i32(a,uint32(j)+40)
if ay==0{goto f
}
if q!=ay+128{goto f
}
Fn24449(m,j,3)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
f:goto G
m:ax= *_i32(a,uint32(j)+20)
if ax==0{goto f
}
q=ax+164
goto aq
H:v= *_i32(a,uint32(aC))
*_i32(a,uint32(e)+8)=v
if v!=0{aF=v
goto L
}
goto I
K: *_i32(a,uint32(e)+8)=z
*_i32(a,uint32(e)+4)=y+1
A=z
goto M
N:aG=A
ar:bF= *_i32(a,uint32(aG)+4)
f=d+4
aH= *_i32(a,uint32(f))
aI= *_i32(a,uint32(aH))
if aI==0{goto o
}
aJ= *_i32(a,uint32(f)+8)
if aJ!=0{goto as
}
at:C= *_i32(a,uint32(f)+4)
aK= *_i32(a,uint32(aH)+16)
if uint32(aK)<=uint32(C){goto o
}
D=aI+C<<2
E=C
au:F= *_i32(a,uint32(D))
if F!=0{goto av
}
aL=E+1
if aK!=aL{D=D+4
E=aL
goto au
}
o:aM=0
aw:G=aM
ax:aN= *_i32(a,uint32(bF))
if aN!=0{goto ay
}
az:if G!=0{aG=G
goto ar
}
goto O
as:B= *_i32(a,uint32(aJ))
*_i32(a,uint32(f)+8)=B
if B!=0{aM=B
goto aw
}
goto at
av: *_i32(a,uint32(f)+8)=F
*_i32(a,uint32(f)+4)=E+1
G=F
goto ax
ay:H=aN
aA:aO= *_i32(a,uint32(H)+4)
aP= *_i32(a,uint32(H)+12)
bG= *_i32(a,uint32(aO)+440)
*_i32(a,uint32(aO)+440)=bG|1048576
if aP!=0{H=aP
goto aA
}
goto az
P:I= *_i32(a,uint32(aT))
*_i32(a,uint32(g)+8)=I
if I!=0{aW=I
goto T
}
goto Q
S: *_i32(a,uint32(g)+8)=N
*_i32(a,uint32(g)+4)=L+1
O=N
goto U
V:Q= *_i32(a,uint32(aZ))
*_i32(a,uint32(h)+8)=Q
if Q!=0{a2=Q
goto Z
}
goto W
Y: *_i32(a,uint32(h)+8)=U
*_i32(a,uint32(h)+4)=T+1
V=U
goto aa
aB:Fn24422(m,c,r,X,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
a5=d+4
*_i64(a,uint32(a5)+4)=0
*_i32(a,uint32(a5))=c
i=d+4
a6= *_i32(a,uint32(i))
a7= *_i32(a,uint32(a6))
if a7==0{goto p
}
a8= *_i32(a,uint32(i)+8)
if a8!=0{goto aC
}
aD:Z= *_i32(a,uint32(i)+4)
a9= *_i32(a,uint32(a6)+16)
if uint32(a9)<=uint32(Z){goto p
}
aa=a7+Z<<2
ab=Z
aE:ac= *_i32(a,uint32(aa))
if ac!=0{goto aF
}
ba=ab+1
if a9!=ba{aa=aa+4
ab=ba
goto aE
}
p:bb=0
aG:ad=bb
aH:if ad!=0{P=ad
goto k
}
goto j
ad:bJ=int32(*_u8(a,uint32(X)+442))
if bJ&16!=0{goto aB
}
goto ae
aC:Y= *_i32(a,uint32(a8))
*_i32(a,uint32(i)+8)=Y
if Y!=0{bb=Y
goto aG
}
goto aD
aF: *_i32(a,uint32(i)+8)=ac
*_i32(a,uint32(i)+4)=ab+1
ad=ac
goto aH
A:bf=256
goto B
}
func Fn25484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aJ,S,b,aK,aL,aM,d,aN,aO,aP,aQ,aR,aS,h,aT,T int32
var c,aU,e,aV,f,q,aW,U,aX,i,V,aY,aZ,a0,W,X int32
var a1,r,s,Y,j,k,Z,t,u,aa,ab,a2,ac,v,ad,ae int32
var w,x,af,a3,ag,y,ah,ai,aj,a4,a5,a6,z,A,B,C int32
var ak,al,l,n,am,D,an,E,a7,ao,a8,ap,a9,ba,aq,F int32
var G,ar,as,H,I,at,bb,J,au,K,av,aw,bc,bd,be,ax int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo int32
var g,ay,L,bp,N,az,O,aA,aB,o,aC,P,aD,bq,aE,Q int64
var aF,aG,p,aH,R,aI int64
aJ= *_i32(a,uint32(l0)+1604)
S=l0+1332
b=Fn25565(m,S,104)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if b==0{goto g
}
aL= *_i32(a,uint32(l0)+1552)
aM= *_i32(a,uint32(l0)+1584)
g=0
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)= -1
d=0
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=l2
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+32)=g
*_i32(a,uint32(b)+40)=d
aN=3
*_u8(a,uint32(b)+97)=uint8(aN)
*_i32(a,uint32(b)+93)=50331648
aO=aJ&64|base.B2i32(l2==4)
*_u8(a,uint32(b)+92)=uint8(aO)
*_i32(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)= -4294967296
*_i32(a,uint32(b)+76)=aM
*_i32(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=g
*_i32(a,uint32(b)+60)=aL
*_i32(a,uint32(b)+56)=l1
*_i64(a,uint32(b)+48)=g
*_i32(a,uint32(b)+44)=l3
*_u16(a,uint32(b)+102)=uint16(d)
*_i32(a,uint32(b)+98)=d
ay= *_i64(a,uint32(l0)+1424)
*_i64(a,uint32(b)+32)=ay
*_i64(a,uint32(l0)+1424)=ay+1
aP=int32(*_u8(a,uint32(l0)+1623))
if aP==d{goto h
}
i:L=base.I64_extend_i32_s(l1)
if b!=0{goto j
}
Fn37790(m,9147760,9125151,238,8469999)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
g:return 0
h:aQ=int32(*_u8(a,uint32(b)+96))
aR=aQ|128
*_u8(a,uint32(b)+96)=uint8(aR)
goto i
c:if ax!=0{goto k
}
if l2==4{goto l
}
if l1==0{goto d
}
bm=int32(*_u8(a,uint32(l0)+1623))
if(base.B2i32(bm==0)^l1)&1!=0{goto d
}
bn= *_i32(a,uint32(l0)+1432)
*_i32(a,uint32(l0)+1432)=bn+1
return b
e: *_i32(a,uint32(av))=au
bc= *_i32(a,uint32(l0))
*_i64(a,uint32(bc+K<<3))=aI
bd= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bd+K<<2))=aw
be= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=be+1
ax=0
goto c
b:ax=J
goto c
j:aS= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+28)
if uint32(aS<<4+16)<uint32(int32(13)<<(uint(h)%32)){goto m
}
T= -901
if h!=0{goto n
}
c=4
o:if 31<uint32(c){J=T
goto b
}
bp= *_i64(a,uint32(l0)+16)
aU= *_i32(a,uint32(l0)+12)
e=Fn25567(m,aU,int32(1)<<(uint(c)%32),16)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if e==0{J=T
goto b
}
f=int32(int64(e)+int64(int32(8)<<(uint(c)%32)))
q=int32(int64(f)+int64(int32(4)<<(uint(c)%32)))
aW= *_i32(a,uint32(l0)+24)
if aW!=0{goto p
}
q:a4= *_i32(a,uint32(l0)+12)
a5= *_i32(a,uint32(l0))
Fn25566(m,a4,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l0)+28)=c
*_i32(a,uint32(l0)+8)=q
*_i32(a,uint32(l0)+4)=f
*_i32(a,uint32(l0))=e
z=c
A=f
r:bq= *_i64(a,uint32(l0)+16)
aE=bq^L
Q=33
aF=(int64(uint64(aE)>>(uint(Q)%64))^aE)* -49064778989728563
aG=(int64(uint64(aF)>>(uint(Q)%64))^aF)* -4265267296055464877
B=base.I32_wrap_i64(int64(uint64(int64(uint64(aG)>>(uint(Q)%64))^aG)>>(uint(base.I64_extend_i32_u(64-z))%64)))
C=A+B<<2
ak= *_i32(a,uint32(C))
if ak==0{goto s
}
al= -1
l=1
n=B
am=C
D=ak
an=A
E=b
p=L
t:a7= *_i32(a,uint32(l0))
ao=a7+n<<3
aH= *_i64(a,uint32(ao))
if uint32(D)<uint32(l){goto u
}
if aH!=p{aq=l
F=an
G=E
R=p
goto f
}
J= -501
goto b
m:aT= *_i32(a,uint32(l0)+4)
z=h
A=aT
goto r
n:c=h+1
goto o
p:U= -1
aX= *_i32(a,uint32(l0)+28)
i=0
v:V=i<<2
aY= *_i32(a,uint32(l0)+4)
aZ= *_i32(a,uint32(V+aY))
if aZ!=0{goto w
}
x:aj=i+1
if int32(uint32(aj)>>(uint(aX)%32))==0{i=aj
goto v
}
goto q
w:a0= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(a0+V))
X=1
a1= *_i32(a,uint32(l0))
N= *_i64(a,uint32(a1+i<<3))
az=N^bp
O=33
aA=(int64(uint64(az)>>(uint(O)%64))^az)* -49064778989728563
aB=(int64(uint64(aA)>>(uint(O)%64))^aA)* -4265267296055464877
r=base.I32_wrap_i64(int64(uint64(int64(uint64(aB)>>(uint(O)%64))^aB)>>(uint(base.I64_extend_i32_u(64-c))%64)))
s=f+r<<2
Y= *_i32(a,uint32(s))
if Y==0{ag=X
y=r
ah=s
ai=W
aD=N
goto y
}
j=X
k=r
Z=s
t=Y
u=W
o=N
z:aa=e+k<<3
aC= *_i64(a,uint32(aa))
if uint32(t)<uint32(j){goto A
}
if aC==o{goto B
}
ac=j
v=u
P=o
C:ad=1
ae=ac+ad
w=(k+ad)&int32(int64(U<<(uint(c)%32))^int64(U))
x=f+w<<2
af= *_i32(a,uint32(x))
if af!=0{j=ae
k=w
Z=x
t=af
u=v
o=P
goto z
}
ag=ae
y=w
ah=x
ai=v
aD=P
y: *_i32(a,uint32(ah))=ag
*_i64(a,uint32(e+y<<3))=aD
*_i32(a,uint32(q+y<<2))=ai
goto x
D:Fn37790(m,8437329,9125151,221,8869428)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:goto D
A: *_i32(a,uint32(Z))=j
*_i64(a,uint32(aa))=o
ab=q+k<<2
a2= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=u
ac=t
v=a2
P=aC
goto C
s:au=1
K=B
av=C
aw=b
aI=L
goto e
E:au=as
K=H
av=I
aw=G
aI=R
goto e
f:ar=1
as=aq+ar
H=(n+ar)&int32(int64(al<<(uint(z)%32))^int64(al))
I=F+H<<2
at= *_i32(a,uint32(I))
if at!=0{l=as
n=H
am=I
D=at
an=F
E=G
p=R
goto t
}
goto E
u:a8= *_i32(a,uint32(l0)+8)
ap=a8+n<<2
a9= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=E
*_i32(a,uint32(am))=l
*_i64(a,uint32(ao))=p
ba= *_i32(a,uint32(l0)+4)
aq=D
F=ba
G=a9
R=aH
goto f
k:Fn25566(m,S,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
return 0
l:if l1==0{goto F
}
bg=int32(*_u8(a,uint32(l0)+1623))
if(base.B2i32(bg==0)^l1)&1==0{bh=int32(*_u8(a,uint32(b)+93))
bi=bh|1
*_u8(a,uint32(b)+93)=uint8(bi)
return b
}
F:bj=int32(*_u8(a,uint32(b)+93))
bk=bj|2
*_u8(a,uint32(b)+93)=uint8(bk)
bl= *_i32(a,uint32(l0)+1444)
*_i32(a,uint32(l0)+1444)=bl+1
return b
d:bo= *_i32(a,uint32(l0)+1436)
*_i32(a,uint32(l0)+1436)=bo+1
return b
}
func Fn25737(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var h,c,b,P,d,Q,e,R,f,g,S,T,U,i,V,W int32
var X,Y,j,Z,aa,ab,ac,k,ad,ae,af,ag,l,ah,ai,aj int32
var ak,n,al,am,an,ao,o,ap,aq,ar,as,p,at,au,av,aw int32
var q,ax,ay,az,aA,r,aB,aC,aD,aE,s,aF,aG,aH,aI,t int32
var aJ,aK,aL,aM,u,aN,aO,aP,aQ,v,aR,aS,aT,aU,w,aV int32
var aW,aX,aY,x,aZ,a0,a1,a2,a3,a4 int32
y= *_i32(a,uint32(l0)+uint32(_consts[80]))
z= *_i32(a,uint32(l0)+uint32(_consts[81]))
A= *_i32(a,uint32(l0)+uint32(_consts[82]))
B= *_i32(a,uint32(l0)+uint32(_consts[74]))
C= *_i32(a,uint32(l0)+uint32(_consts[83]))
D= *_i32(a,uint32(l0)+uint32(_consts[84]))
E= *_i32(a,uint32(l0)+uint32(_consts[85]))
F= *_i32(a,uint32(l0)+uint32(_consts[86]))
G= *_i32(a,uint32(l0)+uint32(_consts[87]))
H= *_i32(a,uint32(l0)+uint32(_consts[88]))
I= *_i32(a,uint32(l0)+uint32(_consts[89]))
J= *_i32(a,uint32(l0)+uint32(_consts[18]))
K= *_i32(a,uint32(l0)+uint32(_consts[90]))
L= *_i32(a,uint32(l0)+uint32(_consts[91]))
N= *_i32(a,uint32(l0)+uint32(_consts[73]))
O= *_i32(a,uint32(l1))
h=N^O
c=14
b=1020
P= *_i32(a,uint32(l0+int32(uint32(h)>>(uint(c)%32))&b)+1024)
d=22
Q= *_i32(a,uint32(l0+int32(uint32(h)>>(uint(d)%32))&b))
e=6
R= *_i32(a,uint32(l0+int32(uint32(h)>>(uint(e)%32))&b)+2048)
f=255
g=2
S= *_i32(a,uint32(l0+h&f<<(uint(g)%32))+3072)
T= *_i32(a,uint32(l0)+uint32(_consts[92]))
U= *_i32(a,uint32(l2))
i=P+Q^R+S^(T^U)
V= *_i32(a,uint32(l0+int32(uint32(i)>>(uint(c)%32))&b)+1024)
W= *_i32(a,uint32(l0+int32(uint32(i)>>(uint(d)%32))&b))
X= *_i32(a,uint32(l0+int32(uint32(i)>>(uint(e)%32))&b)+2048)
Y= *_i32(a,uint32(l0+i&f<<(uint(g)%32))+3072)
j=L^(V+W^X+Y)^h
Z= *_i32(a,uint32(l0+int32(uint32(j)>>(uint(c)%32))&b)+1024)
aa= *_i32(a,uint32(l0+int32(uint32(j)>>(uint(d)%32))&b))
ab= *_i32(a,uint32(l0+int32(uint32(j)>>(uint(e)%32))&b)+2048)
ac= *_i32(a,uint32(l0+j&f<<(uint(g)%32))+3072)
k=K^(Z+aa^ab+ac)^i
ad= *_i32(a,uint32(l0+int32(uint32(k)>>(uint(c)%32))&b)+1024)
ae= *_i32(a,uint32(l0+int32(uint32(k)>>(uint(d)%32))&b))
af= *_i32(a,uint32(l0+int32(uint32(k)>>(uint(e)%32))&b)+2048)
ag= *_i32(a,uint32(l0+k&f<<(uint(g)%32))+3072)
l=J^(ad+ae^af+ag)^j
ah= *_i32(a,uint32(l0+int32(uint32(l)>>(uint(c)%32))&b)+1024)
ai= *_i32(a,uint32(l0+int32(uint32(l)>>(uint(d)%32))&b))
aj= *_i32(a,uint32(l0+int32(uint32(l)>>(uint(e)%32))&b)+2048)
ak= *_i32(a,uint32(l0+l&f<<(uint(g)%32))+3072)
n=I^(ah+ai^aj+ak)^k
al= *_i32(a,uint32(l0+int32(uint32(n)>>(uint(c)%32))&b)+1024)
am= *_i32(a,uint32(l0+int32(uint32(n)>>(uint(d)%32))&b))
an= *_i32(a,uint32(l0+int32(uint32(n)>>(uint(e)%32))&b)+2048)
ao= *_i32(a,uint32(l0+n&f<<(uint(g)%32))+3072)
o=H^(al+am^an+ao)^l
ap= *_i32(a,uint32(l0+int32(uint32(o)>>(uint(c)%32))&b)+1024)
aq= *_i32(a,uint32(l0+int32(uint32(o)>>(uint(d)%32))&b))
ar= *_i32(a,uint32(l0+int32(uint32(o)>>(uint(e)%32))&b)+2048)
as= *_i32(a,uint32(l0+o&f<<(uint(g)%32))+3072)
p=G^(ap+aq^ar+as)^n
at= *_i32(a,uint32(l0+int32(uint32(p)>>(uint(c)%32))&b)+1024)
au= *_i32(a,uint32(l0+int32(uint32(p)>>(uint(d)%32))&b))
av= *_i32(a,uint32(l0+int32(uint32(p)>>(uint(e)%32))&b)+2048)
aw= *_i32(a,uint32(l0+p&f<<(uint(g)%32))+3072)
q=F^(at+au^av+aw)^o
ax= *_i32(a,uint32(l0+int32(uint32(q)>>(uint(c)%32))&b)+1024)
ay= *_i32(a,uint32(l0+int32(uint32(q)>>(uint(d)%32))&b))
az= *_i32(a,uint32(l0+int32(uint32(q)>>(uint(e)%32))&b)+2048)
aA= *_i32(a,uint32(l0+q&f<<(uint(g)%32))+3072)
r=E^(ax+ay^az+aA)^p
aB= *_i32(a,uint32(l0+int32(uint32(r)>>(uint(c)%32))&b)+1024)
aC= *_i32(a,uint32(l0+int32(uint32(r)>>(uint(d)%32))&b))
aD= *_i32(a,uint32(l0+int32(uint32(r)>>(uint(e)%32))&b)+2048)
aE= *_i32(a,uint32(l0+r&f<<(uint(g)%32))+3072)
s=D^(aB+aC^aD+aE)^q
aF= *_i32(a,uint32(l0+int32(uint32(s)>>(uint(c)%32))&b)+1024)
aG= *_i32(a,uint32(l0+int32(uint32(s)>>(uint(d)%32))&b))
aH= *_i32(a,uint32(l0+int32(uint32(s)>>(uint(e)%32))&b)+2048)
aI= *_i32(a,uint32(l0+s&f<<(uint(g)%32))+3072)
t=C^(aF+aG^aH+aI)^r
aJ= *_i32(a,uint32(l0+int32(uint32(t)>>(uint(c)%32))&b)+1024)
aK= *_i32(a,uint32(l0+int32(uint32(t)>>(uint(d)%32))&b))
aL= *_i32(a,uint32(l0+int32(uint32(t)>>(uint(e)%32))&b)+2048)
aM= *_i32(a,uint32(l0+t&f<<(uint(g)%32))+3072)
u=B^(aJ+aK^aL+aM)^s
aN= *_i32(a,uint32(l0+int32(uint32(u)>>(uint(c)%32))&b)+1024)
aO= *_i32(a,uint32(l0+int32(uint32(u)>>(uint(d)%32))&b))
aP= *_i32(a,uint32(l0+int32(uint32(u)>>(uint(e)%32))&b)+2048)
aQ= *_i32(a,uint32(l0+u&f<<(uint(g)%32))+3072)
v=A^(aN+aO^aP+aQ)^t
aR= *_i32(a,uint32(l0+int32(uint32(v)>>(uint(c)%32))&b)+1024)
aS= *_i32(a,uint32(l0+int32(uint32(v)>>(uint(d)%32))&b))
aT= *_i32(a,uint32(l0+int32(uint32(v)>>(uint(e)%32))&b)+2048)
aU= *_i32(a,uint32(l0+v&f<<(uint(g)%32))+3072)
w=z^(aR+aS^aT+aU)^u
aV= *_i32(a,uint32(l0+int32(uint32(w)>>(uint(c)%32))&b)+1024)
aW= *_i32(a,uint32(l0+int32(uint32(w)>>(uint(d)%32))&b))
aX= *_i32(a,uint32(l0+int32(uint32(w)>>(uint(e)%32))&b)+2048)
aY= *_i32(a,uint32(l0+w&f<<(uint(g)%32))+3072)
x=y^(aV+aW^aX+aY)^v
aZ= *_i32(a,uint32(l0+x&f<<(uint(g)%32))+3072)
a0= *_i32(a,uint32(l0+int32(uint32(x)>>(uint(e)%32))&b)+2048)
a1= *_i32(a,uint32(l0+int32(uint32(x)>>(uint(c)%32))&b)+1024)
a2= *_i32(a,uint32(l0+int32(uint32(x)>>(uint(d)%32))&b))
a3= *_i32(a,uint32(l0)+uint32(_consts[93]))
a4= *_i32(a,uint32(l0)+uint32(_consts[94]))
*_i32(a,uint32(l1))=a4^x
*_i32(a,uint32(l2))=a3^(aZ+(a0^(a1+a2)))^w
return
}
func Fn26779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ar,as,at,n,c,au,d,av,G,aw,H,ax,I,ay,az,e int32
var b,f,J,K,L,aA,N,g,aB,O,o,P,aC,aD,aE,aF int32
var aG,Q,aH,aI,R,p,aJ,aK,S,aL,T,h,q,aM,aN,U int32
var V,r,W,s,t,X,Y,u,v,Z,aO,aa,aP,ab,ac,ad int32
var i,ae,j,af,ag,ah,ai,k,w,aQ,x,y,z,aj,A,B int32
var l,C,aR,aS,aT,aU,ak,al,am,an,D,ao,E,ap,F,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,aq,a8,a9 int32
ar=m.G0
as=m.G4
if ar-as<65536{goto k
}
at=m.G0
m.G0=at-32
n=l1+l2*1336
c= *_i32(a,uint32(n+44))
au= *_i32(a,uint32(l1)+4048)
d= *_i32(a,uint32(au))
if l2!=0{goto l
}
G=d+2
m:aw= *_i32(a,uint32(n+28))
H=d+base.B2i32(l2!=0)
ax=int32(*_u8(a,uint32(H)+130))
I=5
if l2!=0{e=I
goto d
}
ay=int32(*_u8(a,uint32(d)+79))
if ay==0{e=I
goto d
}
az=int32(*_u8(a,uint32(d)+78))
e=az
d:b=(c*l4+l3)<<2+aw
f=n+16
J=0
K=base.B2i32(ax!=J)
L=int32(*_u8(a,uint32(G)))
aA=int32(*_i8(a,uint32(H)+76))
N=aA*3
g= *_i32(a,uint32(l0)+uint32(_consts[95]))
if l2==J{goto e
}
aB=int32(*_u8(a,uint32(d)+3))
if aB!=13{goto e
}
O=l2-1
o=O&255
P=l1+o
aC=int32(*_u8(a,uint32(P)+uint32(_consts[96])))
if aC==0{goto n
}
T=l5<<2
h= *_i32(a,uint32(T)+uint32(_consts[97]))
q= *_i32(a,uint32(T)+uint32(_consts[98]))
aM= *_i32(a,uint32(l1)+uint32(_consts[91]))
aN=int32(*_u8(a,uint32(aM)+140))
if aN&8!=0{goto o
}
X=0
if X<h{goto p
}
Y=X
q:u=Y
v=b
r:if u==0{goto f
}
if q!=0{goto s
}
t:u=u-1
v=v+c
goto r
k:base.Wasm_trap_unreachable()
for{}
g:a9=m.G0
m.G0=a9+32
return
l:av=int32(*_u8(a,uint32(d)+3))
G=av+24793744
goto m
e:a4=int32(*_u8(a,uint32(g)+28))
a5=int32(*_u8(a,uint32(g)+61))
a6=int32(*_u8(a,uint32(f)+116))
a7=int32(*_u8(a,uint32(f)+117))
aq=255
Fn26774(m,l1,a4,a5,a6,a7,l5,L&aq,N,K,e&aq,b,c,b,c,l3,l4,l2)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto g
b:Z=0
aO= *_i32(a,uint32(l1)+4048)
aa= *_i32(a,uint32(aO))
aP= *_i32(a,uint32(l1)+uint32(_consts[99]))
if aP==Z{goto u
}
v:ak=int32(*_i8(a,uint32(aa)+80))
al=l2&255
if al==1{goto w
}
an=ak+1
D=an*11>>5*-3+an
x:if D!=0{goto y
}
F=0
z:aV= *_i32(a,uint32(l1)+uint32(_consts[91]))
aW=int32(*_u8(a,uint32(aV)+140))
if aW&8!=0{goto A
}
a1=base.I32_rem_u_s(l5,int32(19))
a2= *_i32(a,uint32(a1<<2)+uint32(_consts[100]))
m.T0[a2].(func(*base.Module,int32,int32,int32,int32))(m,l1+8924,b,c,F)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
h:goto g
n:aD=int32(*_u8(a,uint32(g)+28))
aE=int32(*_u8(a,uint32(g)+61))
aF=int32(*_u8(a,uint32(f)+116))
aG=int32(*_u8(a,uint32(f)+117))
Q=255
Fn26774(m,l1,aD,aE,aF,aG,l5,L&Q,N,K,e&Q,b,c,b,c,l3,l4,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(l1)+uint32(_consts[101])))
if aI!=1{goto b
}
R=O&255
p= *_i32(a,uint32(l5<<2)+uint32(_consts[102]))
aJ= *_i32(a,uint32(l1)+uint32(_consts[91]))
aK=int32(*_u8(a,uint32(aJ)+140))
if aK&8!=0{goto B
}
if p==0{goto c
}
base.MemoryCopy(m,l1+R<<6+10976,b,p)
c:aL=1
*_u8(a,uint32(P)+uint32(_consts[96]))=uint8(aL)
goto b
a:return
B:S=p<<1
if S==0{goto c
}
base.MemoryCopy(m,l1+R<<6+10976,b<<1,S)
goto c
f:goto b
o:U=0
if U<h{goto C
}
V=U
D:r=1
W=q<<(uint(r)%32)
s=V
t=b<<(uint(r)%32)
E:if s==0{goto f
}
if W!=0{goto F
}
G:s=s-1
t=t+c<<(uint(r)%32)
goto E
C:V=h
goto D
F:base.MemoryCopy(m,t,l1+o<<6+10976,W)
goto G
p:Y=h
goto q
s:base.MemoryCopy(m,v,l1+o<<6+10976,q)
goto t
u:ab=l1+6876
ac=l5<<2
ad= *_i32(a,uint32(ac)+uint32(_consts[97]))
i= *_i32(a,uint32(l1)+uint32(_consts[103]))
ae=ad-i
j= *_i32(a,uint32(ac)+uint32(_consts[98]))
af= *_i32(a,uint32(l1)+uint32(_consts[104]))
ag=j-af
if ag<=0{goto i
}
ah=0
if ah<i{goto H
}
ai=ah
I:k=ab+af<<1
w=Z
J:if w==ai{goto K
}
aQ=int32(*_u16(a,uint32(k-2)))
x=ag
y=k
L:if x!=0{goto M
}
k=k- -64
w=w+1
goto J
i:if ae<=0{goto j
}
z=0
if z<j{goto N
}
aj=z
O:A=i<<6+l1+6812
B=z
P:if B==ae{goto Q
}
l=A
C=aj
R:if C!=0{goto S
}
A=A- -64
B=B+1
goto P
H:ai=i
goto I
K: *_i32(a,uint32(l1)+uint32(_consts[104]))=j
goto i
M: *_u16(a,uint32(y))=uint16(aQ)
x=x-1
y=y+2
goto L
j:aS=base.I32_rem_u_s(l5,int32(19))
aT= *_i32(a,uint32(aS<<2)+uint32(_consts[105]))
m.T0[aT].(func(*base.Module,int32,int32))(m,ab,l1+8924)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l1)+uint32(_consts[99]))=1
goto v
N:aj=j
goto O
Q: *_i32(a,uint32(l1)+uint32(_consts[103]))=ad
goto j
S:aR=int32(*_u16(a,uint32(l)))
*_u16(a,uint32(l- -64))=uint16(aR)
l=l+2
C=C-1
goto R
w:am=11
D=(ak*am+am)>>5
goto x
y:ao=int32(*_u8(a,uint32(aa)+81))
if al==1{goto T
}
E=ao&15
U:if D==2{goto V
}
ap=E^ -1
W:F=ap
goto z
T:E=int32(uint32(ao)>>4)
goto U
V:ap=E+1
goto W
A:aX= *_i32(a,uint32(l1)+uint32(_consts[106]))
aY=base.I32_rem_u_s(l5,int32(19))
aZ= *_i32(a,uint32(aY<<2)+uint32(_consts[107]))
m.T0[aZ].(func(*base.Module,int32,int32,int32,int32,int32))(m,l1+8924,b<<1,c,F,aX)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto h
goto h
}
func Fn29354(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var E,bu,u,F,G,f,g,h,ao,bv,H,bw,I,J,K,bx float64
var v,by,bz,bA,ap,aq,ar,bB,bC,i,L,bD,bE,bF,bG,bH float64
var N,as,O,at,j,au,av,aw,ax,ay,b,P,Q,R,S,bI float64
var bJ float64
var T,bK,bL,bM,bN,bO,az,aA,bP,bQ,aB,U,aC,bR,aD,bS int32
var aE,bT,bU,bV,bW,aF,bX,aG,V,bY,bZ,b0,b1,k,aH,aI int32
var b2,aJ,b3,b4,b5,b6,W,aK,b7,aL,b8,aM,b9,ca,cb,cc int32
var aN,cd,aO,X,ce,cf,cg,ch,l,aP,aQ,ci,aR,cj,ck,cl int32
var cm,cn,co,w,x,cp,cq,aS,y,n,cr,aT,cs,ct,cu,cv int32
var cw,aU,cx,cy,aV,Y,cz,cA,cB,o,aW,aX,cC,aY,cD,cE int32
var cF,aZ,c,a0,a1,cG,cH,cI,Z,cJ,cK,cL,cM,aa,cN,a2 int32
var cO,ab,cP,cQ,p,q,cR,cS,a3,z,r,a4,a5,a6,a7,d int32
var A,a8,a9,s,cT,ba,bb,cU,bc,ac,bd,be,t,cV,bf,B int32
var cW,bg,ad,bh,ae,af,ag,ah,ai,cX,cY,bi,bj,aj,bk,bl int32
var bm,cZ,C,c0,ak,bn,bo int32
var D,c1,bp,bq,c2,e,br,bs,c3,c4,bt,c5,c6,c7,al,am int64
var c8,an,c9 int64
E=float64(0)
T= *_i32(a,uint32(l0)+uint32(_consts[108]))
*_i32(a,uint32(l1)+uint32(_consts[109]))=T
switch l5-1{case 0:goto n
case 1:goto o
case 2:goto p
default:x=T
}
h:cp= *_i32(a,uint32(l0)+uint32(_consts[122]))
if cp==0{A=x
goto i
}
cq= *_i32(a,uint32(l0)+uint32(_consts[123]))
if cq!=0{A=x
goto i
}
aS=1
y= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(l0)+uint32(_consts[111])))
cr=int32(*_u8(a,uint32(y+n)+256))
aT= *_i32(a,uint32(y+n<<2)+1008)
cs= *_i32(a,uint32(l0)+uint32(_consts[116]))
ct= *_i32(a,uint32(l0)+uint32(_consts[124]))
cu= *_i32(a,uint32(l1)+uint32(_consts[125]))
cv= *_i32(a,uint32(l0)+uint32(_consts[115]))
cw=int32(*_u8(a,uint32(l0)+uint32(_consts[112])))
aU= *_i32(a,uint32(y)+uint32(_consts[113]))
cx= *_i32(a,uint32(l0)+uint32(_consts[114]))
cy= *_i32(a,uint32(cx)+72)
aV= *_i32(a,uint32(l0)+uint32(_consts[117]))
if uint32(aS)<uint32(aV){o=aS
goto c
}
Y=0
if aV!=0{o=Y
goto c
}
cz=int32(*_u8(a,uint32(l0)+uint32(_consts[118])))
if cz!=0{o=Y
goto c
}
cA= *_i32(a,uint32(y)+uint32(_consts[119]))
if cA==0{o=Y
goto c
}
cB=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
o=base.B2i32(cB!=1)
c:aW=6
if aW<=aT{goto q
}
aX=aT
r:cC=base.I32_div_s(aU,int32(100))
if 1599<aU{goto s
}
aY=cC
t:cD= *_i32(a,uint32(l0)+uint32(_consts[121]))
cE=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
cF=Fn29522(m,cy,cr&255,cu+cv+ct,cD,cE)
a=m.M
D=base.I64_extend_i32_s(cF)
if cw==0{e=D
goto f
}
if cs!=0{e=D
goto f
}
if o==0{e=D
goto f
}
aZ=2
c1=int64(*_i32(a,uint32(aX<<(uint(aZ)%32))+uint32(_consts[126])))
bp=7
bq=c1*D>>(uint(bp)%64)
c2=int64(*_i32(a,uint32(aY<<(uint(aZ)%32))+uint32(_consts[127])))
e=bq*c2>>(uint(bp)%64)+bq
f:br=2147483647
if br<=e{goto u
}
bs=e
v:if e<=0{goto w
}
c=base.I32_wrap_i64(bs)
x:a0= *_i32(a,uint32(l0))
a1=0
if 95<n{Z=a1
goto j
}
cG= *_i32(a,uint32(a0)+uint32(_consts[128]))
if cG==0{Z=a1
goto j
}
cH= *_i32(a,uint32(a0)+uint32(_consts[129]))
cI=int32(*_u8(a,uint32(cH+n*80)))
Z=cI
j:if Z==0{d=c
goto b
}
cJ=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
if cJ!=8{d=c
goto b
}
cK=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
if cK!=0{d=c
goto b
}
bu= *_f64(a,uint32(l1)+uint32(_consts[132]))
if base.F64_eq(bu,float64(0))!=0{d=c
goto b
}
cL=int32(*_u8(a,uint32(l4)+uint32(_consts[133])))
cM=int32(*_u8(a,uint32(l4)+uint32(_consts[134])))
aa= *_i32(a,uint32(l0))
cN=int32(*_u8(a,uint32(aa)+uint32(_consts[135])))
a2=int32(1)<<(uint(cN)%32)
cO= *_i32(a,uint32(aa)+uint32(_consts[129]))
ab=cO+n*80
cP= *_i32(a,uint32(ab)+48)
cQ= *_i32(a,uint32(ab)+4)
p=l2
u=E
F=E
G=E
y:if p<l2+cM{goto z
}
if base.F64_eq(u,float64(0))!=0{d=c
goto b
}
bx= *_f64(a,uint32(l1)+uint32(_consts[132]))
v=base.F64_div(base.F64_sub(G,F),u)
al=base.I64_reinterpret_f64(v)
r=base.I32_wrap_i64(int64(uint64(al)>>52))&2047
if uint32(r-969)<63{goto A
}
if uint32(r)<969{goto B
}
if uint32(r)<1033{a4=0
goto k
}
if al== -4503599627370496{goto C
}
if r==2047{goto D
}
if al<0{goto E
}
bz=Fn37871(m,0)
a=m.M
b=bz
a:a6=base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(b,bx),base.F64_convert_i32_s(c)))
if a6<=1{goto F
}
a7=a6
G:d=a7
b: *_i32(a,uint32(l1)+uint32(_consts[109]))=d
A=d
i:a8= *_i32(a,uint32(l0)+uint32(_consts[121]))
if 11<uint32(a8){C=A
goto l
}
if int32(1)<<(uint(a8)%32)&3074==0{C=A
goto l
}
a9=4
s=base.I32_div_s(l2,a9)
cT= *_i32(a,uint32(l0)+uint32(_consts[136]))
ba=3
bb=base.I32_div_s(cT+ba,a9)
cU=int32(*_u8(a,uint32(l4)+uint32(_consts[134])))
bc=s+int32(uint32(cU+ba)>>2)
if bb<bc{goto H
}
ac=bc
I:if ac<s{goto J
}
bd=ac
K:be=4
t=base.I32_div_s(l3,be)
cV= *_i32(a,uint32(l0)+uint32(_consts[137]))
bf=3
B=base.I32_div_s(cV+bf,be)
cW=int32(*_u8(a,uint32(l4)+uint32(_consts[133])))
bg=t+int32(uint32(cW+bf)>>2)
if B<bg{goto L
}
ad=bg
M:if ad<t{goto N
}
bh=ad
O:ae=3
af=B*s<<(uint(ae)%32)+t<<(uint(ae)%32)
ag=s
P=float64(1)
Q=float64(0)
P:if ag!=bd{goto Q
}
cY= *_i32(a,uint32(l1)+uint32(_consts[109]))
bJ=Fn37887(m,P,base.F64_div(float64(1),Q))
a=m.M
bi=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cY),bJ),float64(0.5)))
bj=0
if bj<bi{goto R
}
aj=bj
S: *_i32(a,uint32(l1)+uint32(_consts[109]))=aj
bk=1
bl=int32(uint32(aj)>>6)
if uint32(bl)<=uint32(bk){goto T
}
bm=bl
U: *_i32(a,uint32(l1)+uint32(_consts[148]))=bm
cZ= *_i32(a,uint32(l1)+uint32(_consts[109]))
C=cZ
l:c0=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
if c0==2{goto V
}
ak=C
W:bn=1
if ak<=bn{goto X
}
bo=ak
Y: *_i32(a,uint32(l1)+uint32(_consts[109]))=bo
return
g: *_i32(a,uint32(l1)+uint32(_consts[109]))=w
x=w
goto h
p:cm=int32(*_u16(a,uint32(l6)+155))
if uint32(cm&7-3)<4294967294{x=T
goto h
}
cn= *_i32(a,uint32(l0)+uint32(_consts[149]))
co= *_i32(a,uint32(cn)+36)
w=co
goto g
o:b6=int32(*_u16(a,uint32(l6)+155))
W= *_i32(a,uint32(l0))
aK=int32(*_u8(a,uint32(l0)+uint32(_consts[111])))
b7=int32(*_u8(a,uint32(W+aK)+256))
aL= *_i32(a,uint32(W+aK<<2)+1008)
b8=int32(*_u8(a,uint32(l0)+uint32(_consts[112])))
aM= *_i32(a,uint32(W)+uint32(_consts[113]))
b9= *_i32(a,uint32(l0)+uint32(_consts[114]))
ca= *_i32(a,uint32(b9)+72)
cb= *_i32(a,uint32(l0)+uint32(_consts[115]))
cc=Fn27030(m,l0+253536,b6&7,cb)
a=m.M
aN=1
cd= *_i32(a,uint32(l0)+uint32(_consts[116]))
aO= *_i32(a,uint32(l0)+uint32(_consts[117]))
if uint32(aN)<uint32(aO){l=aN
goto d
}
X=0
if aO!=0{l=X
goto d
}
ce=int32(*_u8(a,uint32(l0)+uint32(_consts[118])))
if ce!=0{l=X
goto d
}
cf= *_i32(a,uint32(l0))
cg= *_i32(a,uint32(cf)+uint32(_consts[119]))
if cg==0{l=X
goto d
}
ch=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
l=base.B2i32(ch!=1)
d:aP=6
if aP<=aL{goto Z
}
aQ=aL
aa:ci=base.I32_div_s(aM,int32(100))
if 1599<aM{goto ab
}
aR=ci
ac:cj= *_i32(a,uint32(l0)+uint32(_consts[121]))
ck=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
cl=Fn29523(m,cc,ca,b7,aQ,aR,b8,cd,l,cj,ck)
a=m.M
w=cl
goto g
n:bK= *_i32(a,uint32(l0)+uint32(_consts[110]))
if bK==0{goto ad
}
if uint32(l4)<=6{goto ae
}
bN=Fn27436(m,l0,l1,l4)
a=m.M
bO=m.ExcPending
if bO!=0{goto af
}
az=bN
ag:aA=az&7
bP=int32(*_u16(a,uint32(l6)+155))
bQ=aA|bP&65528
*_u16(a,uint32(l6)+155)=uint16(bQ)
aB=aA
ah:U= *_i32(a,uint32(l0))
aC=int32(*_u8(a,uint32(l0)+uint32(_consts[111])))
bR=int32(*_u8(a,uint32(U+aC)+256))
aD= *_i32(a,uint32(U+aC<<2)+1008)
bS=int32(*_u8(a,uint32(l0)+uint32(_consts[112])))
aE= *_i32(a,uint32(U)+uint32(_consts[113]))
bT= *_i32(a,uint32(l0)+uint32(_consts[114]))
bU= *_i32(a,uint32(bT)+72)
bV= *_i32(a,uint32(l0)+uint32(_consts[115]))
bW=Fn27030(m,l0+253536,aB,bV)
a=m.M
aF=1
bX= *_i32(a,uint32(l0)+uint32(_consts[116]))
aG= *_i32(a,uint32(l0)+uint32(_consts[117]))
if uint32(aF)<uint32(aG){k=aF
goto e
}
V=0
if aG!=0{k=V
goto e
}
bY=int32(*_u8(a,uint32(l0)+uint32(_consts[118])))
if bY!=0{k=V
goto e
}
bZ= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(bZ)+uint32(_consts[119]))
if b0==0{k=V
goto e
}
b1=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
k=base.B2i32(b1!=1)
e:aH=6
if aH<=aD{goto ai
}
aI=aD
aj:b2=base.I32_div_s(aE,int32(100))
if 1599<aE{goto ak
}
aJ=b2
al:b3= *_i32(a,uint32(l0)+uint32(_consts[121]))
b4=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
b5=Fn29523(m,bW,bU,bR,aI,aJ,bS,bX,k,b3,b4)
a=m.M
w=b5
goto g
ad:bL=int32(*_u16(a,uint32(l6)+155))
aB=bL&7
goto ah
ae:bM= *_i32(a,uint32(l1)+uint32(_consts[150]))
az=bM
goto ag
af:return
ai:aI=aH
goto aj
ak:aJ=15
goto al
Z:aQ=aP
goto aa
ab:aR=15
goto ac
q:aX=aW
goto r
s:aY=15
goto t
u:bs=br
goto v
w:c=1
goto x
z:q=l3
f=u
g=F
h=G
am:if l3+cL<=q{goto an
}
cR= *_i32(a,uint32(l0)+uint32(_consts[136]))
if cR<=p{I=f
J=g
K=h
goto m
}
cS= *_i32(a,uint32(l0)+uint32(_consts[137]))
if cS<=q{I=f
J=g
K=h
goto m
}
a3=int32(*_u8(a,uint32(aa)+uint32(_consts[135])))
z=cQ+(p>>(uint(a3)%32)*cP+q>>(uint(a3)%32))*200
c3= *_i64(a,uint32(z)+8)
c4= *_i64(a,uint32(z)+24)
bt=7
ao=base.F64_convert_i64_s(c4<<(uint(bt)%64))
bv=Fn37880(m,ao)
a=m.M
H=base.F64_convert_i64_s(c3)
c5= *_i64(a,uint32(z)+72)
c6= *_i64(a,uint32(z)+64)
c7=int64(*_i32(a,uint32(ab)+68))
bw=Fn37880(m,base.F64_add(base.F64_mul(ao,float64(3)),base.F64_convert_i64_s(c5<<(uint(bt)%64)+(c6*c7+256)>>9)))
a=m.M
I=base.F64_add(f,H)
J=base.F64_add(base.F64_mul(bw,H),g)
K=base.F64_add(base.F64_mul(bv,H),h)
m:q=int32(int64(q)+int64(a2))
f=I
g=J
h=K
goto am
an:p=int32(int64(p)+int64(a2))
u=f
F=g
G=h
goto y
k:bA= *(*float64)(unsafe.Add(a,_consts[138]))
ap= *(*float64)(unsafe.Add(a,_consts[139]))
aq=base.F64_add(base.F64_mul(v,bA),ap)
ar=base.F64_sub(aq,ap)
bB= *(*float64)(unsafe.Add(a,_consts[140]))
bC= *(*float64)(unsafe.Add(a,_consts[141]))
i=base.F64_add(base.F64_mul(ar,bB),base.F64_add(base.F64_mul(ar,bC),v))
L=base.F64_mul(i,i)
bD= *(*float64)(unsafe.Add(a,_consts[142]))
bE= *(*float64)(unsafe.Add(a,_consts[143]))
bF= *(*float64)(unsafe.Add(a,_consts[144]))
bG= *(*float64)(unsafe.Add(a,_consts[145]))
am=base.I64_reinterpret_f64(aq)
a5=base.I32_wrap_i64(am)<<4&2032
bH= *_f64(a,uint32(a5)+uint32(_consts[146]))
N=base.F64_add(base.F64_mul(base.F64_mul(L,L),base.F64_add(base.F64_mul(i,bD),bE)),base.F64_add(base.F64_mul(L,base.F64_add(base.F64_mul(i,bF),bG)),base.F64_add(bH,i)))
c8= *_i64(a,uint32(a5)+uint32(_consts[147]))
an=c8+am<<45
if a4==0{goto ao
}
ay=base.F64_reinterpret_i64(an)
b=base.F64_add(base.F64_mul(ay,N),ay)
goto a
A:a4=r
goto k
B:b=float64(1)
goto a
C:b=float64(0)
goto a
D:b=base.F64_add(v,float64(1))
goto a
E:by=Fn37870(m,0)
a=m.M
b=by
goto a
ao:if am&2147483648==0{goto ap
}
O=base.F64_reinterpret_i64(an+4602678819172646912)
at=base.F64_mul(O,N)
j=base.F64_add(at,O)
if base.F64_lt(j,float64(1))!=0{goto aq
}
aw=j
ar:ax=base.F64_mul(aw,float64(2.2250738585072014e-308))
as:b=ax
goto a
ap:as=base.F64_reinterpret_i64(an-4544132024016830464)
ax=base.F64_mul(base.F64_add(base.F64_mul(as,N),as),float64(5.486124068793689e+303))
goto as
aq:au=float64(1)
av=base.F64_add(j,au)
aw=base.F64_add(base.F64_add(av,base.F64_add(base.F64_add(at,base.F64_sub(O,j)),base.F64_add(j,base.F64_sub(au,av)))),float64(-1))
goto ar
F:a7=1
goto G
H:ac=bb
goto I
J:bd=s
goto K
L:ad=B
goto M
N:bh=t
goto O
Q:ah=t-bh
ai=af
R=P
S=Q
at:if ah==0{af=af+B<<(uint(ae)%32)
ag=ag+1
P=R
Q=S
goto P
}
cX= *_i32(a,uint32(l0)+uint32(_consts[151]))
bI= *_f64(a,uint32(cX+ai))
ah=ah+1
ai=ai+8
R=base.F64_mul(R,bI)
S=base.F64_add(S,float64(1))
goto at
R:aj=bi
goto S
T:bm=bk
goto U
V:c9=int64(*_i32(a,uint32(l1)+uint32(_consts[152])))
ak=base.I32_wrap_i64(int64(uint64(c9*base.I64_extend_i32_s(C))>>7))
goto W
X:bo=bn
goto Y
}
func Fn29577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var bX,b,bY,bZ,p,q,W,z,A,X,B,C,b0,b1,D,b2 int32
var b3,E,Y,Z,aa,ab,F,b4,ac,b5,ad,G,ae,af,b6,g int32
var r,b7,b8,b9,ca,ag,cb,cc,cd,ah,ai,aj,ce,cf,ak,al int32
var am,an,cg,ch,ao,ci,cj,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,aC,aD,ck,h,i,f,cl,aE,cm,cn,aF,co int32
var cp,aG,cq,cr,aH,cs,ct,aI,cu,cv,aJ,cw,cx,aK,s,cy int32
var aL,cz,aM,cA,aN,cB,aO,H,cC,aP,cD,aQ,cE,aR,cF,cG int32
var aS,cH,cI,aT,cJ,cK,cL,t,aU,cM,cN,aV,aW,aX,aY,aZ int32
var a0,a1,a2,cO,cP,a3,cQ,cR,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,c,d,bf,I,J,cS,cT,u,cU,cV,bg,bh,K int32
var cW,cX,bi,L,N,bj,O,bk,bl,bm,k,cY,bn,cZ,bo,bp int32
var bq,br,bs,bt,bu,bv,bw,P,l,c0,c1,c2,c3,e,j,bx int32
var by,bz,c4,bA,c5,bB,Q,R,bC,c6,n,c7,bD,bE,c8,bF int32
var c9,da,bG,bH,db,dc,dd,S,v,de,o,df,dg,dh,di,dj int32
var bI,dk,dl,dm,bJ,bK,bL,dn,do,bM,bN,bO,bP,bQ,bR,bS int32
var bT,T,U,w,dp,dq,V,dr,bU,ds,dt,du,dv,dw,dx,dy int32
var dz,dA,dB,bV int32
var x,y,bW int64
bX=m.G0
b=bX-32
m.G0=b
bY=int32(*_u8(a,uint32(l0)+uint32(_consts[153])))
if bY==0{goto c
}
bZ=int32(*_u8(a,uint32(l0+l3<<2)+uint32(_consts[163])))
if bZ&32==0{goto c
}
x=0
*_i64(a,uint32(l4)+24)=x
*_i64(a,uint32(l4)+16)=x
*_i64(a,uint32(l4)+8)=x
*_i64(a,uint32(l4))=x
p=0
h:if p!=256{q=p+l5
y=0
*_i64(a,uint32(q)+24)=y
*_i64(a,uint32(q)+16)=y
*_i64(a,uint32(q)+8)=y
*_i64(a,uint32(q))=y
p=p+32
goto h
}
d:m.G0=b+32
return
c:W=0
z= *_i32(a,uint32(l1)+4056)
A= *_i32(a,uint32(l1)+4060)
X=int32(*_u8(a,uint32(l1)+4053))
B=int32(*_u8(a,uint32(l1)+4052))
if X&B&1!=0{goto i
}
if(B|X)&255==0{G=W
goto e
}
if B&1!=0{goto j
}
F=z
k:b4=int32(*_u8(a,uint32(F)+155))
if b4&128!=0{G=W
goto e
}
ac=0
b5=int32(*_i8(a,uint32(F)+16))
if b5<=ac{goto l
}
ad=ac
m:G=ad
e:ae=G
n:af=l2+ae<<3
b6= *_i32(a,uint32(af)+uint32(_consts[154]))
*_i32(a,uint32(l4))=b6
g= *_i32(a,uint32(af)+uint32(_consts[155]))
r=4
o:if r==32{goto p
}
*_i32(a,uint32(r+l4))=g
r=r+4
goto o
i:C=0
b0=int32(*_u8(a,uint32(A)+155))
if b0&128==C{goto q
}
D=C
r:b2=int32(*_u8(a,uint32(z)+155))
if b2&128==0{goto s
}
E=C
t:Y=1
Z=(E|D)&Y
if D&Y!=0{goto u
}
aa=Z
v:if E!=0{goto w
}
ab=Z
x:ae=ab
goto n
q:b1=int32(*_i8(a,uint32(A)+16))
D=base.B2i32(b1<=0)
goto r
s:b3=int32(*_i8(a,uint32(z)+16))
E=base.B2i32(b3<=0)
goto t
u:aa=3
goto v
w:ab=aa
goto x
j:F=A
goto k
l:ad=2
goto m
y:bV=512
*_i32(a,uint32(l5)+188)=bV
*_i32(a,uint32(l5)+48)=bV
*_i64(a,uint32(l5)+40)=2199023256064
goto d
z:cM=int32(*_u8(a,uint32(l1)+uint32(_consts[161])))
cN=int32(*_u8(a,uint32(l1)+uint32(_consts[162])))
aV=cM+cN
aW=int32(*_u8(a,uint32(l1)+uint32(_consts[160])))
if uint32(aW)<=uint32(aV){goto A
}
aX=0
B:if aW==aV{goto C
}
aY=aX
D:aZ=int32(*_u8(a,uint32(l1)+uint32(_consts[162])))
a0=int32(*_u8(a,uint32(l1)+uint32(_consts[161])))
if uint32(a0)<=uint32(aZ){goto E
}
a1=0
F:if a0==aZ{goto G
}
a2=a1
H:cO=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
cP=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
a3=cO+cP
cQ=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
cR=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
a4=cQ+cR
if uint32(a4)<=uint32(a3){goto I
}
a5=0
J:if a4==a3{goto K
}
a6=a5
L:a7=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
a8=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
if uint32(a8)<=uint32(a7){goto M
}
a9=0
N:if a8==a7{goto O
}
ba=a9
P:bb=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
bc=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
if uint32(bc)<=uint32(bb){goto Q
}
bd=0
R:if bc==bb{goto S
}
be=bd
T:c= *_i32(a,uint32(l1)+4056)
d= *_i32(a,uint32(l1)+4060)
bf=int32(*_u8(a,uint32(l1)+4053))
I=int32(*_u8(a,uint32(l1)+4052))
if bf&I&1!=0{goto U
}
P=2
if(I|bf)&255==0{e=P
goto a
}
if I&1!=0{goto V
}
l=c
W:c0=int32(*_u8(a,uint32(l)+155))
if c0&128==0{goto X
}
Y:c2=int32(*_i8(a,uint32(l)+17))
if c2<=0{e=P
goto a
}
c3=Fn27150(m,l)
a=m.M
e=c3<<2
a:j=e
b:bW=0
*_i64(a,uint32(b))=bW
*_i64(a,uint32(b)+8)=bW
bx=l2+16104
by=4
bz=bx+aY<<(uint(by)%32)
c4= *_i32(a,uint32(bz)+4)
*_i32(a,uint32(b)+28)=c4
bA=bx+a2<<(uint(by)%32)
c5= *_i32(a,uint32(bA)+8)
bB= *_i32(a,uint32(bz))
*_i32(a,uint32(b)+20)=c5+bB
Q=l2+16032
R=24
bC=Q+ba*R
c6= *_i32(a,uint32(bC)+8)
n=l2+j*12
c7= *_i32(a,uint32(n)+uint32(_consts[164]))
bD=c7+g
bE=Q+a6*R
c8= *_i32(a,uint32(bE))
bF=bD+c8
*_i32(a,uint32(b)+4)=c6+bF
c9= *_i32(a,uint32(bC)+12)
*_i32(a,uint32(b)+8)=c9+bF
da= *_i32(a,uint32(bE)+4)
bG=da+bD
bH=Q+be*R
db= *_i32(a,uint32(bH)+16)
*_i32(a,uint32(b)+12)=bG+db
dc= *_i32(a,uint32(bH)+20)
*_i32(a,uint32(b)+16)=dc+bG
dd= *_i32(a,uint32(bA)+12)
*_i32(a,uint32(b)+24)=bB+dd
S=l5+52
v=1
Z:if base.B2i32(v==5)==0{goto aa
}
dg=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
dh=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
di=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
dj=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
bI=dg+(dh+(di+dj))
dk=int32(*_u8(a,uint32(l1)+uint32(_consts[160])))
dl=int32(*_u8(a,uint32(l1)+uint32(_consts[161])))
dm=int32(*_u8(a,uint32(l1)+uint32(_consts[162])))
bJ=dk+(dl+dm)
if uint32(bJ)<=uint32(bI){goto ab
}
bK=0
ac:if bJ==bI{goto ad
}
bL=bK
ae:dn=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
do=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
bM=dn+do
bN=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
if uint32(bM)<=uint32(bN){goto af
}
bO=0
ag:if bN==bM{goto ah
}
bP=bO
ai:bQ=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
bR=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
if uint32(bR)<=uint32(bQ){goto aj
}
bS=0
ak:if bR==bQ{goto al
}
bT=bS
am:T=l2+15924
U=36
w=T+bL*U
dp= *_i32(a,uint32(w))
dq= *_i32(a,uint32(n)+uint32(_consts[165]))
V=T+bP*U
dr= *_i32(a,uint32(V)+12)
*_i32(a,uint32(l5)+40)=dp+(dq+g)+dr
bU=T+bT*U
ds= *_i32(a,uint32(bU)+24)
dt= *_i32(a,uint32(V)+16)
du= *_i32(a,uint32(w))
dv= *_i32(a,uint32(n)+uint32(_consts[165]))
*_i32(a,uint32(l5)+44)=ds+(dt+(du+(dv+g)))
dw= *_i32(a,uint32(bU)+28)
dx= *_i32(a,uint32(V)+16)
dy= *_i32(a,uint32(w))
dz= *_i32(a,uint32(n)+uint32(_consts[165]))
*_i32(a,uint32(l5)+48)=dw+(dx+(dy+(dz+g)))
dA= *_i32(a,uint32(w)+4)
dB= *_i32(a,uint32(n)+uint32(_consts[165]))
*_i32(a,uint32(l5)+188)=dA+(dB+g)
goto d
p:b7=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
b8=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
b9=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
ca=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
ag=b7+(b8+(b9+ca))
cb=int32(*_u8(a,uint32(l1)+uint32(_consts[160])))
cc=int32(*_u8(a,uint32(l1)+uint32(_consts[161])))
cd=int32(*_u8(a,uint32(l1)+uint32(_consts[162])))
ah=cb+(cc+cd)
if uint32(ah)<=uint32(ag){goto an
}
ai=0
ao:if ah==ag{goto ap
}
aj=ai
aq:ce=int32(*_u8(a,uint32(l1)+uint32(_consts[161])))
cf=int32(*_u8(a,uint32(l1)+uint32(_consts[162])))
ak=ce+cf
al=int32(*_u8(a,uint32(l1)+uint32(_consts[160])))
if uint32(al)<=uint32(ak){goto ar
}
am=0
as:if al==ak{goto at
}
an=am
au:cg=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
ch=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
ao=cg+ch
ci=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
cj=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
ap=ci+cj
if uint32(ap)<=uint32(ao){goto av
}
aq=0
aw:if ap==ao{goto ax
}
ar=aq
ay:as=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
at=int32(*_u8(a,uint32(l1)+uint32(_consts[158])))
if uint32(at)<=uint32(as){goto az
}
au=0
aA:if at==as{goto aB
}
av=au
aC:aw=int32(*_u8(a,uint32(l1)+uint32(_consts[157])))
ax=int32(*_u8(a,uint32(l1)+uint32(_consts[156])))
if uint32(ax)<=uint32(aw){goto aD
}
ay=0
aE:if ax==aw{goto aF
}
az=ay
aG:aA=int32(*_u8(a,uint32(l1)+uint32(_consts[162])))
aB=int32(*_u8(a,uint32(l1)+uint32(_consts[161])))
if uint32(aB)<=uint32(aA){goto aH
}
aC=0
aI:if aB==aA{goto aJ
}
aD=aC
aK:ck= *_i32(a,uint32(l4)+4)
h=l2+15680
i=48
f=h+aj*i
cl= *_i32(a,uint32(f))
aE=ck+cl
*_i32(a,uint32(l4)+4)=aE
cm= *_i32(a,uint32(l4)+8)
cn= *_i32(a,uint32(f))
aF=cm+cn
*_i32(a,uint32(l4)+8)=aF
co= *_i32(a,uint32(l4)+12)
cp= *_i32(a,uint32(f))
aG=co+cp
*_i32(a,uint32(l4)+12)=aG
cq= *_i32(a,uint32(l4)+16)
cr= *_i32(a,uint32(f))
aH=cq+cr
*_i32(a,uint32(l4)+16)=aH
cs= *_i32(a,uint32(l4)+20)
ct= *_i32(a,uint32(f)+4)
aI=cs+ct
*_i32(a,uint32(l4)+20)=aI
cu= *_i32(a,uint32(l4)+24)
cv= *_i32(a,uint32(f)+4)
aJ=cu+cv
*_i32(a,uint32(l4)+24)=aJ
cw= *_i32(a,uint32(l4)+28)
cx= *_i32(a,uint32(f)+4)
aK=cw+cx
*_i32(a,uint32(l4)+28)=aK
s=h+ar*i
cy= *_i32(a,uint32(s)+16)
aL=cy+aE
*_i32(a,uint32(l4)+4)=aL
cz= *_i32(a,uint32(s)+16)
aM=cz+aF
*_i32(a,uint32(l4)+8)=aM
cA= *_i32(a,uint32(s)+20)
aN=cA+aG
*_i32(a,uint32(l4)+12)=aN
cB= *_i32(a,uint32(s)+20)
aO=cB+aH
*_i32(a,uint32(l4)+16)=aO
H=h+an*i
cC= *_i32(a,uint32(H)+8)
aP=cC+aI
*_i32(a,uint32(l4)+20)=aP
cD= *_i32(a,uint32(H)+8)
aQ=cD+aJ
*_i32(a,uint32(l4)+24)=aQ
cE= *_i32(a,uint32(H)+12)
*_i32(a,uint32(l4)+28)=cE+aK
aR=h+av*i
cF= *_i32(a,uint32(aR)+24)
*_i32(a,uint32(l4)+4)=cF+aL
cG= *_i32(a,uint32(aR)+28)
*_i32(a,uint32(l4)+8)=cG+aM
aS=h+az*i
cH= *_i32(a,uint32(aS)+32)
*_i32(a,uint32(l4)+12)=cH+aN
cI= *_i32(a,uint32(aS)+36)
*_i32(a,uint32(l4)+16)=cI+aO
aT=h+aD*i
cJ= *_i32(a,uint32(aT)+40)
*_i32(a,uint32(l4)+20)=cJ+aP
cK= *_i32(a,uint32(aT)+44)
*_i32(a,uint32(l4)+24)=cK+aQ
cL=int32(*_u8(a,uint32(l0)+1))
if cL!=0{goto z
}
t=0
aL:if t==128{goto y
}
aU=t+l5
*_i32(a,uint32(aU+60))=512
*_i64(a,uint32(aU+52))=2199023256064
t=t+32
goto aL
an:ai=2
goto ao
ap:aj=1
goto aq
ar:am=2
goto as
at:an=1
goto au
av:aq=2
goto aw
ax:ar=1
goto ay
az:au=2
goto aA
aB:av=1
goto aC
aD:ay=2
goto aE
aF:az=1
goto aG
aH:aC=2
goto aI
aJ:aD=1
goto aK
A:aX=2
goto B
C:aY=1
goto D
E:a1=2
goto F
G:a2=1
goto H
I:a5=2
goto J
K:a6=1
goto L
M:a9=2
goto N
O:ba=1
goto P
Q:bd=2
goto R
S:be=1
goto T
f:j=2
goto b
U:J=0
cS=int32(*_u8(a,uint32(d)+155))
if cS&128==J{goto aM
}
u=J
aN:cU=int32(*_u8(a,uint32(c)+155))
if cU&128==0{goto aO
}
bh=J
aP:if(u|bh)&1!=0{goto aQ
}
L=int32(*_u8(a,uint32(c)+16))
N=int32(*_u8(a,uint32(d)+16))
bj=int32(*_i8(a,uint32(c)+17))
O=int32(*_i8(a,uint32(d)+17))
if 0<O{goto g
}
if 0<bj{goto g
}
bk=3
bl=255
if base.B2i32(uint32((N-5)&bl)<uint32(bk))^base.B2i32(uint32((L-8)&bl)<253)!=0{goto aR
}
bm=1
aS:j=bm
goto b
aM:cT=int32(*_i8(a,uint32(d)+16))
u=base.B2i32(cT<=0)
goto aN
aO:cV=int32(*_i8(a,uint32(c)+16))
bg=base.B2i32(cV<=0)
if u&bg!=0{goto f
}
bh=bg
goto aP
aQ:if u!=0{goto aT
}
K=d
aU:cW=int32(*_i8(a,uint32(K)+17))
if cW<=0{goto f
}
cX=Fn27150(m,K)
a=m.M
bi=1
j=cX<<(uint(bi)%32)|bi
goto b
aT:K=c
goto aU
g:k=0
cY=base.B2i32(O<=k)
if base.B2i32(cY==k)&base.B2i32(k<bj)==k{goto aV
}
br=0
bs=Fn27150(m,d)
a=m.M
bt=Fn27150(m,c)
a=m.M
if bs|bt==br{e=br
goto a
}
bu=2
if bs==0{e=bu
goto a
}
if bt==0{e=bu
goto a
}
bv=5
if base.B2i32(N==bv)^base.B2i32(L!=bv)!=0{goto aW
}
bw=3
aX:j=bw
goto b
aR:bm=bk
goto aS
aV:if O<=k{goto aY
}
bn=d
aZ:cZ=Fn27150(m,bn)
a=m.M
if cZ==0{e=1
goto a
}
bo=3
bp=255
if base.B2i32(uint32((N-5)&bp)<uint32(bo))^base.B2i32(uint32((L-8)&bp)<253)!=0{goto a0
}
bq=bo
a1:j=bq
goto b
aY:bn=c
goto aZ
a0:bq=4
goto a1
aW:bw=4
goto aX
V:l=d
goto W
X:c1=int32(*_i8(a,uint32(l)+16))
if c1<=0{e=P
goto a
}
goto Y
aa:de= *_i32(a,uint32(b+v<<2))
o=0
a2:if base.B2i32(o==12)!=0{S=S+32
v=v+1
goto Z
}
df= *_i32(a,uint32(b+20+o))
*_i32(a,uint32(o+S))=df+de
o=o+4
goto a2
ab:bK=2
goto ac
ad:bL=1
goto ae
af:bO=2
goto ag
ah:bP=1
goto ai
aj:bS=2
goto ak
al:bT=1
goto am
}
func Fn29721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32,l5 int32)int64{a:=m.M
var c,ak,cQ,b,cR,r,cS,cT,B,al,cU,am,C,cV,cW,an int32
var cX,cY,cZ,c0,ao,ap,aq,D,E,c1,ar,as,F,at,c2,u int32
var au,av,aw,c3,ax,c4,ay,az,c5,aA,aB,c6,aC,aD,aE,c7 int32
var aF,G,aG,c8,aH,aI,c9,aJ,da,aK,aL,H,aM,aN,I,aO int32
var aP,v,d,J,g,aQ,e,i,h,K,db,dc,k,f,l,dd int32
var aR,de,df,dg,dh,aS,di,aT,aU,aV,dj,aW,aX,dk,aY,aZ int32
var a0,dl,dm,a1,L,a2,a3,a4,a5,dn,do,a6,a7,dp,a8,dq int32
var dr,a9,ba,bb,ds,dt,bc,bd,du,be,N,dv,dw,bf,bg,bh int32
var O,dx,dy,bi,bj,dz,bk,dA,dB,dC,dD,bl,bm,bn,dE,dF int32
var dG,dH,bo,bp,dI,bq,P,dJ,dK,br,bs,bt,Q,dL,dM,bu int32
var bv,dN,bw,R,bx,dO,by,bz,bA,S,bB,dP,bC,bD,bE,bF int32
var bG,bH,bI,bJ,dQ,bK,bL,bM,T,bN,bO,bP,U,dR,dS,bQ int32
var bR,bS,V,bT,W,dT,dU,bU,bV,dV,dW,X,bW,bX,dX,bY int32
var bZ,b0,b1,Y,b2,dY,b3,b4,b5,b6,b7,b8,b9,ca,cb,dZ int32
var n,d0,o,d1,Z,d2,d3,d4,d5,cc,d6,d7,d8,d9,ea,cd int32
var p,eb,aa,ec,ab,ce,ed,ee,ac,ef,cf,eg,cg,eh,ch,ei int32
var ej,ad,ek,el,w,em,en,ci,eo,j,x,ep,cj,ck,eq,y int32
var er,z,cl,cm,es,et,eu,ev,ew,ex,cn,ey,ez,eA,eB,s int32
var co,cp,eC,eD,eE,eF,eG,eH,eI,cq,eJ,ae,eK,cr,eL,eM int32
var eN int32
var af,cs,ag,ct,cu,cv,cw,cx,ah,eO,eP,eQ,eR,t,cy,cz int64
var cA,cB,cC,eS,eT,eU,eV,ai,cD,cE,cF,eW,eX,cG,cH,eY int64
var cI,cJ,cK,cL,cM,aj,eZ,e0,e1,cN,A,cO,cP,q int64
c=l5
ak=0
cQ=m.G0
b=cQ-256
m.G0=b
cR= *_i32(a,uint32(l1)+uint32(_consts[5]))
r= *_i32(a,uint32(cR))
cS=int32(*_u8(a,uint32(r)+155))
if cS&128==ak{goto k
}
B=1
l:al=l1+224
cU=int32(*_u8(a,uint32(l1)+uint32(_consts[166])))
if cU!=2{u=0
goto e
}
am=0
C=int32(*_u8(a,uint32(r)))
if C==am{u=am
goto e
}
cV= *_i32(a,uint32(l1)+uint32(_consts[167]))
cW= *_i32(a,uint32(l1)+uint32(_consts[168]))
if c==0{goto m
}
an=c<<2
cX=int32(*_u8(a,uint32(an)+uint32(_consts[169])))
cY=int32(*_u8(a,uint32(cW)))
cZ=int32(*_u8(a,uint32(an)+uint32(_consts[170])))
c0=int32(*_u8(a,uint32(cV)))
ao=63
ap=int32(*_u8(a,uint32(C)+uint32(_consts[171])))
aq=int32(*_u8(a,uint32(C)+uint32(_consts[172])))
if uint32(aq)<uint32(ap){goto n
}
D=aq
o:if base.I32_popcnt(D)!=1{F=ao
goto f
}
E=base.I32_ctz(D)-3
if 4<uint32(E){F=ao
goto f
}
c1=int32(*_u8(a,uint32(c)+uint32(_consts[173])))
ar=3
as=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(E<<(uint(ar)%32)))%64)))
F=((base.B2i32(E!=0)&base.B2i32(c1!=as&7)-as<<1)*ar+24)&255
f:at=base.B2i32(uint32(c0)<uint32(cZ))+base.B2i32(uint32(cY)<uint32(cX))+F
p:c2= *_i32(a,uint32(l1+at<<3)+uint32(_consts[174]))
u=c2
e:au=0
av= *_i32(a,uint32(l1)+uint32(_consts[175]))
aw= *_i32(a,uint32(l1)+uint32(_consts[176]))
if aw!=0{goto q
}
ax=au
r:if av!=0{goto s
}
ay=au
t: *_u8(a,uint32(r)+133)=uint8(c)
az=l1+(ay+ax)<<3
c5= *_i32(a,uint32(az)+uint32(_consts[177]))
af=int64(*_i32(a,uint32(az)+uint32(_consts[178])))
cs=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
aA=int32(*_u8(a,uint32(l4)+uint32(_consts[171])))
aB= *_i32(a,uint32(l1)+uint32(_consts[179]))
if aB<0{goto u
}
aC=aA
v:aD=int32(*_u8(a,uint32(l4)+uint32(_consts[172])))
aE= *_i32(a,uint32(l1)+uint32(_consts[180]))
if aE<0{goto w
}
aF=aD
x:G=b+120
base.MemoryFill(m,G,int32(0),int32(136))
*_i64(a,uint32(b)+232)=l3
*_i32(a,uint32(b)+116)=l1
ag=0
*_i64(a,uint32(b)+192)=ag
*_i64(a,uint32(b)+200)=ag
*_i64(a,uint32(b)+208)=ag
aG=c5+u
ct=256
cu=9
cv=(cs*base.I64_extend_i32_s(aG)+ct)>>(uint(cu)%64)
cw=(cs*af+ct)>>(uint(cu)%64)
if cv<cw{goto y
}
cx=cw
z: *_i64(a,uint32(b)+224)=cx
*_i32(a,uint32(b)+112)=l0
c8=1
*_u8(a,uint32(b)+216)=uint8(c8)
aH=l1+240
aI=b+152
c9= *_i32(a,uint32(aH)+76)
aJ=int32(*_u8(a,uint32(l4)+uint32(_consts[181])))
if aJ!=0{goto A
}
B:aK=int32(*_u8(a,uint32(l4)+uint32(_consts[182])))
if aK!=0{goto C
}
D:aL=c<<2
H= *_i32(a,uint32(aL)+uint32(_consts[183]))
aM=255
aN=H&aM
I= *_i32(a,uint32(aL)+uint32(_consts[184]))
aO=I&aM
aP=aN*aO
v=b+80
d=b+184
J=0
g=ak
E:aQ= *_i32(a,uint32(b)+244)
if aF>>2<=g{goto g
}
if aQ!=0{goto g
}
e=g+aI
i=J
h=0
K=J<<1
F:if aC>>2<=h{goto h
}
ah=0
*_i64(a,uint32(v)+16)=ah
*_i64(a,uint32(v)+8)=ah
*_i64(a,uint32(v))=ah
db=1
*_u8(a,uint32(b)+104)=uint8(db)
*_i32(a,uint32(b)+76)=0
dc= *_i32(a,uint32(b)+240)
if dc!=0{goto G
}
k=0
f=h+G
l=b- -64
switch c{case 0:goto H
case 1:goto I
case 2:goto J
case 3:goto K
default:}
bK=1
bL=c<<2
bM= *_i32(a,uint32(bL)+uint32(_consts[184]))
if bM<=bK{goto L
}
T=bM
M:bN= *_i32(a,uint32(bL)+uint32(_consts[183]))
bO=0
bP=bO
U=bO
N:dR=int32(*_u8(a,uint32(f+U)))
dS=int32(*_i8(a,uint32(int32(uint32(dR)>>3))+uint32(_consts[185])))
bQ=bP+dS
bR=U+1
if T!=bR{bP=bQ
U=bR
goto N
}
bS=1
if bN<=bS{goto O
}
V=bN
P:bT=bQ
W=0
Q:dT=int32(*_u8(a,uint32(e+W)))
dU=int32(*_i8(a,uint32(int32(uint32(dT)>>3))+uint32(_consts[185])))
bU=bT+dU
bV=W+1
if V!=bV{bT=bU
W=bV
goto Q
}
dV=int32(*_i8(a,uint32(bU)+uint32(_consts[186])))
*_i32(a,uint32(l)+4)=dV
dW=int32(*_u8(a,uint32(c)+uint32(_consts[187])))
if l4==dW{goto a
}
X=f
bW=0
bX=T
R:dX=int32(*_u8(a,uint32(X)))
bY=bW|dX
bZ=1
b0=bX-bZ
if b0!=0{X=X+bZ
bW=bY
bX=b0
goto R
}
b1=0
Y=e
b2=V
S:dY=int32(*_u8(a,uint32(Y)))
b3=b1|dY
b4=1
b5=b2-b4
if b5!=0{b1=b3
Y=Y+b4
b2=b5
goto S
}
b6=4
b7=bY&7
if uint32(b6)<=uint32(b7){goto T
}
b8=b7
U:b9=4
ca=b3&7
if uint32(b9)<=uint32(ca){goto V
}
cb=ca
W:dZ=int32(*_u8(a,uint32(b8*5+cb)+uint32(_consts[188])))
n=dZ
b: *_i32(a,uint32(l))=n
d0=0
o=b+40
*_u8(a,uint32(o)+1)=uint8(c)
*_u8(a,uint32(o))=uint8(d0)
d1= *_i32(a,uint32(l1)+uint32(_consts[5]))
Z= *_i32(a,uint32(d1))
d2=int32(*_u16(a,uint32(Z)+155))
d3= *_i32(a,uint32(l1+d2&7<<2)+uint32(_consts[189]))
*_i32(a,uint32(o)+4)=d3
d4=int32(*_u8(a,uint32(Z)+155))
if d4&128!=0{goto X
}
d5=int32(*_i8(a,uint32(Z)+16))
cc=base.B2i32(0<d5)
Y:d6=int32(*_u8(a,uint32(l0)+uint32(_consts[190])))
d7=Fn27607(m,c,cc,d6)
a=m.M
*_u8(a,uint32(o)+16)=uint8(d7)
d8= *_i32(a,uint32(l1)+uint32(_consts[191]))
*_i32(a,uint32(o)+8)=d8
d9= *_i32(a,uint32(l1)+uint32(_consts[192]))
ea= *_i32(a,uint32(d9)+140)
*_i32(a,uint32(o)+12)=int32(uint32(ea)>>3)&1
cd=0
p=b+12
eb=Fn27060(m,c)
a=m.M
*_i32(a,uint32(p)+24)=1
*_i32(a,uint32(p)+20)=cd
*_i32(a,uint32(p)+16)=cd
*_u8(a,uint32(p)+4)=uint8(c)
*_i32(a,uint32(p))=eb
*_i64(a,uint32(p)+8)=0
aa=0
ec=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
ab=2
ce=c<<(uint(ab)%32)
ed= *_i32(a,uint32(ce)+uint32(_consts[194]))
ee= *_i32(a,uint32(ce)+uint32(_consts[195]))
ac=l1+aa
ef= *_i32(a,uint32(ac))
cf=int32(*_u8(a,uint32(l4)+uint32(_consts[196])))
eg= *_i32(a,uint32(ac)+24)
cg= *_i32(a,uint32(ac)+40)
eh= *_i32(a,uint32(l1+252))
ch= *_i32(a,uint32(l1+268))
Fn27598(m,l1,ed,ee,ef+(g*cf+h)<<3,cf,eg+(cg*g+h)<<(uint(ab)%32),cg,eh+(ch*g+h)<<(uint(ab)%32),ch,aa,l4,h,g,aa,ec)
a=m.M
Fn27604(m,l1,0,i,g,h,l4,b+40)
a=m.M
ei=m.ExcPending
if ei!=0{goto i
}
Fn27605(m,l1,0,i,b+40,b+12)
a=m.M
ej=m.ExcPending
if ej!=0{goto i
}
ad=0
ek=int32(*_u8(a,uint32(b)+40))
el=Fn29768(m,l1,ad,i,c,ek,b- -64,ad)
a=m.M
*_i32(a,uint32(b)+72)=el
w= *_i32(a,uint32(b)+20)
em=int32(*_u8(a,uint32(b)+41))
en=int32(*_u8(a,uint32(b)+40))
ci= *_i32(a,uint32(em<<7+25324160+en<<3))
eo=m.G0
j=eo-16
m.G0=j
x=Fn29727(m,c)
a=m.M
ep=Fn27060(m,c)
a=m.M
cj=i<<6
ck=l1+ad
eq= *_i32(a,uint32(ck)+4)
y=cj+eq
er= *_i32(a,uint32(ck)+12)
z=er+cj
cl=ep<<1
cm=2-cl
es= *_i32(a,uint32(l1)+uint32(_consts[192]))
et=int32(*_u8(a,uint32(es)+140))
if et&8!=0{goto Z
}
if w!=0{goto aa
}
ab:eQ=Fn29569(m,z,y,x,j+8)
a=m.M
t=eQ
d:cy= *_i64(a,uint32(j)+8)
if cm<0{goto ac
}
cA=base.I64_extend_i32_u(cm)
cB=cy>>(uint(cA)%64)
cC=t>>(uint(cA)%64)
ad: *_i64(a,uint32(v))=cC
*_i64(a,uint32(b+96))=cB
m.G0=j+16
ey=int32(*_u8(a,uint32(b)+104))
ez= *_i32(a,uint32(l1)+16)
eA=int32(*_u16(a,uint32(ez+K)))
eB=ey&base.B2i32(eA==0)
*_u8(a,uint32(b)+104)=uint8(eB)
eS=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
eT= *_i64(a,uint32(b)+96)
eU=int64(*_i32(a,uint32(b)+72))
eV= *_i64(a,uint32(b)+80)
s=b+72
co= *_i32(a,uint32(d))
if co!=2147483647{goto ae
}
af:eC=0
*_u8(a,uint32(d)+32)=uint8(eC)
ai=9223372036854775807
*_i64(a,uint32(d)+24)=ai
*_i64(a,uint32(d)+16)=ai
*_i64(a,uint32(d)+8)=ai
*_i64(a,uint32(d))=2147483647
ag:eY= *_i64(a,uint32(b)+224)
cI=7
cJ=eV<<(uint(cI)%64)+(eS*eU+256)>>9
cK=eT<<(uint(cI)%64)
if cJ<cK{goto ah
}
cL=cK
ai:cM=eY+cL
*_i64(a,uint32(b)+224)=cM
if cM<=l3{goto aj
}
*_i32(a,uint32(b)+240)=1
h:J=i
g=g+aN
goto E
k:cT=int32(*_i8(a,uint32(r)+16))
B=base.B2i32(0<cT)
goto l
m:at=0
goto p
n:D=ap
goto o
q:c3=int32(*_u8(a,uint32(aw)+132))
ax=c3
goto r
s:c4=int32(*_u8(a,uint32(av)+132))
ay=c4
goto t
u:c6= *_i32(a,uint32(al)+20)
aC=aB>>(uint(c6+3)%32)+aA
goto v
w:c7= *_i32(a,uint32(al)+24)
aF=aE>>(uint(c7+3)%32)+aD
goto x
y:cx=cv
goto z
A:da= *_i32(a,uint32(aH)+72)
base.MemoryCopy(m,G,da,aJ)
goto B
C:base.MemoryCopy(m,aI,c9,aK)
goto D
ak:if aQ!=0{goto al
}
am:base.MemoryCopy(m,l2,d,int32(40))
ae= *_i32(a,uint32(l2))
if ae==2147483647{q=9223372036854775807
goto c
}
eK=int32(*_u8(a,uint32(l2)+32))
cr=base.B2i32(eK!=0)
if B&cr!=0{goto an
}
*_i32(a,uint32(l2))=ae+u
e1= *_i64(a,uint32(l2)+8)
cN=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
A=e1<<7+(cN*base.I64_extend_i32_s(ae+aG)+256)>>9
if base.B2i32(B==0)|cr!=0{q=A
goto c
}
eL=int32(*_u16(a,uint32(r)+155))
eM= *_i32(a,uint32(l1+eL&7<<2)+uint32(_consts[189]))
if eM!=0{q=A
goto c
}
cO= *_i64(a,uint32(l2)+24)
cP=(cN*af+256)>>9+cO<<7
if A<cP{q=A
goto c
}
eN=1
*_u8(a,uint32(l2)+32)=uint8(eN)
*_i64(a,uint32(l2)+8)=cO
*_i32(a,uint32(l2))=0
q=cP
c:m.G0=b+256
return q
g:goto ak
aj:eI= *_i32(a,uint32(l1)+20)
cq=int32(*_u8(a,uint32(eI+i)))
if I!=0{goto ao
}
ap:if H!=0{goto aq
}
ar:i=i+aP
h=h+aO
K=K+aP<<1
goto F
G: *_i32(a,uint32(b)+244)=1
goto h
a:n=0
goto b
K:bq=k
P=k
as:dJ=int32(*_u8(a,uint32(f+P)))
dK=int32(*_i8(a,uint32(int32(uint32(dJ)>>3))+uint32(_consts[185])))
br=bq+dK
bs=P+1
if bs!=8{bq=br
P=bs
goto as
}
bt=br
Q=0
at:dL=int32(*_u8(a,uint32(e+Q)))
dM=int32(*_i8(a,uint32(int32(uint32(dL)>>3))+uint32(_consts[185])))
bu=bt+dM
bv=Q+1
if bv!=8{bt=bu
Q=bv
goto at
}
dN=int32(*_i8(a,uint32(bu)+uint32(_consts[186])))
*_i32(a,uint32(l)+4)=dN
if l4==9{goto a
}
bw=0
R=bw
bx=bw
au:dO=int32(*_u8(a,uint32(f+R)))
by=bx|dO
bz=R+1
if bz!=8{R=bz
bx=by
goto au
}
bA=0
S=bA
bB=bA
av:dP=int32(*_u8(a,uint32(S+e)))
bC=bB|dP
bD=S+1
if bD!=8{S=bD
bB=bC
goto av
}
bE=4
bF=by&7
if uint32(bE)<=uint32(bF){goto aw
}
bG=bF
ax:bH=4
bI=bC&7
if uint32(bH)<=uint32(bI){goto ay
}
bJ=bI
az:dQ=int32(*_u8(a,uint32(bG*5+bJ)+uint32(_consts[188])))
n=dQ
goto b
J:be=k
N=k
aA:dv=int32(*_u8(a,uint32(f+N)))
dw=int32(*_i8(a,uint32(int32(uint32(dv)>>3))+uint32(_consts[185])))
bf=be+dw
bg=N+1
if bg!=4{be=bf
N=bg
goto aA
}
bh=bf
O=0
aB:dx=int32(*_u8(a,uint32(e+O)))
dy=int32(*_i8(a,uint32(int32(uint32(dx)>>3))+uint32(_consts[185])))
bi=bh+dy
bj=O+1
if bj!=4{bh=bi
O=bj
goto aB
}
dz=int32(*_i8(a,uint32(bi)+uint32(_consts[186])))
*_i32(a,uint32(l)+4)=dz
if l4==6{goto a
}
bk=4
dA=int32(*_u8(a,uint32(f)+3))
dB=int32(*_u8(a,uint32(f)+2))
dC=int32(*_u8(a,uint32(f)+1))
dD=int32(*_u8(a,uint32(f)))
bl=(dA|(dB|(dC|dD)))&7
if uint32(bk)<=uint32(bl){goto aC
}
bm=bl
aD:bn=4
dE=int32(*_u8(a,uint32(e)+3))
dF=int32(*_u8(a,uint32(e)+2))
dG=int32(*_u8(a,uint32(e)+1))
dH=int32(*_u8(a,uint32(e)))
bo=(dE|(dF|(dG|dH)))&7
if uint32(bn)<=uint32(bo){goto aE
}
bp=bo
aF:dI=int32(*_u8(a,uint32(bm*5+bp)+uint32(_consts[188])))
n=dI
goto b
I:aY=k
aZ=1
a0=k
aG:dl=int32(*_u8(a,uint32(f+a0)))
dm=int32(*_i8(a,uint32(int32(uint32(dl)>>3))+uint32(_consts[185])))
a1=aY+dm
L=1
a2=0
if aZ&L!=0{aY=a1
aZ=a2
a0=L
goto aG
}
a3=a1
a4=a2
a5=L
aH:dn=int32(*_u8(a,uint32(e+a4)))
do=int32(*_i8(a,uint32(int32(uint32(dn)>>3))+uint32(_consts[185])))
a6=a3+do
a7=1
if a5&a7!=0{a3=a6
a4=a7
a5=0
goto aH
}
dp=int32(*_i8(a,uint32(a6)+uint32(_consts[186])))
*_i32(a,uint32(l)+4)=dp
if l4==3{goto a
}
a8=4
dq=int32(*_u8(a,uint32(f)+1))
dr=int32(*_u8(a,uint32(f)))
a9=(dq|dr)&7
if uint32(a8)<=uint32(a9){goto aI
}
ba=a9
aJ:bb=4
ds=int32(*_u8(a,uint32(e)+1))
dt=int32(*_u8(a,uint32(e)))
bc=(ds|dt)&7
if uint32(bb)<=uint32(bc){goto aK
}
bd=bc
aL:du=int32(*_u8(a,uint32(ba*5+bd)+uint32(_consts[188])))
n=du
goto b
H:dd=int32(*_u8(a,uint32(f)))
aR=3
de=int32(*_i8(a,uint32(int32(uint32(dd)>>(uint(aR)%32)))+uint32(_consts[185])))
df=int32(*_u8(a,uint32(e)))
dg=int32(*_i8(a,uint32(int32(uint32(df)>>(uint(aR)%32)))+uint32(_consts[185])))
dh=int32(*_i8(a,uint32(de+dg)+uint32(_consts[186])))
*_i32(a,uint32(l)+4)=dh
if l4==0{goto a
}
aS=4
di=int32(*_u8(a,uint32(f)))
aT=di&7
if uint32(aS)<=uint32(aT){goto aM
}
aU=aT
aN:aV=4
dj=int32(*_u8(a,uint32(e)))
aW=dj&7
if uint32(aV)<=uint32(aW){goto aO
}
aX=aW
aP:dk=int32(*_u8(a,uint32(aU*5+aX)+uint32(_consts[188])))
n=dk
goto b
aM:aU=aS
goto aN
aO:aX=aV
goto aP
aI:ba=a8
goto aJ
aK:bd=bb
goto aL
aC:bm=bk
goto aD
aE:bp=bn
goto aF
aw:bG=bE
goto ax
ay:bJ=bH
goto az
L:T=bK
goto M
O:V=bS
goto P
T:b8=b6
goto U
V:cb=b9
goto W
X:cc=1
goto Y
i:return 0
Z:if w!=0{goto aQ
}
aR:ev= *_i32(a,uint32(l1)+uint32(_consts[191]))
eO=Fn29571(m,z,y,x,j+8,ev)
a=m.M
t=eO
goto d
aS:ew= *_i32(a,uint32(l1)+uint32(_consts[191]))
eP=Fn29728(m,z,y,x,w,ci,j+8,ew)
a=m.M
t=eP
goto d
aQ:eu= *_i32(a,uint32(l1)+uint32(_consts[197]))
if eu!=0{goto aS
}
goto aR
aT:cn=8
eR=Fn29728(m,z,y,x,w,ci,j+cn,cn)
a=m.M
t=eR
goto d
aa:ex= *_i32(a,uint32(l1)+uint32(_consts[197]))
if ex!=0{goto aT
}
goto ab
ac:cz=base.I64_extend_i32_u(cl-2)
cB=cy<<(uint(cz)%64)
cC=t<<(uint(cz)%64)
goto ad
aU:cD=2147483647
cE=base.I64_extend_i32_s(cp)+base.I64_extend_i32_s(co)
if cD<=cE{goto aV
}
cF=cE
aW: *_u32(a,uint32(d))=uint32(cF)
eD= *_i32(a,uint32(d)+4)
if eD==0{goto aX
}
aY:eW= *_i64(a,uint32(d)+8)
eX= *_i64(a,uint32(s)+8)
*_i64(a,uint32(d)+8)=eW+eX
cG= *_i64(a,uint32(d)+24)
if cG==9223372036854775807{goto j
}
cH= *_i64(a,uint32(s)+24)
if cH==9223372036854775807{goto j
}
*_i64(a,uint32(d)+24)=cG+cH
j:eF=int32(*_u8(a,uint32(d)+32))
eG=int32(*_u8(a,uint32(s)+32))
eH=eF&eG
*_u8(a,uint32(d)+32)=uint8(eH)
goto ag
ae:cp= *_i32(a,uint32(s))
if cp!=2147483647{goto aU
}
goto af
aV:cF=cD
goto aW
aX:eE= *_i32(a,uint32(s)+4)
*_i32(a,uint32(d)+4)=eE
goto aY
ah:cL=cJ
goto ai
ao:base.MemoryFill(m,f,cq,I)
goto ap
aq:base.MemoryFill(m,e,cq,H)
goto ar
al:eJ=0
*_u8(a,uint32(b)+216)=uint8(eJ)
aj=9223372036854775807
*_i64(a,uint32(b)+208)=aj
*_i64(a,uint32(b)+200)=aj
*_i64(a,uint32(b)+192)=aj
*_i64(a,uint32(b)+184)=2147483647
goto am
an:eZ= *_i64(a,uint32(l2)+24)
e0=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
q=eZ<<7+(e0*af+256)>>9
goto c
}
func Fn29822(m*base.Module,l0 int32,l1 int32){a:=m.M
var aO,aP,aQ,q,W,b,aR,aS,X,D,i,r,Y,aT,E,Z int32
var aU,aa,ab,ac,ad,l,s,n,j,c,aV,ae,o,d,af,t int32
var F,G,aW,u,aX,ag,aY,ah,v,H,ai,I,aZ,aj,ak,al int32
var am,a0,a1,a2,a3,a4,a5,an,ao,e,a6,a7,ap,aq,J,K int32
var a8,a9,ba,bb,bc,ar,bd,be,L,as,at,N,O,bf,au,av int32
var P,bg,w,bh,Q,x,R,aw,S,bi,ax,ay,T,bj,bk,bl int32
var bm,bn,bo,az,aA,f,bp,bq,y,z,A,br,bs,bt,bu,g int32
var bv,B,bw,bx,by,bz,aB,aC,bA,bB,bC,bD,bE,aD,aE,bF int32
var bG,bH,bI,aF,bJ,bK,U,aG,aH,k,p,h,bL,bM,bN,bO int32
var bP,aI,aJ,bQ,bR,bS,bT,bU,aK,aL,bV,bW,bX,bY,V,aM int32
var aN,C,bZ int32
_,_=bH,bX
aO=m.G0
aP=m.G4
if aO-aP<65536{goto i
}
aQ=m.G0
m.G0=aQ-32
q= *_i32(a,uint32(l0)+108)
W=l1-q
if W<=0{goto d
}
b= *_i32(a,uint32(l0)+8)
aR= *_i32(a,uint32(b))
aS= *_i32(a,uint32(l0)+16)
X= *_i32(a,uint32(l0)+100)
D=aS+X*q<<2
i= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+192)
if 0<r{goto j
}
if D==i{goto b
}
ac=X*W<<2
if ac==0{goto b
}
base.MemoryCopy(m,i,D,ac)
b:ad= *_i32(a,uint32(b)+88)
if l1<ad{goto k
}
l=ad
l:s= *_i32(a,uint32(l0)+108)
n= *_i32(a,uint32(b)+84)
if n<s{goto m
}
j=n
n:if l<=j{goto d
}
*_i32(a,uint32(b)+8)=j-n
c=l-j
*_i32(a,uint32(b)+16)=c
aV= *_i32(a,uint32(b)+80)
ae= *_i32(a,uint32(b)+76)
o=aV-ae
*_i32(a,uint32(b)+12)=o
d=aR<<2
if s<n{goto o
}
af=0
p:t=i+af+ae<<2
F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(F))
if uint32(G)<=10{goto q
}
w= *_i32(a,uint32(l0)+116)
bh= *_i32(a,uint32(b)+92)
if bh!=0{goto r
}
if c<=0{C=w
goto c
}
aH=l-j+1
k=w
p=t
s:h= *_i32(a,uint32(l0)+12)
bL= *_i32(a,uint32(h)+16)
bM= *_i32(a,uint32(h)+32)
bN= *(*int32)(unsafe.Add(a,_consts[198]))
m.T0[bN].(func(*base.Module,int32,int32,int32))(m,p,bL+bM*k,o)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(h)+20)
aI=1
aJ=k>>(uint(aI)%32)
bQ= *_i32(a,uint32(h)+36)
bR= *_i32(a,uint32(h)+24)
bS= *_i32(a,uint32(h)+40)
bT= *(*int32)(unsafe.Add(a,_consts[199]))
m.T0[bT].(func(*base.Module,int32,int32,int32,int32,int32))(m,p,bP+aJ*bQ,bR+bS*aJ,o,(k^-1)&aI)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aK= *_i32(a,uint32(h)+28)
if aK!=0{goto t
}
e:V=1
aM=k+V
aN=aH-V
if uint32(V)<uint32(aN){aH=aN
k=aM
p=p+d
goto s
}
C=aM
c: *_i32(a,uint32(l0)+116)=C
d: *_i32(a,uint32(l0)+108)=l1
u:bZ=m.G0
m.G0=bZ+32
return
i:base.Wasm_trap_unreachable()
for{}
j:Y=r*20+l0
Fn29940(m,Y+176,q,l1,D,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if r==1{goto b
}
E=Y+156
Z=r
v:Fn29940(m,E,q,l1,i,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aa=1
ab=Z-aa
if uint32(aa)<uint32(ab){E=E-20
Z=ab
goto v
}
goto b
a:return
k:l=l1
goto l
m:j=s
goto n
o:af=d*(n-s)
goto p
q:aW= *_i32(a,uint32(F)+16)
u= *_i32(a,uint32(F)+20)
aX= *_i32(a,uint32(l0)+116)
ag=aW+u*aX
aY= *_i32(a,uint32(b)+92)
if aY!=0{goto w
}
if 0<c{goto x
}
y:P=c
f:bg= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=bg+P
*_i32(a,uint32(l0)+108)=l1
goto u
w:if c<=0{goto z
}
ah=0
v=ah
H=ah
A:ai= *_i32(a,uint32(l0)+284)
I=c-v
aZ= *_i32(a,uint32(ai)+24)
aj= *_i32(a,uint32(ai)+32)
ak=base.I32_div_s(aZ+aj-1,aj)
if ak<I{goto B
}
al=I
C:am=t+v*d
a0= *_i32(a,uint32(l0)+284)
a1= *_i32(a,uint32(a0)+44)
Fn29858(m,am,d,a1,al)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0)+284)
a4=Fn30187(m,a3,I,am,d)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
an=a4+v
ao=0
e= *_i32(a,uint32(l0)+284)
a6= *_i32(a,uint32(e)+64)
a7= *_i32(a,uint32(e)+56)
if a7<=a6{L=ao
goto g
}
ap= *_i32(a,uint32(e)+52)
aq= *_i32(a,uint32(e)+68)
J=ag+u*H
K=ao
D:a8= *_i32(a,uint32(e)+24)
if 0<a8{L=K
goto g
}
Fn29970(m,e)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[ba].(func(*base.Module,int32,int32,int32))(m,aq,ap,1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn29946(m,aq,ap,G,J)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ar=K+1
bd= *_i32(a,uint32(e)+64)
be= *_i32(a,uint32(e)+56)
if bd<be{J=J+u
K=ar
goto D
}
L=ar
g:as=L+H
if an<c{v=an
H=as
goto A
}
P=as
goto f
z:P=0
goto f
B:al=ak
goto C
x:at=l-j+1
N=t
O=ag
E:Fn29946(m,N,o,G,O)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
au=1
av=at-au
if uint32(au)<uint32(av){at=av
N=N+d
O=u+O
goto E
}
goto y
r:if c<=0{C=w
goto c
}
Q=w
x=t
R=0
F:aw= *_i32(a,uint32(l0)+284)
S=c-R
bi= *_i32(a,uint32(aw)+24)
ax= *_i32(a,uint32(aw)+32)
ay=base.I32_div_s(bi+ax-1,ax)
if ay<S{goto G
}
T=S
H:bj= *_i32(a,uint32(l0)+284)
bk= *_i32(a,uint32(bj)+44)
Fn29858(m,x,d,bk,T)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(l0)+284)
bn=Fn30187(m,bm,S,x,d)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
az=bn+R
aA=0
f= *_i32(a,uint32(l0)+284)
bp= *_i32(a,uint32(f)+64)
bq= *_i32(a,uint32(f)+56)
if bq<=bp{U=aA
goto h
}
y= *_i32(a,uint32(f)+52)
z= *_i32(a,uint32(f)+68)
A=aA
I:br= *_i32(a,uint32(f)+24)
if 0<br{U=A
goto h
}
Fn29970(m,f)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *(*int32)(unsafe.Add(a,_consts[200]))
m.T0[bt].(func(*base.Module,int32,int32,int32))(m,z,y,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
bv= *_i32(a,uint32(g)+16)
B=A+Q
bw= *_i32(a,uint32(g)+32)
bx= *(*int32)(unsafe.Add(a,_consts[198]))
m.T0[bx].(func(*base.Module,int32,int32,int32))(m,z,bv+B*bw,y)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(g)+20)
aB=1
aC=B>>(uint(aB)%32)
bA= *_i32(a,uint32(g)+36)
bB= *_i32(a,uint32(g)+24)
bC= *_i32(a,uint32(g)+40)
bD= *(*int32)(unsafe.Add(a,_consts[199]))
m.T0[bD].(func(*base.Module,int32,int32,int32,int32,int32))(m,z,bz+aC*bA,bB+bC*aC,y,(B^-1)&aB)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aD= *_i32(a,uint32(g)+28)
if aD!=0{goto J
}
K:aF=A+1
bJ= *_i32(a,uint32(f)+64)
bK= *_i32(a,uint32(f)+56)
if bJ<bK{A=aF
goto I
}
U=aF
h:aG=U+Q
if az<c{Q=aG
x=x+T*d
R=az
goto F
}
C=aG
goto c
G:T=ay
goto H
J:aE=0
bF= *_i32(a,uint32(g)+44)
bG= *(*int32)(unsafe.Add(a,_consts[201]))
bH=m.T0[bG].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,z+3,aE,y,1,aD+bF*B,aE)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto K
t:aL=0
bV= *_i32(a,uint32(h)+44)
bW= *(*int32)(unsafe.Add(a,_consts[201]))
bX=m.T0[bW].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,p+3,aL,o,1,aK+bV*k,aL)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto e
goto e
}
func Fn30654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aw,ax,ay,y,c,e,f,b,z,A,B,az,aA,aB,aC,C int32
var h,aD,aE,D,aF,aG,aH,aI,aJ,aK,E,F,i,j,G,H int32
var I,aL,aM,k,aN,aO,J,aP,aQ,aR,aS,aT,aU,K,L,aV int32
var aW,N,l,n,O,P,Q,aX,aY,o,aZ,a0,R,a1,a2,a3 int32
var a4,a5,a6,S,T,a7,a8,U,p,q,V,W,X,a9,ba,r int32
var bb,bc,Y,bd,be,bf,bg,bh,bi,Z,aa,bj,bk,ab,s,t int32
var bl,ac,ad,ae,bm,bn,u,bo,bp,af,bq,br,bs,bt,bu,bv int32
var ag,ah,bw,bx,ai,v,w,d,by,x,aj,ak,al,am,an,ao int32
var bz,bA,ap,bB,g,aq,ar,as,at,au,bC,bD,av int32
aw= *_i32(a,uint32(l0)+420)
ax= *_i32(a,uint32(aw)+124)
if ax==8{goto h
}
c=1
i:e=c<<1
f=c<<15
b= *_i32(a,uint32(l1)+80)
z=int32(*_i16(a,uint32(l2)+16))
A=int32(*_u16(a,uint32(l2)+48))
if(z|A)&65535!=0{h=A
goto b
}
B=0
az=int32(*_u16(a,uint32(l2)+80))
if az!=0{h=B
goto b
}
aA=int32(*_u16(a,uint32(l2)+112))
if aA!=0{h=B
goto b
}
aB= *_i32(a,uint32(b))
aC=int32(*_i16(a,uint32(l2)))
C=aB*(e*aC)
i=C
j=C
j:G=int32(*_i16(a,uint32(l2)+18))
H=int32(*_u16(a,uint32(l2)+50))
if(G|H)&65535!=0{k=H
goto d
}
I=0
aL=int32(*_u16(a,uint32(l2)+82))
if aL!=0{k=I
goto d
}
aM=int32(*_u16(a,uint32(l2)+114))
if aM==0{goto k
}
k=I
d:aN= *_i32(a,uint32(b)+4)
aO=int32(*_i16(a,uint32(l2)+2))
J=aN*(f*aO)|8192
aP=int32(*_i16(a,uint32(l2)+82))
aQ= *_i32(a,uint32(b)+164)
aR=int32(*_i16(a,uint32(l2)+114))
aS= *_i32(a,uint32(b)+228)
aT= *_i32(a,uint32(b)+100)
aU= *_i32(a,uint32(b)+36)
K=(aP*aQ*6967+aR*aS*-5906+aT*base.I32_extend16_s(k)*-10426+G*aU*29692)*c
L=14
l=(J-K)>>(uint(L)%32)
n=(J+K)>>(uint(L)%32)
l:O=int32(*_i16(a,uint32(l2)+22))
P=int32(*_u16(a,uint32(l2)+54))
if(O|P)&65535!=0{o=P
goto e
}
Q=0
aX=int32(*_u16(a,uint32(l2)+86))
if aX!=0{o=Q
goto e
}
aY=int32(*_u16(a,uint32(l2)+118))
if aY==0{goto m
}
o=Q
e:aZ= *_i32(a,uint32(b)+12)
a0=int32(*_i16(a,uint32(l2)+6))
R=aZ*(f*a0)|8192
a1=int32(*_i16(a,uint32(l2)+86))
a2= *_i32(a,uint32(b)+172)
a3=int32(*_i16(a,uint32(l2)+118))
a4= *_i32(a,uint32(b)+236)
a5= *_i32(a,uint32(b)+108)
a6= *_i32(a,uint32(b)+44)
S=(a1*a2*6967+a3*a4*-5906+a5*base.I32_extend16_s(o)*-10426+O*a6*29692)*c
T=14
p=(R-S)>>(uint(T)%32)
q=(R+S)>>(uint(T)%32)
n:V=int32(*_i16(a,uint32(l2)+26))
W=int32(*_u16(a,uint32(l2)+58))
if(V|W)&65535!=0{r=W
goto f
}
X=0
a9=int32(*_u16(a,uint32(l2)+90))
if a9!=0{r=X
goto f
}
ba=int32(*_u16(a,uint32(l2)+122))
if ba==0{goto o
}
r=X
f:bb= *_i32(a,uint32(b)+20)
bc=int32(*_i16(a,uint32(l2)+10))
Y=bb*(f*bc)|8192
bd=int32(*_i16(a,uint32(l2)+90))
be= *_i32(a,uint32(b)+180)
bf=int32(*_i16(a,uint32(l2)+122))
bg= *_i32(a,uint32(b)+244)
bh= *_i32(a,uint32(b)+116)
bi= *_i32(a,uint32(b)+52)
Z=(bd*be*6967+bf*bg*-5906+bh*base.I32_extend16_s(r)*-10426+V*bi*29692)*c
aa=14
s=(Y-Z)>>(uint(aa)%32)
t=(Z+Y)>>(uint(aa)%32)
p:bl= *_i32(a,uint32(l0)+324)
ac=int32(*_i16(a,uint32(l2)+30))
ad=int32(*_u16(a,uint32(l2)+62))
if(ac|ad)&65535!=0{u=ad
goto g
}
ae=0
bm=int32(*_u16(a,uint32(l2)+94))
if bm!=0{u=ae
goto g
}
bn=int32(*_u16(a,uint32(l2)+126))
if bn==0{goto q
}
u=ae
g:bo= *_i32(a,uint32(b)+28)
bp=int32(*_i16(a,uint32(l2)+14))
af=bo*(f*bp)|8192
bq=int32(*_i16(a,uint32(l2)+94))
br= *_i32(a,uint32(b)+188)
bs=int32(*_i16(a,uint32(l2)+126))
bt= *_i32(a,uint32(b)+252)
bu= *_i32(a,uint32(b)+124)
bv= *_i32(a,uint32(b)+60)
ag=(bq*br*6967+bs*bt*-5906+bu*base.I32_extend16_s(u)*-10426+ac*bv*29692)*c
ah=14
v=(af-ag)>>(uint(ah)%32)
w=(ag+af)>>(uint(ah)%32)
r:d=bl+4096
by= *_i32(a,uint32(l3))
x=by+l4<<1
if n!=0{goto a
}
if q!=0{goto a
}
if t!=0{goto a
}
if w!=0{goto a
}
aj=int32(*_u16(a,uint32(d+int32(uint32(j+8)>>3)&32766)))
*_u16(a,uint32(x))=uint16(aj)
ap=aj
s: *_u16(a,uint32(x)+2)=uint16(ap)
bB= *_i32(a,uint32(l3)+4)
g=bB+l4<<1
if l!=0{goto c
}
if p!=0{goto c
}
if s!=0{goto c
}
if v==0{goto t
}
c:aq=i<<15+262144
ar=v*-5906+l*29692+s*6967+p*-10426
as=19
at=1
au=32766
bC=int32(*_u16(a,uint32(d+(aq+ar)>>(uint(as)%32)<<(uint(at)%32)&au)))
*_u16(a,uint32(g))=uint16(bC)
bD=int32(*_u16(a,uint32(d+(aq-ar)>>(uint(as)%32)<<(uint(at)%32)&au)))
*_u16(a,uint32(g)+2)=uint16(bD)
return
h:ay= *_i32(a,uint32(l0)+212)
if ay==12{goto u
}
y=1
v:c=y
goto i
u:y=16
goto v
b:aD= *_i32(a,uint32(b))
aE=int32(*_i16(a,uint32(l2)))
D=aD*(f*aE)|8192
aF=int32(*_i16(a,uint32(l2)+80))
aG= *_i32(a,uint32(b)+160)
aH=int32(*_i16(a,uint32(l2)+112))
aI= *_i32(a,uint32(b)+224)
aJ= *_i32(a,uint32(b)+96)
aK= *_i32(a,uint32(b)+32)
E=(aF*aG*6967+aH*aI*-5906+aJ*base.I32_extend16_s(h)*-10426+z*aK*29692)*c
F=14
i=(D-E)>>(uint(F)%32)
j=(E+D)>>(uint(F)%32)
goto j
k:aV= *_i32(a,uint32(b)+4)
aW=int32(*_i16(a,uint32(l2)+2))
N=aV*(e*aW)
l=N
n=N
goto l
m:a7= *_i32(a,uint32(b)+12)
a8=int32(*_i16(a,uint32(l2)+6))
U=a7*(e*a8)
p=U
q=U
goto n
o:bj= *_i32(a,uint32(b)+20)
bk=int32(*_i16(a,uint32(l2)+10))
ab=bj*(e*bk)
s=ab
t=ab
goto p
q:bw= *_i32(a,uint32(b)+28)
bx=int32(*_i16(a,uint32(l2)+14))
ai=bw*(e*bx)
v=ai
w=ai
goto r
a:ak=j<<15+262144
al=w*-5906+n*29692+t*6967+q*-10426
am=19
an=1
ao=32766
bz=int32(*_u16(a,uint32(d+(ak+al)>>(uint(am)%32)<<(uint(an)%32)&ao)))
*_u16(a,uint32(x))=uint16(bz)
bA=int32(*_u16(a,uint32(d+(ak-al)>>(uint(am)%32)<<(uint(an)%32)&ao)))
ap=bA
goto s
t:av=int32(*_u16(a,uint32(d+int32(uint32(i+8)>>3)&32766)))
*_u16(a,uint32(g))=uint16(av)
*_u16(a,uint32(g)+2)=uint16(av)
return
}
func Fn31006(m*base.Module,l0 int32,l1 int32){a:=m.M
var aK,aL,aM,g,aN,c,aO,aP,b,i,p,aQ,aR,aS,j,aT int32
var aU,aV,f,U,d,V,aW,aX,aY,W,X,aZ,Y,a0,a1,Z int32
var aa,a2,a3,ab,a4,a5,C,a6,ac,ad,k,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,D,ae,E,af,bj,bk,bl,ag,ah int32
var bm,bn,ai,bo,e,h,aj,F,bp,bq,br,bs,bt,bu,bv,bw int32
var ak,bx,by,bz,q,G,bA,u,bB,bC,al,bD,am,bE,an,bF int32
var bG,bH,bI,H,I,bJ,bK,ao,v,J,ap,aq,K,l,L,r int32
var ar,N,as,at,w,x,au,av,bL,aw,ax,O,n,P,s,ay int32
var Q,az,aA,y,z,aB,aC,bM,aD,aE,R,o,S,t,aF,T int32
var aG,aH,A,B,aI,aJ,bN int32
_,_,_,_,_=a8,bb,be,bh,bk
aK=m.G0
aL=m.G4
if aK-aL<65536{goto q
}
aM=m.G0
g=aM-16
m.G0=g
aN= *_i32(a,uint32(l0)+492)
c= *_i32(a,uint32(l1)+8)
aO= *_i32(a,uint32(l1)+28)
m.T0[aO].(func(*base.Module,int32))(m,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b= *_i32(a,uint32(l1))
if uint32(c)<=uint32(b){goto r
}
i=int32(*_u8(a,uint32(b)))
if i!=91{goto s
}
t:p= *_i32(a,uint32(l1)+16)
if i==91{goto u
}
aQ= *_i32(a,uint32(l1)+36)
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
j=aR
v:aT= *_i32(a,uint32(l1)+28)
m.T0[aT].(func(*base.Module,int32))(m,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l1))
if uint32(c)<=uint32(aV){goto b
}
f=l1+100
U=256
if U<=j{goto w
}
d=j
x:V= *_i32(a,uint32(l0)+384)
if V==0{goto k
}
Fn30730(m,p,V)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+384)=0
aX= *_i32(a,uint32(l0)+388)
Fn30730(m,p,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
W=0
*_i32(a,uint32(l0)+388)=W
X= *_i32(a,uint32(l1)+144)
if X==W{goto k
}
m.T0[X].(func(*base.Module,int32))(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
k: *_i32(a,uint32(l1)+96)=d
*_i32(a,uint32(l0)+372)=d
Y=0
a0=Fn30786(m,p,2,Y,d,Y,g+12)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l0)+384)=a0
Z= *_i32(a,uint32(g)+12)
if Z!=0{J=Z
goto e
}
aa=0
a2=Fn30786(m,p,4,aa,d,aa,g+12)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l0)+388)=a2
ab= *_i32(a,uint32(g)+12)
if ab!=0{J=ab
goto e
}
a4= *_i32(a,uint32(aN))
a5= *_i32(a,uint32(a4))
C=m.T0[a5].(func(*base.Module,int32,int32,int32)int32)(m,f,d,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(g)+12)=C
if C!=0{J=C
goto e
}
if j<=0{goto l
}
ac=d&3
ad=0
if 4<=j{goto y
}
ae=ad
z:E=ae
af=ac
A:bj= *_i32(a,uint32(l1)+140)
bk=m.T0[bj].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,E,8867835,8)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ag=1
ah=af-ag
if ah!=0{E=E+ag
af=ah
goto A
}
l:bm= *_i32(a,uint32(l1)+28)
m.T0[bm].(func(*base.Module,int32))(m,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ai= *_i32(a,uint32(l1))
if uint32(c)<=uint32(ai){v=b
goto c
}
bo=base.B2i32(i==91)
e=ai
h=0
B:aj=int32(*_u8(a,uint32(e)))
switch aj-93{case 0:goto C
default:case 7:goto D
}
d:if bo==0{goto E
}
F:if i==91{goto G
}
bs= *_i32(a,uint32(l1)+36)
bt=m.T0[bs].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(l1)+28)
m.T0[bv].(func(*base.Module,int32))(m,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
ak= *_i32(a,uint32(l1))
if e!=ak{q=ak
G=bt
goto m
}
*_i32(a,uint32(l1)+12)=2
b:m.G0=g+16
return
q:base.Wasm_trap_unreachable()
for{}
a:return
r: *_i32(a,uint32(l1)+12)=3
goto b
H:if uint32(c)<=uint32(b+17){goto n
}
ap=8857664
aq=int32(*_u8(a,uint32(b)))
if aq==0{goto I
}
K=b+1
l=ap
L=15
r=aq
J:ar=int32(*_u8(a,uint32(l)))
if r!=ar{w=l
x=r
goto f
}
if ar==0{w=l
x=r
goto f
}
if L==0{w=l
x=r
goto f
}
N=1
as=l+N
at=int32(*_u8(a,uint32(K)))
if at!=0{K=K+N
l=as
L=L-N
r=at
goto J
}
w=as
x=0
f:au=w
av=x
K:bL=int32(*_u8(a,uint32(au)))
if av-bL!=0{goto n
}
*_i32(a,uint32(l0)+368)=2
goto b
s:if 9<uint32((i-48)&255){goto H
}
goto t
u: *_i32(a,uint32(l1))=b+1
j=256
goto v
w:d=U
goto x
e: *_i32(a,uint32(l1)+12)=J
goto b
y:k=ad
L:a7= *_i32(a,uint32(l1)+140)
a8=m.T0[a7].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,k,8867835,8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l1)+140)
bb=m.T0[ba].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,k+1,8867835,8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(l1)+140)
be=m.T0[bd].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,k+2,8867835,8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l1)+140)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,k+3,8867835,8)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
D=k+4
if D!=d&508{k=D
goto L
}
if ac==0{goto l
}
ae=D
goto z
c: *_i32(a,uint32(l1))=v
*_i32(a,uint32(l0)+368)=1
goto b
M:v=H
goto c
C:v=e+1
goto c
D:F=e+3
if uint32(c)<=uint32(F){goto d
}
bp=int32(*_u8(a,uint32(e)+1))
if bp!=101{goto d
}
bq=int32(*_u8(a,uint32(e)+2))
if bq!=102{goto d
}
br=int32(*_u8(a,uint32(F)))
switch br{case 0,9,10,12,13,32,37,40,41,47,60,62,91,93,123,125:v=F
goto c
default:goto d
}
g:bJ= *_i32(a,uint32(l1)+28)
m.T0[bJ].(func(*base.Module,int32))(m,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ao= *_i32(a,uint32(l1))
if uint32(ao)<uint32(c){e=ao
h=I
goto B
}
goto M
m:if uint32(c)<=uint32(q+2){goto h
}
bA=int32(*_u8(a,uint32(q)))
if bA!=47{goto h
}
if j<=h{goto h
}
u=q+1
*_i32(a,uint32(l1))=u
bB= *_i32(a,uint32(l1)+32)
m.T0[bB].(func(*base.Module,int32))(m,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
al= *_i32(a,uint32(l1))
if uint32(c)<=uint32(al){goto b
}
bD= *_i32(a,uint32(l1)+12)
if bD!=0{goto b
}
if h<d{goto N
}
O:H=u
I=h+1
goto g
P:bx= *_i32(a,uint32(l1)+32)
m.T0[bx].(func(*base.Module,int32))(m,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l1)+12)
if bz!=0{goto b
}
H=e
I=h
goto g
E:if 9<uint32((aj-48)&255){goto P
}
goto F
G:q=e
G=h
goto m
h:if i!=91{H=q
I=h
goto g
}
*_i32(a,uint32(l1)+12)=2
goto b
N:am=al-u
bE= *_i32(a,uint32(l1)+140)
an=m.T0[bE].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,G,u,am+1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(l1)+12)=an
if an!=0{goto b
}
bG= *_i32(a,uint32(l1)+120)
bH= *_i32(a,uint32(bG+G<<2))
bI=0
*_u8(a,uint32(bH+am))=uint8(bI)
goto O
n:if uint32(c)<=uint32(b+15){goto o
}
aw=8857479
ax=int32(*_u8(a,uint32(b)))
if ax==0{goto Q
}
O=b+1
n=aw
P=13
s=ax
R:ay=int32(*_u8(a,uint32(n)))
if s!=ay{y=n
z=s
goto i
}
if ay==0{y=n
z=s
goto i
}
if P==0{y=n
z=s
goto i
}
Q=1
az=n+Q
aA=int32(*_u8(a,uint32(O)))
if aA!=0{O=O+Q
n=az
P=P-Q
s=aA
goto R
}
y=az
z=0
i:aB=y
aC=z
S:bM=int32(*_u8(a,uint32(aB)))
if aC-bM!=0{goto o
}
*_i32(a,uint32(l0)+368)=4
goto b
I:au=ap
av=0
goto K
o:if uint32(c)<=uint32(b+18){goto p
}
aD=8857681
aE=int32(*_u8(a,uint32(b)))
if aE==0{goto T
}
R=b+1
o=aD
S=16
t=aE
U:aF=int32(*_u8(a,uint32(o)))
if t!=aF{A=o
B=t
goto j
}
if aF==0{A=o
B=t
goto j
}
if S==0{A=o
B=t
goto j
}
T=1
aG=o+T
aH=int32(*_u8(a,uint32(R)))
if aH!=0{R=R+T
o=aG
S=S-T
t=aH
goto U
}
A=aG
B=0
j:aI=A
aJ=B
V:bN=int32(*_u8(a,uint32(aI)))
if aJ-bN!=0{goto p
}
*_i32(a,uint32(l0)+368)=3
goto b
Q:aB=aw
aC=0
goto S
p: *_i32(a,uint32(l1)+12)=162
goto b
T:aI=aD
aJ=0
goto V
}
func Fn31194(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aq,b,g,ar,K,as,at,au,c,av,aw,ax,L,ay,az,aA int32
var l,N,aB,O,n,aC,P,o,p,aD,Q,q,R,aE,h,S int32
var r,aF,T,s,t,aG,U,u,V,aH,i,W,aI,v,aJ,aK int32
var X,aL,Y,aM,Z,aN,w,aa,aO,ab,aP,ac,aQ,aR,aS,aT int32
var ad,x,aU,aV,aW,aX,aY,aZ,a0,a1,d,y,a2,j,e,ae int32
var a3,af,a4,a5,a6,a7,a8,z,ag,a9,ah,A,ba,ai,B,C int32
var bb,aj,D,ak,bc,k,al,E,bd,am,F,G,be,an,H,ao int32
var bf,I,f,bg,bh,ap,bi,bj,J,bk int32
aq=m.G0
b=aq-16
m.G0=b
g= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(b)+8)=0
ar= *_i32(a,uint32(l0)+88)
K=Fn30744(m,l1,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if K!=0{goto h
}
i=l0+108
W=Fn30744(m,l1,i)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if W==0{goto i
}
ad=W
j:x= *_i32(a,uint32(l0)+72)
aU= *_i32(a,uint32(l0)+68)
if x==aU{goto k
}
l:a0= *_i32(a,uint32(l0)+76)
a1= *_i32(a,uint32(l0)+72)
d=a0+a1<<4
y= *_i32(a,uint32(ad))
if 82<=uint32(y){goto m
}
j=y<<4+25738096
n:e= *_i32(a,uint32(j))
*_i32(a,uint32(d))=e
ae= *_i32(a,uint32(j)+4)
*_i32(a,uint32(d)+4)=ae
a3= *_i32(a,uint32(j)+8)
*_i32(a,uint32(d)+8)=a3
switch ae-1{case 0:goto o
case 1:goto p
case 2:goto q
default:f=e
}
c:bg= *_i32(a,uint32(l0)+72)
bh= *_i32(a,uint32(l0)+88)
ap=Fn30743(m,f,bg,bh,g)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+8)=ap
if ap!=0{goto b
}
bj= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=bj+1
b:bk= *_i32(a,uint32(b)+8)
m.G0=b+16
return bk
a:return 0
h:at= *_i32(a,uint32(l0)+76)
au= *_i32(a,uint32(K))
c=at+au<<4
av= *_i32(a,uint32(c)+4)
switch av-1{case 0:goto r
case 1:goto s
case 2:default:goto b
}
r=int32(*_i8(a,uint32(l2)))
aF=int32(*_u8(a,uint32(int32(uint32(r&248)>>3))+uint32(_consts[202])))
if int32(uint32(aF)>>(uint(r&7)%32))&1==0{goto t
}
T=r
s=0
t=l2+1
u:if 429496727<uint32(s){goto v
}
aG=int32(*_u8(a,uint32(T)+uint32(_consts[203])))
U=aG+s*10
u=int32(*_i8(a,uint32(t)))
V=1
aH=int32(*_u8(a,uint32(int32(uint32(u&248)>>3))+uint32(_consts[202])))
if int32(uint32(aH)>>(uint(u&7)%32))&V!=0{T=u
s=U
t=t+V
goto u
}
*_i32(a,uint32(c)+12)=U
goto b
s:l=0
N=int32(*_u8(a,uint32(l2)))
aB=base.B2i32(N==45)
O=l2+aB
n=int32(*_i8(a,uint32(O)))
aC=int32(*_u8(a,uint32(int32(uint32(n&248)>>3))+uint32(_consts[202])))
if int32(uint32(aC)>>(uint(n&7)%32))&1==l{h=l
goto e
}
P=n
o=l
p=O+1
w:if 214748362<o{goto x
}
aD=int32(*_u8(a,uint32(P)+uint32(_consts[203])))
Q=aD+o*10
q=int32(*_i8(a,uint32(p)))
R=1
aE=int32(*_u8(a,uint32(int32(uint32(q&248)>>3))+uint32(_consts[202])))
if int32(uint32(aE)>>(uint(q&7)%32))&R!=0{P=q
o=Q
p=p+R
goto w
}
h=Q
e:if N==45{goto y
}
S=h
z: *_i32(a,uint32(c)+12)=S
goto b
r:aw= *_i32(a,uint32(c)+12)
Fn30730(m,g,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
L=0
*_i32(a,uint32(c)+12)=L
if l2==L{goto b
}
ay=int32(*_u8(a,uint32(l2)))
if ay==0{goto b
}
az=Fn30840(m,g,l2,b+8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(c)+12)=az
goto b
x:h=2147483647
goto e
y:S=0-h
goto z
t: *_i32(a,uint32(c)+12)=0
goto b
v: *_i32(a,uint32(c)+12)= -1
goto b
d: *_i32(a,uint32(b)+8)=J
goto b
i:v= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(b)+12)=0
aJ=Fn30744(m,l1,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto A
}
B: *_i32(a,uint32(b)+8)=0
aS=Fn30744(m,l1,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
ad=aS
goto j
A:X= *_i32(a,uint32(l0)+104)
aL= *_i32(a,uint32(l0)+100)
Y=Fn30786(m,v,16,X,X+1,aL,b+12)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+100)=Y
Z= *_i32(a,uint32(b)+12)
if Z!=0{J=Z
goto d
}
aN= *_i32(a,uint32(l0)+104)
w=Y+aN<<4
aa=Fn30840(m,v,l1,b+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(w))=aa
ab= *_i32(a,uint32(b)+12)
if ab!=0{J=ab
goto d
}
*_i32(a,uint32(w)+12)=0
*_i64(a,uint32(w)+4)=1
aP= *_i32(a,uint32(l0)+104)
ac=Fn30743(m,aa,aP+82,i,v)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if ac!=0{J=ac
goto d
}
aR= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=aR+1
goto B
k:aV= *_i32(a,uint32(l0)+76)
aW=Fn30786(m,g,16,x,x+1,aV,b+8)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l0)+76)=aW
aY= *_i32(a,uint32(b)+8)
if aY!=0{goto b
}
aZ= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=aZ+1
goto l
m:a2= *_i32(a,uint32(l0)+100)
j=a2+y<<4-1312
goto n
q:E=int32(*_i8(a,uint32(l2)))
bd=int32(*_u8(a,uint32(int32(uint32(E&248)>>3))+uint32(_consts[202])))
if int32(uint32(bd)>>(uint(E&7)%32))&1==0{goto C
}
am=E
F=0
G=l2+1
D:if 429496727<uint32(F){goto E
}
be=int32(*_u8(a,uint32(am)+uint32(_consts[203])))
an=be+F*10
H=int32(*_i8(a,uint32(G)))
ao=1
bf=int32(*_u8(a,uint32(int32(uint32(H&248)>>3))+uint32(_consts[202])))
if int32(uint32(bf)>>(uint(H&7)%32))&ao!=0{am=H
F=an
G=G+ao
goto D
}
I=an
f: *_i32(a,uint32(d)+12)=I
f=e
goto c
p:z=0
ag=int32(*_u8(a,uint32(l2)))
a9=base.B2i32(ag==45)
ah=l2+a9
A=int32(*_i8(a,uint32(ah)))
ba=int32(*_u8(a,uint32(int32(uint32(A&248)>>3))+uint32(_consts[202])))
if int32(uint32(ba)>>(uint(A&7)%32))&1==z{k=z
goto g
}
ai=A
B=ah+1
C=z
F:if 214748362<C{goto G
}
bb=int32(*_u8(a,uint32(ai)+uint32(_consts[203])))
aj=bb+C*10
D=int32(*_i8(a,uint32(B)))
ak=1
bc=int32(*_u8(a,uint32(int32(uint32(D&248)>>3))+uint32(_consts[202])))
if int32(uint32(bc)>>(uint(D&7)%32))&ak!=0{ai=D
B=B+ak
C=aj
goto F
}
k=aj
g:if ag==45{goto H
}
al=k
I: *_i32(a,uint32(d)+12)=al
f=e
goto c
o:af=0
*_i32(a,uint32(d)+12)=af
if l2==af{f=e
goto c
}
a4=int32(*_u8(a,uint32(l2)))
if a4==0{f=e
goto c
}
a5=Fn30840(m,g,l2,b+8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(d)+12)=a5
a7= *_i32(a,uint32(b)+8)
if a7!=0{goto b
}
a8= *_i32(a,uint32(d))
f=a8
goto c
G:k=2147483647
goto g
H:al=0-k
goto I
C:I=0
goto f
E:I= -1
goto f
}
func Fn34571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var an,U,V,ao,ap,B,aq,ar,as,at,W,au,av,X,aw,f int32
var j,bp,bq,br,bs,bt,bu,bv,C,D,k,bw,bx,by,bz,Y int32
var E,ax,F,g,G,H,c,r,l,ay,az,bA,bB,aA,aB,s int32
var aC,t,bC,bD,I,bE,aD,bF,aE,aF,Z,aG,aH,bG,aa,aI int32
var aJ,bH,aK,bI,aL,bJ,aM,aN,aO,aP,n,aQ,b,ab,bK,bL int32
var bM,J,u,aR,bN,bO,aS,bP,o,aT,aU,v,bQ,bR,K,bS int32
var aV,bT,aW,aX,ac,aY,aZ,bU,ad,a0,a1,bV,a2,bW,a3,bX int32
var a4,a5,ae,bY,af,ag,w,bZ,a6,h,ah,b0,b1,b2,b3,ai int32
var p,x,a7,b4,b5,b6,b7,y,a8,b8,b9,ca,a9,L,N,d int32
var O,P,z,ba,cb,cc,bb,cd,q,bc,bd,A,ce,cf,Q,cg int32
var be,ch,bf,bg,aj,bh,bi,ci,ak,bj,bk,cj,bl,ck,bm,cl int32
var al,cm,R,S,i,cn,e,bn,co,cp,cq,cr,T,bo,cs,am int32
an=int32(*_u16(a,uint32(l0)+6))
if l2!=0{F=l1
g=l2
goto l
}
U=0
t:V=U+2
ao=int32(*_u16(a,uint32(l1+U)))
if ao==0{goto u
}
if uint32(ao)<uint32(an&65535){U=V
goto t
}
u:ap=l1+V
B=ap-2
aq=0
ar=int32(*_u16(a,uint32(B)))
if ar==aq{av=B
goto v
}
as=B
at=ar
w:if at==0{goto x
}
W=as+2
au=int32(*_u16(a,uint32(W)))
if au!=aq{as=W
at=au
goto w
}
av=W
v:X=av
y:if V==2{F=l1
g=X
goto l
}
aw=ap-4
f=int32(*_u16(a,uint32(aw)))
if f&-1024==55296{goto z
}
j= *_i32(a,uint32(l0)+32)
bp= *_i32(a,uint32(j)+4)
if uint32(f)<=65535{goto A
}
if uint32(f)<=1114111{goto B
}
bv= *_i32(a,uint32(j)+12)
C=bv-1
c:D=1
k=int32(*_u16(a,uint32(bp+C<<(uint(D)%32))))
if k&D==0{goto C
}
if l3==0{Y=D
goto d
}
if k==1{Y=D
goto d
}
bw=int32(*_u16(a,uint32(l0)+22))
if uint32(k)<uint32(bw){goto m
}
bx=int32(*_u16(a,uint32(l0)+26))
if uint32(bx)<=uint32(k){goto m
}
E=base.B2i32(uint32(k&6)<3)
e:if E!=0{goto D
}
ax=aw
E:F=ax
g=X
l:G=F
H=F
F:if g==H{am=H
goto n
}
c=H
G:r=int32(*_u16(a,uint32(c)))
if uint32(an&65535)<=uint32(r){goto H
}
I:n=c+2
f:if g!=n{c=n
goto G
}
am=n
n:return am
x:X=0
goto y
z:E=1
goto e
A:bq= *_i32(a,uint32(j))
br=int32(*_u16(a,uint32(bq+int32(uint32(f)>>5)&134217726)))
C=br+f&63
goto c
B:bs= *_i32(a,uint32(j)+16)
if!(bs<=f){bu=Fn35190(m,j,f)
a=m.M
C=bu
goto c
}
bt= *_i32(a,uint32(j)+12)
C=bt-2
goto c
C:E=0
goto e
d:E=Y
goto e
m:by= *_i32(a,uint32(l0)+36)
bz=int32(*_u16(a,uint32(by+k&65534)))
Y=base.B2i32(uint32(bz)<512)
goto d
D:ax=B
goto E
g:am=x
goto n
J:if l4==0{goto g
}
*_i32(a,uint32(l4))=0
goto g
K:ab=1
if G==c{goto L
}
bK=int32(*_u16(a,uint32(l0)+18))
if uint32(b)<uint32(bK){ai=ab
goto h
}
bL=int32(*_u16(a,uint32(l0)+22))
if uint32(bL)<=uint32(b){goto M
}
N:J=c-2
u=int32(*_u16(a,uint32(J)))
if u&63488!=55296{goto O
}
if G!=J{goto P
}
aS=0
Q:if aS==0{goto R
}
o= *_i32(a,uint32(l0)+32)
aT=c-4
aU=int32(*_u16(a,uint32(aT)))
if aU&64512!=55296{ae=o
goto o
}
v=u+aU<<10-56613888
bQ= *_i32(a,uint32(o)+16)
if bQ<=v{goto S
}
K= *_i32(a,uint32(o))
bS=int32(*_u8(a,uint32(o)+22))
if bS!=0{goto T
}
aV=2040
U:bT=int32(*_u16(a,uint32(K+v>>14<<1+aV)))
aW=int32(*_i16(a,uint32(K+int32(uint32(v)>>8)&62+bT<<1)))
aX=aW&65535
ac=int32(uint32(v)>>4)
aY=ac&31
if 0<=aW{goto V
}
ad=1
a0=2
a1=K+aX&32767<<(uint(ad)%32)+ac&24<<(uint(ad)%32)+int32(uint32(aY)>>(uint(a0)%32))&6
bV=int32(*_u16(a,uint32(a1)))
a2=ac&7<<(uint(ad)%32)
bW=int32(*_u16(a,uint32(a1+a2)+2))
a3=bV<<(uint(a2+a0)%32)&196608|bW
W:bX= *_i32(a,uint32(l0)+32)
a4=bX
a5=a3+v&15
X:af=a4
ag=a5
w=aT
p:bZ= *_i32(a,uint32(af)+4)
a6=1
h=int32(*_u16(a,uint32(bZ+ag<<(uint(a6)%32))))
if h&a6==0{p=h
x=w
goto a
}
if l3==0{goto b
}
ah=h&65535
if ah==1{goto b
}
b0=int32(*_u16(a,uint32(l0)+22))
if uint32(b0)<=uint32(ah){goto Y
}
Z:b2= *_i32(a,uint32(l0)+36)
b3=int32(*_u16(a,uint32(b2+h&65534)))
if uint32(b3)<512{goto b
}
p=h
x=w
a:a7=int32(*_u16(a,uint32(l0)+26))
if uint32(b)<uint32(a7){goto q
}
if 64512<=uint32(b){goto aa
}
b4=int32(*_u16(a,uint32(l0)+30))
if uint32(b4)<=uint32(b){L=0
goto i
}
b5= *_i32(a,uint32(l0)+36)
b6=int32(*_u16(a,uint32(l0)+22))
b7=int32(*_u8(a,uint32(b5+(b6+(b-a7))&-2+1)))
y=b7
ab:if l3==0{L=y
goto i
}
a8=int32(uint32(y)>>8)
if a8==0{L=y
goto i
}
b8=int32(*_u16(a,uint32(l0)+10))
if uint32(b8)<uint32(p&65535){goto ac
}
a9=0
ad:if uint32(a8)<uint32(a9&255){goto q
}
L=y
i:N=L
d=aQ
O=b
j:if uint32(O)<=65025{goto ae
}
af:if d==g{goto ag
}
P=d+2
z=int32(*_u16(a,uint32(d)))
if z&63488!=55296{goto ah
}
bb=0
if base.B2i32(z&1024==bb)&base.B2i32(g!=P)==bb{goto ai
}
q= *_i32(a,uint32(l0)+32)
bc=int32(*_u16(a,uint32(P)))
if bc&64512!=56320{al=q
goto r
}
bd=d+4
A=z<<10+bc-56613888
ce= *_i32(a,uint32(q)+16)
if ce<=A{goto aj
}
Q= *_i32(a,uint32(q))
cg=int32(*_u8(a,uint32(q)+22))
if cg!=0{goto ak
}
be=2040
al:ch=int32(*_u16(a,uint32(Q+A>>14<<1+be)))
bf=int32(*_i16(a,uint32(Q+int32(uint32(A)>>8)&62+ch<<1)))
bg=bf&65535
aj=int32(uint32(A)>>4)
bh=aj&31
if 0<=bf{goto am
}
ak=1
bj=2
bk=Q+bg&32767<<(uint(ak)%32)+aj&24<<(uint(ak)%32)+int32(uint32(bh)>>(uint(bj)%32))&6
cj=int32(*_u16(a,uint32(bk)))
bl=aj&7<<(uint(ak)%32)
ck=int32(*_u16(a,uint32(bk+bl)+2))
bm=cj<<(uint(bl+bj)%32)&196608|ck
an:cl= *_i32(a,uint32(l0)+32)
R=cl
S=bm+A&15
i=bd
k:cn= *_i32(a,uint32(R)+4)
e=int32(*_u16(a,uint32(cn+S<<1)))
bn=int32(*_u16(a,uint32(l0)+26))
if uint32(bn)<=uint32(e){goto ao
}
ap:cs=int32(*_u16(a,uint32(l0)+14))
if uint32(e)<uint32(cs){G=d
H=i
goto F
}
q:goto J
s:goto K
aq:s=c+2
if r&64512!=55296{aQ=s
b=aA
goto s
}
if g==s{n=s
goto f
}
aC=int32(*_u16(a,uint32(s)))
if aC&64512!=56320{n=s
goto f
}
t=r<<10+aC-56613888
bC= *_i32(a,uint32(l)+16)
if bC<=t{goto ar
}
I= *_i32(a,uint32(l))
bE=int32(*_u8(a,uint32(l)+22))
if bE!=0{goto as
}
aD=2040
at:bF=int32(*_u16(a,uint32(I+t>>14<<1+aD)))
aE=int32(*_i16(a,uint32(I+int32(uint32(t)>>8)&62+bF<<1)))
aF=aE&65535
Z=int32(uint32(t)>>4)
aG=Z&31
if 0<=aE{goto au
}
aa=1
aI=2
aJ=I+aF&32767<<(uint(aa)%32)+Z&24<<(uint(aa)%32)+int32(uint32(aG)>>(uint(aI)%32))&6
bH=int32(*_u16(a,uint32(aJ)))
aK=Z&7<<(uint(aa)%32)
bI=int32(*_u16(a,uint32(aJ+aK)+2))
aL=bH<<(uint(aK+aI)%32)&196608|bI
av:bJ=int32(*_u16(a,uint32(l0)+14))
aM=aL+t&15
aN=bJ
aw:aO=c+4
aP=int32(*_u16(a,uint32(ay+aM<<1)))
if uint32(aN&65535)<=uint32(aP){aQ=aO
b=aP
goto s
}
n=aO
goto f
H:l= *_i32(a,uint32(l0)+32)
ay= *_i32(a,uint32(l)+4)
az=1
bA= *_i32(a,uint32(l))
bB=int32(*_u16(a,uint32(bA+int32(uint32(r)>>5)&2046)))
aA=int32(*_u16(a,uint32(ay+r&63<<(uint(az)%32)+bB<<(uint(az)%32))))
aB=int32(*_u16(a,uint32(l0)+14))
if uint32(aB)<=uint32(aA){goto aq
}
goto I
ar:bD= *_i32(a,uint32(l)+12)
aM=bD-2
aN=aB
goto aw
as:aD=128
goto at
au:aH=1
bG=int32(*_u16(a,uint32(I+aG<<(uint(aH)%32)+aF<<(uint(aH)%32))))
aL=bG
goto av
L:p=ab
x=G
goto a
h:p=ai
x=c
goto a
M:bM=int32(*_u16(a,uint32(l0)+26))
if uint32(b)<uint32(bM){ai=ab
goto h
}
goto N
O:aR= *_i32(a,uint32(l0)+32)
bN= *_i32(a,uint32(aR))
bO=int32(*_u16(a,uint32(bN+int32(uint32(u)>>5)&2046)))
af=aR
ag=bO+u&63
w=J
goto p
o:bY= *_i32(a,uint32(ae)+12)
af=ae
ag=bY-1
w=J
goto p
P:aS=u&1024
goto Q
R:bP= *_i32(a,uint32(l0)+32)
ae=bP
goto o
S:bR= *_i32(a,uint32(o)+12)
a4=o
a5=bR-2
goto X
T:aV=128
goto U
V:aZ=1
bU=int32(*_u16(a,uint32(K+aY<<(uint(aZ)%32)+aX<<(uint(aZ)%32))))
a3=bU
goto W
b:ai=1
goto h
ax:if 2<uint32(h&6){p=h
x=w
goto a
}
goto b
Y:b1=int32(*_u16(a,uint32(l0)+26))
if uint32(ah)<uint32(b1){goto ax
}
goto Z
aa:y=int32(uint32(b)>>1)&255*257
goto ab
ac:b9= *_i32(a,uint32(l0)+36)
ca=int32(*_u8(a,uint32(b9+p&65534)+1))
a9=ca
goto ad
ae:if l4==0{goto g
}
*_i32(a,uint32(l4))=2
goto af
ag:return d
ah:ba= *_i32(a,uint32(l0)+32)
cb= *_i32(a,uint32(ba))
cc=int32(*_u16(a,uint32(cb+int32(uint32(z)>>5)&2046)))
R=ba
S=cc+z&63
i=P
goto k
r:cm= *_i32(a,uint32(al)+12)
R=al
S=cm-1
i=P
goto k
ai:cd= *_i32(a,uint32(l0)+32)
al=cd
goto r
aj:cf= *_i32(a,uint32(q)+12)
R=q
S=cf-2
i=bd
goto k
ak:be=128
goto al
am:bi=1
ci=int32(*_u16(a,uint32(Q+bh<<(uint(bi)%32)+bg<<(uint(bi)%32))))
bm=ci
goto an
ao:if 64512<=uint32(e){goto ay
}
co=int32(*_u16(a,uint32(l0)+30))
if uint32(co)<=uint32(e){N=0
d=i
O=e
goto j
}
cp= *_i32(a,uint32(l0)+36)
cq=int32(*_u16(a,uint32(l0)+22))
cr=int32(*_u8(a,uint32(cp+(cq+(e-bn))&-2+1)))
T=cr
az:bo=int32(uint32(T)>>8)
if uint32(N&255)<=uint32(bo){N=T
d=i
O=e
goto j
}
if bo==0{N=T
d=i
O=e
goto j
}
goto ap
ay:T=int32(uint32(e)>>1)&255*257
goto az
}
func Fn34757(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,aG,aH,aI,e,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT int32
var f,aU,X,aV,E,aW,aX,aY,Y,aZ,a0,Z,a1,a2,a3,aa int32
var d,ab,ac,ad,a4,a5,a6,a7,a8,a9,ae,ba,k,af,F,bb int32
var bc,bd,r,be,bf,l,bg,bh,n,bi,ag,ah,bj,G,bk,bl int32
var bm,bn,bo,s,bp,g,ai,bq,br,t,bs,u,bt,bu,bv,bw int32
var bx,by,bz,bA,aj,H,bB,bC,bD,bE,ak,bF,bG,b,al,bH int32
var bI,bJ,am,I,v,J,bK,bL,bM,K,bN,bO,L,bP,bQ,bR int32
var bS,N,bT,bU,bV,an,ao,w,j,ap,O,bW,aq,x,bX,ar int32
var P,bY,as,y,Q,at,bZ,R,au,av,aw,S,ax,z,b0,ay int32
var az,A,aA,aB,aC,b1,aD,aE,b2,b3,b4,b5,b6,T,b7,b8 int32
var b9,ca,cb,cc,cd,ce,cf,cg,ch,aF,ci,cj,ck,h,i,U int32
var B,o,C,cl,cm,cn,p,q,co,cp,V,W,cq,cr,cs,ct int32
var cu,D int32
_,_,_,_,_,_,_=a6,bF,bQ,b2,b4,ca,co
c=0
aG=m.G0
aH=m.G4
if aG-aH<65536{goto p
}
aI=m.G0
e=aI+ -64
m.G0=e
aJ= *_i32(a,uint32(l3))
if 0<aJ{D=c
goto d
}
aK= *_i32(a,uint32(l0))
aL= *_i32(a,uint32(aK)+48)
aM=m.T0[aL].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto q
}
Fn35368(m,28250416)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0)+80)
if aT==0{goto r
}
s:a2=2
*_u16(a,uint32(e)+4)=uint16(a2)
*_i32(a,uint32(e))=26254004
a3= *_i32(a,uint32(l0)+76)
aa= *_i32(a,uint32(a3)+4)
d=0
ab=c
t:ac=int32(*_u16(a,uint32(e)+4))
if ac&1!=0{goto u
}
ad=ac&30
v: *_u16(a,uint32(e)+4)=uint16(ad)
a4= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(a4)+24)
a6=m.T0[a5].(func(*base.Module,int32,int32)int32)(m,l1,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l0)+80)
a9= *_i32(a,uint32(a8))
ae=Fn35250(m,a9,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if ae!=0{b=ae
al=ab
goto g
}
if 0<aa{goto w
}
x:if d!=0{g=d
goto h
}
ah=Fn34278(m,24)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if ah==0{goto y
}
G=Fn35871(m,ah,20621,0,5,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l3))
if bl<=0{g=G
goto h
}
bm= *_i32(a,uint32(G))
bn= *_i32(a,uint32(bm)+4)
m.T0[bn].(func(*base.Module,int32))(m,G)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
s=0
bp= *_i32(a,uint32(l3))
if s<bp{p=s
q=s
goto c
}
g=s
h:ai=Fn34278(m,64)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ai!=0{goto z
}
br= *_i32(a,uint32(l3))
if 0<br{h=g
i=c
goto b
}
*_i32(a,uint32(l3))=7
h=g
i=c
b:U=0
if h==U{p=U
q=i
goto c
}
B=U
o=h
C=i
e:cl= *_i32(a,uint32(o))
cm= *_i32(a,uint32(cl)+4)
m.T0[cm].(func(*base.Module,int32))(m,o)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
p=B
q=C
c:co=Fn35521(m,e)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
V=p
W=q
i:cq= *(*int32)(unsafe.Add(a,_consts[204]))
Fn37808(m,cq)
a=m.M
if V==0{D=W
goto d
}
cr= *_i32(a,uint32(l0))
cs= *_i32(a,uint32(cr)+68)
ct=m.T0[cs].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
D=ct
d:m.G0=e- -64
return D
p:base.Wasm_trap_unreachable()
for{}
a:return 0
q:aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO)+68)
aQ=m.T0[aP].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
D=aQ
goto d
A:p=t
q=0
goto c
j:ci= *_i32(a,uint32(l))
cj= *_i32(a,uint32(ci)+4)
m.T0[cj].(func(*base.Module,int32))(m,l)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
h=d
i=c
goto b
B: *_i32(a,uint32(l3))=7
aF=0
*_i32(a,uint32(l0)+80)=aF
V=c
W=aF
goto i
r:f=Fn34278(m,56)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if f==0{goto B
}
X=0
*_i32(a,uint32(f))=X
aV= *_i32(a,uint32(l3))
if aV<=X{goto C
}
D: *_i32(a,uint32(l0)+80)=f
E:Y= *_i32(a,uint32(f))
if Y!=0{goto F
}
G:Fn33742(m,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Z=0
V=Z
W=Z
goto i
H:a1= *_i32(a,uint32(f))
*_i32(a,uint32(a1)+20)=22549
goto s
I: *_i32(a,uint32(f))=E
*_i32(a,uint32(E)+16)=20621
*_i32(a,uint32(l0)+80)=f
aY= *_i32(a,uint32(l3))
if aY<=0{goto H
}
goto E
C:E=f+4
Fn35243(m,E,20637,20638,0,l3)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l3))
if aX<=0{goto I
}
goto D
F:Fn35245(m,Y)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto G
g:if al==0{w=c
goto f
}
bH= *_i32(a,uint32(l0)+80)
Fn31904(m,bH,b+4,b,l3)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l3))
if 0<bJ{h=d
i=c
goto b
}
if d==0{w=c
goto f
}
am= *_i32(a,uint32(d)+4)
if am<=0{w=c
goto f
}
I=am+1
J:v=I-2
J=0
if v<J{K=J
goto k
}
bK= *_i32(a,uint32(d)+4)
if bK<=v{K=J
goto k
}
bL= *_i32(a,uint32(d)+12)
bM= *_i32(a,uint32(bL+v<<2))
K=bM
k:bN= *_i32(a,uint32(l0)+80)
bO= *_i32(a,uint32(bN))
L=Fn34278(m,64)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if L!=0{goto K
}
L:Fn35252(m,bO,L,b,l3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
N=0
bT= *_i32(a,uint32(l3))
if N<bT{goto M
}
bU= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bU+1
Fn35884(m,d,v)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
an=1
ao=I-an
if uint32(an)<uint32(ao){I=ao
goto J
}
w=N
f:if l2==0{goto l
}
j=b+4
ap=47
O=0
bW= *_i32(a,uint32(b)+12)
aq=int32(*_i16(a,uint32(b)+8))
if aq<O{goto N
}
x=aq>>5
O:bX= *_i32(a,uint32(j)+16)
ar=int32(*_u16(a,uint32(j)+4))
if ar&2!=0{goto P
}
P=bX
Q:bY= *_i32(a,uint32(j)+8)
as=base.I32_extend16_s(ar)
if as<0{goto R
}
y=as>>5
S:if O<y{goto T
}
Q=y
U:at=0
bZ=m.G0
R=bZ-16
m.G0=R
*_u16(a,uint32(R)+14)=uint16(ap)
au=y-Q
if x<au{goto V
}
av=au
W:aw=0
if aw<=x{goto X
}
S=aw
Y:if S<=0{A=at
goto m
}
ax=S<<1
z=P+Q<<1
Z:b0=int32(*_u16(a,uint32(z)))
if ap==b0{goto aa
}
ay=2
az=ax-ay
if az!=0{ax=az
z=z+ay
goto Z
}
A=at
m:m.G0=R+16
if A!=0{goto ab
}
aA= -1
ac:if aA==0{goto ad
}
b4=Fn35527(m,l2,j)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
ae:b6=int32(*_u8(a,uint32(l2)+4))
if b6&1==0{goto l
}
*_i32(a,uint32(l3))=7
T= *_i32(a,uint32(b)+68)
if T!=0{goto af
}
n:ca=Fn35521(m,j)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn33742(m,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
h=d
i=w
goto b
ag:ak=1
*_i32(a,uint32(n))=ak
bF=Fn35514(m,n+4,e)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(n)+68)=l
b=n
al=ak
goto g
u:ad=2
goto v
w:k=0
ah:af= *_i32(a,uint32(l0)+76)
F=0
if k<F{r=F
goto o
}
bb= *_i32(a,uint32(af)+4)
if bb<=k{r=F
goto o
}
bc= *_i32(a,uint32(af)+12)
bd= *_i32(a,uint32(bc+k<<2))
r=bd
o:be= *_i32(a,uint32(r))
bf= *_i32(a,uint32(be)+12)
l=m.T0[bf].(func(*base.Module,int32,int32,int32,int32)int32)(m,r,l1,l0,l3)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(l3))
if bh<=0{goto ai
}
if l!=0{goto j
}
h=d
i=c
goto b
aj:ag=k+1
if aa!=ag{k=ag
goto ah
}
goto x
ai:if l==0{goto aj
}
n=Fn34278(m,72)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if n!=0{goto ag
}
*_i32(a,uint32(l3))=7
goto j
z:u=Fn35514(m,ai,e)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(l3))
if bu<=0{goto ak
}
al:bw= *_i32(a,uint32(u))
bx= *_i32(a,uint32(bw)+4)
m.T0[bx].(func(*base.Module,int32))(m,u)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
h=g
i=c
goto b
y:t=0
bs= *_i32(a,uint32(l3))
if t<bs{p=t
q=t
goto c
}
*_i32(a,uint32(l3))=7
goto A
am:Fn35879(m,g,u,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l3))
aj=0
H=base.B2i32(bA<=aj)
if H==aj{goto an
}
bB= *_i32(a,uint32(l1))
bC= *_i32(a,uint32(bB)+28)
bD=m.T0[bC].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{d=g
ab=1
goto t
}
B=H
o=g
C=c
goto e
ak:bv=int32(*_u8(a,uint32(u)+4))
if bv&1==0{goto am
}
*_i32(a,uint32(l3))=7
goto al
an:B=H
o=g
C=c
goto e
K:bQ=Fn35514(m,L,K)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto L
M:B=0
o=d
C=N
goto e
l:cd= *_i32(a,uint32(b)+68)
ce= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(ce)+56)
cg=m.T0[cf].(func(*base.Module,int32,int32)int32)(m,l0,cd)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
h=d
i=cg
goto b
N:x=bW
goto O
P:P=b+10
goto Q
R:y=bY
goto S
T:Q=O
goto U
V:av=x
goto W
X:S=av
goto Y
aa:A=z
goto m
ab:aA=(A-P)>>1
goto ac
ad:aB=int32(*_u16(a,uint32(l2)+4))
if aB&1!=0{goto ao
}
aC=aB&30
ap: *_u16(a,uint32(l2)+4)=uint16(aC)
b1= *_i32(a,uint32(b)+12)
aD=int32(*_i16(a,uint32(b)+8))
if aD<0{goto aq
}
aE=aD>>5
ar:b2=Fn35560(m,l2,j,1,aE-1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto ae
ao:aC=2
goto ap
aq:aE=b1
goto ar
af:b7= *_i32(a,uint32(T))
b8= *_i32(a,uint32(b7)+4)
m.T0[b8].(func(*base.Module,int32))(m,T)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto n
goto n
}
func Fn34849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,v,w,x,y,z,A,B,C,D,k,E,l,F,G,H int32
var I,b,n,o,J,K,L,N,p,O,P,Q,R,q,S,d int32
var T,U,V,r,W,X,c,Y,s,e,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,f,g,al,am,an,ao,ap,aq,ar,as int32
var at,h,au,av,aw,t,ax,ay,az,aA,aB,aC,aD,aE,i,aF int32
var aG,aH,aI,u,aJ int32
_,_,_,_,_,_=U,ab,aj,an,av,aD
j=0
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+12)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=l3{goto e
}
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+20)
k=m.T0[D].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l=l1+1
if l!=l2{b=l
n=k
o=1
goto b
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+68)
H=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,l0,k,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
u=H
f:aJ=m.G0
m.G0=aJ+32
return u
d:base.Wasm_trap_unreachable()
for{}
b:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+16)
L=m.T0[K].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
p=l2-1
O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(O)+16)
Q=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,l0,p,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
q= *_i32(a,uint32(l0))
if L==Q{goto g
}
at= *_i32(a,uint32(q)+28)
h=m.T0[at].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,l2,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn34851(m,l0,b,l2,l3,h)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
t=h-1
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+48)
az=m.T0[ay].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if h<=az{i=t
goto c
}
aB= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(aB)+60)
aD=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,l0,t)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i=0
c:aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(aF)+72)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,o,n,i)
a=m.M
aI=m.ExcPending
if aI==0{u=aH
goto f
}
a:return 0
e:b=l1
n=j
o=j
goto b
g:S= *_i32(a,uint32(q)+24)
d=m.T0[S].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,p,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn34849(m,l0,b,l2,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r=d-l3
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W)+52)
c=m.T0[X].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if c<r{goto h
}
g=r
i:al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(al)+64)
an=m.T0[am].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,l3,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+48)
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
i=ar+g-1
goto c
h:s=0
e=d
j:Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+64)
ab=m.T0[aa].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,e+(s-c),c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+48)
af=m.T0[ae].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+60)
aj=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,l0,af+(c-1))
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f=e-c
if c<s-l3+f{e=f
goto j
}
g=f-l3
goto i
}
func Fn34851(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var B,ag,ah,ai,b,aj,ak,al,am,k,l,n,o,C,p,an int32
var ao,g,ap,aq,ar,as,at,au,av,D,q,aw,ax,ay,az,E int32
var d,e,h,r,F,i,c,s,t,G,aA,aB,aC,aD,aE,aF int32
var f,aG,aH,aI,aJ,aK,H,I,J,K,L,N,u,j,v,aL int32
var aM,aN,aO,aP,O,P,Q,aQ,aR,aS,aT,aU,aV,aW,aX,R int32
var aY,S,w,x,T,y,U,V,aZ,a0,a1,a2,a3,W,a4,a5 int32
var a6,a7,X,a8,a9,ba,bb,bc,bd,Y,be,Z,aa,ab,z,A int32
var ac,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,ad,ae,af int32
_,_,_=aQ,a6,bi
B=0
ag=m.G0
ah=m.G4
if ag-ah<65536{goto b
}
ai=m.G0
b=ai-160
m.G0=b
aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(aj)+44)
al=m.T0[ak].(func(*base.Module,int32)int32)(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<l4{goto c
}
E=l1
d=l4
e=B
d:h=1
r=l3+h
F=d-h
if F<=h{goto e
}
i=F
f:c=E
s=b+28
t=b+32
G=i
g: *_i32(a,uint32(t))=c
aA= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(aA)+16)
aC=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,l0,c,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE)+36)
f=m.T0[aF].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,c+1,l3,aC)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if f-1==c{goto h
}
H=0
i: *_u8(a,uint32(s))=uint8(H)
I=1
J=G-I
if J!=0{c=f
s=s+I
t=t+4
G=J
goto g
}
K=i<<2
L=b+32
*_i32(a,uint32(K+L))=f
N=K-4
u=i+1
j=L+N
v=b+N
j:aL=int32(*_u8(a,uint32(u+b+26)))
if aL==0{goto k
}
l:O=4
P=1
Q=u-P
if P<Q{u=Q
j=j-O
v=v-O
goto j
}
aQ=Fn34849(m,l0,f,l2,r)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(aS)+16)
aU=m.T0[aT].(func(*base.Module,int32,int32,int32)int32)(m,l0,f,l3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l0))
aX= *_i32(a,uint32(aW)+60)
R=m.T0[aX].(func(*base.Module,int32,int32)int32)(m,l0,aU)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if 2<=d{goto m
}
aa=R
n:if 0<e{goto o
}
af=aa
p:m.G0=b+160
return af
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:k=l1
l=l4
n=b+128
o=b- -64
C=B
q:p=base.I32_div_s(l,int32(2))
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+32)
g=m.T0[ao].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,k,l3,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+16)
as=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,l3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_u16(a,uint32(n))=uint16(as)
au=Fn34851(m,l0,k,g,l3,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(o))=au
D=C+1
q=l-p
aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(aw)+44)
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<q{k=g
l=q
n=n+2
o=o+4
C=D
goto q
}
E=g
d=q
e=D
goto d
e:i=h
goto f
h:aH= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(aH)+12)
aJ=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
H=base.B2i32(aJ==r)
goto i
k:aM= *_i32(a,uint32(j))
aN= *_i32(a,uint32(j+4))
aO=Fn34849(m,l0,aM,aN,r)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(v))=aO
goto l
m:S=d<<2-8
w=d-1
x=b+32+S
T=R
y=b+S
r:U= *_i32(a,uint32(x))
V=int32(*_i8(a,uint32(w+b+27)))
if V!=0{goto s
}
a3= *_i32(a,uint32(y))
W=T-a3
t:a4= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(a4)+68)
a6=m.T0[a5].(func(*base.Module,int32,int32,int32)int32)(m,l0,W,V)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
X=4
a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8)+16)
ba=m.T0[a9].(func(*base.Module,int32,int32,int32)int32)(m,l0,U,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(bc)+60)
Y=m.T0[bd].(func(*base.Module,int32,int32)int32)(m,l0,ba)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Z=w-1
if 0<Z{w=Z
x=x-X
T=Y
y=y-X
goto r
}
aa=Y
goto n
s:aZ= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(aZ)+20)
a1=m.T0[a0].(func(*base.Module,int32,int32)int32)(m,l0,U)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
W=a1
goto t
o:ab=1
z=e<<2+b+60
A=e<<(uint(ab)%32)+b+126
ac=e+ab
u:bf= *_i32(a,uint32(z))
bg= *_i32(a,uint32(l0))
bh= *_i32(a,uint32(bg)+76)
bi=m.T0[bh].(func(*base.Module,int32,int32)int32)(m,l0,bf)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=int32(*_u16(a,uint32(A)))
bl= *_i32(a,uint32(l0))
bm= *_i32(a,uint32(bl)+60)
bn=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,l0,bk)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ad=1
ae=ac-ad
if uint32(ad)<uint32(ae){z=z-4
A=A-2
ac=ae
goto u
}
af=bn
goto p
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
