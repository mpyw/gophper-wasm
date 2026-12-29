//go:build !arm64 && !amd64

package p141
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p140"
"unsafe"
)
func Fn268(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,N,b,O,P,Q,u,R,S,T,i,U,V,W,d,v int32
var X,j,e,w,x,g,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,y,aA,aB,aC,aD,aE,z,aF,aG,aH,A,aI,aJ,aK int32
var aL,aM,aN,c,k,B,l,aO,n,aP,aQ,C,aR,D,o,E int32
var aS,p,aT,q,aU,aV,aW,F,r,s,G,f,H,I,J,aX int32
var aY,K,aZ,a0,h,a1,L int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf int64
_,_=aP,aU
t=0
N=m.G0
b=N-352
m.G0=b
O= *_i32(a,uint32(l0)+28)
P=int32(*_u8(a,uint32(l0)+24))
Q= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+276)=Q
*_i32(a,uint32(b)+272)=b+300
*_i32(a,uint32(b)+280)=b+296
*_i32(a,uint32(b)+284)=b+292
if P==8{goto f
}
u=t
g:R=Fn11539(m,O,u,8603560,b+272)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R== -1{goto c
}
T= *_i32(a,uint32(b)+300)
i= *_i32(a,uint32(T))
U=int32(*_u8(a,uint32(i-8)))
if U==0{goto h
}
d= *_i32(a,uint32(i-16))
v= *_i32(a,uint32(b)+292)
X= *_i32(a,uint32(b)+296)
*_i64(a,uint32(b)+344)=0
if v!=0{goto i
}
a0= *(*int32)(unsafe.Add(a,_consts[1]))
h=a0
d: *_i32(a,uint32(l1))=h
a1= *_i32(a,uint32(h)+4)
if a1&64!=0{goto j
}
L=262
k: *_i32(a,uint32(l1)+8)=L
c:m.G0=b+352
return
f:u=l0+16
goto g
a:return
h:V= *_i32(a,uint32(i)+16)
Fn195(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
i:j=X
e=t
w=0
x=v
l:g=int32(*_u8(a,uint32(j)))
if w!=0{goto m
}
if g==37{f=e
H=1
goto n
}
if e==0{goto o
}
aS= *_i32(a,uint32(e)+16)
p=aS+1
aT= *_i32(a,uint32(b)+348)
if uint32(p)<uint32(aT){F=e
r=p
goto p
}
q=p
q:aU=Fn13743(m,b+344,q,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(b)+344)
F=aW
r=q
p: *_u8(a,uint32(F+r+19))=uint8(g)
s=r
e:G= *_i32(a,uint32(b)+344)
*_i32(a,uint32(G)+16)=s
f=G
H=0
n:I=1
J=x-I
if J!=0{j=j+I
e=f
w=H
x=J
goto l
}
if f!=0{goto r
}
s:aZ= *(*int32)(unsafe.Add(a,_consts[1]))
h=aZ
goto d
m:switch g-37{case 0:goto t
default:case 31:goto u
case 33:goto v
case 35:goto w
case 36:goto x
case 40:goto y
case 45:goto z
case 46:goto A
case 52:goto B
case 60:goto C
case 63:goto D
case 65:goto E
case 67:goto F
case 68:goto G
case 72:goto H
case 77:goto I
case 78:goto J
case 84:goto K
}
aM=0
*_u8(a,uint32(b)+306)=uint8(aM)
*_u8(a,uint32(b)+305)=uint8(g)
aN=37
*_u8(a,uint32(b)+304)=uint8(aN)
c=2
b:k= *_i32(a,uint32(b)+344)
if k!=0{goto L
}
n=c
M:aP=Fn13743(m,b+344,n,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
C= *_i32(a,uint32(b)+344)
aR= *_i32(a,uint32(C)+16)
D=aR
o=n
E=C
N:if c==0{s=o
goto e
}
base.MemoryCopy(m,D+E+20,b+304,c)
s=o
goto e
t:aK=Fn11086(m,b+304,33,9582495,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=aK
goto b
z:aH= *_i32(a,uint32(d)+68)
if aH!=0{goto O
}
A=43
P: *_i32(a,uint32(b)+256)=A
aI=Fn11086(m,b+304,33,9136224,b+256)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=aI
goto b
I:aE= *_i32(a,uint32(d)+68)
if aE!=0{goto Q
}
z=9844351
R: *_i32(a,uint32(b)+240)=z
aF=Fn11086(m,b+304,33,8635152,b+240)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=aF
goto b
C:y= *_i32(a,uint32(d)+72)
if y!= -9999999{goto S
}
aC=Fn11086(m,b+304,33,9524458,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=aC
goto b
E:bf= *_i64(a,uint32(d)+48)
*_i64(a,uint32(b)+208)=bf
ay=Fn11086(m,b+304,33,9012999,b+208)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=ay
goto b
v:be= *_i64(a,uint32(d)+48)
*_i64(a,uint32(b)+192)=be
aw=Fn11086(m,b+304,33,9010489,b+192)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c=aw
goto b
J:bd= *_i64(a,uint32(d)+40)
*_i64(a,uint32(b)+176)=bd
au=Fn11086(m,b+304,33,9012999,b+176)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c=au
goto b
A:bc= *_i64(a,uint32(d)+40)
*_i64(a,uint32(b)+160)=bc
as=Fn11086(m,b+304,33,9010558,b+160)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=as
goto b
G:bb= *_i64(a,uint32(d)+32)
*_u32(a,uint32(b)+144)=uint32(bb)
aq=Fn11086(m,b+304,33,9106399,b+144)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=aq
goto b
x:ba= *_i64(a,uint32(d)+32)
*_u32(a,uint32(b)+128)=uint32(ba)
ao=Fn11086(m,b+304,33,9091559,b+128)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c=ao
goto b
F:a9= *_i64(a,uint32(d)+24)
*_u32(a,uint32(b)+112)=uint32(a9)
am=Fn11086(m,b+304,33,9106399,b+112)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=am
goto b
w:a8= *_i64(a,uint32(d)+24)
*_u32(a,uint32(b)+96)=uint32(a8)
ak=Fn11086(m,b+304,33,9091559,b+96)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=ak
goto b
D:a7= *_i64(a,uint32(d)+16)
*_u32(a,uint32(b)+80)=uint32(a7)
ai=Fn11086(m,b+304,33,9106399,b+80)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=ai
goto b
u:a6= *_i64(a,uint32(d)+16)
*_u32(a,uint32(b)+64)=uint32(a6)
ag=Fn11086(m,b+304,33,9091559,b- -64)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c=ag
goto b
H:a5= *_i64(a,uint32(d)+8)
*_u32(a,uint32(b)+48)=uint32(a5)
ae=Fn11086(m,b+304,33,9106399,b+48)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=ae
goto b
y:a4= *_i64(a,uint32(d)+8)
*_u32(a,uint32(b)+32)=uint32(a4)
ac=Fn11086(m,b+304,33,9091559,b+32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=ac
goto b
K:a3= *_i64(a,uint32(d))
*_u32(a,uint32(b)+16)=uint32(a3)
aa=Fn11086(m,b+304,33,9106399,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=aa
goto b
B:a2= *_i64(a,uint32(d))
*_u32(a,uint32(b))=uint32(a2)
Y=Fn11086(m,b+304,33,9091559,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
goto b
S: *_i32(a,uint32(b)+224)=y
aA=Fn11086(m,b+304,33,9106399,b+224)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=aA
goto b
Q:z=9510599
goto R
O:A=45
goto P
L:B= *_i32(a,uint32(k)+16)
l=B+c
aO= *_i32(a,uint32(b)+348)
if uint32(l)<uint32(aO){D=B
o=l
E=k
goto N
}
n=l
goto M
o:q=1
goto q
r:aX= *_i32(a,uint32(f)+16)
aY=0
*_u8(a,uint32(f+aX)+20)=uint8(aY)
K= *_i32(a,uint32(b)+344)
if K!=0{h=K
goto d
}
goto s
j:L=6
goto k
}
func Fn864(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,e,aH,aI,aJ,c,aK,aL,aM,aN,aO,aP,aQ,aR,aS,b int32
var aT,L,N,aU,aV,aW,aX,aY,aZ,O,a0,a1,a2,a3,x,a4 int32
var a5,aa,a6,a7,ab,P,ac,Q,p,q,R,a8,a9,ad,ae,af int32
var y,z,ba,bb,bc,r,bd,be,ag,bf,bg,bh,bi,ah,A,ai int32
var aj,ak,al,S,bj,bk,f,bl,bm,bn,am,T,an,U,s,t int32
var V,bo,bp,ao,ap,aq,B,C,bq,br,bs,g,D,u,bt,bu int32
var ar,bv,bw,bx,by,E,F,as,at,au,W,av,bz,bA,h,X int32
var G,aw,ax,ay,Y,az,bB,bC,i,H,aA,aB,aC,Z,aD,bD int32
var bE,v,w,bF,bG,l,j,n,bH,bI,bJ,aE,aF,aG,bK,bL int32
var bM,bN,bO,bP,bQ,bR,bS,bT,bU,d int32
var bV,bW,I,bX,bY,J,bZ,b0,K,b1,b2,b3,b4,o int64
k=l2
e=0
aH=m.G0
aI=m.G4
if aH-aI<65536{goto o
}
aJ=m.G0
c=aJ-144
m.G0=c
if l1==0{goto g
}
aK=int32(*_u8(a,uint32(l1)+8))
if aK!=8{goto g
}
*_i32(a,uint32(c)+128)=l0
Fn10898(m,8738827,8192,9078658,c+128)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[2]))
if aM==0{goto g
}
d=e
b:m.G0=c+144
return d
o:base.Wasm_trap_unreachable()
for{}
g:aN=Fn11128(m,l1,c+140)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN== -1{d=e
goto b
}
if k!=0{goto p
}
aR=Fn11470(m,1,80)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
b=aR
q:if b==0{goto r
}
L=32768
*_i32(a,uint32(b)+68)=L
*_i32(a,uint32(b)+60)=L
*_i32(a,uint32(b)+36)=492
*_i32(a,uint32(b)+32)=493
*_i32(a,uint32(b)+16)=L
*_i32(a,uint32(b)+40)=b
if k!=0{goto s
}
O=Fn11454(m,32768)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b))=O
*_i32(a,uint32(b)+56)=O
if O==0{goto t
}
*_i32(a,uint32(b)+4)=0
a1= *_i32(a,uint32(b)+68)
a2=Fn11462(m,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
x=a2
u: *_i32(a,uint32(b)+12)=x
*_i32(a,uint32(b)+64)=x
if x==0{goto v
}
*_u8(a,uint32(b)+76)=uint8(k)
*_i32(a,uint32(b)+44)=1
ab=8894499
P=0
ac=int32(*_u8(a,uint32(l0)))
if ac==P{y=ab
z=P
goto h
}
Q=l0+1
p=ab
q=ac
w:R=int32(*_u8(a,uint32(p)))
if R==0{goto x
}
if q==R{goto k
}
a8=Fn37838(m,q)
a=m.M
a9=Fn37838(m,R)
a=m.M
if a8==a9{goto k
}
y=p
z=q
h:ba=Fn37838(m,z)
a=m.M
bb=int32(*_u8(a,uint32(y)))
bc=Fn37838(m,bb)
a=m.M
if ba-bc==0{goto y
}
am=8894536
T=0
an=int32(*_u8(a,uint32(l0)))
if an==T{B=am
C=T
goto i
}
U=l0+1
s=am
t=an
z:V=int32(*_u8(a,uint32(s)))
if V==0{goto A
}
if t==V{goto l
}
bo=Fn37838(m,t)
a=m.M
bp=Fn37838(m,V)
a=m.M
if bo==bp{goto l
}
B=s
C=t
i:bq=Fn37838(m,C)
a=m.M
br=int32(*_u8(a,uint32(B)))
bs=Fn37838(m,br)
a=m.M
if bq-bs!=0{goto B
}
g=9
D= -15
u= -1
if l1==0{l=g
j=D
n=u
goto c
}
bt=int32(*_u8(a,uint32(l1)+8))
switch bt-4{case 0:goto C
case 1,2:goto D
case 3:goto E
case 4:goto F
default:}
Fn10898(m,8738827,2,9050610,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
l=g
j=D
n=u
c: *_i32(a,uint32(b)+72)=j
bH=Fn14994(m,b,n,8,j,l,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=1
*_u8(a,uint32(b)+77)=uint8(bJ)
aE=10385584
aF=bH
G:if aF==0{goto H
}
B:aG= *_i32(a,uint32(b))
if k!=0{goto I
}
Fn11415(m,aG)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(b)+12)
Fn11415(m,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn11415(m,b)
a=m.M
bO=m.ExcPending
if bO==0{d=e
goto b
}
a:return 0
p:aP=Fn11492(m,1,80)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b=aP
goto q
r: *_i32(a,uint32(c))=80
Fn10898(m,8738827,2,8582835,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d=e
goto b
t:bS= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+112)=bS
Fn10898(m,8738827,2,8582835,c+112)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn11415(m,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
d=e
goto b
s:N=Fn11413(m,32768)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b))=N
*_i32(a,uint32(b)+56)=N
if N==0{goto J
}
*_i32(a,uint32(b)+4)=0
aX= *_i32(a,uint32(b)+68)
aY=Fn11413(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
x=aY
goto u
J:aV= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+16)=aV
Fn10898(m,8738827,2,8582835,c+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn38023(m,b)
a=m.M
d=e
goto b
v:a4= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c)+32)=a4
Fn10898(m,8738827,2,8582835,c+32)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
aa= *_i32(a,uint32(b)+56)
if k!=0{goto K
}
Fn11415(m,aa)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn11415(m,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=e
goto b
K:Fn38023(m,aa)
a=m.M
Fn38023(m,b)
a=m.M
d=e
goto b
H:bP= *_i32(a,uint32(c)+140)
bQ=Fn11127(m,aE,b,k,1,bP)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
d=bQ
goto b
L:y=ae
z=P
goto h
x:y=p
z=q
goto h
k:ad=1
ae=p+ad
af=int32(*_u8(a,uint32(Q)))
if af!=0{Q=Q+ad
p=ae
q=af
goto w
}
goto L
y:r= -15
if l1==0{f=r
goto d
}
bd=int32(*_u8(a,uint32(l1)+8))
switch bd-7{case 0:goto M
case 1:goto N
default:f=r
}
d:bl=0
*_u8(a,uint32(b)+77)=uint8(bl)
*_i32(a,uint32(b)+72)=f
bm=Fn15006(m,b,f)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aE=10385568
aF=bm
goto G
m:A=Fn13251(m,ah,8435963,6)
a=m.M
if A==0{f=r
goto d
}
ai=int32(*_u8(a,uint32(A)+8))
if ai==12{goto O
}
al=ai
S=A
P:if al==4{goto Q
}
bW=Fn13641(m,S,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
I=bW
R:if uint64(I-48)<=18446744073709551552{goto S
}
f=base.I32_wrap_i64(I)
goto d
N:ag= *_i32(a,uint32(l1))
bf= *_i32(a,uint32(ag)+20)
bg= *_i32(a,uint32(bf)+56)
bh=m.T0[bg].(func(*base.Module,int32)int32)(m,ag)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
ah=bh
goto m
M:be= *_i32(a,uint32(l1))
ah=be
goto m
O:aj= *_i32(a,uint32(A))
ak=int32(*_u8(a,uint32(aj)+8))
if ak==0{f=r
goto d
}
al=ak
S=aj
goto P
Q:bV= *_i64(a,uint32(S))
I=bV
goto R
S: *_i64(a,uint32(c)+48)=I
Fn10898(m,8738827,2,9531901,c+48)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
f=r
goto d
T:B=ap
C=T
goto i
A:B=s
C=t
goto i
l:ao=1
ap=s+ao
aq=int32(*_u8(a,uint32(U)))
if aq!=0{U=U+ao
s=ap
t=aq
goto z
}
goto T
e:if uint64(o-10)<=18446744073709551604{goto U
}
l=v
j=w
n=base.I32_wrap_i64(o)
goto c
D:b4=Fn13641(m,l1,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
v=g
w=D
o=b4
goto e
C:b3= *_i64(a,uint32(l1))
v=g
w=D
o=b3
goto e
f:X= -15
G=Fn13251(m,E,8435963,6)
a=m.M
if G==0{i=X
goto j
}
aw=int32(*_u8(a,uint32(G)+8))
if aw==12{goto V
}
Y=G
az=aw
W:if az==4{goto X
}
b0=Fn13641(m,Y,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
K=b0
Y:if uint64(K-32)<=18446744073709551568{goto Z
}
i=base.I32_wrap_i64(K)
j:H=Fn13251(m,E,8798479,5)
a=m.M
if H==0{l=h
j=i
n=u
goto c
}
aA=int32(*_u8(a,uint32(H)+8))
if aA==12{goto aa
}
Z=H
aD=aA
ab:if aD==4{goto ac
}
b2=Fn13641(m,Z,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
v=h
w=i
o=b2
goto e
n:F=Fn13251(m,E,8402641,6)
a=m.M
if F==0{h=g
goto f
}
as=int32(*_u8(a,uint32(F)+8))
if as==12{goto ad
}
W=F
av=as
ae:if av==4{goto af
}
bY=Fn13641(m,W,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
J=bY
ag:if uint64(J-10)<=18446744073709551606{goto ah
}
h=base.I32_wrap_i64(J)
goto f
F:ar= *_i32(a,uint32(l1))
bv= *_i32(a,uint32(ar)+20)
bw= *_i32(a,uint32(bv)+56)
bx=m.T0[bw].(func(*base.Module,int32)int32)(m,ar)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
E=bx
goto n
E:bu= *_i32(a,uint32(l1))
E=bu
goto n
ad:at= *_i32(a,uint32(F))
au=int32(*_u8(a,uint32(at)+8))
if au==0{h=g
goto f
}
W=at
av=au
goto ae
af:bX= *_i64(a,uint32(W))
J=bX
goto ag
ah: *_i64(a,uint32(c)+96)=J
Fn10898(m,8738827,2,9531853,c+96)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
h=g
goto f
V:ax= *_i32(a,uint32(G))
ay=int32(*_u8(a,uint32(ax)+8))
if ay==0{i=X
goto j
}
Y=ax
az=ay
goto W
X:bZ= *_i64(a,uint32(Y))
K=bZ
goto Y
Z: *_i64(a,uint32(c)+80)=K
Fn10898(m,8738827,2,9531901,c+80)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
i=X
goto j
aa:aB= *_i32(a,uint32(H))
aC=int32(*_u8(a,uint32(aB)+8))
if aC==0{l=h
j=i
n=u
goto c
}
Z=aB
aD=aC
goto ab
ac:b1= *_i64(a,uint32(Z))
v=h
w=i
o=b1
goto e
U: *_i64(a,uint32(c)+64)=o
Fn10898(m,8738827,2,9532095,c- -64)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
l=v
j=w
n=u
goto c
I:Fn38023(m,aG)
a=m.M
bK= *_i32(a,uint32(b)+12)
Fn38023(m,bK)
a=m.M
Fn38023(m,b)
a=m.M
d=e
goto b
}
func Fn1231(m*base.Module,l0 int32){a:=m.M
var K,b,aV,aW,k,l,e,L,f,g,N,O,aX,P,aY,v int32
var n,Q,aZ,w,R,a0,S,a1,T,a2,U,V,x,y,o,a3 int32
var p,W,a4,X,a5,Y,a6,Z,z,A,B,C,aa,a7,ab,ac int32
var D,a8,a9,q,ad,E,c,ba,ae,bb,af,bc,ag,bd,ah,ai int32
var aj,h,i,ak,al,am,an,be,ao,bf,ap,bg,F,j,aq,ar int32
var bh,G,as,bi,at,au,bj,av,bk,aw,bl,ax,bm,ay,az,r int32
var aA,s,aB,bn,d,aC,bo,bp,bq,t,aD,aE,br,aF,aG,bs int32
var aH,aI,H,aJ,bt,aK,aL,u,aM,aN,aO,bu,bv,bw,bx,by int32
var bz,bA,aP,aQ,aR,aS,aT,bB,aU,I,J,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var bS,bT,bU,bV,bW int64
_,_=bH,bO
K=0
b= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(b)+uint32(_consts[3]))
if aV!=0{goto g
}
h:bQ=int32(*_u8(a,uint32(l0)+40))
if bQ&32!=0{goto i
}
Fn11415(m,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
return
g:aW=m.G0
k=aW-16
m.G0=k
l=b+32
e=b+2080
base.MemoryFill(m,e,int32(0),int32(1024))
L= *_i32(a,uint32(b)+uint32(_consts[4]))
if L!=0{goto j
}
k:x=1
y=K
l:o=l+y
a3= *_i32(a,uint32(o+2060))
p=1
W=a3<<(uint(p)%32)
a4= *_i32(a,uint32(o+2056))
X=a4<<(uint(p)%32)
a5= *_i32(a,uint32(o+2052))
Y=a5<<(uint(p)%32)
a6= *_i32(a,uint32(o+2048))
Z=a6<<(uint(p)%32)
if uint32(x)<uint32(Z){goto m
}
z=x
n:if uint32(z)<uint32(Y){goto o
}
A=z
p:if uint32(A)<uint32(X){goto q
}
B=A
r:if uint32(B)<uint32(W){goto s
}
C=B
t:aa=y+16
if aa!=1024{x=C
y=aa
goto l
}
a7= *_i32(a,uint32(b)+uint32(_consts[5]))
ab=a7+C
if 536870912<=uint32(ab){goto u
}
ac=0
D=Fn11465(m,ab,8,ac)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[6]))=D
if D==0{goto b
}
a9= *_i32(a,uint32(b)+uint32(_consts[5]))
*_i32(a,uint32(b)+uint32(_consts[7]))=D+a9<<3
q=b+3104
ad=0
E=ac
v:c=l+E
ba= *_i32(a,uint32(c+2048))
ae=ba+ad
*_i32(a,uint32(c+3072))=ae
bb= *_i32(a,uint32(c+2052))
af=bb+ae
*_i32(a,uint32(c+3076))=af
bc= *_i32(a,uint32(c+2056))
ag=bc+af
*_i32(a,uint32(c+3080))=ag
bd= *_i32(a,uint32(c+2060))
ah=bd+ag
*_i32(a,uint32(c+3084))=ah
ai=E+16
if ai!=1024{ad=ah
E=ai
goto v
}
aj= *_i32(a,uint32(b)+uint32(_consts[4]))
if aj!=0{goto w
}
x:r=K
y:aA=r<<2
s= *_i32(a,uint32(e+aA))
aB=l+r<<3
bn= *_i32(a,uint32(b)+uint32(_consts[8]))
*_i32(a,uint32(aB))=bn
d=s<<1
*_i32(a,uint32(aB+4))=d
if d==0{goto c
}
aC=s<<4
if aC==0{goto c
}
bo= *_i32(a,uint32(b)+uint32(_consts[7]))
base.MemoryFill(m,bo,int32(0),aC)
c:if s==0{goto d
}
bp= *_i32(a,uint32(b)+uint32(_consts[6]))
bq= *_i32(a,uint32(aA+q))
t=bp+bq<<3
aD=0
z:aE= *_i32(a,uint32(b)+uint32(_consts[7]))
br= *_i32(a,uint32(t))
aF=base.I32_rem_u_s(int32(uint32(br)>>8),d)
aG=aE+aF<<3
bs= *_i32(a,uint32(aG)+4)
if bs!=0{goto A
}
aK=aG
B:bV= *_i64(a,uint32(t))
*_i64(a,uint32(aK))=bV
aL=aD+1
if aL!=s{t=t+8
aD=aL
goto z
}
if d==0{goto d
}
u=4
aM=d
C:aN=8
aO=k+aN
bu= *_i32(a,uint32(b)+uint32(_consts[7]))
bv= *_i32(a,uint32(bu+u-4))
*_i32(a,uint32(aO))=bv
bw= *_i32(a,uint32(b)+uint32(_consts[7]))
bx= *_i32(a,uint32(bw+u))
*_i32(a,uint32(k+12))=bx
by= *_i32(a,uint32(b)+uint32(_consts[9]))
bz=Fn11217(m,by,aO,aN)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=8{goto b
}
aP= *_i32(a,uint32(b)+uint32(_consts[8]))
if 4294967288<=uint32(aP){goto D
}
aQ=8
*_i32(a,uint32(b)+uint32(_consts[8]))=aP+aQ
aR=aM-1
if aR!=0{u=u+aQ
aM=aR
goto C
}
d:aS=r+1
if aS!=256{r=aS
goto y
}
aT= *_i32(a,uint32(b)+uint32(_consts[6]))
if aT!=0{goto E
}
F:aU= *_i32(a,uint32(b)+uint32(_consts[4]))
if aU!=0{goto G
}
H:bD= *_i32(a,uint32(b)+uint32(_consts[9]))
bE=Fn11223(m,bD)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE!=0{goto b
}
bG= *_i32(a,uint32(b)+uint32(_consts[9]))
bH=Fn11225(m,bG,0,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+uint32(_consts[9]))
bW= *_i64(a,uint32(bJ)+120)
if bW!=0{goto b
}
bK= *_i32(a,uint32(b)+uint32(_consts[9]))
bL=Fn11217(m,bK,l,2048)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=2048{goto b
}
bN= *_i32(a,uint32(b)+uint32(_consts[9]))
bO=Fn11223(m,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
b:m.G0=k+16
goto h
j:f=L
I:g= *_i32(a,uint32(f)+uint32(_consts[10]))
if g==0{goto e
}
if g&1!=0{goto J
}
v=g
K:if g==1{goto e
}
n=f+v<<3-16
Q=v
L:aZ=int32(*_u8(a,uint32(n+8)))
w=2
R=e+aZ<<(uint(w)%32)
a0= *_i32(a,uint32(R))
S=1
*_i32(a,uint32(R))=a0+S
a1=int32(*_u8(a,uint32(n)))
T=e+a1<<(uint(w)%32)
a2= *_i32(a,uint32(T))
*_i32(a,uint32(T))=a2+S
U=Q-w
if U!=0{n=n-16
Q=U
goto L
}
e:V= *_i32(a,uint32(f)+uint32(_consts[11]))
if V!=0{f=V
goto I
}
goto k
J:N=1
O=g-N
aX=int32(*_u8(a,uint32(f+O<<3)))
P=e+aX<<2
aY= *_i32(a,uint32(P))
*_i32(a,uint32(P))=aY+N
v=O
goto K
m:z=Z
goto n
o:A=Y
goto p
q:B=X
goto r
s:C=W
goto t
u: *(*int32)(unsafe.Add(a,_consts[12]))=48
goto b
a:return
w:h=aj
M:i= *_i32(a,uint32(h)+uint32(_consts[10]))
if i==0{goto f
}
if i&1!=0{goto N
}
F=i
O:if i==1{goto f
}
j=h+F<<3-16
aq=F
P:ar=j+8
bh=int32(*_u8(a,uint32(ar)))
G=2
as=q+bh<<(uint(G)%32)
bi= *_i32(a,uint32(as))
at=1
au=bi-at
*_i32(a,uint32(as))=au
bj= *_i32(a,uint32(b)+uint32(_consts[6]))
av=3
bT= *_i64(a,uint32(ar))
*_i64(a,uint32(bj+au<<(uint(av)%32)))=bT
bk=int32(*_u8(a,uint32(j)))
aw=q+bk<<(uint(G)%32)
bl= *_i32(a,uint32(aw))
ax=bl-at
*_i32(a,uint32(aw))=ax
bm= *_i32(a,uint32(b)+uint32(_consts[6]))
bU= *_i64(a,uint32(j))
*_i64(a,uint32(bm+ax<<(uint(av)%32)))=bU
ay=aq-G
if ay!=0{j=j-16
aq=ay
goto P
}
f:az= *_i32(a,uint32(h)+uint32(_consts[11]))
if az!=0{h=az
goto M
}
goto x
N:ak=1
al=i-ak
am=3
an=h+al<<(uint(am)%32)
be=int32(*_u8(a,uint32(an)))
ao=q+be<<2
bf= *_i32(a,uint32(ao))
ap=bf-ak
*_i32(a,uint32(ao))=ap
bg= *_i32(a,uint32(b)+uint32(_consts[6]))
bS= *_i64(a,uint32(an))
*_i64(a,uint32(bg+ap<<(uint(am)%32)))=bS
F=al
goto O
A:aH=aF
Q:aI=aH+1
if aI!=d{goto R
}
H=0
S:aJ=aE+H<<3
bt= *_i32(a,uint32(aJ)+4)
if bt!=0{aH=H
goto Q
}
aK=aJ
goto B
R:H=aI
goto S
D: *(*int32)(unsafe.Add(a,_consts[12]))=48
goto b
E:Fn11415(m,aT)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto F
G:I=aU
T:J= *_i32(a,uint32(I)+uint32(_consts[11]))
Fn11415(m,I)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[4]))=J
if J!=0{I=J
goto T
}
goto H
i:Fn38023(m,b)
a=m.M
return
}
func Fn1399(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,aL,c,aM,aN,aO,t,aP,N,u,aQ,aR,aS,aT,v,aU int32
var aV,O,aW,P,aX,aY,aZ,a0,a1,f,a2,a3,w,a4,a5,a6 int32
var a7,a8,a9,ba,Q,R,o,bb,bc,S,bd,x,T,be,e,b int32
var bf,bg,U,bh,V,W,bi,X,bj,Y,Z,y,bk,aa,p,bl int32
var ab,z,bm,bn,d,ac,ad,ae,af,ag,A,bo,ah,bp,bq,h int32
var br,ai,bs,aj,i,ak,al,bt,am,B,bu,an,q,C,bv,D int32
var ao,ap,aq,bw,ar,as,j,at,au,bx,av,E,by,aw,r,bz int32
var F,ax,ay,bA,az,G,bB,g,aA,bC,bD,bE,bF,aB,aC,bG int32
var bH,bI,bJ,aD,aE,bK,H,bL,bM,I,bN,aF,k,bO,aG,n int32
var bP,aH,J,aI,K,aJ,L,bQ,bR,bS,bT,bU,aK int32
var l int64
_,_,_,_,_,_,_=a2,a4,a6,a8,ba,bG,bM
s=0
aL=m.G0
c=aL-4208
m.G0=c
*_i32(a,uint32(c)+uint32(_consts[13]))=s
*_i32(a,uint32(c)+uint32(_consts[14]))=s
aM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+20)=c+4200
*_i32(a,uint32(c)+16)=c+4204
aN=Fn11538(m,aM,8635180,c+16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN== -1{goto b
}
t= *_i32(a,uint32(c)+uint32(_consts[14]))
if t==0{goto r
}
N= *_i32(a,uint32(l0)+16)
u=N-16
aQ= *_i32(a,uint32(u))
if aQ==0{goto s
}
v= *_i32(a,uint32(c)+uint32(_consts[13]))
if l2==1{goto t
}
a0=Fn15806(m,v,t)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
f=a0
u:a2=28160004
a3= *(*int32)(unsafe.Add(a,_consts[15]))
w=0
*(*int32)(unsafe.Add(a,_consts[15]))=w
a4=28159992
a5= *(*int32)(unsafe.Add(a,_consts[16]))
*(*int32)(unsafe.Add(a,_consts[16]))=w
a6=28160008
a7= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[17]))=w
a8=28160012
a9= *(*int32)(unsafe.Add(a,_consts[18]))
*(*int32)(unsafe.Add(a,_consts[18]))=0
ba=28160000
Q= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=1
if f!=0{goto v
}
w:o=Fn15808(m,f)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn15807(m,f)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[15]))=a3
*(*int32)(unsafe.Add(a,_consts[16]))=a5
*(*int32)(unsafe.Add(a,_consts[17]))=a7
*(*int32)(unsafe.Add(a,_consts[18]))=a9
*(*int32)(unsafe.Add(a,_consts[19]))=Q
if Q==0{goto x
}
y:if o==0{goto z
}
x=0
if u==x{e=x
goto k
}
T= *_i32(a,uint32(u))
if T==0{e=x
goto k
}
be= *_i32(a,uint32(T))
e=be
k:b=Fn15846(m,o)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if b==0{goto A
}
if b!=0{goto B
}
C:W= *_i32(a,uint32(e))
if W!=0{goto D
}
E:bj=0
*_u8(a,uint32(c)+88)=uint8(bj)
g:bn=m.G0
d=bn+ -64
m.G0=d
ac= -1
if b==0{L=ac
goto l
}
if e==0{L=ac
goto l
}
*_i32(a,uint32(b)+24)=e
ad= -1
ae= *_i32(a,uint32(b)+20)
if ae==0{k=ad
goto c
}
af=0
*_i32(a,uint32(b)+40)=af
ag= *_i32(a,uint32(ae)+4)
if ag==af{goto F
}
ah=Fn15834(m,b,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+60)=ah
bq= *_i32(a,uint32(ag)+12)
h=Fn15841(m,b,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ai= *_i32(a,uint32(b)+60)
if ai==0{goto m
}
bs= *_i32(a,uint32(ah)+4)
if bs==0{goto m
}
aj= *_i32(a,uint32(ai)+4)
if aj!=0{goto G
}
H:q=0
h:if q==0{g=h
goto d
}
if h!= -1{goto n
}
g=h
d:aA= *_i32(a,uint32(b)+60)
if aA!=0{goto I
}
J:if g!=0{goto K
}
bF= *_i32(a,uint32(b)+36)
if bF!=1{goto L
}
M:l=0
*_i64(a,uint32(d)+36)=l
aB=0
*_i32(a,uint32(d)+60)=aB
*_i64(a,uint32(d)+52)=l
*_i64(a,uint32(d)+44)=l
*_i64(a,uint32(d)+28)=l
*_i64(a,uint32(d)+20)=l
*_i64(a,uint32(d)+12)=l
*_i64(a,uint32(d)+4)=l
*_i32(a,uint32(d)+36)=1
aC= *_i32(a,uint32(b)+4)
if aC==aB{goto N
}
*_i32(a,uint32(d)+4)=aC
bJ= *_i32(a,uint32(b)+8)
aD=bJ
aE=b
O: *_i32(a,uint32(d)+8)=aD
bK= *_i32(a,uint32(aE))
*_i32(a,uint32(d))=bK
H=Fn15531(m,d,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=base.B2i32(H!=1)
if H!=1{goto P
}
I=g
Q:if g!=0{k=I
goto c
}
if H!=1{k=I
goto c
}
L:bN= *_i32(a,uint32(b)+40)
if bN!=0{goto R
}
aF=0
S:k=aF
c:bO= *_i32(a,uint32(e)+4)
switch bO-1{case 0:goto T
default:case 8,12:goto o
}
i:if k== -1{goto U
}
aJ=k
V:L=aJ
l:m.G0=d- -64
bQ=int32(*_u8(a,uint32(c)+88))
if bQ==1{goto W
}
X:Fn15790(m,o)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn15847(m,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if L!=0{goto Y
}
aK=3
Z: *_i32(a,uint32(l1)+8)=aK
b:m.G0=c+4208
return
a:return
r:Fn11516(m,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
s:aR= *_i32(a,uint32(N)+16)
aS= *_i32(a,uint32(aR)+4)
*_i32(a,uint32(c))=aS
Fn13876(m,0,9202913,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
t:aU=Fn37997(m,v)
a=m.M
if aU!=t{goto aa
}
O=Fn1381(m,v,c+96)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if O==0{goto ab
}
aY=Fn15805(m,O)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f=aY
goto u
aa:Fn11511(m,1,8582139,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
ab:P=0
Fn10898(m,P,2,8987573,P)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
v: *_i32(a,uint32(f)+12)=0
R=172
*_i32(a,uint32(f)+8)=R
*_i32(a,uint32(f)+4)=R
*_i32(a,uint32(f))=f
goto w
x: *(*int32)(unsafe.Add(a,_consts[20]))=1
goto y
z:S=0
Fn10898(m,S,2,9278183,S)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
A:Fn15790(m,o)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
U=0
Fn13876(m,U,8450279,U)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
B:V=172
*_i32(a,uint32(b)+8)=V
*_i32(a,uint32(b)+4)=V
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b))=b
goto C
ac:Y=int32(*_u8(a,uint32(X)+24))
Z=2
*_u8(a,uint32(c)+88)=uint8(base.B2i32(Y==Z))
if Y!=Z{goto g
}
y=0
Fn13253(m,c+32,y,y,y)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if e==0{goto p
}
aa= *_i32(a,uint32(e)+12)
if aa==0{goto p
}
p=aa
ad:bl= *_i32(a,uint32(p)+4)
if bl==1{goto ae
}
ab= *_i32(a,uint32(p)+24)
if ab!=0{p=ab
goto ad
}
p:z=0
af:if z==0{goto g
}
Fn1586(m,c+32,z)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto g
D:bi= *_i32(a,uint32(W)+8)
X= *_i32(a,uint32(bi)+4)
if X!=0{goto ac
}
goto E
ae:z=p
goto af
F:A=0
Fn15828(m,b,34,A,A,A)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
k=ad
goto c
n:G=0
Fn15828(m,b,35,G,G,G)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
g= -1
goto d
m:C= *_i32(a,uint32(b)+64)
if C==0{g=h
goto d
}
bv= *_i32(a,uint32(C))
if 0<bv{goto ag
}
az=1
ah:if az==0{g=h
goto d
}
if h== -1{g=h
goto d
}
goto n
G:i=aj
ai:ak= *_i32(a,uint32(i)+4)
if 20<uint32(ak){q=i
goto h
}
al=int32(1)<<(uint(ak)%32)
if al&1573248!=0{goto e
}
if al&24==0{q=i
goto h
}
bt=int32(*_u8(a,uint32(b)+28))
if bt&4!=0{goto e
}
am= *_i32(a,uint32(i)+40)
if am==0{goto e
}
B=am
aj:bu=int32(*_u8(a,uint32(B)))
switch bu{case 0:goto e
default:q=i
goto h
case 9,10,13,32:goto ak
}
al:goto H
e:an= *_i32(a,uint32(i)+24)
if an!=0{i=an
goto ai
}
goto al
ak:B=B+1
goto aj
ag:D=0
ao=C
ap= -1
aq=s
am:bw= *_i32(a,uint32(ao)+8)
ar= *_i32(a,uint32(bw+D))
as= *_i32(a,uint32(ar)+4)
if as!=0{goto an
}
ao:r=0
j:Fn15837(m,b,ar)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if r!=0{goto ap
}
F=0
aq:ax=aq+1
ay= *_i32(a,uint32(b)+64)
bA= *_i32(a,uint32(ay))
if ax<bA{D=D+4
ao=ay
ap=F
aq=ax
goto am
}
az=base.B2i32(F== -1)
goto ah
an:j=as
ar:at= *_i32(a,uint32(j)+4)
if 20<uint32(at){r=j
goto j
}
au=int32(1)<<(uint(at)%32)
if au&1573248!=0{goto f
}
if au&24==0{r=j
goto j
}
bx=int32(*_u8(a,uint32(b)+28))
if bx&4!=0{goto f
}
av= *_i32(a,uint32(j)+40)
if av==0{goto f
}
E=av
as:by=int32(*_u8(a,uint32(E)))
switch by{case 0:goto f
default:r=j
goto j
case 9,10,13,32:goto at
}
au:goto ao
f:aw= *_i32(a,uint32(j)+24)
if aw!=0{j=aw
goto ar
}
goto au
at:E=E+1
goto as
ap:F=ap
goto aq
I:Fn15837(m,b,aA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+60)=0
goto J
K:Fn15831(m,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(b)+36)
if bE==1{goto M
}
k=g
goto c
N:bG=28160028
bH= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(d)+4)=bH
bI= *(*int32)(unsafe.Add(a,_consts[21]))
aD=bI
aE=28160032
goto O
P:I= -1
goto Q
R:aF= -1
goto S
o:aG= *_i32(a,uint32(e)+12)
if aG==0{goto i
}
n=aG
q:bP= *_i32(a,uint32(n)+4)
if bP==1{goto av
}
aw:J=n
ax:aI= *_i32(a,uint32(J)+24)
if aI!=0{n=aI
goto q
}
K= *_i32(a,uint32(J)+20)
if K==0{goto i
}
if K!=e{J=K
goto ax
}
goto i
T: *_i32(a,uint32(e)+52)=0
goto o
av: *_i32(a,uint32(n)+52)=0
aH= *_i32(a,uint32(n)+12)
if aH!=0{n=aH
goto q
}
goto aw
U:aJ=1
goto V
W:Fn1588(m,c+32)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn13313(m,c+32)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto X
Y:aK=2
goto Z
}
func Fn3902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a5,f,h,c,J,p,j,aj,K,ak,q,a6,al,am,a7,an int32
var r,ao,L,ap,s,a8,aq,ar,a9,N,ba,t,bb,O,as,at int32
var g,e,P,au,av,u,aw,Q,ax,ay,i,az,v,aA,aB,aC int32
var aD,R,S,T,b,w,aE,k,aF,U,aG,x,bc,aH,aI,bd int32
var aJ,y,aK,V,aL,z,be,aM,W,bf,bg,bh,aN,X,A,Y int32
var B,aO,Z,aP,C,bi,aQ,aR,bj,aS,D,aT,aa,aU,E,bk int32
var aV,ab,bl,bm,bn,ac,F,ad,ae,n,o,l,bo,aW,af,ag int32
var aX,G,bp,aY,aZ,bq,a0,H,a1,ah,a2,I,br,a3,a4,bs int32
var ai,bt,d int32
a5=m.G0
f=a5-16
m.G0=f
*_i32(a,uint32(l1)+56)=8
*_i32(a,uint32(f)+12)=l2
if uint32(l3)<=uint32(l2){goto h
}
h=l2
c=l2
e:J=int32(*_u8(a,uint32(h)))
if J!=92{goto i
}
t=h+1
if uint32(l3)<=uint32(t){n=t
o=c
goto d
}
bb=int32(*_u8(a,uint32(t)))
O=t
as=bb
j:if base.I32_extend8_s(as)<0{goto k
}
ae=O+1
if uint32(ae)<uint32(l3){h=ae
goto e
}
n=ae
o=c
d:l=n-o
if l<=0{goto l
}
aW= *_i32(a,uint32(l0)+40)
af= *_i32(a,uint32(l0)+36)
if uint32(aW-af)<=uint32(l){goto m
}
aZ=af
n:if l!=0{goto o
}
p:bq= *_i32(a,uint32(l0)+36)
a0=bq+l
*_i32(a,uint32(l0)+36)=a0
H=a0
q:a1= *_i32(a,uint32(l0)+40)
if uint32(a1)<=uint32(H){goto r
}
a4=H
s:bs=0
*_u8(a,uint32(a4))=uint8(bs)
ai= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+12)=ai
bt= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ai
*_i32(a,uint32(l1)+16)=bt-ai
d=n
b:m.G0=f+16
return d
t: *_i32(a,uint32(l0)+52)=2
d=0
goto b
u: *_i32(a,uint32(l0)+52)=2
d=0
goto b
v: *_i32(a,uint32(l0)+52)=2
d=0
goto b
w: *_i32(a,uint32(l0)+52)=2
d=0
goto b
x: *_i32(a,uint32(l0)+52)=2
d=0
goto b
y: *_i32(a,uint32(l0)+52)=2
d=0
goto b
z: *_i32(a,uint32(l0)+52)=2
d=0
goto b
A: *_i32(a,uint32(l0)+52)=2
d=0
goto b
h:n=l2
o=l2
goto d
i:if J!=41{O=h
as=J
goto j
}
p= *_i32(a,uint32(l0)+36)
j=h-c
if 0<j{goto B
}
r=p
C:ao= *_i32(a,uint32(l0)+40)
if uint32(ao)<=uint32(r){goto D
}
ar=r
E:a9=0
*_u8(a,uint32(ar))=uint8(a9)
N= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+12)=N
ba= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=N
*_i32(a,uint32(l1)+16)=ba-N
d=h+1
goto b
B:aj= *_i32(a,uint32(l0)+40)
if uint32(aj-p)<=uint32(j){goto F
}
am=p
G:if j!=0{goto H
}
I:a7= *_i32(a,uint32(l0)+36)
an=a7+j
*_i32(a,uint32(l0)+36)=an
r=an
goto C
F:K= *_i32(a,uint32(l0)+32)
ak=j+(aj-K)+1024
q=Fn4328(m,K,ak)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
if q==0{goto A
}
*_i32(a,uint32(l0)+32)=q
*_i32(a,uint32(l0)+40)=q+ak
al=q+(p-K)
*_i32(a,uint32(l0)+36)=al
am=al
goto G
c:return 0
H:base.MemoryCopy(m,am,c,j)
goto I
D:L= *_i32(a,uint32(l0)+32)
ap=ao-L+1024
s=Fn4328(m,L,ap)
a=m.M
a8=m.ExcPending
if a8!=0{goto c
}
if s==0{goto z
}
*_i32(a,uint32(l0)+32)=s
*_i32(a,uint32(l0)+40)=s+ap
aq=s+(r-L)
*_i32(a,uint32(l0)+36)=aq
ar=aq
goto E
k: *_i32(a,uint32(f)+12)=O
at=f+12
g= *_i32(a,uint32(at))
e=int32(*_u8(a,uint32(g)))
if uint32(e)<=223{goto J
}
if uint32(e)<=239{goto K
}
i=2097151
if 244<uint32(e){b=i
goto a
}
az=g+3
if uint32(l3)<=uint32(az){b=i
goto a
}
v=int32(*_i8(a,uint32(g)+1))
switch e-240{case 0:goto L
default:case 4:goto M
}
if-65<v{b=i
goto a
}
f:aA=int32(*_i8(a,uint32(g)+2))
if-65<aA{b=i
goto a
}
aB=int32(*_i8(a,uint32(az)))
if-65<aB{b=i
goto a
}
aC=6
aD=63
R=aB
S=4
T=(e<<(uint(aC)%32)&448|v&aD)<<12|aA&aD<<(uint(aC)%32)
g: *_i32(a,uint32(at))=S+g
b=T|R&63
a:if b==2097151{goto N
}
X= *_i32(a,uint32(f)+12)
if b&2095104!=55296{F=X
ad=c
goto O
}
A= *_i32(a,uint32(l0)+36)
Y=X-c
if 4<=Y{goto P
}
D=A
Q:aT= *_i32(a,uint32(l0)+40)
if uint32(aT-D)<=3{goto R
}
ab=D
S:bl=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
*_u8(a,uint32(ab)+2)=uint8(bl)
bm=int32(*(*uint16)(unsafe.Add(a,_consts[23])))
*_u16(a,uint32(ab))=uint16(bm)
bn= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bn+3
ac=X
T:F=ac
ad=ac
O:if uint32(F)<uint32(l3){h=F
c=ad
goto e
}
n=F
o=ad
goto d
J:P=2097151
if uint32(e)<194{b=P
goto a
}
au=g+1
if uint32(l3)<=uint32(au){b=P
goto a
}
av=int32(*_i8(a,uint32(au)))
if-65<av{b=P
goto a
}
R=av
S=2
T=e<<6&1984
goto g
K:u=2097151
aw=g+2
if uint32(l3)<=uint32(aw){b=u
goto a
}
Q=int32(*_i8(a,uint32(g)+1))
if e==224{goto U
}
if-65<Q{b=u
goto a
}
V:ax=int32(*_i8(a,uint32(aw)))
if-65<ax{b=u
goto a
}
ay=6
R=ax
S=3
T=(e<<(uint(ay)%32)&960|Q&63)<<(uint(ay)%32)
goto g
U:if 224<=uint32((Q- -64)&255){goto V
}
b=u
goto a
M:if v<= -113{goto f
}
b=i
goto a
L:if 208<=uint32((v- -64)&255){goto f
}
b=i
goto a
N:w= *_i32(a,uint32(l0)+36)
aE= *_i32(a,uint32(f)+12)
k=aE-c
if 0<k{goto W
}
y=w
X:aK= *_i32(a,uint32(l0)+40)
if uint32(aK-y)<=3{goto Y
}
W=y
Z:bf=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
*_u8(a,uint32(W)+2)=uint8(bf)
bg=int32(*(*uint16)(unsafe.Add(a,_consts[23])))
*_u16(a,uint32(W))=uint16(bg)
bh= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bh+3
aN=aE+1
*_i32(a,uint32(f)+12)=aN
ac=aN
goto T
W:aF= *_i32(a,uint32(l0)+40)
if uint32(aF-w)<=uint32(k){goto aa
}
aI=w
ab:if k!=0{goto ac
}
ad:bd= *_i32(a,uint32(l0)+36)
aJ=bd+k
*_i32(a,uint32(l0)+36)=aJ
y=aJ
goto X
aa:U= *_i32(a,uint32(l0)+32)
aG=k+(aF-U)+1024
x=Fn4328(m,U,aG)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
if x==0{goto y
}
*_i32(a,uint32(l0)+32)=x
*_i32(a,uint32(l0)+40)=x+aG
aH=x+(w-U)
*_i32(a,uint32(l0)+36)=aH
aI=aH
goto ab
ac:base.MemoryCopy(m,aI,c,k)
goto ad
Y:V= *_i32(a,uint32(l0)+32)
aL=aK-V+1027
z=Fn4328(m,V,aL)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
if z==0{goto x
}
*_i32(a,uint32(l0)+32)=z
*_i32(a,uint32(l0)+40)=z+aL
aM=z+(y-V)
*_i32(a,uint32(l0)+36)=aM
W=aM
goto Z
P:B=Y-3
aO= *_i32(a,uint32(l0)+40)
if uint32(aO-A)<=uint32(B){goto ae
}
aR=A
af:if B!=0{goto ag
}
ah:bj= *_i32(a,uint32(l0)+36)
aS=bj+B
*_i32(a,uint32(l0)+36)=aS
D=aS
goto Q
ae:Z= *_i32(a,uint32(l0)+32)
aP=Y+(aO-Z)+1021
C=Fn4328(m,Z,aP)
a=m.M
bi=m.ExcPending
if bi!=0{goto c
}
if C==0{goto w
}
*_i32(a,uint32(l0)+32)=C
*_i32(a,uint32(l0)+40)=C+aP
aQ=C+(A-Z)
*_i32(a,uint32(l0)+36)=aQ
aR=aQ
goto af
ag:base.MemoryCopy(m,aR,c,B)
goto ah
R:aa= *_i32(a,uint32(l0)+32)
aU=aT-aa+1027
E=Fn4328(m,aa,aU)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if E==0{goto v
}
*_i32(a,uint32(l0)+32)=E
*_i32(a,uint32(l0)+40)=E+aU
aV=E+(D-aa)
*_i32(a,uint32(l0)+36)=aV
ab=aV
goto S
l:bo= *_i32(a,uint32(l0)+36)
H=bo
goto q
m:ag= *_i32(a,uint32(l0)+32)
aX=l+(aW-ag)+1024
G=Fn4328(m,ag,aX)
a=m.M
bp=m.ExcPending
if bp!=0{goto c
}
if G==0{goto u
}
*_i32(a,uint32(l0)+32)=G
*_i32(a,uint32(l0)+40)=G+aX
aY=G+(af-ag)
*_i32(a,uint32(l0)+36)=aY
aZ=aY
goto n
o:base.MemoryCopy(m,aZ,o,l)
goto p
r:ah= *_i32(a,uint32(l0)+32)
a2=a1-ah+1024
I=Fn4328(m,ah,a2)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if I==0{goto t
}
*_i32(a,uint32(l0)+32)=I
*_i32(a,uint32(l0)+40)=I+a2
a3=I+(H-ah)
*_i32(a,uint32(l0)+36)=a3
a4=a3
goto s
}
func Fn4533(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,p,f,d,q,r,s,t,u,v,g,e,w,x,y,z int32
var A,B,C,D,h,i,j,k,E,l,n,F,o,b int32
_,_=p,B
if l0==92{goto c
}
if l0==39{goto c
}
if l0==34{goto c
}
if 92<uint32(l0-33){goto c
}
if l4&1!=0{return l0+65248
}
c:if l4&2==0{goto r
}
if!(25<uint32(l0&-33-65)){return l0+65248
}
r:if 9<uint32(l0-48){goto s
}
if l4&4!=0{return l0+65248
}
s:if l0!=32{goto t
}
if l4&8!=0{return 12288
}
t:if l4&48==0{goto g
}
c=l0-65377
p=base.B2i32(62<uint32(c))
if 62<uint32(c){goto k
}
f=65552
if l4&f!=f{goto k
}
d=l0-65376
if 62<uint32(l1-65377){goto d
}
if l1==65438{goto u
}
if l1!=65439{goto d
}
if 4<uint32(l0-65418){goto d
}
t=1
*_u8(a,uint32(l2))=uint8(t)
u=int32(*_u8(a,uint32(d)+uint32(_consts[24])))
return u+12290
g:if l4&64==0{goto e
}
h=65509
if l0<=125{goto v
}
if l0!=126{goto w
}
x:return 65507
k:if 62<uint32(c){goto l
}
g=65568
if l4&g!=g{goto l
}
e=l0-65376
if 62<uint32(l1-65377){goto f
}
if l1==65438{goto y
}
if l1!=65439{goto f
}
if 4<uint32(l0-65418){goto f
}
y=1
*_u8(a,uint32(l2))=uint8(y)
z=int32(*_u8(a,uint32(e)+uint32(_consts[25])))
return z+12290
d:v=int32(*_u8(a,uint32(d)+uint32(_consts[24])))
return v|12288
u:if base.B2i32(4<uint32(l0-65418))&base.B2i32(15<=uint32(l0-65398))==0{goto z
}
if d!=19{goto d
}
s=1
*_u8(a,uint32(l2))=uint8(s)
return 12532
z:q=1
*_u8(a,uint32(l2))=uint8(q)
r=int32(*_u8(a,uint32(d)+uint32(_consts[24])))
return r+12289
l:B=base.B2i32(62<uint32(c))
if 62<uint32(c){goto m
}
if l4&16==0{goto m
}
C=int32(*_u8(a,uint32(l0)+uint32(_consts[26])))
return C|12288
f:A=int32(*_u8(a,uint32(e)+uint32(_consts[25])))
return A|12288
y:if base.B2i32(4<uint32(l0-65418))&base.B2i32(15<=uint32(l0-65398))!=0{goto f
}
w=1
*_u8(a,uint32(l2))=uint8(w)
x=int32(*_u8(a,uint32(e)+uint32(_consts[25])))
return x+12289
m:if 62<uint32(c){goto g
}
if l4&32==0{goto g
}
D=int32(*_u8(a,uint32(l0)+uint32(_consts[27])))
return D|12288
a:return b
e:if l4&3840==0{goto h
}
i=l4&256
if l0==65340{goto b
}
if l0==65287{goto b
}
if l0==65282{goto b
}
if 92<uint32(l0-65281){goto b
}
if i==0{goto b
}
return l0-65248
A:if l0==92{b=h
goto a
}
goto e
B:return 8221
C:return 8217
v:switch l0-34{case 0:goto B
case 1,2,3,4:goto e
case 5:goto C
default:goto A
}
w:if l0==165{b=h
goto a
}
if l0!=8254{goto e
}
goto x
h:if l4&12288==0{goto i
}
if 83<uint32(l0-12449){goto n
}
if l4&4096==0{goto n
}
j=l0<<1
k=int32(*_u8(a,uint32(j)+uint32(_consts[28])))
if k!=0{goto D
}
E:E=int32(*_u8(a,uint32(j)+uint32(_consts[29])))
return E|65280
b:if l4&512==0{goto F
}
if base.B2i32(25<uint32(l0-65345))&base.B2i32(26<=uint32(l0-65313))==0{return l0-65248
}
F:if 9<uint32(l0-65296){goto G
}
if l4&1024!=0{return l0-65248
}
G:if l0!=12288{goto H
}
if l4&2048!=0{return 32
}
H:if l0!=8722{goto h
}
if i==0{goto h
}
return 45
i:if l4&32896==0{goto j
}
if l4&128==0{goto o
}
if base.B2i32(1<uint32(l0-12445))&base.B2i32(83<=uint32(l0-12353))!=0{goto o
}
return l0+96
n:if 82<uint32(l0-12353){goto p
}
if l4&8192==0{goto p
}
l=l0<<1
n=int32(*_u8(a,uint32(l)+uint32(_consts[30])))
if n!=0{goto I
}
J:F=int32(*_u8(a,uint32(l)+uint32(_consts[31])))
return F|65280
D: *_i32(a,uint32(l3))=k|65280
goto E
p:switch l0-12289{case 0:b=65380
goto a
case 1:goto K
case 2,3,4,5,6,7,8,9,10:goto i
case 11:goto L
case 12:goto M
default:}
switch l0-12443{case 0:goto N
case 1:goto O
default:}
switch l0-12539{case 0:goto P
case 1:goto Q
default:goto i
}
I: *_i32(a,uint32(l3))=n|65280
goto J
P:return 65381
Q:return 65392
O:return 65439
N:return 65438
M:return 65379
L:return 65378
K:return 65377
j:if l4&16384==0{goto R
}
o=92
switch l0-65507{case 0:goto q
case 1:goto S
case 2:b=o
goto a
default:}
if l0==8254{goto q
}
if l0==65340{b=o
goto a
}
S:switch l0&-2-8216{case 0:b=39
goto a
default:case 4:goto T
}
return l0
o:if l4&32768==0{goto j
}
if base.B2i32(1<uint32(l0-12541))&base.B2i32(83<=uint32(l0-12449))!=0{goto j
}
return l0-96
R:return l0
T:b=34
goto a
q:return 126
}
func Fn4572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,P,e,d,c,j,q,r,s,Q,R,S,g,v,w,x int32
var T,U,y,z,A,V,B,C,W,D,X,E,F,ai,Y,Z int32
var aa,n,h,i,ab,G,ac,b,ad,aj,H,ae,I,J,af,K int32
var ag,L,N,ak,O,ah,al,am,f,o,k,l,t,p int32
u= *_i32(a,uint32(l0))
P= *_i32(a,uint32(l1))
e=u+P
if P==0{goto g
}
if uint32(l3)<2{goto g
}
d=u
c=l2
k:j=d+1
q=int32(*_u8(a,uint32(d)))
r=base.I32_extend8_s(q)
if 0<=r{goto l
}
if uint32((r+95)&255)<=93{goto m
}
if r!= -114{goto h
}
if uint32(e)<=uint32(j){goto h
}
Z=int32(*_u8(a,uint32(d)+1))
if 63<=uint32((Z+95)&255){goto n
}
aa=Z+65216
o: *_i32(a,uint32(c))=aa
k=d+2
l=c+4
i:if uint32(e)<=uint32(k){t=l
p=k
goto e
}
if uint32(l)<uint32(l2+l3<<2-4){d=k
c=l
goto k
}
t=l
p=k
e: *_i32(a,uint32(l0))=p
*_i32(a,uint32(l1))=e-p
return(t-l2)>>2
g:t=l2
p=u
goto e
c:k=o
l=c+4
goto i
l: *_i32(a,uint32(c))=q
o=j
goto c
b: *_i32(a,uint32(c))= -1
o=f
goto c
p:ah=x<<1& -4
al=int32(*_u16(a,uint32(ah)+uint32(_consts[32])))
*_i32(a,uint32(c))=al
am=int32(*_u16(a,uint32(ah)+uint32(_consts[33])))
*_i32(a,uint32(c)+4)=am
k=s
l=c+8
goto i
m:if j==e{goto q
}
s=d+2
Q=int32(*_u8(a,uint32(d)+1))
if uint32((Q+1)&255)<=161{f=s
goto b
}
R=Q-128
S=R+q<<8
g=S-32768
if uint32(S-42103)<5{goto d
}
if uint32(g-9591)<8{goto d
}
if g==9848{goto d
}
if g==11076{goto d
}
if g&32632==11080{goto d
}
if 1<uint32(g-11109){goto r
}
d:v=0
w=24
s:x=v+w
T=int32(uint32(x)>>1)
U=int32(*_u16(a,uint32(x&-2)+uint32(_consts[34])))
if g<U{goto t
}
if uint32(g)<=uint32(U){goto p
}
y=T+1
z=w
u:if y<=z{v=y
w=z
goto s
}
r:A=q*94+R-15167
V=int32(*_u16(a,uint32(A<<1)+uint32(_consts[35])))
if V!=0{goto v
}
B=0
C=302
w:W=B+C
D=int32(uint32(W)>>1)
X=int32(*_u16(a,uint32(W&-2)+uint32(_consts[36])))
if A<X{goto x
}
if uint32(A)<=uint32(X){goto y
}
E=D+1
F=C
z:if E<=F{B=E
C=F
goto w
}
*_i32(a,uint32(c))= -1
o=s
goto c
q: *_i32(a,uint32(c))= -1
t=c+4
p=e
goto e
t:y=v
z=T-1
goto u
v:Y=V
A: *_i32(a,uint32(c))=Y
o=s
goto c
y:ai=int32(*_u16(a,uint32(D<<1)+uint32(_consts[37])))
Y=ai|131072
goto A
x:E=B
F=D-1
goto z
h:if r!= -113{f=j
goto b
}
if uint32(e)<=uint32(j){f=j
goto b
}
n=d+2
h=int32(*_u8(a,uint32(d)+1))
i=h-161
if int32(1)<<(uint(i)%32)&157!=0{goto B
}
ab=0
C:if ab==0{goto D
}
if uint32(e)<=uint32(n){f=n
goto b
}
E:G=d+3
ac=int32(*_u8(a,uint32(d)+2))
if 93<uint32((ac+95)&255){f=G
goto b
}
if base.B2i32(i!=1)&base.B2i32(uint32(h)<166)!=0{goto f
}
if h&252==172{goto f
}
if uint32((h+18)&255)<17{goto f
}
if i!=7{f=G
goto b
}
f:switch i{case 0,7:b=base.B2i32(i!=0)
goto a
default:case 2,3,4:goto F
case 11:goto G
case 12:goto H
case 13:goto I
case 14:goto J
case 77:goto K
case 78:goto L
case 79:goto M
case 80:goto N
case 81:goto O
case 82:goto P
case 83:goto Q
case 84:goto R
case 85:goto S
case 86:goto T
case 87:goto U
case 88:goto V
case 89:goto W
case 90:goto X
case 91:goto Y
case 92:goto Z
case 93:goto aa
}
b=26
a:ad=1
aj=int32(*_u16(a,uint32(b<<(uint(ad)%32))+uint32(_consts[38])))
H=(b+h-aj)*94+(ac-161)-6298
ae=int32(*_u16(a,uint32(H<<(uint(ad)%32))+uint32(_consts[35])))
if ae!=0{O=ae
goto j
}
I=0
J=302
ab:af=I+J
K=int32(uint32(af)>>1)
ag=int32(*_u16(a,uint32(af&-2)+uint32(_consts[36])))
if uint32(H)<uint32(ag){goto ac
}
if uint32(H)<=uint32(ag){goto ad
}
L=K+1
N=J
ae:if L<=N{I=L
J=N
goto ab
}
O= -1
j: *_i32(a,uint32(c))=O
o=G
goto c
n:aa= -1
goto o
B:ab=base.B2i32(uint32(i)<=7)
goto C
D:if base.B2i32(h&252!=172)&base.B2i32(16<uint32((h+18)&255))!=0{f=n
goto b
}
if uint32(n)<uint32(e){goto E
}
f=n
goto b
F:b=i
goto a
aa:b=25
goto a
Z:b=24
goto a
Y:b=23
goto a
X:b=22
goto a
W:b=21
goto a
V:b=20
goto a
U:b=19
goto a
T:b=18
goto a
S:b=17
goto a
R:b=16
goto a
Q:b=15
goto a
P:b=14
goto a
O:b=13
goto a
N:b=12
goto a
M:b=11
goto a
L:b=10
goto a
K:b=9
goto a
J:b=8
goto a
I:b=7
goto a
H:b=6
goto a
G:b=5
goto a
ad:ak=int32(*_u16(a,uint32(K<<1)+uint32(_consts[37])))
O=ak|131072
goto j
ac:L=I
N=K-1
goto ae
}
func Fn6471(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,c,Y,d,Z,aa,l,ab,ac,n,ad,ae,o,af,ag,p int32
var ah,ai,aj,ak,al,q,am,an,g,H,ao,I,ap,r,aq,h int32
var ar,as,at,au,e,av,i,J,aw,K,ax,s,ay,az,L,N int32
var aA,aB,aC,aD,aE,t,aF,aG,O,aH,P,aI,aJ,aK,aL,aM int32
var u,aN,aO,Q,aP,aQ,aR,v,aS,aT,w,aU,aV,x,aW,aX int32
var y,aY,aZ,z,a0,a1,a2,b int32
var R,S,a3,a4,A,a5,a6,T,a7,a8,U,a9,ba,B,bb,bc int64
var V,W,bd,be,X,bf,bg,j,bh,bi,C,bj,bk,D,bl,bm int64
var E,bn,bo,F,bp,bq,G int64
var br,bs,k float64
_=aA
f=m.G0
c=f+ -64
m.G0=c
Y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+20)=f+ -12
*_i32(a,uint32(c)+16)=f+ -8
d=2
Z=Fn11538(m,Y,8391719,f+-48)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z== -1{b=d
goto a
}
R= *_i64(a,uint32(c)+56)
S=R-1
if uint64(S)<=14{goto f
}
*_i64(a,uint32(c))=R
Fn10898(m,0,2,9574521,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
b=d
a: *_i32(a,uint32(l1)+8)=b
m.G0=c- -64
return
b:return
f:switch base.I32_wrap_i64(S)-1{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 8:goto o
case 9:goto p
case 10:goto q
case 11:goto r
case 12:goto s
case 13:goto t
default:}
l= *_i32(a,uint32(c)+52)
ab=int32(*_u8(a,uint32(l)+8))
if ab==4{goto u
}
a4=Fn13641(m,l,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
A=a4
v:if 4<uint64(A){b=d
goto a
}
*_u32(a,uint32(l2)+112)=uint32(A)
b=3
goto a
s:z= *_i32(a,uint32(c)+52)
a0=int32(*_u8(a,uint32(z)+8))
if a0==4{goto w
}
bq=Fn13641(m,z,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
G=bq
x:if G<0{b=d
goto a
}
*_i64(a,uint32(l2)+72)=G*1000
b=3
goto a
r:y= *_i32(a,uint32(c)+52)
aY=int32(*_u8(a,uint32(y)+8))
if aY==4{goto y
}
bo=Fn13641(m,y,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
F=bo
z:if F<0{b=d
goto a
}
*_i64(a,uint32(l2)+64)=F*1000
b=3
goto a
q:x= *_i32(a,uint32(c)+52)
aW=int32(*_u8(a,uint32(x)+8))
if aW==4{goto A
}
bm=Fn13641(m,x,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
E=bm
B:if 6<uint64(E){b=d
goto a
}
*_u32(a,uint32(l2)+56)=uint32(E)
b=3
goto a
p:w= *_i32(a,uint32(c)+52)
aU=int32(*_u8(a,uint32(w)+8))
if aU==4{goto C
}
bk=Fn13641(m,w,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
D=bk
D:if D<0{b=d
goto a
}
*_u32(a,uint32(l2)+48)=uint32(D)
b=3
goto a
j:if l3==0{b=d
goto a
}
v= *_i32(a,uint32(c)+52)
aS=int32(*_u8(a,uint32(v)+8))
if aS==4{goto E
}
bi=Fn13641(m,v,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
C=bi
F:if 3<uint64(C){b=d
goto a
}
*_u16(a,uint32(l3)+18)=uint16(C)
b=3
goto a
i:u= *_i32(a,uint32(c)+52)
aN=int32(*_u8(a,uint32(u)+8))
if aN==4{goto G
}
bg=Fn13641(m,u,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
j=bg
H:Q=base.I32_wrap_i64(j)
if 3<uint64(j){goto d
}
switch Q-1{case 0,1:goto d
case 2:goto I
default:}
aP= *_i32(a,uint32(l2)+180)
*_i32(a,uint32(l2)+180)=aP& -2
b=3
goto a
k:aC= *_i32(a,uint32(l2)+8)
aD=int32(*_u8(a,uint32(aC)+20))
if aD==47{goto J
}
K:t= *_i32(a,uint32(c)+52)
aF=int32(*_u8(a,uint32(t)+8))
if aF==4{goto L
}
be=Fn13641(m,t,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
X=be
M:O=base.B2i32(0<X)
*_i32(a,uint32(c)+32)=O
aH=int32(*_u8(a,uint32(l2)+187))
if O==aH{goto N
}
P= *_i32(a,uint32(l2))
if P==0{goto O
}
aI= *_i32(a,uint32(P)+4)
aJ= *_i32(a,uint32(aI))
aK=Fn14030(m,aJ,2147483647,9,f+-32,4)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if aK== -1{b=d
goto a
}
aM= *_i32(a,uint32(c)+32)
*_u8(a,uint32(l2)+187)=uint8(base.B2i32(aM!=0))
b=3
goto a
h:s= *_i32(a,uint32(c)+52)
ay=int32(*_u8(a,uint32(s)+8))
if ay==5{goto P
}
bs=Fn13654(m,s)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
k=bs
Q: *_f64(a,uint32(l2)+32)=k
L=3
N= *_i32(a,uint32(l2))
if N==0{b=L
goto a
}
W=base.I64_trunc_sat_f64_s(k)
*_i64(a,uint32(c)+32)=W
*_i64(a,uint32(c)+40)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(k,base.F64_convert_i64_s(W)),float64(1e+06))))
aA=Fn11214(m,N,4,0,f+-32)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
b=L
goto a
g:g= *_i32(a,uint32(l2)+136)
if g!=0{goto R
}
S:r= *_i32(a,uint32(c)+52)
aq=int32(*_u8(a,uint32(r)+8))
if aq==6{goto T
}
at=Fn13655(m,r)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
e=at
e:av= *_i32(a,uint32(e)+16)
if av!=0{goto U
}
i=3
J= *_i32(a,uint32(e)+4)
if J&64!=0{b=i
goto a
}
aw= *_i32(a,uint32(e))
K=aw-1
*_i32(a,uint32(e))=K
if K!=0{b=i
goto a
}
if J&128!=0{goto V
}
Fn11415(m,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
b=i
goto a
n:q= *_i32(a,uint32(c)+52)
am=int32(*_u8(a,uint32(q)+8))
if am==4{goto W
}
bc=Fn13641(m,q,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
V=bc
X: *_u32(a,uint32(l2)+124)=uint32(V)
b=3
goto a
t:aj= *_i32(a,uint32(c)+52)
ak=Fn13668(m,aj)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
*_u8(a,uint32(l2)+116)=uint8(ak)
b=3
goto a
l:p= *_i32(a,uint32(c)+52)
ah=int32(*_u8(a,uint32(p)+8))
if ah==4{goto Y
}
ba=Fn13641(m,p,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
B=ba
Z:if B&-3!=0{b=d
goto a
}
*_u32(a,uint32(l2)+120)=uint32(B)
b=3
goto a
o:o= *_i32(a,uint32(c)+52)
af=int32(*_u8(a,uint32(o)+8))
if af==4{goto aa
}
a8=Fn13641(m,o,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
U=a8
ab: *_u8(a,uint32(l2)+186)=uint8(base.B2i32(U!=0))
b=3
goto a
m:n= *_i32(a,uint32(c)+52)
ad=int32(*_u8(a,uint32(n)+8))
if ad==4{goto ac
}
a6=Fn13641(m,n,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
T=a6
ad: *_u8(a,uint32(l2)+185)=uint8(base.B2i32(T!=0))
b=3
goto a
u:a3= *_i64(a,uint32(l))
A=a3
goto v
ac:a5= *_i64(a,uint32(n))
T=a5
goto ad
aa:a7= *_i64(a,uint32(o))
U=a7
goto ab
Y:a9= *_i64(a,uint32(p))
B=a9
goto Z
W:bb= *_i64(a,uint32(q))
V=bb
goto X
R:H= *_i32(a,uint32(g)+4)
if H&64!=0{goto c
}
ao= *_i32(a,uint32(g))
I=ao-1
*_i32(a,uint32(g))=I
if I!=0{goto c
}
if H&128!=0{goto ae
}
Fn11415(m,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
c: *_i32(a,uint32(l2)+136)=0
goto S
ae:Fn38023(m,g)
a=m.M
goto c
T:h= *_i32(a,uint32(r))
ar=int32(*_u8(a,uint32(h)+4))
if ar&64!=0{e=h
goto e
}
as= *_i32(a,uint32(h))
*_i32(a,uint32(h))=as+1
e=h
goto e
U: *_i32(a,uint32(l2)+136)=e
b=3
goto a
V:Fn38023(m,e)
a=m.M
b=i
goto a
P:br= *_f64(a,uint32(s))
k=br
goto Q
J:aE= *_i32(a,uint32(l2)+12)
if aE<=0{b=d
goto a
}
goto K
L:bd= *_i64(a,uint32(t))
X=bd
goto M
N:b=3
goto a
O:b=3
goto a
G:bf= *_i64(a,uint32(u))
j=bf
goto H
d:if 2<uint64(j){b=d
goto a
}
aR= *_i32(a,uint32(l2)+180)
*_i32(a,uint32(l2)+180)=aR|Q
b=3
goto a
I:aQ= *_i32(a,uint32(l2)+180)
*_i32(a,uint32(l2)+180)=aQ& -3
b=3
goto a
E:bh= *_i64(a,uint32(v))
C=bh
goto F
C:bj= *_i64(a,uint32(w))
D=bj
goto D
A:bl= *_i64(a,uint32(x))
E=bl
goto B
y:bn= *_i64(a,uint32(y))
F=bn
goto z
w:bp= *_i64(a,uint32(z))
G=bp
goto x
}
func Fn7056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aV,b,aW,d,Q,k,aX,l,aY,aZ,R,a0,S,T,U,V int32
var a1,W,n,a2,o,a3,a4,X,a5,Y,Z,aa,ab,a6,ac,a7 int32
var a8,c,a9,g,p,ad,q,ba,r,bb,bc,ae,bd,s,af,ag int32
var ah,ai,h,be,bf,bg,bh,aj,bi,bj,ak,bk,al,bl,am,t int32
var bm,u,bn,v,bo,bp,bq,w,an,br,bs,bt,ao,x,ap,y int32
var bu,z,bv,bw,aq,bx,ar,as,at,au,by,bz,bA,bB,bC,bD int32
var bE,A,av,B,bF,C,bG,bH,aw,bI,ax,e,ay,az,bJ,bK int32
var D,E,F,i,bL,bM,bN,aA,bO,aB,aC,aD,G,bP,bQ,bR int32
var aE,bS,aF,aG,aH,bT,bU,f,H,bV,aI,I,aJ,J,bW,K int32
var bX,bY,aK,bZ,aL,aM,aN,aO,b0,b1,b2,b3,L,b4,j,aP int32
var N,aQ,O,b5,P,b6,b7,aR,b8,aS,aT,aU,b9,ca int32
var cb,cc,cd,ce int64
_,_,_,_,_,_,_,_,_,_,_=aY,a3,bb,bf,bo,bv,bG,bM,bQ,bX,b6
aV=m.G0
b=aV-32
m.G0=b
*_i32(a,uint32(b)+16)=l3
Fn13747(m,l0,9607458,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d= *_i32(a,uint32(l0))
if l4==0{goto h
}
if d==0{goto i
}
W= *_i32(a,uint32(d)+16)
n=W+11
a2= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(a2){Y=d
Z=n
aa=W
goto j
}
o=n
k:a3=Fn13743(m,l0,o,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
X= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(X)+16)
Y=X
Z=o
aa=a5
j:ab=Y+aa
a6= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(ab)+27)=a6
cc= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(ab)+20)=cc
ac=Z
l:a7= *_i32(a,uint32(l0))
*_i32(a,uint32(a7)+16)=ac
a8= *_i32(a,uint32(l2)+8)
if a8&33554431==0{goto c
}
cd= *_i64(a,uint32(l2)+4)
*_i64(a,uint32(b)+8)=cd
c=Fn11835(m,b+8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
g= *_i32(a,uint32(c)+16)
p= *_i32(a,uint32(l0))
if p!=0{goto m
}
r=g
n:bb=Fn13743(m,l0,r,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ae= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(ae)+16)
s=r
af=ae
ag=bd
o:if g!=0{goto p
}
q:ai= *_i32(a,uint32(l0))
*_i32(a,uint32(ai)+16)=s
h=s+1
be= *_i32(a,uint32(l0)+4)
if uint32(be)<=uint32(h){goto r
}
aj=ai
s:bi=32
*_u8(a,uint32(h+aj+19))=uint8(bi)
bj= *_i32(a,uint32(l0))
*_i32(a,uint32(bj)+16)=h
ak= *_i32(a,uint32(c)+4)
if ak&64!=0{goto c
}
bk= *_i32(a,uint32(c))
al=bk-1
*_i32(a,uint32(c))=al
if al!=0{goto c
}
if ak&128!=0{goto t
}
Fn11415(m,c)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c:am= *_i32(a,uint32(l2)+8)
if am&100663296!=0{goto u
}
ao=am
v:if ao&134217728!=0{goto w
}
x:bB= *_i32(a,uint32(l2))
*_i32(a,uint32(b))=bB
Fn13747(m,l0,9200720,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if l4!=0{goto b
}
bD=int32(*_u8(a,uint32(l2)+11))
if bD&8!=0{goto b
}
bE=int32(*_u8(a,uint32(l1)))
if bE==1{goto y
}
bU= *_i32(a,uint32(l1)+68)
f=bU
z:H=int32(*_u8(a,uint32(f+24)))
if base.B2i32(2<=uint32(H-63))&base.B2i32(H!=164)==0{goto A
}
B:f=f+28
goto z
a:return
h:if d==0{goto C
}
Q= *_i32(a,uint32(d)+16)
k=Q+11
aX= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(aX){S=d
T=k
U=Q
goto D
}
l=k
E:aY=Fn13743(m,l0,l,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
R= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(R)+16)
S=R
T=l
U=a0
D:V=S+U
a1= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(V)+27)=a1
cb= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(V)+20)=cb
ac=T
goto l
C:l=11
goto E
i:o=11
goto k
m:ad= *_i32(a,uint32(p)+16)
q=ad+g
ba= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(ba){s=q
af=p
ag=ad
goto o
}
r=q
goto n
p:ah=20
base.MemoryCopy(m,af+ag+ah,c+ah,g)
goto q
r:bf=Fn13743(m,l0,h,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(l0))
aj=bh
goto s
t:Fn38023(m,c)
a=m.M
goto c
u:t= *_i32(a,uint32(l0))
if t==0{goto F
}
bm= *_i32(a,uint32(t)+16)
u=bm+1
bn= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(bn){w=u
an=t
goto G
}
v=u
H:bo=Fn13743(m,l0,v,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(l0))
w=v
an=bq
G:br=38
*_u8(a,uint32(w+an+19))=uint8(br)
bs= *_i32(a,uint32(l0))
*_i32(a,uint32(bs)+16)=w
bt= *_i32(a,uint32(l2)+8)
ao=bt
goto v
F:v=1
goto H
w:x= *_i32(a,uint32(l0))
if x==0{goto I
}
ap= *_i32(a,uint32(x)+16)
y=ap+3
bu= *_i32(a,uint32(l0)+4)
if uint32(y)<uint32(bu){ar=x
as=y
at=ap
goto J
}
z=y
K:bv=Fn13743(m,l0,z,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
aq= *_i32(a,uint32(l0))
bx= *_i32(a,uint32(aq)+16)
ar=aq
as=z
at=bx
J:au=ar+at
by=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
*_u8(a,uint32(au)+22)=uint8(by)
bz=int32(*(*uint16)(unsafe.Add(a,_consts[44])))
*_u16(a,uint32(au)+20)=uint16(bz)
bA= *_i32(a,uint32(l0))
*_i32(a,uint32(bA)+16)=as
goto x
I:z=3
goto K
e:b9=23840
*_u16(a,uint32(aS+aU)+20)=uint16(b9)
ca= *_i32(a,uint32(l0))
*_i32(a,uint32(ca)+16)=aT
m.G0=b+32
return
f:b6=Fn13743(m,l0,P,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aR= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(aR)+16)
aS=b8
aT=P
aU=aR
goto e
g:O=N+2
b5= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(b5){aS=N
aT=O
aU=aQ
goto e
}
P=O
goto f
d:aP= *_i32(a,uint32(l0))
*_i32(a,uint32(aP)+16)=j
N=j
aQ=aP
goto g
b:L= *_i32(a,uint32(l0))
if L==0{goto L
}
b4= *_i32(a,uint32(L)+16)
N=b4
aQ=L
goto g
y:A= *_i32(a,uint32(l0))
if A==0{goto M
}
av= *_i32(a,uint32(A)+16)
B=av+3
bF= *_i32(a,uint32(l0)+4)
if uint32(B)<uint32(bF){ax=A
e=B
ay=av
goto N
}
C=B
O:bG=Fn13743(m,l0,C,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aw= *_i32(a,uint32(l0))
bI= *_i32(a,uint32(aw)+16)
ax=aw
e=C
ay=bI
N:az=ax+ay
bJ=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
*_u8(a,uint32(az)+22)=uint8(bJ)
bK=int32(*(*uint16)(unsafe.Add(a,_consts[46])))
*_u16(a,uint32(az)+20)=uint16(bK)
D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+16)=e
E= *_i32(a,uint32(l2)+12)
if E!=0{goto P
}
G=e+9
bP= *_i32(a,uint32(l0)+4)
if uint32(bP)<=uint32(G){goto Q
}
aF=D
aG=e
R:aH=aG+aF
bT=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
*_u8(a,uint32(aH)+28)=uint8(bT)
ce= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(aH)+20)=ce
j=G
goto d
M:C=3
goto O
P:F= *_i32(a,uint32(E)+16)
i=F+e
bL= *_i32(a,uint32(l0)+4)
if uint32(bL)<=uint32(i){goto S
}
aB=e
aC=D
T:if F==0{j=i
goto d
}
aD=20
base.MemoryCopy(m,aB+aC+aD,E+aD,F)
j=i
goto d
S:bM=Fn13743(m,l0,i,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aA= *_i32(a,uint32(l0))
bO= *_i32(a,uint32(aA)+16)
aB=bO
aC=aA
goto T
Q:bQ=Fn13743(m,l0,G,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aE= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(aE)+16)
aF=aE
aG=bS
goto R
U:if H!=64{goto b
}
aI= *_i32(a,uint32(f+8))
if aI==0{goto b
}
I= *_i32(a,uint32(l0))
if I==0{goto V
}
aJ= *_i32(a,uint32(I)+16)
J=aJ+3
bW= *_i32(a,uint32(l0)+4)
if uint32(J)<uint32(bW){aL=I
aM=J
aN=aJ
goto W
}
K=J
X:bX=Fn13743(m,l0,K,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aK= *_i32(a,uint32(l0))
bZ= *_i32(a,uint32(aK)+16)
aL=aK
aM=K
aN=bZ
W:aO=aL+aN
b0=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
*_u8(a,uint32(aO)+22)=uint8(b0)
b1=int32(*(*uint16)(unsafe.Add(a,_consts[46])))
*_u16(a,uint32(aO)+20)=uint16(b1)
b2= *_i32(a,uint32(l0))
*_i32(a,uint32(b2)+16)=aM
Fn7093(m,l0,aI)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
A:bV= *_i32(a,uint32(f+4))
if bV==l3+1{goto U
}
goto B
V:K=3
goto X
L:P=2
goto f
}
func Fn7301(m*base.Module,l0 int32,l1 int32){a:=m.M
var aN,b,aO,aP,aQ,d,J,aR,aS,K,aT,L,aU,aV,i,aW int32
var N,aX,O,aY,P,f,j,aZ,a0,a1,Q,a2,R,S,T,U int32
var k,a3,a4,a5,V,a6,W,X,a7,r,Y,a8,a9,s,ba,bb int32
var Z,bc,aa,ab,ac,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,l int32
var t,bn,ad,u,n,v,ae,w,bo,x,bp,bq,af,br,o,ag int32
var ah,ai,aj,y,bs,bt,bu,ak,bv,al,am,an,bw,bx,by,bz int32
var ao,bA,z,ap,A,bB,B,bC,bD,aq,bE,ar,as,at,au,av int32
var aw,bF,bG,p,bH,bI,bJ,ax,bK,ay,C,az,D,bL,E,bM int32
var bN,aA,bO,aB,aC,q,aD,F,bP,bQ,bR,aE,bS,aF,aG,bT int32
var G,aH,bU,c,e,bV,bW,bX,h,bY,bZ,g,b0,aI,aJ,aK int32
var aL,b1,b2,H,I,b3,aM int32
var b4 int64
_,_,_,_,_,_,_,_,_,_=aU,a0,a4,ba,bp,bt,bC,bH,bM,bQ
aN=m.G0
b=aN-32
m.G0=b
aO= *_i32(a,uint32(l0)+28)
if aO!=0{goto h
}
aQ= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(aQ-16))
if d==0{goto i
}
*_i64(a,uint32(b)+24)=0
L=12
aU=Fn13743(m,b+24,L,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
i= *_i32(a,uint32(b)+24)
aW= *_i32(a,uint32(i)+16)
N=i+aW
aX= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(N)+28)=aX
b4= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(N)+20)=b4
O=12
*_i32(a,uint32(i)+16)=O
aY= *_i32(a,uint32(d)+4)
P= *_i32(a,uint32(aY))
f= *_i32(a,uint32(P)+16)
j=f+O
aZ= *_i32(a,uint32(b)+28)
if uint32(aZ)<=uint32(j){goto j
}
R=i
S=L
k:if f!=0{goto l
}
m:U= *_i32(a,uint32(b)+24)
*_i32(a,uint32(U)+16)=j
k=f+14
a3= *_i32(a,uint32(b)+28)
if uint32(a3)<=uint32(k){goto n
}
W=j
X=U
o:a7=23840
*_u16(a,uint32(W+X)+20)=uint16(a7)
r= *_i32(a,uint32(b)+24)
*_i32(a,uint32(r)+16)=k
Y= *_i32(a,uint32(b)+28)
a8= *_i32(a,uint32(d)+4)
a9= *_i32(a,uint32(a8)+24)
if a9!=0{goto p
}
p=f+15
if uint32(Y)<=uint32(p){goto q
}
ax=r
r:bK=10
*_u8(a,uint32(p+ax+19))=uint8(bK)
G=p
s:aH= *_i32(a,uint32(b)+24)
bU=0
*_u8(a,uint32(aH+G)+20)=uint8(bU)
*_i32(a,uint32(aH)+16)=G
c= *_i32(a,uint32(b)+24)
e= *_i32(a,uint32(c)+16)
bV= *_i32(a,uint32(b)+28)
if uint32(bV)<=uint32(e){goto t
}
bW=int32(*_u8(a,uint32(c)+4))
if bW&64!=0{goto c
}
bX= *_i32(a,uint32(c))
if bX!=1{goto c
}
h=Fn11467(m,c,1,e,24)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=e
bZ= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=bZ& -513
H=h
d: *_i32(a,uint32(b)+28)=e
I=H
u: *_i32(a,uint32(l1))=I
b3= *_i32(a,uint32(I)+4)
if b3&64!=0{goto v
}
aM=262
w: *_i32(a,uint32(l1)+8)=aM
b:m.G0=b+32
return
h:Fn11501(m)
a=m.M
aP=m.ExcPending
if aP==0{goto b
}
a:return
i:J= *(*int32)(unsafe.Add(a,_consts[2]))
if J!=0{goto x
}
y:K=0
Fn13876(m,K,8521472,K)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
x:aR= *_i32(a,uint32(J)+16)
aS= *(*int32)(unsafe.Add(a,_consts[51]))
if aR==aS{goto b
}
goto y
j:a0=Fn13743(m,b+24,j,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Q= *_i32(a,uint32(b)+24)
a2= *_i32(a,uint32(Q)+16)
R=Q
S=a2
goto k
l:T=20
base.MemoryCopy(m,R+S+T,P+T,f)
goto m
n:a4=Fn13743(m,b+24,k,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
V= *_i32(a,uint32(b)+24)
a6= *_i32(a,uint32(V)+16)
W=a6
X=V
goto o
e: *_i32(a,uint32(aB+aC)+20)=175972384
aD= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aD)+16)=q
F=q+2
bP= *_i32(a,uint32(b)+28)
if uint32(bP)<=uint32(F){goto z
}
aF=aD
aG=q
A:bT=2685
*_u16(a,uint32(aF+aG)+20)=uint16(bT)
G=F
goto s
f:bM=Fn13743(m,b+24,E,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aA= *_i32(a,uint32(b)+24)
bO= *_i32(a,uint32(aA)+16)
aB=bO
aC=aA
q=E
goto e
g:az= *_i32(a,uint32(C)+16)
D=az+4
bL= *_i32(a,uint32(b)+28)
if uint32(D)<uint32(bL){aB=az
aC=C
q=D
goto e
}
E=D
goto f
B:ay= *_i32(a,uint32(b)+24)
if ay!=0{C=ay
goto g
}
E=4
goto f
p:s=f+17
if uint32(Y)<=uint32(s){goto C
}
aa=r
ab=k
D:ac=ab+aa
bd=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
*_u8(a,uint32(ac)+22)=uint8(bd)
be=int32(*(*uint16)(unsafe.Add(a,_consts[53])))
*_u16(a,uint32(ac)+20)=uint16(be)
bf= *_i32(a,uint32(b)+24)
*_i32(a,uint32(bf)+16)=s
bg= *_i32(a,uint32(d)+4)
bh= *_i32(a,uint32(bg)+24)
*_i32(a,uint32(b)+16)=bh
Fn13747(m,b+24,9720564,b+16)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(d)+4)
bk= *_i32(a,uint32(bj)+24)
if bk==0{goto B
}
bl=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
bm=int32(*(*uint16)(unsafe.Add(a,_consts[55])))
l=32
t=0
E: *_i32(a,uint32(b))=t
Fn13747(m,b+24,9607438,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ad= *_i32(a,uint32(d)+4)
u= *_i32(a,uint32(ad+l))
if u!=0{goto F
}
ao=ad
G:Fn7093(m,b+24,ao+l+8)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
z= *_i32(a,uint32(b)+24)
if z==0{goto H
}
ap= *_i32(a,uint32(z)+16)
A=ap+3
bB= *_i32(a,uint32(b)+28)
if uint32(A)<uint32(bB){ar=z
as=A
at=ap
goto I
}
B=A
J:bC=Fn13743(m,b+24,B,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aq= *_i32(a,uint32(b)+24)
bE= *_i32(a,uint32(aq)+16)
ar=aq
as=B
at=bE
I:au=ar+at
*_u8(a,uint32(au)+22)=uint8(bl)
*_u16(a,uint32(au)+20)=uint16(bm)
av= *_i32(a,uint32(b)+24)
*_i32(a,uint32(av)+16)=as
aw=t+1
bF= *_i32(a,uint32(d)+4)
bG= *_i32(a,uint32(bF)+24)
if uint32(aw)<uint32(bG){l=l+24
t=aw
goto E
}
C=av
goto g
C:ba=Fn13743(m,b+24,s,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Z= *_i32(a,uint32(b)+24)
bc= *_i32(a,uint32(Z)+16)
aa=Z
ab=bc
goto D
F:n= *_i32(a,uint32(u)+16)
v= *_i32(a,uint32(b)+24)
if v!=0{goto K
}
x=n
L:bp=Fn13743(m,b+24,x,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
af= *_i32(a,uint32(b)+24)
br= *_i32(a,uint32(af)+16)
o=x
ag=af
ah=br
M:if n!=0{goto N
}
O:aj= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aj)+16)=o
y=o+3
bs= *_i32(a,uint32(b)+28)
if uint32(bs)<=uint32(y){goto P
}
al=o
am=aj
Q:an=al+am
bw=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
*_u8(a,uint32(an)+22)=uint8(bw)
bx=int32(*(*uint16)(unsafe.Add(a,_consts[46])))
*_u16(a,uint32(an)+20)=uint16(bx)
by= *_i32(a,uint32(b)+24)
*_i32(a,uint32(by)+16)=y
bz= *_i32(a,uint32(d)+4)
ao=bz
goto G
K:ae= *_i32(a,uint32(v)+16)
w=ae+n
bo= *_i32(a,uint32(b)+28)
if uint32(w)<uint32(bo){o=w
ag=v
ah=ae
goto M
}
x=w
goto L
N:ai=20
base.MemoryCopy(m,ag+ah+ai,u+ai,n)
goto O
P:bt=Fn13743(m,b+24,y,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ak= *_i32(a,uint32(b)+24)
bv= *_i32(a,uint32(ak)+16)
al=bv
am=ak
goto Q
H:B=3
goto J
q:bH=Fn13743(m,b+24,p,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+24)
ax=bJ
goto r
z:bQ=Fn13743(m,b+24,F,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aE= *_i32(a,uint32(b)+24)
bS= *_i32(a,uint32(aE)+16)
aF=aE
aG=bS
goto A
t:I=c
goto u
c:g=Fn11462(m,(e+28)&-8)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(g)+16)=e
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
aI= *_i32(a,uint32(c)+16)
if uint32(e)<uint32(aI){goto R
}
aJ=aI
S:aK=aJ+1
if aK!=0{goto T
}
U:b1=int32(*_u8(a,uint32(c)+4))
if b1&64!=0{H=g
goto d
}
b2= *_i32(a,uint32(c))
*_i32(a,uint32(c))=b2-1
H=g
goto d
R:aJ=e
goto S
T:aL=20
base.MemoryCopy(m,g+aL,c+aL,aK)
goto U
v:aM=6
goto w
}
func Fn8600(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,g,c,w,S,aV,T,U,V,W,aW,aX,b,aY,n,aZ int32
var a0,a1,a2,a3,a4,d,a5,X,x,y,z,A,a6,Y,a7,a8 int32
var a9,Z,ba,o,aa,bb,ab,bc,bd,be,ac,bf,D,ad,bg,h int32
var ae,bh,af,bi,bj,bk,bl,ag,ah,bm,bn,E,ai,i,B,aj int32
var bo,ak,bp,al,bq,am,an,ao,j,p,ap,aq,k,ar,as,at int32
var br,bs,au,av,aw,F,ax,l,q,G,ay,bt,bu,r,H,az int32
var bv,aA,bw,aB,I,aC,s,bx,by,f,bz,aD,J,K,aE,aF int32
var bA,aG,aH,C,bB,aI,bC,aJ,aK,aL,aM,e,bD,aN,bE,bF int32
var aO,bG,bH,aP,bI,bJ,aQ,bK,aR,bL,bM,bN,bO,bP,aS,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6 int32
var t,L,u,b7,b8,N,O,b9,aT,ca,P,Q,cb,aU,R,cc int32
var cd,ce,cf,cg,ch,ci int64
_,_,_=bd,bi,bk
v=0
g=m.G0
c=g+ -64
m.G0=c
w= *_i32(a,uint32(l0)+28)
if w==v{goto k
}
T=l0+48
U=1
V=6
W=9
aW=int32(*_u8(a,uint32(l0)+56))
if aW==10{goto l
}
b=T
m:aY=int32(*_u8(a,uint32(b)+8))
if aY!=7{x=W
y=V
z=U
A=b
goto b
}
n= *_i32(a,uint32(b))
aZ= *_i32(a,uint32(n))
if uint32(aZ)<2{goto d
}
a0=Fn13279(m,n)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=a0
a2=int32(*_u8(a,uint32(n)+4))
if a2&64!=0{goto d
}
a3= *_i32(a,uint32(n))
*_i32(a,uint32(n))=a3-1
a4=int32(*_u8(a,uint32(b)+8))
if a4!=7{x=W
y=V
z=U
A=b
goto b
}
d:d=w-1
a5=int32(*_u8(a,uint32(l0)+27))
if a5&8==0{goto n
}
if d!=0{goto o
}
X=1
p:x=10
y=0
z=X
A=b
b:Fn11503(m,x,z,0,y,A)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
q:m.G0=c- -64
return
n:Y=l0- -64
a7= *_i32(a,uint32(b))
a8= *_i32(a,uint32(a7)+24)
Fn13253(m,g+-56,a8+d,501,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Z= *_i32(a,uint32(b))
ba=int32(*_u8(a,uint32(Z)+8))
if ba&4==0{goto r
}
Fn13263(m,g+-56)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(c)+24)
E= *_i32(a,uint32(c)+28)
ai=bn+E<<4
if d!=0{goto s
}
j=ai
p=E
t:ap= *_i32(a,uint32(b))
aq= *_i32(a,uint32(ap)+20)
if aq==0{s=p
goto e
}
k= *_i32(a,uint32(ap)+16)
ar=aq<<4
as=16
at=ar-as
if at&as!=0{goto u
}
br=int32(*_u8(a,uint32(k)+8))
if br!=0{goto v
}
au=j
av=p
w:aw=au
F=av
ax=k+16
x:if at==0{s=F
goto e
}
l=ax
q=aw
G=F
y:ay=l+8
bt=int32(*_u8(a,uint32(ay)))
if bt!=0{goto z
}
r=q
H=G
A:az=l+24
bv=int32(*_u8(a,uint32(az)))
if bv!=0{goto B
}
aB=r
I=H
C:aC=l+32
if aC!=k+ar{l=aC
q=aB
G=I
goto y
}
s=I
e: *_i32(a,uint32(c)+40)=0
bx= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=s
*_i64(a,uint32(c)+48)=base.I64_extend_i32_u(s)
by= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=by+(s-bx)
f:f= *_i32(a,uint32(b))
bz=int32(*_u8(a,uint32(f)+10))
if bz!=0{goto D
}
aS=f
E: *_i32(a,uint32(aS)+48)=0
bQ= *_i32(a,uint32(b))
Fn13313(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b))
bT= *_i32(a,uint32(c)+16)
*_i32(a,uint32(bS)+8)=bT
bU= *_i32(a,uint32(b))
bV= *_i32(a,uint32(c)+36)
*_i32(a,uint32(bU)+28)=bV
bW= *_i32(a,uint32(b))
bX= *_i32(a,uint32(c)+20)
*_i32(a,uint32(bW)+12)=bX
bY= *_i32(a,uint32(b))
bZ= *_i32(a,uint32(c)+28)
*_i32(a,uint32(bY)+20)=bZ
b0= *_i32(a,uint32(b))
b1= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b0)+24)=b1
b2= *_i32(a,uint32(b))
ch= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b2)+40)=ch
b3= *_i32(a,uint32(b))
b4= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b3)+16)=b4
b5= *_i32(a,uint32(b))
b6= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b5)+48)=b6
t= *_i32(a,uint32(b))
L=t+32
u= *_i32(a,uint32(t)+20)
b7=int32(*_u8(a,uint32(t)+8))
if b7&4!=0{goto F
}
if u!=0{goto G
}
*_i32(a,uint32(L))=0
g:cc= *_i32(a,uint32(b))
ci=int64(*_u32(a,uint32(cc)+24))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ci
goto q
k:S=1
Fn11502(m,S,-1)
a=m.M
aV=m.ExcPending
if aV==0{x=S
y=v
z=v
A=v
goto b
}
a:return
l:aX= *_i32(a,uint32(T))
b=aX+8
goto m
o:X=w
goto p
r:if d!=0{goto H
}
D=Z
I:ad= *_i32(a,uint32(D)+20)
if ad==0{goto f
}
bg= *_i32(a,uint32(D)+16)
h=bg
ae=ad<<5
J:bh=int32(*_u8(a,uint32(h+8)))
if bh==0{goto h
}
af= *_i32(a,uint32(h+24))
if af!=0{goto K
}
bk=Fn13302(m,g+-56,h)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
h:ag=32
ah=ae-ag
if ah!=0{h=h+ag
ae=ah
goto J
}
goto f
H:o=Y
aa=d
L:bb=int32(*_u8(a,uint32(o+9)))
if bb!=0{goto M
}
N:bd=Fn13302(m,g+-56,o)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ac=aa-1
if ac!=0{o=o+16
aa=ac
goto L
}
bf= *_i32(a,uint32(b))
D=bf
goto I
M:ab= *_i32(a,uint32(o))
bc= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=bc+1
goto N
K:bi=Fn13285(m,g+-56,af,h)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto h
s:i=Y
B=ai
aj=d
O:bo=int32(*_u8(a,uint32(i+9)))
if bo!=0{goto P
}
Q:cd= *_i64(a,uint32(i))
al=8
bq= *_i32(a,uint32(i+al))
*_i32(a,uint32(B+al))=bq
*_i64(a,uint32(B))=cd
am=16
an=B+am
ao=aj-1
if ao!=0{i=i+am
B=an
aj=ao
goto O
}
j=an
p=E+w-1
goto t
P:ak= *_i32(a,uint32(i))
bp= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=bp+1
goto Q
u:aw=j
F=p
ax=k
goto x
v:ce= *_i64(a,uint32(k))
bs= *_i32(a,uint32(k)+8)
*_i32(a,uint32(j)+8)=bs
*_i64(a,uint32(j))=ce
au=j+16
av=p+1
goto w
z:cf= *_i64(a,uint32(l))
bu= *_i32(a,uint32(ay))
*_i32(a,uint32(q)+8)=bu
*_i64(a,uint32(q))=cf
r=q+16
H=G+1
goto A
B:aA=16
cg= *_i64(a,uint32(l+aA))
bw= *_i32(a,uint32(az))
*_i32(a,uint32(r)+8)=bw
*_i64(a,uint32(r))=cg
aB=r+aA
I=H+1
goto C
D:aD= *(*int32)(unsafe.Add(a,_consts[56]))
if aD==0{goto i
}
J= *(*int32)(unsafe.Add(a,_consts[57]))
K=12
aE=aD*K
aF=aE-K
bA=base.I32_div_u_s(aF,K)
aG=(bA+1)&3
if aG!=0{goto R
}
aM=J
S:if uint32(aF)<36{goto i
}
e=aM
T:bD= *_i32(a,uint32(e))
if f==bD{goto U
}
V:bF= *_i32(a,uint32(e+12))
if f==bF{goto W
}
X:bH= *_i32(a,uint32(e+24))
if f==bH{goto Y
}
Z:bJ= *_i32(a,uint32(e+36))
if f==bJ{goto aa
}
ab:aR=e+48
if aR!=J+aE{e=aR
goto T
}
i:bL= *_i32(a,uint32(b))
bM=int32(*_u8(a,uint32(bL)+10))
*_u8(a,uint32(c)+18)=uint8(bM)
bN= *_i32(a,uint32(b))
bO=0
*_u8(a,uint32(bN)+10)=uint8(bO)
bP= *_i32(a,uint32(b))
aS=bP
goto E
R:aH=aG*12
C=J
ac:bB= *_i32(a,uint32(C))
if f==bB{goto ad
}
ae:aJ=12
aK=C+aJ
aL=aH-aJ
if aL!=0{aH=aL
C=aK
goto ac
}
aM=aK
goto S
ad:aI=C+4
bC= *_i32(a,uint32(aI))
*_i32(a,uint32(aI))=bC+d
goto ae
U:aN=e+4
bE= *_i32(a,uint32(aN))
*_i32(a,uint32(aN))=bE+d
goto V
W:aO=e+16
bG= *_i32(a,uint32(aO))
*_i32(a,uint32(aO))=bG+d
goto X
Y:aP=e+28
bI= *_i32(a,uint32(aP))
*_i32(a,uint32(aP))=bI+d
goto Z
aa:aQ=e+40
bK= *_i32(a,uint32(aQ))
*_i32(a,uint32(aQ))=bK+d
goto ab
c: *_i32(a,uint32(L))=R
goto g
j:R=u
goto c
G:ca= *_i32(a,uint32(t)+16)
P=0
Q=ca+8
af:cb=int32(*_u8(a,uint32(Q)))
if cb!=0{R=P
goto c
}
aU=P+1
if u!=aU{P=aU
Q=Q+32
goto af
}
goto j
ag:b8= *_i32(a,uint32(t)+16)
N=0
O=b8+8
ah:b9=int32(*_u8(a,uint32(O)))
if b9!=0{R=N
goto c
}
aT=N+1
if u!=aT{N=aT
O=O+16
goto ah
}
goto j
F:if u!=0{goto ag
}
*_i32(a,uint32(L))=0
goto g
}
func Fn9080(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,H,aZ,p,a0,V,W,a1,X,a2,q,Y,a3,r,Z,s int32
var a4,aa,ab,a5,ac,a6,t,ad,a7,u,ae,v,a8,af,ag,a9 int32
var ah,w,ba,bb,ai,aj,x,ak,bc,al,am,bd,be,an,l,I int32
var ao,y,bf,ap,aq,bg,ar,z,bh,bi,n,bj,bk,bl,bm,bn int32
var bo,bp,bq,o,b,J,c,br,K,as,at,bs,au,av,A,aw int32
var L,N,bt,ax,ay,B,az,bu,O,aA,aB,aC,j,P,d,bv int32
var Q,aD,aE,bw,aF,aG,C,aH,R,S,bx,aI,aJ,D,aK,by int32
var T,aL,aM,aN,k,aO,bz,aP,bA,aQ,bB,aR,E,bC,aS,bD int32
var bE,e,aT,bF,aU,bG,bH,aV,bI,bJ,aW,bK,bL,bM,aX,bN int32
var bO,aY,bP,bQ,bR,F,G,f,g,h,i,bS int32
U=0
H= *_i32(a,uint32(l0)+28)
if uint32(H-6)<=4294967292{goto s
}
p=l0+48
a0=int32(*_u8(a,uint32(l0)+56))
if a0!=6{goto t
}
X= *_i32(a,uint32(p))
if X!=0{q=X
goto o
}
a2= *_i32(a,16)
r=a2
Z=0
u:s=l0- -64
a4=int32(*_u8(a,uint32(l0)+72))
if a4!=6{goto v
}
ac= *_i32(a,uint32(s))
if ac!=0{t=ac
goto p
}
a6= *_i32(a,16)
u=a6
ae=0
w:v=l0+80
a8=int32(*_u8(a,uint32(l0)+88))
if a8!=6{goto x
}
ah= *_i32(a,uint32(v))
if ah!=0{w=ah
goto q
}
ai=0
y:if H==3{goto z
}
x=l0+96
ak=int32(*_u8(a,uint32(l0)+104))
if ak!=6{goto A
}
be= *_i32(a,uint32(x))
an=be
B:l=an
I=0
C:ao=0
if H!=5{n=ao
goto e
}
y=l0+112
bf=int32(*_u8(a,uint32(l0)+120))
if bf!=6{goto D
}
ar= *_i32(a,uint32(y))
if ar==0{n=ao
goto e
}
z=ar
E:bh= *_i32(a,uint32(z)+16)
bi=Fn37997(m,z+20)
a=m.M
if bh==bi{n=z
goto e
}
f=9
g=y
h=5
i=16
b:Fn11503(m,f,h,0,i,g)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
return
s:Fn11502(m,3,5)
a=m.M
aZ=m.ExcPending
if aZ==0{f=1
g=U
h=U
i=0
goto b
}
a:return
c:f=9
g=F
h=G
i=16
goto b
o:Y= *_i32(a,uint32(q)+16)
a3=Fn37997(m,q+20)
a=m.M
if Y==a3{r=Y
Z=q
goto u
}
f=9
g=p
h=1
i=16
goto b
t:V=1
W=Fn11520(m,p,V)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if W!=0{q=W
goto o
}
F=p
G=V
goto c
p:ad= *_i32(a,uint32(t)+16)
a7=Fn37997(m,t+20)
a=m.M
if ad==a7{u=ad
ae=t
goto w
}
f=9
g=s
h=2
i=16
goto b
v:aa=2
ab=Fn11520(m,s,aa)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ab==0{F=s
G=aa
goto c
}
t=ab
goto p
q:ba= *_i32(a,uint32(w)+16)
bb=Fn37997(m,w+20)
a=m.M
if ba==bb{ai=w
goto y
}
f=9
g=v
h=3
i=16
goto b
x:af=3
ag=Fn11520(m,v,af)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if ag==0{F=v
G=af
goto c
}
w=ag
goto q
f:return
d:J=Z+20
if r==0{j=J
goto g
}
c=Fn11472(m,J,r)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
K=r
F:as=K+c-1
at=int32(*_u8(a,uint32(as)))
if base.B2i32(5<=uint32(at-9))&base.B2i32(at!=32)==0{goto G
}
H:av=int32(*_u8(a,uint32(c)))
if av==0{j=c
goto g
}
A=0
aw=av
L=c
I:N=aw&255
if base.B2i32(N==127)|base.B2i32(uint32(N)<32)==0{O=A
goto h
}
if N!=13{goto i
}
bt=int32(*_u8(a,uint32(L+1)))
if bt!=10{goto i
}
ax=A+2
ay=int32(*_u8(a,uint32(c+ax)))
if base.B2i32(ay!=32)&base.B2i32(ay!=9)!=0{goto i
}
B=ax
J:az=int32(*_u8(a,uint32(B+c+1)))
if base.B2i32(az!=32)&base.B2i32(az!=9)!=0{goto K
}
B=B+1
goto J
z:aj=0
o=aj
b=aj
goto d
A:if ak==7{goto L
}
al=4
am=Fn11520(m,x,al)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if am!=0{an=am
goto B
}
f=9
g=x
h=al
i=26
goto b
L:bc= *_i32(a,uint32(x))
l=0
I=bc
goto C
e:if l!=0{goto M
}
if I==0{goto N
}
bo=Fn9077(m,I)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *(*int32)(unsafe.Add(a,_consts[2]))
if bq!=0{goto f
}
o=n
b=bo
goto d
D:ap=5
aq=Fn11520(m,y,ap)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if aq==0{F=y
G=ap
goto c
}
z=aq
goto E
M:bj= *_i32(a,uint32(l)+16)
bk=Fn37997(m,l+20)
a=m.M
if bj!=bk{goto O
}
bm=Fn9250(m,l,2)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
o=n
b=bm
goto d
O:Fn11511(m,4,8582139,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
return
N:o=n
b=0
goto d
g:P=ae+20
if u==0{k=P
goto j
}
d=Fn11472(m,P,u)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Q=u
P:aD=d+Q-1
aE=int32(*_u8(a,uint32(aD)))
if base.B2i32(5<=uint32(aE-9))&base.B2i32(aE!=32)==0{goto Q
}
R:aG=int32(*_u8(a,uint32(d)))
if aG==0{k=d
goto j
}
C=0
aH=aG
R=d
S:S=aH&255
if base.B2i32(S==127)|base.B2i32(uint32(S)<32)==0{T=C
goto k
}
if S!=13{goto l
}
bx=int32(*_u8(a,uint32(R+1)))
if bx!=10{goto l
}
aI=C+2
aJ=int32(*_u8(a,uint32(d+aI)))
if base.B2i32(aJ!=32)&base.B2i32(aJ!=9)!=0{goto l
}
D=aI
T:aK=int32(*_u8(a,uint32(D+d+1)))
if base.B2i32(aK!=32)&base.B2i32(aK!=9)!=0{goto U
}
D=D+1
goto T
G:bs=0
*_u8(a,uint32(as))=uint8(bs)
au=K-1
if au!=0{K=au
goto F
}
goto H
V:j=c
goto g
h:aA=O+1
aB=c+aA
aC=int32(*_u8(a,uint32(aB)))
if aC!=0{A=aA
aw=aC
L=aB
goto I
}
goto V
K:O=B
goto h
i:bu=32
*_u8(a,uint32(L))=uint8(bu)
O=A
goto h
j:aO=0
bz= *(*int32)(unsafe.Add(a,_consts[58]))
aP=Fn13251(m,bz,8552094,27)
a=m.M
if aP==aO{goto W
}
bA= *_i32(a,uint32(aP))
aQ= *_i32(a,uint32(20+bA))
bB= *(*int32)(unsafe.Add(a,_consts[1]))
if aQ!=0{goto X
}
aR=bB
Y:E=aR
Z:if E!=0{goto aa
}
ab:if o==0{e=aO
goto ac
}
aS=o
ad:bD=Fn8800(m,aS)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
e=bD
ac:aT=ai+20
if b!=0{goto ae
}
bL=Fn9081(m,j,k,aT,0,e)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{goto af
}
aX=2
ag: *_i32(a,uint32(l1)+8)=aX
m:if e==0{goto n
}
bN=int32(*_u8(a,uint32(e)+4))
if bN&64!=0{goto n
}
bO= *_i32(a,uint32(e))
aY=bO-1
*_i32(a,uint32(e))=aY
if aY!=0{goto n
}
Fn11415(m,e)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
n:if j!=J{goto ah
}
r:if k==P{goto f
}
Fn11415(m,k)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto f
Q:bw=0
*_u8(a,uint32(aD))=uint8(bw)
aF=Q-1
if aF!=0{Q=aF
goto P
}
goto R
ai:k=d
goto j
k:aL=T+1
aM=d+aL
aN=int32(*_u8(a,uint32(aM)))
if aN!=0{C=aL
aH=aN
R=aM
goto S
}
goto ai
U:T=D
goto k
l:by=32
*_u8(a,uint32(R))=uint8(by)
T=C
goto k
W:E=0
goto Z
X:aR=aQ
goto Y
aa:bC= *_i32(a,uint32(E)+16)
if bC!=0{aS=E
goto ad
}
goto ab
ae:bF= *_i32(a,uint32(b)+16)
if bF!=0{goto aj
}
aU=0
ak:bG=Fn9081(m,j,k,aT,aU,e)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto al
}
aV=2
am: *_i32(a,uint32(l1)+8)=aV
bI=int32(*_u8(a,uint32(b)+4))
if bI&64!=0{goto m
}
bJ= *_i32(a,uint32(b))
aW=bJ-1
*_i32(a,uint32(b))=aW
if aW!=0{goto m
}
Fn11415(m,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto m
aj:aU=b+20
goto ak
al:aV=3
goto am
af:aX=3
goto ag
ah:Fn11415(m,j)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto r
goto r
}
func Fn9246(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var R,aU,b,x,aV,y,aW,aX,S,T,aY,z,A,aZ,a0,U int32
var V,a1,B,C,D,a2,W,a3,a4,E,X,Y,Z,a5,a6,n int32
var aa,ab,ac,ad,l,f,ae,c,g,af,a7,q,ag,a8,ah,ai int32
var aj,ak,F,al,a9,G,am,an,ao,d,ba,j,h,bb,bc,bd int32
var be,bf,bg,bh,ap,r,aq,bi,bj,ar,as,o,bk,s,at,bl int32
var au,av,aw,ax,H,ay,bm,I,az,aA,aB,e,bn,k,i,bo int32
var bp,bq,br,bs,bt,bu,aC,t,aD,bv,bw,aE,aF,p,aG,aH int32
var J,K,L,aI,aJ,aK,aL,bx int32
var aM,by,bz,N,u,aN,aO,aP,O,aQ,P,v,aR,aS,aT,w int64
var Q int64
R=0
aM=0
aU=m.G0
b=aU-272
m.G0=b
*_i64(a,uint32(b)+8)=aM
*_i64(a,uint32(b))=aM
x= *_i32(a,uint32(l0)+28)
if uint32(x-5)<=4294967292{goto l
}
y=l0+48
aW=int32(*_u8(a,uint32(l0)+56))
if aW==6{goto m
}
S=1
T=Fn11520(m,y,S)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if T==0{aG=y
aH=S
goto f
}
z=T
n:A=l0- -64
aZ=int32(*_u8(a,uint32(l0)+72))
if aZ==6{goto o
}
U=2
V=Fn11520(m,A,U)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if V==0{aG=A
aH=U
goto f
}
B=V
p:C=1
if x==2{n=C
goto b
}
D=l0+80
a2=int32(*_u8(a,uint32(l0)+88))
if a2==4{goto q
}
W=3
a3=Fn11526(m,D,b+8,W)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto g
}
J=D
K=0
L=W
h:aI=J
aJ=K
aK=L
aL=9
r:Fn11503(m,aL,aK,0,aJ,aI)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
e:m.G0=b+272
return
l:Fn11502(m,2,4)
a=m.M
aV=m.ExcPending
if aV==0{aI=R
aJ=0
aK=R
aL=1
goto r
}
a:return
f:J=aG
K=4
L=aH
goto h
m:aX= *_i32(a,uint32(y))
z=aX
goto n
o:a0= *_i32(a,uint32(A))
B=a0
goto p
b:aa= *_i32(a,uint32(z)+16)
N=base.I64_extend_i32_u(aa)
u= *_i64(a,uint32(b)+8)
if u<0{goto s
}
if uint64(u)<=uint64(N){aQ=u
goto t
}
O=N
u: *_i64(a,uint32(b)+8)=O
aQ=O
t:ab=base.I32_wrap_i64(aQ)
ac=aa-ab
if n==0{goto v
}
w=base.I64_extend_i32_u(ac)
i: *_i64(a,uint32(b))=w
Q=w
w:if Q==0{goto x
}
ad=20
l=B+ad
f= *_i32(a,uint32(B)+16)
ae=l+f
c=ab+z+ad
g=base.I32_wrap_i64(Q)
af=c+g
if l2!=0{goto y
}
if f==1{goto z
}
aw=0
base.MemoryFill(m,b+16,aw,int32(256))
if f==aw{goto j
}
ax=f&7
if ax!=0{goto A
}
aB=l
B:if uint32(f)<8{goto j
}
e=aB
C:bn=int32(*_u8(a,uint32(e)))
k=b+16
i=1
*_u8(a,uint32(bn+k))=uint8(i)
bo=int32(*_u8(a,uint32(e+i)))
*_u8(a,uint32(bo+k))=uint8(i)
bp=int32(*_u8(a,uint32(e+2)))
*_u8(a,uint32(bp+k))=uint8(i)
bq=int32(*_u8(a,uint32(e+3)))
*_u8(a,uint32(bq+k))=uint8(i)
br=int32(*_u8(a,uint32(e+4)))
*_u8(a,uint32(br+k))=uint8(i)
bs=int32(*_u8(a,uint32(e+5)))
*_u8(a,uint32(bs+k))=uint8(i)
bt=int32(*_u8(a,uint32(e+6)))
*_u8(a,uint32(bt+k))=uint8(i)
bu=int32(*_u8(a,uint32(e+7)))
*_u8(a,uint32(bu+k))=uint8(i)
aC=e+8
if aC!=ae{e=aC
goto C
}
j:if g<=0{goto D
}
t=c
aD=g
E:bv=int32(*_u8(a,uint32(t)))
bw=int32(*_u8(a,uint32(bv+(b+16))))
if bw!=0{p=t
goto c
}
aE=1
aF=aD-aE
if aF!=0{t=t+aE
aD=aF
goto E
}
F:p=af
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(p-c)
goto e
g:if x!=4{n=C
goto b
}
E=l0+96
X=int32(*_u8(a,uint32(l0)+104))
if X!=4{goto G
}
bz= *_i64(a,uint32(E))
*_i64(a,uint32(b))=bz
n=0
goto b
q:by= *_i64(a,uint32(D))
*_i64(a,uint32(b)+8)=by
goto g
H:Z=4
a5=Fn11526(m,E,b,Z)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{J=E
K=Y
L=Z
goto h
}
n=0
goto b
G:Y=1
if X!=Y{goto H
}
*_i64(a,uint32(b))=0
n=C
goto b
s:aN=N+u
aO=0
if aO<aN{goto I
}
aP=aO
J:O=aP
goto u
I:aP=aN
goto J
v:P=base.I64_extend_i32_u(ac)
v= *_i64(a,uint32(b))
if v<0{goto K
}
if uint64(P)<uint64(v){w=P
goto i
}
Q=v
goto w
K:aR=v+P
aS=0
if aS<aR{goto L
}
aT=aS
M:w=aT
goto i
L:aT=aR
goto M
x: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto e
y:if f==1{goto N
}
aj=0
base.MemoryFill(m,b+16,aj,int32(256))
if f==aj{goto k
}
ak=f&7
if ak!=0{goto O
}
ao=l
P:if uint32(f)<8{goto k
}
d=ao
Q:ba=int32(*_u8(a,uint32(d)))
j=b+16
h=1
*_u8(a,uint32(ba+j))=uint8(h)
bb=int32(*_u8(a,uint32(d+h)))
*_u8(a,uint32(bb+j))=uint8(h)
bc=int32(*_u8(a,uint32(d+2)))
*_u8(a,uint32(bc+j))=uint8(h)
bd=int32(*_u8(a,uint32(d+3)))
*_u8(a,uint32(bd+j))=uint8(h)
be=int32(*_u8(a,uint32(d+4)))
*_u8(a,uint32(be+j))=uint8(h)
bf=int32(*_u8(a,uint32(d+5)))
*_u8(a,uint32(bf+j))=uint8(h)
bg=int32(*_u8(a,uint32(d+6)))
*_u8(a,uint32(bg+j))=uint8(h)
bh=int32(*_u8(a,uint32(d+7)))
*_u8(a,uint32(bh+j))=uint8(h)
ap=d+8
if ap!=ae{d=ap
goto Q
}
k:if g<=0{goto R
}
r=c
aq=g
S:bi=int32(*_u8(a,uint32(r)))
bj=int32(*_u8(a,uint32(bi+(b+16))))
if bj==0{o=r
goto d
}
ar=1
as=aq-ar
if as!=0{r=r+ar
aq=as
goto S
}
T:o=af
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(o-c)
goto e
N:if g<=0{goto U
}
a7=int32(*_u8(a,uint32(l)))
q=c
ag=g
V:a8=int32(*_u8(a,uint32(q)))
if a8!=a7{o=q
goto d
}
ah=1
ai=ag-ah
if ai!=0{q=q+ah
ag=ai
goto V
}
goto T
U:o=c
goto d
O:F=l
al=ak
W:a9=int32(*_u8(a,uint32(F)))
G=1
*_u8(a,uint32(a9+(b+16)))=uint8(G)
am=F+G
an=al-G
if an!=0{F=am
al=an
goto W
}
ao=am
goto P
R:o=c
goto d
z:if g<=0{goto X
}
bk=int32(*_u8(a,uint32(l)))
s=c
at=g
Y:bl=int32(*_u8(a,uint32(s)))
if bl==bk{p=s
goto c
}
au=1
av=at-au
if av!=0{s=s+au
at=av
goto Y
}
goto F
X:p=c
goto c
A:H=l
ay=ax
Z:bm=int32(*_u8(a,uint32(H)))
I=1
*_u8(a,uint32(bm+(b+16)))=uint8(I)
az=H+I
aA=ay-I
if aA!=0{H=az
ay=aA
goto Z
}
aB=az
goto B
D:p=c
goto c
}
func Fn10090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,d,aZ,e,f,cN,cO,a0,cP,a1,o,cQ,aa,a2,cR,cS int32
var a3,cT,a4,p,cU,ab,a5,ac,cV,cW,a6,q,cX,ad,a7,a8 int32
var cY,ae,F,cZ,G,Q,c0,a9,c1,af,ba,c2,ag,bb,R,r int32
var ah,bc,ai,c3,bd,be,bf,c4,c5,c6,c7,c8,c9,aj,S,bg int32
var ak,da,bh,al,H,bi,db,dc,dd,bj,de,df,dg,bk,am,g int32
var h,dh,di,bl,dj,bm,s,dk,an,bn,dl,dm,bo,dn,bp,t int32
var do,ao,bq,ap,dp,dq,br,u,dr,aq,bs,bt,ds,ar,I,dt int32
var J,T,du,bu,dv,as,bv,dw,at,bw,bx,U,c,dx,i,au int32
var dy,by,bz,dz,dA,av,V,dB,bA,dC,dD,dE,bB,aw,dF,dG int32
var dH,dI,dJ,dK,v,bC,bD,dL,dM,bE,bF,dN,bG,dO,bH,dP int32
var dQ,dR,bI,w,dS,dT,dU,dV,dW,dX,ax,x,dY,dZ,ay,bJ int32
var b,bK,bL,bM,d0,W,K,az,bN,bO,bP,d1,bQ,bR,bS,bT int32
var bU,aA,bV,bW,bX,bY,d2,bZ,aB,b0,X,b1,d3,b2,d4,b3 int32
var aC,aD,aE,b4,b5,b6,aF,b7,aG,d5,aH,d6,aI,b8,d7,d8 int32
var b9,d9,ca,cb,aJ,ea,aK,cc,eb,ec,cd,ed,ce,ee,ef,eg int32
var eh,ei,ej,ek,el,cf,em,en,j,k,eo,ep,cg,eq,ch,y int32
var er,aL,ci,es,et,cj,eu,ck,z,ev,aM,cl,aN,ew,ex,cm int32
var A,ey,aO,cn,co,ez,aP,L,eA,N,Y,eB,cp,eC,aQ,cq int32
var eD,aR,cr,l,n,eE,eF,cs,eG,ct,B,eH,aS,cu,eI,eJ int32
var cv,eK,cw,C,eL,aT,cx,aU,eM,eN,cy,D,eO,aV,cz,cA int32
var eP,aW,O,eQ,P,Z,eR,cB,eS,aX,cC,eT,aY,cD int32
var cE,cF,cG,cH,cI,cJ,cK,cL,cM int64
_,_=dH,dK
E=m.G0
d=E+ -64
m.G0=d
aZ= *_i32(a,uint32(l2)+12)
if aZ==0{goto w
}
R= *_i32(a,uint32(l1)+24)
r= *_i32(a,uint32(aZ)+8)
ah=Fn37997(m,r)
a=m.M
if r!=0{goto x
}
c7= *_i32(a,uint32(R))
c8= *_i32(a,uint32(R)+12)
c9=base.I32_rem_u_s(int32(-1237862857),c8)
aj=0
S=0
bg=c7+c9<<2
y:ak=0
da= *_i32(a,uint32(bg))
bh= *_i32(a,uint32(da))
if bh==ak{am=ak
goto i
}
al=bh
z:H= *_i32(a,uint32(al))
bi= *_i32(a,uint32(H)+12)
if r==0{goto A
}
if bi==1{goto b
}
dc= *_i32(a,uint32(H)+8)
if aj!=dc{goto b
}
dd=int32(*_u8(a,uint32(S)))
bj= *_i32(a,uint32(H)+4)
de=int32(*_u8(a,uint32(bj)))
if dd!=de{goto b
}
df=Fn37983(m,S,bj,aj)
a=m.M
if df!=0{goto b
}
B:dg= *_i32(a,uint32(H))
*_i32(a,uint32(E+-4))=dg
am=1
i:if am==0{goto C
}
bx= *_i32(a,uint32(d)+60)
U= *_i32(a,uint32(bx)+4)
c= *_i32(a,uint32(bx)+8)
dx=m.G0
i=dx-16
m.G0=i
*_i32(a,uint32(i)+12)=0
if base.I32_popcnt(U)!=1{goto f
}
switch base.I32_ctz(U){case 0,1:goto D
case 2,3:goto E
case 4:goto F
default:}
f:v= *_i32(a,uint32(i)+12)
m.G0=i+16
if l3!=3{goto g
}
bC= *_i32(a,uint32(l2)+72)
if bC!=0{goto G
}
H:bF= *_i32(a,uint32(l2)+52)
if bF!=0{goto I
}
J:bH= *_i32(a,uint32(l2)+28)
if bH!=0{goto K
}
L:bI= *_i32(a,uint32(l2)+56)
if bI==0{goto g
}
w= *_i32(a,uint32(bI)+8)
dS=int32(*_u8(a,uint32(w)))
switch dS-37{case 0:goto M
default:case 24:goto N
case 25:goto O
}
c:l=Fn38022(m,24)
a=m.M
cL=0
*_i64(a,uint32(l)+4)=cL
*_i32(a,uint32(l))=8649546
*_i64(a,uint32(l)+12)=cL
*_i32(a,uint32(l)+20)=0
n=Fn38022(m,24)
a=m.M
cM=0
*_i64(a,uint32(n)+4)=cM
*_i32(a,uint32(n))=8965495
*_i64(a,uint32(n)+12)=cM
*_i32(a,uint32(n)+20)=0
eE= *_i32(a,uint32(l0))
eF= *(*int32)(unsafe.Add(a,_consts[59]))
cs= *_i32(a,uint32(eF<<2)+uint32(_consts[60]))
eG=Fn37997(m,cs)
a=m.M
ct=0
B=Fn38022(m,20)
a=m.M
*_i32(a,uint32(B)+4)=6
*_i32(a,uint32(B))=8530283
eH=Fn9952(m,cs,eG)
a=m.M
*_i32(a,uint32(B)+16)=ct
*_i32(a,uint32(B)+12)=ct
*_i32(a,uint32(B)+8)=eH
aS=eE+8
P:cu= *_i32(a,uint32(aS))
if cu!=0{aS=cu+12
goto P
}
*_i32(a,uint32(aS))=B
eI= *_i32(a,uint32(l0))
eJ= *(*int32)(unsafe.Add(a,_consts[61]))
cv= *_i32(a,uint32(eJ<<2)+uint32(_consts[62]))
eK=Fn37997(m,cv)
a=m.M
cw=0
C=Fn38022(m,20)
a=m.M
*_i32(a,uint32(C)+4)=6
*_i32(a,uint32(C))=8711517
eL=Fn9952(m,cv,eK)
a=m.M
*_i32(a,uint32(C)+16)=cw
*_i32(a,uint32(C)+12)=cw
*_i32(a,uint32(C)+8)=eL
aT=eI+8
Q:cx= *_i32(a,uint32(aT))
if cx!=0{aT=cx+12
goto Q
}
*_i32(a,uint32(aT))=C
*_i32(a,uint32(d)+32)=3
aU=Fn9949(m,8447544,E+-32)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=Fn37997(m,aU)
a=m.M
cy=0
D=Fn38022(m,20)
a=m.M
*_i32(a,uint32(D)+4)=4
*_i32(a,uint32(D))=8984818
eO=Fn9952(m,aU,eN)
a=m.M
*_i32(a,uint32(D)+16)=cy
*_i32(a,uint32(D)+12)=cy
*_i32(a,uint32(D)+8)=eO
Fn38023(m,aU)
a=m.M
aV=l+8
R:cz= *_i32(a,uint32(aV))
if cz!=0{aV=cz+12
goto R
}
*_i32(a,uint32(aV))=D
cA=8561648
eP=Fn37997(m,cA)
a=m.M
aW=eP+1
O=Fn38022(m,aW)
a=m.M
if O==0{goto j
}
if aW==0{goto j
}
base.MemoryCopy(m,O,cA,aW)
j:eQ=Fn37997(m,O)
a=m.M
P=Fn38022(m,16)
a=m.M
*_i64(a,uint32(P)+4)=1
Z= *_i32(a,uint32(n)+4)
if Z!=0{goto S
}
T: *_i32(a,uint32(P)+12)=eQ
*_i32(a,uint32(P))=O
*_i32(a,uint32(n)+4)=P
eS=Fn38006(m,O,9357596)
a=m.M
if eS!=0{goto U
}
V:aX=l+12
W:cC= *_i32(a,uint32(aX))
if cC!=0{aX=cC+16
goto W
}
*_i32(a,uint32(aX))=n
eT= *_i32(a,uint32(l0))
aY=eT+12
X:cD= *_i32(a,uint32(aY))
if cD!=0{aY=cD+16
goto X
}
*_i32(a,uint32(aY))=l
d:m.G0=d- -64
return
w:e=Fn38022(m,24)
a=m.M
cE=0
*_i64(a,uint32(e)+4)=cE
*_i32(a,uint32(e))=8649546
*_i64(a,uint32(e)+12)=cE
*_i32(a,uint32(e)+20)=0
f=Fn38022(m,24)
a=m.M
cF=0
*_i64(a,uint32(f)+4)=cF
*_i32(a,uint32(f))=8965495
*_i64(a,uint32(f)+12)=cF
*_i32(a,uint32(f)+20)=0
cN= *_i32(a,uint32(l0))
cO= *(*int32)(unsafe.Add(a,_consts[59]))
a0= *_i32(a,uint32(cO<<2)+uint32(_consts[60]))
cP=Fn37997(m,a0)
a=m.M
a1=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=6
*_i32(a,uint32(o))=8530283
cQ=Fn9952(m,a0,cP)
a=m.M
*_i32(a,uint32(o)+16)=a1
*_i32(a,uint32(o)+12)=a1
*_i32(a,uint32(o)+8)=cQ
aa=cN+8
Y:a2= *_i32(a,uint32(aa))
if a2!=0{aa=a2+12
goto Y
}
*_i32(a,uint32(aa))=o
cR= *_i32(a,uint32(l0))
cS= *(*int32)(unsafe.Add(a,_consts[61]))
a3= *_i32(a,uint32(cS<<2)+uint32(_consts[62]))
cT=Fn37997(m,a3)
a=m.M
a4=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=6
*_i32(a,uint32(p))=8711517
cU=Fn9952(m,a3,cT)
a=m.M
*_i32(a,uint32(p)+16)=a4
*_i32(a,uint32(p)+12)=a4
*_i32(a,uint32(p)+8)=cU
ab=cR+8
Z:a5= *_i32(a,uint32(ab))
if a5!=0{ab=a5+12
goto Z
}
*_i32(a,uint32(ab))=p
*_i32(a,uint32(d))=3
ac=Fn9949(m,8447544,d)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW=Fn37997(m,ac)
a=m.M
a6=0
q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(q)+4)=4
*_i32(a,uint32(q))=8984818
cX=Fn9952(m,ac,cW)
a=m.M
*_i32(a,uint32(q)+16)=a6
*_i32(a,uint32(q)+12)=a6
*_i32(a,uint32(q)+8)=cX
Fn38023(m,ac)
a=m.M
ad=e+8
aa:a7= *_i32(a,uint32(ad))
if a7!=0{ad=a7+12
goto aa
}
*_i32(a,uint32(ad))=q
a8=8561648
cY=Fn37997(m,a8)
a=m.M
ae=cY+1
F=Fn38022(m,ae)
a=m.M
if F==0{goto k
}
if ae==0{goto k
}
base.MemoryCopy(m,F,a8,ae)
k:cZ=Fn37997(m,F)
a=m.M
G=Fn38022(m,16)
a=m.M
*_i64(a,uint32(G)+4)=1
Q= *_i32(a,uint32(f)+4)
if Q!=0{goto ab
}
ac: *_i32(a,uint32(G)+12)=cZ
*_i32(a,uint32(G))=F
*_i32(a,uint32(f)+4)=G
c1=Fn38006(m,F,9357596)
a=m.M
if c1!=0{goto ad
}
ae:af=e+12
af:ba= *_i32(a,uint32(af))
if ba!=0{af=ba+16
goto af
}
*_i32(a,uint32(af))=f
c2= *_i32(a,uint32(l0))
ag=c2+12
ag:bb= *_i32(a,uint32(ag))
if bb!=0{ag=bb+16
goto ag
}
*_i32(a,uint32(ag))=e
goto d
a:return
ab:c0= *_i32(a,uint32(Q)+4)
if c0==0{goto l
}
a9= *_i32(a,uint32(Q))
if a9==0{goto l
}
Fn38023(m,a9)
a=m.M
l:Fn38023(m,Q)
a=m.M
goto ac
ad: *_i32(a,uint32(G)+8)=1
goto ae
x:if ah==0{goto ah
}
bc=5381
ai=r
ai:c3=int32(*_i8(a,uint32(ai)))
bd=c3^bc*33
be=ai+1
if uint32(be)<uint32(r+ah){bc=bd
ai=be
goto ai
}
bf=bd
aj:c4= *_i32(a,uint32(R))
c5= *_i32(a,uint32(R)+12)
c6=base.I32_rem_u_s(bf,c5)
aj=ah
S=r
bg=c4+c6<<2
goto y
ah:bf=5381
goto aj
ak:am=ak
goto i
b:bk= *_i32(a,uint32(al)+8)
if bk!=0{al=bk
goto z
}
goto ak
A:if bi==0{goto b
}
db= *_i32(a,uint32(H)+4)
if db==S{goto B
}
goto b
C:g=Fn38022(m,24)
a=m.M
cG=0
*_i64(a,uint32(g)+4)=cG
*_i32(a,uint32(g))=8649546
*_i64(a,uint32(g)+12)=cG
*_i32(a,uint32(g)+20)=0
h=Fn38022(m,24)
a=m.M
cH=0
*_i64(a,uint32(h)+4)=cH
*_i32(a,uint32(h))=8965495
*_i64(a,uint32(h)+12)=cH
*_i32(a,uint32(h)+20)=0
dh= *_i32(a,uint32(l0))
di= *(*int32)(unsafe.Add(a,_consts[59]))
bl= *_i32(a,uint32(di<<2)+uint32(_consts[60]))
dj=Fn37997(m,bl)
a=m.M
bm=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=6
*_i32(a,uint32(s))=8530283
dk=Fn9952(m,bl,dj)
a=m.M
*_i32(a,uint32(s)+16)=bm
*_i32(a,uint32(s)+12)=bm
*_i32(a,uint32(s)+8)=dk
an=dh+8
al:bn= *_i32(a,uint32(an))
if bn!=0{an=bn+12
goto al
}
*_i32(a,uint32(an))=s
dl= *_i32(a,uint32(l0))
dm= *(*int32)(unsafe.Add(a,_consts[61]))
bo= *_i32(a,uint32(dm<<2)+uint32(_consts[62]))
dn=Fn37997(m,bo)
a=m.M
bp=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=6
*_i32(a,uint32(t))=8711517
do=Fn9952(m,bo,dn)
a=m.M
*_i32(a,uint32(t)+16)=bp
*_i32(a,uint32(t)+12)=bp
*_i32(a,uint32(t)+8)=do
ao=dl+8
am:bq= *_i32(a,uint32(ao))
if bq!=0{ao=bq+12
goto am
}
*_i32(a,uint32(ao))=t
*_i32(a,uint32(d)+16)=205
ap=Fn9949(m,8447544,E+-48)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq=Fn37997(m,ap)
a=m.M
br=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=4
*_i32(a,uint32(u))=8984818
dr=Fn9952(m,ap,dq)
a=m.M
*_i32(a,uint32(u)+16)=br
*_i32(a,uint32(u)+12)=br
*_i32(a,uint32(u)+8)=dr
Fn38023(m,ap)
a=m.M
aq=g+8
an:bs= *_i32(a,uint32(aq))
if bs!=0{aq=bs+12
goto an
}
*_i32(a,uint32(aq))=u
bt=8479525
ds=Fn37997(m,bt)
a=m.M
ar=ds+1
I=Fn38022(m,ar)
a=m.M
if I==0{goto m
}
if ar==0{goto m
}
base.MemoryCopy(m,I,bt,ar)
m:dt=Fn37997(m,I)
a=m.M
J=Fn38022(m,16)
a=m.M
*_i64(a,uint32(J)+4)=1
T= *_i32(a,uint32(h)+4)
if T!=0{goto ao
}
ap: *_i32(a,uint32(J)+12)=dt
*_i32(a,uint32(J))=I
*_i32(a,uint32(h)+4)=J
dv=Fn38006(m,I,9357596)
a=m.M
if dv!=0{goto aq
}
ar:as=g+12
as:bv= *_i32(a,uint32(as))
if bv!=0{as=bv+16
goto as
}
*_i32(a,uint32(as))=h
dw= *_i32(a,uint32(l0))
at=dw+12
at:bw= *_i32(a,uint32(at))
if bw!=0{at=bw+16
goto at
}
*_i32(a,uint32(at))=g
goto d
ao:du= *_i32(a,uint32(T)+4)
if du==0{goto n
}
bu= *_i32(a,uint32(T))
if bu==0{goto n
}
Fn38023(m,bu)
a=m.M
n:Fn38023(m,T)
a=m.M
goto ap
aq: *_i32(a,uint32(J)+8)=1
goto ar
F:dI= *(*int32)(unsafe.Add(a,_consts[63]))
dJ=Fn37997(m,c)
a=m.M
dK=Fn9889(m,dI,c,dJ,i+12)
a=m.M
goto f
E:dF= *(*int32)(unsafe.Add(a,_consts[64]))
dG=Fn37997(m,c)
a=m.M
dH=Fn9889(m,dF,c,dG,i+12)
a=m.M
goto f
D:au=Fn9867(m)
a=m.M
Fn9870(m,9582906,c,au,-1)
a=m.M
dy= *(*int32)(unsafe.Add(a,_consts[65]))
by= *_i32(a,uint32(dy))
if by==0{goto au
}
bz= *_i32(a,uint32(au)+4)
dz= *_i32(a,uint32(bz)+4)
dA=Fn37968(m,dz)
a=m.M
av=by
av:V= *_i32(a,uint32(av))
dB= *_i32(a,uint32(V)+32)
if dB==dA{goto aw
}
ax:bB= *_i32(a,uint32(av)+8)
if bB!=0{av=bB
goto av
}
aw=V
o: *_i32(a,uint32(i)+12)=aw
Fn9868(m,au)
a=m.M
goto f
au:aw=0
goto o
aw:bA= *_i32(a,uint32(V)+28)
dC= *_i32(a,uint32(bz))
dD= *_i32(a,uint32(bA)+16)
dE=Fn37983(m,bA+20,dC,dD)
a=m.M
if dE==0{aw=V
goto o
}
goto ax
ay:j=Fn38022(m,24)
a=m.M
cJ=0
*_i64(a,uint32(j)+4)=cJ
*_i32(a,uint32(j))=8649546
*_i64(a,uint32(j)+12)=cJ
*_i32(a,uint32(j)+20)=0
k=Fn38022(m,24)
a=m.M
cK=0
*_i64(a,uint32(k)+4)=cK
*_i32(a,uint32(k))=8965495
*_i64(a,uint32(k)+12)=cK
*_i32(a,uint32(k)+20)=0
eo= *_i32(a,uint32(l0))
ep= *(*int32)(unsafe.Add(a,_consts[59]))
cg= *_i32(a,uint32(ep<<2)+uint32(_consts[60]))
eq=Fn37997(m,cg)
a=m.M
ch=0
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+4)=6
*_i32(a,uint32(y))=8530283
er=Fn9952(m,cg,eq)
a=m.M
*_i32(a,uint32(y)+16)=ch
*_i32(a,uint32(y)+12)=ch
*_i32(a,uint32(y)+8)=er
aL=eo+8
az:ci= *_i32(a,uint32(aL))
if ci!=0{aL=ci+12
goto az
}
*_i32(a,uint32(aL))=y
es= *_i32(a,uint32(l0))
et= *(*int32)(unsafe.Add(a,_consts[61]))
cj= *_i32(a,uint32(et<<2)+uint32(_consts[62]))
eu=Fn37997(m,cj)
a=m.M
ck=0
z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(z)+4)=6
*_i32(a,uint32(z))=8711517
ev=Fn9952(m,cj,eu)
a=m.M
*_i32(a,uint32(z)+16)=ck
*_i32(a,uint32(z)+12)=ck
*_i32(a,uint32(z)+8)=ev
aM=es+8
aA:cl= *_i32(a,uint32(aM))
if cl!=0{aM=cl+12
goto aA
}
*_i32(a,uint32(aM))=z
*_i32(a,uint32(d)+48)=3
aN=Fn9949(m,8447544,E+-16)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex=Fn37997(m,aN)
a=m.M
cm=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+4)=4
*_i32(a,uint32(A))=8984818
ey=Fn9952(m,aN,ex)
a=m.M
*_i32(a,uint32(A)+16)=cm
*_i32(a,uint32(A)+12)=cm
*_i32(a,uint32(A)+8)=ey
Fn38023(m,aN)
a=m.M
aO=j+8
aB:cn= *_i32(a,uint32(aO))
if cn!=0{aO=cn+12
goto aB
}
*_i32(a,uint32(aO))=A
co=8561648
ez=Fn37997(m,co)
a=m.M
aP=ez+1
L=Fn38022(m,aP)
a=m.M
if L==0{goto p
}
if aP==0{goto p
}
base.MemoryCopy(m,L,co,aP)
p:eA=Fn37997(m,L)
a=m.M
N=Fn38022(m,16)
a=m.M
*_i64(a,uint32(N)+4)=1
Y= *_i32(a,uint32(k)+4)
if Y!=0{goto aC
}
aD: *_i32(a,uint32(N)+12)=eA
*_i32(a,uint32(N))=L
*_i32(a,uint32(k)+4)=N
eC=Fn38006(m,L,9357596)
a=m.M
if eC!=0{goto aE
}
aF:aQ=j+12
aG:cq= *_i32(a,uint32(aQ))
if cq!=0{aQ=cq+16
goto aG
}
*_i32(a,uint32(aQ))=k
eD= *_i32(a,uint32(l0))
aR=eD+12
aH:cr= *_i32(a,uint32(aR))
if cr!=0{aR=cr+16
goto aH
}
*_i32(a,uint32(aR))=j
goto d
g:x=Fn38022(m,24)
a=m.M
cI=0
*_i64(a,uint32(x)+4)=cI
*_i32(a,uint32(x))=8479533
*_i64(a,uint32(x)+12)=cI
*_i32(a,uint32(x)+20)=0
Fn10076(m,x,v)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(l0))
ay=dZ+12
aI:bJ= *_i32(a,uint32(ay))
if bJ!=0{ay=bJ+16
goto aI
}
*_i32(a,uint32(ay))=x
if l3!=2{goto d
}
if base.I32_popcnt(U)!=1{goto e
}
switch base.I32_ctz(U){case 0,1:goto aJ
case 2,3:goto aK
case 4:goto aL
default:}
e:ek= *_i32(a,uint32(l1)+24)
el= *_i32(a,uint32(l2)+12)
cf= *_i32(a,uint32(el)+8)
em=Fn37997(m,cf)
a=m.M
Fn9888(m,ek,cf,em)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto d
G:bD= *_i32(a,uint32(bC)+8)
dL=Fn37990(m,bD,9066992)
a=m.M
if dL!=0{goto aM
}
bE=0
aN: *_i32(a,uint32(v)+44)=bE
goto H
aM:dM=Fn37990(m,bD,9065878)
a=m.M
if dM!=0{goto ay
}
bE=1
goto aN
I:dN= *_i32(a,uint32(bF)+8)
bG=Fn37981(m,dN,0,10)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*_i32(a,uint32(v)+36)=bG
*_i32(a,uint32(v)+32)=bG
goto J
K:dP= *_i32(a,uint32(bH)+8)
dQ=Fn37981(m,dP,0,10)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
*_i32(a,uint32(v)+56)=dQ
goto L
h: *_i32(a,uint32(v)+60)=ax
goto g
M:dX=int32(*_u8(a,uint32(w)+1))
if dX!=0{goto c
}
ax=3
goto h
N:dV=int32(*_u8(a,uint32(w)+1))
if dV!=61{goto c
}
dW=int32(*_u8(a,uint32(w)+2))
if dW!=0{goto c
}
ax=2
goto h
O:dT=int32(*_u8(a,uint32(w)+1))
if dT!=61{goto c
}
dU=int32(*_u8(a,uint32(w)+2))
if dU!=0{goto c
}
ax=1
goto h
aL:eh= *(*int32)(unsafe.Add(a,_consts[63]))
ei=Fn37997(m,c)
a=m.M
Fn9888(m,eh,c,ei)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
goto e
aK:ee= *(*int32)(unsafe.Add(a,_consts[64]))
ef=Fn37997(m,c)
a=m.M
Fn9888(m,ee,c,ef)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto e
aJ:b=Fn38022(m,8)
a=m.M
*_i64(a,uint32(b))=0
Fn9870(m,9582906,c,b,-1)
a=m.M
bK= *(*int32)(unsafe.Add(a,_consts[65]))
bL= *_i32(a,uint32(bK))
if bL!=0{goto aO
}
aP:aJ=0
ea= *_i32(a,uint32(b))
if aJ<ea{goto aQ
}
aR:ce= *_i32(a,uint32(b)+4)
if ce!=0{goto aS
}
aT:Fn38023(m,b)
a=m.M
goto e
aO:bM= *_i32(a,uint32(b)+4)
d0= *_i32(a,uint32(bM)+4)
W=d0
q:K=W+1
az=int32(*_i8(a,uint32(W)))
bN=az&255
if bN==32{W=K
goto q
}
if 4294967290<uint32(az-14){W=K
goto q
}
bO=1
switch bN-43{case 0:bP=bO
goto r
default:case 2:goto aU
}
bQ=K-1
bR=az
bS=bO
aV:bT=0
bU=bR-48
if uint32(bU)<=9{goto aW
}
aB=bT
aX:if bS!=0{goto aY
}
b0=aB
aZ:X=bL
a0:b1= *_i32(a,uint32(X))
d3= *_i32(a,uint32(b1)+32)
if b0!=d3{goto s
}
b2= *_i32(a,uint32(b1)+28)
d4= *_i32(a,uint32(bM))
b3= *_i32(a,uint32(b2)+16)
aC=0
if b3==aC{aG=aC
goto t
}
aD=b2+20
aE=d4
b4=b3
a1:b5=int32(*_u8(a,uint32(aD)))
b6=int32(*_u8(a,uint32(aE)))
if b5==b6{goto a2
}
aG=b5-b6
t:if aG!=0{goto s
}
Fn9924(m,bK,X,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
aH=0
d6= *_i32(a,uint32(b))
if aH<d6{goto a3
}
a4:ca= *_i32(a,uint32(b)+4)
if ca!=0{goto a5
}
a6:Fn38023(m,b)
a=m.M
goto e
r:d1=int32(*_i8(a,uint32(K)))
bQ=K
bR=d1
bS=bP
goto aV
aU:bP=0
goto r
aW:aA=bQ+1
bV=bU
bW=bT
a7:bX=10
bY=bW*bX-bV
d2=int32(*_i8(a,uint32(aA)))
bZ=d2-48
if uint32(bZ)<uint32(bX){aA=aA+1
bV=bZ
bW=bY
goto a7
}
aB=bY
goto aX
aY:b0=0-aB
goto aZ
s:cb= *_i32(a,uint32(X)+8)
if cb!=0{X=cb
goto a0
}
goto aP
a2:aF=1
b7=b4-aF
if b7!=0{aD=aD+aF
aE=aE+aF
b4=b7
goto a1
}
aG=aC
goto t
a3:aI=aH
b8=aH
a8:d7= *_i32(a,uint32(b)+4)
d8= *_i32(a,uint32(d7+aI))
Fn38023(m,d8)
a=m.M
b9=b8+1
d9= *_i32(a,uint32(b))
if b9<d9{aI=aI+4
b8=b9
goto a8
}
goto a4
a5:Fn38023(m,ca)
a=m.M
goto a6
aQ:aK=aJ
cc=aJ
a9:eb= *_i32(a,uint32(b)+4)
ec= *_i32(a,uint32(eb+aK))
Fn38023(m,ec)
a=m.M
cd=cc+1
ed= *_i32(a,uint32(b))
if cd<ed{aK=aK+4
cc=cd
goto a9
}
goto aR
aS:Fn38023(m,ce)
a=m.M
goto aT
aC:eB= *_i32(a,uint32(Y)+4)
if eB==0{goto u
}
cp= *_i32(a,uint32(Y))
if cp==0{goto u
}
Fn38023(m,cp)
a=m.M
u:Fn38023(m,Y)
a=m.M
goto aD
aE: *_i32(a,uint32(N)+8)=1
goto aF
S:eR= *_i32(a,uint32(Z)+4)
if eR==0{goto v
}
cB= *_i32(a,uint32(Z))
if cB==0{goto v
}
Fn38023(m,cB)
a=m.M
v:Fn38023(m,Z)
a=m.M
goto T
U: *_i32(a,uint32(P)+8)=1
goto V
}
func Fn12471(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aQ,aR,aS,g,b,c,aT,x,aU,aV,H,y,aW,aX,z,aY int32
var I,r,aZ,J,a0,a1,a2,a3,a4,a5,K,L,h,a6,s,t int32
var l,a7,a8,N,a9,ba,O,A,P,bb,Q,R,S,T,i,U int32
var V,u,W,X,Y,Z,B,aa,ab,ac,ad,C,ae,af,ag,o int32
var ah,ai,aj,bc,v,ak,al,D,E,am,an,ao,ap,aq,d,ar int32
var f,as,at,F,bd,be,au,av,bf,aw,bg,bh,bi,ax,bj,ay int32
var bk,bl,bm,az,bn,bo,aA,p,aB,bp,aC,bq,aD,br,bs,aE int32
var bt,bu,bv,bw,j,bx,aF,by,aG,bz,aH,bA,aI,aJ,bB,k int32
var n,bC,q,bD,aK,bE,bF,bG,bH,bI,e,aL,bJ,aM,aN,bK int32
var bL,bM,aO,bN,bO,bP,bQ,bR,G,bS,aP,w int32
var bT,bU,bV,bW int64
_,_,_,_=bl,bI,bK,bO
aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto n
}
aS=m.G0
g=aS-16
m.G0=g
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=l1
aT= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=aT
x= *_i32(a,uint32(c)+4)
if x&536872960==0{goto h
}
if x&2048!=0{goto o
}
H=x
p:y= *(*int32)(unsafe.Add(a,_consts[2]))
if H&536870912==0{z=y
goto i
}
if y!=0{z=y
goto i
}
Fn12069(m,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *(*int32)(unsafe.Add(a,_consts[2]))
z=aX
i:if z==0{goto h
}
aY=int32(*_u8(a,uint32(b)+26))
if aY&64==0{goto d
}
I= *_i32(a,uint32(b)+12)
r=I-48
aZ= *_i32(a,uint32(r))
J=aZ-1
*_i32(a,uint32(r))=J
if J==0{goto q
}
a1= *_i32(a,uint32(I-44))
if a1&-1008!=0{goto d
}
Fn13207(m,r)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d:a3=int32(*_u8(a,uint32(l1)+27))
if a3&6!=0{goto r
}
s: *_i32(a,uint32(g)+8)=0
t:aA= *_i32(a,uint32(b)+28)
if aA!=0{goto u
}
v:bt=int32(*_u8(a,uint32(b)+27))
if bt&8!=0{goto w
}
x:bw=int32(*_u8(a,uint32(g)+9))
if bw==0{k=l0
n=l1
goto b
}
j= *_i32(a,uint32(g))
bx= *_i32(a,uint32(j))
aF=bx-1
*_i32(a,uint32(j))=aF
if aF==0{goto y
}
aG= *_i32(a,uint32(j)+4)
if aG==26{goto z
}
aI=j
aJ=aG
A:if aJ&-1008!=0{k=l0
n=l1
goto b
}
Fn13207(m,aI)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
k=l0
n=l1
b:bC=int32(*_u8(a,uint32(b)+26))
if bC&32==0{goto e
}
q= *_i32(a,uint32(b)+16)
bD= *_i32(a,uint32(q))
aK=bD-1
*_i32(a,uint32(q))=aK
if aK==0{goto B
}
bF= *_i32(a,uint32(q)+4)
if bF&-1008!=0{goto e
}
Fn13207(m,q)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
e:bH=int32(*_u8(a,uint32(b)+26))
if bH&4!=0{goto C
}
*(*int32)(unsafe.Add(a,_consts[66]))=b
c:bR= *(*int32)(unsafe.Add(a,_consts[2]))
if bR!=0{goto D
}
w=n+28
f:m.G0=g+16
return w
n:base.Wasm_trap_unreachable()
for{}
h:a5=int32(*_u8(a,uint32(c)))
if a5==2{goto E
}
*(*int32)(unsafe.Add(a,_consts[67]))=b
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(g)+8)=1
ax= *(*int32)(unsafe.Add(a,_consts[68]))
if ax!=0{goto F
}
bj= *_i32(a,uint32(c)+56)
ay=bj
G:m.T0[ay].(func(*base.Module,int32,int32))(m,b,g)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=27830836
bm= *(*int32)(unsafe.Add(a,_consts[69]))
az=bm-1
*(*int32)(unsafe.Add(a,_consts[69]))=az
if az==0{goto H
}
I:bn=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if bn==1{goto J
}
K: *(*int32)(unsafe.Add(a,_consts[67]))=l0
goto t
o:Fn12067(m,c)
a=m.M
aU=m.ExcPending
if aU==0{aV= *_i32(a,uint32(c)+4)
H=aV
goto p
}
a:return 0
q:Fn13596(m,r)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto d
r:a4= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a4)+8)=0
goto s
E: *_i32(a,uint32(b)+32)=l0
*_i64(a,uint32(b)+4)=0
K= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b))=K
L= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(b)+28)
a6= *_i32(a,uint32(c)+20)
if uint32(a6)<uint32(h){goto L
}
if L&256!=0{goto g
}
*_i32(a,uint32(b))=K+h*28
g:v= *_i32(a,uint32(c)+60)
if uint32(v)<=uint32(h){goto j
}
ak=b+h<<4+48
al=v-h
D=al&7
if D!=0{goto M
}
ap=ak
aq=al
N:if 4294967288<uint32(h-v){goto j
}
d=ap
ar=aq
O:f=0
*_i32(a,uint32(d+120))=f
*_i32(a,uint32(d+104))=f
*_i32(a,uint32(d+88))=f
*_i32(a,uint32(d+72))=f
*_i32(a,uint32(d+56))=f
*_i32(a,uint32(d+40))=f
*_i32(a,uint32(d+24))=f
as=8
*_i32(a,uint32(d+as))=f
at=ar-as
if at!=0{d=d+128
ar=at
goto O
}
j:F= *_i32(a,uint32(c)+36)
if F&1!=0{goto P
}
au=F
Q: *(*int32)(unsafe.Add(a,_consts[67]))=b
*_i32(a,uint32(b)+40)=au
av= *(*int32)(unsafe.Add(a,_consts[71]))
if av==8755{goto R
}
aw= *_i32(a,uint32(b)+32)
bg= *_i32(a,uint32(aw))
bh= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bh|131072
m.T0[av].(func(*base.Module,int32))(m,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
k=aw
n=bg
goto b
L:if L&262144!=0{goto g
}
s= *_i32(a,uint32(b)+28)
t= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(t)+20)
a7=int32(*_u8(a,uint32(t)+5))
if a7&1==0{goto S
}
T:N=s<<4
a9= *_i32(a,uint32(t)+44)
ba= *_i32(a,uint32(t)+60)
O=a9+ba
if l==O{goto U
}
R=b+N
S=(O-l)<<4
if l+1==s{goto V
}
T=s-l
i=R
U=0
V=T& -2
W:u=i+S
W=40
X=i+W
Y= *_i32(a,uint32(X))
*_i32(a,uint32(u+W))=Y
Z=0
*_i32(a,uint32(X))=Z
B=32
bT= *_i64(a,uint32(i+B))
*_i64(a,uint32(u+B))=bT
aa=24
ab=i+aa
ac= *_i32(a,uint32(ab))
*_i32(a,uint32(u+aa))=ac
ad=16
bU= *_i64(a,uint32(i+ad))
*_i64(a,uint32(u+ad))=bU
*_i32(a,uint32(ab))=Z
C=ac|(U|Y)
ae=i-B
af=V-2
if af!=0{i=ae
U=C
V=af
goto W
}
if T&1==0{aj=C
goto X
}
ag=C
o=ae+32
Y:ah=S+o
ai= *_i32(a,uint32(o)+8)
*_i32(a,uint32(ah)+8)=ai
bV= *_i64(a,uint32(o))
*_i64(a,uint32(ah))=bV
*_i32(a,uint32(o)+8)=0
aj=ag|ai
X:if aj&65280==0{goto k
}
Z:bc= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bc|524288
k:goto g
S:a8= *_i32(a,uint32(b))
*_i32(a,uint32(b))=a8+l*28
goto T
U:A=b+N+41
P=l-s
aa:bb=int32(*_u8(a,uint32(A)))
if bb!=0{goto Z
}
Q=P+1
if Q!=0{A=A-16
P=Q
goto aa
}
goto k
V:ag=0
o=R+32
goto Y
M:E=ak
am=D
ab: *_i32(a,uint32(E+8))=0
an=E+16
ao=am-1
if ao!=0{E=an
am=ao
goto ab
}
ap=an
aq=v-h-D
goto N
P:bd= *(*int32)(unsafe.Add(a,_consts[72]))
be= *_i32(a,uint32(bd+F))
au=be
goto Q
R:bf= *_i32(a,uint32(b))
w=bf|1
goto f
F:ay=ax
goto G
H: *(*int32)(unsafe.Add(a,_consts[69]))=65536
m.Gophper.Yield(m)
a=m.M
goto I
J:Fn12099(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto K
u:p=b+48
aB=aA
ac:bp=int32(*_u8(a,uint32(p+9)))
if bp==0{goto l
}
aC= *_i32(a,uint32(p))
bq= *_i32(a,uint32(aC))
aD=bq-1
*_i32(a,uint32(aC))=aD
if aD!=0{goto l
}
br= *_i32(a,uint32(p))
Fn13802(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
l:aE=aB-1
if aE!=0{p=p+16
aB=aE
goto ac
}
goto v
w:bu= *_i32(a,uint32(b)+44)
Fn12107(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto x
y:Fn13802(m,j)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
k=l0
n=l1
goto b
z:bz=int32(*_u8(a,uint32(j)+17))
if bz&2==0{k=l0
n=l1
goto b
}
aH= *_i32(a,uint32(j)+8)
bA= *_i32(a,uint32(aH)+4)
aI=aH
aJ=bA
goto A
B:Fn13596(m,q)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto e
C:bI=28089384
e= *(*int32)(unsafe.Add(a,_consts[73]))
aL= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[73]))=aL
bW= *_i64(a,uint32(aL))
*(*int64)(unsafe.Add(a,_consts[66]))=bW
bJ= *_i32(a,uint32(e)+4)
aM=bJ-e
if aM==16384{goto ad
}
aO= *(*int32)(unsafe.Add(a,_consts[74]))
if 31<uint32(aO){goto m
}
bN= *(*int32)(unsafe.Add(a,_consts[75]))
if aM!=bN{goto m
}
bO=28090640
bP= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(e)+8)=bP
*(*int32)(unsafe.Add(a,_consts[74]))=aO+1
*(*int32)(unsafe.Add(a,_consts[76]))=e
goto c
ad:aN= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(aN)<=31{goto ae
}
Fn11415(m,e)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto c
ae:bK=28090648
bL= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(e)+8)=bL
*(*int32)(unsafe.Add(a,_consts[77]))=aN+1
*(*int32)(unsafe.Add(a,_consts[78]))=e
goto c
m:Fn11415(m,e)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto c
D:G= *_i32(a,uint32(k))
bS=int32(*_u8(a,uint32(G)+24))
if bS==149{w=G
goto f
}
*(*int32)(unsafe.Add(a,_consts[79]))=G
aP=28089832
*_i32(a,uint32(k))=aP
w=aP
goto f
}
func Fn13734(m*base.Module,l0 int32){a:=m.M
var aE,b,aF,W,aG,F,k,q,r,l,aH,X,aI,G,H,aJ int32
var Y,aK,I,J,aL,Z,D,aa,n,ab,d,ac,ad,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,K,ae,af,aY,f,ag,L int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,o,a9,ba,ah,bb,bc int32
var j,ai,bd,aj,be,s,bf,c,ak,g,t,al,am,N,bg,an int32
var bh,ao,bi,bj,ap,bk,E,aq,bl,ar,bm,u,h,bn,bo,O int32
var P,bp,as,bq,Q,R,br,at,v,bs,S,bt,bu,bv,e,bw int32
var au,bx,by,bz,bA,bB,w,bC,bD,T,bE,av,bF,x,bG,bH int32
var U,bI,bJ,bK,aw,y,z,bL,ax,bM,i,bN,A,bO,bP,ay int32
var bQ,az,bR,aA,bS,aB,V,bT,p,bU,bV,bW,aC,B,C,bX int32
var aD,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,b6,b7 int64
_,_,_,_=aT,a5,bJ,bV
aE=m.G0
b=aE-32
m.G0=b
aF=int32(*_u8(a,uint32(l0)+144))
if aF!=0{goto d
}
W=l0+136
o:aG=int32(*_u8(a,uint32(l0)+81))
if aG==0{goto p
}
be=int32(*_u8(a,uint32(l0)+104))
if be!=0{goto d
}
s= *_i32(a,uint32(l0)+112)
bf= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(bf)+24)
ak= *(*int32)(unsafe.Add(a,_consts[57]))
g=ak+s*12
t= *_i32(a,uint32(g))
if c!=t{goto q
}
r:bs= *_i32(a,uint32(g)+4)
S=bs
s:bt= *_i32(a,uint32(c)+20)
if uint32(bt)<=uint32(S){goto t
}
bv= *_i32(a,uint32(c)+16)
e=bv+S<<5
bw=int32(*_u8(a,uint32(e)+8))
if bw==0{goto b
}
au= *_i32(a,uint32(e)+24)
if au!=0{goto u
}
v:bA=int32(*_u8(a,uint32(l0)+80))
if bA!=1{goto j
}
bB=int32(*_u8(a,uint32(e)+8))
if bB==10{goto j
}
w=Fn11437(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i64(a,uint32(w))=111669149697
b6= *_i64(a,uint32(e))
bD= *_i32(a,uint32(e)+8)
*_i32(a,uint32(w)+24)=0
*_i32(a,uint32(w)+16)=bD
*_i64(a,uint32(w)+8)=b6
*_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=w
j:T= *_i32(a,uint32(e))
bE= *_i32(a,uint32(e)+4)
av= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l0)+144)=av
*_i32(a,uint32(l0)+140)=bE
*_i32(a,uint32(l0)+136)=T
if av&65280!=0{goto w
}
x:x= *_i32(a,uint32(e)+24)
if x!=0{goto y
}
b7= *_i64(a,uint32(e)+16)
*_i32(a,uint32(l0)+128)=4
*_i64(a,uint32(l0)+120)=b7
b:b1=int32(*_u8(a,uint32(l0)+144))
if b1!=0{goto d
}
b2= *(*int32)(unsafe.Add(a,_consts[2]))
if b2!=0{goto d
}
Fn13737(m,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto o
d:m.G0=b+32
return
e:p= *_i32(a,uint32(d)+8)
bU=int32(*_u8(a,uint32(p)+20))
if bU==0{goto z
}
*_i32(a,uint32(l0)+120)=p
bZ=int32(*_u8(a,uint32(p)+4))
if bZ&64!=0{goto A
}
b0= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b0+1
*_i32(a,uint32(l0)+128)=262
goto b
k:bT= *_i32(a,uint32(V))
*_i32(a,uint32(V))=bT+1
goto e
i:U= *_i32(a,uint32(d)+8)
bI=int32(*_u8(a,uint32(U)+20))
if bI==0{goto B
}
i=U
C:bN= *_i32(a,uint32(d)+20)
A=Fn11639(m,bN,F,i,1,W)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(d)+8)
if i==bP{goto f
}
ay= *_i32(a,uint32(i)+4)
if ay&64!=0{goto f
}
bQ= *_i32(a,uint32(i))
az=bQ-1
*_i32(a,uint32(i))=az
if az!=0{goto f
}
if ay&128!=0{goto D
}
Fn11415(m,i)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
f:if A==28089048{goto b
}
if A==W{goto e
}
aA= *_i32(a,uint32(A))
bS= *_i32(a,uint32(A)+4)
aB= *_i32(a,uint32(A)+8)
*_i32(a,uint32(l0)+144)=aB
*_i32(a,uint32(l0)+140)=bS
*_i32(a,uint32(l0)+136)=aA
if aB&65280==0{goto e
}
V=aA
goto k
p:F= *_i32(a,uint32(l0)+48)
k= *_i32(a,uint32(l0)+88)
q=0
r= *_i32(a,uint32(k)+20)
l= *_i32(a,uint32(k+32))
aH= *_i32(a,uint32(k)+8)
X=aH&4
if X!=0{goto E
}
if uint32(r)<=uint32(l){n=q
goto c
}
aK= *_i32(a,uint32(k)+16)
I=l
J=aK+l<<5+8
F:aL=int32(*_u8(a,uint32(J)))
if aL!=0{D=I
goto l
}
Z=I+1
if r!=Z{I=Z
J=J+32
goto F
}
n=q
c:ab=n
G:d= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(d)+36)
if ac!=0{goto H
}
aX= *_i32(a,uint32(d))
K=F+aX
ae=int32(*_u8(a,uint32(K)+8))
if ae==12{goto I
}
f=K
ag=ae
J:L=ag&255
if L==0{goto b
}
aZ=int32(*_u8(a,uint32(l0)+80))
if aZ==0{goto K
}
if L==10{j=f
goto g
}
a1=int32(*_u8(a,uint32(d)+4))
if a1&128!=0{goto L
}
o=Fn11437(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i64(a,uint32(o))=111669149697
b4= *_i64(a,uint32(f))
ba= *_i32(a,uint32(f)+8)
ah=0
*_i32(a,uint32(o)+24)=ah
*_i32(a,uint32(o)+16)=ba
*_i64(a,uint32(o)+8)=b4
*_i32(a,uint32(f)+8)=778
*_i32(a,uint32(f))=o
bb= *_i32(a,uint32(d)+28)
if bb&33554431==ah{j=f
goto g
}
Fn12096(m,o+24,d)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
j=f
g:ai= *_i32(a,uint32(j))
bd= *_i32(a,uint32(j)+4)
aj= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l0)+144)=aj
*_i32(a,uint32(l0)+140)=bd
*_i32(a,uint32(l0)+136)=ai
if aj&65280==0{goto e
}
V=ai
goto k
l:if uint32(r)<=uint32(D){n=q
goto c
}
aa= *_i32(a,uint32(k)+16)
if X!=0{goto M
}
n=aa+D<<5
goto c
E:if uint32(r)<=uint32(l){n=q
goto c
}
aI= *_i32(a,uint32(k)+16)
G=l
H=aI+l<<4+8
N:aJ=int32(*_u8(a,uint32(H)))
if aJ!=0{D=G
goto l
}
Y=G+1
if r!=Y{G=Y
H=H+16
goto N
}
n=q
goto c
M:ab=aa+D<<4
goto G
H:ad= *_i32(a,uint32(ac))
if ad==0{goto O
}
aO=int32(*_u8(a,uint32(l0)+80))
if aO!=1{goto i
}
aP=int32(*_u8(a,uint32(ad)+5))
if aP&16!=0{goto i
}
P:aQ= *_i32(a,uint32(F)+16)
aR= *_i32(a,uint32(aQ)+4)
aS= *_i32(a,uint32(d)+8)
aT=Fn11837(m,aS,b+28,b+24,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+16)=aR
aV= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+20)=aV
Fn13876(m,0,8610883,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
O:aM=int32(*_u8(a,uint32(d)+5))
if aM&2!=0{goto b
}
aN=int32(*_u8(a,uint32(l0)+80))
if aN!=0{goto P
}
goto i
a:return
I:af= *_i32(a,uint32(K))
aY=int32(*_u8(a,uint32(af)+8))
f=af
ag=aY
goto J
K:if L!=10{j=f
goto g
}
a0= *_i32(a,uint32(f))
j=a0+8
goto g
L:a2= *_i32(a,uint32(d)+20)
a3= *_i32(a,uint32(a2)+4)
a4= *_i32(a,uint32(d)+8)
a5=Fn11837(m,a4,b+28,b+24,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b))=a3
a7= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=a7
Fn13876(m,0,8610771,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
q:al= *_i32(a,uint32(g)+8)
if s!=al{goto Q
}
E=t
R:if 4294967293<uint32(E-1){goto m
}
aq=int32(*_u8(a,uint32(E)+10))
if aq==255{goto m
}
bl=aq-1
*_u8(a,uint32(E)+10)=uint8(bl)
m:ar=int32(*_u8(a,uint32(c)+10))
if ar!=255{goto S
}
T: *_i32(a,uint32(g))=c
u= *_i32(a,uint32(c)+20)
h= *_i32(a,uint32(c)+32)
bn=int32(*_u8(a,uint32(c)+8))
if bn&4!=0{goto U
}
if uint32(u)<=uint32(h){v=h
goto h
}
bq= *_i32(a,uint32(c)+16)
Q=h
R=bq+h<<5+8
V:br=int32(*_u8(a,uint32(R)))
if br!=0{v=Q
goto h
}
at=Q+1
if u!=at{Q=at
R=R+32
goto V
}
W:v=u
h: *_i32(a,uint32(g)+4)=v
goto r
Q:am=al
X:N=ak+am*12
bg= *_i32(a,uint32(N))
if c==bg{goto Y
}
ap= *_i32(a,uint32(N)+8)
if ap!=s{am=ap
goto X
}
Fn13277(m,s)
a=m.M
bk= *_i32(a,uint32(g))
E=bk
goto R
Y:if 4294967293<uint32(t-1){goto n
}
an=int32(*_u8(a,uint32(t)+10))
if an==255{goto n
}
bh=an-1
*_u8(a,uint32(t)+10)=uint8(bh)
n:ao=int32(*_u8(a,uint32(c)+10))
if ao!=255{goto Z
}
aa:b5= *_i64(a,uint32(N))
*_i64(a,uint32(g))=b5
Fn13277(m,s)
a=m.M
bj= *_i32(a,uint32(g)+4)
S=bj
goto s
Z:bi=ao+1
*_u8(a,uint32(c)+10)=uint8(bi)
goto aa
S:bm=ar+1
*_u8(a,uint32(c)+10)=uint8(bm)
goto T
U:if uint32(u)<=uint32(h){v=h
goto h
}
bo= *_i32(a,uint32(c)+16)
O=h
P=bo+h<<4+8
ab:bp=int32(*_u8(a,uint32(P)))
if bp!=0{v=O
goto h
}
as=O+1
if u!=as{O=as
P=P+16
goto ab
}
goto W
t:bu=1
*_u8(a,uint32(l0)+104)=uint8(bu)
goto b
u:bx= *_i32(a,uint32(l0)+48)
by=Fn13549(m,bx,au,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{goto b
}
goto v
w:bF= *_i32(a,uint32(T))
*_i32(a,uint32(T))=bF+1
goto x
y: *_i32(a,uint32(l0)+120)=x
bG=int32(*_u8(a,uint32(x)+4))
if bG&64==0{bH= *_i32(a,uint32(x))
*_i32(a,uint32(x))=bH+1
*_i32(a,uint32(l0)+128)=262
goto b
}
*_i32(a,uint32(l0)+128)=6
goto b
B:bJ=Fn11837(m,U,b+28,b+24,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aw= *_i32(a,uint32(b)+24)
y=Fn37997(m,aw)
a=m.M
z=Fn11462(m,(y+28)&-8)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(z)+16)=y
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
ax=z+20
if y!=0{goto ac
}
ad:bM=0
*_u8(a,uint32(y+ax))=uint8(bM)
i=z
goto C
ac:base.MemoryCopy(m,ax,aw,y)
goto ad
D:Fn38023(m,i)
a=m.M
goto f
z:bV=Fn11837(m,p,b+28,b+24,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aC= *_i32(a,uint32(b)+24)
B=Fn37997(m,aC)
a=m.M
C=Fn11462(m,(B+28)&-8)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(C)+16)=B
*_i64(a,uint32(C)+8)=0
*_i64(a,uint32(C))=94489280513
aD=C+20
if B!=0{goto ae
}
af: *_i32(a,uint32(l0)+128)=262
*_i32(a,uint32(l0)+120)=C
bY=0
*_u8(a,uint32(B+aD))=uint8(bY)
goto b
ae:base.MemoryCopy(m,aD,aC,B)
goto af
A: *_i32(a,uint32(l0)+128)=6
goto b
}
func Fn14248(m*base.Module)int32{a:=m.M
var V,b,W,X,Y,Z,s,t,aa,ab,ac,ad,ae,u,v,af int32
var f,w,ag,x,ah,ai,aj,ak,al,y,am,an,j,ao,g,z int32
var A,k,B,h,c,ap,aq,ar,C,as,D,at,au,av,aw,i int32
var E,ax,ay,az,aA,aB,aC,F,G,H,I,J,d,aD,aE,aF int32
var aG,aH,aI,e,aJ,aK,aL,l,aM,n,aN,aO,aP,aQ,aR,aS int32
var aT,K,aU,aV,aW,aX,L,N,O,aY,o,p,P,q,aZ,Q int32
var R,a0,a1,a2,S,a3,a4,a5,a6,a7,T,U,a8,a9,ba,bb int32
var bc,bd,r int32
_,_,_,_,_,_,_,_,_=ab,ad,ag,ah,aW,a1,a6,a9,bb
V=m.G0
b=V-144
m.G0=b
*_i64(a,uint32(b)+8)=4294967296
W=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if W!=1{goto f
}
X=Fn14047(m,b+8,1,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto f
}
Fn14240(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[81]))
t= *(*int32)(unsafe.Add(a,_consts[82]))
if t!=0{goto p
}
q:ad=Fn37926(m,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f:u= *(*int32)(unsafe.Add(a,_consts[83]))
if u==0{goto r
}
*(*int32)(unsafe.Add(a,_consts[83]))=0
c=u&255
s:Fn14239(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if aq!=1{goto g
}
ar= *(*int32)(unsafe.Add(a,_consts[84]))
C=0
if base.B2i32(c==127)|base.B2i32(uint32(c)<32)|base.B2i32(ar!=C)==C{goto g
}
Fn14240(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g:D=0
*(*uint8)(unsafe.Add(a,_consts[85]))=uint8(D)
*(*int32)(unsafe.Add(a,_consts[86]))=D
at=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
au=Fn14254(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn14239(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[84]))
if int32(1)<<(uint(i)%32)&958!=0{goto t
}
E=0
u:if E!=0{goto d
}
ax= *(*int32)(unsafe.Add(a,_consts[88]))
if 0<ax{goto d
}
ay= *(*int32)(unsafe.Add(a,_consts[86]))
*(*int32)(unsafe.Add(a,_consts[89]))=ay
az=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if az!=0{goto d
}
aA=0
*(*uint8)(unsafe.Add(a,_consts[87]))=uint8(aA)
d:if i==7{goto h
}
aB= *(*int32)(unsafe.Add(a,_consts[88]))
if 0<aB{goto h
}
*_u8(a,uint32(b)+8)=uint8(c)
if at&1!=0{goto b
}
if au^1!=0{goto b
}
aC= *(*int32)(unsafe.Add(a,_consts[90]))
F=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
G=1
H=F^G
I=aC-H&G
J=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
d=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
if i!=0{e=d
goto c
}
if J&1!=0{e=d
goto c
}
aD= *(*int32)(unsafe.Add(a,_consts[93]))
aE= *(*int32)(unsafe.Add(a,_consts[94]))
if aD!=aE{e=d
goto c
}
if d&1!=0{e=d
goto c
}
aF=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if(H|aF)&1!=0{goto i
}
aG= *(*int32)(unsafe.Add(a,_consts[95]))
if 0<aG{goto i
}
aH= *(*int32)(unsafe.Add(a,_consts[96]))
if aH+4<=I{e=0
goto c
}
i:aI=1
*(*uint8)(unsafe.Add(a,_consts[80]))=uint8(aI)
j:T= *(*int32)(unsafe.Add(a,_consts[81]))
U= *(*int32)(unsafe.Add(a,_consts[82]))
if U!=0{goto v
}
w:bb=Fn37926(m,T)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
h:bd= *(*int32)(unsafe.Add(a,_consts[97]))
r=base.B2i32(bd!=0)
k:m.G0=b+144
return r
a:return 0
p:aa= *(*int32)(unsafe.Add(a,_consts[98]))
ab=Fn37951(m,aa,1,t,s)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[82]))=0
goto q
r:v=Fn14034(m,0,b+143,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if v!=1{goto x
}
y:an=int32(*_u8(a,uint32(b)+143))
c=an
goto s
e:j=1
*(*uint8)(unsafe.Add(a,_consts[99]))=uint8(j)
ao= *(*int32)(unsafe.Add(a,_consts[84]))
if ao&-2!=8{r=j
goto k
}
g= *(*int32)(unsafe.Add(a,_consts[100]))
if g==0{goto l
}
z= *_i32(a,uint32(g))
if z==0{goto l
}
A=z
k=g+4
z:Fn38023(m,A)
a=m.M
B= *_i32(a,uint32(k))
if B!=0{A=B
k=k+4
goto z
}
l:Fn38023(m,g)
a=m.M
h=0
*(*uint8)(unsafe.Add(a,_consts[101]))=uint8(h)
*(*int32)(unsafe.Add(a,_consts[84]))=h
*(*int32)(unsafe.Add(a,_consts[100]))=h
*(*uint8)(unsafe.Add(a,_consts[102]))=uint8(h)
r=j
goto k
x:f=v
A:w= *(*int32)(unsafe.Add(a,_consts[12]))
ag=base.B2i32(0<=f)
if 0<=f{goto m
}
if w!=27{goto m
}
base.MemoryFill(m,b+8,int32(0),int32(128))
x=0
ah=Fn14127(m,x,b+8,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n:y=Fn14034(m,0,b+143,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if y!=1{f=y
goto A
}
goto y
m:if 0<=f{goto e
}
if w!=6{goto e
}
*_i64(a,uint32(b)+8)=4294967296
aj=Fn14047(m,b+8,1,-1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 0<=aj{goto n
}
al= *(*int32)(unsafe.Add(a,_consts[12]))
if al!=27{goto e
}
goto n
t:E=base.B2i32(uint32(i)<=9)
goto u
o:K=1
Fn14255(m,28158292,K,b+8,K)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[103]))=aV
aW=28158412
aX= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=aX+1
L= *(*int32)(unsafe.Add(a,_consts[98]))
N= *(*int32)(unsafe.Add(a,_consts[82]))
O=N+2
aY= *(*int32)(unsafe.Add(a,_consts[105]))
if uint32(aY)<uint32(O){goto B
}
Q=L
R=N
C:a0=int32(*_u8(a,uint32(b+8)))
*_u8(a,uint32(R+Q))=uint8(a0)
a1=28158628
a2= *(*int32)(unsafe.Add(a,_consts[82]))
S=a2+1
*(*int32)(unsafe.Add(a,_consts[82]))=S
a3= *(*int32)(unsafe.Add(a,_consts[98]))
a4=0
*_u8(a,uint32(a3+S))=uint8(a4)
goto j
b:Fn14240(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto j
c:aJ=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if F&aJ==0{goto b
}
if e&1!=0{goto b
}
if uint32((c-127)&255)<161{goto b
}
if 127<uint32(c){goto b
}
aK= *(*int32)(unsafe.Add(a,_consts[93]))
aL= *(*int32)(unsafe.Add(a,_consts[94]))
if aK!=aL{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[106]))
aM= *(*int32)(unsafe.Add(a,_consts[95]))
if l!=aM{goto b
}
n= *(*int32)(unsafe.Add(a,_consts[96]))
aN= *(*int32)(unsafe.Add(a,_consts[103]))
if n!=aN{goto b
}
if I<=n+1{goto b
}
aO= *(*int32)(unsafe.Add(a,_consts[107]))
if aO!=l{goto b
}
aP= *(*int32)(unsafe.Add(a,_consts[104]))
if aP!=n{goto b
}
aQ= *(*int32)(unsafe.Add(a,_consts[108]))
if aQ!=l+1{goto b
}
if J&1==0{goto o
}
aR=Fn14238(m)
a=m.M
if aR==0{goto o
}
aS=1
*(*uint8)(unsafe.Add(a,_consts[109]))=uint8(aS)
goto b
D:a5= *(*int32)(unsafe.Add(a,_consts[110]))
a6=Fn37951(m,9722571,24,1,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:o=1
p=O<<(uint(o)%32)
*(*int32)(unsafe.Add(a,_consts[105]))=p
if uint32(p)<=uint32(o){goto E
}
P=p
F:q=Fn38025(m,L,P)
a=m.M
if q==0{goto D
}
*(*int32)(unsafe.Add(a,_consts[98]))=q
aZ= *(*int32)(unsafe.Add(a,_consts[82]))
Q=q
R=aZ
goto C
E:P=o
goto F
v:a8= *(*int32)(unsafe.Add(a,_consts[98]))
a9=Fn37951(m,a8,1,U,T)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[82]))=0
goto w
}
func Fn14542(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var av,aw,ax,ay,az,O,n,aA,P,aB,Q,aC,c,b,aD,j int32
var R,aE,S,T,t,U,aF,V,aG,W,u,aH,aI,aJ,aK,aL int32
var v,i,X,o,aM,w,k,aN,aO,aP,x,aQ,aR,y,l,Y int32
var aS,aT,Z,aa,aU,z,ab,aV,A,aW,aX,aY,B,ac,aZ,C int32
var ad,a0,a1,a2,D,ae,a3,E,af,a4,a5,a6,a7,a8,p,a9 int32
var F,ba,q,G,ag,bb,ah,bc,bd,g,be,bf,r,bg,H,ai int32
var bh,bi,bj,bk,h,d,bl,bm,bn,bo,bp,bq,br,bs,aj,f int32
var bt,I,bu,bv,ak,bw,bx,by,bz,al,bA,bB,bC,bD,am,bE int32
var bF,bG,bH,bI,bJ,bK,bL,bM,J,an,K,ao,bN,bO,L,s int32
var N,ap,aq,bP,ar,bQ,bR,bS,bT,e,as,bU,at,au,bV,bW int32
av=m.G0
aw=m.G4
if av-aw<65536{goto E
}
ax=m.G0
m.G0=ax-32
ay= *_i32(a,uint32(l1)+28)
az=int32(*_u8(a,uint32(ay)+16))
if az&1!=0{goto f
}
O=0
n= *_i32(a,uint32(l0)+68)
aA= *_i32(a,uint32(n)+112)
P= *_i32(a,uint32(n)+116)
if O<aA-P{goto F
}
G:Q=Fn14735(m,l0,2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if Q!=0{goto H
}
at=l1
I:au=0
Fn14607(m,l0,at,au,602,au)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
f:bW=m.G0
m.G0=bW+32
return
E:base.Wasm_trap_unreachable()
for{}
F: *_i32(a,uint32(n)+96)=O
aB= *_i32(a,uint32(n)+104)
*_i32(a,uint32(n)+100)=aB+P<<4
goto G
a:return
H:c=l1
b=Q
J:aD= *_i32(a,uint32(b)+44)
if aD!=6{goto j
}
j= *_i32(a,uint32(b)+28)
R= *_i32(a,uint32(c)+28)
if j==R{goto k
}
if j!=0{goto K
}
S=0
L:T= *_i32(a,uint32(c))
if T==0{goto j
}
t=T
M:U= *_i32(a,uint32(t)+28)
if U!=0{goto N
}
O:V= *_i32(a,uint32(t))
if V!=0{t=V
goto M
}
j:if b==0{goto P
}
aG= *_i32(a,uint32(b)+44)
W=base.B2i32(aG==4)
Q:if W==0{goto R
}
*_i32(a,uint32(b))=c
u= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=u
if u==0{goto l
}
*_i32(a,uint32(u)+8)=b
*_i32(a,uint32(c)+16)=b
e=c
b:as=Fn14735(m,l0,2)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if as!=0{c=e
b=as
goto J
}
at=e
goto I
c:Fn14607(m,l0,c,b,565,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
e=c
goto b
m:if b==0{goto S
}
an= *_i32(a,uint32(b)+44)
if an==5{goto T
}
K=base.B2i32(an==7)
n:if K==0{goto c
}
ao= *_i32(a,uint32(b)+28)
if ao==0{goto o
}
bN= *_i32(a,uint32(ao))
if bN!=17{goto o
}
Fn14541(m,l0,c)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
o: *_i32(a,uint32(b))=c
L= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=L
if L!=0{goto U
}
*_i32(a,uint32(c)+12)=b
V: *_i32(a,uint32(c)+16)=b
s= *_i32(a,uint32(b)+28)
if s==0{e=c
goto b
}
N= *_i32(a,uint32(l0)+68)
ap= *_i32(a,uint32(s)+16)
if ap&1!=0{goto W
}
if ap&16!=0{goto i
}
*_i32(a,uint32(N)+16)=0
i:ar= *_i32(a,uint32(s)+20)
if ar==0{e=c
goto b
}
bQ= *_i32(a,uint32(b)+44)
if bQ==7{e=c
goto b
}
*_i32(a,uint32(N)+72)=b
m.T0[ar].(func(*base.Module,int32,int32,int32))(m,l0,b,2)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
e=c
goto b
l: *_i32(a,uint32(c)+12)=b
*_i32(a,uint32(c)+16)=b
e=c
goto b
R:v= *_i32(a,uint32(b)+44)
if 13<uint32(v){goto g
}
if int32(1)<<(uint(v)%32)&7948==0{goto X
}
*_i32(a,uint32(b))=c
w= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=w
if w==0{goto p
}
*_i32(a,uint32(w)+8)=b
q: *_i32(a,uint32(c)+16)=b
Y:l=1
e:if l!=0{e=c
goto b
}
Y= *_i32(a,uint32(b)+28)
if Y==0{goto c
}
aS= *_i32(a,uint32(Y))
if aS!=80{goto Z
}
aa:bi= *_i32(a,uint32(b)+44)
if bi!=5{goto c
}
Fn14607(m,l0,c,b,654,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn14541(m,l0,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
h=17
d=27832384
ab:bl= *_i32(a,uint32(d-96))
if bl==h{goto ac
}
bm= *_i32(a,uint32(d+-64))
if bm==h{goto ad
}
bn= *_i32(a,uint32(d-32))
if bn==h{goto ae
}
bo= *_i32(a,uint32(d))
if bo==h{aj=d
goto r
}
bp= *_i32(a,uint32(d+32))
if bp==h{goto af
}
bq= *_i32(a,uint32(d- -64))
if bq==h{goto ag
}
br= *_i32(a,uint32(d+96))
if br==h{goto ah
}
bs= *_i32(a,uint32(d+128))
if bs==h{goto ai
}
if uint32(d+160)<27837152{d=d+256
goto ab
}
f=0
d:bt= *_i32(a,uint32(f))
I=Fn14731(m,l0,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn14607(m,l0,b,I,627,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ak= *_i32(a,uint32(l0)+uint32(_consts[111]))
bw= *_i32(a,uint32(I)+32)
bx= *_i32(a,uint32(ak))
by= *_i32(a,uint32(bx)+8)
m.T0[by].(func(*base.Module,int32,int32))(m,ak,bw)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
al= *_i32(a,uint32(l0)+uint32(_consts[111]))
bA= *_i32(a,uint32(al))
bB= *_i32(a,uint32(bA)+8)
m.T0[bB].(func(*base.Module,int32,int32))(m,al,I)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+60)=1
*_i32(a,uint32(b)+44)=5
bD= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+24)=bD
am= *_i32(a,uint32(l0)+uint32(_consts[111]))
bE= *_i32(a,uint32(b)+32)
bF= *_i32(a,uint32(am))
bG= *_i32(a,uint32(bF)+8)
m.T0[bG].(func(*base.Module,int32,int32))(m,am,bE)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l0)+uint32(_consts[111]))
bJ= *_i32(a,uint32(f)+4)
bK=Fn14437(m,bI,bJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(b)+32)=bK
Fn14720(m,l0,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b))=c
J= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=J
if J==0{goto l
}
*_i32(a,uint32(J)+8)=b
*_i32(a,uint32(c)+16)=b
e=c
goto b
k:if j!=0{goto aj
}
ak:if j==R{goto al
}
Fn14607(m,l0,c,b,601,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aK)+12)=1
am: *_i32(a,uint32(c)+56)=1
Fn14541(m,l0,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto f
K:aE= *_i32(a,uint32(j))
S=aE
goto L
N:aF= *_i32(a,uint32(U))
if aF==S{goto k
}
goto O
P:W=0
goto Q
aj:aH= *_i32(a,uint32(j))
if aH|32==48{goto c
}
goto ak
al:Fn14716(m,l0,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto am
s: *_i32(a,uint32(b))=i
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(i)+12)=b
goto Y
an: *_i32(a,uint32(i)+16)=b
goto s
p: *_i32(a,uint32(c)+12)=b
goto q
g:k=0
aN= *_i32(a,uint32(b)+28)
if aN==k{l=k
goto e
}
aO=Fn14580(m,b)
a=m.M
if aO==0{l=k
goto e
}
aP=Fn14583(m,b)
a=m.M
if aP==0{l=k
goto e
}
x= *_i32(a,uint32(b)+28)
if x!=0{goto ao
}
ap:aR=int32(*_u8(a,uint32(x)+9))
if aR&224==0{l=k
goto e
}
*_i32(a,uint32(b))=c
y= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=y
if y==0{goto p
}
*_i32(a,uint32(y)+8)=b
goto q
X:if v!=13{goto g
}
i=c
aq:if i==0{goto g
}
X= *_i32(a,uint32(i))
if X!=0{i=X
goto aq
}
o= *_i32(a,uint32(i)+12)
if o==0{goto an
}
aM= *_i32(a,uint32(o)+44)
if aM==13{goto g
}
*_i32(a,uint32(o)+4)=b
goto s
ao:aQ= *_i32(a,uint32(x))
if aQ!=0{l=k
goto e
}
goto ap
Z:if b==0{goto ar
}
aT= *_i32(a,uint32(b)+44)
Z=base.B2i32(aT==4)
as:if Z!=0{goto t
}
aa= *_i32(a,uint32(b)+28)
if aa==0{goto u
}
aU= *_i32(a,uint32(aa))
if aU==81{goto u
}
z=0
if b==z{A=z
goto v
}
ab= *_i32(a,uint32(b)+28)
if ab==0{A=z
goto v
}
aV= *_i32(a,uint32(ab)+16)
A=base.B2i32(aV&1048592!=0)
v:if A!=0{goto t
}
u:aW= *_i32(a,uint32(b)+44)
if aW==6{goto at
}
D=0
if b==D{E=D
goto w
}
ae= *_i32(a,uint32(b)+28)
if ae==0{E=D
goto w
}
a3= *_i32(a,uint32(ae)+16)
E=base.B2i32(a3&640!=0)
w:if E==0{goto au
}
av:a5= *_i32(a,uint32(l0)+68)
a6= *_i32(a,uint32(a5)+24)
if a6==0{goto aw
}
ax:a8= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(a8)+12)=1
goto f
t:ai= *_i32(a,uint32(b)+28)
if ai==0{goto m
}
bh= *_i32(a,uint32(ai))
if bh!=80{goto m
}
goto aa
ar:Z=0
goto as
at:aX= *_i32(a,uint32(l0)+68)
aY= *_i32(a,uint32(aX)+24)
if aY==0{goto c
}
B=0
if b==B{C=B
goto x
}
ac= *_i32(a,uint32(b)+28)
if ac==0{C=B
goto x
}
aZ= *_i32(a,uint32(ac)+16)
C=base.B2i32(aZ&128!=0)
x:if C==0{goto ay
}
az:a1= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(a1)+12)=1
Fn14541(m,l0,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto f
ay:ad= *_i32(a,uint32(b)+28)
if ad==0{goto c
}
a0= *_i32(a,uint32(ad))
if a0!=107{goto c
}
goto az
y:p= *_i32(a,uint32(c))
*_i32(a,uint32(b))=p
if p==0{goto z
}
a9= *_i32(a,uint32(p)+16)
if a9!=c{goto z
}
*_i32(a,uint32(p)+16)=b
A: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(c)+8)=b
Fn14607(m,l0,c,b,601,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
q= *_i32(a,uint32(b)+28)
if q==0{goto h
}
G= *_i32(a,uint32(l0)+68)
ag= *_i32(a,uint32(q)+16)
if ag&1!=0{goto aA
}
if ag&16!=0{goto B
}
*_i32(a,uint32(G)+16)=0
B:ah= *_i32(a,uint32(q)+20)
if ah==0{goto h
}
bc= *_i32(a,uint32(b)+44)
if bc==7{goto h
}
*_i32(a,uint32(G)+72)=b
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,l0,b,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
h:g=Fn14731(m,l0,84)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn14607(m,l0,c,g,583,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
r= *_i32(a,uint32(b))
*_i32(a,uint32(g))=r
if r==0{goto C
}
bg= *_i32(a,uint32(r)+16)
if bg!=b{goto C
}
*_i32(a,uint32(r)+16)=g
D: *_i32(a,uint32(g)+4)=b
*_i32(a,uint32(b)+8)=g
e=g
goto b
au:af= *_i32(a,uint32(b)+28)
if af==0{goto y
}
a4= *_i32(a,uint32(af))
if a4!=107{goto y
}
goto av
aw:Fn14607(m,l0,c,b,601,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto ax
z:F= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=F
if F==0{goto A
}
*_i32(a,uint32(F)+4)=b
goto A
aA: *_i32(a,uint32(G)+8)=0
bb= *_i32(a,uint32(q)+20)
if bb!=0{goto B
}
goto h
C:H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+8)=H
if H==0{goto D
}
*_i32(a,uint32(H)+4)=g
goto D
r:f=aj
goto d
ac:aj=d-96
goto r
ad:f=d+ -64
goto d
ae:f=d-32
goto d
af:f=d+32
goto d
ag:f=d- -64
goto d
ah:f=d+96
goto d
ai:f=d+128
goto d
S:K=0
goto n
T:K=1
goto n
U: *_i32(a,uint32(L)+8)=b
goto V
W:aq=0
*_i32(a,uint32(N)+8)=aq
bP= *_i32(a,uint32(s)+20)
if bP==aq{e=c
goto b
}
goto i
goto i
}
func Fn16754(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var Q,au,b,g,av,l,aw,ax,R,ay,h,az,z,aA,S,A int32
var aB,aC,aD,aE,u,v,T,B,aF,aG,c,aH,aI,aJ,aK,aL int32
var aM,aN,C,aO,D,aP,aQ,U,aR,aS,E,V,aT,aU,aV,W int32
var aW,aX,aY,aZ,a0,X,a1,a2,a3,a4,Y,Z,n,aa,a5,o int32
var a6,ab,a7,a8,a9,ba,p,q,w,ac,r,bb,bc,bd,F,G int32
var H,be,bf,bg,ad,ae,af,ag,bh,bi,i,j,bj,bk,I,bl int32
var bm,bn,bo,bp,bq,br,J,bs,bt,bu,k,bv,bw,bx,K,by int32
var x,ah,bz,ai,bA,bB,bC,bD,bE,bF,bG,bH,aj,bI,bJ,bK int32
var bL,bM,ak,bN,al,am,s,y,an,ao,bO,ap,bP,aq,bQ,bR int32
var L,N,O,ar,bS,bT,as,at,bU,bV,P,bW,d,e,f,bX int32
var bY,bZ,b0 int32
var t int64
Q=0
au=m.G0
b=au-304
m.G0=b
g=Fn18082(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
l= *_i32(a,uint32(l0)+4)
t=0
*_i64(a,uint32(b)+32)=t
*_i64(a,uint32(b)+24)=t
*_i64(a,uint32(b)+16)=t
*_i64(a,uint32(b)+8)=t
*_i64(a,uint32(b))=t
if g<=0{goto k
}
h= -1
az= *_i32(a,uint32(l6)+4)
z=l0+1016
aA= *_i32(a,uint32(l0)+60)
if aA!=0{goto l
}
S=l6+8
m:if l8==0{goto n
}
A=24124039
aB= *_i32(a,uint32(l0)+168)
if aB!=2{u=A
v=0
goto e
}
aC= *_i32(a,uint32(l0)+1896)
aD= *_i32(a,uint32(aC)+756)
if aD!=0{u=A
v=0
goto e
}
aE= *_i32(a,uint32(l6)+756)
u=A
v=aE
e:if v!=0{goto o
}
T=S
p:if l8!=0{goto q
}
B=z
r:aF=Fn16644(m,l0,l1,0,l6+72,az,B)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto s
}
c=Fn17984(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if c==0{goto g
}
aI=Fn17991(m,c,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI<=0{goto g
}
aK=Fn17994(m,c,b+240,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if 0<aK{goto t
}
g:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9123030,1849,8676616)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
C=0
Fn16899(m,l0,80,786691,C,C)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=C
e=c
f=h
b:Fn18832(m,b+176,64)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn18832(m,b+112,64)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn18570(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17985(m,e)
a=m.M
b0=m.ExcPending
if b0==0{m.G0=b+304
return f
}
a:return 0
k:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9123030,1803,8676616)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
R=0
Fn16899(m,l0,80,786691,R,R)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d=0
e=Q
f= -1
goto b
l:S=z
goto m
n:u=24124028
v=0
goto e
o:T=z
goto p
q:B=T
goto r
s:d=0
e=Q
f=h
goto b
t:D=0
aP=Fn16643(m,l0,l1,B,u,10,b+240,g,b+176,g)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{d=D
e=c
f=h
goto b
}
U= *_i32(a,uint32(l0)+4)
aR= *_i32(a,uint32(U))
aS= *_i32(a,uint32(U)+672)
E=0
V=Fn16642(m,aR,aS,l1,b+176,24122156,8,E,E,b+112,g,E)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if V==0{goto u
}
v:if V==0{d=D
e=c
f=h
goto b
}
aX=Fn17991(m,c,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX<=0{goto w
}
a2= *_i32(a,uint32(l0)+1856)
if a2!=1{goto h
}
a3= *_i32(a,uint32(l0)+2400)
if a3!=1{goto i
}
a4= *_i32(a,uint32(l0)+2396)
if a4!=1{goto i
}
Y=b+44
Z=b+48
n=0
if l0==n{o=n
goto d
}
if Y==0{o=n
goto d
}
if Z==0{o=n
goto d
}
aa= *_i32(a,uint32(l0)+2312)
if aa==0{o=n
goto d
}
*_i32(a,uint32(Y))=aa
a5= *_i32(a,uint32(l0)+2316)
*_i32(a,uint32(Z))=a5
o=1
d:if o==1{goto j
}
i=1885
j=786691
c:Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17929(m,9123030,i,8676616)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
I=0
Fn16899(m,l0,80,j,I,I)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
d=I
e=c
f=h
goto b
u:Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9133211,117,9007613)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
W=0
Fn16899(m,l0,80,786691,W,W)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto v
w:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9123030,1867,8676616)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
X=0
Fn16899(m,l0,80,786691,X,X)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d=D
e=c
f=h
goto b
h:bm=Fn17992(m,c,l2,l3)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if 0<bm{goto x
}
y:Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9123030,1926,8676616)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
J=0
Fn16899(m,l0,80,786691,J,J)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
d=J
e=c
f=h
goto b
j:a8= *_i32(a,uint32(l0)+60)
if a8==0{goto z
}
p=786691
q=1912
w= *_i32(a,uint32(b)+48)
if w<=0{i=q
j=p
goto c
}
if uint32(w)<4{i=q
j=p
goto c
}
ac=w-4
r= *_i32(a,uint32(b)+44)
bb=int32(*_u8(a,uint32(r)+2))
bc=int32(*_u8(a,uint32(r)+1))
bd=int32(*_u8(a,uint32(r)+3))
F=bb<<8|bc<<16|bd
if uint32(ac)<=uint32(F){i=q
j=p
goto c
}
G=ac+(F^ -1)
if uint32(G)<3{i=q
j=p
goto c
}
H=F+r
be=int32(*_u8(a,uint32(H)+6))
bf=int32(*_u8(a,uint32(H)+5))
bg=int32(*_u8(a,uint32(H)+7))
ad=be<<8|bf<<16|bg
if uint32(G-3)<uint32(ad){i=q
j=p
goto c
}
ae=w-G+ad+3
*_i32(a,uint32(b)+48)=ae
af=ae
ag=r
A:bh=Fn17992(m,c,ag,af)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if 0<bh{goto h
}
i=1919
j=786691
goto c
i:a6= *_i32(a,uint32(l0)+292)
ab=Fn17205(m,a6,3,0,b+44)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+48)=ab
if 0<ab{goto j
}
i=1892
j=332
goto c
z:a9= *_i32(a,uint32(b)+48)
ba= *_i32(a,uint32(b)+44)
af=a9
ag=ba
goto A
B:bt= *_i32(a,uint32(l))
bu= *_i32(a,uint32(l)+672)
k=Fn18572(m,bt,bu,b+112,g)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if k==0{goto C
}
x= *_i32(a,uint32(l)+672)
if x!=0{goto D
}
E: *_i32(a,uint32(b)+44)=g
bA=Fn18080(m,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(l))
bD= *_i32(a,uint32(l)+672)
bE=Fn18447(m,c,0,bA,bC,bD,k,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE<=0{goto f
}
bG=Fn18452(m,c,b+240,g)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG<=0{goto f
}
if l7!=0{goto F
}
aj=b+48
G:bI=Fn18454(m,c,aj,b+44)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI<=0{goto f
}
bK= *_i32(a,uint32(b)+44)
if bK==g{goto H
}
f:Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9123030,1951,8676616)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
ak=0
Fn16899(m,l0,80,786691,ak,ak)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
d=k
e=c
f=h
goto b
x:bo=Fn17994(m,c,b+240,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if 0<bo{goto B
}
goto y
C:Fn17928(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn17929(m,9123030,1934,8676616)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
K=0
Fn16899(m,l0,80,786691,K,K)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
d=K
e=c
f=h
goto b
D:ah=0
if x==ah{ai=ah
goto I
}
bz=Fn37997(m,x)
a=m.M
ai=bz
I: *_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=ai
*_i32(a,uint32(b)+8)=x
*_i32(a,uint32(b)+4)=4
*_i32(a,uint32(b))=8594220
goto E
H:al=1
if l7!=0{d=k
e=c
f=al
goto b
}
am=b+48
s=0
if g==s{goto J
}
if g!=1{goto K
}
O=s
ar=s
L:bS=int32(*_u8(a,uint32(l4+O)))
bT=int32(*_u8(a,uint32(am+O)))
as=ar|(bS^bT)
M:at=as
N:if at==0{d=k
e=c
f=al
goto b
}
Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9123030,1961,8676616)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
P=0
Fn16899(m,l0,51,253,P,P)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
d=k
e=c
f=P
goto b
F:aj=l5
goto G
J:at=0
goto N
K:y=s
an=s
O:ao=l4+y
bO=int32(*_u8(a,uint32(ao)))
ap=am+y
bP=int32(*_u8(a,uint32(ap)))
aq=1
bQ=int32(*_u8(a,uint32(ao+aq)))
bR=int32(*_u8(a,uint32(ap+aq)))
L=an|(bO^bP)|(bQ^bR)
N=y+2
if g&-2!=N{y=N
an=L
goto O
}
if g&1==0{as=L
goto M
}
O=N
ar=L
goto L
}
func Fn19367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,bC,b,bD,bE,c,bF,d,bG,av,s,bH,e,bI,f,bJ int32
var bK,bL,bM,bN,bO,bP,z,bQ,bR,bS,t,V,bT,bU,bV,A int32
var bW,aw,p,bX,bY,bZ,b0,b1,b2,b3,b4,W,b5,b6,ax,b7 int32
var b8,B,b9,ca,cb,C,cc,cd,X,ce,cf,ay,cg,ch,az,ci int32
var aA,cj,ck,cl,cm,cn,co,cp,aB,u,D,cq,cr,cs,E,g int32
var ct,cu,cv,cw,cx,cy,cz,aC,cA,cB,aD,cC,aE,v,cD,w int32
var cE,Y,i,cF,cG,cH,cI,aF,cJ,cK,cL,cM,cN,cO,aG,cP int32
var cQ,cR,aH,Z,aa,F,cS,cT,cU,G,x,cV,cW,cX,cY,cZ int32
var aI,c0,c1,aJ,c2,aK,H,c3,ab,c4,c5,c6,ac,I,c7,c8 int32
var c9,ad,da,db,dc,aL,dd,de,df,aM,q,ae,J,dg,dh,di int32
var K,L,dj,N,dk,dl,dm,O,dn,do,dp,aN,dq,dr,aO,aP int32
var aQ,ds,aR,aS,aT,r,aU,P,af,aV,Q,aW,aX,y,ag,aY int32
var j,k,l,n,o,aZ,a0,a1,a2,a3,a4,ah,ai,aj,ak,al int32
var am,an,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,R,S,dt,du,dv int32
var dw,dx,dy,bu,dz,bv,ao,dA,T,bw,U,ap,aq,bx,by,dB int32
var dC,ar,as,at,bz,dD,dE,au,dF,dG,bA,bB,dH,dI,dJ,dK int32
h=0
bC= *_i32(a,uint32(l0)+4)
b=Fn17281(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if b==0{goto j
}
Fn17286(m,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
c=Fn19435(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if c!=0{goto z
}
A:if c==0{goto j
}
d=Fn19435(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if d!=0{goto B
}
C:if d==0{goto D
}
s=Fn17288(m,b)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
e=Fn17288(m,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
f=Fn17288(m,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if f==0{goto b
}
bK= *_i32(a,uint32(s)+16)
*_i32(a,uint32(s)+16)=bK|4
bL= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=bL|4
bM= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=bM|4
bN= *_i32(a,uint32(l0)+16)
bO=Fn17312(m,e,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{goto b
}
z=0
if l1==z{t=z
goto k
}
bQ= *_i32(a,uint32(l1))
if bQ<=z{t=z
goto k
}
bR= *_i32(a,uint32(l1)+4)
bS= *_i32(a,uint32(bR+0))
t=bS
k:V=0
if l1==V{A=V
goto l
}
bT= *_i32(a,uint32(l1))
if bT<=1{A=V
goto l
}
bU= *_i32(a,uint32(l1)+4)
bV= *_i32(a,uint32(bU+4))
A=bV
l:if l1==0{goto E
}
bW= *_i32(a,uint32(l1))
aw=bW
F:if 0<aw{goto G
}
H:cj=Fn17351(m,e,t,24142280)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{Q=h
goto d
}
cl=Fn17351(m,f,A,24142280)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto b
}
cn=Fn17381(m,s,e,f,b)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{goto b
}
if l1==0{goto I
}
cp= *_i32(a,uint32(l1))
aB=cp
J:if 3<=aB{goto K
}
L:v=Fn17309(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if v==0{goto b
}
w=Fn17309(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if w==0{goto M
}
i=0
cF= *_i32(a,uint32(l0)+24)
cG=Fn17297(m,i,v,cF,e,b)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG==0{goto m
}
if l2==0{goto N
}
cI= *_i32(a,uint32(l2))
aF=cI
O:cJ=Fn19443(m,l2,v,aF)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ==0{goto m
}
cL= *_i32(a,uint32(l0)+24)
cM=Fn17297(m,0,w,cL,f,b)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM==0{goto n
}
if l2==0{goto P
}
cO= *_i32(a,uint32(l2))
aG=cO
Q:cP=Fn19443(m,l2,w,aG)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP==0{goto n
}
if l1==0{goto R
}
cR= *_i32(a,uint32(l1))
aH=cR
S:if aH<3{goto o
}
Z=2
T:aa=Z-2
F=0
if d==F{G=F
goto e
}
if aa<0{G=F
goto e
}
cS= *_i32(a,uint32(d))
if cS<=aa{G=F
goto e
}
cT= *_i32(a,uint32(d)+4)
cU= *_i32(a,uint32(cT+aa<<2))
G=cU
e:x=Fn17308(m)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if x==0{goto b
}
cW= *_i32(a,uint32(l0)+24)
cX=Fn17297(m,0,x,cW,G,b)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto U
}
if l2==0{goto V
}
cZ= *_i32(a,uint32(l2))
aI=cZ
W:c0=Fn19443(m,l2,x,aI)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if c0!=0{goto X
}
j=0
k=x
l=i
n=c
o=d
c:aZ=j
a0=k
a1=0
a2=l
a3=n
a4=o
Y:ah=aZ
ai=a0
aj=a1
ak=a2
al=0
am=a3
an=a4
p:a5=ah
a6=ai
a7=aj
a8=0
a9=ak
ba=al
bb=am
bc=an
Z:bd=a5
be=a6
bf=0
bg=a7
bh=a8
bi=a9
bj=ba
bk=bb
bl=bc
aa:bm=bd
bn=0
bo=be
bp=bf
bq=bg
br=bh
bs=bi
bt=bj
R=bk
S=bl
ab:Fn17307(m,bm)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
Fn17307(m,bo)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn17307(m,bs)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn17307(m,bp)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if R!=0{goto ac
}
ad:Fn19451(m,R,11903)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if S!=0{goto ae
}
af:Fn19451(m,S,11903)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if b!=0{goto ag
}
q:Fn17285(m,b)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn17305(m,bq)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn17305(m,bt)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
Fn17305(m,br)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
return bn
j:aY=0
j=aY
k=h
l=h
n=aY
o=h
goto c
a:return 0
z: *_i32(a,uint32(c)+24)=11899
goto A
B: *_i32(a,uint32(d)+24)=11899
goto C
D:av=0
j=av
k=h
l=h
n=c
o=av
goto c
b:ag=0
j=ag
k=ag
l=ag
n=c
o=d
goto c
r:y=0
bd=y
be=y
bf=aX
bg=y
bh=y
bi=h
bj=y
bk=c
bl=d
goto aa
E:aw= -1
goto F
G:p=h
ah:switch p{case 0:goto ai
case 1:goto aj
default:}
B=0
if l1==B{C=B
goto f
}
if p<0{C=B
goto f
}
b9= *_i32(a,uint32(l1))
if b9<=p{C=B
goto f
}
ca= *_i32(a,uint32(l1)+4)
cb= *_i32(a,uint32(ca+p<<2))
C=cb
f:cc=Fn17381(m,e,e,C,b)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc==0{goto b
}
X=Fn17311(m,e)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if X==0{goto b
}
if c==0{goto ak
}
cf= *_i32(a,uint32(c))
ay=cf
al:cg=Fn19443(m,c,X,ay)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg==0{aX=X
goto r
}
s:az=p+1
if l1==0{goto am
}
ci= *_i32(a,uint32(l1))
aA=ci
an:if az<aA{p=az
goto ah
}
goto H
aj:b3=Fn17381(m,e,t,A,b)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{goto b
}
W=Fn17311(m,e)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if W==0{goto b
}
if c==0{goto ao
}
b6= *_i32(a,uint32(c))
ax=b6
ap:b7=Fn19443(m,c,W,ax)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto s
}
aX=W
goto r
ai:bX=Fn17351(m,f,t,24142280)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{goto b
}
bZ= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=bZ|4
b0= *_i32(a,uint32(l0)+20)
b1=Fn17364(m,e,f,b0,b)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{goto b
}
goto s
ao:ax= -1
goto ap
ak:ay= -1
goto al
am:aA= -1
goto an
d:aW=0
j=aW
k=aW
l=Q
n=c
o=d
goto c
I:aB= -1
goto J
K:u=2
aq:D=0
if l1==D{E=D
goto g
}
if u<0{E=D
goto g
}
cq= *_i32(a,uint32(l1))
if cq<=u{E=D
goto g
}
cr= *_i32(a,uint32(l1)+4)
cs= *_i32(a,uint32(cr+u<<2))
E=cs
g:g=Fn17308(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if g==0{goto b
}
cu= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=cu|4
cv=Fn17351(m,g,E,24142280)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv==0{Q=g
goto d
}
cx=Fn17381(m,s,s,g,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{Q=g
goto d
}
if d==0{goto ar
}
cz= *_i32(a,uint32(d))
aC=cz
as:cA=Fn19443(m,d,g,aC)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{Q=g
goto d
}
aD=u+1
if l1==0{goto at
}
cC= *_i32(a,uint32(l1))
aE=cC
au:if aD<aE{u=aD
goto aq
}
goto L
ar:aC= -1
goto as
at:aE= -1
goto au
M:Y=0
aZ=Y
a0=Y
a1=v
a2=Y
a3=c
a4=d
goto Y
m:aV=0
ah=aV
ai=aV
aj=v
ak=i
al=w
am=c
an=d
goto p
N:aF= -1
goto O
n:af=0
ah=af
ai=af
aj=af
ak=i
al=w
am=c
an=d
goto p
P:aG= -1
goto Q
o:H=Fn17308(m)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if H==0{goto b
}
ab=0
if l1==ab{ac=ab
goto t
}
c4= *_i32(a,uint32(l1))
if c4<=1{ac=ab
goto t
}
c5= *_i32(a,uint32(l1)+4)
c6= *_i32(a,uint32(c5+4))
ac=c6
t:I=0
if l1==I{ad=I
goto u
}
c7= *_i32(a,uint32(l1))
if c7<=I{ad=I
goto u
}
c8= *_i32(a,uint32(l1)+4)
c9= *_i32(a,uint32(c8+0))
ad=c9
u:da=Fn17364(m,H,ac,ad,b)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da==0{goto v
}
if l3==0{goto av
}
dc= *_i32(a,uint32(l3))
aL=dc
aw:dd=Fn19443(m,l3,H,aL)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd==0{goto v
}
if l1==0{goto ax
}
df= *_i32(a,uint32(l1))
aM=df
ay:if aM<3{goto az
}
q=2
aA:ae=q-2
J=0
if c==J{K=J
goto h
}
if ae<0{K=J
goto h
}
dg= *_i32(a,uint32(c))
if dg<=ae{K=J
goto h
}
dh= *_i32(a,uint32(c)+4)
di= *_i32(a,uint32(dh+ae<<2))
K=di
h:L=Fn17308(m)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if L==0{goto b
}
N=0
if l1==N{O=N
goto i
}
if q<0{O=N
goto i
}
dk= *_i32(a,uint32(l1))
if dk<=q{O=N
goto i
}
dl= *_i32(a,uint32(l1)+4)
dm= *_i32(a,uint32(dl+q<<2))
O=dm
i:dn=Fn17364(m,L,K,O,b)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn==0{goto w
}
if l3==0{goto aB
}
dp= *_i32(a,uint32(l3))
aN=dp
aC:dq=Fn19443(m,l3,L,aN)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq==0{goto w
}
aO=1
aP=0
aQ=q+aO
if l1==aP{goto aD
}
ds= *_i32(a,uint32(l1))
aR=ds
aE:if aQ<aR{q=aQ
goto aA
}
aS=aO
aT=aP
aF:r=0
bm=r
bn=aS
bo=r
bp=r
bq=r
br=r
bs=aT
bt=r
R=c
S=d
goto ab
R:aH= -1
goto S
U:j=0
k=x
l=i
n=c
o=d
goto c
V:aI= -1
goto W
X:aJ=Z+1
if l1==0{goto aG
}
c2= *_i32(a,uint32(l1))
aK=c2
aH:if aK<=aJ{goto o
}
Z=aJ
goto T
aG:aK= -1
goto aH
v:P=0
a5=P
a6=P
a7=P
a8=H
a9=i
ba=P
bb=c
bc=d
goto Z
av:aL= -1
goto aw
w:aU=0
j=L
k=aU
l=aU
n=c
o=d
goto c
ax:aM= -1
goto ay
az:aS=1
aT=i
goto aF
aB:aN= -1
goto aC
aD:aR= -1
goto aE
ac: *_i32(a,uint32(R)+24)=11899
goto ad
ae: *_i32(a,uint32(S)+24)=11899
goto af
ag:bu= *_i32(a,uint32(b)+36)
if bu!=0{goto aI
}
dz= *_i32(a,uint32(b)+24)
bv=dz-1
*_i32(a,uint32(b)+24)=bv
ao= *_i32(a,uint32(b)+32)
dA= *_i32(a,uint32(b)+20)
T= *_i32(a,uint32(dA+bv<<2))
if uint32(ao)<=uint32(T){goto x
}
bw= *_i32(a,uint32(b)+12)
U=ao-T
*_i32(a,uint32(b)+12)=bw-U
ap=1
aq=(bw-ap)&15
if U&ap==0{ar=U
as=aq
goto y
}
bx=1
by=U-bx
if aq!=0{ar=by
as=aq-bx
goto y
}
dB= *_i32(a,uint32(b)+4)
dC= *_i32(a,uint32(dB)+320)
*_i32(a,uint32(b)+4)=dC
ar=by
as=15
y:if ao==T+ap{goto x
}
at=as
bz=ar
aJ:if at==0{goto aK
}
au=at-1
aL:if au!=0{goto aM
}
dF= *_i32(a,uint32(b)+4)
dG= *_i32(a,uint32(dF)+320)
*_i32(a,uint32(b)+4)=dG
bA=15
aN:bB=bz-2
if bB!=0{at=bA
bz=bB
goto aJ
}
x: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=T
goto q
aI: *_i32(a,uint32(b)+36)=bu-1
goto q
aK:dD= *_i32(a,uint32(b)+4)
dE= *_i32(a,uint32(dD)+320)
*_i32(a,uint32(b)+4)=dE
au=15
goto aL
aM:bA=au-1
goto aN
}
func Fn20527(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,ap,W,ah,ai,b,q,d,r,s,t,u,v,w,x,y int32
var z,A,B,C,D,E,F,G,H,I,J,aq,ar,as,at,aj int32
var au,ak,av,aw,ax,ay,az,aA,aB,V,aC,aD,aE,K,L,N int32
var O,P,Q,R,S,T,U,e,f,g,h,i,j,k,l,n int32
var o,al,am,aF,aG,aH,aI,X,aJ,aK,aL,aM,aN,Y,aO,an int32
var aP,aQ,aR,aS,Z,aT,aU,aV,aW,aX,aa,aY,aZ,a0,a1,a2 int32
var ab,a3,a4,a5,a6,a7,ac,a8,a9,ba,bb,bc,ad,bd,be,bf int32
var bg,bh,ae,bi,bj,bk,bl,bm,af,bn,ao,bo,bp,bq,br,ag int32
var bs,p int32
c=0
ap=m.G0
W=ap-16
m.G0=W
ah=1
if l0==c{p=ah
goto b
}
ai= *_i32(a,uint32(l0))
if ai==0{p=ah
goto b
}
b=l0
q=0
d=ai
r=c
s=c
t=c
u=c
v=c
w=c
x=c
y=c
z=c
A=c
B=c
C=c
D=c
E=c
F=c
G=c
H=c
I=c
J=c
o:aq=int32(*_u8(a,uint32(d)))
switch aq-97{case 0:goto p
case 1:goto q
case 2:goto r
default:K=q
L=r
N=s
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=F
k=G
l=H
n=I
o=J
case 4:goto s
case 7:goto t
case 8:goto u
case 10:goto v
case 12:goto w
case 19:goto x
}
c:al=b+20
am= *_i32(a,uint32(al))
if am!=0{b=al
q=K
d=am
r=L
s=N
t=O
u=P
v=Q
w=R
x=S
y=T
z=U
A=e
B=f
C=g
D=h
E=i
F=j
G=k
H=l
I=n
J=o
goto o
}
if n==0{goto f
}
aF=Fn18902(m,n,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto f
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9125473,50,8569557)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
X=0
Fn17930(m,57,104,X,X)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
p=X
b:m.G0=W+16
return p
d:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9110568,V,8676187)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(W))=d
Fn17930(m,57,252,9040380,W)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
p=0
goto b
y:if r==0{K=q
L=b
N=s
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=F
k=G
l=H
n=I
o=b
goto c
}
V=164
goto d
e:K=q
L=r
N=s
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=F
k=G
l=H
n=I
o=J
goto c
x:aB=Fn37990(m,8814043,d+1)
a=m.M
if aB==0{goto y
}
goto e
w:aA=Fn37990(m,8986118,d+1)
a=m.M
if aA!=0{goto e
}
if s==0{K=q
L=r
N=b
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=F
k=G
l=H
n=b
o=J
goto c
}
V=153
goto d
v:az=Fn37990(m,8762351,d+1)
a=m.M
if az!=0{goto e
}
if t==0{K=q
L=r
N=s
O=b
P=u
Q=v
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=F
k=G
l=b
n=I
o=J
goto c
}
V=142
goto d
u:ay=Fn37990(m,8762365,d+1)
a=m.M
if ay!=0{goto e
}
if u==0{K=q
L=r
N=s
O=t
P=b
Q=v
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=F
k=b
l=H
n=I
o=J
goto c
}
V=131
goto d
t:ax=Fn37990(m,8412607,d+1)
a=m.M
if ax!=0{goto e
}
if v==0{K=q
L=r
N=s
O=t
P=u
Q=b
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=b
k=G
l=H
n=I
o=J
goto c
}
V=120
goto d
s:aw=Fn37990(m,9117996,d+1)
a=m.M
if aw!=0{goto e
}
if w==0{K=q
L=r
N=s
O=t
P=u
Q=v
R=b
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=b
j=F
k=G
l=H
n=I
o=J
goto c
}
V=109
goto d
r:at=int32(*_u8(a,uint32(d)+1))
switch at-116{case 0:goto z
case 1:goto A
default:K=q
L=r
N=s
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
e=A
f=B
g=C
h=D
i=E
j=F
k=G
l=H
n=I
o=J
goto c
}
q:as=Fn37990(m,8869392,d+1)
a=m.M
if as!=0{goto e
}
if z==0{K=q
L=r
N=s
O=t
P=u
Q=v
R=w
S=x
T=y
U=b
e=A
f=b
g=C
h=D
i=E
j=F
k=G
l=H
n=I
o=J
goto c
}
V=71
goto d
p:ar=Fn37990(m,9090480,d+1)
a=m.M
if ar!=0{goto e
}
if q==0{K=b
L=r
N=s
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
e=b
f=B
g=C
h=D
i=E
j=F
k=G
l=H
n=I
o=J
goto c
}
V=60
goto d
A:av=Fn37990(m,8438274,d+2)
a=m.M
if av!=0{goto e
}
if x==0{K=q
L=r
N=s
O=t
P=u
Q=v
R=w
S=b
T=y
U=z
e=A
f=B
g=C
h=b
i=E
j=F
k=G
l=H
n=I
o=J
goto c
}
V=97
goto d
z:aj=int32(*_u8(a,uint32(d)+2))
if aj!=115{goto B
}
au=int32(*_u8(a,uint32(d)+3))
ak=au
C:if ak!=0{goto e
}
if y==0{K=q
L=r
N=s
O=t
P=u
Q=v
R=w
S=x
T=b
U=z
e=A
f=B
g=b
h=D
i=E
j=F
k=G
l=H
n=I
o=J
goto c
}
V=86
goto d
B:ak=115-aj
goto C
a:return 0
f:if e==0{goto g
}
aK=Fn18897(m,e,base.I32_wrap_i64(l2)&1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto g
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9125473,55,8569557)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y=0
Fn17930(m,57,104,Y,Y)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
p=Y
goto b
g:if h==0{goto h
}
an=1
aP=Fn18897(m,h,int32(uint32(base.I32_wrap_i64(l2))>>(uint(an)%32))&an)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto h
}
Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9125473,60,8569557)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Z=0
Fn17930(m,57,104,Z,Z)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
p=Z
goto b
h:if g==0{goto i
}
aU=Fn18897(m,g,int32(uint32(base.I32_wrap_i64(l2))>>2)&1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto i
}
Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9125473,65,8569557)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aa=0
Fn17930(m,57,104,aa,aa)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
p=aa
goto b
i:if o==0{goto j
}
aZ=Fn18897(m,o,int32(uint32(base.I32_wrap_i64(l2))>>3)&1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto j
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9125473,70,8569557)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ab=0
Fn17930(m,57,104,ab,ab)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
p=ab
goto b
j:if j==0{goto k
}
a4=Fn18897(m,j,int32(uint32(base.I32_wrap_i64(l2))>>4)&1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto k
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9125473,75,8569557)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ac=0
Fn17930(m,57,104,ac,ac)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
p=ac
goto b
k:if i==0{goto l
}
a9=Fn18897(m,i,int32(uint32(base.I32_wrap_i64(l2))>>28)&1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=0{goto l
}
Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9125473,80,8569557)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ad=0
Fn17930(m,57,104,ad,ad)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
p=ad
goto b
l:if l==0{goto m
}
be=Fn18902(m,l,int32(uint32(l3)>>3))
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto m
}
Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9125473,84,8569557)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ae=0
Fn17930(m,57,104,ae,ae)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
p=ae
goto b
m:if f==0{goto n
}
bj=Fn18902(m,f,int32(uint32(l4)>>3))
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto n
}
Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9125473,88,8569557)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
af=0
Fn17930(m,57,104,af,af)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
p=af
goto b
n:ao=1
if k==0{p=ao
goto b
}
bo=Fn18902(m,k,int32(uint32(l5)>>3))
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo!=0{p=ao
goto b
}
Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9125473,92,8569557)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ag=0
Fn17930(m,57,104,ag,ag)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
p=ag
goto b
}
func Fn21049(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var kW,b,eQ,kX,g,kY,eR,kZ,k,U,V,W,k0,eS,k1,X int32
var E,eT,eU,eV,Y,eW,eX,Z,aa,eY,eZ,ab,ac,e0,ad,ae int32
var e1,af,ag,e2,e3,e4,e5,e6,e7,e8,e9,k2,ah,fa,fb,ai int32
var fc,aj,ak,fd,al,am,fe,an,ao,ff,fg,ap,k3,i,k4,k5 int32
var k6,fh,k7,l,aq,ar,as,k8,fi,k9,at,F,fj,fk,fl,au int32
var fm,fn,av,aw,fo,fp,ax,ay,fq,az,aA,fr,aB,aC,fs,ft int32
var fu,fv,fw,fx,fy,fz,la,aD,fA,fB,aE,fC,aF,aG,fD,aH int32
var aI,fE,aJ,aK,fF,fG,aL,lb,fH,fI,lc,ld,fJ,fK,fL,le int32
var lf,lg,n,aM,aN,aO,lh,fM,li,aP,G,fN,fO,fP,aQ,fQ int32
var fR,aR,aS,fS,fT,aT,aU,fU,aV,aW,fV,aX,aY,fW,fX,fY int32
var fZ,f0,f1,f2,f3,lj,aZ,f4,f5,a0,f6,a1,a2,f7,a3,a4 int32
var f8,a5,a6,f9,ga,a7,lk,o,p,a8,a9,ba,ll,gb,lm,bb int32
var H,gc,gd,ge,bc,gf,gg,bd,be,gh,gi,bf,bg,gj,bh,bi int32
var gk,bj,bk,gl,gm,gn,gp,gq,gr,gs,gt,ln,bl,gu,gv,bm int32
var gw,bn,bo,gx,bp,bq,gy,br,bs,gz,gA,bt,lo,q,bu,bv int32
var bw,lp,gB,lq,bx,I,gC,gD,gE,by,gF,gG,bz,bA,gH,gI int32
var bB,bC,gJ,bD,bE,gK,bF,bG,gL,gM,gN,gO,gP,gQ,gR,gS int32
var lr,bH,gT,gU,bI,gV,bJ,bK,gW,bL,bM,gX,bN,bO,gY,gZ int32
var bP,ls,r,bQ,bR,bS,lt,g0,lu,bT,J,g1,g2,g3,bU,g4 int32
var g5,bV,bW,g6,g7,bX,bY,g8,bZ,b0,g9,b1,b2,ha,hb,hc int32
var hd,he,hf,hg,hh,lv,b3,hi,hj,b4,hk,b5,b6,hl,b7,b8 int32
var hm,b9,ca,hn,ho,cb,lw,s,cc,cd,ce,lx,hp,ly,cf,K int32
var hq,hr,hs,cg,ht,hu,ch,ci,hv,hw,cj,ck,hx,cl,cm,hy int32
var cn,co,hz,hA,hB,hC,hD,hE,hF,hG,lz,cp,hH,hI,cq,hJ int32
var cr,cs,hK,ct,cu,hL,cv,cw,hM,hN,cx,lA,lB,lC,hO,lD int32
var L,lE,lF,cy,lG,t,hP,hQ,lH,lI,u,cz,cA,cB,lJ,hR int32
var lK,cC,N,hS,hT,hU,cD,hV,hW,cE,cF,hX,hY,cG,cH,hZ int32
var cI,cJ,h0,cK,cL,h1,h2,h3,h4,h5,h6,h7,h8,lL,cM,h9 int32
var ia,cN,ib,cO,cP,ic,cQ,cR,id,cS,cT,ie,ig,d,v,cU int32
var cV,cW,lM,ih,lN,cX,O,ii,ij,ik,cY,il,im,cZ,c0,in int32
var io,c1,c2,ip,c3,c4,iq,c5,c6,ir,is,it,iu,iv,iw,ix int32
var iy,lO,c7,iz,iA,c8,iB,c9,da,iC,db,dc,iD,dd,de,iE int32
var iF,df,w,dg,dh,di,lP,iG,lQ,dj,P,iH,iI,iJ,dk,iK int32
var iL,dl,dm,iM,iN,dn,do,iO,dp,dq,iP,dr,ds,iQ,iR,iS int32
var iT,iU,iV,iW,iX,lR,dt,iY,iZ,du,i0,dv,dw,i1,dx,dy int32
var i2,dz,dA,i3,i4,dB,x,dC,dD,dE,lS,i5,lT,dF,Q,i6 int32
var i7,i8,dG,i9,ja,dH,dI,jb,jc,dJ,dK,jd,dL,dM,je,dN int32
var dO,jf,jg,jh,ji,jj,jk,jl,jm,lU,dP,jn,jo,dQ,jp,dR int32
var dS,jq,dT,dU,jr,dV,dW,js,jt,dX,ju,y,dY,dZ,d0,lV int32
var jv,lW,d1,R,jw,jx,jy,d2,jz,jA,d3,d4,jB,jC,d5,d6 int32
var jD,d7,d8,jE,d9,ea,jF,jG,jH,jI,jJ,jK,jL,jM,lX,eb int32
var jN,jO,ec,jP,ed,ee,jQ,ef,eg,jR,eh,ei,jS,jT,ej,lY int32
var lZ,jU,l3,jV,jW,jX,jY,jZ,ek,el,em,en,z,A,eo,ep int32
var l4,h,l5,l6,j0,eq,f,l7,l8,l9,B,ma,mb,j1,j2,j3 int32
var mc,md,me,mf,j4,mg,mh,j5,j6,mi,j7,j8,mj,mk,j9,ka int32
var ml,mm,mn,mo,kb,c,kc,mp,mq,kd,ke,mr,ms,kf,kg,mt int32
var mu,kh,ki,mv,mw,kj,kk,mx,my,kl,mz,er,mA,C,km,kn int32
var mB,mC,D,es,et,eu,mD,ko,mE,ev,S,kp,kq,kr,ew,ks int32
var kt,ex,ey,ku,kv,ez,eA,kw,eB,eC,kx,eD,eE,ky,kz,kA int32
var kB,kC,kD,kE,kF,mF,eF,kG,kH,eG,kI,eH,eI,kJ,eJ,eK int32
var kK,eL,eM,kL,kM,eN,mG,j,kN,mH,mI,kO,kP,mJ,mK,kQ int32
var kR,mL,kS,kT,mM,kU,T,kV,mN,eO,mO,e int32
var eP int64
_,_,_,_,_,_,_,_,_,_,_,_=mg,mi,mp,mr,mt,mv,mx,mz,mH,mJ,mL,mN
kW=m.G0
b=kW-32
m.G0=b
eQ=Fn18588(m,l1,9328761)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
if eQ!=0{goto v
}
L= -1
lE=Fn18588(m,l1,9328846)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
if lE==0{e=L
goto b
}
cy=Fn18581(m,l1)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
t=0
*_i32(a,uint32(b)+28)=t
*_i32(a,uint32(b)+24)=t
*_i32(a,uint32(b)+20)=t
*_i32(a,uint32(b)+16)=t
*_i32(a,uint32(b)+12)=t
Fn18670(m,cy+8,b+28,b+24,b+20)
a=m.M
hP=b+16
hQ=b+12
if hP!=0{goto w
}
x:if hQ!=0{goto y
}
z:u= *_i32(a,uint32(b)+28)
cz=0
cA= *_i32(a,uint32(u)+4)
cB=cA-1
lJ=int32(*_u8(a,uint32(u)+16))
if lJ&4!=0{goto A
}
if cA==0{goto B
}
lL= *_i32(a,uint32(u))
cM= *_i32(a,uint32(lL+cB<<2))
h9=0
ia=16
cN=int32(uint32(cM)>>(uint(ia)%32))
if cN!=0{goto C
}
ib=h9
D:if cN!=0{goto E
}
cO=cM
F:cP=int32(uint32(cO)>>8)
if cP!=0{goto G
}
ic=0
H:if cP!=0{goto I
}
cQ=cO
J:cR=int32(uint32(cQ)>>4)
if cR!=0{goto K
}
id=0
L:if cR!=0{goto M
}
cS=cQ
N:cT=int32(uint32(cS)>>2)
if cT!=0{goto O
}
ie=0
P:if cT!=0{goto Q
}
ig=cS
R:d=cB<<5|base.B2i32(cM!=h9)|ib|ic|id|ie+base.B2i32(1<uint32(ig))
f:if d&7!=0{goto d
}
v= *_i32(a,uint32(b)+24)
cU=0
cV= *_i32(a,uint32(v)+4)
cW=cV-1
lM=int32(*_u8(a,uint32(v)+16))
if lM&4!=0{goto S
}
if cV==0{goto T
}
lO= *_i32(a,uint32(v))
c7= *_i32(a,uint32(lO+cW<<2))
iz=0
iA=16
c8=int32(uint32(c7)>>(uint(iA)%32))
if c8!=0{goto U
}
iB=iz
V:if c8!=0{goto W
}
c9=c7
X:da=int32(uint32(c9)>>8)
if da!=0{goto Y
}
iC=0
Z:if da!=0{goto aa
}
db=c9
ab:dc=int32(uint32(db)>>4)
if dc!=0{goto ac
}
iD=0
ad:if dc!=0{goto ae
}
dd=db
af:de=int32(uint32(dd)>>2)
if de!=0{goto ag
}
iE=0
ah:if de!=0{goto ai
}
iF=dd
aj:df=cW<<5|base.B2i32(c7!=iz)|iB|iC|iD|iE+base.B2i32(1<uint32(iF))
g:if df!=160{goto d
}
w= *_i32(a,uint32(b)+20)
dg=0
dh= *_i32(a,uint32(w)+4)
di=dh-1
lP=int32(*_u8(a,uint32(w)+16))
if lP&4!=0{goto ak
}
if dh==0{goto al
}
lR= *_i32(a,uint32(w))
dt= *_i32(a,uint32(lR+di<<2))
iY=0
iZ=16
du=int32(uint32(dt)>>(uint(iZ)%32))
if du!=0{goto am
}
i0=iY
an:if du!=0{goto ao
}
dv=dt
ap:dw=int32(uint32(dv)>>8)
if dw!=0{goto aq
}
i1=0
ar:if dw!=0{goto as
}
dx=dv
at:dy=int32(uint32(dx)>>4)
if dy!=0{goto au
}
i2=0
av:if dy!=0{goto aw
}
dz=dx
ax:dA=int32(uint32(dz)>>2)
if dA!=0{goto ay
}
i3=0
az:if dA!=0{goto aA
}
i4=dz
aB:dB=di<<5|base.B2i32(dt!=iY)|i0|i1|i2|i3+base.B2i32(1<uint32(i4))
h:if d<dB{goto d
}
if l2!=0{goto aC
}
y= *_i32(a,uint32(b)+12)
dY=0
dZ= *_i32(a,uint32(y)+4)
d0=dZ-1
lV=int32(*_u8(a,uint32(y)+16))
if lV&4!=0{goto aD
}
if dZ==0{goto aE
}
lX= *_i32(a,uint32(y))
eb= *_i32(a,uint32(lX+d0<<2))
jN=0
jO=16
ec=int32(uint32(eb)>>(uint(jO)%32))
if ec!=0{goto aF
}
jP=jN
aG:if ec!=0{goto aH
}
ed=eb
aI:ee=int32(uint32(ed)>>8)
if ee!=0{goto aJ
}
jQ=0
aK:if ee!=0{goto aL
}
ef=ed
aM:eg=int32(uint32(ef)>>4)
if eg!=0{goto aN
}
jR=0
aO:if eg!=0{goto aP
}
eh=ef
aQ:ei=int32(uint32(eh)>>2)
if ei!=0{goto aR
}
jS=0
aS:if ei!=0{goto aT
}
jT=eh
aU:ej=d0<<5|base.B2i32(eb!=jN)|jP|jQ|jR|jS+base.B2i32(1<uint32(jT))
i:if ej<161{goto aV
}
d:Fn17928(m)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
Fn17929(m,9122138,723,9149798)
a=m.M
lZ=m.ExcPending
if lZ!=0{goto a
}
jU=0
Fn17930(m,9,126,jU,jU)
a=m.M
l3=m.ExcPending
if l3!=0{goto a
}
e=L
b:m.G0=b+32
return e
e:A=ek+16
if l0==0{e=A
goto b
}
eo= *_i32(a,uint32(l0))
if eo==0{goto aW
}
h=eo
aX: *_i32(a,uint32(h)+12)=el
*_i32(a,uint32(h)+8)=en
*_i32(a,uint32(h)+4)=em
l5=0
*_u8(a,uint32(h)+3)=uint8(l5)
l6=2
*_u16(a,uint32(h)+1)=uint16(l6)
if z!=0{goto aY
}
j0=6
aZ: *_u8(a,uint32(h))=uint8(j0)
eq=h+16
if eQ!=0{goto a0
}
er=Fn18581(m,l1)
a=m.M
mA=m.ExcPending
if mA!=0{goto a
}
C=0
*_i32(a,uint32(b)+28)=C
*_i32(a,uint32(b)+24)=C
*_i32(a,uint32(b)+20)=C
*_i32(a,uint32(b)+16)=C
*_i32(a,uint32(b)+12)=C
Fn18670(m,er+8,b+28,b+24,b+20)
a=m.M
km=b+16
kn=b+12
if km!=0{goto a1
}
a2:if kn!=0{goto a3
}
a4:D= *_i32(a,uint32(b)+28)
es=0
et= *_i32(a,uint32(D)+4)
eu=et-1
mD=int32(*_u8(a,uint32(D)+16))
if mD&4!=0{goto a5
}
if et==0{goto a6
}
mF= *_i32(a,uint32(D))
eF= *_i32(a,uint32(mF+eu<<2))
kG=0
kH=16
eG=int32(uint32(eF)>>(uint(kH)%32))
if eG!=0{goto a7
}
kI=kG
a8:if eG!=0{goto a9
}
eH=eF
ba:eI=int32(uint32(eH)>>8)
if eI!=0{goto bb
}
kJ=0
bc:if eI!=0{goto bd
}
eJ=eH
be:eK=int32(uint32(eJ)>>4)
if eK!=0{goto bf
}
kK=0
bg:if eK!=0{goto bh
}
eL=eJ
bi:eM=int32(uint32(eL)>>2)
if eM!=0{goto bj
}
kL=0
bk:if eM!=0{goto bl
}
kM=eL
bm:eN=eu<<5|base.B2i32(eF!=kG)|kI|kJ|kK|kL+base.B2i32(1<uint32(kM))
j:mG= *_i32(a,uint32(b)+28)
j=base.I32_div_s(eN+7,int32(8))
if j<0{goto bn
}
kN=1
mH=Fn17320(m,mG,eq,j,kN,kN)
a=m.M
bn:mI= *_i32(a,uint32(b)+24)
kO=j+eq
kP=1
mJ=Fn17320(m,mI,kO,20,kP,kP)
a=m.M
mK= *_i32(a,uint32(b)+20)
kQ=kO+20
if j<0{goto bo
}
kR=1
mL=Fn17320(m,mK,kQ,j,kR,kR)
a=m.M
bo:kS=z&1
if kS!=0{goto bp
}
kT=b+16
bq:mM= *_i32(a,uint32(kT))
kU=j+kQ
if kS!=0{goto br
}
T=j
bs:if T<0{goto k
}
kV=1
mN=Fn17320(m,mM,kU,T,kV,kV)
a=m.M
k:eO=T+kU
eP= -1
*_i64(a,uint32(eO)+16)=eP
*_i64(a,uint32(eO)+8)=eP
*_i64(a,uint32(eO))=eP
l:if eo==0{e=A
goto b
}
mO= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=mO+A
e=A
goto b
m:ek=jZ
el=jW
em=jX
en=jY
z=1
goto e
bt:jV=4
jW=i
jX=41984
jY=843141970
jZ=int32(uint32(i+15)>>(uint(jV)%32))*5+int32(uint32(i+7)>>2)&1073741822+jV
goto m
bu:ek=int32(uint32(i+7)>>3)+4
el=i
em=41984
en=826364754
z=0
goto e
aV:if d==0{e=L
goto b
}
jW=d
jX=8704
jY=844321604
jZ=int32(uint32(d)>>2)- -64
goto m
bv:if i!=0{goto bu
}
e= -1
goto b
bw:if i!=0{goto bt
}
e= -1
goto b
a:return 0
v:g=Fn18491(m,l1)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
eR=b+28
if eR!=0{goto bx
}
by:k= *_i32(a,uint32(b)+28)
U=0
V= *_i32(a,uint32(k)+4)
W=V-1
k0=int32(*_u8(a,uint32(k)+16))
if k0&4!=0{goto bz
}
if V==0{goto bA
}
k2= *_i32(a,uint32(k))
ah= *_i32(a,uint32(k2+W<<2))
fa=0
fb=16
ai=int32(uint32(ah)>>(uint(fb)%32))
if ai!=0{goto bB
}
fc=fa
bC:if ai!=0{goto bD
}
aj=ah
bE:ak=int32(uint32(aj)>>8)
if ak!=0{goto bF
}
fd=0
bG:if ak!=0{goto bH
}
al=aj
bI:am=int32(uint32(al)>>4)
if am!=0{goto bJ
}
fe=0
bK:if am!=0{goto bL
}
an=al
bM:ao=int32(uint32(an)>>2)
if ao!=0{goto bN
}
ff=0
bO:if ao!=0{goto bP
}
fg=an
bQ:ap=W<<5|base.B2i32(ah!=fa)|fc|fd|fe|ff+base.B2i32(1<uint32(fg))
n:if 32<ap{goto c
}
k3= *_i32(a,uint32(g)+16)
i=Fn17304(m,k3)
a=m.M
k4= *_i32(a,uint32(g)+16)
k5=Fn17304(m,k4)
a=m.M
k6=base.I32_div_s(k5+7,int32(8))
if l2!=0{goto bv
}
fh=b+24
if fh!=0{goto bR
}
bS:l= *_i32(a,uint32(b)+24)
aq=0
ar= *_i32(a,uint32(l)+4)
as=ar-1
k8=int32(*_u8(a,uint32(l)+16))
if k8&4!=0{goto bT
}
if ar==0{goto bU
}
la= *_i32(a,uint32(l))
aD= *_i32(a,uint32(la+as<<2))
fA=0
fB=16
aE=int32(uint32(aD)>>(uint(fB)%32))
if aE!=0{goto bV
}
fC=fA
bW:if aE!=0{goto bX
}
aF=aD
bY:aG=int32(uint32(aF)>>8)
if aG!=0{goto bZ
}
fD=0
b0:if aG!=0{goto b1
}
aH=aF
b2:aI=int32(uint32(aH)>>4)
if aI!=0{goto b3
}
fE=0
b4:if aI!=0{goto b5
}
aJ=aH
b6:aK=int32(uint32(aJ)>>2)
if aK!=0{goto b7
}
fF=0
b8:if aK!=0{goto b9
}
fG=aJ
ca:aL=as<<5|base.B2i32(aD!=fA)|fC|fD|fE|fF+base.B2i32(1<uint32(fG))
o:lb=base.I32_div_s(aL+7,int32(8))
if k6<lb{goto c
}
fH=b+20
fI=b+16
if fH!=0{goto cb
}
cc:if fI!=0{goto cd
}
ce:fJ=b+8
fK=b+4
fL=b+12
if fJ!=0{goto cf
}
cg:if fK!=0{goto ch
}
ci:if fL!=0{goto cj
}
ck:n= *_i32(a,uint32(b)+12)
aM=0
aN= *_i32(a,uint32(n)+4)
aO=aN-1
lh=int32(*_u8(a,uint32(n)+16))
if lh&4!=0{goto cl
}
if aN==0{goto cm
}
lj= *_i32(a,uint32(n))
aZ= *_i32(a,uint32(lj+aO<<2))
f4=0
f5=16
a0=int32(uint32(aZ)>>(uint(f5)%32))
if a0!=0{goto cn
}
f6=f4
co:if a0!=0{goto cp
}
a1=aZ
cq:a2=int32(uint32(a1)>>8)
if a2!=0{goto cr
}
f7=0
cs:if a2!=0{goto ct
}
a3=a1
cu:a4=int32(uint32(a3)>>4)
if a4!=0{goto cv
}
f8=0
cw:if a4!=0{goto cx
}
a5=a3
cy:a6=int32(uint32(a5)>>2)
if a6!=0{goto cz
}
f9=0
cA:if a6!=0{goto cB
}
ga=a5
cC:a7=aO<<5|base.B2i32(aZ!=f4)|f6|f7|f8|f9+base.B2i32(1<uint32(ga))
p:lk=base.I32_div_s(a7+7,int32(8))
o=(i+15)>>4
if o<lk{goto c
}
p= *_i32(a,uint32(b)+20)
a8=0
a9= *_i32(a,uint32(p)+4)
ba=a9-1
ll=int32(*_u8(a,uint32(p)+16))
if ll&4!=0{goto cD
}
if a9==0{goto cE
}
ln= *_i32(a,uint32(p))
bl= *_i32(a,uint32(ln+ba<<2))
gu=0
gv=16
bm=int32(uint32(bl)>>(uint(gv)%32))
if bm!=0{goto cF
}
gw=gu
cG:if bm!=0{goto cH
}
bn=bl
cI:bo=int32(uint32(bn)>>8)
if bo!=0{goto cJ
}
gx=0
cK:if bo!=0{goto cL
}
bp=bn
cM:bq=int32(uint32(bp)>>4)
if bq!=0{goto cN
}
gy=0
cO:if bq!=0{goto cP
}
br=bp
cQ:bs=int32(uint32(br)>>2)
if bs!=0{goto cR
}
gz=0
cS:if bs!=0{goto cT
}
gA=br
cU:bt=ba<<5|base.B2i32(bl!=gu)|gw|gx|gy|gz+base.B2i32(1<uint32(gA))
q:lo=base.I32_div_s(bt+7,int32(8))
if o<lo{goto c
}
q= *_i32(a,uint32(b)+16)
bu=0
bv= *_i32(a,uint32(q)+4)
bw=bv-1
lp=int32(*_u8(a,uint32(q)+16))
if lp&4!=0{goto cV
}
if bv==0{goto cW
}
lr= *_i32(a,uint32(q))
bH= *_i32(a,uint32(lr+bw<<2))
gT=0
gU=16
bI=int32(uint32(bH)>>(uint(gU)%32))
if bI!=0{goto cX
}
gV=gT
cY:if bI!=0{goto cZ
}
bJ=bH
c0:bK=int32(uint32(bJ)>>8)
if bK!=0{goto c1
}
gW=0
c2:if bK!=0{goto c3
}
bL=bJ
c4:bM=int32(uint32(bL)>>4)
if bM!=0{goto c5
}
gX=0
c6:if bM!=0{goto c7
}
bN=bL
c8:bO=int32(uint32(bN)>>2)
if bO!=0{goto c9
}
gY=0
da:if bO!=0{goto db
}
gZ=bN
dc:bP=bw<<5|base.B2i32(bH!=gT)|gV|gW|gX|gY+base.B2i32(1<uint32(gZ))
r:ls=base.I32_div_s(bP+7,int32(8))
if o<ls{goto c
}
r= *_i32(a,uint32(b)+8)
bQ=0
bR= *_i32(a,uint32(r)+4)
bS=bR-1
lt=int32(*_u8(a,uint32(r)+16))
if lt&4!=0{goto dd
}
if bR==0{goto de
}
lv= *_i32(a,uint32(r))
b3= *_i32(a,uint32(lv+bS<<2))
hi=0
hj=16
b4=int32(uint32(b3)>>(uint(hj)%32))
if b4!=0{goto df
}
hk=hi
dg:if b4!=0{goto dh
}
b5=b3
di:b6=int32(uint32(b5)>>8)
if b6!=0{goto dj
}
hl=0
dk:if b6!=0{goto dl
}
b7=b5
dm:b8=int32(uint32(b7)>>4)
if b8!=0{goto dn
}
hm=0
do:if b8!=0{goto dp
}
b9=b7
dq:ca=int32(uint32(b9)>>2)
if ca!=0{goto dr
}
hn=0
ds:if ca!=0{goto dt
}
ho=b9
du:cb=bS<<5|base.B2i32(b3!=hi)|hk|hl|hm|hn+base.B2i32(1<uint32(ho))
s:lw=base.I32_div_s(cb+7,int32(8))
if o<lw{goto c
}
s= *_i32(a,uint32(b)+4)
cc=0
cd= *_i32(a,uint32(s)+4)
ce=cd-1
lx=int32(*_u8(a,uint32(s)+16))
if lx&4!=0{goto dv
}
if cd==0{goto dw
}
lz= *_i32(a,uint32(s))
cp= *_i32(a,uint32(lz+ce<<2))
hH=0
hI=16
cq=int32(uint32(cp)>>(uint(hI)%32))
if cq!=0{goto dx
}
hJ=hH
dy:if cq!=0{goto dz
}
cr=cp
dA:cs=int32(uint32(cr)>>8)
if cs!=0{goto dB
}
hK=0
dC:if cs!=0{goto dD
}
ct=cr
dE:cu=int32(uint32(ct)>>4)
if cu!=0{goto dF
}
hL=0
dG:if cu!=0{goto dH
}
cv=ct
dI:cw=int32(uint32(cv)>>2)
if cw!=0{goto dJ
}
hM=0
dK:if cw!=0{goto dL
}
hN=cv
dM:cx=ce<<5|base.B2i32(cp!=hH)|hJ|hK|hL|hM+base.B2i32(1<uint32(hN))
t:lA=base.I32_div_s(cx+7,int32(8))
if lA<=o{goto bw
}
c:Fn17928(m)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
Fn17929(m,9122138,672,9149119)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
hO=0
Fn17930(m,9,126,hO,hO)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
e= -1
goto b
bx:kZ= *_i32(a,uint32(g)+20)
*_i32(a,uint32(eR))=kZ
goto by
bz:eS= *_i32(a,uint32(k)+8)
if 0<eS{goto dN
}
e8=U
dO:if V!=0{goto dP
}
e9=0
dQ:ap=e9
goto n
dN:k1= *_i32(a,uint32(k))
X=k1
E=W
eT=U
eU=eS
eV=U
dR:if E!=0{goto dS
}
Y= -1
dT:eW=0
eX=16
Z= *_i32(a,uint32(X))
aa=int32(uint32(Z)>>(uint(eX)%32))
if aa!=0{goto dU
}
eY=eW
dV:eZ=0
if aa!=0{goto dW
}
ab=Z
dX:ac=int32(uint32(ab)>>8)
if ac!=0{goto dY
}
e0=eZ
dZ:if ac!=0{goto d0
}
ad=ab
d1:ae=int32(uint32(ad)>>4)
if ae!=0{goto d2
}
e1=0
d3:if ae!=0{goto d4
}
af=ad
d5:ag=int32(uint32(af)>>2)
if ag!=0{goto d6
}
e2=0
d7:if ag!=0{goto d8
}
e3=af
d9:if E!=0{goto ea
}
e4=eY|base.B2i32(Z!=eZ)|e0|e1|e2+base.B2i32(1<uint32(e3))
eb:e5=(Y^-1)&32+eT+e4
e6=1
e7=eU-e6
if e7!=0{X=X+4
E=E-e6
eT=e5
eU=e7
eV=Y
goto dR
}
e8=e5
goto dO
dS:Y=eV
goto dT
dU:eY=eX
goto dV
dW:ab=aa
goto dX
dY:e0=8
goto dZ
d0:ad=ac
goto d1
d2:e1=4
goto d3
d4:af=ae
goto d5
d6:e2=2
goto d7
d8:e3=ag
goto d9
ea:e4=eW
goto eb
dP:e9=e8
goto dQ
bA:ap=0
goto n
bB:fc=fb
goto bC
bD:aj=ai
goto bE
bF:fd=8
goto bG
bH:al=ak
goto bI
bJ:fe=4
goto bK
bL:an=am
goto bM
bN:ff=2
goto bO
bP:fg=ao
goto bQ
bR:k7= *_i32(a,uint32(g)+24)
*_i32(a,uint32(fh))=k7
goto bS
bT:fi= *_i32(a,uint32(l)+8)
if 0<fi{goto ec
}
fy=aq
ed:if ar!=0{goto ee
}
fz=0
ef:aL=fz
goto o
ec:k9= *_i32(a,uint32(l))
at=k9
F=as
fj=aq
fk=fi
fl=aq
eg:if F!=0{goto eh
}
au= -1
ei:fm=0
fn=16
av= *_i32(a,uint32(at))
aw=int32(uint32(av)>>(uint(fn)%32))
if aw!=0{goto ej
}
fo=fm
ek:fp=0
if aw!=0{goto el
}
ax=av
em:ay=int32(uint32(ax)>>8)
if ay!=0{goto en
}
fq=fp
eo:if ay!=0{goto ep
}
az=ax
eq:aA=int32(uint32(az)>>4)
if aA!=0{goto er
}
fr=0
es:if aA!=0{goto et
}
aB=az
eu:aC=int32(uint32(aB)>>2)
if aC!=0{goto ev
}
fs=0
ew:if aC!=0{goto ex
}
ft=aB
ey:if F!=0{goto ez
}
fu=fo|base.B2i32(av!=fp)|fq|fr|fs+base.B2i32(1<uint32(ft))
eA:fv=(au^-1)&32+fj+fu
fw=1
fx=fk-fw
if fx!=0{at=at+4
F=F-fw
fj=fv
fk=fx
fl=au
goto eg
}
fy=fv
goto ed
eh:au=fl
goto ei
ej:fo=fn
goto ek
el:ax=aw
goto em
en:fq=8
goto eo
ep:az=ay
goto eq
er:fr=4
goto es
et:aB=aA
goto eu
ev:fs=2
goto ew
ex:ft=aC
goto ey
ez:fu=fm
goto eA
ee:fz=fy
goto ef
bU:aL=0
goto o
bV:fC=fB
goto bW
bX:aF=aE
goto bY
bZ:fD=8
goto b0
b1:aH=aG
goto b2
b3:fE=4
goto b4
b5:aJ=aI
goto b6
b7:fF=2
goto b8
b9:fG=aK
goto ca
cb:lc= *_i32(a,uint32(g)+28)
*_i32(a,uint32(fH))=lc
goto cc
cd:ld= *_i32(a,uint32(g)+32)
*_i32(a,uint32(fI))=ld
goto ce
cf:le= *_i32(a,uint32(g)+36)
*_i32(a,uint32(fJ))=le
goto cg
ch:lf= *_i32(a,uint32(g)+40)
*_i32(a,uint32(fK))=lf
goto ci
cj:lg= *_i32(a,uint32(g)+44)
*_i32(a,uint32(fL))=lg
goto ck
cl:fM= *_i32(a,uint32(n)+8)
if 0<fM{goto eB
}
f2=aM
eC:if aN!=0{goto eD
}
f3=0
eE:a7=f3
goto p
eB:li= *_i32(a,uint32(n))
aP=li
G=aO
fN=aM
fO=fM
fP=aM
eF:if G!=0{goto eG
}
aQ= -1
eH:fQ=0
fR=16
aR= *_i32(a,uint32(aP))
aS=int32(uint32(aR)>>(uint(fR)%32))
if aS!=0{goto eI
}
fS=fQ
eJ:fT=0
if aS!=0{goto eK
}
aT=aR
eL:aU=int32(uint32(aT)>>8)
if aU!=0{goto eM
}
fU=fT
eN:if aU!=0{goto eO
}
aV=aT
eP:aW=int32(uint32(aV)>>4)
if aW!=0{goto eQ
}
fV=0
eR:if aW!=0{goto eS
}
aX=aV
eT:aY=int32(uint32(aX)>>2)
if aY!=0{goto eU
}
fW=0
eV:if aY!=0{goto eW
}
fX=aX
eX:if G!=0{goto eY
}
fY=fS|base.B2i32(aR!=fT)|fU|fV|fW+base.B2i32(1<uint32(fX))
eZ:fZ=(aQ^-1)&32+fN+fY
f0=1
f1=fO-f0
if f1!=0{aP=aP+4
G=G-f0
fN=fZ
fO=f1
fP=aQ
goto eF
}
f2=fZ
goto eC
eG:aQ=fP
goto eH
eI:fS=fR
goto eJ
eK:aT=aS
goto eL
eM:fU=8
goto eN
eO:aV=aU
goto eP
eQ:fV=4
goto eR
eS:aX=aW
goto eT
eU:fW=2
goto eV
eW:fX=aY
goto eX
eY:fY=fQ
goto eZ
eD:f3=f2
goto eE
cm:a7=0
goto p
cn:f6=f5
goto co
cp:a1=a0
goto cq
cr:f7=8
goto cs
ct:a3=a2
goto cu
cv:f8=4
goto cw
cx:a5=a4
goto cy
cz:f9=2
goto cA
cB:ga=a6
goto cC
cD:gb= *_i32(a,uint32(p)+8)
if 0<gb{goto e0
}
gs=a8
e1:if a9!=0{goto e2
}
gt=0
e3:bt=gt
goto q
e0:lm= *_i32(a,uint32(p))
bb=lm
H=ba
gc=a8
gd=gb
ge=a8
e4:if H!=0{goto e5
}
bc= -1
e6:gf=0
gg=16
bd= *_i32(a,uint32(bb))
be=int32(uint32(bd)>>(uint(gg)%32))
if be!=0{goto e7
}
gh=gf
e8:gi=0
if be!=0{goto e9
}
bf=bd
fa:bg=int32(uint32(bf)>>8)
if bg!=0{goto fb
}
gj=gi
fc:if bg!=0{goto fd
}
bh=bf
fe:bi=int32(uint32(bh)>>4)
if bi!=0{goto ff
}
gk=0
fg:if bi!=0{goto fh
}
bj=bh
fi:bk=int32(uint32(bj)>>2)
if bk!=0{goto fj
}
gl=0
fk:if bk!=0{goto fl
}
gm=bj
fm:if H!=0{goto fn
}
gn=gh|base.B2i32(bd!=gi)|gj|gk|gl+base.B2i32(1<uint32(gm))
fo:gp=(bc^-1)&32+gc+gn
gq=1
gr=gd-gq
if gr!=0{bb=bb+4
H=H-gq
gc=gp
gd=gr
ge=bc
goto e4
}
gs=gp
goto e1
e5:bc=ge
goto e6
e7:gh=gg
goto e8
e9:bf=be
goto fa
fb:gj=8
goto fc
fd:bh=bg
goto fe
ff:gk=4
goto fg
fh:bj=bi
goto fi
fj:gl=2
goto fk
fl:gm=bk
goto fm
fn:gn=gf
goto fo
e2:gt=gs
goto e3
cE:bt=0
goto q
cF:gw=gv
goto cG
cH:bn=bm
goto cI
cJ:gx=8
goto cK
cL:bp=bo
goto cM
cN:gy=4
goto cO
cP:br=bq
goto cQ
cR:gz=2
goto cS
cT:gA=bs
goto cU
cV:gB= *_i32(a,uint32(q)+8)
if 0<gB{goto fp
}
gR=bu
fq:if bv!=0{goto fr
}
gS=0
fs:bP=gS
goto r
fp:lq= *_i32(a,uint32(q))
bx=lq
I=bw
gC=bu
gD=gB
gE=bu
ft:if I!=0{goto fu
}
by= -1
fv:gF=0
gG=16
bz= *_i32(a,uint32(bx))
bA=int32(uint32(bz)>>(uint(gG)%32))
if bA!=0{goto fw
}
gH=gF
fx:gI=0
if bA!=0{goto fy
}
bB=bz
fz:bC=int32(uint32(bB)>>8)
if bC!=0{goto fA
}
gJ=gI
fB:if bC!=0{goto fC
}
bD=bB
fD:bE=int32(uint32(bD)>>4)
if bE!=0{goto fE
}
gK=0
fF:if bE!=0{goto fG
}
bF=bD
fH:bG=int32(uint32(bF)>>2)
if bG!=0{goto fI
}
gL=0
fJ:if bG!=0{goto fK
}
gM=bF
fL:if I!=0{goto fM
}
gN=gH|base.B2i32(bz!=gI)|gJ|gK|gL+base.B2i32(1<uint32(gM))
fN:gO=(by^-1)&32+gC+gN
gP=1
gQ=gD-gP
if gQ!=0{bx=bx+4
I=I-gP
gC=gO
gD=gQ
gE=by
goto ft
}
gR=gO
goto fq
fu:by=gE
goto fv
fw:gH=gG
goto fx
fy:bB=bA
goto fz
fA:gJ=8
goto fB
fC:bD=bC
goto fD
fE:gK=4
goto fF
fG:bF=bE
goto fH
fI:gL=2
goto fJ
fK:gM=bG
goto fL
fM:gN=gF
goto fN
fr:gS=gR
goto fs
cW:bP=0
goto r
cX:gV=gU
goto cY
cZ:bJ=bI
goto c0
c1:gW=8
goto c2
c3:bL=bK
goto c4
c5:gX=4
goto c6
c7:bN=bM
goto c8
c9:gY=2
goto da
db:gZ=bO
goto dc
dd:g0= *_i32(a,uint32(r)+8)
if 0<g0{goto fO
}
hg=bQ
fP:if bR!=0{goto fQ
}
hh=0
fR:cb=hh
goto s
fO:lu= *_i32(a,uint32(r))
bT=lu
J=bS
g1=bQ
g2=g0
g3=bQ
fS:if J!=0{goto fT
}
bU= -1
fU:g4=0
g5=16
bV= *_i32(a,uint32(bT))
bW=int32(uint32(bV)>>(uint(g5)%32))
if bW!=0{goto fV
}
g6=g4
fW:g7=0
if bW!=0{goto fX
}
bX=bV
fY:bY=int32(uint32(bX)>>8)
if bY!=0{goto fZ
}
g8=g7
f0:if bY!=0{goto f1
}
bZ=bX
f2:b0=int32(uint32(bZ)>>4)
if b0!=0{goto f3
}
g9=0
f4:if b0!=0{goto f5
}
b1=bZ
f6:b2=int32(uint32(b1)>>2)
if b2!=0{goto f7
}
ha=0
f8:if b2!=0{goto f9
}
hb=b1
ga:if J!=0{goto gb
}
hc=g6|base.B2i32(bV!=g7)|g8|g9|ha+base.B2i32(1<uint32(hb))
gc:hd=(bU^-1)&32+g1+hc
he=1
hf=g2-he
if hf!=0{bT=bT+4
J=J-he
g1=hd
g2=hf
g3=bU
goto fS
}
hg=hd
goto fP
fT:bU=g3
goto fU
fV:g6=g5
goto fW
fX:bX=bW
goto fY
fZ:g8=8
goto f0
f1:bZ=bY
goto f2
f3:g9=4
goto f4
f5:b1=b0
goto f6
f7:ha=2
goto f8
f9:hb=b2
goto ga
gb:hc=g4
goto gc
fQ:hh=hg
goto fR
de:cb=0
goto s
df:hk=hj
goto dg
dh:b5=b4
goto di
dj:hl=8
goto dk
dl:b7=b6
goto dm
dn:hm=4
goto do
dp:b9=b8
goto dq
dr:hn=2
goto ds
dt:ho=ca
goto du
dv:hp= *_i32(a,uint32(s)+8)
if 0<hp{goto gd
}
hF=cc
ge:if cd!=0{goto gf
}
hG=0
gg:cx=hG
goto t
gd:ly= *_i32(a,uint32(s))
cf=ly
K=ce
hq=cc
hr=hp
hs=cc
gh:if K!=0{goto gi
}
cg= -1
gj:ht=0
hu=16
ch= *_i32(a,uint32(cf))
ci=int32(uint32(ch)>>(uint(hu)%32))
if ci!=0{goto gk
}
hv=ht
gl:hw=0
if ci!=0{goto gm
}
cj=ch
gn:ck=int32(uint32(cj)>>8)
if ck!=0{goto gp
}
hx=hw
gq:if ck!=0{goto gr
}
cl=cj
gs:cm=int32(uint32(cl)>>4)
if cm!=0{goto gt
}
hy=0
gu:if cm!=0{goto gv
}
cn=cl
gw:co=int32(uint32(cn)>>2)
if co!=0{goto gx
}
hz=0
gy:if co!=0{goto gz
}
hA=cn
gA:if K!=0{goto gB
}
hB=hv|base.B2i32(ch!=hw)|hx|hy|hz+base.B2i32(1<uint32(hA))
gC:hC=(cg^-1)&32+hq+hB
hD=1
hE=hr-hD
if hE!=0{cf=cf+4
K=K-hD
hq=hC
hr=hE
hs=cg
goto gh
}
hF=hC
goto ge
gi:cg=hs
goto gj
gk:hv=hu
goto gl
gm:cj=ci
goto gn
gp:hx=8
goto gq
gr:cl=ck
goto gs
gt:hy=4
goto gu
gv:cn=cm
goto gw
gx:hz=2
goto gy
gz:hA=co
goto gA
gB:hB=ht
goto gC
gf:hG=hF
goto gg
dw:cx=0
goto t
dx:hJ=hI
goto dy
dz:cr=cq
goto dA
dB:hK=8
goto dC
dD:ct=cs
goto dE
dF:hL=4
goto dG
dH:cv=cu
goto dI
dJ:hM=2
goto dK
dL:hN=cw
goto dM
w:lH= *_i32(a,uint32(cy)+64)
*_i32(a,uint32(hP))=lH
goto x
y:lI= *_i32(a,uint32(cy)+68)
*_i32(a,uint32(hQ))=lI
goto z
A:hR= *_i32(a,uint32(u)+8)
if 0<hR{goto gD
}
h7=cz
gE:if cA!=0{goto gF
}
h8=0
gG:d=h8
goto f
gD:lK= *_i32(a,uint32(u))
cC=lK
N=cB
hS=cz
hT=hR
hU=cz
gH:if N!=0{goto gI
}
cD= -1
gJ:hV=0
hW=16
cE= *_i32(a,uint32(cC))
cF=int32(uint32(cE)>>(uint(hW)%32))
if cF!=0{goto gK
}
hX=hV
gL:hY=0
if cF!=0{goto gM
}
cG=cE
gN:cH=int32(uint32(cG)>>8)
if cH!=0{goto gO
}
hZ=hY
gP:if cH!=0{goto gQ
}
cI=cG
gR:cJ=int32(uint32(cI)>>4)
if cJ!=0{goto gS
}
h0=0
gT:if cJ!=0{goto gU
}
cK=cI
gV:cL=int32(uint32(cK)>>2)
if cL!=0{goto gW
}
h1=0
gX:if cL!=0{goto gY
}
h2=cK
gZ:if N!=0{goto g0
}
h3=hX|base.B2i32(cE!=hY)|hZ|h0|h1+base.B2i32(1<uint32(h2))
g1:h4=(cD^-1)&32+hS+h3
h5=1
h6=hT-h5
if h6!=0{cC=cC+4
N=N-h5
hS=h4
hT=h6
hU=cD
goto gH
}
h7=h4
goto gE
gI:cD=hU
goto gJ
gK:hX=hW
goto gL
gM:cG=cF
goto gN
gO:hZ=8
goto gP
gQ:cI=cH
goto gR
gS:h0=4
goto gT
gU:cK=cJ
goto gV
gW:h1=2
goto gX
gY:h2=cL
goto gZ
g0:h3=hV
goto g1
gF:h8=h7
goto gG
B:d=0
goto f
C:ib=ia
goto D
E:cO=cN
goto F
G:ic=8
goto H
I:cQ=cP
goto J
K:id=4
goto L
M:cS=cR
goto N
O:ie=2
goto P
Q:ig=cT
goto R
S:ih= *_i32(a,uint32(v)+8)
if 0<ih{goto g2
}
ix=cU
g3:if cV!=0{goto g4
}
iy=0
g5:df=iy
goto g
g2:lN= *_i32(a,uint32(v))
cX=lN
O=cW
ii=cU
ij=ih
ik=cU
g6:if O!=0{goto g7
}
cY= -1
g8:il=0
im=16
cZ= *_i32(a,uint32(cX))
c0=int32(uint32(cZ)>>(uint(im)%32))
if c0!=0{goto g9
}
in=il
ha:io=0
if c0!=0{goto hb
}
c1=cZ
hc:c2=int32(uint32(c1)>>8)
if c2!=0{goto hd
}
ip=io
he:if c2!=0{goto hf
}
c3=c1
hg:c4=int32(uint32(c3)>>4)
if c4!=0{goto hh
}
iq=0
hi:if c4!=0{goto hj
}
c5=c3
hk:c6=int32(uint32(c5)>>2)
if c6!=0{goto hl
}
ir=0
hm:if c6!=0{goto hn
}
is=c5
ho:if O!=0{goto hp
}
it=in|base.B2i32(cZ!=io)|ip|iq|ir+base.B2i32(1<uint32(is))
hq:iu=(cY^-1)&32+ii+it
iv=1
iw=ij-iv
if iw!=0{cX=cX+4
O=O-iv
ii=iu
ij=iw
ik=cY
goto g6
}
ix=iu
goto g3
g7:cY=ik
goto g8
g9:in=im
goto ha
hb:c1=c0
goto hc
hd:ip=8
goto he
hf:c3=c2
goto hg
hh:iq=4
goto hi
hj:c5=c4
goto hk
hl:ir=2
goto hm
hn:is=c6
goto ho
hp:it=il
goto hq
g4:iy=ix
goto g5
T:df=0
goto g
U:iB=iA
goto V
W:c9=c8
goto X
Y:iC=8
goto Z
aa:db=da
goto ab
ac:iD=4
goto ad
ae:dd=dc
goto af
ag:iE=2
goto ah
ai:iF=de
goto aj
ak:iG= *_i32(a,uint32(w)+8)
if 0<iG{goto hr
}
iW=dg
hs:if dh!=0{goto ht
}
iX=0
hu:dB=iX
goto h
hr:lQ= *_i32(a,uint32(w))
dj=lQ
P=di
iH=dg
iI=iG
iJ=dg
hv:if P!=0{goto hw
}
dk= -1
hx:iK=0
iL=16
dl= *_i32(a,uint32(dj))
dm=int32(uint32(dl)>>(uint(iL)%32))
if dm!=0{goto hy
}
iM=iK
hz:iN=0
if dm!=0{goto hA
}
dn=dl
hB:do=int32(uint32(dn)>>8)
if do!=0{goto hC
}
iO=iN
hD:if do!=0{goto hE
}
dp=dn
hF:dq=int32(uint32(dp)>>4)
if dq!=0{goto hG
}
iP=0
hH:if dq!=0{goto hI
}
dr=dp
hJ:ds=int32(uint32(dr)>>2)
if ds!=0{goto hK
}
iQ=0
hL:if ds!=0{goto hM
}
iR=dr
hN:if P!=0{goto hO
}
iS=iM|base.B2i32(dl!=iN)|iO|iP|iQ+base.B2i32(1<uint32(iR))
hP:iT=(dk^-1)&32+iH+iS
iU=1
iV=iI-iU
if iV!=0{dj=dj+4
P=P-iU
iH=iT
iI=iV
iJ=dk
goto hv
}
iW=iT
goto hs
hw:dk=iJ
goto hx
hy:iM=iL
goto hz
hA:dn=dm
goto hB
hC:iO=8
goto hD
hE:dp=do
goto hF
hG:iP=4
goto hH
hI:dr=dq
goto hJ
hK:iQ=2
goto hL
hM:iR=ds
goto hN
hO:iS=iK
goto hP
ht:iX=iW
goto hu
al:dB=0
goto h
am:i0=iZ
goto an
ao:dv=du
goto ap
aq:i1=8
goto ar
as:dx=dw
goto at
au:i2=4
goto av
aw:dz=dy
goto ax
ay:i3=2
goto az
aA:i4=dA
goto aB
aC:x= *_i32(a,uint32(b)+16)
dC=0
dD= *_i32(a,uint32(x)+4)
dE=dD-1
lS=int32(*_u8(a,uint32(x)+16))
if lS&4!=0{goto hQ
}
if dD==0{goto hR
}
lU= *_i32(a,uint32(x))
dP= *_i32(a,uint32(lU+dE<<2))
jn=0
jo=16
dQ=int32(uint32(dP)>>(uint(jo)%32))
if dQ!=0{goto hS
}
jp=jn
hT:if dQ!=0{goto hU
}
dR=dP
hV:dS=int32(uint32(dR)>>8)
if dS!=0{goto hW
}
jq=0
hX:if dS!=0{goto hY
}
dT=dR
hZ:dU=int32(uint32(dT)>>4)
if dU!=0{goto h0
}
jr=0
h1:if dU!=0{goto h2
}
dV=dT
h3:dW=int32(uint32(dV)>>2)
if dW!=0{goto h4
}
js=0
h5:if dW!=0{goto h6
}
jt=dV
h7:dX=dE<<5|base.B2i32(dP!=jn)|jp|jq|jr|js+base.B2i32(1<uint32(jt))
u:if d<dX{goto d
}
if d==0{e=L
goto b
}
ju=3
ek=int32(uint32(d)>>(uint(ju)%32))*ju+44
el=d
em=8704
en=827544388
z=0
goto e
hQ:i5= *_i32(a,uint32(x)+8)
if 0<i5{goto h8
}
jl=dC
h9:if dD!=0{goto ia
}
jm=0
ib:dX=jm
goto u
h8:lT= *_i32(a,uint32(x))
dF=lT
Q=dE
i6=dC
i7=i5
i8=dC
ic:if Q!=0{goto id
}
dG= -1
ie:i9=0
ja=16
dH= *_i32(a,uint32(dF))
dI=int32(uint32(dH)>>(uint(ja)%32))
if dI!=0{goto ig
}
jb=i9
ih:jc=0
if dI!=0{goto ii
}
dJ=dH
ij:dK=int32(uint32(dJ)>>8)
if dK!=0{goto ik
}
jd=jc
il:if dK!=0{goto im
}
dL=dJ
in:dM=int32(uint32(dL)>>4)
if dM!=0{goto io
}
je=0
ip:if dM!=0{goto iq
}
dN=dL
ir:dO=int32(uint32(dN)>>2)
if dO!=0{goto is
}
jf=0
it:if dO!=0{goto iu
}
jg=dN
iv:if Q!=0{goto iw
}
jh=jb|base.B2i32(dH!=jc)|jd|je|jf+base.B2i32(1<uint32(jg))
ix:ji=(dG^-1)&32+i6+jh
jj=1
jk=i7-jj
if jk!=0{dF=dF+4
Q=Q-jj
i6=ji
i7=jk
i8=dG
goto ic
}
jl=ji
goto h9
id:dG=i8
goto ie
ig:jb=ja
goto ih
ii:dJ=dI
goto ij
ik:jd=8
goto il
im:dL=dK
goto in
io:je=4
goto ip
iq:dN=dM
goto ir
is:jf=2
goto it
iu:jg=dO
goto iv
iw:jh=i9
goto ix
ia:jm=jl
goto ib
hR:dX=0
goto u
hS:jp=jo
goto hT
hU:dR=dQ
goto hV
hW:jq=8
goto hX
hY:dT=dS
goto hZ
h0:jr=4
goto h1
h2:dV=dU
goto h3
h4:js=2
goto h5
h6:jt=dW
goto h7
aD:jv= *_i32(a,uint32(y)+8)
if 0<jv{goto iy
}
jL=dY
iz:if dZ!=0{goto iA
}
jM=0
iB:ej=jM
goto i
iy:lW= *_i32(a,uint32(y))
d1=lW
R=d0
jw=dY
jx=jv
jy=dY
iC:if R!=0{goto iD
}
d2= -1
iE:jz=0
jA=16
d3= *_i32(a,uint32(d1))
d4=int32(uint32(d3)>>(uint(jA)%32))
if d4!=0{goto iF
}
jB=jz
iG:jC=0
if d4!=0{goto iH
}
d5=d3
iI:d6=int32(uint32(d5)>>8)
if d6!=0{goto iJ
}
jD=jC
iK:if d6!=0{goto iL
}
d7=d5
iM:d8=int32(uint32(d7)>>4)
if d8!=0{goto iN
}
jE=0
iO:if d8!=0{goto iP
}
d9=d7
iQ:ea=int32(uint32(d9)>>2)
if ea!=0{goto iR
}
jF=0
iS:if ea!=0{goto iT
}
jG=d9
iU:if R!=0{goto iV
}
jH=jB|base.B2i32(d3!=jC)|jD|jE|jF+base.B2i32(1<uint32(jG))
iW:jI=(d2^-1)&32+jw+jH
jJ=1
jK=jx-jJ
if jK!=0{d1=d1+4
R=R-jJ
jw=jI
jx=jK
jy=d2
goto iC
}
jL=jI
goto iz
iD:d2=jy
goto iE
iF:jB=jA
goto iG
iH:d5=d4
goto iI
iJ:jD=8
goto iK
iL:d7=d6
goto iM
iN:jE=4
goto iO
iP:d9=d8
goto iQ
iR:jF=2
goto iS
iT:jG=ea
goto iU
iV:jH=jz
goto iW
iA:jM=jL
goto iB
aE:ej=0
goto i
aF:jP=jO
goto aG
aH:ed=ec
goto aI
aJ:jQ=8
goto aK
aL:ef=ee
goto aM
aN:jR=4
goto aO
aP:eh=eg
goto aQ
aR:jS=2
goto aS
aT:jT=ei
goto aU
aW:ep=Fn18826(m,A,9122138,592)
a=m.M
l4=m.ExcPending
if l4!=0{goto a
}
if ep!=0{*_i32(a,uint32(l0))=ep
h=ep
goto aX
}
e= -1
goto b
aY:j0=7
goto aZ
a0:f=Fn18491(m,l1)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
l8= *_i32(a,uint32(f)+16)
l9=Fn17304(m,l8)
a=m.M
B=base.I32_div_s(l9+7,int32(8))
ma= *_i32(a,uint32(f)+16)
mb=Fn17304(m,ma)
a=m.M
j1=b+28
j2=b+20
j3=b+24
if j1!=0{goto iX
}
iY:if j2!=0{goto iZ
}
i0:if j3!=0{goto i1
}
i2:mf= *_i32(a,uint32(b)+20)
j4=1
mg=Fn17320(m,mf,eq,4,j4,j4)
a=m.M
mh= *_i32(a,uint32(b)+28)
j5=h+20
if B<0{goto i3
}
j6=1
mi=Fn17320(m,mh,j5,B,j6,j6)
a=m.M
i3:if z==0{goto l
}
j7=b+16
j8=b+12
if j7!=0{goto i4
}
i5:if j8!=0{goto i6
}
i7:j9=b+4
ka=b+8
if j9!=0{goto i8
}
i9:if b!=0{goto ja
}
jb:if ka!=0{goto jc
}
jd:mo= *_i32(a,uint32(b)+16)
kb=j5+B
c=(mb+15)>>4
if c<0{goto je
}
kc=1
mp=Fn17320(m,mo,kb,c,kc,kc)
a=m.M
je:mq= *_i32(a,uint32(b)+12)
kd=c+kb
if c<0{goto jf
}
ke=1
mr=Fn17320(m,mq,kd,c,ke,ke)
a=m.M
jf:ms= *_i32(a,uint32(b)+4)
kf=c+kd
if c<0{goto jg
}
kg=1
mt=Fn17320(m,ms,kf,c,kg,kg)
a=m.M
jg:mu= *_i32(a,uint32(b))
kh=c+kf
if c<0{goto jh
}
ki=1
mv=Fn17320(m,mu,kh,c,ki,ki)
a=m.M
jh:mw= *_i32(a,uint32(b)+8)
kj=c+kh
if c<0{goto ji
}
kk=1
mx=Fn17320(m,mw,kj,c,kk,kk)
a=m.M
ji:my= *_i32(a,uint32(b)+24)
if B<0{goto jj
}
kl=1
mz=Fn17320(m,my,c+kj,B,kl,kl)
a=m.M
jj:goto l
iX:mc= *_i32(a,uint32(f)+16)
*_i32(a,uint32(j1))=mc
goto iY
iZ:md= *_i32(a,uint32(f)+20)
*_i32(a,uint32(j2))=md
goto i0
i1:me= *_i32(a,uint32(f)+24)
*_i32(a,uint32(j3))=me
goto i2
i4:mj= *_i32(a,uint32(f)+28)
*_i32(a,uint32(j7))=mj
goto i5
i6:mk= *_i32(a,uint32(f)+32)
*_i32(a,uint32(j8))=mk
goto i7
i8:ml= *_i32(a,uint32(f)+36)
*_i32(a,uint32(j9))=ml
goto i9
ja:mm= *_i32(a,uint32(f)+40)
*_i32(a,uint32(b))=mm
goto jb
jc:mn= *_i32(a,uint32(f)+44)
*_i32(a,uint32(ka))=mn
goto jd
a1:mB= *_i32(a,uint32(er)+64)
*_i32(a,uint32(km))=mB
goto a2
a3:mC= *_i32(a,uint32(er)+68)
*_i32(a,uint32(kn))=mC
goto a4
a5:ko= *_i32(a,uint32(D)+8)
if 0<ko{goto jk
}
kE=es
jl:if et!=0{goto jm
}
kF=0
jn:eN=kF
goto j
jk:mE= *_i32(a,uint32(D))
ev=mE
S=eu
kp=es
kq=ko
kr=es
jo:if S!=0{goto jp
}
ew= -1
jq:ks=0
kt=16
ex= *_i32(a,uint32(ev))
ey=int32(uint32(ex)>>(uint(kt)%32))
if ey!=0{goto jr
}
ku=ks
js:kv=0
if ey!=0{goto jt
}
ez=ex
ju:eA=int32(uint32(ez)>>8)
if eA!=0{goto jv
}
kw=kv
jw:if eA!=0{goto jx
}
eB=ez
jy:eC=int32(uint32(eB)>>4)
if eC!=0{goto jz
}
kx=0
jA:if eC!=0{goto jB
}
eD=eB
jC:eE=int32(uint32(eD)>>2)
if eE!=0{goto jD
}
ky=0
jE:if eE!=0{goto jF
}
kz=eD
jG:if S!=0{goto jH
}
kA=ku|base.B2i32(ex!=kv)|kw|kx|ky+base.B2i32(1<uint32(kz))
jI:kB=(ew^-1)&32+kp+kA
kC=1
kD=kq-kC
if kD!=0{ev=ev+4
S=S-kC
kp=kB
kq=kD
kr=ew
goto jo
}
kE=kB
goto jl
jp:ew=kr
goto jq
jr:ku=kt
goto js
jt:ez=ey
goto ju
jv:kw=8
goto jw
jx:eB=eA
goto jy
jz:kx=4
goto jA
jB:eD=eC
goto jC
jD:ky=2
goto jE
jF:kz=eE
goto jG
jH:kA=ks
goto jI
jm:kF=kE
goto jn
a6:eN=0
goto j
a7:kI=kH
goto a8
a9:eH=eG
goto ba
bb:kJ=8
goto bc
bd:eJ=eI
goto be
bf:kK=4
goto bg
bh:eL=eK
goto bi
bj:kL=2
goto bk
bl:kM=eM
goto bm
bp:kT=b+12
goto bq
br:T=20
goto bs
goto k
}
func Fn21473(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,ag,b,P,e,c,n,o,p,q,r,u,v,s,t,w int32
var x,y,z,A,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,Q int32
var as,at,au,R,S,av,N,T,U,aw,O,J,ax,ay,az,B int32
var C,D,E,F,f,g,G,H,h,i,j,k,l,V,W,aA int32
var aB,aC,X,K,Y,aD,aE,aF,aG,aH,aI,aJ,L,aK,aL,Z int32
var aa,aM,aN,ab,aO,aP,aQ,aR,aS,aT,aU,aV,ac,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,ad,a7,a8,ae,a9,ba,af,bb int32
var I int32
var bc,bd int64
d=0
ag=m.G0
b=ag-192
m.G0=b
base.MemoryFill(m,b+112,d,int32(80))
*_i32(a,uint32(b)+108)=d
if l0==d{I=d
goto c
}
if l1==0{goto f
}
P= *_i32(a,uint32(l1))
if P==0{goto f
}
e=l1
c=P
n=d
o=d
p=d
q=d
r=d
u=d
v=d
s=d
t=d
w=d
x=d
y=d
z=d
A=d
l:ah=int32(*_u8(a,uint32(c)))
switch ah-99{case 0:goto m
default:B=n
C=o
D=p
E=q
F=r
f=u
g=v
G=s
H=t
h=w
i=x
j=y
k=z
l=A
case 8:goto n
case 13:goto o
}
d:V=e+20
W= *_i32(a,uint32(V))
if W!=0{e=V
c=W
n=B
o=C
p=D
q=E
r=F
u=f
v=g
s=G
t=H
w=h
x=i
y=j
z=k
A=l
goto l
}
if k!=0{goto p
}
q:if i==0{goto i
}
K=0
Y=80
base.MemoryFill(m,b+16,K,Y)
*_i32(a,uint32(b)+108)=b+112
aD=Fn18912(m,i,b+108,Y)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{I=K
goto c
}
*_i32(a,uint32(b)+108)=b+16
if h!=0{goto r
}
s:aH= *_i32(a,uint32(l0)+20)
Fn17981(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0))
L=Fn18003(m,aJ,b+112,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l0)+20)=L
if L==0{I=K
goto c
}
if L==0{goto t
}
aL= *_i32(a,uint32(L)+12)
Z=1
aa=int32(uint32(aL)>>(uint(Z)%32))&Z
u:if aa==0{goto i
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9129468,400,8568040)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
ab=0
Fn17930(m,57,183,ab,ab)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
I=K
c:m.G0=b+192
return I
g:I=0
goto c
f:I=1
goto c
b:B=n
C=o
D=p
E=q
F=r
f=u
g=v
G=s
H=t
h=w
i=x
j=y
k=z
l=A
goto d
e:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9111228,J,8673138)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b))=c
Fn17930(m,57,252,9040380,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto g
o:T=int32(*_u8(a,uint32(c)+1))
if T!=97{goto v
}
U=int32(*_u8(a,uint32(c)+2))
if U!=100{goto w
}
aw=int32(*_u8(a,uint32(c)+3))
O=aw
j:if O!=0{goto b
}
if t==0{B=n
C=o
D=p
E=q
F=r
f=u
g=v
G=s
H=e
h=w
i=x
j=y
k=z
l=e
goto d
}
J=206
goto e
n:aj=int32(*_u8(a,uint32(c)+1))
if aj!=100{goto b
}
ak=int32(*_u8(a,uint32(c)+2))
if ak!=102{goto b
}
al=int32(*_u8(a,uint32(c)+3))
if al!=45{goto b
}
am=int32(*_u8(a,uint32(c)+4))
switch am-100{case 0:goto x
default:B=n
C=o
D=p
E=q
F=r
f=u
g=v
G=s
H=t
h=w
i=x
j=y
k=z
l=A
goto d
case 11:goto y
case 16:goto z
case 17:goto A
}
m:ai=Fn37990(m,8859825,c+1)
a=m.M
if ai!=0{goto b
}
if n==0{B=e
C=o
D=p
E=q
F=r
f=e
g=v
G=s
H=t
h=w
i=x
j=y
k=z
l=A
goto d
}
J=66
goto e
A:R=int32(*_u8(a,uint32(c)+5))
if R!=107{goto B
}
S=int32(*_u8(a,uint32(c)+6))
if S!=109{goto C
}
av=int32(*_u8(a,uint32(c)+7))
N=av
k:if N!=0{goto b
}
if s==0{B=n
C=o
D=p
E=q
F=r
f=u
g=e
G=e
H=t
h=w
i=x
j=y
k=z
l=A
goto d
}
J=177
goto e
z:au=Fn37990(m,8924492,c+5)
a=m.M
if au!=0{goto b
}
if o==0{B=n
C=e
D=p
E=q
F=r
f=u
g=v
G=s
H=t
h=w
i=x
j=y
k=e
l=A
goto d
}
J=166
goto e
y:at=Fn37990(m,8762439,c+5)
a=m.M
if at!=0{goto b
}
if p==0{B=n
C=o
D=e
E=q
F=r
f=u
g=v
G=s
H=t
h=w
i=x
j=e
k=z
l=A
goto d
}
J=155
goto e
x:an=int32(*_u8(a,uint32(c)+5))
if an!=105{goto b
}
ao=int32(*_u8(a,uint32(c)+6))
if ao!=103{goto b
}
ap=int32(*_u8(a,uint32(c)+7))
if ap!=101{goto b
}
aq=int32(*_u8(a,uint32(c)+8))
if aq!=115{goto b
}
ar=int32(*_u8(a,uint32(c)+9))
if ar!=116{goto b
}
Q=int32(*_u8(a,uint32(c)+10))
if Q!=0{goto D
}
if q==0{B=n
C=o
D=p
E=e
F=r
f=u
g=v
G=s
H=t
h=w
i=e
j=y
k=z
l=A
goto d
}
J=139
goto e
D:if Q!=45{goto b
}
as=Fn37990(m,8559551,c+11)
a=m.M
if as!=0{goto b
}
if r==0{B=n
C=o
D=p
E=q
F=e
f=u
g=v
G=s
H=t
h=e
i=x
j=y
k=z
l=A
goto d
}
J=130
goto e
B:N=107-R
goto k
C:N=109-S
goto k
v:O=97-T
goto j
w:O=100-U
goto j
a:return 0
p: *_i32(a,uint32(b)+108)=b+112
aA=Fn18912(m,k,b+108,80)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto g
}
aC=int32(*_u8(a,uint32(b)+112))
if aC!=0{goto E
}
X=0
F: *_i32(a,uint32(l0)+16)=X
goto q
E:bc= *_i64(a,uint32(b)+112)
bd= *_i64(a,uint32(b)+117)
if bc^3262370069832022360|(bd^13878393341560388)!=0{goto g
}
X=1
goto F
i:if j!=0{goto G
}
H:if g==0{goto h
}
*_i32(a,uint32(b)+16)=0
aS= *_i32(a,uint32(l0)+24)
Fn18829(m,aS,9129468,424)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i64(a,uint32(l0)+24)=0
aU= *_i32(a,uint32(g)+8)
if aU==0{goto h
}
aV= *_i32(a,uint32(g)+12)
if aV==0{goto h
}
ac=0
aW=Fn18914(m,g,b+16,ac,b+12)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{I=ac
goto c
}
aY= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+24)=aY
aZ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+28)=aZ
h:if l!=0{goto I
}
J:if f==0{goto f
}
*_i32(a,uint32(b)+108)=b+112
a5= *_i32(a,uint32(l0)+36)
Fn18829(m,a5,9129468,445)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
ad=0
*_i32(a,uint32(l0)+36)=ad
a7= *_i32(a,uint32(f)+8)
if a7==ad{goto f
}
a8= *_i32(a,uint32(f)+12)
if a8==0{goto f
}
ae=0
a9=Fn18912(m,f,b+108,80)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{I=ae
goto c
}
af=Fn18840(m,b+112,9129468,450)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l0)+36)=af
if af==0{I=ae
goto c
}
goto f
r:aF=Fn18912(m,h,b+108,80)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{I=K
goto c
}
goto s
t:aa=0
goto u
G:aP=Fn18900(m,j,b+16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto g
}
aR= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+32)=aR
goto H
I:a0=Fn18900(m,l,b+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto g
}
a2=int32(*_u8(a,uint32(l0)+12))
a3= *_i32(a,uint32(b)+16)
a4=a2&254|base.B2i32(a3!=0)
*_u8(a,uint32(l0)+12)=uint8(a4)
goto J
}
func Fn21742(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,J,b,E,A,c,f,p,g,h,i,j,q,r,s,t int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,F,G,aE int32
var D,aF,aG,aH,aI,aJ,aK,aL,u,e,v,w,x,y,k,l int32
var n,o,H,I,C,aM,aN,aO,aP,z int32
var B int64
d=0
J=m.G0
b=J-240
m.G0=b
if l0==d{z=d
goto c
}
B=0
*_i64(a,uint32(b)+232)=B
*_i64(a,uint32(b)+224)=B
*_i64(a,uint32(b)+216)=B
*_i64(a,uint32(b)+208)=B
*_i64(a,uint32(b)+200)=B
*_i64(a,uint32(b)+192)=B
if l1==0{C=d
goto d
}
E= *_i32(a,uint32(l1))
if E==0{C=d
goto d
}
A=l1
c=E
f=d
p=d
g=d
h=d
i=d
j=d
q=d
r=d
s=d
t=d
g:K=int32(*_u8(a,uint32(c)))
switch K-100{case 0:goto h
default:u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
case 3:goto i
case 4:goto j
case 12:goto k
case 13:goto l
case 15:goto m
case 16:goto n
}
b:H=A+20
I= *_i32(a,uint32(H))
if I!=0{A=H
c=I
f=u
p=e
g=v
h=w
i=x
j=y
q=k
r=l
s=n
t=o
goto g
}
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+192)=o
*_i32(a,uint32(b)+204)=l
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+196)=k
C=e
d:aM=Fn21743(m,l0,b+192)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{z=d
goto c
}
if C!=0{goto o
}
e:z=1
c:m.G0=b+240
return z
n:aI=Fn37990(m,8924492,c+1)
a=m.M
if aI!=0{goto p
}
if g==0{u=f
e=p
v=A
w=h
x=i
y=j
k=q
l=r
n=s
o=A
goto b
}
Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9109830,722,8675824)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+176)=c
Fn17930(m,57,252,9040380,b+176)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
z=d
goto c
m:az=int32(*_u8(a,uint32(c)+1))
switch az-97{case 0:goto q
default:u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
case 4:goto r
}
l:av=Fn37990(m,8541551,c+1)
a=m.M
if av!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9109830,689,8675824)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+128)=c
Fn17930(m,57,524556,9028352,b+128)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
z=d
goto c
k:ad=int32(*_u8(a,uint32(c)+1))
switch ad-98{case 0:goto s
case 1:goto t
default:u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
case 16:goto u
}
j:Z=Fn37990(m,8428798,c+1)
a=m.M
if Z!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9109830,633,8675824)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+48)=c
Fn17930(m,57,524556,9028352,b+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
z=d
goto c
i:Q=int32(*_u8(a,uint32(c)+1))
switch Q-105{case 0:goto v
default:u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
case 9:goto w
}
h:L=Fn37990(m,8464904,c+1)
a=m.M
if L!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9109830,601,8675824)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b))=c
Fn17930(m,57,524556,9028352,b)
a=m.M
P=m.ExcPending
if P==0{z=d
goto c
}
a:return 0
w:V=Fn37990(m,8687891,c+2)
a=m.M
if V!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
if f==0{u=A
e=p
v=g
w=h
x=i
y=j
k=A
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9109830,622,8675824)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+32)=c
Fn17930(m,57,252,9040380,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z=d
goto c
v:R=Fn37990(m,8429099,c+2)
a=m.M
if R!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9109830,613,8675824)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+16)=c
Fn17930(m,57,524556,9028352,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
z=d
goto c
u:am=int32(*_u8(a,uint32(c)+2))
switch am-105{case 0:goto x
default:u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
case 6:goto y
}
t:ai=Fn37990(m,8657191,c+2)
a=m.M
if ai!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9109830,656,8675824)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+80)=c
Fn17930(m,57,524556,9028352,b+80)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
z=d
goto c
s:ae=Fn37990(m,8541645,c+2)
a=m.M
if ae!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
if j==0{u=f
e=p
v=g
w=h
x=i
y=A
k=q
l=A
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9109830,646,8675824)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+64)=c
Fn17930(m,57,252,9040380,b- -64)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
z=d
goto c
y:ar=Fn37990(m,8594316,c+3)
a=m.M
if ar!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9109830,679,8675824)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+112)=c
Fn17930(m,57,524556,9028352,b+112)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
z=d
goto c
x:an=Fn37990(m,8763003,c+3)
a=m.M
if an!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
if i==0{u=f
e=p
v=g
w=h
x=A
y=j
k=q
l=r
n=A
o=t
goto b
}
Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9109830,669,8675824)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+96)=c
Fn17930(m,57,252,9040380,b+96)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
z=d
goto c
r:F=int32(*_u8(a,uint32(c)+2))
if F!=101{goto z
}
G=int32(*_u8(a,uint32(c)+3))
if G!=100{goto A
}
aE=int32(*_u8(a,uint32(c)+4))
D=0-aE
f:if D!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9109830,712,8675824)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+160)=c
Fn17930(m,57,524556,9028352,b+160)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
z=d
goto c
q:aA=Fn37990(m,8642377,c+2)
a=m.M
if aA!=0{u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
if h==0{u=f
e=A
v=g
w=A
x=i
y=j
k=q
l=r
n=s
o=t
goto b
}
Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9109830,702,8675824)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+144)=c
Fn17930(m,57,252,9040380,b+144)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
z=d
goto c
z:D=101-F
goto f
A:D=100-G
goto f
p:u=f
e=p
v=g
w=h
x=i
y=j
k=q
l=r
n=s
o=t
goto b
o:aO=Fn18895(m,C,l0+40)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{z=d
goto c
}
goto e
goto e
}
func Fn22639(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,G,X,Y,Z,aa,ab,ac,i,j,k,ad,l,c,ae,n int32
var af,o,ag,H,ah,p,ai,aj,ak,al,I,am,an,q,ao,ap int32
var aq,ar,J,as,at,r,au,av,aw,ax,F,K,ay,az,aA,aB int32
var aC,s,d,e,aD,f,b,aE,g,aF,h,aG,L,aH,aI,t int32
var aJ,aK,aL,aM,N,aN,aO,u,aP,aQ,aR,aS,O,aT,v,aU int32
var aV,aW,aX,P,aY,aZ,w,a0,a1,a2,a3,Q,a4,a5,x,a6 int32
var a7,a8,a9,R,ba,y,bb,bc,bd,be,S,bf,bg,z,bh,bi int32
var bj,bk,T,bl,bm,A,bn,bo,bp,bq,U,br,B,bs,bt,bu int32
var bv,V,bw,bx,C,by,bz,bA,bB,W,D,bC,bD,bE,bF int32
E= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(l0))
X= *_i32(a,uint32(l1)+4)
Y= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(l1)+128)
if Z==0{aa= *_i32(a,uint32(l1)+112)
ab= *_i32(a,uint32(l1)+120)
ac= *_i32(a,uint32(l1)+124)
i=base.I32_rotl(ab+E,ac)
j=255
k=2
ad= *_i32(a,uint32(i&j<<(uint(k)%32))+uint32(_consts[112]))
l=6
c=1020
ae= *_i32(a,uint32(int32(uint32(i)>>(uint(l)%32))&c)+uint32(_consts[113]))
n=22
af= *_i32(a,uint32(int32(uint32(i)>>(uint(n)%32))&c)+uint32(_consts[114]))
o=14
ag= *_i32(a,uint32(int32(uint32(i)>>(uint(o)%32))&c)+uint32(_consts[115]))
H=ad^ae-af+ag^G
ah= *_i32(a,uint32(l1)+116)
p=base.I32_rotl(aa-H,ah)
ai= *_i32(a,uint32(p&j<<(uint(k)%32))+uint32(_consts[112]))
aj= *_i32(a,uint32(int32(uint32(p)>>(uint(l)%32))&c)+uint32(_consts[113]))
ak= *_i32(a,uint32(int32(uint32(p)>>(uint(n)%32))&c)+uint32(_consts[114]))
al= *_i32(a,uint32(int32(uint32(p)>>(uint(o)%32))&c)+uint32(_consts[115]))
I=ai+aj^ak-al^E
am= *_i32(a,uint32(l1)+104)
an= *_i32(a,uint32(l1)+108)
q=base.I32_rotl(I^am,an)
ao= *_i32(a,uint32(int32(uint32(q)>>(uint(o)%32))&c)+uint32(_consts[115]))
ap= *_i32(a,uint32(int32(uint32(q)>>(uint(n)%32))&c)+uint32(_consts[114]))
aq= *_i32(a,uint32(int32(uint32(q)>>(uint(l)%32))&c)+uint32(_consts[113]))
ar= *_i32(a,uint32(q&j<<(uint(k)%32))+uint32(_consts[112]))
J=ao^(ap+(aq-ar))^H
as= *_i32(a,uint32(l1)+96)
at= *_i32(a,uint32(l1)+100)
r=base.I32_rotl(J+as,at)
au= *_i32(a,uint32(r&j<<(uint(k)%32))+uint32(_consts[112]))
av= *_i32(a,uint32(int32(uint32(r)>>(uint(l)%32))&c)+uint32(_consts[113]))
aw= *_i32(a,uint32(int32(uint32(r)>>(uint(n)%32))&c)+uint32(_consts[114]))
ax= *_i32(a,uint32(int32(uint32(r)>>(uint(o)%32))&c)+uint32(_consts[115]))
F=au^av-aw+ax^I
K=J
}else{F=E
K=G
}
ay= *_i32(a,uint32(l1)+16)
az= *_i32(a,uint32(l1)+40)
aA= *_i32(a,uint32(l1)+64)
aB= *_i32(a,uint32(l1)+88)
aC= *_i32(a,uint32(l1)+92)
s=base.I32_rotl(aB-F,aC)
d=255
e=2
aD= *_i32(a,uint32(s&d<<(uint(e)%32))+uint32(_consts[112]))
f=6
b=1020
aE= *_i32(a,uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[113]))
g=22
aF= *_i32(a,uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[114]))
h=14
aG= *_i32(a,uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[115]))
L=aD+aE^aF-aG^K
aH= *_i32(a,uint32(l1)+80)
aI= *_i32(a,uint32(l1)+84)
t=base.I32_rotl(L^aH,aI)
aJ= *_i32(a,uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[115]))
aK= *_i32(a,uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[114]))
aL= *_i32(a,uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[113]))
aM= *_i32(a,uint32(t&d<<(uint(e)%32))+uint32(_consts[112]))
N=aJ^(aK+(aL-aM))^F
aN= *_i32(a,uint32(l1)+72)
aO= *_i32(a,uint32(l1)+76)
u=base.I32_rotl(N+aN,aO)
aP= *_i32(a,uint32(u&d<<(uint(e)%32))+uint32(_consts[112]))
aQ= *_i32(a,uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[113]))
aR= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[114]))
aS= *_i32(a,uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[115]))
O=aP^aQ-aR+aS^L
aT= *_i32(a,uint32(l1)+68)
v=base.I32_rotl(aA-O,aT)
aU= *_i32(a,uint32(v&d<<(uint(e)%32))+uint32(_consts[112]))
aV= *_i32(a,uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[113]))
aW= *_i32(a,uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[114]))
aX= *_i32(a,uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[115]))
P=aU+aV^aW-aX^N
aY= *_i32(a,uint32(l1)+56)
aZ= *_i32(a,uint32(l1)+60)
w=base.I32_rotl(P^aY,aZ)
a0= *_i32(a,uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[115]))
a1= *_i32(a,uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[114]))
a2= *_i32(a,uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[113]))
a3= *_i32(a,uint32(w&d<<(uint(e)%32))+uint32(_consts[112]))
Q=a0^(a1+(a2-a3))^O
a4= *_i32(a,uint32(l1)+48)
a5= *_i32(a,uint32(l1)+52)
x=base.I32_rotl(Q+a4,a5)
a6= *_i32(a,uint32(x&d<<(uint(e)%32))+uint32(_consts[112]))
a7= *_i32(a,uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[113]))
a8= *_i32(a,uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[114]))
a9= *_i32(a,uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[115]))
R=a6^a7-a8+a9^P
ba= *_i32(a,uint32(l1)+44)
y=base.I32_rotl(az-R,ba)
bb= *_i32(a,uint32(y&d<<(uint(e)%32))+uint32(_consts[112]))
bc= *_i32(a,uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[113]))
bd= *_i32(a,uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[114]))
be= *_i32(a,uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[115]))
S=bb+bc^bd-be^Q
bf= *_i32(a,uint32(l1)+32)
bg= *_i32(a,uint32(l1)+36)
z=base.I32_rotl(S^bf,bg)
bh= *_i32(a,uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[115]))
bi= *_i32(a,uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[114]))
bj= *_i32(a,uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[113]))
bk= *_i32(a,uint32(z&d<<(uint(e)%32))+uint32(_consts[112]))
T=bh^(bi+(bj-bk))^R
bl= *_i32(a,uint32(l1)+24)
bm= *_i32(a,uint32(l1)+28)
A=base.I32_rotl(T+bl,bm)
bn= *_i32(a,uint32(A&d<<(uint(e)%32))+uint32(_consts[112]))
bo= *_i32(a,uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[113]))
bp= *_i32(a,uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[114]))
bq= *_i32(a,uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[115]))
U=bn^bo-bp+bq^S
br= *_i32(a,uint32(l1)+20)
B=base.I32_rotl(ay-U,br)
bs= *_i32(a,uint32(B&d<<(uint(e)%32))+uint32(_consts[112]))
bt= *_i32(a,uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[113]))
bu= *_i32(a,uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[114]))
bv= *_i32(a,uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[115]))
V=bs+bt^bu-bv^T
bw= *_i32(a,uint32(l1)+8)
bx= *_i32(a,uint32(l1)+12)
C=base.I32_rotl(V^bw,bx)
by= *_i32(a,uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[115]))
bz= *_i32(a,uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[114]))
bA= *_i32(a,uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[113]))
bB= *_i32(a,uint32(C&d<<(uint(e)%32))+uint32(_consts[112]))
W=by^(bz+(bA-bB))^U
*_i32(a,uint32(l0)+4)=W
D=base.I32_rotl(W+Y,X)
bC= *_i32(a,uint32(D&d<<(uint(e)%32))+uint32(_consts[112]))
bD= *_i32(a,uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[113]))
bE= *_i32(a,uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[114]))
bF= *_i32(a,uint32(int32(uint32(D)>>(uint(h)%32))&b)+uint32(_consts[115]))
*_i32(a,uint32(l0))=bC^bD-bE+bF^V
return
}
func Fn23383(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cZ,g,aT,c0,c1,ar,U,c2,c3,aU,aV,af,V,as,at,au int32
var s,c4,h,y,aW,W,b,aX,aY,aZ,a0,c5,a1,a2,c6,c7 int32
var a3,a4,c8,c9,da,db,a5,a6,dc,a7,dd,a8,de,a9,df,ba int32
var dg,dh,di,dj,G,H,dk,bb,bc,i,dl,z,bd,av,dm,ag int32
var dn,ah,ai,aw,A,B,I,be,do,ax,ay,J,K,aj,dp,az int32
var t,ak,dq,bf,aA,aB,aC,bg,bh,bi,X,aD,dr,ds,bj,bk int32
var al,aE,aF,aG,dt,du,bl,am,dv,dw,dx,bm,dy,dz,bn,dA int32
var dB,dC,dD,dE,an,dF,dG,dH,dI,aH,u,j,C,bo,Y,c int32
var bp,bq,br,bs,dJ,bt,bu,dK,dL,bv,bw,dM,dN,dO,dP,bx int32
var by,dQ,bz,dR,bA,dS,bB,dT,bC,dU,dV,dW,dX,L,N,dY int32
var bD,bE,k,dZ,bF,d0,bG,d1,aI,d2,d3,d4,d5,aJ,d6,d7 int32
var d8,d9,aK,v,l,D,bH,Z,d,bI,bJ,bK,bL,ea,bM,bN int32
var eb,ec,bO,bP,ed,ee,ef,eg,bQ,bR,eh,bS,ei,bT,ej,bU int32
var ek,bV,el,em,en,eo,O,P,ep,bW,bX,n,eq,bY,er,bZ int32
var es,b0,et,eu,ev,ew,ex,aL,w,o,E,b1,aa,e,b2,b3 int32
var b4,b5,ey,b6,b7,ez,eA,b8,b9,eB,eC,eD,eE,ca,cb,eF int32
var cc,eG,cd,eH,ce,eI,cf,eJ,eK,eL,eM,Q,R,eN,cg,ch int32
var p,eO,ci,eP,cj,eQ,aM,eR,eS,eT,ao,eU,eV,eW,ck,eX int32
var eY,cl,ap,eZ,e0,e1,e2,e3,e4,e5,ab,e6,e7,cm,cn,aq int32
var ac,aN,aO,aP,x,e8,q,F,co,ad,f,cp,cq,cr,cs,e9 int32
var ct,cu,fa,fb,cv,cw,fc,fd,fe,ff,cx,cy,fg,cz,fh,cA int32
var fi,cB,fj,cC,fk,fl,fm,fn,S,T,fo,cD,cE,r,fp,ae int32
var fq,fr,cF,fs,ft,fu,cG,fv,fw,fx,fy int32
var cH,cI,aQ,cJ,aR,cK,aS,cL,cM,cN,cO,cP,cQ,cR,cS,cT int64
var cU,cV,cW,fz,cX,cY int64
cZ=m.G0
g=cZ-16
m.G0=g
switch l2{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
case 4:goto B
case 5:goto C
case 6:goto D
case 7:goto E
case 8:goto F
default:}
fw= *_i32(a,uint32(l0)+44)
fx= *_i32(a,uint32(l0)+16)
Fn22991(m,l1,fw,fx,1,0)
a=m.M
fy=m.ExcPending
if fy!=0{goto b
}
a:m.G0=g+16
return 0
F:cF= *_i32(a,uint32(l0)+180)
if cF==0{goto G
}
cG= -1
Fn22991(m,l1,cF,cG,1,cG)
a=m.M
fv=m.ExcPending
if fv!=0{goto b
}
goto a
E:ab= *_i32(a,uint32(l0)+56)
e6= *_i32(a,uint32(l0)+4)
if e6!=0{ae=ab
goto h
}
e7=int32(*_u8(a,uint32(l0)+21))
if e7==0{ae=ab
goto h
}
if uint32(ab)<2{ae=ab
goto h
}
cm=1
cn= *_i32(a,uint32(l0)+44)
aq=l0+168
ac=ab-cm
H:aN=cn+ac
aO=int32(*_u8(a,uint32(aN)))
if base.B2i32(aO!=91)&base.B2i32(aO!=46)!=0{goto q
}
aP=0
*_u8(a,uint32(aN))=uint8(aP)
x=Fn23378(m,aq,aP,cn+cm,aP)
a=m.M
e8=m.ExcPending
if e8!=0{goto b
}
*_u8(a,uint32(aN))=uint8(aO)
if 4294967290<uint32(x){goto q
}
q=g+8
F= *_i32(a,uint32(aq)+4)
if uint32(F)<=uint32(x){goto I
}
ad= *_i32(a,uint32(aq))
f=ad+x
cp=int32(*_u8(a,uint32(f)))
cq=int32(uint32(cp)>>4)
if uint32(cp)<=191{S=cq
T=1
goto i
}
switch cq-12{case 0:goto J
case 1:goto K
case 2:goto L
default:}
cx=x+8
if uint32(F)<=uint32(cx){goto M
}
fg=int32(*_u8(a,uint32(f+1)))
if fg!=0{goto N
}
fh=int32(*_u8(a,uint32(f+2)))
if fh!=0{goto O
}
fi=int32(*_u8(a,uint32(f+3)))
if fi!=0{goto P
}
fj=int32(*_u8(a,uint32(f+4)))
if fj!=0{goto Q
}
fk=int32(*_u8(a,uint32(cx+ad)))
fl=int32(*_u8(a,uint32(f+6)))
fm=int32(*_u8(a,uint32(f+5)))
fn=int32(*_u8(a,uint32(f+7)))
S=fk|(fl<<16|fm<<24|fn<<8)
T=9
i:cY=base.I64_extend_i32_u(T)+(base.I64_extend_i32_u(S)+base.I64_extend_i32_u(x))
if uint64(base.I64_extend_i32_u(F))<uint64(cY){goto R
}
S:cD=S
cE=T
T: *_i32(a,uint32(q))=cD
r=cE
c:fp= *_i32(a,uint32(l0)+8)
if r+x==fp{ae=ac
goto h
}
q:if 2<=uint32(ac){ac=ac-1
goto H
}
ae=1
h:fq= *_i32(a,uint32(l0)+44)
Fn23000(m,l1,fq,base.I64_extend_i32_u(ae),-1,1)
a=m.M
fr=m.ExcPending
if fr!=0{goto b
}
goto a
D:cW= *_i64(a,uint32(l0)+56)
e2= *_i32(a,uint32(l0)+24)
if e2!=0{goto U
}
cX=cW
V:e4= *_i32(a,uint32(l0)+44)
Fn23000(m,l1,e4,cX,-1,1)
a=m.M
e5=m.ExcPending
if e5!=0{goto b
}
*_i64(a,uint32(l0)+56)=cW
goto a
C:ck= *_i32(a,uint32(l0)+24)
if ck==0{goto a
}
eX=int32(*_u8(a,uint32(l0)+21))
if eX==0{goto a
}
eY= *_i32(a,uint32(l0)+32)
cl=24
cV=int64(*_u32(a,uint32(eY+ck*cl-cl)))
ap= *_i32(a,uint32(l1))
eZ=int32(*_u8(a,uint32(ap)+17))
if eZ&144!=0{goto W
}
e1=4
*_u16(a,uint32(ap)+16)=uint16(e1)
*_i64(a,uint32(ap))=cV
goto a
B:cU=int64(*_u32(a,uint32(l0)+8))
ao= *_i32(a,uint32(l1))
eU=int32(*_u8(a,uint32(ao)+17))
if eU&144!=0{goto X
}
eW=4
*_u16(a,uint32(ao)+16)=uint16(eW)
*_i64(a,uint32(ao))=cU
goto a
A:ex=int32(*_u8(a,uint32(l0)+20))
if ex==12{goto Y
}
eQ= *_i32(a,uint32(l0)+8)
aM=eQ
Z:eR= *_i32(a,uint32(l0)+168)
eS=int32(*_u8(a,uint32(aM+eR)))
if 10<uint32(eS&15){goto a
}
Fn23384(m,l0+168,aM,l1,1)
a=m.M
eT=m.ExcPending
if eT!=0{goto b
}
goto a
z:d9=int32(*_u8(a,uint32(l0)+20))
if d9==12{goto aa
}
es= *_i32(a,uint32(l0)+8)
b0=es
ab:et= *_i32(a,uint32(l0)+168)
eu=int32(*_u8(a,uint32(b0+et)))
ev= *_i32(a,uint32(eu&15<<2)+uint32(_consts[116]))
Fn22991(m,l1,ev,-1,1,0)
a=m.M
ew=m.ExcPending
if ew!=0{goto b
}
goto a
y:dI=int32(*_u8(a,uint32(l0)+20))
if dI==12{goto ac
}
d1= *_i32(a,uint32(l0)+8)
aI=d1
ad:d2=int32(*_u8(a,uint32(l0)+22))
Fn23384(m,l0+168,aI,l1,d2)
a=m.M
d3=m.ExcPending
if d3!=0{goto b
}
d4= *_i32(a,uint32(l0)+168)
d5=int32(*_u8(a,uint32(d4+aI)))
if uint32(d5&15)<11{goto a
}
aJ= *_i32(a,uint32(l1))
d6=74
*_u8(a,uint32(aJ)+19)=uint8(d6)
d7=int32(*_u16(a,uint32(aJ)+16))
d8=d7|2048
*_u16(a,uint32(aJ)+16)=uint16(d8)
goto a
x:aT= *_i32(a,uint32(l0)+24)
if aT==0{goto ae
}
dB=int32(*_u8(a,uint32(l0)+20))
if dB==12{goto af
}
dE= *_i32(a,uint32(l0)+32)
cQ= *_i64(a,uint32(dE+aT*24-8))
an= *_i32(a,uint32(l1))
dF=int32(*_u8(a,uint32(an)+17))
if dF&144!=0{goto ag
}
dH=4
*_u16(a,uint32(an)+16)=uint16(dH)
*_i64(a,uint32(an))=cQ
goto a
ae:c0= *_i32(a,uint32(l0)+16)
if c0==1{goto a
}
c1=m.G0
ar=c1-16
m.G0=ar
U= *_i32(a,uint32(l0)+56)
c2= *_i32(a,uint32(l0)+4)
if c2!=0{z=U
goto j
}
c3=int32(*_u8(a,uint32(l0)+21))
if c3==0{z=U
goto j
}
if uint32(U)<2{z=U
goto j
}
aU=1
aV= *_i32(a,uint32(l0)+44)
af=l0+168
V=U-aU
ah:as=aV+V
at=int32(*_u8(a,uint32(as)))
if base.B2i32(at!=91)&base.B2i32(at!=46)!=0{goto r
}
au=0
*_u8(a,uint32(as))=uint8(au)
s=Fn23378(m,af,au,aV+aU,au)
a=m.M
c4=m.ExcPending
if c4!=0{goto b
}
*_u8(a,uint32(as))=uint8(at)
if 4294967290<uint32(s){goto r
}
h=ar+12
y= *_i32(a,uint32(af)+4)
if uint32(y)<=uint32(s){goto ai
}
W= *_i32(a,uint32(af))
b=W+s
aX=int32(*_u8(a,uint32(b)))
aY=int32(uint32(aX)>>4)
if uint32(aX)<=191{G=aY
H=1
goto k
}
switch aY-12{case 0:goto aj
case 1:goto ak
case 2:goto al
default:}
a5=s+8
if uint32(y)<=uint32(a5){goto am
}
dc=int32(*_u8(a,uint32(b+1)))
if dc!=0{goto an
}
dd=int32(*_u8(a,uint32(b+2)))
if dd!=0{goto ao
}
de=int32(*_u8(a,uint32(b+3)))
if de!=0{goto ap
}
df=int32(*_u8(a,uint32(b+4)))
if df!=0{goto aq
}
dg=int32(*_u8(a,uint32(a5+W)))
dh=int32(*_u8(a,uint32(b+6)))
di=int32(*_u8(a,uint32(b+5)))
dj=int32(*_u8(a,uint32(b+7)))
G=dg|(dh<<16|di<<24|dj<<8)
H=9
k:cH=base.I64_extend_i32_u(H)+(base.I64_extend_i32_u(G)+base.I64_extend_i32_u(s))
if uint64(base.I64_extend_i32_u(y))<uint64(cH){goto ar
}
as:bb=G
bc=H
at: *_i32(a,uint32(h))=bb
i=bc
d:dl= *_i32(a,uint32(l0)+8)
if i+s==dl{z=V
goto j
}
r:if 2<=uint32(V){V=V-1
goto ah
}
z=1
j:m.G0=ar+16
bd= *_i32(a,uint32(l0)+16)
if bd==z{goto a
}
av=bd-z
dm= *_i32(a,uint32(l0)+44)
ag=dm+z
dn=int32(*_u8(a,uint32(ag)))
if dn==91{goto au
}
bm=ag+1
dy=int32(*_u8(a,uint32(bm)))
if dy==34{goto av
}
bn=1
Fn22991(m,l1,bm,av-bn,bn,-1)
a=m.M
dA=m.ExcPending
if dA==0{goto a
}
b:return 0
ai:aW=0
*_i32(a,uint32(h))=aW
i=aW
goto d
al:a3=s+4
if uint32(y)<=uint32(a3){goto aw
}
c8=int32(*_u8(a,uint32(a3+W)))
c9=int32(*_u8(a,uint32(b+2)))
da=int32(*_u8(a,uint32(b+1)))
db=int32(*_u8(a,uint32(b+3)))
G=c8|(c9<<16|da<<24|db<<8)
H=5
goto k
ak:a1=s+2
if uint32(y)<=uint32(a1){goto ax
}
c6=int32(*_u8(a,uint32(a1+W)))
c7=int32(*_u8(a,uint32(b+1)))
G=c6|c7<<8
H=3
goto k
aj:aZ=s+1
if!(uint32(y)<=uint32(aZ)){c5=int32(*_u8(a,uint32(aZ+W)))
G=c5
H=2
goto k
}
a0=0
*_i32(a,uint32(h))=a0
i=a0
goto d
ax:a2=0
*_i32(a,uint32(h))=a2
i=a2
goto d
aw:a4=0
*_i32(a,uint32(h))=a4
i=a4
goto d
am:a6=0
*_i32(a,uint32(h))=a6
i=a6
goto d
an:a7=0
*_i32(a,uint32(h))=a7
i=a7
goto d
ao:a8=0
*_i32(a,uint32(h))=a8
i=a8
goto d
ap:a9=0
*_i32(a,uint32(h))=a9
i=a9
goto d
aq:ba=0
*_i32(a,uint32(h))=ba
i=ba
goto d
ar:dk= *_i32(a,uint32(af)+40)
if uint64(base.I64_extend_i32_u(y-dk))<uint64(cH){bb=0
bc=0
goto at
}
goto as
au:ah=1
ai=ag+ah
aw=g+8
cI=0
A=1
B=ai+(av-ah)
if uint32(B)<=uint32(ai){J=ai
K=ah
goto s
}
I=ai
ay:be=int32(*_u8(a,uint32(I)))
do=int32(*_u8(a,uint32(be)+uint32(_consts[117])))
if do&1!=0{goto az
}
switch be-43{case 0:goto aA
default:ay=I
case 2:goto aB
}
t:J=ay
K=ah
s:if uint32(B)<=uint32(J){t=J
goto u
}
aj=J
aC:dp=int32(*_u8(a,uint32(aj)))
if dp!=48{t=aj
goto u
}
az=aj+A
if uint32(az)<uint32(B){aj=az
goto aC
}
t=az
u:if uint32(B)<=uint32(t){goto aD
}
ak=0
aQ=cI
aE:dq=int32(*_i8(a,uint32(ak+t)))
bf=dq-48
if 9<uint32(bf){aB=ak
aR=aQ
aC=0
goto aF
}
cJ=base.I64_extend_i32_u(bf)+aQ*10
aA=ak+A
if uint32(t+aA)<uint32(B){ak=aA
aQ=cJ
goto aE
}
aB=aA
aR=cJ
aC=1
aF:if 0<=aR{bg=aC
bh=aB
aS=aR
goto v
}
if K!=0{goto aG
}
cK=int64(-9223372036854775807-1)
aH:bi=aC
X=aB
cM=cK
aI: *_i64(a,uint32(aw))=cM
if X!=0{goto w
}
if J!=t{goto w
}
o:bk=19
if uint32(X)<uint32(bk){goto p
}
if uint32(bk)<uint32(X){goto aJ
}
al=0
aE=t
aK:aF=int32(*_u8(a,uint32(aE)))
aG=int32(*_u8(a,uint32(al)+uint32(_consts[118])))
dt=base.B2i32(aF!=aG)
if dt==0{goto aL
}
aM:if aF!=aG{goto aN
}
du=int32(*_i8(a,uint32(t+18)))
bl=du-56
aO:if bl<0{goto p
}
if K!=0{goto aP
}
cN=int64(-9223372036854775807-1)
aQ: *_i64(a,uint32(aw))=cN
p:cP= *_i64(a,uint32(g)+8)
am= *_i32(a,uint32(l1))
dv=int32(*_u8(a,uint32(am)+17))
if dv&144!=0{goto aR
}
dx=4
*_u16(a,uint32(am)+16)=uint16(dx)
*_i64(a,uint32(am))=cP
goto a
az:ax=I+A
if uint32(ax)<uint32(B){I=ax
goto ay
}
ay=ax
goto t
aA:ay=I+A
goto t
aB:J=I+A
K=0
goto s
v:if K!=0{goto aS
}
cL=0-aS
aT:bi=bg
X=bh
cM=cL
goto aI
aD:bg=1
bh=0
aS=cI
goto v
aG:cK=9223372036854775807
goto aH
aS:cL=aS
goto aT
w:if bi!=0{goto o
}
aD=X+t
aU:dr=int32(*_u8(a,uint32(aD)))
ds=int32(*_u8(a,uint32(dr)+uint32(_consts[117])))
if ds&1==0{goto o
}
bj=aD+A
if uint32(bj)<uint32(B){aD=bj
goto aU
}
goto o
aJ:if K!=0{goto aV
}
cO=int64(-9223372036854775807-1)
aW: *_i64(a,uint32(aw))=cO
goto p
aL:if uint32(al)<17{al=al+1
aE=aE+A
goto aK
}
goto aM
aN:bl=(base.I32_extend8_s(aF)-base.I32_extend8_s(aG))*10
goto aO
aP:cN=9223372036854775807
goto aQ
aV:cO=9223372036854775807
goto aW
aR:Fn22916(m,am,cP)
a=m.M
dw=m.ExcPending
if dw!=0{goto b
}
goto a
av:Fn22991(m,l1,ag+2,av-3,1,-1)
a=m.M
dz=m.ExcPending
if dz!=0{goto b
}
goto a
af:dC= *_i32(a,uint32(l0)+8)
Fn23384(m,l0+168,dC,l1,1)
a=m.M
dD=m.ExcPending
if dD!=0{goto b
}
goto a
ag:Fn22916(m,an,cQ)
a=m.M
dG=m.ExcPending
if dG!=0{goto b
}
goto a
ac:aH=l0+168
u= *_i32(a,uint32(l0)+8)
j=g+8
C= *_i32(a,uint32(aH)+4)
if uint32(C)<=uint32(u){goto aX
}
Y= *_i32(a,uint32(aH))
c=Y+u
bp=int32(*_u8(a,uint32(c)))
bq=int32(uint32(bp)>>4)
if uint32(bp)<=191{L=bq
N=1
goto l
}
switch bq-12{case 0:goto aY
case 1:goto aZ
case 2:goto a0
default:}
bx=u+8
if uint32(C)<=uint32(bx){goto a1
}
dQ=int32(*_u8(a,uint32(c+1)))
if dQ!=0{goto a2
}
dR=int32(*_u8(a,uint32(c+2)))
if dR!=0{goto a3
}
dS=int32(*_u8(a,uint32(c+3)))
if dS!=0{goto a4
}
dT=int32(*_u8(a,uint32(c+4)))
if dT!=0{goto a5
}
dU=int32(*_u8(a,uint32(bx+Y)))
dV=int32(*_u8(a,uint32(c+6)))
dW=int32(*_u8(a,uint32(c+5)))
dX=int32(*_u8(a,uint32(c+7)))
L=dU|(dV<<16|dW<<24|dX<<8)
N=9
l:cR=base.I64_extend_i32_u(N)+(base.I64_extend_i32_u(L)+base.I64_extend_i32_u(u))
if uint64(base.I64_extend_i32_u(C))<uint64(cR){goto a6
}
a7:bD=L
bE=N
a8: *_i32(a,uint32(j))=bD
k=bE
e:dZ= *_i32(a,uint32(g)+8)
bF=k+u+dZ
d0= *_i32(a,uint32(l0)+172)
if uint32(bF)<uint32(d0){goto a9
}
bG=u
ba:aI=bG
goto ad
aX:bo=0
*_i32(a,uint32(j))=bo
k=bo
goto e
a0:bv=u+4
if uint32(C)<=uint32(bv){goto bb
}
dM=int32(*_u8(a,uint32(bv+Y)))
dN=int32(*_u8(a,uint32(c+2)))
dO=int32(*_u8(a,uint32(c+1)))
dP=int32(*_u8(a,uint32(c+3)))
L=dM|(dN<<16|dO<<24|dP<<8)
N=5
goto l
aZ:bt=u+2
if uint32(C)<=uint32(bt){goto bc
}
dK=int32(*_u8(a,uint32(bt+Y)))
dL=int32(*_u8(a,uint32(c+1)))
L=dK|dL<<8
N=3
goto l
aY:br=u+1
if!(uint32(C)<=uint32(br)){dJ=int32(*_u8(a,uint32(br+Y)))
L=dJ
N=2
goto l
}
bs=0
*_i32(a,uint32(j))=bs
k=bs
goto e
bc:bu=0
*_i32(a,uint32(j))=bu
k=bu
goto e
bb:bw=0
*_i32(a,uint32(j))=bw
k=bw
goto e
a1:by=0
*_i32(a,uint32(j))=by
k=by
goto e
a2:bz=0
*_i32(a,uint32(j))=bz
k=bz
goto e
a3:bA=0
*_i32(a,uint32(j))=bA
k=bA
goto e
a4:bB=0
*_i32(a,uint32(j))=bB
k=bB
goto e
a5:bC=0
*_i32(a,uint32(j))=bC
k=bC
goto e
a6:dY= *_i32(a,uint32(aH)+40)
if uint64(base.I64_extend_i32_u(C-dY))<uint64(cR){bD=0
bE=0
goto a8
}
goto a7
a9:bG=bF
goto ba
aa:aK=l0+168
v= *_i32(a,uint32(l0)+8)
l=g+8
D= *_i32(a,uint32(aK)+4)
if uint32(D)<=uint32(v){goto bd
}
Z= *_i32(a,uint32(aK))
d=Z+v
bI=int32(*_u8(a,uint32(d)))
bJ=int32(uint32(bI)>>4)
if uint32(bI)<=191{O=bJ
P=1
goto m
}
switch bJ-12{case 0:goto be
case 1:goto bf
case 2:goto bg
default:}
bQ=v+8
if uint32(D)<=uint32(bQ){goto bh
}
eh=int32(*_u8(a,uint32(d+1)))
if eh!=0{goto bi
}
ei=int32(*_u8(a,uint32(d+2)))
if ei!=0{goto bj
}
ej=int32(*_u8(a,uint32(d+3)))
if ej!=0{goto bk
}
ek=int32(*_u8(a,uint32(d+4)))
if ek!=0{goto bl
}
el=int32(*_u8(a,uint32(bQ+Z)))
em=int32(*_u8(a,uint32(d+6)))
en=int32(*_u8(a,uint32(d+5)))
eo=int32(*_u8(a,uint32(d+7)))
O=el|(em<<16|en<<24|eo<<8)
P=9
m:cS=base.I64_extend_i32_u(P)+(base.I64_extend_i32_u(O)+base.I64_extend_i32_u(v))
if uint64(base.I64_extend_i32_u(D))<uint64(cS){goto bm
}
bn:bW=O
bX=P
bo: *_i32(a,uint32(l))=bW
n=bX
f:eq= *_i32(a,uint32(g)+8)
bY=n+v+eq
er= *_i32(a,uint32(l0)+172)
if uint32(bY)<uint32(er){goto bp
}
bZ=v
bq:b0=bZ
goto ab
bd:bH=0
*_i32(a,uint32(l))=bH
n=bH
goto f
bg:bO=v+4
if uint32(D)<=uint32(bO){goto br
}
ed=int32(*_u8(a,uint32(bO+Z)))
ee=int32(*_u8(a,uint32(d+2)))
ef=int32(*_u8(a,uint32(d+1)))
eg=int32(*_u8(a,uint32(d+3)))
O=ed|(ee<<16|ef<<24|eg<<8)
P=5
goto m
bf:bM=v+2
if uint32(D)<=uint32(bM){goto bs
}
eb=int32(*_u8(a,uint32(bM+Z)))
ec=int32(*_u8(a,uint32(d+1)))
O=eb|ec<<8
P=3
goto m
be:bK=v+1
if!(uint32(D)<=uint32(bK)){ea=int32(*_u8(a,uint32(bK+Z)))
O=ea
P=2
goto m
}
bL=0
*_i32(a,uint32(l))=bL
n=bL
goto f
bs:bN=0
*_i32(a,uint32(l))=bN
n=bN
goto f
br:bP=0
*_i32(a,uint32(l))=bP
n=bP
goto f
bh:bR=0
*_i32(a,uint32(l))=bR
n=bR
goto f
bi:bS=0
*_i32(a,uint32(l))=bS
n=bS
goto f
bj:bT=0
*_i32(a,uint32(l))=bT
n=bT
goto f
bk:bU=0
*_i32(a,uint32(l))=bU
n=bU
goto f
bl:bV=0
*_i32(a,uint32(l))=bV
n=bV
goto f
bm:ep= *_i32(a,uint32(aK)+40)
if uint64(base.I64_extend_i32_u(D-ep))<uint64(cS){bW=0
bX=0
goto bo
}
goto bn
bp:bZ=bY
goto bq
Y:aL=l0+168
w= *_i32(a,uint32(l0)+8)
o=g+8
E= *_i32(a,uint32(aL)+4)
if uint32(E)<=uint32(w){goto bt
}
aa= *_i32(a,uint32(aL))
e=aa+w
b2=int32(*_u8(a,uint32(e)))
b3=int32(uint32(b2)>>4)
if uint32(b2)<=191{Q=b3
R=1
goto n
}
switch b3-12{case 0:goto bu
case 1:goto bv
case 2:goto bw
default:}
ca=w+8
if uint32(E)<=uint32(ca){goto bx
}
eF=int32(*_u8(a,uint32(e+1)))
if eF!=0{goto by
}
eG=int32(*_u8(a,uint32(e+2)))
if eG!=0{goto bz
}
eH=int32(*_u8(a,uint32(e+3)))
if eH!=0{goto bA
}
eI=int32(*_u8(a,uint32(e+4)))
if eI!=0{goto bB
}
eJ=int32(*_u8(a,uint32(ca+aa)))
eK=int32(*_u8(a,uint32(e+6)))
eL=int32(*_u8(a,uint32(e+5)))
eM=int32(*_u8(a,uint32(e+7)))
Q=eJ|(eK<<16|eL<<24|eM<<8)
R=9
n:cT=base.I64_extend_i32_u(R)+(base.I64_extend_i32_u(Q)+base.I64_extend_i32_u(w))
if uint64(base.I64_extend_i32_u(E))<uint64(cT){goto bC
}
bD:cg=Q
ch=R
bE: *_i32(a,uint32(o))=cg
p=ch
g:eO= *_i32(a,uint32(g)+8)
ci=p+w+eO
eP= *_i32(a,uint32(l0)+172)
if uint32(ci)<uint32(eP){goto bF
}
cj=w
bG:aM=cj
goto Z
bt:b1=0
*_i32(a,uint32(o))=b1
p=b1
goto g
bw:b8=w+4
if uint32(E)<=uint32(b8){goto bH
}
eB=int32(*_u8(a,uint32(b8+aa)))
eC=int32(*_u8(a,uint32(e+2)))
eD=int32(*_u8(a,uint32(e+1)))
eE=int32(*_u8(a,uint32(e+3)))
Q=eB|(eC<<16|eD<<24|eE<<8)
R=5
goto n
bv:b6=w+2
if uint32(E)<=uint32(b6){goto bI
}
ez=int32(*_u8(a,uint32(b6+aa)))
eA=int32(*_u8(a,uint32(e+1)))
Q=ez|eA<<8
R=3
goto n
bu:b4=w+1
if!(uint32(E)<=uint32(b4)){ey=int32(*_u8(a,uint32(b4+aa)))
Q=ey
R=2
goto n
}
b5=0
*_i32(a,uint32(o))=b5
p=b5
goto g
bI:b7=0
*_i32(a,uint32(o))=b7
p=b7
goto g
bH:b9=0
*_i32(a,uint32(o))=b9
p=b9
goto g
bx:cb=0
*_i32(a,uint32(o))=cb
p=cb
goto g
by:cc=0
*_i32(a,uint32(o))=cc
p=cc
goto g
bz:cd=0
*_i32(a,uint32(o))=cd
p=cd
goto g
bA:ce=0
*_i32(a,uint32(o))=ce
p=ce
goto g
bB:cf=0
*_i32(a,uint32(o))=cf
p=cf
goto g
bC:eN= *_i32(a,uint32(aL)+40)
if uint64(base.I64_extend_i32_u(E-eN))<uint64(cT){cg=0
ch=0
goto bE
}
goto bD
bF:cj=ci
goto bG
X:Fn22916(m,ao,cU)
a=m.M
eV=m.ExcPending
if eV!=0{goto b
}
goto a
W:Fn22916(m,ap,cV)
a=m.M
e0=m.ExcPending
if e0!=0{goto b
}
goto a
U:Fn23382(m,l0)
a=m.M
e3=m.ExcPending
if e3!=0{goto b
}
fz= *_i64(a,uint32(l0)+56)
cX=fz
goto V
I:co=0
*_i32(a,uint32(q))=co
r=co
goto c
L:cv=x+4
if uint32(F)<=uint32(cv){goto bJ
}
fc=int32(*_u8(a,uint32(cv+ad)))
fd=int32(*_u8(a,uint32(f+2)))
fe=int32(*_u8(a,uint32(f+1)))
ff=int32(*_u8(a,uint32(f+3)))
S=fc|(fd<<16|fe<<24|ff<<8)
T=5
goto i
K:ct=x+2
if uint32(F)<=uint32(ct){goto bK
}
fa=int32(*_u8(a,uint32(ct+ad)))
fb=int32(*_u8(a,uint32(f+1)))
S=fa|fb<<8
T=3
goto i
J:cr=x+1
if!(uint32(F)<=uint32(cr)){e9=int32(*_u8(a,uint32(cr+ad)))
S=e9
T=2
goto i
}
cs=0
*_i32(a,uint32(q))=cs
r=cs
goto c
bK:cu=0
*_i32(a,uint32(q))=cu
r=cu
goto c
bJ:cw=0
*_i32(a,uint32(q))=cw
r=cw
goto c
M:cy=0
*_i32(a,uint32(q))=cy
r=cy
goto c
N:cz=0
*_i32(a,uint32(q))=cz
r=cz
goto c
O:cA=0
*_i32(a,uint32(q))=cA
r=cA
goto c
P:cB=0
*_i32(a,uint32(q))=cB
r=cB
goto c
Q:cC=0
*_i32(a,uint32(q))=cC
r=cC
goto c
R:fo= *_i32(a,uint32(aq)+40)
if uint64(base.I64_extend_i32_u(F-fo))<uint64(cY){cD=0
cE=0
goto T
}
goto S
G:fs= *_i32(a,uint32(l0)+168)
ft= *_i32(a,uint32(l0)+172)
Fn22991(m,l1,fs,ft,0,-1)
a=m.M
fu=m.ExcPending
if fu!=0{goto b
}
goto a
goto a
}
func Fn23999(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,aa,ab,ac,b,B,q,c,ad,ae,af,ag,ah,ai,r,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,C,D,at,au,l,h,s int32
var E,av,n,aw,ax,F,G,H,I,ay,az,g,i,aA,aB,t int32
var o,u,aC,j,aD,J,aE,aF,K,f,aG,L,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,N,aT,aU,aV,O,aW,aX,aY int32
var aZ,a0,e,P,Q,a1,a2,R,S,k,a3,T,a4,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,U,V,W,X int32
var v,w,x,d,y,bk,Y,bl,z,bm,bn,bo,bp,bq,A int32
var br,bs,bt,bu,bv,Z int64
_,_,_,_,_=aM,aO,a9,bb,bp
p=0
aa=m.G0
ab=m.G4
if aa-ab<65536{goto i
}
ac=m.G0
b=ac-192
m.G0=b
*_i32(a,uint32(b)+188)=0
B=l0+l1<<2
q= *_i32(a,uint32(B)+32)
if q!=0{goto j
}
c= *_i32(a,uint32(l0))
switch l1{case 0,1:goto k
case 2,3:goto l
case 4,5:goto m
default:case 7:goto n
case 9:goto o
case 11:goto p
}
bu= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+16)=bu
aY= *_i32(a,uint32(l1<<2)+uint32(_consts[119]))
aZ=Fn22877(m,aY,b+16)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
e=aZ
b:P=B+32
if e!=0{goto q
}
v=7
r:w= *_i32(a,uint32(P))
*_i32(a,uint32(l2))=w
if w==0{A=v
goto e
}
x=v
d=w
s:y= *_i32(a,uint32(d))
bv= *_i64(a,uint32(d)+136)
if 0<bv{goto t
}
u:Y=Fn22911(m,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
z=0
*_i32(a,uint32(d)+36)=z
bm=1
*_u8(a,uint32(d)+151)=uint8(bm)
Z=0
*_i64(a,uint32(d)+40)=Z
bn=65282
*_u16(a,uint32(d)+148)=uint16(bn)
*_i64(a,uint32(d)+28)= -4294967295
*_i64(a,uint32(d)+64)=Z
*_i32(a,uint32(d)+48)=z
if Y==z{goto v
}
f:bp=Fn22912(m,y,Y)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
A=x
e:m.G0=b+192
return A
i:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(l2))=q
x=p
d=q
goto s
o:aV= *_i32(a,uint32(c)+40)
bt= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+180)=bt
if aV!=0{goto w
}
O=9844351
x: *_i32(a,uint32(b)+176)=O
aW=Fn22877(m,9335290,b+176)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=aW
goto b
n:aS= *_i32(a,uint32(c)+40)
bs= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+160)=bs
if aS!=0{goto y
}
N=9844351
z: *_i32(a,uint32(b)+168)=N
aT=Fn22877(m,9519656,b+160)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
e=aT
goto b
m:as= *_i32(a,uint32(c)+16)
if as<0{goto A
}
C=1
*_i32(a,uint32(b)+152)=C
*_i32(a,uint32(b)+148)=9844351
*_i32(a,uint32(b)+144)=0
D=Fn23994(m,b+188,9092000,b+144)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+188)
if au!=0{g=D
i=C
goto c
}
l=1
h=D
B:s= *_i32(a,uint32(c)+16)
E=base.B2i32(l<=s)
if s<l{g=h
i=E
goto c
}
av= *_i32(a,uint32(c)+36)
n=l-1
C:if av==0{goto g
}
aw= *_i32(a,uint32(c)+24)
ax=int32(*_u8(a,uint32(aw+n)))
if ax!=0{goto g
}
F=n+1
if F<s{n=F
goto C
}
g=h
i=0
c:aA= *_i32(a,uint32(c)+64)
if aA==0{f=g
goto d
}
aB= *_i32(a,uint32(c)+36)
if aB|i!=0{f=g
goto d
}
t=0
o=g
D:u= *_i32(a,uint32(c)+16)
if u<=t{f=o
goto d
}
aC= *_i32(a,uint32(c)+24)
j=t
E:aD=int32(*_u8(a,uint32(j+aC)))
if aD==0{goto F
}
K=j+1
if K<u{j=K
goto E
}
f=o
d:br= *_i64(a,uint32(c)+8)
*_i32(a,uint32(b)+104)=f
*_i64(a,uint32(b)+96)=br
aG= *_i32(a,uint32(l1<<2)+uint32(_consts[119]))
L=Fn23994(m,b+188,aG,b+96)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if f==0{e=L
goto b
}
aI= *(*int32)(unsafe.Add(a,_consts[120]))
if aI!=0{goto G
}
H:aQ= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[aQ].(func(*base.Module,int32))(m,f)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e=L
goto b
l:am= *_i32(a,uint32(c)+72)
an= *_i32(a,uint32(c)+48)
ao= *_i32(a,uint32(c)+52)
*_i32(a,uint32(b)+88)=ao
*_i32(a,uint32(b)+84)=an
*_i32(a,uint32(b)+80)=am
ap= *_i32(a,uint32(l1<<2)+uint32(_consts[119]))
aq=Fn22877(m,ap,b+80)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e=aq
goto b
k:ah= *_i32(a,uint32(c)+72)
ai= *_i32(a,uint32(c)+48)
r= *_i32(a,uint32(c)+52)
*_i32(a,uint32(b- -64))=r
*_i32(a,uint32(b)+60)=r
*_i32(a,uint32(b)+56)=r
*_i32(a,uint32(b)+52)=ai
*_i32(a,uint32(b)+48)=ah
aj= *_i32(a,uint32(l1<<2)+uint32(_consts[119]))
ak=Fn22877(m,aj,b+48)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=ak
goto b
p:ad= *_i32(a,uint32(c)+72)
ae= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+36)=ae
*_i32(a,uint32(b)+32)=ad
af=Fn22877(m,9198446,b+32)
a=m.M
ag=m.ExcPending
if ag==0{e=af
goto b
}
a:return 0
A:g=p
i=p
goto c
I:g=I
i=E
goto c
g:G=n+2
*_i32(a,uint32(b)+136)=G
*_i32(a,uint32(b)+128)=h
if h!=0{goto J
}
H=9844351
K: *_i32(a,uint32(b)+132)=H
I=Fn23994(m,b+188,9092000,b+128)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+188)
if az==0{l=G
h=I
goto B
}
goto I
J:H=9510910
goto K
F: *_i32(a,uint32(b)+112)=o
*_i32(a,uint32(b)+116)=j+u+2
J=Fn23994(m,b+188,9092016,b+112)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+188)
if aF==0{t=j+1
o=J
goto D
}
f=J
goto d
G:aJ= *(*int32)(unsafe.Add(a,_consts[122]))
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=28166848
aN= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=aN-aK
aO=28166884
aP= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=aP-1
goto H
y:N=9335480
goto z
w:O=8747568
goto x
q:Q= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(Q)+108)
*_i32(a,uint32(Q)+108)=a1+1
a2= *_i32(a,uint32(c))
if 3<uint32(l1){goto L
}
R=129
M:S=0
k=Fn22900(m,a2,e,-1,R,S,P,S)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
T= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(T)+108)
*_i32(a,uint32(T)+108)=a4-1
a5= *(*int32)(unsafe.Add(a,_consts[120]))
if a5!=0{goto N
}
O:bd= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[bd].(func(*base.Module,int32))(m,e)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if l3==0{goto h
}
if k==0{goto h
}
bf= *_i32(a,uint32(c))
bg=Fn22924(m,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b))=bg
bi=Fn22877(m,8635152,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l3))=bi
h:U=11
if uint32(l1)<uint32(U){goto P
}
V=k
Q:if k==1{goto R
}
W=k
S:if 3<uint32(l1){goto T
}
X=k
U:v=X
goto r
L:R=133
goto M
N:a6= *(*int32)(unsafe.Add(a,_consts[122]))
a7=m.T0[a6].(func(*base.Module,int32)int32)(m,e)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=28166848
ba= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=ba-a7
bb=28166884
bc= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=bc-1
goto O
P:V=U
goto Q
R:W=V
goto S
T:X=W
goto U
t:Fn22910(m,y,d)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto u
v:bo=int32(*_u8(a,uint32(y)+87))
if bo==0{A=x
goto e
}
goto f
goto f
}
func Fn24029(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var p,aZ,b,c,aj,a0,a1,ak,a2,a3,w,g,a4,a5,K,j int32
var a6,al,am,an,a7,ao,ap,a8,n,aq,a9,ar,as,at,ba,bb int32
var bc,au,bd,be,bf,bg,bh,av,bi,bj,bk,bl,bm,e,q,r int32
var bn,bo,bp,x,bq,y,br,bs,aw,bt,bu,bv,k,bw,ax,z int32
var bx,ay,A,az,f,L,N,aA,aB,by,bz,bA,bB,B,C,bC int32
var bD,aC,bE,bF,bG,s,O,P,bH,aD,bI,aE,bJ,bK,bL,bM int32
var bN,bO,bP,bQ,bR,bS,bT,D,Q,bU,l,aF,R,aG,S,bV int32
var aH,aI,T,bW,bX,U,bY,V,d,bZ,b0,b1,t,u,W,E int32
var b2,X,Y,b3,b4,aJ,aK,o,Z,F,aL,b5,aM,aN,b6,b7 int32
var b8,aO,G,aP,aQ,aa,ab,aR,b9,ac,aS,ad,i,ca,cb,cc int32
var cd,ce,cf,cg,ch,aT,ae,H,I,ci,aU,aV,af,cj,ag,ah int32
var aW,ck,cl,J,aX,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var v,h,ai,aY,cw,cx,cy,cz int64
_,_=cq,cs
p=0
aZ=m.G0
b=aZ-32
m.G0=b
c= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+16)=p
*_i64(a,uint32(b)+8)=0
aj=Fn24021(m,l0,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aj!=0{goto r
}
a1= *_i32(a,uint32(l0)+4)
ak=Fn24022(m,a1,0,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+24)=0
if ak!=0{ag=p
ah=ak
goto e
}
a3= *_i32(a,uint32(c)+16)
if a3<=0{goto s
}
w=p
t:g=0
*_i32(a,uint32(b)+28)=g
a4= *_i32(a,uint32(c)+24)
a5=int32(*_u8(a,uint32(a4+w)))
if a5==g{goto u
}
l=g
aF=g
v:R= *_i32(a,uint32(b)+12)
aG=R+9
S= *_i32(a,uint32(b)+16)
if uint32(aG)<=uint32(S){goto w
}
if S!=0{goto x
}
aH=64
y:v=base.I64_extend_i32_s(aH)
z:if uint64(v)<uint64(base.I64_extend_i32_u(aG)){v=v<<1
goto z
}
aI=7
T= *_i32(a,uint32(b)+8)
bW=Fn22857(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!=0{H=T
I=aI
goto h
}
U=Fn22861(m,T,v)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if U==0{H=T
I=aI
goto h
}
*_i32(a,uint32(b)+8)=U
*_u32(a,uint32(b)+16)=uint32(v)
V=U
A:d=V+R
if uint32(l)<=127{goto B
}
if uint32(l)<=16383{goto C
}
h=base.I64_extend_i32_s(l)
if uint64(h)<=72057594037927935{goto D
}
*_u8(a,uint32(d)+8)=uint8(h)
ad=base.I32_wrap_i64(h)
i=128
ca=int32(uint32(ad)>>8)|i
*_u8(a,uint32(d)+7)=uint8(ca)
cb=int32(uint32(ad)>>15)|i
*_u8(a,uint32(d)+6)=uint8(cb)
cc=int32(uint32(ad)>>22)|i
*_u8(a,uint32(d)+5)=uint8(cc)
cd=base.I32_wrap_i64(int64(uint64(h)>>29))|i
*_u8(a,uint32(d)+4)=uint8(cd)
ce=base.I32_wrap_i64(int64(uint64(h)>>36))|i
*_u8(a,uint32(d)+3)=uint8(ce)
cf=base.I32_wrap_i64(int64(uint64(h)>>43))|i
*_u8(a,uint32(d)+2)=uint8(cf)
cg=base.I32_wrap_i64(int64(uint64(h)>>50))|i
*_u8(a,uint32(d)+1)=uint8(cg)
ch=base.I32_wrap_i64(int64(uint64(h)>>57))|i
*_u8(a,uint32(d))=uint8(ch)
aT=9
E:ae=aT
i: *_i32(a,uint32(b)+12)=ae+R
H=V
I=aF
h:ci= *_i32(a,uint32(l0)+24)
aU= *_i32(a,uint32(b)+24)
aV=ci+aU<<3
cw= *_i64(a,uint32(aV))
cx=int64(*_i32(a,uint32(b)+28))
*_i64(a,uint32(aV))=cw+cx
af=aU+1
*_i32(a,uint32(b)+24)=af
if I!=0{ag=H
ah=I
goto e
}
cj= *_i32(a,uint32(c)+16)
if af<cj{w=af
goto t
}
aW=H
F:cz= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=cz+1
ck=Fn24025(m,l0,l2,b+8)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
J=aW
aX=ck
G:if J!=0{goto H
}
I:m.G0=b+32
return aX
e:cy= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=cy+1
J=ag
aX=ah
goto G
a:return 0
r: *_i32(a,uint32(b)+24)=0
ag=p
ah=aj
goto e
s:aW=p
goto F
u:K= *_i32(a,uint32(l1+w<<2+8))
j= *_i32(a,uint32(l0)+28)
if j==0{goto J
}
a6=int32(*_u16(a,uint32(K)+16))
al=1025
if a6&al!=al{e=K
q=g
r=g
goto f
}
am= *_i32(a,uint32(j)+120)
if am==0{goto j
}
an=w+1
a7=int32(*_u16(a,uint32(j)+144))
if uint32(a7)<=uint32(an){goto j
}
n=am+an*40
K:aq=int32(*_u16(a,uint32(n)+16))
if aq&8192!=0{goto L
}
M:ar= *_i32(a,uint32(j))
as= *_i32(a,uint32(j)+36)
if as==0{goto N
}
O:bb=Fn22912(m,ar,as)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
au=bb
P: *_i32(a,uint32(j)+36)=au
bd= *_i32(a,uint32(c)+36)
if bd!=0{goto Q
}
be= *_i32(a,uint32(c)+64)
if be==0{goto R
}
bf= *_i32(a,uint32(l0)+28)
bg= *_i32(a,uint32(b)+24)
bh= *_i32(a,uint32(c)+16)
av=bg+bh+1
bi=Fn22923(m,bf,av)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l0)+28)
bl=Fn23017(m,bk,av)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e=n
q=bl
r=bi
f:bn= *_i32(a,uint32(c)+64)
if bn==0{f=e
L=q
N=r
goto g
}
bo=Fn23991(m,c,e)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{f=e
L=q
N=r
goto g
}
x=Fn22979(m,e)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
y=int32(*_u16(a,uint32(e)+16))
if y&2==0{goto k
}
br=int32(*_u8(a,uint32(e)+18))
if br!=1{goto k
}
bs= *_i32(a,uint32(e)+12)
k=bs
b:bw=int32(*_u8(a,uint32(x)+16))
if bw==0{A=16
goto l
}
ax=20
if k==17{Q=ax
goto m
}
z=17
S:bx=int32(*_u8(a,uint32(z+x)))
if bx==0{A=z
goto l
}
ay=z+1
if ay!=k{z=ay
goto S
}
Q=ax
m:bU= *_i32(a,uint32(b)+28)
l=bU
aF=Q
goto v
c: *_i64(a,uint32(c)+100)=0
Q=D
goto m
n:bH= *_i32(a,uint32(c)+76)
if bH==0{goto T
}
U:aE= *_i32(a,uint32(c)+84)
if aE!=0{goto V
}
bN= *_i32(a,uint32(c)+76)
bO= *_i32(a,uint32(c)+100)
bP= *_i32(a,uint32(c)+104)
bQ= *_i32(a,uint32(c)+80)
bR= *_i32(a,uint32(bQ)+12)
bS=m.T0[bR].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bN,b+20,4,O,P,bO,bP,15693)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
D=bS
goto c
g:aA=int32(*_u16(a,uint32(f)+16))
aB=514
if aA&aB!=aB{goto o
}
by=int32(*_u8(a,uint32(f)+18))
if by!=1{goto o
}
bz= *_i32(a,uint32(f)+8)
B=bz
p:C=int32(*_u16(a,uint32(f)+16))
if C&2==0{goto q
}
bC=int32(*_u8(a,uint32(f)+18))
if bC!=1{goto q
}
bD= *_i32(a,uint32(f)+12)
s=bD
d: *_i32(a,uint32(c)+104)=L
*_i32(a,uint32(c)+100)=N
if B!=0{O=B
P=s
goto n
}
D=0
goto c
J:e=K
q=g
r=g
goto f
j:ao= *_i32(a,uint32(j))
ap=25
*_i32(a,uint32(ao)+64)=ap
Fn22921(m,ao,ap)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
n=24564760
goto K
L:a9=aq&40959|16384
*_u16(a,uint32(n)+16)=uint16(a9)
goto M
N:at=0
ba=int32(*_u8(a,uint32(ar)+87))
if ba==at{au=at
goto P
}
goto O
Q:e=n
q=g
r=0
goto f
R:f=n
L=g
N=0
goto g
k:if y&16!=0{goto W
}
if y&1!=0{k=0
goto b
}
bu=Fn22983(m,e,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
k=bu
goto b
W:aw= *_i32(a,uint32(e)+12)
if y&1024==0{k=aw
goto b
}
bt= *_i32(a,uint32(e))
k=bt+aw
goto b
l:az=16
*_i32(a,uint32(c)+100)=x+az
*_i32(a,uint32(c)+104)=A-az
O=A+x+1
P=k+(A^ -1)
goto n
o:if aA&1!=0{B=0
goto p
}
bA=Fn22866(m,f,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
B=bA
goto p
q:if C&16!=0{goto X
}
if C&1!=0{s=0
goto d
}
bF=Fn22983(m,f,1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
s=bF
goto d
X:aC= *_i32(a,uint32(f)+12)
if C&1024==0{s=aC
goto d
}
bE= *_i32(a,uint32(f))
s=bE+aC
goto d
T:aD=Fn24023(m,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if aD!=0{D=aD
goto c
}
goto U
V:bJ= *_i32(a,uint32(c)+76)
bK= *_i32(a,uint32(aE)+8)
bL=m.T0[bK].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bJ,b+20,4,O,P,15693)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
D=bL
goto c
w:bV= *_i32(a,uint32(b)+8)
V=bV
goto A
x:aH=S
goto y
B: *_u8(a,uint32(d))=uint8(l)
ae=1
goto i
C:bZ=l&127
*_u8(a,uint32(d)+1)=uint8(bZ)
b0=int32(uint32(l)>>7)|128
*_u8(a,uint32(d))=uint8(b0)
ae=2
goto i
D:b1=m.G0
t=b1-16
ai=h
u=1
W=t+3
E=0
Y:b2=base.I32_wrap_i64(ai)|128
*_u8(a,uint32(E+(t+6)))=uint8(b2)
X=1
Y=E+X
aY=int64(uint64(ai)>>7)
if aY!=0{ai=aY
u=u+X
W=W+X
E=Y
goto Y
}
b3=int32(*_u8(a,uint32(t)+6))
b4=b3&127
*_u8(a,uint32(t)+6)=uint8(b4)
aJ=u&3
aK=0
if 4<=uint32(u){goto Z
}
aP=E
aQ=aK
aa:aa=d+aQ
ab=t+6+aP
aR=aJ
ab:b9=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(aa))=uint8(b9)
ac=1
aS=aR-ac
if aS!=0{aa=aa+ac
ab=ab-ac
aR=aS
goto ab
}
ac:aT=Y
goto E
Z:o=W
Z=aK
ad:F=d+Z
aL=3
b5=int32(*_u8(a,uint32(o+aL)))
*_u8(a,uint32(F))=uint8(b5)
aM=1
aN=2
b6=int32(*_u8(a,uint32(o+aN)))
*_u8(a,uint32(F+aM))=uint8(b6)
b7=int32(*_u8(a,uint32(o+aM)))
*_u8(a,uint32(F+aN))=uint8(b7)
b8=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(F+aL))=uint8(b8)
aO=4
G=Z+aO
if u&-4!=G{o=o-aO
Z=G
goto ad
}
if aJ==0{goto ac
}
aP=G^ -1+Y
aQ=G
goto aa
H:cm= *(*int32)(unsafe.Add(a,_consts[120]))
if cm!=0{goto ae
}
af:cu= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[cu].(func(*base.Module,int32))(m,J)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto I
ae:cn= *(*int32)(unsafe.Add(a,_consts[122]))
co=m.T0[cn].(func(*base.Module,int32)int32)(m,J)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq=28166848
cr= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=cr-co
cs=28166884
ct= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=ct-1
goto af
}
func Fn24200(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aI,aJ,Y,aK,i,Z,aL,aM,f,aa,aN,aO,ab,ac,aP,ad int32
var ae,aQ,af,j,ag,ah,k,aR,aS,b,aT,ai,B,l,aj,n int32
var C,ak,o,D,p,E,al,aU,am,F,an,ao,G,aV,q,H int32
var ap,aW,aX,r,I,aq,ar,aY,aZ,s,J,as,a0,a1,a2,a3 int32
var at,K,t,u,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,au int32
var bf,bg,bh,c,bi,av,L,aw,g,v,N,ax,w,O,P,x int32
var ay,bj,az,Q,aA,aB,R,bk,S,h,y,T,aC,z,U,V int32
var A,aD,bl,aE,W,aF,aG,X,bm,d,e int32
var aH int64
_,_=a8,ba
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto q
}
Y=0
aK=m.G0
i=aK-16
m.G0=i
if l2!=6{f=Y
goto d
}
Z= *_i32(a,uint32(l3)+4)
aL=Fn37997(m,Z)
a=m.M
if aL!=4{f=Y
goto d
}
aM= *_i32(a,uint32(Z))
f=base.B2i32(aM==1886217588)
d:if l2==5{goto e
}
if f!=0{goto e
}
aa=0
aN=Fn22877(m,8536975,aa)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(l5))=aN
d=aa
e=1
b: *_i32(a,uint32(l4))=d
m.G0=i+16
return e
q:base.Wasm_trap_unreachable()
for{}
e:if f!=0{goto r
}
ab=4
s:ac= *_i32(a,uint32(l3+ab))
aP=Fn37997(m,ac)
a=m.M
if f!=0{goto t
}
ad=12
u:ae= *_i32(a,uint32(l3+ad))
aQ=Fn37997(m,ae)
a=m.M
af=0
j=7
if f!=0{goto v
}
ag=16
w:ah= *_i32(a,uint32(l3+ag))
k=Fn37997(m,ah)
a=m.M
aR=Fn22857(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{d=af
e=j
goto b
}
b=Fn22859(m,base.I64_extend_i32_s(k)+1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if b==0{d=af
e=j
goto b
}
if k!=0{goto x
}
y:ai=1
B=aP+ai
l=aQ+ai
aj=0
*_u8(a,uint32(b+k))=uint8(aj)
n=int32(*_u8(a,uint32(b)))
switch n-34{case 0,5:goto f
case 1,2,3,4:goto g
default:}
switch n-91{case 0,5:goto f
default:}
g:q=aj
z:H=int32(*_u8(a,uint32(q+b)))
ap=int32(*_u8(a,uint32(q)+uint32(_consts[125])))
if H==ap{goto A
}
aW=int32(*_u8(a,uint32(H)+uint32(_consts[126])))
aX=int32(*_u8(a,uint32(ap)+uint32(_consts[126])))
if aW==aX{goto h
}
r=0
B:I=int32(*_u8(a,uint32(r+b)))
aq=int32(*_u8(a,uint32(r)+uint32(_consts[127])))
if I==aq{goto C
}
aY=int32(*_u8(a,uint32(I)+uint32(_consts[126])))
aZ=int32(*_u8(a,uint32(aq)+uint32(_consts[126])))
if aY==aZ{goto i
}
s=0
D:J=int32(*_u8(a,uint32(s+b)))
as=int32(*_u8(a,uint32(s)+uint32(_consts[128])))
if J==as{goto E
}
a0=int32(*_u8(a,uint32(J)+uint32(_consts[126])))
a1=int32(*_u8(a,uint32(as)+uint32(_consts[126])))
if a0!=a1{goto F
}
G:s=s+1
goto D
a:return 0
r:ab=12
goto s
t:ad=16
goto u
v:ag=20
goto w
x:base.MemoryCopy(m,b,ah,k)
goto y
f:C=0
ak=int32(*_u8(a,uint32(b)+1))
if ak==C{G=C
goto j
}
if n==91{goto H
}
o=n
I:D=1
p=C
E=ak
J:al=D+1
if o!=E&255{goto K
}
aU=int32(*_u8(a,uint32(b+al)))
if aU!=o{G=p
goto j
}
am=o
F=D+2
L: *_u8(a,uint32(b+p))=uint8(am)
an=p+1
ao=int32(*_u8(a,uint32(F+b)))
if ao!=0{D=F
p=an
E=ao
goto J
}
G=an
j:aV=0
*_u8(a,uint32(b+G))=uint8(aV)
goto g
H:o=93
goto I
K:am=E
F=al
goto L
c:u=0
a4= *(*int32)(unsafe.Add(a,_consts[120]))
if a4!=0{goto M
}
N:bc= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[bc].(func(*base.Module,int32))(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if K==0{goto O
}
be= *_i32(a,uint32(t<<2)+uint32(_consts[129]))
au=Fn23075(m,l0,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if au!=0{goto P
}
bg=Fn22857(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{d=u
e=j
goto b
}
aH=base.I64_extend_i32_u(B)+base.I64_extend_i32_u(l)+36
c=Fn22859(m,aH)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if c==0{d=u
e=j
goto b
}
av=base.I32_wrap_i64(aH)
if av!=0{goto Q
}
R: *_i32(a,uint32(c)+28)=t
*_i32(a,uint32(c)+24)=l1
*_i32(a,uint32(c)+20)=l0
L=c+36
aw=L+l
*_i32(a,uint32(c)+16)=aw
*_i32(a,uint32(c)+12)=L
if l!=0{goto S
}
T:if B!=0{goto U
}
V:g= *_i32(a,uint32(c)+12)
v=int32(*_u8(a,uint32(g)))
switch v-34{case 0,5:goto k
case 1,2,3,4:goto l
default:}
switch v-91{case 0,5:goto k
default:}
l:S=0
h= *_i32(a,uint32(c)+16)
y=int32(*_u8(a,uint32(h)))
switch y-34{case 0,5:goto m
case 1,2,3,4:d=c
e=S
goto b
default:}
switch y-91{case 0,5:goto m
default:d=c
e=S
goto b
}
W:K=at
t=0
goto c
n:goto W
h:q=q+1
goto z
A:if H!=0{goto h
}
at=1
goto n
i:r=r+1
goto B
C:if I!=0{goto i
}
ar=1
K=ar
t=ar
goto c
F: *_i32(a,uint32(i))=b
a2=Fn22877(m,9236475,i)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l5))=a2
at=0
goto n
E:if J!=0{goto G
}
K=1
t=2
goto c
M:a5= *(*int32)(unsafe.Add(a,_consts[122]))
a6=m.T0[a5].(func(*base.Module,int32)int32)(m,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=28166848
a9= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=a9-a6
ba=28166884
bb= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=bb-1
goto N
O:d=u
e=1
goto b
P:d=u
e=au
goto b
Q:base.MemoryFill(m,c,int32(0),av)
goto R
S:base.MemoryCopy(m,L,ae,l)
goto T
U:base.MemoryCopy(m,aw,ac,B)
goto V
k:N=0
ax=int32(*_u8(a,uint32(g)+1))
if ax==N{R=N
goto o
}
if v==91{goto X
}
w=v
Y:O=ax
P=1
x=N
Z:ay=P+1
if w!=O&255{goto aa
}
bj=int32(*_u8(a,uint32(g+ay)))
if bj!=w{R=x
goto o
}
az=w
Q=P+2
ab: *_u8(a,uint32(g+x))=uint8(az)
aA=x+1
aB=int32(*_u8(a,uint32(g+Q)))
if aB!=0{O=aB
P=Q
x=aA
goto Z
}
R=aA
o:bk=0
*_u8(a,uint32(g+R))=uint8(bk)
goto l
X:w=93
goto Y
aa:az=O
Q=ay
goto ab
m:T=0
aC=int32(*_u8(a,uint32(h)+1))
if aC==T{X=T
goto p
}
if y==91{goto ac
}
z=y
ad:U=aC
V=1
A=T
ae:aD=V+1
if z!=U&255{goto af
}
bl=int32(*_u8(a,uint32(aD+h)))
if bl!=z{X=A
goto p
}
aE=z
W=V+2
ag: *_u8(a,uint32(h+A))=uint8(aE)
aF=A+1
aG=int32(*_u8(a,uint32(W+h)))
if aG!=0{U=aG
V=W
A=aF
goto ae
}
X=aF
p:bm=0
*_u8(a,uint32(h+X))=uint8(bm)
d=c
e=S
goto b
ac:z=93
goto ad
af:aE=U
W=aD
goto ag
}
func Fn24251(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,E,F,c,G,q,H,I,d,J,K,L,r,N,O,P int32
var Q,R,g,s,S,T,e,b,h,U,t,V,i,W,X,Y int32
var u,Z,v,j,k,aa,ab,w,x,l,ac,ad,n,y,z,ae int32
var af,ag,ah,ai,aj,A,ak,al,am,an,ao,o,f,ap int32
var p,B,aq,ar,C int64
D=m.G0
E=m.G4
if D-E<65536{goto h
}
F=m.G0
m.G0=F-32
c=l1
i:p= *_i64(a,uint32(c)+8)
if p==1{goto d
}
G= *_i32(a,uint32(c))
if G!=0{goto d
}
q= *_i32(a,uint32(l0)+96)
H=Fn23021(m,q,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto e
}
d= *_i32(a,uint32(q)+100)
J=int32(*_u8(a,uint32(d)+17))
if J&144!=0{goto j
}
L=4
*_u16(a,uint32(d)+16)=uint16(L)
*_i64(a,uint32(d))=p
e:r=0
N= *_i32(a,uint32(l0)+96)
O=Fn22901(m,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=100{e=r
goto f
}
Q= *_i32(a,uint32(l0)+96)
B=Fn22902(m,Q,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if l1!=0{goto k
}
l:S=Fn24230(m,l0,B,0,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=S
f:b= *_i32(a,uint32(l0)+96)
if b==0{goto g
}
h= *_i32(a,uint32(b))
ar= *_i64(a,uint32(b)+136)
if 0<ar{goto m
}
n:t=Fn22911(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=0
*_i32(a,uint32(b)+36)=i
W=1
*_u8(a,uint32(b)+151)=uint8(W)
C=0
*_i64(a,uint32(b)+40)=C
X=65282
*_u16(a,uint32(b)+148)=uint16(X)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=C
*_i32(a,uint32(b)+48)=i
if t==i{goto o
}
p:u=Fn22912(m,h,t)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if u!=0{o=u
goto b
}
g:if e!=0{o=e
goto b
}
v= *_i32(a,uint32(c))
if v!=0{c=v
goto i
}
f=267
c:ap=m.G0
m.G0=ap+32
return f
h:base.Wasm_trap_unreachable()
for{}
b:f=o
goto c
d:j=int32(*_u8(a,uint32(l0)+23))
k= *_i32(a,uint32(l1)+24)
aa=int32(*_u8(a,uint32(k)+2))
ab=int32(*_u8(a,uint32(k)+3))
w=j*(aa<<8|ab+(l2^ -1))
if w!=0{goto q
}
r:l= *_i32(a,uint32(l1)+24)
ac=int32(*_u8(a,uint32(l)+3))
ad=int32(*_u8(a,uint32(l)+2))
n=8
y=1
z=ac|ad<<(uint(n)%32)-y
ae=z<<(uint(n)%32)|int32(uint32(z&65280)>>(uint(n)%32))
*_u16(a,uint32(l)+2)=uint16(ae)
*_i32(a,uint32(l1)+20)=y
af= *_i32(a,uint32(l1))
if af==0{goto s
}
ag= *_i32(a,uint32(l0)+16)
ah=int32(*_u8(a,uint32(l0)+23))
ai=base.I32_div_s(ag-4,ah)
aj=base.I32_div_s(ai,int32(3))
A= *_i32(a,uint32(l1)+24)
ak=int32(*_u8(a,uint32(A)+2))
al=int32(*_u8(a,uint32(A)+3))
if ak<<8|al<aj{goto t
}
ao=Fn24259(m,l0,l1)
a=m.M
o=ao
goto b
a:return 0
j:Fn22916(m,d,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto e
k:g=l1
u:aq= *_i64(a,uint32(g)+8)
if aq==B{e=r
goto f
}
s= *_i32(a,uint32(g))
if s!=0{g=s
goto u
}
goto l
m:Fn22910(m,h,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto n
o:Y=int32(*_u8(a,uint32(h)+87))
if Y==0{goto g
}
goto p
q:x=k+l2*j+4
base.MemoryCopy(m,x,x+j,w)
goto r
s:f=0
goto c
t:am=Fn24252(m,l0,l1,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f=am
goto c
}
func Fn24252(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,e,i,I,J,s,K,d,j,t,L,N,u,v,O,P int32
var Q,k,w,R,S,f,T,U,V,W,X,Y,b,l,Z,x int32
var aa,n,ab,ac,ad,y,ae,z,af,ag,g,ah,ai,aj,ak,al int32
var am,c,o,an,A,ao,p,ap,aq,ar,B,as,at,q,C,au int32
var av,aw,h int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,D,aG,E,F,aH,G,H int64
_,_,_=L,X,al
r=0
e= *_i32(a,uint32(l1))
if e==r{goto h
}
i= *_i32(a,uint32(e)+24)
I=int32(*_u8(a,uint32(i)+2))
J=int32(*_u8(a,uint32(i)+3))
s=I<<8|J
if s!=0{goto i
}
j:L=Fn24232(m,l0,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return 267
c: *_i32(a,uint32(l1))=0
v=Fn24251(m,l0,e,u,l2+1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn24232(m,l0,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if v!=0{goto k
}
k=P
l:if k!=0{h=k
goto b
}
D= *_i64(a,uint32(l1)+8)
w= *_i32(a,uint32(l0)+80)
R=Fn23021(m,w,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto d
}
f= *_i32(a,uint32(w)+100)
T=int32(*_u8(a,uint32(f)+17))
if T&144!=0{goto m
}
V=4
*_u16(a,uint32(f)+16)=uint16(V)
*_i64(a,uint32(f))=D
d:W= *_i32(a,uint32(l0)+80)
X=Fn22901(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b= *_i32(a,uint32(l0)+80)
if b==0{goto e
}
l= *_i32(a,uint32(b))
aG= *_i64(a,uint32(b)+136)
if 0<aG{goto n
}
o:x=Fn22911(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
n=0
*_i32(a,uint32(b)+36)=n
ab=1
*_u8(a,uint32(b)+151)=uint8(ab)
E=0
*_i64(a,uint32(b)+40)=E
ac=65282
*_u16(a,uint32(b)+148)=uint16(ac)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=E
*_i32(a,uint32(b)+48)=n
if x==n{goto p
}
q:y=Fn22912(m,l,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if y!=0{h=y
goto b
}
e:F= *_i64(a,uint32(l1)+8)
z= *_i32(a,uint32(l0)+104)
af=Fn23021(m,z,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto f
}
g= *_i32(a,uint32(z)+100)
ah=int32(*_u8(a,uint32(g)+17))
if ah&144!=0{goto r
}
aj=4
*_u16(a,uint32(g)+16)=uint16(aj)
*_i64(a,uint32(g))=F
f:ak= *_i32(a,uint32(l0)+104)
al=Fn22901(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c= *_i32(a,uint32(l0)+104)
if c==0{goto g
}
o= *_i32(a,uint32(c))
aH= *_i64(a,uint32(c)+136)
if 0<aH{goto s
}
t:A=Fn22911(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
p=0
*_i32(a,uint32(c)+36)=p
ap=1
*_u8(a,uint32(c)+151)=uint8(ap)
G=0
*_i64(a,uint32(c)+40)=G
aq=65282
*_u16(a,uint32(c)+148)=uint16(aq)
*_i64(a,uint32(c)+28)= -4294967295
*_i64(a,uint32(c)+64)=G
*_i32(a,uint32(c)+48)=p
if A==p{goto u
}
v:B=Fn22912(m,o,A)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if B!=0{h=B
goto b
}
g:H= *_i64(a,uint32(l1)+8)
if H!=0{goto w
}
x: *_i64(a,uint32(l1)+8)=base.I64_extend_i32_s(l2)
av= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=l1
*_i32(a,uint32(l1)+28)=av
aw= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=aw+1
h=0
b:return h
h:u= -1
goto c
i:ax= *_i64(a,uint32(l1)+8)
K=int32(*_u8(a,uint32(l0)+23))
d=i
j=r
y:ay=int64(*_u8(a,uint32(d+11)))
az=int64(*_u8(a,uint32(d+5)))
aA=int64(*_u8(a,uint32(d+4)))
aB=int64(*_u8(a,uint32(d+6)))
aC=int64(*_u8(a,uint32(d+7)))
aD=int64(*_u8(a,uint32(d+8)))
aE=int64(*_u8(a,uint32(d+9)))
aF=int64(*_u8(a,uint32(d+10)))
if ay+(az<<48|aA<<56|aB<<40|aC<<32|aD<<24|aE<<16|aF<<8)==ax{u=j
goto c
}
t=j+1
if s!=t{d=d+K
j=t
goto y
}
goto j
a:return 0
k:k=v
goto l
m:Fn22916(m,f,D)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto d
n:Fn22910(m,l,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto o
p:ad=int32(*_u8(a,uint32(l)+87))
if ad==0{goto e
}
goto q
r:Fn22916(m,g,F)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto f
s:Fn22910(m,o,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto t
u:ar=int32(*_u8(a,uint32(o)+87))
if ar==0{goto g
}
goto v
w:at=base.I32_rem_u_s(base.I32_wrap_i64(H),int32(97))
q=l0+at<<2+112
z:C= *_i32(a,uint32(q))
if l1!=C{q=C+28
goto z
}
au= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(q))=au
goto x
}
func Fn25378(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var as,at,au,b,g,A,e,B,c,C,av,aw,D,ax,ay,E int32
var az,aA,F,aB,aC,G,aD,aE,aF,aG,H,aH,aI,j,q,I int32
var aJ,aK,aL,aM,h,J,K,k,aN,L,r,aO,aP,N,aQ,aR int32
var aS,d,aT,O,aU,aV,aW,P,Q,aX,aY,R,S,i,T,aZ int32
var U,a0,a1,a2,V,a3,a4,W,a5,a6,X,a7,a8,Y,s,a9 int32
var Z,aa,l,ba,ab,t,bb,bc,ac,bd,be,bf,ad,u,bg,ae int32
var af,n,bh,ag,v,bi,bj,ah,bk,bl,bm,ai,w,bn,aj,ak int32
var o,bo,al,x,bp,bq,am,br,bs,bt,an,y,bu,ao,ap,p int32
var bv,aq,z,bw,bx,ar,by,bz,bA,bB,bC,bD,bE,bF,bG,bH int32
var bI,bJ,bK,bL,bM,bN,bO,bP,f int32
_,_,_,_,_,_=aO,aV,bb,bi,bp,bw
as=m.G0
at=m.G4
if as-at<65536{goto t
}
au=m.G0
b=au-80
m.G0=b
g= *_i32(a,uint32(l0)+88)
if g!=0{goto u
}
v:j= *_i32(a,uint32(l0)+76)
if j!=0{goto w
}
x:Y= *_i32(a,uint32(l0)+64)
if Y!=0{goto y
}
z:ad= *_i32(a,uint32(l0)+56)
if ad!=0{goto A
}
B:ai= *_i32(a,uint32(l0)+60)
if ai!=0{goto C
}
D:an= *_i32(a,uint32(l0)+52)
if an!=0{goto E
}
F:bB= *_i32(a,uint32(l0)+8)
bC= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[bC].(func(*base.Module,int32))(m,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
bE= *_i32(a,uint32(l0)+12)
bF= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[bF].(func(*base.Module,int32))(m,bE)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
bH= *_i32(a,uint32(l0)+28)
bI= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[bI].(func(*base.Module,int32))(m,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
bK= *_i32(a,uint32(l0)+32)
bL= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[bL].(func(*base.Module,int32))(m,bK)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
bN= *_i32(a,uint32(l0)+36)
bO= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[bO].(func(*base.Module,int32))(m,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
f=0
b:m.G0=b+80
return f
t:base.Wasm_trap_unreachable()
for{}
u:A= *_i32(a,uint32(g+4)+4)
if A!=0{goto G
}
H:H= *_i32(a,uint32(g))
aH= *_i32(a,uint32(H)+12)
m.T0[aH].(func(*base.Module,int32,int32))(m,g,H)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
goto v
G:e=A
I:B= *_i32(a,uint32(e))
c= *_i32(a,uint32(g))
C= *_i32(a,uint32(e)+48)
if C!=0{goto J
}
K:D= *_i32(a,uint32(e)+40)
if D!=0{goto L
}
M:E= *_i32(a,uint32(e)+36)
if E!=0{goto N
}
O:F= *_i32(a,uint32(e)+28)
if F!=0{goto P
}
Q:G= *_i32(a,uint32(e)+12)
if G!=0{goto R
}
S:aF= *_i32(a,uint32(c)+12)
m.T0[aF].(func(*base.Module,int32,int32))(m,e,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if B!=0{e=B
goto I
}
goto H
J:av= *_i32(a,uint32(c)+12)
m.T0[av].(func(*base.Module,int32,int32))(m,C,c)
a=m.M
aw=m.ExcPending
if aw==0{goto K
}
a:return 0
L:ax= *_i32(a,uint32(c)+12)
m.T0[ax].(func(*base.Module,int32,int32))(m,D,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto M
N:az= *_i32(a,uint32(c)+12)
m.T0[az].(func(*base.Module,int32,int32))(m,E,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto O
P:aB= *_i32(a,uint32(c)+12)
m.T0[aB].(func(*base.Module,int32,int32))(m,F,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto Q
R:aD= *_i32(a,uint32(c)+12)
m.T0[aD].(func(*base.Module,int32,int32))(m,G,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto S
w:q=0
I= *_i32(a,uint32(j)+8)
if I==q{h=q
goto h
}
aJ= *_i32(a,uint32(j)+4)
if aJ== -1{h=q
goto h
}
aK= *_i32(a,uint32(I)+8)
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,j)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
h=aL
h:if l1==0{goto c
}
if 0<=h{goto c
}
J=0
*_i32(a,uint32(b)+76)=J
K= *_i32(a,uint32(l0)+52)
k=b+76
aN= *_i32(a,uint32(K)+372)
if aN==J{goto T
}
if k!=0{goto U
}
i:aP=int32(*_u8(a,uint32(l1)+1075))
if aP&64==0{goto c
}
N= *_i32(a,uint32(l1)+2064)
if N!=0{goto V
}
W: *_i32(a,uint32(b)+64)=h
aR= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+68)=aR
Fn24489(m,l1,8619440,b- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c:if l2!=0{goto j
}
if h!= -37{goto j
}
f=81
goto b
T:if k!=0{goto X
}
Y:goto i
X: *_i32(a,uint32(k))=9844351
goto Y
U:L= *_i32(a,uint32(K)+368)
if L!=0{goto Z
}
r=9844351
aa:aO=Fn37997(m,r)
a=m.M
*_i32(a,uint32(k))=r
goto i
Z:r=L
goto aa
V:aQ= *_i32(a,uint32(N)+4)
if aQ<=0{goto c
}
goto W
j:d= *_i32(a,uint32(l0)+76)
aT= *_i32(a,uint32(d)+4)
if aT== -1{goto k
}
O= *_i32(a,uint32(d)+8)
if O==0{goto k
}
aU= *_i32(a,uint32(O)+8)
aV=m.T0[aU].(func(*base.Module,int32)int32)(m,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
k:P= *_i32(a,uint32(d)+48)
if P!=0{goto ab
}
ac:R=d+40
S= *_i32(a,uint32(R)+4)
if S!=0{goto ad
}
ae: *_i64(a,uint32(R))=0
X= *_i32(a,uint32(d))
a7= *_i32(a,uint32(X)+12)
m.T0[a7].(func(*base.Module,int32,int32))(m,d,X)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
*_i64(a,uint32(l0)+76)=0
goto x
ab:Q= *_i32(a,uint32(d))
aX= *_i32(a,uint32(Q)+12)
m.T0[aX].(func(*base.Module,int32,int32))(m,P,Q)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto ac
ad:i=S
af:T= *_i32(a,uint32(i))
aZ= *_i32(a,uint32(i)+20)
U= *_i32(a,uint32(d))
a0= *_i32(a,uint32(U)+12)
m.T0[a0].(func(*base.Module,int32,int32))(m,aZ,U)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(i)+28)
V= *_i32(a,uint32(d))
a3= *_i32(a,uint32(V)+12)
m.T0[a3].(func(*base.Module,int32,int32))(m,a2,V)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
W= *_i32(a,uint32(d))
a5= *_i32(a,uint32(W)+12)
m.T0[a5].(func(*base.Module,int32,int32))(m,i,W)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if T!=0{i=T
goto af
}
goto ae
y:s=Fn25758(m,Y)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if l1==0{goto d
}
if 0<=s{goto d
}
Z=0
*_i32(a,uint32(b)+76)=Z
aa= *_i32(a,uint32(l0)+52)
l=b+76
ba= *_i32(a,uint32(aa)+372)
if ba==Z{goto ag
}
if l!=0{goto ah
}
l:bc=int32(*_u8(a,uint32(l1)+1075))
if bc&64==0{goto d
}
ac= *_i32(a,uint32(l1)+2064)
if ac!=0{goto ai
}
aj: *_i32(a,uint32(b)+48)=s
be= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+52)=be
Fn24489(m,l1,8619703,b+48)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d:if l2!=0{goto m
}
if s!= -37{goto m
}
f=81
goto b
ag:if l!=0{goto ak
}
al:goto l
ak: *_i32(a,uint32(l))=9844351
goto al
ah:ab= *_i32(a,uint32(aa)+368)
if ab!=0{goto am
}
t=9844351
an:bb=Fn37997(m,t)
a=m.M
*_i32(a,uint32(l))=t
goto l
am:t=ab
goto an
ai:bd= *_i32(a,uint32(ac)+4)
if bd<=0{goto d
}
goto aj
m: *_i32(a,uint32(l0)+64)=0
goto z
A:u=Fn25603(m,ad)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if l1==0{goto e
}
if 0<=u{goto e
}
ae=0
*_i32(a,uint32(b)+76)=ae
af= *_i32(a,uint32(l0)+52)
n=b+76
bh= *_i32(a,uint32(af)+372)
if bh==ae{goto ao
}
if n!=0{goto ap
}
n:bj=int32(*_u8(a,uint32(l1)+1075))
if bj&64==0{goto e
}
ah= *_i32(a,uint32(l1)+2064)
if ah!=0{goto aq
}
ar: *_i32(a,uint32(b)+32)=u
bl= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+36)=bl
Fn24489(m,l1,8619628,b+32)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e:if l2!=0{goto o
}
if u!= -37{goto o
}
f=81
goto b
ao:if n!=0{goto as
}
at:goto n
as: *_i32(a,uint32(n))=9844351
goto at
ap:ag= *_i32(a,uint32(af)+368)
if ag!=0{goto au
}
v=9844351
av:bi=Fn37997(m,v)
a=m.M
*_i32(a,uint32(n))=v
goto n
au:v=ag
goto av
aq:bk= *_i32(a,uint32(ah)+4)
if bk<=0{goto e
}
goto ar
o: *_i32(a,uint32(l0)+56)=0
goto B
C:w=Fn25750(m,ai)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if l1==0{goto f
}
if 0<=w{goto f
}
aj=0
*_i32(a,uint32(b)+76)=aj
ak= *_i32(a,uint32(l0)+52)
o=b+76
bo= *_i32(a,uint32(ak)+372)
if bo==aj{goto aw
}
if o!=0{goto ax
}
p:bq=int32(*_u8(a,uint32(l1)+1075))
if bq&64==0{goto f
}
am= *_i32(a,uint32(l1)+2064)
if am!=0{goto ay
}
az: *_i32(a,uint32(b)+16)=w
bs= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+20)=bs
Fn24489(m,l1,8619583,b+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
f:if l2!=0{goto q
}
if w!= -37{goto q
}
f=81
goto b
aw:if o!=0{goto aA
}
aB:goto p
aA: *_i32(a,uint32(o))=9844351
goto aB
ax:al= *_i32(a,uint32(ak)+368)
if al!=0{goto aC
}
x=9844351
aD:bp=Fn37997(m,x)
a=m.M
*_i32(a,uint32(o))=x
goto p
aC:x=al
goto aD
ay:br= *_i32(a,uint32(am)+4)
if br<=0{goto f
}
goto az
q: *_i32(a,uint32(l0)+60)=0
goto D
E:y=Fn25745(m,an)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if l1==0{goto g
}
if 0<=y{goto g
}
ao=0
*_i32(a,uint32(b)+76)=ao
ap= *_i32(a,uint32(l0)+52)
p=b+76
bv= *_i32(a,uint32(ap)+372)
if bv==ao{goto aE
}
if p!=0{goto aF
}
r:bx=int32(*_u8(a,uint32(l1)+1075))
if bx&64==0{goto g
}
ar= *_i32(a,uint32(l1)+2064)
if ar!=0{goto aG
}
aH: *_i32(a,uint32(b))=y
bz= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+4)=bz
Fn24489(m,l1,8619545,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
g:if l2!=0{goto s
}
if y!= -37{goto s
}
f=81
goto b
aE:if p!=0{goto aI
}
aJ:goto r
aI: *_i32(a,uint32(p))=9844351
goto aJ
aF:aq= *_i32(a,uint32(ap)+368)
if aq!=0{goto aK
}
z=9844351
aL:bw=Fn37997(m,z)
a=m.M
*_i32(a,uint32(p))=z
goto r
aK:z=aq
goto aL
aG:by= *_i32(a,uint32(ar)+4)
if by<=0{goto g
}
goto aH
s: *_i32(a,uint32(l0)+52)=0
goto F
}
func Fn26193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32){c:=m.M
var V,aS,g,i,n,t,j,u,v,W,X,Y,k,Z,w,x int32
var y,aa,ab,z,A,B,d,e,ac,ad,ae,aT,af,ag,ah,C int32
var ai,D,a,h,aU,b,aj,ak,al,am,f,an,o,ao,ap,aq int32
var ar,E,p,q,F,G,H,aV,as,at,au,av,aw,ax,I,l int32
var J,K,aW,ay,az,aA,aB,L,N,aX,aC,aD,aE,aF,O,P int32
var aY,aG,aH,aI,Q,r,R,aJ,aK,aL,S,s,T,U,aM,aN int32
var aO,aP,aQ,aR int32
V=0
aS= *(*int32)(unsafe.Add(c,uint32(l0)+4))
g= *(*int32)(unsafe.Add(c,uint32(l0)))
i=aS-g
n= *(*int32)(unsafe.Add(c,uint32(l0)+12))
t= *(*int32)(unsafe.Add(c,uint32(l0)+8))
j=n-t
u=l11+l12*t+g
v=l9+l10*t+g
W= *(*int32)(unsafe.Add(c,uint32(l1)))
if W==V{if l7!=0{X=0
if X<j{Y=j
}else{Y=X
}
k=1
Z=i<<(uint(k)%32)
w=v<<(uint(k)%32)
x=u<<(uint(k)%32)
y=Y
for{if y==0{break
}
if Z!=0{base.MemoryCopy(m,x,w,Z)
}else{}
w=l10<<(uint(k)%32)+w
x=x+l12<<(uint(k)%32)
y=y-1
continue
break
}
}else{aa=0
if aa<j{ab=j
}else{ab=aa
}
z=ab
A=u
B=v
for{if z==0{break
}
if i!=0{base.MemoryCopy(m,A,B,i)
}else{}
z=z-1
A=l12+A
B=l10+B
continue
break
}
}
}else{d=l9+g-4
e=l10<<1
ac=l10* -3
ad=3
ae=2
aT= *(*int32)(unsafe.Add(c,uint32(l7<<(uint(ad)%32)|base.B2i32(W==ae)<<(uint(ae)%32))+uint32(_consts[131])))
af=l3+2352
ag=l3+3920
ah=8
C=int32(uint32(ah)>>(uint(l6)%32))
ai=64
D=int32(uint32(ai)>>(uint(l6)%32))
a=(i+ah)<<(uint(l7)%32)
h=V
for{if j<=h{break
}
aU= *(*int32)(unsafe.Add(c,uint32(l0)+8))
b=aU+h
aj=base.I32_div_s(b+C,D)
if aj!=0{ak=0
}else{ak=C
}
al=D-ak
am=n-b
if al<am{f=al
}else{f=am
}
if b!=0{an=0
}else{an=C
}
o=b+D-an
if l14==0{ao=aj<<1
ap= *(*int32)(unsafe.Add(c,uint32(l2)+8))
if b==0{}else{aq=3
ar=d+l10*(b-aq)
E=ar
p=0
q= -3
F=ar<<1
G=ao-aq
for{if p==2352{break
}
if l7!=0{H=F
}else{H=E
}
aV= *(*int32)(unsafe.Add(c,uint32(l2)))
as=0
at=base.B2i32(a==as)
if at==as{base.MemoryCopy(m,l3+p,H,a)
}else{}
if at==0{au= -2
if uint32(au)<=uint32(q){av=au
}else{av=q
}
base.MemoryCopy(m,H,int32(int64(aV)+int64(((G-av)*ap+g)<<(uint(l7)%32))),a)
}else{}
aw=1
E=E+l10
p=p+784
q=q+aw
F=e+F
G=G+aw
continue
break
}
}
if l4<=o{}else{ax=d+(b+f)*l10
I=ax<<1
l=0
J=ax
for{if l==2352{break
}
if l7!=0{K=I
}else{K=J
}
aW= *(*int32)(unsafe.Add(c,uint32(l2)+4))
ay=0
az=base.B2i32(a==ay)
if az==ay{base.MemoryCopy(m,l+af,K,a)
}else{}
if az==0{base.MemoryCopy(m,K,int32(int64(aW)+int64(((ao|base.B2i32(l!=0))*ap+g)<<(uint(l7)%32))),a)
}else{}
I=I+e
l=l+784
J=l10+J
continue
break
}
}
}else{if b==0{}else{aA=d+l10*b
aB=aA+ac
if l7!=0{L=aB<<1
}else{L=aB
}
N=0
aX=base.B2i32(a==N)
if aX==N{base.MemoryCopy(m,l3,L,a)
}else{}
if a==N{}else{aC=aA+(0-e)
if l7!=0{aD=aC<<1
}else{aD=aC
}
base.MemoryCopy(m,L,aD,a)
}
}
if l4<=o{}else{aE=d+(b+f)*l10
aF=aE+e
if l7!=0{O=aF<<1
}else{O=aF
}
P=0
aY=base.B2i32(a==P)
if aY==P{base.MemoryCopy(m,ag,O,a)
}else{}
if a==P{}else{aG=aE+l10
if l7!=0{aH=aG<<1
}else{aH=aG
}
base.MemoryCopy(m,O,aH,a)
}
}
}
m.T0[aT].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,l1,i,f,int32(uint32(ai)>>(uint(l5)%32)),v+l10*h,l10,u+l12*h,l12,l13,l8,l15)
c=m.M
if l14==0{if b==0{}else{aI=d+l10*(b-3)
Q=aI<<1
r=0
R=aI
for{if r==2352{break
}
if a!=0{if l7!=0{aJ=Q
}else{aJ=R
}
base.MemoryCopy(m,aJ,l3+r,a)
}else{}
Q=Q+e
r=r+784
R=l10+R
continue
break
}
}
if l4<=o{}else{aK=b+f
aL=d+aK*l10
S=aL<<1
s=0
T=aL
U=af
for{if s==3{break
}
if n+ad<=s+aK{break
}
if a!=0{if l7!=0{aM=S
}else{aM=T
}
base.MemoryCopy(m,aM,U,a)
}else{}
S=S+e
s=s+1
T=l10+T
U=U+784
continue
break
}
}
}else{if b==0{}else{if a==0{}else{aN=d+ac+l10*b
if l7!=0{aO=aN<<1
}else{aO=aN
}
base.MemoryCopy(m,aO,l3,a)
}
}
if l4<=o{}else{aP=b+f
if n<aP{}else{if a==0{}else{aQ=d+e+aP*l10
if l7!=0{aR=aQ<<1
}else{aR=aQ
}
base.MemoryCopy(m,aR,ag,a)
}
}
}
}
h=f+h
continue
break
}
}
return
}
func Fn27023(m*base.Module,l0 int32){a:=m.M
var e,g,h,i,j,n,c,o,p,d,q,r,s,t,u,v int32
var w,x,b,k,y,z,A,f,B int32
var C,D,E,F,G,H,I,J,K,L,N,O,P,Q,R,S int64
var T,U,V,W,X,Y,Z,aa,ab,l,ac,ad,ae,af int64
e=112
base.MemoryCopy(m,l0+9720,int32(25060560),e)
base.MemoryCopy(m,l0+9832,int32(25060672),e)
g=630
base.MemoryCopy(m,l0+9944,int32(25065840),g)
base.MemoryCopy(m,l0+10574,int32(25066480),g)
base.MemoryCopy(m,l0+14186,int32(25060784),int32(700))
h=128
base.MemoryCopy(m,l0+14886,int32(25061488),h)
C= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(l0)+uint32(_consts[133]))=C
D= *(*int64)(unsafe.Add(a,_consts[134]))
*_i64(a,uint32(l0)+uint32(_consts[135]))=D
E= *(*int64)(unsafe.Add(a,_consts[136]))
*_i64(a,uint32(l0)+uint32(_consts[137]))=E
F= *(*int64)(unsafe.Add(a,_consts[138]))
*_i64(a,uint32(l0)+uint32(_consts[139]))=F
G= *(*int64)(unsafe.Add(a,_consts[140]))
*_i64(a,uint32(l0)+uint32(_consts[141]))=G
H= *(*int64)(unsafe.Add(a,_consts[142]))
*_i64(a,uint32(l0)+uint32(_consts[143]))=H
I= *(*int64)(unsafe.Add(a,_consts[144]))
*_i64(a,uint32(l0)+uint32(_consts[145]))=I
J= *(*int64)(unsafe.Add(a,_consts[146]))
*_i64(a,uint32(l0)+uint32(_consts[147]))=J
i=54
base.MemoryCopy(m,l0+11510,int32(25061680),i)
j=126
base.MemoryCopy(m,l0+11204,int32(25061744),j)
n= *(*int32)(unsafe.Add(a,_consts[148]))
*_i32(a,uint32(l0)+uint32(_consts[149]))=n
K= *(*int64)(unsafe.Add(a,_consts[150]))
*_i64(a,uint32(l0)+uint32(_consts[151]))=K
base.MemoryCopy(m,l0+11564,int32(25061888),i)
c=36
base.MemoryCopy(m,l0+11618,int32(25061952),c)
base.MemoryCopy(m,l0+11372,int32(25062000),int32(108))
base.MemoryCopy(m,l0+11654,int32(25062112),j)
base.MemoryCopy(m,l0+11780,int32(25062240),c)
base.MemoryCopy(m,l0+11816,int32(25062288),c)
base.MemoryCopy(m,l0+8090,int32(25062336),c)
o= *(*int32)(unsafe.Add(a,_consts[152]))
*_i32(a,uint32(l0)+uint32(_consts[153]))=o
L= *(*int64)(unsafe.Add(a,_consts[154]))
*_i64(a,uint32(l0)+uint32(_consts[155]))=L
base.MemoryCopy(m,l0+8138,int32(25062384),c)
p=int32(*(*uint16)(unsafe.Add(a,_consts[156])))
*_u16(a,uint32(l0)+uint32(_consts[157]))=uint16(p)
N= *(*int64)(unsafe.Add(a,_consts[158]))
*_i64(a,uint32(l0)+uint32(_consts[159]))=N
O= *(*int64)(unsafe.Add(a,_consts[160]))
*_i64(a,uint32(l0)+uint32(_consts[161]))=O
base.MemoryCopy(m,l0+9412,int32(25062464),int32(176))
d=132
base.MemoryCopy(m,l0+9588,int32(25062640),d)
base.MemoryCopy(m,l0- -8192,int32(25062784),int32(144))
base.MemoryCopy(m,l0+8336,int32(25062928),d)
base.MemoryCopy(m,l0+8468,int32(25063072),int32(748))
P= *(*int64)(unsafe.Add(a,_consts[162]))
*_i64(a,uint32(l0)+uint32(_consts[163]))=P
Q= *(*int64)(unsafe.Add(a,_consts[164]))
*_i64(a,uint32(l0)+uint32(_consts[165]))=Q
R= *(*int64)(unsafe.Add(a,_consts[166]))
*_i64(a,uint32(l0)+uint32(_consts[167]))=R
base.MemoryCopy(m,l0+9240,int32(25063856),d)
base.MemoryCopy(m,l0+9372,int32(25064000),int32(40))
q=int32(*(*uint16)(unsafe.Add(a,_consts[168])))
*_u16(a,uint32(l0)+uint32(_consts[169]))=uint16(q)
S= *(*int64)(unsafe.Add(a,_consts[170]))
*_i64(a,uint32(l0)+uint32(_consts[171]))=S
T= *(*int64)(unsafe.Add(a,_consts[172]))
*_i64(a,uint32(l0)+uint32(_consts[173]))=T
base.MemoryCopy(m,l0+12562,int32(25064080),d)
*_i64(a,uint32(l0)+uint32(_consts[174]))=667638587
r= *(*int32)(unsafe.Add(a,_consts[175]))
*_i32(a,uint32(l0)+uint32(_consts[176]))=r
U= *(*int64)(unsafe.Add(a,_consts[177]))
*_i64(a,uint32(l0)+uint32(_consts[178]))=U
s= *(*int32)(unsafe.Add(a,_consts[179]))
*_i32(a,uint32(l0)+uint32(_consts[180]))=s
t=int32(*(*uint16)(unsafe.Add(a,_consts[181])))
*_u16(a,uint32(l0)+uint32(_consts[182]))=uint16(t)
u= *(*int32)(unsafe.Add(a,_consts[183]))
*_i32(a,uint32(l0)+uint32(_consts[184]))=u
v=int32(*(*uint16)(unsafe.Add(a,_consts[185])))
*_u16(a,uint32(l0)+uint32(_consts[186]))=uint16(v)
base.MemoryCopy(m,l0+12726,int32(25064240),e)
base.MemoryCopy(m,l0+12838,int32(25064352),int32(780))
base.MemoryCopy(m,l0+14058,int32(25065136),h)
base.MemoryCopy(m,l0+13618,int32(25067120),int32(440))
base.MemoryCopy(m,l0+15170,int32(25067568),int32(5304))
base.MemoryCopy(m,l0+20474,int32(25072880),int32(544))
w=int32(*(*uint16)(unsafe.Add(a,_consts[187])))
*_u16(a,uint32(l0)+uint32(_consts[188]))=uint16(w)
V= *(*int64)(unsafe.Add(a,_consts[189]))
*_i64(a,uint32(l0)+uint32(_consts[190]))=V
W= *(*int64)(unsafe.Add(a,_consts[191]))
*_i64(a,uint32(l0)+uint32(_consts[192]))=W
X= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(l0)+uint32(_consts[194]))=X
Y= *(*int64)(unsafe.Add(a,_consts[195]))
*_i64(a,uint32(l0)+uint32(_consts[196]))=Y
x=int32(*(*uint16)(unsafe.Add(a,_consts[197])))
*_u16(a,uint32(l0)+uint32(_consts[198]))=uint16(x)
Z= *(*int64)(unsafe.Add(a,_consts[199]))
*_i64(a,uint32(l0)+uint32(_consts[200]))=Z
aa= *(*int64)(unsafe.Add(a,_consts[201]))
*_i64(a,uint32(l0)+uint32(_consts[202]))=aa
ab= *(*int64)(unsafe.Add(a,_consts[203]))
*_i64(a,uint32(l0)+uint32(_consts[204]))=ab
b=0
for{if b==54{break
}
f=b+(l0+12508)
B=int32(*_u16(a,uint32(b)+uint32(_consts[205])))
*_u16(a,uint32(f)+16)=uint16(B)
ae= *_i64(a,uint32(b)+uint32(_consts[206]))
*_i64(a,uint32(f)+8)=ae
af= *_i64(a,uint32(b)+uint32(_consts[207]))
*_i64(a,uint32(f))=af
b=b+18
continue
break
}
base.MemoryCopy(m,l0+15014,int32(25065424),int32(96))
k=int32(*(*uint16)(unsafe.Add(a,_consts[208])))
*_u16(a,uint32(l0)+uint32(_consts[209]))=uint16(k)
l= *(*int64)(unsafe.Add(a,_consts[210]))
*_i64(a,uint32(l0)+uint32(_consts[211]))=l
*_i64(a,uint32(l0)+uint32(_consts[212]))=l
*_u16(a,uint32(l0)+uint32(_consts[213]))=uint16(k)
base.MemoryCopy(m,l0+15120,int32(25065536),int32(40))
y=int32(*(*uint16)(unsafe.Add(a,_consts[214])))
*_u16(a,uint32(l0)+uint32(_consts[215]))=uint16(y)
ac= *(*int64)(unsafe.Add(a,_consts[216]))
*_i64(a,uint32(l0)+uint32(_consts[217]))=ac
ad= *(*int64)(unsafe.Add(a,_consts[218]))
*_i64(a,uint32(l0)+uint32(_consts[219]))=ad
base.MemoryCopy(m,l0+21036,int32(25065616),int32(204))
z=int32(*(*uint16)(unsafe.Add(a,_consts[220])))
*_u16(a,uint32(l0)+uint32(_consts[221]))=uint16(z)
A= *(*int32)(unsafe.Add(a,_consts[222]))
*_i32(a,uint32(l0)+uint32(_consts[223]))=A
return
}
func Fn29134(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,F,o,t,G,H,u,j,v,ai,w,aj,k,ak,f,c int32
var al,p,x,am,y,I,an,ao,J,ap,z,K,aq,ar,g,as int32
var at,au,av,aw,ax,ay,az,A,L,aA,aB,N,aC,B,O,aD int32
var aE,d,aF,aG,P,aH,aI,aJ,Q,aK,aL,h,aM,R,C,S int32
var q,aN,aO,aP,aQ,aR,aS,T,aT,U,aU,aV,aW,aX,aY,V int32
var W,X,D,Y,r,aZ,a0,E,Z,aa,i,a1,a2,b,a3,ab int32
var ac,ad,ae,a4,a5,af,e,a6,a7,ag,a8,l,a9,ba,bb,bc int32
var s,bd,be,bf,ah,bg,bh int64
n=l0+86064
F=l2-1
o=F
t=l2*404-396
h:if o<0{goto i
}
if o!=0{goto j
}
e=n
k:a6= *_i32(a,uint32(l0)+uint32(_consts[224]))
a7=int32(*_u8(a,uint32(a6)+77))
if a7!=0{goto l
}
ag=3
m:a8= *_i32(a,uint32(e)+uint32(_consts[225]))
Fn26114(m,a8)
a=m.M
l=0
*_i32(a,uint32(e)+uint32(_consts[225]))=l
a9= *_i32(a,uint32(e)+uint32(_consts[226]))
Fn26114(m,a9)
a=m.M
*_i32(a,uint32(e)+uint32(_consts[226]))=l
Fn27594(m,e,ag)
a=m.M
ba= *_i32(a,uint32(e)+uint32(_consts[227]))
Fn26114(m,ba)
a=m.M
*_i32(a,uint32(e)+uint32(_consts[227]))=l
bb= *_i32(a,uint32(e)+uint32(_consts[228]))
Fn26114(m,bb)
a=m.M
*_i32(a,uint32(e)+uint32(_consts[228]))=l
bc= *_i32(a,uint32(e)+uint32(_consts[229]))
Fn26114(m,bc)
a=m.M
*_i32(a,uint32(e)+uint32(_consts[229]))=l
n:o=o-1
t=t-404
goto h
o:return
i:G=l0+243520
H=404
u=l2*28-16
j=F
v=l2*H-H
p:if j<0{goto o
}
ai= *_i32(a,uint32(l0)+uint32(_consts[230]))
w=ai+u
*_i32(a,uint32(w))=l1
aj= *_i32(a,uint32(l0)+uint32(_consts[231]))
k=aj+v
*_i32(a,uint32(k))=l0
*_i32(a,uint32(w+8))=0
*_i32(a,uint32(w+4))=k
*_i32(a,uint32(k+400))=j
*_i32(a,uint32(k+396))=j
if j!=0{goto q
}
f=n
r:c=k+4
*_i32(a,uint32(c))=f
s=0
*_i64(a,uint32(f)+uint32(_consts[232]))=s
*_i64(a,uint32(f)+uint32(_consts[233]))=s
*_i64(a,uint32(f)+uint32(_consts[234]))=s
*_i64(a,uint32(f)+uint32(_consts[235]))=s
if f==n{d=f
goto a
}
base.MemoryCopy(m,f,n,int32(151584))
al= *_i32(a,uint32(c))
base.MemoryCopy(m,al+151592,l0+237656,int32(1432))
p= *_i32(a,uint32(c))
bd= *_i64(a,uint32(p)+uint32(_consts[236]))
*_i64(a,uint32(p)+uint32(_consts[237]))=bd
be= *_i64(a,uint32(p)+uint32(_consts[238]))
*_i64(a,uint32(p)+uint32(_consts[239]))=be
x= *_i32(a,uint32(c))
bf= *_i64(a,uint32(x)+uint32(_consts[240]))
*_i64(a,uint32(x)+uint32(_consts[241]))=bf
am= *_i32(a,uint32(l0)+uint32(_consts[242]))
if am!=0{goto s
}
g=x
t:as= *_i32(a,uint32(l0)+uint32(_consts[243]))
if as==0{d=g
goto a
}
*_i32(a,uint32(g)+uint32(_consts[244]))=0
at= *_i32(a,uint32(l0)+uint32(_consts[245]))
if at!=0{goto u
}
v:av=int32(*_u8(a,uint32(l0)+uint32(_consts[246])))
if av&253!=0{d=g
goto a
}
aw=int32(*_u8(a,uint32(l0)+uint32(_consts[247])))
if aw!=1{d=g
goto a
}
ax=int32(*_u8(a,uint32(l0)+uint32(_consts[248])))
if ax==0{d=g
goto a
}
ay= *_i32(a,uint32(l0)+uint32(_consts[249]))
if ay==1{d=g
goto a
}
az=int32(*_u8(a,uint32(l0)+uint32(_consts[250])))
if az==1{d=g
goto a
}
A=Fn26111(m,8,262160)
a=m.M
L= *_i32(a,uint32(c))
*_i32(a,uint32(L)+uint32(_consts[251]))=A
if A==0{goto w
}
B=A
O=L
x: *_i32(a,uint32(O)+uint32(_consts[244]))=B
aD= *_i32(a,uint32(l0)+uint32(_consts[252]))
base.MemoryCopy(m,B,aD,int32(262160))
aE= *_i32(a,uint32(c))
d=aE
a:aF= *_i32(a,uint32(l0)+uint32(_consts[245]))
if aF!=0{h=d
goto d
}
aG= *_i32(a,uint32(l0)+uint32(_consts[253]))
if aG==0{goto e
}
P=Fn26111(m,8,25160)
a=m.M
*_i32(a,uint32(d)+uint32(_consts[225]))=P
if P!=0{goto e
}
aH= *_i32(a,uint32(l0)+uint32(_consts[254]))
Fn26098(m,aH,2,8999403,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
e:aJ=int32(*_u8(a,uint32(l0)+uint32(_consts[246])))
if aJ&253==0{h=d
goto d
}
Q=Fn26111(m,8,323592)
a=m.M
*_i32(a,uint32(d)+uint32(_consts[226]))=Q
if Q!=0{h=d
goto d
}
aK= *_i32(a,uint32(l0)+uint32(_consts[254]))
Fn26098(m,aK,2,8702069,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
h=d
d:Fn27595(m,l0+243744,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
R=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){q=R
goto f
}
C=Fn38022(m,32787)
a=m.M
if C==0{q=R
goto f
}
S=(C+19)& -16
*_i32(a,uint32(S-4))=C
q=S
f: *_i32(a,uint32(h)+uint32(_consts[227]))=q
if q==0{goto y
}
z:aP= *_i32(a,uint32(l0)+uint32(_consts[249]))
if aP==1{goto c
}
aQ=int32(*_u8(a,uint32(l0)+uint32(_consts[250])))
if aQ==1{goto c
}
aR= *_i32(a,uint32(l0)+uint32(_consts[245]))
if aR!=0{goto A
}
B:T=int32(*_u8(a,uint32(l0)+uint32(_consts[255])))
if T==0{goto c
}
aT= *_i32(a,uint32(T<<2)+uint32(_consts[256]))
U=Fn26111(m,8,aT*16608)
a=m.M
*_i32(a,uint32(h)+uint32(_consts[228]))=U
if U!=0{goto c
}
aU= *_i32(a,uint32(l0)+uint32(_consts[254]))
Fn26098(m,aU,2,8543028,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
c:aW= *_i32(a,uint32(l0)+uint32(_consts[224]))
aX=int32(*_u8(a,uint32(aW)+28))
aY=int32(*_u8(a,uint32(aX)+uint32(_consts[257])))
V=int32(4)<<(uint(aY)%32)
W=0
X=35
if uint64(2147418112-base.I64_extend_i32_u(X))<uint64(base.I64_extend_i32_u(V)){r=W
goto g
}
D=Fn38022(m,int32(int64(V)+int64(X)))
a=m.M
if D==0{r=W
goto g
}
Y=(D+35)& -32
*_i32(a,uint32(Y-4))=D
r=Y
g: *_i32(a,uint32(h)+uint32(_consts[229]))=r
if r==0{goto C
}
D:E= *_i32(a,uint32(c))
ah=0
*_i64(a,uint32(E)+uint32(_consts[258]))=ah
*_i64(a,uint32(E)+uint32(_consts[259]))=ah
*_i32(a,uint32(E)+uint32(_consts[260]))=0
Z= *_i32(a,uint32(c))
*_i32(a,uint32(Z)+uint32(_consts[261]))=0
aa= *_i32(a,uint32(Z)+uint32(_consts[262]))
if G!=aa{goto E
}
F:if j!=0{goto G
}
H:u=u-28
j=j-1
v=v-404
goto p
q:ak= *_i32(a,uint32(k+8))
f=ak
goto r
s:y=Fn26111(m,8,524308)
a=m.M
I= *_i32(a,uint32(c))
*_i32(a,uint32(I)+uint32(_consts[263]))=y
if y==0{goto I
}
z=y
K=I
J: *_i32(a,uint32(K)+uint32(_consts[264]))=z
aq= *_i32(a,uint32(l0)+uint32(_consts[265]))
base.MemoryCopy(m,z,aq,int32(524308))
ar= *_i32(a,uint32(c))
g=ar
goto t
I:an= *_i32(a,uint32(l0)+uint32(_consts[254]))
Fn26098(m,an,2,9107858,0)
a=m.M
ao=m.ExcPending
if ao==0{J= *_i32(a,uint32(c))
ap= *_i32(a,uint32(J)+uint32(_consts[263]))
z=ap
K=J
goto J
}
b:return
u:au= *_i32(a,uint32(l0)+uint32(_consts[266]))
if au==0{h=g
goto d
}
goto v
w:aA= *_i32(a,uint32(l0)+uint32(_consts[254]))
Fn26098(m,aA,2,9107951,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
N= *_i32(a,uint32(c))
aC= *_i32(a,uint32(N)+uint32(_consts[251]))
B=aC
O=N
goto x
y:aN= *_i32(a,uint32(l0)+uint32(_consts[254]))
Fn26098(m,aN,2,8805984,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
goto z
A:aS= *_i32(a,uint32(l0)+uint32(_consts[267]))
if aS==0{goto c
}
goto B
C:aZ= *_i32(a,uint32(l0)+uint32(_consts[254]))
Fn26098(m,aZ,2,8863675,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
goto D
E:base.MemoryCopy(m,aa,G,int32(192))
goto F
G:i= *_i32(a,uint32(c))
a1= *_i32(a,uint32(i)+uint32(_consts[268]))
*_i32(a,uint32(i)+uint32(_consts[269]))=a1
bg= *_i64(a,uint32(i)+uint32(_consts[270]))
*_i64(a,uint32(i)+uint32(_consts[271]))=bg
bh= *_i64(a,uint32(i)+uint32(_consts[272]))
*_i64(a,uint32(i)+uint32(_consts[273]))=bh
a2= *_i32(a,uint32(i)+uint32(_consts[274]))
*_i32(a,uint32(i)+uint32(_consts[275]))=a2
b= *_i32(a,uint32(c))
a3= *_i32(a,uint32(b)+uint32(_consts[276]))
*_i32(a,uint32(b)+uint32(_consts[277]))=a3
ab= *_i32(a,uint32(b)+uint32(_consts[278]))
*_i32(a,uint32(b)+uint32(_consts[279]))=ab
ac= *_i32(a,uint32(b)+uint32(_consts[280]))
*_i32(a,uint32(b)+uint32(_consts[186]))=ac
ad= *_i32(a,uint32(b)+uint32(_consts[281]))
*_i32(a,uint32(b)+uint32(_consts[282]))=ad
ae= *_i32(a,uint32(b)+uint32(_consts[283]))
*_i32(a,uint32(b)+uint32(_consts[184]))=ae
*_i32(a,uint32(b)+uint32(_consts[133]))=ab
*_i32(a,uint32(b)+uint32(_consts[284]))=ac
*_i32(a,uint32(b)+uint32(_consts[285]))=ad
*_i32(a,uint32(b)+uint32(_consts[286]))=ae
a4= *_i32(a,uint32(b)+uint32(_consts[287]))
*_i32(a,uint32(b)+uint32(_consts[288]))=a4
goto H
j:a5= *_i32(a,uint32(l0)+uint32(_consts[231]))
af= *_i32(a,uint32(a5+t))
if af==0{goto n
}
e=af
goto k
l:ag=1
goto m
}
func Fn30048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var hw,b,e,hx,hy,w,hz,hA,l,hB,hC,dM,dN,bN,hD,hE int32
var dO,dP,bO,hF,hG,dQ,dR,bP,hH,hI,dS,dT,bQ,hJ,hK,dU int32
var dV,bR,hL,hM,dW,dX,bS,hN,hO,dY,dZ,bT,hP,hQ,hR,hS int32
var j,hT,hU,hV,d0,c,hW,d1,hX,hY,hZ,d2,h0,h1,h2,d3 int32
var h3,h4,h5,d4,h6,h7,h8,d5,h9,ia,ib,d6,ic,id,ie,d7 int32
var ig,ih,ii,d8,ij,ik,il,d9,x,n,d,ea,eb,ec,bu,im int32
var X,ed,bv,ee,aS,k,bw,aA,in,bU,io,f,ef,aT,ip,eg int32
var eh,aU,iq,ei,bV,bW,ej,ek,bX,y,bY,o,bZ,z,b0,aV int32
var b1,A,b2,bx,b3,aW,b4,aX,b5,el,ir,aB,b6,em,is,en int32
var it,eo,B,b7,iu,ep,b8,eq,er,iv,es,et,eu,ev,aC,ew int32
var ex,ey,ez,eA,iw,ix,iy,iz,eB,iA,eC,iB,Y,Z,aa,eD int32
var ab,b9,iC,eE,eF,eG,eH,iD,iE,iF,iG,eI,iH,eJ,iI,aY int32
var aZ,a0,eK,aD,ca,eL,eM,eN,eO,cb,cc,by,eP,eQ,cd,ce int32
var iJ,cf,iK,eR,eS,iL,iM,eT,iN,ac,eU,ad,aE,iO,cg,iP int32
var g,eV,a1,iQ,eW,eX,a2,iR,eY,ch,ci,eZ,e0,cj,C,ck int32
var p,cl,D,cm,a3,cn,E,co,bz,cp,a4,cq,a5,cr,e1,iS int32
var aF,cs,e2,iT,e3,iU,e4,F,ct,iV,e5,cu,e6,e7,iW,e8 int32
var e9,fa,fb,aG,fc,fd,fe,ff,fg,iX,iY,iZ,i0,fh,i1,fi int32
var i2,ae,af,ag,fj,ah,cv,i3,fk,fl,fm,fn,i4,i5,i6,i7 int32
var fo,i8,fp,i9,a6,a7,a8,fq,aH,cw,fr,fs,ft,fu,cx,cy int32
var bA,fv,fw,cz,cA,ja,cB,jb,fx,fy,jc,jd,fz,je,aI,fA int32
var ai,aJ,jf,cC,jg,h,fB,a9,jh,fC,fD,ba,ji,fE,cD,cE int32
var fF,fG,cF,G,cG,q,cH,H,cI,bb,cJ,I,cK,bB,cL,bc int32
var cM,bd,cN,fH,jj,aK,cO,fI,jk,fJ,jl,fK,J,cP,jm,fL int32
var cQ,fM,fN,jn,fO,fP,fQ,fR,aL,fS,fT,fU,fV,fW,jo,jp int32
var jq,jr,fX,js,fY,jt,aj,ak,al,fZ,am,cR,ju,f0,f1,f2 int32
var f3,jv,jw,jx,jy,f4,jz,f5,jA,be,bf,bg,f6,aM,cS,f7 int32
var f8,f9,ga,cT,cU,bC,gb,gc,cV,cW,jB,cX,jC,gd,ge,jD int32
var jE,gf,jF,aN,gg,an,aO,jG,cY,jH,i,gh,bh,jI,gi,gj int32
var bi,jJ,gk,cZ,c0,gl,gm,c1,K,c2,r,c3,L,c4,bj,c5 int32
var N,c6,bD,c7,bk,c8,bl,c9,gn,jK,aP,da,gp,jL,gq,jM int32
var gr,O,db,jN,gs,dc,gt,gu,jO,gv,gw,gx,gy,aQ,gz,gA int32
var gB,gC,gD,jP,jQ,jR,jS,gE,jT,gF,jU,ao,ap,aq,gG,ar int32
var dd,jV,gH,gI,gJ,gK,jW,jX,jY,jZ,gL,j0,gM,j1,bm,bn int32
var bo,gN,aR,de,gO,gP,gQ,gR,df,dg,bE,gS,gT,dh,di,j2 int32
var dj,j3,gU,gV,j4,j5,gW,j6,bp,j7,gX,gY,gZ,j8,j9,ka int32
var kb,kc,kd,ke,kf,kg,kh,ki,kj,kk,kl,km,kn,ko,kp int32
var P,kq,bF,kr,g0,dk,as,dl,g1,ks,dm,dn,g2,at,kt,g3 int64
var g4,bq,s,ku,do,kv,dp,g5,dq,kw,g6,g7,bG,Q,R,kx int64
var bH,ky,g8,dr,au,ds,g9,kz,dt,du,ha,av,kA,hb,hc,br int64
var t,kB,dv,kC,dw,hd,dx,kD,he,hf,bI,S,T,kE,bJ,kF int64
var hg,dy,aw,dz,hh,kG,dA,dB,hi,ax,kH,hj,hk,bs,u,kI int64
var dC,kJ,dD,hl,dE,kK,hm,hn,bK,U,V,kL,bL,kM,ho,dF int64
var ay,dG,hp,kN,dH,dI,hq,az,kO,hr,hs,bt,v,kP,dJ,kQ int64
var dK,ht,dL,kR,hu,hv,bM,W int64
hw=m.G0
b=hw-544
m.G0=b
e= *_i32(a,uint32(l0)+24)
hx= *_i32(a,uint32(l0)+28)
hy=int32(*_u8(a,uint32(hx)))
w= *_i32(a,uint32(l0)+8)
hz= *_i32(a,uint32(l0)+20)
hA=int32(*_u16(a,uint32(l3<<1)+uint32(_consts[289])))
l=hz+hA
hB= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hB].(func(*base.Module,int32,int32,int32))(m,w,l,b+32)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
dM=8
dN=l+dM
bN=b+96
hD= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hD].(func(*base.Module,int32,int32,int32))(m,w+dM,dN,bN)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
dO=128
dP=l+dO
bO=b+160
hF= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hF].(func(*base.Module,int32,int32,int32))(m,w+dO,dP,bO)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
dQ=136
dR=l+dQ
bP=b+224
hH= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hH].(func(*base.Module,int32,int32,int32))(m,w+dQ,dR,bP)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
dS=256
dT=l+dS
bQ=b+288
hJ= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hJ].(func(*base.Module,int32,int32,int32))(m,w+dS,dT,bQ)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
dU=264
dV=l+dU
bR=b+352
hL= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hL].(func(*base.Module,int32,int32,int32))(m,w+dU,dV,bR)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
dW=384
dX=l+dW
bS=b+416
hN= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hN].(func(*base.Module,int32,int32,int32))(m,w+dW,dX,bS)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
dY=392
dZ=l+dY
bT=b+480
hP= *(*int32)(unsafe.Add(a,_consts[290]))
m.T0[hP].(func(*base.Module,int32,int32,int32))(m,w+dY,dZ,bT)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
hR= *(*int32)(unsafe.Add(a,_consts[291]))
m.T0[hR].(func(*base.Module,int32,int32))(m,b+32,b)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
j=e+int32(uint32(hy)>>5)&3*744
hT= *(*int32)(unsafe.Add(a,_consts[292]))
hU=m.T0[hT].(func(*base.Module,int32,int32,int32)int32)(m,b,l1+40,j+632)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
d0=hU<<24
c=j+408
hW= *_i32(a,uint32(l0)+284)
if hW==0{goto n
}
d9= *_i32(a,uint32(l0)+40)
x= *_i32(a,uint32(d9-4))
n= *_i32(a,uint32(d9))
d=1
*_i32(a,uint32(l0)+124)=int32(uint32(n)>>24)&d
ea=23
*_i32(a,uint32(l0)+120)=int32(uint32(n)>>(uint(ea)%32))&d
*_i32(a,uint32(l0)+116)=int32(uint32(n)>>22)&d
eb=19
*_i32(a,uint32(l0)+112)=int32(uint32(n)>>(uint(eb)%32))&d
*_i32(a,uint32(l0)+108)=int32(uint32(n)>>18)&d
ec=15
*_i32(a,uint32(l0)+104)=int32(uint32(n)>>(uint(ec)%32))&d
*_i32(a,uint32(l0)+100)=int32(uint32(n)>>14)&d
*_i32(a,uint32(l0)+96)=int32(uint32(n)>>13)&d
*_i32(a,uint32(l0)+92)=int32(uint32(n)>>12)&d
*_i32(a,uint32(l0)+156)=int32(uint32(x)>>(uint(ea)%32))&d
*_i32(a,uint32(l0)+152)=int32(uint32(x)>>21)&d
*_i32(a,uint32(l0)+148)=int32(uint32(x)>>(uint(eb)%32))&d
*_i32(a,uint32(l0)+144)=int32(uint32(x)>>17)&d
*_i32(a,uint32(l0)+140)=int32(uint32(x)>>(uint(ec)%32))&d
*_i32(a,uint32(l0)+136)=int32(uint32(x)>>11)&d
*_i32(a,uint32(l0)+132)=int32(uint32(x)>>7)&d
*_i32(a,uint32(l0)+128)=int32(uint32(x)>>3)&d
bu= *_i32(a,uint32(c)+720)
im= *_i32(a,uint32(l0)+92)
X=0
ed=im
bv=0
ee=d0
o:aS=X+(l0+128)
k=b+32+bv
bw=l1+bv
aA=bw+72
in= *_i32(a,uint32(aS))
bU=in+ed
io=m.G0
f=io-192
m.G0=f
ef=e+3420
aT=1
ip=int32(*(*uint8)(unsafe.Add(a,_consts[293])))
eg=int32(*_u8(a,uint32(ef+ip*33+bU*11)))
eh=int32(*_u16(a,uint32(c)+2))
aU=15
p:iq=int32(*_u8(a,uint32(aU)+uint32(_consts[294])))
ei=int32(*_i16(a,uint32(k+iq<<1)))
if uint32(int32(uint32(eh*eh)>>2))<uint32(ei*ei){bV=aU
goto q
}
if uint32(aT)<uint32(aU){aU=aU-1
goto p
}
bV=0
q:bW= *_i32(a,uint32(e+21768+bU<<2))
P=base.I64_extend_i32_s(bu)
if bU!=0{goto r
}
*_i32(a,uint32(f)+8)=bW
kq=int64(*_u16(a,uint32((eg^255)<<1)+uint32(_consts[295])))
bF=kq*P
s: *_i64(a,uint32(f))=bF
kr=int64(*_u16(a,uint32(eg<<1)+uint32(_consts[295])))
*_i32(a,uint32(f)+24)=bW
*_i64(a,uint32(f)+16)=bF
ej=bV+base.B2i32(bV<15)
if ej<aT{goto t
}
bX= -1
bY=aT
bZ=f
b0=f- -64|8
b1=bX
b2=f+32
b3=e+21780
dk=bF
dl=P*kr
b4=bX
b5=bX
y=bY
o=bZ
z=b0
aV=b1
A=b2
bx=b3
g0=dk
as=dl
aW=b4
aX=b5
u:el=2
ir=int32(*_u8(a,uint32(y)+uint32(_consts[294])))
aB=ir<<1
b6=int32(*_i16(a,uint32(k+aB)))
em=b6>>31
is=int32(*_u16(a,uint32(aB+(j+600))))
en=b6^em-em+is
it=int32(*_u16(a,uint32(aB+(j+440))))
eo=en*it
B=int32(uint32(eo)>>17)
if uint32(el)<=uint32(B){goto v
}
b7=B
w:iu= *_i32(a,uint32(bx+b7<<2))
*_i32(a,uint32(A)+8)=iu
ep=2047
b8=int32(uint32(eo+65536)>>17)
if uint32(ep)<=uint32(b8){goto x
}
eq=b8
y:er=en<<1
iv=int32(*_u8(a,uint32(y)+uint32(_consts[293])))
es=ef+iv*33
et=int32(uint32(b6&32768)>>15)
eu=int32(*_u16(a,uint32(aB+c)))
ev=2047
if uint32(ev)<=uint32(B){goto z
}
aC=B
A:if uint32(b8)<uint32(aC){goto B
}
*_u16(a,uint32(z+2))=uint16(aC)
ew=1
*_u8(a,uint32(z+ew))=uint8(et)
ks= *_i64(a,uint32(o)+16)
ex=int32(*_u16(a,uint32(aC<<(uint(ew)%32))+uint32(_consts[296])))
ey=67
if uint32(ey)<=uint32(B){goto C
}
ez=B
D:eA=ez<<1
iw= *_i32(a,uint32(o)+24)
ix=int32(*_u16(a,uint32(eA+iw)))
dm=ks+base.I64_extend_i32_u(ex+ix)*P
iy= *_i32(a,uint32(o)+8)
iz=int32(*_u16(a,uint32(iy+eA)))
dn=base.I64_extend_i32_u(iz+ex)*P+g0
eB=base.B2i32(dm<dn)
*_u8(a,uint32(z))=uint8(eB)
iA=int32(*_u16(a,uint32(aB)+uint32(_consts[297])))
eC=aC*eu
if dm<dn{goto E
}
g2=dn
F:at=base.I64_extend_i32_s(iA*((eC-er)*eC))<<8+g2
*_i64(a,uint32(A))=at
if B==0{Y=aV
bq=at
s=as
Z=aW
aa=aX
goto b
}
if as<=at{Y=aV
bq=at
s=as
Z=aW
aa=aX
goto b
}
if uint32(y)<=14{goto G
}
g3=0
H:g4=g3+at
if as<=g4{Y=aV
bq=at
s=as
Z=aW
aa=aX
goto b
}
Y=y
bq=at
s=g4
Z=0
aa=eB
b:eD=2
ab=aC+1
if uint32(eD)<=uint32(ab){goto I
}
b9=ab
J:iC= *_i32(a,uint32(bx+b9<<2))
*_i32(a,uint32(A)+24)=iC
if uint32(B)<uint32(eq){goto K
}
*_i64(a,uint32(A)+16)=36028797018963967
aY=Y
bG=s
aZ=Z
a0=aa
f:eK=y+1
if ej+1!=eK{bY=eK
bZ=A
b0=z+8
b1=aY
b2=o
b3=bx+12
dk=bq
dl=bG
b4=aZ
b5=a0
y=bY
o=bZ
z=b0
aV=b1
A=b2
bx=b3
g0=dk
as=dl
aW=b4
aX=b5
goto u
}
aD=aY
ca=aZ
eL=a0
L:Q=0
*_i64(a,uint32(k)+24)=Q
*_i64(a,uint32(k)+18)=Q
*_i64(a,uint32(k)+10)=Q
*_i64(a,uint32(k)+2)=Q
*_i64(a,uint32(aA)+24)=Q
*_i64(a,uint32(aA)+18)=Q
*_i64(a,uint32(aA)+10)=Q
*_i64(a,uint32(aA)+2)=Q
eM=0
if aD== -1{ac=eM
goto j
}
eN=f- -64+aD<<3
*_u8(a,uint32(eN+ca<<2))=uint8(eL)
if aD<aT{ac=eM
goto j
}
eO=0
cb=eN
cc=aA+aD<<1
by=aD
eP=ca
M:eQ=2
cd=cb+eP<<(uint(eQ)%32)
ce=int32(*_i16(a,uint32(cd+eQ)))
iJ=int32(*_u8(a,uint32(cd+1)))
if iJ!=0{goto N
}
cf=ce
O: *_u16(a,uint32(cc))=uint16(cf)
iK=int32(*_u8(a,uint32(by)+uint32(_consts[294])))
eR=1
eS=iK<<(uint(eR)%32)
iL=int32(*_u16(a,uint32(c+eS)))
iM=iL*cf
*_u16(a,uint32(k+eS))=uint16(iM)
eT=eO|ce
iN=int32(*_i8(a,uint32(cd)))
if aT<by{eO=eT
cb=cb-8
cc=cc-2
by=by-eR
eP=iN
goto M
}
ac=base.B2i32(eT!=0)
j:m.G0=f+192
*_i32(a,uint32(aS))=ac
eU=0
*_u16(a,uint32(aA))=uint16(eU)
*_i32(a,uint32(l0)+92)=ac
ad=k+32
aE=bw+104
iO= *_i32(a,uint32(l0)+96)
cg=ac+iO
iP=m.G0
g=iP-192
m.G0=g
eV=e+3420
a1=1
iQ=int32(*(*uint8)(unsafe.Add(a,_consts[293])))
eW=int32(*_u8(a,uint32(eV+iQ*33+cg*11)))
eX=int32(*_u16(a,uint32(c)+2))
a2=15
P:iR=int32(*_u8(a,uint32(a2)+uint32(_consts[294])))
eY=int32(*_i16(a,uint32(ad+iR<<1)))
if uint32(int32(uint32(eX*eX)>>2))<uint32(eY*eY){ch=a2
goto Q
}
if uint32(a1)<uint32(a2){a2=a2-1
goto P
}
ch=eU
Q:ci= *_i32(a,uint32(e+21768+cg<<2))
R=base.I64_extend_i32_s(bu)
if cg!=0{goto R
}
*_i32(a,uint32(g)+8)=ci
kx=int64(*_u16(a,uint32((eW^255)<<1)+uint32(_consts[295])))
bH=kx*R
S: *_i64(a,uint32(g))=bH
ky=int64(*_u16(a,uint32(eW<<1)+uint32(_consts[295])))
*_i32(a,uint32(g)+24)=ci
*_i64(a,uint32(g)+16)=bH
eZ=ch+base.B2i32(ch<15)
if eZ<a1{goto T
}
cj= -1
ck=a1
cl=g
cm=g- -64|8
cn=cj
co=g+32
cp=e+21780
dr=bH
ds=R*ky
cq=cj
cr=cj
C=ck
p=cl
D=cm
a3=cn
E=co
bz=cp
g8=dr
au=ds
a4=cq
a5=cr
U:e1=2
iS=int32(*_u8(a,uint32(C)+uint32(_consts[294])))
aF=iS<<1
cs=int32(*_i16(a,uint32(ad+aF)))
e2=cs>>31
iT=int32(*_u16(a,uint32(aF+(j+600))))
e3=cs^e2-e2+iT
iU=int32(*_u16(a,uint32(aF+(j+440))))
e4=e3*iU
F=int32(uint32(e4)>>17)
if uint32(e1)<=uint32(F){goto V
}
ct=F
W:iV= *_i32(a,uint32(bz+ct<<2))
*_i32(a,uint32(E)+8)=iV
e5=2047
cu=int32(uint32(e4+65536)>>17)
if uint32(e5)<=uint32(cu){goto X
}
e6=cu
Y:e7=e3<<1
iW=int32(*_u8(a,uint32(C)+uint32(_consts[293])))
e8=eV+iW*33
e9=int32(uint32(cs&32768)>>15)
fa=int32(*_u16(a,uint32(aF+c)))
fb=2047
if uint32(fb)<=uint32(F){goto Z
}
aG=F
aa:if uint32(cu)<uint32(aG){goto ab
}
*_u16(a,uint32(D+2))=uint16(aG)
fc=1
*_u8(a,uint32(D+fc))=uint8(e9)
kz= *_i64(a,uint32(p)+16)
fd=int32(*_u16(a,uint32(aG<<(uint(fc)%32))+uint32(_consts[296])))
fe=67
if uint32(fe)<=uint32(F){goto ac
}
ff=F
ad:fg=ff<<1
iX= *_i32(a,uint32(p)+24)
iY=int32(*_u16(a,uint32(fg+iX)))
dt=kz+base.I64_extend_i32_u(fd+iY)*R
iZ= *_i32(a,uint32(p)+8)
i0=int32(*_u16(a,uint32(iZ+fg)))
du=base.I64_extend_i32_u(i0+fd)*R+g8
fh=base.B2i32(dt<du)
*_u8(a,uint32(D))=uint8(fh)
i1=int32(*_u16(a,uint32(aF)+uint32(_consts[297])))
fi=aG*fa
if dt<du{goto ae
}
ha=du
af:av=base.I64_extend_i32_s(i1*((fi-e7)*fi))<<8+ha
*_i64(a,uint32(E))=av
if F==0{ae=a3
br=av
t=au
af=a4
ag=a5
goto c
}
if au<=av{ae=a3
br=av
t=au
af=a4
ag=a5
goto c
}
if uint32(C)<=14{goto ag
}
hb=0
ah:hc=hb+av
if au<=hc{ae=a3
br=av
t=au
af=a4
ag=a5
goto c
}
ae=C
br=av
t=hc
af=0
ag=fh
c:fj=2
ah=aG+1
if uint32(fj)<=uint32(ah){goto ai
}
cv=ah
aj:i3= *_i32(a,uint32(bz+cv<<2))
*_i32(a,uint32(E)+24)=i3
if uint32(F)<uint32(e6){goto ak
}
*_i64(a,uint32(E)+16)=36028797018963967
a6=ae
bI=t
a7=af
a8=ag
g:fq=C+1
if eZ+1!=fq{ck=fq
cl=E
cm=D+8
cn=a6
co=p
cp=bz+12
dr=br
ds=bI
cq=a7
cr=a8
C=ck
p=cl
D=cm
a3=cn
E=co
bz=cp
g8=dr
au=ds
a4=cq
a5=cr
goto U
}
aH=a6
cw=a7
fr=a8
al:S=0
*_i64(a,uint32(ad)+24)=S
*_i64(a,uint32(ad)+18)=S
*_i64(a,uint32(ad)+10)=S
*_i64(a,uint32(ad)+2)=S
*_i64(a,uint32(aE)+24)=S
*_i64(a,uint32(aE)+18)=S
*_i64(a,uint32(aE)+10)=S
*_i64(a,uint32(aE)+2)=S
fs=0
if aH== -1{aI=fs
goto k
}
ft=g- -64+aH<<3
*_u8(a,uint32(ft+cw<<2))=uint8(fr)
if aH<a1{aI=fs
goto k
}
fu=0
cx=ft
cy=aE+aH<<1
bA=aH
fv=cw
am:fw=2
cz=cx+fv<<(uint(fw)%32)
cA=int32(*_i16(a,uint32(cz+fw)))
ja=int32(*_u8(a,uint32(cz+1)))
if ja!=0{goto an
}
cB=cA
ao: *_u16(a,uint32(cy))=uint16(cB)
jb=int32(*_u8(a,uint32(bA)+uint32(_consts[294])))
fx=1
fy=jb<<(uint(fx)%32)
jc=int32(*_u16(a,uint32(c+fy)))
jd=jc*cB
*_u16(a,uint32(ad+fy))=uint16(jd)
fz=fu|cA
je=int32(*_i8(a,uint32(cz)))
if a1<bA{fu=fz
cx=cx-8
cy=cy-2
bA=bA-fx
fv=je
goto am
}
aI=base.B2i32(fz!=0)
k:m.G0=g+192
*_i32(a,uint32(aS))=aI
fA=0
*_u16(a,uint32(aE))=uint16(fA)
*_i32(a,uint32(l0)+96)=aI
ai=k- -64
aJ=bw+136
jf= *_i32(a,uint32(l0)+100)
cC=aI+jf
jg=m.G0
h=jg-192
m.G0=h
fB=e+3420
a9=1
jh=int32(*(*uint8)(unsafe.Add(a,_consts[293])))
fC=int32(*_u8(a,uint32(fB+jh*33+cC*11)))
fD=int32(*_u16(a,uint32(c)+2))
ba=15
ap:ji=int32(*_u8(a,uint32(ba)+uint32(_consts[294])))
fE=int32(*_i16(a,uint32(ai+ji<<1)))
if uint32(int32(uint32(fD*fD)>>2))<uint32(fE*fE){cD=ba
goto aq
}
if uint32(a9)<uint32(ba){ba=ba-1
goto ap
}
cD=fA
aq:cE= *_i32(a,uint32(e+21768+cC<<2))
T=base.I64_extend_i32_s(bu)
if cC!=0{goto ar
}
*_i32(a,uint32(h)+8)=cE
kE=int64(*_u16(a,uint32((fC^255)<<1)+uint32(_consts[295])))
bJ=kE*T
as: *_i64(a,uint32(h))=bJ
kF=int64(*_u16(a,uint32(fC<<1)+uint32(_consts[295])))
*_i32(a,uint32(h)+24)=cE
*_i64(a,uint32(h)+16)=bJ
fF=cD+base.B2i32(cD<15)
if fF<a9{goto at
}
cF= -1
cG=a9
cH=h
cI=h- -64|8
cJ=cF
cK=h+32
cL=e+21780
dy=bJ
dz=T*kF
cM=cF
cN=cF
G=cG
q=cH
H=cI
bb=cJ
I=cK
bB=cL
hg=dy
aw=dz
bc=cM
bd=cN
au:fH=2
jj=int32(*_u8(a,uint32(G)+uint32(_consts[294])))
aK=jj<<1
cO=int32(*_i16(a,uint32(ai+aK)))
fI=cO>>31
jk=int32(*_u16(a,uint32(aK+(j+600))))
fJ=cO^fI-fI+jk
jl=int32(*_u16(a,uint32(aK+(j+440))))
fK=fJ*jl
J=int32(uint32(fK)>>17)
if uint32(fH)<=uint32(J){goto av
}
cP=J
aw:jm= *_i32(a,uint32(bB+cP<<2))
*_i32(a,uint32(I)+8)=jm
fL=2047
cQ=int32(uint32(fK+65536)>>17)
if uint32(fL)<=uint32(cQ){goto ax
}
fM=cQ
ay:fN=fJ<<1
jn=int32(*_u8(a,uint32(G)+uint32(_consts[293])))
fO=fB+jn*33
fP=int32(uint32(cO&32768)>>15)
fQ=int32(*_u16(a,uint32(aK+c)))
fR=2047
if uint32(fR)<=uint32(J){goto az
}
aL=J
aA:if uint32(cQ)<uint32(aL){goto aB
}
*_u16(a,uint32(H+2))=uint16(aL)
fS=1
*_u8(a,uint32(H+fS))=uint8(fP)
kG= *_i64(a,uint32(q)+16)
fT=int32(*_u16(a,uint32(aL<<(uint(fS)%32))+uint32(_consts[296])))
fU=67
if uint32(fU)<=uint32(J){goto aC
}
fV=J
aD:fW=fV<<1
jo= *_i32(a,uint32(q)+24)
jp=int32(*_u16(a,uint32(fW+jo)))
dA=kG+base.I64_extend_i32_u(fT+jp)*T
jq= *_i32(a,uint32(q)+8)
jr=int32(*_u16(a,uint32(jq+fW)))
dB=base.I64_extend_i32_u(jr+fT)*T+hg
fX=base.B2i32(dA<dB)
*_u8(a,uint32(H))=uint8(fX)
js=int32(*_u16(a,uint32(aK)+uint32(_consts[297])))
fY=aL*fQ
if dA<dB{goto aE
}
hi=dB
aF:ax=base.I64_extend_i32_s(js*((fY-fN)*fY))<<8+hi
*_i64(a,uint32(I))=ax
if J==0{aj=bb
bs=ax
u=aw
ak=bc
al=bd
goto d
}
if aw<=ax{aj=bb
bs=ax
u=aw
ak=bc
al=bd
goto d
}
if uint32(G)<=14{goto aG
}
hj=0
aH:hk=hj+ax
if aw<=hk{aj=bb
bs=ax
u=aw
ak=bc
al=bd
goto d
}
aj=G
bs=ax
u=hk
ak=0
al=fX
d:fZ=2
am=aL+1
if uint32(fZ)<=uint32(am){goto aI
}
cR=am
aJ:ju= *_i32(a,uint32(bB+cR<<2))
*_i32(a,uint32(I)+24)=ju
if uint32(J)<uint32(fM){goto aK
}
*_i64(a,uint32(I)+16)=36028797018963967
be=aj
bK=u
bf=ak
bg=al
h:f6=G+1
if fF+1!=f6{cG=f6
cH=I
cI=H+8
cJ=be
cK=q
cL=bB+12
dy=bs
dz=bK
cM=bf
cN=bg
G=cG
q=cH
H=cI
bb=cJ
I=cK
bB=cL
hg=dy
aw=dz
bc=cM
bd=cN
goto au
}
aM=be
cS=bf
f7=bg
aL:U=0
*_i64(a,uint32(ai)+24)=U
*_i64(a,uint32(ai)+18)=U
*_i64(a,uint32(ai)+10)=U
*_i64(a,uint32(ai)+2)=U
*_i64(a,uint32(aJ)+24)=U
*_i64(a,uint32(aJ)+18)=U
*_i64(a,uint32(aJ)+10)=U
*_i64(a,uint32(aJ)+2)=U
f8=0
if aM== -1{aN=f8
goto l
}
f9=h- -64+aM<<3
*_u8(a,uint32(f9+cS<<2))=uint8(f7)
if aM<a9{aN=f8
goto l
}
ga=0
cT=f9
cU=aJ+aM<<1
bC=aM
gb=cS
aM:gc=2
cV=cT+gb<<(uint(gc)%32)
cW=int32(*_i16(a,uint32(cV+gc)))
jB=int32(*_u8(a,uint32(cV+1)))
if jB!=0{goto aN
}
cX=cW
aO: *_u16(a,uint32(cU))=uint16(cX)
jC=int32(*_u8(a,uint32(bC)+uint32(_consts[294])))
gd=1
ge=jC<<(uint(gd)%32)
jD=int32(*_u16(a,uint32(c+ge)))
jE=jD*cX
*_u16(a,uint32(ai+ge))=uint16(jE)
gf=ga|cW
jF=int32(*_i8(a,uint32(cV)))
if a9<bC{ga=gf
cT=cT-8
cU=cU-2
bC=bC-gd
gb=jF
goto aM
}
aN=base.B2i32(gf!=0)
l:m.G0=h+192
*_i32(a,uint32(aS))=aN
gg=0
*_u16(a,uint32(aJ))=uint16(gg)
*_i32(a,uint32(l0)+100)=aN
an=k+96
aO=bw+168
jG= *_i32(a,uint32(l0)+104)
cY=aN+jG
jH=m.G0
i=jH-192
m.G0=i
gh=e+3420
bh=1
jI=int32(*(*uint8)(unsafe.Add(a,_consts[293])))
gi=int32(*_u8(a,uint32(gh+jI*33+cY*11)))
gj=int32(*_u16(a,uint32(c)+2))
bi=15
aP:jJ=int32(*_u8(a,uint32(bi)+uint32(_consts[294])))
gk=int32(*_i16(a,uint32(an+jJ<<1)))
if uint32(int32(uint32(gj*gj)>>2))<uint32(gk*gk){cZ=bi
goto aQ
}
if uint32(bh)<uint32(bi){bi=bi-1
goto aP
}
cZ=gg
aQ:c0= *_i32(a,uint32(e+21768+cY<<2))
V=base.I64_extend_i32_s(bu)
if cY!=0{goto aR
}
*_i32(a,uint32(i)+8)=c0
kL=int64(*_u16(a,uint32((gi^255)<<1)+uint32(_consts[295])))
bL=kL*V
aS: *_i64(a,uint32(i))=bL
kM=int64(*_u16(a,uint32(gi<<1)+uint32(_consts[295])))
*_i32(a,uint32(i)+24)=c0
*_i64(a,uint32(i)+16)=bL
gl=cZ+base.B2i32(cZ<15)
if gl<bh{goto aT
}
c1= -1
c2=bh
c3=i
c4=i- -64|8
c5=c1
c6=i+32
c7=e+21780
dF=bL
dG=V*kM
c8=c1
c9=c1
K=c2
r=c3
L=c4
bj=c5
N=c6
bD=c7
ho=dF
ay=dG
bk=c8
bl=c9
aU:gn=2
jK=int32(*_u8(a,uint32(K)+uint32(_consts[294])))
aP=jK<<1
da=int32(*_i16(a,uint32(an+aP)))
gp=da>>31
jL=int32(*_u16(a,uint32(aP+(j+600))))
gq=da^gp-gp+jL
jM=int32(*_u16(a,uint32(aP+(j+440))))
gr=gq*jM
O=int32(uint32(gr)>>17)
if uint32(gn)<=uint32(O){goto aV
}
db=O
aW:jN= *_i32(a,uint32(bD+db<<2))
*_i32(a,uint32(N)+8)=jN
gs=2047
dc=int32(uint32(gr+65536)>>17)
if uint32(gs)<=uint32(dc){goto aX
}
gt=dc
aY:gu=gq<<1
jO=int32(*_u8(a,uint32(K)+uint32(_consts[293])))
gv=gh+jO*33
gw=int32(uint32(da&32768)>>15)
gx=int32(*_u16(a,uint32(aP+c)))
gy=2047
if uint32(gy)<=uint32(O){goto aZ
}
aQ=O
a0:if uint32(dc)<uint32(aQ){goto a1
}
*_u16(a,uint32(L+2))=uint16(aQ)
gz=1
*_u8(a,uint32(L+gz))=uint8(gw)
kN= *_i64(a,uint32(r)+16)
gA=int32(*_u16(a,uint32(aQ<<(uint(gz)%32))+uint32(_consts[296])))
gB=67
if uint32(gB)<=uint32(O){goto a2
}
gC=O
a3:gD=gC<<1
jP= *_i32(a,uint32(r)+24)
jQ=int32(*_u16(a,uint32(gD+jP)))
dH=kN+base.I64_extend_i32_u(gA+jQ)*V
jR= *_i32(a,uint32(r)+8)
jS=int32(*_u16(a,uint32(jR+gD)))
dI=base.I64_extend_i32_u(jS+gA)*V+ho
gE=base.B2i32(dH<dI)
*_u8(a,uint32(L))=uint8(gE)
jT=int32(*_u16(a,uint32(aP)+uint32(_consts[297])))
gF=aQ*gx
if dH<dI{goto a4
}
hq=dI
a5:az=base.I64_extend_i32_s(jT*((gF-gu)*gF))<<8+hq
*_i64(a,uint32(N))=az
if O==0{ao=bj
bt=az
v=ay
ap=bk
aq=bl
goto e
}
if ay<=az{ao=bj
bt=az
v=ay
ap=bk
aq=bl
goto e
}
if uint32(K)<=14{goto a6
}
hr=0
a7:hs=hr+az
if ay<=hs{ao=bj
bt=az
v=ay
ap=bk
aq=bl
goto e
}
ao=K
bt=az
v=hs
ap=0
aq=gE
e:gG=2
ar=aQ+1
if uint32(gG)<=uint32(ar){goto a8
}
dd=ar
a9:jV= *_i32(a,uint32(bD+dd<<2))
*_i32(a,uint32(N)+24)=jV
if uint32(O)<uint32(gt){goto ba
}
*_i64(a,uint32(N)+16)=36028797018963967
bm=ao
bM=v
bn=ap
bo=aq
i:gN=K+1
if gl+1!=gN{c2=gN
c3=N
c4=L+8
c5=bm
c6=r
c7=bD+12
dF=bt
dG=bM
c8=bn
c9=bo
K=c2
r=c3
L=c4
bj=c5
N=c6
bD=c7
ho=dF
ay=dG
bk=c8
bl=c9
goto aU
}
aR=bm
de=bn
gO=bo
bb:W=0
*_i64(a,uint32(an)+24)=W
*_i64(a,uint32(an)+18)=W
*_i64(a,uint32(an)+10)=W
*_i64(a,uint32(an)+2)=W
*_i64(a,uint32(aO)+24)=W
*_i64(a,uint32(aO)+18)=W
*_i64(a,uint32(aO)+10)=W
*_i64(a,uint32(aO)+2)=W
gP=0
if aR== -1{bp=gP
goto m
}
gQ=i- -64+aR<<3
*_u8(a,uint32(gQ+de<<2))=uint8(gO)
if aR<bh{bp=gP
goto m
}
gR=0
df=gQ
dg=aO+aR<<1
bE=aR
gS=de
bc:gT=2
dh=df+gS<<(uint(gT)%32)
di=int32(*_i16(a,uint32(dh+gT)))
j2=int32(*_u8(a,uint32(dh+1)))
if j2!=0{goto bd
}
dj=di
be: *_u16(a,uint32(dg))=uint16(dj)
j3=int32(*_u8(a,uint32(bE)+uint32(_consts[294])))
gU=1
gV=j3<<(uint(gU)%32)
j4=int32(*_u16(a,uint32(c+gV)))
j5=j4*dj
*_u16(a,uint32(an+gV))=uint16(j5)
gW=gR|di
j6=int32(*_i8(a,uint32(dh)))
if bh<bE{gR=gW
df=df-8
dg=dg-2
bE=bE-gU
gS=j6
goto bc
}
bp=base.B2i32(gW!=0)
m:m.G0=i+192
*_i32(a,uint32(aS))=bp
j7=0
*_u16(a,uint32(aO))=uint16(j7)
*_i32(a,uint32(l0)+104)=bp
gX=int32(int64(int32(int64(int32(int64(int32(int64(ac<<(uint(X)%32))|int64(ee)))|int64(aI<<(uint(X+1)%32))))|int64(aN<<(uint(X+2)%32))))|int64(bp<<(uint(X+3)%32)))
gY=bv+128
if gY!=512{X=X+4
ed=ac
bv=gY
ee=gX
goto o
}
gZ=gX
bf:j8= *(*int32)(unsafe.Add(a,_consts[298]))
m.T0[j8].(func(*base.Module,int32,int32))(m,b,b+32)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
ka= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[ka].(func(*base.Module,int32,int32,int32,int32))(m,l,b+32,l2,1)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
kc= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[kc].(func(*base.Module,int32,int32,int32,int32))(m,dN,bN,l2+8,1)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
ke= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[ke].(func(*base.Module,int32,int32,int32,int32))(m,dP,bO,l2+128,1)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
kg= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[kg].(func(*base.Module,int32,int32,int32,int32))(m,dR,bP,l2+136,1)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
ki= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[ki].(func(*base.Module,int32,int32,int32,int32))(m,dT,bQ,l2+256,1)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
kk= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[kk].(func(*base.Module,int32,int32,int32,int32))(m,dV,bR,l2+264,1)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
km= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[km].(func(*base.Module,int32,int32,int32,int32))(m,dX,bS,l2+384,1)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
ko= *(*int32)(unsafe.Add(a,_consts[299]))
m.T0[ko].(func(*base.Module,int32,int32,int32,int32))(m,dZ,bT,l2+392,1)
a=m.M
kp=m.ExcPending
if kp==0{m.G0=b+544
return gZ
}
a:return 0
n:d1=0
*_u16(a,uint32(b)+32)=uint16(d1)
*_u16(a,uint32(b)+64)=uint16(d1)
hX= *(*int32)(unsafe.Add(a,_consts[300]))
hY=m.T0[hX].(func(*base.Module,int32,int32,int32)int32)(m,b+32,l1+72,c)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
d2=0
*_u16(a,uint32(b)+96)=uint16(d2)
*_u16(a,uint32(b)+128)=uint16(d2)
h0= *(*int32)(unsafe.Add(a,_consts[300]))
h1=m.T0[h0].(func(*base.Module,int32,int32,int32)int32)(m,bN,l1+136,c)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
d3=0
*_u16(a,uint32(b)+160)=uint16(d3)
*_u16(a,uint32(b)+192)=uint16(d3)
h3= *(*int32)(unsafe.Add(a,_consts[300]))
h4=m.T0[h3].(func(*base.Module,int32,int32,int32)int32)(m,bO,l1+200,c)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
d4=0
*_u16(a,uint32(b)+224)=uint16(d4)
*_u16(a,uint32(b)+256)=uint16(d4)
h6= *(*int32)(unsafe.Add(a,_consts[300]))
h7=m.T0[h6].(func(*base.Module,int32,int32,int32)int32)(m,bP,l1+264,c)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
d5=0
*_u16(a,uint32(b)+288)=uint16(d5)
*_u16(a,uint32(b)+320)=uint16(d5)
h9= *(*int32)(unsafe.Add(a,_consts[300]))
ia=m.T0[h9].(func(*base.Module,int32,int32,int32)int32)(m,bQ,l1+328,c)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
d6=0
*_u16(a,uint32(b)+352)=uint16(d6)
*_u16(a,uint32(b)+384)=uint16(d6)
ic= *(*int32)(unsafe.Add(a,_consts[300]))
id=m.T0[ic].(func(*base.Module,int32,int32,int32)int32)(m,bR,l1+392,c)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
d7=0
*_u16(a,uint32(b)+416)=uint16(d7)
*_u16(a,uint32(b)+448)=uint16(d7)
ig= *(*int32)(unsafe.Add(a,_consts[300]))
ih=m.T0[ig].(func(*base.Module,int32,int32,int32)int32)(m,bS,l1+456,c)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
d8=0
*_u16(a,uint32(b)+480)=uint16(d8)
*_u16(a,uint32(b)+512)=uint16(d8)
ij= *(*int32)(unsafe.Add(a,_consts[300]))
ik=m.T0[ij].(func(*base.Module,int32,int32,int32)int32)(m,bT,l1+520,c)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
gZ=hY|h1<<2|h4<<4|h7<<6|ia<<8|id<<10|ih<<12|ik<<14|d0
goto bf
r: *_i32(a,uint32(f)+8)=bW
bF=0
goto s
t:ek= -1
aD=ek
ca=ek
eL=255
goto L
v:b7=el
goto w
x:eq=ep
goto y
z:aC=ev
goto A
B:g1=36028797018963967
*_i64(a,uint32(A))=g1
Y=aV
bq=g1
s=as
Z=aW
aa=aX
goto b
C:ez=ey
goto D
E:g2=dm
goto F
G:iB=int32(*_u8(a,uint32(es+b7*11)))
kt=int64(*_u16(a,uint32(iB<<1)+uint32(_consts[295])))
g3=kt*P
goto H
I:b9=eD
goto J
K: *_u16(a,uint32(z+6))=uint16(ab)
*_u8(a,uint32(z+5))=uint8(et)
ku= *_i64(a,uint32(o)+16)
eE=int32(*_u16(a,uint32(ab<<1)+uint32(_consts[296])))
eF=67
if uint32(eF)<=uint32(ab){goto bg
}
eG=ab
bh:eH=eG<<1
iD= *_i32(a,uint32(o)+24)
iE=int32(*_u16(a,uint32(eH+iD)))
do=ku+base.I64_extend_i32_u(eE+iE)*P
kv= *_i64(a,uint32(o))
iF= *_i32(a,uint32(o)+8)
iG=int32(*_u16(a,uint32(iF+eH)))
dp=kv+base.I64_extend_i32_u(iG+eE)*P
eI=base.B2i32(do<dp)
*_u8(a,uint32(z+4))=uint8(eI)
iH=int32(*_u16(a,uint32(aB)+uint32(_consts[297])))
eJ=ab*eu
if do<dp{goto bi
}
g5=dp
bj:dq=base.I64_extend_i32_s(iH*((eJ-er)*eJ))<<8+g5
*_i64(a,uint32(A)+16)=dq
if s<=dq{aY=Y
bG=s
aZ=Z
a0=aa
goto f
}
if uint32(y)<=14{goto bk
}
g6=0
bl:g7=g6+dq
if s<=g7{aY=Y
bG=s
aZ=Z
a0=aa
goto f
}
aY=y
bG=g7
aZ=1
a0=eI
goto f
bg:eG=eF
goto bh
bi:g5=do
goto bj
bk:iI=int32(*_u8(a,uint32(es+b9*11)))
kw=int64(*_u16(a,uint32(iI<<1)+uint32(_consts[295])))
g6=kw*P
goto bl
N:cf=0-ce
goto O
R: *_i32(a,uint32(g)+8)=ci
bH=0
goto S
T:e0= -1
aH=e0
cw=e0
fr=255
goto al
V:ct=e1
goto W
X:e6=e5
goto Y
Z:aG=fb
goto aa
ab:g9=36028797018963967
*_i64(a,uint32(E))=g9
ae=a3
br=g9
t=au
af=a4
ag=a5
goto c
ac:ff=fe
goto ad
ae:ha=dt
goto af
ag:i2=int32(*_u8(a,uint32(e8+ct*11)))
kA=int64(*_u16(a,uint32(i2<<1)+uint32(_consts[295])))
hb=kA*R
goto ah
ai:cv=fj
goto aj
ak: *_u16(a,uint32(D+6))=uint16(ah)
*_u8(a,uint32(D+5))=uint8(e9)
kB= *_i64(a,uint32(p)+16)
fk=int32(*_u16(a,uint32(ah<<1)+uint32(_consts[296])))
fl=67
if uint32(fl)<=uint32(ah){goto bm
}
fm=ah
bn:fn=fm<<1
i4= *_i32(a,uint32(p)+24)
i5=int32(*_u16(a,uint32(fn+i4)))
dv=kB+base.I64_extend_i32_u(fk+i5)*R
kC= *_i64(a,uint32(p))
i6= *_i32(a,uint32(p)+8)
i7=int32(*_u16(a,uint32(i6+fn)))
dw=kC+base.I64_extend_i32_u(i7+fk)*R
fo=base.B2i32(dv<dw)
*_u8(a,uint32(D+4))=uint8(fo)
i8=int32(*_u16(a,uint32(aF)+uint32(_consts[297])))
fp=ah*fa
if dv<dw{goto bo
}
hd=dw
bp:dx=base.I64_extend_i32_s(i8*((fp-e7)*fp))<<8+hd
*_i64(a,uint32(E)+16)=dx
if t<=dx{a6=ae
bI=t
a7=af
a8=ag
goto g
}
if uint32(C)<=14{goto bq
}
he=0
br:hf=he+dx
if t<=hf{a6=ae
bI=t
a7=af
a8=ag
goto g
}
a6=C
bI=hf
a7=1
a8=fo
goto g
bm:fm=fl
goto bn
bo:hd=dv
goto bp
bq:i9=int32(*_u8(a,uint32(e8+cv*11)))
kD=int64(*_u16(a,uint32(i9<<1)+uint32(_consts[295])))
he=kD*R
goto br
an:cB=0-cA
goto ao
ar: *_i32(a,uint32(h)+8)=cE
bJ=0
goto as
at:fG= -1
aM=fG
cS=fG
f7=255
goto aL
av:cP=fH
goto aw
ax:fM=fL
goto ay
az:aL=fR
goto aA
aB:hh=36028797018963967
*_i64(a,uint32(I))=hh
aj=bb
bs=hh
u=aw
ak=bc
al=bd
goto d
aC:fV=fU
goto aD
aE:hi=dA
goto aF
aG:jt=int32(*_u8(a,uint32(fO+cP*11)))
kH=int64(*_u16(a,uint32(jt<<1)+uint32(_consts[295])))
hj=kH*T
goto aH
aI:cR=fZ
goto aJ
aK: *_u16(a,uint32(H+6))=uint16(am)
*_u8(a,uint32(H+5))=uint8(fP)
kI= *_i64(a,uint32(q)+16)
f0=int32(*_u16(a,uint32(am<<1)+uint32(_consts[296])))
f1=67
if uint32(f1)<=uint32(am){goto bs
}
f2=am
bt:f3=f2<<1
jv= *_i32(a,uint32(q)+24)
jw=int32(*_u16(a,uint32(f3+jv)))
dC=kI+base.I64_extend_i32_u(f0+jw)*T
kJ= *_i64(a,uint32(q))
jx= *_i32(a,uint32(q)+8)
jy=int32(*_u16(a,uint32(jx+f3)))
dD=kJ+base.I64_extend_i32_u(jy+f0)*T
f4=base.B2i32(dC<dD)
*_u8(a,uint32(H+4))=uint8(f4)
jz=int32(*_u16(a,uint32(aK)+uint32(_consts[297])))
f5=am*fQ
if dC<dD{goto bu
}
hl=dD
bv:dE=base.I64_extend_i32_s(jz*((f5-fN)*f5))<<8+hl
*_i64(a,uint32(I)+16)=dE
if u<=dE{be=aj
bK=u
bf=ak
bg=al
goto h
}
if uint32(G)<=14{goto bw
}
hm=0
bx:hn=hm+dE
if u<=hn{be=aj
bK=u
bf=ak
bg=al
goto h
}
be=G
bK=hn
bf=1
bg=f4
goto h
bs:f2=f1
goto bt
bu:hl=dC
goto bv
bw:jA=int32(*_u8(a,uint32(fO+cR*11)))
kK=int64(*_u16(a,uint32(jA<<1)+uint32(_consts[295])))
hm=kK*T
goto bx
aN:cX=0-cW
goto aO
aR: *_i32(a,uint32(i)+8)=c0
bL=0
goto aS
aT:gm= -1
aR=gm
de=gm
gO=255
goto bb
aV:db=gn
goto aW
aX:gt=gs
goto aY
aZ:aQ=gy
goto a0
a1:hp=36028797018963967
*_i64(a,uint32(N))=hp
ao=bj
bt=hp
v=ay
ap=bk
aq=bl
goto e
a2:gC=gB
goto a3
a4:hq=dH
goto a5
a6:jU=int32(*_u8(a,uint32(gv+db*11)))
kO=int64(*_u16(a,uint32(jU<<1)+uint32(_consts[295])))
hr=kO*V
goto a7
a8:dd=gG
goto a9
ba: *_u16(a,uint32(L+6))=uint16(ar)
*_u8(a,uint32(L+5))=uint8(gw)
kP= *_i64(a,uint32(r)+16)
gH=int32(*_u16(a,uint32(ar<<1)+uint32(_consts[296])))
gI=67
if uint32(gI)<=uint32(ar){goto by
}
gJ=ar
bz:gK=gJ<<1
jW= *_i32(a,uint32(r)+24)
jX=int32(*_u16(a,uint32(gK+jW)))
dJ=kP+base.I64_extend_i32_u(gH+jX)*V
kQ= *_i64(a,uint32(r))
jY= *_i32(a,uint32(r)+8)
jZ=int32(*_u16(a,uint32(jY+gK)))
dK=kQ+base.I64_extend_i32_u(jZ+gH)*V
gL=base.B2i32(dJ<dK)
*_u8(a,uint32(L+4))=uint8(gL)
j0=int32(*_u16(a,uint32(aP)+uint32(_consts[297])))
gM=ar*gx
if dJ<dK{goto bA
}
ht=dK
bB:dL=base.I64_extend_i32_s(j0*((gM-gu)*gM))<<8+ht
*_i64(a,uint32(N)+16)=dL
if v<=dL{bm=ao
bM=v
bn=ap
bo=aq
goto i
}
if uint32(K)<=14{goto bC
}
hu=0
bD:hv=hu+dL
if v<=hv{bm=ao
bM=v
bn=ap
bo=aq
goto i
}
bm=K
bM=hv
bn=1
bo=gL
goto i
by:gJ=gI
goto bz
bA:ht=dJ
goto bB
bC:j1=int32(*_u8(a,uint32(gv+dd*11)))
kR=int64(*_u16(a,uint32(j1<<1)+uint32(_consts[295])))
hu=kR*V
goto bD
bd:dj=0-di
goto be
}
func Fn30623(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aR,q,aS,aT,aU,aV,J,f,g,aW,b,r,K,h,d,L int32
var N,s,aX,aY,aZ,a0,a1,a2,a3,i,p,O,a4,a5,j,P int32
var Q,a6,R,S,T,a7,a8,U,w,a9,ba,V,W,x,X,bb int32
var bc,Y,y,bd,Z,z,aa,be,bf,ab,bg,bh,ac,ad,ae,af int32
var t,ag,ah,ai,aj,ak,al,A,am,B,an,ao,ap,aq,ar,as int32
var C,D,bi,c,e,E,at,u,bj,bk,bl,bm,bn,bo,k,o int32
var au,av,aw,ax,ay,F,az,G,aA,aB,aC,aD,l,n,bp,bq int32
var aE,v,aF,aG,H,aH,aI,aJ,aK,br,bs,I,aL,bt,bu,aM int32
var aN,bv,bw,aO,aP,aQ int32
aR=m.G0
q=aR-256
m.G0=q
aS= *_i32(a,uint32(l0)+324)
aT= *_i32(a,uint32(l0)+420)
aU= *_i32(a,uint32(aT)+124)
if aU==8{goto c
}
f=1
d:g=aS+4096
aW= *_i32(a,uint32(l1)+80)
b=l2
r=0
K=9
e:h=r+aW
d=r+q
L=int32(*_i16(a,uint32(b+16)))
N=int32(*_u16(a,uint32(b+32)))
if(L|N)&65535!=0{p=N
goto a
}
s=0
aX=int32(*_u16(a,uint32(b+48)))
if aX!=0{p=s
goto a
}
aY=int32(*_u16(a,uint32(b- -64)))
if aY!=0{p=s
goto a
}
aZ=int32(*_u16(a,uint32(b+80)))
if aZ!=0{p=s
goto a
}
a0=int32(*_u16(a,uint32(b+96)))
if a0!=0{p=s
goto a
}
a1=int32(*_u16(a,uint32(b+112)))
if a1!=0{p=s
goto a
}
a2= *_i32(a,uint32(h))
a3=int32(*_i16(a,uint32(b)))
i=a2*(f*a3)>>12
*_i32(a,uint32(d))=i
*_i32(a,uint32(d+192))=i
*_i32(a,uint32(d+160))=i
*_i32(a,uint32(d+128))=i
*_i32(a,uint32(d+96))=i
*_i32(a,uint32(d- -64))=i
*_i32(a,uint32(d+32))=i
ap=i
aq=224
f: *_i32(a,uint32(q+(aq+r)))=ap
ar=1
as=K-ar
if uint32(ar)<uint32(as){b=b+2
r=r+4
K=as
goto e
}
C=0
D=l3
g:bi= *_i32(a,uint32(D))
c=bi+l4<<1
e=C+q
E= *_i32(a,uint32(e+4))
at= *_i32(a,uint32(e+8))
if E|at!=0{o=at
goto b
}
u=0
bj= *_i32(a,uint32(e+12))
if bj!=0{o=u
goto b
}
bk= *_i32(a,uint32(e+16))
if bk!=0{o=u
goto b
}
bl= *_i32(a,uint32(e+20))
if bl!=0{o=u
goto b
}
bm= *_i32(a,uint32(e+24))
if bm!=0{o=u
goto b
}
bn= *_i32(a,uint32(e+28))
if bn!=0{o=u
goto b
}
bo= *_i32(a,uint32(e))
k=int32(*_u16(a,uint32(g+int32(uint32(bo)>>3)&32766)))
*_u16(a,uint32(c)+12)=uint16(k)
*_u16(a,uint32(c)+10)=uint16(k)
*_u16(a,uint32(c)+8)=uint16(k)
*_u16(a,uint32(c)+6)=uint16(k)
*_u16(a,uint32(c)+4)=uint16(k)
*_u16(a,uint32(c)+2)=uint16(k)
*_u16(a,uint32(c))=uint16(k)
aO=k
aP=14
h: *_u16(a,uint32(c+aP))=uint16(aO)
aQ=C+32
if aQ!=256{C=aQ
D=D+4
goto g
}
m.G0=q+256
return
c:aV= *_i32(a,uint32(l0)+212)
if aV==12{goto i
}
J=1
j:f=J
goto d
i:J=16
goto j
a:O=224
a4= *_i32(a,uint32(h+O))
a5=int32(*_i16(a,uint32(b+112)))
j=12
P=a4*(f*a5)>>(uint(j)%32)
Q=32
a6= *_i32(a,uint32(h+Q))
R=a6*(f*L)>>(uint(j)%32)
S=P+R
T=160
a7= *_i32(a,uint32(h+T))
a8=int32(*_i16(a,uint32(b+80)))
U=a7*(f*a8)>>(uint(j)%32)
w=96
a9= *_i32(a,uint32(h+w))
ba=int32(*_i16(a,uint32(b+48)))
V=a9*(f*ba)>>(uint(j)%32)
W=U+V
x=S+W
X=192
bb= *_i32(a,uint32(h+X))
bc=int32(*_i16(a,uint32(b+w)))
Y=bb*(f*bc)>>(uint(j)%32)
y= -64
bd= *_i32(a,uint32(h-y))
Z=bd*(f*base.I32_extend16_s(p))>>(uint(j)%32)
z=Y+Z
aa=128
be= *_i32(a,uint32(h+aa))
bf=int32(*_i16(a,uint32(b-y)))
ab=be*(f*bf)>>(uint(j)%32)
bg= *_i32(a,uint32(h))
bh=int32(*_i16(a,uint32(b)))
ac=bg*(f*bh)>>(uint(j)%32)
ad=ab+ac
ae=z+ad
*_i32(a,uint32(d))=x+ae
*_i32(a,uint32(d+O))=ae-x
af=362
t=8
ag=(Z-Y)*af>>(uint(t)%32)-z
ah=ac-ab
ai=ag+ah
aj=U-V
ak=R-P
al=(ak+aj)*473>>(uint(t)%32)
A=aj*-669>>(uint(t)%32)-x+al
*_i32(a,uint32(d+X))=ai-A
*_i32(a,uint32(d+Q))=A+ai
am=ah-ag
B=(S-W)*af>>(uint(t)%32)-A
*_i32(a,uint32(d+T))=am-B
*_i32(a,uint32(d-y))=B+am
an=B+(ak*277>>(uint(t)%32)-al)
ao=ad-z
*_i32(a,uint32(d+aa))=an+ao
ap=ao-an
aq=w
goto f
b:au= *_i32(a,uint32(e+28))
av=au+E
aw= *_i32(a,uint32(e+12))
ax= *_i32(a,uint32(e+20))
ay=aw+ax
F=av+ay
az= *_i32(a,uint32(e+24))
G=az+o
aA= *_i32(a,uint32(e+16))
aB= *_i32(a,uint32(e))
aC=aA+aB
aD=G+aC
l=3
n=32766
bp=int32(*_u16(a,uint32(g+int32(uint32(F+aD)>>(uint(l)%32))&n)))
*_u16(a,uint32(c))=uint16(bp)
bq=int32(*_u16(a,uint32(g+int32(uint32(aD-F)>>(uint(l)%32))&n)))
*_u16(a,uint32(c)+14)=uint16(bq)
aE=ax-aw
v=8
aF=E-au
aG=(aF+aE)*473>>(uint(v)%32)
H=aE*-669>>(uint(v)%32)-F+aG
aH=362
aI=(o-az)*aH>>(uint(v)%32)-G
aJ=aB-aA
aK=aI+aJ
br=int32(*_u16(a,uint32(g+int32(uint32(H+aK)>>(uint(l)%32))&n)))
*_u16(a,uint32(c)+2)=uint16(br)
bs=int32(*_u16(a,uint32(g+int32(uint32(aK-H)>>(uint(l)%32))&n)))
*_u16(a,uint32(c)+12)=uint16(bs)
I=(av-ay)*aH>>(uint(v)%32)-H
aL=aJ-aI
bt=int32(*_u16(a,uint32(g+int32(uint32(I+aL)>>(uint(l)%32))&n)))
*_u16(a,uint32(c)+4)=uint16(bt)
bu=int32(*_u16(a,uint32(g+int32(uint32(aL-I)>>(uint(l)%32))&n)))
*_u16(a,uint32(c)+10)=uint16(bu)
aM=I+(aF*277>>(uint(v)%32)-aG)
aN=aC-G
bv=int32(*_u16(a,uint32(g+int32(uint32(aM+aN)>>(uint(l)%32))&n)))
*_u16(a,uint32(c)+8)=uint16(bv)
bw=int32(*_u16(a,uint32(g+int32(uint32(aN-aM)>>(uint(l)%32))&n)))
aO=bw
aP=6
goto h
}
func Fn30631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aJ,t,aK,aL,h,u,b,j,J,aM,C,aN,v,D,aO,w int32
var aP,x,K,L,aQ,aR,k,N,aS,aT,O,E,P,Q,aU,aV int32
var l,aW,aX,y,R,S,T,aY,aZ,n,U,V,a0,a1,o,F int32
var W,X,c,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var d,i,G,a2,e,p,al,z,am,an,q,ao,r,H,ap,aq int32
var a3,ar,A,B,as,s,at,I,au,av,f,g,a4,a5,aw,ax int32
var ay,az,aA,a6,a7,aB,aC,aD,a8,a9,aE,aF,ba,bb,aG,aH int32
var bc,bd,be,aI int32
aJ=m.G0
t=aJ-352
m.G0=t
aK= *_i32(a,uint32(l0)+324)
aL= *_i32(a,uint32(l1)+80)
h=l2
u=0
for{b=u+t
j=u+aL
J=192
aM= *_i32(a,uint32(j+J))
C=96
aN=int32(*_i16(a,uint32(h+C)))
v=aM*aN
D= -64
aO= *_i32(a,uint32(j-D))
w=32
aP=int32(*_i16(a,uint32(h+w)))
x=aO*aP
K=v+x
L=128
aQ= *_i32(a,uint32(j+L))
aR=int32(*_i16(a,uint32(h-D)))
k=aQ*aR
N=K-k
aS=int32(*_i16(a,uint32(h)))
aT= *_i32(a,uint32(j))
O=aS*aT<<13|1024
E=N*11116+O
P=(k-v)*20862
Q=E+P+v*17333
aU= *_i32(a,uint32(j+C))
aV=int32(*_i16(a,uint32(h+48)))
l=aU*aV
aW= *_i32(a,uint32(j+w))
aX=int32(*_i16(a,uint32(h+16)))
y=aW*aX
R=l+y
S=R*7274
T=160
aY= *_i32(a,uint32(j+T))
aZ=int32(*_i16(a,uint32(h+80)))
n=aY*aZ
U=(n+y)*5492
V=224
a0= *_i32(a,uint32(j+V))
a1=int32(*_i16(a,uint32(h+112)))
o=a0*a1
F=(o+(n+R))*3264
W=F+(o+y)*3000
X=S+y*-7562+U+W
c=11
*_i32(a,uint32(b+320))=(Q-X)>>(uint(c)%32)
*_i32(a,uint32(b))=(X+Q)>>(uint(c)%32)
Y=E+(k-x)*3529
Z=Y+k*-14924+P
aa=F+(l+n)*-9527
ab=(o+l)* -14731
ac=aa+(S+l*16984+ab)
*_i32(a,uint32(b+288))=(Z-ac)>>(uint(c)%32)
*_i32(a,uint32(b+w))=(Z+ac)>>(uint(c)%32)
ad=U+n*-9766+aa
ae=E+K*-9467
af=ae+v*-6461
*_i32(a,uint32(b-D))=(ad+af)>>(uint(c)%32)
*_i32(a,uint32(b+256))=(af-ad)>>(uint(c)%32)
ag=ab+o*17223+W
ah=Y+x*-12399
*_i32(a,uint32(b+C))=(ag+ah)>>(uint(c)%32)
*_i32(a,uint32(b+V))=(ah-ag)>>(uint(c)%32)
ai=n*8203+l*-12019+o*-13802+F
aj=k*15929+x*-11395+ae
*_i32(a,uint32(b+L))=(ai+aj)>>(uint(c)%32)
*_i32(a,uint32(b+J))=(aj-ai)>>(uint(c)%32)
*_i32(a,uint32(b+T))=(N*-11585+O)>>(uint(c)%32)
ak=u+4
if ak!=w{h=h+2
u=ak
continue
}
break
break
}
d=aK+128
i=t
G=0
for{a2= *_i32(a,uint32(l3+G))
e=a2+l4
p= *_i32(a,uint32(i+12))
al=4
z= *_i32(a,uint32(i+al))
am=p+z
an=am*7274
q= *_i32(a,uint32(i+20))
ao=(q+z)*5492
r= *_i32(a,uint32(i+28))
H=(q+am+r)*3264
ap=H+(z+r)*3000
aq=an+z*-7562+ao+ap
a3= *_i32(a,uint32(i))
ar=a3<<13+131072
A= *_i32(a,uint32(i+24))
B= *_i32(a,uint32(i+8))
as=A+B
s= *_i32(a,uint32(i+16))
at=as-s
I=ar+at*11116
au=(s-A)*20862
av=I+au+A*17333
f=18
g=1023
a4=int32(*_u8(a,uint32(d+int32(uint32(aq+av)>>(uint(f)%32))&g)))
*_u8(a,uint32(e))=uint8(a4)
a5=int32(*_u8(a,uint32(d+int32(uint32(av-aq)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+10)=uint8(a5)
aw=H+(p+q)*-9527
ax=(p+r)* -14731
ay=aw+(an+p*16984+ax)
az=I+(s-B)*3529
aA=az+s*-14924+au
a6=int32(*_u8(a,uint32(d+int32(uint32(ay+aA)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+1)=uint8(a6)
a7=int32(*_u8(a,uint32(d+int32(uint32(aA-ay)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+9)=uint8(a7)
aB=ao+q*-9766+aw
aC=I+as*-9467
aD=aC+A*-6461
a8=int32(*_u8(a,uint32(d+int32(uint32(aB+aD)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+2)=uint8(a8)
a9=int32(*_u8(a,uint32(d+int32(uint32(aD-aB)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+8)=uint8(a9)
aE=ax+r*17223+ap
aF=az+B*-12399
ba=int32(*_u8(a,uint32(d+int32(uint32(aE+aF)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+3)=uint8(ba)
bb=int32(*_u8(a,uint32(d+int32(uint32(aF-aE)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+7)=uint8(bb)
aG=q*8203+p*-12019+r*-13802+H
aH=s*15929+B*-11395+aC
bc=int32(*_u8(a,uint32(d+int32(uint32(aG+aH)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+4)=uint8(bc)
bd=int32(*_u8(a,uint32(d+int32(uint32(aH-aG)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+6)=uint8(bd)
be=int32(*_u8(a,uint32(d+int32(uint32(at*268423871+ar)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+5)=uint8(be)
aI=G+al
if aI!=44{i=i+32
G=aI
continue
}
break
break
}
m.G0=t+352
return
}
func Fn30805(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var aM,b,e,F,G,aN,aO,H,aP,I,J,aQ,aR,aS,K,L int32
var t,aT,aU,N,O,P,Q,R,S,T,f,U,u,V,aV,aW int32
var aX,aY,W,X,Y,Z,v,aa,w,l,ab,i,ac,aZ,a0,a1 int32
var a2,ad,ae,af,ag,ah,ai,x,aj,y,j,ak,a3,a4,a5,al int32
var am,an,ao,ap,aq,ar,as,at,au,z,av,aw,a6,a7,a8,ax int32
var n,a9,d,ba,ay,o,az,bb,bc,aA,bd,A,aB,aC,be,bf int32
var bg,bh,bi,aD,bj,B,aE,aF,bk,bl,bm,aG,aH,p,g,bn int32
var bo,k,aI,bp,q,bq,br,aJ,C,D,bs,aK,bt,E,h,aL int32
var r,s,bu,bv,c int32
aM=m.G0
b=aM-16
m.G0=b
e= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l1)+20)
if F!=0{goto o
}
H= *_i32(a,uint32(l1)+4)
if uint32(l2)<=uint32(H){I=H
goto f
}
c=85
a:m.G0=b+16
return c
f: *_i32(a,uint32(l1)+8)=l2
*_i32(a,uint32(b))=0
if uint32(I)<=uint32(l2+1){goto g
}
J= *_i32(a,uint32(l1)+20)
if J!=0{goto p
}
K= *_i32(a,uint32(l1))
if K==0{goto q
}
L=l2
t=K+l2
r:aT=int32(*_u8(a,uint32(t)+1))
aU=int32(*_u8(a,uint32(t)))
N=L+2
*_i32(a,uint32(l1)+8)=N
O=8
P=aU<<(uint(O)%32)
Q=base.I32_extend16_s(aT|P)
if 4078<Q{c=O
goto a
}
if 0<=base.I32_extend16_s(P){S=N
T=Q
goto h
}
c=1
goto a
s:aP= *_i32(a,uint32(l1)+4)
I=aP
goto f
o:G=0
aN=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,G,G)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if aN==0{goto s
}
c=85
goto a
b:return 0
c:bu= *_i32(a,uint32(e)+8)
m.T0[bu].(func(*base.Module,int32,int32))(m,e,s)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
c=r
goto a
d:aL=85
*_i32(a,uint32(b))=aL
r=aL
s=d
goto c
g:c=85
goto a
h:f=S
U=T+1
t:u= *_i32(a,uint32(l1)+4)
if uint32(u)<=uint32(f+3){goto i
}
V= *_i32(a,uint32(l1)+20)
if V!=0{goto u
}
W= *_i32(a,uint32(l1))
if W==0{goto v
}
X=f
Y=u
Z=W+f
w:v= *_i32(a,uint32(Z))
aa=8
w=X
l=Y
ab=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(aa)%32))^base.I32_rotr(v,aa)
x:i=w+4
*_i32(a,uint32(l1)+8)=i
if uint32(l)<=uint32(w+5){goto j
}
ac= *_i32(a,uint32(l1)+20)
if ac!=0{goto y
}
ad= *_i32(a,uint32(l1))
if ad==0{goto z
}
ae=i
af=l
ag=i+ad
A:ah=int32(*_u16(a,uint32(ag)))
ai=8
x=ae
aj=af
y=ah<<(uint(ai)%32)|int32(uint32(ah)>>(uint(ai)%32))
B:j=x+2
*_i32(a,uint32(l1)+8)=j
if uint32(aj)<=uint32(x+3){goto k
}
ak= *_i32(a,uint32(l1)+20)
if ak!=0{goto C
}
al= *_i32(a,uint32(l1))
if al==0{goto D
}
am=j
an=al+j
E:ao=int32(*_u16(a,uint32(an)))
ap=8
aq=am
ar=base.I32_extend16_s(ao<<(uint(ap)%32)|int32(uint32(ao)>>(uint(ap)%32)))
F:as=aq+2
*_i32(a,uint32(l1)+8)=as
if l4!=ab{goto G
}
*_i32(a,uint32(l7))=base.I32_extend16_s(y)+1
if 2726<uint32(y&65535){goto H
}
z=ar+l2
av= *_i32(a,uint32(l1)+20)
if av!=0{goto I
}
a8= *_i32(a,uint32(l1)+4)
if uint32(z)<=uint32(a8){goto l
}
c=85
goto a
q:R=l2+2
*_i32(a,uint32(l1)+8)=R
*_i32(a,uint32(b))=0
S=R
T=0
goto h
p:aQ=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,l2,b+6,2)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if aQ!=2{goto g
}
aS= *_i32(a,uint32(l1)+8)
L=aS
t=b+6
goto r
v:w=f
l=u
ab=0
goto x
i:c=85
goto a
u:aV=m.T0[V].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,f,b+8,4)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aV!=4{goto i
}
aX= *_i32(a,uint32(l1)+4)
aY= *_i32(a,uint32(l1)+8)
X=aY
Y=aX
Z=b+8
goto w
z:x=i
aj=l
y=0
goto B
j:c=85
goto a
y:aZ=m.T0[ac].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,i,b+12,2)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if aZ!=2{goto j
}
a1= *_i32(a,uint32(l1)+4)
a2= *_i32(a,uint32(l1)+8)
ae=a2
af=a1
ag=b+12
goto A
D:aq=j
ar=0
goto F
k:c=85
goto a
C:a3=m.T0[ak].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,j,b+14,2)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if a3!=2{goto k
}
a5= *_i32(a,uint32(l1)+8)
am=a5
an=b+14
goto E
G:at=1
au=U-at
if au==0{c=at
goto a
}
f=as
U=au
goto t
H:c=8
goto a
l: *_i32(a,uint32(l1)+8)=z
ax=0
n= *_i32(a,uint32(l7))
if n<ax{goto J
}
if n==0{goto K
}
if 268435455<uint32(n){goto L
}
a9= *_i32(a,uint32(e)+4)
d=m.T0[a9].(func(*base.Module,int32,int32)int32)(m,e,n<<3)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if d==0{goto M
}
ay= *_i32(a,uint32(l7))
if ay<=0{p=ay
g=d
goto m
}
o=d
az=0
N:bb=Fn30802(m,l1,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
*_u16(a,uint32(o))=uint16(bb)
aA= *_i32(a,uint32(b))
if aA!=0{r=aA
s=d
goto c
}
bd= *_i32(a,uint32(l1)+8)
A=bd+2
aB= *_i32(a,uint32(l1)+20)
if aB!=0{goto O
}
bg= *_i32(a,uint32(l1)+4)
if uint32(bg)<uint32(A){goto d
}
P: *_i32(a,uint32(l1)+8)=A
bh=Fn30806(m,l1,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
aD= *_i32(a,uint32(b))
if aD!=0{r=aD
s=d
goto c
}
bj= *_i32(a,uint32(l1)+8)
B=bj+4
aE= *_i32(a,uint32(l1)+20)
if aE!=0{goto Q
}
bm= *_i32(a,uint32(l1)+4)
if uint32(bm)<uint32(B){goto d
}
R: *_i32(a,uint32(l1)+8)=B
*_i32(a,uint32(o+4))=bh&16777215
aG=az+1
aH= *_i32(a,uint32(l7))
if aG<aH{o=o+8
az=aG
goto N
}
p=aH
g=d
m:if l5!=0{goto S
}
k=p
T:aI=0
if k<aI{h=6
goto e
}
if k==0{E=aI
goto n
}
if 536870911<uint32(k){h=10
goto e
}
bp= *_i32(a,uint32(e)+4)
q=m.T0[bp].(func(*base.Module,int32,int32)int32)(m,e,k<<2)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if q==0{h=64
goto e
}
br= *_i32(a,uint32(l7))
if br<=0{E=q
goto n
}
aJ=0
C=g+4
D=q
U:bs= *_i32(a,uint32(C))
*_i32(a,uint32(D))=bs+l3
aK=aJ+1
bt= *_i32(a,uint32(l7))
if aK<bt{aJ=aK
C=C+8
D=D+4
goto U
}
E=q
n: *_i32(a,uint32(l6))=E
h=0
e: *_i32(a,uint32(b))=h
if g==0{c=h
goto a
}
r=h
s=g
goto c
I:aw=0
a6=m.T0[av].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,z,aw,aw)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if a6==0{goto l
}
c=85
goto a
J:c=6
goto a
K:p=0
g=ax
goto m
L:c=10
goto a
M:c=64
goto a
O:aC=0
be=m.T0[aB].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,A,aC,aC)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if be==0{goto P
}
goto d
Q:aF=0
bk=m.T0[aE].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,B,aF,aF)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if bk!=0{goto d
}
goto R
S:Fn37972(m,g,p,8,19633)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
bo= *_i32(a,uint32(l7))
k=bo
goto T
}
func Fn31321(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aN,h,aO,aP,aQ,Y,aR,E,aS,o,aT,F,p,aU,G,q int32
var aV,H,r,aW,I,aX,Z,s,aa,t,u,ab,ac,ad,aY,ae int32
var aZ,a0,a1,a2,J,K,af,a3,ag,a4,ah,a5,a6,ai,a7,a8 int32
var a9,ba,bb,bc,aj,v,bd,be,L,bf,w,bg,bh,bi,bj,g int32
var i,j,k,bk,N,bl,bm,bn,bo,ak,al,bp,am,x,bq,O int32
var an,ao,ap,P,aq,c,Q,ar,br,b,l,y,bs,d,bt,bu int32
var as,bv,bw,bx,by,at,au,bz,bA,bB,bC,bD,bE,bF,bG,av int32
var aw,bH,bI,R,ax,S,bJ,ay,e,z,bK,bL,bM,az,A,aA int32
var T,aB,aC,U,V,aD,aE,f,B,aF,bN,bO,C,bP,bQ,aG int32
var bR,bS,bT,aH,bU,bV,bW,aI,bX,bY,bZ,b0,n,aJ,b1,b2 int32
var W,aK,X,aL,b3,aM,D int32
var b4 int64
aN=m.G0
h=aN-16
m.G0=h
aO= *_i32(a,uint32(l2)+88)
if aO==0{goto g
}
o= *_i32(a,uint32(l3)+104)
aT= *_i32(a,uint32(l3)+76)
F=o-aT
p= *_i32(a,uint32(l2)+104)
aU= *_i32(a,uint32(l2)+76)
G=p-aU
q= *_i32(a,uint32(l3)+100)
aV= *_i32(a,uint32(l3)+80)
H=q+aV
r= *_i32(a,uint32(l2)+100)
aW= *_i32(a,uint32(l2)+80)
I=r+aW
if q<r{goto b
}
if I<H{goto b
}
if p<o{goto b
}
if G<=F{goto f
}
b:aX= *_i32(a,uint32(l0)+100)
if H<I{goto h
}
Z=H
i:if r<q{goto j
}
s=q
k:aa=Z-s
t=aa<<2
if o<p{goto l
}
u=o
m:if G<F{goto n
}
ab=F
o:ac=u-ab
ad=Fn30732(m,aX,t,0,ac,0,h+12)
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
ae= *_i32(a,uint32(h)+12)
if ae!=0{D=ae
goto d
}
aZ= *_i32(a,uint32(l2)+76)
if aZ!=0{goto p
}
q:Fn30754(m,l2,ad)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
*_i32(a,uint32(l2)+100)=s
*_i32(a,uint32(l2)+104)=u
*_i32(a,uint32(l2)+80)=aa
*_i32(a,uint32(l2)+84)=t
*_i32(a,uint32(l2)+76)=ac
*_i32(a,uint32(l2)+72)=1651078259
ai= *_i32(a,uint32(l2)+156)
a7= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(ai)+4)=a7|1
f:if l1==65535{goto r
}
bf= *_i32(a,uint32(l0)+724)
w=bf+l1<<2
bg=int32(*_u8(a,uint32(w)+3))
bh=int32(*_u8(a,uint32(w)+1))
bi=int32(*_u8(a,uint32(w)))
bj=int32(*_u8(a,uint32(w)+2))
g=bg
i=bh
j=bi
k=bj
e:bk= *_i32(a,uint32(l2)+88)
N= *_i32(a,uint32(l2)+84)
bl= *_i32(a,uint32(l2)+104)
bm= *_i32(a,uint32(l3)+104)
bn= *_i32(a,uint32(l3)+100)
bo= *_i32(a,uint32(l2)+100)
ak=bk+N*(bl-bm)+(bn-bo)<<2
al= *_i32(a,uint32(l3)+88)
bp=int32(*_u8(a,uint32(l3)+94))
switch bp-1{case 0:goto s
case 1:goto t
default:D=18
}
d:m.G0=h+16
return D
g:aP=7
*_u8(a,uint32(l2)+94)=uint8(aP)
aQ=256
*_u16(a,uint32(l2)+92)=uint16(aQ)
b4= *_i64(a,uint32(l3)+100)
*_i64(a,uint32(l2)+100)=b4
Y= *_i32(a,uint32(l3)+80)
*_i32(a,uint32(l2)+80)=Y
aR= *_i32(a,uint32(l3)+76)
*_i32(a,uint32(l2)+76)=aR
*_i32(a,uint32(l2)+84)=Y<<2
E=Fn30755(m,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto c
}
*_i32(a,uint32(h)+12)=E
if E==0{goto f
}
D=E
goto d
c:return 0
h:Z=I
goto i
j:s=r
goto k
l:u=p
goto m
n:ab=G
goto o
p:a0= *_i32(a,uint32(l2)+104)
a1= *_i32(a,uint32(l2)+100)
a2= *_i32(a,uint32(l2)+88)
J=ad+(u-a0)*t+(a1-s)<<2
K=a2
af=0
u:a3= *_i32(a,uint32(l2)+80)
ag=a3<<2
if ag!=0{goto v
}
w:a4= *_i32(a,uint32(l2)+84)
ah=af+1
a5= *_i32(a,uint32(l2)+76)
if uint32(ah)<uint32(a5){J=J+t
K=K+a4
af=ah
goto u
}
goto q
v:base.MemoryCopy(m,J,K,ag)
goto w
r:a8=int32(*_u8(a,uint32(l0)+728))
if a8!=0{goto x
}
aj= *_i32(a,uint32(l0)+708)
if aj!=0{goto y
}
z:L=0
g=255
i=L
j=L
k=L
goto e
x:a9=int32(*_u8(a,uint32(l0)+732))
ba=int32(*_u8(a,uint32(l0)+730))
bb=int32(*_u8(a,uint32(l0)+729))
bc=int32(*_u8(a,uint32(l0)+731))
g=a9
i=ba
j=bb
k=bc
goto e
y:v=255
bd=int32(*_u16(a,uint32(l0)+720))
be=int32(*_u8(a,uint32(aj+bd<<1)))
if be&2!=0{g=v
i=v
j=v
k=v
goto e
}
goto z
a:D=0
goto d
s:e=255
z=g&e
bK=base.I32_div_u_s(z*(k&e),e)
bL=base.I32_div_u_s(i&e*z,e)
bM=base.I32_div_u_s(j&e*z,e)
az= *_i32(a,uint32(l3)+76)
if az==0{goto a
}
A=z^255
aA= *_i32(a,uint32(l3)+80)
T=ak
aB=N
aC=aA
U=aA
V=al
aD=0
aE=az
A:if aC!=0{goto B
}
W=aB
aK=U
X=aE
aL=0
C:b3= *_i32(a,uint32(l3)+84)
aM=aD+1
if uint32(aM)<uint32(X){T=T+W
aB=W
aC=aL
U=aK
V=V+b3
aD=aM
aE=X
goto A
}
goto a
t:am= *_i32(a,uint32(l3)+76)
if am==0{goto a
}
x=255
bq= *_i32(a,uint32(l3)+80)
O=ak
an=N
ao=am
ap=bq
P=al
aq=0
D:if ap!=0{goto E
}
R=an
ax=0
S=ao
F:bJ= *_i32(a,uint32(l3)+84)
ay=aq+1
if uint32(ay)<uint32(S){O=O+R
an=R
ao=S
ap=ax
P=P+bJ
aq=ay
goto D
}
goto a
E:c=O
Q=0
G:ar=c+3
br=int32(*_u8(a,uint32(Q+P)))
b=255
l=base.I32_div_u_s(br*(g&x),b)
y=l^b
bs=int32(*_u8(a,uint32(ar)))
d=65535
bt=base.I32_div_u_s(y*bs&d,b)
bu=bt+l
*_u8(a,uint32(ar))=uint8(bu)
as=c+2
bv=int32(*_u8(a,uint32(as)))
bw=base.I32_div_u_s(y*bv&d,b)
bx=base.I32_div_u_s(k&x*l&d,b)
by=bw+bx
*_u8(a,uint32(as))=uint8(by)
at=1
au=c+at
bz=int32(*_u8(a,uint32(au)))
bA=base.I32_div_u_s(y*bz&d,b)
bB=base.I32_div_u_s(l*(i&x)&d,b)
bC=bA+bB
*_u8(a,uint32(au))=uint8(bC)
bD=int32(*_u8(a,uint32(c)))
bE=base.I32_div_u_s(y*bD&d,b)
bF=base.I32_div_u_s(l*(j&x)&d,b)
bG=bE+bF
*_u8(a,uint32(c))=uint8(bG)
av=Q+at
aw= *_i32(a,uint32(l3)+80)
if uint32(av)<uint32(aw){c=c+4
Q=av
goto G
}
bH= *_i32(a,uint32(l3)+76)
bI= *_i32(a,uint32(l2)+84)
R=bI
ax=aw
S=bH
goto F
B:f=T
B=0
aF=U
H:bN=int32(*_u8(a,uint32(V+int32(uint32(B)>>3))))
if bN<<(uint(B&7)%32)&128!=0{goto I
}
n=aF
J:aJ=B+1
if uint32(aJ)<uint32(n){f=f+4
B=aJ
aF=n
goto H
}
b1= *_i32(a,uint32(l3)+76)
b2= *_i32(a,uint32(l2)+84)
W=b2
aK=n
X=b1
aL=n
goto C
I:bO=int32(*_u8(a,uint32(f)))
C=255
bP=base.I32_div_u_s(A*bO,C)
bQ=bP+bM
*_u8(a,uint32(f))=uint8(bQ)
aG=f+3
bR=int32(*_u8(a,uint32(aG)))
bS=base.I32_div_u_s(A*bR,C)
bT=g+bS
*_u8(a,uint32(aG))=uint8(bT)
aH=f+2
bU=int32(*_u8(a,uint32(aH)))
bV=base.I32_div_u_s(A*bU,C)
bW=bV+bK
*_u8(a,uint32(aH))=uint8(bW)
aI=f+1
bX=int32(*_u8(a,uint32(aI)))
bY=base.I32_div_u_s(A*bX,C)
bZ=bY+bL
*_u8(a,uint32(aI))=uint8(bZ)
b0= *_i32(a,uint32(l3)+80)
n=b0
goto J
}
func Fn31379(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,f,l,b,X,c,be,bf,Y,n,Z,bg,aa,bh,ab,ac int32
var bi,bj,ad,ae,af,ag,g,o,p,bk,y,z,ah,A,ai,B int32
var C,q,h,D,aj,ak,E,bl,al,F,am,G,bm,an,r,H int32
var I,ao,ap,aq,J,bn,ar,as,K,L,at,au,av,s,aw,t int32
var ax,e,ay,az,aA,N,aB,O,aC,u,d,aD,P,aE,aF,aG int32
var Q,aH,aI,aJ,v,aK,aL,aM,aN,aO,R,aP,aQ,aR,S,w int32
var aS,aT,j,aU,bo,bp,bq,br,bs,aV,aW int32
var bt,aX,aY,x,aZ,a0,a1,a2,bu,a3,k,bv,a4,a5,a6,a7 int64
var bw,a8,bx,a9,i,by,ba,bb,T,U,V,bc,bd int64
_=bk
if l2!=0{goto g
}
W=12
h:f= *_i32(a,uint32(l1+W))
l=l0+l2*516
b=l+48
if l2!=0{goto i
}
X=4
j:c= *_i32(a,uint32(l1+X))
be= *_i32(a,uint32(l)+556)
if c==be{goto k
}
l: *_i32(a,uint32(b)+512)=f
*_i32(a,uint32(b)+508)=c
Y= *_i32(a,uint32(l0)+780)
if Y==0{goto a
}
n=l0+796
Z=Y
m:bg=int32(*_u8(a,uint32(n+20)))
if bg&16==0{goto n
}
bh= *_i32(a,uint32(l0)+36)
ab= *_i32(a,uint32(bh)+12)
if ab!=0{goto o
}
ag=40
p:if l2==0{goto a
}
bt=int64(*_i32(a,uint32(n)))
aX=bt*base.I64_extend_i32_s(c)
g=base.I32_wrap_i64(int64(uint64(aX+aX>>63+32768)>>16))
o=(ag+g)& -64
if o==g{goto a
}
p=0
aY=base.I64_extend_i32_s(g)
bk=base.B2i32(g<p)
if g<p{goto q
}
x=aY
r:if x==0{goto s
}
aZ=base.I64_extend_i32_s(o)
if o<0{goto t
}
a0=aZ
u:a1=base.I64_extend_i32_s(c)
if c<0{goto v
}
a2=a1
w:bu=base.I64_div_u_s(a0*a2+int64(uint64(x)>>1),x)
y=base.I32_wrap_i64(bu)
x:z=0
ah=c>>31|1
if o<z{goto y
}
A=ah
z:if g<p{goto A
}
ai=A
B:if ai<0{goto C
}
B=y
D:C= *_i32(a,uint32(l0)+44)
q= *_i32(a,uint32(l0)+780)
if q==0{K=C
goto e
}
if q==1{goto E
}
h=l0+848
D=C
aj=0
F:ak= *_i32(a,uint32(h-40))
if ak<D{goto G
}
E=ak
H:bl= *_i32(a,uint32(h-36))
al=0-bl
if al<E{goto I
}
F=al
J:am= *_i32(a,uint32(h-4))
if am<F{goto K
}
G=am
L:bm= *_i32(a,uint32(h))
an=0-bm
if an<G{goto M
}
r=an
N:H=aj+2
if q&-2!=H{h=h+72
D=r
aj=H
goto F
}
if q&1==0{K=r
goto e
}
I=r
ao=H
O:ap=l0+784+ao*36
aq= *_i32(a,uint32(ap)+24)
if aq<I{goto P
}
J=aq
Q:bn= *_i32(a,uint32(ap)+28)
ar=0-bn
if ar<J{goto R
}
as=ar
S:K=as
e: *_i32(a,uint32(b)+4)=f
a3=base.I64_extend_i32_s(K)*base.I64_extend_i32_s(B-c)
if uint32(base.I32_wrap_i64(int64(uint64(a3+a3>>63+32768)>>16))+127)<255{goto T
}
L=c
U: *_i32(a,uint32(b))=L
av=12
s=L
aw=20
V: *_i32(a,uint32(aw+l0))=f
*_i32(a,uint32(l0+av))=s
t= *_i32(a,uint32(b)+8)
if t==0{goto W
}
k=base.I64_extend_i32_s(s)
ax=0
if t!=1{goto X
}
aB=ax
Y:O=l+60+aB*12
bx=int64(*_i32(a,uint32(O)))
a9=bx*k
aC=base.I32_wrap_i64(int64(uint64(a9+a9>>63+32768)>>16))
*_i32(a,uint32(O)+8)=aC
*_i32(a,uint32(O)+4)=aC
i=k
f:by=int64(*_i32(a,uint32(b)+208))
ba=i*by
*_u8(a,uint32(b)+212)=uint8(base.B2i32(base.I32_wrap_i64(int64(uint64(ba+ba>>63+32768)>>16))<40))
if l2==0{goto b
}
u= *_i32(a,uint32(b)+216)
if u==0{goto b
}
d=l0+l2*516
aD=u
Z:P=d+300
aE= *_i32(a,uint32(P))
*_i32(a,uint32(P))=aE& -2
aF=d+276
aG= *_i32(a,uint32(d+268))
bb=i*base.I64_extend_i32_s(aG)
T=63
U=32768
V=16
Q=f+base.I32_wrap_i64(int64(uint64(bb+bb>>(uint(T)%64)+U)>>(uint(V)%64)))
*_i32(a,uint32(aF))=Q
*_i32(a,uint32(d+272))=Q
aH=d+288
aI= *_i32(a,uint32(d+280))
bc=i*base.I64_extend_i32_s(aI)
aJ=f+base.I32_wrap_i64(int64(uint64(bc+bc>>(uint(T)%64)+U)>>(uint(V)%64)))
*_i32(a,uint32(aH))=aJ
*_i32(a,uint32(d+284))=aJ
bd=i*base.I64_extend_i32_s(aG-aI)
v=base.I32_wrap_i64(int64(uint64(bd+bd>>(uint(T)%64)+U)>>(uint(V)%64)))
if uint32(v+48)<=96{goto aa
}
ab:aR=aD-1
if aR!=0{d=d+36
aD=aR
goto Z
}
S=0
ac:w=l+268+S*36
aS= *_i32(a,uint32(w)+32)
aT=5
if aS&aT!=aT{goto c
}
j=l2*516+l0+300
aU=u
ad:bo= *_i32(a,uint32(j))
if bo&5!=1{goto d
}
bp= *_i32(a,uint32(j-24))
bq= *_i32(a,uint32(w)+20)
if bq<bp{goto d
}
br= *_i32(a,uint32(j-12))
bs= *_i32(a,uint32(w)+8)
if br<bs{goto d
}
*_i32(a,uint32(w)+32)=aS& -2
c:aW=S+1
if aW!=u{S=aW
goto ac
}
b:return
g:W=16
goto h
i:X=8
goto j
k:bf= *_i32(a,uint32(b)+512)
if bf==f{goto b
}
goto l
a: *_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=c
if l2!=0{goto ae
}
at=8
af:if l2!=0{goto ag
}
au=16
ah:av=at
s=c
aw=au
goto V
n:aa=Z-1
if aa!=0{n=n+36
Z=aa
goto m
}
goto a
o:ac=40
bi= *_i32(a,uint32(l0)+4)
bj= *_i32(a,uint32(bi)+88)
ad=int32(*_u16(a,uint32(bj)+12))
if uint32(ad)<=uint32(ab){goto ai
}
ae=ac
aj:if uint32(ad)<=5{goto ak
}
af=ae
al:ag=af
goto p
ai:ae=52
goto aj
ak:af=ac
goto al
q:x=0-aY
goto r
s:y=2147483647
goto x
t:a0=0-aZ
goto u
v:a2=0-a1
goto w
y:A=z-ah
goto z
A:ai=z-A
goto B
C:B=p-y
goto D
E:I=C
ao=0
goto O
G:E=D
goto H
I:F=E
goto J
K:G=F
goto L
M:r=G
goto N
P:J=I
goto Q
R:as=J
goto S
T:L=B
goto U
ae:at=12
goto af
ag:au=20
goto ah
W:i=base.I64_extend_i32_s(s)
goto f
X:e=l0+l2*516
ay=ax
am:bv=int64(*_i32(a,uint32(e+60)))
a4=bv*k
a5=63
a6=32768
a7=16
az=base.I32_wrap_i64(int64(uint64(a4+a4>>(uint(a5)%64)+a6)>>(uint(a7)%64)))
*_i32(a,uint32(e+68))=az
*_i32(a,uint32(e- -64))=az
bw=int64(*_i32(a,uint32(e+72)))
a8=bw*k
aA=base.I32_wrap_i64(int64(uint64(a8+a8>>(uint(a5)%64)+a6)>>(uint(a7)%64)))
*_i32(a,uint32(e+80))=aA
*_i32(a,uint32(e+76))=aA
N=ay+2
if t&-2!=N{e=e+24
ay=N
goto am
}
if t&1==0{i=k
goto f
}
aB=N
goto Y
aa: *_i32(a,uint32(P))=aE|1
aK=32
aL=(Q+aK)& -64
*_i32(a,uint32(aF))=aL
aM=v>>31
aN=v^aM-aM
if uint32(aN)<48{goto an
}
aO=64
ao:if 32<=uint32(aN){goto ap
}
R=0
aq:aP=0
if v<aP{goto ar
}
aQ=aP-R
as: *_i32(a,uint32(aH))=aQ+aL
goto ab
an:aO=aK
goto ao
ap:R=aO
goto aq
ar:aQ=R
goto as
d:aV=aU-1
if aV!=0{j=j+36
aU=aV
goto ad
}
goto c
goto c
}
func Fn32739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var l,f,u,P,v,w,Q,bd,x,R,S,T,U,V,W,b int32
var c,X,be,Y,bf,Z,bg,aa,bh,ab,bi,ac,bj,ad,bk,ae int32
var bl,n,af,bm,bn,bo,bp,ag,o,p,ah,ai,aj,y,ak,bq int32
var z,al,br,bs,g,am,an,bt,ao,ap,bu,aq,ar,bv,as,at int32
var bw,au,q,av,aw,ax,ay,az,aA,A,aB,bx,aC,B,aD,aE int32
var aF,aG,i,C,aH,j,k,D,aI,aJ,aK,h,aL,aM,aN,E int32
var aO,F,G,by,aP,aQ,aR,aS,aT,aU,r,d,e,aV,bz,aW int32
var bA,aX,bB,aY,bC,aZ,bD,a0,bE,a1,bF,s,bG,a2,a3,bH int32
var H,bI,a4,I,bJ,t,a5,a6,a7,bK,a8,bL,bM,J,K,L int32
var a9,ba,N,bN,O,bb,bc,bO,bP,bQ int32
l= *_i32(a,uint32(l1))
f=l3-l
if f<=0{goto g
}
bo= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bo+f
bp= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bp|2048
ag=1
o= *_i32(a,uint32(l4))
if o<=ag{goto h
}
*_i32(a,uint32(l4))=1
if l<0{goto b
}
p=ag
i:if f==1{i=l2
C=p
aH=0
goto j
}
ah=l3+(l^ -1)
ai=3
aj=ah&ai
if uint32(ai)<=uint32(f-2){goto k
}
ay=l2
az=p
l:aA=aj
A=ay
aB=az
m:bx=int32(*_u8(a,uint32(A)))
if bx!=0{goto n
}
B=aB
o:aD=1
aE=aA-aD
if aE!=0{aA=aE
A=A+aD
aB=B
goto m
}
aF=B
p:aG=f-1
i=l2+aG
C=aF
aH=aG
j:j=int32(*_u8(a,uint32(i)))
k=f-aH
D=k-1
if D==0{goto q
}
a3=D<<2
bH= *_i32(a,uint32(a3)+uint32(_consts[301]))
H=int32(uint32(bH*int32(uint32(j)>>(uint(D)%32)))>>17)
bI= *_i32(a,uint32(a3)+uint32(_consts[302]))
if H*bI!=j{goto r
}
a4=C
s:I=int32(uint32(H*6554)>>16)
bJ=int32(*_u8(a,uint32(I*-10+H)+uint32(_consts[303])))
*_i32(a,uint32(l4))=a4+bJ
t= *_i32(a,uint32(l1))
if t<=0{goto c
}
*_u8(a,uint32(l0)+9)=uint8(I)
*_i32(a,uint32(l0))=t
a5=1-k
if t-a5<=0{goto a
}
a6=1
a7=2
bK= *_i32(a,uint32(a5<<(uint(a7)%32))+uint32(_consts[302]))
a8=k<<(uint(a7)%32)
bL= *_i32(a,uint32(a8)+uint32(_consts[302]))
bM= *_i32(a,uint32(a8)+uint32(_consts[301]))
J=i+a6
K=l0+9
L=t-a6
a9=I
t:ba=int32(*_u8(a,uint32(J)))
N=int32(uint32(int32(uint32(ba)>>(uint(k)%32))*bM)>>17)
bN=(ba-N*bL)*bK+a9
*_u8(a,uint32(K))=uint8(bN)
if L<=0{goto a
}
O=1
bb=K+O
*_u8(a,uint32(bb))=uint8(N)
bc=L-O
if 0<k+bc{J=J+O
K=bb
L=bc
a9=N
goto t
}
a:bP= *_i32(a,uint32(l4))
if bP==0{goto d
}
bQ= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bQ|32
d:return
g:u=l0+9
if l2!=u{goto u
}
v:bm= *_i32(a,uint32(l4))
if bm==0{goto d
}
bn= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=bn|2080
return
u:if l3<=0{goto e
}
P=l3&7
if P==0{goto w
}
v=l2
w=u
Q=P
x:bd=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(w))=uint8(bd)
x=1
R=v+x
S=w+x
T=Q-x
if T!=0{v=R
w=S
Q=T
goto x
}
U=R
V=S
W=l3& -8
y:if uint32(l3)<8{goto e
}
b=U
c=V
X=W+8
z:be=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c))=uint8(be)
Y=1
bf=int32(*_u8(a,uint32(b+Y)))
*_u8(a,uint32(c+Y))=uint8(bf)
Z=2
bg=int32(*_u8(a,uint32(b+Z)))
*_u8(a,uint32(c+Z))=uint8(bg)
aa=3
bh=int32(*_u8(a,uint32(b+aa)))
*_u8(a,uint32(c+aa))=uint8(bh)
ab=4
bi=int32(*_u8(a,uint32(b+ab)))
*_u8(a,uint32(c+ab))=uint8(bi)
ac=5
bj=int32(*_u8(a,uint32(b+ac)))
*_u8(a,uint32(c+ac))=uint8(bj)
ad=6
bk=int32(*_u8(a,uint32(b+ad)))
*_u8(a,uint32(c+ad))=uint8(bk)
ae=7
bl=int32(*_u8(a,uint32(b+ae)))
*_u8(a,uint32(c+ae))=uint8(bl)
n=8
af=X-n
if n<af{b=b+n
c=c+n
X=af
goto z
}
e: *_i32(a,uint32(l0))=l3
goto v
w:U=l2
V=u
W=l3
goto y
k:g=l2
am=p
an=ah& -4
A:bt=int32(*_u8(a,uint32(g)))
if bt!=0{goto B
}
ap=am
C:bu=int32(*_u8(a,uint32(g+1)))
if bu!=0{goto D
}
ar=ap
E:bv=int32(*_u8(a,uint32(g+2)))
if bv!=0{goto F
}
at=ar
G:bw=int32(*_u8(a,uint32(g+3)))
if bw!=0{goto H
}
q=at
I:av=4
aw=g+av
ax=an-av
if ax!=0{g=aw
am=q
an=ax
goto A
}
if aj==0{aF=q
goto p
}
ay=aw
az=q
goto l
f: *_i32(a,uint32(l0))=1
bs=0
*_u8(a,uint32(l0)+9)=uint8(bs)
return
b:br= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=br|32
goto f
J:if o==1{goto b
}
if 0<l3{goto K
}
L:if o==0{goto f
}
goto b
h:if l<0{goto J
}
p=o
goto i
K:y=l2
ak=l3+1
M:bq=int32(*_u8(a,uint32(y)))
if bq!=0{goto N
}
z=1
al=ak-z
if z<al{y=y+z
ak=al
goto M
}
goto L
N: *_i32(a,uint32(l4))=1
goto b
B:ao=1
*_i32(a,uint32(l4))=ao
ap=ao
goto C
D:aq=1
*_i32(a,uint32(l4))=aq
ar=aq
goto E
F:as=1
*_i32(a,uint32(l4))=as
at=as
goto G
H:au=1
*_i32(a,uint32(l4))=au
q=au
goto I
n:aC=1
*_i32(a,uint32(l4))=aC
B=aC
goto o
c: *_i32(a,uint32(l0))=1
bO=0
*_u8(a,uint32(l0)+9)=uint8(bO)
goto a
q:if 5<=uint32(j){goto O
}
if j==0{goto P
}
aK=3
Q: *_i32(a,uint32(l4))=aK
P:h= *_i32(a,uint32(l1))
if h<=0{goto c
}
*_i32(a,uint32(l0))=h
aL=l0+9
aM=h&7
if aM==0{goto R
}
aN=i
E=aL
aO=aM
S:F=1
G=aN+F
by=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(E))=uint8(by)
aP=E+F
aQ=aO-F
if aQ!=0{aN=G
E=aP
aO=aQ
goto S
}
aR=G
aS=aP
aT=h& -8
T:if uint32(h)<8{goto a
}
aU=aT+8
r=0
U:d=aS+r
e=aR+r
aV=1
bz=int32(*_u8(a,uint32(e+aV)))
*_u8(a,uint32(d))=uint8(bz)
aW=2
bA=int32(*_u8(a,uint32(e+aW)))
*_u8(a,uint32(d+aV))=uint8(bA)
aX=3
bB=int32(*_u8(a,uint32(e+aX)))
*_u8(a,uint32(d+aW))=uint8(bB)
aY=4
bC=int32(*_u8(a,uint32(e+aY)))
*_u8(a,uint32(d+aX))=uint8(bC)
aZ=5
bD=int32(*_u8(a,uint32(e+aZ)))
*_u8(a,uint32(d+aY))=uint8(bD)
a0=6
bE=int32(*_u8(a,uint32(e+a0)))
*_u8(a,uint32(d+aZ))=uint8(bE)
a1=7
bF=int32(*_u8(a,uint32(e+a1)))
*_u8(a,uint32(d+a0))=uint8(bF)
s=8
bG=int32(*_u8(a,uint32(e+s)))
*_u8(a,uint32(d+a1))=uint8(bG)
a2=aU-s
if s<a2{aU=a2
r=r+s
goto U
}
goto a
O:aI=5
if j!=aI{goto V
}
aJ=C+aI
W:aK=aJ
goto Q
V:aJ=7
goto W
R:aR=i
aS=aL
aT=h
goto T
r:a4=1
goto s
}
func Fn33208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,aN,aO,aP,aQ,Q,aR,aS,aT,aU,R,b,S,z,T,U int32
var aV,V,n,W,o,X,Y,aW,Z,aa,aX,h,aY,aZ,A,a0 int32
var a1,a2,a3,a4,a5,e,a6,a7,a8,a9,f,j,ab,s,ac,ad int32
var ba,ae,t,p,bb,af,bc,ag,ah,ai,aj,bd,be,bf,B,bg int32
var q,r,bh,bi,bj,bk,ak,bl,al,bm,am,bn,an,bo,C,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,g,bp,D,bq int32
var aB,i,E,u,br,bs,aC,F,G,aD,H,aE,I,J,v,K int32
var d,L,bt int32
var aF,w,aG,aH,N,aI,aJ,aK,bu,O,bv,bw,bx,by,bz,bA int64
var bB,bC,x,P,k,bD,y,aL,l,aM int64
c=0
aN=m.G0
aO=m.G4
if aN-aO<65536{goto p
}
aP=m.G0
m.G0=aP-32
aQ= *_i32(a,uint32(l4))
if 0<aQ{d=c
goto a
}
Q=192
if l3&Q!=Q{goto q
}
switch l3&15-10{case 0:goto r
case 1:goto s
default:case 3:R= -1
goto t
}
q:R=l3
t:b=R
f: *_i64(a,uint32(l0)+16)=0
S=192
z=b&15
if base.B2i32(b&S==S)&base.B2i32(uint32(z-3)<4294967294)==0{goto u
}
switch z-4{case 0:goto v
case 1:goto w
case 2:goto x
default:d=c
case 5:goto y
case 10:goto z
}
a:L=d
g:bt=m.G0
m.G0=bt+32
return L
p:base.Wasm_trap_unreachable()
for{}
s:aT= *_i32(a,uint32(l1)+4)
aU= *_i32(a,uint32(aT))
b=aU
goto f
r:aR= *_i32(a,uint32(l1)+4)
aS= *_i32(a,uint32(aR+int32(uint32(l3)>>11)&2097148))
b=aS
goto f
h:aL=int64(uint64(y)>>32)
if aL==0{d=c
goto a
}
g=base.I32_wrap_i64(aL)
bp= *_i32(a,uint32(l0)+uint32(_consts[304]))
if uint32(bp)<uint32(g){d=c
goto a
}
D= *_i32(a,uint32(l0)+uint32(_consts[305]))
bq=base.B2i32(uint32(g)<uint32(D))
aB=base.I32_wrap_i64(y)
if bq&base.B2i32(aB&-16384!=83886080)!=0{d=c
goto a
}
if uint32(aB&16128)<1280{d=c
goto a
}
l= *_i64(a,uint32(l0)+16)
if l!=0{goto A
}
B:d=base.B2i32((y|l)&192==0)
goto a
c:if k!=0{y=k
goto h
}
bD= *_i64(a,uint32(l0)+16)
L=base.B2i32(bD==0)
goto g
u:T=b&255
if uint32(T)<=191{goto C
}
aF=base.I64_extend_i32_u(b& -256)
if z!=1{w=aF
goto i
}
w=aF<<32|83887360
i: *_i64(a,uint32(l0)+8)=w
k=w
goto c
C:w=base.I64_extend_i32_u(T<<8)|(base.I64_extend_i32_u(b<<16&-16777216)|base.I64_extend_i32_u(b&-65536)<<32)
goto i
j: *_i64(a,uint32(l0)+8)=P
y=P
goto h
v:aA= -16777216
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_u(b<<16&aA|1280)
P=base.I64_extend_i32_u(int32(uint32(b)>>8)&65280)|base.I64_extend_i32_u(b&aA)<<32|83886080
goto j
z:bo= *_i32(a,uint32(l1)+8)
x= *_i64(a,uint32(bo+int32(uint32(b)>>10)&4194296))
C=base.I32_wrap_i64(x)
ao=255
ap=(l2-C>>8)*(C&127)+base.I32_wrap_i64(int64(uint64(x)>>40))&ao-2
aq=base.I32_div_s(ap,int32(254))
ar=aq+base.I32_wrap_i64(int64(uint64(x)>>48))&ao
if C&128!=0{goto D
}
av=ar-2
aw=254
ax=base.I32_div_s(av,aw)
ay=ax
az=(av-ax*aw)<<16+131072
E:P=base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(x)>>32))&-16777216+ay<<24|(az|((ap-aq*254)<<8+512)))<<32|83887360
goto j
y:aa=0
aX=m.G0
h=aX-112
m.G0=h
aY= *_i32(a,uint32(l4))
if aY<=aa{goto F
}
an=aa
G:m.G0=h+112
L=an
goto g
x:Y=int32(uint32(b)>>8)&31
if 2<uint32(Y){d=c
goto a
}
aW= *_i32(a,uint32(l1)+8)
Z=aW+int32(uint32(b)>>10)&4194296
O= *_i64(a,uint32(Z))
*_i64(a,uint32(l0)+8)=O
if Y!=2{k=O
goto c
}
bv= *_i64(a,uint32(Z)+8)
*_i64(a,uint32(l0)+16)=bv
k=O
goto c
w:U=int32(uint32(b)>>8)&31
if 2<uint32(U){d=c
goto a
}
aV= *_i32(a,uint32(l1)+4)
V=aV+int32(uint32(b)>>11)&2097148
n= *_i32(a,uint32(V))
W=n&255
if uint32(W)<=191{goto H
}
aG=base.I64_extend_i32_u(n& -256)
if n&15==1{goto I
}
aH=aG
J:N=aH
K: *_i64(a,uint32(l0)+8)=N
if U!=2{k=N
goto c
}
o= *_i32(a,uint32(V)+4)
X=o&255
if uint32(X)<=191{goto L
}
aI=base.I64_extend_i32_u(o& -256)
if o&15==1{goto M
}
aJ=aI
N:aK=aJ
O: *_i64(a,uint32(l0)+16)=aK
bu= *_i64(a,uint32(l0)+8)
k=bu
goto c
H:N=base.I64_extend_i32_u(W<<8)|(base.I64_extend_i32_u(n<<16&-16777216)|base.I64_extend_i32_u(n&-65536)<<32)
goto K
I:aH=aG<<32|83887360
goto J
L:aK=base.I64_extend_i32_u(X<<8)|(base.I64_extend_i32_u(o<<16&-16777216)|base.I64_extend_i32_u(o&-65536)<<32)
goto O
M:aJ=aI<<32|83887360
goto N
F:bw=int64(*_i32(a,uint32(l0)+uint32(_consts[306])))
aZ= *_i32(a,uint32(l1)+12)
A=aZ+int32(uint32(b)>>12)&1048574
a0=int32(*_u16(a,uint32(A)))
a1=int32(*_u16(a,uint32(A)+2))
a2=Fn33208(m,l0,l1,-1,a0<<16|a1,l4)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2!=0{goto P
}
Fn33209(m,l0,511,4311744768,0,l4)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
Q: *_i32(a,uint32(h)+8)=A+4
e=Fn34966(m,h+12,h+8,l4)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
a7= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+4)=a7
a8=Fn34968(m,e,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
if a8==0{goto k
}
f= -1
j=c
l:ab= *_i32(a,uint32(e)+32)
s=int32(*_i16(a,uint32(e)+28))
ac=s>>5
if s<0{goto R
}
ad=ac
S:if ad==0{q=f
r=j
goto d
}
ba= *_i32(a,uint32(e)+40)
if s&2!=0{goto T
}
ae=ba
U:t=int32(*_u16(a,uint32(ae)))
if 384<=uint32(t){goto V
}
p=t
W:if p==f{goto X
}
if j!=0{goto Y
}
ag=s
ah=ac
ai=ab
Z:if ag<0{goto aa
}
aj=ah
ab:if aj==1{goto ac
}
ad:B=p
ae:Fn33209(m,l0,B,4311744768,0,l4)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
q=B
r=0
d:bh=Fn34968(m,e,l4)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if bh!=0{f=q
j=r
goto l
}
if r==0{goto k
}
ak=q
af:bB= *_i64(a,uint32(l0)+8)
bC= *_i64(a,uint32(l0)+16)
Fn33209(m,l0,ak,bB,bC,l4)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
k:al=0
bm= *_i32(a,uint32(l4))
if bm<=al{goto ag
}
am=al
ah:Fn34967(m,e)
a=m.M
bn=m.ExcPending
if bn==0{an=am
goto G
}
b:return 0
P:bx= *_i64(a,uint32(l0)+8)
by= *_i64(a,uint32(l0)+16)
Fn33209(m,l0,511,bx,by,l4)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
goto Q
ai:bj=Fn34968(m,e,l4)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if bj!=0{f=p
j=1
goto l
}
ak=p
goto af
R:ad=ab
goto S
T:ae=e+30
goto U
V:if uint32((t-8256)&65535)<65472{q=f
r=j
goto d
}
p=t-7808
goto W
X:if j!=0{B=f
goto ae
}
q=f
r=0
goto d
Y:bz= *_i64(a,uint32(l0)+8)
bA= *_i64(a,uint32(l0)+16)
Fn33209(m,l0,f,bz,bA,l4)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
af=int32(*_i16(a,uint32(e)+28))
bc= *_i32(a,uint32(e)+32)
ag=af
ah=af>>5
ai=bc
goto Z
aa:aj=ai
goto ab
ac:bd= *_i32(a,uint32(e)+92)
be=Fn33208(m,l0,l1,-1,bd,l4)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if be!=0{goto ai
}
goto ad
ag: *_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=bw|6442450944
am=1
goto ah
D:as=ar-4
at=251
au=base.I32_div_s(as,at)
ay=au
az=(as-au*at)<<16+262144
goto E
A:aM=int64(uint64(l)>>32)
if aM==0{goto aj
}
i=base.I32_wrap_i64(aM)
E= *_i32(a,uint32(l0)+uint32(_consts[305]))
if uint32(E)<=uint32(g){goto ak
}
if uint32(E)<=uint32(i){goto m
}
u= *_i32(a,uint32(l0)+uint32(_consts[307]))
br=base.B2i32(uint32(u)<uint32(g))
bs=base.B2i32(uint32(u)<uint32(i))
aC=br&bs
if uint32(u)<uint32(g){I=aC
goto e
}
if uint32(u)<uint32(i){I=aC
goto e
}
F= *_i32(a,uint32(l0)+uint32(_consts[308]))
if uint32(F)<uint32(g){goto al
}
aE=F
am:J=base.B2i32(uint32(i)<=uint32(aE))
n:if J==0{d=c
goto a
}
v=base.I32_wrap_i64(l)
if uint32(v)<65536{d=c
goto a
}
if uint32(D)<=uint32(i){K=v
goto o
}
if v&-16384!=83886080{d=c
goto a
}
K=v
o:if uint32(K&16128)<1280{d=c
goto a
}
goto B
aj:if uint32(g)<uint32(D){d=c
goto a
}
if uint64(l)<65536{d=c
goto a
}
K=base.I32_wrap_i64(l)
goto o
ak:J=base.B2i32(uint32(E)<=uint32(i))
goto n
e:J=I
goto n
m:I=0
goto e
al:G=l0+7240
aD=F
an:if uint32(i)<=uint32(aD){goto m
}
H= *_i32(a,uint32(G))
if uint32(H)<uint32(g){G=G+4
aD=H
goto an
}
aE=H
goto am
}
func Fn34199(m*base.Module,l0 int32)int32{a:=m.M
var l,aF,c,W,X,F,aG,t,q,aH,n,aI,G,aJ,u,aK int32
var aL,Y,aM,aN,aO,aP,Z,aQ,aa,aR,aS,ab,aT,aU,aV,aW int32
var aX,aY,ac,aZ,a0,v,a1,b,a2,e,a3,a4,a5,ad,a6,a7 int32
var a8,a9,ba,bb,H,I,bc,ae,w,af,J,ag,bd,x,be,K int32
var y,L,ah,ai,aj,z,bf,ak,bg,al,am,bh,A,an,bi,bj int32
var B,bk,bl,bm,ao,bn,ap,j,d,bo,aq,bp,bq,br,ar,bs int32
var bt,bu,bv,as,at,bw,au,bx,f,by,av,aw,bz,N,bA,bB int32
var bC,bD,bE,bF,O,bG,bH,C,bI,bJ,ax,bK,P,bL,bM,ay int32
var g,h,bN,o,bO,bP,bQ,bR,Q,bS,bT,bU,k,bV,bW,az int32
var bX,R,bY,aA,aB,aC,r,S,bZ,aD,T,b0,D,s,b1,p int32
var b2,U,b3,E,b4,b5,b6,b7,b8,V,b9,ca,cb,aE,cc,i int32
var cd,ce float64
_,_,_,_,_=aK,a4,bi,bQ,b4
l=0
aF=m.G0
c=aF-288
m.G0=c
*_i32(a,uint32(c)+284)=l
*_i32(a,uint32(c)+12)=c+16
W=c+12
X=129
F=c+284
aG= *_i32(a,uint32(l0)+8)
t=int32(*_i16(a,uint32(l0)+4))
if t<l{goto s
}
q=t>>5
t:aH= *_i32(a,uint32(F))
if aH<=0{goto u
}
h:aL= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+4)=aL
Y= *_i32(a,uint32(c)+284)
if 0<Y{i=l
goto c
}
if Y== -124{i=l
goto c
}
aM= *(*int32)(unsafe.Add(a,_consts[309]))
if aM==2{goto i
}
aN=Fn35370(m,28249692)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto i
}
Fn33793(m,19,22222)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Z=Fn35240(m,21777,21778,0,c+284)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[310]))=Z
aa= *_i32(a,uint32(c)+284)
if 0<aa{goto v
}
*_i32(a,uint32(Z)+16)=22223
aR= *(*int32)(unsafe.Add(a,_consts[310]))
*_i32(a,uint32(aR)+20)=20621
aS= *_i32(a,uint32(c)+284)
ab=aS
w: *(*int32)(unsafe.Add(a,_consts[311]))=ab
Fn35371(m,28249692)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(c)+284)
if aU<=0{goto j
}
i=0
c:m.G0=c+288
return i
s:q=aG
goto t
u:if t&1!=0{goto x
}
n= *_i32(a,uint32(W))
if n!=0{goto y
}
x: *_i32(a,uint32(F))=1
goto h
y:if q<=0{u=n
goto d
}
if X<q{u=n
goto d
}
aI= *_i32(a,uint32(l0)+16)
if t&2!=0{goto z
}
G=aI
A:if G==n{u=n
goto d
}
Fn35776(m,n,G,q)
a=m.M
aJ= *_i32(a,uint32(W))
u=aJ
d:aK=Fn35780(m,u,X,q,F)
a=m.M
goto h
z:G=l0+6
goto A
j:Fn35368(m,28249652)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[310]))
ac=Fn35250(m,aY,c+16)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[312]))
Fn37808(m,a0)
a=m.M
if ac!=0{i=ac
goto c
}
v=0
a1=m.G0
b=a1-224
m.G0=b
*_i32(a,uint32(b)+220)=v
a2=2
*_u16(a,uint32(b)+160)=uint16(a2)
*_i32(a,uint32(b)+156)=26254004
e=Fn35679(m,v,25894712,b+220)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn35666(m,e,25894735,e,b+220)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ad=Fn34194(m,l0,b+220)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if ad!=0{goto B
}
C:Fn35503(m,b+156)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
D:bb= *_i32(a,uint32(b)+220)
if 0<bb{o=v
goto e
}
H=b+156
I=0
bc= *_i32(a,uint32(b)+164)
ae=int32(*_i16(a,uint32(b)+160))
if ae<I{goto E
}
w=ae>>5
F:af=16
J=b+af
ag=129
bd=m.G0
x=bd-af
m.G0=x
if J==0{al=0
goto G
}
be= *_i32(a,uint32(H)+8)
K=int32(*_i16(a,uint32(H)+4))
if K<0{goto H
}
y=K>>5
I:if I<y{goto J
}
L=y
K:ah=y-L
if w<ah{goto L
}
ai=ah
M:aj=0
if aj<=w{goto N
}
z=aj
O:if z<=ag{goto P
}
Q: *_i32(a,uint32(x)+12)=0
bg=Fn35781(m,J,ag,z,x+12)
a=m.M
al=bg
G:m.G0=x+16
am=b+16
bh=0
*_u8(a,uint32(al+am))=uint8(bh)
A=am
R:an=int32(*_u8(a,uint32(A)))
if an!=47{goto S
}
bn=58
*_u8(a,uint32(A))=uint8(bn)
T:A=A+1
goto R
i:aV= *(*int32)(unsafe.Add(a,_consts[311]))
if 0<aV{i=l
goto c
}
aW= *_i32(a,uint32(c)+284)
if 0<aW{i=l
goto c
}
goto j
a:return 0
v: *(*int32)(unsafe.Add(a,_consts[310]))=0
ab=aa
goto w
U: *_i32(a,uint32(b)+16)=ad
Fn35513(m,b+156,1,b+16,-1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=ba
goto D
B:a7= *_i32(a,uint32(b)+220)
if a7<=0{goto U
}
goto C
e:Fn35641(m,e)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(b)+220)
bQ=Fn35521(m,b+156)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bP<=0{goto V
}
Q=0
if o==Q{k=Q
goto k
}
bS= *_i32(a,uint32(o))
bT= *_i32(a,uint32(bS)+4)
m.T0[bT].(func(*base.Module,int32))(m,o)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
k=Q
k:m.G0=b+224
if k==0{i=v
goto c
}
Fn35368(m,28249652)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[310]))
az=Fn35250(m,bW,c+16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if az!=0{V=az
goto f
}
R=0
bY= *_i32(a,uint32(l0)+8)
aA=int32(*_i16(a,uint32(l0)+4))
if aA<R{goto W
}
aB=aA>>5
X:aC=1
r=aB+aC
S=Fn34278(m,r<<(uint(aC)%32))
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if S==0{V=R
goto f
}
*_i32(a,uint32(c)+8)=S
aD=c+8
T=c+284
b0= *_i32(a,uint32(l0)+8)
D=int32(*_i16(a,uint32(l0)+4))
if D<0{goto Y
}
s=D>>5
Z:b1= *_i32(a,uint32(T))
if b1<=0{goto aa
}
l:b5= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c))=b5
b6= *(*int32)(unsafe.Add(a,_consts[310]))
Fn35252(m,b6,S,k,c+284)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(c)+284)
if 0<b8{V=R
goto f
}
aE=k
ab:cc= *(*int32)(unsafe.Add(a,_consts[312]))
Fn37808(m,cc)
a=m.M
i=aE
goto c
E:w=bc
goto F
H:y=be
goto I
J:L=I
goto K
L:ai=w
goto M
N:z=ai
goto O
P:bf= *_i32(a,uint32(H)+16)
if K&2!=0{goto ac
}
ak=bf
ad:Fn35272(m,L<<1+ak,J,z)
a=m.M
goto Q
ac:ak=b+162
goto ad
b:Fn35641(m,g)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
o=h
goto e
ae:ap=0
j=B
af:d=Fn35654(m,e,ap,b+220)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
aq=0
bp=Fn35656(m,d,aq,aq,b+220)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if d==0{goto ag
}
br= *_i32(a,uint32(d)+108)
ar=br
ah:if ar!=3{goto ai
}
bs=Fn35656(m,d,1,0,b+220)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn35656(m,d,2,0,b+220)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
as=bs
at=bu
aj:bw= *_i32(a,uint32(b)+220)
if 0<bw{goto m
}
au=b+220
cd=Fn34200(m,as,au)
a=m.M
ce=Fn34200(m,at,au)
a=m.M
bx= *_i32(a,uint32(b)+220)
if 0<bx{goto m
}
f=Fn34278(m,24)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
av= *_i32(a,uint32(b)+220)
if f!=0{goto n
}
if 0<av{goto n
}
*_i32(a,uint32(b)+220)=7
g=d
h=j
goto b
S:if an!=0{goto T
}
bi=Fn35666(m,e,b+16,e,b+220)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
B=0
bk= *_i32(a,uint32(b)+220)
if B<bk{o=B
goto e
}
if e==0{goto ak
}
bl= *_i32(a,uint32(e)+104)
bm= *_i32(a,uint32(e)+108)
ao=base.B2i32(bl<bm-1)
al:if ao!=0{goto ae
}
g=0
h=B
goto b
ak:ao=0
goto al
am:g=d
h=P
goto b
ag:ar=0
goto ah
ai:as=25894752
at=25894800
goto aj
o:if e==0{goto an
}
bL= *_i32(a,uint32(e)+104)
bM= *_i32(a,uint32(e)+108)
ay=base.B2i32(bL<bM-1)
ao:if ay!=0{ap=d
j=P
goto af
}
goto am
m: *_i32(a,uint32(b)+220)=0
P=j
goto o
n:if av<=0{goto ap
}
if f==0{g=d
h=j
goto b
}
ax=j
aq:Fn33742(m,f)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
g=d
h=ax
goto b
ap: *_f64(a,uint32(f)+16)=ce
*_f64(a,uint32(f)+8)=cd
*_i32(a,uint32(f))=bp
if j!=0{C=j
goto p
}
aw=Fn34278(m,24)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if aw!=0{goto ar
}
O=0
bG= *_i32(a,uint32(b)+220)
if O<bG{ax=O
goto aq
}
*_i32(a,uint32(b)+220)=7
Fn33742(m,f)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
g=d
h=O
goto b
p:Fn35879(m,C,f,b+220)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+220)
if bJ<=0{P=C
goto o
}
g=d
h=C
goto b
ar:N=Fn35873(m,aw,22224,0,b+220)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+220)
if bB<=0{C=N
goto p
}
bC= *_i32(a,uint32(N))
bD= *_i32(a,uint32(bC)+4)
m.T0[bD].(func(*base.Module,int32))(m,N)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn33742(m,f)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
g=d
h=0
goto b
an:ay=0
goto ao
V:k=o
goto k
f:b9= *_i32(a,uint32(k))
ca= *_i32(a,uint32(b9)+4)
m.T0[ca].(func(*base.Module,int32))(m,k)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aE=V
goto ab
W:aB=bY
goto X
Y:s=b0
goto Z
aa:if r<0{goto q
}
if D&1!=0{goto q
}
p= *_i32(a,uint32(aD))
if r==0{goto r
}
if p!=0{goto r
}
q: *_i32(a,uint32(T))=1
goto l
r:if s<=0{E=p
goto g
}
if r<s{E=p
goto g
}
b2= *_i32(a,uint32(l0)+16)
if D&2!=0{goto as
}
U=b2
at:if U==p{E=p
goto g
}
Fn35776(m,p,U,s)
a=m.M
b3= *_i32(a,uint32(aD))
E=b3
g:b4=Fn35780(m,E,r,s,T)
a=m.M
goto l
as:U=l0+6
goto at
}
func Fn34438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var r,a7,b,a8,s,ao,ap,W,a9,H,I,X,J,j,aq,Y int32
var Z,ba,bb,bc,aa,K,bd,ar,c,ab,be,as,L,bf,bg,bh int32
var bi,bj,bk,bl,bm,N,bn,bo,bp,bq,br,bs,bt,bu,O,bv int32
var bw,bx,by,bz,P,bA,bB,bC,bD,t,bE,at,bF,au,av,bG int32
var aw,ac,f,bH,bI,ax,bJ,bK,bL,bM,bN,Q,ay,az,aA,k int32
var aB,aC,bO,ad,aD,e,aE,aF,bP,d,bQ,bR,ae,R,bS,aG int32
var aH,aI,bT,B,bU,af,S,l,T,aJ,aK,aL,aM,aN,bV,C int32
var bW,bX,aO,aP,D,U,ag,ah,ai,bY,aQ,aR,n,u,g,h int32
var o,bZ,aS,aj,v,aT,b0,aU,ak,w,aV,aW,aX,b1,aY,E int32
var x,F,y,G,al,z,aZ,b2,a0,p,am,a1,b3,a2,b4,a3 int32
var b5,a4,b6,a5,an,V,b7,b8,b9,i,q,ca,cb,cc,a6,A int32
_,_,_,_,_=bi,bq,by,bJ,bY
r=0
a7=m.G0
b=a7-80
m.G0=b
a8= *_i32(a,uint32(l5))
if r<a8{A=r
goto e
}
s= *_i32(a,uint32(l0)+8)
if s!=0{goto n
}
ao=l2
o:if ao!=0{A=r
goto e
}
if l3!=0{goto p
}
W=1
q:if l1!=0{goto r
}
H=9005765
s:if W<=0{A=r
goto e
}
I=l0+16
X=0
J=l2&base.B2i32(s!=X)
j=X
aq=X
Y=r
t:if l3!=0{goto u
}
K=aq
v:if K!=0{goto w
}
c=0
x:ab=0
*_i32(a,uint32(b)+52)=ab
*_i32(a,uint32(b)+4)=40
*_i32(a,uint32(b))=b+9
*_u16(a,uint32(b)+8)=uint16(ab)
be= *_i32(a,uint32(l5))
if ab<be{goto y
}
L=b+72
*_i32(a,uint32(L))=H
if H==0{goto z
}
bf=Fn37997(m,H)
a=m.M
*_i32(a,uint32(L)+4)=bf
A:bg= *_i32(a,uint32(L))
bh= *_i32(a,uint32(b)+76)
bi=Fn34270(m,b,bg,bh,l5)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if J==0{goto f
}
bk=int32(*_u8(a,uint32(s)))
if bk==0{goto f
}
bl=Fn34273(m,b,95,l5)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
N=b- -64
*_i32(a,uint32(N))=s
if s==0{goto B
}
bn=Fn37997(m,s)
a=m.M
*_i32(a,uint32(N)+4)=bn
C:bo= *_i32(a,uint32(N))
bp= *_i32(a,uint32(b)+68)
bq=Fn34270(m,bl,bo,bp,l5)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
f:if c==0{goto g
}
bs=int32(*_u8(a,uint32(c)))
if bs==0{goto g
}
bt=Fn34273(m,b,95,l5)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
O=b+56
*_i32(a,uint32(O))=c
if c==0{goto D
}
bv=Fn37997(m,c)
a=m.M
*_i32(a,uint32(O)+4)=bv
E:bw= *_i32(a,uint32(O))
bx= *_i32(a,uint32(b)+60)
by=Fn34270(m,bt,bw,bx,l5)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
g:P=0
bA= *_i32(a,uint32(l5))
if P<bA{i=P
q=P
goto c
}
bB= *_i32(a,uint32(l0)+40)
bC= *_i32(a,uint32(bB)+4)
bD= *_i32(a,uint32(b))
t=Fn35250(m,bC,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if t==0{goto F
}
at=0
*_i32(a,uint32(b)+72)=at
bF= *_i32(a,uint32(l5))
if bF<=at{goto G
}
H:Q=0
ay= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(l0)+8)
if J!=0{goto I
}
aA=az
J:E=Q
x=Q
F=ay
y=ay
G=az
al=Q
z=aA
h:if E!=0{goto K
}
p=0
L:am= *_i32(a,uint32(l0))
if x|am!=0{goto M
}
N:if F|y!=0{goto O
}
P:if z|G!=0{goto Q
}
R:if c|p!=0{goto S
}
a5=1
T:if a5==0{goto b
}
if al==0{i=Y
q=1
goto c
}
b: *_i32(a,uint32(l0)+8)=z
*_i32(a,uint32(l0))=x
*_i32(a,uint32(l0)+4)=y
an=1
V=0
if c==V{i=an
q=V
goto c
}
if p==0{goto i
}
b7=int32(*_u8(a,uint32(p)))
if b7==0{goto i
}
Fn35881(m,I,p,j)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
i=an
q=V
c:ca=int32(*_u8(a,uint32(b)+8))
if ca!=0{goto U
}
j:if q==0{A=i
goto e
}
a6=j+1
if W!=a6{j=a6
aq=c
Y=i
goto t
}
A=0
e:m.G0=b+80
return A&1
n:ao=0
goto o
p:ap= *_i32(a,uint32(l0)+20)
if ap==0{A=r
goto e
}
W=ap
goto q
r:a9= *_i32(a,uint32(l0))
H=a9
goto s
u:Z=0
if j<Z{aa=Z
goto k
}
ba= *_i32(a,uint32(I)+4)
if ba<=j{aa=Z
goto k
}
bb= *_i32(a,uint32(I)+12)
bc= *_i32(a,uint32(bb+j<<2))
aa=bc
k:K=aa
goto v
w:bd=Fn37997(m,K)
a=m.M
if 4<=uint32(bd){goto V
}
ar=0
W:c=ar
goto x
V:ar=K
goto W
y:as=0
i=as
q=as
goto c
z: *_i32(a,uint32(L)+4)=0
goto A
a:return 0
B: *_i32(a,uint32(N)+4)=0
goto C
D: *_i32(a,uint32(O)+4)=0
goto E
F:i=Y
q=1
goto c
d:bZ=Fn37990(m,u,9005765)
a=m.M
if bZ!=0{goto X
}
aS=l0
Y:aj= *_i32(a,uint32(aS))
*_i32(a,uint32(b)+72)=aj
v= *_i32(a,uint32(l0)+4)
if g!=0{goto Z
}
ak=v
aa:w= *_i32(a,uint32(l0)+8)
if J!=0{goto ab
}
aV=w
ac:if h==0{E=n
x=aj
F=v
y=ak
G=w
al=o
z=aV
goto h
}
if w!=0{goto ad
}
aW=h
ae:if J!=0{goto af
}
aX=w
ag:b1=int32(*_u8(a,uint32(h)))
if b1!=0{goto ah
}
aY=aX
ai:E=n
x=aj
F=v
y=ak
G=w
al=o
z=aY
goto h
aj:k= *_i32(a,uint32(f))
*_i32(a,uint32(b)+72)=k
aB=95
aC=Fn37989(m,k,aB)
a=m.M
bO=int32(*_u8(a,uint32(aC)))
if bO==aB{goto ak
}
ad=0
al:aD=0
*_u8(a,uint32(ad))=uint8(aD)
e=ad+1
aE=95
aF=Fn37989(m,e,aE)
a=m.M
bP=int32(*_u8(a,uint32(aF)))
if bP==aE{goto am
}
d=aD
an:if d==0{goto ao
}
bR=0
*_u8(a,uint32(d))=uint8(bR)
ae=d-e
ap:R=0
if ae!=4{goto aq
}
bS=int32(*_i8(a,uint32(e)))
if base.B2i32(uint32((bS&223-65)&255)<26)==0{goto ar
}
if d==0{goto as
}
aH=95
aI=Fn37989(m,d,aH)
a=m.M
bT=int32(*_u8(a,uint32(aI)))
if bT==aH{goto at
}
B=0
au:if B==0{goto av
}
bU=0
*_u8(a,uint32(B))=uint8(bU)
af=B-d
S=d
l=B
T=e
aw:if af&-2==2{goto ax
}
D=af
U=S
ag=T
ah=R
ai=l
l:bY=base.B2i32(3<uint32(D))
if 3<uint32(D){goto ay
}
aQ=U
az:if 3<uint32(D){goto aA
}
aR=0
aB:n=aR
u=k
g=ag
h=ah
o=aQ
goto d
G:au=95
av=Fn37989(m,t,au)
a=m.M
bG=int32(*_u8(a,uint32(av)))
if bG==au{goto aC
}
aw=0
aD:if aw==0{goto aE
}
f=Fn34278(m,56)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if f!=0{goto aF
}
bL= *_i32(a,uint32(l5))
if 0<bL{goto m
}
*_i32(a,uint32(l5))=7
m:Fn35879(m,l4,f,l5)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l5))
if bN<=0{goto aj
}
*_i32(a,uint32(b)+72)=0
goto H
aC:aw=av
goto aD
aE: *_i32(a,uint32(b)+72)=t
ac=0
n=P
u=t
g=ac
h=ac
o=ac
goto d
aF:bI=Fn37997(m,t)
a=m.M
ax=0
*_i32(a,uint32(f)+52)=ax
*_i32(a,uint32(f)+4)=40
*_i32(a,uint32(f))=f+9
*_u16(a,uint32(f)+8)=uint16(ax)
bJ=Fn34270(m,f,t,bI,l5)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto m
I:aA=Q
goto J
ak:ad=aC
goto al
am:d=aF
goto an
ao:bQ=Fn37997(m,e)
a=m.M
ae=bQ
goto ap
ax:if l==0{goto aG
}
aM=95
aN=Fn37989(m,l,aM)
a=m.M
bV=int32(*_u8(a,uint32(aN)))
if bV==aM{goto aH
}
C=0
aI:if C==0{goto aJ
}
bX=0
*_u8(a,uint32(C))=uint8(bX)
aO=C
aP=C-l
aK:D=aP
U=l
ag=T
ah=S
ai=aO
goto l
av:aJ=Fn37997(m,d)
a=m.M
if aJ&-2!=2{D=aJ
U=d
ag=e
ah=R
ai=0
goto l
}
aK=0
n=aK
u=k
g=e
h=d
o=aK
goto d
aq:af=ae
S=e
l=d
T=0
goto aw
ar:n=e
u=k
g=0
h=R
o=d
goto d
as:aG=0
n=aG
u=k
g=e
h=R
o=aG
goto d
at:B=aI
goto au
aG:aL=0
n=aL
u=k
g=T
h=S
o=aL
goto d
aH:C=aN
goto aI
aJ:bW=Fn37997(m,l)
a=m.M
aO=0
aP=bW
goto aK
ay:aQ=ai
goto az
aA:aR=U
goto aB
X:aS=b+72
goto Y
Z:if v!=0{goto aL
}
aT=g
aM:b0=int32(*_u8(a,uint32(g)))
if b0!=0{goto aN
}
aU=v
aO:ak=aU
goto aa
aL:aT=v
goto aM
aN:aU=aT
goto aO
ab:aV=0
goto ac
ad:aW=w
goto ae
af:aX=0
goto ag
ah:aY=aW
goto ai
K:if c!=0{goto aP
}
aZ=E
aQ:b2=int32(*_u8(a,uint32(E)))
if b2!=0{goto aR
}
a0=0
aS:p=a0
goto L
aP:aZ=c
goto aQ
aR:a0=aZ
goto aS
M:a1=0
if base.B2i32(x==a1)^base.B2i32(am==a1)!=0{goto b
}
b3=Fn37990(m,am,x)
a=m.M
if b3!=0{goto b
}
goto N
O:a2=0
if base.B2i32(y==a2)^base.B2i32(F==a2)!=0{goto b
}
b4=Fn37990(m,F,y)
a=m.M
if b4!=0{goto b
}
goto P
Q:a3=0
if base.B2i32(G==a3)^base.B2i32(z==a3)!=0{goto b
}
b5=Fn37990(m,G,z)
a=m.M
if b5!=0{goto b
}
goto R
S:a4=0
if base.B2i32(c==a4)^base.B2i32(p==a4)!=0{goto b
}
b6=Fn37990(m,c,p)
a=m.M
a5=base.B2i32(b6==0)
goto T
i:Fn35884(m,I,j)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
i=an
q=V
goto c
U:cb= *_i32(a,uint32(b))
Fn34280(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto j
goto j
}
func Fn35150(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,L,N,n,O,x,ag,bo,h,ah,o,bp,r,y,ai,z int32
var b,P,e,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,A,B int32
var Q,aK,R,aL,aM,c,d,aN,aO,aP,aQ,S,aR,aS,aT,s int32
var i,j,t,k,u,C,D,aU,p,T,aV,aW,E,U,F,V int32
var W,X,v,Y,G,bq,aX,aY,Z,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,a7,a8,a9,ba,l,H,q,I,w,bb,aa,J,bc,ab,ac int32
var ad,bd,be,bf,bg,bh,bi,bj,f,g,bk,bl,ae,bm,bn,K int32
var br,bs int32
_=bq
af=0
L= *_i32(a,uint32(l0)+4)
N= *_i32(a,uint32(L)+56)
if N!=0{goto f
}
n=af
g:O= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
ag=(O-x)>>1
bo= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+16)
ah=bo-h
if ag<ah{goto h
}
o=ah
i:bp= *_i32(a,uint32(L)+24)
r= *_i32(a,uint32(l0)+24)
if N==0{goto d
}
if o<=0{goto d
}
F=N
V=h
W=n
X=r
v=x
Y=h
j:if uint32(O)<=uint32(v){a5=F
a6=V
a7=W
a8=X
a9=v
ba=Y
goto k
}
G=int32(*_u16(a,uint32(v)))
bq=base.B2i32(G&64512==56320)
if G&64512==56320{goto l
}
aX=F
m:if G&64512==56320{goto n
}
aY=0
o:Z=aX
aZ=V
a0=W
a1=X
a2=v+aY
a3=Y
p:if Z&-2048==55296{goto q
}
a4=10
r: *_i32(a,uint32(l1))=a4
a5=Z
a6=aZ
a7=a0
a8=a1
a9=a2
ba=a3
k: *_i32(a,uint32(L)+56)=a5
l=a6
H=a7
q=a8
I=a9
w=ba
e:bb=0
if q==bb{K=bb
goto a
}
aa=l-w
if aa==0{goto s
}
J=aa&7
if J!=0{goto t
}
bg=J
bh=H
bi=q
bj=aa
u:if 4294967288<uint32(w-l){K=bg
goto a
}
f=bi
g=bh
bk=bj
v: *_i32(a,uint32(f))=g
*_i32(a,uint32(f+28))=g+7
*_i32(a,uint32(f+24))=g+6
*_i32(a,uint32(f+20))=g+5
bl=4
*_i32(a,uint32(f+16))=g+bl
*_i32(a,uint32(f+12))=g+3
ae=8
*_i32(a,uint32(f+ae))=g+2
*_i32(a,uint32(f+bl))=g+1
bm=f+32
bn=bk-ae
if bn!=0{f=bm
g=g+ae
bk=bn
goto v
}
K=bm
a:br= *_i32(a,uint32(l1))
if 0<br{goto b
}
if uint32(O)<=uint32(I){goto b
}
bs= *_i32(a,uint32(l0)+20)
if uint32(l)<uint32(bs){goto b
}
*_i32(a,uint32(l1))=15
b: *_i32(a,uint32(l0)+24)=K
*_i32(a,uint32(l0)+16)=l
*_i32(a,uint32(l0)+8)=I
return
f:n= -1
goto g
h:o=ag
goto i
d:if bp==26242204{goto w
}
y=127
x:if o<16{goto y
}
ai=int32(uint32(o)>>4)
z=ai
b=x
P=af
z:e=P+h
aj=int32(*_u16(a,uint32(b)))
*_u8(a,uint32(e))=uint8(aj)
ak=2
al=int32(*_u16(a,uint32(b+ak)))
*_u8(a,uint32(e+1))=uint8(al)
am=4
an=int32(*_u16(a,uint32(b+am)))
*_u8(a,uint32(e+ak))=uint8(an)
ao=6
ap=int32(*_u16(a,uint32(b+ao)))
*_u8(a,uint32(e+3))=uint8(ap)
aq=8
ar=int32(*_u16(a,uint32(b+aq)))
*_u8(a,uint32(e+am))=uint8(ar)
as=10
at=int32(*_u16(a,uint32(b+as)))
*_u8(a,uint32(e+5))=uint8(at)
au=12
av=int32(*_u16(a,uint32(b+au)))
*_u8(a,uint32(e+ao))=uint8(av)
aw=14
ax=int32(*_u16(a,uint32(b+aw)))
*_u8(a,uint32(e+7))=uint8(ax)
ay=int32(*_u16(a,uint32(b+16)))
*_u8(a,uint32(e+aq))=uint8(ay)
az=int32(*_u16(a,uint32(b+18)))
*_u8(a,uint32(e+9))=uint8(az)
aA=int32(*_u16(a,uint32(b+20)))
*_u8(a,uint32(e+as))=uint8(aA)
aB=int32(*_u16(a,uint32(b+22)))
*_u8(a,uint32(e+11))=uint8(aB)
aC=int32(*_u16(a,uint32(b+24)))
*_u8(a,uint32(e+au))=uint8(aC)
aD=int32(*_u16(a,uint32(b+26)))
*_u8(a,uint32(e+13))=uint8(aD)
aE=int32(*_u16(a,uint32(b+28)))
*_u8(a,uint32(e+aw))=uint8(aE)
aF=int32(*_u16(a,uint32(b+30)))
*_u8(a,uint32(e+15))=uint8(aF)
if uint32(y)<uint32((aF|(aE|(aD|(aC|(aB|(aA|(az|(ay|(ax|(av|(at|(ar|(ap|(an|(aj|al)))))))))))))))&65535){aJ=z
A=e
B=b
goto A
}
aG=P+16
aH=b+32
aI=1
if aI<z{z=z-aI
b=aH
P=aG
goto z
}
aJ=0
A=aG+h
B=aH
A:Q=ai-aJ
aK=Q<<4
R=o-aK
if r==0{goto B
}
aL=aK+h
if Q<=0{s=A
i=n
j=r
t=B
k=aL
u=R
goto c
}
aM=Q+1
c=n
d=r
C: *_i32(a,uint32(d))=c
*_i32(a,uint32(d+60))=c+15
*_i32(a,uint32(d+56))=c+14
*_i32(a,uint32(d+52))=c+13
aN=12
*_i32(a,uint32(d+48))=c+aN
*_i32(a,uint32(d+44))=c+11
*_i32(a,uint32(d+40))=c+10
*_i32(a,uint32(d+36))=c+9
aO=8
*_i32(a,uint32(d+32))=c+aO
*_i32(a,uint32(d+28))=c+7
*_i32(a,uint32(d+24))=c+6
*_i32(a,uint32(d+20))=c+5
aP=16
aQ=4
*_i32(a,uint32(d+aP))=c+aQ
*_i32(a,uint32(d+aN))=c+3
*_i32(a,uint32(d+aO))=c+2
S=1
*_i32(a,uint32(d+aQ))=c+S
aR=d- -64
aS=c+aP
aT=aM-S
if uint32(S)<uint32(aT){aM=aT
c=aS
d=aR
goto C
}
s=A
i=aS
j=aR
t=B
k=aL
u=R
c:if u<=0{l=s
H=i
q=j
I=t
w=k
goto e
}
C=s
D=t
aU=u+1
D:p=int32(*_u16(a,uint32(D)))
if uint32(p)<=uint32(y){goto E
}
E=C
F:U=D+2
if uint32(p)<=uint32(y){l=E
H=i
q=j
I=U
w=k
goto e
}
if p&64512!=55296{Z=p
aZ=E
a0=i
a1=j
a2=U
a3=k
goto p
}
F=p
V=E
W=i
X=j
v=U
Y=k
goto j
w:y=255
goto x
y:s=h
i=n
j=r
t=x
k=h
u=o
goto c
B:s=A
i=n
j=0
t=B
k=h
u=R
goto c
E: *_u8(a,uint32(C))=uint8(p)
T=1
aV=C+T
aW=aU-T
if T<aW{C=aV
D=D+2
aU=aW
goto D
}
E=aV
goto F
l:aX=G+F<<10-56613888
goto m
n:aY=2
goto o
q:a4=12
goto r
s:K=q
goto a
t:bc=J
ab=H
ac=q
G: *_i32(a,uint32(ac))=ab
ad=ac+4
bd=1
be=ab+bd
bf=bc-bd
if bf!=0{bc=bf
ab=be
ac=ad
goto G
}
bg=ad
bh=be
bi=ad
bj=l-w-J
goto u
}
func Fn35853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,ba,h,bb,ah,w,l,x,n,ai,bc,y,aj,ak,al,am int32
var an,ao,N,O,ap,aq,ar,o,z,p,as,j,bd,P,at,au int32
var av,aw,Q,ax,ay,az,c,i,be,R,aA,q,aB,S,A,aC int32
var aD,B,aE,C,bf,T,aF,D,bg,U,aG,E,V,aH,F,bh int32
var W,aI,aJ,r,aK,aL,bi,k,e,f,s,X,aM,aN,aO,Y int32
var aP,Z,G,aa,H,aQ,aR,I,aS,aT,bj,aU,aV,aW,aX,aY int32
var ab,t,J,ac,bk,bl,bm,ad,aZ,bn,ae,a0,af,a1,a2,a3 int32
var ag,bo,u,K,L,v,a4,a5,g,a6,a7,a8,a9,d int32
b=0
ba=m.G0
h=ba-4000
m.G0=h
if l4==b{d=b
goto a
}
bb= *_i32(a,uint32(l4))
if 0<bb{d=b
goto a
}
if l0==0{goto c
}
if l1< -1{goto c
}
if l3<0{goto c
}
if l2!=0{goto f
}
if l3==0{goto f
}
c: *_i32(a,uint32(l4))=1
d=b
a:m.G0=h+4000
return d
f:if 1001<=l1{goto j
}
switch l1+1{case 0:goto k
case 1:g=l1
goto d
default:}
o=b
z=h
p=b
as=b
l:j=int32(*_u16(a,uint32(l0+o<<1)))
if uint32(j)<=127{goto m
}
if j&63488==55296{goto n
}
au=o
av=j
o: *_i32(a,uint32(z))=av
aw=au
Q=p
p:ax=1
ay=as+ax
az=aw+ax
if az<l1{o=az
z=z+4
p=Q
as=ay
goto l
}
c=Q
i=ay
q:if 0<c{goto r
}
R=c
s:if i<=c{g=R
goto d
}
aA=R
q=128
aB=72
S=0
A=c
t:aC=2147483647
aD=0
if i!=1{goto u
}
aH=aD
F=aC
v:bh= *_i32(a,uint32(h+aH<<2))
W=bh&2147483647
if uint32(W)<uint32(F){goto w
}
aI=F
x:if W<q{goto y
}
aJ=aI
z:r=aJ
A:aK=r-q
aL=A+1
bi=base.I32_div_s(S+A^2147483647,aL)
if bi<aK{goto B
}
k=aA
e=aL*aK+S
f=aB
s=A
X=0
C:aM= *_i32(a,uint32(h+X<<2))
aN=aM&2147483647
if uint32(aN)<uint32(r){goto D
}
if aN!=r{u=k
K=e
L=f
v=s
goto g
}
if f<=10{goto E
}
aO=36-f
F:if 35<f{goto G
}
Y=aO
H:if e<Y{goto I
}
aP=e
Z=k
G=46
aa=l2+k<<1
H=Y
J:aQ=aP-H
aR=36-H
I=base.I32_div_s(aQ,aR)
if Z<l3{goto K
}
L:aU=1
aV=Z+aU
aW=26
aX=G+(0-f)+aW
if G<f{goto M
}
aY=aW
N:if aX<=0{goto O
}
ab=aY
P:if ab<=I{aP=I
Z=aV
G=G+36
aa=aa+2
H=ab
goto J
}
t=I
J=aV
Q:if J<l3{goto R
}
S:if c==s{goto T
}
bm=base.I32_div_s(e,int32(2))
ad=bm
U:aZ=s+1
bn=base.I32_div_s(ad,aZ)
ae=bn+ad
if ae<456{goto V
}
a0=0
af=ae
W:a1=a0+36
a2=base.I32_div_u_s(af,int32(35))
if 15959<uint32(af){a0=a1
af=a2
goto W
}
a3=a1
ag=a2
X:bo=base.I32_div_s(ag*36,ag+38)
u=J+1
K=0
L=bo+a3
v=aZ
g:a4=X+1
if a4!=i{k=u
e=K
f=L
s=v
X=a4
goto C
}
a5=1
if v<i{aA=u
q=r+a5
aB=L
S=K+a5
A=v
goto t
}
g=u
d:if l4==0{goto b
}
if g<0{goto b
}
a6= *_i32(a,uint32(l4))
if 0<a6{goto b
}
if g<l3{goto Y
}
if l3==g{goto Z
}
a8=15
aa:a9=a8
ab: *_i32(a,uint32(l4))=a9
b:d=g
goto a
j: *_i32(a,uint32(l4))=31
d=b
goto a
e: *_i32(a,uint32(l4))=10
d=0
goto a
h: *_i32(a,uint32(l4))=10
d=0
goto a
k:ah=int32(*_u16(a,uint32(l0)))
if ah==0{goto ac
}
w=ah
l=b
x=h
n=b
ai=b
ad:if 1000<=l{goto ae
}
if uint32(w&65535)<=127{goto af
}
y=w&65535
if y&63488==55296{goto ag
}
am=l
an=y
ah: *_i32(a,uint32(x))=an
ao=am
N=n
ai:O=1
ap=ai+O
aq=ao+O
ar=int32(*_u16(a,uint32(l0+aq<<(uint(O)%32))))
if ar!=0{w=ar
l=aq
x=x+4
n=N
ai=ap
goto ad
}
c=N
i=ap
goto q
ac:g=0
goto d
ae: *_i32(a,uint32(l4))=31
d=0
goto a
af: *_i32(a,uint32(x))=0
if n<l3{goto aj
}
ak:ao=l
N=n+1
goto ai
aj:bc=base.I32_extend8_s(w)
*_u16(a,uint32(l2+n<<1))=uint16(bc)
goto ak
ag:if y&56320!=55296{goto h
}
aj=1
ak=l+aj
al=int32(*_u16(a,uint32(l0+ak<<(uint(aj)%32))))
if al&64512!=56320{goto h
}
am=ak
an=y<<10+al-56613888
goto ah
m: *_i32(a,uint32(z))=0
if p<l3{goto al
}
am:aw=o
Q=p+1
goto p
al:bd=base.I32_extend8_s(j)
*_u16(a,uint32(l2+p<<1))=uint16(bd)
goto am
n:if j&56320!=55296{goto e
}
P=o+1
if l1<=P{goto e
}
at=int32(*_u16(a,uint32(l0+P<<1)))
if at&64512!=56320{goto e
}
au=P
av=j<<10+at-56613888
goto o
r:if c<l3{goto an
}
ao:R=c+1
goto s
an:be=45
*_u16(a,uint32(l2+c<<1))=uint16(be)
goto ao
u:B=h
aE=aD
C=aC
ap:bf= *_i32(a,uint32(B))
T=bf&2147483647
if uint32(T)<uint32(C){goto aq
}
aF=C
ar:if T<q{goto as
}
D=aF
at:bg= *_i32(a,uint32(B+4))
U=bg&2147483647
if uint32(U)<uint32(D){goto au
}
aG=D
av:if U<q{goto aw
}
E=aG
ax:V=aE+2
if i&-2!=V{B=B+8
aE=V
C=E
goto ap
}
if i&1==0{r=E
goto A
}
aH=V
F=E
goto v
aq:aF=T
goto ar
as:D=C
goto at
au:aG=U
goto av
aw:E=D
goto ax
w:aI=W
goto x
y:aJ=F
goto z
B: *_i32(a,uint32(l4))=5
d=0
goto a
D:u=k
K=e+1
L=f
v=s
goto g
E:aO=26
goto F
G:Y=1
goto H
I:t=e
J=k
goto Q
K:aS=aQ-I*aR+H
if aS<26{goto ay
}
aT=22
az:bj=base.I32_extend8_s(aT+aS)
*_u16(a,uint32(aa))=uint16(bj)
goto L
ay:aT=97
goto az
M:aY=aX
goto N
O:ab=aU
goto P
R:if t<=25{goto aA
}
ac=t+22
i:bk=base.I32_extend8_s(ac)
*_u16(a,uint32(l2+J<<1))=uint16(bk)
goto S
aA:if aM<0{ac=t+65
goto i
}
ac=t+97
goto i
T:bl=base.I32_div_s(e,int32(700))
ad=bl
goto U
V:a3=0
ag=ae
goto X
Y:a7=0
*_u16(a,uint32(l2+g<<1))=uint16(a7)
if a6== -124{a9=a7
goto ab
}
goto b
Z:a8= -124
goto aa
}
func Fn36037(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,eL,k,eM,bS,bT,eN,F,eO,h,eP,eQ,G,bU,eR,eS int32
var eT,bV,bW,eU,eV,bX,ab,bY,eW,eX,eY,aN,eZ,e0,bZ,b0 int32
var b1,aO,b2,aP,H,I,aQ,e1,e2,b3,b4,b5,ac,ad,e3,e4 int32
var e5,c,o,aR,e6,e7,aS,J,e8,b6,aT,e9,b7,l,fa,b8 int32
var fb,d,f,fc,j,b9,aU,ca,fd,cb,ae,K,cc,fe,aV,cd int32
var ce,cf,af,ff,cg,ch,aW,ci,fg,cj,ag,L,ck,fh,aX,cl int32
var cm,cn,ah,fi,co,cp,aY,cq,fj,cr,ai,N,cs,fk,aZ,ct int32
var cu,cv,aj,fl,cw,cx,a0,cy,fm,cz,ak,O,cA,fn,a1,cB int32
var cC,cD,fo,cE,fp,cF,i,n,a2,r,cG,cH,cI,cJ,a3,cK int32
var cL,cM,a4,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var c0,c1,al,am,a5,an,a6,c2,c3,fq,a7,c4,c5,P,ao,ap int32
var a8,c6,a9,c7,c8,c9,da,db,s,aq,dc,e,fr,dd,fs,de int32
var ft,df,fu,dg,fv,dh,fw,di,fx,dj,fy,fz,dk,dl,dm,g int32
var dn,ba,do,fA,dp,ar,Q,dq,fB,bb,dr,ds,dt,as,fC,du int32
var dv,bc,dw,fD,dx,at,R,dy,fE,bd,dz,dA,dB,au,fF,dC int32
var dD,be,dE,fG,dF,av,S,dG,fH,bf,dH,dI,dJ,aw,fI,dK int32
var dL,bg,dM,fJ,dN,ax,T,dO,fK,bh,dP,dQ,dR,fL,b,p int32
var bi,fM,dS,fN,dT,fO,dU,u,ay,dV,dW,fP,fQ,fR,q,fS int32
var dX,dY,dZ,fT,az,d0,U,V,fU,bj,W,aA,fV,fW,fX,v int32
var fY,d1,X,bk,d2,d3,bl,w,bm,x,bn,fZ,f0,bo,d4,d5 int32
var d6,aB,aC,f1,f2,f3,d7,f4,f5,d8,d9,ea,bp,y,bq,z int32
var br,f6,f7,bs,eb,ec,ed,aD,aE,f8,f9,ga,ee,ef,gb,aF int32
var bt,bu,bv,eg,eh,ei,bw,ej,bx,ek,gc,aG,gd,ge,el,gf int32
var gg,gh,gi,gj,em,gk,gl,gm,by,gn,Y,gp,en,eo,ep,bz int32
var bA,bB,bC,gq,gr,gs,gt,bD,Z,gu,bE,bF,gv,eq,gw,gx int32
var gy,er,es,et,gz,aH,gA,gB,eu,gC,gD,gE,bG,A,ev,ew int32
var bH,B,bI,C,bJ,gF,gG,bK,ex,ey,ez,aI,aJ,gH,gI,gJ int32
var eA,gK,gL,eB,eC,gM,aa,bL,eD,eE,eF,bM,D,bN,E,bO int32
var gN,gO,bP,eG,eH,eI,aK,aL,gP,gQ,gR,eJ,gS,gT,eK,gU int32
var gV,gW,gX,aM,gY,bQ int32
var bR int64
_,_,_,_,_,_,_,_=fe,fh,fk,fn,fB,fE,fH,fK
t=0
eL=m.G0
k=eL-48
m.G0=k
eM= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(eM)+316)
bT= *(*int32)(unsafe.Add(a,_consts[313]))
if bT==t{goto L
}
b0=bT
M:if l2!=0{goto N
}
O:c=b0
t:o=Fn37997(m,c)
a=m.M
aR=0
if l1==aR{aS=aR
goto u
}
e6= *_i32(a,uint32(l1))
if e6!=0{aS=aR
goto u
}
e7= *_i32(a,uint32(l1)+1992)
aS=e7
u:if aS==0{goto P
}
Q:fa= *(*int32)(unsafe.Add(a,_consts[314]))
if fa==0{goto R
}
b8=0
Fn36001(m,-1,9810928,b8)
a=m.M
fb=m.ExcPending
if fb!=0{goto b
}
bQ=b8
v:m.G0=k+48
return bQ
L:eN=int32(*(*uint8)(unsafe.Add(a,_consts[315])))
if eN==0{goto S
}
T:bZ= *(*int32)(unsafe.Add(a,_consts[313]))
if bZ==0{c=l2
goto t
}
b0=bZ
goto M
S:F= *(*int32)(unsafe.Add(a,_consts[313]))
eO=m.G0
h=eO-112
m.G0=h
if F!=0{G=F
goto w
}
eP=Fn14095(m,h,64)
a=m.M
if eP!=0{G=8454998
goto w
}
eQ=0
*_u8(a,uint32(h)+64)=uint8(eQ)
G=h
w:bU=0
*_i32(a,uint32(h)+108)=bU
bR=0
*_i64(a,uint32(h)+100)=bR
*_i64(a,uint32(h)+92)=bR
*_i64(a,uint32(h)+84)=bR
*_i32(a,uint32(h)+80)=2
eR=Fn14053(m,G,bU,h+80,h+76)
a=m.M
eS=m.ExcPending
if eS!=0{goto b
}
if eR==0{goto U
}
eX=Fn36095(m,G)
a=m.M
eY=m.ExcPending
if eY!=0{goto b
}
aN=eX
V:m.G0=h+112
*(*int32)(unsafe.Add(a,_consts[313]))=aN
if F==0{goto x
}
if aN==F{goto x
}
Fn36083(m,F,0)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto b
}
x:e0=1
*(*uint8)(unsafe.Add(a,_consts[315]))=uint8(e0)
goto T
b:return 0
U:eT= *_i32(a,uint32(h)+76)
bV= *_i32(a,uint32(eT)+24)
if bV!=0{goto W
}
bW=G
X:eU=Fn36095(m,bW)
a=m.M
eV=m.ExcPending
if eV!=0{goto b
}
bX= *_i32(a,uint32(h)+76)
if bX!=0{goto Y
}
Z:aN=eU
goto V
W:bW=bV
goto X
Y:ab=bX
aa:bY= *_i32(a,uint32(ab)+28)
eW= *_i32(a,uint32(ab)+24)
Fn38023(m,eW)
a=m.M
Fn38023(m,ab)
a=m.M
if bY!=0{ab=bY
goto aa
}
goto Z
N:b1=8454998
aO=0
b2=int32(*_u8(a,uint32(l2)))
if b2==aO{ac=b1
ad=aO
goto i
}
aP=l2+1
H=b1
I=b2
ab:aQ=int32(*_u8(a,uint32(H)))
if aQ==0{goto ac
}
if I==aQ{goto y
}
e1=Fn37838(m,I)
a=m.M
e2=Fn37838(m,aQ)
a=m.M
if e1==e2{goto y
}
ac=H
ad=I
i:e3=Fn37838(m,ad)
a=m.M
e4=int32(*_u8(a,uint32(ac)))
e5=Fn37838(m,e4)
a=m.M
if e3-e5!=0{c=l2
goto t
}
goto O
ad:ac=b4
ad=aO
goto i
ac:ac=H
ad=I
goto i
y:b3=1
b4=H+b3
b5=int32(*_u8(a,uint32(aP)))
if b5!=0{aP=aP+b3
H=b4
I=b5
goto ab
}
goto ad
ae:d=k+32
f=0
fc=m.G0
j=fc-16
switch int32(1){case 0:goto af
case 1:goto ag
default:}
*(*int32)(unsafe.Add(a,_consts[12]))=5
p= -1
d:if p!=0{u=t
ay=t
goto j
}
bi=1
fM=Fn37997(m,c)
a=m.M
dS=Fn37984(m,c,46,fM+bi)
a=m.M
if dS==0{u=bi
ay=t
goto j
}
fN=int32(*_u8(a,uint32(dS)+1))
if 9<uint32((fN-48)&255){u=bi
ay=t
goto j
}
dT=Fn37795(m,c,k+32)
a=m.M
fO=m.ExcPending
if fO!=0{goto b
}
dU=0
u=base.B2i32(dT==dU)
ay=base.B2i32(dT!=dU)
j:if bS==0{goto z
}
dV=1
dW=Fn19840(m,l,85,-1)
a=m.M
fP=m.ExcPending
if fP!=0{goto b
}
if dW<0{aG=dV
goto A
}
fQ= *_i32(a,uint32(l)+56)
fR=Fn19877(m,fQ,dW)
a=m.M
q=Fn19682(m,fR)
a=m.M
fS=m.ExcPending
if fS!=0{goto b
}
if q==0{aG=dV
goto A
}
dX=0
if u==dX{U=t
V=dX
goto B
}
dY=46
dZ=Fn37989(m,c,dY)
a=m.M
fT=int32(*_u8(a,uint32(dZ)))
if fT==dY{goto ah
}
az=0
ai:if az==0{goto aj
}
U=az
V=c+o-az
B:if q==0{goto ak
}
fU= *_i32(a,uint32(q))
bj=fU
al:if 0<bj{goto am
}
an:Fn19551(m,q)
a=m.M
gc=m.ExcPending
if gc!=0{goto b
}
aG=0
A:switch bS-1{case 0,1:goto ao
default:case 3:goto ap
}
z:by=Fn19055(m,13)
a=m.M
gn=m.ExcPending
if gn!=0{goto b
}
if by==0{goto k
}
Y= *_i32(a,uint32(l)+40)
if Y==0{goto aq
}
gp= *_i32(a,uint32(Y))
en=Fn19452(m,gp)
a=m.M
eo=0
if eo<en{goto ar
}
ep=eo
as:bz=ep
at:if bz<=0{goto k
}
bA=bz+1
au:bB=bA-2
bC=0
if Y==bC{goto av
}
gq= *_i32(a,uint32(Y))
gr=Fn19452(m,gq)
a=m.M
if bB<0{bD=bC
goto C
}
if gr<=bB{bD=bC
goto C
}
gs= *_i32(a,uint32(Y))
gt=Fn19453(m,gs,bB)
a=m.M
bD=gt
C:Z=bD
aw:if Z==0{goto ax
}
gu= *_i32(a,uint32(Z))
bE=gu
ay:bF= *_i32(a,uint32(bE)+12)
gv= *_i32(a,uint32(by)+12)
eq=bF-gv
if eq!=0{goto az
}
if bF==0{goto aA
}
gw= *_i32(a,uint32(bE)+16)
gx= *_i32(a,uint32(by)+16)
gy=Fn37983(m,gw,gx,bF)
a=m.M
er=gy
aB:es=er
aC:if es!=0{goto aD
}
if Z==0{goto aE
}
gz= *_i32(a,uint32(Z)+4)
aH=gz
aF:if aH!=0{goto aG
}
k:gA= *(*int32)(unsafe.Add(a,_consts[314]))
if gA!=0{goto aH
}
aI:eu= *_i32(a,uint32(l0)+8)
if eu!=0{goto aJ
}
aK:gD=Fn36095(m,8898569)
a=m.M
gE=m.ExcPending
if gE!=0{goto b
}
*_i32(a,uint32(l0)+8)=gD
l:aM= -11
m:Fn20024(m,l)
a=m.M
gY=m.ExcPending
if gY!=0{goto b
}
bQ=aM
goto v
P:J=0
if l1==J{l=J
goto f
}
e8= *_i32(a,uint32(l1))
if e8!=0{l=J
goto f
}
b6= *_i32(a,uint32(l1)+1896)
if b6==0{l=J
goto f
}
aT= *_i32(a,uint32(b6)+672)
if aT==0{l=J
goto f
}
e9=Fn16428(m,aT)
a=m.M
if e9!=0{goto aL
}
b7=0
aM:l=b7
f:if l!=0{goto ae
}
goto Q
aL:b7=aT
goto aM
R:bQ=0
goto v
a:p=b
goto d
ag:cE=int32(*_u8(a,uint32(c)))
if cE==58{goto aN
}
cF=c
aO:i=0
n=cF
a2=cE
r= -1
aP:cG=0
if base.B2i32(a2&255==58)&base.B2i32(r<cG)==cG{goto aQ
}
a4=1
cN=0
*_u16(a,uint32(j|i&7<<(uint(a4)%32)))=uint16(cN)
cO=n+a4
cP=int32(*_u8(a,uint32(n)+1))
if cP==cN{goto aR
}
if i!=7{dk=cP
dl=cO
dm=i
goto D
}
aS:p=0
goto d
af:b9=int32(*_i8(a,uint32(c)))
aU=b9-48
if 9<uint32(aU){b=f
goto a
}
ca=int32(*_i8(a,uint32(c)+1))
if 9<uint32(ca-48){goto aT
}
if b9==48{b=f
goto a
}
fd=int32(*_i8(a,uint32(c)+2))
cb=48
ae=fd-cb
K=10
cc=aU*K+ca-cb
fe=base.B2i32(uint32(ae)<uint32(K))
if uint32(ae)<uint32(K){goto aU
}
aV=cc
aV:if 255<uint32(aV){b=f
goto a
}
if uint32(ae)<uint32(K){goto aW
}
cd=2
aX:ce=aV
cf=cd
aY: *_u8(a,uint32(d))=uint8(ce)
af=c+cf
ff=int32(*_u8(a,uint32(af)))
if ff!=46{b=f
goto a
}
cg=af+1
ch=int32(*_i8(a,uint32(cg)))
aW=ch-48
if 9<uint32(aW){b=f
goto a
}
ci=int32(*_i8(a,uint32(af)+2))
if 9<uint32(ci-48){goto aZ
}
if ch==48{b=f
goto a
}
fg=int32(*_i8(a,uint32(af)+3))
cj=48
ag=fg-cj
L=10
ck=aW*L+ci-cj
fh=base.B2i32(uint32(ag)<uint32(L))
if uint32(ag)<uint32(L){goto a0
}
aX=ck
a1:if 255<uint32(aX){b=f
goto a
}
if uint32(ag)<uint32(L){goto a2
}
cl=2
a3:cm=aX
cn=cl
a4: *_u8(a,uint32(d)+1)=uint8(cm)
ah=cn+cg
fi=int32(*_u8(a,uint32(ah)))
if fi!=46{b=f
goto a
}
co=ah+1
cp=int32(*_i8(a,uint32(co)))
aY=cp-48
if 9<uint32(aY){b=f
goto a
}
cq=int32(*_i8(a,uint32(ah)+2))
if 9<uint32(cq-48){goto a5
}
if cp==48{b=f
goto a
}
fj=int32(*_i8(a,uint32(ah)+3))
cr=48
ai=fj-cr
N=10
cs=aY*N+cq-cr
fk=base.B2i32(uint32(ai)<uint32(N))
if uint32(ai)<uint32(N){goto a6
}
aZ=cs
a7:if 255<uint32(aZ){b=f
goto a
}
if uint32(ai)<uint32(N){goto a8
}
ct=2
a9:cu=aZ
cv=ct
ba: *_u8(a,uint32(d)+2)=uint8(cu)
aj=cv+co
fl=int32(*_u8(a,uint32(aj)))
if fl!=46{b=f
goto a
}
cw=aj+1
cx=int32(*_i8(a,uint32(cw)))
a0=cx-48
if 9<uint32(a0){b=f
goto a
}
cy=int32(*_i8(a,uint32(aj)+2))
if uint32(cy-48)<=9{goto bb
}
cC=a0
cD=1
bc: *_u8(a,uint32(d)+3)=uint8(cC)
fo=int32(*_u8(a,uint32(cw+cD)))
p=base.B2i32(fo==0)
goto d
aT:ce=aU
cf=1
goto aY
aU:aV=ae+cc*K
goto aV
aW:cd=3
goto aX
aZ:cm=aW
cn=1
goto a4
a0:aX=ag+ck*L
goto a1
a2:cl=3
goto a3
a5:cu=aY
cv=1
goto ba
a6:aZ=ai+cs*N
goto a7
a8:ct=3
goto a9
bb:if cx==48{b=f
goto a
}
fm=int32(*_i8(a,uint32(aj)+3))
cz=48
ak=fm-cz
O=10
cA=a0*O+cy-cz
fn=base.B2i32(uint32(ak)<uint32(O))
if uint32(ak)<uint32(O){goto bd
}
a1=cA
be:if 255<uint32(a1){b=f
goto a
}
if uint32(ak)<uint32(O){goto bf
}
cB=2
bg:cC=a1
cD=cB
goto bc
bd:a1=ak+cA*O
goto be
bf:cB=3
goto bg
aN:fp=int32(*_u8(a,uint32(c)+1))
if fp==58{cF=c+1
goto aO
}
p=0
goto d
bh:g=0
dn=int32(*_i8(a,uint32(s)))
ba=dn-48
if 9<uint32(ba){b=g
goto a
}
do=int32(*_i8(a,uint32(s)+1))
if 9<uint32(do-48){goto bi
}
if dn==48{b=g
goto a
}
fA=int32(*_i8(a,uint32(s)+2))
dp=48
ar=fA-dp
Q=10
dq=ba*Q+do-dp
fB=base.B2i32(uint32(ar)<uint32(Q))
if uint32(ar)<uint32(Q){goto bj
}
bb=dq
bk:if 255<uint32(bb){b=g
goto a
}
if uint32(ar)<uint32(Q){goto bl
}
dr=2
bm:ds=bb
dt=dr
bn: *_u8(a,uint32(d)+12)=uint8(ds)
as=s+dt
fC=int32(*_u8(a,uint32(as)))
if fC!=46{b=g
goto a
}
du=as+1
dv=int32(*_i8(a,uint32(du)))
bc=dv-48
if 9<uint32(bc){b=g
goto a
}
dw=int32(*_i8(a,uint32(as)+2))
if 9<uint32(dw-48){goto bo
}
if dv==48{b=g
goto a
}
fD=int32(*_i8(a,uint32(as)+3))
dx=48
at=fD-dx
R=10
dy=bc*R+dw-dx
fE=base.B2i32(uint32(at)<uint32(R))
if uint32(at)<uint32(R){goto bp
}
bd=dy
bq:if 255<uint32(bd){b=g
goto a
}
if uint32(at)<uint32(R){goto br
}
dz=2
bs:dA=bd
dB=dz
bt: *_u8(a,uint32(d)+13)=uint8(dA)
au=dB+du
fF=int32(*_u8(a,uint32(au)))
if fF!=46{b=g
goto a
}
dC=au+1
dD=int32(*_i8(a,uint32(dC)))
be=dD-48
if 9<uint32(be){b=g
goto a
}
dE=int32(*_i8(a,uint32(au)+2))
if 9<uint32(dE-48){goto bu
}
if dD==48{b=g
goto a
}
fG=int32(*_i8(a,uint32(au)+3))
dF=48
av=fG-dF
S=10
dG=be*S+dE-dF
fH=base.B2i32(uint32(av)<uint32(S))
if uint32(av)<uint32(S){goto bv
}
bf=dG
bw:if 255<uint32(bf){b=g
goto a
}
if uint32(av)<uint32(S){goto bx
}
dH=2
by:dI=bf
dJ=dH
bz: *_u8(a,uint32(d)+14)=uint8(dI)
aw=dJ+dC
fI=int32(*_u8(a,uint32(aw)))
if fI!=46{b=g
goto a
}
dK=aw+1
dL=int32(*_i8(a,uint32(dK)))
bg=dL-48
if 9<uint32(bg){b=g
goto a
}
dM=int32(*_i8(a,uint32(aw)+2))
if uint32(dM-48)<=9{goto bA
}
dQ=bg
dR=1
bB: *_u8(a,uint32(d)+15)=uint8(dQ)
fL=int32(*_u8(a,uint32(dK+dR)))
b=base.B2i32(fL==0)
goto a
D:i=i+1
n=dl
a2=dk
r=dm
goto aP
bC:fz=int32(*_u8(a,uint32(a5)+1))
dk=fz
dl=a5+1
dm=r
goto D
g:dc=int32(*_u16(a,uint32(j)))
e=8
fr=dc<<(uint(e)%32)|int32(uint32(dc)>>(uint(e)%32))
*_u16(a,uint32(d))=uint16(fr)
dd=int32(*_u16(a,uint32(j)+2))
fs=dd<<(uint(e)%32)|int32(uint32(dd)>>(uint(e)%32))
*_u16(a,uint32(d)+2)=uint16(fs)
de=int32(*_u16(a,uint32(j)+4))
ft=de<<(uint(e)%32)|int32(uint32(de)>>(uint(e)%32))
*_u16(a,uint32(d)+4)=uint16(ft)
df=int32(*_u16(a,uint32(j)+6))
fu=df<<(uint(e)%32)|int32(uint32(df)>>(uint(e)%32))
*_u16(a,uint32(d)+6)=uint16(fu)
dg=int32(*_u16(a,uint32(j)+8))
fv=dg<<(uint(e)%32)|int32(uint32(dg)>>(uint(e)%32))
*_u16(a,uint32(d)+8)=uint16(fv)
dh=int32(*_u16(a,uint32(j)+10))
fw=dh<<(uint(e)%32)|int32(uint32(dh)>>(uint(e)%32))
*_u16(a,uint32(d)+10)=uint16(fw)
di=int32(*_u16(a,uint32(j)+12))
fx=di<<(uint(e)%32)|int32(uint32(di)>>(uint(e)%32))
*_u16(a,uint32(d)+12)=uint16(fx)
dj=int32(*_u16(a,uint32(j)+14))
fy=dj<<(uint(e)%32)|int32(uint32(dj)>>(uint(e)%32))
*_u16(a,uint32(d)+14)=uint16(fy)
if aq==0{goto bh
}
p=1
goto d
E:c6=1
a9=j+a8<<(uint(c6)%32)
c7=(P-a8)<<(uint(c6)%32)+2
if c7!=0{goto bD
}
bE:if 6<P{s=ao
aq=ap
goto g
}
c8=1
c9=7-P
if c9<=c8{goto bF
}
da=c9
bG:db=da<<1
if db==0{s=ao
aq=ap
goto g
}
base.MemoryFill(m,a9,int32(0),db)
s=ao
aq=ap
goto g
h: *_u16(a,uint32(j|i&7<<1))=uint16(al)
a5=n+am
an=int32(*_u8(a,uint32(a5)))
if an==0{goto bH
}
a6=0
if i==7{b=a6
goto a
}
if an==58{goto bC
}
if an!=46{b=a6
goto a
}
if base.B2i32(r<0)&base.B2i32(uint32(i)<=5)!=0{b=a6
goto a
}
c2=1
c3=i+c2
fq=0
*_u16(a,uint32(j|c3&7<<(uint(c2)%32)))=uint16(fq)
a7=c3
F:c4=0
c5=base.B2i32(an==c4)
if r<c4{s=n
aq=c5
goto g
}
P=a7
ao=n
ap=c5
a8=r
goto E
G:cR=4
cS=cQ+a3<<(uint(cR)%32)
cT=int32(*_i8(a,uint32(n)+2))
cU=cT-48
if 10<=uint32(cU){goto bI
}
cW=cU
bJ:cX=cS<<(uint(cR)%32)+cW
cY=int32(*_i8(a,uint32(n)+3))
cZ=cY-48
if 10<=uint32(cZ){goto bK
}
c1=cZ
bL:al=cX<<4+c1
am=4
goto h
bM:cQ=cM-87
goto G
aQ:cH=base.I32_extend8_s(a2)
cI=cH-48
if 10<=uint32(cI){goto bN
}
a3=cI
bO:cK=int32(*_i8(a,uint32(n)+1))
cL=cK-48
if uint32(cL)<10{cQ=cL
goto G
}
cM=cK|32
if uint32(cM-97)<=5{goto bM
}
al=a3
am=1
goto h
bN:cJ=cH|32
if 5<uint32(cJ-97){goto aS
}
a3=cJ-87
goto bO
aR:P=i
ao=cO
ap=a4
a8=i
goto E
bP:al=cX
am=3
goto h
bQ:al=cS
am=2
goto h
bI:cV=cT|32
if 5<uint32(cV-97){goto bQ
}
cW=cV-87
goto bJ
bK:c0=cY|32
if 5<uint32(c0-97){goto bP
}
c1=c0-87
goto bL
bH:if 0<=r{a7=i
goto F
}
if i==7{a7=i
goto F
}
p=0
goto d
bD:base.MemoryCopy(m,a9-P<<1+14,a9,c7)
goto bE
bF:da=c8
goto bG
bi:ds=ba
dt=1
goto bn
bj:bb=ar+dq*Q
goto bk
bl:dr=3
goto bm
bo:dA=bc
dB=1
goto bt
bp:bd=at+dy*R
goto bq
br:dz=3
goto bs
bu:dI=be
dJ=1
goto bz
bv:bf=av+dG*S
goto bw
bx:dH=3
goto by
bA:if dL==48{b=g
goto a
}
fJ=int32(*_i8(a,uint32(aw)+3))
dN=48
ax=fJ-dN
T=10
dO=bg*T+dM-dN
fK=base.B2i32(uint32(ax)<uint32(T))
if uint32(ax)<uint32(T){goto bR
}
bh=dO
bS:if 255<uint32(bh){b=g
goto a
}
if uint32(ax)<uint32(T){goto bT
}
dP=2
bU:dQ=bh
dR=dP
goto bB
bR:bh=ax+dO*T
goto bS
bT:dP=3
goto bU
n:Fn19551(m,q)
a=m.M
gX=m.ExcPending
if gX!=0{goto b
}
aM=0
goto m
ah:az=dZ
goto ai
aj:d0=0
U=d0
V=d0
goto B
ak:bj= -1
goto al
am:W=0
bV:aA=0
if q==aA{v=aA
goto o
}
if W<0{v=aA
goto o
}
fV= *_i32(a,uint32(q))
if fV<=W{v=aA
goto o
}
fW= *_i32(a,uint32(q)+4)
fX= *_i32(a,uint32(fW+W<<2))
v=fX
o:fY= *_i32(a,uint32(v))
switch fY-2{case 0:goto bW
default:case 5:goto bX
}
c:ek=W+1
if bj!=ek{W=ek
goto bV
}
goto an
bX:if u!=0{goto c
}
ef= *_i32(a,uint32(v)+4)
gb= *_i32(a,uint32(ef)+8)
aF= *_i32(a,uint32(ef))
if base.B2i32(p!=0)&base.B2i32(aF!=16)!=0{goto c
}
if ay&base.B2i32(aF!=4)!=0{goto c
}
bt=0
if aF==bt{bx=bt
goto H
}
bu=gb
bv=k+32
eg=aF
bY:eh=int32(*_u8(a,uint32(bu)))
ei=int32(*_u8(a,uint32(bv)))
if eh==ei{goto bZ
}
bx=eh-ei
H:if bx==0{goto n
}
goto c
bW:if u==0{goto c
}
d1= *_i32(a,uint32(v)+4)
X= *_i32(a,uint32(d1)+8)
bk= *_i32(a,uint32(d1))
if bk==0{goto c
}
if bk==o{goto b0
}
b1:if U==0{goto c
}
f4=int32(*_u8(a,uint32(X)))
if f4!=42{goto c
}
f5=int32(*_u8(a,uint32(X)+1))
if f5!=46{goto c
}
if V!=bk-1{goto c
}
d8=X+1
if V==0{goto b2
}
d9=int32(*_u8(a,uint32(U)))
if d9!=0{goto b3
}
ed=d8
b4:aD=ed
aE=0
p:f8=Fn37838(m,aE)
a=m.M
f9=int32(*_u8(a,uint32(aD)))
ga=Fn37838(m,f9)
a=m.M
ee=f8-ga
b5:if ee!=0{goto c
}
goto n
b0:if o==0{goto b6
}
d2=int32(*_u8(a,uint32(c)))
if d2!=0{goto b7
}
d6=X
b8:aB=d6
aC=0
q:f1=Fn37838(m,aC)
a=m.M
f2=int32(*_u8(a,uint32(aB)))
f3=Fn37838(m,f2)
a=m.M
d7=f1-f3
b9:if d7==0{goto n
}
goto b1
b6:d7=0
goto b9
b7:d3=1
bl=c+d3
w=X
bm=o-d3
x=d2
ca:bn=int32(*_u8(a,uint32(w)))
if bn==0{aB=w
aC=x
goto q
}
if bm==0{aB=w
aC=x
goto q
}
if x!=bn{goto cb
}
cc:bo=1
d4=w+bo
d5=int32(*_u8(a,uint32(bl)))
if d5!=0{bl=bl+bo
w=d4
bm=bm-bo
x=d5
goto ca
}
d6=d4
goto b8
cb:fZ=Fn37838(m,x)
a=m.M
f0=Fn37838(m,bn)
a=m.M
if fZ!=f0{aB=w
aC=x
goto q
}
goto cc
b2:ee=0
goto b5
b3:ea=1
bp=U+ea
y=d8
bq=V-ea
z=d9
cd:br=int32(*_u8(a,uint32(y)))
if br==0{aD=y
aE=z
goto p
}
if bq==0{aD=y
aE=z
goto p
}
if z!=br{goto ce
}
cf:bs=1
eb=y+bs
ec=int32(*_u8(a,uint32(bp)))
if ec!=0{bp=bp+bs
y=eb
bq=bq-bs
z=ec
goto cd
}
ed=eb
goto b4
ce:f6=Fn37838(m,z)
a=m.M
f7=Fn37838(m,br)
a=m.M
if f6!=f7{aD=y
aE=z
goto p
}
goto cf
bZ:bw=1
ej=eg-bw
if ej!=0{bu=bu+bw
bv=bv+bw
eg=ej
goto bY
}
bx=bt
goto H
I:gi= *(*int32)(unsafe.Add(a,_consts[314]))
if gi!=0{goto cg
}
ch:em= *_i32(a,uint32(l0)+8)
if em!=0{goto ci
}
cj:gl=Fn36095(m,8898393)
a=m.M
gm=m.ExcPending
if gm!=0{goto b
}
*_i32(a,uint32(l0)+8)=gl
goto l
ap:if aG!=0{goto z
}
goto I
ao:if aG==0{goto I
}
gd= *(*int32)(unsafe.Add(a,_consts[314]))
if gd!=0{goto ck
}
cl:el= *_i32(a,uint32(l0)+8)
if el!=0{goto cm
}
cn:gg=Fn36095(m,8898513)
a=m.M
gh=m.ExcPending
if gh!=0{goto b
}
*_i32(a,uint32(l0)+8)=gg
goto l
ck:Fn36001(m,-1,9811021,0)
a=m.M
ge=m.ExcPending
if ge!=0{goto b
}
goto cl
cm:Fn36083(m,el,0)
a=m.M
gf=m.ExcPending
if gf!=0{goto b
}
goto cn
cg: *_i32(a,uint32(k)+16)=c
Fn36001(m,-1,9811079,k+16)
a=m.M
gj=m.ExcPending
if gj!=0{goto b
}
goto ch
ci:Fn36083(m,em,0)
a=m.M
gk=m.ExcPending
if gk!=0{goto b
}
goto cj
aG:bG= *_i32(a,uint32(aH))
A= *_i32(a,uint32(aH)+8)
if bG!=o{goto J
}
if o==0{goto co
}
ev=int32(*_u8(a,uint32(c)))
if ev!=0{goto cp
}
ez=A
cq:aI=ez
aJ=0
r:gH=Fn37838(m,aJ)
a=m.M
gI=int32(*_u8(a,uint32(aI)))
gJ=Fn37838(m,gI)
a=m.M
eA=gH-gJ
cr:if eA!=0{goto J
}
aM=0
goto m
aq:bz=0
goto at
ar:ep=en
goto as
av:Z=0
goto aw
ax:bE=0
goto ay
az:er=eq
goto aB
aA:es=0
goto aC
aD:et=bA-1
if 2<=et{bA=et
goto au
}
goto k
aE:aH=0
goto aF
aH:Fn36001(m,-1,9810966,0)
a=m.M
gB=m.ExcPending
if gB!=0{goto b
}
goto aI
aJ:Fn36083(m,eu,0)
a=m.M
gC=m.ExcPending
if gC!=0{goto b
}
goto aK
J:gK=int32(*_u8(a,uint32(A)))
if gK!=42{goto e
}
gL=int32(*_u8(a,uint32(A)+1))
if gL!=46{goto e
}
eB=46
eC=Fn37989(m,c,eB)
a=m.M
gM=int32(*_u8(a,uint32(eC)))
if gM==eB{goto cs
}
aa=0
ct:if aa==0{goto e
}
bL=c-aa+o
if bL!=bG-1{goto e
}
eD=A+1
if bL==0{goto cu
}
eE=int32(*_u8(a,uint32(aa)))
if eE!=0{goto cv
}
eI=eD
cw:aK=eI
aL=0
s:gP=Fn37838(m,aL)
a=m.M
gQ=int32(*_u8(a,uint32(aK)))
gR=Fn37838(m,gQ)
a=m.M
eJ=gP-gR
cx:if eJ!=0{goto e
}
aM=0
goto m
co:eA=0
goto cr
cp:ew=1
bH=c+ew
B=A
bI=o-ew
C=ev
cy:bJ=int32(*_u8(a,uint32(B)))
if bJ==0{aI=B
aJ=C
goto r
}
if bI==0{aI=B
aJ=C
goto r
}
if C!=bJ{goto cz
}
cA:bK=1
ex=B+bK
ey=int32(*_u8(a,uint32(bH)))
if ey!=0{bH=bH+bK
B=ex
bI=bI-bK
C=ey
goto cy
}
ez=ex
goto cq
cz:gF=Fn37838(m,C)
a=m.M
gG=Fn37838(m,bJ)
a=m.M
if gF!=gG{aI=B
aJ=C
goto r
}
goto cA
e:gS= *(*int32)(unsafe.Add(a,_consts[314]))
if gS!=0{goto cB
}
cC:eK= *_i32(a,uint32(l0)+8)
if eK!=0{goto cD
}
K:gV=Fn36095(m,8898339)
a=m.M
gW=m.ExcPending
if gW!=0{goto b
}
*_i32(a,uint32(l0)+8)=gV
goto l
cs:aa=eC
goto ct
cu:eJ=0
goto cx
cv:eF=1
bM=aa+eF
D=eD
bN=bL-eF
E=eE
cE:bO=int32(*_u8(a,uint32(D)))
if bO==0{aK=D
aL=E
goto s
}
if bN==0{aK=D
aL=E
goto s
}
if E!=bO{goto cF
}
cG:bP=1
eG=D+bP
eH=int32(*_u8(a,uint32(bM)))
if eH!=0{bM=bM+bP
D=eG
bN=bN-bP
E=eH
goto cE
}
eI=eG
goto cw
cF:gN=Fn37838(m,E)
a=m.M
gO=Fn37838(m,bO)
a=m.M
if gN!=gO{aK=D
aL=E
goto s
}
goto cG
cB: *_i32(a,uint32(k)+8)=A
*_i32(a,uint32(k)+4)=bG
*_i32(a,uint32(k))=c
Fn36001(m,-1,9819100,k)
a=m.M
gT=m.ExcPending
if gT!=0{goto b
}
goto cC
cD:Fn36083(m,eK,0)
a=m.M
gU=m.ExcPending
if gU!=0{goto b
}
goto K
goto K
}
func Fn36882(m*base.Module,l0 int32,l1 int32){a:=m.M
var b3,b,b4,b5,b6,b7,b8,b9,ca,cb,p,q,r,s,z,A int32
var B,cc,C,D,c,cd,E,F,ce,G,H,cf,I,J,K,cg int32
var ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,t int32
var u,L,N,O,cw,P,Q,d,cx,R,S,cy,T,U,cz,V int32
var W,X,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN int32
var cO,cP,v,w,Y,Z,aa,cQ,ab,ac,e,cR,ad,ae,cS,af int32
var ag,cT,ah,ai,aj,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4 int32
var c5,c6,c7,c8,c9,x,y,ak,al,am,da,an,ao,f,db,ap int32
var aq,dc,ar,as,dd,at,au,av,de,df,dg,dh,di,dj,dk,dl int32
var dm,dn,do,dp,dq,dr,ds,dt,aw,ax,ay,du,az,aA,g,dv int32
var aB,aC,dw,aD,aE,dx,aF,aG,aH,dy,dz,dA,dB,dC,dD,dE int32
var dF,dG,dH,dI,dJ,dK,dL,dM,dN,aI,aJ,aK,dO,aL,aM,h int32
var dP,aN,aO,dQ,aP,aQ,dR,aR,aS,aT,dS,dT,dU,dV,dW,dX int32
var dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,aU,aV int32
var aW,ec,aX,aY,i,ed,aZ,a0,ee,a1,a2,ef,a3,a4,a5,eg int32
var eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,a6 int32
var a7,a8,ew,a9,ba,j,ex,bb,bc,ey,bd,be,ez,bf,bg,bh int32
var eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP int32
var bi,bj,bk,eQ,bl,bm,k,eR,bn,bo,eS,bp,bq,eT,br,bs int32
var bt,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8 int32
var e9,bu,bv,bw,fa,bx,by,l,fb,bz,bA,fc,bB,bC,fd,bD int32
var bE,bF,fe,ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr int32
var fs,ft,bG,bH,bI,fu,bJ,bK,n,fv,bL,bM,fw,bN,bO,fx int32
var bP,bQ,bR,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK int32
var fL,fM,fN,bS,bT,fO,bU,bV,o,fP,bW,bX,fQ,bY,bZ,fR int32
var b0,b1,b2,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4 int32
var f5,f6,f7,f8,f9,ga,gb int32
var gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs int64
var gt,gu,gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI int64
var gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY int64
var gZ,g0,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd,he int64
var hf,hg,hh,hi,hj,hk,hl,hm int64
b3=m.G0
b=b3-416
m.G0=b
b4= *_i32(a,uint32(l0+16))
b5= *_i32(a,uint32(l0+20))
b6= *_i32(a,uint32(l0+24))
b7= *_i32(a,uint32(l0+28))
b8= *_i32(a,uint32(l0+4))
b9= *_i32(a,uint32(l0+8))
ca= *_i32(a,uint32(l0+12))
cb= *_i32(a,uint32(l0))
p=l1+88
gc= *_i64(a,uint32(p))
*_i64(a,uint32(b)+408)=gc
q=l1+80
gd= *_i64(a,uint32(q))
*_i64(a,uint32(b)+400)=gd
r=l1- -64
ge= *_i64(a,uint32(r))
*_i64(a,uint32(b)+368)=ge
s=l1+72
gf= *_i64(a,uint32(s))
*_i64(a,uint32(b)+376)=gf
gg= *_i64(a,uint32(q))
*_i64(a,uint32(b)+352)=gg
gh= *_i64(a,uint32(p))
*_i64(a,uint32(b)+360)=gh
z=b+384
A=b+368
B=b+352
cc= *_i32(a,uint32(B))
C= *_i32(a,uint32(A)+12)
D=22
c=1020
cd= *_i32(a,uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[316]))
E= *_i32(a,uint32(A)+8)
F=14
ce= *_i32(a,uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[317]))
G= *_i32(a,uint32(A)+4)
H=6
cf= *_i32(a,uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[318]))
I= *_i32(a,uint32(A))
J=255
K=2
cg= *_i32(a,uint32(I&J<<(uint(K)%32))+uint32(_consts[319]))
*_i32(a,uint32(z))=cc^(cd^(ce^(cf^cg)))
ch= *_i32(a,uint32(B)+4)
ci= *_i32(a,uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[316]))
cj= *_i32(a,uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[317]))
ck= *_i32(a,uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[318]))
cl= *_i32(a,uint32(G&J<<(uint(K)%32))+uint32(_consts[319]))
*_i32(a,uint32(z)+4)=ch^(ci^(cj^(ck^cl)))
cm= *_i32(a,uint32(B)+8)
cn= *_i32(a,uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[316]))
co= *_i32(a,uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[317]))
cp= *_i32(a,uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[318]))
cq= *_i32(a,uint32(E&J<<(uint(K)%32))+uint32(_consts[319]))
*_i32(a,uint32(z)+8)=cm^(cn^(co^(cp^cq)))
cr= *_i32(a,uint32(B)+12)
cs= *_i32(a,uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[316]))
ct= *_i32(a,uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[317]))
cu= *_i32(a,uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[318]))
cv= *_i32(a,uint32(C&J<<(uint(K)%32))+uint32(_consts[319]))
*_i32(a,uint32(z)+12)=cr^(cs^(ct^(cu^cv)))
gi= *_i64(a,uint32(b)+392)
*_i64(a,uint32(p))=gi
gj= *_i64(a,uint32(b)+384)
*_i64(a,uint32(q))=gj
t=l1+48
gk= *_i64(a,uint32(t))
*_i64(a,uint32(b)+336)=gk
u=l1+56
gl= *_i64(a,uint32(u))
*_i64(a,uint32(b)+344)=gl
gm= *_i64(a,uint32(r))
*_i64(a,uint32(b)+320)=gm
gn= *_i64(a,uint32(s))
*_i64(a,uint32(b)+328)=gn
L=b+384
N=b+336
O=b+320
cw= *_i32(a,uint32(O))
P= *_i32(a,uint32(N)+12)
Q=22
d=1020
cx= *_i32(a,uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[316]))
R= *_i32(a,uint32(N)+8)
S=14
cy= *_i32(a,uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[317]))
T= *_i32(a,uint32(N)+4)
U=6
cz= *_i32(a,uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[318]))
V= *_i32(a,uint32(N))
W=255
X=2
cA= *_i32(a,uint32(V&W<<(uint(X)%32))+uint32(_consts[319]))
*_i32(a,uint32(L))=cw^(cx^(cy^(cz^cA)))
cB= *_i32(a,uint32(O)+4)
cC= *_i32(a,uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[316]))
cD= *_i32(a,uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[317]))
cE= *_i32(a,uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[318]))
cF= *_i32(a,uint32(T&W<<(uint(X)%32))+uint32(_consts[319]))
*_i32(a,uint32(L)+4)=cB^(cC^(cD^(cE^cF)))
cG= *_i32(a,uint32(O)+8)
cH= *_i32(a,uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[316]))
cI= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[317]))
cJ= *_i32(a,uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[318]))
cK= *_i32(a,uint32(R&W<<(uint(X)%32))+uint32(_consts[319]))
*_i32(a,uint32(L)+8)=cG^(cH^(cI^(cJ^cK)))
cL= *_i32(a,uint32(O)+12)
cM= *_i32(a,uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[316]))
cN= *_i32(a,uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[317]))
cO= *_i32(a,uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[318]))
cP= *_i32(a,uint32(P&W<<(uint(X)%32))+uint32(_consts[319]))
*_i32(a,uint32(L)+12)=cL^(cM^(cN^(cO^cP)))
gp= *_i64(a,uint32(b)+392)
*_i64(a,uint32(s))=gp
gq= *_i64(a,uint32(b)+384)
*_i64(a,uint32(r))=gq
v=l1+32
gr= *_i64(a,uint32(v))
*_i64(a,uint32(b)+304)=gr
w=l1+40
gs= *_i64(a,uint32(w))
*_i64(a,uint32(b)+312)=gs
gt= *_i64(a,uint32(t))
*_i64(a,uint32(b)+288)=gt
gu= *_i64(a,uint32(u))
*_i64(a,uint32(b)+296)=gu
Y=b+384
Z=b+304
aa=b+288
cQ= *_i32(a,uint32(aa))
ab= *_i32(a,uint32(Z)+12)
ac=22
e=1020
cR= *_i32(a,uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[316]))
ad= *_i32(a,uint32(Z)+8)
ae=14
cS= *_i32(a,uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[317]))
af= *_i32(a,uint32(Z)+4)
ag=6
cT= *_i32(a,uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[318]))
ah= *_i32(a,uint32(Z))
ai=255
aj=2
cU= *_i32(a,uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[319]))
*_i32(a,uint32(Y))=cQ^(cR^(cS^(cT^cU)))
cV= *_i32(a,uint32(aa)+4)
cW= *_i32(a,uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[316]))
cX= *_i32(a,uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[317]))
cY= *_i32(a,uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[318]))
cZ= *_i32(a,uint32(af&ai<<(uint(aj)%32))+uint32(_consts[319]))
*_i32(a,uint32(Y)+4)=cV^(cW^(cX^(cY^cZ)))
c0= *_i32(a,uint32(aa)+8)
c1= *_i32(a,uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[316]))
c2= *_i32(a,uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[317]))
c3= *_i32(a,uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[318]))
c4= *_i32(a,uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[319]))
*_i32(a,uint32(Y)+8)=c0^(c1^(c2^(c3^c4)))
c5= *_i32(a,uint32(aa)+12)
c6= *_i32(a,uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[316]))
c7= *_i32(a,uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[317]))
c8= *_i32(a,uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[318]))
c9= *_i32(a,uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[319]))
*_i32(a,uint32(Y)+12)=c5^(c6^(c7^(c8^c9)))
gv= *_i64(a,uint32(b)+392)
*_i64(a,uint32(u))=gv
gw= *_i64(a,uint32(b)+384)
*_i64(a,uint32(t))=gw
x=l1+16
gx= *_i64(a,uint32(x))
*_i64(a,uint32(b)+272)=gx
y=l1+24
gy= *_i64(a,uint32(y))
*_i64(a,uint32(b)+280)=gy
gz= *_i64(a,uint32(v))
*_i64(a,uint32(b)+256)=gz
gA= *_i64(a,uint32(w))
*_i64(a,uint32(b)+264)=gA
ak=b+384
al=b+272
am=b+256
da= *_i32(a,uint32(am))
an= *_i32(a,uint32(al)+12)
ao=22
f=1020
db= *_i32(a,uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[316]))
ap= *_i32(a,uint32(al)+8)
aq=14
dc= *_i32(a,uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[317]))
ar= *_i32(a,uint32(al)+4)
as=6
dd= *_i32(a,uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[318]))
at= *_i32(a,uint32(al))
au=255
av=2
de= *_i32(a,uint32(at&au<<(uint(av)%32))+uint32(_consts[319]))
*_i32(a,uint32(ak))=da^(db^(dc^(dd^de)))
df= *_i32(a,uint32(am)+4)
dg= *_i32(a,uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[316]))
dh= *_i32(a,uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[317]))
di= *_i32(a,uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[318]))
dj= *_i32(a,uint32(ar&au<<(uint(av)%32))+uint32(_consts[319]))
*_i32(a,uint32(ak)+4)=df^(dg^(dh^(di^dj)))
dk= *_i32(a,uint32(am)+8)
dl= *_i32(a,uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[316]))
dm= *_i32(a,uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[317]))
dn= *_i32(a,uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[318]))
do= *_i32(a,uint32(ap&au<<(uint(av)%32))+uint32(_consts[319]))
*_i32(a,uint32(ak)+8)=dk^(dl^(dm^(dn^do)))
dp= *_i32(a,uint32(am)+12)
dq= *_i32(a,uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[316]))
dr= *_i32(a,uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[317]))
ds= *_i32(a,uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[318]))
dt= *_i32(a,uint32(an&au<<(uint(av)%32))+uint32(_consts[319]))
*_i32(a,uint32(ak)+12)=dp^(dq^(dr^(ds^dt)))
gB= *_i64(a,uint32(b)+392)
*_i64(a,uint32(w))=gB
gC= *_i64(a,uint32(b)+384)
*_i64(a,uint32(v))=gC
gD= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+240)=gD
gE= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+248)=gE
gF= *_i64(a,uint32(x))
*_i64(a,uint32(b)+224)=gF
gG= *_i64(a,uint32(y))
*_i64(a,uint32(b)+232)=gG
aw=b+384
ax=b+240
ay=b+224
du= *_i32(a,uint32(ay))
az= *_i32(a,uint32(ax)+12)
aA=22
g=1020
dv= *_i32(a,uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[316]))
aB= *_i32(a,uint32(ax)+8)
aC=14
dw= *_i32(a,uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[317]))
aD= *_i32(a,uint32(ax)+4)
aE=6
dx= *_i32(a,uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[318]))
aF= *_i32(a,uint32(ax))
aG=255
aH=2
dy= *_i32(a,uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[319]))
*_i32(a,uint32(aw))=du^(dv^(dw^(dx^dy)))
dz= *_i32(a,uint32(ay)+4)
dA= *_i32(a,uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[316]))
dB= *_i32(a,uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[317]))
dC= *_i32(a,uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[318]))
dD= *_i32(a,uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[319]))
*_i32(a,uint32(aw)+4)=dz^(dA^(dB^(dC^dD)))
dE= *_i32(a,uint32(ay)+8)
dF= *_i32(a,uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[316]))
dG= *_i32(a,uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[317]))
dH= *_i32(a,uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[318]))
dI= *_i32(a,uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[319]))
*_i32(a,uint32(aw)+8)=dE^(dF^(dG^(dH^dI)))
dJ= *_i32(a,uint32(ay)+12)
dK= *_i32(a,uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[316]))
dL= *_i32(a,uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[317]))
dM= *_i32(a,uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[318]))
dN= *_i32(a,uint32(az&aG<<(uint(aH)%32))+uint32(_consts[319]))
*_i32(a,uint32(aw)+12)=dJ^(dK^(dL^(dM^dN)))
gH= *_i64(a,uint32(b)+392)
*_i64(a,uint32(y))=gH
gI= *_i64(a,uint32(b)+384)
*_i64(a,uint32(x))=gI
gJ= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+208)=gJ
gK= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+216)=gK
gL= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+192)=gL
gM= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+200)=gM
aI=b+384
aJ=b+208
aK=b+192
dO= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(aJ)+12)
aM=22
h=1020
dP= *_i32(a,uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[316]))
aN= *_i32(a,uint32(aJ)+8)
aO=14
dQ= *_i32(a,uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[317]))
aP= *_i32(a,uint32(aJ)+4)
aQ=6
dR= *_i32(a,uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[318]))
aR= *_i32(a,uint32(aJ))
aS=255
aT=2
dS= *_i32(a,uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[319]))
*_i32(a,uint32(aI))=dO^(dP^(dQ^(dR^dS)))
dT= *_i32(a,uint32(aK)+4)
dU= *_i32(a,uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[316]))
dV= *_i32(a,uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[317]))
dW= *_i32(a,uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[318]))
dX= *_i32(a,uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[319]))
*_i32(a,uint32(aI)+4)=dT^(dU^(dV^(dW^dX)))
dY= *_i32(a,uint32(aK)+8)
dZ= *_i32(a,uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[316]))
d0= *_i32(a,uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[317]))
d1= *_i32(a,uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[318]))
d2= *_i32(a,uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[319]))
*_i32(a,uint32(aI)+8)=dY^(dZ^(d0^(d1^d2)))
d3= *_i32(a,uint32(aK)+12)
d4= *_i32(a,uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[316]))
d5= *_i32(a,uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[317]))
d6= *_i32(a,uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[318]))
d7= *_i32(a,uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[319]))
*_i32(a,uint32(aI)+12)=d3^(d4^(d5^(d6^d7)))
d8= *_i32(a,uint32(b)+396)
*_i32(a,uint32(l1)+12)=ca^d8
d9= *_i32(a,uint32(b)+392)
*_i32(a,uint32(l1)+8)=b9^d9
ea= *_i32(a,uint32(b)+388)
*_i32(a,uint32(l1)+4)=b8^ea
eb= *_i32(a,uint32(b)+384)
*_i32(a,uint32(l1))=cb^eb
gN= *_i64(a,uint32(p))
*_i64(a,uint32(b)+408)=gN
gO= *_i64(a,uint32(q))
*_i64(a,uint32(b)+400)=gO
gP= *_i64(a,uint32(r))
*_i64(a,uint32(b)+176)=gP
gQ= *_i64(a,uint32(s))
*_i64(a,uint32(b)+184)=gQ
gR= *_i64(a,uint32(q))
*_i64(a,uint32(b)+160)=gR
gS= *_i64(a,uint32(p))
*_i64(a,uint32(b)+168)=gS
aU=b+384
aV=b+176
aW=b+160
ec= *_i32(a,uint32(aW))
aX= *_i32(a,uint32(aV)+12)
aY=22
i=1020
ed= *_i32(a,uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[316]))
aZ= *_i32(a,uint32(aV)+8)
a0=14
ee= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[317]))
a1= *_i32(a,uint32(aV)+4)
a2=6
ef= *_i32(a,uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[318]))
a3= *_i32(a,uint32(aV))
a4=255
a5=2
eg= *_i32(a,uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[319]))
*_i32(a,uint32(aU))=ec^(ed^(ee^(ef^eg)))
eh= *_i32(a,uint32(aW)+4)
ei= *_i32(a,uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[316]))
ej= *_i32(a,uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[317]))
ek= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[318]))
el= *_i32(a,uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[319]))
*_i32(a,uint32(aU)+4)=eh^(ei^(ej^(ek^el)))
em= *_i32(a,uint32(aW)+8)
en= *_i32(a,uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[316]))
eo= *_i32(a,uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[317]))
ep= *_i32(a,uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[318]))
eq= *_i32(a,uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[319]))
*_i32(a,uint32(aU)+8)=em^(en^(eo^(ep^eq)))
er= *_i32(a,uint32(aW)+12)
es= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[316]))
et= *_i32(a,uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[317]))
eu= *_i32(a,uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[318]))
ev= *_i32(a,uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[319]))
*_i32(a,uint32(aU)+12)=er^(es^(et^(eu^ev)))
gT= *_i64(a,uint32(b)+392)
*_i64(a,uint32(p))=gT
gU= *_i64(a,uint32(b)+384)
*_i64(a,uint32(q))=gU
gV= *_i64(a,uint32(t))
*_i64(a,uint32(b)+144)=gV
gW= *_i64(a,uint32(u))
*_i64(a,uint32(b)+152)=gW
gX= *_i64(a,uint32(r))
*_i64(a,uint32(b)+128)=gX
gY= *_i64(a,uint32(s))
*_i64(a,uint32(b)+136)=gY
a6=b+384
a7=b+144
a8=b+128
ew= *_i32(a,uint32(a8))
a9= *_i32(a,uint32(a7)+12)
ba=22
j=1020
ex= *_i32(a,uint32(int32(uint32(a9)>>(uint(ba)%32))&j)+uint32(_consts[316]))
bb= *_i32(a,uint32(a7)+8)
bc=14
ey= *_i32(a,uint32(int32(uint32(bb)>>(uint(bc)%32))&j)+uint32(_consts[317]))
bd= *_i32(a,uint32(a7)+4)
be=6
ez= *_i32(a,uint32(int32(uint32(bd)>>(uint(be)%32))&j)+uint32(_consts[318]))
bf= *_i32(a,uint32(a7))
bg=255
bh=2
eA= *_i32(a,uint32(bf&bg<<(uint(bh)%32))+uint32(_consts[319]))
*_i32(a,uint32(a6))=ew^(ex^(ey^(ez^eA)))
eB= *_i32(a,uint32(a8)+4)
eC= *_i32(a,uint32(int32(uint32(bf)>>(uint(ba)%32))&j)+uint32(_consts[316]))
eD= *_i32(a,uint32(int32(uint32(a9)>>(uint(bc)%32))&j)+uint32(_consts[317]))
eE= *_i32(a,uint32(int32(uint32(bb)>>(uint(be)%32))&j)+uint32(_consts[318]))
eF= *_i32(a,uint32(bd&bg<<(uint(bh)%32))+uint32(_consts[319]))
*_i32(a,uint32(a6)+4)=eB^(eC^(eD^(eE^eF)))
eG= *_i32(a,uint32(a8)+8)
eH= *_i32(a,uint32(int32(uint32(bd)>>(uint(ba)%32))&j)+uint32(_consts[316]))
eI= *_i32(a,uint32(int32(uint32(bf)>>(uint(bc)%32))&j)+uint32(_consts[317]))
eJ= *_i32(a,uint32(int32(uint32(a9)>>(uint(be)%32))&j)+uint32(_consts[318]))
eK= *_i32(a,uint32(bb&bg<<(uint(bh)%32))+uint32(_consts[319]))
*_i32(a,uint32(a6)+8)=eG^(eH^(eI^(eJ^eK)))
eL= *_i32(a,uint32(a8)+12)
eM= *_i32(a,uint32(int32(uint32(bb)>>(uint(ba)%32))&j)+uint32(_consts[316]))
eN= *_i32(a,uint32(int32(uint32(bd)>>(uint(bc)%32))&j)+uint32(_consts[317]))
eO= *_i32(a,uint32(int32(uint32(bf)>>(uint(be)%32))&j)+uint32(_consts[318]))
eP= *_i32(a,uint32(a9&bg<<(uint(bh)%32))+uint32(_consts[319]))
*_i32(a,uint32(a6)+12)=eL^(eM^(eN^(eO^eP)))
gZ= *_i64(a,uint32(b)+392)
*_i64(a,uint32(s))=gZ
g0= *_i64(a,uint32(b)+384)
*_i64(a,uint32(r))=g0
g1= *_i64(a,uint32(v))
*_i64(a,uint32(b)+112)=g1
g2= *_i64(a,uint32(w))
*_i64(a,uint32(b)+120)=g2
g3= *_i64(a,uint32(t))
*_i64(a,uint32(b)+96)=g3
g4= *_i64(a,uint32(u))
*_i64(a,uint32(b)+104)=g4
bi=b+384
bj=b+112
bk=b+96
eQ= *_i32(a,uint32(bk))
bl= *_i32(a,uint32(bj)+12)
bm=22
k=1020
eR= *_i32(a,uint32(int32(uint32(bl)>>(uint(bm)%32))&k)+uint32(_consts[316]))
bn= *_i32(a,uint32(bj)+8)
bo=14
eS= *_i32(a,uint32(int32(uint32(bn)>>(uint(bo)%32))&k)+uint32(_consts[317]))
bp= *_i32(a,uint32(bj)+4)
bq=6
eT= *_i32(a,uint32(int32(uint32(bp)>>(uint(bq)%32))&k)+uint32(_consts[318]))
br= *_i32(a,uint32(bj))
bs=255
bt=2
eU= *_i32(a,uint32(br&bs<<(uint(bt)%32))+uint32(_consts[319]))
*_i32(a,uint32(bi))=eQ^(eR^(eS^(eT^eU)))
eV= *_i32(a,uint32(bk)+4)
eW= *_i32(a,uint32(int32(uint32(br)>>(uint(bm)%32))&k)+uint32(_consts[316]))
eX= *_i32(a,uint32(int32(uint32(bl)>>(uint(bo)%32))&k)+uint32(_consts[317]))
eY= *_i32(a,uint32(int32(uint32(bn)>>(uint(bq)%32))&k)+uint32(_consts[318]))
eZ= *_i32(a,uint32(bp&bs<<(uint(bt)%32))+uint32(_consts[319]))
*_i32(a,uint32(bi)+4)=eV^(eW^(eX^(eY^eZ)))
e0= *_i32(a,uint32(bk)+8)
e1= *_i32(a,uint32(int32(uint32(bp)>>(uint(bm)%32))&k)+uint32(_consts[316]))
e2= *_i32(a,uint32(int32(uint32(br)>>(uint(bo)%32))&k)+uint32(_consts[317]))
e3= *_i32(a,uint32(int32(uint32(bl)>>(uint(bq)%32))&k)+uint32(_consts[318]))
e4= *_i32(a,uint32(bn&bs<<(uint(bt)%32))+uint32(_consts[319]))
*_i32(a,uint32(bi)+8)=e0^(e1^(e2^(e3^e4)))
e5= *_i32(a,uint32(bk)+12)
e6= *_i32(a,uint32(int32(uint32(bn)>>(uint(bm)%32))&k)+uint32(_consts[316]))
e7= *_i32(a,uint32(int32(uint32(bp)>>(uint(bo)%32))&k)+uint32(_consts[317]))
e8= *_i32(a,uint32(int32(uint32(br)>>(uint(bq)%32))&k)+uint32(_consts[318]))
e9= *_i32(a,uint32(bl&bs<<(uint(bt)%32))+uint32(_consts[319]))
*_i32(a,uint32(bi)+12)=e5^(e6^(e7^(e8^e9)))
g5= *_i64(a,uint32(b)+392)
*_i64(a,uint32(u))=g5
g6= *_i64(a,uint32(b)+384)
*_i64(a,uint32(t))=g6
g7= *_i64(a,uint32(x))
*_i64(a,uint32(b)+80)=g7
g8= *_i64(a,uint32(y))
*_i64(a,uint32(b)+88)=g8
g9= *_i64(a,uint32(v))
*_i64(a,uint32(b)+64)=g9
ha= *_i64(a,uint32(w))
*_i64(a,uint32(b)+72)=ha
bu=b+384
bv=b+80
bw=b- -64
fa= *_i32(a,uint32(bw))
bx= *_i32(a,uint32(bv)+12)
by=22
l=1020
fb= *_i32(a,uint32(int32(uint32(bx)>>(uint(by)%32))&l)+uint32(_consts[316]))
bz= *_i32(a,uint32(bv)+8)
bA=14
fc= *_i32(a,uint32(int32(uint32(bz)>>(uint(bA)%32))&l)+uint32(_consts[317]))
bB= *_i32(a,uint32(bv)+4)
bC=6
fd= *_i32(a,uint32(int32(uint32(bB)>>(uint(bC)%32))&l)+uint32(_consts[318]))
bD= *_i32(a,uint32(bv))
bE=255
bF=2
fe= *_i32(a,uint32(bD&bE<<(uint(bF)%32))+uint32(_consts[319]))
*_i32(a,uint32(bu))=fa^(fb^(fc^(fd^fe)))
ff= *_i32(a,uint32(bw)+4)
fg= *_i32(a,uint32(int32(uint32(bD)>>(uint(by)%32))&l)+uint32(_consts[316]))
fh= *_i32(a,uint32(int32(uint32(bx)>>(uint(bA)%32))&l)+uint32(_consts[317]))
fi= *_i32(a,uint32(int32(uint32(bz)>>(uint(bC)%32))&l)+uint32(_consts[318]))
fj= *_i32(a,uint32(bB&bE<<(uint(bF)%32))+uint32(_consts[319]))
*_i32(a,uint32(bu)+4)=ff^(fg^(fh^(fi^fj)))
fk= *_i32(a,uint32(bw)+8)
fl= *_i32(a,uint32(int32(uint32(bB)>>(uint(by)%32))&l)+uint32(_consts[316]))
fm= *_i32(a,uint32(int32(uint32(bD)>>(uint(bA)%32))&l)+uint32(_consts[317]))
fn= *_i32(a,uint32(int32(uint32(bx)>>(uint(bC)%32))&l)+uint32(_consts[318]))
fo= *_i32(a,uint32(bz&bE<<(uint(bF)%32))+uint32(_consts[319]))
*_i32(a,uint32(bu)+8)=fk^(fl^(fm^(fn^fo)))
fp= *_i32(a,uint32(bw)+12)
fq= *_i32(a,uint32(int32(uint32(bz)>>(uint(by)%32))&l)+uint32(_consts[316]))
fr= *_i32(a,uint32(int32(uint32(bB)>>(uint(bA)%32))&l)+uint32(_consts[317]))
fs= *_i32(a,uint32(int32(uint32(bD)>>(uint(bC)%32))&l)+uint32(_consts[318]))
ft= *_i32(a,uint32(bx&bE<<(uint(bF)%32))+uint32(_consts[319]))
*_i32(a,uint32(bu)+12)=fp^(fq^(fr^(fs^ft)))
hb= *_i64(a,uint32(b)+392)
*_i64(a,uint32(w))=hb
hc= *_i64(a,uint32(b)+384)
*_i64(a,uint32(v))=hc
hd= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+48)=hd
he= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+56)=he
hf= *_i64(a,uint32(x))
*_i64(a,uint32(b)+32)=hf
hg= *_i64(a,uint32(y))
*_i64(a,uint32(b)+40)=hg
bG=b+384
bH=b+48
bI=b+32
fu= *_i32(a,uint32(bI))
bJ= *_i32(a,uint32(bH)+12)
bK=22
n=1020
fv= *_i32(a,uint32(int32(uint32(bJ)>>(uint(bK)%32))&n)+uint32(_consts[316]))
bL= *_i32(a,uint32(bH)+8)
bM=14
fw= *_i32(a,uint32(int32(uint32(bL)>>(uint(bM)%32))&n)+uint32(_consts[317]))
bN= *_i32(a,uint32(bH)+4)
bO=6
fx= *_i32(a,uint32(int32(uint32(bN)>>(uint(bO)%32))&n)+uint32(_consts[318]))
bP= *_i32(a,uint32(bH))
bQ=255
bR=2
fy= *_i32(a,uint32(bP&bQ<<(uint(bR)%32))+uint32(_consts[319]))
*_i32(a,uint32(bG))=fu^(fv^(fw^(fx^fy)))
fz= *_i32(a,uint32(bI)+4)
fA= *_i32(a,uint32(int32(uint32(bP)>>(uint(bK)%32))&n)+uint32(_consts[316]))
fB= *_i32(a,uint32(int32(uint32(bJ)>>(uint(bM)%32))&n)+uint32(_consts[317]))
fC= *_i32(a,uint32(int32(uint32(bL)>>(uint(bO)%32))&n)+uint32(_consts[318]))
fD= *_i32(a,uint32(bN&bQ<<(uint(bR)%32))+uint32(_consts[319]))
*_i32(a,uint32(bG)+4)=fz^(fA^(fB^(fC^fD)))
fE= *_i32(a,uint32(bI)+8)
fF= *_i32(a,uint32(int32(uint32(bN)>>(uint(bK)%32))&n)+uint32(_consts[316]))
fG= *_i32(a,uint32(int32(uint32(bP)>>(uint(bM)%32))&n)+uint32(_consts[317]))
fH= *_i32(a,uint32(int32(uint32(bJ)>>(uint(bO)%32))&n)+uint32(_consts[318]))
fI= *_i32(a,uint32(bL&bQ<<(uint(bR)%32))+uint32(_consts[319]))
*_i32(a,uint32(bG)+8)=fE^(fF^(fG^(fH^fI)))
fJ= *_i32(a,uint32(bI)+12)
fK= *_i32(a,uint32(int32(uint32(bL)>>(uint(bK)%32))&n)+uint32(_consts[316]))
fL= *_i32(a,uint32(int32(uint32(bN)>>(uint(bM)%32))&n)+uint32(_consts[317]))
fM= *_i32(a,uint32(int32(uint32(bP)>>(uint(bO)%32))&n)+uint32(_consts[318]))
fN= *_i32(a,uint32(bJ&bQ<<(uint(bR)%32))+uint32(_consts[319]))
*_i32(a,uint32(bG)+12)=fJ^(fK^(fL^(fM^fN)))
hh= *_i64(a,uint32(b)+392)
*_i64(a,uint32(y))=hh
hi= *_i64(a,uint32(b)+384)
*_i64(a,uint32(x))=hi
hj= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+16)=hj
hk= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+24)=hk
hl= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=hl
hm= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=hm
bS=b+384
bT=b+16
fO= *_i32(a,uint32(b))
bU= *_i32(a,uint32(bT)+12)
bV=22
o=1020
fP= *_i32(a,uint32(int32(uint32(bU)>>(uint(bV)%32))&o)+uint32(_consts[316]))
bW= *_i32(a,uint32(bT)+8)
bX=14
fQ= *_i32(a,uint32(int32(uint32(bW)>>(uint(bX)%32))&o)+uint32(_consts[317]))
bY= *_i32(a,uint32(bT)+4)
bZ=6
fR= *_i32(a,uint32(int32(uint32(bY)>>(uint(bZ)%32))&o)+uint32(_consts[318]))
b0= *_i32(a,uint32(bT))
b1=255
b2=2
fS= *_i32(a,uint32(b0&b1<<(uint(b2)%32))+uint32(_consts[319]))
*_i32(a,uint32(bS))=fO^(fP^(fQ^(fR^fS)))
fT= *_i32(a,uint32(b)+4)
fU= *_i32(a,uint32(int32(uint32(b0)>>(uint(bV)%32))&o)+uint32(_consts[316]))
fV= *_i32(a,uint32(int32(uint32(bU)>>(uint(bX)%32))&o)+uint32(_consts[317]))
fW= *_i32(a,uint32(int32(uint32(bW)>>(uint(bZ)%32))&o)+uint32(_consts[318]))
fX= *_i32(a,uint32(bY&b1<<(uint(b2)%32))+uint32(_consts[319]))
*_i32(a,uint32(bS)+4)=fT^(fU^(fV^(fW^fX)))
fY= *_i32(a,uint32(b)+8)
fZ= *_i32(a,uint32(int32(uint32(bY)>>(uint(bV)%32))&o)+uint32(_consts[316]))
f0= *_i32(a,uint32(int32(uint32(b0)>>(uint(bX)%32))&o)+uint32(_consts[317]))
f1= *_i32(a,uint32(int32(uint32(bU)>>(uint(bZ)%32))&o)+uint32(_consts[318]))
f2= *_i32(a,uint32(bW&b1<<(uint(b2)%32))+uint32(_consts[319]))
*_i32(a,uint32(bS)+8)=fY^(fZ^(f0^(f1^f2)))
f3= *_i32(a,uint32(b)+12)
f4= *_i32(a,uint32(int32(uint32(bW)>>(uint(bV)%32))&o)+uint32(_consts[316]))
f5= *_i32(a,uint32(int32(uint32(bY)>>(uint(bX)%32))&o)+uint32(_consts[317]))
f6= *_i32(a,uint32(int32(uint32(b0)>>(uint(bZ)%32))&o)+uint32(_consts[318]))
f7= *_i32(a,uint32(bU&b1<<(uint(b2)%32))+uint32(_consts[319]))
*_i32(a,uint32(bS)+12)=f3^(f4^(f5^(f6^f7)))
f8= *_i32(a,uint32(b)+396)
*_i32(a,uint32(l1)+12)=b7^f8
f9= *_i32(a,uint32(b)+392)
*_i32(a,uint32(l1)+8)=b6^f9
ga= *_i32(a,uint32(b)+388)
*_i32(a,uint32(l1)+4)=b5^ga
gb= *_i32(a,uint32(b)+384)
*_i32(a,uint32(l1))=b4^gb
m.G0=b+416
return
}
func Fn37073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bw,b,bx,by,c,t,N,O,u,aI,v,aJ,aK,P,Q,aL int32
var R,aM,S,bz,T,k,U,bA,w,d,aN,V,x,aO,y,aP int32
var aQ,W,X,aR,Y,aS,Z,bB,aa,l,ab,bC,n,bD,bE,e int32
var z,ac,ad,A,aT,B,aU,aV,ae,af,aW,ag,aX,ah,bF,ai int32
var o,aj,bG,C,f,aY,ak,D,aZ,E,a0,a1,al,am,a2,an int32
var a3,ao,bH,ap,p,aq,bI,q,bJ,bK,a4,a5,ar,i,a6,F int32
var g,as,G,a7,H,a8,a9,at,au,ba,av,bb,aw,bL,ax,r int32
var ay,bM,I,bN,bO,bP,bQ,bc,bd,az,be,j,h,aA,aB,J int32
var bf,K,bg,bh,aC,aD,bi,aE,bj,aF,bR,aG,s,aH,bS,L int32
var bT,bU,bV,bW,bX int32
var bY,bk,bZ,bl,b0,b1,bm,b2,bn,b3,b4,bo,b5,bp,b6,b7 int64
var bq,b8,br,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl int64
var cm,bs,cn,bt,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz int64
var cA,cB,bu,cC,bv,cD int64
_=bD
bw=m.G0
b=bw-624
m.G0=b
*_i32(a,uint32(b)+140)=l1
if uint32(l1)<=64{goto o
}
base.MemoryFill(m,b+208,int32(0),int32(176))
*_i32(a,uint32(b)+372)=64
*_i64(a,uint32(b)+200)=6620516959819538809
*_i64(a,uint32(b)+192)=2270897969802886507
*_i64(a,uint32(b)+184)= -7276294671716946913
*_i64(a,uint32(b)+176)=5840696475078001361
*_i64(a,uint32(b)+168)= -6534734903238641935
*_i64(a,uint32(b)+160)=4354685564936845355
*_i64(a,uint32(b)+152)= -4942790177534073029
*_i64(a,uint32(b)+144)=7640891576939301192
e=b+144
z=b+140
ac=4
ad= -1
if e==0{C=ad
goto e
}
if z==0{C=ad
goto e
}
b4= *_i64(a,uint32(e)+80)
if b4!=0{C=ad
goto e
}
A= *_i32(a,uint32(e)+224)
if uint32(A+ac)<129{ai=z
o=ac
aj=A
goto i
}
aT=b+240
B=128-A
if B!=0{goto p
}
q:bo= *_i64(a,uint32(e)+64)
*_i64(a,uint32(e)+64)=bo+128
b5= *_i64(a,uint32(e)+72)
*_i64(a,uint32(e)+72)=b5+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bo)))
Fn37071(m,e,aT)
a=m.M
aU=0
*_i32(a,uint32(e)+224)=aU
aV=z+B
ae=ac-B
if uint32(ae)<129{ai=aV
o=ae
aj=aU
goto i
}
af=aV
aW=ae
r:bp= *_i64(a,uint32(e)+64)
*_i64(a,uint32(e)+64)=bp+128
b6= *_i64(a,uint32(e)+72)
*_i64(a,uint32(e)+72)=b6+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bp)))
Fn37071(m,e,af)
a=m.M
ag=128
aX=af+ag
ah=aW-ag
if uint32(ag)<uint32(ah){af=aX
aW=ah
goto r
}
bF= *_i32(a,uint32(e)+224)
ai=aX
o=ah
aj=bF
i:if o!=0{goto s
}
t:bG= *_i32(a,uint32(e)+224)
*_i32(a,uint32(e)+224)=bG+o
C=0
e:if C<0{goto a
}
f=b+144
aY=0
if l3==aY{q=aY
goto c
}
ak= -1
if f==0{q=ak
goto c
}
if l2==0{q=ak
goto c
}
b7= *_i64(a,uint32(f)+80)
if b7!=0{q=ak
goto c
}
D= *_i32(a,uint32(f)+224)
if uint32(D+l3)<129{ap=l2
p=l3
aq=D
goto j
}
aZ=b+240
E=128-D
if E!=0{goto u
}
v:bq= *_i64(a,uint32(f)+64)
*_i64(a,uint32(f)+64)=bq+128
b8= *_i64(a,uint32(f)+72)
*_i64(a,uint32(f)+72)=b8+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bq)))
Fn37071(m,f,aZ)
a=m.M
a0=0
*_i32(a,uint32(f)+224)=a0
a1=l2+E
al=l3-E
if uint32(al)<129{ap=a1
p=al
aq=a0
goto j
}
am=a1
a2=al
w:br= *_i64(a,uint32(f)+64)
*_i64(a,uint32(f)+64)=br+128
b9= *_i64(a,uint32(f)+72)
*_i64(a,uint32(f)+72)=b9+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(br)))
Fn37071(m,f,am)
a=m.M
an=128
a3=am+an
ao=a2-an
if uint32(an)<uint32(ao){am=a3
a2=ao
goto w
}
bH= *_i32(a,uint32(f)+224)
ap=a3
p=ao
aq=bH
j:if p!=0{goto x
}
y:bI= *_i32(a,uint32(f)+224)
*_i32(a,uint32(f)+224)=bI+p
q=0
c:if q<0{goto a
}
bJ=Fn37072(m,b+144,b- -64,64)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
if bJ<0{goto a
}
ca= *_i64(a,uint32(b)+88)
*_i64(a,uint32(l0)+24)=ca
cb= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l0)+16)=cb
cc= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l0)+8)=cc
cd= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l0))=cd
a4=32
a5=l0+a4
ar=l1-a4
if 65<=uint32(ar){goto z
}
be=a5
j=ar
A:ct= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+56)=ct
cu= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+48)=cu
cv= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+40)=cv
cw= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+32)=cw
cx= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+24)=cx
cy= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+16)=cy
cz= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+8)=cz
cA= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b))=cA
base.MemoryFill(m,b+448,int32(0),int32(176))
*_i64(a,uint32(b)+440)=6620516959819538809
*_i64(a,uint32(b)+432)=2270897969802886507
*_i64(a,uint32(b)+424)= -7276294671716946913
*_i64(a,uint32(b)+416)=5840696475078001361
*_i64(a,uint32(b)+408)= -6534734903238641935
*_i64(a,uint32(b)+400)=4354685564936845355
*_i64(a,uint32(b)+392)= -4942790177534073029
*_i32(a,uint32(b)+612)=j
*_i64(a,uint32(b)+384)=base.I64_extend_i32_u(j|16842752)^7640891576956012808
h=b+384
aA=64
aB= -1
if h==0{L=aB
goto f
}
if b==0{L=aB
goto f
}
cB= *_i64(a,uint32(h)+80)
if cB!=0{L=aB
goto f
}
J= *_i32(a,uint32(h)+224)
if uint32(J+aA)<129{aG=b
s=aA
aH=J
goto k
}
bf=b+480
K=128-J
if K!=0{goto B
}
C:bu= *_i64(a,uint32(h)+64)
*_i64(a,uint32(h)+64)=bu+128
cC= *_i64(a,uint32(h)+72)
*_i64(a,uint32(h)+72)=cC+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bu)))
Fn37071(m,h,bf)
a=m.M
bg=0
*_i32(a,uint32(h)+224)=bg
bh=b+K
aC=aA-K
if uint32(aC)<129{aG=bh
s=aC
aH=bg
goto k
}
aD=bh
bi=aC
D:bv= *_i64(a,uint32(h)+64)
*_i64(a,uint32(h)+64)=bv+128
cD= *_i64(a,uint32(h)+72)
*_i64(a,uint32(h)+72)=cD+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bv)))
Fn37071(m,h,aD)
a=m.M
aE=128
bj=aD+aE
aF=bi-aE
if uint32(aE)<uint32(aF){aD=bj
bi=aF
goto D
}
bR= *_i32(a,uint32(h)+224)
aG=bj
s=aF
aH=bR
k:if s!=0{goto E
}
F:bS= *_i32(a,uint32(h)+224)
*_i32(a,uint32(h)+224)=bS+s
L=0
f:if L<0{goto G
}
bU=Fn37072(m,b+384,b- -64,j)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
Fn37068(m,b+384,240)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
if bU<0{goto a
}
if j!=0{goto H
}
a:Fn37068(m,b+144,240)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
m.G0=b+624
return
o:if l1==0{goto I
}
base.MemoryFill(m,b+208,int32(0),int32(176))
*_i64(a,uint32(b)+200)=6620516959819538809
*_i64(a,uint32(b)+192)=2270897969802886507
*_i64(a,uint32(b)+184)= -7276294671716946913
*_i64(a,uint32(b)+176)=5840696475078001361
*_i64(a,uint32(b)+168)= -6534734903238641935
*_i64(a,uint32(b)+160)=4354685564936845355
*_i64(a,uint32(b)+152)= -4942790177534073029
*_i32(a,uint32(b)+372)=l1
*_i64(a,uint32(b)+144)=base.I64_extend_i32_u(l1|16842752)^7640891576956012808
c=b+144
t=b+140
N=4
O= -1
if c==0{w=O
goto g
}
if t==0{w=O
goto g
}
bY= *_i64(a,uint32(c)+80)
if bY!=0{w=O
goto g
}
u= *_i32(a,uint32(c)+224)
if uint32(u+N)<129{T=t
k=N
U=u
goto l
}
aI=b+240
v=128-u
if v!=0{goto J
}
K:bk= *_i64(a,uint32(c)+64)
*_i64(a,uint32(c)+64)=bk+128
bZ= *_i64(a,uint32(c)+72)
*_i64(a,uint32(c)+72)=bZ+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bk)))
Fn37071(m,c,aI)
a=m.M
aJ=0
*_i32(a,uint32(c)+224)=aJ
aK=t+v
P=N-v
if uint32(P)<129{T=aK
k=P
U=aJ
goto l
}
Q=aK
aL=P
L:bl= *_i64(a,uint32(c)+64)
*_i64(a,uint32(c)+64)=bl+128
b0= *_i64(a,uint32(c)+72)
*_i64(a,uint32(c)+72)=b0+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bl)))
Fn37071(m,c,Q)
a=m.M
R=128
aM=Q+R
S=aL-R
if uint32(R)<uint32(S){Q=aM
aL=S
goto L
}
bz= *_i32(a,uint32(c)+224)
T=aM
k=S
U=bz
l:if k!=0{goto M
}
N:bA= *_i32(a,uint32(c)+224)
*_i32(a,uint32(c)+224)=bA+k
w=0
g:if w<0{goto a
}
d=b+144
aN=0
if l3==aN{n=aN
goto d
}
V= -1
if d==0{n=V
goto d
}
if l2==0{n=V
goto d
}
b1= *_i64(a,uint32(d)+80)
if b1!=0{n=V
goto d
}
x= *_i32(a,uint32(d)+224)
if uint32(x+l3)<129{aa=l2
l=l3
ab=x
goto m
}
aO=b+240
y=128-x
if y!=0{goto O
}
P:bm= *_i64(a,uint32(d)+64)
*_i64(a,uint32(d)+64)=bm+128
b2= *_i64(a,uint32(d)+72)
*_i64(a,uint32(d)+72)=b2+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bm)))
Fn37071(m,d,aO)
a=m.M
aP=0
*_i32(a,uint32(d)+224)=aP
aQ=l2+y
W=l3-y
if uint32(W)<129{aa=aQ
l=W
ab=aP
goto m
}
X=aQ
aR=W
Q:bn= *_i64(a,uint32(d)+64)
*_i64(a,uint32(d)+64)=bn+128
b3= *_i64(a,uint32(d)+72)
*_i64(a,uint32(d)+72)=b3+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bn)))
Fn37071(m,d,X)
a=m.M
Y=128
aS=X+Y
Z=aR-Y
if uint32(Y)<uint32(Z){X=aS
aR=Z
goto Q
}
bB= *_i32(a,uint32(d)+224)
aa=aS
l=Z
ab=bB
m:if l!=0{goto R
}
S:bC= *_i32(a,uint32(d)+224)
*_i32(a,uint32(d)+224)=bC+l
n=0
d:if n<0{goto a
}
bD=Fn37072(m,b+144,l0,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
goto a
I:Fn37068(m,b+144,240)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
by=int32(*_u8(a,uint32(b)+376))
if by!=0{goto T
}
U: *_i64(a,uint32(b)+224)= -1
goto a
b:return
T: *_i64(a,uint32(b)+232)= -1
goto U
J:base.MemoryCopy(m,u+aI,t,v)
goto K
M:base.MemoryCopy(m,c+U+96,T,k)
goto N
O:base.MemoryCopy(m,x+aO,l2,y)
goto P
R:base.MemoryCopy(m,d+ab+96,aa,l)
goto S
p:base.MemoryCopy(m,A+aT,z,B)
goto q
s:base.MemoryCopy(m,e+aj+96,ai,o)
goto t
u:base.MemoryCopy(m,D+aZ,l2,E)
goto v
x:base.MemoryCopy(m,f+aq+96,ap,p)
goto y
z:i=a5
a6=ar
V:ce= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+56)=ce
cf= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+48)=cf
cg= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+40)=cg
ch= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+32)=ch
ci= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+24)=ci
cj= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+16)=cj
ck= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+8)=ck
cl= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b))=cl
base.MemoryFill(m,b+448,int32(0),int32(176))
F=64
*_i32(a,uint32(b)+612)=F
*_i64(a,uint32(b)+440)=6620516959819538809
*_i64(a,uint32(b)+432)=2270897969802886507
*_i64(a,uint32(b)+424)= -7276294671716946913
*_i64(a,uint32(b)+416)=5840696475078001361
*_i64(a,uint32(b)+408)= -6534734903238641935
*_i64(a,uint32(b)+400)=4354685564936845355
*_i64(a,uint32(b)+392)= -4942790177534073029
*_i64(a,uint32(b)+384)=7640891576939301192
g=b+384
as= -1
if g==0{I=as
goto h
}
if b==0{I=as
goto h
}
cm= *_i64(a,uint32(g)+80)
if cm!=0{I=as
goto h
}
G= *_i32(a,uint32(g)+224)
if uint32(G+F)<129{ax=b
r=F
ay=G
goto n
}
a7=b+480
H=128-G
if H!=0{goto W
}
X:bs= *_i64(a,uint32(g)+64)
*_i64(a,uint32(g)+64)=bs+128
cn= *_i64(a,uint32(g)+72)
*_i64(a,uint32(g)+72)=cn+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bs)))
Fn37071(m,g,a7)
a=m.M
a8=0
*_i32(a,uint32(g)+224)=a8
a9=b+H
at=F-H
if uint32(at)<129{ax=a9
r=at
ay=a8
goto n
}
au=a9
ba=at
Y:bt= *_i64(a,uint32(g)+64)
*_i64(a,uint32(g)+64)=bt+128
co= *_i64(a,uint32(g)+72)
*_i64(a,uint32(g)+72)=co+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(bt)))
Fn37071(m,g,au)
a=m.M
av=128
bb=au+av
aw=ba-av
if uint32(av)<uint32(aw){au=bb
ba=aw
goto Y
}
bL= *_i32(a,uint32(g)+224)
ax=bb
r=aw
ay=bL
n:if r!=0{goto Z
}
aa:bM= *_i32(a,uint32(g)+224)
*_i32(a,uint32(g)+224)=bM+r
I=0
h:if I<0{goto ab
}
bO=Fn37072(m,b+384,b- -64,64)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
Fn37068(m,b+384,240)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
if bO<0{goto a
}
cp= *_i64(a,uint32(b)+88)
*_i64(a,uint32(i)+24)=cp
cq= *_i64(a,uint32(b)+80)
*_i64(a,uint32(i)+16)=cq
cr= *_i64(a,uint32(b)+72)
*_i64(a,uint32(i)+8)=cr
cs= *_i64(a,uint32(b)+64)
*_i64(a,uint32(i))=cs
bc=32
bd=i+bc
az=a6-bc
if 64<uint32(az){i=bd
a6=az
goto V
}
be=bd
j=az
goto A
W:base.MemoryCopy(m,G+a7,b,H)
goto X
Z:base.MemoryCopy(m,g+ay+96,ax,r)
goto aa
ab:Fn37068(m,b+384,240)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
goto a
B:base.MemoryCopy(m,J+bf,b,K)
goto C
E:base.MemoryCopy(m,h+aH+96,aG,s)
goto F
G:Fn37068(m,b+384,240)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
goto a
H:base.MemoryCopy(m,be,b- -64,j)
goto a
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
